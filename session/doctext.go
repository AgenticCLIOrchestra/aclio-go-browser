package session

import (
	"encoding/json"
	"regexp"
	"strconv"
	"strings"

	"github.com/agenticcliorchestra/aclio-go-browser/nvdalocale"
)

// The text NVDA reads after "<title> document" when it speaks the page's
// document as an object with its text: on focus in focus mode (the page's
// focus lost, a page loading with browse mode off on load, a tab come back
// to in focus mode, focus coming back to the document from NVDA's dialogs
// and messages or an application left: returnToDocument), on NVDA+Tab
// there, and for the root in NVDA+B's say all over objects (foreground.go,
// reason SAYALL) while keys pass through. speech.getObjectSpeech reports
// an object's text content when its _hasNavigableText is true, which
// NVDAObject gives Role.DOCUMENT, unless it is the root of a browse mode
// document not passing keys through (browse mode) or the reason is
// FOCUSENTERED or MOUSE. It then reads the selection, "selected …"
// (getPreselectedTextSpeech), when makeTextInfo(POSITION_SELECTION) isn't
// collapsed, and otherwise the line there (getTextInfoSpeech by line,
// reason CARET: "blank" for a blank one).
//
// Chrome's non-editable document is chromium.Document, an ia2Web.Document
// without the Editor overlay (only IA2_STATE_EDITABLE adds it), so its text
// is the root's own IAccessibleText (IA2TextTextInfo), which doesn't step
// into child objects: Chromium's hypertext for the root web area holds the
// text of its own text children and one embedded object character (U+FFFC)
// for each other child (a paragraph, a heading, a button, …). NVDA hands
// that character to the symbol processing and the synthesizer as it is
// (English symbols.dic has no entry for it, other locales' may, and it isn't
// one of isBlank's characters): spoken, it is nothing, so a line of child objects alone says nothing at all, not
// "blank".
//
// Where the line is: IA2TextTextInfo's selection is IAccessibleText's
// selection when there is one (nSelections), else its caret offset.
// AXPlatformNodeWin::get_caretOffset gives 0 (S_FALSE, success to comtypes)
// without a visible caret or selection, which a page without caret browsing
// and with a collapsed selection has: the first line, the one at offset 0.
// A selection that isn't collapsed is the root's: its own text selected,
// and the embedded character of each child the selection reaches into
// (GetSelectionOffsetsFromTree puts the end after it).
//
// The line is Chromium's line boundary on the root's text
// (IA2_TEXT_BOUNDARY_LINE): its text children, and its inline children as
// embedded characters, up to the first child laid out as a block, or a line
// break; a first child laid out as a block is the line alone. Chromium
// maps IA2_TEXT_BOUNDARY_LINE to kLineStart (ax_platform_text_boundary.cc),
// whose line starts come from the inline text boxes layout makes, so the
// line also ends where the root's text wraps on screen (a soft line break,
// which adds no white space): only the first drawn line is read
// (docMarkWrap, docWrapJS).
//
// The editable top document (designMode, editabledoc.go) is Chromium's
// Editor overlay instead, read as a rich text editor (richFocusLine).

// embeddedChar is IAccessibleText's embedded object character.
const embeddedChar = '￼'

// docPiece is a piece of the root web area's hypertext: a text child's
// text (a line break's "\n"), or another child's embedded object
// character, block when it is laid out as a block.
type docPiece struct {
	node     int // vbuf node index
	text     string
	embedded bool
	block    bool
	// wrap: the root's first drawn line ends in this piece, which adds
	// head to it (a text piece's words before the wrap; nothing for an
	// inline child drawn on a later line).
	wrap bool
	head string
}

