package session

import "testing"

// Chrome's keys on Windows (accelerator_table.cc) are recognised, with
// the tab keys reserved from the page (kReservedCommandIds) and back,
// forward, reload and the numbered tabs not; other keys, NVDA's and the
// Mac's are not browser keys.
func TestBrowserKey(t *testing.T) {
	for _, c := range []struct {
		key      string
		want     browserKeyCmd
		reserved bool
	}{
		{"Alt+ArrowLeft", browserKeyCmd{cmd: cmdBack}, false},
		{"Alt+ArrowRight", browserKeyCmd{cmd: cmdForward}, false},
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
		{"Control+Numpad1", browserKeyCmd{cmd: cmdSelectTab, tab: 1}, false},
		{"Control+Numpad8", browserKeyCmd{cmd: cmdSelectTab, tab: 8}, false},
		{"Control+Numpad9", browserKeyCmd{cmd: cmdLastTab}, false},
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
		"Alt+1", "Control+Shift+1", "w", "Control+Shift+W", "Meta+ArrowLeft", "Command+[", "Command+r",
		"VO+ArrowLeft",
	} {
		if got, ok := browserKey(k); ok {
			t.Errorf("browserKey(%q) = %+v, want no browser key", k, got)
		}
	}
}
