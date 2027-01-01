package session

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/agenticcliorchestra/aclio-go-browser/nvdalocale"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// NVDA's menu (globalCommands' script_showGui, NVDA+N) and its Exit dialog
// (script_quit, NVDA+Q), windows of NVDA's own over the page.
//
// NVDA+N pops up the menu SysTrayIcon.__init__ builds (gui/__init__.py),
// as an installed copy, not in secure mode, with no pending update has it.
// The popup takes focus (its menuStart event), named "NVDA" by NVDA's app
// module (appModules/nvda.py's event_NVDAObject_init, buildVersion.name):
// NVDA says "NVDA menu", no item selected. The arrows then move between its
// items (the separators skipped, wrapping), Home and End go to its first
// and last; NVDA speaks an item as a focused menu item: its name without
// "&" (the role is silent on focus, silentRolesOnFocus), "subMenu" for a
// submenu (State.HASPOPUP), "not checked" for a check menu item, then its
// access key (oleacc's accKeyboardShortcut, the letter after "&"). Position
// information isn't guessed (guessObjectPositionInformationWhenUnavailable
// is off). Right arrow or Enter opens a submenu on its first item (a popup
// menu gaining focus says nothing, NVDAObject.event_focusEntered); Left
// arrow or Escape closes one, back on its item. Escape in the menu itself
// closes it, back where focus was: the page, or the NVDA window it was
// opened over. An item's access letter chooses it (opens its submenu or
// runs it); a letter several items share moves to the next of them.
//
// The items that the simulation has run as NVDA does: Settings... opens the
// settings dialog on its General panel (onNVDASettingsCommand; over it
// already open, it goes back to it: SettingsDialog's MultiInstanceError),
// Speech dictionaries' Default dictionary..., Voice dictionary... and
// Temporary dictionary... their dictionary dialogs (speechdictdialog.go),
// Punctuation/symbol pronunciation... the symbol pronunciation dialog
// (symbolsdialog.go), Configuration profiles... the Configuration Profiles
// dialog (onConfigProfilesCommand; profilesdialog.go),
// Input gestures... the Input Gestures dialog (onInputGesturesCommand;
// gesturesdialog.go),
// View log the Log Viewer on the simulation's log (NVDA+F1's entries;
// logViewer.activate), Revert to saved configuration and Save configuration
// as NVDA+Control+R and NVDA+Control+C do (onRevertToSavedConfigurationCommand,
// onSaveConfigurationCommand), Reset configuration to factory defaults
// resets and opens the "Factory Defaults Restored" message box with OK and
// Undo (_confirmRevertToDefaultConfiguration, FactoryResetUndoDialog), and
// Exit is NVDA+Q's (onExitCommand). The others close the menu, and the
// result says they aren't simulated.
//
// NVDA+Q opens the Exit dialog (ExitDialog, "Exit NVDA") with "Show exit
// options when exiting NVDA" (askToExit) on: focus on its "What would you
// like to &do?" choice (Exit, Restart, Restart with add-ons disabled and
// debug logging enabled, Restart with debug logging enabled), then OK and
// Cancel. Enter is OK (the default button), Escape Cancel, which goes back
// where focus was. OK on Exit exits NVDA (ExitDialog.onOk's
// core.triggerNVDAExit), and on any Restart restarts it (core.restart: the
// two "Restart with …" are plain restarts here); with askToExit off NVDA+Q
// exits at once. See nvdaexit.go for what exiting and restarting do.
// The dialog is a singleton: NVDA+Q with it open leaves it as it is.
//
// NVDA+N is blocked while a modal message box waits for an answer
// (blockAction.Context.MODAL_DIALOG_OPEN on script_showGui: the Find
// dialog's "0 matches", the settings, speech dictionary and symbol
// pronunciation dialogs' message boxes, "Factory Defaults Restored"): NVDA says "Action unavailable while a
// dialog requires a response". script_quit has no such block, but stacking
// the Exit dialog over a message box isn't simulated: NVDA+Q says nothing
// there and the result says so (with askToExit off NVDA doesn't exit:
// triggerNVDAExit refuses while a modal message box is active). Both work from NVDA's other windows (the Elements List, the
// Find dialog, the settings dialog, the speech dictionary dialogs, the
// symbol pronunciation dialog, the Log Viewer and message windows), which keep their state under the menu or the
// Exit dialog. NVDA's global commands that
// don't look at the page (windowGlobalKeys) work in them as in those, and
// its report commands answer at their focused control (nvdawindow.go).
// VoiceOver hears none of it.

// menuAction is what choosing a menu item does.
type menuAction int

const (
	menuSubmenu         menuAction = iota // opens its submenu
	menuNotSimulated                      // closes the menu: not simulated
	menuSettings                          // the settings dialog, General
	menuViewLog                           // the Log Viewer
	menuRevert                            // revert to the saved configuration
	menuFactoryDefaults                   // reset to factory defaults, with undo
	menuSave                              // save the configuration
	menuExit                              // NVDA+Q's
	menuDictDefault                       // the Default Dictionary dialog
	menuDictVoice                         // the voice dictionary's
	menuDictTemporary                     // the Temporary dictionary dialog
	menuSymbols                           // the Punctuation/symbol pronunciation dialog
	menuProfiles                          // the Configuration Profiles dialog
	menuGestures                          // the Input Gestures dialog
)