// docPieces is buf's top root web area's hypertext, piece by piece (its
// unignored children, through ignored ones), and the root's node index
// (-1 when there is none).
func docPieces(buf *vbuf) ([]docPiece, int) {
	root := -1
	for i, n := range buf.nodes {
		if n.parent == -1 && n.internal == "RootWebArea" {
			root = i
			break
		}
	}
	if root < 0 {
		return nil, -1
	}
	var pieces []docPiece
	var walk func(i int)
	walk = func(i int) {
		for _, c := range buf.nodes[i].children {
			n := buf.nodes[c]
			if n.ax.Ignored {
				walk(c)
				continue
			}
			switch n.internal {
			case "StaticText":
				if n.ax.Name != nil && n.ax.Name.Value != "" {
					pieces = append(pieces, docPiece{node: c, text: n.ax.Name.Value})
				}
			case "LineBreak":
				pieces = append(pieces, docPiece{node: c, text: "\n"})
			default:
				d := n.display
				block := d != "" && !strings.HasPrefix(d, "inline") && d != "contents" && d != "none"
				pieces = append(pieces, docPiece{node: c, text: string(embeddedChar), embedded: true, block: block})
			}
		}
	}
	walk(root)
	return pieces, root
}

// docFirstLine is the first line of the root's hypertext (see above).
func docFirstLine(pieces []docPiece) string {
	var line strings.Builder
	for _, p := range pieces {
		if p.block {
			if line.Len() == 0 {
				line.WriteString(p.text)
			}
			break
		}
		if p.wrap {
			line.WriteString(p.head)
			break
		}
		if before, _, ok := strings.Cut(p.text, "\n"); ok {
			line.WriteString(before + "\n")
			break
		}
		line.WriteString(p.text)
	}
	return line.String()
}

// docBlank is speech's isBlank: text empty, or of spaces, line breaks,
// nulls and no-break spaces alone.
func docBlank(t string) bool {
	return strings.Trim(t, " \n\r\x00 ") == ""
}

// docSpoken is text as NVDA hands it over: white space runs are one space,
// the embedded object characters kept for the locale's symbols (as
// speakSymbols runs them); what is left of one after them is nothing to
// the synthesizer, and speakSymbols drops it.
func docSpoken(t string) string {
	return strings.Join(strings.Fields(t), " ")
}

// docSelectionJS gives, for this, a root web area's child, what of it the
// page's selection holds, when it isn't collapsed: a text node's selected
// text ([start, end] in its data), an element's being reached into.
const docSelectionJS = `function() {
  const s = getSelection();
  if (!s || s.isCollapsed || !s.rangeCount) return null;
  const r = s.getRangeAt(0);
  if (!r.intersectsNode(this)) return { in: false };
  if (this.nodeType !== Node.TEXT_NODE) return { in: true };
  const start = r.startContainer === this ? r.startOffset : 0;
  const end = r.endContainer === this ? r.endOffset : this.data.length;
  if (start >= end) return { in: false };
  return { in: true, whole: start === 0 && end === this.data.length, text: this.data.slice(start, end) };
}`

var docSpaces = regexp.MustCompile(`[ \t\n\r\f]+`)

