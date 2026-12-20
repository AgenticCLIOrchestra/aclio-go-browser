package session

import (
	"slices"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// NVDA+Control+Space (globalCommands' moveToParentTreeInterceptor) moves
// focus out of an embedded object or application into the document around
// it: from the focus, NVDA climbs to the first ancestor in another browse
// mode document and focuses that document's root. In Chrome the page is
// one browse mode document, frames included, but an application, a dialog
// (role application, dialog or alertdialog) or an embedded object is
// outside it (browseMode's APPLICATION_ROLES, gecko_ia2's embedded apps),
// and so is a role="document" in an application, a document of its own
// (see docOf): with focus in one, NVDA focuses the page's document and
// speaks it as focus coming back ("<title> document" and the cursor's line
// in browse mode, the document's text in focus mode: doctext.go).
// Anywhere else there is no document around the page's, so nothing happens.

// embeddedAppRoles are the roles whose element is outside the page's browse
// mode document.
var embeddedAppRoles = []string{"application", "dialog", "alertdialog"}

// inEmbeddedApp reports whether focused element fe is in (or is) an
// application, dialog or embedded object.
func inEmbeddedApp(fe *preset.FocusedElement) bool {
	if fe == nil || fe.Ignored {
		return false
	}
	if fe.Role != nil && slices.Contains(embeddedAppRoles, *fe.Role) {
		return true
	}
	if fe.ChromeRole == "EmbeddedObject" || fe.ChromeRole == "PluginObject" { // <embed>, <object>
		return true
	}
	for _, c := range fe.Context {
		if slices.Contains(embeddedAppRoles, c.Role) {
			return true
		}
	}
	return false
}

// docLevel is one object on the way from the page's root down to the
// focus, as NVDA's tree interceptors see it: its role ("embeddedObject" for
// an <embed> or <object>) and whether Chromium has it editable.
type docLevel struct {
	role     string
	editable bool
	disabled bool // aria-disabled: Chromium gives it UNAVAILABLE, not READONLY
}

// isDocumentRole reports whether role is one Chromium maps to
// ROLE_SYSTEM_DOCUMENT (document, graphics-document), which NVDA's Document
// overlay takes.
func isDocumentRole(role string) bool {
	return role == "document" || role == "graphics-document"
}

// saveInnerMode remembers the mode of the inner document focus is leaving
// (st.innerDoc): each NVDA tree interceptor keeps its own passThrough.
func saveInnerMode(st *nvdaState) {
	if st.innerDoc == 0 {
		return
	}
	if m := modeOf(st); m == action.NVDAModeBrowse || m == action.NVDAModeFocus {
		if st.innerModes == nil {
			st.innerModes = map[int]action.NVDAMode{}
		}
		st.innerModes[st.innerDoc] = m
	}
}

// sameInnerDoc reports whether focus moving from prev to fe stays in one
// inner document, judged from the objects around them (role and name down
// to the document), so no accessibility tree is needed.
func sameInnerDoc(prev, fe *preset.FocusedElement, inner bool) bool {
	if prev.Ignored || fe.Ignored {
		return false
	}
	pc, fc := focusChain(prev), focusChain(fe)
	pr, pin := docOf(pc, false, inner)
	fr, fin := docOf(fc, false, inner)
	if !pin || !fin || pr < 0 || pr != fr || !isDocumentRole(pc[pr].role) {
		return false
	}
	for i := 0; i <= pr; i++ {
		x, y := focusItem(prev, i), focusItem(fe, i)
		if x.Role != y.Role || x.Name != y.Name {
			return false
		}
	}
	return true
}

// docOf follows NVDA's browse mode documents down chain, the objects from
// below the page's root to the focus (outermost first, the focus last).
// The page's document holds everything but what is in an application, a
// dialog or an embedded object (browseMode's _isNVDAObjectInApplication,
// ChromeVBuf.__contains__). A dialog in a document has a document of its
// own, a dialog in an application none (WebDialog's
// shouldCreateTreeInterceptor: only when its parent has one). A
// role="document" in an application has one, with innerDocs
// (enableOnPageLoad, without which treeInterceptorHandler.update creates
// none): ia2Web's findExtraOverlayClasses makes Chromium's
// ROLE_SYSTEM_DOCUMENT (an article aside) a Document, whose
// shouldCreateTreeInterceptor wants READONLY, which Chromium sets on a
// document unless it is richly editable (ShouldHaveReadonlyStateByDefault),
// and chromium.Document builds no buffer for an editable one; in a document
// already, it is part of that one. It returns the index in chain of the
// root of the document the focus is in (-1: the page's), and in false when
// the focus is in none (root is then the document around it). With
// forceApp, NVDA+Space made one where there was none: the root is the
// innermost application, dialog or document past the last document
// (toggleVirtualBufferPassThrough's nearest object offering one).
func docOf(chain []docLevel, forceApp, innerDocs bool) (root int, in bool) {
	root, in = -1, true
	force := -1
	for i, l := range chain {
		switch {
		case l.role == "application":
			in, force = false, i
		case l.role == "embeddedObject":
			in = false
		case l.role == "dialog" || l.role == "alertdialog":
			if in {
				root = i
			} else {
				force = i
			}
		case isDocumentRole(l.role) && !l.editable && !l.disabled && !in:
			if innerDocs {
				root, in = i, true
			} else {
				force = i
			}
		}
	}
	if !in && forceApp && force >= 0 {
		return force, true
	}
	return root, in
}

// focusChain is fe's ancestors (its context) and fe, outermost first, as
// docOf takes them.
func focusChain(fe *preset.FocusedElement) []docLevel {
	chain := make([]docLevel, 0, len(fe.Context)+1)
	for _, c := range fe.Context {
		chain = append(chain, docLevel{role: c.Role, editable: c.State.Editable, disabled: c.State.Disabled})
	}
	role := ""
	if fe.Role != nil {
		role = *fe.Role
	}
	return append(chain, docLevel{role: role, editable: fe.Editable, disabled: fe.AXState.Disabled})
}

// focusItem is fe's context item at i, fe itself at len(fe.Context).
func focusItem(fe *preset.FocusedElement, i int) preset.ContextItem {
	if i < len(fe.Context) {
		return fe.Context[i]
	}
	item := preset.ContextItem{State: fe.AXState}
	if fe.Role != nil {
		item.Role = *fe.Role
	}
	if fe.Name != nil {
		item.Name = *fe.Name
	}
	return item
}

// innermostApp is where fe is among NVDA's browse mode documents (docOf;
// innerDocs: a role="document" in an application has one): "application"
// in none (in an application, or a dialog in one), else the role of the
// root of the document of its own it is in ("dialog", "alertdialog",
// "document") and that root, or "" in the page's.
func innermostApp(fe *preset.FocusedElement, innerDocs bool) (string, preset.ContextItem) {
	if fe == nil || fe.Ignored {
		return "", preset.ContextItem{}
	}
	chain := focusChain(fe)
	root, in := docOf(chain, false, innerDocs)
	switch {
	case !in:
		return "application", preset.ContextItem{}
	case root < 0:
		return "", preset.ContextItem{}
	}
	return chain[root].role, focusItem(fe, root)
}

// innerDocs reports whether a role="document" in an application has a
// browse mode document of its own under st's settings (enableOnPageLoad).
func innerDocs(st *nvdaState) bool {
	return nvdaSettingsOf(st).EnableOnPageLoad
}

// appFocus updates NVDA's state as focus moves to fe, for an application:
// focus in one, or in a dialog in one, has no browse mode document unless
// NVDA+Space made one (appBrowse), so NVDA passes every key to the page,
// as in focus mode, with no mode sound (nothing reports pass-through for
// an object outside a tree interceptor). A role="document" in it has one
// again (see docOf, innerDocFocus). Leaving it, NVDA is back in the mode it
// was in, silently. It reports whether fe is in such an application.
func appFocus(st *nvdaState, fe *preset.FocusedElement) bool {
	role, _ := innermostApp(fe, innerDocs(st))
	if !isDocumentRole(role) {
		if st.innerDoc != 0 {
			// Out of a role="document"'s own document: the page's own
			// tree interceptor has its mode back (reported by the caller
			// when focus lands in the page, see leftInner).
			saveInnerMode(st)
			st.innerLeft, st.leftInner = modeOf(st), true
			if m := st.pageMode; m == action.NVDAModeBrowse || m == action.NVDAModeFocus {
				st.mode, st.auto = m, st.pageAuto
			}
		}
		st.innerDoc = 0
	}
	in := role == "application"
	switch {
	case in && !st.inApp:
		st.inApp, st.appBrowse = true, false
		st.appModeBefore, st.appAutoBefore = modeOf(st), st.auto
		st.mode, st.auto = action.NVDAModeFocus, true
	case !in && st.inApp:
		leaveApp(st)
	}
	return in && !st.appBrowse
}

// inAppNoDoc reports whether focus is in an application with no browse mode
// document (NVDA+Space didn't make one): the focus has no tree interceptor,
// so NVDA runs none of browse mode's scripts or events there (scriptHandler
// finds them only through focus.treeInterceptor), and every key, Escape
// included, reaches the page.
func inAppNoDoc(st *nvdaState) bool {
	return st.inApp && !st.appBrowse
}

// leaveApp puts NVDA back in the mode it was in before focus went into an
// application, silently.
func leaveApp(st *nvdaState) {
	if !st.inApp {
		return
	}
	st.inApp, st.appBrowse = false, false
	if m := st.appModeBefore; m == action.NVDAModeBrowse || m == action.NVDAModeFocus {
		st.mode, st.auto = m, st.appAutoBefore
	}
}

// blurJS takes focus off the focused element, as focusing the document does.
const blurJS = `() => { const el = document.activeElement; if (el && el !== document.body) el.blur(); }`

// exitEmbedded moves focus from an embedded application to the page's
// document (NVDA+Control+Space), and returns what to report back.
func exitEmbedded(a *announcer) (string, error) {
	if a.cdp == nil || !inEmbeddedApp(a.last) {
		return "NVDA found no document around this one to move to: nothing happened, and the key didn't reach the page.", nil
	}
	if _, err := a.page.Evaluate(blurJS); err != nil {
		return "", err
	}
	a.last = nil // the document has focus now
	leaveApp(a.nvda)
	inner := a.nvda.innerDoc != 0
	saveInnerMode(a.nvda)
	a.nvda.innerDoc = 0
	left := modeOf(a.nvda)
	if inner {
		// The page's tree interceptor has its own passThrough back.
		if m := a.nvda.pageMode; m == action.NVDAModeBrowse || m == action.NVDAModeFocus {
			a.nvda.mode, a.nvda.auto = m, a.nvda.pageAuto
		}
	}
	buf, err := vbufFor(a)
	if err != nil {
		return "", err
	}
	returnToDocument(a, buf)
	if inner {
		reportPassThrough(a, a.nvda, left, modeOf(a.nvda))
		return "NVDA moved focus out of the document in the application, which has its own browse mode document, to the page's document.", nil
	}
	if a.nvda.leftInner {
		// Focus left the inner document earlier (into this application):
		// the page's tree interceptor gaining focus reports its mode now.
		a.nvda.leftInner = false
		reportPassThrough(a, a.nvda, a.nvda.innerLeft, modeOf(a.nvda))
	}
	return "NVDA moved focus out of the application or dialog to the page's document.", nil
}

// innerDocFocus is focus moving to fe from outside it into the browse mode
// document of a role="document" in an application (see docOf: the Gmail or
// Slack message pane), which api.setFocusObject's
// treeInterceptorHandler.update creates rooted at that document, and whose
// event_treeInterceptor_gainFocus (browseMode) runs. The first time, as for
// a page load (docFirstGainFocus): the fake gainFocus speaks the focus
// (nothing when it is the document itself), then browse mode with its sound
// (unless it was the mode NVDA last reported), the document's name and
// states and a say all from the focus (autoSayAllOnPageLoad), or the
// document as an object and the cursor's line. On a field NVDA switches to
// focus mode instead. Coming back later from outside, NVDA speaks the
// document as an object and the line at its cursor, then the mode's sound,
// then the focus. It reports false when fe isn't entering such a document,
// to be handled as any focus.
func innerDocFocus(a *announcer, fe *preset.FocusedElement, say, sayVO func(*announcer, *preset.FocusedElement)) bool {
	st := a.nvda
	if a.cdp == nil || st == nil {
		return false
	}
	switch modeOf(st) {
	case action.NVDAModeFocus, action.NVDAModeBrowse, action.NVDAModeNativeSelection:
	default:
		return false
	}
	if !modeAllowed(st, action.NVDAModeBrowse) {
		return false
	}
	role, d := innermostApp(fe, innerDocs(st))
	if !isDocumentRole(role) {
		return false
	}
	if st.innerDoc != 0 && a.last != nil && sameInnerDoc(a.last, fe, innerDocs(st)) {
		return false // still in the document: no buffer needed to know
	}
	if st.innerDoc == 0 {
		st.pageMode, st.pageAuto = modeOf(st), st.auto // the page's passThrough, kept for its return
	}
	prev := st.docRoot
	buf, err := vbufFor(a)
	if err != nil || buf.root < 0 {
		return false
	}
	rootNode := buf.nodes[buf.root].ax
	if rootNode.Role == nil || !isDocumentRole(rootNode.Role.Value) || (st.docRoot == prev && st.innerDoc == st.docRoot) {
		return false
	}
	if st.innerDoc != st.docRoot {
		saveInnerMode(st) // the document left keeps its mode
	}
	st.innerDoc = st.docRoot
	seen := st.innerDocsFocused[st.docRoot]
	if st.innerDocsFocused == nil {
		st.innerDocsFocused = map[int]bool{}
	}
	st.innerDocsFocused[st.docRoot] = true
	isRoot := rootNode.BackendNodeID != 0 && (rootNode.BackendNodeID == nvdaNodeID(fe) || rootNode.BackendNodeID == fe.NodeID)
	root := &preset.FocusedElement{Role: &d.Role, Name: &d.Name, Description: &d.Description, AXState: d.State}
	if isRoot {
		r := *fe
		r.Context, r.ActiveDescendant = nil, nil
		root = &r
	}
	set := nvdaSettingsOf(st)
	pass := set.AutoPassThroughOnFocusChange && preset.NVDAShouldPassThrough(fe)
	if !seen {
		was := a.last
		a.last = fe
		docFirstGainFocus(a, st, root, func() {
			a.last = was
			defer func() { a.last = fe }()
			switch {
			case pass:
				say(a, fe) // in focus mode
			case isRoot:
				// The document itself: browse mode's gainFocus says nothing.
			default:
				if sayVO != nil {
					sayVO(a, fe) // VoiceOver hears it whatever NVDA's mode
				}
				if !browseFocus(a, fe) {
					sayFocusNVDA(a, fe)
				}
			}
		})
		a.last = was
		return true
	}
	// The document's own mode (its tree interceptor's passThrough): browse
	// unless NVDA+Space left it in focus mode, whatever the focus is on.
	m := action.NVDAModeBrowse
	if sm, ok := st.innerModes[st.docRoot]; ok {
		m = sm
	}
	old := modeOf(st)
	if m == action.NVDAModeFocus {
		st.mode, st.auto = action.NVDAModeFocus, false
	} else if old == action.NVDAModeFocus {
		st.mode, st.auto = action.NVDAModeBrowse, false
	}
	if m != action.NVDAModeFocus { // a document left in focus mode says only the focus
		sayNVDA(a, preset.AnnounceNVDA(localeOf(a), settingsOf(a), root, nil)...)
		if st.line >= 0 && st.line < len(buf.lines) {
			speakLine(a, buf, st.line)
		}
	}
	reportPassThrough(a, st, old, modeOf(st))
	switch {
	case modeOf(st) == action.NVDAModeFocus:
		say(a, fe)
	case pass:
		// The field's own gainFocus: the field, then the mode.
		report := switchModeOnFocus(a, st, action.NVDAModeFocus, true)
		say(a, fe)
		report()
	case !isRoot:
		if sayVO != nil {
			sayVO(a, fe) // VoiceOver hears it whatever NVDA's mode
		}
		if !browseFocus(a, fe) {
			sayFocusNVDA(a, fe)
		}
	}
	return true
}
