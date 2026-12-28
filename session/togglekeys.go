package session

import (
	"strings"
	"unicode"

	"github.com/agenticcliorchestra/aclio-go-browser/nvdalocale"
)

// The keyboard's toggle keys (keyboardHandler's TOGGLE_KEYS: Caps Lock, Num
// Lock and Scroll Lock) and what NVDA makes of them. Each session's keyboard
// starts with all three off. Pressing one flips it, and NVDA, getting the
// key as any other (it cuts NVDA's speech off), says its new state:
// "caps lock on", "num lock off" (KeyboardInputGesture.reportExtra's
// _reportToggleKey, a ui.message of the key's label and _("on") /
// _("off")). Speak command keys never names them, input help names Caps
// Lock and Scroll Lock without toggling them, and Num Lock bypasses input
// help (_get_bypassInputHelp): it toggles, and NVDA reports it.
//
// Num Lock on, the numpad's digit keys are numLockNumpad0 … numLockNumpad9
// and its decimal key numpadDecimal (vkCodes), and Num Lock is a modifier
// of its / * - + keys (KeyboardInputGesture's constructor): no command is
// bound to them, so they type on the page. Caps Lock on, a letter types as
// a capital and Shift with a letter as a lowercase one, for which NVDA
// beeps (NVDAObject.event_typedCharacter with beepForLowercaseWithCapslock).
// Caps Lock is no NVDA key unless NVDASettings.CapsLockNVDAKey says so (its
// NVDAModifierKeys, 6 by default: the Insert keys alone); the Insert keys
// are, unless InsertNVDAKey or NumpadInsertNVDAKey says otherwise (the
// numpad's being Numpad0 with Num Lock off).

// toggleKeys are the toggle keys by Playwright's name.
var toggleKeys = map[string]bool{"CapsLock": true, "NumLock": true, "ScrollLock": true}

// toggles is the keyboard's toggle key state (Windows' key state NVDA reads
// with getKeyState).
type toggles struct {
	capsLock, numLock, scrollLock bool
}

// flipToggle toggles t's toggle key base and returns its new state.
func flipToggle(t *toggles, base string) bool {
	switch base {
	case "CapsLock":
		t.capsLock = !t.capsLock
		return t.capsLock
	case "NumLock":
		t.numLock = !t.numLock
		return t.numLock
	case "ScrollLock":
		t.scrollLock = !t.scrollLock
		return t.scrollLock
	}
	return false
}

// reportToggleKey is what NVDA says of toggle key base, now on or off
// ("caps lock on"), in a's NVDA's language: the key's label and the state,
// joined by a space, as _reportToggleKey formats them.
func reportToggleKey(a *announcer, base string, on bool) {
	state := "off"
	if on {
		state = "on"
	}
	messageNVDA(a, tr(a, keyLabels[base])+" "+tr(a, state))
}

// capsLockNVDAKey reports whether b's Caps Lock is one of NVDA's modifier
// keys: with a screen reader listening and NVDASettings.CapsLockNVDAKey on.
func capsLockNVDAKey(b *Browser) bool {
	return b.announcer != nil && nvdaSettingsOf(b.nvda).CapsLockNVDAKey && !NVDAExited(b)
}

// splitCapsLock is key s ("CapsLock+Shift+T") without its Caps Lock
// modifier ("Shift+T"), and whether it had one.
func splitCapsLock(s string) (string, bool) {
	return splitModifier(s, "capslock")
}

