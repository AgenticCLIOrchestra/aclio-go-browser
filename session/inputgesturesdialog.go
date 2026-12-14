package session

import (
	"slices"
	"strconv"
	"strings"

	"github.com/agenticcliorchestra/aclio-go-browser/nvdalocale"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// NVDA's Input Gestures dialog (gui/inputGestures.py's InputGesturesDialog),
// a window of NVDA's own over preset.NVDASettings.Gestures: its menu's
// Preferences > Input gestures... (onInputGesturesCommand) and the
// activateInputGesturesDialog script (blockAction.when(MODAL_DIALOG_OPEN):
// "Action unavailable while a dialog requires a response" while a modal
// message box waits). It runs on the settings dialog's machinery
// (settingspanel.go: its controls, focus, message boxes and report
// commands; nvdawindow.go: NVDA's global commands work in it as in NVDA's
// other windows), a settingsPanel whose gestures is set.
//
// Titled "Input Gestures", its controls, in tab order:
//   - "&Filter by:" (pgettext "inputGestures"), an edit: typing in it
//     unselects the tree and keeps the scripts whose names hold every word
//     of its text (split on spaces), in any order, ignoring case
//     (_InputGesturesViewModel.filter); categories left with none go, the
//     others are named "{category} ({nbResults} result)" (ngettext), all
//     collapsed, but expanded when 10 scripts or fewer are left
//     (doRefresh's postFilter).
//   - The tree (a wx.TreeCtrl, with no label; postInit puts focus on it, on
//     its first category, as a tree view taking focus with nothing selected
//     selects its first item): categories (the scripts' categories, sorted),
//     each with its scripts (named by their descriptions, sorted), each with
//     its gestures, "{main} ({source})" ("NVDA+alt+l (keyboard, all
//     layouts)"; keyboardHandler's getDisplayTextForIdentifier: NVDA first,
//     then the other modifiers and the key, by their localized key labels).
//     NVDA speaks a tree view item with its level, position among its
//     siblings and, with children, expanded or collapsed. The arrows, Home
//     and End move as in any tree view (Left collapses or goes to the
//     parent, Right expands or goes to the first child); Delete removes a
//     gesture (onCharHook). Enter and the context menu (Applications,
//     Shift+F10: Add, Change, Remove) and type-ahead search aren't
//     simulated.
//   - "&Add", "C&hange" and "&Remove", enabled by the selected item
//     (canAdd for a script, canChange and canRemove for a gesture, none for
//     a category) and all disabled while a gesture is awaited
//     (_refreshButtonState), so Tab passes them; and "Reset to factory
//     &defaults".
//
// Then OK and Cancel. Add (onAdd) puts a pending item, "Enter input
// gesture:", under the script, selected and focused, and the next key
// pressed that isn't a modifier on its own, whatever it is (Escape, Tab and
// NVDA's own keys too: inputCore's captureFunc comes first), becomes the
// gesture: a keyboard gesture has two identifiers, kb(<layout>):… and kb:…,
// so a popup menu offers both ("{main} (desktop keyboard)", "{main}
// (keyboard, all layouts)"), Escape falling back to the first
// (_addCaptured). One the script has already gives "This gesture is
// already assigned to this script." in a "Gesture already assigned" message
// box, after which the prompt is back (_reenterPending). Change (onChange)
// removes the gesture and awaits another the same way; Remove (onRemove)
// takes it off the script; either is applied by OK (commitChanges), which
// writes Gestures (NVDA saving gestures.ini at once): the bindings work at
// once, also over browse mode's own keys, as scriptHandler asks
// globalgestures.go's scripts. Reset to factory defaults (onReset) asks
// first, "Reset gestures" (Yes and No, No the default); Yes empties Gestures
// at once, not on OK, and rebuilds the tree unfiltered (reset), the filter
// keeping its text. Cancel drops what Add, Change and Remove did. Either
// way NVDA speaks the document's focus again. Opening the dialog while it
// is open goes back to it; opening it alongside another of NVDA's windows
// isn't simulated.
//
// Where the simulation differs: the tree lists only the scripts Gestures
// is about (preset.NVDAInputGestureScripts: browse mode's unbound quick
// navigation scripts, globalCommands' unbound ones), not NVDA's bound
// scripts (H, NVDA+Control+R, …), whose keys Gestures can't unbind. Of
// those, the ones Gestures refuses (their feature isn't simulated) are
// listed, but Add on them says why and does nothing. Gestures takes only
// kb: gestures, one script each: the layout's identifier from the popup
// menu (and Escape, which falls back to it), or a key another script has
// in the dialog, are refused, the prompt taken away, focus on the script.
//
// VoiceOver hears none of it, and doesn't read Gestures.

// gesturesDialog is the open Input Gestures dialog's view model
// (_InputGesturesViewModel): its categories (all, sorted; filtered, the
// ones the filter keeps, while it is on), which tree items are expanded,
// the selected item, the script awaiting a gesture (pending:
// isExpectingNewGesture) and the popup menu offering a captured key's
// identifiers (choose), while open.
type gesturesDialog struct {
	cats     []*gestureCat
	filtered []*gestureCat
	filterOn bool
	expanded map[any]bool // *gestureCat and *gestureScript
	sel      gestureNode
	pending  *gestureScript
	choose   *gestureChoice
	st       *nvdaState
}

// gestureCat is a category (_CategoryVM): its name in the dialog's
// locale, its scripts, and an id telling it apart (its tree item's); a
// filtered one shares its id with the category it was cut from.
type gestureCat struct {
	name    string
	scripts []*gestureScript
	id      int
}

// gestureScript is a script (_ScriptVM): what NVDA's dialog knows of it,
// its name in the dialog's locale, an id, its gestures as shown, the ones
// removed (removedGestures, by their ids), and whether a pending item is
// shown after its gestures.
type gestureScript struct {
	info     preset.NVDAInputGestureScript
	name     string
	id       int
	gestures []gestureEntry
	removed  []gestureEntry
	pending  bool
}

// gestureEntry is a gesture: its Gestures key (as Gestures has it, or as the
// dialog adds it, preset.NVDAGestureID), and whether the dialog added it
// (addedGestures).
type gestureEntry struct {
	id    string
	added bool
}

// gestureNode is a tree item: a category, a script of it (nil for the
// category), and a gesture of the script (-1 for the script; the number of
// its gestures for its pending item). A zero node (cat nil) is none.
type gestureNode struct {
	cat     *gestureCat
	script  *gestureScript
	gesture int
}

// gestureChoice is the popup menu offering a captured key's identifiers
// (_addCaptured), for script in cat: ids, the one selected.
type gestureChoice struct {
	cat    *gestureCat
	script *gestureScript
	ids    []string
	sel    int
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

// gesturesCan reports whether the selected item can take Add, Change or
// Remove (canAdd, canChange, canRemove), no gesture being awaited.
func gesturesCan(d *settingsPanel, what int) bool {
	gd := d.gestures
	n := gd.sel
	if gd.pending != nil || n.cat == nil || n.script == nil {
		return false
	}
	if what == gestAdd {
		return n.gesture < 0
	}
	return n.gesture >= 0 && n.gesture < len(n.script.gestures)
}

// gesturesCtls are InputGesturesDialog's controls, in tab order (OK and
// Cancel after them).
var gesturesCtls = []panelCtl{
	{kind: ctlEdit, label: "&Filter by:", labelCtx: "inputGestures", get: noGet, set: noSet, changed: gesturesFilterChanged},
	{kind: ctlTreeView, get: noGet, set: noSet},
	{kind: ctlButton, label: "&Add", get: noGet, set: noSet, act: gesturesAdd, enabled: func(d *settingsPanel) bool { return gesturesCan(d, gestAdd) }},
	{kind: ctlButton, label: "C&hange", get: noGet, set: noSet, act: gesturesChange, enabled: func(d *settingsPanel) bool { return gesturesCan(d, gestChange) }},
	{kind: ctlButton, label: "&Remove", get: noGet, set: noSet, act: gesturesRemove, enabled: func(d *settingsPanel) bool { return gesturesCan(d, gestRemove) }},
	{kind: ctlButton, label: "Reset to factory &defaults", get: noGet, set: noSet, act: gesturesReset},
}

// gesturesResetText is onReset's question.
const gesturesResetText = "Are you sure you want to reset all gestures to their factory defaults?\n\n" +
	"\t\t\tAll of your user defined gestures, whether previously set or defined during this session, will be lost.\n" +
	"\t\t\tThis cannot be undone."

// newGesturesModel is the view model over gestures, in loc
// (_fillAllGestures): categories sorted by name, their scripts sorted by
// name, each script with the keys gestures binds to it, in their order.
func newGesturesModel(loc *nvdalocale.Locale, gestures map[string]string) []*gestureCat {
	byName := map[string]*gestureCat{}
	var cats []*gestureCat
	ids := make([]string, 0, len(gestures))
	for id := range gestures {
		ids = append(ids, id)
	}
	slices.SortFunc(ids, func(x, y string) int { return strings.Compare(preset.NVDAGestureID(x), preset.NVDAGestureID(y)) })
	scripts := preset.NVDAInputGestureScripts()
	slices.SortFunc(scripts, func(x, y preset.NVDAInputGestureScript) int { return strings.Compare(x.Script, y.Script) })
	for i, info := range scripts {
		name := nvdalocale.T(loc, info.CategoryContext, info.Category)
		c := byName[name]
		if c == nil {
			c = &gestureCat{name: name}
			byName[name] = c
			cats = append(cats, c)
		}
		s := &gestureScript{info: info, name: nvdalocale.T(loc, info.DocContext, info.Doc), id: i + 1}
		for _, id := range ids {
			if gestures[id] == info.Script {
				s.gestures = append(s.gestures, gestureEntry{id: id})
			}
		}
		c.scripts = append(c.scripts, s)
	}
	slices.SortFunc(cats, func(x, y *gestureCat) int { return collateCompare(x.name, y.name) })
	for i, c := range cats {
		c.id = i + 1
		slices.SortFunc(c.scripts, func(x, y *gestureScript) int { return collateCompare(x.name, y.name) })
	}
	return cats
}

// collateCompare orders x and y as strxfrm does in an English locale:
// ignoring case first.
func collateCompare(x, y string) int {
	if c := strings.Compare(strings.ToLower(x), strings.ToLower(y)); c != 0 {
		return c
	}
	return strings.Compare(x, y)
}

// gesturesShown are the categories the tree shows (filteredGestures).
func gesturesShown(gd *gesturesDialog) []*gestureCat {
	if gd.filterOn {
		return gd.filtered
	}
	return gd.cats
}

// gesturesFilter filters gd's categories on text (filter): the scripts
// whose names hold each of its words (split on spaces), ignoring case, in
// categories cut down to them; "" shows them all.
func gesturesFilter(gd *gesturesDialog, text string) {
	gd.filterOn, gd.filtered = text != "", nil
	if text == "" {
		return
	}
	words := strings.Split(strings.ToLower(text), " ")
	for _, c := range gd.cats {
		var kept []*gestureScript
		for _, s := range c.scripts {
			name := strings.ToLower(s.name)
			ok := true
			for _, w := range words {
				if !strings.Contains(name, w) {
					ok = false
					break
				}
			}
			if ok {
				kept = append(kept, s)
			}
		}
		if len(kept) > 0 {
			gd.filtered = append(gd.filtered, &gestureCat{name: c.name, scripts: kept, id: c.id})
		}
	}
}

// gesturesFilterChanged is the filter edit's text changing
// (onFilterChange): the tree unselected, filtered, all collapsed, its
// categories expanded when it has 10 scripts or fewer.
func gesturesFilterChanged(d *settingsPanel) {
	gd := d.gestures
	gd.sel = gestureNode{}
	gesturesFilter(gd, d.texts[gestFilter])
	gd.expanded = map[any]bool{}
	n := 0
	for _, c := range gesturesShown(gd) {
		n += len(c.scripts)
	}
	if n <= 10 {
		for _, c := range gesturesShown(gd) {
			gd.expanded[c] = true
		}
	}
}

// gestureChildren is how many children item n has: a category its scripts,
// a script its gestures (and its pending item), a gesture none.
func gestureChildren(n gestureNode) int {
	switch {
	case n.script == nil:
		return len(n.cat.scripts)
	case n.gesture < 0:
		return len(n.script.gestures) + boolInt(n.script.pending)
	}
	return 0
}

// gesturesVisible are the tree items a user reaches, in order: those whose
// parents are expanded.
func gesturesVisible(gd *gesturesDialog) []gestureNode {
	var out []gestureNode
	for _, c := range gesturesShown(gd) {
		out = append(out, gestureNode{cat: c, gesture: -1})
		if !gd.expanded[c] {
			continue
		}
		for _, s := range c.scripts {
			n := gestureNode{cat: c, script: s, gesture: -1}
			out = append(out, n)
			if !gd.expanded[s] {
				continue
			}
			for i := range gestureChildren(n) {
				out = append(out, gestureNode{cat: c, script: s, gesture: i})
			}
		}
	}
	return out
}

// gestureParent is item n's parent (a zero node for a category).
func gestureParent(n gestureNode) gestureNode {
	switch {
	case n.script == nil:
		return gestureNode{}
	case n.gesture < 0:
		return gestureNode{cat: n.cat, gesture: -1}
	}
	return gestureNode{cat: n.cat, script: n.script, gesture: -1}
}

// gestureExpander is what item n's expanded state is kept by.
func gestureExpander(n gestureNode) any {
	if n.script == nil {
		return n.cat
	}
	return n.script
}

// gestureDisplay is Gestures key id as the dialog shows it, in loc
// (_formatGesture): "{main} ({source})", the source "keyboard, all layouts"
// for kb:, "{layout} keyboard" for kb(<layout>):, the main part NVDA first,
// then the other modifiers, then the key, each by its key label.
func gestureDisplay(loc *nvdalocale.Locale, id string) string {
	source := nvdalocale.T(loc, "", "keyboard, all layouts")
	if rest, ok := strings.CutPrefix(id, "kb("); ok {
		if layout, keys, ok := strings.Cut(rest, "):"); ok {
			source, id = nvdalocale.TF(loc, "", "%s keyboard", nvdalocale.T(loc, "", layout)), keys
		}
	}
	keys := preset.NVDAGestureKey(id)
	parts := strings.Split(keys, "+")
	if strings.HasSuffix(keys, "++") || keys == "+" {
		parts = append(strings.Split(strings.TrimSuffix(keys, "++"), "+"), "+")
	}
	var names []string
	if slices.Contains(parts[:len(parts)-1], "nvda") {
		names = append(names, "NVDA")
	}
	for _, m := range parts[:len(parts)-1] {
		switch m {
		case "nvda":
		case "control", "ctrl":
			names = append(names, nvdalocale.T(loc, "", "ctrl"))
		default:
			names = append(names, nvdalocale.T(loc, "", m))
		}
	}
	names = append(names, gestureKeyLabel(loc, parts[len(parts)-1]))
	return nvdalocale.TNamed(loc, "", "{main} ({source})", map[string]string{"main": strings.Join(names, "+"), "source": source})
}

// nvdaKeyLabels are NVDA's key labels (keyLabels.localizedKeyLabels) of the
// keys a gesture id names, by its name.
var nvdaKeyLabels = map[string]string{
	"browserback": "back", "browserforward": "forward", "browserrefresh": "refresh", "browserstop": "browser stop",
	"browsersearch": "search page", "browserfavorites": "favorites", "browserhome": "home page", "volumemute": "mute",
	"volumedown": "volume down", "volumeup": "volume up", "medianexttrack": "next track", "mediaprevtrack": "previous track",
	"mediastop": "stop", "mediaplaypause": "play pause", "launchmail": "email", "launchmediaplayer": "media player",
	"launchapp1": "custom application 1", "launchapp2": "custom application 2", "backspace": "backspace",
	"capslock": "caps lock", "enter": "enter", "numpadenter": "numpad enter", "escape": "escape", "space": "space",
	"pageup": "page up", "pagedown": "page down", "end": "end", "home": "home", "delete": "delete",
	"numpaddelete": "numpad delete", "leftarrow": "left arrow", "rightarrow": "right arrow", "uparrow": "up arrow",
	"downarrow": "down arrow", "applications": "applications", "numlock": "num lock", "printscreen": "print screen",
	"scrolllock": "scroll lock", "numpad4": "numpad 4", "numpad6": "numpad 6", "numpad8": "numpad 8", "numpad2": "numpad 2",
	"numpad9": "numpad 9", "numpad3": "numpad 3", "numpad1": "numpad 1", "numpad7": "numpad 7", "numpad5": "numpad 5",
	"numpaddivide": "numpad divide", "numpadmultiply": "numpad multiply", "numpadminus": "numpad minus",
	"numpadplus": "numpad plus", "numpaddecimal": "numpad decimal", "numpadinsert": "numpad insert",
	"numlocknumpad0": "numLock numpad 0", "numlocknumpad1": "numLock numpad 1", "numlocknumpad2": "numLock numpad 2",
	"numlocknumpad3": "numLock numpad 3", "numlocknumpad4": "numLock numpad 4", "numlocknumpad5": "numLock numpad 5",
	"numlocknumpad6": "numLock numpad 6", "numlocknumpad7": "numLock numpad 7", "numlocknumpad8": "numLock numpad 8",
	"numlocknumpad9": "numLock numpad 9", "insert": "insert", "break": "break",
}

// gestureKeyLabel is key k's label in loc (localizedKeyLabels.get(key,
// key); tab's in context "keyLabel").
func gestureKeyLabel(loc *nvdalocale.Locale, k string) string {
	if k == "tab" {
		return nvdalocale.T(loc, "keyLabel", k)
	}
	if l, ok := nvdaKeyLabels[k]; ok {
		return nvdalocale.T(loc, "", l)
	}
	return k
}

// gestureCatName is category c's tree item text, in loc: with the number of
// scripts it keeps while the filter is on.
func gestureCatName(loc *nvdalocale.Locale, gd *gesturesDialog, c *gestureCat) string {
	if !gd.filterOn {
		return c.name
	}
	n := len(c.scripts)
	return nvdalocale.TNNamed(loc, "", "{category} ({nbResults} result)", "{category} ({nbResults} results)", n,
		map[string]string{"category": c.name, "nbResults": strconv.Itoa(n)})
}

// gestureNodeName is item n's text in loc.
func gestureNodeName(loc *nvdalocale.Locale, gd *gesturesDialog, n gestureNode) string {
	switch {
	case n.script == nil:
		return gestureCatName(loc, gd, n.cat)
	case n.gesture < 0:
		return n.script.name
	case n.gesture < len(n.script.gestures):
		return gestureDisplay(loc, preset.NVDAGestureID(n.script.gestures[n.gesture].id))
	}
	return nvdalocale.T(loc, "", "Enter input gesture:")
}

// gesturesTitle is the dialog's title in loc.
func gesturesTitle(loc *nvdalocale.Locale) string { return nvdalocale.T(loc, "", "Input Gestures") }

// gesturesDialogName is the dialog for the agent.
func gesturesDialogName() string { return "NVDA's Input Gestures dialog" }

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
		return gesturesDialogName() + " is already open: NVDA went back to " + where + "."
	}
	if nvdaWindowOpen(st) || st.message != nil {
		return "NVDA would open its Input Gestures dialog alongside " + nvdaWindowName(st) + ", which isn't simulated: nothing was opened, back in " + returnFocus(a, buf) + "."
	}
	openGesturesDialog(a)
	return gesturesOpened(st.settingsPanel)
}

