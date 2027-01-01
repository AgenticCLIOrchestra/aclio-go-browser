package session

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/nvdalocale"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// NVDA's Elements List (NVDA+F7; browseMode's ElementsListDialog): a dialog
// of NVDA's own, in any mode with a document (the script ignores pass
// through), listing the document's links, headings, form fields, buttons or
// landmarks. Its controls, in tab order: the "Type:" radio buttons, the tree
// of elements (headings nested by level, the others by containment), the
// "Filter by:" field, and the Activate, Move to and Cancel buttons. Focus
// starts in the tree, on the element at or before the cursor. Keys go to the
// dialog while it is open, not the page, and NVDA speaks its controls as it
// speaks any object (preset.AnnounceNVDA). VoiceOver hears nothing of it.

// elementTypes are the dialog's element types, in its order, with their
// radio button labels (an "&" before the access key) and the quick
// navigation key finding the same elements.
var elementTypes = []struct{ kind, label, quick string }{
	{"link", "Lin&ks", "k"},
	{"heading", "&Headings", "h"},
	{"formField", "&Form fields", "f"},
	{"button", "&Buttons", "b"},
	{"landmark", "Lan&dmarks", "d"},
}

// The dialog's controls.
type listControl int

const (
	ctlRadio listControl = iota
	ctlTree
	ctlFilter
	ctlActivate
	ctlMove
	ctlCancel
)

// listElement is one element of the chosen type: its buffer node, its parent
// element (-1 at the root) and its label.
type listElement struct {
	node, parent int
	label        string
}

// elementsList is the open dialog.
type elementsList struct {
	kind     int // the chosen type, an elementTypes index
	elements []listElement
	initial  int // the element at or before the cursor, -1 for none
	filter   []rune
	shown    []int        // the elements in the tree (matching the filter), in order
	treeUp   map[int]int  // each shown element's parent in the tree (-1: the root)
	expanded map[int]bool // shown elements whose children are shown
	selected int          // the selected element, -1 when the tree is empty
	focus    listControl
	search   string                 // the tree's type-ahead search
	last     *preset.FocusedElement // the control NVDA spoke last
}

// stripAccel is label without its access key marker, and the access key
// (lower case; 0 for none).
func stripAccel(label string) (string, rune) {
	i := strings.Index(label, "&")
	if i < 0 || i+1 >= len(label) {
		return label, 0
	}
	r, _ := utf8.DecodeRuneInString(label[i+1:])
	return label[:i] + label[i+1:], unicode.ToLower(r)
}

// accelOf is the access key shortcut NVDA reads for a control labelled
// label ("Alt+K"), "" for none.
func accelOf(label string) *string {
	_, r := stripAccel(label)
	if r == 0 {
		return nil
	}
	s := "Alt+" + string(unicode.ToUpper(r))
	return &s
}

// openElementsList opens the dialog on buf (NVDA+F7), with the type chosen
// last time an element was activated or moved to.
func openElementsList(a *announcer, buf *vbuf) {
	st := a.nvda
	d := &elementsList{kind: st.elementsType, focus: ctlTree}
	st.dialog = d
	initElementType(a, buf, d)
	sayControl(a, d)
}

// initElementType gathers d's elements of its type (initElementType):
// each with its parent, the element at or before the cursor as the initial
// one, and the filter cleared.
func initElementType(a *announcer, buf *vbuf, d *elementsList) {
	st := a.nvda
	et := elementTypes[d.kind]
	d.elements, d.initial = nil, -1
	var parents []int // indexes into d.elements
	for _, n := range buf.order {
		if !quickNavMatch(buf, n, quickNavKeys[et.quick]) {
			continue
		}
		parent := -1
		for len(parents) > 0 {
			p := parents[len(parents)-1]
			if elementIsChild(buf, et.kind, n, d.elements[p].node) {
				parent = p
				break
			}
			parents = parents[:len(parents)-1]
		}
		f := buf.nodes[n].field
		d.elements = append(d.elements, listElement{node: n, parent: parent,
			label: preset.NVDAElementsListLabel(localeOf(a), settingsOf(a), et.kind, f, f.Content)})
		if !afterCursor(buf, st, n) {
			d.initial = len(d.elements) - 1
		}
		parents = append(parents, len(d.elements)-1)
	}
	d.filter = nil
	applyFilter(d, true)
}

