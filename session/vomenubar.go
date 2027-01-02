package session

import (
	"fmt"
	"strings"
	"time"

	"github.com/mxschmitt/playwright-go"
)

// Chrome's Mac menu bar, as VoiceOver reaches it with VO-M ("Move to the
// menu bar", Apple's general commands, cpvokys01). Apple's "Use menus"
// (vo27974): VO-M lands on the Apple menu; Left and Right Arrow move across
// the menus; VO-Space or Down Arrow opens one; Up and Down Arrow move through
// its items; typing a name jumps to an item; Return or VO-Space chooses it;
// Escape closes it. VO-M pressed twice (VO-M-M) goes to the status menus,
// which leave the browser (voOSKey).
//
// The menus are Chrome's (chrome/browser/ui/cocoa/main_menu_builder.mm):
// the app menu ("Chrome", the bundle's CFBundleName), File, Edit, View,
// History, Bookmarks, Profiles, Tab, Window and Help, after macOS's Apple
// menu. Their titles are the English IDS_*_MAC strings of
// chrome/app/generated_resources.grd (and its bookmarks_, profiles_ and
// media_router_ grdp files) as l10n_util::GetNSStringWithFixup has them ("&"
// dropped, "..." made "…"; PRODUCT_NAME "Google Chrome"), their key
// equivalents chrome/browser/ui/cocoa/accelerators_cocoa.mm's (or the
// builder's own key_equivalent). Separators, the alternates (Option held:
// Close All, Force Reload This Page, Print Using System Dialog…, the "Selected
// Tab" items, …) and the hidden items (New Tab Below, Close Tabs Below) are
// left out, and so are the items a feature or a device adds (New Isolated
// Window, Show Tabs Vertically, the AI Mode and search shortcut toggles,
// Customize Touch Bar, Show As Tab, which is for app windows) and those AppKit
// or Chrome fill in as the menu opens: Edit's Start Dictation… and Emoji &
// Symbols, Window's list of windows, Help's Search field, History's Recently
// Visited pages, the Bookmarks menu's bookmarks. Services, Share and Recent
// Items are submenus whose items aren't simulated. The Profiles menu is
// ProfileMenuController's: the profile ("Person 1", low confidence: its name
// is the user's), Edit… and Add Profile…. The Apple menu is macOS's (Sonoma's
// items; "Log Out…" leaves out the user's name, low confidence). "Preferences…"
// (IDS_PREFERENCES) is "Settings…", as AppKit renames it from macOS 13 on
// (medium confidence).
//
// What VoiceOver says is AppKit's roles (AXMenuBarItem, AXMenuItem) in
// chromeUIWords, low confidence, as Apple documents none of it: "menu bar"
// as it lands on the bar, then each menu as its title and "menu bar item";
// an item as voChromeMenuItemSpeech words the context menu's: its title, its
// key equivalent as VoiceOver reads it ("Command-T", voKeyEquivalent), "menu
// item", and "submenu" for an item that opens one. Arrow keys skip the
// dimmed items (Back and Forward with no page to go to, Reopen Closed Tab
// with no closed tab, Stop with no load, and the Edit items whose command
// doesn't apply as the menu opens: Cut and Delete with no text selected in
// an editable field, Copy with no text selected, Undo and Redo outside an
// editable field, Paste and Paste and Match Style outside one or with the
// clipboard empty) as the context menu's do, and wrap.
// Going right or left with a menu open opens the next or previous menu,
// saying its title and its first item; ArrowRight, Return or VO-Space on an
// item with a submenu opens the submenu, ArrowLeft or Escape closes it.
// Escape in a menu closes it, back on its title in the bar; Escape there
// leaves the bar, focus back where it was, VoiceOver saying nothing more (as
// the context menu closes). VO-M in the bar goes back to the Apple menu; right
// after VO-M opened the bar it is VO-M-M.
//
// Choosing an item closes the bar and runs Chrome's command as its key
// does, the page getting no key: New Tab, Reopen Closed Tab and a recently
// closed tab in History, Open Location… (Command+L's address bar), Close Tab,
// Find…, Find Next and Find Previous, Print… (Command+P's print preview,
// opened once the action is done: printpreview.go), Reload This Page, Home,
// Back, Forward, Select Next Tab and Select Previous Tab. The Edit menu's
// Undo, Redo, Cut, Copy, Paste, Paste and Match Style, Delete and Select All
// run Chrome's undo:, redo:, cut:, copy:, paste:, pasteAndMatchStyle:,
// delete: and selectAll: (WebContents::Undo, Redo, Cut, Copy, Paste,
// PasteAndMatchStyle, Delete, SelectAll; medium confidence for Delete, which
// has no key equivalent) on the page's focus, as the context menu's items do
// (runMenuEdit): the page gets its cut and paste events and can cancel them,
// focus stays where it was, and VoiceOver echoes the field's text change as
// for Command+V or Command+X (voMenuEditEcho). The other items aren't
// simulated: the result says what Chrome (or macOS) would do. Every key goes
// to the bar (voChromeMenuKey, as for the context menu), reaching neither
// NVDA nor the page; NVDA hears only what a chosen command does.