// splitPlainModifier splits key s written with an Insert key as a modifier
// that isn't one of b's NVDA keys ("Insert+T" with
// NVDASettings.InsertNVDAKey off, "Numpad0+T" with NumpadInsertNVDAKey off
// or Num Lock on) into that key and the rest ("Insert", "T"): with no
// such modifier NVDA tracks, Windows gets the key pressed, then the other
// (keyboardHandler's isModifier is false for it, so the next key's
// gesture has no such modifier). Only with a screen reader listening and
// NVDA running: without, the keys reach the page as written.
func splitPlainModifier(b *Browser, s string) (first, rest string, ok bool) {
	if b.announcer == nil || NVDAExited(b) {
		return "", "", false
	}
	if rest, ok := splitModifier(s, "insert"); ok && !nvdaModifierKey(b.nvda, key{base: "Insert"}) {
		return "Insert", rest, true
	}
	if rest, ok := splitModifier(s, "numpad0"); ok && !nvdaModifierKey(b.nvda, numLockKey(b.nvda, key{base: "Numpad0"})) {
		return "Numpad0", rest, true
	}
	return "", "", false
}

// numpadInsertAsNVDA is key s with its Numpad0 modifier written NVDA when
// the numpad's Insert is one of b's NVDA keys (NumpadInsertNVDAKey, Num
// Lock off): "Numpad0+T" is NVDA+T. Without a screen reader listening, or
// with NVDA exited, s as it is.
func numpadInsertAsNVDA(b *Browser, s string) string {
	if b.announcer == nil || NVDAExited(b) || !nvdaModifierKey(b.nvda, numLockKey(b.nvda, key{base: "Numpad0"})) {
		return s
	}
	parts := splitKeyParts(s)
	if len(parts) < 2 {
		return s
	}
	found := false
	for i, m := range parts[:len(parts)-1] {
		if strings.EqualFold(m, "numpad0") {
			parts[i], found = "NVDA", true
		}
	}
	if !found {
		return s
	}
	return strings.Join(parts, "+")
}

// splitModifier is key s without its modifier mod (lower-cased; matched
// ignoring case), and whether it had one.
func splitModifier(s, mod string) (string, bool) {
	parts := strings.Split(s, "+")
	if strings.HasSuffix(s, "++") { // a "+" key with modifiers
		parts = append(strings.Split(strings.TrimSuffix(s, "++"), "+"), "+")
	}
	if len(parts) < 2 {
		return s, false
	}
	var kept []string
	found := false
	for _, m := range parts[:len(parts)-1] {
		if strings.EqualFold(m, mod) {
			found = true
			continue
		}
		kept = append(kept, m)
	}
	if !found {
		return s, false
	}
	return strings.Join(append(kept, parts[len(parts)-1]), "+"), true
}

// numLockKeys are the numpad keys Num Lock changes, by Playwright's name.
var numLockKeys = map[string]bool{
	"Numpad0": true, "Numpad1": true, "Numpad2": true, "Numpad3": true, "Numpad4": true,
	"Numpad5": true, "Numpad6": true, "Numpad7": true, "Numpad8": true, "Numpad9": true,
	"NumpadDecimal": true, "NumpadAdd": true, "NumpadSubtract": true, "NumpadMultiply": true, "NumpadDivide": true,
}

// numLockKey is k as NVDA gets it with st's keyboard: a numpad key with
// Num Lock on is its Num Lock key (see key.numLock).
func numLockKey(st *nvdaState, k key) key {
	if st != nil && st.keys.numLock && numLockKeys[k.base] {
		k.numLock = true
	}
	return k
}

// numLockDigit is the digit (or ".") a Num Lock numpad key k types, and
// whether k is one: NVDA's numLockNumpad0 … 9 and numpadDecimal.
func numLockDigit(k key) (string, bool) {
	if !k.numLock {
		return "", false
	}
	if k.base == "NumpadDecimal" {
		return ".", true
	}
	if d, ok := strings.CutPrefix(k.base, "Numpad"); ok && len(d) == 1 && d[0] >= '0' && d[0] <= '9' {
		return d, true
	}
	return "", false
}

// numLockOperators are the characters the numpad's operator keys type.
var numLockOperators = map[string]rune{"NumpadAdd": '+', "NumpadSubtract": '-', "NumpadMultiply": '*', "NumpadDivide": '/'}

