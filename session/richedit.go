package session

import (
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
}

// richCaretJS finds the caret's text node in this, the focused editor: the
// selection's focus, or for one between elements the text at (or, at the
// end, before) that child. It keeps the caret's offset in the node's text,
// whitespace collapsed, and that text on the node (__aclioCaret), and
// returns the node, or null.
const richCaretJS = `function () {
  const sel = this.ownerDocument.getSelection();
  if (!sel || !sel.focusNode || !this.contains(sel.focusNode)) return null;
  let n = sel.focusNode, off = sel.focusOffset;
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
        const r = this.ownerDocument.createRange(); r.setStart(sel.focusNode, sel.focusOffset);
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
	buf, err := buildVbuf(a.cdp, settingsOf(a))
	if err != nil || a.last == nil {
		return false
	}
	ed, ok := buf.byBackend[a.last.NodeID]
	if !ok {
		return false
	}
	if st.edit.editor != a.last.NodeID {
		st.edit = richEdit{editor: a.last.NodeID}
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
		if strings.TrimSpace(string(text)) == "" {
			sayNVDA(a, tr(a, "blank"))
			break
		}
		items, stack := speakSegsMarks(loc, buf, buf.lines[l].segs, nodesOf(buf, e.stack), preset.BrowseCaret, &e.cell, &e.format)
		sayNVDA(a, items...)
		e.stack = backendIDs(buf, stack)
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
		if kind == editMoveChar {
			items = append(items, spellAtCaret(a, text, off)...)
			items = append(items, delayedDescription(a, text, off)...)
		} else {
			items = append(items, wordAtCaret(loc, text, off))
		}
		sayNVDA(a, items...)
	default:
		return false
	}
	e.line, e.off, e.at = l, off, true
	return true
}