// docWrapJS, called on a root web area's text or inline child with ref (the
// bottom of the first drawn line so far, null before it is known) and walk,
// gives the first line's bottom as known after it, and where a later drawn
// line starts: cut, -1 when none does, with a text node's data before the
// cut (head), whether the cut falls inside a word (mid), and the node cut in
// (node; an element drawn on a later line is cut at 0). Without walk it
// measures this node alone; with it, this node and the nodes after it in
// tree order, up to a block, a <br> or a preserved line break (stop).
// The first line's bottom is the largest bottom seen on it, and a character
// or element is on a later line when its top is at or below it, so a box
// taller than the text, or raised or lowered (vertical-align), that starts
// on the first line stays on it, as layout's line boxes keep it.
const docWrapJS = `function (ref, walk) {
  const later = (b) => ref !== null && b.top >= ref;
  const grow = (b) => { if (ref === null || b.bottom > ref) ref = b.bottom; };
  const r = document.createRange();
  const text = (t) => {
    const s = t.data;
    const pre = walk && /^(pre|pre-wrap|pre-line|break-spaces)$/.test(getComputedStyle(t.parentElement || document.body).whiteSpace);
    for (let i = 0; i < s.length; i++) {
      if (pre && s[i] === '\n') return { ref, cut: -1, stop: true };
      if (/\s/.test(s[i])) continue;
      r.setStart(t, i); r.setEnd(t, i + 1);
      const b = r.getClientRects();
      if (!b.length) continue;
      if (later(b[0])) return { ref, cut: i, head: s.slice(0, i), mid: i > 0 && !/\s/.test(s[i - 1]), node: t };
      grow(b[0]);
    }
    return null;
  };
  const elem = (e) => {
    const d = getComputedStyle(e).display;
    if (walk && (e.localName === 'br' || !(d.startsWith('inline') || d === 'contents' || d === 'none'))) return { ref, cut: -1, stop: true };
    const b = e.getClientRects();
    if (!b.length) return null;
    if (later(b[0])) return { ref, cut: 0, node: e };
    grow(b[0]);
    return null;
  };
  const one = (n) => n.nodeType === Node.TEXT_NODE ? text(n) : elem(n);
  if (!walk) return one(this) || { ref, cut: -1 };
  const w = document.createTreeWalker(this.getRootNode(), NodeFilter.SHOW_ELEMENT | NodeFilter.SHOW_TEXT);
  w.currentNode = this;
  // An inline-block, -flex or -grid box is measured as one box: its children
  // (blockified for flex and grid) lie inside it on the line, so its subtree
  // is skipped.
  let n = this;
  while (n) {
    const got = one(n);
    if (got) return got;
    w.currentNode = n;
    const d = n.nodeType === Node.ELEMENT_NODE ? getComputedStyle(n).display : '';
    if (d.startsWith('inline') && d !== 'inline') {
      n = w.nextSibling();
      while (!n && w.parentNode()) n = w.nextSibling();
    } else {
      n = w.nextNode();
    }
  }
  return { ref, cut: -1 };
}`

// docMarkWrap marks the piece the root's first drawn line ends in (wrap and
// head), measuring the page's layout of the first line's pieces, up to a
// block child or a line break. One page call walks the DOM from the first
// piece on, finding the node the line is cut in; when that node isn't a
// piece of its own (a wrapper the accessibility tree ignores, a child the
// line goes on inside), the pieces are measured one at a time instead.
func docMarkWrap(a *announcer, buf *vbuf, pieces []docPiece) {
	n := 0
	for n < len(pieces) && !pieces[n].block && !strings.Contains(pieces[n].text, "\n") {
		n++
	}
	if n == 0 {
		return
	}
	pieces = pieces[:n]
	if !docWrapWalk(a, buf, pieces) {
		docWrapEach(a, buf, pieces)
	}
}

