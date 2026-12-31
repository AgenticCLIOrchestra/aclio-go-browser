package session

import (
	"fmt"
	"math"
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
//     selected then "selected" (text selection tracking taken as on), and
//     sets the field's real selection to it (voSetFieldSelection): Apple's
//     "Select text" (https://support.apple.com/guide/voiceover/mchlp2741/mac)
//     says "The text that was read is selected". VoiceOver sets
//     AXSelectedTextRange, which Chromium applies as the document's selection
//     (ax_platform_node_cocoa.mm; medium confidence on the path). Apple prints
//     no words for any of it (low confidence; voWords). While VoiceOver
//     interacts with a text field, the rotor (VO-Command-Left / Right, Quick
//     Nav's Left-Up / Right-Up) offers its Characters, Words and Lines ahead
//     of the web lists (voTextRotorUnits), VO-Command-Down / Up and Quick
//     Nav's Down / Up reading by them; with Quick Nav on, Shift-Down selects
//     the item read and Shift-Up deselects it (voTextRotorPick). VO-Home / VO-End ("Move to the beginning / end of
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
//     gesture changes them too). The granularity is the cursor's, kept on
//     its item (voCursor.gran): stopping interaction keeps it, and it takes
//     a text field or text element the cursor is on without interacting
//     too (voItemGranStep).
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
	// selecting is set between VO-Return's start and stop of a text
	// selection, anchored at [selAt, selEnd), the unit read when it started.
	selecting     bool
	selAt, selEnd int
	// field is set while the control is a text field (its kind when
	// interaction started): the rotor then offers its text units
	// (voTextRotorUnits).
	field bool
	// picked is set once VO-Return or arrow-key Quick Nav's Shift-Down set
	// the field's real selection, [pickLo, pickHi) in runes of its text:
	// Shift-Down extends it, Shift-Up takes the item read out of it.
	picked         bool
	pickLo, pickHi int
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
	if cur.control == "" && plain && (k.base == "ArrowRight" || k.base == "ArrowLeft") && item >= 0 && a.vo != nil && a.vo.flick {
		// A flick right / left on a text field or text element Command-drag
		// set a granularity on reads its text by it, not by item.
		if _, ok := voGranOf(cur, t.nodes[item].id); ok {
			return voItemGranStep(a, t, item, cur, k.base == "ArrowRight")
		}
	}
	if cur.control == "" {
		if !shiftOnly || k.base != "ArrowDown" || item < 0 || voTreeKind(t, item) == voGroup {
			return nil, false, nil
		}
		kind := voInteractKindOf(a, t, el)
		if kind == voNotInteractive {
			return nil, false, nil
		}
		sayVO(a, voSoundInteract)
		cur.control, cur.text = t.nodes[item].id, voTextPos{field: kind == voTextControl}
		if kind == voTextControl {
			return handled("VoiceOver is interacting with the text field: VO+ArrowRight / VO+ArrowLeft read the next / previous word of its text, VO+ArrowDown / VO+ArrowUp the next / previous line, from the start of its text (the caret doesn't move), VO+Home / VO+End go to its first / last word and VO+Shift+Home / VO+Shift+End to its first / last visible word, VO+L / VO+P / VO+S / VO+W / VO+C read the line, paragraph, sentence, word or character at VoiceOver's position, VO+Return starts a text selection and, pressed again, selects in the field the text read since, the rotor (VO+Command+ArrowLeft / ArrowRight) offers its Characters, Words and Lines, VO+Command+ArrowDown / ArrowUp then reading by them, VO+Shift+ArrowUp stops interacting. " + voHandled)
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
	case plain && (k.base == "ArrowRight" || k.base == "ArrowLeft") && kind == voTextControl && a.vo != nil && a.vo.flick && voGranularities[voGranAt(cur, cur.control)] != "w":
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
	buf, err := buildVoVbuf(a.cdp, voRichSettings(a), contentLangsOf(a), browserSpellOn(a), 0)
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
// (Apple's "Standard trackpad gestures", Text: "Change the granularity with
// which VoiceOver reads text (by word, line, sentence, or paragraph)"; the
// row's gesture is "in a text field or while interacting with a text
// element"), in that order, wrapping round: in a text field VoiceOver
// interacts with, and in a text field or a text element (a static text or
// paragraph) the cursor is on without interacting (voCursor.gran). That
// the flicks read by it is low confidence (Apple's row names no flick;
// flickRight / flickLeft are "Move the VoiceOver cursor to the next /
// previous item"): they are the gestures that step through text.
// Each is the VO-W, VO-L, VO-S or VO-P command (voTextUnits) whose reading
// (voFieldTextUnit) the flicks right / left reuse; its name, said as it is
// chosen, is voWords[voGranularityWords[…]] (low confidence: Apple prints
// no words for it).
var voGranularities = []string{"w", "l", "s", "p"}

// voGranularityWords are the voWords keys of voGranularities' names.
var voGranularityWords = map[string]string{"w": "granularityWord", "l": "granularityLine", "s": "granularitySentence", "p": "granularityParagraph"}

// voGranOf is the granularity (an index of voGranularities) Command-drag
// set on the item with accessibility node id id, and whether it set one
// there: the cursor keeps one, for its item (voCursor.gran).
func voGranOf(cur *voCursor, id string) (int, bool) {
	if cur.granItem == "" || cur.granItem != id {
		return 0, false
	}
	return cur.gran, true
}

// voGranAt is voGranOf's granularity, 0 (word) when none is set on id.
func voGranAt(cur *voCursor, id string) int {
	g, _ := voGranOf(cur, id)
	return g
}

// voClearGran forgets the granularity Command-drag set and VoiceOver's
// position in its item's text: the cursor left the item, which is read by
// item again.
func voClearGran(cur *voCursor) {
	cur.gran, cur.granItem, cur.granText = 0, "", voTextPos{}
}

// voGranularityText reports whether the cursor's item n (its element el)
// takes Command-drag without VoiceOver interacting with it: a text field
// (Apple: "in a text field"), or a text element, a static text or a
// paragraph ("a text element").
func voGranularityText(a *announcer, t *voTree, n int) (field, ok bool) {
	if voInteractKindOf(a, t, voElementOf(t, n)) == voTextControl {
		return true, true
	}
	switch t.nodes[n].role {
	case "StaticText", "paragraph":
		return false, true
	}
	return false, false
}

// voGranularitySpans are the words, lines, sentences or paragraphs (cmd:
// "w", "l", "s", "p") of ft, as rune offsets [start, end), in order. A word
// is VO-W's (voWordSpans). A paragraph runs from after a line break to the
// next one, as VO-P reads it; its sentences are VO-S's, an empty paragraph
// having none.
func voGranularitySpans(ft voFieldText, cmd string) [][2]int {
	var out [][2]int
	switch cmd {
	case "w":
		return voWordSpans(ft.text)
	case "l":
		for _, l := range ft.lines {
			out = append(out, [2]int{l.start, l.end})
		}
		return out
	case "c":
		// Each character of each line, as VO-C reads it; the line breaks
		// between them aren't characters.
		for _, l := range ft.lines {
			for i := l.start; i < l.end; i++ {
				out = append(out, [2]int{i, i + 1})
			}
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
// paragraph of text field el VoiceOver interacts with, from cur's position
// in it, by the granularity Command-drag set (voCursor.gran): a flick right
// / left. The unit is read as VO-L, VO-S or VO-P reads it there ("blank"
// for an empty one); past either end VoiceOver plays its boundary sound, as
// the VO arrows do.
func voTextGranStep(a *announcer, t *voTree, el int, cur *voCursor, forward bool) (*string, bool, error) {
	ft := voFieldTextOf(a, t, el, &cur.text)
	return voGranStep(a, ft, &cur.text, voGranularities[voGranAt(cur, cur.control)], 0, forward, false, voGranByDrag)
}

// voItemGranStep is a flick right / left on item n, a text field VoiceOver
// doesn't interact with or a text element (voGranularityText) Command-drag
// set a granularity on: it reads the next (forward) or previous unit of the
// item's text by it, from VoiceOver's position in that text (cur.granText),
// the cursor staying on the item. Before it read any, the position is where
// the VO-W, VO-L, VO-S and VO-P readers read: a text field's caret when it
// is focused, else the start of its text (voFieldTextCommand); a static
// text's own start in its paragraph, which is its text (voParagraph, as
// voTextCommand reads it). A flick forward then reads the unit there.
func voItemGranStep(a *announcer, t *voTree, n int, cur *voCursor, forward bool) (*string, bool, error) {
	handled := func(s string) (*string, bool, error) { return &s, true, nil }
	cmd := voGranularities[voGranAt(cur, t.nodes[n].id)]
	field, ok := voGranularityText(a, t, n)
	if !ok {
		return handled("VoiceOver's cursor isn't on a text field or text element: nothing was said. " + voHandled)
	}
	p := &cur.granText
	if field {
		el := voElementOf(t, n)
		focused := t.nodes[el].backend != 0 && t.nodes[el].backend == voFocusID(a)
		ft := voFieldTextRead(a, t, el, p, focused)
		start := 0
		if focused {
			start = ft.caret
		}
		return voGranStep(a, ft, p, cmd, start, forward, false, voGranByDrag)
	}
	ft, start := voParagraphText(a, t, n, cmd == "l")
	return voGranStep(a, ft, p, cmd, start, forward, true, voGranByDrag)
}

// voGranByDrag is voGranStep's by for the granularity Command-drag set.
const voGranByDrag = "by the granularity Command-drag set"

// voGranStep reads the next (forward) or previous unit cmd (VO-W, VO-L,
// VO-S, VO-P or VO-C's) of ft from VoiceOver's position p in it (start, a rune
// offset, before it read any), and moves p to it: a text field's as
// voFieldTextUnit reads it ("blank" for an empty one), a text element's
// (para) as voTextCommand reads its paragraph. Past either end VoiceOver
// plays its boundary sound, p staying. by says what chose the unit, for the
// result (voGranByDrag, or the rotor's text unit list).
func voGranStep(a *announcer, ft voFieldText, p *voTextPos, cmd string, start int, forward, para bool, by string) (*string, bool, error) {
	handled := func(s string) (*string, bool, error) { return &s, true, nil }
	what := "the text field"
	if para {
		what = "the text"
	}
	if !ft.ok {
		return handled("VoiceOver couldn't read " + what + ": nothing was said. " + voHandled)
	}
	if ft.protected {
		return handled("The text field is a password field: VoiceOver doesn't reveal its text, and nothing was said. " + voHandled)
	}
	unit := voTextUnits[cmd]
	dir := map[bool]string{true: "next", false: "previous"}[forward]
	spans := voGranularitySpans(ft, cmd)
	next := voGranularityNext(spans, *p, min(max(start, 0), len(ft.text)), forward)
	if cmd == "w" && forward && p.read && p.line {
		// After a line, sentence or paragraph, its own first word is next.
		next = slices.IndexFunc(spans, func(w [2]int) bool { return w[0] >= p.at })
	}
	if next < 0 {
		sayVO(a, voSoundBoundary)
		edge := map[bool]string{true: "end", false: "start"}[forward]
		return handled("There is no " + dir + " " + unit + " in " + what + " (VoiceOver is at the " + edge + " of its text): " + voSoundPhrase(a, "VoiceOver plays its boundary sound", "VoiceOver says nothing") + ", and its position stayed. " + voHandled)
	}
	s := spans[next]
	// A character isn't a unit read whole: the next word is the one after
	// the word it is in, as after a word.
	p.read, p.at, p.end, p.line = true, s[0], s[1], cmd != "w" && cmd != "c"
	var said []string
	switch {
	case cmd == "w":
		said = voiceOverWordText(voSpeechOf(a), ft.text[s[0]:s[1]])
	case para && cmd != "c":
		said = voSplitTones(strings.TrimSpace(string(ft.text[s[0]:s[1]])))
	default: // a character is said as VO-C says it, a text element's too
		said = voFieldTextUnit(a, ft, s[0], cmd, 0, false)
	}
	if len(said) == 0 {
		said = []string{"blank"}
	}
	sayVO(a, said...)
	where := "its own position in the text; the caret didn't move"
	if para {
		where = "its own position in the text; the cursor stays on the item"
	}
	return handled("VoiceOver read the " + dir + " " + unit + " of " + what + " " + by + ", as VO+" + strings.ToUpper(cmd) + " reads it (" + where + "). " + voHandled)
}

// voGranularityNext is the index in spans (voGranularitySpans') of the unit
// after (forward) or before VoiceOver's position p, -1 for none: before it
// read any, from rune offset start, the unit start is in (or the first after
// it) forward and the one before back; else the unit after or before the one
// p is in (the last starting at or before it).
func voGranularityNext(spans [][2]int, p voTextPos, start int, forward bool) int {
	at := p.at
	if !p.read {
		at = start
	}
	in := -1
	for i, s := range spans {
		if s[0] <= at {
			in = i
		}
	}
	var next int
	switch {
	case !p.read && forward:
		next = in + 1
		if in >= 0 && at < spans[in][1] {
			next = in
		}
	case !p.read:
		next = in - 1
		if in >= 0 && at >= spans[in][1] {
			next = in // in no unit: the one before it
		}
	case forward:
		next = in + 1
	default:
		next = in - 1
		if in >= 0 && at >= spans[in][1] && at > spans[in][0] {
			next = in // in no unit (an empty paragraph has no sentence): the one before it
		}
	}
	if next < 0 || next >= len(spans) {
		return -1
	}
	return next
}

// voTextLineStartsJS is where the drawn lines of a text node start: for
// each, the rune offset in its text with white space collapsed (as
// collapseSpace has it) and the top of its first character; null for
// anything but a text node.
const voTextLineStartsJS = `function () {
  if (!this || this.nodeType !== 3) return null;
  return (` + voLineStartsOfJS + `)(this);
}`

// voLineStartsOfJS is the function of a text node voTextLineStartsJS applies.
const voLineStartsOfJS = `function (t) {
  const s = t.data, r = document.createRange(), out = [];
  let ci = 0, last = null, space = false, started = false;
  for (let i = 0; i < s.length; i++) {
    if (/\s/.test(s[i])) { if (started) space = true; continue; }
    if (space) { ci++; space = false; }
    const w = s.codePointAt(i) > 0xffff ? 2 : 1;
    r.setStart(t, i); r.setEnd(t, i + w);
    const b = r.getClientRects();
    if (b.length) {
      const y = b[0].top;
      if (last === null || Math.abs(y - last) > 2) out.push([ci, y]);
      last = y;
    }
    started = true;
    ci++;
    i += w - 1;
  }
  return out;
}`

// voBlockLineStartsJS is, for an element, each of its text nodes with some
// text, in order: the text with white space collapsed and the line starts of
// voTextLineStartsJS, all in one call.
const voBlockLineStartsJS = `function () {
  const f = ` + voLineStartsOfJS + `;
  const w = document.createTreeWalker(this, NodeFilter.SHOW_TEXT), out = [];
  for (let n = w.nextNode(); n; n = w.nextNode()) {
    if (!/\S/.test(n.data)) continue;
    out.push({d: n.data.replace(/\s+/g, " ").trim(), s: f(n)});
  }
  return out;
}`

type voBlockStart struct {
	D string       `json:"d"`
	S [][2]float64 `json:"s"`
}

// voBlockLineStarts is voBlockLineStartsJS for the element with
// backendDOMNodeId id, nil when it can't be read.
func voBlockLineStarts(a *announcer, id int) []voBlockStart {
	obj, err := resolveBackend(a.cdp, id, voGroupName)
	if err != nil || obj == "" {
		return nil
	}
	defer a.cdp.Send("Runtime.releaseObjectGroup", map[string]any{"objectGroup": voGroupName}) //nolint:errcheck // best-effort cleanup
	var out []voBlockStart
	if callOn(a, obj, voBlockLineStartsJS, &out) != nil {
		return nil
	}
	return out
}

// voTextLineStarts is voTextLineStartsJS for the text node with
// backendDOMNodeId id, nil when it can't be read.
func voTextLineStarts(a *announcer, id int) [][2]float64 {
	obj, err := resolveBackend(a.cdp, id, voGroupName)
	if err != nil || obj == "" {
		return nil
	}
	defer a.cdp.Send("Runtime.releaseObjectGroup", map[string]any{"objectGroup": voGroupName}) //nolint:errcheck // best-effort cleanup
	var out [][2]float64
	if callOn(a, obj, voTextLineStartsJS, &out) != nil {
		return nil
	}
	return out
}

// voParagraphText is the text of item n, a static text or paragraph, as the
// flicks read it by a granularity (voItemGranStep): its paragraph as VO-P
// reads it (voParagraph: "link" before a link's text), one paragraph laid
// out in the lines its static texts are drawn on (a new line where a text
// starts lower than the one before it ends, or wraps); and where n's own
// text starts in it, in runes. Only the Line granularity looks at the lines,
// so only with wrapped are they measured (a browser call per static text);
// otherwise the paragraph is one line.
func voParagraphText(a *announcer, t *voTree, n int, wrapped bool) (voFieldText, int) {
	type seg struct{ node, at, lead int }
	var segs []seg
	add := func(node, at, lead int) { segs = append(segs, seg{node, at, lead}) }
	var text string
	at := 0
	if nd, block := t.nodes[n], voBlock(t, n); block == n && nd.role != "link" && !voBlockRoles[nd.role] && !voGroupingNode(t, n) {
		// As voParagraph: the item's own line, a run's word before it.
		text = voItemLine(t, n)
		if nd.role == "StaticText" {
			add(n, max(len([]rune(text))-len([]rune(voStaticText(t, n))), 0), 0)
		}
	} else {
		text, at = voParagraphSegs(t, block, n, add)
	}
	runes := []rune(strings.ReplaceAll(text, "\n", " "))
	var wraps []int
	last, have := 0.0, false
	// The starts of every text under the block in one call, matched to the
	// static texts in order by their text; one without a match is read alone.
	var blockStarts []voBlockStart
	if wrapped && len(segs) > 1 {
		if bn := t.nodes[voBlock(t, n)]; bn.backend != 0 {
			blockStarts = voBlockLineStarts(a, bn.backend)
		}
	}
	scan := 0
	for _, s := range segs {
		nd := t.nodes[s.node]
		if !wrapped || nd.backend == 0 {
			continue
		}
		var starts [][2]float64
		want := collapseSpace(nd.name)
		for k := scan; k < len(blockStarts); k++ {
			if blockStarts[k].D == want {
				starts, scan = blockStarts[k].S, k+1
				break
			}
		}
		if starts == nil {
			starts = voTextLineStarts(a, nd.backend)
		}
		if len(starts) == 0 {
			continue
		}
		if voStaticText(t, s.node) != collapseSpace(nd.name) {
			// Said otherwise ("space"): only where it starts is known.
			starts = [][2]float64{{0, starts[0][1]}, {-1, starts[len(starts)-1][1]}}
		}
		for j, ls := range starts {
			if ls[0] < 0 {
				break
			}
			if j == 0 && have && math.Abs(ls[1]-last) <= 2 {
				continue // on the line the text before it ends on
			}
			off := s.at + int(ls[0])
			if j == 0 {
				off = s.lead
			}
			if have && off > 0 && off < len(runes) {
				wraps = append(wraps, off)
			}
			have = true
		}
		last = starts[len(starts)-1][1]
	}
	return voFieldText{text: runes, lines: fieldLines(runes, wraps), ok: true}, min(max(at, 0), len(runes))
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
		return handled("VoiceOver started a text selection at its position in the text field (text selection tracking on): read on with VO+arrows, then VO+Return again selects the text read. The page's selection and caret don't change yet. " + voHandled)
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
		return handled("VoiceOver stopped its text selection: it held no text, and the page's selection didn't change. " + voHandled)
	}
	sayVO(a, append(said, voiceOverSelectionWords[voiceOverSelected])...)
	if !voSetFieldSelection(a, t, el, ft, lo, hi) {
		return handled("VoiceOver stopped its text selection and said the text it holds, then \"selected\", but couldn't set the text field's selection: the page's selection is unchanged. " + voHandled)
	}
	p.picked, p.pickLo, p.pickHi = true, lo, hi
	return handled("VoiceOver stopped its text selection and said the text it holds, then \"selected\": that text is now the text field's selection in the page (as VoiceOver sets AXSelectedTextRange), so Delete, Command+C or typing act on it. " + voHandled)
}

// voSetFieldSelection sets text field el's real selection to [lo, hi), rune
// offsets in ft (its voFieldTextOf text), as VoiceOver setting the field's
// AXSelectedTextRange has Chromium select it in the document: an input's or
// text area's with setSelectionRange (UTF-16 offsets), a contenteditable's
// with a DOM Range. A contenteditable's text is NVDA's buffer lines
// (voRichFieldText), whose offsets don't map onto the DOM: the range runs
// from the text node character that is the field's (k+1)th non-space
// character, k the non-space characters before lo, to the one that is its
// mth, m those before hi (voSelectRangeJS). lo == hi collapses it. The
// field isn't focused (Chromium's set-selection action doesn't move focus;
// medium confidence). A change in the focused field is a page selection
// change NVDA's auto select detection hears in focus mode, as a script's
// setSelectionRange (autoselect.go); VoiceOver says nothing more for it. It
// reports whether the selection was set.
func voSetFieldSelection(a *announcer, t *voTree, el int, ft voFieldText, lo, hi int) bool {
	id := t.nodes[el].backend
	if id == 0 || !ft.ok {
		return false
	}
	lo, hi = min(max(lo, 0), len(ft.text)), min(max(hi, lo), len(ft.text))
	obj, err := resolveBackend(a.cdp, id, voGroupName)
	if err != nil || obj == "" {
		return false
	}
	defer a.cdp.Send("Runtime.releaseObjectGroup", map[string]any{"objectGroup": voGroupName}) //nolint:errcheck // best-effort cleanup
	nonSpace := func(r []rune) int {
		n := 0
		for _, c := range r {
			if !unicode.IsSpace(c) {
				n++
			}
		}
		return n
	}
	// Plain fields count UTF-16 units; a password field's bullets stand one
	// for each character.
	start, end := voUTF16Len(ft.text[:lo]), voUTF16Len(ft.text[:hi])
	if ft.protected {
		start, end = lo, hi
	}
	var ok bool
	js := fmt.Sprintf(voSelectRangeJS, start, end, nonSpace(ft.text[:lo]), nonSpace(ft.text[:hi]))
	if callOn(a, obj, js, &ok) != nil {
		return false
	}
	if ok {
		// The field's text is what VoiceOver heard: the selection isn't
		// said again from the page.
		if c := voiceOverCaretOf(a); c.OK && id == voFocusID(a) {
			noteVOHeard(a, c)
		}
	}
	return ok
}

// voSelectRangeJS sets the selection of the text field it is called on (see
// voSetFieldSelection): an input's or text area's from UTF-16 offset %[1]d to
// %[2]d, else from before its non-space character %[3]d (counted from 0) to
// after its non-space character %[4]d (counted from 1), the editor's text
// nodes walked in order.
const voSelectRangeJS = `function () {
  if (this.tagName === 'INPUT' || this.tagName === 'TEXTAREA') {
    try { this.setSelectionRange(%[1]d, %[2]d, 'forward'); } catch (e) { return false; }
    return true;
  }
  const lo = %[3]d, hi = %[4]d, doc = this.ownerDocument, s = doc.getSelection();
  if (!s) return false;
  const w = doc.createTreeWalker(this, NodeFilter.SHOW_TEXT);
  let n = 0, start = null, end = null, last = null;
  for (let t = w.nextNode(); t; t = w.nextNode()) {
    let i = 0;
    for (const ch of t.data) {
      if (!/\s/.test(ch)) {
        if (!start && n === lo) start = [t, i];
        n++;
        if (!end && n === hi) end = [t, i + ch.length];
      }
      i += ch.length;
    }
    last = t;
  }
  if (!last) return false;
  if (!start) start = [last, last.data.length];
  if (!end || hi <= lo) end = start;
  const r = doc.createRange();
  r.setStart(start[0], start[1]);
  r.setEnd(end[0], end[1]);
  s.removeAllRanges();
  s.addRange(r);
  return true;
}`

// voTextRotorUnits are the rotor's lists while VoiceOver interacts with a
// text field, ahead of the web lists: Apple's "Select text"
// (https://support.apple.com/guide/voiceover/mchlp2741/mac) has the Quick
// Nav rotor's "Characters, Words, Headings, Lines, or Static Text" lists,
// and its rotor page (mchlp2719) VO-Command-Left / Right choosing modes
// "such as Links, Window Spots, or Characters", which "depend on where the
// VoiceOver cursor is". Each is the voTextUnits command it reads by; its
// name is voWords[voTextRotorWords[…]] (low confidence on everything but the
// names: Apple prints no words, nor their order). "m" is the Misspelled
// list after them (Apple's "Find spelling and text formatting issues",
// vo14098: "The rotor lists every misspelled word"): the field's misspelled
// words (votextcheck.go), not a unit VO-C, VO-W or VO-L reads by.
var voTextRotorUnits = []string{"c", "w", "l", voTextRotorMisspelled}

// voTextRotorMisspelled is the Misspelled list's voTextRotorUnits entry.
const voTextRotorMisspelled = "m"

// voTextRotorWords are the voWords keys of voTextRotorUnits' names.
var voTextRotorWords = map[string]string{"c": "rotorCharacters", "w": "rotorWords", "l": "rotorLines", voTextRotorMisspelled: "rotorMisspelled"}

// voTextRotorUnit is the unit (a voTextRotorUnits command) the rotor's list
// name reads by, "" for a web list.
func voTextRotorUnit(name string) string {
	for _, u := range voTextRotorUnits {
		if voWords[voTextRotorWords[u]] == name {
			return u
		}
	}
	return ""
}

// voTextRotorNames are the rotor's text unit lists' names when VoiceOver's
// cursor interacts with a text field (cur.text.field), else none.
func voTextRotorNames(a *announcer) []string {
	if a.page == nil {
		return nil
	}
	cur := voCursorOf(a)
	if cur.control == "" || !cur.text.field {
		return nil
	}
	var out []string
	for _, u := range voTextRotorUnits {
		out = append(out, voWords[voTextRotorWords[u]])
	}
	return out
}

// voTextRotorField is the text field VoiceOver interacts with when the
// rotor is on one of its text units: its tree, element, the unit and true.
// The cursor must still be on it (focus moved elsewhere takes it off).
func voTextRotorField(a *announcer) (*voTree, int, string, bool) {
	if a.vo == nil || a.page == nil {
		return nil, -1, "", false
	}
	unit := voTextRotorUnit(a.vo.rotor)
	if unit == "" {
		return nil, -1, "", false
	}
	t, el, ok := voInteractedTextField(a)
	return t, el, unit, ok
}

// voInteractedTextField is the text field VoiceOver interacts with,
// whatever the rotor is on: its tree, element and true. The cursor must
// still be on it (focus moved elsewhere takes it off).
func voInteractedTextField(a *announcer) (*voTree, int, bool) {
	if a.vo == nil || a.page == nil {
		return nil, -1, false
	}
	cur := voCursorOf(a)
	if cur.control == "" || !cur.text.field {
		return nil, -1, false
	}
	t, err := buildVoTree(a)
	if err != nil || t.root < 0 {
		return nil, -1, false
	}
	n, ok := t.byID[cur.control]
	if !ok {
		return nil, -1, false
	}
	if cur.focus != 0 {
		if f, ok := t.byBackend[cur.focus]; ok {
			if it, _ := voLocate(t, f); it >= 0 && t.nodes[it].id != cur.control {
				return nil, -1, false // focus took the cursor off the field
			}
		}
	}
	el := voElementOf(t, n)
	if voInteractKindOf(a, t, el) != voTextControl {
		return nil, -1, false
	}
	return t, el, true
}

// voTextRotorStep is VO-Command-Down / Up, or arrow-key Quick Nav's Down /
// Up, with the rotor on a text unit while VoiceOver interacts with a text
// field: VoiceOver's position in its text moves to the next (down) or
// previous character, word or line, which it says as VO-C, VO-W or VO-L
// would, or misspelled word (the Misspelled list, voTextMisspelledStep),
// the boundary sound past either end. It reports false when the rotor
// isn't on a text unit there.
func voTextRotorStep(a *announcer, down bool) (string, bool) {
	t, el, unit, ok := voTextRotorField(a)
	if !ok {
		return "", false
	}
	cur := voCursorOf(a)
	ft := voFieldTextOf(a, t, el, &cur.text)
	if unit == voTextRotorMisspelled {
		return voTextMisspelledStep(a, ft, &cur.text, down), true
	}
	res, _, _ := voGranStep(a, ft, &cur.text, unit, 0, down, false, "by the rotor's "+a.vo.rotor+" list")
	return strings.TrimSuffix(*res, " "+voHandled), true // its callers add voHandled where they do
}

// voTextRotorPick is arrow-key Quick Nav's Shift-Down (pick) or Shift-Up
// with the rotor on a text unit while VoiceOver interacts with a text field
// (mchlp2741: "select an item by pressing Shift-Down Arrow", "To deselect an
// item, press Shift-Up Arrow"): the item read last (VoiceOver's position) is
// added to the field's real selection, or taken out of it, and said, then
// "selected" or "unselected", as VO-Return's echo. The selection grows from
// the one VO-Return or Shift-Down set last (voTextPos.picked). It reports
// false when the rotor isn't on a text unit there: the key goes on.
func voTextRotorPick(a *announcer, pick bool) (string, bool) {
	t, el, _, ok := voTextRotorField(a)
	if !ok {
		return "", false
	}
	p := &voCursorOf(a).text
	if !p.read {
		return "VoiceOver has read no item of the text field yet: there was nothing to " + map[bool]string{true: "select", false: "deselect"}[pick] + ", and nothing was said. " + voHandled, true
	}
	ft := voFieldTextOf(a, t, el, p)
	if !ft.ok {
		return "VoiceOver couldn't read the text field's text: nothing was said, and the page's selection didn't change. " + voHandled, true
	}
	at, end := min(max(p.at, 0), len(ft.text)), min(max(p.end, 0), len(ft.text))
	lo, hi := at, end
	if p.picked && !voPickStillSelected(a, t, el, ft, p) {
		p.picked = false // the text or the selection changed on the page since
	}
	if pick {
		if p.picked {
			lo, hi = min(p.pickLo, at), max(p.pickHi, end)
		}
	} else {
		if !p.picked || end <= p.pickLo || at >= p.pickHi {
			return "The item VoiceOver read isn't in the text field's selection: nothing was deselected, and nothing was said. " + voHandled, true
		}
		lo, hi = p.pickLo, p.pickHi
		switch {
		case at <= lo && end >= hi:
			hi = lo // all of it
		case at <= lo:
			lo = end
			for lo < hi && unicode.IsSpace(ft.text[lo]) {
				lo++ // the space between items goes with the item
			}
		default:
			hi = at // from the item on
			for hi > lo && unicode.IsSpace(ft.text[hi-1]) {
				hi--
			}
		}
	}
	said := voiceOverWordText(voSpeechOf(a), ft.text[at:end])
	if len(said) == 0 {
		said = []string{"blank"}
	}
	word := voiceOverSelectionWords[voiceOverSelected]
	if !pick {
		word = voiceOverSelectionWords[voiceOverUnselected]
	}
	sayVO(a, append(said, word)...)
	if !voSetFieldSelection(a, t, el, ft, lo, hi) {
		return "VoiceOver said the item, then \"" + word + "\", but couldn't set the text field's selection: the page's selection is unchanged. " + voHandled, true
	}
	p.picked, p.pickLo, p.pickHi = lo < hi, lo, hi
	if pick {
		return "VoiceOver added the item it read to the text field's selection in the page and said it, then \"selected\". " + voHandled, true
	}
	return "VoiceOver took the item it read out of the text field's selection in the page and said it, then \"unselected\". " + voHandled, true
}

// voPickStillSelected reports whether the page's selection in text field el
// is still the text [pickLo, pickHi) of ft that VO-Return or Shift-Down set,
// compared without white space as a contenteditable's text isn't the DOM's.
// Typing, Backspace, a click or Shift-arrows reaching the page change it.
func voPickStillSelected(a *announcer, t *voTree, el int, ft voFieldText, p *voTextPos) bool {
	id := t.nodes[el].backend
	if id == 0 || p.pickLo < 0 || p.pickHi > len(ft.text) || p.pickLo >= p.pickHi {
		return false
	}
	obj, err := resolveBackend(a.cdp, id, voGroupName)
	if err != nil || obj == "" {
		return false
	}
	defer a.cdp.Send("Runtime.releaseObjectGroup", map[string]any{"objectGroup": voGroupName}) //nolint:errcheck // best-effort cleanup
	var sel string
	const js = `function () {
  if (this.tagName === 'INPUT' || this.tagName === 'TEXTAREA') {
    try { return this.value.slice(this.selectionStart, this.selectionEnd); } catch (e) { return ''; }
  }
  const s = this.ownerDocument.getSelection();
  return s ? s.toString() : '';
}`
	if callOn(a, obj, js, &sel) != nil {
		return false
	}
	strip := func(s string) string { return strings.Join(strings.Fields(s), "") }
	return strip(sel) == strip(string(ft.text[p.pickLo:p.pickHi]))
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
