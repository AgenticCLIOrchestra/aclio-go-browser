package session

import (
	"strings"
	"testing"
)

// The root web area's first line, as Chromium's line boundary on its
// hypertext gives it, and how NVDA speaks it.
func TestDocFirstLine(t *testing.T) {
	text := func(s string) docPiece { return docPiece{text: s} }
	inline := docPiece{text: string(embeddedChar), embedded: true}
	block := docPiece{text: string(embeddedChar), embedded: true, block: true}
	cases := []struct {
		name   string
		pieces []docPiece
		spoken string
		blank  bool
	}{
		{"empty", nil, "", true},
		{"text then an inline object then a block", []docPiece{text("Hello "), inline, block, text("After")}, "Hello", false},
		{"a block first", []docPiece{block, text("After")}, "", false},
		{"text then a block", []docPiece{text("Hello"), block}, "Hello", false},
		{"a line break", []docPiece{text("One"), text("\n"), text("Two")}, "One", false},
		{"a line break first", []docPiece{text("\n"), text("Two")}, "", true},
	}
	for _, c := range cases {
		line := docFirstLine(c.pieces)
		if got := strings.Join(strings.Fields(strings.ReplaceAll(docSpoken(line), string(embeddedChar), " ")), " "); got != c.spoken {
			t.Errorf("%s: spoken %q, want %q", c.name, got, c.spoken)
		}
		if got := docBlank(line); got != c.blank {
			t.Errorf("%s: blank %v, want %v", c.name, got, c.blank)
		}
	}
}
