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
// the way said ("heading level 2", "list", "link", "out of list"); by
// character or word, the character or word, the fields entered and left
// said as moving by character does in browse mode. The fields are the
// editor objects' (editorFields), not the browse mode buffer's: no item
// count, clickable, aria-current or placeholder. The lines are
// the virtual buffer's, so a block's margin isn't a blank line. The
// editor's speech keeps its own containers, table cell and format cache,
// as NVDA's editor object does, forgotten when focus moves. The text is
// read in its language (its node's), the switch reported. The editor is a
// document with table navigation (richTableKey), and NVDA moves its caret
// by sentence, and by paragraph in its own paragraph styles, itself.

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
	// wordEnd, when set, is the detailStack nodes NVDA's cache has after a
	// word that ended past the end of fields it was in (see
	// wordEndLeaves), for the caret at line, off: the next move by word or
	// character compares with them.
	wordEnd []int
	indent  string // the indentation last read by line (NVDA's indentationCache)
	// tableSel is where table navigation in the editor last moved (see
	// richTableKey).
	tableSel tableSelection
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
  // At the end of the node's text: whether the text after it in the
  // editor starts with white space (a space between two links).
  let spaceAfter = false;
  if (off >= n.data.length) {
    const w = this.ownerDocument.createTreeWalker(this, NodeFilter.SHOW_TEXT);
    w.currentNode = n;
    for (let t = w.nextNode(); t; t = w.nextNode()) {
      if (t.data === '') continue;
      spaceAfter = /^\s/.test(t.data);
      break;
    }
  }
  n.__aclioCaret = { off: at, text, spaceAfter };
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
		Off        int    `json:"off"`
		Text       string `json:"text"`
		SpaceAfter bool   `json:"spaceAfter"`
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
	// starts: the space the line joins the next segment with when the page
	// has white space there (Chromium's caret offset is that space's, the
	// character NVDA reads: "out of link", "space" in NVDA's
	// test_pr11606), else the next segment on the line.
	end := at.Off >= utf8.RuneCountInString(at.Text)
	// Its segment: the one of the node the offset falls in (at the end of
	// the last, past it).
	var found bool
	line, lineOff := 0, 0
	for l, ln := range buf.lines {
		pos := 0
		for j, s := range ln.segs {
			c := utf8.RuneCountInString(s.text)
			// A field segment (a link) holds the text nodes inside it: the
			// caret there is at its offset within the field's text.
			mine := s.node == n && !s.field || s.field && s.node != n && buf.isInside(n, s.node)
			o := off
			if mine && s.field {
				o += fieldTextBefore(a, res.Result.ObjectID, buf.nodes[s.node].ax.BackendNodeID)
			}
			if mine && o >= s.at && o <= s.at+c {
				line, lineOff, found = l, pos+o-s.at, true
				if o < s.at+c {
					return line, lineOff, true
				}
				if end && j+1 < len(ln.segs) && at.SpaceAfter {
					return line, pos + c, true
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

// fieldTextBefore is the length, in runes, of the text inside the field
// (backend id) before the text node (object id): the offset of the node's
// text within the field's, whitespace collapsed and trimmed as its name is.
func fieldTextBefore(a *announcer, nodeObj string, field int) int {
	var r struct {
		Object struct {
			ObjectID string `json:"objectId"`
		} `json:"object"`
	}
	if field == 0 || cdpSend(a.cdp, "DOM.resolveNode", map[string]any{"backendNodeId": field, "objectGroup": reportGroup}, &r) != nil || r.Object.ObjectID == "" {
		return 0
	}
	var res struct {
		Result struct {
			Value int `json:"value"`
		} `json:"result"`
	}
	if cdpSend(a.cdp, "Runtime.callFunctionOn", map[string]any{
		"objectId": nodeObj, "returnByValue": true,
		"functionDeclaration": `function (f) {
  const r = this.ownerDocument.createRange(); r.setStart(f, 0); r.setEndBefore(this);
  return [...r.toString().replace(/\s+/g, ' ').replace(/^ /, '')].length;
}`,
		"arguments": []map[string]any{{"objectId": r.Object.ObjectID}},
	}, &res) != nil {
		return 0
	}
	return res.Result.Value
}

// richVbuf is NVDA's buffer of the page with the fields inside the focused
// editor (backend id editor) as the editor's own text gives them
// (editorFields), which the editor's speech and braille read.
func richVbuf(a *announcer, editor int) (*vbuf, error) {
	buf, err := buildVbuf(a.cdp, settingsOf(a), contentLangsOf(a), browserSpellOn(a), nvdaImages(a))
	if err != nil {
		return nil, err
	}
	if ed, ok := buf.byBackend[editor]; ok {
		editorFields(buf, ed)
	}
	return buf, nil
}

// editorFields makes the fields of buf's nodes inside editor ed (its node
// index; ed's own kept) those NVDA reads the focused editor with: its
// compound text's (compoundDocuments' CompoundTextInfo._getControlFieldForObject,
// ia2TextMozilla's MozillaCompoundTextInfo), not the browse mode buffer's
// (gecko_ia2's _normalizeControlField). That field has the object's
// _childcount and no _childcontrolcount, so a list says no "with N items"
// and shows no count in braille (Items cleared); no clickable state,
// aria-current or placeholder, which only the buffer adds; and a button
// that isn't editable in an editable parent (an address chip, NVDA #16631)
// has its name as its content (said, not its text on the line: that stays
// the object's text, for selection and character moves). Its level (from the
// object's position info), role, states and description stay as they are.
// The buffer, built for this, is changed in place: browse mode and
// VoiceOver build their own.
func editorFields(buf *vbuf, ed int) {
	for i := range buf.nodes {
		if i == ed || !buf.isInside(i, ed) {
			continue
		}
		f := &buf.nodes[i].field
		f.Items = 0
		f.Clickable = false
		f.Current, f.Placeholder = nil, nil
		if f.Role != "button" || axEditable(buf.nodes[i].ax) || f.Name == "" {
			continue
		}
		p := buf.nodes[i].parent
		for p >= 0 && buf.nodes[p].ax.Ignored {
			p = buf.nodes[p].parent
		}
		if p < 0 || !axEditable(buf.nodes[p].ax) || f.Content == f.Name && f.ContentParts == nil {
			continue
		}
		f.Content, f.ContentParts = f.Name, nil
	}
}

// richEditSpeech says what NVDA says after a caret move of kind in the
// focused editor, and reports false when it can't (the caret not placed in
// the buffer: then the field's plain text is read instead).
func richEditSpeech(a *announcer, kind editKind) bool {
	st := a.nvda
	if a.last == nil {
		return false
	}
	buf, err := richVbuf(a, a.last.NodeID)
	if err != nil {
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
		if e.at && e.wordEnd != nil {
			items = detailFieldsStacks(a, buf, e.wordEnd, caretDetailStack(buf, l, off), &e.cell)
		} else if e.at {
			items = detailFieldsStacks(a, buf, caretDetailStack(buf, e.line, e.off), caretDetailStack(buf, l, off), &e.cell)
		}
		e.wordEnd = nil
		if s, ok := segAt(buf, l, off); ok {
			e.stack = backendIDs(buf, segStack(buf, s))
		}
		if f, ok := segFormatAt(buf, l, off); ok {
			items = append(items, formatSpeech(loc, buf, &e.format, f, true)...)
		}
		// The character or word in its text's language (as a field's, see
		// inFieldLang): spelt with its symbols, the switch reported.
		code := richLangAt(buf, l, off)
		if kind == editMoveChar {
			floc := localeFor(a, textLanguage(a, code))
			items = append(items, inLang(code, append(spellAtCaretIn(a, floc, text, off), delayedDescriptionIn(a, floc, text, off)...)...)...)
		} else {
			items = append(items, inLang(code, wordAtCaretIn(loc, localeFor(a, textLanguage(a, code)), settingsOf(a), text, off))...)
			// Chromium's word runs to the next word's start: the fields whose
			// end the space it ends with is past are left with it.
			if ws, we := chromeWordAt(text, off); we > ws {
				if exits, kept, stack, ok := wordEndLeaves(a, buf, l, ws, we); ok {
					items = append(items, exits...)
					e.wordEnd, e.stack = kept, stack
					e.line, e.off, e.at = l, off, true
					sayNVDA(a, items...)
					return true
				}
			}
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

// richCaretLine is the line and offset of editor ed's caret in buf, its
// speech state (st.edit) started anew for another editor and its stack
// seeded; with no caret in it yet, its first line from its start
// (getObjectSpeech's POSITION_FIRST). ok is unset for an editor with no line.
func richCaretLine(a *announcer, buf *vbuf, id, ed int) (l, off int, ok bool) {
	st := a.nvda
	if st.edit.editor != id {
		st.edit = newRichEdit(id)
	}
	e := &st.edit
	if e.stack == nil {
		e.stack = backendIDs(buf, append(buf.stackOf(ed), ed))
	}
	l, off, ok = richCaret(a, buf)
	if ok {
		return l, off, true
	}
	for i, ln := range buf.lines {
		if slices.ContainsFunc(ln.segs, func(s vbufSeg) bool { return buf.isInside(s.node, ed) }) {
			return i, 0, true
		}
	}
	return -1, 0, false
}

// richObjectLine reads rich text editor fe's line at its caret with its
// fields, as getObjectSpeech does (on focus, and NVDA+Tab), with the
// editor's speech state (started anew for another editor).
func richObjectLine(a *announcer, fe *preset.FocusedElement) {
	st := a.nvda
	buf, err := richVbuf(a, fe.NodeID)
	if err != nil {
		return
	}
	ed, ok := buf.byBackend[fe.NodeID]
	if !ok {
		return
	}
	l, off, ok := richCaretLine(a, buf, fe.NodeID, ed)
	if !ok {
		return
	}
	e := &st.edit
	richLine(a, buf, l)
	e.line, e.off, e.at = l, off, true
}

// richLine says the focused editor's line l read by line, with the
// editor's speech state: its indentation first when it differs from the
// last read there (see indentation.go), then the line with its fields, or
// "blank".
func richLine(a *announcer, buf *vbuf, l int) {
	e := &a.nvda.edit
	e.wordEnd = nil // the line read is what NVDA remembers now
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
	if a.last == nil {
		return 0
	}
	buf, err := richVbuf(a, a.last.NodeID)
	if err != nil {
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
	if sayAllDropped(st, st.sayAllScript) {
		stallSayAll(a, sayAllFieldWaiting) // the caret stays (see fieldSayAll)
		return 0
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
// caret (active). ok is false when the editor or either end can't be
// placed.
type richText struct {
	text      []rune
	sel       selection
	ok        bool
	lineStart map[int]int
	// buf is the buffer it was read from; lines are the editor's lines in
	// text (a line ending in a line break unless it wraps on to the next,
	// as fieldLines has a field's), and bufLines each one's line in buf.
	buf      *vbuf
	lines    []fieldLine
	bufLines []int
	// lang is the language of the text at the caret (its node's, see
	// language.go).
	lang string
}

// richPos is the buffer line and offset in it of offset off of rt's text.
func richPos(rt richText, off int) (int, int) {
	i := 0
	for i+1 < len(rt.lines) && rt.lines[i+1].start <= off {
		i++
	}
	if len(rt.lines) == 0 {
		return 0, 0
	}
	return rt.bufLines[i], max(0, min(off, rt.lines[i].end)-rt.lines[i].start)
}

// richCaretOf is the focused editor's text and selection (richTextOf) as a
// field's (caretOf), with the language of the text at its caret, not OK
// when it can't be read.
func richCaretOf(a *announcer) fieldCaret {
	return richFieldCaret(richTextOf(a))
}

// richFieldCaret is rt's text and selection as a field's (caretOf), not OK when rt
// isn't.
func richFieldCaret(rt richText) fieldCaret {
	if !rt.ok {
		return fieldCaret{}
	}
	s, e := selectionBounds(rt.sel)
	return fieldCaret{Text: string(rt.text), Start: s, End: e, Backward: rt.sel.active < rt.sel.anchor, OK: true, Rich: true, Lang: rt.lang}
}

// richTextOf reads a's focused editor (see richText).
func richTextOf(a *announcer) richText {
	if a.last == nil {
		return richText{}
	}
	buf, err := richVbuf(a, a.last.NodeID)
	if err != nil {
		return richText{}
	}
	return richTextIn(a, buf)
}

// richTextIn is richTextOf from buf, NVDA's buffer of the page as it is.
func richTextIn(a *announcer, buf *vbuf) richText {
	if a.last == nil {
		return richText{}
	}
	ed, ok := buf.byBackend[a.last.NodeID]
	if !ok {
		return richText{}
	}
	rt := richText{lineStart: map[int]int{}, buf: buf}
	for l, ln := range buf.lines {
		if !slices.ContainsFunc(ln.segs, func(s vbufSeg) bool { return buf.isInside(s.node, ed) }) {
			continue
		}
		rt.lineStart[l] = len(rt.text)
		start := len(rt.text)
		rt.text = append(rt.text, []rune(lineText(ln))...)
		rt.lines = append(rt.lines, fieldLine{start: start, end: len(rt.text), brk: !ln.wraps})
		rt.bufLines = append(rt.bufLines, l)
		rt.text = append(rt.text, '\n')
	}
	at := func(which string) (int, bool) {
		l, off, ok := richPoint(a, buf, which)
		start, in := rt.lineStart[l]
		if ok && in && which == "focus" {
			rt.lang = richLangAt(buf, l, off)
		}
		return start + off, ok && in
	}
	active, ok1 := at("focus")
	anchor, ok2 := at("anchor")
	rt.sel, rt.ok = selection{anchor: anchor, active: active}, ok1 && ok2
	return rt
}

// richLangAt is the language of the text at offset off of buf's line l
// (its node's, as Chromium gives NVDA each text's language), "" for none.
func richLangAt(buf *vbuf, l, off int) string {
	if s, ok := segAt(buf, l, off); ok {
		return buf.nodes[s.node].lang
	}
	return ""
}

// inLang marks items, text in language code, with it (see sayNVDA): the
// switch to it reported, its symbols; nothing for "".
func inLang(code string, items ...string) []string {
	return inFieldLang(fieldCaret{Lang: code}, items...)
}

// moveRichParagraph moves the focused rich text editor's caret by paragraph
// in style (singleLineBreak or multiLineBreak) from where it is in rt (its
// text read before the key), forward or back, as moveFieldParagraph does a
// field's: a line ending in a line break ends a paragraph (a line the
// editor wraps doesn't), and blank lines part them. With skim, say all
// goes on from there instead.
func moveRichParagraph(a *announcer, rt richText, style preset.NVDAParagraphStyle, forward, skim bool) {
	_, end := selectionBounds(rt.sel)
	from := fieldLineAt(rt.lines, end)
	multi := style == preset.NVDAParagraphMultiLineBreak
	var to int
	var moved bool
	if multi {
		to, moved = multiBreakMove(rt.text, rt.lines, from, forward)
	} else {
		to, moved = singleBreakMove(rt.lines, from, forward)
	}
	if !moved {
		if forward {
			messageNVDA(a, tr(a, "No next paragraph"))
		} else {
			messageNVDA(a, tr(a, "No previous paragraph"))
		}
		return
	}
	richCaretTo(a, rt, rt.lines[to].start)
	if skim {
		fieldSayAll(a, a.nvda.sayAllScript) // startedFromScript=None: the say all's own
		return
	}
	sayNVDA(a, paragraphSpeech(a, rt.text, rt.lines, to, multi))
}

// richCaretTo moves the focused editor's caret to offset off of rt's text,
// where the editor's speech goes on from.
func richCaretTo(a *announcer, rt richText, off int) {
	l, o := richPos(rt, off)
	_, starts := flatText(rt.buf)
	if l < len(starts) {
		pos := starts[l] + o
		_ = setPageSelection(a, rt.buf, &selection{anchor: pos, active: pos}) // best effort: the speech goes on from there
	}
	if a.last != nil && a.nvda.edit.editor == a.last.NodeID {
		a.nvda.edit.line, a.nvda.edit.off, a.nvda.edit.at = l, o, true
	}
}

// moveRichSentence moves the focused rich text editor's caret by sentence
// from where it was before the key (rt), forward or back, as moveBySentence
// does a field's (a sentence never runs on past its paragraph, a line the
// editor wraps going on to the next; past either end nothing moves), and
// reads the sentence there as NVDA's speakTextInfo does with the caret
// moving: with the fields it enters and leaves, its format and language,
// in the editor's speech state. With skim, say all goes on from there
// instead.
func moveRichSentence(a *announcer, rt richText, forward, skim bool) {
	if !rt.ok || len(rt.text) == 0 {
		return
	}
	// The text as the editor's sentences run: a wrapped line goes on after
	// a space, as the buffer's paragraph does.
	text := slices.Clone(rt.text)
	for _, ln := range rt.lines {
		if !ln.brk && ln.end < len(text) {
			text[ln.end] = ' '
		}
	}
	_, end := selectionBounds(rt.sel)
	to, _ := sentenceMove(text, end, forward)
	richCaretTo(a, rt, to)
	if skim {
		fieldSayAll(a, a.nvda.sayAllScript) // startedFromScript=None: the say all's own
		return
	}
	at := min(to, len(text)-1)
	starts, ends := fieldChunks(text, nil, 0, preset.NVDASayAllSentence)
	s0, s1 := at, at
	for i := range starts {
		if at >= starts[i] && at < ends[i] {
			s0, s1 = starts[i], ends[i]
			break
		}
	}
	buf, st := rt.buf, a.nvda
	if st.edit.editor != a.last.NodeID {
		st.edit = newRichEdit(a.last.NodeID)
	}
	e := &st.edit
	if e.stack == nil {
		if ed, ok := buf.byBackend[a.last.NodeID]; ok {
			e.stack = backendIDs(buf, append(buf.stackOf(ed), ed))
		}
	}
	// Its end: on the line break (or the space of a wrap) after a line, that
	// line's end.
	l0, o0 := richPos(rt, s0)
	l1, o1 := richPos(rt, max(s0, s1-1))
	o1++
	if s1 > 0 && rt.text[s1-1] == '\n' {
		o1 = -1
	}
	segs := rangeSegs(buf, l0, o0, l1, o1)
	if !slices.ContainsFunc(segs, func(s vbufSeg) bool { return s.field || strings.TrimSpace(s.text) != "" }) {
		sayNVDA(a, tr(a, "blank"))
		return
	}
	items, stack := speakSegsMarks(localeOf(a), buf, segs, nodesOf(buf, e.stack), preset.BrowseCaret, &e.cell, &e.format)
	e.stack = backendIDs(buf, stack)
	sayNVDA(a, items...)
}

// richEditorFocused reports whether focus is in a rich text editor (a
// contenteditable) whose text NVDA can read.
func richEditorFocused(a *announcer) bool {
	if a.last == nil || !preset.NVDAEditable(a.last) {
		return false
	}
	c := caretOf(a)
	return c.OK && c.Rich
}

// richTableKey is NVDA's table navigation in the focused rich text editor
// in focus mode, key k one of tableKey's: Chromium's editor is a document
// with table navigation (Ia2Web's Editor, a DocumentWithTableNavigation),
// so Control+Alt with the arrows, Page Up / Page Down and Home / End move
// by table cell, and NVDA+Control+Alt with the arrows read a row or
// column, as in browse mode (tableMoveKey, tableReadKey), from the
// editor's caret, over the editor's text, with its speech state (its
// containers, the table cell it last spoke, where it last moved by cell).
// The caret moves to the cell it lands on. A table outside the editor
// (around it) isn't its: "Not in a table cell".
func richTableKey(a *announcer, k key) string {
	st := a.nvda
	notInCell := func() string {
		messageNVDA(a, tr(a, "Not in a table cell"))
		return "The editor's caret isn't in a table cell: nothing moved."
	}
	if a.last == nil {
		return notInCell()
	}
	buf, err := richVbuf(a, a.last.NodeID)
	if err != nil {
		return notInCell()
	}
	ed, ok := buf.byBackend[a.last.NodeID]
	if !ok {
		return notInCell()
	}
	l, off, ok := richCaret(a, buf)
	if !ok {
		return notInCell()
	}
	if st.edit.editor != a.last.NodeID {
		st.edit = newRichEdit(a.last.NodeID)
	}
	e := &st.edit
	if e.stack == nil {
		e.stack = backendIDs(buf, append(buf.stackOf(ed), ed))
	}
	// Table navigation goes from the browse mode cursor's state: the
	// editor's stands in for it, and the browse mode cursor is left as it
	// was.
	line, offset, anchor, anchorAt := st.line, st.offset, st.anchor, st.anchorAt
	stack, cell, sel, tableSel, path := st.stack, st.cell, st.sel, st.tableSel, st.path
	defer func() {
		st.line, st.offset, st.anchor, st.anchorAt, st.path = line, offset, anchor, anchorAt, path
		st.stack, st.cell, st.sel, st.tableSel = stack, cell, sel, tableSel
	}()
	st.line, st.offset, st.stack, st.cell, st.sel, st.tableSel = l, off, e.stack, e.cell, nil, e.tableSel
	if c, ok := cellAtCursor(buf, st); ok && !buf.isInside(c.node, ed) {
		return notInCell()
	}
	var msg string
	if k.nvda {
		r := tableReadKeys[k.base]
		onDemand(st, func() { msg = tableReadKey(a, buf, r.axis, r.first) }) // speakOnDemand scripts
	} else {
		m := tableMoveKeys[k.base]
		msg = tableMoveKey(a, buf, m.move, m.axis)
	}
	e.stack, e.cell, e.tableSel = st.stack, st.cell, st.tableSel
	if st.line != l || st.offset != off {
		_, starts := flatText(buf)
		pos := starts[st.line] + st.offset
		_ = setPageSelection(a, buf, &selection{anchor: pos, active: pos}) // best effort: the speech follows NVDA's caret
		e.line, e.off, e.at = st.line, st.offset, true
	}
	return strings.NewReplacer("The reading cursor", "The editor's caret", "its reading cursor", "the editor's caret",
		"the reading cursor", "the editor's caret").Replace(msg)
}

// caretDetailStack is detailStack for the caret at offset off of line l of
// a focused editor, as NVDA's compound text has the fields there: on the
// space the line joins two pieces with, the fields both are in (the space
// is the page's, between them: "out of link" moving onto the space after a
// link, NVDA's test_pr11606); past the last piece, at the line's end, not
// the single-line field (a link) that piece is, which ends there.
func caretDetailStack(buf *vbuf, l, off int) []int {
	st := detailStack(buf, l, off)
	if l < 0 || l >= len(buf.lines) {
		return st
	}
	segs := buf.lines[l].segs
	pos := 0
	for j, s := range segs {
		n := utf8.RuneCountInString(s.text)
		if off < pos+n {
			return st
		}
		if off == pos+n && j+1 < len(segs) {
			return st[:commonPrefix(st, detailStack(buf, l, pos+n+1))]
		}
		if j+1 == len(segs) && len(st) > 0 && st[len(st)-1] == s.node && s.field {
			return st[:len(st)-1]
		}
		pos += n + 1
	}
	return st
}