// menuItem is one of the NVDA menu's items: its label (gettext's msgid,
// with its access key's "&"), whether it is a check menu item (unchecked:
// the Speech viewer and Braille viewer aren't on), its submenu's items, and
// what it does; what is, for an item not simulated, what NVDA would do.
type menuItem struct {
	label string
	check bool
	sub   []menuItem
	act   menuAction
	what  string
}

func notSimulatedItem(label, what string) menuItem {
	return menuItem{label: label, act: menuNotSimulated, what: what}
}

// nvdaMenuItems is the NVDA menu, as SysTrayIcon.__init__ builds it, in its
// order (separators left out: the arrows pass them).
var nvdaMenuItems = []menuItem{
	{label: "&Preferences", sub: []menuItem{
		{label: "&Settings...", act: menuSettings},
		{label: "Speech &dictionaries", sub: []menuItem{
			{label: "&Default dictionary...", act: menuDictDefault},
			{label: "&Voice dictionary...", act: menuDictVoice},
			{label: "&Temporary dictionary...", act: menuDictTemporary},
		}},
		{label: "&Punctuation/symbol pronunciation...", act: menuSymbols},
		{label: "I&nput gestures...", act: menuGestures},
	}},
	{label: "&Tools", sub: []menuItem{
		{label: "View &log", act: menuViewLog},
		{label: "&Speech viewer", check: true, act: menuNotSimulated, what: "show its Speech Viewer window"},
		{label: "&Braille viewer", check: true, act: menuNotSimulated, what: "show its Braille Viewer window"},
		notSimulatedItem("&Add-on store...", "open its Add-on Store"),
		notSimulatedItem("&Python console", "open its Python console"),
		notSimulatedItem("&Create portable copy...", "open its Create portable copy dialog"),
		notSimulatedItem("Run System Accessibility Repair Tool...", "run Windows' accessibility COM registration fixes"),
		notSimulatedItem("Reload plugins", "reload its app modules and global plugins"),
	}},
	{label: "&Help", sub: []menuItem{
		notSimulatedItem("&User Guide", "open its User Guide in the web browser"),
		notSimulatedItem("Commands &Quick Reference", "open its Commands Quick Reference in the web browser"),
		notSimulatedItem("What's &new", "open its What's new document in the web browser"),
		notSimulatedItem("NV Access &web site", "open the NV Access web site in the web browser"),
		notSimulatedItem("&Help, training and support", "open NV Access's get help page in the web browser"),
		notSimulatedItem("NV Access &shop", "open NV Access's shop in the web browser"),
		notSimulatedItem("L&icense", "show its license"),
		notSimulatedItem("We&lcome dialog...", "open its Welcome dialog"),
		notSimulatedItem("&Check for update...", "check for an update"),
		notSimulatedItem("&About...", "open its About dialog"),
	}},
	{label: "&Configuration profiles...", act: menuProfiles},
	{label: "&Revert to saved configuration", act: menuRevert},
	{label: "Reset configuration to &factory defaults", act: menuFactoryDefaults},
	{label: "&Save configuration", act: menuSave},
	notSimulatedItem("&Donate", "open NV Access's donate page in the web browser"),
	{label: "E&xit", act: menuExit},
}

// nvdaMenu is the open NVDA menu.
type nvdaMenu struct {
	// path is the selected item in each open menu, the NVDA menu's first:
	// [-1] while the menu itself has focus, no item selected.
	path []int
	// title is the foreground window's title (NVDA+T): NVDA's main frame
	// ("NVDA", which prePopup raises) over the page, else the NVDA window
	// the menu is over.
	title string
}

// The NVDA's menu's NodeIDs: the menu's, and its items' (menuNode plus
// 1000 + each level's place, + 1, by a power of ten).
const (
	menuNode        = 600
	exitNodeChoice  = 650
	exitNodeOK      = 651
	exitNodeCancel  = 652
	undoNodeOK      = 660
	undoNodeUndo    = 661
	menuItemNodeAt  = 6000
	exitDialogTitle = "Exit NVDA"
	undoBoxTitle    = "Factory Defaults Restored"
	undoBoxText     = "Your configuration has been reset to factory defaults.\nChoose OK to keep factory defaults, or Undo to restore your previous configuration."
	askToExitNote   = "Show exit options when exiting NVDA"
	modalBlocked    = "Action unavailable while a dialog requires a response"
)

// nvdaGuiOpen reports whether NVDA's menu, its Exit dialog or its "Factory
// Defaults Restored" message box, or its screen curtain warning dialog,
// is open.
func nvdaGuiOpen(st *nvdaState) bool {
	return st != nil && (st.nvdaMenu != nil || st.exitDialog != nil || st.factoryUndo != nil || st.curtain.dialog != nil)
}

