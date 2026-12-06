// Package nvdalocale words the simulated NVDA in one of NVDA's locales, from
// NVDA's own files for it, which the caller hands over: its message catalogue
// (nvda.po), its speech symbols (symbols.dic), its Unicode CLDR symbols
// (cldr.dic, emoji and other characters by name, from NVDA's nvda-cldr) and
// its character descriptions (characterDescriptions.dic). This package holds
// no NVDA text of its own;
// github.com/agenticcliorchestra/aclio-go-browser-nvda-locales (GPL-2, as
// NVDA) has every locale's files but cldr.dic:
//
//	de, _ := nvdalocales.Get("de")
//	en, _ := nvdalocales.Get("en")
//	loc, err := nvdalocale.Load(
//		nvdalocale.Files{Code: de.Code, Messages: de.Messages, Symbols: de.Symbols, CharacterDescriptions: de.CharacterDescriptions},
//		nvdalocale.Files{Code: en.Code, Symbols: en.Symbols, CharacterDescriptions: en.CharacterDescriptions},
//	)
//
// A nil *Locale is NVDA's own English, which every function here takes as
// is.
package nvdalocale

import (
	"errors"
	"fmt"
)

// Files are one of NVDA's locales' files, as NVDA ships them; a file the
// locale doesn't have is nil.
type Files struct {
	// Code is NVDA's code for the locale ("de", "pt_BR", "en").
	Code                  string
	Messages              []byte // nvda.po
	Symbols               []byte // symbols.dic
	CharacterDescriptions []byte // characterDescriptions.dic
	// CLDR is cldr.dic, NVDA's "Unicode Consortium data (including
	// emoji)" symbol dictionary, on by default (speech.symbolDictionaries):
	// the CLDR annotations' names, emoji's included ("✅" "check mark
	// button"), each at level none in English's and inheriting English's
	// level in the others'. Unicode-licensed, not NVDA's GPL text.
	CLDR []byte
}

// Locale is NVDA's wording in a locale, loaded with Load.
type Locale struct {
	code string
	// catalogues are the message catalogues, most specific first.
	catalogues []catalogue
	symbols    *symbolProcessor
	// descriptions are the character descriptions, most specific first,
	// English last.
	descriptions []map[string][]string
}

// Load loads a locale from its files and the ones NVDA falls back to, in
// NVDA's order: the locale ("de_CH"), its language ("de") if NVDA has it,
// and English ("en") last, whose symbols and character descriptions are the
// base the others add to. A message is translated by the first catalogue
// that has it; a character is described by the first that describes it.
// Symbols are SpeechSymbolProcessor's: the first non-English locale's that
// has any (its symbols.dic or its cldr.dic), then English's, each locale's
// symbols.dic over its cldr.dic, a symbol's field from the first that sets
// it.
func Load(files ...Files) (*Locale, error) {
	if len(files) == 0 {
		return nil, errors.New("nvdalocale: no files")
	}
	l := &Locale{code: files[0].Code}
	var english, local *Files
	for _, f := range files {
		if len(f.Messages) > 0 {
			c, err := parseCatalogue(f.Messages)
			if err != nil {
				return nil, fmt.Errorf("nvdalocale: %s's nvda.po: %w", f.Code, err)
			}
			l.catalogues = append(l.catalogues, c)
		}
		if len(f.CharacterDescriptions) > 0 {
			l.descriptions = append(l.descriptions, parseDescriptions(f.CharacterDescriptions))
		}
		switch {
		case f.Code == "en":
			english = &f
		case local == nil && (len(f.Symbols) > 0 || len(f.CLDR) > 0):
			local = &f
		}
	}
	if english == nil || english.Symbols == nil {
		return nil, errors.New(`nvdalocale: no English ("en") symbols: NVDA's base`)
	}
	// NVDA's built-in sources, reversed (_getSpeechSymbolsForLocale's
	// builtinSlice): symbols.dic, then cldr.dic; the locale's, then English's.
	var sources []symbolSource
	for _, f := range []*Files{local, english} {
		if f == nil {
			continue
		}
		sources = append(sources, symbolSource{f.Symbols, true}, symbolSource{f.CLDR, false})
	}
	sp, err := newSymbolProcessor(sources...)
	if err != nil {
		return nil, fmt.Errorf("nvdalocale: %s's symbols: %w", l.code, err)
	}
	l.symbols = sp
	return l, nil
}

// Code is the locale's code, "en" for nil (NVDA's own English).
func Code(l *Locale) string {
	if l == nil {
		return "en"
	}
	return l.code
}
