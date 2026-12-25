package session

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
	"github.com/mxschmitt/playwright-go"
)

// NVDA+5, NVDA+6 and NVDA+7 toggle their settings, saying the new state;
// NVDA+U cycles the progress bar output: beep (the default), both, off,
// speak, beep.
func TestSettingKeys(t *testing.T) {
	b := &Browser{}
	b.announcer = &announcer{nvda: nvdaOf(b)}
	press := func(key string) []string {
		b.announcer.said = nil
		if handled, _, _ := nvdaKey(b, key); !handled {
			t.Fatalf("%s not handled", key)
		}
		return preset.NVDASaid(b.announcer.said)
	}
	cases := []struct {
		key  string
		want string
		on   func(preset.NVDASettings) bool
	}{
		{"NVDA+5", "report dynamic content changes off", func(s preset.NVDASettings) bool { return !s.ReportDynamicContentChanges }},
		{"NVDA+5", "report dynamic content changes on", func(s preset.NVDASettings) bool { return s.ReportDynamicContentChanges }},
		{"NVDA+6", "caret moves review cursor off", func(s preset.NVDASettings) bool { return !s.FollowCaret }},
		{"NVDA+6", "caret moves review cursor on", func(s preset.NVDASettings) bool { return s.FollowCaret }},
		{"NVDA+7", "focus moves navigator object off", func(s preset.NVDASettings) bool { return !s.FollowFocus }},
		{"NVDA+7", "focus moves navigator object on", func(s preset.NVDASettings) bool { return s.FollowFocus }},
		{"NVDA+u", "Beep and speak progress bar updates", func(s preset.NVDASettings) bool { return s.ProgressBarOutput == preset.NVDAProgressBoth }},
		{"NVDA+u", "No progress bar updates", func(s preset.NVDASettings) bool { return s.ProgressBarOutput == preset.NVDAProgressOff }},
		{"NVDA+u", "Speak progress bar updates", func(s preset.NVDASettings) bool { return s.ProgressBarOutput == preset.NVDAProgressSpeak }},
		{"NVDA+u", "Beep for progress bar updates", func(s preset.NVDASettings) bool { return s.ProgressBarOutput == preset.NVDAProgressBeep }},
	}
	for i, c := range cases {
		if got := press(c.key); !reflect.DeepEqual(got, []string{c.want}) {
			t.Errorf("%d: %s said %q, want %q", i, c.key, got, c.want)
		}
		if !c.on(NVDASettings(b)) {
			t.Errorf("%d: %s left settings %+v", i, c.key, NVDASettings(b))
		}
	}
}