// macItem is an item that isn't simulated: what says what choosing it would
// do, for the result.
func macItem(title, keyEq, what string) chromeMenuItem {
	return chromeMenuItem{mac: title, macKey: keyEq, what: what}
}

// macCmd is an item that runs one of Chrome's simulated commands.
func macCmd(title, keyEq string, cmd browserCommand, needs chromeMenuNeeds) chromeMenuItem {
	return chromeMenuItem{mac: title, macKey: keyEq, cmd: cmd, needs: needs}
}

// macEdit is an Edit menu item that runs one of Chrome's editing commands on
// the page's focus (act, as the context menu's items do: runMenuEdit),
// enabled as needs has it.
func macEdit(title, keyEq string, act chromeMenuAction, needs chromeMenuNeeds) chromeMenuItem {
	return chromeMenuItem{mac: title, macKey: keyEq, act: act, needs: needs}
}

// macSub is an item opening a submenu: its items, none for a submenu that
// isn't simulated (what says what it holds).
func macSub(title, what string, items ...chromeMenuItem) chromeMenuItem {
	return chromeMenuItem{mac: title, sub: true, subItems: items, what: what}
}

// macMenuBarItems is the menu bar, each menu an item with its submenu, for
// closed, the session's closed tabs' addresses (oldest first), which the
// History menu lists under Recently Closed (HistoryMenuBridge; by address,
// as the session keeps no titles; the header is left out with no tab
// closed, low confidence). Key equivalents are written as AppKit shows them,
// modifiers in its order (⌃⌥⇧⌘).
func macMenuBarItems(closed []string) []chromeMenuItem {
	history := []chromeMenuItem{
		macCmd("Home", "⇧⌘H", cmdHome, needsNothing),
		macCmd("Back", "⌘[", cmdBack, needsBack),
		macCmd("Forward", "⌘]", cmdForward, needsForward),
	}
	if len(closed) > 0 {
		history = append(history, chromeMenuItem{mac: "Recently Closed", needs: needsNever})
		for i := len(closed) - 1; i >= 0; i-- {
			it := chromeMenuItem{mac: closed[i], act: appRestoreTab, tab: i}
			if i == len(closed)-1 {
				it.macKey = "⇧⌘T"
			}
			history = append(history, it)
		}
	}
	history = append(history, macItem("Show Full History", "⌘Y", "open its History page in a new tab"))
	return []chromeMenuItem{
		macSub(chromeUIWords.voAppleMenu, "",
			macItem("About This Mac", "", "open macOS's About This Mac window"),
			macItem("System Settings…", "", "open macOS's System Settings"),
			macItem("App Store", "", "open the App Store"),
			macSub("Recent Items", "list the recently used apps, documents and servers"),
			macItem("Force Quit…", "⌥⌘⎋", "open macOS's Force Quit Applications window"),
			macItem("Sleep", "", "put the Mac to sleep"),
			macItem("Restart…", "", "ask to restart the Mac"),
			macItem("Shut Down…", "", "ask to shut the Mac down"),
			macItem("Lock Screen", "⌃⌘Q", "lock the screen"),
			macItem("Log Out…", "⇧⌘Q", "ask to log the user out"),
		),
		macSub("Chrome", "",
			macItem("About Google Chrome", "", "open its About page in a new tab"),
			macItem("Settings…", "⌘,", "open its Settings page in a new tab"),
			macItem("Delete Browsing Data…", "⇧⌘⌫", "open its Delete browsing data dialog"),
			macItem("Import Bookmarks and Settings…", "", "open its Import bookmarks and settings dialog"),
			macSub("Services", "list macOS's services"),
			macItem("Hide Google Chrome", "⌘H", "hide its windows"),
			macItem("Hide Others", "⌥⌘H", "hide the other apps' windows"),
			macItem("Show All", "", "show every app's windows"),
			macItem("Warn Before Quitting (⌘Q)", "", "turn its warning before quitting on or off"),
			macItem("Quit Google Chrome", "⌘Q", "close all its windows and quit"),
		),
		macSub("File", "",
			macCmd("New Tab", "⌘T", cmdNewTab, needsNothing),
			macItem("New Window", "⌘N", "open a new window"),
			macItem("New Incognito Window", "⇧⌘N", "open a new Incognito window"),
			macCmd("Reopen Closed Tab", "⇧⌘T", cmdRestoreTab, needsClosedTab),
			macItem("Open File…", "⌘O", "open macOS's open panel to pick a file"),
			macCmd("Open Location…", "⌘L", cmdFocusLocation, needsNothing),
			macItem("Close Window", "⇧⌘W", "close the window and its tabs"),
			macCmd("Close Tab", "⌘W", cmdCloseTab, needsNothing),
			macItem("Save Page As…", "⌘S", "open its Save As dialog for the page"),
			macSub("Share", "list the ways to share the page"),
			macCmd("Print…", "⌘P", cmdPrint, needsNothing),
		),
		macSub("Edit", "",
			macEdit("Undo", "⌘Z", ctxUndo, needsEditable),
			macEdit("Redo", "⇧⌘Z", ctxRedo, needsEditable),
			macEdit("Cut", "⌘X", ctxCut, needsEditSelection),
			macEdit("Copy", "⌘C", ctxCopy, needsSelection),
			macEdit("Paste", "⌘V", ctxPaste, needsEditClipboard),
			macEdit("Paste and Match Style", "⇧⌘V", ctxPastePlain, needsEditClipboard),
			macEdit("Delete", "", ctxDelete, needsEditSelection),
			macEdit("Select All", "⌘A", ctxSelectAll, needsNothing),
			macSub("Find", "",
				macItem("Search the Web…", "⌥⌘F", "focus its address bar to search the web"),
				macCmd("Find…", "⌘F", cmdFind, needsNothing),
				macCmd("Find Next", "⌘G", cmdFindNext, needsNothing),
				macCmd("Find Previous", "⇧⌘G", cmdFindPrev, needsNothing),
				macItem("Use Selection for Find", "⌘E", "put the selection in its find bar"),
				macItem("Jump to Selection", "⌘J", "scroll the selection into view"),
			),
			macSub("Spelling and Grammar", "",
				macItem("Show Spelling and Grammar", "⌘:", "open macOS's Spelling and Grammar panel"),
				macItem("Check Document Now", "⌘;", "check the field's spelling"),
				macItem("Check Spelling While Typing", "", "turn spell checking while typing on or off"),
				macItem("Check Grammar With Spelling", "", "turn grammar checking on or off"),
			),
			macSub("Substitutions", "",
				macItem("Show Substitutions", "", "open macOS's Substitutions panel"),
				macItem("Smart Quotes", "", "turn smart quotes on or off"),
				macItem("Smart Dashes", "", "turn smart dashes on or off"),
				macItem("Text Replacement", "", "turn text replacement on or off"),
			),
			macSub("Transformations", "",
				macItem("Make Uppercase", "", "make the selection uppercase"),
				macItem("Make Lowercase", "", "make the selection lowercase"),
				macItem("Capitalize", "", "capitalize the selection"),
			),
			macSub("Speech", "",
				macItem("Start Speaking", "", "have macOS speak the selection"),
				macItem("Stop Speaking", "", "stop macOS speaking"),
			),
		),
		macSub("View", "",
			macItem("Always Show Bookmarks Bar", "⇧⌘B", "show or hide its bookmarks bar"),
			macItem("Always Show Toolbar in Full Screen", "⇧⌘F", "show or hide its toolbar in full screen"),
			macItem("Always Show Full URLs", "", "show or hide the full address in its address bar"),
			macItem("Always Show Google Lens Shortcut", "", "show or hide the Google Lens button in its address bar"),
			chromeMenuItem{mac: "Stop", macKey: "⌘.", needs: needsNever},
			macCmd("Reload This Page", "⌘R", cmdReload, needsNothing),
			macItem("Enter Full Screen", "fn F", "put the window in full screen"),
			macItem("Actual Size", "⌘0", "reset the page's zoom"),
			macItem("Zoom In", "⌘+", "zoom the page in"),
			macItem("Zoom Out", "⌘-", "zoom the page out"),
			macItem("Cast…", "", "look for devices to cast the tab to"),
			macSub("Developer", "",
				macItem("View Source", "⌥⌘U", "open the page's source in a new tab"),
				macItem("Developer Tools", "⌥⌘I", "open its developer tools"),
				macItem("Inspect Elements", "⌥⌘C", "open its developer tools' element picker"),
				macItem("JavaScript Console", "⌥⌘J", "open its developer tools' console"),
				macItem("Allow JavaScript from Apple Events", "", "allow or block JavaScript from Apple Events"),
			),
		),
		macSub("History", "", history...),
		macSub("Bookmarks", "",
			macItem("Open Bookmarks Manager", "⌥⌘B", "open its Bookmarks manager in a new tab"),
			macItem("Bookmark This Tab…", "⌘D", "bookmark the tab"),
			macItem("Bookmark All Tabs…", "⇧⌘D", "bookmark all the window's tabs"),
		),
		macSub("Profiles", "",
			macItem("Person 1", "", "switch to that profile, the one in use"),
			macItem("Edit…", "", "open its profile settings"),
			macItem("Add Profile…", "", "open its profile picker to add a profile"),
		),
		macSub("Tab", "",
			macItem("New Tab to the Right", "", "open a new tab to the right of this one"),
			macCmd("Select Next Tab", "⌃⇥", cmdNextTab, needsNothing),
			macCmd("Select Previous Tab", "⌃⇧⇥", cmdPrevTab, needsNothing),
			macItem("Duplicate Tab", "", "open a copy of the tab"),
			macItem("Mute Site", "", "mute the site's tabs"),
			macItem("Pin Tab", "", "pin the tab"),
			macItem("Group Tab", "", "put the tab in a new group"),
			macItem("Close Other Tabs", "", "close the window's other tabs"),
			macItem("Close Tabs to the Right", "", "close the tabs to the right of this one"),
			macItem("Move Tab to New Window", "", "move the tab to a new window"),
			macItem("Add Tab to New Split View", "⌥⌘N", "show the tab in a new split view"),
			macItem("Search Tabs…", "⇧⌘A", "open its tab search"),
		),
		macSub("Window", "",
			macItem("Minimize", "⌘M", "minimize the window to the Dock"),
			macItem("Zoom", "", "zoom the window to fill the screen"),
			macItem("Name Window…", "", "open its Name window dialog"),
			macItem("Downloads", "⇧⌘J", "open its Downloads page in a new tab"),
			macItem("Extensions", "", "open its Extensions page in a new tab"),
			macItem("Task Manager", "", "open its Task Manager"),
			macItem("Bring All to Front", "", "bring all its windows to the front"),
		),
		macSub("Help", "",
			macItem("Report an Issue…", "⌥⇧⌘I", "open its Send feedback dialog"),
			macItem("Google Chrome Help", "⌘?", "open its Help Center in a new tab"),
		),
	}
}

