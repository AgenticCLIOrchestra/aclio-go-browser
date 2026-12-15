package preset

import (
	"slices"
	"strings"
	"sync"
)

// NVDA's scripts as its Input Gestures dialog lists them
// (inputCore._AllGestureMappingsRetriever): globalCommands' GlobalCommands,
// and, with a browse mode document (Chrome's, a virtualBuffers.gecko_ia2
// Gecko_ia2 tree interceptor), the scripts of the classes it is made of
// (browseMode's BrowseModeTreeInterceptor and
// BrowseModeDocumentTreeInterceptor, cursorManager's CursorManager,
// documentBase's DocumentWithTableNavigation, virtualBuffers'
// VirtualBuffer); Chrome's app module and the web page's NVDA objects have
// none with a description. Each with its class (module.class, gestures.ini's
// section), name (without "script_"), category (the SCRCAT_* message:
// script.category, else the class's scriptCategory, else "Miscellaneous"),
// description (script.__doc__, the dialog's display name: a script without
// one isn't listed, makeNormalScriptInfo) and factory gestures, as NVDA's
// sources write them (@script's gestures then gesture, then the class's
// __gestures; browseMode's addQuickNav "kb:{key}" and "kb:shift+{key}"), in
// the order NVDA binds them. Generated from NVDA's globalCommands.py,
// browseMode.py, cursorManager.py, documentBase.py and
// virtualBuffers/__init__.py.

// NVDAScript is one of NVDA's scripts the Input Gestures dialog lists.
type NVDAScript struct {
	Class       string // "globalCommands.GlobalCommands"
	Name        string // "dateTime"
	Category    string // its category's message id ("System status")
	CategoryCtx string // its context (pgettext's), "" for none
	Doc         string // its description's message id
	DocCtx      string
	// DocArg fills the description's "{i}" (a heading level's quick
	// navigation scripts).
	DocArg   string
	Gestures []string // "kb:NVDA+f12", "kb(laptop):NVDA+l", "ts(object):flickright", "bk:dot7"
}

// The classes of NVDAScripts.
const (
	NVDAGlobalCommandsClass = "globalCommands.GlobalCommands"
	NVDABrowseModeClass     = "browseMode.BrowseModeTreeInterceptor"
)

// NVDAScriptIsBrowseMode reports whether s is the browse mode document's
// (its tree interceptor's), not globalCommands'.
func NVDAScriptIsBrowseMode(s NVDAScript) bool { return s.Class != NVDAGlobalCommandsClass }

var nvdaScriptIndex = sync.OnceValue(func() map[string]int {
	m := make(map[string]int, len(NVDAScripts))
	for i, s := range NVDAScripts {
		m[s.Name] = i
	}
	return m
})

// NVDAScriptNamed is the script of NVDAScripts named name ("dateTime"):
// each name is one class's.
func NVDAScriptNamed(name string) (NVDAScript, bool) {
	i, ok := nvdaScriptIndex()[name]
	if !ok {
		return NVDAScript{}, false
	}
	return NVDAScripts[i], true
}

var nvdaFactoryGestureIndex = sync.OnceValue(func() map[string]int {
	m := map[string]int{}
	for i, s := range NVDAScripts {
		for _, g := range s.Gestures {
			if _, ok := m[NormalizeNVDAGesture(g)]; !ok {
				m[NormalizeNVDAGesture(g)] = i
			}
		}
	}
	return m
})

// NVDAFactoryScriptFor is the script of NVDAScripts gesture id (any form)
// is bound to by factory default, if any.
func NVDAFactoryScriptFor(id string) (NVDAScript, bool) {
	i, ok := nvdaFactoryGestureIndex()[NormalizeNVDAGesture(id)]
	if !ok {
		return NVDAScript{}, false
	}
	return NVDAScripts[i], true
}

// NVDAScriptFactoryKey is the key script s has by factory default in the
// desktop layout, as its sources write it ("NVDA+f12", "numpad7"; a laptop
// key for a script with no other): what a key the user binds to it stands
// for. ok is false for a script with no keyboard gesture.
func NVDAScriptFactoryKey(s NVDAScript) (key string, laptop, ok bool) {
	for _, g := range s.Gestures {
		lower := strings.ToLower(g)
		switch {
		case strings.HasPrefix(lower, "kb:"), strings.HasPrefix(lower, "kb(desktop):"):
			return g[strings.Index(g, ":")+1:], false, true
		}
	}
	for _, g := range s.Gestures {
		if strings.HasPrefix(strings.ToLower(g), "kb(laptop):") {
			return g[strings.Index(g, ":")+1:], true, true
		}
	}
	return "", false, false
}

// NormalizeNVDAGesture is gesture id as inputCore.normalizeGestureIdentifier
// makes it, the form gestures.ini has: lower case, the parts after the
// source sorted ("kb(desktop):alt+l+nvda"). An id without a source is a
// keyboard one ("j" is "kb:j"); "ctrl" is NVDA's "control".
func NormalizeNVDAGesture(id string) string {
	id = strings.ToLower(strings.TrimSpace(id))
	src := gestureSource.FindString(id)
	parts := splitGestureParts(id[len(src):])
	if src == "" {
		src = "kb:"
	}
	if strings.HasPrefix(src, "kb") {
		for i, p := range parts {
			if p == "ctrl" {
				parts[i] = "control"
			}
		}
	}
	slices.Sort(parts)
	return src + strings.Join(parts, "+")
}

// NVDAGestureLayout is the keyboard layout a keyboard gesture id is for:
// "desktop" or "laptop" ("kb(laptop):…"), "" for every layout ("kb:…").
func NVDAGestureLayout(id string) string {
	src := gestureSource.FindString(strings.ToLower(strings.TrimSpace(id)))
	if strings.HasPrefix(src, "kb(") {
		return strings.TrimSuffix(strings.TrimPrefix(src, "kb("), "):")
	}
	return ""
}

// splitGestureParts splits a gesture's keys at "+" (a "+" key, last, kept).
func splitGestureParts(k string) []string {
	parts := strings.Split(k, "+")
	if strings.HasSuffix(k, "++") || k == "+" {
		parts = append(strings.Split(strings.TrimSuffix(k, "++"), "+"), "+")
		if k == "+" {
			parts = []string{"+"}
		}
	}
	return parts
}