// globalCommands' unbound scripts, bound in Gestures, toggle and cycle their
// settings in any mode, each saying its own message (globalCommands.py).
func TestSettingKeysGlobalGestures(t *testing.T) {
	b := &Browser{}
	b.announcer = &announcer{nvda: nvdaOf(b)}
	s := preset.NVDADefaults()
	s.Gestures = map[string]string{}
	keys := map[string]string{}
	for i, script := range preset.NVDAGlobalScripts {
		id := fmt.Sprintf("kb:%sf%d", []string{"nvda+alt+", "nvda+ctrl+alt+", "nvda+shift+alt+", "nvda+ctrl+shift+alt+", "nvda+ctrl+shift+"}[i/24], i%24+1)
		s.Gestures[id] = script
		keys[script] = id
	}
	SetNVDASettings(b, &s)
	press := func(script string) []string {
		t.Helper()
		b.announcer.said = nil
		k := strings.TrimPrefix(keys[script], "kb:")
		handled, result, err := nvdaKey(b, k)
		if err != nil || !handled || result == nil || !strings.Contains(*result, script) && !strings.Contains(*result, "report links is off") && !strings.Contains(*result, "NVDA reported this") {
			t.Fatalf("%s (%s): handled %v, result %v, err %v", script, k, handled, result, err)
		}
		return preset.NVDASaid(b.announcer.said)
	}
	type step struct {
		script string
		want   string
		check  func(preset.NVDASettings) bool
	}
	steps := []step{
		{"toggleReportLinks", "report links off", func(s preset.NVDASettings) bool { return !s.ReportLinks }},
		{"toggleReportLinkType", "The report links setting must be enabled to toggle report link type", func(s preset.NVDASettings) bool { return s.ReportLinkType }},
		{"toggleReportLinks", "report links on", func(s preset.NVDASettings) bool { return s.ReportLinks }},
		{"toggleReportLinkType", "Report link type off", func(s preset.NVDASettings) bool { return !s.ReportLinkType }},
		{"toggleReportHeadings", "report headings off", func(s preset.NVDASettings) bool { return !s.ReportHeadings }},
		{"toggleReportLists", "report lists off", func(s preset.NVDASettings) bool { return !s.ReportLists }},
		{"toggleReportTables", "report tables off", func(s preset.NVDASettings) bool { return !s.ReportTables }},
		{"toggleReportTableCellCoords", "report table cell coordinates off", func(s preset.NVDASettings) bool { return !s.ReportTableCellCoords }},
		{"toggleReportGraphics", "report graphics off", func(s preset.NVDASettings) bool { return !s.ReportGraphics }},
		{"toggleReportLandmarks", "report landmarks and regions off", func(s preset.NVDASettings) bool { return !s.ReportLandmarks }},
		{"toggleReportArticles", "report articles on", func(s preset.NVDASettings) bool { return s.ReportArticles }},
		{"toggleReportFrames", "report frames off", func(s preset.NVDASettings) bool { return !s.ReportFrames }},
		{"toggleReportFigures", "report figures and captions off", func(s preset.NVDASettings) bool { return !s.ReportFigures }},
		{"toggleReportClickable", "report if clickable off", func(s preset.NVDASettings) bool { return !s.ReportClickable }},
		{"toggleReportGroupings", "report groupings off", func(s preset.NVDASettings) bool { return !s.ReportGroupings }},
		{"toggleReportBlockQuotes", "report block quotes off", func(s preset.NVDASettings) bool { return !s.ReportBlockQuotes }},
		{"toggleReportFontName", "report font name on", func(s preset.NVDASettings) bool { return s.ReportFontName }},
		{"toggleReportFontSize", "report font size on", func(s preset.NVDASettings) bool { return s.ReportFontSize }},
		{"toggleReportSuperscriptsAndSubscripts", "report superscripts and subscripts on", func(s preset.NVDASettings) bool { return s.ReportSuperscriptsAndSubscripts }},
		{"toggleReportRevisions", "report revisions off", func(s preset.NVDASettings) bool { return !s.ReportRevisions }},
		{"toggleReportHighlightedText", "report highlighted off", func(s preset.NVDASettings) bool { return !s.ReportHighlight }},
		{"toggleReportColor", "report colors on", func(s preset.NVDASettings) bool { return s.ReportColor }},
		{"toggleReportAlignment", "report alignment on", func(s preset.NVDASettings) bool { return s.ReportAlignment }},
		{"toggleReportParagraphIndentation", "report paragraph indentation on", func(s preset.NVDASettings) bool { return s.ReportParagraphIndentation }},
		{"toggleignoreBlankLinesForReportLineIndentation", "Ignore blank lines for line indentation reporting on", func(s preset.NVDASettings) bool { return s.IgnoreBlankLinesForRLI }},
		{"toggleDelayedCharacterDescriptions", "delayed character descriptions on", func(s preset.NVDASettings) bool { return s.DelayedCharacterDescriptions }},
		{"toggleReportCLDR", "report CLDR characters off", func(s preset.NVDASettings) bool { return !s.CLDRSymbols }},
		{"toggleReportCLDR", "report CLDR characters on", func(s preset.NVDASettings) bool { return s.CLDRSymbols }},
		// Settings that change nothing said in a page: only the message.
		{"toggleReportEmphasis", "report emphasis on", func(s preset.NVDASettings) bool { return preset.NVDAInertOf(s, preset.NVDAReportEmphasis) == 1 }},
		{"toggleReportEmphasis", "report emphasis off", func(s preset.NVDASettings) bool { return preset.NVDAInertOf(s, preset.NVDAReportEmphasis) == 0 }},
		{"toggleReportStyle", "report style on", func(s preset.NVDASettings) bool { return preset.NVDAInertOf(s, preset.NVDAReportStyle) == 1 }},
		{"toggleReportPage", "report pages off", func(s preset.NVDASettings) bool { return preset.NVDAInertOf(s, preset.NVDAReportPage) == 0 }},
		{"toggleReportLineNumber", "report line numbers on", func(s preset.NVDASettings) bool { return preset.NVDAInertOf(s, preset.NVDAReportLineNumber) == 1 }},
		{"toggleReportLineSpacing", "report line spacing on", func(s preset.NVDASettings) bool { return preset.NVDAInertOf(s, preset.NVDAReportLineSpacing) == 1 }},
		{"toggleReportComments", "report comments off", func(s preset.NVDASettings) bool { return preset.NVDAInertOf(s, preset.NVDAReportComments) == 0 }},
		// reportCellBorders: off (the default), styles, both, and back.
		{"toggleReportCellBorders", "Report cell borders Styles", func(s preset.NVDASettings) bool { return preset.NVDAInertOf(s, preset.NVDAReportCellBorders) == 1 }},
		{"toggleReportCellBorders", "Report cell borders Both Colors and Styles", func(s preset.NVDASettings) bool { return preset.NVDAInertOf(s, preset.NVDAReportCellBorders) == 2 }},
		{"toggleReportCellBorders", "Report cell borders Off", func(s preset.NVDASettings) bool { return preset.NVDAInertOf(s, preset.NVDAReportCellBorders) == 0 }},
		// fontAttributeReporting: off, speech, braille, speech and braille.
		{"toggleReportFontAttributes", "Speak font attributes", func(s preset.NVDASettings) bool { return s.ReportFontAttributes }},
		{"toggleReportFontAttributes", "Braille font attributes", func(s preset.NVDASettings) bool { return !s.ReportFontAttributes }},
		{"toggleReportFontAttributes", "Speak and braille font attributes", func(s preset.NVDASettings) bool { return s.ReportFontAttributes }},
		{"toggleReportFontAttributes", "Do not report font attributes", func(s preset.NVDASettings) bool {
			return !s.ReportFontAttributes && preset.NVDAFontAttributeReporting(s) == 0
		}},
		// reportSpellingErrors2: speech (the default), sound, speech and
		// sound, off.
		{"toggleReportSpellingErrors", "Report errors Sound", func(s preset.NVDASettings) bool {
			return s.ReportSpellingErrors && s.SpellingErrorReport == preset.NVDASpellingSound
		}},
		{"toggleReportSpellingErrors", "Report errors Speech and sound", func(s preset.NVDASettings) bool {
			return s.SpellingErrorReport == preset.NVDASpellingSpeechAndSound
		}},
		{"toggleReportSpellingErrors", "Report errors Off", func(s preset.NVDASettings) bool { return !s.ReportSpellingErrors }},
		{"toggleReportSpellingErrors", "Report errors Speech", func(s preset.NVDASettings) bool {
			return s.ReportSpellingErrors && s.SpellingErrorReport == preset.NVDASpellingSpeech
		}},
		{"toggleReportLineIndentation", "Report line indentation Speech", func(s preset.NVDASettings) bool { return s.ReportLineIndentation == preset.NVDAIndentationSpeech }},
		{"toggleReportLineIndentation", "Report line indentation Tones", func(s preset.NVDASettings) bool { return s.ReportLineIndentation == preset.NVDAIndentationTones }},
		{"toggleReportLineIndentation", "Report line indentation Both Speech and Tones", func(s preset.NVDASettings) bool { return s.ReportLineIndentation == preset.NVDAIndentationBoth }},
		{"toggleReportLineIndentation", "Report line indentation Off", func(s preset.NVDASettings) bool { return s.ReportLineIndentation == preset.NVDAIndentationOff }},
		// reportTableHeaders: rows and columns (the default), rows, columns, off.
		{"toggleReportTableHeaders", "Report table headers Rows", func(s preset.NVDASettings) bool { return s.ReportTableHeaders == preset.NVDATableHeadersRows }},
		{"toggleReportTableHeaders", "Report table headers Columns", func(s preset.NVDASettings) bool { return s.ReportTableHeaders == preset.NVDATableHeadersColumns }},
		{"toggleReportTableHeaders", "Report table headers Off", func(s preset.NVDASettings) bool { return s.ReportTableHeaders == preset.NVDATableHeadersOff }},
		{"toggleReportTableHeaders", "Report table headers Rows and columns", func(s preset.NVDASettings) bool {
			return s.ReportTableHeaders == preset.NVDATableHeadersRowsAndColumns
		}},
		{"cycleSpeechAutomaticLanguageSwitching", "Automatic language and dialect switching on", func(s preset.NVDASettings) bool {
			return s.AutoLanguageSwitching && s.AutoDialectSwitching
		}},
		{"cycleSpeechAutomaticLanguageSwitching", "Automatic language switching off", func(s preset.NVDASettings) bool {
			return !s.AutoLanguageSwitching && !s.AutoDialectSwitching
		}},
		{"cycleSpeechAutomaticLanguageSwitching", "Automatic language switching on", func(s preset.NVDASettings) bool {
			return s.AutoLanguageSwitching && !s.AutoDialectSwitching
		}},
		// mouseTextUnit: paragraph (the default), then character, word, line.
		{"toggleMouseTextResolution", "Mouse text unit resolution character", func(s preset.NVDASettings) bool { return s.MouseTextUnit == preset.NVDAMouseCharacter }},
		{"toggleMouseTextResolution", "Mouse text unit resolution word", func(s preset.NVDASettings) bool { return s.MouseTextUnit == preset.NVDAMouseWord }},
		{"toggleMouseTextResolution", "Mouse text unit resolution line", func(s preset.NVDASettings) bool { return s.MouseTextUnit == preset.NVDAMouseLine }},
		{"toggleMouseTextResolution", "Mouse text unit resolution paragraph", func(s preset.NVDASettings) bool { return s.MouseTextUnit == preset.NVDAMouseParagraph }},
		// mouse.audioCoordinatesOnMouseMove, off by default.
		{"toggleMouseAudioCoordinates", "Mouse audio coordinates on", func(s preset.NVDASettings) bool { return s.AudioCoordinatesOnMouseMove }},
		{"toggleMouseAudioCoordinates", "Mouse audio coordinates off", func(s preset.NVDASettings) bool { return !s.AudioCoordinatesOnMouseMove }},
		// paragraphStyle: application (the default), single, multi, and
		// back, never the default.
		{"cycleParagraphStyle", "Single line break", func(s preset.NVDASettings) bool { return s.ParagraphStyle == preset.NVDAParagraphSingleLineBreak }},
		{"cycleParagraphStyle", "Multi line break", func(s preset.NVDASettings) bool { return s.ParagraphStyle == preset.NVDAParagraphMultiLineBreak }},
		{"cycleParagraphStyle", "Handled by application", func(s preset.NVDASettings) bool { return s.ParagraphStyle == preset.NVDAParagraphApplication }},
		// speech.unicodeNormalization: Default (the default), Disabled,
		// Enabled, and back to Default.
		{"speech_cycleUnicodeNormalization", "Speech Unicode normalization Disabled", func(s preset.NVDASettings) bool {
			return !s.UnicodeNormalization && preset.NVDAUnicodeNormalization(s) == preset.NVDABoolFlagDisabled
		}},
		{"speech_cycleUnicodeNormalization", "Speech Unicode normalization Enabled", func(s preset.NVDASettings) bool {
			return s.UnicodeNormalization && preset.NVDAUnicodeNormalization(s) == preset.NVDABoolFlagEnabled
		}},
		{"speech_cycleUnicodeNormalization", "Speech Unicode normalization default (Enabled)", func(s preset.NVDASettings) bool {
			return s.UnicodeNormalization && preset.NVDAUnicodeNormalization(s) == preset.NVDABoolFlagDefault
		}},
		// reviewCursor.simpleReviewMode, on by default.
		{"toggleSimpleReviewMode", "Simple review mode off", func(s preset.NVDASettings) bool { return !s.SimpleReviewMode }},
		{"toggleSimpleReviewMode", "Simple review mode on", func(s preset.NVDASettings) bool { return s.SimpleReviewMode }},
		// Windows OCR's language: from none to its first (and only) one,
		// named by getLanguageDescription; automatic refresh, off by
		// default.
		{"cycleOcrLanguage", "English (United States)", func(s preset.NVDASettings) bool { return s.OCRLanguage == "en-US" }},
		{"cycleOcrLanguage", "English (United States)", func(s preset.NVDASettings) bool { return s.OCRLanguage == "en-US" }},
		{"toggleAutomaticRefreshOfRecogResult", "Automatic refresh enabled", func(s preset.NVDASettings) bool { return s.OCRAutoRefresh }},
		{"toggleAutomaticRefreshOfRecogResult", "Automatic refresh disabled", func(s preset.NVDASettings) bool { return !s.OCRAutoRefresh }},
		// No profile is active: the normal configuration is being edited.
		{"reportActiveConfigurationProfile", "normal configuration profile active", func(s preset.NVDASettings) bool { return true }},
		// Triggers are enabled at start: disabled, then enabled again.
		{"toggleConfigProfileTriggers", "Configuration profile triggers disabled", func(s preset.NVDASettings) bool { return b.nvda.profiles.disabled }},
		{"toggleConfigProfileTriggers", "Configuration profile triggers enabled", func(s preset.NVDASettings) bool { return !b.nvda.profiles.disabled }},
		// The screen curtain is off to start with (NVDA+Control+Escape turns
		// it on; TestE2EGlobalInfoCommands).
		{"reportScreenCurtainState", "Screen curtain disabled", func(s preset.NVDASettings) bool { return true }},
		// braille.speakOnRouting and speakOnNavigatingByUnit, off by
		// default; showMessages: use timeout (the default), show
		// indefinitely, disabled, and back.
		{"braille_toggleSpeakOnRouting", "Enabled speak character when routing cursor in text", func(s preset.NVDASettings) bool { return s.BrailleSpeakOnRouting }},
		{"braille_toggleSpeakOnRouting", "Disabled speak character when routing cursor in text", func(s preset.NVDASettings) bool { return !s.BrailleSpeakOnRouting }},
		{"toggleSpeakingOnNavigatingByUnit", "Speak when navigating by line or paragraph with braille on", func(s preset.NVDASettings) bool { return s.BrailleSpeakOnNavigatingByUnit }},
		{"toggleSpeakingOnNavigatingByUnit", "Speak when navigating by line or paragraph with braille off", func(s preset.NVDASettings) bool { return !s.BrailleSpeakOnNavigatingByUnit }},
		{"braille_cycleShowMessages", "Braille show messages Show indefinitely", func(s preset.NVDASettings) bool {
			return s.BrailleShowMessages == preset.NVDABrailleMessagesShowIndefinitely
		}},
		{"braille_cycleShowMessages", "Braille show messages Disabled", func(s preset.NVDASettings) bool { return s.BrailleShowMessages == preset.NVDABrailleMessagesDisabled }},
		{"braille_cycleShowMessages", "Braille show messages Use timeout", func(s preset.NVDASettings) bool { return s.BrailleShowMessages == preset.NVDABrailleMessagesUseTimeout }},
		// braille.showCursor, on by default; the cursor shape (braille
		// tethered automatically, on focus here: cursorShapeFocus, Dots 7
		// and 8 by default), Dot 8, All dots and back; with the cursor off
		// the shape can't change.
		{"braille_toggleShowCursor", "Braille cursor off", func(s preset.NVDASettings) bool { return !s.BrailleShowCursor }},
		{"braille_cycleCursorShape", "Braille cursor is turned off", func(s preset.NVDASettings) bool {
			return preset.NVDABrailleCursorShapeFocusOf(s) == 0xC0
		}},
		{"braille_toggleShowCursor", "Braille cursor on", func(s preset.NVDASettings) bool { return s.BrailleShowCursor }},
		{"braille_cycleCursorShape", "Braille cursor Dot 8", func(s preset.NVDASettings) bool {
			return s.BrailleCursorShapeFocus == 0x80 && preset.NVDABrailleCursorShapeReviewOf(s) == 0x80
		}},
		{"braille_cycleCursorShape", "Braille cursor All dots", func(s preset.NVDASettings) bool { return s.BrailleCursorShapeFocus == 0xFF }},
		{"braille_cycleCursorShape", "Braille cursor Dots 7 and 8", func(s preset.NVDASettings) bool { return s.BrailleCursorShapeFocus == 0xC0 }},
		// braille.showSelection and unicodeNormalization: Default, Disabled,
		// Enabled and back to Default, whose behaviour each names.
		{"braille_cycleShowSelection", "Braille show selection Disabled", func(s preset.NVDASettings) bool { return !preset.NVDABrailleShowsSelection(s) }},
		{"braille_cycleShowSelection", "Braille show selection Enabled", func(s preset.NVDASettings) bool { return s.BrailleShowSelection == preset.NVDABoolFlagEnabled }},
		{"braille_cycleShowSelection", "Braille show selection default (Enabled)", func(s preset.NVDASettings) bool {
			return s.BrailleShowSelection == preset.NVDABoolFlagDefault
		}},
		{"braille_cycleUnicodeNormalization", "Braille Unicode normalization Disabled", func(s preset.NVDASettings) bool {
			return s.BrailleUnicodeNormalization == preset.NVDABoolFlagDisabled
		}},
		{"braille_cycleUnicodeNormalization", "Braille Unicode normalization Enabled", func(s preset.NVDASettings) bool { return preset.NVDABrailleNormalizes(s) }},
		{"braille_cycleUnicodeNormalization", "Braille Unicode normalization default (Disabled)", func(s preset.NVDASettings) bool {
			return s.BrailleUnicodeNormalization == preset.NVDABoolFlagDefault && !preset.NVDABrailleNormalizes(s)
		}},
		// braille.focusContextPresentation: changedContext (the default),
		// fill, scroll and back, its label lower-cased.
		{"braille_toggleFocusContextPresentation", "Braille focus context presentation: always fill display", func(s preset.NVDASettings) bool {
			return s.BrailleFocusContextPresentation == preset.NVDABrailleContextFill
		}},
		{"braille_toggleFocusContextPresentation", "Braille focus context presentation: only when scrolling back", func(s preset.NVDASettings) bool {
			return s.BrailleFocusContextPresentation == preset.NVDABrailleContextScroll
		}},
		{"braille_toggleFocusContextPresentation", "Braille focus context presentation: fill display for context changes", func(s preset.NVDASettings) bool {
			return s.BrailleFocusContextPresentation == preset.NVDABrailleContextChanged
		}},
		// braille.reviewRoutingMovesSystemCaret (braille tethered
		// automatically): Default, Never, Only when tethered automatically,
		// Always and back to Default (Never).
		{"braille_cycleReviewRoutingMovesSystemCaret", "Braille move system caret when routing review cursor Never", func(s preset.NVDASettings) bool {
			return s.BrailleReviewRoutingMovesSystemCaret == preset.NVDAReviewRoutingNever
		}},
		{"braille_cycleReviewRoutingMovesSystemCaret", "Braille move system caret when routing review cursor Only when tethered automatically", func(s preset.NVDASettings) bool {
			return s.BrailleReviewRoutingMovesSystemCaret == preset.NVDAReviewRoutingAutoTethered
		}},
		{"braille_cycleReviewRoutingMovesSystemCaret", "Braille move system caret when routing review cursor Always", func(s preset.NVDASettings) bool {
			return s.BrailleReviewRoutingMovesSystemCaret == preset.NVDAReviewRoutingAlways
		}},
		{"braille_cycleReviewRoutingMovesSystemCaret", "Braille move system caret when routing review cursor default (Never)", func(s preset.NVDASettings) bool {
			return s.BrailleReviewRoutingMovesSystemCaret == preset.NVDAReviewRoutingDefault
		}},
		// reportSpellingErrors2's braille bit, off by default: speech's
		// bits stay.
		{"toggleReportSpellingErrorsInBraille", "Report errors in braille on", func(s preset.NVDASettings) bool {
			return preset.NVDASpellingErrorFlags(s) == 5
		}},
		{"toggleReportSpellingErrorsInBraille", "Report errors in braille off", func(s preset.NVDASettings) bool {
			return preset.NVDASpellingErrorFlags(s) == 1
		}},
	}
	// The other reporting scripts need a page (TestE2ENVDACustomGlobalGestures):
	// with none, they say nothing.
	covered := map[string]bool{}
	for _, script := range []string{
		"reportReviewCursorLocation", "reportCurrentNavigatorObjectLocation", "reportCaretLocation",
		"reportFocusObjectLocation", "review_currentSymbol", "reportFormattingAtReview", "showFormattingAtReview",
		"reportFormatting", "reportFormattingAtCaret", "showFormattingAtCaret", "activateReviewCursorDialog",
		"activateDocumentNavigationDialog", "activateMathSettings", "activateWindowsOCRSettings", "activateAdvancedSettings",
		"reportLinkDestinationInWindow", "reportCaretLanguage",
		"readLineStartToCaret", "readCaretToLineEnd", "review_readFromLineStart", "review_readToLineEnd",
		"activateBrailleSettingsDialog", "activateInputCompositionDialog", "activatePrivacyAndSecuritySettings",
		"activateDefaultDictionaryDialog", "activateVoiceDictionaryDialog", "activateTemporaryDictionaryDialog",
		"activateSpeechSymbolsDialog", "activateInputGesturesDialog",
		"mouseScrollUp", "mouseScrollDown", "mouseScrollLeft", "mouseScrollRight",
	} {
		if got := press(script); len(got) != 0 {
			t.Errorf("%s with no page said %q", script, got)
		}
		covered[script] = true
	}
	for i, c := range steps {
		covered[c.script] = true
		if got := press(c.script); !reflect.DeepEqual(got, []string{c.want}) {
			t.Errorf("%d: %s said %q, want %q", i, c.script, got, c.want)
		}
		if !c.check(NVDASettings(b)) {
			t.Errorf("%d: %s left settings %+v", i, c.script, NVDASettings(b))
		}
	}
	// toggleKeyboardLayout switches the layout NVDA runs with, not the saved
	// one, saying it as keyboardHandler's LAYOUTS names it.
	for _, want := range []preset.NVDAKeyboardLayout{preset.NVDAKeyboardLaptop, preset.NVDAKeyboardDesktop} {
		if got := press("toggleKeyboardLayout"); !reflect.DeepEqual(got, []string{string(want) + " layout"}) {
			t.Errorf("toggleKeyboardLayout said %q, want %q", got, string(want)+" layout")
		}
		if got := NVDAKeyboardLayout(b); got != want {
			t.Errorf("toggleKeyboardLayout: layout %q, want %q", got, want)
		}
		if got := savedConfig(b.nvda).layout; got == preset.NVDAKeyboardLaptop {
			t.Errorf("toggleKeyboardLayout saved the layout %q", got)
		}
	}
	covered["toggleKeyboardLayout"] = true
	// The braille display's routing scripts: a keyboard key presses no
	// braille cell, so they do nothing. The braille keyboard's modifier
	// toggles hold and let go of their modifiers, display or not.
	for _, script := range []string{"braille_reportFormatting", "braille_selectRange"} {
		if got := press(script); len(got) != 0 {
			t.Errorf("%s from a keyboard key said %q", script, got)
		}
		covered[script] = true
	}
	for _, c := range []struct {
		script string
		want   []string
	}{
		{"braille_toggleShift", []string{"shift"}},
		{"braille_toggleShift", []string{"shift released"}},
		{"braille_toggleControl", []string{"ctrl"}},
		{"braille_toggleAlt", []string{"alt"}},
		{"braille_toggleWindows", []string{"left windows"}},
		{"braille_toggleNVDAKey", []string{"nvda"}},
		{"braille_toggleControlAlt", []string{"ctrl released", "alt released"}},
		{"braille_toggleControlShift", []string{"ctrl", "shift"}},
		{"braille_toggleAltShift", []string{"alt", "shift released"}},
		{"braille_toggleWindowsShift", []string{"shift", "left windows released"}},
		{"braille_toggleNVDAKeyShift", []string{"nvda released", "shift released"}},
		{"braille_toggleControlAltShift", []string{"shift", "ctrl released", "alt released"}},
	} {
		if got := press(c.script); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s said %q, want %q", c.script, got, c.want)
		}
		covered[c.script] = true
	}
	if got := b.nvda.braille.input.mods; !reflect.DeepEqual(got, []string{"shift"}) {
		t.Errorf("held %q, want shift", got)
	}
	b.nvda.braille.input.flush()
	// A kb: binding works in every layout: on a desktop-only key it still
	// toggles in the laptop layout, so the agent can switch back.
	{
		set := NVDASettings(b)
		set.Gestures = map[string]string{"kb:nvda+control+f2": "toggleKeyboardLayout"}
		SetNVDASettings(b, &set)
		if _, unbound := layoutKey(preset.NVDAKeyboardLaptop, parseKey("NVDA+Control+F2")); !unbound {
			t.Fatal("NVDA+Control+F2 isn't desktop-only")
		}
		for i, want := range []string{"laptop layout", "desktop layout", "laptop layout", "desktop layout"} {
			b.announcer.said = nil
			handled, result, err := nvdaKey(b, "NVDA+Control+F2")
			if err != nil || !handled || result == nil {
				t.Fatalf("press %d: handled %v, result %v, err %v", i, handled, result, err)
			}
			if got := preset.NVDASaid(b.announcer.said); !reflect.DeepEqual(got, []string{want}) {
				t.Errorf("press %d said %q, want %q", i, got, want)
			}
		}
		set.Gestures = map[string]string{}
		for _, script := range preset.NVDAGlobalScripts {
			set.Gestures[keys[script]] = script
		}
		SetNVDASettings(b, &set)
	}
	for _, script := range preset.NVDAGlobalScripts {
		if !covered[script] {
			t.Errorf("%s isn't covered", script)
		}
	}

	// The braille scripts are blocked with the braille mode on speech
	// output (gui.blockAction's BRAILLE_MODE_SPEECH_OUTPUT): their setting
	// stays.
	b.nvda.brailleConf.speechOutput = true
	for _, script := range []string{"braille_toggleSpeakOnRouting", "toggleSpeakingOnNavigatingByUnit", "braille_cycleShowMessages",
		"braille_toggleShowCursor", "braille_cycleCursorShape", "braille_cycleShowSelection",
		"braille_toggleFocusContextPresentation", "braille_cycleReviewRoutingMovesSystemCaret"} {
		before := NVDASettings(b)
		if got, want := press(script), []string{"Action unavailable while the braille mode is set to speech output"}; !reflect.DeepEqual(got, want) {
			t.Errorf("speech output, %s said %q, want %q", script, got, want)
		}
		if after := NVDASettings(b); !reflect.DeepEqual(after, before) {
			t.Errorf("speech output, %s changed its setting", script)
		}
	}
	// braille_cycleUnicodeNormalization and toggleReportSpellingErrorsInBraille
	// aren't blocked.
	if got, want := press("braille_cycleUnicodeNormalization"), []string{"Braille Unicode normalization Disabled"}; !reflect.DeepEqual(got, want) {
		t.Errorf("speech output, braille_cycleUnicodeNormalization said %q, want %q", got, want)
	}
	press("braille_cycleUnicodeNormalization")
	press("braille_cycleUnicodeNormalization")
	b.nvda.brailleConf.speechOutput = false
	// Tethered to focus, review routing's setting can't change.
	b.nvda.brailleConf.tether = tetherFocus
	if got, want := press("braille_cycleReviewRoutingMovesSystemCaret"), []string{"Action unavailable. Braille is tethered to focus"}; !reflect.DeepEqual(got, want) {
		t.Errorf("tethered to focus: said %q, want %q", got, want)
	}
	if s := NVDASettings(b); s.BrailleReviewRoutingMovesSystemCaret != preset.NVDAReviewRoutingDefault {
		t.Errorf("tethered to focus: review routing %q", s.BrailleReviewRoutingMovesSystemCaret)
	}
	// Tethered to review, the cursor shape cycled is the review cursor's.
	b.nvda.brailleConf.tether = tetherReview
	if got, want := press("braille_cycleCursorShape"), []string{"Braille cursor All dots"}; !reflect.DeepEqual(got, want) {
		t.Errorf("tethered to review: said %q, want %q", got, want)
	}
	if s := NVDASettings(b); s.BrailleCursorShapeReview != 0xFF || s.BrailleCursorShapeFocus != 0xC0 {
		t.Errorf("tethered to review: shapes %d (review), %d (focus)", s.BrailleCursorShapeReview, s.BrailleCursorShapeFocus)
	}
	b.nvda.brailleConf.tether = tetherAuto

	// The braille bit of reportSpellingErrors2 is kept: braille alone, then
	// speech and braille, …, back to braille alone, never off.
	set := NVDASettings(b)
	set.SpellingErrorReport = preset.NVDASpellingBraille
	SetNVDASettings(b, &set)
	for _, want := range []struct {
		msg   string
		flags int
	}{{"Report errors Speech", 5}, {"Report errors Sound", 6}, {"Report errors Speech and sound", 7}, {"Report errors Off", 4}} {
		if got := press("toggleReportSpellingErrors"); !reflect.DeepEqual(got, []string{want.msg}) {
			t.Errorf("with braille: said %q, want %q", got, want.msg)
		}
		if got := preset.NVDASpellingErrorFlags(NVDASettings(b)); got != want.flags {
			t.Errorf("with braille: flags %d, want %d", got, want.flags)
		}
	}
	if s := NVDASettings(b); !s.ReportSpellingErrors || s.SpellingErrorReport != preset.NVDASpellingBraille {
		t.Errorf("braille alone: %+v", s)
	}

	// In focus mode too, and the key doesn't reach the page.
	if err := setNVDAMode(b, action.NVDAModeFocus); err != nil {
		t.Fatal(err)
	}
	if got := press("toggleReportLinks"); !reflect.DeepEqual(got, []string{"report links off"}) {
		t.Errorf("focus mode: said %q", got)
	}
	// In on-demand speech mode a script marked speakOnDemand speaks; one
	// that isn't (toggleSimpleReviewMode) changes its setting silently.
	b.nvda.speech = preset.NVDASpeechOnDemand
	if got := press("reportActiveConfigurationProfile"); !reflect.DeepEqual(got, []string{"normal configuration profile active"}) {
		t.Errorf("on-demand: reportActiveConfigurationProfile said %q", got)
	}
	if got := press("toggleSimpleReviewMode"); len(got) != 0 || NVDASettings(b).SimpleReviewMode {
		t.Errorf("on-demand: toggleSimpleReviewMode said %q, simple review mode %v", got, NVDASettings(b).SimpleReviewMode)
	}
	b.nvda.speech = preset.NVDASpeechTalk
	if got := press("toggleSimpleReviewMode"); !reflect.DeepEqual(got, []string{"Simple review mode on"}) {
		t.Errorf("talk: toggleSimpleReviewMode said %q", got)
	}
	// With the No speech synthesizer, a script changes its setting and
	// NVDA's message isn't heard.
	setSynth(b.nvda, synthSilence)
	if got := press("toggleSimpleReviewMode"); len(got) != 0 || NVDASettings(b).SimpleReviewMode {
		t.Errorf("No speech: toggleSimpleReviewMode said %q, simple review mode %v", got, NVDASettings(b).SimpleReviewMode)
	}
	setSynth(b.nvda, synthOneCore)
	// A key bound to a quick navigation script isn't a global one.
	if _, ok := boundGlobalScript(b.nvda, parseKey("NVDA+Alt+F1")); !ok {
		t.Error("NVDA+Alt+F1 isn't bound to a global script")
	}
	set = NVDASettings(b)
	set.Gestures = map[string]string{"kb:j": "nextArticle"}
	SetNVDASettings(b, &set)
	if _, ok := boundGlobalScript(b.nvda, parseKey("j")); ok {
		t.Error("j, bound to nextArticle, is a global script")
	}
}

