package wordseg

import (
	"unicode"

	"golang.org/x/text/unicode/norm"
)

// ICU's dictionary break engines (icu4c common/dictbe.cpp, ICU 78), on
// runes: a rune is a UTF-16 unit for every character these engines take
// but the CJK engine's supplementary ideographs, which it counts in code
// points itself.

// seaEngine is ThaiBreakEngine, LaoBreakEngine, BurmeseBreakEngine and
// KhmerBreakEngine, one algorithm with their own character sets: handles
// (fSet, the script's Line_Break=SA characters), endWord (fEndWordSet),
// beginWord (fBeginWordSet), the marks a word never stops before
// (fMarkSet: the set's marks and the space), and the Thai suffixes.
type seaEngine struct {
	dict      func() *icuDict
	script    *unicode.RangeTable
	endWord   func(rune) bool
	beginWord func(rune) bool
	thai      bool // ThaiBreakEngine: its suffix handling and its minimum span check
}

func (e *seaEngine) handles(c rune) bool {
	return unicode.Is(e.script, c) && isComplexContext(c)
}

func (e *seaEngine) mark(c rune) bool {
	return c == ' ' || e.handles(c) && unicode.Is(unicode.M, c)
}

const (
	seaLookahead       = 3 // THAI_LOOKAHEAD and the others'
	seaRootCombine     = 3 // *_ROOT_COMBINE_THRESHOLD
	seaPrefixCombine   = 3 // *_PREFIX_COMBINE_THRESHOLD
	seaMinWordSpan     = 4 // *_MIN_WORD_SPAN
	possibleWordMax    = 20
	thaiPaiyannoi      = 0x0E2F
	thaiMaiyamok       = 0x0E46
	cjMaxWordSize      = 20
	cjMaxSnlp          = 255
	cjMaxKatakanaLen   = 8
	cjMaxKatakanaGroup = 20
)

var (
	thaiEngine = &seaEngine{dict: func() *icuDict { return thaiDict() }, script: unicode.Thai, thai: true,
		endWord: func(c rune) bool {
			return c != 0x0E31 && (c < 0x0E40 || c > 0x0E44) // MAI HAN-AKAT, SARA E..SARA AI MAIMALAI
		},
		beginWord: func(c rune) bool { return c >= 0x0E01 && c <= 0x0E2E || c >= 0x0E40 && c <= 0x0E44 }}
	laoEngine = &seaEngine{dict: func() *icuDict { return laoDict() }, script: unicode.Lao,
		endWord: func(c rune) bool { return c < 0x0EC0 || c > 0x0EC4 }, // the prefix vowels
		beginWord: func(c rune) bool {
			return c >= 0x0E81 && c <= 0x0EAE || c >= 0x0EDC && c <= 0x0EDD || c >= 0x0EC0 && c <= 0x0EC4
		}}
	burmeseEngine = &seaEngine{dict: func() *icuDict { return burmeseDict() }, script: unicode.Myanmar,
		endWord:   func(rune) bool { return true },
		beginWord: func(c rune) bool { return c >= 0x1000 && c <= 0x102A }}
	khmerEngine = &seaEngine{dict: func() *icuDict { return khmerDict() }, script: unicode.Khmer,
		endWord:   func(c rune) bool { return c != 0x17D2 }, // KHMER SIGN COENG
		beginWord: func(c rune) bool { return c >= 0x1780 && c <= 0x17B3 }}
)

// possibleWord is PossibleWord: the dictionary words at an offset.
type possibleWord struct {
	count, prefix, offset, mark, current int
	lens                                 [possibleWordMax]int
}

// cursor is the UText's index over text.
type cursor struct {
	text []rune
	pos  int
}

// at is utext_current32: the character at pos, -1 past the end.
func (t *cursor) at() rune {
	if t.pos >= 0 && t.pos < len(t.text) {
		return t.text[t.pos]
	}
	return -1
}

// next is utext_next32.
func (t *cursor) next() rune {
	c := t.at()
	if t.pos < len(t.text) {
		t.pos++
	}
	return c
}

// previous is utext_previous32.
func (t *cursor) previous() rune {
	if t.pos <= 0 {
		return -1
	}
	t.pos--
	return t.text[t.pos]
}

// candidates is PossibleWord::candidates: the words at the cursor (looked
// up once for an offset), the cursor after the longest.
func (w *possibleWord) candidates(t *cursor, d *icuDict, rangeEnd int) int {
	start := t.pos
	if start != w.offset {
		w.offset = start
		w.count, w.prefix = d.matches(t.text, start, rangeEnd-start, possibleWordMax, w.lens[:], nil)
	}
	if w.count > 0 {
		t.pos = start + w.lens[w.count-1]
	}
	w.current = w.count - 1
	w.mark = w.current
	return w.count
}

