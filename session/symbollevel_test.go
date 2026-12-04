package session

import (
	"reflect"
	"strings"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// NVDA's symbol processing, at each level, with white space collapsed as the
// feed shows it.
func TestProcessSymbols(t *testing.T) {
	spoken := func(text string, level symbolLevel) string {
		return strings.Join(strings.Fields(processSymbols(text, level)), " ")
	}
	for _, c := range []struct {
		text                  string
		none, some, most, all string
	}{
		// Sentence and phrase endings are kept, and named at all (or most).
		{"Saved.", "Saved.", "Saved.", "Saved.", "Saved dot."},
		{"Error: name is required", "Error: name is required", "Error: name is required", "Error colon: name is required", "Error colon: name is required"},
		{"Wait! Really?", "Wait! Really?", "Wait! Really?", "Wait! Really?", "Wait bang! Really question?"},
		// A full stop that doesn't end a sentence is a "dot" from some.
		{"example.com", "example com", "example dot com", "example dot com", "example dot com"},
		{"Q&A #1", "Q A 1", "Q and A number 1", "Q and A number 1", "Q and A number 1"},
		// Brackets and dashes are kept below their level, named from most.
		{"Close (Esc)", "Close (Esc)", "Close (Esc)", "Close left paren(Esc right paren)", "Close left paren(Esc right paren)"},
		{`Say "hi"`, "Say hi", "Say hi", "Say quote hi quote", "Say quote hi quote"},
		// Kept below their level ("norep"), replaced from it.
		{"don't", "don't", "don't", "don't", "don tick t"},
		{"$5 off", "$5 off", "$5 off", "$5 off", "dollar 5 off"},
		// A negative number's minus, and some maths, at every level.
		{"3.5 or -2", "3.5 or minus 2", "3.5 or minus 2", "3.5 or minus 2", "3.5 or minus 2"},
		{"x ≠ y", "x not equal to y", "x not equal to y", "x not equal to y", "x not equal to y"},
		{"Hello....", "Hello....", "Hello....", "Hello....", "Hello multiple dots...."},
		{"****", "", "4 star", "4 star", "4 star"},
		{"1, 2 and 3", "1, 2 and 3", "1, 2 and 3", "1, 2 and 3", "1 comma, 2 and 3"},
		{"no symbols here", "no symbols here", "no symbols here", "no symbols here", "no symbols here"},
	} {
		for _, l := range []struct {
			level symbolLevel
			want  string
		}{{symbolNone, c.none}, {symbolSome, c.some}, {symbolMost, c.most}, {symbolAll, c.all}} {
			if got := spoken(c.text, l.level); got != l.want {
				t.Errorf("%q at %d: %q, want %q", c.text, l.level, got, l.want)
			}
		}
	}
	// Spaces ending the text are dropped before anything else.
	if got := processSymbols("a  ", symbolAll); got != "a" {
		t.Errorf("trailing spaces: %q", got)
	}
}

// Every symbol given a level has a name to be spoken by.
func TestSymbolGroupsNamed(t *testing.T) {
	for _, g := range symbolGroups {
		for _, r := range g.chars {
			if s, ok := singleSymbol(r); !ok || s.replacement == "" {
				t.Errorf("%U (%q, level %d) has no name", r, r, g.level)
			}
		}
	}
}

// An item NVDA's processing changes becomes NVDA's alone, VoiceOver's kept as
// it was; one left blank isn't spoken; sounds and beeps are left alone.
func TestSpeakSymbols(t *testing.T) {
	got := speakSymbols(nil, []preset.Announcement{
		{Text: "Q&A", VoiceOver: true, NVDA: true},
		{Text: "Saved.", VoiceOver: true, NVDA: true},
		{Text: `""`, NVDA: true},
		{Text: "(sound: focus mode)", NVDA: true},
		{Text: "a#", NVDA: true, NVDACutOff: true},
		{Text: "𝐁𝐨𝐥𝐝 ﬁne", VoiceOver: true, NVDA: true},
	}, symbolSome, true)
	want := []preset.Announcement{
		{Text: "Q&A", VoiceOver: true},
		{Text: "Q and A", NVDA: true},
		{Text: "Saved.", VoiceOver: true, NVDA: true},
		{Text: "(sound: focus mode)", NVDA: true},
		{Text: "a number", NVDA: true, NVDACutOff: true},
		{Text: "𝐁𝐨𝐥𝐝 ﬁne", VoiceOver: true}, // Unicode normalization: NVDA's alone
		{Text: "Bold fine", NVDA: true},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got\n%+v\nwant\n%+v", got, want)
	}
	// Normalization off: as it is.
	if got := speakSymbols(nil, []preset.Announcement{{Text: "𝐁𝐨𝐥𝐝", NVDA: true}}, symbolSome, false); got[0].Text != "𝐁𝐨𝐥𝐝" {
		t.Errorf("normalization off: %q", got[0].Text)
	}
	// Moving onto a normalised character: what it normalises to, then
	// "normalized"; a plain one as it is.
	set := preset.NVDADefaults()
	if got, ok := normalizedChar(nil, &set, 'ﬁ'); !ok || !reflect.DeepEqual(got, []string{"f i", "normalized"}) {
		t.Errorf("normalizedChar(ﬁ) = %q, %v", got, ok)
	}
	if _, ok := normalizedChar(nil, &set, 'a'); ok {
		t.Errorf("normalizedChar(a) changed it")
	}
}

// NVDA+P cycles the level: some (the default), most, all, none, some.
func TestSymbolLevelKey(t *testing.T) {
	b := &Browser{}
	b.announcer = &announcer{nvda: nvdaOf(b)}
	for _, want := range []string{"Symbol level most", "Symbol level all", "Symbol level none", "Symbol level some"} {
		b.announcer.said = nil
		if handled, _, _ := nvdaKey(b, "NVDA+p"); !handled {
			t.Fatal("NVDA+P not handled")
		}
		if got := preset.NVDASaid(b.announcer.said); !reflect.DeepEqual(got, []string{want}) {
			t.Errorf("NVDA said %q, want %q", got, want)
		}
	}
}