// In browse mode NVDA asks the document before its global commands: a key
// it binds keeps its script, and a character key with none is trapped while
// trapNonCommandGestures is on, unless single letter navigation is off. A
// focused text field keeps its caret keys.
func TestGlobalScriptRuns(t *testing.T) {
	type fakeCDP struct{ playwright.CDPSession }
	b := &Browser{}
	a := &announcer{nvda: nvdaOf(b), cdp: fakeCDP{}}
	b.announcer = a
	st := a.nvda
	browse := action.NVDAModeBrowse
	for _, c := range []struct {
		key       string
		trapOff   bool
		letterOff bool
		mode      action.NVDAMode
		before    action.NVDAMode // the mode review mode was entered from
		editable  bool
		want      bool
	}{
		{key: "j", mode: browse, want: false},                 // trapped
		{key: "j", mode: browse, trapOff: true, want: true},   // nothing traps it
		{key: "j", mode: browse, letterOff: true, want: true}, // getAlternativeScript gives none
		{key: "h", mode: browse, trapOff: true, want: false},  // quick navigation
		{key: "h", mode: browse, letterOff: true, want: true}, // passed on
		{key: "Shift+,", mode: browse, trapOff: true, want: false},
		{key: "ArrowDown", mode: browse, want: false},
		{key: "Control+Home", mode: browse, want: false},
		{key: "NVDA+F7", mode: browse, want: false},
		{key: "NVDA+Alt+l", mode: browse, want: true},
		{key: "F6", mode: browse, want: true},
		{key: "j", mode: action.NVDAModeFocus, want: true},
		{key: "Escape", mode: action.NVDAModeFocus, editable: true, want: false}, // disablePassThrough
		{key: "NVDA+F7", mode: action.NVDAModeFocus, want: false},                // elementsList
		{key: "j", mode: action.NVDAModeFocus, editable: true, want: true},       // typing isn't a script
		{key: "ArrowDown", mode: action.NVDAModeFocus, want: true},
		{key: "ArrowDown", mode: action.NVDAModeFocus, editable: true, want: false},
		{key: "Backspace", mode: action.NVDAModeFocus, editable: true, want: false},
		// Review mode (where review_currentSymbol and the location scripts are
		// used): as in the mode it was entered from.
		{key: "NVDA+Alt+l", mode: action.NVDAModeReview, before: browse, want: true},
		{key: "ArrowDown", mode: action.NVDAModeReview, before: browse, want: false},
		{key: "j", mode: action.NVDAModeReview, before: browse, want: false},
		{key: "ArrowDown", mode: action.NVDAModeReview, before: action.NVDAModeFocus, want: true},
	} {
		st.settings.TrapNonCommandGestures = !c.trapOff
		st.letterNavOff = c.letterOff
		st.before = c.before
		a.last = nil
		if c.editable {
			a.last = &preset.FocusedElement{Role: ptr("textbox")}
		}
		k := parseKey(c.key)
		if got := globalScriptRuns(a, st, k, k, c.mode); got != c.want {
			t.Errorf("%s in %s (trap off %v, letters off %v, editable %v) = %v, want %v", c.key, c.mode, c.trapOff, c.letterOff, c.editable, got, c.want)
		}
	}
}

