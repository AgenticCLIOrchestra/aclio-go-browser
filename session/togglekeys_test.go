package session

import "testing"

func TestSplitCapsLock(t *testing.T) {
	for in, want := range map[string]string{
		"CapsLock+t":         "t",
		"capslock+Shift+F9":  "Shift+F9",
		"Shift+CapsLock+F9":  "Shift+F9",
		"CapsLock++":         "+",
		"NVDA+t":             "",
		"CapsLock":           "",
		"Control+CapsLock+a": "Control+a",
	} {
		got, ok := splitCapsLock(in)
		if want == "" {
			if ok {
				t.Errorf("splitCapsLock(%q) = %q, want none", in, got)
			}
			continue
		}
		if !ok || got != want {
			t.Errorf("splitCapsLock(%q) = %q, %v, want %q", in, got, ok, want)
		}
	}
}

// Num Lock on, the numpad's keys are NVDA's Num Lock keys: named and
// identified as NVDA has them, typing their characters, bound to nothing.
func TestNumLockKeys(t *testing.T) {
	st := &nvdaState{}
	flipToggle(&st.keys, "NumLock")
	for _, c := range []struct {
		key, id, name, char string
	}{
		{"Numpad8", "numlocknumpad8", "numLock numpad 8", "8"},
		{"Numpad0", "numlocknumpad0", "numLock numpad 0", "0"},
		{"NumpadDecimal", "numpaddecimal", "numpad decimal", "."},
		{"NumpadAdd", "numlock+numpadplus", "num lock+numpad plus", "+"},
		{"NumpadDivide", "numlock+numpaddivide", "num lock+numpad divide", "/"},
		{"NVDA+Numpad8", "nvda+numlocknumpad8", "insert+numLock numpad 8", ""},
		{"NumpadEnter", "numpadenter", "numpad enter", ""},
	} {
		k := numLockKey(st, parseKey(c.key))
		if id := gestureID(k); id != c.id {
			t.Errorf("%s: gesture %q, want %q", c.key, id, c.id)
		}
		if name := keyDisplayName(nil, k); name != c.name {
			t.Errorf("%s: name %q, want %q", c.key, name, c.name)
		}
		if ch := inputHelpCharacter(k); ch != c.char {
			t.Errorf("%s: character %q, want %q", c.key, ch, c.char)
		}
		if reviewCommandOf(k) != reviewNone {
			t.Errorf("%s: a review command with Num Lock on", c.key)
		}
	}
	// Num Lock, a modifier, is named after the others, before the main key
	// (KeyboardInputGesture._get_displayName).
	if name := keyDisplayName(nil, numLockKey(st, parseKey("Control+NumpadAdd"))); name != "ctrl+num lock+numpad plus" {
		t.Errorf("Control+NumpadAdd: name %q, want \"ctrl+num lock+numpad plus\"", name)
	}
	// Off, they are NVDA's review keys.
	flipToggle(&st.keys, "NumLock")
	if k := numLockKey(st, parseKey("Numpad8")); gestureID(k) != "numpad8" || reviewCommandOf(k) == reviewNone {
		t.Errorf("Numpad8 with Num Lock off: %q, no review command", gestureID(k))
	}
}

func TestCapsLockRune(t *testing.T) {
	for in, want := range map[rune]rune{'a': 'A', 'A': 'a', 'é': 'É', '1': '1', '+': '+', 'ß': 'ß'} {
		if got := capsLockRune(in); got != want {
			t.Errorf("capsLockRune(%q) = %q, want %q", in, got, want)
		}
	}
}