// voKeyEquivalent is key equivalent s (as AppKit shows it, "⇧⌘T") as
// VoiceOver reads it: its modifiers then its key, joined by "-"
// ("Shift-Command-T"; chromeUIWords.voKeyNames, low confidence).
func voKeyEquivalent(s string) string {
	if s == "" {
		return ""
	}
	names := chromeUIWords.voKeyNames
	var parts []string
	if rest, ok := strings.CutPrefix(s, "fn "); ok {
		parts, s = append(parts, names["fn"]), rest
	}
	for {
		mod := false
		for _, g := range []string{"⌃", "⌥", "⇧", "⌘"} {
			if rest, ok := strings.CutPrefix(s, g); ok && rest != "" {
				parts, s, mod = append(parts, names[g]), rest, true
			}
		}
		if !mod {
			break
		}
	}
	if n, ok := names[s]; ok {
		s = n
	}
	return strings.Join(append(parts, s), "-")
}

// macMenuBar is what the menu bar's menus share (chromeMenu.menuBar): the
// tab's history and closed tabs as the bar opened, and the page's focus as
// a menu opened (whether it is an editable field, whether text is selected,
// in it or in the page) and the clipboard (text on it), which enable its
// items, and whether no key came since VO-M opened it (a second VO-M is
// VO-M-M).
type macMenuBar struct {
	back, forward                 bool
	closed                        []string
	editable, selected, clipboard bool
	fresh                         bool
	// page is the tab the bar opened over: the bar belongs to Chrome's window,
	// so a change of the page's address doesn't close it, only another tab.
	page playwright.Page
}

