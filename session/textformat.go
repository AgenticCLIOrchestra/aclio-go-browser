package session

import (
	"encoding/json"

	"github.com/agenticcliorchestra/aclio-go-browser/preset"
	"github.com/mxschmitt/playwright-go"
)

// The text's formatting while reading: with any of NVDA's font settings on
// (NVDASettings.ReportFontName and the rest, all off by default), each text
// node's formatting is taken with the buffer, as NVDA+F takes it (formatJS,
// the font Chrome rendered it in), so reading says what changed (see
// preset.NVDAFormatChange). So it is with NVDA's braille showing
// formatting tags (preset.NVDABrailleShowsFormattingTags: bold, italic,
// underline and strikethrough's come from it). Off, nothing is taken.

// readingFormatOn reports whether set has NVDA report any font formatting
// while reading, in speech or in braille's formatting tags.
func readingFormatOn(set *preset.NVDASettings) bool {
	return set != nil && (set.ReportFontName || set.ReportFontSize || set.ReportFontAttributes ||
		set.ReportSuperscriptsAndSubscripts || set.ReportColor || set.ReportAlignment || set.ReportParagraphIndentation ||
		preset.NVDABrailleShowsFormattingTags(*set))
}

// textFormatsJS is formatJS for every text node of the document that isn't
// all whitespace (CDP's DOM tree leaves those out), in document order.
const textFormatsJS = `(() => {
  const fmt = ` + formatJS + `;
  const out = [];
  const w = document.createTreeWalker(document, NodeFilter.SHOW_TEXT);
  for (let n = w.nextNode(); n; n = w.nextNode()) if (/\S/.test(n.data)) out.push(fmt.call(n));
  return out;
})()`

// domTextNode is a text node of DOM.getDocument's tree: its backend id and
// its parent's node id.
type domTextNode struct {
	backend, parent int
	value           string
}

// textFormatsOf is the formatting of the document's text nodes, by
// backendDOMNodeId, with each font as Chrome rendered it (none on any
// failure).
func textFormatsOf(s playwright.CDPSession) map[int]preset.TextFormat {
	var res struct {
		Result struct {
			Value []*preset.TextFormat `json:"value"`
		} `json:"result"`
	}
	if cdpSend(s, "Runtime.evaluate", map[string]any{"expression": textFormatsJS, "returnByValue": true}, &res) != nil {
		return nil
	}
	var out map[string]any
	if cdpSend(s, "DOM.enable", map[string]any{}, &out) != nil {
		return nil
	}
	var doc struct {
		Root json.RawMessage `json:"root"`
	}
	if cdpSend(s, "DOM.getDocument", map[string]any{"depth": -1}, &doc) != nil {
		return nil
	}
	texts := domTexts(doc.Root, 0, nil)
	if len(texts) != len(res.Result.Value) {
		return nil // the page changed in between
	}
	formats := map[int]preset.TextFormat{}
	fonts := map[string]string{} // the family formatJS guessed: the one Chrome rendered
	for i, f := range res.Result.Value {
		if f == nil {
			continue
		}
		if font, ok := fonts[f.FontFamily]; ok {
			f.FontFamily = font
		} else if font := platformFontOf(s, texts[i].parent); font != "" {
			fonts[f.FontFamily] = font
			f.FontFamily = font
		} else {
			fonts[f.FontFamily] = f.FontFamily
		}
		formats[texts[i].backend] = *f
	}
	return formats
}

// domTexts appends the text nodes of DOM.getDocument's node raw (whose
// parent's node id is parent) to out, in document order: its children, not
// its frames' documents, shadow roots or template contents, as a tree walker
// from the document goes.
func domTexts(raw json.RawMessage, parent int, out []domTextNode) []domTextNode {
	var n struct {
		NodeID        int               `json:"nodeId"`
		BackendNodeID int               `json:"backendNodeId"`
		NodeType      int               `json:"nodeType"`
		NodeValue     string            `json:"nodeValue"`
		Children      []json.RawMessage `json:"children"`
	}
	if json.Unmarshal(raw, &n) != nil {
		return out
	}
	if n.NodeType == 3 {
		return append(out, domTextNode{backend: n.BackendNodeID, parent: parent, value: n.NodeValue})
	}
	for _, c := range n.Children {
		out = domTexts(c, n.NodeID, out)
	}
	return out
}

