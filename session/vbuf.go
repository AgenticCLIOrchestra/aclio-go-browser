package session

import (
	"net/url"
	"slices"
	"sort"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/agenticcliorchestra/aclio-go-browser/nvdalocale"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
	"github.com/mxschmitt/playwright-go"
)

// vbuf is NVDA's browse mode virtual buffer of a page, its iframes' documents
// included: its content as lines of segments, built from Chromium's accessibility tree
// (what NVDA reads, through Chrome) and each element's CSS display (where a
// line breaks).
type vbuf struct {
	nodes     []vbufNode
	byBackend map[int]int // backendDOMNodeId -> node index
	lines     []vbufLine
	lineOf    map[int]int // node index -> the first line with content inside it
	order     []int       // node indexes in document order
	orderOf   map[int]int // node index -> its position in order
	dom       pageDOM     // what the accessibility tree leaves out
	// settings are NVDA's settings the buffer was built under (nil: its
	// defaults): which fields it announces.
	settings *preset.NVDASettings
	// root is the node the buffer's document starts at (docRoot): the
	// page's root, or a dialog (or application) focus is in.
	root int
	// sets is its tree as the ordered set computation sees it (see
	// orderedset.go), made the first time a position is asked for.
	sets *osTree
	// voiceOver is set for VoiceOver's buffer (buildVoVbuf), which keeps
	// math's children, where NVDA's has math as one field (see visit).
	voiceOver bool
	// modal is, in VoiceOver's own buffers (voBuf, voFindBuf), the node
	// index plus one of the active aria-modal dialog VoiceOver is confined
	// to (voActiveModal, voScope); 0 for none, and always in NVDA's.
	modal int
	// mathSpeech is MathCAT's speech for math node n, as NVDA speaks it
	// where the math is read (see mathcat.go); nil when not given (math
	// then says nothing more than its field).
	mathSpeech func(n int) []string
	// fill is when NVDA's buffer adds each node (pre) and when it has
	// filled its children (post), by node index, made the first time
	// bufferDetails asks.
	fill []vbufFill
}

// vbufFill is a node's place in NVDA's filling of its buffer
// (GeckoVBufBackend_t::fillVBuf, depth first): pre when the node is added,
// post when its children are done.
type vbufFill struct{ pre, post int }

type vbufNode struct {
	ax       cdpAXNode
	parent   int // -1 for the root
	children []int
	display  string
	field    preset.BrowseField
	cat      preset.BrowseCategory
	internal string // Chromium's internal role (StaticText, LineBreak, ListMarker, …), if any
	// marks are a StaticText's text marker runs over its (trimmed) text,
	// format its formatting, when taken (see textformat.go).
	marks  []markRun
	format *preset.TextFormat
	// lang is the node's language, as Chromium gives it: the nearest lang
	// attribute on it or around it ("" for none; see language.go).
	lang string
	// encloses is set for a single-line field of NVDA's buffer (a heading,
	// a link, …) whose children are laid out as fields and text of their
	// own, the field around them: one with a focusable element inside it
	// (enclosesFocusable).
	encloses bool
}

// vbufSeg is one piece of a line: a run of text, or a single-line field
// (link, button, form field, …) or marker read as one. at is where a run
// of text starts in its node's text, in runes (a long text wrapped over
// lines goes on from there).
type vbufSeg struct {
	node  int
	text  string
	field bool
	at    int
	// cut is set for a field whose text was cut (lineSegsCut): text is what
	// is read of its content.
	cut bool
	// summary is set for a table's summary (see tableSummary), text of the
	// table node itself, inside it.
	summary bool
}

type vbufLine struct {
	segs []vbufSeg
	// indent is the line's indentation: the white space its text starts
	// with, where the page keeps it (a <pre>'s; see indentation.go).
	indent string
	// wraps is set when the line was cut at the maximum line length, so the
	// next line goes on with the same paragraph: NVDA's browse mode
	// paragraph is a line without that limit (virtualBuffers'
	// _getParagraphOffsets).
	wraps bool
	// brk is set when a line break that is text in NVDA's buffer ended the
	// line: a <br>'s "\n" or a line feed in a text node's text (a <pre>'s,
	// a text field's). gecko_ia2 keeps such a "\n" as buffer text (a node
	// whose text holds L'\n' is not unneeded space), where a block's end
	// adds no character: flatText's "\n" after a brk line is one of NVDA's
	// characters (flatSeparators).
	brk bool
	// moreBrk is how many more line breaks followed brk's: NVDA's buffer
	// keeps each "\n" of consecutive <br>s, but an empty line is dropped, so
	// its break is counted here on the line before (flatSeparators).
	moreBrk int
}

// vbufMaxLineLength is NVDA's maximum line length in browse mode under set
// (virtualBuffers.maxLineLength, 100 by default): longer lines wrap as
// wrapParagraph wraps them. 0 is no limit (NVDA 2027.2's 0:
// VBuf_getLineOffsets wraps by length only when maxLineLength > 0).
func vbufMaxLineLength(set *preset.NVDASettings) int {
	if set == nil {
		return preset.NVDAMaxLineLengthOf(preset.NVDADefaults())
	}
	return preset.NVDAMaxLineLengthOf(*set)
}

// lineText is l's text, as character navigation moves through it.
func lineText(l vbufLine) string {
	parts := make([]string, 0, len(l.segs))
	for _, s := range l.segs {
		if s.text != "" {
			parts = append(parts, s.text)
		}
	}
	return strings.Join(parts, " ")
}

// buildVbuf builds the virtual buffer of the page s is attached to, under
// NVDA's settings set (nil: its defaults); contentLang gives a document's
// Content-Language header by URL (see pageDOMOf). spell adds Chrome's own
// spell checker's markers (spellcheck.go). images, when not nil, gives the
// tree what Chrome adds to it for NVDA (nvdaImages: its unlabeled images,
// voimage.go) before the buffer is built from it.
func buildVbuf(s playwright.CDPSession, set *preset.NVDASettings, contentLang func(url string) string, spell bool, images func([]cdpAXNode)) (*vbuf, error) {
	return buildVbufAt(s, set, false, contentLang, spell, images)
}

// buildVbufAt is buildVbuf for the browse mode document focus is in
// (docRoot; forceApp: an application NVDA+Space made one for).
func buildVbufAt(s playwright.CDPSession, set *preset.NVDASettings, forceApp bool, contentLang func(url string) string, spell bool, images func([]cdpAXNode)) (*vbuf, error) {
	return buildVbufFor(s, set, forceApp, contentLang, false, spell, 0, images)
}

// buildVoVbuf is buildVbuf for VoiceOver, which walks the page by NVDA's
// buffer: a date or time input is one field there, its spin buttons inside
// it (VoiceOver has the input as its focus), where NVDA's buffer has the
// spin buttons as fields of their own (shadowfocus.go). spell adds Chrome's
// own spell checker's markers, which Chromium on a Mac hands VoiceOver as
// misspelled text (spellcheck.go). modal is the backendDOMNodeId of the
// active aria-modal dialog it is confined to (voActiveModal; 0 for none).
func buildVoVbuf(s playwright.CDPSession, set *preset.NVDASettings, contentLang func(url string) string, spell bool, modal int) (*vbuf, error) {
	return buildVbufFor(s, set, false, contentLang, true, spell, modal, nil)
}

// buildVbufFor is buildVbufAt, for VoiceOver when voiceOver is set, confined
// to the active aria-modal dialog with backendDOMNodeId modal (0: none;
// pageDOM.voModal), images (NVDA's alone) applied to the tree first.
func buildVbufFor(s playwright.CDPSession, set *preset.NVDASettings, forceApp bool, contentLang func(url string) string, voiceOver, spell bool, modal int, images func([]cdpAXNode)) (*vbuf, error) {
	var tree struct {
		Nodes []cdpAXNode `json:"nodes"`
	}
	if err := cdpSend(s, "Accessibility.getFullAXTree", map[string]any{}, &tree); err != nil {
		return nil, err
	}
	nodes := tree.Nodes
	// Each iframe's document, as NVDA's Chrome buffer has it: inside the
	// <iframe>'s node, where the frame's own tree (fetched by frame) goes.
	frames, _ := childFrames(s)
	for i, f := range frames {
		var sub struct {
			Nodes []cdpAXNode `json:"nodes"`
		}
		if err := cdpSend(s, "Accessibility.getFullAXTree", map[string]any{"frameId": f.id}, &sub); err != nil || len(sub.Nodes) == 0 {
			continue // out of reach: the frame stays empty
		}
		nodes = graftFrame(nodes, sub.Nodes, f.owner, "f"+strconv.Itoa(i)+":")
	}
	dom, err := pageDOMOf(s, contentLang)
	if err != nil {
		return nil, err
	}
	if spell {
		dom.marks, dom.spellFields = browserSpellMarks(s)
	} else {
		dom.marks = textMarksOf(s)
	}
	if readingFormatOn(set) {
		dom.formats = textFormatsOf(s)
	}
	dom.voModal = modal
	if images != nil && !voiceOver {
		images(nodes) // Chrome's unlabeled images, as NVDA gets them (voimage.go)
	}
	return vbufFromNodesFor(nodes, dom, set, forceApp, voiceOver), nil
}