// modalBoxOpen reports whether one of NVDA's modal message boxes waits for
// an answer (gui.message.isModalMessageBoxActive): the Find dialog's "0
// matches", one the settings dialog opened, "Factory Defaults Restored" or the
// screen curtain's warning dialog (a WarnOnLoadDialog with no fallback action
// is blocking).
func modalBoxOpen(st *nvdaState) bool {
	return st.notFound != "" || st.settingsPanel != nil && st.settingsPanel.msg != nil || st.factoryUndo != nil || st.curtain.dialog != nil
}

// menuItems are the items of the menu open at level (0 is the NVDA menu).
func menuItems(m *nvdaMenu, level int) []menuItem {
	items := nvdaMenuItems
	for i := 0; i < level; i++ {
		items = items[m.path[i]].sub
	}
	return items
}

// menuSelected is m's selected item in its innermost open menu, nil when
// the menu itself has focus.
func menuSelected(m *nvdaMenu) *menuItem {
	level := len(m.path) - 1
	if m.path[level] < 0 {
		return nil
	}
	return &menuItems(m, level)[m.path[level]]
}

// menuAccessKey is label's access key as oleacc gives a menu item's
// keyboard shortcut: the character after "&", as written.
func menuAccessKey(label string) string {
	i := strings.Index(label, "&")
	if i < 0 || i+1 >= len(label) {
		return ""
	}
	r, _ := utf8.DecodeRuneInString(label[i+1:])
	return string(r)
}

// menuElement is m's focus as NVDA sees it, in loc: the menu, "NVDA", or
// its selected item.
func menuElement(loc *nvdalocale.Locale, m *nvdaMenu) *preset.FocusedElement {
	str := func(s string) *string { return &s }
	menu := preset.ContextItem{Role: "menu", Name: "NVDA"}
	it := menuSelected(m)
	if it == nil {
		return &preset.FocusedElement{Role: str("menu"), Name: str("NVDA"), NodeID: menuNode}
	}
	name, _ := stripAccel(nvdalocale.T(loc, "", it.label))
	id, scale := menuItemNodeAt, 100
	for _, p := range m.path {
		id += (p + 1) * scale
		scale /= 10
	}
	fe := &preset.FocusedElement{Role: str("menuitem"), Name: str(name), NodeID: id, Context: []preset.ContextItem{menu}}
	if it.check {
		fe.Role, fe.Checked = str("menuitemcheckbox"), str("false")
	}
	if it.sub != nil {
		fe.HasPopup = str("true")
	}
	if k := menuAccessKey(nvdalocale.T(loc, "", it.label)); k != "" {
		fe.KeyShortcuts = str(k)
	}
	return fe
}

// sayMenu says m's focus as NVDA speaks a focus change: the menu ("NVDA
// menu"), or its item, a popup menu's entering said nothing.
func sayMenu(a *announcer, m *nvdaMenu) {
	fe := menuElement(localeOf(a), m)
	var prev *preset.FocusedElement
	if fe.NodeID != menuNode {
		prev = &preset.FocusedElement{Context: fe.Context}
	}
	sayNVDA(a, preset.AnnounceNVDA(localeOf(a), settingsOf(a), fe, prev)...)
}

// menuWindow is m's focus for NVDA's report commands.
func menuWindow(loc *nvdalocale.Locale, m *nvdaMenu) nvdaWindow {
	return nvdaWindow{what: "NVDA's menu", title: m.title, fe: menuElement(loc, m)}
}

// foregroundTitle is the title of the foreground window NVDA's menu or Exit
// dialog opens over: one of NVDA's windows, else NVDA's main frame,
// "NVDA".
func foregroundTitle(a *announcer) string {
	st, loc := a.nvda, localeOf(a)
	switch {
	case st.exitDialog != nil:
		return nvdalocale.T(loc, "", exitDialogTitle)
	case st.dialog != nil:
		return nvdalocale.T(loc, "", "Elements List")
	case st.settingsPanel != nil:
		return settingsDialogTitle(loc, st.settingsPanel)
	case st.find != nil:
		return nvdalocale.T(loc, "", "Find")
	case st.message != nil:
		return st.message.title
	}
	return "NVDA"
}

// openNVDAMenu pops up the NVDA menu (MainFrame.showGui): NVDA says "NVDA
// menu".
func openNVDAMenu(a *announcer) string {
	m := &nvdaMenu{path: []int{-1}, title: foregroundTitle(a)}
	a.nvda.nvdaMenu = m
	sayMenu(a, m)
	return "NVDA opened its menu (the NVDA menu): keys go to it (Up and Down arrow move between its items, Right arrow or Enter opens a submenu, Left arrow or Escape closes one, an item's access letter chooses it, Enter runs an item, Escape closes the menu; Alt+F4 isn't simulated there)."
}

// nvdaWindowName is the NVDA window focus goes back to when NVDA's menu,
// its Exit dialog or its message box closes, for the result: "" for the
// page.
func nvdaWindowName(st *nvdaState) string {
	switch {
	case st.exitDialog != nil:
		return "its Exit dialog"
	case st.dialog != nil:
		return "its Elements List"
	case st.settingsPanel != nil && ownDialog(st.settingsPanel):
		return "its " + ownWindowTitle(nil, st.settingsPanel) + " dialog"
	case st.settingsPanel != nil:
		return "its settings dialog"
	case st.find != nil:
		return "its Find dialog"
	case st.message != nil && st.message.logViewer:
		return "its Log Viewer"
	case st.message != nil:
		return "its message window"
	case st.recog != nil:
		return "its Result document"
	}
	return ""
}

