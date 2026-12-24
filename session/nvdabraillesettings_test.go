package session

import (
	"reflect"
	"strings"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// nvdaBrailleTestBuf is a one-paragraph document: "Go", a link "Home",
// then text.
func nvdaBrailleTestBuf(text string) *vbuf {
	nodes := []cdpAXNode{
		axn("1", "", "RootWebArea", true, "", "2"),
		axn("2", "1", "paragraph", false, "", "3", "4", "6"),
		axn("3", "2", "StaticText", true, "Go"),
		axn("4", "2", "link", false, "Home", "5"),
		axn("5", "4", "StaticText", true, "Home"),
		axn("6", "2", "StaticText", true, text),
	}
	for i := range nodes {
		nodes[i].BackendNodeID = i + 1
	}
	return vbufFromNodes(nodes, pageDOM{}, nil)
}

// The Braille panel's presentation settings on browse mode's line: Show
// cursor off leaves the cursor row out, each cursor shape its own cell;
// braille_toggleShowCursor shows the display again with or without it
// (_updateDisplay) before its message; braille_cycleCursorShape's message
// comes first, the cursor drawn with the new shape behind it.
func TestNVDABrailleCursorSettings(t *testing.T) {
	_, a := nvdaBrailleTestBrowser()
	st := a.nvda
	st.mode = action.NVDAModeBrowse
	buf := nvdaBrailleTestBuf("now")
	st.settings.BrailleShowCursor = false
	nvdaBrailleLine(a, buf, 0, 3, false)
	if got := nvdaBrailleShownNow(a); !reflect.DeepEqual(got, []string{"Go lnk Home now"}) {
		t.Errorf("cursor off: %q", got)
	}
	st.settings.BrailleShowCursor, st.settings.BrailleCursorShapeFocus = true, 0xFF
	a.said = nil
	nvdaBrailleLine(a, buf, 0, 3, false)
	if got := nvdaBrailleShownNow(a); !reflect.DeepEqual(got, []string{"Go lnk Home now\n       ⣿"}) {
		t.Errorf("all dots: %q", got)
	}
	// The review cursor's shape is cursorShapeReview's.
	st.settings.BrailleCursorShapeReview = 0xC0
	a.said = nil
	withReview(st, func() {
		setCursor(st, buf, 0, 0)
		nvdaBrailleLine(a, buf, 0, 0, false)
	})
	if got := nvdaBrailleShownNow(a); !reflect.DeepEqual(got, []string{"Go lnk Home now\n⣀"}) {
		t.Errorf("review, dots 7 and 8: %q", got)
	}

	// The scripts: the cursor turned off shows the line without it, then
	// the message; turned on again, with it.
	st.settings.BrailleCursorShapeFocus = 0
	a.said = nil
	nvdaBrailleLine(a, buf, 0, 3, false)
	a.said = nil
	runGlobalSetting(a, st, "braille_toggleShowCursor")
	if got := nvdaBrailleShownNow(a); !reflect.DeepEqual(got, []string{"Go lnk Home now", "Braille cursor off"}) {
		t.Errorf("braille_toggleShowCursor off: %q", got)
	}
	st.braille.msg = false
	a.said = nil
	runGlobalSetting(a, st, "braille_toggleShowCursor")
	if got := nvdaBrailleShownNow(a); !reflect.DeepEqual(got, []string{"Go lnk Home now\n       ⣀", "Braille cursor on"}) {
		t.Errorf("braille_toggleShowCursor on: %q", got)
	}
	// The shape's message up, the cursor goes behind it with its new shape.
	a.said = nil
	runGlobalSetting(a, st, "braille_cycleCursorShape")
	if got := nvdaBrailleShownNow(a); !reflect.DeepEqual(got, []string{"Braille cursor Dot 8"}) {
		t.Errorf("braille_cycleCursorShape: %q", got)
	}
	if !strings.HasSuffix(st.braille.shown, "\n       ⢀") {
		t.Errorf("behind the message: %q, want ⢀ under the cursor's cell", st.braille.shown)
	}
	// With messages disabled the display shows the new shape at once.
	st.braille.msg = false
	st.settings.BrailleShowMessages = preset.NVDABrailleMessagesDisabled
	a.said = nil
	runGlobalSetting(a, st, "braille_cycleCursorShape")
	if got := nvdaBrailleShownNow(a); !reflect.DeepEqual(got, []string{"Go lnk Home now\n       ⣿"}) {
		t.Errorf("braille_cycleCursorShape, no messages: %q", got)
	}
}

// braille.unicodeNormalization enabled: the line is normalised ("ﬁx"
// shows "fix"), the cursor under the cell its character went to, routing
// back to the character the cell came from; a message is normalised too.
func TestNVDABrailleUnicodeNormalization(t *testing.T) {
	_, a := nvdaBrailleTestBrowser()
	st := a.nvda
	st.mode = action.NVDAModeBrowse
	buf := nvdaBrailleTestBuf("ﬁx it")
	nvdaBrailleLine(a, buf, 0, 9, false) // on "x"
	if got := nvdaBrailleShownNow(a); !reflect.DeepEqual(got, []string{"Go lnk Home ﬁx it\n             ⣀"}) {
		t.Errorf("not normalised: %q", got)
	}
	st.settings.BrailleUnicodeNormalization = preset.NVDABoolFlagEnabled
	st.braille.regions = nil
	a.said = nil
	nvdaBrailleLine(a, buf, 0, 9, false)
	if got := nvdaBrailleShownNow(a); !reflect.DeepEqual(got, []string{"Go lnk Home fix it\n              ⣀"}) {
		t.Errorf("normalised: %q", got)
	}
	// Both cells of "fi" route to the ligature (offset 8), "x" to 9.
	r := st.braille.regions[0]
	if r.offs[12] != 8 || r.offs[13] != 8 || r.offs[14] != 9 {
		t.Errorf("offsets %v", r.offs)
	}
	// Shown again unchanged: nothing new.
	a.said = nil
	nvdaBrailleLine(a, buf, 0, 9, true)
	if got := nvdaBrailleShownNow(a); len(got) != 0 {
		t.Errorf("the same line again: %q", got)
	}
	a.said = nil
	messageNVDA(a, "ﬁle saved")
	if got := nvdaBrailleShownNow(a); !reflect.DeepEqual(got, []string{"file saved"}) {
		t.Errorf("message: %q", got)
	}
	// The scripts: Default, Disabled, Enabled and back, never blocked.
	if got := nvdaBrailleNormalizeText(a, "①"); got != "1" {
		t.Errorf("① normalised to %q", got)
	}
}

// braille.readByParagraph: browse mode's reading unit is the paragraph,
// the lines a long one wrapped into (maxLineLength), the paragraph start
// marker before it; moving by line moves by paragraph.
func TestNVDABrailleReadByParagraph(t *testing.T) {
	_, a := nvdaBrailleTestBrowser()
	st := a.nvda
	st.mode = action.NVDAModeBrowse
	long := strings.TrimSpace(strings.Repeat("word ", 30)) // 149 characters
	nodes := []cdpAXNode{
		axn("1", "", "RootWebArea", true, "", "2", "4"),
		axn("2", "1", "paragraph", false, "", "3"),
		axn("3", "2", "StaticText", true, long),
		axn("4", "1", "paragraph", false, "", "5"),
		axn("5", "4", "StaticText", true, "next"),
	}
	for i := range nodes {
		nodes[i].BackendNodeID = i + 1
	}
	buf := vbufFromNodes(nodes, pageDOM{display: map[int]string{2: "block", 4: "block"}}, nil)
	if len(buf.lines) != 3 || !buf.lines[0].wraps {
		t.Fatalf("lines %d (the first wraps %v), want the paragraph wrapped in two and the next", len(buf.lines), len(buf.lines) > 0 && buf.lines[0].wraps)
	}
	st.settings.BrailleReadByParagraph, st.settings.BrailleParagraphStartMarker = true, "¶"
	setCursor(st, buf, 1, 0)
	nvdaBrailleLine(a, buf, 1, 0, false)
	shown := st.braille.shown
	cells := preset.NVDABrailleCellsOf(shown)
	if cells != "¶ "+long {
		t.Errorf("paragraph %q, want the marker and %q", cells, long)
	}
	// The cursor on line 1's start: past the marker and line 0.
	if want := 2 + len([]rune(lineText(buf.lines[0]))) + 1; st.braille.cursor != want {
		t.Errorf("cursor at %d, want %d", st.braille.cursor, want)
	}
	r := st.braille.regions[0]
	if r.lineAt(0) != 0 || r.lineAt(st.braille.cursor) != 1 {
		t.Errorf("cells' lines: %d, %d", r.lineAt(0), r.lineAt(st.braille.cursor))
	}
	// Moving on: to the next paragraph; back with start: to this one's
	// start.
	if !nvdaBrailleMoveLine(a, buf, true, false) || st.line != 2 {
		t.Errorf("next: line %d, want 2", st.line)
	}
	if !nvdaBrailleMoveLine(a, buf, false, true) || st.line != 0 || st.offset != 0 {
		t.Errorf("previous: line %d offset %d, want 0, 0", st.line, st.offset)
	}
	if nvdaBrailleMoveLine(a, buf, false, true) {
		t.Error("previous from the first paragraph moved")
	}
	// Off, the line alone.
	st.settings.BrailleReadByParagraph = false
	a.said = nil
	st.braille.regions = nil
	nvdaBrailleLine(a, buf, 1, 0, false)
	if got := preset.NVDABrailleCellsOf(st.braille.shown); got != lineText(buf.lines[1]) {
		t.Errorf("by line: %q, want %q", got, lineText(buf.lines[1]))
	}
}

// braille.focusContextPresentation "scroll": a new object's window stays
// on its last region, the context a scroll back away; "fill" and
// "changedContext" scroll back over it as far as fits.
func TestNVDABrailleFocusContextWindow(t *testing.T) {
	text := "Main lmk navi lst Home lnk"
	if got := nvdaBrailleFocusWindow(text, 18, 0, 40, 0, true, "", preset.NVDABrailleBuffer{}); got != 18 {
		t.Errorf("scroll: window at %d, want 18", got)
	}
	if got := nvdaBrailleFocusWindow(text, 18, 0, 40, 0, false, "", preset.NVDABrailleBuffer{}); got != 0 {
		t.Errorf("fill: window at %d, want 0", got)
	}
	// The paragraph start marker: a window starting within it starts at
	// the region's start.
	if got := nvdaBrailleBack("¶ "+strings.Repeat("ab ", 20), 42, 40, 0, 1, ""); got != 0 {
		t.Errorf("marker: window back at %d, want 0", got)
	}
	// Off and Show mark when words are cut return before that step
	// (_set_windowEndPos): a display's width back.
	for _, wrap := range []preset.NVDABrailleTextWrap{preset.NVDABrailleTextWrapNone, preset.NVDABrailleTextWrapMarkWordCuts} {
		if got := nvdaBrailleBack("¶ "+strings.Repeat("ab ", 20), 42, 40, 0, 1, wrap); got != 2 {
			t.Errorf("%q, marker: window back at %d, want 2", wrap, got)
		}
	}
}

// braille.reviewRoutingMovesSystemCaret: in document review over browse
// mode's document, routing the review cursor moves the caret there too
// when braille is tethered automatically and it isn't Never.
func TestNVDABrailleReviewRoutingMovesCaret(t *testing.T) {
	b, a := nvdaBrailleTestBrowser()
	st := a.nvda
	st.mode = action.NVDAModeBrowse
	st.reviewMode = reviewDocument
	buf := nvdaBrailleTestBuf("now")
	st.settings.BrailleReviewRoutingMovesSystemCaret = preset.NVDAReviewRoutingAutoTethered
	setCursor(st, buf, 0, 0)
	withReview(st, func() {
		setCursor(st, buf, 0, 0)
		nvdaBrailleLine(a, buf, 0, 0, false)
	})
	a.said = nil
	handled, res, err := nvdaBrailleKey(b, "braille:routing13")
	if !handled || err != nil || res == nil || !strings.Contains(*res, "Browse mode's caret moved there too") {
		t.Fatalf("routing13: %v %v %v", handled, res, err)
	}
	if st.line != 0 || st.offset != 8 || st.review.offset != 8 {
		t.Errorf("caret at %d:%d, review cursor %d; want 0:8, 8", st.line, st.offset, st.review.offset)
	}
	// The display on the caret's line, its cursor the focus shape.
	if got := nvdaBrailleShownNow(a); len(got) == 0 || got[len(got)-1] != "Go lnk Home now\n            ⣀" {
		t.Errorf("shown %q", got)
	}
	// Tethered to review, only Always moves it.
	st.brailleConf.tether = tetherReview
	withReview(st, func() {
		setCursor(st, buf, 0, 0)
		nvdaBrailleLine(a, buf, 0, 0, false)
	})
	setCursor(st, buf, 0, 0)
	if _, res, _ := nvdaBrailleKey(b, "braille:routing13"); res == nil || !strings.Contains(*res, "didn't move (reviewRoutingMovesSystemCaret is Only when tethered automatically)") || st.offset != 0 {
		t.Errorf("tethered to review: %v, caret at %d", res, st.offset)
	}
}

// TestNVDABrailleAutoTether: the cursor shape script changes the shape of
// the automatic tether: review after a review move, focus again after a
// focus change or a caret move (the document gaining focus is in
// TestE2ENVDABrailleOutput); with no display or the braille mode on speech output the tether stays as it was.
func TestNVDABrailleAutoTether(t *testing.T) {
	cycled := func(a *announcer) (focus, review int) {
		st := a.nvda
		st.settings.BrailleCursorShapeFocus, st.settings.BrailleCursorShapeReview = 0xC0, 0x80
		runGlobalSetting(a, st, "braille_cycleCursorShape")
		return st.settings.BrailleCursorShapeFocus, st.settings.BrailleCursorShapeReview
	}
	review := func(a *announcer) {
		nvdaBrailleAutoTether(a, true)
		withReview(a.nvda, func() {})
	}
	newA := func() *announcer {
		_, a := nvdaBrailleTestBrowser()
		a.nvda.mode = action.NVDAModeBrowse
		return a
	}
	isReview := func(t *testing.T, name string, a *announcer, want bool) {
		t.Helper()
		if got := nvdaBrailleTetheredReview(a); got != want {
			t.Errorf("%s: tethered to review %v, want %v", name, got, want)
		}
	}

	a := newA()
	isReview(t, "start", a, false)
	// A read of the review cursor (mark start, symbol, navigator object) is no move.
	withReview(a.nvda, func() {})
	isReview(t, "review read", a, false)
	review(a)
	isReview(t, "review move", a, true)
	if f, r := cycled(a); f != 0xC0 || r == 0x80 {
		t.Errorf("after a review move: focus %#x review %#x, want the review shape changed", f, r)
	}
	nvdaBrailleFocusFrom(a, &preset.FocusedElement{NodeID: 1}, nil)
	isReview(t, "focus change", a, false)
	if f, r := cycled(a); f == 0xC0 || r != 0x80 {
		t.Errorf("after a focus change: focus %#x review %#x, want the focus shape changed", f, r)
	}
	review(a)
	nvdaBrailleNavigator(a, &preset.FocusedElement{NodeID: 2})
	isReview(t, "navigator move", a, true)
	nvdaBrailleCaret(a, &preset.FocusedElement{NodeID: 3})
	isReview(t, "caret move", a, false)
	// braille:toFocus clears the tether even when it draws nothing new.
	review(a)
	if _, err := nvdaBrailleToFocusKey(a); err != nil {
		t.Logf("toFocus: %v", err)
	}
	isReview(t, "braille toFocus", a, false)

	// No display: the tether stays at focus.
	b, a := nvdaBrailleTestBrowser()
	a.nvda.mode = action.NVDAModeBrowse
	SetNVDABraille(b, false)
	review(a)
	isReview(t, "no display", a, false)
	if f, r := cycled(a); f == 0xC0 || r != 0x80 {
		t.Errorf("no display: focus %#x review %#x, want the focus shape changed", f, r)
	}

	// Speech output: a review move leaves the tether, and so does setting
	// the mode back.
	a = newA()
	a.nvda.brailleConf.speechOutput = true
	review(a)
	a.nvda.brailleConf.speechOutput = false
	isReview(t, "review move in speech output", a, false)
	if f, r := cycled(a); f == 0xC0 || r != 0x80 {
		t.Errorf("speech output: focus %#x review %#x, want the focus shape changed", f, r)
	}
}
