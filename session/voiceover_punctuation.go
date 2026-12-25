package session

import (
	"slices"
	"strings"
	"unicode"

	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// VoiceOver's punctuation verbosity (VoiceOver Utility's Verbosity > Text >
// Punctuation; https://support.apple.com/guide/voiceover/vod1f1248b5e/mac):
// everything VoiceOver says goes through it, as NVDA's goes through its
// symbol level (symbollevel.go).
//   - Some (taken as the default, medium confidence; Apple doesn't state it):
//     "Hear keyboard symbols and many math symbols, such as + (plus sign)".
//     They are spoken by name, set off by spaces: "a+b@x.com" is "a plus b
//     at x.com". Sentence punctuation stays as written, for pauses.
//   - All: "Hear all special symbols and punctuation except for spaces": the
//     sentence punctuation is named too ("She turned and stopped comma then
//     started walking again period").
//   - None: "Hear text as you would normally read it, with pauses for commas
//     and periods": the symbols are dropped, the sentence punctuation kept.
//   - Customize: "Create a custom punctuation group to use as needed"
//     (preset.VoiceOverPunctuationGroup). It "will inherit and include the
//     punctuation entries from All, Some, or None", its base; each of its
//     entries Ignores (unnamed, left as written: "Some punctuation you set
//     to Ignore may still be read, depending on the language and voice"),
//     Replaces (the given text, set off by spaces as a name: "*" as "star")
//     or Removes (dropped, as at None) its symbol. How Ignore and Remove
//     differ audibly is low confidence beyond that.
//
// At every level an emoji is spoken by its CLDR name (NVDA's cldr.dic, see
// cldr.go: "🎉" "party popper"; Apple's names follow CLDR, medium
// confidence). A full stop between digits is a decimal point, left as
// written; a lone hyphen between digits or before a number is "minus" (both low confidence).

// voSymbol is a character VoiceOver names: its name (en-GB's, when it
// differs) and whether it is sentence punctuation, named only at All.
type voSymbol struct {
	name, nameGB string
	sentence     bool
}

// voSymbols are the characters VoiceOver names, by punctuation level. Apple
// prints only "plus sign" (+) and "asterisk" (*, from its Customize
// example); the rest of the names are medium to low confidence. VO+C and
// typing echo name them too (voiceOverCharName). '-' is "hyphen" here, and
// "minus" as an operator or before a number (voMinus).
var voSymbols = map[rune]voSymbol{
	// Keyboard and math symbols: Some and All.
	'+':  {name: "plus"},
	'=':  {name: "equals"},
	'@':  {name: "at"},
	'#':  {name: "number sign"},
	'$':  {name: "dollar sign"},
	'%':  {name: "percent"},
	'&':  {name: "ampersand"},
	'*':  {name: "asterisk"},
	'/':  {name: "slash"},
	'\\': {name: "backslash"},
	'<':  {name: "less than"},
	'>':  {name: "greater than"},
	'^':  {name: "caret"},
	'_':  {name: "underscore"},
	'|':  {name: "vertical bar"},
	'~':  {name: "tilde"},
	'`':  {name: "grave accent"},
	'°':  {name: "degree"},
	// Sentence punctuation: All alone.
	'.':  {name: "period", nameGB: "full stop", sentence: true},
	',':  {name: "comma", sentence: true},
	'?':  {name: "question mark", sentence: true},
	'!':  {name: "exclamation point", nameGB: "exclamation mark", sentence: true},
	':':  {name: "colon", sentence: true},
	';':  {name: "semicolon", sentence: true},
	'\'': {name: "apostrophe", sentence: true},
	'"':  {name: "quote", sentence: true},
	'-':  {name: "hyphen", sentence: true},
	'(':  {name: "left paren", sentence: true},
	')':  {name: "right paren", sentence: true},
	'[':  {name: "left bracket", sentence: true},
	']':  {name: "right bracket", sentence: true},
	'{':  {name: "left brace", sentence: true},
	'}':  {name: "right brace", sentence: true},
	'“':  {name: "left quote", sentence: true},
	'”':  {name: "right quote", sentence: true},
	'‘':  {name: "left single quote", sentence: true},
	'’':  {name: "apostrophe", sentence: true},
	'–':  {name: "en dash", sentence: true},
	'—':  {name: "em dash", sentence: true},
	'…':  {name: "ellipsis", sentence: true},
	'€':  {name: "euro sign", sentence: true},
	'£':  {name: "pound sign", sentence: true},
	'¢':  {name: "cent sign", sentence: true},
	'¥':  {name: "yen sign", sentence: true},
	'§':  {name: "section sign", sentence: true},
	'©':  {name: "copyright sign", sentence: true},
	'®':  {name: "registered sign", sentence: true},
}

// voClosing is what closes off the word before it: no space between a
// symbol's name and it.
const voClosing = ".,?!;:)]}\"'”’"

// voMinus is VoiceOver's name for a minus hyphen (low confidence).
const voMinus = "minus"

// voSymbolName is r's name in voSymbols for lang, if it has one.
func voSymbolName(lang preset.Language, r rune) (string, bool) {
	s, ok := voSymbols[r]
	if !ok {
		return "", false
	}
	if lang == preset.LanguageEnGB && s.nameGB != "" {
		return s.nameGB, true
	}
	return s.name, true
}

// voPunctuationLevel is level with "" as the default, Some.
func voPunctuationLevel(level preset.VoiceOverPunctuation) preset.VoiceOverPunctuation {
	if level == "" {
		return preset.VoiceOverPunctuationSome
	}
	return level
}

// voEmojiRune is whether r starts an emoji: the pictographic blocks
// (arrows, technical, geometric shapes, dingbats, miscellaneous symbols and
// arrows, U+1F000 on) and the few emoji elsewhere, not the math, currency
// and letterlike symbols cldr.dic also names.
func voEmojiRune(r rune) bool {
	switch {
	case r >= 0x1f000,
		r >= 0x2190 && r <= 0x21ff,
		r >= 0x2300 && r <= 0x23ff,
		r >= 0x25a0 && r <= 0x27bf,
		r >= 0x2b00 && r <= 0x2bff,
		r >= 0x2934 && r <= 0x2935:
		return true
	}
	switch r {
	case 0x203c, 0x2049, 0x2122, 0x2139, 0x24c2, 0x3030, 0x303d, 0x3297, 0x3299:
		return true
	}
	return false
}

// voEmoji is the emoji at rs[i], if any, and its length: its CLDR name,
// the longest of cldr.dic's sequences first (flags, skin tones, ZWJ
// sequences, keycaps), then a single character; a variation selector after
// it is part of it.
func voEmoji(rs []rune, i int) (string, int) {
	name, n := "", 0
	if rs[i] == '#' || rs[i] == '*' {
		// cldr.dic's "#" keycap line reads as a comment, and "*" is
		// symbols.dic's: name them as it writes the others, "keycap #".
		j := i + 1
		if j < len(rs) && rs[j] == '️' {
			j++
		}
		if j < len(rs) && rs[j] == '⃣' {
			return "keycap " + string(rs[i]), j + 1 - i
		}
	}
	for _, m := range multiByFirst[rs[i]] {
		s, ok := cldrSymbols[string(m.text)]
		if !ok || !(voEmojiRune(m.text[0]) || strings.ContainsAny(string(m.text), "⃣‍️")) {
			continue
		}
		// match m.text at i, skipping the variation selectors pages put
		// inside a sequence (the fully qualified keycap "#" U+FE0F U+20E3).
		j, k := i, 0
		for j < len(rs) && k < len(m.text) {
			if rs[j] == m.text[k] {
				j++
				k++
			} else if rs[j] == '️' {
				j++
			} else {
				break
			}
		}
		if k == len(m.text) {
			name, n = s.replacement, j-i
			break
		}
	}
	if n == 0 && voEmojiRune(rs[i]) {
		if s, ok := cldrSymbols[string(rs[i])]; ok {
			name, n = s.replacement, 1
		} else if nm, ok := voMacKeyNames[rs[i]]; ok {
			name, n = nm, 1
		} else if nm, ok := nvdaSymbols[string(rs[i])]; ok {
			// symbols.dic's own symbols (cldr.dic leaves them out): NVDA's name
			name, n = nm, 1
		}
	}
	if n > 0 && i+n < len(rs) && (rs[i+n] == '️' || rs[i+n] == '︎') {
		n++
	}
	return name, n
}

// voMacKeyNames are VoiceOver's own names for the Mac key symbols, where
// symbols.dic's are written for Windows users ("mac Command key"); low
// confidence.
var voMacKeyNames = map[rune]string{
	'⌘': "command",
	'⌥': "option",
}

// voIsMinus is whether the hyphen rs[i] is a minus: a lone operator between
// digits ("3 - 2"), or the start of a number ("-5" after a space or at the
// start). A hyphen inside a word or number (10-20, 555-1234, 2026-12-06)
// is not.
func voIsMinus(rs []rune, i int) bool {
	next := i + 1
	if next < len(rs) && unicode.IsDigit(rs[next]) {
		return i == 0 || unicode.IsSpace(rs[i-1])
	}
	return i >= 2 && next+1 < len(rs) && rs[i-1] == ' ' && rs[next] == ' ' &&
		unicode.IsDigit(rs[i-2]) && unicode.IsDigit(rs[next+1])
}

// voPunctuationGroup is the punctuation level VoiceOver speaks at under
// level, one of the built-in levels or a custom group's name among groups:
// the level itself, or the group's base (Some for "") and its entries by
// symbol. A name neither level nor group is Some.
func voPunctuationGroup(level preset.VoiceOverPunctuation, groups []preset.VoiceOverPunctuationGroup) (preset.VoiceOverPunctuation, map[rune]preset.VoiceOverPunctuationEntry) {
	level = voPunctuationLevel(level)
	if slices.Contains(preset.VoiceOverPunctuations(), level) {
		return level, nil
	}
	g, ok := preset.VoiceOverPunctuationGroupOf(groups, level)
	if !ok {
		return preset.VoiceOverPunctuationSome, nil
	}
	entries := make(map[rune]preset.VoiceOverPunctuationEntry, len(g.Entries))
	for _, e := range g.Entries {
		if rs := []rune(preset.VoiceOverPunctuationSymbol(e.Symbol)); len(rs) == 1 {
			entries[rs[0]] = e
		}
	}
	return voPunctuationLevel(g.Base), entries
}

// voiceOverSymbols is text as VoiceOver speaks it in lang at punctuation
// level: each symbol at or below the level replaced by its name, set off by
// spaces; at None, each keyboard or math symbol dropped (a space where it
// joined two words); anything else as written. level may name one of
// groups, a custom punctuation group: its base level applies to every
// symbol its entries leave alone; an entry's symbol is said as its
// Replacement (set off by spaces, as a name), dropped for Remove (as None
// drops one) or left unnamed, as written, for Ignore. A decimal point and a
// minus are read as part of their number, whatever the group says (low
// confidence), and an emoji sequence by its name.
func voiceOverSymbols(lang preset.Language, text string, level preset.VoiceOverPunctuation, groups []preset.VoiceOverPunctuationGroup) string {
	level, entries := voPunctuationGroup(level, groups)
	rs := []rune(text)
	var out strings.Builder
	space := false    // a name or a dropped symbol wants a space before what follows
	lastSpace := true // nothing, or white space, written last
	say := func(name string) {
		if !lastSpace {
			out.WriteByte(' ')
		}
		out.WriteString(name)
		space, lastSpace = true, false
	}
	drop := func(i int) int {
		if !lastSpace {
			space = true
		} else if i < len(rs) && rs[i] == ' ' {
			i++ // one space for the two around it
		}
		return i
	}
	for i := 0; i < len(rs); {
		start, r := i, rs[i]
		name, n := voEmoji(rs, i)
		e, entry := entries[r]
		if n > 1 && !(n == 2 && (rs[i+1] == '️' || rs[i+1] == '︎')) {
			entry = false // a sequence (a flag, a keycap) keeps its name
		}
		if n > 0 && !entry {
			say(name)
			i += n
			continue
		}
		i += max(n, 1)
		switch s, ok := voSymbols[r]; {
		case r == '.' && i-1 > 0 && i < len(rs) && unicode.IsDigit(rs[i-2]) && unicode.IsDigit(rs[i]):
			// a decimal point: as written
		case r == '-' && voIsMinus(rs, i-1):
			if level != preset.VoiceOverPunctuationNone {
				say(voMinus)
				continue
			}
		case entry:
			switch e.Action {
			case preset.VoiceOverPunctuationReplace:
				say(strings.TrimSpace(e.Replacement))
				continue
			case preset.VoiceOverPunctuationRemove:
				i = drop(i)
				continue
			}
			// Ignore: unnamed, as written
		case !ok:
		case s.sentence:
			if level == preset.VoiceOverPunctuationAll {
				name, _ := voSymbolName(lang, r)
				say(name)
				continue
			}
		case level == preset.VoiceOverPunctuationNone:
			i = drop(i)
			continue
		default:
			name, _ := voSymbolName(lang, r)
			say(name)
			continue
		}
		if space && !unicode.IsSpace(r) && !strings.ContainsRune(voClosing, r) {
			out.WriteByte(' ')
		}
		space, lastSpace = false, unicode.IsSpace(r)
		out.WriteString(string(rs[start:i]))
	}
	return out.String()
}

// speakVoiceOverSymbols puts VoiceOver's items through its text settings s,
// as it speaks them (voiceOverSpeech: the page's text's pronunciation
// substitutions, vopronunciation.go, then its numbers, repeated punctuation
// and spaces, then its punctuation level, voiceOverSymbols), after NVDA's
// symbol processing (speakSymbols) has split off the items NVDA's changed.
// An item VoiceOver alone speaks takes the processed text in place (a
// sound standing in it, as votext.go's tones do, an item of its own); one
// both speak that changes is split, as speakSymbols splits them:
// VoiceOver's processed text as its own, then NVDA's item exactly as it
// was. One left blank isn't spoken. VoiceOver's own wording (Own), its
// sounds and its voice and pitch changes (voNonSpeechMarker) stay as they
// are. NVDA's items don't change.
func speakVoiceOverSymbols(lang preset.Language, items []preset.Announcement, s voTextSettings) []preset.Announcement {
	out := make([]preset.Announcement, 0, len(items))
	for _, it := range items {
		if !it.VoiceOver || it.Own || voNonSpeechMarker(it) || strings.HasPrefix(it.Text, "(sound: ") && len(voSplitTones(it.Text)) == 1 {
			out = append(out, it)
			continue
		}
		processed := voiceOverSpeech(lang, it.Text, s, it.VoiceOverText)
		if len(processed) == 1 && processed[0] == it.Text {
			out = append(out, it)
			continue
		}
		var kept []string
		for _, p := range processed {
			if strings.TrimSpace(p) != "" {
				kept = append(kept, p)
			}
		}
		for i, p := range kept {
			if m, ok := strings.CutPrefix(p, voPitchItemMark); ok {
				out = append(out, preset.Announcement{Text: m, VoiceOver: true, Own: true})
				continue
			}
			// The cut off speech ends with its last item.
			out = append(out, preset.Announcement{Text: p, VoiceOver: true, VoiceOverCutOff: it.VoiceOverCutOff && i == len(kept)-1})
		}
		if it.NVDA {
			it.VoiceOver, it.VoiceOverCutOff = false, false
			out = append(out, it)
		}
	}
	return out
}