// returnFocus says the focus NVDA's menu, Exit dialog or message box gives
// back as it closes, as a focus change: the NVDA window under it (its
// focused control, with the window), else the page (as the Elements List's
// Escape does); and returns where it went, for the result.
func returnFocus(a *announcer, buf *vbuf) string {
	st := a.nvda
	where := nvdaWindowName(st)
	switch {
	// The topmost windows first: the menu and the message box are only still
	// set when the screen curtain's dialog closes over them.
	case st.factoryUndo != nil:
		sayFactoryUndo(a, st.factoryUndo, false)
		return "its \"Factory Defaults Restored\" message box"
	case st.nvdaMenu != nil:
		sayMenu(a, st.nvdaMenu)
		return "its menu"
	case st.exitDialog != nil:
		st.exitDialog.last = nil
		sayExitControl(a, st.exitDialog)
	case st.dialog != nil:
		st.dialog.last = nil
		sayControl(a, st.dialog)
	case st.settingsPanel != nil:
		st.settingsPanel.last = nil
		saySettingsControl(a, st.settingsPanel)
	case st.find != nil:
		st.find.last = nil
		sayFindControl(a, st.find)
	case st.message != nil && st.message.logViewer:
		sayLogViewer(a, st.message)
	case st.message != nil:
		sayMessageFocus(a, st.message, true)
	case st.recog != nil:
		sayRecogFocus(a, st.recog)
	default:
		returnToDocument(a, buf)
		if nativeUIOpen(st) {
			return nativeUIName(st) // see omnibox.go, chromeui.go
		}
		return "the page"
	}
	return where
}

// nvdaGuiKey handles key k for NVDA's menu, its Exit dialog and its "Factory
// Defaults Restored" message box while one is open, and NVDA+N and NVDA+Q
// anywhere (NVDA's own windows open or not); ok is false for a key it
// leaves to the others (NVDA's global commands that don't look at the page,
// in its windows; any other key with none of them open).
func nvdaGuiKey(a *announcer, k key) (msg string, ok bool, err error) {
	st := a.nvda
	if a.cdp == nil {
		if nvdaGuiOpen(st) {
			st.nvdaMenu, st.exitDialog, st.factoryUndo, st.curtain.dialog = nil, nil, nil, nil
			return "NVDA's menu and Exit dialog closed: there is no page.", true, nil
		}
		return "", false, nil
	}
	id := gestureID(k)
	showGui, quit := id == gestureID(parseKey("NVDA+n")), id == gestureID(parseKey("NVDA+q"))
	if !nvdaGuiOpen(st) && !showGui && !quit {
		return "", false, nil
	}
	if nvdaGuiOpen(st) && windowGlobal(k) {
		return "", false, nil
	}
	buf, err := vbufFor(a)
	if err != nil {
		return "", true, err
	}
	switch {
	case showGui && modalBoxOpen(st):
		// blockAction.when(MODAL_DIALOG_OPEN): ui.delayedMessage, the box
		// keeping its focus.
		messageNVDA(a, tr(a, modalBlocked))
		return "NVDA did nothing: one of its message boxes waits for an answer first (Enter or Escape closes it). The key didn't reach the page.", true, nil
	case quit && modalBoxOpen(st) && preset.NVDAInertOf(st.settings, preset.NVDAAskToExit) != 0:
		// script_quit has no blockAction: NVDA would open the modeless Exit
		// dialog over the box. That stacking isn't simulated.
		return "NVDA would open its Exit dialog over the message box (NVDA+Q isn't blocked by it): that stacking isn't simulated, so nothing happened and NVDA said nothing; the box keeps its focus (Enter or Escape closes it). The key didn't reach the page.", true, nil
	case quit && modalBoxOpen(st):
		// askToExit is off (the case above took the other): triggerNVDAExit
		// refuses while a modal message box is active.
		return exitRefused, true, nil
	case st.curtain.dialog != nil:
		// The topmost: it opens over any other window.
		return curtainDialogKey(a, buf, k), true, nil
	case st.factoryUndo != nil:
		return factoryUndoKey(a, buf, k), true, nil
	case st.nvdaMenu != nil:
		return nvdaMenuKey(a, buf, k), true, nil
	case showGui:
		return openNVDAMenu(a), true, nil
	case quit:
		return exitCommand(a, buf, false), true, nil
	}
	return exitDialogKey(a, buf, k), true, nil
}

