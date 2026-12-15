package preset

import "testing"

// SpeechDictEntry's matching (speechDictHandler/types.py): each type's
// pattern, case, the replacement (literal, or re.sub's template for a
// regular expression), and the dictionaries' order and switches.
func TestNVDASpeechDicts(t *testing.T) {
	for _, c := range []struct {
		name string
		e    NVDASpeechDictEntry
		text string
		want string
	}{
		{"anywhere", NVDASpeechDictEntry{Pattern: "cat", Replacement: "dog"}, "Cat concatenate cat", "dog condogenate dog"},
		{"anywhere case sensitive", NVDASpeechDictEntry{Pattern: "cat", Replacement: "dog", CaseSensitive: true}, "Cat cat", "Cat dog"},
		{"anywhere is literal", NVDASpeechDictEntry{Pattern: "a.b", Replacement: `x\1`}, "a.b axb", `x\1 axb`},
		{"whole word", NVDASpeechDictEntry{Pattern: "cat", Replacement: "dog", Type: NVDADictWord}, "cat cats concat (cat)", "dog cats concat (dog)"},
		{"whole word with a mark", NVDASpeechDictEntry{Pattern: "e", Replacement: "E", Type: NVDADictWord}, "e e\u0301", "E e\u0301"}, // VERSION1: a combining mark is a word character,
		{"part of word", NVDASpeechDictEntry{Pattern: "cat", Replacement: "dog", Type: NVDADictPartOfWord}, "cat cats concat concatenate", "cat dogs condog condogenate"},
		{"start of word", NVDASpeechDictEntry{Pattern: "cat", Replacement: "dog", Type: NVDADictStartOfWord}, "cat cats concat", "cat dogs concat"},
		{"end of word", NVDASpeechDictEntry{Pattern: "cat", Replacement: "dog", Type: NVDADictEndOfWord}, "cat cats concat", "cat cats condog"},
		{"regular expression", NVDASpeechDictEntry{Pattern: `(\w+)@(\w+)\.com`, Replacement: `\1 at \2 dot com`, Type: NVDADictRegexp}, "mail ann@example.com", "mail ann at example dot com"},
		{"named groups", NVDASpeechDictEntry{Pattern: `(?P<a>\d+)-(\d+)`, Replacement: `\2 to \g<a> (\g<0>)`, Type: NVDADictRegexp}, "1-5", "5 to 1 (1-5)"},
		{"unmatched group", NVDASpeechDictEntry{Pattern: `a(b)?`, Replacement: `[\1]`, Type: NVDADictRegexp}, "ab a", "[b] []"},
		{"backreference after a named group", NVDASpeechDictEntry{Pattern: `(?P<a>x)(y)\1`, Replacement: "-", Type: NVDADictRegexp}, "xyx xyy", "- xyy"},
		{"named backreference", NVDASpeechDictEntry{Pattern: `(?P<a>x)(y)(?P=a)`, Replacement: "-", Type: NVDADictRegexp}, "xyx xyy", "- xyy"},
		{"second backreference", NVDASpeechDictEntry{Pattern: `(?P<a>x)(y)\2`, Replacement: "-", Type: NVDADictRegexp}, "xyy xyx", "- xyx"},
		{"empty matches", NVDASpeechDictEntry{Pattern: `x*`, Replacement: "-", Type: NVDADictRegexp}, "abxd", "-a-b--d-"},
		{"regexp case", NVDASpeechDictEntry{Pattern: `nvda`, Replacement: "N V D A", Type: NVDADictRegexp}, "NVDA", "N V D A"},
		{"unix star", NVDASpeechDictEntry{Pattern: "*.txt", Replacement: "text file", Type: NVDADictUnix}, "see notes.txt", "text file"},
		{"unix question", NVDASpeechDictEntry{Pattern: "v?", Replacement: "version", Type: NVDADictUnix}, "v2 and v3", "version and version"},
		{"unix set", NVDASpeechDictEntry{Pattern: "[!a-c]x", Replacement: "_", Type: NVDADictUnix, CaseSensitive: true}, "ax dx", "ax _"},
	} {
		s := NVDASettings{UseDefaultDictionary: true, DefaultDictionary: []NVDASpeechDictEntry{c.e}}
		if got := NVDAProcessSpeechDicts(s, NVDAOneCoreVoices[0], c.text); got != c.want {
			t.Errorf("%s: %q is %q, want %q (pattern %q)", c.name, c.text, got, c.want, NVDASpeechDictPattern(c.e))
		}
	}
	// fnmatch.translate, as Python's.
	for pat, want := range map[string]string{
		"*.txt":  `(?s:.*\.txt)\z`,
		"a*b*c":  `(?s:a(?>.*?b).*c)\z`,
		"[!a-c]": `(?s:[^a-c])\z`,
		"[a":     `(?s:\[a)\z`,
		"[]]":    `(?s:[]])\z`,
	} {
		if got := fnmatchTranslate(pat); got != want {
			t.Errorf("fnmatchTranslate(%q) = %q, want %q", pat, got, want)
		}
	}

	// The order: temporary, the voice's, default, each on what the one
	// before left; the voice's is the voice given's; the default and the
	// voice's apply only while used, the temporary one always.
	s := NVDASettings{
		UseDefaultDictionary: true, UseVoiceDictionary: true,
		TemporaryDictionary: []NVDASpeechDictEntry{{Pattern: "a", Replacement: "b"}},
		VoiceDictionaries: map[string][]NVDASpeechDictEntry{
			NVDAOneCoreVoices[0]: {{Pattern: "b", Replacement: "c"}},
			NVDAOneCoreVoices[2]: {{Pattern: "b", Replacement: "z"}},
		},
		DefaultDictionary: []NVDASpeechDictEntry{{Pattern: "c", Replacement: "d"}},
	}
	for _, c := range []struct {
		def, voice bool
		voiceName  string
		want       string
	}{
		{true, true, NVDAOneCoreVoices[0], "d"},
		{true, true, NVDAOneCoreVoices[2], "z"},
		{true, true, NVDAOneCoreVoices[1], "b"},
		{true, false, NVDAOneCoreVoices[0], "b"},
		{false, true, NVDAOneCoreVoices[0], "c"},
		{false, false, NVDAOneCoreVoices[0], "b"},
	} {
		s.UseDefaultDictionary, s.UseVoiceDictionary = c.def, c.voice
		if got := NVDAProcessSpeechDicts(s, c.voiceName, "a"); got != c.want {
			t.Errorf("default %v, voice %v (%s): %q, want %q", c.def, c.voice, c.voiceName, got, c.want)
		}
	}
	// The engines (_selectRegexEngine): the word types use the regex module
	// (VERSION1), whose \w takes every mark; a regular expression uses
	// Python's re, whose \w takes no mark but numbers, unless
	// speechDictsUseModernRegex is Enabled; Unix wildcards always re
	// (TestSpeechDictEntryRegexpFlag's "אָב").
	w := func(p, r string) NVDASpeechDictEntry {
		return NVDASpeechDictEntry{Pattern: p, Replacement: r, Type: NVDADictRegexp, CaseSensitive: true}
	}
	for _, c := range []struct {
		name           string
		e              NVDASpeechDictEntry
		text           string
		legacy, modern string
	}{
		{"hebrew points", w(`\w+`, "X"), "אָב", "XָX", "X"},
		{"spacing mark", w(`\w+`, "X"), "राम", "XाX", "X"},
		{"enclosing mark", w(`\w+`, "X"), "a⃝", "X⃝", "X"},
		{"numbers", w(`\w+`, "X"), "x² Ⅻ ½", "X X X", "X² X ½"},
		{"underscore and connector", w(`\w+`, "X"), "a_b a‿b", "X X‿X", "X X"},
		{"non-word", w(`\W`, "-"), "אָב c", "א-ב-c", "אָב-c"},
		{"non-word in a class", w(`[\W\d]+`, "-"), "a1 אָ", "a-א-", "a-אָ"},
		{"word in a class", w(`[^\w]`, "-"), "a ָ", "a--", "a-ָ"},
		{"boundary", w(`\bב`, "B"), "אָב ב", "אָB B", "אָב B"},
		{"not a boundary", w(`\Bב`, "B"), "אָב ב", "אָב ב", "אָB ב"},
		{"zero width joiner", w(`\w+`, "X"), "a‍b", "X‍X", "X"},
		{"backspace in a class", w(`[\b]`, "B"), "a\bb", "aBb", "aBb"},
		{"escaped backslash", w(`\\w`, "W"), `a\w`, "aW", "aW"},
		{"ignoring case", NVDASpeechDictEntry{Pattern: `\w+`, Replacement: "X", Type: NVDADictRegexp}, "Aָ", "Xָ", "X"},
		{"whole word, spacing mark", NVDASpeechDictEntry{Pattern: "रा", Replacement: "R", Type: NVDADictWord}, "राम रा", "राम R", "राम R"},
		{"part of word, spacing mark", NVDASpeechDictEntry{Pattern: "म", Replacement: "M", Type: NVDADictPartOfWord}, "राम म", "राM म", "राM म"},
		{"start of word, enclosing mark", NVDASpeechDictEntry{Pattern: "a", Replacement: "A", Type: NVDADictStartOfWord}, "a⃝ a", "A⃝ a", "A⃝ a"},
		{"end of word, number", NVDASpeechDictEntry{Pattern: "x", Replacement: "X", Type: NVDADictEndOfWord}, "²x ½x", "²x ½x", "²x ½x"},
	} {
		for _, flag := range []NVDABoolFlag{"", NVDABoolFlagDefault, NVDABoolFlagDisabled, NVDABoolFlagEnabled} {
			want := c.legacy
			if flag == NVDABoolFlagEnabled {
				want = c.modern
			}
			s := NVDASettings{TemporaryDictionary: []NVDASpeechDictEntry{c.e}, SpeechDictsUseModernRegex: flag}
			if got := NVDAProcessSpeechDicts(s, NVDAOneCoreVoices[0], c.text); got != want {
				t.Errorf("%s, speechDictsUseModernRegex %q: %q is %q, want %q", c.name, flag, c.text, got, want)
			}
		}
	}
	// A regular expression's validity is checked in the flag's engine, and
	// the cache keeps the two apart.
	e := w(`\w`, "x")
	for _, modern := range []bool{false, true, false} {
		if f, err := NVDASpeechDictEntryError(e, modern); f != NVDADictEntryOK || err != nil {
			t.Errorf("NVDASpeechDictEntryError(%q, %v) = %d, %v", e.Pattern, modern, f, err)
		}
	}

	// An entry that fails is left out, the others applied.
	s = NVDASettings{TemporaryDictionary: []NVDASpeechDictEntry{{Pattern: "(", Type: NVDADictRegexp}, {Pattern: "x", Replacement: "y"}}}
	if got := NVDAProcessSpeechDicts(s, NVDAOneCoreVoices[0], "x"); got != "y" {
		t.Errorf("with a broken entry: %q, want y", got)
	}
}
