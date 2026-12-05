package preset

import (
	"errors"
	"fmt"
)

// NVDASettings are the simulated NVDA's verbosity settings, as NVDA's
// settings dialog has them (its config.conf): what it reports of objects,
// which fields of a document it announces in browse mode, how browse mode
// behaves, and what the review cursor follows. NVDADefaults has NVDA's own
// defaults. NVDA+5, NVDA+6, NVDA+7 and NVDA+U change the ones they toggle
// while the session runs, as they do in NVDA.
type NVDASettings struct {
	// ProgressBarOutput is how a progress bar's value changes are reported
	// (progressBarUpdates.progressBarOutputMode; NVDA+U cycles it).
	ProgressBarOutput NVDAProgressBarOutput
	// ReportTableHeaders is which header cells' text NVDA says as the cursor
	// enters a table cell (reportTableHeaders): rows and columns by default.
	ReportTableHeaders NVDATableHeaders
	// MouseTextUnit is how much text under the pointer NVDA speaks
	// (mouse.mouseTextUnit): the paragraph by default ("" or
	// NVDAMouseParagraph), or the line, word or character.
	MouseTextUnit NVDAMouseTextUnit
	// ParagraphStyle is what Control+ArrowDown / ArrowUp move by
	// (documentNavigation.paragraphStyle): NVDA's buffer paragraph for
	// "application", the default, and "singleLineBreak" alike; lines between
	// blank lines for "multiLineBreak".
	ParagraphStyle NVDAParagraphStyle
	// ReportLineIndentation: moving by line in a text field, a line
	// indented otherwise than the last line read says so first, "4 space"
	// ("no indent" back at none), as a tone, or both (reportLineIndentation,
	// off by default: "" or NVDAIndentationOff). IgnoreBlankLinesForRLI
	// leaves blank lines out of it (ignoreBlankLinesForRLI).
	ReportLineIndentation NVDALineIndentation
	// ReportObjectDescriptions: an element's description is spoken
	// (reportObjectDescriptions). Off, an alert's text, which NVDA takes as
	// its description, isn't either. An aria-description still is on focus, with
	// ReportAriaDescription.
	ReportObjectDescriptions bool
	// ReportAriaDescription: an aria-description (Chromium's IA2
	// description-from "aria-description") is spoken
	// (annotations.reportAriaDescription): on focus even with
	// ReportObjectDescriptions off, and in browse mode as the cursor or say
	// all reads into its element, not only on focus and quick navigation.
	// Off, browse mode reads it only on focus and quick navigation, with
	// ReportObjectDescriptions.
	ReportAriaDescription bool
	// ReportDetails: "has details", "has comment", "has foot note" for an
	// element with aria-details (annotations.reportDetails). NVDA+D reads
	// the details either way.
	ReportDetails bool
	// ReportLinkType: "same page" for a link to a place in its own page
	// (documentFormatting.reportLinkType), with ReportLinks.
	ReportLinkType bool
	// SpeechInterruptForCharacters: a typed character (Space too, Shift at
	// most) or a lock key cancels NVDA's speech
	// (keyboard.speechInterruptForCharacters), a browse mode quick
	// navigation letter too. Off, it doesn't, nor does Shift pause it.
	SpeechInterruptForCharacters bool
	// SpeechInterruptForEnter: Enter cancels NVDA's speech
	// (keyboard.speechInterruptForEnter).
	SpeechInterruptForEnter bool
	// ReportPositionInfo: "2 of 5" and a focused heading's or tree item's
	// level are spoken (reportObjectPositionInformation).
	ReportPositionInfo bool
	// ReportKeyboardShortcuts: an element's aria-keyshortcuts is spoken
	// (reportKeyboardShortcuts).
	ReportKeyboardShortcuts bool
	// ReportDynamicContentChanges: live regions are spoken
	// (reportDynamicContentChanges; NVDA+5 toggles it). Off, an alert the
	// page inserts or reveals still is.
	ReportDynamicContentChanges bool
	ReportLinks                 bool // links
	ReportGraphics              bool // graphics
	ReportHeadings              bool // headings
	ReportLists                 bool // read-only lists (a list box isn't one)
	ReportTables                bool // tables; off, a focused unnamed table isn't announced either
	// IncludeLayoutTables: tables Chromium guesses are for layout (no
	// headers, a single row, …) are read, navigated and found with T as
	// tables (includeLayoutTables); off, by default, they are layout.
	IncludeLayoutTables bool
	// ReportTableCellCoords: "row 2", "column 3" as the cursor enters a
	// table cell (reportTableCellCoords).
	ReportTableCellCoords bool
	ReportBlockQuotes     bool // block quotes
	ReportGroupings       bool // named groupings (an unnamed one never is)
	// ReportLandmarks: landmarks and named regions. Off, NVDA doesn't
	// announce them as focus moves into them either.
	ReportLandmarks bool
	ReportArticles  bool // articles: off in NVDA by default
	ReportFigures   bool // figures
	ReportFrames    bool // frames (iframes)
	ReportHighlight bool // highlighted (marked) text
	// ReportSpellingErrors: "spelling error" / "grammar error" as reading
	// enters text with that marker (reportSpellingErrors2's speech, on by
	// default).
	ReportSpellingErrors bool
	ReportFontName       bool // the font (reportFontName)
	ReportFontSize       bool // its size, "12 pt" (reportFontSize)
	ReportFontAttributes bool // bold, italic, strikethrough, underlined (fontAttributeReporting's speech)
	// ReportSuperscriptsAndSubscripts: "superscript", "subscript", and
	// "baseline" back from one (reportSuperscriptsAndSubscripts).
	ReportSuperscriptsAndSubscripts bool
	ReportColor                     bool // "{color} on {background}" (reportColor)
	ReportAlignment                 bool // "align center" (reportAlignment)
	// ReportClickable: "clickable" as the cursor enters an element with
	// Chromium's click action (a mouse listener on an element that is
	// otherwise layout, a div with onclick), outermost only
	// (reportClickable).
	ReportClickable bool
	// MouseTracking: as the pointer moves (the hover action), NVDA speaks
	// the text under it (mouse.enableMouseTracking; NVDA+M toggles it).
	MouseTracking bool
	// ReportObjectRoleOnMouseEnter: as the pointer enters an object, NVDA
	// says its role and states first (mouse.reportObjectRoleOnMouseEnter,
	// off by default).
	ReportObjectRoleOnMouseEnter bool
	IgnoreBlankLinesForRLI       bool
	SayCapForCapitals            bool // "cap" with it: "cap", "A" (sayCapForCapitals)
	BeepForCapitals              bool // a beep before it: "(sound: capital beep)" (beepForCapitals)
	// AutoLanguageSwitching: text in another language (its lang attribute)
	// is read in it: with its symbols, and, as the synthesizer (OneCore's
	// English voices) has no voice for it, "German (not supported)" first
	// (autoLanguageSwitching with reportNotSupportedLanguage's speech, on
	// by default).
	AutoLanguageSwitching bool
	// ReportNotSupportedLanguage: how AutoLanguageSwitching reports a
	// language the synthesizer has no voice for
	// (speech.reportNotSupportedLanguage): "" or speech, "German (not
	// supported)"; beep, its name then a beep; off, nothing (its name only
	// with ReportLanguage).
	ReportNotSupportedLanguage NVDANotSupportedReport
	// ReportLanguage: the language's name as reading switches to it
	// ("French"; reportLanguage, off by default).
	ReportLanguage bool
	// AutoDialectSwitching: languages compare by their dialect too ("de-CH"
	// is German (Switzerland), not German), so a dialect of NVDA's own
	// language (English (United Kingdom)) is a language of its own
	// (autoDialectSwitching, off by default: compared by their root).
	AutoDialectSwitching bool
	// ReportParagraphIndentation: a paragraph's first line indent (CSS
	// text-indent) as text is read, "first line indent 0.39 inches"
	// (reportParagraphIndentation, off by default). NVDA has it only in
	// focused text (a field, a rich text editor), not in browse mode.
	ReportParagraphIndentation bool
	// DelayedCharacterDescriptions: moving by character, a character with
	// a description is followed, after a pause, by it: "b", "Bravo"
	// (delayedCharacterDescriptions, off by default).
	DelayedCharacterDescriptions bool
	// UseScreenLayout: links, buttons, fields and other inline elements
	// stay on the line with the text around them, as on screen
	// (useScreenLayout, NVDA+V toggles it); off, a new line starts at each
	// one.
	UseScreenLayout bool
	// EnableOnPageLoad: a page that loads starts in browse mode
	// (enableOnPageLoad); off, in focus mode.
	EnableOnPageLoad bool
	// AutoSayAllOnPageLoad: a page that loads in browse mode is read from
	// the top, after its title (autoSayAllOnPageLoad); off, NVDA says
	// "<title> document" and the first line.
	AutoSayAllOnPageLoad bool
	// AutoPassThroughOnFocusChange: NVDA switches to focus mode by itself
	// when focus lands on a field or widget in browse mode, and back when
	// it leaves (autoPassThroughOnFocusChange).
	AutoPassThroughOnFocusChange bool
	// AutoPassThroughOnCaretMove: moving the browse mode cursor onto a
	// field or widget focuses it and switches to focus mode, and an arrow
	// that can't move further in it goes back to browse mode, on past it
	// (autoPassThroughOnCaretMove, off by default).
	AutoPassThroughOnCaretMove bool
	// PassThroughAudioIndication: switching between browse and focus mode
	// plays a sound ("(sound: focus mode)"); off, NVDA says "Focus mode" /
	// "Browse mode" (passThroughAudioIndication).
	PassThroughAudioIndication bool
	// TrapNonCommandGestures: in browse mode, a key that isn't one of
	// NVDA's commands is kept from the page (trapNonCommandGestures).
	TrapNonCommandGestures bool
	// FollowFocus: the navigator object follows focus (followFocus; NVDA+7
	// toggles it).
	FollowFocus bool
	// FollowCaret: the review cursor follows the browse mode cursor
	// (followCaret; NVDA+6 toggles it).
	FollowCaret bool
	// UnicodeNormalization: speech is Unicode-normalised (NFKC, and
	// decorative letters NFKC keeps): "𝐁𝐨𝐥𝐝" is "Bold", "ﬁ" "fi"
	// (speech.unicodeNormalization, on by default). Moving onto such a
	// character spells what it normalises to, and with
	// ReportNormalizedForCharacterNavigation (on by default) says
	// "normalized" after it.
	UnicodeNormalization                   bool
	ReportNormalizedForCharacterNavigation bool
	// AllowSkimReadingInSayAll: a browse mode move during say all (by line,
	// paragraph, sentence or page, quick navigation) is made, then say
	// all goes on from there (keyboard.allowSkimReadingInSayAll, off by
	// default: the key stops say all).
	AllowSkimReadingInSayAll bool
	// SayAllReadingUnit: the chunk say all reads at a time, and moves the
	// cursor by (speech.sayAllReadingUnit, a sentence by default): a
	// sentence, a paragraph, or a line. "" is the sentence.
	SayAllReadingUnit NVDASayAllUnit
	// FollowMouse: the review cursor follows the mouse pointer, to the
	// character under it, as it moves (followMouse, off by default).
	FollowMouse bool
}

