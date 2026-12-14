package session

import (
	"github.com/agenticcliorchestra/aclio-go-browser/action"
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
		sayNVDA(a, tr(a, "Sleep mode on")) // said as it falls asleep
	}
	st.before = modeOf(st)
	st.mode = action.NVDAModeSleep
}

// leaveSleep wakes NVDA, back in the mode it was in, and announces the
// focused element again, in full, or, when the active tab's document loaded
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
	sayNVDA(a, tr(a, "Sleep mode off"))
	if st.sleepLoads[a.page] {
		// The document loaded (or the tab was first entered) while asleep:
		// NVDA's gainFocus on waking creates its browse mode document, whose
		// first treeInterceptor_gainFocus is a page load's.
		delete(st.sleepLoads, a.page)
		docLoaded(a, st, true)
		return
	}
	wakeFocus(a)
}

// wakeFocus announces the focused element again, in full, as NVDA's
// gainFocus on waking does. It is NVDA's alone: VoiceOver, on all along,
// heard the focus as it came and isn't told NVDA woke.
func wakeFocus(a *announcer) {
	if fe := a.last; fe != nil {
		voLast, voFor, voCellPrev, hint := a.voLast, a.voFor, a.voCellPrev, a.hint
		a.last = nil // a full announcement, as on gaining focus
		a.nvdaAlone = true
		announceFocus(a, fe)
		a.nvdaAlone = false
		a.last = fe
		a.voLast, a.voFor, a.voCellPrev, a.hint = voLast, voFor, voCellPrev, hint
	}
}

// isSleepKey reports whether k, a desktop key, toggles sleep mode:
// NVDA+Shift+S (the laptop layout's NVDA+Shift+Z is read as it, see
// laptop.go).
func isSleepKey(k key) bool {
	return k.nvda && k.shift && !k.ctrl && !k.alt && !k.meta && (k.base == "s" || k.base == "S")
}
