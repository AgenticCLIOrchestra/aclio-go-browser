package session

import (
	"reflect"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// NVDA's builtin.dic: lower then upper, an all-caps word before a
// capitalised one, a letter (or "_") before a digit; [A-Z] and [a-z] ASCII,
// \d and \w Unicode as Python's re has them.
func TestBuiltinDict(t *testing.T) {
	for _, c := range []struct{ text, want string }{
		{"GitHub", "Git Hub"},
		{"camelCase", "camel Case"},
		{"iPhone", "i Phone"},
		{"HTMLElement", "HTML Element"},
		{"HTMLParser", "HTML Parser"},
		{"Step2", "Step 2"},
		{"item2", "item 2"},
		{"v2.1", "v 2.1"},
		{"insert+f2", "insert+f 2"},
		{"foo_1", "foo_ 1"},
		{"x²3", "x² 3"},  // ² is a number, not Nd: [^\W\d]
		{"é2", "é 2"},    // a Unicode letter before a digit
		{"àB", "àB"},     // [a-z] is ASCII
		{"aÉ", "aÉ"},     // [A-Z] is ASCII
		{"a٣", "a ٣"},    // Arabic-Indic digit three is Nd
		{"2nd", "2nd"},   // digit before a letter: no rule
		{"HTML", "HTML"}, // all caps
		{"USA Today", "USA Today"},
		{"ABc", "A Bc"},
		{"a.B 3 x-2", "a.B 3 x-2"},
		{"", ""},
		{"a", "a"},
		{"cap", "cap"},
	} {
		if got := builtinDict(c.text); got != c.want {
			t.Errorf("builtinDict(%q) = %q, want %q", c.text, got, c.want)
		}
	}
}

// speakSymbols applies it to NVDA's items first: one it changes is NVDA's
// alone, VoiceOver's kept; VoiceOver's own items, sounds and spelled items
// stay as they are.
func TestSpeakSymbolsBuiltinDict(t *testing.T) {
	got := speakSymbols(nil, []preset.Announcement{
		{Text: "GitHub", VoiceOver: true, NVDA: true},
		{Text: "Step2", VoiceOver: true},
		{Text: "insert+F2", NVDA: true},
		{Text: "(sound: focus mode)", NVDA: true},
	}, symbolSome, true, true)
	want := []preset.Announcement{
		{Text: "GitHub", VoiceOver: true},
		{Text: "Git Hub", NVDA: true},
		{Text: "Step2", VoiceOver: true},
		{Text: "insert plus F 2", NVDA: true},
		{Text: "(sound: focus mode)", NVDA: true},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got\n%+v\nwant\n%+v", got, want)
	}
	// Spelled, each character its own item (with "cap" and descriptions
	// too): no rule matches within one, so none changes.
	set := preset.NVDADefaults()
	set.SayCapForCapitals = true
	for _, descriptions := range []bool{false, true} {
		for _, s := range spellItems(nil, &set, "GitHub2 HTMLx foo_1", descriptions) {
			if got := builtinDict(s); got != s {
				t.Errorf("spelled item %q is %q", s, got)
			}
		}
	}
}