// numLockRune is the character Num Lock numpad key k types, with no
// modifier but Shift.
func numLockRune(k key) (rune, bool) {
	if !k.numLock || k.ctrl || k.alt || k.meta || k.nvda {
		return 0, false
	}
	if d, ok := numLockDigit(k); ok {
		return rune(d[0]), true
	}
	r, ok := numLockOperators[k.base]
	return r, ok
}

// numLockPress is key s as pressed on the page with b's Num Lock: while it
// is on, a numpad digit or decimal key is its character's key ("Numpad8"
// is "8"), as Playwright's numpad keys are the Num Lock off ones (Numpad8
// is an up arrow to the browser, with key code 38) and there is no Num
// Lock to set; any other key is s.
func numLockPress(b *Browser, s string) string {
	k := numLockKey(b.nvda, parseKey(s))
	d, ok := numLockDigit(k)
	if !ok {
		return s
	}
	return strings.TrimSuffix(s, k.base) + d
}

// capsLockRune is r as Caps Lock on swaps its case: a lowercase letter's
// capital, a capital's lowercase letter (typed with Shift); any other
// character, or a letter with no case pair, as it is.
func capsLockRune(r rune) rune {
	switch {
	case unicode.IsLower(r):
		if u := unicode.ToUpper(r); u != r && unicode.ToLower(u) == r {
			return u
		}
	case unicode.IsUpper(r):
		if l := unicode.ToLower(r); l != r && unicode.ToUpper(l) == r {
			return l
		}
	}
	return r
}

// capsLockOn reports whether b's keyboard has Caps Lock on.
func capsLockOn(b *Browser) bool {
	return b.nvda != nil && b.nvda.keys.capsLock
}

// capsLockText is text as typed with b's Caps Lock: each letter's case
// swapped while it is on.
func capsLockText(b *Browser, text string) string {
	if !capsLockOn(b) {
		return text
	}
	return strings.Map(capsLockRune, text)
}

// capsLockPress is key s as pressed with b's Caps Lock: while it is on, a
// letter key ("a", "Shift+a", "A"), with no modifier but Shift, is the
// letter it then types ("A", "a"); any other key is s.
func capsLockPress(b *Browser, s string) string {
	if !capsLockOn(b) {
		return s
	}
	k := parseKey(s)
	if !k.isChar() {
		return s
	}
	r, ok := typedRune(k)
	if !ok || !unicode.IsLetter(r) {
		return s
	}
	if c := capsLockRune(r); c != r {
		return string(c)
	}
	return s
}

// lowercaseBeep is NVDA's beep for lowercase character r typed with Caps
// Lock on (event_typedCharacter's tones.beep(3000, 40), with
// beepForLowercaseWithCapslock). A tone, not speech: it plays in every
// speech mode, as NVDA's other sounds do.
func lowercaseBeep(a *announcer, r rune) {
	st := a.nvda
	if st == nil || !st.keys.capsLock || !unicode.IsLower(r) || !nvdaSettingsOf(st).BeepForLowercaseWithCapsLock {
		return
	}
	sayNVDA(a, lowercaseCapsBeep)
}

// numLockKeyName is Num Lock numpad key k's label (without modifiers) as
// NVDA's keyLabels have it, in loc ("numLock numpad 8", "numpad decimal"),
// and "" for an operator key, whose label is its own with Num Lock a
// modifier.
func numLockKeyName(loc *nvdalocale.Locale, k key) string {
	d, ok := numLockDigit(k)
	switch {
	case !ok:
		return ""
	case d == ".":
		return nvdalocale.T(loc, "", "numpad decimal")
	}
	return nvdalocale.T(loc, "", "numLock numpad "+d)
}

// numLockGestureBase is NVDA's lower-case key name of Num Lock numpad key
// k ("numlocknumpad8", "numpaddecimal"), "" for an operator key.
func numLockGestureBase(k key) string {
	d, ok := numLockDigit(k)
	switch {
	case !ok:
		return ""
	case d == ".":
		return "numpaddecimal"
	}
	return "numlocknumpad" + d
}
