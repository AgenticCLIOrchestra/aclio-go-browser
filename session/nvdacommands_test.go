package session

import "testing"

// Every gesture in NVDA's tables gets its own gestureID, so none shadows
// another, and Playwright's key names match NVDA's.
func TestCommandDocIndex(t *testing.T) {
	docs := commandDocIndex()
	if len(docs.global) != len(nvdaGlobalCommandDocs) || len(docs.browse) != len(nvdaBrowseCommandDocs) || len(docs.focus) != len(nvdaFocusCommandDocs) {
		t.Errorf("index sizes %d / %d / %d, want %d / %d / %d", len(docs.global), len(docs.browse), len(docs.focus),
			len(nvdaGlobalCommandDocs), len(nvdaBrowseCommandDocs), len(nvdaFocusCommandDocs))
	}
	for playwright, nvda := range map[string]string{
		"Insert+ArrowUp":           "NVDA+upArrow",
		"CapsLock+Shift+F9":        "NVDA+shift+F9",
		"NVDA+Control+F":           "NVDA+Control+f",
		"Shift+Comma":              "shift+,",
		"<":                        "shift+,",
		"NVDA+Shift+Equal":         "NVDA+shift+=",
		"NVDA+Shift++":             "NVDA+shift+=",
		"NumpadAdd":                "numpadPlus",
		"NVDA+NumpadSubtract":      "NVDA+numpadMinus",
		"NVDA+Shift+NumpadDecimal": "NVDA+shift+numpadDelete",
		"NVDA+Alt+Shift+ArrowLeft": "nvda+shift+alt+leftArrow",
		" ":                        "space",
	} {
		if got, want := gestureID(parseKey(playwright)), gestureID(parseKey(nvda)); got != want {
			t.Errorf("%q is %q, want %q (%s)", playwright, got, want, nvda)
		}
	}
	// What NVDA binds, in browse mode and in focus mode: browse mode's
	// commands only in browse mode (but the Elements List), and keys bound
	// with no description too.
	for _, c := range []struct {
		key           string
		browse, focus bool
	}{
		{"NVDA+h", false, false},
		{"NVDA+Control+F", true, false},
		{"NVDA+v", true, false},
		{"NVDA+F3", true, false},
		{"NVDA+Shift+F3", true, false},
		{"NVDA+Shift+F10", true, false},
		{"NVDA+Shift+Space", true, false},
		{"NVDA+F5", true, false},
		{"NVDA+Control+Alt+ArrowDown", true, false},
		{"NVDA+F7", true, true},
		{"NVDA+Space", true, true},
		{"NVDA+b", true, true},
		{"NVDA+Control+F2", true, true}, // no description
		{"NVDA+Shift+Z", false, false},  // the laptop layout's
	} {
		k := parseKey(c.key)
		if got := nvdaBinds(k, true); got != c.browse {
			t.Errorf("nvdaBinds(%s, browse) = %v, want %v", c.key, got, c.browse)
		}
		if got := nvdaBinds(k, false); got != c.focus {
			t.Errorf("nvdaBinds(%s, focus) = %v, want %v", c.key, got, c.focus)
		}
	}
}