// elementIsChild reports whether element node n is a child of element node
// p: a heading of a deeper level, anything else inside it.
func elementIsChild(buf *vbuf, kind string, n, p int) bool {
	if kind == "heading" {
		nl, pl := buf.nodes[n].field.Level, buf.nodes[p].field.Level
		return nl != nil && pl != nil && *nl > *pl
	}
	return buf.isInside(n, p)
}

// afterCursor reports whether node n starts after the reading cursor.
func afterCursor(buf *vbuf, st *nvdaState, n int) bool {
	l, ok := buf.lineOf[n]
	if !ok {
		return true
	}
	if l != st.line {
		return l > st.line
	}
	return segOffset(buf, l, n) > st.offset
}

// applyFilter fills the tree with d's elements whose label contains the
// filter text, ignoring case (filter): each under its parent when that is
// shown too, all expanded; selected stays on the element selected (a new
// type: the initial element) when shown, else the first.
func applyFilter(d *elementsList, newType bool) {
	want := d.initial
	if !newType {
		want = d.selected
	}
	text := strings.ToLower(string(d.filter))
	d.shown, d.treeUp, d.expanded, d.selected = nil, map[int]int{}, map[int]bool{}, -1
	in := map[int]bool{}
	for i, e := range d.elements {
		if text != "" && !strings.Contains(strings.ToLower(e.label), text) {
			continue
		}
		d.shown = append(d.shown, i)
		in[i] = true
		d.treeUp[i] = -1
		if e.parent >= 0 && in[e.parent] {
			d.treeUp[i] = e.parent
		}
		d.expanded[i] = true
		if i == want {
			d.selected = i
		}
	}
	if d.selected < 0 && len(d.shown) > 0 {
		d.selected = d.shown[0]
	}
}

// visible are the tree's elements a user reaches, in order: the shown
// ones whose ancestors are all expanded.
func visible(d *elementsList) []int {
	var out []int
	for _, i := range d.shown {
		ok := true
		for p := d.treeUp[i]; p >= 0; p = d.treeUp[p] {
			if !d.expanded[p] {
				ok = false
				break
			}
		}
		if ok {
			out = append(out, i)
		}
	}
	return out
}

// hasChildren reports whether shown element i has children in the tree.
func hasChildren(d *elementsList, i int) bool {
	for _, j := range d.shown {
		if d.treeUp[j] == i {
			return true
		}
	}
	return false
}

// canActivate reports whether d's Activate button is enabled: links and
// buttons, with something in the tree. canMove: anything in the tree.
func canActivate(d *elementsList) bool {
	k := elementTypes[d.kind].kind
	return (k == "link" || k == "button") && len(d.shown) > 0
}

func canMove(d *elementsList) bool { return len(d.shown) > 0 }

