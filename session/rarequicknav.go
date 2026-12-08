package session

import (
	"strings"
	"unicode/utf8"

	"github.com/dlclark/regexp2"

	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// The quick navigation keys that don't find elements (browseMode's
// _quickNavScript): P, the next text paragraph (_iterSimilarParagraph with
// the textParagraphRegex), and N, the text past the next block of links
// (_iterNotLinkBlock).

// textParagraphRegex is NVDA's default textParagraphRegex
// (configDefaults.DEFAULT_TEXT_PARAGRAPH_REGEX): a sentence's end, after a
// letter that isn't a digit (a full stop or ellipsis, perhaps in quotes or
// a closing bracket, perhaps followed by Wikipedia's "[3]", then a space,
// a line break or the end), or a question or exclamation mark, or CJK
// full-width punctuation.
var textParagraphRegex = regexp2.MustCompile(
	`((?<=\w)(?<!\d)["”»)]?[.…]{1,3}["”»)]?(\[\d+\])*(?=[\r\n \x{00A0}]|$)|[?!]|[．！？：；])`, regexp2.Unicode)

// paragraphOf is the first and last line of the paragraph line l is in:
// lines the 100-character limit wrapped belong to one (see vbufLine.wraps).
func paragraphOf(buf *vbuf, l int) (int, int) {
	first, last := l, l
	for first > 0 && buf.lines[first-1].wraps {
		first--
	}
	for last < len(buf.lines)-1 && buf.lines[last].wraps {
		last++
	}
	return first, last
}

// paragraphText is lines first to last's text as the page has it: its
// text runs (Chromium's StaticText names, untrimmed) put together, so "new"
// and the full stop after it are "new.", a line break between lines. The
// lines' own text (lineText) puts a space between every piece instead.
func paragraphText(buf *vbuf, first, last int) string {
	var b strings.Builder
	var raw func(n int)
	raw = func(n int) {
		vn := buf.nodes[n]
		if vn.internal == "StaticText" {
			if vn.ax.Name != nil {
				b.WriteString(vn.ax.Name.Value)
			}
			return
		}
		for _, c := range vn.children {
			raw(c)
		}
	}
	for l := first; l <= last; l++ {
		if l > first {
			b.WriteString("\n")
		}
		for _, s := range buf.lines[l].segs {
			vn := buf.nodes[s.node]
			switch {
			case s.field:
				raw(s.node)
			case vn.internal == "StaticText" && vn.ax.Name != nil && strings.TrimSpace(vn.ax.Name.Value) == s.text:
				b.WriteString(vn.ax.Name.Value)
			default:
				b.WriteString(s.text + " ") // part of a run the line length split, or a list marker
			}
		}
	}
	return b.String()
}

// textParagraphNav moves to the next (or previous) paragraph with a
// sentence's punctuation in it and reads it, as NVDA reads the caret's
// paragraph, or says "no next text paragraph".
func textParagraphNav(a *announcer, buf *vbuf, forward bool) {
	st := a.nvda
	if len(buf.lines) == 0 {
		sayNVDA(a, quickNavError(localeOf(a), "p", forward))
		return
	}
	first, last := paragraphOf(buf, max(0, min(st.line, len(buf.lines)-1)))
	for {
		if forward {
			if last+1 >= len(buf.lines) {
				break
			}
			first, last = paragraphOf(buf, last+1)
		} else {
			if first == 0 {
				break
			}
			first, last = paragraphOf(buf, first-1)
		}
		if ok, _ := textParagraphRegex.MatchString(paragraphText(buf, first, last)); !ok {
			continue
		}
		speakParagraph(a, buf, first, last)
		return
	}
	sayNVDA(a, quickNavError(localeOf(a), "p", forward))
}

// speakParagraph moves the cursor to the start of the paragraph of lines
// first to last and reads it, as _iterSimilarParagraph's item is read
// (OutputReason.CARET, readUnit UNIT_PARAGRAPH).
func speakParagraph(a *announcer, buf *vbuf, first, last int) {
	st := a.nvda
	var segs []vbufSeg
	for l := first; l <= last; l++ {
		segs = append(segs, buf.lines[l].segs...)
	}
	items, stack := speakSegsMarks(localeOf(a), buf, segs, nodesOf(buf, st.stack), preset.BrowseCaret, &st.cell, &st.format)
	sayNVDA(a, items...)
	st.stack = backendIDs(buf, stack)
	setCursor(st, buf, first, 0)
}

// bufPos is a place in the buffer: a line and a character offset in it.
type bufPos struct{ line, offset int }

// before reports whether p comes before q.
func before(p, q bufPos) bool {
	return p.line < q.line || (p.line == q.line && p.offset < q.offset)
}

// distance is how many characters lie from p to q, a line break counting
// one.
func distance(buf *vbuf, p, q bufPos) int {
	if p.line == q.line {
		return q.offset - p.offset
	}
	n := utf8.RuneCountInString(lineText(buf.lines[p.line])) + 1 - p.offset
	for l := p.line + 1; l < q.line; l++ {
		n += utf8.RuneCountInString(lineText(buf.lines[l])) + 1
	}
	return n + q.offset
}

// nodeSpan is where node n's text starts and ends.
func nodeSpan(buf *vbuf, n int) (start, end bufPos, ok bool) {
	l, ok := buf.lineOf[n]
	if !ok {
		return bufPos{}, bufPos{}, false
	}
	start = bufPos{l, segOffset(buf, l, n)}
	end = start
	for ; l < len(buf.lines); l++ {
		off, inside := 0, false
		for _, s := range buf.lines[l].segs {
			w := utf8.RuneCountInString(s.text)
			if buf.isInside(s.node, n) {
				inside = true
				end = bufPos{l, off + w}
			}
			if s.text != "" {
				off += w + 1
			}
		}
		if !inside && l > start.line {
			break
		}
	}
	return start, end, true
}

// notLinkBlockNav skips past the next (or previous) block of links: to the
// text after a link that runs at least 30 characters before the next link
// (NOT_LINK_BLOCK_MIN_LEN), reading from there to the end of its line (or
// the next link), or says "no more text after a block of links".
func notLinkBlockNav(a *announcer, buf *vbuf, forward bool) {
	st := a.nvda
	cur := bufPos{st.line, st.offset}
	type span struct{ start, end bufPos }
	var links []span
	for _, n := range buf.order {
		if !quickNavMatch(buf, n, quickNavKeys["k"]) {
			continue
		}
		s, e, ok := nodeSpan(buf, n)
		if !ok {
			continue
		}
		if forward && before(cur, s) || !forward && before(s, cur) {
			links = append(links, span{s, e})
		}
	}
	if !forward {
		for i, j := 0, len(links)-1; i < j; i, j = i+1, j-1 {
			links[i], links[j] = links[j], links[i]
		}
	}
	for i := 0; i+1 < len(links); i++ {
		// Forward, the text from this link's end to the next one's start;
		// backward, from the earlier link's end to this one's start.
		from, to := links[i].end, links[i+1].start
		if !forward {
			from, to = links[i+1].end, links[i].start
		}
		if distance(buf, from, to) < 30 {
			continue
		}
		readFrom(a, buf, from, to)
		return
	}
	sayNVDA(a, quickNavError(localeOf(a), "n", forward))
}

// readFrom moves the cursor to the text at from (on the next line when from
// ends one) and reads its line from there, up to to.
func readFrom(a *announcer, buf *vbuf, from, to bufPos) {
	st := a.nvda
	l, off := from.line, from.offset
	if off >= utf8.RuneCountInString(lineText(buf.lines[l])) && l+1 < len(buf.lines) {
		l, off = l+1, 0
	}
	var segs []vbufSeg
	pos := 0
	for _, s := range buf.lines[l].segs {
		w := utf8.RuneCountInString(s.text)
		if (bufPos{l, pos}) == to || before(to, bufPos{l, pos}) {
			break
		}
		if pos+w > off || (w == 0 && pos >= off) {
			segs = append(segs, s)
		}
		if s.text != "" {
			pos += w + 1
		}
	}
	items, stack := speakSegsMarks(localeOf(a), buf, segs, nodesOf(buf, st.stack), preset.BrowseQuickNav, &st.cell, &st.format)
	sayNVDA(a, items...)
	st.stack = backendIDs(buf, stack)
	setCursor(st, buf, l, off)
}
