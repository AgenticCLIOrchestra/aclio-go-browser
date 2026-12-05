package session

import "testing"

// Moving by sentence: forward to the next sentence's start (the next line's
// after a line's last), back to the start of the sentence before the
// caret; nothing past either end.
func TestSentenceMove(t *testing.T) {
	text := []rune("One. Two.\nThree")
	for _, c := range []struct {
		off     int
		forward bool
		want    int
		moved   bool
	}{
		{0, true, 5, true},    // One. → Two.
		{2, true, 5, true},    // inside One.
		{5, true, 10, true},   // Two. → Three
		{10, true, 10, false}, // Three is the last
		{10, false, 5, true},  // Three → Two.
		{7, false, 5, true},   // inside Two.: its start
		{5, false, 0, true},   // Two. → One.
		{0, false, 0, false},
	} {
		got, moved := sentenceMove(text, c.off, c.forward)
		if got != c.want || moved != c.moved {
			t.Errorf("from %d forward=%v: %d, %v; want %d, %v", c.off, c.forward, got, moved, c.want, c.moved)
		}
	}
}
