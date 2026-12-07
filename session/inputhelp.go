package session

import (
	"strings"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/nvdalocale"
)

// The simulated NVDA's input help mode (NVDA+1, as globalCommands'
// toggleInputHelp and inputCore's _handleInputHelp): every key says what it
// is and what it would do, in the mode NVDA was in, instead of doing it, and
// nothing reaches the page. NVDA+1 turns it off again.

// enterInputHelp turns input help on, remembering the mode NVDA was in. NVDA
// says "input help on. Press NVDA+1 again to turn it off." a is nil when b
// doesn't announce.
func enterInputHelp(a *announcer, st *nvdaState) {
	if modeOf(st) != action.NVDAModeInputHelp {
		st.before = modeOf(st)
	}
	st.mode = action.NVDAModeInputHelp
	if a != nil {
		sayNVDA(a, nvdalocale.TNamed(localeOf(a), "", "input help on. Press {gestureKeys} again to turn it off.",
			map[string]string{"gestureKeys": keyDisplayName(localeOf(a), key{base: "1", nvda: true})}))
	}
}

// leaveInputHelp turns input help off, back in the mode NVDA was in. NVDA
// says "input help off".
func leaveInputHelp(a *announcer, st *nvdaState) {
	st.mode = st.before
	if st.mode == action.NVDAModeInputHelp || st.mode == action.NVDAModeOneKeyPass {
		st.mode = action.NVDAModeFocus
	}
	st.before = ""
	if a != nil {
		sayNVDA(a, tr(a, "input help off"))
	}
}

// inputHelpKey is input help for key k: NVDA says the key's name, the
// character it would type when that's different, and the description of the
// command bound to it in the mode NVDA was in, if any. Nothing else happens,
// except for NVDA+1, which turns input help off.
//
// pressed is the key as pressed, k as its keyboard layout reads it (the
// desktop key of a laptop key's command); unbound is set for a key the
// layout leaves without a command.
func inputHelpKey(a *announcer, st *nvdaState, pressed, k key, unbound bool) string {
	name := keyDisplayName(localeOf(a), pressed)
	sayNVDA(a, name)
	if k.nvda && k.base == "1" {
		leaveInputHelp(a, st)
		return "NVDA turned input help off."
	}
	if c := inputHelpCharacter(pressed); c != "" && c != name {
		sayNVDA(a, c)
	}
	if st.math != nil {
		// Interacting with math: its object's commands, else the global
		// ones (no browse mode document is around it).
		if doc, ok := mathCommandDoc(localeOf(a), k); ok {
			sayNVDA(a, doc)
		} else if doc := commandDoc(localeOf(a), k, action.NVDAModeFocus); doc != "" && !unbound {
			sayNVDA(a, doc)
		}
	} else if item, forward, ok := boundGesture(st, pressed); ok && st.before == action.NVDAModeBrowse && !st.noDoc &&
		!(st.letterNavOff && !pressed.ctrl && !pressed.alt && !pressed.meta && !pressed.nvda && (singleChar(pressed) || pressed.base == "Space")) {
		// A quick navigation script bound in Gestures: its nextDoc / prevDoc.
		// NVDA's getAlternativeScript gives none for a character key while
		// single letter navigation is off.
		sayNVDA(a, gestureDoc(localeOf(a), item, forward))
	} else if script, ok := boundGlobalScript(st, pressed); ok && globalScriptRuns(a, st, pressed, k, st.before) {
		// A globalCommands script bound in Gestures: its description.
		sayNVDA(a, globalScriptDoc(localeOf(a), script))
	} else if doc := commandDoc(localeOf(a), k, st.before); doc != "" && !unbound {
		sayNVDA(a, doc)
	}
	return "NVDA input help described this key instead of performing it: nothing happened, and it didn't reach the page."
}

// commandDoc is the description of NVDA's command bound to k in mode (the
// mode input help was turned on from), or "" when k has none: no command, or
// a command NVDA's source gives no description. It covers NVDA's commands
// whether or not the simulation performs them (nvdaGlobalCommandDocs), in
// loc: each description is its own message in NVDA's catalogue.
func commandDoc(loc *nvdalocale.Locale, k key, mode action.NVDAMode) string {
	browse := mode == action.NVDAModeBrowse
	if name := strings.ToLower(k.base); browse && k.isChar() && quickNavKeys[name].match != nil {
		return quickNavDoc(loc, name, !k.shift)
	}
	if doc := commandDocOf(k, browse); doc != "" {
		return nvdalocale.T(loc, "", doc)
	}
	return ""
}