// nvdaMenuKey handles key k while NVDA's menu is open, and returns what to
// report back.
func nvdaMenuKey(a *announcer, buf *vbuf, k key) string {
	st := a.nvda
	m := st.nvdaMenu
	if cmd := windowReportCommand(k); cmd != reportNone {
		return nvdaWindowReport(a, menuWindow(localeOf(a), m), cmd, st.repeats)
	}
	level := len(m.path) - 1
	items := menuItems(m, level)
	sel := m.path[level]
	move := func(i int) string {
		m.path[level] = i
		sayMenu(a, m)
		return "NVDA's menu: moved to another item."
	}
	switch {
	case gestureID(k) == gestureID(parseKey("NVDA+n")):
		return "NVDA's menu is already open: nothing changed (a popup menu can't open over another), and the key didn't reach the page."
	case k.nvda || k.meta:
		return "NVDA's menu is open: that command isn't simulated there, and the key didn't reach the page."
	case k.plain() && k.base == "ArrowDown":
		if sel < 0 {
			return move(0)
		}
		return move((sel + 1) % len(items))
	case k.plain() && k.base == "ArrowUp":
		if sel < 0 {
			return move(len(items) - 1)
		}
		return move((sel - 1 + len(items)) % len(items))
	case k.plain() && k.base == "Home":
		return move(0)
	case k.plain() && k.base == "End":
		return move(len(items) - 1)
	case k.plain() && (k.base == "ArrowRight" || k.base == "Enter"):
		if sel < 0 {
			return "NVDA's menu: no item is selected yet (Down arrow selects the first), so nothing happened."
		}
		if items[sel].act == menuSubmenu {
			return openSubmenu(a, m)
		}
		if k.base == "ArrowRight" {
			return "NVDA's menu: that item has no submenu, so Right arrow did nothing."
		}
		return chooseMenuItem(a, buf, items[sel])
	case k.plain() && (k.base == "ArrowLeft" || k.base == "Escape"):
		if level > 0 {
			m.path = m.path[:level]
			sayMenu(a, m)
			return "NVDA closed the submenu, back on its item in the menu."
		}
		if k.base == "ArrowLeft" {
			return "NVDA's menu: Left arrow does nothing in the menu itself (Escape closes it)."
		}
		st.nvdaMenu = nil
		return "NVDA closed its menu, back in " + returnFocus(a, buf) + "."
	case k.altF4():
		// Not simulated: the menu is popped up from NVDA's hidden main
		// frame, whose close handler is onExitCommand, so where Alt+F4
		// ends up (the Exit dialog, or Chrome's window) isn't known.
		return "NVDA's menu: Alt+F4 isn't simulated there (nothing happened, the menu stays open, and the key didn't reach the page)."
	case !k.ctrl && !k.alt && !k.meta && !k.nvda && singleChar(k):
		r, _ := utf8.DecodeRuneInString(k.base)
		r = unicode.ToLower(r)
		var hits []int
		for i, it := range items {
			if _, acc := stripAccel(nvdalocale.T(localeOf(a), "", it.label)); acc != 0 && acc == r {
				hits = append(hits, i)
			}
		}
		switch len(hits) {
		case 0:
			return "NVDA's menu: no item has that access key, so nothing happened."
		case 1:
			m.path[level] = hits[0]
			if items[hits[0]].act == menuSubmenu {
				return openSubmenu(a, m)
			}
			return chooseMenuItem(a, buf, items[hits[0]])
		}
		next := hits[0]
		for _, h := range hits {
			if h > sel {
				next = h
				break
			}
		}
		return move(next)
	}
	return "NVDA's menu is open: that key does nothing there, and it didn't reach the page."
}

// openSubmenu opens the selected item's submenu, on its first item.
func openSubmenu(a *announcer, m *nvdaMenu) string {
	m.path = append(m.path, 0)
	sayMenu(a, m)
	return "NVDA opened a submenu, on its first item (Left arrow or Escape closes it)."
}