// controlElement is d's focused control as NVDA sees it, in loc.
func controlElement(loc *nvdalocale.Locale, d *elementsList) *preset.FocusedElement {
	str := func(s string) *string { return &s }
	num := func(n int) *int { return &n }
	dialog := []preset.ContextItem{{Role: "dialog", Name: nvdalocale.T(loc, "", "Elements List")}}
	switch d.focus {
	case ctlRadio:
		label := nvdalocale.T(loc, "", elementTypes[d.kind].label)
		name, _ := stripAccel(label)
		fe := &preset.FocusedElement{Role: str("radio"), Name: str(name), NodeID: 100 + d.kind,
			PosInSet: num(d.kind + 1), SetSize: num(len(elementTypes)),
			NVDAPosInSet: d.kind + 1, NVDASetSize: len(elementTypes),
			Context: append(dialog, preset.ContextItem{Role: "group", Name: nvdalocale.T(loc, "", "Type:")})}
		fe.Checked, fe.KeyShortcuts = str("true"), accelOf(label)
		return fe
	case ctlTree:
		if d.selected < 0 {
			return &preset.FocusedElement{Role: str("tree"), NodeID: 200, Context: dialog}
		}
		i := d.selected
		level, pos, size := 1, 0, 0
		for p := d.treeUp[i]; p >= 0; p = d.treeUp[p] {
			level++
		}
		for _, j := range d.shown {
			if d.treeUp[j] == d.treeUp[i] {
				size++
				if j <= i {
					pos++
				}
			}
		}
		fe := &preset.FocusedElement{Role: str("treeitem"), Name: str(d.elements[i].label), NodeID: 1000 + i,
			PosInSet: num(pos), SetSize: num(size), NVDAPosInSet: pos, NVDASetSize: size,
			Context: append(dialog, preset.ContextItem{Role: "tree"})}
		fe.Level = num(level)
		if hasChildren(d, i) {
			x := d.expanded[i]
			fe.Expanded = &x
		}
		return fe
	case ctlFilter:
		label := nvdalocale.T(loc, "", "Filter b&y:")
		name, _ := stripAccel(label)
		fe := &preset.FocusedElement{Role: str("textbox"), Name: str(name), Value: str(string(d.filter)), NodeID: 300, Context: dialog}
		fe.KeyShortcuts = accelOf(label)
		return fe
	case ctlActivate:
		return &preset.FocusedElement{Role: str("button"), Name: str(nvdalocale.T(loc, "", "Activate")), NodeID: 301, Context: dialog}
	case ctlMove:
		label := nvdalocale.T(loc, "", "&Move to")
		name, _ := stripAccel(label)
		fe := &preset.FocusedElement{Role: str("button"), Name: str(name), NodeID: 302, Context: dialog}
		fe.KeyShortcuts = accelOf(label)
		return fe
	}
	return &preset.FocusedElement{Role: str("button"), Name: str(nvdalocale.T(loc, "", "Cancel")), NodeID: 303, Context: dialog}
}

// sayControl says d's focused control, as NVDA speaks a focus change (or
// what changed in it) since the control it spoke last.
func sayControl(a *announcer, d *elementsList) {
	cur := controlElement(localeOf(a), d)
	// NVDA's last tree level (oldTreeLevel) is kept across all its speech.
	cur.TrackTreeLevel, cur.LastTreeLevel = true, a.nvda.treeLevel
	sayNVDA(a, preset.AnnounceNVDA(localeOf(a), settingsOf(a), cur, d.last)...)
	if d.last == nil || d.last.NodeID != cur.NodeID {
		a.nvda.treeLevel = preset.NVDATreeLevelAfter(settingsOf(a), cur, a.nvda.treeLevel)
	}
	d.last = cur
}

// tabOrder is d's controls focus can reach, in order: disabled buttons
// can't take focus.
func tabOrder(d *elementsList) []listControl {
	out := []listControl{ctlRadio, ctlTree, ctlFilter}
	if canActivate(d) {
		out = append(out, ctlActivate)
	}
	if canMove(d) {
		out = append(out, ctlMove)
	}
	return append(out, ctlCancel)
}

