package session

import (
	"unicode/utf8"
)

// Spelling commands (NVDA+ArrowUp twice, the review cursor's line, word and
// character pressed again) spell in the text's language: NVDA's
// spellTextInfo speaks each run of text with speakSpelling in the
// language its format field gives (getSpellingSpeech's locale: NVDA's default
// language, speechLocale, for its root unless autoDialectSwitching, see
// textLanguage), so
// the symbol names and character descriptions are that language's. It
// adds no language change to the speech, so no switch is reported. With
// languages off (shouldMakeLangChangeCommand) it is NVDA's default.

// spellRange says from rune offset from to to (-1: the end) of line l of
// buf spelled, each segment of it in its language, with character
// descriptions when descriptions is set: one speak call, "blank" for no
// text.
func spellRange(a *announcer, buf *vbuf, l, from, to int, descriptions bool) {
	var items []string
	pos := 0
	for _, s := range buf.lines[l].segs {
		if s.text == "" {
			continue
		}
		if pos > 0 { // the space lineText joins segments with
			if pos-1 >= from && (to < 0 || pos-1 < to) {
				items = append(items, spellItemsIn(localeOf(a), speechLocale(a), settingsOf(a), capPitch(a), " ", descriptions)...)
			}
		}
		runes := []rune(s.text)
		lo, hi := max(from-pos, 0), len(runes)
		if to >= 0 {
			hi = min(to-pos, len(runes))
		}
		if lo < hi {
			loc := localeFor(a, textLanguage(a, buf.nodes[s.node].lang))
			items = append(items, spellItemsIn(localeOf(a), loc, settingsOf(a), capPitch(a), string(runes[lo:hi]), descriptions)...)
		}
		pos += utf8.RuneCountInString(s.text) + 1
	}
	if len(items) == 0 {
		items = spellItemsIn(localeOf(a), speechLocale(a), settingsOf(a), capPitch(a), "", descriptions)
	}
	sayNVDA(a, items...)
}
