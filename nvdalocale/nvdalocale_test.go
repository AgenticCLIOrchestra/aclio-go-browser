package nvdalocale

import (
	"strings"
	"testing"
)

// Fixtures in NVDA's formats, made up for the tests.
const (
	testPO = `msgid ""
msgstr ""
"Language: xx\n"
"Plural-Forms: nplurals=3; plural=(n==1 ? 0 : n%10>=2 && n%10<=4 && (n%100<10 || n%100>=20) ? 1 : 2);\n"

#. Translators: a comment
msgid "edit"
msgstr "EDIT"

msgctxt "aria"
msgid "banner"
msgstr "BANNER"

msgid "level %s"
msgstr "LEVEL %s"

msgid "Speech mode {mode}"
msgstr "{mode} IS THE SPEECH MODE"

msgid "with %s item"
msgid_plural "with %s items"
msgstr[0] "WITH %s ONE"
msgstr[1] "WITH %s FEW"
msgstr[2] "WITH %s MANY"

#, fuzzy
msgid "fuzzy"
msgstr "FUZZY"

msgid "untranslated"
msgstr ""

msgid ""
"long "
"one"
msgstr ""
"LONG "
"ONE"
`
	testEnglishSymbols = "complexSymbols:\n" +
		". sentence ending\t(?<=[^\\s.])\\.(?=[\\\"'”’)\\s]|$)\n" +
		"\nsymbols:\n" +
		". sentence ending\tdot\tall\talways\n" +
		" \tspace\tchar\n" +
		"&\tand\tsome\n" +
		".\tdot\tsome\n" +
		"...\tdot dot dot\tall\talways\n" +
		"!\tbang\tall\n" +
		"*\tstar\tsome\n" +
		"$\tdollar\tall\tnorep\n"
	testLocalSymbols = "symbols:\n" +
		"&\tUND\n" + // level from English
		"\\#\tNUMMER\tsome\n"
	testEnglishDescriptions = "a\talpha\nb\tbravo\n"
	testLocalDescriptions   = "# a comment\na\tAACHEN\n"
)

func testLocale(t *testing.T) *Locale {
	t.Helper()
	l, err := Load(
		Files{Code: "xx", Messages: []byte(testPO), Symbols: []byte(testLocalSymbols), CharacterDescriptions: []byte(testLocalDescriptions)},
		Files{Code: "en", Symbols: []byte(testEnglishSymbols), CharacterDescriptions: []byte(testEnglishDescriptions)},
	)
	if err != nil {
		t.Fatal(err)
	}
	return l
}

func TestTranslate(t *testing.T) {
	l := testLocale(t)
	for _, c := range []struct{ got, want string }{
		{T(l, "", "edit"), "EDIT"},
		{T(l, "aria", "banner"), "BANNER"},
		{T(l, "", "banner"), "banner"}, // the context matters
		{T(l, "", "fuzzy"), "fuzzy"},
		{T(l, "", "untranslated"), "untranslated"},
		{T(l, "", "long one"), "LONG ONE"},
		{TF(l, "", "level %s", "2"), "LEVEL 2"},
		{TNamed(l, "", "Speech mode {mode}", map[string]string{"mode": "talk"}), "talk IS THE SPEECH MODE"},
		{TN(l, "", "with %s item", "with %s items", 1, "1"), "WITH 1 ONE"},
		{TN(l, "", "with %s item", "with %s items", 3, "3"), "WITH 3 FEW"},
		{TN(l, "", "with %s item", "with %s items", 5, "5"), "WITH 5 MANY"},
		{TN(l, "", "with %s item", "with %s items", 22, "22"), "WITH 22 FEW"},
		// nil is NVDA's own English.
		{T(nil, "", "edit"), "edit"},
		{TF(nil, "", "level %s", "2"), "level 2"},
		{TN(nil, "", "with %s item", "with %s items", 1, "1"), "with 1 item"},
		{TN(nil, "", "with %s item", "with %s items", 2, "2"), "with 2 items"},
		{TNamed(nil, "", "Speech mode {mode}", map[string]string{"mode": "talk"}), "Speech mode talk"},
	} {
		if c.got != c.want {
			t.Errorf("got %q, want %q", c.got, c.want)
		}
	}
	if Code(l) != "xx" || Code(nil) != "en" {
		t.Errorf("codes %q, %q", Code(l), Code(nil))
	}
}

