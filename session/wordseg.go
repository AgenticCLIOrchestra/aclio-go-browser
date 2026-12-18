package session

import (
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/agenticcliorchestra/aclio-go-browser/nvdalocale"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
	"github.com/agenticcliorchestra/aclio-go-browser/wordseg"
)

// NVDA's word unit, as its TextInfos find it: OffsetsTextInfo._getWordOffsets
// (textInfos/offsets.py) turns NUL and no-break spaces into spaces and asks
// NVDA's WordSegmenter (textUtils/_wordSeg) for the word at the offset with
// the strategy documentNavigation.wordSegmentationStandard picks
// (wordSegFlag, the Document Navigation panel's Word Segmentation Standard;
// see wordUnit):
//
//   - ICU's (IcuWordSegmentationStrategy, icu.calculateWordOffsets): the ICU
//     word segment holding the offset, the spaces after a word kept with it.
//     ICU's segments are Unicode Standard Annex #29's word boundaries with
//     ICU's dictionary segmentation (wordseg.ICUWordBounds): Thai, Lao,
//     Khmer and Burmese are cut into dictionary words ("สวัสดีครับ" is
//     "สวัสดี", "ครับ"), and so are ideographs and kana ("我们是中国人" is
//     "我们", "是", "中国人"). So punctuation is a word of its own: "Hello,
//     world." is "Hello", ", ", "world", "."; "e-mail" is "e", "-", "mail";
//     "don't" and "example.com" are one word each.
//   - cppjieba's (ChineseWordSegmentationStrategy, wordseg.JiebaWordEnds):
//     the word ending at the first of its word ends after the offset, as
//     cppjieba gives them: nothing glued after a word, a space a word of its
//     own ("我们是中国人" is "我们", "是", "中国", "人").
//
// Under Automatic (the default) a line with an ideograph (U+4E00 to
// U+9FFF) and no kana takes cppjieba's words, any other ICU's; under
// Chinese every line takes cppjieba's; under Unicode (ICU), ICU's. But both
// need cppjieba loaded (ChineseWordSegmentationStrategy._lib), which NVDA
// does at start, on NVDA+Control+R or when the Document Navigation panel is saved
// (DocumentNavigationPanel.postSave) only with the standard Chinese, a
// Chinese language for NVDA, Windows or the braille table, or
// initWordSegForUnusedLang; then it stays loaded. The simulated NVDA runs
// in English unless a preset says otherwise, so until it starts or resets with
// Chinese, or the panel saves it, every line takes ICU's words
// (Chinese too, cut by ICU's dictionary). Legacy (Uniscribe) is Windows'
// Uniscribe breaker (ScriptBreak's fWordStop, through nvdaHelper's
// calculateWordOffsets), native code of Windows' with no port: the
// simulation keeps the setting but takes ICU's words for it, and says so
// as the settings dialog saves it.
//
// NVDA's screen review (DisplayModelTextInfo, wordSegFlag NONE) and its
// edit controls (EditTextInfo, pinned to Uniscribe) don't follow the
// setting; the simulation has no screen review text, and object review of
// a window's edit field takes ICU's words for Uniscribe's (see winWordUnit).

// nvdaWordSeg is a WordSegFlag NVDA's WordSegmenter takes.
type nvdaWordSeg int

const (
	wordSegAuto nvdaWordSeg = iota
	wordSegChinese
	wordSegICU
	wordSegUniscribe
)

// The Word Segmentation Standard combo's options (preset's
// NVDAWordSegmentationStandard value), in its order: Default (Automatic),
// Automatic, Chinese, Unicode (ICU), Legacy (Uniscribe).
const (
	wordSegStandardChinese   = 2
	wordSegStandardICU       = 3
	wordSegStandardUniscribe = 4
)

// wordUnit is how NVDA finds a word: its WordSegFlag, and whether cppjieba
// is loaded. The zero wordUnit is NVDA's default, Automatic without
// cppjieba.
type wordUnit struct {
	seg   nvdaWordSeg
	jieba bool
}

// wordUnitOf is st's word unit (OffsetsTextInfo.wordSegFlag): its
// documentNavigation.wordSegmentationStandard, cppjieba loaded once the
// Document Navigation panel saved Chinese. NVDA's default for nil.
func wordUnitOf(st *nvdaState) wordUnit {
	if st == nil {
		return wordUnit{}
	}
	u := wordUnit{jieba: st.jiebaLoaded}
	switch preset.NVDAInertOf(st.settings, preset.NVDAWordSegmentationStandard) {
	case wordSegStandardChinese:
		u.seg = wordSegChinese
	case wordSegStandardICU:
		u.seg = wordSegICU
	case wordSegStandardUniscribe:
		u.seg = wordSegUniscribe
	}
	return u
}

