package preset

import (
	"fmt"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
)

// VoiceOver's commands and its User command set, from Apple's "Customize key
// commands and trackpad gestures" (https://support.apple.com/guide/voiceover/vo14096/mac):
// VoiceOver Utility > Commands > "Command set" is either Built-in ("Use the
// default VoiceOver commands") or User ("Use your custom VoiceOver
// commands"), and its Command Assignments browser gives a command one or
// more inputs of four kinds: "Listen for key" (a VO key combination),
// "Option Key" (an Option-key command), "Quick Nav" (one or more keys for
// Quick Nav) and "Trackpad" (a modifier plus a gesture; the standard
// gestures can't be changed). Apple's Quick Nav page (vo27943) adds that you
// can "view and change the default single-key assignments, and add your
// own". The session simulates them (session/vocommands.go); NVDA hears none
// of it, its own gestures being NVDASettings.Gestures.

// VoiceOverCommand is one of VoiceOver's commands as its Commands menu and
// keyboard help give it: Key as written ("VO+Shift+K", "" for a command with
// no key), Apple's Category and the description, Desc, worded as Apple's
// command tables word the command (navigation cpvokys04, interaction
// cpvokys07, finding cpvokys08, web vo27972, general cpvokys01). Apple
// doesn't print what keyboard help says, so the descriptions are of medium
// (Apple's own words) to low (shortened or reworded) confidence.
type VoiceOverCommand struct {
	Key, Category, Desc string
}

// VoiceOverToggleRegionCommand is the Web command Apple binds no key to
// (vo27972), which the Commands menu runs, and a User command set can give
// a key.
const VoiceOverToggleRegionCommand = "Toggle announcements for web region"

// VoiceOverToggleWebNavigationCommand is the Web command that switches
// "Navigate webpages by" between DOM order and grouping items (Apple,
// vo2711: press "VO-H-H to display the Commands menu", type "dom", choose
// "Toggle Web Navigation DOM or Group"). Apple binds no key to it (vo28035:
// you "can assign" it to a trackpad gesture); the Commands menu runs it,
// and a User command set can give it a key, an Option key, a Quick Nav key
// or a gesture.
const VoiceOverToggleWebNavigationCommand = "Toggle Web Navigation DOM or Group"

// VoiceOverDropMarkedItemCommand is the Interaction command Apple binds no
// key to ("Drag and drop items", vo14056): given one in a User command set,
// it asks for a hot spot's number key, drops the item VO-Comma marked on
// that hot spot and returns the cursor to where it was. The Commands menu
// runs it too.
const VoiceOverDropMarkedItemCommand = "Drop Marked Item"

// VoiceOverMoveToNextSectionCommand and VoiceOverMoveToPreviousSectionCommand
// are the Navigation commands Apple binds no key to (vo35709, "Navigate
// webpages by landmarks": "You can map the Move to Next Section and Move to
// Previous Section commands to VoiceOver keys or gestures to move between
// window spots and landmarks more easily"): a User command set gives them a
// key, an Option key, a Quick Nav key or a gesture, and the Commands menu
// runs them. They move the VoiceOver cursor to the next / previous of the
// window spots (VO-] / VO-[) and landmarks, in the page's order
// (session/vosection.go).
const (
	VoiceOverMoveToNextSectionCommand     = "Move to Next Section"
	VoiceOverMoveToPreviousSectionCommand = "Move to Previous Section"
)

// VoiceOverFastForwardReadAllCommand and VoiceOverRewindReadAllCommand are
// the Text commands Apple binds no key to that move Read All (VO-A) on by an
// item or back ("Read text", vo2706: "You can assign commands to fast forward
// and rewind during Read All"). Apple prints neither their exact names nor
// any words for them: these descriptive names, and the step of one VoiceOver
// cursor item, are low confidence (session/vosection.go).
const (
	VoiceOverFastForwardReadAllCommand = "Fast forward during Read All"
	VoiceOverRewindReadAllCommand      = "Rewind during Read All"
)

// VoiceOverCommandTable returns every VO command the simulation performs, by
// category, in the Commands menu's order; the find commands (VO-Command-letter,
// VoiceOverFindTargets) aren't in it. A key doing another command while
// VoiceOver interacts with a control (the VO arrows on a slider or in a text
// field, VO-Return there) is listed again under that command's category, as
// Apple's tables list it.
func VoiceOverCommandTable() []VoiceOverCommand {
	return slices.Clone(voiceOverCommandTable)
}