// NVDAProgressBarOutput is how NVDA reports a progress bar's value changes
// (its progressBarOutputMode).
type NVDAProgressBarOutput string

const (
	NVDAProgressBeep  NVDAProgressBarOutput = "beep"  // a beep for each percent (the default)
	NVDAProgressSpeak NVDAProgressBarOutput = "speak" // "40 percent" every 10 percent
	NVDAProgressBoth  NVDAProgressBarOutput = "both"  // both
	NVDAProgressOff   NVDAProgressBarOutput = "off"   // nothing
)

// NVDATableHeaders is which table headers NVDA reports (its
// ReportTableHeaders).
type NVDATableHeaders string

const (
	NVDATableHeadersRowsAndColumns NVDATableHeaders = "rowsAndColumns" // the default
	NVDATableHeadersRows           NVDATableHeaders = "rows"
	NVDATableHeadersColumns        NVDATableHeaders = "columns"
	NVDATableHeadersOff            NVDATableHeaders = "off"
)

// NVDAMouseTextUnit is the text unit NVDA reads under the pointer (its
// mouseTextUnit).
type NVDAMouseTextUnit string

const (
	NVDAMouseParagraph NVDAMouseTextUnit = "paragraph" // the default
	NVDAMouseLine      NVDAMouseTextUnit = "line"
	NVDAMouseWord      NVDAMouseTextUnit = "word"
	NVDAMouseCharacter NVDAMouseTextUnit = "character"
)

