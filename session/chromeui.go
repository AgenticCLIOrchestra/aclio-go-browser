package session

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
	"github.com/mxschmitt/playwright-go"
)

// Chrome's find bar and its native context menu on Windows, as NVDA meets
// them: two pieces of Chrome's own UI, outside the page, that browserKey's
// keys open (see browserkeys.go).
//
// The find bar (Control+F, IDC_FIND; F3 or Control+G, IDC_FIND_NEXT; Shift+F3
// or Control+Shift+G, IDC_FIND_PREVIOUS) is a views Textfield that reaches
// NVDA as the address bar's does (see omnibox.go), so it is simulated with the
// JavaScript prompt()'s field machinery (jsFieldKey, sayJSDialogControl).
// Chrome puts the last search in it, all selected (the find bar's prepopulate
// text), and NVDA, focus landing there, says its name, "edit" and "selected
// <text>" (speech.getPreselectedTextSpeech). Chrome searches the page as the
// text changes, from the top of the page, case-insensitively, the active match
// scrolled into view; a reopened bar searches its text again. Its match count
// label (FindBarMatchCountLabel) is a status whose accessible name changes as
// the count does, which Chrome announces politely (AnnouncePolitely of the
// label's name, once the result is final): NVDA speaks the new name, after its
// typing echo.
// Enter, F3 or Control+G go to the next match, Shift+Enter, Shift+F3 or
// Control+Shift+G to the previous one, wrapping; with the bar closed, those
// keys open it as Control+F does and search its text again (the previous key
// from the last match). Escape ends the find session as FindBarController's
// EndFindSession keeps the selection (Blink's TextFinder::
// SetFindEndstateFocusAndSelection): a focusable element holding the active
// match (a link) is focused, which NVDA hears as any focus change; otherwise
// the match becomes the page's selection and NVDA speaks focus returning to
// its document (returnToDocument).
//
// Every frame is searched (same-origin, cross-origin and srcdoc iframes: a
// script in each of the page's frames, as for the context menu), the
// matches counted in Chrome's order: FindRequestManager (content/browser/
// find_request_manager.cc) walks the frame tree as blink::FrameTree's
// TraverseNext does, a frame's own matches before its child frames', those
// in the frame tree's order, so the active match's ordinal is the matches
// of the frames before its own plus its place in its frame. In each frame
// the matches are in document order. A text field's value (an <input> that
// takes text, not a password; a <textarea>) is searched as Blink's find
// searches the text in its inner editor, and text is joined only within a
// block: Blink's FindBuffer collects text up to a block boundary, so an
// element that isn't display inline (or contents), a field, a frame or a
// replaced element ends the run a match can span (an inline-block one too:
// low confidence). The active match is scrolled into view, the frames
// holding it first. Escape on a match in a frame focuses the frame (Blink's
// TextFinder makes the active match's frame the focused one) and ends the
// session there; a match in a field focuses the field (TextFinder takes a
// match in a text control's shadow tree as its host), which keeps its own
// selection. Shadow trees aren't searched, and the matches aren't
// highlighted.
//
// Tab and Shift+Tab go round the bar's field and its Previous, Next and
// Close buttons (find_bar_view.cc's tab order), wrapping; Previous and Next
// are disabled with no match, which views' focus traversal skips (low
// confidence). NVDA speaks each as a focus change through IAccessible ("Previous",
// "button"; the names are chromeUIWords'), and the field
// coming back as at first. Enter or Space press the focused button (views'
// Button: Previous and Next as Shift+Enter and Enter in the field, Close as
// Escape); Escape closes the bar from any of them, F3 and Control+G work
// there too, and so does Control+Enter (FindBarHost registers it and Escape as accelerators while focus is in the bar); other keys do nothing on a button. VoiceOver hears none of
// these moves: Tab in the bar was silent for it before.
//
// Clicking the page and Chrome's other keys that take focus away (the
// address bar, the toolbar, the menus) leave the bar open without focus
// (findBarIdle), as Chrome does until the page navigates: Control+F, F3 or
// Control+G give it focus again on its search and count, F3 and Control+G
// going on from its active match (low confidence: FindBarController's Show
// focusing the bar for each). goTo, a reload and another document close it
// (a navigation of the page's top frame: the script's state there is gone);
// in another tab the keys open that tab's bar, the one left open staying
// with its tab while no other bar is left open.
//
// The context menu: the Applications key (Shift too) and Shift+F10 reach the
// page (in browse mode after NVDA focused the element at its cursor, its
// passThrough script), and Chromium's renderer fires a contextmenu event at
// the focused element. When the page doesn't cancel it (nor the key's
// keydown, which stops the event), Chrome opens its own menu for what is
// focused: a link's, an editable field's, a selection's, or the page's
// (RenderViewContextMenu). The menu is a views MenuItemView popup NVDA reads
// through UIA: focus enters the menu on its first enabled item, so NVDA
// cancels its speech (event_focusEntered on the menu, as for any menu: see
// preset.focusEnteredNVDA) and says the item as a focused menu item: its
// name, then its keyboard shortcut (the mnemonic). Up and Down arrow move
// between the enabled items, wrapping, Home and End go to the first and
// last, an item's mnemonic chooses it (or moves to the next of those sharing
// it), Enter chooses the item and Escape closes the menu. Focus goes back
// where it was, which NVDA speaks as focus coming back to the document
// (returnToDocument: in browse mode the document and the line at its cursor,
// event_treeInterceptor_gainFocus, the element's own focus event ignored as
// entering from outside; in focus mode the element). The renderer's late
// focus event for the element browse mode focused, which before NVDA 2027.2
// took focus back from the menu (#18670, IAccessibleHandler's
// _hasActiveUIAFocusInSameProcess), is ignored here as in 2027.2: focus
// stays in the menu. Back, Forward, Reload, Copy, Paste and Open link in new
// tab do what Chrome does; the other items close the menu, and the result
// says they aren't simulated. With focus in Chrome's address bar or find bar
// the textfield's own menu would open: that isn't simulated.
//
// The find bar is VoiceOver's too: on macOS Command+F, Command+G and
// Command+Shift+G (browserkeys.go) run the same commands, and its field
// reaches VoiceOver through ax_platform_node_cocoa.mm as the prompt()'s
// views Textfield does. VoiceOver speaks focus landing on it as on the
// address bar (sayChromeFieldVO): "Find" (IDS_ACCNAME_FIND, as
// find_bar_view.cc names it), its text, "edit text", then its echo of the
// selected text; echoes typing, deleting and the caret keys there as in the
// prompt's field (jsFieldKey); speaks the match count as a polite
// announcement (findCountChanged); and speaks focus back in the page as
// when a JavaScript dialog closes (voFocusBack). Its VoiceOver cursor
// commands do nothing there (voChromeFieldKey); the lock toggle, VO+N, VO+K
// and VO+H still work (voGlobalKey). The Applications key and Shift+F10
// menu is Windows' alone: VoiceOver hears nothing of it.
//
// VoiceOver gets the context menu its own way: VO+Shift+M performs
// AXShowMenu on the item under the VoiceOver cursor, which Chromium
// (ax_platform_node_cocoa.mm) runs as kShowContextMenu: a contextmenu event
// at the item (voContextMenuJS), and, unless the page cancels it, Chrome's
// menu for that item (not the keyboard focus): its NSMenu, the same items
// with the Mac's titles and no key equivalents (chromeMenus). VoiceOver says
// "menu" and the selected item, each item as its title and "menu item"
// (chromeUIWords). ArrowUp / ArrowDown move between the enabled items,
// wrapping; letters typed close together, or in one type action, select the
// first enabled item starting with them (type-select: the Mac's menus have
// no mnemonics); Return or Space chooses, Escape closes, focus back where it
// was, VoiceOver saying nothing more (low confidence). A chosen item runs as
// Windows' does (Print… the print preview, the field's editing items
// runMenuEdit), VoiceOver echoing the field's change (voMenuEditEcho).
// Every key goes to the menu (voChromeMenuKey), reaching neither NVDA nor the
// page; NVDA hears only what a chosen item does to the page.
//
// Chrome's toolbar and its app menu on Windows (browserkeys.go's keys, which
// the page gets first and can cancel, as the others it doesn't reserve):
// Alt pressed and released alone and F10 (IDC_FOCUS_MENU_BAR) focus the app
// menu button, Shift+Alt+T (IDC_FOCUS_TOOLBAR) the toolbar's first enabled
// button (Reload, with no page to go back or forward to), as ToolbarView's
// pane focus does (an AccessiblePaneView). The toolbar is Back, Forward,
// Reload, the address bar (omnibox.go), the Downloads button once the
// session has downloaded (downloads.go) and the app menu button; Back and
// Forward, disabled with no page to go to, are skipped. NVDA reads each
// button as a focus change through IAccessible: its name (IDS_ACCNAME_*),
// its role, its states and its description (its tooltip; Back's and Forward's own,
// IDS_ACCDESCRIPTION_*, see chromeUIWords). The app menu button is views' kPopUpButton
// (ROLE_SYSTEM_BUTTONMENU, NVDA's MENUBUTTON) with a menu popup
// (STATE_SYSTEM_HASPOPUP): "Chrome", "menu button", "subMenu", "Customize and
// control Google Chrome". ArrowLeft / ArrowRight and Tab / Shift+Tab move
// between the buttons, wrapping, Home and End go to the first and last;
// moving onto the address bar focuses it, all selected, as Control+L does
// (NVDA alone hears it), and Tab / Shift+Tab go on from it. Enter or Space
// press the focused button: Back, Forward and Reload run their commands
// (focus goes to the page as it loads, which NVDA hears: the simulation
// doesn't keep focus on the button), Downloads isn't simulated, and the app
// menu button (ArrowDown and ArrowUp too, as views' MenuButtonController has
// it) opens the app menu. Escape gives focus back to the page, which NVDA
// speaks as focus returning to its document (returnToDocument). Chrome's
// other keys work there as from the address bar, the page never getting them.
//
// Alt+F and Alt+E (IDC_SHOW_APP_MENU), or the app menu button, open the app
// menu: a views MenuItemView menu as the context menu is, so NVDA hears focus
// enter it on its first item ("New tab Ctrl+T", "t") and reads the items as
// the context menu's (chromeMenuElement), a submenu's item with "subMenu"
// (its menu popup). New tab and Find... run Control+T's and Control+F's
// commands; History opens its submenu (ArrowRight or Enter; ArrowLeft or
// Escape close it), whose recently closed tabs (the most recent first, Ctrl+
// Shift+T beside it) Control+Shift+T's command reopens; its other items, and
// the menu's, close the menu, and the result says they aren't simulated, as
// for the context menu. Escape closes it, focus going back where it was:
// the app menu button, the address bar, the find bar, or the page. The items
// are appMenuItems (low confidence: the chromium reference holds none of
// Chrome's app menu, and its Zoom, Edit, profile, Passwords, Extensions and
// Cast rows are left out).
//
// VoiceOver hears none of these keys: they are Windows keys (the Mac's
// Option+F types "ƒ" as before), and on a Mac Chrome has a menu bar instead,
// which VoiceOver reaches with VO-M (vomenubar.go). VoiceOver says what it said for the keys (a
// modifier's name, with "Announce when a modifier key is pressed" on),
// nothing of the toolbar's focus moves or the menu, and the page's focus
// again only as NVDA hears something that moves it (a load, the address bar
// by Control+L). VoiceOver reaches the toolbar with its own keys instead:
// its cursor leaves the web area for Chrome's window (VO+Shift+ArrowUp at
// the page's top level, VO+Shift+Escape), where it reads the tab strip and
// the toolbar's controls (toolbarCtls, toolbarElement) in its own wording,
// and VO+Space presses them (vowindow.go). Its cursor landing on an enabled
// button gives the toolbar focus there, silently for NVDA.

// chromeUIWords is what Chrome's find bar and context menu expose that the
// simulation can't take from the chromium reference (which holds no
// chrome/browser/ui sources and no IDS_ strings): kept here alone so it can
// be corrected. Low to medium confidence.
var chromeUIWords = struct {
	// findName is the find bar's text field's accessible name
	// (IDS_ACCNAME_FIND).
	findName string
	// findCount is the match count label's accessible name, the active
	// match's number and the count (IDS_ACCESSIBLE_FIND_IN_PAGE_COUNT);
	// findCountShown is the label's visible text (IDS_FIND_IN_PAGE_COUNT),
	// for the result; findNoResults its name with no match
	// (IDS_ACCESSIBLE_FIND_IN_PAGE_NO_RESULTS). With the field empty the
	// label has no name, and NVDA hears nothing.
	findCount, findCountShown, findNoResults string
	// findPrev, findNext and findClose are the find bar's buttons'
	// accessible names: find_bar_view.cc gives Previous and Next
	// IDS_ACCNAME_PREVIOUS and IDS_ACCNAME_NEXT, and Close no name of its
	// own, so Button::OnTooltipTextChanged copies its tooltip,
	// IDS_FIND_IN_PAGE_CLOSE_TOOLTIP ("Close find bar"), into it. Their
	// tooltips, which could be spoken as a description, are left out.
	findPrev, findNext, findClose string
	// menuName is the context menu's name (none).
	menuName string
	// voMenu is what VoiceOver says as Chrome's NSMenu opens, before its
	// selected item; voMenuItem what it says after each item's title (the
	// AXMenuItem role). Low confidence: Apple documents neither.
	voMenu, voMenuItem string
	// The toolbar's buttons: each one's accessible name and description.
	// Back and Forward have their own description (IDS_ACCNAME_BACK and
	// IDS_ACCDESCRIPTION_BACK, apart from the tooltip IDS_TOOLTIP_BACK);
	// Reload's and the app menu button's is their tooltip (IDS_TOOLTIP_RELOAD;
	// IDS_ACCNAME_APP and IDS_APPMENU_TOOLTIP). toolbarName is the
	// toolbar's name (none).
	back, backDesc, forward, forwardDesc, reload, reloadTip, appMenu, appMenuTip string
	toolbarName                                                                  string
	// voTabGroup and voToolbar are VoiceOver's role words for the tab strip
	// (NSAccessibilityTabGroupRole) and the toolbar
	// (NSAccessibilityToolbarRole), as its cursor says "out of <role>" and a
	// hint "inside of a <role>" at the window level (vowindow.go); as preset
	// words the tablist and toolbar roles.
	voTabGroup, voToolbar string
	// The Mac's menu bar, VO-M (vomenubar.go): voMenuBar is what VoiceOver
	// says as it lands on the bar, voMenuBarItem what it says after a
	// menu's title (AXMenuBarItem), voSubmenu after an item opening a
	// submenu, voAppleMenu the Apple menu's name; voKeyNames name a key
	// equivalent's modifiers (⌃⌥⇧⌘, fn) and its glyphs as VoiceOver reads
	// them ("Command-T"). Low confidence: Apple documents none of it.
	voMenuBar, voMenuBarItem, voSubmenu, voAppleMenu string
	voKeyNames                                       map[string]string
}{
	findName:       "Find",
	findCount:      "%d of %d",
	findCountShown: "%d/%d",
	findNoResults:  "No results",
	findPrev:       "Previous",
	findNext:       "Next",
	findClose:      "Close find bar",
	menuName:       "",
	voMenu:         "menu",
	voMenuItem:     "menu item",
	back:           "Back",
	backDesc:       "Press to go back, context menu to see history",
	forward:        "Forward",
	forwardDesc:    "Press to go forward, context menu to see history",
	reload:         "Reload",
	reloadTip:      "Reload this page",
	appMenu:        "Chrome",
	appMenuTip:     "Customize and control Google Chrome",
	toolbarName:    "",
	voTabGroup:     "tab group",
	voToolbar:      "toolbar",
	voMenuBar:      "menu bar",
	voMenuBarItem:  "menu bar item",
	voSubmenu:      "submenu",
	voAppleMenu:    "Apple",
	voKeyNames: map[string]string{
		"⌃": "Control", "⌥": "Option", "⇧": "Shift", "⌘": "Command", "fn": "Function",
		"[": "Left Bracket", "]": "Right Bracket", "→": "Right Arrow", "←": "Left Arrow",
		"⇥": "Tab", "⌫": "Delete", "⎋": "Escape", ",": "Comma", ".": "Period",
		";": "Semicolon", ":": "Colon", "+": "Plus", "-": "Minus", "?": "Question Mark",
	},
}