// openGesturesDialog opens the dialog over NVDA's Gestures, focus on its
// tree's first category.
func openGesturesDialog(a *announcer) {
	st := a.nvda
	gd := &gesturesDialog{cats: newGesturesModel(localeOf(a), st.settings.Gestures), expanded: map[any]bool{}, st: st}
	d := &settingsPanel{pages: map[settingsPanelKind]*settingsPage{}, base: panelSettingsOf(st), voiceDict: voiceDictFile(st), gestures: gd}
	setDictPage(d, dictPage{ctls: gesturesCtls, vals: make([]int, len(gesturesCtls)), texts: make([]string, len(gesturesCtls)),
		sel: make([]int, len(gesturesCtls)), focus: gestTree})
	gesturesTreeFocused(d)
	st.settingsPanel = d
	saySettingsControl(a, d)
}

// gesturesOpened is the result for the agent of opening d.
func gesturesOpened(d *settingsPanel) string {
	n := 0
	for _, c := range d.gestures.cats {
		n += len(c.scripts)
	}
	return gesturesDialogName() + " is open (" + strconv.Itoa(len(d.gestures.cats)) + " categories, " + strconv.Itoa(n) +
		" scripts: those NVDASettings.Gestures can bind, and the unbound ones it can't): keys go to it " +
		"(Tab and Shift+Tab between the Filter by edit, the tree, the Add, Change and Remove buttons (when the selected item takes them), " +
		"Reset to factory defaults, OK and Cancel; in the tree the arrows move, Right arrow expands, Left arrow collapses, Delete removes a gesture; " +
		"Alt+F goes to the filter, Alt+A adds a gesture to the selected script; Escape is Cancel)."
}

