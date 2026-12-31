package preset

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/dlclark/regexp2"
	"golang.org/x/text/language"

	"github.com/agenticcliorchestra/aclio-go-browser/nvdalocale"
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
	// ReportBackgroundProgressBars: a progress bar's value changes are
	// reported while one of NVDA's own windows is in front of the page
	// (progressBarUpdates.reportBackgroundProgressBars, off by default:
	// eventHandler.shouldAcceptEvent lets valueChange through from a window
	// in the background only with it on, and ProgressBar.event_valueChange
	// returns for a bar not isInForeground without it).
	ReportBackgroundProgressBars bool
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
	// its description, isn't either.
	ReportObjectDescriptions bool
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
	// ReportHelpBalloons: notifications are spoken
	// (presentation.reportHelpBalloons, Object Presentation's "Report
	// notifications"): the Windows toast Chrome shows for a page's web
	// notification, which NVDA speaks as a Notification's event_alert (see
	// the session's notifications.go). Off, NVDA says nothing of it.
	ReportHelpBalloons bool
	ReportLinks        bool // links
	ReportGraphics     bool // graphics
	ReportHeadings     bool // headings
	ReportLists        bool // read-only lists (a list box isn't one)
	ReportTables       bool // tables; off, a focused unnamed table isn't announced either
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
	// SpellingErrorReport is how ReportSpellingErrors reports an error
	// (reportSpellingErrors2's flags, speech by default): "" or speech,
	// "spelling error"; sound, NVDA's error sound, "(sound: text error)",
	// instead; speechAndSound, the sound, then "spelling error"; braille,
	// neither (NVDA shows it in braille only), AlertForSpellingErrors
	// still alerting. "out of spelling error" is said with speech or sound.
	SpellingErrorReport NVDASpellingErrorReport
	// ReportRevisions: inserted and deleted content (<ins>, <del>) says
	// "inserted" / "deleted" (documentFormatting.reportRevisions, on by
	// default). Off, it is layout: read as its text alone, though A still
	// finds it.
	ReportRevisions      bool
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
	// AudioCoordinatesOnMouseMove: as the pointer moves, NVDA beeps before
	// it speaks (mouseHandler.playAudioCoordinates), a 40 ms tone whose
	// pitch tells the pointer's height on the screen (220 Hz at the bottom
	// to 880 Hz at the top) and whose left and right volumes its place
	// across, recorded as "(sound: audio coordinates 550 Hz, left 42, right
	// 42)" in every speech mode, never cut off; not while NVDA sleeps
	// (mouse.audioCoordinatesOnMouseMove, off by default;
	// toggleMouseAudioCoordinates toggles it).
	AudioCoordinatesOnMouseMove bool
	// AudioCoordinatesDetectBrightness: the beep's volume follows the
	// brightness of the screen at the pointer, from a tenth for black to
	// whole for white (mouse.audioCoordinates_detectBrightness, off by
	// default).
	AudioCoordinatesDetectBrightness bool
	// ReportMouseShapeChanges: as the pointer moves onto another shape
	// (the CSS cursor under it, as Chrome sets the Windows cursor), NVDA
	// says "<name> cursor" (mouse.reportMouseShapeChanges, off by default;
	// mouseHandler.updateMouseShape on the cursor object's nameChange,
	// then _reportShape's ui.message), with mouse tracking off too. The
	// names are the cursor object's accName: "Normal" for the arrow,
	// "Edit" for the I-beam, "Unknown" for Chrome's hand over a link
	// (session's mouseShapeNames).
	ReportMouseShapeChanges bool
	IgnoreBlankLinesForRLI  bool
	SayCapForCapitals       bool // "cap" with it: "cap", "A" (sayCapForCapitals)
	BeepForCapitals         bool // a beep before it: "(sound: capital beep)" (beepForCapitals)
	// AutoLanguageSwitching: text in another language (its lang attribute)
	// is read in it: with its symbols, and, when the synthesizer has no
	// voice for it (OneCore's English voices, without
	// OneCoreVoiceLanguages), "German (not supported)" first
	// (autoLanguageSwitching with reportNotSupportedLanguage's speech, on
	// by default). eSpeak NG has a voice for almost every language.
	AutoLanguageSwitching bool
	// OneCoreVoiceLanguages are the languages of the Windows OneCore voices
	// installed besides English (United States)'s, as Windows names their
	// locales ("fr-FR", "de-DE"): OneCore's availableLanguages, which
	// languageIsSupported compares by root, so with "fr-FR" a lang="fr" or
	// lang="fr-CA" passage switches voice without "French (not
	// supported)". None by default. They are the machine's, not nvda.ini:
	// NVDA+Control+R and factory defaults keep them, and a profile can't
	// override them. The synth settings ring's voices stay
	// NVDAOneCoreVoices.
	OneCoreVoiceLanguages []string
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
	// TrustVoiceLanguage: NVDA processes its own text (text without a
	// language, or in the default language) in the synthesizer's voice's
	// language rather than its interface language: symbols, spelling and
	// character descriptions, key names, input help and MathCAT's language
	// (speech.trustVoiceLanguage, on by default; speech.getCurrentLanguage).
	// OneCore's voice is the first in NVDA's language
	// (OneCoreVoiceLanguages), else English (United States)'s; eSpeak NG's
	// is NVDA's language. Off, NVDA's language. Its wording (roles, states,
	// messages) is NVDA's language's either way.
	TrustVoiceLanguage bool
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
	// EnableOnPageLoad: a page that loads, and the start page at NVDA's
	// first focus there, starts in browse mode (enableOnPageLoad); off, in
	// focus mode.
	EnableOnPageLoad bool
	// AutoSayAllOnPageLoad: a page that loads in browse mode is read from
	// the top, after its title (autoSayAllOnPageLoad); off, NVDA says
	// "<title> document" and the first line.
	AutoSayAllOnPageLoad bool
	// NativeSelectionMode: each page that loads starts in native selection
	// mode, silently, NVDA's selection put into the page ("Native selection
	// mode on page load", virtualBuffers.nativeSelectionMode, a feature
	// flag disabled by default); off, a page starts with it off.
	NativeSelectionMode bool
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
	// TouchScreen: the simulated desktop has a touch screen NVDA can use
	// (touchHandler.touchSupported: an installed copy with UI Access on a
	// machine with touch input), off by default. On, NVDA takes touch
	// gestures (the nvdaTouch action) while TouchEnabled is on, NVDA+Control+
	// Alt+T toggles TouchEnabled ("Touch interaction disabled"), and the
	// Browse Mode panel's "Touch navigation elements" list is enabled and
	// the settings dialog has its Touch Interaction category; off,
	// NVDA+Control+Alt+T says "Touch interaction not supported". It is the
	// machine, not nvda.ini: configuration profiles don't hold it.
	TouchScreen bool
	// StickyKeys: Windows' Sticky Keys is on (Settings > Accessibility >
	// Keyboard, SystemParametersInfo's STICKYKEYS SKF_STICKYKEYSON), off by
	// default. NVDA's keyboardHandler reads its flags on every key-down
	// (winUser.getSystemStickyKeys) and latches its own key as Windows
	// latches Shift, Control and Alt (_handleNVDAModifierKey): the NVDA key
	// pressed alone stays held for the next key, so Insert, then T, is
	// NVDA+T; pressed again it locks (StickyKeysLockModifiers) or releases.
	// While it is on, NVDA's key pressed twice is no longer passed through.
	// Windows' own latching of Shift, Control and Alt isn't simulated. It
	// is the machine, not nvda.ini: configuration profiles don't hold it,
	// and NVDA+Control+R and factory defaults keep it, as they keep the
	// two below.
	StickyKeys bool
	// StickyKeysAudibleFeedback: Sticky Keys' "Play a sound when modifier
	// keys are pressed and released" (SKF_AUDIBLEFEEDBACK, on by default
	// in Windows): NVDA beeps as it latches or locks its key
	// (tones.beep(1984, 60)) and as it releases it (tones.beep(496, 60)).
	StickyKeysAudibleFeedback bool
	// StickyKeysLockModifiers: Sticky Keys' "Lock modifier keys when pressed
	// twice in a row" (SKF_TRISTATE, on by default in Windows): the latched
	// NVDA key pressed again locks, so it stays for every key until a third
	// press releases it. Off, the second press releases it.
	StickyKeysLockModifiers bool
	// TouchEnabled: NVDA's touch interaction support is on (touch.enabled,
	// on by default; NVDA+Control+Alt+T toggles it, and the Touch
	// Interaction panel's "Enable touch interaction support"). Only with
	// TouchScreen.
	TouchEnabled bool
	// TouchTyping: touch typing mode (touch.touchTyping, off by default;
	// the Touch Interaction panel's "Touch typing mode"): lifting the
	// finger (hover up) from a key of Windows' touch keyboard presses it,
	// where off it takes a double tap (touch_hoverUp). The simulation has
	// no touch keyboard, so on a web page it changes nothing: a hover up
	// is never on a touch keyboard key.
	TouchTyping bool
	// EdgeGestures: NVDA tells apart touch gestures that start from a
	// screen edge (touch.edgeGestures, off by default; the Touch
	// Interaction panel's "Enable edge gestures"): an nvdaTouch action with
	// an edge is that edge's gesture ("ts:left_flickRight", "left edge
	// flick right"), which only a binding of Gestures runs. Off, NVDA drops
	// the edge (touchHandler._getEdge): the gesture is the plain one.
	EdgeGestures bool
	// TouchNavigationElements are the element types browse mode's touch
	// navigation cycles through after "default" (a flick down / up in
	// browse touch mode), as NVDATouchNavigationElements names them
	// ("heading", "link"; virtualBuffers.browseModeTouchNavigationElements).
	// Nil (NVDA's default) is heading, link, formField, list and table; an
	// empty, non-nil list leaves "default" alone.
	TouchNavigationElements []string
	// FindHistory: NVDA's Find dialog keeps the text searched for in a
	// search history, its field an editable combo box whose drop down holds
	// it ("Keep search history", virtualBuffers.findHistory, on by default);
	// off, the field is a plain edit and searches aren't added to the
	// history (the text searched for last is still put in the field). NVDA's
	// is a three-way feature flag: true is its Default (Enabled) or Enabled,
	// false Disabled (see NVDAFindHistory).
	FindHistory bool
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
	// "normalized" after it. NVDA's is a three-way feature flag: true is
	// its Default (Enabled) or Enabled, false Disabled (see
	// NVDAUnicodeNormalization).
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
	// SimpleReviewMode: object navigation (NVDA+Numpad8 / 2 / 4 / 6 and
	// their laptop keys) passes through layout objects (unnamed sections,
	// paragraphs, groupings, empty text) to their content: the simple
	// parent, first child, previous and next object. Off, it walks the
	// plain tree, each layout object an object of its own
	// (reviewCursor.simpleReviewMode, on by default). The flattened view
	// (NVDA+Numpad3 / 9) is simple either way, as in NVDA.
	SimpleReviewMode bool
	// NVDA's input composition settings (config's [inputComposition], all
	// on by default; the Input Composition panel's check boxes), for text
	// composed through an input method (the type action's Composition).
	// AutoReportAllCandidates: a candidate list that shows, or changes,
	// is read through, every candidate's number and name
	// (autoReportAllCandidates).
	AutoReportAllCandidates bool
	// AnnounceSelectedCandidate: the selected candidate is spoken, its
	// number, name and description; on, composition updates while a
	// candidate is selected aren't (announceSelectedCandidate).
	AnnounceSelectedCandidate bool
	// AlwaysIncludeShortCharacterDescriptionInCandidateName: a candidate's
	// name says each of its characters "{symbol} as in {description}", by
	// its first character description
	// (alwaysIncludeShortCharacterDescriptionInCandidateName).
	AlwaysIncludeShortCharacterDescriptionInCandidateName bool
	// ReportReadingStringChanges: the characters a reading string's
	// change inserts are spoken (reportReadingStringChanges).
	ReportReadingStringChanges bool
	// ReportCompositionStringChanges: the characters a composition
	// string's change inserts are spoken (reportCompositionStringChanges).
	ReportCompositionStringChanges bool
	// ReportLinkType: a link into the page it is on says "same page"
	// (documentFormatting.reportLinkType, on by default: its link type
	// states, processAndLabelStates' STATES_LINK_TYPE).
	ReportLinkType bool
	// ReportMultiSelect: a list box, tree, grid or other element that
	// allows several items selected (Chromium's multiselectable, from
	// aria-multiselectable or a <select multiple>) says "multi-select"
	// (presentation.reportMultiSelect, off by default). Never on a list
	// item, tree item, menu item, row, cell or check box.
	ReportMultiSelect bool
	// ReportDetails: an element with aria-details says "has details" ("has
	// comment", "has foot note") as it is spoken as an object: on focus, in
	// focus mode, NVDA+Tab and on mouse enter (annotations.reportDetails, on
	// by default). NVDA's browse mode text speech doesn't check it, so
	// reading by line, say all and quick navigation still say it.
	ReportDetails bool
	// ReportAriaDescription: an aria-description (not an aria-describedby
	// or title description) is spoken as an annotation
	// (annotations.reportAriaDescription, on by default): in browse mode by
	// line, character, word and in say all, where no other description is,
	// and on focus and quick navigation even with ReportObjectDescriptions
	// off.
	ReportAriaDescription bool
	// CancelExpiredFocusSpeech is the Advanced panel's "Attempt to cancel
	// speech for expired focus events:" (featureFlag.cancelExpiredFocusSpeech,
	// integer(0, 2, default=0)): NVDAExpiredFocusDefault (0, "Default
	// (Yes)"), NVDAExpiredFocusYes or NVDAExpiredFocusNo. With No
	// (speech.manager's _shouldCancelExpiredFocusEvents false), NVDA attaches
	// no FocusLossCancellableSpeechCommand to focus speech, so the focus
	// speech of the elements focus passed through in one batch is spoken in
	// full, not cut off as focus moves on. Keys, Shift and menus still cut it
	// off as before.
	CancelExpiredFocusSpeech NVDAExpiredFocusSpeech
	// SpeechDictsUseModernRegex is the Advanced panel's "Use modern regular
	// expression engine for speech dictionary entries:"
	// (featureFlag.speechDictsUseModernRegex, a BoolFlag feature flag whose
	// default behaviour is disabled): "" or NVDABoolFlagDefault,
	// NVDABoolFlagEnabled or NVDABoolFlagDisabled. Enabled, a regular
	// expression entry of the speech dictionaries is compiled with the regex
	// module in its VERSION1 mode, whose \w takes every combining mark, as
	// the word types' always are (speechDictHandler.types._selectRegexEngine);
	// else with Python's re, whose \w takes no mark: a \w+ entry turns "אָב"
	// into two matches around the mark, not one. Unix shell-style wildcard
	// entries always use re. See NVDASpeechDictsUseModernRegex.
	SpeechDictsUseModernRegex NVDABoolFlag
	// LoadChromiumVBufOnBusyState is the Advanced panel's "Load Chromium
	// virtual buffer when document busy." (virtualBuffers.loadChromiumVBufOnBusyState,
	// a BoolFlag feature flag whose default behaviour is enabled): "" or
	// NVDABoolFlagDefault, NVDABoolFlagEnabled or NVDABoolFlagDisabled.
	// Disabled, chromium.Document's treeInterceptorClass adds the BUSY state
	// to those that keep a document from getting a browse mode document, so
	// a top document Chromium reports busy gets none: NVDA stays in focus
	// mode. Chromium exposes STATE_SYSTEM_BUSY on a document only while it
	// has no children (ax_platform_node_win.cc, crbug 1292018), and Blink's
	// root web area is busy only while it loads (aria-busy on <html> or
	// <body> doesn't make it so). See NVDALoadChromiumVBufOnBusy.
	LoadChromiumVBufOnBusyState NVDABoolFlag
	// TextParagraphRegex is the Advanced panel's "Regular expression for
	// text paragraph navigation" (virtualBuffers.textParagraphRegex): the
	// pattern P and Shift+P look for in a paragraph (browseMode's
	// _quickNavScript, re.search). "" is NVDA's default,
	// NVDADefaultTextParagraphRegex (configDefaults.DEFAULT_TEXT_PARAGRAPH_REGEX).
	// It must compile (AdvancedPanel.isValid); it is run as a .NET-style
	// regular expression (regexp2), which reads Python's syntax for all but
	// a few constructs, its \w, \W, \b and \B rewritten to re's word
	// characters. See NVDATextParagraphRegexOf and
	// CompileNVDATextParagraphRegex.
	TextParagraphRegex string
	// AlertForSpellingErrors: typing a space or punctuation after a word
	// with a spelling error marker (here: a CSS spelling-error highlight,
	// as NVDA+F reports it) plays NVDA's error sound, "(sound: text error)"
	// (keyboard.alertForSpellingErrors, on by default; not with
	// ReportSpellingErrors off, nor in the off and on-demand speech modes;
	// with any SpellingErrorReport).
	AlertForSpellingErrors bool
	// BeepForLowercaseWithCapsLock: a lowercase letter typed while Caps
	// Lock is on (a CapsLock press toggles it: "caps lock on") beeps,
	// "(sound: lowercase with caps lock beep)"
	// (keyboard.beepForLowercaseWithCapslock, on by default).
	BeepForLowercaseWithCapsLock bool
	// SpeechInterruptForCharacters: a typed character (a character key,
	// with Shift at most; Shift, Caps Lock, Num Lock and Scroll Lock alone)
	// cuts NVDA's speech off (keyboard.speechInterruptForCharacters, on by
	// default); off, only command keys do.
	SpeechInterruptForCharacters bool
	// SpeechInterruptForEnter: Enter cuts NVDA's speech off
	// (keyboard.speechInterruptForEnter, on by default).
	SpeechInterruptForEnter bool
	// SymbolLevel is the symbols NVDA speaks by name (speech.symbolLevel;
	// NVDA+P cycles it from here): "" or "some", the default, "none",
	// "most" or "all".
	SymbolLevel NVDASymbolLevel
	// SpeakTypedCharacters is where NVDA speaks each typed character
	// (keyboard.speakTypedCharacters; NVDA+2 cycles it from here): ""
	// or "editControls", the default, "off" or "always".
	SpeakTypedCharacters NVDATypingEcho
	// SpeakTypedWords is where NVDA speaks each typed word as a non-word
	// character ends it (keyboard.speakTypedWords; NVDA+3 cycles it from
	// here): "" or "off", the default, "editControls" or "always".
	SpeakTypedWords NVDATypingEcho
	// SpeakCommandKeys: a command key's name is spoken before it does
	// anything ("NVDA plus t"; keyboard.speakCommandKeys, off by default;
	// NVDA+4 toggles it).
	SpeakCommandKeys bool
	// CapsLockNVDAKey: Caps Lock is one of NVDA's modifier keys, so
	// `CapsLock+T` is NVDA+T (keyboard.NVDAModifierKeys with its CapsLock
	// bit; off by default, NVDA's default 6 being the numpad and extended
	// Insert keys alone). Off, Caps Lock is a plain toggle key: pressed
	// alone NVDA says "caps lock on" / "caps lock off", and `CapsLock+T` is
	// Caps Lock pressed, then T. On, Caps Lock pressed alone does nothing.
	CapsLockNVDAKey bool
	// NumpadInsertNVDAKey: the numpad's Insert key (`Numpad0` with Num Lock
	// off, VK_INSERT not extended) is one of NVDA's modifier keys, so
	// `Numpad0+T` is NVDA+T and `Numpad0` alone does nothing
	// (keyboard.NVDAModifierKeys with its NUMPAD_INSERT bit, 2; on by
	// default). Off, or with Num Lock on (the key is then VK_NUMPAD0), it
	// is a plain key: `Numpad0+T` is Numpad0 pressed, then T.
	NumpadInsertNVDAKey bool
	// InsertNVDAKey: the extended Insert key (`Insert`) is one of NVDA's
	// modifier keys, so `Insert+T` is NVDA+T and `Insert` alone does
	// nothing (keyboard.NVDAModifierKeys with its EXTENDED_INSERT bit, 4; on
	// by default). Off, it is a plain key that reaches the page: `Insert+T`
	// is Insert pressed, then T.
	//
	// NVDA takes no fewer than one NVDA key: Validate refuses settings with
	// CapsLockNVDAKey, NumpadInsertNVDAKey and InsertNVDAKey all off, as the
	// Keyboard panel's isValid does. `NVDA+` is the NVDA key, whichever it
	// is; the NVDA key pressed alone (`NVDA`) is the first of extended
	// Insert, numpad Insert and Caps Lock that is one, as
	// getNVDAModifierKeys lists them.
	InsertNVDAKey bool
	// MaxLineLength is the most characters on one line of NVDA's browse
	// mode buffer, the space after a word counted, past which a line wraps
	// at the last word start or text edge within it, else right at it
	// (virtualBuffers.maxLineLength; NVDA's getLineOffsets): 0 is NVDA's
	// default, 100; NVDA's dialog takes up to 1000. NVDAMaxLineLengthUnbounded (-1) is NVDA's 0:
	// "lines are no longer split by length" (NVDA 2027.2; VBuf_getLineOffsets
	// wraps by length only when maxLineLength > 0).
	MaxLineLength int
	// LinesPerPage is how many lines Page Down / Page Up (with Shift,
	// selecting) move in browse mode (virtualBuffers.linesPerPage): 0 is
	// NVDA's default, 25; NVDA's dialog takes 5 to 150.
	LinesPerPage int
	// MaxSelectionReportingLength is how long a selection is from which
	// NVDA says how many characters it has ("600 characters selected")
	// instead of its text (speech.maxSelectionReportingLength): 0 is NVDA's
	// default, 512; 1 to 10000.
	MaxSelectionReportingLength int
	// CLDRSymbols: NVDA's "cldr" symbol dictionary ("Unicode Consortium
	// data (including emoji)") is on, naming emoji and other characters
	// ("✅" "check mark button"; speech.symbolDictionaries, on by
	// default). Off, they are left as they are.
	CLDRSymbols bool
	// SymbolRepeatAnnounceThreshold is how long a run of one symbol is
	// from which NVDA speaks it as a count ("4 star"; the Speech panel's
	// "Count repeated symbols from (0 = off)",
	// speech.symbolRepeatAnnounceThreshold): 0 is NVDA's default, 4;
	// configSpec takes 0 to 100. NVDASymbolRepeatAnnounceOff (-1) is NVDA's
	// 0: no run is counted. A shorter run is spoken one symbol at a time,
	// each symbol processed on its own.
	SymbolRepeatAnnounceThreshold int
	// BrailleShowMessages is whether and how long NVDA's braille display
	// shows its messages (braille.showMessages, the Braille panel's "Show
	// messages"): the ui.messages the simulation shows ("no next heading", "Pass next key
	// through") and a live region's text, with Preset.NVDABraille on. ""
	// is NVDA's default, NVDABrailleMessagesUseTimeout.
	BrailleShowMessages NVDABrailleShowMessages
	// BrailleMessageTimeout is how many seconds a braille message stays
	// with BrailleShowMessages NVDABrailleMessagesUseTimeout
	// (braille.messageTimeout, the Braille panel's "Message timeout
	// (sec)"): 0 is NVDA's default, 4; configSpec takes 1 to 20.
	BrailleMessageTimeout int
	// BrailleSpeakOnRouting is braille.speakOnRouting (the Braille panel's
	// "Speak character when routing cursor in text"): with
	// Preset.NVDABraille on, routing the cursor in text with a routing key
	// (braille:routing3) spells the character it lands on
	// (_speakOnRouting). Off, NVDA's default, routing says nothing.
	BrailleSpeakOnRouting bool
	// BrailleSpeakOnNavigatingByUnit is braille.speakOnNavigatingByUnit
	// (the Braille panel's "Speak when navigating by line or paragraph",
	// off by default): with Preset.NVDABraille on, braille:previousLine /
	// braille:nextLine (and the scroll keys where they move a line) cancel
	// NVDA's speech and speak the line they move to, as speakTextInfo with
	// reason CARET (TextInfoRegion's _speakOnNavigatingByUnit), in browse
	// mode, a focused field and review. Off, they say nothing.
	BrailleSpeakOnNavigatingByUnit bool
	// BrailleInterruptSpeechWhileScrolling is the Braille panel's
	// "Interrupt speech while scrolling" (braille.interruptSpeechWhileScrolling,
	// a BoolFlag feature flag whose default behaviour is enabled): "" or
	// NVDABoolFlagDefault, NVDABoolFlagEnabled or NVDABoolFlagDisabled. A
	// braille display's key cancels NVDA's speech as a keyboard key does
	// (inputCore.executeGesture); Disabled, braille:scrollBack and
	// braille:scrollForward don't (BrailleDisplayGesture's
	// _get_speechEffectWhenExecuted returns None for them), in input help
	// too. See NVDABrailleInterruptsSpeechWhileScrolling.
	BrailleInterruptSpeechWhileScrolling NVDABoolFlag
	// BrailleShowCursor is braille.showCursor (the Braille panel's "Show
	// cursor", on by default): with Preset.NVDABraille on, the display
	// marks the cursor's cell (brailleHandler._displayWithCursor) with
	// BrailleCursorShapeFocus, or BrailleCursorShapeReview with braille
	// tethered to review. Off, no cursor is shown (a selection still is).
	BrailleShowCursor bool
	// BrailleCursorShapeFocus and BrailleCursorShapeReview are
	// braille.cursorShapeFocus and cursorShapeReview (the Braille panel's
	// "Cursor shape for focus" / "for review"): the dots the cursor's cell
	// gets, 1 to 255 (configSpec), 0 being NVDA's default (192, dots 7
	// and 8, for focus; 128, dot 8, for review). The panel and
	// braille_cycleCursorShape offer NVDABrailleCursorShapes.
	BrailleCursorShapeFocus, BrailleCursorShapeReview int
	// BrailleShowSelection is braille.showSelection (the Braille panel's
	// "Show selection", a BoolFlag feature flag whose default behaviour is
	// enabled): Disabled, a selection's cells get no SELECTION_SHAPE
	// (Region.update). See NVDABrailleShowsSelection.
	BrailleShowSelection NVDABoolFlag
	// BrailleFocusContextPresentation is braille.focusContextPresentation
	// (the Braille panel's "Focus context presentation"): "" or
	// NVDABrailleContextChanged (the default, "Fill display for context
	// changes": the focus ancestors that changed), NVDABrailleContextFill
	// ("Always fill display": every focus ancestor, the display filled
	// back over them) or NVDABrailleContextScroll ("Only when scrolling
	// back": every focus ancestor, the display on the focus object).
	BrailleFocusContextPresentation NVDABrailleFocusContext
	// BrailleTextWrap is braille.textWrap (the Braille panel's "Text
	// wrap", a feature flag whose default behaviour is At word
	// boundaries, featureFlagEnums' BrailleTextWrapFlag): "" or
	// NVDABrailleTextWrapDefault, NVDABrailleTextWrapNone ("Off": every
	// cell filled, no mark), NVDABrailleTextWrapMarkWordCuts ("Show mark
	// when words are cut": every cell filled, but for the last when a word
	// is cut there, which shows the continuation mark),
	// NVDABrailleTextWrapWordBoundaries ("At word boundaries": the window
	// ends after its last blank cell) or
	// NVDABrailleTextWrapSyllableBoundaries ("At word or syllable
	// boundaries", which here wraps as At word boundaries: see
	// NVDABrailleWindowEnd). See NVDABrailleTextWrapOf.
	BrailleTextWrap NVDABrailleTextWrap
	// BrailleUnicodeNormalization is braille.unicodeNormalization (the
	// Braille panel's "Unicode normalization", a BoolFlag feature flag
	// whose default behaviour is disabled): Enabled, what the display shows
	// is normalised (NFKC, textUtils' UnicodeNormalizationOffsetConverter
	// in Region.update), so "ﬁ" shows "fi". See NVDABrailleNormalizes.
	BrailleUnicodeNormalization NVDABoolFlag
	// BrailleFontFormattingDisplay is braille.fontFormattingDisplay (the
	// Braille panel's "Formatting display", a feature flag whose default
	// behaviour is Liblouis, featureFlagEnums' FontFormattingBrailleModeFlag):
	// "" or NVDAFontFormattingDefault, NVDAFontFormattingLiblouis
	// ("Liblouis": bold, italic and underline passed to liblouis as
	// typeforms, _getTypeformFromFormatField, which the simulated display
	// doesn't show, as it shows print characters, not liblouis' cells) or
	// NVDAFontFormattingTags ("Tags": getFormatFieldBraille adds formatting
	// tags where the formatting changes, ⣋⠃⣙ where bold starts and ⣋⡃⣙
	// where it ends, and those of italic, underline, strikethrough and
	// spelling and grammar errors, each with its braille bit of
	// fontAttributeReporting or reportSpellingErrors2 set; see
	// NVDABrailleFormattingTags). See NVDABrailleFontFormattingDisplayOf.
	BrailleFontFormattingDisplay NVDAFontFormattingDisplay
	// BrailleReviewRoutingMovesSystemCaret is
	// braille.reviewRoutingMovesSystemCaret (the Braille panel's "Move
	// system caret when routing review cursor", a feature flag whose
	// default behaviour is Never): whether a routing key on the review
	// cursor's text moves the caret there too (_routingShouldMoveSystemCaret).
	// See NVDABrailleReviewRoutingOf.
	BrailleReviewRoutingMovesSystemCaret NVDAReviewRouting
	// BrailleReadByParagraph is braille.readByParagraph (the Braille
	// panel's "Read by paragraph", off by default): the display shows the
	// paragraph at the cursor rather than the line (TextInfoRegion's
	// _getReadingUnit), and braille:previousLine / braille:nextLine move
	// by paragraph.
	BrailleReadByParagraph bool
	// BrailleParagraphStartMarker is braille.paragraphStartMarker (the
	// Braille panel's "Paragraph start marker"): "" (none, the default),
	// " " (a double space) or "¶" (a pilcrow), shown before each paragraph
	// with BrailleReadByParagraph on (getParagraphStartMarker).
	BrailleParagraphStartMarker string
	// UseDefaultDictionary and UseVoiceDictionary: NVDA applies the default
	// speech dictionary (DefaultDictionary) and the voice's (VoiceDictionaries)
	// to its speech: the Speech panel's "Speech dictionaries" check list
	// (speech.speechDictionaries, both listed by default). The temporary
	// dictionary is mandatory, so always applied. See NVDAProcessSpeechDicts.
	UseDefaultDictionary, UseVoiceDictionary bool
	// DefaultDictionary, VoiceDictionaries and TemporaryDictionary are the
	// entries of NVDA's user speech dictionaries (empty, nil, by default):
	// the default one (default.dic), each voice's by its name, one of
	// NVDAOneCoreVoices (oneCore-<voice>.dic; the synth settings ring's voice
	// picks the one applied), and the temporary one. NVDA runs every
	// utterance through the temporary one, the voice's, then the default one,
	// each entry in order, before its builtin dictionary (camel case and
	// numbers apart) and the symbols. They are NVDA's .dic files, not
	// nvda.ini: NVDA+Control+C and NVDA+Control+R save and revert
	// UseDefaultDictionary and UseVoiceDictionary, not the entries, which stay
	// as they are. NVDA's dictionary dialogs (its menu's Speech dictionaries
	// items, the activate…DictionaryDialog scripts) edit them in a session.
	DefaultDictionary   []NVDASpeechDictEntry
	VoiceDictionaries   map[string][]NVDASpeechDictEntry
	TemporaryDictionary []NVDASpeechDictEntry
	// UserSymbols are NVDA's user symbol pronunciations (its
	// symbols-<locale>.dic user files; empty, nil, by default), by NVDA's
	// code for the locale whose symbols they change ("en" for NVDA's own
	// English; another locale's apply only to its symbols, English's not
	// falling back to them), each list in the file's order. NVDA's symbol
	// processing puts them ahead of the locale's built-in symbols and the
	// CLDR ones, field by field (see NVDAUserSymbol), in all its speech.
	// They are files of their own, not nvda.ini: NVDA+Control+C and
	// NVDA+Control+R neither save nor revert them, and factory defaults
	// keep them. NVDA's Punctuation/symbol pronunciation dialog (its
	// menu's item, the activateSpeechSymbolsDialog script) edits them in a
	// session.
	UserSymbols map[string][]NVDAUserSymbol
	// Profiles are NVDA's configuration profiles (empty, nil, by default;
	// see NVDAProfile): each a name, the settings it overrides and its
	// triggers. These settings are the normal configuration; an active
	// profile's override them, as config.conf stacks them: one activated by
	// hand (its Configuration Profiles dialog's Manual activate) on top, a
	// triggered one under it (Chrome's while Chrome has the focus, Say
	// all's while say all reads). Changing a setting (a key, the settings
	// dialog) changes it in the profile on top, the one being edited, and
	// NVDA+Control+C saves the normal configuration and the profiles.
	// They are only read as the preset sets the settings: the session
	// keeps them from there (the dialog creates, renames and deletes them).
	// A profile has no Profiles of its own.
	Profiles []NVDAProfile
	// Gestures are keys the user gave browse mode's unbound quick
	// navigation scripts in NVDA's Input Gestures dialog (gestures.ini's
	// [browseMode.BrowseModeTreeInterceptor] section): a key, as NVDA's
	// gesture id names it ("kb:j", "kb:shift+j", "kb:nvda+alt+a"; "kb:"
	// may be left out), to a script, "next" or "previous" and the item
	// type, capitalised, as browseMode's addQuickNav names it
	// ("nextArticle", "previousToggleButton"). See NVDAGestureItems for
	// the item types. In browse mode, such a key runs its script instead of
	// what it did (a letter's own quick navigation, say); a character key
	// does nothing with single letter navigation off.
	//
	// A key may also be given one of globalCommands' scripts NVDA ships
	// without a key whose feature is simulated here (gestures.ini's
	// [globalCommands.GlobalCommands] section, the script's name without
	// "script_": "toggleReportLinks", "toggleReportTableHeaders",
	// "toggleSimpleReviewMode", "reportCaretLanguage",
	// "review_currentSymbol", "reportCaretLocation"); see NVDAGlobalScripts.
	// Such a key runs its script in every mode NVDA takes keys in, unless the
	// browse mode document (a quick navigation letter, an arrow, a character
	// key kept from the page with TrapNonCommandGestures) or the focused text
	// field (its caret keys) has a script of its own for it, as NVDA asks
	// them first; it says the script's own message ("report links off",
	// "English (United States)"). Nil (NVDA's default): none are bound.
	//
	// A key may also be given one of NVDA's commands it ships with a key
	// (NVDABoundScripts, by NVDA's script name: "elementsList",
	// "nextHeading", "nextRow", "dateTime", "toggleVirtualBufferPassThrough"),
	// which it then runs as the command's own key does (browse mode's in
	// browse mode, elementsList in focus mode too, globalCommands' where the
	// document doesn't bind the key), or documentBase's
	// toggleIncludeLayoutTables, which NVDA ships without one: in browse mode
	// it toggles IncludeLayoutTables, saying "layout tables on" / "layout
	// tables off". A default gesture of one of NVDABoundScripts mapped to
	// "None" ("kb:NVDA+f7": "None", as gestures.ini saves a removed default)
	// no longer runs it: the key reaches the page, or is trapped, as a key
	// NVDA binds nothing to.
	//
	// A touch screen gesture (TouchScreen) may be given one of
	// NVDABoundScripts too, by NVDA's touch gesture id ("ts:" and the
	// gesture, or "ts(text):", "ts(object):", "ts(browse):" for one touch
	// mode alone; see NVDATouchGestureID): "ts:flickRightThenLeft",
	// "ts(object):2finger_pinchIn", "ts:left_flickRight" (from the left
	// edge, which only fires with EdgeGestures on), "ts:hold+tap". The
	// gesture (the nvdaTouch action) then runs the script as its own key
	// does (a document's in browse mode, globalCommands' in any mode), a
	// binding of the browse mode document's before browse mode's own touch
	// gestures, one of globalCommands' before NVDA's default touch
	// bindings. A gesture nobody binds does nothing.
	//
	// They are only read as the preset sets the settings: NVDA's Input
	// Gestures dialog (its menu's Preferences > Input gestures..., the
	// activateInputGesturesDialog script) changes them in a session, as NVDA
	// normalizes its ids ("kb:j+nvda+shift"), a key for the keyboard layout
	// NVDA runs with too ("kb(desktop):j", which works in that layout only).
	// NVDA+Control+R and factory defaults keep them (gestures.ini isn't
	// nvda.ini), and configuration profiles don't hold them.
	Gestures map[string]string

	// Math are NVDA's math settings (config.conf["math"], its Math
	// settings panel): how MathCAT speaks and navigates math. See
	// NVDAMathSettings.
	Math NVDAMathSettings

	// OCRLanguage is Windows OCR's recognition language
	// (uwpOcr.language), one of NVDAOCRLanguages: "" (NVDA's default)
	// until NVDA+R first recognises, which sets it to the language Windows
	// OCR has for NVDA's own (getConfigLanguage), "en-US". Text is
	// recognised the same in any.
	OCRLanguage string
	// OCRAutoRefresh: a content recognition result (NVDA+R) is recognised
	// again every 1.5 s (uwpOcr.autoRefresh, autoRefreshInterval 1500;
	// off by default) while it has NVDA's focus, the new lines spoken, and
	// NVDA+F5 says "The result of content recognition is already
	// automatically updated".
	OCRAutoRefresh bool
	// OCRAutoSayAllOnResult: a content recognition result is read through
	// with say all as it first gets NVDA's focus (uwpOcr.autoSayAllOnResult,
	// off by default).
	OCRAutoSayAllOnResult bool

	// ScreenCurtainWarnOnLoad: enabling the screen curtain (NVDA+Control+Escape,
	// the Privacy and Security panel's "Make screen black (immediate effect)")
	// first asks with NVDA's warning dialog, WarnOnLoadDialog, whose "Always
	// show a warning when enabling Screen Curtain" check box, which its Yes
	// stores here, is ticked from it (screenCurtain.warnOnLoad, on by
	// default). Off, NVDA enables the curtain at once.
	ScreenCurtainWarnOnLoad bool
	// ScreenCurtainPlayToggleSounds: enabling and disabling the screen curtain
	// play screenCurtainOn.wav and screenCurtainOff.wav
	// (screenCurtain.playToggleSounds, on by default). Both are of the
	// screen curtain's section, base-only: no profile overrides them.
	// VoiceOver hears none of the screen curtain.
	ScreenCurtainPlayToggleSounds bool

	// fontAttributesBraille and spellingErrorsBraille are the braille bit of
	// fontAttributeReporting and reportSpellingErrors2, which a bound
	// toggleReportFontAttributes or toggleReportSpellingErrors sets, and the
	// settings dialog's font attributes combo box (see
	// NVDAFontAttributeReporting and NVDASpellingErrorFlags): with
	// BrailleFontFormattingDisplay Tags, NVDA's braille display shows the
	// formatting tags they let through (NVDABrailleFormattingTags).
	fontAttributesBraille, spellingErrorsBraille bool

	// unicodeNormalizationEnabled: speech.unicodeNormalization is Enabled,
	// not Default (Enabled), while UnicodeNormalization is on (see
	// NVDAUnicodeNormalization). Both normalise; the settings dialog and a
	// bound speech_cycleUnicodeNormalization tell them apart.
	unicodeNormalizationEnabled bool

	// findHistoryEnabled: virtualBuffers.findHistory is Enabled, not
	// Default (Enabled), while FindHistory is on (see NVDAFindHistory).
	// Both keep the history; the settings dialog tells them apart.
	findHistoryEnabled bool

	// inert are the NVDAInertSettings' values, by their place in
	// nvdaInertSettings, each NVDA's default until set (see NVDAInertOf).
	inert [nvdaInertCount]nvdaInertValue

	// speechLocale is the locale of NVDA's default language
	// (speech.getCurrentLanguage, see TrustVoiceLanguage), whose symbols
	// name a keyboard shortcut's keys (shortcutKeys._getKeySpeech), when
	// speechLocaleSet (SetNVDASpeechLocale); else the wording's locale
	// does. Not a setting: the session keeps it for what it speaks, set
	// only while it differs from NVDA's own locale.
	speechLocale    *nvdalocale.Locale
	speechLocaleSet bool
}

