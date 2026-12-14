package session

import (
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/rivo/uniseg"
)

// NVDA's word unit, as its TextInfos find it: OffsetsTextInfo._getWordOffsets
// (textInfos/offsets.py) turns NUL and no-break spaces into spaces and asks
// the word segmenter (textUtils/_wordSeg, WordNavigationUnitFlag Auto) for
// the word at the offset, which is ICU's: icu.calculateWordOffsets, Unicode
// Standard Annex #29's word boundaries with the spaces after a word kept with
// it. So punctuation is a word of its own: "Hello, world." is "Hello", ", ",
// "world", "."; "e-mail" is "e", "-", "mail"; "don't" and "example.com" are
// one word each.
//
// The boundaries are UAX #29's default ones (github.com/rivo/uniseg). Left
// out: ICU's dictionary segmentation of Thai, Lao, Khmer and Burmese and of
// ideographs, and NVDA's Chinese segmenter (cppjieba, which Auto takes for
// CJK text without kana); there UAX #29 breaks between characters (Thai's,
// ideographs) or keeps a run of kana as one word.

// nvdaWordOffsets is the word at off of text, [start, end), as
// calculateWordOffsets finds it: the UAX #29 segment holding off, its start
// moved back over segments of white space (a word before them takes them),
// its end moved on over the white space that follows. At or past the end of
// the text it is (off, off+1).
func nvdaWordOffsets(text []rune, off int) (int, int) {
	off = max(off, 0)
	if off >= len(text) {
		return off, off + 1
	}
	norm := make([]rune, len(text))
	for i, r := range text {
		if r == 0 || r == '\u00a0' {
			r = ' '
		}
		norm[i] = r
	}
	bounds := uax29WordBounds(norm)
	i := 0 // bounds[i] <= off < bounds[i+1]
	for bounds[i+1] <= off {
		i++
	}
	start, end := bounds[i], bounds[i+1]
	for prefixEnd := end; start > 0 && allSpace(norm[start:prefixEnd]); {
		i--
		start, prefixEnd = bounds[i], start
	}
	for j := slices.Index(bounds, end); end < len(norm); j++ {
		if !allSpace(norm[end:bounds[j+1]]) {
			break
		}
		end = bounds[j+1]
	}
	return start, end
}

// nvdaWordIn is nvdaWordOffsets clipped to [lo, hi), the field off is in:
// VirtualBufferTextInfo._getWordOffsets keeps a browse mode word inside the
// line VBuf_getLineOffsets finds without screen layout, which stops at the
// field's (its text node's) edges.
func nvdaWordIn(text []rune, lo, hi, off int) (int, int) {
	s, e := nvdaWordOffsets(text, off)
	if off >= len(text) {
		return s, e
	}
	return max(s, lo), min(e, hi)
}

// uax29WordBounds is text's UAX #29 word boundaries, in runes: 0, each
// boundary inside it, and its length.
func uax29WordBounds(text []rune) []int {
	out := []int{0}
	rest, state, pos := string(text), -1, 0
	for len(rest) > 0 {
		var w string
		w, rest, state = uniseg.FirstWordInString(rest, state)
		pos += utf8.RuneCountInString(w)
		out = append(out, pos)
	}
	return out
}

func allSpace(rs []rune) bool {
	if len(rs) == 0 {
		return false
	}
	for _, r := range rs {
		if !unicode.IsSpace(r) {
			return false
		}
	}
	return true
}

// lineFieldBounds is the field of browse mode line l that offset off is in,
// [lo, hi) in lineText's offsets: its segment's text, with the space
// lineText puts after it (a text node's own space before the next field).
func lineFieldBounds(buf *vbuf, l, off int) (int, int) {
	pos, n := 0, 0
	var texts []int
	for _, s := range buf.lines[l].segs {
		if s.text != "" {
			texts = append(texts, utf8.RuneCountInString(s.text))
		}
	}
	for i, k := range texts {
		n = k
		hi := pos + n
		if i < len(texts)-1 {
			hi++
		}
		if off < hi {
			return pos, hi
		}
		pos = hi
	}
	return max(0, pos-n), pos
}

// browseWordAt is NVDA's browse mode word at off of line l (whose text is
// text): nvdaWordIn clipped to its field.
func browseWordAt(buf *vbuf, l int, text []rune, off int) (int, int) {
	lo, hi := 0, len(text)
	if l >= 0 && l < len(buf.lines) {
		lo, hi = lineFieldBounds(buf, l, off)
	}
	return nvdaWordIn(text, lo, hi, off)
}