// newMacMenu is a menu of the bar: kind ctxMenuBar for the bar itself,
// ctxMenuBarMenu for a menu or a submenu (parent the bar or the menu it
// opened from), its items enabled as bar has them, on its first enabled item.
func newMacMenu(bar *macMenuBar, kind chromeMenuKind, items []chromeMenuItem, parent *chromeMenu, url string) *chromeMenu {
	m := &chromeMenu{kind: kind, items: items, enabled: make([]bool, len(items)), mac: true, url: url, parent: parent, menuBar: bar, sel: -1}
	for i, it := range items {
		switch it.needs {
		case needsBack:
			m.enabled[i] = bar.back
		case needsForward:
			m.enabled[i] = bar.forward
		case needsClosedTab:
			m.enabled[i] = len(bar.closed) > 0
		case needsSelection:
			m.enabled[i] = bar.selected
		case needsEditable:
			m.enabled[i] = bar.editable
		case needsEditSelection:
			m.enabled[i] = bar.editable && bar.selected
		case needsEditClipboard:
			m.enabled[i] = bar.editable && bar.clipboard
		case needsNever:
		default:
			m.enabled[i] = true
		}
		if m.enabled[i] && m.sel < 0 {
			m.sel = i
		}
	}
	if m.sel < 0 {
		m.sel = 0
	}
	return m
}

