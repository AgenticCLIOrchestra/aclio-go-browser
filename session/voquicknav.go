package session

import "github.com/agenticcliorchestra/aclio-go-browser/preset"

// VoiceOver Utility's Commands > Quick Nav options
// (https://support.apple.com/guide/voiceover/commands-category-voe7adb19917/mac),
// which the preset sets (preset.Preset's VoiceOverQuickNavTypingOff,
// VoiceOverQuickNavLeftRight, VoiceOverQuickNavToggleTone). Apple states no
// default for any of them; each is taken as the behaviour simulated before
// (low confidence): the zero value of voQuickNavSettings changes nothing.
//
//   - Always allow typing in text fields ("Type text instead of entering
//     commands when the VoiceOver cursor is focused on a text area"): on,
//     single-key Quick Nav leaves the character keys to a focused text field
//     (inTextField). Off, they are its Quick Nav keys there too, unless
//     VoiceOver is interacting with the field (VO-Shift-Down): AppleVis
//     (macOS 14.2 on), "single key quicknav might activate and try to move
//     the cursor to a different element" (voTypesInField).
//   - Left and right arrow keys: pressing ArrowLeft and ArrowRight together
//     toggles arrow-key Quick Nav (the default), single-key Quick Nav, both,
//     or does nothing (voLeftRight).
//   - When toggling Quick Nav: Speak says "Single-Key Quick Nav on" / "Quick
//     Nav on" (the default); Play Tone plays voWords' "quickNavOnTone" /
//     "quickNavOffTone" in their place (voSayQuickNavToggle), which "Mute
//     sound effects" mutes.
//
// NVDA hears none of it: the keys Quick Nav takes reach neither NVDA nor
// the page, and NVDA's modes that take the keys (nvdaModeTakesKeys) keep
// them as before.

// voQuickNavSettings are VoiceOver's Commands > Quick Nav options, the zero
// value its defaults.
type voQuickNavSettings struct {
	typingOff bool
	leftRight preset.VoiceOverQuickNavLeftRight
	tone      bool
}

// voQuickNavOf is a's VoiceOver's Quick Nav options, the defaults for no
// announcer.
func voQuickNavOf(a *announcer) voQuickNavSettings {
	if a == nil {
		return voQuickNavSettings{}
	}
	return a.voQuickNav
}

// setVoiceOverQuickNav changes b's VoiceOver Quick Nav options with set, on
// its announcer too.
func setVoiceOverQuickNav(b *Browser, set func(*voQuickNavSettings)) {
	if a := b.announcer; a != nil {
		a.mu.Lock()
		defer a.mu.Unlock()
		set(&a.voQuickNav)
	}
	set(&b.voiceOverQuickNav)
}

// SetVoiceOverQuickNavTyping turns VoiceOver's Commands > Quick Nav >
// "Always allow typing in text fields" on or off for b (preset.Preset's
// VoiceOverQuickNavTypingOff; on by default).
func SetVoiceOverQuickNavTyping(b *Browser, on bool) {
	setVoiceOverQuickNav(b, func(s *voQuickNavSettings) { s.typingOff = !on })
}

// SetVoiceOverQuickNavLeftRight sets VoiceOver's Commands > Quick Nav >
// "Left and right arrow keys" for b (preset.Preset's
// VoiceOverQuickNavLeftRight; "" toggles arrow-key Quick Nav, the default).
func SetVoiceOverQuickNavLeftRight(b *Browser, v preset.VoiceOverQuickNavLeftRight) {
	setVoiceOverQuickNav(b, func(s *voQuickNavSettings) { s.leftRight = v })
}

// SetVoiceOverQuickNavToggleTone sets VoiceOver's Commands > Quick Nav >
// "When toggling Quick Nav" to Play Tone (on) or Speak (off, the default)
// for b (preset.Preset's VoiceOverQuickNavToggleTone).
func SetVoiceOverQuickNavToggleTone(b *Browser, on bool) {
	setVoiceOverQuickNav(b, func(s *voQuickNavSettings) { s.tone = on })
}