// gesturesTreeFocused is the tree taking focus: with nothing selected, its
// first item is (a tree view's WM_SETFOCUS).
func gesturesTreeFocused(d *settingsPanel) {
	gd := d.gestures
	if gd.sel.cat == nil {
		if vis := gesturesVisible(gd); len(vis) > 0 {
			gd.sel = vis[0]
		}
	}
}

// NodeIDs of the Input Gestures dialog's objects.
const (
	nodeGestOK        = 740
	nodeGestCancel    = 741
	nodeGestMenuItem  = 742     // + the item's place
	nodeGestControl   = 80000   // + a control's index * 1000
	nodeGestTreeEmpty = 79999   // the tree, with no item
	nodeGestTreeItem  = 5000000 // + a category's id * 100000 (+ a script's id * 100 (+ 1 + a gesture's place))
)

// gestureNodeID is item n's NodeID.
func gestureNodeID(n gestureNode) int {
	id := nodeGestTreeItem + n.cat.id*100000
	if n.script != nil {
		id += n.script.id * 100
		id += n.gesture + 1
	}
	return id
}

// gestureNodeElement is tree item n as NVDA sees it (a SysTreeView32
// item: its level, its place among its siblings, expanded or collapsed when
// it has children), in loc, under ctx.
func gestureNodeElement(loc *nvdalocale.Locale, gd *gesturesDialog, n gestureNode, ctx []preset.ContextItem) *preset.FocusedElement {
	str := func(s string) *string { return &s }
	num := func(i int) *int { return &i }
	level, pos, size := 1, 0, 0
	switch {
	case n.script == nil:
		size = len(gesturesShown(gd))
		pos = slices.Index(gesturesShown(gd), n.cat) + 1
	case n.gesture < 0:
		level, size, pos = 2, len(n.cat.scripts), slices.Index(n.cat.scripts, n.script)+1
	default:
		level, size, pos = 3, gestureChildren(gestureParent(n)), n.gesture+1
	}
	fe := &preset.FocusedElement{Role: str("treeitem"), Name: str(gestureNodeName(loc, gd, n)), NodeID: gestureNodeID(n),
		PosInSet: num(pos), SetSize: num(size), NVDAPosInSet: pos, NVDASetSize: size,
		Context: append(slices.Clone(ctx), preset.ContextItem{Role: "tree"})}
	fe.Level = num(level)
	if gestureChildren(n) > 0 {
		x := gd.expanded[gestureExpander(n)]
		fe.Expanded = &x
	}
	return fe
}

