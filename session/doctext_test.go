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
		{"the root's text wraps", []docPiece{{text: "One two three four five", wrap: true, head: "One two "}, inline, block}, "One two", false},
		{"text then an inline object on the next line", []docPiece{text("Hello "), {text: string(embeddedChar), embedded: true, wrap: true}, text("After")}, "Hello", false},
		{"text, an inline object, then text that wraps", []docPiece{text("Hi "), inline, {text: " there and more", wrap: true, head: "there "}}, "Hi there", false},
		{"styled text then text that wraps", []docPiece{text("Hello "), text("world"), {text: " and more", wrap: true, head: " and "}}, "Hello world and", false},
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

// A wrap found in a text node's DOM data, mapped onto its name's words.
func TestDocLineHead(t *testing.T) {
	cases := []struct {
		text, head string
		mid        bool
		want       string
	}{
		{"One two three", "One two ", false, "One two "},
		{"One two three", "\n  One\n  two\n  ", false, "One two "},
		{"ONE TWO THREE", "One two ", false, "ONE TWO "},
		{"One twothree", "One two", true, "One two"},
		{"One", "", false, ""},
		{" and more words", " and ", false, " and "},
		{" and morewords", " and more", true, " and more"},
	}
	for _, c := range cases {
		if got := docLineHead(c.text, c.head, c.mid); got != c.want {
			t.Errorf("docLineHead(%q, %q, %v) = %q, want %q", c.text, c.head, c.mid, got, c.want)
		}
	}
}
