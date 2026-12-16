package session

import "github.com/agenticcliorchestra/aclio-go-browser/preset"

// VoiceOver Utility's Verbosity > Announcements settings for the keys
// pressed (https://support.apple.com/guide/voiceover/announcements-tab-cpvouverbann/mac;
// preset.Preset's VoiceOverCapsLockOff and VoiceOverModifierKeys):
//
//   - "Announce when the Caps Lock key is pressed" ("Hear when you press
//     the key that makes all letters uppercase"): Caps Lock toggling
//     says "caps lock on" / "caps lock off". Apple states
//     neither the default nor the words: on, and these words, are what
//     users commonly report (medium-low confidence). Num Lock and Scroll
//     Lock, which a Mac keyboard doesn't have, say nothing.
//   - "Announce when a modifier key is pressed" ("Hear when you press a
//     modifier key"): a lone Shift, Control, Option (Alt) or Command (Meta)
//     says "shift", "control", "option", "command". Off by default (low
//     confidence; the words too, kept in voWords).
//
// Both are VoiceOver's alone, in any of NVDA's modes: NVDA's report of a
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
//
// So is "Speak text under mouse after delay" (Preset's
// VoiceOverSpeakUnderMouseOff), which a hover hears (voSpeakUnderMouse).

// voSpeakUnderMouse is VoiceOver Utility's Verbosity > Announcements >
// "Speak text under mouse after delay" (Apple, cpvouverbann: "Have
// VoiceOver wait for several seconds before speaking the text that's under
// the pointer"), for a hover that brought the pointer to rest at (x, y),
// with a's lock held. Apple states no default: it is taken to be on, as a
// High Sierra setup guide has users uncheck it to keep VoiceOver quiet as
// the mouse moves (medium-low confidence). It works whatever Navigation's
// Mouse pointer is; with "Moves VoiceOver cursor" the hover already moved
// the cursor and said the item (voPointerMovesCursor), so it says nothing
// more there.
//
// The words are VO-Fn-F5's for the item under the pointer (voPointerItem,
// voSpeak: "Settings", "heading level 1"; Apple prints none for this
// setting, so medium-low confidence). The VoiceOver cursor and keyboard
// focus stay where they are. It says nothing (both low confidence) when the
// item is the one it said last under the mouse in the tab, or when only a
// web area is there (the page's, or a child frame's blank part), which
// forgets the last item. Apple's delay is no timer here: the speech stands
// as said, and VoiceOver's own cut-off rules (a following key, a cursor
// move) cut it off as they cut any of its speech. It is VoiceOver's alone,
// in every NVDA mode: NVDA's mouse tracking (mouseMovedLocked) heard the
// move already, and neither cuts the other off.
func voSpeakUnderMouse(a *announcer, x, y float64) error {
	if a.voAnnounce.underMouseOff || voNavOf(a).pointer == preset.VoiceOverPointerMoves || a.cdp == nil || a.page == nil {
		return nil
	}
	t, err := buildVoTree(a)
	if err != nil || t.root < 0 {
		return err
	}
	n, _, err := voPointerItem(a, t, x, y)
	if err != nil {
		return err
	}
	cur := voCursorOf(a)
	if n < 0 {
		cur.mouseItem = ""
		return nil
	}
	if id := t.nodes[n].id; cur.mouseItem == id {
		return nil
	} else {
		cur.mouseItem = id
	}
	cutOffVO(a, a.batchFrom, len(a.said))
	voSayItem(a, t, n, voSpeak(a, t, n))
	return nil
}

// SetVoiceOverSpeakUnderMouse turns VoiceOver's Verbosity > Announcements >
// "Speak text under mouse after delay" on or off for b (preset.Preset's
// VoiceOverSpeakUnderMouseOff; on by default).
func SetVoiceOverSpeakUnderMouse(b *Browser, on bool) {
	setVoiceOverAnnounce(b, func(s *voAnnounceSettings) { s.underMouseOff = !on })
}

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
// the Caps Lock key is pressed" on; nothing otherwise.
// Call it with a.mu held.
func voToggleKey(a *announcer, base string, on bool) {
	if base != "CapsLock" || a.voAnnounce.capsLockOff {
		return
	}
	if on {
		sayVOOwn(a, voWords["capsLockOn"])
	} else {
		sayVOOwn(a, voWords["capsLockOff"])
	}
}

// voModifierKey is what a's VoiceOver says of key k: a lone modifier's
// name ("shift"), with "Announce when a modifier key is pressed" on;
// nothing otherwise. Call it with a.mu held.
func voModifierKey(a *announcer, k key) {
	w, ok := voModifierWords[k.base]
	if !ok || !k.plain() || !a.voAnnounce.modifierKeys {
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
