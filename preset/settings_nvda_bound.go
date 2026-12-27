package preset

import (
	"slices"
	"strconv"
	"strings"
	"sync"
)

// NVDA's scripts that it ships with a key (their class's __gestures or
// @script gesture), whose feature the simulation runs, which
// NVDASettings.Gestures can give another key or unbind (a default gesture
// mapped to "None", as gestures.ini does), and toggleIncludeLayoutTables
// and activateLongDesc, which documentBase and browseMode ship without one.
// They are browse mode's
// (browseMode.BrowseModeTreeInterceptor: its quick navigation letters, the
// Elements List, …), the document's table navigation
// (documentBase.DocumentWithTableNavigation), cursorManager's find
// commands, virtualBuffers' NVDA+F5 and globalCommands' that NVDA binds for
// every keyboard layout ("kb:", not "kb(desktop):") and the simulation
// performs. Scripts with no description aren't here (NVDA's Input Gestures
// dialog doesn't list them).

// NVDA's script classes (gestures.ini's sections) for NVDABoundScript.
const (
	NVDAClassBrowseMode     = "browseMode.BrowseModeTreeInterceptor"
	NVDAClassDocumentTables = "documentBase.DocumentWithTableNavigation"
	NVDAClassCursorManager  = "cursorManager.CursorManager"
	NVDAClassVirtualBuffer  = "virtualBuffers.VirtualBuffer"
	NVDAClassGlobalCommands = "globalCommands.GlobalCommands"
)

// More of NVDA's script categories (globalCommands' SCRCAT_*), for the
// default-bound global scripts.
const (
	NVDAScriptCategoryAudio          = "Audio"                  // SCRCAT_AUDIO
	NVDAScriptCategorySystem         = "System status"          // SCRCAT_SYSTEM
	NVDAScriptCategoryConfigProfiles = "Configuration profiles" // SCRCAT_CONFIG_PROFILES
	NVDAScriptCategoryMathNav        = "Math navigation"        // SCRCAT_MATH_NAV
)

// NVDABoundScript is one of NVDA's default-bound scripts (or
// toggleIncludeLayoutTables or activateLongDesc).
type NVDABoundScript struct {
	// Script is its name as gestures.ini names it, without "script_":
	// "elementsList", "nextHeading", "dateTime".
	Script string
	// Class is the class whose script it is (gestures.ini's section): one
	// of the NVDAClass constants.
	Class string
	// Category is the Input Gestures dialog's category for it (one of the
	// NVDAScriptCategory constants, in English).
	Category string
	// Doc is its description, in English, word for word.
	Doc string
	// Gestures are its default gestures, as NVDA's source binds them
	// ("kb:NVDA+f7"); none for toggleIncludeLayoutTables and
	// activateLongDesc.
	Gestures []string
	// Focus is set for a browse mode script NVDA runs in focus mode too
	// (ignoreTreeInterceptorPassThrough: elementsList).
	Focus bool
}

// Document reports whether s is the browse mode document's (its tree
// interceptor's classes), not globalCommands'.
func (s NVDABoundScript) Document() bool { return s.Class != NVDAClassGlobalCommands }

// nvdaQuickNavDefaults are browseMode's quick navigation item types bound
// to a letter (addQuickNav's key), in browseMode's order, with the letter
// and what nextDoc / prevDoc call the item.
var nvdaQuickNavDefaults = []struct{ item, key, what string }{
	{"heading", "h", "heading"}, {"table", "t", "table"}, {"link", "k", "link"},
	{"visitedLink", "v", "visited link"}, {"unvisitedLink", "u", "unvisited link"}, {"formField", "f", "form field"},
	{"list", "l", "list"}, {"listItem", "i", "list item"}, {"button", "b", "button"}, {"edit", "e", "edit field"},
	{"frame", "m", "frame"}, {"separator", "s", "separator"}, {"radioButton", "r", "radio button"},
	{"comboBox", "c", "combo box"}, {"checkBox", "x", "check box"}, {"graphic", "g", "graphic"},
	{"blockQuote", "q", "block quote"}, {"notLinkBlock", "n", ""}, {"landmark", "d", "landmark"},
	{"embeddedObject", "o", "embedded object"}, {"annotation", "a", "annotation"}, {"error", "w", "error"},
	{"textParagraph", "p", "text paragraph"},
}

