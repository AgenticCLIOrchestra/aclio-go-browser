package session

import "fmt"

// VoiceOver's general commands that change only what is on the screen, from
// Apple's general commands (https://support.apple.com/guide/voiceover/cpvokys01/mac):
//
//   - VO-Shift-Fn-F11, "Turn the screen curtain on or off". Apple's screen
//     curtain page (vo2726) says the key again turns it off, and gives
//     Trackpad Commander's three-finger triple-tap as the same command
//     (votrackpad.go): both toggle one per-session flag, voState.curtain.
//     The screen curtain dims the display, which the page never sees.
//   - VO-Fn-Command-F11 (the VoiceOver cursor and the caption or braille
//     panels), VO-Fn-Command-F10 / VO-Shift-Fn-F10 (the caption panel),
//     VO-Fn-Command-F9 / VO-Shift-Fn-F9 (the braille panel) and VO-Fn-F10
//     (tile visuals) show, hide, resize, move or tile VoiceOver's own visuals.
//   - VO-Clear turns NumPad Commander on or off, on a keyboard with a Clear
//     key (a Mac's numeric keypad: Chrome reports its key as "Clear", its
//     code "NumLock"), which the simulation doesn't have.
//
// Apple prints no words VoiceOver speaks for any of them, so VoiceOver says
// nothing (low confidence: a real Mac may say "screen curtain on"). Like
// every VO key they cut VoiceOver's speech off and reach neither the page
// nor NVDA, whose own screen curtain (screencurtain.go) is apart.

// voVisualKeys are the panel and tile keys, by voCommandID, with what each
// changes on the screen, for the result.
var voVisualKeys = map[string]string{
	"vo+fn+cmd+f11":   "temporarily hides or shows the VoiceOver cursor and the caption or braille panels",
	"vo+fn+cmd+f10":   "hides or shows the caption panel",
	"vo+fn+shift+f10": "resizes or moves the caption panel",
	"vo+fn+cmd+f9":    "hides or shows the braille panel",
	"vo+fn+shift+f9":  "resizes or moves the braille panel",
	"vo+fn+f10":       "tiles VoiceOver's visuals",
}

// voVisualKey handles VO key k when it is the screen curtain key, one of
// voVisualKeys or VO-Clear, with VoiceOver on and a's lock held, and reports
// what to report back; ok is false for any other key.
func voVisualKey(a *announcer, k key) (string, bool) {
	const unchanged = " VoiceOver said nothing (Apple documents no words for it), and the key reached neither the page nor NVDA."
	id := voCommandID(k)
	switch id {
	case "vo+fn+shift+f11":
		return fmt.Sprintf("VO+Shift+Fn+F11 (%q): %s", voCommandDoc(k), voToggleCurtain(a)) + unchanged, true
	case "vo+clear":
		return fmt.Sprintf("VO+Clear (%q) needs a keyboard with a Clear key (a numeric keypad's) for NumPad Commander, which isn't simulated: nothing changed.", voCommandDoc(k)) + unchanged, true
	}
	if what, ok := voVisualKeys[id]; ok {
		return fmt.Sprintf("%s (%q) %s, which changes only what is shown on the screen: nothing audible changed, and the page is untouched.", voKeyWritten(id), voCommandDoc(k), what) + unchanged, true
	}
	return "", false
}

// voToggleCurtain turns VoiceOver's screen curtain on or off (VO-Shift-Fn-F11,
// the three-finger triple-tap), and says which, for the result.
func voToggleCurtain(a *announcer) string {
	a.vo.curtain = !a.vo.curtain
	if a.vo.curtain {
		return "VoiceOver's screen curtain is on now (the display is dimmed; VO+Shift+Fn+F11 or a three-finger triple-tap again turns it off, and so does VoiceOver going off). It has no audible effect, and the page is untouched."
	}
	return "VoiceOver's screen curtain is off now (the display shows again). It has no audible effect, and the page is untouched."
}

// voCurtainOff turns the screen curtain off when VoiceOver is off (NVDA left
// focus mode). Apple, "Use the screen curtain": "If you turn off VoiceOver
// while the screen curtain is on, the screen curtain is also turned off."
func voCurtainOff(a *announcer) {
	if a.vo != nil && !voiceOverOn(a) {
		a.vo.curtain = false
	}
}

// voCurtainOffAfter is voCurtainOff for b's announcer, run once an action
// is done, so NVDA leaving focus mode (NVDA+Space, and so on) turns the
// curtain off then, not when the next VO key arrives.
func voCurtainOffAfter(b *Browser) {
	if a := b.announcer; a != nil {
		a.mu.Lock()
		defer a.mu.Unlock()
		voCurtainOff(a)
	}
}

// voKeyWritten is the command table's way of writing the key with
// voCommandID id, for results.
func voKeyWritten(id string) string {
	for _, c := range voCommandTable {
		if voCommandID(parseKey(c.key)) == id {
			return c.key
		}
	}
	return id
}