// macEditState is whether the page's focus is an editable field, and
// whether text is selected (in the field, or in the page outside one), as
// Chrome validates its Edit menu's items, with a's lock held.
func macEditState(a *announcer) (editable, selected bool) {
	if a == nil || a.cdp == nil {
		return false, false
	}
	var st struct {
		Editable bool `json:"editable"`
		Selected bool `json:"selected"`
	}
	if err := callOnFocus(a, macEditStateJS, &st); err != nil {
		return false, false
	}
	a.cdp.Send("Runtime.releaseObjectGroup", map[string]any{"objectGroup": reportGroup}) //nolint:errcheck // best-effort cleanup
	return st.Editable, st.Selected
}

// macEditStateJS is macEditState's, for this, the focused element (the body
// with none).
const macEditStateJS = `function () {
  const t = (` + contextMenuKindJS + `)(this, false);
  let selected = t.selected;
  if (!selected && t.kind !== 'editable') {
    const s = getSelection();
    selected = !!(s && !s.isCollapsed && s.toString().trim());
  }
  return { editable: t.kind === 'editable', selected };
}`

// voMenuBarItemSpeech is what VoiceOver says of the bar's selected menu.
func voMenuBarItemSpeech(bar *chromeMenu) []string {
	return []string{bar.items[bar.sel].mac, chromeUIWords.voMenuBarItem}
}

// voOpenMenuBar is VO-M with a's lock held: VoiceOver moves to the menu bar,
// on the Apple menu, which it says, and the bar has the keys. It says what
// happened.
func voOpenMenuBar(a *announcer) string {
	if st := a.nvda; nativeUIOpen(st) {
		return fmt.Sprintf(`VO+M ("Move to the menu bar"): %s has focus, so moving to Chrome's menu bar from it isn't simulated: VoiceOver said nothing, and the key reached neither the page nor NVDA.`, nativeUIName(st))
	}
	url := ""
	if a.page != nil {
		url = a.page.URL()
	}
	bar := newMacMenu(&macMenuBar{fresh: true, page: a.page}, ctxMenuBar, macMenuBarItems(nil), nil, url)
	a.vo.chromeMenu = bar
	sayVO(a, chromeUIWords.voMenuBar)
	sayVO(a, voMenuBarItemSpeech(bar)...)
	return fmt.Sprintf(`VO+M ("Move to the menu bar"): VoiceOver moved to the menu bar, on %q. %s`, bar.items[bar.sel].mac, voMenuBarKeysHelp)
}

