package session

import (
	"strings"
	"sync"
)

// The descriptions NVDA's input help gives for its keyboard commands, word for
// word from NVDA's source (each script's description), keyed by the gesture
// as the source binds it in the desktop layout. Input help describes these
// whether or not the simulation performs the command: it is what NVDA says.
// They also tell an NVDA+ key NVDA binds from one it doesn't (nvdaBinds):
// pressed, a bound key the simulation doesn't perform does nothing, and an
// unbound one reaches the page without the NVDA key, as NVDA passes it on.
// Commands with no description in NVDA's source (the browse mode cursor and
// selection keys, Tab, Escape, Control+C, ...) aren't here: input help says
// only the key's name for them, as NVDA does.

// nvdaGlobalCommandDocs are globalCommands' commands, which apply in every
// mode.
var nvdaGlobalCommandDocs = map[string]string{
	"NVDA+shift+d":              "Cycles through audio ducking modes which determine when NVDA lowers the volume of other sounds",
	"NVDA+1":                    "Turns input help on or off. When on, any input such as pressing a key on the keyboard will tell you what script is associated with that input, if any.",
	"NVDA+shift+s":              "Toggles sleep mode on and off for the active application.",
	"NVDA+upArrow":              "Reports the current line under the application cursor. Pressing this key twice will spell the current line. Pressing three times will spell the line using character descriptions.",
	"numpadDivide":              "Clicks the left mouse button once at the current mouse position",
	"numpadMultiply":            "Clicks the right mouse button once at the current mouse position",
	"shift+numpadDivide":        "Locks or unlocks the left mouse button",
	"shift+numpadMultiply":      "Locks or unlocks the right mouse button",
	"NVDA+shift+upArrow":        "Announces the current selection in edit controls and documents. Pressing twice spells this information. Pressing three times spells it using character descriptions. Pressing four times shows it in a browsable message.",
	"NVDA+f12":                  "If pressed once, reports the current time. If pressed twice, reports the current date",
	"NVDA+control+upArrow":      "Increases the currently active setting in the synth settings ring",
	"NVDA+control+pageUp":       "Increases the currently active setting in the synth settings ring in a larger step",
	"NVDA+control+downArrow":    "Decreases the currently active setting in the synth settings ring",
	"NVDA+control+pageDown":     "Decreases the currently active setting in the synth settings ring in a larger step",
	"NVDA+control+rightArrow":   "Moves to the next available setting in the synth settings ring",
	"NVDA+control+leftArrow":    "Moves to the previous available setting in the synth settings ring",
	"NVDA+2":                    "Cycles through options for when to speak typed characters.",
	"NVDA+3":                    "Cycles through options for when to speak typed words.",
	"NVDA+4":                    "Toggles on and off the speaking of command keys",
	"NVDA+alt+k":                "Toggles braille automatic scroll",
	"NVDA+alt+l":                "Increases the rate for braille automatic scroll",
	"NVDA+alt+j":                "Decreases the rate for braille automatic scroll",
	"NVDA+p":                    "Cycles through speech symbol levels which determine what symbols are spoken",
	"NVDA+numpadDivide":         "Moves the mouse pointer to the current navigator object",
	"NVDA+numpadMultiply":       "Sets the navigator object to the current object under the mouse pointer and speaks it",
	"NVDA+numpad7":              "Switches to the next review mode (e.g. object, document or screen) and positions the review position at the point of the navigator object",
	"NVDA+numpad1":              "Switches to the previous review mode (e.g. object, document or screen) and positions the review position at the point of the navigator object",
	"NVDA+numpad5":              "Reports the current navigator object. Pressing twice spells this information, and pressing three times Copies name and value of this object to the clipboard",
	"NVDA+shift+numpadDelete":   "Reports information about the location of the text or object at the review cursor. Pressing twice may provide further detail.",
	"NVDA+numpadDelete":         "Reports information about the location of the text or object at the position of system caret. Pressing twice may provide further detail.",
	"NVDA+numpadMinus":          "Sets the navigator object to the current focus, and the review cursor to the position of the caret inside it, if possible.",
	"NVDA+shift+numpadMinus":    "Pressed once sets the keyboard focus to the navigator object, pressed twice sets the system caret to the position of the review cursor",
	"NVDA+numpad8":              "Moves the navigator object to the object containing it",
	"NVDA+numpad6":              "Moves the navigator object to the next object",
	"NVDA+numpad4":              "Moves the navigator object to the previous object",
	"NVDA+numpad2":              "Moves the navigator object to the first object inside it",
	"NVDA+numpadEnter":          "Performs the default action on the current navigator object (example: presses it if it is a button).",
	"shift+numpad7":             "Moves the review cursor to the top line of the current navigator object and speaks it",
	"numpad7":                   "Moves the review cursor to the previous line of the current navigator object and speaks it",
	"numpad8":                   "Reports the line of the current navigator object where the review cursor is situated. If this key is pressed twice, the current line will be spelled. Pressing three times will spell the line using character descriptions.",
	"numpad9":                   "Moves the review cursor to the next line of the current navigator object and speaks it",
	"NVDA+pageUp":               "Moves the review cursor to the previous page of the current navigator object and speaks it",
	"NVDA+pageDown":             "Moves the review cursor to the next page of the current navigator object and speaks it",
	"shift+numpad9":             "Moves the review cursor to the bottom line of the current navigator object and speaks it",
	"numpad4":                   "Moves the review cursor to the previous word of the current navigator object and speaks it",
	"numpad5":                   "Speaks the word of the current navigator object where the review cursor is situated. Pressing twice spells the word. Pressing three times spells the word using character descriptions",
	"numpad6":                   "Moves the review cursor to the next word of the current navigator object and speaks it",
	"shift+numpad1":             "Moves the review cursor to the first character of the line where it is situated in the current navigator object and speaks it",
	"numpad1":                   "Moves the review cursor to the previous character of the current navigator object and speaks it",
	"numpad2":                   "Reports the character of the current navigator object where the review cursor is situated. Pressing twice reports a description or example of that character. Pressing three times reports the numeric value of the character in decimal and hexadecimal",
	"numpad3":                   "Moves the review cursor to the next character of the current navigator object and speaks it",
	"shift+numpad3":             "Moves the review cursor to the last character of the line where it is situated in the current navigator object and speaks it",
	"NVDA+alt+home":             "Moves the review cursor to the first character of the selection, and speaks it",
	"NVDA+alt+end":              "Moves the review cursor to the last character of the selection, and speaks it",
	"NVDA+s":                    "Cycles between speech modes.",
	"NVDA+control+space":        "Moves the focus out of the current embedded object and into the document that contains it",
	"NVDA+space":                "Toggles between browse mode and focus mode. When in focus mode, keys will pass straight through to the application, allowing you to interact directly with a control. When in browse mode, you can navigate the document with the cursor, quick navigation keys, etc.",
	"NVDA+q":                    "Quits NVDA!",
	"NVDA+n":                    "Shows the NVDA menu",
	"numpadPlus":                "Reads from the review cursor up to the end of the current text, moving the review cursor as it goes",
	"NVDA+downArrow":            "Reads from the system caret up to the end of the text, moving the caret as it goes",
	"NVDA+shift+f":              "Reports formatting info for the current review cursor position. If pressed twice, presents the information in browse mode",
	"NVDA+f":                    "Reports formatting info for the text under the caret. If pressed twice, presents the information in browse mode",
	"NVDA+d":                    "Report summary of any annotation details at the system caret.",
	"NVDA+tab":                  "Reports the object with focus. If pressed twice, spells the information. Pressing three times spells it using character descriptions.",
	"NVDA+end":                  "Reads the current application status bar. If pressed twice, spells the information. If pressed three times, copies the status bar to the clipboard",
	"shift+numpad2":             "Reports the shortcut key of the currently focused object",
	"NVDA+m":                    "Toggles the reporting of information as the mouse moves",
	"NVDA+t":                    "Reports the title of the current application or foreground window. If pressed twice, spells the title. If pressed three times, copies the title to the clipboard",
	"NVDA+b":                    "Reads all controls in the active window",
	"NVDA+f1":                   "Logs information about the current navigator object which is useful to developers and activates the log viewer so the information can be examined.",
	"NVDA+control+shift+f1":     "Mark the current end of the log as the start of the fragment to be copied to clipboard by pressing again.",
	"NVDA+u":                    "Toggles between beeps, speech, beeps and speech, and off, for reporting progress bar updates",
	"NVDA+5":                    "Toggles on and off the reporting of dynamic content changes, such as new text in dos console windows",
	"NVDA+6":                    "Toggles on and off the movement of the review cursor due to the caret moving.",
	"NVDA+7":                    "Toggles on and off the movement of the navigator object due to focus changes",
	"NVDA+shift+b":              "Reports battery status and time remaining if AC is not plugged in",
	"NVDA+f2":                   "The next key that is pressed will not be handled at all by NVDA, it will be passed directly through to Windows.",
	"NVDA+control+f1":           "Speaks the filename of the active application along with the name of the currently loaded appModule",
	"NVDA+control+g":            "Shows NVDA's general settings",
	"NVDA+control+s":            "Shows the NVDA synthesizer selection dialog",
	"NVDA+control+v":            "Shows NVDA's speech settings",
	"NVDA+control+a":            "Shows the NVDA braille display selection dialog",
	"NVDA+control+u":            "Shows NVDA's audio settings",
	"NVDA+control+k":            "Shows NVDA's keyboard settings",
	"NVDA+control+m":            "Shows NVDA's mouse settings",
	"NVDA+control+o":            "Shows NVDA's object presentation settings",
	"NVDA+control+b":            "Shows NVDA's browse mode settings",
	"NVDA+control+d":            "Shows NVDA's document formatting settings",
	"NVDA+control+w":            "Shows NVDA's magnifier settings",
	"NVDA+control+c":            "Saves the current NVDA configuration",
	"NVDA+control+r":            "Pressing once reverts the current configuration to the most recently saved state. Pressing three times resets to factory defaults.",
	"NVDA+control+z":            "Activates the NVDA Python Console, primarily useful for development",
	"NVDA+control+t":            "Toggle tethering of braille between the focus and the review position",
	"NVDA+alt+t":                "Toggles braille mode",
	"NVDA+c":                    "Reports the text on the Windows clipboard. Pressing twice spells this information. Pressing three times spells it using character descriptions.",
	"NVDA+f9":                   "Marks the current position of the review cursor as the start of text to be selected or copied",
	"NVDA+shift+F9":             "Move the review cursor to the position marked as the start of text to be selected or copied",
	"NVDA+f10":                  "If pressed once, the text from the previously set start marker up to and including the current position of the review cursor is selected. If pressed twice, the text is copied to the clipboard",
	"NVDA+control+f3":           "Reloads app modules and global plugins without restarting NVDA, which can be Useful for developers",
	"NVDA+k":                    "Report the destination URL of the link at the position of caret or focus. If pressed twice, shows the URL in a window for easier review.",
	"NVDA+numpad3":              "Moves to the next object in a flattened view of the object navigation hierarchy",
	"NVDA+numpad9":              "Moves to the previous object in a flattened view of the object navigation hierarchy",
	"NVDA+control+alt+t":        "Toggles the support of touch interaction",
	"NVDA+control+p":            "Shows the NVDA Configuration Profiles dialog",
	"NVDA+alt+m":                "Begins interaction with math content",
	"NVDA+r":                    "Recognizes the content of the current navigator object with Windows OCR",
	"NVDA+control+escape":       "Toggles the state of the screen curtain, enable to make the screen black or disable to show the contents of the screen. Pressed once, screen curtain is enabled until you restart NVDA. Pressed twice, screen curtain is enabled until you disable it",
	"NVDA+shift+w":              "Toggle the magnifier on and off",
	"NVDA+shift+=":              "Increase the magnification level, or start the magnifier",
	"NVDA+shift+-":              "Decrease the magnification level",
	"nvda+alt+leftArrow":        "Pan the magnified view left",
	"nvda+alt+rightArrow":       "Pan the magnified view right",
	"nvda+alt+upArrow":          "Pan the magnified view up",
	"nvda+alt+downArrow":        "Pan the magnified view down",
	"nvda+shift+alt+leftArrow":  "Pan the magnified view to left edge",
	"nvda+shift+alt+rightArrow": "Pan the magnified view to right edge",
	"nvda+shift+alt+upArrow":    "Pan the magnified view to top edge",
	"nvda+shift+alt+downArrow":  "Pan the magnified view to bottom edge",
	"NVDA+shift+i":              "Cycle through the color filters",
	"NVDA+shift+l":              "Temporarily show an overview of the entire screen",
	"NVDA+alt+s":                "Cycles through sound split modes",
	"NVDA+alt+r":                "Toggles whether Remote Access is connected",
	"NVDA+alt+tab":              "Switches whether the keyboard controls the local or remote computer",
	"NVDA+x":                    "Repeat the last spoken information. Pressing twice shows it in a browsable message.",
	"NVDA+control+x":            "Copies the last spoken information to the clipboard.",
}

