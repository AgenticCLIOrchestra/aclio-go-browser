package session

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/nvdalocale"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// The simulated NVDA's input help mode (NVDA+1, as globalCommands'
// toggleInputHelp and inputCore's _handleInputHelp): every key says what it
// is and what it would do, in the mode NVDA was in, instead of doing it, and
// nothing reaches the page. NVDA+1 turns it off again.

// enterInputHelp turns input help on, remembering the mode NVDA was in. NVDA
// says "input help on. Press NVDA+1 again to turn it off." a is nil when b
// doesn't announce.
func enterInputHelp(a *announcer, st *nvdaState) {
	stackOver(st)
	st.mode = action.NVDAModeInputHelp
	if a != nil {
		messageNVDA(a, nvdalocale.TNamed(localeOf(a), "", "input help on. Press {gestureKeys} again to turn it off.",
			map[string]string{"gestureKeys": keyDisplayName(localeOf(a), key{base: "1", nvda: true})}))
	}
}

// leaveInputHelp turns input help off, back in the mode NVDA was in. NVDA
// says "input help off".
func leaveInputHelp(a *announcer, st *nvdaState) {
	unstack(st)
	if a != nil {
		messageNVDA(a, tr(a, "input help off"))
	}
}

// inputHelpKey is input help for key k, as inputCore's _handleInputHelp: NVDA
// says the key's name, at symbol level all whatever its setting ("comma",
// "shift plus comma"), then the character it would type, if the key has no
// script and the character sounds different from the name, then the
// description of the command bound to it in the mode NVDA was in, if any,
// at the user's level (speakMessage). Before the speech, the name, the
// character when it is spoken and the description are brailled as a
// message (inputHelpBraille). Nothing else happens, except for NVDA+1,
// which turns input help off.
//
// pressed is the key as pressed, k as its keyboard layout reads it (the
// desktop key of a laptop key's command); unbound is set for a key the
// layout leaves without a command.
func inputHelpKey(a *announcer, st *nvdaState, pressed, k key, unbound, passed bool) string {
	name := nvdaKeyDisplayName(localeOf(a), st, pressed)
	if passed {
		// The second press of the NVDA key is no NVDA modifier: input help names
		// it by its own key, "insert", "numpad insert" or "caps lock"
		// (mainKeyName).
		if pressed.base == "NVDA" {
			pressed.base = nvdaKeyAlone(st)
		}
		name = nvdalocale.T(localeOf(a), "", keyLabels[pressed.base])
	}
	if k.nvda && k.base == "1" && !unbound { // "None" (unbound) leaves NVDA+1 no script
		// toggleInputHelp: no description; the key's name is brailled and
		// spoken, then the script runs, and its "input help off" message
		// replaces the name on the display.
		nvdaBrailleMessage(a, name)
		sayNVDASymbolsAll(a, name)
		leaveInputHelp(a, st)
		return "NVDA turned input help off."
	}
	doc, script := inputHelpDoc(a, st, pressed, k, unbound)
	var c inputHelpChar
	if !script {
		// KeyboardInputGesture._get_inputHelpCharacter: none for a key with
		// a script (its command's behaviour is kept) or an NVDA modifier
		// (inputHelpCharacter has none for one).
		c = inputHelpCharacterOf(a, name, inputHelpCharacter(pressed))
	}
	// braille.handler.message before any speech, with the raw texts.
	nvdaBrailleMessage(a, inputHelpBraille(name, c.c, doc))
	sayNVDASymbolsAll(a, name)
	sayInputHelpChar(a, c)
	if doc != "" {
		sayNVDA(a, doc)
	}
	return "NVDA input help described this key instead of performing it: nothing happened, and it didn't reach the page."
}

