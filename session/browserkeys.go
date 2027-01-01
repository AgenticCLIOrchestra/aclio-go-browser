package session

import (
	"encoding/json"
	"fmt"
	"runtime"
	"slices"
	"strings"

	"github.com/mxschmitt/playwright-go"
)

// Chrome's own keys on Windows: back and forward, reload, the tab keys, and
// the keys that move focus out of the page or open a tab: Control+L, Alt+D
// and F6 / Shift+F6 (its address bar, see omnibox.go), Control+T (a new
// tab), Control+Shift+T (the last closed tab again) and Alt+Home (the home
// page); Control+N and Control+Shift+N (a new window) aren't simulated; and
// the keys that open Chrome's find bar (Control+F, F3, Control+G and their
// Shift forms) and its context menu (the Applications key, Shift+F10), see
// chromeui.go; and the keys that reach its toolbar and its app menu: Alt
// pressed and released alone and F10 (IDC_FOCUS_MENU_BAR: the app menu
// button, "Chrome"), Alt+F and Alt+E (IDC_SHOW_APP_MENU: the "Customize and
// control Google Chrome" menu) and Shift+Alt+T (IDC_FOCUS_TOOLBAR: the
// toolbar's first button), see chromeui.go; and Control+P (IDC_PRINT: its
// print preview, see printpreview.go). These are Windows keys: Option+
// is the Mac's Option, never one of them (Option+F types "ƒ" as before), and
// on a Mac Chrome has a menu bar instead, which VoiceOver reaches with VO+M
// (vomenubar.go); VoiceOver hears nothing of the toolbar or the app menu.
// NVDA binds none of them, in any mode (nvdaGlobalCommandDocs,
// nvdaBrowseCommandDocs), so they go through it to Chrome, which performs
// them itself (chrome/browser/ui/accelerator_table.cc's kAcceleratorMap).
// Playwright's keyboard sends key events to the renderer over CDP, where no
// browser accelerator fires, so press performs them here, after NVDA
// declined the key (input help, NVDA's own windows, JavaScript dialogs and
// sleep mode keep their precedence). What the user then hears is NVDA's
// response to the new document or tab: the page load (pageload.go) for
// back, forward and reload, the tab switch for the tab keys (switchTab,
// closeTab), as for goTo, a link and tabSwitch / tabClose.
//
// Chrome sends a key that isn't reserved to the page first, and performs
// its command only when the page's keydown didn't call preventDefault;
// reserved keys never reach the page (BrowserCommandController::
// IsReservedCommandOrKey, accelerator_table.cc's kReservedCommandIds:
// IDC_CLOSE_TAB (Control+W, Control+F4), IDC_SELECT_NEXT_TAB, IDC_SELECT_PREVIOUS_TAB,
// IDC_CYCLE_TO_NEXT_TAB, IDC_CYCLE_TO_PREV_TAB, IDC_NEW_TAB, IDC_RESTORE_TAB,
// IDC_NEW_WINDOW and IDC_NEW_INCOGNITO_WINDOW among them; not IDC_BACK,
// IDC_FORWARD, IDC_RELOAD, IDC_RELOAD_BYPASSING_CACHE, IDC_SELECT_TAB_0 …
// 7, IDC_SELECT_LAST_TAB, IDC_FOCUS_LOCATION, IDC_FOCUS_NEXT_PANE,
// IDC_FOCUS_PREVIOUS_PANE, IDC_HOME, IDC_FIND, IDC_FIND_NEXT,
// IDC_FIND_PREVIOUS, IDC_FOCUS_MENU_BAR, IDC_SHOW_APP_MENU or
// IDC_FOCUS_TOOLBAR). The chromium reference doesn't hold
// accelerator_table.cc, so the address bar, new tab, home, find, toolbar and
// app menu keys are Chrome's documented Windows shortcuts (medium
// confidence), their keydown going to the page first as the others' does. The context
// menu keys are no accelerators: the page gets them, and Chromium's renderer
// fires its contextmenu event, which Chrome's menu waits on. With focus in
// the address bar or the find bar the page sees no key at all.
//
// Chrome's Mac keys are here too, for the VoiceOver user (VoiceOver runs on
// macOS, with Chrome's Mac keys): Command+[ / Command+] (back / forward),
// Command+R (reload), Command+Shift+R (reload ignoring the cache) and
// Command+W (close the tab), from chrome/browser/ui/cocoa/
// accelerators_cocoa.mm; Command+Shift+] / Command+Shift+[ and
// Command+Option+ArrowRight / ArrowLeft (next / previous tab), Command+1 …
// 8 and the keypad's (that tab), Command+9 (the last tab) and
// Command+Shift+Option+A (IDC_FOCUS_INACTIVE_POPUP_FOR_ACCESSIBILITY: the
// download bubble open without focus takes it, after the page has had the
// key and not cancelled it, see downloads.go), from
// global_keyboard_shortcuts_mac.mm's GetShortcutsNotPresentInMainMenu;
// Command+L (the address bar, as Control+L: omnibox.go), Command+T (a new
// tab, reserved as Control+T is), Command+Shift+T (the tab closed last again,
// reserved as Control+Shift+T is), Command+F (the find bar, as Control+F)
// and Command+G / Command+Shift+G (its next / previous match, as F3 /
// Shift+F3: chromeui.go), Command+P (the print preview, as Control+P:
// printpreview.go), Chrome's documented Mac shortcuts
// (support.google.com/chrome/answer/157179), which the page may cancel as
// it may their Windows keys (not Command+T or Command+Shift+T); and
// Command+ArrowLeft / ArrowRight (back / forward), its delayed shortcuts,
// which web content handles first: in a text field they stay the page's
// caret move, made as macOS makes it on every host (maceditkeys.go).
// Option+ArrowLeft / ArrowRight (written Option+ or Opt+) are no
// browser keys: in a text field they move by word (maceditkeys.go), while
// Alt+ArrowLeft / ArrowRight stay Chrome's Windows back / forward. Control+Tab, Control+Shift+Tab and Control+PageDown / PageUp
// are the same keys on both. Chrome's interface is English here, never
// right to left, so back and forward aren't swapped (as base::i18n::IsRTL
// would). VoiceOver binds none of these keys (its own need VO), so they
// reach Chrome; what VoiceOver keeps comes first (voiceOverKey): every VO
// key, its Command key's Command+letter while fast searching is on (the
// other Command key reaches Chrome), and all keys while its
// Find field, rotor or other windows have them. NVDA binds none either, and
// with either screen reader what is heard is the load, the tab switch or
// the focus in Chrome's address bar or find bar that follows (VoiceOver
// hears those two fields as macOS hands it Chrome's views Textfields: see
// omnibox.go and chromeui.go).

