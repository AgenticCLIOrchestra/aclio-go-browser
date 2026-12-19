package session

import (
	"reflect"
	"testing"
)

// Words as Chrome's en-US checker (Hunspell's en_US) takes them: stems,
// affixed forms, Hunspell's case rules, contractions.
func TestSpelledRight(t *testing.T) {
	for _, w := range []string{"the", "cat", "cats", "walked", "walking", "happiness", "unhappy", "reopened",
		"The", "THE", "I", "don't", "don’t", "London", "LONDON", "it's", "dog's", "a"} {
		if !spelledRight(w) {
			t.Errorf("%q: misspelled, want spelled right", w)
		}
	}
	for _, w := range []string{"teh", "recieve", "seperate", "london", "tHe", "walkked", "xyzzyq", "1th"} {
		if spelledRight(w) {
			t.Errorf("%q: spelled right, want misspelled", w)
		}
	}
}

// The words checked: letters with inner apostrophes; none with a digit or
// another script's letter.
func TestSpellWords(t *testing.T) {
	got := spellWords([]rune("Teh cat's 'quote' abc123 привет well-known"))
	want := [][2]int{{0, 3}, {4, 9}, {11, 16}, {32, 36}, {37, 42}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("spellWords: %v, want %v", got, want)
	}
}

// spellRuns marks misspelled words, but not the one the caret was left at
// the end of by typing.
func TestSpellRuns(t *testing.T) {
	text := []rune("teh cat recieve")
	want := []markRun{{0, 3, textMarks{spelling: true}}, {8, 15, textMarks{spelling: true}}}
	if got := spellRuns(text, -1); !reflect.DeepEqual(got, want) {
		t.Errorf("caret gone: %v, want %v", got, want)
	}
	if got := spellRuns(text, 15); !reflect.DeepEqual(got, want[:1]) {
		t.Errorf("typing recieve: %v, want %v", got, want[:1])
	}
	if !misspelledBefore("I saw teh", " ") || !misspelledBefore("teh", ",") || misspelledBefore("I saw the", " ") || misspelledBefore("teh ", " ") || misspelledBefore("twoa", "1") {
		t.Error("misspelledBefore: want only a misspelled word ending before the typed character")
	}
}

// Chrome's markers over a page's: a grammar error under one is neither
// (Chromium's "spelling,grammar"), marked text a spelling error.
func TestWithSpelling(t *testing.T) {
	page := []markRun{{0, 3, textMarks{grammar: true}}, {4, 7, textMarks{marked: true}}}
	spell := []markRun{{0, 3, textMarks{spelling: true}}, {4, 7, textMarks{spelling: true}}, {8, 11, textMarks{spelling: true}}}
	want := []markRun{{0, 3, textMarks{chrome: true}}, {4, 7, textMarks{spelling: true}}, {8, 11, textMarks{spelling: true}}}
	if got := withSpelling(page, spell); !reflect.DeepEqual(got, want) {
		t.Errorf("withSpelling: %v, want %v", got, want)
	}
}