// SetNVDASpeechLocale sets s's locale of NVDA's default language
// (speech.getCurrentLanguage: the voice's with TrustVoiceLanguage), whose
// symbols name a keyboard shortcut's keys, to l (nil: NVDA's own English)
// when set; unset, the wording's locale does, NVDA's own.
func SetNVDASpeechLocale(s *NVDASettings, l *nvdalocale.Locale, set bool) {
	if !set {
		l = nil
	}
	s.speechLocale, s.speechLocaleSet = l, set
}

// NVDASpeechLocaleOf is the locale SetNVDASpeechLocale gave s, and
// whether it set one (s nil: none).
func NVDASpeechLocaleOf(s *NVDASettings) (*nvdalocale.Locale, bool) {
	if s == nil {
		return nil, false
	}
	return s.speechLocale, s.speechLocaleSet
}

// NVDAInertSetting is one of NVDA's settings (named as its configSpec has
// it) that the simulation keeps but that changes nothing it says: with
// Chrome's IA2, NVDA reads none of them in a page (reportEmphasis, say, is
// fed only by virtualBuffers/MSHTML.py), or they are about the synthesizer,
// keys and mouse from other applications, Windows or NVDA itself. NVDA's
// settings dialog shows them, OK saving them, and some of globalCommands'
// scripts change them (toggleReportEmphasis), saying their own message.
// NVDA+Control+C saves them with the rest, NVDA+Control+R puts them back.
// Each holds an int: 1 or 0 for a check box, the option's index for a combo
// box (0 for a feature flag's Default), the number for a spin control, a
// bit for each item checked for a check list. They aren't in the preset's
// JSON: NVDADefaults has NVDA's own defaults.
type NVDAInertSetting string

