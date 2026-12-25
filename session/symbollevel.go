package session

import (
	"strconv"
	"strings"
	"unicode"

	"github.com/agenticcliorchestra/aclio-go-browser/nvdalocale"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// NVDA's symbol processing (characterProcessing's SpeechSymbolProcessor, over
// its English symbols.dic): everything NVDA speaks goes through it at the
// symbol level (speech's processText), set with NVDA+P (globalCommands'
// cycleSpeechSymbolLevel): "none", "some" (the default), "most" or "all". A
// symbol at or below the level is spoken by its name ("&" "and", "#"
// "number"); one above it is dropped, unless the symbol is preserved, which
// leaves it in the text (a sentence's full stop, a comma, a bracket), as
// for the synthesiser to pause on. Under symbols.dic, NVDA's English
// cldr.dic names emoji and other characters at every level (see cldr.go).

// symbolLevel is a speech symbol level (characterProcessing.SymbolLevel).
type symbolLevel int

const (
	symbolNone symbolLevel = 0
	symbolSome symbolLevel = 100
	symbolMost symbolLevel = 200
	symbolAll  symbolLevel = 300
	symbolChar symbolLevel = 1000
)

// symbolLevels are the levels NVDA+P cycles through, in order, with their
// names.
var symbolLevels = []struct {
	level symbolLevel
	name  string
}{{symbolNone, "none"}, {symbolSome, "some"}, {symbolMost, "most"}, {symbolAll, "all"}}

// symbolPreserve is when a symbol is kept in the text (SYMPRES_*): never,
// always, or only when the level is below its own (not replaced).
type symbolPreserve int

const (
	preserveNever symbolPreserve = iota
	preserveAlways
	preserveNorep
)

// speechSymbol is a symbol's replacement, level and preserve.
type speechSymbol struct {
	replacement string
	level       symbolLevel
	preserve    symbolPreserve
}

// symbolGroups are the symbols whose level or preserve isn't the default
// (all, never), from symbols.dic; every other symbol nvdaSymbols names, and
// the braille patterns, has the default.
var symbolGroups = []struct {
	level    symbolLevel
	preserve symbolPreserve
	chars    string
}{
	{symbolNone, preserveNever, "\f⁃‣✗⊕⊖⇄⇒☭⨯∖⊍\U0001d4ab\U0001d513℘∁∅⊂⊄⊃⊅⊆⊈⊇⊉⊌≃≄≅≆≈≌≍≭≎≑≚≬≠≡≣≢∼≙≟≤≦≪≥≧≫≶≷≮≯∘∂∇⃗△▭∟∠∥∦⊥⟂‖̂∿∡∢∀∃∄⇏⇐∈∉∊∋∌∍∎∏∐∑√∛∜∝∞∧∨¬∩∪∫∬∭∮∯∰∱∲∳∴∵∶∷∹∺≀≏≐∙∣∤≔≕≺≻⊀⊁¼½¾⅐⅑⅒⅓⅔⅕⅖⅗⅘⅙⅚⅛⅜⅝⅞\U0001d538ℂℑℍℕ\U0001d541ℚℝℜℤℵℶ⌘⌥"},
	{symbolSome, preserveNever, "#%‰&*.．/@¡¿′″‴•■▪◾□◦⇨➔➢❖♣♦◆°µ⁰¹²³⁴⁵⁶⁷⁸⁹⁺⁼⁽⁾ⁿ₀₁₂₃₄₅₆₇₈₉₊₋₌₍₎®™©℠←↑→↓✓✔\U0001f87a†‡♩♪♫+−×⋅∕⁄÷∓±=<>⁻"},
	{symbolSome, preserveNorep, "₹"},
	{symbolMost, preserveNever, "\";؛；[]\\^_`{}|¦~·‚„“”‘’­●○¨¯´¸¶"},
	{symbolMost, preserveAlways, "()-‐–—«»"},
	{symbolMost, preserveNorep, ":："},
	{symbolAll, preserveAlways, ",、،…"},
	{symbolAll, preserveNorep, "$£€¢¥ƒ¤"},
	{symbolChar, preserveNever, "\x00\n\r  ‎‏"},
}

// multiSymbols are symbols.dic's symbols of more than one character
// (multiByFirst has them with cldr.dic's, longest first).
var multiSymbols = []struct {
	text string
	sym  speechSymbol
}{
	{"...", speechSymbol{"dot dot dot", symbolAll, preserveAlways}},
	{"♬ ", speechSymbol{"beamed sixteenth notes", symbolSome, preserveNever}},
}

// symbolRules are the single-character symbols' levels and preserves that
// aren't the default.
var symbolRules = func() map[rune]speechSymbol {
	out := map[rune]speechSymbol{}
	for _, g := range symbolGroups {
		for _, r := range g.chars {
			out[r] = speechSymbol{level: g.level, preserve: g.preserve}
		}
	}
	return out
}()

// singleSymbol is the symbol r is, if any: its name (nvdaSymbols, or a
// braille pattern's), level and preserve; or, for one symbols.dic doesn't
// have, cldr.dic's with cldr.
func singleSymbol(r rune, cldr bool) (speechSymbol, bool) {
	name, ok := nvdaSymbols[string(r)]
	if !ok {
		if name = brailleSymbol(r); name == "" {
			if !cldr {
				return speechSymbol{}, false
			}
			s, ok := cldrSymbols[string(r)]
			return s, ok
		}
	}
	s, ok := symbolRules[r]
	if !ok {
		s = speechSymbol{level: symbolAll, preserve: preserveNever}
	}
	s.replacement = name
	return s, true
}

// complexSymbol is one of symbols.dic's complex symbols: its replacement,
// level and preserve, and whether it matches at rs[i] (and how long).
type complexSymbol struct {
	id    string
	sym   speechSymbol
	match func(rs []rune, i int) int
}

// complexSymbols are symbols.dic's complex symbols, in its order (the first
// that matches wins), their regular expressions (which use lookarounds)
// written out.
var complexSymbols = []complexSymbol{
	{". sentence ending", speechSymbol{"dot", symbolAll, preserveAlways}, sentenceEnding('.')},
	{"! sentence ending", speechSymbol{"bang", symbolAll, preserveAlways}, sentenceEnding('!')},
	{"? sentence ending", speechSymbol{"question", symbolAll, preserveAlways}, sentenceEnding('?')},
	{"; phrase ending", speechSymbol{"semi", symbolMost, preserveAlways}, phraseEnding(';')},
	{": phrase ending", speechSymbol{"colon", symbolMost, preserveAlways}, phraseEnding(':')},
	// multiple .: \.{4,}
	{"multiple .", speechSymbol{"multiple dots", symbolAll, preserveAlways}, func(rs []rune, i int) int {
		n := 0
		for i+n < len(rs) && rs[i+n] == '.' {
			n++
		}
		if n >= 4 {
			return n
		}
		return 0
	}},
	// decimal point: (?<![^\d -])\.(?=\d)
	{"decimal point", speechSymbol{"", symbolNone, preserveAlways}, func(rs []rune, i int) int {
		if rs[i] == '.' && i+1 < len(rs) && unicode.Is(unicode.Nd, rs[i+1]) &&
			(i == 0 || unicode.Is(unicode.Nd, rs[i-1]) || rs[i-1] == ' ' || rs[i-1] == '-') {
			return 1
		}
		return 0
	}},
	// in-word ': (?<=[^\W_])['’]
	{"in-word '", speechSymbol{"tick", symbolAll, preserveNorep}, func(rs []rune, i int) int {
		if (rs[i] == '\'' || rs[i] == '’') && i > 0 && pyWord(rs[i-1]) && rs[i-1] != '_' {
			return 1
		}
		return 0
	}},
	// negative number: (?<!\w)[-−]{1}(?=[$£€¥.]?\d)
	{"negative number", speechSymbol{"minus", symbolNone, preserveNorep}, func(rs []rune, i int) int {
		if rs[i] != '-' && rs[i] != '−' || (i > 0 && pyWord(rs[i-1])) {
			return 0
		}
		j := i + 1
		if j < len(rs) && strings.ContainsRune("$£€¥.", rs[j]) {
			j++
		}
		if j < len(rs) && unicode.Is(unicode.Nd, rs[j]) {
			return 1
		}
		return 0
	}},
}

// sentenceEnding matches c ending a sentence:
// (?<=[^\s c])c(?=["'”’)\s]|$).
func sentenceEnding(c rune) func([]rune, int) int {
	return func(rs []rune, i int) int {
		if rs[i] != c || i == 0 || pySpace(rs[i-1]) || rs[i-1] == c {
			return 0
		}
		if i+1 == len(rs) || strings.ContainsRune("\"'”’)", rs[i+1]) || pySpace(rs[i+1]) {
			return 1
		}
		return 0
	}
}

// phraseEnding matches c ending a phrase: (?<=[^\s c])c(?=\s|$).
func phraseEnding(c rune) func([]rune, int) int {
	return func(rs []rune, i int) int {
		if rs[i] != c || i == 0 || pySpace(rs[i-1]) || rs[i-1] == c {
			return 0
		}
		if i+1 == len(rs) || pySpace(rs[i+1]) {
			return 1
		}
		return 0
	}
}

// pySpace is Python's \s: Unicode white space and the separators U+001C to
// U+001F.
func pySpace(r rune) bool { return unicode.IsSpace(r) || (r >= 0x1c && r <= 0x1f) }

// pyWord is Python's \w: a letter, a number or the underscore.
func pyWord(r rune) bool { return unicode.IsLetter(r) || unicode.IsNumber(r) || r == '_' }

// processSymbols is NVDA's processText for text at level: each symbol it
// finds, scanning from the start (a complex symbol first, then two or more
// spaces ending the text, then a run of two or more of one symbol, then a
// symbol, the multi-character ones first), replaced as
// SpeechSymbolProcessor._regexpRepl does. A run of threshold symbols or more
// (speech.symbolRepeatAnnounceThreshold, NVDASymbolRepeatAnnounceThresholdOf)
// is said as a count ("4 star"); a shorter one, or any with threshold 0, is
// each of its symbols processed on its own, without the text around it (as
// _regexpRepl does it: "Loading..." at some is "Loading dot dot dot", the
// lone dots no sentence ending, nor the "..." symbol). cldr.dic's symbols
// are among them with cldr (NVDASettings.CLDRSymbols).
func processSymbols(text string, level symbolLevel, cldr bool, threshold int) string {
	return processUserSymbols(text, level, cldr, threshold, nil)
}

// processUserSymbols is processSymbols with the user's symbols u (nil for
// none) ahead of the built-in ones, as SpeechSymbolProcessor's first source:
// a symbol's fields its entry sets, and the symbols the user alone names
// (see usersymbols.go).
func processUserSymbols(text string, level symbolLevel, cldr bool, threshold int, u *userSymbols) string {
	rs := []rune(text)
	var out strings.Builder
	replace := func(s speechSymbol, matched string) {
		suffix := " "
		if s.preserve == preserveAlways || (s.preserve == preserveNorep && level < s.level) {
			suffix = matched
		}
		if level >= s.level && s.replacement != "" {
			out.WriteString(" " + s.replacement + suffix)
		} else {
			out.WriteString(suffix)
		}
	}
next:
	for i := 0; i < len(rs); {
		for _, c := range complexSymbols {
			if n := c.match(rs, i); n > 0 {
				replace(userComplexSymbol(u, c), string(rs[i:i+n]))
				i += n
				continue next
			}
		}
		if rs[i] == ' ' { // spaces ending the text (or its last line break) are dropped
			j := i
			for j < len(rs) && rs[j] == ' ' {
				j++
			}
			if j-i >= 2 && (j == len(rs) || (j == len(rs)-1 && rs[j] == '\n')) {
				i = j
				continue
			}
		}
		if s, ok := userSingleSymbol(u, rs[i], cldr); ok {
			n := 1
			for i+n < len(rs) && rs[i+n] == rs[i] {
				n++
			}
			if n >= 2 { // repeated
				switch {
				case threshold == 0 || n < threshold:
					// Each character on its own, without the run's
					// context ("".join(self._regexp.sub(…, char))).
					for _, r := range rs[i : i+n] {
						out.WriteString(processUserSymbols(string(r), level, cldr, threshold, u))
					}
				case level >= s.level:
					out.WriteString("  " + strconv.Itoa(n) + " " + s.replacement + " ")
				case s.preserve == preserveAlways || s.preserve == preserveNorep:
					out.WriteString(string(rs[i : i+n]))
				default:
					out.WriteString(" ")
				}
				i += n
				continue
			}
		}
		if m, ok := userMatchMulti(u, rs, i, cldr); ok {
			replace(m.sym, string(m.text))
			i += len(m.text)
			continue
		}
		if s, ok := userSingleSymbol(u, rs[i], cldr); ok {
			replace(s, string(rs[i]))
		} else {
			out.WriteRune(rs[i])
		}
		i++
	}
	return out.String()
}

// speakSymbols puts NVDA's items through its speech dictionaries (userDicts,
// its user ones, nil for none; then builtinDict) and its symbol processing at level, as
// it speaks them: an item that changes is NVDA's alone from then on (with
// VoiceOver's own item kept, as it was, before it), its white space
// collapsed; one left blank isn't spoken. Its sounds and beeps aren't
// speech, and stay as they are. Each item is processed with the locale of
// its language (locFor of its Lang, "" for NVDA's own; locFor nil: nil):
// with its own symbols, over English's (nvdalocale.ProcessSymbols); nil
// with NVDA's own English. Without cldr (NVDASettings.CLDRSymbols off),
// cldr.dic's symbols are left out, a locale's too. threshold is NVDA's
// symbolRepeatAnnounceThreshold (NVDASymbolRepeatAnnounceThresholdOf; see
// processSymbols).
func speakSymbols(locFor func(string) *nvdalocale.Locale, userDicts func(string) string, items []preset.Announcement, level symbolLevel, normalize, cldr bool, threshold int) []preset.Announcement {
	return speakSymbolsDicts(locFor, userDicts, nil, true, items, level, normalize, cldr, threshold)
}

// speakSymbolsDicts is speakSymbols, with NVDA's speech dictionaries
// applied (the user's and the builtin one) only with dicts: processText
// leaves the text as it is while speech dictionary processing is off
// (globalVars.speechDictionaryProcessing, off while a speech dictionary
// dialog is open: speechDictsOff), and with user, NVDA's user symbol
// pronunciations (NVDASettings.UserSymbols, by locale; nil for none): each
// item's locale's ahead of its built-in symbols (see usersymbols.go).
func speakSymbolsDicts(locFor func(string) *nvdalocale.Locale, userDicts func(string) string, user map[string][]preset.NVDAUserSymbol, dicts bool, items []preset.Announcement, level symbolLevel, normalize, cldr bool, threshold int) []preset.Announcement {
	out := make([]preset.Announcement, 0, len(items))
	englishUser := englishUserSymbols(user["en"], cldr) // NVDA's own English's
	for _, it := range items {
		// An item NVDA speaks at level all whatever its setting (speakText's
		// symbolLevel, as input help passes it).
		level := level
		if it.NVDASymbolsAll {
			level, it.NVDASymbolsAll = symbolAll, false
		}
		if !it.NVDA || strings.HasPrefix(it.Text, "(sound: ") || it.Text == "(beep)" || isPitchMark(it.Text) {
			out = append(out, it)
			continue
		}
		var loc *nvdalocale.Locale
		if locFor != nil {
			loc = locFor(it.Lang)
			if !cldr {
				loc = nvdalocale.WithoutCLDR(loc)
			}
			loc = withUserSymbols(loc, user)
		}
		// NVDA's speech dictionaries first, as processText does before the
		// symbols: the user's (userDicts: temporary, voice, default), then
		// the builtin one (builtinDict), on every item, a spelled one too
		// (speak() processes each string, in character mode as well).
		text := it.Text
		if dicts {
			if userDicts != nil {
				text = userDicts(text)
			}
			text = builtinDict(text)
		}
		processed, ok := nvdalocale.ProcessSymbols(loc, text, int(level), threshold)
		if !ok {
			processed = processUserSymbols(text, level, cldr, threshold, englishUser)
		}
		// Then Unicode normalization (unicodeNormalization; see
		// normalize.go), as processText does after the symbols.
		if normalize {
			processed = unicodeNormalize(processed)
		}
		// An embedded object character (U+FFFC) the locale's symbols left
		// is nothing to the synthesizer.
		processed = strings.ReplaceAll(processed, "￼", " ")
		if processed == it.Text {
			out = append(out, it)
			continue
		}
		if it.VoiceOver {
			out = append(out, preset.Announcement{Text: it.Text, VoiceOver: true, VoiceOverCutOff: it.VoiceOverCutOff, Own: it.Own, VoiceOverLang: it.VoiceOverLang, VoiceOverText: it.VoiceOverText})
		}
		if text := strings.Join(strings.Fields(processed), " "); text != "" {
			out = append(out, preset.Announcement{Text: text, NVDA: true, NVDACutOff: it.NVDACutOff})
		}
	}
	return out
}