// browserCommand is one of Chrome's commands a browser key runs.
type browserCommand int

const (
	cmdBack               browserCommand = iota + 1 // IDC_BACK
	cmdForward                                      // IDC_FORWARD
	cmdReload                                       // IDC_RELOAD
	cmdReloadIgnoreCache                            // IDC_RELOAD_BYPASSING_CACHE
	cmdNextTab                                      // IDC_CYCLE_TO_NEXT_TAB, IDC_SELECT_NEXT_TAB
	cmdPrevTab                                      // IDC_CYCLE_TO_PREV_TAB, IDC_SELECT_PREVIOUS_TAB
	cmdSelectTab                                    // IDC_SELECT_TAB_0 … 7
	cmdLastTab                                      // IDC_SELECT_LAST_TAB
	cmdCloseTab                                     // IDC_CLOSE_TAB
	cmdFocusLocation                                // IDC_FOCUS_LOCATION
	cmdNextPane                                     // IDC_FOCUS_NEXT_PANE
	cmdPrevPane                                     // IDC_FOCUS_PREVIOUS_PANE
	cmdNewTab                                       // IDC_NEW_TAB
	cmdRestoreTab                                   // IDC_RESTORE_TAB
	cmdHome                                         // IDC_HOME
	cmdNewWindow                                    // IDC_NEW_WINDOW
	cmdNewIncognito                                 // IDC_NEW_INCOGNITO_WINDOW
	cmdFind                                         // IDC_FIND
	cmdFindNext                                     // IDC_FIND_NEXT
	cmdFindPrev                                     // IDC_FIND_PREVIOUS
	cmdContextMenu                                  // the context menu key: the page's contextmenu event, then Chrome's menu
	cmdFocusMenuBar                                 // IDC_FOCUS_MENU_BAR: Alt alone, F10 (the app menu button)
	cmdShowAppMenu                                  // IDC_SHOW_APP_MENU: Alt+F, Alt+E
	cmdFocusToolbar                                 // IDC_FOCUS_TOOLBAR: Shift+Alt+T
	cmdFocusInactivePopup                           // IDC_FOCUS_INACTIVE_POPUP_FOR_ACCESSIBILITY: the Mac's Command+Shift+Option+A
	cmdCloseWindow                                  // Alt+F4: Windows closes Chrome's window (WM_CLOSE), not simulated
	cmdPrint                                        // IDC_PRINT: Control+P, the Mac's Command+P, Chrome's print preview (printpreview.go)
)