// NVDANotSupportedReport is how NVDA reports a language its synthesizer
// doesn't support (its reportNotSupportedLanguage).
type NVDANotSupportedReport string

const (
	NVDANotSupportedSpeech NVDANotSupportedReport = "speech" // "German (not supported)" (the default)
	NVDANotSupportedBeep   NVDANotSupportedReport = "beep"   // "German", then a beep
	NVDANotSupportedOff    NVDANotSupportedReport = "off"    // nothing
)

// NVDASayAllUnit is the reading chunk NVDA's say all reads at a time (its
// sayAllReadingUnit).
type NVDASayAllUnit string

const (
	NVDASayAllSentence  NVDASayAllUnit = "sentence"  // the default
	NVDASayAllParagraph NVDASayAllUnit = "paragraph" // a paragraph
	NVDASayAllLine      NVDASayAllUnit = "line"      // a line
)

// NVDALineIndentation is how NVDA reports a line's indentation (its
// ReportLineIndentation).
type NVDALineIndentation string

const (
	NVDAIndentationOff    NVDALineIndentation = "off"    // nothing (the default)
	NVDAIndentationSpeech NVDALineIndentation = "speech" // "4 space", "tab", "no indent"
	NVDAIndentationTones  NVDALineIndentation = "tones"  // a tone higher for each space
	NVDAIndentationBoth   NVDALineIndentation = "both"   // both
)

