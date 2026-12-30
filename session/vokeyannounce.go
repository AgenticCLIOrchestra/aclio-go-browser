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
// modifier. By default Caps Lock here is the keyboard's, not VoiceOver's
// modifier (VO+ is written apart), so a press toggles it unless it is one
// of NVDA's keys (NVDASettings.CapsLockNVDAKey); with General > "VoiceOver
// modifier" making it one of VoiceOver's (capsLockVOModifier), only every
// second lone press does.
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

// VoiceOver Utility's General > "VoiceOver modifier" (preset.Preset's
// VoiceOverModifier; SetVoiceOverModifier). Apple: "By default, you can use
// either Caps Lock or Control-Option as the VoiceOver modifier" (vo2681),
// and "When you use Caps Lock as the VoiceOver modifier, to type uppercase
// letters, you must quickly press the Caps Lock key twice" (unac048). With
// Caps Lock one of VoiceOver's keys (capsLockVOModifier):
//
//   - CapsLock+<key> is VO+<key> (capsLockAsVO), from the start of perform
//     on: VoiceOver's alone, as any VO key, so it reaches neither NVDA nor
//     the page, counts as a VO repeat (CapsLock+W twice is VO-W-W) and works
//     in keyboard help (VO+K) and the VO lock (VO+Semicolon), where it is
//     named and handled as the VO key it is.
//   - A lone Caps Lock does nothing (voCapsLockAlone): it neither toggles
//     Caps Lock nor reaches NVDA or the page, and VoiceOver says nothing.
//   - The second of two lone presses in a row, with no other action between
//     in one batch (the rule NVDA's own double-pressed Caps Lock follows,
//     nvdaKey's repeats), is a Caps Lock press as without the setting: it
//     toggles Caps Lock, VoiceOver says "caps lock on" / "caps lock off"
//     (voToggleKey, unless VoiceOverCapsLockOff) and NVDA, sharing the
//     keyboard, reports it as it reports any Caps Lock press. A third press
//     does nothing again, a fourth toggles.
//
// The default here is "control option": Caps Lock stays the keyboard's,
// as before. NVDASettings.CapsLockNVDAKey on keeps Caps Lock NVDA's
// whatever this setting says, so NVDA is then unchanged.

// SetVoiceOverModifier sets VoiceOver's General > "VoiceOver modifier" for
// b (preset.Preset's VoiceOverModifier; "" is "control option", Caps Lock
// the keyboard's).
func SetVoiceOverModifier(b *Browser, m preset.VoiceOverModifier) {
	b.voiceOverModifier, b.voCapsPresses = m, 0
}

// capsLockVOModifier reports whether b's Caps Lock is one of VoiceOver's
// modifier keys: with a screen reader listening, VoiceOver's modifier
// "caps lock" or "caps lock or control option", and Caps Lock no NVDA
// key (NVDASettings.CapsLockNVDAKey off).
func capsLockVOModifier(b *Browser) bool {
	return b.announcer != nil && b.voiceOverModifier.CapsLock() && !nvdaSettingsOf(b.nvda).CapsLockNVDAKey
}

// capsLockAsVO is press key s as b's keyboard gives it: CapsLock+<key>
// ("CapsLock+Shift+ArrowDown") is VO+<key> ("VO+Shift+ArrowDown") while
// Caps Lock is VoiceOver's modifier; any other key is s.
func capsLockAsVO(b *Browser, s string) string {
	if !capsLockVOModifier(b) {
		return s
	}
	if rest, ok := splitCapsLock(s); ok {
		// NVDA+ keys stay NVDA's: "NVDA+CapsLock+T" is no VoiceOver key.
		if parseKey(rest).nvda {
			return s
		}
		return "VO+" + rest
	}
	return s
}

// voTakesEveryKey reports whether a VoiceOver mode that takes every key
// (keyboard help, the rotor or Item Chooser, Chrome's VO menu, the
// permission prompt, the download bubble) is active on b.
func voTakesEveryKey(b *Browser) bool {
	a := b.announcer
	if a == nil {
		return false
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if voOwnKeys(a.vo) || (a.vo != nil && (a.vo.menu != nil || a.vo.chromeMenu != nil)) {
		return true
	}
	return permPromptFocused(a.nvda) || downloadBubbleFocused(a.nvda)
}

// loneCapsLock reports whether press key s is Caps Lock alone.
func loneCapsLock(s string) bool {
	k := parseKey(s)
	return k.base == "CapsLock" && k.plain() && !k.cmd && !k.fn
}

// voCapsLockAlone handles a lone Caps Lock press s while Caps Lock is
// VoiceOver's modifier, and reports whether VoiceOver kept it (the press
// then did nothing) and what to report back. Every second press in a row
// it lets through, as a Caps Lock press that toggles Caps Lock (false).
func voCapsLockAlone(b *Browser, s string) (bool, *string) {
	if !loneCapsLock(s) || !capsLockVOModifier(b) {
		return false, nil
	}
	if voTakesEveryKey(b) {
		b.voCapsPresses = 0 // that mode gets every press, as before
		return false, nil
	}
	b.voCapsPresses++
	if b.voCapsPresses%2 == 0 {
		return false, nil
	}
	msg := "Caps Lock is VoiceOver's modifier key here (VoiceOver modifier: " + string(b.voiceOverModifier) + "): pressed alone it did nothing, didn't toggle Caps Lock, and reached neither NVDA nor the page. Pressed again right after, with no other key between, it toggles Caps Lock."
	return true, &msg
}
