// Package hyphenation finds where words can be hyphenated, as NVDA does for
// its braille display's "At word or syllable boundaries" text wrap
// (textUtils.hyphenation.getHyphenPositions): Pyphen 0.18.1's Liang
// algorithm (Frank Liang's TeX hyphenation) over the LibreOffice / Hyphen
// hyph_*.dic patterns Pyphen ships, with its default minimum of two
// characters before the first point and after the last (Pyphen's left=2,
// right=2), the locale resolved as NVDA's LocaleDataMap and _pyphenFactory
// resolve it with Pyphen's language_fallback.
//
// Only the English dictionaries are embedded (dict/README.md); a locale
// resolving to another of Pyphen's dictionaries gets no positions, as one
// Pyphen has none for gets in NVDA.
package hyphenation

import (
	"embed"
	"sort"
	"strings"
	"sync"
	"unicode"
)

//go:embed dict/*.dic
var dictFiles embed.FS

// pyphenDictionaries are the names of Pyphen 0.18.1's dictionaries (its
// pyphen/dictionaries/hyph_<name>.dic files), in the order Pyphen reads
// its folder (sorted), which decides the dictionary of a language with
// several (LANGUAGES' short names: "en" is en_GB, the first).
var pyphenDictionaries = []string{
	"af_ZA", "as_IN", "be_BY", "bg_BG", "ca", "cs_CZ", "da_DK", "de_AT", "de_CH", "de_DE", "el_GR", "en_GB", "en_US",
	"eo", "es", "et_EE", "eu", "fr", "gl", "hr_HR", "hu_HU", "id_ID", "is", "it_IT", "kn_IN", "lt", "lv_LV", "mn_MN",
	"mr_IN", "nb_NO", "nl_NL", "nn_NO", "or_IN", "pa_IN", "pl_PL", "pt_BR", "pt_PT", "ro_RO", "ru_RU", "sa_IN", "sk_SK",
	"sl_SI", "sq_AL", "sr", "sr_Latn", "sv", "te_IN", "th_TH", "uk_UA", "zu_ZA",
}

// pyphenFiles is Pyphen's LANGUAGES: each dictionary's name, and its
// language's (the part before "_"; the first dictionary's), to the
// dictionary's name; pyphenLanguages its LANGUAGES_LOWERCASE, the same
// names lowercase to the names.
var pyphenFiles, pyphenLanguages = func() (files, langs map[string]string) {
	files, langs = map[string]string{}, map[string]string{}
	for _, name := range pyphenDictionaries {
		files[name] = name
		short, _, _ := strings.Cut(name, "_")
		if _, ok := files[short]; !ok {
			files[short] = name
		}
	}
	for name := range files {
		langs[strings.ToLower(name)] = name
	}
	return files, langs
}()

// languageFallback is Pyphen's language_fallback: the dictionary name
// language falls back to by truncation ("en-AU" to "en", "de_DE" to
// "de_DE"), "" for none.
func languageFallback(language string) string {
	parts := strings.Split(strings.ToLower(strings.ReplaceAll(language, "-", "_")), "_")
	for len(parts) > 0 {
		if name, ok := pyphenLanguages[strings.Join(parts, "_")]; ok {
			return name
		}
		parts = parts[:len(parts)-1]
	}
	return ""
}

// dictionaryFor is the dictionary of Pyphen's NVDA hyphenates locale's text
// with (LocaleDataMap.fetchLocaleData over _pyphenFactory): locale's, else,
// for a locale with a region ("en_AU"), its language's ("en"); a locale
// with a region that Pyphen resolves to a dictionary without one (en_AU to
// "en") is refused for the language's own try. "" for none.
func dictionaryFor(locale string) string {
	tries := []string{locale}
	if lang, _, ok := strings.Cut(locale, "_"); ok {
		tries = append(tries, lang)
	}
	for _, loc := range tries {
		name := languageFallback(loc)
		if name == "" || strings.Contains(loc, "_") && !strings.Contains(name, "_") {
			continue
		}
		return pyphenFiles[name]
	}
	return ""
}

// pattern is a pattern's values: offset is where its first non-zero value
// is, values from there to its last non-zero one.
type pattern struct {
	offset int
	values []int
}

// dict is a parsed hyph_*.dic (Pyphen's HyphDict).
type dict struct {
	patterns map[string]pattern
	maxLen   int
}

var (
	dictMu sync.Mutex
	dicts  = map[string]*dict{}
)

// load is the embedded dictionary name, parsed the first time it is asked
// for; nil when it isn't embedded.
func load(name string) *dict {
	dictMu.Lock()
	defer dictMu.Unlock()
	if d, ok := dicts[name]; ok {
		return d
	}
	b, err := dictFiles.ReadFile("dict/hyph_" + name + ".dic")
	var d *dict
	if err == nil {
		d = parse(string(b))
	}
	dicts[name] = d
	return d
}

