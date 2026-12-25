package session

import (
	"reflect"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
	"github.com/mxschmitt/playwright-go"
)

func TestEditKindOf(t *testing.T) {
	for k, want := range map[string]editKind{
		"a": editChar, "Shift+A": editChar, " ": editChar, "!": editChar,
		"ArrowLeft": editMoveChar, "End": editMoveChar, "Home": editMoveChar,
		"Control+ArrowRight": editMoveWord, "ArrowDown": editMoveLine, "PageUp": editMoveLine,
		"Control+Home": editMoveLine, "Control+ArrowUp": editMoveParagraph,
		"Backspace": editBackspace, "Shift+Backspace": editBackspace, "Control+Backspace": editBackspaceWord,
		"Delete": editDelete, "Control+Delete": editDeleteWord,
		"Shift+ArrowLeft": editSelect, "Shift+Control+End": editSelect, "Control+a": editSelect,
		// Keys that change the selection with no script of NVDA's for them: the
		// change is heard through its auto select detection (autoselect.go).
		"Shift+Delete": editDelete, "NumpadDecimal": editDelete, "Control+x": editNone, "Escape": editNone,
		"Tab": editNone, "Enter": editNewLine, "Shift+Enter": editNone, "NVDA+a": editNone, "Alt+ArrowDown": editMoveSentence, "Alt+Shift+ArrowDown": editNone, "Control+c": editNone,
	} {
		if got := editKindOf(parseKey(k)); got != want {
			t.Errorf("editKindOf(%q) = %v, want %v", k, got, want)
		}
	}
}