// elementsListKey handles key k while the dialog is open, and returns what
// to report back.
func elementsListKey(a *announcer, buf *vbuf, k key) string {
	st := a.nvda
	d := st.dialog
	burst := st.typingBurst
	switch {
	case k.base == "Escape" && !k.ctrl && !k.alt && !k.nvda, k.altF4():
		// Alt+F4 closes the dialog as its wx.ID_CANCEL button does
		// (browseMode.ElementsListDialog; wxDialog's close handler).
		return closeElementsList(a, buf, d, ctlCancel)
	case windowReportCommand(k) != reportNone:
		// NVDA's report commands, at the focused control (see nvdawindow.go).
		return nvdaWindowReport(a, elementsListWindow(localeOf(a), d), windowReportCommand(k), st.repeats)
	case k.nvda || k.meta:
		return "NVDA's Elements List is open: that command isn't simulated there, and the key didn't reach the page."
	case k.alt && !k.ctrl && singleChar(k):
		r, _ := utf8.DecodeRuneInString(strings.ToLower(k.base))
		for i, et := range elementTypes {
			if _, acc := stripAccel(nvdalocale.T(localeOf(a), "", et.label)); acc == r {
				d.focus = ctlRadio
				if d.kind != i {
					d.kind = i
					initElementType(a, buf, d)
				}
				sayControl(a, d)
				return "NVDA's Elements List: chose that element type."
			}
		}
		if _, acc := stripAccel(nvdalocale.T(localeOf(a), "", "Filter b&y:")); acc == r {
			d.focus = ctlFilter
			sayControl(a, d)
			return "NVDA's Elements List: focus is in the filter field; type to filter."
		}
		if _, acc := stripAccel(nvdalocale.T(localeOf(a), "", "&Move to")); acc == r && canMove(d) {
			return closeElementsList(a, buf, d, ctlMove)
		}
		return "NVDA's Elements List: no control has that access key."
	case k.base == "Tab" && !k.ctrl && !k.alt:
		order := tabOrder(d)
		i := 0
		for j, c := range order {
			if c == d.focus {
				i = j
			}
		}
		if k.shift {
			i = (i - 1 + len(order)) % len(order)
		} else {
			i = (i + 1) % len(order)
		}
		d.focus = order[i]
		if d.focus == ctlTree {
			d.search = ""
		}
		sayControl(a, d)
		return "NVDA's Elements List: focus moved to the next control."
	case k.base == "Enter" && !k.ctrl && !k.alt:
		switch d.focus {
		case ctlActivate, ctlMove, ctlCancel:
			return closeElementsList(a, buf, d, d.focus)
		}
		if canActivate(d) {
			return closeElementsList(a, buf, d, ctlActivate)
		}
		k := elementTypes[d.kind].kind
		if canMove(d) && k != "link" && k != "button" {
			return closeElementsList(a, buf, d, ctlMove)
		}
		return "NVDA's Elements List: nothing to activate or move to (the default button is unavailable)."
	case k.base == "Space" && (d.focus == ctlActivate || d.focus == ctlMove || d.focus == ctlCancel):
		return closeElementsList(a, buf, d, d.focus)
	}
	switch d.focus {
	case ctlRadio:
		next := map[string]int{"ArrowDown": 1, "ArrowRight": 1, "ArrowUp": -1, "ArrowLeft": -1}
		if step, ok := next[k.base]; ok && k.plain() {
			d.kind = (d.kind + step + len(elementTypes)) % len(elementTypes)
			initElementType(a, buf, d)
			sayControl(a, d)
			return "NVDA's Elements List: chose another element type; the tree lists those now."
		}
	case ctlTree:
		return treeKey(a, d, k, burst)
	case ctlFilter:
		return filterKey(a, d, k)
	}
	return "NVDA's Elements List: that key does nothing here, and it didn't reach the page."
}

