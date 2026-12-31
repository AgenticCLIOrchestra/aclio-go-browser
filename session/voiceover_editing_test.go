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
// ("unselected"), never the field's whole value; in a password field a sound
// for each character typed, nothing else.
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
		{"backspace a bracket", "", false, at("f(", 2), at("f", 1), []string{"(lower pitch)", "left paren"}},
		{"arrow onto an asterisk", "", false, at("a*b", 2), at("a*b", 1), []string{"asterisk"}},
		{"capital", "", false, at("", 0), at("H", 1), []string{"(higher pitch)", "H"}},
		{"new line ends a word", "", false, at("a", 1), at("a\n", 2), []string{"a"}},
		{"backspace", "", false, at("abc", 3), at("ab", 2), []string{"(lower pitch)", "c"}},
		{"backspace a space", "", false, at("ab ", 3), at("ab", 2), []string{"(lower pitch)", "space"}},
		{"delete a word", "", false, at("hi there", 8), at("hi ", 3), []string{"(lower pitch)", "there"}},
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
		{"password typing", "", false, pw("•", 1), pw("••", 2), []string{voSoundSecureCharacter}},
		{"password typing inside", "", false, pw("••", 1), pw("•••", 2), []string{voSoundSecureCharacter}},
		{"password typing over a selection", "", false, func() fieldCaret { c := pw("•••", 0); c.End = 3; return c }(), pw("•", 1), []string{voSoundSecureCharacter}},
		{"password paste", "", false, pw("", 0), pw("•••", 3), []string{voSoundSecureCharacter, voSoundSecureCharacter, voSoundSecureCharacter}},
		{"password backspace", "", false, pw("••", 2), pw("•", 1), nil},
		{"password delete", "", false, pw("••", 0), pw("•", 0), nil},
		{"password backspace a selection", "", false, func() fieldCaret { c := pw("••", 0); c.End = 2; return c }(), pw("", 0), nil},
		{"password arrow", "", false, pw("••", 2), pw("••", 1), nil},
	} {
		if got := voUnmarked(voiceOverEcho(voSpeech{lang: c.lang}, c.line, c.before, c.after)); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
	// VoiceOver Utility's Verbosity > Text settings (VO+V or the preset).
	for _, c := range []struct {
		name          string
		text          voTextSettings
		line          bool
		before, after fieldCaret
		want          []string
	}{
		{"words: a letter", voTextSettings{typing: preset.VoiceOverTypingWords}, false, at("h", 1), at("hi", 2), nil},
		{"words: space ends a word", voTextSettings{typing: preset.VoiceOverTypingWords}, false, at("hi", 2), at("hi ", 3), []string{"hi"}},
		{"words: punctuation ends a word", voTextSettings{typing: preset.VoiceOverTypingWords}, false, at("hi", 2), at("hi,", 3), []string{"hi"}},
		{"words: space with no word", voTextSettings{typing: preset.VoiceOverTypingWords}, false, at("hi ", 3), at("hi  ", 4), nil},
		{"characters: a letter", voTextSettings{typing: preset.VoiceOverTypingCharacters}, false, at("h", 1), at("hi", 2), []string{"i"}},
		{"characters: space after a word", voTextSettings{typing: preset.VoiceOverTypingCharacters}, false, at("hi", 2), at("hi ", 3), []string{"space"}},
		{"characters: comma after a word", voTextSettings{typing: preset.VoiceOverTypingCharacters}, false, at("hi", 2), at("hi,", 3), []string{"comma"}},
		{"nothing: a letter", voTextSettings{typing: preset.VoiceOverTypingNothing}, false, at("h", 1), at("hi", 2), nil},
		{"nothing: space ends a word", voTextSettings{typing: preset.VoiceOverTypingNothing}, false, at("hi", 2), at("hi ", 3), nil},
		{"nothing: password typing silent", voTextSettings{typing: preset.VoiceOverTypingNothing}, false, pw("•", 1), pw("••", 2), nil},
		{"words: password typing sounds", voTextSettings{typing: preset.VoiceOverTypingWords}, false, pw("•", 1), pw("••", 2), []string{voSoundSecureCharacter}},
		{"characters: password typing sounds", voTextSettings{typing: preset.VoiceOverTypingCharacters}, false, pw("•", 1), pw("••", 2), []string{voSoundSecureCharacter}},
		{"play tone: password backspace silent", voTextSettings{deleting: preset.VoiceOverDeletingPlayTone}, false, pw("••", 2), pw("•", 1), nil},
		{"nothing: backspace still said", voTextSettings{typing: preset.VoiceOverTypingNothing}, false, at("abc", 3), at("ab", 2), []string{"(lower pitch)", "c"}},
		{"speak cap: typed capital", voTextSettings{capitals: preset.VoiceOverCapitalsSpeakCap}, false, at("", 0), at("H", 1), []string{"cap H"}},
		{"speak cap: lower case", voTextSettings{capitals: preset.VoiceOverCapitalsSpeakCap}, false, at("H", 1), at("Hi", 2), []string{"i"}},
		{"speak cap: word", voTextSettings{capitals: preset.VoiceOverCapitalsSpeakCap}, false, at("Hi", 2), at("Hi ", 3), []string{"Hi"}},
		{"change pitch: typed capital", voTextSettings{capitals: preset.VoiceOverCapitalsChangePitch}, false, at("", 0), at("H", 1), []string{"(higher pitch)", "H"}},
		{"change pitch: lower case", voTextSettings{}, false, at("H", 1), at("Hi", 2), []string{"i"}},
		{"change pitch: word unmarked", voTextSettings{}, false, at("HI", 2), at("HI ", 3), []string{"HI"}},
		{"change pitch: capital passed", voTextSettings{}, false, at("aB", 1), at("aB", 2), []string{"(higher pitch)", "B"}},
		{"change pitch: capital deleted", voTextSettings{}, false, at("aB", 2), at("a", 1), []string{"(lower pitch)", "(higher pitch)", "B"}},
		{"do nothing: typed capital", voTextSettings{capitals: preset.VoiceOverCapitalsDoNothing}, false, at("", 0), at("H", 1), []string{"H"}},
		{"deleting change pitch: a word", voTextSettings{}, false, at("hi there", 8), at("hi ", 3), []string{"(lower pitch)", "there"}},
		{"deleting change pitch: speak cap", voTextSettings{capitals: preset.VoiceOverCapitalsSpeakCap}, false, at("aB", 2), at("a", 1), []string{"(lower pitch)", "cap B"}},
		{"deleting speak", voTextSettings{deleting: preset.VoiceOverDeletingSpeak}, false, at("abc", 3), at("ab", 2), []string{"deleting", "c"}},
		{"deleting speak: a word", voTextSettings{deleting: preset.VoiceOverDeletingSpeak}, false, at("hi there", 8), at("hi ", 3), []string{"deleting", "there"}},
		{"deleting speak: speak cap", voTextSettings{deleting: preset.VoiceOverDeletingSpeak, capitals: preset.VoiceOverCapitalsSpeakCap}, false, at("aB", 2), at("a", 1), []string{"deleting", "cap B"}},
		{"deleting speak: phonetic", voTextSettings{deleting: preset.VoiceOverDeletingSpeak, phonetic: true}, false, at("abc", 3), at("ab", 2), []string{"deleting", "c charlie"}},
		{"deleting speak: punctuation", voTextSettings{deleting: preset.VoiceOverDeletingSpeak}, false, at("a,", 2), at("a", 1), []string{"deleting", "comma"}},
		{"deleting speak: password silent", voTextSettings{deleting: preset.VoiceOverDeletingSpeak}, false, pw("••", 2), pw("•", 1), nil},
		{"deleting change pitch", voTextSettings{deleting: preset.VoiceOverDeletingChangePitch}, false, at("abc", 3), at("ab", 2), []string{"(lower pitch)", "c"}},
		{"deleting default", voTextSettings{}, false, at("abc", 3), at("ab", 2), []string{"(lower pitch)", "c"}},
		{"deleting do nothing", voTextSettings{deleting: preset.VoiceOverDeletingDoNothing}, false, at("abc", 3), at("ab", 2), nil},
		{"deleting play tone: a word", voTextSettings{deleting: preset.VoiceOverDeletingPlayTone}, false, at("hi there", 8), at("hi ", 3), []string{voDeleteTone}},
		{"capitals play tone: typed capital", voTextSettings{capitals: preset.VoiceOverCapitalsPlayTone}, false, at("", 0), at("H", 1), []string{voCapitalTone, "H"}},
		// Verbosity > Hints > "Append phonetic pronunciation to single
		// characters": each single character, then its phonetic word.
		{"phonetic: a letter typed", voTextSettings{phonetic: true}, false, at("", 0), at("a", 1), []string{"a alpha"}},
		{"phonetic: a digit typed", voTextSettings{phonetic: true}, false, at("a", 1), at("a1", 2), []string{"1 one"}},
		{"phonetic: word not spelled", voTextSettings{phonetic: true}, false, at("hi", 2), at("hi ", 3), []string{"hi"}},
		{"phonetic: punctuation as before", voTextSettings{phonetic: true}, false, at("hi", 2), at("hi.", 3), []string{"hi", "period"}},
		{"phonetic: space as before", voTextSettings{phonetic: true}, false, at("hi ", 3), at("hi  ", 4), []string{"space"}},
		{"phonetic: speak cap", voTextSettings{phonetic: true, capitals: preset.VoiceOverCapitalsSpeakCap}, false, at("", 0), at("N", 1), []string{"cap N november"}},
		{"phonetic: backspace", voTextSettings{phonetic: true}, false, at("abc", 3), at("ab", 2), []string{"(lower pitch)", "c charlie"}},
		{"phonetic: arrow left", voTextSettings{phonetic: true}, false, at("abt", 3), at("abt", 2), []string{"t tango"}},
		{"phonetic: password typing", voTextSettings{phonetic: true}, false, pw("•", 1), pw("••", 2), []string{voSoundSecureCharacter}},
		{"deleting do nothing: typing still said", voTextSettings{deleting: preset.VoiceOverDeletingDoNothing}, false, at("", 0), at("h", 1), []string{"h"}},
		{"punctuation all: word passed", voTextSettings{punctuation: preset.VoiceOverPunctuationAll}, false, at("hi, there", 0), at("hi, there", 3), []string{"hi,"}},
		{"punctuation all: line", voTextSettings{punctuation: preset.VoiceOverPunctuationAll}, true, at("one\nHi, you.", 1), at("one\nHi, you.", 5), []string{"Hi, you."}},
		{"punctuation none: line", voTextSettings{punctuation: preset.VoiceOverPunctuationNone}, true, at("one\nHi, don't.", 1), at("one\nHi, don't.", 5), []string{"Hi, don't."}},
		{"punctuation none: a comma typed", voTextSettings{punctuation: preset.VoiceOverPunctuationNone}, false, at("", 0), at(",", 1), []string{"comma"}},
		// A custom group leaves a single character's name too.
		{"group replace: a comma typed", voTextSettings{punctuation: "Email", punctGroups: voTestGroups}, false, at("", 0), at(",", 1), []string{"comma"}},
		{"group remove: a question mark typed", voTextSettings{punctuation: "Email", punctGroups: voTestGroups}, false, at("a", 1), at("a?", 2), []string{"a", "question mark"}},
		{"group ignore: a plus passed", voTextSettings{punctuation: "Quiet", punctGroups: voTestGroups}, false, at("a+b", 1), at("a+b", 2), []string{"plus"}},
		// The rest of the Text settings (votext.go).
		{"right of cursor: arrow right", voTextSettings{cursor: preset.VoiceOverMovingCursorRight}, false, at("abc", 0), at("abc", 1), []string{"b"}},
		{"right of cursor: arrow left", voTextSettings{cursor: preset.VoiceOverMovingCursorRight}, false, at("abc", 2), at("abc", 1), []string{"b"}},
		{"right of cursor: at the end", voTextSettings{cursor: preset.VoiceOverMovingCursorRight}, false, at("abc", 2), at("abc", 3), nil},
		{"right of cursor: word right", voTextSettings{cursor: preset.VoiceOverMovingCursorRight}, false, at("hi there you", 0), at("hi there you", 2), []string{"there"}},
		{"right of cursor: word left", voTextSettings{cursor: preset.VoiceOverMovingCursorRight}, false, at("hi there", 8), at("hi there", 3), []string{"there"}},
		{"right of cursor: home", voTextSettings{cursor: preset.VoiceOverMovingCursorRight}, false, at("hi there", 8), at("hi there", 0), []string{"hi"}},
		{"right of cursor: line unchanged", voTextSettings{cursor: preset.VoiceOverMovingCursorRight}, true, at("one\ntwo", 1), at("one\ntwo", 5), []string{"two"}},
		{"right of cursor: typing unchanged", voTextSettings{cursor: preset.VoiceOverMovingCursorRight}, false, at("h", 1), at("hi", 2), []string{"i"}},
		{"indentation: spaces and tabs", voTextSettings{indentation: preset.VoiceOverIndentationSpacesAndTabs}, true, at("one\n    two", 1), at("one\n    two", 5), []string{"4 spaces", "    two"}},
		{"indentation: a tab and a space", voTextSettings{indentation: preset.VoiceOverIndentationSpacesAndTabs}, true, at("one\n\t two", 1), at("one\n\t two", 5), []string{"1 tab 1 space", "\t two"}},
		{"indentation: level", voTextSettings{indentation: preset.VoiceOverIndentationLevel}, true, at("one\n    two", 1), at("one\n    two", 5), []string{"indent level 1", "    two"}},
		{"indentation: level of a tab and 8 spaces", voTextSettings{indentation: preset.VoiceOverIndentationLevel}, true, at("one\n\t        two", 1), at("one\n\t        two", 5), []string{"indent level 3", "\t        two"}},
		{"indentation: level tone", voTextSettings{indentation: preset.VoiceOverIndentationLevelTone}, true, at("one\n    two", 1), at("one\n    two", 5), []string{"(sound: indent level 1)", "    two"}},
		{"indentation: under a level", voTextSettings{indentation: preset.VoiceOverIndentationLevel}, true, at("one\n  two", 1), at("one\n  two", 5), []string{"  two"}},
		{"indentation: none", voTextSettings{indentation: preset.VoiceOverIndentationSpacesAndTabs}, true, at("one\ntwo", 1), at("one\ntwo", 5), []string{"two"}},
		{"indentation: default", voTextSettings{}, true, at("one\n    two", 1), at("one\n    two", 5), []string{"    two"}},
		{"indentation: blank line", voTextSettings{indentation: preset.VoiceOverIndentationSpacesAndTabs}, true, at("one\n   \ntwo", 1), at("one\n   \ntwo", 5), []string{"blank"}},
		{"repeated spaces: count passed", voTextSettings{repeatedSpaces: preset.VoiceOverRepeatedSpacesCount}, false, at("a    b", 1), at("a    b", 5), []string{"4 spaces"}},
		{"repeated spaces: tone passed", voTextSettings{repeatedSpaces: preset.VoiceOverRepeatedSpacesPlayTone}, false, at("a    b", 1), at("a    b", 5), []string{voSpacesTone}},
		{"repeated spaces: one space", voTextSettings{repeatedSpaces: preset.VoiceOverRepeatedSpacesCount}, false, at("a b", 1), at("a b", 2), []string{"space"}},
		{"repeated spaces: default", voTextSettings{}, false, at("a    b", 1), at("a    b", 5), []string{"space"}},
	} {
		if got := voUnmarked(voiceOverEcho(voSpeech{text: c.text}, c.line, c.before, c.after)); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
}

// The text inserted and deleted between a field's old and new text, as
// Chromium's computeTextEdit finds it: what lies between the common start
// and the common end.
func TestVoTextEdit(t *testing.T) {
	for _, c := range []struct {
		old, now          string
		at                int
		inserted, deleted string
	}{
		{"", "Hello", 0, "Hello", ""},
		{"abc", "", 0, "", "abc"},
		{"abc", "abc", 3, "", ""},
		{"hello world", "hello there world", 6, "there ", ""},
		{"5551234", "555-1234", 3, "-", ""},
		{"555-1234", "5551234", 3, "", "-"},
		{"Chi", "Chile", 3, "le", ""},
		{"abc", "xyz", 0, "xyz", "abc"},
		{"aXb", "aYb", 1, "Y", "X"},
		{"aa", "aaa", 2, "a", ""},       // the common end can't overlap the common start
		{"héllo", "héllo!", 5, "!", ""}, // in runes, not bytes
		{"a b", "a\u00a0b", 3, "", ""},  // whitespace is whitespace
		{"a  b", "a b", 2, "", " "},
	} {
		at, ins, del := voTextEdit(c.old, c.now)
		if at != c.at || string(ins) != c.inserted || string(del) != c.deleted {
			t.Errorf("%q → %q: at %d, inserted %q, deleted %q; want %d, %q, %q", c.old, c.now, at, string(ins), string(del), c.at, c.inserted, c.deleted)
		}
	}
}

// VoiceOver's echo of a field's text changed with no key: the text
// inserted (one character as typed), the text deleted as "When deleting
// text" says, a sound for each character put in a password field.
func TestVoiceOverScriptEcho(t *testing.T) {
	text := func(s string) fieldCaret { return fieldCaret{Text: s, OK: true} }
	pw := func(s string) fieldCaret { return fieldCaret{Text: s, OK: true, Protected: true} }
	for _, c := range []struct {
		name          string
		set           voTextSettings
		before, after fieldCaret
		want          []string
	}{
		{"value set on an empty field", voTextSettings{}, text(""), text("Hello"), []string{"Hello"}},
		{"cleared", voTextSettings{}, text("abc"), text(""), []string{"(lower pitch)", "abc"}},
		{"cleared, deleting speak", voTextSettings{deleting: preset.VoiceOverDeletingSpeak}, text("abc"), text(""), []string{"deleting", "abc"}},
		{"cleared, deleting play tone", voTextSettings{deleting: preset.VoiceOverDeletingPlayTone}, text("abc"), text(""), []string{voDeleteTone}},
		{"cleared, deleting do nothing", voTextSettings{deleting: preset.VoiceOverDeletingDoNothing}, text("abc"), text(""), nil},
		{"inline autocompletion", voTextSettings{}, text("Chi"), text("Chile"), []string{"le"}},
		{"one character, as typed: the word it ends too", voTextSettings{}, text("555123"), text("555-123"), []string{"555", "hyphen"}},
		{"one letter, as typed", voTextSettings{}, text("ab"), text("abc"), []string{"c"}},
		{"replaced: the text put in", voTextSettings{}, text("abc"), text("xyz"), []string{"xyz"}},
		{"unchanged", voTextSettings{}, text("abc"), text("abc"), nil},
		{"whitespace swapped", voTextSettings{}, text("a b"), text("a\u00a0b"), nil},
		{"emoji is not one character typed", voTextSettings{}, text("Hi"), text("Hi😀"), []string{"😀"}},
		{"password filled", voTextSettings{}, pw(""), pw("•••"), []string{voSoundSecureCharacter, voSoundSecureCharacter, voSoundSecureCharacter}},
		{"password cleared", voTextSettings{deleting: preset.VoiceOverDeletingSpeak}, pw("•••"), pw(""), nil},
		{"password, typing nothing", voTextSettings{typing: preset.VoiceOverTypingNothing}, pw(""), pw("••"), nil},
	} {
		if got := voUnmarked(voiceOverScriptEcho(voSpeech{text: c.set}, c.before, c.after)); !reflect.DeepEqual(got, c.want) {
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
		{"Meta+a", true, false}, {"Command+a", true, false}, {"Control+a", runtime.GOOS != "darwin", false}, {"Shift+Control+a", false, false},
		{"Tab", false, false}, {"Escape", false, false}, {"Control+c", false, false}, {"Insert+t", false, false},
		// The Mac's editing keys (maceditkeys.go), on every host: Command+
		// ArrowUp / ArrowDown are by line only onto another line
		// (voiceOverCaret.docMove).
		{"Option+ArrowLeft", true, false}, {"Opt+ArrowRight", true, false}, {"Option+Shift+ArrowLeft", true, false}, {"Option+Backspace", true, false},
		{"Meta+ArrowLeft", true, false}, {"Command+ArrowRight", true, false}, {"Meta+ArrowUp", true, false}, {"Meta+ArrowDown", true, false},
		{"Shift+Meta+ArrowLeft", true, false}, {"Shift+Meta+ArrowDown", true, false}, {"Meta+Backspace", true, false},
		{"Option+ArrowUp", true, true}, {"Option+Delete", true, false}, {"Meta+c", false, false}, {"Meta+Alt+ArrowRight", false, false}, {"Meta+Control+ArrowLeft", false, false}, {"Meta+Delete", false, false},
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
		"Shift+ArrowLeft": true, "Shift+Control+ArrowRight": true, "Shift+End": true, "Shift+ArrowDown": true,
		"Control+a": false, "a": false, "Space": false, "Enter": false, "Backspace": false, "Delete": false, "Insert+ArrowDown": false,
		// The Mac's editing moves (maceditkeys.go).
		"Option+ArrowLeft": true, "Option+Shift+ArrowRight": true, "Meta+ArrowLeft": true, "Command+ArrowRight": true,
		"Meta+ArrowUp": true, "Shift+Meta+ArrowDown": true,
		"Option+ArrowUp": true, "Option+Delete": false,
		"Option+Backspace": false, "Meta+Backspace": false, "Meta+a": false, "Meta+Alt+ArrowLeft": false, "Meta+c": false,
	} {
		if got := voiceOverKeyMoves(parseKey(key)); got != want {
			t.Errorf("voiceOverKeyMoves(%q) = %v, want %v", key, got, want)
		}
	}
}

// A one-letter word isn't a character read as such: no phonetic word.
func TestVoiceOverWordTextNoPhonetic(t *testing.T) {
	v := voSpeech{text: voTextSettings{phonetic: true}}
	if got := voiceOverWordText(v, []rune("a")); !reflect.DeepEqual(got, []string{"a"}) {
		t.Errorf("word a: %q, want [a]", got)
	}
	if got := voiceOverText(v, []rune("a")); !reflect.DeepEqual(got, []string{"a alpha"}) {
		t.Errorf("character a: %q, want [a alpha]", got)
	}
}

// A move, selection or delete by word reads text by word: no phonetic word,
// even over a one-letter word.
func TestVoiceOverKeyByWord(t *testing.T) {
	word, other := "Control", "Alt"
	if runtime.GOOS == "darwin" {
		word, other = other, word
	}
	for _, c := range []struct {
		key  string
		want bool
	}{
		{word + "+ArrowLeft", true}, {"Shift+" + word + "+ArrowLeft", true},
		{word + "+ArrowRight", true}, {word + "+Backspace", true}, {word + "+Delete", true},
		{other + "+ArrowLeft", false}, {"ArrowLeft", false}, {"Backspace", false}, {"a", false},
		{word + "+Home", false},
		// The Mac's Option on every host (maceditkeys.go); Command's moves
		// are by line or document.
		{"Option+ArrowLeft", true}, {"Opt+ArrowRight", true}, {"Option+Shift+ArrowLeft", true}, {"Option+Backspace", true},
		{"Option+Delete", true},
		{"Meta+ArrowLeft", false}, {"Meta+Backspace", false}, {"Command+ArrowRight", false},
	} {
		if got := voiceOverKeyByWord(parseKey(c.key)); got != c.want {
			t.Errorf("%s: %v, want %v", c.key, got, c.want)
		}
	}
	v := voSpeech{text: voTextSettings{phonetic: true}}
	before, after := fieldCaret{Text: "x a", Start: 3, End: 3}, fieldCaret{Text: "x a", Start: 2, End: 2}
	if got := voiceOverEcho(v, false, before, after); !reflect.DeepEqual(got, []string{"a alpha"}) {
		t.Errorf("by character: %q", got)
	}
	v.text.phonetic = false // what voiceOverEnd does for a key by word
	if got := voiceOverEcho(v, false, before, after); !reflect.DeepEqual(got, []string{"a"}) {
		t.Errorf("by word: %q", got)
	}
}

// The caret passing a misspelled word in an <input> or <textarea> (Chrome's
// own spell checker's markers, spellcheck.go): "misspelled" (or its tone)
// before it when "When encountering a misspelled word" says so, nothing at
// Do Nothing; the line arrived on is marked as well.
func TestVoiceOverEchoMisspelled(t *testing.T) {
	text := "the teh\n  teh cat"
	runs := spellRuns([]rune(text), -1)
	speak := voSpeech{text: voTextSettings{misspelled: preset.VoiceOverMisspelledSpeak}}
	tone := voSpeech{text: voTextSettings{misspelled: preset.VoiceOverMisspelledPlayTone}}
	for _, c := range []struct {
		name          string
		v             voSpeech
		line          bool
		before, after int
		want          []string
	}{
		{"word passed", speak, false, 4, 7, []string{"misspelled teh"}},
		{"letter passed", speak, false, 4, 5, []string{"misspelled", "t"}},
		{"word spelled right", speak, false, 0, 3, []string{"the"}},
		{"tone", tone, false, 4, 7, []string{voMisspelledTone, "teh"}},
		{"do nothing", voSpeech{}, false, 4, 7, []string{"teh"}},
		{"line", speak, true, 0, 10, []string{"misspelled teh cat"}},
		{"line, do nothing", voSpeech{}, true, 0, 10, []string{"  teh cat"}},
	} {
		before := fieldCaret{Text: text, Start: c.before, End: c.before}
		after := fieldCaret{Text: text, Start: c.after, End: c.after}
		if got := voiceOverEchoMarked(c.v, c.line, before, after, runs); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
	// voCollapseMarked moves the runs onto the text with its white space
	// collapsed, as VO+P / VO+S read a field's paragraph.
	s, moved := voCollapseMarked([]rune("  the \n teh  cat "), spellRuns([]rune("  the \n teh  cat "), -1))
	if want := []markRun{{start: 4, end: 7, marks: textMarks{spelling: true}}}; s != "the teh cat" || !reflect.DeepEqual(moved, want) {
		t.Errorf("voCollapseMarked: %q %v", s, moved)
	}
}

// A Chrome spelling marker under a page grammar highlight (textMarks.chrome)
// is a spelling run for VoiceOver; a spelling+grammar overlap with no Chrome
// marker is not.
func TestVoSpellingRunsChrome(t *testing.T) {
	runs := []markRun{
		{start: 0, end: 3, marks: textMarks{chrome: true}},
		{start: 4, end: 7, marks: textMarks{spelling: true, grammar: true}},
		{start: 8, end: 11, marks: textMarks{spelling: true}},
		{start: 12, end: 15, marks: textMarks{grammar: true}},
	}
	want := []markRun{
		{start: 0, end: 3, marks: textMarks{spelling: true}},
		{start: 8, end: 11, marks: textMarks{spelling: true}},
	}
	if got := voSpellingRuns(runs); !reflect.DeepEqual(got, want) {
		t.Errorf("voSpellingRuns: %v, want %v", got, want)
	}
}

// The Text Checker's issues (votextcheck.go, vo14098): the misspelled words
// by Chrome's spelling marker (the runs VO-T and VO-Command-E use), runs of
// two or more spaces, a space before punctuation and trailing spaces, and
// sentences starting with a lowercase letter; Find Next / Previous Text
// Issue and the rotor's Misspelled list step through them from VoiceOver's
// position.
func TestVoTextIssues(t *testing.T) {
	text := []rune("teh cat.  the dog")
	ft := voFieldText{text: text, lines: fieldLines(text, nil), ok: true, misspelled: spellRuns(text, -1)}
	said := func(issues []voTextIssue) []string {
		var out []string
		for _, is := range issues {
			out = append(out, is.said)
		}
		return out
	}
	got := voTextIssuesOf(ft)
	for i, want := range [][]string{{"teh"}, {"double space"}, {"capitalization: teh", "capitalization: the"}} {
		if !reflect.DeepEqual(said(got[i]), want) {
			t.Errorf("%s: %q, want %q", voWords[voTextCheckerKinds[i]], said(got[i]), want)
		}
	}
	if is := got[1][0]; is.at != 8 || is.end != 10 {
		t.Errorf("double space at [%d, %d), want [8, 10)", is.at, is.end)
	}
	if is := got[2][1]; is.at != 10 || is.end != 13 {
		t.Errorf("capitalization: the at [%d, %d), want [10, 13)", is.at, is.end)
	}
	if names := []string{voWords[voTextCheckerKinds[0]], voWords[voTextCheckerKinds[1]], voWords[voTextCheckerKinds[2]]}; !reflect.DeepEqual(names, []string{"Misspelled", "Whitespace", "Capitalization"}) {
		t.Errorf("the Text Checker's menus: %q", names)
	}

	// White space: trailing (at a line's end), a space before , . ; : ! ?,
	// none for a line of spaces or indentation; capitals after ! and ?, not
	// after a comma or within a sentence.
	for in, want := range map[string][]string{
		"Hi there  \nYes":   {"trailing space"},
		"Hi , there ; ok?":  {"space before ,", "space before ;"},
		"  Indented\n   \n": nil,
		"A b.  C":           {"double space"},
	} {
		if got := said(voTextWhitespace([]rune(in))); !reflect.DeepEqual(got, want) {
			t.Errorf("whitespace of %q: %q, want %q", in, got, want)
		}
	}
	for in, want := range map[string][]string{
		"Hi! yes? no. Ok": {"capitalization: yes", "capitalization: no"},
		"Hi, there. e.g":  {"capitalization: e"},
		"  lower start":   {"capitalization: lower"},
		"Fine.\nnext":     {"capitalization: next"},
		"A.b":             nil,
	} {
		if got := said(voTextCapitalization([]rune(in))); !reflect.DeepEqual(got, want) {
			t.Errorf("capitalization of %q: %q, want %q", in, got, want)
		}
	}

	// Every kind in the text's order, a span once (teh is misspelled and
	// starts a sentence: said as misspelled).
	all := voAllTextIssues(ft)
	if !reflect.DeepEqual(said(all), []string{"teh", "double space", "capitalization: the"}) {
		t.Errorf("all issues: %q", said(all))
	}
	var p voTextPos
	if is, ok := voNextTextIssue(all, p, false); ok {
		t.Errorf("before any read, the previous issue is %q", is.said)
	}
	var steps []string
	for {
		is, ok := voNextTextIssue(all, p, true)
		if !ok {
			break
		}
		steps = append(steps, is.said)
		p.read, p.at, p.end = true, is.at, is.end
	}
	if !reflect.DeepEqual(steps, []string{"teh", "double space", "capitalization: the"}) {
		t.Errorf("Find Next Text Issue: %q", steps)
	}
	if is, ok := voNextTextIssue(all, p, false); !ok || is.said != "double space" {
		t.Errorf("Find Previous Text Issue from the last: %q, %v", is.said, ok)
	}
	// From a word between issues ("cat"), the next is after it.
	if is, ok := voNextTextIssue(all, voTextPos{read: true, at: 4, end: 7}, true); !ok || is.said != "double space" {
		t.Errorf("next from cat: %q, %v", is.said, ok)
	}
	if is, ok := voNextTextIssue(all, voTextPos{read: true, at: 4, end: 7}, false); !ok || is.said != "teh" {
		t.Errorf("previous from cat: %q, %v", is.said, ok)
	}
	// A password field's or an unread field's text has no issues to list.
	if got := voTextIssueItems(nil); got != nil {
		t.Errorf("no issues as items: %+v", got)
	}
	if it := voTextIssueItems(all[:1]); len(it) != 1 || !it[0].textIssue || it[0].span != [2]int{0, 3} || it[0].node != -1 || it[0].text != "teh" {
		t.Errorf("an issue as an item: %+v", it)
	}
}

// The Text Checker's menus (votextcheck.go): Left / Right switch them,
// saying "<Name> menu" and the issue, without turning the rotor; Up / Down
// move through the issues; typing filters; Escape closes without moving.
func TestVoTextCheckerMenu(t *testing.T) {
	text := []rune("teh cat.  the dog")
	ft := voFieldText{text: text, lines: fieldLines(text, nil), ok: true, misspelled: spellRuns(text, -1)}
	var lists []voList
	for i, issues := range voTextIssuesOf(ft) {
		lists = append(lists, voList{name: voWords[voTextCheckerKinds[i]], items: voTextIssueItems(issues)})
	}
	a := &announcer{vo: &voState{rotor: "Words"}}
	m := &voMenu{checker: true, lists: lists}
	a.vo.menu = m
	voFilter(m)
	if got := voMenuSpeech(a, m); !reflect.DeepEqual(got, []string{"Misspelled menu", "teh"}) {
		t.Errorf("opening: %q", got)
	}
	if voMenuName(m) != "VoiceOver's Text Checker" || voRotorMenus(m) {
		t.Errorf("named %q, rotor menus %v", voMenuName(m), voRotorMenus(m))
	}
	steps := []struct {
		key  string
		said []string
	}{
		{"ArrowRight", []string{"Whitespace menu", "double space"}},
		{"ArrowRight", []string{"Capitalization menu", "capitalization: teh"}},
		{"ArrowDown", []string{"capitalization: the"}},
		{"ArrowUp", []string{"capitalization: teh"}},
		{"ArrowLeft", []string{"Whitespace menu", "double space"}},
		{"ArrowLeft", []string{"Misspelled menu", "teh"}},
		{"ArrowLeft", []string{"Capitalization menu", "capitalization: teh"}},
		{"t", nil},
		{"h", []string{"capitalization: the"}},
	}
	for _, s := range steps {
		from := len(a.said)
		if _, err := voMenuKey(a, parseKey(s.key)); err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, x := range a.said[from:] {
			got = append(got, x.Text)
		}
		if !reflect.DeepEqual(got, s.said) {
			t.Errorf("%s: said %q, want %q", s.key, got, s.said)
		}
	}
	if a.vo.rotor != "Words" {
		t.Errorf("the Text Checker turned the rotor to %q", a.vo.rotor)
	}
	if msg, _ := voMenuKey(a, parseKey("Escape")); a.vo.menu != nil || msg != "VoiceOver's Text Checker closed without moving." {
		t.Errorf("Escape: %q, open %v", msg, a.vo.menu != nil)
	}
	// An empty menu: "No items in", "<Name> menu".
	e := &voMenu{checker: true, lists: []voList{{name: "Misspelled"}}}
	voFilter(e)
	if got := voMenuSpeech(a, e); !reflect.DeepEqual(got, []string{"No items in", "Misspelled menu"}) {
		t.Errorf("empty: %q", got)
	}
}