// platformFontOf is the font Chrome rendered the text of the element with
// node id in (CSS.getPlatformFontsForNode: the font most glyphs were drawn
// in), or "".
func platformFontOf(s playwright.CDPSession, id int) string {
	var out map[string]any
	if id == 0 || cdpSend(s, "CSS.enable", map[string]any{}, &out) != nil {
		return ""
	}
	var fonts struct {
		Fonts []struct {
			FamilyName string `json:"familyName"`
			GlyphCount int    `json:"glyphCount"`
		} `json:"fonts"`
	}
	if cdpSend(s, "CSS.getPlatformFontsForNode", map[string]any{"nodeId": id}, &fonts) != nil {
		return ""
	}
	best, most := "", -1
	for _, f := range fonts.Fonts {
		if f.GlyphCount > most && f.FamilyName != "" {
			best, most = f.FamilyName, f.GlyphCount
		}
	}
	return best
}

// elementStylesJS is, for every element of the document and every text node
// that isn't all whitespace (CDP's DOM tree leaves those out), in document
// order, its text style as Blink sets it in kTextStyle
// (GetTextStyleAndTextDecorationStyle in Chromium's ax_node_object.cc):
// [bold (weight exactly 700, kBoldWeightValue), italic (font-style italic, or
// oblique, which Blink resolves to the italic slope), underline (from
// ancestors too)]. A text node's is its parent element's, as in Blink.
const elementStylesJS = `(() => {
  const out = [];
  const memo = new Map();
  const styleOf = el => {
    let r = memo.get(el);
    if (r) return r;
    const cs = getComputedStyle(el);
    let underline = false;
    for (let e = el; e; e = e.parentElement) {
      const s = getComputedStyle(e);
      if ((s.textDecorationLine || '').includes('underline')) { underline = true; break; }
      if (e !== el && (s.display.startsWith('inline-') || s.float !== 'none' || s.position === 'absolute' || s.position === 'fixed')) break;
    }
    r = [parseInt(cs.fontWeight, 10) === 700, cs.fontStyle === 'italic' || cs.fontStyle.startsWith('oblique'), underline];
    memo.set(el, r);
    return r;
  };
  const w = document.createTreeWalker(document, NodeFilter.SHOW_ELEMENT | NodeFilter.SHOW_TEXT);
  for (let n = w.nextNode(); n; n = w.nextNode()) {
    if (n.nodeType === 1) out.push(styleOf(n));
    else if (/\S/.test(n.data) && n.parentElement) out.push(styleOf(n.parentElement));
  }
  return out;
})()`

// elementStylesOf is the text style of the document's elements and text nodes
// (elementStylesJS: Bold, Italic and Underline alone), by backendDOMNodeId,
// for VoiceOver's bold, italic and underline finds; none on any failure.
func elementStylesOf(s playwright.CDPSession) map[int]preset.TextFormat {
	var res struct {
		Result struct {
			Value [][3]bool `json:"value"`
		} `json:"result"`
	}
	if s == nil || cdpSend(s, "Runtime.evaluate", map[string]any{"expression": elementStylesJS, "returnByValue": true}, &res) != nil {
		return nil
	}
	var out map[string]any
	if cdpSend(s, "DOM.enable", map[string]any{}, &out) != nil {
		return nil
	}
	var doc struct {
		Root json.RawMessage `json:"root"`
	}
	if cdpSend(s, "DOM.getDocument", map[string]any{"depth": -1}, &doc) != nil {
		return nil
	}
	ids := domStyled(doc.Root, nil)
	if len(ids) != len(res.Result.Value) {
		return nil // the page changed in between
	}
	styles := make(map[int]preset.TextFormat, len(ids))
	for i, v := range res.Result.Value {
		styles[ids[i]] = preset.TextFormat{Bold: v[0], Italic: v[1], Underline: v[2]}
	}
	return styles
}

// domStyled appends the backend ids of the elements and of the text nodes
// that aren't all whitespace of DOM.getDocument's node raw to out, in
// document order, as a tree walker from the document goes (domTexts).
func domStyled(raw json.RawMessage, out []int) []int {
	var n struct {
		BackendNodeID int               `json:"backendNodeId"`
		NodeType      int               `json:"nodeType"`
		NodeValue     string            `json:"nodeValue"`
		Children      []json.RawMessage `json:"children"`
	}
	if json.Unmarshal(raw, &n) != nil {
		return out
	}
	switch n.NodeType {
	case 1:
		out = append(out, n.BackendNodeID)
	case 3:
		if jsTrim(n.NodeValue) != "" {
			out = append(out, n.BackendNodeID)
		}
		return out
	}
	for _, c := range n.Children {
		out = domStyled(c, out)
	}
	return out
}