// pageDOM is what the buffer takes from the page besides its accessibility
// tree, which leaves these out: each element's CSS display, aria-current (as
// Chromium reads it, a custom element's ElementInternals' too, see
// internals.go) and password inputs, by backendDOMNodeId; the
// addresses the tab has been to (for visited links); and the top
// document's address (for same page links).
type pageDOM struct {
	// voModal is the backendDOMNodeId of the active aria-modal dialog
	// VoiceOver is confined to (voActiveModal), 0 for none: VoiceOver's
	// buffer starts there (its root and modal). NVDA's never has one.
	voModal  int
	display  map[int]string
	current  map[int]string
	password map[int]bool
	// inputType is each <input>'s type attribute, lower case, by
	// backendDOMNodeId (preset.AXState's InputType).
	inputType map[int]string
	// selectEl is set for each <select>, by backendDOMNodeId
	// (preset.AXState's SelectElement).
	selectEl map[int]bool
	visited  map[string]bool
	url      string
	// table holds each element's table attributes, by backendDOMNodeId:
	// rowspan / colspan (a <td> or <th>), aria-rowspan / aria-colspan,
	// aria-rowindex / aria-colindex and aria-rowcount / aria-colcount, by
	// lower-case name (see tableAttrs).
	table map[int]map[string]string
	// cellTag is set for a <td> or <th>: its spans are its rowspan and
	// colspan, not its aria-rowspan and aria-colspan.
	cellTag map[int]bool
	// tag is the tag name (lower case) of each element whose tag NVDA
	// searches by: embeddedTags, and fieldset and figure (gecko_ia2's grouping and
	// figure searches; see gesturenav.go); and img, Chromium's IA2 tag
	// attribute that turns math back into a graphic (see imgMath).
	tag map[int]string
	// imgMathML is set for each <img> with MathML as NVDA gets it
	// (ia2Web.Math._get_mathMl, hasMathMLJS): a data-mathml attribute, or
	// exactly one <math> child.
	imgMathML map[int]bool
	// canvasFallback is set for each <canvas> with a DOM child, a white
	// space text node among them: fallback content to Blink
	// (CanvasHasFallbackContent), NVDA's canvas, not a graphic (see
	// preset.AXState's CanvasFallback).
	canvasFallback map[int]bool
	// xmlRoles is each element's role attribute, lower case, by
	// backendDOMNodeId: Chromium's IA2 xml-roles object attribute, which
	// NVDA's buffer searches by word (article, grouping and figure; see
	// gesturenav.go). Chromium gives it only for an explicit role (and
	// landmarks), not a native element's, as an <article>.
	xmlRoles map[int]string
	// gridCell is set for each element whose role attribute, as written
	// (NVDA's check is case-sensitive), has gridcell among its words; hasID
	// for each with an id attribute.
	gridCell map[int]bool
	hasID    map[int]bool
	// clickable is set for each node Blink says responds to mouse clicks
	// (DOMSnapshot's isClickable, WillRespondToMouseClickEvents: a mouse
	// button listener, contenteditable, a link or form control).
	clickable map[int]bool
	// sort is each element's aria-sort as Chromium reads it (ariaSort; its
	// ElementInternals' too, see internals.go).
	sort map[int]string
	// ariaDescription is each element's non-empty aria-description, white
	// space collapsed, by backendDOMNodeId: the tree doesn't say where a
	// description came from (see ariaDescribed).
	ariaDescription map[int]string
	// valueText is each element's non-empty aria-valuetext, by backendDOMNodeId:
	// the tree's value is the number, Chromium's GetValueForControl (what
	// VoiceOver's Find searches) the text for a range (rangeRoles).
	valueText map[int]string
	// brailleRole is each element's non-empty aria-brailleroledescription,
	// as it is, by backendDOMNodeId: Chromium's IA2 attribute
	// brailleroledescription (ax_platform_node_base.cc), which NVDA's buffer
	// keeps as roleTextBraille (gecko_ia2's _normalizeControlField) for its
	// braille display (nvdabraille.go).
	brailleRole map[int]string
	// popover is set for an element with a popover attribute, which Blink
	// gives kIsPopup (Chrome's details-roles "popover"; chromeDetailsRole).
	popover map[int]bool
	// readOnly is what Blink's Restriction reads of each element with a
	// readonly, aria-readonly or contenteditable attribute (readOnlyDOM),
	// by backendDOMNodeId: the tree CDP gives leaves the read-only state
	// out for most roles (a list box, a check box, a search or number
	// field), though Chromium gives NVDA the read-only state (domReadOnly).
	readOnly map[int]readOnlyDOM
	// marks are the text nodes with text markers over them (see
	// textmarks.go), by backendDOMNodeId.
	marks map[int]markedText
	// spellFields are Chrome's spell checker's markers over the value of
	// each <textarea> or <input> it has checked, by its backendDOMNodeId
	// (NVDA's and, with spell, VoiceOver's buffer; see spellcheck.go).
	spellFields map[int]markedText
	// lang is each element's lang attribute (NVDA's language code root:
	// "de"), by backendDOMNodeId.
	lang map[int]string
	// docLang is each document's own language, for text no lang attribute
	// covers (see doclang.go), by the backendDOMNodeId of the document
	// node: the top document's and each iframe's. rootLang is the browser's
	// accept language, for text in none of them.
	docLang  map[int]string
	rootLang string
	// keepSpace is set for each node whose white space is kept (CSS
	// white-space pre, pre-wrap or break-spaces), by backendDOMNodeId.
	keepSpace map[int]bool
	// formats are the text nodes' formatting, by backendDOMNodeId, taken
	// only when a setting reports it while reading (see textformat.go).
	formats map[int]preset.TextFormat
	// sets is what the position NVDA reads is worked out from besides the
	// tree (see orderedset.go).
	sets setDOM
}

// embeddedTags are the tags of embedded objects to NVDA's Chrome buffer
// (quick navigation's O; gecko_ia2's embeddedObject), beside the
// application and dialog roles.
var embeddedTags = map[string]bool{"embed": true, "object": true, "applet": true, "audio": true, "video": true, "figure": true}

// tableAttrs are the attributes pageDOM.table keeps.
var tableAttrs = []string{"rowspan", "colspan", "aria-rowspan", "aria-colspan", "aria-rowindex", "aria-colindex", "aria-rowcount", "aria-colcount",
	"aria-rowindextext", "aria-colindextext", "aria-rowtext", "aria-coltext"}

// graftFrame adds an iframe's accessibility nodes (its document's root
// first) to nodes, under the node of its <iframe> element (backendDOMNodeId
// owner). The frame's node ids are given prefix, as each tree numbers its
// own.
func graftFrame(nodes, frame []cdpAXNode, owner int, prefix string) []cdpAXNode {
	host := slices.IndexFunc(nodes, func(n cdpAXNode) bool { return n.BackendNodeID == owner && !n.Ignored })
	if host < 0 {
		return nodes // its <iframe> isn't in the tree (hidden): neither is its document
	}
	for _, n := range frame {
		n.NodeID = prefix + n.NodeID
		if n.ParentID != "" {
			n.ParentID = prefix + n.ParentID
		}
		ids := make([]string, len(n.ChildIDs))
		for j, c := range n.ChildIDs {
			ids[j] = prefix + c
		}
		n.ChildIDs = ids
		nodes = append(nodes, n)
	}
	root := len(nodes) - len(frame)
	nodes[root].ParentID = nodes[host].NodeID
	nodes[host].ChildIDs = append(slices.Clone(nodes[host].ChildIDs), nodes[root].NodeID)
	return nodes
}

// pageDOMOf reads s's page into a pageDOM: a DOM snapshot of every document
// (the top one and its iframes'; backend ids are unique across a tab's
// frames) and the tab's navigation history. contentLang gives a document's
// Content-Language header by its URL (nil: none known).
func pageDOMOf(s playwright.CDPSession, contentLang func(url string) string) (pageDOM, error) {
	var snap struct {
		Documents []struct {
			DocumentURL int `json:"documentURL"`
			Nodes       struct {
				snapshotNodes
				IsClickable struct {
					Index []int `json:"index"`
				} `json:"isClickable"`
			} `json:"nodes"`
			Layout struct {
				NodeIndex []int   `json:"nodeIndex"`
				Styles    [][]int `json:"styles"`
			} `json:"layout"`
		} `json:"documents"`
		Strings []string `json:"strings"`
	}
	if err := cdpSend(s, "DOMSnapshot.captureSnapshot", map[string]any{"computedStyles": []string{"display", "white-space"}}, &snap); err != nil {
		return pageDOM{}, err
	}
	dom := pageDOM{display: map[int]string{}, current: map[int]string{}, password: map[int]bool{}, inputType: map[int]string{}, selectEl: map[int]bool{},
		table: map[int]map[string]string{}, cellTag: map[int]bool{}, tag: map[int]string{}, xmlRoles: map[int]string{}, gridCell: map[int]bool{}, hasID: map[int]bool{}, clickable: map[int]bool{}, sort: map[int]string{}, readOnly: map[int]readOnlyDOM{}, popover: map[int]bool{}, ariaDescription: map[int]string{}, valueText: map[int]string{}, brailleRole: map[int]string{},
		lang: map[int]string{}, keepSpace: map[int]bool{}, docLang: map[int]string{}, imgMathML: map[int]bool{}, canvasFallback: map[int]bool{}}
	str := func(i int) string {
		if i >= 0 && i < len(snap.Strings) {
			return snap.Strings[i]
		}
		return ""
	}
	var accept struct {
		Result struct {
			Value string `json:"value"`
		} `json:"result"`
	}
	if cdpSend(s, "Runtime.evaluate", map[string]any{"expression": "(navigator.languages && navigator.languages[0]) || ''", "returnByValue": true}, &accept) == nil {
		dom.rootLang = normalizeLang(accept.Result.Value)
	}
	mathKids := map[int]int{} // each <img>'s <math> children, by backendDOMNodeId
	var docIDs []int          // each document's backendDOMNodeId
	for _, doc := range snap.Documents {
		// The document's own language (see doclang.go): its <html>'s lang,
		// its last content-language meta, its header.
		var htmlLang, metaLang string
		for _, i := range doc.Nodes.IsClickable.Index {
			if i >= 0 && i < len(doc.Nodes.BackendNodeID) {
				dom.clickable[doc.Nodes.BackendNodeID[i]] = true
			}
		}
		for i, ni := range doc.Layout.NodeIndex {
			if ni >= len(doc.Nodes.BackendNodeID) || i >= len(doc.Layout.Styles) || len(doc.Layout.Styles[i]) == 0 {
				continue
			}
			if v := str(doc.Layout.Styles[i][0]); v != "" {
				dom.display[doc.Nodes.BackendNodeID[ni]] = v
			}
			// White space kept as it is (pre, pre-wrap, break-spaces; not
			// pre-line, which collapses spaces): a line's indentation is text.
			if len(doc.Layout.Styles[i]) > 1 {
				switch str(doc.Layout.Styles[i][1]) {
				case "pre", "pre-wrap", "break-spaces":
					dom.keepSpace[doc.Nodes.BackendNodeID[ni]] = true
				}
			}
		}
		for _, p := range doc.Nodes.ParentIndex {
			if p >= 0 && p < len(doc.Nodes.BackendNodeID) && p < len(doc.Nodes.NodeName) && strings.EqualFold(str(doc.Nodes.NodeName[p]), "canvas") {
				dom.canvasFallback[doc.Nodes.BackendNodeID[p]] = true
			}
		}
		for i, attrs := range doc.Nodes.Attributes {
			if i >= len(doc.Nodes.BackendNodeID) {
				break
			}
			id := doc.Nodes.BackendNodeID[i]
			tag := ""
			if i < len(doc.Nodes.NodeName) {
				tag = strings.ToLower(str(doc.Nodes.NodeName[i]))
			}
			input := tag == "input"
			if tag == "select" {
				dom.selectEl[id] = true
			}
			if tag == "td" || tag == "th" {
				dom.cellTag[id] = true
			}
			if embeddedTags[tag] || tag == "fieldset" || tag == "img" {
				dom.tag[id] = tag
			}
			// An <img>'s single <math> child is MathML of its own.
			if tag == "math" && i < len(doc.Nodes.ParentIndex) {
				if p := doc.Nodes.ParentIndex[i]; p >= 0 && p < len(doc.Nodes.BackendNodeID) && p < len(doc.Nodes.NodeName) && strings.EqualFold(str(doc.Nodes.NodeName[p]), "img") {
					mathKids[doc.Nodes.BackendNodeID[p]]++
				}
			}
			var httpEquiv, content string
			for j := 0; j+1 < len(attrs); j += 2 {
				name, value := strings.ToLower(str(attrs[j])), str(attrs[j+1])
				switch {
				case tag == "meta" && name == "http-equiv":
					httpEquiv = value
				case tag == "meta" && name == "content":
					content = value
				case name == "lang" && tag == "html" && value != "":
					htmlLang = value
					dom.lang[id] = normalizeLang(value)
				case slices.Contains(tableAttrs, name):
					if dom.table[id] == nil {
						dom.table[id] = map[string]string{}
					}
					dom.table[id][name] = value
				case name == "aria-current":
					if c := ariaCurrent(value); c != "" {
						dom.current[id] = c
					}
				case (name == "lang" || name == "xml:lang") && strings.TrimSpace(value) != "":
					// An empty one is none: the language is inherited.
					dom.lang[id] = normalizeLang(value) // compared by root or dialect, see langKey
				case name == "id" && value != "":
					dom.hasID[id] = true
				case name == "role":
					if slices.Contains(strings.Fields(value), "gridcell") {
						dom.gridCell[id] = true
					}
					if r := strings.ToLower(strings.TrimSpace(value)); r != "" {
						dom.xmlRoles[id] = r
					}
				case name == "data-mathml" && tag == "img" && value != "":
					dom.imgMathML[id] = true
				case name == "aria-description":
					if d := strings.Join(strings.Fields(value), " "); d != "" {
						dom.ariaDescription[id] = d
					}
				case name == "aria-valuetext":
					if t := strings.Join(strings.Fields(value), " "); t != "" {
						dom.valueText[id] = t
					}
				case name == "aria-brailleroledescription" && value != "":
					dom.brailleRole[id] = value
				case name == "popover":
					dom.popover[id] = true
				case name == "readonly" || name == "aria-readonly" || name == "contenteditable":
					r := dom.readOnly[id]
					r.Tag = tag
					switch name {
					case "readonly":
						r.ReadOnlyAttr = true
					case "aria-readonly":
						r.AriaReadOnly = &value
					default:
						r.ContentEditable = &value
					}
					dom.readOnly[id] = r
				case name == "aria-sort":
					if s := ariaSort(value); s != nil {
						dom.sort[id] = *s
					}
				case name == "type" && input:
					t := strings.ToLower(strings.TrimSpace(value))
					if t != "" {
						dom.inputType[id] = t
					}
					if t == "password" {
						dom.password[id] = true
					}
				}
			}
			if strings.EqualFold(strings.TrimSpace(httpEquiv), "content-language") {
				if v := firstLanguage(content); v != "" {
					metaLang = v // the last one wins (HttpEquiv::Process)
				}
			}
		}
		if len(doc.Nodes.BackendNodeID) > 0 {
			header := ""
			if contentLang != nil {
				header = contentLang(str(doc.DocumentURL))
			}
			lang := docLanguage(metaLang, header, dom.rootLang)
			if htmlLang != "" {
				lang = normalizeLang(htmlLang)
			}
			dom.docLang[doc.Nodes.BackendNodeID[0]] = lang
			docIDs = append(docIDs, doc.Nodes.BackendNodeID[0])
		}
	}
	// A custom element's aria-current and aria-sort set through its
	// ElementInternals, which no snapshot sees (internals.go).
	for id, in := range internalsAttrsIn(s, docIDs) {
		if in.current != nil {
			if c := ariaCurrent(*in.current); c != "" {
				dom.current[id] = c
			}
		}
		if in.sort != nil {
			if v := ariaSort(*in.sort); v != nil {
				dom.sort[id] = *v
			}
		}
	}
	for id, n := range mathKids {
		if n == 1 {
			dom.imgMathML[id] = true
		}
	}
	var h struct {
		CurrentIndex int `json:"currentIndex"`
		Entries      []struct {
			URL string `json:"url"`
		} `json:"entries"`
	}
	docs := make([]snapshotNodes, len(snap.Documents))
	for i, doc := range snap.Documents {
		docs[i] = doc.Nodes.snapshotNodes
	}
	dom.sets = setDOMFrom(docs, snap.Strings)
	dom.visited = map[string]bool{}
	if cdpSend(s, "Page.getNavigationHistory", map[string]any{}, &h) == nil {
		for i, e := range h.Entries {
			dom.visited[e.URL] = true
			if i == h.CurrentIndex {
				dom.url = e.URL
			}
		}
	}
	return dom, nil
}

