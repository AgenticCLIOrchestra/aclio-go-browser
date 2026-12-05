package session

import (
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"sync"
	"unicode"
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
//     cursor on it (reviewCursor.followFocus and followCaret, on by
//     default). It moves lazily, when a review key next needs it.
//   - Object navigation, in NVDA's simple review mode (on by default):
//     NVDA+Numpad8 / 2 / 4 / 6 to the parent, first child, previous and next
//     object, NVDA+Numpad3 / 9 the next / previous in a flattened view,
//     NVDA+Numpad5 the current one, NVDA+NumpadMinus to focus,
//     NVDA+Shift+NumpadMinus moving focus to it, NVDA+NumpadEnter
//     activating what is at the review cursor. Layout objects (unnamed
//     sections, paragraphs, groupings, …) are skipped, as their content
//     isn't.
//   - Copying: NVDA+F9 marks the start, NVDA+Shift+F9 goes back to it, and
//     NVDA+F10 selects up to the review cursor (document review), then,
//     pressed again right after, copies it.
//   - NVDA+Shift+F reports the formatting at the review cursor.
//
// The "Review" NVDA mode is document review with VoiceOver off; its other
// keys do what they did in the mode NVDA was in.

// cursorState is a reading cursor in the virtual buffer.
type cursorState struct {
	line, offset, anchor int
	url                  string
	stack                []int
}

func saveCursor(st *nvdaState) cursorState {
	return cursorState{line: st.line, offset: st.offset, anchor: st.anchor, url: st.url, stack: st.stack}
}

func loadCursor(st *nvdaState, c cursorState) {
	st.line, st.offset, st.anchor, st.url, st.stack = c.line, c.offset, c.anchor, c.url, c.stack
}

// withReview runs fn with the review cursor standing in for the browse mode
// cursor (the helpers that read and move move st's cursor), then puts the
// browse mode cursor back.
func withReview(st *nvdaState, fn func()) {
	browse := saveCursor(st)
	loadCursor(st, st.review)
	defer func() {
		st.review = saveCursor(st)
		loadCursor(st, browse)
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
	st.reviewMode, st.reviewStale = reviewDocument, false
	if st.before == action.NVDAModeBrowse {
		st.review, st.nav = saveCursor(st), 0
	} else if a != nil {
		withReview(st, func() { cursorToFocus(a) })
	}
	if a != nil {
		sayNVDA(a, tr(a, "Document review"))
	}
}

// leaveReview turns review mode off, back in the mode NVDA was in. The
// review cursor stays in document review.
func leaveReview(st *nvdaState) {
	st.mode = st.before
	switch st.mode {
	case "", action.NVDAModeReview, action.NVDAModeOneKeyPass, action.NVDAModeInputHelp:
		st.mode = action.NVDAModeFocus
	}
	st.before = ""
	st.inReview = false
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
// second and third).
func reviewKey(a *announcer, st *nvdaState, cmd reviewCommand, repeats int) (string, error) {
	var result string
	var err error
	run := func() { result, err = reviewRun(a, st, cmd, repeats) }
	switch cmd {
	case reviewCurrentLine, reviewCurrentWord, reviewCurrentCharacter, reviewSayAll, navCurrent, reviewFormatting:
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
	if st.reviewStale {
		// Focus moved since: the review cursor goes to it (followFocus).
		st.reviewStale = false
		reviewAt(a, st, full, navNode(a, st, full))
	}
	switch cmd {
	case reviewModeNext, reviewModePrevious:
		return switchReviewMode(a, st, full, cmd == reviewModeNext), nil
	case navCurrent, navParent, navFirstChild, navPrevious, navNext, navNextInFlow, navPreviousInFlow, navToFocus:
		navigate(a, st, full, cmd)
		return navMoved, nil
	case navMoveFocus:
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
			sayNVDA(a, tr(a, "No formatting information"))
			return formattingResult(false, repeats), nil
		}
		id, err := resolveBackend(a.cdp, full.nodes[n].ax.BackendNodeID, reportGroup)
		if err != nil {
			return "", err
		}
		shown, err := reportOrShowFormatting(a, id, repeats, false) // the review text: no paragraph indentation
		if err != nil {
			return "", err
		}
		return formattingResult(shown, repeats), nil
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
		case reviewPreviousLine:
			if st.line == 0 {
				sayNVDA(a, tr(a, "Top"))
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
		case reviewNextLine:
			if st.line == last {
				sayNVDA(a, tr(a, "Bottom"))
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
				sayNVDA(a, tr(a, "Left"))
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
				sayNVDA(a, tr(a, "Right"))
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
			start := wordStartAt(text, st.offset)
			word := wordAt(text, start)
			if repeats > 0 {
				spellRange(a, buf, st.line, start, start+utf8.RuneCountInString(word), repeats > 1) // in its language
			} else {
				sayNVDA(a, word)
			}
		case reviewPreviousWord, reviewNextWord:
			reviewWord(a, buf, cmd == reviewNextWord)
		case reviewPreviousPage, reviewNextPage:
			// A virtual buffer has no page unit (browse mode emulates pages
			// with lines), so NVDA's review page commands report this.
			sayNVDA(a, tr(a, "Movement by page not supported"))
		case reviewSayAll:
			// By reading chunk, as the caret's say all (sayAll's
			// _ReviewTextReader): sentences from the review position on,
			// the review cursor moving to each.
			n := 0
			for _, c := range readingChunks(buf, st.line, max(st.offset, 0), last) {
				sayRange(a, buf, c.l0, c.o0, c.l1, c.o1, true)
				n++
			}
			result = fmt.Sprintf("NVDA read %d %s with the review cursor's say all; focus, the page and the browse mode cursor didn't move.", n, sayAllUnits(nvdaSettingsOf(st)))
		}
	})
	return result, nil
}

// reviewText is the text the review cursor reads in st's review mode, with
// the review cursor (standing in for st's cursor, see withReview) fitted
// into it: the navigator object's lines in object review, the whole buffer
// in document review, none in screen review.
func reviewText(a *announcer, st *nvdaState, full *vbuf) *vbuf {
	if url := a.page.URL(); url != st.url {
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
	sub := objectText(full, navNode(a, st, full))
	if st.anchor != 0 {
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
// the document in document review, at its text's start in object review.
func reviewAt(a *announcer, st *nvdaState, buf *vbuf, n int) {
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
			sub := objectText(buf, n)
			setCursor(st, sub, 0, 0)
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
	st.reviewMode, st.review, st.nav, st.reviewStale = reviewDocument, saveCursor(st), 0, false
}

// reviewToFocus makes the focused element the navigator object, the review
// cursor going to it when next used (followFocus).
func reviewToFocus(st *nvdaState, fe *preset.FocusedElement) {
	if fe == nil || fe.NodeID == 0 || !nvdaSettingsOf(st).FollowFocus {
		return
	}
	st.nav, st.reviewStale = fe.NodeID, true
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
			sayNVDA(a, tr(a, "No next review mode"))
		} else {
			sayNVDA(a, tr(a, "No previous review mode"))
		}
		return "NVDA's review mode didn't change."
	}
	n := navNode(a, st, buf)
	st.reviewMode = reviewModeLabels[i].id
	reviewAt(a, st, buf, n)
	sayNVDA(a, tr(a, reviewModeLabels[i].label))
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

// navigate moves the navigator object and says the object it lands on, as
// speakObject does with OutputReason.FOCUS, or NVDA's message when there is
// nowhere to go; navCurrent reports it with OutputReason.QUERY
// (preset.NVDAReportObject): whether it is focused, off screen, and a
// table's counts too.
func navigate(a *announcer, st *nvdaState, buf *vbuf, cmd reviewCommand) {
	cur := navNode(a, st, buf)
	to := -1
	switch cmd {
	case navCurrent:
		fe := objectElement(buf, cur)
		fe.TableRows, fe.TableColumns = buf.nodes[cur].rows, buf.nodes[cur].columns
		var off bool
		if err := callOnNode(a, buf, cur, offscreenJS, &off); err == nil {
			fe.Offscreen = off
		}
		sayNVDA(a, preset.NVDAReportObject(localeOf(a), settingsOf(a), fe, objectFocused(a, buf, cur))...)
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
		if to = simpleParent(buf, cur); to < 0 {
			sayNVDA(a, tr(a, "No containing object"))
			return
		}
	case navFirstChild:
		if to = simpleEdgeChild(buf, cur, false); to < 0 {
			sayNVDA(a, tr(a, "No objects inside"))
			return
		}
	case navNext, navPrevious:
		if to = findSimpleNext(buf, cur, false, true, cmd == navPrevious); to < 0 {
			if cmd == navNext {
				sayNVDA(a, tr(a, "No next"))
			} else {
				sayNVDA(a, tr(a, "No previous"))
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
			sayNVDA(a, tr(a, "No next"))
			return
		}
	case navPreviousInFlow:
		if to = findSimpleNext(buf, cur, false, true, true); to >= 0 {
			for c := simpleEdgeChild(buf, to, true); c >= 0; c = simpleEdgeChild(buf, to, true) {
				to = c
			}
		} else if to = simpleParent(buf, cur); to < 0 {
			sayNVDA(a, tr(a, "No previous"))
			return
		}
	}
	reviewAt(a, st, buf, to)
	fe := objectElement(buf, to)
	sayNVDA(a, preset.AnnounceNVDA(localeOf(a), settingsOf(a), fe, nil)...)
}

// objectElement is object n as an element NVDA speaks: its role, name, value,
// description and states from the buffer (the document named by its title).
func objectElement(buf *vbuf, n int) *preset.FocusedElement {
	f := buf.nodes[n].field
	role, name, value, desc := f.Role, f.Name, f.Value, f.Description
	if buf.nodes[n].internal == "RootWebArea" {
		role = "document"
	}
	state := f.AXState
	state.SamePage = false // a browse mode buffer's, which objects don't have
	fe := &preset.FocusedElement{Name: &name, AXState: state, NodeID: buf.nodes[n].ax.BackendNodeID}
	if role != "" {
		fe.Role = &role
	}
	if value != "" {
		fe.Value = &value
	}
	if desc != "" {
		fe.Description = &desc
	}
	return fe
}

// focusNodeID is the backend node id of the object NVDA has as the focus
// (Chromium's focus): the focused element's active descendant when it has
// one, else the focused element; 0 with none.
func focusNodeID(a *announcer) int {
	fe := a.last
	if fe == nil {
		return 0
	}
	if ad := fe.ActiveDescendant; ad != nil && !ad.Missing && !ad.Ignored && ad.NodeID != 0 {
		return ad.NodeID
	}
	return fe.NodeID
}

// objectFocused reports whether Chromium gives buf's object n the focused
// state (STATE_SYSTEM_FOCUSED): it is the focus, or a selected list box
// option or menu item whose single-selection list box or menu is a child of
// the focus, which mirrors it.
func objectFocused(a *announcer, buf *vbuf, n int) bool {
	focus := focusNodeID(a)
	if focus == 0 || n < 0 || n >= len(buf.nodes) {
		return false
	}
	id := func(i int) int { return buf.nodes[i].ax.BackendNodeID }
	if id(n) == focus {
		return true
	}
	f := buf.nodes[n].field
	// kListBoxOption, or a menu item (IsMenuItem).
	items := []string{"option", "menuitem", "menuitemcheckbox", "menuitemradio"}
	if !slices.Contains(items, roleOfNode(buf, n)) || f.Selected == nil || !*f.Selected {
		return false
	}
	c := buf.nodes[n].parent
	if c < 0 || buf.nodes[c].parent < 0 || id(buf.nodes[c].parent) != focus {
		return false
	}
	role := roleOfNode(buf, c)
	return (role == "listbox" || role == "menu") && !buf.nodes[c].field.Multiselectable
}

// offscreenJS is whether the element this is (or a text node's parent) is
// off screen, as Chromium's offscreen state has it (AXTree's
// RelativeToTreeBounds): its box (its children's, when it has no size)
// doesn't overlap the viewport or a box around it that clips its content,
// or it has no size at all.
const offscreenJS = `function () {
  const el = this.nodeType === 1 ? this : this.parentElement;
  if (!el) return false;
  const r = el.getBoundingClientRect();
  if (!r.width || !r.height) {
    // An empty box takes its children's; with them sized, Chromium
    // stops there (not off screen), and with no size at all it is.
    let u = null;
    for (const c of el.children) {
      const cr = c.getBoundingClientRect();
      if (!cr.width && !cr.height) continue;
      u = u ? { l: Math.min(u.l, cr.left), t: Math.min(u.t, cr.top), r: Math.max(u.r, cr.right), b: Math.max(u.b, cr.bottom) }
        : { l: cr.left, t: cr.top, r: cr.right, b: cr.bottom };
    }
    if (u && u.r > u.l && u.b > u.t) return false;
    if (!r.width && !r.height) return true;
  }
  const box = { l: r.left, t: r.top, r: r.right, b: r.bottom };
  // gfx::RectF::Intersect: an empty intersection.
  const outside = (c) => !(Math.max(box.l, c.l) < Math.min(box.r, c.r) && Math.max(box.t, c.t) < Math.min(box.b, c.b));
  const view = el.ownerDocument.defaultView;
  if (outside({ l: 0, t: 0, r: view.innerWidth, b: view.innerHeight })) return true;
  for (let p = el.parentElement; p && p !== el.ownerDocument.documentElement && p !== el.ownerDocument.body; p = p.parentElement) {
    const s = view.getComputedStyle(p);
    if (s.overflowX === 'visible' && s.overflowY === 'visible') continue;
    const pr = p.getBoundingClientRect();
    if (outside({ l: pr.left, t: pr.top, r: pr.right, b: pr.bottom })) return true;
  }
  return false;
}`

// moveFocusToNavigator focuses the navigator object
// (navigatorObject_moveFocus): NVDA says "Move focus", and the focus change
// is announced as any is.
func moveFocusToNavigator(a *announcer, st *nvdaState, buf *vbuf) (string, error) {
	sayNVDA(a, tr(a, "Move focus"))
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
	sayNVDA(a, tr(a, "Activate"))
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
	withReview(st, func() {
		buf := reviewText(a, st, full)
		var starts []int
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
		sayNVDA(a, tr(a, "Start marked"))
		return done, nil
	case reviewMoveToMark:
		if !valid {
			sayNVDA(a, tr(a, "No start marker set"))
			return done, nil
		}
		withReview(st, func() {
			buf := reviewText(a, st, full)
			_, starts := flatText(buf)
			moveCaretTo(st, buf, starts, m.pos)
		})
		sayNVDA(a, spellChar(a, text, min(m.pos, max(0, len(text)-1)))...)
		return done, nil
	}
	if !valid {
		sayNVDA(a, tr(a, "No start marker set"))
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
		sayNVDA(a, tr(a, "No start marker set"))
		return done, nil
	}
	if m.selected != nil {
		sayNVDA(a, tr(a, "Press twice to copy or reset the start marker"))
		return done, nil
	}
	s, e := min(m.pos, pos), max(m.pos, pos)+1
	e = min(e, len(text))
	if s >= e {
		sayNVDA(a, tr(a, "No text to copy"))
		st.mark = nil
		return done, nil
	}
	m.selected = &selection{anchor: s, active: e}
	if mode != reviewDocument {
		sayNVDA(a, tr(a, "Can't select text, press twice to copy"))
		return done, nil
	}
	old := selection{}
	if st.sel != nil {
		old = *st.sel
	}
	speakSelectionChange(a, text, old, *m.selected)
	setSelection(st, *m.selected)
	return done, syncAppSelection(a, full)
}

// copyText puts text on the clipboard as NVDA does and says so ("Copied to
// clipboard: …", the number of characters from 1024 on, or "Unable to
// copy").
func copyText(a *announcer, copied string) error {
	if !writeClipboard(a, copied) {
		sayNVDA(a, tr(a, "Unable to copy"))
		return nil
	}
	spoken := copied
	if n := utf8.RuneCountInString(copied); n >= 1024 {
		spoken = fmt.Sprintf("%d characters", n)
	}
	sayNVDA(a, nvdalocale.TNamed(localeOf(a), "", "Copied to clipboard: {text}", map[string]string{"text": spoken}))
	return nil
}

// writeClipboard puts text on the clipboard as NVDA writes to it (copyJS),
// and reports whether it could.
func writeClipboard(a *announcer, text string) bool {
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
	a.nvda.clipboard = text
	return true
}

// reviewWord moves the review cursor to the next or previous word, across
// lines, and says it; past the last / first word, NVDA says "Bottom" / "Top"
// and the word again.
func reviewWord(a *announcer, buf *vbuf, forward bool) {
	st := a.nvda
	text := []rune(lineText(buf.lines[st.line]))
	cur := wordStartAt(text, st.offset)
	next := -1
	for _, s := range wordStarts(text) {
		if forward && s > cur {
			next = s
			break
		}
		if !forward && s < cur {
			next = s
		}
	}
	switch {
	case next >= 0:
		st.offset = next
	case forward && st.line < len(buf.lines)-1:
		setCursor(st, buf, st.line+1, 0)
		if s := wordStarts([]rune(lineText(buf.lines[st.line]))); len(s) > 0 {
			st.offset = s[0]
		}
	case !forward && st.line > 0:
		setCursor(st, buf, st.line-1, 0)
		if s := wordStarts([]rune(lineText(buf.lines[st.line]))); len(s) > 0 {
			st.offset = s[len(s)-1]
		}
	case forward:
		sayNVDA(a, tr(a, "Bottom"))
	default:
		sayNVDA(a, tr(a, "Top"))
	}
	sayNVDA(a, wordAt([]rune(lineText(buf.lines[st.line])), st.offset))
}

// wordStartAt is where the word at off starts (off itself on a space).
func wordStartAt(text []rune, off int) int {
	if off >= len(text) || off < 0 {
		return max(0, off)
	}
	for off > 0 && !unicode.IsSpace(text[off]) && !unicode.IsSpace(text[off-1]) {
		off--
	}
	return off
}
