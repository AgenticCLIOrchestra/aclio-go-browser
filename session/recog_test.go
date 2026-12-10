package session

import (
	"reflect"
	"testing"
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
