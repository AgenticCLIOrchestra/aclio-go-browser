package session

import (
	"strings"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// NVDA gives an editable top document no browse mode. Chrome's document is
// NVDAObjects.IAccessible.chromium.Document, whose treeInterceptorClass
// raises when the document has the EDITABLE state (vBufUnavailableStates),
// and ia2Web.Document's shouldCreateTreeInterceptor needs the READONLY
// state, which Chromium withholds from a richly editable node
// (ax_platform_node_win.cc: STATE_SYSTEM_READONLY by default only when it
// isn't kRichlyEditable and ShouldHaveReadonlyStateByDefault). Chrome makes
// the root web area editable under designMode="on" (CDP's "editable"
// property on it: richtext). A <body contenteditable> doesn't: the body is
// the editor, an element of a read-only root web area, which gets its browse
// mode as any page (checked in Chrome through CDP).
//
// On such a page loading, with no tree interceptor:
//   - No browse mode sound and no say all: NVDA speaks the focused document
//     as focus (getObjectSpeech: its name, the title, "document",
//     "editable", then the line at its caret, or its first line) and stays
//     in focus mode. Nothing reports pass-through for an object outside a
//     tree interceptor, so no sound plays either way, and the mode NVDA
//     last reported (reportPassThrough.last) is the one the next document
//     is compared with.
//   - Keys reach the page, as a rich text editor's do (editing.go): NVDA's
//     focus is the editable document (Ia2Web's Editor).
//   - NVDA+Space finds nothing to create (script_toggleVirtualBufferPassThrough:
//     no object from the focus up offers a treeInterceptorClass under
//     designMode, where everything is editable) and does nothing, the key
//     not reaching the page. NVDA+F7 and the Find commands are browse mode's
//     scripts, which no document has here: unbound, they reach the page as
//     any key.
//
// A frame's document is part of the top document's browse mode document
// (ChromeVBuf.__contains__), editable or not, as before. VoiceOver isn't
// affected: its focus and cursor stay the page's (voFocused).

// editableRootWebArea reports whether the active tab's root web area is
// editable to Chromium (CDP's "editable" property on it), with its
// backendDOMNodeId.
func editableRootWebArea(a *announcer) (int, bool) {
	n, ok := rootWebAreaNode(a)
	if !ok {
		return 0, false
	}
	return n.BackendNodeID, axEditable(n)
}

// rootWebAreaNode is the active tab's root web area as CDP gives it.
func rootWebAreaNode(a *announcer) (cdpAXNode, bool) {
	if a.cdp == nil {
		return cdpAXNode{}, false
	}
	var doc struct {
		Root struct {
			BackendNodeID int `json:"backendNodeId"`
		} `json:"root"`
	}
	if cdpSend(a.cdp, "DOM.getDocument", map[string]any{"depth": 0}, &doc) != nil || doc.Root.BackendNodeID == 0 {
		return cdpAXNode{}, false
	}
	var tree struct {
		Nodes []cdpAXNode `json:"nodes"`
	}
	if cdpSend(a.cdp, "Accessibility.getPartialAXTree", map[string]any{"backendNodeId": doc.Root.BackendNodeID, "fetchRelatives": false}, &tree) != nil {
		return cdpAXNode{}, false
	}
	for _, n := range tree.Nodes {
		if n.ParentID == "" {
			return n, true
		}
	}
	return cdpAXNode{}, false
}

// editableDocFocus is the editable root web area with backendDOMNodeId root
// and the page's title as NVDA's focus object: a document, editable, with
// text (blank when "") read as the rich text editor's.
func editableDocFocus(root int, title, text string) *preset.FocusedElement {
	role := "document"
	fe := &preset.FocusedElement{Role: &role, Name: &title, Value: &text, NodeID: root, ChromeRole: "RootWebArea", Caret: &preset.FieldCaret{Rich: true}}
	fe.Editable = true
	return fe
}

// docHeld reports whether NVDA's focus is the editable top document
// (enterNoDoc), the page having no focused element.
func docHeld(a *announcer) bool {
	return a.nvdaDoc != nil && a.last == a.nvdaDoc
}

// enterNoDoc is a page loading whose root web area is editable: NVDA, in
// browse, focus or native selection mode, creates no browse mode document,
// so it is in focus mode, silently. With no element focused, the document
// is NVDA's focus, spoken as such.
func enterNoDoc(a *announcer, st *nvdaState) {
	st.noDocWas = docMode(st)
	st.noDoc = true
	st.mode, st.auto, st.native = action.NVDAModeFocus, false, false
	st.stack, st.sel, st.format = nil, nil, formatCache{}
	if a.last != nil {
		return // the page focused an element: its focus was spoken
	}
	if fe := noDocFocus(a); fe != nil {
		holdDoc(a, fe, true)
	}
}

// holdDoc makes fe, the editable document, NVDA's focus, as NVDA alone has
// it (VoiceOver's focus stays the page's: none), speaking it with say: its
// properties, then its line at the caret.
func holdDoc(a *announcer, fe *preset.FocusedElement, say bool) {
	if say {
		sayFocusNVDA(a, fe)
	}
	if a.voFor == nil || a.voFor != a.last {
		a.voLast = a.last
	}
	a.voFor, a.last, a.nvdaDoc = fe, fe, fe
	if say {
		richFocusLine(a, fe)
	} else {
		a.nvda.edit = newRichEdit(fe.NodeID)
	}
	initAutoSelect(a)
}

// leaveNoDoc forgets the editable document as another one comes: NVDA is
// back in the mode it last reported, silently (the next document's own mode
// is reported against it).
func leaveNoDoc(a *announcer, st *nvdaState) {
	if a != nil && a.nvdaDoc != nil {
		if a.last == a.nvdaDoc {
			a.last = nil
		}
		a.nvdaDoc = nil
	}
	if !st.noDoc {
		return
	}
	st.noDoc = false
	m := st.noDocWas
	if m != action.NVDAModeBrowse && m != action.NVDAModeFocus {
		return
	}
	switch {
	case modeOf(st) == action.NVDAModeFocus:
		st.mode, st.auto = m, false
	case st.before == action.NVDAModeFocus:
		st.before, st.auto = m, false // asleep, reviewing, …: the mode NVDA goes back to
	case st.before == action.NVDAModeReview && st.reviewBase == action.NVDAModeFocus:
		st.reviewBase, st.auto = m, false // asleep, … over review mode
	}
}

// noDocFocus is the editable top document as NVDA's focus object now (the
// page's focus lost on it: focusLostNVDA), nil when the root web area
// isn't editable.
func noDocFocus(a *announcer) *preset.FocusedElement {
	root, ok := editableRootWebArea(a)
	if !ok {
		return nil
	}
	var doc struct {
		Title string `json:"title"`
		Text  string `json:"text"`
	}
	if err := evalValue(a, `({ title: document.title, text: document.body ? document.body.innerText : "" })`, &doc); err != nil {
		return nil
	}
	return editableDocFocus(root, strings.TrimSpace(doc.Title), strings.TrimSpace(doc.Text))
}

// enterTabNoDoc is entering a tab NVDA has been in whose top document is
// editable (tabdoc.go): still no browse mode document, so NVDA is in focus
// mode, with no sound (was, the mode it last reported, stays the one the
// next document is compared with), and speaks the document as focus when
// the page's focus is on it.
func enterTabNoDoc(a *announcer, st *nvdaState, was action.NVDAMode) {
	st.noDoc, st.noDocWas = true, was
	switch modeOf(st) {
	case action.NVDAModeBrowse, action.NVDAModeFocus:
		st.mode, st.auto = action.NVDAModeFocus, false
	default:
		if docMode(st) != "" {
			setDocMode(st, action.NVDAModeFocus)
			st.auto = false
		}
		return // asleep, reviewing, input help, a key passing through: nothing said
	}
	var where string
	_ = evalValue(a, `(() => { const e = document.activeElement; return !e || e === document.body || e === document.documentElement ? 'document' : 'element'; })()`, &where)
	if where != "document" {
		return // the element's focus event, still to come, speaks it
	}
	if fe := noDocFocus(a); fe != nil {
		holdDoc(a, fe, true)
	}
}
