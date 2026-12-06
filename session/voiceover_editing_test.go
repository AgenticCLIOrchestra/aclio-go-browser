package session

import (
	"reflect"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// VoiceOver's echo of a key in a field: the character typed and the word it
// finishes, the text deleted, the text the caret passed or the line arrived
// on, never the field's whole value; nothing in a password field.
func TestVoiceOverEcho(t *testing.T) {
	at := func(text string, caret int) fieldCaret {
		return fieldCaret{Text: text, Start: caret, End: caret, OK: true}
	}
	pw := func(text string, caret int) fieldCaret {
		c := at(text, caret)
		c.Protected = true
		return c
	}
	for _, c := range []struct {
		name          string
		lang          preset.Language
		line          bool
		before, after fieldCaret
		want          []string
	}{
		{"first character", "", false, at("", 0), at("h", 1), []string{"h"}},
		{"second character", "", false, at("h", 1), at("hi", 2), []string{"i"}},
		{"space ends a word", "", false, at("hi", 2), at("hi ", 3), []string{"hi"}},
		{"space with no word", "", false, at("hi ", 3), at("hi  ", 4), []string{"space"}},
		{"punctuation ends a word", "", false, at("hi there", 8), at("hi there.", 9), []string{"there", "period"}},
		{"British punctuation", preset.LanguageEnGB, false, at("hi", 2), at("hi.", 3), []string{"hi", "full stop"}},
		{"typed inside a word", "", false, at("helo", 3), at("hello", 4), []string{"l"}},
		{"capital", "", false, at("", 0), at("H", 1), []string{"H"}},
		{"new line ends a word", "", false, at("a", 1), at("a\n", 2), []string{"a"}},
		{"backspace", "", false, at("abc", 3), at("ab", 2), []string{"c"}},
		{"backspace a space", "", false, at("ab ", 3), at("ab", 2), []string{"space"}},
		{"delete a word", "", false, at("hi there", 8), at("hi ", 3), []string{"there"}},
		{"replace a selection", "", false, fieldCaret{Text: "abc", Start: 0, End: 3, OK: true}, at("x", 1), []string{"x"}},
		{"arrow left", "", false, at("abc", 3), at("abc", 2), []string{"c"}},
		{"arrow right", "", false, at("ab c", 2), at("ab c", 3), []string{"space"}},
		{"word left", "", false, at("hi there", 8), at("hi there", 3), []string{"there"}},
		{"word right", "", false, at("hi there", 0), at("hi there", 3), []string{"hi"}},
		{"line down", "", true, at("one\ntwo", 1), at("one\ntwo", 5), []string{"two"}},
		{"blank line", "", true, at("one\n\ntwo", 1), at("one\n\ntwo", 4), []string{"blank"}},
		{"caret at an edge", "", false, at("abc", 0), at("abc", 0), nil},
		{"selection", "", false, at("abc", 0), fieldCaret{Text: "abc", Start: 0, End: 1, OK: true}, nil},
		{"password typing", "", false, pw("•", 1), pw("••", 2), nil},
		{"password backspace", "", false, pw("••", 2), pw("•", 1), nil},
	} {
		if got := voiceOverEcho(c.lang, c.line, c.before, c.after); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
}

// Which keys VoiceOver may echo, and which move by line.
func TestVoiceOverKeyEchoes(t *testing.T) {
	for _, c := range []struct {
		key          string
		echoes, line bool
	}{
		{"a", true, false}, {"Space", true, false}, {"Enter", true, false},
		{"Backspace", true, false}, {"Delete", true, false}, {"Control+Backspace", true, false},
		{"ArrowLeft", true, false}, {"Control+ArrowRight", true, false}, {"Home", true, false},
		{"ArrowUp", true, true}, {"PageDown", true, true},
		{"Tab", false, false}, {"Escape", false, false}, {"Control+a", false, false}, {"Insert+t", false, false},
	} {
		if echoes, line := voiceOverKeyEchoes(parseKey(c.key)); echoes != c.echoes || line != c.line {
			t.Errorf("%s: echoes %v line %v, want %v %v", c.key, echoes, line, c.echoes, c.line)
		}
	}
}

// Only a key that moves the caret without typing places a rich text
// editor's caret in NVDA's buffer (rebuilt for it): typing and deleting
// change the text, echoed from that.
func TestVoiceOverKeyMoves(t *testing.T) {
	for key, want := range map[string]bool{
		"ArrowLeft": true, "Control+ArrowRight": true, "Alt+ArrowLeft": true, "ArrowUp": true,
		"Home": true, "End": true, "PageUp": true, "PageDown": true,
		"a": false, "Space": false, "Enter": false, "Backspace": false, "Delete": false, "Insert+ArrowDown": false,
	} {
		if got := voiceOverKeyMoves(parseKey(key)); got != want {
			t.Errorf("voiceOverKeyMoves(%q) = %v, want %v", key, got, want)
		}
	}
}
