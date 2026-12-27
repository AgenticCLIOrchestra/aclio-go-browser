package session

import (
	"strings"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/nvdalocale"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// NVDA's commands it ships with a key (preset.NVDABoundScripts: browse
// mode's, the document's table navigation, globalCommands'), which
// preset.NVDASettings.Gestures gives another key or unbinds ("None"), as
// gestures.ini does. The simulation runs these commands from their default
// keys, so a key bound to one is read as the command's first default key
// (boundRemap): it then does what that key does, where NVDA would run the
// script. A default key mapped to "None" runs nothing for its class
// (inputCore's GlobalGestureMap): it reaches the page, or is trapped, as a
// key NVDA binds nothing to (unboundDefaultKey). And documentBase's
// toggleIncludeLayoutTables and browseMode's activateLongDesc, which NVDA
// ships without a key, run here (runKeylessScript).

// keyRemap is what Gestures makes of a key (boundRemap).
type keyRemap int

const (
	remapNone    keyRemap = iota // the key runs what it runs by default
	remapScript                  // bound to a default-bound script: its default key
	remapUnbound                 // a default key mapped to "None"
)

// browseDocKeys reports whether the browse mode document around the focus
// is asked for keys (scriptHandler's tree interceptor): a page, a browse
// mode document, none of NVDA's windows, Chrome's UI, NVDA+R's Result or
// math interaction in the way.
func browseDocKeys(a *announcer, st *nvdaState) bool {
	return a.cdp != nil && !st.noDoc && !inAppNoDoc(st) && st.recog == nil && st.math == nil &&
		!nvdaWindowHasKeys(st) && !nativeUIOpen(st)
}

// browseLike reports whether mode (the mode NVDA is in, or was in before
// input help) is browse mode, review mode from browse mode included.
func browseLike(st *nvdaState, mode action.NVDAMode) bool {
	return mode == action.NVDAModeBrowse || mode == action.NVDAModeReview && st.before == action.NVDAModeBrowse
}

// boundRemap is what st's Gestures make of pressed (k as its keyboard
// layout reads it) in mode (the mode NVDA is in, or was in before input
// help): bound to one of preset.NVDABoundScripts, its first default key
// (remapScript), where NVDA would run the script (a document's in browse
// mode, elementsList in focus mode too; globalCommands' where the document
// and the focused field don't keep the key, globalScriptRuns); a default
// key mapped to "None", remapUnbound, where NVDA would have run its script.
// A character key with single letter navigation off runs no script of the
// document's (getAlternativeScript).
func boundRemap(a *announcer, st *nvdaState, pressed, k key, mode action.NVDAMode) (key, keyRemap) {
	script, ok := boundScript(st, pressed)
	if !ok || st.jsDialog != nil {
		return key{}, remapNone
	}
	if script == preset.NVDAUnbind {
		defaults := preset.NVDADefaultScriptsFor(gestureID(pressed))
		for _, s := range defaults {
			if s.Document() && browseDocKeys(a, st) || !s.Document() && !nvdaWindowHasKeys(st) {
				return key{}, remapUnbound
			}
		}
		return key{}, remapNone
	}
	s, ok := preset.NVDABoundScriptOf(script)
	if !ok || len(s.Gestures) == 0 {
		return key{}, remapNone
	}
	if s.Document() {
		if !browseDocKeys(a, st) {
			return key{}, remapNone
		}
		browse := browseLike(st, mode)
		if !browse && !s.Focus || browse && st.letterNavOff && isCharacterKey(pressed) {
			return key{}, remapNone
		}
	} else if !globalScriptRuns(a, st, pressed, k, mode) {
		return key{}, remapNone
	}
	return defaultGestureKey(s.Gestures[0]), remapScript
}

// unboundDefaultKey is a default key mapped to "None" pressed in mode: as a
// key no script is bound to, an NVDA key goes to the page without the NVDA
// key; in browse mode a character key is trapped with a beep while
// TrapNonCommandGestures is on (and reaches the page with single letter
// navigation off); any other key reaches the page.
func unboundDefaultKey(a *announcer, st *nvdaState, pressed key, mode action.NVDAMode) (bool, *string, error) {
	if pressed.nvda {
		return unboundNVDAKey()
	}
	if browseLike(st, mode) && browseDocKeys(a, st) && isCharacterKey(pressed) && !st.letterNavOff && nvdaSettingsOf(st).TrapNonCommandGestures {
		sayNVDA(a, nvdaDefaultBeep) // script_trapNonCommandGesture
		msg := nvdaTrapped
		return true, &msg, nil
	}
	msg := "NVDASettings.Gestures unbinds this key (\"None\"): NVDA ran nothing, and the key reached the page."
	return false, &msg, nil
}

// keylessScript reports whether script is one of the document's scripts
// NVDA ships without a key that the simulation runs itself
// (runKeylessScript): toggleIncludeLayoutTables and activateLongDesc.
func keylessScript(script string) bool {
	return script == preset.NVDALayoutTablesScript || script == preset.NVDALongDescScript
}

// boundKeylessScript is the keyless document script (keylessScript)
// pressed runs in mode, if any: bound to it in st's Gestures, in browse
// mode (neither script has ignoreTreeInterceptorPassThrough), but for a
// character key with single letter navigation off.
func boundKeylessScript(a *announcer, st *nvdaState, pressed key, mode action.NVDAMode) (string, bool) {
	script, ok := boundScript(st, pressed)
	if !ok || !keylessScript(script) || !browseDocKeys(a, st) || !browseLike(st, mode) ||
		st.letterNavOff && isCharacterKey(pressed) {
		return "", false
	}
	return script, true
}

// runKeylessScript runs script, one of keylessScript's. It returns the
// result for the agent.
func runKeylessScript(a *announcer, st *nvdaState, script, input string) string {
	if script == preset.NVDALongDescScript {
		return activateLongDesc(a, input)
	}
	return toggleLayoutTables(a, st, input)
}

// activateLongDesc is browseMode's script_activateLongDesc: it looks for a
// control field with State.HASLONGDESC around the caret's character and
// shows its long description, or says "No long description"
// (ui.message). MS Word's and MSHTML's objects set
// that state; NVDA's buffer sets it from an IAccessibleAction named
// showlongdesc (gecko_ia2), which Chromium never exposes, so in a page it always says that,
// whatever longdesc or aria-details the page has. It returns the result for
// the agent.
func activateLongDesc(a *announcer, input string) string {
	messageNVDA(a, tr(a, "No long description"))
	return "NVDA ran activateLongDesc, the script NVDASettings.Gestures binds this " + input + " to: no control at the caret has a long description NVDA can show (Chromium exposes no showlongdesc action, so Chrome never reports one to NVDA), so it said \"No long description\". The " + input + " didn't reach the page."
}

// toggleLayoutTables is documentBase's script_toggleIncludeLayoutTables:
// it flips documentFormatting.includeLayoutTables and says its new state
// (ui.message). It returns the result for the agent.
func toggleLayoutTables(a *announcer, st *nvdaState, input string) string {
	s := &st.settings
	s.IncludeLayoutTables = !s.IncludeLayoutTables
	if s.IncludeLayoutTables {
		messageNVDA(a, tr(a, "layout tables on"))
		return "NVDA ran toggleIncludeLayoutTables, the script NVDASettings.Gestures binds this " + input + " to: browse mode now treats layout tables as tables (IncludeLayoutTables on). The " + input + " didn't reach the page."
	}
	messageNVDA(a, tr(a, "layout tables off"))
	return "NVDA ran toggleIncludeLayoutTables, the script NVDASettings.Gestures binds this " + input + " to: browse mode reads layout tables as plain text again (IncludeLayoutTables off). The " + input + " didn't reach the page."
}

// boundScriptDoc is s's description in loc, as input help and the Input
// Gestures dialog give it: its default key's (commandDoc's, a quick
// navigation key's quickNavDoc), or, with none, its own.
func boundScriptDoc(loc *nvdalocale.Locale, s preset.NVDABoundScript) string {
	if len(s.Gestures) > 0 {
		mode := action.NVDAModeFocus
		if s.Document() {
			mode = action.NVDAModeBrowse
		}
		if doc := commandDoc(loc, defaultGestureKey(s.Gestures[0]), mode); doc != "" {
			return doc
		}
	}
	return nvdalocale.T(loc, "", s.Doc)
}

// defaultGestureKey is NVDA's gesture id g ("kb:NVDA+f7",
// "kb:control+alt+downArrow") as the key the simulation reads it as,
// Playwright's names cased as nvdaKey's commands compare them ("F7",
// "ArrowDown", "Space").
func defaultGestureKey(g string) key {
	k := gestureKey(g)
	b := strings.ToLower(k.base)
	if len(b) > 1 && b[0] == 'f' && strings.Trim(b[1:], "0123456789") == "" {
		k.base = "F" + b[1:]
		return k
	}
	for pw := range keyLabels {
		if p := strings.ToLower(pw); p == b || playwrightKeyNames[p] == b {
			k.base = pw
			break
		}
	}
	return k
}