// inputHelpDoc is the description input help says for key k (pressed as
// pressed) in the mode NVDA was in, "" for none, and whether the key has a
// script there (gesture.script), described or not: in browse mode every
// character key has one while TrapNonCommandGestures is on, NVDA's
// getAlternativeScript giving one with none script_trapNonCommandGesture,
// which has no description; with single letter navigation off it gives
// none for a character key.
func inputHelpDoc(a *announcer, st *nvdaState, pressed, k key, unbound bool) (string, bool) {
	loc := localeOf(a)
	if st.math != nil {
		// Interacting with math: its object's commands, else the global
		// ones (no browse mode document is around it).
		if doc, ok := mathCommandDoc(loc, k); ok {
			return doc, true
		}
		if doc := commandDoc(loc, k, action.NVDAModeFocus); doc != "" && !unbound {
			return doc, true
		}
		return "", false
	}
	// In Chrome's address bar, find bar or context menu there is no browse
	// mode document: focus mode's commands (see omnibox.go, chromeui.go).
	browse := st.before == action.NVDAModeBrowse && !st.noDoc && !nativeUIOpen(st)
	character := !pressed.ctrl && !pressed.alt && !pressed.meta && !pressed.nvda && (singleChar(pressed) || pressed.base == "Space") // gesture.isCharacter
	if item, forward, ok := boundGesture(st, pressed); ok && browse && !(st.letterNavOff && character) {
		// A quick navigation script bound in Gestures: its nextDoc / prevDoc.
		// NVDA's getAlternativeScript gives none for a character key while
		// single letter navigation is off.
		return gestureDoc(loc, item, forward), true
	}
	if script, ok := boundGlobalScript(st, pressed); ok && globalScriptRuns(a, st, pressed, k, st.before) {
		// A globalCommands script bound in Gestures: its description.
		return globalScriptDoc(loc, script), true
	}
	if script, ok := boundKeylessScript(a, st, pressed, st.before); ok {
		// documentBase's toggleIncludeLayoutTables or browseMode's
		// activateLongDesc bound in Gestures.
		s, _ := preset.NVDABoundScriptOf(script)
		return boundScriptDoc(loc, s), true
	}
	mode := st.before
	if nativeUIOpen(st) && mode == action.NVDAModeBrowse {
		mode = action.NVDAModeFocus
	}
	if browse && character && st.letterNavOff {
		mode = action.NVDAModeFocus // the browse mode document gives it no script
	}
	if doc := commandDoc(loc, k, mode); doc != "" && !unbound {
		return doc, true
	}
	trapped := browse && character && !st.letterNavOff && nvdaSettingsOf(st).TrapNonCommandGestures
	return "", trapped
}

// inputHelpBraille is the braille message input help shows for a gesture
// before speaking it (_handleInputHelp's brailleItems): its display name,
// then the character it would type when that is reported (c, "" for none)
// and its script's description (doc, "" for none), joined with two tabs.
// They are the raw texts, not speech's symbol-processed ones.
func inputHelpBraille(name, c, doc string) string {
	items := []string{name}
	if c != "" {
		items = append(items, c)
	}
	if doc != "" {
		items = append(items, doc)
	}
	return strings.Join(items, "\t\t")
}

// inputHelpChar is the character input help reports after a key's name
// (_handleInputHelp's reportInputHelpCharacter): c ("" when none is
// reported), spoken spelled (spelled, speakSpelling's speech) or at symbol
// level all.
type inputHelpChar struct {
	c       string
	spell   bool
	spelled []string
}

// inputHelpCharacterOf is character c (none for "") as input help reports
// it after key name name, as _handleInputHelp does: only when the two, as
// spoken and case-folded, sound different; spelled (speakSpelling, so a
// capital is "cap H" with SayCapForCapitals) when it is whitespace or one
// upper-case letter (_shouldSpellInputHelpCharacter), else spoken at
// symbol level all. It is the zero inputHelpChar when none is reported.
func inputHelpCharacterOf(a *announcer, name, c string) inputHelpChar {
	if c == "" {
		return inputHelpChar{}
	}
	r, _ := utf8.DecodeRuneInString(c)
	spell := strings.TrimSpace(c) == "" || utf8.RuneCountInString(c) == 1 && unicode.IsLetter(r) && unicode.IsUpper(r)
	var spelled []string
	said := ""
	if spell {
		spelled = spellItemsIn(localeOf(a), speechLocale(a), settingsOf(a), capPitch(a), c, false)
		var text []string
		for _, s := range spelled {
			if !strings.HasPrefix(s, "(sound: ") && !isPitchMark(s) {
				text = append(text, s)
			}
		}
		said = inputHelpSpeech(a, strings.Join(text, " "), symbolChar)
	} else {
		said = inputHelpSpeech(a, c, symbolAll)
	}
	if inputHelpSpeech(a, name, symbolAll) == said {
		return inputHelpChar{}
	}
	return inputHelpChar{c: c, spell: spell, spelled: spelled}
}

// sayInputHelpChar speaks h's character, when it is reported.
func sayInputHelpChar(a *announcer, h inputHelpChar) {
	switch {
	case h.c == "":
	case h.spell:
		sayNVDA(a, h.spelled...)
	default:
		sayNVDASymbolsAll(a, h.c)
	}
}

