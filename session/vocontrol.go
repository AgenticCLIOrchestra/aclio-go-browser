package session

import (
	"slices"
	"strings"
	"unicode"

	"github.com/rivo/uniseg"
)

// Interacting with a control. Apple's "Use sliders, steppers and splitters"
// (https://support.apple.com/guide/voiceover/mchlp2700/mac): "Start
// interacting with the control (press VO-Shift-Down Arrow …)", "Then increase
// or decrease the setting (use the VO and arrow keys …)", "When you're ready,
// stop interacting with the control (press VO-Shift-Up Arrow …)". And its text
// commands (https://support.apple.com/guide/voiceover/cpvokys06/mac), for
// the text of a text field VoiceOver interacts with: VO-Right Arrow / VO-Left
// Arrow "Read the next word" / "Read the previous word", VO-Down Arrow /
// VO-Up Arrow "Read the next line" / "Read the previous line", VO-Return
// "Start and stop text selection in a text field (text selection tracking
// must be on)".
//
// VO-Shift-Down on a slider, a stepper (spin button), a splitter (a separator
// with a value), a text field, a text area or a contenteditable plays the
// interact sound, as for a group, and the cursor remembers the control
// (voCursor.control). While it does:
//
//   - on a slider or stepper, VO-Up / VO-Right do Chromium's Increment action
//     and VO-Down / VO-Left its Decrement (voPerform, the Actions menu's): a
//     native range steps its value, firing input and change, an ARIA one gets
//     the arrow key Chromium synthesizes. The new value is heard as any value
//     change: focus speech's, or the change under the VoiceOver cursor
//     (vocursorchange.go) when the control isn't focused. Chromium gives a
//     splitter no Increment or Decrement action (voActionsOf), so the keys
//     do nothing on one;
//   - in a text field, VO-Right / VO-Left say the next / previous word, VO-Down
//     / VO-Up the next / previous line ("blank" for an empty one) of its text,
//     from VoiceOver's own position in it (voCursor.text), which starts before
//     its first word; the caret doesn't move. Past either end VoiceOver plays
//     its boundary sound. VO-Return starts a VoiceOver text selection at the
//     word or line read last and, pressed again, stops it, saying the text
//     selected then "selected" (text selection tracking taken as on; the page's
//     selection is left alone). Apple prints no words for any of it (low
//     confidence; voWords). VO-Home / VO-End ("Move to the beginning / end of
//     text, scrolling if necessary") move VoiceOver's position to the text's
//     first / last word, VO-Shift-Home / VO-Shift-End ("Move to the first /
//     last visible word") to the first / last word of the lines its box shows
//     (voVisibleLinesJS), saying the word: Apple prints nothing said beyond
//     it (low confidence). The field isn't scrolled, and the caret stays.
//     Trackpad Commander's Command-drag steps the granularity the flicks
//     right / left read by (voGranularities: word, line, sentence,
//     paragraph, wrapping round), saying its name; a flick then reads the
//     next / previous line, sentence or paragraph from VoiceOver's position
//     as VO-L, VO-S or VO-P reads it (voTextGranStep). The VO arrows keep
//     to words and lines (low confidence: Apple doesn't say whether the
//     gesture changes them too).
//
// VO-L, VO-P, VO-S, VO-W and VO-C on a text field (cpvokys06: "Read the line
// in the VoiceOver cursor", …) read its text, not its label
// (voFieldTextCommand): at VoiceOver's position while it interacts with the
// field, at the caret when the field is focused (VoiceOver's cursor follows
// the caret; medium confidence), else from the start of its text.
//
// VO-Shift-Up stops interacting, the cursor staying on the control: the stop
// interacting sound, then "out of" and its role, as for a group. Moving the
// cursor off the control (or focus moving it) stops interacting too. These
// are VO keys: they reach neither NVDA nor the page.

// voTextPos is VoiceOver's position in the text of the text field it is
// interacting with, in runes of that text.
type voTextPos struct {
	// read is set once a word or line was read; at and end are then its
	// start and end, line whether it was a line (or a sentence or
	// paragraph a flick read: a unit read whole, its own first word the
	// next word).
	read    bool
	at, end int
	line    bool
	// gran is the reading granularity Command-drag set for the flicks
	// right / left, an index of voGranularities (0, word, at the start of
	// each interaction with the field).
	gran int
	// selecting is set between VO-Return's start and stop of a text
	// selection, anchored at [selAt, selEnd), the unit read when it started.
	selecting     bool
	selAt, selEnd int
	// rich is a contenteditable's lines as built last, for the field text
	// richFor, so the page's buffer is built once, not on every key.
	rich    voFieldText
	richFor string
	// richID is the backend id of the editor rich was built for.
	richID int
	// richBuf is the buffer rich was built from, and richIdx the buffer line
	// of each of rich's lines, so a focused editor's caret is looked up again
	// without building the page's buffer again.
	richBuf *vbuf
	richIdx []int
}

