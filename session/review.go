package session

import (
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"sync"
	"unicode/utf8"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/nvdalocale"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// The simulated NVDA's review cursor and navigator object (review.py and
// globalCommands' script_review_* / script_navigatorObject_*), in every mode
// NVDA takes keys in, on its desktop keyboard layout (the numpad; see
// laptop.go for the laptop one):
//
//   - Review modes: object review (the default) reads the navigator
//     object's text, document review the whole page (NVDA's virtual buffer),
//     screen review what NVDA's display model gets from Chrome's window,
//     which draws its text without it (blank). NVDA+Numpad7 / NVDA+Numpad1
//     switch to the next / previous one ("Document review").
//   - Following: moving the browse mode cursor moves the review cursor with
//     it, in document review (handleCaretMove switches to it); moving focus
//     makes the focused element the navigator object, with the review
//     cursor on it, at a text field's caret, in object review in focus mode
//     (api.setNavigatorObject); a key the focused field has in focus mode
//     moves it with the caret, in object review on that field
//     (handleCaretMove). A field is reviewed by line, as Chromium draws it
//     (reviewCursor.followFocus and followCaret, on by default). It moves
//     lazily, when a review key next needs it.
//   - Object navigation: NVDA+Numpad8 / 2 / 4 / 6 to the parent, first
//     child, previous and next object, NVDA+Numpad3 / 9 the next / previous
//     in a flattened view, NVDA+Numpad5 the current one, NVDA+NumpadMinus
//     to focus, NVDA+Shift+NumpadMinus moving focus to it, NVDA+NumpadEnter
//     activating what is at the review cursor. In simple review mode
//     (reviewCursor.simpleReviewMode, on by default) layout objects
//     (unnamed sections, paragraphs, groupings, …) are skipped, as their
//     content isn't; with it off NVDA+Numpad8 / 2 / 4 / 6 walk the plain
//     tree, layout objects included. The flattened view is simple always.
//   - Copying: NVDA+F9 marks the start, NVDA+Shift+F9 goes back to it, and
//     NVDA+F10 selects up to the review cursor (document review), then,
//     pressed again right after, copies it.
//   - NVDA+Shift+F reports the formatting at the review cursor.
//
//
// Outside the page (NVDA's own windows, a JavaScript dialog, Chrome's UI)
// and above the page's document (Chrome's window) the same commands work
// over a window's object tree: see winreview.go.
//
// The "Review" NVDA mode is document review (VoiceOver is unaffected); its other
// keys do what they did in the mode NVDA was in.

// cursorState is a reading cursor in the virtual buffer.
type cursorState struct {
	line, offset, anchor int
	url                  string
	stack                []int
	path                 []cursorAncestor // see nvdaState.path
}

func saveCursor(st *nvdaState) cursorState {
	return cursorState{line: st.line, offset: st.offset, anchor: st.anchor, url: st.url, stack: st.stack, path: st.path}
}

func loadCursor(st *nvdaState, c cursorState) {
	st.line, st.offset, st.anchor, st.url, st.stack, st.path = c.line, c.offset, c.anchor, c.url, c.stack, c.path
}

// withReview runs fn with the review cursor standing in for the browse mode
// cursor (the helpers that read and move move st's cursor), then puts the
// browse mode cursor back.
func withReview(st *nvdaState, fn func()) {
	browse := saveCursor(st)
	loadCursor(st, st.review)
	was := st.braille.reviewing
	st.braille.reviewing = true // what it reads is the review cursor's, for NVDA's braille (nvdabraille.go)
	defer func() {
		st.review = saveCursor(st)
		loadCursor(st, browse)
		st.braille.reviewing = was
	}()
	fn()
}

// The review modes, in NVDA's order (review.modes).
const (
	reviewObject   = "object"
	reviewDocument = "document"
	reviewScreen   = "screen"
)

var reviewModeLabels = []struct{ id, label string }{
	{reviewObject, "Object review"}, {reviewDocument, "Document review"}, {reviewScreen, "Screen review"},
}

func reviewModeOf(st *nvdaState) string {
	if st.reviewMode == "" {
		return reviewObject
	}
	return st.reviewMode
}

// reviewMark is the start marked for copying: a position in the review text
// of a review mode (and, in object review, of a navigator object), and the
// range NVDA+F10 selected from it, if it did.
type reviewMark struct {
	mode     string
	nav      int
	pos      int
	selected *selection
}

// enterReview turns review mode on, remembering the mode NVDA was in:
// document review, the review cursor where the browse mode cursor is, or
// else at focus. NVDA says "Document review", the review mode's name.
func enterReview(a *announcer, st *nvdaState) {
	if modeOf(st) == action.NVDAModeReview {
		return
	}
	st.before = modeOf(st)
	st.mode = action.NVDAModeReview
	st.inReview = true
	nvdaBrailleAutoTether(a, true)
	st.reviewMode, st.reviewStale = reviewDocument, false
	if st.before == action.NVDAModeBrowse {
		st.review, st.nav = saveCursor(st), 0
	} else if a != nil {
		withReview(st, func() { cursorToFocus(a) })
	}
	if a != nil {
		reviewMessageNVDA(a, tr(a, "Document review"))
	}
}

// leaveReview turns review mode off, back in the mode NVDA was in. The
// review cursor stays in document review.
func leaveReview(st *nvdaState) {
	st.mode = st.before
	if st.mode == action.NVDAModeReview {
		st.mode = st.reviewBase // from sleep, input help or pass-through over review mode
	}
	st.reviewBase = ""
	switch st.mode {
	case "", action.NVDAModeReview, action.NVDAModeOneKeyPass, action.NVDAModeInputHelp:
		st.mode = action.NVDAModeFocus
	}
	st.before = ""
	st.inReview = false
}

// stackOver keeps the mode to go back to as sleep, input help or one-key
// pass-through is entered, just before st.mode is set to it: the mode NVDA
// is in, or, from review mode, Review, the browse or focus mode under it
// kept as reviewBase. From one of those three, what it goes back to stays,
// so none of them is ever gone back to. In NVDA they aren't modes (sleep is
// the app module's sleepMode, input help inputCore's isInputHelpActive,
// pass-through one key's), and none changes the tree interceptor's
// passThrough, browse or focus mode.
func stackOver(st *nvdaState) {
	switch m := modeOf(st); m {
	case action.NVDAModeSleep, action.NVDAModeInputHelp, action.NVDAModeOneKeyPass:
	case action.NVDAModeReview:
		st.reviewBase, st.before = st.before, m
	default:
		st.before = m
	}
}

// unstack leaves sleep, input help or one-key pass-through for the mode
// stackOver kept: review mode, back over the browse or focus mode it was
// over, or that mode, focus mode for none.
func unstack(st *nvdaState) {
	st.mode, st.before = st.before, ""
	switch st.mode {
	case action.NVDAModeReview:
		st.before, st.reviewBase = st.reviewBase, ""
	case "", action.NVDAModeSleep, action.NVDAModeOneKeyPass, action.NVDAModeInputHelp:
		st.mode = action.NVDAModeFocus
	}
}

// baseMode is NVDA's mode, in review mode the browse or focus mode under
// it (the tree interceptor's passThrough).
func baseMode(st *nvdaState) action.NVDAMode {
	if modeOf(st) == action.NVDAModeReview {
		if st.before == "" {
			return action.NVDAModeFocus
		}
		return st.before
	}
	return modeOf(st)
}

// reviewCommand is one of NVDA's review cursor and object navigation
// commands.
type reviewCommand int

const (
	reviewNone reviewCommand = iota
	reviewPreviousLine
	reviewCurrentLine
	reviewNextLine
	reviewTop
	reviewBottom
	reviewPreviousWord
	reviewCurrentWord
	reviewNextWord
	reviewPreviousCharacter
	reviewCurrentCharacter
	reviewNextCharacter
	reviewStartOfLine
	reviewEndOfLine
	reviewPreviousPage
	reviewNextPage
	reviewSayAll
	reviewModeNext
	reviewModePrevious
	navCurrent
	navParent
	navFirstChild
	navPrevious
	navNext
	navNextInFlow
	navPreviousInFlow
	navToFocus
	navMoveFocus
	reviewActivate
	reviewMarkStart
	reviewMoveToMark
	reviewCopy
	reviewFormatting
	reviewSelectionStart
	reviewSelectionEnd
	// reviewSymbol is review_currentSymbol, which NVDA binds no key to (see
	// globalreport.go).
	reviewSymbol
	// reviewLineStart and reviewLineEnd are review_readFromLineStart and
	// review_readToLineEnd (NVDA 2027.2's _reviewLineHelper with
	// _LinePart.START and END), unbound too: the review cursor's line from
	// its start up to the review cursor, or from the review cursor to its
	// end (see lineCut).
	reviewLineStart
	reviewLineEnd
)

// reviewKeys are the commands' desktop keys, in NVDA's gesture notation.
var reviewKeys = sync.OnceValue(func() map[string]reviewCommand {
	m := map[string]reviewCommand{}
	for g, c := range map[string]reviewCommand{
		"numpad7": reviewPreviousLine, "numpad8": reviewCurrentLine, "numpad9": reviewNextLine,
		"shift+numpad7": reviewTop, "shift+numpad9": reviewBottom,
		"numpad4": reviewPreviousWord, "numpad5": reviewCurrentWord, "numpad6": reviewNextWord,
		"numpad1": reviewPreviousCharacter, "numpad2": reviewCurrentCharacter, "numpad3": reviewNextCharacter,
		"shift+numpad1": reviewStartOfLine, "shift+numpad3": reviewEndOfLine,
		"NVDA+pageUp": reviewPreviousPage, "NVDA+pageDown": reviewNextPage, "numpadPlus": reviewSayAll,
		"NVDA+numpad7": reviewModeNext, "NVDA+numpad1": reviewModePrevious,
		"NVDA+numpad5": navCurrent, "NVDA+numpad8": navParent, "NVDA+numpad2": navFirstChild,
		"NVDA+numpad4": navPrevious, "NVDA+numpad6": navNext,
		"NVDA+numpad3": navNextInFlow, "NVDA+numpad9": navPreviousInFlow,
		"NVDA+numpadMinus": navToFocus, "NVDA+shift+numpadMinus": navMoveFocus,
		"NVDA+numpadEnter": reviewActivate,
		"NVDA+f9":          reviewMarkStart, "NVDA+shift+f9": reviewMoveToMark, "NVDA+f10": reviewCopy,
		"NVDA+shift+f":  reviewFormatting,
		"NVDA+alt+home": reviewSelectionStart, "NVDA+alt+end": reviewSelectionEnd,
	} {
		m[gestureID(parseKey(g))] = c
	}
	return m
})

// reviewCommandOf is the review command bound to k (a desktop key).
func reviewCommandOf(k key) reviewCommand {
	return reviewKeys()[gestureID(k)]
}

// reviewKey performs review command cmd and returns the result to report.
// repeats counts the presses of the same key just before (NVDA+F10's second
// press copies; the current line, word and character are spelled on the
// second and third; NVDA+Numpad5 spells the navigator object on the second
// and copies it on the third; NVDA+Shift+NumpadMinus moves the caret to the
// review cursor from the second, see navrepeat.go).
func reviewKey(a *announcer, st *nvdaState, cmd reviewCommand, repeats int) (string, error) {
	var result string
	var err error
	run := func() { result, err = reviewRun(a, st, cmd, repeats) }
	switch cmd {
	case reviewCurrentLine, reviewCurrentWord, reviewCurrentCharacter, reviewSayAll, navCurrent, reviewFormatting, reviewSymbol,
		reviewLineStart, reviewLineEnd:
		// Commands that report something: spoken in on-demand speech mode too.
		onDemand(st, run)
	default:
		run()
	}
	return result, err
}

func reviewRun(a *announcer, st *nvdaState, cmd reviewCommand, repeats int) (string, error) {
	const moved = "NVDA's review cursor read this: focus, the page and the browse mode cursor didn't move."
	const navMoved = "NVDA's navigator object moved: focus, the page and the browse mode cursor didn't move."
	full, err := vbufFor(a)
	if err != nil {
		return "", err
	}
	// The navigator object up in Chrome's window, above the page's document
	// (see winreview.go).
	if ok, msg, err := pageWindowReview(a, st, cmd, repeats); ok || err != nil {
		return msg, err
	}
	if st.reviewStale {
		// Focus moved since: the review cursor goes to it (followFocus).
		st.reviewStale = false
		reviewAt(a, st, full, navNode(a, st, full))
	}
	switch cmd {
	case reviewModeNext, reviewModePrevious:
		return switchReviewMode(a, st, full, cmd == reviewModeNext), nil
	case navCurrent:
		if repeats > 0 { // spelled on the second press, copied on the third
			return navCurrentRepeat(a, st, full, repeats)
		}
		navigate(a, st, full, cmd)
		return navMoved, nil
	case navParent, navFirstChild, navPrevious, navNext, navNextInFlow, navPreviousInFlow, navToFocus:
		navigate(a, st, full, cmd)
		return navMoved, nil
	case navMoveFocus:
		if repeats > 0 { // the caret to the review cursor
			return caretToReview(a, st, full)
		}
		return moveFocusToNavigator(a, st, full)
	case reviewActivate:
		return activateReview(a, st, full)
	case reviewMarkStart, reviewMoveToMark, reviewCopy:
		return reviewCopyCommand(a, st, full, cmd, repeats > 0)
	case reviewSelectionStart, reviewSelectionEnd:
		return reviewToSelection(a, st, full, cmd == reviewSelectionEnd)
	case reviewFormatting:
		defer a.cdp.Send("Runtime.releaseObjectGroup", map[string]any{"objectGroup": reportGroup}) //nolint:errcheck // best-effort cleanup
		// Pressed twice, a browseable message; three times, nothing
		// (script_reportFormatting).
		if repeats > 1 {
			return formattingResult(false, repeats), nil
		}
		n := reviewNodeAt(a, st, full)
		if n < 0 || full.nodes[n].ax.BackendNodeID == 0 {
			messageNVDA(a, tr(a, "No formatting information"))
			return formattingResult(false, repeats), nil
		}
		id, err := resolveBackend(a.cdp, full.nodes[n].ax.BackendNodeID, reportGroup)
		if err != nil {
			return "", err
		}
		shown, err := reportOrShowFormatting(a, id, repeats, false, false) // the review text: no paragraph indentation
		if err != nil {
			return "", err
		}
		return formattingResult(shown, repeats), nil
	case reviewSymbol:
		var shown bool
		withReview(st, func() { shown = reviewCurrentSymbol(a, reviewText(a, st, full), st.line, st.offset, repeats) })
		if shown {
			return browseableResult("the character at its review cursor and its symbol replacement"), nil
		}
		return "NVDA reported this; nothing changed, and the key didn't reach the page.", nil
	}
	result := moved
	withReview(st, func() {
		buf := reviewText(a, st, full)
		if len(buf.lines) == 0 {
			sayNVDA(a, tr(a, "blank"))
			return
		}
		last := len(buf.lines) - 1
		text := []rune(lineText(buf.lines[st.line]))
		switch cmd {
		case reviewPreviousLine, reviewCurrentLine, reviewNextLine, reviewTop, reviewBottom, reviewSayAll,
			reviewCurrentWord, reviewCurrentCharacter, reviewLineStart, reviewLineEnd:
			// NVDA tethers braille to review where the review cursor moves or its
			// line, word or character is read (_reviewLineHelper, the current word
			// and character scripts' handleReviewMove, setReviewPosition); reads of
			// the position alone (api.getReviewPosition) don't.
			nvdaBrailleAutoTether(a, true)
		}
		switch cmd {
		case reviewPreviousLine:
			if st.line == 0 {
				reviewMessageNVDA(a, tr(a, "Top"))
				speakLine(a, buf, 0)
			} else {
				speakLine(a, buf, st.line-1)
			}
		case reviewCurrentLine:
			if repeats > 0 { // spelled in its languages, with character descriptions from the third press
				spellRange(a, buf, st.line, 0, -1, repeats > 1)
			} else {
				speakLine(a, buf, st.line)
			}
		case reviewLineStart, reviewLineEnd:
			// The review cursor stays (_reviewLineHelper reads a copy).
			from, to := lineCut(cmd == reviewLineEnd, st.offset, len(text))
			if repeats > 0 { // spelled in its languages, with character descriptions from the third press
				spellRange(a, buf, st.line, from, to, repeats > 1)
			} else {
				sayLineCut(a, buf, st.line, from, to, &st.stack, &st.cell, &st.format, &st.browseIndent)
			}
		case reviewNextLine:
			if st.line == last {
				reviewMessageNVDA(a, tr(a, "Bottom"))
				speakLine(a, buf, last)
			} else {
				speakLine(a, buf, st.line+1)
			}
		case reviewTop:
			speakLine(a, buf, 0)
		case reviewBottom:
			speakLine(a, buf, last)
		case reviewPreviousCharacter:
			if st.offset == 0 {
				reviewMessageNVDA(a, tr(a, "Left"))
			} else {
				st.offset--
			}
			sayNVDA(a, spellCharAt(a, buf, st.line, text, st.offset)...)
		case reviewCurrentCharacter:
			switch {
			case repeats == 0 || st.offset >= len(text):
				sayNVDA(a, spellCharAt(a, buf, st.line, text, st.offset)...)
			case repeats == 1: // its character description, in its language
				spellRange(a, buf, st.line, st.offset, st.offset+1, true)
			default: // its value: "97," then the hexadecimal spelled ("0", "x", "6", "1")
				c := text[st.offset]
				sayNVDA(a, strconv.Itoa(int(c))+",")
				saySpelling(a, "0x"+strconv.FormatInt(int64(c), 16), false)
			}
		case reviewNextCharacter:
			if st.offset+1 >= len(text) {
				reviewMessageNVDA(a, tr(a, "Right"))
			} else {
				st.offset++
			}
			sayNVDA(a, spellCharAt(a, buf, st.line, text, st.offset)...)
		case reviewStartOfLine:
			st.offset = 0
			sayNVDA(a, spellCharAt(a, buf, st.line, text, 0)...)
		case reviewEndOfLine:
			st.offset = max(0, len(text)-1)
			sayNVDA(a, spellCharAt(a, buf, st.line, text, st.offset)...)
		case reviewCurrentWord:
			start, end := browseWordAt(reviewWordUnit(st), buf, st.line, text, st.offset)
			if repeats > 0 {
				spellRange(a, buf, st.line, start, start+utf8.RuneCountInString(wordText(text, start, end)), repeats > 1) // in its language
			} else {
				sayNVDA(a, browseWordSpeech(a, buf, st.line, text, start, end)...)
			}
		case reviewPreviousWord, reviewNextWord:
			reviewWord(a, buf, cmd == reviewNextWord)
		case reviewPreviousPage, reviewNextPage:
			// A virtual buffer has no page unit (browse mode emulates pages
			// with lines), so NVDA's review page commands report this.
			reviewMessageNVDA(a, tr(a, "Movement by page not supported"))
		case reviewSayAll:
			// By reading chunk, as the caret's say all (sayAll's
			// _ReviewTextReader): sentences from the review position on,
			// the review cursor moving to each. Numpad plus starts it from
			// a script (startedFromScript): when the speech mode drops its
			// speech anyway, the review cursor stays (see stallSayAll).
			st.sayAllScript, st.sayAllWaiting = true, sayAllNotWaiting
			defer sayAllProfile(st)() // its profile while it reads (see profiles.go): its synthesizer may be No speech
			if sayAllDropped(st, true) {
				stallSayAll(a, sayAllNotWaiting) // review say all: no caret skim reading resumes it
				result = stalledResult(st, "its review cursor")
				break
			}
			n := 0
			for _, c := range readingChunks(buf, st.line, max(st.offset, 0), last) {
				sayRange(a, buf, c.l0, c.o0, c.l1, c.o1, true)
				n++
			}
			result = fmt.Sprintf("NVDA read %d %s with the review cursor's say all; focus, the page and the browse mode cursor didn't move.", n, sayAllUnits(nvdaSettingsOf(st)))
		}
		switch cmd {
		case reviewPreviousCharacter, reviewNextCharacter, reviewStartOfLine, reviewEndOfLine, reviewPreviousWord, reviewNextWord:
			// The review cursor moved within (or off) its line:
			// handleReviewMove updates its region, the cursor marked
			// (nvdabraille.go).
			nvdaBrailleCursorMoved(a, buf)
		}
	})
	return result, nil
}

// reviewText is the text the review cursor reads in st's review mode, with
// the review cursor (standing in for st's cursor, see withReview) fitted
// into it: the navigator object's lines in object review, the whole buffer
// in document review, none in screen review.
func reviewText(a *announcer, st *nvdaState, full *vbuf) *vbuf {
	if url := a.page.URL(); url != st.url && sameDocument(st.url, url) {
		st.url = url // its fragment alone changed: the same document
	} else if url != st.url {
		st.line, st.offset, st.anchor, st.stack, st.url = 0, 0, 0, nil, url // another document
	}
	switch reviewModeOf(st) {
	case reviewDocument:
		if n, ok := full.byBackend[st.anchor]; ok && st.anchor != 0 {
			if l, ok := full.lineOf[n]; ok {
				st.line = l
			}
		}
		st.line = max(0, min(st.line, len(full.lines)-1))
		if len(full.lines) > 0 {
			st.offset = max(0, min(st.offset, utf8.RuneCountInString(lineText(full.lines[st.line]))-1))
		}
		return full
	case reviewScreen:
		sub := *full
		sub.lines = nil
		st.line, st.offset = 0, 0
		return &sub
	}
	sub := reviewObjectText(a, full, navNode(a, st, full))
	// The line the anchor starts, unless the review cursor's line does
	// already: a field's lines all start with it.
	if st.anchor != 0 && (st.line < 0 || st.line >= len(sub.lines) || len(sub.lines[st.line].segs) == 0 ||
		full.nodes[sub.lines[st.line].segs[0].node].ax.BackendNodeID != st.anchor) {
		for l, line := range sub.lines {
			if len(line.segs) > 0 && full.nodes[line.segs[0].node].ax.BackendNodeID == st.anchor {
				st.line = l
				break
			}
		}
	}
	st.line = max(0, min(st.line, len(sub.lines)-1))
	if len(sub.lines) > 0 {
		st.offset = max(0, min(st.offset, utf8.RuneCountInString(lineText(sub.lines[st.line]))-1))
	}
	return sub
}

// objectText is buf with only the lines (and parts of lines) inside node n:
// object n's text. A field that is the object itself (an edit field, a
// link) is its text alone, as its own text is all the object has.
func objectText(buf *vbuf, n int) *vbuf {
	sub := *buf
	sub.lines = nil
	for _, l := range buf.lines {
		var segs []vbufSeg
		for _, s := range l.segs {
			if !buf.isInside(s.node, n) {
				continue
			}
			if s.node == n && s.field {
				if t := buf.nodes[n].field.Content; t != "" {
					segs = append(segs, vbufSeg{node: n, text: t})
				}
				continue
			}
			segs = append(segs, s)
		}
		if len(segs) > 0 {
			sub.lines = append(sub.lines, vbufLine{segs: segs})
		}
	}
	return &sub
}

// reviewObjectText is object n's text as object review reads it: the
// focused text field's (not a rich text editor's) as Chromium gives it
// NVDA, its IAccessibleText, a line for each line drawn (its line breaks
// and where it wraps, see fieldLines); any other object's, objectText.
func reviewObjectText(a *announcer, buf *vbuf, n int) *vbuf {
	c, ok := focusedFieldCaret(a, buf, n)
	if !ok {
		return objectText(buf, n)
	}
	return fieldReviewText(buf, n, c)
}

// fieldReviewText is field n's text c as object review reads it, a line
// for each line drawn.
func fieldReviewText(buf *vbuf, n int, c fieldCaret) *vbuf {
	sub := *buf
	sub.lines = nil
	text := []rune(c.Text)
	// Its text inside it, as a textarea's is (no "out of edit").
	node := n
	for m := range buf.nodes {
		if buf.nodes[m].internal == "StaticText" && buf.isInside(m, n) {
			node = m
			break
		}
	}
	for _, l := range fieldLines(text, c.Wraps) {
		sub.lines = append(sub.lines, vbufLine{segs: []vbufSeg{{node: node, text: string(text[l.start:l.end]), at: l.start}}})
	}
	return &sub
}

// focusedFieldCaret is the focused text field's text and caret (caretOf)
// when object n is that field: false for another object, a rich text
// editor, or a field with no caret to read.
func focusedFieldCaret(a *announcer, buf *vbuf, n int) (fieldCaret, bool) {
	if a == nil || a.last == nil || a.cdp == nil || n < 0 || n >= len(buf.nodes) {
		return fieldCaret{}, false
	}
	id := buf.nodes[n].ax.BackendNodeID
	if id == 0 || id != a.last.NodeID || !preset.NVDAEditable(a.last) {
		return fieldCaret{}, false
	}
	c := caretOf(a)
	if !c.OK || c.Rich {
		return fieldCaret{}, false
	}
	return c, true
}

// fieldReviewPos is rune offset pos of field text (laid out with wraps) as
// object review has it: its line, and its offset in that line.
func fieldReviewPos(text []rune, wraps []int, pos int) (int, int) {
	lines := fieldLines(text, wraps)
	pos = min(max(pos, 0), len(text))
	l := fieldLineAt(lines, pos)
	return l, pos - lines[l].start
}

// navNode is the navigator object's node: the one st.nav names, else in
// document review the object at the review cursor, else the focused
// element, else the document.
func navNode(a *announcer, st *nvdaState, buf *vbuf) int {
	if n, ok := buf.byBackend[st.nav]; ok && st.nav != 0 {
		return n
	}
	if reviewModeOf(st) == reviewDocument && len(buf.lines) > 0 {
		var n = -1
		withReview(st, func() {
			l := max(0, min(st.line, len(buf.lines)-1))
			if s, ok := segAt(buf, l, st.offset); ok {
				n = s.node
			}
		})
		for n >= 0 && (buf.nodes[n].ax.BackendNodeID == 0 || presType(buf, n) == presLayout) {
			n = objParent(buf, n)
		}
		if n >= 0 {
			return n
		}
	}
	if a.last != nil {
		if n, ok := buf.byBackend[a.last.NodeID]; ok {
			return n
		}
	}
	return 0
}

// reviewAt puts the review cursor on object n, as NVDA does when the
// navigator object moves (api.setNavigatorObject): at the object's place in
// the document in document review; in object review at its caret
// (review.getObjectPosition's POSITION_CARET): the focused text field's,
// else its text's start.
func reviewAt(a *announcer, st *nvdaState, buf *vbuf, n int) {
	if st.winNav.focusID == pageFocusID {
		st.winNav = winNavState{} // back on the page's objects, focus there
	}
	if n >= 0 && n < len(buf.nodes) {
		st.nav = buf.nodes[n].ax.BackendNodeID
	}
	withReview(st, func() {
		st.url = a.page.URL()
		switch reviewModeOf(st) {
		case reviewDocument:
			for m := n; m >= 0; m = buf.nodes[m].parent {
				if l, ok := buf.lineOf[m]; ok {
					setCursor(st, buf, l, segOffset(buf, l, m))
					st.stack = backendIDs(buf, buf.stackOf(m))
					return
				}
			}
		case reviewObject:
			// Its text is read inside it: the object itself isn't entered.
			sub, l, off := objectText(buf, n), 0, 0
			if c, ok := focusedFieldCaret(a, buf, n); ok {
				sub = fieldReviewText(buf, n, c)
				l, off = fieldReviewPos([]rune(c.Text), c.Wraps, caretEnd(c))
			}
			setCursor(st, sub, l, off)
			st.stack = backendIDs(buf, append(buf.stackOf(n), n))
			return
		}
		st.line, st.offset, st.anchor = 0, 0, 0
	})
}

// reviewFollow moves the review cursor where the browse mode cursor is
// (followCaret), switching object review to document review as NVDA's
// handleCaretMove does; screen review doesn't follow.
func reviewFollow(st *nvdaState) {
	if reviewModeOf(st) == reviewScreen || !nvdaSettingsOf(st).FollowCaret {
		return
	}
	if st.winNav.focusID == pageFocusID {
		st.winNav = winNavState{} // the navigator back in the page, at the caret
	}
	st.reviewMode, st.review, st.nav, st.reviewStale = reviewDocument, saveCursor(st), 0, false
}

// reviewFollowField moves the review cursor to the focused field's caret
// after a key the field had in focus mode (review.handleCaretMove, from
// event_caret and the editable text scripts): only with followCaret on, in
// object review with the field the navigator object. It moves lazily, when
// a review key next needs it (reviewAt).
func reviewFollowField(a *announcer) {
	st := a.nvda
	if st == nil || a.last == nil || a.last.NodeID == 0 || !preset.NVDAEditable(a.last) || !nvdaSettingsOf(st).FollowCaret {
		return
	}
	if reviewModeOf(st) != reviewObject || (st.nav != 0 && st.nav != a.last.NodeID) {
		return
	}
	st.nav, st.reviewStale = a.last.NodeID, true
}

// reviewToFocus makes the focused element the navigator object, the review
// cursor going to it when next used (followFocus). In focus mode document
// review becomes object review, as there is no document to review then
// (api.setNavigatorObject, #3320).
func reviewToFocus(st *nvdaState, fe *preset.FocusedElement) {
	if fe == nil || fe.NodeID == 0 || !nvdaSettingsOf(st).FollowFocus {
		return
	}
	st.nav, st.reviewStale = fe.NodeID, true
	if reviewModeOf(st) == reviewDocument && modeOf(st) == action.NVDAModeFocus {
		st.reviewMode = reviewObject
	}
}

// switchReviewMode switches to the next or previous review mode, saying its
// name ("Document review") and the line at the review cursor, now at the
// navigator object; at either end, "No next review mode" / "No previous
// review mode".
func switchReviewMode(a *announcer, st *nvdaState, buf *vbuf, next bool) string {
	i := slices.IndexFunc(reviewModeLabels, func(m struct{ id, label string }) bool { return m.id == reviewModeOf(st) })
	if next {
		i++
	} else {
		i--
	}
	if i < 0 || i >= len(reviewModeLabels) {
		if next {
			reviewMessageNVDA(a, tr(a, "No next review mode"))
		} else {
			reviewMessageNVDA(a, tr(a, "No previous review mode"))
		}
		return "NVDA's review mode didn't change."
	}
	n := navNode(a, st, buf)
	st.reviewMode = reviewModeLabels[i].id
	st.winNav.docMode = ""
	nvdaBrailleAutoTether(a, true) // the user moved the navigator object
	reviewAt(a, st, buf, n)
	reviewMessageNVDA(a, tr(a, reviewModeLabels[i].label))
	withReview(st, func() {
		text := reviewText(a, st, buf)
		if len(text.lines) == 0 {
			sayNVDA(a, tr(a, "blank"))
			return
		}
		items, _ := speakSegs(localeOf(a), text, text.lines[st.line].segs, nodesOf(text, st.stack), preset.BrowseCaret, &st.cell)
		sayNVDA(a, items...)
	})
	return fmt.Sprintf("NVDA's review cursor is in %s now.", reviewModeLabels[i].label)
}

// Object navigation's view of the buffer: the accessibility tree's objects
// (ignored nodes are passed through; inline text boxes aren't objects), each
// content or layout as NVDA's presentationType has it.

const (
	presContent = iota
	presLayout
)

// presType is whether object n is content or layout to NVDA: text with
// something in it, the document and any other object are content; empty
// text, generic containers, paragraphs and, unnamed, groupings, regions,
// forms, frames and property pages are layout.
func presType(buf *vbuf, n int) int {
	node := buf.nodes[n]
	switch node.internal {
	case "RootWebArea":
		return presContent
	case "StaticText", "ListMarker":
		if node.field.Name == "" {
			return presLayout
		}
		return presContent
	case "LineBreak", "InlineTextBox":
		return presLayout
	}
	f := node.field
	switch f.Role {
	case "", "generic", "none", "presentation", "paragraph":
		return presLayout
	case "group", "region", "form", "iframe", "tabpanel", "rowgroup":
		if f.Name == "" && f.Description == "" {
			return presLayout
		}
	}
	return presContent
}

// objChildren are object n's children, ignored nodes' children in their
// place.
func objChildren(buf *vbuf, n int) []int {
	var out []int
	for _, c := range buf.nodes[n].children {
		switch {
		case buf.nodes[c].ax.Ignored:
			out = append(out, objChildren(buf, c)...)
		case buf.nodes[c].internal == "InlineTextBox":
		default:
			out = append(out, c)
		}
	}
	return out
}

func objParent(buf *vbuf, n int) int {
	p := buf.nodes[n].parent
	for p >= 0 && buf.nodes[p].ax.Ignored {
		p = buf.nodes[p].parent
	}
	return p
}

// objSibling is the object after (or before) n among its parent's.
func objSibling(buf *vbuf, n int, previous bool) int {
	p := objParent(buf, n)
	if p < 0 {
		return -1
	}
	sibs := objChildren(buf, p)
	i := slices.Index(sibs, n)
	switch {
	case i < 0:
		return -1
	case previous && i > 0:
		return sibs[i-1]
	case !previous && i+1 < len(sibs):
		return sibs[i+1]
	}
	return -1
}

func objEdgeChild(buf *vbuf, n int, last bool) int {
	c := objChildren(buf, n)
	if len(c) == 0 {
		return -1
	}
	if last {
		return c[len(c)-1]
	}
	return c[0]
}

// findSimpleNext is NVDAObject._findSimpleNext: the next (or previous)
// content object in simple review mode, looking into layout objects.
func findSimpleNext(buf *vbuf, n int, useChild, useParent, previous bool) int {
	if useChild {
		if c := objEdgeChild(buf, n, previous); c >= 0 {
			if presType(buf, c) == presContent {
				return c
			}
			if f := findSimpleNext(buf, c, true, false, previous); f >= 0 {
				return f
			}
		}
	}
	if next := objSibling(buf, n, previous); next >= 0 {
		if presType(buf, next) == presContent {
			return next
		}
		if f := findSimpleNext(buf, next, true, false, previous); f >= 0 {
			return f
		}
	}
	if useParent {
		for p := objParent(buf, n); p >= 0 && presType(buf, p) != presContent; p = objParent(buf, p) {
			if next := findSimpleNext(buf, p, false, false, previous); next >= 0 {
				return next
			}
		}
	}
	return -1
}

func simpleParent(buf *vbuf, n int) int {
	p := objParent(buf, n)
	for p >= 0 && presType(buf, p) != presContent {
		p = objParent(buf, p)
	}
	return p
}

func simpleEdgeChild(buf *vbuf, n int, last bool) int {
	c := objEdgeChild(buf, n, last)
	if c < 0 {
		return -1
	}
	if presType(buf, c) == presContent {
		return c
	}
	return findSimpleNext(buf, c, true, false, last)
}

// NVDA+Numpad8 / 2 / 4 / 6's steps: in simple review mode the simple
// parent, first child, previous and next object; with it off the plain
// tree's (globalCommands' script_navigatorObject_parent / firstChild /
// previous / next), which stay among an object's siblings.

func navParentOf(buf *vbuf, n int, simple bool) int {
	if simple {
		return simpleParent(buf, n)
	}
	return objParent(buf, n)
}

func navFirstChildOf(buf *vbuf, n int, simple bool) int {
	if simple {
		return simpleEdgeChild(buf, n, false)
	}
	return objEdgeChild(buf, n, false)
}

func navSiblingOf(buf *vbuf, n int, previous, simple bool) int {
	if simple {
		return findSimpleNext(buf, n, false, true, previous)
	}
	return objSibling(buf, n, previous)
}

// navigate moves the navigator object and says the object it lands on, as
// speakObject does with OutputReason.FOCUS, or NVDA's message when there is
// nowhere to go. navCurrent reports it instead, with OutputReason.QUERY
// (preset.NVDAReportFocus): Chromium's focused state only on the focus,
// its off screen state, a table's size. The flattened view (NVDA+Numpad3 /
// 9) is simple whatever the setting, as NVDA's nextInFlow / previousInFlow
// are.
func navigate(a *announcer, st *nvdaState, buf *vbuf, cmd reviewCommand) {
	cur := navNode(a, st, buf)
	simple := nvdaSettingsOf(st).SimpleReviewMode
	to := -1
	switch cmd {
	case navCurrent:
		obj := withDialogText(a, objectElement(buf, cur))
		// A table's size (its aria-rowcount / aria-colcount when positive,
		// else its grid's), which NVDA says only for a query.
		if f := buf.nodes[cur].field; slices.Contains(tableRoles, f.Role) {
			obj.TableRows, obj.TableColumns = f.Rows, f.Columns
		}
		// A table cell's place, for its coordinates text (aria-colindextext /
		// aria-rowindextext), which the query says as NVDA+Tab's does.
		obj.TableCell = buf.nodes[cur].field.Cell
		obj.Unfocused = !chromiumFocused(a, buf, cur)
		if err := callOnNode(a, buf, cur, offscreenJS, &obj.Offscreen); err != nil {
			obj.Offscreen = false
		}
		sayNVDA(a, preset.NVDAReportFocus(localeOf(a), settingsOf(a), obj)...)
		st.cell = preset.NVDAReportFocusCell(obj, st.cell)
		return
	case navToFocus:
		sayNVDA(a, tr(a, "Move to focus"))
		to = 0
		if a.last != nil {
			if n, ok := buf.byBackend[a.last.NodeID]; ok {
				to = n
			}
		}
	case navParent:
		if to = navParentOf(buf, cur, simple); to < 0 && buf.nodes[cur].parent < 0 && a.cdp != nil {
			// The document's parents are Chrome's (see winreview.go).
			navUpToChrome(a, st, simple)
			return
		} else if to < 0 {
			reviewMessageNVDA(a, tr(a, "No containing object"))
			return
		}
	case navFirstChild:
		if to = navFirstChildOf(buf, cur, simple); to < 0 {
			reviewMessageNVDA(a, tr(a, "No objects inside"))
			return
		}
	case navNext, navPrevious:
		if to = navSiblingOf(buf, cur, cmd == navPrevious, simple); to < 0 {
			if cmd == navNext {
				reviewMessageNVDA(a, tr(a, "No next"))
			} else {
				reviewMessageNVDA(a, tr(a, "No previous"))
			}
			return
		}
	case navNextInFlow:
		to = simpleEdgeChild(buf, cur, false)
		if to < 0 {
			to = findSimpleNext(buf, cur, false, false, false)
		}
		for p := cur; to < 0 && p >= 0; {
			p = simpleParent(buf, p)
			if p >= 0 {
				to = findSimpleNext(buf, p, false, false, false)
			}
		}
		if to < 0 {
			reviewMessageNVDA(a, tr(a, "No next"))
			return
		}
	case navPreviousInFlow:
		if to = findSimpleNext(buf, cur, false, true, true); to >= 0 {
			for c := simpleEdgeChild(buf, to, true); c >= 0; c = simpleEdgeChild(buf, to, true) {
				to = c
			}
		} else if to = simpleParent(buf, cur); to < 0 {
			reviewMessageNVDA(a, tr(a, "No previous"))
			return
		}
	}
	nvdaBrailleAutoTether(a, true) // the user moved the navigator object
	reviewAt(a, st, buf, to)
	fe := withDialogText(a, objectElement(buf, to))
	sayNVDA(a, preset.AnnounceNVDA(localeOf(a), settingsOf(a), fe, nil)...)
	nvdaBrailleNavigator(a, fe) // NVDA's braille display, when on (nvdabraille.go)
}

// chromiumFocused reports whether Chromium gives object n the focused state
// (STATE_SYSTEM_FOCUSED): n is its focus (the focused element's active
// descendant when it has one, the document with nothing focused), or n is
// the selected option or menu item of a single-select list box or menu
// whose parent is the focus (mirroring its selection to focus).
func chromiumFocused(a *announcer, buf *vbuf, n int) bool {
	if n < 0 || n >= len(buf.nodes) {
		return false
	}
	focus := 0
	if fe := a.last; fe != nil && !fe.Ignored {
		focus = fe.NodeID
		if ad := fe.ActiveDescendant; ad != nil && !ad.Missing && !ad.Ignored && ad.NodeID != 0 {
			focus = ad.NodeID
		}
	}
	isFocus := func(i int) bool {
		if focus == 0 {
			return buf.nodes[i].internal == "RootWebArea"
		}
		return buf.nodes[i].ax.BackendNodeID == focus
	}
	if isFocus(n) {
		return true
	}
	f := buf.nodes[n].field
	if !slices.Contains([]string{"option", "menuitem", "menuitemcheckbox", "menuitemradio"}, f.Role) || f.Selected == nil || !*f.Selected {
		return false
	}
	p := buf.nodes[n].parent
	if p < 0 {
		return false
	}
	c := buf.nodes[p].field
	return (c.Role == "listbox" || c.Role == "menu") && !c.Multiselectable &&
		buf.nodes[p].parent >= 0 && isFocus(buf.nodes[p].parent)
}

// withDialogText gives fe, an object of NVDA's buffer NVDA speaks as an
// object (object navigation, NVDA+B), the message text NVDA's Dialog
// overlay gives an alert, alert dialog or native <dialog> with no
// description of its own (objectDialogText), read from Chromium's tree:
// object speech reads it, the buffer's own speech doesn't. It returns fe.
func withDialogText(a *announcer, fe *preset.FocusedElement) *preset.FocusedElement {
	if a == nil || a.cdp == nil || fe == nil {
		return fe
	}
	fe.NVDADialogText = objectDialogText(a.cdp, derefString(fe.Role), fe.NodeID, derefString(fe.Description))
	return fe
}

// objectElement is object n as an element NVDA speaks: its role, name, value,
// description, states and position from the buffer (the document named by
// its title).
func objectElement(buf *vbuf, n int) *preset.FocusedElement {
	f := buf.nodes[n].field
	role, name, value, desc := f.Role, f.Name, f.Value, f.Description
	if buf.nodes[n].internal == "RootWebArea" {
		role = "document"
	}
	if buf.voiceOver && name == "" && voIsImage(role) {
		// An unnamed image in VoiceOver's buffer: its URL tail, which its
		// content holds (browseField, voImageURLName), is what Chromium
		// hands VoiceOver as its description, so a find command or Quick
		// Nav landing on it says it as the cursor does.
		name = f.Content
	}
	state := f.AXState
	state.SamePage = false // a browse mode buffer's, which objects don't have
	fe := &preset.FocusedElement{Name: &name, AXState: state, NodeID: buf.nodes[n].ax.BackendNodeID, InTreeGrid: f.InTreeGrid}
	// NVDA's FOCUSABLE: Chromium's focusable state, or ia2Web's for an
	// xml-roles gridcell. Without it NVDA never says "not selected" for it
	// (a grid row, or a mail list's, with aria-selected but no tabindex).
	fe.Unfocusable = !isFocusable(buf, n) && !xmlGridCell(buf, n) && !activeDescendantTarget(buf, n)
	// Chrome's image annotation, which both readers' buffers have (voimage.go);
	// in NVDA's, an image's role description is in its AXState already.
	fe.VoiceOverImageAnnotation = f.VoiceOverImageAnnotation
	// Its position: Chromium's, which NVDA reads (not with the mouse).
	fe.NVDAPosInSet, fe.NVDASetSize = bufNVDAPosition(buf, n)
	if role != "" {
		fe.Role = &role
	}
	if value != "" {
		fe.Value = &value
	}
	if desc != "" {
		fe.Description = &desc
	}
	// Math's object speech ends with MathCAT's (getObjectSpeech), in a
	// buffer that speaks it.
	if said := buf.math(n); len(said) > 0 {
		fe.MathSpeech = withoutLangItems(said)
	}
	// A table, grid or tree grid in VoiceOver's buffer: its size, which
	// VoiceOver says on landing on it (a find command's voMoveTo) as it does
	// on focus. NVDA's buffer leaves it to navCurrent, the query that says it.
	if buf.voiceOver && slices.Contains(tableRoles, f.Role) {
		fe.TableRows, fe.TableColumns = f.Rows, f.Columns
	}
	// A <math> in VoiceOver's buffer: "math", then its expression in words
	// (vomath.go).
	if buf.voiceOver && f.ChromeRole == voMathRole {
		fe.ChromeRole, fe.VoiceOverMath = f.ChromeRole, f.Content
	}
	// An <svg> root in VoiceOver's buffer: an image by its AXRole, said as
	// ("Map", "graphic"), its hint an image's (voIsImage).
	if buf.voiceOver && f.ChromeRole == voSvgRole {
		fe.ChromeRole = f.ChromeRole
	}
	// A <figcaption> in NVDA's buffer: Chromium's IA2_ROLE_CAPTION, NVDA's
	// caption.
	// A <canvas> likewise: ROLE_SYSTEM_GRAPHIC, IA2_ROLE_CANVAS with fallback
	// content (roleOfNVDA).
	if !buf.voiceOver && (f.ChromeRole == "Figcaption" || f.ChromeRole == "Canvas") {
		fe.ChromeRole = f.ChromeRole
	}
	// Math on an <img>, a graphic field in NVDA's buffer, is math as an
	// object when it has MathML (ia2Web.Math._get_role), a graphic only
	// without.
	if imgMath(buf, n) && buf.dom.imgMathML[buf.nodes[n].ax.BackendNodeID] {
		role = "math"
		fe.Role, fe.MathGraphic = &role, false
		if buf.mathSpeech != nil {
			if said := buf.mathSpeech(n); len(said) > 0 {
				fe.MathSpeech = withoutLangItems(said)
			}
		}
	}
	return fe
}

// moveFocusToNavigator focuses the navigator object
// (navigatorObject_moveFocus): NVDA says "Move focus", and the focus change
// is announced as any is.
func moveFocusToNavigator(a *announcer, st *nvdaState, buf *vbuf) (string, error) {
	messageNVDA(a, tr(a, "Move focus"))
	var ok bool
	if err := callOnNode(a, buf, navNode(a, st, buf), focusJS, &ok); err != nil {
		return "", err
	}
	if !ok {
		return "NVDA tried to focus its navigator object, which can't take focus.", nil
	}
	return "NVDA moved focus to its navigator object.", nil
}

// activateReview activates what is at the review cursor (review_activate):
// it is clicked, and NVDA says "Activate".
func activateReview(a *announcer, st *nvdaState, buf *vbuf) (string, error) {
	n := reviewNodeAt(a, st, buf)
	for n >= 0 && (buf.nodes[n].ax.BackendNodeID == 0 || buf.nodes[n].internal == "StaticText") {
		n = buf.nodes[n].parent
	}
	if n < 0 {
		return "NVDA found nothing to activate.", nil
	}
	if err := callOnNode(a, buf, n, activateJS, nil); err != nil {
		return "", err
	}
	messageNVDA(a, tr(a, "Activate"))
	return "NVDA activated what is at its review cursor.", nil
}

// reviewNodeAt is the node at the review cursor: the segment under it, or
// the navigator object when its text is empty.
func reviewNodeAt(a *announcer, st *nvdaState, full *vbuf) int {
	n := -1
	withReview(st, func() {
		buf := reviewText(a, st, full)
		if len(buf.lines) > 0 {
			if s, ok := segAt(buf, st.line, st.offset); ok {
				n = s.node
			}
		}
	})
	if n < 0 {
		n = navNode(a, st, full)
	}
	return n
}

// callOnNode calls fn on buf's node n's DOM node into out (nil: no result).
func callOnNode(a *announcer, buf *vbuf, n int, fn string, out any) error {
	if n < 0 || n >= len(buf.nodes) {
		return nil
	}
	id := buf.nodes[n].ax.BackendNodeID
	if id == 0 {
		return nil
	}
	defer a.cdp.Send("Runtime.releaseObjectGroup", map[string]any{"objectGroup": reportGroup}) //nolint:errcheck // best-effort cleanup
	obj, err := resolveBackend(a.cdp, id, reportGroup)
	if err != nil || obj == "" {
		return err
	}
	if out == nil {
		var discard json.RawMessage
		return callOn(a, obj, fn, &discard)
	}
	return callOn(a, obj, fn, out)
}

// reviewCopyCommand marks the start for copying (NVDA+F9: "Start marked"),
// moves the review cursor back to it (NVDA+Shift+F9: the character there),
// or copies (NVDA+F10): pressed once, the text from the start marked up to
// and including the review cursor is selected (in document review; elsewhere
// NVDA can't select it), and pressed again right after, copied. A start
// marked in another review mode or object is no start: "No start marker
// set".
func reviewCopyCommand(a *announcer, st *nvdaState, full *vbuf, cmd reviewCommand, repeat bool) (string, error) {
	const done = "NVDA handled this with its review cursor; the key didn't reach the page."
	mode := reviewModeOf(st)
	var text []rune
	pos := 0
	var buf *vbuf
	var starts []int
	withReview(st, func() {
		buf = reviewText(a, st, full)
		text, starts = flatText(buf)
		pos = caretPos(st, starts)
	})
	nav := 0
	if mode == reviewObject {
		nav = full.nodes[navNode(a, st, full)].ax.BackendNodeID
	}
	m := st.mark
	valid := m != nil && m.mode == mode && m.nav == nav && m.pos <= len(text)
	switch cmd {
	case reviewMarkStart:
		st.mark = &reviewMark{mode: mode, nav: nav, pos: pos}
		messageNVDA(a, tr(a, "Start marked"))
		return done, nil
	case reviewMoveToMark:
		if !valid {
			reviewMessageNVDA(a, tr(a, "No start marker set"))
			return done, nil
		}
		nvdaBrailleAutoTether(a, true) // the review cursor moves (api.setReviewPosition)
		withReview(st, func() {
			buf := reviewText(a, st, full)
			_, starts := flatText(buf)
			moveCaretTo(st, buf, starts, m.pos)
		})
		sayNVDA(a, spellChar(a, text, min(m.pos, max(0, len(text)-1)))...)
		return done, nil
	}
	if !valid {
		messageNVDA(a, tr(a, "No start marker set"))
		return done, nil
	}
	if repeat && m.selected != nil {
		s, e := selectionBounds(*m.selected)
		copied := string(text[s:min(e, len(text))])
		st.mark = nil
		if err := copyText(a, copied); err != nil {
			return "", err
		}
		return done, nil
	}
	if repeat && m.selected == nil {
		messageNVDA(a, tr(a, "No start marker set"))
		return done, nil
	}
	if m.selected != nil {
		messageNVDA(a, tr(a, "Press twice to copy or reset the start marker"))
		return done, nil
	}
	s, e := min(m.pos, pos), max(m.pos, pos)+1
	e = min(e, len(text))
	if s >= e {
		messageNVDA(a, tr(a, "No text to copy"))
		st.mark = nil
		return done, nil
	}
	m.selected = &selection{anchor: s, active: e}
	if mode != reviewDocument {
		messageNVDA(a, tr(a, "Can't select text, press twice to copy"))
		return done, nil
	}
	old := selection{}
	if st.sel != nil {
		old = *st.sel
	}
	seps := flatSeparators(buf, starts)
	speakSelectionChangeIn(a, text, func(s, e int) int { return flatLength(seps, s, e) }, old, *m.selected, false)
	setSelection(st, *m.selected)
	return done, syncAppSelection(a, full)
}

// copyText puts text on the clipboard as NVDA does and says so
// (ui.reportTextCopiedToClipboard): "Copied to clipboard: …", the number of
// characters from 1024 on, brailled as "Copied: …" with the whole text; or
// "Unable to copy".
func copyText(a *announcer, copied string) error {
	loc := localeOf(a)
	if !writeClipboard(a, copied) {
		messageNVDA(a, tr(a, "Unable to copy"))
		return nil
	}
	spoken := copied
	if n := utf8.RuneCountInString(copied); n >= 1024 {
		spoken = nvdalocale.TN(loc, "", "%d character", "%d characters", n, n)
	}
	messageBrailleNVDA(a,
		nvdalocale.TNamed(loc, "", "Copied to clipboard: {text}", map[string]string{"text": spoken}),
		nvdalocale.TNamed(loc, "", "Copied: {text}", map[string]string{"text": copied}))
	return nil
}

// writeClipboard puts text on the clipboard as NVDA writes to it (copyJS),
// and reports whether it could. While a dialog freezes the page (see
// jsdialog.go) no script runs in it: NVDA writes the clipboard itself
// (api.copyToClip doesn't go through the browser), so the text is the
// session's clipboard at once (NVDA+C, Paste read it), and the page's
// system clipboard gets it once the dialog closes (syncClipboard).
func writeClipboard(a *announcer, text string) bool {
	if dialogOpen(a.gate) {
		a.nvda.clipboard = text
		a.nvda.clipboardPending = &text
		return true
	}
	var res struct {
		Result struct {
			Value bool `json:"value"`
		} `json:"result"`
	}
	arg, _ := json.Marshal(text)
	if err := cdpSend(a.cdp, "Runtime.evaluate", map[string]any{
		"expression":    "(" + copyJS + ")(" + string(arg) + ")",
		"userGesture":   true,
		"returnByValue": true,
	}, &res); err != nil || !res.Result.Value {
		return false
	}
	a.nvda.clipboard, a.nvda.clipboardPending = text, nil
	return true
}

// reviewWord moves the review cursor to the next or previous word, across
// lines, and says it; past the last / first word, NVDA says "Bottom" / "Top"
// and the word again. Words are NVDA's (browseWordAt): from the start of the
// word at the review cursor, on to the end of it or back to the start of the
// word before it.
func reviewWord(a *announcer, buf *vbuf, forward bool) {
	st := a.nvda
	text := []rune(lineText(buf.lines[st.line]))
	cur, end := browseWordAt(reviewWordUnit(st), buf, st.line, text, st.offset)
	switch {
	case forward && end < len(text):
		st.offset = end
	case !forward && cur > 0 && len(text) > 0:
		st.offset, _ = browseWordAt(reviewWordUnit(st), buf, st.line, text, min(cur, len(text))-1)
	case forward && st.line < len(buf.lines)-1:
		setCursor(st, buf, st.line+1, 0)
	case !forward && st.line > 0:
		setCursor(st, buf, st.line-1, 0)
		if prev := []rune(lineText(buf.lines[st.line])); len(prev) > 0 {
			st.offset, _ = browseWordAt(reviewWordUnit(st), buf, st.line, prev, len(prev)-1)
		}
	case forward:
		reviewMessageNVDA(a, tr(a, "Bottom"))
	default:
		reviewMessageNVDA(a, tr(a, "Top"))
	}
	text = []rune(lineText(buf.lines[st.line]))
	s, e := browseWordAt(reviewWordUnit(st), buf, st.line, text, st.offset)
	sayNVDA(a, browseWordSpeech(a, buf, st.line, text, s, e)...)
}

// reviewWordUnit is the word unit of the review cursor: document review's
// text is the virtual buffer's, which follows the Word Segmentation
// Standard; an object's is Chromium's IAccessibleText (IA2TextTextInfo asks
// Chrome for IA2_TEXT_BOUNDARY_WORD, no WordSegmenter), whose words are
// ICU's, the setting playing no part.
func reviewWordUnit(st *nvdaState) wordUnit {
	if reviewModeOf(st) == reviewDocument {
		return wordUnitOf(st)
	}
	return wordUnit{seg: wordSegICU}
}