// gestureMenuElement is the popup menu's selected item as NVDA sees it.
func gestureMenuElement(loc *nvdalocale.Locale, ch *gestureChoice) *preset.FocusedElement {
	str := func(s string) *string { return &s }
	return &preset.FocusedElement{Role: str("menuitem"), Name: str(gestureDisplay(loc, ch.ids[ch.sel])), NodeID: nodeGestMenuItem + ch.sel,
		Context: []preset.ContextItem{{Role: "menu"}}}
}

// gesturesControlElement is d's focused control (or the popup menu's
// item, while it is open) as NVDA sees it, in loc.
func gesturesControlElement(loc *nvdalocale.Locale, d *settingsPanel) *preset.FocusedElement {
	str := func(s string) *string { return &s }
	gd := d.gestures
	if gd.choose != nil {
		return gestureMenuElement(loc, gd.choose)
	}
	ctx := []preset.ContextItem{{Role: "dialog", Name: gesturesTitle(loc)}}
	switch d.focus {
	case panelOK:
		return &preset.FocusedElement{Role: str("button"), Name: str(nvdalocale.T(loc, "", "OK")), NodeID: nodeGestOK, Context: ctx}
	case panelCancel:
		return &preset.FocusedElement{Role: str("button"), Name: str(nvdalocale.T(loc, "", "Cancel")), NodeID: nodeGestCancel, Context: ctx}
	}
	c := d.ctls[d.focus]
	if c.kind == ctlTreeView {
		if gd.sel.cat == nil {
			return &preset.FocusedElement{Role: str("tree"), NodeID: nodeGestTreeEmpty, Context: ctx}
		}
		return gestureNodeElement(loc, gd, gd.sel, ctx)
	}
	label := ctlLabel(loc, c)
	name, _ := stripAccel(label)
	fe := &preset.FocusedElement{Name: str(name), NodeID: nodeGestControl + d.focus*1000, Context: ctx}
	fe.KeyShortcuts = accelOf(label)
	switch c.kind {
	case ctlButton:
		fe.Role = str("button")
	case ctlEdit:
		fe.Role, fe.Value = str("textbox"), str(d.texts[d.focus])
	}
	return fe
}

