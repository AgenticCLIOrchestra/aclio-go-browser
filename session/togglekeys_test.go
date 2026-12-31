package session

import (
	"reflect"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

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
		{"NVDA+Numpad8", "nvda+numlocknumpad8", "NVDA+numLock numpad 8", ""},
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

// The NVDA key pressed twice, with no other key between, in one batch
// (within multiPressTimeout): NVDA keeps the first press and passes the
// second through as an ordinary key (keyboardHandler's bypassNVDAModifier):
// Caps Lock, an NVDA key, toggles, NVDA saying so, and Insert reaches the
// page. Presses alternate: kept, passed, kept, passed.
func TestNVDAKeyDoublePress(t *testing.T) {
	newBrowser := func() *Browser {
		b := &Browser{}
		b.announcer = &announcer{nvda: nvdaOf(b)}
		b.nvda.settings.CapsLockNVDAKey = true
		return b
	}
	press := func(b *Browser, key string) bool {
		t.Helper()
		handled, _, err := nvdaKey(b, key)
		if err != nil {
			t.Fatalf("%s: %v", key, err)
		}
		return handled
	}

	b := newBrowser()
	if !press(b, "CapsLock") || b.nvda.keys.capsLock || len(b.announcer.said) != 0 {
		t.Errorf("CapsLock once: caps lock %v, said %q", b.nvda.keys.capsLock, preset.NVDASaid(b.announcer.said))
	}
	if press(b, "CapsLock") || !b.nvda.keys.capsLock {
		t.Errorf("CapsLock twice: kept, or caps lock %v", b.nvda.keys.capsLock)
	}
	if got, want := preset.NVDASaid(b.announcer.said), []string{"caps lock on"}; !reflect.DeepEqual(got, want) {
		t.Errorf("CapsLock twice: NVDA said %q, want %q", got, want)
	}
	if got := preset.VoiceOverSaid(b.announcer.said); len(got) != 0 {
		t.Errorf("CapsLock twice: VoiceOver said %q", got)
	}
	// The third press is NVDA's again, the fourth passed.
	b.announcer.said = nil
	if !press(b, "CapsLock") || !b.nvda.keys.capsLock {
		t.Errorf("CapsLock a third time: not kept, or caps lock %v", b.nvda.keys.capsLock)
	}
	if press(b, "CapsLock") || b.nvda.keys.capsLock {
		t.Errorf("CapsLock a fourth time: kept, or caps lock %v", b.nvda.keys.capsLock)
	}
	if got, want := preset.NVDASaid(b.announcer.said), []string{"caps lock off"}; !reflect.DeepEqual(got, want) {
		t.Errorf("CapsLock four times: NVDA said %q, want %q", got, want)
	}
	// Another key between, or a new batch, and the next press is a first.
	press(b, "CapsLock")
	press(b, "Shift")
	if !press(b, "CapsLock") || b.nvda.keys.capsLock {
		t.Errorf("CapsLock, Shift, CapsLock: toggled")
	}
	resetRepeats(b)
	if !press(b, "CapsLock") || b.nvda.keys.capsLock {
		t.Errorf("CapsLock in the next batch: toggled")
	}
	// Shift+CapsLock is no lone press: kept every time.
	b = newBrowser()
	if !press(b, "Shift+CapsLock") || !press(b, "Shift+CapsLock") || b.nvda.keys.capsLock {
		t.Errorf("Shift+CapsLock twice: toggled")
	}
	// Asleep: the second press toggles without a word.
	b = newBrowser()
	enterSleep(nil, b.nvda)
	if !press(b, "CapsLock") || press(b, "CapsLock") || !b.nvda.keys.capsLock || len(b.announcer.said) != 0 {
		t.Errorf("asleep, CapsLock twice: caps lock %v, said %q", b.nvda.keys.capsLock, preset.NVDASaid(b.announcer.said))
	}
	// In input help the first press is named "NVDA", the passed one by its own key, neither toggling.
	b = newBrowser()
	b.nvda.mode = action.NVDAModeInputHelp
	press(b, "CapsLock")
	press(b, "CapsLock")
	if got, want := preset.NVDASaid(b.announcer.said), []string{"NVDA", "caps lock"}; !reflect.DeepEqual(got, want) || b.nvda.keys.capsLock {
		t.Errorf("input help, CapsLock twice: NVDA said %q, want %q; caps lock %v", got, want, b.nvda.keys.capsLock)
	}
	// One-key pass-through: Caps Lock goes straight to the page, toggling
	// without a word.
	b = newBrowser()
	b.nvda.before, b.nvda.mode = action.NVDAModeBrowse, action.NVDAModeOneKeyPass
	if press(b, "CapsLock") || !b.nvda.keys.capsLock || len(b.announcer.said) != 0 {
		t.Errorf("pass-through CapsLock: caps lock %v, said %q", b.nvda.keys.capsLock, preset.NVDASaid(b.announcer.said))
	}

	// Insert (written NVDA too): kept, passed to the page, kept.
	for _, keys := range [][]string{{"Insert", "Insert", "Insert"}, {"NVDA", "Insert", "NVDA"}} {
		b = newBrowser()
		b.nvda.settings.CapsLockNVDAKey = false
		for i, k := range keys {
			if got, want := press(b, k), i != 1; got != want {
				t.Errorf("%q, press %d: kept %v, want %v", keys, i+1, got, want)
			}
		}
		if len(b.announcer.said) != 0 {
			t.Errorf("%q: NVDA said %q", keys, preset.NVDASaid(b.announcer.said))
		}
	}
	b = newBrowser()
	press(b, "Insert")
	press(b, "Tab")
	if !press(b, "Insert") {
		t.Error("Insert, another key, Insert: passed")
	}
	// Caps Lock without CapsLockNVDAKey is the plain toggle, as before.
	b = newBrowser()
	b.nvda.settings.CapsLockNVDAKey = false
	if press(b, "CapsLock") || !b.nvda.keys.capsLock {
		t.Errorf("CapsLock, no NVDA key: kept, or caps lock %v", b.nvda.keys.capsLock)
	}

	// The numpad's Insert (Numpad0, Num Lock off), an NVDA key by default:
	// kept, passed, kept. Num Lock on, it is Numpad0, a digit key.
	b = newBrowser()
	for i := range 3 {
		if got, want := press(b, "Numpad0"), i != 1; got != want {
			t.Errorf("Numpad0, press %d: kept %v, want %v", i+1, got, want)
		}
	}
	b = newBrowser()
	flipToggle(&b.nvda.keys, "NumLock")
	if press(b, "Numpad0") {
		t.Error("Numpad0 with Num Lock on: kept as an NVDA key")
	}
	// InsertNVDAKey off: Insert is a plain key, never kept, NVDA saying
	// nothing; NVDA alone is the numpad's Insert then.
	b = newBrowser()
	b.nvda.settings.CapsLockNVDAKey, b.nvda.settings.InsertNVDAKey = false, false
	if press(b, "Insert") || press(b, "Insert") || len(b.announcer.said) != 0 {
		t.Errorf("Insert, no NVDA key: kept, or NVDA said %q", preset.NVDASaid(b.announcer.said))
	}
	if loneModifier(b.nvda, key{base: "Insert"}) || !loneModifier(b.nvda, key{base: "Numpad0"}) || !nvdaModifierKey(b.nvda, key{base: "NVDA"}) {
		t.Error("InsertNVDAKey off: Insert a modifier, or the numpad's Insert or NVDA none")
	}
	if nvdaKeyAlone(b.nvda) != "Numpad0" {
		t.Errorf("NVDA alone is %q, want Numpad0", nvdaKeyAlone(b.nvda))
	}
	// Caps Lock the only NVDA key: NVDA alone is Caps Lock, kept, then
	// toggling Caps Lock, NVDA saying so; Insert and Numpad0 are plain.
	b = newBrowser()
	b.nvda.settings.NumpadInsertNVDAKey, b.nvda.settings.InsertNVDAKey = false, false
	if !press(b, "NVDA") || press(b, "NVDA") || !b.nvda.keys.capsLock {
		t.Errorf("NVDA twice, Caps Lock the NVDA key: caps lock %v", b.nvda.keys.capsLock)
	}
	if got, want := preset.NVDASaid(b.announcer.said), []string{"caps lock on"}; !reflect.DeepEqual(got, want) {
		t.Errorf("NVDA twice, Caps Lock the NVDA key: NVDA said %q, want %q", got, want)
	}
	if press(b, "Insert") || press(b, "Numpad0") {
		t.Error("Caps Lock the only NVDA key: an Insert key kept")
	}

	// Windows Sticky Keys on: no press is passed through (the latch, lock
	// and release take its place, stickykeys.go). Caps Lock twice doesn't
	// toggle; Insert twice never reaches the page.
	b = newBrowser()
	b.nvda.settings.StickyKeys = true
	for i := range 4 {
		if _, k := stickyPressKey(t, b, "CapsLock"); !k || b.nvda.keys.capsLock {
			t.Errorf("Sticky Keys, CapsLock press %d: passed, or caps lock %v", i+1, b.nvda.keys.capsLock)
		}
	}
	for i := range 3 {
		if _, k := stickyPressKey(t, b, "Insert"); !k {
			t.Errorf("Sticky Keys, Insert press %d: passed to the page", i+1)
		}
	}
	// nvdaKey alone (no latch) doesn't pass the second press either.
	b = newBrowser()
	b.nvda.settings.StickyKeys = true
	if !press(b, "Insert") || !press(b, "Insert") {
		t.Error("Sticky Keys, Insert twice through nvdaKey: passed")
	}
}

// Insert+ and Numpad0+ are the key, then the rest, when that key is no NVDA
// key (NVDASettings' InsertNVDAKey, NumpadInsertNVDAKey; Num Lock on), and
// Numpad0+ is NVDA+ when it is one; without a screen reader, as written.
func TestSplitPlainModifier(t *testing.T) {
	b := &Browser{}
	if _, _, ok := splitPlainModifier(b, "Insert+t"); ok || numpadInsertAsNVDA(b, "Numpad0+t") != "Numpad0+t" {
		t.Error("no screen reader: a key split or rewritten")
	}
	b.announcer = &announcer{nvda: nvdaOf(b)}
	for _, k := range []string{"Insert+t", "Numpad0+t", "NVDA+t", "CapsLock+t", "Insert"} {
		if first, rest, ok := splitPlainModifier(b, k); ok {
			t.Errorf("defaults: %q split into %q, %q", k, first, rest)
		}
	}
	if got := numpadInsertAsNVDA(b, "Shift+Numpad0+F7"); got != "Shift+NVDA+F7" {
		t.Errorf("numpadInsertAsNVDA(Shift+Numpad0+F7) = %q, want Shift+NVDA+F7", got)
	}
	if got := numpadInsertAsNVDA(b, "Numpad0"); got != "Numpad0" {
		t.Errorf("numpadInsertAsNVDA(Numpad0) = %q", got)
	}
	b.nvda.settings.InsertNVDAKey = false
	if first, rest, ok := splitPlainModifier(b, "Insert+Shift+t"); !ok || first != "Insert" || rest != "Shift+t" {
		t.Errorf("InsertNVDAKey off: Insert+Shift+t split into %q, %q, %v", first, rest, ok)
	}
	flipToggle(&b.nvda.keys, "NumLock")
	if first, rest, ok := splitPlainModifier(b, "Numpad0+Numpad4"); !ok || first != "Numpad0" || rest != "Numpad4" {
		t.Errorf("Num Lock on: Numpad0+Numpad4 split into %q, %q, %v", first, rest, ok)
	}
	if got := numpadInsertAsNVDA(b, "Numpad0+t"); got != "Numpad0+t" {
		t.Errorf("Num Lock on: numpadInsertAsNVDA(Numpad0+t) = %q", got)
	}
	// Sticky Keys on: a split key that is no NVDA key (Insert with
	// InsertNVDAKey off, Numpad0 with Num Lock on) latches nothing, and the
	// key after it is no NVDA+ gesture.
	b.nvda.settings.StickyKeys = true
	for _, k := range []string{"Insert", "Numpad0"} {
		if got, _, swallowed := stickyKeysPress(b, k); got != k || swallowed || b.nvda.stickyNVDA != "" {
			t.Errorf("Sticky Keys, %s no NVDA key: got %q, swallowed %v, latch %q", k, got, swallowed, b.nvda.stickyNVDA)
		}
		if got, _, _ := stickyKeysPress(b, "t"); got != "t" {
			t.Errorf("Sticky Keys, %s then t: got %q", k, got)
		}
	}
	// Num Lock off, the numpad's Insert is one: it latches by its own name.
	flipToggle(&b.nvda.keys, "NumLock")
	if stickyKeysPress(b, "Numpad0"); b.nvda.stickyNVDA != "Numpad0" {
		t.Errorf("Sticky Keys, Numpad0: latch %q", b.nvda.stickyNVDA)
	}
	if got, _, _ := stickyKeysPress(b, "t"); got != "NVDA+t" {
		t.Errorf("Sticky Keys, Numpad0, t: got %q", got)
	}
}