// The NVDAInertSettings, by panel of NVDA's settings dialog.
const (
	// General.
	NVDALanguage                 NVDAInertSetting = "language"                // the option's index, 0 "User default" (Windows)
	NVDASaveConfigurationOnExit  NVDAInertSetting = "saveConfigurationOnExit" // read as NVDA exits or restarts (session's nvdaexit.go)
	NVDAAskToExit                NVDAInertSetting = "askToExit"               // NVDA+Q: the Exit dialog, or exiting at once
	NVDAPlayStartAndExitSounds   NVDAInertSetting = "playStartAndExitSounds"  // "(sound: exit)", "(sound: start)"
	NVDAAutoCheckForUpdates      NVDAInertSetting = "autoCheck"
	NVDAUpdateStartupNotify      NVDAInertSetting = "startupNotification"
	NVDAPreventDisplayTurningOff NVDAInertSetting = "preventDisplayTurningOff"
	// Speech. capPitchChange is kept here, its value where the settings
	// dialog and profiles have it, but isn't inert: NVDA spells a capital
	// at that pitch change (session's capItems marks it "(higher pitch)" /
	// "(lower pitch)"), with a synthesizer supporting PitchCommand.
	NVDACapPitchChange           NVDAInertSetting = "capPitchChange"
	NVDAUseSpellingFunctionality NVDAInertSetting = "useSpellingFunctionality"
	// Braille ([braille]): the tables (NVDA translates and back-translates
	// with liblouis, which the simulated display, showing print characters,
	// doesn't: its braille keyboard reads UEB grade 1 whatever the input table),
	// expandAtCursor (liblouis' compbrlAtCursor), the cursor's blinking (the
	// display's cursor is a cell shape, not shown blinking) and
	// useChineseWordSegmentation (separators liblouis gets for a Chinese
	// table's words).
	NVDABrailleTranslationTable    NVDAInertSetting = "translationTable" // 0 Automatic, else 1 + the table's place in NVDABrailleTables(true)
	NVDABrailleInputTable          NVDAInertSetting = "inputTable"       // 0 Automatic, else 1 + the table's place in NVDABrailleTables(false)
	NVDABrailleExpandAtCursor      NVDAInertSetting = "expandAtCursor"
	NVDABrailleCursorBlink         NVDAInertSetting = "cursorBlink"
	NVDABrailleCursorBlinkRate     NVDAInertSetting = "cursorBlinkRate" // milliseconds, 200 to 2000
	NVDAUseChineseWordSegmentation NVDAInertSetting = "useChineseWordSegmentation"
	// Audio.
	NVDAAudioOutputDevice       NVDAInertSetting = "outputDevice" // the option's index, 0 "Default output device"
	NVDASoundVolumeFollowsVoice NVDAInertSetting = "soundVolumeFollowsVoice"
	NVDASoundVolume             NVDAInertSetting = "soundVolume"
	NVDAAudioAwakeTime          NVDAInertSetting = "audioAwakeTime"
	// Privacy and Security (general.loggingLevel, update.allowUsageStats).
	NVDALoggingLevel    NVDAInertSetting = "loggingLevel" // LoggingLevel's index: 0 disabled, 1 info, 2 debug warning, 3 input/output, 4 debug, 5 debug (unredacted)
	NVDAAllowUsageStats NVDAInertSetting = "allowUsageStats"
	// Keyboard.
	NVDAHandleInjectedKeys NVDAInertSetting = "handleInjectedKeys"
	NVDAMultiPressTimeout  NVDAInertSetting = "multiPressTimeout"
	// Mouse. reportMouseShapeChanges isn't inert: it is
	// NVDASettings.ReportMouseShapeChanges.
	NVDAIgnoreInjectedMouseInput NVDAInertSetting = "ignoreInjectedMouseInput"
	// Object Presentation. reportBackgroundProgressBars isn't inert: it is
	// NVDASettings.ReportBackgroundProgressBars.
	NVDAReportTooltips                 NVDAInertSetting = "reportTooltips"
	NVDAGuessPositionInfo              NVDAInertSetting = "guessObjectPositionInformationWhenUnavailable"
	NVDAReportAutoSuggestionsWithSound NVDAInertSetting = "reportAutoSuggestionsWithSound"
	// Document Formatting.
	NVDAReportSmallCaps         NVDAInertSetting = "reportSmallCaps"
	NVDAReportEmphasis          NVDAInertSetting = "reportEmphasis"
	NVDAReportStyle             NVDAInertSetting = "reportStyle"
	NVDAReportComments          NVDAInertSetting = "reportComments"
	NVDAReportBookmarks         NVDAInertSetting = "reportBookmarks"
	NVDAReportPage              NVDAInertSetting = "reportPage"
	NVDAReportLineNumber        NVDAInertSetting = "reportLineNumber"
	NVDAIndentToneDuration      NVDAInertSetting = "indentToneDuration"
	NVDAReportLineSpacing       NVDAInertSetting = "reportLineSpacing"
	NVDAReportCellBorders       NVDAInertSetting = "reportCellBorders" // 0 off, 1 styles, 2 both colors and styles
	NVDADetectFormatAfterCursor NVDAInertSetting = "detectFormatAfterCursor"
	// Document Navigation. The Word Segmentation Standard isn't inert: NVDA's
	// word unit follows it (session's wordUnit), Legacy (Uniscribe) taken as
	// Unicode (ICU).
	NVDAWordSegmentationStandard NVDAInertSetting = "wordSegmentationStandard" // 0 Default (Automatic), 1 Automatic, 2 Chinese, 3 Unicode (ICU), 4 Legacy (Uniscribe)
	// Math (config.conf["math"]: [[other]] decimalSeparator, [[braille]]
	// brailleCode and brailleNavHighlight, [[other]] useWordNativeMath).
	NVDAMathDecimalSeparator    NVDAInertSetting = "math.decimalSeparator"    // 0 Automatic, 1 ".", 2 ","
	NVDAMathBrailleCode         NVDAInertSetting = "math.brailleCode"         // 0 Automatic, then the braille codes (see NVDAMathBrailleCodes)
	NVDAMathBrailleNavHighlight NVDAInertSetting = "math.brailleNavHighlight" // 0 Off, 1 FirstChar, 2 EndPoints, 3 All
	NVDAMathUseWordNativeMath   NVDAInertSetting = "math.useWordNativeMath"
	// Advanced (AdvancedPanelControls): UIA.allowInChromium (whether NVDA
	// reads Chrome's Chrome_RenderWidgetHostHWND through UI Automation,
	// UIAHandler's _isUIAWindowHelper: Default, Only when necessary and No
	// give IAccessible2, NVDA injecting into Chrome, which is what the
	// simulation reads; Yes, UI Automation, isn't simulated, the settings
	// dialog's OK saying so), speech.trimLeadingSilence (the
	// synthesizer's audio), editableText.caretMoveTimeoutMs (how long NVDA
	// waits for a caret to move in an application's editable text; the
	// simulation's fields report their caret at once) and
	// documentFormatting.reportTransparentColor (colors.RGB.fromString
	// drops the alpha of Chromium's CSS rgba(), so a color in a page is
	// never transparent to NVDA).
	NVDAAllowUIAInChromium     NVDAInertSetting = "allowInChromium" // AllowUiaInChromium: 0 Default (Only when necessary), 1 Only when necessary, 2 Yes, 3 No
	NVDATrimLeadingSilence     NVDAInertSetting = "trimLeadingSilence"
	NVDACaretMoveTimeout       NVDAInertSetting = "caretMoveTimeoutMs"
	NVDAReportTransparentColor NVDAInertSetting = "reportTransparentColor"
	// The rest of AdvancedPanelControls, none of which touches Chrome:
	// development.enableScratchpadDir (base-only: loading code from the
	// scratchpad directory, which has none here); [UIA] eventRegistration,
	// allowInMSWord, useInMSExcelWhenAvailable, winConsoleImplementation
	// (UI Automation, which the simulation's Chrome isn't read with, and
	// Word, Excel and the Windows Console) and enhancedEventProcessing (UIA
	// events); braille.reportLiveRegions (read only by
	// nvdaController_brailleMessage, another program's message through
	// NVDA's controller client: a page's live regions are
	// nvdaControllerInternal_reportLiveRegion's, which doesn't read it);
	// [terminals] speakPasswords, keyboardSupportInLegacy, diffAlgo (also
	// read by Windows OCR's auto refresh, a LiveText: its default, auto, is
	// the character diff the simulation uses, Difflib's line diff isn't
	// simulated) and wtStrategy (Windows Terminal); speech.useWASAPIForSAPI4
	// (SAPI 4 voices); [debugLog]'s categories (what NVDA writes to its log)
	// and featureFlag.playErrorSound (a sound for an error NVDA logs).
	NVDAEnableScratchpadDir        NVDAInertSetting = "enableScratchpadDir"
	NVDAUIAEventRegistration       NVDAInertSetting = "eventRegistration" // 0 Automatic (prefer selective), 1 Selective, 2 Global
	NVDAAllowUIAInMSWord           NVDAInertSetting = "allowInMSWord"     // 0 Default (Where suitable), 1 Only when necessary, 2 Where suitable, 3 Always
	NVDAUseUIAInMSExcel            NVDAInertSetting = "useInMSExcelWhenAvailable"
	NVDAWinConsoleImplementation   NVDAInertSetting = "winConsoleImplementation"  // 0 Automatic (prefer UIA), 1 UIA when available, 2 Legacy
	NVDAUIAEnhancedEventProcessing NVDAInertSetting = "enhancedEventProcessing"   // BoolFlag: 0 Default (Enabled), 1 Disabled, 2 Enabled
	NVDABrailleReportLiveRegions   NVDAInertSetting = "braille.reportLiveRegions" // BoolFlag: 0 Default (Enabled), 1 Disabled, 2 Enabled
	NVDATerminalSpeakPasswords     NVDAInertSetting = "speakPasswords"
	NVDAKeyboardSupportInLegacy    NVDAInertSetting = "keyboardSupportInLegacy"
	NVDATerminalDiffAlgo           NVDAInertSetting = "diffAlgo"          // 0 Automatic (prefer Diff Match Patch), 1 Diff Match Patch, 2 Difflib
	NVDAWindowsTerminalStrategy    NVDAInertSetting = "wtStrategy"        // WindowsTerminalStrategyFlag: 0 Default (Diffing), 1 Diffing, 2 UIA notifications
	NVDAUseWASAPIForSAPI4          NVDAInertSetting = "useWASAPIForSAPI4" // BoolFlag: 0 Default (Enabled), 1 Disabled, 2 Enabled
	NVDADebugLogCategories         NVDAInertSetting = "debugLog"          // a bit for each category on, in NVDADebugLogCategoryNames' order
	NVDAPlayErrorSound             NVDAInertSetting = "playErrorSound"    // PlayErrorSound: 0 Only in NVDA test versions, 1 Yes, 2 No
)

// NVDADebugLogCategoryNames are the Advanced panel's debug logging categories
// ([debugLog], in AdvancedPanelControls.logCategories' order), each a bit
// of NVDADebugLogCategories' value, the first the lowest.
func NVDADebugLogCategoryNames() []string {
	return []string{"hwIo", "MSAA", "UIA", "audioDucking", "gui", "louis", "timeSinceInput", "vision", "speech",
		"speechManager", "synthDriver", "nvwave", "annotations", "events", "garbageHandler", "remoteClient",
		"externalPythonDependencies", "bdDetect", "magnifier"}
}