// treeKey handles k in the tree: the arrows, Home and End move the
// selection (ArrowLeft / ArrowRight collapse / expand, or go to the parent /
// first child), and typing searches the labels (onTreeChar): the letters
// typed together, or the same letter again for the next match.
func treeKey(a *announcer, d *elementsList, k key, burst bool) string {
	vis := visible(d)
	at := -1
	for j, i := range vis {
		if i == d.selected {
			at = j
		}
	}
	move := func(j int) string {
		if len(vis) == 0 {
			return "NVDA's Elements List: the tree is empty."
		}
		d.selected = vis[max(0, min(j, len(vis)-1))]
		sayControl(a, d)
		return "NVDA's Elements List: selected another element."
	}
	if !k.plain() && !(k.shift && singleChar(k)) {
		return "NVDA's Elements List: that key does nothing in the tree."
	}
	switch k.base {
	case "ArrowDown":
		d.search = ""
		return move(at + 1)
	case "ArrowUp":
		d.search = ""
		return move(at - 1)
	case "Home":
		d.search = ""
		return move(0)
	case "End":
		d.search = ""
		return move(len(vis) - 1)
	case "ArrowLeft", "ArrowRight":
		d.search = ""
		if d.selected < 0 {
			return move(0)
		}
		i := d.selected
		switch {
		case k.base == "ArrowLeft" && hasChildren(d, i) && d.expanded[i]:
			d.expanded[i] = false
			sayControl(a, d)
			return "NVDA's Elements List: collapsed the element."
		case k.base == "ArrowLeft" && d.treeUp[i] >= 0:
			d.selected = d.treeUp[i]
			sayControl(a, d)
			return "NVDA's Elements List: selected the parent element."
		case k.base == "ArrowRight" && hasChildren(d, i) && !d.expanded[i]:
			d.expanded[i] = true
			sayControl(a, d)
			return "NVDA's Elements List: expanded the element."
		case k.base == "ArrowRight" && hasChildren(d, i):
			return move(at + 1)
		}
		return "NVDA's Elements List: nothing to move to."
	case "Backspace":
		d.search = ""
		return "NVDA's Elements List: nothing happened."
	case "F2":
		// NVDA starts editing the label, but vetoes it: only Excel's items
		// allow renaming (isRenameAllowed), a web page's never. Silent, and
		// the search typed so far stays.
		return "NVDA's Elements List: F2 renames only in Excel; a web page's elements can't be renamed, so nothing happened."
	}
	if !singleChar(k) {
		d.search = ""
		return "NVDA's Elements List: that key does nothing in the tree."
	}
	if at < 0 {
		typeAheadSearch(&d.search, k, burst, nil, at)
		return "NVDA's Elements List: the tree is empty."
	}
	labels := make([]string, len(vis))
	for j, i := range vis {
		labels[j] = d.elements[i].label
	}
	if j := typeAheadSearch(&d.search, k, burst, labels, at); j >= 0 {
		d.selected = vis[j]
		sayControl(a, d)
		return "NVDA's Elements List: selected the element starting with what was typed."
	}
	return "NVDA's Elements List: no element starts with what was typed (the tree beeped)."
}

// typeAheadSearch is a native list or tree view's incremental search for
// the character key k typed: the letters typed together (burst: within one
// batch of typing, see nvdaState.typingBurst) extend *search, and a key on
// its own starts a new one; the same letter again looks for the next match
// rather than growing it. It returns the index in labels (the items in
// their visible order, by their displayed text) of the first label
// starting with the search, ignoring case, looking from the current item
// at (after it, for a one-letter search) and wrapping around; -1 with no
// match (the control beeps).
func typeAheadSearch(search *string, k key, burst bool, labels []string, at int) int {
	ch := strings.ToLower(k.base)
	if !burst {
		*search = "" // a second apart, a key starts a new search
	}
	if *search != ch {
		*search += ch
	}
	n := len(labels)
	start := max(at, 0)
	if at >= 0 && utf8.RuneCountInString(*search) == 1 {
		start = at + 1
	}
	for j := range n {
		if i := (start + j) % n; strings.HasPrefix(strings.ToLower(labels[i]), *search) {
			return i
		}
	}
	return -1
}

// nativeListPage is the number of items Page Up / Page Down move by in
// NVDA's own list and tree views (a Windows list view's or tree view's
// page is the rows its window shows; the window's height isn't simulated,
// so the page is fixed).
const nativeListPage = 10

