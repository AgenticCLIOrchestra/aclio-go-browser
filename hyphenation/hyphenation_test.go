package hyphenation

import (
	"reflect"
	"testing"
)

// TestDictionaryFor: the dictionary NVDA's LocaleDataMap over
// _pyphenFactory gets from Pyphen 0.18.1 for a locale.
func TestDictionaryFor(t *testing.T) {
	for locale, want := range map[string]string{
		"en":      "en_GB", // LANGUAGES["en"]: the first en_* file
		"en_GB":   "en_GB",
		"en_US":   "en_US",
		"en-us":   "en_US", // language_fallback lowercases and takes "-"
		"en_AU":   "en_GB", // en_AU to "en" refused (_pyphenFactory), then "en"
		"de_CH":   "de_CH",
		"de":      "de_AT",
		"fr_FR":   "fr",
		"pt":      "pt_BR",
		"sr_Latn": "sr_Latn",
		"x":       "",
		"":        "",
		"ja":      "",
	} {
		if got := dictionaryFor(locale); got != want {
			t.Errorf("%q: %q, want %q", locale, got, want)
		}
	}
}

// TestPositions: Pyphen's positions with its default left=2, right=2,
// from the embedded English dictionaries; none for a language whose
// dictionary isn't embedded or that Pyphen has none for.
func TestPositions(t *testing.T) {
	for _, c := range []struct {
		word, locale string
		want         []int
	}{
		{"cellular", "en", []int{3, 5}},
		{"cellular", "en_US", []int{3, 5}},
		{"Cellular.", "en", []int{3, 5}},
		{"hyphenation", "en_US", []int{2, 6}},
		{"hyphenation", "en_GB", []int{2, 6, 7}},
		{"computer", "en_US", []int{3, 6}},
		{"computer", "en", []int{3}},
		{"refreshable", "en_US", []int{2, 5, 7}},
		{"braille", "en", nil},
		{"pins.", "en", []int{3}},
		{"cellular", "de", nil},
		{"cellular", "ja", nil},
		{"cellular", "", nil},
	} {
		if got := Positions(c.word, c.locale); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%q in %q: %v, want %v", c.word, c.locale, got, c.want)
		}
	}
}

// TestParse: HyphDict's reading of patterns: the header and ignored lines
// skipped, a ^^hh character decoded, a nonstandard hyphenation's
// alternative not moving the point, the zeros at the ends trimmed, the
// later of two equal patterns kept, and Liang's maximum over the patterns
// matching (Pyphen's Dutch "let-ter-gre-pen" worked by hand on its
// patterns here would need the whole file; these few check the steps).
func TestParse(t *testing.T) {
	d := parse("UTF-8\nLEFTHYPHENMIN 1\n% comment\n# comment\na1b\nb2c\nb1c\n^^e9^^e92\nss1z/sz=,2,1\n2zz\n")
	if got := d.patterns["ab"]; got.offset != 1 || !reflect.DeepEqual(got.values, []int{1}) {
		t.Errorf("a1b: %+v", got)
	}
	if got := d.patterns["bc"]; !reflect.DeepEqual(got.values, []int{1}) {
		t.Errorf("b1c after b2c: %+v", got)
	}
	if got, ok := d.patterns["éé"]; !ok || got.offset != 2 {
		t.Errorf("^^e9^^e92: %+v %v", got, ok)
	}
	if got := d.patterns["ssz"]; got.offset != 2 || !reflect.DeepEqual(got.values, []int{1}) {
		t.Errorf("ss1z/sz=,2,1: %+v", got)
	}
	if d.maxLen != 3 {
		t.Errorf("maxLen %d", d.maxLen)
	}
	// "abc": a1b gives 1 between a and b; b2c, overridden by b1c, 1
	// between b and c.
	if got := points(d, []rune("abc")); !reflect.DeepEqual(got, []int{1, 2}) {
		t.Errorf("abc: %v", got)
	}
	// ss1z/sz=,2,1: its point between "ss" and "z", its alternative aside.
	if got := points(d, []rune("assz")); !reflect.DeepEqual(got, []int{3}) {
		t.Errorf("assz: %v", got)
	}
	// 2zz at ss1z's odd point (between "ss" and "z"): the even value wins.
	if got := points(d, []rune("asszz")); len(got) != 0 {
		t.Errorf("asszz: %v", got)
	}
}
