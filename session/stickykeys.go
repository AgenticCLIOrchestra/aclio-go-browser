package session

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// Windows Sticky Keys and NVDA's key (preset.NVDASettings.StickyKeys,
// StickyKeysAudibleFeedback, StickyKeysLockModifiers: SystemParametersInfo's
// STICKYKEYS flags SKF_STICKYKEYSON, SKF_AUDIBLEFEEDBACK and SKF_TRISTATE).
// Windows latches Shift, Control and Alt itself, but NVDA's key is NVDA's:
// keyboardHandler._processKeyDownEvent reads the flags on every key-down
// (winUser.getSystemStickyKeys) and, while Sticky Keys is on, latches it
// the same way (_handleNVDAModifierKey):
//
//   - An NVDA key that isn't the latched one latches (stickyNVDAModifier),
//     a different one latched before being dropped, with
//     tones.beep(1984, 60) with audible feedback. The press goes on as the
//     lone NVDA key it is: NVDA keeps it, input help names it.
//   - The latched one pressed again locks (stickyNVDAModifierLocked), with
//     the same beep, with "Lock modifier keys when pressed twice in a row"
//     (SKF_TRISTATE) and not locked yet; else it is released
//     (tones.beep(496, 60)). Either press is swallowed: it runs no gesture,
//     input help doesn't hear it, it cuts no speech off and doesn't reach
//     the page.
//   - While latched, the NVDA key stays in currentModifiers: the next key is
//     an NVDA+ gesture without the NVDA key held, Insert then T NVDA+T
//     (_updateCurrentModifiers). Shift, Control, Alt and Windows add to
//     it and keep the latch; any other key drops it after its gesture,
//     unless it is locked. Its key-up never drops it.
//   - The bypass of the NVDA key pressed twice (lastNVDAModifier: the
//     second press passed through as an ordinary key) is only with Sticky
//     Keys off.
//   - Sticky Keys turned off clears the latch at the next key-down
//     (_clearDisabledStickyNVDAModifier).
//
// The key one-key pass-through (NVDA+F2) passes never gets this far
// (_shouldPassKeyThrough returns first), so it is neither latched nor given
// the latched key. Sleep mode and input help are inputCore.executeGesture's,
// after all this: asleep the beeps still play and a latched gesture goes
// through sleep's handling (the page gets the key without the NVDA key,
// NVDA+Shift+S wakes NVDA); input help describes the latched gesture
// (NVDA+T). A key NVDA writes with its key held (NVDA+T) is its key-down,
// then the key's: the NVDA key's press latches, locks or releases, then the
// key runs as NVDA+T.
//
// Windows' own latching of Shift, Control and Alt is outside NVDA and isn't
// simulated: those keys reach NVDA and the page as pressed. VoiceOver
// doesn't hear any of it: Sticky Keys is Windows', and VoiceOver's keys are
// unchanged.

// stickyNVDABeep and stickyNVDAReleaseBeep are how the transcript records
// NVDA's two Sticky Keys tones: tones.beep(1984, 60) as its key latches or
// locks, tones.beep(496, 60) as it is released. Tones, not speech: they
// play in every speech mode, asleep too, and no speech cancel stops them.
const (
	stickyNVDABeep        = "(sound: sticky NVDA key beep 1984 Hz)"
	stickyNVDAReleaseBeep = "(sound: sticky NVDA key beep 496 Hz)"
)

// stickyEvent is what a press of an NVDA key did to the latch.
type stickyEvent int

const (
	stickyLatched  stickyEvent = iota + 1 // latched: the press goes on
	stickyLocked                          // locked: swallowed
	stickyReleased                        // released: swallowed
)

// stickyNVDAKeyDown is _handleNVDAModifierKey for a press of NVDA key name
// (Insert, Numpad0, CapsLock) with Sticky Keys on and flags s: it latches,
// locks or releases st's latch, and says which.
func stickyNVDAKeyDown(st *nvdaState, s preset.NVDASettings, name string) stickyEvent {
	if name != st.stickyNVDA {
		// The NVDA modifier is being latched (a different one dropped).
		st.stickyNVDA, st.stickyNVDALocked = name, false
		return stickyLatched
	}
	if s.StickyKeysLockModifiers && !st.stickyNVDALocked {
		// The NVDA modifier is being locked.
		st.stickyNVDALocked = true
		return stickyLocked
	}
	// The NVDA modifier is being unlatched/unlocked.
	st.stickyNVDA, st.stickyNVDALocked = "", false
	return stickyReleased
}