// chromeMenuAction is what choosing one of Chrome's context menu items does.
type chromeMenuAction int

const (
	ctxNotSimulated   chromeMenuAction = iota // closes the menu: not simulated
	ctxBack                                   // IDC_BACK
	ctxForward                                // IDC_FORWARD
	ctxReload                                 // IDC_RELOAD
	ctxCopy                                   // IDC_CONTENT_CONTEXT_COPY
	ctxPaste                                  // IDC_CONTENT_CONTEXT_PASTE
	ctxOpenLinkNewTab                         // IDC_CONTENT_CONTEXT_OPENLINKNEWTAB
	appNewTab                                 // the app menu's IDC_NEW_TAB
	appFind                                   // its IDC_FIND
	appHistory                                // its History submenu
	appRestoreTab                             // a recently closed tab in it (IDC_RESTORE_TAB for the last)
	// Windows' menus and the Mac's (the context menu VO+Shift+M opens, the
	// menu bar's Print… and Edit menu VO+M reaches) run these alike.
	ctxPrint      // IDC_PRINT: the app menu's, the page's and the selection's Print...
	ctxCut        // IDC_CONTENT_CONTEXT_CUT
	ctxUndo       // IDC_CONTENT_CONTEXT_UNDO
	ctxRedo       // IDC_CONTENT_CONTEXT_REDO
	ctxPastePlain // IDC_CONTENT_CONTEXT_PASTE_AND_MATCH_STYLE
	ctxSelectAll  // IDC_CONTENT_CONTEXT_SELECTALL
	ctxDelete     // the Mac menu bar's Edit > Delete (AppKit's delete:, IDC_CONTENT_CONTEXT_DELETE)
)

// menuEditCommands are the editing commands (execCommand's) the menus'
// Cut, Undo, Redo, Select All and Delete run (contextMenuEdit).
var menuEditCommands = map[chromeMenuAction]string{ctxCut: "cut", ctxUndo: "undo", ctxRedo: "redo", ctxSelectAll: "selectAll", ctxDelete: "delete"}

// chromeMenuNeeds is what a context menu item needs to be enabled.
type chromeMenuNeeds int

const (
	needsNothing   chromeMenuNeeds = iota
	needsBack                      // a previous page in the tab's history
	needsForward                   // a next page there
	needsSelection                 // text selected in the field
	needsClipboard                 // text on the clipboard
	needsClosedTab                 // a tab closed in the session (the Mac's menu bar)
	needsNever                     // never enabled here (a menu header; Stop with no load)
)

// chromeMenuItem is one of the context menu's items: its label on Windows
// (Chrome's string, "&" before its mnemonic), its title on the Mac (mac), the
// accelerator Chrome shows beside it on Windows ("" for none), what it does,
// what it needs to be enabled, and for an item not simulated what Chrome
// would do (macWhat on the Mac, when that differs).
// An app menu's item may open a submenu (sub), or be a recently closed tab
// (plain: its label, an address, has no mnemonic; tab its index in
// Browser.closedTabs).
type chromeMenuItem struct {
	label   string
	mac     string
	accel   string
	act     chromeMenuAction
	needs   chromeMenuNeeds
	what    string
	macWhat string
	sub     bool
	plain   bool
	tab     int
	// The Mac's menu bar (vomenubar.go): macKey is the key equivalent AppKit
	// shows ("⇧⌘T"), cmd the Chrome command the item runs (0 for none
	// simulated), subItems its submenu's items.
	macKey   string
	cmd      browserCommand
	subItems []chromeMenuItem
}

// chromeMenuKind is which of Chrome's context menus opens: for the page, a
// link, an editable field or a selection.
type chromeMenuKind string

const (
	ctxPage      chromeMenuKind = "page"
	ctxLink      chromeMenuKind = "link"
	ctxEditable  chromeMenuKind = "editable"
	ctxSelection chromeMenuKind = "selection"
	// The app menu and its History submenu (Windows' alone).
	ctxApp        chromeMenuKind = "app"
	ctxAppHistory chromeMenuKind = "history"
	// The Mac's menu bar VO-M reaches (VoiceOver's alone, vomenubar.go):
	// the bar, and a menu or submenu open in it.
	ctxMenuBar     chromeMenuKind = "menubar"
	ctxMenuBarMenu chromeMenuKind = "menubarmenu"
)

// appMenuItems are Chrome's app menu on Windows (AppMenuModel: IDS_NEW_TAB,
// IDS_NEW_WINDOW, IDS_NEW_INCOGNITO_WINDOW, IDS_HISTORY_MENU,
// IDS_SHOW_DOWNLOADS, IDS_BOOKMARKS_AND_LISTS_MENU, IDS_PRINT, IDS_FIND,
// IDS_MORE_TOOLS_MENU, IDS_HELP_MENU, IDS_SETTINGS, IDS_EXIT; the
// accelerators Chrome shows beside them), its separators, the zoom and edit
// rows, the profile, Passwords and autofill, Extensions and Cast entries left
// out. Low confidence in the names, mnemonics and order: the chromium
// reference holds no chrome/browser/ui sources and no IDS_ strings. New tab,
// Print... and Find... run their commands, History opens its submenu; the
// others aren't simulated.
var appMenuItems = []chromeMenuItem{
	{label: "New &tab", accel: "Ctrl+T", act: appNewTab},
	{label: "&New window", accel: "Ctrl+N", what: "open a new window"},
	{label: "New &Incognito window", accel: "Ctrl+Shift+N", what: "open a new Incognito window"},
	{label: "&History", act: appHistory, sub: true},
	{label: "&Downloads", accel: "Ctrl+J", what: "open its Downloads page in a new tab"},
	{label: "&Bookmarks and lists", sub: true, what: "open its Bookmarks and lists submenu"},
	{label: "&Print...", accel: "Ctrl+P", act: ctxPrint},
	{label: "&Find...", accel: "Ctrl+F", act: appFind},
	{label: "More too&ls", sub: true, what: "open its More tools submenu"},
	{label: "H&elp", sub: true, what: "open its Help submenu"},
	{label: "Settin&gs", what: "open its Settings page in a new tab"},
	{label: "E&xit", what: "close all its windows and quit"},
}

// historyMenuItems is the app menu's History submenu (RecentTabsSubMenuModel:
// IDS_HISTORY_SHOW_HISTORY, Ctrl+H, then the recently closed tabs, the most
// recent first with Ctrl+Shift+T beside it), for closed, the session's
// closed tabs' addresses (oldest first). Each tab is named by its address
// (Chrome names it by its title, which the session doesn't keep); the
// "Recently closed" header and the other devices' tabs are left out. Low
// confidence.
func historyMenuItems(closed []string) []chromeMenuItem {
	items := []chromeMenuItem{{label: "&History", accel: "Ctrl+H", what: "open its History page in a new tab"}}
	for i := len(closed) - 1; i >= 0; i-- {
		it := chromeMenuItem{label: closed[i], plain: true, act: appRestoreTab, tab: i}
		if i == len(closed)-1 {
			it.accel = "Ctrl+Shift+T"
		}
		items = append(items, it)
	}
	return items
}

func ctxItem(label, mac, accel, what string) chromeMenuItem {
	return chromeMenuItem{label: label, mac: mac, accel: accel, what: what}
}

// chromeMenus are Chrome's context menus on Windows (RenderViewContextMenu's
// AppendPageItems, AppendLinkItems, AppendEditableItems, AppendCopyItem;
// IDS_CONTENT_CONTEXT_* strings; accelerators from
// GetAcceleratorForCommandId and the browser's accelerator table), their
// separators left out (the arrows pass them), and the items Chrome adds only
// with a signed-in profile, a cast device, a spelling suggestion or a
// translatable page left out too. The names, mnemonics and accelerators are
// low confidence: the chromium reference holds none of them. A views
// MenuItemView's accessible name is its title without "&", then its minor
// text (the accelerator shown); its keyboard shortcut the mnemonic, which
// NVDA's UIA objects read as the access key.
//
// Print... opens the print preview as Control+P (Command+P) does, and the
// field's Undo, Redo, Cut, Paste as plain text (Paste and Match Style) and
// Select all run Chrome's editing commands on the field (WebContents::Undo,
// Redo, Cut, PasteAndMatchStyle, SelectAll), as their keys do, on Windows
// and on the Mac alike.
//
// On the Mac the same menus are an NSMenu (MenuControllerCocoa): each title
// is the Mac's string (IDS_* in title case where the Mac has one,
// use_titlecase), FixUpWindowsStyleLabel'd ("&" dropped, "..." made "…"),
// and no key equivalent is shown (a context menu's items get one only with
// GetForceShowAcceleratorForItemAt), so VoiceOver reads none. The Mac's own
// additions (Look Up, Writing Direction, the text services) are left out.
// The titles are Chromium's: chrome/app/generated_resources.grd's
// use_titlecase block ("Open Link in New &Tab", "Open Link in Inco&gnito
// Window", "Save Lin&k As...", "Copy Link Addr&ess", "Save &As...", "&View
// Page Source", "Select &All", and the Mac-only "Paste and Match Style") and
// ui/strings/ui_strings.grd (IDS_CONTENT_CONTEXT_EMOJI, "Emoji && Symbols" on
// the Mac). Low confidence stays for "Search with Google Lens" (the title-case
// Lens string there is "Search Images with ...") and VoiceOver's "menu" and
// "menu item".
var chromeMenus = map[chromeMenuKind][]chromeMenuItem{
	ctxPage: {
		{label: "&Back", mac: "Back", accel: "Alt+Left Arrow", act: ctxBack, needs: needsBack},
		{label: "&Forward", mac: "Forward", accel: "Alt+Right Arrow", act: ctxForward, needs: needsForward},
		{label: "&Reload", mac: "Reload", accel: "Ctrl+R", act: ctxReload},
		ctxItem("Save &as...", "Save As…", "Ctrl+S", "open its Save As dialog for the page"),
		{label: "&Print...", mac: "Print…", accel: "Ctrl+P", act: ctxPrint},
		ctxItem("&Cast...", "Cast…", "", "look for devices to cast the tab to"),
		ctxItem("Search with Google &Lens", "Search with Google Lens", "", "search the page's images with Google Lens in its side panel"),
		ctxItem("&View page source", "View Page Source", "Ctrl+U", "open the page's source in a new tab"),
		ctxItem("I&nspect", "Inspect", "", "open its developer tools"),
	},
	ctxLink: {
		{label: "Open link in new &tab", mac: "Open Link in New Tab", act: ctxOpenLinkNewTab},
		ctxItem("Open link in new &window", "Open Link in New Window", "", "open the link in a new window"),
		ctxItem("Open link in &incognito window", "Open Link in Incognito Window", "", "open the link in an Incognito window"),
		ctxItem("Save lin&k as...", "Save Link As…", "", "open its Save As dialog for the link's target"),
		ctxItem("Copy link &address", "Copy Link Address", "", "put the link's address on the clipboard"),
		ctxItem("I&nspect", "Inspect", "", "open its developer tools"),
	},
	ctxEditable: {
		{label: "&Emoji", mac: "Emoji & Symbols", what: "open Windows' emoji panel", macWhat: "open the Mac's Character Viewer"},
		{label: "&Undo", mac: "Undo", accel: "Ctrl+Z", act: ctxUndo},
		{label: "&Redo", mac: "Redo", accel: "Ctrl+Shift+Z", act: ctxRedo},
		{label: "Cu&t", mac: "Cut", accel: "Ctrl+X", act: ctxCut, needs: needsSelection},
		{label: "&Copy", mac: "Copy", accel: "Ctrl+C", act: ctxCopy, needs: needsSelection},
		{label: "&Paste", mac: "Paste", accel: "Ctrl+V", act: ctxPaste, needs: needsClipboard},
		{label: "Paste as plain te&xt", mac: "Paste and Match Style", accel: "Ctrl+Shift+V", act: ctxPastePlain, needs: needsClipboard},
		{label: "Select &all", mac: "Select All", accel: "Ctrl+A", act: ctxSelectAll},
		ctxItem("I&nspect", "Inspect", "", "open its developer tools"),
	},
	ctxSelection: {
		{label: "&Copy", mac: "Copy", accel: "Ctrl+C", act: ctxCopy},
		{label: "&Print...", mac: "Print…", accel: "Ctrl+P", act: ctxPrint},
		ctxItem("I&nspect", "Inspect", "", "open its developer tools"),
	},
}

// chromeMenuWhat names each menu kind for a result.
var chromeMenuWhat = map[chromeMenuKind]string{
	ctxPage:      "the page's",
	ctxLink:      "the link's",
	ctxEditable:  "the text field's",
	ctxSelection: "the selection's",
}

// findBar is Chrome's find bar while it has focus (or, as findBarIdle, open
// without it).
type findBar struct {
	// field is its text and selection, kind findBarKind; its focus is the
	// control with focus in the bar: jsField, findPrevButton, findNextButton
	// or findCloseButton.
	field *jsDialog
	// count is the match count label's accessible name NVDA heard last (""
	// for none); matches and active the count and the active match (1-based,
	// 0 for none).
	count           string
	matches, active int
	// page is the tab the bar is in; frames the frames its last search
	// searched, in Chrome's order, with their match counts.
	page   playwright.Page
	frames []findFrame
}

// findFrame is a frame the find bar searched and its match count.
type findFrame struct {
	frame playwright.Frame
	count int
}

// The find bar's buttons, as its jsDialog's focus.
const (
	findPrevButton jsControl = 130 + iota
	findNextButton
	findCloseButton
)

// findBarControls are the find bar's controls Tab reaches, in its order:
// the field, Previous and Next (enabled with a match: FindBarView's
// UpdateForResult), Close.
func findBarControls(fb *findBar) []jsControl {
	if fb.matches > 0 {
		return []jsControl{jsField, findPrevButton, findNextButton, findCloseButton}
	}
	return []jsControl{jsField, findCloseButton}
}

// chromeMenu is Chrome's open context menu.
type chromeMenu struct {
	kind    chromeMenuKind
	items   []chromeMenuItem
	enabled []bool
	sel     int    // the selected item
	href    string // the link's address, for a link's menu
	// mac is set for the Mac's menu, which VO+Shift+M opens for VoiceOver
	// (voState.chromeMenu), url the page's address as it opened.
	mac bool
	url string
	// typed and typedAt are the type-select prefix and when its last letter
	// came (the Mac's NSMenu type-select is incremental).
	typed   string
	typedAt time.Time
	// parent is the menu a submenu opened from (the app menu, for its
	// History submenu), nil for a menu of its own.
	parent *chromeMenu
	// menuBar is set for the Mac's menu bar and its menus (vomenubar.go),
	// shared by them.
	menuBar *macMenuBar
}

// findBarKind is the find bar's jsDialog kind.
const findBarKind = "findbar"

// The NodeIDs of Chrome's find bar field, of its context menu's and app
// menu's items (chromeMenuNodeAt plus the item's index), of a submenu's
// items (submenuNodeAt plus the index) and of its toolbar's buttons
// (toolbarNodeAt plus the toolbarCtl).
const (
	findBarNode      = 440
	chromeMenuNodeAt = 450
	submenuNodeAt    = 520
	toolbarNodeAt    = 560
)

// nativeUIOpen reports whether focus is in Chrome's own UI, outside the page:
// its address bar, find bar, context menu or app menu, toolbar, permission
// prompt (see notifications.go) or download bubble (see downloads.go).
func nativeUIOpen(st *nvdaState) bool {
	return st != nil && (st.omnibox != nil || st.findBar != nil || st.chromeMenu != nil || st.toolbar != nil || permPromptFocused(st) || downloadBubbleFocused(st))
}

