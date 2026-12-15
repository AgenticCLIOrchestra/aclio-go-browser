package session

import (
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/agenticcliorchestra/aclio-go-browser/nvdalocale"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// NVDA's Input Gestures dialog (gui/inputGestures.py's InputGesturesDialog,
// a SettingsDialog titled "Input Gestures"), a window of NVDA's own: its
// menu's Preferences > Input gestures... (onInputGesturesCommand,
// popupSettingsDialog) and the activateInputGesturesDialog script
// (blockAction.when(MODAL_DIALOG_OPEN): "Action unavailable while a dialog
// requires a response" while a modal message box waits). It runs on the
// settings dialog's machinery (settingspanel.go: its focus, Tab order,
// access keys, message boxes and report commands; nvdawindow.go: NVDA's
// global commands work in it as in NVDA's other windows), a settingsPanel
// whose gestures is set.
//
// Its controls, in tab order:
//   - "&Filter by:" (pgettext "inputGestures"), an edit: typing in it lists
//     the scripts whose name has every word typed, in any order, ignoring
//     case (a lookahead for each word); each category then reads
//     "{category} ({nbResults} result)" or "… results)". The tree loses its
//     selection and collapses, every category expanded when 10 scripts or
//     fewer are listed (doRefresh(postFilter=True)).
//   - the tree (a wx.TreeCtrl, its root hidden): the categories (sorted,
//     strxfrm: here case-folded), each script of a category (by its
//     description, its display name, sorted the same way), each gesture of
//     a script ("{main} ({source})": "NVDA+f12 (keyboard, all layouts)",
//     "NVDA+l (laptop keyboard)", the NVDA key first, then the others in the
//     normalized id's order, Python's set order being arbitrary; touch
//     screen and braille keyboard gestures named as NVDA names them). The
//     scripts are those of the window focused before (prevFocus): NVDA's
//     global commands (preset.NVDAScripts' globalCommands, and a script for
//     each configuration profile, "Activates or deactivates the {profile}
//     configuration profile"), and with the page's browse mode document
//     (in browse or focus mode, not in Chrome's address bar), its classes'
//     (quick navigation, table navigation, find, …), the user's bindings
//     (NVDASettings.Gestures) first under their script, a key the user bound
//     or unbound ("None") gone from its factory script. NVDA speaks its
//     items as a tree view's: name, collapsed or expanded, "1 of 21", the
//     level when it changes. Focus starts on it (postInit), on its first
//     category (a tree view selects its first item as it gets the focus with
//     none). The arrows, Home and End move in it as a tree view's do (Right
//     expands, NVDA saying "expanded" and how many items; Left collapses or
//     goes to the parent), letters search its visible items; Delete removes
//     the selected gesture (onCharHook); Enter, Applications and Shift+F10
//     open its context menu ("&Add", "C&hange", "&Remove", those that
//     apply: none for a category).
//   - "&Add" (a script selected, or the Emulated system keyboard keys
//     category), "C&hange" and "&Remove" (a gesture selected, or an
//     emulation with none), disabled otherwise and while a gesture is being
//     entered; "Reset to factory &defaults".
//
// Then OK and Cancel. Add puts an "Enter input gesture:" item last under
// the script, selected and focused, and captures the next key that isn't a
// modifier (inputCore's captureFunc: whatever it is, Tab, Escape and
// NVDA's commands too, it does nothing else). A key's gesture has two ids,
// the keyboard layout's and all layouts' ("kb(desktop):…", "kb:…"): a
// context menu offers both, closing it without a choice taking the first.
// The gesture then takes the pending item's place, selected; one the script
// has already opens "Gesture already assigned" ("This gesture is already
// assigned to this script."), after which the next key is captured again.
// On the category Emulated system keyboard keys, Add puts "Enter gesture to
// emulate:" last instead, and the next key makes an "Emulate key press:
// {emulateGesture}" script, to which Add then gives gestures. Change
// removes the selected gesture and adds one in its place. Remove takes the
// gesture away (the one after it selected, else its script). Reset to
// factory defaults asks "Are you sure …?" (Reset gestures, Yes and No, No
// the default): Yes empties the user's gestures at once (gestures.ini,
// NVDASettings.Gestures), before OK, and lists the factory ones.
//
// OK (commitChanges) writes NVDASettings.Gestures as NVDA writes
// gestures.ini: a gesture removed that the user had bound is deleted, one
// removed from its factory script becomes None (unbinding it), one added
// is bound to its script (a None for it dropped): from the next key on
// they work. A binding the simulation can't run (an emulated key press, a
// touch screen or braille keyboard gesture, a script with no key of its own
// to stand for, a profile's) isn't kept, and the result says so. Cancel
// drops everything but a reset. Either way NVDA speaks the document's focus
// again. Opening the dialog while it is open goes back to it; opening it
// alongside another of NVDA's windows isn't simulated.
//
// VoiceOver hears none of it, and its keys don't change.

// gestureCat is a category of the tree (_CategoryVM, _EmuCategoryVM).
type gestureCat struct {
	name     string // its display name, in NVDA's language
	emu      bool   // Emulated system keyboard keys
	scripts  []*gestureScript
	orig     *gestureCat // the category a filtered one stands for
	expanded bool
	node     int
}

// gestureScript is a script of the tree (_ScriptVM, _EmulatedGestureVM, or
// the pending _PendingEmulatedGestureVM).
type gestureScript struct {
	name       string // its display name
	script     string // its name ("dateTime"); an emulation's key ("kb:…")
	class      string
	emu        bool // an emulated key press
	pendingEmu bool // "Enter gesture to emulate:"
	gestures   []*gestureVM
	added      []*gestureVM
	removed    map[string]*gestureVM
	pending    *gestureVM
	expanded   bool
	node       int
}

// gestureVM is a gesture of a script (_GestureVM, or the pending
// _PendingGesture, whose id is "").
type gestureVM struct {
	id   string // normalized
	node int
}

// gestureSel is the tree's selection: a category, a script of it, a
// gesture of that; cat nil for none.
type gestureSel struct {
	cat     *gestureCat
	script  *gestureScript
	gesture *gestureVM
}

// gestureMenu is a context menu over the dialog: the gesture's ids to
// choose from (layout), or the tree's Add, Change and Remove.
type gestureMenu struct {
	labels []string // with "&" for an access key
	acts   []func() string
	sel    int // -1: none selected
	layout bool
	ids    []string
	target gestureSel
}

// gesturesDialog is the open Input Gestures dialog.
type gesturesDialog struct {
	all      []*gestureCat
	filtered []*gestureCat
	filterOn bool
	sel      gestureSel
	// expectScript is the script a gesture is being entered for
	// (isExpectingNewGesture), expectEmu the emulation category one is
	// being emulated in (isExpectingNewEmuGesture); capture: the next key
	// is the dialog's (captureFunc).
	expectScript *gestureScript
	expectEmu    *gestureCat
	expectTarget gestureSel
	capture      bool
	menu         *gestureMenu
	browse       bool
	reset        bool // the user's gestures were reset
	nodes        int
	search       string // the tree's type-ahead search
	loc          *nvdalocale.Locale
	st           *nvdaState
}

// The dialog's controls, by index.
const (
	igFilter = iota
	igTree
	igAdd
	igChange
	igRemove
	igReset
)

// gesturesCtls are InputGesturesDialog's controls, in tab order (OK and
// Cancel after them).
var gesturesCtls = []panelCtl{
	{kind: ctlEdit, label: "&Filter by:", labelCtx: "inputGestures", get: noGet, set: noSet, changed: gesturesFilterChanged},
	{kind: ctlReport, get: noGet, set: noSet},
	{kind: ctlButton, label: "&Add", get: noGet, set: noSet, act: gestureAdd,
		enabled: func(d *settingsPanel) bool { return gestureCan(d.gestures, gestureAddOp) }},
	{kind: ctlButton, label: "C&hange", get: noGet, set: noSet, act: gestureChange,
		enabled: func(d *settingsPanel) bool { return gestureCan(d.gestures, gestureChangeOp) }},
	{kind: ctlButton, label: "&Remove", get: noGet, set: noSet, act: gestureRemoveButton,
		enabled: func(d *settingsPanel) bool { return gestureCan(d.gestures, gestureRemoveOp) }},
	{kind: ctlButton, label: "Reset to factory &defaults", get: noGet, set: noSet, act: gestureReset},
}

// The messages of the dialog.
const (
	gesturesTitle      = "Input Gestures"
	gesturePendingText = "Enter input gesture:"
	gestureEmuPending  = "Enter gesture to emulate:"
	gestureDupTitle    = "Gesture already assigned"
	gestureDupText     = "This gesture is already assigned to this script."
	gestureResetTitle  = "Reset gestures"
	gestureResetText   = "Are you sure you want to reset all gestures to their factory defaults?\n\n" +
		"\t\t\tAll of your user defined gestures, whether previously set or defined during this session, will be lost.\n" +
		"\t\t\tThis cannot be undone."
	gesturesKbEmuCategory = "Emulated system keyboard keys"
	gestureMenuName       = "Context" // a context menu's name, which NVDA keeps
)

// NodeIDs of the dialog's objects.
const (
	nodeIGOK       = 740
	nodeIGCancel   = 741
	nodeIGTree     = 742 // the tree with no item
	nodeIGMenu     = 743
	nodeIGMenuItem = 744 // + the item's place
	nodeIGControl  = 80000
	nodeIGItem     = 4000000 // + the node's number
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
	gd := newGesturesDialog(a)
	d := &settingsPanel{pages: map[settingsPanelKind]*settingsPage{}, base: panelSettingsOf(st), voiceDict: voiceDictFile(st), gestures: gd}
	setDictPage(d, dictPage{ctls: gesturesCtls, vals: make([]int, len(gesturesCtls)), texts: make([]string, len(gesturesCtls)),
		sel: make([]int, len(gesturesCtls)), focus: igTree})
	st.settingsPanel = d
	saySettingsControl(a, d)
	n := 0
	for _, c := range gd.all {
		n += len(c.scripts)
	}
	where := "NVDA's global commands"
	if gd.browse {
		where = "NVDA's global commands and the page's browse mode document"
	}
	return "NVDA opened its Input Gestures dialog (" + strconv.Itoa(len(gd.all)) + " categories, " + strconv.Itoa(n) + " scripts of " + where +
		"; the user's are NVDASettings.Gestures): keys go to it (Tab and Shift+Tab between the Filter by edit, the tree, the Add, Change, Remove and " +
		"Reset to factory defaults buttons, OK and Cancel; in the tree the arrows move, Right expands, Left collapses, Delete removes a gesture, " +
		"Enter or Applications opens its context menu; Alt+A adds a gesture to the selected script, the next key pressed being the gesture; " +
		"Enter elsewhere is OK, writing the changes, Escape is Cancel, dropping them)."
}

// newGesturesDialog is the dialog's tree as it opens: the scripts for the
// window focused before it, with the user's gestures.
func newGesturesDialog(a *announcer) *gesturesDialog {
	st := a.nvda
	gd := &gesturesDialog{st: st, loc: localeOf(a), browse: a.cdp != nil && !st.noDoc && !nativeUIOpen(st)}
	fillGestures(gd)
	return gd
}

// node is a new node number.
func gestureNode(gd *gesturesDialog) int {
	gd.nodes++
	return gd.nodes
}

// gestureCatalogueScript is one of the scripts the dialog lists.
type gestureCatalogueScript struct {
	preset.NVDAScript
	display string // its description, in NVDA's language
}

// gestureCatalogue are the scripts NVDA lists for st's focus
// (_AllGestureMappingsRetriever): the browse mode document's with one
// (browse), a script for each configuration profile, and globalCommands'.
func gestureCatalogue(loc *nvdalocale.Locale, st *nvdaState, browse bool) []gestureCatalogueScript {
	var out []gestureCatalogueScript
	for _, s := range preset.NVDAScripts {
		if preset.NVDAScriptIsBrowseMode(s) && !browse {
			continue
		}
		out = append(out, gestureCatalogueScript{NVDAScript: s, display: nvdaScriptDisplay(loc, s)})
	}
	// ConfigProfileActivationCommands: a script for each profile.
	for _, p := range st.profiles.list {
		s := preset.NVDAScript{Class: "globalCommands.ConfigProfileActivationCommands", Name: "profile_" + p.name,
			Category: "Configuration profiles", Doc: "Activates or deactivates the {profile} configuration profile"}
		out = append(out, gestureCatalogueScript{NVDAScript: s,
			display: nvdalocale.TNamed(loc, "", s.Doc, map[string]string{"profile": p.name})})
	}
	return out
}

// fill makes gd's tree anew (_fillAllGestures): the scripts by category,
// each with the user's gestures (NVDASettings.Gestures, by id) first,
// then the factory ones the user hasn't bound or unbound.
func fillGestures(gd *gesturesDialog) {
	gd.all, gd.filtered, gd.filterOn, gd.sel = nil, nil, false, gestureSel{}
	catalogue := gestureCatalogue(gd.loc, gd.st, gd.browse)
	classOf := map[string]string{}
	for _, s := range catalogue {
		classOf[s.Name] = s.Class
	}
	user := nvdaSettingsOf(gd.st).Gestures
	ids := slices.Sorted(maps.Keys(user))
	userAdds := map[string][]string{}
	handled := map[string]bool{} // class + id
	none := map[string]bool{}
	for _, id := range ids {
		nid := preset.NormalizeNVDAGesture(id)
		script := user[id]
		if script == preset.NVDAGestureNone {
			none[nid] = true
			continue
		}
		cls, ok := classOf[script]
		if !ok {
			continue
		}
		handled[cls+" "+nid] = true
		userAdds[script] = append(userAdds[script], nid)
	}
	cats := map[string]*gestureCat{}
	for _, s := range catalogue {
		name := nvdalocale.T(gd.loc, s.CategoryCtx, s.Category)
		c := cats[name]
		if c == nil {
			c = &gestureCat{name: name, emu: s.Category == gesturesKbEmuCategory, node: gestureNode(gd)}
			cats[name] = c
			gd.all = append(gd.all, c)
		}
		gs := &gestureScript{name: s.display, script: s.Name, class: s.Class, removed: map[string]*gestureVM{}, node: gestureNode(gd)}
		for _, nid := range userAdds[s.Name] {
			gs.gestures = append(gs.gestures, &gestureVM{id: nid, node: gestureNode(gd)})
		}
		for _, g := range s.Gestures {
			nid := preset.NormalizeNVDAGesture(g)
			if handled[s.Class+" "+nid] || none[nid] || slices.ContainsFunc(gs.gestures, func(x *gestureVM) bool { return x.id == nid }) {
				continue
			}
			gs.gestures = append(gs.gestures, &gestureVM{id: nid, node: gestureNode(gd)})
		}
		// A category's scripts are keyed by display name: the last wins.
		if i := slices.IndexFunc(c.scripts, func(x *gestureScript) bool { return x.name == gs.name }); i >= 0 {
			c.scripts[i] = gs
			continue
		}
		c.scripts = append(c.scripts, gs)
	}
	if _, ok := cats[nvdalocale.T(gd.loc, "", gesturesKbEmuCategory)]; !ok {
		gd.all = append(gd.all, &gestureCat{name: nvdalocale.T(gd.loc, "", gesturesKbEmuCategory), emu: true, node: gestureNode(gd)})
	}
	slices.SortStableFunc(gd.all, func(x, y *gestureCat) int { return strings.Compare(strings.ToLower(x.name), strings.ToLower(y.name)) })
	for _, c := range gd.all {
		slices.SortStableFunc(c.scripts, func(x, y *gestureScript) int {
			return strings.Compare(strings.ToLower(x.name), strings.ToLower(y.name))
		})
	}
}

// cats are the categories the tree shows: those the filter keeps.
func gestureCats(gd *gesturesDialog) []*gestureCat {
	if gd.filterOn {
		return gd.filtered
	}
	return gd.all
}

// gestureFilterMatch matches a filter's words: every one in a script's
// name, in any order, ignoring case (filter's lookaheads; re.escape'd
// text split at escaped spaces, so each space splits).
func gestureFilterMatch(filter, name string) bool {
	name = strings.ToLower(name)
	for _, w := range strings.Split(strings.ToLower(filter), " ") {
		if !strings.Contains(name, w) {
			return false
		}
	}
	return true
}

// filter is the filter edit's text changing (onFilterChange): the tree
// unselected, the scripts matching text listed by category, the tree
// collapsed, every category expanded when 10 scripts or fewer are listed.
func filterGestures(gd *gesturesDialog, text string) {
	gd.sel = gestureSel{}
	gd.filterOn, gd.filtered = text != "", nil
	if text != "" {
		for _, c := range gd.all {
			var keep []*gestureScript
			for _, s := range c.scripts {
				if gestureFilterMatch(text, s.name) {
					keep = append(keep, s)
				}
			}
			if len(keep) > 0 {
				gd.filtered = append(gd.filtered, &gestureCat{name: c.name, emu: c.emu, scripts: keep, orig: c, node: gestureNode(gd)})
			}
		}
	}
	// doRefresh(postFilter=True): CollapseAll, then the categories expanded
	// with 10 results or fewer.
	n := 0
	for _, c := range gestureCats(gd) {
		c.expanded = false
		for _, s := range c.scripts {
			s.expanded = false
		}
		n += len(c.scripts)
	}
	if gd.filterOn && n <= 10 {
		for _, c := range gd.filtered {
			c.expanded = true
		}
	}
}

// gesturesFilterChanged is the filter edit's EVT_TEXT.
func gesturesFilterChanged(d *settingsPanel) { filterGestures(d.gestures, d.texts[igFilter]) }

// catName is c's display name in the tree: with the filter on, with its
// results.
func gestureCatName(gd *gesturesDialog, c *gestureCat) string {
	if !gd.filterOn {
		return c.name
	}
	n := len(c.scripts)
	return nvdalocale.TNNamed(gd.loc, "", "{category} ({nbResults} result)", "{category} ({nbResults} results)", n,
		map[string]string{"category": c.name, "nbResults": strconv.Itoa(n)})
}

// scriptHasChildren reports whether s has gestures under it in the tree.
func scriptHasChildren(s *gestureScript) bool { return !s.pendingEmu && len(s.gestures) > 0 }

// visible are the tree's visible items, in order.
func visibleGestures(gd *gesturesDialog) []gestureSel {
	var out []gestureSel
	for _, c := range gestureCats(gd) {
		out = append(out, gestureSel{cat: c})
		if !c.expanded {
			continue
		}
		for _, s := range c.scripts {
			out = append(out, gestureSel{cat: c, script: s})
			if !s.expanded || !scriptHasChildren(s) {
				continue
			}
			for _, g := range s.gestures {
				out = append(out, gestureSel{cat: c, script: s, gesture: g})
			}
		}
	}
	return out
}

// focusTree is the tree getting the focus: a tree view with no selection
// selects its first item.
func focusGestureTree(gd *gesturesDialog) {
	if gd.sel.cat == nil && len(gestureCats(gd)) > 0 {
		gd.sel = gestureSel{cat: gestureCats(gd)[0]}
	}
}

// gestureOp is what a button or the context menu does.
type gestureOp int

const (
	gestureAddOp gestureOp = iota
	gestureChangeOp
	gestureRemoveOp
)

// gestureCan reports whether op applies to the selection
// (_refreshButtonState: the leaf's canAdd, canChange, canRemove; nothing
// while a gesture is being entered).
func gestureCan(gd *gesturesDialog, op gestureOp) bool {
	if gd == nil || gd.expectScript != nil || gd.expectEmu != nil || gd.sel.cat == nil {
		return false
	}
	s := gd.sel
	switch {
	case s.gesture != nil:
		return s.gesture.id != "" && (op == gestureChangeOp || op == gestureRemoveOp)
	case s.script != nil && s.script.pendingEmu:
		return false
	case s.script != nil && s.script.emu:
		return op == gestureAddOp || len(s.script.gestures) == 0
	case s.script != nil:
		return op == gestureAddOp
	}
	return s.cat.emu && op == gestureAddOp
}

// keyLabelMsgs are keyLabels.localizedKeyLabels: NVDA's key names, lower
// case, and their labels' message ids.
var keyLabelMsgs = map[string]string{
	"browserback": "back", "browserforward": "forward", "browserrefresh": "refresh", "browserstop": "browser stop",
	"browsersearch": "search page", "browserfavorites": "favorites", "browserhome": "home page", "volumemute": "mute",
	"volumedown": "volume down", "volumeup": "volume up", "medianexttrack": "next track", "mediaprevtrack": "previous track",
	"mediastop": "stop", "mediaplaypause": "play pause", "launchmail": "email", "launchmediaplayer": "media player",
	"launchapp1": "custom application 1", "launchapp2": "custom application 2", "backspace": "backspace",
	"capslock": "caps lock", "control": "ctrl", "alt": "alt", "shift": "shift", "windows": "windows", "enter": "enter",
	"numpadenter": "numpad enter", "escape": "escape", "space": "space", "pageup": "page up", "pagedown": "page down",
	"end": "end", "home": "home", "delete": "delete", "numpaddelete": "numpad delete", "leftarrow": "left arrow",
	"rightarrow": "right arrow", "uparrow": "up arrow", "downarrow": "down arrow", "applications": "applications",
	"numlock": "num lock", "printscreen": "print screen", "scrolllock": "scroll lock", "numpad4": "numpad 4",
	"numpad6": "numpad 6", "numpad8": "numpad 8", "numpad2": "numpad 2", "numpad9": "numpad 9", "numpad3": "numpad 3",
	"numpad1": "numpad 1", "numpad7": "numpad 7", "numpad5": "numpad 5", "numpaddivide": "numpad divide",
	"numpadmultiply": "numpad multiply", "numpadminus": "numpad minus", "numpadplus": "numpad plus",
	"numpaddecimal": "numpad decimal", "numpadinsert": "numpad insert", "numlocknumpad0": "numLock numpad 0",
	"numlocknumpad1": "numLock numpad 1", "numlocknumpad2": "numLock numpad 2", "numlocknumpad3": "numLock numpad 3",
	"numlocknumpad4": "numLock numpad 4", "numlocknumpad5": "numLock numpad 5", "numlocknumpad6": "numLock numpad 6",
	"numlocknumpad7": "numLock numpad 7", "numlocknumpad8": "numLock numpad 8", "numlocknumpad9": "numLock numpad 9",
	"insert": "insert", "leftcontrol": "left control", "rightcontrol": "right control", "leftwindows": "left windows",
	"leftshift": "left shift", "rightshift": "right shift", "leftalt": "left alt", "rightalt": "right alt",
	"rightwindows": "right windows", "break": "break", "tab": "tab",
}

// keyboardModifierNames are the keys KeyboardInputGesture.NORMAL_MODIFIER_KEYS
// has, by NVDA's name.
var keyboardModifierNames = map[string]bool{
	"control": true, "leftcontrol": true, "rightcontrol": true, "shift": true, "leftshift": true, "rightshift": true,
	"alt": true, "leftalt": true, "rightalt": true, "windows": true, "leftwindows": true, "rightwindows": true,
}

// keyLabelOf is NVDA's key name k's label in loc (its name when it has none).
func keyLabelOf(loc *nvdalocale.Locale, k string) string {
	msg, ok := keyLabelMsgs[k]
	switch {
	case !ok:
		return k
	case k == "tab":
		return nvdalocale.T(loc, "keyLabel", msg)
	}
	return nvdalocale.T(loc, "", msg)
}

// touchActionMsgs are touchTracker.TouchAction's display strings (pgettext
// "touch action"), by its value.
var touchActionMsgs = map[string]string{
	"tap": "tap", "hold": "hold", "tapandhold": "tap and hold", "flickup": "flick up", "flickdown": "flick down",
	"flickleft": "flick left", "flickright": "flick right", "hoverdown": "hover down", "hover": "hover",
	"hoverup": "hover up", "pinchin": "pinch in", "pinchout": "pinch out",
	"flickrightthenleft": "flick right then left", "flickleftthenright": "flick left then right",
	"flickupthendown": "flick up then down", "flickdownthenup": "flick down then up",
	"flickrightthenup": "flick right then up", "flickrightthendown": "flick right then down",
	"flickleftthenup": "flick left then up", "flickleftthendown": "flick left then down",
	"flickupthenright": "flick up then right", "flickupthenleft": "flick up then left",
	"flickdownthenright": "flick down then right", "flickdownthenleft": "flick down then left",
}

var (
	reKbGesture    = regexp.MustCompile(`^kb(?:\((.+?)\))?:(.*)$`)
	reTouchGesture = regexp.MustCompile(`^ts(?:\((.+?)\))?:(.*)$`)
)

// gestureDisplay is gesture id (normalized) as inputCore's
// getDisplayTextForGestureIdentifier gives it, in loc: its source and its
// main part; ok false for a source it doesn't know.
func gestureDisplay(loc *nvdalocale.Locale, id string) (source, main string, ok bool) {
	if m := reKbGesture.FindStringSubmatch(id); m != nil {
		// KeyboardInputGesture.getDisplayTextForIdentifier.
		switch m[1] {
		case "desktop", "laptop":
			source = nvdalocale.TF(loc, "", "%s keyboard", nvdalocale.T(loc, "", m[1]))
		default:
			source = nvdalocale.T(loc, "", "keyboard, all layouts")
		}
		var names []string
		var numLock, mainKey string
		keys := strings.Split(m[2], "+")
		if strings.HasSuffix(m[2], "++") {
			keys = append(strings.Split(strings.TrimSuffix(m[2], "++"), "+"), "+")
		}
		if i := slices.Index(keys, "nvda"); i >= 0 {
			names = append(names, "NVDA")
			keys = slices.Delete(keys, i, i+1)
		}
		for _, k := range keys {
			label := keyLabelOf(loc, k)
			switch {
			case keyboardModifierNames[k]:
				names = append(names, label)
			case k == "numlock":
				numLock = label
			default:
				mainKey = label
			}
		}
		if numLock != "" {
			names = append(names, numLock)
		}
		if mainKey != "" {
			names = append(names, mainKey)
		}
		return source, strings.Join(names, "+"), true
	}
	if m := reTouchGesture.FindStringSubmatch(id); m != nil {
		// TouchInputGesture.getDisplayTextForIdentifier.
		var actions []string
		for _, part := range strings.Split(m[2], "+") {
			subs := strings.Split(part, "_")
			action := ""
			foundAction, foundPlural := false, false
			for i := len(subs) - 1; i >= 0; i-- {
				sub := subs[i]
				if !foundAction {
					msg, known := touchActionMsgs[sub]
					if !known {
						return "", "", false
					}
					action, foundAction = nvdalocale.T(loc, "touch action", msg), true
					continue
				}
				if !foundPlural {
					if slices.Contains([]string{"single", "double", "triple", "quadruple"}, sub) {
						action = nvdalocale.TNamed(loc, "", sub+" {action}", map[string]string{"action": action})
						foundPlural = true
						continue
					}
				}
				if slices.Contains([]string{"left", "right", "top", "bottom"}, sub) {
					edge := nvdalocale.T(loc, "touch edge", sub+" edge")
					action = nvdalocale.TNamed(loc, "", "{edgeLabel} {action}", map[string]string{"edgeLabel": edge, "action": action})
					continue
				}
				if n, cut := strings.CutSuffix(sub, "finger"); cut {
					if fingers, err := strconv.Atoi(n); err == nil && fingers > 1 {
						action = nvdalocale.TNNamed(loc, "", "{numFingers} finger {action}", "{numFingers} finger {action}", fingers,
							map[string]string{"numFingers": n, "action": action})
					}
				}
				break
			}
			actions = append(actions, action)
		}
		source = nvdalocale.T(loc, "", "Touch screen")
		if m[1] != "" {
			mode := m[1]
			if slices.Contains([]string{"text", "object", "browse"}, mode) {
				mode = nvdalocale.T(loc, "", mode+" mode")
			}
			source += ", " + mode
		}
		return source, strings.Join(actions, " + "), true
	}
	if rest, cut := strings.CutPrefix(id, "bk:"); cut {
		// BrailleInputGesture.getDisplayTextForIdentifier.
		source = nvdalocale.T(loc, "", "braille keyboard")
		switch rest {
		case "dots+space":
			return source, nvdalocale.T(loc, "", "space with any dots"), true
		case "dots":
			return source, nvdalocale.T(loc, "", "any dots"), true
		}
		dots, space := 0, false
		for _, p := range strings.Split(rest, "+") {
			if p == "space" {
				space = true
			} else if n, err := strconv.Atoi(strings.TrimPrefix(p, "dot")); err == nil && n >= 1 && n <= 8 {
				dots |= 1 << (n - 1)
			}
		}
		out := ""
		switch {
		case space && dots != 0:
			out = nvdalocale.T(loc, "", "space with dot")
		case dots != 0:
			out = nvdalocale.T(loc, "", "dot")
		case space:
			out = nvdalocale.T(loc, "", "space")
		}
		if dots != 0 {
			var b strings.Builder
			for i := range 8 {
				if dots&(1<<i) != 0 {
					b.WriteString(strconv.Itoa(i + 1))
				}
			}
			out += " " + b.String()
		}
		return source, out, true
	}
	return "", "", false
}

// formatGesture is gesture id (normalized) as the dialog names it
// (_formatGesture): "{main} ({source})", or the id when NVDA can't name it.
func formatGesture(loc *nvdalocale.Locale, id string) string {
	source, main, ok := gestureDisplay(loc, id)
	if !ok {
		return id
	}
	return nvdalocale.TNamed(loc, "", "{main} ({source})", map[string]string{"main": main, "source": source})
}

// selText is sel's item's text in the tree.
func gestureSelText(gd *gesturesDialog, sel gestureSel) string {
	switch {
	case sel.gesture != nil && sel.gesture.id == "":
		return nvdalocale.T(gd.loc, "", gesturePendingText)
	case sel.gesture != nil:
		return formatGesture(gd.loc, sel.gesture.id)
	case sel.script != nil && sel.script.pendingEmu:
		return nvdalocale.T(gd.loc, "", gestureEmuPending)
	case sel.script != nil:
		return sel.script.name
	}
	return gestureCatName(gd, sel.cat)
}

// selNode is sel's item's node number.
func selNode(sel gestureSel) int {
	switch {
	case sel.gesture != nil:
		return sel.gesture.node
	case sel.script != nil:
		return sel.script.node
	}
	return sel.cat.node
}

// gesturesControlElement is d's focused control (or its context menu) as
// NVDA sees it, in loc.
func gesturesControlElement(loc *nvdalocale.Locale, d *settingsPanel) *preset.FocusedElement {
	str := func(s string) *string { return &s }
	num := func(n int) *int { return &n }
	gd := d.gestures
	if m := gd.menu; m != nil {
		return gestureMenuElement(loc, m)
	}
	ctx := []preset.ContextItem{{Role: "dialog", Name: nvdalocale.T(loc, "", gesturesTitle)}}
	switch d.focus {
	case panelOK:
		return &preset.FocusedElement{Role: str("button"), Name: str(nvdalocale.T(loc, "", "OK")), NodeID: nodeIGOK, Context: ctx}
	case panelCancel:
		return &preset.FocusedElement{Role: str("button"), Name: str(nvdalocale.T(loc, "", "Cancel")), NodeID: nodeIGCancel, Context: ctx}
	case igTree:
		sel := gd.sel
		if sel.cat == nil {
			return &preset.FocusedElement{Role: str("tree"), NodeID: nodeIGTree, Context: ctx}
		}
		var level, pos, size int
		switch {
		case sel.gesture != nil:
			level, pos, size = 3, slices.Index(sel.script.gestures, sel.gesture)+1, len(sel.script.gestures)
		case sel.script != nil:
			level, pos, size = 2, slices.Index(sel.cat.scripts, sel.script)+1, len(sel.cat.scripts)
		default:
			level, pos, size = 1, slices.Index(gestureCats(gd), sel.cat)+1, len(gestureCats(gd))
		}
		fe := &preset.FocusedElement{Role: str("treeitem"), Name: str(gestureSelText(gd, sel)), NodeID: nodeIGItem + selNode(sel),
			PosInSet: num(pos), SetSize: num(size), NVDAPosInSet: pos, NVDASetSize: size,
			Context: append(ctx, preset.ContextItem{Role: "tree"})}
		switch {
		case sel.gesture != nil:
		case sel.script != nil:
			if scriptHasChildren(sel.script) {
				x := sel.script.expanded
				fe.Expanded = &x
			}
		case len(sel.cat.scripts) > 0:
			x := sel.cat.expanded
			fe.Expanded = &x
		}
		fe.Level = num(level)
		fe.TrackTreeLevel, fe.LastTreeLevel = true, gd.st.treeLevel
		return fe
	}
	c := d.ctls[d.focus]
	label := ctlLabel(loc, c)
	name, _ := stripAccel(label)
	fe := &preset.FocusedElement{Name: str(name), NodeID: nodeIGControl + d.focus, Context: ctx}
	fe.KeyShortcuts = accelOf(label)
	switch c.kind {
	case ctlButton:
		fe.Role = str("button")
	case ctlEdit:
		fe.Role, fe.Value = str("textbox"), str(d.texts[d.focus])
	}
	return fe
}

// gestureMenuElement is context menu m's focus as NVDA sees it, in loc:
// the menu ("Context", the name Windows gives a context menu), or its
// selected item.
func gestureMenuElement(loc *nvdalocale.Locale, m *gestureMenu) *preset.FocusedElement {
	str := func(s string) *string { return &s }
	if m.sel < 0 {
		return &preset.FocusedElement{Role: str("menu"), Name: str(gestureMenuName), NodeID: nodeIGMenu}
	}
	label := m.labels[m.sel]
	if !m.layout {
		label = nvdalocale.T(loc, "", label)
	}
	name, _ := stripAccel(label)
	fe := &preset.FocusedElement{Role: str("menuitem"), Name: str(name), NodeID: nodeIGMenuItem + m.sel,
		Context: []preset.ContextItem{{Role: "menu", Name: gestureMenuName}}}
	if k := menuAccessKey(label); k != "" {
		fe.KeyShortcuts = str(k)
	}
	return fe
}

// gestureSay says d's focus: its context menu's as a menu's focus moves
// (sayMenu), else as saySettingsControl does.
func gestureSay(a *announcer, d *settingsPanel) {
	gd := d.gestures
	if gd.menu == nil {
		saySettingsControl(a, d)
		return
	}
	cur := gestureMenuElement(localeOf(a), gd.menu)
	var prev *preset.FocusedElement
	if gd.menu.sel >= 0 {
		prev = &preset.FocusedElement{Context: cur.Context}
	}
	sayNVDA(a, preset.AnnounceNVDA(localeOf(a), settingsOf(a), cur, prev)...)
	d.last = cur
}

// gesturesDialogName is the dialog for the agent.
const gesturesDialogName = "NVDA's Input Gestures dialog"

// gestureTreeKey handles k in the tree; ok is false for a key it leaves to
// the dialog (Tab, Alt with a letter, Escape, NVDA's commands).
func gestureTreeKey(a *announcer, d *settingsPanel, k key) (string, bool) {
	gd := d.gestures
	name := gesturesDialogName
	burst := a.nvda.typingBurst
	vis := visibleGestures(gd)
	at := slices.IndexFunc(vis, func(v gestureSel) bool { return v == gd.sel })
	move := func(i int) (string, bool) {
		if len(vis) == 0 {
			return name + ": the tree is empty (the filter keeps no script).", true
		}
		i = max(0, min(i, len(vis)-1))
		if i == at {
			return name + ": no more items that way in the tree.", true
		}
		gd.sel = vis[i]
		saySettingsControl(a, d)
		return name + ": selected another item in the tree.", true
	}
	contextMenu := k.base == "Applications" || k.base == "Enter" || k.shift && k.base == "F10"
	switch {
	case k.nvda || k.meta || k.alt || k.ctrl:
		return "", false
	case k.shift && !contextMenu && !singleChar(k):
		return "", false
	case contextMenu && (k.plain() || k.base == "F10"):
		return gestureContextMenu(a, d), true
	case k.base == "Escape" || k.base == "Tab":
		return "", false
	}
	switch k.base {
	case "ArrowDown":
		gd.search = ""
		return move(at + 1)
	case "ArrowUp":
		gd.search = ""
		return move(at - 1)
	case "Home":
		gd.search = ""
		return move(0)
	case "End":
		gd.search = ""
		return move(len(vis) - 1)
	case "ArrowRight", "ArrowLeft":
		gd.search = ""
		if at < 0 {
			return move(0)
		}
		sel := gd.sel
		expanded, hasChildren := false, false
		switch {
		case sel.gesture != nil:
		case sel.script != nil:
			expanded, hasChildren = sel.script.expanded, scriptHasChildren(sel.script)
		default:
			expanded, hasChildren = sel.cat.expanded, len(sel.cat.scripts) > 0
		}
		setExpanded := func(x bool) {
			if sel.script != nil {
				sel.script.expanded = x
			} else {
				sel.cat.expanded = x
			}
		}
		switch {
		case k.base == "ArrowRight" && hasChildren && !expanded:
			setExpanded(true)
			saySettingsControl(a, d)
			// TreeViewItem.event_stateChange: how many items it has.
			n := len(sel.cat.scripts)
			if sel.script != nil {
				n = len(sel.script.gestures)
			}
			sayNVDA(a, nvdalocale.TN(localeOf(a), "", "%s item", "%s items", n, strconv.Itoa(n)))
			return name + ": expanded the item.", true
		case k.base == "ArrowRight" && hasChildren:
			return move(at + 1)
		case k.base == "ArrowLeft" && hasChildren && expanded:
			setExpanded(false)
			saySettingsControl(a, d)
			return name + ": collapsed the item.", true
		case k.base == "ArrowLeft" && sel.gesture != nil:
			gd.sel = gestureSel{cat: sel.cat, script: sel.script}
			saySettingsControl(a, d)
			return name + ": selected the item's parent.", true
		case k.base == "ArrowLeft" && sel.script != nil:
			gd.sel = gestureSel{cat: sel.cat}
			saySettingsControl(a, d)
			return name + ": selected the item's parent.", true
		}
		return name + ": nothing to move to that way.", true
	case "Delete":
		gd.search = ""
		if gd.sel.gesture != nil && gestureCan(gd, gestureRemoveOp) {
			return gestureRemove(a, d, false), true
		}
		return name + ": Delete removes only a gesture (with no gesture being entered): nothing happened.", true
	case "Space", "Backspace":
		gd.search = ""
		return name + ": that key does nothing in the tree.", true
	}
	if !singleChar(k) {
		gd.search = ""
		return name + ": that key isn't simulated in the tree (the arrows, Home, End and type-ahead are).", true
	}
	// The tree view's incremental search over its visible items.
	ch := strings.ToLower(k.base)
	if !burst {
		gd.search = ""
	}
	if gd.search != ch {
		gd.search += ch
	}
	if len(vis) == 0 {
		return name + ": the tree is empty.", true
	}
	from := max(at, 0)
	order := append(append([]gestureSel{}, vis[from:]...), vis...)
	if len([]rune(gd.search)) == 1 && at >= 0 {
		order = order[1:]
	}
	for _, v := range order {
		if strings.HasPrefix(strings.ToLower(gestureSelText(gd, v)), gd.search) {
			gd.sel = v
			saySettingsControl(a, d)
			return name + ": selected the item starting with what was typed.", true
		}
	}
	return name + ": no item starts with what was typed (the tree beeped).", true
}

// gestureContextMenu is the tree's context menu (onContextMenu, Enter's
// EVT_TREE_ITEM_ACTIVATED too): Add, Change and Remove as they apply to
// the selection; with none, the empty menu shows nothing.
func gestureContextMenu(a *announcer, d *settingsPanel) string {
	gd := d.gestures
	m := &gestureMenu{sel: -1, target: gd.sel}
	for _, op := range []struct {
		op    gestureOp
		label string
		act   func() string
	}{
		{gestureAddOp, "&Add", func() string { return gestureAdd(a, d) }},
		{gestureChangeOp, "C&hange", func() string { return gestureChange(a, d) }},
		{gestureRemoveOp, "&Remove", func() string { return gestureRemove(a, d, true) }},
	} {
		if gestureCan(gd, op.op) {
			m.labels, m.acts = append(m.labels, op.label), append(m.acts, op.act)
		}
	}
	if len(m.labels) == 0 {
		return gesturesDialogName + ": the context menu has nothing for that item (a category, or a gesture being entered), so it showed nothing."
	}
	gd.menu = m
	gestureSay(a, d)
	return gesturesDialogName + ": opened the tree's context menu (" + strings.Join(stripLabels(m.labels), ", ") +
		"): Down arrow selects an item, Enter or its access letter chooses it, Escape closes it."
}

// stripLabels are labels without their "&".
func stripLabels(labels []string) []string {
	out := make([]string, len(labels))
	for i, l := range labels {
		out[i], _ = stripAccel(l)
	}
	return out
}

// gestureMenuKey handles k while the dialog's context menu is open.
func gestureMenuKey(a *announcer, d *settingsPanel, k key) string {
	gd := d.gestures
	m := gd.menu
	n := len(m.labels)
	move := func(i int) string {
		m.sel = i
		gestureSay(a, d)
		return gesturesDialogName + ": the context menu moved to another item."
	}
	switch {
	case k.plain() && k.base == "ArrowDown":
		if m.sel < 0 {
			return move(0)
		}
		return move((m.sel + 1) % n)
	case k.plain() && k.base == "ArrowUp":
		if m.sel < 0 {
			return move(n - 1)
		}
		return move((m.sel - 1 + n) % n)
	case k.plain() && k.base == "Home":
		return move(0)
	case k.plain() && k.base == "End":
		return move(n - 1)
	case k.plain() && k.base == "Enter" && m.sel >= 0:
		return closeGestureMenu(a, d, m.sel)
	case k.plain() && (k.base == "Escape" || k.base == "Enter"):
		return closeGestureMenu(a, d, -1)
	case !k.ctrl && !k.alt && !k.meta && !k.nvda && singleChar(k) && !m.layout:
		r := []rune(strings.ToLower(k.base))[0]
		for i, l := range m.labels {
			if _, acc := stripAccel(nvdalocale.T(localeOf(a), "", l)); acc == r {
				return closeGestureMenu(a, d, i)
			}
		}
		return gesturesDialogName + ": no item of the context menu has that access key, so nothing happened."
	}
	return gesturesDialogName + ": the context menu is open: that key does nothing there, and it didn't reach the page."
}

// closeGestureMenu closes the context menu, choosing item i (-1: none). The
// layout choice menu closed without one takes its first id.
func closeGestureMenu(a *announcer, d *settingsPanel, i int) string {
	gd := d.gestures
	m := gd.menu
	gd.menu = nil
	if m.layout {
		if i < 0 {
			i = 0
		}
		return gestureAddChoice(a, d, m.target, m.ids[i])
	}
	if i < 0 {
		d.last = nil
		saySettingsControl(a, d)
		return gesturesDialogName + ": closed the context menu without choosing anything, back in the tree."
	}
	d.last = nil
	return m.acts[i]()
}

// treeFocus puts focus on the tree, selecting sel and expanding the
// items over it (doRefresh's focus).
func gestureTreeFocus(gd *gesturesDialog, d *settingsPanel, sel gestureSel) {
	gd.sel = sel
	if sel.cat != nil && sel.script != nil {
		sel.cat.expanded = true
		if sel.gesture != nil {
			sel.script.expanded = true
		}
	}
	d.focus = igTree
}

// realCat is c's category in the unfiltered tree.
func realCat(c *gestureCat) *gestureCat {
	if c.orig != nil {
		return c.orig
	}
	return c
}

// gestureAdd is the Add button (onAdd): on a script, a pending "Enter
// input gesture:" item last under it, selected; on the emulation category,
// a pending "Enter gesture to emulate:" script; the next key is captured.
func gestureAdd(a *announcer, d *settingsPanel) string {
	gd := d.gestures
	if !gestureCan(gd, gestureAddOp) {
		return gesturesDialogName + ": Add does nothing for that item."
	}
	sel := gd.sel
	if sel.script == nil {
		pending := &gestureScript{pendingEmu: true, node: gestureNode(gd)}
		sel.cat.scripts = append(sel.cat.scripts, pending)
		if c := realCat(sel.cat); c != sel.cat {
			c.scripts = append(c.scripts, pending)
		}
		gd.expectEmu, gd.capture = sel.cat, true
		gestureTreeFocus(gd, d, gestureSel{cat: sel.cat, script: pending})
		saySettingsControl(a, d)
		return gesturesDialogName + ": waits for the key to emulate (\"Enter gesture to emulate:\" is selected): the next key pressed that isn't a modifier alone is taken, whatever it is, and does nothing else."
	}
	return gestureStartPending(a, d, sel)
}

// gestureStartPending puts the pending item under sel's script and
// captures the next key.
func gestureStartPending(a *announcer, d *settingsPanel, sel gestureSel) string {
	gd := d.gestures
	s := sel.script
	s.pending = &gestureVM{node: gestureNode(gd)}
	s.gestures = append(s.gestures, s.pending)
	gd.expectScript, gd.expectTarget, gd.capture = s, gestureSel{cat: sel.cat, script: s}, true
	gestureTreeFocus(gd, d, gestureSel{cat: sel.cat, script: s, gesture: s.pending})
	saySettingsControl(a, d)
	return gesturesDialogName + ": waits for the gesture (\"Enter input gesture:\" is selected under " + strconv.Quote(s.name) +
		"): the next key pressed that isn't a modifier alone is taken, whatever it is (Tab, Escape and NVDA's commands too), and does nothing else; a menu then offers its ids for this layout and all layouts."
}

// gestureChange is the Change button (onChange): the selected gesture
// removed and a new one entered in its place; an emulation with no gesture
// removed and a new key to emulate entered.
func gestureChange(a *announcer, d *settingsPanel) string {
	gd := d.gestures
	if !gestureCan(gd, gestureChangeOp) {
		return gesturesDialogName + ": Change does nothing for that item."
	}
	sel := gd.sel
	if sel.gesture == nil {
		removeEmulation(sel.cat, sel.script)
		gd.sel = gestureSel{cat: sel.cat}
		return gestureAdd(a, d)
	}
	removeGestureItem(sel.script, sel.gesture)
	return gestureStartPending(a, d, gestureSel{cat: sel.cat, script: sel.script})
}

// removeGestureItem is _ScriptVM.removeGesture.
func removeGestureItem(s *gestureScript, g *gestureVM) {
	if i := slices.Index(s.added, g); i >= 0 {
		s.added = slices.Delete(s.added, i, i+1)
	} else {
		s.removed[g.id] = g
	}
	s.gestures = slices.DeleteFunc(s.gestures, func(x *gestureVM) bool { return x == g })
}

// removeEmulation takes emulation s out of category c (removeEmulation):
// one added in the dialog is dropped (it has no gesture to commit).
func removeEmulation(c *gestureCat, s *gestureScript) {
	drop := func(x *gestureScript) bool { return x == s }
	c.scripts = slices.DeleteFunc(c.scripts, drop)
	if r := realCat(c); r != c {
		r.scripts = slices.DeleteFunc(r.scripts, drop)
	}
}

// gestureRemoveButton is the Remove button.
func gestureRemoveButton(a *announcer, d *settingsPanel) string { return gestureRemove(a, d, true) }

// gestureRemove is onRemove (the button, the context menu's Remove, or
// Delete in the tree, byButton false): the selected gesture, or emulation
// with none, taken away; focus goes to the tree, on the item now at its
// place, else its parent.
func gestureRemove(a *announcer, d *settingsPanel, byButton bool) string {
	gd := d.gestures
	if !gestureCan(gd, gestureRemoveOp) {
		return gesturesDialogName + ": Remove does nothing for that item."
	}
	sel := gd.sel
	if sel.gesture == nil {
		i := slices.Index(sel.cat.scripts, sel.script)
		removeEmulation(sel.cat, sel.script)
		next := gestureSel{cat: sel.cat}
		if i < len(sel.cat.scripts) {
			next.script = sel.cat.scripts[i]
		}
		gestureTreeFocus(gd, d, next)
		saySettingsControl(a, d)
		return gesturesDialogName + ": removed the emulated key press."
	}
	s := sel.script
	i := slices.Index(s.gestures, sel.gesture)
	what := formatGesture(nil, sel.gesture.id)
	removeGestureItem(s, sel.gesture)
	note := " (applied by OK)."
	if i < len(s.gestures) {
		// The tree item stays, its text the next gesture's.
		gestureTreeFocus(gd, d, gestureSel{cat: sel.cat, script: s, gesture: s.gestures[i]})
		if !byButton {
			sayNVDA(a, gestureSelText(gd, gd.sel)) // nameChange on the focused item
			d.last = settingsControlElement(localeOf(a), d)
			return gesturesDialogName + ": removed " + strconv.Quote(what) + " from " + strconv.Quote(s.name) + "; the item now has the next gesture" + note
		}
	} else {
		gestureTreeFocus(gd, d, gestureSel{cat: sel.cat, script: s})
	}
	saySettingsControl(a, d)
	return gesturesDialogName + ": removed " + strconv.Quote(what) + " from " + strconv.Quote(s.name) + note
}

// gestureReset is the Reset to factory defaults button (onReset): NVDA
// asks first.
func gestureReset(a *announcer, d *settingsPanel) string {
	loc := localeOf(a)
	gd := d.gestures
	openPanelMessage(a, d, &panelMessage{title: nvdalocale.T(loc, "", gestureResetTitle), text: nvdalocale.T(loc, "", gestureResetText),
		yesNo: true, no: true, after: func(no bool) string {
			if no {
				saySettingsControl(a, d)
				return "NVDA's \"Reset gestures\" message box: answered No, back in its Input Gestures dialog; nothing was reset."
			}
			// userGestureMap.clear() and save(), at once.
			gd.st.settings.Gestures = nil
			gd.reset = true
			path := gestureSelPath(gd)
			fillGestures(gd)
			// doRefresh(): the tree's items anew (the filter's text left as it
			// is, not applied), the selection at its place, the focus on it.
			gd.sel = gestureSelAt(gd, path)
			d.focus = igTree
			d.last = nil
			saySettingsControl(a, d)
			return "NVDA reset its gestures to their factory defaults at once (NVDASettings.Gestures is now empty, whatever OK or Cancel do): the tree lists NVDA's own gestures; focus is on the tree."
		}})
	return "NVDA's \"Reset gestures\" message box asks whether to reset all gestures to their factory defaults (Yes resets them at once, No, the default, doesn't)."
}

// selPath is the selection's place in the tree, by index.
func gestureSelPath(gd *gesturesDialog) []int {
	sel := gd.sel
	if sel.cat == nil {
		return nil
	}
	path := []int{slices.Index(gestureCats(gd), sel.cat)}
	if sel.script != nil {
		path = append(path, slices.Index(sel.cat.scripts, sel.script))
		if sel.gesture != nil {
			path = append(path, slices.Index(sel.script.gestures, sel.gesture))
		}
	}
	return path
}

// selAt is the item at path, as near as the tree has it.
func gestureSelAt(gd *gesturesDialog, path []int) gestureSel {
	cats := gestureCats(gd)
	if len(path) == 0 || len(cats) == 0 {
		return gestureSel{}
	}
	sel := gestureSel{cat: cats[min(path[0], len(cats)-1)]}
	if len(path) > 1 && len(sel.cat.scripts) > 0 {
		sel.script = sel.cat.scripts[min(path[1], len(sel.cat.scripts)-1)]
		sel.cat.expanded = true
		if len(path) > 2 && len(sel.script.gestures) > 0 {
			sel.gesture = sel.script.gestures[min(path[2], len(sel.script.gestures)-1)]
			sel.script.expanded = true
		}
	}
	return sel
}

// gestureKeysOf is the key part of k's gesture id, "ctrl" as "control".
func gestureKeysOf(k key) string {
	id := gestureID(k)
	parts := strings.Split(id, "+")
	if strings.HasSuffix(id, "++") {
		parts = append(strings.Split(strings.TrimSuffix(id, "++"), "+"), "+")
	}
	for i, p := range parts {
		if p == "ctrl" {
			parts[i] = "control"
		}
	}
	return strings.Join(parts, "+")
}

// gestureIDsOf are the normalized ids of key k pressed in layout
// (KeyboardInputGesture.identifiers: the layout's, then all layouts').
func gestureIDsOf(layout preset.NVDAKeyboardLayout, k key) []string {
	keys := gestureKeysOf(k)
	name := "desktop"
	if layout == preset.NVDAKeyboardLaptop {
		name = "laptop"
	}
	return []string{preset.NormalizeNVDAGesture("kb(" + name + "):" + keys), preset.NormalizeNVDAGesture("kb:" + keys)}
}

// gesturesCapture takes key pressed while the dialog waits for a gesture
// (inputCore's captureFunc, before any script, input help or the dialog's
// own keys): a modifier alone is passed over, any other key is the
// gesture. ok is false when the dialog isn't waiting.
func gesturesCapture(a *announcer, st *nvdaState, pressed key) (string, bool) {
	if !gesturesOpen(st) {
		return "", false
	}
	d := st.settingsPanel
	gd := d.gestures
	if !gd.capture || d.msg != nil || gd.menu != nil {
		return "", false
	}
	if loneModifier(st, pressed) {
		return "NVDA's Input Gestures dialog still waits for the gesture: a modifier alone isn't one.", true
	}
	ids := gestureIDsOf(st.layout, pressed)
	if gd.expectEmu != nil {
		// _addKbEmuGestureCaptor: the last identifier, all layouts'.
		gd.capture = false
		return gestureAddEmulation(a, d, ids[1]), true
	}
	s := gd.expectScript
	if s.emu {
		// The emulated key itself is no gesture for its emulation.
		if _, main, _ := gestureDisplay(nil, ids[1]); main == emulationKeyName(s) {
			return "NVDA's Input Gestures dialog still waits for the gesture: the emulated key itself can't trigger its emulation.", true
		}
	}
	gd.capture = false
	// _addCaptured: more than one id, a menu offers them.
	m := &gestureMenu{sel: -1, layout: true, ids: ids, target: gd.expectTarget}
	for _, id := range ids {
		m.labels = append(m.labels, formatGesture(localeOf(a), id))
	}
	gd.menu = m
	gestureSay(a, d)
	return "NVDA's Input Gestures dialog took the key as the gesture and opened a menu of its ids: " + strings.Join(m.labels, ", ") +
		" (Down arrow selects one, Enter chooses it; Escape closes the menu, taking the first).", true
}

// emulationKeyName is emulation s's key as getDisplayTextForGestureIdentifier
// names it (its main part, in English).
func emulationKeyName(s *gestureScript) string {
	_, main, _ := gestureDisplay(nil, preset.NormalizeNVDAGesture(s.script))
	return main
}

// gestureAddChoice is _addChoice: gesture id added to the target script in
// place of the pending item, selected; one the script has already opens
// "Gesture already assigned", after which the next key is captured again.
func gestureAddChoice(a *announcer, d *settingsPanel, target gestureSel, id string) string {
	gd := d.gestures
	loc := localeOf(a)
	s := target.script
	pending := s.pending
	s.gestures = slices.DeleteFunc(s.gestures, func(x *gestureVM) bool { return x == pending })
	g, restored := s.removed[id]
	if restored {
		delete(s.removed, id)
	} else {
		if slices.ContainsFunc(s.gestures, func(x *gestureVM) bool { return x.id == id }) {
			s.gestures = append(s.gestures, pending)
			gd.expectScript = nil
			openPanelMessage(a, d, &panelMessage{title: nvdalocale.T(loc, "", gestureDupTitle), text: nvdalocale.T(loc, "", gestureDupText),
				after: func(bool) string {
					// _reenterPending.
					gd.expectScript, gd.expectTarget, gd.capture = s, target, true
					gestureTreeFocus(gd, d, gestureSel{cat: target.cat, script: s, gesture: pending})
					saySettingsControl(a, d)
					return "NVDA closed its \"Gesture already assigned\" message box: \"Enter input gesture:\" is selected again, and the next key pressed is taken as the gesture."
				}})
			return "NVDA didn't add the gesture: its \"Gesture already assigned\" message box says \"This gesture is already assigned to this script.\" (Enter closes it; the next key is then taken as the gesture again)."
		}
		g = &gestureVM{id: id, node: gestureNode(gd)}
		s.added = append(s.added, g)
	}
	s.gestures = append(s.gestures, g)
	s.pending = nil
	gd.expectScript = nil
	gestureTreeFocus(gd, d, gestureSel{cat: target.cat, script: s, gesture: g})
	d.last = nil
	saySettingsControl(a, d)
	return gesturesDialogName + ": added " + strconv.Quote(formatGesture(nil, id)) + " (" + id + ") to " + strconv.Quote(s.name) + ", selected in the tree (applied by OK)."
}

// gestureAddEmulation is _addCapturedKbEmu: an "Emulate key press: …"
// script for key id ("kb:…"), in place of the pending one, selected.
func gestureAddEmulation(a *announcer, d *settingsPanel, id string) string {
	gd := d.gestures
	c := gd.expectEmu
	gd.expectEmu = nil
	pendingAt := slices.IndexFunc(c.scripts, func(x *gestureScript) bool { return x.pendingEmu })
	var pending *gestureScript
	if pendingAt >= 0 {
		pending = c.scripts[pendingAt]
		removeEmulation(c, pending)
	}
	_, main, _ := gestureDisplay(localeOf(a), id)
	s := &gestureScript{name: nvdalocale.TNamed(localeOf(a), "", "Emulate key press: {emulateGesture}", map[string]string{"emulateGesture": main}),
		script: id, class: preset.NVDAGlobalCommandsClass, emu: true, removed: map[string]*gestureVM{}, node: gestureNode(gd)}
	c.scripts = append(c.scripts, s)
	if r := realCat(c); r != c {
		r.scripts = append(r.scripts, s)
	}
	gestureTreeFocus(gd, d, gestureSel{cat: c, script: s})
	saySettingsControl(a, d)
	return gesturesDialogName + ": added " + strconv.Quote(s.name) + " to the emulated keys, selected (Add gives it the gesture that presses it)."
}

// commitGestures is commitChanges: d's changes written to Gestures, and
// what wasn't kept, for the result.
func commitGestures(d *settingsPanel) (map[string]string, []string, bool) {
	gd := d.gestures
	user := maps.Clone(gd.st.settings.Gestures)
	if user == nil {
		user = map[string]string{}
	}
	var dropped []string
	changed := false
	deleteID := func(nid string, keep func(script string) bool) {
		for k, v := range user {
			if preset.NormalizeNVDAGesture(k) == nid && keep(v) {
				delete(user, k)
				changed = true
			}
		}
	}
	// otherHolds reports whether a user entry binds id to a script other
	// than script (and isn't "None").
	otherHolds := func(id, script string) bool {
		for k, v := range user {
			if preset.NormalizeNVDAGesture(k) == id && v != script && v != preset.NVDAGestureNone {
				return true
			}
		}
		return false
	}
	keyboard := func(id string) bool { return strings.HasPrefix(id, "kb") }
	for _, c := range gd.all {
		for _, s := range c.scripts {
			for _, id := range slices.Sorted(maps.Keys(s.removed)) {
				had := false
				for k, v := range user {
					if preset.NormalizeNVDAGesture(k) == id && v == s.script {
						had = true
					}
				}
				switch {
				case had:
					deleteID(id, func(v string) bool { return v == s.script })
				case !keyboard(id):
					dropped = append(dropped, formatGesture(nil, id)+" unbound from "+strconv.Quote(s.name)+" (a touch screen or braille keyboard gesture: not simulated)")
				case otherHolds(id, s.script):
					// Another script still holds the key (its class keeps its binding
					// in NVDA): that binding already overrides the factory script.
				default:
					deleteID(id, func(string) bool { return true })
					user[id] = preset.NVDAGestureNone
					changed = true
				}
			}
		}
	}
	for _, c := range gd.all {
		for _, s := range c.scripts {
			for _, g := range s.added {
				switch {
				case s.emu:
					dropped = append(dropped, formatGesture(nil, g.id)+" for "+strconv.Quote(s.name)+" (emulated key presses aren't simulated)")
					continue
				case !preset.NVDAGestureBindable(s.script):
					dropped = append(dropped, formatGesture(nil, g.id)+" for "+strconv.Quote(s.name)+" (it has no key of NVDA's for the simulation to run)")
					continue
				}
				for k, v := range user {
					if preset.NormalizeNVDAGesture(k) == g.id && v != s.script && v != preset.NVDAGestureNone {
						dropped = append(dropped, formatGesture(nil, g.id)+" no longer runs "+strconv.Quote(v)+" (the simulation keeps one script per key)")
					}
				}
				deleteID(g.id, func(string) bool { return true })
				user[g.id] = s.script
				changed = true
			}
		}
	}
	if len(user) == 0 {
		user = nil
	}
	return user, dropped, changed
}

// closeGesturesDialog closes d: with ok (onOk) its changes written to
// NVDASettings.Gestures at once (commitChanges, gestures.ini saved); else
// (Cancel) dropped. NVDA speaks the document's focus again.
func closeGesturesDialog(a *announcer, buf *vbuf, d *settingsPanel, ok bool) string {
	st := a.nvda
	gd := d.gestures
	var dropped []string
	changed := false
	if ok {
		var user map[string]string
		user, dropped, changed = commitGestures(d)
		if changed {
			st.settings.Gestures = user
		}
	}
	st.settingsPanel = nil
	returnToDocument(a, buf)
	note := ""
	if len(dropped) > 0 {
		note = " Not kept, as the simulation can't run them: " + strings.Join(dropped, "; ") + "."
	}
	reset := ""
	if gd.reset {
		reset = " (the reset to factory defaults stays)"
	}
	switch {
	case ok && changed:
		return "NVDA saved its Input Gestures dialog's changes (OK) to its gestures (NVDASettings.Gestures, now " + gesturesSummary(st.settings.Gestures) +
			"): they work from the next key on; back in the document." + note
	case ok:
		return "NVDA closed its Input Gestures dialog (OK): no gesture changed" + reset + "; back in the document." + note
	}
	return "NVDA closed its Input Gestures dialog without applying its changes (Cancel)" + reset + ", back in the document."
}

// gesturesSummary is gestures for the agent: "kb:j = nextArticle, …".
func gesturesSummary(gestures map[string]string) string {
	if len(gestures) == 0 {
		return "empty"
	}
	var out []string
	for _, k := range slices.Sorted(maps.Keys(gestures)) {
		out = append(out, k+" = "+gestures[k])
	}
	return strings.Join(out, ", ")
}

// gesturesControls are the dialog's objects for NVDA+B and object
// navigation: the filter edit, the tree's visible items, the buttons (those
// disabled unavailable), OK and Cancel.
func gesturesControls(loc *nvdalocale.Locale, d *settingsPanel) (*preset.FocusedElement, []*preset.FocusedElement) {
	at := func(focus int) *settingsPanel {
		c := *d
		c.focus, c.msg = focus, nil
		gd := *d.gestures
		gd.menu = nil
		c.gestures = &gd
		return &c
	}
	var ctls []*preset.FocusedElement
	for i, ctl := range d.ctls {
		if i == igTree {
			vis := visibleGestures(d.gestures)
			if len(vis) == 0 {
				c := at(i)
				c.gestures.sel = gestureSel{}
				ctls = append(ctls, settingsControlElement(loc, c))
			}
			for _, v := range vis {
				c := at(i)
				c.gestures.sel = v
				ctls = append(ctls, settingsControlElement(loc, c))
			}
			continue
		}
		fe := settingsControlElement(loc, at(i))
		fe.Disabled = ctl.enabled != nil && !ctl.enabled(d)
		ctls = append(ctls, fe)
	}
	ok := settingsControlElement(loc, at(panelOK))
	ctls = append(ctls, ok, settingsControlElement(loc, at(panelCancel)))
	return windowRoot(ok), ctls
}

// nvdaScriptDisplay is script s's description in loc (its display name in
// the dialog, what input help says for it).
func nvdaScriptDisplay(loc *nvdalocale.Locale, s preset.NVDAScript) string {
	if s.DocArg != "" {
		return nvdalocale.TNamed(loc, s.DocCtx, s.Doc, map[string]string{"i": s.DocArg})
	}
	return nvdalocale.T(loc, s.DocCtx, s.Doc)
}
