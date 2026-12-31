package session

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// The toggle keys: NVDA says Caps Lock's, Num Lock's and Scroll Lock's new
// state ("caps lock on"), VoiceOver Caps Lock's alone (Announcements'
// "Announce when the Caps Lock key is pressed", on by default) while it is
// on; Caps Lock swaps typed letters' case, NVDA beeping for a lowercase
// one; Num Lock on, the numpad types digits on the page instead of NVDA's
// review commands, in both layouts, and input help names its keys as NVDA
// does then; CapsLock+ is Caps Lock then the key, unless
// NVDASettings.CapsLockNVDAKey makes it NVDA's. VoiceOver names a lone
// modifier with "Announce when a modifier key is pressed" on; NVDA never.
// The NVDA key (Insert, Caps Lock when it is one) does nothing alone, but
// pressed twice in one batch the second press is an ordinary key.
func TestE2EToggleKeys(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, editingServer(t), "/edit")
	// expectVO checks that NVDA said want, and VoiceOver, of the lock
	// states, beeps and modifier names, voWant.
	expectVO := func(label string, want, voWant []string, as ...action.Action) {
		t.Helper()
		nvda, vo, _ := browseStep(t, b, as...)
		if !reflect.DeepEqual(nvda, want) {
			t.Errorf("%s: NVDA %q, want %q", label, nvda, want)
		}
		var keys []string
		for _, v := range vo {
			switch {
			case strings.Contains(v, " lock "), strings.HasPrefix(v, "(sound: lowercase"),
				v == "shift", v == "control", v == "option", v == "command":
				keys = append(keys, v)
			}
		}
		if !reflect.DeepEqual(keys, voWant) {
			t.Errorf("%s: VoiceOver said %q, want %q", label, keys, voWant)
		}
	}
	expect := func(label string, want []string, as ...action.Action) {
		t.Helper()
		expectVO(label, want, nil, as...)
	}
	value := func(want string) {
		t.Helper()
		if v, err := b.active.Locator("#t").InputValue(); err != nil || v != want {
			t.Errorf("field value %q (%v), want %q", v, err, want)
		}
	}
	if err := b.active.Focus("#t"); err != nil {
		t.Fatal(err)
	}
	browseStep(t, b)

	// Caps Lock: capitals, and a beep for a lowercase letter (Shift).
	expectVO("Caps Lock", []string{"caps lock on"}, []string{"caps lock on"}, press("CapsLock"))
	expect("a with Caps Lock", []string{"(higher pitch)", "A"}, press("a"))
	expect("Shift+b with Caps Lock", []string{"b", "(sound: lowercase with caps lock beep)"}, press("Shift+b"))
	expect("typing with Caps Lock", []string{"(higher pitch)", "C", "d", "(sound: lowercase with caps lock beep)"}, typeText("#t", "cD"))
	expectVO("Caps Lock again", []string{"caps lock off"}, []string{"caps lock off"}, press("CapsLock"))
	expect("a without Caps Lock", []string{"a"}, press("a"))
	value("AbCda")

	// CapsLock+ is Caps Lock, then the key, by default.
	expectVO("CapsLock+e", []string{"caps lock on", "(higher pitch)", "E"}, []string{"caps lock on"}, press("CapsLock+e"))
	expectVO("Caps Lock off", []string{"caps lock off"}, []string{"caps lock off"}, press("CapsLock"))
	value("AbCdaE")

	// Num Lock: the numpad types; off, Numpad8 reads the review line.
	expect("Num Lock", []string{"num lock on"}, press("NumLock"))
	expect("Numpad8 with Num Lock", []string{"8"}, press("Numpad8"))
	expect("NumpadAdd with Num Lock", []string{"plus"}, press("NumpadAdd"))
	value("AbCdaE8+")
	// Input help names the Num Lock keys; Num Lock itself bypasses it.
	browseStep(t, b, press("NVDA+1"))
	expect("input help Numpad8", []string{"num Lock numpad 8", "8"}, press("Numpad8"))
	expect("input help NumpadAdd", []string{"num lock plus numpad plus", "plus"}, press("NumpadAdd"))
	expect("input help Num Lock", []string{"num lock off"}, press("NumLock"))
	expect("input help Caps Lock", []string{"caps lock"}, press("CapsLock"))
	if nvda, _, _ := browseStep(t, b, press("Numpad8")); len(nvda) == 0 || nvda[0] != "numpad 8" {
		t.Errorf("input help Numpad8, Num Lock off: NVDA %q", nvda)
	}
	browseStep(t, b, press("NVDA+1"))
	value("AbCdaE8+")
	if nvda, _, _ := browseStep(t, b, press("Numpad8")); !reflect.DeepEqual(nvda, []string{"Ab Cda E 8 plus"}) {
		t.Errorf("Numpad8, Num Lock off: NVDA %q, want the review line", nvda)
	}
	value("AbCdaE8+")

	// The laptop layout: the numpad with Num Lock on types too.
	SetNVDAKeyboardLayout(b, preset.NVDAKeyboardLaptop)
	expect("laptop Num Lock", []string{"num lock on"}, press("NumLock"))
	expect("laptop Numpad5", []string{"5"}, press("Numpad5"))
	expect("laptop Num Lock off", []string{"num lock off"}, press("NumLock"))
	SetNVDAKeyboardLayout(b, preset.NVDAKeyboardDesktop)
	value("AbCdaE8+5")

	expect("Scroll Lock", []string{"scroll lock on"}, press("ScrollLock"))
	expect("Scroll Lock off", []string{"scroll lock off"}, press("ScrollLock"))

	// VoiceOver's "Announce when the Caps Lock key is pressed" off: NVDA
	// still says it, VoiceOver nothing.
	SetVoiceOverCapsLock(b, false)
	expect("Caps Lock, VoiceOver's announcement off", []string{"caps lock on"}, press("CapsLock"))
	expect("Caps Lock off, VoiceOver's announcement off", []string{"caps lock off"}, press("CapsLock"))
	SetVoiceOverCapsLock(b, true)

	// A lone modifier: VoiceOver says nothing by default, its name with
	// "Announce when a modifier key is pressed" on; NVDA nothing either way.
	expect("Shift, modifier announcement off", []string{}, press("Shift"))
	SetVoiceOverModifierKeys(b, true)
	expectVO("Shift", []string{}, []string{"shift"}, press("Shift"))
	expectVO("Control", []string{}, []string{"control"}, press("Control"))
	expectVO("Option", []string{}, []string{"option"}, press("Option"))
	// Windows' Alt alone says "option" too, and focuses Chrome's app menu
	// button (chromeui.go), which NVDA alone hears; Escape gives focus back.
	expectVO("Alt", []string{"Chrome", "menu button", "sub Menu", "Customize and control Google Chrome"}, []string{"option"}, press("Alt"))
	browseStep(t, b, press("Escape"))
	expectVO("Meta", []string{}, []string{"command"}, press("Meta"))
	expectVO("c", []string{"c"}, nil, press("c"))
	SetVoiceOverModifierKeys(b, false)
	value("AbCdaE8+5c")

	// Caps Lock as an NVDA key: CapsLock+T is NVDA+T, Caps Lock alone
	// does nothing.
	set := preset.NVDADefaults()
	set.CapsLockNVDAKey = true
	SetNVDASettings(b, &set)
	expect("CapsLock+t as NVDA+T", []string{"Edit - Google Chrome"}, press("CapsLock+t"))
	expect("Caps Lock as an NVDA key", []string{}, press("CapsLock"))
	expect("a after it", []string{"a"}, press("a"))
	value("AbCdaE8+5ca")
	// Pressed twice in one batch (within multiPressTimeout), the second
	// press is an ordinary key: it toggles Caps Lock, NVDA saying so,
	// VoiceOver nothing; a third press is NVDA's again.
	expect("Caps Lock twice as an NVDA key", []string{"caps lock on"}, press("CapsLock"), press("CapsLock"))
	expect("b after it", []string{"(higher pitch)", "B"}, press("b"))
	expect("Caps Lock three times as an NVDA key", []string{"caps lock off"}, press("CapsLock"), press("CapsLock"), press("CapsLock"))
	expect("c after it", []string{"c"}, press("c"))
	value("AbCdaE8+5caBc")
	SetNVDASettings(b, nil)

	// Insert, the NVDA key, alone: NVDA keeps it; pressed twice in one
	// batch, the second press reaches the page.
	if _, err := b.active.Evaluate(`() => { window.inserts = 0; document.addEventListener('keydown', e => { if (e.key === 'Insert') window.inserts++ }, true) }`); err != nil {
		t.Fatal(err)
	}
	inserts := func(label string, want int) {
		t.Helper()
		if n, err := b.active.Evaluate(`() => window.inserts`); err != nil || fmt.Sprint(n) != fmt.Sprint(want) {
			t.Errorf("%s: the page got Insert %v times (%v), want %d", label, n, err, want)
		}
	}
	expect("Insert", []string{}, press("Insert"))
	inserts("Insert", 0)
	expect("Insert twice", []string{}, press("Insert"), press("Insert"))
	inserts("Insert twice", 1)
	expect("NVDA three times", []string{}, press("NVDA"), press("NVDA"), press("NVDA"))
	inserts("NVDA three times", 2)
	value("AbCdaE8+5caBc")

	// Windows Sticky Keys on, Caps Lock an NVDA key: Caps Lock latches
	// NVDA's key (a 1984 Hz beep) instead of toggling, T after it is
	// NVDA+T; pressed twice it locks, a third time it is released (496 Hz),
	// Caps Lock never toggled. Insert pressed twice doesn't reach the page.
	set = preset.NVDADefaults()
	set.CapsLockNVDAKey, set.StickyKeys = true, true
	SetNVDASettings(b, &set)
	expect("Sticky Keys: Caps Lock", []string{stickyNVDABeep}, press("CapsLock"))
	expect("Sticky Keys: Caps Lock, t", []string{"Edit - Google Chrome"}, press("t"))
	expect("Sticky Keys: Caps Lock twice", []string{stickyNVDABeep, stickyNVDABeep}, press("CapsLock"), press("CapsLock"))
	expect("Sticky Keys: Caps Lock released", []string{stickyNVDAReleaseBeep}, press("CapsLock"))
	expect("Sticky Keys: d after it", []string{"d"}, press("d"))
	value("AbCdaE8+5caBcd")
	// Insert after a latched Caps Lock moves the latch, beeping again.
	expect("Sticky Keys: Caps Lock, Insert", []string{stickyNVDABeep, stickyNVDABeep}, press("CapsLock"), press("Insert"))
	expect("Sticky Keys: Insert locks", []string{stickyNVDABeep}, press("Insert"))
	expect("Sticky Keys: Insert released", []string{stickyNVDAReleaseBeep}, press("Insert"))
	inserts("Sticky Keys", 2)
	// A Shift between keeps the latch; VoiceOver hears Shift as Shift.
	SetVoiceOverModifierKeys(b, true)
	expectVO("Sticky Keys: Insert, Shift", []string{stickyNVDABeep}, []string{"shift"}, press("Insert"), press("Shift"))
	expect("Sticky Keys: Insert, Shift, t", []string{"Edit - Google Chrome"}, press("t"))
	SetVoiceOverModifierKeys(b, false)
	// Typed text gets the latched key too: Insert, then typing "te", is
	// NVDA+T, then e typed.
	expect("Sticky Keys: Insert, typing", []string{stickyNVDABeep, "Edit - Google Chrome", "e"}, press("Insert"), typeText("#t", "te"))
	value("AbCdaE8+5caBcde")
	SetNVDASettings(b, nil)
}