// findBarFocused reports whether Chrome's find bar has focus.
func findBarFocused(b *Browser) bool {
	return b.nvda != nil && b.nvda.findBar != nil
}

// chromeMenuOpen reports whether Chrome's context menu is open.
func chromeMenuOpen(b *Browser) bool {
	return b.nvda != nil && b.nvda.chromeMenu != nil
}

// chromeTakesKeys reports whether keys and typing go to Chrome's own UI: its
// address bar, find bar, context menu or app menu, toolbar or permission
// prompt.
func chromeTakesKeys(b *Browser) bool {
	return nativeUIOpen(b.nvda)
}

// nativeUIName names the piece of Chrome's UI with focus, for a result.
func nativeUIName(st *nvdaState) string {
	switch {
	case st.chromeMenu != nil:
		return "Chrome's " + menuNoun(st.chromeMenu)
	case st.findBar != nil:
		return "Chrome's find bar"
	case permPromptFocused(st):
		return "Chrome's permission prompt"
	case downloadBubbleFocused(st):
		return "Chrome's download bubble"
	case toolbarFocused(st):
		return "Chrome's toolbar"
	}
	return "Chrome's address bar"
}

// menuNoun names Chrome's menu m, for a result: "context menu", "app menu",
// or its History submenu.
func menuNoun(m *chromeMenu) string {
	switch m.kind {
	case ctxApp:
		return "app menu"
	case ctxAppHistory:
		return "app menu's History submenu"
	}
	return "context menu"
}

// closeChromeUI closes Chrome's find bar, context menu, app menu and toolbar
// focus silently, if one is open: focus moved on by other means, heard on
// its own. Focus leaves Chrome's permission prompt too, which stays open
// (see notifications.go), and Chrome's focused download bubble closes (see
// downloads.go).
func closeChromeUI(b *Browser) {
	if a := b.announcer; a != nil {
		a.mu.Lock()
		if a.vo != nil {
			a.vo.chromeMenu = nil // the Mac's menu VO+Shift+M opened
		}
		a.mu.Unlock()
	}
	if b.nvda == nil || (b.nvda.findBar == nil && b.nvda.chromeMenu == nil && b.nvda.toolbar == nil && !permPromptFocused(b.nvda) && !downloadBubbleFocused(b.nvda)) {
		return
	}
	a, unlock := omniboxLock(b)
	defer unlock()
	closeChromeUILocked(a.nvda)
}

// closeChromeUILocked is closeChromeUI with the announcer's lock held. The
// find bar stays open without focus (findBarIdle) until the page navigates,
// and its text is kept for the next time it opens.
func closeChromeUILocked(st *nvdaState) {
	leavePermPrompt(st)
	leaveDownloadBubble(st) // it closes as it deactivates (see downloads.go)
	if st.findBar != nil {
		st.chromeFindText = string(st.findBar.field.text)
		st.findBarIdle = st.findBar
	}
	if st.findBar != nil || st.chromeMenu != nil || st.toolbar != nil {
		st.typedWord = nil // focus moved: the word being typed is forgotten
	}
	st.findBar, st.chromeMenu, st.toolbar = nil, nil, nil
}

// --- The find bar ---

// findCountName is the match count label's accessible name for text with
// matches matches, active the active one: none for no text.
func findCountName(text string, matches, active int) string {
	switch {
	case text == "":
		return ""
	case matches == 0:
		return chromeUIWords.findNoResults
	}
	return fmt.Sprintf(chromeUIWords.findCount, active, matches)
}

// findCountShown is the label's visible text, for a result.
func findCountShown(text string, matches, active int) string {
	if text == "" {
		return "no count (the field is empty)"
	}
	return fmt.Sprintf(chromeUIWords.findCountShown, active, matches)
}

// findBarElement is the find bar's focused control as NVDA sees it: its
// field, a text field of its own, outside the page, in no dialog; or one of
// its buttons.
func findBarElement(jd *jsDialog) *preset.FocusedElement {
	str := func(s string) *string { return &s }
	button := func(name string, n int) *preset.FocusedElement {
		return &preset.FocusedElement{Role: str("button"), Name: str(name), NodeID: findBarNode + n}
	}
	switch jd.focus {
	case findPrevButton:
		return button(chromeUIWords.findPrev, 1)
	case findNextButton:
		return button(chromeUIWords.findNext, 2)
	case findCloseButton:
		return button(chromeUIWords.findClose, 3)
	}
	fe := &preset.FocusedElement{Role: str("textbox"), Name: str(chromeUIWords.findName), Value: str(string(jd.text)), NodeID: findBarNode}
	fe.Editable = true
	return fe
}

// findResult is what the page's find script reports in a frame.
type findResult struct {
	Count   int    `json:"count"`
	Active  int    `json:"active"`
	Focused bool   `json:"focused"`
	Text    string `json:"text"`
}

// runFindIn runs findJS's operation arg in frame f.
func runFindIn(f playwright.Frame, arg map[string]any) (findResult, error) {
	var r findResult
	v, err := f.Evaluate(findJS, arg)
	if err != nil {
		return r, err
	}
	raw, err := json.Marshal(v)
	if err != nil {
		return r, err
	}
	err = json.Unmarshal(raw, &r)
	return r, err
}

// findFramesOf are page's frames in Chrome's search order: FindRequestManager's
// TraverseNext (blink::FrameTree's traverseNextWithWrap), a frame before its
// child frames, these in the frame tree's order.
func findFramesOf(page playwright.Page) []playwright.Frame {
	var out []playwright.Frame
	var walk func(f playwright.Frame)
	walk = func(f playwright.Frame) {
		if f == nil || f.IsDetached() {
			return
		}
		out = append(out, f)
		for _, c := range f.ChildFrames() {
			walk(c)
		}
	}
	walk(page.MainFrame())
	return out
}

// findSearchFrames searches each of fb's page's frames for text, keeping
// their match counts and the total. A frame whose script fails (going away)
// has no match; the top document's failure is an error.
func findSearchFrames(fb *findBar, text string) error {
	fb.frames, fb.matches = nil, 0
	main := fb.page.MainFrame()
	for _, f := range findFramesOf(fb.page) {
		r, err := runFindIn(f, map[string]any{"op": "search", "text": text})
		if err != nil {
			if f == main {
				return err
			}
			continue
		}
		fb.frames = append(fb.frames, findFrame{frame: f, count: r.Count})
		fb.matches += r.Count
	}
	return nil
}

// findAt is where fb's match n (1-based) is: its frame's index in fb.frames
// and its index there; ok false for none.
func findAt(fb *findBar, n int) (frame, index int, ok bool) {
	if n <= 0 {
		return 0, 0, false
	}
	for i, ff := range fb.frames {
		if n <= ff.count {
			return i, n - 1, true
		}
		n -= ff.count
	}
	return 0, 0, false
}

// onFrameElements runs js on the <iframe> elements holding frame f, the
// outermost first (none for the top document).
func onFrameElements(f playwright.Frame, js string) {
	var chain []playwright.Frame
	for ; f != nil && f.ParentFrame() != nil; f = f.ParentFrame() {
		chain = append([]playwright.Frame{f}, chain...)
	}
	for _, c := range chain {
		el, err := c.FrameElement()
		if err != nil {
			continue
		}
		_, _ = el.Evaluate(js)
		_ = el.Dispose()
	}
}

// findShow makes fb's match fb.active the active one, scrolled into view,
// the frames holding it first. It reports false when the page changed
// under the bar (the frame went away, or its matches did).
func findShow(fb *findBar) bool {
	i, n, ok := findAt(fb, fb.active)
	if !ok {
		return false
	}
	f := fb.frames[i].frame
	onFrameElements(f, `(e) => e.scrollIntoView({ block: 'center', inline: 'nearest' })`)
	r, err := runFindIn(f, map[string]any{"op": "show", "index": n})
	return err == nil && r.Count == fb.frames[i].count
}

// findSearchAgain searches fb's page for its text and makes the first match
// (the last with back) active, scrolled into view.
func findSearchAgain(fb *findBar, back bool) error {
	if err := findSearchFrames(fb, string(fb.field.text)); err != nil {
		return err
	}
	fb.active = 0
	if fb.matches > 0 {
		fb.active = 1
		if back {
			fb.active = fb.matches
		}
		findShow(fb)
	}
	return nil
}

// findJS is Chrome's find in page in one frame's document: op "search"
// finds text (whitespace runs as one space, case-insensitively) in its
// rendered text nodes, a run joined only within a block (Blink's
// FindBuffer), and in its text fields' values, and reports the count, the
// matches in document order; "show" makes match index the active one,
// scrolled into view; "end" ends the session on match index as Blink's
// SetFindEndstateFocusAndSelection: its focusable ancestor focused (a field
// for a match in its value), else the match selected; "clear" forgets the
// matches.
const findJS = `(arg) => {
  const K = Symbol.for('aclio.findInPage');
  const st = window[K] || (window[K] = { hits: [], active: -1 });
  if (arg.op === 'clear') {
    st.hits = []; st.active = -1;
    return { count: 0 };
  }
  if (arg.op === 'show') {
    const h = st.hits[arg.index];
    if (h) {
      st.active = arg.index;
      const el = h.field || (h.range.startContainer.nodeType === 1 ? h.range.startContainer : h.range.startContainer.parentElement);
      if (el && el.isConnected) el.scrollIntoView({ block: 'center', inline: 'nearest' });
    }
    return { count: st.hits.length, active: st.active + 1 };
  }
  if (arg.op === 'end') {
    const h = st.hits[arg.index];
    st.hits = []; st.active = -1;
    if (!h) return { focused: false, text: '' };
    const text = h.field ? h.field.value.slice(h.start, h.end) : h.range.toString();
    // A match in a text field's value is in its shadow tree: TextFinder
    // starts from the field.
    const from = h.field || (h.range.startContainer.nodeType === 1 ? h.range.startContainer : h.range.startContainer.parentElement);
    for (let el = from; el && el !== document.body && el !== document.documentElement; el = el.parentElement) {
      if ((el.tabIndex >= 0 || el.hasAttribute('tabindex')) && !el.disabled) {
        el.focus();
        if (document.activeElement === el) return { focused: true, text };
        break;
      }
    }
    if (h.field) {
      try { h.field.setSelectionRange(h.start, h.end); } catch (e) {}
      return { focused: false, text };
    }
    const sel = getSelection();
    sel.removeAllRanges();
    sel.addRange(h.range);
    return { focused: false, text: sel.toString() };
  }
  st.hits = []; st.active = -1;
  const fold = (c) => { const l = c.toLowerCase(); return l.length === 1 ? l : c; };
  let q = '';
  let gap = false;
  for (const c of String(arg.text)) {
    if (/\s/.test(c)) { if (!gap) q += ' '; gap = true; continue; }
    gap = false;
    q += fold(c);
  }
  if (q === '') return { count: 0 };
  const notText = new Set(['button', 'checkbox', 'color', 'file', 'hidden', 'image', 'radio', 'range', 'reset', 'submit', 'password']);
  const isField = (el) => el instanceof HTMLTextAreaElement || (el instanceof HTMLInputElement && !notText.has(el.type));
  const shown = new Map();
  const visible = (el) => {
    let v = shown.get(el);
    if (v === undefined) {
      v = el.getClientRects().length > 0 && getComputedStyle(el).visibility === 'visible';
      shown.set(el, v);
    }
    return v;
  };
  // segs are the runs a match can't cross: a block's text, a field's value.
  const segs = [];
  let cur = null;
  const brk = () => { cur = null; };
  const space = (at) => {
    if (cur && !cur.gap) { cur.gap = true; cur.hay += ' '; cur.at.push(at); }
  };
  const char = (c, at) => {
    if (!cur) { cur = { hay: '', at: [], gap: false }; segs.push(cur); }
    cur.gap = false; cur.hay += fold(c); cur.at.push(at);
  };
  const walk = (parent) => {
    let idx = -1;
    for (let n = parent.firstChild; n; n = n.nextSibling) {
      idx++;
      if (n.nodeType === 3) {
        if (!n.parentElement || !visible(n.parentElement)) continue;
        const d = n.data;
        for (let i = 0; i < d.length; i++) {
          if (/\s/.test(d[i])) space([n, i]); else char(d[i], [n, i]);
        }
        continue;
      }
      if (n.nodeType !== 1) continue;
      const el = n;
      if (el.matches('script, style, noscript, template, title, head')) continue;
      if (isField(el)) {
        brk();
        if (visible(el)) {
          const v = String(el.value || '');
          for (let i = 0; i < v.length; i++) {
            if (/\s/.test(v[i])) space(i); else char(v[i], i);
          }
          if (cur) cur.field = el;
        }
        brk();
        continue;
      }
      const cs = getComputedStyle(el);
      if (cs.display === 'none') continue;
      if (el.localName === 'br') {
        space([parent, idx]);
        continue;
      }
      if (el.matches('iframe, frame, object, embed, img, canvas, video, audio, select, hr, meter, progress, input, textarea')) {
        brk();
        continue;
      }
      const inline = cs.display === 'inline' || cs.display === 'contents';
      if (!inline) brk();
      walk(el);
      if (!inline) brk();
    }
  };
  walk(document.body || document.documentElement);
  for (const s of segs) {
    for (let i = s.hay.indexOf(q); i >= 0 && st.hits.length < 10000; i = s.hay.indexOf(q, i + q.length)) {
      const a = s.at[i], z = s.at[i + q.length - 1];
      if (s.field) {
        st.hits.push({ field: s.field, start: a, end: z + 1 });
        continue;
      }
      const r = document.createRange();
      r.setStart(a[0], a[1]);
      r.setEnd(z[0], z[1] + 1);
      st.hits.push({ range: r });
    }
  }
  return { count: st.hits.length };
}`

// findSearch searches the page for the find bar's text (from the last match
// with back), and has NVDA say the match count label's new name, as Chrome's
// polite announcement of it makes it.
func findSearch(b *Browser, a *announcer, fb *findBar, back bool) error {
	if fb.page == nil {
		fb.page = b.active
	}
	if err := findSearchAgain(fb, back); err != nil {
		return err
	}
	findCountChanged(a, fb)
	return nil
}

// findCountChanged says the match count label's name if it changed since
// NVDA heard it last (asleep, it says nothing). VoiceOver, on, speaks it
// too: the label is a kStatus view whose SetResult calls AnnouncePolitely,
// which on macOS posts NSAccessibilityAnnouncementRequestedNotification at
// NSAccessibilityPriorityMedium (ax_platform_node_mac.mm's
// PostAnnouncementNotification), so it is queued after what VoiceOver is
// saying (its typing echo), cutting nothing off, and kept for its
// Notifications menu (voRecordNotification). ariaNotify's normal
// announcement, at the same priority, is dropped while VoiceOver speaks
// (arianotify.go); whether VoiceOver drops the count during its typing echo
// too isn't measured for Chrome's find bar, so it stays queued. With VoiceOver's "Enable Web
// Announcements" off (VoiceOverWebAnnouncementsOff) it isn't spoken: the
// label is browser UI, not web content, so that the setting silences it is
// a choice of low confidence, made so that one setting silences all of
// VoiceOver's announcements.
func findCountChanged(a *announcer, fb *findBar) {
	name := findCountName(string(fb.field.text), fb.matches, fb.active)
	if name == fb.count {
		return
	}
	fb.count = name
	if name != "" && modeOf(a.nvda) != action.NVDAModeSleep {
		sayNVDA(a, name)
	}
	if name != "" && voWebAnnouncements(a) {
		voRecordNotification(a, name)
		sayVO(a, name)
	}
}

// findBarStatus describes the find bar's search, for a result: where the
// active match is when it is in a frame.
func findBarStatus(fb *findBar) string {
	text := string(fb.field.text)
	if text == "" {
		return "its field is empty"
	}
	if fb.matches == 0 {
		return fmt.Sprintf("%q has no match on the page (%s)", text, findCountShown(text, 0, 0))
	}
	where := ""
	if i, _, ok := findAt(fb, fb.active); ok && fb.frames[i].frame.ParentFrame() != nil {
		where = " (in a frame)"
	}
	return fmt.Sprintf("%q: match %s on the page%s", text, findCountShown(text, fb.matches, fb.active), where)
}

