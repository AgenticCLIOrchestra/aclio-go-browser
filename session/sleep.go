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

// enterSleep puts NVDA to sleep, remembering the mode it was in. a is nil
// when b doesn't announce.
func enterSleep(a *announcer, st *nvdaState) {
	if modeOf(st) == action.NVDAModeSleep {
		return
	}
	if a != nil {
		sayNVDA(a, "Sleep mode on") // said as it falls asleep
	}
	st.before = modeOf(st)
	st.mode = action.NVDAModeSleep
}

// leaveSleep wakes NVDA, back in the mode it was in, and announces the
// focused element again, in full.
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
	sayNVDA(a, "Sleep mode off")
	if fe := a.last; fe != nil {
		a.last = nil // a full announcement, as on gaining focus
		announceFocus(a, fe)
		a.last = fe
	}
}

// isSleepKey reports whether k toggles sleep mode: NVDA+Shift+S, or
// NVDA+Shift+Z, the laptop layout's key for it (both are the script's
// gestures; nothing else is bound to NVDA+Shift+Z in the desktop layout).
func isSleepKey(k key) bool {
	if !k.nvda || !k.shift || k.ctrl || k.alt || k.meta {
		return false
	}
	switch k.base {
	case "s", "S", "z", "Z":
		return true
	}
	return false
}
