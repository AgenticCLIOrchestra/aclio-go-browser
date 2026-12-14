package session

import (
	"reflect"
	"testing"
)

// NVDA's words, as icu.calculateWordOffsets finds them: UAX #29 segments,
// spaces kept with the word before.
func TestNVDAWordOffsets(t *testing.T) {
	words := func(s string) []string {
		text := []rune(s)
		var out []string
		for off := 0; off < len(text); {
			st, e := nvdaWordOffsets(text, off)
			if st > off || e <= off {
				t.Fatalf("%q: word at %d is [%d, %d)", s, off, st, e)
			}
			out = append(out, string(text[st:e]))
			off = e
		}
		return out
	}
	for _, c := range []struct {
		text string
		want []string
	}{
		{"Hello, world.", []string{"Hello", ", ", "world", "."}},
		{"e-mail", []string{"e", "-", "mail"}},
		{"don't stop", []string{"don't ", "stop"}},
		{"see example.com now", []string{"see ", "example.com ", "now"}},
		{"3.5 kg", []string{"3.5 ", "kg"}},
		{"Read the  terms", []string{"Read ", "the  ", "terms"}},
		{"  lead", []string{"  ", "lead"}},
		{"a\tb", []string{"a\t", "b"}},
		{"no break", []string{"no ", "break"}}, // a no-break space breaks words as a space
		{"(a)", []string{"(", "a", ")"}},
		{"foo...bar", []string{"foo", ".", ".", ".", "bar"}},
	} {
		if got := words(c.text); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%q: words %q, want %q", c.text, got, c.want)
		}
	}
	text := []rune("Hello world")
	for _, c := range []struct{ off, s, e int }{
		{0, 0, 6}, {3, 0, 6}, {5, 0, 6}, // on the space: the word before
		{6, 6, 11}, {11, 11, 12}, {20, 20, 21}, // past the end: (off, off+1)
	} {
		if s, e := nvdaWordOffsets(text, c.off); s != c.s || e != c.e {
			t.Errorf("word at %d = [%d, %d), want [%d, %d)", c.off, s, e, c.s, c.e)
		}
	}
	if s, e := nvdaWordIn([]rune("Visit example now"), 6, 14, 6); s != 6 || e != 14 {
		t.Errorf("clipped to its field: [%d, %d)", s, e)
	}
}

// One character, stripped, is spelled; a single space too.
func TestWordSpelledAt(t *testing.T) {
	text := []rune("Hello, world. a  ")
	for _, c := range []struct {
		s, e, at int
		ok       bool
	}{
		{0, 5, 0, false}, {5, 7, 5, true}, {12, 14, 12, true}, {14, 17, 14, true}, {15, 17, 0, false}, {16, 17, 16, true},
	} {
		if at, ok := wordSpelledAt(text, c.s, c.e); ok != c.ok || ok && at != c.at {
			t.Errorf("[%d, %d): %d %v, want %d %v", c.s, c.e, at, ok, c.at, c.ok)
		}
	}
}

// Chromium's IA2 word in a field: a word start to the next, a punctuation
// run a word of its own, spaces with the word before.
func TestChromeWordAt(t *testing.T) {
	text := []rune("Hello, world. e-mail (a)\nnext")
	for _, c := range []struct {
		caret int
		want  string
	}{
		{0, "Hello"}, {5, ", "}, {6, ", "}, {7, "world"}, {11, "world"}, {12, ". "}, {13, ". "},
		{14, "e"}, {15, "-"}, {16, "mail "}, {21, "("}, {22, "a"}, {23, ")"}, {24, "\n"}, {25, "next"},
	} {
		s, e := chromeWordAt(text, c.caret)
		if got := string(text[s:e]); got != c.want {
			t.Errorf("word at %d = %q, want %q", c.caret, got, c.want)
		}
	}
	if s, e := chromeWordAt([]rune("(a"), 0); string([]rune("(a")[s:e]) != "(" {
		t.Errorf("before the line's first word: [%d, %d)", s, e)
	}
}