// keyLabels are NVDA's spoken names of keys (keyLabels.localizedKeyLabels),
// by Playwright's key name.
var keyLabels = map[string]string{
	"ArrowDown": "down arrow", "ArrowUp": "up arrow", "ArrowLeft": "left arrow", "ArrowRight": "right arrow",
	"PageUp": "page up", "PageDown": "page down", "Home": "home", "End": "end", "Enter": "enter",
	"Escape": "escape", "Space": "space", "Tab": "tab", "Backspace": "backspace", "Delete": "delete",
	"Insert": "insert", "CapsLock": "caps lock", "NumLock": "num lock", "ScrollLock": "scroll lock",
	"PrintScreen": "print screen", "ContextMenu": "applications", "Pause": "break",
	// The numpad with Num Lock off, as NVDA's review keys assume; with it on,
	// see numLockKeyName.
	"Numpad0": "numpad insert", "Numpad1": "numpad 1", "Numpad2": "numpad 2", "Numpad3": "numpad 3",
	"Numpad4": "numpad 4", "Numpad5": "numpad 5", "Numpad6": "numpad 6", "Numpad7": "numpad 7",
	"Numpad8": "numpad 8", "Numpad9": "numpad 9", "NumpadAdd": "numpad plus", "NumpadSubtract": "numpad minus",
	"NumpadMultiply": "numpad multiply", "NumpadDivide": "numpad divide", "NumpadDecimal": "numpad delete",
	"NumpadEnter": "numpad enter",
}

// keyDisplayName is k's name as NVDA's input help says it: the modifiers,
// then the key, joined with "+" ("NVDA+f2", "ctrl+home", "shift+h",
// "down arrow"), each a key label in loc (keyLabels.localizedKeyLabels; the
// tab key's in context "keyLabel"). NVDA's modifier key (Insert, or Caps
// Lock when it is one) is "NVDA", as a modifier and alone, in every language:
// KeyboardInputGesture's modifierNames and mainKeyName name it "NVDA", and
// localizedKeyLabels has no "nvda" to translate. A
// numpad key with Num Lock on is NVDA's Num Lock key ("numLock numpad 8",
// "ctrl+num lock+numpad plus": Num Lock, as a modifier, comes after the
// others, just before the main key, as KeyboardInputGesture._get_displayName
// puts it).
func keyDisplayName(loc *nvdalocale.Locale, k key) string {
	label := func(s string) string {
		if s == "tab" {
			return nvdalocale.T(loc, "keyLabel", s)
		}
		return nvdalocale.T(loc, "", s)
	}
	var parts []string
	numLockName := numLockKeyName(loc, k)
	if k.nvda {
		parts = append(parts, "NVDA")
	}
	if k.ctrl {
		parts = append(parts, label("ctrl"))
	}
	if k.alt {
		parts = append(parts, label("alt"))
	}
	if k.shift {
		parts = append(parts, label("shift"))
	}
	if k.meta {
		parts = append(parts, label("windows"))
	}
	if k.numLock && numLockName == "" {
		parts = append(parts, label("num lock"))
	}
	base, ok := keyLabels[k.base]
	if k.base == "Insert" || k.base == "NVDA" {
		base = "NVDA"
	} else if numLockName != "" {
		base = numLockName
	} else if ok {
		base = label(base)
	} else {
		base = strings.ToLower(k.base)
	}
	return strings.Join(append(parts, base), "+")
}

// inputHelpCharacter is the character k would type, or "" for a key that
// types none: a character key's, or a numpad key's with Num Lock on ("8").
func inputHelpCharacter(k key) string {
	if r, ok := numLockRune(k); ok {
		return string(r)
	}
	if !k.isChar() {
		return ""
	}
	if k.shift {
		return strings.ToUpper(k.base)
	}
	return k.base
}