// voiceOverCommandTable is VoiceOverCommandTable's list, the one place to
// correct it.
var voiceOverCommandTable = slices.Concat([]VoiceOverCommand{
	// General (cpvokys01). VO-Q is under Web too.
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
	// Pressed again and a third time: the simulation has no battery or
	// network, so VoiceOver says nothing (session/voiceover.go).
	{"VO+Fn+F7+F7", "General", "Read the battery status of your Mac"},
	{"VO+Fn+F7+F7+F7", "General", "Read the network status of your Mac"},
	{"VO+Shift+Fn+F3", "General", "Temporarily turn cursor tracking on or off"},
	{"VO+Q", "General", "Turn single-key Quick Nav on or off"},
	{"VO+Shift+Q", "General", "Turn arrow-key Quick Nav on or off"},
	{"VO+V", "General", "Open the Verbosity rotor"},
	// The speech settings in the rotor (session/vospeech.go), in macOS
	// 10.13's words (cpvokysdelta): one description for both arrows of a
	// pair, a User command set naming it running the first.
	{"VO+Command+Shift+ArrowRight", "General", "Cycle through speech settings (such as voice, rate, or pitch) in the rotor"},
	{"VO+Command+Shift+ArrowLeft", "General", "Cycle through speech settings (such as voice, rate, or pitch) in the rotor"},
	{"VO+Command+Shift+ArrowUp", "General", "Increase or decrease the current speech setting (such as voice, rate, or pitch) in the rotor"},
	{"VO+Command+Shift+ArrowDown", "General", "Increase or decrease the current speech setting (such as voice, rate, or pitch) in the rotor"},
	// The general commands that change only what is on the screen
	// (session/vovisual.go): nothing audible.
	{"VO+Shift+Fn+F11", "General", "Turn the screen curtain on or off"},
	{"VO+Fn+Command+F11", "General", "Temporarily hide or show the VoiceOver cursor and the caption or braille panels"},
	{"VO+Fn+Command+F10", "General", "Hide or show the caption panel only"},
	{"VO+Shift+Fn+F10", "General", "Resize or move the caption panel"},
	{"VO+Fn+Command+F9", "General", "Hide or show the braille panel only"},
	{"VO+Shift+Fn+F9", "General", "Resize or move the braille panel"},
	{"VO+Fn+F10", "General", "Tile visuals"},
	{"VO+Clear", "General", "Turn the option to control VoiceOver with NumPad keys on or off (only if your keyboard has a Clear key)"},
	// Braille Keyboard Input on or off for the session (macOS 26,
	// vo1caec52b00; session/vobraille.go).
	{"VO+Y", "General", "Turn Braille Keyboard Input on or off"},
	// Option-key commands on or off for the session (session/vocommands.go).
	{"VO+Shift+K", "General", "Turn the option to control VoiceOver with Option keys on or off"},
	// The general commands that leave the browser (session/voorient.go's voOSKeys), not simulated.
	{"VO+Fn+F8", "General", "Open VoiceOver Utility"},
	{"VO+Fn+Command+F8", "General", "Open the VoiceOver Tutorial"},
	{"VO+?", "General", "Open the VoiceOver User Guide"},
	// Orientation (cpvokys03), in Apple's order (session/voorient.go). VO-A is
	// under Web too, VO-Shift-W under Navigation.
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
	// Navigation (cpvokys04), in Apple's words.
	{"VO+ArrowRight", "Navigation", "Move the VoiceOver cursor to the right"},
	{"VO+ArrowLeft", "Navigation", "Move the VoiceOver cursor to the left"},
	{"VO+ArrowUp", "Navigation", "Move the VoiceOver cursor up"},
	{"VO+ArrowDown", "Navigation", "Move the VoiceOver cursor down"},
	{"VO+Shift+ArrowDown", "Navigation", "Start interacting with an item"},
	{"VO+Shift+ArrowUp", "Navigation", "Stop interacting with an item"},
	{"VO+Home", "Navigation", "Move to the top of the area (such as a window or text area) where the VoiceOver cursor is located, scrolling if necessary"},
	{"VO+End", "Navigation", "Move to the bottom of the area (such as a window or text area) where the VoiceOver cursor is located, scrolling if necessary"},
	{"VO+Shift+Home", "Navigation", "Move to the top of the visible area (such as a window or text area) where the VoiceOver cursor is located"},
	{"VO+Shift+End", "Navigation", "Move to the bottom of the visible area (such as a window or text area) where the VoiceOver cursor is located"},
	{"VO+Command+Home", "Navigation", "Move to the top of a window, the first item in the Dock, or the first item on your desktop, depending on your location"},
	{"VO+Command+End", "Navigation", "Move to the lower-right corner of a window, the last item in the Dock, or the last item on your desktop, depending on your location"},
	{"VO+J", "Navigation", "Jump to a linked item (for example, from a message in the Mail messages list to the message preview)"},
	{"VO+Shift+Fn+F4", "Navigation", "Move the VoiceOver cursor to the keyboard focus"},
	{"VO+Fn+Command+F4", "Navigation", "Move the keyboard focus to the VoiceOver cursor"},
	{"VO+Shift+Fn+F5", "Navigation", "Move the VoiceOver cursor to the mouse pointer"},
	{"VO+Fn+Command+F5", "Navigation", "Move the mouse pointer to the VoiceOver cursor"},
	{"VO+U", "Navigation", "Open the VoiceOver rotor"},
	{"VO+Command+ArrowRight", "Navigation", "Move to the next rotor setting"},
	{"VO+Command+ArrowLeft", "Navigation", "Move to the previous rotor setting"},
	{"VO+Command+ArrowDown", "Navigation", "Move to the next item of the rotor setting"},
	{"VO+Command+ArrowUp", "Navigation", "Move to the previous item of the rotor setting"},
	{"VO+I", "Navigation", "Open the Item Chooser"},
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
	{"VO+|", "Navigation", "Jump to the sort button in a column header"},
	// The window to the front (session/voorient.go), and the navigation commands that
	// leave the browser (session/voorient.go's voOSKeys), not simulated.
	{"VO+Shift+Fn+F2", "Navigation", "Move the window containing the VoiceOver cursor to the front, making it the active window"},
	{"VO+D", "Navigation", "Move to the Dock"},
	{"VO+Shift+D", "Navigation", "Move to the desktop"},
	// VO-M moves to Chrome's menu bar (session/vomenubar.go); VO-M-M leaves
	// the browser for the status menus, not simulated.
	{"VO+M", "Navigation", "Move to the menu bar"},
	{"VO+M+M", "Navigation", "Move to the status menus in the menu bar"},
	{"VO+O", "Navigation", "Open or close Notification Center"},
	{"VO+Shift+O", "Navigation", "Open or close Control Center"},
	{"VO+Shift+J", "Navigation", "Jump from the current location to any displayed input method or auto correction panel, and then jump back to the original location"},
	{"VO+Command+Backslash", "Navigation", "Jump back to a parent folder"},
	// Hot spots and window spots (cpvokys04, vohotspot.go; the window spots
	// you create are the web spots of session/voiceover.go's voWebSpotKey);
	// the number keys' commands follow (voiceOverHotSpotCommands).
	{"VO+Shift+X", "Navigation", "Open the Hot Spot Chooser"},
	{"VO+}", "Navigation", "Move to the next hot spot"},
	{"VO+{", "Navigation", "Move to the previous hot spot"},
	{"VO+Command+Shift+}", "Navigation", "Create a window spot"},
	{"VO+Command+Shift+{", "Navigation", "Remove a window spot"},
	{"VO+]", "Navigation", "Move to the next window spot (automatically created spots and spots you created)"},
	{"VO+[", "Navigation", "Move to the previous window spot (automatically created spots and spots you created)"},
	{"VO+Command+]", "Navigation", "Move to the next window spot (only spots you created)"},
	{"VO+Command+[", "Navigation", "Move to the previous window spot (only spots you created)"},
	// No key: Apple binds none (vo35709); a User command set gives them one,
	// and the Commands menu runs them (session/vosection.go).
	{"", "Navigation", VoiceOverMoveToNextSectionCommand},
	{"", "Navigation", VoiceOverMoveToPreviousSectionCommand},
}, voiceOverHotSpotCommands(), []VoiceOverCommand{
	// Interaction (cpvokys07).
	{"VO+Space", "Interaction", "Perform the default action for the item"},
	{"VO+Shift+Space", "Interaction", "Click the mouse"},
	{"VO+Shift+Space+Space", "Interaction", "Double-click the mouse"},
	{"VO+Command+Shift+Space", "Interaction", "Perform a sticky mouse down or mouse up"},
	// Drag and drop (vo14056; session/vodragdrop.go), in Apple's words, low
	// confidence: VO-Less Than / Greater Than are Shift-Comma / Period on a
	// US keyboard. "Drop Marked Item" has no key: a User command set gives
	// it one, and it asks for a hot spot's number.
	{"VO+Comma", "Interaction", "Mark an item for drag and drop"},
	{"VO+Period", "Interaction", "Drop the marked item on the cursor location"},
	{"VO+<", "Interaction", "Drop the marked item in front of the cursor location"},
	{"VO+>", "Interaction", "Drop the marked item after the cursor location"},
	{"", "Interaction", VoiceOverDropMarkedItemCommand},
	{"VO+Return", "Interaction", "Select a menu or list item"},
	// Multiple selection (cpvokys07, vo2735; vomultiselect.go).
	{"VO+Command+Return", "Interaction", "Start multiple selection in a list or table, and select each item"},
	{"VO+Command+F4", "Interaction", "Deselect all items except the one in the VoiceOver cursor"},
	{"VO+Backslash", "Interaction", "Open or close a disclosure triangle"},
	{"VO+Command+Space", "Interaction", "Open the Actions menu"},
	{"VO+Command+Slash", "Interaction", "Read additional content, when available"},
	{"VO+Slash", "Interaction", "Create a custom label"}, // volabel.go
	// Closing, resizing and moving the window or an object aren't simulated
	// (voorient.go). Apple's VO-Tilde is VO-Shift-Grave Accent.
	{"VO+Command+Escape", "Interaction", "Close the current window or the selected desktop in Mission Control"},
	{"VO+~", "Interaction", "Resize a window"},
	{"VO+`", "Interaction", "Move a window"},
	{"VO+Command+~", "Interaction", "Resize an object"},
	{"VO+Command+`", "Interaction", "Move an object"},
	{"VO+Shift+L", "Interaction", "Describe an image or photo"},
	// macOS 27's image recognition menu (AFB, AppleVis; session/vorecognition.go):
	// Apple prints no description for it, so the words are low confidence.
	{"VO+Shift+R", "Interaction", "Open the image recognition menu"},
	{"VO+Shift+M", "Interaction", "Open a shortcut menu"},
	{"VO+Shift+Escape", "Interaction", "Jump to the top level of an app"},
	{"VO+Shift+S", "Interaction", "Interact with scroll bars"}, // voscroll.go
	// VO-Shift-Right / Left Arrow step over a group rather than into it.
	{"VO+Shift+ArrowRight", "Interaction", "Navigate without automatically interacting with a group on a webpage"},
	{"VO+Shift+ArrowLeft", "Interaction", "Navigate without automatically interacting with a group on a webpage"},
	// Tables (cpvokys07; session/votable.go), on a table cell: keyboard help
	// says these for VO-C and VO-C-C there, the Navigation and Text ones
	// elsewhere (session/vohelp.go's voTableCommands).
	{"VO+R", "Interaction", "Read the row header in a table"},
	{"VO+R+R", "Interaction", "Read the contents of a table row from the location of the VoiceOver cursor to the end of the row"},
	{"VO+C", "Interaction", "Read the column header in a table"},
	{"VO+C+C", "Interaction", "Read the contents of a table column from the location of the VoiceOver cursor to the bottom of the column"},
	{"VO+Shift+T", "Interaction", "Read row and column numbers in a table"},
	{"VO+Shift+T+T", "Interaction", "Read the number of columns and rows (the dimensions) in a table"},
	// In an outline (mchlp2723: "In an outline view, to jump to the parent
	// level of the current cell, press VO-Command-Backslash"; session/voutline.go):
	// keyboard help says it on a tree item or a treegrid row or cell, the
	// Navigation row elsewhere.
	{"VO+Command+Backslash", "Interaction", "Jump to the parent level of the current cell"},
	// Activities (cpvokys07; session/voactivity.go).
	{"VO+X", "Interaction", "Open the Activity Chooser"},
	{"VO+X+X", "Interaction", "Switch to the previous activity"},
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
	{"VO+W+W", "Text", "Spell the word at the cursor alphabetically"},
	{"VO+W+W+W", "Text", "Spell the word at the cursor phonetically"},
	{"VO+C", "Text", "Read the character in the VoiceOver cursor"},
	{"VO+C+C", "Text", "Read the character at the cursor phonetically"},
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
	{"VO+Fn+F3+F3", "Text", "Read the total number of lines and the number of visible lines"},
	// No key: Apple binds none (vo2706, vo14096) and prints no names for
	// them, so these are low confidence; a User command set gives them one
	// (session/vosection.go).
	{"", "Text", VoiceOverFastForwardReadAllCommand},
	{"", "Text", VoiceOverRewindReadAllCommand},
	// Finding (cpvokys08); the VO-Command-letter ones follow.
	{"VO+F", "Find", "Find text"},
	{"VO+G", "Find", "Find the next searched text"},
	{"VO+Shift+G", "Find", "Find the previous searched text"},
	// Web (vo27972), in Apple's words.
	{"VO+B", "Web", "Read from the beginning of a webpage to the current location"},
	{"VO+A", "Web", "Read from the current location on a webpage to the end of the page"},
	{"VO+Shift+I", "Web", "Read webpage statistics"},
	{"VO+Shift+|", "Web", "Read webpage statistics"},
	{"VO+Shift+U", "Web", "Read a link address (URL)"},
	{"VO+Command+N", "Web", "Move to the next auto web spot"},
	{"VO+Command+Shift+N", "Web", "Move to the previous auto web spot"},
	{"VO+Command+F", "Web", "Move to the next frame"},
	{"VO+Command+Shift+F", "Web", "Move to the previous frame"},
	{"VO+Command+=", "Web", "Turn the grouping of items within a table on or off"},
	{"VO+Command+PageDown", "Web", "Read the next sentence"},
	{"VO+Command+PageUp", "Web", "Read the previous sentence"},
	{"VO+Command+Y", "Web", "Move to the next column"},
	{"VO+Command+Shift+Y", "Web", "Move to the previous column"},
	// Under General too (cpvokys01): a User command set naming it runs the
	// General entry, the first.
	{"VO+Q", "Web", "Turn single-key Quick Nav on or off"},
	// No key: Apple binds none (vo27972); the Commands menu runs it
	// (session/voweb.go's voToggleWebRegion).
	{"", "Web", VoiceOverToggleRegionCommand},
	// No key either (vo2711, vo28035); the Commands menu runs it
	// (session/voweb.go's voToggleWebNavigation).
	{"", "Web", VoiceOverToggleWebNavigationCommand},
})

