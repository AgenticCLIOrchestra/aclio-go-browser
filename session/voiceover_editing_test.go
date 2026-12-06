package session

import (
	"reflect"
	"runtime"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// VoiceOver's echo of a key in a field: the character typed and the word it
// finishes, the text deleted, the text the caret passed or the line arrived
// on, the text a selection change added ("selected") or took out
// ("unselected"), never the field's whole value; nothing in a password field.
func TestVoiceOverEcho(t *testing.T) {
	at := func(text string, caret int) fieldCaret {
		return fieldCaret{Text: text, Start: caret, End: caret, OK: true}
	}
	sel := func(text string, start, end int) fieldCaret {
		return fieldCaret{Text: text, Start: start, End: end, OK: true}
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
		{"symbol typed", "", false, at("a", 1), at("a@", 2), []string{"a", "at"}},
		{"plus typed alone", "", false, at("a ", 2), at("a +", 3), []string{"plus"}},
		{"backspace a bracket", "", false, at("f(", 2), at("f", 1), []string{"left paren"}},
		{"arrow onto an asterisk", "", false, at("a*b", 2), at("a*b", 1), []string{"asterisk"}},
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
		{"select a character", "", false, at("abc", 0), sel("abc", 0, 1), []string{"a", "selected"}},
		{"select a space", "", false, at("ab c", 2), sel("ab c", 2, 3), []string{"space", "selected"}},
		{"select a comma backward", "", false, at("a,b", 2), sel("a,b", 1, 2), []string{"comma", "selected"}},
		{"extend by a character", "", false, sel("hello", 0, 1), sel("hello", 0, 2), []string{"e", "selected"}},
		{"select a word", "", false, at("hello world", 0), sel("hello world", 0, 5), []string{"hello", "selected"}},
		{"select to the end", "", false, at("hi there", 3), sel("hi there", 3, 8), []string{"there", "selected"}},
		{"select a line", "", true, at("one\ntwo", 0), sel("one\ntwo", 0, 4), []string{"one", "selected"}},
		{"select all", "", false, sel("hello world", 6, 8), sel("hello world", 0, 11), []string{"hello", "rld", "selected"}},
		{"shrink by a character", "", false, sel("hello", 0, 2), sel("hello", 0, 1), []string{"e", "unselected"}},
		{"shrink by a word", "", false, sel("hello world", 0, 11), sel("hello world", 0, 6), []string{"world", "unselected"}},
		{"across the anchor", "", false, sel("abc", 1, 2), sel("abc", 2, 3), []string{"c", "selected", "b", "unselected"}},
		{"collapse", "", false, sel("hello", 0, 5), at("hello", 0), []string{"hello", "unselected"}},
		{"collapse a character", "", false, sel("ab", 1, 2), at("ab", 2), []string{"b", "unselected"}},
		{"British full stop", preset.LanguageEnGB, false, at("a.", 1), sel("a.", 1, 2), []string{"full stop", "selected"}},
		{"password selection", "", false, pw("••", 2), func() fieldCaret { c := pw("••", 0); c.End = 2; return c }(), nil},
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
		{"Shift+ArrowLeft", true, false}, {"Shift+Control+ArrowRight", true, false}, {"Shift+Alt+ArrowLeft", true, false},
		{"Shift+Home", true, false}, {"Shift+End", true, false}, {"Shift+ArrowDown", true, true}, {"Shift+PageUp", true, true},
		{selectAllKey(), true, false}, {otherSelectAllKey(), false, false}, {"Shift+Control+a", false, false},
		{"Tab", false, false}, {"Escape", false, false}, {"Control+c", false, false}, {"Insert+t", false, false},
	} {
		if echoes, line := voiceOverKeyEchoes(parseKey(c.key)); echoes != c.echoes || line != c.line {
			t.Errorf("%s: echoes %v line %v, want %v %v", c.key, echoes, line, c.echoes, c.line)
		}
	}
}

// selectAllKey is the page's select-all: Control+A, Meta+A (Command+A) in
// Chromium on macOS; otherSelectAllKey the other platform's, which isn't.
func selectAllKey() string {
	if runtime.GOOS == "darwin" {
		return "Meta+a"
	}
	return "Control+a"
}

func otherSelectAllKey() string {
	if runtime.GOOS == "darwin" {
		return "Control+a"
	}
	return "Meta+a"
}

// Only a key that moves the caret without typing places a rich text
// editor's caret in NVDA's buffer (rebuilt for it): typing and deleting
// change the text, echoed from that.
func TestVoiceOverKeyMoves(t *testing.T) {
	for key, want := range map[string]bool{
		"ArrowLeft": true, "Control+ArrowRight": true, "Alt+ArrowLeft": true, "ArrowUp": true,
		"Home": true, "End": true, "PageUp": true, "PageDown": true,
		"Shift+ArrowLeft": true, "Shift+Control+ArrowRight": true, "Shift+End": true, "Shift+ArrowDown": true,
		"Control+a": false, "a": false, "Space": false, "Enter": false, "Backspace": false, "Delete": false, "Insert+ArrowDown": false,
	} {
		if got := voiceOverKeyMoves(parseKey(key)); got != want {
			t.Errorf("voiceOverKeyMoves(%q) = %v, want %v", key, got, want)
		}
	}
}