// SetNVDASettings sets the settings; nil puts NVDA's defaults back.
func TestSetNVDASettings(t *testing.T) {
	b := &Browser{}
	if got := NVDASettings(b); !reflect.DeepEqual(got, preset.NVDADefaults()) {
		t.Errorf("settings before any = %+v, want NVDA's defaults", got)
	}
	s := preset.NVDADefaults()
	s.ReportLinks = false
	SetNVDASettings(b, &s)
	if NVDASettings(b).ReportLinks {
		t.Error("ReportLinks still on")
	}
	SetNVDASettings(b, nil)
	if got := NVDASettings(b); !reflect.DeepEqual(got, preset.NVDADefaults()) {
		t.Errorf("settings after nil = %+v, want NVDA's defaults", got)
	}
	// A key bound to a globalCommands script changes the settings,
	// fontAttributeReporting's braille bit and unicodeNormalization's Enabled
	// included, which SetNVDASettings puts back.
	b.announcer = &announcer{nvda: nvdaOf(b)}
	s = preset.NVDADefaults()
	s.Gestures = map[string]string{"kb:nvda+alt+a": "toggleReportFontAttributes", "kb:nvda+alt+l": "toggleReportLinks",
		"kb:nvda+alt+u": "speech_cycleUnicodeNormalization"}
	SetNVDASettings(b, &s)
	for _, k := range []string{"NVDA+Alt+a", "NVDA+Alt+a", "NVDA+Alt+l", "NVDA+Alt+u", "NVDA+Alt+u"} {
		nvdaKey(b, k)
	}
	if got := NVDASettings(b); got.ReportLinks || got.ReportFontAttributes || preset.NVDAFontAttributeReporting(got) != 2 ||
		preset.NVDAUnicodeNormalization(got) != preset.NVDABoolFlagEnabled {
		t.Errorf("after the bound keys: links %v, font attributes %d, normalization %q", got.ReportLinks,
			preset.NVDAFontAttributeReporting(got), preset.NVDAUnicodeNormalization(got))
	}
	SetNVDASettings(b, &s)
	if got := NVDASettings(b); !reflect.DeepEqual(got, s) || preset.NVDAFontAttributeReporting(got) != 0 {
		t.Errorf("settings set again = %+v, want %+v", got, s)
	}
	// Keep search history (virtualBuffers.findHistory) is set, saved with
	// NVDA+Control+C and put back with NVDA+Control+R, Enabled told apart
	// from Default.
	s = preset.NVDADefaults()
	preset.SetNVDAFindHistory(&s, preset.NVDABoolFlagDisabled)
	SetNVDASettings(b, &s)
	if got := NVDASettings(b); got.FindHistory || preset.NVDAFindHistory(got) != preset.NVDABoolFlagDisabled {
		t.Errorf("search history set Disabled: %v, %q", got.FindHistory, preset.NVDAFindHistory(got))
	}
	preset.SetNVDAFindHistory(&b.announcer.nvda.settings, preset.NVDABoolFlagEnabled)
	nvdaKey(b, "NVDA+Control+c")
	preset.SetNVDAFindHistory(&b.announcer.nvda.settings, preset.NVDABoolFlagDisabled)
	nvdaKey(b, "NVDA+Control+r")
	if got := NVDASettings(b); !got.FindHistory || preset.NVDAFindHistory(got) != preset.NVDABoolFlagEnabled {
		t.Errorf("search history saved Enabled, then reverted: %v, %q", got.FindHistory, preset.NVDAFindHistory(got))
	}
}