// NVDALayoutTablesScript is documentBase's script NVDA ships with no key
// that toggles documentFormatting.includeLayoutTables
// (NVDASettings.IncludeLayoutTables).
const NVDALayoutTablesScript = "toggleIncludeLayoutTables"

// NVDALongDescScript is browse mode's script NVDA ships with no key
// (BrowseModeDocumentTreeInterceptor.script_activateLongDesc) that shows
// the long description of a control at the caret with State.HASLONGDESC,
// saying "No long description" otherwise. NVDA's buffer sets it from an
// IAccessibleAction named showlongdesc (gecko_ia2), which Chromium never
// exposes, so in Chrome it always says that.
const NVDALongDescScript = "activateLongDesc"

// NVDABoundScripts are the scripts above, browse mode's first, then the
// document's, then globalCommands', each in its class's order.
var NVDABoundScripts = sync.OnceValue(func() []NVDABoundScript {
	var out []NVDABoundScript
	browse := func(script, doc string, focus bool, gestures ...string) {
		out = append(out, NVDABoundScript{script, NVDAClassBrowseMode, NVDAScriptCategoryBrowseMode, doc, gestures, focus})
	}
	for _, q := range nvdaQuickNavDefaults {
		name := strings.ToUpper(q.item[:1]) + q.item[1:]
		next, prev := "moves to the next "+q.what, "moves to the previous "+q.what
		if q.item == "notLinkBlock" {
			next, prev = "skips forward past a block of links", "skips backward past a block of links"
		}
		browse("next"+name, next, false, "kb:"+q.key)
		browse("previous"+name, prev, false, "kb:shift+"+q.key)
		if q.item == "heading" {
			// _addQuickNavHeading(range(1, 10)), right after heading.
			for i := 1; i <= 9; i++ {
				n := strconv.Itoa(i)
				browse("nextHeading"+n, "Moves to the next heading at level "+n, false, "kb:"+n)
				browse("previousHeading"+n, "Moves to the previous heading at level "+n, false, "kb:shift+"+n)
			}
		}
	}
	browse("toggleSingleLetterNav", "Toggles single letter navigation on and off. "+
		"When on, single letter keys in browse mode jump to various kinds of elements on the page. "+
		"When off, these keys are passed to the application", false, "kb:NVDA+shift+space")
	browse("elementsList", "Lists various types of elements in this document", true, "kb:NVDA+f7")
	browse("activatePosition", "Activates the current object in the document", false, "kb:enter", "kb:numpadEnter", "kb:space")
	browse(NVDALongDescScript, "Shows the long description at this position if one is found.", false)
	browse("moveToStartOfContainer", "Moves to the start of the container element, such as a list or table", false, "kb:shift+,")
	browse("movePastEndOfContainer", "Moves past the end of the container element, such as a list or table", false, "kb:,")
	browse("toggleScreenLayout", "Toggles on and off if the screen layout is preserved while rendering the document content", false, "kb:NVDA+v")
	browse("toggleNativeAppSelectionMode", "Toggles native selection mode on and off", false, "kb:NVDA+shift+f10")
	for _, c := range []struct{ script, doc, cls, gesture string }{
		{"find", "find a text string from the current cursor position", NVDAClassCursorManager, "kb:NVDA+Control+f"},
		{"findNext", "find the next occurrence of the previously entered text string from the current cursor's position", NVDAClassCursorManager, "kb:NVDA+f3"},
		{"findPrevious", "find the previous occurrence of the previously entered text string from the current cursor's position", NVDAClassCursorManager, "kb:NVDA+shift+f3"},
		{"refreshBuffer", "Refreshes the document content", NVDAClassVirtualBuffer, "kb:NVDA+f5"},
	} {
		out = append(out, NVDABoundScript{c.script, c.cls, NVDAScriptCategoryBrowseMode, c.doc, []string{c.gesture}, false})
	}
	// documentBase's table navigation. DocumentWithTableNavigation has no
	// scriptCategory of its own; listed with browse mode's.
	for _, c := range []struct{ script, doc, gesture string }{
		{"nextRow", "moves to the next table row", "kb:control+alt+downArrow"},
		{"previousRow", "moves to the previous table row", "kb:control+alt+upArrow"},
		{"nextColumn", "moves to the next table column", "kb:control+alt+rightArrow"},
		{"previousColumn", "moves to the previous table column", "kb:control+alt+leftArrow"},
		{"firstRow", "moves to the first table row", "kb:control+alt+pageUp"},
		{"lastRow", "moves to the last table row", "kb:control+alt+pageDown"},
		{"firstColumn", "moves to the first table column", "kb:control+alt+home"},
		{"lastColumn", "moves to the last table column", "kb:control+alt+end"},
		{"sayAllRow", "Reads the row horizontally from the current cell rightwards to the last cell in the row.", "kb:NVDA+control+alt+rightArrow"},
		{"sayAllColumn", "Reads the column vertically from the current cell downwards to the last cell in the column.", "kb:NVDA+control+alt+downArrow"},
		{"speakRow", "Reads the current row horizontally from left to right without moving the system caret.", "kb:NVDA+control+alt+leftArrow"},
		{"speakColumn", "Reads the current column vertically from top to bottom without moving the system caret.", "kb:NVDA+control+alt+upArrow"},
		{NVDALayoutTablesScript, "Toggles on and off the inclusion of layout tables in browse mode", ""},
	} {
		var g []string
		if c.gesture != "" {
			g = []string{c.gesture}
		}
		out = append(out, NVDABoundScript{c.script, NVDAClassDocumentTables, NVDAScriptCategoryBrowseMode, c.doc, g, false})
	}
	for _, c := range []struct{ script, cat, doc, gesture string }{
		{"cycleAudioDuckingMode", NVDAScriptCategoryAudio, "Cycles through audio ducking modes which determine when NVDA lowers the volume of other sounds", "kb:NVDA+shift+d"},
		{"toggleInputHelp", NVDAScriptCategoryInput, "Turns input help on or off. When on, any input such as pressing a key on the keyboard will tell you what script is associated with that input, if any.", "kb:NVDA+1"},
		{"dateTime", NVDAScriptCategorySystem, "If pressed once, reports the current time. If pressed twice, reports the current date", "kb:NVDA+f12"},
		{"toggleSpeakTypedCharacters", NVDAScriptCategorySpeech, "Cycles through options for when to speak typed characters.", "kb:NVDA+2"},
		{"toggleSpeakTypedWords", NVDAScriptCategorySpeech, "Cycles through options for when to speak typed words.", "kb:NVDA+3"},
		{"toggleSpeakCommandKeys", NVDAScriptCategorySpeech, "Toggles on and off the speaking of command keys", "kb:NVDA+4"},
		{"cycleSpeechSymbolLevel", NVDAScriptCategorySpeech, "Cycles through speech symbol levels which determine what symbols are spoken", "kb:NVDA+p"},
		{"review_startOfSelection", NVDAScriptCategoryTextReview, "Moves the review cursor to the first character of the selection, and speaks it", "kb:NVDA+alt+home"},
		{"review_endOfSelection", NVDAScriptCategoryTextReview, "Moves the review cursor to the last character of the selection, and speaks it", "kb:NVDA+alt+end"},
		{"speechMode", NVDAScriptCategorySpeech, "Cycles between speech modes.", "kb:NVDA+s"},
		{"moveToParentTreeInterceptor", NVDAScriptCategoryFocus, "Moves the focus out of the current embedded object and into the document that contains it", "kb:NVDA+control+space"},
		{"toggleVirtualBufferPassThrough", NVDAScriptCategoryBrowseMode, "Toggles between browse mode and focus mode. When in focus mode, keys will pass straight through to the application, allowing you to interact directly with a control. When in browse mode, you can navigate the document with the cursor, quick navigation keys, etc.", "kb:NVDA+space"},
		{"quit", NVDAScriptCategoryMisc, "Quits NVDA!", "kb:NVDA+q"},
		{"showGui", NVDAScriptCategoryMisc, "Shows the NVDA menu", "kb:NVDA+n"},
		{"reportOrShowFormattingAtCaret", NVDAScriptCategorySystemCaret, "Reports formatting info for the text under the caret. If pressed twice, presents the information in browse mode", "kb:NVDA+f"},
		{"reportCurrentFocus", NVDAScriptCategoryFocus, "Reports the object with focus. If pressed twice, spells the information. Pressing three times spells it using character descriptions.", "kb:NVDA+tab"},
		{"toggleMouseTracking", NVDAScriptCategoryMouse, "Toggles the reporting of information as the mouse moves", "kb:NVDA+m"},
		{"title", NVDAScriptCategoryFocus, "Reports the title of the current application or foreground window. If pressed twice, spells the title. If pressed three times, copies the title to the clipboard", "kb:NVDA+t"},
		{"speakForeground", NVDAScriptCategoryFocus, "Reads all controls in the active window", "kb:NVDA+b"},
		{"navigatorObject_devInfo", NVDAScriptCategoryTools, "Logs information about the current navigator object which is useful to developers and activates the log viewer so the information can be examined.", "kb:NVDA+f1"},
		{"toggleProgressBarOutput", NVDAScriptCategorySpeech, "Toggles between beeps, speech, beeps and speech, and off, for reporting progress bar updates", "kb:NVDA+u"},
		{"toggleReportDynamicContentChanges", NVDAScriptCategorySpeech, "Toggles on and off the reporting of dynamic content changes, such as new text in dos console windows", "kb:NVDA+5"},
		{"toggleCaretMovesReviewCursor", NVDAScriptCategoryTextReview, "Toggles on and off the movement of the review cursor due to the caret moving.", "kb:NVDA+6"},
		{"toggleFocusMovesNavigatorObject", NVDAScriptCategoryObjectNavigation, "Toggles on and off the movement of the navigator object due to focus changes", "kb:NVDA+7"},
		{"say_battery_status", NVDAScriptCategorySystem, "Reports battery status and time remaining if AC is not plugged in", "kb:NVDA+shift+b"},
		{"passNextKeyThrough", NVDAScriptCategoryInput, "The next key that is pressed will not be handled at all by NVDA, it will be passed directly through to Windows.", "kb:NVDA+f2"},
		{"reportAppModuleInfo", NVDAScriptCategoryTools, "Speaks the filename of the active application along with the name of the currently loaded appModule", "kb:NVDA+control+f1"},
		{"activateGeneralSettingsDialog", NVDAScriptCategoryConfig, "Shows NVDA's general settings", "kb:NVDA+control+g"},
		{"activateSynthesizerDialog", NVDAScriptCategoryConfig, "Shows the NVDA synthesizer selection dialog", "kb:NVDA+control+s"},
		{"activateVoiceDialog", NVDAScriptCategoryConfig, "Shows NVDA's speech settings", "kb:NVDA+control+v"},
		{"activateAudioSettingsDialog", NVDAScriptCategoryConfig, "Shows NVDA's audio settings", "kb:NVDA+control+u"},
		{"activateKeyboardSettingsDialog", NVDAScriptCategoryConfig, "Shows NVDA's keyboard settings", "kb:NVDA+control+k"},
		{"activateMouseSettingsDialog", NVDAScriptCategoryConfig, "Shows NVDA's mouse settings", "kb:NVDA+control+m"},
		{"activateObjectPresentationDialog", NVDAScriptCategoryConfig, "Shows NVDA's object presentation settings", "kb:NVDA+control+o"},
		{"activateBrowseModeDialog", NVDAScriptCategoryConfig, "Shows NVDA's browse mode settings", "kb:NVDA+control+b"},
		{"activateDocumentFormattingDialog", NVDAScriptCategoryConfig, "Shows NVDA's document formatting settings", "kb:NVDA+control+d"},
		{"activateMagnifierSettingsDialog", NVDAScriptCategoryConfig, "Shows NVDA's magnifier settings", "kb:NVDA+control+w"},
		{"saveConfiguration", NVDAScriptCategoryConfig, "Saves the current NVDA configuration", "kb:NVDA+control+c"},
		{"revertConfiguration", NVDAScriptCategoryConfig, "Pressing once reverts the current configuration to the most recently saved state. Pressing three times resets to factory defaults.", "kb:NVDA+control+r"},
		{"reportClipboardText", NVDAScriptCategorySystem, "Reports the text on the Windows clipboard. Pressing twice spells this information. Pressing three times spells it using character descriptions.", "kb:NVDA+c"},
		{"review_markStartForCopy", NVDAScriptCategoryTextReview, "Marks the current position of the review cursor as the start of text to be selected or copied", "kb:NVDA+f9"},
		{"review_moveToStartMarkedForCopy", NVDAScriptCategoryTextReview, "Move the review cursor to the position marked as the start of text to be selected or copied", "kb:NVDA+shift+F9"},
		{"review_copy", NVDAScriptCategoryTextReview, "If pressed once, the text from the previously set start marker up to and including the current position of the review cursor is selected. If pressed twice, the text is copied to the clipboard", "kb:NVDA+f10"},
		{"reportLinkDestination", NVDAScriptCategoryTools, "Report the destination URL of the link at the position of caret or focus. If pressed twice, shows the URL in a window for easier review.", "kb:NVDA+k"},
		{"activateConfigProfilesDialog", NVDAScriptCategoryConfigProfiles, "Shows the NVDA Configuration Profiles dialog", "kb:NVDA+control+p"},
		{"interactWithMath", NVDAScriptCategoryMathNav, "Begins interaction with math content", "kb:NVDA+alt+m"},
		{"recognizeWithUwpOcr", NVDAScriptCategoryMisc, "Recognizes the content of the current navigator object with Windows OCR", "kb:NVDA+r"},
		{"toggleScreenCurtain", NVDAScriptCategoryMisc, "Toggles the state of the screen curtain, enable to make the screen black or disable to show the contents of the screen. " +
			"Pressed once, screen curtain is enabled until you restart NVDA. Pressed twice, screen curtain is enabled until you disable it", "kb:NVDA+control+escape"},
		{"cycleSoundSplit", NVDAScriptCategoryAudio, "Cycles through sound split modes", "kb:NVDA+alt+s"},
		{"repeatLastSpokenInformation", NVDAScriptCategorySpeech, "Repeat the last spoken information. Pressing twice shows it in a browsable message.", "kb:NVDA+x"},
		{"copyLastSpokenInformation", NVDAScriptCategorySpeech, "Copies the last spoken information to the clipboard.", "kb:NVDA+control+x"},
	} {
		out = append(out, NVDABoundScript{c.script, NVDAClassGlobalCommands, c.cat, c.doc, []string{c.gesture}, false})
	}
	return out
})