// voInteractKind is what VoiceOver does with a control it interacts with.
type voInteractKind int

const (
	voNotInteractive voInteractKind = iota
	voRangeControl                  // a slider, stepper or splitter: its value is adjusted
	voTextControl                   // a text field, text area or contenteditable: its text is read
)

// voInteractKindOf is how VoiceOver interacts with element el of t
// (voElementOf's), voNotInteractive for anything but a control VO-Shift-Down
// interacts with.
func voInteractKindOf(a *announcer, t *voTree, el int) voInteractKind {
	if el < 0 {
		return voNotInteractive
	}
	switch t.nodes[el].role {
	case "slider", "spinbutton":
		return voRangeControl
	case "textbox", "searchbox":
		return voTextControl
	case "separator":
		// A splitter: a focusable separator with a value.
		if !t.nodes[el].focusable {
			return voNotInteractive
		}
		if fe := voElement(a, t, el); fe != nil && (fe.Value != nil || fe.ValueMin != nil || fe.ValueMax != nil || fe.ValueText != nil) {
			return voRangeControl
		}
		return voNotInteractive
	case "combobox":
		return voNotInteractive
	}
	if fe := voElement(a, t, el); fe != nil && fe.Editable {
		return voTextControl // a contenteditable
	}
	return voNotInteractive
}

// voStopControl forgets the control cur interacts with.
func voStopControl(cur *voCursor) {
	cur.control, cur.text = "", voTextPos{}
}

