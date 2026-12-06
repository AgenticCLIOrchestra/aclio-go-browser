package session

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
)

// NVDA+Numpad5 and NVDA+Shift+NumpadMinus pressed again right after
// (globalCommands' navigatorObject_current and navigatorObject_moveFocus
// with getLastScriptRepeatCount() >= 1).
//
// NVDA+Numpad5's second press spells the navigator object's text
// (speech.speakSpelling with no locale: in NVDA's own language), and its
// third copies it (api.copyToClip with notify: "Copied to clipboard: …").
// Chromium's objects have an IAccessibleText (NVDA's IA2TextTextInfo), so
// the text is the object's name, if not blank, then its selection, or else
// the line at its caret, joined with a space. Chromium's caret offset is 0
// in an object without a visible caret (get_caretOffset's S_FALSE, see
// HasVisibleCaretOrSelection: the focused text field's caret, a non-empty
// selection elsewhere), so there the line is its text's first. Blank text:
// NVDA says nothing.
//
// NVDA+Shift+NumpadMinus's second press moves the caret to the review
// cursor (review.updateCaret) and reads that line as a caret move does
// (speakTextInfo with OutputReason.CARET): the browse mode cursor in the
// document (and the review cursor follows it, handleCaretMove), or the
// caret of the focused text field the review cursor is reviewing. With no
// text to put a caret in, "No caret"; in screen review too, as its
// DisplayModelTextInfo (review.getScreenPosition's, not the editable
// subclass) can't set a caret: OffsetsTextInfo._setCaretOffset raises
// NotImplementedError, which script_navigatorObject_moveFocus answers with
// "No caret".

// navSelectionJS is the page's selection clipped to the element, as
// Chromium gives an object's IAccessibleText selection (only a non-empty
// one is visible in non-editable content): "" for none.
const navSelectionJS = `function () {
  const sel = this.ownerDocument.getSelection();
  if (!sel || !sel.rangeCount || sel.isCollapsed) return '';
  const r = sel.getRangeAt(0).cloneRange();
  const o = this.ownerDocument.createRange();
  o.selectNodeContents(this);
  if (r.compareBoundaryPoints(Range.START_TO_END, o) <= 0 || r.compareBoundaryPoints(Range.END_TO_START, o) >= 0) return '';
  if (r.compareBoundaryPoints(Range.START_TO_START, o) < 0) r.setStart(o.startContainer, o.startOffset);
  if (r.compareBoundaryPoints(Range.END_TO_END, o) > 0) r.setEnd(o.endContainer, o.endOffset);
  return r.toString();
}`

// navCurrentRepeat is NVDA+Numpad5 pressed again: navigator object n's
// text spelled (repeats 1) or copied (from 2).
func navCurrentRepeat(a *announcer, st *nvdaState, buf *vbuf, repeats int) (string, error) {
	text, err := navObjectText(a, buf, navNode(a, st, buf))
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(text) == "" {
		return "NVDA's navigator object has no text: NVDA said nothing.", nil
	}
	if repeats == 1 {
		saySpelling(a, text, false)
		return "NVDA spelled its navigator object's text: focus, the page and the browse mode cursor didn't move.", nil
	}
	if err := copyText(a, text); err != nil {
		return "", err
	}
	return "NVDA copied its navigator object's text to the clipboard: focus, the page and the browse mode cursor didn't move.", nil
}

// navObjectText is object n's text as navigatorObject_current builds it:
// its name, then its selection or the line at its caret.
func navObjectText(a *announcer, buf *vbuf, n int) (string, error) {
	var parts []string
	if name := buf.nodes[n].field.Name; strings.TrimSpace(name) != "" {
		parts = append(parts, name)
	}
	if part, err := navCaretText(a, buf, n); err != nil {
		return "", err
	} else if part != "" {
		parts = append(parts, part)
	}
	return strings.Join(parts, " "), nil
}

// navCaretText is object n's selection, else the line at its caret ("" for
// none).
func navCaretText(a *announcer, buf *vbuf, n int) (string, error) {
	id := buf.nodes[n].ax.BackendNodeID
	if id != 0 && a.last != nil && a.last.NodeID == id {
		// The focused field: its caret is visible.
		if c := caretOf(a); c.OK {
			text := []rune(c.Text)
			s, e := min(max(c.Start, 0), len(text)), min(max(c.End, 0), len(text))
			if s != e {
				return string(text[min(s, e):max(s, e)]), nil
			}
			return fieldLineText(text, c.Wraps, e), nil
		}
	}
	var sel string
	if err := callOnNode(a, buf, n, navSelectionJS, &sel); err != nil {
		return "", err
	}
	if sel != "" {
		return sel, nil
	}
	// Caret offset 0: the first line.
	sub := objectText(buf, n)
	if len(sub.lines) == 0 {
		return "", nil
	}
	line := lineText(sub.lines[0])
	if i := strings.IndexByte(line, '\n'); i >= 0 {
		line = line[:i]
	}
	return line, nil
}