// nvdaInertSettings are the NVDAInertSettings with NVDA's defaults
// (config/configSpec.py).
var nvdaInertSettings = [...]struct {
	key NVDAInertSetting
	def int
}{
	{NVDALanguage, 0}, {NVDASaveConfigurationOnExit, 1}, {NVDAAskToExit, 1}, {NVDAPlayStartAndExitSounds, 1},
	{NVDAAutoCheckForUpdates, 1}, {NVDAUpdateStartupNotify, 1}, {NVDAPreventDisplayTurningOff, 1},
	{NVDACapPitchChange, 30}, {NVDAUseSpellingFunctionality, 1},
	// translationTable = string(default=auto), inputTable =
	// string(default=auto), expandAtCursor = boolean(default=true),
	// cursorBlink = boolean(default=true), cursorBlinkRate =
	// integer(default=500,min=200,max=2000), useChineseWordSegmentation =
	// boolean(default=True).
	{NVDABrailleTranslationTable, 0}, {NVDABrailleInputTable, 0}, {NVDABrailleExpandAtCursor, 1},
	{NVDABrailleCursorBlink, 1}, {NVDABrailleCursorBlinkRate, 500}, {NVDAUseChineseWordSegmentation, 1},
	{NVDAAudioOutputDevice, 0}, {NVDASoundVolumeFollowsVoice, 0}, {NVDASoundVolume, 100}, {NVDAAudioAwakeTime, 30},
	// loggingLevel = string(default="INFO"), allowUsageStats =
	// boolean(default=false).
	{NVDALoggingLevel, 1}, {NVDAAllowUsageStats, 0},
	{NVDAHandleInjectedKeys, 1}, {NVDAMultiPressTimeout, 500},
	{NVDAIgnoreInjectedMouseInput, 0},
	{NVDAReportTooltips, 0}, {NVDAGuessPositionInfo, 0},
	{NVDAReportAutoSuggestionsWithSound, 1},
	{NVDAReportSmallCaps, 0}, {NVDAReportEmphasis, 0}, {NVDAReportStyle, 0}, {NVDAReportComments, 1}, {NVDAReportBookmarks, 1},
	{NVDAReportPage, 1}, {NVDAReportLineNumber, 0}, {NVDAIndentToneDuration, 40}, {NVDAReportLineSpacing, 0},
	{NVDAReportCellBorders, 0}, {NVDADetectFormatAfterCursor, 0},
	{NVDAWordSegmentationStandard, 0},
	{NVDAMathDecimalSeparator, 0}, {NVDAMathBrailleCode, 0}, {NVDAMathBrailleNavHighlight, 2}, {NVDAMathUseWordNativeMath, 0},
	// [UIA] allowInChromium = integer(0, 3, default=0), trimLeadingSilence
	// = boolean(default=true), caretMoveTimeoutMs = integer(min=0,
	// max=2000, default=100), reportTransparentColor =
	// boolean(default=False).
	{NVDAAllowUIAInChromium, 0}, {NVDATrimLeadingSilence, 1}, {NVDACaretMoveTimeout, 100}, {NVDAReportTransparentColor, 0},
	// [development] enableScratchpadDir = boolean(default=false); [UIA]
	// eventRegistration = option(…, default="auto"), allowInMSWord =
	// integer(0, 3, default=0), useInMSExcelWhenAvailable =
	// boolean(default=false), winConsoleImplementation = option(…,
	// default="auto"), enhancedEventProcessing = featureFlag(BoolFlag,
	// behaviorOfDefault="enabled"); [braille] reportLiveRegions =
	// featureFlag(BoolFlag, "enabled"); [terminals] speakPasswords =
	// boolean(default=false), keyboardSupportInLegacy =
	// boolean(default=True), diffAlgo = option(…, default="auto"),
	// wtStrategy = featureFlag(WindowsTerminalStrategyFlag, "diffing");
	// [speech] useWASAPIForSAPI4 = featureFlag(BoolFlag, "enabled");
	// [debugLog] every category boolean(default=false); [featureFlag]
	// playErrorSound = integer(0, 2, default=0).
	{NVDAEnableScratchpadDir, 0}, {NVDAUIAEventRegistration, 0}, {NVDAAllowUIAInMSWord, 0}, {NVDAUseUIAInMSExcel, 0},
	{NVDAWinConsoleImplementation, 0}, {NVDAUIAEnhancedEventProcessing, 0}, {NVDABrailleReportLiveRegions, 0},
	{NVDATerminalSpeakPasswords, 0}, {NVDAKeyboardSupportInLegacy, 1}, {NVDATerminalDiffAlgo, 0},
	{NVDAWindowsTerminalStrategy, 0}, {NVDAUseWASAPIForSAPI4, 0}, {NVDADebugLogCategories, 0}, {NVDAPlayErrorSound, 0},
}

// nvdaInertCount is how many NVDAInertSettings there are.
const nvdaInertCount = len(nvdaInertSettings)

// nvdaInertValue is an NVDAInertSetting's value, set (else its default).
type nvdaInertValue struct {
	set bool
	v   int
}

// nvdaInertIndex is k's place in nvdaInertSettings; it panics for a k that
// isn't one.
func nvdaInertIndex(k NVDAInertSetting) int {
	for i, x := range nvdaInertSettings {
		if x.key == k {
			return i
		}
	}
	panic("preset: no NVDA setting " + string(k))
}

// NVDAInertDefault is NVDA's default for k.
func NVDAInertDefault(k NVDAInertSetting) int { return nvdaInertSettings[nvdaInertIndex(k)].def }

// NVDAInertOf is s's value for k: NVDA's default until SetNVDAInert sets
// it.
func NVDAInertOf(s NVDASettings, k NVDAInertSetting) int {
	i := nvdaInertIndex(k)
	if s.inert[i].set {
		return s.inert[i].v
	}
	return nvdaInertSettings[i].def
}

// SetNVDAInert sets s's k to v. NVDA's default is kept as unset, so
// settings with every value at its default equal NVDADefaults.
func SetNVDAInert(s *NVDASettings, k NVDAInertSetting, v int) {
	i := nvdaInertIndex(k)
	s.inert[i] = nvdaInertValue{set: v != nvdaInertSettings[i].def, v: v}
	if !s.inert[i].set {
		s.inert[i].v = 0
	}
}

// NVDAFontAttributeReporting is s's documentFormatting.fontAttributeReporting
// (OutputMode): 0 off, 1 speech, 2 braille, 3 speech and braille.
// ReportFontAttributes is its speech bit.
func NVDAFontAttributeReporting(s NVDASettings) int {
	v := 0
	if s.ReportFontAttributes {
		v |= 1
	}
	if s.fontAttributesBraille {
		v |= 2
	}
	return v
}

// SetNVDAFontAttributeReporting sets s's fontAttributeReporting to v (see
// NVDAFontAttributeReporting).
func SetNVDAFontAttributeReporting(s *NVDASettings, v int) {
	s.ReportFontAttributes, s.fontAttributesBraille = v&1 != 0, v&2 != 0
}

// NVDABoolFlag is a value of one of NVDA's BoolFlag feature flags
// (featureFlagEnums.BoolFlag), named as its config stores it.
type NVDABoolFlag string

// BoolFlag's values, in NVDA's order (1, 2, 3).
const (
	NVDABoolFlagDefault  NVDABoolFlag = "DEFAULT"  // the flag's default behaviour
	NVDABoolFlagDisabled NVDABoolFlag = "DISABLED" // off
	NVDABoolFlagEnabled  NVDABoolFlag = "ENABLED"  // on
)

// NVDAUnicodeNormalization is s's speech.unicodeNormalization, a BoolFlag
// whose default behaviour is enabled: Disabled when UnicodeNormalization is
// off, else Default or Enabled (Default unless SetNVDAUnicodeNormalization
// set Enabled).
func NVDAUnicodeNormalization(s NVDASettings) NVDABoolFlag {
	switch {
	case !s.UnicodeNormalization:
		return NVDABoolFlagDisabled
	case s.unicodeNormalizationEnabled:
		return NVDABoolFlagEnabled
	}
	return NVDABoolFlagDefault
}

// SetNVDAUnicodeNormalization sets s's speech.unicodeNormalization to v (see
// NVDAUnicodeNormalization): UnicodeNormalization is off for Disabled, on
// for the others. A v that isn't one of BoolFlag's values is its Default.
func SetNVDAUnicodeNormalization(s *NVDASettings, v NVDABoolFlag) {
	s.UnicodeNormalization, s.unicodeNormalizationEnabled = v != NVDABoolFlagDisabled, v == NVDABoolFlagEnabled
}

// NVDAFindHistory is s's virtualBuffers.findHistory, a BoolFlag whose
// default behaviour is enabled: Disabled when FindHistory is off, else
// Default or Enabled (Default unless SetNVDAFindHistory set Enabled).
func NVDAFindHistory(s NVDASettings) NVDABoolFlag {
	switch {
	case !s.FindHistory:
		return NVDABoolFlagDisabled
	case s.findHistoryEnabled:
		return NVDABoolFlagEnabled
	}
	return NVDABoolFlagDefault
}

// SetNVDAFindHistory sets s's virtualBuffers.findHistory to v (see
// NVDAFindHistory): FindHistory is off for Disabled, on for the others. A v
// that isn't one of BoolFlag's values is its Default.
func SetNVDAFindHistory(s *NVDASettings, v NVDABoolFlag) {
	s.FindHistory, s.findHistoryEnabled = v != NVDABoolFlagDisabled, v == NVDABoolFlagEnabled
}

// NVDAExpiredFocusSpeech is featureFlag.cancelExpiredFocusSpeech, the
// option's index in the Advanced panel's combo box.
type NVDAExpiredFocusSpeech int

const (
	NVDAExpiredFocusDefault NVDAExpiredFocusSpeech = 0 // "Default (Yes)"
	NVDAExpiredFocusYes     NVDAExpiredFocusSpeech = 1 // "Yes"
	NVDAExpiredFocusNo      NVDAExpiredFocusSpeech = 2 // "No"
)

// NVDACancelsExpiredFocusSpeech reports whether NVDA cuts off the focus
// speech of an element focus has left (speech.manager's
// _shouldCancelExpiredFocusEvents: cancelExpiredFocusSpeech isn't 2, No).
func NVDACancelsExpiredFocusSpeech(s NVDASettings) bool {
	return s.CancelExpiredFocusSpeech != NVDAExpiredFocusNo
}

// NVDASpeechDictsUseModernRegex reports whether NVDA compiles a regular
// expression speech dictionary entry with the regex module (VERSION1), not
// Python's re (featureFlag.speechDictsUseModernRegex: "" and Default behave
// as Disabled; only Enabled is on).
func NVDASpeechDictsUseModernRegex(s NVDASettings) bool {
	return s.SpeechDictsUseModernRegex == NVDABoolFlagEnabled
}

// NVDALoadChromiumVBufOnBusy reports whether a document Chromium reports as
// busy still gets a browse mode document (virtualBuffers.loadChromiumVBufOnBusyState:
// "" and Default behave as Enabled; only Disabled keeps it from one).
func NVDALoadChromiumVBufOnBusy(s NVDASettings) bool {
	return s.LoadChromiumVBufOnBusyState != NVDABoolFlagDisabled
}

// NVDABrailleInterruptsSpeechWhileScrolling reports whether
// braille:scrollBack / braille:scrollForward cancel NVDA's speech
// (braille.interruptSpeechWhileScrolling: "" and Default behave as Enabled;
// only Disabled keeps them from it).
func NVDABrailleInterruptsSpeechWhileScrolling(s NVDASettings) bool {
	return s.BrailleInterruptSpeechWhileScrolling != NVDABoolFlagDisabled
}

// NVDABrailleShowsSelection reports whether NVDA's braille display marks a
// selection's cells (braille.showSelection: "" and Default behave as
// Enabled; only Disabled hides them).
func NVDABrailleShowsSelection(s NVDASettings) bool {
	return s.BrailleShowSelection != NVDABoolFlagDisabled
}

// NVDABrailleNormalizes reports whether NVDA's braille display normalises
// what it shows (braille.unicodeNormalization: "" and Default behave as
// Disabled; only Enabled normalises).
func NVDABrailleNormalizes(s NVDASettings) bool {
	return s.BrailleUnicodeNormalization == NVDABoolFlagEnabled
}

// NVDABrailleCursorShapes are braille/constants.py's CURSOR_SHAPES: the
// shapes the Braille panel's cursor shape combo boxes and
// braille_cycleCursorShape offer, with their labels in English.
var NVDABrailleCursorShapes = []struct {
	Shape int
	Label string
}{{0xC0, "Dots 7 and 8"}, {0x80, "Dot 8"}, {0xFF, "All dots"}}

// NVDA's default cursor shapes (configSpec's cursorShapeFocus and
// cursorShapeReview).
const (
	nvdaBrailleCursorShapeFocus  = 192
	nvdaBrailleCursorShapeReview = 128
)

// NVDABrailleCursorShapeFocusOf is s's BrailleCursorShapeFocus, 0 being
// NVDA's 192 (dots 7 and 8).
func NVDABrailleCursorShapeFocusOf(s NVDASettings) int {
	if s.BrailleCursorShapeFocus == 0 {
		return nvdaBrailleCursorShapeFocus
	}
	return s.BrailleCursorShapeFocus
}

// NVDABrailleCursorShapeReviewOf is s's BrailleCursorShapeReview, 0 being
// NVDA's 128 (dot 8).
func NVDABrailleCursorShapeReviewOf(s NVDASettings) int {
	if s.BrailleCursorShapeReview == 0 {
		return nvdaBrailleCursorShapeReview
	}
	return s.BrailleCursorShapeReview
}

// NVDAFontFormattingDisplay is braille.fontFormattingDisplay
// (featureFlagEnums' FontFormattingBrailleModeFlag).
type NVDAFontFormattingDisplay string

const (
	NVDAFontFormattingDefault  NVDAFontFormattingDisplay = "DEFAULT"  // its default behaviour, Liblouis
	NVDAFontFormattingLiblouis NVDAFontFormattingDisplay = "LIBLOUIS" // "Liblouis"
	NVDAFontFormattingTags     NVDAFontFormattingDisplay = "TAGS"     // "Tags"
)

// NVDAFontFormattingValues are NVDAFontFormattingDisplay's values in NVDA's
// order, and NVDAFontFormattingLabels the display strings of all but
// Default, in English.
var (
	NVDAFontFormattingValues = []NVDAFontFormattingDisplay{NVDAFontFormattingDefault, NVDAFontFormattingLiblouis, NVDAFontFormattingTags}
	NVDAFontFormattingLabels = []string{"", "Liblouis", "Tags"}
)

// NVDABrailleFontFormattingDisplayOf is s's BrailleFontFormattingDisplay
// as NVDA calculates it: "" and Default behave as Liblouis.
func NVDABrailleFontFormattingDisplayOf(s NVDASettings) NVDAFontFormattingDisplay {
	if s.BrailleFontFormattingDisplay == "" || s.BrailleFontFormattingDisplay == NVDAFontFormattingDefault {
		return NVDAFontFormattingLiblouis
	}
	return s.BrailleFontFormattingDisplay
}

// NVDABrailleShowsFormattingTags reports whether NVDA's braille can show a
// formatting tag under s: Formatting display Tags, with the braille bit of
// fontAttributeReporting or of reportSpellingErrors2 set (some marker's
// FormattingMarker.shouldBeUsed).
func NVDABrailleShowsFormattingTags(s NVDASettings) bool {
	return NVDABrailleFontFormattingDisplayOf(s) == NVDAFontFormattingTags &&
		(NVDAFontAttributeReporting(s)&2 != 0 || NVDASpellingErrorFlags(s)&4 != 0)
}

// NVDABrailleFocusContext is braille.focusContextPresentation
// (braille/constants.py's focusContextPresentations).
type NVDABrailleFocusContext string

const (
	// NVDABrailleContextChanged is "changedContext" ("Fill display for
	// context changes", the default): the display shows the focus
	// ancestors that changed, scrolled back no further than the first.
	NVDABrailleContextChanged NVDABrailleFocusContext = "changedContext"
	// NVDABrailleContextFill is "fill" ("Always fill display"): every
	// focus ancestor, the display scrolled back over them as far as fits.
	NVDABrailleContextFill NVDABrailleFocusContext = "fill"
	// NVDABrailleContextScroll is "scroll" ("Only when scrolling back"):
	// every focus ancestor, the display on the focus object, the context a
	// scroll back away.
	NVDABrailleContextScroll NVDABrailleFocusContext = "scroll"
)

// NVDABrailleFocusContextValues are NVDABrailleFocusContext's values in
// NVDA's order, and NVDABrailleFocusContextLabels their labels in English.
var (
	NVDABrailleFocusContextValues = []NVDABrailleFocusContext{NVDABrailleContextChanged, NVDABrailleContextFill, NVDABrailleContextScroll}
	NVDABrailleFocusContextLabels = []string{"Fill display for context changes", "Always fill display", "Only when scrolling back"}
)

// NVDABrailleFocusContextOf is s's BrailleFocusContextPresentation, ""
// being NVDABrailleContextChanged.
func NVDABrailleFocusContextOf(s NVDASettings) NVDABrailleFocusContext {
	if s.BrailleFocusContextPresentation == "" {
		return NVDABrailleContextChanged
	}
	return s.BrailleFocusContextPresentation
}

// NVDABrailleTextWrap is braille.textWrap (featureFlagEnums'
// BrailleTextWrapFlag).
type NVDABrailleTextWrap string

const (
	NVDABrailleTextWrapDefault            NVDABrailleTextWrap = "DEFAULT"                        // its default behaviour, At word boundaries
	NVDABrailleTextWrapNone               NVDABrailleTextWrap = "NONE"                           // "Off"
	NVDABrailleTextWrapMarkWordCuts       NVDABrailleTextWrap = "MARK_WORD_CUTS"                 // "Show mark when words are cut"
	NVDABrailleTextWrapWordBoundaries     NVDABrailleTextWrap = "AT_WORD_BOUNDARIES"             // "At word boundaries"
	NVDABrailleTextWrapSyllableBoundaries NVDABrailleTextWrap = "AT_WORD_OR_SYLLABLE_BOUNDARIES" // "At word or syllable boundaries"
)