// findBarHelp is what a result says the find bar's keys do.
func findBarHelp(mac bool) string {
	next, prev := "F3 or Control+G", "Shift+F3 or Control+Shift+G"
	if mac {
		next, prev = "Command+G or F3", "Command+Shift+G or Shift+F3"
	}
	return "Type to search the page as you type; Enter, " + next + " go to the next match, Shift+Enter, " + prev + " to the previous; Tab and Shift+Tab go round its field and its Previous, Next and Close buttons; Escape closes it, the match left selected."
}

// idleFindBar is the find bar left open without focus on the active tab,
// nil when there is none or the tab's top document changed since (Chrome
// closes the bar as the page navigates; the find script's state is gone
// with the document).
func idleFindBar(b *Browser, st *nvdaState) *findBar {
	fb := st.findBarIdle
	if fb == nil || fb.page != b.active {
		return nil
	}
	v, err := b.active.MainFrame().Evaluate(`() => !!window[Symbol.for('aclio.findInPage')]`)
	if live, _ := v.(bool); err != nil || !live {
		st.findBarIdle = nil
		return nil
	}
	return fb
}

// findCommand runs Control+F (IDC_FIND), F3 / Control+G (IDC_FIND_NEXT) or
// Shift+F3 / Control+Shift+G (IDC_FIND_PREVIOUS), and says what happened.
func findCommand(b *Browser, c browserKeyCmd) (string, error) {
	if findBarFocused(b) {
		if c.cmd == cmdFind {
			return refocusFindBar(b), nil
		}
		return findStep(b, c.cmd == cmdFindPrev)
	}
	leaveOmnibox(b, false) // Chrome's address bar, the context menu: focus moves to the find bar
	a, unlock := omniboxLock(b)
	defer unlock()
	st := a.nvda
	if fb := idleFindBar(b, st); fb != nil {
		return refocusIdleFindBar(b, a, fb, c)
	}
	jd := &jsDialog{kind: findBarKind, text: []rune(st.chromeFindText), focus: jsField}
	jsSelectAll(jd, false)
	fb := &findBar{field: jd, page: b.active}
	st.findBar = fb
	st.math = nil // focus left the math NVDA was interacting with
	st.typedWord = nil
	sayJSDialogControl(a, jd)
	sayChromeFieldVO(a, jd)
	how := "Chrome opened its find bar"
	if c.cmd != cmdFind {
		how += " (as Control+F does: it was closed)"
	}
	if st.chromeFindText != "" {
		if err := findSearch(b, a, fb, c.cmd == cmdFindPrev); err != nil {
			return "", err
		}
		how += fmt.Sprintf(", holding the last search, all selected, which it searched again: %s", findBarStatus(fb))
	} else {
		how += " (empty)"
	}
	return how + ". " + findBarHelp(c.mac), nil
}

// refocusIdleFindBar gives focus back to fb, the find bar left open
// without focus, with a.mu held: its field, all selected (the bar's
// SetFocusAndSelection), heard as when it opens; Control+F keeps its
// search and count (unchanged, the count label isn't announced again), F3
// and Control+G go on from its active match.
func refocusIdleFindBar(b *Browser, a *announcer, fb *findBar, c browserKeyCmd) (string, error) {
	st := a.nvda
	st.findBarIdle = nil
	st.findBar = fb
	st.math = nil
	st.typedWord = nil
	jd := fb.field
	jd.focus = jsField
	jsSelectAll(jd, false)
	jd.last = nil // focus comes from the page
	sayJSDialogControl(a, jd)
	sayChromeFieldVO(a, jd)
	how := "Chrome gave focus back to its find bar, left open without focus, its text all selected"
	switch {
	case len(jd.text) == 0:
		how += " (empty)"
	case c.cmd == cmdFind:
		how += ": " + findBarStatus(fb)
	case fb.matches > 0:
		msg, err := findStepLocked(a, fb, c.cmd == cmdFindPrev)
		if err != nil {
			return "", err
		}
		how += "; " + strings.TrimSuffix(msg, ".")
	default:
		if err := findSearch(b, a, fb, c.cmd == cmdFindPrev); err != nil {
			return "", err
		}
		how += ", and searched again: " + findBarStatus(fb)
	}
	return how + ". " + findBarHelp(c.mac), nil
}

// refocusFindBar is Control+F with the find bar focused: Chrome selects all
// of its text again, which NVDA speaks as a selection change; from one of
// its buttons focus goes back to the field, which NVDA speaks as a focus
// change.
func refocusFindBar(b *Browser) string {
	a, unlock := omniboxLock(b)
	defer unlock()
	jd := a.nvda.findBar.field
	if jd.focus != jsField {
		jd.focus = jsField
		jsSelectAll(jd, false)
		sayJSDialogControl(a, jd)
		return fmt.Sprintf("Chrome moved focus to its find bar's field, all of it selected (%q).", string(jd.text))
	}
	reselectChromeField(a, jd, false)
	return fmt.Sprintf("Chrome's find bar already had focus: Chrome selected all of it (%q).", string(jd.text))
}

// findStep goes to the next (or with back the previous) match, as the find
// bar's Enter / Shift+Enter, F3 / Shift+F3, Control+G / Control+Shift+G
// and its Next and Previous buttons do.
func findStep(b *Browser, back bool) (string, error) {
	a, unlock := omniboxLock(b)
	defer unlock()
	fb := a.nvda.findBar
	if fb == nil {
		return "Chrome's find bar is no longer open: nothing happened.", nil
	}
	return findStepLocked(a, fb, back)
}

// findStepLocked is findStep on fb with a.mu held. When the page changed
// under the bar (the active match's frame went away or reloaded), Chrome's
// results follow it: it is searched again.
func findStepLocked(a *announcer, fb *findBar, back bool) (string, error) {
	word := "next"
	if back {
		word = "previous"
	}
	if len(fb.field.text) == 0 {
		return fmt.Sprintf("Chrome's find bar is empty: there is no %s match to go to, so nothing happened.", word), nil
	}
	if fb.matches == 0 {
		return fmt.Sprintf("Chrome's find bar: %s, so there is no %s match: nothing happened.", findBarStatus(fb), word), nil
	}
	n := fb.matches
	step := 1
	if back {
		step = n - 1
	}
	fb.active = (max(fb.active, 1)-1+step)%n + 1
	if !findShow(fb) {
		if err := findSearchAgain(fb, back); err != nil {
			return "", err
		}
	}
	findCountChanged(a, fb)
	return fmt.Sprintf("Chrome went to the %s match: %s.", word, findBarStatus(fb)), nil
}

// closeFindBar ends the find session (Escape), with a.mu held, and closes
// the bar: the active match's focusable element focused (in a frame, the
// frame focused first, as Blink's TextFinder made it the focused frame),
// which the announcer hears, or the match selected and focus back in the
// document, which NVDA speaks, and VoiceOver (voFocusBack). It returns the
// frame whose element took focus, nil for none.
func closeFindBar(b *Browser, a *announcer) (string, playwright.Frame, error) {
	st := a.nvda
	fb := st.findBar
	closeChromeUILocked(st)
	st.findBarIdle = nil // the session ends: the bar closes
	var r findResult
	var in playwright.Frame
	if i, n, ok := findAt(fb, fb.active); ok && fb.matches > 0 {
		in = fb.frames[i].frame
		onFrameElements(in, `(e) => e.focus()`)
		var err error
		if r, err = runFindIn(in, map[string]any{"op": "end", "index": n}); err != nil {
			if in == fb.page.MainFrame() {
				return "", nil, err
			}
			r = findResult{}
		}
	}
	for _, ff := range fb.frames {
		if ff.frame != in && ff.count > 0 {
			_, _ = runFindIn(ff.frame, map[string]any{"op": "clear"})
		}
	}
	if a.cdp != nil && modeOf(st) != action.NVDAModeSleep {
		processFromForeground(a)
		if !r.Focused {
			if buf, err := vbufFor(a); err == nil {
				returnToDocument(a, buf)
			}
			voFocusBack(a)
		}
	}
	switch {
	case r.Focused:
		return fmt.Sprintf("Escape: Chrome closed its find bar and focused the element holding the match (%q), back in the page.", r.Text), in, nil
	case r.Text != "":
		return fmt.Sprintf("Escape: Chrome closed its find bar, the match (%q) left selected in the page, and focus went back to the page.", r.Text), nil, nil
	}
	return "Escape: Chrome closed its find bar (no match to select), and focus went back to the page.", nil, nil
}

// findBarControlName names the find bar's control c, for a result.
func findBarControlName(c jsControl) string {
	switch c {
	case findPrevButton:
		return "its " + chromeUIWords.findPrev + " button"
	case findNextButton:
		return "its " + chromeUIWords.findNext + " button"
	case findCloseButton:
		return "its " + chromeUIWords.findClose + " button"
	}
	return fmt.Sprintf("its field (%q)", chromeUIWords.findName)
}

// findBarTab moves focus in fb to the next control (with back the previous
// one), wrapping, with a.mu held, which NVDA speaks as a focus change
// (sayJSDialogControl), and says what happened. VoiceOver hears nothing.
func findBarTab(a *announcer, fb *findBar, back bool) string {
	jd := fb.field
	ctls := findBarControls(fb)
	i := max(slices.Index(ctls, jd.focus), 0)
	step, key := 1, "Tab"
	if back {
		step, key = len(ctls)-1, "Shift+Tab"
	}
	jd.focus = ctls[(i+step)%len(ctls)]
	sayJSDialogControl(a, jd)
	return fmt.Sprintf("%s: focus moved to %s in Chrome's find bar.", key, findBarControlName(jd.focus))
}

// quietSettle reads what the page queued (a.mu held) and forgets the speech it
// caused, keeping the focus it recorded: the find bar keeps focus, so NVDA
// hears none of it, but the page's focus really did move.
func quietSettle(a *announcer) {
	if a.cdp == nil {
		return
	}
	n := len(a.said)
	processLocked(a)
	if len(a.said) > n {
		a.said = a.said[:n]
	}
}

// findBarKey handles key, which NVDA let through (result, nil for nothing to
// say), in Chrome's find bar, and says what happened.
func findBarKey(b *Browser, key string, result *string) (*string, error) {
	report := func(msg string) (*string, error) {
		if result != nil {
			msg = *result + " " + msg
		}
		return &msg, nil
	}
	a, unlock := omniboxLock(b)
	st := a.nvda
	fb := st.findBar
	if fb == nil {
		unlock()
		return report("Chrome's find bar no longer has focus: the key did nothing.")
	}
	jd := fb.field
	k := numLockKey(st, parseKey(key))
	onButton := jd.focus != jsField
	// NVDA's typing echo (event_typedCharacter), as in the prompt's field;
	// a button takes no typing.
	if modeOf(st) != action.NVDAModeSleep && !onButton {
		if movesCaret(editKindOf(k)) {
			st.typedWord = nil
		}
		if r, ok := typedRune(k); ok {
			if k.isChar() && st.keys.capsLock {
				r = capsLockRune(r)
			}
			typedCharacterIn(a, r, true, false)
		}
	}
	bare := !k.ctrl && !k.alt && !k.nvda && !k.meta
	switch {
	case bare && !k.shift && k.base == "Escape":
		msg, _, err := closeFindBar(b, a)
		unlock()
		if err != nil {
			return nil, err
		}
		return report(msg)
	case bare && k.base == "Tab":
		msg := findBarTab(a, fb, k.shift)
		unlock()
		return report(msg)
	case onButton && bare && !k.shift && (k.base == "Enter" || k.base == "NumpadEnter" || k.base == "Space"):
		// views' Button: Enter (Windows' PlatformStyle) or Space presses it.
		what := findBarControlName(jd.focus)
		back := jd.focus == findPrevButton
		if jd.focus == findCloseButton {
			msg, _, err := closeFindBar(b, a)
			unlock()
			if err != nil {
				return nil, err
			}
			return report(fmt.Sprintf("%s pressed %s: %s", key, what, strings.TrimPrefix(msg, "Escape: ")))
		}
		unlock()
		msg, err := findStep(b, back)
		if err != nil {
			return nil, err
		}
		return report(fmt.Sprintf("%s pressed %s: %s", key, what, msg))
	case k.ctrl && !k.alt && !k.shift && !k.nvda && !k.meta && (k.base == "Enter" || k.base == "NumpadEnter"):
		// FindBarHost's Control+Enter: EndFindSession(kActivate, kClear). The
		// last search stays (StopFinding keeps previous_find_text_).
		msg, in, err := closeFindBar(b, a)
		unlock()
		if err != nil {
			return nil, err
		}
		msg = "Control+Enter: " + strings.TrimPrefix(msg, "Escape: ")
		if in != nil {
			v, err := in.Evaluate(`() => { const e = document.activeElement; const l = e && e.closest ? e.closest('a[href], area[href]') : null; if (l) { l.click(); return true; } return false; }`)
			if err != nil {
				return nil, err
			}
			if clicked, _ := v.(bool); clicked {
				msg += " The link holding the match was clicked."
			}
		}
		return report(msg)
	case onButton:
		what := findBarControlName(jd.focus)
		unlock()
		return report(fmt.Sprintf("Chrome's find bar has focus on %s: %s does nothing there, so nothing happened.", what, key))
	case bare && (k.base == "Enter" || k.base == "NumpadEnter"):
		unlock()
		msg, err := findStep(b, k.shift)
		if err != nil {
			return nil, err
		}
		return report(msg)
	case !k.nvda && !k.meta && (k.base == "ArrowUp" || k.base == "ArrowDown" || k.base == "PageUp" || k.base == "PageDown" ||
		(k.ctrl && (k.base == "Home" || k.base == "End"))):
		// FindBarHost::MaybeForwardKeyEventToWebpage: the page gets these
		// with its focus cleared, while the bar keeps focus.
		// Held, so the announcer hears nothing of the blur: the web contents
		// has no focus while the bar does, so NVDA gets no focus event.
		if _, err := b.active.Evaluate(`() => { let e = document.activeElement; while (e && e.shadowRoot && e.shadowRoot.activeElement) e = e.shadowRoot.activeElement; if (e && e.blur) e.blur(); }`); err != nil {
			unlock()
			return nil, err
		}
		err := b.active.Keyboard().Press(optionAsAlt(key))
		quietSettle(a)
		unlock()
		if err != nil {
			return nil, err
		}
		return report(fmt.Sprintf("Chrome's find bar has focus: %s went to the page (its focus cleared first), and the bar kept focus.", key))
	case k.base == "Tab" || k.base == "Enter" || k.base == "NumpadEnter":
		unlock()
		return report(fmt.Sprintf("Chrome's find bar has focus: %s isn't simulated there, so nothing happened.", key))
	case strings.EqualFold(k.base, "a") && k.ctrl != k.meta && !k.shift && !k.alt && !k.nvda:
		reselectChromeField(a, jd, false)
		unlock()
		return report("Chrome's find bar: its text is selected.")
	case !k.nvda && !k.meta:
		before := string(jd.text)
		msg := jsFieldKey(a, jd, k)
		if string(jd.text) != before {
			// Chrome searches as the text changes.
			if err := findSearch(b, a, fb, false); err != nil {
				unlock()
				return nil, err
			}
			msg += " Chrome searched the page: " + findBarStatus(fb) + "."
		}
		unlock()
		return report(msg)
	}
	unlock()
	return report("Chrome's find bar has focus: that key isn't simulated there, so nothing happened.")
}

// --- The context menu ---

// contextMenuTarget is what Chrome's context menu opens for: the focused
// element (through shadow roots), a link's address, and whether a field or
// the page has text selected.
type contextMenuTarget struct {
	Kind     string `json:"kind"`
	Href     string `json:"href"`
	Selected bool   `json:"selected"`
}

const contextMenuTargetJS = `() => {
  let el = document.activeElement;
  while (el && el.shadowRoot && el.shadowRoot.activeElement) el = el.shadowRoot.activeElement;
  return (` + contextMenuKindJS + `)(el, false);
}`

