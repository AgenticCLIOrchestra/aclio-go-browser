package session

import (
	"reflect"
	"slices"
	"strings"
	"testing"
)

// VoiceOver's NumPad Commander: VO-Clear turns it on, and the keypad's keys
// then run VoiceOver's commands, said as the VO key of each says it. The
// keypad keys are pressed on one page and the VO keys on the same page in
// another browser, step by step, and VoiceOver and NVDA must hear the same
// for both: NVDA hears no keypad key (in browse or focus mode), and the page
// gets none. Off, the default, the keypad's keys are NVDA's as ever.
func TestE2EVoiceOverNumPadCommander(t *testing.T) {
	e2e(t)
	srv := liveServer(t)
	keys := openAnnouncing(t, srv, "/blank")
	pad := openAnnouncing(t, srv, "/blank")
	for _, b := range []*Browser{keys, pad} {
		do(t, b, js(trackpadPage)) // voicePage, Save counting its clicks, the page's keys kept (takePageKeys)
		TakeAnnouncements(b)
	}

	// Off: Numpad8 is NVDA's review key (it reads the review cursor's line),
	// VoiceOver says nothing.
	if nvda, vo, _ := browseStep(t, pad, press("Numpad8")); len(vo) != 0 || len(nvda) == 0 {
		t.Errorf("Numpad8 with NumPad Commander off: VoiceOver %q, NVDA %q; want NVDA's review key", vo, nvda)
	}
	takePageKeys(t, pad)
	if nvda, vo, results := browseStep(t, pad, press("VO+Clear")); !reflect.DeepEqual(vo, []string{"NumPad Commander on"}) || len(nvda) != 0 || len(results) != 1 || !strings.Contains(results[0], "turned NumPad Commander on") {
		t.Errorf("VO+Clear: VoiceOver %q, NVDA %q, results %q", vo, nvda, results)
	}

	// step presses keypad key np and key, and checks both are heard alike;
	// it returns what VoiceOver said.
	step := func(np, key string) []string {
		t.Helper()
		kNVDA, kVO, _ := browseStep(t, keys, press(key))
		pNVDA, pVO, results := browseStep(t, pad, press(np))
		if !sameSpeech(pVO, kVO) || !sameSpeech(pNVDA, kNVDA) {
			t.Errorf("%s: VoiceOver %q, NVDA %q (%q); %s: VoiceOver %q, NVDA %q", np, pVO, pNVDA, results, key, kVO, kNVDA)
		}
		if len(results) == 0 || !strings.HasPrefix(results[len(results)-1], "NumPad Commander, "+np+" (") {
			t.Errorf("%s: results %q, want them to name the key and its command", np, results)
		}
		if ks := takePageKeys(t, pad); len(ks) != 0 {
			t.Errorf("%s: the page got keydowns %v", np, ks)
		}
		return pVO
	}
	if vo := step("Numpad6", "VO+ArrowRight"); !reflect.DeepEqual(vo, []string{"Top", "heading level 1", onPage("heading level 1"), exitHint}) {
		t.Errorf("Numpad6: VoiceOver %q, want the first heading", vo)
	}
	step("Numpad6", "VO+ArrowRight")
	if vo := step("Numpad4", "VO+ArrowLeft"); !reflect.DeepEqual(vo, []string{"Top", "heading level 1", onPage("heading level 1"), exitHint}) {
		t.Errorf("Numpad4: VoiceOver %q, want the first heading again", vo)
	}
	// Keypad 0 held finds on the web: the next heading.
	if vo := step("Numpad0+Numpad5", "VO+Command+H"); len(vo) == 0 || vo[0] != "Mid" {
		t.Errorf("Numpad0+Numpad5: VoiceOver %q, want the next heading", vo)
	}
	step("Numpad0+Numpad4", "VO+Command+Shift+H")
	// To the Save button, and press it with Numpad5.
	for range 8 {
		if vo := step("Numpad6", "VO+ArrowRight"); slices.Contains(vo, "Save") {
			break
		}
	}
	step("Numpad5", "VO+Space")
	for _, b := range []*Browser{keys, pad} {
		if v, err := b.active.Evaluate(`() => window.clicks`); err != nil || v != 1 {
			t.Errorf("Save clicked %v times (%v), want once", v, err)
		}
	}
	// NVDA's focus mode doesn't take them either.
	for _, b := range []*Browser{keys, pad} {
		browseStep(t, b, press("NVDA+Space"))
	}
	step("Numpad4", "VO+ArrowLeft")
	for _, b := range []*Browser{keys, pad} {
		browseStep(t, b, press("NVDA+Space"))
	}
	// NumpadSubtract opens the VoiceOver Help menu, NumpadDecimal (Escape)
	// closes it; with nothing open, Escape does nothing.
	if vo := step("NumpadSubtract", "VO+H"); !reflect.DeepEqual(vo, []string{"Help", "Commands"}) {
		t.Errorf("NumpadSubtract: VoiceOver %q, want the Help menu", vo)
	}
	if !voMenuOpen(pad) {
		t.Error("NumpadSubtract opened no menu")
	}
	if nvda, _, results := browseStep(t, pad, press("NumpadDecimal")); len(nvda) != 0 || voMenuOpen(pad) || len(results) == 0 || !strings.HasPrefix(results[0], "NumPad Commander, NumpadDecimal (Escape): ") {
		t.Errorf("NumpadDecimal in the Help menu: NVDA %q, results %q, menu open %v", nvda, results, voMenuOpen(pad))
	}
	browseStep(t, keys, press("Escape"))
	if nvda, vo, results := browseStep(t, pad, press("NumpadDecimal")); len(nvda) != 0 || len(vo) != 0 || len(results) != 1 || !strings.Contains(results[0], "nothing happened") {
		t.Errorf("NumpadDecimal with nothing open: VoiceOver %q, NVDA %q, results %q", vo, nvda, results)
	}
	// Unassigned keys, and a command the session lacks, do nothing and reach
	// no one: no digit is typed.
	for _, k := range []string{"Numpad3", "Numpad0", "NumpadEnter", "Command+Numpad1", "Option+Numpad7", "Command+Shift+Numpad4"} {
		if nvda, vo, results := browseStep(t, pad, press(k)); len(nvda) != 0 || len(vo) != 0 || len(results) != 1 || !strings.Contains(results[0], "reached neither NVDA nor the page") {
			t.Errorf("%s: VoiceOver %q, NVDA %q, results %q; want nothing done", k, vo, nvda, results)
		}
	}
	if ks := takePageKeys(t, pad); len(ks) != 0 {
		t.Errorf("the page got keydowns %v", ks)
	}
	// The Commands menu runs an assignment as its key does.
	browseStep(t, pad, press("VO+H+H"))
	browseStep(t, pad, press("ArrowRight"))
	browseStep(t, pad, typeKeys("move right"))
	if nvda, vo, results := browseStep(t, pad, press("Enter")); len(nvda) != 0 || len(vo) == 0 || voMenuOpen(pad) || len(results) == 0 || !strings.Contains(results[len(results)-1], "ran Numpad6 (Move right)") {
		t.Errorf("Return on Move right: VoiceOver %q, NVDA %q, results %q", vo, nvda, results)
	}
	// NVDA+ keys stay NVDA's.
	if nvda, vo, _ := browseStep(t, pad, press("NVDA+Numpad5")); len(nvda) == 0 || len(vo) != 0 {
		t.Errorf("NVDA+Numpad5: VoiceOver %q, NVDA %q; want NVDA's object report", vo, nvda)
	}

	// Off again (VO+NumLock, the Clear key's code): the keypad is NVDA's.
	if nvda, vo, _ := browseStep(t, pad, press("VO+NumLock")); !reflect.DeepEqual(vo, []string{"NumPad Commander off"}) || len(nvda) != 0 {
		t.Errorf("VO+NumLock: VoiceOver %q, NVDA %q", vo, nvda)
	}
	if nvda, vo, _ := browseStep(t, pad, press("Numpad8")); len(vo) != 0 || len(nvda) == 0 {
		t.Errorf("Numpad8 with NumPad Commander off again: VoiceOver %q, NVDA %q; want NVDA's review key", vo, nvda)
	}
}