// gesturesKey handles k in d: every key while the popup menu is open, and
// the tree's keys while it has focus; ok is false for a key it leaves to
// the dialog (Tab, Alt with a letter, Escape).
func gesturesKey(a *announcer, d *settingsPanel, k key) (string, bool) {
	gd := d.gestures
	if gd.choose != nil {
		return gesturesChoiceKey(a, d, k), true
	}
	if d.focus != gestTree {
		return "", false
	}
	name := gesturesDialogName()
	vis := gesturesVisible(gd)
	at := slices.Index(vis, gd.sel)
	move := func(j int) (string, bool) {
		if len(vis) == 0 {
			return name + ": the tree is empty (the filter keeps no script).", true
		}
		j = max(0, min(j, len(vis)-1))
		if vis[j] == gd.sel {
			return name + ": no more items that way in the tree.", true
		}
		gd.sel = vis[j]
		saySettingsControl(a, d)
		return name + ": selected another item in the tree (" + gesturesSelNote(gd) + ").", true
	}
	if !k.plain() && !(k.shift && !k.ctrl && !k.alt && !k.nvda && !k.meta && k.base == "F10") {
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
		if gd.sel.cat == nil {
			return move(0)
		}
		n := gd.sel
		switch {
		case k.base == "ArrowLeft" && gestureChildren(n) > 0 && gd.expanded[gestureExpander(n)]:
			gd.expanded[gestureExpander(n)] = false
			saySettingsControl(a, d)
			return name + ": collapsed the item.", true
		case k.base == "ArrowLeft" && n.script != nil:
			gd.sel = gestureParent(n)
			saySettingsControl(a, d)
			return name + ": selected the item's parent (" + gesturesSelNote(gd) + ").", true
		case k.base == "ArrowRight" && gestureChildren(n) > 0 && !gd.expanded[gestureExpander(n)]:
			gd.expanded[gestureExpander(n)] = true
			saySettingsControl(a, d)
			c := gestureChildren(n)
			sayNVDA(a, nvdalocale.TN(localeOf(a), "", "%s item", "%s items", c, strconv.Itoa(c)))
			return name + ": expanded the item.", true
		case k.base == "ArrowRight" && gestureChildren(n) > 0:
			return move(at + 1)
		}
		return name + ": nothing to move to that way.", true
	case "Delete":
		if gesturesCan(d, gestRemove) {
			return gesturesRemove(a, d), true
		}
		return name + ": Delete removes a gesture; the selected item isn't one, so nothing happened.", true
	case "Enter", "Applications", "F10":
		return name + ": the tree's context menu (Add, Change, Remove) isn't simulated: nothing happened (use the Add, Change and Remove buttons: Alt+A, Alt+H, Alt+R).", true
	case "Escape", "Tab":
		return "", false
	}
	return name + ": that key isn't simulated in the tree (its type-ahead search): nothing happened. The arrows, Home and End move in it; the Filter by edit (Alt+F) narrows it.", true
}