// voContextMenuTargetJS is contextMenuTargetJS for this, the element (or a
// static text's) under the VoiceOver cursor that VO+Shift+M opened the menu
// for.
const voContextMenuTargetJS = `function () {
  return (` + contextMenuKindJS + `)(this.nodeType === 1 ? this : this.parentElement, true);
}`

// contextMenuKindJS is which menu Chrome opens for element el. With located
// (AXShowMenu: the menu is at the element's centre) the selection's menu
// opens only when the selection covers that point (IsSelected(location));
// without it (the Applications key: the menu is at the selection) any
// selection counts.
const contextMenuKindJS = `(el, located) => {
  const plain = ['button', 'checkbox', 'color', 'file', 'hidden', 'image', 'radio', 'range', 'reset', 'submit'];
  if (el && (el.isContentEditable || el instanceof HTMLTextAreaElement || (el instanceof HTMLInputElement && !plain.includes(el.type)))) {
    let selected = false;
    try {
      selected = el.isContentEditable ? !getSelection().isCollapsed : el.selectionEnd > el.selectionStart;
    } catch (e) {}
    return { kind: 'editable', href: '', selected };
  }
  const link = el && el.closest ? el.closest('a[href], area[href]') : null;
  if (link) return { kind: 'link', href: link.href, selected: false };
  const sel = getSelection();
  if (sel && !sel.isCollapsed && sel.toString().trim()) {
    let covers = true;
    if (located && el) {
      covers = false;
      try {
        const r = el.getBoundingClientRect();
        const x = r.left + r.width / 2, y = r.top + r.height / 2;
        let node = null, off = 0;
        if (document.caretPositionFromPoint) {
          const p = document.caretPositionFromPoint(x, y);
          if (p) { node = p.offsetNode; off = p.offset; }
        } else if (document.caretRangeFromPoint) {
          const p = document.caretRangeFromPoint(x, y);
          if (p) { node = p.startContainer; off = p.startOffset; }
        }
        if (node && sel.containsNode(el, true)) {
          for (let i = 0; i < sel.rangeCount; i++) {
            if (sel.getRangeAt(i).isPointInRange(node, off)) { covers = true; break; }
          }
        }
      } catch (e) {}
    }
    if (covers) return { kind: 'selection', href: '', selected: true };
  }
  return { kind: 'page', href: '', selected: false };
}`

// newChromeMenu is the context menu of kind for target, its items enabled as
// history (a previous page, a next one) and the clipboard (text on it) have
// them, on its first enabled item.
func newChromeMenu(t contextMenuTarget, back, forward, clipboard bool) *chromeMenu {
	kind := chromeMenuKind(t.Kind)
	items, ok := chromeMenus[kind]
	if !ok {
		kind, items = ctxPage, chromeMenus[ctxPage]
	}
	m := &chromeMenu{kind: kind, items: items, enabled: make([]bool, len(items)), href: t.Href, sel: -1}
	for i, it := range items {
		switch it.needs {
		case needsBack:
			m.enabled[i] = back
		case needsForward:
			m.enabled[i] = forward
		case needsSelection:
			m.enabled[i] = t.Selected
		case needsClipboard:
			m.enabled[i] = clipboard
		default:
			m.enabled[i] = true
		}
		if m.enabled[i] && m.sel < 0 {
			m.sel = i
		}
	}
	return m
}

// chromeMenuStep is the enabled item from m's selected one, by dir (+1, -1),
// wrapping, as views' MenuController skips disabled items.
func chromeMenuStep(m *chromeMenu, dir int) int {
	n := len(m.items)
	for i, j := 1, m.sel; i <= n; i++ {
		j = (j + dir + n) % n
		if m.enabled[j] {
			return j
		}
	}
	return m.sel
}

// chromeMenuEdge is m's first (or with last, its last) enabled item.
func chromeMenuEdge(m *chromeMenu, last bool) int {
	for i := range m.items {
		j := i
		if last {
			j = len(m.items) - 1 - i
		}
		if m.enabled[j] {
			return j
		}
	}
	return m.sel
}

// chromeMenuItemName is item's accessible name (MenuItemView's: its title
// without "&", then the accelerator shown), and its mnemonic.
func chromeMenuItemName(it chromeMenuItem) (string, string) {
	name, mnemonic := it.label, ""
	if !it.plain {
		name, _ = stripAccel(it.label)
		mnemonic = strings.ToLower(menuAccessKey(it.label))
	}
	if it.accel != "" {
		name += " " + it.accel
	}
	return name, mnemonic
}

// chromeMenuMnemonic is item it's mnemonic as typed (0 for none).
func chromeMenuMnemonic(it chromeMenuItem) rune {
	if it.plain {
		return 0
	}
	_, acc := stripAccel(it.label)
	return acc
}

// chromeMenuElement is m's selected item as NVDA sees it: a menu item in the
// menu, its mnemonic its keyboard shortcut; an item opening a submenu has a
// menu popup (MenuItemView's kHasPopup), which NVDA says as "subMenu".
func chromeMenuElement(m *chromeMenu) *preset.FocusedElement {
	str := func(s string) *string { return &s }
	it := m.items[m.sel]
	name, mnemonic := chromeMenuItemName(it)
	node := chromeMenuNodeAt
	if m.parent != nil {
		node = submenuNodeAt
	}
	fe := &preset.FocusedElement{Role: str("menuitem"), Name: str(name), NodeID: node + m.sel,
		Context: []preset.ContextItem{{Role: "menu", Name: chromeUIWords.menuName}}}
	if mnemonic != "" {
		fe.KeyShortcuts = str(mnemonic)
	}
	if it.sub {
		fe.HasPopup = str("menu")
	}
	return fe
}

// sayChromeMenuItem says m's selected item as NVDA speaks a focus change
// from prev: nil as focus enters the menu, which cancels NVDA's speech
// (event_focusEntered: what it said before in the batch is cut off).
func sayChromeMenuItem(a *announcer, m *chromeMenu, prev *preset.FocusedElement) {
	if modeOf(a.nvda) == action.NVDAModeSleep {
		return
	}
	fe := chromeMenuElement(m)
	from := len(a.said)
	sayNVDA(a, preset.AnnounceNVDA(localeOf(a), settingsOf(a), fe, prev)...)
	if prev == nil {
		cancelForFocus(a, fe, nil, from)
	}
}

// contextMenuSeen is what the page's frames saw of a contextmenu event:
// whether one fired, and whether a handler cancelled it.
type contextMenuSeen struct {
	Seen      bool `json:"seen"`
	Prevented bool `json:"prevented"`
}

const armContextMenuScript = `() => {
	  if (window.__aclioMenuWatch) removeEventListener('contextmenu', window.__aclioMenuWatch, true);
	  window.__aclioMenuEvent = null;
	  window.__aclioMenuWatch = (e) => { window.__aclioMenuEvent = e; };
	  addEventListener('contextmenu', window.__aclioMenuWatch, true);
	}`

const contextMenuResultScript = `() => {
	  const e = window.__aclioMenuEvent;
	  if (window.__aclioMenuWatch) removeEventListener('contextmenu', window.__aclioMenuWatch, true);
	  delete window.__aclioMenuWatch;
	  delete window.__aclioMenuEvent;
	  return { seen: !!e, prevented: !!(e && e.defaultPrevented) };
	}`

// armContextMenuWatch notes the next contextmenu event each of the page's
// frames sees, for contextMenuResult.
func armContextMenuWatch(page playwright.Page) {
	for _, f := range page.Frames() {
		_, _ = f.Evaluate(armContextMenuScript)
	}
}

// contextMenuResult is what the page's frames saw of the contextmenu event
// armContextMenuWatch watched for, and stops watching.
func contextMenuResult(page playwright.Page) contextMenuSeen {
	var cm contextMenuSeen
	for _, f := range page.Frames() {
		v, err := f.Evaluate(contextMenuResultScript)
		if err != nil {
			continue
		}
		var one contextMenuSeen
		if raw, err := json.Marshal(v); err == nil {
			_ = json.Unmarshal(raw, &one)
		}
		cm.Seen = cm.Seen || one.Seen
		cm.Prevented = cm.Prevented || one.Prevented
	}
	return cm
}

// pressContextMenuKey presses the Applications key or Shift+F10 (key; echoKey
// as NVDA echoes it in a field) on the page, after NVDA let it through with
// result, and opens Chrome's context menu when the page didn't cancel the
// contextmenu event it fired.
func pressContextMenuKey(b *Browser, key, echoKey string, result *string) (*string, error) {
	report := func(msg string) (*string, error) {
		if result != nil {
			msg = *result + " " + msg
		}
		return &msg, nil
	}
	if b.nvda != nil && nativeUIOpen(b.nvda) {
		return report(fmt.Sprintf("%s has focus: its own context menu (%s) isn't simulated, so nothing happened, and the page didn't get the key.", nativeUIName(b.nvda), key))
	}
	page := b.active
	var kd keydownSeen
	var cm contextMenuSeen
	if err := pressInField(b, echoKey, func() error {
		armKeydownWatch(page)
		armContextMenuWatch(page)
		if err := page.Keyboard().Press(key); err != nil {
			return err
		}
		kd = keydownResult(page)
		cm = contextMenuResult(page)
		return nil
	}); err != nil {
		return nil, err
	}
	switch {
	case kd.Prevented:
		return report(fmt.Sprintf("The page cancelled %s (its keydown handler called preventDefault), so no contextmenu event fired and Chrome opened no menu.", key))
	case !cm.Seen:
		return report(fmt.Sprintf("The page got %s, but no contextmenu event fired, so Chrome opened no menu.", key))
	case cm.Prevented:
		return report(fmt.Sprintf("The page cancelled the contextmenu event %s fired (a handler called preventDefault), so Chrome opened no menu of its own; the page's own menu, if it shows one, is heard as any change.", key))
	}
	// The page's reaction to the key and the event is heard before the menu
	// takes focus (which cuts it off).
	processAnnouncements(b.announcer)
	msg, err := openChromeMenu(b)
	if err != nil {
		return nil, err
	}
	return report(msg)
}

// openChromeMenu opens Chrome's context menu for the page's focus, and says
// what happened.
func openChromeMenu(b *Browser) (string, error) {
	var t contextMenuTarget
	v, err := b.active.Evaluate(contextMenuTargetJS)
	if err != nil {
		return "", err
	}
	if raw, err := json.Marshal(v); err == nil {
		_ = json.Unmarshal(raw, &t)
	}
	back, forward := false, false
	if index, count, err := historyPosition(b.active); err == nil {
		back, forward = index > 0, index < count-1
	}
	a, unlock := omniboxLock(b)
	defer unlock()
	st := a.nvda
	m := newChromeMenu(t, back, forward, st.clipboard != "")
	st.chromeMenu = m
	st.typedWord = nil
	sayChromeMenuItem(a, m, nil)
	name, _ := chromeMenuItemName(m.items[m.sel])
	return fmt.Sprintf("The page didn't cancel the contextmenu event: Chrome opened its context menu (%s), on %q. Keys go to it: Up and Down arrow move between its items, Home and End to the first and last, an item's underlined letter or Enter chooses it, Escape closes it.", chromeMenuWhat[m.kind]+" menu", name), nil
}

// closeChromeMenuLocked closes the context menu, with a.mu held; with speak,
// focus goes back where it was, which NVDA speaks as focus returning to the
// document (see the file comment).
func closeChromeMenuLocked(a *announcer, speak bool) {
	st := a.nvda
	st.chromeMenu = nil
	if !speak || a.cdp == nil || modeOf(st) == action.NVDAModeSleep {
		return
	}
	processFromForeground(a)
	if buf, err := vbufFor(a); err == nil {
		returnToDocument(a, buf)
	}
}

// chromeMenuKey handles key, which NVDA let through (result, nil for nothing
// to say), in Chrome's open context menu, and says what happened.
func chromeMenuKey(b *Browser, key string, result *string) (*string, error) {
	report := func(msg string) (*string, error) {
		if result != nil {
			// "" (Print..., the print preview's result to come) adds nothing.
			msg = strings.TrimSpace(*result + " " + msg)
		}
		return &msg, nil
	}
	a, unlock := omniboxLock(b)
	st := a.nvda
	m := st.chromeMenu
	if m == nil {
		unlock()
		return report("Chrome's context menu is no longer open: the key did nothing.")
	}
	what := "Chrome's " + menuNoun(m)
	k := numLockKey(st, parseKey(key))
	move := func(i int) (*string, error) {
		prev := chromeMenuElement(m)
		m.sel = i
		sayChromeMenuItem(a, m, prev)
		name, _ := chromeMenuItemName(m.items[i])
		unlock()
		return report(fmt.Sprintf("%s: moved to %q.", what, name))
	}
	switch {
	case k.plain() && k.base == "ArrowDown":
		return move(chromeMenuStep(m, 1))
	case k.plain() && k.base == "ArrowUp":
		return move(chromeMenuStep(m, -1))
	case k.plain() && k.base == "Home":
		return move(chromeMenuEdge(m, false))
	case k.plain() && k.base == "End":
		return move(chromeMenuEdge(m, true))
	case k.plain() && (k.base == "Escape" || k.base == "ArrowLeft") && m.parent != nil:
		// A submenu closes, back on its item in the menu it opened from.
		prev := chromeMenuElement(m)
		st.chromeMenu = m.parent
		sayChromeMenuItem(a, m.parent, prev)
		name, _ := chromeMenuItemName(m.parent.items[m.parent.sel])
		unlock()
		return report(fmt.Sprintf("%s: Chrome closed the submenu, back on %q in its %s.", k.base, name, menuNoun(m.parent)))
	case k.plain() && k.base == "Escape":
		back := menuBackTo(st)
		closeChromeMenuLocked(a, true)
		unlock()
		return report(fmt.Sprintf("Escape: Chrome closed its %s, and focus went back %s.", menuNoun(m), back))
	case k.plain() && (k.base == "Enter" || k.base == "NumpadEnter"):
		return chooseChromeMenuItem(b, a, unlock, m, m.sel, report)
	case k.plain() && k.base == "ArrowRight" && m.items[m.sel].act == appHistory:
		return chooseChromeMenuItem(b, a, unlock, m, m.sel, report)
	case k.plain() && k.base == "ArrowRight" && m.items[m.sel].sub:
		name, _ := chromeMenuItemName(m.items[m.sel])
		unlock()
		return report(fmt.Sprintf("%s: %q's submenu isn't simulated, so nothing happened (Enter says what Chrome would do).", what, name))
	case k.plain() && (k.base == "ArrowLeft" || k.base == "ArrowRight"):
		unlock()
		return report(what + ": that item has no submenu, so nothing happened.")
	case !k.ctrl && !k.alt && !k.meta && !k.nvda && singleChar(k):
		r, _ := utf8.DecodeRuneInString(k.base)
		r = unicode.ToLower(r)
		var hits []int
		for i, it := range m.items {
			if acc := chromeMenuMnemonic(it); acc != 0 && acc == r && m.enabled[i] {
				hits = append(hits, i)
			}
		}
		switch len(hits) {
		case 0:
			unlock()
			return report(what + ": no enabled item has that underlined letter, so nothing happened.")
		case 1:
			m.sel = hits[0] // a submenu closing comes back to its item
			return chooseChromeMenuItem(b, a, unlock, m, hits[0], report)
		}
		next := hits[0]
		for _, h := range hits {
			if h > m.sel {
				next = h
				break
			}
		}
		return move(next)
	}
	unlock()
	return report(what + " is open: that key does nothing there, and it didn't reach the page.")
}

// menuBackTo is where focus goes back to as Chrome's menu closes, for a
// result: the toolbar's button, the address bar or the find bar it opened
// from, or the page.
func menuBackTo(st *nvdaState) string {
	switch {
	case st.omnibox != nil:
		return "to its address bar"
	case st.findBar != nil:
		return "to its find bar"
	case st.toolbar != nil:
		return fmt.Sprintf("to %q in its toolbar", derefString(toolbarElement(st, st.toolbar, st.toolbar.focus).Name))
	}
	return "where it was in the page"
}

