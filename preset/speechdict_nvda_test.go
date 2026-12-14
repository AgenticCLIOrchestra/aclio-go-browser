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
	// An entry that fails is left out, the others applied.
	s = NVDASettings{TemporaryDictionary: []NVDASpeechDictEntry{{Pattern: "(", Type: NVDADictRegexp}, {Pattern: "x", Replacement: "y"}}}
	if got := NVDAProcessSpeechDicts(s, NVDAOneCoreVoices[0], "x"); got != "y" {
		t.Errorf("with a broken entry: %q, want y", got)
	}
}
