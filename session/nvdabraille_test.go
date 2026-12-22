package session

import (
	"reflect"
	"strings"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// nvdaBrailleTestBrowser is a browser with no page whose NVDA has its
// braille display on.
func nvdaBrailleTestBrowser() (*Browser, *announcer) {
	b := &Browser{}
	a := &announcer{nvda: nvdaOf(b)}
	b.announcer = a
	SetNVDABraille(b, true)
	return b, a
}

// nvdaBrailleShownNow is what NVDA's braille display showed in a.said.
func nvdaBrailleShownNow(a *announcer) []string {
	var out []string
	for _, it := range a.said {
		if it.NVDABraille {
			out = append(out, it.Text)
		}
	}
	return out
}

// NVDA's braille display is 40 cells wide: a long line shows its first
// window, braille:scrollForward the rest, braille:scrollBack the first
// again; at either end the last region has no line to move to. A message
// up is scrolled instead; a routing key dismisses it. Asleep the keys do
// nothing; in input help they are described, the scroll keys still
// scrolling. With the display off a display key says there is none.
func TestNVDABrailleWindowKeys(t *testing.T) {
	b, a := nvdaBrailleTestBrowser()
	line := "lnk " + strings.TrimSpace(strings.Repeat("abcdefg ", 7)) + " end of it" // 69 cells
	nvdaShowBraille(a, line)
	if got := nvdaBrailleShownNow(a); !reflect.DeepEqual(got, []string{line[:35]}) {
		t.Fatalf("shown %q, want the first 40 cells' window %q", got, line[:35])
	}
	press := func(key string) string {
		t.Helper()
		a.said = nil
		handled, res, err := nvdaBrailleKey(b, key)
		if !handled || err != nil || res == nil {
			t.Fatalf("%s: handled %v, err %v", key, handled, err)
		}
		return *res
	}
	if res := press("braille:scrollForward"); !strings.Contains(res, "scrolled forward to cells 37-69 of the 69") || !reflect.DeepEqual(nvdaBrailleShownNow(a), []string{line[36:]}) {
		t.Errorf("scrollForward: %q, shown %q", res, nvdaBrailleShownNow(a))
	}
	if len(preset.NVDASaid(a.said)) != 0 {
		t.Errorf("scrollForward said %q", preset.NVDASaid(a.said))
	}
	if res := press("braille:scrollForward"); !strings.Contains(res, "has no region with lines") || nvdaBrailleShownNow(a) != nil {
		t.Errorf("scrollForward at the end: %q, shown %q", res, nvdaBrailleShownNow(a))
	}
	if res := press("Braille:ScrollBack"); !strings.Contains(res, "scrolled back to cells 1-36") || !reflect.DeepEqual(nvdaBrailleShownNow(a), []string{line[:35]}) {
		t.Errorf("scrollBack: %q, shown %q", res, nvdaBrailleShownNow(a))
	}
	if res := press("braille:scrollBack"); !strings.Contains(res, "previous line") {
		t.Errorf("scrollBack at the start: %q", res)
	}
	// A wider display shows it whole.
	SetNVDABrailleCells(b, 80)
	a.said = nil
	nvdaShowBraille(a, line+" ")
	if got := nvdaBrailleShownNow(a); !reflect.DeepEqual(got, []string{line}) {
		t.Errorf("80 cells: %q", got)
	}
	SetNVDABrailleCells(b, 0)

	// An object region with no node routes nowhere.
	nvdaShowWrite(a, nvdaBrailleWrite{text: "Main lmk navi Home lnk", cursor: -1, sel: -1, regions: []nvdaBrailleRegion{
		{start: 0, end: 14, kind: nvdaRegionObject},
		{start: 14, end: 23, kind: nvdaRegionObject},
	}})
	if res := press("braille:routing3"); !strings.Contains(res, "no default action") {
		t.Errorf("routing on a landmark: %q", res)
	}
	if res := press("braille:routing41"); !strings.Contains(res, "has 40 cells") {
		t.Errorf("routing41: %q", res)
	}
	// A message up: scrolled, and dismissed by a routing key.
	messageNVDA(a, strings.Repeat("message ", 7))
	if res := press("braille:scrollForward"); !strings.Contains(res, "through the message") || !reflect.DeepEqual(nvdaBrailleShownNow(a), []string{"message message"}) {
		t.Errorf("scrolling a message: %q, shown %q", res, nvdaBrailleShownNow(a))
	}
	if res := press("braille:routing1"); !strings.Contains(res, "dismissed the braille message") || !reflect.DeepEqual(nvdaBrailleShownNow(a), []string{"Main lmk navi Home lnk"}) || a.nvda.braille.msg {
		t.Errorf("routing with a message up: %q, shown %q", res, nvdaBrailleShownNow(a))
	}
	// Unknown keys say what the keys are.
	if res := press("braille:wiggle"); !strings.Contains(res, "isn't one of the braille display's keys") || !strings.Contains(res, "braille:routing40") {
		t.Errorf("unknown key: %q", res)
	}
	// Each key cancels NVDA's speech first (executeGesture), as a keyboard
	// key does; the scroll keys don't with interruptSpeechWhileScrolling
	// disabled. A key the display doesn't have isn't a gesture.
	cuts := func(key string) bool {
		t.Helper()
		a.batching, a.batchFrom = true, 0
		defer func() { a.batching = false }()
		a.said = []preset.Announcement{{Text: "speaking", NVDA: true}}
		if _, _, err := nvdaBrailleKey(b, key); err != nil {
			t.Fatalf("%s: %v", key, err)
		}
		return a.said[0].NVDACutOff
	}
	for key, want := range map[string]bool{"braille:scrollForward": true, "braille:scrollBack": true, "braille:toFocus": true,
		"braille:routing2": true, "braille:routing41": false, "braille:wiggle": false} {
		if got := cuts(key); got != want {
			t.Errorf("%s cut speech off: %v, want %v", key, got, want)
		}
	}
	set := NVDASettings(b)
	set.BrailleInterruptSpeechWhileScrolling = preset.NVDABoolFlagDisabled
	SetNVDASettings(b, &set)
	for key, want := range map[string]bool{"braille:scrollForward": false, "braille:scrollBack": false, "braille:toFocus": true} {
		if got := cuts(key); got != want {
			t.Errorf("interruptSpeechWhileScrolling disabled: %s cut speech off: %v, want %v", key, got, want)
		}
	}
	// In input help too (the speech effect comes before input help).
	nvdaKey(b, "NVDA+1")
	if cuts("braille:scrollForward") || !cuts("braille:routing2") {
		t.Error("input help, interruptSpeechWhileScrolling disabled: scrollForward cut speech, or routing2 didn't")
	}
	nvdaKey(b, "NVDA+1")
	set.BrailleInterruptSpeechWhileScrolling = ""
	SetNVDASettings(b, &set)
	if !cuts("braille:scrollForward") {
		t.Error("interruptSpeechWhileScrolling default: scrollForward didn't cut speech off")
	}
	// Input help: described, the scroll keys still scrolling.
	nvdaKey(b, "NVDA+1")
	if res := press("braille:routing2"); !strings.Contains(res, "described") || !reflect.DeepEqual(preset.NVDASaid(a.said), []string{"Routes the cursor to or activates the object under this braille cell"}) {
		t.Errorf("input help, routing: %q, NVDA %q", res, preset.NVDASaid(a.said))
	}
	if press("braille:dots1+2"); !reflect.DeepEqual(preset.NVDASaid(a.said), []string{"dot 1 2", "Inputs braille dots via the braille keyboard"}) {
		t.Errorf("input help, dots: NVDA %q", preset.NVDASaid(a.said))
	}
	if res := press("braille:scrollBack"); strings.Contains(res, "described") {
		t.Errorf("input help, scrollBack (bypassInputHelp): %q", res)
	}
	nvdaKey(b, "NVDA+1")
	// Asleep: nothing.
	if err := setNVDAMode(b, action.NVDAModeSleep); err != nil {
		t.Fatal(err)
	}
	if res := press("braille:scrollForward"); !strings.Contains(res, "asleep") || len(a.said) != 0 {
		t.Errorf("asleep: %q, %+v", res, a.said)
	}
	if cuts("braille:scrollForward") {
		t.Error("asleep, scrollForward cut speech off")
	}
	setNVDAMode(b, action.NVDAModeFocus)
	// The display off: none.
	SetNVDABraille(b, false)
	if res := press("braille:scrollForward"); !strings.Contains(res, "There is no braille display") {
		t.Errorf("display off: %q", res)
	}
	// Not a display key: not handled.
	if handled, _, _ := nvdaBrailleKey(b, "ArrowDown"); handled {
		t.Error("ArrowDown handled as a braille display key")
	}
}

// The review cursor's line: marked with cursorShapeReview (dot 8) under
// its cell, each field's text before its content; a routing key on a
// character moves the review cursor there, nothing said; on the cursor's
// cell again it would activate. The browse mode caret's line is marked
// with cursorShapeFocus (dots 7-8).
func TestNVDABrailleReviewRouting(t *testing.T) {
	b, a := nvdaBrailleTestBrowser()
	nodes := []cdpAXNode{
		axn("1", "", "RootWebArea", true, "", "2"),
		axn("2", "1", "paragraph", false, "", "3", "4", "6"),
		axn("3", "2", "StaticText", true, "Go"),
		axn("4", "2", "link", false, "Home", "5"),
		axn("5", "4", "StaticText", true, "Home"),
		axn("6", "2", "StaticText", true, "now"),
	}
	for i := range nodes {
		nodes[i].BackendNodeID = i + 1
	}
	buf := vbufFromNodes(nodes, pageDOM{}, nil)
	if len(buf.lines) == 0 {
		t.Fatal("no lines")
	}
	text, offs, content := nvdaBrailleLineCells(a, buf, 0)
	if text != "Go lnk Home now" {
		t.Fatalf("line %q", text)
	}
	// "Go" 0-1, its space 2 (content), "lnk" maps to Home's start (3),
	// "Home" 3-6, "now" 8-10.
	wantOffs := []int{0, 1, 3, 3, 3, 3, 3, 3, 4, 5, 6, 7, 8, 9, 10}
	if !reflect.DeepEqual(offs, wantOffs) || content[3] || !content[0] || !content[7] {
		t.Errorf("offsets %v (content %v), want %v", offs, content, wantOffs)
	}
	st := a.nvda
	// Browse mode's caret on "Home": dots 7-8 under its first cell.
	nvdaBrailleLine(a, buf, 0, 3, false)
	if got := nvdaBrailleShownNow(a); !reflect.DeepEqual(got, []string{"Go lnk Home now\n       ⣀"}) {
		t.Errorf("browse mode caret: %q", got)
	}
	// The review cursor at its start: dot 8.
	a.said = nil
	withReview(a, st, func() {
		setCursor(st, buf, 0, 0)
		nvdaBrailleLine(a, buf, 0, 0, false)
	})
	if got := nvdaBrailleShownNow(a); !reflect.DeepEqual(got, []string{"Go lnk Home now\n⢀"}) {
		t.Errorf("review cursor: %q", got)
	}
	// Routing key 13 is on "n" of "now" (cell 12, offset 8 of "Go Home now").
	a.said = nil
	handled, res, err := nvdaBrailleKey(b, "braille:routing13")
	if !handled || err != nil || res == nil || !strings.Contains(*res, "routed its review cursor") || !strings.Contains(*res, "Nothing was said") {
		t.Fatalf("routing13: %v %v %v", handled, res, err)
	}
	if got := nvdaBrailleShownNow(a); !reflect.DeepEqual(got, []string{"Go lnk Home now\n            ⢀"}) || len(preset.NVDASaid(a.said)) != 0 {
		t.Errorf("after routing: %q, NVDA %q", got, preset.NVDASaid(a.said))
	}
	if st.review.offset != 8 || st.braille.reviewing {
		t.Errorf("review cursor at %d (reviewing %v), want 8", st.review.offset, st.braille.reviewing)
	}
	// speakOnNavigatingByUnit: speech cancelled, then the line read as
	// moving by line reads it (speakLine).
	a.batching, a.batchFrom = true, 0
	a.said = nil
	sayNVDA(a, "speaking")
	nvdaBrailleCancelSpeech(a) // the key does it before the cursor moves
	withReview(a, st, func() { nvdaBrailleSpeakLine(a, buf, nil) })
	a.batching = false
	if !a.said[0].NVDACutOff || a.said[1].NVDACutOff {
		t.Errorf("speakOnNavigatingByUnit: the speech before not cut off, or the line cut off: %+v", a.said)
	}
	spoken := a.said[1:]
	a.said = nil
	withReview(a, st, func() {
		st.stack = nil
		speakLine(a, buf, 0)
	})
	if got, want := preset.NVDASaid(spoken), preset.NVDASaid(a.said); !reflect.DeepEqual(got, want) || len(want) == 0 {
		t.Errorf("speakOnNavigatingByUnit said %q, want the line %q", got, want)
	}
}

// Braille keyboard input's back-translation (en-ueb-g1): letters,
// capital and number signs, a space ending the number.
func TestNVDABrailleBackTranslate(t *testing.T) {
	cells := func(ds ...string) []int {
		var out []int
		for _, d := range ds {
			out = append(out, int(voBrailleChordFor(d, false).dots))
		}
		return out
	}
	for _, c := range []struct {
		in   []int
		want string
	}{
		{cells("125", "15", "123", "123", "135"), "hello"},
		{cells("6", "1", "12"), "Ab"},
		{append(cells("3456", "1", "12"), append([]int{0}, cells("1")...)...), "12 a"},
		{cells("3456"), ""},
		{cells("1", "78"), "a⣀"},
	} {
		if got := nvdaBrailleBackTranslate(c.in); got != c.want {
			t.Errorf("%v: %q, want %q", c.in, got, c.want)
		}
	}
	// The number sign makes no text: kept untranslated, spoken as its dots.
	_, a := nvdaBrailleTestBrowser()
	in := &a.nvda.braille.input
	in.cells = cells("3456")
	in.cursor = 1
	if text, ok := in.translate(false, true); text != "" || ok {
		t.Errorf("number sign: %q %v", text, ok)
	}
	in.cells = append(in.cells, cells("1")...)
	in.cursor = 2
	if text, ok := in.translate(false, true); text != "1" || !ok || in.start != 2 || in.cursor != 0 {
		t.Errorf("then a: %q %v (start %d, cursor %d)", text, ok, in.start, in.cursor)
	}
	if got := nvdaBrailleUntranslated(a); got != "" {
		t.Errorf("untranslated after the digit: %q", got)
	}
}

// restoreWindow finds the window's start again in the region it was in: a
// multiline field's second line shown alone (hidePreviousRegions), its
// window at its start, is at the text region's start again when the
// first line brings its properties back.
func TestNVDABrailleRestoreWindow(t *testing.T) {
	field := nvdaBrailleRegion{start: 0, end: 4, kind: nvdaRegionField, node: 7}
	st := &nvdaBrailleState{shown: "two", pan: 0, regions: []nvdaBrailleRegion{field}}
	back := []nvdaBrailleRegion{{start: 0, end: 14, kind: nvdaRegionObject, node: 7}, {start: 14, end: 18, kind: nvdaRegionField, node: 7}}
	if got := nvdaBrailleRestoreWindow(st, back, "Notes mln edt one", 14); got != 14 {
		t.Errorf("restored at %d, want 14", got)
	}
	// A position the region no longer has: its start.
	st.pan = 3
	short := []nvdaBrailleRegion{{start: 5, end: 7, kind: nvdaRegionField, node: 7}}
	if got := nvdaBrailleRestoreWindow(st, short, "abcd x", 5); got != 5 {
		t.Errorf("restored at %d, want 5", got)
	}
	// A region gone: the last region's start.
	if got := nvdaBrailleRestoreWindow(st, []nvdaBrailleRegion{{start: 2, end: 9, kind: nvdaRegionObject, node: 8}}, "ab cdefg", 2); got != 2 {
		t.Errorf("restored at %d, want 2", got)
	}
}