// NVDAParagraphStyle is NVDA's paragraph navigation style (its
// ParagraphNavigationFlag).
type NVDAParagraphStyle string

const (
	NVDAParagraphApplication     NVDAParagraphStyle = "application" // the default
	NVDAParagraphSingleLineBreak NVDAParagraphStyle = "singleLineBreak"
	NVDAParagraphMultiLineBreak  NVDAParagraphStyle = "multiLineBreak"
)

// NVDADefaults are NVDA's own default settings (its configSpec).
func NVDADefaults() NVDASettings {
	return NVDASettings{
		ReportObjectDescriptions:               true,
		ReportAriaDescription:                  true,
		ReportDetails:                          true,
		ReportLinkType:                         true,
		SpeechInterruptForCharacters:           true,
		SpeechInterruptForEnter:                true,
		ReportPositionInfo:                     true,
		ReportKeyboardShortcuts:                true,
		ReportDynamicContentChanges:            true,
		ProgressBarOutput:                      NVDAProgressBeep,
		ReportLinks:                            true,
		ReportGraphics:                         true,
		ReportHeadings:                         true,
		ReportLists:                            true,
		ReportTables:                           true,
		ReportTableHeaders:                     NVDATableHeadersRowsAndColumns,
		ReportTableCellCoords:                  true,
		ReportBlockQuotes:                      true,
		ReportGroupings:                        true,
		ReportLandmarks:                        true,
		ReportArticles:                         false,
		ReportFigures:                          true,
		ReportFrames:                           true,
		ReportHighlight:                        true,
		ReportSpellingErrors:                   true,
		AutoLanguageSwitching:                  true,
		UnicodeNormalization:                   true,
		ReportNormalizedForCharacterNavigation: true,
		ReportClickable:                        true,
		ParagraphStyle:                         NVDAParagraphApplication,
		UseScreenLayout:                        true,
		MouseTracking:                          true,
		EnableOnPageLoad:                       true,
		AutoSayAllOnPageLoad:                   true,
		AutoPassThroughOnFocusChange:           true,
		PassThroughAudioIndication:             true,
		TrapNonCommandGestures:                 true,
		FollowFocus:                            true,
		FollowCaret:                            true,
	}
}

// settingsOrDefaults is *s, or NVDA's defaults for nil.
func settingsOrDefaults(s *NVDASettings) NVDASettings {
	if s == nil {
		return NVDADefaults()
	}
	return *s
}

