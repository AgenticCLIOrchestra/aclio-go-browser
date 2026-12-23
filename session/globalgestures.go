package session

import (
	"slices"
	"strings"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/nvdalocale"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// globalCommands' scripts NVDA ships without a key whose feature is
// simulated (preset.NVDAGlobalScripts), which a user gives keys in NVDA's
// Input Gestures dialog (gestures.ini's [globalCommands.GlobalCommands]) and
// preset.NVDASettings.Gestures binds here. A setting's script changes it and
// says its own message through ui.message, as globalCommands.py has them;
// the others report something or open a settings panel (globalreport.go).
// Those marked speakOnDemand speak in on-demand speech mode too
// (preset.NVDAGlobalScriptSpeaksOnDemand).

// boundGlobalScript is the globalCommands script k is bound to in st's
// settings (Gestures), if any.
func boundGlobalScript(st *nvdaState, k key) (string, bool) {
	script, ok := boundScript(st, k)
	if !ok || !preset.IsNVDAGlobalScript(script) {
		return "", false
	}
	return script, true
}

// nvdaBrowseScriptKeys are the keys browse mode's document binds that
// nvdaBrowseCommandDocs and quickNavKeys leave out (browseMode's
// BrowseModeTreeInterceptor and BrowseModeDocumentTreeInterceptor gestures,
// cursorManager's): NVDA asks it before its global commands.
var nvdaBrowseScriptKeys = func() map[string]bool {
	m := map[string]bool{}
	for _, g := range []string{
		"escape", "control+enter", "control+numpadEnter", "shift+enter", "shift+numpadEnter",
		"control+shift+enter", "control+shift+numpadEnter", "alt+enter", "alt+numpadEnter",
		"applications", "shift+applications", "shift+f10", "tab", "shift+tab",
		"pageUp", "pageDown", "upArrow", "downArrow", "leftArrow", "rightArrow",
		"control+leftArrow", "control+rightArrow", "control+upArrow", "control+downArrow",
		"home", "end", "control+home", "control+end",
		"shift+rightArrow", "shift+leftArrow", "shift+control+rightArrow", "shift+control+leftArrow",
		"shift+downArrow", "shift+upArrow", "shift+pageDown", "shift+pageUp",
		"shift+control+downArrow", "shift+control+upArrow", "shift+end", "shift+home",
		"shift+control+end", "shift+control+home", "control+a", "control+c",
		"alt+upArrow", "alt+downArrow",
	} {
		m[gestureID(parseKey(g))] = true
	}
	return m
}()

// browseBinds reports whether NVDA's browse mode document has a script of
// its own for k, a key as its keyboard layout reads it: a quick navigation
// letter, a container key, a command (nvdaBrowseCommandDocs) or a cursor
// key.
func browseBinds(k key) bool {
	if name := strings.ToLower(k.base); k.isChar() && quickNavKeys[name].match != nil {
		return true
	}
	if _, ok := containerKeyOf(k); ok {
		return true
	}
	id := gestureID(k)
	if _, ok := commandDocIndex().browse[id]; ok {
		return true
	}
	return nvdaBrowseScriptKeys[id]
}

// globalScriptRuns reports whether a key bound to a globalCommands script
// runs it in mode (the mode NVDA is in, or was in before input help),
// pressed being the key as pressed, k as its keyboard layout reads it.
// NVDA's scriptHandler asks the browse mode document first, then the focus
// object, globalCommands last: in browse mode, a key the document binds
// keeps its script, and a character key with none is trapped (a beep) with
// TrapNonCommandGestures on, getAlternativeScript giving it
// trapNonCommandGesture; with single letter navigation off it gives none
// for a character key, which goes on to the global binding. In focus mode, a
// focused text field's caret scripts (editableText's) keep their keys.
func globalScriptRuns(a *announcer, st *nvdaState, pressed, k key, mode action.NVDAMode) bool {
	browse := (mode == action.NVDAModeBrowse || mode == action.NVDAModeReview && st.before == action.NVDAModeBrowse) &&
		a.cdp != nil && !st.noDoc
	if browse {
		if !pressed.ctrl && !pressed.alt && !pressed.meta && !pressed.nvda && (singleChar(pressed) || pressed.base == "Space") {
			// gesture.isCharacter
			if st.letterNavOff {
				return true
			}
			return !browseBinds(k) && !nvdaSettingsOf(st).TrapNonCommandGestures
		}
		return !browseBinds(k)
	}
	if a.cdp != nil && !st.noDoc {
		// The browse mode document is asked first even in focus mode, and
		// keeps the scripts marked ignoreTreeInterceptorPassThrough:
		// disablePassThrough (Escape) and elementsList (NVDA+F7).
		if id := gestureID(k); id == "escape" || id == "nvda+f7" {
			return false
		}
	}
	if a.cdp != nil && preset.NVDAEditable(a.last) {
		if kind := editKindOf(k); kind != editNone && kind != editChar {
			return false
		}
	}
	return true
}

// globalScriptDoc is script's description, as input help says it, in loc
// (in its translation context: reportCaretLanguage's is pgettext's
// "reportLanguage").
func globalScriptDoc(loc *nvdalocale.Locale, script string) string {
	return nvdalocale.T(loc, preset.NVDAGlobalScriptDocContext(script), preset.NVDAGlobalScriptDoc(script))
}

// nvdaOnOffScripts are NVDAGlobalScripts that toggle a setting on and off,
// with their messages as on, off.
var nvdaOnOffScripts = map[string]struct {
	field   func(*preset.NVDASettings) *bool
	on, off string
}{
	"toggleReportFontName": {func(s *preset.NVDASettings) *bool { return &s.ReportFontName }, "report font name on", "report font name off"},
	"toggleReportFontSize": {func(s *preset.NVDASettings) *bool { return &s.ReportFontSize }, "report font size on", "report font size off"},
	"toggleReportSuperscriptsAndSubscripts": {func(s *preset.NVDASettings) *bool { return &s.ReportSuperscriptsAndSubscripts },
		"report superscripts and subscripts on", "report superscripts and subscripts off"},
	"toggleReportRevisions":       {func(s *preset.NVDASettings) *bool { return &s.ReportRevisions }, "report revisions on", "report revisions off"},
	"toggleReportHighlightedText": {func(s *preset.NVDASettings) *bool { return &s.ReportHighlight }, "report highlighted on", "report highlighted off"},
	"toggleReportColor":           {func(s *preset.NVDASettings) *bool { return &s.ReportColor }, "report colors on", "report colors off"},
	"toggleReportAlignment":       {func(s *preset.NVDASettings) *bool { return &s.ReportAlignment }, "report alignment on", "report alignment off"},
	"toggleignoreBlankLinesForReportLineIndentation": {func(s *preset.NVDASettings) *bool { return &s.IgnoreBlankLinesForRLI },
		"Ignore blank lines for line indentation reporting on", "Ignore blank lines for line indentation reporting off"},
	"toggleReportParagraphIndentation": {func(s *preset.NVDASettings) *bool { return &s.ReportParagraphIndentation },
		"report paragraph indentation on", "report paragraph indentation off"},
	"toggleReportTables": {func(s *preset.NVDASettings) *bool { return &s.ReportTables }, "report tables on", "report tables off"},
	"toggleReportTableCellCoords": {func(s *preset.NVDASettings) *bool { return &s.ReportTableCellCoords },
		"report table cell coordinates on", "report table cell coordinates off"},
	"toggleReportLinks":       {func(s *preset.NVDASettings) *bool { return &s.ReportLinks }, "report links on", "report links off"},
	"toggleReportLinkType":    {func(s *preset.NVDASettings) *bool { return &s.ReportLinkType }, "Report link type on", "Report link type off"},
	"toggleReportGraphics":    {func(s *preset.NVDASettings) *bool { return &s.ReportGraphics }, "report graphics on", "report graphics off"},
	"toggleReportLists":       {func(s *preset.NVDASettings) *bool { return &s.ReportLists }, "report lists on", "report lists off"},
	"toggleReportHeadings":    {func(s *preset.NVDASettings) *bool { return &s.ReportHeadings }, "report headings on", "report headings off"},
	"toggleReportGroupings":   {func(s *preset.NVDASettings) *bool { return &s.ReportGroupings }, "report groupings on", "report groupings off"},
	"toggleReportBlockQuotes": {func(s *preset.NVDASettings) *bool { return &s.ReportBlockQuotes }, "report block quotes on", "report block quotes off"},
	"toggleReportLandmarks": {func(s *preset.NVDASettings) *bool { return &s.ReportLandmarks },
		"report landmarks and regions on", "report landmarks and regions off"},
	"toggleReportArticles":  {func(s *preset.NVDASettings) *bool { return &s.ReportArticles }, "report articles on", "report articles off"},
	"toggleReportFrames":    {func(s *preset.NVDASettings) *bool { return &s.ReportFrames }, "report frames on", "report frames off"},
	"toggleReportClickable": {func(s *preset.NVDASettings) *bool { return &s.ReportClickable }, "report if clickable on", "report if clickable off"},
	"toggleReportFigures": {func(s *preset.NVDASettings) *bool { return &s.ReportFigures },
		"report figures and captions on", "report figures and captions off"},
	"toggleDelayedCharacterDescriptions": {func(s *preset.NVDASettings) *bool { return &s.DelayedCharacterDescriptions },
		"delayed character descriptions on", "delayed character descriptions off"},
	"toggleReportCLDR": {func(s *preset.NVDASettings) *bool { return &s.CLDRSymbols }, "report CLDR characters on", "report CLDR characters off"},
	// reviewCursor.simpleReviewMode: object navigation walks the plain tree
	// with it off (review.go).
	"toggleSimpleReviewMode": {func(s *preset.NVDASettings) *bool { return &s.SimpleReviewMode }, "Simple review mode on", "Simple review mode off"},
	// mouse.audioCoordinatesOnMouseMove: the beep as the pointer moves
	// (mouse.go).
	"toggleMouseAudioCoordinates": {func(s *preset.NVDASettings) *bool { return &s.AudioCoordinatesOnMouseMove },
		"Mouse audio coordinates on", "Mouse audio coordinates off"},
}

// nvdaInertOnOffScripts are NVDAGlobalScripts that toggle one of
// preset.NVDAInertSettings, with their messages as on, off: the setting
// changes nothing said in a page, only the message is heard.
var nvdaInertOnOffScripts = map[string]struct {
	key     preset.NVDAInertSetting
	on, off string
}{
	"toggleReportEmphasis":    {preset.NVDAReportEmphasis, "report emphasis on", "report emphasis off"},
	"toggleReportStyle":       {preset.NVDAReportStyle, "report style on", "report style off"},
	"toggleReportPage":        {preset.NVDAReportPage, "report pages on", "report pages off"},
	"toggleReportLineNumber":  {preset.NVDAReportLineNumber, "report line numbers on", "report line numbers off"},
	"toggleReportLineSpacing": {preset.NVDAReportLineSpacing, "report line spacing on", "report line spacing off"},
	"toggleReportComments":    {preset.NVDAReportComments, "report comments on", "report comments off"},
}

// The cycles' values, in the order the scripts go through them, with their
// display strings (configFlags' and textInfos' labels, and their contexts).
var (
	nvdaLineIndentationCycle = []preset.NVDALineIndentation{
		preset.NVDAIndentationOff, preset.NVDAIndentationSpeech, preset.NVDAIndentationTones, preset.NVDAIndentationBoth,
	}
	nvdaLineIndentationLabels = []string{"Off", "Speech", "Tones", "Both Speech and Tones"} // "line indentation setting"
	nvdaTableHeadersCycle     = []preset.NVDATableHeaders{
		preset.NVDATableHeadersOff, preset.NVDATableHeadersRowsAndColumns, preset.NVDATableHeadersRows, preset.NVDATableHeadersColumns,
	}
	nvdaTableHeadersLabels = []string{"Off", "Rows and columns", "Rows", "Columns"}
	nvdaSpellingLabels     = []string{"Off", "Speech", "Sound", "Speech and sound"} // "reportSpellingErrorsSetting"
	nvdaFontAttributeMsgs  = []string{
		"Do not report font attributes", "Speak font attributes", "Braille font attributes", "Speak and braille font attributes",
	}
	// textInfos.MOUSE_TEXT_RESOLUTION_UNITS, labelled by unitLabels.
	nvdaMouseUnitCycle = []preset.NVDAMouseTextUnit{
		preset.NVDAMouseCharacter, preset.NVDAMouseWord, preset.NVDAMouseLine, preset.NVDAMouseParagraph,
	}
	// ParagraphNavigationFlag without DEFAULT, which nextParagraphStyle
	// skips as it wraps.
	nvdaParagraphStyleCycle = []preset.NVDAParagraphStyle{
		preset.NVDAParagraphApplication, preset.NVDAParagraphSingleLineBreak, preset.NVDAParagraphMultiLineBreak,
	}
	nvdaParagraphStyleLabels = []string{"Handled by application", "Single line break", "Multi line break"}
	// ReportCellBorders' display strings, by value (off, styles, both).
	nvdaCellBordersLabels = []string{"Off", "Styles", "Both Colors and Styles"}
	// BoolFlag's values (DEFAULT, DISABLED, ENABLED), and the display
	// strings of the last two (BoolFlag's _displayStringLabels).
	nvdaBoolFlagCycle  = []preset.NVDABoolFlag{preset.NVDABoolFlagDefault, preset.NVDABoolFlagDisabled, preset.NVDABoolFlagEnabled}
	nvdaBoolFlagLabels = []string{"", "Disabled", "Enabled"}
	// ShowMessages' display strings, in NVDABrailleShowMessagesValues'
	// order.
	nvdaBrailleShowMessagesLabels = []string{"Disabled", "Use timeout", "Show indefinitely"}
)

// cycleIndex is the index of v in values, or of dflt when v isn't there
// ("" being the default).
func cycleIndex[T comparable](values []T, v, dflt T) int {
	for i, x := range values {
		if x == v {
			return i
		}
	}
	for i, x := range values {
		if x == dflt {
			return i
		}
	}
	return 0
}

// runGlobalScript runs script, one of preset.NVDAGlobalScripts, as
// globalCommands does, in mode (the mode NVDA is in), repeats being the
// presses of the same key just before (getLastScriptRepeatCount): a
// setting's script changes its setting and says its message, the others
// report what they report (runGlobalReport). It returns the result for the
// agent.
func runGlobalScript(a *announcer, st *nvdaState, script string, mode action.NVDAMode, repeats int) (string, error) {
	switch script {
	case "braille_reportFormatting", "braille_selectRange":
		// A keyboard key has no braille cells (gesture.cellIndexes): the
		// script returns at once.
		return "NVDA ran " + script + ", the script NVDASettings.Gestures binds this key to, but a keyboard key presses no braille cell, so it did nothing (a braille display's routing keys run it: braille:reportFormattingN, braille:routingN+routingM). The key didn't reach the page.", nil
	}
	if mods, ok := preset.NVDABrailleToggleModifiers(script); ok {
		// braille.input.handler.toggleModifiers, whether a display is
		// connected or not.
		return "NVDA ran " + script + ", the script NVDASettings.Gestures binds this key to; the key didn't reach the page. " + nvdaBrailleToggleModifiers(a, mods), nil
	}
	if !preset.IsNVDAGlobalSettingScript(script) {
		if preset.NVDAGlobalScriptSpeaksOnDemand(script) {
			var result string
			var err error
			onDemand(st, func() { result, err = runGlobalReport(a, st, script, mode, repeats) })
			return result, err
		}
		return runGlobalReport(a, st, script, mode, repeats)
	}
	return runGlobalSetting(a, st, script), nil
}

// runGlobalSetting runs script, one of preset.NVDAGlobalScripts that change
// a setting: it changes it and says its message.
func runGlobalSetting(a *announcer, st *nvdaState, script string) string {
	s := &st.settings
	loc := localeOf(a)
	say := func(msg string) { messageNVDA(a, msg) }
	done := "NVDA ran " + script + ", the script NVDASettings.Gestures binds this key to, and said the setting's new state; the key didn't reach the page."
	if t, ok := nvdaOnOffScripts[script]; ok {
		if script == "toggleReportLinkType" && !s.ReportLinks {
			say(tr(a, "The report links setting must be enabled to toggle report link type"))
			return "NVDA left report link type as it was: report links is off. The key didn't reach the page."
		}
		f := t.field(s)
		*f = !*f
		if *f {
			say(tr(a, t.on))
		} else {
			say(tr(a, t.off))
		}
		return done
	}
	if t, ok := nvdaInertOnOffScripts[script]; ok {
		if preset.NVDAInertOf(*s, t.key) == 0 {
			preset.SetNVDAInert(s, t.key, 1)
			say(tr(a, t.on))
		} else {
			preset.SetNVDAInert(s, t.key, 0)
			say(tr(a, t.off))
		}
		return done
	}
	switch script {
	case "braille_toggleSpeakOnRouting", "toggleSpeakingOnNavigatingByUnit", "braille_cycleShowMessages":
		// @gui.blockAction.when(BRAILLE_MODE_SPEECH_OUTPUT): with the braille
		// mode on speech output the script doesn't run.
		if st.brailleConf.speechOutput {
			say(tr(a, "Action unavailable while the braille mode is set to speech output"))
			return "NVDA didn't run " + script + ", the script NVDASettings.Gestures binds this key to: the braille mode is set to speech output (NVDA+Alt+T changes it), so the setting stays as it was. The key didn't reach the page."
		}
		switch script {
		case "braille_toggleSpeakOnRouting":
			s.BrailleSpeakOnRouting = !s.BrailleSpeakOnRouting
			if s.BrailleSpeakOnRouting {
				say(tr(a, "Enabled speak character when routing cursor in text"))
			} else {
				say(tr(a, "Disabled speak character when routing cursor in text"))
			}
		case "toggleSpeakingOnNavigatingByUnit":
			// toggleBooleanValue.
			s.BrailleSpeakOnNavigatingByUnit = !s.BrailleSpeakOnNavigatingByUnit
			if s.BrailleSpeakOnNavigatingByUnit {
				say(tr(a, "Speak when navigating by line or paragraph with braille on"))
			} else {
				say(tr(a, "Speak when navigating by line or paragraph with braille off"))
			}
		default:
			// ShowMessages' next value, wrapping, said by its display string.
			values := preset.NVDABrailleShowMessagesValues
			i := (slices.Index(values, preset.NVDABrailleShowMessagesOf(*s)) + 1) % len(values)
			s.BrailleShowMessages = values[i]
			say(nvdalocale.TF(loc, "", "Braille show messages %s", tr(a, nvdaBrailleShowMessagesLabels[i])))
		}
	case "braille_cycleReviewRoutingMovesSystemCaret", "braille_toggleFocusContextPresentation", "braille_toggleShowCursor",
		"braille_cycleCursorShape", "braille_cycleShowSelection":
		if st.brailleConf.speechOutput {
			say(tr(a, "Action unavailable while the braille mode is set to speech output"))
			return "NVDA didn't run " + script + ", the script NVDASettings.Gestures binds this key to: the braille mode is set to speech output (NVDA+Alt+T changes it), so the setting stays as it was. The key didn't reach the page."
		}
		return runBrailleSetting(a, st, script, done)
	case "braille_cycleUnicodeNormalization":
		// Not blocked. Default, Disabled, Enabled and back ((value % 3) + 1);
		// only Enabled normalises, from what the display shows next.
		i := (cycleIndex(nvdaBoolFlagCycle, s.BrailleUnicodeNormalization, preset.NVDABoolFlagDefault) + 1) % len(nvdaBoolFlagCycle)
		s.BrailleUnicodeNormalization = nvdaBoolFlagCycle[i]
		if i == 0 {
			say(nvdalocale.TNamed(loc, "", "Braille Unicode normalization default ({default})",
				map[string]string{"default": tr(a, nvdaBoolFlagLabels[1])}))
		} else {
			say(nvdalocale.TNamed(loc, "", "Braille Unicode normalization {state}",
				map[string]string{"state": tr(a, nvdaBoolFlagLabels[i])}))
		}
	case "toggleReportSpellingErrorsInBraille":
		// reportSpellingErrors2 ^ BRAILLE. Braille shows spelling errors
		// only with fontFormattingDisplay Tags, not its default Liblouis
		// (preset.NVDABrailleFormattingTags), from the next time a region
		// is rendered: the script itself leaves the display as it is.
		v := preset.NVDASpellingErrorFlags(*s) ^ 4
		preset.SetNVDASpellingErrorFlags(s, v)
		if v&4 != 0 {
			say(tr(a, "Report errors in braille on"))
		} else {
			say(tr(a, "Report errors in braille off"))
		}
	case "toggleReportCellBorders":
		// ReportCellBorders: off, styles, both colors and styles, and back.
		v := (preset.NVDAInertOf(*s, preset.NVDAReportCellBorders) + 1) % len(nvdaCellBordersLabels)
		preset.SetNVDAInert(s, preset.NVDAReportCellBorders, v)
		say(nvdalocale.TNamed(loc, "", "Report cell borders {mode}", map[string]string{"mode": tr(a, nvdaCellBordersLabels[v])}))
	case "toggleKeyboardLayout":
		// keyboard.keyboardLayout in the running configuration only: the
		// saved one is unchanged (NVDA+Control+R puts it back), and the
		// next key is read in the new layout (layoutKey).
		layout, name := preset.NVDAKeyboardLaptop, "laptop"
		if st.layout == preset.NVDAKeyboardLaptop {
			layout, name = preset.NVDAKeyboardDesktop, "desktop"
		}
		st.layout = layout
		// KeyboardInputGesture.LAYOUTS names it.
		say(nvdalocale.TNamed(loc, "", "{layout} layout", map[string]string{"layout": tr(a, name)}))
		return "NVDA ran " + script + ", the script NVDASettings.Gestures binds this key to: its keyboard layout is now " + name +
			" (not saved: NVDA+Control+C saves it, NVDA+Control+R goes back to the saved one), and it said so; the key didn't reach the page."
	case "toggleReportFontAttributes":
		v := (preset.NVDAFontAttributeReporting(*s) + 1) % 4
		preset.SetNVDAFontAttributeReporting(s, v)
		say(tr(a, nvdaFontAttributeMsgs[v]))
	case "toggleReportSpellingErrors":
		// The braille bit stays as it is.
		cur := preset.NVDASpellingErrorFlags(*s)
		v := (cur+1)%4 | cur&4
		preset.SetNVDASpellingErrorFlags(s, v)
		say(nvdalocale.TNamed(loc, "", "Report errors {mode}",
			map[string]string{"mode": nvdalocale.T(loc, "reportSpellingErrorsSetting", nvdaSpellingLabels[v&3])}))
	case "toggleReportLineIndentation":
		i := (cycleIndex(nvdaLineIndentationCycle, s.ReportLineIndentation, preset.NVDAIndentationOff) + 1) % len(nvdaLineIndentationCycle)
		s.ReportLineIndentation = nvdaLineIndentationCycle[i]
		say(nvdalocale.TNamed(loc, "", "Report line indentation {mode}",
			map[string]string{"mode": nvdalocale.T(loc, "line indentation setting", nvdaLineIndentationLabels[i])}))
	case "toggleReportTableHeaders":
		i := (cycleIndex(nvdaTableHeadersCycle, s.ReportTableHeaders, preset.NVDATableHeadersRowsAndColumns) + 1) % len(nvdaTableHeadersCycle)
		s.ReportTableHeaders = nvdaTableHeadersCycle[i]
		say(nvdalocale.TNamed(loc, "", "Report table headers {mode}", map[string]string{"mode": tr(a, nvdaTableHeadersLabels[i])}))
	case "cycleSpeechAutomaticLanguageSwitching":
		switch {
		case !s.AutoLanguageSwitching:
			s.AutoLanguageSwitching, s.AutoDialectSwitching = true, false
			say(tr(a, "Automatic language switching on"))
		case !s.AutoDialectSwitching:
			s.AutoDialectSwitching = true
			say(tr(a, "Automatic language and dialect switching on"))
		default:
			s.AutoLanguageSwitching, s.AutoDialectSwitching = false, false
			say(tr(a, "Automatic language switching off"))
		}
	case "toggleMouseTextResolution":
		i := (cycleIndex(nvdaMouseUnitCycle, s.MouseTextUnit, preset.NVDAMouseParagraph) + 1) % len(nvdaMouseUnitCycle)
		s.MouseTextUnit = nvdaMouseUnitCycle[i]
		say(nvdalocale.TF(loc, "", "Mouse text unit resolution %s", tr(a, string(nvdaMouseUnitCycle[i]))))
	case "speech_cycleUnicodeNormalization":
		// Default, Disabled, Enabled and back ((value % 3) + 1). Default
		// and Enabled both normalise.
		i := (cycleIndex(nvdaBoolFlagCycle, preset.NVDAUnicodeNormalization(*s), preset.NVDABoolFlagDefault) + 1) % len(nvdaBoolFlagCycle)
		preset.SetNVDAUnicodeNormalization(s, nvdaBoolFlagCycle[i])
		if i == 0 {
			// behaviorOfDefault's display string.
			say(nvdalocale.TNamed(loc, "", "Speech Unicode normalization default ({default})",
				map[string]string{"default": tr(a, nvdaBoolFlagLabels[2])}))
		} else {
			say(nvdalocale.TNamed(loc, "", "Speech Unicode normalization {state}",
				map[string]string{"state": tr(a, nvdaBoolFlagLabels[i])}))
		}
	case "cycleOcrLanguage":
		// The next of Windows OCR's languages, or its first when the one
		// set isn't one of them (none yet), named by
		// languageHandler.getLanguageDescription.
		langs := preset.NVDAOCRLanguages
		i := 0
		if j := slices.Index(langs, s.OCRLanguage); j >= 0 {
			i = (j + 1) % len(langs)
		}
		s.OCRLanguage = langs[i]
		say(languageName(loc, normalizeLang(langs[i])))
	case "toggleAutomaticRefreshOfRecogResult":
		// uwpOcr.autoRefresh; a Result document with the focus gets a
		// recognition scheduled, either way (focus._scheduleRecognize()).
		// LiveText only starts watching as the Result gains focus.
		s.OCRAutoRefresh = !s.OCRAutoRefresh
		if s.OCRAutoRefresh {
			say(tr(a, "Automatic refresh enabled"))
		} else {
			say(tr(a, "Automatic refresh disabled"))
		}
		if recogHasFocus(a, st) {
			st.recog.scheduled = true
		}
	case "cycleParagraphStyle":
		i := (cycleIndex(nvdaParagraphStyleCycle, s.ParagraphStyle, preset.NVDAParagraphApplication) + 1) % len(nvdaParagraphStyleCycle)
		s.ParagraphStyle = nvdaParagraphStyleCycle[i]
		say(tr(a, nvdaParagraphStyleLabels[i]))
	default:
		return "NVDA has no script " + script + "; nothing happened."
	}
	return done
}

// runBrailleSetting runs one of braille's presentation scripts
// (globalCommands', blocked with the braille mode on speech output, which
// runGlobalSetting checks first): it changes its setting, shows the
// display as NVDA then does and says the setting's new state; done is the
// agent's result when it ran.
func runBrailleSetting(a *announcer, st *nvdaState, script, done string) string {
	s := &st.settings
	loc := localeOf(a)
	say := func(msg string) { messageNVDA(a, msg) }
	switch script {
	case "braille_cycleReviewRoutingMovesSystemCaret":
		if st.brailleConf.tether == tetherFocus {
			say(tr(a, "Action unavailable. Braille is tethered to focus"))
			return "NVDA ran " + script + ", the script NVDASettings.Gestures binds this key to, but left reviewRoutingMovesSystemCaret as it was: braille is tethered to focus (NVDA+Control+T changes it). The key didn't reach the page."
		}
		// ReviewRoutingMovesSystemCaretFlag's next value ((value % 4) + 1):
		// Default, Never, Only when tethered automatically, Always and back.
		values := preset.NVDAReviewRoutingValues
		i := (cycleIndex(values, s.BrailleReviewRoutingMovesSystemCaret, preset.NVDAReviewRoutingDefault) + 1) % len(values)
		s.BrailleReviewRoutingMovesSystemCaret = values[i]
		if i == 0 {
			say(nvdalocale.TF(loc, "", "Braille move system caret when routing review cursor default (%s)", tr(a, preset.NVDAReviewRoutingLabels[1])))
		} else {
			say(nvdalocale.TF(loc, "", "Braille move system caret when routing review cursor %s", tr(a, preset.NVDAReviewRoutingLabels[i])))
		}
	case "braille_toggleFocusContextPresentation":
		// The next presentation; then invalidateCachedFocusAncestors(0) and
		// handleGainFocus: the focus shown again, every ancestor new.
		values := preset.NVDABrailleFocusContextValues
		i := (cycleIndex(values, s.BrailleFocusContextPresentation, preset.NVDABrailleContextChanged) + 1) % len(values)
		s.BrailleFocusContextPresentation = values[i]
		nvdaBrailleRedisplay(a, true)
		say(nvdalocale.TF(loc, "", "Braille focus context presentation: %s", strings.ToLower(tr(a, preset.NVDABrailleFocusContextLabels[i]))))
	case "braille_toggleShowCursor":
		s.BrailleShowCursor = !s.BrailleShowCursor
		msg := "Braille cursor off"
		if s.BrailleShowCursor {
			msg = "Braille cursor on"
		}
		nvdaBrailleRedrawCursor(a) // _updateDisplay
		say(tr(a, msg))
	case "braille_cycleCursorShape":
		if !s.BrailleShowCursor {
			say(tr(a, "Braille cursor is turned off"))
			return "NVDA ran " + script + ", the script NVDASettings.Gestures binds this key to, but left the braille cursor's shape as it was: the braille cursor is off (braille_toggleShowCursor turns it on). The key didn't reach the page."
		}
		// The tether's shape (cursorShapeFocus tethered to focus, else
		// cursorShapeReview): the next of CURSOR_SHAPES, the second for one
		// not among them.
		shape := &s.BrailleCursorShapeFocus
		cur := preset.NVDABrailleCursorShapeFocusOf(*s)
		if nvdaBrailleTetheredReview(a) {
			shape, cur = &s.BrailleCursorShapeReview, preset.NVDABrailleCursorShapeReviewOf(*s)
		}
		i := 1
		for j, c := range preset.NVDABrailleCursorShapes {
			if c.Shape == cur {
				i = (j + 1) % len(preset.NVDABrailleCursorShapes)
			}
		}
		*shape = preset.NVDABrailleCursorShapes[i].Shape
		say(nvdalocale.TF(loc, "", "Braille cursor %s", tr(a, preset.NVDABrailleCursorShapes[i].Label)))
		// The cursor drawn next (its blink) has the new shape.
		nvdaBrailleRedrawCursor(a)
	case "braille_cycleShowSelection":
		// BoolFlag's next value ((value % 3) + 1), then initialDisplay.
		i := (cycleIndex(nvdaBoolFlagCycle, s.BrailleShowSelection, preset.NVDABoolFlagDefault) + 1) % len(nvdaBoolFlagCycle)
		s.BrailleShowSelection = nvdaBoolFlagCycle[i]
		var msg string
		if i == 0 {
			msg = nvdalocale.TF(loc, "", "Braille show selection default (%s)", tr(a, nvdaBoolFlagLabels[2]))
		} else {
			msg = nvdalocale.TF(loc, "", "Braille show selection %s", tr(a, nvdaBoolFlagLabels[i]))
		}
		nvdaBrailleRedisplay(a, false)
		say(msg)
	}
	return done
}
