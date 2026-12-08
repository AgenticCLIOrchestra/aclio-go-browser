package session

import (
	"unicode/utf8"

	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// Browse mode's unbound quick navigation scripts that move by text rather
// than by element (browseMode.py), bound with NVDASettings.Gestures:
//
//   - verticalParagraph (_iterSimilarParagraph with info.location[0]): the
//     next (or previous) paragraph whose left edge on screen is the current
//     paragraph's, read as the caret's paragraph (OutputReason.CARET,
//     readUnit UNIT_PARAGRAPH). The left edge is that of the object at the
//     paragraph's start (TextInfo.location, NVDAObjectAtStart's): the
//     buffer's field there, in screen pixels as NVDA+Numpad Delete takes
//     them (rectOf). A paragraph with no location matches one with none.
//   - sameStyle and differentStyle (_iterTextStyle): from the style of the
//     text at the cursor (going back, of the character at it), past the rest
//     of the text in that style (_expandStyle, across paragraphs), to the
//     next run of text in the same style, or in another one, read whole as
//     the caret's text is (OutputReason.CARET). A paragraph's text is split
//     into runs of the same style (_extractStyles, _mergeIdenticalStyles); a
//     run reaching the paragraph's edge goes on into the next paragraphs
//     while their text keeps its style. The search gives up after 1000
//     paragraphs, as NVDA's does.
//
// A style is browseMode's STYLE_ATTRIBUTES of the text's format field:
// font, size, color, background color, bold, italic, underline,
// strikethrough and marked (a highlight, or text in a <mark>, which NVDA
// makes marked from its MARKED_CONTENT role). _extractStyles turns every
// font setting on whatever the user's are, so the formatting is the one
// NVDA+F reads (textFormatsOf), taken here when the buffer hasn't it (with
// every font setting off, NVDA's default). Text without IA2 text attributes
// (an image's name, a control with no text, which gecko_ia2 renders as text
// of its own) has an empty style.

// textStyle is the style sameStyle and differentStyle compare.
type textStyle struct {
	has                                     bool // the text has a format of its own (IA2 text attributes)
	family                                  string
	sizePt                                  float64
	color, background                       preset.RGB
	bold, italic, underline, strike, marked bool
}

// styleOf is f's style, marked or not.
func styleOf(f preset.TextFormat, marked bool) textStyle {
	return textStyle{has: true, family: f.FontFamily, sizePt: f.FontSizePt, color: f.Color, background: f.Background,
		bold: f.Bold, italic: f.Italic, underline: f.Underline, strike: f.Strike, marked: marked}
}

// stylePiece is a run of a line's text in one style: where it starts in
// the line (as the cursor counts) and how many characters it has.
type stylePiece struct {
	line, off, n int
	style        textStyle
}

func (p stylePiece) start() bufPos { return bufPos{p.line, p.off} }
func (p stylePiece) end() bufPos   { return bufPos{p.line, p.off + p.n} }

// styleSource gives the buffer's text its styles: each text node's format
// from the buffer, or, when the buffer took none, from the page, taken
// once.
type styleSource struct {
	a       *announcer
	buf     *vbuf
	formats map[int]preset.TextFormat // the page's, by backendDOMNodeId
	fetched bool
	elems   map[int]*preset.TextFormat // elements' own (a list marker's item), by backendDOMNodeId
	paras   map[int][]stylePiece       // by the paragraph's first line
}

// textFormat is text node n's format, and whether it has one.
func (ss *styleSource) textFormat(n int) (preset.TextFormat, bool) {
	vn := ss.buf.nodes[n]
	if vn.format != nil {
		return *vn.format, true
	}
	if !ss.fetched {
		ss.fetched = true
		if ss.a.cdp != nil {
			ss.formats = textFormatsOf(ss.a.cdp)
		}
	}
	f, ok := ss.formats[vn.ax.BackendNodeID]
	return f, ok
}

// elementFormat is the format of the element node n is, or is in (its
// nearest ancestor with a DOM node), as formatJS takes it.
func (ss *styleSource) elementFormat(n int) (preset.TextFormat, bool) {
	buf := ss.buf
	for n >= 0 && buf.nodes[n].ax.BackendNodeID == 0 {
		n = buf.nodes[n].parent
	}
	if n < 0 || ss.a.cdp == nil {
		return preset.TextFormat{}, false
	}
	id := buf.nodes[n].ax.BackendNodeID
	if f, ok := ss.elems[id]; ok {
		if f == nil {
			return preset.TextFormat{}, false
		}
		return *f, true
	}
	if ss.elems == nil {
		ss.elems = map[int]*preset.TextFormat{}
	}
	var f *preset.TextFormat
	if obj, err := resolveBackend(ss.a.cdp, id, reportGroup); err == nil {
		if callOn(ss.a, obj, formatJS, &f) != nil {
			f = nil
		}
	}
	ss.elems[id] = f
	if f == nil {
		return preset.TextFormat{}, false
	}
	return *f, true
}

// inMark reports whether node n is in a <mark> (or role="mark"): NVDA's
// MARKED_CONTENT, which _extractStyles makes marked.
func inMark(buf *vbuf, n int) bool {
	for ; n >= 0; n = buf.nodes[n].parent {
		if buf.nodes[n].field.Role == "mark" {
			return true
		}
	}
	return false
}

// firstStaticText is the first text node in node n (n itself included), or -1.
func firstStaticText(buf *vbuf, n int) int {
	if buf.nodes[n].internal == "StaticText" {
		return n
	}
	for _, c := range buf.nodes[n].children {
		if t := firstStaticText(buf, c); t >= 0 {
			return t
		}
	}
	return -1
}

// segPieces are segment s's runs of text in one style, s starting at
// offset pos of line l.
func (ss *styleSource) segPieces(l, pos int, s vbufSeg) []stylePiece {
	buf := ss.buf
	vn := buf.nodes[s.node]
	n := utf8.RuneCountInString(s.text)
	mark := inMark(buf, s.node)
	switch {
	case !s.field && vn.internal == "StaticText":
		// Text, split where its highlights start and end.
		f, ok := ss.textFormat(s.node)
		style := func(i int) textStyle {
			marked := mark || marksAt(buf, s.node, s.at+i).marked
			if !ok {
				return textStyle{marked: marked}
			}
			return styleOf(f, marked)
		}
		var out []stylePiece
		start := 0
		for i := 1; i <= n; i++ {
			if i == n || style(i) != style(start) {
				out = append(out, stylePiece{l, pos + start, i - start, style(start)})
				start = i
			}
		}
		return out
	case vn.internal == "ListMarker":
		// A list marker's text has its list item's style (::marker inherits
		// it).
		if f, ok := ss.elementFormat(vn.parent); ok {
			return []stylePiece{{l, pos, n, styleOf(f, mark)}}
		}
	default:
		// A field read as one piece: its text's style (a link's, a
		// button's).
		if t := firstStaticText(buf, s.node); t >= 0 {
			if f, ok := ss.textFormat(t); ok {
				return []stylePiece{{l, pos, n, styleOf(f, mark || marksAt(buf, t, 0).marked)}}
			}
		}
	}
	return []stylePiece{{l, pos, n, textStyle{marked: mark}}}
}

// pieces are the runs of text in one style of the paragraph of lines first
// to last, in order.
func (ss *styleSource) pieces(first, last int) []stylePiece {
	if p, ok := ss.paras[first]; ok {
		return p
	}
	var out []stylePiece
	for l := first; l <= last; l++ {
		pos := 0
		for _, s := range ss.buf.lines[l].segs {
			if s.text == "" {
				continue
			}
			out = append(out, ss.segPieces(l, pos, s)...)
			pos += utf8.RuneCountInString(s.text) + 1
		}
	}
	if ss.paras == nil {
		ss.paras = map[int][]stylePiece{}
	}
	ss.paras[first] = out
	return out
}

// maxStyleParagraphs is how many paragraphs _iterTextStyle and
// _expandStyle go through (their MAX_ITER_LIMIT).
const maxStyleParagraphs = 1000

// expandForward follows text of style that runs to end, the end of the
// paragraph of lines first to last, into the paragraphs after it
// (_expandStyle): where it ends, and the paragraph and piece where the text
// after it starts (ok false at the document's end).
func (ss *styleSource) expandForward(first, last int, style textStyle, end bufPos) (bufPos, int, int, int, bool) {
	buf := ss.buf
	for range maxStyleParagraphs {
		if last+1 >= len(buf.lines) {
			return end, 0, 0, 0, false
		}
		first, last = paragraphOf(buf, last+1)
		pcs := ss.pieces(first, last)
		k := 0
		for k < len(pcs) && pcs[k].style == style {
			k++
		}
		if k > 0 {
			end = pcs[k-1].end()
		}
		if k < len(pcs) {
			return end, first, last, k, true
		}
	}
	if last+1 >= len(buf.lines) {
		return end, 0, 0, 0, false
	}
	first, last = paragraphOf(buf, last+1)
	return end, first, last, 0, true
}

// expandBackward is expandForward going back from start, the start of the
// paragraph of lines first to last: where the text of style starts, and the
// paragraph and the last piece of the text before it.
func (ss *styleSource) expandBackward(first, last int, style textStyle, start bufPos) (bufPos, int, int, int, bool) {
	buf := ss.buf
	for range maxStyleParagraphs {
		if first == 0 {
			return start, 0, 0, 0, false
		}
		first, last = paragraphOf(buf, first-1)
		pcs := ss.pieces(first, last)
		k := len(pcs) - 1
		for k >= 0 && pcs[k].style == style {
			k--
		}
		if k < len(pcs)-1 {
			start = pcs[k+1].start()
		}
		if k >= 0 {
			return start, first, last, k, true
		}
	}
	if first == 0 {
		return start, 0, 0, 0, false
	}
	first, last = paragraphOf(buf, first-1)
	return start, first, last, len(ss.pieces(first, last)) - 1, true
}

// findStyleRun is _iterTextStyle's first item from cur: the next (or
// previous) run of text whose style is the one at cur (same) or another,
// from its start to its end.
func (ss *styleSource) findStyleRun(cur bufPos, same, forward bool) (bufPos, bufPos, bool) {
	buf := ss.buf
	first, last := paragraphOf(buf, cur.line)
	pcs := ss.pieces(first, last)
	if forward {
		// The style at the cursor, and past the rest of its text.
		idx := -1
		for i, p := range pcs {
			if before(cur, p.end()) {
				idx = i
				break
			}
		}
		if idx < 0 {
			return bufPos{}, bufPos{}, false // no text from the cursor to the paragraph's end
		}
		initial := pcs[idx].style
		k := idx
		for k < len(pcs) && pcs[k].style == initial {
			k++
		}
		if k == len(pcs) {
			var ok bool
			if _, first, last, k, ok = ss.expandForward(first, last, initial, pcs[k-1].end()); !ok {
				return bufPos{}, bufPos{}, false
			}
		}
		for range maxStyleParagraphs {
			pcs = ss.pieces(first, last)
			for i := k; i < len(pcs); {
				j := i + 1
				for j < len(pcs) && pcs[j].style == pcs[i].style {
					j++
				}
				if (pcs[i].style == initial) == same {
					start, end := pcs[i].start(), pcs[j-1].end()
					if j == len(pcs) {
						end, _, _, _, _ = ss.expandForward(first, last, pcs[i].style, end)
					}
					return start, end, true
				}
				i = j
			}
			if last+1 >= len(buf.lines) {
				break
			}
			first, last = paragraphOf(buf, last+1)
			k = 0
		}
		return bufPos{}, bufPos{}, false
	}
	// Going back, the style of the character at the cursor.
	idx := -1
	for i, p := range pcs {
		if !before(cur, p.start()) {
			idx = i
		}
	}
	if idx < 0 {
		return bufPos{}, bufPos{}, false
	}
	initial := pcs[idx].style
	k := idx
	for k >= 0 && pcs[k].style == initial {
		k--
	}
	if k < 0 {
		var ok bool
		if _, first, last, k, ok = ss.expandBackward(first, last, initial, pcs[0].start()); !ok {
			return bufPos{}, bufPos{}, false
		}
	}
	for range maxStyleParagraphs {
		pcs = ss.pieces(first, last)
		for j := k; j >= 0; {
			i := j
			for i > 0 && pcs[i-1].style == pcs[j].style {
				i--
			}
			if (pcs[j].style == initial) == same {
				start, end := pcs[i].start(), pcs[j].end()
				if i == 0 {
					start, _, _, _, _ = ss.expandBackward(first, last, pcs[j].style, start)
				}
				return start, end, true
			}
			j = i - 1
		}
		if first == 0 {
			break
		}
		first, last = paragraphOf(buf, first-1)
		k = len(ss.pieces(first, last)) - 1
	}
	return bufPos{}, bufPos{}, false
}

// styleNav runs sameStyle (same) or differentStyle: it moves to the start
// of the next (or previous) run of text in the cursor's style, or in
// another, and reads it, or says "No next same style text".
func styleNav(a *announcer, buf *vbuf, same, forward bool) {
	item := "differentStyle"
	if same {
		item = "sameStyle"
	}
	st := a.nvda
	if len(buf.lines) == 0 {
		sayNVDA(a, gestureError(localeOf(a), item, forward))
		return
	}
	if a.cdp != nil {
		defer a.cdp.Send("Runtime.releaseObjectGroup", map[string]any{"objectGroup": reportGroup}) //nolint:errcheck // best-effort cleanup
	}
	ss := &styleSource{a: a, buf: buf}
	start, end, ok := ss.findStyleRun(bufPos{st.line, st.offset}, same, forward)
	if !ok {
		sayNVDA(a, gestureError(localeOf(a), item, forward))
		return
	}
	sayRange(a, buf, start.line, start.offset, end.line, end.offset, true)
}

// maxSimilarParagraphs is how many paragraphs _iterSimilarParagraph goes
// through (MAX_ITERATIONS_FOR_SIMILAR_PARAGRAPH).
const maxSimilarParagraphs = 100_000

// screenX is a paragraph's left edge on screen, in pixels; ok is false
// when it has no location (NVDA's None).
type screenX struct {
	x  int
	ok bool
}

// paragraphX is the left edge on screen of the paragraph starting at line
// first: of the object at its start, the deepest element of the buffer
// there (a <p>, a link; not the text, which isn't an object to NVDA, nor an
// element Chromium leaves out of its tree, as a <b>).
func paragraphX(a *announcer, buf *vbuf, first int) screenX {
	segs := buf.lines[first].segs
	if len(segs) == 0 || a.cdp == nil {
		return screenX{}
	}
	n := segs[0].node
	for n >= 0 && (buf.nodes[n].ax.BackendNodeID == 0 || buf.nodes[n].ax.Ignored ||
		buf.nodes[n].internal == "StaticText" || buf.nodes[n].internal == "InlineTextBox") {
		n = buf.nodes[n].parent
	}
	if n < 0 {
		return screenX{}
	}
	id, err := resolveBackend(a.cdp, buf.nodes[n].ax.BackendNodeID, reportGroup)
	if err != nil {
		return screenX{}
	}
	r, err := rectOf(a, id)
	if err != nil || !r.OK {
		return screenX{}
	}
	return screenX{int(r.X), true}
}

// verticalParagraphNav moves to the next (or previous) paragraph whose
// left edge on screen is the current paragraph's and reads it, or says "no
// next vertically aligned paragraph".
func verticalParagraphNav(a *announcer, buf *vbuf, forward bool) {
	st := a.nvda
	if len(buf.lines) == 0 {
		sayNVDA(a, gestureError(localeOf(a), "verticalParagraph", forward))
		return
	}
	if a.cdp != nil {
		defer a.cdp.Send("Runtime.releaseObjectGroup", map[string]any{"objectGroup": reportGroup}) //nolint:errcheck // best-effort cleanup
	}
	first, last := paragraphOf(buf, max(0, min(st.line, len(buf.lines)-1)))
	want := paragraphX(a, buf, first)
	for range maxSimilarParagraphs {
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
		if paragraphX(a, buf, first) == want {
			speakParagraph(a, buf, first, last)
			return
		}
	}
	sayNVDA(a, gestureError(localeOf(a), "verticalParagraph", forward))
}