// layoutNVDA reports whether NVDA presents a field of kind (an nvdaRole
// kind) named name as layout under s: one whose report setting is off
// (ControlField.getPresentationCategory's verbosity check, for the caret,
// say all, focus and quick navigation). readOnlyList is set for a list
// that is read-only (a plain list, not a list box).
func layoutNVDA(s NVDASettings, kind, name string, readOnlyList bool) bool {
	switch kind {
	case "LINK":
		return !s.ReportLinks
	case "GRAPHIC":
		return !s.ReportGraphics
	case "HEADING":
		return !s.ReportHeadings
	case "BLOCKQUOTE":
		return !s.ReportBlockQuotes
	case "GROUPING":
		return name == "" || !s.ReportGroupings
	case "TABLE", "TABLECELL", "TABLEROWHEADER", "TABLECOLUMNHEADER":
		return !s.ReportTables
	case "LIST", "LISTITEM":
		return readOnlyList && !s.ReportLists
	case "ARTICLE":
		return !s.ReportArticles
	case "MARKED_CONTENT":
		return !s.ReportHighlight
	case "FRAME", "INTERNALFRAME":
		return !s.ReportFrames
	case "LANDMARK", "FORM": // a named form is a landmark to NVDA
		return !s.ReportLandmarks
	case "REGION":
		return name == "" || !s.ReportLandmarks
	case "FIGURE", "CAPTION":
		return !s.ReportFigures
	}
	return false
}

// NVDAProgressValue is fe's value as NVDA reads it for a progress bar
// update (its IAccessible value: Chromium's aria-valuetext, else the
// number), and whether fe is a progress bar to NVDA (a progressbar or a
// meter) that isn't hidden.
func NVDAProgressValue(fe *FocusedElement) (string, bool) {
	if fe == nil || fe.Ignored {
		return "", false
	}
	e := elementOf(fe)
	if roleOfNVDA(e).kind != "PROGRESSBAR" {
		return "", false
	}
	return spokenValue(fe.Value, fe.ValueText, fe.Aria), true
}

// validateNVDASettings is what is wrong with s, nil when nothing is.
func validateNVDASettings(s NVDASettings) error {
	var errs []error
	switch s.ProgressBarOutput {
	case NVDAProgressBeep, NVDAProgressSpeak, NVDAProgressBoth, NVDAProgressOff:
	default:
		errs = append(errs, fmt.Errorf("NVDASettings.ProgressBarOutput: unknown output %q", s.ProgressBarOutput))
	}
	switch s.ReportTableHeaders {
	case NVDATableHeadersRowsAndColumns, NVDATableHeadersRows, NVDATableHeadersColumns, NVDATableHeadersOff:
	default:
		errs = append(errs, fmt.Errorf("NVDASettings.ReportTableHeaders: unknown value %q", s.ReportTableHeaders))
	}
	switch s.ParagraphStyle {
	case "", NVDAParagraphApplication, NVDAParagraphSingleLineBreak, NVDAParagraphMultiLineBreak: // "" is the default
	default:
		errs = append(errs, fmt.Errorf("NVDASettings.ParagraphStyle: unknown style %q", s.ParagraphStyle))
	}
	switch s.MouseTextUnit {
	case "", NVDAMouseParagraph, NVDAMouseLine, NVDAMouseWord, NVDAMouseCharacter: // "" is the paragraph
	default:
		errs = append(errs, fmt.Errorf("NVDASettings.MouseTextUnit: unknown unit %q", s.MouseTextUnit))
	}
	switch s.ReportLineIndentation {
	case "", NVDAIndentationOff, NVDAIndentationSpeech, NVDAIndentationTones, NVDAIndentationBoth: // "" is off
	default:
		errs = append(errs, fmt.Errorf("NVDASettings.ReportLineIndentation: unknown value %q", s.ReportLineIndentation))
	}
	switch s.ReportNotSupportedLanguage {
	case "", NVDANotSupportedSpeech, NVDANotSupportedBeep, NVDANotSupportedOff: // "" is speech
	default:
		errs = append(errs, fmt.Errorf("NVDASettings.ReportNotSupportedLanguage: unknown value %q", s.ReportNotSupportedLanguage))
	}
	switch s.SayAllReadingUnit {
	case "", NVDASayAllSentence, NVDASayAllParagraph, NVDASayAllLine: // "" is the sentence
	default:
		errs = append(errs, fmt.Errorf("NVDASettings.SayAllReadingUnit: unknown unit %q", s.SayAllReadingUnit))
	}
	return errors.Join(errs...)
}