// chooseMenuItem closes NVDA's menu and runs it, as NVDA's menu
// command does, and returns what to report back.
func chooseMenuItem(a *announcer, buf *vbuf, it menuItem) string {
	st := a.nvda
	st.nvdaMenu = nil
	name, _ := stripAccel(it.label)
	switch it.act {
	case menuDictDefault, menuDictVoice, menuDictTemporary:
		// onDefaultDictionaryCommand, …: see speechdictdialog.go.
		return dictCommand(a, buf, map[menuAction]dictKind{menuDictDefault: dictDefault, menuDictVoice: dictVoice, menuDictTemporary: dictTemporary}[it.act])
	case menuSymbols:
		// onSpeechSymbolsCommand: see symbolsdialog.go.
		return symbolsCommand(a, buf)
	case menuProfiles:
		// onConfigProfilesCommand: see profilesdialog.go.
		return profilesCommand(a, buf)
	case menuGestures:
		// onInputGesturesCommand: see gesturesdialog.go.
		return gesturesCommand(a, buf)
	case menuSettings:
		if st.settingsPanel != nil && !ownDialog(st.settingsPanel) {
			// SettingsDialog.MultiInstanceErrorWithDialog: the open one
			// gets the focus.
			returnFocus(a, buf)
			return "NVDA's settings dialog is already open: NVDA went back to it."
		}
		if nvdaWindowOpen(st) || st.message != nil {
			return "NVDA closed its menu; Settings... would open its settings dialog alongside " + nvdaWindowName(st) + ", which isn't simulated: back in " + returnFocus(a, buf) + "."
		}
		openSettingsPanel(a, panelGeneral)
		return settingsPanelOpened(panelGeneral)
	case menuViewLog:
		if st.message != nil && st.message.logViewer {
			returnFocus(a, buf)
			return "NVDA's Log Viewer is already open: NVDA went back to it."
		}
		if nvdaWindowOpen(st) || st.message != nil {
			return "NVDA closed its menu; View log would open its Log Viewer alongside " + nvdaWindowName(st) + ", which isn't simulated: back in " + returnFocus(a, buf) + "."
		}
		openLogViewer(a, st.logText)
		return "NVDA opened its Log Viewer, a window of its own, on its log (the simulation logs only NVDA+F1's developer info entries): keys go to its read-only text (Up and Down arrow read its lines), Escape or Alt+F4 closes it."
	case menuRevert:
		where := returnFocus(a, buf)
		resetConfig(st, false)
		applyResetConfig(a, st)
		messageNVDA(a, tr(a, "Configuration applied"))
		return "NVDA closed its menu (back in " + where + ") and went back to its saved configuration (its settings, keyboard layout, speech modes, synth settings, audio ducking, sound split, screen curtain, magnifier and braille), and its speech mode to talk."
	case menuSave:
		where := returnFocus(a, buf)
		saveConfig(st)
		messageNVDA(a, tr(a, "Configuration saved"))
		return "NVDA closed its menu (back in " + where + ") and saved its configuration (its settings, keyboard layout, speech modes, synth settings, audio ducking, sound split, screen curtain, magnifier and braille): NVDA+Control+R now goes back to it."
	case menuFactoryDefaults:
		resetConfig(st, true)
		applyResetConfig(a, st)
		st.factoryUndo = &factoryUndoBox{}
		sayFactoryUndo(a, st.factoryUndo, true)
		return "NVDA reset its configuration to its factory defaults (its settings, keyboard layout, speech modes, synth settings, audio ducking, sound split, screen curtain, magnifier and braille; the saved configuration is unchanged) and opened its \"Factory Defaults Restored\" message box: OK (Enter) keeps them, Undo (Alt+U, Escape or Alt+F4) goes back to the saved configuration."
	case menuExit:
		return exitCommand(a, buf, true)
	}
	where := returnFocus(a, buf)
	return "NVDA closed its menu, back in " + where + ": its " + name + " item isn't simulated (NVDA would " + it.what + "), so nothing else happened."
}

// exitDialog is NVDA's open Exit dialog.
type exitDialog struct {
	choice int         // the action chosen, in exitActions
	focus  exitControl // the focused control
	last   *preset.FocusedElement
}

// exitControl is a control of the Exit dialog, in tab order.
type exitControl int

const (
	exitChoice exitControl = iota
	exitOK
	exitCancel
)

// exitActions are the Exit dialog's choices (_ExitAction, outside secure
// mode with no pending update: Restart with add-ons disabled is removed),
// and what the simulation leaves out of each restart, for the result.
var exitActions = []struct{ label, note string }{
	{"Exit", ""},
	{"Restart", ""},
	{"Restart with add-ons disabled and debug logging enabled", " (the simulation has no add-ons and no debug log, so it was a plain restart)"},
	{"Restart with debug logging enabled", " (the simulation has no debug log, so it was a plain restart)"},
}

// exitedResult is the result once NVDA has exited, saved what it did with
// its configuration.
func exitedResult(saved string) string {
	return "NVDA exited: it " + saved + ", and is no longer running. It says nothing and shows nothing on its braille display from now on, and every key reaches the page as pressed (Insert and Caps Lock are no NVDA keys); VoiceOver goes on as before. No key starts it again here (Control+Alt+N, the desktop shortcut, isn't simulated): an nvdaChangeMode action starts it again, as a restart does."
}

// restartedResult is the result once NVDA has restarted, with choice c.
func restartedResult(st *nvdaState, saved string, c int) string {
	return "NVDA restarted" + exitActions[c].note + ": it " + saved + ", then a new copy started with only the saved configuration (focus mode first, talk speech mode, awake, its temporary dictionary empty, a screen curtain enabled until restart gone, no last speech for NVDA+X, and every tab's browse mode document new), and met the page as a first focus: now in " + string(modeOf(st)) + " mode."
}

// exitCommand is gui's onExitCommand (NVDA+Q, the menu's Exit): the Exit
// dialog with askToExit on, else NVDA exiting at once (core.triggerNVDAExit,
// see nvdaexit.go). fromMenu: the menu just closed.
func exitCommand(a *announcer, buf *vbuf, fromMenu bool) string {
	st := a.nvda
	if preset.NVDAInertOf(st.settings, preset.NVDAAskToExit) == 0 {
		return exitedResult(exitNVDA(a))
	}
	if st.exitDialog != nil {
		// ExitDialog is a singleton: Raise and Show bring it back.
		if fromMenu {
			returnFocus(a, buf)
		}
		return "NVDA's Exit dialog is already open: it stays as it is."
	}
	d := &exitDialog{}
	st.exitDialog = d
	sayExitControl(a, d)
	return "NVDA opened its Exit dialog (\"Exit NVDA\"): keys go to it (Up and Down arrow choose what to do: Exit, Restart, Restart with add-ons disabled and debug logging enabled, Restart with debug logging enabled; Tab moves to OK and Cancel; Enter is OK, Escape or Alt+F4 Cancel). OK on Exit ends NVDA (not the session: VoiceOver and the page go on); OK on a Restart starts a new NVDA, which meets the page anew."
}

