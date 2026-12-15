package session

import (
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

// VoiceOver's help and its general commands' menus, from Apple's general
// commands (https://support.apple.com/guide/voiceover/cpvokys01/mac):
//
//   - VO-K starts keyboard help, as NVDA's input help (NVDA+1) does for
//     NVDA: each key says its name and, for a VO key, the description of
//     the command bound to it (voCommandTable), without doing it; Escape
//     leaves it ("keyboard help off").
//   - VO-H opens the VoiceOver Help menu, VO-H-H (H again, VO held) its
//     Commands menu, the simulated commands by Apple's categories (Left /
//     Right change category); VO-Shift-F the Find Commands menu, the
//     VO-Command-letter find commands; VO-N the Notifications menu,
//     VoiceOver's recent live region and ariaNotify announcements, newest
//     first, Return reading one again.
//   - VO-Semicolon locks the VO modifier ("VO lock on"): every key is then
//     VO and that key, until VO-Semicolon again ("VO lock off").
//
// The menus are voMenus, as the rotor's: Up / Down move, typing filters,
// Return or Space runs the selected item (the command, as its key would),
// Escape or Fn-Tab closes. While a menu is open, keyboard help or the VO
// lock is on, keys go to VoiceOver, not the page or NVDA (NVDA+ keys stay
// NVDA's); they cut VoiceOver's speech off and drop a waiting hint as VO
// keys do. Apple lists the commands but not what VoiceOver says for them:
// the menus' names and contents, the key names and the toggles' words are
// low confidence (voWords), the commands' descriptions medium to low.

// voMenuKind is one of VoiceOver's help menus.
type voMenuKind string

const (
	voHelpMenu          voMenuKind = "help"
	voCommandsMenu      voMenuKind = "commands"
	voFindCommandsMenu  voMenuKind = "find"
	voNotificationsMenu voMenuKind = "notifications"
)

// voMenuNames name the help menus in a result.
var voMenuNames = map[voMenuKind]string{
	voHelpMenu:          "VoiceOver's Help menu",
	voCommandsMenu:      "VoiceOver's Commands menu",
	voFindCommandsMenu:  "VoiceOver's Find Commands menu",
	voNotificationsMenu: "VoiceOver's Notifications menu",
}

// voNotificationsKept is how many announcements the Notifications menu
// keeps (low confidence: Apple doesn't say).
const voNotificationsKept = 20

// voCommand is one of VoiceOver's commands as its Commands menu and
// keyboard help give it: the key as written, Apple's category and the
// description, worded as Apple's command tables word the command
// (navigation cpvokys04, interaction cpvokys07, finding cpvokys08, web
// vo27972, general cpvokys01). Apple doesn't print what keyboard help says,
// so the descriptions are of medium (Apple's own words) to low (shortened
// or reworded) confidence.
type voCommand struct {
	key, category, desc string
}

// voCommandTable is every VO command the simulation performs, by category,
// in the Commands menu's order. The find commands (VO-Command-letter) come
// from voFindKeys (voFindCommands). A key doing another command while
// VoiceOver interacts with a control (the VO arrows on a slider or in a text
// field, VO-Return there; vocontrol.go) is listed again under that command's
// category, as Apple's tables list it; keyboard help says its first.
var voCommandTable = slices.Concat([]voCommand{
	// General (cpvokys01).
	{"VO+K", "General", "Start keyboard help"},
	{"VO+H", "General", "Open the VoiceOver Help menu"},
	{"VO+H+H", "General", "Open the Commands menu"},
	{"VO+Shift+F", "General", "Open the Find Commands menu"},
	{"VO+N", "General", "Open the Notifications menu"},
	{"VO+Semicolon", "General", "Lock and unlock the VoiceOver modifier"},
	{"VO+Tab", "General", "Tell VoiceOver to ignore the next key or key combination you press"},
	{"VO+Shift+N", "General", "Read the VoiceOver hint for the current item"},
	{"VO+Shift+H", "General", "Read the help tag for the current item"},
	{"VO+Fn+F7", "General", "Read the current date and time"},
	{"VO+Shift+Fn+F3", "General", "Temporarily turn cursor tracking on or off"},
	{"VO+Q", "General", "Turn single-key Quick Nav on or off"},
	{"VO+Shift+Q", "General", "Turn arrow-key Quick Nav on or off"},
	{"VO+V", "General", "Open the Verbosity rotor"},
	// The general commands that change only what is on the screen
	// (vovisual.go): nothing audible.
	{"VO+Shift+Fn+F11", "General", "Turn the screen curtain on or off"},
	{"VO+Fn+Command+F11", "General", "Temporarily hide or show the VoiceOver cursor and the caption or braille panels"},
	{"VO+Fn+Command+F10", "General", "Hide or show the caption panel only"},
	{"VO+Shift+Fn+F10", "General", "Resize or move the caption panel"},
	{"VO+Fn+Command+F9", "General", "Hide or show the braille panel only"},
	{"VO+Shift+Fn+F9", "General", "Resize or move the braille panel"},
	{"VO+Fn+F10", "General", "Tile visuals"},
	{"VO+Clear", "General", "Turn the option to control VoiceOver with NumPad keys on or off (only if your keyboard has a Clear key)"},
	// The general commands that leave the browser (voOSKeys), not simulated.
	{"VO+Shift+K", "General", "Turn the option to control VoiceOver with Option keys on or off"},
	{"VO+Fn+F8", "General", "Open VoiceOver Utility"},
	{"VO+Fn+Command+F8", "General", "Open the VoiceOver Tutorial"},
	{"VO+?", "General", "Open the VoiceOver User Guide"},
	// Orientation (cpvokys03), in Apple's order (voorient.go). VO-A and
	// VO-Shift-W are under Navigation too.
	{"VO+Fn+F1", "Orientation", "Hear a summary of open apps"},
	{"VO+Fn+F1+F1", "Orientation", "Open the Application Chooser"},
	{"VO+Fn+F2", "Orientation", "Hear a summary of the current window"},
	{"VO+Fn+F2+F2", "Orientation", "Open the Window Chooser to access open windows and system dialogs"},
	{"VO+Fn+Command+F2", "Orientation", "Hear the dimensions of the current window and the section of the screen where it's located"},
	{"VO+Fn+Command+F2+F2", "Orientation", "Hear the position of the current window and whether anything overlaps it"},
	{"VO+Fn+F3", "Orientation", "Hear a description of the item in the VoiceOver cursor, including the item's current state, such as whether a checkbox is selected, or the percent value of a slider"},
	{"VO+Fn+Command+F3", "Orientation", "Hear the dimensions of the current item and the section of the screen where it's located"},
	{"VO+Fn+Command+F3+F3", "Orientation", "Hear the position of the current item and whether anything overlaps it"},
	{"VO+Fn+F4", "Orientation", "Hear a description of the item that has keyboard focus, including its current state, such as whether a checkbox is selected, or the percent value of a slider"},
	{"VO+Fn+F4+F4", "Orientation", "Hear details about the item that has keyboard focus"},
	{"VO+Fn+F5", "Orientation", "Hear a description of the item under the pointer, including the item's current state, such as whether a checkbox is selected, or the percent value of a slider"},
	{"VO+Fn+F5+F5", "Orientation", "Hear the location of the pointer as x and y coordinates on the screen, relative to the top-left corner of the screen"},
	{"VO+Fn+F5+F5+F5", "Orientation", "Hear the location of the pointer as x and y coordinates relative to the current window"},
	{"VO+Fn+F6", "Orientation", "Read the selected item"},
	{"VO+A", "Orientation", "Read the contents of the VoiceOver cursor"},
	{"VO+Shift+W", "Orientation", "Read the visible contents of the window, the Dock, or your desktop, depending on your location"},
	{"VO+Z", "Orientation", "Repeat the last spoken phrase"},
	{"VO+Shift+C", "Orientation", "Copy the last spoken phrase to the Clipboard (also called the Pasteboard)"},
	{"VO+Shift+Z", "Orientation", "Save the last spoken phrase and the crash log to a file on the desktop for troubleshooting"},
	// Navigation (cpvokys04).
	{"VO+ArrowRight", "Navigation", "Move to next item"},
	{"VO+ArrowLeft", "Navigation", "Move to previous item"},
	{"VO+ArrowUp", "Navigation", "Move the VoiceOver cursor up"},
	{"VO+ArrowDown", "Navigation", "Move the VoiceOver cursor down"},
	{"VO+Shift+ArrowRight", "Navigation", "Move to next item without interacting with groups"},
	{"VO+Shift+ArrowLeft", "Navigation", "Move to previous item without interacting with groups"},
	{"VO+Shift+ArrowDown", "Navigation", "Start interacting with an item"},
	{"VO+Shift+ArrowUp", "Navigation", "Stop interacting with an item"},
	{"VO+Home", "Navigation", "Move to the top of the area, scrolling if necessary"},
	{"VO+End", "Navigation", "Move to the bottom of the area, scrolling if necessary"},
	{"VO+Shift+Home", "Navigation", "Move to the top of the visible area"},
	{"VO+Shift+End", "Navigation", "Move to the bottom of the visible area"},
	{"VO+Command+Home", "Navigation", "Move to the top of a window"},
	{"VO+Command+End", "Navigation", "Move to the lower-right corner of a window"},
	{"VO+J", "Navigation", "Jump to a linked item"},
	{"VO+Shift+Fn+F4", "Navigation", "Move the VoiceOver cursor to the keyboard focus"},
	{"VO+Fn+Command+F4", "Navigation", "Move the keyboard focus to the VoiceOver cursor"},
	{"VO+Shift+Fn+F5", "Navigation", "Move the VoiceOver cursor to the mouse pointer"},
	{"VO+Fn+Command+F5", "Navigation", "Move the mouse pointer to the VoiceOver cursor"},
	{"VO+U", "Navigation", "Open the rotor"},
	{"VO+Command+ArrowRight", "Navigation", "Move to the next rotor setting"},
	{"VO+Command+ArrowLeft", "Navigation", "Move to the previous rotor setting"},
	{"VO+Command+ArrowDown", "Navigation", "Move to the next item of the rotor setting"},
	{"VO+Command+ArrowUp", "Navigation", "Move to the previous item of the rotor setting"},
	{"VO+I", "Navigation", "Open the Item Chooser"},
	{"VO+A", "Navigation", "Read from the VoiceOver cursor to the end"},
	{"VO+L", "Navigation", "Read the current line"},
	{"VO+P", "Navigation", "Read the current paragraph"},
	{"VO+S", "Navigation", "Read the current sentence"},
	{"VO+W", "Navigation", "Read the current word"},
	{"VO+C", "Navigation", "Read the current character"},
	{"VO+T", "Navigation", "Speak text attributes"},
	{"VO+Shift+PageDown", "Navigation", "Read the next paragraph"},
	{"VO+Shift+PageUp", "Navigation", "Read the previous paragraph"},
	{"VO+Shift+A", "Navigation", "Select all text in the VoiceOver cursor"},
	{"VO+Shift+W", "Navigation", "Read the visible contents of the window"},
	{"VO+R", "Navigation", "Read the row header"},
	{"VO+Shift+T", "Navigation", "Read the row and column numbers"},
	{"VO+Command+Y", "Navigation", "Move to the next column"},
	{"VO+Command+Shift+Y", "Navigation", "Move to the previous column"},
	{"VO+|", "Navigation", "Jump to the sort button in a column header"},
	// The window to the front (voorient.go), and the navigation commands that
	// leave the browser (voOSKeys), not simulated.
	{"VO+Shift+Fn+F2", "Navigation", "Move the window containing the VoiceOver cursor to the front, making it the active window"},
	{"VO+D", "Navigation", "Move to the Dock"},
	{"VO+Shift+D", "Navigation", "Move to the desktop"},
	{"VO+M", "Navigation", "Move to the menu bar"},
	{"VO+M+M", "Navigation", "Move to the status menus in the menu bar"},
	{"VO+O", "Navigation", "Open or close Notification Center"},
	{"VO+Shift+O", "Navigation", "Open or close Control Center"},
	{"VO+Shift+J", "Navigation", "Jump from the current location to any displayed input method or auto correction panel, and then jump back to the original location"},
	{"VO+Command+Backslash", "Navigation", "Jump back to a parent folder"},
	// Hot spots and window spots (cpvokys04, vohotspot.go); the number keys'
	// commands follow (voHotSpotCommands).
	{"VO+Shift+X", "Navigation", "Open the Hot Spot Chooser"},
	{"VO+}", "Navigation", "Move to the next hot spot"},
	{"VO+{", "Navigation", "Move to the previous hot spot"},
	{"VO+]", "Navigation", "Move to the next window spot (automatically created spots and spots you created)"},
	{"VO+[", "Navigation", "Move to the previous window spot (automatically created spots and spots you created)"},
}, voHotSpotCommands(), []voCommand{
	// Interaction (cpvokys07).
	{"VO+Space", "Interaction", "Perform the default action for the item"},
	{"VO+Shift+Space", "Interaction", "Click the mouse"},
	{"VO+Command+Shift+Space", "Interaction", "Perform a sticky mouse down or mouse up"},
	{"VO+Return", "Interaction", "Select a menu or list item"},
	// Multiple selection (cpvokys07, vo2735; vomultiselect.go).
	{"VO+Command+Return", "Interaction", "Start multiple selection in a list or table, and select each item"},
	{"VO+Command+F4", "Interaction", "Deselect all items except the one in the VoiceOver cursor"},
	{"VO+Backslash", "Interaction", "Open or close a disclosure triangle"},
	{"VO+Command+Space", "Interaction", "Open the Actions menu"},
	{"VO+Command+Slash", "Interaction", "Read additional content, when available"},
	{"VO+Slash", "Interaction", "Create a custom label"}, // volabel.go
	{"VO+Shift+L", "Interaction", "Describe an image or photo"},
	{"VO+Shift+M", "Interaction", "Open a shortcut menu"},
	{"VO+Shift+Escape", "Interaction", "Jump to the top level of an app"},
	{"VO+Shift+S", "Interaction", "Interact with scroll bars"}, // voscroll.go
	// Interacting with a slider, stepper or splitter (mchlp2700): the VO
	// arrows "increase or decrease the setting".
	{"VO+ArrowUp", "Interaction", "Increase the setting of a slider or stepper"},
	{"VO+ArrowRight", "Interaction", "Increase the setting of a slider or stepper"},
	{"VO+ArrowDown", "Interaction", "Decrease the setting of a slider or stepper"},
	{"VO+ArrowLeft", "Interaction", "Decrease the setting of a slider or stepper"},
	// Text (cpvokys06), in a text field VoiceOver interacts with (VO-L to
	// VO-C also in a focused one, at the caret: vocontrol.go).
	{"VO+L", "Text", "Read the line in the VoiceOver cursor"},
	{"VO+P", "Text", "Read the paragraph in the VoiceOver cursor"},
	{"VO+S", "Text", "Read the sentence in the VoiceOver cursor"},
	{"VO+W", "Text", "Read the word in the VoiceOver cursor"},
	{"VO+C", "Text", "Read the character in the VoiceOver cursor"},
	{"VO+ArrowRight", "Text", "Read the next word"},
	{"VO+ArrowLeft", "Text", "Read the previous word"},
	{"VO+ArrowDown", "Text", "Read the next line"},
	{"VO+ArrowUp", "Text", "Read the previous line"},
	{"VO+Shift+Home", "Text", "Move to the first visible word"},
	{"VO+Shift+End", "Text", "Move to the last visible word"},
	{"VO+Home", "Text", "Move to the beginning of text, scrolling if necessary"},
	{"VO+End", "Text", "Move to the end of text, scrolling if necessary"},
	{"VO+Return", "Text", "Start and stop text selection in a text field"},
	{"VO+Fn+F3", "Text", "Read the current word and character in the VoiceOver cursor"},
	// Finding (cpvokys08); the VO-Command-letter ones follow.
	{"VO+F", "Find", "Find text"},
	{"VO+G", "Find", "Find the next searched text"},
	{"VO+Shift+G", "Find", "Find the previous searched text"},
	// Web (vo27972).
	{"VO+B", "Web", "Read from the beginning of the webpage to the current location"},
	{"VO+Shift+I", "Web", "Hear webpage statistics"},
	{"VO+Shift+U", "Web", "Read the link address"},
	{"VO+Command+N", "Web", "Move to the next auto web spot"},
	{"VO+Command+Shift+N", "Web", "Move to the previous auto web spot"},
	{"VO+Command+F", "Web", "Move to the next frame"},
	{"VO+Command+Shift+F", "Web", "Move to the previous frame"},
	{"VO+Command+]", "Web", "Move to the next web spot"},
	{"VO+Command+[", "Web", "Move to the previous web spot"},
	{"VO+Command+Shift+}", "Web", "Create a web spot"},
	{"VO+Command+Shift+{", "Web", "Remove a web spot"},
	{"VO+Command+=", "Web", "Turn table item grouping on or off"},
	{"VO+Command+PageDown", "Web", "Read the next sentence"},
	{"VO+Command+PageUp", "Web", "Read the previous sentence"},
	// No key: Apple binds none (vo27972); the Commands menu runs it
	// (voweb.go's voToggleWebRegion).
	{"", "Web", voToggleRegionDesc},
})

// voHotSpotCommands are the hot spot number keys' commands (cpvokys04,
// vohotspot.go), for each number 1 to 9 then 0, in Apple's words with the
// number.
func voHotSpotCommands() []voCommand {
	var out []voCommand
	for _, d := range voHotSpotNumbers {
		n := fmt.Sprint(d)
		out = append(out,
			voCommand{"VO+Shift+" + n, "Navigation", "Set or remove hot spot " + n},
			voCommand{"VO+" + n, "Navigation", "Jump to hot spot " + n},
			voCommand{"VO+Command+" + n, "Navigation", "Hear a description of hot spot " + n},
			voCommand{"VO+Command+Shift+" + n, "Navigation", "Toggle watching hot spot " + n + " for changes"})
	}
	return out
}

// voCommandCategories are the Commands menu's categories, in order.
var voCommandCategories = []string{"General", "Orientation", "Navigation", "Interaction", "Text", "Find", "Web"}

// voFindLetters are the find commands' letters, in the order the Find
// Commands menu lists them (alphabetical; Apple's order isn't known).
const voFindLetters = "bcdeghijklmopqstuvwx"

// voFindCommands are the find commands (voFindKeys), next then previous for
// each letter, as Apple words them ("Find the next heading").
func voFindCommands() []voCommand {
	var out []voCommand
	for _, r := range voFindLetters {
		f, ok := voFindKeys[string(r)]
		if !ok {
			continue
		}
		what := f.what
		if what == "colour change" {
			what = "color change" // Apple's wording
		}
		up := strings.ToUpper(string(r))
		out = append(out,
			voCommand{"VO+Command+" + up, "Find", "Find the next " + what},
			voCommand{"VO+Command+Shift+" + up, "Find", "Find the previous " + what})
	}
	return out
}

// voQuickNavCategory is the Commands menu's category for Quick Nav's own
// commands, there while Quick Nav is on (Apple's Use Quick Nav, vo27943:
// "When Quick Nav is on, the Quick Nav arrow-key and single-key commands are
// included in the Commands menu"). Apple prints neither the category's name
// nor where it goes: low confidence.
const voQuickNavCategory = "Quick Nav"

// voQuickNavArrowCommands are arrow-key Quick Nav's commands (voArrowKey),
// keys written as voiceOverKey takes them (two arrows together: arrowChord).
// Apple's words (vo27943) where it gives them, medium confidence; Shift
// with Left / Right, Up / Down and the Left+Right toggle in the words of the
// VO commands they are, low confidence.
var voQuickNavArrowCommands = []voCommand{
	{"ArrowRight", voQuickNavCategory, "Move around the screen"},
	{"ArrowLeft", voQuickNavCategory, "Move around the screen"},
	{"Shift+ArrowRight", voQuickNavCategory, "Move to next item without interacting with groups"},
	{"Shift+ArrowLeft", voQuickNavCategory, "Move to previous item without interacting with groups"},
	{"ArrowDown+ArrowUp", voQuickNavCategory, "Perform the default action on the item in the VoiceOver cursor"},
	{"ArrowRight+ArrowDown", voQuickNavCategory, "Start interacting with an item"},
	{"ArrowLeft+ArrowDown", voQuickNavCategory, "Stop interacting with an item"},
	{"ArrowLeft+ArrowUp", voQuickNavCategory, "Go to the previous category"},
	{"ArrowRight+ArrowUp", voQuickNavCategory, "Go to the next category"},
	{"ArrowDown", voQuickNavCategory, "Navigate items in the current category"},
	{"ArrowUp", voQuickNavCategory, "Navigate items in the current category"},
	{"ArrowLeft+ArrowRight", voQuickNavCategory, "Turn arrow-key Quick Nav on or off"},
}

// voSingleKeyCommands are single-key Quick Nav's commands (voSingleKey),
// next then previous (Shift) for each letter, alphabetical, its own
// (voSingleKeys) or the find command's (voFindKeys), then the heading levels
// 1-6 (Shift: ! @ # $ % ^), worded as the find commands are ("Find the next
// heading"); low confidence, Apple words none of them.
func voSingleKeyCommands() []voCommand {
	var out []voCommand
	add := func(k, what string) {
		out = append(out,
			voCommand{k, voQuickNavCategory, "Find the next " + what},
			voCommand{"Shift+" + k, voQuickNavCategory, "Find the previous " + what})
	}
	for r := 'a'; r <= 'z'; r++ {
		name := string(r)
		if def, ok := voSingleKeys[name]; ok {
			add(name, def.what)
		} else if f, ok := voFindKeys[name]; ok {
			what := f.what
			if what == "colour change" {
				what = "color change" // Apple's wording
			}
			add(name, what)
		}
	}
	for l := 1; l <= 6; l++ {
		add(fmt.Sprint(l), fmt.Sprintf("heading level %d", l))
	}
	return out
}

// voQuickNavCommands are the Quick Nav commands the Commands menu lists:
// arrow-key Quick Nav's while arrows is on, single-key Quick Nav's while
// single is, none with both off.
func voQuickNavCommands(arrows, single bool) []voCommand {
	var out []voCommand
	if arrows {
		out = append(out, voQuickNavArrowCommands...)
	}
	if single {
		out = append(out, voSingleKeyCommands()...)
	}
	return out
}

// voQuickNavID names Quick Nav key k for looking up its command: an arrow
// or a character, lower case, with Shift ("!" being Shift-1).
func voQuickNavID(k key) string {
	base, shift := strings.ToLower(k.base), k.shift
	if i := strings.Index("!@#$%^", base); i >= 0 {
		base, shift = string(rune('1'+i)), true
	}
	return fmt.Sprintf("%s/%v", base, shift)
}

// voQuickNavDoc is the description of the Quick Nav command key k (chord its
// two arrows, if any) does now, as keyboard help says it, or "" for none:
// an arrow's while arrow-key Quick Nav is on, a character's while single-key
// Quick Nav is, outside a text field.
func voQuickNavDoc(a *announcer, k key, chord string) string {
	if a.vo == nil || k.vo || k.nvda {
		return ""
	}
	arrows := a.vo.arrows && (chord != "" || voQuickNavArrow(k))
	single := a.vo.single && chord == "" && k.isChar() && !k.cmd && !k.fn && !inTextField(a)
	for _, c := range voQuickNavCommands(arrows, single) {
		if cc := arrowChord(c.key); chord != "" || cc != "" {
			if cc == chord {
				return c.desc
			}
		} else if voQuickNavID(parseKey(c.key)) == voQuickNavID(k) {
			return c.desc
		}
	}
	return ""
}

// voAllCommands is the Commands menu's list: voCommandTable with the find
// commands after VO-Shift-G.
func voAllCommands() []voCommand {
	return append(append([]voCommand{}, voCommandTable...), voFindCommands()...)
}

// voCommandDoc is the description of the command bound to VO key k, as
// keyboard help says it, or "" for a key with none.
func voCommandDoc(k key) string {
	if !k.vo || k.nvda {
		return ""
	}
	want := voCommandID(k)
	for _, c := range voAllCommands() {
		if _, double := voDoubleOf(c.key); !double && voCommandID(parseKey(c.key)) == want {
			return c.desc
		}
	}
	return ""
}

// voDoubleOf is the repeated last key of s when s is a key pressed twice,
// written as Apple writes it with its last key again ("VO+Fn+F2+F2" for
// VO-Fn-F2-F2), and reports whether it is.
func voDoubleOf(s string) (string, bool) {
	parts := splitKeyParts(strings.ReplaceAll(s, " ", ""))
	n := len(parts)
	if n < 3 || parts[n-1] == "" || !strings.EqualFold(parts[n-1], parts[n-2]) {
		return "", false
	}
	return parts[n-1], true
}

// voPresses is how many times key s presses its last key: 2 for
// "VO+Fn+F5+F5", 3 for "VO+Fn+F5+F5+F5" (VO-Fn-F5-F5-F5), 1 otherwise.
func voPresses(s string) int {
	last, ok := voDoubleOf(s)
	if !ok {
		return 1
	}
	parts := splitKeyParts(strings.ReplaceAll(s, " ", ""))
	n := 0
	for i := len(parts) - 1; i > 0 && strings.EqualFold(parts[i], last); i-- {
		n++
	}
	return n
}

// voPressedName is name, VoiceOver's name for the key s writes pressed
// several times, with its last key's name repeated as often as it is written
// again ("Control-Option-Fn-F5-F5"), as s writes it.
func voPressedName(name, s string) string {
	if last, ok := voDoubleOf(s); ok {
		for i := 1; i < voPresses(s); i++ {
			name += "-" + voKeyName(key{base: last})
		}
	}
	return name
}

// voDoubleCommand is the command of the table bound to key s pressed twice
// (VO-H-H, VO-Fn-F2-F2, VO-M-M; voDoubleOf), however s writes the key, and
// reports whether s is one.
func voDoubleCommand(s string) (voCommand, bool) {
	if _, ok := voDoubleOf(s); !ok {
		return voCommand{}, false
	}
	want := voCommandID(parseKey(s))
	for _, c := range voCommandTable {
		if _, double := voDoubleOf(c.key); double && voCommandID(parseKey(c.key)) == want && voPresses(c.key) == voPresses(s) {
			return c, true
		}
	}
	return voCommand{}, false
}

// voCommandID names VO key k for looking up its command: voGestureID, with
// the ways of writing a key made one (Enter is Return, "/" Slash, a
// bracket by its character, Fn with an arrow the key it stands for:
// voFnArrow).
func voCommandID(k key) string {
	k = voFnArrow(k)
	if b := voBracket(k); b != "" {
		k.base, k.shift = b, b == "}" || b == "{"
	}
	if d, shift, ok := voHotSpotDigit(k); ok {
		k.base, k.shift = fmt.Sprint(d), shift
	}
	switch k.base {
	case "Enter":
		k.base = "Return"
	case "/":
		k.base = "Slash"
	case `\`:
		k.base = "Backslash"
	case "?", "QuestionMark":
		k.base, k.shift = "Slash", true // Question Mark is Shift-Slash
	case "Semicolon":
		k.base = ";"
	case "Equal":
		k.base = "="
	case "NumLock":
		k.base = "Clear" // a Mac keypad's Clear key, by its code
	}
	return voGestureID(k)
}

// voKeyNames are the names of keys as VoiceOver's keyboard help says them,
// in Apple's way of writing keys ("Control-Option-Shift-Down Arrow", as in
// its hints); low confidence.
var voKeyNames = map[string]string{
	"ArrowRight": "Right Arrow", "ArrowLeft": "Left Arrow", "ArrowUp": "Up Arrow", "ArrowDown": "Down Arrow",
	"Enter": "Return", "Return": "Return", "Escape": "Escape", "Space": "Space", "Tab": "Tab",
	"Backspace": "Delete", "Delete": "Forward Delete", "Home": "Home", "End": "End",
	"PageUp": "Page Up", "PageDown": "Page Down", "Slash": "Slash", "/": "Slash",
	"Backslash": "Backslash", `\`: "Backslash", ";": "Semicolon", "Semicolon": "Semicolon",
	"[": "Left Bracket", "]": "Right Bracket", "BracketLeft": "Left Bracket", "BracketRight": "Right Bracket",
	"{": "Left Brace", "}": "Right Brace", "|": "Vertical Line", ",": "Comma", ".": "Period",
	"'": "Apostrophe", "-": "Hyphen", "=": "Equals", "Equal": "Equals", "`": "Grave Accent",
	"?": "Question Mark",
}

// voKeyName is k's name as VoiceOver's keyboard help says it: its
// modifiers, VO being Control-Option, then the key, joined by hyphens.
func voKeyName(k key) string {
	var parts []string
	if k.vo || k.ctrl {
		parts = append(parts, "Control")
	}
	if k.vo || k.alt {
		parts = append(parts, "Option")
	}
	if k.shift {
		parts = append(parts, "Shift")
	}
	if k.cmd || k.meta {
		parts = append(parts, "Command")
	}
	if k.fn {
		parts = append(parts, "Fn")
	}
	name, ok := voKeyNames[k.base]
	switch {
	case ok:
	case utf8.RuneCountInString(k.base) == 1:
		name = strings.ToUpper(k.base)
	case strings.HasPrefix(k.base, "Key") && len(k.base) == 4:
		name = k.base[3:]
	case strings.HasPrefix(k.base, "Digit") && len(k.base) == 6:
		name = k.base[5:]
	default:
		name = k.base
	}
	return strings.Join(append(parts, name), "-")
}

// voKeyHelpKey is key k (as written, raw; chord its two arrows, if any)
// while keyboard help is on: VoiceOver says its name, and a VO key's
// command (the VO lock making any key one), doing nothing else. Escape
// leaves keyboard help.
func voKeyHelpKey(a *announcer, k key, raw, chord string) (bool, *string, error) {
	handled := func(msg string) (bool, *string, error) { return true, &msg, nil }
	if k.plain() && !k.cmd && !k.fn && k.base == "Escape" && chord == "" {
		a.vo.keyHelp = false
		sayVOOwn(a, voWords["keyHelpOff"])
		return handled("VoiceOver left keyboard help: keys do what they do again. Escape didn't reach the page or NVDA.")
	}
	if a.vo.locked && !k.vo && chord == "" {
		k.vo = true // the VO lock
	}
	if chord != "" {
		sayVOOwn(a, voChordName(raw))
		// Two arrows together while arrow-key Quick Nav is on: its command.
		if doc := voQuickNavDoc(a, k, chord); doc != "" {
			sayVOOwn(a, doc)
			return handled(fmt.Sprintf("VoiceOver's keyboard help described these keys (%s) instead of doing it: nothing happened, and they reached neither the page nor NVDA (Escape leaves keyboard help).", doc))
		}
		return handled("VoiceOver's keyboard help said the keys' names instead of doing anything: nothing happened, and they reached neither the page nor NVDA (Escape leaves keyboard help).")
	}
	// Fn with an arrow is named as written, as Apple writes it
	// ("Control-Option-Fn-Left Arrow"), and described as the key it stands
	// for (VO-Fn-Left Arrow as VO-Home: voCommandID). A Quick Nav key, while
	// Quick Nav is on, is described as its command.
	name := voKeyName(k)
	doc := voCommandDoc(k)
	if doc == "" {
		doc = voQuickNavDoc(a, k, "")
	}
	if c, ok := voDoubleCommand(raw); ok {
		// Written pressed twice (VO+H+H, VO+Fn+F2+F2): that command.
		doc = c.desc
		name = voPressedName(name, raw)
	}
	sayVOOwn(a, name)
	if doc != "" {
		sayVOOwn(a, doc)
		return handled(fmt.Sprintf("VoiceOver's keyboard help described this key (%s) instead of doing it: nothing happened, and it reached neither the page nor NVDA (Escape leaves keyboard help).", doc))
	}
	return handled("VoiceOver's keyboard help said the key's name instead of doing anything (VoiceOver has no command for it here): nothing happened, and it reached neither the page nor NVDA (Escape leaves keyboard help).")
}

// voDoubleH reports whether key s is VO-H-H written as one key ("VO+H+H").
func voDoubleH(s string) bool {
	return strings.EqualFold(strings.ReplaceAll(s, " ", ""), "VO+H+H")
}

// voSayMenu says items from menu m: VoiceOver's own wording in its help
// menus, the page's text in the Notifications menu and the others.
func voSayMenu(a *announcer, m *voMenu, items ...string) {
	if m.kind == voHelpMenu || m.kind == voCommandsMenu || m.kind == voFindCommandsMenu {
		sayVOOwn(a, items...)
		return
	}
	sayVO(a, items...)
}

// voOpenMenu opens help menu m (kind, lists) named name, saying its name
// and the selected item, and reports what it is and how to use it.
func voOpenMenu(a *announcer, kind voMenuKind, name string, lists []voList, about string) (bool, *string, error) {
	m := &voMenu{kind: kind, url: a.page.URL(), lists: lists}
	a.vo.menu = m
	voFilter(m)
	if kind == voNotificationsMenu {
		sayVOOwn(a, name)
		sayVO(a, voSelected(m))
	} else {
		voSayMenu(a, m, name, voSelected(m))
	}
	msg := fmt.Sprintf("VoiceOver opened %s (%s): %s ArrowUp / ArrowDown move through it, typing filters it, Return or Space runs the selected item, Escape closes. Keys go to it, not the page or NVDA.", strings.TrimPrefix(voMenuNames[kind], "VoiceOver's "), voCount(m), about)
	return true, &msg, nil
}

// voCommandItem is command c as a menu item: its description, then its key
// as VoiceOver names it; a command with no key (Toggle announcements for web
// region) by its description alone.
func voCommandItem(c voCommand) voItem {
	if c.key == "" {
		return voItem{text: c.desc, name: c.desc}
	}
	name := voKeyName(parseKey(c.key))
	name = voPressedName(name, c.key) // pressed twice: "Control-Option-H-H"
	if arrowChord(c.key) != "" {
		name = voChordName(c.key) // two arrows together: "Down Arrow-Up Arrow"
	}
	return voItem{text: c.desc + ", " + name, name: c.desc, key: c.key}
}

// voChordName is keys pressed together, written "ArrowDown+ArrowUp", as
// VoiceOver names them: each key's name, joined by hyphens, as Apple writes
// Quick Nav's ("Left Arrow-Up Arrow").
func voChordName(s string) string {
	var names []string
	for _, p := range strings.Split(s, "+") {
		names = append(names, voKeyName(key{base: p}))
	}
	return strings.Join(names, "-")
}

// voOpenHelp opens the VoiceOver Help menu (VO-H): its Commands menu and
// keyboard help (low confidence: VoiceOver's has more, not simulated).
func voOpenHelp(a *announcer) (bool, *string, error) {
	items := []voItem{{text: "Commands", name: "Commands", key: "VO+H+H"}, {text: "Keyboard Help", name: "Keyboard Help", key: "VO+K"}}
	return voOpenMenu(a, voHelpMenu, voWords["helpMenu"], []voList{{name: voWords["helpMenu"], items: items}},
		"Commands opens the Commands menu (as VO+H again does), Keyboard Help starts keyboard help.")
}

// voCommandsCategories are the Commands menu's categories as it opens:
// voCommandCategories, with Quick Nav after General while arrow-key or
// single-key Quick Nav is on.
func voCommandsCategories(arrows, single bool) []string {
	if !arrows && !single {
		return voCommandCategories
	}
	return slices.Insert(slices.Clone(voCommandCategories), 1, voQuickNavCategory)
}

// voOpenCommands opens the Commands menu (VO-H-H): the simulated commands,
// one list for each of Apple's categories, and Quick Nav's commands while it
// is on (voQuickNavCommands).
func voOpenCommands(a *announcer) (bool, *string, error) {
	var lists []voList
	arrows, single := a.vo != nil && a.vo.arrows, a.vo != nil && a.vo.single
	all := append(voAllCommands(), voQuickNavCommands(arrows, single)...)
	cats := voCommandsCategories(arrows, single)
	for _, cat := range cats {
		l := voList{name: cat}
		for _, c := range all {
			if c.category == cat {
				l.items = append(l.items, voCommandItem(c))
			}
		}
		lists = append(lists, l)
	}
	return voOpenMenu(a, voCommandsMenu, voWords["commandsMenu"], lists,
		"its categories are "+strings.Join(cats, ", ")+" (ArrowLeft / ArrowRight change category, saying it);")
}

// voOpenFindCommands opens the Find Commands menu (VO-Shift-F): the
// VO-Command-letter find commands.
func voOpenFindCommands(a *announcer) (bool, *string, error) {
	var items []voItem
	for _, c := range voFindCommands() {
		items = append(items, voCommandItem(c))
	}
	return voOpenMenu(a, voFindCommandsMenu, voWords["findCommandsMenu"], []voList{{name: voWords["findCommandsMenu"], items: items}},
		"Return finds from the VoiceOver cursor as the command's VO+Command+letter key does.")
}

// voOpenNotifications opens the Notifications menu (VO-N): the banners of
// web notifications still on the screen ("The VoiceOver Notifications menu
// lists notifications that are currently displayed on the screen"), then
// VoiceOver's recent announcements, each newest first.
func voOpenNotifications(a *announcer) (bool, *string, error) {
	var items []voItem
	for _, t := range voShownBanners(a, time.Now()) {
		items = append(items, voItem{text: t, name: t})
	}
	for i := len(a.vo.notifications) - 1; i >= 0; i-- {
		t := a.vo.notifications[i]
		items = append(items, voItem{text: t, name: t})
	}
	return voOpenMenu(a, voNotificationsMenu, voWords["notificationsMenu"], []voList{{name: voWords["notificationsMenu"], items: items}},
		"the web notifications' banners still shown, then VoiceOver's recent live region and ariaNotify announcements, newest first (the menu's contents are low confidence); Return reads one again.")
}

// voBanner is a web notification's banner, as VoiceOver's Notifications
// menu lists it (its text), until it goes away.
type voBanner struct {
	text  string
	until time.Time
}

// voRecordBanner keeps text, a web notification's banner shown now, for
// VoiceOver's Notifications menu while it is shown (bannerWords.shown),
// VoiceOver on or not: the banner is on the screen either way.
func voRecordBanner(a *announcer, text string) {
	if text == "" {
		return
	}
	if a.vo == nil {
		a.vo = &voState{}
	}
	now := time.Now()
	voShownBanners(a, now) // the banners gone are forgotten
	a.vo.banners = append(a.vo.banners, voBanner{text: text, until: now.Add(bannerWords.shown)})
}

// voShownBanners are the texts of the banners still shown at now, newest
// first; those gone are forgotten.
func voShownBanners(a *announcer, now time.Time) []string {
	if a.vo == nil {
		return nil
	}
	a.vo.banners = slices.DeleteFunc(a.vo.banners, func(b voBanner) bool { return !now.Before(b.until) })
	var texts []string
	for i := len(a.vo.banners) - 1; i >= 0; i-- {
		texts = append(texts, a.vo.banners[i].text)
	}
	return texts
}

// voRunMenuItem runs help menu m's selected item, the menu closed: its
// command, as its key would, or, in the Notifications menu, the
// announcement read again.
func voRunMenuItem(a *announcer, m *voMenu, what string) (string, error) {
	it := m.lists[m.list].items[m.shown[m.sel]]
	if m.kind == voNotificationsMenu {
		sayVO(a, it.text)
		return what + " closed and VoiceOver read the notification again.", nil
	}
	if it.key == "" && it.name == voToggleRegionDesc {
		return fmt.Sprintf("%s closed and VoiceOver ran %s (it has no key): %s", what, it.name, voToggleWebRegion(a)), nil
	}
	var msg *string
	var err error
	if voDoubleH(it.key) {
		_, msg, err = voOpenCommands(a)
	} else if !parseKey(it.key).vo {
		_, msg, err = voRunQuickNav(a, it.key) // a Quick Nav command
	} else if _, ok := voDoubleOf(it.key); ok {
		_, msg, err = voKeyAgain(a, parseKey(it.key), voPresses(it.key)) // its last press
	} else {
		_, msg, err = voKey(a, parseKey(it.key))
	}
	if err != nil || msg == nil {
		return "", err
	}
	return fmt.Sprintf("%s closed and VoiceOver ran %s (%s): %s", what, it.key, it.name, *msg), nil
}

// voRunQuickNav runs Quick Nav command s (a key of voQuickNavCommands) from
// the Commands menu, as the key does with Quick Nav on; a letter runs in a
// text field too, the menu having had the keys.
func voRunQuickNav(a *announcer, s string) (bool, *string, error) {
	k, chord := parseKey(s), arrowChord(s)
	if chord == "" && k.isChar() {
		return voQuickNavRun(a, func() (bool, *string, error) { return voSingleKey(a, k) })
	}
	return voQuickNavChecked(a, k, chord)
}

// voRecordNotification keeps text, an announcement VoiceOver speaks (a live
// region's, an ariaNotify call's), for its Notifications menu, while
// VoiceOver is on.
func voRecordNotification(a *announcer, text string) {
	if text == "" || !voiceOverOn(a) {
		return
	}
	if a.vo == nil {
		a.vo = &voState{}
	}
	a.vo.notifications = append(a.vo.notifications, text)
	if n := len(a.vo.notifications); n > voNotificationsKept {
		a.vo.notifications = a.vo.notifications[n-voNotificationsKept:]
	}
}
