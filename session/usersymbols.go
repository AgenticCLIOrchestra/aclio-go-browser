package session

import (
	"slices"
	"sort"
	"strings"

	"github.com/agenticcliorchestra/aclio-go-browser/nvdalocale"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// NVDA's user symbol pronunciations (NVDASettings.UserSymbols, its
// symbols-<locale>.dic user files): SpeechSymbolProcessor's first source,
// ahead of the locale's symbols.dic and cldr.dic and English's, so each
// field an entry sets wins, field by field, and a field it leaves out is
// the built-in symbol's. A symbol only the user has is new (a character
// joins the character set, so its runs are counted too), and is dropped
// without a replacement. The entries of a locale apply to its processor
// alone (nvdalocale.SymbolsLocale: "en" for NVDA's own English), in all of
// NVDA's speech: what speakSymbols processes and what spellName names (a
// spelled or typed character, review_currentSymbol). VoiceOver's
// punctuation (voiceover_punctuation.go) doesn't read them.

// userSymbolLevels and userSymbolPreserves are the entries' levels and
// preserves as the processing has them.
var (
	userSymbolLevels = map[preset.NVDASymbolLevel]symbolLevel{preset.NVDASymbolNone: symbolNone, preset.NVDASymbolSome: symbolSome,
		preset.NVDASymbolMost: symbolMost, preset.NVDASymbolAll: symbolAll, preset.NVDASymbolChar: symbolChar}
	userSymbolPreserves = map[preset.NVDASymbolPreserve]symbolPreserve{preset.NVDAPreserveNever: preserveNever,
		preset.NVDAPreserveAlways: preserveAlways, preset.NVDAPreserveNorep: preserveNorep}
)

// userSymbolsFor are set's user symbols for the processor of locale loc
// (nil: NVDA's own English); nil for none.
func userSymbolsFor(set *preset.NVDASettings, loc *nvdalocale.Locale) []preset.NVDAUserSymbol {
	if set == nil {
		return nil
	}
	return set.UserSymbols[nvdalocale.SymbolsLocale(loc)]
}

// localeUserSymbols are entries as nvdalocale takes them.
func localeUserSymbols(entries []preset.NVDAUserSymbol) []nvdalocale.UserSymbol {
	out := make([]nvdalocale.UserSymbol, 0, len(entries))
	for _, e := range entries {
		out = append(out, nvdalocale.UserSymbol{Identifier: e.Symbol, Replacement: e.Replacement, Level: string(e.Level), Preserve: string(e.Preserve)})
	}
	return out
}

// withUserSymbols is loc (a locale NVDA processes symbols with, nil for its
// own English) with its user symbols in user (NVDASettings.UserSymbols)
// ahead of its built-in ones; nil stays nil (englishUserSymbols applies
// them).
func withUserSymbols(loc *nvdalocale.Locale, user map[string][]preset.NVDAUserSymbol) *nvdalocale.Locale {
	if loc == nil || len(user) == 0 {
		return loc
	}
	return nvdalocale.WithUserSymbols(loc, localeUserSymbols(user[nvdalocale.SymbolsLocale(loc)]))
}

// userSymbols are NVDA's own English's user symbols as processSymbols
// applies them: the entries by symbol, and the symbols they alone name
// (with a replacement), the characters and the longer ones by their first
// character, longest first.
type userSymbols struct {
	byID  map[string]preset.NVDAUserSymbol
	chars map[rune]speechSymbol
	multi map[rune][]multiSymbol
}

// englishUserSymbols are entries over NVDA's English symbols, cldr.dic's
// too with cldr; nil for none.
func englishUserSymbols(entries []preset.NVDAUserSymbol, cldr bool) *userSymbols {
	if len(entries) == 0 {
		return nil
	}
	u := &userSymbols{byID: map[string]preset.NVDAUserSymbol{}, chars: map[rune]speechSymbol{}, multi: map[rune][]multiSymbol{}}
	for _, e := range entries {
		if e.Symbol != "" {
			u.byID[e.Symbol] = e
		}
	}
	for id, e := range u.byID {
		if _, ok := englishSymbol(id, cldr); ok || e.Replacement == "" {
			continue // a built-in symbol, or one dropped (no replacement)
		}
		s := userOverlay(u, id, speechSymbol{level: symbolAll, preserve: preserveNever})
		rs := []rune(id)
		if len(rs) == 1 {
			u.chars[rs[0]] = s
			continue
		}
		u.multi[rs[0]] = append(u.multi[rs[0]], multiSymbol{rs, s})
	}
	for _, l := range u.multi {
		sort.Slice(l, func(i, j int) bool {
			if len(l[i].text) != len(l[j].text) {
				return len(l[i].text) > len(l[j].text)
			}
			return string(l[i].text) < string(l[j].text)
		})
	}
	return u
}

// userOverlay is base, symbol id's fields as the built-in sources give them,
// with those its entry sets.
func userOverlay(u *userSymbols, id string, base speechSymbol) speechSymbol {
	if u == nil {
		return base
	}
	e, ok := u.byID[id]
	if !ok {
		return base
	}
	if e.Replacement != "" {
		base.replacement = e.Replacement
	}
	if l, ok := userSymbolLevels[e.Level]; ok {
		base.level = l
	}
	if p, ok := userSymbolPreserves[e.Preserve]; ok {
		base.preserve = p
	}
	return base
}

// userComplexSymbol is complex symbol c with its entry's fields; a replacement of
// the user's takes _replaceGroups' escapes (English's complex symbols have
// no groups of their own: "\\" is a backslash, a group reference nothing).
func userComplexSymbol(u *userSymbols, c complexSymbol) speechSymbol {
	s := userOverlay(u, c.id, c.sym)
	if s.replacement != c.sym.replacement && strings.Contains(s.replacement, `\`) {
		var b strings.Builder
		for i := 0; i < len(s.replacement); i++ {
			if s.replacement[i] != '\\' || i+1 == len(s.replacement) {
				b.WriteByte(s.replacement[i])
				continue
			}
			i++
			if s.replacement[i] == '\\' {
				b.WriteByte('\\')
			}
		}
		s.replacement = b.String()
	}
	return s
}

// userSingleSymbol is the symbol r is (singleSymbol), with its entry's fields, or one
// the user alone names.
func userSingleSymbol(u *userSymbols, r rune, cldr bool) (speechSymbol, bool) {
	if s, ok := singleSymbol(r, cldr); ok {
		return userOverlay(u, string(r), s), true
	}
	if u == nil {
		return speechSymbol{}, false
	}
	s, ok := u.chars[r]
	return s, ok
}

// userMatchMulti is the symbol of more than one character at rs[i]
// (matchMulti), or one the user alone names, the longer first, with its
// entry's fields.
func userMatchMulti(u *userSymbols, rs []rune, i int, cldr bool) (multiSymbol, bool) {
	m, ok := matchMulti(rs, i, cldr)
	if ok {
		m.sym = userOverlay(u, string(m.text), m.sym)
	}
	if u == nil {
		return m, ok
	}
next:
	for _, um := range u.multi[rs[i]] {
		if i+len(um.text) > len(rs) || (ok && len(um.text) <= len(m.text)) {
			continue
		}
		for k, r := range um.text {
			if rs[i+k] != r {
				continue next
			}
		}
		return um, true
	}
	return m, ok
}

// englishSymbol is NVDA's English symbol id as its built-in sources give it
// (symbols.dic's, then cldr.dic's with cldr): a complex symbol by its
// identifier, a character or a longer symbol.
func englishSymbol(id string, cldr bool) (speechSymbol, bool) {
	for _, c := range complexSymbols {
		if c.id == id {
			return c.sym, true
		}
	}
	if rs := []rune(id); len(rs) == 1 {
		return singleSymbol(rs[0], cldr)
	}
	for _, m := range multiSymbols {
		if m.text == id {
			return m.sym, true
		}
	}
	if s, ok := cldrSymbols[id]; ok && cldr {
		return s, true
	}
	return speechSymbol{}, false
}

// englishSymbolList are NVDA's own English's symbols as its processor
// computes them with entries (the user's), in its order (computedSymbols):
// the complex symbols, then the user's symbols, symbols.dic's and, with
// cldr, cldr.dic's, each where its first source has it; a symbol of the
// user's alone without a replacement is dropped.
func englishSymbolList(entries []preset.NVDAUserSymbol, cldr bool) []nvdalocale.Symbol {
	u := englishUserSymbols(entries, cldr)
	var out []nvdalocale.Symbol
	seen := map[string]bool{}
	add := func(id string, s speechSymbol, complex, builtin bool) {
		seen[id] = true
		name, ok := nvdaSymbolDisplayNames[id]
		if !ok {
			name = id
		}
		out = append(out, nvdalocale.Symbol{Identifier: id, DisplayName: name, Replacement: s.replacement,
			Level: int(s.level), Preserve: int(s.preserve), Complex: complex, Builtin: builtin})
	}
	for _, c := range complexSymbols {
		add(c.id, userOverlay(u, c.id, c.sym), true, true)
	}
	for _, e := range entries {
		if seen[e.Symbol] || e.Symbol == "" {
			continue
		}
		if s, ok := englishSymbol(e.Symbol, cldr); ok {
			add(e.Symbol, userOverlay(u, e.Symbol, s), false, true)
		} else if e.Replacement != "" {
			add(e.Symbol, userOverlay(u, e.Symbol, speechSymbol{level: symbolAll, preserve: preserveNever}), false, false)
		}
	}
	ids := nvdaSymbolOrder
	if cldr {
		ids = append(slices.Clone(ids), cldrOrder...)
	}
	for _, id := range ids {
		if seen[id] {
			continue
		}
		if s, ok := englishSymbol(id, cldr); ok {
			add(id, s, false, true)
		}
	}
	return out
}

// symbolList is the symbols of the processor for loc (nil: NVDA's own
// English) under set, with set's user symbols for it, as NVDA's symbol
// pronunciation dialog lists them.
func symbolList(loc *nvdalocale.Locale, set *preset.NVDASettings) []nvdalocale.Symbol {
	loc = symbolLocale(loc, set)
	if loc == nil {
		return englishSymbolList(userSymbolsFor(set, nil), cldrOn(set))
	}
	var user map[string][]preset.NVDAUserSymbol
	if set != nil {
		user = set.UserSymbols
	}
	return nvdalocale.Symbols(withUserSymbols(loc, user))
}

// userSymbolName is the replacement set's user symbols give character t
// for NVDA's own English (processSpeechSymbol's computed replacement), if
// one does.
func userSymbolName(set *preset.NVDASettings, t string) (string, bool) {
	for _, e := range userSymbolsFor(set, nil) {
		if e.Symbol == t && e.Replacement != "" {
			return e.Replacement, true
		}
	}
	return "", false
}

// userSymbolUpdate is SpeechSymbolProcessor's deleteSymbol and updateSymbol
// as the symbol pronunciation dialog's OK runs them on user (the
// processor's user symbols, in their file's order): each of removed taken
// out, then each of edited with a replacement compared to the symbol as the
// processor computed it (computed, by identifier; none for one added), the
// fields that differ (all of them for one added) set in its entry, which is
// put last when new. A field an entry sets that the user left as computed
// stays set.
func userSymbolUpdate(user []preset.NVDAUserSymbol, computed map[string]nvdalocale.Symbol, removed []string, edited []nvdalocale.Symbol) []preset.NVDAUserSymbol {
	out := slices.Clone(user)
	for _, id := range removed {
		out = slices.DeleteFunc(out, func(e preset.NVDAUserSymbol) bool { return e.Symbol == id })
	}
	for _, s := range edited {
		if s.Replacement == "" {
			continue
		}
		old, had := computed[s.Identifier]
		i := slices.IndexFunc(out, func(e preset.NVDAUserSymbol) bool { return e.Symbol == s.Identifier })
		e := preset.NVDAUserSymbol{Symbol: s.Identifier}
		if i >= 0 {
			e = out[i]
		}
		changed := !had
		if !had || s.Replacement != old.Replacement {
			e.Replacement, changed = s.Replacement, true
		}
		if !had || s.Level != old.Level {
			e.Level, changed = presetSymbolLevel(s.Level), true
		}
		if !had || s.Preserve != old.Preserve {
			e.Preserve, changed = presetSymbolPreserve(s.Preserve), true
		}
		if !changed {
			continue
		}
		if i >= 0 {
			out[i] = e
		} else {
			out = append(out, e)
		}
	}
	return out
}

// presetSymbolLevel and presetSymbolPreserve are a level and a preserve
// (nvdalocale's) as an entry has them.
func presetSymbolLevel(l int) preset.NVDASymbolLevel {
	for k, v := range userSymbolLevels {
		if int(v) == l {
			return k
		}
	}
	return preset.NVDASymbolAll
}

func presetSymbolPreserve(p int) preset.NVDASymbolPreserve {
	for k, v := range userSymbolPreserves {
		if int(v) == p {
			return k
		}
	}
	return preset.NVDAPreserveNever
}
