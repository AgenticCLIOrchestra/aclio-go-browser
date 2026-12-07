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
//     confidence; voWords).
//
// VO-Shift-Up stops interacting, the cursor staying on the control: the stop
// interacting sound, then "out of" and its role, as for a group. Moving the
// cursor off the control (or focus moving it) stops interacting too. These
// are VO keys: they reach neither NVDA nor the page.

// voTextPos is VoiceOver's position in the text of the text field it is
// interacting with, in runes of that text.
type voTextPos struct {
	// read is set once a word or line was read; at and end are then its
	// start and end, line whether it was a line.
	read    bool
	at, end int
	line    bool
	// selecting is set between VO-Return's start and stop of a text
	// selection, anchored at [selAt, selEnd), the unit read when it started.
	selecting     bool
	selAt, selEnd int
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
			return handled("VoiceOver is interacting with the text field: VO+ArrowRight / VO+ArrowLeft read the next / previous word of its text, VO+ArrowDown / VO+ArrowUp the next / previous line, from the start of its text (the caret doesn't move), VO+Return starts and stops a VoiceOver text selection, VO+Shift+ArrowUp stops interacting. " + voHandled)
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
		from := len(a.said)
		if err := voPerform(a, t.nodes[el].backend, act); err != nil {
			return nil, true, err
		}
		voiceOverEnd(a, before, false)
		// The value change, heard now, is VoiceOver's alone: NVDA's feed
		// doesn't change for a VO key.
		processLocked(a)
		voOnlySince(a, from)
		return handled("VoiceOver " + map[bool]string{true: "increased", false: "decreased"}[act == voIncrementAction] + " the control's value (Chromium's " + voWords[string(act)] + " action); the new value is heard as any value change (nothing when it was at its limit). " + voHandled)
	case plain && arrow && kind == voTextControl:
		return voTextStep(a, t, el, cur, k.base)
	case plain && (k.base == "Return" || k.base == "Enter") && kind == voTextControl:
		return voTextSelect(a, t, el, cur)
	}
	return nil, false, nil
}

// voOnlySince makes what a has said since item from VoiceOver's alone: what
// both readers said (focus speech's value change) VoiceOver's, what NVDA
// alone said dropped. A control's value VoiceOver adjusts is heard in its
// feed only; NVDA, which never gets a VO key, hears nothing of it.
func voOnlySince(a *announcer, from int) {
	if from < 0 || from > len(a.said) {
		return
	}
	out := a.said[:from]
	for _, it := range a.said[from:] {
		if !it.VoiceOver {
			continue
		}
		it.NVDA, it.NVDACutOff = false, false
		out = append(out, it)
	}
	a.said = out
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
}

// voFieldTextOf reads text field el of t.
func voFieldTextOf(a *announcer, t *voTree, el int) voFieldText {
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
		if ft, ok := voRichFieldText(a, id); ok {
			return ft
		}
		text := []rune(c.Text)
		return voFieldText{text: text, lines: fieldLines(text, nil), ok: true}
	}
	if !c.Protected {
		for i, w := range c.Wraps {
			c.Wraps[i] = runeOffset(c.Text, w)
		}
	}
	text := []rune(c.Text)
	return voFieldText{text: text, lines: fieldLines(text, c.Wraps), ok: true}
}

// voRichFieldText is the text of the contenteditable with backendDOMNodeId
// id as richTextIn has a rich text editor's: its lines in NVDA's buffer of
// the page, each ending in a line break unless it wraps.
func voRichFieldText(a *announcer, id int) (voFieldText, bool) {
	buf, err := buildVbuf(a.cdp, voRichSettings(a), contentLangsOf(a))
	if err != nil {
		return voFieldText{}, false
	}
	ed, ok := buf.byBackend[id]
	if !ok {
		return voFieldText{}, false
	}
	var ft voFieldText
	for _, ln := range buf.lines {
		if !slices.ContainsFunc(ln.segs, func(s vbufSeg) bool { return buf.isInside(s.node, ed) }) {
			continue
		}
		start := len(ft.text)
		ft.text = append(ft.text, []rune(lineText(ln))...)
		ft.lines = append(ft.lines, fieldLine{start: start, end: len(ft.text), brk: !ln.wraps})
		ft.text = append(ft.text, '\n')
	}
	if len(ft.lines) == 0 {
		return voFieldText{}, false
	}
	ft.ok = true
	return ft, true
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
	ft := voFieldTextOf(a, t, el)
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
		return handled("There is no " + dir + " " + unit + " in the text field (VoiceOver is at the " + edge + " of its text): VoiceOver plays its boundary sound, and its position stayed. " + voHandled)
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
		sayVO(a, voiceOverText(voSpeechOf(a), ft.text[w[0]:w[1]])...)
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
		sayVO(a, s)
	} else {
		sayVO(a, "blank")
	}
	return handled("VoiceOver read the " + dir + " line of the text field (its own position in the text; the caret didn't move). " + voHandled)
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
	ft := voFieldTextOf(a, t, el)
	lo, hi := min(p.selAt, p.at), max(p.selEnd, p.end)
	var said []string
	if ft.ok {
		lo, hi = min(max(lo, 0), len(ft.text)), min(max(hi, 0), len(ft.text))
		said = voiceOverText(voSpeechOf(a), ft.text[lo:hi])
	}
	if len(said) == 0 {
		sayVOOwn(a, voWords["textSelectionEnd"])
		return handled("VoiceOver stopped its text selection: it held no text. " + voHandled)
	}
	sayVO(a, append(said, voiceOverSelectionWords[voiceOverSelected])...)
	return handled("VoiceOver stopped its text selection and said the text it holds, then \"selected\" (VoiceOver's own; the page's selection and caret are left alone). " + voHandled)
}