// voControlKey handles VO key k when it starts or stops interacting with a
// control, or is one of the keys a control VoiceOver interacts with takes
// (above), the cursor on item (-1 for none): it reports whether it did, and
// what to report back.
func voControlKey(a *announcer, t *voTree, k key, item int, cur *voCursor) (*string, bool, error) {
	handled := func(s string) (*string, bool, error) { return &s, true, nil }
	plain := !k.shift && !k.ctrl && !k.alt && !k.meta && !k.cmd && !k.fn && !k.nvda
	shiftOnly := k.shift && !k.ctrl && !k.alt && !k.meta && !k.cmd && !k.fn && !k.nvda
	if cur.control != "" && (item < 0 || t.nodes[item].id != cur.control) {
		voStopControl(cur) // the cursor has left the control
	}
	el := voElementOf(t, item)
	if cur.control == "" {
		if !shiftOnly || k.base != "ArrowDown" || item < 0 || voTreeKind(t, item) == voGroup {
			return nil, false, nil
		}
		kind := voInteractKindOf(a, t, el)
		if kind == voNotInteractive {
			return nil, false, nil
		}
		sayVO(a, voSoundInteract)
		cur.control, cur.text = t.nodes[item].id, voTextPos{}
		if kind == voTextControl {
			return handled("VoiceOver is interacting with the text field: VO+ArrowRight / VO+ArrowLeft read the next / previous word of its text, VO+ArrowDown / VO+ArrowUp the next / previous line, from the start of its text (the caret doesn't move), VO+Home / VO+End go to its first / last word and VO+Shift+Home / VO+Shift+End to its first / last visible word, VO+L / VO+P / VO+S / VO+W / VO+C read the line, paragraph, sentence, word or character at VoiceOver's position, VO+Return starts and stops a VoiceOver text selection, VO+Shift+ArrowUp stops interacting. " + voHandled)
		}
		return handled("VoiceOver is interacting with the control: VO+ArrowUp / VO+ArrowRight increase its value, VO+ArrowDown / VO+ArrowLeft decrease it (the new value is heard as any value change), VO+Shift+ArrowUp stops interacting. " + voHandled)
	}
	kind := voInteractKindOf(a, t, el)
	arrow := k.base == "ArrowUp" || k.base == "ArrowDown" || k.base == "ArrowLeft" || k.base == "ArrowRight"
	switch {
	case shiftOnly && k.base == "ArrowDown":
		return handled("VoiceOver is already interacting with the control under its cursor: there is nothing in it to interact with. " + voHandled)
	case shiftOnly && k.base == "ArrowUp":
		sayVO(a, voSoundStopInteracting)
		voStopControl(cur)
		if w := voRoleWords(a, t, el); w != "" {
			sayVOOwn(a, "out of "+w)
		}
		return handled("VoiceOver stopped interacting with the control; its cursor stays on it. " + voHandled)
	case plain && arrow && kind == voRangeControl:
		act := voDecrementAction
		if k.base == "ArrowUp" || k.base == "ArrowRight" {
			act = voIncrementAction
		}
		if !slices.Contains(voActionsOf(t.nodes[el].role, false, voElement(a, t, el)), act) || t.nodes[el].backend == 0 {
			return handled("Chromium gives this control no Increment or Decrement action (a splitter has none): its value didn't change, and nothing was said. " + voHandled)
		}
		// A focused field that takes text (an <input type="number">): focus
		// speech leaves its value changes to VoiceOver's editing echo, which
		// says the text the step put in (as Chromium's AXTextChangeValues
		// give it).
		var before *voiceOverCaret
		if t.nodes[el].backend == voFocusID(a) {
			before = voiceOverStart(a, false)
		}
		if err := voPerform(a, t.nodes[el].backend, act); err != nil {
			return nil, true, err
		}
		voiceOverEnd(a, before, false, false)
		// The page changed: both readers hear the value change, as for the
		// Actions menu's Increment.
		processLocked(a)
		return handled("VoiceOver " + map[bool]string{true: "increased", false: "decreased"}[act == voIncrementAction] + " the control's value (Chromium's " + voWords[string(act)] + " action); the new value is heard as any value change (nothing when it was at its limit). " + voHandled)
	case plain && (k.base == "ArrowRight" || k.base == "ArrowLeft") && kind == voTextControl && a.vo != nil && a.vo.flick && voGranularities[cur.text.gran] != "w":
		// A flick right / left reads by the granularity Command-drag set.
		return voTextGranStep(a, t, el, cur, k.base == "ArrowRight")
	case plain && arrow && kind == voTextControl:
		return voTextStep(a, t, el, cur, k.base)
	case plain && (k.base == "Return" || k.base == "Enter") && kind == voTextControl:
		return voTextSelect(a, t, el, cur)
	case (plain || shiftOnly) && (k.base == "Home" || k.base == "End") && kind == voTextControl:
		return voTextEdge(a, t, el, cur, k.base == "End", shiftOnly)
	}
	return nil, false, nil
}

// voFieldText is a text field's text as VoiceOver reads it while interacting
// with it, and its lines as laid out: an input's or text area's value
// (wrapped as drawn, fieldLines), a contenteditable's lines as its rich text
// editor echo has them (NVDA's buffer of the page under voRichSettings, as
// voiceOverRichMove reads them). ok is false when it can't be read.
type voFieldText struct {
	text  []rune
	lines []fieldLine
	ok    bool
	// caret is the caret's rune offset in text (the selection's active
	// end); protected is set for a password field, whose text is bullets.
	caret     int
	protected bool
	// misspelled are the spelling error runs over text, in runes: Chrome's
	// own spell checker's markers over an input's or text area's value
	// (fieldSpellRuns), the buffer's markers over a contenteditable's lines
	// (voLineSpelling).
	misspelled []markRun
}

// voFieldTextOf reads text field el of t.
func voFieldTextOf(a *announcer, t *voTree, el int, p *voTextPos) voFieldText {
	return voFieldTextRead(a, t, el, p, false)
}

