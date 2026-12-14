package nvdalocale

import (
	"strings"
	"sync"
)

// UserSymbol is an entry of NVDA's user symbols file for a locale
// (symbols-<locale>.dic in its configuration directory, which
// SpeechSymbolProcessor puts ahead of the locale's built-in symbols): the
// symbol's identifier and the fields it sets, symbols.dic's names for its
// level ("none", "some", "most", "all", "char") and preserve ("never",
// "always", "norep"); a field left "" ("-" in the file) is the built-in
// symbol's.
type UserSymbol struct {
	Identifier, Replacement, Level, Preserve string
}

// Symbol is one of a locale's symbols as its processor computed it
// (computedSymbols), as NVDA's symbol pronunciation dialog lists it: its
// identifier, display name (the identifier, unless symbols.dic names it:
// "null", "no-break space"), replacement, level (SymbolNone, …, SymbolChar)
// and preserve (PreserveNever, PreserveAlways, PreserveNorep), whether
// it is a complex symbol, and whether a built-in source has it (isBuiltin:
// a user's symbol alone can be removed).
type Symbol struct {
	Identifier, DisplayName, Replacement string
	Level, Preserve                      int
	Complex, Builtin                     bool
}

// userLocales is a locale's locale with user symbols for the last entries
// asked for (NVDA keeps one processor per locale and drops it when the
// dialog's OK changes the file), so editing symbols does not pile them up.
type userLocales struct {
	mu  sync.Mutex
	key string
	loc *Locale
}

// SymbolsLocale is NVDA's code for the locale of l's symbol processor
// (SpeechSymbolProcessor.locale), whose user symbols file applies to it:
// the first of l's locales that has symbols of its own ("de" for a "de_CH"
// with no symbols), "en" for one with none and for nil (NVDA's own
// English).
func SymbolsLocale(l *Locale) string {
	if l == nil || l.symbolsCode == "" {
		return "en"
	}
	return l.symbolsCode
}

// WithUserSymbols is l with user's symbols (its processor's locale's user
// symbols file, SymbolsLocale) merged ahead of its built-in ones, as
// SpeechSymbolProcessor's first source: a field an entry sets wins over
// theirs, one it leaves out is theirs; a symbol of the user's alone is a
// new one (a character joins the ones repeated runs are counted of), which
// without a replacement is dropped. Its messages and character
// descriptions are l's, and WithoutCLDR of it keeps the user's symbols. nil
// (NVDA's own English, which the caller processes) is nil; no entries, l
// itself. An entry with an unknown level or preserve is left out, as
// SpeechSymbols.load skips its line.
func WithUserSymbols(l *Locale, user []UserSymbol) *Locale {
	if l == nil || l.symbols == nil {
		return l
	}
	if l.base != nil {
		l = l.base
	}
	if len(user) == 0 || l.users == nil {
		return l
	}
	var key strings.Builder
	for _, u := range user {
		key.WriteString(u.Identifier + "\x00" + u.Replacement + "\x00" + u.Level + "\x00" + u.Preserve + "\x01")
	}
	l.users.mu.Lock()
	defer l.users.mu.Unlock()
	if u := l.users.loc; u != nil && l.users.key == key.String() {
		return u
	}
	f := userSymbolFile(user)
	sp, err := newSymbolProcessor(&f, l.symbolSources...)
	if err != nil {
		return l
	}
	u := &Locale{code: l.code, catalogues: l.catalogues, symbols: sp, descriptions: l.descriptions,
		symbolsCode: l.symbolsCode, symbolSources: l.symbolSources, base: l}
	if l.noCLDR != nil {
		u.noCLDR = WithUserSymbols(l.noCLDR, user)
	}
	l.users.key, l.users.loc = key.String(), u
	return u
}

// userSymbolFile is user as a user symbols file (allowComplexSymbols off:
// its symbols: section alone), in its order; an identifier given twice
// keeps its first place and its last fields, as the file's dictionary does.
func userSymbolFile(user []UserSymbol) symbolFile {
	f := symbolFile{complex: map[string]string{}, symbols: map[string]speechSymbol{}}
	for _, u := range user {
		if u.Identifier == "" {
			continue
		}
		s := speechSymbol{identifier: u.Identifier}
		if u.Replacement != "" {
			s.replacement, s.hasReplacement = u.Replacement, true
		}
		if u.Level != "" {
			v, ok := levelNames[u.Level]
			if !ok {
				continue
			}
			s.level, s.hasLevel = v, true
		}
		if u.Preserve != "" {
			v, ok := preserveNames[u.Preserve]
			if !ok {
				continue
			}
			s.preserve, s.hasPreserve = v, true
		}
		if _, dup := f.symbols[u.Identifier]; !dup {
			f.ids = append(f.ids, u.Identifier)
		}
		f.symbols[u.Identifier] = s
	}
	return f
}

// Symbols are l's symbols as its processor computed them, in its order
// (the complex symbols first, then each as its first source has it: the
// user's, the locale's symbols.dic, its cldr.dic, English's); nil for nil
// (NVDA's own English, which the caller lists).
func Symbols(l *Locale) []Symbol {
	if l == nil || l.symbols == nil {
		return nil
	}
	p := l.symbols
	out := make([]Symbol, 0, len(p.order))
	for _, id := range p.order {
		s := p.symbols[id]
		out = append(out, Symbol{Identifier: id, DisplayName: s.displayName, Replacement: s.replacement,
			Level: s.level, Preserve: s.preserve, Complex: s.pattern != "", Builtin: p.builtin[id]})
	}
	return out
}
