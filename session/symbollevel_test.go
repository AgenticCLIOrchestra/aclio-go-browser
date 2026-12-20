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
		return strings.Join(strings.Fields(processSymbols(text, level, true, 4)), " ")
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
		// symbols.dic's ☭ (level none), which cldr.dic doesn't name.
		{"☭ Party", "hammer and sickle Party", "hammer and sickle Party", "hammer and sickle Party", "hammer and sickle Party"},
		{"Hello....", "Hello....", "Hello....", "Hello....", "Hello multiple dots...."},
		{"****", "", "4 star", "4 star", "4 star"},
		// A run shorter than 4 (symbolRepeatAnnounceThreshold): each symbol
		// on its own, out of its context. The lone dots are no sentence
		// ending, nor the "..." symbol (level all, kept).
		{"Loading...", "Loading", "Loading dot dot dot", "Loading dot dot dot", "Loading dot dot dot"},
		{"***", "", "star star star", "star star star", "star star star"},
		{"Wow!!", "Wow", "Wow", "Wow", "Wow bang bang"},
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
	if got := processSymbols("a  ", symbolAll, true, 4); got != "a" {
		t.Errorf("trailing spaces: %q", got)
	}
	// symbolRepeatAnnounceThreshold: 0 never counts, 2 counts pairs.
	for _, c := range []struct {
		text      string
		level     symbolLevel
		threshold int
		want      string
	}{
		{"****", symbolSome, 0, "star star star star"},
		{"!!", symbolAll, 2, "2 bang"},
		{"!!", symbolSome, 2, ""},
		{"Loading...", symbolSome, 3, "Loading 3 dot"},
		{"Hello....", symbolAll, 0, "Hello multiple dots...."},
		{"🎉🎉", symbolSome, 2, "2 party popper"},
	} {
		if got := strings.Join(strings.Fields(processSymbols(c.text, c.level, true, c.threshold)), " "); got != c.want {
			t.Errorf("%q at %d, threshold %d: %q, want %q", c.text, c.level, c.threshold, got, c.want)
		}
	}
}

// Every symbol given a level has a name to be spoken by.
func TestSymbolGroupsNamed(t *testing.T) {
	for _, g := range symbolGroups {
		for _, r := range g.chars {
			if s, ok := singleSymbol(r, true); !ok || s.replacement == "" {
				t.Errorf("%U (%q, level %d) has no name", r, r, g.level)
			}
		}
	}
}