// winWordUnit is the word unit of object review in a window outside the
// page (winreview.go): an object's text is NVDAObjectTextInfo's, an
// OffsetsTextInfo, which follows st's; an edit field's isn't (EditTextInfo
// pins Uniscribe, Chrome's own fields give IA2's words), and ICU's words
// stand in for it, the setting playing no part.
func winWordUnit(st *nvdaState, field bool) wordUnit {
	if field {
		return wordUnit{seg: wordSegICU}
	}
	return wordUnitOf(st)
}

// usesJieba reports whether WordSegmenter._chooseStrategy takes cppjieba's
// words for text under u: with cppjieba loaded, always under Chinese and,
// under Automatic, for text with an ideograph and no kana.
func (u wordUnit) usesJieba(text []rune) bool {
	if !u.jieba {
		return false
	}
	if u.seg == wordSegChinese {
		return true
	}
	if u.seg != wordSegAuto {
		return false
	}
	han := false
	for _, r := range text {
		switch {
		case r >= 0x3040 && r <= 0x30FF:
			return false // kana: Japanese
		case r >= 0x4E00 && r <= 0x9FFF:
			han = true
		}
	}
	return han
}

// nvdaWordOffsets is the word at off of text, [start, end), as u finds it.
// ICU's (calculateWordOffsets): the ICU segment holding off, its start
// moved back over segments of white space (a word before them takes them),
// its end moved on over the white space that follows. cppjieba's
// (getWordOffsetRange): from the word end before off to the first after
// it. At or past the end of the text it is (off, off+1).
func nvdaWordOffsets(u wordUnit, text []rune, off int) (int, int) {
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
	if u.usesJieba(norm) {
		ends := wordseg.JiebaWordEnds(norm)
		i := 0
		for i < len(ends)-1 && ends[i] <= off {
			i++
		}
		if i == 0 {
			return 0, ends[0]
		}
		return ends[i-1], ends[i]
	}
	bounds := wordseg.ICUWordBounds(norm)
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
func nvdaWordIn(u wordUnit, text []rune, lo, hi, off int) (int, int) {
	s, e := nvdaWordOffsets(u, text, off)
	if off >= len(text) {
		return s, e
	}
	return max(s, lo), min(e, hi)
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
// text) under u: nvdaWordIn clipped to its field.
func browseWordAt(u wordUnit, buf *vbuf, l int, text []rune, off int) (int, int) {
	lo, hi := 0, len(text)
	if l >= 0 && l < len(buf.lines) {
		lo, hi = lineFieldBounds(buf, l, off)
	}
	return nvdaWordIn(u, text, lo, hi, off)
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
// punctuation runs. The segments are ICU's with its dictionaries
// (wordseg.ICUWordBounds), as Blink's and ui/accessibility's BreakIterator
// (BREAK_WORD) has them: "ภาษาไทย" is "ภาษา" and "ไทย", "中国" one word
// (ax_text_utils_unittest.cc's ComputeBlinkCompatibleWordBoundaries
// cases); NVDA's Word Segmentation Standard plays no part. One known
// difference: Chrome's ICU breaks "example.com" at the dot, ICU's own word
// rules (here) don't.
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
	bounds := wordseg.ICUWordBounds(line)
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
// line in object review): its one character spelled, the word otherwise.
func lineWordSpeech(a *announcer, text []rune, s, e int) []string {
	if s >= len(text) {
		return []string{tr(a, "blank")}
	}
	if at, ok := wordSpelledAt(text, s, e); ok {
		return spellChar(a, text, at)
	}
	return []string{wordText(text, s, e)}
}

// loadJieba loads cppjieba in st when NVDA would
// (ChineseWordSegmentationStrategy._initCppJieba, run by
// textUtils._wordSeg.initialize at start, in core.resetConfiguration and as
// the Document Navigation panel saves, init false: a language applies only
// at restart): the Word Segmentation Standard is
// Chinese, or NVDA's language is Chinese (zh_*). It never unloads.
func loadJieba(st *nvdaState, init bool) {
	if preset.NVDAInertOf(st.settings, preset.NVDAWordSegmentationStandard) == wordSegStandardChinese {
		st.jiebaLoaded = true
	}
	if !init {
		return // the language applies at restart
	}
	code := nvdalocale.Code(st.locale)
	if i := preset.NVDAInertOf(st.settings, preset.NVDALanguage); i >= 1 && i <= len(nvdaLanguages) {
		code = nvdaLanguages[i-1].lc
	}
	if strings.HasPrefix(code, "zh") {
		st.jiebaLoaded = true
	}
}