// voiceOverHotSpotNumbers are the hot spot number keys, 1 to 9 then 0.
var voiceOverHotSpotNumbers = []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 0}

// voiceOverHotSpotCommands are the hot spot number keys' commands
// (cpvokys04), for each number 1 to 9 then 0, in Apple's words, which name
// no number ("Set or remove a hot spot", VO-Shift-[hot spot number]): the
// Commands menu tells them apart by their keys. Their earlier names, with
// the number ("Jump to hot spot 3"), stay a User command set's way to name
// one number's (VoiceOverCommandAliases).
func voiceOverHotSpotCommands() []VoiceOverCommand {
	var out []VoiceOverCommand
	for _, d := range voiceOverHotSpotNumbers {
		n := fmt.Sprint(d)
		out = append(out,
			VoiceOverCommand{"VO+Shift+" + n, "Navigation", "Set or remove a hot spot"},
			VoiceOverCommand{"VO+" + n, "Navigation", "Jump to a hot spot"},
			VoiceOverCommand{"VO+Command+" + n, "Navigation", "Hear a description of a hot spot"},
			VoiceOverCommand{"VO+Command+Shift+" + n, "Navigation", "Toggles watching a hot spot for changes"})
	}
	return out
}

// voiceOverCommandAliases are the descriptions commands had before they
// took Apple's current words, each with the key and category of the command
// it names, so that a User command set naming one still validates and runs
// it.
var voiceOverCommandAliases = map[string][2]string{
	"Move to next item":                                              {"VO+ArrowRight", "Navigation"},
	"Move to previous item":                                          {"VO+ArrowLeft", "Navigation"},
	"Move to next item without interacting with groups":              {"VO+Shift+ArrowRight", "Interaction"},
	"Move to previous item without interacting with groups":          {"VO+Shift+ArrowLeft", "Interaction"},
	"Move to the top of the area, scrolling if necessary":            {"VO+Home", "Navigation"},
	"Move to the bottom of the area, scrolling if necessary":         {"VO+End", "Navigation"},
	"Move to the top of the visible area":                            {"VO+Shift+Home", "Navigation"},
	"Move to the bottom of the visible area":                         {"VO+Shift+End", "Navigation"},
	"Move to the top of a window":                                    {"VO+Command+Home", "Navigation"},
	"Move to the lower-right corner of a window":                     {"VO+Command+End", "Navigation"},
	"Jump to a linked item":                                          {"VO+J", "Navigation"},
	"Open the rotor":                                                 {"VO+U", "Navigation"},
	"Read from the VoiceOver cursor to the end":                      {"VO+A", "Web"},
	"Read the row header":                                            {"VO+R", "Interaction"},
	"Read the row and column numbers":                                {"VO+Shift+T", "Interaction"},
	"Hear webpage statistics":                                        {"VO+Shift+I", "Web"},
	"Read the link address":                                          {"VO+Shift+U", "Web"},
	"Move to the next web spot":                                      {"VO+Command+]", "Navigation"},
	"Move to the previous web spot":                                  {"VO+Command+[", "Navigation"},
	"Create a web spot":                                              {"VO+Command+Shift+}", "Navigation"},
	"Remove a web spot":                                              {"VO+Command+Shift+{", "Navigation"},
	"Turn table item grouping on or off":                             {"VO+Command+=", "Web"},
	"Read from the beginning of the webpage to the current location": {"VO+B", "Web"},
}