// nvdaBrowseCommandDocs are browse mode's commands (browseMode's tree
// interceptors, cursorManager and virtualBuffers), which apply in browse mode
// only, except those in nvdaFocusCommandDocs. Quick navigation keys are
// described by quickNavDoc.
var nvdaBrowseCommandDocs = map[string]string{
	"NVDA+f7":                     "Lists various types of elements in this document",
	"enter":                       "Activates the current object in the document",
	"numpadEnter":                 "Activates the current object in the document",
	"space":                       "Activates the current object in the document",
	"NVDA+shift+space":            "Toggles single letter navigation on and off. When on, single letter keys in browse mode jump to various kinds of elements on the page. When off, these keys are passed to the application",
	"control+alt+downArrow":       "moves to the next table row",
	"control+alt+upArrow":         "moves to the previous table row",
	"control+alt+rightArrow":      "moves to the next table column",
	"control+alt+leftArrow":       "moves to the previous table column",
	"control+alt+pageUp":          "moves to the first table row",
	"control+alt+pageDown":        "moves to the last table row",
	"control+alt+home":            "moves to the first table column",
	"control+alt+end":             "moves to the last table column",
	"NVDA+control+alt+rightArrow": "Reads the row horizontally from the current cell rightwards to the last cell in the row.",
	"NVDA+control+alt+downArrow":  "Reads the column vertically from the current cell downwards to the last cell in the column.",
	"NVDA+control+alt+leftArrow":  "Reads the current row horizontally from left to right without moving the system caret.",
	"NVDA+control+alt+upArrow":    "Reads the current column vertically from top to bottom without moving the system caret.",
	"shift+,":                     "Moves to the start of the container element, such as a list or table",
	",":                           "Moves past the end of the container element, such as a list or table",
	"NVDA+v":                      "Toggles on and off if the screen layout is preserved while rendering the document content",
	"NVDA+shift+f10":              "Toggles native selection mode on and off",
	"NVDA+f3":                     "find the next occurrence of the previously entered text string from the current cursor's position",
	"NVDA+shift+f3":               "find the previous occurrence of the previously entered text string from the current cursor's position",
	"NVDA+Control+f":              "find a text string from the current cursor position",
	"NVDA+f5":                     "Refreshes the document content",
}