// An item NVDA's processing changes becomes NVDA's alone, VoiceOver's kept as
// it was; one left blank isn't spoken; sounds and beeps are left alone.
func TestSpeakSymbols(t *testing.T) {
	got := speakSymbols(nil, nil, []preset.Announcement{
		{Text: "Q&A", VoiceOver: true, NVDA: true},
		{Text: "Saved.", VoiceOver: true, NVDA: true},
		{Text: `""`, NVDA: true},
		{Text: "(sound: focus mode)", NVDA: true},
		{Text: "a#", NVDA: true, NVDACutOff: true},
		{Text: "𝐁𝐨𝐥𝐝 ﬁne", VoiceOver: true, NVDA: true},
		{Text: "Loading...", VoiceOver: true, NVDA: true},
	}, symbolSome, true, true, 4)
	want := []preset.Announcement{
		{Text: "Q&A", VoiceOver: true},
		{Text: "Q and A", NVDA: true},
		{Text: "Saved.", VoiceOver: true, NVDA: true},
		{Text: "(sound: focus mode)", NVDA: true},
		{Text: "a number", NVDA: true, NVDACutOff: true},
		{Text: "𝐁𝐨𝐥𝐝 ﬁne", VoiceOver: true}, // Unicode normalization: NVDA's alone
		{Text: "Bold fine", NVDA: true},
		{Text: "Loading...", VoiceOver: true}, // a run shorter than the threshold: NVDA's alone
		{Text: "Loading dot dot dot", NVDA: true},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got\n%+v\nwant\n%+v", got, want)
	}
	// Normalization off: as it is.
	if got := speakSymbols(nil, nil, []preset.Announcement{{Text: "𝐁𝐨𝐥𝐝", NVDA: true}}, symbolSome, false, true, 4); got[0].Text != "𝐁𝐨𝐥𝐝" {
		t.Errorf("normalization off: %q", got[0].Text)
	}
	// The user's speech dictionaries come before the symbols: a
	// replacement's symbols are named, at the level.
	dicts := func(s string) string {
		return preset.NVDAProcessSpeechDicts(preset.NVDASettings{TemporaryDictionary: []preset.NVDASpeechDictEntry{{Pattern: "and", Replacement: "&", Type: preset.NVDADictWord}}}, ringVoices[0], s)
	}
	if got := speakSymbols(nil, dicts, []preset.Announcement{{Text: "Q and A", NVDA: true}}, symbolSome, true, true, 4); got[0].Text != "Q and A" {
		t.Errorf("dictionary then symbols at some: %q", got[0].Text)
	}
	if got := speakSymbols(nil, dicts, []preset.Announcement{{Text: "Q and A", NVDA: true}}, symbolNone, true, true, 4); got[0].Text != "Q A" {
		t.Errorf("dictionary then symbols at none: %q", got[0].Text)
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

// VoiceOver's punctuation level: at Some keyboard and math symbols are
// named, sentence punctuation left; at All that is named too; at None the
// symbols are dropped. Emoji are named at every level.
func TestVoiceOverSymbols(t *testing.T) {
	some, all, none := preset.VoiceOverPunctuationSome, preset.VoiceOverPunctuationAll, preset.VoiceOverPunctuationNone
	for _, c := range []struct {
		lang       preset.Language
		level      preset.VoiceOverPunctuation
		text, want string
	}{
		{"", some, "Mail me at a+b@x.com", "Mail me at a plus b at x.com"},
		{"", "", "Mail me at a+b@x.com", "Mail me at a plus b at x.com"}, // "" is Some
		{"", some, "Q&A #1: 50% off", "Q ampersand A number sign 1: 50 percent off"},
		{"", some, "2*3=6, 7-2 = 5, 1 - 1", "2 asterisk 3 equals 6, 7-2 equals 5, 1 minus 1"},
		{"", some, "Call 555-1234, due 2026-12-06, pages 10-20", "Call 555-1234, due 2026-12-06, pages 10-20"},
		{"", some, "-5 or 3 - 2 or x-1", "minus 5 or 3 minus 2 or x-1"},
		{"", some, `a/b\c <x> ^_|~` + "`", "a slash b backslash c less than x greater than caret underscore vertical bar tilde grave accent"},
		{"", some, "$5 at 20°C", "dollar sign 5 at 20 degree C"},
		{"", some, `"Don't stop," she said (twice); well-known! Why? 3.5`, `"Don't stop," she said (twice); well-known! Why? 3.5`},
		{"", some, "Press #️⃣ or 1️⃣ ✔ Saved → next", "Press keycap # or keycap 1 check Saved right arrow next"},
		{"", some, "Call 555-1234 by 2026-12-06", "Call 555-1234 by 2026-12-06"},
		{"", all, "[draft] {x} “Hi” it’s – ok — yes… €5", "left bracket draft right bracket left brace x right brace left quote Hi right quote it apostrophe s en dash ok em dash yes ellipsis euro sign 5"},
		{"", all, "-5 °C", "minus 5 degree C"},
		{"", some, "Press ⌘C or ⌥Tab", "Press command C or option Tab"},
		{"", none, "Press ⌘C", "Press command C"},
		{"", some, "Party 🎉 time", "Party party popper time"},
		{"", some, "🎉🎉", "party popper party popper"},
		// symbols.dic's ☭, which cldr.dic leaves out (not an emoji): NVDA's name.
		{"", some, "☭ Party", "hammer and sickle Party"},
		{"", some, "line one\nline+two", "line one\nline plus two"},
		{"", all, "She turned and stopped, then started walking again.", "She turned and stopped comma then started walking again period"},
		{"", all, `Don't (go) "now"? Yes! a:b; well-known 3.5`, `Don apostrophe t left paren go right paren quote now quote question mark Yes exclamation point a colon b semicolon well hyphen known 3.5`},
		{preset.LanguageEnGB, all, "Stop. Now!", "Stop full stop Now exclamation mark"},
		{"", all, "a+b@x.com", "a plus b at x period com"},
		{"", none, "Mail me at a+b@x.com", "Mail me at a b x.com"},
		{"", none, "Q & A, 50%. 7-2 🎉", "Q A, 50. 7-2 party popper"},
		{"", some, "Plain text.", "Plain text."},
		{"", some, "Up 100%. (50%)", "Up 100 percent. (50 percent)"},
		{"", none, "+ 5 and 1 + 1", "5 and 1 1"},
	} {
		if got := voiceOverSymbols(c.lang, c.text, c.level, nil); got != c.want {
			t.Errorf("%s %q: got %q, want %q", c.level, c.text, got, c.want)
		}
	}
	// Custom punctuation groups: the base level for every symbol but the
	// entries', each Ignored (as written), Replaced (the text, set off by
	// spaces) or Removed (dropped, as at None).
	for _, c := range []struct {
		level      preset.VoiceOverPunctuation
		text, want string
	}{
		{"Code", "Why? a*b! ok.", "Why? a star b ok dot"},                                       // All: ? ignored, * replaced, ! removed, . replaced
		{"Code", "Pi is 3.5, x = -5 or 3 - 2", "Pi is 3.5 comma x equals minus 5 or 3 minus 2"}, // numbers stay numbers
		{"Code", "Party 🎉 time 🇬🇧", "Party time flag United Kingdom"},                           // a single emoji removed, a sequence named
		{"Code", "I ❤️ you", "I ❤️ you"},                                                        // Ignore matches an emoji written with its variation selector
		{"Email", "Hi, a+b@x.com?", "Hi pause a+b at sign x.com"},                               // Some: , replaced, + ignored, @ replaced, ? removed
		{"Email", "Q&A: 50% off!", "Q ampersand A: 50 percent off!"},                            // the rest as at Some
		{"Quiet", "Q & A + 50%", "Q A + 50 per cent"},                                           // None: + ignored, % replaced
		{"Quiet", "a+b, c=d.", "a+b, c d."},                                                     // the rest as at None
		{"Missing", "a+b", "a plus b"},                                                          // naming no group: Some
		{"", "a+b", "a plus b"},
		{preset.VoiceOverPunctuationAll, "a+b?", "a plus b question mark"}, // the built-in levels unchanged
	} {
		if got := voiceOverSymbols("", c.text, c.level, voTestGroups); got != c.want {
			t.Errorf("group %s %q: got %q, want %q", c.level, c.text, got, c.want)
		}
	}
	// The rest of VoiceOver's Text settings (votext.go): numbers as digits,
	// repeated punctuation and spaces, before the punctuation level.
	count, times := preset.VoiceOverRepeatedPunctuationCount, preset.VoiceOverRepeatedPunctuationTimes
	digits := preset.VoiceOverNumbersDigits
	for _, c := range []struct {
		lang preset.Language
		set  voTextSettings
		text string
		want []string
	}{
		{"", voTextSettings{}, "Wow!!! Room 123   now", []string{"Wow!!! Room 123   now"}},
		{"", voTextSettings{numbers: digits}, "Room 123, 4 beds, 3.14", []string{"Room 1 2 3, 4 beds, 3.1 4"}},
		{"", voTextSettings{numbers: digits}, "555-1234", []string{"5 5 5-1 2 3 4"}},
		{"", voTextSettings{repeatedPunct: count}, "Wow!!! Wait...", []string{"Wow 3 exclamation points Wait 3 periods"}},
		{preset.LanguageEnGB, voTextSettings{repeatedPunct: count}, "Wow!!", []string{"Wow 2 exclamation marks"}},
		{"", voTextSettings{repeatedPunct: count}, "a ** b ++ c ### d", []string{"a 2 asterisks b 2 plus c 3 number signs d"}},
		{"", voTextSettings{repeatedPunct: count}, "One! Two.", []string{"One! Two."}},
		{"", voTextSettings{repeatedPunct: times}, "Wow!!!!! a*****b", []string{"Wow!!! a asterisk asterisk asterisk b"}},
		{"", voTextSettings{repeatedPunct: times, punctuation: all}, "No!!!!", []string{"No exclamation point exclamation point exclamation point"}},
		{"", voTextSettings{repeatedSpaces: preset.VoiceOverRepeatedSpacesCount}, "Name:    Ann", []string{"Name: 4 spaces Ann"}},
		{"", voTextSettings{repeatedSpaces: preset.VoiceOverRepeatedSpacesCount}, "    indented", []string{"    indented"}},
		{"", voTextSettings{repeatedSpaces: preset.VoiceOverRepeatedSpacesPlayTone}, "Name:    Ann", []string{"Name:", voSpacesTone, "Ann"}},
		{"", voTextSettings{punctuation: all}, "misspelled " + voMisspelledTone + " teh cat.", []string{"misspelled", voMisspelledTone, "teh cat period"}},
	} {
		if got := voiceOverSpeech(c.lang, c.text, c.set, false); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%+v %q: got %q, want %q", c.set, c.text, got, c.want)
		}
	}
}

// speakVoiceOverSymbols changes VoiceOver's items alone: one both readers
// share is split, VoiceOver's processed text first, NVDA's item as it was;
// sounds and voSoundNotFound stay as they are, and one left blank is dropped.
func TestSpeakVoiceOverSymbols(t *testing.T) {
	got := speakVoiceOverSymbols("", []preset.Announcement{
		{Text: "a+b", VoiceOver: true, NVDA: true, Lang: "de", NVDACutOff: true, VoiceOverCutOff: true},
		{Text: "Saved.", VoiceOver: true, NVDA: true},
		{Text: "x@y", VoiceOver: true, VoiceOverCutOff: true},
		{Text: "a#", NVDA: true},
		{Text: "(sound: boundary)", VoiceOver: true},
		{Text: voSoundNotFound, VoiceOver: true},
	}, voTextSettings{punctuation: preset.VoiceOverPunctuationSome})
	want := []preset.Announcement{
		{Text: "a plus b", VoiceOver: true, VoiceOverCutOff: true},
		{Text: "a+b", NVDA: true, Lang: "de", NVDACutOff: true},
		{Text: "Saved.", VoiceOver: true, NVDA: true},
		{Text: "x at y", VoiceOver: true, VoiceOverCutOff: true},
		{Text: "a#", NVDA: true},
		{Text: "(sound: boundary)", VoiceOver: true},
		{Text: voSoundNotFound, VoiceOver: true},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got\n%+v\nwant\n%+v", got, want)
	}
	// At None a lone symbol leaves nothing: VoiceOver says nothing for it,
	// NVDA's item stays.
	got = speakVoiceOverSymbols("", []preset.Announcement{{Text: "+", VoiceOver: true, NVDA: true}}, voTextSettings{punctuation: preset.VoiceOverPunctuationNone})
	if want := []preset.Announcement{{Text: "+", NVDA: true}}; !reflect.DeepEqual(got, want) {
		t.Errorf("none: got %+v, want %+v", got, want)
	}
	// After NVDA's processing, as appendUtterances runs them: NVDA's feed is
	// what speakSymbols alone gives it.
	items := []preset.Announcement{{Text: "Q&A a+b", VoiceOver: true, NVDA: true}, {Text: "Saved 50%", VoiceOver: true, NVDA: true}}
	nvdaOnly := speakSymbols(nil, nil, items, symbolSome, false, true, 4)
	both := speakVoiceOverSymbols("", nvdaOnly, voTextSettings{punctuation: preset.VoiceOverPunctuationSome})
	if got, want := preset.NVDASaid(both), preset.NVDASaid(nvdaOnly); !reflect.DeepEqual(got, want) {
		t.Errorf("NVDA's feed changed: %q, want %q", got, want)
	}
	if got, want := preset.VoiceOverSaid(both), []string{"Q ampersand A a plus b", "Saved 50 percent"}; !reflect.DeepEqual(got, want) {
		t.Errorf("VoiceOver's feed %q, want %q", got, want)
	}
	// A custom group: Replace and Ignore change VoiceOver's copy alone, a
	// symbol Removed alone leaves VoiceOver nothing; NVDA's items stay.
	email := voTextSettings{punctuation: "Email", punctGroups: voTestGroups}
	got = speakVoiceOverSymbols("", []preset.Announcement{
		{Text: "a@b, c+d", VoiceOver: true, NVDA: true},
		{Text: "?", VoiceOver: true, NVDA: true},
		{Text: "x+y", VoiceOver: true},
	}, email)
	if want := []preset.Announcement{
		{Text: "a at sign b pause c+d", VoiceOver: true},
		{Text: "a@b, c+d", NVDA: true},
		{Text: "?", NVDA: true},
		{Text: "x+y", VoiceOver: true},
	}; !reflect.DeepEqual(got, want) {
		t.Errorf("group: got %+v, want %+v", got, want)
	}
	nvdaOnly = speakSymbols(nil, nil, items, symbolSome, false, true, 4)
	if got, want := preset.NVDASaid(speakVoiceOverSymbols("", nvdaOnly, email)), preset.NVDASaid(nvdaOnly); !reflect.DeepEqual(got, want) {
		t.Errorf("group: NVDA's feed changed: %q, want %q", got, want)
	}
	// A sound standing in VoiceOver's text (a misspelled word's tone, the
	// repeated spaces' tone) is an item of its own; NVDA's item is as it was.
	got = speakVoiceOverSymbols("", []preset.Announcement{
		{Text: voMisspelledTone + " teh cat", VoiceOver: true, VoiceOverCutOff: true},
		{Text: "Room 12  x", VoiceOver: true, NVDA: true},
	}, voTextSettings{numbers: preset.VoiceOverNumbersDigits, repeatedSpaces: preset.VoiceOverRepeatedSpacesPlayTone})
	want = []preset.Announcement{
		{Text: voMisspelledTone, VoiceOver: true},
		{Text: "teh cat", VoiceOver: true, VoiceOverCutOff: true},
		{Text: "Room 1 2", VoiceOver: true},
		{Text: voSpacesTone, VoiceOver: true},
		{Text: "x", VoiceOver: true},
		{Text: "Room 12  x", NVDA: true},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("tones: got\n%+v\nwant\n%+v", got, want)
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

// NVDA's English cldr.dic names emoji and other characters at every level,
// under symbols.dic; a sequence of characters (a skin tone, a flag, a ZWJ
// sequence) by its own name, the longest first; a run of four or more of
// one by the repeated-symbol rule.
func TestCLDRSymbols(t *testing.T) {
	spoken := func(text string, level symbolLevel) string {
		return strings.Join(strings.Fields(processSymbols(text, level, true, 4)), " ")
	}
	for _, c := range []struct {
		text, none, some string
	}{
		{"✅ Saved", "check mark button Saved", "check mark button Saved"},
		{"🔍", "magnifying glass tilted left", "magnifying glass tilted left"},
		{"Like ❤", "Like red heart", "Like red heart"},
		{"🎉🎉🎉🎉", "4 party popper", "4 party popper"},
		{"👍🏽 Agree", "thumbs up medium skin tone Agree", "thumbs up medium skin tone Agree"},
		{"🇩🇪 Deutsch", "flag Germany Deutsch", "flag Germany Deutsch"},
		{"👩‍💻 Dev", "woman technologist Dev", "woman technologist Dev"},
		// symbols.dic's own names and levels win over cldr.dic's ("check
		// mark", "copyright" at none).
		{"✓ Done", "Done", "check Done"},
		{"© 2026", "2026", "copyright 2026"},
		{"Q&A", "Q A", "Q and A"},
	} {
		if got := spoken(c.text, symbolNone); got != c.none {
			t.Errorf("%q at none: %q, want %q", c.text, got, c.none)
		}
		if got := spoken(c.text, symbolSome); got != c.some {
			t.Errorf("%q at some: %q, want %q", c.text, got, c.some)
		}
	}
	// cldr.dic's lines starting with "#" are comments, as NVDA reads them:
	// its "#⃣" keycap isn't a symbol.
	if _, ok := cldrSymbols["#⃣"]; ok {
		t.Error("cldr.dic's #⃣ line read")
	}
	// The variation selector cldr.dic's names leave out stays in the text.
	if got := processSymbols("❤️", symbolSome, true, 4); got != " red heart ️" {
		t.Errorf("❤️: %q", got)
	}
	// Spelled by name, symbols.dic's first.
	for ch, want := range map[string]string{"🎉": "party popper", "ℹ": "information", "✓": "check", "a": "a"} {
		if got := spellName(nil, nil, ch); got != want {
			t.Errorf("spellName(%q) = %q, want %q", ch, got, want)
		}
	}
	// A character cldr.dic names isn't spelled normalized ("ℹ" is NFKC's
	// "i"): NVDA takes the symbol's name first.
	set := preset.NVDADefaults()
	if got, ok := normalizedChar(nil, &set, 'ℹ'); ok {
		t.Errorf("normalizedChar(ℹ) = %q", got)
	}
	// In speech: the symbols, then Unicode normalization; VoiceOver's text
	// is the page's.
	got := speakSymbols(nil, nil, []preset.Announcement{
		{Text: "✅ Saved", VoiceOver: true, NVDA: true},
		{Text: "ℹ Tip", NVDA: true},
		{Text: "🅰 𝐁", NVDA: true},
	}, symbolSome, true, true, 4)
	want := []preset.Announcement{
		{Text: "✅ Saved", VoiceOver: true},
		{Text: "check mark button Saved", NVDA: true},
		{Text: "information Tip", NVDA: true},
		{Text: "A button (blood type) B", NVDA: true},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got\n%+v\nwant\n%+v", got, want)
	}

	// With the cldr dictionary off, symbols.dic's alone: an emoji (one
	// character or a sequence) stays as it is, symbols.dic's are named.
	for _, c := range []struct{ text, want string }{
		{"✅ Saved", "✅ Saved"},
		{"👍🏽 Q&A", "👍🏽 Q and A"},
		{"🎉🎉🎉🎉", "🎉🎉🎉🎉"},
		{"✓ Done", "check Done"},
	} {
		if got := strings.Join(strings.Fields(processSymbols(c.text, symbolSome, false, 4)), " "); got != c.want {
			t.Errorf("%q without cldr: %q, want %q", c.text, got, c.want)
		}
	}
	off := preset.NVDADefaults()
	off.CLDRSymbols = false
	for ch, want := range map[string]string{"🎉": "🎉", "ℹ": "ℹ", "✓": "check"} {
		if got := spellName(nil, &off, ch); got != want {
			t.Errorf("spellName(%q) without cldr = %q, want %q", ch, got, want)
		}
	}
	// "ℹ", unnamed, is spelled normalized ("i").
	if got, ok := normalizedChar(nil, &off, 'ℹ'); !ok || got[0] != "i" {
		t.Errorf("normalizedChar(ℹ) without cldr = %q, %v", got, ok)
	}
	if got := speakSymbols(nil, nil, []preset.Announcement{{Text: "✅ Saved", VoiceOver: true, NVDA: true}}, symbolSome, true, false, 4); !reflect.DeepEqual(got,
		[]preset.Announcement{{Text: "✅ Saved", VoiceOver: true, NVDA: true}}) {
		t.Errorf("without cldr: %+v", got)
	}
}

// VoiceOver's own wording (a hint) is left as written at every level.
func TestSpeakVoiceOverSymbolsOwnWording(t *testing.T) {
	hint := "To click this button, press Control-Option-Space."
	for _, s := range []voTextSettings{
		{punctuation: preset.VoiceOverPunctuationAll},
		{punctuation: "Code", punctGroups: voTestGroups},  // removes "-", replaces "."
		{punctuation: "Email", punctGroups: voTestGroups}, // replaces ","
	} {
		got := speakVoiceOverSymbols("", []preset.Announcement{{Text: hint, VoiceOver: true, Own: true}}, s)
		if len(got) != 1 || got[0].Text != hint {
			t.Errorf("%s: own wording changed: %+v", s.punctuation, got)
		}
	}
}

// voTestGroups are custom punctuation groups on each base level, with an
// entry for each action.
var voTestGroups = []preset.VoiceOverPunctuationGroup{
	{Name: "Code", Base: preset.VoiceOverPunctuationAll, Entries: []preset.VoiceOverPunctuationEntry{
		{Symbol: "?", Action: preset.VoiceOverPunctuationIgnore},
		{Symbol: "*", Action: preset.VoiceOverPunctuationReplace, Replacement: "star"},
		{Symbol: "!", Action: preset.VoiceOverPunctuationRemove},
		{Symbol: ".", Action: preset.VoiceOverPunctuationReplace, Replacement: "dot"},
		{Symbol: "-", Action: preset.VoiceOverPunctuationRemove},
		{Symbol: "🎉", Action: preset.VoiceOverPunctuationRemove},
		{Symbol: "🇬", Action: preset.VoiceOverPunctuationRemove},
		{Symbol: "❤️", Action: preset.VoiceOverPunctuationIgnore}, // an emoji with its variation selector
	}},
	{Name: "Email", Entries: []preset.VoiceOverPunctuationEntry{
		{Symbol: ",", Action: preset.VoiceOverPunctuationReplace, Replacement: "pause"},
		{Symbol: "+", Action: preset.VoiceOverPunctuationIgnore},
		{Symbol: "@", Action: preset.VoiceOverPunctuationReplace, Replacement: "at sign"},
		{Symbol: "?", Action: preset.VoiceOverPunctuationRemove},
	}},
	{Name: "Quiet", Base: preset.VoiceOverPunctuationNone, Entries: []preset.VoiceOverPunctuationEntry{
		{Symbol: "+", Action: preset.VoiceOverPunctuationIgnore},
		{Symbol: "%", Action: preset.VoiceOverPunctuationReplace, Replacement: "per cent"},
	}},
}
