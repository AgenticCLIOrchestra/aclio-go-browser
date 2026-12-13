package session

// VoiceOver Utility's Verbosity > Announcements settings for the keys
// pressed (https://support.apple.com/guide/voiceover/announcements-tab-cpvouverbann/mac;
// preset.Preset's VoiceOverCapsLockOff and VoiceOverModifierKeys):
//
//   - "Announce when the Caps Lock key is pressed" ("Hear when you press
//     the key that makes all letters uppercase"): Caps Lock toggling while
//     VoiceOver is on says "caps lock on" / "caps lock off". Apple states
//     neither the default nor the words: on, and these words, are what
//     users commonly report (medium-low confidence). Num Lock and Scroll
//     Lock, which a Mac keyboard doesn't have, say nothing.
//   - "Announce when a modifier key is pressed" ("Hear when you press a
//     modifier key"): a lone Shift, Control, Option (Alt) or Command (Meta)
//     says "shift", "control", "option", "command". Off by default (low
//     confidence; the words too, kept in voWords).
//
// Both are VoiceOver's alone, while VoiceOver is on: NVDA's report of a
// toggle key (reportToggleKey) is unchanged, and NVDA says nothing for a
// modifier. Caps Lock here is the keyboard's, never VoiceOver's modifier
// (VO+ is written apart), so a press always toggles it unless it is one of
// NVDA's keys (NVDASettings.CapsLockNVDAKey).
//
// The tab's "Speak header when navigating across a table row" (Preset's
// VoiceOverTableRowHeaderOff) is set here too, but is a focus speech option
// (preset.VoiceOverOptions' TableRowHeaderOff, voOptions). So is
// "Automatically speak text in dialog boxes" (Preset's
// VoiceOverDialogTextOff), read as a dialog opens (sayJSDialogVO,
// sayPermPromptVO; see jsdialog.go).

// voModifierWords are the voWords keys of the modifier keys VoiceOver
// announces, by Playwright's name.
var voModifierWords = map[string]string{
	"Shift":   "modifierShift",
	"Control": "modifierControl",
	"Alt":     "modifierOption",
	"Meta":    "modifierCommand",
}

// voToggleKey is what a's VoiceOver says of toggle key base, now on or
// off: "caps lock on" / "caps lock off" for Caps Lock, with "Announce when
// the Caps Lock key is pressed" on and VoiceOver on; nothing otherwise.
// Call it with a.mu held.
func voToggleKey(a *announcer, base string, on bool) {
	if base != "CapsLock" || a.voAnnounce.capsLockOff || !voiceOverOn(a) {
		return
	}
	if on {
		sayVOOwn(a, voWords["capsLockOn"])
	} else {
		sayVOOwn(a, voWords["capsLockOff"])
	}
}

// voModifierKey is what a's VoiceOver says of key k: a lone modifier's
// name ("shift"), with "Announce when a modifier key is pressed" on and
// VoiceOver on; nothing otherwise. Call it with a.mu held.
func voModifierKey(a *announcer, k key) {
	w, ok := voModifierWords[k.base]
	if !ok || !k.plain() || !a.voAnnounce.modifierKeys || !voiceOverOn(a) {
		return
	}
	sayVOOwn(a, voWords[w])
}

// SetVoiceOverCapsLock turns VoiceOver's Verbosity > Announcements >
// "Announce when the Caps Lock key is pressed" on or off for b
// (preset.Preset's VoiceOverCapsLockOff; on by default).
func SetVoiceOverCapsLock(b *Browser, on bool) {
	setVoiceOverAnnounce(b, func(s *voAnnounceSettings) { s.capsLockOff = !on })
}

// SetVoiceOverModifierKeys turns VoiceOver's Verbosity > Announcements >
// "Announce when a modifier key is pressed" on or off for b
// (preset.Preset's VoiceOverModifierKeys; off by default).
func SetVoiceOverModifierKeys(b *Browser, on bool) {
	setVoiceOverAnnounce(b, func(s *voAnnounceSettings) { s.modifierKeys = on })
}

// SetVoiceOverTableRowHeader turns VoiceOver's Verbosity > Announcements >
// "Speak header when navigating across a table row" on or off for b
// (preset.Preset's VoiceOverTableRowHeaderOff; on by default).
func SetVoiceOverTableRowHeader(b *Browser, on bool) {
	setVoiceOverAnnounce(b, func(s *voAnnounceSettings) { s.rowHeaderOff = !on })
}

// SetVoiceOverDialogText turns VoiceOver's Verbosity > Announcements >
// "Automatically speak text in dialog boxes" on or off for b
// (preset.Preset's VoiceOverDialogTextOff; on by default). Off, a dialog
// opening says only its focused control (see jsdialog.go).
func SetVoiceOverDialogText(b *Browser, on bool) {
	setVoiceOverAnnounce(b, func(s *voAnnounceSettings) { s.dialogTextOff = !on })
}