// gesturesSelNote says what the buttons can do with the selected item, for
// the agent.
func gesturesSelNote(gd *gesturesDialog) string {
	n := gd.sel
	switch {
	case n.cat == nil:
		return "nothing is selected"
	case n.script == nil:
		return "a category: Add, Change and Remove are disabled"
	case n.gesture < 0 && n.script.info.Refused != "":
		return "a script Gestures can't bind (" + n.script.info.Refused + ")"
	case n.gesture < 0:
		return "a script: Add (Alt+A) gives it a gesture"
	case n.gesture < len(n.script.gestures):
		return "a gesture: Change (Alt+H) and Remove (Alt+R, Delete) work on it"
	}
	return "the prompt for a gesture"
}

// gesturesAwait shows script's pending item, selected and focused, and
// awaits a gesture for it (the captureFunc onAdd sets).
func gesturesAwait(a *announcer, d *settingsPanel, cat *gestureCat, s *gestureScript) {
	gd := d.gestures
	s.pending = true
	gd.pending = s
	gd.expanded[cat], gd.expanded[s] = true, true
	gd.sel = gestureNode{cat: cat, script: s, gesture: len(s.gestures)}
	d.focus = gestTree
	saySettingsControl(a, d)
}

// gesturesAwaitResult is the result for the agent of awaiting a gesture.
func gesturesAwaitResult(s *gestureScript) string {
	return gesturesDialogName() + " waits for a gesture for " + strconv.Quote(s.name) + " (" + s.info.Script + "): the next key you press " +
		"(any key but a modifier on its own, Escape, Tab, Enter and NVDA's own keys too) becomes it; NVDA then asks in a popup menu " +
		"whether it is for the current keyboard layout or all layouts (choose all layouts: NVDASettings.Gestures takes only kb: gestures)."
}

// gesturesAdd is the Add button (onAdd): on a script, a gesture awaited
// for it; on one Gestures refuses, nothing (not simulated).
func gesturesAdd(a *announcer, d *settingsPanel) string {
	n := d.gestures.sel
	if n.script.info.Refused != "" {
		return gesturesDialogName() + ": NVDA would await a gesture for " + strconv.Quote(n.script.name) + ", but binding " + n.script.info.Script +
			" isn't simulated (" + n.script.info.Refused + "): nothing happened."
	}
	gesturesAwait(a, d, n.cat, n.script)
	return gesturesAwaitResult(n.script)
}

// removeGesture takes script s's gesture i off it (removeGesture): one the
// dialog added is forgotten, another is kept as removed.
func removeGesture(s *gestureScript, i int) {
	g := s.gestures[i]
	if !g.added {
		s.removed = append(s.removed, g)
	}
	s.gestures = slices.Delete(s.gestures, i, i+1)
}

// gesturesChange is the Change button (onChange): the gesture removed,
// another awaited for its script.
func gesturesChange(a *announcer, d *settingsPanel) string {
	n := d.gestures.sel
	removeGesture(n.script, n.gesture)
	gesturesAwait(a, d, n.cat, n.script)
	return gesturesAwaitResult(n.script)
}

// gesturesRemove is the Remove button and Delete (onRemove): the gesture
// off its script (applied by OK), the tree item at its place selected (the
// next gesture; the one before, for the last; the script, for its only
// one), focus on the tree.
func gesturesRemove(a *announcer, d *settingsPanel) string {
	gd := d.gestures
	n := gd.sel
	label := gestureDisplay(nil, preset.NVDAGestureID(n.script.gestures[n.gesture].id))
	removeGesture(n.script, n.gesture)
	switch c := gestureChildren(gestureParent(n)); {
	case c == 0:
		gd.sel = gestureParent(n)
	case n.gesture >= c:
		gd.sel.gesture = c - 1
	}
	d.focus = gestTree
	saySettingsControl(a, d)
	return gesturesDialogName() + ": removed " + strconv.Quote(label) + " from " + strconv.Quote(n.script.name) + " (applied by OK); focus is on the tree."
}

