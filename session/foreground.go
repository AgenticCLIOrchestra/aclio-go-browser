package session

import (
	"fmt"
	"slices"
	"strings"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/nvdalocale"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// NVDA+B (globalCommands' script_speakForeground, "Reads all controls in
// the active window", speakOnDemand) reads the foreground object with say
// all over objects (sayAll.SayAllHandler.readObjects, startedFromScript):
// its _ObjectsReader walks the object, then its descendants depth first
// through simpleFirstChild / simpleNext (the simple, layout-skipping walk,
// whatever the simple review mode setting), and speaks each with
// OutputReason.SAYALL (preset.NVDASayAllObject), a CallbackCommand before
// it. When an object's speech starts, that callback moves the navigator
// object to it and queues the next one: so the next key, cancelling speech,
// stops the walk with the navigator on the last object reached, and a
// speech mode that drops the speech (off, beeps) never runs the callback,
// so the walk stalls after the first object. An object with nothing to
// speak never gets its callback spoken either (getObjectPropertiesSpeech
// prefixes it only to non-empty speech): the walk stops there.
//
// The foreground object is:
//   - in NVDA's own windows (its settings dialog and the message boxes it
//     opens, its message windows, Elements List, Find dialog and "0
//     matches" box, Exit dialog, "Factory Defaults Restored" box, screen
//     curtain warning), the window: the dialog, then its
//     controls in tab order, each after the containers it is in (a property
//     page, a grouping, a list) and, in a message box, the message's text;
//     a list's or tree's items are read with it. The navigator object moves
//     to each object read, in the window's object tree (winreview.go).
//   - while NVDA's menu is open, NVDA's hidden main frame: the menu is a
//     popup (#32768) that never becomes the foreground window (prePopup
//     raises the frame, GetForegroundWindow gives it). The simulation has no
//     objects for it: nothing is read.
//   - in Windows' Open dialog (filechooser.go), likewise its simulated
//     controls (File name, Open, Cancel), or its "File not found" box.
//   - in a JavaScript dialog, the dialog's own objects: the dialog, its
//     message (not in a prompt, where Chrome hides it), its field and its
//     buttons. In Chrome the dialog is tab-modal, inside the browser window,
//     which stays the foreground object: the simulation has none of the
//     window's other objects.
//   - otherwise Chrome's window (its top-level window, the accParent of
//     Chromium's root), as winreview.go's chromeWindowTree has it: the
//     window, "<title> - Google Chrome" (Role.WINDOW isn't silent), its
//     tool bar and the tool bar's controls in tree order (Back and Forward,
//     unavailable with no page to go to, Reload, the address bar with its
//     text, Downloads once the session has downloaded, the app menu button
//     "Chrome"), the find bar's field and buttons while it is open, then
//     the client pane, layout, which the simple walk skips, and the page's
//     document from its root on (review.go's simple walk over the buffer).
//     The simulation has none of Chrome's other objects (the tab strip, the
//     toolbar's extensions and profile buttons). The navigator object
//     moves to each object read, in Chrome's window (winreview.go) or on
//     the page, left on the page as NVDA+Numpad2 from the window leaves it.
//     With no page, the window and its tool bar alone. In browse mode the
//     root's speech, the root of a browse mode document not
//     passing keys through, has no text content. While keys pass through
//     (focus mode, or review mode entered from it), getObjectSpeech reads
//     the root's text content after "<title> document", in the same speech
//     sequence as its callback: the selection, "selected …"
//     (getPreselectedTextSpeech), when it isn't collapsed, else the line at
//     the caret (getTextInfoSpeech by line, reason CARET), as doctext.go's
//     docTextSpeech builds it. The editable top document (designMode,
//     editabledoc.go), which has no browse mode document here, is read
//     without it.

// objSayAllMark is where a say all over objects started: where its speech
// starts in the feed (a.said), and the navigator object and review cursor
// then. A key that cuts it off in the same batch, before any of it was
// heard, leaves them where they were (stopSayAll), as the caret's say all
// does its cursor.
type objSayAllMark struct {
	said        int
	nav         int
	review      cursorState
	reviewMode  string
	reviewStale bool
	winNav      winNavState
}

// restoreObjSayAll puts the navigator object and review cursor back where m
// has them.
func restoreObjSayAll(st *nvdaState, m *objSayAllMark) {
	st.nav, st.review, st.reviewMode, st.reviewStale, st.winNav = m.nav, m.review, m.reviewMode, m.reviewStale, m.winNav
}

// fgObject is an object of the foreground window as say all over objects
// reads it: the element NVDA speaks and, for the page's objects, its node
// in the buffer (-1 otherwise).
type fgObject struct {
	fe   *preset.FocusedElement
	node int
}

// foreground is the foreground window's objects, in say all order: what
// the window is, for the result, the objects, and the page's buffer when
// they are its objects (the navigator object then moves with the walk);
// rootText is the page's document root's text content (docTextSpeech),
// which its speech ends with while keys pass through ("" otherwise).
type foreground struct {
	what     string
	objs     []fgObject
	buf      *vbuf
	rootText string
	// tree is the window's objects outside the page, whose navigator
	// object moves with the walk (see winreview.go), nil for none.
	tree *winTree
	// inTree, for Chrome's window, is the index in tree of each of objs'
	// first len(inTree) objects, the window's own, before the page's.
	inTree []int
	// rootAt is the page's document root's index in objs (whose speech
	// rootText follows).
	rootAt int
}

// speakForegroundKey is NVDA+B: say all over the foreground window's
// objects (see above), and what to report back.
func speakForegroundKey(a *announcer, st *nvdaState) (string, error) {
	fg, ok, err := foregroundObjects(a, st)
	if err != nil {
		return "", err
	}
	if ok && fg.buf == nil && a.cdp != nil {
		fg.tree = focusedWindowTree(a, st)
	}
	if !ok {
		// No page: Chrome's window and its tool bar, no document.
		return readObjects(a, st, chromeForeground(a, st, nil)) + " There is no page, so there was no document to read." + chromeUnsimulated + " The key didn't reach the page.", nil
	}
	msg := readObjects(a, st, fg)
	if fg.buf != nil {
		msg += chromeUnsimulated
	}
	return msg + " The key didn't reach the page.", nil
}

// foregroundObjects is the foreground window's objects, false when there
// is none the simulation has (no page and none of NVDA's windows open).
func foregroundObjects(a *announcer, st *nvdaState) (foreground, bool, error) {
	loc := localeOf(a)
	switch {
	case st.curtain.dialog != nil:
		return foreground{what: "NVDA's screen curtain warning dialog", objs: curtainObjects(loc)}, true, nil
	case st.factoryUndo != nil:
		return foreground{what: "NVDA's \"Factory Defaults Restored\" message box", objs: factoryUndoObjects(loc)}, true, nil
	case st.nvdaMenu != nil:
		// NVDA's menu is a popup (#32768) that never becomes the foreground
		// window: prePopup raises NVDA's hidden main frame, which
		// GetForegroundWindow gives, and the simulation has no objects for it.
		return foreground{what: "NVDA's hidden main frame (the foreground window while NVDA's menu is open; the menu is a popup, never the foreground window)"}, true, nil
	case st.exitDialog != nil:
		return foreground{what: "NVDA's Exit dialog", objs: exitObjects(loc, st.exitDialog)}, true, nil
	case st.dialog != nil:
		return foreground{what: "NVDA's Elements List", objs: elementsListObjects(loc, st.dialog)}, true, nil
	case st.settingsPanel != nil:
		return foreground{what: settingsWindow(loc, st.settingsPanel).what, objs: settingsObjects(loc, st.settingsPanel)}, true, nil
	case st.notFound != "":
		return foreground{what: "NVDA's \"0 matches\" message box", objs: notFoundObjects(a)}, true, nil
	case st.find != nil:
		return foreground{what: "NVDA's Find dialog", objs: findObjects(loc, st.find)}, true, nil
	case st.message != nil && st.message.logViewer:
		return foreground{what: "NVDA's Log Viewer", objs: logViewerObjects(a, st.message)}, true, nil
	case st.message != nil:
		return foreground{what: "NVDA's message window", objs: messageObjects(a, st.message)}, true, nil
	case a.cdp == nil:
		return foreground{}, false, nil
	}
	buf, err := vbufFor(a)
	if err != nil {
		return foreground{}, false, err
	}
	fg := chromeForeground(a, st, buf)
	if passingThrough(st) && !st.noDoc && fg.rootAt >= 0 && buf.nodes[fg.objs[fg.rootAt].node].internal == "RootWebArea" {
		// getObjectSpeech drops the root's text content only while browse
		// mode is on.
		if text, ok := docTextSpeech(a, buf); ok {
			fg.rootText = text
		}
	}
	return fg, true, nil
}

// chromeUnsimulated is what the result says of Chrome's window's objects
// the simulation doesn't have.
const chromeUnsimulated = " Chrome's tab strip and its extensions and profile buttons are not simulated, so NVDA+B didn't read them."

// chromeForeground is Chrome's window's objects in say all order (see
// above): chromeWindowTree's, walked from the window through
// simpleFirstChild and simpleNext (the layout client pane skipped), and
// where the walk reaches the document, the page's objects in buf from its
// document root on; none of the page's with buf nil (no page).
func chromeForeground(a *announcer, st *nvdaState, buf *vbuf) foreground {
	t := chromeWindowTreeFor(a, st, buf)
	fg := foreground{what: "Chrome's window", buf: buf, tree: t, rootAt: -1}
	var walk func(i int)
	walk = func(i int) {
		if t.objs[i].doc {
			if buf != nil {
				if page := pageObjects(buf); len(page) > 0 {
					fg.rootAt = len(fg.objs)
					fg.objs = append(fg.objs, page...)
				}
			}
			return
		}
		fg.objs = append(fg.objs, fgObject{fe: t.objs[i].fe, node: -1})
		fg.inTree = append(fg.inTree, i)
		for c := winSimpleEdgeChild(t, i, false); c >= 0; c = winFindSimpleNext(t, c, false, true, false) {
			walk(c)
		}
	}
	walk(0)
	for _, o := range fg.objs[len(fg.inTree):] {
		withDialogText(a, o.fe) // an alert's or dialog's message text, as its description
	}
	return fg
}

// passingThrough reports whether NVDA's browse mode document passes keys
// through (treeInterceptor.passThrough): focus mode, or review mode entered
// from it.
func passingThrough(st *nvdaState) bool {
	switch modeOf(st) {
	case action.NVDAModeFocus:
		return true
	case action.NVDAModeReview:
		return st.before == action.NVDAModeFocus
	}
	return false
}

// fgObjectSpeech is what say all over objects speaks for fg's i-th object:
// its speech, the page's document root's followed by the root's text
// content when it has some (rootText), in the same utterance.
func fgObjectSpeech(st *nvdaState, loc *nvdalocale.Locale, set *preset.NVDASettings, fg foreground, i int) []string {
	items := sayAllObjectSpeech(st, loc, set, fg.objs[i].fe)
	if i == fg.rootAt && fg.rootText != "" && len(items) > 0 {
		items = append(items, fg.rootText)
	}
	return items
}

// readObjects reads fg's objects as say all over objects does (see above),
// spoken in on-demand speech mode too (startedFromScript, speakOnDemand),
// and returns what to report back.
func readObjects(a *announcer, st *nvdaState, fg foreground) string {
	loc, set := localeOf(a), settingsOf(a)
	st.sayAllScript, st.sayAllWaiting = true, sayAllNotWaiting
	st.sayAllChunks = nil
	nav := "the navigator object moving to each as its speech started"
	switch {
	case fg.buf == nil && fg.tree != nil:
		nav = "focus didn't move, the navigator object moving to each as its speech started"
	case fg.buf == nil:
		nav = "focus didn't move, and the simulation has no navigator object for that window, so it didn't move either"
	}
	if len(fg.objs) == 0 {
		return "NVDA+B reads " + fg.what + ", which the simulation has no objects for, so NVDA read nothing."
	}
	if sayAllDropped(st, true) {
		// speech.speak still gets the first object's speech, which NVDA+X
		// then repeats (pre_speech), and drops it (off) or beeps once
		// (beeps): its callback never runs, so nothing follows it.
		sayNVDA(a, fgObjectSpeech(st, loc, set, fg, 0)...)
		return "NVDA+B started say all over the objects of " + fg.what + ". " + stalledResult(st, "the navigator object")
	}
	st.objSayAllMark = &objSayAllMark{said: len(a.said), nav: st.nav, review: st.review, reviewMode: st.reviewMode, reviewStale: st.reviewStale, winNav: st.winNav}
	read, last := 0, -1
	onDemand(st, func() {
		for i := range fg.objs {
			items := fgObjectSpeech(st, loc, set, fg, i)
			if len(items) == 0 {
				break // no speech, so no callback: the walk stops
			}
			st.sayAllChunks = append(st.sayAllChunks, len(a.said))
			sayNVDA(a, items...)
			read, last = read+1, i
		}
	})
	switch {
	case last < 0:
	case last < len(fg.inTree):
		// One of Chrome's window's own objects.
		winSync(a, st, fg.tree)
		nvdaBrailleAutoTether(a, true)
		winReviewAt(st, fg.tree, fg.inTree[last]) // api.setNavigatorObject
	case fg.buf != nil:
		if fg.inTree != nil {
			// Into the page from Chrome's window, as NVDA+Numpad2 from it
			// goes (navToDocument).
			winSync(a, st, fg.tree)
			st.winNav.inPage = true
		}
		nvdaBrailleAutoTether(a, true)
		reviewAt(a, st, fg.buf, fg.objs[last].node) // api.setNavigatorObject
	case fg.tree != nil:
		// The n-th look-alike of the object read, by position.
		lf, n := fg.objs[last].fe, 0
		for _, o := range fg.objs[:last] {
			if o.fe != nil && lf != nil && o.fe.NodeID == lf.NodeID && roleOf(o.fe) == roleOf(lf) && derefString(o.fe.Name) == derefString(lf.Name) {
				n++
			}
		}
		if i := fg.tree.findNth(lf, n); i >= 0 {
			winSync(a, st, fg.tree)
			nvdaBrailleAutoTether(a, true)
			winReviewAt(st, fg.tree, i) // api.setNavigatorObject
		}
	}
	msg := fmt.Sprintf("NVDA read %d %s of %s with say all over objects (NVDA+B): %s", read, plural(read, "object", "objects"), fg.what, nav)
	if read < len(fg.objs) {
		msg += fmt.Sprintf("; it stopped before the %s object, which has nothing NVDA speaks, so say all never got to the next", ordinalWord(read+1))
	}
	msg += "."
	if fg.inTree != nil {
		if fg.buf != nil {
			msg += " NVDA reads Chrome's whole window: the window, its tool bar's controls (and the find bar's while it is open), then the page's document from its root on."
		} else {
			msg += " NVDA read Chrome's window and its tool bar's controls."
		}
		if last >= 0 {
			msg += " The navigator object is on the last object read (NVDA+Numpad5 says it)."
		}
	}
	return msg + " A key in the same batch cuts it off, as any say all."
}

// plural is one or other by n.
func plural(n int, one, other string) string {
	if n == 1 {
		return one
	}
	return other
}

// ordinalWord is n as "1st", "2nd", "3rd", "4th", ….
func ordinalWord(n int) string {
	suffix := "th"
	switch {
	case n%100 >= 11 && n%100 <= 13:
	case n%10 == 1:
		suffix = "st"
	case n%10 == 2:
		suffix = "nd"
	case n%10 == 3:
		suffix = "rd"
	}
	return fmt.Sprintf("%d%s", n, suffix)
}

// pageObjects are the page's objects in say all order, from its document
// root on: each object, then its simple children (sayAll's
// _ObjectsReader.walk over simpleFirstChild and simpleNext).
func pageObjects(buf *vbuf) []fgObject {
	if len(buf.nodes) == 0 {
		return nil
	}
	root := slices.IndexFunc(buf.nodes, func(n vbufNode) bool { return n.parent < 0 })
	if root < 0 {
		return nil
	}
	var out []fgObject
	var walk func(n int)
	walk = func(n int) {
		fe := objectElement(buf, n)
		fe.TableCell = buf.nodes[n].field.Cell
		out = append(out, fgObject{fe: fe, node: n})
		for c := simpleEdgeChild(buf, n, false); c >= 0; c = findSimpleNext(buf, c, false, true, false) {
			walk(c)
		}
	}
	walk(root)
	return out
}

// windowObjects are the objects of one of NVDA's windows (or a dialog of
// Chrome's or Windows'), in say all order: root, then each of ctls after
// the containers it is in that weren't read yet (its Context past the
// window, ctls' first item, which root is), layout containers (an unnamed
// grouping) skipped as the simple walk skips them.
func windowObjects(root *preset.FocusedElement, ctls ...*preset.FocusedElement) []fgObject {
	out := []fgObject{{fe: root, node: -1}}
	var open []preset.ContextItem
	for _, c := range ctls {
		ctx := c.Context
		if len(ctx) > 0 {
			ctx = ctx[1:]
		}
		i := 0
		for i < len(open) && i < len(ctx) && open[i].Role == ctx[i].Role && open[i].Name == ctx[i].Name {
			i++
		}
		for _, it := range ctx[i:] {
			if fe := containerElement(it); !layoutContainer(it) {
				out = append(out, fgObject{fe: fe, node: -1})
			}
		}
		open = ctx
		fe := *c
		fe.Context = nil
		out = append(out, fgObject{fe: &fe, node: -1})
	}
	return out
}

// layoutContainer reports whether container it is layout to NVDA's simple
// walk (presType's rules): unnamed and without a description, a grouping,
// property page or pane.
func layoutContainer(it preset.ContextItem) bool {
	switch it.Role {
	case "", "generic", "none", "presentation":
		return true
	case "group", "region", "tabpanel":
		return it.Name == "" && it.Description == ""
	}
	return false
}

// containerElement is container it as an object NVDA speaks.
func containerElement(it preset.ContextItem) *preset.FocusedElement {
	role, name := it.Role, it.Name
	fe := &preset.FocusedElement{Role: &role, Name: &name, AXState: it.State}
	if it.Description != "" {
		desc := it.Description
		fe.Description = &desc
	}
	return fe
}

// windowRoot is the window control fe is in (its Context's first item), as
// an object.
func windowRoot(fe *preset.FocusedElement) *preset.FocusedElement {
	if len(fe.Context) == 0 {
		return &preset.FocusedElement{}
	}
	return containerElement(fe.Context[0])
}

// textObject is a static text object showing text (a message box's
// message), which NVDA speaks by its name alone (STATICTEXT's role is
// silent).
func textObject(text string) *preset.FocusedElement {
	return &preset.FocusedElement{Name: &text}
}

// settingsObjects are NVDA's settings dialog's objects, or a message box's
// it opened: the dialog, the categories list and its items, the shown
// panel (a property page) with its controls, each in its grouping, a check
// list with its items, a disabled control unavailable, then OK and Cancel.
func settingsObjects(loc *nvdalocale.Locale, d *settingsPanel) []fgObject {
	root, ctls := settingsControls(loc, d)
	return windowObjects(root, ctls...)
}

// settingsControls are settingsObjects' window and controls.
func settingsControls(loc *nvdalocale.Locale, d *settingsPanel) (*preset.FocusedElement, []*preset.FocusedElement) {
	at := func(focus int) *settingsPanel {
		c := *d
		c.focus, c.msg, c.menu = focus, nil, nil
		if focus != d.focus {
			c.spinText = nil
		}
		return &c
	}
	if m := d.msg; m != nil {
		var buttons []*preset.FocusedElement
		for _, no := range []bool{false, true} {
			if no && !m.yesNo {
				break
			}
			mm := *m
			mm.no = no
			c := *d
			c.msg = &mm
			buttons = append(buttons, settingsControlElement(loc, &c))
		}
		return windowRoot(buttons[0]), append([]*preset.FocusedElement{textObject(m.text)}, buttons...)
	}
	if d.profiles != nil {
		return profilesControls(loc, d) // see profilesdialog.go
	}
	if d.gestures != nil {
		return gesturesControls(loc, d) // see gesturesdialog.go
	}
	var ctls []*preset.FocusedElement
	if !ownDialog(d) {
		for _, kind := range panelKinds(d) {
			c := at(panelCategories)
			c.kind = kind
			ctls = append(ctls, settingsControlElement(loc, c))
		}
	}
	for i, ctl := range d.ctls {
		if !ctlShown(d, ctl) {
			continue // a driver setting the synthesizer hasn't: no control
		}
		disabled := ctl.enabled != nil && !ctl.enabled(d)
		// A speech dictionary dialog's list, with its items (the list
		// alone when it has none), and its entry dialog's radio buttons,
		// the one chosen checked.
		// The symbol pronunciation dialog's list, with the items it lists.
		if sd := d.symbols; ctl.kind == ctlReport && sd != nil && len(symbolsListed(sd)) > 0 {
			for j := range symbolsListed(sd) {
				c := at(i)
				c.sel = slices.Clone(d.sel)
				c.sel[i] = j
				ctls = append(ctls, settingsControlElement(loc, c))
			}
			continue
		}
		if ctl.kind == ctlReport && d.dict != nil && len(d.dict.entries) > 0 {
			for j := range d.dict.entries {
				c := at(i)
				c.sel = slices.Clone(d.sel)
				c.sel[i] = j
				dd := *d.dict
				dd.selected = d.dict.selected && j == d.sel[i]
				c.dict = &dd
				ctls = append(ctls, settingsControlElement(loc, c))
			}
			continue
		}
		if ctl.kind == ctlRadioBox {
			for j := range ctl.choices {
				c := at(i)
				c.vals = slices.Clone(d.vals)
				c.vals[i] = j
				fe := settingsControlElement(loc, c)
				if j != d.vals[i] {
					checked := "false"
					fe.Checked = &checked
				}
				ctls = append(ctls, fe)
			}
			continue
		}
		if ctl.kind == ctlCheckList {
			for j := range ctl.choices {
				c := at(i)
				c.sel = slices.Clone(d.sel)
				c.sel[i] = j
				fe := settingsControlElement(loc, c)
				fe.Disabled = disabled
				ctls = append(ctls, fe)
			}
			continue
		}
		fe := settingsControlElement(loc, at(i))
		fe.Disabled = disabled
		ctls = append(ctls, fe)
	}
	ok := settingsControlElement(loc, at(panelOK))
	ctls = append(ctls, ok, settingsControlElement(loc, at(panelCancel)))
	return windowRoot(ok), ctls
}

// elementsListObjects are the Elements List's objects: the dialog, the
// Type grouping with its radio buttons, the tree with its items (those its
// expanded items show), the Filter by edit, and its buttons, Activate and
// Move to unavailable when disabled.
func elementsListObjects(loc *nvdalocale.Locale, d *elementsList) []fgObject {
	root, ctls := elementsListControls(loc, d)
	return windowObjects(root, ctls...)
}

// elementsListControls are elementsListObjects' window and controls.
func elementsListControls(loc *nvdalocale.Locale, d *elementsList) (*preset.FocusedElement, []*preset.FocusedElement) {
	at := func(focus listControl) *elementsList {
		c := *d
		c.focus = focus
		return &c
	}
	var ctls []*preset.FocusedElement
	for i := range elementTypes {
		c := at(ctlRadio)
		c.kind = i
		fe := controlElement(loc, c)
		if i != d.kind {
			checked := "false"
			fe.Checked = &checked
		}
		ctls = append(ctls, fe)
	}
	shown := 0
	for _, i := range d.shown {
		visible := true
		for p := d.treeUp[i]; p >= 0; p = d.treeUp[p] {
			visible = visible && d.expanded[p]
		}
		if !visible {
			continue
		}
		c := at(ctlTree)
		c.selected = i
		ctls = append(ctls, controlElement(loc, c))
		shown++
	}
	if shown == 0 {
		c := at(ctlTree)
		c.selected = -1
		ctls = append(ctls, controlElement(loc, c))
	}
	ctls = append(ctls, controlElement(loc, at(ctlFilter)))
	activate, move := controlElement(loc, at(ctlActivate)), controlElement(loc, at(ctlMove))
	activate.Disabled, move.Disabled = !canActivate(d), !canMove(d)
	cancel := controlElement(loc, at(ctlCancel))
	ctls = append(ctls, activate, move, cancel)
	return windowRoot(cancel), ctls
}

// findObjects are the Find dialog's objects: the dialog, its text field (in
// its combo box with the search history on), Case sensitive, OK and Cancel.
func findObjects(loc *nvdalocale.Locale, d *findDialog) []fgObject {
	var ctls []*preset.FocusedElement
	for _, f := range []findControl{findText, findCase, findOK, findCancel} {
		c := *d
		c.focus = f
		ctls = append(ctls, findElement(loc, &c))
	}
	return windowObjects(windowRoot(ctls[len(ctls)-1]), ctls...)
}

// notFoundObjects are the "0 matches" message box's: the dialog, its
// message and OK.
func notFoundObjects(a *announcer) []fgObject {
	ok := notFoundElement(a)
	return windowObjects(windowRoot(ok), textObject(a.nvda.notFound), ok)
}

// exitObjects are the Exit dialog's: the dialog, its combo box, OK and
// Cancel.
func exitObjects(loc *nvdalocale.Locale, d *exitDialog) []fgObject {
	var ctls []*preset.FocusedElement
	for _, f := range []exitControl{exitChoice, exitOK, exitCancel} {
		c := *d
		c.focus = f
		ctls = append(ctls, exitElement(loc, &c))
	}
	return windowObjects(windowRoot(ctls[0]), ctls...)
}

// factoryUndoObjects are the "Factory Defaults Restored" message box's: the
// dialog, its message, OK and Undo.
func factoryUndoObjects(loc *nvdalocale.Locale) []fgObject {
	ok, undo := factoryUndoElement(loc, &factoryUndoBox{}), factoryUndoElement(loc, &factoryUndoBox{undo: true})
	return windowObjects(windowRoot(ok), textObject(nvdalocale.T(loc, "", undoBoxText)), ok, undo)
}

// curtainObjects are the screen curtain warning dialog's: the dialog, its
// message, its check box, Yes and No.
func curtainObjects(loc *nvdalocale.Locale) []fgObject {
	root, ctls := curtainControls(loc)
	return windowObjects(root, ctls...)
}

// curtainControls are curtainObjects' window and controls.
func curtainControls(loc *nvdalocale.Locale) (*preset.FocusedElement, []*preset.FocusedElement) {
	d := &curtainDialog{warn: true}
	var ctls []*preset.FocusedElement
	for _, f := range []curtainControl{curtainCheck, curtainYes, curtainNo} {
		c := *d
		c.focus = f
		ctls = append(ctls, curtainElement(loc, &c))
	}
	return windowRoot(ctls[0]), append([]*preset.FocusedElement{textObject(nvdalocale.T(loc, "", curtainWarnText))}, ctls...)
}

// messageObjects are a message window's objects: the dialog, its document
// (whose root speaks no text content in browse mode), the document's
// lines, then Copy and Close.
func messageObjects(a *announcer, m *browseableMsg) []fgObject {
	loc := localeOf(a)
	str := func(s string) *string { return &s }
	dialog, document := "dialog", "document"
	out := []fgObject{
		{fe: &preset.FocusedElement{Role: &dialog, Name: str(m.title)}, node: -1},
		{fe: &preset.FocusedElement{Role: &document, Name: str(m.title)}, node: -1},
	}
	for _, l := range m.lines {
		out = append(out, fgObject{fe: textObject(l), node: -1})
	}
	label := nvdalocale.T(loc, "", "&Copy")
	name, _ := stripAccel(label)
	button := "button"
	copyButton := &preset.FocusedElement{Role: &button, Name: &name}
	copyButton.KeyShortcuts = accelOf(label)
	return append(out, fgObject{fe: copyButton, node: -1},
		fgObject{fe: &preset.FocusedElement{Role: &button, Name: str(nvdalocale.T(loc, "", "Close"))}, node: -1})
}

// logViewerObjects are the Log Viewer's objects: its frame (a silent role,
// so its name alone), then its read-only multi-line edit, read at its
// caret's line (its selection, when it has one).
func logViewerObjects(a *announcer, m *browseableMsg) []fgObject {
	title, textbox := logViewerTitle, "textbox"
	text := strings.Join(m.lines, "\n")
	edit := &preset.FocusedElement{Role: &textbox, Value: &text}
	edit.ReadOnly, edit.Multiline = true, true
	edit.Caret = &preset.FieldCaret{Selected: string(messageSelectedText(m)), Line: m.lines[messageCaretLine(m)]}
	return []fgObject{{fe: &preset.FocusedElement{Name: &title}, node: -1}, {fe: edit, node: -1}}
}

// jsDialogObjects are a JavaScript dialog's own objects: the dialog, its
// message (hidden from assistive technology in a prompt), its field and
// its buttons; or the Open dialog's (see filechooser.go): the dialog, File
// name, Open and Cancel, or its "File not found" box's.
func jsDialogObjects(jd *jsDialog) []fgObject {
	at := func(f jsControl) *preset.FocusedElement {
		c := *jd
		c.focus = f
		return jsDialogElement(&c)
	}
	if jd.kind == fileChooserKind && jd.focus == jsMessageOK {
		ok := at(jsMessageOK)
		return windowObjects(windowRoot(ok), textObject(jd.errorBox), ok)
	}
	var ctls []*preset.FocusedElement
	if jd.kind != "prompt" && jd.kind != fileChooserKind && jd.message != "" {
		ctls = append(ctls, textObject(jd.message))
	}
	for _, f := range jsDialogControls(jd) {
		ctls = append(ctls, at(f))
	}
	return windowObjects(windowRoot(at(jsOK)), ctls...)
}

// jsDialogForeground is NVDA+B in a JavaScript dialog or the Open dialog,
// with a.mu held: say all over the dialog's objects, and what to report
// back.
func jsDialogForeground(a *announcer, jd *jsDialog) string {
	st := a.nvda
	if modeOf(st) == action.NVDAModeSleep {
		return fmt.Sprintf("NVDA is asleep: it read nothing, and %s is still open.", dialogWhat(jd))
	}
	what := dialogWhat(jd)
	msg := readObjects(a, st, foreground{what: what, objs: jsDialogObjects(jd), tree: jsDialogTree(a, jd)})
	if jd.kind == colorChooserKind && jd.mac {
		msg += " Only the Colors panel's simulated controls (the Red, Green and Blue sliders, Hex Color #) are read; its other AppKit controls aren't simulated."
	} else if jd.kind == colorChooserKind {
		msg += " Only the Color dialog's simulated controls (OK, Cancel, Red:, Green:, Blue:) are read; its other Windows controls aren't simulated."
	} else if jd.kind == printPreviewKind {
		msg += " Only the print preview's simulated controls (" + printPreviewControlNames(jd) + ") are read; the rest of its page (its other settings, the preview) isn't simulated."
	} else if jd.kind != fileChooserKind {
		msg += " In Chrome the dialog is inside the browser window, which stays the foreground window NVDA reads; the simulation has none of that window's other objects, so NVDA read the dialog's own."
	} else {
		msg += " Only the Open dialog's simulated controls (File name, Open, Cancel) are read; its other Windows controls aren't simulated."
	}
	return msg + fmt.Sprintf(" %s is still open, and the key didn't reach the page.", strings.ToUpper(what[:1])+what[1:])
}

// sayAllObjectSpeech is what NVDA says for obj in say all over objects, and
// updates what getPropertiesSpeech keeps in _speechState: the tree or list
// item level (oldTreeLevel), which goes first when it changed, and the
// table cell (oldTableID, oldRowNumber, oldColumnNumber), whose row and
// column are said as they changed. Focus speech after say all starts from
// the last object read.
func sayAllObjectSpeech(st *nvdaState, loc *nvdalocale.Locale, set *preset.NVDASettings, obj *preset.FocusedElement) []string {
	fe := *obj
	fe.TrackTreeLevel, fe.LastTreeLevel = true, st.treeLevel
	items := preset.NVDASayAllObject(loc, set, &fe, &st.cell)
	if len(items) > 0 {
		st.treeLevel = preset.NVDATreeLevelAfter(set, &fe, st.treeLevel)
	}
	return items
}