// NVDAScripts are NVDA's scripts the Input Gestures dialog lists, by class
// in the order addObj meets them: globalCommands' first, then the browse
// mode document's.
var NVDAScripts = []NVDAScript{
	// globalCommands.GlobalCommands
	{Class: "globalCommands.GlobalCommands", Name: "cycleAudioDuckingMode", Category: "Audio", Doc: "Cycles through audio ducking modes which determine when NVDA lowers the volume of other sounds", Gestures: []string{"kb:NVDA+shift+d"}},
	{Class: "globalCommands.GlobalCommands", Name: "toggleInputHelp", Category: "Input", Doc: "Turns input help on or off. When on, any input such as pressing a key on the keyboard will tell you what script is associated with that input, if any.", Gestures: []string{"kb:NVDA+1"}},
	{Class: "globalCommands.GlobalCommands", Name: "toggleCurrentAppSleepMode", Category: "Miscellaneous", Doc: "Toggles sleep mode on and off for the active application.", Gestures: []string{"kb(desktop):NVDA+shift+s", "kb(laptop):NVDA+shift+z"}},
	{Class: "globalCommands.GlobalCommands", Name: "reportCurrentLine", Category: "System caret", Doc: "Reports the current line under the application cursor. Pressing this key twice will spell the current line. Pressing three times will spell the line using character descriptions.", Gestures: []string{"kb(desktop):NVDA+upArrow", "kb(laptop):NVDA+l"}},
	{Class: "globalCommands.GlobalCommands", Name: "readLineStartToCaret", Category: "System caret", Doc: "Reads text from the beginning of the line up to the caret position. Pressing this key twice spells this text. Pressing three times spells this text using character descriptions."},
	{Class: "globalCommands.GlobalCommands", Name: "readCaretToLineEnd", Category: "System caret", Doc: "Reads text from the caret position to the end of the line. Pressing this key twice spells this text. Pressing three times spells this text using character descriptions."},
	{Class: "globalCommands.GlobalCommands", Name: "leftMouseClick", Category: "Mouse", Doc: "Clicks the left mouse button once at the current mouse position", Gestures: []string{"kb:numpadDivide", "kb(laptop):NVDA+["}},
	{Class: "globalCommands.GlobalCommands", Name: "rightMouseClick", Category: "Mouse", Doc: "Clicks the right mouse button once at the current mouse position", Gestures: []string{"kb:numpadMultiply", "kb(laptop):NVDA+]"}},
	{Class: "globalCommands.GlobalCommands", Name: "toggleLeftMouseButton", Category: "Mouse", Doc: "Locks or unlocks the left mouse button", Gestures: []string{"kb:shift+numpadDivide", "kb(laptop):NVDA+control+["}},
	{Class: "globalCommands.GlobalCommands", Name: "toggleRightMouseButton", Category: "Mouse", Doc: "Locks or unlocks the right mouse button", Gestures: []string{"kb:shift+numpadMultiply", "kb(laptop):NVDA+control+]"}},
	{Class: "globalCommands.GlobalCommands", Name: "mouseScrollUp", Category: "Mouse", Doc: "Scroll up at the mouse position"},
	{Class: "globalCommands.GlobalCommands", Name: "mouseScrollDown", Category: "Mouse", Doc: "Scroll down at the mouse position"},
	{Class: "globalCommands.GlobalCommands", Name: "mouseScrollLeft", Category: "Mouse", Doc: "Scroll left at the mouse position"},
	{Class: "globalCommands.GlobalCommands", Name: "mouseScrollRight", Category: "Mouse", Doc: "Scroll right at the mouse position"},
	{Class: "globalCommands.GlobalCommands", Name: "reportCurrentSelection", Category: "System caret", Doc: "Announces the current selection in edit controls and documents. Pressing twice spells this information. Pressing three times spells it using character descriptions. Pressing four times shows it in a browsable message. ", Gestures: []string{"kb(desktop):NVDA+shift+upArrow", "kb(laptop):NVDA+shift+s"}},
	{Class: "globalCommands.GlobalCommands", Name: "dateTime", Category: "System status", Doc: "If pressed once, reports the current time. If pressed twice, reports the current date", Gestures: []string{"kb:NVDA+f12"}},
	{Class: "globalCommands.GlobalCommands", Name: "firstValueSynthRing", Category: "Speech", Doc: "Set the first value of the current setting in the synth settings ring"},
	{Class: "globalCommands.GlobalCommands", Name: "lastValueSynthRing", Category: "Speech", Doc: "Set the last value of the current setting in the synth settings ring"},
	{Class: "globalCommands.GlobalCommands", Name: "increaseSynthSetting", Category: "Speech", Doc: "Increases the currently active setting in the synth settings ring", Gestures: []string{"kb(desktop):NVDA+control+upArrow", "kb(laptop):NVDA+shift+control+upArrow"}},
	{Class: "globalCommands.GlobalCommands", Name: "increaseLargeSynthSetting", Category: "Speech", Doc: "Increases the currently active setting in the synth settings ring in a larger step", Gestures: []string{"kb(desktop):NVDA+control+pageUp", "kb(laptop):NVDA+shift+control+pageUp"}},
	{Class: "globalCommands.GlobalCommands", Name: "decreaseSynthSetting", Category: "Speech", Doc: "Decreases the currently active setting in the synth settings ring", Gestures: []string{"kb(desktop):NVDA+control+downArrow", "kb(laptop):NVDA+control+shift+downArrow"}},
	{Class: "globalCommands.GlobalCommands", Name: "decreaseLargeSynthSetting", Category: "Speech", Doc: "Decreases the currently active setting in the synth settings ring in a larger step", Gestures: []string{"kb(desktop):NVDA+control+pageDown", "kb(laptop):NVDA+control+shift+pageDown"}},
	{Class: "globalCommands.GlobalCommands", Name: "nextSynthSetting", Category: "Speech", Doc: "Moves to the next available setting in the synth settings ring", Gestures: []string{"kb(desktop):NVDA+control+rightArrow", "kb(laptop):NVDA+shift+control+rightArrow"}},
	{Class: "globalCommands.GlobalCommands", Name: "previousSynthSetting", Category: "Speech", Doc: "Moves to the previous available setting in the synth settings ring", Gestures: []string{"kb(desktop):NVDA+control+leftArrow", "kb(laptop):NVDA+shift+control+leftArrow"}},
	{Class: "globalCommands.GlobalCommands", Name: "toggleKeyboardLayout", Category: "Input", Doc: "Toggles between desktop and laptop keyboard layout"},
	{Class: "globalCommands.GlobalCommands", Name: "toggleSpeakTypedCharacters", Category: "Speech", Doc: "Cycles through options for when to speak typed characters.", Gestures: []string{"kb:NVDA+2"}},
	{Class: "globalCommands.GlobalCommands", Name: "toggleSpeakTypedWords", Category: "Speech", Doc: "Cycles through options for when to speak typed words.", Gestures: []string{"kb:NVDA+3"}},
	{Class: "globalCommands.GlobalCommands", Name: "toggleSpeakCommandKeys", Category: "Speech", Doc: "Toggles on and off the speaking of command keys", Gestures: []string{"kb:NVDA+4"}},
	{Class: "globalCommands.GlobalCommands", Name: "toggleReportFontName", Category: "Document formatting", Doc: "Toggles on and off the reporting of font changes"},
	{Class: "globalCommands.GlobalCommands", Name: "toggleReportFontSize", Category: "Document formatting", Doc: "Toggles on and off the reporting of font size changes"},
	{Class: "globalCommands.GlobalCommands", Name: "toggleReportFontAttributes", Category: "Document formatting", Doc: "Cycles font attribute reporting between speech, braille, speech and braille, and off."},
	{Class: "globalCommands.GlobalCommands", Name: "toggleReportSuperscriptsAndSubscripts", Category: "Document formatting", Doc: "Toggles on and off the reporting of superscripts and subscripts"},
	{Class: "globalCommands.GlobalCommands", Name: "toggleReportRevisions", Category: "Document formatting", Doc: "Toggles on and off the reporting of revisions"},
	{Class: "globalCommands.GlobalCommands", Name: "toggleReportEmphasis", Category: "Document formatting", Doc: "Toggles on and off the reporting of emphasis"},
	{Class: "globalCommands.GlobalCommands", Name: "toggleReportHighlightedText", Category: "Document formatting", Doc: "Toggles on and off the reporting of highlighted text"},
	{Class: "globalCommands.GlobalCommands", Name: "toggleReportColor", Category: "Document formatting", Doc: "Toggles on and off the reporting of colors"},
	{Class: "globalCommands.GlobalCommands", Name: "toggleReportAlignment", Category: "Document formatting", Doc: "Toggles on and off the reporting of text alignment"},
	{Class: "globalCommands.GlobalCommands", Name: "toggleReportStyle", Category: "Document formatting", Doc: "Toggles on and off the reporting of style changes"},
	{Class: "globalCommands.GlobalCommands", Name: "toggleReportSpellingErrors", Category: "Document formatting", Doc: "Cycles through options for how to report spelling or grammar errors"},
	{Class: "globalCommands.GlobalCommands", Name: "toggleReportSpellingErrorsInBraille", Category: "Document formatting", Doc: "Toggles reporting spelling or grammar errors in braille"},
	{Class: "globalCommands.GlobalCommands", Name: "toggleBrailleAutoScroll", Category: "Braille", Doc: "Toggles braille automatic scroll", Gestures: []string{"kb:NVDA+alt+k"}},
	{Class: "globalCommands.GlobalCommands", Name: "increaseBrailleAutoScrollRate", Category: "Braille", Doc: "Increases the rate for braille automatic scroll", Gestures: []string{"kb:NVDA+alt+l"}},
	{Class: "globalCommands.GlobalCommands", Name: "decreaseBrailleAutoScrollRate", Category: "Braille", Doc: "Decreases the rate for braille automatic scroll", Gestures: []string{"kb:NVDA+alt+j"}},
	{Class: "globalCommands.GlobalCommands", Name: "toggleReportPage", Category: "Document formatting", Doc: "Toggles on and off the reporting of pages"},
	{Class: "globalCommands.GlobalCommands", Name: "toggleReportLineNumber", Category: "Document formatting", Doc: "Toggles on and off the reporting of line numbers"},
	{Class: "globalCommands.GlobalCommands", Name: "toggleReportLineIndentation", Category: "Document formatting", Doc: "Cycles through line indentation settings"},
	{Class: "globalCommands.GlobalCommands", Name: "toggleignoreBlankLinesForReportLineIndentation", Category: "Document formatting", Doc: "Toggles on and off the ignoring of blank lines for line indentation reporting"},
	{Class: "globalCommands.GlobalCommands", Name: "toggleReportParagraphIndentation", Category: "Document formatting", Doc: "Toggles on and off the reporting of paragraph indentation"},
	{Class: "globalCommands.GlobalCommands", Name: "toggleReportLineSpacing", Category: "Document formatting", Doc: "Toggles on and off the reporting of line spacing"},
	{Class: "globalCommands.GlobalCommands", Name: "toggleReportTables", Category: "Document formatting", Doc: "Toggles on and off the reporting of tables"},
	{Class: "globalCommands.GlobalCommands", Name: "toggleReportTableHeaders", Category: "Document formatting", Doc: "Cycle through the possible modes to report table row and column headers"},
	{Class: "globalCommands.GlobalCommands", Name: "toggleReportTableCellCoords", Category: "Document formatting", Doc: "Toggles on and off the reporting of table cell coordinates"},
	{Class: "globalCommands.GlobalCommands", Name: "toggleReportCellBorders", Category: "Document formatting", Doc: "Cycles through the cell border reporting settings"},
	{Class: "globalCommands.GlobalCommands", Name: "toggleReportLinks", Category: "Document formatting", Doc: "Toggles on and off the reporting of links"},
	{Class: "globalCommands.GlobalCommands", Name: "toggleReportLinkType", Category: "Document formatting", Doc: "Toggles on and off the reporting of link type"},
	{Class: "globalCommands.GlobalCommands", Name: "toggleReportGraphics", Category: "Document formatting", Doc: "Toggles on and off the reporting of graphics"},
	{Class: "globalCommands.GlobalCommands", Name: "toggleReportComments", Category: "Document formatting", Doc: "Toggles on and off the reporting of comments"},
	{Class: "globalCommands.GlobalCommands", Name: "toggleReportLists", Category: "Document formatting", Doc: "Toggles on and off the reporting of lists"},
	{Class: "globalCommands.GlobalCommands", Name: "toggleReportHeadings", Category: "Document formatting", Doc: "Toggles on and off the reporting of headings"},
	{Class: "globalCommands.GlobalCommands", Name: "toggleReportGroupings", Category: "Document formatting", Doc: "Toggles on and off the reporting of groupings"},
	{Class: "globalCommands.GlobalCommands", Name: "toggleReportBlockQuotes", Category: "Document formatting", Doc: "Toggles on and off the reporting of block quotes"},
	{Class: "globalCommands.GlobalCommands", Name: "toggleReportLandmarks", Category: "Document formatting", Doc: "Toggles on and off the reporting of landmarks"},
	{Class: "globalCommands.GlobalCommands", Name: "toggleReportArticles", Category: "Document formatting", Doc: "Toggles on and off the reporting of articles"},
	{Class: "globalCommands.GlobalCommands", Name: "toggleReportFrames", Category: "Document formatting", Doc: "Toggles on and off the reporting of frames"},
	{Class: "globalCommands.GlobalCommands", Name: "toggleReportClickable", Category: "Document formatting", Doc: "Toggles on and off reporting if clickable"},
	{Class: "globalCommands.GlobalCommands", Name: "toggleReportFigures", Category: "Document formatting", Doc: "Toggles on and off the reporting of figures and captions"},
	{Class: "globalCommands.GlobalCommands", Name: "cycleSpeechAutomaticLanguageSwitching", Category: "Speech", Doc: "Cycles through the possible choices for automatic language switching: off, language only and language and dialect."},
	{Class: "globalCommands.GlobalCommands", Name: "cycleSpeechSymbolLevel", Category: "Speech", Doc: "Cycles through speech symbol levels which determine what symbols are spoken", Gestures: []string{"kb:NVDA+p"}},
	{Class: "globalCommands.GlobalCommands", Name: "toggleDelayedCharacterDescriptions", Category: "Speech", Doc: "Toggles on and off delayed descriptions for characters on cursor movement"},
	{Class: "globalCommands.GlobalCommands", Name: "moveMouseToNavigatorObject", Category: "Mouse", Doc: "Moves the mouse pointer to the current navigator object", Gestures: []string{"kb:NVDA+numpadDivide", "kb(laptop):NVDA+shift+m"}},
	{Class: "globalCommands.GlobalCommands", Name: "moveNavigatorObjectToMouse", Category: "Mouse", Doc: "Sets the navigator object to the current object under the mouse pointer and speaks it", Gestures: []string{"kb:NVDA+numpadMultiply", "kb(laptop):NVDA+shift+n"}},
	{Class: "globalCommands.GlobalCommands", Name: "reviewMode_next", Category: "Text review", Doc: "Switches to the next review mode (e.g. object, document or screen) and positions the review position at the point of the navigator object", Gestures: []string{"kb:NVDA+numpad7", "kb(laptop):NVDA+pageUp", "ts(object):2finger_flickUp"}},
	{Class: "globalCommands.GlobalCommands", Name: "reviewMode_previous", Category: "Text review", Doc: "Switches to the previous review mode (e.g. object, document or screen) and positions the review position at the point of the navigator object", Gestures: []string{"kb:NVDA+numpad1", "kb(laptop):NVDA+pageDown", "ts(object):2finger_flickDown"}},
	{Class: "globalCommands.GlobalCommands", Name: "toggleSimpleReviewMode", Category: "Object navigation", Doc: "Toggles simple review mode on and off"},
	{Class: "globalCommands.GlobalCommands", Name: "navigatorObject_current", Category: "Object navigation", Doc: "Reports the current navigator object. Pressing twice spells this information, and pressing three times Copies name and value of this object to the clipboard", Gestures: []string{"kb:NVDA+numpad5", "kb(laptop):NVDA+shift+o"}},
	{Class: "globalCommands.GlobalCommands", Name: "reportReviewCursorLocation", Category: "Object navigation", Doc: "Reports information about the location of the text at the review cursor, or location of the navigator object if there is no text under review cursor."},
	{Class: "globalCommands.GlobalCommands", Name: "reportCurrentNavigatorObjectLocation", Category: "Object navigation", Doc: "Reports information about the location of the current navigator object."},
	{Class: "globalCommands.GlobalCommands", Name: "reportCaretLocation", Category: "System caret", Doc: "Reports information about the location of the text at the caret, or location of the currently focused object if there is no caret."},
	{Class: "globalCommands.GlobalCommands", Name: "reportFocusObjectLocation", Category: "System focus", Doc: "Reports information about the location of the currently focused object."},
	{Class: "globalCommands.GlobalCommands", Name: "navigatorObject_currentDimensions", Category: "Object navigation", Doc: "Reports information about the location of the text or object at the review cursor. Pressing twice may provide further detail.", Gestures: []string{"kb:NVDA+shift+numpadDelete", "kb(laptop):NVDA+shift+delete"}},
	{Class: "globalCommands.GlobalCommands", Name: "caretPos_currentDimensions", Category: "System caret", Doc: "Reports information about the location of the text or object at the position of system caret. Pressing twice may provide further detail.", Gestures: []string{"kb:NVDA+numpadDelete", "kb(laptop):NVDA+delete"}},
	{Class: "globalCommands.GlobalCommands", Name: "navigatorObject_toFocus", Category: "Object navigation", Doc: "Sets the navigator object to the current focus, and the review cursor to the position of the caret inside it, if possible.", Gestures: []string{"kb:NVDA+numpadMinus", "kb(laptop):NVDA+backspace"}},
	{Class: "globalCommands.GlobalCommands", Name: "navigatorObject_moveFocus", Category: "Object navigation", Doc: "Pressed once sets the keyboard focus to the navigator object, pressed twice sets the system caret to the position of the review cursor", Gestures: []string{"kb:NVDA+shift+numpadMinus", "kb(laptop):NVDA+shift+backspace"}},
	{Class: "globalCommands.GlobalCommands", Name: "navigatorObject_parent", Category: "Object navigation", Doc: "Moves the navigator object to the object containing it", Gestures: []string{"kb:NVDA+numpad8", "kb(laptop):NVDA+shift+upArrow", "ts(object):flickup"}},
	{Class: "globalCommands.GlobalCommands", Name: "navigatorObject_next", Category: "Object navigation", Doc: "Moves the navigator object to the next object", Gestures: []string{"kb:NVDA+numpad6", "kb(laptop):NVDA+shift+rightArrow", "ts(object):2finger_flickright"}},
	{Class: "globalCommands.GlobalCommands", Name: "navigatorObject_previous", Category: "Object navigation", Doc: "Moves the navigator object to the previous object", Gestures: []string{"kb:NVDA+numpad4", "kb(laptop):NVDA+shift+leftArrow", "ts(object):2finger_flickleft"}},
	{Class: "globalCommands.GlobalCommands", Name: "navigatorObject_firstChild", Category: "Object navigation", Doc: "Moves the navigator object to the first object inside it", Gestures: []string{"kb:NVDA+numpad2", "kb(laptop):NVDA+shift+downArrow", "ts(object):flickdown"}},
	{Class: "globalCommands.GlobalCommands", Name: "review_activate", Category: "Object navigation", Doc: "Performs the default action on the current navigator object (example: presses it if it is a button).", Gestures: []string{"kb:NVDA+numpadEnter", "kb(laptop):NVDA+enter", "ts:double_tap"}},
	{Class: "globalCommands.GlobalCommands", Name: "review_top", Category: "Text review", Doc: "Moves the review cursor to the top line of the current navigator object and speaks it", Gestures: []string{"kb:shift+numpad7", "kb(laptop):NVDA+control+home"}},
	{Class: "globalCommands.GlobalCommands", Name: "review_previousLine", Category: "Text review", Doc: "Moves the review cursor to the previous line of the current navigator object and speaks it", Gestures: []string{"kb:numpad7", "kb(laptop):NVDA+upArrow", "ts(text):flickUp"}},
	{Class: "globalCommands.GlobalCommands", Name: "review_currentLine", Category: "Text review", Doc: "Reports the line of the current navigator object where the review cursor is situated. If this key is pressed twice, the current line will be spelled. Pressing three times will spell the line using character descriptions.", Gestures: []string{"kb:numpad8", "kb(laptop):NVDA+shift+."}},
	{Class: "globalCommands.GlobalCommands", Name: "review_readFromLineStart", Category: "Text review", Doc: "Reads the text from the beginning of the line up to the review cursor. Pressing twice spells this text. Pressing three times spells this text using character descriptions."},
	{Class: "globalCommands.GlobalCommands", Name: "review_readToLineEnd", Category: "Text review", Doc: "Reads the text from the review cursor to the end of the line. Pressing twice spells this text. Pressing three times spells this text using character descriptions."},
	{Class: "globalCommands.GlobalCommands", Name: "review_nextLine", Category: "Text review", Doc: "Moves the review cursor to the next line of the current navigator object and speaks it", Gestures: []string{"kb:numpad9", "kb(laptop):NVDA+downArrow", "ts(text):flickDown"}},
	{Class: "globalCommands.GlobalCommands", Name: "review_previousPage", Category: "Text review", Doc: "Moves the review cursor to the previous page of the current navigator object and speaks it", Gestures: []string{"kb:NVDA+pageUp", "kb(laptop):NVDA+shift+pageUp"}},
	{Class: "globalCommands.GlobalCommands", Name: "review_nextPage", Category: "Text review", Doc: "Moves the review cursor to the next page of the current navigator object and speaks it", Gestures: []string{"kb:NVDA+pageDown", "kb(laptop):NVDA+shift+pageDown"}},
	{Class: "globalCommands.GlobalCommands", Name: "review_bottom", Category: "Text review", Doc: "Moves the review cursor to the bottom line of the current navigator object and speaks it", Gestures: []string{"kb:shift+numpad9", "kb(laptop):NVDA+control+end"}},
	{Class: "globalCommands.GlobalCommands", Name: "review_previousWord", Category: "Text review", Doc: "Moves the review cursor to the previous word of the current navigator object and speaks it", Gestures: []string{"kb:numpad4", "kb(laptop):NVDA+control+leftArrow", "ts(text):2finger_flickLeft"}},
	{Class: "globalCommands.GlobalCommands", Name: "review_currentWord", Category: "Text review", Doc: "Speaks the word of the current navigator object where the review cursor is situated. Pressing twice spells the word. Pressing three times spells the word using character descriptions", Gestures: []string{"kb:numpad5", "kb(laptop):NVDA+control+.", "ts(text):hoverUp"}},
	{Class: "globalCommands.GlobalCommands", Name: "review_nextWord", Category: "Text review", Doc: "Moves the review cursor to the next word of the current navigator object and speaks it", Gestures: []string{"kb:numpad6", "kb(laptop):NVDA+control+rightArrow", "ts(text):2finger_flickRight"}},
	{Class: "globalCommands.GlobalCommands", Name: "review_startOfLine", Category: "Text review", Doc: "Moves the review cursor to the first character of the line where it is situated in the current navigator object and speaks it", Gestures: []string{"kb:shift+numpad1", "kb(laptop):NVDA+home"}},
	{Class: "globalCommands.GlobalCommands", Name: "review_previousCharacter", Category: "Text review", Doc: "Moves the review cursor to the previous character of the current navigator object and speaks it", Gestures: []string{"kb:numpad1", "kb(laptop):NVDA+leftArrow", "ts(text):flickLeft"}},
	{Class: "globalCommands.GlobalCommands", Name: "review_currentCharacter", Category: "Text review", Doc: "Reports the character of the current navigator object where the review cursor is situated. Pressing twice reports a description or example of that character. Pressing three times reports the numeric value of the character in decimal and hexadecimal", Gestures: []string{"kb:numpad2", "kb(laptop):NVDA+."}},
	{Class: "globalCommands.GlobalCommands", Name: "review_nextCharacter", Category: "Text review", Doc: "Moves the review cursor to the next character of the current navigator object and speaks it", Gestures: []string{"kb:numpad3", "kb(laptop):NVDA+rightArrow", "ts(text):flickRight"}},
	{Class: "globalCommands.GlobalCommands", Name: "review_endOfLine", Category: "Text review", Doc: "Moves the review cursor to the last character of the line where it is situated in the current navigator object and speaks it", Gestures: []string{"kb:shift+numpad3", "kb(laptop):NVDA+end"}},
	{Class: "globalCommands.GlobalCommands", Name: "review_startOfSelection", Category: "Text review", Doc: "Moves the review cursor to the first character of the selection, and speaks it", Gestures: []string{"kb:NVDA+alt+home"}},
	{Class: "globalCommands.GlobalCommands", Name: "review_endOfSelection", Category: "Text review", Doc: "Moves the review cursor to the last character of the selection, and speaks it", Gestures: []string{"kb:NVDA+alt+end"}},
	{Class: "globalCommands.GlobalCommands", Name: "review_currentSymbol", Category: "Text review", Doc: "Reports the symbol where the review cursor is positioned. Pressed twice, shows the symbol and the text used to speak it in browse mode"},
	{Class: "globalCommands.GlobalCommands", Name: "speechMode", Category: "Speech", Doc: "Cycles between speech modes.", Gestures: []string{"kb:NVDA+s"}},
	{Class: "globalCommands.GlobalCommands", Name: "moveToParentTreeInterceptor", Category: "System focus", Doc: "Moves the focus out of the current embedded object and into the document that contains it", Gestures: []string{"kb:NVDA+control+space"}},
	{Class: "globalCommands.GlobalCommands", Name: "toggleVirtualBufferPassThrough", Category: "Browse mode", Doc: "Toggles between browse mode and focus mode. When in focus mode, keys will pass straight through to the application, allowing you to interact directly with a control. When in browse mode, you can navigate the document with the cursor, quick navigation keys, etc.", Gestures: []string{"kb:NVDA+space"}},
	{Class: "globalCommands.GlobalCommands", Name: "quit", Category: "Miscellaneous", Doc: "Quits NVDA!", Gestures: []string{"kb:NVDA+q"}},
	{Class: "globalCommands.GlobalCommands", Name: "restart", Category: "Miscellaneous", Doc: "Restarts NVDA!"},
	{Class: "globalCommands.GlobalCommands", Name: "showGui", Category: "Miscellaneous", Doc: "Shows the NVDA menu", Gestures: []string{"kb:NVDA+n", "ts:2finger_double_tap"}},
	{Class: "globalCommands.GlobalCommands", Name: "review_sayAll", Category: "Text review", Doc: "Reads from the review cursor up to the end of the current text, moving the review cursor as it goes", Gestures: []string{"kb:numpadPlus", "kb(laptop):NVDA+shift+a", "ts(text):3finger_flickDown"}},
	{Class: "globalCommands.GlobalCommands", Name: "sayAll", Category: "System caret", Doc: "Reads from the system caret up to the end of the text, moving the caret as it goes", Gestures: []string{"kb(desktop):NVDA+downArrow", "kb(laptop):NVDA+a"}},
	{Class: "globalCommands.GlobalCommands", Name: "reportFormattingAtReview", Category: "Text review", Doc: "Reports formatting info for the current review cursor position."},
	{Class: "globalCommands.GlobalCommands", Name: "showFormattingAtReview", Category: "Text review", Doc: "Presents, in browse mode, formatting info for the current review cursor position."},
	{Class: "globalCommands.GlobalCommands", Name: "reportFormatting", Category: "Text review", Doc: "Reports formatting info for the current review cursor position. If pressed twice, presents the information in browse mode", Gestures: []string{"kb:NVDA+shift+f"}},
	{Class: "globalCommands.GlobalCommands", Name: "reportFormattingAtCaret", Category: "System caret", Doc: "Reports formatting info for the text under the caret."},
	{Class: "globalCommands.GlobalCommands", Name: "showFormattingAtCaret", Category: "System caret", Doc: "Presents, in browse mode, formatting info for the text under the caret."},
	{Class: "globalCommands.GlobalCommands", Name: "reportOrShowFormattingAtCaret", Category: "System caret", Doc: "Reports formatting info for the text under the caret. If pressed twice, presents the information in browse mode", Gestures: []string{"kb:NVDA+f"}},
	{Class: "globalCommands.GlobalCommands", Name: "reportDetailsSummary", Category: "System caret", Doc: "Report summary of any annotation details at the system caret.", Gestures: []string{"kb:NVDA+d"}},
	{Class: "globalCommands.GlobalCommands", Name: "reportCurrentFocus", Category: "System focus", Doc: "Reports the object with focus. If pressed twice, spells the information. Pressing three times spells it using character descriptions.", Gestures: []string{"kb:NVDA+tab"}},
	{Class: "globalCommands.GlobalCommands", Name: "readStatusLine", Category: "System focus", Doc: "Reads the current application status bar."},
	{Class: "globalCommands.GlobalCommands", Name: "spellStatusLine", Category: "System focus", Doc: "Spells the current application status bar."},
	{Class: "globalCommands.GlobalCommands", Name: "copyStatusLine", Category: "System focus", Doc: "Copies content of the status bar  of current application to the clipboard."},
	{Class: "globalCommands.GlobalCommands", Name: "reviewCursorToStatusLine", Category: "Object navigation", Doc: "Reads the current application status bar and moves navigator object into it."},
	{Class: "globalCommands.GlobalCommands", Name: "reportStatusLine", Category: "System focus", Doc: "Reads the current application status bar. If pressed twice, spells the information. If pressed three times, copies the status bar to the clipboard", Gestures: []string{"kb(desktop):NVDA+end", "kb(laptop):NVDA+shift+end"}},
	{Class: "globalCommands.GlobalCommands", Name: "reportFocusObjectAccelerator", Category: "System focus", Doc: "Reports the shortcut key of the currently focused object", Gestures: []string{"kb:shift+numpad2", "kb(laptop):NVDA+control+shift+."}},
	{Class: "globalCommands.GlobalCommands", Name: "toggleMouseTracking", Category: "Mouse", Doc: "Toggles the reporting of information as the mouse moves", Gestures: []string{"kb:NVDA+m"}},
	{Class: "globalCommands.GlobalCommands", Name: "toggleMouseAudioCoordinates", Category: "Mouse", Doc: "Toggles beeps that report mouse coordinates as the mouse moves"},
	{Class: "globalCommands.GlobalCommands", Name: "toggleMouseTextResolution", Category: "Mouse", Doc: "Toggles how much text will be spoken when the mouse moves"},
	{Class: "globalCommands.GlobalCommands", Name: "title", Category: "System focus", Doc: "Reports the title of the current application or foreground window. If pressed twice, spells the title. If pressed three times, copies the title to the clipboard", Gestures: []string{"kb:NVDA+t"}},
	{Class: "globalCommands.GlobalCommands", Name: "speakForeground", Category: "System focus", Doc: "Reads all controls in the active window", Gestures: []string{"kb:NVDA+b"}},
	{Class: "globalCommands.GlobalCommands", Name: "startWxInspectionTool", Category: "Tools", CategoryCtx: "script category", Doc: "Opens the WX GUI inspection tool. Used to get more information about the state of GUI components."},
	{Class: "globalCommands.GlobalCommands", Name: "navigatorObject_devInfo", Category: "Tools", CategoryCtx: "script category", Doc: "Logs information about the current navigator object which is useful to developers and activates the log viewer so the information can be examined.", Gestures: []string{"kb:NVDA+f1"}},
	{Class: "globalCommands.GlobalCommands", Name: "log_markStartThenCopy", Category: "Tools", CategoryCtx: "script category", Doc: "Mark the current end of the log as the start of the fragment to be copied to clipboard by pressing again.", Gestures: []string{"kb:NVDA+control+shift+f1"}},
	{Class: "globalCommands.GlobalCommands", Name: "openUserConfigurationDirectory", Category: "Tools", CategoryCtx: "script category", Doc: "Opens NVDA configuration directory for the current user."},
	{Class: "globalCommands.GlobalCommands", Name: "toggleProgressBarOutput", Category: "Speech", Doc: "Toggles between beeps, speech, beeps and speech, and off, for reporting progress bar updates", Gestures: []string{"kb:NVDA+u"}},
	{Class: "globalCommands.GlobalCommands", Name: "toggleReportDynamicContentChanges", Category: "Speech", Doc: "Toggles on and off the reporting of dynamic content changes, such as new text in dos console windows", Gestures: []string{"kb:NVDA+5"}},
	{Class: "globalCommands.GlobalCommands", Name: "toggleCaretMovesReviewCursor", Category: "Text review", Doc: "Toggles on and off the movement of the review cursor due to the caret moving.", Gestures: []string{"kb:NVDA+6"}},
	{Class: "globalCommands.GlobalCommands", Name: "toggleFocusMovesNavigatorObject", Category: "Object navigation", Doc: "Toggles on and off the movement of the navigator object due to focus changes", Gestures: []string{"kb:NVDA+7"}},
	{Class: "globalCommands.GlobalCommands", Name: "say_battery_status", Category: "System status", Doc: "Reports battery status and time remaining if AC is not plugged in", Gestures: []string{"kb:NVDA+shift+b"}},
	{Class: "globalCommands.GlobalCommands", Name: "passNextKeyThrough", Category: "Input", Doc: "The next key that is pressed will not be handled at all by NVDA, it will be passed directly through to Windows.", Gestures: []string{"kb:NVDA+f2"}},
	{Class: "globalCommands.GlobalCommands", Name: "reportAppModuleInfo", Category: "Tools", CategoryCtx: "script category", Doc: "Speaks the filename of the active application along with the name of the currently loaded appModule", Gestures: []string{"kb:NVDA+control+f1"}},
	{Class: "globalCommands.GlobalCommands", Name: "activateGeneralSettingsDialog", Category: "Configuration", Doc: "Shows NVDA's general settings", Gestures: []string{"kb:NVDA+control+g"}},
	{Class: "globalCommands.GlobalCommands", Name: "activateSynthesizerDialog", Category: "Configuration", Doc: "Shows the NVDA synthesizer selection dialog", Gestures: []string{"kb:NVDA+control+s"}},
	{Class: "globalCommands.GlobalCommands", Name: "activateVoiceDialog", Category: "Configuration", Doc: "Shows NVDA's speech settings", Gestures: []string{"kb:NVDA+control+v"}},
	{Class: "globalCommands.GlobalCommands", Name: "activateBrailleDisplayDialog", Category: "Configuration", Doc: "Shows the NVDA braille display selection dialog", Gestures: []string{"kb:NVDA+control+a"}},
	{Class: "globalCommands.GlobalCommands", Name: "activateBrailleSettingsDialog", Category: "Configuration", Doc: "Shows NVDA's braille settings"},
	{Class: "globalCommands.GlobalCommands", Name: "activateAudioSettingsDialog", Category: "Configuration", Doc: "Shows NVDA's audio settings", Gestures: []string{"kb:NVDA+control+u"}},
	{Class: "globalCommands.GlobalCommands", Name: "activatePrivacyAndSecuritySettings", Category: "Configuration", Doc: "Shows NVDA's privacy and security settings"},
	{Class: "globalCommands.GlobalCommands", Name: "activateVisionSettingsDialog", Category: "Configuration", Doc: "Shows NVDA's vision settings"},
	{Class: "globalCommands.GlobalCommands", Name: "activateKeyboardSettingsDialog", Category: "Configuration", Doc: "Shows NVDA's keyboard settings", Gestures: []string{"kb:NVDA+control+k"}},
	{Class: "globalCommands.GlobalCommands", Name: "activateMouseSettingsDialog", Category: "Configuration", Doc: "Shows NVDA's mouse settings", Gestures: []string{"kb:NVDA+control+m"}},
	{Class: "globalCommands.GlobalCommands", Name: "activateReviewCursorDialog", Category: "Configuration", Doc: "Shows NVDA's review cursor settings"},
	{Class: "globalCommands.GlobalCommands", Name: "activateInputCompositionDialog", Category: "Configuration", Doc: "Shows NVDA's input composition settings"},
	{Class: "globalCommands.GlobalCommands", Name: "activateObjectPresentationDialog", Category: "Configuration", Doc: "Shows NVDA's object presentation settings", Gestures: []string{"kb:NVDA+control+o"}},
	{Class: "globalCommands.GlobalCommands", Name: "activateBrowseModeDialog", Category: "Configuration", Doc: "Shows NVDA's browse mode settings", Gestures: []string{"kb:NVDA+control+b"}},
	{Class: "globalCommands.GlobalCommands", Name: "activateDocumentFormattingDialog", Category: "Configuration", Doc: "Shows NVDA's document formatting settings", Gestures: []string{"kb:NVDA+control+d"}},
	{Class: "globalCommands.GlobalCommands", Name: "activateDocumentNavigationDialog", Category: "Configuration", Doc: "Shows NVDA's document navigation settings"},
	{Class: "globalCommands.GlobalCommands", Name: "activateMathSettings", Category: "Configuration", Doc: "Shows NVDA's math settings"},
	{Class: "globalCommands.GlobalCommands", Name: "activateRemoteAccessSettings", Category: "Configuration", Doc: "Shows the Remote Access settings", DocCtx: "remote"},
	{Class: "globalCommands.GlobalCommands", Name: "activateAddonStoreSettings", Category: "Configuration", Doc: "Shows NVDA's Add-on Store settings"},
	{Class: "globalCommands.GlobalCommands", Name: "activateWindowsOCRSettings", Category: "Configuration", Doc: "Shows NVDA's Windows OCR settings"},
	{Class: "globalCommands.GlobalCommands", Name: "activateAdvancedSettings", Category: "Configuration", Doc: "Shows NVDA's Advanced settings"},
	{Class: "globalCommands.GlobalCommands", Name: "activateDefaultDictionaryDialog", Category: "Configuration", Doc: "Shows the NVDA default dictionary dialog"},
	{Class: "globalCommands.GlobalCommands", Name: "activateVoiceDictionaryDialog", Category: "Configuration", Doc: "Shows the NVDA voice-specific dictionary dialog"},
	{Class: "globalCommands.GlobalCommands", Name: "activateTemporaryDictionaryDialog", Category: "Configuration", Doc: "Shows the NVDA temporary dictionary dialog"},
	{Class: "globalCommands.GlobalCommands", Name: "activateSpeechSymbolsDialog", Category: "Configuration", Doc: "Shows the NVDA symbol pronunciation dialog"},
	{Class: "globalCommands.GlobalCommands", Name: "activateInputGesturesDialog", Category: "Configuration", Doc: "Shows the NVDA input gestures dialog"},
	{Class: "globalCommands.GlobalCommands", Name: "activateMagnifierSettingsDialog", Category: "Configuration", Doc: "Shows NVDA's magnifier settings", Gestures: []string{"kb:NVDA+control+w"}},
	{Class: "globalCommands.GlobalCommands", Name: "reportActiveConfigurationProfile", Category: "Configuration", Doc: "Reports the name of the current NVDA configuration profile"},
	{Class: "globalCommands.GlobalCommands", Name: "saveConfiguration", Category: "Configuration", Doc: "Saves the current NVDA configuration", Gestures: []string{"kb:NVDA+control+c"}},
	{Class: "globalCommands.GlobalCommands", Name: "revertConfiguration", Category: "Configuration", Doc: "Pressing once reverts the current configuration to the most recently saved state. Pressing three times resets to factory defaults.", Gestures: []string{"kb:NVDA+control+r"}},
	{Class: "globalCommands.GlobalCommands", Name: "activatePythonConsole", Category: "Tools", CategoryCtx: "script category", Doc: "Activates the NVDA Python Console, primarily useful for development", Gestures: []string{"kb:NVDA+control+z"}},
	{Class: "globalCommands.GlobalCommands", Name: "activateAddonsManager", Category: "Tools", CategoryCtx: "script category", Doc: "Activates the Add-on Store to browse and manage add-on packages for NVDA"},
	{Class: "globalCommands.GlobalCommands", Name: "toggleSpeechViewer", Category: "Tools", CategoryCtx: "script category", Doc: "Toggles the NVDA Speech viewer, a floating window that allows you to view all the text that NVDA is currently speaking"},
	{Class: "globalCommands.GlobalCommands", Name: "toggleBrailleViewer", Category: "Tools", CategoryCtx: "script category", Doc: "Toggles the NVDA Braille viewer, a floating window that allows you to view braille output, and the text equivalent for each braille character"},
	{Class: "globalCommands.GlobalCommands", Name: "braille_toggleTether", Category: "Braille", Doc: "Toggle tethering of braille between the focus and the review position", Gestures: []string{"kb:NVDA+control+t"}},
	{Class: "globalCommands.GlobalCommands", Name: "toggleBrailleMode", Category: "Braille", Doc: "Toggles braille mode", Gestures: []string{"kb:NVDA+alt+t"}},
	{Class: "globalCommands.GlobalCommands", Name: "braille_cycleReviewRoutingMovesSystemCaret", Category: "Braille", Doc: "Cycle through the braille move system caret when routing review cursor states"},
	{Class: "globalCommands.GlobalCommands", Name: "braille_toggleFocusContextPresentation", Category: "Braille", Doc: "Toggle the way context information is presented in braille"},
	{Class: "globalCommands.GlobalCommands", Name: "braille_toggleShowCursor", Category: "Braille", Doc: "Toggle the braille cursor on and off"},
	{Class: "globalCommands.GlobalCommands", Name: "braille_toggleSpeakOnRouting", Category: "Braille", Doc: "Toggles speaking the character under the cursor when routing cursor in text"},
	{Class: "globalCommands.GlobalCommands", Name: "toggleSpeakingOnNavigatingByUnit", Category: "Braille", Doc: "Toggles on and off speaking when navigating by lines or paragraph with braille"},
	{Class: "globalCommands.GlobalCommands", Name: "braille_cycleCursorShape", Category: "Braille", Doc: "Cycle through the braille cursor shapes"},
	{Class: "globalCommands.GlobalCommands", Name: "braille_cycleShowMessages", Category: "Braille", Doc: "Cycle through the braille show messages modes"},
	{Class: "globalCommands.GlobalCommands", Name: "braille_cycleShowSelection", Category: "Braille", Doc: "Cycle through the braille show selection states"},
	{Class: "globalCommands.GlobalCommands", Name: "braille_cycleUnicodeNormalization", Category: "Braille", Doc: "Cycle through the braille Unicode normalization states"},
	{Class: "globalCommands.GlobalCommands", Name: "reportClipboardText", Category: "System status", Doc: "Reports the text on the Windows clipboard. Pressing twice spells this information. Pressing three times spells it using character descriptions.", Gestures: []string{"kb:NVDA+c"}},
	{Class: "globalCommands.GlobalCommands", Name: "review_markStartForCopy", Category: "Text review", Doc: "Marks the current position of the review cursor as the start of text to be selected or copied", Gestures: []string{"kb:NVDA+f9"}},
	{Class: "globalCommands.GlobalCommands", Name: "review_moveToStartMarkedForCopy", Category: "Text review", Doc: "Move the review cursor to the position marked as the start of text to be selected or copied", Gestures: []string{"kb:NVDA+shift+F9"}},
	{Class: "globalCommands.GlobalCommands", Name: "review_copy", Category: "Text review", Doc: "If pressed once, the text from the previously set start marker up to and including the current position of the review cursor is selected. If pressed twice, the text is copied to the clipboard", Gestures: []string{"kb:NVDA+f10"}},
	{Class: "globalCommands.GlobalCommands", Name: "braille_scrollBack", Category: "Braille", Doc: "Scrolls the braille display back"},
	{Class: "globalCommands.GlobalCommands", Name: "braille_scrollForward", Category: "Braille", Doc: "Scrolls the braille display forward"},
	{Class: "globalCommands.GlobalCommands", Name: "braille_routeTo", Category: "Braille", Doc: "Routes the cursor to or activates the object under this braille cell"},
	{Class: "globalCommands.GlobalCommands", Name: "braille_reportFormatting", Category: "Braille", Doc: "Reports formatting info for the text under this braille cell"},
	{Class: "globalCommands.GlobalCommands", Name: "braille_selectRange", Category: "Braille", Doc: "Selects the text from the first up to the last braille cell"},
	{Class: "globalCommands.GlobalCommands", Name: "braille_previousLine", Category: "Braille", Doc: "Moves the braille display to the previous line"},
	{Class: "globalCommands.GlobalCommands", Name: "braille_nextLine", Category: "Braille", Doc: "Moves the braille display to the next line"},
	{Class: "globalCommands.GlobalCommands", Name: "braille_dots", Category: "Braille", Doc: "Inputs braille dots via the braille keyboard", Gestures: []string{"bk:dots"}},
	{Class: "globalCommands.GlobalCommands", Name: "braille_toFocus", Category: "Braille", Doc: "Moves the braille display to the current focus"},
	{Class: "globalCommands.GlobalCommands", Name: "braille_eraseLastCell", Category: "Braille", Doc: "Erases the last entered braille cell or character", Gestures: []string{"bk:dot7"}},
	{Class: "globalCommands.GlobalCommands", Name: "braille_enter", Category: "Braille", Doc: "Translates any braille input and presses the enter key", Gestures: []string{"bk:dot8"}},
	{Class: "globalCommands.GlobalCommands", Name: "braille_translate", Category: "Braille", Doc: "Translates any braille input", Gestures: []string{"bk:dot7+dot8"}},
	{Class: "globalCommands.GlobalCommands", Name: "braille_toggleShift", Category: "Emulated system keyboard keys", Doc: "Virtually toggles the shift key to emulate a keyboard shortcut with braille input"},
	{Class: "globalCommands.GlobalCommands", Name: "braille_toggleControl", Category: "Emulated system keyboard keys", Doc: "Virtually toggles the control key to emulate a keyboard shortcut with braille input"},
	{Class: "globalCommands.GlobalCommands", Name: "braille_toggleAlt", Category: "Emulated system keyboard keys", Doc: "Virtually toggles the alt key to emulate a keyboard shortcut with braille input"},
	{Class: "globalCommands.GlobalCommands", Name: "braille_toggleWindows", Category: "Emulated system keyboard keys", Doc: "Virtually toggles the left windows key to emulate a keyboard shortcut with braille input"},
	{Class: "globalCommands.GlobalCommands", Name: "braille_toggleNVDAKey", Category: "Emulated system keyboard keys", Doc: "Virtually toggles the NVDA key to emulate a keyboard shortcut with braille input"},
	{Class: "globalCommands.GlobalCommands", Name: "braille_toggleControlShift", Category: "Emulated system keyboard keys", Doc: "Virtually toggles the control and shift keys to emulate a keyboard shortcut with braille input"},
	{Class: "globalCommands.GlobalCommands", Name: "braille_toggleAltShift", Category: "Emulated system keyboard keys", Doc: "Virtually toggles the alt and shift keys to emulate a keyboard shortcut with braille input"},
	{Class: "globalCommands.GlobalCommands", Name: "braille_toggleWindowsShift", Category: "Emulated system keyboard keys", Doc: "Virtually toggles the left windows and shift keys to emulate a keyboard shortcut with braille input"},
	{Class: "globalCommands.GlobalCommands", Name: "braille_toggleNVDAKeyShift", Category: "Emulated system keyboard keys", Doc: "Virtually toggles the NVDA and shift keys to emulate a keyboard shortcut with braille input"},
	{Class: "globalCommands.GlobalCommands", Name: "braille_toggleControlAlt", Category: "Emulated system keyboard keys", Doc: "Virtually toggles the control and alt keys to emulate a keyboard shortcut with braille input"},
	{Class: "globalCommands.GlobalCommands", Name: "braille_toggleControlAltShift", Category: "Emulated system keyboard keys", Doc: "Virtually toggles the control, alt, and shift keys to emulate a keyboard shortcut with braille input"},
	{Class: "globalCommands.GlobalCommands", Name: "reloadPlugins", Category: "Tools", CategoryCtx: "script category", Doc: "Reloads app modules and global plugins without restarting NVDA, which can be Useful for developers", Gestures: []string{"kb:NVDA+control+f3"}},
	{Class: "globalCommands.GlobalCommands", Name: "reportLinkDestination", Category: "Tools", CategoryCtx: "script category", Doc: "Report the destination URL of the link at the position of caret or focus. If pressed twice, shows the URL in a window for easier review.", Gestures: []string{"kb:NVDA+k"}},
	{Class: "globalCommands.GlobalCommands", Name: "reportLinkDestinationInWindow", Category: "Tools", CategoryCtx: "script category", Doc: "Displays the destination URL of the link at the position of caret or focus in a window, instead of just speaking it. May be preferred by braille users."},
	{Class: "globalCommands.GlobalCommands", Name: "navigatorObject_nextInFlow", Category: "Object navigation", Doc: "Moves to the next object in a flattened view of the object navigation hierarchy", Gestures: []string{"ts(object):flickright", "kb:NVDA+numpad3", "kb(laptop):shift+NVDA+]"}},
	{Class: "globalCommands.GlobalCommands", Name: "navigatorObject_previousInFlow", Category: "Object navigation", Doc: "Moves to the previous object in a flattened view of the object navigation hierarchy", Gestures: []string{"ts(object):flickleft", "kb:NVDA+numpad9", "kb(laptop):shift+NVDA+["}},
	{Class: "globalCommands.GlobalCommands", Name: "toggleTouchSupport", Category: "Touch screen", Doc: "Toggles the support of touch interaction", Gestures: []string{"kb:NVDA+control+alt+t"}},
	{Class: "globalCommands.GlobalCommands", Name: "touch_changeMode", Category: "Touch screen", Doc: "Cycles between available touch modes", Gestures: []string{"ts:3finger_tap"}},
	{Class: "globalCommands.GlobalCommands", Name: "touch_newExplore", Category: "Touch screen", Doc: "Reports the object and content directly under your finger", Gestures: []string{"ts:tap", "ts:hoverDown"}},
	{Class: "globalCommands.GlobalCommands", Name: "touch_explore", Category: "Touch screen", Doc: "Reports the new object or content under your finger if different to where your finger was last", Gestures: []string{"ts:hover"}},
	{Class: "globalCommands.GlobalCommands", Name: "touch_rightClick", Category: "Touch screen", Doc: "Clicks the right mouse button at the current touch position. This is generally used to activate a context menu.", Gestures: []string{"ts:tapAndHold"}},
	{Class: "globalCommands.GlobalCommands", Name: "activateConfigProfilesDialog", Category: "Configuration profiles", Doc: "Shows the NVDA Configuration Profiles dialog", Gestures: []string{"kb:NVDA+control+p"}},
	{Class: "globalCommands.GlobalCommands", Name: "toggleConfigProfileTriggers", Category: "Configuration", Doc: "Toggles disabling of all configuration profile triggers. Disabling remains in effect until NVDA is restarted"},
	{Class: "globalCommands.GlobalCommands", Name: "interactWithMath", Category: "Math navigation", Doc: "Begins interaction with math content", Gestures: []string{"kb:NVDA+alt+m"}},
	{Class: "globalCommands.GlobalCommands", Name: "recognizeWithUwpOcr", Category: "Miscellaneous", Doc: "Recognizes the content of the current navigator object with Windows OCR", Gestures: []string{"kb:NVDA+r"}},
	{Class: "globalCommands.GlobalCommands", Name: "cycleOcrLanguage", Category: "Miscellaneous", Doc: "Cycles through the available languages for Windows OCR"},
	{Class: "globalCommands.GlobalCommands", Name: "toggleAutomaticRefreshOfRecogResult", Category: "Miscellaneous", Doc: "Toggle periodical refresh of a Windows OCR result"},
	{Class: "globalCommands.GlobalCommands", Name: "toggleReportCLDR", Category: "Speech", Doc: "Toggles on and off the reporting of CLDR characters, such as emojis"},
	{Class: "globalCommands.GlobalCommands", Name: "speech_cycleUnicodeNormalization", Category: "Speech", Doc: "Cycle through the speech Unicode normalization states"},
	{Class: "globalCommands.GlobalCommands", Name: "toggleScreenCurtain", Category: "Miscellaneous", Doc: "Toggles the state of the screen curtain, enable to make the screen black or disable to show the contents of the screen. Pressed once, screen curtain is enabled until you restart NVDA. Pressed twice, screen curtain is enabled until you disable it", Gestures: []string{"kb:NVDA+control+escape"}},
	{Class: "globalCommands.GlobalCommands", Name: "reportScreenCurtainState", Category: "Miscellaneous", Doc: "Reports the state of the screen curtain."},
	{Class: "globalCommands.GlobalCommands", Name: "toggleMagnifier", Category: "Magnifier", Doc: "Toggle the magnifier on and off", Gestures: []string{"kb:NVDA+shift+w"}},
	{Class: "globalCommands.GlobalCommands", Name: "zoomIn", Category: "Magnifier", Doc: "Increase the magnification level, or start the magnifier", Gestures: []string{"kb:NVDA+shift+="}},
	{Class: "globalCommands.GlobalCommands", Name: "zoomOut", Category: "Magnifier", Doc: "Decrease the magnification level", Gestures: []string{"kb:NVDA+shift+-"}},
	{Class: "globalCommands.GlobalCommands", Name: "panLeft", Category: "Magnifier", Doc: "Pan the magnified view left", Gestures: []string{"kb:nvda+alt+leftArrow"}},
	{Class: "globalCommands.GlobalCommands", Name: "panRight", Category: "Magnifier", Doc: "Pan the magnified view right", Gestures: []string{"kb:nvda+alt+rightArrow"}},
	{Class: "globalCommands.GlobalCommands", Name: "panUp", Category: "Magnifier", Doc: "Pan the magnified view up", Gestures: []string{"kb:nvda+alt+upArrow"}},
	{Class: "globalCommands.GlobalCommands", Name: "panDown", Category: "Magnifier", Doc: "Pan the magnified view down", Gestures: []string{"kb:nvda+alt+downArrow"}},
	{Class: "globalCommands.GlobalCommands", Name: "panToLeftEdge", Category: "Magnifier", Doc: "Pan the magnified view to left edge", Gestures: []string{"kb:nvda+shift+alt+leftArrow"}},
	{Class: "globalCommands.GlobalCommands", Name: "panToRightEdge", Category: "Magnifier", Doc: "Pan the magnified view to right edge", Gestures: []string{"kb:nvda+shift+alt+rightArrow"}},
	{Class: "globalCommands.GlobalCommands", Name: "panToTopEdge", Category: "Magnifier", Doc: "Pan the magnified view to top edge", Gestures: []string{"kb:nvda+shift+alt+upArrow"}},
	{Class: "globalCommands.GlobalCommands", Name: "panToBottomEdge", Category: "Magnifier", Doc: "Pan the magnified view to bottom edge", Gestures: []string{"kb:nvda+shift+alt+downArrow"}},
	{Class: "globalCommands.GlobalCommands", Name: "moveMouseToView", Category: "Magnifier", Doc: "Moves the mouse cursor to the center of the magnified view"},
	{Class: "globalCommands.GlobalCommands", Name: "cycleFilters", Category: "Magnifier", Doc: "Cycle through the color filters", Gestures: []string{"kb:NVDA+shift+i"}},
	{Class: "globalCommands.GlobalCommands", Name: "toggleFollowMouse", Category: "Magnifier", Doc: "Toggle magnifier mouse tracking"},
	{Class: "globalCommands.GlobalCommands", Name: "toggleFollowSystemFocus", Category: "Magnifier", Doc: "Toggle magnifier system focus tracking"},
	{Class: "globalCommands.GlobalCommands", Name: "toggleFollowReview", Category: "Magnifier", Doc: "Toggle magnifier review cursor tracking"},
	{Class: "globalCommands.GlobalCommands", Name: "toggleFollowNavigatorObject", Category: "Magnifier", Doc: "Toggle magnifier navigator object tracking"},
	{Class: "globalCommands.GlobalCommands", Name: "toggleAllFollow", Category: "Magnifier", Doc: "Toggle all magnifier tracking settings"},
	{Class: "globalCommands.GlobalCommands", Name: "cycleTrackingModes", Category: "Magnifier", Doc: "Cycle through tracking modes"},
	{Class: "globalCommands.GlobalCommands", Name: "showEntireScreenOverview", Category: "Magnifier", Doc: "Temporarily show an overview of the entire screen", Gestures: []string{"kb:NVDA+shift+l"}},
	{Class: "globalCommands.GlobalCommands", Name: "cycleParagraphStyle", Category: "System caret", Doc: "Cycles through paragraph navigation styles"},
	{Class: "globalCommands.GlobalCommands", Name: "cycleSoundSplit", Category: "Audio", Doc: "Cycles through sound split modes", Gestures: []string{"kb:NVDA+alt+s"}},
	{Class: "globalCommands.GlobalCommands", Name: "reportCaretLanguage", Category: "System caret", Doc: "Reports the language for the text under the caret. If pressed twice, presents the information in browse mode", DocCtx: "reportLanguage"},
	{Class: "globalCommands.GlobalCommands", Name: "toggleRemoteMute", Category: "Remote Access", CategoryCtx: "remote", Doc: "Mutes or unmutes the speech coming from the remote computer", DocCtx: "remote"},
	{Class: "globalCommands.GlobalCommands", Name: "pushClipboard", Category: "Remote Access", CategoryCtx: "remote", Doc: "Sends the contents of the clipboard to the remote computer", DocCtx: "remote"},
	{Class: "globalCommands.GlobalCommands", Name: "copyRemoteLink", Category: "Remote Access", CategoryCtx: "remote", Doc: "Copies a link to the current Remote Access session to the clipboard", DocCtx: "remote"},
	{Class: "globalCommands.GlobalCommands", Name: "disconnectFromRemote", Category: "Remote Access", CategoryCtx: "remote", Doc: "Disconnects from the current Remote Access session", DocCtx: "remote"},
	{Class: "globalCommands.GlobalCommands", Name: "connectToRemote", Category: "Remote Access", CategoryCtx: "remote", Doc: "Connects to a remote computer", DocCtx: "remote"},
	{Class: "globalCommands.GlobalCommands", Name: "toggleRemoteConnection", Category: "Remote Access", CategoryCtx: "remote", Doc: "Toggles whether Remote Access is connected", DocCtx: "remote", Gestures: []string{"kb:NVDA+alt+r"}},
	{Class: "globalCommands.GlobalCommands", Name: "sendKeys", Category: "Remote Access", CategoryCtx: "remote", Doc: "Switches whether the keyboard controls the local or remote computer", DocCtx: "remote", Gestures: []string{"kb:NVDA+alt+tab"}},
	{Class: "globalCommands.GlobalCommands", Name: "sendSAS", Category: "Remote Access", CategoryCtx: "remote", Doc: "Sends control+alt+delete to the controlled computer.", DocCtx: "remote"},
	{Class: "globalCommands.GlobalCommands", Name: "repeatLastSpokenInformation", Category: "Speech", Doc: "Repeat the last spoken information. Pressing twice shows it in a browsable message.", Gestures: []string{"kb:NVDA+x"}},
	{Class: "globalCommands.GlobalCommands", Name: "copyLastSpokenInformation", Category: "Speech", Doc: "Copies the last spoken information to the clipboard.", Gestures: []string{"kb:NVDA+control+x"}},
	// browseMode.BrowseModeTreeInterceptor
	{Class: "browseMode.BrowseModeTreeInterceptor", Name: "toggleSingleLetterNav", Category: "Browse mode", Doc: "Toggles single letter navigation on and off. When on, single letter keys in browse mode jump to various kinds of elements on the page. When off, these keys are passed to the application", Gestures: []string{"kb:NVDA+shift+space"}},
	{Class: "browseMode.BrowseModeTreeInterceptor", Name: "elementsList", Category: "Browse mode", Doc: "Lists various types of elements in this document", Gestures: []string{"kb:NVDA+f7"}},
	{Class: "browseMode.BrowseModeTreeInterceptor", Name: "activatePosition", Category: "Browse mode", Doc: "Activates the current object in the document", Gestures: []string{"kb:enter", "kb:numpadEnter", "kb:space"}},
	{Class: "browseMode.BrowseModeTreeInterceptor", Name: "nextBrowseElement", Category: "Browse mode", Doc: "Selects the next element type for browse mode touch navigation", Gestures: []string{"ts(browse):flickDown"}},
	{Class: "browseMode.BrowseModeTreeInterceptor", Name: "prevBrowseElement", Category: "Browse mode", Doc: "Selects the previous element type for browse mode touch navigation", Gestures: []string{"ts(browse):flickUp"}},
	{Class: "browseMode.BrowseModeTreeInterceptor", Name: "nextSelectedElement", Category: "Browse mode", Doc: "Moves to the next element of the selected type in browse mode touch navigation", Gestures: []string{"ts(browse):flickRight"}},
	{Class: "browseMode.BrowseModeTreeInterceptor", Name: "prevSelectedElement", Category: "Browse mode", Doc: "Moves to the previous element of the selected type in browse mode touch navigation", Gestures: []string{"ts(browse):flickLeft"}},
	{Class: "browseMode.BrowseModeTreeInterceptor", Name: "nextHeading", Category: "Browse mode", Doc: "moves to the next heading", Gestures: []string{"kb:h"}},
	{Class: "browseMode.BrowseModeTreeInterceptor", Name: "previousHeading", Category: "Browse mode", Doc: "moves to the previous heading", Gestures: []string{"kb:shift+h"}},
	{Class: "browseMode.BrowseModeTreeInterceptor", Name: "nextHeading1", Category: "Browse mode", Doc: "Moves to the next heading at level {i}", DocArg: "1", Gestures: []string{"kb:1"}},
	{Class: "browseMode.BrowseModeTreeInterceptor", Name: "previousHeading1", Category: "Browse mode", Doc: "Moves to the previous heading at level {i}", DocArg: "1", Gestures: []string{"kb:shift+1"}},
	{Class: "browseMode.BrowseModeTreeInterceptor", Name: "nextHeading2", Category: "Browse mode", Doc: "Moves to the next heading at level {i}", DocArg: "2", Gestures: []string{"kb:2"}},
	{Class: "browseMode.BrowseModeTreeInterceptor", Name: "previousHeading2", Category: "Browse mode", Doc: "Moves to the previous heading at level {i}", DocArg: "2", Gestures: []string{"kb:shift+2"}},
	{Class: "browseMode.BrowseModeTreeInterceptor", Name: "nextHeading3", Category: "Browse mode", Doc: "Moves to the next heading at level {i}", DocArg: "3", Gestures: []string{"kb:3"}},
	{Class: "browseMode.BrowseModeTreeInterceptor", Name: "previousHeading3", Category: "Browse mode", Doc: "Moves to the previous heading at level {i}", DocArg: "3", Gestures: []string{"kb:shift+3"}},
	{Class: "browseMode.BrowseModeTreeInterceptor", Name: "nextHeading4", Category: "Browse mode", Doc: "Moves to the next heading at level {i}", DocArg: "4", Gestures: []string{"kb:4"}},
	{Class: "browseMode.BrowseModeTreeInterceptor", Name: "previousHeading4", Category: "Browse mode", Doc: "Moves to the previous heading at level {i}", DocArg: "4", Gestures: []string{"kb:shift+4"}},
	{Class: "browseMode.BrowseModeTreeInterceptor", Name: "nextHeading5", Category: "Browse mode", Doc: "Moves to the next heading at level {i}", DocArg: "5", Gestures: []string{"kb:5"}},
	{Class: "browseMode.BrowseModeTreeInterceptor", Name: "previousHeading5", Category: "Browse mode", Doc: "Moves to the previous heading at level {i}", DocArg: "5", Gestures: []string{"kb:shift+5"}},
	{Class: "browseMode.BrowseModeTreeInterceptor", Name: "nextHeading6", Category: "Browse mode", Doc: "Moves to the next heading at level {i}", DocArg: "6", Gestures: []string{"kb:6"}},
	{Class: "browseMode.BrowseModeTreeInterceptor", Name: "previousHeading6", Category: "Browse mode", Doc: "Moves to the previous heading at level {i}", DocArg: "6", Gestures: []string{"kb:shift+6"}},
	{Class: "browseMode.BrowseModeTreeInterceptor", Name: "nextHeading7", Category: "Browse mode", Doc: "Moves to the next heading at level {i}", DocArg: "7", Gestures: []string{"kb:7"}},
	{Class: "browseMode.BrowseModeTreeInterceptor", Name: "previousHeading7", Category: "Browse mode", Doc: "Moves to the previous heading at level {i}", DocArg: "7", Gestures: []string{"kb:shift+7"}},
	{Class: "browseMode.BrowseModeTreeInterceptor", Name: "nextHeading8", Category: "Browse mode", Doc: "Moves to the next heading at level {i}", DocArg: "8", Gestures: []string{"kb:8"}},
	{Class: "browseMode.BrowseModeTreeInterceptor", Name: "previousHeading8", Category: "Browse mode", Doc: "Moves to the previous heading at level {i}", DocArg: "8", Gestures: []string{"kb:shift+8"}},
	{Class: "browseMode.BrowseModeTreeInterceptor", Name: "nextHeading9", Category: "Browse mode", Doc: "Moves to the next heading at level {i}", DocArg: "9", Gestures: []string{"kb:9"}},
	{Class: "browseMode.BrowseModeTreeInterceptor", Name: "previousHeading9", Category: "Browse mode", Doc: "Moves to the previous heading at level {i}", DocArg: "9", Gestures: []string{"kb:shift+9"}},
	{Class: "browseMode.BrowseModeTreeInterceptor", Name: "nextTable", Category: "Browse mode", Doc: "moves to the next table", Gestures: []string{"kb:t"}},
	{Class: "browseMode.BrowseModeTreeInterceptor", Name: "previousTable", Category: "Browse mode", Doc: "moves to the previous table", Gestures: []string{"kb:shift+t"}},
	{Class: "browseMode.BrowseModeTreeInterceptor", Name: "nextLink", Category: "Browse mode", Doc: "moves to the next link", Gestures: []string{"kb:k"}},
	{Class: "browseMode.BrowseModeTreeInterceptor", Name: "previousLink", Category: "Browse mode", Doc: "moves to the previous link", Gestures: []string{"kb:shift+k"}},
	{Class: "browseMode.BrowseModeTreeInterceptor", Name: "nextVisitedLink", Category: "Browse mode", Doc: "moves to the next visited link", Gestures: []string{"kb:v"}},
	{Class: "browseMode.BrowseModeTreeInterceptor", Name: "previousVisitedLink", Category: "Browse mode", Doc: "moves to the previous visited link", Gestures: []string{"kb:shift+v"}},
	{Class: "browseMode.BrowseModeTreeInterceptor", Name: "nextUnvisitedLink", Category: "Browse mode", Doc: "moves to the next unvisited link", Gestures: []string{"kb:u"}},
	{Class: "browseMode.BrowseModeTreeInterceptor", Name: "previousUnvisitedLink", Category: "Browse mode", Doc: "moves to the previous unvisited link", Gestures: []string{"kb:shift+u"}},
	{Class: "browseMode.BrowseModeTreeInterceptor", Name: "nextFormField", Category: "Browse mode", Doc: "moves to the next form field", Gestures: []string{"kb:f"}},
	{Class: "browseMode.BrowseModeTreeInterceptor", Name: "previousFormField", Category: "Browse mode", Doc: "moves to the previous form field", Gestures: []string{"kb:shift+f"}},
	{Class: "browseMode.BrowseModeTreeInterceptor", Name: "nextList", Category: "Browse mode", Doc: "moves to the next list", Gestures: []string{"kb:l"}},
	{Class: "browseMode.BrowseModeTreeInterceptor", Name: "previousList", Category: "Browse mode", Doc: "moves to the previous list", Gestures: []string{"kb:shift+l"}},
	{Class: "browseMode.BrowseModeTreeInterceptor", Name: "nextListItem", Category: "Browse mode", Doc: "moves to the next list item", Gestures: []string{"kb:i"}},
	{Class: "browseMode.BrowseModeTreeInterceptor", Name: "previousListItem", Category: "Browse mode", Doc: "moves to the previous list item", Gestures: []string{"kb:shift+i"}},
	{Class: "browseMode.BrowseModeTreeInterceptor", Name: "nextButton", Category: "Browse mode", Doc: "moves to the next button", Gestures: []string{"kb:b"}},
	{Class: "browseMode.BrowseModeTreeInterceptor", Name: "previousButton", Category: "Browse mode", Doc: "moves to the previous button", Gestures: []string{"kb:shift+b"}},
	{Class: "browseMode.BrowseModeTreeInterceptor", Name: "nextEdit", Category: "Browse mode", Doc: "moves to the next edit field", Gestures: []string{"kb:e"}},
	{Class: "browseMode.BrowseModeTreeInterceptor", Name: "previousEdit", Category: "Browse mode", Doc: "moves to the previous edit field", Gestures: []string{"kb:shift+e"}},
	{Class: "browseMode.BrowseModeTreeInterceptor", Name: "nextFrame", Category: "Browse mode", Doc: "moves to the next frame", Gestures: []string{"kb:m"}},
	{Class: "browseMode.BrowseModeTreeInterceptor", Name: "previousFrame", Category: "Browse mode", Doc: "moves to the previous frame", Gestures: []string{"kb:shift+m"}},
	{Class: "browseMode.BrowseModeTreeInterceptor", Name: "nextSeparator", Category: "Browse mode", Doc: "moves to the next separator", Gestures: []string{"kb:s"}},
	{Class: "browseMode.BrowseModeTreeInterceptor", Name: "previousSeparator", Category: "Browse mode", Doc: "moves to the previous separator", Gestures: []string{"kb:shift+s"}},
	{Class: "browseMode.BrowseModeTreeInterceptor", Name: "nextRadioButton", Category: "Browse mode", Doc: "moves to the next radio button", Gestures: []string{"kb:r"}},
	{Class: "browseMode.BrowseModeTreeInterceptor", Name: "previousRadioButton", Category: "Browse mode", Doc: "moves to the previous radio button", Gestures: []string{"kb:shift+r"}},
	{Class: "browseMode.BrowseModeTreeInterceptor", Name: "nextComboBox", Category: "Browse mode", Doc: "moves to the next combo box", Gestures: []string{"kb:c"}},
	{Class: "browseMode.BrowseModeTreeInterceptor", Name: "previousComboBox", Category: "Browse mode", Doc: "moves to the previous combo box", Gestures: []string{"kb:shift+c"}},
	{Class: "browseMode.BrowseModeTreeInterceptor", Name: "nextCheckBox", Category: "Browse mode", Doc: "moves to the next check box", Gestures: []string{"kb:x"}},
	{Class: "browseMode.BrowseModeTreeInterceptor", Name: "previousCheckBox", Category: "Browse mode", Doc: "moves to the previous check box", Gestures: []string{"kb:shift+x"}},
	{Class: "browseMode.BrowseModeTreeInterceptor", Name: "nextGraphic", Category: "Browse mode", Doc: "moves to the next graphic", Gestures: []string{"kb:g"}},
	{Class: "browseMode.BrowseModeTreeInterceptor", Name: "previousGraphic", Category: "Browse mode", Doc: "moves to the previous graphic", Gestures: []string{"kb:shift+g"}},
	{Class: "browseMode.BrowseModeTreeInterceptor", Name: "nextBlockQuote", Category: "Browse mode", Doc: "moves to the next block quote", Gestures: []string{"kb:q"}},
	{Class: "browseMode.BrowseModeTreeInterceptor", Name: "previousBlockQuote", Category: "Browse mode", Doc: "moves to the previous block quote", Gestures: []string{"kb:shift+q"}},
	{Class: "browseMode.BrowseModeTreeInterceptor", Name: "nextNotLinkBlock", Category: "Browse mode", Doc: "skips forward past a block of links", Gestures: []string{"kb:n"}},
	{Class: "browseMode.BrowseModeTreeInterceptor", Name: "previousNotLinkBlock", Category: "Browse mode", Doc: "skips backward past a block of links", Gestures: []string{"kb:shift+n"}},
	{Class: "browseMode.BrowseModeTreeInterceptor", Name: "nextLandmark", Category: "Browse mode", Doc: "moves to the next landmark", Gestures: []string{"kb:d"}},
	{Class: "browseMode.BrowseModeTreeInterceptor", Name: "previousLandmark", Category: "Browse mode", Doc: "moves to the previous landmark", Gestures: []string{"kb:shift+d"}},
	{Class: "browseMode.BrowseModeTreeInterceptor", Name: "nextEmbeddedObject", Category: "Browse mode", Doc: "moves to the next embedded object", Gestures: []string{"kb:o"}},
	{Class: "browseMode.BrowseModeTreeInterceptor", Name: "previousEmbeddedObject", Category: "Browse mode", Doc: "moves to the previous embedded object", Gestures: []string{"kb:shift+o"}},
	{Class: "browseMode.BrowseModeTreeInterceptor", Name: "nextAnnotation", Category: "Browse mode", Doc: "moves to the next annotation", Gestures: []string{"kb:a"}},
	{Class: "browseMode.BrowseModeTreeInterceptor", Name: "previousAnnotation", Category: "Browse mode", Doc: "moves to the previous annotation", Gestures: []string{"kb:shift+a"}},
	{Class: "browseMode.BrowseModeTreeInterceptor", Name: "nextError", Category: "Browse mode", Doc: "moves to the next error", Gestures: []string{"kb:w"}},
	{Class: "browseMode.BrowseModeTreeInterceptor", Name: "previousError", Category: "Browse mode", Doc: "moves to the previous error", Gestures: []string{"kb:shift+w"}},
	{Class: "browseMode.BrowseModeTreeInterceptor", Name: "nextSlider", Category: "Browse mode", Doc: "moves to the next slider"},
	{Class: "browseMode.BrowseModeTreeInterceptor", Name: "previousSlider", Category: "Browse mode", Doc: "moves to the previous slider"},
	{Class: "browseMode.BrowseModeTreeInterceptor", Name: "nextClickable", Category: "Browse mode", Doc: "moves to the next clickable element"},
	{Class: "browseMode.BrowseModeTreeInterceptor", Name: "previousClickable", Category: "Browse mode", Doc: "moves to the previous clickable element"},
	{Class: "browseMode.BrowseModeTreeInterceptor", Name: "nextArticle", Category: "Browse mode", Doc: "moves to the next article"},
	{Class: "browseMode.BrowseModeTreeInterceptor", Name: "previousArticle", Category: "Browse mode", Doc: "moves to the previous article"},
	{Class: "browseMode.BrowseModeTreeInterceptor", Name: "nextGrouping", Category: "Browse mode", Doc: "moves to the next grouping"},
	{Class: "browseMode.BrowseModeTreeInterceptor", Name: "previousGrouping", Category: "Browse mode", Doc: "moves to the previous grouping"},
	{Class: "browseMode.BrowseModeTreeInterceptor", Name: "nextTab", Category: "Browse mode", Doc: "moves to the next tab"},
	{Class: "browseMode.BrowseModeTreeInterceptor", Name: "previousTab", Category: "Browse mode", Doc: "moves to the previous tab"},
	{Class: "browseMode.BrowseModeTreeInterceptor", Name: "nextFigure", Category: "Browse mode", Doc: "moves to the next figure"},
	{Class: "browseMode.BrowseModeTreeInterceptor", Name: "previousFigure", Category: "Browse mode", Doc: "moves to the previous figure"},
	{Class: "browseMode.BrowseModeTreeInterceptor", Name: "nextMenuItem", Category: "Browse mode", Doc: "moves to the next menu item"},
	{Class: "browseMode.BrowseModeTreeInterceptor", Name: "previousMenuItem", Category: "Browse mode", Doc: "moves to the previous menu item"},
	{Class: "browseMode.BrowseModeTreeInterceptor", Name: "nextToggleButton", Category: "Browse mode", Doc: "moves to the next toggle button"},
	{Class: "browseMode.BrowseModeTreeInterceptor", Name: "previousToggleButton", Category: "Browse mode", Doc: "moves to the previous toggle button"},
	{Class: "browseMode.BrowseModeTreeInterceptor", Name: "nextProgressBar", Category: "Browse mode", Doc: "moves to the next progress bar"},
	{Class: "browseMode.BrowseModeTreeInterceptor", Name: "previousProgressBar", Category: "Browse mode", Doc: "moves to the previous progress bar"},
	{Class: "browseMode.BrowseModeTreeInterceptor", Name: "nextMath", Category: "Browse mode", Doc: "moves to the next math formula"},
	{Class: "browseMode.BrowseModeTreeInterceptor", Name: "previousMath", Category: "Browse mode", Doc: "moves to the previous math formula"},
	{Class: "browseMode.BrowseModeTreeInterceptor", Name: "nextTextParagraph", Category: "Browse mode", Doc: "moves to the next text paragraph", Gestures: []string{"kb:p"}},
	{Class: "browseMode.BrowseModeTreeInterceptor", Name: "previousTextParagraph", Category: "Browse mode", Doc: "moves to the previous text paragraph", Gestures: []string{"kb:shift+p"}},
	{Class: "browseMode.BrowseModeTreeInterceptor", Name: "nextVerticalParagraph", Category: "Browse mode", Doc: "moves to the next vertically aligned paragraph"},
	{Class: "browseMode.BrowseModeTreeInterceptor", Name: "previousVerticalParagraph", Category: "Browse mode", Doc: "moves to the previous vertically aligned paragraph"},
	{Class: "browseMode.BrowseModeTreeInterceptor", Name: "nextSameStyle", Category: "Browse mode", Doc: "moves to the next same style text"},
	{Class: "browseMode.BrowseModeTreeInterceptor", Name: "previousSameStyle", Category: "Browse mode", Doc: "moves to the previous same style text"},
	{Class: "browseMode.BrowseModeTreeInterceptor", Name: "nextDifferentStyle", Category: "Browse mode", Doc: "moves to the next different style text"},
	{Class: "browseMode.BrowseModeTreeInterceptor", Name: "previousDifferentStyle", Category: "Browse mode", Doc: "moves to the previous different style text"},
	{Class: "browseMode.BrowseModeTreeInterceptor", Name: "nextReference", Category: "Browse mode", Doc: "moves to the next reference"},
	{Class: "browseMode.BrowseModeTreeInterceptor", Name: "previousReference", Category: "Browse mode", Doc: "moves to the previous reference"},
	// browseMode.BrowseModeDocumentTreeInterceptor
	{Class: "browseMode.BrowseModeDocumentTreeInterceptor", Name: "activateLongDesc", Category: "Browse mode", Doc: "Shows the long description at this position if one is found."},
	{Class: "browseMode.BrowseModeDocumentTreeInterceptor", Name: "moveToStartOfContainer", Category: "Browse mode", Doc: "Moves to the start of the container element, such as a list or table", Gestures: []string{"kb:shift+,"}},
	{Class: "browseMode.BrowseModeDocumentTreeInterceptor", Name: "movePastEndOfContainer", Category: "Browse mode", Doc: "Moves past the end of the container element, such as a list or table", Gestures: []string{"kb:,"}},
	{Class: "browseMode.BrowseModeDocumentTreeInterceptor", Name: "toggleScreenLayout", Category: "Browse mode", Doc: "Toggles on and off if the screen layout is preserved while rendering the document content", Gestures: []string{"kb:NVDA+v"}},
	{Class: "browseMode.BrowseModeDocumentTreeInterceptor", Name: "toggleNativeAppSelectionMode", Category: "Browse mode", Doc: "Toggles native selection mode on and off", Gestures: []string{"kb:NVDA+shift+f10"}},
	// cursorManager.CursorManager
	{Class: "cursorManager.CursorManager", Name: "find", Category: "Browse mode", Doc: "find a text string from the current cursor position", Gestures: []string{"kb:NVDA+Control+f"}},
	{Class: "cursorManager.CursorManager", Name: "findNext", Category: "Browse mode", Doc: "find the next occurrence of the previously entered text string from the current cursor's position", Gestures: []string{"kb:NVDA+f3"}},
	{Class: "cursorManager.CursorManager", Name: "findPrevious", Category: "Browse mode", Doc: "find the previous occurrence of the previously entered text string from the current cursor's position", Gestures: []string{"kb:NVDA+shift+f3"}},
	// documentBase.DocumentWithTableNavigation
	{Class: "documentBase.DocumentWithTableNavigation", Name: "nextRow", Category: "Miscellaneous", Doc: "moves to the next table row", Gestures: []string{"kb:control+alt+downArrow"}},
	{Class: "documentBase.DocumentWithTableNavigation", Name: "previousRow", Category: "Miscellaneous", Doc: "moves to the previous table row", Gestures: []string{"kb:control+alt+upArrow"}},
	{Class: "documentBase.DocumentWithTableNavigation", Name: "nextColumn", Category: "Miscellaneous", Doc: "moves to the next table column", Gestures: []string{"kb:control+alt+rightArrow"}},
	{Class: "documentBase.DocumentWithTableNavigation", Name: "previousColumn", Category: "Miscellaneous", Doc: "moves to the previous table column", Gestures: []string{"kb:control+alt+leftArrow"}},
	{Class: "documentBase.DocumentWithTableNavigation", Name: "firstRow", Category: "Miscellaneous", Doc: "moves to the first table row", Gestures: []string{"kb:control+alt+pageUp"}},
	{Class: "documentBase.DocumentWithTableNavigation", Name: "lastRow", Category: "Miscellaneous", Doc: "moves to the last table row", Gestures: []string{"kb:control+alt+pageDown"}},
	{Class: "documentBase.DocumentWithTableNavigation", Name: "firstColumn", Category: "Miscellaneous", Doc: "moves to the first table column", Gestures: []string{"kb:control+alt+home"}},
	{Class: "documentBase.DocumentWithTableNavigation", Name: "lastColumn", Category: "Miscellaneous", Doc: "moves to the last table column", Gestures: []string{"kb:control+alt+end"}},
	{Class: "documentBase.DocumentWithTableNavigation", Name: "sayAllRow", Category: "Miscellaneous", Doc: "Reads the row horizontally from the current cell rightwards to the last cell in the row.", Gestures: []string{"kb:NVDA+control+alt+rightArrow"}},
	{Class: "documentBase.DocumentWithTableNavigation", Name: "sayAllColumn", Category: "Miscellaneous", Doc: "Reads the column vertically from the current cell downwards to the last cell in the column.", Gestures: []string{"kb:NVDA+control+alt+downArrow"}},
	{Class: "documentBase.DocumentWithTableNavigation", Name: "speakRow", Category: "Miscellaneous", Doc: "Reads the current row horizontally from left to right without moving the system caret.", Gestures: []string{"kb:NVDA+control+alt+leftArrow"}},
	{Class: "documentBase.DocumentWithTableNavigation", Name: "speakColumn", Category: "Miscellaneous", Doc: "Reads the current column vertically from top to bottom without moving the system caret.", Gestures: []string{"kb:NVDA+control+alt+upArrow"}},
	{Class: "documentBase.DocumentWithTableNavigation", Name: "toggleIncludeLayoutTables", Category: "Miscellaneous", Doc: "Toggles on and off the inclusion of layout tables in browse mode"},
	// virtualBuffers.VirtualBuffer
	{Class: "virtualBuffers.VirtualBuffer", Name: "refreshBuffer", Category: "Browse mode", Doc: "Refreshes the document content", Gestures: []string{"kb:NVDA+f5"}},
}
