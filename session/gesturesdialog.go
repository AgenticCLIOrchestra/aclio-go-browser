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
// NVDASettings.Gestures binds: preset.NVDAGestureItems' quick navigation,
// preset.NVDAGlobalScripts, and NVDA's default-bound commands the
// simulation runs (preset.NVDABoundScripts: browse mode's quick navigation
// letters, Elements List and other commands, the document's table
// navigation and toggleIncludeLayoutTables, globalCommands' bound for every
// layout), each with its default gestures after the user's; not NVDA's
// other scripts, whose keys aren't simulated as bindable (preset.Validate
// refuses them). Removing a default gesture saves it as "None" (OK), which
// unbinds it; adding it back drops the "None". Its "Emulated
// system keyboard keys" category (SCRCAT_KBEMU) lists the braille
// keyboard's modifier toggles (braille_toggleShift, …), not the system
// keys NVDA lets a gesture emulate. Titled "Input Gestures", its controls, in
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
//     category. Page Up and Page Down move by a page of the items shown
//     (nativeListPage, clamped at either end), and typing selects the next
//     item shown whose text (OnGetItemText: a category's name, a script's
//     description, a gesture's text) starts with the letters typed
//     together, or with the same letter again (the tree view's incremental
//     search; it beeps with no match). NVDA reads the item as it does for
//     the arrows.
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
	// defaults are its default gestures (normalized), those NVDA ships it
	// with (preset.NVDABoundScripts): removing one saves it as "None".
	defaults []string
	// class is the NVDA class whose script it is (preset.NVDAClass...).
	class string
}

// gestureNode is a tree item, by its place: its category's, its script's
// (-1 for a category) and its gesture's (-1 for a script; the pending item
// is len(gestures)). cat is -1 for no item.
type gestureNode struct{ cat, script, gesture int }

// noGestureNode is no item selected.
var noGestureNode = gestureNode{-1, -1, -1}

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
	// search is the tree's type-ahead search typed so far.
	search string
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
	nodeGestOK      = 760
	nodeGestCancel  = 761
	nodeGestTree    = 89999   // the tree, with no item
	nodeGestControl = 90000   // + a control's index * 100
	nodeGestItem    = 5000000 // + the category's place * 100000 + (the script's + 1) * 100 + the gesture's + 1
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
		"Add waits for the next key and binds it to the selected script; OK saves the gestures, Escape or Alt+F4 is Cancel)."
}

// gestureCats are the tree's categories, in the order NVDA sorts them, each
// with its scripts (sorted by their names in loc), each with the gestures
// gestures gives it (normalized, sorted), then its default gestures
// (preset.NVDABoundScripts') but those gestures maps to "None", as NVDA
// lists the user's gesture map before its classes' own.
func gestureCats(loc *nvdalocale.Locale, gestures map[string]string) []*gestureCat {
	byCat := map[[2]string]*gestureCat{}
	add := func(script, display string) *gestureScript {
		name, ctx := preset.NVDAScriptCategory(script)
		c := byCat[[2]string{name, ctx}]
		if c == nil {
			c = &gestureCat{name: name, ctx: ctx}
			byCat[[2]string{name, ctx}] = c
		}
		s := &gestureScript{script: script, display: display, class: preset.NVDAClassGlobalCommands}
		c.scripts = append(c.scripts, s)
		return s
	}
	for _, item := range preset.NVDAGestureItems {
		name := strings.ToUpper(item[:1]) + item[1:]
		add("next"+name, gestureDoc(loc, item, true)).class = preset.NVDAClassBrowseMode
		add("previous"+name, gestureDoc(loc, item, false)).class = preset.NVDAClassBrowseMode
	}
	for _, s := range preset.NVDAGlobalScripts {
		add(s, globalScriptDoc(loc, s))
	}
	for _, b := range preset.NVDABoundScripts() {
		s := add(b.Script, boundScriptDoc(loc, b))
		s.class = b.Class
		for _, g := range b.Gestures {
			s.defaults = append(s.defaults, normalizeGestureID(g))
		}
	}
	fold := func(s string) string { return strings.ToLower(s) }
	cats := slices.Collect(maps.Values(byCat))
	slices.SortFunc(cats, func(x, y *gestureCat) int {
		return strings.Compare(fold(nvdalocale.T(loc, x.ctx, x.name)), fold(nvdalocale.T(loc, y.ctx, y.name)))
	})
	classOf := map[string]string{}
	for _, c := range cats {
		for _, s := range c.scripts {
			classOf[s.script] = s.class
		}
	}
	ids := slices.Sorted(maps.Keys(gestures))
	unbound := map[string]bool{}
	for _, id := range ids {
		if gestures[id] == preset.NVDAUnbind {
			unbound[normalizeGestureID(id)] = true
		}
	}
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
			for _, n := range s.defaults {
				// A user gesture hides its class's own binding of the key
				// (addGlobalMap marks (cls, gesture) handled), not another
				// class's.
				taken := slices.ContainsFunc(ids, func(id string) bool {
					return normalizeGestureID(id) == n && gestures[id] != preset.NVDAUnbind && classOf[gestures[id]] == s.class
				})
				if !unbound[n] && !taken && !slices.Contains(s.gestures, n) {
					s.gestures = append(s.gestures, n)
				}
			}
		}
	}
	return cats
}