// browserKeyCmd is what a browser key does: its command, and for
// cmdSelectTab the tab's number (1-8).
type browserKeyCmd struct {
	cmd browserCommand
	tab int
	// delayed: a Mac shortcut web content handles first (Command+ArrowLeft
	// / ArrowRight, GetDelayedShortcutsNotPresentInMainMenu), so in an
	// editable element it stays the page's caret move.
	delayed bool
	// wordMove: Alt+ArrowLeft / ArrowRight, which a Mac host's editing key
	// bindings take as word moves in an editable element.
	wordMove bool
	// mac: pressed with Command (set by pressBrowserKey), so results name
	// the Mac keys.
	mac bool
}

// reserved reports whether Chrome keeps the key from the page, so its
// keydown can't cancel it (kReservedCommandIds).
func (c browserKeyCmd) reserved() bool {
	switch c.cmd {
	case cmdNextTab, cmdPrevTab, cmdCloseTab, cmdNewTab, cmdRestoreTab, cmdNewWindow, cmdNewIncognito, cmdCloseWindow:
		return true
	}
	return false
}

// browserKey recognises s as one of Chrome's keys press performs:
// Alt+ArrowLeft / Alt+ArrowRight (back / forward), F5 and Control+R
// (reload), Control+F5 and Control+Shift+R (reload ignoring the cache),
// Control+Tab / Control+PageDown and Control+Shift+Tab / Control+PageUp
// (next / previous tab), Control+1 … 8 (that tab), Control+9 (the last
// tab) and Control+W or Control+F4 (close the tab); also Shift+F5 (reload
// ignoring the cache); Control+L and Alt+D (focus the address bar), F6 and
// Shift+F6 (the next / previous pane: the address bar or the page),
// Control+T (a new tab), Control+Shift+T (reopen the last closed tab),
// Alt+Home (the home page), Control+N and Control+Shift+N (a new window, an
// Incognito one); Control+P (the print preview); Control+F (the find bar),
// F3 and Control+G (its next match), Shift+F3 and Control+Shift+G (its
// previous match), the Applications key (Shift too) and Shift+F10 (the
// context menu); Alt pressed alone and F10 (the app menu button), Alt+F and
// Alt+E (the app menu) and Shift+Alt+T (the toolbar), Windows' keys (see the
// file comment);
// and Alt+F4, Windows' close key, which would close Chrome's window: that
// isn't simulated, and the page never gets the key (reserved: Windows
// takes it as WM_CLOSE, while NVDA's and Chrome's dialogs close on it
// as on Escape, see key.altF4).
// Control+Numpad1 … 9 aren't here: with Num Lock off (as the session
// starts) the numpad sends End, arrow keys and so on, which Chrome doesn't
// bind, and with it on numLockPress already turns them into Control+1 … 9.
// The Mac's Command keys (Meta, or Command / Cmd) are macBrowserKey's.
func browserKey(s string) (browserKeyCmd, bool) {
	k := parseKey(s)
	if k.nvda || k.vo || k.fn || k.numLock {
		return browserKeyCmd{}, false
	}
	if k.meta || k.cmd {
		return macBrowserKey(k)
	}
	if k.option {
		// The Mac's Option key, Alt's physical key: Chrome's Mac keys don't
		// use it without Command, and Option+ArrowLeft / ArrowRight move by
		// word in an editable element (maceditkeys.go), never back or forward.
		return browserKeyCmd{}, false
	}
	base := strings.ToLower(k.base)
	switch {
	case k.alt && !k.ctrl && !k.shift:
		switch base {
		case "arrowleft":
			return browserKeyCmd{cmd: cmdBack, wordMove: true}, true
		case "arrowright":
			return browserKeyCmd{cmd: cmdForward, wordMove: true}, true
		case "d", "keyd":
			return browserKeyCmd{cmd: cmdFocusLocation}, true
		case "home":
			return browserKeyCmd{cmd: cmdHome}, true
		case "f", "keyf", "e", "keye":
			return browserKeyCmd{cmd: cmdShowAppMenu}, true
		case "f4":
			if k.altF4() {
				return browserKeyCmd{cmd: cmdCloseWindow}, true
			}
		}
	case k.alt:
		if k.shift && !k.ctrl && (base == "t" || base == "keyt") {
			return browserKeyCmd{cmd: cmdFocusToolbar}, true
		}
	case !k.ctrl && !k.shift:
		switch base {
		case "alt", "f10": // Alt pressed and released alone (parseKey's base "Alt"), F10
			return browserKeyCmd{cmd: cmdFocusMenuBar}, true
		case "f5":
			return browserKeyCmd{cmd: cmdReload}, true
		case "f6":
			return browserKeyCmd{cmd: cmdNextPane}, true
		case "f3":
			return browserKeyCmd{cmd: cmdFindNext}, true
		case "contextmenu":
			return browserKeyCmd{cmd: cmdContextMenu}, true
		}
	case !k.ctrl && k.shift:
		switch base {
		case "f5": // Shift+F5
			return browserKeyCmd{cmd: cmdReloadIgnoreCache}, true
		case "f6":
			return browserKeyCmd{cmd: cmdPrevPane}, true
		case "f3":
			return browserKeyCmd{cmd: cmdFindPrev}, true
		case "f10", "contextmenu":
			return browserKeyCmd{cmd: cmdContextMenu}, true
		}
	case k.ctrl && k.shift:
		switch base {
		case "r", "keyr":
			return browserKeyCmd{cmd: cmdReloadIgnoreCache}, true
		case "tab":
			return browserKeyCmd{cmd: cmdPrevTab}, true
		case "t", "keyt":
			return browserKeyCmd{cmd: cmdRestoreTab}, true
		case "n", "keyn":
			return browserKeyCmd{cmd: cmdNewIncognito}, true
		case "g", "keyg":
			return browserKeyCmd{cmd: cmdFindPrev}, true
		}
	case k.ctrl:
		switch base {
		case "r", "keyr":
			return browserKeyCmd{cmd: cmdReload}, true
		case "l", "keyl":
			return browserKeyCmd{cmd: cmdFocusLocation}, true
		case "t", "keyt":
			return browserKeyCmd{cmd: cmdNewTab}, true
		case "n", "keyn":
			return browserKeyCmd{cmd: cmdNewWindow}, true
		case "f", "keyf":
			return browserKeyCmd{cmd: cmdFind}, true
		case "g", "keyg":
			return browserKeyCmd{cmd: cmdFindNext}, true
		case "p", "keyp":
			return browserKeyCmd{cmd: cmdPrint}, true
		case "f5":
			return browserKeyCmd{cmd: cmdReloadIgnoreCache}, true
		case "tab", "pagedown":
			return browserKeyCmd{cmd: cmdNextTab}, true
		case "pageup":
			return browserKeyCmd{cmd: cmdPrevTab}, true
		case "w", "keyw", "f4":
			return browserKeyCmd{cmd: cmdCloseTab}, true
		}
		digit := strings.TrimPrefix(base, "digit")
		if len(digit) == 1 && digit[0] >= '1' && digit[0] <= '9' {
			if digit == "9" {
				return browserKeyCmd{cmd: cmdLastTab}, true
			}
			return browserKeyCmd{cmd: cmdSelectTab, tab: int(digit[0] - '0')}, true
		}
	}
	return browserKeyCmd{}, false
}

