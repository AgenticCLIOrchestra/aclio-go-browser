package session

import "testing"

// Chrome's keys on Windows (accelerator_table.cc) are recognised, with
// the tab keys, Control+T, Control+Shift+T and the new window keys reserved
// from the page (kReservedCommandIds) and back, forward, reload, the
// numbered tabs, the address bar keys and Alt+Home not; so are Chrome's Mac
// keys (Command+[, Command+R, Command+W, Command+1 … 9, Command+Option+
// arrows …), but not the Mac's address bar, new tab and home keys
// (Command+L, Command+T …), which the simulation leaves to the page. Other
// keys, NVDA's, VoiceOver's and other Command keys are not browser keys.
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
		// Command keys Chrome doesn't bind here, or VoiceOver and text fields keep.
		"Meta+a", "Command+A", "Meta+Backspace", "Meta+ArrowUp", "Meta+ArrowDown", "Meta+0", "Meta+t",
		"Meta+Shift+w", "Meta+Shift+ArrowLeft", "Meta+Alt+ArrowUp", "Meta+Alt+Shift+ArrowRight",
		"Meta+Control+ArrowLeft", "Meta+Control+r", "Control+Meta+1", "Meta+Alt+[", "Meta+Alt+r",
		"VO+Command+[", "VO+Command+]", "VO+Meta+r", "Fn+Meta+ArrowLeft", "Meta+Shift+1", "Meta+Numpad0",
		// Num Lock must be on for the numpad digits (numLockPress makes them Control+1 …); off, they are End, arrows …
		"Control+Numpad1", "Control+Numpad8", "Control+Numpad9",
		// Near misses of the address bar, new tab and home keys.
		"l", "d", "Shift+d", "Alt+Shift+d", "Control+Alt+l", "Control+d", "Control+F6", "Alt+F6", "NVDA+F6",
		"Home", "Control+Home", "Alt+Shift+Home", "Control+Alt+t", "NVDA+Control+t", "Insert+Control+l",
		// The Mac's address bar, new tab, new window and home keys stay
		// unmatched: VoiceOver's user keeps what Command+L … do now.
		"Meta+l", "Command+L", "Cmd+l", "Command+T", "Meta+Shift+t", "Command+Shift+T", "Meta+n",
		"Command+Shift+N", "Meta+Alt+d", "Meta+F6", "Meta+Shift+F6", "Command+Shift+H", "Meta+Alt+Home",
	} {
		if got, ok := browserKey(k); ok {
			t.Errorf("browserKey(%q) = %+v, want no browser key", k, got)
		}
	}
}