// voFieldTextRead is voFieldTextOf, with a contenteditable's caret placed
// in its lines when withCaret is set (the editor is focused): the editor's
// lines and buffer are cached in p (by text and editor), and richCaret's line
// and offset in that buffer give the caret; the buffer is rebuilt once when
// the caret's line isn't in it. Without it a contenteditable's caret is
// left at 0: its DOM offset doesn't map onto the buffer's lines. An input's
// or text area's caret is always set.
func voFieldTextRead(a *announcer, t *voTree, el int, p *voTextPos, withCaret bool) voFieldText {
	id := t.nodes[el].backend
	if id == 0 {
		return voFieldText{}
	}
	obj, err := resolveBackend(a.cdp, id, voGroupName)
	if err != nil || obj == "" {
		return voFieldText{}
	}
	defer a.cdp.Send("Runtime.releaseObjectGroup", map[string]any{"objectGroup": voGroupName}) //nolint:errcheck // best-effort cleanup
	var c fieldCaret
	if callOn(a, obj, fieldCaretJS, &c) != nil || !c.OK {
		return voFieldText{}
	}
	if c.Rich {
		fresh := false
		build := func() bool {
			ft, buf, idx, ok := voRichFieldText(a, id)
			if !ok {
				return false
			}
			p.rich, p.richFor, p.richID, p.richBuf, p.richIdx = ft, c.Text, id, buf, idx
			fresh = true
			return true
		}
		if !p.rich.ok || p.richFor != c.Text || p.richID != id || p.richBuf == nil {
			if !build() {
				text := []rune(c.Text)
				return voFieldText{text: text, lines: fieldLines(text, nil), ok: true}
			}
		}
		if !withCaret {
			return p.rich
		}
		// The cached buffer may be stale (the page changed under the same
		// text): when the caret's line isn't in it, build it once afresh.
		for {
			ft := p.rich
			found := false
			if line, off, ok := richCaret(a, p.richBuf); ok {
				for i, bi := range p.richIdx {
					if bi == line {
						ft.caret = ft.lines[i].start + min(max(off, 0), ft.lines[i].end-ft.lines[i].start)
						found = true
					}
				}
			}
			if found || fresh || !build() {
				return ft
			}
		}
	}
	if !c.Protected {
		for i, w := range c.Wraps {
			c.Wraps[i] = runeOffset(c.Text, w)
		}
	}
	caret := c.End
	if c.Backward {
		caret = c.Start
	}
	text := []rune(c.Text)
	return voFieldText{text: text, lines: fieldLines(text, c.Wraps), ok: true,
		caret: min(max(runeOffset(c.Text, caret), 0), len(text)), protected: c.Protected,
		misspelled: fieldSpellRuns(a, c)}
}

// voRichFieldText is the text of the contenteditable with backendDOMNodeId
// id as richTextIn has a rich text editor's: its lines in NVDA's buffer of
// the page, each ending in a line break unless it wraps. It returns the
// buffer too, and the buffer line of each line (for richCaret's caret).
func voRichFieldText(a *announcer, id int) (voFieldText, *vbuf, []int, bool) {
	buf, err := buildVoVbuf(a.cdp, voRichSettings(a), contentLangsOf(a), browserSpellOn(a))
	if err != nil {
		return voFieldText{}, nil, nil, false
	}
	ed, ok := buf.byBackend[id]
	if !ok {
		return voFieldText{}, nil, nil, false
	}
	var ft voFieldText
	var idx []int
	for i, ln := range buf.lines {
		if !slices.ContainsFunc(ln.segs, func(s vbufSeg) bool { return buf.isInside(s.node, ed) }) {
			continue
		}
		start := len(ft.text)
		for _, r := range voLineSpelling(buf, i) {
			ft.misspelled = append(ft.misspelled, markRun{start: start + r.start, end: start + r.end, marks: r.marks})
		}
		ft.text = append(ft.text, []rune(lineText(ln))...)
		ft.lines = append(ft.lines, fieldLine{start: start, end: len(ft.text), brk: !ln.wraps})
		idx = append(idx, i)
		ft.text = append(ft.text, '\n')
	}
	if len(ft.lines) == 0 {
		return voFieldText{}, nil, nil, false
	}
	ft.ok = true
	return ft, buf, idx, true
}

// voWordSpans are the words of text, as VO-W finds a word (voFirstWord: a
// word segment with a letter or digit in it), as rune offsets [start, end).
func voWordSpans(text []rune) [][2]int {
	var out [][2]int
	state, at := -1, 0
	for rest := string(text); rest != ""; {
		var w string
		w, rest, state = uniseg.FirstWordInString(rest, state)
		n := len([]rune(w))
		if strings.IndexFunc(w, func(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }) >= 0 {
			out = append(out, [2]int{at, at + n})
		}
		at += n
	}
	return out
}