// caretToReview is NVDA+Shift+NumpadMinus pressed again: the caret moves to
// the review cursor and NVDA reads its line.
func caretToReview(a *announcer, st *nvdaState, full *vbuf) (string, error) {
	const noCaret = "NVDA said there is no caret to move to its review cursor: nothing moved."
	mode := reviewModeOf(st)
	if mode == reviewScreen {
		sayNVDA(a, tr(a, "No caret"))
		return noCaret, nil
	}
	nav := navNode(a, st, full)
	if id := full.nodes[nav].ax.BackendNodeID; mode == reviewObject && id != 0 && a.last != nil && a.last.NodeID == id {
		if c := caretOf(a); c.OK && !c.Rich {
			return fieldCaretToReview(a, st, full, c)
		}
	}
	l, off, ok := reviewInBuffer(a, st, full)
	if !ok {
		sayNVDA(a, tr(a, "No caret"))
		return noCaret, nil
	}
	speakLine(a, full, l)
	setCursor(st, full, l, off)
	if modeOf(st) == action.NVDAModeBrowse || (modeOf(st) == action.NVDAModeReview && st.before == action.NVDAModeBrowse) {
		reviewFollow(st) // the review cursor follows the caret (handleCaretMove)
		if modeOf(st) == action.NVDAModeBrowse && nvdaSettingsOf(st).AutoPassThroughOnCaretMove {
			if err := caretPassThrough(a, full); err != nil {
				return "", err
			}
		}
		return "NVDA moved its browse mode cursor to the review cursor and read the line there; focus didn't move.", nil
	}
	return "NVDA moved its document caret to the review cursor and read the line there; focus didn't move.", nil
}

// fieldCaretToReview puts focused field c's caret at the review cursor, in
// the field's text, and reads the line it is on.
func fieldCaretToReview(a *announcer, st *nvdaState, full *vbuf, c fieldCaret) (string, error) {
	text := []rune(c.Text)
	pos := 0
	withReview(st, func() {
		reviewText(a, st, full)
		// The review text's lines are the field's (fieldReviewText): a
		// wrapped one ends with no line break.
		lines := fieldLines(text, c.Wraps)
		pos = lines[max(0, min(st.line, len(lines)-1))].start + st.offset
	})
	pos = max(0, min(pos, len(text)))
	u := utf16Offset(text, pos)
	callOnFocus(a, fmt.Sprintf(`function () { if (typeof this.setSelectionRange === 'function') this.setSelectionRange(%d, %d); }`, u, u), nil) //nolint:errcheck // best effort: the line is read from where the caret is
	after := caretOf(a)
	if !after.OK {
		after = c
		after.Start, after.End = pos, pos
	}
	loc := fieldLocale(a, after)
	sayNVDA(a, inFieldLang(after, lineAtCaret(loc, []rune(after.Text), after.Wraps, after.Start))...)
	return "NVDA moved the focused field's caret to the review cursor and read the line there.", nil
}

// reviewInBuffer is the review cursor's place in the browse mode buffer
// full: its line and offset there, false when its text is empty.
func reviewInBuffer(a *announcer, st *nvdaState, full *vbuf) (int, int, bool) {
	l, off, ok := 0, 0, false
	withReview(st, func() {
		buf := reviewText(a, st, full)
		if len(buf.lines) == 0 {
			return
		}
		if reviewModeOf(st) == reviewDocument {
			l, off, ok = st.line, st.offset, true
			return
		}
		l, off, ok = objectLineInBuffer(full, navNode(a, st, full), st.line, st.offset)
	})
	return l, off, ok
}

// objectLineInBuffer maps offset off of line sl of object n's text
// (objectText) to its line and offset in buf.
func objectLineInBuffer(buf *vbuf, n, sl, off int) (int, int, bool) {
	// piece is a part of buffer segment i in an object line: its text, from
	// rune offset from of the segment's (a field's lines, see objectText).
	type piece struct {
		i, from int
		text    string
	}
	k := -1
	for l, line := range buf.lines {
		var obj [][]piece
		var cur []piece
		for i, s := range line.segs {
			if !buf.isInside(s.node, n) {
				continue
			}
			if s.node == n && s.field {
				t := buf.nodes[n].field.Content
				if t == "" {
					continue
				}
				parts := strings.Split(t, "\n")
				from := 0
				for j, part := range parts {
					cur = append(cur, piece{i, from, part})
					from += utf8.RuneCountInString(part) + 1
					if j < len(parts)-1 {
						obj, cur = append(obj, cur), nil
					}
				}
				continue
			}
			cur = append(cur, piece{i, 0, s.text})
		}
		if len(cur) > 0 {
			obj = append(obj, cur)
		}
		for _, pieces := range obj {
			if k++; k != sl {
				continue
			}
			// The object's pieces of this line, in its text: find the one off
			// falls in, then its place in the whole line.
			pos := 0
			for j, p := range pieces {
				if p.text == "" && j < len(pieces)-1 { // lineText leaves it out
					continue
				}
				size := utf8.RuneCountInString(p.text)
				if off < pos+size+1 || j == len(pieces)-1 {
					within := max(0, min(off-pos, size-1))
					return l, segStart(line, p.i) + p.from + within, true
				}
				pos += size + 1
			}
			return l, segStart(line, pieces[0].i) + pieces[0].from, true
		}
	}
	return 0, 0, false
}

// segStart is the rune offset segment i of line starts at in lineText.
func segStart(line vbufLine, i int) int {
	off := 0
	for _, s := range line.segs[:i] {
		if s.text != "" {
			off += utf8.RuneCountInString(s.text) + 1
		}
	}
	return off
}
