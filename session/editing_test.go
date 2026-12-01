package session

import "testing"

func TestEditKindOf(t *testing.T) {
	for k, want := range map[string]editKind{
		"a": editChar, "Shift+A": editChar, " ": editChar, "!": editChar,
		"ArrowLeft": editMoveChar, "End": editMoveChar, "Home": editMoveChar,
		"Control+ArrowRight": editMoveWord, "ArrowDown": editMoveLine, "PageUp": editMoveLine,
		"Control+Home": editMoveLine, "Control+ArrowUp": editMoveLine,
		"Backspace": editBackspace, "Shift+Backspace": editBackspace, "Control+Backspace": editBackspaceWord,
		"Delete": editDelete, "Control+Delete": editDeleteWord,
		"Shift+ArrowLeft": editSelect, "Shift+Control+End": editSelect, "Control+a": editSelect,
		"Tab": editNone, "Enter": editNone, "NVDA+a": editNone, "Alt+ArrowDown": editNone, "Control+c": editNone,
	} {
		if got := editKindOf(parseKey(k)); got != want {
			t.Errorf("editKindOf(%q) = %v, want %v", k, got, want)
		}
	}
}

// What NVDA reads at the caret by character, word and line.
func TestCaretUnits(t *testing.T) {
	text := []rune("one two\n\nthree, four")
	for _, c := range []struct {
		caret      int
		char, word string
		line       string
	}{
		{0, "o", "one", "one two"},
		{3, "space", "one", "one two"},   // a word's trailing space is part of it
		{7, "blank", "blank", "one two"}, // on the line break
		{8, "blank", "blank", "blank"},   // the empty line
		{14, "comma", "three,", "three, four"},
		{len(text), "blank", "blank", "three, four"},
	} {
		if got := charAtCaret(text, c.caret); got != c.char {
			t.Errorf("char at %d = %q, want %q", c.caret, got, c.char)
		}
		if got := wordAtCaret(text, c.caret); got != c.word {
			t.Errorf("word at %d = %q, want %q", c.caret, got, c.word)
		}
		if got := lineAtCaret(text, c.caret); got != c.line {
			t.Errorf("line at %d = %q, want %q", c.caret, got, c.line)
		}
	}
	for r, want := range map[rune]string{'a': "a", ' ': "space", ',': "comma", '*': "star", '#': "number", '⠃': "braille 1 2"} {
		if got := typedEcho(r, false); got != want {
			t.Errorf("typedEcho(%q) = %q, want %q", r, got, want)
		}
	}
	if got := typedEcho('x', true); got != "star" {
		t.Errorf("typed in a password field = %q, want star", got)
	}
}
