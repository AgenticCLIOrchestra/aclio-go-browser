package session

import (
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/agenticcliorchestra/aclio-go-browser/nvdalocale"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// NVDA's Input Gestures dialog (gui/inputGestures.py's InputGesturesDialog),
// a window of NVDA's own: its menu's Preferences > Input gestures...
// (onInputGesturesCommand, popupSettingsDialog) and the
// activateInputGesturesDialog script (blockAction.when(MODAL_DIALOG_OPEN)).
// It runs on the settings dialog's machinery (settingspanel.go: its
// controls, focus, message boxes and report commands; nvdawindow.go: NVDA's
// global commands work in it as in NVDA's other windows), a settingsPanel
// whose gestures is set. Opening it while it is open goes back to it
// (MultiInstanceErrorWithDialog); opening it alongside another of NVDA's
// windows isn't simulated.
//
// It lists the scripts a gesture can be given here, those
// NVDASettings.Gestures binds (preset.NVDAGestureItems' quick navigation,
// preset.NVDAGlobalScripts), not NVDA's other scripts, whose keys aren't
// simulated as bindable (preset.Validate refuses them), nor the "Emulated
// system keyboard keys" category. Titled "Input Gestures", its controls, in
// tab order:
//   - "&Filter by:" (pgettext "inputGestures"), an edit: typing in it
//     unselects the tree and lists the scripts whose name holds every word
//     typed (an AND of words, ignoring case), a category then read
//     "{category} ({n} result)" or "({n} results)"; the categories are
//     collapsed, but all expanded when 10 or fewer scripts are listed
//     (doRefresh with postFilter).
//   - The tree (_GesturesTree, a wx.TreeCtrl with no label), focused as the
//     dialog opens (postInit): the categories (strxfrm's order; here
//     case-folded), Browse mode's quick navigation among them
//     (SCRCAT_BROWSEMODE), each script under its category by its
//     description ("moves to the next article"), its gestures under it as
//     "{main} ({source})": "NVDA+shift+j (keyboard, all layouts)", "j
//     (desktop keyboard)" (getDisplayTextForIdentifier). NVDA reads a tree
//     view item: its name, collapsed or expanded when it has children, its
//     level when it changed and its place among its siblings. Taking the
//     focus with nothing selected, the tree selects its first item (Windows'
//     tree view does). The arrows, Home and End move; Right arrow expands
//     an item or goes to its first child, Left arrow collapses it or goes to
//     its parent. Delete removes the selected gesture (onCharHook, NVDA
//     2026.3). Enter (EVT_TREE_ITEM_ACTIVATED), the Applications key and
//     Shift+F10 pop up its context menu (onContextMenu, NVDA 2026.3): "&Add"
//     on a script, "C&hange" and "&Remove" on a gesture, nothing on a
//     category. Its type-ahead search isn't simulated.
//   - "&Add" (enabled on a script), "C&hange" and "&Remove" (on a gesture),
//     none while a gesture is being entered (_refreshButtonState), and
//     "Reset to factory &defaults".
//
// Then OK and Cancel. Add (onAdd) puts a pending "Enter input gesture:"
// item last under the script, selected and focused, and waits for a key:
// the next key that isn't a modifier on its own is taken (inputCore's
// captureFunc, before any of NVDA's commands, input help's too, and
// before the dialog: Tab, Enter and Escape are taken as well; only sleep
// mode's keys aren't). A key has two normalized ids, the layout's and every
// layout's ("kb(desktop):j", "kb:j"; normalizeGestureIdentifier sorts the
// parts: "kb:alt+j+nvda"), so a popup menu names both ("j (desktop
// keyboard)", "j (keyboard, all layouts)"): Enter chooses one, Escape (or
// Enter with none highlighted) the first. The gesture then takes the
// pending item's place, selected and focused. A key the script already has
// opens "Gesture already assigned", "This gesture is already assigned to
// this script.", after which the dialog waits for a key again. Change
// (onChange) takes the selected gesture away and waits for its
// replacement; Remove (onRemove) takes it away, its next sibling (or the
// one before, or the script) selected. Reset to factory defaults asks
// first ("Reset gestures", Yes and No, No the default); Yes clears the
// user's gestures and saves them at once (before OK), the tree listing all
// the scripts again, unfiltered.
//
// OK (commitChanges) saves the gestures removed and added to gestures.ini:
// NVDASettings.Gestures here, which browse mode, input help and NVDA's
// global commands read from the next key on, as one from the preset. A key
// another script had is the new script's (a key binds one script here).
// NVDA+Control+R and factory defaults keep them (resetConfiguration reloads
// gestures.ini as it is), and configuration profiles don't hold them. A
// layout's gesture ("kb(laptop):j") works in that layout only. Saving never
// fails here: "Error saving user defined gestures" isn't simulated. Cancel
// (Escape, when no gesture is being entered) drops the changes. Either way
// NVDA speaks the document's focus again.
//
// VoiceOver hears none of it, and reads no NVDASettings.

// gestureCat is one of the tree's categories (_CategoryVM): its name's
// message (in context ctx) and its scripts, by their names' order.
type gestureCat struct {
	name, ctx string
	scripts   []*gestureScript
}

// gestureScript is one of the tree's scripts (_ScriptVM): its name, as
// Gestures names it, its description in the dialog's language (its display
// name), its gestures (normalized ids, as listed), those added and removed
// since the dialog opened, and whether a gesture is being entered for it
// (its pending item, last under it).
type gestureScript struct {
	script, display string
	gestures        []string
	added, removed  []string
	pending         bool
}

// gestureNode is a tree item, by its place: its category's, its script's
// (-1 for a category) and its gesture's (-1 for a script; the pending item
// is len(gestures)). cat is -1 for no item.
type gestureNode struct{ cat, script, gesture int }

// noGestureNode is no item selected.
var noGestureNode = gestureNode{-1, -1, -1}

// gesturesMenu is a popup menu over the dialog: the tree's context menu, or
// the menu of a key's ids (choice). sel is its highlighted item (-1 none).
type gesturesMenu struct {
	choice bool
	labels []string
	ids    []string                    // choice: the ids, in the labels' order
	acts   []func(a *announcer) string // the context menu's items
	sel    int
	script *gestureScript // choice: the script the key goes to
}

// gesturesDialog is the open Input Gestures dialog.
type gesturesDialog struct {
	st       *nvdaState
	all      []*gestureCat
	filtered []*gestureCat
	filterOn bool
	// expanded are the expanded items, by their place ("2", "2.5"), as a
	// virtual tree keeps them.
	expanded map[string]bool
	sel      gestureNode
	// capturing: a key is awaited (captureFunc set) for pending, the script
	// whose gesture is being entered (isExpectingNewGesture).
	capturing bool
	pending   *gestureScript
	menu      *gesturesMenu
}

// The dialog's controls, by index.
const (
	gestFilter = iota
	gestTree
	gestAdd
	gestChange
	gestRemove
	gestReset
)

// gesturesCtls are InputGesturesDialog's controls, in tab order (OK and
// Cancel after them).
var gesturesCtls = func() []panelCtl {
	busy := func(d *settingsPanel) bool { return d.gestures.pending != nil }
	onGesture := func(d *settingsPanel) bool {
		n := d.gestures.sel
		return !busy(d) && n.cat >= 0 && n.gesture >= 0
	}
	return []panelCtl{
		{kind: ctlEdit, label: "&Filter by:", labelCtx: "inputGestures", get: noGet, set: noSet, changed: gesturesFilterChanged},
		{kind: ctlTreeView, get: noGet, set: noSet},
		{kind: ctlButton, label: "&Add", get: noGet, set: noSet, act: gesturesAdd, enabled: func(d *settingsPanel) bool {
			n := d.gestures.sel
			return !busy(d) && n.cat >= 0 && n.script >= 0 && n.gesture < 0
		}},
		{kind: ctlButton, label: "C&hange", get: noGet, set: noSet, act: gesturesChange, enabled: onGesture},
		{kind: ctlButton, label: "&Remove", get: noGet, set: noSet, act: gesturesRemove, enabled: onGesture},
		{kind: ctlButton, label: "Reset to factory &defaults", get: noGet, set: noSet, act: gesturesReset},
	}
}()

// NodeIDs of the dialog's objects.
const (
	nodeGestOK       = 760
	nodeGestCancel   = 761
	nodeGestMenu     = 762
	nodeGestTree     = 89999   // the tree, with no item
	nodeGestControl  = 90000   // + a control's index * 100
	nodeGestItem     = 5000000 // + the category's place * 100000 + (the script's + 1) * 100 + the gesture's + 1
	nodeGestMenuItem = 6000000 // + the item's place
)

// The dialog's messages.
const (
	gesturesTitle     = "Input Gestures"
	gesturePendingMsg = "Enter input gesture:"
	gestureAssigned   = "This gesture is already assigned to this script."
	gestureResetAsk   = "Are you sure you want to reset all gestures to their factory defaults?\n\n" +
		"\t\t\tAll of your user defined gestures, whether previously set or defined during this session, will be lost.\n" +
		"\t\t\tThis cannot be undone."
)

// gesturesOpen reports whether the Input Gestures dialog is open in st.
func gesturesOpen(st *nvdaState) bool {
	return st.settingsPanel != nil && st.settingsPanel.gestures != nil
}

// gesturesCommand is gui's onInputGesturesCommand (the menu's item, the
// activateInputGesturesDialog script): the dialog, unless it is open
// already (focus goes back to it) or another of NVDA's windows is (opening
// it alongside isn't simulated). It returns the result.
func gesturesCommand(a *announcer, buf *vbuf) string {
	st := a.nvda
	if gesturesOpen(st) {
		where := returnFocus(a, buf)
		return "NVDA's Input Gestures dialog is already open: NVDA went back to " + where + "."
	}
	if nvdaWindowOpen(st) || st.message != nil {
		return "NVDA would open its Input Gestures dialog alongside " + nvdaWindowName(st) + ", which isn't simulated: nothing was opened, back in " + returnFocus(a, buf) + "."
	}
	openGesturesDialog(a)
	return gesturesOpened(st.settingsPanel)
}

// openGesturesDialog opens the dialog on the gestures st's settings bind,
// focus on the tree (its first category, selected as it takes the focus).
func openGesturesDialog(a *announcer) {
	st := a.nvda
	gd := &gesturesDialog{st: st, expanded: map[string]bool{}, sel: noGestureNode}
	gd.all = gestureCats(localeOf(a), nvdaSettingsOf(st).Gestures)
	d := &settingsPanel{pages: map[settingsPanelKind]*settingsPage{}, base: panelSettingsOf(st), voiceDict: voiceDictFile(st), gestures: gd, nvda: st}
	setDictPage(d, dictPage{ctls: gesturesCtls, vals: make([]int, len(gesturesCtls)), texts: make([]string, len(gesturesCtls)),
		sel: make([]int, len(gesturesCtls)), focus: gestTree})
	st.settingsPanel = d
	saySettingsControl(a, d)
}

// gesturesOpened is the result for the agent of opening d.
func gesturesOpened(d *settingsPanel) string {
	n := 0
	for _, c := range d.gestures.all {
		n += len(c.scripts)
	}
	return "NVDA's Input Gestures dialog is open (" + strconv.Itoa(len(d.gestures.all)) + " categories, " + strconv.Itoa(n) +
		" scripts a key can be given here; the user's gestures are NVDASettings.Gestures): keys go to it (Tab and Shift+Tab between the Filter by edit, " +
		"the tree, the Add, Change, Remove and Reset to factory defaults buttons, OK and Cancel; in the tree the arrows move, Right arrow expands, " +
		"Left arrow collapses, Delete removes a gesture, Enter or the Applications key opens its context menu (Add, Change, Remove); " +
		"Add waits for the next key and binds it to the selected script; OK saves the gestures, Escape is Cancel)."
}

// gestureCats are the tree's categories, in the order NVDA sorts them, each
// with its scripts (sorted by their names in loc), each with the gestures
// gestures gives it (normalized, sorted).
func gestureCats(loc *nvdalocale.Locale, gestures map[string]string) []*gestureCat {
	byCat := map[[2]string]*gestureCat{}
	add := func(script, display string) {
		name, ctx := preset.NVDAScriptCategory(script)
		c := byCat[[2]string{name, ctx}]
		if c == nil {
			c = &gestureCat{name: name, ctx: ctx}
			byCat[[2]string{name, ctx}] = c
		}
		c.scripts = append(c.scripts, &gestureScript{script: script, display: display})
	}
	for _, item := range preset.NVDAGestureItems {
		name := strings.ToUpper(item[:1]) + item[1:]
		add("next"+name, gestureDoc(loc, item, true))
		add("previous"+name, gestureDoc(loc, item, false))
	}
	for _, s := range preset.NVDAGlobalScripts {
		add(s, globalScriptDoc(loc, s))
	}
	fold := func(s string) string { return strings.ToLower(s) }
	cats := slices.Collect(maps.Values(byCat))
	slices.SortFunc(cats, func(x, y *gestureCat) int {
		return strings.Compare(fold(nvdalocale.T(loc, x.ctx, x.name)), fold(nvdalocale.T(loc, y.ctx, y.name)))
	})
	ids := slices.Sorted(maps.Keys(gestures))
	for _, c := range cats {
		slices.SortStableFunc(c.scripts, func(x, y *gestureScript) int { return strings.Compare(fold(x.display), fold(y.display)) })
		for _, s := range c.scripts {
			for _, id := range ids {
				if gestures[id] == s.script {
					if n := normalizeGestureID(id); !slices.Contains(s.gestures, n) {
						s.gestures = append(s.gestures, n)
					}
				}
			}
		}
	}
	return cats
}

// normalizeGestureID is Gestures key g as NVDA normalizes it
// (normalizeGestureIdentifier): lower case, its parts sorted ("kb:NVDA+shift+j"
// is "kb:j+nvda+shift"), Control "control", with its layout, if any.
func normalizeGestureID(g string) string {
	layout, k := parseGestureID(g)
	return gestureIDFor(layout, k)
}

// gestureIDFor is key k's normalized id for layout ("" for every layout).
func gestureIDFor(layout string, k key) string {
	parts := strings.Split(gestureID(k), "+")
	for i, p := range parts {
		if p == "ctrl" {
			parts[i] = "control"
		}
	}
	slices.Sort(parts)
	src := "kb:"
	if layout != "" {
		src = "kb(" + layout + "):"
	}
	return src + strings.Join(parts, "+")
}

// capturedGestureIDs are pressed's normalized ids as NVDA's gesture has them
// (KeyboardInputGesture.identifiers): the keyboard layout NVDA runs with's,
// then every layout's.
func capturedGestureIDs(st *nvdaState, pressed key) []string {
	layout := string(st.layout)
	if layout == "" {
		layout = string(preset.NVDAKeyboardDesktop)
	}
	return []string{gestureIDFor(layout, pressed), gestureIDFor("", pressed)}
}

// gestureDisplay is gesture id as the dialog shows it in loc
// (_formatGesture): "{main} ({source})", main as NVDA names the keys
// ("NVDA+shift+j", "down arrow"), source "keyboard, all layouts" or
// "desktop keyboard".
func gestureDisplay(loc *nvdalocale.Locale, id string) string {
	layout, k := parseGestureID(id)
	b := strings.ToLower(k.base)
	for pw := range keyLabels {
		if strings.ToLower(pw) == b || playwrightKeyNames[strings.ToLower(pw)] == b {
			k.base = pw // keyDisplayName reads Playwright's names
			break
		}
	}
	source := nvdalocale.T(loc, "", "keyboard, all layouts")
	if layout != "" {
		source = nvdalocale.TF(loc, "", "%s keyboard", nvdalocale.T(loc, "", layout))
	}
	main := keyDisplayName(loc, k)
	if k.base == "Insert" {
		// kb:insert is the Insert key itself (the passed second press of the NVDA
		// key, no NVDA modifier), named "insert" (mainKeyName), not "NVDA".
		main = strings.TrimSuffix(main, "NVDA") + nvdalocale.T(loc, "", keyLabels["Insert"])
	}
	return nvdalocale.TNamed(loc, "", "{main} ({source})", map[string]string{"main": main, "source": source})
}

// gesturesListed are the categories the tree lists: those the filter keeps,
// all without one.
func gesturesListed(gd *gesturesDialog) []*gestureCat {
	if gd.filterOn {
		return gd.filtered
	}
	return gd.all
}

// nodeKey is item n's key in expanded.
func nodeKey(n gestureNode) string {
	if n.script < 0 {
		return strconv.Itoa(n.cat)
	}
	return strconv.Itoa(n.cat) + "." + strconv.Itoa(n.script)
}

// nodeChildren is how many children item n has (OnGetChildrenCount).
func nodeChildren(gd *gesturesDialog, n gestureNode) int {
	cats := gesturesListed(gd)
	switch {
	case n.cat < 0:
		return len(cats)
	case n.script < 0:
		return len(cats[n.cat].scripts)
	case n.gesture < 0:
		s := cats[n.cat].scripts[n.script]
		if s.pending {
			return len(s.gestures) + 1
		}
		return len(s.gestures)
	}
	return 0
}

// nodeText is item n's text in loc (OnGetItemText).
func nodeText(loc *nvdalocale.Locale, gd *gesturesDialog, n gestureNode) string {
	c := gesturesListed(gd)[n.cat]
	if n.script < 0 {
		name := nvdalocale.T(loc, c.ctx, c.name)
		if !gd.filterOn {
			return name
		}
		return nvdalocale.TNNamed(loc, "", "{category} ({nbResults} result)", "{category} ({nbResults} results)", len(c.scripts),
			map[string]string{"category": name, "nbResults": strconv.Itoa(len(c.scripts))})
	}
	s := c.scripts[n.script]
	if n.gesture < 0 {
		return s.display
	}
	if n.gesture >= len(s.gestures) {
		return nvdalocale.T(loc, "", gesturePendingMsg)
	}
	return gestureDisplay(loc, s.gestures[n.gesture])
}

// visibleNodes are the tree's items its expanded items show, in order.
func visibleNodes(gd *gesturesDialog) []gestureNode {
	var out []gestureNode
	for ci, c := range gesturesListed(gd) {
		cn := gestureNode{ci, -1, -1}
		out = append(out, cn)
		if !gd.expanded[nodeKey(cn)] {
			continue
		}
		for si := range c.scripts {
			sn := gestureNode{ci, si, -1}
			out = append(out, sn)
			if !gd.expanded[nodeKey(sn)] {
				continue
			}
			for gi := range nodeChildren(gd, sn) {
				out = append(out, gestureNode{ci, si, gi})
			}
		}
	}
	return out
}

// nodeParent is item n's parent (noGestureNode for a category).
func nodeParent(n gestureNode) gestureNode {
	switch {
	case n.gesture >= 0:
		return gestureNode{n.cat, n.script, -1}
	case n.script >= 0:
		return gestureNode{n.cat, -1, -1}
	}
	return noGestureNode
}

// nodeAt is the child i of item n.
func nodeAt(n gestureNode, i int) gestureNode {
	switch {
	case n.cat < 0:
		return gestureNode{i, -1, -1}
	case n.script < 0:
		return gestureNode{n.cat, i, -1}
	}
	return gestureNode{n.cat, n.script, i}
}

// nodeIndex is item n's place among its siblings.
func nodeIndex(n gestureNode) int {
	switch {
	case n.gesture >= 0:
		return n.gesture
	case n.script >= 0:
		return n.script
	}
	return n.cat
}

// nodeLevel is item n's level in the tree (1 for a category).
func nodeLevel(n gestureNode) int {
	switch {
	case n.gesture >= 0:
		return 3
	case n.script >= 0:
		return 2
	}
	return 1
}

// selectGestureNode selects item n, expanding its ancestors (doRefresh's
// focus).
func selectGestureNode(gd *gesturesDialog, n gestureNode) {
	for p := nodeParent(n); p.cat >= 0; p = nodeParent(p) {
		gd.expanded[nodeKey(p)] = true
	}
	gd.sel = n
}

// clampGestureSelection keeps the selection on an item the tree has after
// a refresh (RefreshItems, which drops the last children an item lost):
// the item at its place, else the sibling before it, else its parent.
func clampGestureSelection(gd *gesturesDialog) {
	n := gd.sel
	for n.cat >= 0 {
		count := nodeChildren(gd, nodeParent(n))
		if i := nodeIndex(n); i < count {
			break
		} else if count > 0 {
			n = nodeAt(nodeParent(n), count-1)
			break
		}
		n = nodeParent(n)
	}
	gd.sel = n
}

// selectedScript is the script of the selected item (nil on a category or
// no item).
func selectedScript(gd *gesturesDialog) *gestureScript {
	n := gd.sel
	if n.cat < 0 || n.script < 0 {
		return nil
	}
	return gesturesListed(gd)[n.cat].scripts[n.script]
}

// gesturesFocusTree selects the tree's first item when it has the focus
// with none selected, as Windows' tree view does as it takes the focus.
func gesturesFocusTree(d *settingsPanel) {
	gd := d.gestures
	if d.msg == nil && gd.menu == nil && d.focus == gestTree && gd.sel.cat < 0 && len(gesturesListed(gd)) > 0 {
		gd.sel = gestureNode{0, -1, -1}
	}
}

// gesturesFilter is the filter (filter): the scripts whose display name has
// every word of text, ignoring case (all of them for ""), the tree
// unselected and collapsed, its categories expanded when 10 or fewer
// scripts are listed.
func gesturesFilter(gd *gesturesDialog, text string) {
	gd.sel = noGestureNode // onFilterChange's Unselect
	gd.expanded = map[string]bool{}
	gd.filterOn, gd.filtered = text != "", nil
	if text == "" {
		return
	}
	words := strings.Split(strings.ToLower(text), " ")
	count := 0
	for _, c := range gd.all {
		var kept []*gestureScript
		for _, s := range c.scripts {
			name := strings.ToLower(s.display)
			if !slices.ContainsFunc(words, func(w string) bool { return !strings.Contains(name, w) }) {
				kept = append(kept, s)
			}
		}
		if len(kept) > 0 {
			gd.filtered = append(gd.filtered, &gestureCat{name: c.name, ctx: c.ctx, scripts: kept})
			count += len(kept)
		}
	}
	if count <= 10 {
		for i := range gd.filtered {
			gd.expanded[strconv.Itoa(i)] = true
		}
	}
}

// gesturesFilterChanged is the filter edit's text changing (onFilterChange).
func gesturesFilterChanged(d *settingsPanel) { gesturesFilter(d.gestures, d.texts[gestFilter]) }

// gesturesWindowName is d's window for the agent.
func gesturesWindowName(*settingsPanel) string { return "NVDA's Input Gestures dialog" }

// gesturesControlElement is d's focus (the Input Gestures dialog's control,
// or its popup menu's) as NVDA sees it, in loc.
func gesturesControlElement(loc *nvdalocale.Locale, d *settingsPanel) *preset.FocusedElement {
	str := func(s string) *string { return &s }
	num := func(n int) *int { return &n }
	gd := d.gestures
	if m := gd.menu; m != nil {
		return gesturesMenuElement(loc, m)
	}
	ctx := []preset.ContextItem{{Role: "dialog", Name: nvdalocale.T(loc, "", gesturesTitle)}}
	switch d.focus {
	case panelOK:
		return &preset.FocusedElement{Role: str("button"), Name: str(nvdalocale.T(loc, "", "OK")), NodeID: nodeGestOK, Context: ctx}
	case panelCancel:
		return &preset.FocusedElement{Role: str("button"), Name: str(nvdalocale.T(loc, "", "Cancel")), NodeID: nodeGestCancel, Context: ctx}
	case gestTree:
		n := gd.sel
		if n.cat < 0 {
			return &preset.FocusedElement{Role: str("tree"), NodeID: nodeGestTree, Context: ctx}
		}
		size := nodeChildren(gd, nodeParent(n))
		pos := nodeIndex(n) + 1
		fe := &preset.FocusedElement{Role: str("treeitem"), Name: str(nodeText(loc, gd, n)),
			NodeID:   nodeGestItem + n.cat*100000 + (n.script+1)*100 + n.gesture + 1,
			PosInSet: num(pos), SetSize: num(size), NVDAPosInSet: pos, NVDASetSize: size,
			Context: append(ctx, preset.ContextItem{Role: "tree"})}
		fe.Level = num(nodeLevel(n))
		if nodeChildren(gd, n) > 0 {
			x := gd.expanded[nodeKey(n)]
			fe.Expanded = &x
		}
		return fe
	}
	c := d.ctls[d.focus]
	label := ctlLabel(loc, c)
	name, _ := stripAccel(label)
	fe := &preset.FocusedElement{Name: str(name), NodeID: nodeGestControl + d.focus*100, Context: ctx}
	fe.KeyShortcuts = accelOf(label)
	switch c.kind {
	case ctlButton:
		fe.Role = str("button")
	case ctlEdit:
		fe.Role, fe.Value = str("textbox"), str(d.texts[d.focus])
	}
	return fe
}

// gesturesMenuElement is popup menu m's focus as NVDA sees it, in loc: the
// menu, named "context" (as every popup menu of NVDA's is: appModules'
// nvda.py), or its highlighted item, its access key with it.
func gesturesMenuElement(loc *nvdalocale.Locale, m *gesturesMenu) *preset.FocusedElement {
	str := func(s string) *string { return &s }
	menu := preset.ContextItem{Role: "menu", Name: "context"}
	if m.sel < 0 {
		return &preset.FocusedElement{Role: str("menu"), Name: str("context"), NodeID: nodeGestMenu}
	}
	label := m.labels[m.sel]
	name := label
	if !m.choice {
		label = nvdalocale.T(loc, "", label)
		name, _ = stripAccel(label)
	}
	fe := &preset.FocusedElement{Role: str("menuitem"), Name: str(name), NodeID: nodeGestMenuItem + m.sel, Context: []preset.ContextItem{menu}}
	if !m.choice {
		if k := menuAccessKey(label); k != "" {
			fe.KeyShortcuts = str(k)
		}
	}
	return fe
}

// gesturesControls are the window's objects, as gesturesControlElement
// makes them: the filter, the tree's items its expanded items show (the
// tree alone when it has none), the buttons, a disabled one unavailable,
// then OK and Cancel.
func gesturesControls(loc *nvdalocale.Locale, d *settingsPanel) (*preset.FocusedElement, []*preset.FocusedElement) {
	at := func(focus int) *settingsPanel {
		c := *d
		gd := *d.gestures
		gd.menu = nil
		c.focus, c.msg, c.gestures = focus, nil, &gd
		return &c
	}
	var ctls []*preset.FocusedElement
	for i, ctl := range d.ctls {
		if i == gestTree {
			vis := visibleNodes(d.gestures)
			if len(vis) == 0 {
				c := at(i)
				c.gestures.sel = noGestureNode
				ctls = append(ctls, gesturesControlElement(loc, c))
			}
			for _, n := range vis {
				c := at(i)
				c.gestures.sel = n
				ctls = append(ctls, gesturesControlElement(loc, c))
			}
			continue
		}
		fe := gesturesControlElement(loc, at(i))
		fe.Disabled = ctl.enabled != nil && !ctl.enabled(d)
		ctls = append(ctls, fe)
	}
	ok := gesturesControlElement(loc, at(panelOK))
	return windowRoot(ok), append(ctls, ok, gesturesControlElement(loc, at(panelCancel)))
}

// sayGesturesMenu says the popup menu's focus as NVDA speaks a focus
// change: the menu ("context menu") as it opens, then its items.
func sayGesturesMenu(a *announcer, d *settingsPanel) {
	fe := gesturesMenuElement(localeOf(a), d.gestures.menu)
	var prev *preset.FocusedElement
	if fe.NodeID != nodeGestMenu {
		prev = &preset.FocusedElement{Context: fe.Context}
	}
	sayNVDA(a, preset.AnnounceNVDA(localeOf(a), settingsOf(a), fe, prev)...)
	d.last = fe
}

// closeGesturesMenu closes the popup menu, focus back on the tree, which
// NVDA speaks as focus coming back to the dialog.
func closeGesturesMenu(a *announcer, d *settingsPanel) {
	d.gestures.menu = nil
	d.focus, d.last = gestTree, nil
	saySettingsControl(a, d)
}

// gesturesKey handles k in the dialog before the settings dialog's
// machinery does (a popup menu's keys, the tree's); ok is false for a key
// it leaves to it.
func gesturesKey(a *announcer, d *settingsPanel, k key) (string, bool) {
	gd := d.gestures
	if gd.menu != nil {
		return gesturesMenuKey(a, d, k), true
	}
	if d.focus != gestTree {
		return "", false
	}
	name := gesturesWindowName(d)
	vis := visibleNodes(gd)
	at := slices.Index(vis, gd.sel)
	move := func(i int) (string, bool) {
		if len(vis) == 0 {
			return name + ": the tree is empty (the filter keeps no script).", true
		}
		i = max(0, min(i, len(vis)-1))
		if vis[i] == gd.sel {
			return name + ": no more items that way in the tree.", true
		}
		gd.sel = vis[i]
		saySettingsControl(a, d)
		return name + ": selected another item in the tree.", true
	}
	shiftF10 := k.shift && !k.ctrl && !k.alt && !k.nvda && !k.meta && k.base == "F10"
	if !k.plain() && !shiftF10 {
		return "", false
	}
	switch k.base {
	case "ArrowDown":
		return move(at + 1)
	case "ArrowUp":
		return move(at - 1)
	case "Home":
		return move(0)
	case "End":
		return move(len(vis) - 1)
	case "ArrowLeft", "ArrowRight":
		n := gd.sel
		if n.cat < 0 {
			return move(0)
		}
		open := gd.expanded[nodeKey(n)]
		kids := nodeChildren(gd, n)
		switch {
		case k.base == "ArrowLeft" && n.gesture < 0 && kids > 0 && open:
			gd.expanded[nodeKey(n)] = false
			saySettingsControl(a, d)
			return name + ": collapsed the item.", true
		case k.base == "ArrowLeft" && nodeParent(n).cat >= 0:
			gd.sel = nodeParent(n)
			saySettingsControl(a, d)
			return name + ": selected the item's parent.", true
		case k.base == "ArrowRight" && n.gesture < 0 && kids > 0 && !open:
			gd.expanded[nodeKey(n)] = true
			saySettingsControl(a, d)
			return name + ": expanded the item.", true
		case k.base == "ArrowRight" && n.gesture < 0 && kids > 0:
			return move(at + 1)
		}
		return name + ": nothing to move to.", true
	case "Delete":
		// onCharHook: Delete removes a gesture, evt.Skip() leaving the key
		// to the tree, where it does nothing.
		if gd.sel.cat >= 0 && gd.sel.gesture >= 0 && gd.pending == nil {
			return gesturesRemove(a, d), true
		}
		return name + ": Delete does nothing here (it removes a gesture, and a gesture isn't selected).", true
	case "Enter", "Applications", "ContextMenu", "F10":
		if k.base == "F10" && !shiftF10 {
			return "", false
		}
		return gesturesContextMenu(a, d), true
	case "Tab", "Escape":
		return "", false
	}
	if singleChar(k) || k.base == "Space" || k.base == "PageUp" || k.base == "PageDown" {
		return name + ": that key isn't simulated in the tree (its type-ahead search and paging): nothing happened. The arrows, Home and End move in it; the Filter by edit (Alt+F) narrows it.", true
	}
	return "", false
}

// gesturesContextMenu is the tree's context menu (onContextMenu): Add on a
// script, Change and Remove on a gesture; on a category, or with nothing
// selected, it is empty, and nothing pops up.
func gesturesContextMenu(a *announcer, d *settingsPanel) string {
	gd := d.gestures
	n := gd.sel
	m := &gesturesMenu{sel: -1}
	if n.cat >= 0 && gd.pending == nil {
		switch {
		case n.script >= 0 && n.gesture < 0:
			m.labels, m.acts = append(m.labels, "&Add"), append(m.acts, func(a *announcer) string { return gesturesAdd(a, d) })
		case n.gesture >= 0:
			m.labels = append(m.labels, "C&hange", "&Remove")
			m.acts = append(m.acts, func(a *announcer) string { return gesturesChange(a, d) }, func(a *announcer) string { return gesturesRemove(a, d) })
		}
	}
	if len(m.labels) == 0 {
		return gesturesWindowName(d) + ": the selected item's context menu is empty (a category can't be given a gesture), so nothing popped up."
	}
	gd.menu = m
	sayGesturesMenu(a, d)
	return gesturesWindowName(d) + ": its context menu popped up, no item highlighted (Down arrow moves to its items: " + strings.Join(menuNames(m), ", ") +
		"; Enter or an item's letter chooses one, Escape closes it)."
}

// menuNames are m's items' labels, without "&".
func menuNames(m *gesturesMenu) []string {
	var out []string
	for _, l := range m.labels {
		n, _ := stripAccel(l)
		out = append(out, n)
	}
	return out
}

// gesturesMenuKey handles k in the popup menu: the arrows (wrapping), Home
// and End move, Enter chooses the highlighted item, an item's access letter
// chooses it, Escape closes the menu. The ids' menu chooses its first id
// when it closes with none chosen (_addCaptured).
func gesturesMenuKey(a *announcer, d *settingsPanel, k key) string {
	gd := d.gestures
	m := gd.menu
	n := len(m.labels)
	moveTo := func(i int) string {
		m.sel = i
		sayGesturesMenu(a, d)
		return "NVDA's Input Gestures dialog's popup menu: moved to another item."
	}
	switch {
	case !k.plain() && !(k.alt && singleChar(k)):
		return "NVDA's Input Gestures dialog's popup menu is open: that key does nothing there, and it didn't reach the page."
	case k.base == "ArrowDown":
		return moveTo((m.sel + 1) % n)
	case k.base == "ArrowUp":
		if m.sel < 0 {
			return moveTo(n - 1)
		}
		return moveTo((m.sel - 1 + n) % n)
	case k.base == "Home":
		return moveTo(0)
	case k.base == "End":
		return moveTo(n - 1)
	case k.base == "Escape" || k.base == "Enter" && m.sel < 0:
		gd.menu = nil
		if m.choice {
			return gestureChosen(a, d, m.script, m.ids[0])
		}
		closeGesturesMenu(a, d)
		return "NVDA closed the context menu without choosing an item, back in its Input Gestures dialog's tree."
	case k.base == "Enter":
		return gesturesMenuChoose(a, d, m.sel)
	case singleChar(k) && !m.choice:
		r := strings.ToLower(k.base)
		for i, l := range m.labels {
			if strings.ToLower(menuAccessKey(nvdalocale.T(localeOf(a), "", l))) == r {
				return gesturesMenuChoose(a, d, i)
			}
		}
		return "NVDA's Input Gestures dialog's popup menu: no item has that letter."
	}
	return "NVDA's Input Gestures dialog's popup menu is open: that key does nothing there, and it didn't reach the page."
}

// gesturesMenuChoose chooses the popup menu's item i, closing it.
func gesturesMenuChoose(a *announcer, d *settingsPanel, i int) string {
	gd := d.gestures
	m := gd.menu
	gd.menu = nil
	if m.choice {
		return gestureChosen(a, d, m.script, m.ids[i])
	}
	d.focus, d.last = gestTree, nil // the menu closes, focus back on the tree
	return m.acts[i](a)
}

// startGestureCapture is onAdd and onChange's end: a pending item last
// under the selected item's script, selected and focused, and the next key
// awaited.
func startGestureCapture(a *announcer, d *settingsPanel, s *gestureScript) {
	gd := d.gestures
	s.pending = true
	gd.pending, gd.capturing = s, true
	n := gd.sel
	selectGestureNode(gd, gestureNode{n.cat, n.script, len(s.gestures)})
	gd.expanded[nodeKey(gestureNode{n.cat, n.script, -1})] = true
	d.focus = gestTree
	saySettingsControl(a, d)
}

// gesturesAdd is Add (onAdd), for the selected script.
func gesturesAdd(a *announcer, d *settingsPanel) string {
	gd := d.gestures
	s := selectedScript(gd)
	if s == nil || gd.sel.gesture >= 0 || gd.pending != nil {
		return gesturesWindowName(d) + ": Add is disabled: select a script first."
	}
	startGestureCapture(a, d, s)
	return gesturesWindowName(d) + ": Add put \"Enter input gesture:\" under " + strconv.Quote(s.display) + " (" + s.script +
		"): NVDA now takes the next key you press (any key but a modifier on its own, Tab, Enter and Escape too) as the gesture, then asks which of its ids to use."
}

// gesturesChange is Change (onChange): the selected gesture taken away,
// its replacement awaited.
func gesturesChange(a *announcer, d *settingsPanel) string {
	gd := d.gestures
	n := gd.sel
	s := selectedScript(gd)
	if s == nil || n.gesture < 0 || n.gesture >= len(s.gestures) || gd.pending != nil {
		return gesturesWindowName(d) + ": Change is disabled: select a gesture first."
	}
	old := s.gestures[n.gesture]
	removeScriptGesture(s, old)
	gd.sel = gestureNode{n.cat, n.script, -1}
	startGestureCapture(a, d, s)
	return gesturesWindowName(d) + ": Change took " + strconv.Quote(gestureDisplay(nil, old)) + " from " + strconv.Quote(s.display) +
		" and put \"Enter input gesture:\" in its place: NVDA now takes the next key you press as its replacement."
}

// removeScriptGesture takes gesture id from s (removeGesture): one added
// since the dialog opened is simply dropped, another one's removal noted.
func removeScriptGesture(s *gestureScript, id string) {
	if i := slices.Index(s.added, id); i >= 0 {
		s.added = slices.Delete(s.added, i, i+1)
	} else if !slices.Contains(s.removed, id) {
		s.removed = append(s.removed, id)
	}
	s.gestures = slices.DeleteFunc(s.gestures, func(g string) bool { return g == id })
}

// gesturesRemove is Remove (onRemove) and Delete: the selected gesture
// taken away, the tree refreshed with the focus on it.
func gesturesRemove(a *announcer, d *settingsPanel) string {
	gd := d.gestures
	n := gd.sel
	s := selectedScript(gd)
	if s == nil || n.gesture < 0 || n.gesture >= len(s.gestures) || gd.pending != nil {
		return gesturesWindowName(d) + ": Remove is disabled: select a gesture first."
	}
	old := s.gestures[n.gesture]
	removeScriptGesture(s, old)
	clampGestureSelection(gd)
	d.focus = gestTree // doRefresh's SetFocus
	saySettingsControl(a, d)
	return gesturesWindowName(d) + ": removed " + strconv.Quote(gestureDisplay(nil, old)) + " from " + strconv.Quote(s.display) +
		" (saved by OK); focus is on the tree."
}

// gestureCaptured is the dialog's capture function (_addGestureCaptor) for
// pressed: a modifier on its own is no gesture, and the wait goes on;
// another key ends it, and NVDA pops up the menu of its ids.
func gestureCaptured(a *announcer, pressed key, passed bool) string {
	st := a.nvda
	d := st.settingsPanel
	gd := d.gestures
	if !passed && loneModifier(st, pressed) {
		return "NVDA's Input Gestures dialog is waiting for a gesture: a modifier on its own isn't one (press it with another key). Nothing happened, and the key didn't reach the page."
	}
	gd.capturing = false
	if passed && pressed.base == "NVDA" {
		pressed.base = "Insert" // the passed press is the Insert key; NVDA has no kb:nvda
	}
	ids := capturedGestureIDs(st, pressed)
	m := &gesturesMenu{choice: true, ids: ids, sel: -1, script: gd.pending}
	for _, id := range ids {
		m.labels = append(m.labels, gestureDisplay(localeOf(a), id))
	}
	gd.menu = m
	sayGesturesMenu(a, d)
	return "NVDA's Input Gestures dialog took this key as the gesture for " + strconv.Quote(gd.pending.display) + " (" + gd.pending.script +
		"); the key didn't reach the page. A popup menu asks which of its ids to use: " + strconv.Quote(m.labels[0]) + " (" + ids[0] +
		", only in this keyboard layout) or " + strconv.Quote(m.labels[1]) + " (" + ids[1] +
		", in every layout); Down arrow moves to them and Enter chooses one, Escape takes the first."
}

// gesturesCapturing is the Input Gestures dialog waiting for a key in st,
// if it is (inputCore's captureFunc).
func gesturesCapturing(st *nvdaState) bool {
	return gesturesOpen(st) && st.settingsPanel.gestures.capturing && st.settingsPanel.msg == nil
}

// gestureChosen is _addChoice: gesture id for s, in place of its pending
// item, selected and focused; one s has already opens "Gesture already
// assigned", after which the wait for a key starts again (_reenterPending).
func gestureChosen(a *announcer, d *settingsPanel, s *gestureScript, id string) string {
	gd := d.gestures
	loc := localeOf(a)
	n := gd.sel
	if slices.Contains(s.gestures, id) {
		openPanelMessage(a, d, &panelMessage{title: nvdalocale.T(loc, "", "Gesture already assigned"), text: nvdalocale.T(loc, "", gestureAssigned),
			after: func(bool) string {
				gd.capturing = true
				selectGestureNode(gd, gestureNode{n.cat, n.script, len(s.gestures)})
				d.focus, d.last = gestTree, nil
				saySettingsControl(a, d)
				return "NVDA closed its \"Gesture already assigned\" message box and waits for a key again: \"Enter input gesture:\" is selected, and the next key you press is taken."
			}})
		return "NVDA didn't add " + strconv.Quote(gestureDisplay(nil, id)) + ": its \"Gesture already assigned\" message box says \"" + gestureAssigned + "\" (Enter closes it, and NVDA waits for another key)."
	}
	s.pending = false
	gd.pending = nil
	if i := slices.Index(s.removed, id); i >= 0 {
		s.removed = slices.Delete(s.removed, i, i+1)
	} else {
		s.added = append(s.added, id)
	}
	s.gestures = append(s.gestures, id)
	selectGestureNode(gd, gestureNode{n.cat, n.script, len(s.gestures) - 1})
	d.focus, d.last = gestTree, nil
	saySettingsControl(a, d)
	return "NVDA gave " + strconv.Quote(s.display) + " (" + s.script + ") the gesture " + strconv.Quote(gestureDisplay(nil, id)) + " (" + id +
		"), selected and focused in the tree; OK saves it to NVDASettings.Gestures, Cancel drops it."
}

// gesturesReset is Reset to factory defaults (onReset): asked first ("Reset
// gestures", No the default); Yes clears the user's gestures and saves
// them at once, the tree rebuilt and listing every script again.
func gesturesReset(a *announcer, d *settingsPanel) string {
	loc := localeOf(a)
	st := a.nvda
	gd := d.gestures
	openPanelMessage(a, d, &panelMessage{title: nvdalocale.T(loc, "", "Reset gestures"), text: nvdalocale.T(loc, "", gestureResetAsk), yesNo: true, no: true,
		after: func(no bool) string {
			if no {
				saySettingsControl(a, d)
				return "NVDA's \"Reset gestures\" message box: answered No, nothing reset; back in its Input Gestures dialog."
			}
			st.settings.Gestures = nil // userGestureMap.clear(), save()
			gd.all = gestureCats(loc, nil)
			gd.filterOn, gd.filtered = false, nil // reset(): filteredGestures = allGestures
			clampGestureSelection(gd)
			d.focus = gestTree // doRefresh's SetFocus
			saySettingsControl(a, d)
			return "NVDA's \"Reset gestures\" message box: answered Yes. NVDA cleared the user's gestures (NVDASettings.Gestures) and saved that at once, whatever OK or Cancel does; the tree lists every script again, focus on it."
		}})
	return "NVDA's \"Reset gestures\" message box asks whether to reset all gestures to their factory defaults (focus on No, the default; Yes clears and saves them at once)."
}

// commitGestures is commitChanges: the gestures removed and added since the
// dialog opened (or was reset) written to st's Gestures. It reports
// whether anything changed.
func commitGestures(st *nvdaState, gd *gesturesDialog) bool {
	m := maps.Clone(st.settings.Gestures)
	if m == nil {
		m = map[string]string{}
	}
	same := func(id string) func(string, string) bool {
		return func(g, _ string) bool { return normalizeGestureID(g) == id }
	}
	changed := false
	for _, c := range gd.all {
		for _, s := range c.scripts {
			for _, id := range s.removed {
				maps.DeleteFunc(m, func(g, script string) bool { return script == s.script && same(id)(g, script) })
				changed = true
			}
		}
	}
	for _, c := range gd.all {
		for _, s := range c.scripts {
			for _, id := range s.added {
				maps.DeleteFunc(m, same(id)) // a key binds one script here
				m[id] = s.script
				changed = true
			}
		}
	}
	if !changed {
		return false
	}
	if len(m) == 0 {
		m = nil
	}
	st.settings.Gestures = m
	return true
}

// closeGesturesDialog closes d: with ok (onOk) the changes saved
// (commitGestures), else (Cancel) dropped. NVDA speaks the document's focus
// again.
func closeGesturesDialog(a *announcer, buf *vbuf, d *settingsPanel, ok bool) string {
	st := a.nvda
	changed := ok && commitGestures(st, d.gestures)
	st.settingsPanel = nil
	returnToDocument(a, buf)
	switch {
	case changed:
		return "NVDA saved its Input Gestures dialog's changes (OK) to gestures.ini (NVDASettings.Gestures): they work from the next key on; back in the document."
	case ok:
		return "NVDA closed its Input Gestures dialog (OK): no gesture changed; back in the document."
	}
	return "NVDA closed its Input Gestures dialog without saving its changes (Cancel), back in the document."
}