// gesturesReset is Reset to factory defaults (onReset): asked first, Yes
// empties Gestures at once and rebuilds the tree, unfiltered (reset), focus
// on it.
func gesturesReset(a *announcer, d *settingsPanel) string {
	loc := localeOf(a)
	gd := d.gestures
	openPanelMessage(a, d, &panelMessage{
		title: nvdalocale.T(loc, "", "Reset gestures"),
		text:  nvdalocale.T(loc, "", gesturesResetText),
		yesNo: true, no: true,
		onYes: func() {
			gd.st.settings.Gestures = nil
			old := gd.sel
			cats := newGesturesModel(loc, nil)
			expanded := map[any]bool{}
			gd.sel = gestureNode{}
			for _, c := range cats {
				for x := range gd.expanded {
					if oc, ok := x.(*gestureCat); ok && gd.expanded[x] && oc.name == c.name {
						expanded[c] = true
					}
				}
				if old.cat != nil && old.cat.name == c.name {
					gd.sel = gestureNode{cat: c, gesture: -1}
				}
				for _, s := range c.scripts {
					for x := range gd.expanded {
						if os, ok := x.(*gestureScript); ok && gd.expanded[x] && os.info.Script == s.info.Script {
							expanded[s] = true
						}
					}
					if old.script != nil && old.script.info.Script == s.info.Script && gd.sel.cat == c {
						gd.sel.script = s
					}
				}
			}
			gd.cats, gd.filtered, gd.filterOn, gd.expanded = cats, nil, false, expanded
			d.focus = gestTree
			gesturesTreeFocused(d)
		},
	})
	return "NVDA's \"Reset gestures\" message box asks whether to reset all gestures to their factory defaults (focus on No, the default; " +
		"Yes empties NVDASettings.Gestures at once, whatever OK or Cancel do after)."
}

// gesturesCapture takes key k, pressed while d awaits a gesture
// (_addGestureCaptor): a modifier alone is left alone (ok false); another
// key ends the wait and opens the popup menu offering its identifiers,
// kb(<layout>):… first, then kb:… (_addCaptured), its first item selected.
func gesturesCapture(a *announcer, k key) (string, bool) {
	st := a.nvda
	d := st.settingsPanel
	if d == nil || d.gestures == nil || d.gestures.pending == nil || d.msg != nil || d.gestures.choose != nil || loneModifier(st, k) {
		return "", false
	}
	gd := d.gestures
	keys := strings.TrimPrefix(preset.NVDAGestureID(gestureID(k)), "kb:")
	layout := st.layout
	if layout == "" {
		layout = preset.NVDAKeyboardDesktop
	}
	gd.choose = &gestureChoice{cat: gd.sel.cat, script: gd.pending, ids: []string{"kb(" + string(layout) + "):" + keys, "kb:" + keys}}
	gd.pending = nil
	sayGestureMenu(a, d)
	loc := localeOf(a)
	return gesturesDialogName() + ": NVDA took the key as the gesture and opened a popup menu offering " +
		strconv.Quote(gestureDisplay(loc, gd.choose.ids[0])) + " and " + strconv.Quote(gestureDisplay(loc, gd.choose.ids[1])) +
		" (Up and Down arrow move, Enter chooses; Escape closes it, taking the first). Choose the second: NVDASettings.Gestures takes only kb: gestures.", true
}

// sayGestureMenu says the popup menu's selected item, as NVDA speaks a
// menu item gaining focus (the popup menu's entering saying nothing).
func sayGestureMenu(a *announcer, d *settingsPanel) {
	fe := gestureMenuElement(localeOf(a), d.gestures.choose)
	sayNVDA(a, preset.AnnounceNVDA(localeOf(a), settingsOf(a), fe, &preset.FocusedElement{Context: fe.Context})...)
	d.last = fe
}

// gesturesChoiceKey handles k while the popup menu is open: the arrows,
// Home and End move between its two items, Enter chooses one, Escape
// closes it, the first then taken.
func gesturesChoiceKey(a *announcer, d *settingsPanel, k key) string {
	ch := d.gestures.choose
	switch {
	case !k.plain():
	case k.base == "ArrowDown" || k.base == "ArrowUp":
		step := 1
		if k.base == "ArrowUp" {
			step = -1
		}
		ch.sel = (ch.sel + step + len(ch.ids)) % len(ch.ids)
		sayGestureMenu(a, d)
		return gesturesDialogName() + "'s popup menu: moved to the other item."
	case k.base == "Home" || k.base == "End":
		to := 0
		if k.base == "End" {
			to = len(ch.ids) - 1
		}
		if to != ch.sel {
			ch.sel = to
			sayGestureMenu(a, d)
		}
		return gesturesDialogName() + "'s popup menu: moved to that item."
	case k.base == "Enter" || k.base == "Space":
		return gestureChosen(a, d, ch.ids[ch.sel], false)
	case k.base == "Escape":
		return gestureChosen(a, d, ch.ids[0], true)
	}
	return gesturesDialogName() + "'s popup menu is open: that key does nothing there (Up and Down arrow move, Enter chooses, Escape takes the first item)."
}

