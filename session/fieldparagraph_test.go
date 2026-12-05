package session

import "testing"

// A field's lines as laid out: broken at line breaks and where it wraps,
// the caret at a wrap on the wrapped line.
func TestFieldLinesWrapped(t *testing.T) {
	text := []rune("one two three\nfour")
	wraps := []int{8} // "three" wrapped
	lines := fieldLines(text, wraps)
	want := []fieldLine{{0, 8, false}, {8, 13, true}, {14, 18, false}}
	if len(lines) != len(want) {
		t.Fatalf("lines %v, want %v", lines, want)
	}
	for i := range want {
		if lines[i] != want[i] {
			t.Errorf("line %d: %v, want %v", i, lines[i], want[i])
		}
	}
	for off, want := range map[int]string{0: "one two ", 7: "one two ", 8: "three", 13: "three", 14: "four", 18: "four"} {
		if got := fieldLineText(text, wraps, off); got != want {
			t.Errorf("line at %d: %q, want %q", off, got, want)
		}
	}
}

// NVDA's paragraph styles over a field's lines: by single line breaks each
// line ending in one ends a paragraph, the last line (no break) only goes
// back; by multiple, paragraphs are runs of lines between blank ones.
func TestFieldParagraphMoves(t *testing.T) {
	text := []rune("A1\nA2\n\nB1\nB2")
	lines := fieldLines(text, nil) // A1, A2, "", B1, B2
	for _, c := range []struct {
		from    int
		forward bool
		want    int
		moved   bool
	}{
		{0, true, 1, true},
		{3, true, 4, true},
		{4, true, 4, false},
		{4, false, 3, true},
		{1, false, 0, true},
		{0, false, 0, false},
	} {
		got, moved := singleBreakMove(lines, c.from, c.forward)
		if got != c.want || moved != c.moved {
			t.Errorf("single from %d forward=%v: %d, %v; want %d, %v", c.from, c.forward, got, moved, c.want, c.moved)
		}
	}
	for _, c := range []struct {
		from    int
		forward bool
		want    int
		moved   bool
	}{
		{0, true, 3, true},   // A → B
		{3, true, 3, false},  // B is the last
		{4, false, 0, true},  // inside B: back to A's top
		{1, false, 1, false}, // inside A: none before
	} {
		got, moved := multiBreakMove(text, lines, c.from, c.forward)
		if got != c.want || moved != c.moved {
			t.Errorf("multi from %d forward=%v: %d, %v; want %d, %v", c.from, c.forward, got, moved, c.want, c.moved)
		}
	}
}