// voTextStep reads the next or previous word (ArrowRight / ArrowLeft) or line
// (ArrowDown / ArrowUp) of text field el from cur's position in it.
func voTextStep(a *announcer, t *voTree, el int, cur *voCursor, base string) (*string, bool, error) {
	handled := func(s string) (*string, bool, error) { return &s, true, nil }
	ft := voFieldTextOf(a, t, el, &cur.text)
	if !ft.ok {
		return handled("VoiceOver couldn't read the text field's text: nothing was said. " + voHandled)
	}
	p := &cur.text
	forward := base == "ArrowRight" || base == "ArrowDown"
	unit := "word"
	if base == "ArrowDown" || base == "ArrowUp" {
		unit = "line"
	}
	dir := map[bool]string{true: "next", false: "previous"}[forward]
	boundary := func() (*string, bool, error) {
		sayVO(a, voSoundBoundary)
		edge := map[bool]string{true: "end", false: "start"}[forward]
		return handled("There is no " + dir + " " + unit + " in the text field (VoiceOver is at the " + edge + " of its text): " + voSoundPhrase(a, "VoiceOver plays its boundary sound", "VoiceOver says nothing") + ", and its position stayed. " + voHandled)
	}
	if unit == "word" {
		words := voWordSpans(ft.text)
		next := -1
		if forward {
			for i, w := range words {
				// After a line, its own first word is next.
				if !p.read || w[0] > p.at || (p.line && w[0] >= p.at) {
					next = i
					break
				}
			}
		} else if p.read {
			for i := len(words) - 1; i >= 0; i-- {
				if words[i][0] < p.at {
					next = i
					break
				}
			}
		}
		if next < 0 {
			return boundary()
		}
		w := words[next]
		p.read, p.at, p.end, p.line = true, w[0], w[1], false
		sayVO(a, voiceOverWordText(voSpeechOf(a), ft.text[w[0]:w[1]])...)
		return handled("VoiceOver read the " + dir + " word of the text field (its own position in the text; the caret didn't move). " + voHandled)
	}
	next := 0
	if p.read {
		next = fieldLineAt(ft.lines, p.at)
		if forward {
			next++
		} else {
			next--
		}
	} else if !forward {
		next = -1
	}
	if next < 0 || next >= len(ft.lines) {
		return boundary()
	}
	l := ft.lines[next]
	p.read, p.at, p.end, p.line = true, l.start, l.end, true
	if s := strings.TrimSpace(string(ft.text[l.start:l.end])); s != "" {
		sayVO(a, append(voIndentation(voTextOf(a), string(ft.text[l.start:l.end])), s)...) // its indentation first (votext.go)
	} else {
		sayVO(a, "blank")
	}
	return handled("VoiceOver read the " + dir + " line of the text field (its own position in the text; the caret didn't move). " + voHandled)
}

// voGranularities are the reading granularities Command-drag steps through
// in a text field VoiceOver interacts with (Apple's "Standard trackpad
// gestures", Text: "Change the granularity with which VoiceOver reads text
// (by word, line, sentence, or paragraph)"; the row's gesture is "in a text
// field or while interacting with a text element"), in that order, wrapping
// round. That the flicks read by it is low confidence (Apple's row names no
// flick; flickRight / flickLeft are "Move the VoiceOver cursor to the next /
// previous item"): they are the gestures that step through text.
// Each is the VO-W, VO-L, VO-S or VO-P command (voTextUnits) whose reading
// (voFieldTextUnit) the flicks right / left reuse; its name, said as it is
// chosen, is voWords[voGranularityWords[…]] (low confidence: Apple prints
// no words for it).
var voGranularities = []string{"w", "l", "s", "p"}

// voGranularityWords are the voWords keys of voGranularities' names.
var voGranularityWords = map[string]string{"w": "granularityWord", "l": "granularityLine", "s": "granularitySentence", "p": "granularityParagraph"}

// voGranularitySpans are the lines, sentences or paragraphs (cmd: "l", "s",
// "p") of ft, as rune offsets [start, end), in order. A paragraph runs from
// after a line break to the next one, as VO-P reads it; its sentences are
// VO-S's, an empty paragraph having none.
func voGranularitySpans(ft voFieldText, cmd string) [][2]int {
	var out [][2]int
	if cmd == "l" {
		for _, l := range ft.lines {
			out = append(out, [2]int{l.start, l.end})
		}
		return out
	}
	for first := 0; first < len(ft.lines); {
		last := first
		for last < len(ft.lines)-1 && !ft.lines[last].brk {
			last++
		}
		start, end := ft.lines[first].start, ft.lines[last].end
		first = last + 1
		if cmd == "p" {
			out = append(out, [2]int{start, end})
			continue
		}
		para := slices.Clone(ft.text[start:end])
		for i, r := range para {
			if r == '\n' { // between a contenteditable's wrapped lines
				para[i] = ' '
			}
		}
		starts := sentences(string(para))
		for i := 0; i+1 < len(starts); i++ {
			out = append(out, [2]int{start + starts[i], start + starts[i+1]})
		}
	}
	return out
}