// stickyOtherKeyDown is _updateCurrentModifiers for a key that is no NVDA
// key, plainModifier for Shift, Control, Alt or Windows alone: it reports
// whether the key's gesture has the latched NVDA key, and drops the latch
// after any other key unless it is locked.
func stickyOtherKeyDown(st *nvdaState, plainModifier bool) bool {
	if st.stickyNVDA == "" {
		return false
	}
	if !plainModifier && !st.stickyNVDALocked {
		st.stickyNVDA = ""
	}
	return true
}

// clearStickyNVDA drops st's latch (_clearDisabledStickyNVDAModifier).
func clearStickyNVDA(st *nvdaState) {
	st.stickyNVDA, st.stickyNVDALocked = "", false
}

// stickyKeysOn reports whether st's machine has Sticky Keys on.
func stickyKeysOn(st *nvdaState) bool {
	return nvdaSettingsOf(st).StickyKeys
}

// stickyNVDAKeyName is the NVDA key k's own key is (Insert, Numpad0,
// CapsLock: NVDA alone the one it stands for, nvdaKeyAlone), and whether it
// is one of st's NVDA keys.
func stickyNVDAKeyName(st *nvdaState, k key) (string, bool) {
	if k.base == "NVDA" {
		return nvdaKeyAlone(st), true
	}
	if nvdaModifierKey(st, k) {
		return k.base, true
	}
	return "", false
}

// chordNVDAKeyName is the NVDA key key s ("Insert+T", "CapsLock+T",
// "NVDA+T") is written with, by its own key's name: NVDA the one it stands
// for (nvdaKeyAlone, the numpad's Insert too once numpadInsertAsNVDA wrote
// it NVDA).
func chordNVDAKeyName(st *nvdaState, s string) string {
	parts := splitKeyParts(s)
	for _, m := range parts[:max(len(parts)-1, 0)] {
		switch strings.ToLower(m) {
		case "insert":
			return "Insert"
		case "capslock":
			return "CapsLock"
		case "nvda":
			return nvdaKeyAlone(st)
		}
	}
	return nvdaKeyAlone(st)
}

// plainModifierKey reports whether k is Shift, Control, Alt or Windows
// (KeyboardInputGesture.NORMAL_MODIFIER_KEYS), which keep the latch.
func plainModifierKey(k key) bool {
	b := strings.ToLower(k.base)
	for _, side := range []string{"left", "right"} {
		b = strings.TrimPrefix(b, side)
		b = strings.TrimSuffix(b, side)
	}
	switch b {
	case "shift", "control", "ctrl", "alt", "option", "opt", "meta", "command", "cmd", "win", "windows", "super":
		return true
	}
	return false
}

// withNVDAKey is key s with the NVDA key added ("t" is "NVDA+t"); a
// capital on its own, typed with Shift, keeps its Shift ("T" is
// "NVDA+Shift+T").
func withNVDAKey(s string) string {
	if r, _ := utf8.DecodeRuneInString(s); utf8.RuneCountInString(s) == 1 && unicode.IsUpper(r) {
		return "NVDA+Shift+" + s
	}
	return "NVDA+" + s
}

// stickyNVDAKeyLabel is NVDA key name as the reports name it.
func stickyNVDAKeyLabel(name string) string {
	switch name {
	case "CapsLock":
		return "Caps Lock"
	case "Numpad0":
		return "the numpad's Insert"
	}
	return name
}

// stickyBeep plays NVDA's Sticky Keys tone for event ev, with audible
// feedback: a tone, in every speech mode and asleep too.
func stickyBeep(a *announcer, s preset.NVDASettings, ev stickyEvent) {
	if !s.StickyKeysAudibleFeedback {
		return
	}
	beep := stickyNVDABeep
	if ev == stickyReleased {
		beep = stickyNVDAReleaseBeep
	}
	speakUtterances(a, 1, preset.Announcement{Text: beep, NVDA: true})
}