// docLangJS is the language of the document the script runs in, as far as
// the page can tell it (see doclang.go): its <html>'s lang, else its last
// content-language meta's first language; "" for neither (its
// Content-Language header, then the browser's, are looked up after).
const docLangJS = `(() => {
  const html = document.documentElement && document.documentElement.getAttribute('lang');
  if (html) return html;
  const metas = [...document.querySelectorAll('meta[http-equiv]')].filter(m => m.httpEquiv.toLowerCase() === 'content-language');
  for (let i = metas.length - 1; i >= 0; i--) {
    const first = metas[i].content.split(',')[0].trim();
    if (first) return first;
  }
  return '';
})()`

// ariaCurrent is an aria-current value as Chromium reads it: one of its
// tokens, "true" for any other value but "false", and "" for none.
func ariaCurrent(v string) string {
	switch v = strings.ToLower(strings.TrimSpace(v)); v {
	case "", "false":
		return ""
	case "page", "step", "location", "date", "time":
		return v
	}
	return "true"
}

// isSamePage reports whether link goes to the page at page: the same address
// but for the scheme and the fragment, both http(s) or file, and a fragment
// with no "/" (NVDA's urlUtils.isSamePageURL).
func isSamePage(link, page string) bool {
	l, err1 := url.Parse(link)
	p, err2 := url.Parse(page)
	if err1 != nil || err2 != nil || link == "" || page == "" {
		return false
	}
	web := func(u *url.URL) bool { return u.Scheme == "http" || u.Scheme == "https" || u.Scheme == "file" }
	if !web(l) || !web(p) || strings.Contains(l.Fragment, "/") {
		return false
	}
	strip := func(u *url.URL) string {
		c := *u
		c.Scheme, c.Fragment, c.RawFragment = "", "", ""
		return c.String()
	}
	return strip(l) == strip(p)
}

// layoutTableRoles are the roles Chromium gives a table it guesses is for
// layout (Blink's IsDataTable; NVDA's layout-guess) and its rows and cells,
// with the data table roles they would otherwise have.
var layoutTableRoles = map[string]string{"LayoutTable": "table", "LayoutTableRow": "row", "LayoutTableCell": "cell"}

// asDataTable is n with a layout table's role made a data table's, as NVDA
// reads layout tables with includeLayoutTables on.
func asDataTable(n cdpAXNode) cdpAXNode {
	if n.Role == nil || n.Role.Type != "internalRole" {
		return n
	}
	if role, ok := layoutTableRoles[n.Role.Value]; ok {
		r := *n.Role
		r.Type, r.Value = "role", role
		n.Role = &r
	}
	return n
}

// embeddedApp reports whether node i is outside the browse mode document
// it is in, as NVDA's Chrome buffer has it (gecko_ia2's isEmbeddedApp,
// browseMode's APPLICATION_ROLES): an application, a dialog or an alert
// dialog, or an embedded object (<embed>, <object>). The buffer shows it as
// a marker, without its contents.
func embeddedApp(b *vbuf, i int) bool {
	n := b.nodes[i].ax
	if n.Ignored || n.Role == nil {
		return false
	}
	if n.Role.Type == "internalRole" {
		return n.Role.Value == "EmbeddedObject" || n.Role.Value == "PluginObject"
	}
	return slices.Contains(embeddedAppRoles, n.Role.Value)
}

// docRoot is the root of the browse mode document focus is in, as NVDA's
// tree interceptors have it (docOf): a dialog around the focused node in
// a document (the innermost; NVDA gives a web dialog a buffer of its own),
// a role="document" in an application, an application (or a dialog in
// one) when NVDA+Space made one for it (forceApp), else the page's root.
// An application gives no document of its own otherwise (see appFocus).
// VoiceOver's buffer (voiceOver) keeps its own rule: the innermost dialog
// around the focused node, else the page's root (voDocRoot).
func docRoot(b *vbuf, forceApp bool) int {
	page := -1
	for i := range b.nodes {
		if b.nodes[i].parent == -1 {
			page = i
			break
		}
	}
	focused := -1
	for i, n := range b.nodes {
		for _, p := range n.ax.Properties {
			if p.Name == "focused" && p.Value.Value == true {
				focused = i
			}
		}
	}
	if b.voiceOver {
		return voDocRoot(b, page, focused, forceApp)
	}
	var path []int // the focused node's ancestors below the page's root and it, innermost first
	for p := focused; p >= 0 && p != page; p = b.nodes[p].parent {
		path = append(path, p)
	}
	slices.Reverse(path)
	chain := make([]docLevel, len(path))
	for i, p := range path {
		n := b.nodes[p].ax
		switch {
		case n.Ignored || n.Role == nil:
		case embeddedApp(b, p) && n.Role.Type == "internalRole":
			chain[i].role = "embeddedObject"
		case n.Role.Type == "role":
			chain[i].role = n.Role.Value
			chain[i].editable = axEditable(n)
			chain[i].disabled = axDisabled(n)
		}
	}
	innerDocs := b.settings == nil || b.settings.EnableOnPageLoad
	if root, in := docOf(chain, forceApp, innerDocs); in && root >= 0 {
		return path[root]
	}
	return page
}

// voDocRoot is docRoot for VoiceOver's buffer: the innermost dialog around
// focused (a dialog or alert dialog, even in an application), the
// application around it with forceApp, else the page's root.
func voDocRoot(b *vbuf, page, focused int, forceApp bool) int {
	for p := focused; p >= 0 && p != page; p = b.nodes[p].parent {
		if !embeddedApp(b, p) {
			continue
		}
		switch b.nodes[p].ax.Role.Value {
		case "dialog", "alertdialog":
			return p
		case "application":
			if forceApp {
				return p
			}
		}
		return page
	}
	return page
}

// vbufFromNodes builds the buffer from accessibility nodes (the root first,
// as Chromium sends them) and what it takes from the page's DOM, under
// NVDA's settings set (nil: its defaults), for the page's document.
func vbufFromNodes(nodes []cdpAXNode, dom pageDOM, set *preset.NVDASettings) *vbuf {
	return vbufFromNodesAt(nodes, dom, set, false)
}

// vbufFromNodesAt is vbufFromNodes for the browse mode document focus is
// in (docRoot; forceApp: an application NVDA+Space made one for).
func vbufFromNodesAt(nodes []cdpAXNode, dom pageDOM, set *preset.NVDASettings, forceApp bool) *vbuf {
	return vbufFromNodesFor(nodes, dom, set, forceApp, false)
}

// vbufFromNodesFor is vbufFromNodesAt, for VoiceOver when voiceOver is set
// (buildVoVbuf).
func vbufFromNodesFor(nodes []cdpAXNode, dom pageDOM, set *preset.NVDASettings, forceApp, voiceOver bool) *vbuf {
	b := &vbuf{byBackend: map[int]int{}, lineOf: map[int]int{}, orderOf: map[int]int{}, dom: dom, settings: set, voiceOver: voiceOver}
	index := make(map[string]int, len(nodes))
	includeLayout := set != nil && set.IncludeLayoutTables
	for i, n := range nodes {
		index[n.NodeID] = i
		if includeLayout {
			n = asDataTable(n)
		}
		vn := vbufNode{ax: n, parent: -1, display: dom.display[n.BackendNodeID]}
		if n.Role != nil && n.Role.Type == "internalRole" {
			vn.internal = n.Role.Value
		}
		if mt, ok := dom.marks[n.BackendNodeID]; ok && vn.internal == "StaticText" && n.Name != nil {
			vn.marks = alignMarks(mt, strings.TrimSpace(n.Name.Value))
		}
		if f, ok := dom.formats[n.BackendNodeID]; ok && vn.internal == "StaticText" {
			vn.format = &f
		}
		b.nodes = append(b.nodes, vn)
		if n.BackendNodeID != 0 {
			if _, dup := b.byBackend[n.BackendNodeID]; !dup {
				b.byBackend[n.BackendNodeID] = i
			}
		}
	}
	for i, n := range nodes {
		for _, c := range n.ChildIDs {
			if ci, ok := index[c]; ok && b.nodes[ci].parent == -1 && ci != i {
				b.nodes[ci].parent = i
				b.nodes[i].children = append(b.nodes[i].children, ci)
			}
		}
	}
	fieldSpelling(b, dom.spellFields)
	for i := range b.nodes {
		b.nodes[i].field = browseField(b, i)
		b.nodes[i].lang = nodeLang(b, i)
	}
	assignTableCells(b)
	root := docRoot(b, forceApp)
	if n, ok := b.byBackend[dom.voModal]; ok && voiceOver && dom.voModal != 0 {
		// Only the active aria-modal dialog, as Chromium on macOS gives
		// VoiceOver (livemodal.go), focus on it or on an element around
		// it (the body, once focus is lost) included.
		root, b.modal = n, n+1
	}
	b.root = root
	// A dialog or application inside the document (or inside another
	// field) is a marker; categories are worked out once fields know
	// whether they are nested.
	for i := range b.nodes {
		b.nodes[i].field.Nested = b.hasFieldAncestor(i) || (i != root && embeddedApp(b, i))
		if voiceOver {
			b.nodes[i].cat = preset.VoiceOverBufferCategory(set, b.nodes[i].field)
		} else {
			b.nodes[i].cat = preset.NVDABrowseCategory(set, b.nodes[i].field)
			if b.nodes[i].cat == preset.BrowseSingleLine {
				graphicContent(b, i)
			}
		}
		if voiceOver && (voDateField(b.nodes[i].field) || b.nodes[i].field.Role == "treegrid") {
			b.nodes[i].cat = preset.BrowseSingleLine // a treegrid: one item, its selected item, to VoiceOver
		}
		// A <math> is NVDA's math marker (MathMLMath, ROLE_SYSTEM_EQUATION);
		// to VoiceOver it is one item, read as "math" and its expression in
		// words, its content (vomath.go): the Item Chooser's "math x squared".
		if voiceOver && b.nodes[i].field.ChromeRole == voMathRole {
			b.nodes[i].cat = preset.BrowseSingleLine
			b.nodes[i].field.Content = voMathExpr(vbufMath{b}, i)
		}
		// A named <canvas> is an image to VoiceOver (TetraLogical: "image"
		// with an aria-label; preset's voHeardWords), one item: the Item
		// Chooser's and the Images rotor's "Chart image". One without a name
		// has its fallback content read in its place, as before; so has one
		// with fallback content (Chromium's group, not an image).
		if voiceOver && b.nodes[i].field.ChromeRole == "Canvas" && b.nodes[i].field.Name != "" && len(b.nodes[i].children) == 0 {
			b.nodes[i].cat = preset.BrowseSingleLine
		}
	}
	// A graphics-document or graphics-object (Chromium's AXGroup with
	// "graphics document" or "graphics object" as its role description) with
	// no text or item in it is one item to VoiceOver, as the cursor reads it
	// (voTreeKindOf): the Item Chooser's "Sales chart graphics document". One
	// with text or items in it stays layout, they its items.
	// Children are settled before their parent, so a document holding
	// graphics-objects keeps them as items and is layout itself.
	if voiceOver {
		done := make([]bool, len(b.nodes))
		var settle func(i int)
		settle = func(i int) {
			if done[i] {
				return
			}
			done[i] = true
			for _, c := range b.nodes[i].children {
				settle(c)
			}
			if r := b.nodes[i].field.Role; (r == "graphics-document" || r == "graphics-object") && !b.nodes[i].ax.Ignored && b.nodes[i].field.Content == "" && !voBufHasItem(b, i) {
				b.nodes[i].cat = preset.BrowseSingleLine
			}
		}
		for i := range b.nodes {
			settle(i)
		}
	}
	// A single-line field with a focusable element inside it has its
	// children laid out, once every category is known.
	if !voiceOver {
		for i := range b.nodes {
			if b.nodes[i].cat == preset.BrowseSingleLine && i != root && enclosesFocusable(b, i) {
				b.nodes[i].encloses = true
			}
		}
	}
	// A <dl>'s items, counted by what its children render, so by category.
	for i := range b.nodes {
		if f := &b.nodes[i].field; f.Role == "" && f.ChromeRole == "DescriptionList" {
			f.Items = childControlCount(b, i)
		}
	}
	if root >= 0 {
		w := &vbufWalker{b: b, maxLen: vbufMaxLineLength(set)}
		w.visit(root)
		w.flush()
	}
	for li, l := range b.lines {
		for _, s := range l.segs {
			for n := s.node; n >= 0; n = b.nodes[n].parent {
				if _, ok := b.lineOf[n]; !ok {
					b.lineOf[n] = li
				}
			}
		}
	}
	return b
}

