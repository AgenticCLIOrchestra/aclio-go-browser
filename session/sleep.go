package session

import (
	"strings"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// The simulated NVDA's sleep mode (NVDA+Shift+S, or the laptop layout's
// NVDA+Shift+Z, globalCommands' toggleCurrentAppSleepMode): NVDA says "Sleep
// mode on" and then ignores the page entirely, saying nothing about it, and
// every key reaches the page, except that command, the one allowed in sleep
// mode (allowInSleepMode),
// which wakes NVDA: "Sleep mode off", then the focused element is announced
// again (NVDA's gainFocus on waking), and NVDA is back in the mode it was in.
// A document that loaded while asleep (a tab's too, its load handled once
// the tab is active, so a tab first entered asleep) has no browse mode document yet
// (treeInterceptorHandler.update makes none in sleep mode): that gainFocus
// creates it, and NVDA does what it does on a page load (see pageload.go),
// from the mode it was in: browse mode and its sound, the title and say
// all, or focus mode on a focused field.

// enterSleep puts NVDA to sleep, remembering the mode it was in. a is nil
// when b doesn't announce.
func enterSleep(a *announcer, st *nvdaState) {
	if modeOf(st) == action.NVDAModeSleep {
		return
	}
	if a != nil {
		messageNVDA(a, tr(a, "Sleep mode on")) // said as it falls asleep
	}
	st.before = modeOf(st)
	st.mode = action.NVDAModeSleep
}

// leaveSleep wakes NVDA, back in the mode it was in, and announces the
// focused element again (wakeFocus), or, when the active tab's document loaded
// while asleep, handles that load as NVDA's first focus on it.
func leaveSleep(a *announcer, st *nvdaState) {
	st.mode = st.before
	switch st.mode {
	case "", action.NVDAModeSleep, action.NVDAModeOneKeyPass, action.NVDAModeInputHelp:
		st.mode = action.NVDAModeFocus
	}
	st.before = ""
	if a == nil {
		return
	}
	from := len(a.said)
	messageNVDA(a, tr(a, "Sleep mode off"))
	if st.sleepLoads[a.page] {
		// The document loaded (or the tab was first entered) while asleep:
		// NVDA's gainFocus on waking creates its browse mode document, whose
		// first treeInterceptor_gainFocus is a page load's.
		delete(st.sleepLoads, a.page)
		docLoaded(a, st, true)
		return
	}
	wakeFocus(a, from)
}

// wakeFocus is NVDA's gainFocus on waking, after "Sleep mode off" (said
// from a.said[from]): api.setFocusObject followed the page while asleep
// (doPreGainFocus sets it before its sleep mode return), so the focus is
// the one NVDA already has and no focusEntered fires (preset's Refocus):
// in focus mode, NVDA speaks the element alone. In browse mode, the
// document speaks it as text (speakTextInfo, its control field cache
// against the cursor's, which didn't move asleep) and moves the cursor to
// it; a focus that passes through switches to focus mode, cancelling
// speech first ("a focus change should cause page reading to stop"),
// which cuts "Sleep mode off" off, then the element, alone, and the focus
// mode sound. NVDA's speech alone, VoiceOver (not told when NVDA wakes)
// having heard the focus while NVDA slept.
func wakeFocus(a *announcer, from int) {
	fe := a.last
	if fe == nil {
		return
	}
	st := a.nvda
	browse := modeOf(st) == action.NVDAModeBrowse
	cut := len(a.said)
	w := *fe
	w.Refocus = true
	a.last = nil // NVDA's focus gained, as on a focus event
	announceFocusWith(a, &w, wakeSayNVDA, nil)
	a.last = fe
	if browse && modeOf(st) == action.NVDAModeFocus {
		cutOffNVDA(a, from, cut)
	}
}

// focusAnew announces the focused element in full, as NVDA's gainFocus on a
// focus line it has no part of yet (NVDA starting, a document that loaded
// while asleep): NVDA's speech alone, VoiceOver not told.
func focusAnew(a *announcer) {
	if fe := a.last; fe != nil {
		a.last = nil // a full announcement, as on gaining focus
		announceFocusWith(a, fe, wakeSayNVDA, nil)
		a.last = fe
	}
}

// isSleepKey reports whether k, a desktop key, toggles sleep mode:
// NVDA+Shift+S (the laptop layout's NVDA+Shift+Z is read as it, see
// laptop.go).
func isSleepKey(k key) bool {
	return k.nvda && k.shift && !k.ctrl && !k.alt && !k.meta && (k.base == "s" || k.base == "S")
}

// wakeSayNVDA speaks fe for NVDA alone as appendFocus does for both: the
// focus, then a rich text editor's line at the caret (NVDA's getObjectSpeech
// reads it by line).
func wakeSayNVDA(a *announcer, fe *preset.FocusedElement) {
	sayFocusNVDA(a, fe)
	if c := fe.Caret; c != nil && c.Rich && c.Selected == "" && fe.Value != nil && strings.TrimSpace(*fe.Value) != "" {
		richFocusLine(a, fe)
	}
}
