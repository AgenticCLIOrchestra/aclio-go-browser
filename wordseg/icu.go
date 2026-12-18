package wordseg

import (
	"sort"
	"unicode"
	"unicode/utf8"

	"github.com/rivo/uniseg"
)

// ICUWordBounds is text's word boundaries as ICU's word break iterator
// (UBRK_WORD, root locale; ICU 78's word.txt and dictionaries) has them, in
// runes: 0, each boundary inside the text, and its length.
//
// ICU's rules are Unicode Standard Annex #29's (github.com/rivo/uniseg
// here) with its own changes: a run of characters ICU segments with a
// dictionary is one segment first, the Southeast Asian ones
// (Line_Break=Complex_Context) as letters ($ALetterPlus: "abcสวัสดี" is one),
// kana and ideographs together ($KanaKanji $KanaKanji), Hangul syllables
// together and apart from letters ($HangulSyllable $HangulSyllable). Each
// such segment's run of one script is then divided up by that script's
// break engine (RuleBasedBreakIterator::DictionaryCache): Thai, Lao,
// Burmese and Khmer by ICU's dictionaries' maximal matching, Chinese and
// Japanese by cjdict's word costs. A run with no engine (Hangul, the other
// Complex_Context scripts) stays one.
func ICUWordBounds(text []rune) []int {
	bounds := icuRuleBounds(text)
	out := []int{0}
	for i := 0; i+1 < len(bounds); i++ {
		s, e := bounds[i], bounds[i+1]
		for k := s; k < e; k++ {
			if isDictionaryChar(text[k]) {
				out = append(out, dictionaryBreaks(text, s, e)...)
				break
			}
		}
		out = append(out, e)
	}
	return out
}

// otherPlaceholder stands in for a Hangul syllable, ideograph or hiragana
// in the rules' text: a character of Word_Break Other, which joins nothing.
const otherPlaceholder = '×'

// icuRuleBounds is the boundaries of ICU's word rules, before the
// dictionaries.
func icuRuleBounds(text []rune) []int {
	sub := make([]rune, len(text))
	for i, r := range text {
		switch {
		case isComplexContext(r) && !unicode.Is(unicode.M, r):
			r = 'a' // $ALetterPlus
		case isHangulSyllable(r), unicode.In(r, unicode.Han, unicode.Hiragana) && !unicode.Is(unicode.M, r):
			r = otherPlaceholder // not $ALetterPlus, which leaves out $dictionaryCJK (U+3005 is ALetter to UAX #29)
		}
		sub[i] = r
	}
	bounds := []int{0}
	rest, state, pos := string(sub), -1, 0
	for len(rest) > 0 {
		var w string
		w, rest, state = uniseg.FirstWordInString(rest, state)
		pos += utf8.RuneCountInString(w)
		if pos < len(text) && (isKanaKanji(text[pos-1]) && isKanaKanji(text[pos]) ||
			isHangulSyllable(text[pos-1]) && isHangulSyllable(text[pos])) {
			continue
		}
		bounds = append(bounds, pos)
	}
	return bounds
}

// dictionaryBreaks is DictionaryCache::populateDictionary over a rule
// segment [start, end): each run of a break engine's characters in it,
// divided up by that engine.
func dictionaryBreaks(text []rune, start, end int) []int {
	var breaks []int
	for i := start; i < end; {
		if !isDictionaryChar(text[i]) {
			i++
			continue
		}
		c := text[i]
		var handles func(rune) bool
		var divide func([]rune, int, int) []int
		for _, e := range []*seaEngine{thaiEngine, laoEngine, burmeseEngine, khmerEngine} {
			if e.handles(c) {
				handles, divide = e.handles, e.divide
			}
		}
		if cjHandles(c) {
			handles, divide = cjHandles, cjDivide
		}
		if handles == nil {
			i++ // UnhandledEngine: no breaks
			continue
		}
		j := i
		for j < end && handles(text[j]) {
			j++
		}
		breaks = append(breaks, divide(text, i, j)...)
		i = j
	}
	return breaks
}

// isDictionaryChar is word.txt's $dictionary: [$ComplexContext
// $dictionaryCJK].
func isDictionaryChar(r rune) bool {
	return isComplexContext(r) || isKanaKanji(r) || isHangulSyllable(r)
}

// isKanaKanji is word.txt's $KanaKanji: [$Han $Hiragana $Katakana], its
// $Katakana Word_Break=Katakana.
func isKanaKanji(r rune) bool {
	return unicode.In(r, unicode.Han, unicode.Hiragana) || inRanges(wbKatakana, r)
}

func isHangulSyllable(r rune) bool { return r >= 0xAC00 && r <= 0xD7A3 }

// isComplexContext is Line_Break=Complex_Context (SA).
func isComplexContext(r rune) bool { return inRanges(complexContext, r) }

func inRanges(rs [][2]rune, r rune) bool {
	i := sort.Search(len(rs), func(i int) bool { return rs[i][1] >= r })
	return i < len(rs) && rs[i][0] <= r
}

// complexContext is Line_Break=SA (LineBreak.txt, Unicode 15.0).
var complexContext = [][2]rune{
	{0x0E01, 0x0E3A}, {0x0E40, 0x0E4E}, {0x0E81, 0x0E82}, {0x0E84, 0x0E84},
	{0x0E86, 0x0E8A}, {0x0E8C, 0x0EA3}, {0x0EA5, 0x0EA5}, {0x0EA7, 0x0EBD},
	{0x0EC0, 0x0EC4}, {0x0EC6, 0x0EC6}, {0x0EC8, 0x0ECE}, {0x0EDC, 0x0EDF},
	{0x1000, 0x103F}, {0x1050, 0x108F}, {0x109A, 0x109F}, {0x1780, 0x17D3},
	{0x17D7, 0x17D7}, {0x17DC, 0x17DD}, {0x1950, 0x196D}, {0x1970, 0x1974},
	{0x1980, 0x19AB}, {0x19B0, 0x19C9}, {0x19DA, 0x19DA}, {0x19DE, 0x19DF},
	{0x1A20, 0x1A5E}, {0x1A60, 0x1A7C}, {0x1AA0, 0x1AAD}, {0xA9E0, 0xA9EF},
	{0xA9FA, 0xA9FE}, {0xAA60, 0xAAC2}, {0xAADB, 0xAADF}, {0x11700, 0x1171A},
	{0x1171D, 0x1172B}, {0x1173A, 0x1173B}, {0x1173F, 0x11746},
}

// wbKatakana is Word_Break=Katakana (WordBreakProperty.txt, Unicode 15.0).
var wbKatakana = [][2]rune{
	{0x3031, 0x3035}, {0x309B, 0x309C}, {0x30A0, 0x30FA}, {0x30FC, 0x30FF},
	{0x31F0, 0x31FF}, {0x32D0, 0x32FE}, {0x3300, 0x3357}, {0xFF66, 0xFF9D},
	{0x1AFF0, 0x1AFF3}, {0x1AFF5, 0x1AFFB}, {0x1AFFD, 0x1AFFE}, {0x1B000, 0x1B000},
	{0x1B120, 0x1B122}, {0x1B155, 0x1B155}, {0x1B164, 0x1B167},
}