// NVDABrailleTextWrapValues are NVDABrailleTextWrap's values in NVDA's
// order, and NVDABrailleTextWrapLabels the display strings of all but
// Default, in English (pgettext context NVDABrailleTextWrapContext).
var (
	NVDABrailleTextWrapValues = []NVDABrailleTextWrap{NVDABrailleTextWrapDefault, NVDABrailleTextWrapNone,
		NVDABrailleTextWrapMarkWordCuts, NVDABrailleTextWrapWordBoundaries, NVDABrailleTextWrapSyllableBoundaries}
	NVDABrailleTextWrapLabels = []string{"", "Off", "Show mark when words are cut", "At word boundaries", "At word or syllable boundaries"}
)

// NVDABrailleTextWrapContext is NVDABrailleTextWrapLabels' pgettext
// context.
const NVDABrailleTextWrapContext = "braille text wrap"

// NVDABrailleTextWrapOf is s's BrailleTextWrap as NVDA calculates it: ""
// and Default behave as At word boundaries.
func NVDABrailleTextWrapOf(s NVDASettings) NVDABrailleTextWrap {
	if s.BrailleTextWrap == "" || s.BrailleTextWrap == NVDABrailleTextWrapDefault {
		return NVDABrailleTextWrapWordBoundaries
	}
	return s.BrailleTextWrap
}

// NVDAReviewRouting is braille.reviewRoutingMovesSystemCaret
// (featureFlagEnums' ReviewRoutingMovesSystemCaretFlag).
type NVDAReviewRouting string

const (
	NVDAReviewRoutingDefault      NVDAReviewRouting = "DEFAULT"                 // its default behaviour, Never
	NVDAReviewRoutingNever        NVDAReviewRouting = "NEVER"                   // "Never"
	NVDAReviewRoutingAutoTethered NVDAReviewRouting = "ONLY_WHEN_AUTO_TETHERED" // "Only when tethered automatically"
	NVDAReviewRoutingAlways       NVDAReviewRouting = "ALWAYS"                  // "Always"
)

// NVDAReviewRoutingValues are NVDAReviewRouting's values in NVDA's order,
// and NVDAReviewRoutingLabels the display strings of all but Default, in
// English.
var (
	NVDAReviewRoutingValues = []NVDAReviewRouting{NVDAReviewRoutingDefault, NVDAReviewRoutingNever, NVDAReviewRoutingAutoTethered, NVDAReviewRoutingAlways}
	NVDAReviewRoutingLabels = []string{"", "Never", "Only when tethered automatically", "Always"}
)

// NVDABrailleReviewRoutingOf is s's BrailleReviewRoutingMovesSystemCaret
// as NVDA calculates it: "" and Default behave as Never.
func NVDABrailleReviewRoutingOf(s NVDASettings) NVDAReviewRouting {
	if s.BrailleReviewRoutingMovesSystemCaret == "" || s.BrailleReviewRoutingMovesSystemCaret == NVDAReviewRoutingDefault {
		return NVDAReviewRoutingNever
	}
	return s.BrailleReviewRoutingMovesSystemCaret
}

// NVDABrailleRoutingMovesCaret is _routingShouldMoveSystemCaret under s,
// braille's tether configured as auto (tetherAuto) or to review: tethered
// automatically, unless Never; tethered to review, only with Always.
func NVDABrailleRoutingMovesCaret(s NVDASettings, tetherAuto bool) bool {
	v := NVDABrailleReviewRoutingOf(s)
	if tetherAuto {
		return v != NVDAReviewRoutingNever
	}
	return v == NVDAReviewRoutingAlways
}

// NVDAParagraphStartMarkers are braille.paragraphStartMarker's values
// (configFlags' ParagraphStartMarker), and NVDAParagraphStartMarkerLabels
// their display strings in English (context "paragraphMarker").
var (
	NVDAParagraphStartMarkers      = []string{"", " ", "¶"}
	NVDAParagraphStartMarkerLabels = []string{"No paragraph start marker (default)", "Double space (  )", "Pilcrow (¶)"}
)

// NVDADefaultTextParagraphRegex is NVDA's default textParagraphRegex
// (configDefaults.DEFAULT_TEXT_PARAGRAPH_REGEX), as NVDA's Advanced panel
// shows it: a sentence's end after a letter that isn't a digit (a full stop
// or ellipsis, perhaps in quotes or a closing bracket, perhaps followed by
// Wikipedia's "[3]", then a space, a no-break space, a line break or the
// end), or a question or exclamation mark, or CJK full-width punctuation.
const NVDADefaultTextParagraphRegex = `((?<=\w)(?<!\d)["”»)]?[.…]{1,3}["”»)]?(\[\d+\])*(?=[\r\n ` + " " + `]|$)|[?!]|[．！？：；])`

// NVDATextParagraphRegexOf is s's textParagraphRegex: TextParagraphRegex,
// "" being NVDADefaultTextParagraphRegex.
func NVDATextParagraphRegexOf(s NVDASettings) string {
	if s.TextParagraphRegex == "" {
		return NVDADefaultTextParagraphRegex
	}
	return s.TextParagraphRegex
}

// CompileNVDATextParagraphRegex compiles pattern as P runs it (re.compile
// in _quickNavScript; here regexp2, .NET's syntax, which reads Python's
// lookarounds, classes and quantifiers alike). regexp2's \w is .NET's (L,
// Mn, Nd, Pc; its \b also counts U+200C and U+200D), so \w, \W, \b and \B
// are first rewritten to re's word characters (pyWordPattern,
// pyReWordChars: letters, Nd, Nl, No and "_", no marks), as the speech
// dictionaries' are, then Python's named groups to .NET's: the default's
// (?<=\w) ends no sentence after "كتابٌ" (a mark) and ends one after "Ⅻ" or
// "²". The error is what NVDA's
// Advanced panel puts after "Failed to compile text paragraph regular
// expression: " (str(e); regexp2's wording, not Python's).
func CompileNVDATextParagraphRegex(pattern string) (*regexp2.Regexp, error) {
	return regexp2.Compile(pythonNamedGroups(pyWordPattern(pattern, pyReWordChars)), regexp2.None)
}

// pythonNamedGroups rewrites Python's named groups, (?P<name> and (?P=name),
// to .NET's (?<name> and \k<name>, leaving escapes and character classes be.
func pythonNamedGroups(p string) string {
	var b strings.Builder
	inClass := false
	for i := 0; i < len(p); i++ {
		c := p[i]
		switch {
		case c == '\\' && i+1 < len(p):
			b.WriteByte(c)
			i++
			b.WriteByte(p[i])
			continue
		case inClass:
			if c == ']' {
				inClass = false
			}
		case c == '[':
			inClass = true
		case c == '(' && strings.HasPrefix(p[i:], "(?P<"):
			b.WriteString("(?<")
			i += 3
			continue
		case c == '(' && strings.HasPrefix(p[i:], "(?P="):
			if j := strings.IndexByte(p[i:], ')'); j > 0 {
				b.WriteString(`\k<` + p[i+4:i+j] + ">")
				i += j
				continue
			}
		}
		b.WriteByte(c)
	}
	return b.String()
}

// NVDASpellingErrorFlags is s's documentFormatting.reportSpellingErrors2
// (ReportSpellingErrors' flags): 0 off, 1 speech, 2 sound, 3 speech and
// sound, with 4 for braille; NVDASpellingBraille is 4 alone.
func NVDASpellingErrorFlags(s NVDASettings) int {
	if !s.ReportSpellingErrors {
		return 0
	}
	v := 1
	switch s.SpellingErrorReport {
	case NVDASpellingSound:
		v = 2
	case NVDASpellingSpeechAndSound:
		v = 3
	case NVDASpellingBraille:
		return 4
	}
	if s.spellingErrorsBraille {
		v |= 4
	}
	return v
}

// SetNVDASpellingErrorFlags sets s's reportSpellingErrors2 to v (see
// NVDASpellingErrorFlags): 0 is ReportSpellingErrors off, 4 alone
// NVDASpellingBraille.
func SetNVDASpellingErrorFlags(s *NVDASettings, v int) {
	s.spellingErrorsBraille = false
	switch v & 3 {
	case 0:
		if v&4 == 0 {
			s.ReportSpellingErrors = false
			return
		}
		s.SpellingErrorReport = NVDASpellingBraille
	case 1:
		s.SpellingErrorReport = NVDASpellingSpeech
	case 2:
		s.SpellingErrorReport = NVDASpellingSound
	case 3:
		s.SpellingErrorReport = NVDASpellingSpeechAndSound
	}
	s.ReportSpellingErrors = true
	s.spellingErrorsBraille = v&3 != 0 && v&4 != 0
}

// NVDAGlobalScripts are globalCommands' scripts NVDA binds no key to whose
// feature is simulated, which NVDASettings.Gestures can bind, in
// globalCommands' order, named as gestures.ini names them (the script's name
// without "script_"): those that change one of NVDASettings
// (IsNVDAGlobalSettingScript), and those that report something or open a
// settings panel (reportCaretLocation, review_currentSymbol,
// reportCaretLanguage, activateReviewCursorDialog, activateMathSettings,
// activateWindowsOCRSettings, activateBrailleSettingsDialog,
// activatePrivacyAndSecuritySettings, …). The
// mouseScroll scripts turn the mouse wheel where the pointer is
// (mouseHandler.scrollMouseWheel), saying nothing themselves. cycleOcrLanguage and
// toggleAutomaticRefreshOfRecogResult change Windows OCR's settings
// (OCRLanguage, OCRAutoRefresh). reportFormatting, NVDA+Shift+F's, is here too: NVDA lets it have another key. So is
// toggleKeyboardLayout, which switches the keyboard layout NVDA runs with
// (not the saved one, see SetNVDAKeyboardLayout) and says it. So are those
// changing one of the NVDAInertSettings (toggleReportEmphasis,
// toggleReportStyle, toggleReportPage, toggleReportLineNumber,
// toggleReportLineSpacing, toggleReportCellBorders, toggleReportComments),
// which say their message and change nothing else. So is
// reportScreenCurtainState, which says the screen curtain's state
// (NVDA+Control+Escape toggles it). So are readLineStartToCaret and
// readCaretToLineEnd (NVDA 2027.2), which read the caret's line cut at the
// caret, and review_readFromLineStart and review_readToLineEnd, the review
// cursor's. So is toggleConfigProfileTriggers, which disables and enables
// the configuration profiles' triggers (see NVDAProfile). So is
// activateInputGesturesDialog, which opens NVDA's Input Gestures dialog. So
// are braille's: braille_toggleSpeakOnRouting,
// toggleSpeakingOnNavigatingByUnit, braille_cycleShowMessages,
// braille_cycleReviewRoutingMovesSystemCaret,
// braille_toggleFocusContextPresentation, braille_toggleShowCursor,
// braille_cycleCursorShape and braille_cycleShowSelection
// (BrailleSpeakOnRouting, BrailleSpeakOnNavigatingByUnit,
// BrailleShowMessages, BrailleReviewRoutingMovesSystemCaret,
// BrailleFocusContextPresentation, BrailleShowCursor, the cursor shapes,
// BrailleShowSelection), which with the braille mode on speech output
// change nothing and say "Action unavailable while the braille mode is set
// to speech output", and braille_cycleUnicodeNormalization
// (BrailleUnicodeNormalization), which isn't blocked. So is
// toggleReportSpellingErrorsInBraille, reportSpellingErrors2's braille bit.
// So are the braille display's braille_reportFormatting and
// braille_selectRange, which a display's routing keys run (the session's
// braille:reportFormattingN and braille:routingN+routingM keys): a keyboard
// key has no braille cells (gesture.cellIndexes), so bound to one they do
// nothing. And the braille keyboard's modifier toggles (NVDABrailleToggles:
// braille_toggleShift, braille_toggleControl, …, SCRCAT_KBEMU), which hold
// modifiers for the next character typed on the braille keyboard and,
// bypassInputHelp, run in input help too.
var NVDAGlobalScripts = []string{
	"readLineStartToCaret", "readCaretToLineEnd",
	"mouseScrollUp", "mouseScrollDown", "mouseScrollLeft", "mouseScrollRight",
	"toggleKeyboardLayout", "toggleReportFontName", "toggleReportFontSize", "toggleReportFontAttributes",
	"toggleReportSuperscriptsAndSubscripts", "toggleReportRevisions", "toggleReportEmphasis", "toggleReportHighlightedText",
	"toggleReportColor", "toggleReportAlignment", "toggleReportStyle", "toggleReportSpellingErrors",
	"toggleReportSpellingErrorsInBraille", "toggleReportPage", "toggleReportLineNumber",
	"toggleReportLineIndentation", "toggleignoreBlankLinesForReportLineIndentation",
	"toggleReportParagraphIndentation", "toggleReportLineSpacing", "toggleReportTables", "toggleReportTableHeaders",
	"toggleReportTableCellCoords", "toggleReportCellBorders", "toggleReportLinks", "toggleReportLinkType", "toggleReportGraphics",
	"toggleReportComments", "toggleReportLists", "toggleReportHeadings", "toggleReportGroupings", "toggleReportBlockQuotes",
	"toggleReportLandmarks", "toggleReportArticles", "toggleReportFrames", "toggleReportClickable",
	"toggleReportFigures", "cycleSpeechAutomaticLanguageSwitching", "toggleDelayedCharacterDescriptions",
	"toggleSimpleReviewMode", "reportReviewCursorLocation", "reportCurrentNavigatorObjectLocation",
	"reportCaretLocation", "reportFocusObjectLocation",
	"review_readFromLineStart", "review_readToLineEnd", "review_currentSymbol",
	"reportFormattingAtReview", "showFormattingAtReview", "reportFormatting",
	"reportFormattingAtCaret", "showFormattingAtCaret",
	"toggleMouseAudioCoordinates", "toggleMouseTextResolution", "activateBrailleSettingsDialog", "activatePrivacyAndSecuritySettings", "activateReviewCursorDialog",
	"activateInputCompositionDialog", "activateDocumentNavigationDialog",
	"activateMathSettings", "activateWindowsOCRSettings", "activateAdvancedSettings",
	"activateDefaultDictionaryDialog", "activateVoiceDictionaryDialog", "activateTemporaryDictionaryDialog",
	"activateSpeechSymbolsDialog",
	"activateInputGesturesDialog",
	"reportActiveConfigurationProfile",
	"braille_cycleReviewRoutingMovesSystemCaret", "braille_toggleFocusContextPresentation", "braille_toggleShowCursor",
	"braille_toggleSpeakOnRouting", "toggleSpeakingOnNavigatingByUnit", "braille_cycleCursorShape", "braille_cycleShowMessages",
	"braille_cycleShowSelection", "braille_cycleUnicodeNormalization",
	"reportLinkDestinationInWindow", "toggleConfigProfileTriggers", "cycleOcrLanguage", "toggleAutomaticRefreshOfRecogResult",
	"toggleReportCLDR", "speech_cycleUnicodeNormalization", "reportScreenCurtainState", "cycleParagraphStyle",
	"reportCaretLanguage",
	"braille_reportFormatting", "braille_selectRange",
	"braille_toggleShift", "braille_toggleControl", "braille_toggleAlt", "braille_toggleWindows", "braille_toggleNVDAKey",
	"braille_toggleControlShift", "braille_toggleAltShift", "braille_toggleWindowsShift", "braille_toggleNVDAKeyShift",
	"braille_toggleControlAlt", "braille_toggleControlAltShift",
}

// NVDABrailleToggles are globalCommands' braille_toggle* scripts
// (SCRCAT_KBEMU), with the modifiers each toggles (the names
// braille.input.handler.toggleModifiers takes), in globalCommands' order.
var NVDABrailleToggles = []struct {
	Script    string
	Modifiers []string
}{
	{"braille_toggleShift", []string{"shift"}},
	{"braille_toggleControl", []string{"control"}},
	{"braille_toggleAlt", []string{"alt"}},
	{"braille_toggleWindows", []string{"leftWindows"}},
	{"braille_toggleNVDAKey", []string{"NVDA"}},
	{"braille_toggleControlShift", []string{"control", "shift"}},
	{"braille_toggleAltShift", []string{"alt", "shift"}},
	{"braille_toggleWindowsShift", []string{"leftWindows", "shift"}},
	{"braille_toggleNVDAKeyShift", []string{"NVDA", "shift"}},
	{"braille_toggleControlAlt", []string{"control", "alt"}},
	{"braille_toggleControlAltShift", []string{"control", "alt", "shift"}},
}

// NVDABrailleToggleModifiers are the modifiers script, one of
// NVDABrailleToggles, toggles, and whether it is one.
func NVDABrailleToggleModifiers(script string) ([]string, bool) {
	for _, t := range NVDABrailleToggles {
		if t.Script == script {
			return t.Modifiers, true
		}
	}
	return nil, false
}

// NVDAGlobalScriptBypassesInputHelp reports whether script, one of
// NVDAGlobalScripts, is marked bypassInputHelp in globalCommands: in input
// help it runs instead of being described (the NVDABrailleToggles).
func NVDAGlobalScriptBypassesInputHelp(script string) bool {
	_, ok := NVDABrailleToggleModifiers(script)
	return ok
}