// gestureChosen closes the popup menu, id chosen (or taken by Escape:
// fallback), and adds it to the script (_addChoice, finalisePending): one
// it has already gives the "Gesture already assigned" message box, after
// which the prompt is back; one Gestures can't take (a layout's, a key
// another script has, one validation refuses) takes the prompt away, focus
// on the script.
func gestureChosen(a *announcer, d *settingsPanel, id string, fallback bool) string {
	gd := d.gestures
	ch := gd.choose
	gd.choose = nil
	s, cat := ch.script, ch.cat
	loc := localeOf(a)
	how := "chose"
	if fallback {
		how = "closed the menu (Escape), which takes the first item,"
	}
	norm := preset.NVDAGestureID(id)
	// A gesture the script has: the message box, then the prompt again.
	for _, g := range s.gestures {
		if preset.NVDAGestureID(g.id) == norm && strings.HasPrefix(id, "kb:") {
			text := nvdalocale.T(loc, "", "This gesture is already assigned to this script.")
			openPanelMessage(a, d, &panelMessage{title: nvdalocale.T(loc, "", "Gesture already assigned"), text: text,
				onOK: func() {
					gd.pending = s
					gd.sel = gestureNode{cat: cat, script: s, gesture: len(s.gestures)}
					d.focus = gestTree
				}})
			return "NVDA didn't add the gesture: its \"Gesture already assigned\" message box says " + strconv.Quote(text) +
				" (Enter closes it; then the prompt is back, and the next key pressed is the gesture)."
		}
	}
	refuse := func(why string) string {
		s.pending = false
		gd.sel = gestureNode{cat: cat, script: s, gesture: -1}
		d.focus = gestTree
		saySettingsControl(a, d)
		return gesturesDialogName() + ": you " + how + " " + strconv.Quote(gestureDisplay(nil, id)) + ", but " + why +
			": the simulation didn't add it, and took the prompt away (focus on the script; Add tries again)."
	}
	if !strings.HasPrefix(id, "kb:") {
		return refuse("NVDASettings.Gestures takes only gestures for all keyboard layouts (kb:), not a layout's")
	}
	for _, c := range gd.cats {
		for _, o := range c.scripts {
			if o == s {
				continue
			}
			for _, g := range o.gestures {
				if preset.NVDAGestureID(g.id) == norm {
					return refuse("NVDASettings.Gestures gives a key one script, and " + strconv.Quote(o.name) + " (" + o.info.Script + ") has this one in the dialog")
				}
			}
		}
	}
	if err := preset.NVDAGesturesError(map[string]string{norm: s.info.Script}); err != nil {
		return refuse("NVDASettings.Gestures refuses it (" + err.Error() + ")")
	}
	s.pending = false
	if i := slices.IndexFunc(s.removed, func(g gestureEntry) bool { return preset.NVDAGestureID(g.id) == norm }); i >= 0 {
		s.gestures = append(s.gestures, s.removed[i])
		s.removed = slices.Delete(s.removed, i, i+1)
	} else {
		s.gestures = append(s.gestures, gestureEntry{id: norm, added: true})
	}
	gd.sel = gestureNode{cat: cat, script: s, gesture: len(s.gestures) - 1}
	d.focus = gestTree
	saySettingsControl(a, d)
	return gesturesDialogName() + ": you " + how + " " + strconv.Quote(gestureDisplay(nil, id)) + ": NVDA added it to " + strconv.Quote(s.name) +
		" (" + s.info.Script + "), selected and focused in the tree; OK applies it (NVDASettings.Gestures[" + strconv.Quote(norm) + "])."
}

// gesturesChanged reports whether Add, Change or Remove changed a script's
// gestures.
func gesturesChanged(gd *gesturesDialog) bool {
	for _, c := range gd.cats {
		for _, s := range c.scripts {
			if len(s.removed) > 0 || slices.ContainsFunc(s.gestures, func(g gestureEntry) bool { return g.added }) {
				return true
			}
		}
	}
	return false
}

// gesturesCommitted are the Gestures the dialog's scripts have
// (commitChanges): the keys they kept as Gestures had them, the ones added
// as the dialog writes them; nil for none.
func gesturesCommitted(gd *gesturesDialog) map[string]string {
	m := map[string]string{}
	for _, c := range gd.cats {
		for _, s := range c.scripts {
			for _, g := range s.gestures {
				m[g.id] = s.info.Script
			}
		}
	}
	if len(m) == 0 {
		return nil
	}
	return m
}

// closeGesturesDialog closes d: with ok (onOk, commitChanges) NVDA's
// Gestures become the dialog's when Add, Change or Remove changed them, at
// once; else (Cancel) they stay as they were. NVDA speaks the document's
// focus again.
func closeGesturesDialog(a *announcer, buf *vbuf, d *settingsPanel, ok bool) string {
	st := a.nvda
	gd := d.gestures
	changed := ok && gesturesChanged(gd)
	if changed {
		st.settings.Gestures = gesturesCommitted(gd)
	}
	st.settingsPanel = nil
	returnToDocument(a, buf)
	switch {
	case changed:
		return "NVDA saved " + gesturesDialogName() + "'s changes (OK) to its gestures (NVDASettings.Gestures): the keys work from now on; back in the document."
	case ok:
		return "NVDA closed " + gesturesDialogName() + " (OK): no gesture changed; back in the document."
	}
	return "NVDA closed " + gesturesDialogName() + " without applying its changes (Cancel), back in the document."
}
