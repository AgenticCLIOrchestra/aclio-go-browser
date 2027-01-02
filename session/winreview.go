package session

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/nvdalocale"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// The review cursor and object navigation outside the page (see review.go
// for the page's): NVDA's script_review_* and script_navigatorObject_* are
// global commands, tied to no browse mode document, so they work in any
// foreground window. Each window the simulation has outside the page gets an
// object tree for the navigator object, its objects spoken as the page's
// are (preset.AnnounceNVDA moving to one, preset.NVDAReportFocus for
// NVDA+Numpad5):
//
//   - a JavaScript dialog or the Open dialog (jsdialog.go, filechooser.go):
//     the dialog, then its static text (the message, not in a prompt, where
//     Chrome hides it; the "File not found" box's) and its controls, as
//     NVDA+B reads them (foreground.go). The dialog is a top-level window:
//     NVDA+Numpad8 from it says "No containing object".
//   - NVDA's own windows (its Elements List, settings dialog and its message
//     boxes, Find dialog and "0 matches" box, menu, Exit dialog, "Factory
//     Defaults Restored" box, screen curtain warning, message windows and Log
//     Viewer): the window, its groupings and property pages, and its
//     controls (a list's or tree's items among them), as NVDA+B reads them.
//   - Chrome's own UI: Chrome's window, "<title> - Google Chrome", its tool
//     bar with Back, Forward, Reload, the address bar, the Downloads button
//     once the session has downloaded (named by its tooltip, see
//     downloads.go) and the app menu button, "Chrome", the last (see
//     chromeui.go), its find bar's field while that is open,
//     and its client pane, with the page's document in it; Chrome's context
//     menu and app menu, its permission prompt and its download bubble,
//     popups of their own (the menu and its items, the prompt and its
//     buttons, the bubble's dialog and its rows' buttons). From the page's document
//     NVDA+Numpad8 goes on up to the client pane (with simple review mode
//     off: an unnamed pane is layout, which simple review skips) and the
//     window, whose parent the simulation doesn't have (the desktop): "No
//     containing object" there.
//
// Object review reads the navigator object's text, as NVDAObjectTextInfo
// has it (NVDAObject.basicText: its name, value and description), a
// field's its own text, the review cursor at its caret. Document review has
// a document only in a message window's web view, a browse mode document
// (its tree interceptor): there, on the document or the text in it, it
// reads the message's text, from the navigator object's line
// (review.getDocumentPosition: makeTextInfo(obj)); the message's caret
// moving takes the review cursor there, in document review
// (review.handleCaretMove, see messageCaretMoved), and NVDA+F10 selects in
// it. Elsewhere there is no document (getDocumentPosition gives none
// without a tree interceptor), so the object's text is read in its place
// (getPositionForCurrentMode falls back), and NVDA+Numpad7 / 1 skip it
// (nextMode). Screen review reads what NVDA's display model gets, which the
// simulation doesn't have outside the page either: blank, as on the page.
// The navigator follows focus (followFocus) as it moves between the
// window's controls, lazily, when a review key next needs it.
// NVDA+NumpadEnter clicks the review position's object
// (TextInfo.activate's click at its start, NVDAObjectTextInfo's being the
// object's location): NVDA says "Activate", and the click focuses a control
// that takes focus and presses a button, check box, radio button or menu
// item, as its own key does. NVDA+Shift+NumpadMinus focuses the navigator
// object (setFocus), when it is a control focus reaches.

// The keys of the windows that aren't the page: Chrome's window (with the
// page's document in it) and the page's focus inside it.
const (
	chromeWindowKey = "chrome"
	pageFocusID     = "page"
)

// winObj is an object of a window outside the page.
type winObj struct {
	fe       *preset.FocusedElement // as NVDA speaks it, with no Context
	id       string                 // its identity in the window, across rebuilds
	layout   bool                   // layout to simple review mode (presentationType)
	parent   int
	children []int
	// field is set for an edit: text is its text, with its caret and
	// selection (rune offsets) and setCaret moving the caret (nil when the
	// simulation can't).
	field           bool
	text            string
	caret           int
	selStart        int
	selEnd          int
	setCaret        func(pos int)
	setSel          func(anchor, caret int) // selects from anchor to caret (nil as setCaret)
	focus           func()                  // moves focus to it, NVDA saying it; nil: it can't take focus
	press           string                  // the key pressing it once focused ("Space", "Enter"), "" for none
	doc             bool                    // the page's document, in Chrome's client pane
	nodeID, roleKey string                  // what bind matches it by
	// inDoc is set for a message window's document and the objects in it,
	// which have a tree interceptor (its browse mode document): document
	// review reads the document's text there (winTree.docText), from line
	// docLine for each (makeTextInfo(obj)).
	inDoc   bool
	docLine int
}

// winTree is a window's objects: objs[0] is the window.
type winTree struct {
	key  string // which window, a new one for each window opened
	what string // the window, for a result
	objs []winObj
	// focus is the focused object, -1 for none in the tree; focusTag
	// tells one focus there from another on the same object (the address
	// bar focused again).
	focus    int
	focusTag string
	// docText is a message window's document's text by line, for document
	// review; docSel its browse mode selection (offsets in the lines joined
	// by "\n") and setDocSel selecting there (NVDA+F10).
	docText   [][]rune
	docSel    selection
	setDocSel func(s, e int)
}

// winNavState is the navigator object and review cursor in a window
// outside the page (in nvdaState).
type winNavState struct {
	window  string // the winTree's key; "" while they are on the page
	id      string // the navigator object's
	focusID string // the focus's id (pageFocusID: the page's) as the navigator last followed it
	// inPage is set while the navigator object is on the page's objects
	// (st.nav), moved there from Chrome's window.
	inPage       bool
	line, offset int
	mark         *winMark
	// docMode, when set, is the review mode in which the review position is
	// in a message window's document although the mode isn't document review
	// (say all: api.setReviewPosition); it holds only for the navigator
	// object id and mode it was set for.
	docMode string
}

// winMark is the start NVDA+F9 marked in a window's object, and whether
// NVDA+F10 has been pressed since (pressed again, it copies).
type winMark struct {
	mode, id string
	pos      int
	pressed  bool
}

// roleOf is fe's role, "" for none.
func roleOf(fe *preset.FocusedElement) string {
	if fe == nil || fe.Role == nil {
		return ""
	}
	return *fe.Role
}

// add adds object fe (its Context dropped) to t under parent (-1 for the
// window) and returns its index.
func (t *winTree) add(parent int, fe *preset.FocusedElement, layout bool) int {
	c := *fe
	c.Context = nil
	name := derefString(c.Name)
	base := roleOf(&c) + ":" + name
	if parent >= 0 {
		base = t.objs[parent].id + "/" + base
	}
	id, n := base, 1
	for slices.ContainsFunc(t.objs, func(o winObj) bool { return o.id == id }) {
		n++
		id = base + "#" + strconv.Itoa(n)
	}
	t.objs = append(t.objs, winObj{fe: &c, id: id, layout: layout, parent: parent,
		nodeID: strconv.Itoa(c.NodeID), roleKey: roleOf(&c) + ":" + name})
	i := len(t.objs) - 1
	if parent >= 0 {
		t.objs[parent].children = append(t.objs[parent].children, i)
	}
	return i
}

