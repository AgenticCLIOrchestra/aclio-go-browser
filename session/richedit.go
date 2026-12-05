package session

import (
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// Rich text editors (a contenteditable) in focus mode: NVDA reads the
// editor through Chromium's text, with its fields, not as plain text
// (Ia2Web's Editor and its compound TextInfo). Moving the caret by line
// reads the line as browse mode reads one, the fields entered and left on
// the way said ("heading level 2", "list with 2 items", "link", "out of
// list"); by character or word, the character or word, the fields entered
// and left said as moving by character does in browse mode. The lines are
// the virtual buffer's, so a block's margin isn't a blank line. The
// editor's speech keeps its own containers, table cell and format cache,
// as NVDA's editor object does, forgotten when focus moves.

// richEdit is NVDA's speech state in the focused editor: the editor
// (backendDOMNodeId), the containers and format where its speech last
// ended, the table cell it last spoke, and the caret's last position in
// the buffer (at: known).
type richEdit struct {
	editor    int
	stack     []int
	cell      preset.NVDATableCellState
	format    formatCache
	line, off int
	at        bool
	indent    string // the indentation last read by line (NVDA's indentationCache)
}

// newRichEdit is the speech state of editor (its backend id) anew: focused
// text, whose formatting has paragraph indentation.
func newRichEdit(editor int) richEdit {
	return richEdit{editor: editor, format: formatCache{paraIndent: true}}
}

// richCaretJS finds the text node of one end of the selection (which:
// "focus", the caret, or "anchor") in this, the focused editor: that
// end's node, or for one between elements the text at (or, at the end,
// before) that child. It keeps the offset in the node's text, whitespace
// collapsed, and that text on the node (__aclioCaret), and returns the
// node, or null.
const richCaretJS = `function (which) {
  const sel = this.ownerDocument.getSelection();
  const at0 = which === 'anchor' ? sel && sel.anchorNode : sel && sel.focusNode;
  const off0 = which === 'anchor' ? sel && sel.anchorOffset : sel && sel.focusOffset;
  if (!sel || !at0 || !this.contains(at0)) return null;
  let n = at0, off = off0;
  const texts = (root) => {
    const out = [], w = this.ownerDocument.createTreeWalker(root, NodeFilter.SHOW_TEXT);
    for (let t = w.nextNode(); t; t = w.nextNode()) if (/\S/.test(t.data)) out.push(t);
    return out;
  };
  if (n.nodeType !== 3) {
    const kids = n.childNodes;
    if (off < kids.length) {
      const t = kids[off].nodeType === 3 && /\S/.test(kids[off].data) ? [kids[off]] : texts(kids[off]);
      if (t.length) { n = t[0]; off = 0; }
    }
    if (n.nodeType !== 3) {
      const before = texts(this).filter((t) => {
        const r = this.ownerDocument.createRange(); r.setStart(at0, off0);
        return r.comparePoint(t, 0) < 0;
      });
      if (!before.length) return null;
      n = before[before.length - 1]; off = n.data.length;
    }
  }
  const ws = n.parentElement ? getComputedStyle(n.parentElement).whiteSpace : '';
  const keep = /pre|break-spaces/.test(ws);
  let text = '', at = -1, space = false, i = 0;
  for (const ch of n.data) {
    if (i >= off && at < 0) at = [...text].length;
    i += ch.length;
    if (!keep && /\s/.test(ch)) { if (space) continue; space = true; text += ' '; continue; }
    space = false; text += ch;
  }
  if (at < 0) at = [...text].length;
  n.__aclioCaret = { off: at, text };
  return n;
}`

// richCaret is where the caret of a's focused editor is in buf: its line
// and offset there, and false when it can't be placed.
func richCaret(a *announcer, buf *vbuf) (int, int, bool) {
	return richPoint(a, buf, "focus")
}

// richPoint is richCaret for one end of the selection: "focus" (the caret)
// or "anchor".
func richPoint(a *announcer, buf *vbuf, which string) (int, int, bool) {
	id, err := focusObject(a)
	if err != nil || id == "" {
		return 0, 0, false
	}
	var res struct {
		Result struct {
			ObjectID string `json:"objectId"`
		} `json:"result"`
	}
	if cdpSend(a.cdp, "Runtime.callFunctionOn", map[string]any{
		"objectId": id, "functionDeclaration": richCaretJS, "objectGroup": reportGroup,
		"arguments": []map[string]any{{"value": which}},
	}, &res) != nil || res.Result.ObjectID == "" {
		return 0, 0, false
	}
	var at struct {
		Off  int    `json:"off"`
		Text string `json:"text"`
	}
	if callOn(a, res.Result.ObjectID, `function () { const c = this.__aclioCaret; delete this.__aclioCaret; return c; }`, &at) != nil {
		return 0, 0, false
	}
	var node struct {
		Node struct {
			BackendNodeID int `json:"backendNodeId"`
		} `json:"node"`
	}
	if cdpSend(a.cdp, "DOM.describeNode", map[string]any{"objectId": res.Result.ObjectID}, &node) != nil {
		return 0, 0, false
	}
	n, ok := buf.byBackend[node.Node.BackendNodeID]
	if !ok || buf.nodes[n].ax.Name == nil {
		return 0, 0, false
	}
	// The caret in the node's text as Chromium gives it (trimmed).
	name := strings.TrimSpace(buf.nodes[n].ax.Name.Value)
	off := at.Off
	if i := strings.Index(at.Text, name); i >= 0 {
		off -= utf8.RuneCountInString(at.Text[:i])
	}
	off = max(0, min(off, utf8.RuneCountInString(name)))
	// At the very end of the node's text the caret is where what follows
	// starts (the next segment on the line).
	end := at.Off >= utf8.RuneCountInString(at.Text)
	// Its segment: the one of the node the offset falls in (at the end of
	// the last, past it).
	var found bool
	line, lineOff := 0, 0
	for l, ln := range buf.lines {
		pos := 0
		for j, s := range ln.segs {
			c := utf8.RuneCountInString(s.text)
			if s.node == n && !s.field && off >= s.at && off <= s.at+c {
				line, lineOff, found = l, pos+off-s.at, true
				if off < s.at+c {
					return line, lineOff, true
				}
				if end && j+1 < len(ln.segs) {
					return line, pos + c + 1, true
				}
			}
			if c > 0 {
				pos += c + 1
			}
		}
	}
	return line, lineOff, found
}

// richEditSpeech says what NVDA says after a caret move of kind in the
// focused editor, and reports false when it can't (the caret not placed in
// the buffer: then the field's plain text is read instead).
func richEditSpeech(a *announcer, kind editKind) bool {
	st := a.nvda
	buf, err := buildVbuf(a.cdp, settingsOf(a), contentLangsOf(a))
	if err != nil || a.last == nil {
		return false
	}
	ed, ok := buf.byBackend[a.last.NodeID]
	if !ok {
		return false
	}
	if st.edit.editor != a.last.NodeID {
		st.edit = newRichEdit(a.last.NodeID)
	}
	l, off, ok := richCaret(a, buf)
	if !ok {
		return false
	}
	loc := localeOf(a)
	e := &st.edit
	if e.stack == nil {
		e.stack = backendIDs(buf, append(buf.stackOf(ed), ed)) // speech starts inside the editor
	}
	text := []rune(lineText(buf.lines[l]))
	switch kind {
	case editMoveLine:
		richLine(a, buf, l)
	case editMoveChar, editMoveWord:
		var items []string
		if e.at {
			items = detailFields(a, buf, e.line, e.off, l, off, &e.cell)
		}
		if s, ok := segAt(buf, l, off); ok {
			e.stack = backendIDs(buf, segStack(buf, s))
		}
		if f, ok := segFormatAt(buf, l, off); ok {
			items = append(items, formatSpeech(loc, buf, &e.format, f, true)...)
		}
		// In the text's language, as the editor's text attributes give it
		// (see language.go): the switch to it reported.
		if kind == editMoveChar {
			items = append(items, spellCharAt(a, buf, l, text, off)...)
		} else {
			word := []string{wordAtCaret(loc, text, off)}
			if s, ok := segAt(buf, l, off); ok && buf.nodes[s.node].lang != "" {
				word = append(append([]string{langItem(buf.nodes[s.node].lang)}, word...), langItem(""))
			}
			items = append(items, word...)
		}
		sayNVDA(a, items...)
	default:
		return false
	}
	e.line, e.off, e.at = l, off, true
	return true
}

// richFocusLine reads, after focus speech for rich text editor fe, the line
// at its caret as NVDA's getObjectSpeech does (getTextInfoSpeech by line):
// with the fields it is in inside the editor ("heading level 2 Notes"),
// "blank" for an empty one. The editor's speech state starts there.
func richFocusLine(a *announcer, fe *preset.FocusedElement) {
	a.nvda.edit = newRichEdit(fe.NodeID)
	richObjectLine(a, fe)
}

// richObjectLine reads rich text editor fe's line at its caret with its
// fields, as getObjectSpeech does (on focus, and NVDA+Tab), with the
// editor's speech state (started anew for another editor).
func richObjectLine(a *announcer, fe *preset.FocusedElement) {
	st := a.nvda
	buf, err := buildVbuf(a.cdp, settingsOf(a), contentLangsOf(a))
	if err != nil {
		return
	}
	ed, ok := buf.byBackend[fe.NodeID]
	if !ok {
		return
	}
	if st.edit.editor != fe.NodeID {
		st.edit = newRichEdit(fe.NodeID)
	}
	e := &st.edit
	if e.stack == nil {
		e.stack = backendIDs(buf, append(buf.stackOf(ed), ed))
	}
	l, off, ok := richCaret(a, buf)
	if !ok {
		// No caret in it yet: its first line (getObjectSpeech's
		// POSITION_FIRST).
		l, off = -1, 0
		for i, ln := range buf.lines {
			if slices.ContainsFunc(ln.segs, func(s vbufSeg) bool { return buf.isInside(s.node, ed) }) {
				l = i
				break
			}
		}
		if l < 0 {
			return
		}
	}
	richLine(a, buf, l)
	e.line, e.off, e.at = l, off, true
}

// richLine says the focused editor's line l read by line, with the
// editor's speech state: its indentation first when it differs from the
// last read there (see indentation.go), then the line with its fields, or
// "blank".
func richLine(a *announcer, buf *vbuf, l int) {
	e := &a.nvda.edit
	blank := strings.TrimSpace(lineText(buf.lines[l])) == ""
	items := []string{tr(a, "blank")}
	if !blank {
		var stack []int
		items, stack = speakSegsMarks(localeOf(a), buf, buf.lines[l].segs, nodesOf(buf, e.stack), preset.BrowseCaret, &e.cell, &e.format)
		e.stack = backendIDs(buf, stack)
	}
	sayNVDA(a, append(indentationSpeech(a, buf.lines[l].indent, blank, &e.indent), items...)...)
}

// richSayAll reads the focused rich text editor from its caret to its end
// as NVDA's say all at the caret does (see sayallfocus.go): by reading
// chunk, a sentence within its paragraph, with the fields entered on the
// way, in the editor's speech state; blank ones say nothing. The caret
// moves to the last chunk's start. It returns how many chunks it read.
func richSayAll(a *announcer) int {
	st := a.nvda
	buf, err := buildVbuf(a.cdp, settingsOf(a), contentLangsOf(a))
	if err != nil || a.last == nil {
		return 0
	}
	ed, ok := buf.byBackend[a.last.NodeID]
	if !ok {
		return 0
	}
	first, last := -1, -1
	for i, ln := range buf.lines {
		if slices.ContainsFunc(ln.segs, func(s vbufSeg) bool { return buf.isInside(s.node, ed) }) {
			if first < 0 {
				first = i
			}
			last = i
		}
	}
	if first < 0 {
		return 0
	}
	l, off, ok := richCaret(a, buf)
	if !ok {
		l, off = first, 0
	}
	if st.edit.editor != a.last.NodeID {
		st.edit = newRichEdit(a.last.NodeID)
	}
	e := &st.edit
	if e.stack == nil {
		e.stack = backendIDs(buf, append(buf.stackOf(ed), ed))
	}
	chunks := readingChunks(buf, l, off, last)
	for _, c := range chunks {
		segs := rangeSegs(buf, c.l0, c.o0, c.l1, c.o1)
		if !slices.ContainsFunc(segs, func(s vbufSeg) bool { return strings.TrimSpace(s.text) != "" }) {
			continue // a blank chunk: nothing in say all
		}
		items, stack := speakSegsMarks(localeOf(a), buf, segs, nodesOf(buf, e.stack), preset.BrowseCaret, &e.cell, &e.format)
		st.sayAllChunks = append(st.sayAllChunks, len(a.said))
		sayNVDA(a, items...)
		e.stack = backendIDs(buf, stack)
	}
	if len(chunks) > 0 {
		c := chunks[len(chunks)-1]
		e.line, e.off, e.at = c.l0, c.o0, true
		_, starts := flatText(buf)
		pos := starts[c.l0] + c.o0
		_ = setPageSelection(a, buf, &selection{anchor: pos, active: pos}) // best effort: the caret only follows the reading
	}
	return len(chunks)
}

// richText is the focused editor's text as NVDA reads it, the virtual
// buffer's lines in it each ending in a line break (so a paragraph's
// margin isn't a blank line), and its selection there: the anchor and the
// caret (active). lang is the language of the text at the caret
// (see language.go). ok is false when the editor or either end can't be
// placed.
type richText struct {
	text      []rune
	sel       selection
	ok        bool
	lineStart map[int]int
	lang      string
}

// richCaretOf is the focused editor's text and selection (richTextOf) as a
// field's (caretOf), with the language at its caret, not OK when it can't
// be read.
func richCaretOf(a *announcer) fieldCaret {
	rt := richTextOf(a)
	if !rt.ok {
		return fieldCaret{}
	}
	s, e := selectionBounds(rt.sel)
	return fieldCaret{Text: string(rt.text), Start: s, End: e, OK: true, Rich: true, Lang: rt.lang}
}

// richTextOf reads a's focused editor (see richText).
func richTextOf(a *announcer) richText {
	if a.last == nil {
		return richText{}
	}
	buf, err := buildVbuf(a.cdp, settingsOf(a), contentLangsOf(a))
	if err != nil {
		return richText{}
	}
	ed, ok := buf.byBackend[a.last.NodeID]
	if !ok {
		return richText{}
	}
	rt := richText{lineStart: map[int]int{}}
	for l, ln := range buf.lines {
		if !slices.ContainsFunc(ln.segs, func(s vbufSeg) bool { return buf.isInside(s.node, ed) }) {
			continue
		}
		rt.lineStart[l] = len(rt.text)
		rt.text = append(rt.text, []rune(lineText(ln))...)
		rt.text = append(rt.text, '\n')
	}
	at := func(which string) (int, bool) {
		l, off, ok := richPoint(a, buf, which)
		start, in := rt.lineStart[l]
		if ok && in && which == "focus" {
			if s, found := segAt(buf, l, off); found {
				rt.lang = buf.nodes[s.node].lang
			}
		}
		return start + off, ok && in
	}
	active, ok1 := at("focus")
	anchor, ok2 := at("anchor")
	rt.sel, rt.ok = selection{anchor: anchor, active: active}, ok1 && ok2
	return rt
}

// richEditor is the focused editor in buf (a's last focus): its node and
// its lines, in order; false when it isn't there or has no line.
func richEditor(a *announcer, buf *vbuf) (int, []int, bool) {
	if a.last == nil {
		return 0, nil, false
	}
	ed, ok := buf.byBackend[a.last.NodeID]
	if !ok {
		return 0, nil, false
	}
	var lines []int
	for l, ln := range buf.lines {
		if slices.ContainsFunc(ln.segs, func(s vbufSeg) bool { return buf.isInside(s.node, ed) }) {
			lines = append(lines, l)
		}
	}
	return ed, lines, len(lines) > 0
}

// lineAtFlat is the line of buf and the offset in it of position pos of
// its flat text (flatText's, whose lines start at starts).
func lineAtFlat(starts []int, pos int) (int, int) {
	l := 0
	for i, s := range starts {
		if s > pos {
			break
		}
		l = i
	}
	return l, pos - starts[l]
}

// richSentenceCaret is where the focused editor's caret is, as a position
// of its buffer's flat text (flatText), for moving by sentence from it;
// false when it can't be placed.
func richSentenceCaret(a *announcer) (int, bool) {
	buf, err := buildVbuf(a.cdp, settingsOf(a), contentLangsOf(a))
	if err != nil {
		return 0, false
	}
	l, off, ok := richCaret(a, buf)
	if !ok {
		return 0, false
	}
	_, starts := flatText(buf)
	return starts[l] + off, true
}

// richMoveBySentence moves the focused editor's caret by sentence from pos
// (richSentenceCaret, before the key), forward or back, as moveBySentence
// does a plain field's, over the editor's text as NVDA's compound TextInfo
// has it (its lines, a paragraph's wrapped lines joined), and reads the
// sentence there with its fields, in the editor's speech state; with skim,
// say all goes on from it instead.
func richMoveBySentence(a *announcer, pos int, forward, skim bool) {
	st := a.nvda
	buf, err := buildVbuf(a.cdp, settingsOf(a), contentLangsOf(a))
	if err != nil {
		return
	}
	ed, lines, ok := richEditor(a, buf)
	if !ok {
		return
	}
	text, starts := flatText(buf)
	first, last := lines[0], lines[len(lines)-1]
	lo, hi := starts[first], starts[last]+utf8.RuneCountInString(lineText(buf.lines[last]))
	sub := text[lo:hi]
	to, _ := sentenceMove(sub, min(max(pos-lo, 0), len(sub)), forward)
	at := lo + to
	_ = setPageSelection(a, buf, &selection{anchor: at, active: at}) // best effort: the speech goes on from there
	if skim {
		fieldSayAll(a)
		return
	}
	if st.edit.editor != a.last.NodeID {
		st.edit = newRichEdit(a.last.NodeID)
	}
	e := &st.edit
	if e.stack == nil {
		e.stack = backendIDs(buf, append(buf.stackOf(ed), ed))
	}
	// The sentence at the caret (expanded to its unit).
	s0, s1 := to, to
	ss, es := fieldChunks(sub, nil, 0, preset.NVDASayAllSentence)
	for i := range ss {
		if to >= ss[i] && (to < es[i] || i == len(ss)-1) {
			s0, s1 = ss[i], es[i]
			break
		}
	}
	l0, o0 := lineAtFlat(starts, lo+s0)
	l1, o1 := lineAtFlat(starts, lo+s1)
	l, off := lineAtFlat(starts, at)
	if strings.TrimSpace(string(sub[s0:s1])) == "" {
		sayNVDA(a, tr(a, "blank"))
	} else {
		items, stack := speakSegsMarks(localeOf(a), buf, rangeSegs(buf, l0, o0, l1, o1), nodesOf(buf, e.stack), preset.BrowseCaret, &e.cell, &e.format)
		e.stack = backendIDs(buf, stack)
		sayNVDA(a, items...)
	}
	e.line, e.off, e.at = l, off, true
}

// moveRichParagraph is moveFieldParagraph in the focused rich text editor:
// its lines are the buffer's in it, each ending in a line break but one
// wrapped onto the next (a long paragraph's) and its last, as Chromium's
// IA2 text gives a contenteditable's lines; NVDA moves the caret to the
// start of the line it finds. It reports false when the caret can't be
// placed (NVDA then lets the key through).
func moveRichParagraph(a *announcer, style preset.NVDAParagraphStyle, forward, skim bool) bool {
	buf, err := buildVbuf(a.cdp, settingsOf(a), contentLangsOf(a))
	if err != nil {
		return false
	}
	_, ls, ok := richEditor(a, buf)
	if !ok {
		return false
	}
	cl, _, ok := richCaret(a, buf)
	from := slices.Index(ls, cl)
	if !ok || from < 0 {
		return false
	}
	var text []rune
	lines := make([]fieldLine, len(ls))
	for i, l := range ls {
		if i > 0 {
			text = append(text, '\n')
		}
		start := len(text)
		text = append(text, []rune(lineText(buf.lines[l]))...)
		lines[i] = fieldLine{start: start, end: len(text), brk: !buf.lines[l].wraps && i < len(ls)-1}
	}
	multi := style == preset.NVDAParagraphMultiLineBreak
	var to int
	var moved bool
	if multi {
		to, moved = multiBreakMove(text, lines, from, forward)
	} else {
		to, moved = singleBreakMove(lines, from, forward)
	}
	if !moved {
		if forward {
			sayNVDA(a, tr(a, "No next paragraph"))
		} else {
			sayNVDA(a, tr(a, "No previous paragraph"))
		}
		return true
	}
	_, starts := flatText(buf)
	at := starts[ls[to]]
	_ = setPageSelection(a, buf, &selection{anchor: at, active: at}) // best effort: the speech goes on from there
	if st := a.nvda; st.edit.editor == a.last.NodeID {
		st.edit.line, st.edit.off, st.edit.at = ls[to], 0, true
	}
	if skim {
		fieldSayAll(a)
		return true
	}
	sayNVDA(a, paragraphSpeech(a, text, lines, to, multi))
	return true
}
