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
}

// An NVDA key NVDA binds nothing to in the mode isn't bound (browse mode's
// keys in focus mode, a letter with no command anywhere); one it binds
// without a description is. The page gets it without the NVDA modifier.
func TestNVDABinds(t *testing.T) {
	for _, c := range []struct {
		key    string
		browse bool
		want   bool
	}{
		{"NVDA+h", false, false},
		{"NVDA+h", true, false},
		{"NVDA+v", true, true},
		{"NVDA+v", false, false},
		{"Insert+Control+F", false, false},
		{"Insert+Control+F", true, true},
		{"NVDA+F7", false, true},
		{"NVDA+Control+G", false, true},
		{"NVDA+Control+F2", false, true},
		{"NVDA+Shift+Space", false, false},
	} {
		if got := nvdaBinds(parseKey(c.key), c.browse); got != c.want {
			t.Errorf("nvdaBinds(%q, browse %v) = %v, want %v", c.key, c.browse, got, c.want)
		}
	}
	for in, want := range map[string]string{
		"NVDA+H":               "h",
		"CapsLock+Shift+space": "Shift+Space",
		"Insert+f3":            "F3",
		"NVDA+Control+F":       "Control+f",
		"NVDA+Shift+F10":       "Shift+F10",
	} {
		if got := withoutNVDA(parseKey(in)); got != want {
			t.Errorf("withoutNVDA(%q) = %q, want %q", in, got, want)
		}
	}
}