// macBrowserKey recognises k, a key with Command (Meta), as one of Chrome's
// Mac keys press performs (see the file comment). Command+A, Command with a
// letter Chrome doesn't bind here, and Command with Control are not.
func macBrowserKey(k key) (browserKeyCmd, bool) {
	if k.ctrl {
		return browserKeyCmd{}, false
	}
	base := strings.ToLower(k.base)
	switch {
	case k.alt && !k.shift:
		switch base {
		case "arrowright":
			return browserKeyCmd{cmd: cmdNextTab}, true
		case "arrowleft":
			return browserKeyCmd{cmd: cmdPrevTab}, true
		}
	case k.alt:
		// Command+Shift+Option+A (GetShortcutsNotPresentInMainMenu, no
		// feature flag): Chrome's download bubble, open without focus, takes
		// focus (downloads.go).
		if base == "a" || base == "keya" {
			return browserKeyCmd{cmd: cmdFocusInactivePopup}, true
		}
	case k.shift:
		switch base {
		case "]", "}", "bracketright":
			return browserKeyCmd{cmd: cmdNextTab}, true
		case "[", "{", "bracketleft":
			return browserKeyCmd{cmd: cmdPrevTab}, true
		case "r", "keyr":
			return browserKeyCmd{cmd: cmdReloadIgnoreCache}, true
		case "g", "keyg":
			return browserKeyCmd{cmd: cmdFindPrev}, true
		case "t", "keyt":
			return browserKeyCmd{cmd: cmdRestoreTab}, true
		}
	default:
		switch base {
		case "[", "bracketleft":
			return browserKeyCmd{cmd: cmdBack}, true
		case "]", "bracketright":
			return browserKeyCmd{cmd: cmdForward}, true
		case "{": // Shift's character: Command+Shift+[
			return browserKeyCmd{cmd: cmdPrevTab}, true
		case "}":
			return browserKeyCmd{cmd: cmdNextTab}, true
		case "arrowleft":
			return browserKeyCmd{cmd: cmdBack, delayed: true}, true
		case "arrowright":
			return browserKeyCmd{cmd: cmdForward, delayed: true}, true
		case "r", "keyr":
			return browserKeyCmd{cmd: cmdReload}, true
		case "w", "keyw":
			return browserKeyCmd{cmd: cmdCloseTab}, true
		case "l", "keyl":
			return browserKeyCmd{cmd: cmdFocusLocation}, true
		case "t", "keyt":
			return browserKeyCmd{cmd: cmdNewTab}, true
		case "f", "keyf":
			return browserKeyCmd{cmd: cmdFind}, true
		case "g", "keyg":
			return browserKeyCmd{cmd: cmdFindNext}, true
		case "p", "keyp":
			return browserKeyCmd{cmd: cmdPrint}, true
		}
		digit := strings.TrimPrefix(strings.TrimPrefix(base, "digit"), "numpad")
		if len(digit) == 1 && digit[0] >= '1' && digit[0] <= '9' {
			if digit == "9" {
				return browserKeyCmd{cmd: cmdLastTab}, true
			}
			return browserKeyCmd{cmd: cmdSelectTab, tab: int(digit[0] - '0')}, true
		}
	}
	return browserKeyCmd{}, false
}

