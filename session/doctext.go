package session

import (
	"regexp"
	"strings"

	"github.com/agenticcliorchestra/aclio-go-browser/nvdalocale"
)

// The text NVDA reads after "<title> document" when it speaks the page's
// document as an object with its text: on focus in focus mode (the page's
// focus lost, a page loading with browse mode off on load, a tab come back
// to in focus mode) and on NVDA+Tab there. speech.getObjectSpeech reports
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
// that character to the synthesizer as it is (English symbols.dic has no
// entry for it, and it isn't one of isBlank's characters): spoken, it is
// nothing, so a line of child objects alone says nothing at all, not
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
// break; a first child laid out as a block is the line alone. Not
// modelled: a long text child of the root wrapped over several lines on
// screen, read here whole.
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

// docSpoken is text as heard: the embedded object characters say nothing,
// and white space runs are one space.
func docSpoken(t string) string {
	return strings.Join(strings.Fields(strings.ReplaceAll(t, string(embeddedChar), " ")), " ")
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

// docSelection is the root's selected hypertext, ok false when the page's
// selection is collapsed (or there is none).
func docSelection(a *announcer, buf *vbuf, pieces []docPiece) (string, bool) {
	var collapsed bool
	if err := evalValue(a, `(() => { const s = getSelection(); return !s || !s.rangeCount || s.isCollapsed; })()`, &collapsed); err != nil || collapsed {
		return "", false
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
// tab's (non-editable) top document spoken as an object with its text:
// "selected …" for its selection, else its first line, "blank" when blank.
func sayDocText(a *announcer) {
	if a.cdp == nil {
		return
	}
	buf, err := buildVbuf(a.cdp, settingsOf(a), contentLangsOf(a))
	if err != nil {
		return
	}
	pieces, root := docPieces(buf)
	if root < 0 {
		return
	}
	loc := localeOf(a)
	if text, ok := docSelection(a, buf, pieces); ok {
		// getPreselectedTextSpeech: the text as it is, or from
		// MaxSelectionReportingLength characters on, how many.
		n := len([]rune(text))
		if n >= maxSelectionLength(settingsOf(a)) {
			sayNVDA(a, nvdalocale.TF(loc, "", "selected %s", nvdalocale.TN(loc, "", "%d character", "%d characters", n, n)))
			return
		}
		sayNVDA(a, strings.TrimSpace(nvdalocale.TF(loc, "", "selected %s", docSpoken(text))))
		return
	}
	line := docFirstLine(pieces)
	if docBlank(line) {
		sayNVDA(a, nvdalocale.T(loc, "", "blank"))
		return
	}
	sayNVDA(a, docSpoken(line))
}