// addControls adds ctls to t under the window (objs[0]), each in the
// containers its Context has past the window (its first item), as
// windowObjects reads them: a container shared with the control before is
// the same object. Unnamed groupings and panes are layout.
func (t *winTree) addControls(ctls ...*preset.FocusedElement) []int {
	var out []int
	type open struct {
		it preset.ContextItem
		i  int
	}
	var stack []open
	for _, c := range ctls {
		ctx := c.Context
		if len(ctx) > 0 {
			ctx = ctx[1:]
		}
		k := 0
		for k < len(stack) && k < len(ctx) && stack[k].it.Role == ctx[k].Role && stack[k].it.Name == ctx[k].Name {
			k++
		}
		stack = stack[:k]
		for _, it := range ctx[k:] {
			parent := 0
			if len(stack) > 0 {
				parent = stack[len(stack)-1].i
			}
			stack = append(stack, open{it, t.add(parent, containerElement(it), layoutContainer(it))})
		}
		parent := 0
		if len(stack) > 0 {
			parent = stack[len(stack)-1].i
		}
		out = append(out, t.add(parent, c, false))
	}
	return out
}

// find is the object matching fe (its node, role and name), -1 for none.
func (t *winTree) find(fe *preset.FocusedElement) int { return t.findNth(fe, 0) }

// findNth is the n-th (from 0) object matching fe, for look-alikes (two
// identical lines of text), -1 for none.
func (t *winTree) findNth(fe *preset.FocusedElement, n int) int {
	if fe == nil {
		return -1
	}
	nodeID, rk := strconv.Itoa(fe.NodeID), roleOf(fe)+":"+derefString(fe.Name)
	for i, o := range t.objs {
		if o.nodeID == nodeID && o.roleKey == rk {
			if n == 0 {
				return i
			}
			n--
		}
	}
	return -1
}

// bind gives the object matching fe its focus function, and the key that
// presses it by its role.
func (t *winTree) bind(fe *preset.FocusedElement, focus func()) {
	if i := t.find(fe); i >= 0 {
		t.objs[i].focus = focus
		t.objs[i].press = pressKeyOf(roleOf(fe))
	}
}

// pressKeyOf is the key that presses a focused control of role, "" for a
// control a click doesn't press.
func pressKeyOf(role string) string {
	switch role {
	case "button", "checkbox", "radio", "switch":
		return "Space"
	case "menuitem", "menuitemcheckbox", "menuitemradio":
		return "Enter"
	}
	return ""
}

// setField makes object i an edit with text, its selection from anchor to
// caret.
func (t *winTree) setField(i int, text []rune, anchor, caret int, setSel func(anchor, caret int)) {
	o := &t.objs[i]
	s, e := selectionBounds(selection{anchor, caret})
	o.field, o.text, o.caret, o.selStart, o.selEnd, o.setCaret = true, string(text), caret, s, e, nil
	if setSel != nil {
		o.setSel = setSel
		o.setCaret = func(pos int) { setSel(pos, pos) }
	}
	// Its text as NVDA speaks it with the object: its selection, else the
	// line at its caret (getObjectSpeech's text content).
	l, _ := runeLinePos(text, caret)
	o.fe.Caret = &preset.FieldCaret{Selected: string(text[s:e]), Line: strings.Split(string(text), "\n")[l]}
}

// ctlsTree is a window whose objects are root and ctls (windowObjects'),
// focus its focused control.
func ctlsTree(key, what string, root, focus *preset.FocusedElement, ctls ...*preset.FocusedElement) *winTree {
	t := &winTree{key: key, what: what, focus: -1}
	t.add(-1, root, false)
	t.addControls(ctls...)
	t.focus = t.find(focus)
	return t
}

// --- The windows ---

// focusedWindowTree is the window with focus outside the page, nil when
// focus is in the page: NVDA's own windows first (the topmost), then
// Chrome's UI. A JavaScript dialog's is jsDialogTree.
func focusedWindowTree(a *announcer, st *nvdaState) *winTree {
	loc := localeOf(a)
	key := func(p any) string { return fmt.Sprintf("%T%p", p, p) }
	switch {
	case st.curtain.dialog != nil:
		d := st.curtain.dialog
		root, ctls := curtainControls(loc)
		t := ctlsTree(key(d), "NVDA's screen curtain warning dialog", root, curtainElement(loc, d), ctls...)
		for _, f := range []curtainControl{curtainCheck, curtainYes, curtainNo} {
			c := *d
			c.focus = f
			t.bind(curtainElement(loc, &c), func() { d.focus = f; sayCurtainControl(a, d) })
		}
		return t
	case st.factoryUndo != nil:
		b := st.factoryUndo
		ok, undo := factoryUndoElement(loc, &factoryUndoBox{}), factoryUndoElement(loc, &factoryUndoBox{undo: true})
		t := ctlsTree(key(b), "NVDA's \"Factory Defaults Restored\" message box", windowRoot(ok), factoryUndoElement(loc, b),
			textObject(nvdalocale.T(loc, "", undoBoxText)), ok, undo)
		t.bind(ok, func() { b.undo = false; sayFactoryUndo(a, b, false) })
		t.bind(undo, func() { b.undo = true; sayFactoryUndo(a, b, false) })
		return t
	case st.nvdaMenu != nil:
		return menuTree(a, st.nvdaMenu, key(st.nvdaMenu))
	case st.exitDialog != nil:
		d := st.exitDialog
		var ctls []*preset.FocusedElement
		for _, f := range []exitControl{exitChoice, exitOK, exitCancel} {
			c := *d
			c.focus = f
			ctls = append(ctls, exitElement(loc, &c))
		}
		t := ctlsTree(key(d), "NVDA's Exit dialog", windowRoot(ctls[0]), exitElement(loc, d), ctls...)
		for i, f := range []exitControl{exitChoice, exitOK, exitCancel} {
			t.bind(ctls[i], func() { d.focus = f; sayExitControl(a, d) })
		}
		return t
	case st.dialog != nil:
		d := st.dialog
		root, ctls := elementsListControls(loc, d)
		t := ctlsTree(key(d), "NVDA's Elements List", root, controlElement(loc, d), ctls...)
		for _, f := range tabOrder(d) {
			c := *d
			c.focus = f
			t.bind(controlElement(loc, &c), func() { d.focus = f; sayControl(a, d) })
		}
		if d.focus == ctlFilter && t.focus >= 0 {
			t.setField(t.focus, d.filter, len(d.filter), len(d.filter), nil)
		}
		return t
	case st.settingsPanel != nil:
		d := st.settingsPanel
		if d.menu != nil {
			return popupMenuTree(a, d, key(d))
		}
		root, ctls := settingsControls(loc, d)
		t := ctlsTree(key(d), settingsWindow(loc, d).what, root, settingsControlElement(loc, d), ctls...)
		if d.msg == nil {
			for _, f := range panelTabOrder(d) {
				c := *d
				c.focus, c.spinText = f, nil
				t.bind(settingsControlElement(loc, &c), func() { d.focus, d.spinText = f, nil; saySettingsControl(a, d) })
			}
		}
		if w := settingsWindow(loc, d); w.edit && t.focus >= 0 {
			text := []rune(w.text)
			anchor := len(text)
			if w.selected != "" {
				anchor = 0
			}
			t.setField(t.focus, text, anchor, len(text), nil)
		}
		return t
	case st.notFound != "":
		ok := notFoundElement(a)
		return ctlsTree(key(&st.notFound)+st.notFound, "NVDA's \"0 matches\" message box", windowRoot(ok), ok, textObject(st.notFound), ok)
	case st.find != nil:
		d := st.find
		var ctls []*preset.FocusedElement
		fs := []findControl{findText, findCase, findOK, findCancel}
		for _, f := range fs {
			c := *d
			c.focus = f
			ctls = append(ctls, findElement(loc, &c))
		}
		t := ctlsTree(key(d), "NVDA's Find dialog", windowRoot(ctls[len(ctls)-1]), findElement(loc, d), ctls...)
		for i, f := range fs {
			t.bind(ctls[i], func() { d.focus = f; sayFindControl(a, d) })
		}
		if i := t.find(ctls[0]); i >= 0 {
			anchor := len(d.text)
			if d.selected {
				anchor = 0
			}
			t.setField(i, d.text, anchor, len(d.text), nil)
		}
		return t
	case st.message != nil && st.message.logViewer:
		m := st.message
		t := &winTree{key: key(m), what: "NVDA's Log Viewer", focus: -1}
		t.add(-1, &preset.FocusedElement{Name: strPtr(logViewerTitle)}, false)
		edit := &preset.FocusedElement{Role: strPtr("textbox")}
		edit.ReadOnly, edit.Multiline = true, true
		t.focus = t.add(0, edit, false)
		anchor, caret := logSel(m)
		t.setField(t.focus, m.doc.text, anchor, caret, nil)
		return t
	case st.message != nil:
		return messageTree(a, st.message, key(st.message))
	case st.chromeMenu != nil:
		// Chrome's context menu or app menu (or its submenu), open over
		// whatever it opened from.
		m := st.chromeMenu
		t := &winTree{key: key(m), what: "Chrome's " + menuNoun(m), focus: -1}
		t.add(-1, &preset.FocusedElement{Role: strPtr("menu"), Name: strPtr(chromeUIWords.menuName)}, false)
		for i := range m.items {
			c := *m
			c.sel = i
			fe := chromeMenuElement(&c)
			fe.Disabled = !m.enabled[i]
			j := t.add(0, fe, false)
			if i == m.sel {
				t.focus = j
			}
			if m.enabled[i] {
				t.objs[j].focus = func() {
					prev := chromeMenuElement(m)
					m.sel = i
					sayChromeMenuItem(a, m, prev)
				}
				t.objs[j].press = "Enter"
			}
		}
		return t
	case st.omnibox != nil, toolbarFocused(st):
		return chromeWindowTree(a, st)
	case permPromptFocused(st):
		p := permPromptOf(st)
		var ctls []*preset.FocusedElement
		for i := range permButtons(p) {
			c := *p
			c.focus = i
			ctls = append(ctls, permPromptElement(&c))
		}
		t := ctlsTree(key(p), "Chrome's permission prompt", windowRoot(ctls[0]), permPromptElement(p), ctls...)
		for i, fe := range ctls {
			t.bind(fe, func() { p.focus = i; sayPermPrompt(a, p) })
		}
		return t
	case downloadBubbleFocused(st):
		if t := downloadBubbleTree(a, st.downloads, key(st.downloads)); t != nil {
			return t
		}
	case st.findBar != nil:
		return chromeWindowTree(a, st)
	}
	return nil
}

