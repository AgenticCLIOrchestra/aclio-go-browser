package session

import (
	"strconv"
	"strings"
	"sync"

	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// VoiceOver's text attributes: VO-T ("Speak text attributes", Apple's text
// commands, https://support.apple.com/guide/voiceover/cpvokys06/mac) and
// VoiceOver Utility's Verbosity > Text > "When text attributes change"
// (https://support.apple.com/guide/voiceover/cpvouverbtext/mac).
//
// Chromium on macOS gives VoiceOver the text as an attributed string
// (ax_platform_node_cocoa.mm, addTextAnnotationsIn:to:): a font dictionary
// with the size, AXFontBold and AXFontItalic alone (its family and name are
// TODOs, crbug.com/41456329), the foreground and background colours,
// underline, strikethrough, the misspelled marker and the highlight. So
// VoiceOver says no font name with Chrome, and a change of font family isn't
// a change it hears. The facts are read as NVDA+F reads them (formatJS, the
// computed style at the text node), NVDA's own wording left aside.
//
// VO-T says the attributes of the text nearest the VoiceOver cursor: the
// first text in its item (else the item's own element). With "When text
// attributes change" at Speak Attributes, VO-arrows (and the cursor's other
// moves), VO-A, VO-L and the echo of the caret moving in a field say the
// attributes that changed before text whose bold, italic, underline or font
// size differs from the text read before; Play Tone plays voAttributeTone
// there; Do Nothing (taken as the default) nothing. Apple publishes none of
// the words: they are in voWords, of low confidence.

// voAttributeTone is the sound VoiceOver plays for an attribute change when
// "When text attributes change" is Play Tone (its name is low confidence,
// like VoiceOver's other sounds).
const voAttributeTone = "(sound: attribute tone)"

// voAttrGroup is the CDP object group of the nodes whose attributes are read.
const voAttrGroup = "aclio-voiceover-attributes"

// voAttrs are the attributes whose change VoiceOver announces: Chromium's
// font dictionary (size, bold, italic) and underline. size is in CSS pixels,
// as Chromium's Cocoa node passes it to VoiceOver (NSAccessibilityFontSizeKey,
// no conversion to points: Blink serialises it "in pixels"), and bold is a
// font weight of exactly 700 (TextStyle::kBold).
type voAttrs struct {
	size                    float64
	bold, italic, underline bool
}

// voAttrsOf are f's attributes whose change VoiceOver announces.
func voAttrsOf(f preset.TextFormat) voAttrs {
	return voAttrs{size: f.FontSizePx, bold: f.BoldExact, italic: f.Italic, underline: f.Underline}
}

// voPointSize is a size as VoiceOver says it: "16 point" for 16px text.
func voPointSize(size float64) string {
	return strconv.FormatFloat(float64(float32(size)), 'g', -1, 32) + " " + voWords["point"]
}

// voAttributesSpeech is what VO-T says for f: its size, bold, italic,
// underline, strikethrough, its colour when it isn't black, and
// "misspelled" for a spelling marker, in one utterance.
func voAttributesSpeech(f preset.TextFormat) string {
	var parts []string
	if f.FontSizePx > 0 {
		parts = append(parts, voPointSize(f.FontSizePx))
	}
	for _, on := range []struct {
		set  bool
		word string
	}{{f.BoldExact, "bold"}, {f.Italic, "italic"}, {f.Underline, "underline"}, {f.Strike, "strikethrough"}} {
		if on.set {
			parts = append(parts, voWords[on.word])
		}
	}
	if f.Color != (preset.RGB{}) {
		parts = append(parts, preset.NVDAColorName(nil, f.Color)+" "+voWords["textColor"])
	}
	if f.SpellingError {
		parts = append(parts, voWords["misspelled"])
	}
	return strings.Join(parts, ", ")
}

// voAttrChangeSpeech is what Speak Attributes says going from was to now:
// each attribute that changed, as it is now ("bold", "not bold", "24 point").
func voAttrChangeSpeech(was, now voAttrs) string {
	var parts []string
	if now.size != was.size && now.size > 0 {
		parts = append(parts, voPointSize(now.size))
	}
	for _, c := range []struct {
		was, now bool
		word     string
	}{{was.bold, now.bold, "bold"}, {was.italic, now.italic, "italic"}, {was.underline, now.underline, "underline"}} {
		switch {
		case c.now && !c.was:
			parts = append(parts, voWords[c.word])
		case c.was && !c.now:
			parts = append(parts, voWords["not "+c.word])
		}
	}
	return strings.Join(parts, ", ")
}

// voTextNode is the first static text in t's item n (n itself when it is
// one) with a DOM node, -1 for none.
func voTextNode(t *voTree, n int) int {
	nd := t.nodes[n]
	if nd.ignored || nd.role == "ListMarker" {
		return -1
	}
	if nd.role == "StaticText" {
		if nd.backend != 0 && collapseSpace(nd.name) != "" {
			return n
		}
		return -1
	}
	for _, c := range nd.children {
		if s := voTextNode(t, c); s >= 0 {
			return s
		}
	}
	return -1
}

// voFormatOf is the formatting of the text in t's item n (voTextNode), else,
// when element is set, of the item's own element; nil when there is none.
func voFormatOf(a *announcer, t *voTree, n int, element bool) *preset.TextFormat {
	target := voTextNode(t, n)
	if target < 0 && element {
		target = n
	}
	if target < 0 || t.nodes[target].backend == 0 {
		return nil
	}
	return voFormatOfBackend(a, t.nodes[target].backend)
}

// voChromeMisspelled reports whether Chrome's own spell checker
// (spellcheck.go) has a spelling marker in the text of t's item n that
// voFormatOf reads (formatJS sees only the page's highlights): in its
// static text in a contenteditable, else, for a <textarea> or <input>, in
// the field's text (in its user agent shadow tree). Chromium on a Mac hands
// VoiceOver the marker as misspelled text (ax_platform_node_cocoa.mm). None
// with the emulation off (browserSpellOn).
func voChromeMisspelled(a *announcer, t *voTree, n int) bool {
	if !browserSpellOn(a) || a.cdp == nil {
		return false
	}
	marks, fields := browserSpellMarks(a.cdp)
	if s := voTextNode(t, n); s >= 0 {
		if mt, ok := marks[t.nodes[s].backend]; ok && len(voSpellingRuns(alignMarks(mt, collapseSpace(t.nodes[s].name)))) > 0 {
			return true
		}
	}
	for _, e := range []int{n, voElementOf(t, n)} {
		if e < 0 || t.nodes[e].backend == 0 {
			continue
		}
		if mt, ok := fields[t.nodes[e].backend]; ok && len(voSpellingRuns(mt.runs)) > 0 {
			return true
		}
	}
	return false
}

// voFormatOfBackend is the formatting of the node with backendDOMNodeId id
// (formatJS), nil when it can't be read.
func voFormatOfBackend(a *announcer, id int) *preset.TextFormat {
	obj, err := resolveBackend(a.cdp, id, voAttrGroup)
	if err != nil || obj == "" {
		return nil
	}
	defer a.cdp.Send("Runtime.releaseObjectGroup", map[string]any{"objectGroup": voAttrGroup}) //nolint:errcheck // best-effort cleanup
	var f *preset.TextFormat
	if callOn(a, obj, formatJS, &f) != nil {
		return nil
	}
	return f
}

// voAttrFnJS reads the attributes VoiceOver announces from a node: the size
// in pixels, bold for a weight of exactly 700, italic and underline (the
// ancestors' text decorations, as formatJS walks them). It is far lighter
// than formatJS, which also reads colours, fonts and highlights.
const voAttrFnJS = `function (n) {
  const el = n.nodeType === 1 ? n : n.parentElement;
  if (!el) return null;
  const cs = getComputedStyle(el);
  let u = false;
  for (let e = el; e; e = e.parentElement) {
    const s = getComputedStyle(e);
    if ((s.textDecorationLine || '').includes('underline')) u = true;
    if (e !== el && (s.display.startsWith('inline-') || s.float !== 'none' || s.position === 'absolute' || s.position === 'fixed')) break;
  }
  return { Size: parseFloat(cs.fontSize), Bold: parseInt(cs.fontWeight, 10) === 700, Italic: cs.fontStyle === 'italic', Underline: u };
}`

// voAttrsJSON is what voAttrFnJS returns.
type voAttrsJSON struct {
	Size                    float64
	Bold, Italic, Underline bool
}

func (j *voAttrsJSON) attrs() *voAttrs {
	if j == nil {
		return nil
	}
	return &voAttrs{size: j.Size, bold: j.Bold, italic: j.Italic, underline: j.Underline}
}

// voAttrsBatch are the attributes of the nodes with the backendDOMNodeIds
// ids, in one Runtime.callFunctionOn for all (nil for one that can't be
// read). Nodes in different frames can't share a call: then each is read on
// its own.
func voAttrsBatch(a *announcer, ids []int) []*voAttrs {
	out := make([]*voAttrs, len(ids))
	if len(ids) == 0 {
		return out
	}
	defer a.cdp.Send("Runtime.releaseObjectGroup", map[string]any{"objectGroup": voAttrGroup}) //nolint:errcheck // best-effort cleanup
	objs := make([]string, len(ids))
	var args []map[string]any
	var at []int
	// The DOM.resolveNode calls go out concurrently (a bounded number at a
	// time), so a long page doesn't pay one round trip after another.
	var wg sync.WaitGroup
	sem := make(chan struct{}, 32)
	for i, id := range ids {
		if id == 0 {
			continue
		}
		wg.Add(1)
		sem <- struct{}{}
		go func() {
			defer wg.Done()
			defer func() { <-sem }()
			if o, err := resolveBackend(a.cdp, id, voAttrGroup); err == nil {
				objs[i] = o
			}
		}()
	}
	wg.Wait()
	for i := range ids {
		if objs[i] != "" {
			args = append(args, map[string]any{"objectId": objs[i]})
			at = append(at, i)
		}
	}
	if len(args) == 0 {
		return out
	}
	var res struct {
		Result struct {
			Value []*voAttrsJSON `json:"value"`
		} `json:"result"`
		ExceptionDetails any `json:"exceptionDetails"`
	}
	err := cdpSend(a.cdp, "Runtime.callFunctionOn", map[string]any{
		"objectId":            objs[at[0]],
		"functionDeclaration": "function (...nodes) { const f = " + voAttrFnJS + "; return nodes.map(f); }",
		"arguments":           args,
		"returnByValue":       true,
	}, &res)
	if err == nil && res.ExceptionDetails == nil && len(res.Result.Value) == len(at) {
		for k, i := range at {
			out[i] = res.Result.Value[k].attrs()
		}
		return out
	}
	for _, i := range at {
		var j *voAttrsJSON
		if callOn(a, objs[i], "function () { return ("+voAttrFnJS+")(this); }", &j) == nil {
			out[i] = j.attrs()
		}
	}
	return out
}

// voAttrsAt are the attributes of the text in t's item n (voTextNode), nil
// when it has none.
func voAttrsAt(a *announcer, t *voTree, n int) *voAttrs {
	s := voTextNode(t, n)
	if s < 0 {
		return nil
	}
	return voAttrsBatch(a, []int{t.nodes[s].backend})[0]
}

// voAttrsOn reports whether VoiceOver does anything for an attribute
// change: "When text attributes change" isn't Do Nothing.
func voAttrsOn(a *announcer) bool {
	s := voTextOf(a).attributes
	return s == preset.VoiceOverTextAttributesPlayTone || s == preset.VoiceOverTextAttributesSpeak
}

// voReadAttrs notes that VoiceOver is about to read the text of t's item n:
// with "When text attributes change" on, a tone or the attributes that
// changed since the text read before, said before it.
func voReadAttrs(a *announcer, t *voTree, n int) {
	if n < 0 || !voAttrsOn(a) {
		return
	}
	if now := voAttrsAt(a, t, n); now != nil {
		voAttrsChanged(a, *now)
	}
}

// voReadAttrsAll is voReadAttrs for each of items, in order, as the
// attributes are said before the item they belong to: it reads them all in
// one call, then calls say(n) for each item after noting its attributes.
func voReadAttrsAll(a *announcer, t *voTree, items []int, say func(n int)) {
	var nows []*voAttrs
	if voAttrsOn(a) {
		ids := make([]int, len(items))
		for i, n := range items {
			if s := voTextNode(t, n); s >= 0 {
				ids[i] = t.nodes[s].backend
			}
		}
		nows = voAttrsBatch(a, ids)
	}
	for i, n := range items {
		if nows != nil && nows[i] != nil {
			voAttrsChanged(a, *nows[i])
		}
		say(n)
	}
}

// voAttrsChanged says, as "When text attributes change" has it, how now
// differs from the attributes of the text read before (nothing for the
// first text), and keeps now as that text's.
func voAttrsChanged(a *announcer, now voAttrs) {
	if a.vo == nil {
		a.vo = newVOState(a)
	}
	was := a.vo.attrs
	a.vo.attrs = &now
	if was == nil || *was == now {
		return
	}
	switch voTextOf(a).attributes {
	case preset.VoiceOverTextAttributesPlayTone:
		sayVO(a, voAttributeTone)
	case preset.VoiceOverTextAttributesSpeak:
		sayVOOwn(a, voAttrChangeSpeech(*was, now))
	}
}

// voCaretAttrsJS is voAttrFnJS at the caret of the focused field: in a rich
// text editor the node the selection's focus is in (the text before it when
// that is an element), else the field itself.
const voCaretAttrsJS = `function () {
  const attrs = ` + voAttrFnJS + `;
  let n = this;
  if (this.isContentEditable) {
    const root = this.getRootNode();
    const s = root.getSelection ? root.getSelection() : this.ownerDocument.getSelection();
    if (s && s.focusNode && this.contains(s.focusNode)) {
      n = s.focusNode;
      if (n.nodeType === 1) n = n.childNodes[Math.max(s.focusOffset - 1, 0)] || n;
    }
  }
  return attrs(n);
}`

// voCaretAttrs notes the attributes of the text at the focused field's
// caret before VoiceOver echoes what the caret passed (voAttrsChanged).
// Call it with a.mu held.
func voCaretAttrs(a *announcer) {
	if !voAttrsOn(a) {
		return
	}
	var j *voAttrsJSON
	err := callOnFocus(a, voCaretAttrsJS, &j)
	a.cdp.Send("Runtime.releaseObjectGroup", map[string]any{"objectGroup": reportGroup}) //nolint:errcheck // best-effort cleanup
	if err == nil && j != nil {
		voAttrsChanged(a, *j.attrs())
	}
}

// voSeedAttrs starts "When text attributes change" over as it is set from
// the Verbosity rotor: the text the VoiceOver cursor is on is the text read
// before, so the next text is compared with it.
func voSeedAttrs(a *announcer) {
	if a.vo != nil {
		a.vo.attrs = nil
	}
	if !voAttrsOn(a) || a.page == nil {
		return
	}
	t, n, err := voCursorItem(a)
	if err != nil || n < 0 {
		return
	}
	if now := voAttrsAt(a, t, n); now != nil {
		if a.vo == nil {
			a.vo = newVOState(a)
		}
		a.vo.attrs = now
	}
}
