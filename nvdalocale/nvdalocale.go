// Package nvdalocale words the simulated NVDA in one of NVDA's locales, from
// NVDA's own files for it, which the caller hands over: its message catalogue
// (nvda.po), its speech symbols (symbols.dic) and its character descriptions
// (characterDescriptions.dic). This package holds no NVDA text of its own;
// github.com/agenticcliorchestra/aclio-go-browser-nvda-locales (GPL-2, as
// NVDA) has every locale's files:
//
//	de, _ := nvdalocales.Get("de")
//	en, _ := nvdalocales.Get("en")
//	loc, err := nvdalocale.Load(nvdalocale.Files(de), nvdalocale.Files(en))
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
// that has it; symbols are the first non-English locale's that has any,
// over English's; a character is described by the first that describes it.
func Load(files ...Files) (*Locale, error) {
	if len(files) == 0 {
		return nil, errors.New("nvdalocale: no files")
	}
	l := &Locale{code: files[0].Code}
	var english, local []byte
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
			english = f.Symbols
		case local == nil && len(f.Symbols) > 0:
			local = f.Symbols
		}
	}
	if english == nil {
		return nil, errors.New(`nvdalocale: no English ("en") symbols: NVDA's base`)
	}
	sp, err := newSymbolProcessor(local, english)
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