// jsDialogTree is a JavaScript dialog's or the Open dialog's objects: the
// dialog, its static text (the message, not in a prompt; the "File not
// found" box's), then its controls in tab order.
func jsDialogTree(a *announcer, jd *jsDialog) *winTree {
	at := func(f jsControl) *preset.FocusedElement {
		c := *jd
		c.focus = f
		return jsDialogElement(&c)
	}
	var ctls []*preset.FocusedElement
	switch {
	case jd.kind == fileChooserKind && jd.focus == jsMessageOK:
		ctls = append(ctls, textObject(jd.errorBox))
	case jd.kind != "prompt" && jd.kind != fileChooserKind && jd.message != "":
		ctls = append(ctls, textObject(jd.message))
	}
	controls := jsDialogControls(jd)
	for _, f := range controls {
		ctls = append(ctls, at(f))
	}
	root := at(controls[0])
	t := ctlsTree(fmt.Sprintf("%p", jd)+jd.errorBox, dialogWhat(jd), windowRoot(root), jsDialogElement(jd), ctls...)
	for _, f := range controls {
		t.bind(at(f), func() {
			if jd.focus == f {
				return
			}
			if jd.kind == colorChooserKind && jd.mac {
				// The Mac's Colors panel (colorpanel.go): its Hex Color #
				// field gets its text selected, and leaving it applies it.
				colorFocus(a, jd, f)
				sayJSDialogVO(a, jd)
				return
			}
			jd.focus = f
			if f == jsField {
				jsSelectAll(jd, false)
			}
			sayJSDialogControl(a, jd)
			sayJSDialogVO(a, jd)
		})
	}
	if i := t.find(at(jsField)); i >= 0 {
		anchor, caret := 0, 0
		if jd.focus == jsField {
			anchor, caret = jd.anchor, jd.caret
		}
		t.setField(i, jd.text, anchor, caret, func(anc, pos int) {
			if jd.focus == jsField {
				jd.anchor, jd.caret = anc, pos
			}
		})
		if jd.focus != jsField {
			t.objs[i].setCaret, t.objs[i].setSel = nil, nil
		}
	}
	return t
}

// menuTree is NVDA's menu's objects: its innermost open menu (the NVDA
// menu, or a submenu named by its item) and that menu's items.
func menuTree(a *announcer, m *nvdaMenu, key string) *winTree {
	loc := localeOf(a)
	level := len(m.path) - 1
	name := "NVDA"
	if level > 0 {
		name, _ = stripAccel(nvdalocale.T(loc, "", menuItems(m, level-1)[m.path[level-1]].label))
	}
	t := &winTree{key: key + strconv.Itoa(level), what: "NVDA's menu", focus: 0}
	t.add(-1, &preset.FocusedElement{Role: strPtr("menu"), Name: strPtr(name), NodeID: menuNode + level}, false)
	for i := range menuItems(m, level) {
		c := *m
		c.path = append(slices.Clone(m.path[:level]), i)
		j := t.add(0, menuElement(loc, &c), false)
		t.objs[j].press = "Enter"
		t.objs[j].focus = func() {
			m.path[level] = i
			sayMenu(a, m)
		}
		if m.path[level] == i {
			t.focus = j
		}
	}
	return t
}

// popupMenuTree is a popup menu's objects over a settings dialog: the menu,
// named "context", and its items. Focus is on the highlighted item, or on the
// menu while none is.
func popupMenuTree(a *announcer, d *settingsPanel, key string) *winTree {
	loc := localeOf(a)
	m := d.menu
	t := &winTree{key: key + "menu", what: "NVDA's context menu", focus: 0}
	t.add(-1, popupMenuElement(loc, &popupMenu{sel: -1}), false)
	for i := range m.labels {
		c := *m
		c.sel = i
		j := t.add(0, popupMenuElement(loc, &c), false)
		t.objs[j].press = "Enter"
		t.objs[j].focus = func() {
			m.sel = i
			sayPopupMenu(a, d)
		}
		if m.sel == i {
			t.focus = j
		}
	}
	return t
}