func (b *vbuf) hasFieldAncestor(i int) bool {
	for p := b.nodes[i].parent; p >= 0; p = b.nodes[p].parent {
		n := b.nodes[p]
		if n.ax.Ignored || n.ax.Role == nil || n.ax.Role.Type != "role" {
			continue
		}
		switch n.ax.Role.Value {
		case "generic", "none", "paragraph":
			continue
		}
		return true
	}
	return false
}

// browseField is node i as a browse field.
// nodeLang is node i's language: the lang attribute on it or the nearest
// node around it that has one, else that of the document it is in (an
// iframe's own, see pageDOM.docLang), else the browser's; "" for none.
func nodeLang(b *vbuf, i int) string {
	for p := i; p >= 0; p = b.nodes[p].parent {
		id := b.nodes[p].ax.BackendNodeID
		if id == 0 {
			continue
		}
		if l, ok := b.dom.lang[id]; ok {
			return l
		}
		if l, ok := b.dom.docLang[id]; ok {
			return l
		}
	}
	return b.dom.rootLang
}

// axEditable reports whether Chromium marks n editable (its "editable"
// property: plaintext or richtext).
func axEditable(n cdpAXNode) bool {
	for _, p := range n.Properties {
		if p.Name == "editable" {
			s, _ := p.Value.Value.(string)
			return s != "" && s != "false"
		}
	}
	return false
}

// hasPlatformChild reports whether node i has a child on Windows: a node
// that isn't ignored among its children, or among an ignored child's
// (Chromium's GetChildCount, which IsImageWithMap reads).
func hasPlatformChild(b *vbuf, i int) bool {
	for _, c := range b.nodes[i].children {
		if !b.nodes[c].ax.Ignored || hasPlatformChild(b, c) {
			return true
		}
	}
	return false
}

// inMenu reports whether node i's nearest ancestor that the tree names (not
// ignored, not a plain generic wrapper) has role "menu".
func inMenu(b *vbuf, i int) bool {
	_, r := namedAncestor(b, b.nodes[i].parent)
	return r == "menu"
}

// inMenuGroup reports whether node i's nearest named ancestor is a group
// whose nearest named ancestor is a menu.
func inMenuGroup(b *vbuf, i int) bool {
	p, r := namedAncestor(b, b.nodes[i].parent)
	if r != "group" {
		return false
	}
	_, r = namedAncestor(b, b.nodes[p].parent)
	return r == "menu"
}

// namedAncestor is the nearest ancestor from p up that the tree names (not
// ignored, not a plain generic wrapper) and its role; -1 and "" for none.
func namedAncestor(b *vbuf, p int) (int, string) {
	for ; p >= 0; p = b.nodes[p].parent {
		n := b.nodes[p].ax
		if n.Ignored {
			continue
		}
		r := axFromNode(n).Role
		if r == nil || *r == "generic" || *r == "none" || *r == "" {
			continue
		}
		return p, *r
	}
	return -1, ""
}

func browseField(b *vbuf, i int) preset.BrowseField {
	n := b.nodes[i].ax
	if n.Ignored {
		return preset.BrowseField{}
	}
	ax := axFromNode(n)
	f := preset.BrowseField{AXState: ax.State, InMenu: inMenu(b, i), InMenuGroup: inMenuGroup(b, i)}
	// Chrome's image annotation, which NVDA's buffer has from its nodes
	// (nvdaAnnotateNodes: its name and role description are in them already);
	// VoiceOver's is given it afterwards (voAnnotateBuf).
	f.VoiceOverImageAnnotation = n.image
	// An internal role for which noBrowseRole holds (the "generic"
	// fallback: a <dl>, a <legend>, a <ruby>, …; and <math>) keeps no role
	// in the buffers, as before: NVDA's and VoiceOver's wording there (and
	// in object navigation, objectElement) is modelled on that.
	if ax.Role != nil && !noBrowseRole(n) {
		f.Role = *ax.Role
	}
	// Math on an <img> is a graphic in NVDA's buffer (gecko_ia2 forces
	// ROLE_SYSTEM_EQUATION back to ROLE_SYSTEM_GRAPHIC for the tag img,
	// #16007), so that all its graphic rules apply, MathML or not.
	if imgMath(b, i) {
		f.Role, f.MathGraphic = "image", true
	}
	if b.nodes[i].internal == "Iframe" {
		f.Role = "iframe" // NVDA's frame (an internal frame), a container
	}
	// An <img> with a <map> in NVDA's buffer: Chromium's IA2_ROLE_IMAGE_MAP,
	// which is the buffer's IAccessible::role (gecko_ia2.cpp), not
	// ROLE_SYSTEM_GRAPHIC, so neither a graphic nor its name is rendered:
	// layout around its area links, which G skips. VoiceOver's buffer keeps
	// it an image.
	if !b.voiceOver && !f.MathGraphic && (f.Role == "image" || f.Role == "img") && tagOf(b, i) == "img" && !ariaImg(b, i) && hasPlatformChild(b, i) {
		f.ImageMap = true
	}
	if ax.Name != nil {
		f.Name = strings.TrimSpace(*ax.Name)
	}
	var label int
	f.NameExplicit, f.LabelVisible, label = nameFrom(b, n)
	// Labelled by its own content (gecko_ia2.cpp's labelledByContent): an
	// explicit name whose first labelled-by target is inside the node.
	f.LabelledByContent = f.NameExplicit && label >= 0 && label != i && isDescendant(b, label, i)
	// Blink's snapshot says everything editable responds to clicks;
	// Chromium's click action is only the contenteditable element's.
	f.Clickable = b.dom.clickable[n.BackendNodeID] && clickAction(f, b.nodes[i].internal) && !axEditable(n)
	if ax.Value != nil {
		f.Value = *ax.Value
	}
	if t, ok := b.dom.valueText[n.BackendNodeID]; ok && b.voiceOver && f.ValueText == nil && (rangeRoles[f.Role] || f.Role == "separator" && isFocusable(b, i)) {
		f.ValueText = &t
	}
	if ax.Description != nil {
		f.Description = *ax.Description
		f.DescriptionFromAria = ariaDescribed(b.dom, n.BackendNodeID, f.Description)
	}
	// Editable: the field that takes the typing. Chromium marks everything
	// inside a contenteditable editable too, but that's the editor's
	// content, read as any (paragraphs, links, lists), not fields of their
	// own.
	f.Editable = axEditable(n)
	for p := b.nodes[i].parent; f.Editable && p >= 0; p = b.nodes[p].parent {
		if axEditable(b.nodes[p].ax) {
			f.Editable = false
		}
	}
	// What the tree leaves out (see pageDOM), and its relations' targets.
	if c, ok := b.dom.current[n.BackendNodeID]; ok {
		f.Current = &c
	}
	if s, ok := b.dom.sort[n.BackendNodeID]; ok {
		f.Sort = headerSort(&f.Role, &s)
	}
	if d, ok := b.dom.readOnly[n.BackendNodeID]; ok {
		f.ReadOnly = f.ReadOnly || domReadOnly(ax.Role, ax.ChromeRole, f.Disabled, b.dom.inputType[n.BackendNodeID], d)
	}
	f.Protected = b.dom.password[n.BackendNodeID]
	if !b.voiceOver {
		// NVDA's buffer's roleTextBraille; VoiceOver reads its braille
		// attributes from the DOM itself (vobraille.go).
		f.BrailleRoleDescription = b.dom.brailleRole[n.BackendNodeID]
	}

	// What VoiceOver's role word takes besides the role (preset's roleWord).
	f.ChromeRole = ax.ChromeRole
	f.CanvasFallback = f.ChromeRole == "Canvas" && b.dom.canvasFallback[n.BackendNodeID]
	f.InputType = b.dom.inputType[n.BackendNodeID]
	f.DetailsElement = b.dom.sets.details[n.BackendNodeID]
	f.SelectElement = b.dom.selectEl[n.BackendNodeID]
	f.HasURL = ax.URL != ""
	if ax.URL != "" {
		f.Visited = b.dom.visited[ax.URL]
		f.SamePage = isSamePage(ax.URL, b.dom.url)
	}
	f.Details = chromeDetails(b, ax.DetailsIDs)
	f.BufferDetails = bufferDetails(b, i, ax.DetailsIDs)
	if f.Invalid != nil && len(ax.ErrorIDs) > 0 {
		if t, ok := b.byBackend[ax.ErrorIDs[0]]; ok {
			if msg := strings.Join(strings.Fields(b.textOf(t)), " "); msg != "" {
				f.ErrorMessage = &msg
			}
		}
	}
	switch f.Role {
	case "list":
		f.Items = b.countDescendants(i, "listitem", "list")
	case "listbox": // a read-only one is a list container to NVDA, its options its items
		f.Items = b.countDescendants(i, "option", "listbox")
	}
	// A table's rows and columns, and its cells' places, are worked out for
	// the whole table (assignTableCells).
	// NVDA's buffer has Chrome's hypertext (nvdaTextOf); VoiceOver's keeps
	// textOf, a space between pieces, as does an editable field, whose
	// white space is its text's own and isn't collapsed.
	if b.voiceOver || f.Editable {
		f.Content = strings.TrimSpace(b.textOf(i))
	} else {
		f.Content = nvdaTextOf(b, i)
	}
	if slices.Contains(embeddedAppRoles, f.Role) {
		f.Content = f.Name // an embedded app's contents aren't its text; its name is (see embeddedApp)
	}
	// An interactive list box and a tree show only their selected item
	// (gecko_ia2's renderSelectedItemOnly, getSelectedItem). A treegrid is
	// a table to NVDA's buffer (gecko_ia2 makes it ROLE_SYSTEM_TABLE before
	// that rule), its rows tree view items; VoiceOver's buffer keeps it as
	// it was, one item showing its selected item.
	if (f.Role == "listbox" && !f.ReadOnly) || f.Role == "tree" || (f.Role == "treegrid" && b.voiceOver) {
		f.Content = selectedItemText(b, i)
	}
	// A field whose name is its content in NVDA's buffer (a link, button,
	// heading, tab…), named explicitly (aria-label, aria-labelledby), shows
	// that name in place of its children (gecko_ia2's renderChildren is
	// false for nameIsContent && nameIsExplicit): its line, say all, quick
	// navigation and the elements list read the label, not its text.
	if !b.voiceOver && f.NameExplicit && f.Name != "" && !f.Editable && preset.NVDANameIsContent(f) {
		f.Content = f.Name
	}
	if !b.voiceOver && f.Role == "row" {
		f.InTreeGrid = rowInTreeGrid(b, i)
	}
	// A link with no name and no text, and an unlabelled graphic NVDA
	// counts as interactive (in a link, or focusable), are named from a
	// URL (gecko_ia2's getNameForURL): the link's, else the graphic's src.
	// Only when Chrome gives no name: an eligible image (and a link holding
	// one) has Chrome's prompt as its name (nvdaAnnotateNodes), a silently
	// eligible one none.
	// VoiceOver's buffer names an unnamed image by Chromium's own rule
	// instead, in every image (a silently eligible one included), its URL
	// tail (voImageURLName: "/team-photo.jpg"), which its rotor, Item
	// Chooser, find commands and Quick Nav read; NVDA's never takes it.
	switch {
	case (f.Role == "link" || !b.voiceOver && preset.NVDABrowseRole(f) == "LINK") && f.Name == "" && !preset.NVDAUsefulContent(f.Content):
		f.Content = nameForURL(ax.URL)
	case b.voiceOver && voIsImage(f.Role) && f.Name == "" && f.Content == "":
		f.Content = voImageURLName(voNode{role: f.Role, url: ax.URL, children: b.nodes[i].children})
	case !b.voiceOver && (f.Role == "image" || f.Role == "img" || preset.NVDABrowseRole(f) == "GRAPHIC") && f.Name == "" && f.Content == "":
		if l := linkAncestor(b, i); l >= 0 {
			f.Content = nameForURL(axFromNode(b.nodes[l].ax).URL)
		} else if isFocusable(b, i) {
			f.Content = nameForURL(ax.URL)
		}
	}
	// A field whose name is its content (a link, a button, a heading) has
	// no name in NVDA's buffer, only its text (gecko_ia2 adds the name
	// attribute only when !nameIsContent). A name Blink computed from that
	// content differs from the buffer's text in its spaces alone (it puts
	// one between pieces not in one inline flow, Chrome's hypertext
	// doesn't: "Edit Revenue", "EditRevenue"): the text is the name, so it
	// isn't said twice.
	if !b.voiceOver && !f.NameExplicit && f.Name != f.Content && sameButSpaces(f.Name, f.Content) && preset.NVDANameIsContent(f) {
		f.Name = f.Content
	}
	return f
}

