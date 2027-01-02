package session

import (
	"strings"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/nvdalocale"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
	"github.com/mxschmitt/playwright-go"
)

// Each tab's document has its own browse mode document in NVDA (a
// BrowseModeDocumentTreeInterceptor per Chrome document, whose virtual
// buffer stays alive while its tab is hidden: gecko_ia2's isAlive). It keeps
// its own passThrough (browse or focus mode), caret, selection and last
// focus while another tab is active. Switching back to a tab NVDA has been
// in (browseMode's event_treeInterceptor_gainFocus, _hadFirstGainFocus set):
//   - In browse mode NVDA says the document ("<title> document",
//     speakObject(rootNVDAObject, FOCUS): focus comes in from outside it),
//     then the selected text ("selected …", speakPreselectedText) or, with
//     nothing selected, the line at its cursor (speakTextInfo, UNIT_LINE).
//     The focus event for the element it last saw focused there is ignored
//     (event_gainFocus: enteringFromOutside and _lastFocusObj == obj), so
//     the cursor stays where it was; focus that moved while the tab was
//     hidden is spoken and moves the cursor, as any focus change.
//   - In focus mode it says the focus, as on any focus change: the focused
//     element (the announcer's queue), or "<title> document" when the
//     document itself has focus (event_gainFocus passing the root's focus on).
//   - reportPassThrough reports the mode when it differs from the one it
//     reported last (reportPassThrough.last, one for all documents: the mode
//     NVDA was in, in the tab left). Its sound plays at once, so it is heard
//     before the speech queued with it; its words, with the sound setting
//     off, are queued after the document's in browse mode (the last call of
//     event_treeInterceptor_gainFocus) and before it in focus mode (the
//     root's focus event, which says the document, comes after).
//
// A tab entered for the first time, or whose document changed while it was
// hidden, has its first focus instead (docFirstFocus, pageload.go).
// Sleep, input help, review and one-key pass-through are NVDA's, not a
// document's: entered in one of those, the tab's mode is the one NVDA goes
// back to, and nothing is said.

// tabDoc is the state of a tab's browse mode document while the tab is
// hidden.
type tabDoc struct {
	docURL       string          // the page's address when it was left
	origin       string          // the document's performance.timeOrigin when it was left, "" if unknown
	mode         action.NVDAMode // action.NVDAModeBrowse or action.NVDAModeFocus, "" for neither
	auto         bool
	letterNavOff bool // single letter navigation is off in this document
	cursor       cursorState
	anchorAt     int
	sel          *selection
	format       formatCache
	browseIndent string
	docRoot      int
	docCursors   map[int]cursorState
	docParent    map[int]int
	innerDoc     int                     // nvdaState.innerDoc
	innerFocused map[int]bool            // nvdaState.innerDocsFocused
	innerModes   map[int]action.NVDAMode // nvdaState.innerModes
	focus        int                     // the backendDOMNodeId of the element last focused (_lastFocusObj), 0 for none
	// noDoc is set for an editable top document, which has no browse mode
	// document (editabledoc.go).
	noDoc bool
}

// docMode is the browse or focus mode of the active tab's document: NVDA's
// mode, or the one it goes back to from sleep, input help, review or
// one-key pass-through; "" for neither.
func docMode(st *nvdaState) action.NVDAMode {
	for _, m := range []action.NVDAMode{modeOf(st), st.before, st.reviewBase} {
		if m == action.NVDAModeBrowse || m == action.NVDAModeFocus {
			return m
		}
	}
	return ""
}

// setDocMode makes m the browse or focus mode NVDA goes back to from sleep,
// input help, review or one-key pass-through: under review mode, when one
// of the others was entered from it.
func setDocMode(st *nvdaState, m action.NVDAMode) {
	if st.before == action.NVDAModeReview {
		st.reviewBase = m
		return
	}
	st.before = m
}

// docOrigin identifies p's current document: its performance.timeOrigin,
// which differs for every document loaded (a reload, or a form posted back to
// the same address, included); "" when it can't be read.
func docOrigin(p playwright.Page) string {
	v, err := p.Evaluate(`() => String(performance.timeOrigin)`)
	if err != nil {
		return ""
	}
	s, _ := v.(string)
	return s
}

// leaveTabDoc keeps the document of a's active tab, being left.
func leaveTabDoc(a *announcer, st *nvdaState) {
	if st.tabDocs == nil {
		st.tabDocs = map[playwright.Page]tabDoc{}
	}
	d := tabDoc{
		docURL: a.page.URL(), origin: docOrigin(a.page), mode: docMode(st), auto: st.auto, letterNavOff: st.letterNavOff,
		cursor: saveCursor(st), anchorAt: st.anchorAt,
		sel: st.sel, format: st.format, browseIndent: st.browseIndent,
		docRoot: st.docRoot, docCursors: st.docCursors, docParent: st.docParent, innerDoc: st.innerDoc, innerFocused: st.innerDocsFocused, innerModes: st.innerModes,
	}
	if a.last != nil && !docHeld(a) {
		d.focus = a.last.NodeID
	}
	d.noDoc = st.noDoc
	st.tabDocs[a.page] = d
}