// messageTree is a message window's objects: the dialog, its document
// (the message's lines inside it), Copy and Close.
func messageTree(a *announcer, m *browseableMsg, key string) *winTree {
	loc := localeOf(a)
	t := &winTree{key: key, what: "NVDA's message window", focus: -1}
	t.add(-1, &preset.FocusedElement{Role: strPtr("dialog"), Name: strPtr(m.title)}, false)
	doc := t.add(0, &preset.FocusedElement{Role: strPtr("document"), Name: strPtr(m.title)}, false)
	t.objs[doc].inDoc = true
	for i, l := range m.lines {
		j := t.add(doc, textObject(l), false)
		t.objs[j].inDoc, t.objs[j].docLine = true, i
		t.docText = append(t.docText, []rune(l))
	}
	t.docSel = selection{m.caret.start, m.caret.end}
	t.setDocSel = func(s, e int) {
		m.caret = docCaret{start: s, end: e, anchoredAtStart: true}
	}
	label := nvdalocale.T(loc, "", "&Copy")
	name, _ := stripAccel(label)
	copyButton := &preset.FocusedElement{Role: strPtr("button"), Name: &name}
	copyButton.KeyShortcuts = accelOf(label)
	cp := t.add(0, copyButton, false)
	cl := t.add(0, &preset.FocusedElement{Role: strPtr("button"), Name: strPtr(nvdalocale.T(loc, "", "Close"))}, false)
	for i, c := range []struct {
		obj int
		ctl messageControl
	}{{doc, msgDocument}, {cp, msgCopy}, {cl, msgClose}} {
		ctl := c.ctl
		t.objs[c.obj].focus = func() { m.focus = ctl; sayMessageFocus(a, m, false) }
		if i > 0 {
			t.objs[c.obj].press = "Space"
		}
		if m.focus == ctl {
			t.focus = c.obj
		}
	}
	return t
}

// chromeWindowTree is Chrome's window: "<title> - Google Chrome", its tool
// bar (Back, Forward, Reload, the address bar, Downloads, Chrome), its find
// bar's field while it is open, and its client pane with the page's
// document. Focus is in the address bar, on a toolbar button or in the find
// bar, or else on the page (none of the tree's own).
//
// The window is oleacc's ROLE_SYSTEM_WINDOW object, the accParent of
// Chromium's root (ax_platform_node_win.cc gives its own objects
// ROLE_SYSTEM_PANE, never ROLE_SYSTEM_WINDOW): NVDA's WindowRoot, content
// for object navigation (WS_SYSMENU), but a GenericWindow, never a
// presentable focus ancestor. The client pane (ROLE_SYSTEM_PANE or
// ROLE_SYSTEM_CLIENT: Role.PANE) is layout. So neither is spoken as focus
// comes back to Chrome (see returnToDocument), though NVDA+Numpad8 from
// the document reaches the window.
func chromeWindowTree(a *announcer, st *nvdaState) *winTree {
	buf, _ := vbufFor(a)
	return chromeWindowTreeFor(a, st, buf)
}

// chromeWindowTreeFor is chromeWindowTree over the page's buffer buf the
// caller has (nil: none), so the buffer isn't built twice.
func chromeWindowTreeFor(a *announcer, st *nvdaState, buf *vbuf) *winTree {
	t := &winTree{key: chromeWindowKey, what: "Chrome's window", focus: -1}
	title := ""
	if a.cdp != nil {
		if err := evalValue(a, windowTitleJS, &title); err != nil {
			title = ""
		}
	}
	if title == "" && a.page != nil {
		title = a.page.URL()
	}
	t.add(-1, &preset.FocusedElement{Role: strPtr("window"), Name: strPtr(title + " - Google Chrome")}, false)
	toolbar := t.add(0, &preset.FocusedElement{Role: strPtr("toolbar"), Name: strPtr(chromeUIWords.toolbarName)}, false)
	// Its controls (see chromeui.go): Back, Forward (unavailable with no
	// page to go to), Reload, the address bar, the Downloads button once the
	// session has downloaded (named by its tooltip, see downloads.go) and the
	// app menu button, the last. With the toolbar focused, the buttons take
	// focus (NVDA+NumpadMinus) and are pressed as their key does.
	tb := st.toolbar
	if tb == nil {
		tb = &chromeToolbar{focus: -1}
		if a.page != nil {
			if index, count, err := historyPosition(a.page); err == nil {
				tb.back, tb.forward = index > 0, index < count-1
			}
		}
	}
	for _, c := range toolbarCtls(st) {
		if c != tbLocation {
			i := t.add(toolbar, toolbarElement(st, tb, c), false)
			if toolbarFocused(st) {
				if c == tb.focus {
					t.focus, t.focusTag = i, fmt.Sprintf("%p", tb)
				}
				if toolbarEnabled(tb, c) {
					t.objs[i].focus = func() {
						if tb.focus != c {
							tb.focus = c
							sayToolbar(a, tb)
						}
					}
					t.objs[i].press = "Space"
				}
			}
			continue
		}
		if ob := st.omnibox; ob != nil {
			i := t.add(toolbar, jsDialogElement(ob.field), false)
			t.setField(i, ob.field.text, ob.field.anchor, ob.field.caret, func(anc, pos int) { ob.field.anchor, ob.field.caret = anc, pos })
			t.focus, t.focusTag = i, fmt.Sprintf("%p", ob)
		} else {
			url := ""
			if a.page != nil {
				url = a.page.URL()
			}
			fe := jsDialogElement(&jsDialog{kind: omniboxKind, text: []rune(omniboxText(url))})
			i := t.add(toolbar, fe, false)
			t.setField(i, []rune(omniboxText(url)), 0, 0, nil)
		}
	}
	if fb := st.findBar; fb != nil {
		// Its field, then the buttons Tab reaches (see chromeui.go).
		at := func(c jsControl) *preset.FocusedElement {
			jd := *fb.field
			jd.focus = c
			return findBarElement(&jd)
		}
		i := t.add(0, at(jsField), false)
		t.setField(i, fb.field.text, fb.field.anchor, fb.field.caret, func(anc, pos int) { fb.field.anchor, fb.field.caret = anc, pos })
		if fb.field.focus != jsField {
			t.objs[i].setCaret, t.objs[i].setSel = nil, nil
		}
		t.focus, t.focusTag = i, fmt.Sprintf("%p", fb)
		for _, c := range findBarControls(fb)[1:] {
			if j := t.add(0, at(c), false); c == fb.field.focus {
				t.focus = j
			}
		}
	}
	pane := t.add(0, &preset.FocusedElement{Role: strPtr("pane"), Name: strPtr("")}, true)
	doc := &preset.FocusedElement{Role: strPtr("document"), Name: strPtr(title)}
	if buf != nil && len(buf.nodes) > 0 {
		if root := slices.IndexFunc(buf.nodes, func(n vbufNode) bool { return n.parent < 0 }); root >= 0 {
			doc = objectElement(buf, root)
		}
	}
	d := t.add(pane, doc, false)
	t.objs[d].doc = true
	return t
}

// --- The engine ---

// winSync brings st's window navigator state to t: a new window, or focus
// moved in it since (followFocus), puts the navigator object on the focus
// (the window, with none), the review cursor at its caret. It returns the
// navigator object, -1 while it is on the page's objects (inPage).
func winSync(a *announcer, st *nvdaState, t *winTree) int {
	w := &st.winNav
	focusID := pageFocusID
	if t.focus >= 0 {
		focusID = t.objs[t.focus].id + t.focusTag
	}
	switch {
	case w.window != t.key:
		*w = winNavState{window: t.key, focusID: focusID}
		winReviewAt(st, t, max(t.focus, 0))
	case w.focusID != focusID:
		w.focusID = focusID
		if nvdaSettingsOf(st).FollowFocus {
			w.inPage = false
			if t.focus < 0 {
				// Focus went back to the page: the page's navigator follows it.
				*w = winNavState{}
				if a.last != nil {
					st.nav, st.reviewStale = a.last.NodeID, true
				}
				return -1
			}
			winReviewAt(st, t, t.focus)
		}
	}
	if w.inPage {
		return -1
	}
	if i := slices.IndexFunc(t.objs, func(o winObj) bool { return o.id == w.id }); i >= 0 {
		return i
	}
	i := max(t.focus, 0)
	winReviewAt(st, t, i)
	return i
}