// voMenuBarKeysHelp is what a result says of the menu bar's keys.
const voMenuBarKeysHelp = "Keys go to it: ArrowLeft / ArrowRight move across the menus (the Apple menu, Chrome, File, Edit, View, History, Bookmarks, Profiles, Tab, Window, Help), ArrowDown or VO+Space opens one, ArrowUp / ArrowDown move through its items, letters typed close together (or in one `type` action) select the first item starting with them, Return, Space or VO+Space chooses an item (or opens its submenu), Escape closes a menu and then leaves the menu bar; they reach neither NVDA nor the page."

// macMenuPath names m's selected item with the menus it is in, for a
// result: "History > Back".
func macMenuPath(m *chromeMenu) string {
	var parts []string
	for c := m; c != nil; c = c.parent {
		parts = append([]string{c.items[c.sel].mac}, parts...)
	}
	return strings.Join(parts, " > ")
}

// macMenuBarOf is the bar m is in (m itself for the bar).
func macMenuBarOf(m *chromeMenu) *chromeMenu {
	for m.parent != nil {
		m = m.parent
	}
	return m
}

// voMenuBarKey handles key in the menu bar or one of its menus (m, VoiceOver's
// chromeMenu), with a's lock held (unlock releasing it), as voChromeMenuKey
// does for the context menu: every key goes to it.
func voMenuBarKey(b *Browser, a *announcer, unlock func(), m *chromeMenu, key string, typing vkTyping) (bool, *string, error) {
	handled := func(msg string) (bool, *string, error) {
		unlock()
		return true, &msg, nil
	}
	bar := macMenuBarOf(m)
	fresh := m.menuBar.fresh
	m.menuBar.fresh = false
	// The bar took the key: a VO-M after it is a first press again.
	cur := voCursorOf(a)
	cur.lastKey, cur.repeats = "", 0
	k := parseKey(key)
	last, double := voDoubleOf(key)
	double = double && k.vo && strings.EqualFold(last, "m")
	vo := k.vo && !k.shift && !k.ctrl && !k.alt && !k.meta && !k.cmd && !k.nvda && !k.fn
	plain := !k.vo && !k.shift && !k.ctrl && !k.alt && !k.meta && !k.cmd && !k.nvda && !k.fn
	base := strings.ToLower(k.base)
	if vo && (base == "arrowleft" || base == "arrowright" || base == "arrowup" || base == "arrowdown") {
		plain, vo = true, false // VoiceOver's cursor keys move in the menus as the arrows do
	}
	open := m.kind == ctxMenuBarMenu
	// openMenu opens the bar's selected menu, VoiceOver saying (with title)
	// the menu's title, then its first item.
	openMenu := func(title bool, how string) (bool, *string, error) {
		it := bar.items[bar.sel]
		if title {
			sayVO(a, voMenuBarItemSpeech(bar)...)
		}
		if len(it.subItems) == 0 {
			a.vo.chromeMenu = bar
			return handled(fmt.Sprintf("Chrome's menu bar: %s the %q menu, whose items aren't simulated (it would %s): VoiceOver stays on it in the menu bar.", how, it.mac, it.what))
		}
		back, forward := false, false
		if index, count, err := historyPosition(b.active); err == nil {
			back, forward = index > 0, index < count-1
		}
		m.menuBar.back, m.menuBar.forward, m.menuBar.closed = back, forward, b.closedTabs
		m.menuBar.editable, m.menuBar.selected = macEditState(a)
		m.menuBar.clipboard = a.nvda != nil && a.nvda.clipboard != ""
		items := it.subItems
		if it.mac == "History" {
			items = macMenuBarItems(b.closedTabs)[bar.sel].subItems // its recently closed tabs as they are now
		}
		menu := newMacMenu(m.menuBar, ctxMenuBarMenu, items, bar, bar.url)
		a.vo.chromeMenu = menu
		sayVO(a, voChromeMenuItemSpeech(menu)...)
		return handled(fmt.Sprintf("Chrome's menu bar: %s the %q menu, on %q.", how, it.mac, menu.items[menu.sel].mac))
	}
	// across moves to the next (dir 1) or previous menu in the bar, opening
	// it when a menu was open.
	across := func(dir int) (bool, *string, error) {
		n := len(bar.items)
		bar.sel = (bar.sel + dir + n) % n
		if open {
			return openMenu(true, "moved to and opened")
		}
		a.vo.chromeMenu = bar
		sayVO(a, voMenuBarItemSpeech(bar)...)
		return handled(fmt.Sprintf("Chrome's menu bar: moved to the %q menu.", bar.items[bar.sel].mac))
	}
	// openSub opens the selected item's submenu.
	openSub := func() (bool, *string, error) {
		it := m.items[m.sel]
		if len(it.subItems) == 0 {
			return handled(fmt.Sprintf("Chrome's menu bar: %q's submenu isn't simulated (it would %s), so nothing happened.", macMenuPath(m), it.what))
		}
		sub := newMacMenu(m.menuBar, ctxMenuBarMenu, it.subItems, m, m.url)
		a.vo.chromeMenu = sub
		sayVO(a, voChromeMenuItemSpeech(sub)...)
		return handled(fmt.Sprintf("Chrome's menu bar: opened %q's submenu, on %q. ArrowLeft or Escape closes it.", macMenuPath(m), sub.items[sub.sel].mac))
	}
	switch {
	case vo && base == "m" || double:
		if fresh || double {
			a.vo.chromeMenu = nil
			return handled(`VO+M+M ("Move to the status menus in the menu bar") takes VoiceOver out of the browser, to the status menus in the menu bar, which isn't simulated: Chrome's menu bar closed, VoiceOver said nothing more, and the key reached neither the page nor NVDA.`)
		}
		bar.sel = 0
		a.vo.chromeMenu = bar
		bar.menuBar.fresh = true
		sayVO(a, chromeUIWords.voMenuBar)
		sayVO(a, voMenuBarItemSpeech(bar)...)
		return handled(fmt.Sprintf(`VO+M ("Move to the menu bar"): VoiceOver moved back to the start of the menu bar, on %q.`, bar.items[0].mac))
	case plain && base == "arrowright":
		if open && m.items[m.sel].sub {
			return openSub()
		}
		return across(1)
	case plain && base == "arrowleft":
		if open && m.parent != bar {
			a.vo.chromeMenu = m.parent
			sayVO(a, voChromeMenuItemSpeech(m.parent)...)
			return handled(fmt.Sprintf("Chrome's menu bar: closed the submenu, back on %q.", macMenuPath(m.parent)))
		}
		return across(-1)
	case !open && (plain && base == "arrowdown" || vo && base == "space" || plain && (base == "enter" || base == "numpadenter" || base == "space")):
		return openMenu(false, "opened")
	case !open && plain && base == "arrowup":
		return handled(fmt.Sprintf("Chrome's menu bar: on the %q menu; ArrowUp does nothing there (ArrowDown or VO+Space opens it), and VoiceOver said nothing.", bar.items[bar.sel].mac))
	case open && plain && (base == "arrowdown" || base == "arrowup"):
		dir := 1
		if base == "arrowup" {
			dir = -1
		}
		i := chromeMenuStep(m, dir)
		if i == m.sel {
			return handled("Chrome's menu bar: the menu has no other enabled item, so the selection stayed and VoiceOver said nothing.")
		}
		m.sel = i
		sayVO(a, voChromeMenuItemSpeech(m)...)
		return handled(fmt.Sprintf("Chrome's menu bar: moved to %q.", macMenuPath(m)))
	case plain && base == "escape":
		switch {
		case !open:
			a.vo.chromeMenu = nil
			return handled("Escape: VoiceOver left Chrome's menu bar, focus back where it was in the page; VoiceOver said nothing more.")
		case m.parent != bar:
			a.vo.chromeMenu = m.parent
			sayVO(a, voChromeMenuItemSpeech(m.parent)...)
			return handled(fmt.Sprintf("Escape: Chrome closed the submenu, back on %q.", macMenuPath(m.parent)))
		}
		a.vo.chromeMenu = bar
		sayVO(a, voMenuBarItemSpeech(bar)...)
		return handled(fmt.Sprintf("Escape: Chrome closed the %q menu, VoiceOver back on it in the menu bar (Escape again leaves the menu bar).", bar.items[bar.sel].mac))
	case open && (plain && (base == "enter" || base == "numpadenter" || base == "space") || vo && base == "space"):
		if m.items[m.sel].sub {
			return openSub()
		}
		return chooseMacMenuItem(b, a, unlock, m)
	case !k.vo && !k.ctrl && !k.alt && !k.meta && !k.cmd && !k.nvda && !k.fn && singleChar(k):
		// Type-select, as the context menu's (voChromeMenuKey): the
		// prefix starts over after a second.
		now := time.Now()
		if typing == typingFresh || typing == typingTimed && now.Sub(m.typedAt) > time.Second {
			m.typed = ""
		}
		m.typedAt = now
		m.typed += strings.ToLower(k.base)
		for j, it := range m.items {
			if !m.enabled[j] || !strings.HasPrefix(strings.ToLower(it.mac), m.typed) {
				continue
			}
			if j == m.sel {
				return handled(fmt.Sprintf("Chrome's menu bar: %q is selected and starts with %q: VoiceOver said nothing.", it.mac, m.typed))
			}
			m.sel = j
			if open {
				sayVO(a, voChromeMenuItemSpeech(m)...)
			} else {
				sayVO(a, voMenuBarItemSpeech(m)...)
			}
			return handled(fmt.Sprintf("Chrome's menu bar: selected %q, the first item starting with %q.", macMenuPath(m), m.typed))
		}
		return handled(fmt.Sprintf("Chrome's menu bar: no enabled item starts with %q, so the selection stayed and VoiceOver said nothing.", m.typed))
	}
	return handled("Chrome's menu bar has VoiceOver: that key does nothing there, and it reached neither NVDA nor the page (Escape closes a menu, then leaves the menu bar).")
}

