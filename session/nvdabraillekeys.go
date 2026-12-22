package session

import (
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// The keys of NVDA's braille display (Preset.NVDABraille), pressed with a
// press action's key written "braille:" and the command
// (nvdaBrailleCommands): globalCommands' braille scripts, as a display's
// driver binds its keys to them.
//
//   - braille:scrollBack / braille:scrollForward (braille_scrollBack,
//     braille_scrollForward: BrailleHandler.scrollBack / scrollForward,
//     BrailleBuffer.scrollBack / scrollForward): the window moves to the
//     previous or next one (_previousWindow, _nextWindow); where it can't,
//     the last region moves to its previous line (its end) or its next line
//     (regions[-1].previousLine() / nextLine()). A message up is scrolled
//     instead, its timeout starting again (_resetMessageTimer).
//   - braille:routing1 to braille:routingN, N the display's width
//     (braille_routeTo: BrailleHandler.routeTo, cell N-1): the region under
//     that cell of the window (BrailleBuffer.routeTo; a blank cell past the
//     text is the window's last) routes: an object region does its object's
//     default action (NVDAObjectRegion.routeTo, doAction), a text region
//     moves its cursor to the cell's character (TextInfoRegion.routeTo,
//     _routeToTextInfo), or, the cursor there already, activates the
//     position. Nothing is said, but with braille.speakOnRouting
//     (NVDASettings.BrailleSpeakOnRouting) the character is spelled. A
//     message up is dismissed (_dismissMessage).
//   - braille:previousLine / braille:nextLine (braille_previousLine,
//     braille_nextLine): the last region's previousLine(start=True) /
//     nextLine(). With braille.speakOnNavigatingByUnit
//     (NVDASettings.BrailleSpeakOnNavigatingByUnit) NVDA cancels its speech
//     and speaks the line (_speakOnNavigatingByUnit); else nothing is said.
//   - braille:toFocus (braille_toFocus): braille tethered to focus
//     (automatically), the display back on the focus.
//   - braille:dots1+2 (bk:dots, braille_dots), braille:space, and
//     braille:eraseLastCell (bk:dot7), braille:enter (bk:dot8),
//     braille:translate (bk:dot7+dot8): braille keyboard input
//     (braille.input.handler, brailleInput.py), its input table auto, for
//     English en-ueb-g1.ctb, uncontracted: each cell is translated as it
//     comes, the text it makes typed at once (sendChars, or emulated as a
//     key off a text field); a cell that makes none (the capital or number
//     sign) is spoken ("dot 6", speakTypedCharacters) and shown in the
//     field between ⣏ and ⣹ until the next cell.
//
// Each key (but one the display doesn't have) cancels NVDA's speech first,
// as a keyboard key does (inputCore.executeGesture), in input help too;
// the scroll keys don't with braille.interruptSpeechWhileScrolling
// disabled (NVDASettings.BrailleInterruptSpeechWhileScrolling,
// BrailleDisplayGesture._get_speechEffectWhenExecuted).
//
// They do nothing asleep (NVDA's scripts don't run in sleep mode), nor with
// the braille mode on speech output (that display isn't simulated). In
// input help they are described instead (the scroll keys,
// bypassInputHelp, still scroll). Braille display gestures aren't keyboard
// keys: they don't count as keys that dismiss a message
// (keyboardHandler.keyCounter).

// nvdaBrailleScript is the braille script a display key runs.
type nvdaBrailleScript int

const (
	nvdaBrailleScrollBack nvdaBrailleScript = iota
	nvdaBrailleScrollForward
	nvdaBrailleRouteTo
	nvdaBraillePreviousLine
	nvdaBrailleNextLine
	nvdaBrailleToFocus
	nvdaBrailleDots
	nvdaBrailleEraseLastCell
	nvdaBrailleEnter
	nvdaBrailleTranslate
)

// nvdaBrailleScriptDocs are the scripts' descriptions (globalCommands'),
// which input help says.
var nvdaBrailleScriptDocs = map[nvdaBrailleScript]string{
	nvdaBrailleScrollBack:    "Scrolls the braille display back",
	nvdaBrailleScrollForward: "Scrolls the braille display forward",
	nvdaBrailleRouteTo:       "Routes the cursor to or activates the object under this braille cell",
	nvdaBraillePreviousLine:  "Moves the braille display to the previous line",
	nvdaBrailleNextLine:      "Moves the braille display to the next line",
	nvdaBrailleToFocus:       "Moves the braille display to the current focus",
	nvdaBrailleDots:          "Inputs braille dots via the braille keyboard",
	nvdaBrailleEraseLastCell: "Erases the last entered braille cell or character",
	nvdaBrailleEnter:         "Translates any braille input and presses the enter key",
	nvdaBrailleTranslate:     "Translates any braille input",
}

// nvdaBrailleCommands are the display keys by name, as written after
// "braille:" (lower case).
var nvdaBrailleCommands = map[string]nvdaBrailleScript{
	"scrollback": nvdaBrailleScrollBack, "scrollforward": nvdaBrailleScrollForward,
	"previousline": nvdaBraillePreviousLine, "nextline": nvdaBrailleNextLine,
	"tofocus": nvdaBrailleToFocus, "eraselastcell": nvdaBrailleEraseLastCell,
	"enter": nvdaBrailleEnter, "translate": nvdaBrailleTranslate, "space": nvdaBrailleDots,
}

// nvdaBrailleKeyPrefix starts a display key's name.
const nvdaBrailleKeyPrefix = "braille:"

// nvdaBrailleKeyGuide lists the display keys, for a key that isn't one.
const nvdaBrailleKeyGuide = "braille:scrollBack, braille:scrollForward, braille:routing1 to braille:routing%d, braille:previousLine, braille:nextLine, braille:toFocus, braille:dots1+2 (any dots 1 to 8), braille:space, braille:eraseLastCell, braille:enter, braille:translate"

// nvdaBrailleKeyOf is key s as a display key: its script, the routing key's
// cell (1-based) or the dots typed (bit n-1 for dot n), and whether s is
// written as one at all ("braille:…"); bad is why it isn't a key the
// display has ("" when it is).
func nvdaBrailleKeyOf(s string) (script nvdaBrailleScript, arg int, isKey bool, bad string) {
	if len(s) < len(nvdaBrailleKeyPrefix) || !strings.EqualFold(s[:len(nvdaBrailleKeyPrefix)], nvdaBrailleKeyPrefix) {
		return 0, 0, false, ""
	}
	name := strings.ToLower(strings.TrimSpace(s[len(nvdaBrailleKeyPrefix):]))
	if sc, ok := nvdaBrailleCommands[name]; ok {
		return sc, 0, true, ""
	}
	if n, ok := strings.CutPrefix(name, "routing"); ok {
		cell, err := strconv.Atoi(n)
		if err != nil || cell < 1 {
			return 0, 0, true, fmt.Sprintf("%q isn't a routing key: write braille:routing1 for the first cell", s)
		}
		return nvdaBrailleRouteTo, cell, true, ""
	}
	if d, ok := strings.CutPrefix(name, "dots"); ok || strings.HasPrefix(name, "dot") {
		if !ok {
			d = strings.TrimPrefix(name, "dot")
		}
		dots := 0
		for _, r := range strings.ReplaceAll(strings.ReplaceAll(d, "+", ""), "-", "") {
			if r < '1' || r > '8' || dots&(1<<(r-'1')) != 0 {
				return 0, 0, true, fmt.Sprintf("%q isn't a braille keyboard chord: write the dots 1 to 8, each once, as braille:dots1+2", s)
			}
			dots |= 1 << (r - '1')
		}
		if dots == 0 {
			return 0, 0, true, fmt.Sprintf("%q has no dots: write them as braille:dots1+2, or braille:space for the space bar", s)
		}
		// bk:dot7, bk:dot8 and bk:dot7+dot8 have scripts of their own
		// (BrailleInputGesture's identifiers: the chord's own first).
		switch dots {
		case 1 << 6:
			return nvdaBrailleEraseLastCell, dots, true, ""
		case 1 << 7:
			return nvdaBrailleEnter, dots, true, ""
		case 1<<6 | 1<<7:
			return nvdaBrailleTranslate, dots, true, ""
		}
		return nvdaBrailleDots, dots, true, ""
	}
	return 0, 0, true, fmt.Sprintf("%q isn't one of the braille display's keys", s)
}

// nvdaBrailleDotNumbers is formatDotNumbers: the dots of cell, "1 2 4".
func nvdaBrailleDotNumbers(dots int) string {
	var out []string
	for d := range 8 {
		if dots&(1<<d) != 0 {
			out = append(out, strconv.Itoa(d+1))
		}
	}
	return strings.Join(out, " ")
}

// nvdaBrailleKey handles key s when it is one of NVDA's braille display
// keys ("braille:…"), and reports whether it was: with the display off it
// says there is none.
func nvdaBrailleKey(b *Browser, s string) (bool, *string, error) {
	script, arg, isKey, bad := nvdaBrailleKeyOf(s)
	if !isKey {
		return false, nil, nil
	}
	msg := func(m string) (bool, *string, error) { return true, &m, nil }
	a := b.announcer
	if a == nil || !b.nvdaBraille {
		return msg(fmt.Sprintf("There is no braille display here (the preset's NVDABraille is off), so %s did nothing.", s))
	}
	a.mu.Lock()
	if a.nvda == nil {
		a.nvda = nvdaOf(b)
	}
	processLocked(a)
	st := a.nvda
	size := nvdaBrailleSize(a)
	if bad != "" {
		a.mu.Unlock()
		return msg(bad + ". The braille display's keys are " + fmt.Sprintf(nvdaBrailleKeyGuide, size) + "; nothing happened.")
	}
	mode := modeOf(st)
	if mode != action.NVDAModeSleep && (script != nvdaBrailleRouteTo || arg <= size) && nvdaBrailleKeyCancelsSpeech(nvdaSettingsOf(st), script) {
		// inputCore.executeGesture: the gesture's speech effect, before
		// its script runs or input help describes it (asleep it raises
		// NoInputGestureAction first).
		nvdaBrailleCancelSpeech(a)
	}
	switch {
	case mode == action.NVDAModeSleep:
		a.mu.Unlock()
		return msg("NVDA is asleep (sleep mode): its braille commands don't run, so " + s + " did nothing.")
	case st.brailleConf.speechOutput:
		a.mu.Unlock()
		return msg("NVDA's braille mode is speech output (NVDA+Alt+T): its display shows NVDA's speech, which isn't simulated, so " + s + " did nothing.")
	case mode == action.NVDAModeInputHelp && script != nvdaBrailleScrollBack && script != nvdaBrailleScrollForward:
		onDemand(st, func() {
			switch script {
			case nvdaBrailleDots, nvdaBrailleEraseLastCell, nvdaBrailleEnter, nvdaBrailleTranslate:
				name := tr(a, "space")
				if arg != 0 {
					name = tr(a, "dot") + " " + nvdaBrailleDotNumbers(arg)
				}
				sayNVDA(a, name) // the braille keyboard gesture's displayName
			}
			sayNVDA(a, tr(a, nvdaBrailleScriptDocs[script]))
		})
		a.mu.Unlock()
		return msg("NVDA input help described this braille display key instead of performing it: nothing happened.")
	}
	if script == nvdaBrailleRouteTo && arg > size {
		a.mu.Unlock()
		return msg(fmt.Sprintf("The braille display has %d cells, so it has no routing key %d (braille:routing1 to braille:routing%d): nothing happened.", size, arg, size))
	}
	var result string
	var after func() (*string, error)
	var err error
	switch script {
	case nvdaBrailleScrollBack, nvdaBrailleScrollForward:
		result, err = nvdaBrailleScroll(a, script == nvdaBrailleScrollForward)
	case nvdaBrailleRouteTo:
		result, after, err = nvdaBrailleRoute(b, a, arg-1)
	case nvdaBraillePreviousLine:
		result, err = nvdaBrailleLineKey(a, false, true)
	case nvdaBrailleNextLine:
		result, err = nvdaBrailleLineKey(a, true, false)
	case nvdaBrailleToFocus:
		result, err = nvdaBrailleToFocusKey(a)
	default:
		result, after = nvdaBrailleInputKey(b, a, script, arg)
	}
	a.mu.Unlock()
	if err != nil {
		return true, nil, err
	}
	if after != nil {
		res, err := after()
		if err != nil {
			return true, nil, err
		}
		if res != nil {
			result += " " + *res
		}
	}
	return msg(result)
}

// nvdaBrailleKeyCancelsSpeech reports whether a display key running script
// cancels NVDA's speech under settings s (BrailleDisplayGesture's
// speechEffectWhenExecuted): every key does, as InputGesture's
// SPEECHEFFECT_CANCEL, but braille:scrollBack and braille:scrollForward
// with braille.interruptSpeechWhileScrolling disabled (None).
func nvdaBrailleKeyCancelsSpeech(s preset.NVDASettings, script nvdaBrailleScript) bool {
	if script == nvdaBrailleScrollBack || script == nvdaBrailleScrollForward {
		return preset.NVDABrailleInterruptsSpeechWhileScrolling(s)
	}
	return true
}

// nvdaBrailleCancelSpeech is speech.cancelSpeech for a display key or its
// script, with a's lock held. A display key isn't a keyboard key: it
// leaves nothing for the next one to resume say all from (skim reading is
// the keyboard's, browse.go).
func nvdaBrailleCancelSpeech(a *announcer) {
	st := a.nvda
	cut, fieldCut := st.sayAllCut, st.fieldSayAllCut
	cancelSpeechNVDA(a)
	st.sayAllCut, st.fieldSayAllCut = cut, fieldCut
}

// nvdaBrailleSpeaksUnit reports whether moving by line with the display
// speaks the line (braille.speakOnNavigatingByUnit, _speakOnNavigatingByUnit).
func nvdaBrailleSpeaksUnit(a *announcer) bool {
	return nvdaSettingsOf(a.nvda).BrailleSpeakOnNavigatingByUnit
}

// nvdaBrailleSpeakLine is _speakOnNavigatingByUnit in browse mode or review
// (in withReview), with a's lock held: NVDA's speech cancelled, then the
// line st's cursor is on in buf spoken as moving by line does
// (speakTextInfo by line, reason CARET: its indentation, the fields entered
// since from, the cursor's stack before the move, then its text). Reading
// by paragraph, the paragraph's lines, without indentation (reported by
// line only).
func nvdaBrailleSpeakLine(a *announcer, buf *vbuf, from []int) {
	st := a.nvda
	l := st.line
	first, last := nvdaBrailleUnit(a, buf, l)
	if first != last || nvdaSettingsOf(st).BrailleReadByParagraph {
		var items []string
		stack := nodesOf(buf, from)
		for i := first; i <= last; i++ {
			var said []string
			said, stack = speakSegsMarks(localeOf(a), buf, buf.lines[i].segs, stack, preset.BrowseCaret, &st.cell, &st.format)
			items = append(items, said...)
		}
		sayNVDA(a, items...)
		st.stack = backendIDs(buf, stack)
		return
	}
	items, stack := speakSegsMarks(localeOf(a), buf, buf.lines[l].segs, nodesOf(buf, from), preset.BrowseCaret, &st.cell, &st.format)
	items = append(indentationSpeech(a, buf.lines[l].indent, strings.TrimSpace(lineText(buf.lines[l])) == "", &st.browseIndent), items...)
	sayNVDA(a, items...)
	st.stack = backendIDs(buf, stack)
}

// nvdaBrailleLineSaid ends a line key's result: what NVDA said.
func nvdaBrailleLineSaid(spoke bool) string {
	if spoke {
		return " NVDA cancelled its speech and said the line (braille.speakOnNavigatingByUnit)."
	}
	return " Nothing was said (braille.speakOnNavigatingByUnit is off)."
}

// nvdaBrailleShown describes what the display shows now, for a result.
func nvdaBrailleShown(a *announcer) string {
	return fmt.Sprintf("%q", preset.NVDABrailleCellsOf(nvdaBrailleWindowText(a)))
}

// nvdaBrailleShowWindow adds what the display shows now to what a said.
func nvdaBrailleShowWindow(a *announcer) {
	if t := nvdaBrailleWindowText(a); t != "" {
		a.said = append(a.said, preset.Announcement{Text: t, NVDABraille: true})
	}
}

// nvdaBrailleScroll is braille_scrollForward (forward) or
// braille_scrollBack, with a's lock held.
func nvdaBrailleScroll(a *announcer, forward bool) (string, error) {
	st := &a.nvda.braille
	size := nvdaBrailleSize(a)
	nvdaBrailleMessageEnded(a)
	way := map[bool]string{false: "back", true: "forward"}[forward]
	if st.msg {
		// The message buffer scrolls; its TextRegion has no lines.
		nvdaBrailleResetMessageTimer(a)
		pan, ok := nvdaBraillePrevious(st.msgText, st.msgPan, size, 0, 0)
		if forward {
			pan, ok = nvdaBrailleNext(st.msgText, st.msgPan, size)
		}
		if !ok {
			return fmt.Sprintf("NVDA's braille display shows a message, already at its %s (%s): it didn't move; the message stays its timeout again.", map[bool]string{false: "start", true: "end"}[forward], nvdaBrailleShown(a)), nil
		}
		st.msgPan = pan
		nvdaBrailleShowWindow(a)
		return fmt.Sprintf("NVDA's braille display scrolled %s through the message it shows, to %s; the message stays its timeout again.", way, nvdaBrailleShown(a)), nil
	}
	if st.shown == "" {
		return "NVDA's braille display shows nothing yet: nothing happened.", nil
	}
	if forward {
		if pan, ok := nvdaBrailleNext(st.shown, st.pan, size); ok {
			st.pan = pan
			nvdaBrailleShowWindow(a)
			return nvdaBraillePanned(a, way), nil
		}
		res, err := nvdaBrailleLineKey(a, true, false)
		return "NVDA's braille display already showed the end of what it shows, so it moved to the next line (the last region's nextLine): " + res, err
	}
	if pan, ok := nvdaBraillePrevious(st.shown, st.pan, size, st.hardLeft, st.marker); ok {
		st.pan = pan
		nvdaBrailleShowWindow(a)
		return nvdaBraillePanned(a, way), nil
	}
	res, err := nvdaBrailleLineKey(a, false, false)
	return "NVDA's braille display already showed the start of what it shows, so it moved to the previous line's end (the last region's previousLine): " + res, err
}

// nvdaBraillePanned is the result for the main buffer's window panned way.
func nvdaBraillePanned(a *announcer, way string) string {
	st := &a.nvda.braille
	end, _ := preset.NVDABrailleWindowEnd(st.shown, st.pan, nvdaBrailleSize(a))
	return fmt.Sprintf("NVDA's braille display scrolled %s to cells %d-%d of the %d it holds: %s. Nothing was said, and no cursor moved.", way, st.pan+1, end, preset.NVDABrailleLength(st.shown), nvdaBrailleShown(a))
}

// nvdaBrailleLastRegion is the main buffer's last region, and whether it
// has one.
func nvdaBrailleLastRegion(a *announcer) (nvdaBrailleRegion, bool) {
	r := a.nvda.braille.regions
	if len(r) == 0 || a.nvda.braille.shown == "" {
		return nvdaBrailleRegion{}, false
	}
	return r[len(r)-1], true
}

// nvdaBrailleLineKey moves the display's last region to its next line
// (next: nextLine, at the last line to its end) or its previous one
// (previousLine: to the line's start with start, else to the end, the
// character before the region's line), with a's lock held: a text field's
// caret, browse mode's caret or the review cursor moves there
// (_setCursor), and the display shows the line. With
// braille.speakOnNavigatingByUnit on (off by default) NVDA cancels its
// speech and speaks the line (_speakOnNavigatingByUnit); else nothing is
// said. An object region has no lines.
func nvdaBrailleLineKey(a *announcer, next, start bool) (string, error) {
	r, ok := nvdaBrailleLastRegion(a)
	if !ok {
		if a.nvda.braille.shown != "" {
			return "What NVDA's braille display shows has no region with lines: nothing happened.", nil
		}
		return "NVDA's braille display shows nothing yet: nothing happened.", nil
	}
	st := a.nvda
	speak := nvdaBrailleSpeaksUnit(a)
	said := nvdaBrailleLineSaid(speak)
	switch r.kind {
	case nvdaRegionField:
		c := caretOf(a)
		if !c.OK || c.Rich || focusNodeOf(a) != r.node {
			return "Moving a rich text editor's caret by braille line isn't simulated (or the field lost focus): nothing happened.", nil
		}
		text := []rune(c.Text)
		lines := fieldLines(text, nvdaBrailleFieldUnit(a, c).Wraps)
		li := fieldLineAt(lines, nvdaBrailleCaretPos(c))
		to := -1
		switch {
		case next && li+1 < len(lines):
			to = lines[li+1].start
		case next:
			to = lines[li].end // collapsed to the line's end
		case start && li > 0:
			to = lines[li-1].start
		case !start && lines[li].start > 0:
			to = lines[li].start - 1
		}
		if to < 0 {
			return "The focused field's caret is on its first line already: nothing happened.", nil
		}
		if speak {
			// Say all stops before the caret moves: it stays where braille
			// put it, not back at say all's mark.
			nvdaBrailleCancelSpeech(a)
		}
		nvdaBrailleSetFieldCaret(a, text, to)
		if speak {
			// The field's line at the caret, as moving the caret by line
			// reads it.
			// (By paragraph, reading by paragraph: the reading unit.)
			if after := caretOf(a); after.OK {
				kind := editMoveLine
				if nvdaSettingsOf(st).BrailleReadByParagraph {
					kind = editMoveParagraph
				}
				speakEdit(a, kind, c, after)
			}
		}
		return "NVDA moved the focused field's caret there; its braille display shows " + nvdaBrailleShown(a) + "." + said, nil
	case nvdaRegionBrowse:
		if modeOf(st) != action.NVDAModeBrowse {
			return "NVDA isn't in browse mode any more: nothing happened.", nil
		}
		buf, err := vbufFor(a)
		if err != nil {
			return "", err
		}
		if speak && (next || nvdaBrailleUnitStart(a, buf, st.line) > 0) {
			nvdaBrailleCancelSpeech(a) // before the cursor moves, as in a field
		}
		from := st.stack
		if !nvdaBrailleMoveLine(a, buf, next, start) {
			return "NVDA's browse mode caret is on the document's first line already: nothing happened.", nil
		}
		nvdaBrailleCaretMoved(a, buf)
		if speak {
			nvdaBrailleSpeakLine(a, buf, from)
		}
		return "NVDA moved its browse mode caret there; its braille display shows " + nvdaBrailleShown(a) + "." + said, nil
	case nvdaRegionReview:
		full, err := vbufFor(a)
		if err != nil {
			return "", err
		}
		moved := false
		nvdaBrailleAutoTether(a, true) // the review cursor moves (api.setReviewPosition)
		withReview(st, func() {
			rbuf := reviewText(a, st, full)
			if len(rbuf.lines) == 0 {
				return
			}
			if speak && (next || nvdaBrailleUnitStart(a, rbuf, st.line) > 0) {
				nvdaBrailleCancelSpeech(a)
			}
			from := st.stack
			if moved = nvdaBrailleMoveLine(a, rbuf, next, start); moved {
				nvdaBrailleCursorMoved(a, rbuf)
				if speak {
					nvdaBrailleSpeakLine(a, rbuf, from)
				}
			}
		})
		if !moved {
			return "NVDA's review cursor is on the first line already: nothing happened.", nil
		}
		return "NVDA moved its review cursor there; its braille display shows " + nvdaBrailleShown(a) + "." + said, nil
	}
	return "The braille display's last region is an object's, which has no lines: nothing happened.", nil
}

// nvdaBrailleMoveLine moves a's cursor (browse mode's, or the review
// cursor's in withReview) in buf to the next reading unit's start (next;
// at the last, to the end of its own), to the previous one's start (start)
// or to the previous one's last character, and reports whether it moved.
// The reading unit is the line, or with braille.readByParagraph the
// paragraph (nvdaBrailleUnit).
func nvdaBrailleMoveLine(a *announcer, buf *vbuf, next, start bool) bool {
	st := a.nvda
	if len(buf.lines) == 0 {
		return false
	}
	l := min(max(st.line, 0), len(buf.lines)-1)
	first, last := nvdaBrailleUnit(a, buf, l)
	switch {
	case next && last+1 < len(buf.lines):
		setCursor(st, buf, last+1, 0)
	case next:
		setCursor(st, buf, last, 0)
		st.offset = utf8.RuneCountInString(lineText(buf.lines[last]))
	case first == 0:
		return false
	case start:
		prev, _ := nvdaBrailleUnit(a, buf, first-1)
		setCursor(st, buf, prev, 0)
	default:
		setCursor(st, buf, first-1, 0)
		st.offset = max(0, utf8.RuneCountInString(lineText(buf.lines[first-1]))-1)
	}
	if s, ok := segAt(buf, st.line, st.offset); ok {
		st.stack = backendIDs(buf, segStack(buf, s))
	}
	return true
}

// nvdaBrailleCaretMoved is browse mode's caret set by braille
// (CursorManagerRegion._setCursor: obj.selection = info, _set_selection
// with reason CARET): the review cursor follows it, the page scrolls to it,
// and the display shows its line.
func nvdaBrailleCaretMoved(a *announcer, buf *vbuf) {
	st := a.nvda
	st.caretByFocus = false
	reviewFollow(st)
	nvdaScrollToCaret(a, buf)
	nvdaBrailleCursorMoved(a, buf)
}

// nvdaBrailleSetFieldCaret puts the focused field's caret at offset to
// (runes) of its text (TextInfo.updateCaret), and shows its region again
// (the caret event's handleCaretMove), the review cursor following.
func nvdaBrailleSetFieldCaret(a *announcer, text []rune, to int) {
	u := utf16Offset(text, max(0, min(to, len(text))))
	callOnFocus(a, fmt.Sprintf(`function () { if (typeof this.setSelectionRange === 'function') this.setSelectionRange(%d, %d); }`, u, u), nil) //nolint:errcheck // best effort: the display shows where the caret is
	nvdaBrailleCaret(a, nil)
	reviewFollowField(a)
}

// nvdaBrailleRoute is braille_routeTo on the window's cell (0-based), with
// a's lock held: it reports what happened, and what to do once the lock is
// released (activating browse mode's position goes through the Enter key).
func nvdaBrailleRoute(b *Browser, a *announcer, cell int) (string, func() (*string, error), error) {
	st := a.nvda
	bst := &st.braille
	// BrailleHandler.routeTo: automatic scrolling stops.
	if nvdaBrailleScrolling(st, clock()) {
		st.brailleScrollPending = time.Time{}
	}
	nvdaBrailleMessageEnded(a)
	if bst.msg {
		// The message's TextRegion routes nowhere; the message goes.
		bst.msg = false
		if bst.shown != "" {
			nvdaBrailleShowWindow(a)
			return "NVDA dismissed the braille message (a routing key dismisses it): its display shows " + nvdaBrailleShown(a) + " again. Nothing was said.", nil, nil
		}
		return "NVDA dismissed the braille message (a routing key dismisses it). Nothing was said.", nil, nil
	}
	if bst.shown == "" {
		return "NVDA's braille display shows nothing yet: nothing happened.", nil, nil
	}
	size := nvdaBrailleSize(a)
	end, _ := preset.NVDABrailleWindowEnd(bst.shown, bst.pan, size)
	if n := len(bst.regions); n > 0 && end >= len([]rune(preset.NVDABrailleCellsOf(bst.shown))) {
		// Every region ends with a blank cell the trimmed text lacks: the
		// window's last cell, where a key past the text lands.
		end = min(max(end, bst.regions[n-1].end), bst.pan+size)
	}
	// windowPosToBufferPos: a cell past the window's text is its last.
	pos := min(bst.pan+cell, end-1)
	var r nvdaBrailleRegion
	found := false
	for _, reg := range bst.regions {
		if pos >= reg.start && pos < reg.end {
			r, found = reg, true
			break
		}
	}
	if !found {
		return fmt.Sprintf("Routing key %d is on text with nothing to route to: nothing happened.", cell+1), nil, nil
	}
	cells := []rune(preset.NVDABrailleCellsOf(bst.shown))
	under := ""
	if pos < len(cells) {
		under = string(cells[pos])
	}
	switch r.kind {
	case nvdaRegionObject:
		if !r.acts || r.node == 0 {
			return fmt.Sprintf("Routing key %d is on an object with no default action (NVDAObjectRegion.routeTo's doAction does nothing for it): nothing happened.", cell+1), nil, nil
		}
		if err := nvdaBrailleActivate(a, r.node); err != nil {
			return "", nil, err
		}
		return fmt.Sprintf("NVDA did the default action of the object under routing key %d (NVDAObjectRegion.routeTo: doAction), as a click on it; what the page does in response is heard as usual. NVDA itself said nothing.", cell+1), nil, nil
	}
	off := r.offs[min(pos-r.start, len(r.offs)-1)]
	if r.kind == nvdaRegionField && r.inLen > 0 && pos-r.start >= r.inStart && pos-r.start < r.inStart+r.inLen {
		// TextInfoRegion.routeTo: a cell of the untranslated braille moves
		// the input's cursor, not the caret.
		in := &st.braille.input
		in.cursor = max(0, min(pos-r.start-r.inStart-1, len(in.cells)-in.start))
		nvdaBrailleCaret(a, nil)
		return fmt.Sprintf("NVDA moved the braille input's cursor to the cell under routing key %d: its braille display shows %s. Nothing was said.", cell+1, nvdaBrailleShown(a)), nil, nil
	}
	line := r.lineAt(pos - r.start) // the line of buf (browse mode, review) it is on
	atCursor := false
	if c := bst.cursor; c >= r.start && c < r.end && c-r.start < len(r.offs) {
		atCursor = r.offs[c-r.start] == off && r.lineAt(c-r.start) == line
	}
	speak := nvdaSettingsOf(st).BrailleSpeakOnRouting
	switch r.kind {
	case nvdaRegionField:
		c := caretOf(a)
		if !c.OK || focusNodeOf(a) != r.node {
			return "The field the braille display shows doesn't have focus any more: nothing happened.", nil, nil
		}
		if c.Rich {
			return "Routing the caret in a rich text editor isn't simulated: nothing happened.", nil, nil
		}
		if atCursor {
			// TextInfo.activate: a click at the position.
			if err := nvdaBrailleActivate(a, r.node); err != nil {
				return "", nil, err
			}
			return fmt.Sprintf("Routing key %d is on the caret already, so NVDA activated the position (TextInfo.activate, a click there): the caret stayed. Nothing was said.", cell+1), nil, nil
		}
		text := []rune(c.Text)
		nvdaBrailleSetFieldCaret(a, text, off)
		if speak && off < len(text) {
			saySpelling(a, string(text[off]), false)
		}
		return fmt.Sprintf("NVDA routed the focused field's caret to the character under routing key %d (%q): its braille display shows %s.%s", cell+1, under, nvdaBrailleShown(a), nvdaBrailleRoutingSaid(speak)), nil, nil
	case nvdaRegionBrowse:
		if modeOf(st) != action.NVDAModeBrowse {
			return "NVDA isn't in browse mode any more: nothing happened.", nil, nil
		}
		if atCursor {
			// TextInfo.activate: browse mode's _activatePosition, as Enter.
			after := func() (*string, error) {
				_, res, err := nvdaKey(b, "Enter")
				return res, err
			}
			return fmt.Sprintf("Routing key %d is on the browse mode caret already, so NVDA activated the position there (_activatePosition, as Enter does).", cell+1), after, nil
		}
		buf, err := vbufFor(a)
		if err != nil {
			return "", nil, err
		}
		if line < 0 || line >= len(buf.lines) {
			return "The line the braille display shows isn't in the document any more: nothing happened.", nil, nil
		}
		setCursor(st, buf, line, 0)
		st.offset = off
		if s, ok := segAt(buf, st.line, st.offset); ok {
			st.stack = backendIDs(buf, segStack(buf, s))
		}
		nvdaBrailleCaretMoved(a, buf)
		if speak {
			sayNVDA(a, spellCharAt(a, buf, st.line, []rune(lineText(buf.lines[st.line])), st.offset)...)
		}
		return fmt.Sprintf("NVDA routed its browse mode caret to the character under routing key %d (%q): its braille display shows %s.%s", cell+1, under, nvdaBrailleShown(a), nvdaBrailleRoutingSaid(speak)), nil, nil
	case nvdaRegionReview:
		rbuf := r.buf
		if rbuf == nil || line < 0 || line >= len(rbuf.lines) {
			return "The review cursor's line isn't there any more: nothing happened.", nil, nil
		}
		if atCursor {
			s, ok := segAt(rbuf, line, off)
			n := -1
			if ok {
				n = s.node
			}
			for n >= 0 && (rbuf.nodes[n].ax.BackendNodeID == 0 || rbuf.nodes[n].internal == "StaticText") {
				n = rbuf.nodes[n].parent
			}
			if n < 0 {
				return fmt.Sprintf("Routing key %d is on the review cursor already, and there is nothing there to activate: nothing happened.", cell+1), nil, nil
			}
			if err := callOnNode(a, rbuf, n, activateJS, nil); err != nil {
				return "", nil, err
			}
			moved, err := nvdaBrailleReviewRouteCaret(a, rbuf, line, off)
			if err != nil {
				return "", nil, err
			}
			return fmt.Sprintf("Routing key %d is on the review cursor already, so NVDA activated the position there (TextInfo.activate).%s Nothing was said.", cell+1, moved), nil, nil
		}
		nvdaBrailleAutoTether(a, true) // the review cursor moves (api.setReviewPosition)
		withReview(st, func() {
			setCursor(st, rbuf, line, 0)
			st.offset = off
			nvdaBrailleCursorMoved(a, rbuf)
			if speak {
				sayNVDA(a, spellCharAt(a, rbuf, st.line, []rune(lineText(rbuf.lines[st.line])), st.offset)...)
			}
		})
		moved, err := nvdaBrailleReviewRouteCaret(a, rbuf, line, off)
		if err != nil {
			return "", nil, err
		}
		return fmt.Sprintf("NVDA routed its review cursor to the character under routing key %d (%q): its braille display shows %s.%s%s", cell+1, under, nvdaBrailleShown(a), moved, nvdaBrailleRoutingSaid(speak)), nil, nil
	}
	return fmt.Sprintf("Routing key %d is on text with nothing to route to: nothing happened.", cell+1), nil, nil
}

// nvdaBrailleRoutingSaid ends a routing result: what NVDA said.
func nvdaBrailleRoutingSaid(speak bool) string {
	if speak {
		return " NVDA spelled the character (braille.speakOnRouting)."
	}
	return " Nothing was said (braille.speakOnRouting is off)."
}

// nvdaBrailleActivate does the default action of the element with
// backendDOMNodeId id, as browse mode activates (activateJS: focused, and
// clicked unless it takes typed text).
func nvdaBrailleActivate(a *announcer, id int) error {
	if a.cdp == nil || id == 0 {
		return nil
	}
	defer a.cdp.Send("Runtime.releaseObjectGroup", map[string]any{"objectGroup": reportGroup}) //nolint:errcheck // best-effort cleanup
	obj, err := resolveBackend(a.cdp, id, reportGroup)
	if err != nil || obj == "" {
		return err
	}
	var discard any
	return callOn(a, obj, activateJS, &discard)
}

// nvdaBrailleToFocusKey is braille_toFocus, with a's lock held: braille is
// tethered to focus (automatically); with braille tethered to review
// NVDA moves the navigator object to the focus instead
// (navigatorObject_toFocus); else the display goes back to the focus: the
// window on it again when the display shows it, else the focus shown anew
// (handleGainFocus).
func nvdaBrailleToFocusKey(a *announcer) (string, error) {
	st := a.nvda
	// NVDA's script starts with setTether(FOCUS, auto=True).
	nvdaBrailleAutoTether(a, false)
	if st.brailleConf.tether == tetherReview {
		res, err := reviewKey(a, st, navToFocus, 0)
		if err != nil {
			return "", err
		}
		return "Braille is tethered to review, so NVDA moved its navigator object to the focus (navigatorObject_toFocus): " + res, nil
	}
	bst := &st.braille
	if r, ok := nvdaBrailleLastRegion(a); ok && !r.review && r.kind != nvdaRegionReview && r.kind != nvdaRegionText {
		size := nvdaBrailleSize(a)
		scroll := preset.NVDABrailleFocusContextOf(nvdaSettingsOf(st)) == preset.NVDABrailleContextScroll
		pan := nvdaBrailleFocusWindow(bst.shown, r.start, bst.hardLeft, size, bst.marker, scroll)
		if bst.cursor >= 0 {
			pan = nvdaBrailleScrollTo(bst.shown, pan, bst.cursor, size, bst.hardLeft, bst.marker)
		}
		bst.pan = pan
		nvdaBrailleMessageEnded(a)
		if !bst.msg {
			nvdaBrailleShowWindow(a)
		}
		return "NVDA's braille display went back to the focus: it shows " + nvdaBrailleShown(a) + ". Nothing was said.", nil
	}
	if modeOf(st) == action.NVDAModeBrowse || modeOf(st) == action.NVDAModeReview && st.before == action.NVDAModeBrowse {
		buf, err := vbufFor(a)
		if err != nil {
			return "", err
		}
		bst.regions = nil // a new object
		nvdaBrailleLine(a, buf, st.line, st.offset, false)
	} else if a.last != nil {
		bst.regions = nil
		nvdaBrailleFocusFrom(a, a.last, nil)
	}
	return "NVDA's braille display went back to the focus: it shows " + nvdaBrailleShown(a) + ". Nothing was said.", nil
}