// winReviewAt makes object i the navigator object, the review cursor at its
// caret (a field's), else its text's start.
func winReviewAt(st *nvdaState, t *winTree, i int) {
	w := &st.winNav
	w.id, w.inPage, w.line, w.offset = t.objs[i].id, false, 0, 0
	w.docMode = "" // api.setNavigatorObject clears the review position
	switch o := t.objs[i]; {
	case winDocReview(st, t, i):
		w.line = o.docLine // the object's start in the document
	case o.field:
		w.line, w.offset = runeLinePos([]rune(o.text), o.caret)
	}
}

// winDocReview reports whether the review cursor reads object i's document
// in st's review mode: document review, on a message window's document or
// the text in it.
func winDocReview(st *nvdaState, t *winTree, i int) bool {
	if !t.objs[i].inDoc || len(t.docText) == 0 {
		return false
	}
	w, mode := st.winNav, reviewModeOf(st)
	return mode == reviewDocument || w.docMode != "" && w.docMode == mode && w.id == t.objs[i].id
}

// runeLinePos is rune offset pos of text as a line and an offset in it.
func runeLinePos(text []rune, pos int) (int, int) {
	pos = max(0, min(pos, len(text)))
	l, start := 0, 0
	for i, r := range text[:pos] {
		if r == '\n' {
			l, start = l+1, i+1
		}
	}
	return l, pos - start
}

// winText is object i's text as the review cursor reads it in st's review
// mode: its lines (none in screen review; its document's in document
// review, see winDocReview).
func winText(st *nvdaState, t *winTree, i int) [][]rune {
	if reviewModeOf(st) == reviewScreen {
		return nil
	}
	if winDocReview(st, t, i) {
		return t.docText
	}
	o := t.objs[i]
	text := o.text
	if !o.field {
		text = basicTextOf(o.fe)
	}
	if text == "" {
		return nil
	}
	var lines [][]rune
	for _, l := range strings.Split(text, "\n") {
		lines = append(lines, []rune(l))
	}
	return lines
}

// winSibling, winEdgeChild and the simple walk are review.go's walks
// over a window's objects.
func winSibling(t *winTree, i int, previous bool) int {
	p := t.objs[i].parent
	if p < 0 {
		return -1
	}
	sibs := t.objs[p].children
	j := slices.Index(sibs, i)
	switch {
	case previous && j > 0:
		return sibs[j-1]
	case !previous && j >= 0 && j+1 < len(sibs):
		return sibs[j+1]
	}
	return -1
}

func winEdgeChild(t *winTree, i int, last bool) int {
	c := t.objs[i].children
	if len(c) == 0 {
		return -1
	}
	if last {
		return c[len(c)-1]
	}
	return c[0]
}

func winFindSimpleNext(t *winTree, i int, useChild, useParent, previous bool) int {
	if useChild {
		if c := winEdgeChild(t, i, previous); c >= 0 {
			if !t.objs[c].layout {
				return c
			}
			if f := winFindSimpleNext(t, c, true, false, previous); f >= 0 {
				return f
			}
		}
	}
	if next := winSibling(t, i, previous); next >= 0 {
		if !t.objs[next].layout {
			return next
		}
		if f := winFindSimpleNext(t, next, true, false, previous); f >= 0 {
			return f
		}
	}
	if useParent {
		for p := t.objs[i].parent; p >= 0 && t.objs[p].layout; p = t.objs[p].parent {
			if next := winFindSimpleNext(t, p, false, false, previous); next >= 0 {
				return next
			}
		}
	}
	return -1
}

func winSimpleParent(t *winTree, i int) int {
	p := t.objs[i].parent
	for p >= 0 && t.objs[p].layout {
		p = t.objs[p].parent
	}
	return p
}

func winSimpleEdgeChild(t *winTree, i int, last bool) int {
	c := winEdgeChild(t, i, last)
	if c < 0 || !t.objs[c].layout {
		return c
	}
	return winFindSimpleNext(t, c, true, false, last)
}

// windowReviewKey runs review command cmd in window t (NVDA's script, with
// a.mu held), and returns what to report back, and the key the window is
// to get next when the command clicked a control that key presses
// (NVDA+NumpadEnter), "" for none.
func windowReviewKey(a *announcer, st *nvdaState, t *winTree, cmd reviewCommand, repeats int) (msg, press string, err error) {
	run := func() { msg, press, err = windowReview(a, st, t, cmd, repeats) }
	switch cmd {
	case reviewCurrentLine, reviewCurrentWord, reviewCurrentCharacter, reviewSayAll, navCurrent, reviewFormatting, reviewSymbol,
		reviewLineStart, reviewLineEnd:
		onDemand(st, run)
	default:
		run()
	}
	return msg, press, err
}

