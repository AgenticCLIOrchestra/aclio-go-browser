package session

import "testing"

// Chrome's keys on Windows (accelerator_table.cc) are recognised, with
// the tab keys, Control+T, Control+Shift+T and the new window keys reserved
// from the page (kReservedCommandIds) and back, forward, reload, the
// numbered tabs, the address bar keys and Alt+Home not; so are Chrome's Mac
// keys (Command+[, Command+R, Command+W, Command+1 … 9, Command+Option+
// arrows …), its address bar, new tab and find keys (Command+L, Command+T,
// Command+F, Command+G, Command+Shift+G), Command+T reserved as Control+T
// is, but not its new window and home keys, which the simulation leaves to
// the page. Chrome's find keys, the context menu keys and its toolbar and
// app menu keys (Alt alone, F10, Alt+F, Alt+E, Shift+Alt+T: chromeui.go)
// aren't reserved; the Mac's Option keys are none of them. Other keys, NVDA's, VoiceOver's and
// other Command keys are not browser keys.
func TestBrowserKey(t *testing.T) {
	for _, c := range []struct {
		key      string
		want     browserKeyCmd
		reserved bool
	}{
		{"Alt+ArrowLeft", browserKeyCmd{cmd: cmdBack, wordMove: true}, false},
		{"Alt+ArrowRight", browserKeyCmd{cmd: cmdForward, wordMove: true}, false},
		{"F5", browserKeyCmd{cmd: cmdReload}, false},
		{"Control+r", browserKeyCmd{cmd: cmdReload}, false},
		{"Control+R", browserKeyCmd{cmd: cmdReload}, false},
		{"Control+KeyR", browserKeyCmd{cmd: cmdReload}, false},
		{"Control+F5", browserKeyCmd{cmd: cmdReloadIgnoreCache}, false},
		{"Control+Shift+R", browserKeyCmd{cmd: cmdReloadIgnoreCache}, false},
		{"Shift+Control+r", browserKeyCmd{cmd: cmdReloadIgnoreCache}, false},
		{"Control+Tab", browserKeyCmd{cmd: cmdNextTab}, true},
		{"Control+PageDown", browserKeyCmd{cmd: cmdNextTab}, true},
		{"Control+Shift+Tab", browserKeyCmd{cmd: cmdPrevTab}, true},
		{"Control+PageUp", browserKeyCmd{cmd: cmdPrevTab}, true},
		{"Control+1", browserKeyCmd{cmd: cmdSelectTab, tab: 1}, false},
		{"Control+Digit8", browserKeyCmd{cmd: cmdSelectTab, tab: 8}, false},
		{"Control+9", browserKeyCmd{cmd: cmdLastTab}, false},
		{"Control+w", browserKeyCmd{cmd: cmdCloseTab}, true},
		{"Control+W", browserKeyCmd{cmd: cmdCloseTab}, true},
		{"Shift+F5", browserKeyCmd{cmd: cmdReloadIgnoreCache}, false},
		{"Control+F4", browserKeyCmd{cmd: cmdCloseTab}, true},
		// The address bar (omnibox.go), the new tab and home keys; Control+T,
		// Control+Shift+T and the new window keys reserved, the others not.
		{"Control+l", browserKeyCmd{cmd: cmdFocusLocation}, false},
		{"Control+L", browserKeyCmd{cmd: cmdFocusLocation}, false},
		{"Control+KeyL", browserKeyCmd{cmd: cmdFocusLocation}, false},
		{"Alt+d", browserKeyCmd{cmd: cmdFocusLocation}, false},
		{"Alt+D", browserKeyCmd{cmd: cmdFocusLocation}, false},
		{"F6", browserKeyCmd{cmd: cmdNextPane}, false},
		{"Shift+F6", browserKeyCmd{cmd: cmdPrevPane}, false},
		{"Control+t", browserKeyCmd{cmd: cmdNewTab}, true},
		{"Control+T", browserKeyCmd{cmd: cmdNewTab}, true},
		{"Control+Shift+T", browserKeyCmd{cmd: cmdRestoreTab}, true},
		{"Shift+Control+KeyT", browserKeyCmd{cmd: cmdRestoreTab}, true},
		{"Alt+Home", browserKeyCmd{cmd: cmdHome}, false},
		{"Control+n", browserKeyCmd{cmd: cmdNewWindow}, true},
		{"Control+Shift+N", browserKeyCmd{cmd: cmdNewIncognito}, true},
		// Chrome's find bar and its context menu (chromeui.go): none reserved
		// (the page can cancel the find keys, and gets the context menu keys).
		{"Control+f", browserKeyCmd{cmd: cmdFind}, false},
		{"Control+F", browserKeyCmd{cmd: cmdFind}, false},
		{"Control+KeyF", browserKeyCmd{cmd: cmdFind}, false},
		{"F3", browserKeyCmd{cmd: cmdFindNext}, false},
		{"Control+g", browserKeyCmd{cmd: cmdFindNext}, false},
		{"Control+KeyG", browserKeyCmd{cmd: cmdFindNext}, false},
		{"Shift+F3", browserKeyCmd{cmd: cmdFindPrev}, false},
		{"Control+Shift+G", browserKeyCmd{cmd: cmdFindPrev}, false},
		{"Shift+Control+g", browserKeyCmd{cmd: cmdFindPrev}, false},
		{"ContextMenu", browserKeyCmd{cmd: cmdContextMenu}, false},
		{"Shift+ContextMenu", browserKeyCmd{cmd: cmdContextMenu}, false},
		{"Shift+F10", browserKeyCmd{cmd: cmdContextMenu}, false},
		// Its toolbar and app menu (chromeui.go): Alt pressed alone and F10
		// (the app menu button), Alt+F and Alt+E (the app menu), Shift+Alt+T
		// (the toolbar); none reserved.
		{"Alt", browserKeyCmd{cmd: cmdFocusMenuBar}, false},
		{"F10", browserKeyCmd{cmd: cmdFocusMenuBar}, false},
		{"Alt+f", browserKeyCmd{cmd: cmdShowAppMenu}, false},
		{"Alt+F", browserKeyCmd{cmd: cmdShowAppMenu}, false},
		{"Alt+KeyF", browserKeyCmd{cmd: cmdShowAppMenu}, false},
		{"Alt+e", browserKeyCmd{cmd: cmdShowAppMenu}, false},
		{"Alt+E", browserKeyCmd{cmd: cmdShowAppMenu}, false},
		{"Shift+Alt+T", browserKeyCmd{cmd: cmdFocusToolbar}, false},
		{"Alt+Shift+t", browserKeyCmd{cmd: cmdFocusToolbar}, false},
		{"Shift+Alt+KeyT", browserKeyCmd{cmd: cmdFocusToolbar}, false},
		// Chrome's Mac keys (accelerators_cocoa.mm, global_keyboard_shortcuts_mac.mm).
		{"Meta+[", browserKeyCmd{cmd: cmdBack}, false},
		{"Meta+BracketLeft", browserKeyCmd{cmd: cmdBack}, false},
		{"Command+[", browserKeyCmd{cmd: cmdBack}, false},
		{"Meta+]", browserKeyCmd{cmd: cmdForward}, false},
		{"Cmd+BracketRight", browserKeyCmd{cmd: cmdForward}, false},
		{"Meta+ArrowLeft", browserKeyCmd{cmd: cmdBack, delayed: true}, false},
		{"Command+ArrowRight", browserKeyCmd{cmd: cmdForward, delayed: true}, false},
		{"Meta+r", browserKeyCmd{cmd: cmdReload}, false},
		{"Command+r", browserKeyCmd{cmd: cmdReload}, false},
		{"Command+R", browserKeyCmd{cmd: cmdReload}, false},
		{"Meta+KeyR", browserKeyCmd{cmd: cmdReload}, false},
		{"Meta+Shift+r", browserKeyCmd{cmd: cmdReloadIgnoreCache}, false},
		{"Command+Shift+R", browserKeyCmd{cmd: cmdReloadIgnoreCache}, false},
		{"Meta+w", browserKeyCmd{cmd: cmdCloseTab}, true},
		{"Command+W", browserKeyCmd{cmd: cmdCloseTab}, true},
		{"Meta+Shift+]", browserKeyCmd{cmd: cmdNextTab}, true},
		{"Meta+Shift+BracketRight", browserKeyCmd{cmd: cmdNextTab}, true},
		{"Meta+}", browserKeyCmd{cmd: cmdNextTab}, true},
		{"Meta+Shift+[", browserKeyCmd{cmd: cmdPrevTab}, true},
		{"Meta+Shift+{", browserKeyCmd{cmd: cmdPrevTab}, true},
		{"Meta+Alt+ArrowRight", browserKeyCmd{cmd: cmdNextTab}, true},
		{"Command+Alt+ArrowLeft", browserKeyCmd{cmd: cmdPrevTab}, true},
		{"Meta+1", browserKeyCmd{cmd: cmdSelectTab, tab: 1}, false},
		{"Meta+Digit8", browserKeyCmd{cmd: cmdSelectTab, tab: 8}, false},
		{"Meta+Numpad3", browserKeyCmd{cmd: cmdSelectTab, tab: 3}, false},
		{"Command+9", browserKeyCmd{cmd: cmdLastTab}, false},
		{"Meta+Numpad9", browserKeyCmd{cmd: cmdLastTab}, false},
		// Its address bar, new tab and find keys (support.google.com/chrome/answer/157179):
		// the page may cancel all but Command+T, reserved as Control+T is.
		{"Meta+l", browserKeyCmd{cmd: cmdFocusLocation}, false},
		{"Command+L", browserKeyCmd{cmd: cmdFocusLocation}, false},
		{"Cmd+l", browserKeyCmd{cmd: cmdFocusLocation}, false},
		{"Meta+KeyL", browserKeyCmd{cmd: cmdFocusLocation}, false},
		// Either Command key (RightCommand+, MetaRight+ the right one's).
		{"RightCommand+l", browserKeyCmd{cmd: cmdFocusLocation}, false},
		{"MetaRight+l", browserKeyCmd{cmd: cmdFocusLocation}, false},
		{"LeftCommand+l", browserKeyCmd{cmd: cmdFocusLocation}, false},
		{"Meta+t", browserKeyCmd{cmd: cmdNewTab}, true},
		{"Command+T", browserKeyCmd{cmd: cmdNewTab}, true},
		{"Meta+Shift+t", browserKeyCmd{cmd: cmdRestoreTab}, true},
		{"Command+Shift+T", browserKeyCmd{cmd: cmdRestoreTab}, true},
		{"Meta+f", browserKeyCmd{cmd: cmdFind}, false},
		{"Command+F", browserKeyCmd{cmd: cmdFind}, false},
		{"Cmd+f", browserKeyCmd{cmd: cmdFind}, false},
		{"Meta+g", browserKeyCmd{cmd: cmdFindNext}, false},
		{"Command+G", browserKeyCmd{cmd: cmdFindNext}, false},
		{"Meta+Shift+g", browserKeyCmd{cmd: cmdFindPrev}, false},
		{"Command+Shift+G", browserKeyCmd{cmd: cmdFindPrev}, false},
		// IDC_FOCUS_INACTIVE_POPUP_FOR_ACCESSIBILITY (global_keyboard_shortcuts_mac.mm).
		{"Meta+Alt+Shift+a", browserKeyCmd{cmd: cmdFocusInactivePopup}, false},
		{"Command+Shift+Option+A", browserKeyCmd{cmd: cmdFocusInactivePopup}, false},
		{"Shift+Option+Command+KeyA", browserKeyCmd{cmd: cmdFocusInactivePopup}, false},
	} {
		got, ok := browserKey(c.key)
		if !ok || got != c.want {
			t.Errorf("browserKey(%q) = %+v, %v, want %+v", c.key, got, ok, c.want)
		}
		if got.reserved() != c.reserved {
			t.Errorf("browserKey(%q).reserved() = %v, want %v", c.key, got.reserved(), c.reserved)
		}
	}
	for _, k := range []string{
		"ArrowLeft", "Alt+Shift+ArrowLeft", "Control+Alt+ArrowLeft", "NVDA+F5", "Insert+F5",
		"r", "Alt+r", "Control+Alt+r", "Tab", "Shift+Tab", "Control+Shift+PageDown", "Control+0", "1",
		"Alt+1", "Control+Shift+1", "w", "Control+Shift+W",
		"VO+ArrowLeft",
		// The Mac's Option key, Alt's physical key, is none of Chrome's Windows
		// Alt keys: Option+ArrowLeft / ArrowRight move by word in a field
		// (maceditkeys.go).
		"Option+ArrowLeft", "Option+ArrowRight", "Opt+ArrowLeft", "Option+d", "Option+Home",
		// Command keys Chrome doesn't bind here, or VoiceOver and text fields keep.
		"Meta+a", "Command+A", "Meta+Backspace", "Meta+ArrowUp", "Meta+ArrowDown", "Meta+0",
		"Meta+Shift+w", "Meta+Shift+ArrowLeft", "Meta+Alt+ArrowUp", "Meta+Alt+Shift+ArrowRight",
		"Meta+Control+ArrowLeft", "Meta+Control+r", "Control+Meta+1", "Meta+Alt+[", "Meta+Alt+r",
		"VO+Command+[", "VO+Command+]", "VO+Meta+r", "Fn+Meta+ArrowLeft", "Meta+Shift+1", "Meta+Numpad0",
		// Num Lock must be on for the numpad digits (numLockPress makes them Control+1 …); off, they are End, arrows …
		"Control+Numpad1", "Control+Numpad8", "Control+Numpad9",
		// Near misses of the address bar, new tab and home keys.
		"l", "d", "Shift+d", "Alt+Shift+d", "Control+Alt+l", "Control+d", "Control+F6", "Alt+F6", "NVDA+F6",
		"Home", "Control+Home", "Alt+Shift+Home", "Control+Alt+t", "NVDA+Control+t", "Insert+Control+l",
		// The Mac's other new tab, new window and home keys and near misses
		// stay unmatched.
		"Meta+Alt+l", "Meta+Control+l", "Meta+Shift+l", "Meta+n",
		"Command+Shift+N", "Meta+Alt+d", "Meta+F6", "Meta+Shift+F6", "Command+Shift+H", "Meta+Alt+Home",
		// Near misses of the find and context menu keys (NVDA+Control+F is
		// Control+F only once NVDA drops its NVDA key, withoutNVDAKey).
		"f", "g", "Control+Alt+f", "Control+Shift+f", "NVDA+Control+f", "Insert+Control+f",
		"NVDA+F3", "NVDA+Shift+F3", "Control+F3", "Alt+F3", "Alt+g", "Control+Alt+g", "Control+F10", "Alt+F10",
		"Control+Shift+F10", "Control+ContextMenu", "Alt+ContextMenu", "NVDA+ContextMenu",
		// Near misses of the Mac's find keys.
		"Meta+Alt+f", "Meta+Shift+f", "Meta+Control+g", "Meta+Alt+g", "Meta+F3",
		"Meta+Shift+F10", "Meta+ContextMenu",
		// Near misses of the toolbar and app menu keys; the Mac's Option is
		// none of them (Option+F types "ƒ"), nor are NVDA's.
		"Option", "Option+f", "Opt+e", "Option+Shift+t", "Alt+t", "Control+Alt+Shift+t",
		"Control+Alt+e", "Alt+Shift+f", "NVDA+F10", "NVDA+Alt", "Meta+F10", "Meta+Alt+e", "Control+Alt", "Shift+Alt",
		"VO+F10", "Fn+F10",
		// Near misses of the Mac's inactive popup key; Alt+Shift+A, Windows',
		// is downloads.go's (isFocusInactivePopupKey).
		"Meta+Alt+a", "Meta+Shift+a", "Command+Option+A", "Meta+Control+Alt+Shift+a", "VO+Command+Shift+a",
		"Alt+Shift+a", "Option+Shift+a",
	} {
		if got, ok := browserKey(k); ok {
			t.Errorf("browserKey(%q) = %+v, want no browser key", k, got)
		}
	}
}

