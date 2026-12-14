package preset

import "strings"

// NVDAInputGestureScript is a script NVDA's Input Gestures dialog
// (gui/inputGestures.py) lists that NVDASettings.Gestures is about: one of
// browse mode's unbound quick navigation scripts (NVDAGestureItems), one of
// NVDAGlobalScripts, or one of globalCommands' other unbound scripts, which
// Gestures can't bind (Refused says why, as validation does). The dialog
// names it by its description (Doc, the script's __doc__, in English, its
// translation context DocContext) under its category (Category, the
// script's category or its class's scriptCategory, else "Miscellaneous":
// inputCore's getScriptCategory; CategoryContext its translation context).
// NVDA's dialog lists every script with its bound gestures too; those
// (H, NVDA+Control+R, …) can't be unbound with Gestures, so they aren't
// listed.
type NVDAInputGestureScript struct {
	Script                    string
	Category, CategoryContext string
	Doc, DocContext           string
	Refused                   string
}

// NVDA's script categories (globalCommands' SCRCAT_*, inputCore's
// SCRCAT_BROWSEMODE and SCRCAT_MISC), in English.
const (
	nvdaCatTextReview         = "Text review"
	nvdaCatObjectNavigation   = "Object navigation"
	nvdaCatSystemCaret        = "System caret"
	nvdaCatMouse              = "Mouse"
	nvdaCatSpeech             = "Speech"
	nvdaCatConfig             = "Configuration"
	nvdaCatBraille            = "Braille"
	nvdaCatMagnifier          = "Magnifier"
	nvdaCatTools              = "Tools" // pgettext("script category", …)
	nvdaCatFocus              = "System focus"
	nvdaCatInput              = "Input"
	nvdaCatDocumentFormatting = "Document formatting"
	nvdaCatRemote             = "Remote Access" // pgettext("remote", …)
	nvdaCatBrowseMode         = "Browse mode"
	nvdaCatMisc               = "Miscellaneous"
)

// nvdaGlobalScriptCategories are NVDAGlobalScripts' categories (their
// @script category); the ones with none are Miscellaneous (GlobalCommands
// has no scriptCategory).
var nvdaGlobalScriptCategories = func() map[string]string {
	m := map[string]string{}
	for cat, scripts := range map[string][]string{
		nvdaCatSystemCaret: {"readLineStartToCaret", "readCaretToLineEnd", "reportCaretLocation", "reportFormattingAtCaret",
			"showFormattingAtCaret", "cycleParagraphStyle", "reportCaretLanguage"},
		nvdaCatTextReview: {"review_readFromLineStart", "review_readToLineEnd", "review_currentSymbol", "reportFormattingAtReview",
			"showFormattingAtReview", "reportFormatting"},
		nvdaCatObjectNavigation: {"toggleSimpleReviewMode", "reportReviewCursorLocation", "reportCurrentNavigatorObjectLocation"},
		nvdaCatFocus:            {"reportFocusObjectLocation"},
		nvdaCatMouse:            {"mouseScrollUp", "mouseScrollDown", "mouseScrollLeft", "mouseScrollRight", "toggleMouseTextResolution"},
		nvdaCatInput:            {"toggleKeyboardLayout"},
		nvdaCatSpeech: {"cycleSpeechAutomaticLanguageSwitching", "toggleDelayedCharacterDescriptions", "toggleReportCLDR",
			"speech_cycleUnicodeNormalization"},
		nvdaCatConfig: {"activateBrailleSettingsDialog", "activateReviewCursorDialog", "activateInputCompositionDialog",
			"activateDocumentNavigationDialog", "activateMathSettings", "activateWindowsOCRSettings", "activateAdvancedSettings",
			"activateDefaultDictionaryDialog", "activateVoiceDictionaryDialog", "activateTemporaryDictionaryDialog",
			"activateSpeechSymbolsDialog", "activateInputGesturesDialog", "reportActiveConfigurationProfile"},
		nvdaCatDocumentFormatting: {"toggleReportFontName", "toggleReportFontSize", "toggleReportFontAttributes",
			"toggleReportSuperscriptsAndSubscripts", "toggleReportRevisions", "toggleReportEmphasis", "toggleReportHighlightedText",
			"toggleReportColor", "toggleReportAlignment", "toggleReportStyle", "toggleReportSpellingErrors", "toggleReportPage",
			"toggleReportLineNumber", "toggleReportLineIndentation", "toggleignoreBlankLinesForReportLineIndentation",
			"toggleReportParagraphIndentation", "toggleReportLineSpacing", "toggleReportTables", "toggleReportTableHeaders",
			"toggleReportTableCellCoords", "toggleReportCellBorders", "toggleReportLinks", "toggleReportLinkType",
			"toggleReportGraphics", "toggleReportComments", "toggleReportLists", "toggleReportHeadings", "toggleReportGroupings",
			"toggleReportBlockQuotes", "toggleReportLandmarks", "toggleReportArticles", "toggleReportFrames",
			"toggleReportClickable", "toggleReportFigures"},
		nvdaCatTools: {"reportLinkDestinationInWindow"},
		nvdaCatMisc:  {"cycleOcrLanguage", "toggleAutomaticRefreshOfRecogResult", "reportScreenCurtainState"},
	} {
		for _, s := range scripts {
			m[s] = cat
		}
	}
	return m
}()