// chooseChromeMenuItem chooses m's item i, with a.mu held (unlock releasing
// it): Chrome closes the menu and runs the item's command.
func chooseChromeMenuItem(b *Browser, a *announcer, unlock func(), m *chromeMenu, i int, report func(string) (*string, error)) (*string, error) {
	it := m.items[i]
	name := chromeMenuTitle(m, it)
	// The Mac's menu closes for VoiceOver alone, saying nothing; Windows' has
	// NVDA hear focus come back (closeChromeMenuLocked).
	closeMenu := func(speak bool) {
		if m.mac {
			a.vo.chromeMenu = nil
			return
		}
		closeChromeMenuLocked(a, speak)
	}
	switch it.act {
	case ctxPrint:
		// As Control+P, with no key reaching the page: the print preview
		// opens once the action is done (printpreview.go), which NVDA hears
		// as focus landing in it.
		how := fmt.Sprintf("Chrome's %s: chose %s", menuNoun(m), name)
		closeMenu(false)
		unlock()
		return report(requestPrintPreview(b, how))
	case ctxBack, ctxForward, ctxReload:
		// Focus goes to the page as it loads anew: the load is heard.
		closeMenu(false)
		unlock()
		cmd := map[chromeMenuAction]browserCommand{ctxBack: cmdBack, ctxForward: cmdForward, ctxReload: cmdReload}[it.act]
		msg, err := runBrowserCommand(b, browserKeyCmd{cmd: cmd})
		if err != nil {
			return nil, err
		}
		return report(fmt.Sprintf("Chrome's context menu: chose %s. %s", name, msg))
	case appHistory:
		// Its submenu opens, focus on its first item (NVDA hears it as a focus
		// change from the item).
		prev := chromeMenuElement(m)
		sub := &chromeMenu{kind: ctxAppHistory, items: historyMenuItems(b.closedTabs), parent: m}
		sub.enabled = make([]bool, len(sub.items))
		for j := range sub.enabled {
			sub.enabled[j] = true
		}
		a.nvda.chromeMenu = sub
		sayChromeMenuItem(a, sub, prev)
		first, _ := chromeMenuItemName(sub.items[0])
		unlock()
		tabs := "no recently closed tab in this session"
		if n := len(sub.items) - 1; n > 0 {
			tabs = fmt.Sprintf("%d recently closed tab(s), the most recent first (Enter reopens one)", n)
		}
		return report(fmt.Sprintf("Chrome's app menu: opened its History submenu, on %q, then %s. ArrowLeft or Escape closes the submenu.", first, tabs))
	case appNewTab, appFind, appRestoreTab:
		// Chrome runs the command, which moves focus on (a new tab's address
		// bar, the find bar, the reopened tab's page), heard as it is.
		what := menuNoun(m)
		closeMenu(false)
		unlock()
		var msg string
		var err error
		switch it.act {
		case appNewTab:
			msg, err = runBrowserCommand(b, browserKeyCmd{cmd: cmdNewTab})
		case appFind:
			msg, err = runBrowserCommand(b, browserKeyCmd{cmd: cmdFind})
		default:
			msg, err = restoreTabAt(b, it.tab)
		}
		if err != nil {
			return nil, err
		}
		return report(fmt.Sprintf("Chrome's %s: chose %s. %s", what, name, msg))
	}
	back := menuBackTo(a.nvda)
	closeMenu(true)
	if menuEdits(it.act) {
		// The Mac's menu: VoiceOver echoes what the command did to the field.
		var echo func()
		if m.mac {
			echo = voMenuEditEcho(a, it.act)
		}
		clip := a.nvda.clipboard
		unlock()
		msg, err := runMenuEdit(b, it.act, fmt.Sprintf("Chrome's %s: chose %s", menuNoun(m), name), name, clip, false, echo)
		if err != nil {
			return nil, err
		}
		return report(msg)
	}
	unlock()
	switch it.act {
	case ctxOpenLinkNewTab:
		p, err := b.context.NewPage()
		if err != nil {
			return nil, err
		}
		ownTab(b, p) // Chrome's own tab, not the page's: it stays behind
		if _, err := p.Goto(m.href); err != nil {
			return nil, err
		}
		// Chrome opens it in the background: the page keeps the front.
		if err := b.active.BringToFront(); err != nil {
			return nil, err
		}
		n := len(b.context.Pages())
		return report(fmt.Sprintf("Chrome's context menu: chose %s, which opened %s in a new background tab, tab %d of %d; focus went back where it was in the page (tabSwitch goes to the new tab).", name, pageName(p), n, n))
	}
	what := it.what
	if m.mac && it.macWhat != "" {
		what = it.macWhat
	}
	if m.mac {
		back = "where it was in the page"
	}
	return report(fmt.Sprintf("Chrome's %s: chose %s, which isn't simulated (Chrome would %s): Chrome closed the menu, and focus went back %s.", menuNoun(m), name, what, back))
}

// menuEdits reports whether act is an editing command a menu runs on the
// page's focus: Copy, Paste, Paste as plain text (Paste and Match Style),
// Cut, Undo, Redo, Select all and the Mac menu bar's Delete.
func menuEdits(act chromeMenuAction) bool {
	switch act {
	case ctxCopy, ctxPaste, ctxPastePlain:
		return true
	}
	_, ok := menuEditCommands[act]
	return ok
}

// voMenuEditEcho reads the focused field before a Mac menu's editing
// command act, with a.mu held, and returns what speaks VoiceOver's echo of
// what the command did (nil: none), to call once it has run, before the
// announcer reads what the page queued (a.mu not held: it takes it), as a
// key's echo is (pressInFieldNVDA). Chromium on macOS posts the field's
// value change (BrowserAccessibilityManagerMac::OnAtomicUpdateFinished,
// computeTextEdit: AXTextEditTypeInsert / Delete) whatever changed it, so
// VoiceOver says a menu's Paste, Cut, Undo or Redo as it says Command+V,
// Command+X, Command+Z or Shift+Command+Z (the pasted text, the deleted one
// as "When deleting text" has it), and Select All's selection as
// Command+A's. Copy changes nothing: no echo.
func voMenuEditEcho(a *announcer, act chromeMenuAction) func() {
	if act == ctxCopy || a == nil || a.vo == nil {
		return nil
	}
	vo := voiceOverStartIn(a, act == ctxSelectAll, act != ctxSelectAll)
	if vo == nil {
		return nil
	}
	said := a.voScriptEchoes
	return func() {
		a.mu.Lock()
		defer a.mu.Unlock()
		if a.voScriptEchoes != said {
			// The announcer read the page's text entry for the command
			// (execCommand's) meanwhile, and VoiceOver said the change from
			// it (voScriptEdit): once, as Chromium posts it once.
			a.voEcho = nil
			return
		}
		voiceOverEnd(a, vo, false, false)
	}
}

// runMenuEdit runs editing command act (menuEdits), the item chosen named
// name, how saying where ("Chrome's context menu: chose Cut", "Chrome's menu
// bar: chose Edit > Cut"), clip the clipboard's text, bar whether the Mac's
// menu bar ran it (its Select All may select the page's text, outside a
// field), and echo (nil for none) called once the command ran
// (voMenuEditEcho). It returns what happened, for the result. Call it with
// a.mu not held.
func runMenuEdit(b *Browser, act chromeMenuAction, how, name, clip string, bar bool, echo func()) (string, error) {
	switch act {
	case ctxCopy:
		text, err := contextMenuCopy(b)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("%s, which copied %q to the clipboard; focus went back where it was in the page.", how, text), nil
	case ctxPaste, ctxPastePlain:
		// The clipboard holds plain text alone: PasteAndMatchStyle pastes
		// it as Paste does.
		pasted, editable, err := contextMenuPaste(b, clip)
		if err != nil {
			return "", err
		}
		plain := ""
		if act == ctxPastePlain {
			plain = " as plain text"
		}
		switch {
		case bar && !editable:
			return how + "; focus isn't in an editable field, so nothing was inserted; focus stayed where it was in the page.", nil
		case pasted && clip == "":
			// Chrome's paste leaves the field alone when the clipboard holds
			// no text (Editor::PasteAsPlainTextWithPasteboard).
			return how + ", but the clipboard holds no text, so nothing was inserted; focus went back where it was in the page.", nil
		}
		if echo != nil {
			echo()
		}
		switch {
		case !pasted && act == ctxPaste:
			return how + "; the page cancelled the paste event, so nothing was inserted. Focus went back where it was in the page.", nil
		case !pasted:
			return how + "; the page cancelled the paste event, so nothing was inserted. Focus went back to the field.", nil
		}
		return fmt.Sprintf("%s, which inserted %q from the clipboard into the field%s; focus went back to it.", how, clip, plain), nil
	}
	r, err := contextMenuEdit(b, menuEditCommands[act], echo)
	if err != nil {
		return "", err
	}
	changed := r.After != r.Before
	if bar && !r.Field && !r.Moved && act != ctxSelectAll {
		// The menu bar's item is enabled with no field focused: the command
		// has nothing to act on.
		return how + "; focus isn't in an editable field, so nothing changed; focus stayed where it was in the page.", nil
	}
	var did string
	switch act {
	case ctxCut:
		a2, unlock2 := omniboxLock(b)
		got := a2.nvda.clipboard
		unlock2()
		if r.Cancelled {
			did = "but the page cancelled the cut event, so Chrome cut nothing itself (the clipboard holds what the page put there, if anything)"
			if r.After != r.Before {
				did += fmt.Sprintf("; the field holds %q now", r.After)
			}
		} else {
			did = fmt.Sprintf("which cut %q to the clipboard (it holds %q), leaving the field holding %q", r.Text, got, r.After)
		}
	case ctxDelete:
		if changed {
			did = fmt.Sprintf("which deleted %q, leaving the field holding %q", r.Text, r.After)
		} else {
			did = "but nothing was deleted, so nothing changed"
		}
	case ctxUndo, ctxRedo:
		verb := map[chromeMenuAction]string{ctxUndo: "undid", ctxRedo: "redid"}[act]
		switch {
		case r.Moved:
			did = fmt.Sprintf("which %s an edit in another field, as the frame's edit history does: focus moved to it, and it holds %q now", verb, r.After)
		case changed:
			did = fmt.Sprintf("which %s the field's last %sedit: the field holds %q now", verb, map[chromeMenuAction]string{ctxUndo: "", ctxRedo: "undone "}[act], r.After)
		default:
			did = fmt.Sprintf("but the field had nothing to %s, so nothing changed", strings.ToLower(name))
		}
	default:
		if bar && !r.Field {
			// The menu bar's Select All outside a field: the page's text.
			return how + ", which selected all of the page's text; focus stayed where it was in the page.", nil
		}
		did = fmt.Sprintf("which selected all of the field's text (%q)", r.After)
	}
	if r.Moved {
		return fmt.Sprintf("%s, %s.", how, did), nil
	}
	return fmt.Sprintf("%s, %s; focus went back to the field.", how, did), nil
}

// contextMenuCopy is the menu's Copy: the page's copy command run as Chrome's
// WebContents::Copy does (a trusted copy event, the field's or page's
// selection on the clipboard, which the announcer records), and the text
// copied.
func contextMenuCopy(b *Browser) (string, error) {
	page := b.active
	cdp, err := page.Context().NewCDPSession(page)
	if err != nil {
		return "", err
	}
	defer cdp.Detach() //nolint:errcheck
	v, err := cdp.Send("Runtime.evaluate", map[string]any{
		"expression":    copySelectionJS,
		"userGesture":   true,
		"returnByValue": true,
	})
	if err != nil {
		return "", err
	}
	var out struct {
		Result struct {
			Value struct {
				OK   bool   `json:"ok"`
				Text string `json:"text"`
			} `json:"value"`
		} `json:"result"`
	}
	if raw, err := json.Marshal(v); err == nil {
		_ = json.Unmarshal(raw, &out)
	}
	processAnnouncements(b.announcer) // the clipboard entry the copy event queued
	if !out.Result.Value.OK {
		// The copy command didn't run: the selection goes on the clipboard
		// as Chrome's copy would put it.
		a, unlock := omniboxLock(b)
		a.nvda.clipboard = out.Result.Value.Text
		unlock()
	}
	return out.Result.Value.Text, nil
}

const copySelectionJS = `(() => {
  let el = document.activeElement;
  while (el && el.shadowRoot && el.shadowRoot.activeElement) el = el.shadowRoot.activeElement;
  let text = '';
  try {
    if ((el instanceof HTMLInputElement || el instanceof HTMLTextAreaElement) && el.selectionEnd > el.selectionStart) text = el.value.slice(el.selectionStart, el.selectionEnd);
  } catch (e) {}
  if (!text) text = String(getSelection() || '');
  let ok = false;
  try { ok = document.execCommand('copy'); } catch (e) {}
  return { ok, text };
})()`

// contextMenuPaste is the menu's Paste: a paste event with the clipboard's
// text at the focused element, then, unless the page cancelled it, the text
// inserted as Chrome's paste inserts it (beforeinput and input fire).
// It reports whether the page let the paste through (it didn't cancel it)
// and whether focus was in an editable field. Nothing is inserted outside a
// field, or when the clipboard holds no text (Chrome's paste then changes
// nothing, and InsertText("") would delete the selection).
func contextMenuPaste(b *Browser, text string) (pasted, editable bool, err error) {
	v, err := b.active.Evaluate(pasteEventJS, text)
	if err != nil {
		return false, false, err
	}
	m, _ := v.(map[string]any)
	ok, _ := m["ok"].(bool)
	editable, _ = m["editable"].(bool)
	if !ok {
		return false, editable, nil
	}
	if text == "" || !editable {
		return true, editable, nil
	}
	return true, editable, b.active.Keyboard().InsertText(text)
}

const pasteEventJS = `(text) => {
  let el = document.activeElement;
  while (el && el.shadowRoot && el.shadowRoot.activeElement) el = el.shadowRoot.activeElement;
  if (!el) return { ok: false, editable: false };
  const editable = el instanceof HTMLInputElement || el instanceof HTMLTextAreaElement || !!el.isContentEditable;
  const dt = new DataTransfer();
  dt.setData('text/plain', text);
  return { ok: el.dispatchEvent(new ClipboardEvent('paste', { clipboardData: dt, bubbles: true, cancelable: true, composed: true })), editable };
}`

// contextEdit is what an editing command the menu ran did: the selection it
// started from (Text) and the field's text before and after.
type contextEdit struct {
	OK     bool   `json:"ok"`
	Text   string `json:"text"`
	Before string `json:"before"`
	After  string `json:"after"`
	// Cancelled: the page cancelled the cut event. Moved: the command moved
	// focus to another field (undo and redo act frame-wide), whose text is
	// After. Field: focus was in an editable field.
	Cancelled bool `json:"cancelled"`
	Moved     bool `json:"moved"`
	Field     bool `json:"field"`
}

// contextMenuEdit is the menu's Cut, Undo, Redo, Select all or the Mac menu
// bar's Delete (cmd: "cut", "undo", "redo", "selectAll", "delete"): Chrome's
// editing command run on the focused field as WebContents::Cut, Undo, Redo,
// SelectAll and Delete run it, as their keys do. Cut fires a trusted cut
// event the page can cancel, then, unless it did, puts the selection on the
// clipboard (which the announcer records, as for Copy) and deletes it. The
// selection and text changes reach NVDA as the field's usual editing
// events. It runs with a user gesture, as the menu's click is one
// (execCommand('cut') needs it). echo (nil for none) runs once the command
// did, before the announcer reads what the page queued (voMenuEditEcho).
func contextMenuEdit(b *Browser, cmd string, echo func()) (contextEdit, error) {
	var out struct {
		Result struct {
			Value contextEdit `json:"value"`
		} `json:"result"`
	}
	page := b.active
	cdp, err := page.Context().NewCDPSession(page)
	if err != nil {
		return contextEdit{}, err
	}
	defer cdp.Detach() //nolint:errcheck
	arg, _ := json.Marshal(cmd)
	v, err := cdp.Send("Runtime.evaluate", map[string]any{
		"expression":    "(" + editCommandJS + ")(" + string(arg) + ")",
		"userGesture":   true,
		"returnByValue": true,
	})
	if err != nil {
		return contextEdit{}, err
	}
	if raw, err := json.Marshal(v); err == nil {
		_ = json.Unmarshal(raw, &out)
	}
	r := out.Result.Value
	if echo != nil {
		echo()
	}
	processAnnouncements(b.announcer) // the clipboard entry the cut event queued, the field's changes
	if cmd == "cut" && !r.OK && !r.Cancelled && r.After != r.Before {
		// The cut command didn't run, the fallback deleted the selection: it
		// goes on the clipboard as Chrome's cut would put it.
		a, unlock := omniboxLock(b)
		a.nvda.clipboard = r.Text
		unlock()
	}
	return r, nil
}

