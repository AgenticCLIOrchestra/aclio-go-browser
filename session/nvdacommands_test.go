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