// nvdaGlobalReportScripts are the NVDAGlobalScripts that change no setting:
// they report something, open a settings panel, turn the mouse wheel or
// toggle the configuration profiles' triggers.
var nvdaGlobalReportScripts = map[string]bool{
	"readLineStartToCaret": true, "readCaretToLineEnd": true,
	"review_readFromLineStart": true, "review_readToLineEnd": true,
	"mouseScrollUp": true, "mouseScrollDown": true, "mouseScrollLeft": true, "mouseScrollRight": true,
	"reportReviewCursorLocation": true, "reportCurrentNavigatorObjectLocation": true,
	"reportCaretLocation": true, "reportFocusObjectLocation": true, "review_currentSymbol": true,
	"reportFormattingAtReview": true, "showFormattingAtReview": true, "reportFormatting": true,
	"reportFormattingAtCaret": true, "showFormattingAtCaret": true,
	"activateBrailleSettingsDialog": true, "activatePrivacyAndSecuritySettings": true, "activateReviewCursorDialog": true,
	"activateInputCompositionDialog": true, "activateDocumentNavigationDialog": true,
	"activateMathSettings": true, "activateWindowsOCRSettings": true, "activateAdvancedSettings": true,
	"activateDefaultDictionaryDialog": true, "activateVoiceDictionaryDialog": true, "activateTemporaryDictionaryDialog": true,
	"activateSpeechSymbolsDialog":      true,
	"activateInputGesturesDialog":      true,
	"reportActiveConfigurationProfile": true, "reportLinkDestinationInWindow": true, "reportCaretLanguage": true,
	"reportScreenCurtainState": true, "toggleConfigProfileTriggers": true,
	"braille_reportFormatting": true, "braille_selectRange": true,
	"braille_toggleShift": true, "braille_toggleControl": true, "braille_toggleAlt": true, "braille_toggleWindows": true,
	"braille_toggleNVDAKey": true, "braille_toggleControlShift": true, "braille_toggleAltShift": true,
	"braille_toggleWindowsShift": true, "braille_toggleNVDAKeyShift": true, "braille_toggleControlAlt": true,
	"braille_toggleControlAltShift": true,
}

// IsNVDAGlobalSettingScript reports whether script is one of
// NVDAGlobalScripts that changes a setting and says its new state
// ("toggleReportLinks"), not one that reports something, opens a
// settings panel or turns the mouse wheel.
func IsNVDAGlobalSettingScript(script string) bool {
	return IsNVDAGlobalScript(script) && !nvdaGlobalReportScripts[script]
}

// nvdaGlobalSpeakOnDemand are the NVDAGlobalScripts whose @script has
// speakOnDemand=True. toggleSimpleReviewMode, showFormattingAtReview,
// showFormattingAtCaret, reportLinkDestinationInWindow, the mouseScroll
// scripts and the settings panels' have none, nor have the setting toggles.
var nvdaGlobalSpeakOnDemand = map[string]bool{
	"readLineStartToCaret": true, "readCaretToLineEnd": true,
	"review_readFromLineStart": true, "review_readToLineEnd": true,
	"reportReviewCursorLocation": true, "reportCurrentNavigatorObjectLocation": true,
	"reportCaretLocation": true, "reportFocusObjectLocation": true, "review_currentSymbol": true,
	"reportFormattingAtReview": true, "reportFormatting": true, "reportFormattingAtCaret": true,
	"reportActiveConfigurationProfile": true, "reportCaretLanguage": true, "reportScreenCurtainState": true,
}

// NVDAGlobalScriptSpeaksOnDemand reports whether script, one of
// NVDAGlobalScripts, is marked speakOnDemand in globalCommands: what it
// says is spoken in on-demand speech mode too.
func NVDAGlobalScriptSpeaksOnDemand(script string) bool { return nvdaGlobalSpeakOnDemand[script] }

// nvdaGlobalScriptDocs are NVDAGlobalScripts' descriptions (their @script
// description), in English, word for word, as input help says them.
var nvdaGlobalScriptDocs = map[string]string{
	"readLineStartToCaret": "Reads text from the beginning of the line up to the caret position. " +
		"Pressing this key twice spells this text. " +
		"Pressing three times spells this text using character descriptions.",
	"readCaretToLineEnd": "Reads text from the caret position to the end of the line. " +
		"Pressing this key twice spells this text. " +
		"Pressing three times spells this text using character descriptions.",
	"review_readFromLineStart": "Reads the text from the beginning of the line up to the review cursor. " +
		"Pressing twice spells this text. " +
		"Pressing three times spells this text using character descriptions.",
	"review_readToLineEnd": "Reads the text from the review cursor to the end of the line. " +
		"Pressing twice spells this text. " +
		"Pressing three times spells this text using character descriptions.",
	"mouseScrollUp":                                  "Scroll up at the mouse position",
	"mouseScrollDown":                                "Scroll down at the mouse position",
	"mouseScrollLeft":                                "Scroll left at the mouse position",
	"mouseScrollRight":                               "Scroll right at the mouse position",
	"toggleKeyboardLayout":                           "Toggles between desktop and laptop keyboard layout",
	"toggleReportFontName":                           "Toggles on and off the reporting of font changes",
	"toggleReportFontSize":                           "Toggles on and off the reporting of font size changes",
	"toggleReportFontAttributes":                     "Cycles font attribute reporting between speech, braille, speech and braille, and off.",
	"toggleReportSuperscriptsAndSubscripts":          "Toggles on and off the reporting of superscripts and subscripts",
	"toggleReportRevisions":                          "Toggles on and off the reporting of revisions",
	"toggleReportEmphasis":                           "Toggles on and off the reporting of emphasis",
	"toggleReportStyle":                              "Toggles on and off the reporting of style changes",
	"toggleReportPage":                               "Toggles on and off the reporting of pages",
	"toggleReportLineNumber":                         "Toggles on and off the reporting of line numbers",
	"toggleReportLineSpacing":                        "Toggles on and off the reporting of line spacing",
	"toggleReportCellBorders":                        "Cycles through the cell border reporting settings",
	"toggleReportComments":                           "Toggles on and off the reporting of comments",
	"toggleReportHighlightedText":                    "Toggles on and off the reporting of highlighted text",
	"toggleReportColor":                              "Toggles on and off the reporting of colors",
	"toggleReportAlignment":                          "Toggles on and off the reporting of text alignment",
	"toggleReportSpellingErrors":                     "Cycles through options for how to report spelling or grammar errors",
	"toggleReportLineIndentation":                    "Cycles through line indentation settings",
	"toggleignoreBlankLinesForReportLineIndentation": "Toggles on and off the ignoring of blank lines for line indentation reporting",
	"toggleReportParagraphIndentation":               "Toggles on and off the reporting of paragraph indentation",
	"toggleReportTables":                             "Toggles on and off the reporting of tables",
	"toggleReportTableHeaders":                       "Cycle through the possible modes to report table row and column headers",
	"toggleReportTableCellCoords":                    "Toggles on and off the reporting of table cell coordinates",
	"toggleReportLinks":                              "Toggles on and off the reporting of links",
	"toggleReportLinkType":                           "Toggles on and off the reporting of link type",
	"toggleReportGraphics":                           "Toggles on and off the reporting of graphics",
	"toggleReportLists":                              "Toggles on and off the reporting of lists",
	"toggleReportHeadings":                           "Toggles on and off the reporting of headings",
	"toggleReportGroupings":                          "Toggles on and off the reporting of groupings",
	"toggleReportBlockQuotes":                        "Toggles on and off the reporting of block quotes",
	"toggleReportLandmarks":                          "Toggles on and off the reporting of landmarks",
	"toggleReportArticles":                           "Toggles on and off the reporting of articles",
	"toggleReportFrames":                             "Toggles on and off the reporting of frames",
	"toggleReportClickable":                          "Toggles on and off reporting if clickable",
	"toggleReportFigures":                            "Toggles on and off the reporting of figures and captions",
	"cycleSpeechAutomaticLanguageSwitching":          "Cycles through the possible choices for automatic language switching: off, language only and language and dialect.",
	"toggleDelayedCharacterDescriptions":             "Toggles on and off delayed descriptions for characters on cursor movement",
	"toggleMouseTextResolution":                      "Toggles how much text will be spoken when the mouse moves",
	"toggleMouseAudioCoordinates":                    "Toggles beeps that report mouse coordinates as the mouse moves",
	"toggleReportCLDR":                               "Toggles on and off the reporting of CLDR characters, such as emojis",
	"speech_cycleUnicodeNormalization":               "Cycle through the speech Unicode normalization states",
	"cycleParagraphStyle":                            "Cycles through paragraph navigation styles",
	"toggleSimpleReviewMode":                         "Toggles simple review mode on and off",
	"reportReviewCursorLocation": "Reports information about the location of the text at the review cursor, " +
		"or location of the navigator object if there is no text under review cursor.",
	"reportCurrentNavigatorObjectLocation": "Reports information about the location of the current navigator object.",
	"reportCaretLocation": "Reports information about the location of the text at the caret, " +
		"or location of the currently focused object if there is no caret.",
	"reportFocusObjectLocation": "Reports information about the location of the currently focused object.",
	"review_currentSymbol": "Reports the symbol where the review cursor is positioned. " +
		"Pressed twice, shows the symbol and the text used to speak it in browse mode",
	"reportFormattingAtReview": "Reports formatting info for the current review cursor position.",
	"showFormattingAtReview":   "Presents, in browse mode, formatting info for the current review cursor position.",
	"reportFormatting": "Reports formatting info for the current review cursor position." +
		" If pressed twice, presents the information in browse mode",
	"reportFormattingAtCaret":            "Reports formatting info for the text under the caret.",
	"showFormattingAtCaret":              "Presents, in browse mode, formatting info for the text under the caret.",
	"activateBrailleSettingsDialog":      "Shows NVDA's braille settings",
	"activatePrivacyAndSecuritySettings": "Shows NVDA's privacy and security settings",
	"activateReviewCursorDialog":         "Shows NVDA's review cursor settings",
	"activateInputCompositionDialog":     "Shows NVDA's input composition settings",
	"activateDocumentNavigationDialog":   "Shows NVDA's document navigation settings",
	"activateMathSettings":               "Shows NVDA's math settings",
	"activateWindowsOCRSettings":         "Shows NVDA's Windows OCR settings",
	"activateAdvancedSettings":           "Shows NVDA's Advanced settings",
	"activateDefaultDictionaryDialog":    "Shows the NVDA default dictionary dialog",
	"activateVoiceDictionaryDialog":      "Shows the NVDA voice-specific dictionary dialog",
	"activateTemporaryDictionaryDialog":  "Shows the NVDA temporary dictionary dialog",
	"activateSpeechSymbolsDialog":        "Shows the NVDA symbol pronunciation dialog",
	"activateInputGesturesDialog":        "Shows the NVDA input gestures dialog",
	"reportActiveConfigurationProfile":   "Reports the name of the current NVDA configuration profile",
	"toggleConfigProfileTriggers": "Toggles disabling of all configuration profile triggers. " +
		"Disabling remains in effect until NVDA is restarted",
	"reportScreenCurtainState": "Reports the state of the screen curtain.",
	"reportLinkDestinationInWindow": "Displays the destination URL of the link at the position of caret or focus in a window, " +
		"instead of just speaking it. May be preferred by braille users.",
	"cycleOcrLanguage":                           "Cycles through the available languages for Windows OCR",
	"braille_toggleSpeakOnRouting":               "Toggles speaking the character under the cursor when routing cursor in text",
	"toggleSpeakingOnNavigatingByUnit":           "Toggles on and off speaking when navigating by lines or paragraph with braille",
	"braille_cycleShowMessages":                  "Cycle through the braille show messages modes",
	"toggleReportSpellingErrorsInBraille":        "Toggles reporting spelling or grammar errors in braille",
	"braille_cycleReviewRoutingMovesSystemCaret": "Cycle through the braille move system caret when routing review cursor states",
	"braille_toggleFocusContextPresentation":     "Toggle the way context information is presented in braille",
	"braille_toggleShowCursor":                   "Toggle the braille cursor on and off",
	"braille_cycleCursorShape":                   "Cycle through the braille cursor shapes",
	"braille_cycleShowSelection":                 "Cycle through the braille show selection states",
	"braille_cycleUnicodeNormalization":          "Cycle through the braille Unicode normalization states",
	"toggleAutomaticRefreshOfRecogResult":        "Toggle periodical refresh of a Windows OCR result",
	"braille_reportFormatting":                   "Reports formatting info for the text under this braille cell",
	"braille_selectRange":                        "Selects the text from the first up to the last braille cell",
	"braille_toggleShift":                        "Virtually toggles the shift key to emulate a keyboard shortcut with braille input",
	"braille_toggleControl":                      "Virtually toggles the control key to emulate a keyboard shortcut with braille input",
	"braille_toggleAlt":                          "Virtually toggles the alt key to emulate a keyboard shortcut with braille input",
	"braille_toggleWindows":                      "Virtually toggles the left windows key to emulate a keyboard shortcut with braille input",
	"braille_toggleNVDAKey":                      "Virtually toggles the NVDA key to emulate a keyboard shortcut with braille input",
	"braille_toggleControlShift":                 "Virtually toggles the control and shift keys to emulate a keyboard shortcut with braille input",
	"braille_toggleAltShift":                     "Virtually toggles the alt and shift keys to emulate a keyboard shortcut with braille input",
	"braille_toggleWindowsShift": "Virtually toggles the left windows and shift keys to emulate a " +
		"keyboard shortcut with braille input",
	"braille_toggleNVDAKeyShift": "Virtually toggles the NVDA and shift keys to emulate a keyboard shortcut with braille input",
	"braille_toggleControlAlt":   "Virtually toggles the control and alt keys to emulate a keyboard shortcut with braille input",
	"braille_toggleControlAltShift": "Virtually toggles the control, alt, and shift keys to emulate a " +
		"keyboard shortcut with braille input",
	// pgettext("reportLanguage", …): see NVDAGlobalScriptDocContext.
	"reportCaretLanguage": "Reports the language for the text under the caret. " +
		"If pressed twice, presents the information in browse mode",
}

// NVDAGlobalScriptDocContext is the translation context (pgettext's) of
// script's description: "reportLanguage" for reportCaretLanguage, "" for
// the rest.
func NVDAGlobalScriptDocContext(script string) string {
	if script == "reportCaretLanguage" {
		return "reportLanguage"
	}
	return ""
}

// NVDAGlobalScriptDoc is the description of script, one of
// NVDAGlobalScripts, in English: "Toggles on and off the reporting of links".
func NVDAGlobalScriptDoc(script string) string { return nvdaGlobalScriptDocs[script] }

// NVDA's script categories (globalCommands' and inputCore's SCRCAT_*), as
// its Input Gestures dialog groups the scripts under them, in English.
const (
	NVDAScriptCategoryBrowseMode         = "Browse mode"                   // inputCore.SCRCAT_BROWSEMODE: browse mode's quick navigation
	NVDAScriptCategoryBraille            = "Braille"                       // SCRCAT_BRAILLE
	NVDAScriptCategoryConfig             = "Configuration"                 // SCRCAT_CONFIG
	NVDAScriptCategoryDocumentFormatting = "Document formatting"           // SCRCAT_DOCUMENTFORMATTING
	NVDAScriptCategoryFocus              = "System focus"                  // SCRCAT_FOCUS
	NVDAScriptCategoryInput              = "Input"                         // SCRCAT_INPUT
	NVDAScriptCategoryKeyboardEmulation  = "Emulated system keyboard keys" // inputCore.SCRCAT_KBEMU
	NVDAScriptCategoryMisc               = "Miscellaneous"                 // inputCore.SCRCAT_MISC: a script with no category
	NVDAScriptCategoryMouse              = "Mouse"                         // SCRCAT_MOUSE
	NVDAScriptCategoryObjectNavigation   = "Object navigation"             // SCRCAT_OBJECTNAVIGATION
	NVDAScriptCategorySpeech             = "Speech"                        // SCRCAT_SPEECH
	NVDAScriptCategorySystemCaret        = "System caret"                  // SCRCAT_SYSTEMCARET
	NVDAScriptCategoryTextReview         = "Text review"                   // SCRCAT_TEXTREVIEW
	NVDAScriptCategoryTools              = "Tools"                         // SCRCAT_TOOLS, in context "script category"
)

// nvdaGlobalScriptCategories are NVDAGlobalScripts' categories (their
// @script category; Miscellaneous for those that have none:
// getScriptCategory, GlobalCommands having no scriptCategory).
var nvdaGlobalScriptCategories = func() map[string]string {
	m := map[string]string{}
	for cat, scripts := range map[string][]string{
		NVDAScriptCategoryConfig: {"activateAdvancedSettings", "activateBrailleSettingsDialog", "activateDefaultDictionaryDialog",
			"activateDocumentNavigationDialog", "activateInputCompositionDialog", "activateInputGesturesDialog", "activateMathSettings",
			"activatePrivacyAndSecuritySettings", "activateReviewCursorDialog", "activateSpeechSymbolsDialog",
			"activateTemporaryDictionaryDialog", "activateVoiceDictionaryDialog", "activateWindowsOCRSettings",
			"reportActiveConfigurationProfile", "toggleConfigProfileTriggers"},
		NVDAScriptCategoryDocumentFormatting: {"toggleReportAlignment", "toggleReportArticles", "toggleReportBlockQuotes",
			"toggleReportCellBorders", "toggleReportClickable", "toggleReportColor", "toggleReportComments", "toggleReportEmphasis",
			"toggleReportFigures", "toggleReportFontAttributes", "toggleReportFontName", "toggleReportFontSize", "toggleReportFrames",
			"toggleReportGraphics", "toggleReportGroupings", "toggleReportHeadings", "toggleReportHighlightedText",
			"toggleReportLandmarks", "toggleReportLineIndentation", "toggleReportLineNumber", "toggleReportLineSpacing",
			"toggleReportLinkType", "toggleReportLinks", "toggleReportLists", "toggleReportPage", "toggleReportParagraphIndentation",
			"toggleReportRevisions", "toggleReportSpellingErrors", "toggleReportSpellingErrorsInBraille", "toggleReportStyle", "toggleReportSuperscriptsAndSubscripts",
			"toggleReportTableCellCoords", "toggleReportTableHeaders", "toggleReportTables",
			"toggleignoreBlankLinesForReportLineIndentation"},
		NVDAScriptCategoryBraille: {"braille_cycleCursorShape", "braille_cycleReviewRoutingMovesSystemCaret", "braille_cycleShowMessages",
			"braille_cycleShowSelection", "braille_cycleUnicodeNormalization", "braille_toggleFocusContextPresentation",
			"braille_toggleShowCursor", "braille_toggleSpeakOnRouting", "toggleSpeakingOnNavigatingByUnit",
			"braille_reportFormatting", "braille_selectRange"},
		NVDAScriptCategoryKeyboardEmulation: {"braille_toggleShift", "braille_toggleControl", "braille_toggleAlt",
			"braille_toggleWindows", "braille_toggleNVDAKey", "braille_toggleControlShift", "braille_toggleAltShift",
			"braille_toggleWindowsShift", "braille_toggleNVDAKeyShift", "braille_toggleControlAlt", "braille_toggleControlAltShift"},
		NVDAScriptCategoryFocus: {"reportFocusObjectLocation"},
		NVDAScriptCategoryInput: {"toggleKeyboardLayout"},
		NVDAScriptCategoryMisc:  {"cycleOcrLanguage", "reportScreenCurtainState", "toggleAutomaticRefreshOfRecogResult"},
		NVDAScriptCategoryMouse: {"mouseScrollDown", "mouseScrollLeft", "mouseScrollRight", "mouseScrollUp",
			"toggleMouseAudioCoordinates", "toggleMouseTextResolution"},
		NVDAScriptCategoryObjectNavigation: {"reportCurrentNavigatorObjectLocation", "reportReviewCursorLocation", "toggleSimpleReviewMode"},
		NVDAScriptCategorySpeech: {"cycleSpeechAutomaticLanguageSwitching", "speech_cycleUnicodeNormalization",
			"toggleDelayedCharacterDescriptions", "toggleReportCLDR"},
		NVDAScriptCategorySystemCaret: {"cycleParagraphStyle", "readCaretToLineEnd", "readLineStartToCaret", "reportCaretLanguage",
			"reportCaretLocation", "reportFormattingAtCaret", "showFormattingAtCaret"},
		NVDAScriptCategoryTextReview: {"reportFormatting", "reportFormattingAtReview", "review_currentSymbol",
			"review_readFromLineStart", "review_readToLineEnd", "showFormattingAtReview"},
		NVDAScriptCategoryTools: {"reportLinkDestinationInWindow"},
	} {
		for _, s := range scripts {
			m[s] = cat
		}
	}
	return m
}()