// NVDA's speakTypedCharacters: words build up from letters, marks and
// digits, Backspace takes one off, anything else ends the word (spoken when
// typed words are on); the character itself as typed characters say.
func TestTypedCharacter(t *testing.T) {
	type run struct {
		chars, words preset.NVDATypingEcho
		editable     bool
		typed        string
		want         []string
	}
	for _, c := range []run{
		{preset.NVDAEchoEditControls, preset.NVDAEchoOff, true, "hi you", []string{"h", "i", "space", "y", "o", "u"}},
		{preset.NVDAEchoEditControls, preset.NVDAEchoEditControls, true, "hi you\r", []string{"h", "i", "hi", "space", "y", "o", "u", "you"}},
		{preset.NVDAEchoOff, preset.NVDAEchoAlways, false, "ab\bc,", []string{"ac"}},
		{preset.NVDAEchoEditControls, preset.NVDAEchoEditControls, false, "ab ", []string{}},
		{preset.NVDAEchoAlways, preset.NVDAEchoOff, false, "a\x01", []string{"a"}}, // a control character isn't spoken
	} {
		b := &Browser{}
		a := &announcer{nvda: nvdaOf(b)}
		a.nvda.settings.SpeakTypedCharacters, a.nvda.settings.SpeakTypedWords = c.chars, c.words
		if c.editable {
			a.last = &preset.FocusedElement{Role: ptrStr("textbox")}
		}
		for _, r := range c.typed {
			typedCharacter(a, r)
		}
		if got := preset.NVDASaid(a.said); !reflect.DeepEqual(got, c.want) && !(len(got) == 0 && len(c.want) == 0) {
			t.Errorf("%+v: said %q, want %q", c, got, c.want)
		}
	}
	// A character typed over a selection: its echo, then what NVDA's auto
	// select detection says once the caret event comes, generally as the text
	// changed: "selection removed", or an inline autocomplete's completion
	// "… selected", then, typed on, "… selected instead".
	for _, c := range []struct {
		name     string
		typed    rune
		text     string
		old, new selection
		want     []string
	}{
		{"typed over a selection", 'x', "x", selection{0, 5}, selection{1, 1}, []string{"x", "selection removed"}},
		{"an inline completion", 'C', "Canada", selection{0, 0}, selection{1, 6}, []string{"(higher pitch)", "C", "anada selected"}},
		{"typed on into it", 'a', "Canada", selection{1, 6}, selection{2, 6}, []string{"a", "nada selected instead"}},
		{"one character left", 'd', "Canada", selection{3, 6}, selection{5, 6}, []string{"d", "a selected instead"}},
	} {
		b := &Browser{}
		a := &announcer{nvda: nvdaOf(b), last: &preset.FocusedElement{Role: ptrStr("textbox")}}
		typedCharacter(a, c.typed)
		speakSelectionChange(a, []rune(c.text), c.old, c.new, true)
		if got := preset.NVDASaid(a.said); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: said %q, want %q", c.name, got, c.want)
		}
	}
	// The caret is at a selection's active end (Backspace reads before it).
	if got := caretEnd(fieldCaret{Start: 0, End: 5}); got != 5 {
		t.Errorf("caret of a forward selection = %d, want 5", got)
	}
	if got := caretEnd(fieldCaret{Start: 0, End: 5, Backward: true}); got != 0 {
		t.Errorf("caret of a backward selection = %d, want 0", got)
	}
	for k, want := range map[string]rune{"a": 'a', "Shift+a": 'A', "Space": ' ', "Enter": '\r', "Tab": '\t', "Backspace": '\b', "Control+c": 3} {
		if got, ok := typedRune(parseKey(k)); !ok || got != want {
			t.Errorf("typedRune(%q) = %q, %v, want %q", k, got, ok, want)
		}
	}
	for _, k := range []string{"NVDA+a", "Alt+a", "ArrowLeft", "F5"} {
		if _, ok := typedRune(parseKey(k)); ok {
			t.Errorf("typedRune(%q) typed something", k)
		}
	}
	// NVDA hears the characters that reach the page in every mode but sleep
	// and input help (event_typedCharacter, which browse mode doesn't
	// handle); the field's own speech is focus mode's alone.
	for _, c := range []struct {
		mode, before  action.NVDAMode
		hears, typing bool
	}{
		{action.NVDAModeFocus, "", true, true},
		{action.NVDAModeBrowse, "", true, false},
		{action.NVDAModeReview, action.NVDAModeBrowse, true, false},
		{action.NVDAModeReview, action.NVDAModeFocus, true, true},
		{action.NVDAModeSleep, "", false, false},
		{action.NVDAModeInputHelp, "", false, false},
	} {
		b := &Browser{}
		a := &announcer{nvda: nvdaOf(b), cdp: pageCDP{}}
		a.nvda.mode, a.nvda.before = c.mode, c.before
		if got := nvdaHears(a); got != c.hears {
			t.Errorf("%s (from %q): nvdaHears = %v, want %v", c.mode, c.before, got, c.hears)
		}
		if got := nvdaTyping(a); got != c.typing {
			t.Errorf("%s (from %q): nvdaTyping = %v, want %v", c.mode, c.before, got, c.typing)
		}
	}
	if nvdaHears(&announcer{nvda: nvdaOf(&Browser{})}) {
		t.Error("NVDA hears keys with no page")
	}
	// Outside focus mode the echo is the focus's decision alone (the mode
	// gate is nvdaHears, above): the document (read-only, so not editable)
	// echoes only with "Always"; a still-focused field echoes by default.
	for _, c := range []struct {
		chars    preset.NVDATypingEcho
		editable bool
		want     []string
	}{
		{preset.NVDAEchoEditControls, false, nil},
		{preset.NVDAEchoAlways, false, []string{"a", "b"}},
		{preset.NVDAEchoEditControls, true, []string{"a", "b"}},
	} {
		b := &Browser{}
		a := &announcer{nvda: nvdaOf(b), cdp: pageCDP{}, last: focusedDocument()}
		a.nvda.settings.SpeakTypedCharacters = c.chars
		if c.editable {
			a.last = &preset.FocusedElement{Role: ptrStr("textbox")}
		}
		for _, r := range "ab" {
			typedCharacter(a, r)
		}
		if got := preset.NVDASaid(a.said); !reflect.DeepEqual(got, c.want) && !(len(got) == 0 && len(c.want) == 0) {
			t.Errorf("browse mode, %+v: said %q, want %q", c, got, c.want)
		}
	}
}

func ptrStr(s string) *string { return &s }