// editCommandJS runs the editing command cmd on the focused field (through
// shadow roots). Should execCommand refuse, Select all selects the field's
// text itself, and Cut fires its own cancellable cut event, then deletes the
// selection unless the page cancelled it.
const editCommandJS = `(cmd) => {
  const focused = () => {
    let e = document.activeElement;
    while (e && e.shadowRoot && e.shadowRoot.activeElement) e = e.shadowRoot.activeElement;
    return e;
  };
  let el = focused();
  const isPlain = (e) => e instanceof HTMLInputElement || e instanceof HTMLTextAreaElement;
  const valueOf = (e) => {
    try { return isPlain(e) ? e.value : (e && e.isContentEditable ? e.innerText : ''); } catch (x) { return ''; }
  };
  const plain = isPlain(el);
  let text = '';
  try {
    if (plain && el.selectionEnd > el.selectionStart) text = el.value.slice(el.selectionStart, el.selectionEnd);
  } catch (e) {}
  if (!text && !plain) text = String(getSelection() || '');
  const before = valueOf(el);
  const first = el;
  const field = plain || !!(el && el.isContentEditable);
  // Delete (AppKit's delete:) deletes the selection alone: with none it is
  // disabled, and does nothing.
  if (cmd === 'delete' && !text) return { ok: false, text, before, after: before, cancelled: false, moved: false, field };
  // Cut and Delete need an editable field in focus: a blurred field's
  // leftover selection is not one.
  if ((cmd === 'cut' || cmd === 'delete') && !field) return { ok: false, text, before, after: before, cancelled: false, moved: false, field };
  let cancelled = false;
  const onCut = (ev) => { if (ev.defaultPrevented) cancelled = true; };
  window.addEventListener('cut', onCut);
  let ok = false;
  try { ok = document.execCommand(cmd); } catch (e) {}
  window.removeEventListener('cut', onCut);
  if (!ok && cmd === 'selectAll' && plain) {
    try { el.select(); } catch (e) {}
  }
  if (!ok && cmd === 'cut' && el && text) {
    let go = true;
    try { go = el.dispatchEvent(new ClipboardEvent('cut', { clipboardData: new DataTransfer(), bubbles: true, cancelable: true, composed: true })); } catch (e) {}
    if (!go) cancelled = true;
    if (go) { try { document.execCommand('delete'); } catch (e) {} }
  }
  // Undo and redo act on the frame's whole edit stack: they may have changed
  // another field and moved focus there.
  const now = focused();
  const moved = now !== first;
  return { ok, text, before: moved ? '' : before, after: valueOf(now), cancelled, moved, field };
}`

// --- The Mac's menu, for VoiceOver ---

// chromeMenuTitle is item it's title in menu m: the Mac's for the Mac's
// menu, else Windows' label without "&".
func chromeMenuTitle(m *chromeMenu, it chromeMenuItem) string {
	if m.mac {
		return it.mac
	}
	if it.plain {
		return it.label
	}
	name, _ := stripAccel(it.label)
	return name
}

// voChromeMenuItemSpeech is what VoiceOver says of the Mac menu m's selected
// item: its title, its key equivalent (the menu bar's; a context menu shows
// none: see chromeMenus), its role, and "submenu" for an item opening one.
func voChromeMenuItemSpeech(m *chromeMenu) []string {
	it := m.items[m.sel]
	out := []string{it.mac}
	if it.macKey != "" {
		out = append(out, voKeyEquivalent(it.macKey))
	}
	out = append(out, chromeUIWords.voMenuItem)
	if it.sub {
		out = append(out, chromeUIWords.voSubmenu)
	}
	return out
}

// voShowMenu is VO+Shift+M on the element with backendDOMNodeId backend,
// with a.mu held: a contextmenu event at it, and unless the page cancels it,
// Chrome's (Mac) context menu for it, which VoiceOver says. It says what
// happened.
func voShowMenu(a *announcer, backend int) (string, error) {
	var cm contextMenuSeen
	if err := voCallBackendInto(a, backend, voContextMenuJS, &cm); err != nil {
		return "", err
	}
	const fired = "VoiceOver opened the shortcut menu of the item under the VoiceOver cursor (AXShowMenu: a contextmenu event at its centre, as a right-click fires)"
	switch {
	case !cm.Seen:
		return "The item under the VoiceOver cursor is no longer in the page: no contextmenu event fired, and there was no shortcut menu to open.", nil
	case cm.Prevented:
		return fired + ", but the page cancelled the contextmenu event (a handler called preventDefault), so Chrome opened no menu of its own. VoiceOver says nothing itself: the page's own menu, if it shows one, is heard as any change.", nil
	}
	if st := a.nvda; nativeUIOpen(st) {
		return fired + fmt.Sprintf("; %s has focus, so Chrome's own menu for the item isn't simulated: nothing more happened.", nativeUIName(st)), nil
	}
	var t contextMenuTarget
	if err := voCallBackendInto(a, backend, voContextMenuTargetJS, &t); err != nil {
		return "", err
	}
	back, forward := false, false
	if index, count, err := historyPosition(a.page); err == nil {
		back, forward = index > 0, index < count-1
	}
	// The page's reaction to the event is heard before the menu opens.
	processLocked(a)
	m := newChromeMenu(t, back, forward, a.nvda != nil && a.nvda.clipboard != "")
	m.mac, m.url = true, a.page.URL()
	a.vo.chromeMenu = m
	sayVO(a, chromeUIWords.voMenu)
	sayVO(a, voChromeMenuItemSpeech(m)...)
	return fmt.Sprintf("%s, and the page didn't cancel it: Chrome opened its context menu for the item (%s menu), on %q. Keys go to it: ArrowUp / ArrowDown move between its items, letters typed close together, or in one `type` action, select the first enabled item starting with them, Return or Space chooses it, Escape closes it.", fired, chromeMenuWhat[m.kind], m.items[m.sel].mac), nil
}