// NVDAScriptCategory is the category NVDA's Input Gestures dialog lists
// script, one NVDASettings.Gestures binds, under (one of the
// NVDAScriptCategory constants, in English), and the category's translation
// context ("script category" for Tools, "" for the others): Browse mode for
// a quick navigation script (browseMode's scriptCategory), one of
// NVDABoundScripts' its Category. It is "" for a script Gestures doesn't
// bind.
func NVDAScriptCategory(script string) (category, ctx string) {
	if _, _, ok := NVDAGestureScript(script); ok {
		return NVDAScriptCategoryBrowseMode, ""
	}
	category = nvdaGlobalScriptCategories[script]
	if s, ok := NVDABoundScriptOf(script); ok {
		category = s.Category
	}
	if category == NVDAScriptCategoryTools {
		ctx = "script category"
	}
	return category, ctx
}

// IsNVDAGlobalScript reports whether script is one of NVDAGlobalScripts.
func IsNVDAGlobalScript(script string) bool { return slices.Contains(NVDAGlobalScripts, script) }

// nvdaUnsimulatedGlobalScripts are globalCommands' other scripts NVDA binds
// no key to, which Gestures can't bind, and why.
var nvdaUnsimulatedGlobalScripts = func() map[string]string {
	m := map[string]string{}
	for why, scripts := range map[string][]string{
		// toggleFollowMouse is the magnifier's mouse tracking, not the review
		// cursor's FollowMouse.
		"the magnifier's tracking isn't simulated": {
			"toggleFollowMouse", "toggleFollowSystemFocus", "toggleFollowReview", "toggleFollowNavigatorObject",
			"toggleAllFollow", "cycleTrackingModes",
		},
		"the Braille Viewer isn't simulated":      {"toggleBrailleViewer"},
		"Remote Access isn't simulated":           {"toggleRemoteMute"},
		"the Speech Viewer isn't simulated":       {"toggleSpeechViewer"},
		"the Add-on Store isn't simulated":        {"activateAddonsManager"},
		"NVDA's developer tools aren't simulated": {"startWxInspectionTool", "openUserConfigurationDirectory"},
		// The settings dialog lists these categories, with no controls.
		"its settings panel's settings aren't simulated": {
			"activateVisionSettingsDialog", "activateRemoteAccessSettings",
			"activateAddonStoreSettings",
		},
	} {
		for _, s := range scripts {
			m[s] = why
		}
	}
	return m
}()

// NVDAGestureItems are browseMode's quick navigation item types that have
// no key by default (addQuickNav's key=None), which NVDASettings.Gestures
// can bind, in browseMode's order: the elements gecko_ia2 searches for,
// verticalParagraph (the next paragraph whose left edge on screen is the
// current one's), sameStyle and differentStyle (the next run of text in the
// cursor's style, or in another one), and reference.
var NVDAGestureItems = []string{
	"slider", "clickable", "article", "grouping", "tab", "figure", "menuItem",
	"toggleButton", "progressBar", "math", "verticalParagraph", "sameStyle",
	"differentStyle", "reference",
}

// nvdaGestureWhat is each of NVDAGestureItems as its scripts' messages
// name it (browseMode's nextDoc / nextError: "moves to the next toggle
// button", "no next toggle button").
var nvdaGestureWhat = map[string]string{
	"slider": "slider", "clickable": "clickable element", "article": "article", "grouping": "grouping",
	"tab": "tab", "figure": "figure", "menuItem": "menu item", "toggleButton": "toggle button",
	"progressBar": "progress bar", "math": "math formula", "verticalParagraph": "vertically aligned paragraph",
	"sameStyle": "same style text", "differentStyle": "different style text", "reference": "reference",
}

// nvdaGestureCapitalError are the items whose nextError / prevError start
// with a capital (browseMode's qn(): "No next same style text").
var nvdaGestureCapitalError = map[string]bool{"sameStyle": true, "differentStyle": true}

// NVDAGestureError is what NVDA says when the quick navigation script for
// item finds none (its nextError / prevError, in English): "no next
// article", "No previous same style text".
func NVDAGestureError(item string, forward bool) string {
	no, dir := "no ", "next "
	if nvdaGestureCapitalError[item] {
		no = "No "
	}
	if !forward {
		dir = "previous "
	}
	return no + dir + nvdaGestureWhat[item]
}

// NVDAGestureWhat is item as its quick navigation scripts' messages name
// it: "toggle button" for toggleButton.
func NVDAGestureWhat(item string) string { return nvdaGestureWhat[item] }

// NVDAGestureDoc is the description of the quick navigation script for
// item (its nextDoc / prevDoc, in English): "moves to the next article".
func NVDAGestureDoc(item string, forward bool) string {
	if forward {
		return "moves to the next " + nvdaGestureWhat[item]
	}
	return "moves to the previous " + nvdaGestureWhat[item]
}

// nvdaGestureModifiers are the modifier names a gesture id may have.
var nvdaGestureModifiers = []string{"nvda", "ctrl", "control", "alt", "shift", "windows"}

// nvdaKeyNames are NVDA's key names (source/vkCodes.py byCode, lower-cased)
// of keys that aren't one character, without the mouse buttons and modifiers.
var nvdaKeyNames = func() map[string]bool {
	m := map[string]bool{}
	for _, n := range strings.Fields(`break backspace tab numpad5 enter numpadenter pause capslock
		imefinalmode escape imeconvert imenonconvert imeaccept imemodechange space pageup numpad9
		pagedown numpad3 end numpad1 home numpad7 leftarrow numpad4 uparrow numpad8 rightarrow
		numpad6 downarrow numpad2 select print execute printscreen insert numpadinsert delete
		numpaddelete help applications sleep numlocknumpad0 numlocknumpad1 numlocknumpad2
		numlocknumpad3 numlocknumpad4 numlocknumpad5 numlocknumpad6 numlocknumpad7 numlocknumpad8
		numlocknumpad9 numpadmultiply numpadplus numpadseparator numpadminus numpaddecimal
		numpaddivide numlock scrolllock browserback browserforward browserrefresh browserstop
		browsersearch browserfavorites browserhome volumemute volumedown volumeup medianexttrack
		mediaprevtrack mediastop mediaplaypause launchmail launchmediaplayer launchapp1 launchapp2`) {
		m[n] = true
	}
	for i := 1; i <= 24; i++ {
		m[fmt.Sprintf("f%d", i)] = true
	}
	return m
}()

// isNVDAKeyName is whether k, lower-cased, is a key NVDA names: a single
// character or one of nvdaKeyNames.
func isNVDAKeyName(k string) bool {
	return utf8.RuneCountInString(k) == 1 || nvdaKeyNames[k]
}

// gestureSource is a gesture id's source and keyboard layout, if any:
// "kb:", "kb(laptop):", "br(freedomScientific):".
var gestureSource = regexp.MustCompile(`^[a-z]+(\([^)]*\))?:`)

// NVDAGestureScript is the item type and direction of script, a
// Gestures value ("nextArticle" is "article", forward), and whether it is
// one NVDAGestureItems has.
func NVDAGestureScript(script string) (item string, forward bool, ok bool) {
	rest, forward := strings.CutPrefix(script, "next")
	if !forward {
		var prev bool
		if rest, prev = strings.CutPrefix(script, "previous"); !prev {
			return "", false, false
		}
	}
	for _, it := range NVDAGestureItems {
		if rest == strings.ToUpper(it[:1])+it[1:] {
			return it, forward, true
		}
	}
	return "", false, false
}

// NVDAGestureKey is a Gestures key without its "kb:" prefix, lower case:
// what a key parser reads ("shift+j").
func NVDAGestureKey(id string) string {
	id = strings.ToLower(strings.TrimSpace(id))
	id, _ = strings.CutPrefix(id, "kb:")
	return id
}

// normalizedNVDAGestureKey is NVDAGestureKey with NVDA's normalization
// (inputCore.normalizeGestureIdentifier): "control" is "ctrl", the modifiers
// are sorted and the key comes last.
func normalizedNVDAGestureKey(id string) string {
	k := NVDAGestureKey(id)
	parts := strings.Split(k, "+")
	if strings.HasSuffix(k, "++") || k == "+" {
		parts = append(strings.Split(strings.TrimSuffix(k, "++"), "+"), "+")
	}
	if len(parts) < 2 {
		return k
	}
	mods := parts[:len(parts)-1]
	for i, m := range mods {
		if m == "control" {
			mods[i] = "ctrl"
		}
	}
	slices.Sort(mods)
	return strings.Join(mods, "+") + "+" + parts[len(parts)-1]
}

// validateNVDAGestures is what is wrong with gestures, nil when nothing is.
func validateNVDAGestures(gestures map[string]string) []error {
	var errs []error
	seen := map[string]string{}
	ids := make([]string, 0, len(gestures))
	for id := range gestures {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	for _, id := range ids {
		script := gestures[id]
		k := NVDAGestureKey(id)
		lower := strings.ToLower(strings.TrimSpace(id))
		if IsNVDATouchGestureID(id) {
			errs = append(errs, validateNVDATouchBinding(id, script, seen)...)
			continue
		}
		if src := gestureSource.FindString(lower); src != "" && src != "kb:" {
			errs = append(errs, fmt.Errorf("NVDASettings.Gestures: %q: only keyboard gestures (\"kb:\"), for every keyboard layout, and touch screen gestures (\"ts:\") are simulated", id))
			continue
		}
		parts := strings.Split(k, "+")
		if strings.HasSuffix(k, "++") || k == "+" {
			parts = append(strings.Split(strings.TrimSuffix(k, "++"), "+"), "+")
		}
		bad := false
		for i, p := range parts {
			if p == "" || strings.ContainsAny(p, " \t") {
				bad = true
				break
			}
			if i < len(parts)-1 && !slices.Contains(nvdaGestureModifiers, p) {
				bad = true
				break
			}
			if i == len(parts)-1 && (slices.Contains(nvdaGestureModifiers, p) || !isNVDAKeyName(p)) {
				bad = true // a modifier alone, or a name NVDA doesn't know
			}
		}
		if bad {
			errs = append(errs, fmt.Errorf("NVDASettings.Gestures: %q isn't a key: modifiers (%s) then a key, joined with \"+\", as NVDA's gesture ids are (\"kb:shift+j\")", id, strings.Join(nvdaGestureModifiers, ", ")))
			continue
		}
		nk := normalizedNVDAGestureKey(id)
		if other, ok := seen[nk]; ok {
			errs = append(errs, fmt.Errorf("NVDASettings.Gestures: %q and %q are the same key", other, id))
			continue
		}
		seen[nk] = id
		if IsNVDAGlobalScript(script) {
			continue
		}
		if _, ok := NVDABoundScriptOf(script); ok {
			continue
		}
		if script == NVDAUnbind {
			if len(NVDADefaultScriptsFor(id)) == 0 {
				errs = append(errs, fmt.Errorf("NVDASettings.Gestures: %q: \"None\" unbinds one of the default gestures of NVDA's commands (NVDABoundScripts: \"kb:NVDA+f7\", \"kb:h\"), and NVDA binds no command to this key", id))
			}
			continue
		}
		if why, ok := nvdaUnsimulatedGlobalScripts[script]; ok {
			errs = append(errs, fmt.Errorf("NVDASettings.Gestures: %q: %q isn't simulated (%s)", id, script, why))
			continue
		}
		if _, _, ok := NVDAGestureScript(script); !ok {
			errs = append(errs, fmt.Errorf("NVDASettings.Gestures: %q: unknown script %q (\"next\" or \"previous\" and one of %s, capitalised: \"nextArticle\"; one of %s; one of NVDA's default-bound commands, %s; or \"None\" to unbind a default gesture)", id, script, strings.Join(NVDAGestureItems, ", "), strings.Join(NVDAGlobalScripts, ", "), strings.Join(nvdaBoundScriptNames(), ", ")))
		}
	}
	return errs
}

// NVDASpellingErrorReport is how NVDA reports a spelling or grammar error
// as text is read (its ReportSpellingErrors flags but off, which is
// ReportSpellingErrors false).
type NVDASpellingErrorReport string

const (
	NVDASpellingSpeech         NVDASpellingErrorReport = "speech"         // "spelling error" (the default)
	NVDASpellingSound          NVDASpellingErrorReport = "sound"          // "(sound: text error)"
	NVDASpellingSpeechAndSound NVDASpellingErrorReport = "speechAndSound" // the sound, then "spelling error"
	NVDASpellingBraille        NVDASpellingErrorReport = "braille"        // in braille only: nothing spoken
)

// NVDATextErrorSound is how the transcript records NVDA's error sound
// (waves\textError.wav).
const NVDATextErrorSound = "(sound: text error)"

// NVDA's defaults for the integer settings (configSpec), which 0 stands for.
const (
	nvdaMaxLineLength               = 100
	nvdaLinesPerPage                = 25
	nvdaMaxSelectionReportingLength = 512
	nvdaSymbolRepeatAnnounce        = 4
	nvdaBrailleMessageTimeout       = 4
)

// NVDABrailleShowMessages is braille.showMessages (configFlags'
// ShowMessages, its 0, 1 and 2).
type NVDABrailleShowMessages string

const (
	// NVDABrailleMessagesDisabled: no message is shown ("Disabled").
	NVDABrailleMessagesDisabled NVDABrailleShowMessages = "disabled"
	// NVDABrailleMessagesUseTimeout: a message is shown for
	// BrailleMessageTimeout seconds ("Use timeout", the default).
	NVDABrailleMessagesUseTimeout NVDABrailleShowMessages = "useTimeout"
	// NVDABrailleMessagesShowIndefinitely: a message stays until what
	// follows a key replaces it ("Show indefinitely").
	NVDABrailleMessagesShowIndefinitely NVDABrailleShowMessages = "showIndefinitely"
)

// NVDABrailleShowMessagesValues are NVDABrailleShowMessages' values in
// NVDA's order (ShowMessages' 0, 1, 2).
var NVDABrailleShowMessagesValues = []NVDABrailleShowMessages{NVDABrailleMessagesDisabled, NVDABrailleMessagesUseTimeout, NVDABrailleMessagesShowIndefinitely}

// NVDABrailleShowMessagesOf is s's BrailleShowMessages, "" being
// NVDABrailleMessagesUseTimeout.
func NVDABrailleShowMessagesOf(s NVDASettings) NVDABrailleShowMessages {
	if s.BrailleShowMessages == "" {
		return NVDABrailleMessagesUseTimeout
	}
	return s.BrailleShowMessages
}

// NVDABrailleMessageTimeoutOf is s's BrailleMessageTimeout in seconds, 0
// being 4.
func NVDABrailleMessageTimeoutOf(s NVDASettings) int {
	if s.BrailleMessageTimeout == 0 {
		return nvdaBrailleMessageTimeout
	}
	return s.BrailleMessageTimeout
}

// NVDASpellingErrorsOf is how s reports spelling and grammar errors as text
// is read: with speech, with NVDA's error sound, and whether at all
// (reportSpellingErrors2 isn't off, which AlertForSpellingErrors needs).
func NVDASpellingErrorsOf(s NVDASettings) (speech, sound, on bool) {
	if !s.ReportSpellingErrors {
		return false, false, false
	}
	switch s.SpellingErrorReport {
	case NVDASpellingSound:
		return false, true, true
	case NVDASpellingSpeechAndSound:
		return true, true, true
	case NVDASpellingBraille:
		return false, false, true
	}
	return true, false, true
}

// NVDAMaxLineLengthUnbounded is MaxLineLength's value for NVDA's 0, "lines
// are no longer split by length" (NVDA 2027.2), 0 here being NVDA's default.
const NVDAMaxLineLengthUnbounded = -1

// NVDAMaxLineLengthOf is s's MaxLineLength as NVDA's
// virtualBuffers.maxLineLength has it: 0 being 100, and
// NVDAMaxLineLengthUnbounded NVDA's 0, no limit.
func NVDAMaxLineLengthOf(s NVDASettings) int {
	switch s.MaxLineLength {
	case 0:
		return nvdaMaxLineLength
	case NVDAMaxLineLengthUnbounded:
		return 0
	}
	return s.MaxLineLength
}

// NVDALinesPerPageOf is s's LinesPerPage, 0 being 25.
func NVDALinesPerPageOf(s NVDASettings) int {
	if s.LinesPerPage == 0 {
		return nvdaLinesPerPage
	}
	return s.LinesPerPage
}

// NVDAMaxSelectionReportingLengthOf is s's MaxSelectionReportingLength, 0
// being 512.
func NVDAMaxSelectionReportingLengthOf(s NVDASettings) int {
	if s.MaxSelectionReportingLength == 0 {
		return nvdaMaxSelectionReportingLength
	}
	return s.MaxSelectionReportingLength
}

// NVDASymbolRepeatAnnounceOff is SymbolRepeatAnnounceThreshold's value for
// NVDA's 0, counting off, 0 here being NVDA's default.
const NVDASymbolRepeatAnnounceOff = -1

// NVDASymbolRepeatAnnounceThresholdOf is s's SymbolRepeatAnnounceThreshold
// as NVDA's speech.symbolRepeatAnnounceThreshold has it: 0 being 4, and
// NVDASymbolRepeatAnnounceOff NVDA's 0, no run counted.
func NVDASymbolRepeatAnnounceThresholdOf(s NVDASettings) int {
	switch s.SymbolRepeatAnnounceThreshold {
	case 0:
		return nvdaSymbolRepeatAnnounce
	case NVDASymbolRepeatAnnounceOff:
		return 0
	}
	return s.SymbolRepeatAnnounceThreshold
}

// NVDASymbolLevel is the symbol level NVDA speaks at (its
// characterProcessing.SymbolLevel).
type NVDASymbolLevel string

const (
	NVDASymbolNone NVDASymbolLevel = "none"
	NVDASymbolSome NVDASymbolLevel = "some" // the default
	NVDASymbolMost NVDASymbolLevel = "most"
	NVDASymbolAll  NVDASymbolLevel = "all"
)

// NVDATypingEcho is where NVDA echoes typing (its TypingEcho).
type NVDATypingEcho string

const (
	NVDAEchoOff          NVDATypingEcho = "off"          // never (speakTypedWords' default)
	NVDAEchoEditControls NVDATypingEcho = "editControls" // only in edit controls (speakTypedCharacters' default)
	NVDAEchoAlways       NVDATypingEcho = "always"       // always
)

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
		ReportPositionInfo:                     true,
		ReportKeyboardShortcuts:                true,
		ReportDynamicContentChanges:            true,
		ReportHelpBalloons:                     true,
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
		SpellingErrorReport:                    NVDASpellingSpeech,
		ReportRevisions:                        true,
		AutoLanguageSwitching:                  true,
		TrustVoiceLanguage:                     true,
		UnicodeNormalization:                   true,
		ReportNormalizedForCharacterNavigation: true,
		ReportClickable:                        true,
		ParagraphStyle:                         NVDAParagraphApplication,
		UseScreenLayout:                        true,
		MouseTracking:                          true,
		EnableOnPageLoad:                       true,
		AutoSayAllOnPageLoad:                   true,
		NativeSelectionMode:                    false,
		AutoPassThroughOnFocusChange:           true,
		PassThroughAudioIndication:             true,
		TrapNonCommandGestures:                 true,
		TouchEnabled:                           true,
		FindHistory:                            true,
		FollowFocus:                            true,
		FollowCaret:                            true,
		SimpleReviewMode:                       true,
		ReportLinkType:                         true,
		ReportMultiSelect:                      false,
		ReportDetails:                          true,
		ReportAriaDescription:                  true,
		CancelExpiredFocusSpeech:               NVDAExpiredFocusDefault,
		SpeechDictsUseModernRegex:              NVDABoolFlagDefault,
		LoadChromiumVBufOnBusyState:            NVDABoolFlagDefault,
		TextParagraphRegex:                     NVDADefaultTextParagraphRegex,
		AlertForSpellingErrors:                 true,
		BeepForLowercaseWithCapsLock:           true,
		SpeechInterruptForCharacters:           true,
		SpeechInterruptForEnter:                true,
		SymbolLevel:                            NVDASymbolSome,
		SpeakTypedCharacters:                   NVDAEchoEditControls,
		SpeakTypedWords:                        NVDAEchoOff,
		SpeakCommandKeys:                       false,
		NumpadInsertNVDAKey:                    true,
		InsertNVDAKey:                          true,
		MaxLineLength:                          nvdaMaxLineLength,
		LinesPerPage:                           nvdaLinesPerPage,
		MaxSelectionReportingLength:            nvdaMaxSelectionReportingLength,
		CLDRSymbols:                            true,
		SymbolRepeatAnnounceThreshold:          nvdaSymbolRepeatAnnounce,
		BrailleShowMessages:                    NVDABrailleMessagesUseTimeout,
		BrailleMessageTimeout:                  nvdaBrailleMessageTimeout,
		BrailleInterruptSpeechWhileScrolling:   NVDABoolFlagDefault,
		BrailleShowCursor:                      true,
		BrailleCursorShapeFocus:                nvdaBrailleCursorShapeFocus,
		BrailleCursorShapeReview:               nvdaBrailleCursorShapeReview,
		BrailleShowSelection:                   NVDABoolFlagDefault,
		BrailleFocusContextPresentation:        NVDABrailleContextChanged,
		BrailleTextWrap:                        NVDABrailleTextWrapDefault,
		BrailleUnicodeNormalization:            NVDABoolFlagDefault,
		BrailleFontFormattingDisplay:           NVDAFontFormattingDefault,
		BrailleReviewRoutingMovesSystemCaret:   NVDAReviewRoutingDefault,
		UseDefaultDictionary:                   true,
		UseVoiceDictionary:                     true,
		Math:                                   NVDAMathDefaults(),
		ScreenCurtainWarnOnLoad:                true,
		ScreenCurtainPlayToggleSounds:          true,
		// Windows' Sticky Keys flags (SKF_AUDIBLEFEEDBACK, SKF_TRISTATE, on
		// in its defaults); Sticky Keys itself is off.
		StickyKeysAudibleFeedback: true,
		StickyKeysLockModifiers:   true,

		// [inputComposition]
		AutoReportAllCandidates:                               true,
		AnnounceSelectedCandidate:                             true,
		AlwaysIncludeShortCharacterDescriptionInCandidateName: true,
		ReportReadingStringChanges:                            true,
		ReportCompositionStringChanges:                        true,
	}
}

