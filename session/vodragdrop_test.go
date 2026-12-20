package session

import "testing"

// VO-Comma marks, VO-Period / VO-Less Than / VO-Greater Than drop, however
// the key is written; the drop points are the centre and, inset, the top left
// and bottom right of the item's box.
func TestVoiceOverDragKeys(t *testing.T) {
	for _, c := range []struct {
		key   string
		mark  bool
		where voDropWhere
	}{
		{"VO+Comma", true, 0},
		{"VO+,", true, 0},
		{"VO+Period", false, voDropOn},
		{"VO+.", false, voDropOn},
		{"VO+<", false, voDropBefore},
		{"VO+Shift+Comma", false, voDropBefore},
		{"VO+Shift+,", false, voDropBefore},
		{"VO+>", false, voDropAfter},
		{"VO+Shift+Period", false, voDropAfter},
	} {
		mark, where, ok := voDragKeyOf(parseKey(c.key))
		if !ok || mark != c.mark || where != c.where {
			t.Errorf("%s: mark %v, where %v, ok %v", c.key, mark, where, ok)
		}
	}
	for _, s := range []string{"VO+Command+Comma", "VO+Fn+Period", "Comma", "VO+Slash", "VO+M"} {
		if voIsDragKey(parseKey(s)) {
			t.Errorf("%s is a drag and drop key", s)
		}
	}
	b := voBox{top: 100, bottom: 140, left: 10, right: 210}
	for where, want := range map[voDropWhere][2]float64{voDropOn: {110, 120}, voDropBefore: {14, 104}, voDropAfter: {206, 136}} {
		if x, y := voDropPoint(b, where); x != want[0] || y != want[1] {
			t.Errorf("voDropPoint(%v) = %v, %v; want %v", where, x, y, want)
		}
	}
	// A small item: a quarter of its size in.
	small := voBox{top: 0, bottom: 8, left: 0, right: 8}
	if x, y := voDropPoint(small, voDropBefore); x != 2 || y != 2 {
		t.Errorf("voDropPoint(small, before) = %v, %v", x, y)
	}
}