// wordSpelledAt reports where the one character of word [s, e) of text is
// when NVDA spells it rather than reading it (getTextInfoSpeech by word: its
// text, stripped unless it is all white space, is one character).
func wordSpelledAt(text []rune, s, e int) (int, bool) {
	if s < 0 || s >= len(text) {
		return 0, false
	}
	w := text[s:min(e, len(text))]
	first := strings.TrimSpace(string(w))
	if allSpace(w) {
		first = string(w)
	}
	if utf8.RuneCountInString(first) != 1 {
		return 0, false
	}
	for i, r := range w {
		if !unicode.IsSpace(r) {
			return s + i, true
		}
	}
	return s, true
}

// wordText is word [s, e) of text as NVDA reads it, without the spaces it
// ends with (speech says nothing for them).
func wordText(text []rune, s, e int) string {
	if s < 0 || s >= len(text) {
		return ""
	}
	return strings.TrimRightFunc(string(text[s:min(e, len(text))]), unicode.IsSpace)
}

// browseWordSpeech is what NVDA says for word [s, e) of line l of buf
// (text): its one character spelled, in its language, as spellCharAt has it
// without the delayed description (that is the character unit's); the word
// otherwise, "blank" past the end.
func browseWordSpeech(a *announcer, buf *vbuf, l int, text []rune, s, e int) []string {
	if s >= len(text) {
		return []string{tr(a, "blank")}
	}
	if at, ok := wordSpelledAt(text, s, e); ok {
		return spellCharAtIn(a, buf, l, text, at, false)
	}
	return []string{wordText(text, s, e)}
}

// chromeWordAt is the word at caret of an editable field's text as Chromium
// gives NVDA it (IA2_TEXT_BOUNDARY_WORD, ax::mojom::TextBoundary::kWordStart
// in ax_platform_node_win.cc's FindBoundary): from the last word start at or
// before caret to the next one (or the line's end). The starts are Blink's
// (AXObject::GetWordBoundariesForText, case 1): the start of each ICU word
// segment that is a word (letters, numbers, underscore) and of each run of
// consecutive punctuation; spaces stay with the word before them:
// "Hello, world." is "Hello", ", ", "world" and "."; "e-mail" is "e", "-" and
// "mail". A caret on a line break is the line break alone (FindBoundary's own
// case). Blink's ax_inline_text_box_test.cc has the same starts for
// punctuation runs. One known difference: Chrome's ICU breaks "example.com"
// at the dot, UAX #29 (here) doesn't.
func chromeWordAt(text []rune, caret int) (int, int) {
	if caret < 0 || caret >= len(text) {
		return caret, caret
	}
	if text[caret] == '\n' {
		return caret, caret + 1
	}
	lineStart, lineEnd := caret, caret
	for lineStart > 0 && text[lineStart-1] != '\n' {
		lineStart--
	}
	for lineEnd < len(text) && text[lineEnd] != '\n' {
		lineEnd++
	}
	line := text[lineStart:lineEnd]
	bounds := uax29WordBounds(line)
	start, end := 0, len(line)
	rel := caret - lineStart
	prev := 0 // the class of the segment before: 0 none, 1 word, 2 space, 3 punctuation
	for i := 0; i+1 < len(bounds); i++ {
		seg := line[bounds[i]:bounds[i+1]]
		class := 3
		if isWordLike(seg) {
			class = 1
		} else if strings.TrimSpace(string(seg)) == "" {
			class = 2
		}
		isStart := class == 1 || class == 3 && prev != 3
		prev = class
		if !isStart {
			continue
		}
		if bounds[i] <= rel {
			start = bounds[i]
		} else {
			end = bounds[i]
			break
		}
	}
	return lineStart + start, lineStart + end
}

// isWordLike reports whether a word segment is a word to Blink (ICU's rule
// status other than UBRK_WORD_NONE): it has a letter, number or underscore.
func isWordLike(seg []rune) bool {
	for _, r := range seg {
		if unicode.IsLetter(r) || unicode.IsNumber(r) || r == '_' {
			return true
		}
	}
	return false
}

// lineWordSpeech is browseWordSpeech for text with no fields (a window's
// line in screen review): its one character spelled, the word otherwise.
func lineWordSpeech(a *announcer, text []rune, s, e int) []string {
	if s >= len(text) {
		return []string{tr(a, "blank")}
	}
	if at, ok := wordSpelledAt(text, s, e); ok {
		return spellChar(a, text, at)
	}
	return []string{wordText(text, s, e)}
}