// NVDAOCRLanguages are the languages Windows OCR has installed
// (uwpOcr.getLanguages), the codes NVDASettings.OCRLanguage takes: English
// (United States) alone, as on an English Windows.
var NVDAOCRLanguages = []string{"en-US"}

// validateNVDAOneCoreVoiceLanguages refuses a OneCore voice language that
// isn't a locale name ("fr-FR", "de", NVDA's "fr_FR" too) of a known
// language, and one given twice (languageHandler.normalizeLanguage makes
// "fr-fr" and "fr_FR" the same).
func validateNVDAOneCoreVoiceLanguages(langs []string) []error {
	var errs []error
	seen := map[string]bool{}
	for _, l := range langs {
		code := strings.ReplaceAll(strings.TrimSpace(l), "_", "-")
		tag, err := language.Parse(code)
		base, conf := tag.Base()
		if code == "" || err != nil || conf != language.Exact || base.String() == "und" {
			errs = append(errs, fmt.Errorf("NVDASettings.OneCoreVoiceLanguages: %q isn't a language's locale name (\"fr-FR\", \"de-DE\")", l))
			continue
		}
		if key := strings.ToLower(code); seen[key] {
			errs = append(errs, fmt.Errorf("NVDASettings.OneCoreVoiceLanguages: %q given twice", l))
		} else {
			seen[key] = true
		}
	}
	return errs
}

// NVDASymbolLevelOf is s's symbol level, "" being "some".
func NVDASymbolLevelOf(s NVDASettings) NVDASymbolLevel {
	if s.SymbolLevel == "" {
		return NVDASymbolSome
	}
	return s.SymbolLevel
}

// NVDATypedCharactersOf is s's SpeakTypedCharacters, "" being
// "editControls".
func NVDATypedCharactersOf(s NVDASettings) NVDATypingEcho {
	if s.SpeakTypedCharacters == "" {
		return NVDAEchoEditControls
	}
	return s.SpeakTypedCharacters
}

// NVDATypedWordsOf is s's SpeakTypedWords, "" being "off".
func NVDATypedWordsOf(s NVDASettings) NVDATypingEcho {
	if s.SpeakTypedWords == "" {
		return NVDAEchoOff
	}
	return s.SpeakTypedWords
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
	case "DELETED_CONTENT", "INSERTED_CONTENT":
		return !s.ReportRevisions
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
// number), and whether fe is a progress bar to NVDA's ProgressBar overlay
// (a progressbar, a meter or a busy indicator: progressBarNVDA) that isn't
// hidden.
func NVDAProgressValue(fe *FocusedElement) (string, bool) {
	if fe == nil || fe.Ignored {
		return "", false
	}
	e := elementOf(fe)
	if !progressBarNVDA(roleOfNVDA(e).kind) {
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
	switch s.SymbolLevel {
	case "", NVDASymbolNone, NVDASymbolSome, NVDASymbolMost, NVDASymbolAll: // "" is some
	default:
		errs = append(errs, fmt.Errorf("NVDASettings.SymbolLevel: unknown level %q", s.SymbolLevel))
	}
	// KeyboardSettingsPanel.isValid (#2871): at least one NVDA key.
	if !s.CapsLockNVDAKey && !s.NumpadInsertNVDAKey && !s.InsertNVDAKey {
		errs = append(errs, errors.New("NVDASettings: CapsLockNVDAKey, NumpadInsertNVDAKey and InsertNVDAKey are all off: At least one key must be used as the NVDA key."))
	}
	switch s.SpellingErrorReport {
	case "", NVDASpellingSpeech, NVDASpellingSound, NVDASpellingSpeechAndSound, NVDASpellingBraille: // "" is speech
	default:
		errs = append(errs, fmt.Errorf("NVDASettings.SpellingErrorReport: unknown value %q", s.SpellingErrorReport))
	}
	// 0 is NVDA's default; the rest is what NVDA's settings dialog takes.
	for _, n := range []struct {
		name     string
		v        int
		min, max int
	}{
		{"MaxLineLength", s.MaxLineLength, 1, 1000},
		{"LinesPerPage", s.LinesPerPage, 5, 150},
		{"MaxSelectionReportingLength", s.MaxSelectionReportingLength, 1, 10000},
		// configSpec's 0 to 100, its 0 being NVDASymbolRepeatAnnounceOff.
		{"SymbolRepeatAnnounceThreshold", s.SymbolRepeatAnnounceThreshold, 1, 100},
		// configSpec's braille.messageTimeout, min=1, max=20.
		{"BrailleMessageTimeout", s.BrailleMessageTimeout, 1, 20},
	} {
		if n.name == "MaxLineLength" && n.v == NVDAMaxLineLengthUnbounded {
			continue // NVDA's 0: no limit
		}
		if n.name == "SymbolRepeatAnnounceThreshold" && n.v == NVDASymbolRepeatAnnounceOff {
			continue // NVDA's 0: counting off
		}
		if n.v != 0 && (n.v < n.min || n.v > n.max) {
			if n.name == "MaxLineLength" {
				errs = append(errs, fmt.Errorf("NVDASettings.%s: %d is out of range (%d to %d, 0 for NVDA's default, or %d for no limit)", n.name, n.v, n.min, n.max, NVDAMaxLineLengthUnbounded))
				continue
			}
			if n.name == "SymbolRepeatAnnounceThreshold" {
				errs = append(errs, fmt.Errorf("NVDASettings.%s: %d is out of range (%d to %d, 0 for NVDA's default, or %d for off)", n.name, n.v, n.min, n.max, NVDASymbolRepeatAnnounceOff))
				continue
			}
			errs = append(errs, fmt.Errorf("NVDASettings.%s: %d is out of range (%d to %d, or 0 for NVDA's default)", n.name, n.v, n.min, n.max))
		}
	}
	if s.BrailleShowMessages != "" && !slices.Contains(NVDABrailleShowMessagesValues, s.BrailleShowMessages) {
		errs = append(errs, fmt.Errorf("NVDASettings.BrailleShowMessages: unknown value %q (%q, %q or %q, or \"\" for NVDA's default)",
			s.BrailleShowMessages, NVDABrailleMessagesDisabled, NVDABrailleMessagesUseTimeout, NVDABrailleMessagesShowIndefinitely))
	}
	for _, e := range []struct {
		name string
		v    NVDATypingEcho
	}{{"SpeakTypedCharacters", s.SpeakTypedCharacters}, {"SpeakTypedWords", s.SpeakTypedWords}} {
		switch e.v {
		case "", NVDAEchoOff, NVDAEchoEditControls, NVDAEchoAlways: // "" is the default
		default:
			errs = append(errs, fmt.Errorf("NVDASettings.%s: unknown value %q", e.name, e.v))
		}
	}
	if s.CancelExpiredFocusSpeech < NVDAExpiredFocusDefault || s.CancelExpiredFocusSpeech > NVDAExpiredFocusNo {
		errs = append(errs, fmt.Errorf("NVDASettings.CancelExpiredFocusSpeech: %d is out of range (0 Default (Yes), 1 Yes, 2 No)", s.CancelExpiredFocusSpeech))
	}
	for _, f := range []struct {
		name string
		v    NVDABoolFlag
	}{{"SpeechDictsUseModernRegex", s.SpeechDictsUseModernRegex}, {"LoadChromiumVBufOnBusyState", s.LoadChromiumVBufOnBusyState},
		{"BrailleInterruptSpeechWhileScrolling", s.BrailleInterruptSpeechWhileScrolling},
		{"BrailleShowSelection", s.BrailleShowSelection}, {"BrailleUnicodeNormalization", s.BrailleUnicodeNormalization}} {
		switch f.v {
		case "", NVDABoolFlagDefault, NVDABoolFlagEnabled, NVDABoolFlagDisabled: // "" is the default
		default:
			errs = append(errs, fmt.Errorf("NVDASettings.%s: unknown value %q (DEFAULT, ENABLED or DISABLED)", f.name, f.v))
		}
	}
	for _, c := range []struct {
		name string
		v    int
	}{{"BrailleCursorShapeFocus", s.BrailleCursorShapeFocus}, {"BrailleCursorShapeReview", s.BrailleCursorShapeReview}} {
		if c.v < 0 || c.v > 255 {
			errs = append(errs, fmt.Errorf("NVDASettings.%s: %d is out of range (1 to 255, or 0 for NVDA's default)", c.name, c.v))
		}
	}
	if v := s.BrailleFocusContextPresentation; v != "" && !slices.Contains(NVDABrailleFocusContextValues, v) {
		errs = append(errs, fmt.Errorf("NVDASettings.BrailleFocusContextPresentation: unknown value %q (%q, %q or %q, or \"\" for NVDA's default)",
			v, NVDABrailleContextChanged, NVDABrailleContextFill, NVDABrailleContextScroll))
	}
	if v := s.BrailleReviewRoutingMovesSystemCaret; v != "" && !slices.Contains(NVDAReviewRoutingValues, v) {
		errs = append(errs, fmt.Errorf("NVDASettings.BrailleReviewRoutingMovesSystemCaret: unknown value %q (DEFAULT, NEVER, ONLY_WHEN_AUTO_TETHERED or ALWAYS, or \"\" for NVDA's default)", v))
	}
	if v := s.BrailleFontFormattingDisplay; v != "" && !slices.Contains(NVDAFontFormattingValues, v) {
		errs = append(errs, fmt.Errorf("NVDASettings.BrailleFontFormattingDisplay: unknown value %q (DEFAULT, LIBLOUIS or TAGS, or \"\" for NVDA's default)", v))
	}
	if v := s.BrailleTextWrap; v != "" && !slices.Contains(NVDABrailleTextWrapValues, v) {
		errs = append(errs, fmt.Errorf("NVDASettings.BrailleTextWrap: unknown value %q (DEFAULT, NONE, MARK_WORD_CUTS, AT_WORD_BOUNDARIES or AT_WORD_OR_SYLLABLE_BOUNDARIES, or \"\" for NVDA's default)", v))
	}
	if !slices.Contains(NVDAParagraphStartMarkers, s.BrailleParagraphStartMarker) {
		errs = append(errs, fmt.Errorf("NVDASettings.BrailleParagraphStartMarker: unknown value %q (\"\", \" \" or \"¶\")", s.BrailleParagraphStartMarker))
	}
	if _, err := CompileNVDATextParagraphRegex(NVDATextParagraphRegexOf(s)); err != nil {
		errs = append(errs, fmt.Errorf("NVDASettings.TextParagraphRegex: Failed to compile text paragraph regular expression: %v", err))
	}
	if s.OCRLanguage != "" && !slices.Contains(NVDAOCRLanguages, s.OCRLanguage) {
		errs = append(errs, fmt.Errorf("NVDASettings.OCRLanguage: unknown language %q (Windows OCR here has %q, or \"\" for NVDA's default)",
			s.OCRLanguage, NVDAOCRLanguages))
	}
	errs = append(errs, validateNVDAOneCoreVoiceLanguages(s.OneCoreVoiceLanguages)...)
	errs = append(errs, validateNVDATouchNavigationElements(s.TouchNavigationElements)...)
	errs = append(errs, validateNVDASpeechDicts(s)...)
	errs = append(errs, validateNVDAUserSymbols(s)...)
	errs = append(errs, validateNVDAProfiles(s)...)
	errs = append(errs, validateNVDAGestures(s.Gestures)...)
	errs = append(errs, validateNVDAMath(s.Math)...)
	return errors.Join(errs...)
}