func TestPluralForms(t *testing.T) {
	for _, c := range []struct {
		expr string
		n    []int
		want []int
	}{
		{"nplurals=2; plural=(n != 1);", []int{0, 1, 2}, []int{1, 0, 1}},
		{"nplurals=1; plural=0;", []int{0, 1, 5}, []int{0, 0, 0}},
		{"nplurals=3; plural=(n%10==1 && n%100!=11 ? 0 : n%10>=2 && n%10<=4 && (n%100<10 || n%100>=20) ? 1 : 2);",
			[]int{1, 2, 5, 11, 21, 22, 25}, []int{0, 1, 2, 2, 0, 1, 2}},
		{"nplurals=2; plural=n > 1;", []int{0, 1, 2}, []int{0, 0, 1}},
	} {
		p, err := parsePluralForms(c.expr)
		if err != nil {
			t.Fatalf("%s: %v", c.expr, err)
		}
		for i, n := range c.n {
			if got := p(n); got != c.want[i] {
				t.Errorf("%s: n=%d is form %d, want %d", c.expr, n, got, c.want[i])
			}
		}
	}
	if _, err := parsePluralForms("plural=(n != ;"); err == nil {
		t.Error("a bad expression parsed")
	}
}

func TestProcessSymbols(t *testing.T) {
	l := testLocale(t)
	spoken := func(text string, level int) string {
		s, ok := ProcessSymbols(l, text, level, 4)
		if !ok {
			t.Fatal("not processed")
		}
		return strings.Join(strings.Fields(s), " ")
	}
	for _, c := range []struct {
		text  string
		level int
		want  string
	}{
		{"Q&A #1", SymbolSome, "Q UND A NUMMER 1"}, // the locale's names, English's level for &
		{"Q&A #1", SymbolNone, "Q A 1"},
		{"Saved.", SymbolSome, "Saved."},
		{"Saved.", SymbolAll, "Saved dot."},
		{"example.com", SymbolSome, "example dot com"},
		{"$5", SymbolSome, "$5"},
		{"$5", SymbolAll, "dollar 5"},
		{"****", SymbolSome, "4 star"},
		// A run shorter than the threshold: each symbol on its own, the
		// lone dots neither the "..." symbol nor a sentence ending.
		{"Loading...", SymbolSome, "Loading dot dot dot"},
		{"Loading...", SymbolAll, "Loading dot dot dot"},
		{"Wow!!", SymbolAll, "Wow bang bang"},
		{"***", SymbolSome, "star star star"},
	} {
		if got := spoken(c.text, c.level); got != c.want {
			t.Errorf("%q at %d: %q, want %q", c.text, c.level, got, c.want)
		}
	}
	// symbolRepeatAnnounceThreshold: 0 never counts, 2 counts pairs.
	for _, c := range []struct {
		text             string
		level, threshold int
		want             string
	}{
		{"****", SymbolSome, 0, "star star star star"},
		{"!!", SymbolAll, 2, "2 bang"},
		{"!!", SymbolSome, 2, ""},
		{"Loading...", SymbolSome, 3, "Loading 3 dot"},
	} {
		s, _ := ProcessSymbols(l, c.text, c.level, c.threshold)
		if got := strings.Join(strings.Fields(s), " "); got != c.want {
			t.Errorf("%q at %d, threshold %d: %q, want %q", c.text, c.level, c.threshold, got, c.want)
		}
	}
	if s, _ := ProcessSymbols(l, "a  ", SymbolAll, 4); s != "a" {
		t.Errorf("trailing spaces: %q", s)
	}
	if _, ok := ProcessSymbols(nil, "a", SymbolSome, 4); ok {
		t.Error("nil processed")
	}
	if name, ok := SymbolName(l, "&"); !ok || name != "UND" {
		t.Errorf("SymbolName(&) = %q, %v", name, ok)
	}
	if _, ok := SymbolName(l, ". sentence ending"); ok {
		t.Error("a complex symbol named as a character")
	}
}