// inputHelpSpeech is text as NVDA speaks it at level, case-folded
// (_getNormalizedInputHelpTextSpeech; at symbolChar, a spelled character's
// names are left as they are).
func inputHelpSpeech(a *announcer, text string, level symbolLevel) string {
	if level == symbolChar {
		return strings.ToLower(text)
	}
	var st *nvdaState
	if a != nil {
		st = a.nvda
	}
	items := speakSymbolsDicts(func(code string) *nvdalocale.Locale { return localeFor(a, code) }, nvdaUserDicts(st), nvdaSettingsOf(st).UserSymbols, !speechDictsOff(st),
		[]preset.Announcement{{Text: text, NVDA: true}}, level,
		st != nil && nvdaSettingsOf(st).UnicodeNormalization, st == nil || nvdaSettingsOf(st).CLDRSymbols, preset.NVDASymbolRepeatAnnounceThresholdOf(nvdaSettingsOf(st)))
	var out []string
	for _, it := range items {
		out = append(out, it.Text)
	}
	return strings.ToLower(strings.Join(out, " "))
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
// tab key's in context "keyLabel"). NVDA's modifier key (k.nvda, or a k
// whose base is "NVDA": callers name a pressed NVDA key so, see
// nvdaKeyDisplayName) is "NVDA", as a modifier and alone, in every language:
// KeyboardInputGesture's modifierNames and mainKeyName name it "NVDA", and
// localizedKeyLabels has no "nvda" to translate. A symbol typed with Shift
// on a US keyboard is Shift and its unshifted key ("<" is "shift+,", "!"
// "shift+1"), as mainKeyName names the key by its virtual key, whose
// character MapVirtualKeyEx gives unshifted (shiftedSymbols, as gestureID).
// A numpad key with Num Lock on is NVDA's Num Lock key ("numLock numpad 8",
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
	if b, ok := shiftedSymbols[k.base]; ok {
		k.base, k.shift = b, true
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
	if k.base == "NVDA" {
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

// nvdaKeyDisplayName is keyDisplayName for key k as st's NVDA gets it: a
// key that is one of its NVDA modifier keys (nvdaModifierKey) is "NVDA"
// (mainKeyName), any other by its own name ("insert", "numpad insert").
func nvdaKeyDisplayName(loc *nvdalocale.Locale, st *nvdaState, k key) string {
	if nvdaModifierKey(st, k) {
		k.base = "NVDA"
	}
	return keyDisplayName(loc, k)
}

// inputHelpCharacter is the character k would type, or "" for a key that
// types none: a character key's, or a numpad key's with Num Lock on ("8").
// Shift with a symbol's key types the shifted symbol on a US keyboard
// ("shift+," types "<", see shiftedSymbols).
func inputHelpCharacter(k key) string {
	if r, ok := numLockRune(k); ok {
		return string(r)
	}
	if k.base == "Space" && !k.ctrl && !k.alt && !k.meta && !k.nvda && !k.vo {
		// Space and Shift+Space type a space, which NVDA spells "space".
		return " "
	}
	if !k.isChar() {
		return ""
	}
	if k.shift {
		if s, ok := unshiftedSymbols[k.base]; ok {
			return s
		}
		return strings.ToUpper(k.base)
	}
	return k.base
}

// inInputHelpMode runs f in the mode under input help, when st is in input
// help from focus, browse or native selection mode, and reports whether it
// did. It then turns input help back on, over the mode f left NVDA in. This
// is how input help handles a focus change or a page load that the page
// makes: NVDA's input help catches only key presses (inputCore's
// isInputHelpActive is read only by inputCore, keyboardHandler and speech).
// Its tree interceptors and event handling run as they would without it,
// including browse mode's switch to focus mode and a new document's first
// event_treeInterceptor_gainFocus.
func inInputHelpMode(st *nvdaState, f func()) bool {
	if modeOf(st) != action.NVDAModeInputHelp {
		return false
	}
	switch st.before {
	case action.NVDAModeFocus, action.NVDAModeBrowse, action.NVDAModeNativeSelection:
		st.mode, st.underInputHelp = st.before, true
		f()
		st.underInputHelp = false
		st.before, st.mode = modeOf(st), action.NVDAModeInputHelp
		return true
	case action.NVDAModeReview:
		// Over review mode: f runs in review mode over the browse or focus
		// mode under it, as browse mode's focus handling does whatever the
		// review cursor is doing, then input help goes back on over what f
		// left.
		unstack(st)
		st.underInputHelp = true
		f()
		st.underInputHelp = false
		stackOver(st)
		st.mode = action.NVDAModeInputHelp
		return true
	}
	return false // from another mode, handled as before
}