// removalBlocked is why default gesture id can't be taken from s ("" if it
// can): NVDA keeps "None" for it in s's class's section, while Gestures holds
// one script per key, so a key bound to another script (saved, or given to one
// in this dialog) would lose it.
func removalBlocked(st *nvdaState, gd *gesturesDialog, s *gestureScript, id string) string {
	if !slices.Contains(s.defaults, id) {
		return ""
	}
	other := false
	for g, script := range st.settings.Gestures {
		if normalizeGestureID(g) == id && script != preset.NVDAUnbind && script != s.script {
			other = true
		}
	}
	for _, c := range gd.all {
		for _, t := range c.scripts {
			if t != s && slices.Contains(t.added, id) {
				other = true
			}
		}
	}
	if !other {
		return ""
	}
	return "NVDA's Input Gestures dialog can't remove " + strconv.Quote(gestureDisplay(nil, id)) + " from " + strconv.Quote(s.display) +
		" (" + s.script + "): the key is bound to another script, and NVDASettings.Gestures holds one script per key, so its \"None\" couldn't be saved. Nothing changed."
}

// addBlocked is why gesture id can't be given to s ("" if it can): a default
// gesture of another class's script removed in this dialog, or already saved
// as "None", would lose its "None" (one script per key in Gestures).
func addBlocked(st *nvdaState, gd *gesturesDialog, s *gestureScript, id string) string {
	saved := false
	if st != nil {
		for g, script := range st.settings.Gestures {
			if script == preset.NVDAUnbind && normalizeGestureID(g) == id {
				saved = true
			}
		}
	}
	for _, c := range gd.all {
		for _, t := range c.scripts {
			if t != s && t.class != s.class && slices.Contains(t.defaults, id) && (saved || slices.Contains(t.removed, id)) {
				return "NVDA's Input Gestures dialog can't give " + strconv.Quote(gestureDisplay(nil, id)) + " to " + strconv.Quote(s.display) +
					" (" + s.script + "): it is removed from " + strconv.Quote(t.display) + ", and NVDASettings.Gestures holds one script per key, so both couldn't be saved. Nothing changed."
			}
		}
	}
	return ""
}