// commandAsMeta is key s with the Mac's Command modifier (Command, Cmd)
// named Meta, the name Playwright knows. The right Command key's names
// (RightCommand, RightCmd, CommandRight, MetaRight, RightMeta) are
// Playwright's MetaRight (code MetaRight, location 2), the left one's
// (LeftCommand, LeftCmd, CommandLeft, LeftMeta) its Meta, the left key;
// MetaLeft stays MetaLeft, a name it knows.
func commandAsMeta(s string) string {
	parts := splitKeyParts(s)
	for i, m := range parts[:len(parts)-1] {
		if side := metaSide(m); side != "" {
			parts[i] = side
		}
	}
	return strings.Join(parts, "+")
}

// metaSide is the Playwright name of modifier m when it is a Command or
// Meta name Playwright doesn't know, "MetaRight" for the right key's
// (RightCommand, RightCmd, CommandRight, RightMeta, MetaRight), "Meta" for
// the bare or left key's (Command, Cmd, LeftCommand, LeftCmd, CommandLeft,
// LeftMeta), "" for any other (Meta and MetaLeft included).
func metaSide(m string) string {
	switch strings.ToLower(m) {
	case "rightcommand", "rightcmd", "commandright", "rightmeta", "metaright":
		return "MetaRight"
	case "command", "cmd", "leftcommand", "leftcmd", "commandleft", "leftmeta":
		return "Meta"
	}
	return ""
}

// pressBrowserKey performs browser key c, pressed as key (echoKey: as NVDA
// echoes it in a field), after NVDA let it through with result (nil for
// nothing to say). A key the page can cancel goes to the page first, and
// Chrome acts only when its keydown wasn't cancelled; with focus in Chrome's
// address bar or find bar the page doesn't see it. The context menu keys are
// pressContextMenuKey's (chromeui.go).
func pressBrowserKey(b *Browser, c browserKeyCmd, key, echoKey string, result *string) (*string, error) {
	if c.cmd == cmdContextMenu {
		return pressContextMenuKey(b, key, echoKey, result)
	}
	report := func(msg string) (*string, error) {
		if result != nil {
			msg = *result + " " + msg
		}
		return &msg, nil
	}
	// Command+ArrowLeft / ArrowRight in Chrome's find bar or address bar: the
	// focused text field takes them first, as its caret move to the line's
	// start or end (Home / End), and Chrome doesn't go back or forward.
	if c.delayed && nativeUIOpen(b.nvda) {
		move := "Home"
		if c.cmd == cmdForward {
			move = "End"
		}
		if findBarFocused(b) {
			return findBarKey(b, move, result)
		}
		if omniboxFocused(b) {
			return omniboxKey(b, move, result)
		}
	}
	if !c.reserved() && !nativeUIOpen(b.nvda) {
		page := b.active
		var kd keydownSeen
		if err := pressInField(b, echoKey, func() error {
			armKeydownWatch(page)
			if err := pressOnPage(page, key); err != nil {
				return err
			}
			kd = keydownResult(page)
			return nil
		}); err != nil {
			return nil, err
		}
		if kd.Prevented {
			return report(fmt.Sprintf("The page cancelled %s (its keydown handler called preventDefault), so Chrome didn't %s.", key, c.verb()))
		}
		// On a Mac host, Chromium's renderer takes Alt+ArrowLeft /
		// ArrowRight in an editable element as a word move (its editing
		// key bindings), which handles the key before Chrome could: it
		// stays the word move it was, as the host's keyboard has it.
		if kd.Editable && runtime.GOOS == "darwin" && c.wordMove {
			return result, nil
		}
		// Chrome's delayed Mac shortcuts (Command+ArrowLeft / ArrowRight)
		// go to web content first, and an editable element takes them as
		// its caret move to the line's start or end (macOS's editing
		// command, sent with the key on every host: maceditkeys.go):
		// Chrome never sees them.
		if kd.Editable && c.delayed {
			return result, nil
		}
	}
	c.mac = parseKey(key).meta
	msg, err := runBrowserCommand(b, c)
	if err != nil {
		return nil, err
	}
	return report(msg)
}