// acceptMarked is PossibleWord::acceptMarked.
func (w *possibleWord) acceptMarked(t *cursor) int {
	t.pos = w.offset + w.lens[w.mark]
	return w.lens[w.mark]
}

// backUp is PossibleWord::backUp.
func (w *possibleWord) backUp(t *cursor) bool {
	if w.current > 0 {
		w.current--
		t.pos = w.offset + w.lens[w.current]
		return true
	}
	return false
}

// divide is divideUpDictionaryRange: the breaks in [rangeStart, rangeEnd)
// of text, a run of the engine's characters, not the range's end.
func (e *seaEngine) divide(text []rune, rangeStart, rangeEnd int) []int {
	if e.thai && rangeStart+seaMinWordSpan >= rangeEnd || !e.thai && rangeEnd-rangeStart < seaMinWordSpan {
		return nil // not enough characters for two words
	}
	d := e.dict()
	t := &cursor{text: text, pos: rangeStart}
	var words [seaLookahead]possibleWord
	for i := range words {
		words[i].offset = -1
	}
	var breaks []int
	wordsFound := 0
	for t.pos < rangeEnd {
		current := t.pos
		cuWordLength, cpWordLength := 0, 0
		w := &words[wordsFound%seaLookahead]
		candidates := w.candidates(t, d, rangeEnd)
		if candidates == 1 {
			cuWordLength = w.acceptMarked(t)
			cpWordLength = w.lens[w.mark]
			wordsFound++
		} else if candidates > 1 {
			// See which one can take us forward the most words.
			func() {
				if t.pos >= rangeEnd {
					return
				}
				for {
					if words[(wordsFound+1)%seaLookahead].candidates(t, d, rangeEnd) > 0 {
						w.mark = w.current // followed by another dictionary word
						if t.pos >= rangeEnd {
							return
						}
						for {
							if words[(wordsFound+2)%seaLookahead].candidates(t, d, rangeEnd) > 0 {
								w.mark = w.current
								return
							}
							if !words[(wordsFound+1)%seaLookahead].backUp(t) {
								break
							}
						}
					}
					if !w.backUp(t) {
						break
					}
				}
			}()
			cuWordLength = w.acceptMarked(t)
			cpWordLength = w.lens[w.mark]
			wordsFound++
		}

		// A non-word after the word found (or no word) is combined with it
		// unless the word is long enough; a run of non-words goes on to a
		// plausible word boundary.
		var uc rune
		if t.pos < rangeEnd && cpWordLength < seaRootCombine {
			nw := &words[wordsFound%seaLookahead]
			if nw.candidates(t, d, rangeEnd) <= 0 && (cuWordLength == 0 || nw.prefix < seaPrefixCombine) {
				remaining := rangeEnd - (current + cuWordLength)
				chars := 0
				for {
					pc := t.next()
					chars++
					remaining--
					if remaining <= 0 {
						break
					}
					uc = t.at()
					if e.endWord(pc) && e.handles(pc) && e.beginWord(uc) {
						n := words[(wordsFound+1)%seaLookahead].candidates(t, d, rangeEnd)
						t.pos = current + cuWordLength + chars
						if n > 0 {
							break
						}
					}
				}
				if cuWordLength <= 0 {
					wordsFound++
				}
				cuWordLength += chars
			} else {
				t.pos = current + cuWordLength
			}
		}

		// Never stop before a combining mark.
		for t.pos < rangeEnd && e.mark(t.at()) {
			t.next()
			cuWordLength++
		}

		// Thai: the suffixes PAIYANNOI and MAIYAMOK after a word not
		// followed by a dictionary word.
		if e.thai && t.pos < rangeEnd && cuWordLength > 0 {
			if words[wordsFound%seaLookahead].candidates(t, d, rangeEnd) <= 0 && isThaiSuffix(t.at()) {
				uc = t.at()
				if uc == thaiPaiyannoi {
					if !isThaiSuffix(t.previous()) {
						t.next()
						t.next()
						cuWordLength++
						uc = t.at()
					} else {
						t.next()
					}
				}
				if uc == thaiMaiyamok {
					if t.previous() != thaiMaiyamok {
						t.next()
						t.next()
						cuWordLength++
					} else {
						t.next()
					}
				}
			} else {
				t.pos = current + cuWordLength
			}
		}

		if cuWordLength > 0 {
			breaks = append(breaks, current+cuWordLength)
		}
	}
	// No break for the end of the range.
	if n := len(breaks); n > 0 && breaks[n-1] >= rangeEnd {
		breaks = breaks[:n-1]
	}
	return breaks
}