// voBufHasItem reports whether a node under i, not ignored, is anything but
// layout in VoiceOver's buffer (an image, a link, a group).
func voBufHasItem(b *vbuf, i int) bool {
	for _, c := range b.nodes[i].children {
		if !b.nodes[c].ax.Ignored && b.nodes[c].cat != preset.BrowseLayout || voBufHasItem(b, c) {
			return true
		}
	}
	return false
}

// sameButSpaces reports whether a and b are the same text but for their
// white space.
func sameButSpaces(a, b string) bool {
	return strings.Join(strings.Fields(a), "") == strings.Join(strings.Fields(b), "")
}

// rowInTreeGrid reports whether row i is a row of a treegrid: its nearest
// unignored ancestor, or that row group's, is the treegrid (Chromium's
// IsInTreeGrid, ROLE_SYSTEM_OUTLINEITEM: a tree view item to NVDA). Any
// other row stays a table row.
func rowInTreeGrid(b *vbuf, i int) bool {
	up := func(n int) int {
		p := b.nodes[n].parent
		for p >= 0 && b.nodes[p].ax.Ignored {
			p = b.nodes[p].parent
		}
		return p
	}
	p := up(i)
	if p >= 0 && roleOfNode(b, p) == "rowgroup" {
		p = up(p)
	}
	return p >= 0 && roleOfNode(b, p) == "treegrid"
}

// selectedItemText is the text of the item NVDA's buffer renders for list
// box or tree i (getSelectedItem): its first selected item (an option, tree
// item or row with the selected state, in document order), else its first
// child. Its text is NVDA's (nvdaTextOf), VoiceOver's textOf.
func selectedItemText(b *vbuf, i int) string {
	itemText := func(n int) string {
		t := ""
		if b.voiceOver {
			t = strings.Join(strings.Fields(b.textOf(n)), " ")
		} else {
			t = nvdaTextOf(b, n)
		}
		if t != "" {
			return t
		}
		if name := b.nodes[n].ax.Name; name != nil {
			return strings.TrimSpace(name.Value)
		}
		return ""
	}
	var find func(n int) int
	find = func(n int) int {
		for _, c := range b.nodes[n].children {
			if sel := axFromNode(b.nodes[c].ax).State.Selected; sel != nil && *sel && !b.nodes[c].ax.Ignored {
				return c
			}
			if f := find(c); f >= 0 {
				return f
			}
		}
		return -1
	}
	if s := find(i); s >= 0 {
		return itemText(s)
	}
	// The first child IAccessible2 has: ignored nodes (a <select>'s
	// wrapper) are looked through.
	var first func(n int) int
	first = func(n int) int {
		for _, c := range b.nodes[n].children {
			if !b.nodes[c].ax.Ignored {
				return c
			}
			if f := first(c); f >= 0 {
				return f
			}
		}
		return -1
	}
	if c := first(i); c >= 0 {
		return itemText(c)
	}
	return ""
}

// linkAncestor is node i's nearest link ancestor, -1 for none.
func linkAncestor(b *vbuf, i int) int {
	for p := b.nodes[i].parent; p >= 0; p = b.nodes[p].parent {
		if n := b.nodes[p].ax; !n.Ignored && n.Role != nil && n.Role.Value == "link" {
			return p
		}
	}
	return -1
}

// clickAction reports whether Chromium's default action for a field f
// that responds to mouse clicks (internal its internal role) is "click"
// (Blink's AXObject::Action): not for the document, a disabled or editable
// field, nor for a role with an action of its own (a text field activates,
// a check box or radio button checks, a button or disclosure triangle
// presses, an option or menu item selects, a link jumps, a select opens).
// Its descendants get "click-ancestor", which NVDA doesn't count. A
// <label> responds to clicks (DOMSnapshot's isClickable) but isn't
// clickable to Blink's accessibility (AXNodeObject::IsClickable looks for
// listeners, not WillRespondToMouseClickEvents), so it has no action.
func clickAction(f preset.BrowseField, internal string) bool {
	if f.Disabled || f.Editable || internal == "RootWebArea" || internal == "DisclosureTriangle" || internal == "LabelText" {
		return false
	}
	switch f.Role {
	case "textbox", "searchbox", "combobox", "checkbox", "radio", "switch", "menuitemcheckbox", "menuitemradio",
		"button", "option", "menuitem", "link":
		return false
	}
	return true
}

// nameFrom is where n's name came from, as NVDA's buffer sees it: whether
// it is explicit (Chromium's explicit-name: from any source but the
// content), and whether the element it came from (the first related node of
// the source used, Chromium's labelled-by relation: a <label>, <legend>,
// aria-labelledby target) is visible, that is in the tree, not ignored,
// with text (the backend's getLabelInfo). label is that element's node, -1 for
// none.
func nameFrom(b *vbuf, n cdpAXNode) (explicit, labelVisible bool, label int) {
	label = -1
	if n.Name == nil || n.Name.Value == "" {
		return false, false, label
	}
	for _, src := range n.Name.Sources {
		if src.Superseded || src.Value == nil || src.Value.Value == "" {
			continue
		}
		explicit = src.Type != "contents"
		for _, rel := range []*cdpRelatedNodes{src.AttributeValue, src.NativeSourceValue} {
			if rel == nil || len(rel.RelatedNodes) == 0 {
				continue
			}
			t, ok := b.byBackend[rel.RelatedNodes[0].BackendDOMNodeID]
			labelVisible = ok && !b.nodes[t].ax.Ignored && strings.TrimSpace(b.textOf(t)) != ""
			if ok {
				label = t
			}
			break
		}
		return explicit, labelVisible, label
	}
	return false, false, label
}

// chromeDetails is Chrome's details-roles for the aria-details targets
// with backendDOMNodeIds ids, as the session's focus speech has them
// (detailsKinds), read from the buffer's tree: AXState.Details.
func chromeDetails(b *vbuf, ids []int) []string {
	var out []string
	for _, id := range ids {
		t, ok := b.byBackend[id]
		if !ok {
			continue
		}
		out = append(out, chromeDetailsRole(b.nodes[t].ax,
			func() bool { return descendantHasComment(b, t) },
			func() bool { return b.dom.popover[id] }))
	}
	return chromeDetailsRoles(out)
}

// bufferDetails are the kinds NVDA's page buffer records for node i's
// aria-details targets (backendDOMNodeIds ids), BrowseField.BufferDetails:
// gecko_ia2's fillVBufAriaDetails, run once a node's children are filled
// (post), looks each relation up from both ends, the other end found only
// once the buffer has added it (pre).
//   - Filling i, the origin (IA2_RELATION_DETAILS), a target already added
//     (before i in the page, or around or inside it) adds the buffer's
//     "role" attribute of it, which the backend never sets (it sets
//     IAccessible::role), so always "unknown": "" here, "has details".
//   - Filling the target (IA2_RELATION_DETAILS_FOR), with i already added
//     (the target after i in the page, or around or inside it), adds the
//     target's own IA2 role: Chrome's IA2_ROLE_COMMENT (kComment) or
//     IA2_ROLE_FOOTNOTE (kDocFootnote), which _normalizeDetailsRole keeps
//     as COMMENT ("comment") or FOOTNOTE ("doc-footnote"), and any other
//     as None (""). A group or region with a comment in it is not looked
//     into, unlike Chrome's details-roles: "has details".
//
// A target not in the buffer (not in the tree, or ignored) adds nothing;
// with nothing added, hasDetails alone is "has details" (""). NVDA keeps
// them as a set, so each once (see preset's detailsNVDA for the order).
// Medium-high confidence: this is read from NVDA's C++ and Python, not
// heard from it.
func bufferDetails(b *vbuf, i int, ids []int) []string {
	if len(ids) == 0 {
		return nil
	}
	fillOrder(b)
	var out []string
	add := func(k string) {
		if !slices.Contains(out, k) {
			out = append(out, k)
		}
	}
	for _, id := range ids {
		t, ok := b.byBackend[id]
		if !ok || b.nodes[t].ax.Ignored {
			continue
		}
		if b.fill[t].pre < b.fill[i].post { // the target was there as i was filled
			add("")
		}
		if b.fill[i].pre < b.fill[t].post { // i was there as the target was filled
			k := ""
			if r := ariaRole(b.nodes[t].ax); r != nil && (*r == "comment" || *r == "doc-footnote") {
				k = *r
			}
			add(k)
		}
	}
	if len(out) == 0 {
		out = []string{""} // hasDetails, no detailsRoles
	}
	return out
}

