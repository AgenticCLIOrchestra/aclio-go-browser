package session

import (
	"fmt"
	"math"
	"slices"
	"sort"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf16"
	"unicode/utf8"

	"github.com/agenticcliorchestra/aclio-go-browser/nvdalocale"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// NVDA's content recognition (NVDA+R, globalCommands' recognizeWithUwpOcr:
// contentRecog/recogUi.recognizeNavigatorObject with Windows OCR). NVDA
// captures the navigator object's rectangle on screen and recognises its
// text, then puts its focus on a fake document of its own, "Result"
// (RecogResultNVDAObject, a cursorManager.CursorManager): a document of
// NVDA's own, the operating system focus staying in the page, so only its
// own keys go to it. It is read and
// selected with the cursor keys as any cursor manager; Enter and Space
// click the page at the word under the cursor; NVDA+F5 recognises again;
// Escape gives focus back to the page; the focus moving anywhere else
// dismisses it. Windows OCR's settings (NVDASettings' OCRLanguage,
// OCRAutoRefresh, OCRAutoSayAllOnResult; uwpOcr's language, autoRefresh,
// autoSayAllOnResult) have it read through with say all as it first gets
// focus, and recognised again while it has focus, its new lines spoken
// (recogAutoRefresh), as RefreshableRecogResultNVDAObject does.
//
// The simulation has no Windows OCR. It captures the rectangle as NVDA does
// (Page.captureScreenshot with a clip), but nothing reads the image: the
// text is built instead from what
// Chromium has rendered as text inside the rectangle: the text boxes of a
// DOMSnapshot.captureSnapshot (one per line fragment of a text node), cut
// into words and grouped into lines by their position on screen, as an OCR
// engine groups what it reads (recogLines). Text drawn in an image, a
// canvas or an SVG path has no text box, so it isn't recognised; text an
// OCR engine couldn't see (covered by another element, transparent,
// scrolled out of its own scroll box) still is. Within a text box the
// words' positions are estimated in proportion to their characters.

// recogRect is a rectangle in the top page's viewport, CSS pixels.
type recogRect struct {
	X, Y, W, H float64
}

func (r recogRect) empty() bool { return !(r.W > 0 && r.H > 0) }

// intersect is the part of r inside o (empty when none).
func (r recogRect) intersect(o recogRect) recogRect {
	x0, y0 := max(r.X, o.X), max(r.Y, o.Y)
	x1, y1 := min(r.X+r.W, o.X+o.W), min(r.Y+r.H, o.Y+o.H)
	if x1 <= x0 || y1 <= y0 {
		return recogRect{}
	}
	return recogRect{x0, y0, x1 - x0, y1 - y0}
}

// recogBox is one rendered text box: its text and its rectangle.
type recogBox struct {
	Text string
	recogRect
}

// recogWordBox is a recognised word and its rectangle. joinLeft and
// joinRight are set where its text box starts or ends in the middle of a
// word (no space there): a word in the next box touching it is the same
// word on screen ("Hel<b>lo</b>").
type recogWordBox struct {
	Text string
	recogRect
	joinLeft, joinRight bool
}

// recogLines builds an OCR result's lines from text boxes: each box's words
// whose centre is inside clip, grouped into lines by vertical overlap (a
// word joins the line it overlaps by at least half of the lower of the
// two), the lines top to bottom, each one's words left to right, and words
// that touch across two boxes joined. Blank boxes and boxes with no area
// give nothing.
func recogLines(boxes []recogBox, clip recogRect) [][]recogWordBox {
	var words []recogWordBox
	for _, b := range boxes {
		if b.empty() {
			continue
		}
		text := []rune(b.Text)
		n := float64(len(text))
		for i := 0; i < len(text); {
			if unicode.IsSpace(text[i]) {
				i++
				continue
			}
			j := i
			for j < len(text) && !unicode.IsSpace(text[j]) {
				j++
			}
			x0, x1 := b.X+b.W*float64(i)/n, b.X+b.W*float64(j)/n
			w := recogWordBox{Text: string(text[i:j]), recogRect: recogRect{x0, b.Y, x1 - x0, b.H}, joinLeft: i == 0, joinRight: j == len(text)}
			cx, cy := w.X+w.W/2, w.Y+w.H/2
			if cx >= clip.X && cx < clip.X+clip.W && cy >= clip.Y && cy < clip.Y+clip.H {
				words = append(words, w)
			}
			i = j
		}
	}
	// Top to bottom (then left to right), so each line is met at its top.
	sort.SliceStable(words, func(i, j int) bool {
		if words[i].Y != words[j].Y {
			return words[i].Y < words[j].Y
		}
		return words[i].X < words[j].X
	})
	type line struct {
		top, bottom float64
		words       []recogWordBox
	}
	var lines []*line
	for _, w := range words {
		var best *line
		bestOverlap := 0.0
		for _, l := range lines {
			overlap := min(l.bottom, w.Y+w.H) - max(l.top, w.Y)
			if overlap >= min(l.bottom-l.top, w.H)/2 && overlap > bestOverlap {
				best, bestOverlap = l, overlap
			}
		}
		if best == nil {
			lines = append(lines, &line{top: w.Y, bottom: w.Y + w.H, words: []recogWordBox{w}})
			continue
		}
		best.top, best.bottom = min(best.top, w.Y), max(best.bottom, w.Y+w.H)
		best.words = append(best.words, w)
	}
	sort.SliceStable(lines, func(i, j int) bool { return lines[i].top < lines[j].top })
	out := make([][]recogWordBox, 0, len(lines))
	for _, l := range lines {
		sort.SliceStable(l.words, func(i, j int) bool { return l.words[i].X < l.words[j].X })
		var merged []recogWordBox
		for _, w := range l.words {
			if k := len(merged) - 1; k >= 0 {
				p := &merged[k]
				gap := w.X - (p.X + p.W)
				if p.joinRight && w.joinLeft && gap <= max(1, 0.08*min(p.H, w.H)) && gap >= -max(1, 0.08*min(p.H, w.H)) {
					top, bottom := min(p.Y, w.Y), max(p.Y+p.H, w.Y+w.H)
					p.Text += w.Text
					p.W = w.X + w.W - p.X
					p.Y, p.H = top, bottom-top
					p.joinRight = w.joinRight
					continue
				}
			}
			merged = append(merged, w)
		}
		out = append(out, merged)
	}
	return out
}

// recogWord is a word of a result: where it starts in the text, and its
// rectangle.
type recogWord struct {
	offset int
	rect   recogRect
}

// recogResult is a recognition result as NVDA's LinesWordsResult has it:
// the words joined by a space, each line ended by "\n"; the lines' end
// offsets; the words' start offsets and rectangles. NVDA's message window
// and Log Viewer (see browseable.go, devinfo.go) read their text through
// the same offsets (newTextResult), with no rectangles: wordOf, when set,
// is their word unit in place of the words'. With breakless (a browse mode
// document's text, as the message window's) a line feed isn't a character
// of its own, as NVDA's virtual buffer has no character between two blocks:
// it goes with the character before it, so the caret never rests on it.
type recogResult struct {
	text      []rune
	lines     []int
	words     []recogWord
	wordOf    func(text []rune, o int) (int, int)
	breakless bool
}

// newTextResult is text (each line ended by "\n") as a result read by
// offsets, its words those wordOf finds.
func newTextResult(text string, wordOf func(text []rune, o int) (int, int), breakless bool) *recogResult {
	r := &recogResult{text: []rune(text), wordOf: wordOf, breakless: breakless}
	for i, c := range r.text {
		if c == '\n' {
			r.lines = append(r.lines, i+1)
		}
	}
	return r
}

// newRecogResult is the result of lines (LinesWordsResult._parseData).
func newRecogResult(lines [][]recogWordBox) *recogResult {
	r := &recogResult{}
	for _, l := range lines {
		for i, w := range l {
			if i > 0 {
				r.text = append(r.text, ' ')
			}
			r.words = append(r.words, recogWord{offset: len(r.text), rect: w.recogRect})
			r.text = append(r.text, []rune(w.Text)...)
		}
		r.text = append(r.text, '\n')
		r.lines = append(r.lines, len(r.text))
	}
	return r
}

// recogUnit is a text unit of the result.
type recogUnit int

const (
	recogCharacter recogUnit = iota
	recogWordUnit
	recogLine // also NVDA's paragraph (OffsetsTextInfo._getParagraphOffsets)
	recogSentenceUnit
)

// unitAt is the unit around offset o (LwrTextInfo's _getLineOffsets and
// _getWordOffsets: a word runs to the next word's start; past the last
// line, the line is empty, at the text's end).
func (r *recogResult) unitAt(u recogUnit, o int) (int, int) {
	n := len(r.text)
	switch u {
	case recogCharacter:
		if r.breakless && o >= 0 && o < n {
			switch {
			case r.text[o] == '\n' && o > 0 && r.text[o-1] != '\n':
				return o - 1, o + 1
			case r.text[o] != '\n' && o+1 < n && r.text[o+1] == '\n':
				return o, o + 2
			}
		}
		return o, o + 1
	case recogWordUnit:
		if r.wordOf != nil {
			return r.wordOf(r.text, o)
		}
		start := 0
		for _, w := range r.words {
			if w.offset > o {
				return start, w.offset
			}
			start = w.offset
		}
		return start, n
	case recogSentenceUnit:
		// ICU's sentences, over the paragraph (a line).
		ls, le := r.unitAt(recogLine, o)
		starts, ends := fieldChunks(r.text[ls:le], nil, 0, preset.NVDASayAllSentence)
		for i := range starts {
			if o-ls >= starts[i] && o-ls < ends[i] {
				return ls + starts[i], ls + ends[i]
			}
		}
		return ls, le
	}
	start := 0
	for _, e := range r.lines {
		if e > o {
			return start, e
		}
		start = e
	}
	return start, n
}

// move moves offset from by count units (negative: back) as
// OffsetsTextInfo.move does, the end point given (endPoint "start", "end",
// or "" for a collapsed range), and reports where to and whether it moved.
func (r *recogResult) move(u recogUnit, from, count int, endPoint string) (int, bool) {
	low, high := 0, len(r.text)+1 // a move may go one past the end
	if r.breakless {
		high = len(r.text) // not in a virtual buffer (allowMoveToUnitOffsetPastEnd)
	}
	offset, last, done, first := from, 0, 0, true
	for done != count && (first || count > 0 && offset > last || count < 0 && offset < last) &&
		(offset < high || count < 0) && (offset > low || count > 0) {
		first = false
		last = offset
		if count < 0 && offset > low {
			offset--
		}
		s, e := r.unitAt(u, offset)
		if count < 0 {
			offset = s
			done--
		} else {
			offset = e
			done++
		}
	}
	tooFar := offset >= high
	if endPoint == "end" {
		tooFar = offset > high
	}
	if count > 0 && offset <= from || count < 0 && offset >= from || offset < low || tooFar {
		return from, false
	}
	return offset, true
}

// textOf is the result's text from s to e.
func (r *recogResult) textOf(s, e int) []rune {
	s, e = min(max(s, 0), len(r.text)), min(max(e, 0), len(r.text))
	return r.text[s:max(s, e)]
}

// wordAt is the word whose rectangle NVDA clicks for offset o: the last
// one starting at or before it (LwrTextInfo._getBoundingRectFromOffset).
func (r *recogResult) wordAt(o int) (recogWord, bool) {
	var w recogWord
	found := false
	for _, n := range r.words {
		if n.offset > o {
			break
		}
		w, found = n, true
	}
	return w, found
}

// recogDoc is NVDA's Result document while it has NVDA's focus: its
// result, the rectangle recognised (NVDA+F5 recognises it again, as NVDA
// captures the same screen rectangle), its selection and which end of it
// is anchored (docCaret).
//
// Windows OCR's automatic refresh (RefreshableRecogResultNVDAObject with
// uwpOcr.autoRefresh): scheduled is a recognition waiting
// (_scheduleRecognize's core.callLater), due once an action has gone by
// since it was scheduled (see recogAutoRefresh); monitoring is LiveText
// watching the text for new lines (startMonitoring, from event_gainFocus;
// stopMonitoring as it loses focus or a refresh fails); sayAllOnFocus is
// _shouldSayAllOnFirstFocus (uwpOcr.autoSayAllOnResult).
type recogDoc struct {
	res  *recogResult
	clip recogRect
	docCaret
	scheduled, due bool
	monitoring     bool
	sayAllOnFocus  bool
}

// docCaret is a cursor manager's selection in a result's text, start to
// end (the caret is at its start, collapsed), and which end of it is
// anchored (isTextSelectionAnchoredAtStart).
type docCaret struct {
	start, end      int
	anchoredAtStart bool
}

// recogNavRectJS is the navigator object's rectangle in the top page's
// viewport, CSS pixels (NVDAObject.location): an element's border box, a
// text node's text, a document's viewport; [left, top, width, height], or
// null when it has none.
const recogNavRectJS = `function () {
  let r;
  if (this.nodeType === 9) {
    const v = this.defaultView;
    if (!v) return null;
    r = {left: 0, top: 0, width: v.innerWidth, height: v.innerHeight};
  } else if (this.nodeType === 3) {
    const range = document.createRange();
    range.selectNodeContents(this);
    r = range.getBoundingClientRect();
  } else if (this.nodeType === 1) {
    r = this.getBoundingClientRect();
  } else {
    return null;
  }
  let x = r.left, y = r.top;
  try {
    let w = (this.nodeType === 9 ? this : this.ownerDocument).defaultView;
    while (w && w.frameElement) {
      const f = w.frameElement, b = f.getBoundingClientRect(), cs = getComputedStyle(f);
      x += b.left + f.clientLeft + parseFloat(cs.paddingLeft || '0');
      y += b.top + f.clientTop + parseFloat(cs.paddingTop || '0');
      w = w.parent;
    }
  } catch (e) {}
  return [x, y, r.width, r.height];
}`

// recogSnapshot is the part of a DOMSnapshot.captureSnapshot recognition
// reads: the layout's text and bounds, its text boxes, the frames.
type recogSnapshot struct {
	Documents []struct {
		Nodes struct {
			ContentDocumentIndex struct {
				Index []int `json:"index"`
				Value []int `json:"value"`
			} `json:"contentDocumentIndex"`
		} `json:"nodes"`
		Layout struct {
			NodeIndex []int       `json:"nodeIndex"`
			Bounds    [][]float64 `json:"bounds"`
			Text      []int       `json:"text"`
			Styles    [][]int     `json:"styles"`
		} `json:"layout"`
		TextBoxes struct {
			LayoutIndex []int       `json:"layoutIndex"`
			Bounds      [][]float64 `json:"bounds"`
			Start       []int       `json:"start"`
			Length      []int       `json:"length"`
		} `json:"textBoxes"`
		ScrollOffsetX float64 `json:"scrollOffsetX"`
		ScrollOffsetY float64 `json:"scrollOffsetY"`
	} `json:"documents"`
	Strings []string `json:"strings"`
}

// recogStyles are the computed styles recogBoxes reads, in this order.
var recogStyles = []string{"visibility", "border-left-width", "border-top-width", "padding-left", "padding-top"}

// recogBoxes is every visible text box Chromium has rendered in a's page,
// its frames' included, in the top viewport's CSS pixels; a frame's boxes
// are cut to the frame.
func recogBoxes(a *announcer) ([]recogBox, error) {
	var snap recogSnapshot
	if err := cdpSend(a.cdp, "DOMSnapshot.captureSnapshot", map[string]any{"computedStyles": recogStyles}, &snap); err != nil {
		return nil, err
	}
	str := func(i int) string {
		if i >= 0 && i < len(snap.Strings) {
			return snap.Strings[i]
		}
		return ""
	}
	style := func(d, li, i int) string {
		s := snap.Documents[d].Layout.Styles
		if li < len(s) && i < len(s[li]) {
			return str(s[li][i])
		}
		return ""
	}
	px := func(s string) float64 {
		v, _ := strconv.ParseFloat(strings.TrimSuffix(s, "px"), 64)
		return v
	}
	// Each document's origin in the top viewport and the frame cutting it:
	// a frame's content box, from its element in its parent document.
	type place struct {
		x, y float64
		clip recogRect
		ok   bool
	}
	places := make([]place, len(snap.Documents))
	if len(places) > 0 {
		places[0] = place{x: -snap.Documents[0].ScrollOffsetX, y: -snap.Documents[0].ScrollOffsetY, clip: recogRect{-1e9, -1e9, 2e9, 2e9}, ok: true}
	}
	for d := range snap.Documents {
		p := places[d]
		if !p.ok {
			continue
		}
		doc := snap.Documents[d]
		layoutOf := map[int]int{}
		for li, ni := range doc.Layout.NodeIndex {
			layoutOf[ni] = li
		}
		for i, ni := range doc.Nodes.ContentDocumentIndex.Index {
			if i >= len(doc.Nodes.ContentDocumentIndex.Value) {
				break
			}
			child := doc.Nodes.ContentDocumentIndex.Value[i]
			li, ok := layoutOf[ni]
			if child <= d || child >= len(places) || !ok || li >= len(doc.Layout.Bounds) || len(doc.Layout.Bounds[li]) != 4 {
				continue
			}
			b := doc.Layout.Bounds[li]
			fx := p.x + b[0] + px(style(d, li, 1)) + px(style(d, li, 3))
			fy := p.y + b[1] + px(style(d, li, 2)) + px(style(d, li, 4))
			frame := recogRect{p.x + b[0], p.y + b[1], b[2], b[3]}.intersect(p.clip)
			c := snap.Documents[child]
			places[child] = place{x: fx - c.ScrollOffsetX, y: fy - c.ScrollOffsetY, clip: frame, ok: true}
		}
	}
	var out []recogBox
	for d, doc := range snap.Documents {
		p := places[d]
		if !p.ok {
			continue
		}
		tb := doc.TextBoxes
		for i, li := range tb.LayoutIndex {
			if i >= len(tb.Bounds) || i >= len(tb.Start) || i >= len(tb.Length) || len(tb.Bounds[i]) != 4 || li < 0 || li >= len(doc.Layout.Text) {
				continue
			}
			if v := style(d, li, 0); v == "hidden" || v == "collapse" {
				continue
			}
			units := utf16.Encode([]rune(str(doc.Layout.Text[li])))
			s, n := tb.Start[i], tb.Length[i]
			if s < 0 || n <= 0 || s >= len(units) {
				continue
			}
			text := string(utf16.Decode(units[s:min(s+n, len(units))]))
			b := tb.Bounds[i]
			r := recogRect{p.x + b[0], p.y + b[1], b[2], b[3]}
			if r.intersect(p.clip).empty() {
				continue
			}
			out = append(out, recogBox{Text: text, recogRect: r})
		}
	}
	return out, nil
}

// recognize recognises what is in clip, in the top viewport: it captures
// the rectangle's pixels as NVDA does (Page.captureScreenshot, a failure
// failing the recognition), though nothing reads them, then takes the text
// boxes there as lines and words.
func recognize(a *announcer, clip recogRect) (*recogResult, error) {
	var vp []float64
	if err := evalValue(a, `[innerWidth, innerHeight, scrollX, scrollY]`, &vp); err != nil {
		return nil, err
	}
	if len(vp) == 4 {
		clip = clip.intersect(recogRect{0, 0, vp[0], vp[1]})
		if !clip.empty() {
			// The clip is in the document's coordinates.
			var shot struct {
				Data string `json:"data"`
			}
			if err := cdpSend(a.cdp, "Page.captureScreenshot", map[string]any{"format": "png", "clip": map[string]any{
				"x": clip.X + vp[2], "y": clip.Y + vp[3], "width": clip.W, "height": clip.H, "scale": 1,
			}}, &shot); err != nil {
				return nil, err
			}
		}
	}
	boxes, err := recogBoxes(a)
	if err != nil {
		return nil, err
	}
	return newRecogResult(recogLines(boxes, clip)), nil
}

// recognizeNavigator is NVDA+R (recogUi.recognizeNavigatorObject): with
// focus already on a result, "Already in a content recognition result";
// with a navigator object that has no box on screen, or an empty one,
// "Content is not visible"; otherwise "Recognizing", then the Result
// document, which gets NVDA's focus, or "Recognition failed".
func recognizeNavigator(a *announcer, st *nvdaState) (string, error) {
	// UwpOcr(), made before anything else, takes the configured language,
	// setting the initial one when none is (getConfigLanguage).
	if st.settings.OCRLanguage == "" {
		st.settings.OCRLanguage = preset.NVDAOCRLanguages[0]
	}
	if st.recog != nil {
		messageNVDA(a, tr(a, "Already in a content recognition result"))
		return "NVDA is already in its Result document: it recognised nothing again. Escape goes back to the page.", nil
	}
	defer a.cdp.Send("Runtime.releaseObjectGroup", map[string]any{"objectGroup": reportGroup}) //nolint:errcheck // best-effort cleanup
	full, err := vbufFor(a)
	if err != nil {
		return "", err
	}
	n := -1
	if len(full.nodes) > 0 {
		n = navNode(a, st, full)
	}
	for n >= 0 && full.nodes[n].ax.BackendNodeID == 0 {
		n = full.nodes[n].parent
	}
	var r []float64
	if n >= 0 {
		id, err := resolveBackend(a.cdp, full.nodes[n].ax.BackendNodeID, reportGroup)
		if err != nil {
			return "", err
		}
		if err := callOn(a, id, recogNavRectJS, &r); err != nil {
			return "", err
		}
	}
	// NVDA's location is in whole pixels (RecogImageInfo: a width or
	// height of 0 isn't visible).
	if len(r) != 4 || math.Round(r[2]) <= 0 || math.Round(r[3]) <= 0 {
		messageNVDA(a, tr(a, "Content is not visible"))
		return "NVDA's navigator object has no box on screen: there is nothing to recognise.", nil
	}
	messageNVDA(a, tr(a, "Recognizing"))
	clip := recogRect{r[0], r[1], r[2], r[3]}
	res, err := recognize(a, clip)
	if err != nil {
		messageNVDA(a, tr(a, "Recognition failed"))
		return "NVDA's content recognition failed: " + err.Error(), nil
	}
	st.math = nil // NVDA's focus leaves the math it was interacting with
	// _onFirstResult: the focus, say all on it, the next recognition.
	d := &recogDoc{res: res, clip: clip, docCaret: docCaret{anchoredAtStart: true},
		sayAllOnFocus: st.settings.OCRAutoSayAllOnResult, scheduled: st.settings.OCRAutoRefresh}
	st.recog = d
	read := recogGainFocus(a, d)
	return recogResultMsg(res, d, read), nil
}

// recogResultMsg is what NVDA+R reports back, sayAll being the lines say
// all read (-1 for none).
func recogResultMsg(res *recogResult, d *recogDoc, sayAll int) string {
	what := fmt.Sprintf("%d lines of text", len(res.lines))
	if len(res.lines) == 1 {
		what = "1 line of text"
	}
	msg := "NVDA recognised its navigator object (Windows OCR, simulated from the text Chromium rendered there: text in images and canvas isn't recognised) and put its focus on its Result document, " + what +
		": keys go to it (arrows, Control+arrows, Home/End, Page Up/Down read it; Shift selects; Enter or Space clicks the word at the cursor; NVDA+F5 recognises again; Escape goes back to the page)."
	if sayAll >= 0 {
		msg += fmt.Sprintf(" Automatic say all on result is on: NVDA read %d lines of it with say all.", sayAll)
	}
	if d.scheduled {
		msg += " Automatic refresh is on: NVDA recognises the same rectangle again after each later action while the Result has its focus, and speaks the new lines."
	}
	return msg
}

// recogGainFocus is the Result document gaining NVDA's focus
// (RefreshableRecogResultNVDAObject.event_gainFocus): spoken as a document
// gaining focus, then, the first time with automatic say all on result,
// read through with say all; with automatic refresh on, LiveText watches
// its text. It returns the lines say all read, -1 for none.
func recogGainFocus(a *announcer, d *recogDoc) int {
	sayRecogFocus(a, d)
	n := -1
	if d.sayAllOnFocus {
		d.sayAllOnFocus = false
		n = recogSayAll(a, d)
	}
	if a.nvda.settings.OCRAutoRefresh {
		d.monitoring = true
	}
	return n
}

// recogSayAll reads the Result document with say all from the caret's line
// to its end (sayAll.SayAllHandler.readText(CURSOR.CARET)), the caret
// moving along, and returns how many lines it read.
func recogSayAll(a *announcer, d *recogDoc) int {
	return textSayAll(a, d.res, &d.docCaret)
}

// textSayAll is say all from caret c's line of res to its end, the caret
// moving along to the start of the last line read, and returns how many
// lines it read.
func textSayAll(a *announcer, res *recogResult, c *docCaret) int {
	defer sayAllProfile(a.nvda)() // its profile while it reads (see profiles.go)
	s, _ := res.unitAt(recogLine, c.start)
	n := 0
	for i, e := range res.lines {
		start := 0
		if i > 0 {
			start = res.lines[i-1]
		}
		if e <= s {
			continue
		}
		if t := strings.TrimSpace(string(res.textOf(start, e))); t != "" {
			sayNVDA(a, t)
		}
		c.start, c.end = start, start
		n++
	}
	return n
}

// recogHasFocus reports whether st's Result document has NVDA's focus: it
// is open, and none of NVDA's windows (a message window opened from it, the
// Elements List, the settings dialog, Find) nor a JavaScript dialog has it.
func recogHasFocus(a *announcer, st *nvdaState) bool {
	return st.recog != nil && st.message == nil && st.dialog == nil && st.settingsPanel == nil &&
		st.find == nil && st.notFound == "" && st.jsDialog == nil && !dialogOpen(a.gate)
}

// recogOnResult is RefreshableRecogResultNVDAObject._onResult: a new
// recognition of d's rectangle (or its failure, err), d having NVDA's
// focus. A failure says "Refresh of recognition result failed" and stops
// LiveText, scheduling nothing more. Otherwise the result is replaced, the
// caret kept at its offsets (makeTextInfo(bookmark)), LiveText speaks the
// new lines (recogLiveText) while it watches, and with automatic refresh
// on the next recognition is scheduled. It reports whether it succeeded.
func recogOnResult(a *announcer, d *recogDoc, res *recogResult, err error) bool {
	if err != nil {
		messageNVDA(a, tr(a, "Refresh of recognition result failed"))
		d.monitoring = false
		return false
	}
	old := d.res
	d.res = res
	d.start, d.end = min(d.start, len(res.text)), min(d.end, len(res.text))
	if d.monitoring {
		recogLiveText(a, old, res)
	}
	if a.nvda.settings.OCRAutoRefresh {
		d.scheduled = true
	}
	return true
}

// recogNewLines is LiveText's new text, as diffHandler.DiffMatchPatch.diff
// gives it (LiveText.diffAlgo, prefer_dmp, with terminals.diffAlgo's default):
// a character diff of the old text and the new one (chardiff.go), of which
// only the inserted pieces are kept, each ending in a newline (one added if
// it ends in neither "\n" nor "\r"), split into lines (str.splitlines), lines
// empty or only spaces left out. A line changed in part gives the text
// inserted into it ("busy" for "Status: idle" becoming "Status: busy").
func recogNewLines(old, cur []rune) []string {
	var out []string
	for _, d := range dmpCleanupSemantic(dmpDiffMain(old, cur, true)) {
		if d.op != dmpInsert {
			continue
		}
		text := string(d.text)
		if !strings.HasSuffix(text, "\n") && !strings.HasSuffix(text, "\r") {
			text += "\n"
		}
		for _, l := range pySplitLines(text) {
			if l != "" && !pyIsSpace(l) {
				out = append(out, l)
			}
		}
	}
	return out
}

// recogLiveText speaks the Result document's new text as LiveText._monitor
// does, with presentation.reportDynamicContentChanges on: each line of the
// text inserted (recogNewLines, speech.speakText), except a single line of
// one character (stripped), taken for a typed character.
func recogLiveText(a *announcer, old, res *recogResult) {
	if !a.nvda.settings.ReportDynamicContentChanges {
		return
	}
	lines := recogNewLines(old.text, res.text)
	if len(lines) == 1 && utf8.RuneCountInString(strings.TrimSpace(lines[0])) == 1 {
		return
	}
	for _, l := range lines {
		sayNVDA(a, l)
	}
}

// recogAutoRefresh is the time an action took going by for the Result
// document's automatic refresh, run after each action Perform does (a wait
// included). The simulation has no timer: a recognition scheduled
// (_scheduleRecognize, every autoRefreshInterval, 1500 ms) runs once an
// action has gone by since, then is scheduled again, so the same rectangle
// is recognised after each later action while the Result has NVDA's focus.
// A Result that has lost it (a message window opened from it, say) stops
// LiveText (event_loseFocus), and a recognition due then does nothing and
// schedules no other (_recognize, the user having left the result).
func recogAutoRefresh(a *announcer) {
	if a == nil {
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	st := a.nvda
	if st == nil || st.recog == nil {
		return
	}
	d := st.recog
	focused := a.cdp != nil && recogHasFocus(a, st)
	if !focused {
		d.monitoring = false
	}
	if d.scheduled && d.due {
		d.scheduled = false
		if focused {
			res, err := recognize(a, d.clip)
			recogOnResult(a, d, res, err)
		}
	}
	d.due = d.scheduled
}

// sayRecogFocus says the Result document gaining focus, as NVDA speaks a
// document's focus: its name and role, then the selected text, or the line
// at the caret.
func sayRecogFocus(a *announcer, d *recogDoc) {
	items := []string{tr(a, "Result"), tr(a, "document")}
	sayNVDA(a, items...)
	if d.start != d.end {
		sayNVDA(a, nvdalocale.TF(localeOf(a), "", "selected %s", string(d.res.textOf(d.start, d.end))))
		return
	}
	sayRecogUnit(a, d.res, recogLine, d.start)
}

// sayRecogUnit says the unit at offset o as NVDA reads it moving the caret
// (speakTextInfo, reason CARET): a character spelled (a line feed by its
// name), a word of one character spelled, blank text "blank".
func sayRecogUnit(a *announcer, res *recogResult, u recogUnit, o int) {
	s, e := res.unitAt(u, o)
	t := res.textOf(s, e)
	if u == recogCharacter && res.breakless && len(t) == 2 && t[1] == '\n' {
		t = t[:1] // the line feed going with it isn't a character there
	}
	loc := speechLocale(a) // the text has no language: NVDA's default
	blank := docBlank(string(t))
	switch {
	case u == recogCharacter && len(t) == 1 && t[0] == '\n':
		sayNVDA(a, spellName(loc, settingsOf(a), "\n"))
	case u == recogCharacter && len(t) == 1:
		sayNVDA(a, append(spellCharIn(a, loc, res.text, s), delayedDescriptionIn(a, loc, res.text, s)...)...)
	case blank:
		sayNVDA(a, tr(a, "blank"))
	case u == recogWordUnit && len([]rune(strings.TrimSpace(string(t)))) == 1:
		w := []rune(strings.TrimSpace(string(t)))
		sayNVDA(a, spellCharIn(a, loc, w, 0)...)
	default:
		// The word's space, the line's line feed, aren't spoken.
		sayNVDA(a, strings.TrimSpace(string(t)))
	}
}

// recogCaretMove moves the caret as cursorManager's
// _caretMovementScriptHelper does: from the selection (its end, less one
// character, when text is selected forwards), or from first or last (pos
// "first", "last"); to the start (or, with posEnd, the last character) of
// posUnit there; by count units; then reads the unit there, and what is no
// longer selected.
func recogCaretMove(a *announcer, res *recogResult, d *docCaret, u recogUnit, count int, pos string, posUnit *recogUnit, posEnd bool) {
	os, oe := d.start, d.end
	if pos == "first" {
		os, oe = 0, 0
	} else if pos == "last" {
		os, _ = res.unitAt(recogCharacter, max(len(res.text)-1, 0))
		oe = os
	}
	p := os
	if d.anchoredAtStart {
		p = oe
		if os != oe {
			if q, ok := res.move(recogCharacter, p, -1, ""); ok {
				p = q
			}
		}
	}
	if posUnit != nil {
		s, e := res.unitAt(*posUnit, p)
		p = s
		if posEnd {
			p = e
			if q, ok := res.move(recogCharacter, p, -1, ""); ok {
				p = q
			}
		}
	}
	if count != 0 {
		p, _ = res.unitAt(u, p)
		if q, ok := res.move(u, p, count, ""); ok {
			p = q
		}
	}
	sayRecogUnit(a, res, u, p)
	if os != oe {
		speakSelectionChange(a, res.text, selection{os, oe}, selection{p, p}, false)
	}
	d.start, d.end = p, p
}

// recogSelect moves the selection as cursorManager's
// _selectionMovementScriptHelper does: to position to ("first", "last",
// "all") and/or by count units from its active end, and says what was
// selected or unselected.
func recogSelect(a *announcer, res *recogResult, d *docCaret, u recogUnit, count int, to string) {
	os, oe := d.start, d.end
	ns, ne := os, oe
	switch to {
	case "first":
		ns, ne = 0, 0
	case "last":
		ns, _ = res.unitAt(recogCharacter, max(len(res.text)-1, 0))
		ne = ns
	case "all":
		ns, ne = 0, len(res.text)
	}
	if to != "" && os == oe {
		d.anchoredAtStart = ns >= os
	}
	if count != 0 {
		if os == oe {
			d.anchoredAtStart = count > 0
		}
		p := ns
		if d.anchoredAtStart {
			p = ne
		}
		end := "end"
		if count < 0 {
			end = "start"
		}
		if q, ok := res.move(u, p, count, end); ok {
			p = q
		}
		ns, ne = p, p
	}
	if to != "all" {
		if !d.anchoredAtStart {
			if ns > oe {
				ns = oe // selecting forwards now
				d.anchoredAtStart = true
			} else {
				ne = oe
			}
		} else {
			if ns < os {
				ne = os // selecting backwards now
				d.anchoredAtStart = false
			} else {
				ns = os
			}
		}
	}
	if ns > ne {
		ns, ne = ne, ns
	}
	ne = min(ne, len(res.text))
	d.start, d.end = ns, ne
	speakSelectionChange(a, res.text, selection{os, oe}, selection{ns, ne}, false)
}

// recogActivate clicks the page where the word at the caret is
// (textInfos.TextInfo.activate: a primary click at pointAtStart, the top
// left of the word's rectangle, just inside it here), the pointer put back
// where it was.
func recogActivate(a *announcer, d *recogDoc) (string, error) {
	w, ok := d.res.wordAt(d.start)
	if !ok {
		return "NVDA's Result document has no text at its cursor: nothing was clicked.", nil
	}
	x, y := w.rect.X+min(1, w.rect.W/2), w.rect.Y+min(1, w.rect.H/2)
	st := a.nvda
	mouse := mouseOf(a)
	if err := mouse.Click(x, y); err != nil {
		return "", err
	}
	if err := mouse.Move(st.mouseX, st.mouseY); err != nil {
		return "", err
	}
	return fmt.Sprintf("NVDA clicked the page at the top left of the recognised word at its cursor (%.0f, %.0f); whatever the page does is heard as any change.", x, y), nil
}

// recogRefresh is NVDA+F5 (RefreshableRecogResultNVDAObject.
// script_refreshBuffer): with automatic refresh on, "The result of content
// recognition is already automatically updated", and nothing recognised;
// otherwise the same rectangle recognised again, the caret kept at its
// offsets (recogOnResult); nothing is said, unless it fails or LiveText
// still watches the text (automatic refresh turned off since the Result got
// focus), which speaks the new lines.
func recogRefresh(a *announcer, d *recogDoc) string {
	if a.nvda.settings.OCRAutoRefresh {
		messageNVDA(a, tr(a, "The result of content recognition is already automatically updated"))
		return "NVDA recognised nothing: automatic refresh (NVDASettings.OCRAutoRefresh) already recognises its Result document's rectangle again after each action. The key didn't reach the page."
	}
	res, err := recognize(a, d.clip)
	if !recogOnResult(a, d, res, err) {
		return "NVDA couldn't recognise its Result document's rectangle again: " + err.Error()
	}
	msg := "NVDA recognised the same rectangle again: its Result document has the new text (" + recogLineCount(res) + "), its cursor kept where it was."
	if d.monitoring {
		return msg + " NVDA spoke the lines that are new, if any."
	}
	return msg + " NVDA said nothing."
}

func recogLineCount(res *recogResult) string {
	if len(res.lines) == 1 {
		return "1 line"
	}
	return fmt.Sprintf("%d lines", len(res.lines))
}

// recogKey handles key k while NVDA's Result document has its focus, and
// returns what to report back, and whether the key is one of the Result's
// own (the others go the normal way).
func recogKey(a *announcer, st *nvdaState, k key, repeats int) (string, bool, error) {
	d := st.recog
	id := gestureID(k)
	is := func(gs ...string) bool {
		return slices.ContainsFunc(gs, func(g string) bool { return gestureID(parseKey(g)) == id })
	}
	const read = "NVDA read its Result document at its cursor; the key didn't reach the page."
	const selected = "NVDA changed its selection in its Result document; the key didn't reach the page."
	reported := "NVDA reported this in its Result document; nothing changed, and the key didn't reach the page."
	switch {
	case is("NVDA+r"):
		msg, err := recognizeNavigator(a, st)
		return msg, true, err
	case is("enter", "space"):
		msg, err := recogActivate(a, d)
		return msg, true, err
	case is("escape"):
		st.recog = nil
		buf, err := vbufFor(a)
		if err != nil {
			return "", true, err
		}
		returnToDocument(a, buf)
		return "NVDA dismissed its Result document: focus is back in the page.", true, nil
	case is("NVDA+control+f", "NVDA+f3", "NVDA+shift+f3"):
		messageNVDA(a, tr(a, "Not supported in this document"))
		return "NVDA's Find doesn't work in its Result document; nothing changed, and the key didn't reach the page.", true, nil
	case is("NVDA+f5"):
		return recogRefresh(a, d), true, nil
	case is("NVDA+upArrow"):
		onDemand(st, func() {
			s, e := d.res.unitAt(recogLine, d.start)
			t := strings.TrimRight(string(d.res.textOf(s, e)), "\n")
			if repeats > 0 && strings.TrimSpace(t) != "" {
				saySpelling(a, t, repeats > 1)
				return
			}
			sayRecogUnit(a, d.res, recogLine, d.start)
		})
		return reported, true, nil
	case is("NVDA+shift+upArrow"):
		onDemand(st, func() {
			t := d.res.textOf(d.start, d.end)
			switch {
			case len(t) == 0:
				messageNVDA(a, tr(a, "No selection"))
			case repeats > 0 && len(t) < maxSelectionLength(settingsOf(a)):
				saySpelling(a, string(t), repeats > 1)
			default:
				sayNVDA(a, selectedMessage(localeOf(a), settingsOf(a), t))
			}
		})
		return reported, true, nil
	case is("NVDA+tab"):
		onDemand(st, func() { sayRecogFocus(a, d) })
		return reported, true, nil
	case is("NVDA+t"):
		msg, err := report(a, reportTitle, false, repeats)
		return msg, true, err
	case is("NVDA+downArrow"):
		// Say all from the caret's line, the caret moving along.
		n := recogSayAll(a, d)
		return fmt.Sprintf("NVDA read %d lines of its Result document with say all, to its end.", n), true, nil
	case is("control+c"):
		t := d.res.textOf(d.start, d.end)
		if len(t) == 0 {
			messageNVDA(a, tr(a, "No selection"))
			return reported, true, nil
		}
		return "NVDA copied the selected text of its Result document; the key didn't reach the page.", true, copyText(a, string(t))
	}
	switch cursorManagerKey(a, d.res, &d.docCaret, is) {
	case cursorMoved:
		return read, true, nil
	case cursorSelected:
		return selected, true, nil
	}
	return "", false, nil
}

// cursorKeyKind is what a cursor manager's key did (cursorManagerKey).
type cursorKeyKind int

const (
	cursorNone     cursorKeyKind = iota // not one of its keys
	cursorMoved                         // the caret moved, and NVDA read there
	cursorSelected                      // the selection changed
)

// cursorManagerKey runs cursorManager's caret and selection scripts
// (CursorManager.__gestures) for the key is matches, over res with
// selection d: the arrows, Control with them (words, paragraphs: a line
// here), Alt+Up / Down arrow (sentences), Home / End, Page Up / Down,
// Control+Home / End, Shift with all of them, and Control+A. Control+C,
// which copies, is the caller's.
func cursorManagerKey(a *announcer, res *recogResult, d *docCaret, is func(...string) bool) cursorKeyKind {
	line := recogLine
	switch {
	case is("control+a"):
		recogSelect(a, res, d, recogCharacter, 0, "all")
		return cursorSelected
	case is("pageUp", "pageDown"):
		n := linesPerPage(a)
		if is("pageUp") {
			n = -n
		}
		recogCaretMove(a, res, d, recogLine, n, "", nil, false)
	case is("upArrow", "downArrow", "control+upArrow", "control+downArrow"):
		n := 1
		if is("upArrow", "control+upArrow") {
			n = -1
		}
		recogCaretMove(a, res, d, recogLine, n, "", nil, false)
	case is("leftArrow", "rightArrow"):
		n := 1
		if is("leftArrow") {
			n = -1
		}
		recogCaretMove(a, res, d, recogCharacter, n, "", nil, false)
	case is("control+leftArrow", "control+rightArrow"):
		n := 1
		if is("control+leftArrow") {
			n = -1
		}
		recogCaretMove(a, res, d, recogWordUnit, n, "", nil, false)
	case is("alt+upArrow", "alt+downArrow"):
		n := 1
		if is("alt+upArrow") {
			n = -1
		}
		recogCaretMove(a, res, d, recogSentenceUnit, n, "", nil, false)
	case is("home", "end"):
		recogCaretMove(a, res, d, recogCharacter, 0, "", &line, is("end"))
	case is("control+home"):
		recogCaretMove(a, res, d, recogLine, 0, "first", nil, false)
	case is("control+end"):
		recogCaretMove(a, res, d, recogLine, 0, "last", nil, false)
	case is("shift+rightArrow", "shift+leftArrow"):
		n := 1
		if is("shift+leftArrow") {
			n = -1
		}
		recogSelect(a, res, d, recogCharacter, n, "")
		return cursorSelected
	case is("shift+control+rightArrow", "shift+control+leftArrow"):
		n := 1
		if is("shift+control+leftArrow") {
			n = -1
		}
		recogSelect(a, res, d, recogWordUnit, n, "")
		return cursorSelected
	case is("shift+downArrow", "shift+upArrow", "shift+control+downArrow", "shift+control+upArrow"):
		n := 1
		if is("shift+upArrow", "shift+control+upArrow") {
			n = -1
		}
		recogSelect(a, res, d, recogLine, n, "")
		return cursorSelected
	case is("shift+pageDown", "shift+pageUp"):
		n := linesPerPage(a)
		if is("shift+pageUp") {
			n = -n
		}
		recogSelect(a, res, d, recogLine, n, "")
		return cursorSelected
	case is("shift+end"):
		recogSelect(a, res, d, recogLine, 1, "")
		return cursorSelected
	case is("shift+home"):
		// Only when the active end is after the start of the line the
		// selection starts on (selectToBeginningOfLine).
		active := d.end
		if !d.anchoredAtStart {
			active = d.start
		}
		if ls, _ := res.unitAt(recogLine, d.start); active > ls {
			recogSelect(a, res, d, recogLine, -1, "")
		}
		return cursorSelected
	case is("shift+control+home"):
		recogSelect(a, res, d, recogCharacter, 0, "first")
		return cursorSelected
	case is("shift+control+end"):
		recogSelect(a, res, d, recogCharacter, 1, "last")
		return cursorSelected
	default:
		return cursorNone
	}
	return cursorMoved
}
