package session

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/nvdalocale"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// NVDA's user symbol pronunciations come first among SpeechSymbolProcessor's
// sources, field by field: an entry's replacement, level or preserve wins
// over symbols.dic's and cldr.dic's, a field it leaves out is theirs; a
// symbol only the user has is new (counted in runs, a longer one matched
// before the built-in characters), and dropped without a replacement.
// Another locale's entries don't apply to NVDA's own English.
func TestUserSymbolsPrecedence(t *testing.T) {
	entries := []preset.NVDAUserSymbol{
		{Symbol: "#", Level: preset.NVDASymbolNone},                                      // "number", at every level
		{Symbol: "@", Replacement: "at sign"},                                            // its level (some) kept
		{Symbol: "…", Replacement: "ellipsis", Level: preset.NVDASymbolSome},             // its preserve (always) kept
		{Symbol: "(", Preserve: preset.NVDAPreserveNever},                                // dropped below most
		{Symbol: "! sentence ending", Replacement: "exclamation"},                        // a complex symbol, by identifier
		{Symbol: "ʘ", Replacement: "bullseye", Level: preset.NVDASymbolSome},             // a new character
		{Symbol: "->", Replacement: "arrow"},                                             // a new longer symbol, level all by default
		{Symbol: "¶¶", Level: preset.NVDASymbolNone},                                     // a new one without a replacement: dropped
		{Symbol: "✅", Replacement: "done"},                                               // over cldr.dic's name, its level (none) kept
		{Symbol: "$", Preserve: preset.NVDAPreserveAlways, Level: preset.NVDASymbolChar}, // spoken only spelled, always kept
	}
	u := englishUserSymbols(entries, true)
	spoken := func(text string, level symbolLevel, cldr bool) string {
		u := englishUserSymbols(entries, cldr)
		return strings.Join(strings.Fields(processUserSymbols(text, level, cldr, 4, u)), " ")
	}
	for _, c := range []struct {
		text      string
		level     symbolLevel
		want      string
		withoutUs string // processSymbols alone
	}{
		{"Q#1", symbolNone, "Q number 1", "Q 1"},
		{"name@example.com", symbolSome, "name at sign example dot com", "name at example dot com"},
		{"name@example.com", symbolNone, "name example com", "name example com"},
		{"Wait…", symbolSome, "Wait ellipsis…", "Wait…"},
		{"Close (Esc)", symbolSome, "Close Esc)", "Close (Esc)"},
		{"Wow!", symbolAll, "Wow exclamation!", "Wow bang!"},
		{"Wow!", symbolSome, "Wow!", "Wow!"},
		{"ʘ target", symbolSome, "bullseye target", "ʘ target"},
		{"ʘʘʘʘ", symbolSome, "4 bullseye", "ʘʘʘʘ"},
		{"a->b", symbolAll, "a arrow b", "a dash- greater b"},
		{"a->b", symbolSome, "a b", "a- greater b"},
		{"¶¶ end", symbolAll, "paragraph marker paragraph marker end", "paragraph marker paragraph marker end"},
		{"✅ Saved", symbolNone, "done Saved", "check mark button Saved"},
		{"$5", symbolAll, "$5", "dollar 5"},
	} {
		if got := spoken(c.text, c.level, true); got != c.want {
			t.Errorf("%q at %d: %q, want %q", c.text, c.level, got, c.want)
		}
		if got := strings.Join(strings.Fields(processSymbols(c.text, c.level, true, 4)), " "); got != c.withoutUs {
			t.Errorf("%q at %d without user symbols: %q, want %q", c.text, c.level, got, c.withoutUs)
		}
	}
	// With the cldr dictionary off, an entry for a cldr symbol is the
	// user's alone: its replacement at its own level (all).
	if got := spoken("✅ Saved", symbolAll, false); got != "done Saved" {
		t.Errorf("cldr off, at all: %q", got)
	}
	if got := spoken("✅ Saved", symbolSome, false); got != "Saved" {
		t.Errorf("cldr off, at some: %q", got)
	}
	// A run shorter than the threshold: each symbol on its own, the user's
	// included.
	if got := strings.Join(strings.Fields(processUserSymbols("##", symbolNone, true, 4, u)), " "); got != "number number" {
		t.Errorf("## at none: %q", got)
	}

	// In NVDA's speech: the entries for its language ("en" for its own
	// English); another locale's don't apply to it.
	set := preset.NVDADefaults()
	set.UserSymbols = map[string][]preset.NVDAUserSymbol{"en": entries, "de": {{Symbol: "&", Replacement: "UND"}}}
	items := []preset.Announcement{{Text: "Q&A #1 @home", NVDA: true}, {Text: "Q&A #1 @home", VoiceOver: true}}
	got := speakSymbolsDicts(nil, nil, set.UserSymbols, true, items, symbolSome, false, true, 4)
	want := []preset.Announcement{{Text: "Q and A number 1 at sign home", NVDA: true}, {Text: "Q&A #1 @home", VoiceOver: true}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("speakSymbolsDicts = %+v, want %+v", got, want)
	}
	// Spelling: a replacement of the user's names the character.
	for ch, want := range map[string]string{"@": "at sign", "#": "number", "ʘ": "bullseye", "&": "and", "$": "dollar"} {
		if got := spellName(nil, &set, ch); got != want {
			t.Errorf("spellName(%q) = %q, want %q", ch, got, want)
		}
	}
	if got := spellName(nil, nil, "@"); got != "at" {
		t.Errorf("spellName(@) with NVDA's defaults = %q", got)
	}
	// A list marker: the user's replacement names it too.
	bullet := preset.NVDADefaults()
	bullet.UserSymbols = map[string][]preset.NVDAUserSymbol{"en": {{Symbol: "•", Replacement: "blob"}}}
	if got := symbolName(nil, &bullet, "•"); got != "blob" {
		t.Errorf("symbolName(•) = %q, want blob", got)
	}
	if got := symbolName(nil, nil, "•"); got != "bullet" {
		t.Errorf("symbolName(•) with NVDA's defaults = %q", got)
	}
}