// fillOrder works out b.fill, once: each node's pre and post in a depth
// first walk of the tree, as NVDA fills its buffer.
func fillOrder(b *vbuf) {
	if b.fill != nil {
		return
	}
	b.fill = make([]vbufFill, len(b.nodes))
	step := 0
	var walk func(n int)
	walk = func(n int) {
		b.fill[n].pre = step
		step++
		for _, c := range b.nodes[n].children {
			walk(c)
		}
		b.fill[n].post = step
		step++
	}
	for n := range b.nodes {
		if b.nodes[n].parent == -1 {
			walk(n)
		}
	}
}

// childControlCount is node i's _childcontrolcount in NVDA's buffer
// (VBufStorage_fieldNode_t::generateAttributesForMarkupOpeningTag): its
// direct children (through ignored nodes, which the buffer doesn't have)
// that are not text (StaticText, InlineTextBox, LineBreak) and have any
// length in the buffer (bufferHasContent, as storage.cpp's length>0
// check). A <dl>'s items: each <dt> and <dd> (a plain <div> around a
// pair is ignored, so not counted).
func childControlCount(b *vbuf, i int) int {
	n := 0
	var walk func(int)
	walk = func(p int) {
		for _, c := range b.nodes[p].children {
			vn := b.nodes[c]
			switch {
			case vn.ax.Ignored:
				walk(c)
			case vn.internal == "StaticText" || vn.internal == "LineBreak" || vn.internal == "InlineTextBox":
			case bufferHasContent(b, c):
				n++
			}
		}
	}
	walk(i)
	return n
}

// bufferHasContent reports whether node i has any length in NVDA's buffer
// (storage.cpp counts a child by it): text, or a field the buffer renders
// without any: a named graphic (its name), a link, button or form field (an
// EMPTY_TEXT_NODE space when empty), a marker, or a name or description.
func bufferHasContent(b *vbuf, i int) bool {
	if nvdaTextOf(b, i) != "" {
		return true
	}
	var walk func(int) bool
	walk = func(n int) bool {
		vn := b.nodes[n]
		if !vn.ax.Ignored && (vn.cat == preset.BrowseSingleLine || vn.cat == preset.BrowseMarker) {
			return true
		}
		// A node still empty but named or described gets an
		// EMPTY_TEXT_NODE (gecko_ia2.cpp).
		if !vn.ax.Ignored && vn.internal != "StaticText" && vn.internal != "InlineTextBox" && vn.internal != "LineBreak" &&
			((vn.ax.Name != nil && vn.ax.Name.Value != "") || (vn.ax.Description != nil && vn.ax.Description.Value != "")) {
			return true
		}
		for _, c := range vn.children {
			if walk(c) {
				return true
			}
		}
		return false
	}
	return walk(i)
}

// countDescendants counts i's descendants with role, not looking inside
// nested elements with role stop.
func (b *vbuf) countDescendants(i int, role, stop string) int {
	return len(b.descendantsWithRole(i, role, stop))
}

func (b *vbuf) descendantsWithRole(i int, role, stop string) []int {
	var out []int
	var walk func(int)
	walk = func(n int) {
		for _, c := range b.nodes[n].children {
			cn := b.nodes[c].ax
			r := ""
			if !cn.Ignored && cn.Role != nil && cn.Role.Type == "role" {
				r = cn.Role.Value
			}
			switch {
			case r == role:
				out = append(out, c)
			case r == stop:
			default:
				walk(c)
			}
		}
	}
	walk(i)
	return out
}

// textOf is the text inside node i: its descendants' static text, each
// trimmed, joined with a space (VoiceOver's buffer's; NVDA's buffer has
// nvdaTextOf).
func (b *vbuf) textOf(i int) string {
	var parts []string
	var walk func(int)
	walk = func(n int) {
		vn := b.nodes[n]
		if vn.ax.Ignored {
			for _, c := range vn.children {
				walk(c)
			}
			return
		}
		if vn.internal == "StaticText" && vn.ax.Name != nil {
			if t := strings.TrimSpace(vn.ax.Name.Value); t != "" {
				parts = append(parts, t)
			}
			return
		}
		for _, c := range vn.children {
			walk(c)
		}
	}
	walk(i)
	return strings.Join(parts, " ")
}

// nvdaTextOf is the text NVDA's buffer has inside node i, read as one
// piece (a link's, a button's, a heading's): what Chrome's IA2 hypertext
// holds (AXPlatformNodeBase::UpdateComputedHypertext), each text child's
// text as it is, with nothing added between them, which gecko_ia2 copies
// verbatim (addTextFieldNode). Ignored nodes (an sr-only <span>) are looked
// through, their text their parent's. Only a child object that is a block
// to gecko_ia2 (its display not inline, inline-block or inline-flex:
// isBlock), and a line break, are apart from the text around them, on a
// line of their own. White space is then collapsed and trimmed, once, for
// the whole. So <a>Edit<span class="sr-only">Revenue</span></a> is
// "EditRevenue": layout drops the space next to the out-of-flow span.
// textOf, which puts a space between any two pieces, stays VoiceOver's.
func nvdaTextOf(b *vbuf, i int) string {
	var s strings.Builder
	var walk func(n int, top bool)
	walk = func(n int, top bool) {
		vn := b.nodes[n]
		if vn.ax.Ignored {
			for _, c := range vn.children {
				walk(c, false)
			}
			return
		}
		switch vn.internal {
		case "StaticText":
			if vn.ax.Name != nil {
				s.WriteString(vn.ax.Name.Value)
			}
			return
		case "LineBreak":
			s.WriteString("\n")
			return
		}
		block := !top && geckoBlock(vn.display)
		if block {
			s.WriteString("\n")
		}
		for _, c := range vn.children {
			walk(c, false)
		}
		if block {
			s.WriteString("\n")
		}
	}
	walk(i, true)
	return strings.Join(strings.Fields(s.String()), " ")
}

// geckoBlock reports whether an object with CSS display d is a block to
// NVDA's buffer (gecko_ia2's isBlockElement, from Chrome's IA2 display
// attribute): any display but inline, inline-block and inline-flex. An
// element with no box (display contents or none, or none known) is taken as
// inline, as the buffer's lines take it (vbufWalker.isBlock).
func geckoBlock(d string) bool {
	switch d {
	case "", "inline", "inline-block", "inline-flex", "contents", "none":
		return false
	}
	return true
}

// graphicContent gives single-line field i of NVDA's buffer (a link, a
// button, a heading, …) the named graphics inside it as parts of its
// content (BrowseField.ContentParts): gecko_ia2 renders the children of a
// field whose name isn't explicit, a graphic among them a field of its own
// whose name is its text (an <img>'s alt), so the link
// <a><img alt="Report"> Report</a> reads "Report", "graphic", "Report".
// textOf, static text only, leaves graphics out. A field with no useful
// text besides its graphics keeps its content as it was (a link holding
// only an image reads its name as its text, NVDABrowseEnter), as does an
// editable field, a list box or a tree (their content is their selected
// item), a combo box (gecko_ia2 renders none of its children) and a field
// with an explicit name (whose name, for a link, button or heading, the
// buffer renders in place of its children). An image Chrome gives an image
// annotation status and the role description "Unlabeled graphic"
// (nvdaAnnotateNodes) is a part with that role text, and is kept even with
// no text beside it: a button holding only one reads "button", "Unlabeled
// graphic", its name (Chrome's prompt, a silently eligible one's alt, or
// for one in a link or focusable with no name, its URL name) by line, and that name, "Unlabeled graphic", "button" by quick navigation
// and focus, as NVDA with Chrome says it
// (https://www.powermapper.com/tests/screen-readers/labelling/button-img-no-alt/);
// so does a link holding only one, whose name is Chrome's prompt too.
func graphicContent(b *vbuf, i int) {
	f := &b.nodes[i].field
	if !rendersChildrenNVDA(*f) {
		return
	}
	var parts []preset.BrowseContentPart
	graphic, text, unlabeled := false, false, false
	// Text is gathered as nvdaTextOf does (each text node as it is, a line
	// break or a block a newline), a part ending at a graphic, and each
	// part's white space is collapsed on its own.
	var cur strings.Builder
	flush := func() {
		if t := strings.Join(strings.Fields(cur.String()), " "); t != "" {
			text = text || preset.NVDAUsefulContent(t)
			parts = append(parts, preset.BrowseContentPart{Text: t})
		}
		cur.Reset()
	}
	var walk func(int)
	walk = func(n int) {
		vn := b.nodes[n]
		if vn.ax.Ignored {
			for _, c := range vn.children {
				walk(c)
			}
			return
		}
		if n != i && graphicPart(b, n) {
			flush()
			parts = append(parts, preset.BrowseContentPart{Text: strings.TrimSpace(vn.ax.Name.Value), Graphic: true, RoleText: vn.ax.imageRole})
			graphic = true
			unlabeled = unlabeled || vn.ax.imageRole != ""
			return
		}
		if n != i && vn.ax.imageRole != "" && !vn.field.ImageMap && vn.field.Content != "" {
			// A silently eligible image with no name, rendered all the same
			// (interactive: in a link, or focusable), named from a URL.
			flush()
			parts = append(parts, preset.BrowseContentPart{Text: vn.field.Content, Graphic: true, RoleText: vn.ax.imageRole})
			graphic, unlabeled = true, true
			return
		}
		switch vn.internal {
		case "StaticText":
			if vn.ax.Name != nil {
				cur.WriteString(vn.ax.Name.Value)
			}
			return
		case "LineBreak":
			cur.WriteString("\n")
			return
		}
		block := n != i && geckoBlock(vn.display)
		if block {
			cur.WriteString("\n")
		}
		for _, c := range vn.children {
			walk(c)
		}
		if block {
			cur.WriteString("\n")
		}
	}
	walk(i)
	flush()
	if !graphic || !text && !unlabeled {
		return
	}
	texts := make([]string, len(parts))
	for k, p := range parts {
		texts[k] = p.Text
	}
	f.Content, f.ContentParts = strings.Join(texts, " "), parts
}

// enclosesFocusable reports whether single-line field i of NVDA's buffer
// has its children laid out as fields and text of their own, itself a field
// around them: when an element inside it can take focus (a role="button"
// <div> in a heading). gecko_ia2 renders the children of a field whose name
// isn't explicit (renderChildren is false only for nameIsContent &&
// nameIsExplicit), each embedded object (Chromium's hypertext's U+FFFC) a
// control field of its own, so the focusable element has a place in the
// buffer that focus and activation reach. A field with nothing focusable in
// it stays one piece, as graphicContent reads it; so does one that renders
// no children the same way (see graphicContent): an explicit name, an
// editable field, a list box, a tree or a combo box. A focusable element in
// a field with an explicit name has no place in NVDA's buffer either.
func enclosesFocusable(b *vbuf, i int) bool {
	f := b.nodes[i].field
	if !rendersChildrenNVDA(f) {
		return false
	}
	var has func(n int) bool
	has = func(n int) bool {
		for _, c := range b.nodes[n].children {
			if (!b.nodes[c].ax.Ignored && isFocusable(b, c)) || has(c) {
				return true
			}
		}
		return false
	}
	return has(i)
}

// enclosingField is enclosing field f (vbufNode.encloses) as NVDA speaks it
// around its content, which is read on its own: its role, states and level
// ("heading", "level 1"), without its text, nor a name that is its text.
func enclosingField(f preset.BrowseField) preset.BrowseField {
	if f.Description == f.Content {
		f.Description = "" // the buffer's descriptionIsContent
	}
	f.Content, f.ContentParts = "", nil
	if preset.NVDANameIsContent(f) {
		f.Name = ""
	}
	return f
}

// graphicPart reports whether node n is a named graphic NVDA's buffer
// renders as a field of its own, its name its text: an image, or a <canvas>
// without fallback content (Chromium's ROLE_SYSTEM_GRAPHIC), with a name,
// not an <img> with a <map> (an image map, whose name isn't rendered).
func graphicPart(b *vbuf, n int) bool {
	ax := b.nodes[n].ax
	if ax.Name == nil || strings.TrimSpace(ax.Name.Value) == "" {
		return false
	}
	if fn := b.nodes[n].field; fn.ChromeRole == "Canvas" {
		return !fn.CanvasFallback
	}
	if r := roleOfNode(b, n); r != "image" && r != "img" {
		return false
	}
	return !b.nodes[n].field.ImageMap
}