// voTextGranStep reads the next (forward) or previous line, sentence or
// paragraph of text field el from cur's position in it, by the granularity
// Command-drag set (cur.text.gran): a flick right / left. The unit is read
// as VO-L, VO-S or VO-P reads it there ("blank" for an empty one); past
// either end VoiceOver plays its boundary sound, as the VO arrows do.
func voTextGranStep(a *announcer, t *voTree, el int, cur *voCursor, forward bool) (*string, bool, error) {
	handled := func(s string) (*string, bool, error) { return &s, true, nil }
	p := &cur.text
	cmd := voGranularities[p.gran]
	unit := voTextUnits[cmd]
	ft := voFieldTextOf(a, t, el, p)
	if !ft.ok {
		return handled("VoiceOver couldn't read the text field's text: nothing was said. " + voHandled)
	}
	if ft.protected {
		return handled("The text field is a password field: VoiceOver doesn't reveal its text, and nothing was said. " + voHandled)
	}
	dir := map[bool]string{true: "next", false: "previous"}[forward]
	spans := voGranularitySpans(ft, cmd)
	next := voGranularityNext(spans, *p, forward)
	if next < 0 {
		sayVO(a, voSoundBoundary)
		edge := map[bool]string{true: "end", false: "start"}[forward]
		return handled("There is no " + dir + " " + unit + " in the text field (VoiceOver is at the " + edge + " of its text): " + voSoundPhrase(a, "VoiceOver plays its boundary sound", "VoiceOver says nothing") + ", and its position stayed. " + voHandled)
	}
	s := spans[next]
	p.read, p.at, p.end, p.line = true, s[0], s[1], true
	said := voFieldTextUnit(a, ft, s[0], cmd, 0, false)
	if len(said) == 0 {
		said = []string{"blank"}
	}
	sayVO(a, said...)
	return handled("VoiceOver read the " + dir + " " + unit + " of the text field by the granularity Command-drag set, as VO+" + strings.ToUpper(cmd) + " reads it (its own position in the text; the caret didn't move). " + voHandled)
}

// voGranularityNext is the index in spans (voGranularitySpans') of the unit
// after (forward) or before VoiceOver's position p, -1 for none: from
// before the text, the first unit forward and none back; else the unit
// after or before the one p is in (the last starting at or before it).
func voGranularityNext(spans [][2]int, p voTextPos, forward bool) int {
	if !p.read {
		if forward && len(spans) > 0 {
			return 0
		}
		return -1
	}
	in := -1
	for i, s := range spans {
		if s[0] <= p.at {
			in = i
		}
	}
	next := in + 1
	if !forward {
		next = in - 1
		if in >= 0 && p.at >= spans[in][1] && p.at > spans[in][0] {
			next = in // in no unit (an empty paragraph has no sentence): the one before it
		}
	}
	if next < 0 || next >= len(spans) {
		return -1
	}
	return next
}

// voTextSelect starts or stops VoiceOver's text selection (VO-Return) in text
// field el at cur's position: stopping, it says the text from where it
// started to the word or line read last, then "selected".
func voTextSelect(a *announcer, t *voTree, el int, cur *voCursor) (*string, bool, error) {
	handled := func(s string) (*string, bool, error) { return &s, true, nil }
	p := &cur.text
	if !p.selecting {
		p.selecting = true
		p.selAt, p.selEnd = p.at, p.end
		sayVOOwn(a, voWords["textSelectionStart"])
		return handled("VoiceOver started a text selection at its position in the text field (text selection tracking on): read on with VO+arrows, then VO+Return again stops it. The page's selection and caret are left alone. " + voHandled)
	}
	p.selecting = false
	ft := voFieldTextOf(a, t, el, p)
	lo, hi := min(p.selAt, p.at), max(p.selEnd, p.end)
	var said []string
	if ft.ok {
		lo, hi = min(max(lo, 0), len(ft.text)), min(max(hi, 0), len(ft.text))
		said = voiceOverWordText(voSpeechOf(a), ft.text[lo:hi])
	}
	if len(said) == 0 {
		sayVOOwn(a, voWords["textSelectionEnd"])
		return handled("VoiceOver stopped its text selection: it held no text. " + voHandled)
	}
	sayVO(a, append(said, voiceOverSelectionWords[voiceOverSelected])...)
	return handled("VoiceOver stopped its text selection and said the text it holds, then \"selected\" (VoiceOver's own; the page's selection and caret are left alone). " + voHandled)
}

