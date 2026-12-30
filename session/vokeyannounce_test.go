package session

import (
	"reflect"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// With Caps Lock VoiceOver's modifier, CapsLock+<key> is VO+<key>; with
// "control option" (the default), with Caps Lock NVDA's or with no screen
// reader, the key stays as written.
func TestCapsLockAsVO(t *testing.T) {
	newBrowser := func(m preset.VoiceOverModifier, nvdaKey bool) *Browser {
		b := &Browser{}
		b.announcer = &announcer{nvda: nvdaOf(b)}
		b.nvda.settings.CapsLockNVDAKey = nvdaKey
		SetVoiceOverModifier(b, m)
		return b
	}
	for _, m := range []preset.VoiceOverModifier{preset.VoiceOverModifierEither, preset.VoiceOverModifierCapsLock} {
		b := newBrowser(m, false)
		for in, want := range map[string]string{
			"CapsLock+ArrowRight":      "VO+ArrowRight",
			"CapsLock+Shift+ArrowDown": "VO+Shift+ArrowDown",
			"capslock+Semicolon":       "VO+Semicolon",
			"Shift+CapsLock+ArrowDown": "VO+Shift+ArrowDown",
			"CapsLock":                 "CapsLock",
			"VO+ArrowRight":            "VO+ArrowRight",
			"Control+Alt+ArrowRight":   "Control+Alt+ArrowRight", // NVDA's table keys stay the keys they are
			"NVDA+ArrowDown":           "NVDA+ArrowDown",
			"NVDA+CapsLock+T":          "NVDA+CapsLock+T", // NVDA+ keys stay NVDA's
		} {
			if got := capsLockAsVO(b, in); got != want {
				t.Errorf("%q, %q: %q, want %q", m, in, got, want)
			}
		}
		if k := parseKey(capsLockAsVO(b, "CapsLock+A")); k != (key{base: "a", vo: true}) {
			t.Errorf("%q: CapsLock+A parsed %+v, want VO+A", m, k)
		}
	}
	for _, b := range []*Browser{
		newBrowser("", false),
		newBrowser(preset.VoiceOverModifierControlOption, false),
		newBrowser(preset.VoiceOverModifierEither, true),    // Caps Lock NVDA's
		{voiceOverModifier: preset.VoiceOverModifierEither}, // no screen reader
	} {
		if got := capsLockAsVO(b, "CapsLock+ArrowRight"); got != "CapsLock+ArrowRight" {
			t.Errorf("%q (NVDA key %v): %q, want the key as written", b.voiceOverModifier, nvdaSettingsOf(b.nvda).CapsLockNVDAKey, got)
		}
	}
}

// Modes that take every key (VO lock, Find, keyboard help) get Caps Lock
// presses as before: VoiceOver keeps none and promises no toggle.
func TestVoiceOverCapsLockSkippedInOwnKeyModes(t *testing.T) {
	for name, set := range map[string]func(*voState){
		"vo lock":  func(v *voState) { v.locked = true },
		"find":     func(v *voState) { v.findOpen = true },
		"key help": func(v *voState) { v.keyHelp = true },
	} {
		b := &Browser{}
		b.announcer = &announcer{nvda: nvdaOf(b), vo: &voState{}}
		SetVoiceOverModifier(b, preset.VoiceOverModifierEither)
		set(b.announcer.vo)
		for i := 0; i < 2; i++ {
			if kept, msg := voCapsLockAlone(b, "CapsLock"); kept || msg != nil {
				t.Errorf("%s: press %d kept (%v) or reported %v", name, i+1, kept, msg)
			}
		}
	}
}

// With Caps Lock VoiceOver's modifier, a lone Caps Lock does nothing; the
// second of two in a row is a Caps Lock press, which toggles Caps Lock,
// VoiceOver and NVDA saying so. Another action between, or a new batch
// (resetRepeats), starts the count again.
func TestVoiceOverCapsLockDoublePress(t *testing.T) {
	b := &Browser{}
	b.announcer = &announcer{nvda: nvdaOf(b)}
	SetVoiceOverModifier(b, preset.VoiceOverModifierEither)
	// press is perform's path for a lone Caps Lock: VoiceOver's first, then
	// NVDA's toggle key as before.
	press := func() bool {
		t.Helper()
		if kept, msg := voCapsLockAlone(b, "CapsLock"); kept {
			if msg == nil {
				t.Fatal("kept Caps Lock reports nothing")
			}
			return true
		}
		if _, _, err := nvdaKey(b, "CapsLock"); err != nil {
			t.Fatal(err)
		}
		return false
	}
	if !press() || b.nvda.keys.capsLock || len(b.announcer.said) != 0 {
		t.Errorf("CapsLock once: caps lock %v, said %v", b.nvda.keys.capsLock, b.announcer.said)
	}
	if press() || !b.nvda.keys.capsLock {
		t.Errorf("CapsLock twice: kept, or caps lock %v", b.nvda.keys.capsLock)
	}
	if got, want := preset.VoiceOverSaid(b.announcer.said), []string{"caps lock on"}; !reflect.DeepEqual(got, want) {
		t.Errorf("CapsLock twice: VoiceOver said %q, want %q", got, want)
	}
	if got, want := preset.NVDASaid(b.announcer.said), []string{"caps lock on"}; !reflect.DeepEqual(got, want) {
		t.Errorf("CapsLock twice: NVDA said %q, want %q", got, want)
	}
	// The third press is kept again, the fourth toggles back.
	b.announcer.said = nil
	if !press() || press() || b.nvda.keys.capsLock {
		t.Errorf("CapsLock four times: caps lock %v", b.nvda.keys.capsLock)
	}
	if got, want := preset.VoiceOverSaid(b.announcer.said), []string{"caps lock off"}; !reflect.DeepEqual(got, want) {
		t.Errorf("CapsLock four times: VoiceOver said %q, want %q", got, want)
	}
	// A new batch between two presses: each is a first press.
	b.announcer.said = nil
	press()
	resetRepeats(b)
	if !press() || b.nvda.keys.capsLock || len(b.announcer.said) != 0 {
		t.Errorf("CapsLock in two batches: caps lock %v, said %v", b.nvda.keys.capsLock, b.announcer.said)
	}
	// With "Announce when the Caps Lock key is pressed" off VoiceOver says
	// nothing as it toggles; NVDA still does.
	resetRepeats(b)
	b.announcer.said = nil
	SetVoiceOverCapsLock(b, false)
	press()
	press()
	if got := preset.VoiceOverSaid(b.announcer.said); !b.nvda.keys.capsLock || len(got) != 0 {
		t.Errorf("Caps Lock announcement off: caps lock %v, VoiceOver said %q", b.nvda.keys.capsLock, got)
	}
	// Under "control option", or with Caps Lock NVDA's, VoiceOver keeps no
	// press.
	SetVoiceOverModifier(b, preset.VoiceOverModifierControlOption)
	if kept, _ := voCapsLockAlone(b, "CapsLock"); kept {
		t.Error(`"control option": VoiceOver kept Caps Lock`)
	}
	SetVoiceOverModifier(b, preset.VoiceOverModifierCapsLock)
	b.nvda.settings.CapsLockNVDAKey = true
	if kept, _ := voCapsLockAlone(b, "CapsLock"); kept {
		t.Error("CapsLockNVDAKey on: VoiceOver kept Caps Lock")
	}
	b.nvda.settings.CapsLockNVDAKey = false
	// Caps Lock with another key isn't a lone press.
	for _, k := range []string{"Shift+CapsLock", "CapsLock+a", "VO+CapsLock"} {
		if kept, _ := voCapsLockAlone(b, k); kept {
			t.Errorf("%q kept as a lone Caps Lock", k)
		}
	}
}
