package session

import (
	"strings"
	"unicode/utf8"

	"github.com/rivo/uniseg"

	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// Moving by paragraph (Control+ArrowDown / ArrowUp) and by sentence
// (Alt+ArrowDown / ArrowUp) in browse mode, as NVDA's cursorManager does it
// (_caretMovementScriptHelper with UNIT_PARAGRAPH and UNIT_SENTENCE): the
// cursor goes to the start of the next or previous unit and NVDA reads the
// whole unit; at either end of the document it stays, reading the unit it
// is in again. NVDA's paragraph (its default "application" paragraph style,
// virtualBuffers' _getParagraphOffsets) is a line without the maximum line
// length: a run of lines, each but the last cut at that length
// (vbufLine.wraps). Its sentences (OffsetsTextInfo._getSentenceOffsets) are
// ICU's (UAX #29) over the paragraph's text, so a sentence never runs on
// into the next paragraph.

// paraFirst is the first line of line l's paragraph.
func paraFirst(buf *vbuf, l int) int {
	for l > 0 && buf.lines[l-1].wraps {
		l--
	}
	return l
}

// paraLast is the last line of line l's paragraph.
func paraLast(buf *vbuf, l int) int {
	for l < len(buf.lines)-1 && buf.lines[l].wraps {
		l++
	}
	return l
}

// moveParagraph moves the cursor to the start of the next (or previous)
// paragraph and reads it.
func moveParagraph(a *announcer, buf *vbuf, forward bool) {
	st := a.nvda
	if nvdaSettingsOf(st).ParagraphStyle == preset.NVDAParagraphMultiLineBreak {
		moveMultiLineBreakParagraph(a, buf, forward)
		return
	}
	p := paraFirst(buf, st.line)
	switch {
	case forward && paraLast(buf, p)+1 < len(buf.lines):
		p = paraLast(buf, p) + 1
	case !forward && p > 0:
		p = paraFirst(buf, p-1)
	}
	sayRange(a, buf, p, 0, paraLast(buf, p), -1, false)
}

// paragraphSearchLines is how many lines NVDA searches for a paragraph
// before giving up (paragraphHelper's MAX_LINES).
const paragraphSearchLines = 250

// moveMultiLineBreakParagraph moves by NVDA's "multiple line breaks"
// paragraph style (paragraphHelper's moveToMultiLineBreakParagraph): to
// the next (or previous) run of lines after a blank line, read as plain
// text, its lines up to the next blank line; with none, "No next
// paragraph" / "No previous paragraph". A page's browse mode lines are
// seldom blank (an empty table cell's are), so there is often none.
func moveMultiLineBreakParagraph(a *announcer, buf *vbuf, forward bool) {
	st := a.nvda
	blank := func(l int) bool { return strings.TrimSpace(lineText(buf.lines[l])) == "" }
	step := 1
	if !forward {
		step = -1
	}
	l, moved, lookingForBlank := st.line, false, true
	for n := 0; n < paragraphSearchLines; n++ {
		if lookingForBlank && blank(l) {
			lookingForBlank = false
		}
		if !lookingForBlank && !blank(l) {
			moved = true
			break
		}
		if l+step < 0 || l+step >= len(buf.lines) {
			break
		}
		l += step
	}
	if moved && !forward {
		// To the top of the paragraph found.
		for l > 0 && !blank(l-1) {
			l--
		}
	}
	if !moved {
		if forward {
			messageNVDA(a, tr(a, "No next paragraph"))
		} else {
			messageNVDA(a, tr(a, "No previous paragraph"))
		}
		return
	}
	setCursor(st, buf, l, 0)
	var lines []string
	for i := l; i < len(buf.lines) && i-l < paragraphSearchLines && !blank(i); i++ {
		lines = append(lines, strings.TrimSpace(lineText(buf.lines[i])))
	}
	sayNVDA(a, strings.Join(lines, "\n"))
}

// sentences are the rune offsets where text's sentences start (UAX #29;
// trailing spaces belong to the sentence they follow), and its length.
func sentences(text string) []int {
	starts := []int{}
	pos, state := 0, -1
	for rest := text; rest != ""; {
		var s string
		s, rest, state = uniseg.FirstSentenceInString(rest, state)
		starts = append(starts, pos)
		pos += utf8.RuneCountInString(s)
	}
	return append(starts, pos)
}

// sentenceAt is the sentence at offset off of the paragraph starting at
// line p (its offsets in the paragraph's text: a wrapped line goes on after
// a space), and the paragraph's text.
func sentenceAt(buf *vbuf, p, off int) (int, int, []rune) {
	var text []rune
	for l := p; l <= paraLast(buf, p); l++ {
		if l > p {
			text = append(text, ' ')
		}
		text = append(text, []rune(lineText(buf.lines[l]))...)
	}
	bounds := sentences(string(text))
	for i := 0; i+1 < len(bounds); i++ {
		if off < bounds[i+1] || i+2 == len(bounds) {
			return bounds[i], bounds[i+1], text
		}
	}
	return 0, len(text), text
}

// paraPos is the line and offset of offset off in the text of the
// paragraph starting at line p (a wrapped line's space counts as the next
// line's start).
func paraPos(buf *vbuf, p, off int) (int, int) {
	for l := p; l < paraLast(buf, p); l++ {
		n := utf8.RuneCountInString(lineText(buf.lines[l]))
		if off < n {
			return l, off
		}
		off -= n + 1
	}
	return paraLast(buf, p), max(off, 0)
}

// moveSentence moves the cursor to the start of the next (or previous)
// sentence and reads it.
func moveSentence(a *announcer, buf *vbuf, forward bool) {
	st := a.nvda
	p := paraFirst(buf, st.line)
	off := st.offset
	for l := p; l < st.line; l++ {
		off += utf8.RuneCountInString(lineText(buf.lines[l])) + 1
	}
	start, end, text := sentenceAt(buf, p, off)
	switch {
	case forward && end < len(text):
		start, end, _ = sentenceAt(buf, p, end)
	case forward && paraLast(buf, p)+1 < len(buf.lines):
		p = paraLast(buf, p) + 1
		start, end, _ = sentenceAt(buf, p, 0)
	case !forward && start > 0:
		start, end, _ = sentenceAt(buf, p, start-1)
	case !forward && p > 0:
		p = paraFirst(buf, p-1)
		_, _, prev := sentenceAt(buf, p, 0)
		start, end, _ = sentenceAt(buf, p, max(len(prev)-1, 0))
	}
	l0, o0 := paraPos(buf, p, start)
	l1, o1 := paraPos(buf, p, end)
	if o1 == 0 && l1 > l0 {
		l1, o1 = l1-1, -1 // the sentence ends with line l1-1
	}
	sayRange(a, buf, l0, o0, l1, o1, true)
}

// chunkRange is a reading chunk: from offset o0 of line l0 to offset o1 of
// line l1 (-1: its end).
type chunkRange struct {
	l0, o0, l1, o1 int
}

// readingChunks are say all's reading chunks from offset off of line l to
// the end of line stop, by the buffer's sayAllReadingUnit: sentences (the
// default) over each paragraph (across wrapped lines, cut at stop), the
// paragraphs themselves, or the lines; the first from off on.
func readingChunks(buf *vbuf, l, off, stop int) []chunkRange {
	unit := preset.NVDASayAllSentence
	if buf.settings != nil && buf.settings.SayAllReadingUnit != "" {
		unit = buf.settings.SayAllReadingUnit
	}
	var out []chunkRange
	for l <= stop && l < len(buf.lines) {
		p, last := paraFirst(buf, l), min(paraLast(buf, l), stop)
		switch unit {
		case preset.NVDASayAllLine:
			out = append(out, chunkRange{l, off, l, -1})
			l, off = l+1, 0
			continue
		case preset.NVDASayAllParagraph:
			out = append(out, chunkRange{l, off, last, -1})
			l, off = last+1, 0
			continue
		}
		pOff := off // the offset in the paragraph's text
		for i := p; i < l; i++ {
			pOff += utf8.RuneCountInString(lineText(buf.lines[i])) + 1
		}
		_, end, text := sentenceAt(buf, p, pOff)
		l1, o1 := last, -1
		if end < len(text) {
			l1, o1 = paraPos(buf, p, end)
		}
		if end >= len(text) || l1 > last {
			out = append(out, chunkRange{l, off, last, -1})
			l, off = last+1, 0
			continue
		}
		if o1 == 0 && l1 > l {
			out = append(out, chunkRange{l, off, l1 - 1, -1}) // the sentence ends with line l1-1
		} else {
			out = append(out, chunkRange{l, off, l1, o1})
		}
		l, off = l1, o1
	}
	return out
}

// rangeSegs are the segments from offset o0 of line l0 to offset o1 of
// line l1 (-1: its end), cut as lineSegs cuts them.
func rangeSegs(buf *vbuf, l0, o0, l1, o1 int) []vbufSeg {
	var segs []vbufSeg
	for l := l0; l <= l1; l++ {
		from, to := 0, -1
		if l == l0 {
			from = o0
		}
		if l == l1 {
			to = o1
		}
		segs = append(segs, lineSegs(buf, l, from, to)...)
	}
	return segs
}

// sayRange reads from offset o0 of line l0 to offset o1 of line l1 (-1:
// its end), announcing the containers entered on the way, and moves the
// cursor to its start. A field read as one piece (a link) is read whole
// when any of it is in the range. With errors false (a paragraph, which
// NVDA reads without spelling errors: speakTextInfo's reportSpellingErrors2
// at 0 for the caret moving by paragraph), spelling and grammar errors
// aren't read, nor kept as where speech ended.
func sayRange(a *announcer, buf *vbuf, l0, o0, l1, o1 int, errors bool) {
	st := a.nvda
	if !errors {
		saved := buf.settings
		set := preset.NVDADefaults()
		if saved != nil {
			set = *saved
		}
		set.ReportSpellingErrors = false
		buf.settings = &set
		defer func() {
			buf.settings = saved
			st.format.last.SpellingError, st.format.last.GrammarError = false, false
		}()
	}
	items, stack := speakSegsMarks(localeOf(a), buf, rangeSegs(buf, l0, o0, l1, o1), nodesOf(buf, st.stack), preset.BrowseCaret, &st.cell, &st.format)
	sayNVDA(a, items...)
	nvdaBrailleLine(a, buf, l0, max(o0, 0), true) // NVDA's braille display, when on, the line once (nvdabraille.go)
	st.stack = backendIDs(buf, stack)
	setCursor(st, buf, l0, o0)
}

// lineSegs are line l's segments from offset from to offset to (-1: the
// line's end), text cut at both ends, a field whole.
func lineSegs(buf *vbuf, l, from, to int) []vbufSeg {
	return lineSegsCut(buf, l, from, to, false)
}

// lineSegsCut is lineSegs with a field's text cut too when cutFields is set
// (NVDA's buffer holds a link's text as text), the field kept.
func lineSegsCut(buf *vbuf, l, from, to int, cutFields bool) []vbufSeg {
	var out []vbufSeg
	pos := 0 // where s starts in the line's text (segOffset's count)
	for _, s := range buf.lines[l].segs {
		n := utf8.RuneCountInString(s.text)
		end := pos + n
		in := (to < 0 || pos < to) && (end > from || n == 0 && pos >= from)
		if in && (cutFields || !s.field) && n > 0 {
			cutFrom, cutTo := max(from-pos, 0), n
			if to >= 0 {
				cutTo = min(n, to-pos)
			}
			if cutFrom > 0 || cutTo < n { // a whole one stays as it is (an empty cell's space)
				s.text = strings.TrimRight(string([]rune(s.text)[cutFrom:cutTo]), " ")
				s.at += cutFrom
				s.cut = s.field
				in = s.text != ""
			}
		}
		if in {
			out = append(out, s)
		}
		if n > 0 {
			pos += n + 1
		}
	}
	return out
}