// nvdaFocusCommandDocs are the browse mode commands that also apply in focus
// mode (ignoreTreeInterceptorPassThrough in NVDA's source).
var nvdaFocusCommandDocs = []string{"NVDA+f7"}

// commandDocs are the descriptions above by gestureID.
type commandDocs struct{ global, browse, focus map[string]string }

var commandDocIndex = sync.OnceValue(func() commandDocs {
	index := func(docs map[string]string) map[string]string {
		out := make(map[string]string, len(docs))
		for g, d := range docs {
			out[gestureID(parseKey(g))] = d
		}
		return out
	}
	focus := map[string]string{}
	for _, g := range nvdaFocusCommandDocs {
		focus[g] = nvdaBrowseCommandDocs[g]
	}
	return commandDocs{index(nvdaGlobalCommandDocs), index(nvdaBrowseCommandDocs), index(focus)}
})

// commandDocOf is the description of NVDA's command bound to k, in browse mode
// or not, or "": browse mode's commands first, as NVDA asks the browse mode
// document before its global commands.
func commandDocOf(k key, browse bool) string {
	docs, id := commandDocIndex(), gestureID(k)
	if browse {
		if d, ok := docs.browse[id]; ok {
			return d
		}
	} else if d, ok := docs.focus[id]; ok {
		return d
	}
	return docs.global[id]
}