func windowReview(a *announcer, st *nvdaState, t *winTree, cmd reviewCommand, repeats int) (string, string, error) {
	cur := winSync(a, st, t)
	if cur < 0 && cmd == navToFocus && t.focus >= 0 {
		// From the page's objects back to the focus, in Chrome's UI.
		st.winNav.inPage, cur = false, t.focus
	}
	if cur < 0 {
		// On the page's objects, below Chrome's window.
		msg, err := reviewKey(a, st, cmd, repeats)
		return msg, "", err
	}
	w := &st.winNav
	moved := fmt.Sprintf("NVDA's review cursor read this in %s: focus didn't move, and the key didn't reach the page.", t.what)
	navMoved := fmt.Sprintf("NVDA's navigator object moved in %s: focus didn't move, and the key didn't reach the page.", t.what)
	simple := nvdaSettingsOf(st).SimpleReviewMode
	loc := localeOf(a)
	land := func(to int) (string, string, error) {
		if t.objs[to].doc {
			if err := navToDocument(a, st); err != nil {
				return "", "", err
			}
			return navMoved, "", nil
		}
		nvdaBrailleAutoTether(a, true) // the user moved the navigator object
		winReviewAt(st, t, to)
		sayNVDA(a, preset.AnnounceNVDA(loc, settingsOf(a), t.objs[to].fe, nil)...)
		return navMoved, "", nil
	}
	switch cmd {
	case navParent:
		to := t.objs[cur].parent
		if simple {
			to = winSimpleParent(t, cur)
		}
		if to < 0 {
			reviewMessageNVDA(a, tr(a, "No containing object"))
			return navMoved, "", nil
		}
		return land(to)
	case navFirstChild:
		to := winEdgeChild(t, cur, false)
		if simple {
			to = winSimpleEdgeChild(t, cur, false)
		}
		if to < 0 {
			reviewMessageNVDA(a, tr(a, "No objects inside"))
			return navMoved, "", nil
		}
		return land(to)
	case navNext, navPrevious:
		to := winSibling(t, cur, cmd == navPrevious)
		if simple {
			to = winFindSimpleNext(t, cur, false, true, cmd == navPrevious)
		}
		if to < 0 {
			if cmd == navNext {
				reviewMessageNVDA(a, tr(a, "No next"))
			} else {
				reviewMessageNVDA(a, tr(a, "No previous"))
			}
			return navMoved, "", nil
		}
		return land(to)
	case navNextInFlow:
		to := winSimpleEdgeChild(t, cur, false)
		if to < 0 {
			to = winFindSimpleNext(t, cur, false, false, false)
		}
		for p := cur; to < 0 && p >= 0; {
			if p = winSimpleParent(t, p); p >= 0 {
				to = winFindSimpleNext(t, p, false, false, false)
			}
		}
		if to < 0 {
			reviewMessageNVDA(a, tr(a, "No next"))
			return navMoved, "", nil
		}
		return land(to)
	case navPreviousInFlow:
		to := winFindSimpleNext(t, cur, false, true, true)
		if to >= 0 {
			for c := winSimpleEdgeChild(t, to, true); c >= 0; c = winSimpleEdgeChild(t, to, true) {
				to = c
			}
		} else if to = winSimpleParent(t, cur); to < 0 {
			reviewMessageNVDA(a, tr(a, "No previous"))
			return navMoved, "", nil
		}
		return land(to)
	case navToFocus:
		sayNVDA(a, tr(a, "Move to focus"))
		to := max(t.focus, 0)
		if t.focus < 0 && t.key == chromeWindowKey {
			// The page has focus: the navigator goes back to it.
			*w = winNavState{}
			buf, err := vbufFor(a)
			if err != nil {
				return "", "", err
			}
			navigateToFocusIn(a, st, buf)
			return navMoved, "", nil
		}
		nvdaBrailleAutoTether(a, true) // the user moved the navigator object
		winReviewAt(st, t, to)
		sayNVDA(a, preset.AnnounceNVDA(loc, settingsOf(a), t.objs[to].fe, nil)...)
		return navMoved, "", nil
	case navCurrent:
		o := t.objs[cur]
		if repeats > 0 {
			var parts []string
			if n := derefString(o.fe.Name); strings.TrimSpace(n) != "" {
				parts = append(parts, n)
			}
			switch {
			case o.field && o.selStart != o.selEnd:
				parts = append(parts, string([]rune(o.text)[o.selStart:o.selEnd]))
			case o.field:
				l, _ := runeLinePos([]rune(o.text), o.caret)
				parts = append(parts, strings.Split(o.text, "\n")[l])
			case derefString(o.fe.Value) != "":
				parts = append(parts, derefString(o.fe.Value))
			}
			text := strings.TrimSpace(strings.Join(parts, " "))
			switch {
			case text == "":
				return "NVDA's navigator object has no text: NVDA said nothing.", "", nil
			case repeats == 1:
				saySpelling(a, text, false)
				return fmt.Sprintf("NVDA spelled its navigator object's text in %s: focus didn't move.", t.what), "", nil
			}
			if err := copyText(a, text); err != nil {
				return "", "", err
			}
			return fmt.Sprintf("NVDA copied its navigator object's text in %s to the clipboard: focus didn't move.", t.what), "", nil
		}
		fe := *o.fe
		fe.Unfocused = cur != t.focus
		sayNVDA(a, preset.NVDAReportFocus(loc, settingsOf(a), &fe)...)
		return navMoved, "", nil
	case navMoveFocus:
		o := t.objs[cur]
		if repeats > 0 {
			// The caret to the review cursor (review.updateCaret).
			if !o.field || o.setCaret == nil || reviewModeOf(st) == reviewScreen {
				messageNVDA(a, tr(a, "No caret"))
				return "NVDA said there is no caret to move to its review cursor: nothing moved.", "", nil
			}
			text := []rune(o.text)
			pos := 0
			for i, l := range strings.Split(o.text, "\n") {
				if i == w.line {
					pos += min(w.offset, len([]rune(l)))
					break
				}
				pos += len([]rune(l)) + 1
			}
			o.setCaret(min(pos, len(text)))
			sayNVDA(a, lineAtCaret(loc, text, nil, pos))
			return fmt.Sprintf("NVDA moved the caret of the field in %s to the review cursor and read the line there.", t.what), "", nil
		}
		messageNVDA(a, tr(a, "Move focus"))
		if o.focus == nil {
			if cur == t.focus {
				return fmt.Sprintf("NVDA's navigator object has focus already in %s: nothing changed.", t.what), "", nil
			}
			if o.field || o.press != "" {
				return fmt.Sprintf("NVDA tried to focus its navigator object in %s, a control the simulation doesn't move focus to that way: nothing changed.", t.what), "", nil
			}
			return fmt.Sprintf("NVDA tried to focus its navigator object in %s, which can't take focus.", t.what), "", nil
		}
		o.focus()
		return fmt.Sprintf("NVDA moved focus to its navigator object in %s.", t.what), "", nil
	case reviewActivate:
		o := t.objs[cur]
		messageNVDA(a, tr(a, "Activate"))
		if o.focus == nil && (cur != t.focus || o.press == "") {
			if cur != t.focus && (o.field || o.press != "") {
				return fmt.Sprintf("NVDA clicked its navigator object in %s, a control the simulation doesn't move focus to that way: nothing changed.", t.what), "", nil
			}
			return fmt.Sprintf("NVDA clicked its navigator object in %s, which does nothing: nothing changed.", t.what), "", nil
		}
		if o.focus != nil && cur != t.focus {
			o.focus()
		}
		if o.press == "" {
			return fmt.Sprintf("NVDA clicked its navigator object in %s: it has focus.", t.what), "", nil
		}
		return fmt.Sprintf("NVDA clicked its navigator object in %s, which pressed it.", t.what), o.press, nil
	case reviewModeNext, reviewModePrevious:
		return winSwitchMode(a, st, t, cur, cmd == reviewModeNext), "", nil
	case reviewFormatting:
		// NVDAObjectTextInfo gives no format fields.
		if repeats > 1 {
			return formattingResult(false, repeats), "", nil
		}
		messageNVDA(a, tr(a, "No formatting information"))
		return formattingResult(false, repeats), "", nil
	case reviewMarkStart, reviewMoveToMark, reviewCopy:
		return winCopyCommand(a, st, t, cur, cmd, repeats > 0), "", nil
	case reviewSelectionStart, reviewSelectionEnd:
		f := t.focus
		if f < 0 || !t.objs[f].field || t.objs[f].selStart == t.objs[f].selEnd || reviewModeOf(st) == reviewScreen {
			messageNVDA(a, tr(a, "No selection"))
			return "NVDA said there is no selection; the review cursor didn't move.", "", nil
		}
		o := t.objs[f]
		pos := o.selStart
		if cmd == reviewSelectionEnd {
			pos = o.selEnd - 1
		}
		w.id, w.inPage = o.id, false
		w.line, w.offset = runeLinePos([]rune(o.text), pos)
		sayNVDA(a, spellChar(a, []rune(strings.Split(o.text, "\n")[w.line]), w.offset)...)
		return fmt.Sprintf("NVDA's review cursor moved to the selection in %s and read its character: focus and the caret didn't move.", t.what), "", nil
	case reviewSymbol:
		char := ""
		if lines := winText(st, t, cur); w.line < len(lines) && w.offset >= 0 && w.offset < len(lines[w.line]) {
			char = string(lines[w.line][w.offset])
		}
		if symbolReplacement(a, char, "", repeats) {
			return browseableResult("the character at its review cursor and its symbol replacement"), "", nil
		}
		return "NVDA reported this; nothing changed, and the key didn't reach the page.", "", nil
	}
	return winReviewText(a, st, t, cur, cmd, repeats, moved), "", nil
}