// verb is what Chrome does for c, for a result saying it didn't.
func (c browserKeyCmd) verb() string {
	switch c.cmd {
	case cmdBack:
		return "go back"
	case cmdForward:
		return "go forward"
	case cmdReload:
		return "reload the page"
	case cmdReloadIgnoreCache:
		return "reload the page ignoring its cache"
	case cmdSelectTab:
		return fmt.Sprintf("switch to tab %d", c.tab)
	case cmdLastTab:
		return "switch to the last tab"
	case cmdFocusLocation, cmdNextPane, cmdPrevPane:
		return "focus its address bar"
	case cmdHome:
		return "go to its home page"
	case cmdFind, cmdFindNext, cmdFindPrev:
		return "open its find bar"
	case cmdFocusMenuBar:
		return "focus its app menu button"
	case cmdShowAppMenu:
		return "open its app menu"
	case cmdFocusToolbar:
		return "focus its toolbar"
	case cmdFocusInactivePopup:
		return "focus an inactive bubble"
	case cmdPrint:
		return "open its print preview"
	}
	return "act"
}

// armKeydownWatch notes the next keydown event each of the page's frames
// sees, so keydownResult can tell whether a handler cancelled it: Chrome
// sends the key to the focused frame, which may be any of them. A frame
// mid-navigation just isn't watched.
func armKeydownWatch(page playwright.Page) {
	for _, f := range page.Frames() {
		_, _ = f.Evaluate(armKeydownScript)
	}
}

const armKeydownScript = `() => {
	  if (window.__aclioKeydownWatch) removeEventListener('keydown', window.__aclioKeydownWatch, true);
	  window.__aclioKeydownEvent = null;
	  window.__aclioKeydownWatch = (e) => {
	    const t = e.composedPath()[0];
	    window.__aclioKeydownEvent = { e, editable: !!t && (!!t.isContentEditable || (t.matches && t.matches('input, textarea'))) };
	  };
	  addEventListener('keydown', window.__aclioKeydownWatch, true);
	}`

// keydownSeen is what the page's frames saw of a keydown: whether a
// handler called preventDefault, and whether it went to an editable
// element.
type keydownSeen struct {
	Prevented bool `json:"prevented"`
	Editable  bool `json:"editable"`
}

// keydownResult is what the page saw of the keydown armKeydownWatch
// watched for (nothing, if it didn't see one), and stops watching.
func keydownResult(page playwright.Page) keydownSeen {
	var kd keydownSeen
	for _, f := range page.Frames() {
		v, err := f.Evaluate(keydownResultScript)
		if err != nil {
			continue
		}
		var one keydownSeen
		if raw, err := json.Marshal(v); err == nil {
			_ = json.Unmarshal(raw, &one)
		}
		kd.Prevented = kd.Prevented || one.Prevented
		kd.Editable = kd.Editable || one.Editable
	}
	return kd
}

const keydownResultScript = `() => {
	  const seen = window.__aclioKeydownEvent;
	  if (window.__aclioKeydownWatch) removeEventListener('keydown', window.__aclioKeydownWatch, true);
	  delete window.__aclioKeydownWatch;
	  delete window.__aclioKeydownEvent;
	  return { prevented: !!(seen && seen.e.defaultPrevented), editable: !!(seen && seen.editable) };
	}`