// What NVDA reads at the caret by character, word and line.
func TestCaretUnits(t *testing.T) {
	text := []rune("one two\n\nthree, four")
	for _, c := range []struct {
		caret      int
		char, word string
		line       string
	}{
		{0, "o", "one", "one two"},
		{3, "space", "one", "one two"},        // a word's trailing space is part of it
		{7, "blank", "blank", "one two"},      // on the line break
		{8, "blank", "blank", "blank"},        // the empty line
		{14, "comma", "comma", "three, four"}, // Chromium's word: a punctuation run is its own word
		{16, "f", "four", "three, four"},
		{len(text), "blank", "blank", "three, four"},
	} {
		if got := charAtCaret(nil, nil, text, c.caret); got != c.char {
			t.Errorf("char at %d = %q, want %q", c.caret, got, c.char)
		}
		if got := wordAtCaret(nil, nil, text, c.caret); got != c.word {
			t.Errorf("word at %d = %q, want %q", c.caret, got, c.word)
		}
		if got := lineAtCaret(nil, text, nil, c.caret); got != c.line {
			t.Errorf("line at %d = %q, want %q", c.caret, got, c.line)
		}
	}
	// Chromium's IA2 words: "e", "-" and "mail"; a word of one character
	// spelled, as getTextInfoSpeech has it.
	for caret, want := range map[int]string{0: "e", 1: "dash", 2: "mail", 8: "a", 12: "comma", 13: "b"} {
		if got := wordAtCaret(nil, nil, []rune("e-mail (a)\n, b"), caret); got != want {
			t.Errorf("word at %d = %q, want %q", caret, got, want)
		}
	}
	// Whitespace by its own symbol (processSpeechSymbol), as spelling has
	// it: a tab "tab", not "space"; one without a symbol as itself.
	tabbed := []rune("a\tb c\u00a0d\u2003e")
	for caret, want := range map[int]string{1: "tab", 3: "space", 5: "space", 7: "\u2003"} {
		if got := charAtCaret(nil, nil, tabbed, caret); got != want {
			t.Errorf("char at %d of %q = %q, want %q", caret, string(tabbed), got, want)
		}
	}
	if got := wordAtCaret(nil, nil, []rune("\tb"), 0); got != "tab" {
		t.Errorf("word of a lone tab = %q, want tab", got)
	}
	for r, want := range map[rune]string{'a': "a", ' ': "space", ',': "comma", '*': "star", '#': "number", '⠃': "braille 1 2", '\u00a0': "space", '\u2003': "\u2003", '\t': "tab"} {
		if got := typedEcho(nil, nil, r, false); !reflect.DeepEqual(got, []string{want}) {
			t.Errorf("typedEcho(%q) = %q, want %q", r, got, want)
		}
	}
	if got := typedEcho(nil, nil, 'x', true); !reflect.DeepEqual(got, []string{"star"}) {
		t.Errorf("typed in a password field = %q, want star", got)
	}
	// Capitals as NVDA's speech settings have them: a higher pitch by
	// default (capPitchChange), "cap" around the
	// letter, a beep before it.
	set := preset.NVDADefaults()
	if got := typedEcho(nil, &set, 'A', false); !reflect.DeepEqual(got, []string{"(higher pitch)", "A"}) {
		t.Errorf("A, by default = %q", got)
	}
	set.SayCapForCapitals, set.BeepForCapitals = true, true
	if got := typedEcho(nil, &set, 'A', false); !reflect.DeepEqual(got, []string{"(higher pitch)", "(sound: capital beep)", "cap", "A"}) {
		t.Errorf("A, cap and beep = %q", got)
	}
	if got := typedEcho(nil, &set, 'a', false); !reflect.DeepEqual(got, []string{"a"}) {
		t.Errorf("a, cap and beep = %q", got)
	}
	if got := spellItems(nil, &set, "Hi", true); !reflect.DeepEqual(got, []string{"(higher pitch)", "(sound: capital beep)", "cap", "Hotel", "India"}) {
		t.Errorf("Hi spelled with descriptions = %q", got)
	}
}