// ariaDescribed reports whether description, element id's accessible
// description, came from its aria-description: Chromium takes
// aria-describedby's text first, then aria-description, then the title, and
// sets the IA2 "description-from" attribute to "aria-description" only for
// aria-description, which is how NVDA's chromium.py tells the source (Firefox
// infers it by matching the description, gecko_ia2's
// _calculateDescriptionFrom; the DOM attribute match gives the same result).
func ariaDescribed(dom pageDOM, id int, description string) bool {
	d, ok := dom.ariaDescription[id]
	return ok && d == strings.Join(strings.Fields(description), " ")
}

// stackOf is node i's ancestors that NVDA announces as context when the
// cursor enters them (containers, markers and table cells, clickable
// elements: see clickableSpeech, and layout elements with an
// aria-description, which NVDA says entering them, a treegrid's rows,
// tree view items whose start says their expanded state and level, and a
// named tab panel, said on focus and quick navigation: see
// announcedOnFocus, and a single-line field whose children are laid out:
// vbufNode.encloses), outermost first.
func (b *vbuf) stackOf(i int) []int {
	var out []int
	for p := b.nodes[i].parent; p >= 0; p = b.nodes[p].parent {
		if c := b.nodes[p].cat; c == preset.BrowseContainer || c == preset.BrowseMarker || c == preset.BrowseCell || b.nodes[p].field.Clickable || b.nodes[p].encloses ||
			(c == preset.BrowseLayout && (b.nodes[p].field.DescriptionFromAria || b.nodes[p].field.InTreeGrid)) || announcedOnFocus(b, p) ||
			layoutWithDetails(b, p) {
			out = append(out, p)
		}
		if p == b.root {
			break // what is above the document isn't in its buffer
		}
	}
	for l, r := 0, len(out)-1; l < r; l, r = l+1, r-1 {
		out[l], out[r] = out[r], out[l]
	}
	return out
}

// layoutWithDetails reports whether node n is, in NVDA's buffer, a layout
// field with aria-details (a <span>), which NVDA still announces as the
// cursor enters it: "has details", "has comment", "has foot note"
// (getControlFieldSpeech's special case for a field it doesn't otherwise
// speak, hasDetails). VoiceOver's buffer leaves it out.
func layoutWithDetails(b *vbuf, n int) bool {
	return !b.voiceOver && b.nodes[n].cat == preset.BrowseLayout && len(b.nodes[n].field.BufferDetails) > 0
}

// announcedOnFocus reports whether node n is, in NVDA's buffer, a layout
// field NVDA still announces when focus or a quick navigation key takes
// the cursor into it: a named tab panel (preset.NVDAAnnouncedOnFocus). By
// line NVDABrowseEnter says nothing for it, and NVDABrowseExit nothing
// leaving it. VoiceOver's buffer leaves it out.
func announcedOnFocus(b *vbuf, n int) bool {
	return !b.voiceOver && b.nodes[n].cat == preset.BrowseLayout && preset.NVDAAnnouncedOnFocus(b.settings, b.nodes[n].field)
}

// vbufWalker lays the tree out in lines.
type vbufWalker struct {
	b      *vbuf
	maxLen int // the maximum line length (vbufMaxLineLength; 0: none)
	// cur is the paragraph being laid out (NVDA's buffer): its segments,
	// whole, wrapped by length when it ends (flush). VoiceOver's buffer
	// lays segments out as they come (addVoiceOver): cur is then the line.
	cur   vbufLine
	n     int // characters on cur (VoiceOver's buffer)
	added int // segments laid out so far
}

func (w *vbufWalker) flush() {
	switch {
	case len(w.cur.segs) > 0 && !w.b.voiceOver:
		w.b.lines = append(w.b.lines, wrapParagraph(w.cur, w.maxLen)...)
	case len(w.cur.segs) > 0:
		w.b.lines = append(w.b.lines, w.cur)
	case len(w.b.lines) > 0 && !w.cur.wraps:
		// A block ending right after a wrap ends the paragraph there.
		w.b.lines[len(w.b.lines)-1].wraps = false
	}
	if w.cur.brk && len(w.b.lines) > 0 {
		// The line just laid out (a wrapped paragraph's last) ends at the
		// break; an empty line is dropped, its break then the line
		// before's, counted in moreBrk when that line has one already.
		last := &w.b.lines[len(w.b.lines)-1]
		if len(w.cur.segs) == 0 && last.brk {
			last.moreBrk++
		}
		last.brk = true
	}
	w.cur, w.n = vbufLine{}, 0
}

// lineBreak ends the current line at a line break that is text in NVDA's
// buffer (a <br>, a line feed in a text node): see vbufLine.brk.
func (w *vbufWalker) lineBreak() {
	w.cur.brk = true
	w.flush()
}

// wrap ends the current line at the maximum line length: the next line goes
// on with its paragraph (VoiceOver's buffer).
func (w *vbufWalker) wrap() {
	w.cur.wraps = true
	w.flush()
}

func (w *vbufWalker) add(s vbufSeg) {
	w.added++
	if w.b.voiceOver {
		addVoiceOver(w, s)
		return
	}
	w.cur.segs = append(w.cur.segs, s)
}

// wrapParagraph is paragraph p (its segments whole, joined by a space as
// lineText joins them) in lines of at most maxLen characters, as NVDA's
// VBufStorage_buffer_t::getLineOffsets wraps a line past maxLineLength:
// its possible breaks are where each segment starts (a text node's edges)
// and where a word starts after white space; every maxLen characters it
// breaks at the last possible break inside that window (a word ending
// right at the limit, the space after it the window's last character,
// goes on to the next line), else right at the limit, so a word or a
// link's text longer than the line is cut. A field cut so is cut (read as
// its role and the piece of its text, at where the piece starts in its
// text); a segment with no text goes on the line its place is on. Every
// line but the last wraps; the first keeps p's indentation. maxLen 0 is
// no limit.
func wrapParagraph(p vbufLine, maxLen int) []vbufLine {
	starts := make([]int, len(p.segs))
	pos := 0
	var possible []int // ascending
	for i, s := range p.segs {
		starts[i] = pos
		r := []rune(s.text)
		if len(r) == 0 {
			continue
		}
		possible = append(possible, pos)
		for j := 1; j < len(r); j++ {
			if !unicode.IsSpace(r[j]) && unicode.IsSpace(r[j-1]) {
				possible = append(possible, pos+j)
			}
		}
		pos += len(r) + 1
	}
	total := max(pos-1, 0)
	if maxLen <= 0 || total <= maxLen {
		return []vbufLine{p}
	}
	var breaks []int
	for i, c := 0, 0; i < total; i, c = i+1, c+1 {
		if c != maxLen {
			continue
		}
		// The last possible break at or before i, past the window's start.
		if k := sort.SearchInts(possible, i+1) - 1; k >= 0 && possible[k] > i-maxLen {
			i = possible[k]
		}
		breaks = append(breaks, i)
		c = 0
	}
	breaks = append(breaks, total+1) // the end: a segment with no text there goes on the last line
	lines := make([]vbufLine, len(breaks))
	lines[0].indent = p.indent
	for i := range lines[:len(lines)-1] {
		lines[i].wraps = true
	}
	lineAt := func(o int) int {
		return min(sort.SearchInts(breaks, o+1), len(breaks)-1)
	}
	for i, s := range p.segs {
		r := []rune(s.text)
		if len(r) == 0 {
			l := lineAt(starts[i])
			lines[l].segs = append(lines[l].segs, s)
			continue
		}
		for l, from := lineAt(starts[i]), 0; from < len(r); l++ {
			to := min(len(r), breaks[l]-starts[i])
			if from == 0 && to == len(r) {
				lines[l].segs = append(lines[l].segs, s) // whole (an empty cell's space)
				break
			}
			piece := string(r[from:to])
			lead := utf8.RuneCountInString(piece) - utf8.RuneCountInString(strings.TrimLeftFunc(piece, unicode.IsSpace))
			t := strings.TrimSpace(piece)
			if t == "" {
				// Only white space on this line: NVDA reads it "blank".
				t, lead = " ", 0
			}
			lines[l].segs = append(lines[l].segs, vbufSeg{node: s.node, text: t, field: s.field, at: s.at + from + lead, cut: s.field})
			from = to
		}
	}
	return lines
}

// addVoiceOver lays segment s out on VoiceOver's buffer, whose items aren't
// NVDA's lines: a field (a link, a button, …) whole, longer text wrapped
// at a word.
func addVoiceOver(w *vbufWalker, s vbufSeg) {
	if w.maxLen <= 0 {
		// No maximum line length: lines aren't split by length.
		w.cur.segs = append(w.cur.segs, s)
		w.n += utf8.RuneCountInString(s.text) + 1
		return
	}
	if s.field || utf8.RuneCountInString(s.text) <= w.maxLen-w.n {
		w.cur.segs = append(w.cur.segs, s)
		w.n += utf8.RuneCountInString(s.text) + 1
		if w.n > w.maxLen {
			w.wrap()
		}
		return
	}
	// Wrap long text at a word boundary.
	words := strings.Fields(s.text)
	var run []string
	runLen := 0
	// at is where each wrapped run starts in the node's text: its first
	// word, found from where the last run ended.
	text, pos, runAt := []rune(s.text), 0, s.at
	wordAt := func(word string) int {
		wr := []rune(word)
		for i := pos; i+len(wr) <= len(text); i++ {
			if string(text[i:i+len(wr)]) == word {
				pos = i + len(wr)
				return s.at + i
			}
		}
		return s.at + pos
	}
	for _, word := range words {
		l := utf8.RuneCountInString(word)
		if w.n+runLen+l > w.maxLen && (runLen > 0 || w.n > 0) {
			if runLen > 0 {
				w.cur.segs = append(w.cur.segs, vbufSeg{node: s.node, text: strings.Join(run, " "), at: runAt})
			}
			w.wrap()
			run, runLen = nil, 0
		}
		at := wordAt(word)
		if len(run) == 0 {
			runAt = at
		}
		run = append(run, word)
		runLen += l + 1
	}
	if len(run) > 0 {
		w.cur.segs = append(w.cur.segs, vbufSeg{node: s.node, text: strings.Join(run, " "), at: runAt})
		w.n += runLen
	}
}

// isBlock reports whether node i starts and ends a line: an element whose
// CSS display isn't inline, or a container or marker NVDA announces.
func (w *vbufWalker) isBlock(i int) bool {
	n := w.b.nodes[i]
	// A highlight (<mark>) is a container read within its line ("highlighted
	// … out of highlighted"), as its display has it (NVDA's isBlockElement
	// goes by the display attribute).
	if (n.cat == preset.BrowseContainer && n.field.Role != "mark") || n.cat == preset.BrowseMarker {
		return true
	}
	switch n.internal {
	case "StaticText", "InlineTextBox", "ListMarker":
		return false // text and markers take their parent's display, but flow inline
	}
	d := n.display
	return d != "" && !strings.HasPrefix(d, "inline") && d != "contents" && d != "none"
}

// newLineAt reports whether, with screen layout off (useScreenLayout), a
// new line starts at inline element i: NVDA's line search
// (VBufStorage_buffer_t::getLineOffsets) then stops before any element
// with content of its own, a link, a button, a field, an image, … (text
// and list markers flow on).
func newLineAt(w *vbufWalker, i int) bool {
	if w.b.settings == nil || w.b.settings.UseScreenLayout {
		return false
	}
	n := w.b.nodes[i]
	switch n.internal {
	case "StaticText", "InlineTextBox", "ListMarker", "LineBreak", "RootWebArea":
		return false
	}
	return n.cat == preset.BrowseSingleLine || len(n.children) > 0
}