// NVDABoundScriptOf is the NVDABoundScripts entry for script, if it is one.
func NVDABoundScriptOf(script string) (NVDABoundScript, bool) {
	i := slices.IndexFunc(NVDABoundScripts(), func(s NVDABoundScript) bool { return s.Script == script })
	if i < 0 {
		return NVDABoundScript{}, false
	}
	return NVDABoundScripts()[i], true
}

// NVDAUnbind is the script name gestures.ini gives a default gesture that
// is removed: the gesture runs no script for its class.
const NVDAUnbind = "None"

// NVDADefaultScriptsFor are the NVDABoundScripts whose default gestures
// include gesture id (a Gestures key, "kb:NVDA+f7", "NVDA+F7").
func NVDADefaultScriptsFor(id string) []NVDABoundScript {
	nk := normalizedNVDAGestureKey(id)
	var out []NVDABoundScript
	for _, s := range NVDABoundScripts() {
		if slices.ContainsFunc(s.Gestures, func(g string) bool { return normalizedNVDAGestureKey(g) == nk }) {
			out = append(out, s)
		}
	}
	return out
}

// nvdaBoundScriptNames are NVDABoundScripts' names, in their order.
func nvdaBoundScriptNames() []string {
	var out []string
	for _, s := range NVDABoundScripts() {
		out = append(out, s.Script)
	}
	return out
}