// nvdaUnsimulatedScriptInfo are nvdaUnsimulatedGlobalScripts' categories
// and descriptions (their @script's), in English; a description's context is
// "remote" for Remote Access's.
var nvdaUnsimulatedScriptInfo = map[string]struct{ cat, doc string }{
	"toggleSpeakingOnNavigatingByUnit":           {nvdaCatBraille, "Toggles on and off speaking when navigating by lines or paragraph with braille"},
	"toggleMouseAudioCoordinates":                {nvdaCatMouse, "Toggles beeps that report mouse coordinates as the mouse moves"},
	"toggleFollowMouse":                          {nvdaCatMagnifier, "Toggle magnifier mouse tracking"},
	"toggleFollowSystemFocus":                    {nvdaCatMagnifier, "Toggle magnifier system focus tracking"},
	"toggleFollowReview":                         {nvdaCatMagnifier, "Toggle magnifier review cursor tracking"},
	"toggleFollowNavigatorObject":                {nvdaCatMagnifier, "Toggle magnifier navigator object tracking"},
	"toggleAllFollow":                            {nvdaCatMagnifier, "Toggle all magnifier tracking settings"},
	"cycleTrackingModes":                         {nvdaCatMagnifier, "Cycle through tracking modes"},
	"toggleReportSpellingErrorsInBraille":        {nvdaCatDocumentFormatting, "Toggles reporting spelling or grammar errors in braille"},
	"toggleBrailleViewer":                        {nvdaCatTools, "Toggles the NVDA Braille viewer, a floating window that allows you to view braille output, and the text equivalent for each braille character"},
	"braille_toggleShowCursor":                   {nvdaCatBraille, "Toggle the braille cursor on and off"},
	"braille_cycleCursorShape":                   {nvdaCatBraille, "Cycle through the braille cursor shapes"},
	"braille_cycleShowSelection":                 {nvdaCatBraille, "Cycle through the braille show selection states"},
	"braille_cycleShowMessages":                  {nvdaCatBraille, "Cycle through the braille show messages modes"},
	"braille_toggleFocusContextPresentation":     {nvdaCatBraille, "Toggle the way context information is presented in braille"},
	"braille_toggleSpeakOnRouting":               {nvdaCatBraille, "Toggles speaking the character under the cursor when routing cursor in text"},
	"braille_cycleReviewRoutingMovesSystemCaret": {nvdaCatBraille, "Cycle through the braille move system caret when routing review cursor states"},
	"braille_cycleUnicodeNormalization":          {nvdaCatBraille, "Cycle through the braille Unicode normalization states"},
	"toggleRemoteMute":                           {nvdaCatRemote, "Mutes or unmutes the speech coming from the remote computer"},
	"toggleSpeechViewer":                         {nvdaCatTools, "Toggles the NVDA Speech viewer, a floating window that allows you to view all the text that NVDA is currently speaking"},
	"toggleConfigProfileTriggers":                {nvdaCatConfig, "Toggles disabling of all configuration profile triggers. Disabling remains in effect until NVDA is restarted"},
	"activateAddonsManager":                      {nvdaCatTools, "Activates the Add-on Store to browse and manage add-on packages for NVDA"},
	"startWxInspectionTool":                      {nvdaCatTools, "Opens the WX GUI inspection tool. Used to get more information about the state of GUI components."},
	"openUserConfigurationDirectory":             {nvdaCatTools, "Opens NVDA configuration directory for the current user."},
	"activatePrivacyAndSecuritySettings":         {nvdaCatConfig, "Shows NVDA's privacy and security settings"},
	"activateVisionSettingsDialog":               {nvdaCatConfig, "Shows NVDA's vision settings"},
	"activateRemoteAccessSettings":               {nvdaCatConfig, "Shows the Remote Access settings"},
	"activateAddonStoreSettings":                 {nvdaCatConfig, "Shows NVDA's Add-on Store settings"},
}

