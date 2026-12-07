package session

import (
	"strconv"
	"strings"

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
// font dictionary (size, bold, italic) and underline.
type voAttrs struct {
	size                    float64
	bold, italic, underline bool
}

// voAttrsOf are f's attributes whose change VoiceOver announces.
func voAttrsOf(f preset.TextFormat) voAttrs {
	return voAttrs{size: f.FontSizePt, bold: f.Bold, italic: f.Italic, underline: f.Underline}
}

// voPointSize is a size in points as VoiceOver says it: "12 point".
func voPointSize(pt float64) string {
	return strconv.FormatFloat(float64(float32(pt)), 'g', -1, 32) + " " + voWords["point"]
}

// voAttributesSpeech is what VO-T says for f: its size, bold, italic,
// underline, strikethrough, its colour when it isn't black, and
// "misspelled" for a spelling marker, in one utterance.
func voAttributesSpeech(f preset.TextFormat) string {
	var parts []string
	if f.FontSizePt > 0 {
		parts = append(parts, voPointSize(f.FontSizePt))
	}
	for _, on := range []struct {
		set  bool
		word string
	}{{f.Bold, "bold"}, {f.Italic, "italic"}, {f.Underline, "underline"}, {f.Strike, "strikethrough"}} {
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
// each attribute that changed, as it is now ("bold", "not bold", "18 point").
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
	if f := voFormatOf(a, t, n, false); f != nil {
		voAttrsChanged(a, voAttrsOf(*f))
	}
}

// voAttrsChanged says, as "When text attributes change" has it, how now
// differs from the attributes of the text read before (nothing for the
// first text), and keeps now as that text's.
func voAttrsChanged(a *announcer, now voAttrs) {
	if a.vo == nil {
		a.vo = &voState{}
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

// voCaretFormatJS is formatJS at the caret of the focused field: in a rich
// text editor the node the selection's focus is in (the text before it when
// that is an element), else the field itself.
const voCaretFormatJS = `function () {
  const fmt = ` + formatJS + `;
  let n = this;
  if (this.isContentEditable) {
    const root = this.getRootNode();
    const s = root.getSelection ? root.getSelection() : this.ownerDocument.getSelection();
    if (s && s.focusNode && this.contains(s.focusNode)) {
      n = s.focusNode;
      if (n.nodeType === 1) n = n.childNodes[Math.max(s.focusOffset - 1, 0)] || n;
    }
  }
  return fmt.call(n);
}`

// voCaretAttrs notes the attributes of the text at the focused field's
// caret before VoiceOver echoes what the caret passed (voAttrsChanged).
// Call it with a.mu held.
func voCaretAttrs(a *announcer) {
	if !voAttrsOn(a) {
		return
	}
	var f *preset.TextFormat
	err := callOnFocus(a, voCaretFormatJS, &f)
	a.cdp.Send("Runtime.releaseObjectGroup", map[string]any{"objectGroup": reportGroup}) //nolint:errcheck // best-effort cleanup
	if err == nil && f != nil {
		voAttrsChanged(a, voAttrsOf(*f))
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
	if f := voFormatOf(a, t, n, false); f != nil {
		now := voAttrsOf(*f)
		a.vo.attrs = &now
	}
}