// winReviewText runs a review cursor command over object cur's text.
func winReviewText(a *announcer, st *nvdaState, t *winTree, cur int, cmd reviewCommand, repeats int, moved string) string {
	w := &st.winNav
	lines := winText(st, t, cur)
	u := winWordUnit(st, t.objs[cur].field)
	if len(lines) == 0 {
		w.line, w.offset = 0, 0
		if cmd == reviewPreviousPage || cmd == reviewNextPage {
			reviewMessageNVDA(a, tr(a, "Movement by page not supported"))
			return moved
		}
		sayNVDA(a, tr(a, "blank"))
		return moved
	}
	last := len(lines) - 1
	w.line = max(0, min(w.line, last))
	w.offset = max(0, min(w.offset, len(lines[w.line])-1))
	sayLine := func(l int) {
		w.line, w.offset = l, 0
		if strings.TrimSpace(string(lines[l])) == "" {
			sayNVDA(a, tr(a, "blank"))
			return
		}
		sayNVDA(a, string(lines[l]))
	}
	text := lines[w.line]
	switch cmd {
	case reviewPreviousLine:
		if w.line == 0 {
			reviewMessageNVDA(a, tr(a, "Top"))
			sayLine(0)
		} else {
			sayLine(w.line - 1)
		}
	case reviewCurrentLine:
		// The review cursor stays (script_review_currentLine reads a copy).
		switch {
		case repeats > 0:
			saySpelling(a, string(text), repeats > 1)
		case strings.TrimSpace(string(text)) == "":
			sayNVDA(a, tr(a, "blank"))
		default:
			sayNVDA(a, string(text))
		}
	case reviewLineStart, reviewLineEnd:
		// The line cut at the review cursor, which stays (see lineCut).
		from, to := lineCut(cmd == reviewLineEnd, w.offset, len(text))
		cut := string(text[from:to])
		switch {
		case repeats > 0:
			saySpelling(a, cut, repeats > 1)
		case strings.TrimSpace(cut) == "":
			sayNVDA(a, tr(a, "blank"))
		default:
			sayNVDA(a, cut)
		}
	case reviewNextLine:
		if w.line == last {
			reviewMessageNVDA(a, tr(a, "Bottom"))
			sayLine(last)
		} else {
			sayLine(w.line + 1)
		}
	case reviewTop:
		sayLine(0)
	case reviewBottom:
		sayLine(last)
	case reviewPreviousCharacter:
		if w.offset == 0 {
			reviewMessageNVDA(a, tr(a, "Left"))
		} else {
			w.offset--
		}
		sayNVDA(a, spellChar(a, text, w.offset)...)
	case reviewCurrentCharacter:
		switch {
		case repeats == 0 || w.offset >= len(text):
			sayNVDA(a, spellChar(a, text, w.offset)...)
		case repeats == 1:
			saySpelling(a, string(text[w.offset]), true)
		default:
			c := text[w.offset]
			sayNVDA(a, strconv.Itoa(int(c))+",")
			saySpelling(a, "0x"+strconv.FormatInt(int64(c), 16), false)
		}
	case reviewNextCharacter:
		if w.offset+1 >= len(text) {
			reviewMessageNVDA(a, tr(a, "Right"))
		} else {
			w.offset++
		}
		sayNVDA(a, spellChar(a, text, w.offset)...)
	case reviewStartOfLine:
		w.offset = 0
		sayNVDA(a, spellChar(a, text, 0)...)
	case reviewEndOfLine:
		w.offset = max(0, len(text)-1)
		sayNVDA(a, spellChar(a, text, w.offset)...)
	case reviewCurrentWord:
		start, end := nvdaWordOffsets(u, text, w.offset)
		if repeats > 0 {
			saySpelling(a, wordText(text, start, end), repeats > 1)
		} else {
			sayNVDA(a, lineWordSpeech(a, text, start, end)...)
		}
	case reviewPreviousWord, reviewNextWord:
		// NVDA's words (nvdaWordOffsets), as reviewWord moves by them.
		forward := cmd == reviewNextWord
		cur, end := nvdaWordOffsets(u, text, w.offset)
		switch {
		case forward && end < len(text):
			w.offset = end
		case !forward && cur > 0 && len(text) > 0:
			w.offset, _ = nvdaWordOffsets(u, text, min(cur, len(text))-1)
		case forward && w.line < last:
			w.line, w.offset = w.line+1, 0
		case !forward && w.line > 0:
			w.line, w.offset = w.line-1, 0
			if prev := lines[w.line]; len(prev) > 0 {
				w.offset, _ = nvdaWordOffsets(u, prev, len(prev)-1)
			}
		case forward:
			reviewMessageNVDA(a, tr(a, "Bottom"))
		default:
			reviewMessageNVDA(a, tr(a, "Top"))
		}
		s, e := nvdaWordOffsets(u, lines[w.line], w.offset)
		sayNVDA(a, lineWordSpeech(a, lines[w.line], s, e)...)
	case reviewPreviousPage, reviewNextPage:
		reviewMessageNVDA(a, tr(a, "Movement by page not supported"))
	case reviewSayAll:
		st.sayAllScript, st.sayAllWaiting = true, sayAllNotWaiting
		if sayAllDropped(st, true) {
			stallSayAll(a, sayAllNotWaiting)
			return stalledResult(st, "its review cursor")
		}
		n := 0
		first := string(lines[w.line][min(w.offset, len(lines[w.line])):])
		for l := w.line; l <= last; l++ {
			s := string(lines[l])
			if l == w.line {
				s = first
			}
			w.line, w.offset = l, 0
			if strings.TrimSpace(s) == "" {
				continue
			}
			sayNVDA(a, s)
			n++
		}
		return fmt.Sprintf("NVDA read %d %s of its navigator object in %s with the review cursor's say all; focus didn't move.", n, plural(n, "line", "lines"), t.what)
	}
	return moved
}

// winSwitchMode is NVDA+Numpad7 / 1 in a window (review.nextMode): object,
// document and screen review, document review skipped where the navigator
// object has no tree interceptor (anywhere but a message window's
// document, see winDocReview).
func winSwitchMode(a *announcer, st *nvdaState, t *winTree, cur int, next bool) string {
	i := slices.IndexFunc(reviewModeLabels, func(m struct{ id, label string }) bool { return m.id == reviewModeOf(st) })
	step := 1
	if !next {
		step = -1
	}
	for i += step; i >= 0 && i < len(reviewModeLabels); i += step {
		if reviewModeLabels[i].id != reviewDocument || t.objs[cur].inDoc && len(t.docText) > 0 {
			break
		}
	}
	if i < 0 || i >= len(reviewModeLabels) {
		if next {
			reviewMessageNVDA(a, tr(a, "No next review mode"))
		} else {
			reviewMessageNVDA(a, tr(a, "No previous review mode"))
		}
		return "NVDA's review mode didn't change."
	}
	st.reviewMode = reviewModeLabels[i].id
	st.winNav.docMode = ""         // the review position moves to the navigator object
	nvdaBrailleAutoTether(a, true) // the user moved the navigator object
	winReviewAt(st, t, cur)
	label := reviewModeLabels[i].label
	reviewMessageNVDA(a, tr(a, label))
	lines := winText(st, t, cur)
	if len(lines) == 0 || strings.TrimSpace(string(lines[st.winNav.line])) == "" {
		sayNVDA(a, tr(a, "blank"))
	} else {
		sayNVDA(a, string(lines[st.winNav.line]))
	}
	return fmt.Sprintf("NVDA's review cursor is in %s now, in %s.", label, t.what)
}