// voTypesInField reports whether focus is in a field that takes the
// character keys single-key Quick Nav would otherwise take: Chrome's address
// bar or find bar always; a text field of the page (inTextField) while
// "Always allow typing in text fields" is on, or, with it off, while
// VoiceOver is interacting with it (voInteractingWithFocus).
func voTypesInField(a *announcer) bool {
	if !inTextField(a) {
		return false
	}
	return chromeFieldFocused(a.nvda) || !voQuickNavOf(a).typingOff || voInteractingWithFocus(a)
}

// voInteractingWithFocus reports whether VoiceOver is interacting with the
// focused element (VO-Shift-Down on it, vocontrol.go): its cursor on it,
// the control it interacts with.
func voInteractingWithFocus(a *announcer) bool {
	if a.vo == nil || a.page == nil {
		return false
	}
	cur := voCursorOf(a)
	return cur.control != "" && cur.control == cur.item && cur.backend != 0 && cur.backend == voFocusID(a)
}

// voLeftRight is ArrowLeft and ArrowRight pressed together, as "Left and
// right arrow keys" has it: it toggles arrow-key Quick Nav, single-key
// Quick Nav or both, reporting what to say back; with "do nothing" it
// reports false (the arrows are then as any two arrows: arrow-key Quick
// Nav's, which has no command for them, or the page's).
func voLeftRight(a *announcer) (bool, string) {
	switch voQuickNavOf(a).leftRight {
	case preset.VoiceOverLeftRightSingle:
		return true, voToggleSingle(a)
	case preset.VoiceOverLeftRightBoth:
		// Both on or both off together: either on turns both off (low
		// confidence: Apple doesn't say what toggling both does when only
		// one is on).
		on := !a.vo.arrows && !a.vo.single
		a.vo.arrows, a.vo.single = on, on
		voSayQuickNavToggle(a, "Quick Nav", on)
		if on {
			return true, "VoiceOver turned arrow-key and single-key Quick Nav on (ArrowLeft+ArrowRight toggles both here). " + voArrowsOnInfo + " " + voSingleOnInfo(a)
		}
		return true, "VoiceOver turned arrow-key and single-key Quick Nav off (ArrowLeft+ArrowRight toggles both here): the arrow keys and letters reach the page again."
	case preset.VoiceOverLeftRightNothing:
		return false, ""
	}
	return true, voToggleArrows(a)
}

// voSayQuickNavToggle has VoiceOver say Quick Nav turned on or off, what
// (its words: "Quick Nav", "Single-Key Quick Nav") then "on" / "off", or
// play the toggle's tone with "When toggling Quick Nav" at Play Tone.
func voSayQuickNavToggle(a *announcer, what string, on bool) {
	if voQuickNavOf(a).tone {
		if on {
			sayVO(a, voWords["quickNavOnTone"])
		} else {
			sayVO(a, voWords["quickNavOffTone"])
		}
		return
	}
	if on {
		sayVOOwn(a, what+" on")
	} else {
		sayVOOwn(a, what+" off")
	}
}

// voLeftRightCommands is out, arrow-key Quick Nav's commands for the
// Commands menu and keyboard help, with ArrowLeft+ArrowRight's as "Left and
// right arrow keys" has it: what it toggles, or left out with "do nothing"
// (low confidence: Apple words none of them).
func voLeftRightCommands(a *announcer, out []voCommand) []voCommand {
	desc := ""
	switch voQuickNavOf(a).leftRight {
	case preset.VoiceOverLeftRightSingle:
		desc = "Turn single-key Quick Nav on or off"
	case preset.VoiceOverLeftRightBoth:
		desc = "Turn arrow-key and single-key Quick Nav on or off"
	case preset.VoiceOverLeftRightNothing:
	default:
		return out
	}
	var kept []voCommand
	for _, c := range out {
		if arrowChord(c.key) == "Left+Right" {
			if desc == "" {
				continue
			}
			c.desc = desc
		}
		kept = append(kept, c)
	}
	return kept
}