// exitElement is d's focused control as NVDA sees it, in loc.
func exitElement(loc *nvdalocale.Locale, d *exitDialog) *preset.FocusedElement {
	str := func(s string) *string { return &s }
	ctx := []preset.ContextItem{{Role: "dialog", Name: nvdalocale.T(loc, "", exitDialogTitle)}}
	switch d.focus {
	case exitOK:
		return &preset.FocusedElement{Role: str("button"), Name: str(nvdalocale.T(loc, "", "OK")), NodeID: exitNodeOK, Context: ctx}
	case exitCancel:
		return &preset.FocusedElement{Role: str("button"), Name: str(nvdalocale.T(loc, "", "Cancel")), NodeID: exitNodeCancel, Context: ctx}
	}
	label := nvdalocale.T(loc, "", "What would you like to &do?")
	name, _ := stripAccel(label)
	collapsed := false
	fe := &preset.FocusedElement{Role: str("combobox"), Name: str(name), Value: str(nvdalocale.T(loc, "", exitActions[d.choice].label)),
		NodeID: exitNodeChoice, Context: ctx}
	fe.Expanded, fe.Win32 = &collapsed, true
	fe.KeyShortcuts = accelOf(label)
	return fe
}

// sayExitControl says d's focused control, as NVDA speaks a focus change (or
// what changed in it) since the control it spoke last.
func sayExitControl(a *announcer, d *exitDialog) {
	cur := exitElement(localeOf(a), d)
	sayNVDA(a, preset.AnnounceNVDA(localeOf(a), settingsOf(a), cur, d.last)...)
	d.last = cur
}

// exitWindow is d's focused control for NVDA's report commands.
func exitWindow(loc *nvdalocale.Locale, d *exitDialog) nvdaWindow {
	return nvdaWindow{what: "NVDA's Exit dialog", title: nvdalocale.T(loc, "", exitDialogTitle), fe: exitElement(loc, d)}
}

// exitDialogKey handles key k while NVDA's Exit dialog is open, and returns
// what to report back.
func exitDialogKey(a *announcer, buf *vbuf, k key) string {
	st := a.nvda
	d := st.exitDialog
	if cmd := windowReportCommand(k); cmd != reportNone {
		return nvdaWindowReport(a, exitWindow(localeOf(a), d), cmd, st.repeats)
	}
	switch {
	case gestureID(k) == gestureID(parseKey("NVDA+q")):
		return exitCommand(a, buf, false)
	case k.nvda || k.meta:
		return "NVDA's Exit dialog is open: that command isn't simulated there, and the key didn't reach the page."
	case k.plain() && k.base == "Escape", k.altF4():
		// Alt+F4 is Cancel too (ExitDialog's wx.ID_CANCEL, wxDialog's
		// close handler).
		st.exitDialog = nil
		return "NVDA closed its Exit dialog (Cancel), back in " + returnFocus(a, buf) + ": nothing else happened."
	case k.plain() && (k.base == "Enter" || k.base == "Space" && d.focus != exitChoice):
		// Enter is OK (the default button) but on Cancel; Space presses
		// the focused button.
		st.exitDialog = nil
		if d.focus == exitCancel {
			return "NVDA closed its Exit dialog (Cancel), back in " + returnFocus(a, buf) + ": nothing else happened."
		}
		// ExitDialog.onOk: triggerNVDAExit, or core.restart queued (see
		// nvdaexit.go).
		if modalBoxOpen(st) {
			return exitRefused
		}
		if d.choice == 0 {
			return exitedResult(exitNVDA(a))
		}
		return restartedResult(st, restartNVDA(a), d.choice)
	case k.base == "Tab" && !k.ctrl && !k.alt && !k.meta:
		step := 1
		if k.shift {
			step = 2
		}
		d.focus = (d.focus + exitControl(step)) % 3
		sayExitControl(a, d)
		return "NVDA's Exit dialog: focus moved."
	case k.alt && !k.ctrl && !k.meta && strings.EqualFold(k.base, "d"):
		d.focus = exitChoice
		sayExitControl(a, d)
		return "NVDA's Exit dialog: focus moved to its choice of what to do."
	case d.focus == exitChoice && !k.ctrl && !k.alt && !k.meta && !k.nvda && singleChar(k):
		// wx.Choice type-ahead: the next choice (after the current one,
		// wrapping) whose label starts with the letter.
		loc := localeOf(a)
		for i := 1; i < len(exitActions); i++ {
			c := (d.choice + i) % len(exitActions)
			lab := nvdalocale.T(loc, "", exitActions[c].label)
			if strings.HasPrefix(strings.ToLower(lab), strings.ToLower(k.base)) {
				d.choice = c
				sayExitControl(a, d)
				return "NVDA's Exit dialog: chose \"" + exitActions[c].label + "\" by its first letter (OK does it)."
			}
		}
		return "NVDA's Exit dialog: no other choice starts with that letter, so the choice didn't change."
	case d.focus == exitChoice && k.plain() && (k.base == "ArrowDown" || k.base == "ArrowUp" || k.base == "ArrowRight" || k.base == "ArrowLeft" || k.base == "Home" || k.base == "End"):
		c := d.choice
		switch k.base {
		case "ArrowDown", "ArrowRight":
			c = min(c+1, len(exitActions)-1)
		case "ArrowUp", "ArrowLeft":
			c = max(c-1, 0)
		case "Home":
			c = 0
		case "End":
			c = len(exitActions) - 1
		}
		if c == d.choice {
			return "NVDA's Exit dialog: the choice is at its end, so it didn't change."
		}
		d.choice = c
		sayExitControl(a, d)
		return "NVDA's Exit dialog: chose \"" + exitActions[c].label + "\" (OK does it)."
	}
	return "NVDA's Exit dialog is open: that key does nothing there, and it didn't reach the page."
}

