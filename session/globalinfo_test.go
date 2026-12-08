package session

import "testing"

// NVDA's location messages: a text position in screen pixels, an object's
// edges as parts of the screen to one decimal.
func TestLocationMessages(t *testing.T) {
	r := screenRect{X: 192.6, Y: 108, W: 960, H: 54, ScreenW: 1920, ScreenH: 1080, OK: true}
	if got, want := positionedAt(nil, r), "Positioned at 192, 108"; got != want {
		t.Errorf("positionedAt = %q, want %q", got, want)
	}
	want := "Object edges positioned 10.0 percent from left edge of screen, 10.0 percent from top edge of screen, width is 50.0 percent of screen, height is 5.0 percent of screen"
	if got := objectEdges(nil, r); got != want {
		t.Errorf("objectEdges = %q", got)
	}
	// The second press of NVDA+Numpad Delete with nothing focused: the
	// document, a viewport filling the screen below a 120 pixel frame.
	doc := screenRect{X: 0, Y: 120, W: 1920, H: 960, ScreenW: 1920, ScreenH: 1080, OK: true}
	want = "Object edges positioned 0.0 percent from left edge of screen, 11.1 percent from top edge of screen, width is 100.0 percent of screen, height is 88.9 percent of screen"
	if got := objectEdges(nil, doc); got != want {
		t.Errorf("objectEdges(document) = %q", got)
	}
}