// filterKey handles k in the filter field: a typed character is added
// (echoed as NVDA echoes typing) and Backspace takes the last off, each
// refiltering the tree, which says nothing while the field has focus.
func filterKey(a *announcer, d *elementsList, k key) string {
	st := a.nvda
	switch {
	case k.base == "Backspace" && k.plain():
		if len(d.filter) == 0 {
			return "NVDA's Elements List: the filter field is empty."
		}
		r := d.filter[len(d.filter)-1]
		d.filter = d.filter[:len(d.filter)-1]
		sayNVDA(a, spellChar(a, []rune{r}, 0)...)
		applyFilter(d, false)
		d.last = controlElement(localeOf(a), d)
		return filterResult(d)
	case (k.plain() || k.shift) && (singleChar(k) || k.base == "Space"):
		r, _ := typedRune(k)
		d.filter = append(d.filter, r)
		if preset.NVDATypedCharactersOf(st.settings) != preset.NVDAEchoOff {
			sayNVDA(a, spellChar(a, []rune{r}, 0)...)
		}
		applyFilter(d, false)
		d.last = controlElement(localeOf(a), d)
		return filterResult(d)
	}
	return "NVDA's Elements List: that key does nothing in the filter field."
}

// filterResult says how many elements the tree has now.
func filterResult(d *elementsList) string {
	if len(d.shown) == 0 {
		return "NVDA's Elements List: no element matches the filter (the tree is empty, and Activate and Move to are unavailable)."
	}
	return "NVDA's Elements List: the tree lists the elements matching the filter."
}

// closeElementsList closes d with button (onAction, or Cancel): Activate
// activates the selected element; Move to reads it as quick navigation
// does and moves the cursor there (in focus mode, a focusable element is
// focused instead, and anything else puts NVDA in browse mode); both
// remember the type for next time. Cancel goes back to the document, which
// NVDA announces ("Doc document" and the cursor's line in browse mode; the
// focused element in focus mode).
func closeElementsList(a *announcer, buf *vbuf, d *elementsList, button listControl) string {
	st := a.nvda
	st.dialog = nil
	if button == ctlCancel || d.selected < 0 {
		returnToDocument(a, buf)
		return "NVDA closed its Elements List, back in the document."
	}
	st.elementsType = d.kind
	// Chrome has the focus back as NVDA's window closes, before Activate or
	// Move to report and move (ElementsListDialog.onAction): the focus the
	// page moved to meanwhile is heard first.
	if held, ok := releaseBackgroundFocus(st); ok && backgroundFocusMoved(held, a.last) {
		from := len(a.said)
		focusAgainNVDA(a)
		if button == ctlMove {
			// move() begins with speech.cancelSpeech(): the focus just heard
			// is cut off before the element is reported. Activate doesn't cancel.
			cutOffNVDA(a, from, len(a.said))
		}
	}
	n := d.elements[d.selected].node
	if button == ctlActivate {
		if l, ok := buf.lineOf[n]; ok {
			setCursor(st, buf, l, segOffset(buf, l, n))
		}
		did, result, err := activate(a, buf, false, nil)
		if err != nil {
			return "NVDA couldn't activate the element: " + err.Error()
		}
		switch did {
		case activatedNothing:
			return "NVDA closed its Elements List, but had nothing to activate (the document itself, a list marker, or math without MathML, with which NVDA does nothing)."
		case activatedMath:
			return "NVDA closed its Elements List. " + result
		}
		return "NVDA closed its Elements List and activated the element."
	}
	if modeOf(st) == action.NVDAModeFocus {
		if isFocusable(buf, n) && (a.last == nil || a.last.NodeID != buf.nodes[n].ax.BackendNodeID) {
			if err := cdpSend(a.cdp, "DOM.focus", map[string]any{"backendNodeId": buf.nodes[n].ax.BackendNodeID}, &struct{}{}); err != nil {
				return "NVDA couldn't focus the element: " + err.Error()
			}
			return "NVDA closed its Elements List and moved focus to the element."
		}
		speakNode(a, buf, n)
		switchMode(a, st, action.NVDAModeBrowse, false)
		nvdaScrollToCaret(a, buf) // _set_selection(reason=QUICKNAV): the page scrolls to it
		return "NVDA closed its Elements List, moved its reading cursor to the element and switched to browse mode."
	}
	speakNode(a, buf, n)
	nvdaScrollToCaret(a, buf) // _set_selection(reason=QUICKNAV): the page scrolls to it
	return "NVDA closed its Elements List and moved its reading cursor to the element."
}