// The symbol list NVDA's symbol pronunciation dialog shows for its own
// English: the complex symbols, then the user's, symbols.dic's and cldr.dic's,
// each where its first source has it; and what its OK makes of the user's
// entries (deleteSymbol, updateSymbol).
func TestUserSymbolsList(t *testing.T) {
	// symbols.dic's order has every symbol the simulation names.
	order := map[string]bool{}
	for _, id := range nvdaSymbolOrder {
		if order[id] {
			t.Errorf("%q twice in nvdaSymbolOrder", id)
		}
		order[id] = true
		if _, ok := englishSymbol(id, false); !ok {
			t.Errorf("nvdaSymbolOrder's %q isn't a symbol", id)
		}
	}
	for id := range nvdaSymbols {
		if !order[id] {
			t.Errorf("%q isn't in nvdaSymbolOrder", id)
		}
	}
	for _, m := range multiSymbols {
		if !order[m.text] {
			t.Errorf("%q isn't in nvdaSymbolOrder", m.text)
		}
	}

	entries := []preset.NVDAUserSymbol{{Symbol: "@", Replacement: "at sign"}, {Symbol: "ʘ", Replacement: "bullseye"}, {Symbol: "¶¶"}}
	list := englishSymbolList(entries, true)
	ids := make([]string, 0, len(list))
	for _, s := range list {
		ids = append(ids, s.Identifier)
	}
	wantStart := []string{". sentence ending", "! sentence ending", "? sentence ending", "; phrase ending", ": phrase ending",
		"multiple .", "decimal point", "in-word '", "negative number", "@", "ʘ", "\x00", "\t"}
	if !slices.Equal(ids[:len(wantStart)], wantStart) {
		t.Errorf("list starts %q, want %q", ids[:len(wantStart)], wantStart)
	}
	if slices.Contains(ids, "¶¶") || len(ids) != len(slices.Compact(slices.Clone(ids))) {
		t.Error("a symbol without a replacement listed, or a symbol twice")
	}
	if !slices.Contains(ids, "✅") || !slices.Contains(ids, "⣿") {
		t.Error("cldr.dic's or the braille patterns missing")
	}
	byID := map[string]nvdalocale.Symbol{}
	for _, s := range list {
		byID[s.Identifier] = s
	}
	if s := byID["\x00"]; s.DisplayName != "null" || s.Level != nvdalocale.SymbolChar {
		t.Errorf("\\0: %+v", s)
	}
	if s := byID["@"]; s.Replacement != "at sign" || s.Level != nvdalocale.SymbolSome || !s.Builtin {
		t.Errorf("@: %+v", s)
	}
	if s := byID["ʘ"]; s.Builtin || s.Level != nvdalocale.SymbolAll || s.Preserve != nvdalocale.PreserveNever {
		t.Errorf("ʘ: %+v", s)
	}
	if s := byID["decimal point"]; !s.Complex || s.Replacement != "" || s.Preserve != nvdalocale.PreserveAlways {
		t.Errorf("decimal point: %+v", s)
	}
	if got := len(englishSymbolList(nil, false)); got != 9+len(nvdaSymbolOrder) {
		t.Errorf("without cldr: %d symbols, want %d", got, 9+len(nvdaSymbolOrder))
	}

	// OK: removals, then the fields that differ from the computed symbol
	// (all of them for one added), a new entry last; a field the user set
	// stays set; a symbol with an empty replacement is left alone.
	edited := func(id string, f func(*nvdalocale.Symbol)) nvdalocale.Symbol {
		s, ok := byID[id]
		if !ok {
			s = nvdalocale.Symbol{Identifier: id, DisplayName: id, Level: nvdalocale.SymbolAll}
		}
		f(&s)
		return s
	}
	got := userSymbolUpdate(entries, byID, []string{"ʘ"}, []nvdalocale.Symbol{
		edited("@", func(s *nvdalocale.Symbol) { s.Level = nvdalocale.SymbolNone }),
		edited("#", func(s *nvdalocale.Symbol) {}),
		edited("&", func(s *nvdalocale.Symbol) { s.Replacement = "" }),
		edited("(", func(s *nvdalocale.Symbol) { s.Preserve = nvdalocale.PreserveNorep }),
		edited("ʬ", func(s *nvdalocale.Symbol) { s.Replacement = "bilabial click" }),
		edited("ʭ", func(s *nvdalocale.Symbol) {}),
	})
	want := []preset.NVDAUserSymbol{
		{Symbol: "@", Replacement: "at sign", Level: preset.NVDASymbolNone},
		{Symbol: "¶¶"},
		{Symbol: "(", Preserve: preset.NVDAPreserveNorep},
		{Symbol: "ʬ", Replacement: "bilabial click", Level: preset.NVDASymbolAll, Preserve: preset.NVDAPreserveNever},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("userSymbolUpdate = %+v, want %+v", got, want)
	}
}
