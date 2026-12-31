package session

import (
	"reflect"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// stickyBrowser is a browser with no page whose NVDA runs on a machine with
// Windows Sticky Keys on (its default audible feedback and tri-state).
func stickyBrowser() *Browser {
	b := &Browser{}
	b.announcer = &announcer{nvda: nvdaOf(b)}
	b.nvda.settings.StickyKeys = true
	return b
}

// stickyPressKey is a key pressed as perform presses it: Sticky Keys'
// latch first, then NVDA (nvdaKey) unless the press was swallowed. It
// returns the key NVDA got ("" when swallowed) and whether NVDA kept it.
func stickyPressKey(t *testing.T, b *Browser, k string) (string, bool) {
	t.Helper()
	got, _, swallowed := stickyKeysPress(b, k)
	if swallowed {
		return "", true
	}
	handled, _, err := nvdaKey(b, got)
	if err != nil {
		t.Fatalf("%s: %v", k, err)
	}
	return got, handled
}

// keyboardHandler's _handleNVDAModifierKey and _updateCurrentModifiers:
// the NVDA key latches, the same key again locks (SKF_TRISTATE) or
// releases, another NVDA key moves the latch, Shift, Control, Alt and
// Windows keep it and any other key drops it unless it is locked.
func TestStickyNVDAStateMachine(t *testing.T) {
	st := &nvdaState{settings: preset.NVDADefaults()}
	tri := st.settings
	tri.StickyKeys = true
	two := tri
	two.StickyKeysLockModifiers = false

	if ev := stickyNVDAKeyDown(st, tri, "Insert"); ev != stickyLatched || st.stickyNVDA != "Insert" || st.stickyNVDALocked {
		t.Fatalf("Insert: %v, latch %q locked %v", ev, st.stickyNVDA, st.stickyNVDALocked)
	}
	if ev := stickyNVDAKeyDown(st, tri, "Insert"); ev != stickyLocked || st.stickyNVDA != "Insert" || !st.stickyNVDALocked {
		t.Fatalf("Insert twice, tri-state: %v, latch %q locked %v", ev, st.stickyNVDA, st.stickyNVDALocked)
	}
	// Locked: every key keeps it.
	for _, plain := range []bool{false, true, false} {
		if !stickyOtherKeyDown(st, plain) || st.stickyNVDA != "Insert" {
			t.Fatalf("locked, a key (modifier %v): latch %q", plain, st.stickyNVDA)
		}
	}
	if ev := stickyNVDAKeyDown(st, tri, "Insert"); ev != stickyReleased || st.stickyNVDA != "" || st.stickyNVDALocked {
		t.Fatalf("Insert three times: %v, latch %q locked %v", ev, st.stickyNVDA, st.stickyNVDALocked)
	}
	if stickyOtherKeyDown(st, false) {
		t.Fatal("released: the next key has the NVDA key")
	}

	// Without tri-state the second press releases.
	stickyNVDAKeyDown(st, two, "Insert")
	if ev := stickyNVDAKeyDown(st, two, "Insert"); ev != stickyReleased || st.stickyNVDA != "" {
		t.Fatalf("Insert twice, no tri-state: %v, latch %q", ev, st.stickyNVDA)
	}

	// Latched: Shift keeps it, the next key drops it after its gesture.
	stickyNVDAKeyDown(st, tri, "Insert")
	if !stickyOtherKeyDown(st, true) || st.stickyNVDA != "Insert" {
		t.Fatalf("latched, Shift: latch %q", st.stickyNVDA)
	}
	if !stickyOtherKeyDown(st, false) || st.stickyNVDA != "" {
		t.Fatalf("latched, T: latch %q, want dropped", st.stickyNVDA)
	}

	// Another NVDA key moves the latch, its lock cleared.
	stickyNVDAKeyDown(st, tri, "Insert")
	stickyNVDAKeyDown(st, tri, "Insert")
	if ev := stickyNVDAKeyDown(st, tri, "CapsLock"); ev != stickyLatched || st.stickyNVDA != "CapsLock" || st.stickyNVDALocked {
		t.Fatalf("Insert locked, then Caps Lock: %v, latch %q locked %v", ev, st.stickyNVDA, st.stickyNVDALocked)
	}

	if withNVDAKey("t") != "NVDA+t" || withNVDAKey("T") != "NVDA+Shift+T" || withNVDAKey("Shift+t") != "NVDA+Shift+t" {
		t.Errorf("withNVDAKey: %q, %q, %q", withNVDAKey("t"), withNVDAKey("T"), withNVDAKey("Shift+t"))
	}
	if got := parseKey(withNVDAKey("T")); !got.nvda || !got.shift || got.base != "t" {
		t.Errorf("withNVDAKey(T) parses as %+v", got)
	}
}

// The latch as perform runs it: beeps (1984 Hz as the key latches or locks,
// 496 Hz as it is released), the key after it an NVDA+ gesture, the lock
// and release presses swallowed.
func TestStickyKeysPress(t *testing.T) {
	said := func(b *Browser) []string { return preset.NVDASaid(b.announcer.said) }

	// Insert, then T: NVDA+t, one beep; the latch dropped after it.
	b := stickyBrowser()
	if got, kept := stickyPressKey(t, b, "Insert"); got != "Insert" || !kept {
		t.Errorf("Insert: NVDA got %q, kept %v", got, kept)
	}
	if got, _ := stickyPressKey(t, b, "t"); got != "NVDA+t" {
		t.Errorf("Insert, t: NVDA got %q, want NVDA+t", got)
	}
	if got, _ := stickyPressKey(t, b, "b"); got != "b" {
		t.Errorf("Insert, t, b: NVDA got %q, want b", got)
	}
	if got, want := said(b), []string{stickyNVDABeep}; !reflect.DeepEqual(got[:1], want) || countSaid(got, stickyNVDABeep) != 1 {
		t.Errorf("Insert, t: NVDA said %q, want one %q first", got, stickyNVDABeep)
	}

	// Tri-state: Insert, Insert locks; T and B are NVDA+; Insert releases.
	b = stickyBrowser()
	stickyPressKey(t, b, "Insert")
	if got, kept := stickyPressKey(t, b, "Insert"); got != "" || !kept {
		t.Errorf("Insert twice: NVDA got %q, want swallowed", got)
	}
	for _, k := range []string{"t", "b"} {
		if got, _ := stickyPressKey(t, b, k); got != "NVDA+"+k {
			t.Errorf("locked, %s: NVDA got %q", k, got)
		}
	}
	b.announcer.said = nil
	if got, _ := stickyPressKey(t, b, "Insert"); got != "" {
		t.Errorf("locked, Insert: NVDA got %q, want swallowed", got)
	}
	if got, want := said(b), []string{stickyNVDAReleaseBeep}; !reflect.DeepEqual(got, want) {
		t.Errorf("locked, Insert: NVDA said %q, want %q", got, want)
	}
	if got, _ := stickyPressKey(t, b, "t"); got != "t" {
		t.Errorf("released, t: NVDA got %q", got)
	}

	// No audible feedback: no beep.
	b = stickyBrowser()
	b.nvda.settings.StickyKeysAudibleFeedback = false
	stickyPressKey(t, b, "Insert")
	stickyPressKey(t, b, "Insert")
	stickyPressKey(t, b, "Insert")
	if got := said(b); len(got) != 0 {
		t.Errorf("no audible feedback: NVDA said %q", got)
	}

	// Tones, not speech: every speech mode plays them.
	for _, mode := range []preset.NVDASpeechMode{preset.NVDASpeechOff, preset.NVDASpeechBeeps, preset.NVDASpeechOnDemand} {
		b = stickyBrowser()
		b.nvda.speech = mode
		stickyPressKey(t, b, "Insert")
		stickyPressKey(t, b, "Insert")
		stickyPressKey(t, b, "Insert")
		if got, want := said(b), []string{stickyNVDABeep, stickyNVDABeep, stickyNVDAReleaseBeep}; !reflect.DeepEqual(got, want) {
			t.Errorf("speech mode %s: NVDA said %q, want %q", mode, got, want)
		}
	}

	// Shift keeps the latch: Insert, Shift, T is NVDA+Shift+T.
	b = stickyBrowser()
	stickyPressKey(t, b, "Insert")
	if got, _ := stickyPressKey(t, b, "Shift"); got != "NVDA+Shift" {
		t.Errorf("Insert, Shift: NVDA got %q", got)
	}
	if got, _ := stickyPressKey(t, b, "T"); got != "NVDA+Shift+T" {
		t.Errorf("Insert, Shift, T: NVDA got %q", got)

	// Any modifier name keeps the latch, the Mac's and the sided ones too.
	for _, m := range []string{"Command", "ShiftLeft", "AltRight", "Option", "Meta", "Control"} {
		b = stickyBrowser()
		stickyPressKey(t, b, "Insert")
		stickyPressKey(t, b, m)
		if got, _ := stickyPressKey(t, b, "t"); got != "NVDA+t" {
			t.Errorf("Insert, %s, t: NVDA got %q, want NVDA+t", m, got)
		}
	}
	}

	// Caps Lock as an NVDA key: latched, then locked, never toggled.
	b = stickyBrowser()
	b.nvda.settings.CapsLockNVDAKey = true
	stickyPressKey(t, b, "CapsLock")
	stickyPressKey(t, b, "CapsLock")
	if b.nvda.keys.capsLock || b.nvda.stickyNVDA != "CapsLock" || !b.nvda.stickyNVDALocked {
		t.Errorf("CapsLock twice: caps lock %v, latch %q locked %v", b.nvda.keys.capsLock, b.nvda.stickyNVDA, b.nvda.stickyNVDALocked)
	}
	// Insert after it moves the latch, beeping again.
	b.announcer.said = nil
	stickyPressKey(t, b, "Insert")
	if got := said(b); b.nvda.stickyNVDA != "Insert" || b.nvda.stickyNVDALocked || countSaid(got, stickyNVDABeep) != 1 {
		t.Errorf("Caps Lock locked, Insert: latch %q locked %v, said %q", b.nvda.stickyNVDA, b.nvda.stickyNVDALocked, got)
	}

	// NVDA+T written with the key held: Insert's key-down latches (beep),
	// T runs as NVDA+T and drops it.
	b = stickyBrowser()
	if got, _ := stickyPressKey(t, b, "NVDA+t"); got != "NVDA+t" || b.nvda.stickyNVDA != "" || countSaid(said(b), stickyNVDABeep) != 1 {
		t.Errorf("NVDA+t: NVDA got %q, latch %q, said %q", got, b.nvda.stickyNVDA, said(b))
	}

	// Sticky Keys turned off clears the latch at the next key.
	b = stickyBrowser()
	stickyPressKey(t, b, "Insert")
	b.nvda.settings.StickyKeys = false
	if got, _ := stickyPressKey(t, b, "t"); got != "t" || b.nvda.stickyNVDA != "" {
		t.Errorf("Sticky Keys off: NVDA got %q, latch %q", got, b.nvda.stickyNVDA)
	}

	// One-key pass-through: the key passed is neither latched nor given it.
	b = stickyBrowser()
	stickyPressKey(t, b, "Insert")
	b.nvda.before, b.nvda.mode = action.NVDAModeBrowse, action.NVDAModeOneKeyPass
	if got, _, _ := stickyKeysPress(b, "Insert"); got != "Insert" || b.nvda.stickyNVDA != "Insert" || b.nvda.stickyNVDALocked {
		t.Errorf("pass-through Insert: got %q, latch %q locked %v", got, b.nvda.stickyNVDA, b.nvda.stickyNVDALocked)
	}

	// Asleep the beeps still play; the latched key goes on to the page.
	b = stickyBrowser()
	enterSleep(nil, b.nvda)
	stickyPressKey(t, b, "Insert")
	if got, kept := stickyPressKey(t, b, "t"); got != "NVDA+t" || kept {
		t.Errorf("asleep, Insert, t: NVDA got %q, kept %v", got, kept)
	}
	stickyPressKey(t, b, "Insert")
	stickyPressKey(t, b, "Insert")
	if got := said(b); countSaid(got, stickyNVDABeep) != 3 {
		t.Errorf("asleep: NVDA said %q, want three latch or lock beeps", got)
	}

	// Input help names the latched gesture; the lock press says nothing.
	b = stickyBrowser()
	b.nvda.mode = action.NVDAModeInputHelp
	stickyPressKey(t, b, "Insert")
	stickyPressKey(t, b, "Insert")
	b.announcer.said = nil
	stickyPressKey(t, b, "t")
	if got := said(b); len(got) == 0 || got[0] != "NVDA plus t" {
		t.Errorf("input help, Insert, Insert, t: NVDA said %q, want \"NVDA plus t\" first", got)
	}
	b.announcer.said = nil
	stickyPressKey(t, b, "Insert")
	if got, want := said(b), []string{stickyNVDAReleaseBeep}; !reflect.DeepEqual(got, want) {
		t.Errorf("input help, release: NVDA said %q, want %q", got, want)
	}

	// Sticky Keys off: nothing changes, the second Insert passes through.
	b = stickyBrowser()
	b.nvda.settings.StickyKeys = false
	if _, kept := stickyPressKey(t, b, "Insert"); !kept {
		t.Error("Sticky Keys off, Insert: passed")
	}
	if got, kept := stickyPressKey(t, b, "Insert"); got != "Insert" || kept {
		t.Errorf("Sticky Keys off, Insert twice: NVDA got %q, kept %v", got, kept)
	}
	if got, _ := stickyPressKey(t, b, "t"); got != "t" || len(said(b)) != 0 {
		t.Errorf("Sticky Keys off: NVDA got %q, said %q", got, said(b))
	}

	// Machine settings: no profile holds them, NVDA+Control+R keeps them.
	for _, f := range []string{"StickyKeys", "StickyKeysAudibleFeedback", "StickyKeysLockModifiers"} {
		if preset.IsNVDAProfileKey(f) {
			t.Errorf("IsNVDAProfileKey(%q) = true", f)
		}
	}
	b = stickyBrowser()
	b.nvda.settings.StickyKeysLockModifiers = false
	resetConfig(b.nvda, true)
	if s := b.nvda.settings; !s.StickyKeys || s.StickyKeysLockModifiers || !s.StickyKeysAudibleFeedback {
		t.Errorf("factory defaults: Sticky Keys %v, lock %v, audible %v", s.StickyKeys, s.StickyKeysLockModifiers, s.StickyKeysAudibleFeedback)
	}
}

// countSaid is how many of said are s.
func countSaid(said []string, s string) int {
	n := 0
	for _, x := range said {
		if x == s {
			n++
		}
	}
	return n
}