// ignoredPrefixes are the lines Pyphen skips (its ignored).
var ignoredPrefixes = []string{"%", "#", "LEFTHYPHENMIN", "RIGHTHYPHENMIN", "COMPOUNDLEFTHYPHENMIN", "COMPOUNDRIGHTHYPHENMIN"}

// parse reads a UTF-8 hyph_*.dic's patterns as HyphDict does: its first
// line (the encoding) and the ignored lines left out, a nonstandard
// hyphenation's alternative ("/…") dropped (it doesn't change where the
// points are), each pattern's letters its key, the digit before each
// letter and after the last its values; one with no odd or even value
// above zero dropped, the zeros at its ends trimmed.
func parse(text string) *dict {
	d := &dict{patterns: map[string]pattern{}}
	lines := strings.Split(text, "\n")
	for _, line := range lines[1:] {
		line = strings.TrimSpace(line)
		if line == "" || hasAnyPrefix(line, ignoredPrefixes) {
			continue
		}
		line = unhex(line)
		if strings.Contains(line, "/") && strings.Contains(line, "=") {
			line, _, _ = strings.Cut(line, "/")
		}
		var key []rune
		var values []int
		digit := 0
		for _, r := range line {
			if r >= '0' && r <= '9' {
				digit = int(r - '0')
				continue
			}
			key = append(key, r)
			values = append(values, digit)
			digit = 0
		}
		values = append(values, digit)
		start, end := 0, len(values)
		for start < end && values[start] == 0 {
			start++
		}
		if start == end {
			continue
		}
		for values[end-1] == 0 {
			end--
		}
		d.patterns[string(key)] = pattern{offset: start, values: values[start:end]}
		d.maxLen = max(d.maxLen, len(key))
	}
	return d
}

func hasAnyPrefix(s string, prefixes []string) bool {
	for _, p := range prefixes {
		if strings.HasPrefix(s, p) {
			return true
		}
	}
	return false
}

// unhex is Pyphen's parse_hex: each ^^hh (two lowercase hex digits) the
// character it codes.
func unhex(s string) string {
	if !strings.Contains(s, "^^") {
		return s
	}
	var b strings.Builder
	for i := 0; i < len(s); {
		if i+4 <= len(s) && s[i] == '^' && s[i+1] == '^' && isLowerHex(s[i+2]) && isLowerHex(s[i+3]) {
			b.WriteRune(rune(hexVal(s[i+2])<<4 | hexVal(s[i+3])))
			i += 4
			continue
		}
		b.WriteByte(s[i])
		i++
	}
	return b.String()
}

func isLowerHex(c byte) bool { return c >= '0' && c <= '9' || c >= 'a' && c <= 'f' }

func hexVal(c byte) int {
	if c <= '9' {
		return int(c - '0')
	}
	return int(c-'a') + 10
}

// points is HyphDict.positions: where word (lowercased) can be hyphenated,
// before the left and right minimums.
func (d *dict) points(word []rune) []int {
	pointed := append(append([]rune{'.'}, word...), '.')
	refs := make([]int, len(pointed)+1)
	for i := 0; i < len(pointed)-1; i++ {
		stop := min(i+d.maxLen, len(pointed)) + 1
		for j := i + 1; j < stop; j++ {
			p, ok := d.patterns[string(pointed[i:j])]
			if !ok {
				continue
			}
			for k, v := range p.values {
				if at := i + p.offset + k; at < len(refs) && v > refs[at] {
					refs[at] = v
				}
			}
		}
	}
	var out []int
	for i, r := range refs {
		if r%2 == 1 {
			out = append(out, i-1)
		}
	}
	return out
}

// Pyphen's default minimum characters before the first point and after
// the last (Pyphen's left and right), which NVDA keeps.
const (
	minLeft  = 2
	minRight = 2
)

// Positions is textUtils.hyphenation.getHyphenPositions(word, locale): the
// positions (in runes, ascending) where word can be hyphenated in NVDA's
// locale code locale ("en_US", "en"), Pyphen's positions: none before two
// characters nor after all but two. nil when Pyphen has no dictionary for
// the locale, or its dictionary isn't embedded here.
func Positions(word, locale string) []int {
	name := dictionaryFor(locale)
	if name == "" {
		return nil
	}
	d := load(name)
	if d == nil {
		return nil
	}
	n := len([]rune(word))
	var out []int
	for _, p := range d.points([]rune(lower(word))) {
		if p >= minLeft && p <= n-minRight {
			out = append(out, p)
		}
	}
	sort.Ints(out)
	return out
}

// lower is word lowercased (Python's str.lower, for the scripts the
// embedded dictionaries cover).
func lower(word string) string {
	return strings.Map(unicode.ToLower, word)
}