// factoryUndoBox is NVDA's open "Factory Defaults Restored" message box
// (FactoryResetUndoDialog, a modal MessageDialog): OK, focused first, and
// Undo, the fallback action (Escape).
type factoryUndoBox struct {
	undo bool // Undo has focus
}

// factoryUndoElement is b's focused button as NVDA sees it, in loc.
func factoryUndoElement(loc *nvdalocale.Locale, b *factoryUndoBox) *preset.FocusedElement {
	str := func(s string) *string { return &s }
	ctx := []preset.ContextItem{{Role: "dialog", Name: nvdalocale.T(loc, "", undoBoxTitle), Description: nvdalocale.T(loc, "", undoBoxText)}}
	if b.undo {
		label := nvdalocale.T(loc, "", "&Undo")
		name, _ := stripAccel(label)
		fe := &preset.FocusedElement{Role: str("button"), Name: str(name), NodeID: undoNodeUndo, Context: ctx}
		fe.KeyShortcuts = accelOf(label)
		return fe
	}
	return &preset.FocusedElement{Role: str("button"), Name: str(nvdalocale.T(loc, "", "OK")), NodeID: undoNodeOK, Context: ctx}
}

// sayFactoryUndo says b's focused button: with its message box (opening),
// or as focus moving inside it.
func sayFactoryUndo(a *announcer, b *factoryUndoBox, opening bool) {
	fe := factoryUndoElement(localeOf(a), b)
	var prev *preset.FocusedElement
	if !opening {
		prev = &preset.FocusedElement{Context: fe.Context}
	}
	sayNVDA(a, preset.AnnounceNVDA(localeOf(a), settingsOf(a), fe, prev)...)
}

// factoryUndoKey handles key k while the "Factory Defaults Restored"
// message box is open, and returns what to report back.
func factoryUndoKey(a *announcer, buf *vbuf, k key) string {
	st := a.nvda
	b := st.factoryUndo
	if cmd := windowReportCommand(k); cmd != reportNone {
		loc := localeOf(a)
		return nvdaWindowReport(a, nvdaWindow{what: "NVDA's \"Factory Defaults Restored\" message box", title: nvdalocale.T(loc, "", undoBoxTitle), fe: factoryUndoElement(loc, b)}, cmd, st.repeats)
	}
	press := func(undo bool) string {
		st.factoryUndo = nil
		where := returnFocus(a, buf)
		if !undo {
			return "NVDA closed its \"Factory Defaults Restored\" message box (OK), back in " + where + ": its configuration stays at its factory defaults (NVDA+Control+C saves them)."
		}
		// _handleUndo: core.resetConfiguration, then the message.
		resetConfig(st, false)
		applyResetConfig(a, st)
		messageNVDA(a, tr(a, "Factory reset undone. Previous configuration restored."))
		return "NVDA closed its \"Factory Defaults Restored\" message box (Undo), back in " + where + ", and went back to its saved configuration."
	}
	switch {
	case k.nvda || k.meta:
		return "NVDA's \"Factory Defaults Restored\" message box is open: that command isn't simulated there, and the key didn't reach the page."
	case k.plain() && (k.base == "Enter" || k.base == "Space"):
		return press(b.undo)
	case k.plain() && k.base == "Escape", k.altF4():
		// Undo is the fallback action, which Alt+F4 (MessageDialog.
		// _onCloseEvent) takes as Escape does.
		return press(true)
	case !k.ctrl && !k.meta && !k.shift && strings.EqualFold(k.base, "u"):
		return press(true)
	case !k.ctrl && !k.alt && !k.meta && (k.base == "Tab" || k.base == "ArrowLeft" || k.base == "ArrowRight" || k.base == "ArrowUp" || k.base == "ArrowDown"):
		b.undo = !b.undo
		sayFactoryUndo(a, b, false)
		return "NVDA's \"Factory Defaults Restored\" message box: focus moved to the other button."
	}
	return "NVDA's \"Factory Defaults Restored\" message box is open: that key does nothing there, and it didn't reach the page."
}