// voTextUnits name what VO-L, VO-P, VO-S, VO-W and VO-C read.
var voTextUnits = map[string]string{"l": "line", "p": "paragraph", "s": "sentence", "w": "word", "c": "character"}

// voFieldTextCommand is VO-L, VO-P, VO-S, VO-W or VO-C (cmd) on item, the
// cursor's item, when it is a text field (cpvokys06: "Read the line in the
// VoiceOver cursor", "Read the word in the VoiceOver cursor", …): it reads
// the field's own text, not its label, at VoiceOver's position in it while
// VoiceOver interacts with the field (as VO-Fn-F3 does, voTextReport), at
// the caret when the field is focused (VoiceOver's cursor follows the
// keyboard focus and its caret; medium confidence), else from the start of
// its text. An empty line (field) is "blank", as the VO arrows say it. It
// reports false when item isn't a text field, and what to report back.
func voFieldTextCommand(a *announcer, t *voTree, item int, cmd string, cur *voCursor) (string, bool) {
	el := voElementOf(t, item)
	if voInteractKindOf(a, t, el) != voTextControl {
		return "", false
	}
	interacting := cur.control != "" && cur.control == t.nodes[item].id
	focused := !interacting && t.nodes[el].backend != 0 && t.nodes[el].backend == voFocusID(a)
	var ft voFieldText
	where := "from the start of its text"
	switch {
	case interacting:
		ft = voFieldTextOf(a, t, el, &cur.text)
		where = "at VoiceOver's own position in its text"
	default:
		// Not interacting: only the editor's cached lines are used.
		ft = voFieldTextRead(a, t, el, &cur.text, focused)
		if focused {
			where = "at the caret"
		}
	}
	if !ft.ok {
		return "VoiceOver couldn't read the text field's text: nothing was said. " + voHandled, true
	}
	if ft.protected {
		// A password field doesn't reveal its text: VoiceOver says nothing
		// (not the secure character sound, which stands for a character
		// typed; low confidence, Apple doesn't say).
		return "The text field is a password field: VoiceOver doesn't reveal its text, and nothing was said. " + voHandled, true
	}
	pos := 0
	switch {
	case interacting && cur.text.read:
		pos = cur.text.at
	case focused:
		pos = ft.caret
	}
	said := voFieldTextUnit(a, ft, min(max(pos, 0), len(ft.text)), cmd, cur.repeats, focused)
	if len(said) == 0 {
		said = []string{"blank"}
	}
	sayVO(a, said...)
	return "VoiceOver read the " + voTextUnits[cmd] + " of the text field's text " + where + " (not its label; the caret didn't move). " + voHandled, true
}