// VoiceOverCommandAliases returns the earlier descriptions of commands
// whose descriptions changed to Apple's current words ("Open the rotor" is
// now "Open the VoiceOver rotor", "Jump to hot spot 3" "Jump to a hot
// spot"), each with the command it names: a User command set may still name
// a command by one. The number keys' (VO+3) name one number's command.
func VoiceOverCommandAliases() map[string]VoiceOverCommand {
	out := map[string]VoiceOverCommand{}
	of := func(key, category string) VoiceOverCommand {
		for _, c := range voiceOverCommandTable {
			if c.Key == key && c.Category == category {
				return c
			}
		}
		panic("no VoiceOver command for alias key " + key + " in " + category)
	}
	for old, kc := range voiceOverCommandAliases {
		out[old] = of(kc[0], kc[1])
	}
	for _, d := range voiceOverHotSpotNumbers {
		n := fmt.Sprint(d)
		out["Set or remove hot spot "+n] = of("VO+Shift+"+n, "Navigation")
		out["Jump to hot spot "+n] = of("VO+"+n, "Navigation")
		out["Hear a description of hot spot "+n] = of("VO+Command+"+n, "Navigation")
		out["Toggle watching hot spot "+n+" for changes"] = of("VO+Command+Shift+"+n, "Navigation")
	}
	return out
}