func TestDescribe(t *testing.T) {
	l := testLocale(t)
	if got := Describe(l, "a"); len(got) != 1 || got[0] != "AACHEN" {
		t.Errorf("a: %q", got)
	}
	if got := Describe(l, "b"); len(got) != 1 || got[0] != "bravo" { // English's
		t.Errorf("b: %q", got)
	}
	if Describe(l, "z") != nil || Describe(nil, "a") != nil {
		t.Error("described what isn't")
	}
}

func TestLoadErrors(t *testing.T) {
	if _, err := Load(); err == nil {
		t.Error("no files loaded")
	}
	if _, err := Load(Files{Code: "xx", Messages: []byte(testPO)}); err == nil {
		t.Error("loaded without English's symbols")
	}
	if _, err := Load(Files{Code: "xx", Messages: []byte("msgid \"a\"\nmsgstr bad\n")}, Files{Code: "en", Symbols: []byte(testEnglishSymbols)}); err == nil {
		t.Error("a broken catalogue loaded")
	}
}

// cldr.dic is merged as SpeechSymbolProcessor merges NVDA's dictionaries:
// the locale's symbols.dic, its cldr.dic, then English's symbols.dic and
// cldr.dic, a symbol's field from the first that sets it; cldr.dic's
// complex symbols aren't read.
func TestCLDRMergeOrder(t *testing.T) {
	const (
		englishCLDR = "\ufeffsymbols:\r\n" +
			"✅\tcheck mark button\tnone\r\n" +
			"&\tampersand\tnone\r\n" + // symbols.dic's "and" at some wins
			"🎉\tparty popper\tnone\r\n" +
			"👍\tthumbs up\tnone\r\n" +
			"👍🏽\tthumbs up medium skin tone\tnone\r\n" +
			"🧑🏻‍\U0001faef‍🧑🏼\tpeople wrestling light skin tone, medium-light skin tone\tnone\r\n" +
			"©\tcopyright sign\tnone\r\n"
		localCLDR = "symbols:\n" +
			"✅\tHÄKCHEN\t-\n" + // English cldr.dic's level
			"*\tSTERNCHEN\t-\n" + // over English's symbols.dic's name, its level kept
			"©\tURHEBERRECHT\t-\n" +
			"complexSymbols:\n" +
			"x\tx\n"
		localSymbols = "symbols:\n" +
			"©\tCOPYRIGHT\tsome\n" + // over the locale's cldr.dic
			"🎉\t-\tall\n" // the name from English cldr.dic, the level its own
	)
	english := Files{Code: "en", Symbols: []byte(testEnglishSymbols), CLDR: []byte(englishCLDR)}
	l, err := Load(Files{Code: "xx", Symbols: []byte(localSymbols), CLDR: []byte(localCLDR)}, english)
	if err != nil {
		t.Fatal(err)
	}
	en, err := Load(english)
	if err != nil {
		t.Fatal(err)
	}
	// A locale with only a cldr.dic still has symbols of its own, as NVDA
	// loads it (de_CH's, say, over English's, not its language's).
	cldrOnly, err := Load(Files{Code: "xx_YY", CLDR: []byte(localCLDR)}, Files{Code: "xx", Symbols: []byte(localSymbols)}, english)
	if err != nil {
		t.Fatal(err)
	}
	spoken := func(l *Locale, text string, level int) string {
		s, _ := ProcessSymbols(l, text, level, 4)
		return strings.Join(strings.Fields(s), " ")
	}
	for _, c := range []struct {
		l     *Locale
		text  string
		level int
		want  string
	}{
		{en, "✅ Saved", SymbolNone, "check mark button Saved"},
		{en, "Q&A", SymbolNone, "Q A"},
		{en, "Q&A", SymbolSome, "Q and A"},
		{en, "🎉🎉🎉🎉", SymbolNone, "4 party popper"},
		{en, "👍🏽👍", SymbolNone, "thumbs up medium skin tone thumbs up"},
		// A character newer than Go's Unicode tables (U+1FAEF) in a sequence.
		{en, "🧑🏻‍\U0001faef‍🧑🏼", SymbolNone, "people wrestling light skin tone, medium-light skin tone"},
		{l, "✅ Saved", SymbolNone, "HÄKCHEN Saved"},
		{l, "a*b", SymbolSome, "a STERNCHEN b"},
		{l, "a*b", SymbolNone, "a b"},
		{l, "© 2026", SymbolNone, "2026"},
		{l, "© 2026", SymbolSome, "COPYRIGHT 2026"},
		{l, "🎉", SymbolSome, ""},
		{l, "🎉", SymbolAll, "party popper"},
		{l, "x", SymbolAll, "x"},
		{l, "👍🏽", SymbolNone, "thumbs up medium skin tone"},
		{cldrOnly, "© 2026", SymbolNone, "URHEBERRECHT 2026"},
		{cldrOnly, "🎉", SymbolNone, "party popper"},
		// With the cldr dictionary off: symbols.dic alone, the locale's
		// being the first with one.
		{WithoutCLDR(en), "✅ Saved", SymbolNone, "✅ Saved"},
		{WithoutCLDR(en), "Q&A", SymbolSome, "Q and A"},
		{WithoutCLDR(l), "© 2026", SymbolSome, "COPYRIGHT 2026"},
		{WithoutCLDR(l), "🎉", SymbolAll, "🎉"},
		{WithoutCLDR(cldrOnly), "© 2026", SymbolNone, "2026"},
		{WithoutCLDR(cldrOnly), "a*b", SymbolSome, "a star b"},
	} {
		if got := spoken(c.l, c.text, c.level); got != c.want {
			t.Errorf("%s: %q at %d: %q, want %q", Code(c.l), c.text, c.level, got, c.want)
		}
	}
	for _, c := range []struct{ symbol, want string }{{"✅", "HÄKCHEN"}, {"🎉", "party popper"}, {"©", "COPYRIGHT"}} {
		if name, ok := SymbolName(l, c.symbol); !ok || name != c.want {
			t.Errorf("SymbolName(%q) = %q, %v; want %q", c.symbol, name, ok, c.want)
		}
	}
	if name, ok := SymbolName(WithoutCLDR(l), "✅"); ok {
		t.Errorf("SymbolName(✅) without cldr = %q, want none", name)
	}
	if got := Code(WithoutCLDR(l)); got != "xx" {
		t.Errorf("Code(WithoutCLDR(l)) = %q, want xx", got)
	}
	noCLDR, err := Load(Files{Code: "en", Symbols: []byte(testEnglishSymbols)})
	if err != nil {
		t.Fatal(err)
	}
	if WithoutCLDR(noCLDR) != noCLDR || WithoutCLDR(nil) != nil {
		t.Error("WithoutCLDR of a locale without a cldr.dic (or nil) isn't itself")
	}
}