// With Caps Lock on, a letter key types the other case and a lowercase
// letter typed beeps (beepForLowercaseWithCapslock); a space or punctuation
// ends a word NVDA checks for a spelling error, a letter or apostrophe
// doesn't.
func TestCapsLockTyping(t *testing.T) {
	b := &Browser{}
	a := &announcer{nvda: nvdaOf(b)}
	b.announcer = a
	if got := capsLockPress(b, "a"); got != "a" {
		t.Errorf("Caps Lock off: a is %q", got)
	}
	a.nvda.keys.capsLock = true
	for key, want := range map[string]string{"a": "A", "Shift+a": "a", "B": "b", "1": "1", "Control+a": "Control+a", "ArrowLeft": "ArrowLeft"} {
		if got := capsLockPress(b, key); got != want {
			t.Errorf("Caps Lock on: capsLockPress(%q) = %q, want %q", key, got, want)
		}
	}
	a.last = &preset.FocusedElement{Role: ptrStr("textbox")}
	for _, r := range "aB" {
		typedCharacter(a, r)
	}
	if got, want := preset.NVDASaid(a.said), []string{"a", lowercaseCapsBeep, "(higher pitch)", "B"}; !reflect.DeepEqual(got, want) {
		t.Errorf("typed aB with Caps Lock: %q, want %q", got, want)
	}
	a.said = nil
	a.nvda.settings.BeepForLowercaseWithCapsLock = false
	typedCharacter(a, 'a')
	if got, want := preset.NVDASaid(a.said), []string{"a"}; !reflect.DeepEqual(got, want) {
		t.Errorf("typed a, beep off: %q, want %q", got, want)
	}
	// Whatever the echo setting: the read-only document, by
	// default silent, still beeps for Shift+a (event_typedCharacter's beep).
	a.said = nil
	a.nvda.settings.BeepForLowercaseWithCapsLock = true
	a.last = focusedDocument()
	typedCharacter(a, 'a')
	if got, want := preset.NVDASaid(a.said), []string{lowercaseCapsBeep}; !reflect.DeepEqual(got, want) {
		t.Errorf("Shift+a on the document with Caps Lock: %q, want %q", got, want)
	}
	for r, want := range map[rune]bool{' ': true, ',': true, '.': true, '1': true, '\r': true, 'a': false, '\'': false, 0x7f: false, 'é': false} {
		if got := endsWord(r); got != want {
			t.Errorf("endsWord(%q) = %v, want %v", r, got, want)
		}
	}

	// VoiceOver says Caps Lock's new state ("Announce when the Caps Lock
	// key is pressed", on by default), not Num Lock's or Scroll Lock's;
	// NVDA's report is reportToggleKey's alone.
	a.said = nil
	voToggleKey(a, "CapsLock", true)
	voToggleKey(a, "CapsLock", false)
	voToggleKey(a, "NumLock", true)
	voToggleKey(a, "ScrollLock", true)
	if got, want := preset.VoiceOverSaid(a.said), []string{"caps lock on", "caps lock off"}; !reflect.DeepEqual(got, want) {
		t.Errorf("VoiceOver, toggle keys: %q, want %q", got, want)
	}
	if got := preset.NVDASaid(a.said); len(got) != 0 {
		t.Errorf("NVDA heard VoiceOver's Caps Lock: %q", got)
	}
	a.said = nil
	a.voAnnounce.capsLockOff = true
	voToggleKey(a, "CapsLock", true)
	if len(a.said) != 0 {
		t.Errorf("Caps Lock announcement off: %q", preset.VoiceOverSaid(a.said))
	}
	// A lone modifier: nothing by default ("Announce when a modifier key is
	// pressed" off), its name with it on; a key with a modifier isn't one.
	for _, k := range []string{"Shift", "Control", "Alt", "Meta"} {
		voModifierKey(a, parseKey(k))
	}
	if len(a.said) != 0 {
		t.Errorf("modifier announcement off: %q", preset.VoiceOverSaid(a.said))
	}
	a.voAnnounce.modifierKeys = true
	for _, k := range []string{"Shift", "Control", "Alt", "Meta", "Shift+a", "a", "CapsLock", "Control+Shift", "Shift+Alt", "Meta+Shift"} {
		voModifierKey(a, parseKey(k))
	}
	if got, want := preset.VoiceOverSaid(a.said), []string{"shift", "control", "option", "command"}; !reflect.DeepEqual(got, want) {
		t.Errorf("modifier announcement on: %q, want %q", got, want)
	}
	// NVDA in browse mode or asleep: VoiceOver, a separate program, says
	// them all the same.
	for _, m := range []action.NVDAMode{action.NVDAModeBrowse, action.NVDAModeSleep} {
		a.said = nil
		a.voAnnounce.capsLockOff = false
		a.nvda.mode = m
		voToggleKey(a, "CapsLock", true)
		voModifierKey(a, parseKey("Shift"))
		if got, want := preset.VoiceOverSaid(a.said), []string{"caps lock on", "shift"}; !reflect.DeepEqual(got, want) {
			t.Errorf("NVDA in %q: VoiceOver said %q, want %q", m, got, want)
		}
		if got := preset.NVDASaid(a.said); len(got) != 0 {
			t.Errorf("NVDA in %q: NVDA said %q", m, got)
		}
	}
}

// pageCDP stands for a page's CDP session where a test needs one there.
type pageCDP struct{ playwright.CDPSession }

// focusedDocument is a focused page document as Chromium gives it to NVDA:
// read-only (ShouldHaveReadonlyStateByDefault), so not editable.
func focusedDocument() *preset.FocusedElement {
	fe := &preset.FocusedElement{Role: ptrStr("document")}
	fe.ReadOnly = true
	return fe
}