func (w *vbufWalker) visit(i int) {
	b := w.b
	b.orderOf[i] = len(b.order)
	b.order = append(b.order, i)
	n := b.nodes[i]
	if n.ax.Ignored {
		for _, c := range n.children {
			w.visit(c)
		}
		return
	}
	block := w.isBlock(i)
	if block || newLineAt(w, i) {
		w.flush()
	}
	// An embedded application, dialog or object is a marker, its name its
	// text, its contents not in this document (gecko_ia2 doesn't render an
	// embedded app's children).
	if i != b.root && embeddedApp(b, i) {
		name := ""
		if n.ax.Name != nil {
			name = strings.TrimSpace(n.ax.Name.Value)
		}
		w.add(vbufSeg{node: i, text: name, field: true})
		w.markVisited(i)
		w.flush()
		return
	}
	// Math, in NVDA's buffer, is one field with no children rendered
	// (gecko_ia2: renderChildren is false for ROLE_SYSTEM_EQUATION): what
	// is read there is MathCAT's speech (vbuf.math). It is a block, its
	// display ("math", "block math") not inline.
	if i != b.root && collapsedMath(b, i) {
		w.add(vbufSeg{node: i, field: true})
		w.markVisited(i)
		w.flush()
		return
	}
	added := w.added
	defer func() {
		// An empty table cell is a space, so the cursor can reach it
		// (gecko_ia2's EMPTY_TEXT_NODE): read, it is "blank".
		if n.cat == preset.BrowseCell && w.added == added {
			w.add(vbufSeg{node: i, text: " "})
			if block {
				w.flush()
			}
		}
	}()
	switch {
	// A single-line field with a focusable element inside it has its
	// children laid out (enclosesFocusable), as the default case does.
	case n.cat == preset.BrowseSingleLine && !n.encloses:
		text := n.field.Content
		if text == "" {
			text = n.field.Name
		}
		w.add(vbufSeg{node: i, text: text, field: true})
		w.markVisited(i)
	case n.cat == preset.BrowseMarker && len(n.children) == 0:
		w.add(vbufSeg{node: i, field: true})
	case n.cat == preset.BrowseContainer && n.field.Editable && strings.TrimSpace(n.field.Content) == "":
		// An empty multi-line field has no lines of its own: NVDA still
		// reads it where it is ("Notes edit multi line").
		w.add(vbufSeg{node: i, field: true})
		w.markVisited(i)
	case n.internal == "StaticText":
		if n.ax.Name != nil {
			addTextLines(w, i, n.ax.Name.Value)
		}
	case n.internal == "LineBreak":
		w.lineBreak()
	case n.internal == "ListMarker":
		if n.ax.Name != nil {
			if t := strings.TrimSpace(n.ax.Name.Value); t != "" {
				w.add(vbufSeg{node: i, text: t}) // spoken as its symbol name, see symbolName
			}
		}
		w.markVisited(i)
	default:
		if t := tableSummary(b, i); t != "" {
			w.add(vbufSeg{node: i, text: t, summary: true})
			w.flush()
		}
		for _, c := range n.children {
			w.visit(c)
		}
	}
	if block {
		w.flush()
	}
}

// addTextLines adds text node i's text raw to the buffer: each of its lines (a
// <pre>'s, whose line feeds Chromium keeps) a line of the buffer, as NVDA's
// buffer breaks lines at them, each trimmed; where the page keeps white
// space, or it holds no-break spaces, the white space a line starts with
// is its indentation. A run's at
// is where it starts in the node's text, trimmed.
func addTextLines(w *vbufWalker, i int, raw string) {
	keep := w.b.dom.keepSpace[w.b.nodes[i].ax.BackendNodeID]
	base := utf8.RuneCountInString(raw) - utf8.RuneCountInString(strings.TrimLeftFunc(raw, unicode.IsSpace))
	pos := 0 // where the line starts in raw, in runes
	for k, part := range strings.Split(raw, "\n") {
		if k > 0 {
			w.lineBreak()
		}
		if t := strings.TrimSpace(part); t != "" {
			lead := utf8.RuneCountInString(part) - utf8.RuneCountInString(strings.TrimLeftFunc(part, unicode.IsSpace))
			// No-break spaces are kept anywhere: a rich text editor's
			// typed leading spaces are those.
			if len(w.cur.segs) == 0 && lead > 0 && (keep || strings.ContainsRune(string([]rune(part)[:lead]), ' ')) {
				w.cur.indent = strings.ReplaceAll(string([]rune(part)[:lead]), " ", " ")
			}
			w.add(vbufSeg{node: i, text: t, at: max(pos+lead-base, 0)})
		}
		pos += utf8.RuneCountInString(part) + 1
	}
}

// markVisited puts i's descendants in document order without laying them
// out: a field read as one piece.
func (w *vbufWalker) markVisited(i int) {
	for _, c := range w.b.nodes[i].children {
		w.b.orderOf[c] = len(w.b.order)
		w.b.order = append(w.b.order, c)
		w.markVisited(c)
	}
}

// symbolName is how NVDA says a list marker's symbol: a bullet as "bullet"
// (its symbol name, in loc, with set's user symbols ahead of it), anything
// else (a number) as it is.
func symbolName(loc *nvdalocale.Locale, set *preset.NVDASettings, t string) string {
	if !strings.ContainsAny(t, "•◦▪■") {
		return t
	}
	if loc != nil {
		var user map[string][]preset.NVDAUserSymbol
		if set != nil {
			user = set.UserSymbols
		}
		if name, ok := nvdalocale.SymbolName(withUserSymbols(symbolLocale(loc, set), user), t); ok {
			return name
		}
		return t
	}
	if name, ok := userSymbolName(set, t); ok {
		return name
	}
	switch t {
	case "•":
		return "bullet"
	case "◦":
		return "white bullet"
	case "▪", "■":
		return "black square"
	}
	return t
}

// spellName is how NVDA spells a single character (speakSpelling): its
// symbol name from NVDA's symbols ("comma", "star", "bullet"; loc's, or
// English's for nil), its cldr.dic's under them ("🎉" "party popper") unless
// set has the cldr dictionary off, the character itself otherwise.
func spellName(loc *nvdalocale.Locale, set *preset.NVDASettings, t string) string {
	if loc != nil {
		var user map[string][]preset.NVDAUserSymbol
		if set != nil {
			user = set.UserSymbols
		}
		if name, ok := nvdalocale.SymbolName(withUserSymbols(symbolLocale(loc, set), user), t); ok {
			return name
		}
		return t
	}
	// The user's symbols first (usersymbols.go): a replacement of theirs
	// is the symbol's.
	if name, ok := userSymbolName(set, t); ok {
		return name
	}
	if name, ok := nvdaSymbols[t]; ok {
		return name
	}
	if r := []rune(t); len(r) == 1 {
		if name := brailleSymbol(r[0]); name != "" {
			return name
		}
	}
	if s, ok := cldrSymbols[t]; ok && cldrOn(set) {
		return s.replacement
	}
	return t
}

// voDateField reports whether f is a date or time input, one field to
// VoiceOver (read as one piece, its spin buttons inside it).
func voDateField(f preset.BrowseField) bool {
	switch f.ChromeRole {
	case "Date", "DateTime", "InputTime":
		return true
	}
	return false
}

// axDisabled reports whether n is aria-disabled or natively disabled.
func axDisabled(n cdpAXNode) bool {
	for _, p := range n.Properties {
		if p.Name == "disabled" {
			b, _ := p.Value.Value.(bool)
			return b
		}
	}
	return false
}

// ariaImg reports whether node i has an ARIA role of img or image, which
// makes it a leaf on Windows (AXNode::IsLeaf), never an image map.
func ariaImg(b *vbuf, i int) bool {
	r := strings.Fields(b.dom.xmlRoles[b.nodes[i].ax.BackendNodeID])
	return len(r) > 0 && (r[0] == "img" || r[0] == "image")
}

// xmlGridCell reports whether node i's role attribute has gridcell among
// its words (Chromium's xml-roles), which ia2Web makes FOCUSABLE whatever
// Chromium says (Ia2Web._get_states).
func xmlGridCell(b *vbuf, i int) bool {
	return b.dom.gridCell[b.nodes[i].ax.BackendNodeID]
}

// activeDescendantTarget reports whether Chromium's IsLikelyARIAActiveDescendant
// would hold for node i: an option, tree item, row or cell with an explicit
// role and an id, inside an ancestor with aria-activedescendant.
func activeDescendantTarget(b *vbuf, i int) bool {
	id := b.nodes[i].ax.BackendNodeID
	if !b.dom.hasID[id] || b.dom.xmlRoles[id] == "" {
		return false
	}
	switch b.nodes[i].field.Role {
	case "option", "treeitem", "row", "cell", "gridcell", "columnheader", "rowheader":
	default:
		return false
	}
	for p := b.nodes[i].parent; p >= 0 && p < len(b.nodes); p = b.nodes[p].parent {
		for _, pr := range b.nodes[p].ax.Properties {
			if pr.Name == "activedescendant" {
				return true
			}
		}
		if controlledByActiveDescendant(b, p) {
			return true
		}
	}
	return false
}

// controlledByActiveDescendant reports whether node p, a listbox, tree, grid
// or dialog, is controlled (aria-controls) by a text field or combo box with
// aria-activedescendant: the second branch of IsLikelyARIAActiveDescendant,
// the editable combo box pattern.
func controlledByActiveDescendant(b *vbuf, p int) bool {
	switch b.nodes[p].field.Role {
	case "listbox", "tree", "grid", "treegrid", "dialog":
	default:
		return false
	}
	target := b.nodes[p].ax.BackendNodeID
	for i := range b.nodes {
		f := b.nodes[i].field
		if !f.Editable && f.Role != "combobox" && preset.NVDABrowseRole(f) != "COMBOBOX" {
			continue
		}
		active, controls := false, false
		for _, pr := range b.nodes[i].ax.Properties {
			switch pr.Name {
			case "activedescendant":
				active = true
			case "controls":
				for _, r := range pr.Value.RelatedNodes {
					if r.BackendDOMNodeID == target {
						controls = true
					}
				}
			}
		}
		if active && controls {
			return true
		}
	}
	return false
}

// rendersChildrenNVDA reports whether NVDA's buffer lays out a field's
// children: gecko_ia2's renderChildren (gecko_ia2.cpp:846-855). It does not
// for an editable field, a list box, a tree, a combo box, or a field with an
// explicit name. graphicContent and enclosesFocusable both rely on it.
func rendersChildrenNVDA(f preset.BrowseField) bool {
	return !(f.Editable || f.NameExplicit || f.Role == "listbox" || f.Role == "tree" ||
		preset.NVDABrowseRole(f) == "COMBOBOX")
}

// rangeRoles are the roles whose value Chromium gives as aria-valuetext when
// it is set (AXNode::GetTextForRangeValue). A separator is one only when
// focusable (AXNodeData::IsRangeValueSupported); browseField checks that.
var rangeRoles = map[string]bool{"slider": true, "spinbutton": true, "scrollbar": true, "progressbar": true, "meter": true}

// isDescendant reports whether node d is inside node a in b's tree.
func isDescendant(b *vbuf, d, a int) bool {
	for p := b.nodes[d].parent; p >= 0; p = b.nodes[p].parent {
		if p == a {
			return true
		}
	}
	return false
}

// tableSummary is the text NVDA's buffer starts table node i with, its
// summary, on a line of its own before its rows (gecko_ia2.cpp, "Add the
// table summary if one is present"): its description, else its name when
// no visible caption or label holds it. T lands there: "Inbox  table
// clickable  with 5 rows and 3 columns  Inbox", then the first row below
// (NVDA's test_ariaTreeGrid_browseMode). "" for none, and in VoiceOver's
// buffer.
func tableSummary(b *vbuf, i int) string {
	f := b.nodes[i].field
	if b.voiceOver || b.nodes[i].ax.Ignored || preset.NVDABrowseRole(f) != "TABLE" {
		return ""
	}
	if d := strings.TrimSpace(f.Description); d != "" {
		return d
	}
	if !f.LabelVisible {
		return strings.TrimSpace(f.Name)
	}
	return ""
}