// returnToDocument is what NVDA says as focus comes back to the document
// from its dialog: in browse mode the document ("<title> document") and the
// cursor's line (event_treeInterceptor_gainFocus), else the focused element,
// or the document when nothing in it has focus, with its text (doctext.go).
// With Chrome's address bar, find bar or context menu focused, focus goes
// back to it instead, which NVDA says as a focus change (see omnibox.go,
// chromeui.go).
//
// The page's focus moving, or the focused element changing, while NVDA's
// window was in front was heard by none of NVDA (see pageInBackground): the
// focus is spoken as it is by now, once. In focus mode, as the focused
// element; when it moved meanwhile, as NVDA's gainFocus with browse mode's
// pass-through decision (focusAgainNVDA: back to browse mode when it left
// the field auto focus mode was entered for). In browse mode, the document
// and the cursor's line, then, when it moved meanwhile, the new focus
// (focusAgainNVDA: a field switches to focus mode); the element focused
// before the window opened, changed or not, is ignored (browseMode's
// _lastFocusObj), its line saying its state by now.
//
// Which of Chrome's objects are spoken on the way back (focus speech and
// object navigation agree, see chromeWindowTree): the old focus line, NVDA's
// own window, a JavaScript dialog or the Open dialog, meets Chrome's only at
// the desktop, so eventHandler.doPreGainFocus fires focusEntered on every
// one of Chrome's objects down to the focus. Those above the page's
// document say nothing. oleacc's window object ("<title> - Google Chrome",
// the root's accParent, OBJID_WINDOW, child 0) is a WindowRoot, whose
// GenericWindow sets isPresentableFocusAncestor = False, though its
// presentationType (content, with WS_SYSMENU) lets object navigation stop
// on it. Chromium gives every object under it ROLE_SYSTEM_PANE or
// ROLE_SYSTEM_CLIENT (ax_platform_node_win.cc), both Role.PANE in NVDA,
// which is layout. The document and what is in it go to the browse mode
// document's event_focusEntered, which drops them, the focus being inside
// it. So in browse mode NVDA says the document and the line
// (event_treeInterceptor_gainFocus); in focus mode, event_gainFocus replays
// every new ancestor (_replayFocusEnteredEvents), the root document first
// (sayRootEnteredNVDA), then the page's containers, then the focus.
func returnToDocument(a *announcer, buf *vbuf) {
	st := a.nvda
	clearTabOff(st) // focus is back in the document: the next Tab is an ordinary move
	held, wasHeld := releaseBackgroundFocus(st)
	movedAway := wasHeld && backgroundFocusMoved(held, a.last)
	// Chrome has the focus again: its trigger exits and enters anew, the
	// triggers NVDA's window suspended resumed (see profiles.go).
	returnToChrome(st)
	if st.chromeMenu != nil {
		// Focus goes back to Chrome's context menu or app menu, open over
		// whatever it opened from (see chromeui.go).
		sayChromeUIAgain(a, st)
		return
	}
	if st.omnibox != nil {
		// Or to Chrome's address bar, outside the document (see
		// omnibox.go).
		sayOmniboxAgain(a, st.omnibox)
		return
	}
	if st.findBar != nil {
		// Or to Chrome's find bar (see chromeui.go).
		sayChromeUIAgain(a, st)
		return
	}
	if toolbarFocused(st) {
		// Or to the button of Chrome's toolbar that has focus, as its app
		// menu closes too (see chromeui.go).
		sayToolbarAgain(a, st.toolbar)
		return
	}
	if permPromptFocused(st) {
		// Or to Chrome's permission prompt (see notifications.go).
		sayPermPromptAgain(a, permPromptOf(st))
		return
	}
	if downloadBubbleFocused(st) {
		// Or to Chrome's download bubble (see downloads.go).
		sayDownloadBubbleAgain(a, st.downloads)
		return
	}
	if modeOf(st) == action.NVDAModeFocus && a.last != nil {
		if movedAway {
			focusAgainNVDA(a)
			return
		}
		sayRootEnteredNVDA(a)
		sayNVDA(a, preset.AnnounceNVDA(localeOf(a), settingsOf(a), a.last, nil)...)
		return
	}
	if movedAway {
		// After the document and its line (event_treeInterceptor_gainFocus,
		// then event_gainFocus): a switch to focus mode cancels speech
		// ("a focus change should cause page reading to stop"), cutting
		// them off.
		from := len(a.said)
		defer func() {
			to := len(a.said)
			focusAgainNVDA(a)
			if modeOf(st) == action.NVDAModeFocus {
				cutOffNVDA(a, from, to)
			}
		}()
	}
	sayDocumentLine(a, buf)
}