// nvdaUndescribedKeys are the NVDA+ keys NVDA's scripts bind with no
// description, so missing from the tables above: globalCommands'
// script_test_navigatorDisplayModelText (kb(desktop)).
var nvdaUndescribedKeys = []string{"NVDA+control+f2"}

// nvdaBinds reports whether NVDA has a script for k, in browse mode or not:
// a command in the tables above, or one of nvdaUndescribedKeys. k is the key
// as its keyboard layout reads it (see layoutKey). An NVDA+ key it doesn't
// bind raises inputCore's NoInputGestureAction, and keyboardHandler passes
// it to Windows without the NVDA key, which it never passes on.
func nvdaBinds(k key, browse bool) bool {
	if commandDocOf(k, browse) != "" {
		return true
	}
	id := gestureID(k)
	for _, g := range nvdaUndescribedKeys {
		if gestureID(parseKey(g)) == id {
			return true
		}
	}
	return false
}

// gestureID is k as NVDA identifies a gesture: its modifiers in a fixed order,
// then NVDA's lower-case name for the key ("nvda+ctrl+f", "shift+numpad7",
// "nvda+downarrow"), so that Playwright's key names and NVDA's match. A
// symbol typed with Shift on a US keyboard is Shift and its unshifted key, as
// NVDA names it ("<" is "shift+,").
func gestureID(k key) string {
	base := strings.ToLower(k.base)
	numLock := k.numLock // numLock+numpadPlus
	if b := numLockGestureBase(k); b != "" {
		base, numLock = b, false // numLockNumpad8, numpadDecimal: no command's
	} else if b, ok := playwrightKeyNames[base]; ok {
		base = b
	}
	if strings.HasPrefix(base, "digit") && len(base) == 6 {
		base = base[5:]
	} else if strings.HasPrefix(base, "key") && len(base) == 4 {
		base = base[3:]
	}
	if b, ok := shiftedSymbols[base]; ok {
		base, k.shift = b, true
	}
	var parts []string
	for _, m := range []struct {
		on   bool
		name string
	}{{numLock, "numlock"}, {k.nvda, "nvda"}, {k.ctrl, "ctrl"}, {k.alt, "alt"}, {k.shift, "shift"}, {k.meta, "windows"}} {
		if m.on {
			parts = append(parts, m.name)
		}
	}
	return strings.Join(append(parts, base), "+")
}