// takeTabDoc is the kept document of tab p, about to be entered, when it is
// still the tab's document (its address the same, or only its fragment
// changed), and forgets it.
func takeTabDoc(st *nvdaState, p playwright.Page) (tabDoc, bool) {
	d, ok := st.tabDocs[p]
	delete(st.tabDocs, p)
	if !ok {
		return d, false
	}
	if url := p.URL(); url != d.docURL && !sameDocument(d.docURL, url) {
		return d, false // another document loaded while hidden: its first focus is to come
	}
	if o := docOrigin(p); o != "" && d.origin != "" && o != d.origin {
		return d, false // the same address, loaded again while hidden (a reload)
	}
	return d, true
}

// enterTabDoc makes d, the kept document of the tab a has just entered, the
// active one, and says what NVDA says on coming back to it. was is the mode
// of the document left.
func enterTabDoc(a *announcer, st *nvdaState, d tabDoc, was action.NVDAMode) {
	loadCursor(st, d.cursor)
	st.letterNavOff = d.letterNavOff
	st.anchorAt, st.sel, st.format, st.browseIndent = d.anchorAt, d.sel, d.format, d.browseIndent
	st.docRoot, st.docCursors, st.docParent = d.docRoot, d.docCursors, d.docParent
	st.innerDoc, st.innerDocsFocused, st.innerModes = d.innerDoc, d.innerFocused, d.innerModes
	st.leftInner = false
	if d.noDoc {
		enterTabNoDoc(a, st, was)
		return
	}
	if d.mode == "" {
		return
	}
	switch modeOf(st) {
	case action.NVDAModeBrowse, action.NVDAModeFocus:
		st.mode, st.auto = d.mode, d.auto
	default:
		if docMode(st) != "" {
			setDocMode(st, d.mode)
			st.auto = d.auto
		}
		return // asleep, reviewing, input help, a key passing through: nothing said
	}
	sound := nvdaSettingsOf(st).PassThroughAudioIndication
	// In browse mode reportPassThrough is NVDA's last word, after the
	// document and the line; in focus mode it comes before the root's focus
	// event (doPreGainFocus runs treeInterceptor_gainFocus first), so its
	// words precede "<title> document" whatever the sound setting.
	if was != "" && (sound || d.mode == action.NVDAModeFocus) {
		reportPassThrough(a, st, was, d.mode)
	}
	var title string
	_ = evalValue(a, `document.title`, &title)
	document := nvdalocale.T(localeOf(a), "", "document")
	// Where the page's focus is: on the document itself, in an iframe
	// (whose focus the top document's queue doesn't carry), or on an
	// element it queued (attachAnnouncer).
	var where string
	_ = evalValue(a, `(() => { const e = document.activeElement; return !e || e === document.body || e === document.documentElement ? 'document' : e instanceof HTMLIFrameElement || e instanceof HTMLFrameElement ? 'frame' : 'element'; })()`, &where)
	if d.mode == action.NVDAModeBrowse {
		if where == "element" {
			st.enterFocus = d.focus // its focus event, still to come, is ignored if it is the same
		}
		sayNVDA(a, strings.TrimSpace(title), document)
		sayDocCursor(a)
	} else if where == "document" {
		// The document has focus: spoken with its text (doctext.go).
		sayNVDA(a, strings.TrimSpace(title), document)
		sayDocText(a, nil)
	}
	if was != "" && !sound && d.mode == action.NVDAModeBrowse {
		reportPassThrough(a, st, was, d.mode) // a message, queued after
	}
}

// sayDocCursor says the selection of the active tab's browse mode document,
// "selected …", or with nothing selected the line at its cursor, which stays
// where it is.
func sayDocCursor(a *announcer) {
	st := a.nvda
	buf, err := vbufFor(a)
	if err != nil || len(buf.lines) == 0 {
		return
	}
	if s := st.sel; s != nil {
		text, _ := flatText(buf)
		start, end := selectionBounds(*s)
		start, end = min(max(start, 0), len(text)), min(max(end, 0), len(text))
		if start < end {
			sayNVDA(a, selectionMessage(localeOf(a), settingsOf(a), "selected %s", text[start:end]))
			return
		}
	}
	l := st.line
	items, stack := speakSegsMarks(localeOf(a), buf, buf.lines[l].segs, nodesOf(buf, st.stack), preset.BrowseCaret, &st.cell, &st.format)
	items = append(indentationSpeech(a, buf.lines[l].indent, strings.TrimSpace(lineText(buf.lines[l])) == "", &st.browseIndent), items...)
	sayNVDA(a, items...)
	st.stack = backendIDs(buf, stack)
}

// enteredFocus reports whether fe, the first focus the announcer's queue
// gives after entering a tab, is the element NVDA last saw focused in its
// browse mode document, whose focus event NVDA ignores (event_gainFocus);
// after it, no focus is.
func enteredFocus(a *announcer, fe *preset.FocusedElement) bool {
	st := a.nvda
	if st == nil || st.enterFocus == 0 {
		return false
	}
	id := st.enterFocus
	st.enterFocus = 0
	return fe.NodeID == id && modeOf(st) == action.NVDAModeBrowse
}