// VoiceOverFindTargets returns what the find commands (VO-Command-letter,
// cpvokys08) find, by letter, in Apple's words ("heading" for VO-Command-H,
// whose command is "Find the next heading"); single-key Quick Nav's letters
// other than VoiceOverQuickNavTargets' find the same.
func VoiceOverFindTargets() map[string]string {
	return map[string]string{
		"x": "list", "t": "table", "j": "control", "g": "graphic",
		"h": "heading", "m": "heading of the same level", "l": "link",
		"v": "visited link", "p": "plain text", "e": "misspelled word",
		"q": "blockquote", "w": "blockquote of the same level",
		"d": "different item", "s": "item of the same type",
		"b": "bold text", "i": "italic text", "u": "underlined text",
		"c": "style change", "k": "color change", "o": "font change",
	}
}

// VoiceOverQuickNavTargets returns what single-key Quick Nav's own letters
// find (the Quick Nav Commander defaults; session/voiceover.go's
// voSingleKeys, where their sources are), by letter; the heading levels 1-6
// find "heading level 1" to "heading level 6".
func VoiceOverQuickNavTargets() map[string]string {
	return map[string]string{
		"b": "button", "w": "landmark", "r": "text field", "c": "form control",
		"i": "image", "s": "static text", "m": "item of the same type",
	}
}

// VoiceOverCommandNames returns every command a User command set can
// assign, each once, sorted: the descriptions of VoiceOverCommandTable, their
// earlier descriptions (VoiceOverCommandAliases: "Open the rotor"), and
// "Find the next …" / "Find the previous …" for each of the find commands'
// and single-key Quick Nav's targets (VoiceOverFindTargets,
// VoiceOverQuickNavTargets, "heading level 1" to "heading level 6").
func VoiceOverCommandNames() []string {
	var names []string
	for _, c := range voiceOverCommandTable {
		names = append(names, c.Desc)
	}
	for old := range VoiceOverCommandAliases() {
		names = append(names, old)
	}
	find := func(what string) {
		names = append(names, "Find the next "+what, "Find the previous "+what)
	}
	for _, what := range VoiceOverFindTargets() {
		find(what)
	}
	for _, what := range VoiceOverQuickNavTargets() {
		find(what)
	}
	for l := 1; l <= 6; l++ {
		find(fmt.Sprintf("heading level %d", l))
	}
	slices.Sort(names)
	return slices.Compact(names)
}

// VoiceOverCommandInput is the kind of input a User command set's
// assignment gives its command, as VoiceOver Utility's Command Assignments
// browser names them.
type VoiceOverCommandInput string