// stickyKeysPress runs Windows Sticky Keys' latch of the NVDA key for key,
// pressed now: it returns the key NVDA gets ("NVDA+t" for "t" with the
// NVDA key latched), or, with swallowed, the report back for an NVDA key
// press that locked or released the latch, which goes no further. With
// Sticky Keys off it drops any latch and returns key as it is; so it does
// with NVDA exited, and in one-key pass-through (the key passed first).
func stickyKeysPress(b *Browser, k string) (string, *string, bool) {
	a := b.announcer
	if a == nil {
		return k, nil, false
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.nvda == nil {
		a.nvda = nvdaOf(b)
	}
	st := a.nvda
	s := nvdaSettingsOf(st)
	if !s.StickyKeys || nvdaExited(st) {
		clearStickyNVDA(st)
		return k, nil, false
	}
	if modeOf(st) == action.NVDAModeOneKeyPass {
		return k, nil, false
	}
	pressed := numLockKey(st, parseKey(k))
	if pressed.base == "NVDA" && nvdaKeyAlone(st) == "CapsLock" {
		pressed.base = "CapsLock"
	}
	if pressed.nvda {
		// The NVDA key it is written with is pressed first.
		stickyBeep(a, s, stickyNVDAKeyDown(st, s, chordNVDAKeyName(st, k)))
	}
	if name, ok := stickyNVDAKeyName(st, pressed); ok {
		ev := stickyNVDAKeyDown(st, s, name)
		stickyBeep(a, s, ev)
		if ev == stickyLatched {
			return k, nil, false // NVDA keeps it as the lone NVDA key it is (nvdaKey)
		}
		cutOffForSwallowedKeyIn(a, k)
		label := stickyNVDAKeyLabel(name)
		beeping := ""
		if s.StickyKeysAudibleFeedback {
			beeping = ", beeping"
		}
		var msg string
		if ev == stickyLocked {
			msg = "Windows Sticky Keys is on: NVDA locked its key " + label + ", pressed twice in a row (Lock modifier keys when pressed twice in a row)" + beeping + ". Every key from now on is an NVDA+ gesture (T is NVDA+T), until " + label + " is pressed again. The press ran nothing and didn't reach the page."
		} else {
			msg = "Windows Sticky Keys is on: NVDA released its latched key " + label + beeping + ". The next key is no NVDA+ gesture. The press ran nothing and didn't reach the page."
		}
		return k, &msg, true
	}
	if stickyOtherKeyDown(st, plainModifierKey(pressed)) && !pressed.nvda {
		st.stickyAdded = true // nvdaKey: VoiceOver hears k as pressed
		return withNVDAKey(k), nil, false
	}
	return k, nil, false
}

// stickyNVDALatched reports whether b's NVDA has its key latched or locked
// by Sticky Keys, which the next key NVDA hears gets.
func stickyNVDALatched(b *Browser) bool {
	a := b.announcer
	if a == nil || b.nvda == nil {
		return false
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	return b.nvda.stickyNVDA != "" && stickyKeysOn(b.nvda) && !nvdaExited(b.nvda)
}

// stickyLatchedReport is what to report back for the NVDA key name pressed
// alone, now latched by Sticky Keys (s): kept, the next key an NVDA+
// gesture; Caps Lock adds that it didn't toggle.
func stickyLatchedReport(s preset.NVDASettings, name string) string {
	label := stickyNVDAKeyLabel(name)
	msg := "Windows Sticky Keys is on: NVDA latched its key " + label
	if s.StickyKeysAudibleFeedback {
		msg += ", beeping"
	}
	msg += ". "
	if name == "CapsLock" {
		msg += "It didn't toggle Caps Lock. "
	} else {
		msg += "It didn't reach the page. "
	}
	msg += "The next key is an NVDA+ gesture without the NVDA key held (" + label + ", then T, is NVDA+T); Shift, Control, Alt and Windows (Command on a Mac) keep the latch for the key after them. Pressed again right after, " + label
	if s.StickyKeysLockModifiers {
		msg += " locks, staying for every key until a third press releases it."
	} else {
		msg += " is released."
	}
	return msg
}

// typeSticky presses the characters of text one by one, as keys, while
// NVDA's key is latched or locked by Sticky Keys, as NVDA gets them then:
// with the latched key (NVDA+t). It returns the rest of text, the last
// press's result, and whether it pressed any.
func typeSticky(b *Browser, text string, press func(string) (*string, error)) (string, *string, bool, error) {
	var result *string
	pressed := false
	for text != "" && stickyNVDALatched(b) {
		r, size := utf8.DecodeRuneInString(text)
		ch := string(r)
		if r == '\n' {
			ch = "Enter"
		}
		res, err := press(ch)
		text, result, pressed = text[size:], res, true
		if err != nil {
			return text, result, pressed, err
		}
	}
	return text, result, pressed, nil
}