// voFieldTextUnit is what cmd (VO-L, VO-P, VO-S, VO-W, VO-C) says at rune
// offset pos of ft, pressed again repeats times (VO-W again spells the word,
// a third time phonetically; VO-C again says the character phonetically),
// nil for nothing there. At the caret (caret), the word it is just after
// counts as the word there. Text is said at VoiceOver's punctuation, number
// and capitals settings.
func voFieldTextUnit(a *announcer, ft voFieldText, pos int, cmd string, repeats int, caret bool) []string {
	v, set := voSpeechOf(a), voTextOf(a)
	li := fieldLineAt(ft.lines, pos)
	ln := ft.lines[li]
	switch cmd {
	case "l":
		s := string(ft.text[ln.start:ln.end])
		if strings.TrimSpace(s) == "" {
			return nil
		}
		// Its indentation first, then its text, a misspelled word marked
		// (votext.go).
		lo := ln.start + len([]rune(s)) - len([]rune(strings.TrimLeftFunc(s, unicode.IsSpace)))
		hi := ln.start + len([]rune(strings.TrimRightFunc(s, unicode.IsSpace)))
		return append(voIndentation(set, s), voMarkedText(v, ft.text, lo, hi, ft.misspelled)...)
	case "p", "s":
		// The paragraph: the lines from after a line break to one.
		first, last := li, li
		for first > 0 && !ft.lines[first-1].brk {
			first--
		}
		for last < len(ft.lines)-1 && !ft.lines[last].brk {
			last++
		}
		start := ft.lines[first].start
		para := slices.Clone(ft.text[start:ft.lines[last].end])
		for i, r := range para {
			if r == '\n' { // between a contenteditable's wrapped lines
				para[i] = ' '
			}
		}
		if cmd == "s" {
			starts := sentences(string(para))
			if len(starts) < 2 {
				return nil
			}
			i := 0
			for i+2 < len(starts) && starts[i+1] <= pos-start {
				i++
			}
			para = para[starts[i]:starts[i+1]]
			start += starts[i]
		}
		s, runs := voCollapseMarked(para, voClipRuns(ft.misspelled, start, start+len(para)))
		if s == "" {
			return nil
		}
		if mark := voMisspelledMark(v.text); mark != "" && len(runs) > 0 {
			return voSplitTones(voMarkMisspelled(s, runs, mark))
		}
		return voiceOverText(v, []rune(s))
	case "w":
		for _, w := range voWordSpans(ft.text) {
			if w[0] < ln.start || w[0] >= ln.end {
				continue // on another line
			}
			if w[0] <= pos && pos < w[1] || caret && w[1] == pos || w[0] > pos {
				word := string(ft.text[w[0]:w[1]])
				switch repeats % 3 {
				case 1:
					return voSpell(set, langOf(a), word, false)
				case 2:
					return voSpell(set, langOf(a), word, true)
				}
				if mark := voMisspelledMark(v.text); mark != "" && len(voClipRuns(ft.misspelled, w[0], w[1])) > 0 {
					return append([]string{mark}, voiceOverText(v, ft.text[w[0]:w[1]])...)
				}
				return voiceOverText(v, ft.text[w[0]:w[1]])
			}
		}
		return nil
	case "c":
		if pos >= ln.end {
			return nil
		}
		r := ft.text[pos]
		return voCapital(set, r, voCharName(langOf(a), r, repeats%2 == 1))
	}
	return nil
}

// voTextEdge moves VoiceOver's position in text field el to the first or
// last (last) word of its text, or of the lines its box shows (visible), and
// says it: VO-Home / VO-End ("Move to the beginning / end of text, scrolling
// if necessary") and VO-Shift-Home / VO-Shift-End ("Move to the first / last
// visible word"; cpvokys06). Apple prints nothing said beyond the word (low
// confidence). The caret stays, and the field isn't scrolled.
func voTextEdge(a *announcer, t *voTree, el int, cur *voCursor, last, visible bool) (*string, bool, error) {
	handled := func(s string) (*string, bool, error) { return &s, true, nil }
	ft := voFieldTextOf(a, t, el, &cur.text)
	if !ft.ok {
		return handled("VoiceOver couldn't read the text field's text: nothing was said. " + voHandled)
	}
	if ft.protected {
		// As voFieldTextCommand: a password field's bullets aren't words, and
		// "blank" would misreport it as empty. Nothing is said.
		return handled("The text field is a password field: VoiceOver doesn't reveal its text, and nothing was said. " + voHandled)
	}
	words := voWordSpans(ft.text)
	scope := "word of its text"
	if visible {
		scope = "visible word"
		first, n := voVisibleLines(a, t, el, len(ft.lines))
		var shown [][2]int
		if n > 0 {
			lo, hi := ft.lines[first].start, ft.lines[first+n-1].end
			for _, w := range words {
				if w[0] >= lo && w[0] < hi {
					shown = append(shown, w)
				}
			}
		}
		words = shown
	}
	which := map[bool]string{false: "first", true: "last"}[last]
	if len(words) == 0 {
		sayVO(a, "blank")
		return handled("The text field has no " + scope + ": VoiceOver said \"blank\", and its position stayed. " + voHandled)
	}
	w := words[0]
	if last {
		w = words[len(words)-1]
	}
	p := &cur.text
	p.read, p.at, p.end, p.line = true, w[0], w[1], false
	sayVO(a, voiceOverText(voSpeechOf(a), ft.text[w[0]:w[1]])...)
	return handled("VoiceOver moved its position to the " + which + " " + scope + " in the text field and read it (the caret didn't move, and the field wasn't scrolled). " + voHandled)
}