// runBrowserCommand runs Chrome's command c on b and says what happened.
func runBrowserCommand(b *Browser, c browserKeyCmd) (string, error) {
	switch c.cmd {
	case cmdFocusLocation:
		return focusOmnibox(b, "focused its address bar"), nil
	case cmdNextPane, cmdPrevPane:
		return paneCommand(b, c), nil
	case cmdNewWindow:
		return "Chrome would open a new window (Control+N), which isn't simulated: nothing happened.", nil
	case cmdNewIncognito:
		return "Chrome would open a new Incognito window (Control+Shift+N), which isn't simulated: nothing happened.", nil
	case cmdCloseWindow:
		return "Alt+F4 would close Chrome's window, which isn't simulated: nothing happened, and the key didn't reach the page.", nil
	case cmdFind, cmdFindNext, cmdFindPrev:
		return findCommand(b, c) // its find bar (chromeui.go)
	case cmdFocusMenuBar, cmdFocusToolbar:
		return toolbarCommand(b, c), nil // its toolbar (chromeui.go)
	case cmdShowAppMenu:
		return openAppMenu(b, "Alt+F or Alt+E")
	case cmdPrint:
		how := "Control+P"
		if c.mac {
			how = "Command+P"
		}
		return requestPrintPreview(b, how), nil // its print preview, once the action is done (printpreview.go)
	case cmdFocusInactivePopup:
		// The page has had the key (pressBrowserKey; Chrome runs this in
		// postPerformKeyEquivalent, after the renderer) and didn't cancel
		// it: the download bubble open without focus takes focus.
		if downloadBubbleInactive(b.nvda) {
			return focusDownloadBubblePane(b, "Command+Shift+Option+A"), nil
		}
		return "Chrome has no bubble open without focus (Command+Shift+Option+A focuses its download bubble): nothing happened.", nil
	// The others, when they do something, take focus to the page or to
	// another tab: out of the address bar, what follows heard as usual (see
	// omnibox.go).
	case cmdHome:
		return goHome(b)
	case cmdBack, cmdForward:
		return goThroughHistory(b, c.cmd == cmdBack)
	case cmdReload:
		leaveOmnibox(b, false)
		if _, err := b.active.Reload(); err != nil {
			return "", err
		}
		return "Chrome reloaded " + pageName(b.active) + ".", nil
	case cmdReloadIgnoreCache:
		leaveOmnibox(b, false)
		if err := reloadIgnoringCache(b.active); err != nil {
			return "", err
		}
		return "Chrome reloaded " + pageName(b.active) + ", ignoring its cache.", nil
	}
	return browserTabCommand(b, c)
}

// goThroughHistory goes back (or forward) one entry in the active tab's
// session history, as IDC_BACK and IDC_FORWARD do; with no entry there,
// nothing happens.
func goThroughHistory(b *Browser, back bool) (string, error) {
	page := b.active
	word, none := "forward", "no next page"
	if back {
		word, none = "back", "no previous page"
	}
	index, count, err := historyPosition(page)
	if err != nil {
		return "", err
	}
	if (back && index <= 0) || (!back && index >= count-1) {
		return fmt.Sprintf("This tab's history has %s, so Chrome didn't go %s: nothing happened.", none, word), nil
	}
	leaveOmnibox(b, false)
	if back {
		_, err = page.GoBack()
	} else {
		_, err = page.GoForward()
	}
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("Chrome went %s to %s.", word, pageName(page)), nil
}

// historyPosition is the current entry's index in page's session history
// and the number of entries (CDP's Page.getNavigationHistory).
func historyPosition(page playwright.Page) (index, count int, err error) {
	cdp, err := page.Context().NewCDPSession(page)
	if err != nil {
		return 0, 0, err
	}
	defer cdp.Detach() //nolint:errcheck
	v, err := cdp.Send("Page.getNavigationHistory", nil)
	if err != nil {
		return 0, 0, fmt.Errorf("reading the tab's history: %w", err)
	}
	raw, err := json.Marshal(v)
	if err != nil {
		return 0, 0, err
	}
	var h struct {
		CurrentIndex int   `json:"currentIndex"`
		Entries      []any `json:"entries"`
	}
	if err := json.Unmarshal(raw, &h); err != nil {
		return 0, 0, err
	}
	return h.CurrentIndex, len(h.Entries), nil
}

// reloadIgnoringCache reloads page bypassing the cache (CDP's Page.reload
// with ignoreCache, as IDC_RELOAD_BYPASSING_CACHE), waiting for the new
// document's load event as Playwright's Reload does.
func reloadIgnoringCache(page playwright.Page) error {
	cdp, err := page.Context().NewCDPSession(page)
	if err != nil {
		return err
	}
	defer cdp.Detach() //nolint:errcheck
	_, err = page.ExpectEvent("load", func() error {
		_, err := cdp.Send("Page.reload", map[string]any{"ignoreCache": true})
		return err
	})
	return err
}