const (
	// VoiceOverInputKey is "Listen for key": a VO key combination,
	// written "VO+Shift+Y" (VO, then any of Shift, Command and Fn, then
	// the key).
	VoiceOverInputKey VoiceOverCommandInput = "key"
	// VoiceOverInputOptionKey is "Option Key": an Option-key command,
	// written "Option+J" or "Option+Shift+J" (Option, then any of Shift,
	// Command and Fn, then the key; Alt+ and Opt+ are Option too), run
	// while VO+Shift+K has turned Option-key commands on.
	VoiceOverInputOptionKey VoiceOverCommandInput = "optionKey"
	// VoiceOverInputQuickNav is "Quick Nav": a key for single-key Quick Nav
	// (a letter, digit or symbol, Shift with it at most: "y", "Shift+Y")
	// or arrow-key Quick Nav (an arrow, Shift with it at most, or two
	// arrows together: "ArrowLeft+ArrowDown"; Left+Right stays arrow-key
	// Quick Nav's toggle).
	VoiceOverInputQuickNav VoiceOverCommandInput = "quickNav"
	// VoiceOverInputTrackpad is "Trackpad": one modifier (action.VOGestureModifiers: Command, Option,
	// Shift or Control) and a Trackpad Commander gesture (one of
	// action.VOGestures but the two VO rotations), written
	// "Command+flickRight"; the voGesture action makes it with its
	// modifier. A gesture with no modifier is a standard gesture, which
	// can't be changed.
	VoiceOverInputTrackpad VoiceOverCommandInput = "trackpad"
)

// VoiceOverCommandInputs returns every VoiceOverCommandInput.
func VoiceOverCommandInputs() []VoiceOverCommandInput {
	return []VoiceOverCommandInput{VoiceOverInputKey, VoiceOverInputOptionKey, VoiceOverInputQuickNav, VoiceOverInputTrackpad}
}

// VoiceOverCommandAssignment is one input of a User command set: Command,
// the command, named by its description in VoiceOver's Commands menu
// (one of VoiceOverCommandNames: "Open the VoiceOver rotor", "Find the
// next heading"; an earlier description, "Open the rotor", still names it), Input the kind of input and Key the key or gesture, written as
// Input says.
type VoiceOverCommandAssignment struct {
	Command string
	Input   VoiceOverCommandInput
	Key     string
}

// voiceOverNamedKeys are the keys, other than one character, an assignment
// can name (lower case), with the name each stands for when written
// otherwise.
var voiceOverNamedKeys = map[string]string{
	"arrowup": "arrowup", "arrowdown": "arrowdown", "arrowleft": "arrowleft", "arrowright": "arrowright",
	"return": "return", "enter": "return", "space": "space", "tab": "tab", "escape": "escape",
	"home": "home", "end": "end", "pageup": "pageup", "pagedown": "pagedown",
	"backspace": "backspace", "delete": "delete", "clear": "clear", "numlock": "clear",
	"slash": "/", "backslash": `\`, "semicolon": ";", "equal": "=", "quote": "'", "comma": ",", "period": ".",
	"bracketleft": "[", "bracketright": "]", "minus": "-", "backquote": "`",
}

// voiceOverKeyParts splits key s at its "+" separators, keeping a "+" key
// ("Option++") as the last part.
func voiceOverKeyParts(s string) []string {
	if s == "+" {
		return []string{"+"}
	}
	if strings.HasSuffix(s, "++") {
		return append(strings.Split(strings.TrimSuffix(s, "++"), "+"), "+")
	}
	return strings.Split(s, "+")
}

// voiceOverKeyBase is key name s as one name ("a", "f3", "arrowup", "/"),
// "" for a key that isn't one.
func voiceOverKeyBase(s string) string {
	if utf8.RuneCountInString(s) == 1 && s != " " {
		return strings.ToLower(s)
	}
	l := strings.ToLower(s)
	if n, ok := voiceOverNamedKeys[l]; ok {
		return n
	}
	if strings.HasPrefix(l, "key") && len(l) == 4 && l[3] >= 'a' && l[3] <= 'z' {
		return l[3:]
	}
	if strings.HasPrefix(l, "digit") && len(l) == 6 && l[5] >= '0' && l[5] <= '9' {
		return l[5:]
	}
	if len(l) >= 2 && len(l) <= 3 && l[0] == 'f' {
		var n int
		if _, err := fmt.Sscanf(l[1:], "%d", &n); err == nil && n >= 1 && n <= 19 && fmt.Sprint(n) == l[1:] {
			return l
		}
	}
	return ""
}

// voiceOverKeyID is key s (an assignment's) as one name for comparing:
// its modifiers (of allowed, lower case: "vo", "option", "shift",
// "command", "fn"), sorted, then its key; a capital letter alone is Shift
// with it, as is a shifted digit Quick Nav reads ("!" is Shift-1), and "?"
// is Shift-Slash, "~" Shift-Grave Accent (Backquote), and for a VO or
// Option key "<" and ">" Shift-Comma and Shift-Period. need is a modifier it must have, "" for none. It reports
// what is wrong with s, "" for nothing.
func voiceOverKeyID(s string, allowed []string, need string) (string, string) {
	parts := voiceOverKeyParts(strings.ReplaceAll(s, " ", ""))
	mods := map[string]bool{}
	for _, m := range parts[:len(parts)-1] {
		name := strings.ToLower(m)
		switch name {
		case "opt", "alt":
			name = "option"
		case "cmd", "meta":
			name = "command"
		case "ctrl":
			name = "control"
		}
		if !slices.Contains(allowed, name) {
			return "", fmt.Sprintf("modifier %q can't be used here (only %s)", m, strings.Join(allowed, ", "))
		}
		if mods[name] {
			return "", fmt.Sprintf("modifier %q given twice", m)
		}
		mods[name] = true
	}
	raw := parts[len(parts)-1]
	base := voiceOverKeyBase(raw)
	if base == "" {
		return "", fmt.Sprintf("%q isn't a key", raw)
	}
	if r, _ := utf8.DecodeRuneInString(raw); utf8.RuneCountInString(raw) == 1 && unicode.IsUpper(r) && len(mods) == 0 {
		mods["shift"] = true
	}
	if i := strings.Index("!@#$%^", base); i >= 0 && need == "" {
		base, mods["shift"] = string(rune('1'+i)), true
	}
	if base == "?" {
		base, mods["shift"] = "/", true
	}
	if base == "~" {
		base, mods["shift"] = "`", true // Tilde is Shift-Grave Accent
	}
	if need != "" && (base == "<" || base == ">") {
		// Less Than and Greater Than are Shift-Comma and Shift-Period
		// (VoiceOver's drop keys, VO-< and VO->).
		base, mods["shift"] = map[string]string{"<": ",", ">": "."}[base], true
	}
	if need != "" && !mods[need] {
		return "", fmt.Sprintf("it must be pressed with %s", need)
	}
	var ms []string
	for m := range mods {
		ms = append(ms, m)
	}
	slices.Sort(ms)
	return strings.Join(append(ms, base), "+"), ""
}