// winCopyCommand is NVDA+F9, NVDA+Shift+F9 and NVDA+F10 in a window: the
// navigator object's text can't be selected there (object review), so
// NVDA+F10 says so and copies on its second press; an edit's text, and a
// message window's document in document review, can: it selects there.
func winCopyCommand(a *announcer, st *nvdaState, t *winTree, cur int, cmd reviewCommand, repeat bool) string {
	const done = "NVDA handled this with its review cursor; the key didn't reach the page."
	w := &st.winNav
	lines := winText(st, t, cur)
	var text []rune
	pos := 0
	for i, l := range lines {
		if i == w.line {
			pos = len(text) + min(w.offset, len(l))
		}
		text = append(text, l...)
		if i < len(lines)-1 {
			text = append(text, '\n')
		}
	}
	mode := reviewModeOf(st)
	m := w.mark
	// In document review the mark is in the document, wherever in it the
	// navigator object is.
	id := t.objs[cur].id
	if winDocReview(st, t, cur) {
		id = "document"
	}
	valid := m != nil && m.mode == mode && m.id == id && m.pos <= len(text)
	switch cmd {
	case reviewMarkStart:
		w.mark = &winMark{mode: mode, id: id, pos: pos}
		messageNVDA(a, tr(a, "Start marked"))
		return done
	case reviewMoveToMark:
		if !valid {
			reviewMessageNVDA(a, tr(a, "No start marker set"))
			return done
		}
		w.line, w.offset = runeLinePos(text, m.pos)
		sayNVDA(a, spellChar(a, text, min(m.pos, max(0, len(text)-1)))...)
		return done
	}
	switch {
	case !valid, repeat && !m.pressed:
		messageNVDA(a, tr(a, "No start marker set"))
		return done
	case repeat:
		s, e := min(m.pos, pos), min(max(m.pos, pos)+1, len(text))
		w.mark = nil
		if err := copyText(a, string(text[s:e])); err != nil {
			return done
		}
		return done
	case m.pressed:
		messageNVDA(a, tr(a, "Press twice to copy or reset the start marker"))
		return done
	}
	s, e := min(m.pos, pos), min(max(m.pos, pos)+1, len(text))
	if s >= e {
		messageNVDA(a, tr(a, "No text to copy"))
		w.mark = nil
		return done
	}
	m.pressed = true
	if o := t.objs[cur]; o.field && o.setSel != nil {
		// An edit's own TextInfo can select: this press selects the marked
		// range, the next copies it.
		old := selection{anchor: o.selStart, active: o.selEnd}
		speakSelectionChange(a, text, old, selection{anchor: s, active: e}, false)
		o.setSel(s, e)
		return done
	}
	if winDocReview(st, t, cur) && t.setDocSel != nil {
		// The browse mode document's selection, as on the page.
		speakSelectionChange(a, text, t.docSel, selection{anchor: s, active: e}, false)
		t.setDocSel(s, e)
		return done
	}
	messageNVDA(a, tr(a, "Can't select text, press twice to copy"))
	return done
}

// navToDocument moves the navigator object from Chrome's client pane to the
// page's document root, and says it.
func navToDocument(a *announcer, st *nvdaState) error {
	buf, err := vbufFor(a)
	if err != nil {
		return err
	}
	root := slices.IndexFunc(buf.nodes, func(n vbufNode) bool { return n.parent < 0 })
	if root < 0 {
		reviewMessageNVDA(a, tr(a, "No objects inside"))
		return nil
	}
	st.winNav.inPage = true
	nvdaBrailleAutoTether(a, true) // the user moved the navigator object
	reviewAt(a, st, buf, root)
	sayNVDA(a, preset.AnnounceNVDA(localeOf(a), settingsOf(a), objectElement(buf, root), nil)...)
	return nil
}

// navigateToFocusIn is NVDA+NumpadMinus's move back to the page's focus.
func navigateToFocusIn(a *announcer, st *nvdaState, buf *vbuf) {
	to := 0
	if a.last != nil {
		if n, ok := buf.byBackend[a.last.NodeID]; ok {
			to = n
		}
	}
	nvdaBrailleAutoTether(a, true) // the user moved the navigator object
	reviewAt(a, st, buf, to)
	sayNVDA(a, preset.AnnounceNVDA(localeOf(a), settingsOf(a), withDialogText(a, objectElement(buf, to)), nil)...)
}

// navUpToChrome is NVDA+Numpad8 from the page's document root: up into
// Chrome's window, to its client pane (simple review mode off) or the
// window, which NVDA says.
func navUpToChrome(a *announcer, st *nvdaState, simple bool) {
	t := chromeWindowTree(a, st)
	focusID := pageFocusID
	if t.focus >= 0 {
		focusID = t.objs[t.focus].id + t.focusTag
	}
	pane := t.objs[slices.IndexFunc(t.objs, func(o winObj) bool { return o.doc })].parent
	to := pane
	if simple {
		to = winSimpleParent(t, slices.IndexFunc(t.objs, func(o winObj) bool { return o.doc }))
	}
	st.winNav = winNavState{window: chromeWindowKey, focusID: focusID}
	nvdaBrailleAutoTether(a, true) // the user moved the navigator object
	winReviewAt(st, t, to)
	sayNVDA(a, preset.AnnounceNVDA(localeOf(a), settingsOf(a), t.objs[to].fe, nil)...)
}

// pageWindowReview is the page's review command when the navigator object
// is in Chrome's window above the page's document (st.winNav), with focus
// in the page: true with its result when it ran there. Focus come back to
// the page from a window, the navigator follows it there (followFocus).
func pageWindowReview(a *announcer, st *nvdaState, cmd reviewCommand, repeats int) (bool, string, error) {
	w := &st.winNav
	if w.window == "" {
		return false, "", nil
	}
	if w.focusID != pageFocusID || st.reviewStale {
		if focusedWindowTree(a, st) != nil || st.jsDialog != nil {
			return false, "", nil // the page's objects, from that window (inPage)
		}
		*w = winNavState{}
		if a.last != nil && nvdaSettingsOf(st).FollowFocus {
			st.nav, st.reviewStale = a.last.NodeID, true
		}
		return false, "", nil
	}
	if w.inPage {
		return false, "", nil
	}
	msg, _, err := windowReview(a, st, chromeWindowTree(a, st), cmd, repeats)
	return true, msg, err
}

// windowNVDAKey runs NVDA's review cursor and object navigation key k in
// the window with focus outside the page (NVDA's own, or Chrome's UI), with
// a.mu held: ok is false for another key, or with focus in the page. press
// is the key the window is to get next (NVDA+NumpadEnter pressed a
// control).
func windowNVDAKey(a *announcer, st *nvdaState, k key, repeats int) (msg, press string, ok bool, err error) {
	cmd := reviewCommandOf(k)
	if cmd == reviewNone || a.cdp == nil || modeOf(st) == action.NVDAModeSleep {
		return "", "", false, nil
	}
	t := focusedWindowTree(a, st)
	if t == nil {
		return "", "", false, nil
	}
	msg, press, err = windowReviewKey(a, st, t, cmd, repeats)
	return msg, press, true, err
}

// jsDialogReview runs review command cmd over jd's objects (jsDialogTree),
// with a.mu held, as jsDialogKeyLocked reports: what to report back, and
// when the click it made (NVDA+NumpadEnter) pressed a button that closes
// the dialog, whether it accepts it.
func jsDialogReview(a *announcer, jd *jsDialog, cmd reviewCommand, repeats int) (msg string, accept, closes bool) {
	msg, press, err := windowReviewKey(a, a.nvda, jsDialogTree(a, jd), cmd, repeats)
	if err != nil {
		return fmt.Sprintf("NVDA's command failed in %s: %v. Nothing changed.", dialogWhat(jd), err), false, false
	}
	if press == "" {
		return msg, false, false
	}
	pressed, accept, closes := jsDialogKeyLocked(a, jd, parseKey(press), 0)
	return msg + " " + pressed, accept, closes
}