// normalizeGestureID is Gestures key g as NVDA normalizes it
// (normalizeGestureIdentifier): lower case, its parts sorted ("kb:NVDA+shift+j"
// is "kb:j+nvda+shift"), Control "control", with its layout, if any.
func normalizeGestureID(g string) string {
	if preset.IsNVDATouchGestureID(g) {
		return preset.NormalizedNVDATouchGestureID(g) // "ts(object):1finger_hold+tap"
	}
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
	if mode, _, g, ok := preset.NVDATouchGestureID(id); ok {
		// TouchInputGesture.getDisplayTextForIdentifier: source "Touch
		// screen", ", <mode label>" for one touch mode's.
		source := nvdalocale.T(loc, "", "Touch screen")
		if mode != "" {
			for _, m := range []nvdaTouchMode{touchModeText, touchModeObject, touchModeBrowse} {
				if m.id() == mode {
					source += ", " + nvdalocale.T(loc, "", m.label())
				}
			}
		}
		return nvdalocale.TNamed(loc, "", "{main} ({source})", map[string]string{"main": nvdaTouchGestureName(loc, g.Gesture, g.Edge), "source": source})
	}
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
	if d.msg == nil && d.menu == nil && d.focus == gestTree && gd.sel.cat < 0 && len(gesturesListed(gd)) > 0 {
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
// the popup menu over it being settingsControlElement's) as NVDA sees it, in loc.
func gesturesControlElement(loc *nvdalocale.Locale, d *settingsPanel) *preset.FocusedElement {
	str := func(s string) *string { return &s }
	num := func(n int) *int { return &n }
	gd := d.gestures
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

// gesturesControls are the window's objects, as gesturesControlElement
// makes them: the filter, the tree's items its expanded items show (the
// tree alone when it has none), the buttons, a disabled one unavailable,
// then OK and Cancel.
func gesturesControls(loc *nvdalocale.Locale, d *settingsPanel) (*preset.FocusedElement, []*preset.FocusedElement) {
	at := func(focus int) *settingsPanel {
		c := *d
		gd := *d.gestures
		c.menu = nil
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

// gesturesKey handles k in the dialog before the settings dialog's
// machinery does (the tree's; a popup menu's keys are popupmenu.go's); ok is
// false for a key it leaves to it.
func gesturesKey(a *announcer, d *settingsPanel, k key) (string, bool) {
	gd := d.gestures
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
	typed := (k.plain() || k.shift && !k.ctrl && !k.alt && !k.meta && !k.nvda && !k.vo) && singleChar(k)
	if !typed {
		gd.search = "" // any other key ends the type-ahead search
	}
	if contextMenuKey(k) {
		return gesturesContextMenu(a, d), true
	}
	if typed {
		// The tree view's incremental search, among the items shown, on
		// their text (OnGetItemText).
		loc := localeOf(a)
		labels := make([]string, len(vis))
		for i, n := range vis {
			labels[i] = nodeText(loc, gd, n)
		}
		i := typeAheadSearch(&gd.search, k, a.nvda.typingBurst, labels, at)
		switch {
		case len(vis) == 0:
			return name + ": the tree is empty (the filter keeps no script).", true
		case i < 0:
			return name + ": no item starts with what was typed (the tree beeped).", true
		case i == at:
			return name + ": the selected item starts with what was typed (it stays selected).", true
		}
		gd.sel = vis[i]
		saySettingsControl(a, d)
		return name + ": selected the item starting with what was typed.", true
	}
	if !k.plain() {
		return "", false
	}
	switch k.base {
	case "ArrowDown":
		return move(at + 1)
	case "ArrowUp":
		return move(at - 1)
	case "PageDown":
		if at < 0 {
			return move(0)
		}
		return move(at + nativeListPage)
	case "PageUp":
		return move(at - nativeListPage)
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
	case "Enter":
		return gesturesContextMenu(a, d), true
	case "Tab", "Escape":
		return "", false
	}
	if k.base == "Space" {
		return name + ": Space does nothing in the tree (it has no check boxes): nothing happened.", true
	}
	return "", false
}

// gesturesContextMenu is the tree's context menu (onContextMenu): Add on a
// script, Change and Remove on a gesture; on a category, or with nothing
// selected, it is empty, and nothing pops up.
func gesturesContextMenu(a *announcer, d *settingsPanel) string {
	gd := d.gestures
	n := gd.sel
	var labels []string
	var acts []func(a *announcer) string
	if n.cat >= 0 && gd.pending == nil {
		switch {
		case n.script >= 0 && n.gesture < 0:
			labels, acts = append(labels, "&Add"), append(acts, func(a *announcer) string { return gesturesAdd(a, d) })
		case n.gesture >= 0:
			labels = append(labels, "C&hange", "&Remove")
			acts = append(acts, func(a *announcer) string { return gesturesChange(a, d) }, func(a *announcer) string { return gesturesRemove(a, d) })
		}
	}
	return openContextMenu(a, d, "tree", labels, acts, "a category can't be given a gesture")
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
	if msg := removalBlocked(d.nvda, gd, s, old); msg != "" {
		return msg
	}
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
	if msg := removalBlocked(d.nvda, gd, s, old); msg != "" {
		return msg
	}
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
	s := gd.pending
	m := &popupMenu{raw: true, ids: ids, back: gestTree, ctl: "tree", owner: gesturesWindowName(d),
		dismiss: func(a *announcer) string { return gestureChosen(a, d, s, ids[0]) }}
	for _, id := range ids {
		m.labels = append(m.labels, gestureDisplay(localeOf(a), id))
		m.acts = append(m.acts, func(a *announcer) string { return gestureChosen(a, d, s, id) })
	}
	openPopupMenu(a, d, m)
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
	if msg := addBlocked(d.nvda, gd, s, id); msg != "" {
		s.pending = false
		gd.pending = nil
		selectGestureNode(gd, gestureNode{n.cat, n.script, -1})
		d.focus, d.last = gestTree, nil
		saySettingsControl(a, d)
		return msg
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
				// A default gesture removed is saved as "None" (unless the
				// key binds another script here).
				if slices.Contains(s.defaults, id) && !slices.ContainsFunc(slices.Collect(maps.Keys(m)), func(g string) bool { return same(id)(g, "") }) {
					m[id] = preset.NVDAUnbind
				}
				changed = true
			}
		}
	}
	for _, c := range gd.all {
		for _, s := range c.scripts {
			for _, id := range s.added {
				maps.DeleteFunc(m, same(id)) // a key binds one script here
				if !slices.Contains(s.defaults, id) {
					m[id] = s.script // a default given back needs no entry: its "None" is gone
				}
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
