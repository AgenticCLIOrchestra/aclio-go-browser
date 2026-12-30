package session

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// VoiceOver's General > "VoiceOver modifier" with Caps Lock one of its keys:
// CapsLock+<key> is VO+<key> (the cursor, the VO lock, keyboard help), NVDA
// hearing nothing and the page getting nothing; a lone Caps Lock does
// nothing, two in a row toggle Caps Lock, VoiceOver saying "caps lock on".
// "control option" (the default) keeps Caps Lock the keyboard's, and
// CapsLockNVDAKey keeps it NVDA's.
func TestE2EVoiceOverCapsLockModifier(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, rotorServer(t), "/")
	SetVoiceOverModifier(b, preset.VoiceOverModifierEither)
	cursor := func() int {
		a := b.announcer
		a.mu.Lock()
		defer a.mu.Unlock()
		return voCursorAt(a)
	}
	capsLock := func() bool {
		a := b.announcer
		a.mu.Lock()
		defer a.mu.Unlock()
		return b.nvda.keys.capsLock
	}
	step := func(act action.Action, want []string, result string) {
		t.Helper()
		nvda, vo, results := browseStep(t, b, act)
		if len(nvda) != 0 || !sameSpeech(vo, want) || len(results) == 0 || !strings.Contains(results[len(results)-1], result) {
			t.Errorf("%+v: NVDA %q, VoiceOver %q, results %q; want VoiceOver %q, %q", act.Data, nvda, vo, results, want, result)
		}
	}
	lockWords := func(vo []string) []string {
		var got []string
		for _, v := range vo {
			if strings.Contains(v, "caps lock") {
				got = append(got, v)
			}
		}
		return got
	}

	// CapsLock+ArrowRight moves the VoiceOver cursor as VO+ArrowRight does,
	// NVDA hearing nothing (CapsLock+Command+H, VO-Command-H, to the first
	// heading, then on to its text: neither takes focus, which NVDA would
	// hear).
	if nvda, vo, _ := browseStep(t, b, press("CapsLock+Command+H")); len(nvda) != 0 || len(vo) == 0 || vo[0] != "Welcome" {
		t.Errorf("CapsLock+Command+H: NVDA %q, VoiceOver %q; want the heading Welcome", nvda, vo)
	}
	before := cursor()
	nvda, vo, results := browseStep(t, b, press("CapsLock+ArrowRight"))
	if len(nvda) != 0 || len(vo) == 0 || cursor() == before {
		t.Errorf("CapsLock+ArrowRight: NVDA %q, VoiceOver %q; want the VoiceOver cursor moved, NVDA silent", nvda, vo)
	}
	if len(results) != 1 || !strings.Contains(results[0], "didn't reach the page") {
		t.Errorf("CapsLock+ArrowRight: result %q", results)
	}
	moved := cursor()
	browseStep(t, b, press("VO+ArrowLeft"))
	if nvda, again, _ := browseStep(t, b, press("VO+ArrowRight")); len(nvda) != 0 || !reflect.DeepEqual(again, vo) || cursor() != moved {
		t.Errorf("VO+ArrowRight from the same item: NVDA %q, VoiceOver %q; want %q as CapsLock+ArrowRight", nvda, again, vo)
	}
	if nvda, vo, _ := browseStep(t, b, press("CapsLock+Shift+ArrowDown")); len(nvda) != 0 || len(lockWords(vo)) != 0 || capsLock() {
		t.Errorf("CapsLock+Shift+ArrowDown: NVDA %q, VoiceOver %q, caps lock %v", nvda, vo, capsLock())
	}
	browseStep(t, b, press("VO+Shift+ArrowUp"))

	// The VO lock and keyboard help take Caps Lock combinations too.
	step(press("CapsLock+Semicolon"), []string{"VO lock on"}, "locked")
	before = cursor()
	if nvda, vo, _ := browseStep(t, b, press("ArrowRight")); len(nvda) != 0 || len(vo) == 0 || cursor() == before {
		t.Errorf("ArrowRight with the VO lock: NVDA %q, VoiceOver %q; want the VoiceOver cursor moved", nvda, vo)
	}
	step(press("CapsLock+Semicolon"), []string{"VO lock off"}, "unlocked")
	step(press("CapsLock+K"), []string{"keyboard help on"}, "started keyboard help")
	before = cursor()
	step(press("CapsLock+ArrowRight"), []string{"Control-Option-Right Arrow", "Move the VoiceOver cursor to the right"}, "Move the VoiceOver cursor to the right")
	step(press("Escape"), []string{"keyboard help off"}, "left keyboard help")
	if after := cursor(); after != before {
		t.Errorf("keyboard help moved the VoiceOver cursor from %d to %d", before, after)
	}
	if keys := pageKeys(t, b); len(keys) != 0 {
		t.Errorf("the page got keys %v", keys)
	}

	// A lone Caps Lock is silent and doesn't toggle; two in a row do.
	if nvda, vo, results := browseStep(t, b, press("CapsLock")); len(nvda) != 0 || len(vo) != 0 || capsLock() ||
		len(results) != 1 || !strings.Contains(results[0], "VoiceOver's modifier key") {
		t.Errorf("CapsLock once: NVDA %q, VoiceOver %q, caps lock %v, results %q", nvda, vo, capsLock(), results)
	}
	if keys := pageKeys(t, b); len(keys) != 0 {
		t.Errorf("CapsLock once: the page got keys %v", keys)
	}
	nvda, vo, _ = browseStep(t, b, press("CapsLock"), press("CapsLock"))
	if got := lockWords(vo); !capsLock() || !reflect.DeepEqual(got, []string{"caps lock on"}) || !reflect.DeepEqual(nvda, []string{"caps lock on"}) {
		t.Errorf("CapsLock twice: caps lock %v, NVDA %q, VoiceOver %q; want \"caps lock on\"", capsLock(), nvda, vo)
	}
	if keys := pageKeys(t, b); !reflect.DeepEqual(keys, []any{"CapsLock"}) {
		t.Errorf("CapsLock twice: the page got keys %v, want one CapsLock", keys)
	}
	nvda, vo, _ = browseStep(t, b, press("CapsLock"), press("CapsLock"))
	if got := lockWords(vo); capsLock() || !reflect.DeepEqual(got, []string{"caps lock off"}) || !reflect.DeepEqual(nvda, []string{"caps lock off"}) {
		t.Errorf("CapsLock twice again: caps lock %v, NVDA %q, VoiceOver %q; want \"caps lock off\"", capsLock(), nvda, vo)
	}
	// Another key between the presses, or a batch apart: no double press.
	if _, vo, _ := browseStep(t, b, press("CapsLock"), press("VO+ArrowLeft"), press("CapsLock")); capsLock() || len(lockWords(vo)) != 0 {
		t.Errorf("CapsLock, VO+ArrowLeft, CapsLock: caps lock %v, VoiceOver %q", capsLock(), vo)
	}
	browseStep(t, b, press("CapsLock"))
	if _, vo, _ := browseStep(t, b, press("CapsLock")); capsLock() || len(lockWords(vo)) != 0 {
		t.Errorf("CapsLock in two batches: caps lock %v, VoiceOver %q", capsLock(), vo)
	}

	// With Caps Lock NVDA's modifier key it stays NVDA's.
	SetNVDASettings(b, settingsWith(func(s *preset.NVDASettings) { s.CapsLockNVDAKey = true }))
	if nvda, vo, results := browseStep(t, b, press("CapsLock")); len(nvda) != 0 || len(vo) != 0 || capsLock() ||
		len(results) != 1 || !strings.Contains(results[0], "one of NVDA's modifier keys") {
		t.Errorf("CapsLock, NVDA's key: NVDA %q, VoiceOver %q, results %q", nvda, vo, results)
	}
	SetNVDASettings(b, nil)

	// "control option": Caps Lock toggles at once, both readers saying so,
	// and CapsLock+ is Caps Lock, then the key, as before.
	SetVoiceOverModifier(b, preset.VoiceOverModifierControlOption)
	nvda, vo, _ = browseStep(t, b, press("CapsLock"))
	if got := lockWords(vo); !capsLock() || !reflect.DeepEqual(got, []string{"caps lock on"}) || !reflect.DeepEqual(nvda, []string{"caps lock on"}) {
		t.Errorf("control option, CapsLock: caps lock %v, NVDA %q, VoiceOver %q", capsLock(), nvda, vo)
	}
	nvda, vo, _ = browseStep(t, b, press("CapsLock+ArrowRight"))
	if capsLock() || len(nvda) == 0 || nvda[0] != "caps lock off" || !slices.Contains(vo, "caps lock off") {
		t.Errorf("control option, CapsLock+ArrowRight: caps lock %v, NVDA %q, VoiceOver %q; want Caps Lock pressed first", capsLock(), nvda, vo)
	}
}