func isThaiSuffix(c rune) bool { return c == thaiPaiyannoi || c == thaiMaiyamok }

// cjHandles is the CjkBreakEngine's set for Chinese and Japanese:
// [[:Han:][:Hiragana:][:Katakana:]ーｰﾞﾟ].
func cjHandles(c rune) bool {
	return unicode.In(c, unicode.Han, unicode.Hiragana, unicode.Katakana) ||
		c == 0x30FC || c == 0xFF70 || c == 0xFF9E || c == 0xFF9F
}

// isKatakana is dictbe.cpp's isKatakana.
func isKatakana(c rune) bool {
	return c >= 0x30A1 && c <= 0x30FE && c != 0x30FB || c >= 0xFF66 && c <= 0xFF9F
}

// katakanaCost is getKatakanaCost.
func katakanaCost(n int) int {
	costs := [cjMaxKatakanaLen + 1]int{8192, 984, 408, 240, 204, 252, 300, 372, 480}
	if n > cjMaxKatakanaLen {
		return 8192
	}
	return costs[n]
}

// cjDivide is CjkBreakEngine::divideUpDictionaryRange for Chinese and
// Japanese, without phrase breaking: the NFKC normalized text's cheapest
// segmentation by cjdict's costs (a character no word starts with a word
// of its own at the highest cost, a run of katakana a word at its length's
// cost), its breaks mapped back to text, not the range's start or end.
func cjDivide(text []rune, rangeStart, rangeEnd int) []int {
	if rangeStart >= rangeEnd {
		return nil
	}
	// in is the range's text, normalized; inputMap[i] its character i's
	// place in text (the start of the normalization fragment it came from).
	in := text[rangeStart:rangeEnd]
	var inputMap []int
	if s := string(in); !norm.NFKC.IsNormalString(s) {
		var normalized []rune
		for i := 0; i < len(in); {
			j := i + 1
			for j < len(in) && !norm.NFKC.PropertiesString(string(in[j])).BoundaryBefore() {
				j++
			}
			for _, r := range norm.NFKC.String(string(in[i:j])) {
				normalized = append(normalized, r)
				inputMap = append(inputMap, rangeStart+i)
			}
			i = j
		}
		inputMap = append(inputMap, rangeEnd)
		in = normalized
	}
	pos := func(i int) int {
		if inputMap != nil {
			return inputMap[i]
		}
		return rangeStart + i
	}
	n := len(in)
	if n == 0 {
		return nil
	}
	const none = int64(0xFFFFFFFF)
	bestSnlp := make([]int64, n+1)
	prev := make([]int, n+1)
	for i := range bestSnlp {
		bestSnlp[i], prev[i] = none, -1
	}
	bestSnlp[0] = 0
	d := cjDict()
	lens, vals := make([]int, n+1), make([]int, n+1)
	isPrevKatakana := false
	for i := 0; i < n; i++ {
		if bestSnlp[i] == none {
			continue
		}
		count, _ := d.matches(in, i, cjMaxWordSize, n, lens, vals)
		// A character no one-character word starts with is a word of its
		// own, the least likely.
		if count == 0 || lens[0] != 1 {
			vals[count], lens[count] = cjMaxSnlp, 1
			count++
		}
		for j := range count {
			snlp := bestSnlp[i] + int64(vals[j])
			if k := i + lens[j]; snlp < bestSnlp[k] {
				bestSnlp[k], prev[k] = snlp, i
			}
		}
		// A run of katakana is a candidate word, its cost by its length.
		katakana := isKatakana(in[i])
		if !isPrevKatakana && katakana {
			run := 1
			for j := i + 1; j < n && run < cjMaxKatakanaGroup && isKatakana(in[j]); j++ {
				run++
			}
			if run < cjMaxKatakanaGroup {
				if snlp := bestSnlp[i] + int64(katakanaCost(run)); snlp < bestSnlp[i+run] {
					bestSnlp[i+run], prev[i+run] = snlp, i
				}
			}
		}
		isPrevKatakana = katakana
	}

	var bounds []int // in reverse
	if bestSnlp[n] == none {
		bounds = append(bounds, n)
	} else {
		for i := n; i > 0; i = prev[i] {
			bounds = append(bounds, i)
		}
	}
	bounds = append(bounds, 0)
	var breaks []int
	prevPos := -1
	for i := len(bounds) - 1; i >= 0; i-- {
		p := pos(bounds[i])
		if p > prevPos && p != rangeStart {
			breaks = append(breaks, p)
		}
		prevPos = max(prevPos, p)
	}
	if k := len(breaks); k > 0 && breaks[k-1] == rangeEnd {
		breaks = breaks[:k-1]
	}
	return breaks
}