// pageName is page's title in quotes and its address, for a result.
func pageName(page playwright.Page) string {
	title, _ := page.Title()
	return fmt.Sprintf("%q (%s)", strings.TrimSpace(title), page.URL())
}

// browserTabCommand runs one of Chrome's tab commands through switchTab,
// closeTab and openTab, so the screen readers hear what tabSwitch, tabClose
// and tabOpen make them say (Control+T then NVDA's speech for the new tab's
// address bar).
func browserTabCommand(b *Browser, c browserKeyCmd) (string, error) {
	pages := b.context.Pages()
	n := len(pages)
	current := slices.Index(pages, b.active) + 1 // 1-based; 0 if not found
	target := 0
	switch c.cmd {
	case cmdNewTab:
		// A new tab at the end, on the New Tab page (about:blank here), with
		// focus in its address bar (Browser::ShouldFocusLocationBarByDefault),
		// which NVDA says.
		leaveOmnibox(b, false)
		if err := openTab(b); err != nil {
			return "", err
		}
		processAnnouncements(b.announcer)
		return focusOmnibox(b, fmt.Sprintf("opened a new tab, tab %d of %d, on its New Tab page (about:blank here), and focused its address bar", tabNumber(b), n+1)), nil
	case cmdRestoreTab:
		return restoreTab(b)
	case cmdNextTab:
		target = current%n + 1 // wrapping round to the first
	case cmdPrevTab:
		target = (current+n-2)%n + 1 // wrapping round to the last
	case cmdSelectTab:
		if c.tab > n {
			return fmt.Sprintf("There is no tab %d (%d open), so Chrome stayed on tab %d: nothing happened.", c.tab, n, current), nil
		}
		target = c.tab
	case cmdLastTab:
		target = n
	case cmdCloseTab:
		if n <= 1 {
			return "This is the only tab: Chrome would close its window with it, which isn't simulated, so the tab stayed open and nothing happened.", nil
		}
		leaveOmnibox(b, false)
		if err := closeTab(b, current); err != nil {
			return "", err
		}
		return fmt.Sprintf("Chrome closed tab %d; now on tab %d of %d, %s.", current, tabNumber(b), n-1, pageName(b.active)), nil
	}
	if target == current {
		return fmt.Sprintf("Tab %d of %d is already the active tab, so Chrome stayed on it: nothing happened.", current, n), nil
	}
	leaveOmnibox(b, false)
	if err := switchTab(b, target); err != nil {
		return "", err
	}
	return fmt.Sprintf("Chrome switched to tab %d of %d, %s.", target, n, pageName(b.active)), nil
}

// restoreTab reopens the tab closed last (IDC_RESTORE_TAB), as a new last
// tab on its address, which NVDA hears load as goTo's page. Chrome would
// put it back where it was, with its history; the simulation opens the
// address alone.
func restoreTab(b *Browser) (string, error) {
	if len(b.closedTabs) == 0 {
		return "No tab was closed in this session, so Chrome had none to reopen: nothing happened.", nil
	}
	return restoreTabAt(b, len(b.closedTabs)-1)
}

// restoreTabAt reopens closed tab i (b.closedTabs' index), as restoreTab
// does the last: the History submenu's recently closed tabs (chromeui.go).
func restoreTabAt(b *Browser, i int) (string, error) {
	if i < 0 || i >= len(b.closedTabs) {
		return "That tab is no longer among the recently closed ones, so Chrome reopened nothing: nothing happened.", nil
	}
	url := b.closedTabs[i]
	b.closedTabs = slices.Delete(b.closedTabs, i, i+1)
	leaveOmnibox(b, false)
	if err := openTab(b); err != nil {
		return "", err
	}
	if url != "about:blank" {
		if _, err := b.active.Goto(url); err != nil {
			return "", err
		}
	}
	n := len(b.context.Pages())
	return fmt.Sprintf("Chrome reopened the tab closed last as tab %d of %d, %s.", tabNumber(b), n, pageName(b.active)), nil
}

// goHome goes to the home page (IDC_HOME) in the active tab: Chrome's
// default, the New Tab page (about:blank here), where Chrome puts focus in
// its address bar (Browser::ShouldFocusLocationBarByDefault), which NVDA
// says after the page's load.
func goHome(b *Browser) (string, error) {
	leaveOmnibox(b, false)
	if _, err := b.active.Goto("about:blank"); err != nil {
		return "", err
	}
	processAnnouncements(b.announcer)
	return focusOmnibox(b, "went to its home page, the New Tab page (about:blank here), and focused its address bar"), nil
}

// tabNumber is the active tab's 1-based position.
func tabNumber(b *Browser) int {
	n, _ := tabIndex(b, b.active)
	return n
}