// A progress bar beeps every percent and speaks every 10 percent, by its
// output mode; a value that isn't a number says nothing. The last values are
// kept by the bar's place on screen, and a bar off screen gets nothing but
// its value when it is the focus.
func TestProgressUpdate(t *testing.T) {
	st := &nvdaState{settings: preset.NVDADefaults()}
	steps := []struct {
		mode  preset.NVDAProgressBarOutput
		value string
		want  []string
	}{
		{preset.NVDAProgressBeep, "10", []string{"(sound: progress beep 10%)"}},
		{preset.NVDAProgressBeep, "10.5", nil}, // less than a percent since the last beep
		{preset.NVDAProgressBeep, "12", []string{"(sound: progress beep 12%)"}},
		{preset.NVDAProgressBoth, "15", []string{"(sound: progress beep 15%)", "15 percent"}},
		{preset.NVDAProgressSpeak, "20", nil}, // 5 percent since it was last spoken
		{preset.NVDAProgressSpeak, "25%", []string{"25 percent"}},
		{preset.NVDAProgressSpeak, "250", []string{"100 percent"}}, // clamped
		{preset.NVDAProgressSpeak, "Loading", nil},
		{preset.NVDAProgressOff, "50", nil},
	}
	here := progressPlace{100, 20}
	onScreen := func() bool { return false }
	at := func(p progressPlace) func() progressPlace { return func() progressPlace { return p } }
	for i, s := range steps {
		st.settings.ProgressBarOutput = s.mode
		if got := progressBarChange(nil, st, s.value, false, onScreen, at(here)); !reflect.DeepEqual(got, s.want) {
			t.Errorf("%d: %s %q = %q, want %q", i, s.mode, s.value, got, s.want)
		}
	}
	// The last values are kept by the bar's centre on screen: a bar
	// elsewhere has its own; a bar re-created at the same place, with the
	// same value, doesn't beep again.
	st.settings.ProgressBarOutput = preset.NVDAProgressBeep
	if got := progressBarChange(nil, st, "10", false, onScreen, at(progressPlace{100, 60})); !reflect.DeepEqual(got, []string{"(sound: progress beep 10%)"}) {
		t.Errorf("another bar = %q", got)
	}
	if got := progressBarChange(nil, st, "10", false, onScreen, at(progressPlace{100, 60})); got != nil {
		t.Errorf("a bar re-created at the same place = %q, want nothing", got)
	}

	// Off screen, NVDA neither beeps nor speaks a percentage, nor records
	// it; focused, it speaks the value as any value change of the focus.
	// So it does with output off or a value that isn't a number, and a
	// focused bar that beeps doesn't also speak its value.
	st = &nvdaState{settings: preset.NVDADefaults()}
	offScreen := func() bool { return true }
	noPlace := func() progressPlace {
		t.Error("location asked for a bar NVDA doesn't beep for")
		return progressPlace{}
	}
	if got := progressBarChange(nil, st, "40", false, offScreen, noPlace); got != nil {
		t.Errorf("off screen = %q, want nothing", got)
	}
	if got := progressBarChange(nil, st, "40", true, offScreen, noPlace); !reflect.DeepEqual(got, []string{"40"}) {
		t.Errorf("focused off screen = %q, want the value", got)
	}
	if got := progressBarChange(nil, st, "40", true, onScreen, at(here)); !reflect.DeepEqual(got, []string{"(sound: progress beep 40%)"}) {
		t.Errorf("on screen after off screen = %q, want a beep", got)
	}
	if got := progressBarChange(nil, st, "Step 2", true, onScreen, noPlace); !reflect.DeepEqual(got, []string{"Step 2"}) {
		t.Errorf("focused, not a number = %q, want the value", got)
	}
	st.settings.ProgressBarOutput = preset.NVDAProgressOff
	if got := progressBarChange(nil, st, "60", true, func() bool { t.Error("off screen asked with output off"); return false }, noPlace); !reflect.DeepEqual(got, []string{"60"}) {
		t.Errorf("focused, output off = %q, want the value", got)
	}
	if got := progressBarChange(nil, st, "60", false, onScreen, noPlace); got != nil {
		t.Errorf("output off = %q, want nothing", got)
	}

	// With one of NVDA's own windows in front, nothing, focused or not, nor
	// is the value recorded; with reportBackgroundProgressBars on, the beep
	// as in the foreground, the value never spoken as the focus's.
	st = &nvdaState{settings: preset.NVDADefaults(), dialog: &elementsList{}}
	if got := progressBarChange(nil, st, "40", false, onScreen, noPlace); got != nil {
		t.Errorf("in the background = %q, want nothing", got)
	}
	if got := progressBarChange(nil, st, "Step 2", true, onScreen, noPlace); got != nil {
		t.Errorf("focused, in the background = %q, want nothing", got)
	}
	// The value isn't recorded: once the window closes, the same value beeps.
	st.dialog = nil
	if got := progressBarChange(nil, st, "40", false, onScreen, at(here)); !reflect.DeepEqual(got, []string{"(sound: progress beep 40%)"}) {
		t.Errorf("the window closed after a dropped value = %q, want a beep", got)
	}
	st = &nvdaState{settings: preset.NVDADefaults(), dialog: &elementsList{}}
	st.settings.ReportBackgroundProgressBars = true
	if got := progressBarChange(nil, st, "40", true, onScreen, at(here)); !reflect.DeepEqual(got, []string{"(sound: progress beep 40%)"}) {
		t.Errorf("in the background, background bars on = %q, want a beep", got)
	}
	if got := progressBarChange(nil, st, "Step 2", true, onScreen, noPlace); got != nil {
		t.Errorf("focused, not a number, in the background = %q, want nothing", got)
	}
	st.dialog = nil
	if got := progressBarChange(nil, st, "40", false, onScreen, at(here)); got != nil {
		t.Errorf("the window closed, the same value = %q, want nothing", got)
	}

	// The centre is NVDA's: left + width // 2, top + height // 2, in whole
	// screen pixels; (0, 0) with no location.
	if got, want := progressPlaceOf(screenRect{X: 10.5, Y: 20, W: 101, H: 9.9, OK: true}), (progressPlace{60, 24}); got != want {
		t.Errorf("progressPlaceOf = %v, want %v", got, want)
	}
	if got := progressPlaceOf(screenRect{X: 10, Y: 20}); got != (progressPlace{}) {
		t.Errorf("progressPlaceOf with no location = %v", got)
	}
}

