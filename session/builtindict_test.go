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
		{"NVDA+f2", "NVDA+f 2"},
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
	got := speakSymbols(nil, nil, []preset.Announcement{
		{Text: "GitHub", VoiceOver: true, NVDA: true},
		{Text: "Step2", VoiceOver: true},
		{Text: "NVDA+F2", NVDA: true},
		{Text: "(sound: focus mode)", NVDA: true},
	}, symbolSome, true, true, 4)
	want := []preset.Announcement{
		{Text: "GitHub", VoiceOver: true},
		{Text: "Git Hub", NVDA: true},
		{Text: "Step2", VoiceOver: true},
		{Text: "NVDA plus F 2", NVDA: true},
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

	// The user's dictionaries come before it, on NVDA's items alone, a
	// spelled character too: the temporary one, the ring voice's, the
	// default one (while each is used). VoiceOver's own item is as it was.
	st := nvdaOf(&Browser{})
	st.settings.TemporaryDictionary = []preset.NVDASpeechDictEntry{{Pattern: "Hub", Replacement: "hub", CaseSensitive: true}}
	st.settings.VoiceDictionaries = map[string][]preset.NVDASpeechDictEntry{
		ringVoices[0]: {{Pattern: "lol", Replacement: "laughing out loud", Type: preset.NVDADictWord}},
		ringVoices[1]: {{Pattern: "lol", Replacement: "L O L", Type: preset.NVDADictWord}},
	}
	st.settings.DefaultDictionary = []preset.NVDASpeechDictEntry{{Pattern: "a", Replacement: "alpha", Type: preset.NVDADictWord}}
	items := []preset.Announcement{
		{Text: "GitHub", VoiceOver: true, NVDA: true},
		{Text: "LOL lollipop", NVDA: true},
		{Text: "lol", VoiceOver: true},
		{Text: "a", NVDA: true},
	}
	got = speakSymbols(nil, nvdaUserDicts(st), items, symbolSome, true, true, 4)
	want = []preset.Announcement{
		{Text: "GitHub", VoiceOver: true},
		{Text: "Github", NVDA: true}, // "Hub" replaced first: no camel case left
		{Text: "laughing out loud lollipop", NVDA: true},
		{Text: "lol", VoiceOver: true},
		{Text: "alpha", NVDA: true},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("user dictionaries: got\n%+v\nwant\n%+v", got, want)
	}
	// Another voice, its own dictionary; the default and the voice's off,
	// the temporary one alone.
	ringOf(st).voice = 1
	if got := speakSymbols(nil, nvdaUserDicts(st), items[1:2], symbolSome, true, true, 4); got[0].Text != "L O L lollipop" {
		t.Errorf("Mark's dictionary: %q", got[0].Text)
	}
	st.settings.UseDefaultDictionary, st.settings.UseVoiceDictionary = false, false
	got = speakSymbols(nil, nvdaUserDicts(st), items, symbolSome, true, true, 4)
	if want := []string{"GitHub", "Github", "LOL lollipop", "lol", "a"}; !reflect.DeepEqual(texts(got), want) {
		t.Errorf("dictionaries off: %q, want %q", texts(got), want)
	}
	// Without entries, nothing to apply.
	if nvdaUserDicts(nvdaOf(&Browser{})) != nil || nvdaUserDicts(nil) != nil {
		t.Error("nvdaUserDicts without entries isn't nil")
	}
}

func texts(items []preset.Announcement) []string {
	var out []string
	for _, it := range items {
		out = append(out, it.Text)
	}
	return out
}
