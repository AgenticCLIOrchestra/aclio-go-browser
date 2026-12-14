package preset

import (
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"
)

// NVDA's user symbol pronunciations (characterProcessing): for each locale
// its user symbols file (symbols-<locale>.dic in NVDA's configuration
// directory), which SpeechSymbolProcessor puts first among its sources
// (sources.append(self.userSymbols)), ahead of the locale's symbols.dic and
// cldr.dic and English's. Each field an entry sets wins over the built-in
// symbol's; a field it leaves out ("-" in the file) is the built-in one's,
// so an entry can change only the level of "#" and keep "number". A symbol
// no source names gets a level of all and preserve never by default, and is
// dropped without a replacement. NVDA's Punctuation/symbol pronunciation
// dialog (SpeechSymbolsDialog) edits them, writing the file as its OK is
// pressed (userSymbols.save()): they are not nvda.ini, so NVDA+Control+C
// doesn't save them and NVDA+Control+R (factory defaults too) doesn't
// revert them.

// NVDASymbolChar is a symbol's level "character" (SymbolLevel.CHAR, "char"
// in symbols.dic): the symbol is spoken only when spelled. It is a level
// for NVDAUserSymbol, not for NVDASettings.SymbolLevel.
const NVDASymbolChar NVDASymbolLevel = "char"

// NVDASymbolPreserve is when a symbol itself is sent to the synthesizer
// (characterProcessing's SYMPRES_*, by symbols.dic's names): the symbol
// pronunciation dialog's "Send actual symbol to synthesizer".
type NVDASymbolPreserve string

const (
	NVDAPreserveNever  NVDASymbolPreserve = "never"  // "never"
	NVDAPreserveAlways NVDASymbolPreserve = "always" // "always"
	// NVDAPreserveNorep keeps the symbol only when the symbol level is
	// below its own, so it isn't replaced ("only below symbol's level").
	NVDAPreserveNorep NVDASymbolPreserve = "norep"
)

// NVDAUserSymbol is an entry of NVDA's user symbols file (a SpeechSymbol of
// its userSymbols): the symbol it is for (its identifier: a character, a
// longer text, or a complex symbol's identifier, "! sentence ending") and
// the fields it sets, each left out ("" here, "-" in the file) to take the
// built-in symbol's.
type NVDAUserSymbol struct {
	Symbol string
	// Replacement is what NVDA says for the symbol; "" leaves the built-in
	// one (the dialog never saves an empty replacement).
	Replacement string
	// Level is the symbol level from which it is said: none, some, most,
	// all or char (NVDASymbolChar); "" leaves the built-in one.
	Level NVDASymbolLevel
	// Preserve is when the symbol itself is kept in the text; "" leaves
	// the built-in one.
	Preserve NVDASymbolPreserve
}

// NVDASymbolLevels are a symbol's levels, in the symbol pronunciation
// dialog's order (SPEECH_SYMBOL_LEVELS).
var NVDASymbolLevels = []NVDASymbolLevel{NVDASymbolNone, NVDASymbolSome, NVDASymbolMost, NVDASymbolAll, NVDASymbolChar}

// NVDASymbolPreserves are the preserve modes, in the dialog's order
// (SPEECH_SYMBOL_PRESERVES).
var NVDASymbolPreserves = []NVDASymbolPreserve{NVDAPreserveNever, NVDAPreserveAlways, NVDAPreserveNorep}

// validateNVDAUserSymbols refuses what NVDA's user symbols file can't hold:
// a locale or a symbol that is empty, a symbol twice in a locale (the file's
// symbols are a dictionary), a line break or a tab in a symbol (but as its
// first character, which the file escapes: "\t") or in a replacement (the
// file's separators), and an unknown level or preserve.
func validateNVDAUserSymbols(s NVDASettings) []error {
	var errs []error
	locales := make([]string, 0, len(s.UserSymbols))
	for l := range s.UserSymbols {
		locales = append(locales, l)
	}
	slices.Sort(locales)
	for _, l := range locales {
		if l == "" || strings.ContainsAny(l, " \t\r\n/\\.") {
			errs = append(errs, fmt.Errorf("NVDASettings.UserSymbols: %q isn't a locale (NVDA's code for it: \"en\", \"de\", \"pt_BR\")", l))
			continue
		}
		seen := map[string]bool{}
		for i, e := range s.UserSymbols[l] {
			field := fmt.Sprintf("NVDASettings.UserSymbols[%q][%d]", l, i)
			switch {
			case e.Symbol == "":
				errs = append(errs, fmt.Errorf("%s: no symbol", field))
				continue
			case seen[e.Symbol]:
				errs = append(errs, fmt.Errorf("%s: symbol %q is already present", field, e.Symbol))
				continue
			}
			seen[e.Symbol] = true
			_, n := utf8.DecodeRuneInString(e.Symbol)
			if strings.ContainsAny(e.Symbol[n:], "\t\r\n") {
				errs = append(errs, fmt.Errorf("%s: symbol %q has a tab or a line break after its first character", field, e.Symbol))
			}
			if strings.ContainsAny(e.Replacement, "\t\r\n") {
				errs = append(errs, fmt.Errorf("%s: replacement %q has a tab or a line break", field, e.Replacement))
			}
			if e.Level != "" && !slices.Contains(NVDASymbolLevels, e.Level) {
				errs = append(errs, fmt.Errorf("%s: unknown level %q (none, some, most, all or char, or \"\" for the built-in one)", field, e.Level))
			}
			if e.Preserve != "" && !slices.Contains(NVDASymbolPreserves, e.Preserve) {
				errs = append(errs, fmt.Errorf("%s: unknown preserve %q (never, always or norep, or \"\" for the built-in one)", field, e.Preserve))
			}
		}
	}
	return errs
}