// chooseMacMenuItem chooses m's selected item, with a's lock held (unlock
// releasing it): the bar closes, and Chrome runs the item's command, which
// is heard as its key's is.
func chooseMacMenuItem(b *Browser, a *announcer, unlock func(), m *chromeMenu) (bool, *string, error) {
	it := m.items[m.sel]
	path := macMenuPath(m)
	a.vo.chromeMenu = nil
	report := func(msg string) (bool, *string, error) { return true, &msg, nil }
	if menuEdits(it.act) {
		// The Edit menu's Undo, Redo, Cut, Copy, Paste, Paste and Match
		// Style, Delete and Select All: Chrome's undo:, redo:, cut:, copy:,
		// paste:, pasteAndMatchStyle:, delete: and selectAll: run
		// WebContents::Undo, Redo, … on the focused frame, as the context
		// menu's items do; VoiceOver echoes what they did to the field.
		echo := voMenuEditEcho(a, it.act)
		clip := ""
		if a.nvda != nil {
			clip = a.nvda.clipboard
		}
		unlock()
		msg, err := runMenuEdit(b, it.act, "Chrome's menu bar: chose "+path, it.mac, clip, true, echo)
		if err != nil {
			return true, nil, err
		}
		return report(msg)
	}
	unlock()
	var msg string
	var err error
	switch {
	case it.act == appRestoreTab:
		msg, err = restoreTabAt(b, it.tab)
	case it.cmd == cmdPrint:
		// The print preview opens once the action is done (printpreview.go).
		msg = requestPrintPreview(b, printMenuItem)
	case it.cmd != 0:
		msg, err = runBrowserCommand(b, browserKeyCmd{cmd: it.cmd, mac: true})
	default:
		who := "Chrome"
		if strings.HasPrefix(path, chromeUIWords.voAppleMenu+" > ") {
			who = "macOS" // the Apple menu's items are macOS's
		}
		return report(fmt.Sprintf("Chrome's menu bar: chose %s, which isn't simulated (%s would %s): the menu closed, and focus went back where it was in the page; VoiceOver said nothing more.", path, who, it.what))
	}
	if err != nil {
		return true, nil, err
	}
	return report(strings.TrimSpace(fmt.Sprintf("Chrome's menu bar: chose %s. %s", path, msg)))
}
