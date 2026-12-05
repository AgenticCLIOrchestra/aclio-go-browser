package session

import "testing"

// NVDA's paragraph styles over a field's lines: by single line breaks each
// line ending in one ends a paragraph, the last line (no break) only goes
// back; by multiple, paragraphs are runs of lines between blank ones.
func TestFieldParagraphMoves(t *testing.T) {
	text := []rune("A1\nA2\n\nB1\nB2")
	lines := fieldLines(text) // A1, A2, "", B1, B2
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
