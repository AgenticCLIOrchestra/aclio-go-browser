package session

import (
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// The Braille panel's presentation settings, with Preset.NVDABraille on
// (NVDASettings' BrailleShowCursor, BrailleCursorShapeFocus /
// BrailleCursorShapeReview, BrailleShowSelection,
// BrailleFocusContextPresentation, BrailleTextWrap,
// BrailleUnicodeNormalization, BrailleReviewRoutingMovesSystemCaret,
// BrailleReadByParagraph, BrailleParagraphStartMarker and
// BrailleFontFormattingDisplay), and what their scripts do to what the
// display shows:
//
//   - fontFormattingDisplay Tags: each line has the formatting tags
//     (preset.NVDABrailleFormattingTags) before the text whose formatting
//     changed (nvdaBrailleLineCells, nvdaBrailleFieldTags).
//   - The cursor's cell is marked with the tether's shape, or not at all
//     with showCursor off (brailleHandler._displayWithCursor); a
//     selection's cells with SELECTION_SHAPE unless showSelection is
//     disabled (Region.update).
//   - focusContextPresentation (preset.NVDABrailleFocusRegions,
//     nvdaBrailleFocusWindow): "changedContext" shows the focus ancestors
//     that changed, "fill" and "scroll" all of them, "scroll" the window on
//     the focus object (BrailleBuffer.focus).
//   - unicodeNormalization enabled: the main buffer and messages are
//     normalised (nvdaBrailleNormalize), each cell mapped back to the text
//     it came from (UnicodeNormalizationOffsetConverter).
//   - readByParagraph: browse mode's, review's and a focused field's
//     reading unit is the paragraph (TextInfoRegion._getReadingUnit), the
//     marker before it (getFormatFieldBraille's getParagraphStartMarker);
//     the line keys move by paragraph.
//   - reviewRoutingMovesSystemCaret: routing the review cursor in browse
//     mode's document moves its caret there too (ReviewTextInfoRegion's
//     _routeToTextInfo, _routingShouldMoveSystemCaret).
//   - textWrap (preset.NVDABrailleWindowEndIn, preset.NVDABrailleWindowBack):
//     where each window of the main buffer and of a message ends, with or
//     without the continuation mark, and where scrolling back starts
//     (_calculateWindowRowBufferOffsets, _set_windowEndPos); the scroll
//     keys and routing keys follow those windows.

// nvdaBrailleNormalizer is UnicodeNormalizationOffsetConverter over a
// text's runes: the normalised text, and for each of its runes the rune of
// the text it came from (encodedToStrOffsets), for each rune of the text
// the normalised rune it went to (strToEncodedOffsets). The text is split
// where normalization may break it (its characters' boundaries); a part
// that normalises to itself maps one to one, any other wholly to the
// other's start.
type nvdaBrailleNormalizer struct {
	out            []rune
	toOrig, toNorm []int
}

// nvdaBrailleNormalizeRunes normalises in as textUtils.unicodeNormalize
// does (unicodeNormalize), with its offsets.
func nvdaBrailleNormalizeRunes(in []rune) nvdaBrailleNormalizer {
	var n nvdaBrailleNormalizer
	for i := 0; i < len(in); {
		j := i + 1
		for j < len(in) && !norm.NFKC.PropertiesString(string(in[j])).BoundaryBefore() {
			j++
		}
		part := []rune(unicodeNormalize(string(in[i:j])))
		if string(part) == string(in[i:j]) {
			for k := range part {
				n.toOrig = append(n.toOrig, i+k)
				n.toNorm = append(n.toNorm, len(n.out)+k)
			}
		} else {
			for range part {
				n.toOrig = append(n.toOrig, i)
			}
			for range in[i:j] {
				n.toNorm = append(n.toNorm, len(n.out))
			}
		}
		n.out = append(n.out, part...)
		i = j
	}
	return n
}

// nvdaBrailleNormalizes reports whether a's NVDA braille display
// normalises what it shows (braille.unicodeNormalization enabled).
func nvdaBrailleNormalizes(a *announcer) bool {
	return preset.NVDABrailleNormalizes(nvdaSettingsOf(a.nvda))
}

// nvdaBrailleNormalizeText is a braille message's text as the display
// shows it: normalised with braille.unicodeNormalization enabled.
func nvdaBrailleNormalizeText(a *announcer, text string) string {
	if !nvdaBrailleNormalizes(a) || isUnicodeNormalized(text) {
		return text
	}
	return unicodeNormalize(text)
}

// isUnicodeNormalized is textUtils.isUnicodeNormalized.
func isUnicodeNormalized(text string) bool {
	return unicodeNormalize(text) == text
}

// nvdaBrailleNormalize is w as the display holds it with
// braille.unicodeNormalization enabled (Region.update's
// UnicodeNormalizationOffsetConverter): its cells normalised, its regions,
// their offsets, the cursor, the selection and hardLeft moved to the cells
// they went to, the row of shapes under the cells they came from (the
// cursor's under its own cell alone). w as it is with normalization off or
// nothing to normalise.
func nvdaBrailleNormalize(a *announcer, w nvdaBrailleWrite) nvdaBrailleWrite {
	cellsText, row, _ := strings.Cut(w.text, "\n")
	if !nvdaBrailleNormalizes(a) || isUnicodeNormalized(cellsText) {
		return w
	}
	cells := []rune(cellsText)
	n := nvdaBrailleNormalizeRunes(cells)
	pos := func(i int) int {
		switch {
		case i < 0:
			return i
		case i < len(n.toNorm):
			return n.toNorm[i]
		}
		return len(n.out) + i - len(cells) // a blank cell past the text
	}
	orig := func(j int) int {
		if j < len(n.toOrig) {
			return n.toOrig[j]
		}
		return len(cells) + j - len(n.out)
	}
	out := w
	if row != "" {
		marks := []rune(row)
		var nm []rune
		for j := 0; j < len(n.out)+max(0, len(marks)-len(cells)); j++ {
			r := ' '
			if o := orig(j); o < len(marks) && o != w.cursor {
				r = marks[o]
			}
			nm = append(nm, r)
		}
		if c := pos(w.cursor); w.cursor >= 0 && w.cursor < len(marks) {
			for len(nm) <= c {
				nm = append(nm, ' ')
			}
			nm[c] = marks[w.cursor]
		}
		out.text = string(n.out) + "\n" + strings.TrimRight(string(nm), " ")
	} else {
		out.text = string(n.out)
	}
	out.cursor, out.sel, out.hardLeft = pos(w.cursor), pos(w.sel), pos(w.hardLeft)
	out.regions = make([]nvdaBrailleRegion, len(w.regions))
	for i, r := range w.regions {
		nr := r
		nr.start, nr.end = pos(r.start), pos(r.end)
		if r.offs != nil {
			nr.offs, nr.lines = nil, nil
			for j := nr.start; j < nr.end; j++ {
				k := min(max(orig(j)-r.start, 0), len(r.offs)-1)
				nr.offs = append(nr.offs, r.offs[k])
				if r.lines != nil {
					nr.lines = append(nr.lines, r.lines[k])
				}
			}
		}
		if r.langs != nil {
			nr.langs = nil
			for j := nr.start; j < nr.end; j++ {
				nr.langs = append(nr.langs, r.langs[min(max(orig(j)-r.start, 0), len(r.langs)-1)])
			}
		}
		if r.inLen > 0 {
			nr.inStart = pos(r.start+r.inStart) - nr.start
			nr.inLen = pos(r.start+r.inStart+r.inLen) - nr.start - nr.inStart
		}
		out.regions[i] = nr
	}
	return out
}

// nvdaBrailleTetheredReview reports whether a's braille is tethered to
// review now (BrailleHandler.getTether): to review, or automatically with
// the display on the review cursor or the navigator object.
func nvdaBrailleTetheredReview(a *announcer) bool {
	st := a.nvda
	switch st.brailleConf.tether {
	case tetherReview:
		return true
	case tetherFocus:
		return false
	}
	return st.brailleConf.autoReview // set by review moves, cleared by focus and the caret
}

// nvdaBrailleRedrawCursor draws the main buffer's cursor again under
// showCursor and the cursor shapes as they are now (_displayWithCursor,
// _updateDisplay): its cell marked with the tether's shape, or with
// showCursor off left as the region has it (a selection's mark, or
// nothing). The display shows it when no message is up and it changed.
func nvdaBrailleRedrawCursor(a *announcer) {
	st := &a.nvda.braille
	if st.shown == "" || st.cursor < 0 {
		return
	}
	shape, on := preset.NVDABrailleCursorShapeOf(settingsOf(a), nvdaBrailleTetheredReview(a))
	set := func(text string, at int) string {
		if at < 0 {
			return text
		}
		c, m, _ := strings.Cut(text, "\n")
		marks := []rune(m)
		for len(marks) <= at {
			marks = append(marks, ' ')
		}
		marks[at] = ' '
		if on {
			marks[at] = shape
		}
		if row := strings.TrimRight(string(marks), " "); row != "" {
			return c + "\n" + row
		}
		return c
	}
	was := st.shown
	st.shown, st.raw = set(st.shown, st.cursor), set(st.raw, st.rawCursor)
	if st.shown != was && !st.msg && nvdaBrailleShows(a, false, true) {
		nvdaBrailleShowWindow(a)
	}
}

// nvdaBrailleRedisplay is braille.handler.initialDisplay (all unset) or,
// after invalidateCachedFocusAncestors(0), handleGainFocus (all set: every
// focus ancestor new): the display shows the focus again, as the focus
// moving there shows it (the context that changed, none with the cached
// ancestors kept, every one with all), or in browse mode the line at the
// caret; with braille tethered to review, nothing changes here (the review
// cursor's region has no selection). Errors reading the page leave the
// display as it was.
func nvdaBrailleRedisplay(a *announcer, all bool) {
	st := a.nvda
	if !nvdaBrailleShows(a, false, false) || nvdaBrailleTetheredReview(a) {
		return
	}
	if modeOf(st) == action.NVDAModeBrowse {
		buf, err := vbufFor(a)
		if err != nil {
			return
		}
		st.braille.regions = nil // a new object
		nvdaBrailleLine(a, buf, st.line, st.offset, false)
		return
	}
	if a.last == nil {
		return
	}
	st.braille.regions = nil
	var prev *preset.FocusedElement
	if !all {
		// The ancestors cached: the same context, another object.
		p := *a.last
		p.NodeID, p.ActiveDescendant = -1, nil
		prev = &p
	}
	nvdaBrailleFocusFrom(a, a.last, prev)
}

// nvdaBrailleParagraph is the lines of buf the paragraph line l is in
// spans, first to last: browse mode's paragraph is a line without the
// maximum line length (virtualBuffers' _getParagraphOffsets), so the lines
// it wrapped into.
func nvdaBrailleParagraph(buf *vbuf, l int) (first, last int) {
	first, last = l, l
	for first > 0 && buf.lines[first-1].wraps {
		first--
	}
	for last < len(buf.lines)-1 && buf.lines[last].wraps {
		last++
	}
	return first, last
}

// nvdaBrailleUnit is the lines of buf the reading unit at line l spans
// under a's settings: the paragraph with braille.readByParagraph on, else
// the line.
func nvdaBrailleUnit(a *announcer, buf *vbuf, l int) (first, last int) {
	if nvdaSettingsOf(a.nvda).BrailleReadByParagraph {
		return nvdaBrailleParagraph(buf, l)
	}
	return l, l
}

// nvdaBrailleCutWord reports whether line l of buf ends in the middle of a
// word that goes on on the next line (cut at the maximum line length), so
// the paragraph has no blank between them.
func nvdaBrailleCutWord(buf *vbuf, l int) bool {
	if l+1 >= len(buf.lines) || len(buf.lines[l].segs) == 0 || len(buf.lines[l+1].segs) == 0 {
		return false
	}
	a, b := buf.lines[l].segs[len(buf.lines[l].segs)-1], buf.lines[l+1].segs[0]
	if a.node != b.node || a.field || b.field || a.text == "" || b.text == "" {
		return false
	}
	ar, _ := utf8.DecodeLastRuneInString(a.text)
	br, _ := utf8.DecodeRuneInString(b.text)
	return b.at == a.at+utf8.RuneCountInString(a.text) && !unicode.IsSpace(ar) && !unicode.IsSpace(br)
}

// nvdaBrailleFieldUnit is field caret c with its reading unit's layout
// under a's settings: with braille.readByParagraph on the paragraph, the
// text between line breaks however it wraps (IA2's paragraph), so its
// wraps are dropped.
func nvdaBrailleFieldUnit(a *announcer, c fieldCaret) fieldCaret {
	if nvdaSettingsOf(a.nvda).BrailleReadByParagraph {
		c.Wraps = nil
	}
	return c
}

// nvdaBrailleRouteCaret is ReviewTextInfoRegion._routeToTextInfo's second
// half, the review cursor routed to line l, offset off of rbuf (full being
// browse mode's document): with braille.reviewRoutingMovesSystemCaret
// letting it (_routingShouldMoveSystemCaret: braille tethered
// automatically and not Never, or to review and Always), browse mode's
// caret moves there too (CursorManagerRegion._setCursor), as braille
// routing it does: the page scrolled to it, the display on its line. It
// reports whether it did. Not outside browse mode's document (in focus
// mode, review's position isn't the caret's text).
func nvdaBrailleRouteCaret(a *announcer, full, rbuf *vbuf, l, off int) bool {
	st := a.nvda
	if !preset.NVDABrailleRoutingMovesCaret(nvdaSettingsOf(st), st.brailleConf.tether == tetherAuto) {
		return false
	}
	if st.brailleConf.tether == tetherFocus || full == nil || !nvdaBrailleBrowseDoc(st) {
		return false
	}
	fl, fo, ok := nvdaBrailleFullPos(full, rbuf, l, off)
	if !ok {
		return false
	}
	setCursor(st, full, fl, 0)
	st.offset = fo
	if s, ok := segAt(full, st.line, st.offset); ok {
		st.stack = backendIDs(full, segStack(full, s))
	}
	nvdaBrailleCaretMoved(a, full)
	return true
}

// nvdaBrailleFullPos is line l, offset off of rbuf (a review buffer over
// full's nodes) as a line and offset of full: the same where rbuf is full,
// else where full has the same piece of text.
func nvdaBrailleFullPos(full, rbuf *vbuf, l, off int) (int, int, bool) {
	if l < 0 || l >= len(rbuf.lines) {
		return 0, 0, false
	}
	if rbuf == full {
		return l, off, true
	}
	s, ok := segAt(rbuf, l, off)
	if !ok {
		return 0, 0, false
	}
	delta := off - nvdaBrailleSegStart(rbuf.lines[l], s)
	for fl, line := range full.lines {
		for _, fs := range line.segs {
			if fs.node == s.node && fs.at == s.at && fs.text == s.text {
				return fl, nvdaBrailleSegStart(line, fs) + delta, true
			}
		}
	}
	return 0, 0, false
}

// nvdaBrailleSegStart is where segment s starts in line's text (lineText's
// runes).
func nvdaBrailleSegStart(line vbufLine, s vbufSeg) int {
	pos := 0
	for _, x := range line.segs {
		if x.node == s.node && x.at == s.at && x.text == s.text {
			return pos
		}
		if x.text != "" {
			pos += utf8.RuneCountInString(x.text) + 1
		}
	}
	return pos
}

// nvdaBrailleUnitStart is the first line of the reading unit at line l of
// buf (nvdaBrailleUnit), l itself when it is out of buf.
func nvdaBrailleUnitStart(a *announcer, buf *vbuf, l int) int {
	if l < 0 || l >= len(buf.lines) {
		return l
	}
	first, _ := nvdaBrailleUnit(a, buf, l)
	return first
}

// nvdaBrailleReviewRouteCaret moves browse mode's caret to where the review
// cursor was routed (line l, offset off of rbuf) when
// braille.reviewRoutingMovesSystemCaret lets it (nvdaBrailleRouteCaret),
// and says for the agent's result whether the caret moved.
func nvdaBrailleReviewRouteCaret(a *announcer, rbuf *vbuf, l, off int) (string, error) {
	st := a.nvda
	set := nvdaSettingsOf(st)
	label := preset.NVDAReviewRoutingLabels[slices.Index(preset.NVDAReviewRoutingValues, preset.NVDABrailleReviewRoutingOf(set))]
	if !preset.NVDABrailleRoutingMovesCaret(set, st.brailleConf.tether == tetherAuto) {
		return " The caret didn't move (reviewRoutingMovesSystemCaret is " + label + ").", nil
	}
	if !nvdaBrailleBrowseDoc(st) {
		return " The caret didn't move: reviewRoutingMovesSystemCaret (" + label + ") allows it, but the simulation only moves browse mode's caret, not a focused field's.", nil
	}
	// Document review reads browse mode's document itself.
	full := rbuf
	if reviewModeOf(st) != reviewDocument {
		var err error
		if full, err = vbufFor(a); err != nil {
			return "", err
		}
	}
	if !nvdaBrailleRouteCaret(a, full, rbuf, l, off) {
		return " The caret didn't move (that text isn't in browse mode's document).", nil
	}
	return " Browse mode's caret moved there too (reviewRoutingMovesSystemCaret is " + label + "): its braille display shows " + nvdaBrailleShown(a) + ".", nil
}

// nvdaBrailleBrowseDoc reports whether browse mode's document is what NVDA
// reads: in browse mode, or reviewing from it.
func nvdaBrailleBrowseDoc(st *nvdaState) bool {
	m := modeOf(st)
	return m == action.NVDAModeBrowse || m == action.NVDAModeReview && st.before == action.NVDAModeBrowse
}

// nvdaBrailleAutoTether points the automatic tether at review or focus
// (setTether(auto=True)). NVDA's handlers return early with no display or
// with the braille mode on speech output, and setTether does nothing
// unless the display is enabled, so then the tether stays as it was.
func nvdaBrailleAutoTether(a *announcer, review bool) {
	if a == nil || a.nvda == nil || !a.nvdaBrailleOut || a.nvda.brailleConf.speechOutput {
		return
	}
	a.nvda.brailleConf.autoReview = review
}
