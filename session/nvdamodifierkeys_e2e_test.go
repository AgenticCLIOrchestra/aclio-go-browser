package session

import (
	"reflect"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// NVDA's modifier keys (Keyboard settings' "Select NVDA Modifier Keys",
// keyboard.NVDAModifierKeys): by default the numpad's and the extended
// Insert key. Unchecked in the panel, Insert is a plain key: Insert+T is
// Insert, then T, both reaching the page, NVDA saying nothing for them,
// and VoiceOver hearing them as it hears any page key. With Caps Lock the
// only NVDA key, CapsLock+T reports the title. With none checked, OK
// refuses (isValid, #2871) and nothing is saved.
func TestE2ENVDAModifierKeys(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, pageServer(t, `<!doctype html><title>Keys</title><button id="go">Go</button>
<script>window.keys = []; document.addEventListener('keydown', (e) => window.keys.push(e.key), true)</script>`), "/")
	if err := b.active.Focus("#go"); err != nil {
		t.Fatal(err)
	}
	// Focus mode on the button: a letter reaches the page, with no echo.
	browseStep(t, b, nvdaMode(action.NVDAModeFocus))
	takePageKeys(t, b)
	const title = "Keys - Google Chrome"
	// expect presses key and checks what NVDA said, the page got and
	// VoiceOver said.
	expect := func(label, key string, nvdaWant, pageWant, voWant []string) {
		t.Helper()
		nvda, vo, results := browseStep(t, b, press(key))
		if !reflect.DeepEqual(nvda, nvdaWant) && (len(nvda) != 0 || len(nvdaWant) != 0) {
			t.Errorf("%s: NVDA %q (%q), want %q", label, nvda, results, nvdaWant)
		}
		if got := takePageKeys(t, b); !reflect.DeepEqual(got, pageWant) && (len(got) != 0 || len(pageWant) != 0) {
			t.Errorf("%s: the page got %q, want %q", label, got, pageWant)
		}
		if !reflect.DeepEqual(vo, voWant) && (len(vo) != 0 || len(voWant) != 0) {
			t.Errorf("%s: VoiceOver %q, want %q", label, vo, voWant)
		}
	}

	// The defaults: both Insert keys are NVDA's.
	expect("Insert+t", "Insert+t", []string{title}, nil, nil)
	expect("Numpad0+t", "Numpad0+t", []string{title}, nil, nil)
	expect("NVDA+t", "NVDA+t", []string{title}, nil, nil)
	expect("Insert alone", "Insert", nil, nil, nil)
	// VoiceOver's feed for a plain page key, to compare with.
	expect("t", "t", nil, []string{"t"}, nil)

	// Insert unchecked in the Keyboard panel: OK writes the three keys.
	browseStep(t, b, press("NVDA+Control+K"))
	if nvda, _, _ := browseStep(t, b, press("Tab")); !reflect.DeepEqual(nvda, []string{"Select NVDA Modifier Keys", "list", "Alt plus S", "caps lock", "check box", "not checked"}) {
		t.Errorf("Tab to the modifier keys: NVDA %q", nvda)
	}
	if nvda, _, _ := browseStep(t, b, press("End"), press("Space")); !reflect.DeepEqual(nvda, []string{"insert", "check box", "checked", "not checked"}) {
		t.Errorf("insert unchecked: NVDA %q", nvda)
	}
	browseStep(t, b, press("Enter"))
	if s := NVDASettings(b); s.InsertNVDAKey || !s.NumpadInsertNVDAKey || s.CapsLockNVDAKey {
		t.Fatalf("after OK: Caps Lock %v, numpad Insert %v, Insert %v; want the numpad Insert alone", s.CapsLockNVDAKey, s.NumpadInsertNVDAKey, s.InsertNVDAKey)
	}
	browseStep(t, b, nvdaMode(action.NVDAModeFocus))
	takePageKeys(t, b)
	expect("Insert+t, Insert unchecked", "Insert+t", nil, []string{"Insert", "t"}, nil)
	expect("Insert alone, Insert unchecked", "Insert", nil, []string{"Insert"}, nil)
	expect("NVDA+t, Insert unchecked", "NVDA+t", []string{title}, nil, nil)
	expect("Numpad0+t, Insert unchecked", "Numpad0+t", []string{title}, nil, nil)
	// Num Lock on: NVDA pressed twice passes the NVDA key, never a digit,
	// and NVDA echoes nothing for it.
	browseStep(t, b, press("NumLock"))
	takePageKeys(t, b)
	nvda, _, _ := browseStep(t, b, press("NVDA"), press("NVDA"))
	if len(nvda) != 0 {
		t.Errorf("NVDA twice, Num Lock on: NVDA said %q", nvda)
	}
	if got := takePageKeys(t, b); !reflect.DeepEqual(got, []string{"Insert"}) {
		t.Errorf("NVDA twice, Num Lock on: the page got %q, want Insert", got)
	}
	browseStep(t, b, press("NumLock"))
	takePageKeys(t, b)

	// Caps Lock the only NVDA key: CapsLock+T is NVDA+T, Insert+T and
	// Numpad0+T plain keys.
	SetNVDASettings(b, settingsWith(func(s *preset.NVDASettings) {
		s.CapsLockNVDAKey, s.NumpadInsertNVDAKey, s.InsertNVDAKey = true, false, false
	}))
	expect("CapsLock+t, Caps Lock only", "CapsLock+t", []string{title}, nil, nil)
	expect("NVDA+t, Caps Lock only", "NVDA+t", []string{title}, nil, nil)
	expect("Insert+t, Caps Lock only", "Insert+t", nil, []string{"Insert", "t"}, nil)
	expect("Caps Lock alone, Caps Lock only", "CapsLock", nil, nil, nil)

	// None checked: OK refuses, with NVDA's message box, and the dialog
	// stays open; Escape leaves the settings as they were.
	SetNVDASettings(b, nil)
	browseStep(t, b, press("NVDA+Control+K"), press("Tab"))
	browseStep(t, b, press("ArrowDown"), press("Space"), press("ArrowDown"), press("Space"))
	nvda, vo, _ := browseStep(t, b, press("Enter"))
	if want := []string{"Invalid configuration", "dialog",
		"At least one key must be used as the NVDA key. Category: Keyboard Option: Select NVDA Modifier Keys",
		"OK", "button"}; !reflect.DeepEqual(nvda, want) || len(vo) != 0 {
		t.Errorf("OK with no NVDA key: NVDA %q (VoiceOver %q), want %q", nvda, vo, want)
	}
	if s := NVDASettings(b); !s.InsertNVDAKey || !s.NumpadInsertNVDAKey || s.CapsLockNVDAKey {
		t.Errorf("refused, yet saved: Caps Lock %v, numpad Insert %v, Insert %v", s.CapsLockNVDAKey, s.NumpadInsertNVDAKey, s.InsertNVDAKey)
	}
	if nvda, _, _ := browseStep(t, b, press("Enter")); !reflect.DeepEqual(nvda, []string{"NVDA Settings: Keyboard (normal configuration)", "dialog", "Keyboard", "property page",
		"Select NVDA Modifier Keys", "list", "Alt plus S", "insert", "check box", "not checked"}) {
		t.Errorf("the message box closed: NVDA %q, want the dialog and the list again", nvda)
	}
	browseStep(t, b, press("Escape"))
	if s := NVDASettings(b); !reflect.DeepEqual(s, preset.NVDADefaults()) {
		t.Errorf("after Escape: settings %+v, want the defaults", s)
	}
	browseStep(t, b, nvdaMode(action.NVDAModeFocus))
	takePageKeys(t, b)
	expect("Insert+t after the refusal", "Insert+t", []string{title}, nil, nil)
}