// docWrapWalk is docMarkWrap's one page call; false when its answer can't
// be matched with a piece (or the call failed).
func docWrapWalk(a *announcer, buf *vbuf, pieces []docPiece) bool {
	first := buf.nodes[pieces[0].node].ax.BackendNodeID
	if first == 0 {
		return false
	}
	defer a.cdp.Send("Runtime.releaseObjectGroup", map[string]any{"objectGroup": reportGroup}) //nolint:errcheck // best-effort cleanup
	obj, err := resolveBackend(a.cdp, first, reportGroup)
	if err != nil || obj == "" {
		return false
	}
	var res struct {
		Result struct {
			ObjectID string `json:"objectId"`
		} `json:"result"`
		ExceptionDetails any `json:"exceptionDetails"`
	}
	if cdpSend(a.cdp, "Runtime.callFunctionOn", map[string]any{
		"objectId":            obj,
		"objectGroup":         reportGroup,
		"functionDeclaration": "function () { return (" + docWrapJS + ").call(this, null, true); }",
	}, &res) != nil || res.ExceptionDetails != nil || res.Result.ObjectID == "" {
		return false
	}
	var props struct {
		Result []struct {
			Name  string `json:"name"`
			Value struct {
				Value    json.RawMessage `json:"value"`
				ObjectID string          `json:"objectId"`
			} `json:"value"`
		} `json:"result"`
	}
	if cdpSend(a.cdp, "Runtime.getProperties", map[string]any{"objectId": res.Result.ObjectID, "ownProperties": true}, &props) != nil {
		return false
	}
	cut, mid, head, node := -1, false, "", ""
	for _, p := range props.Result {
		switch p.Name {
		case "cut":
			_ = json.Unmarshal(p.Value.Value, &cut)
		case "mid":
			_ = json.Unmarshal(p.Value.Value, &mid)
		case "head":
			_ = json.Unmarshal(p.Value.Value, &head)
		case "node":
			node = p.Value.ObjectID
		}
	}
	if cut < 0 {
		return true // the line doesn't wrap, or a block or line break ends it first
	}
	var desc struct {
		Node struct {
			BackendNodeID int `json:"backendNodeId"`
		} `json:"node"`
	}
	if node == "" || cdpSend(a.cdp, "DOM.describeNode", map[string]any{"objectId": node}, &desc) != nil {
		return false
	}
	for i := range pieces {
		p := &pieces[i]
		if buf.nodes[p.node].ax.BackendNodeID != desc.Node.BackendNodeID {
			continue
		}
		p.wrap = true
		if !p.embedded {
			p.head = docLineHead(p.text, head, mid)
		}
		return true
	}
	return false
}

// docWrapEach measures the pieces one at a time, marking the one the line
// ends in.
func docWrapEach(a *announcer, buf *vbuf, pieces []docPiece) {
	ref := "null"
	for i := range pieces {
		p := &pieces[i]
		var got struct {
			Ref  *float64 `json:"ref"`
			Cut  int      `json:"cut"`
			Head string   `json:"head"`
			Mid  bool     `json:"mid"`
		}
		fn := "function () { return (" + docWrapJS + ").call(this, " + ref + ", false); }"
		if callOnNode(a, buf, p.node, fn, &got) != nil {
			return
		}
		if got.Ref == nil {
			continue
		}
		if got.Cut >= 0 {
			p.wrap = true
			if !p.embedded {
				p.head = docLineHead(p.text, got.Head, got.Mid)
			}
			return
		}
		ref = strconv.FormatFloat(*got.Ref, 'f', -1, 64)
	}
}

// docLineHead is the part of text (a text piece's text: its name, white
// space collapsed) that head (its DOM data up to the wrap) holds: as many
// words, the last one cut as head's is when the wrap falls inside a word
// (mid).
func docLineHead(text, head string, mid bool) string {
	words, held := strings.Fields(text), strings.Fields(head)
	n := min(len(held), len(words))
	if n == 0 {
		return ""
	}
	lead := ""
	if strings.TrimLeft(text, " \t\r\n\f") != text {
		lead = " "
	}
	if !mid {
		return lead + strings.Join(words[:n], " ") + " "
	}
	last := []rune(words[n-1])
	part := min(len([]rune(held[n-1])), len(last))
	return lead + strings.Join(append(words[:n-1:n-1], string(last[:part])), " ")
}

// docResolveJS defines docEnd(r, start): the node the range's start or end
// is at. A text node's container is itself; an element container at an
// offset is the child there (the one at the offset for a start, before it
// for an end), passing white space only text nodes, which the accessibility
// tree has no piece for; the container itself when there is none.
const docResolveJS = `const docEnd = (r, start) => {
  const c = start ? r.startContainer : r.endContainer;
  if (c.nodeType !== Node.ELEMENT_NODE) return c;
  const blank = (n) => n && n.nodeType === Node.TEXT_NODE && !n.data.trim();
  let n = start ? c.childNodes[r.startOffset] : c.childNodes[r.endOffset - 1];
  while (blank(n)) n = start ? n.nextSibling : n.previousSibling;
  return n || c;
};`

