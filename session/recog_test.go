package session

import (
	"reflect"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// recogLines groups text boxes into an OCR result's lines: by vertical
// overlap, top to bottom, left to right, words cut at spaces with their
// estimated rectangles, words touching across boxes joined, and only what
// is inside the rectangle recognised.
func TestRecogLines(t *testing.T) {
	clip := recogRect{0, 0, 400, 200}
	boxes := []recogBox{
		// Given out of order: the second line first, its right half first.
		{Text: "line", recogRect: recogRect{60, 40, 40, 20}},
		{Text: "Second ", recogRect: recogRect{0, 42, 60, 16}},
		// The first line, in three boxes: "Wel" + "come" touch.
		{Text: "Wel", recogRect: recogRect{0, 0, 30, 20}},
		{Text: "come", recogRect: recogRect{30, 2, 40, 18}},
		{Text: " home", recogRect: recogRect{70, 0, 50, 20}},
		// Blank and empty boxes, and one outside the rectangle.
		{Text: "   ", recogRect: recogRect{0, 100, 30, 20}},
		{Text: "zero", recogRect: recogRect{0, 120, 0, 20}},
		{Text: "outside", recogRect: recogRect{500, 0, 70, 20}},
		// A third line, below.
		{Text: "End", recogRect: recogRect{10, 80, 30, 20}},
	}
	lines := recogLines(boxes, clip)
	var got [][]string
	for _, l := range lines {
		var words []string
		for _, w := range l {
			words = append(words, w.Text)
		}
		got = append(got, words)
	}
	want := [][]string{{"Welcome", "home"}, {"Second", "line"}, {"End"}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("lines %q, want %q", got, want)
	}
	// "home" starts one character into " home": a fifth of its box.
	if h := lines[0][1]; h.X != 80 || h.W != 40 || h.Y != 0 || h.H != 20 {
		t.Errorf("home's rectangle %+v, want 80,0 40x20", h.recogRect)
	}
	// The joined word spans both boxes.
	if w := lines[0][0]; w.X != 0 || w.W != 70 || w.Y != 0 || w.H != 20 {
		t.Errorf("Welcome's rectangle %+v, want 0,0 70x20", w.recogRect)
	}
	// "Second" is the box's first 6 of 7 characters.
	if s := lines[1][0]; s.W < 51.4 || s.W > 51.5 {
		t.Errorf("Second's width %v, want 6/7 of 60", s.W)
	}

	// Only the words whose centre is inside the rectangle.
	if got := recogLines(boxes, recogRect{0, 30, 75, 40}); len(got) != 1 || len(got[0]) != 1 || got[0][0].Text != "Second" {
		t.Errorf("clipped to the second line's left: %+v", got)
	}
	if got := recogLines(nil, clip); len(got) != 0 {
		t.Errorf("no boxes: %+v", got)
	}
}

// The result's text and offsets are LinesWordsResult's: words joined by a
// space, each line ended by a line feed; words run to the next word's
// start, lines to their line feed, and past the last one an empty line.
// Moving is OffsetsTextInfo.move's, one past the end allowed.
func TestRecogResultUnits(t *testing.T) {
	res := newRecogResult([][]recogWordBox{
		{{Text: "Hello"}, {Text: "world"}},
		{{Text: "Bye"}},
	})
	if got := string(res.text); got != "Hello world\nBye\n" {
		t.Fatalf("text %q", got)
	}
	if !reflect.DeepEqual(res.lines, []int{12, 16}) {
		t.Errorf("line ends %v", res.lines)
	}
	for _, c := range []struct {
		u    recogUnit
		o    int
		s, e int
	}{
		{recogWordUnit, 0, 0, 6},
		{recogWordUnit, 8, 6, 12},
		{recogWordUnit, 14, 12, 16},
		{recogLine, 3, 0, 12},
		{recogLine, 12, 12, 16},
		{recogLine, 16, 16, 16},
		{recogCharacter, 4, 4, 5},
	} {
		if s, e := res.unitAt(c.u, c.o); s != c.s || e != c.e {
			t.Errorf("unit %d at %d: (%d, %d), want (%d, %d)", c.u, c.o, s, e, c.s, c.e)
		}
	}
	for _, c := range []struct {
		u        recogUnit
		from, n  int
		to       int
		moved    bool
		endPoint string
	}{
		{recogLine, 0, 1, 12, true, ""},
		{recogLine, 12, 1, 16, true, ""}, // onto the empty line past the end
		{recogLine, 16, 1, 16, false, ""},
		{recogLine, 12, -1, 0, true, ""},
		{recogLine, 0, -1, 0, false, ""},
		{recogLine, 0, 5, 16, true, ""}, // a page down stops at the end
		{recogWordUnit, 0, 1, 6, true, ""},
		{recogWordUnit, 6, -1, 0, true, ""},
		{recogCharacter, 15, 1, 16, true, ""},
		{recogCharacter, 16, 1, 16, false, ""},
		{recogCharacter, 16, 1, 17, true, "end"}, // a selection's end may go one past
	} {
		if to, moved := res.move(c.u, c.from, c.n, c.endPoint); to != c.to || moved != c.moved {
			t.Errorf("move unit %d from %d by %d (%q): %d %v, want %d %v", c.u, c.from, c.n, c.endPoint, to, moved, c.to, c.moved)
		}
	}
	if w, ok := res.wordAt(9); !ok || w.offset != 6 {
		t.Errorf("word at 9: %+v %v, want world's", w, ok)
	}
	if _, ok := newRecogResult(nil).wordAt(0); ok {
		t.Error("an empty result has a word")
	}
}

// A message window's document (messageDoc): browse mode's words within a
// line, and no character between two lines (breakless: the line feed goes
// with the line's last character and word), no move past the end (a
// virtual buffer's). The Log Viewer's edit text: a line feed a unit of its
// own.
func TestTextResultUnits(t *testing.T) {
	res := messageDoc(&nvdaState{settings: preset.NVDADefaults()}, []string{"Hello world.", "Bye"})
	if got := string(res.text); got != "Hello world.\nBye\n" || !reflect.DeepEqual(res.lines, []int{13, 17}) {
		t.Fatalf("text %q, line ends %v", got, res.lines)
	}
	for _, c := range []struct {
		u    recogUnit
		o    int
		s, e int
	}{
		{recogWordUnit, 0, 0, 6},
		{recogWordUnit, 7, 6, 11},
		{recogWordUnit, 11, 11, 13}, // "." and the line feed
		{recogWordUnit, 12, 11, 13},
		{recogWordUnit, 13, 13, 17},
		{recogCharacter, 10, 10, 11},
		{recogCharacter, 11, 11, 13},
		{recogCharacter, 12, 11, 13},
		{recogLine, 14, 13, 17},
	} {
		if s, e := res.unitAt(c.u, c.o); s != c.s || e != c.e {
			t.Errorf("unit %d at %d: (%d, %d), want (%d, %d)", c.u, c.o, s, e, c.s, c.e)
		}
	}
	for _, c := range []struct {
		u       recogUnit
		from, n int
		to      int
		moved   bool
	}{
		{recogCharacter, 11, 1, 13, true}, // past the line feed
		{recogCharacter, 13, -1, 11, true},
		{recogCharacter, 15, 1, 17, false}, // the last character: no further
		{recogWordUnit, 6, 1, 11, true},
		{recogWordUnit, 11, 1, 13, true},
		{recogLine, 13, 1, 17, false}, // the last line: no line past it
	} {
		to, moved := res.move(c.u, c.from, c.n, "")
		if moved != c.moved || moved && to != c.to {
			t.Errorf("move unit %d from %d by %d: %d %v, want %d %v", c.u, c.from, c.n, to, moved, c.to, c.moved)
		}
	}
	// The Log Viewer's: the line feed a word of its own.
	text := []rune("INFO - x\n\nnext\n")
	for _, c := range []struct{ o, s, e int }{{0, 0, 5}, {5, 5, 7}, {8, 8, 9}, {9, 9, 10}, {10, 10, 14}, {15, 15, 16}} {
		if s, e := lineWordAt(wordUnit{seg: wordSegICU}, text, c.o, false); s != c.s || e != c.e {
			t.Errorf("Log Viewer word at %d: (%d, %d), want (%d, %d)", c.o, s, e, c.s, c.e)
		}
	}
}

// LiveText speaks a refreshed result's new text as NVDA's DiffMatchPatch
// gives it: the text a character diff finds inserted, line by line, blank
// lines left out, and nothing for a single line of one character.
func TestRecogLiveText(t *testing.T) {
	for _, c := range []struct {
		old, cur string
		want     []string
	}{
		{"Alice: hi\n", "Alice: hi\nBob: hello\n", []string{"Bob: hello"}},
		{"Status: idle\n", "Status: busy\n", []string{"busy"}},             // only the inserted text
		{"Items: 4\n", "Items: 5\n", nil},                                  // a one-character insert
		{"Bob: hello\n", "Bob: see you\n", []string{"see you"}},            // semantic cleanup: one insert
		{"Alice: hi\n", "Carol: bye\nAlice: hi\n", []string{"Carol: bye"}}, // a new line, whole
		{"a b\nc d\n", "c d\na b\n", []string{"c d", "a b"}},               // semantic cleanup: all replaced
		{"ok\n", "ok\nok\n", []string{"ok"}},
		{"one\n", "one\n\n", nil},
		{"Count: 9\n", "Count: 9\n7\n", nil}, // one character: taken for a typed one
		{"x\n", "", nil},
	} {
		st := &nvdaState{settings: preset.NVDADefaults()}
		a := &announcer{nvda: st}
		recogLiveText(a, &recogResult{text: []rune(c.old)}, &recogResult{text: []rune(c.cur)})
		if got := preset.NVDASaid(a.said); len(got) != len(c.want) || len(got) > 0 && !reflect.DeepEqual(got, c.want) {
			t.Errorf("%q to %q: said %q, want %q", c.old, c.cur, got, c.want)
		}
		// Off with reportDynamicContentChanges off.
		st.settings.ReportDynamicContentChanges = false
		a.said = nil
		recogLiveText(a, &recogResult{text: []rune(c.old)}, &recogResult{text: []rune(c.cur)})
		if got := preset.NVDASaid(a.said); len(got) != 0 {
			t.Errorf("%q to %q with dynamic content changes off: said %q", c.old, c.cur, got)
		}
	}
}

// The Result's automatic refresh: a recognition scheduled runs after the
// next action, not the one that scheduled it; one due while a window of
// NVDA's has the focus is dropped with those after it, LiveText stopping;
// the Result's focus coming back starts LiveText again, with automatic
// refresh on.
func TestRecogAutoRefreshFocus(t *testing.T) {
	st := &nvdaState{settings: preset.NVDADefaults()}
	st.settings.OCRAutoRefresh = true
	a := &announcer{nvda: st}
	d := &recogDoc{res: &recogResult{text: []rune("Alice: hi\n"), lines: []int{10}}, scheduled: true}
	st.recog = d
	recogGainFocus(a, d)
	if !d.monitoring || preset.NVDASaid(a.said)[0] != "Result" {
		t.Fatalf("gaining focus: monitoring %v, said %q", d.monitoring, preset.NVDASaid(a.said))
	}
	recogAutoRefresh(a) // the action that scheduled it ends
	if !d.scheduled || !d.due {
		t.Fatalf("after its own action: scheduled %v, due %v; want both", d.scheduled, d.due)
	}
	st.message = &browseableMsg{}
	recogAutoRefresh(a)
	if d.scheduled || d.due || d.monitoring {
		t.Errorf("due behind a message window: scheduled %v, due %v, monitoring %v; want none", d.scheduled, d.due, d.monitoring)
	}
	st.message = nil
	recogGainFocus(a, d)
	if !d.monitoring || d.scheduled {
		t.Errorf("focus back: monitoring %v, scheduled %v; want LiveText on, nothing scheduled", d.monitoring, d.scheduled)
	}
}

func TestMessageClipboardText(t *testing.T) {
	for in, want := range map[string]string{
		"Hello world.\n":              "Hello world.",
		"Hello world.\nSecond line\n": "Hello world.\r\nSecond line",
		"Second":                      "Second",
		"":                            "",
	} {
		if got := messageClipboardText([]rune(in)); got != want {
			t.Errorf("messageClipboardText(%q) = %q, want %q", in, got, want)
		}
	}
}