// sayDocumentLine says the document as the tree interceptor gaining focus
// does (event_treeInterceptor_gainFocus): its title and role, then in focus
// mode its text, in browse mode the line at the cursor.
func sayDocumentLine(a *announcer, buf *vbuf) {
	st := a.nvda
	var title string
	_ = evalValue(a, `document.title`, &title)
	sayNVDA(a, strings.TrimSpace(title), nvdalocale.T(localeOf(a), "", "document"))
	if modeOf(st) == action.NVDAModeFocus {
		sayDocText(a, buf)
		return
	}
	if st.line >= 0 && st.line < len(buf.lines) {
		items, _ := speakSegs(localeOf(a), buf, buf.lines[st.line].segs, nodesOf(buf, st.stack), preset.BrowseCaret, &st.cell)
		sayNVDA(a, items...)
	}
}

// sayRootEnteredNVDA is the page's root document as the focus ancestor
// browse mode replays in focus mode as Chrome gets the focus back from
// another foreground window (returnToDocument): _replayFocusEnteredEvents
// runs NVDAObject.event_focusEntered on each of
// api.getFocusAncestors()[api.getFocusDifferenceLevel():], the root
// included, the difference level being 1. The document (Role.DOCUMENT,
// named by the title, not in silentRolesOnFocus) is presentable, spoken by
// speakObject(reason=FOCUSENTERED): its name and role, no value, no text.
// In browse mode nothing is replayed (event_treeInterceptor_gainFocus said
// the document), nor with no browse mode document (the editable top
// document, see editabledoc.go).
func sayRootEnteredNVDA(a *announcer) {
	st := a.nvda
	if st == nil || a.cdp == nil || st.noDoc || modeOf(st) != action.NVDAModeFocus {
		return
	}
	var title string
	_ = evalValue(a, `document.title`, &title)
	sayNVDA(a, strings.TrimSpace(title), nvdalocale.T(localeOf(a), "", "document"))
}

// singleChar reports whether k's key is one character (a letter, a digit,
// punctuation), whatever its modifiers.
func singleChar(k key) bool {
	return utf8.RuneCountInString(k.base) == 1 && k.base != " "
}

// isFocusable reports whether node n can take focus (Chromium's focusable
// property).
func isFocusable(buf *vbuf, n int) bool {
	for _, p := range buf.nodes[n].ax.Properties {
		if p.Name == "focusable" {
			v, _ := p.Value.Value.(bool)
			return v
		}
	}
	return false
}