// voiceOverArrows are the arrow keys, as voiceOverKeyBase names them.
var voiceOverArrows = []string{"arrowdown", "arrowleft", "arrowright", "arrowup"}

// voiceOverInputID is key, given as input, as one name for comparing, and
// what is wrong with it ("" for nothing).
func voiceOverInputID(input VoiceOverCommandInput, key string) (string, string) {
	switch input {
	case VoiceOverInputKey:
		return voiceOverKeyID(key, []string{"vo", "shift", "command", "fn"}, "vo")
	case VoiceOverInputOptionKey:
		return voiceOverKeyID(key, []string{"option", "shift", "command", "fn"}, "option")
	case VoiceOverInputQuickNav:
		parts := strings.Split(strings.ReplaceAll(key, " ", ""), "+")
		if len(parts) == 2 && voiceOverKeyBase(parts[0]) != "" && slices.Contains(voiceOverArrows, voiceOverKeyBase(parts[0])) {
			// Two arrows together.
			a, b := voiceOverKeyBase(parts[0]), voiceOverKeyBase(parts[1])
			if !slices.Contains(voiceOverArrows, b) || a == b {
				return "", "two keys together must be two different arrows"
			}
			pair := []string{a, b}
			slices.Sort(pair)
			if pair[0] == "arrowleft" && pair[1] == "arrowright" {
				return "", "ArrowLeft+ArrowRight turns arrow-key Quick Nav on and off, and can't be assigned"
			}
			return strings.Join(pair, "+"), ""
		}
		id, why := voiceOverKeyID(key, []string{"shift"}, "")
		if why != "" {
			return "", why
		}
		base := id[strings.LastIndex(id, "+")+1:]
		if utf8.RuneCountInString(base) != 1 && !slices.Contains(voiceOverArrows, base) {
			return "", "Quick Nav keys are a letter, digit or symbol, or an arrow"
		}
		return id, ""
	case VoiceOverInputTrackpad:
		mod, g, ok := strings.Cut(key, "+")
		if !ok {
			if slices.Contains(action.VOGestures(), action.VOGestureName(key)) {
				return "", "a standard gesture can't be changed: give it a modifier (" + voiceOverTrackpadModifiers() + "), as \"Command+" + key + "\""
			}
			return "", "a trackpad input is a modifier and a gesture, as \"Command+flickRight\""
		}
		if !slices.Contains(action.VOGestureModifiers(), action.VOGestureModifier(mod)) {
			return "", fmt.Sprintf("modifier %q isn't one of %s", mod, voiceOverTrackpadModifiers())
		}
		gesture := action.VOGestureName(g)
		if gesture == action.VOGestureVORotateClockwise || gesture == action.VOGestureVORotateCounterclockwise {
			return "", fmt.Sprintf("%q turns Trackpad Commander on or off, a standard gesture, which can't be changed", g)
		}
		if !slices.Contains(action.VOGestures(), gesture) {
			return "", fmt.Sprintf("%q isn't one of action.VOGestures", g)
		}
		return mod + "+" + g, ""
	}
	return "", fmt.Sprintf("unknown input %q (one of %q)", input, VoiceOverCommandInputs())
}

// VoiceOverTrackpadInput is a Trackpad assignment's Key for gesture g made
// with modifier mod ("Command+flickRight").
func VoiceOverTrackpadInput(mod action.VOGestureModifier, g action.VOGestureName) string {
	return string(mod) + "+" + string(g)
}

// VoiceOverQuickNavLeftRight is VoiceOver Utility's Commands > Quick Nav >
// "Left and right arrow keys" (https://support.apple.com/guide/voiceover/commands-category-voe7adb19917/mac):
// what pressing ArrowLeft and ArrowRight together does. Apple states no
// default: "" is taken as VoiceOverLeftRightArrow (low confidence).
type VoiceOverQuickNavLeftRight string

const (
	VoiceOverLeftRightArrow   VoiceOverQuickNavLeftRight = "arrow"   // toggle arrow-key Quick Nav; the default
	VoiceOverLeftRightSingle  VoiceOverQuickNavLeftRight = "single"  // toggle single-key Quick Nav
	VoiceOverLeftRightBoth    VoiceOverQuickNavLeftRight = "both"    // toggle both
	VoiceOverLeftRightNothing VoiceOverQuickNavLeftRight = "nothing" // do nothing
)