// docSelectionEndsJS gives the page's selection range ends when it isn't
// collapsed: for each (docEnd's node), whether it is a text node, and the
// text of it the range holds (a start's from its offset on, an end's up to
// it, both when the same node; the whole of one reached through an element
// container), and the data's length.
const docSelectionEndsJS = `(() => {
  ` + docResolveJS + `
  const s = getSelection();
  if (!s || s.isCollapsed || !s.rangeCount) return null;
  const r = s.getRangeAt(0);
  const same = r.startContainer === r.endContainer;
  const end = (n, c, from, to) => {
    if (n.nodeType !== Node.TEXT_NODE) return { text: false };
    if (n !== c) { from = 0; to = n.data.length; }
    return { text: true, len: n.data.length, from, to, held: n.data.slice(from, to) };
  };
  const sn = docEnd(r, true), en = docEnd(r, false);
  const sc = r.startContainer, ec = r.endContainer;
  return {
    s: end(sn, sc, r.startOffset, same ? r.endOffset : sc.nodeType === Node.TEXT_NODE ? sc.data.length : 0),
    e: end(en, ec, same ? r.startOffset : 0, r.endOffset),
  };
})()`

type docSelEnd struct {
	Text bool   `json:"text"`
	Len  int    `json:"len"`
	From int    `json:"from"`
	To   int    `json:"to"`
	Held string `json:"held"`
}

// docEndNode is the backend node id of the selection range's start or end (docEnd's node).
func docEndNode(a *announcer, start bool) int {
	defer a.cdp.Send("Runtime.releaseObjectGroup", map[string]any{"objectGroup": reportGroup}) //nolint:errcheck // best-effort cleanup
	var res struct {
		Result struct {
			ObjectID string `json:"objectId"`
		} `json:"result"`
	}
	if cdpSend(a.cdp, "Runtime.evaluate", map[string]any{"expression": "(() => { " + docResolveJS + " return docEnd(getSelection().getRangeAt(0), " + strconv.FormatBool(start) + "); })()", "objectGroup": reportGroup}, &res) != nil || res.Result.ObjectID == "" {
		return 0
	}
	var desc struct {
		Node struct {
			BackendNodeID int `json:"backendNodeId"`
		} `json:"node"`
	}
	if cdpSend(a.cdp, "DOM.describeNode", map[string]any{"objectId": res.Result.ObjectID}, &desc) != nil {
		return 0
	}
	return desc.Node.BackendNodeID
}

// docPieceOf is the index in pieces of the piece the buffer's node with
// backend id id is, or is inside, and whether it is the piece's own node;
// -1 when it is in none.
func docPieceOf(buf *vbuf, byNode map[int]int, id int) (int, bool) {
	n, ok := buf.byBackend[id]
	if !ok {
		return -1, false
	}
	for start := n; n >= 0; n = buf.nodes[n].parent {
		if i, ok := byNode[n]; ok {
			return i, n == start
		}
	}
	return -1, false
}

// docSelectionFast is docSelection with a few page calls however many
// pieces there are: the pieces between the range's start and end are
// reached, and the two ends give their text. ok false when it can't tell (an
// end outside the pieces, or in an element at an offset), for the
// piece-by-piece way.
func docSelectionFast(a *announcer, buf *vbuf, pieces []docPiece) (text string, ok bool) {
	var ends struct {
		S docSelEnd `json:"s"`
		E docSelEnd `json:"e"`
	}
	if err := evalValue(a, docSelectionEndsJS, &ends); err != nil {
		return "", false
	}
	byNode := make(map[int]int, len(pieces))
	for i, p := range pieces {
		byNode[p.node] = i
	}
	si, sOwn := docPieceOf(buf, byNode, docEndNode(a, true))
	ei, eOwn := docPieceOf(buf, byNode, docEndNode(a, false))
	if si < 0 || ei < 0 || si > ei {
		return "", false
	}
	var sel strings.Builder
	for i := si; i <= ei; i++ {
		p := pieces[i]
		end := ends.S
		if i == ei {
			end = ends.E
		}
		own := (i == si && sOwn) || (i == ei && eOwn)
		switch {
		case p.embedded || p.text == "\n":
			sel.WriteString(p.text)
		case !own && i != si && i != ei:
			sel.WriteString(p.text) // between the ends: whole
		case !own || !end.Text:
			return "", false // an end inside a text piece's node but not it: can't tell
		default:
			if end.From >= end.To {
				continue
			}
			if end.From == 0 && end.To == end.Len {
				sel.WriteString(p.text)
			} else {
				sel.WriteString(docSpaces.ReplaceAllString(end.Held, " "))
			}
		}
	}
	return sel.String(), true
}