// The Mac's editing keys in an editable element: macOS's editing commands
// (Playwright's macEditingCommands), on every host; Alt, Control and the
// other keys have none.
func TestMacEditingCommand(t *testing.T) {
	for k, want := range map[string]string{
		"Option+ArrowLeft":        "MoveWordLeft",
		"Opt+ArrowRight":          "MoveWordRight",
		"Option+Shift+ArrowLeft":  "MoveWordLeftAndModifySelection",
		"Shift+Option+ArrowRight": "MoveWordRightAndModifySelection",
		"Option+Backspace":        "DeleteWordBackward",
		"Meta+ArrowLeft":          "MoveToLeftEndOfLine",
		"Command+ArrowRight":      "MoveToRightEndOfLine",
		"Meta+ArrowUp":            "MoveToBeginningOfDocument",
		"Meta+ArrowDown":          "MoveToEndOfDocument",
		"Shift+Meta+ArrowLeft":    "MoveToLeftEndOfLineAndModifySelection",
		"Shift+Meta+ArrowRight":   "MoveToRightEndOfLineAndModifySelection",
		"Shift+Meta+ArrowUp":      "MoveToBeginningOfDocumentAndModifySelection",
		"Shift+Meta+ArrowDown":    "MoveToEndOfDocumentAndModifySelection",
		"Meta+Backspace":          "DeleteToBeginningOfLine",
		"Meta+a":                  "SelectAll",
		"Alt+ArrowLeft":           "",
		"Alt+Backspace":           "",
		"Control+ArrowLeft":       "",
		"Meta+Alt+ArrowLeft":      "",
		"Meta+Option+ArrowLeft":   "",
		"Meta+Control+ArrowLeft":  "",
		"Option+ArrowUp":          "MoveBackward",
		"Option+Delete":           "DeleteWordForward",
		"Shift+Option+Backspace":  "DeleteWordBackward",
		"Shift+Meta+Backspace":    "DeleteToBeginningOfLine",
		"Option+ArrowDown":        "MoveForward",
		"Shift+Option+ArrowUp":    "MoveParagraphBackwardAndModifySelection",
		"Shift+Option+ArrowDown":  "MoveParagraphForwardAndModifySelection",
		"Meta+r":                  "",
		"VO+Meta+ArrowLeft":       "",
		// The Edit menu's key equivalents (undo:, redo:, cut:, copy:,
		// paste:).
		"Meta+z":          "Undo",
		"Command+KeyZ":    "Undo",
		"Shift+Meta+z":    "Redo",
		"Shift+Command+Z": "Redo",
		"Meta+x":          "Cut",
		"Meta+c":          "Copy",
		"Cmd+KeyC":        "Copy",
		"Meta+v":          "Paste",
		"RightCommand+v":  "Paste",
		"Shift+Meta+v":    "",
		"Shift+Meta+x":    "",
		"Shift+Meta+c":    "",
		"Control+z":       "",
		"Control+v":       "",
		"Meta+Control+v":  "",
		"Meta+Option+z":   "",
		"Meta+Alt+c":      "",
		"NVDA+Meta+v":     "",
		"VO+Meta+x":       "",
		"ArrowLeft":       "",
	} {
		if got := macEditingCommand(parseKey(k)); got != want {
			t.Errorf("macEditingCommand(%q) = %q, want %q", k, got, want)
		}
	}
	if got := optionAsAlt("Option+Shift+ArrowLeft"); got != "Alt+Shift+ArrowLeft" {
		t.Errorf("optionAsAlt: %q", got)
	}
	if got := optionAsAlt("Shift+Opt++"); got != "Shift+Alt++" {
		t.Errorf("optionAsAlt of a plus: %q", got)
	}
}