// VoiceOverQuickNavLeftRightSettings returns every
// VoiceOverQuickNavLeftRight, in VoiceOver Utility's order.
func VoiceOverQuickNavLeftRightSettings() []VoiceOverQuickNavLeftRight {
	return []VoiceOverQuickNavLeftRight{VoiceOverLeftRightArrow, VoiceOverLeftRightSingle, VoiceOverLeftRightBoth, VoiceOverLeftRightNothing}
}

// validateVoiceOverTrackpadOptions reports a VoiceOver Utility Commands >
// Trackpad Options switch, or Trackpad Commander, turned on in a preset that
// doesn't allow the voGesture action: no gesture there would use it.
func validateVoiceOverTrackpadOptions(p Preset) []error {
	if Allows(p, action.TypeVOGesture) {
		return nil
	}
	var errs []error
	for _, o := range []struct {
		name string
		on   bool
	}{
		{"VoiceOverTrackpadScrollContent", p.VoiceOverTrackpadScrollContent},
		{"VoiceOverTrackpadAutoSelect", p.VoiceOverTrackpadAutoSelect},
		{"VoiceOverTrackpadPauseSpeech", p.VoiceOverTrackpadPauseSpeech},
	} {
		if o.on {
			errs = append(errs, fmt.Errorf("%s needs the %s action: without Trackpad Commander's gestures it has nothing to change", o.name, action.TypeVOGesture))
		}
	}
	if p.VoiceOverTrackpadCommander {
		errs = append(errs, fmt.Errorf("VoiceOverTrackpadCommander needs the %s action: without it there is no gesture for Trackpad Commander to take", action.TypeVOGesture))
	}
	return errs
}

// VoiceOverWhichOptionKey is VoiceOver Utility's Commands > "Which option
// key" (https://support.apple.com/guide/voiceover/vo2681/mac): the Option
// key whose Option-key commands run while they are on. Apple: "By default,
// use the right Option key. To use the left Option key or either Option
// key, click the 'Which option key' pop-up menu, then choose an option."
// "" is VoiceOverOptionKeyRight.
type VoiceOverWhichOptionKey string

const (
	VoiceOverOptionKeyRight  VoiceOverWhichOptionKey = "right" // Apple's default
	VoiceOverOptionKeyLeft   VoiceOverWhichOptionKey = "left"
	VoiceOverOptionKeyEither VoiceOverWhichOptionKey = "either"
)

// VoiceOverWhichOptionKeySettings returns every VoiceOverWhichOptionKey.
func VoiceOverWhichOptionKeySettings() []VoiceOverWhichOptionKey {
	return []VoiceOverWhichOptionKey{VoiceOverOptionKeyRight, VoiceOverOptionKeyLeft, VoiceOverOptionKeyEither}
}

// Takes reports whether an Option key on the right (right) or the left
// (!right) side is the one VoiceOver's Option-key commands use under w.
func (w VoiceOverWhichOptionKey) Takes(right bool) bool {
	switch w {
	case VoiceOverOptionKeyEither:
		return true
	case VoiceOverOptionKeyLeft:
		return !right
	}
	return right // "right" and "", Apple's default
}

// validateVoiceOverCommands reports what is wrong with p's
// VoiceOverCommands: an unknown command, input, key or gesture, a standard
// gesture reassigned, an input given twice; an unknown
// VoiceOverQuickNavLeftRight or VoiceOverWhichOptionKey; and a Trackpad
// Option or Trackpad Commander on without the voGesture action
// (validateVoiceOverTrackpadOptions).
func validateVoiceOverCommands(p Preset) []error {
	errs := validateVoiceOverTrackpadOptions(p)
	if v := p.VoiceOverQuickNavLeftRight; v != "" && !slices.Contains(VoiceOverQuickNavLeftRightSettings(), v) {
		errs = append(errs, fmt.Errorf("VoiceOverQuickNavLeftRight: unknown setting %q", v))
	}
	if v := p.VoiceOverWhichOptionKey; v != "" && !slices.Contains(VoiceOverWhichOptionKeySettings(), v) {
		errs = append(errs, fmt.Errorf("VoiceOverWhichOptionKey: unknown setting %q", v))
	}
	names := VoiceOverCommandNames()
	seen := map[string]int{}
	for i, c := range p.VoiceOverCommands {
		at := fmt.Sprintf("VoiceOverCommands[%d]", i)
		if _, ok := slices.BinarySearch(names, c.Command); !ok {
			errs = append(errs, fmt.Errorf("%s: unknown command %q (a description from VoiceOver's Commands menu, as \"Open the VoiceOver rotor\", or a Quick Nav find target, as \"Find the next heading\")", at, c.Command))
		}
		id, why := voiceOverInputID(c.Input, c.Key)
		if why != "" {
			errs = append(errs, fmt.Errorf("%s: %s %q: %s", at, c.Input, c.Key, why))
			continue
		}
		id = string(c.Input) + ":" + id
		if j, ok := seen[id]; ok {
			errs = append(errs, fmt.Errorf("%s: %s %q is VoiceOverCommands[%d]'s input already", at, c.Input, c.Key, j))
			continue
		}
		seen[id] = i
	}
	return errs
}

// voiceOverTrackpadModifiers are the modifiers a Trackpad assignment can
// give a gesture (action.VOGestureModifiers), listed.
func voiceOverTrackpadModifiers() string {
	var ms []string
	for _, m := range action.VOGestureModifiers() {
		ms = append(ms, string(m))
	}
	return strings.Join(ms, ", ")
}