// nvdaCategoryContext is category cat's translation context.
func nvdaCategoryContext(cat string) string {
	switch cat {
	case nvdaCatTools:
		return "script category"
	case nvdaCatRemote:
		return "remote"
	}
	return ""
}

// NVDAInputGestureScripts are the scripts NVDA's Input Gestures dialog
// lists over NVDASettings.Gestures: browse mode's quick navigation scripts
// (category "Browse mode", BrowseModeTreeInterceptor's scriptCategory; named
// by their nextDoc / prevDoc), NVDAGlobalScripts, and globalCommands' other
// unbound scripts, refused. In no particular order: the dialog sorts them.
func NVDAInputGestureScripts() []NVDAInputGestureScript {
	var out []NVDAInputGestureScript
	for _, item := range NVDAGestureItems {
		name := strings.ToUpper(item[:1]) + item[1:]
		for _, forward := range []bool{true, false} {
			script := "previous" + name
			if forward {
				script = "next" + name
			}
			out = append(out, NVDAInputGestureScript{Script: script, Category: nvdaCatBrowseMode, Doc: NVDAGestureDoc(item, forward)})
		}
	}
	for _, script := range NVDAGlobalScripts {
		cat := nvdaGlobalScriptCategories[script]
		out = append(out, NVDAInputGestureScript{Script: script, Category: cat, CategoryContext: nvdaCategoryContext(cat),
			Doc: NVDAGlobalScriptDoc(script), DocContext: NVDAGlobalScriptDocContext(script)})
	}
	for script, why := range nvdaUnsimulatedGlobalScripts {
		info := nvdaUnsimulatedScriptInfo[script]
		ctx := ""
		if script == "toggleRemoteMute" || script == "activateRemoteAccessSettings" {
			ctx = "remote"
		}
		out = append(out, NVDAInputGestureScript{Script: script, Category: info.cat, CategoryContext: nvdaCategoryContext(info.cat),
			Doc: info.doc, DocContext: ctx, Refused: why})
	}
	return out
}

// NVDAGestureID is Gestures key id as NVDA's Input Gestures dialog writes
// it: "kb:", the modifiers sorted ("control" as "ctrl"), the key last
// ("kb:alt+nvda+l" for "kb:NVDA+alt+L").
func NVDAGestureID(id string) string {
	return "kb:" + normalizedNVDAGestureKey(id)
}

// NVDAGesturesError is the first thing wrong with gestures as
// NVDASettings.Gestures (in its keys' order), nil when nothing is.
func NVDAGesturesError(gestures map[string]string) error {
	if errs := validateNVDAGestures(gestures); len(errs) > 0 {
		return errs[0]
	}
	return nil
}