// docSelection is the root's selected hypertext, ok false when the page's
// selection is collapsed (or there is none).
func docSelection(a *announcer, buf *vbuf, pieces []docPiece) (string, bool) {
	var collapsed bool
	if err := evalValue(a, `(() => { const s = getSelection(); return !s || !s.rangeCount || s.isCollapsed; })()`, &collapsed); err != nil || collapsed {
		return "", false
	}
	if text, ok := docSelectionFast(a, buf, pieces); ok {
		return text, true
	}
	var sel strings.Builder
	reached := false
	for _, p := range pieces {
		var got struct {
			In    bool   `json:"in"`
			Whole bool   `json:"whole"`
			Text  string `json:"text"`
		}
		if p.text == "\n" && !p.embedded {
			// A line break: its element, as a whole.
			p.embedded = true
		}
		if callOnNode(a, buf, p.node, docSelectionJS, &got) != nil || !got.In {
			continue
		}
		reached = true
		switch {
		case p.embedded:
			sel.WriteString(p.text)
		case got.Whole:
			sel.WriteString(p.text)
		default:
			sel.WriteString(docSpaces.ReplaceAllString(got.Text, " "))
		}
	}
	return sel.String(), reached
}

// sayDocText says what NVDA reads after "<title> document" for the active
// tab's (non-editable) top document spoken as an object with its text
// (docTextSpeech). buf is the page's buffer when the caller has one (nil:
// built here).
func sayDocText(a *announcer, buf *vbuf) {
	if item, ok := docTextSpeech(a, buf); ok {
		sayNVDA(a, item)
	}
}

// docTextSpeech is what NVDA reads after "<title> document" for the active
// tab's (non-editable) top document spoken as an object with its text:
// "selected …" for its selection, else its first line, "blank" when blank;
// false when there is nothing to read (no page, no root web area). buf is
// the page's buffer when the caller has one (nil: built here).
func docTextSpeech(a *announcer, buf *vbuf) (string, bool) {
	if a.cdp == nil {
		return "", false
	}
	if buf == nil {
		var err error
		if buf, err = buildVbuf(a.cdp, settingsOf(a), contentLangsOf(a), browserSpellOn(a), nvdaImages(a)); err != nil {
			return "", false
		}
	}
	pieces, root := docPieces(buf)
	if root < 0 {
		return "", false
	}
	loc := localeOf(a)
	if text, ok := docSelection(a, buf, pieces); ok {
		// getPreselectedTextSpeech: the text as it is, or from
		// MaxSelectionReportingLength characters on, how many.
		n := len([]rune(text))
		if n >= maxSelectionLength(settingsOf(a)) {
			return nvdalocale.TF(loc, "", "selected %s", nvdalocale.TN(loc, "", "%d character", "%d characters", n, n)), true
		}
		return strings.TrimSpace(nvdalocale.TF(loc, "", "selected %s", docSpoken(text))), true
	}
	docMarkWrap(a, buf, pieces)
	line := docFirstLine(pieces)
	if docBlank(line) {
		return nvdalocale.T(loc, "", "blank"), true
	}
	return docSpoken(line), true
}