// With passThroughAudioIndication off, NVDA says the mode instead of playing
// its sound.
func TestPassThroughIndication(t *testing.T) {
	b := &Browser{}
	a := &announcer{nvda: nvdaOf(b)}
	b.announcer = a
	b.nvda.mode = action.NVDAModeBrowse
	switchMode(a, a.nvda, action.NVDAModeFocus, true)
	a.nvda.settings.PassThroughAudioIndication = false
	switchMode(a, a.nvda, action.NVDAModeBrowse, false)
	if got, want := preset.NVDASaid(a.said), []string{"(sound: focus mode)", "Browse mode"}; !reflect.DeepEqual(got, want) {
		t.Errorf("NVDA said %q, want %q", got, want)
	}
}

// NVDA+Control+R puts back the saved configuration (the preset's settings,
// keyboard layout and speech modes, then what NVDA+Control+C saved), with
// the synth settings ring's values on Rate and speech in talk mode; pressed
// three times, NVDA's factory defaults. NVDA's settings dialog applies
// without saving.
func TestNVDAConfigurationKeys(t *testing.T) {
	b := &Browser{}
	b.announcer = &announcer{nvda: nvdaOf(b)}
	st := b.nvda
	press := func(key string) []string {
		t.Helper()
		b.announcer.said = nil
		if handled, _, _ := nvdaKey(b, key); !handled {
			t.Fatalf("%s not handled", key)
		}
		return preset.NVDASaid(b.announcer.said)
	}
	p := preset.NVDADefaults()
	p.ReportLinks = false
	modes := []preset.NVDASpeechMode{preset.NVDASpeechTalk, preset.NVDASpeechOff}
	SetNVDASettings(b, &p)
	SetNVDAKeyboardLayout(b, preset.NVDAKeyboardLaptop)
	SetNVDASpeechModes(b, modes)

	// Changes as NVDA's settings dialog (applied, not saved) and the keys
	// make them.
	st.settings.ReportHeadings = false
	st.layout = ""
	st.speechCycle = nil
	press("NVDA+2")
	press("NVDA+Control+ArrowUp") // Rate 55
	press("NVDA+Control+ArrowRight")
	press("NVDA+s")
	if got := press("NVDA+control+r"); !reflect.DeepEqual(got, []string{"Configuration applied"}) {
		t.Errorf("NVDA+Control+R said %q", got)
	}
	if !reflect.DeepEqual(st.settings, p) || st.layout != preset.NVDAKeyboardLaptop || !reflect.DeepEqual(st.speechCycle, modes) || speechOf(st) != preset.NVDASpeechTalk {
		t.Errorf("after NVDA+Control+R: settings %+v, layout %q, speech modes %q, speech %q", st.settings, st.layout, st.speechCycle, speechOf(st))
	}
	if r := ringOf(st); r.rate != 50 || r.current != ringInitial {
		t.Errorf("after NVDA+Control+R: ring %+v, want NVDA's defaults on Rate", *r)
	}

	// The layout is the laptop one again.
	press("NVDA+p")
	press("NVDA+Shift+Control+ArrowUp")
	saved := st.settings
	if got := press("NVDA+control+c"); !reflect.DeepEqual(got, []string{"Configuration saved"}) {
		t.Errorf("NVDA+Control+C said %q", got)
	}
	press("NVDA+Shift+Control+ArrowRight") // Rate boost
	press("NVDA+p")
	press("NVDA+control+r")
	if r := ringOf(st); !reflect.DeepEqual(st.settings, saved) || r.rate != 55 || r.current != ringInitial {
		t.Errorf("after saving and NVDA+Control+R: settings %+v, ring %+v", st.settings, *r)
	}
	if got := press("NVDA+control+r"); len(got) != 0 {
		t.Errorf("NVDA+Control+R twice said %q", got)
	}
	if got := press("NVDA+control+r"); !reflect.DeepEqual(got, []string{"Configuration restored to factory defaults"}) {
		t.Errorf("NVDA+Control+R three times said %q", got)
	}
	if r := ringOf(st); !reflect.DeepEqual(st.settings, preset.NVDADefaults()) || st.layout != "" || st.speechCycle != nil || r.rate != 50 {
		t.Errorf("after the reset: settings %+v, layout %q, speech modes %q, ring %+v", st.settings, st.layout, st.speechCycle, *r)
	}
	if got := press("NVDA+control+r"); len(got) != 0 {
		t.Errorf("NVDA+Control+R four times said %q", got)
	}
	press("NVDA+2")
	press("NVDA+control+r")
	if !reflect.DeepEqual(st.settings, saved) || st.layout != preset.NVDAKeyboardLaptop {
		t.Errorf("NVDA+Control+R after the reset: settings %+v, layout %q, want the saved ones", st.settings, st.layout)
	}

	// The Speech panel's driver settings are the ring's values, applied at
	// once; the synthesizer is speech.synth. NVDA+Control+C saves both,
	// NVDA+Control+R reverts both, factory defaults being OneCore's.
	a := b.announcer
	a.last = &preset.FocusedElement{} // focus mode: closing needs no page
	panelKey := func(k string) { settingsPanelKeyPressed(a, &vbuf{}, parseKey(k)) }
	openSettingsPanel(a, panelSpeech)
	panelKey("Alt+o") // Volume
	panelKey("Home")  // 100
	panelKey("Enter")
	setSynth(st, synthSilence)
	if got := press("NVDA+control+c"); len(got) != 0 {
		t.Errorf("NVDA+Control+C with No speech said %q, want nothing", got)
	}
	setSynth(st, synthOneCore)
	press("NVDA+Shift+Control+ArrowDown") // the ring on Rate (the laptop layout)
	press("NVDA+control+r")
	if r := ringOf(st); synthOf(st) != synthSilence || r.volume != 100 || r.rate != 55 {
		t.Errorf("NVDA+Control+R: synthesizer %v, ring %+v, want No speech, volume 100, rate 55", synthOf(st), *r)
	}
	press("NVDA+control+r")
	press("NVDA+control+r")
	if r := ringOf(st); synthOf(st) != synthOneCore || r.volume != 50 {
		t.Errorf("factory defaults: synthesizer %v, ring %+v, want OneCore, volume 50", synthOf(st), *r)
	}
	// NVDA+Control+C with the panel open saves what it changed (the
	// driver's settings, pre_configSave), which Cancel then keeps.
	openSettingsPanel(a, panelSpeech)
	panelKey("Alt+o")
	panelKey("End") // 0
	saveConfig(st)
	panelKey("PageUp") // 10
	panelKey("Escape")
	if st.ring.volume != 0 || savedConfig(st).ring.volume != 0 {
		t.Errorf("Cancel after NVDA+Control+C: volume %d (saved %d), want 0", st.ring.volume, savedConfig(st).ring.volume)
	}

	// With a configuration profile activated by hand, NVDA+P changes its
	// symbol level, not the normal configuration's; NVDA+Control+C saves
	// both, NVDA+Control+R drops the profile's unsaved change and leaves no
	// profile active (reset()).
	set := preset.NVDADefaults()
	set.Profiles = []preset.NVDAProfile{{Name: "Reading"}}
	SetNVDASettings(b, &set)
	manualActivate(st, profileNamed(st, "Reading"))
	press("NVDA+p") // most
	press("NVDA+control+c")
	if got := savedConfig(st).settings.SymbolLevel; got != preset.NVDASymbolSome {
		t.Errorf("NVDA+Control+C with a profile edited: nvda.ini's symbol level %q, want some", got)
	}
	if r := profileNamed(st, "Reading"); r.disk.settings.SymbolLevel != preset.NVDASymbolMost || !slices.Contains(r.disk.keys, "SymbolLevel") {
		t.Errorf("NVDA+Control+C: the profile's file has %q, symbol level %q", r.disk.keys, r.disk.settings.SymbolLevel)
	}
	press("NVDA+p") // all, unsaved
	if got := press("NVDA+control+r"); !reflect.DeepEqual(got, []string{"Configuration applied"}) || editedProfile(st) != nil || st.settings.SymbolLevel != preset.NVDASymbolSome {
		t.Errorf("NVDA+Control+R with a profile edited said %q: profile %v, symbol level %q", got, editedProfile(st), st.settings.SymbolLevel)
	}
	manualActivate(st, profileNamed(st, "Reading"))
	if got := st.settings.SymbolLevel; got != preset.NVDASymbolMost {
		t.Errorf("the profile activated again: symbol level %q, want its saved most", got)
	}
}