// A locale's user symbols come first among its processor's sources, field
// by field; its symbols list in computedSymbols' order, the user's ahead of
// the built-in ones, with their display names; the processor's locale is
// the first with symbols of its own.
func TestUserSymbols(t *testing.T) {
	l := testLocale(t)
	if got := SymbolsLocale(l); got != "xx" {
		t.Errorf("SymbolsLocale = %q, want xx", got)
	}
	if got := SymbolsLocale(nil); got != "en" {
		t.Errorf("SymbolsLocale(nil) = %q, want en", got)
	}
	en, err := Load(Files{Code: "en_GB"}, Files{Code: "en", Symbols: []byte(testEnglishSymbols + "\\0\tblank\tchar\t# null\n")})
	if err != nil {
		t.Fatal(err)
	}
	if got := SymbolsLocale(en); got != "en" {
		t.Errorf("SymbolsLocale(en_GB without symbols) = %q, want en", got)
	}
	user := []UserSymbol{
		{Identifier: "&", Level: "none"},        // UND, at every level
		{Identifier: "*", Replacement: "STERN"}, // its level (some) kept
		{Identifier: ". sentence ending", Replacement: "PUNKT", Level: "some"},
		{Identifier: "ʘ", Replacement: "ZIEL"}, // new, level all
		{Identifier: "~~", Level: "none"},      // new without a replacement: dropped
		{Identifier: "!", Level: "sometimes"},  // a line NVDA can't read: skipped
	}
	u := WithUserSymbols(l, user)
	if u == l || WithUserSymbols(l, user) != u || WithUserSymbols(u, user) != u || WithUserSymbols(l, nil) != l {
		t.Error("WithUserSymbols isn't cached by its entries, or applies them twice")
	}
	spoken := func(l *Locale, text string, level int) string {
		s, _ := ProcessSymbols(l, text, level, 4)
		return strings.Join(strings.Fields(s), " ")
	}
	for _, c := range []struct {
		text  string
		level int
		want  string
	}{
		{"Q&A", SymbolNone, "Q UND A"},
		{"a*b", SymbolSome, "a STERN b"},
		{"a*b", SymbolNone, "a b"},
		{"Saved.", SymbolSome, "Saved PUNKT."},
		{"ʘ", SymbolAll, "ZIEL"},
		{"ʘʘʘʘ", SymbolAll, "4 ZIEL"},
		{"ʘ", SymbolMost, ""},
		{"~~", SymbolAll, "~~"},
		{"Wow!", SymbolAll, "Wow bang"},
	} {
		if got := spoken(u, c.text, c.level); got != c.want {
			t.Errorf("%q at %d: %q, want %q", c.text, c.level, got, c.want)
		}
	}
	if got := spoken(l, "Q&A", SymbolNone); got != "Q A" {
		t.Errorf("the locale itself changed: %q", got)
	}
	if name, ok := SymbolName(u, "*"); !ok || name != "STERN" {
		t.Errorf("SymbolName(*) = %q, %v", name, ok)
	}
	syms := Symbols(u)
	var ids []string
	for _, s := range syms {
		ids = append(ids, s.Identifier)
	}
	if got, want := strings.Join(ids, "|"), ". sentence ending|&|*|ʘ|#| |.|...|!|$"; got != want {
		t.Errorf("Symbols order %q, want %q", got, want)
	}
	for _, s := range syms {
		switch s.Identifier {
		case "ʘ":
			if s.Builtin || s.Level != SymbolAll || s.Preserve != PreserveNever || s.DisplayName != "ʘ" {
				t.Errorf("ʘ: %+v", s)
			}
		case ". sentence ending":
			if !s.Complex || !s.Builtin || s.Replacement != "PUNKT" || s.Preserve != PreserveAlways {
				t.Errorf(". sentence ending: %+v", s)
			}
		case "&":
			if !s.Builtin || s.Replacement != "UND" || s.Level != SymbolNone {
				t.Errorf("&: %+v", s)
			}
		}
	}
	for _, s := range Symbols(en) {
		if s.Identifier == "\x00" && s.DisplayName != "null" {
			t.Errorf("\\0's display name %q, want null", s.DisplayName)
		}
	}
	if Symbols(nil) != nil || WithUserSymbols(nil, user) != nil {
		t.Error("nil isn't nil")
	}
}