// voChromeMenuOpen reports whether the Mac's context menu VO+Shift+M opened
// is open.
func voChromeMenuOpen(b *Browser) bool {
	a := b.announcer
	if a == nil {
		return false
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.vo != nil && a.vo.chromeMenu != nil
}

// voChromeMenuKey handles key in the Mac's context menu VO+Shift+M opened,
// if it is open (on its page; otherwise it closes), and
// reports whether it did (typing: how a letter goes on the type-select
// prefix): every key goes to the menu, reaching neither NVDA
// nor the page.
func voChromeMenuKey(b *Browser, key string, typing vkTyping) (bool, *string, error) {
	if !voChromeMenuOpen(b) {
		return false, nil, nil
	}
	a, unlock := omniboxLock(b)
	m := a.vo.chromeMenu
	if m == nil || a.cdp == nil || (m.menuBar != nil && a.page != m.menuBar.page) || (m.menuBar == nil && a.page.URL() != m.url) {
		a.vo.chromeMenu = nil // it closed with its page (the menu bar: with its tab)
		unlock()
		return false, nil, nil
	}
	voTakeKey(a)
	a.hint = nil
	if m.menuBar != nil {
		return voMenuBarKey(b, a, unlock, m, key, typing) // the menu bar VO-M opened (vomenubar.go)
	}
	handled := func(msg string) (bool, *string, error) {
		unlock()
		return true, &msg, nil
	}
	k := parseKey(key)
	mods := k.ctrl || k.alt || k.meta || k.cmd || k.nvda || k.vo || k.fn
	switch {
	case !mods && !k.shift && (k.base == "ArrowDown" || k.base == "ArrowUp"):
		dir := 1
		if k.base == "ArrowUp" {
			dir = -1
		}
		i := chromeMenuStep(m, dir)
		if i == m.sel {
			return handled("Chrome's context menu has no other enabled item: the selection stayed, and VoiceOver said nothing.")
		}
		m.sel = i
		sayVO(a, voChromeMenuItemSpeech(m)...)
		return handled(fmt.Sprintf("Chrome's context menu: moved to %q.", m.items[i].mac))
	case !mods && !k.shift && k.base == "Escape":
		a.vo.chromeMenu = nil
		return handled("Escape: Chrome closed its context menu, and focus went back where it was in the page; VoiceOver said nothing more.")
	case !mods && !k.shift && (k.base == "Enter" || k.base == "NumpadEnter" || k.base == "Space"):
		report := func(msg string) (*string, error) { return &msg, nil }
		res, err := chooseChromeMenuItem(b, a, unlock, m, m.sel, report)
		return true, res, err
	case !mods && singleChar(k):
		// Type-select, as an NSMenu's is: letters typed close together
		// (within a second, or in one type action) build a prefix, and
		// the first enabled item starting with it is selected, searching
		// from the top of the menu. Low confidence: AppKit's exact timing.
		now := time.Now()
		if typing == typingFresh || typing == typingTimed && now.Sub(m.typedAt) > time.Second {
			m.typed = ""
		}
		m.typedAt = now
		m.typed += strings.ToLower(k.base)
		n := len(m.items)
		for j := 0; j < n; j++ {
			if !m.enabled[j] || !strings.HasPrefix(strings.ToLower(m.items[j].mac), m.typed) {
				continue
			}
			if j == m.sel {
				return handled(fmt.Sprintf("Chrome's context menu: %q is the selected item and starts with %q: VoiceOver said nothing.", m.items[j].mac, m.typed))
			}
			m.sel = j
			sayVO(a, voChromeMenuItemSpeech(m)...)
			return handled(fmt.Sprintf("Chrome's context menu: selected %q, the first item starting with %q.", m.items[j].mac, m.typed))
		}
		return handled(fmt.Sprintf("Chrome's context menu: no enabled item starts with %q, so the selection stayed and VoiceOver said nothing.", m.typed))
	}
	return handled("Chrome's context menu is open: that key does nothing there, and it reached neither NVDA nor the page (Escape closes the menu).")
}

// typeIntoVOChromeMenu types text into the Mac's context menu key by key
// (a newline is Return, a space Space), and returns the text left when it
// closed ("" for none) and what to report back.
func typeIntoVOChromeMenu(b *Browser, text string) (string, *string, error) {
	var last, moved *string
	sel := voChromeMenuSel(b)
	for i, r := range text {
		if !voChromeMenuOpen(b) {
			return text[i:], last, nil
		}
		ch := string(r)
		switch r {
		case '\n':
			ch = "Enter"
		case ' ':
			ch = "Space"
		}
		ok, result, err := voChromeMenuKey(b, ch, typingOf(i))
		if err != nil {
			return "", nil, err
		}
		if !ok {
			return text[i:], last, nil // the menu closed with VoiceOver, or its page
		}
		last = result
		if now := voChromeMenuSel(b); now != sel {
			sel, moved = now, result
		}
		processAnnouncements(b.announcer)
	}
	// A later key that left the selection where it was (typing "op" selects
	// on the "o") doesn't hide the step that moved it, while the menu is open.
	if moved != nil && voChromeMenuOpen(b) {
		last = moved
	}
	return "", last, nil
}

// voChromeMenuSel is the selected item of the Mac's context menu (-1 for none).
func voChromeMenuSel(b *Browser) int {
	a := b.announcer
	if a == nil {
		return -1
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.vo == nil || a.vo.chromeMenu == nil {
		return -1
	}
	return a.vo.chromeMenu.sel
}

// --- NVDA's keys in Chrome's UI ---

// chromeUINVDAKey is NVDA's handling of key k while focus is in Chrome's own
// UI (where: "Chrome's address bar" …; target: "the field", "the menu"),
// with a.mu held: decided is false for a key NVDA handles there as anywhere
// (its global commands that don't look at the page, input help, one-key
// pass-through, its settings dialogs, NVDA+T; the review cursor and object
// navigation, which nvdaKey runs before, see winreview.go); otherwise handled
// and msg are nvdaKey's answer: NVDA's report commands report through report,
// NVDA+Space finds no browse mode document, NVDA's other commands aren't
// simulated there, an NVDA key with no command loses its NVDA key, and any
// other key goes on to Chrome's UI (focus mode: no browse mode command, no
// quick navigation).
func chromeUINVDAKey(k key, where, target string, report func(reportCommand) string) (decided, handled bool, msg *string) {
	say := func(s string) (bool, bool, *string) { return true, true, &s }
	if _, settings := settingsPanelKey(k); settings || jsDialogGlobal(k) {
		return false, false, nil
	}
	if k.nvda && !k.shift && !k.ctrl && !k.alt && !k.meta {
		switch k.base {
		case "1", "F2":
			return false, false, nil
		case "Space":
			return say(fmt.Sprintf("NVDA found no browse mode document: focus is in %s, outside the page, so NVDA+Space did nothing, and the key didn't reach %s.", where, target))
		}
	}
	if gestureID(k) == gestureID(parseKey("NVDA+control+s")) {
		return false, false, nil
	}
	notSimulated := fmt.Sprintf("%s has focus: that NVDA command isn't simulated there. Nothing happened, and the key didn't reach %s.", where, target)
	switch cmd := reportCommandOf(k); cmd {
	case reportNone:
	case reportTitle:
		return false, false, nil // the window's title, the page's as in the document
	case reportLine, reportSelection, reportFocus, reportClipboard:
		return say(report(cmd))
	default:
		return say(notSimulated)
	}
	numpad := strings.HasPrefix(strings.ToLower(k.base), "numpad") && !k.numLock
	if (k.nvda || numpad) && nvdaBinds(k, false) {
		return say(notSimulated)
	}
	if k.nvda {
		s := nvdaUnbound
		return true, false, &s
	}
	return true, false, nil
}

// chromeUIKeyNVDA is chromeUINVDAKey for Chrome's context menu or app menu
// (open over the find bar, the address bar or the toolbar, it has focus), or
// else its find bar, with a.mu held.
func chromeUIKeyNVDA(a *announcer, st *nvdaState, k key, repeats int) (decided, handled bool, msg *string) {
	if fb := st.findBar; fb != nil && st.chromeMenu == nil {
		return chromeUINVDAKey(k, "Chrome's find bar", "the field", func(cmd reportCommand) string {
			return jsDialogReport(a, fb.field, cmd, repeats)
		})
	}
	m := st.chromeMenu
	what := "Chrome's " + menuNoun(m)
	return chromeUINVDAKey(k, what, "the menu", func(cmd reportCommand) string {
		if modeOf(st) == action.NVDAModeSleep {
			return "NVDA is asleep: it reported nothing, and " + what + " is still open."
		}
		if cmd == reportClipboard {
			onDemand(st, func() { reportClipboardText(a, repeats) })
			return "NVDA reported this in " + what + "; nothing changed, and the key didn't reach the page."
		}
		return nvdaWindowReport(a, nvdaWindow{what: what, fe: chromeMenuElement(m)}, cmd, repeats)
	})
}

// sayChromeUIAgain says the context menu's or app menu's item, or else the
// find bar, as focus comes back to it from one of NVDA's own windows or a
// menu that closed (returnToDocument).
func sayChromeUIAgain(a *announcer, st *nvdaState) {
	if st.chromeMenu != nil {
		sayChromeMenuItem(a, st.chromeMenu, nil)
		return
	}
	st.findBar.field.last = nil
	sayJSDialogControl(a, st.findBar.field)
}

// --- The toolbar and its app menu button ---

// toolbarCtl is one of the controls of Chrome's toolbar, in its order.
type toolbarCtl int

const (
	tbBack toolbarCtl = iota
	tbForward
	tbReload
	tbLocation // the address bar (omnibox.go)
	tbDownloads
	tbAppMenu
)

// chromeToolbar is Chrome's toolbar while it has pane focus (in nvdaState):
// the focused control (tbLocation while the address bar, focused from it,
// has focus), whether Back and Forward are enabled (the tab's history as
// focus came in), and the button NVDA spoke last.
type chromeToolbar struct {
	focus         toolbarCtl
	back, forward bool
	last          *preset.FocusedElement
}

// toolbarFocused reports whether one of the toolbar's buttons has focus
// (not the address bar, nor a menu opened from it).
func toolbarFocused(st *nvdaState) bool {
	return st != nil && st.toolbar != nil && st.omnibox == nil && st.chromeMenu == nil
}

// toolbarCtls are the toolbar's controls in order: the Downloads button
// once the session has downloaded (downloads.go).
func toolbarCtls(st *nvdaState) []toolbarCtl {
	ctls := []toolbarCtl{tbBack, tbForward, tbReload, tbLocation}
	if downloadsButton(st) != nil {
		ctls = append(ctls, tbDownloads)
	}
	return append(ctls, tbAppMenu)
}

// toolbarEnabled reports whether c is enabled, so focus reaches it: Back and
// Forward only with a page to go to.
func toolbarEnabled(tb *chromeToolbar, c toolbarCtl) bool {
	switch c {
	case tbBack:
		return tb.back
	case tbForward:
		return tb.forward
	}
	return true
}

// toolbarElement is button c (not the address bar) as NVDA sees it: its
// name, role, states and description (its tooltip; Back's and Forward's own,
// IDS_ACCDESCRIPTION_*). The app menu button is a menu button with a menu
// popup (see the file comment).
func toolbarElement(st *nvdaState, tb *chromeToolbar, c toolbarCtl) *preset.FocusedElement {
	w := chromeUIWords
	var name, tip string
	fe := &preset.FocusedElement{Role: strPtr("button"), NodeID: toolbarNodeAt + int(c)}
	switch c {
	case tbBack:
		name, tip = w.back, w.backDesc
		fe.Disabled = !tb.back
	case tbForward:
		name, tip = w.forward, w.forwardDesc
		fe.Disabled = !tb.forward
	case tbReload:
		name, tip = w.reload, w.reloadTip
	case tbDownloads:
		if d := downloadsButton(st); d != nil {
			d.NodeID = fe.NodeID
			return d
		}
	case tbAppMenu:
		name, tip = w.appMenu, w.appMenuTip
		fe.HasPopup = strPtr("menu")
	case tbLocation:
		name = omniboxName
	}
	fe.Name = &name
	if tip != "" {
		fe.Description = &tip
	}
	return fe
}

// toolbarCtlName names c for a result.
func toolbarCtlName(st *nvdaState, tb *chromeToolbar, c toolbarCtl) string {
	return fmt.Sprintf("%q", derefString(toolbarElement(st, tb, c).Name))
}

// toolbarStep is the enabled control from tb's focused one by dir (+1, -1),
// wrapping, as AccessiblePaneView's focus search goes round the pane.
func toolbarStep(st *nvdaState, tb *chromeToolbar, dir int) toolbarCtl {
	ctls := toolbarCtls(st)
	i := max(0, slices.Index(ctls, tb.focus))
	n := len(ctls)
	for range n {
		i = (i + dir + n) % n
		if toolbarEnabled(tb, ctls[i]) {
			return ctls[i]
		}
	}
	return tb.focus
}

// toolbarEdge is the toolbar's first (or with last, its last) enabled
// control.
func toolbarEdge(st *nvdaState, tb *chromeToolbar, last bool) toolbarCtl {
	ctls := toolbarCtls(st)
	if last {
		slices.Reverse(ctls)
	}
	for _, c := range ctls {
		if toolbarEnabled(tb, c) {
			return c
		}
	}
	return tb.focus
}

// sayToolbar says tb's focused button as NVDA speaks a focus change from the
// control it spoke last (asleep, nothing). VoiceOver hears nothing (see the
// file comment).
func sayToolbar(a *announcer, tb *chromeToolbar) {
	cur := toolbarElement(a.nvda, tb, tb.focus)
	defer func() { tb.last = cur }()
	if modeOf(a.nvda) == action.NVDAModeSleep {
		return
	}
	sayNVDA(a, preset.AnnounceNVDA(localeOf(a), settingsOf(a), cur, tb.last)...)
}

// sayToolbarAgain says the focused button as focus comes back to it, from
// the app menu or one of NVDA's own windows (returnToDocument).
func sayToolbarAgain(a *announcer, tb *chromeToolbar) {
	tb.last = nil
	sayToolbar(a, tb)
}

// toolbarKeysHelp is what a result says of the toolbar's keys.
const toolbarKeysHelp = "Keys go to the toolbar: ArrowLeft / ArrowRight and Tab / Shift+Tab move between its controls (Back, Forward, Reload, the address bar, Downloads once there are downloads, Chrome), Home / End to the first / last, Enter or Space presses a button (ArrowDown on Chrome opens its app menu too), Escape gives focus back to the page."

// toolbarCommand runs F10 or Alt alone (IDC_FOCUS_MENU_BAR: the app menu
// button) or Shift+Alt+T (IDC_FOCUS_TOOLBAR: the first enabled control),
// and says what happened. Focus leaves the address bar, the find bar or a
// menu silently; with the toolbar focused already, it moves inside it.
func toolbarCommand(b *Browser, c browserKeyCmd) string {
	key := "F10 or Alt"
	if c.cmd == cmdFocusToolbar {
		key = "Shift+Alt+T"
	}
	if !toolbarFocused(b.nvda) {
		back, forward := false, false
		if index, count, err := historyPosition(b.active); err == nil {
			back, forward = index > 0, index < count-1
		}
		leaveOmnibox(b, false) // and Chrome's other UI (closeChromeUI)
		a, unlock := omniboxLock(b)
		defer unlock()
		st := a.nvda
		tb := &chromeToolbar{back: back, forward: forward, focus: tbAppMenu}
		if c.cmd == cmdFocusToolbar {
			tb.focus = toolbarEdge(st, tb, false)
		}
		st.toolbar = tb
		st.typedWord = nil // focus moved: the word being typed is forgotten
		st.math = nil
		if tb.focus == tbLocation {
			return focusToolbarLocation(a, b, tb, key)
		}
		sayToolbar(a, tb)
		return fmt.Sprintf("Chrome focused %s in its toolbar (%s). %s", toolbarCtlName(st, tb, tb.focus), key, toolbarKeysHelp)
	}
	a, unlock := omniboxLock(b)
	defer unlock()
	st := a.nvda
	tb := st.toolbar
	to := tbAppMenu
	if c.cmd == cmdFocusToolbar {
		to = toolbarEdge(st, tb, false)
	}
	return toolbarMoveLocked(a, b, tb, to, key)
}

// toolbarMoveLocked moves the toolbar's focus to c (key the key that did),
// with a.mu held, and says what happened.
func toolbarMoveLocked(a *announcer, b *Browser, tb *chromeToolbar, c toolbarCtl, key string) string {
	st := a.nvda
	if c == tb.focus && st.omnibox == nil {
		return fmt.Sprintf("Chrome's toolbar: %s already has focus (%s), so nothing happened.", toolbarCtlName(st, tb, c), key)
	}
	if c == tbLocation {
		return focusToolbarLocation(a, b, tb, key)
	}
	if ob := st.omnibox; ob != nil {
		// Out of the address bar, back to the toolbar's buttons.
		tb.last = jsDialogElement(ob.field)
		st.omnibox = nil
		st.typedWord = nil
	}
	tb.focus = c
	sayToolbar(a, tb)
	return fmt.Sprintf("Chrome's toolbar: focus moved to %s (%s).", toolbarCtlName(st, tb, c), key)
}

// focusToolbarLocation focuses the address bar from the toolbar (key), with
// a.mu held, all of it selected as Control+L has it, which NVDA alone says
// (VoiceOver hears nothing of the toolbar: see the file comment); Tab and
// Shift+Tab go on from it to the toolbar's buttons.
func focusToolbarLocation(a *announcer, b *Browser, tb *chromeToolbar, key string) string {
	st := a.nvda
	text := omniboxText(b.active.URL())
	jd := &jsDialog{kind: omniboxKind, text: []rune(text), focus: jsField}
	jsSelectAll(jd, true)
	st.omnibox = &omnibox{field: jd, url: text}
	tb.focus, tb.last = tbLocation, nil
	st.typedWord = nil
	sayJSDialogControl(a, jd)
	shows := "empty (the New Tab page)"
	if text != "" {
		shows = fmt.Sprintf("holding %s, all selected", text)
	}
	return fmt.Sprintf("Chrome's toolbar: focus moved to its address bar (%q, %s; %s): type an address and press Enter to go there; Tab and Shift+Tab go on to the toolbar's buttons, Escape restores the page's address, and Escape again goes back to the page.", omniboxName, shows, key)
}

// leaveToolbarToPage takes focus from the toolbar back to the page
// (Escape), with a.mu held: NVDA speaks focus returning to the page's
// document (returnToDocument).
func leaveToolbarToPage(a *announcer) {
	st := a.nvda
	st.toolbar = nil
	st.typedWord = nil
	voLeaveWindow(a) // VoiceOver's cursor follows focus back into the page (vowindow.go)
	if a.cdp == nil || modeOf(st) == action.NVDAModeSleep {
		return
	}
	processFromForeground(a)
	if buf, err := vbufFor(a); err == nil {
		returnToDocument(a, buf)
	}
}

// toolbarKey handles key (echoKey as NVDA echoes it), which NVDA let
// through (result, nil for nothing to say), with focus on one of the
// toolbar's buttons, and says what happened. Chrome's other keys work there
// as from its other UI, the page never getting them.
func toolbarKey(b *Browser, key, echoKey string, result *string) (*string, error) {
	report := func(msg string) (*string, error) {
		if result != nil {
			msg = *result + " " + msg
		}
		return &msg, nil
	}
	a, unlock := omniboxLock(b)
	st := a.nvda
	if !toolbarFocused(st) {
		unlock()
		return report("Chrome's toolbar no longer has focus: the key did nothing.")
	}
	tb := st.toolbar
	k := numLockKey(st, parseKey(echoKey))
	bare := !k.ctrl && !k.alt && !k.nvda && !k.meta && !k.vo && !k.cmd
	moveTo := func(c toolbarCtl) (*string, error) {
		msg := toolbarMoveLocked(a, b, tb, c, echoKey)
		unlock()
		return report(msg)
	}
	switch {
	case bare && k.base == "Tab":
		if k.shift {
			return moveTo(toolbarStep(st, tb, -1))
		}
		return moveTo(toolbarStep(st, tb, 1))
	case bare && !k.shift && k.base == "ArrowRight":
		return moveTo(toolbarStep(st, tb, 1))
	case bare && !k.shift && k.base == "ArrowLeft":
		return moveTo(toolbarStep(st, tb, -1))
	case bare && !k.shift && k.base == "Home":
		return moveTo(toolbarEdge(st, tb, false))
	case bare && !k.shift && k.base == "End":
		return moveTo(toolbarEdge(st, tb, true))
	case bare && !k.shift && k.base == "Escape":
		leaveToolbarToPage(a)
		unlock()
		return report(fmt.Sprintf("Escape: Chrome gave focus back to the page, %s.", pageName(b.active)))
	case bare && !k.shift && (k.base == "Enter" || k.base == "NumpadEnter" || k.base == "Space" ||
		tb.focus == tbAppMenu && (k.base == "ArrowDown" || k.base == "ArrowUp")):
		return pressToolbarButton(b, a, unlock, tb, echoKey, report)
	}
	unlock()
	if c, ok := browserKey(key); ok {
		// The page doesn't get it: focus is in Chrome's own UI.
		return pressBrowserKey(b, c, key, echoKey, result)
	}
	return report("Chrome's toolbar has focus: that key does nothing there, and it didn't reach the page.")
}

// pressToolbarButton presses tb's focused button (key), with a.mu held
// (unlock releasing it).
func pressToolbarButton(b *Browser, a *announcer, unlock func(), tb *chromeToolbar, key string, report func(string) (*string, error)) (*string, error) {
	name := toolbarCtlName(a.nvda, tb, tb.focus)
	switch tb.focus {
	case tbAppMenu:
		unlock()
		msg, err := openAppMenu(b, key+" on the Chrome button")
		if err != nil {
			return nil, err
		}
		return report(msg)
	case tbDownloads:
		unlock()
		return report(fmt.Sprintf("Pressing %s (Chrome's full download bubble) isn't simulated: nothing happened, and the button still has focus.", name))
	}
	cmd := map[toolbarCtl]browserCommand{tbBack: cmdBack, tbForward: cmdForward, tbReload: cmdReload}[tb.focus]
	unlock()
	// The page loads anew, focus going to it (the simulation doesn't keep
	// it on the button): the load is heard.
	msg, err := runBrowserCommand(b, browserKeyCmd{cmd: cmd})
	if err != nil {
		return nil, err
	}
	return report(fmt.Sprintf("Chrome's toolbar: pressed %s. %s", name, msg))
}

// toolbarNVDAKey is chromeUINVDAKey for the toolbar, with a.mu held: NVDA's
// report commands report the focused button.
func toolbarNVDAKey(a *announcer, st *nvdaState, k key, repeats int) (decided, handled bool, msg *string) {
	const what = "Chrome's toolbar"
	return chromeUINVDAKey(k, what, "the toolbar", func(cmd reportCommand) string {
		if modeOf(st) == action.NVDAModeSleep {
			return "NVDA is asleep: it reported nothing, and " + what + " still has focus."
		}
		if cmd == reportClipboard {
			onDemand(st, func() { reportClipboardText(a, repeats) })
			return "NVDA reported this in " + what + "; nothing changed, and the key didn't reach the page."
		}
		return nvdaWindowReport(a, nvdaWindow{what: what, fe: toolbarElement(st, st.toolbar, st.toolbar.focus)}, cmd, repeats)
	})
}

// openAppMenu opens Chrome's app menu (key: Alt+F, Alt+E, or the Chrome
// button pressed), focus entering it on its first item, which NVDA says
// (focusEntered cancelling its speech, as for the context menu); focus goes
// back where it was as it closes. It says what happened.
func openAppMenu(b *Browser, key string) (string, error) {
	a, unlock := omniboxLock(b)
	defer unlock()
	st := a.nvda
	if st.chromeMenu != nil {
		return fmt.Sprintf("Chrome's %s is already open: nothing happened.", menuNoun(st.chromeMenu)), nil
	}
	back := menuBackTo(st)
	m := &chromeMenu{kind: ctxApp, items: appMenuItems, enabled: make([]bool, len(appMenuItems))}
	for i := range m.enabled {
		m.enabled[i] = true
	}
	st.chromeMenu = m
	st.typedWord = nil
	st.math = nil
	sayChromeMenuItem(a, m, nil)
	name, _ := chromeMenuItemName(m.items[m.sel])
	return fmt.Sprintf("Chrome opened its app menu (%q, %s), on %q. Keys go to it: Up and Down arrow move between its items, Home and End to the first and last, an item's underlined letter or Enter chooses it, ArrowRight opens History's submenu, Escape closes it, focus going back %s.", chromeUIWords.appMenuTip, key, name, back), nil
}

// vkTyping is how a letter in the Mac's context menu relates to the
// type-select prefix: by timing (a key pressed alone), the first of a type
// action (a new prefix), or following another of it (the prefix goes on).
type vkTyping int

const (
	typingTimed vkTyping = iota
	typingFresh
	typingCont
)

func typingOf(i int) vkTyping {
	if i == 0 {
		return typingFresh
	}
	return typingCont
}