// playwrightKeyNames are NVDA's names of keys Playwright names differently,
// both lower-cased (Numpad0 is numpadInsert with Num Lock off; with it on,
// numLockGestureBase names it numLockNumpad0).
var playwrightKeyNames = map[string]string{
	"arrowdown": "downarrow", "arrowup": "uparrow", "arrowleft": "leftarrow", "arrowright": "rightarrow",
	"numpadadd": "numpadplus", "numpadsubtract": "numpadminus", "numpaddecimal": "numpaddelete", "numpad0": "numpadinsert",
	"contextmenu": "applications", " ": "space", "equal": "=", "minus": "-", "comma": ",",
	"period": ".", "slash": "/", "semicolon": ";", "quote": "'", "backquote": "`",
	"bracketleft": "[", "bracketright": "]", "backslash": "\\",
}

// shiftedSymbols are the symbols typed with Shift on a US keyboard, by the
// key they're typed with.
var shiftedSymbols = map[string]string{
	"<": ",", ">": ".", "?": "/", ":": ";", "\"": "'", "~": "`", "{": "[", "}": "]", "|": "\\",
	"+": "=", "_": "-", "!": "1", "@": "2", "#": "3", "$": "4", "%": "5", "^": "6", "&": "7",
	"*": "8", "(": "9", ")": "0",
}

// unshiftedSymbols is shiftedSymbols the other way round: the symbol typed
// with Shift, by the key it is typed with.
var unshiftedSymbols = func() map[string]string {
	m := make(map[string]string, len(shiftedSymbols))
	for shifted, unshifted := range shiftedSymbols {
		m[unshifted] = shifted
	}
	return m
}()
