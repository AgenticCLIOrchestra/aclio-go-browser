package preset

import (
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/agenticcliorchestra/aclio-go-browser/nvdalocale"
)

// NVDA speaks an object's keyboard shortcut (Chromium's
// IA2/MSAA accKeyboardShortcut, the element's aria-keyshortcuts or
// accesskey) through speech.shortcutKeys.getKeyboardShortcutsSpeech, not as
// raw text: the shortcuts, separated by two spaces, each split into its
// keys, each key of one character named by its symbol whatever the symbol
// level ("Shift+?" is "Shift+question"), the separators kept. Symbol
// processing at the user's level follows as for any speech, so "+" is
// "plus" at the default level.

// nvdaShortcutListSeparator separates the shortcuts of one string
// (getKeyboardShortcutsSpeech's SHORTCUT_KEY_LIST_SEPARATOR).
const nvdaShortcutListSeparator = "  "

// nvdaSequentialShortcut is the head of a sequential shortcut, "Alt, F, L,
// Y 1" (_splitSequentialShortcut's RE_SEQ_SHORTCUT_SPLITTING).
var nvdaSequentialShortcut = regexp.MustCompile(`^([^, ]+)( |, )(.+)`)

// NVDAKeyboardShortcuts is shortcuts (an object's keyboard shortcut string)
// as NVDA speaks it before symbol processing, in loc (nil for NVDA's own
// English; its keys named with s's SetNVDASpeechLocale locale when set)
// under s (nil for NVDA's defaults): getKeyboardShortcutsSpeech.
// "" stays "".
func NVDAKeyboardShortcuts(loc *nvdalocale.Locale, s *NVDASettings, shortcuts string) string {
	if shortcuts == "" {
		return ""
	}
	// _getKeySpeech names a key in speech.getCurrentLanguage(), the
	// voice's language with trustVoiceLanguage on.
	if s != nil && s.speechLocaleSet {
		loc = s.speechLocale
	}
	look := newNVDASymbolNamer(loc, s)
	parts := strings.Split(shortcuts, nvdaShortcutListSeparator)
	for i, p := range parts {
		parts[i] = nvdaKeyboardShortcut(look, p)
	}
	return strings.Join(parts, nvdaShortcutListSeparator)
}

// nvdaKeyboardShortcut is one shortcut as NVDA speaks it
// (_getKeyboardShortcutSpeech): a sequential one ("Alt, F") split on ", "
// and " ", a combination ("Control+S", "NVDA + R") on its "+", each key
// named (nvdaKeySpeech) and the separators kept.
func nvdaKeyboardShortcut(look nvdaSymbolNamer, shortcut string) string {
	var keys, seps []string
	switch {
	case strings.Contains(shortcut, ", "):
		keys, seps = nvdaSplitSequentialShortcut(shortcut)
	case strings.Contains(shortcut, "+") && utf8.RuneCountInString(shortcut) > 1:
		var sep string
		keys, sep = nvdaSplitShortcut(shortcut)
		for range len(keys) - 1 {
			seps = append(seps, sep)
		}
	default:
		return nvdaKeySpeech(look, shortcut)
	}
	var out strings.Builder
	for i, k := range keys[:len(keys)-1] {
		out.WriteString(nvdaKeySpeech(look, k))
		out.WriteString(seps[i])
	}
	out.WriteString(nvdaKeySpeech(look, keys[len(keys)-1]))
	return out.String()
}

// nvdaSplitShortcut splits a combination into its keys and the separator
// between them (_splitShortcut): " + " if it has one, "+" otherwise; a
// trailing "+" ("Ctrl+Shift++") is the last key.
func nvdaSplitShortcut(shortcut string) ([]string, string) {
	sep := "+"
	if strings.Contains(shortcut, " + ") {
		sep = " + "
	}
	if strings.HasSuffix(shortcut, "+") {
		keys := strings.Split(strings.TrimSuffix(shortcut, "+"), sep)
		keys[len(keys)-1] += "+"
		return keys, sep
	}
	return strings.Split(shortcut, sep), sep
}

// nvdaSplitSequentialShortcut splits a sequential shortcut ("Alt, F, L, Y
// 1") into its keys and the separators between them, ", " or " "
// (_splitSequentialShortcut).
func nvdaSplitSequentialShortcut(shortcut string) ([]string, []string) {
	var keys, seps []string
	tail := shortcut
	for {
		m := nvdaSequentialShortcut.FindStringSubmatch(tail)
		if m == nil {
			return append(keys, tail), seps
		}
		keys = append(keys, m[1])
		seps = append(seps, m[2])
		tail = m[3]
	}
}

// nvdaKeySpeech is a key as NVDA speaks it (_getKeySpeech): a name of more
// than one character as it is; one character by its symbol name
// (processSpeechSymbol, whatever the symbol's level), or as it is when it
// has none.
func nvdaKeySpeech(look nvdaSymbolNamer, key string) string {
	if utf8.RuneCountInString(key) > 1 {
		return key
	}
	if name, ok := look(key); ok {
		return name
	}
	return key
}

// nvdaSymbolNamer is a symbol's name, if the processor has one.
type nvdaSymbolNamer func(symbol string) (string, bool)

// NVDALocaleUserSymbols are entries as nvdalocale takes them.
func NVDALocaleUserSymbols(entries []NVDAUserSymbol) []nvdalocale.UserSymbol {
	out := make([]nvdalocale.UserSymbol, 0, len(entries))
	for _, e := range entries {
		out = append(out, nvdalocale.UserSymbol{Identifier: e.Symbol, Replacement: e.Replacement, Level: string(e.Level), Preserve: string(e.Preserve)})
	}
	return out
}

// newNVDASymbolNamer is the symbol names of loc under s, as processSpeechSymbol
// gives them from the symbol processor's computed symbols: the user's
// symbols (s.UserSymbols for the processor's locale) ahead of the built-in
// ones, cldr.dic's among them only with s.CLDRSymbols. The locale and the
// user's entries are worked out once. For NVDA's own English (nil) the
// built-in ones are symbols.dic's single characters (NVDAEnglishSymbols,
// NVDABrailleSymbol); its cldr.dic's, at level none, are named by symbol
// processing anyway.
func newNVDASymbolNamer(loc *nvdalocale.Locale, s *NVDASettings) nvdaSymbolNamer {
	set := settingsOrDefaults(s)
	user := set.UserSymbols[nvdalocale.SymbolsLocale(loc)]
	if loc != nil {
		if !set.CLDRSymbols {
			loc = nvdalocale.WithoutCLDR(loc)
		}
		loc = nvdalocale.WithUserSymbols(loc, NVDALocaleUserSymbols(user))
		return func(symbol string) (string, bool) { return nvdalocale.SymbolName(loc, symbol) }
	}
	return func(symbol string) (string, bool) {
		for _, e := range user {
			if e.Symbol == symbol && e.Replacement != "" {
				return e.Replacement, true
			}
		}
		if name, ok := NVDAEnglishSymbols[symbol]; ok {
			return name, true
		}
		if r, _ := utf8.DecodeRuneInString(symbol); utf8.RuneCountInString(symbol) == 1 {
			if name := NVDABrailleSymbol(r); name != "" {
				return name, true
			}
		}
		return "", false
	}
}
