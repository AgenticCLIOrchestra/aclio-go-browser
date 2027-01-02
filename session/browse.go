package session

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/mathcat"
	"github.com/agenticcliorchestra/aclio-go-browser/nvdalocale"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
	"github.com/mxschmitt/playwright-go"
)

// The simulated NVDA's browse mode: its virtual buffer read with a reading
// cursor (line, character and word movement, quick navigation keys, say
// all), the keys it keeps from the page, and its switching between browse
// and focus mode, as NVDA's browseMode, cursorManager and speech modules do
// (with NVDA's defaults). It runs only while b announces: without the screen
// readers there is nothing to hear, and keys reach the page.

// nvdaState is the simulated NVDA's state.
type nvdaState struct {
	mode action.NVDAMode // "" means action.NVDAModeFocus
	// wordEnd is the fields NVDA's speech cache left the cursor in after a
	// word it read ended outside some of the fields the word was in (see
	// wordEndExits), where the cursor is: the next move by word or character
	// compares with them, not with the fields at the cursor.
	wordEnd *wordEndFields
	// fromForeground is set while the next focus NVDA hears is Chrome's
	// focus coming back from another foreground window (NVDA's own, a
	// JavaScript dialog, the Open dialog): landing in focus mode, the root
	// document is spoken before it as a new focus ancestor
	// (sayRootEnteredNVDA). announceFocusWith clears it.
	fromForeground bool
	// tabbedOff is set once Tab (Shift+Tab) ran off the page's end: NVDA's
	// focus is Chrome's address bar, spoken by tabOffNVDA though the
	// simulation keeps focus in the page (st.omnibox unset). tabbedFrom is
	// the node focus left from. The next focus NVDA hears is focus coming
	// back into the document from outside (announceFocusWith).
	tabbedOff  bool
	tabbedFrom int
	// exited is set once NVDA has exited (the Exit dialog's OK on Exit,
	// NVDA+Q with askToExit off), until it is started again: mode is then
	// sleep, and NVDA says and shows nothing at all (see nvdaexit.go).
	exited bool
	// pendingFocus is the element NVDA is focusing itself, at its browse
	// mode cursor (see collapseOrExpand); expandedControl the one
	// Alt+ArrowDown expanded, which focus landing on again returns to browse
	// mode from (browseMode's currentExpandedControl). Both are
	// backendDOMNodeIds, 0 for none.
	pendingFocus, expandedControl int
	// bgHeld is set once a focus event of the page was dropped while one of
	// NVDA's own windows was in front (pageInBackground), bgFocus then the
	// focus NVDA last heard of before it, nil for the document: closing the
	// window speaks the focus by then against it (see nvdawindow.go).
	bgHeld  bool
	bgFocus *preset.FocusedElement
	// dialogCursorDoc is the document (docRoot) whose cursor is owed the
	// focus: a focus move inside one dialog skips the buffer build, and the
	// next vbufFor puts the cursor on the then focus (passFocusDoc). 0: none.
	dialogCursorDoc int
	// keySent is set when NVDA sent the key it got now straight to the page
	// (gesture.send, as collapseOrExpand does), so no script of the focused
	// field runs for it (see pressInField).
	keySent bool
	// sayAllCut is set when the key NVDA gets now came during say all
	// (cutOffForKey), for skim reading (see skimKey).
	sayAllCut bool
	// sayAllScript is the last say all's startedFromScript (sayAll's
	// SayAllHandler.startedFromScript), which a skim reading resume keeps;
	// sayAllWaiting is the say all at the caret whose speech the speech
	// mode dropped, which waits until a key stops it (see stallSayAll).
	sayAllScript  bool
	sayAllWaiting stalledSayAll
	// stallSilent: the last say all stalled because its synthesizer was No
	// speech (a say all profile's, perhaps, gone once it returned), until
	// stalledResult reports it.
	stallSilent bool
	// indent is the focused field's indentation NVDA last read, browseIndent
	// the browse mode document's (see indentation.go); sayingAll is set
	// during say all, which reports none.
	indent, browseIndent string
	sayingAll            bool
	// fieldFormat is the focused text field's format NVDA last read in it
	// (its format field cache, see fieldFormatSpeech).
	fieldFormat formatCache
	// spellcheckOff turns the emulation of Chrome's own spell checker off
	// (SetBrowserSpellcheck, see spellcheck.go).
	spellcheckOff bool
	// caretByFocus is set when NVDA's browse mode cursor last moved because
	// focus did (browseMode's _lastCaretMoveWasFocus), focusMoves counts
	// those moves (see tabOverride).
	caretByFocus bool
	focusMoves   int
	// leftField is set while a key that couldn't move a field's caret runs
	// again in browse mode (see leaveFieldAtEdge).
	leftField bool
	// auto is set while in focus mode NVDA entered by itself (focus landed
	// on a field or widget from browse mode): NVDA goes back to browse mode
	// when focus moves on to something else, or on Escape. Focus mode set by
	// hand (nvdaChangeMode, NVDA+Space, the default) stays until changed.
	auto bool
	// before is the mode to go back to once one-key pass-through has let
	// its key through, input help is turned off or review mode is left.
	// Sleep, input help and one-key pass-through entered from review mode
	// have Review as before, and reviewBase is then the browse or focus
	// mode under review mode, which they go back to with it (stackOver,
	// unstack): in NVDA none of them is a mode, and none changes the tree
	// interceptor's passThrough.
	before     action.NVDAMode
	reviewBase action.NVDAMode
	// inReview is set while in review mode, also while its other keys are
	// handled as in the mode NVDA was in.
	inReview bool
	// review is the review cursor, in reviewMode's text ("object", the
	// default, "document" or "screen"); nav is the navigator object's
	// backendDOMNodeId (0: the object at the review cursor, or the focus);
	// reviewStale is set when focus moved (followFocus) and the review
	// cursor is to move to it before it is next used; mark is the start
	// marked for copying (NVDA+F9); see review.go.
	review      cursorState
	reviewMode  string
	nav         int
	reviewStale bool
	mark        *reviewMark
	// winNav is the navigator object and review cursor in a window outside
	// the page (see winreview.go).
	winNav winNavState
	// lastKey is the gestureID of the key NVDA was given last in this batch
	// of actions: the same key again is a repeated press, and repeats counts them
	// (getLastScriptRepeatCount: 0 for the first press, 1 for the second, …).
	lastKey string
	repeats int
	// stickyNVDA is the NVDA key (Insert, Numpad0, CapsLock) Windows Sticky
	// Keys latched (keyboardHandler's stickyNVDAModifier), "" for none,
	// stickyNVDALocked set once it is locked (stickyNVDAModifierLocked), and
	// stickyAdded set while the key NVDA gets now has the latched key added
	// to the one pressed, which VoiceOver still hears as pressed (see
	// stickykeys.go).
	stickyNVDA       string
	stickyNVDALocked bool
	stickyAdded      bool
	// detailsOrigin is the backendDOMNodeId of the element NVDA+D last
	// reported the details of, detailsIndex the target it reported (NVDA's
	// _annotationNav.lastReported).
	detailsOrigin, detailsIndex int
	// lastSpeech is the text of NVDA's last utterance (its _lastSpeech),
	// which NVDA+X repeats and NVDA+Control+X copies.
	lastSpeech []string
	// typedWord is the word being typed (see editing.go); NVDA's typing
	// echo settings (NVDA+2, NVDA+3, NVDA+4) and symbol level (NVDA+P) are
	// in settings. Caps Lock's state is in keys.
	typedWord []rune
	// locale is the language NVDA speaks in, nil for its own English
	// (SetNVDALocale).
	locale *nvdalocale.Locale
	// textLocales are the locales for text in other languages
	// (SetNVDATextLocales), lastLang the language NVDA last reported
	// switching to (speech's lastReportedLanguage; see language.go).
	textLocales map[string]*nvdalocale.Locale
	lastLang    string
	// settings are NVDA's verbosity settings (SetNVDASettings), NVDA's
	// defaults until set; NVDA+2, NVDA+3, NVDA+4, NVDA+5, NVDA+6, NVDA+7,
	// NVDA+P and NVDA+U change them.
	settings preset.NVDASettings
	// jiebaLoaded: NVDA loaded cppjieba, its Chinese word segmenter
	// (ChineseWordSegmentationStrategy._initCppJieba), as the Document
	// Navigation panel saved the Word Segmentation Standard Chinese; it stays
	// loaded whatever the setting is after (see wordUnit).
	jiebaLoaded bool
	// saved is NVDA's saved configuration, which NVDA+Control+C writes and
	// NVDA+Control+R puts back (see nvdaconfig.go); nil until set.
	saved *nvdaConfig
	// progressBeep and progressSpeech are the percentages NVDA last beeped
	// and spoke for a progress bar, by the bar's centre on screen
	// (behaviors.ProgressBar's progressValueCache, keyed "beep,x,y" and
	// "speech,x,y").
	progressBeep, progressSpeech map[progressPlace]float64
	// cell is the table cell NVDA spoke last, in browse mode or reviewing
	// (speech's _speechState): a cell says its row and column only when
	// they changed.
	cell preset.NVDATableCellState
	// ancestors is which focus ancestors NVDA has had a state change for
	// since focus last moved (their _speakObjectPropertiesCache).
	ancestors preset.NVDAAncestorStates
	// format is the format where NVDA's speech in the document last ended
	// (its formatFieldAttributesCache; see textmarks.go).
	format formatCache
	// edit is NVDA's speech state in the focused rich text editor (see
	// richedit.go).
	edit richEdit
	// autoSel is the selection NVDA last saw in the focused field, nil when
	// none is tracked; fieldKey is set while a key in the field is handled,
	// which checks for a selection change itself (see autoselect.go).
	autoSel  *autoSelect
	fieldKey bool
	// ring is the synth settings ring (see synthring.go).
	ring synthRing
	// synth is the synthesizer NVDA speaks with (see synthdialog.go).
	synth synthDriver
	// audio is NVDA's audio ducking mode and sound split state (see
	// globalinfo.go).
	audio audioState
	// letterNavOff is set while single letter navigation is off
	// (NVDA+Shift+Space; singleLetterNavEnabled): in browse mode, character
	// keys reach the page. Each new document starts with it on.
	letterNavOff bool
	// tableSel is where table navigation last moved (see tablenav.go).
	tableSel tableSelection
	// caretAt is where the reading cursor was in each web document NVDA
	// left, by URL (line and offset; NVDA's _browseModeRememberedCaretPositions):
	// the document loading again starts there (see pageload.go).
	caretAt map[string][2]int
	// dialog is NVDA's Elements List while it is open (see elementslist.go),
	// and elementsType the element type it opens on (the one last
	// activated or moved to; ElementsListDialog.lastSelectedElementType).
	dialog       *elementsList
	elementsType int
	// settingsPanel is NVDA's settings dialog while it is open on one of
	// its panels (see settingspanel.go).
	settingsPanel *settingsPanel
	// profiles are NVDA's configuration profiles (see profiles.go).
	profiles profileState
	// nvdaMenu is NVDA's menu while it is open (NVDA+N), exitDialog its
	// Exit dialog (NVDA+Q) and factoryUndo its "Factory Defaults Restored"
	// message box (see nvdamenu.go).
	nvdaMenu    *nvdaMenu
	exitDialog  *exitDialog
	factoryUndo *factoryUndoBox
	// curtain is NVDA's screen curtain, with its warning dialog while it is
	// open (NVDA+Control+Escape), and curtainConf its section of NVDA's
	// configuration (see screencurtain.go).
	curtain     screenCurtain
	curtainConf curtainConfig
	// magnifier is NVDA's magnifier, magnifierConf its section of NVDA's
	// configuration, brailleConf braille's, and brailleScrollPending when
	// braille's pending automatic scroll call runs (NVDA+Alt+K; see
	// magnifier.go). Once it has run with a display, brailleScrollEvery is
	// the automatic scroll's interval, fixed when it started
	// (_calculateAutoScrollTimeout), and brailleScrollNext when its timer
	// next scrolls the display forward (nvdaBrailleAutoScroll,
	// nvdabraille.go); both are zero until then.
	magnifier     magnifierState
	magnifierConf magnifierConfig
	// touch is NVDA's touch handler (NVDASettings.TouchScreen; see
	// nvdatouch.go), and touchKey is set while a touch gesture runs a
	// script NVDA binds a key to as well, through nvdaKey: it is no key
	// pressed (no Num Lock, no command key spoken, no user binding).
	touch                nvdaTouchState
	touchKey             bool
	brailleConf          brailleConfig
	brailleScrollPending time.Time
	brailleScrollEvery   time.Duration
	brailleScrollNext    time.Time
	// braille is what NVDA's braille display shows (nvdabraille.go), with
	// preset.Preset's NVDABraille on. keyCount counts the keys NVDA got
	// (keyboardHandler.keyCounter: not those passed through), which
	// decides when the next thing shown dismisses a braille message.
	braille  nvdaBrailleState
	keyCount int

	// logText is NVDA's log as the simulation keeps it: NVDA+F1's entries
	// (see devinfo.go), which the menu's View log shows.
	logText string
	// mathcat is NVDA's MathCAT, started the first time math is spoken
	// (see mathcat.go), and math the math NVDA+Alt+M is interacting with,
	// while it is (see math.go).
	mathcat *mathcat.Engine
	math    *mathInteraction
	// mathGen counts the times NVDA's math settings were applied anew
	// (applyMathSettings), so math speech kept from before is spoken again.
	mathGen int
	// recog is NVDA's content recognition Result document while it has
	// NVDA's focus (NVDA+R, see recog.go).
	recog *recogDoc
	// keys is the keyboard's Caps Lock, Num Lock and Scroll Lock state
	// (see togglekeys.go), all off to start with.
	keys toggles
	// find is NVDA's Find dialog while it is open, and notFound the text of
	// its "0 matches" message box while that is (see find.go); findText,
	// findCase and findHistory are the text searched for last, its case
	// sensitivity and the search history, most recent first (NVDA's, kept
	// across documents).
	// sayAllMark is where the last say all started, while a key in the
	// same batch could still cut it off (see interrupt.go).
	sayAllMark *sayAllMark
	// fieldSayAllMark is where the last say all in a focused field started
	// (see sayallfocus.go), likewise.
	fieldSayAllMark *fieldSayAllMark
	// objSayAllMark is where the last say all over objects (NVDA+B)
	// started (see foreground.go), likewise.
	objSayAllMark *objSayAllMark
	// fieldSayAllCut is set when the key the field gets now came during a
	// say all in it (cutOffForKey), for skim reading (see pressInField).
	fieldSayAllCut bool
	// paused is NVDA's speech Shift paused in this batch, until Shift
	// resumes it or it is cancelled (see pauseNVDA).
	paused *speechPause
	// sayAllChunks are where each reading chunk of the last say all starts
	// in the feed (a.said), for live region speech that comes during it
	// (see sayAllLiveAt).
	sayAllChunks []int
	// docRoot is the backend id of the root of the browse mode document the
	// cursor is in (the page's, or a dialog's: see docRoot), docCursors the
	// cursors of the page's other documents, and appBrowse set when NVDA+Space
	// gave the application focus is in a document of its own (see appFocus).
	docRoot    int
	docCursors map[int]cursorState
	// docParent is the document around a dialog's own (an outer dialog's, or
	// the page's), by backend id.
	docParent map[int]int
	appBrowse bool
	// inApp is set while focus is in an application (see appFocus), and
	// appModeBefore / appAutoBefore are the mode NVDA was in before.
	inApp         bool
	appModeBefore action.NVDAMode
	appAutoBefore bool
	// innerDoc is the backend id of the role="document" in an application
	// whose browse mode document focus is in, 0 for none (see
	// innerDocFocus), and innerDocsFocused those of the page that had their
	// first focus (browseMode's _hadFirstGainFocus).
	innerDoc         int
	innerDocsFocused map[int]bool
	innerModes       map[int]action.NVDAMode // the mode each inner document was left in
	// pageMode / pageAuto are the page's own mode from before focus entered an
	// inner document (its tree interceptor keeps its passThrough), restored on
	// leaving it; innerLeft is the mode that document was left in, for the
	// mode report, set by leftInner.
	pageMode  action.NVDAMode
	pageAuto  bool
	innerLeft action.NVDAMode
	leftInner bool
	// noDoc is set while the active tab's top document is editable to
	// Chromium (designMode="on"), which NVDA gives no browse mode document
	// (see editabledoc.go), and noDocWas is the mode NVDA last reported
	// before it (reportPassThrough.last).
	noDoc    bool
	noDocWas action.NVDAMode
	// mouseX and mouseY are where the pointer is (in the page's CSS
	// pixels), mouseChunk the chunk of text NVDA last spoke under it,
	// mouseShape the pointer's shape NVDA last heard of (mouseHandler's
	// curMouseShape, "" before any), and leftLocked / rightLocked whether
	// NVDA holds a button down (see mouse.go).
	mouseX, mouseY          float64
	mouseChunk              string
	mouseShape              string
	mouseObj                int // the backend id of the object under the pointer
	leftLocked, rightLocked bool
	// treeLevel is the tree or list item level NVDA last said first
	// (speech's oldTreeLevel), nil before any (see trackTreeLevel).
	treeLevel *int
	// message is NVDA's browseable message window while it is open (see
	// browseable.go).
	message     *browseableMsg
	find        *findDialog
	notFound    string
	findText    string
	findCase    bool
	findHistory []string
	// jsDialog is the page's JavaScript dialog while it is open (see
	// jsdialog.go).
	jsDialog *jsDialog
	// omnibox is Chrome's address bar while it has focus (see omnibox.go).
	omnibox *omnibox
	// findBar is Chrome's find bar while it has focus, chromeMenu its open
	// context menu, and chromeFindText the find bar's last search, which it shows
	// again as it opens (see chromeui.go). findBarIdle is the find bar left
	// open without focus (a click in the page, another of Chrome's keys
	// taking focus) until the page navigates.
	findBar        *findBar
	findBarIdle    *findBar
	chromeMenu     *chromeMenu
	chromeFindText string
	// toolbar is Chrome's toolbar while it has pane focus (F10, Alt,
	// Shift+Alt+T), a menu it opened open over it (see chromeui.go).
	toolbar *chromeToolbar
	// perm is Chrome's permission prompts: the open one, the requests
	// waiting, the answers remembered (see notifications.go); nil before any.
	perm *permState
	// downloads is Chrome's downloads and its download bubble (see
	// downloads.go); nil before any.
	downloads *dlState
	// typingBurst is set while the type action types its second character
	// on: keys come within NVDA's timers then (the Elements List's
	// type-ahead search), as an agent's separate presses never do.
	typingBurst bool
	// layout is NVDA's keyboard layout ("" means desktop, see laptop.go).
	layout preset.NVDAKeyboardLayout
	// sel is browse mode's text selection, nil when nothing is selected;
	// native is set while native selection mode mirrors it into the page
	// (see selection.go). Native selection mode lasts across switches to
	// focus mode and back, as NVDA's does. It belongs to the document: a
	// new one starts with it off (see pageLoad), and tabNative keeps each
	// other tab's while it isn't active (see attachAnnouncer). focusedDocs
	// marks each tab whose document has had NVDA's first focus
	// (_hadFirstGainFocus, see docFirstFocus). tabDocs keeps the rest of
	// each other tab's browse mode document (its mode, cursor, selection and
	// last focus, see tabdoc.go), and enterFocus is the element NVDA last saw
	// focused in the tab just entered, whose focus event NVDA ignores.
	// sleepLoads marks each tab whose document loaded while NVDA was asleep
	// and hasn't had NVDA's first focus since (see leaveSleep).
	sleepLoads  map[playwright.Page]bool
	sel         *selection
	native      bool
	tabNative   map[playwright.Page]bool
	focusedDocs map[playwright.Page]bool
	tabDocs     map[playwright.Page]tabDoc
	enterFocus  int
	// clipboard is the text on the clipboard, as NVDA+C reads it: what NVDA
	// or the page copied last (see announcerJS); "" until something is.
	clipboard string
	// clipboardPending is what NVDA copied while a dialog froze the page,
	// for the system clipboard once it closes (syncClipboard); nil for none.
	clipboardPending *string
	// speech is NVDA's speech mode ("" means talk), speechCycle the modes
	// NVDA+S cycles through (nil: all), and onDemand is set while a command
	// that reports something speaks (see speech.go).
	speech      preset.NVDASpeechMode
	speechCycle []preset.NVDASpeechMode
	onDemand    bool
	// underInputHelp is set while inInputHelpMode runs a handler in the mode
	// under input help: speech still passes as with input help on.
	underInputHelp bool
	// logon is whether NVDA starts after sign-in and during sign-in, as the
	// General panel's check boxes set them (config.setStartAfterLogon and
	// setStartOnLogonScreen: Windows' registry, not NVDA's configuration,
	// so NVDA+Control+R leaves them).
	logon logonSettings
	// modes are the modes the preset allows (nil: all, see SetNVDAModes):
	// a key doesn't enter one it leaves out, as nvdaChangeMode can't.
	modes []action.NVDAMode
	// The reading cursor: a line of the virtual buffer and a character
	// offset in it. anchor (the backendDOMNodeId of the line's first node)
	// and anchorAt (where the line starts in its text) find the line again
	// in a rebuilt buffer; url resets it on another document.
	line, offset     int
	anchor, anchorAt int
	url              string
	stack            []int // backendDOMNodeIds of the containers the cursor is in, outermost first
	// path is the cursor's node and its ancestors in the buffer, outermost
	// first (see cursorPath): where the cursor goes back to when the page
	// removes its anchor (correctedCursor).
	path []cursorAncestor
}

const (
	// Results reported for keys NVDA keeps from the page.
	nvdaHandled = "NVDA browse mode handled this key: it didn't reach the page."
	nvdaTrapped = "NVDA browse mode kept this key (no command is bound to it): it didn't reach the page."
	// The result for an NVDA command the simulation doesn't perform.
	nvdaNotSimulated = "NVDA command not simulated: nothing happened, and the key didn't reach the page."
	// The result for an NVDA+ key NVDA binds no command to.
	nvdaUnbound = "NVDA has no command for this key: NVDA kept its NVDA key, and the rest of the key reached the page."
)

// unboundNVDAKey is nvdaKey's answer for an NVDA+ key NVDA has no script
// for (inputCore's NoInputGestureAction): not handled, so it reaches the
// page, without the NVDA key, which keyboardHandler never passes on (perform
// presses withoutNVDAKey). NVDA+H in a field types "h", NVDA+Control+F is
// Control+F. In browse mode it isn't trapped: with the NVDA key it is no
// character (isCharacter).
func unboundNVDAKey() (bool, *string, error) {
	msg := nvdaUnbound
	return false, &msg, nil
}

func nvdaOf(b *Browser) *nvdaState {
	if b.nvda == nil {
		b.nvda = &nvdaState{settings: preset.NVDADefaults()}
	}
	return b.nvda
}

func modeOf(st *nvdaState) action.NVDAMode {
	if st == nil || st.mode == "" {
		return action.NVDAModeFocus
	}
	return st.mode
}

// enterPassThrough starts one-key pass-through (NVDA+F2, or nvdaChangeMode):
// the next key goes straight to the page, whatever NVDA would do with it,
// and NVDA then goes back to the mode it was in. NVDA says "Pass next key
// through" (globalCommands.script_passNextKeyThrough). a is nil when b
// doesn't announce.
func enterPassThrough(a *announcer, st *nvdaState) {
	stackOver(st)
	st.mode = action.NVDAModeOneKeyPass
	if a != nil {
		messageNVDA(a, tr(a, "Pass next key through"))
	}
}

// passThroughDone ends one-key pass-through after its key, back in the mode
// NVDA was in before (with whether NVDA had entered it by itself).
func passThroughDone(st *nvdaState) {
	unstack(st)
}

// clearTabOff forgets that Tab left the page (tabOffNVDA): NVDA's focus is in
// the document again (or elsewhere), so the next Tab is an ordinary move.
func clearTabOff(st *nvdaState) {
	if st != nil {
		st.tabbedOff, st.tabbedFrom = false, 0
	}
}

func resetCursor(st *nvdaState) {
	clearTabOff(st) // another document: focus is in it
	st.line, st.offset, st.anchor, st.url, st.stack, st.path = 0, 0, 0, "", nil, nil
	st.sel, st.format, st.browseIndent = nil, formatCache{}, ""
	st.braille.docFormat = preset.NVDABrailleFormatCache{} // the new document's braille format field cache
}

// NVDAMode is b's simulated NVDA mode: action.NVDAModeFocus until an
// nvdaChangeMode action, NVDA+Space or NVDA itself (a page's first focus,
// StartPageFirstFocus's included, putting it in browse mode; browse mode
// switching to focus mode in a field, and back) sets another. VoiceOver, a separate
// program, doesn't depend on it.
func NVDAMode(b *Browser) action.NVDAMode {
	if b == nil {
		return action.NVDAModeFocus
	}
	if m := modeOf(b.nvda); m == action.NVDAModeBrowse && b.nvda.native {
		return action.NVDAModeNativeSelection // browse mode, with native selection on
	}
	return modeOf(b.nvda)
}

// SetNVDAModes sets the NVDA modes a key may put b's simulated NVDA in (nil:
// all of them), the ones the preset's nvdaChangeMode may set. Run sets the
// preset's (preset.AllowedNVDAModes), so a Blind agent can't put NVDA to
// sleep with NVDA+Shift+S either.
func SetNVDAModes(b *Browser, modes []action.NVDAMode) {
	st := nvdaOf(b)
	if a := b.announcer; a != nil {
		a.mu.Lock()
		defer a.mu.Unlock()
	}
	st.modes = slices.Clone(modes)
}

// modeAllowed reports whether a key may put NVDA in m.
func modeAllowed(st *nvdaState, m action.NVDAMode) bool {
	return st.modes == nil || slices.Contains(st.modes, m)
}

// appendSaid adds items, the announcements of one utterance, to what a has
// said, whatever NVDA's mode: VoiceOver, a separate program, says its share
// in every mode; NVDA's share goes through its speech mode (speechFilter),
// and asleep NVDA says nothing (appendUtterances).
func appendSaid(a *announcer, items ...preset.Announcement) []preset.Announcement {
	return appendUtterances(a, 1, items...)
}

// appendFocus adds what the screen readers say for fe, focused now (or
// changed) after a.last: VoiceOver's and NVDA's wording, merged, made of
// NVDA's separate utterances (one per ancestor focus enters, the element,
// its active descendant).
func appendFocus(a *announcer, fe *preset.FocusedElement) {
	voPrev := voFocusPrev(a, fe)
	moved := trackTreeLevel(a, fe)
	trackTableCell(a, fe)
	trackAncestorStates(a, fe)
	rememberFocusSpeech(a, fe)
	from := len(a.said)
	said, high := voFocusItems(a, fe, voPrev)
	appendUtterances(a, preset.NVDAUtterances(settingsOf(a), fe, a.last), said...)
	cancelForFocus(a, fe, a.last, from)
	voBrailleFocus(a, fe, voPrev, said, high) // VoiceOver's braille display, when on (vobraille.go)
	nvdaBrailleFocus(a, fe)                   // NVDA's, when on (nvdabraille.go)
	noteHint(a, fe, voPrev)                   // VoiceOver's hint, after its pause (hints.go)
	if moved {
		a.nvda.treeLevel = preset.NVDATreeLevelAfter(settingsOf(a), fe, a.nvda.treeLevel)
	}
	if a.nvda != nil && modeOf(a.nvda) != action.NVDAModeSleep {
		a.nvda.cell = preset.NVDATableCellAfter(settingsOf(a), fe, a.last)
		a.nvda.ancestors = preset.NVDAAncestorStatesAfter(settingsOf(a), fe, a.last)
	}
	// A rich text editor's line at the caret, read with its fields.
	if c := fe.Caret; c != nil && c.Rich && c.Selected == "" && moved && fe.Value != nil && strings.TrimSpace(*fe.Value) != "" {
		richFocusLine(a, fe)
	}
}

// sayFocusVO adds what VoiceOver alone says for fe, focused now (or changed)
// after it last heard of an element, where NVDA speaks the focus in its own
// way (browse mode's browseFocus, sayFocusNVDA) or not at all (focusing the
// element at its cursor itself): VoiceOver, a separate program, hears every
// focus change whatever NVDA's mode, worded as appendFocus words its share,
// its hint waiting for its pause. NVDA's speech and state are untouched.
func sayFocusVO(a *announcer, fe *preset.FocusedElement) {
	if fe == nil {
		return
	}
	voPrev := voFocusPrev(a, fe)
	said, high := voFocusItems(a, fe, voPrev)
	if vo := voOnly(said); len(vo) > 0 {
		speakUtterances(a, 1, vo...)
		voBrailleFocus(a, fe, voPrev, vo, high) // VoiceOver's braille display, when on (vobraille.go)
	}
	noteHint(a, fe, voPrev)
}

// voFocusPrev is the element VoiceOver goes on from for the focus on fe, as
// it last heard of it (NVDA alone having heard of changes since, changeNVDA);
// VoiceOver's state is reset as it hears fe.
func voFocusPrev(a *announcer, fe *preset.FocusedElement) *preset.FocusedElement {
	voPrev := voHeard(a)
	if a.voCellPrev != nil {
		voPrev = voCellContext(a.voCellPrev, fe)
	}
	a.voLast, a.voFor, a.voCellPrev = nil, nil, nil
	return voPrev
}

// voFocusItems words the focus on fe for both readers after voPrev, shared
// by appendFocus and sayFocusVO. VoiceOver reads a copy of fe and voPrev named
// by their custom labels (volabel.go); NVDA reads its own copy of fe, as
// Chrome on Windows gives it (nvdaImageFocused). VoiceOver says the
// landmark focus moves into after the element when its cursor wasn't in it
// (voCursorContext), and its cursor then follows focus there
// (voCursorFollowsFocus). It also words braille as at High (high, nil
// unless the speech is trimmed), before the cursor follows focus.
func voFocusItems(a *announcer, fe, voPrev *preset.FocusedElement) (said, high []preset.Announcement) {
	o := voOptions(a)
	said = voFocusWords(a, fe, voPrev, o)
	if a != nil && a.brailleOut && voSpeechLow(a) {
		// Braille is worded as at High, before the cursor follows focus.
		high = voFocusWords(a, fe, voPrev, voBrailleOptions(o))
	}
	voCursorFollowsFocus(a, fe, voPrev)
	return said, high
}

// voFocusWords is the wording of the focus on fe after voPrev with
// VoiceOver's options o, its languages marked and its redundant labels
// skipped.
func voFocusWords(a *announcer, fe, voPrev *preset.FocusedElement, o preset.VoiceOverOptions) []preset.Announcement {
	said := preset.AnnounceEachSinceAtWith(voIgnoreGroups(a, voLabelled(a, fe)), voIgnoreGroups(a, voLabelled(a, voPrev)), voCursorContext(a, fe, voPrev), nvdaImageFocused(a, fe), nvdaImageFocused(a, a.last), a.lang, o, localeOf(a), settingsOf(a))
	voFocusLangs(a, fe, said) // VoiceOver's Detect Languages: the name's and value's language (volanguage.go)
	if fe != nil && fe.Name != nil {
		// VoiceOver's Skip redundant labels: its share of a name it has just
		// said is dropped, NVDA's kept (vonav.go).
		said = voSkipRedundantSaid(a, *fe.Name, said)
	}
	return said
}

// voOnly is the items VoiceOver says, as VoiceOver's alone.
func voOnly(items []preset.Announcement) []preset.Announcement {
	vo := make([]preset.Announcement, 0, len(items))
	for _, it := range items {
		if it.VoiceOver {
			it.NVDA = false
			vo = append(vo, it)
		}
	}
	return vo
}

// trackTreeLevel gives fe (and its active descendant) the tree or list item
// level NVDA last said first (speech's oldTreeLevel, kept across all its
// speech), for its focus speech, and reports whether focus moved to fe (the
// level is then updated after speaking: NVDATreeLevelAfter).
func trackTreeLevel(a *announcer, fe *preset.FocusedElement) bool {
	if fe == nil || a.nvda == nil {
		return false
	}
	fe.TrackTreeLevel, fe.LastTreeLevel = true, a.nvda.treeLevel
	if ad := fe.ActiveDescendant; ad != nil {
		ad.TrackTreeLevel, ad.LastTreeLevel = true, a.nvda.treeLevel
		if fe.Level != nil {
			ad.LastTreeLevel = preset.NVDATreeLevelAfter(settingsOf(a), &preset.FocusedElement{Role: fe.Role, AXState: fe.AXState}, a.nvda.treeLevel)
		}
	}
	return a.last == nil || fe.NodeID == 0 || fe.NodeID != a.last.NodeID
}

// trackTableCell gives fe the table cell NVDA last spoke (speech's
// _speechState, which browse mode's cells share), for its focus speech: a
// focused cell says its row and column only when they changed. The cell
// is updated after speaking (NVDATableCellAfter).
func trackTableCell(a *announcer, fe *preset.FocusedElement) {
	if fe == nil || a.nvda == nil {
		return
	}
	fe.TrackTableCell, fe.LastTableCell = true, a.nvda.cell
}

// trackAncestorStates gives fe the focus ancestors NVDA has had a state
// change for since focus last moved, for its focus speech: a layout
// ancestor's first change says all its states, later ones only those it
// gained. They are updated after speaking (NVDAAncestorStatesAfter).
func trackAncestorStates(a *announcer, fe *preset.FocusedElement) {
	if fe == nil || a.nvda == nil {
		return
	}
	fe.TrackAncestorStates, fe.LastAncestorStates = true, a.nvda.ancestors
}

// rememberFocusSpeech keeps the last of NVDA's utterances for fe (focused or
// changed after a.last) as its last speech (see appendUtterances).
func rememberFocusSpeech(a *announcer, fe *preset.FocusedElement) {
	if u := preset.NVDAUtteranceList(localeOf(a), settingsOf(a), nvdaImageFocused(a, fe), nvdaImageFocused(a, a.last)); len(u) > 0 && a.nvda != nil && modeOf(a.nvda) != action.NVDAModeSleep {
		a.nvda.lastSpeech = u[len(u)-1]
	}
}

// sayFocusNVDA adds what NVDA alone says for fe, as NVDA's separate
// utterances.
func sayFocusNVDA(a *announcer, fe *preset.FocusedElement) {
	if trackTreeLevel(a, fe) {
		defer func() { a.nvda.treeLevel = preset.NVDATreeLevelAfter(settingsOf(a), fe, a.nvda.treeLevel) }()
	}
	trackTableCell(a, fe)
	trackAncestorStates(a, fe)
	if a.nvda != nil && modeOf(a.nvda) != action.NVDAModeSleep {
		defer func(prev *preset.FocusedElement) {
			a.nvda.cell = preset.NVDATableCellAfter(settingsOf(a), fe, prev)
			a.nvda.ancestors = preset.NVDAAncestorStatesAfter(settingsOf(a), fe, prev)
		}(a.last)
	}
	var said []preset.Announcement
	for _, t := range preset.AnnounceNVDA(localeOf(a), settingsOf(a), nvdaImageFocused(a, fe), nvdaImageFocused(a, a.last)) { // as Chrome gives NVDA its unlabeled images (voimage.go)
		said = append(said, preset.Announcement{Text: t, NVDA: true})
	}
	if len(said) > 0 {
		rememberFocusSpeech(a, fe)
		from := len(a.said)
		appendUtterances(a, preset.NVDAUtterances(settingsOf(a), fe, a.last), said...)
		cancelForFocus(a, fe, a.last, from)
	}
	nvdaBrailleFocus(a, fe) // NVDA's braille display, when on (nvdabraille.go)
}

// appendUtterances is appendSaid for items that NVDA speaks as n separate
// utterances (n speak calls), which matters in beeps speech mode: one beep
// each.
func appendUtterances(a *announcer, n int, items ...preset.Announcement) []preset.Announcement {
	if modeOf(a.nvda) == action.NVDAModeSleep {
		// Asleep, NVDA says nothing (no last speech, no beep); VoiceOver,
		// which NVDA's sleep mode doesn't touch, says its share.
		vo := voOnly(items)
		if len(vo) == 0 {
			return a.said
		}
		return speakUtterances(a, n, vo...)
	}
	return speakUtterances(a, n, items...)
}

// appendLiveSaid is appendSaid for a live region's speech, which NVDA speaks
// in sleep mode too. In Chrome, live regions are spoken by NVDA's in-process
// WinEvent hook (nvdaHelper's ia2LiveRegions.cpp), not by its event handler,
// which sleep mode stops: nvdaControllerInternal_reportLiveRegion returns
// early only with dynamic content changes off or the focus's sleepMode
// "full", and NVDA+Shift+S sets it to True, not "full". So the text goes
// through speech.speakText as when awake: the speech mode, symbols, and the
// last speech NVDA+X repeats. VoiceOver says its share, as in any mode.
func appendLiveSaid(a *announcer, items ...preset.Announcement) []preset.Announcement {
	return speakUtterances(a, 1, items...)
}

// speakUtterances is appendUtterances in any NVDA mode, sleep included.
func speakUtterances(a *announcer, n int, items ...preset.Announcement) []preset.Announcement {
	if nvdaExited(a.nvda) {
		// NVDA has exited: nothing of its speech is left, its live regions'
		// included (no last speech either); VoiceOver says its share.
		if items = voOnly(items); len(items) == 0 {
			return a.said
		}
	}
	if n == 1 && a.nvda != nil {
		// NVDA keeps its last speech (speech's _setLastSpeechString, before
		// the speech mode applies) for NVDA+X: the text it spoke and its pitch changes, not its
		// sounds. A focus change's utterances are kept by rememberFocusSpeech.
		var text []string
		for _, it := range items {
			if it.NVDA && !strings.HasPrefix(it.Text, "(sound: ") && it.Text != "(beep)" {
				text = append(text, it.Text)
			}
		}
		if len(text) > 0 {
			a.nvda.lastSpeech = text
		}
	}
	// VoiceOver muted (a three-finger double-tap, votrackpad.go) says
	// nothing; its sounds still play (low confidence). NVDA's mode doesn't
	// silence it: VoiceOver is a separate program. Its pitch changes
	// (voPitchMarker) go with the speech they are for.
	muted := a.vo != nil && a.vo.muted
	kept := make([]preset.Announcement, 0, len(items))
	for _, it := range items {
		if muted && (voCuttable(it) || voPitchMarker(it)) {
			if !it.NVDA {
				continue
			}
			it.VoiceOver = false
		}
		kept = append(kept, it)
		if it.VoiceOver {
			a.hint = nil // VoiceOver speaks before its pause ended: no hint (hints.go)
		}
	}
	if a.vo == nil {
		a.vo = newVOState(a)
	}
	rememberVoiceOverSpeech(a.vo, kept) // for VO-Z and VO-Shift-C
	// Detect Languages: VoiceOver's voice changes, before the speech
	// they are for, ahead of the symbols, which split items (volanguage.go).
	kept = voDetectLanguages(a, kept)
	kept = speakSymbolsDicts(func(code string) *nvdalocale.Locale { return localeFor(a, code) }, nvdaUserDicts(a.nvda), nvdaSettingsOf(a.nvda).UserSymbols, !speechDictsOff(a.nvda), kept, symbolLevelOf(a.nvda), a.nvda != nil && nvdaSettingsOf(a.nvda).UnicodeNormalization, a.nvda == nil || nvdaSettingsOf(a.nvda).CLDRSymbols, preset.NVDASymbolRepeatAnnounceThresholdOf(nvdaSettingsOf(a.nvda)))
	kept = speakVoiceOverSymbols(a.lang, kept, a.voText) // VoiceOver's punctuation level and text settings (voiceover_punctuation.go, votext.go)
	if a.voMuteSounds {
		// After speakVoiceOverSymbols, which splits the Play Tone tones
		// standing in a text item into items of their own.
		kept = muteVoiceOverSounds(kept)
	}
	if a.nvda != nil {
		kept = speechFilter(a.nvda, kept, n)
		kept = synthFilter(a.nvda, kept) // the No speech synthesizer (see synthdialog.go)
	}
	a.said = append(a.said, kept...)
	return a.said
}

// symbolLevelOf is NVDA's symbol level: its settings' (NVDA+P cycles it),
// "some" by default.
func symbolLevelOf(st *nvdaState) symbolLevel {
	level := preset.NVDASymbolLevelOf(nvdaSettingsOf(st))
	for _, l := range symbolLevels {
		if l.name == string(level) {
			return l.level
		}
	}
	return symbolSome
}

// sayNVDA adds what NVDA alone says, as one utterance.
func sayNVDA(a *announcer, items ...string) {
	var said []preset.Announcement
	lang := ""
	for i, t := range items {
		if code, ok := strings.CutPrefix(t, langMark); ok {
			// A language change (see language.go): reported when text
			// follows it.
			if slices.ContainsFunc(items[i+1:], func(s string) bool { return s != "" && !strings.HasPrefix(s, langMark) }) {
				for _, r := range languageReport(a, code) {
					said = append(said, preset.Announcement{Text: r, NVDA: true})
				}
			}
			lang = textLanguage(a, code)
			continue
		}
		if t != "" {
			said = append(said, preset.Announcement{Text: t, NVDA: true, Lang: lang})
		}
	}
	if len(said) > 0 {
		appendSaid(a, said...)
	}
}

// sayNVDASymbolsAll is sayNVDA for text NVDA speaks at symbol level all,
// whatever its symbol level setting (speech.speakText with symbolLevel
// SymbolLevel.ALL, as input help speaks a key's name): "," is "comma", "["
// "left bracket".
func sayNVDASymbolsAll(a *announcer, items ...string) {
	var said []preset.Announcement
	for _, t := range items {
		if t != "" {
			said = append(said, preset.Announcement{Text: t, NVDA: true, NVDASymbolsAll: true})
		}
	}
	if len(said) > 0 {
		appendSaid(a, said...)
	}
}

// switchMode sets st's mode. Between browse and focus mode NVDA plays a
// sound (its default, virtualBuffers.passThroughAudioIndication), recorded
// as "(sound: focus mode)" / "(sound: browse mode)", or with that setting
// off says "Focus mode" / "Browse mode" (browseMode.reportPassThrough).
func switchMode(a *announcer, st *nvdaState, m action.NVDAMode, auto bool) {
	switchModeOnFocus(a, st, m, auto)()
}

// switchModeOnFocus is switchMode for a focus event (browseMode's
// event_gainFocus): the mode is set at once, but its report is queued
// after the focus speech (_set_selection queues reportPassThrough "so that
// it will be spoken after the actual content"). The caller speaks the
// focus, then calls the returned func to report the change.
func switchModeOnFocus(a *announcer, st *nvdaState, m action.NVDAMode, auto bool) func() {
	old := modeOf(st)
	st.mode, st.auto = m, auto
	nvdaTouchSync(a, st) // post_browseModeStateChange (nvdatouch.go)
	if a == nil || old == m {
		return func() {}
	}
	if m == action.NVDAModeBrowse {
		docFirstFocus(a, st) // the start page's first browse mode, say
	}
	return func() { reportPassThrough(a, st, old, m) }
}

// reportPassThrough is browseMode.reportPassThrough for a change from mode
// old to m: between browse and focus mode, the mode's sound or, with
// passThroughAudioIndication off, its name.
func reportPassThrough(a *announcer, st *nvdaState, old, m action.NVDAMode) {
	sound := nvdaSettingsOf(st).PassThroughAudioIndication
	switch {
	case old == action.NVDAModeBrowse && m == action.NVDAModeFocus && sound:
		sayNVDA(a, "(sound: focus mode)")
	case old == action.NVDAModeBrowse && m == action.NVDAModeFocus:
		messageNVDA(a, tr(a, "Focus mode"))
	case old == action.NVDAModeFocus && m == action.NVDAModeBrowse && sound:
		sayNVDA(a, "(sound: browse mode)")
	case old == action.NVDAModeFocus && m == action.NVDAModeBrowse:
		messageNVDA(a, tr(a, "Browse mode"))
	}
}

// docFirstFocus is NVDA's first treeInterceptor_gainFocus on the active
// tab's document (browseMode's _hadFirstGainFocus): the first time NVDA is
// in browse or focus mode there (a page load, entering a tab, the start
// page's first switch to browse mode), with the nativeSelectionMode setting
// on, the document starts in native selection mode, silently, the page's
// selection cleared and NVDA's put into it
// (_initialize_nativeAppSelectionModeSupport). Later calls do nothing.
func docFirstFocus(a *announcer, st *nvdaState) {
	if a == nil || a.page == nil || st.focusedDocs[a.page] {
		return
	}
	if st.focusedDocs == nil {
		st.focusedDocs = map[playwright.Page]bool{}
	}
	st.focusedDocs[a.page] = true
	delete(st.sleepLoads, a.page) // its first focus, had awake
	if nvdaSettingsOf(st).NativeSelectionMode && modeAllowed(st, action.NVDAModeBrowse) {
		st.sel = nil
		_ = setNativeSelection(a, true)
	}
}

// setNVDAMode sets b's simulated NVDA mode by hand (the zero value meaning
// Focus), as nvdaChangeMode does. VoiceOver, a separate program, stays on
// in every mode. What was queued before the change is processed
// first, so it keeps who said it. Entering browse mode puts the reading
// cursor where focus is. Entering focus mode only sets the mode: unlike
// NVDA+Space (see focusAtCursor), it doesn't focus the element at the
// reading cursor: NVDA has no such action. One-key pass-through lasts one
// key, then NVDA is back in the mode it was in.
func setNVDAMode(b *Browser, m action.NVDAMode) error {
	m, err := action.ResolveNVDAMode(m)
	if err != nil {
		return err
	}
	a := b.announcer
	if a == nil {
		st := nvdaOf(b)
		switch m {
		case action.NVDAModeOneKeyPass:
			enterPassThrough(nil, st)
		case action.NVDAModeInputHelp:
			enterInputHelp(nil, st)
		case action.NVDAModeReview:
			enterReview(nil, st)
		case action.NVDAModeNativeSelection:
			st.mode, st.auto, st.native = action.NVDAModeBrowse, false, true
		case action.NVDAModeSleep:
			enterSleep(nil, st)
		default:
			if st.inReview {
				leaveReview(st)
			}
			if m == action.NVDAModeBrowse {
				st.native = false
			}
			st.mode, st.auto = m, false
		}
		return nil
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.nvda == nil {
		a.nvda = nvdaOf(b)
	}
	processLocked(a)
	if nvdaExited(a.nvda) {
		// NVDA has exited: it starts again, as a restart's new copy does
		// (see nvdaexit.go), then goes on to the mode asked for.
		from := len(a.said)
		startNVDA(a)
		if modeOf(a.nvda) != m && !(m == action.NVDAModeNativeSelection && modeOf(a.nvda) == action.NVDAModeBrowse) {
			// Its first focus on the page started a say all, which the mode
			// change cancels.
			cutOffNVDA(a, from, len(a.said))
			stopSayAll(a)
		}
	}
	switch {
	case m == action.NVDAModeOneKeyPass:
		enterPassThrough(a, a.nvda)
		return nil
	case m == action.NVDAModeInputHelp:
		enterInputHelp(a, a.nvda)
		return nil
	case m == action.NVDAModeReview:
		enterReview(a, a.nvda)
		return nil
	case m == action.NVDAModeSleep:
		enterSleep(a, a.nvda)
		return nil
	case modeOf(a.nvda) == action.NVDAModeInputHelp:
		leaveInputHelp(a, a.nvda) // then on to the mode asked for
	case modeOf(a.nvda) == action.NVDAModeSleep:
		loaded := a.nvda.sleepLoads[a.page]
		leaveSleep(a, a.nvda) // then on to the mode asked for
		if loaded && modeOf(a.nvda) != m && !(m == action.NVDAModeNativeSelection && modeOf(a.nvda) == action.NVDAModeBrowse) {
			// The wake handled a page load, whose say all the mode change
			// cancels, as NVDA+Space after NVDA+Shift+S would.
			cutOffNVDA(a, a.batchFrom, len(a.said))
			stopSayAll(a)
		}
	}
	if a.nvda.inReview && modeOf(a.nvda) == action.NVDAModeReview {
		leaveReview(a.nvda) // then on to the mode asked for
	}
	// Native selection is browse mode with native selection mode on; plain
	// Browse turns it off.
	native := m == action.NVDAModeNativeSelection
	if native {
		m = action.NVDAModeBrowse
	}
	if m == action.NVDAModeBrowse && a.page != nil {
		// The mode asked for wins over the setting's first focus.
		if a.nvda.focusedDocs == nil {
			a.nvda.focusedDocs = map[playwright.Page]bool{}
		}
		a.nvda.focusedDocs[a.page] = true
	}
	switchMode(a, a.nvda, m, false)
	if m == action.NVDAModeBrowse {
		cursorToFocus(a)
		if native != a.nvda.native && a.cdp != nil {
			return toggleNativeSelection(a, native)
		}
		a.nvda.native = native
	}
	return nil
}

// announceFocus says what the screen readers say for fe, the element focused
// now (a.last is the one before), as NVDA's mode has it. In browse mode, NVDA
// switches to focus mode by itself when fe is a field or widget it can't
// operate in browse mode, and reads fe in its browse mode wording otherwise;
// in focus mode it entered by itself, it switches back to browse mode when
// focus moves on to something else. Manual focus mode is as before.
func announceFocus(a *announcer, fe *preset.FocusedElement) {
	announceFocusWith(a, fe, appendFocus, sayFocusVO)
}

// processFromForeground is processLocked for a focus move heard as Chrome's
// window comes back to the front (a menu, the find bar, the toolbar or the
// address bar closed): in focus mode NVDA speaks the root document before the
// focus, as returnToDocument does for focus that did not move.
func processFromForeground(a *announcer) {
	a.nvda.fromForeground = true
	processLocked(a)
	a.nvda.fromForeground = false
}

// announceFocusWith is announceFocus with say speaking fe as focus moved to
// it: appendFocus for both screen readers, or sayFocusNVDA for a focus NVDA
// alone has (menustart.go). The mode switching is the same. sayVO is
// VoiceOver's speech for a focus NVDA speaks in its own way (browse mode's
// wording, or nothing): sayFocusVO, or nil for a focus NVDA alone has,
// which VoiceOver isn't told of.
func announceFocusWith(a *announcer, fe *preset.FocusedElement, say, sayVO func(*announcer, *preset.FocusedElement)) {
	st := a.nvda
	if st != nil && st.tabbedOff {
		// Back from the address bar Tab left to: the tree interceptor gains
		// focus again (event_treeInterceptor_gainFocus says the document and
		// the line at the cursor in browse mode), or the new focus ancestor,
		// the root document, is replayed first in focus mode
		// (event_focusEntered). Browse mode says nothing for the control
		// focus left from (_lastFocusObj == obj, enteringFromOutside).
		from := st.tabbedFrom
		st.tabbedOff, st.tabbedFrom, st.fromForeground = false, 0, false
		if modeOf(st) == action.NVDAModeFocus {
			inner, entered := say, false
			say = func(a *announcer, fe *preset.FocusedElement) {
				if !entered {
					entered = true
					sayRootEnteredNVDA(a)
				}
				inner(a, fe)
			}
		} else if modeOf(st) == action.NVDAModeBrowse && a.cdp != nil {
			if buf, err := vbufFor(a); err == nil {
				sayDocumentLine(a, buf)
				if from != 0 && nvdaNodeID(fe) == from {
					// NVDA says nothing for the control focus left from:
					// VoiceOver's speech stays.
					start := len(a.said)
					defer func() {
						kept := a.said[:start]
						for _, it := range a.said[start:] {
							if it.NVDA {
								it.NVDA = false
								if !it.VoiceOver {
									continue
								}
							}
							kept = append(kept, it)
						}
						a.said = kept
					}()
				}
			}
		}
	}
	if st != nil && st.fromForeground {
		// Back from another foreground window: landing in focus mode
		// (pass-through kept, or switched on for a field), browse mode
		// replays the new focus ancestors before the focus is spoken
		// (_replayFocusEnteredEvents), the root document first. NVDA's
		// alone: VoiceOver's speech is unchanged.
		st.fromForeground = false
		inner, entered := say, false
		say = func(a *announcer, fe *preset.FocusedElement) {
			if !entered {
				entered = true
				sayRootEnteredNVDA(a)
			}
			inner(a, fe)
		}
	}
	// Focus moving ends math interaction: NVDA's focus leaves its math
	// object (see math.go).
	if st != nil && st.math != nil && (a.last == nil || nvdaNodeID(fe) != nvdaNodeID(a.last)) {
		st.math = nil
	}
	// So does NVDA's content recognition Result document (see recog.go):
	// focus moving elsewhere dismisses it.
	if st != nil && st.recog != nil && (a.last == nil || nvdaNodeID(fe) != nvdaNodeID(a.last)) {
		st.recog = nil
	}
	// Math focused is spoken with MathCAT's speech (see mathcat.go).
	mathFocus(a, fe)
	// VoiceOver says it as math in its own words (see vomath.go).
	voMathFocus(a, fe)
	if modeOf(st) == action.NVDAModeReview {
		// Focus is handled as in the mode NVDA was in (which may switch
		// between browse and focus mode), then the review cursor follows it.
		st.mode = st.before
		announceFocusWith(a, fe, say, sayVO)
		st.before, st.mode = modeOf(st), action.NVDAModeReview
		a.last = fe
		return
	}
	// Input help catches keys alone: a focus change the page makes is
	// handled in the mode under it (browse mode's wording and its switch to
	// focus mode for a field), and input help stays on over the mode that
	// leaves.
	if inInputHelpMode(st, func() { announceFocusWith(a, fe, say, sayVO) }) {
		a.last = fe
		return
	}
	// NVDA's focus going into, through or out of a popup Chrome draws for
	// the element the page's focus stays on (formpopup.go), with a change
	// VoiceOver hears (a value the popup put in): a focus change, the mode
	// left as it is.
	if popupMoved(fe, a.last) {
		say(a, fe)
		return
	}
	// Focus in an application: no browse mode document, NVDA passes keys
	// (see appFocus); its focus is spoken as any object's.
	inApp := appFocus(st, fe)
	if st.leftInner && !inApp {
		// Back from a role="document"'s browse mode document to the page's:
		// its mode, reported as a change from the one just left.
		st.leftInner = false
		// The page's tree interceptor gaining focus in browse mode
		// speaks the line at its cursor first.
		// A dialog in the page has its own tree interceptor (browseFocus
		// announces it, and the line of the one focus comes back to).
		if r, _ := innermostApp(fe, innerDocs(st)); r != "dialog" && r != "alertdialog" && modeOf(st) == action.NVDAModeBrowse && a.cdp != nil {
			if buf, err := vbufFor(a); err == nil && st.line >= 0 && st.line < len(buf.lines) {
				speakLine(a, buf, st.line)
			}
		}
		reportPassThrough(a, st, st.innerLeft, modeOf(st))
	}
	if inApp {
		if a.last != nil && nvdaNodeID(fe) != 0 && nvdaNodeID(fe) == nvdaNodeID(a.last) {
			sayFocusNVDA(a, fe)
		} else {
			say(a, fe)
		}
		reviewToFocus(st, fe)
		return
	}
	mode := modeOf(st)
	// NVDA's focus: inside a date, time or media element, the object Chromium's
	// focus is on there (shadowfocus.go).
	id := nvdaNodeID(fe)
	moved := a.last == nil || id == 0 || id != nvdaNodeID(a.last)
	// A control Alt+ArrowDown expanded (see collapseOrExpand) taking focus
	// again: its list closed, so NVDA is back in browse mode and speaks it.
	// Any focus event forgets it (a change in place isn't one).
	expanded := st.expandedControl
	if moved {
		st.expandedControl = 0
	}
	if moved && mode == action.NVDAModeFocus && id != 0 && id == expanded {
		switchMode(a, st, action.NVDAModeBrowse, false)
		say(a, fe)
		reviewToFocus(st, fe)
		return
	}
	// NVDA focusing the element at its cursor itself: the focus overlaps
	// the cursor, so it says nothing and stays in browse mode. VoiceOver
	// hears the focus move as any.
	if moved && mode == action.NVDAModeBrowse && id != 0 && id == st.pendingFocus {
		if sayVO != nil {
			sayVO(a, fe)
		}
		st.typedWord = nil
		reviewToFocus(st, fe)
		return
	}
	pass := preset.NVDAShouldPassThrough(fe)
	if !nvdaSettingsOf(st).AutoPassThroughOnFocusChange {
		// Auto pass-through off: focus leaves the mode as it is
		// (shouldPassThrough returns passThrough).
		pass = mode == action.NVDAModeFocus
	}
	same := a.last != nil && id != 0 && id == nvdaNodeID(a.last)
	if !same {
		st.typedWord = nil // focus moved: the word being typed is forgotten (event_loseFocus)
		st.indent = ""     // and the new field's speech starts with no indentation read
		st.fieldFormat = formatCache{}
		if nvdaBrailleShows(a, false, false) {
			// braille.handler.handleGainFocus's _doNewObject (in browse
			// mode on the document, its treeInterceptor) stops NVDA+Alt+K's
			// automatic scroll.
			nvdaBrailleAutoScrollOff(st)
		}
		// The review cursor follows: to the browse mode cursor, now on fe, in
		// browse mode (followCaret), else to fe (followFocus).
		defer func() {
			if modeOf(st) == action.NVDAModeBrowse {
				reviewFollow(st)
			}
			reviewToFocus(st, fe)
			if modeOf(st) == action.NVDAModeBrowse && nvdaSettingsOf(st).FollowCaret {
				st.reviewStale = false // the review cursor is at the browse mode cursor already
			}
		}()
		// Into a role="document" in an application: its own browse mode
		// document gains focus (innerDocFocus).
		if innerDocFocus(a, fe, say, sayVO) {
			return
		}
	}
	switch {
	case mode == action.NVDAModeBrowse && same && pass && activeDescendantID(fe) != activeDescendantID(a.last):
		// Its active descendant moved: Chromium's focus event for the new
		// one, which NVDA's gainFocus decides pass-through on (a grid's
		// row or cell switches to focus mode), the mode reported after it.
		report := switchModeOnFocus(a, st, action.NVDAModeFocus, true)
		say(a, fe)
		report()
	case mode == action.NVDAModeBrowse && same:
		// The focused element changed in place (e.g. a check box ticked):
		// NVDA says what changed, and VoiceOver, in its own words.
		if sayVO != nil {
			sayVO(a, fe)
		}
		sayFocusNVDA(a, fe)
	case mode == action.NVDAModeBrowse && pass:
		// The field is spoken, then the switch to focus mode reported.
		report := switchModeOnFocus(a, st, action.NVDAModeFocus, true)
		passFocusDoc(a, fe)
		say(a, fe)
		report()
	case mode == action.NVDAModeBrowse || (mode == action.NVDAModeFocus && st.auto && !pass):
		// NVDA reads fe in browse mode's wording; VoiceOver, whatever
		// NVDA's mode, in its own. A switch back to browse mode is
		// reported after the focus speech.
		if sayVO != nil {
			sayVO(a, fe)
		}
		report := switchModeOnFocus(a, st, action.NVDAModeBrowse, false)
		if !browseFocus(a, fe) {
			sayFocusNVDA(a, fe)
		}
		report()
	default:
		if !same {
			passFocusDoc(a, fe)
		}
		say(a, fe)
	}
}

// passFocusDoc keeps NVDA's focused browse mode document (docRoot) in step
// with a focus spoken in focus mode, which browseFocus doesn't see: NVDA
// picks the focus's tree interceptor on every focus change, pass-through or
// not (api.setFocusObject, doPreGainFocus), so focus landing in focus mode in
// a dialog's own document is in that document, and leaving it, in either
// mode, is back to the page's (or an outer dialog's), whose cursor stayed
// where it was. The dialog's cursor follows the focus, silently
// (event_gainFocus's _set_selection). Only a focus into, inside or out of a
// dialog's document rebuilds the buffer for it.
func passFocusDoc(a *announcer, fe *preset.FocusedElement) {
	st := a.nvda
	if st == nil || a.cdp == nil {
		return
	}
	inDialog := func(f *preset.FocusedElement) bool {
		r, _ := innermostApp(f, innerDocs(st))
		return r == "dialog" || r == "alertdialog"
	}
	into := inDialog(fe)
	if !into && !inDialog(a.last) {
		return
	}
	if into && a.last != nil && st.docRoot != 0 {
		// Inside the same dialog: the document doesn't change, so no tree
		// fetch; the cursor follows the focus at the next buffer use.
		r, item := innermostApp(fe, innerDocs(st))
		pr, pitem := innermostApp(a.last, innerDocs(st))
		if r == pr && item.Role == pitem.Role && item.Name == pitem.Name &&
			item.Description == pitem.Description && len(fe.Context) == len(a.last.Context) {
			st.dialogCursorDoc = st.docRoot
			return
		}
	}
	prev := st.docRoot
	buf, err := vbufFor(a)
	if err != nil {
		return
	}
	if st.docRoot != prev {
		noteDocMove(a, buf, prev)
	}
	if !into {
		return
	}
	dialogCursorTo(st, buf, fe)
	st.dialogCursorDoc = 0
}

// dialogCursorTo puts the dialog's cursor on fe, silently.
func dialogCursorTo(st *nvdaState, buf *vbuf, fe *preset.FocusedElement) {
	n, ok := buf.byBackend[nvdaNodeID(fe)]
	if !ok {
		n, ok = buf.byBackend[fe.NodeID]
	}
	if !ok {
		return
	}
	if l, ok := buf.lineOf[n]; ok {
		setCursor(st, buf, l, segOffset(buf, l, n))
		st.stack = backendIDs(buf, buf.stackOf(n))
	}
}

// browseFocus reads fe as NVDA does in browse mode, moving the reading
// cursor to its start: the whole of it (speakFocusNode), every line a
// container spans. It reports false when fe isn't in the virtual buffer.
func browseFocus(a *announcer, fe *preset.FocusedElement) bool {
	prev := a.nvda.docRoot
	buf, err := vbufFor(a)
	if err != nil {
		return false
	}
	n, ok := buf.byBackend[nvdaNodeID(fe)]
	if !ok {
		n, ok = buf.byBackend[fe.NodeID]
	}
	if !ok {
		return false
	}
	if _, ok := buf.lineOf[n]; !ok {
		return false
	}
	back := false
	if a.nvda.docRoot != prev {
		back = noteDocMove(a, buf, prev)
	}
	switch {
	case a.nvda.docRoot == prev:
	case buf.root >= 0 && embeddedApp(buf, buf.root) && !back:
		// Into a dialog's own document: the dialog first, as focus
		// entering it (its name and role; an alert dialog's text too),
		// once: the focus is then read from inside it, so a dialog whose
		// aria description keeps it among the focus's containers isn't
		// announced again (NVDA's tree interceptor speaks the focus once,
		// event_focusEntered dropped for what is above it in the document).
		if role, d := innermostApp(fe, innerDocs(a.nvda)); role == "dialog" || role == "alertdialog" {
			sayNVDA(a, d.Name, tr(a, "dialog"), d.Description)
			if to := buf.stackOf(n); len(to) > 0 && to[0] == buf.root {
				a.nvda.stack = backendIDs(buf, []int{buf.root})
			}
		}
	default:
		// Out of a dialog's own document, back to the page's (or an outer
		// dialog's): that tree interceptor gaining focus again speaks the
		// line at its cursor first, in caret order
		// (event_treeInterceptor_gainFocus), then the focus. Back from a
		// role="document"'s, leftInner and innerDocFocus speak it.
		if role, _ := innermostApp(a.last, innerDocs(a.nvda)); (role == "dialog" || role == "alertdialog") && a.nvda.line >= 0 && a.nvda.line < len(buf.lines) {
			speakLine(a, buf, a.nvda.line)
		}
	}
	speakFocusNode(a, buf, n)
	a.nvda.caretByFocus = true
	a.nvda.focusMoves++
	return true
}

// noteDocMove records, as focus moves into the document docRoot from prev's,
// whether that is back to a document containing prev's (an outer dialog's, or
// the page's: NVDA speaks a root unless it is an ancestor of both foci, so it
// isn't spoken again), and reports it. A document's parent is the nearest
// dialog above its root in the buffer's tree, else the page, whatever focus
// came from.
func noteDocMove(a *announcer, buf *vbuf, prev int) bool {
	st := a.nvda
	for p, ok := st.docParent[prev]; ok; p, ok = st.docParent[p] {
		if p == st.docRoot {
			return true
		}
	}
	if st.docParent == nil {
		st.docParent = map[int]int{}
	}
	parent := -1
	if buf.root >= 0 {
		for n := buf.nodes[buf.root].parent; n >= 0; n = buf.nodes[n].parent {
			if r := buf.nodes[n].ax.Role; embeddedApp(buf, n) && r != nil && (r.Value == "dialog" || r.Value == "alertdialog") {
				parent = n
				break
			}
			if buf.nodes[n].parent == -1 {
				parent = n
			}
		}
	}
	if parent >= 0 {
		st.docParent[st.docRoot] = buf.nodes[parent].ax.BackendNodeID
	} else {
		delete(st.docParent, st.docRoot)
	}
	return false
}

// cursorToFocus puts the reading cursor on the focused element, silently.
func cursorToFocus(a *announcer) {
	if a.last == nil || a.cdp == nil {
		return
	}
	buf, err := vbufFor(a)
	if err != nil {
		return
	}
	n, ok := buf.byBackend[nvdaNodeID(a.last)]
	if !ok {
		n, ok = buf.byBackend[a.last.NodeID]
	}
	if ok {
		if l, ok := buf.lineOf[n]; ok {
			setCursor(a.nvda, buf, l, segOffset(buf, l, n))
			a.nvda.stack = backendIDs(buf, buf.stackOf(n))
			a.nvda.caretByFocus = true
			a.nvda.focusMoves++
		}
	}
}

// tabOverride is browseMode's _tabOverride for Tab (Shift+Tab: back) in
// browse mode: unless NVDA's cursor last moved because focus did, or it is
// inside the focused element, focus goes to the next (previous) focusable
// element from the cursor instead of from the focus, and it reports true;
// that element already focused, the cursor moves to it and NVDA reads it as
// focus. It reports false for the key to reach the page as it is.
func tabOverride(a *announcer, buf *vbuf, back bool) (bool, error) {
	st := a.nvda
	if st.caretByFocus {
		return false, nil
	}
	s, ok := segAt(buf, st.line, st.offset)
	if !ok {
		return false, nil
	}
	// The cursor inside the focused element: the page's own tab order.
	if a.last != nil {
		if f, ok := buf.byBackend[a.last.NodeID]; ok && f != buf.root && (s.node == f || buf.isInside(s.node, f)) {
			return false, nil
		}
	}
	at := buf.orderOf[s.node]
	target := -1
	for _, i := range buf.order {
		if !isFocusable(buf, i) || buf.nodes[i].ax.BackendNodeID == 0 || i == buf.root {
			continue
		}
		o := buf.orderOf[i]
		if !back && o > at && (target < 0 || o < buf.orderOf[target]) {
			target = i
		}
		if back && o < at && (target < 0 || o > buf.orderOf[target]) {
			target = i
		}
	}
	if target < 0 {
		return false, nil
	}
	id := buf.nodes[target].ax.BackendNodeID
	if a.last != nil && a.last.NodeID == id {
		speakFocusNode(a, buf, target)
		st.caretByFocus = true
		return true, nil
	}
	var res struct {
		Object struct {
			ObjectID string `json:"objectId"`
		} `json:"object"`
	}
	if err := cdpSend(a.cdp, "DOM.resolveNode", map[string]any{"backendNodeId": id}, &res); err != nil {
		return false, err
	}
	var out map[string]any
	if err := cdpSend(a.cdp, "Runtime.callFunctionOn", map[string]any{
		"objectId": res.Object.ObjectID, "functionDeclaration": focusJS, "returnByValue": true,
	}, &out); err != nil {
		return false, err
	}
	processLocked(a) // its focus event speaks it, as any focus change
	return true, nil
}

// vbufFor builds the active tab's virtual buffer and fits the reading
// cursor into it: back to the top on another document, otherwise on the
// line it was on (a URL whose fragment alone changed is the same document).
// When the page removed the node the cursor's line started with, the
// cursor goes into the deepest of its old ancestors still there, at about
// the same place in it (correctedCursor), as NVDA's
// VBufStorage_buffer_t::replaceSubtrees corrects its selection.
func vbufFor(a *announcer) (*vbuf, error) {
	if a.cdp == nil {
		return nil, fmt.Errorf("session: no page to read")
	}
	st := a.nvda
	buf, err := buildVbufAt(a.cdp, settingsOf(a), st.appBrowse, contentLangsOf(a), browserSpellOn(a), nvdaImages(a))
	if err != nil {
		return nil, err
	}
	mathSpeechFor(a, buf)
	doc := 0
	if buf.root >= 0 {
		doc = buf.nodes[buf.root].ax.BackendNodeID
	}
	if url := a.page.URL(); url != st.url && sameDocument(st.url, url) {
		// Only its fragment changed (a same-page link, location.hash): the
		// same document, the cursor where it was (or where Chromium's
		// scroll to the fragment's target put it, see scrollanchor.go).
		st.url = url
	} else if url != st.url {
		rememberCaret(st)
		resetCursor(st)
		st.math = nil  // its math interaction ended with the document
		st.recog = nil // and a Result document: the new one has the focus
		st.url = url
		st.letterNavOff = false // another document: single letter navigation is on again
		st.docRoot, st.docCursors, st.docParent = doc, nil, nil
		st.innerDoc, st.innerDocsFocused, st.innerModes = 0, nil, nil
		st.leftInner = false
	} else if doc != st.docRoot {
		// Another browse mode document in the page (a dialog focus moved
		// into, or out of): each keeps its own cursor, as NVDA's tree
		// interceptors do.
		if st.docCursors == nil {
			st.docCursors = map[int]cursorState{}
		}
		st.docCursors[st.docRoot] = saveCursor(st)
		c, ok := st.docCursors[doc]
		if !ok {
			c = cursorState{url: st.url}
		}
		loadCursor(st, c)
		st.docRoot = doc
	}
	fitCursor(st, buf)
	if d := st.dialogCursorDoc; d != 0 {
		st.dialogCursorDoc = 0
		if d == st.docRoot && a.last != nil {
			dialogCursorTo(st, buf, a.last)
		}
	}
	clampCursor(st, buf)
	return buf, nil
}

// fitCursor puts the cursor of the same document back in its rebuilt
// buffer: on the line its anchor starts, or, when the page removed the
// anchor, in the deepest of its old ancestors still there
// (correctedCursor). With neither it stays on its line number.
func fitCursor(st *nvdaState, buf *vbuf) {
	if st.anchor != 0 {
		if n, ok := buf.byBackend[st.anchor]; ok {
			if l, ok := buf.lineOf[n]; ok {
				st.line = l
			}
			// A text over several lines (a <pre>'s, or wrapped): the line
			// that starts where the cursor's did in it.
			for l, ln := range buf.lines {
				if len(ln.segs) > 0 && ln.segs[0].node == n && ln.segs[0].at == st.anchorAt {
					st.line = l
					break
				}
			}
		} else if l, off, ok := correctedCursor(buf, st.path, st.offset); ok {
			setCursor(st, buf, l, off)
		}
	}
}

// clampCursor keeps the cursor inside buf, and takes its path in buf for
// the next rebuild.
func clampCursor(st *nvdaState, buf *vbuf) {
	st.line = max(0, min(st.line, len(buf.lines)-1))
	if len(buf.lines) > 0 {
		st.offset = max(0, min(st.offset, utf8.RuneCountInString(lineText(buf.lines[st.line]))-1))
	}
	st.path = cursorPath(buf, st.line, st.offset)
}

func setCursor(st *nvdaState, buf *vbuf, line, offset int) {
	st.line, st.offset, st.anchor, st.anchorAt = line, offset, 0, 0
	if line >= 0 && line < len(buf.lines) && len(buf.lines[line].segs) > 0 {
		st.anchor = buf.nodes[buf.lines[line].segs[0].node].ax.BackendNodeID
		st.anchorAt = buf.lines[line].segs[0].at
	}
	st.path = cursorPath(buf, line, offset)
}

// cursorAncestor is one of the nodes the browse mode cursor is in: its
// backendDOMNodeId, and where the cursor's line starts relative to the
// node's start in the buffer's text (flatText), so that the cursor's
// offset relative to it is lineAt plus the cursor's offset in its line
// (which moves without setCursor, by character).
type cursorAncestor struct {
	id, lineAt int
}

// cursorPath is the chain of nodes the cursor at line, offset is in, from
// the buffer's root to the node of its segment, outermost first, as the
// identifier list NVDA's replaceSubtrees records before an update (each
// control field from the one at the selection's start up to the root,
// with the selection's offset relative to it). Nodes with no DOM node are
// left out: nothing finds them again.
func cursorPath(buf *vbuf, line, offset int) []cursorAncestor {
	if line < 0 || line >= len(buf.lines) {
		return nil
	}
	s, ok := segAt(buf, line, max(offset, 0))
	if !ok {
		return nil
	}
	var chain []int
	want := map[int]bool{}
	for n := s.node; n >= 0; n = buf.nodes[n].parent {
		if buf.nodes[n].ax.BackendNodeID != 0 {
			chain = append(chain, n)
			want[n] = true
		}
		if n == buf.root {
			break
		}
	}
	_, starts := flatText(buf)
	spans := nodeSpans(buf, starts, want)
	path := make([]cursorAncestor, 0, len(chain))
	for i := len(chain) - 1; i >= 0; i-- {
		if sp, ok := spans[chain[i]]; ok {
			path = append(path, cursorAncestor{id: buf.nodes[chain[i]].ax.BackendNodeID, lineAt: starts[line] - sp[0]})
		}
	}
	return path
}

// nodeSpans is where each node of want starts and ends in the buffer's
// text (flatText, with its lines' starts): from its first segment with
// text to the end of its last. A node with no text in the buffer has none.
func nodeSpans(buf *vbuf, starts []int, want map[int]bool) map[int][2]int {
	spans := map[int][2]int{}
	for l, line := range buf.lines {
		off := 0
		for _, s := range line.segs {
			if s.text == "" {
				continue
			}
			n := utf8.RuneCountInString(s.text)
			from, to := starts[l]+off, starts[l]+off+n
			for m := s.node; m >= 0; m = buf.nodes[m].parent {
				if !want[m] {
					continue
				}
				sp, ok := spans[m]
				if !ok {
					sp[0] = from
				}
				sp[1] = to
				spans[m] = sp
			}
			off += n + 1
		}
	}
	return spans
}

// correctedCursor is where NVDA's replaceSubtrees puts the cursor whose
// path (cursorPath, taken in the buffer before the page changed, the
// cursor then offset characters into its line) no longer leads to its
// node: it walks path from the root inwards, keeping the deepest node that
// is still in buf with the node kept before it as its parent (the nearest
// with a DOM node; the first in the buffer's document), and puts the
// cursor at that node's start plus min(relative offset, max(length-1, 0)).
// ok is false when no node of path is left (the cursor then stays on its
// line).
func correctedCursor(buf *vbuf, path []cursorAncestor, offset int) (line, off int, ok bool) {
	if len(path) == 0 || len(buf.lines) == 0 {
		return 0, 0, false
	}
	want := map[int]bool{}
	for _, c := range path {
		if n, ok := buf.byBackend[c.id]; ok {
			want[n] = true
		}
	}
	_, starts := flatText(buf)
	spans := nodeSpans(buf, starts, want)
	kept, rel := -1, 0
	for _, c := range path {
		n, ok := buf.byBackend[c.id]
		if !ok {
			break
		}
		if kept < 0 {
			if buf.root >= 0 && !buf.isInside(n, buf.root) {
				break
			}
		} else {
			p := buf.nodes[n].parent
			for p >= 0 && buf.nodes[p].ax.BackendNodeID == 0 {
				p = buf.nodes[p].parent
			}
			if p != kept {
				break
			}
		}
		if _, ok := spans[n]; !ok {
			break // nothing of it is in the buffer to be on
		}
		kept, rel = n, c.lineAt+offset
	}
	if kept < 0 {
		return 0, 0, false
	}
	sp := spans[kept]
	pos := sp[0] + min(max(rel, 0), max(sp[1]-sp[0]-1, 0))
	line = lineAt(starts, pos)
	return line, pos - starts[line], true
}

// nvdaScrollToCaret scrolls the page to NVDA's browse mode cursor, as
// BrowseModeDocumentTreeInterceptor._set_selection does on a collapsed
// caret move for any reason but focus: the object at the cursor's start
// (info.NVDAObjectAtStart; here the nearest node at the cursor's line and
// offset with a DOM node), not the document's root, scrolled into view
// (scrollIntoView: IA2 scrollTo(IA2_SCROLL_TYPE_ANYWHERE), which Chromium
// runs as ScrollToNode(ScrollType::Anywhere), scrolling only when it isn't
// in view). Best effort, as NVDA only logs a failure; nothing is said
// (programmaticScrollMayFireEvent is False for Chrome), and what the page
// does in response is heard as any page change. It does nothing asleep,
// outside browse mode's document, or with a selection.
func nvdaScrollToCaret(a *announcer, buf *vbuf) {
	st := a.nvda
	if st == nil || a.cdp == nil || st.sel != nil || modeOf(st) == action.NVDAModeSleep || st.recog != nil {
		return
	}
	if st.line < 0 || st.line >= len(buf.lines) {
		return
	}
	s, ok := segAt(buf, st.line, max(st.offset, 0))
	if !ok {
		return
	}
	for n := s.node; n >= 0 && n != buf.root; n = buf.nodes[n].parent {
		id := buf.nodes[n].ax.BackendNodeID
		if id == 0 {
			continue
		}
		// A node with no box of its own (a text node Chromium can't scroll
		// to) leaves it to its parent.
		if cdpSend(a.cdp, "DOM.scrollIntoViewIfNeeded", map[string]any{"backendNodeId": id}, &map[string]any{}) == nil {
			return
		}
	}
}

func backendIDs(buf *vbuf, nodes []int) []int {
	out := make([]int, 0, len(nodes))
	for _, n := range nodes {
		if id := buf.nodes[n].ax.BackendNodeID; id != 0 {
			out = append(out, id)
		}
	}
	return out
}

func nodesOf(buf *vbuf, ids []int) []int {
	out := make([]int, 0, len(ids))
	for _, id := range ids {
		if n, ok := buf.byBackend[id]; ok {
			out = append(out, n)
		}
	}
	return out
}

// tr is NVDA's message id (one with no context) in the language a's NVDA
// speaks.
func tr(a *announcer, id string) string {
	return nvdalocale.T(localeOf(a), "", id)
}

// localeOf is the language a's NVDA speaks in, nil for its own English.
func localeOf(a *announcer) *nvdalocale.Locale {
	if a == nil || a.nvda == nil {
		return nil
	}
	return a.nvda.locale
}

// settingsOf is a's NVDA's settings, nil for NVDA's defaults. They carry
// the locale of NVDA's default language (speechLocale, which names a
// keyboard shortcut's keys) while it isn't NVDA's own, kept up to date here
// (buffers hold the pointer).
func settingsOf(a *announcer) *preset.NVDASettings {
	if a == nil || a.nvda == nil {
		return nil
	}
	s := &a.nvda.settings
	loc := speechLocale(a)
	set := loc != localeOf(a)
	if cur, ok := preset.NVDASpeechLocaleOf(s); ok != set || set && cur != loc {
		preset.SetNVDASpeechLocale(s, loc, set)
	}
	return s
}

// linesPerPage is how far Page Up / Page Down move in browse mode under a's
// NVDA's settings (virtualBuffers.linesPerPage, 25 by default).
func linesPerPage(a *announcer) int {
	return preset.NVDALinesPerPageOf(nvdaSettingsOf(a.nvda))
}

// nvdaSettingsOf is st's settings, NVDA's defaults for nil.
func nvdaSettingsOf(st *nvdaState) preset.NVDASettings {
	if st == nil {
		return preset.NVDADefaults()
	}
	return st.settings
}

// focusFrom is the containers of from that NVDA's getTextInfoSpeech still
// compares the text at to with, for a focus change or quick navigation
// (OutputReason.FOCUS / QUICKNAV): those from shares with to. So NVDA says
// nothing for the ones the cursor left ("hearing 'out of list', etc. isn't
// useful when tabbing or using quick navigation"), and still announces the
// ones entered.
func focusFrom(from, to []int) []int {
	k := 0
	for k < len(from) && k < len(to) && from[k] == to[k] {
		k++
	}
	return from[:k]
}

// transition is what NVDA says (in loc) as the cursor moves from inside the
// containers from to inside the containers to: "out of …" for each one left,
// innermost first, then each one entered. A table cell entered says only
// what changed since the cell cs had NVDA speak last, and cs moves on to it;
// a table entered makes NVDA forget the last table. cs may be nil. A focus
// change or quick navigation passes focusFrom(from, to) as from, so as to
// say no "out of …".
func transition(loc *nvdalocale.Locale, buf *vbuf, from, to []int, reason preset.BrowseReason, cs *preset.NVDATableCellState) []string {
	if cs == nil {
		cs = &preset.NVDATableCellState{}
	}
	k := 0
	for k < len(from) && k < len(to) && from[k] == to[k] {
		k++
	}
	var out []string
	for i := len(from) - 1; i >= k; i-- {
		out = append(out, preset.NVDABrowseExit(loc, buf.settings, buf.nodes[from[i]].field)...)
	}
	inClickable := false
	for _, n := range to[k:] {
		f := buf.nodes[n].field
		out = append(out, clickableSpeech(loc, buf, n, &inClickable)...)
		if buf.nodes[n].encloses {
			// A single-line field around the text (a heading holding a
			// button): its role and level before its content by line; on
			// focus and quick navigation, content first, after it
			// (enclosingEnd).
			if reason != preset.BrowseQuickNav {
				out = append(out, preset.NVDABrowseEnter(loc, buf.settings, enclosingField(f), reason)...)
			}
			continue
		}
		if reason == preset.BrowseQuickNav && contentFirstContainer(buf, n) {
			continue // said after its content (enclosingEnd)
		}
		if buf.nodes[n].cat == preset.BrowseCell {
			var said []string
			said, *cs = preset.NVDABrowseCell(loc, buf.settings, f, *cs)
			out = append(out, said...)
			continue
		}
		if buf.nodes[n].cat == preset.BrowseContainer && slices.Contains(tableRoles, f.Role) {
			*cs = preset.NVDAEnterTable(*cs)
		}
		out = append(out, preset.NVDABrowseEnter(loc, buf.settings, f, reason)...)
	}
	return out
}

// clickableSpeech is "clickable" (in loc) as the cursor enters node n,
// when n is clickable (Chromium's click action) and no clickable entered
// with it is around it (*inClickable, set here; text between resets it):
// said only for an element that is otherwise layout, and with
// reportClickable on. A clickable field that isn't layout (a heading)
// still keeps the clickables inside it quiet (speech's inClickable).
func clickableSpeech(loc *nvdalocale.Locale, buf *vbuf, n int, inClickable *bool) []string {
	if *inClickable || !buf.nodes[n].field.Clickable {
		return nil
	}
	*inClickable = true
	set := preset.NVDADefaults()
	if buf.settings != nil {
		set = *buf.settings
	}
	if !set.ReportClickable || buf.nodes[n].cat != preset.BrowseLayout {
		return nil
	}
	return []string{nvdalocale.T(loc, "", "clickable")}
}

// enclosingWithin is what NVDA says (in loc) by line or in say all
// (BrowseCaret) for the single-line fields around the text (vbufNode.encloses)
// that the cursor was already in, those that from and to share, outermost
// first: getControlFieldSpeech's start_inControlFieldStack, which speaks a
// single-line field again (speakWithinForLine) when its content doesn't
// come first. Nothing for any other reason.
func enclosingWithin(loc *nvdalocale.Locale, buf *vbuf, from, to []int, reason preset.BrowseReason) []string {
	if reason != preset.BrowseCaret {
		return nil
	}
	var out []string
	for k := 0; k < len(from) && k < len(to) && from[k] == to[k]; k++ {
		if buf.nodes[to[k]].encloses {
			out = append(out, preset.NVDABrowseEnter(loc, buf.settings, enclosingField(buf.nodes[to[k]].field), reason)...)
		}
	}
	return out
}

// enclosingEnd is what NVDA says (in loc) on a focus change or quick
// navigation after the text read, for the single-line fields around it
// (vbufNode.encloses) in the containers stack, innermost first: their
// content is spoken first (speech's _shouldSpeakContentFirst), their role
// and level at their end (end_inControlFieldStack), so a button in a
// heading reads "Rename, button, heading, level 1". An article
// (contentFirstContainer) is said there too. Nothing for any other
// reason.
func enclosingEnd(loc *nvdalocale.Locale, buf *vbuf, stack []int, reason preset.BrowseReason) []string {
	if reason != preset.BrowseQuickNav {
		return nil
	}
	var out []string
	for i := len(stack) - 1; i >= 0; i-- {
		if n := stack[i]; buf.nodes[n].encloses {
			out = append(out, preset.NVDABrowseEnter(loc, buf.settings, enclosingField(buf.nodes[n].field), reason)...)
		} else if contentFirstContainer(buf, n) {
			out = append(out, preset.NVDABrowseEnter(loc, buf.settings, buf.nodes[n].field, reason)...)
		}
	}
	return out
}

// contentFirstContainer reports whether node n is a container NVDA speaks
// after its content on a focus change or quick navigation: an article
// (speech.py _shouldSpeakContentFirst: "the category is not a container,
// unless it's an article (#11103)"), which is then said at its end
// (end_inControlFieldStack, see enclosingEnd), its content (the target)
// first: "Quick Nav Target  heading  level 1  article  A bunch of text."
// (NVDA's test_quickNavTargetReporting). Not an editable one.
func contentFirstContainer(buf *vbuf, n int) bool {
	f := buf.nodes[n].field
	return buf.nodes[n].cat == preset.BrowseContainer && preset.NVDABrowseRole(f) == "ARTICLE" && !f.Editable
}

// segStack is the containers segment s is in: its node's, and the node
// itself for an empty table cell's space, which is the cell's own, and for a
// table's summary, which is the table's.
func segStack(buf *vbuf, s vbufSeg) []int {
	stack := buf.stackOf(s.node)
	if buf.nodes[s.node].cat == preset.BrowseCell || s.summary {
		stack = append(stack, s.node)
	}
	return stack
}

// speakSegs is what NVDA says (in loc) reading segs from inside the
// containers from, and the containers it ends up in; cs is the table cell
// NVDA spoke last (see transition).
func speakSegs(loc *nvdalocale.Locale, buf *vbuf, segs []vbufSeg, from []int, reason preset.BrowseReason, cs *preset.NVDATableCellState) ([]string, []int) {
	return speakSegsMarks(loc, buf, segs, from, reason, cs, nil)
}

// cutField is node i's field with its content cut to s's text (a link's
// name too when it is the same text).
func cutField(buf *vbuf, s vbufSeg) preset.BrowseField {
	f := buf.nodes[s.node].field
	if s.cut {
		if f.Name == f.Content || f.Content == "" {
			f.Name = s.text
		}
		f.Content, f.ContentParts = s.text, nil
	}
	return f
}

// speakSegsMarks is speakSegs with the text's format compared with where
// NVDA's speech last ended (fc, moved on to where this ends; see
// textmarks.go): a run of text formatted otherwise says so first
// ("spelling error", "marked", "bold"). With fc nil, formats aren't read.
// With reason BrowseQuickNav (a focus change or quick navigation), the
// containers of from that the text isn't in are left silently (see
// focusFrom); those the text itself leaves still say "out of …".
func speakSegsMarks(loc *nvdalocale.Locale, buf *vbuf, segs []vbufSeg, from []int, reason preset.BrowseReason, cs *preset.NVDATableCellState, fc *formatCache) ([]string, []int) {
	stack := from
	var out []string
	// With fc, the text's language too (see language.go): a change marked
	// before its text, fields said in NVDA's own language.
	lang := ""
	fields := func(items []string) {
		if len(items) > 0 && lang != "" {
			out = append(out, langItem(""))
			lang = ""
		}
		out = append(out, items...)
	}
	// move says what changes as the text goes into the containers to.
	moved := false
	move := func(to []int) {
		if !moved && reason == preset.BrowseQuickNav {
			stack = focusFrom(stack, to)
		}
		if !moved {
			fields(enclosingWithin(loc, buf, stack, to, reason))
		}
		moved = true
		fields(transition(loc, buf, stack, to, reason, cs))
		stack = to
	}
	// Text that is all whitespace (an empty table cell's space) is
	// "blank", when nothing else on the way is read.
	blank := len(segs) > 0
	for _, s := range segs {
		if s.field || buf.nodes[s.node].internal == "ListMarker" || strings.TrimSpace(s.text) != "" {
			blank = false
		} else if s.text != "" {
			move(segStack(buf, s))
			continue
		}
		move(segStack(buf, s))
		switch {
		case s.field && fc != nil:
			fields(fieldLang(buf, s.node, preset.NVDABrowseEnter(loc, buf.settings, cutField(buf, s), reason)))
			out = append(out, buf.math(s.node)...)
		case s.field:
			fields(preset.NVDABrowseEnter(loc, buf.settings, cutField(buf, s), reason))
			out = append(out, buf.math(s.node)...) // MathCAT's speech after the math field's own
		case buf.nodes[s.node].internal == "ListMarker":
			fields([]string{symbolName(loc, buf.settings, s.text)})
		case s.text != "" && fc != nil:
			// Each run of text under other markers is a format field of its
			// own, so its text is a speech item of its own.
			texts, formats := formatPieces(buf, s)
			for i, t := range texts {
				fields(formatSpeech(loc, buf, fc, formats[i], false))
				if t = strings.TrimSpace(t); t != "" {
					if l := buf.nodes[s.node].lang; l != lang {
						out = append(out, langItem(l))
						lang = l
					}
					out = append(out, t)
				}
			}
		case s.text != "":
			out = append(out, s.text)
		}
	}
	// On focus and quick navigation, a single-line field around the text
	// says what it is at its end.
	if moved {
		fields(enclosingEnd(loc, buf, stack, reason))
	}
	if lang != "" {
		out = append(out, langItem(""))
	}
	if blank {
		out = append(out, nvdalocale.T(loc, "", "blank"))
	}
	return out, stack
}

// sayAll reads from the cursor on, moving the cursor along, as NVDA's say
// all does, to the end of the document, and returns how many reading
// chunks it read. A reading chunk is a sentence (sayAllReadingUnit's
// default): OffsetsTextInfo's, over the paragraph (the buffer's line
// without its length limit, so across wrapped lines), the first from the
// cursor on. NVDA reads on until a key stops it; a key in the same batch
// marks what it hadn't got to as cut off (see interrupt.go). fromScript is
// NVDA's startedFromScript: set for NVDA+Down arrow, unset for a page load.
// When the speech mode drops say all's speech (sayAllDropped), the cursor
// stays where it is and nothing is read: it returns 0 (see stallSayAll).
func sayAll(a *announcer, buf *vbuf, fromScript bool) int {
	st := a.nvda
	st.sayAllMark = &sayAllMark{said: len(a.said), line: st.line, offset: st.offset, anchor: st.anchor, stack: slices.Clone(st.stack), path: st.path}
	st.sayAllScript, st.sayAllWaiting = fromScript, sayAllNotWaiting
	defer sayAllProfile(st)() // its profile while it reads (see profiles.go): its synthesizer may be No speech
	if sayAllDropped(st, fromScript) {
		stallSayAll(a, sayAllDocWaiting)
		return 0
	}
	if fromScript {
		// Spoken in on-demand mode too (speech.speak), a skim reading
		// resume's included.
		was := st.onDemand
		st.onDemand = true
		defer func() { st.onDemand = was }()
	}
	n := 0
	// Say all reads by reading chunk, not by line: no indentation.
	st.sayingAll = true
	defer func() { st.sayingAll = false }()
	st.sayAllChunks = nil
	for _, c := range readingChunks(buf, st.line, max(st.offset, 0), len(buf.lines)-1) {
		st.sayAllChunks = append(st.sayAllChunks, len(a.said))
		sayRange(a, buf, c.l0, c.o0, c.l1, c.o1, true)
		n++
	}
	return n
}

// speakLine moves the cursor to line l and reads it, as moving by line and
// say all do.
func speakLine(a *announcer, buf *vbuf, l int) {
	st := a.nvda
	st.wordEnd = nil // the line read is what NVDA's cache has now
	items, stack := speakSegsMarks(localeOf(a), buf, buf.lines[l].segs, nodesOf(buf, st.stack), preset.BrowseCaret, &st.cell, &st.format)
	if !st.sayingAll {
		// Its indentation first, where the page keeps white space (see
		// indentation.go).
		items = append(indentationSpeech(a, buf.lines[l].indent, strings.TrimSpace(lineText(buf.lines[l])) == "", &st.browseIndent), items...)
	}
	sayNVDA(a, items...)
	nvdaBrailleLine(a, buf, l, 0, false) // NVDA's braille display, when on (nvdabraille.go)
	st.stack = backendIDs(buf, stack)
	setCursor(st, buf, l, 0)
}

// speakNode moves the cursor to node n and reads it, as a quick navigation
// key does (and a focus change in browse mode, for what speakFocusNode
// doesn't read whole): a single-line field whole,
// content first, then the single-line fields around it (enclosingEnd); a
// container (or a named tab panel: announcedOnFocus) announced, then the
// rest of its first line; a single-line field whose children are laid out
// (vbufNode.encloses), its first line, then what it is.
func speakNode(a *announcer, buf *vbuf, n int) {
	st := a.nvda
	from := nodesOf(buf, st.stack)
	l := buf.lineOf[n]
	to := buf.stackOf(n)
	var items []string
	switch cat := buf.nodes[n].cat; {
	case readsWhole(buf, n):
		items = append(transition(localeOf(a), buf, focusFrom(from, to), to, preset.BrowseQuickNav, &st.cell),
			fieldLang(buf, n, preset.NVDABrowseEnter(localeOf(a), buf.settings, buf.nodes[n].field, preset.BrowseQuickNav))...)
		items = append(items, buf.math(n)...)
		// Then the single-line fields around it (a heading holding this
		// button): "heading", "level 1".
		items = append(items, enclosingEnd(localeOf(a), buf, to, preset.BrowseQuickNav)...)
	default:
		// A single-line field whose children are laid out (encloses) is read
		// as its content, then what it is (enclosingEnd).
		if cat == preset.BrowseContainer || cat == preset.BrowseMarker || cat == preset.BrowseCell || announcedOnFocus(buf, n) || buf.nodes[n].encloses {
			to = append(to, n)
		}
		items = transition(localeOf(a), buf, focusFrom(from, to), to, preset.BrowseQuickNav, &st.cell)
		var rest []string
		rest, to = speakSegsMarks(localeOf(a), buf, segsIn(buf, l, n), to, preset.BrowseQuickNav, &st.cell, &st.format)
		items = append(items, rest...)
	}
	sayNVDA(a, items...)
	nvdaBrailleLine(a, buf, l, segOffset(buf, l, n), false) // NVDA's braille display, when on (nvdabraille.go)
	st.stack = backendIDs(buf, to)
	setCursor(st, buf, l, segOffset(buf, l, n))
}

// speakFocusNode reads node n as a focus change in browse mode does
// (event_gainFocus, and Tab onto the focus itself: _tabOverride): NVDA
// speaks a text range over the whole focused object (speakTextInfo over
// makeTextInfo(obj)), so a container spanning several lines (a skip link's
// target region) is read to its end, the fields inside it along the way, as
// speakNodeWhole reads it, the cursor put at its start. What speakNode
// reads as one piece (a single-line field, a childless or embedded marker,
// collapsed math), a node on one line, and the document's root (a dialog's
// own document focused), are read as speakNode reads them.
func speakFocusNode(a *announcer, buf *vbuf, n int) {
	if n == buf.root || readsWhole(buf, n) {
		speakNode(a, buf, n)
		return
	}
	if start, whole := speakNodeWhole(a, buf, n); whole {
		nvdaBrailleLine(a, buf, start.line, start.offset, false) // NVDA's braille display, when on (nvdabraille.go)
	}
}

// readsWhole reports whether speakNode reads node n in one piece: a
// single-line field whose children are not laid out, a childless or embedded
// marker, collapsed math.
func readsWhole(buf *vbuf, n int) bool {
	nd := buf.nodes[n]
	return (nd.cat == preset.BrowseSingleLine && !nd.encloses) || (nd.cat == preset.BrowseMarker && (len(nd.children) == 0 || embeddedApp(buf, n) || collapsedMath(buf, n)))
}

// segsIn is line l's segments inside node n.
func segsIn(buf *vbuf, l, n int) []vbufSeg {
	var out []vbufSeg
	for _, s := range buf.lines[l].segs {
		if buf.isInside(s.node, n) {
			out = append(out, s)
		}
	}
	return out
}

func (b *vbuf) isInside(i, ancestor int) bool {
	for ; i >= 0; i = b.nodes[i].parent {
		if i == ancestor {
			return true
		}
	}
	return false
}

// segOffset is the character offset in line l of the first segment inside
// node n (0 when there is none).
func segOffset(buf *vbuf, l, n int) int {
	off := 0
	for _, s := range buf.lines[l].segs {
		if buf.isInside(s.node, n) {
			return off
		}
		if s.text != "" {
			off += utf8.RuneCountInString(s.text) + 1
		}
	}
	return 0
}

// segAt is the segment of line l at character offset off.
func segAt(buf *vbuf, l, off int) (vbufSeg, bool) {
	segs := buf.lines[l].segs
	if len(segs) == 0 {
		return vbufSeg{}, false
	}
	pos := 0
	for _, s := range segs {
		n := utf8.RuneCountInString(s.text)
		if off < pos+n+1 {
			return s, true
		}
		pos += n + 1
	}
	return segs[len(segs)-1], true
}

// nvdaKey handles key as the simulated NVDA would, and reports whether it
// did (the key then doesn't reach the page) and what to report back. Any
// mode: NVDA+Space toggles browse and focus mode; Escape leaves focus mode
// NVDA entered by itself. In browse mode: the arrow keys, Home / End,
// Page Up / Page Down and Control+Home / End move the reading cursor; Enter
// and Space activate what is under it; the quick navigation letters (H, 1–9,
// K, F, L, I, B, E, R, C, X, G, D, T, S, Q; with Shift, backwards) jump;
// NVDA+Down arrow reads to the end (say all); any other character key is
// kept from the page. NVDA's modifier is written NVDA+, or as the key it
// is, as NVDASettings' NVDAModifierKeys make them: Insert+ (InsertNVDAKey,
// on by default), Numpad0+ with Num Lock off (NumpadInsertNVDAKey, on by
// default) and CapsLock+ (CapsLockNVDAKey); perform splits a key written
// with one that isn't into that key's press and the key. Caps Lock, Num
// Lock and Scroll Lock toggle, NVDA saying their new state, and the numpad
// with Num Lock on types (see togglekeys.go). Without the screen readers,
// nothing is handled but the toggle keys' state.
func nvdaKey(b *Browser, key string) (bool, *string, error) {
	a := b.announcer
	if a == nil {
		if st := b.nvda; modeOf(st) == action.NVDAModeOneKeyPass {
			passThroughDone(st)
		}
		if k := parseKey(key); toggleKeys[k.base] {
			flipToggle(&nvdaOf(b).keys, k.base) // the keyboard's, with no NVDA to hear it
		}
		return false, nil, nil
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.nvda == nil {
		a.nvda = nvdaOf(b)
	}
	processLocked(a)
	st := a.nvda
	// The NVDA key latched by Sticky Keys was added to the key pressed
	// (stickyKeysPress): VoiceOver hears the key without it.
	stickyAdded := st.stickyAdded
	st.stickyAdded = false
	pressed := parseKey(key)
	if !st.touchKey {
		pressed = numLockKey(st, pressed) // a touch gesture's script has no numpad key
	}
	// The NVDA key alone with Caps Lock the only one is Caps Lock
	// (nvdaKeyAlone).
	if pressed.base == "NVDA" && nvdaKeyAlone(st) == "CapsLock" {
		pressed.base = "CapsLock"
	}
	toggle := toggleKeys[pressed.base]
	// NVDA has exited: no keyboard hook, so every key reaches the page as
	// pressed, the lock keys toggling as they do without NVDA (see
	// nvdaexit.go). VoiceOver hears the key as it does with NVDA running.
	if nvdaExited(st) {
		voModifierKey(a, pressed)
		if toggle {
			voToggleKey(a, pressed.base, flipToggle(&st.keys, pressed.base))
		}
		msg := "NVDA isn't running (it exited): the key reached the page as pressed."
		return false, &msg, nil
	}
	// The same key as just before, with no other action between, within one
	// batch of actions, is a repeated press (NVDA+F10 twice, NVDA+T three
	// times): presses in one batch are ActionDelay apart, within NVDA's
	// multiPressTimeout, while the agent's turns are seconds apart, so
	// Perform forgets the last key when a batch starts (resetRepeats).
	// NVDA alone and the key it is (nvdaKeyAlone: Insert by default) are the
	// same key.
	id := gestureID(pressed)
	if pressed.base == "NVDA" {
		insert := pressed
		insert.base = nvdaKeyAlone(st)
		id = gestureID(insert)
	}
	if id == st.lastKey {
		st.repeats++
	} else {
		st.repeats = 0
	}
	st.lastKey = id
	repeats := st.repeats
	mode := modeOf(st)
	// The NVDA key pressed again (Insert, Caps Lock when it is one), alone,
	// with no key between, within multiPressTimeout of its release: NVDA
	// passes it through as an ordinary key (keyboardHandler's
	// _processKeyDownEvent: bypassNVDAModifier, lastNVDAModifierReleaseTime).
	// The press it passes is no NVDA modifier, so the next one is again
	// (_handleNVDAModifierKey clears lastNVDAModifier): kept, passed, kept,
	// passed. Input help and the Input Gestures dialog's capture still see
	// the passed press, as a key of its own ("caps lock", "insert"): NVDA
	// decides (isNVDAModifierKey = False) before executeGesture runs them.
	nvdaModifier := nvdaModifierKey(st, pressed)
	// With Windows Sticky Keys on, no press is passed through: the NVDA key
	// latches, locks and is released instead (stickykeys.go).
	bypass := nvdaModifier && pressed.plain() && repeats%2 == 1 && mode != action.NVDAModeOneKeyPass && !stickyKeysOn(st)
	capturing := gesturesCapturing(st) && a.cdp != nil
	skim := st.sayAllCut // the key came during say all
	if bypass || !loneModifier(st, pressed) {
		st.sayAllCut = false // a modifier leaves it to the next key
	}
	// Caps Lock as an NVDA key: on its own, a modifier NVDA keeps, which
	// does nothing, unless NVDA passes it through (NVDA+F2, below) or it is
	// the second of a double press (bypass).
	if pressed.base == "CapsLock" && nvdaSettingsOf(st).CapsLockNVDAKey && mode != action.NVDAModeOneKeyPass && !bypass {
		// In input help NVDA still names it, "NVDA" (executeGesture runs
		// input help before it checks for a modifier).
		if mode == action.NVDAModeInputHelp {
			var msg string
			nvdaAlone := pressed // keeps its modifiers: shift+NVDA
			nvdaAlone.base = "NVDA"
			onDemand(st, func() { msg = inputHelpKey(a, st, nvdaAlone, nvdaAlone, false, false) })
			return true, &msg, nil
		}
		if capturing {
			msg := gestureCaptured(a, pressed, false)
			return true, &msg, nil
		}
		msg := "Caps Lock is one of NVDA's modifier keys (NVDASettings.CapsLockNVDAKey): pressed alone it did nothing, and it didn't toggle Caps Lock. Pressed again right after, with no other key between, NVDA passes it through: it toggles Caps Lock."
		if stickyKeysOn(st) && st.stickyNVDA != "" {
			msg = "Caps Lock is one of NVDA's modifier keys (NVDASettings.CapsLockNVDAKey). " + stickyLatchedReport(nvdaSettingsOf(st), st.stickyNVDA)
		}
		return true, &msg, nil
	}
	// The second Caps Lock of a double press toggles Caps Lock and reaches
	// the page, NVDA saying its new state (reportExtra), but asleep
	// (executeGesture raises NoInputGestureAction first). VoiceOver's Caps
	// Lock announcement (voToggleKey) is left out: the press is NVDA's.
	if bypass && pressed.base == "CapsLock" && mode != action.NVDAModeInputHelp && !capturing {
		on := flipToggle(&st.keys, pressed.base)
		if mode != action.NVDAModeSleep {
			reportToggleKey(a, pressed.base, on)
		}
		return false, nil, nil
	}
	// In the laptop layout a laptop key is read as its desktop key, and a
	// desktop-only key does nothing (see laptop.go).
	k, unbound := layoutKey(st.layout, pressed)
	handled := func(msg string) (bool, *string, error) { return true, &msg, nil }

	// One-key pass-through: this key goes straight to the page (false: not
	// handled), then NVDA is back in the mode it was in.
	if mode == action.NVDAModeOneKeyPass {
		if toggle {
			flipToggle(&st.keys, pressed.base) // passed through, NVDA reporting nothing
		}
		passThroughDone(st)
		msg := fmt.Sprintf("NVDA passed this key straight through to the page; it is back in %q mode.", modeOf(st))
		return false, &msg, nil
	}
	// An Insert key that is the NVDA key, NVDA keeps, with or without other
	// modifiers: it has no script, so keyboardHandler traps it
	// (_executeKeyDownGesture), asleep too. Pressed again alone (bypass), it
	// is an ordinary key that reaches the page; asleep, as every key does.
	if nvdaModifier && pressed.base != "CapsLock" && mode != action.NVDAModeInputHelp && !capturing {
		name := "Insert"
		if pressed.base == "Numpad0" || pressed.base == "NVDA" && nvdaKeyAlone(st) == "Numpad0" {
			name = "The numpad's Insert (Numpad0 with Num Lock off)"
		}
		if !bypass && stickyKeysOn(st) && st.stickyNVDA != "" {
			return handled(name + " is NVDA's modifier key. " + stickyLatchedReport(nvdaSettingsOf(st), st.stickyNVDA))
		}
		if !bypass {
			return handled(name + " is NVDA's modifier key: pressed alone it did nothing, and it didn't reach the page. Pressed again right after, with no other key between, NVDA passes it through to the page.")
		}
		if mode != action.NVDAModeSleep {
			if name != "Insert" {
				name = "the numpad's Insert"
			}
			msg := "NVDA passed " + name + " through to the page: the NVDA key pressed twice is an ordinary key."
			return false, &msg, nil
		}
	}
	// Sleep mode: every key reaches the page, except NVDA+Shift+S
	// (NVDA+Shift+Z in the laptop layout), which wakes NVDA (and puts it to
	// sleep from any other mode).
	if mode == action.NVDAModeSleep {
		if isSleepKey(k) {
			leaveSleep(a, st)
			return handled(fmt.Sprintf("NVDA woke up, back in %q mode.", modeOf(st)))
		}
		if toggle {
			flipToggle(&st.keys, pressed.base) // asleep, NVDA reports nothing
		}
		return false, nil, nil
	}
	// NVDA's Input Gestures dialog waiting for a gesture takes the next key
	// before any of NVDA's commands, input help's and the sleep key's too
	// (inputCore's captureFunc; see gesturesdialog.go).
	if capturing {
		return handled(gestureCaptured(a, pressed, bypass))
	}
	if isSleepKey(k) && mode != action.NVDAModeInputHelp {
		if !modeAllowed(st, action.NVDAModeSleep) {
			return handled("NVDA's sleep mode isn't available: nothing happened, and the key didn't reach the page.")
		}
		enterSleep(a, st)
		return handled("NVDA went to sleep: it ignores the page and every key reaches the page, until the same key wakes it.")
	}
	// A key Gestures binds to one of NVDA's default-bound commands is read
	// as the command's default key from here on, and a default key mapped
	// to "None" runs nothing (see boundscripts.go). orig is the key as
	// pressed, which input help and Speak command keys name.
	orig := pressed
	remapped, removed := false, false
	if !st.touchKey && !bypass {
		helpMode := mode
		if mode == action.NVDAModeInputHelp {
			helpMode = st.before
		}
		target, r := boundRemap(a, st, pressed, k, helpMode)
		switch r {
		case remapScript:
			remapped = true
			pressed, k, unbound = target, target, false
		case remapUnbound:
			removed = true
		}
	}
	// Input help: every key says what it would do instead of doing it, but
	// Num Lock, which bypasses it (_get_bypassInputHelp): it toggles, and
	// NVDA says so.
	if mode == action.NVDAModeInputHelp && pressed.base != "NumLock" {
		// A globalCommands script marked bypassInputHelp the user bound the
		// key to (the braille keyboard's modifier toggles) runs instead.
		if script, ok := boundGlobalScript(st, pressed); ok && !remapped && preset.NVDAGlobalScriptBypassesInputHelp(script) &&
			globalScriptRuns(a, st, pressed, k, st.before) {
			result, err := runGlobalScript(a, st, script, st.before, repeats)
			if err != nil {
				return true, nil, err
			}
			return handled(result)
		}
		var msg string
		onDemand(st, func() { msg = inputHelpKey(a, st, orig, k, unbound || removed, bypass) })
		return handled(msg)
	}
	// Speak command keys (NVDA+4): a command key's name, before it does
	// anything.
	if !st.touchKey {
		speakCommandKey(a, orig)
	}
	// VoiceOver names a lone modifier key, with "Announce when a modifier
	// key is pressed" on (vokeyannounce.go).
	voHeard := orig
	if stickyAdded {
		voHeard.nvda = false // the key as pressed, not NVDA's latched gesture
	}
	voModifierKey(a, voHeard)
	// A toggle key toggles and reaches the page; NVDA says its new state
	// (reportExtra), in any mode, its own dialogs open or not, and
	// VoiceOver Caps Lock's (vokeyannounce.go).
	if toggle {
		on := flipToggle(&st.keys, pressed.base)
		reportToggleKey(a, pressed.base, on)
		voToggleKey(a, pressed.base, on)
		return false, nil, nil
	}
	// A default key Gestures maps to "None": no script (see boundscripts.go).
	if removed {
		return unboundDefaultKey(a, st, pressed, mode)
	}
	// documentBase's toggleIncludeLayoutTables or browseMode's
	// activateLongDesc, bound in Gestures: the browse mode document asks its
	// user bindings first.
	if script, ok := boundKeylessScript(a, st, pressed, mode); ok && !remapped && !st.touchKey {
		return handled(runKeylessScript(a, st, script, "key"))
	}
	if unbound {
		// A user binding written as kb: works in every layout (a key
		// press's identifiers include the plain kb: one), so a desktop-only
		// key the user bound to a global script still runs it.
		if script, ok := boundGlobalScript(st, pressed); ok && globalScriptRuns(a, st, pressed, pressed, mode) {
			result, err := runGlobalScript(a, st, script, mode, repeats)
			if err != nil {
				return true, nil, err
			}
			return handled(result)
		}
		if k.nvda {
			return unboundNVDAKey()
		}
		return false, nil, nil // a desktop-only key, unbound in the laptop layout
	}
	// NVDA+B (speakForeground), a global command: say all over the
	// foreground window's objects, in every mode and in NVDA's own windows,
	// which read their own (see foreground.go). A user binding of the key
	// goes the normal way.
	if _, bound := boundScript(st, pressed); (remapped || !bound) && gestureID(k) == gestureID(parseKey("NVDA+b")) && a.cdp != nil {
		msg, err := speakForegroundKey(a, st)
		if err != nil {
			return true, nil, err
		}
		return handled(msg)
	}
	// NVDA's math interaction has its keys while it is on (see math.go);
	// its other keys find no browse mode document around NVDA's focus, its
	// math object, so they go on as in focus mode.
	if st.math != nil && a.cdp == nil {
		st.math = nil
	}
	if st.math != nil {
		ok, msg, err := mathKey(a, st, k)
		if err != nil {
			return true, nil, err
		}
		if ok {
			return handled(msg)
		}
		if mode == action.NVDAModeBrowse {
			st.mode, mode = action.NVDAModeFocus, action.NVDAModeFocus
			defer func() {
				// Back to browse mode, the document's, also as the mode a
				// key took NVDA from (input help, sleep, one key pass).
				switch {
				case st.mode == action.NVDAModeFocus:
					st.mode = action.NVDAModeBrowse
				case st.mode != action.NVDAModeBrowse && st.before == action.NVDAModeFocus:
					st.before = action.NVDAModeBrowse
				}
			}()
		}
	}
	// The review cursor and object navigation, global commands, in NVDA's
	// own windows and Chrome's UI as on the page (see winreview.go). A click
	// that pressed a control (NVDA+NumpadEnter) leaves the window its key.
	if msg, press, ok, err := windowNVDAKey(a, st, k, repeats); err != nil {
		return true, nil, err
	} else if ok && press == "" {
		return handled(msg)
	} else if ok {
		k, pressed = parseKey(press), parseKey(press)
	}
	// NVDA's menu (NVDA+N), its Exit dialog (NVDA+Q) and its "Factory
	// Defaults Restored" message box have the keys while one is open, over
	// NVDA's other windows, but for the global commands that don't look at
	// the page; NVDA+N and NVDA+Q work from those windows too (see
	// nvdamenu.go).
	// NVDA+Control+S's script is blocked while one of NVDA's modal message
	// boxes waits (blockAction.when(MODAL_DIALOG_OPEN)), the box keeping
	// its focus (see synthdialog.go).
	if gestureID(k) == gestureID(parseKey("NVDA+control+s")) && a.cdp != nil && modalBoxOpen(st) {
		messageNVDA(a, tr(a, modalBlocked))
		return handled("NVDA did nothing: one of its message boxes waits for an answer first (Enter or Escape closes it). The key didn't reach the page.")
	}
	if msg, ok, err := nvdaGuiKey(a, k); err != nil {
		return true, nil, err
	} else if ok {
		return handled(msg)
	}
	// NVDA's Elements List has the keys while it is open, but for NVDA's
	// global commands that don't look at the page, which work there as
	// anywhere: it is an ordinary window of NVDA's, where its report
	// commands answer at the focused control (see nvdawindow.go).
	if st.dialog != nil && a.cdp == nil {
		st.dialog = nil
		return handled("NVDA's Elements List closed: there is no page.")
	}
	if st.dialog != nil && !windowGlobal(k) {
		buf, err := vbufFor(a)
		if err != nil {
			return true, nil, err
		}
		return handled(elementsListKey(a, buf, k))
	}
	// So does its settings dialog (see settingspanel.go).
	if st.settingsPanel != nil && a.cdp == nil {
		st.settingsPanel = nil
		return handled("NVDA's settings dialog closed without applying: there is no page.")
	}
	if st.settingsPanel != nil && !windowGlobal(k) {
		buf, err := vbufFor(a)
		if err != nil {
			return true, nil, err
		}
		return handled(settingsPanelKeyPressed(a, buf, k))
	}
	// So do its Find dialog and "0 matches" message box (see find.go).
	if (st.find != nil || st.notFound != "") && a.cdp == nil {
		st.find, st.notFound = nil, ""
		return handled("NVDA's Find dialog closed: there is no page.")
	}
	if (st.find != nil || st.notFound != "") && !windowGlobal(k) {
		buf, err := vbufFor(a)
		if err != nil {
			return true, nil, err
		}
		if st.notFound != "" {
			return handled(notFoundKey(a, buf, k))
		}
		return handled(findKey(a, buf, k))
	}
	// And its browseable message windows (see browseable.go), but for the
	// global commands that don't look at the page, which work there as
	// anywhere.
	if st.message != nil && !windowGlobal(k) {
		if a.cdp == nil {
			st.message = nil
			return handled("NVDA's message window closed: there is no page.")
		}
		buf, err := vbufFor(a)
		if err != nil {
			return true, nil, err
		}
		return handled(browseableKey(a, buf, k, repeats))
	}
	// And its content recognition Result document (see recog.go): a fake focus
	// object, so only its own keys go to it; the others go the normal way.
	if st.recog != nil {
		if a.cdp == nil {
			st.recog = nil
		} else if msg, own, err := recogKey(a, st, k, repeats); err != nil {
			return true, nil, err
		} else if own {
			return handled(msg)
		}
	}
	// Chrome's address bar, outside the page's browse mode document (see
	// omnibox.go): focus mode's keys, NVDA's report commands reporting it
	// (Chrome's app menu, open over it, has focus: below).
	if st.omnibox != nil && st.chromeMenu == nil {
		if decided, ok, msg := omniboxNVDAKey(a, st, k, repeats); decided {
			return ok, msg, nil
		}
	}
	// So is Chrome's permission prompt (see notifications.go).
	if permPromptFocused(st) {
		if decided, ok, msg := permPromptNVDAKey(a, st, k, repeats); decided {
			return ok, msg, nil
		}
	}
	// So is Chrome's download bubble (see downloads.go).
	if downloadBubbleFocused(st) {
		if decided, ok, msg := downloadBubbleNVDAKey(a, st, k, repeats); decided {
			return ok, msg, nil
		}
	}
	// So are Chrome's find bar, its context menu and app menu, and its
	// toolbar (see chromeui.go).
	if st.findBar != nil || st.chromeMenu != nil {
		if decided, ok, msg := chromeUIKeyNVDA(a, st, k, repeats); decided {
			return ok, msg, nil
		}
	}
	if toolbarFocused(st) {
		if decided, ok, msg := toolbarNVDAKey(a, st, k, repeats); decided {
			return ok, msg, nil
		}
	}
	// A quick navigation script the user bound a key to (Gestures; see
	// gesturenav.go): browse mode's binding comes before NVDA's global
	// commands (scriptHandler asks the tree interceptor first) and the
	// key's own. A character key with single letter navigation off goes
	// to the page (getAlternativeScript). In NVDA's own dialogs and message
	// windows there is no browse mode document to ask.
	if item, forward, ok := boundGesture(st, pressed); ok && !remapped && !st.touchKey && st.recog == nil && !nvdaWindowOpen(st) && st.message == nil && (mode == action.NVDAModeBrowse || mode == action.NVDAModeReview && st.before == action.NVDAModeBrowse) && a.cdp != nil && !st.noDoc &&
		!(st.letterNavOff && !pressed.ctrl && !pressed.alt && !pressed.meta && !pressed.nvda && (singleChar(pressed) || pressed.base == "Space")) {
		buf, err := vbufFor(a)
		if err != nil {
			return true, nil, err
		}
		from, focusMoves, saidFrom := saveCursor(st), st.focusMoves, len(a.said)
		gestureQuickNav(a, buf, item, forward)
		if moved := st.line != from.line || st.offset != from.offset; moved {
			st.caretByFocus = false
			reviewFollow(st)
			nvdaScrollToCaret(a, buf) // _set_selection(reason=QUICKNAV)
			// Skim reading: say all goes on from the item, not read itself
			// (the script's resumeSayAllMode).
			if skim && nvdaSettingsOf(st).AllowSkimReadingInSayAll && st.focusMoves == focusMoves && len(a.said) >= saidFrom {
				a.said = a.said[:saidFrom]
				sayAll(a, buf, st.sayAllScript) // startedFromScript=None: the say all's own
			}
		}
		return handled(nvdaHandled)
	}
	// A globalCommands script the user bound a key to (Gestures; see
	// globalgestures.go), in any mode: the user's binding comes before
	// NVDA's own global command for the key (getGlobalMapScripts), after
	// the browse mode document's scripts and the focused field's.
	if script, ok := boundGlobalScript(st, pressed); ok && !remapped && !st.touchKey && globalScriptRuns(a, st, pressed, k, mode) {
		result, err := runGlobalScript(a, st, script, mode, repeats)
		if err != nil {
			return true, nil, err
		}
		return handled(result)
	}
	// Content recognition (NVDA+R, recognizeWithUwpOcr), a global command:
	// in browse, focus and review mode alike (see recog.go).
	if gestureID(k) == gestureID(parseKey("NVDA+r")) && a.cdp != nil {
		msg, err := recognizeNavigator(a, st)
		if err != nil {
			return true, nil, err
		}
		return handled(msg)
	}
	// The screen curtain (NVDA+Control+Escape, toggleScreenCurtain), a
	// global command: in browse, focus and review mode and in NVDA+R's
	// Result alike (see screencurtain.go).
	if gestureID(k) == gestureID(parseKey("NVDA+control+escape")) && a.cdp != nil {
		return handled(toggleScreenCurtain(a, repeats))
	}
	// Typing echo and command keys (NVDA+2, NVDA+3, NVDA+4), and the symbol
	// level (NVDA+P).
	if k.nvda && !k.shift && !k.ctrl && !k.alt && !k.meta {
		switch k.base {
		case "p", "P":
			// The next level up from the one set, after "all" "none"
			// (cycleSpeechSymbolLevel).
			name := "none"
			for _, l := range symbolLevels {
				if l.level > symbolLevelOf(st) {
					name = l.name
					break
				}
			}
			st.settings.SymbolLevel = preset.NVDASymbolLevel(name)
			messageNVDA(a, nvdalocale.TF(localeOf(a), "", "Symbol level %s", nvdalocale.T(localeOf(a), "symbolLevel", name)))
			return handled("NVDA changed which symbols it speaks.")
		case "2":
			st.settings.SpeakTypedCharacters = nextEcho(preset.NVDATypedCharactersOf(st.settings))
			messageNVDA(a, nvdalocale.TNamed(localeOf(a), "", "Speak typed characters {mode}", map[string]string{"mode": tr(a, echoLabel(st.settings.SpeakTypedCharacters))}))
			return handled("NVDA changed whether it speaks typed characters.")
		case "3":
			st.settings.SpeakTypedWords = nextEcho(preset.NVDATypedWordsOf(st.settings))
			messageNVDA(a, nvdalocale.TNamed(localeOf(a), "", "Speak typed words {mode}", map[string]string{"mode": tr(a, echoLabel(st.settings.SpeakTypedWords))}))
			return handled("NVDA changed whether it speaks typed words.")
		case "4":
			st.settings.SpeakCommandKeys = !st.settings.SpeakCommandKeys
			if st.settings.SpeakCommandKeys {
				messageNVDA(a, tr(a, "speak command keys on"))
			} else {
				messageNVDA(a, tr(a, "speak command keys off"))
			}
			return handled("NVDA changed whether it speaks command keys.")
		case "5", "6", "7", "u", "U", "m", "M":
			return handled(toggleSetting(a, st, strings.ToLower(k.base)))
		}
	}
	if k.nvda && k.base == "1" {
		onDemand(st, func() { enterInputHelp(a, st) })
		return handled("NVDA turned input help on: each key now says what it would do instead of doing it.")
	}
	if k.nvda && !k.shift && !k.ctrl && !k.alt && strings.ToLower(k.base) == "s" {
		cycleSpeech(a, st)
		return handled("NVDA changed its speech mode.")
	}
	if k.nvda && k.base == "F2" {
		enterPassThrough(a, st)
		return handled("NVDA will pass the next key straight through to the page, whatever its mode.")
	}
	// NVDA+X repeats NVDA's last speech (repeatLastSpokenInformation,
	// spoken on demand too); pressed again, NVDA shows it in a window.
	if k.nvda && !k.shift && !k.ctrl && !k.alt && !k.meta && strings.EqualFold(k.base, "x") {
		switch {
		case st.lastSpeech == nil:
			return handled("NVDA has said nothing yet, so there was nothing to repeat.")
		case repeats == 1 && nvdaWindowOpen(st):
			// The window would have to take the keys over the dialog and
			// give them back on closing: not simulated.
			return handled("NVDA would show its last speech in a message window over this dialog; that isn't simulated, so nothing changed.")
		case repeats == 1:
			// Its strings, joined as speech's CHUNK_SEPARATOR does.
			openBrowseable(a, tr(a, "Last spoken information"), strings.Join(speechStrings(st.lastSpeech), "  "))
			return handled(browseableResult("its last speech"))
		case repeats > 1:
			return handled("NVDA did nothing more.")
		}
		last := slices.Clone(st.lastSpeech)
		onDemand(st, func() { sayNVDA(a, last...) })
		return handled("NVDA repeated the last thing it said; the key didn't reach the page.")
	}
	// The synth settings ring (see synthring.go).
	if msg, ok := synthRingKey(a, gestureID(k)); ok {
		return handled(msg)
	}
	// Saving and reverting the configuration (see nvdaconfig.go).
	if msg, ok := configKey(a, st, gestureID(k), repeats); ok {
		return handled(msg)
	}
	// The magnifier, braille, touch support and reload plugins keys, and
	// those of windows the simulation doesn't have (see magnifier.go).
	if msg, ok, err := magnifierBrailleKey(a, st, k, mode); err != nil {
		return true, nil, err
	} else if ok {
		return handled(msg)
	}
	// The global information commands (see globalinfo.go).
	switch gestureID(k) {
	case gestureID(parseKey("NVDA+end")):
		onDemand(st, func() { messageNVDA(a, tr(a, "No status line found")) })
		return handled("NVDA found no status bar in the browser window; the key didn't reach the page.")
	case gestureID(parseKey("NVDA+f12")):
		onDemand(st, func() { sayDateTime(a, repeats) })
		return handled("NVDA said the time (pressed again, the date); the key didn't reach the page.")
	case gestureID(parseKey("NVDA+shift+b")):
		onDemand(st, func() { messageNVDA(a, tr(a, "No system battery")) })
		return handled("NVDA reported the battery status: the machine is a desktop, with no battery. The key didn't reach the page.")
	case gestureID(parseKey("NVDA+control+f1")):
		onDemand(st, func() { sayNVDA(a, appModuleInfo(localeOf(a), st.message != nil || nvdaWindowOpen(st))) })
		return handled("NVDA said which program has the focus (and its app module, when NVDA has one for it); the key didn't reach the page.")
	case gestureID(parseKey("NVDA+shift+d")):
		sayNVDA(a, cycleDucking(localeOf(a), st))
		return handled("NVDA moved on to its next audio ducking mode (when it lowers other programs' volume); nothing on the page changes. The key didn't reach the page.")
	case gestureID(parseKey("NVDA+alt+s")):
		sayNVDA(a, cycleSoundSplit(localeOf(a), st))
		return handled("NVDA moved on to its next sound split mode (which stereo channels NVDA and other programs play in); nothing on the page changes. The key didn't reach the page.")
	case gestureID(parseKey("NVDA+b")):
		// Here with no page, or with a user binding of the key that ran
		// nothing (see foreground.go).
		msg, err := speakForegroundKey(a, st)
		if err != nil {
			return true, nil, err
		}
		return handled(msg)
	}
	if a.cdp == nil {
		return false, nil, nil
	}
	if ok, msg, err := mouseButtonKey(a, k); ok {
		if err != nil {
			return true, nil, err
		}
		return handled(msg)
	}
	switch gestureID(k) {
	case gestureID(parseKey("NVDA+f1")):
		// Developer info for the navigator object, in the Log Viewer (see
		// devinfo.go).
		msg, err := navigatorDevInfo(a, st)
		if err != nil {
			return true, nil, err
		}
		return handled(msg)
	case gestureID(parseKey("NVDA+control+shift+f1")):
		return handled("NVDA command not simulated: NVDA+Control+Shift+F1 marks the end of NVDA's log as the start of a fragment to copy, and the simulation keeps no log but NVDA+F1's entry. Nothing happened, and the key didn't reach the page.")
	case gestureID(parseKey("shift+numpad2")):
		onDemand(st, func() { sayShortcutKey(a) })
		return handled("NVDA reported the focused element's shortcut key; the key didn't reach the page.")
	case gestureID(parseKey("NVDA+numpadDelete")):
		var err error
		if repeats > 0 { // pressed again: reportFocusObjectLocation
			onDemand(st, func() { err = sayFocusLocation(a) })
			if err != nil {
				return true, nil, err
			}
			return handled("NVDA reported where the focused object's edges are on screen; the key didn't reach the page.")
		}
		onDemand(st, func() { err = sayCaretLocation(a, mode == action.NVDAModeBrowse) })
		if err != nil {
			return true, nil, err
		}
		return handled("NVDA reported where the text at its cursor is on screen; the key didn't reach the page.")
	case gestureID(parseKey("NVDA+shift+numpadDelete")):
		var err error
		if repeats > 0 { // pressed again: reportCurrentNavigatorObjectLocation
			onDemand(st, func() { err = sayNavigatorLocation(a, st) })
			if err != nil {
				return true, nil, err
			}
			return handled("NVDA reported where its navigator object's edges are on screen; the key didn't reach the page.")
		}
		onDemand(st, func() { err = sayReviewLocation(a, st) })
		if err != nil {
			return true, nil, err
		}
		return handled("NVDA reported where its review cursor is on screen; the key didn't reach the page.")
	}
	// NVDA+F7 opens the Elements List, in any mode with a document.
	if st.recog == nil && k.nvda && !k.shift && !k.ctrl && !k.alt && !k.meta && k.base == "F7" {
		if st.noDoc && mode != action.NVDAModeBrowse || inAppNoDoc(st) {
			// No browse mode document (editabledoc.go, or focus in an
			// application, see appFocus): browse mode's script isn't there,
			// so the key is unbound.
			return unboundNVDAKey()
		}
		buf, err := vbufFor(a)
		if err != nil {
			return true, nil, err
		}
		openElementsList(a, buf)
		return handled("NVDA opened its Elements List: keys go to it (Tab between its controls, arrows in the tree, type to search or, in the filter field, to filter; Enter activates or moves to the element, Escape or Alt+F4 closes it).")
	}
	// NVDA+Control+G, V, U, W, K, M, O, B and D open NVDA's settings dialog
	// on its General, Speech, Audio, Magnifier, Keyboard, Mouse, Object
	// Presentation, Browse Mode and Document Formatting panels, in every
	// mode.
	if kind, ok := settingsPanelKey(k); ok {
		openSettingsPanel(a, kind)
		return handled(settingsPanelOpened(kind))
	}
	// NVDA+Control+P (activateConfigProfilesDialog) opens the Configuration
	// Profiles dialog, in every mode (see profilesdialog.go).
	if gestureID(k) == gestureID(parseKey("NVDA+control+p")) {
		buf, err := vbufFor(a)
		if err != nil {
			return true, nil, err
		}
		return handled(profilesCommand(a, buf))
	}
	// NVDA+Control+S (activateSynthesizerDialog) opens the Select
	// Synthesizer dialog, in every mode (see synthdialog.go).
	if gestureID(k) == gestureID(parseKey("NVDA+control+s")) {
		return handled(synthCommand(a))
	}
	// NVDA+Alt+M, math interaction, in every mode (see math.go).
	if k.nvda && k.alt && !k.shift && !k.ctrl && !k.meta && strings.EqualFold(k.base, "m") {
		result, err := interactWithMath(a, st)
		if err != nil {
			return true, nil, err
		}
		return handled(result)
	}
	// The review cursor and object navigation, in every mode (see review.go).
	if cmd := reviewCommandOf(k); cmd != reviewNone {
		result, err := reviewKey(a, st, cmd, repeats)
		if err != nil {
			return true, nil, err
		}
		return handled(result)
	}
	// Review mode: any other key does what it did in the mode NVDA was in.
	if mode == action.NVDAModeReview {
		st.mode = st.before
		defer func() {
			st.before, st.mode = modeOf(st), action.NVDAModeReview
		}()
		mode = modeOf(st)
	}
	// NVDA+Control+X copies NVDA's last speech (copyLastSpokenInformation),
	// its pieces joined by two spaces (speech's CHUNK_SEPARATOR).
	if k.nvda && k.ctrl && !k.shift && !k.alt && !k.meta && strings.EqualFold(k.base, "x") {
		if st.lastSpeech == nil {
			messageNVDA(a, tr(a, "Nothing to copy"))
		} else if err := copyText(a, strings.Join(speechStrings(st.lastSpeech), "  ")); err != nil {
			return true, nil, err
		}
		return handled("NVDA handled this; the key didn't reach the page.")
	}
	// The report commands (see report.go), in browse and focus mode alike.
	if cmd := reportCommandOf(k); cmd != reportNone {
		result, err := report(a, cmd, mode == action.NVDAModeBrowse, repeats)
		if err != nil {
			return true, nil, err
		}
		return handled(result)
	}

	switch {
	case k.nvda && k.shift && !k.ctrl && !k.alt && k.base == "Space" && mode == action.NVDAModeBrowse:
		// Single letter navigation (browseMode's toggleSingleLetterNav), a
		// browse mode command: off, character keys reach the page.
		st.letterNavOff = !st.letterNavOff
		if st.letterNavOff {
			messageNVDA(a, tr(a, "Single letter navigation off"))
			return handled("NVDA turned single letter navigation off: in browse mode, character keys (letters, digits, punctuation, Space) now reach the page.")
		}
		messageNVDA(a, tr(a, "Single letter navigation on"))
		return handled("NVDA turned single letter navigation on: in browse mode, letters jump to elements again.")
	case k.nvda && k.ctrl && !k.shift && !k.alt && k.base == "Space":
		// NVDA+Control+Space (moveToParentTreeInterceptor), see embedded.go.
		msg, err := exitEmbedded(a)
		if err != nil {
			return true, nil, err
		}
		return handled(msg)
	case st.recog != nil && k.nvda && !k.shift && !k.ctrl && k.base == "Space":
		// toggleVirtualBufferPassThrough finds the page's tree interceptor
		// from the focus's ancestors and returns, as the Result isn't in it.
		return handled("NVDA found no browse mode document for its Result document: nothing happened, and the key didn't reach the page.")
	case st.recog == nil && k.nvda && !k.shift && !k.ctrl && k.base == "Space" && st.noDoc && mode != action.NVDAModeBrowse:
		// An editable top document (designMode): no object from the focus up
		// offers a tree interceptor class, so toggleVirtualBufferPassThrough
		// returns, saying nothing (see editabledoc.go).
		return handled("NVDA found no browse mode document to create: the page's document is editable (designMode), which NVDA gives no browse mode. Nothing happened, and the key didn't reach the page.")
	case st.recog == nil && k.nvda && !k.shift && !k.ctrl && k.base == "Space" && st.inApp && !st.appBrowse:
		// In an application, NVDA+Space makes it a browse mode document of
		// its own (toggleVirtualBufferPassThrough forcing a tree
		// interceptor), in browse mode.
		st.appBrowse = true
		switchMode(a, st, action.NVDAModeBrowse, false)
		cursorToFocus(a)
		return handled("NVDA made the application a browse mode document of its own, in browse mode: NVDA keeps the reading keys there.")
	case st.recog == nil && k.nvda && !k.shift && !k.ctrl && k.base == "Space":
		if mode == action.NVDAModeBrowse {
			if st.native && a.cdp != nil {
				// Focus mode turned on by hand in native selection mode puts
				// NVDA's selection, or a caret at the cursor, into the page
				// first (_set_disableAutoPassThrough's updateAppSelection).
				// NVDA logs a failure and switches anyway.
				if buf, err := vbufFor(a); err == nil {
					_ = updateAppSelection(a, buf)
				}
			}
			// script_toggleVirtualBufferPassThrough: pass-through on first,
			// then disableAutoPassThrough, which focuses the element at the
			// cursor (_set_disableAutoPassThrough): its focus is spoken after
			// the sound, in focus mode.
			switchMode(a, st, action.NVDAModeFocus, false)
			moved, err := focusAtCursor(a)
			if err != nil {
				return true, nil, err
			}
			if moved {
				return handled("NVDA switched to focus mode and focused the element at its cursor: keys reach it.")
			}
			return handled("NVDA switched to focus mode: keys reach the page.")
		}
		switchMode(a, st, action.NVDAModeBrowse, false)
		cursorToFocus(a)
		return handled("NVDA switched to browse mode: NVDA keeps the reading keys.")
	case k.plain() && k.base == "Escape" && mode == action.NVDAModeFocus && st.auto && !preset.NVDAEscapeGoesToPage(a.last) && !inAppNoDoc(st):
		// With a menu item or table cell focused, script_disablePassThrough
		// sends the key instead (IGNORE_DISABLE_PASS_THROUGH_WHEN_FOCUSED_ROLES):
		// the page gets Escape and NVDA stays in focus mode, as in focus mode
		// turned on by hand. In an application with no browse mode document
		// the script isn't there at all: Escape reaches the page, silently.
		switchMode(a, st, action.NVDAModeBrowse, false)
		cursorToFocus(a)
		return handled("NVDA left the focus mode it entered by itself, back to browse mode.")
	case mode == action.NVDAModeFocus && tableKey(k) && richEditorFocused(a):
		// Table navigation in a rich text editor, whose object is a
		// document with table navigation (see richTableKey).
		return handled(richTableKey(a, k))
	case mode != action.NVDAModeBrowse && k.nvda && k.base == "ArrowDown" && !k.ctrl && !k.alt && !k.shift:
		// Say all at the caret: the focused field's, not the document's
		// (see sayallfocus.go).
		n := fieldSayAll(a, true)
		if st.sayAllWaiting != sayAllNotWaiting {
			return handled(stalledResult(st, "the field's caret"))
		}
		if n == 0 {
			return handled("NVDA's say all had nothing to read: in focus mode it reads the focused field from its caret, and the caret is at the field's end or the focus has no text caret.")
		}
		return handled(fmt.Sprintf("NVDA read %d chunks of the focused field with say all, from its caret to its end, and left its caret at the last.", n))
	case mode != action.NVDAModeBrowse || st.recog != nil:
		// (The Result document has no tree interceptor either.)
		// Browse mode's commands aren't run here (scriptHandler drops a tree
		// interceptor's script while it passes keys through), so a key is
		// only bound if globalCommands binds it.
		if k.nvda && nvdaBinds(k, false) {
			return handled(nvdaNotSimulated)
		}
		if k.nvda {
			return unboundNVDAKey()
		}
		return false, nil, nil
	}
	// Single letter navigation off: a character key (one character, or
	// Space, with no modifier but Shift; NVDA's isCharacter) goes to the page
	// (browseMode's getAlternativeScript). A touch gesture is no character
	// gesture (isCharacter is False): its script still runs.
	if st.letterNavOff && !remapped && !st.touchKey && !k.ctrl && !k.alt && !k.meta && !k.nvda && (singleChar(k) || k.base == "Space") {
		return false, nil, nil
	}

	buf, err := vbufFor(a)
	if err != nil {
		return true, nil, err
	}
	// The review cursor follows the browse mode cursor (followCaret) when it
	// moves, or a movement key puts it where it was.
	from := saveCursor(st)
	focusMoves := st.focusMoves
	saidFrom := len(a.said)
	defer func() {
		// Skim reading: say all goes on from where the key moved, which
		// isn't read itself (the scripts' willSayAllResume); a key that
		// didn't move ("no next heading") keeps what it said.
		if skim && modeOf(st) == action.NVDAModeBrowse && nvdaSettingsOf(st).AllowSkimReadingInSayAll && skimKey(k) {
			if (st.line != from.line || st.offset != from.offset) && st.focusMoves == focusMoves && len(a.said) >= saidFrom {
				a.said = a.said[:saidFrom]
			}
			sayAll(a, buf, st.sayAllScript) // startedFromScript=None: the say all's own
		}
	}()
	defer func() {
		// The cursor moved by the key, not by focus moving: Tab goes on
		// from it (see tabOverride).
		if (st.line != from.line || st.offset != from.offset) && st.focusMoves == focusMoves {
			st.caretByFocus = false
		}
		caretKey := browseKeys[k.base] && k.base != "Enter" && k.base != "Space" && !k.nvda
		if modeOf(st) == action.NVDAModeBrowse && (st.line != from.line || st.offset != from.offset || caretKey) {
			reviewFollow(st)
		}
		// A collapsed caret move by the key (a movement key, even at the
		// document's edge, quick navigation, a container or table key):
		// the page scrolls to the cursor (_set_selection). Not a selection
		// (Shift with a movement key), a move by focus (Tab; reason FOCUS),
		// or activation (Enter / Space: a same-page link's scroll is
		// Blink's own, see scrollanchor.go). NVDA+F3 (doFind) scrolls itself.
		// Say all doesn't: it moves the caret with updateCaret, which only
		// stores the offsets and never calls _set_selection.
		noScroll := k.base == "Enter" || k.base == "Space" || k.base == "Tab"
		if modeOf(st) == action.NVDAModeBrowse && !noScroll && !k.nvda && st.focusMoves == focusMoves &&
			(st.line != from.line || st.offset != from.offset || caretKey && !k.shift) {
			nvdaScrollToCaret(a, buf)
		}
		// The caret moved some other way than a line read (by character or
		// word, a table key): NVDA's braille display shows its line, the
		// cursor where it is now (handleCaretMove), unless it shows that.
		if modeOf(st) == action.NVDAModeBrowse && st.focusMoves == focusMoves && st.sel == nil && (st.line != from.line || st.offset != from.offset) {
			nvdaBrailleCursorMoved(a, buf)
		}
		// A caret move onto a field, with autoPassThroughOnCaretMove: focus
		// mode (_set_selection's shouldPassThrough for the caret), its sound
		// after what the move said.
		if caretKey && !k.shift && modeOf(st) == action.NVDAModeBrowse && nvdaSettingsOf(st).AutoPassThroughOnCaretMove {
			if err := caretPassThrough(a, buf); err != nil {
				return
			}
		}
	}()
	// Find (see find.go): NVDA+Control+F opens NVDA's Find dialog; NVDA+F3
	// and NVDA+Shift+F3 search again, forwards and backwards.
	switch {
	case k.nvda && k.ctrl && !k.shift && !k.alt && strings.EqualFold(k.base, "f"):
		openFind(a, false)
		return handled("NVDA opened its Find dialog: keys go to it (type the text, Tab to the Case sensitive check box and the buttons; Enter searches from the cursor, Escape or Alt+F4 closes it).")
	case k.nvda && !k.ctrl && !k.alt && k.base == "F3":
		return handled(findAgain(a, buf, k.shift))
	// NVDA+V toggles screen layout (virtualBuffers' toggleScreenLayout);
	// NVDA+F5 rebuilds the buffer (refreshBuffer): "Refreshed", then the
	// line at the new buffer's caret, the top.
	case k.nvda && !k.ctrl && !k.alt && !k.shift && strings.EqualFold(k.base, "v"):
		return handled(toggleSetting(a, st, "v"))
	case k.nvda && !k.ctrl && !k.alt && !k.shift && k.base == "F5":
		messageNVDA(a, tr(a, "Refreshed"))
		// The same document: only the cursor starts over.
		st.line, st.offset, st.anchor, st.stack, st.sel, st.format = 0, 0, 0, nil, nil, formatCache{}
		if len(buf.lines) > 0 {
			speakLine(a, buf, 0)
		}
		return handled("NVDA refreshed its browse mode copy of the page: its cursor is back at the top.")
	}
	if len(buf.lines) == 0 {
		if k.nvda && !nvdaBinds(k, true) {
			return unboundNVDAKey()
		}
		if k.nvda || k.isChar() || browseKeys[k.base] {
			sayNVDA(a, tr(a, "blank"))
			return handled(nvdaHandled)
		}
		return false, nil, nil
	}
	// Text selection (see selection.go).
	switch {
	case k.nvda && k.shift && !k.ctrl && !k.alt && k.base == "F10":
		if err := toggleNativeSelection(a, !st.native); err != nil {
			return true, nil, err
		}
		return handled(nvdaHandled)
	case k.ctrl && !k.shift && !k.alt && !k.nvda && strings.ToLower(k.base) == "c":
		if st.native {
			return false, nil, nil // native selection: the page copies its own selection
		}
		if err := copySelection(a, buf); err != nil {
			return true, nil, err
		}
		return handled(nvdaHandled)
	}
	if ok, err := selectKey(a, buf, k); ok || err != nil {
		if err != nil {
			return true, nil, err
		}
		return handled(nvdaHandled)
	}
	// Moving the cursor without Shift drops the selection, once it has read
	// where it moved to.
	var dropped *selection
	if st.sel != nil && (browseKeys[k.base] && k.base != "Enter" && k.base != "Space" || k.ctrl && (k.base == "Home" || k.base == "End" || k.base == "ArrowLeft" || k.base == "ArrowRight")) && !k.nvda {
		dropped = st.sel
	}
	last := len(buf.lines) - 1
	// Table navigation: Control+Alt+arrows, Page Up / Page Down, Home / End
	// move by cell; with NVDA, the arrows read a row or column.
	if k.ctrl && k.alt && !k.shift && !k.meta {
		if m, ok := tableMoveKeys[k.base]; ok && !k.nvda {
			return handled(tableMoveKey(a, buf, m.move, m.axis))
		}
		if r, ok := tableReadKeys[k.base]; ok && k.nvda {
			var msg string
			onDemand(st, func() { msg = tableReadKey(a, buf, r.axis, r.first) }) // speakOnDemand scripts
			return handled(msg)
		}
	}
	switch {
	case k.nvda && k.base == "ArrowDown" && !k.ctrl && !k.alt:
		n := sayAll(a, buf, true)
		if st.sayAllWaiting != sayAllNotWaiting {
			return handled(stalledResult(st, "its browse mode cursor"))
		}
		return handled(fmt.Sprintf("NVDA read %d %s with say all, to the end of the page.", n, sayAllUnits(nvdaSettingsOf(st))))
	case k.nvda && nvdaBinds(k, true):
		return handled(nvdaNotSimulated)
	case k.nvda:
		return unboundNVDAKey()
	case k.base == "Tab" && !k.ctrl && !k.alt && !k.meta && !k.nvda:
		over, err := tabOverride(a, buf, k.shift)
		if err != nil {
			return true, nil, err
		}
		if !over {
			return false, nil, nil // the page's tab order, from the focus
		}
		return handled("NVDA moved focus to the next focusable element after its cursor (its cursor wasn't on the focused element), as its browse mode Tab does.")
	case passThroughKey(k):
		if err := passThrough(a, buf); err != nil {
			return true, nil, err
		}
		msg := "NVDA passed this key to the page, after focusing the element at its cursor (as its passThrough command does)."
		return false, &msg, nil
	case k.alt && !k.ctrl && !k.shift && !k.meta && (k.base == "ArrowDown" || k.base == "ArrowUp"):
		// A control at the cursor that takes the key itself (a combo box)
		// gets it, focused first; otherwise NVDA moves by sentence.
		passed, err := collapseOrExpand(a, buf)
		if err != nil {
			return true, nil, err
		}
		if passed {
			st.keySent = true
			msg := "NVDA handed the key to the control at its cursor (focused first), which expands or collapses it"
			if modeOf(st) == action.NVDAModeFocus {
				msg += "; it switched to focus mode"
			}
			msg += "."
			return false, &msg, nil
		}
		moveSentence(a, buf, k.base == "ArrowDown") // see paragraph.go
	case k.alt || k.meta:
		return false, nil, nil
	case k.ctrl && k.base == "Home":
		speakLine(a, buf, 0)
	case k.ctrl && k.base == "End":
		speakLine(a, buf, last)
	case k.ctrl && (k.base == "ArrowRight" || k.base == "ArrowLeft"):
		moveWord(a, buf, k.base == "ArrowRight")
	case k.ctrl && (k.base == "ArrowDown" || k.base == "ArrowUp"):
		moveParagraph(a, buf, k.base == "ArrowDown") // see paragraph.go
	case k.ctrl:
		return false, nil, nil // Control+… shortcuts reach the page
	case k.base == "ArrowDown":
		speakLine(a, buf, min(st.line+1, last))
	case k.base == "ArrowUp":
		speakLine(a, buf, max(st.line-1, 0))
	case k.base == "PageDown":
		speakLine(a, buf, min(st.line+linesPerPage(a), last))
	case k.base == "PageUp":
		speakLine(a, buf, max(st.line-linesPerPage(a), 0))
	case k.base == "ArrowRight" || k.base == "ArrowLeft":
		moveChar(a, buf, k.base == "ArrowRight")
	case k.base == "Home" || k.base == "End":
		text := []rune(lineText(buf.lines[st.line]))
		st.offset = 0
		if k.base == "End" && len(text) > 0 {
			st.offset = len(text) - 1
		}
		sayNVDA(a, spellCharAt(a, buf, st.line, text, st.offset)...)
	case k.base == "Enter" || k.base == "Space":
		var moved bool
		did, result, err := activate(a, buf, true, &moved)
		if err != nil {
			return true, nil, err
		}
		const focusNote = "NVDA moved the page's focus to the focusable element at its reading cursor, silently, "
		switch did {
		case activatedNothing:
			if moved {
				return handled(focusNote + "but had nothing to activate there (a list marker, or math without MathML, with which NVDA does nothing).")
			}
			return handled("NVDA had nothing to activate under its reading cursor (the document itself, a list marker, or math without MathML, with which NVDA does nothing).")
		case activatedMath:
			if moved {
				return handled(focusNote + "then started math interaction. " + result)
			}
			return handled(result)
		}
		if modeOf(st) == action.NVDAModeFocus {
			return handled("NVDA focused the element under its reading cursor and switched to focus mode: keys reach the page.")
		}
		if moved {
			return handled(focusNote + "then activated the element under its reading cursor.")
		}
		return handled("NVDA activated the element under its reading cursor.")
	case k.isChar():
		if start, ok := containerKeyOf(k); ok {
			containerKey(a, buf, start)
			return handled(nvdaHandled)
		}
		if name := strings.ToLower(k.base); quickNavKeys[name].match != nil {
			quickNav(a, buf, name, !k.shift)
			return handled(nvdaHandled)
		}
		if !nvdaSettingsOf(st).TrapNonCommandGestures {
			return false, nil, nil // trapNonCommandGestures off: the key reaches the page
		}
		// script_trapNonCommandGesture: winsound.MessageBeep(), Windows'
		// default beep. A sound: it plays in any speech mode and isn't
		// NVDA+X's last speech. VoiceOver doesn't beep.
		sayNVDA(a, nvdaDefaultBeep)
		return handled(nvdaTrapped)
	default:
		return false, nil, nil // Tab, Escape, F-keys, Backspace, … reach the page
	}
	if dropped != nil {
		if err := unselect(a, buf, *dropped); err != nil {
			return true, nil, err
		}
	}
	return handled(nvdaHandled)
}

// setTypingBurst sets whether the key b's NVDA is given next is typed right
// after another (see nvdaState.typingBurst).
func setTypingBurst(b *Browser, on bool) {
	if a := b.announcer; a != nil {
		a.mu.Lock()
		defer a.mu.Unlock()
	}
	nvdaOf(b).typingBurst = on
}

// nvdaTakesKeys reports whether NVDA's mode makes it look at typed
// characters one by one (browse mode, one-key pass-through, input help) while
// b announces; otherwise text is typed straight into the page.
func nvdaTakesKeys(b *Browser) bool {
	if b.announcer == nil {
		return false
	}
	return nvdaWindowHasKeys(b.nvda) || nvdaModeTakesKeys(b.nvda)
}

// nvdaWindowHasKeys reports whether NVDA's Elements List, settings dialog,
// Find dialog or message box, menu or Exit dialog, or a JavaScript dialog,
// has the keys.
func nvdaWindowHasKeys(st *nvdaState) bool {
	return st != nil && (st.dialog != nil || st.settingsPanel != nil || st.find != nil || st.notFound != "" || st.message != nil || st.jsDialog != nil || nvdaGuiOpen(st))
}

// nvdaModeTakesKeys reports whether NVDA's mode has it look at the page's
// letters and arrows itself (browse mode, native selection, one-key
// pass-through, input help, review mode from browse mode) rather than hand
// them to the page. Where a key is both NVDA's and VoiceOver's Quick Nav's,
// NVDA's mode then wins (voiceOverKey).
func nvdaModeTakesKeys(st *nvdaState) bool {
	switch modeOf(st) {
	case action.NVDAModeBrowse, action.NVDAModeNativeSelection, action.NVDAModeOneKeyPass, action.NVDAModeInputHelp:
		return true
	case action.NVDAModeReview:
		return st.before == action.NVDAModeBrowse // its other keys are browse mode's
	}
	return false
}

// typeThroughNVDA types text key by key in browse mode: each character goes
// to NVDA first, so letters are quick navigation keys (as with real NVDA),
// and only what NVDA doesn't keep reaches the page. In one-key pass-through,
// the first character reaches the page and NVDA goes back to its mode for
// the rest. When NVDA is in focus mode (or switches to it along the way),
// the rest is typed as usual.
func typeThroughNVDA(b *Browser, text string) (*string, error) {
	kept := 0
	for i, r := range text {
		if !nvdaTakesKeys(b) {
			return keptResult(kept), typeInField(b, text[i:])
		}
		ch := string(r)
		if r == '\n' {
			ch = "Enter"
		}
		cutOffForKey(b, ch)
		if b.nvda != nil && (b.nvda.dialog != nil || b.nvda.settingsPanel != nil || b.nvda.find != nil || b.nvda.message != nil || nvdaGuiOpen(b.nvda)) {
			// NVDA's own dialog takes the typing: what it made of it is
			// spoken, and none of it is the page's.
			setTypingBurst(b, i > 0)
			_, _, err := nvdaKey(b, ch)
			setTypingBurst(b, false)
			if err != nil {
				return nil, err
			}
			processAnnouncements(b.announcer)
			continue
		}
		setTypingBurst(b, i > 0)
		handled, _, err := nvdaKey(b, ch)
		setTypingBurst(b, false)
		if err != nil {
			return nil, err
		}
		if handled {
			kept++
		} else if err := typeIn(b, string(r), false); err != nil {
			return nil, err
		}
		processAnnouncements(b.announcer)
	}
	return keptResult(kept), nil
}

func keptResult(kept int) *string {
	if kept == 0 {
		return nil
	}
	msg := fmt.Sprintf("NVDA browse mode took %d of the typed characters as its own keys (quick navigation, or kept): they didn't reach the page. Switch to focus mode (or move focus to the field) to type.", kept)
	return &msg
}

// browseKeys are the non-character keys browse mode binds.
var browseKeys = map[string]bool{
	"ArrowDown": true, "ArrowUp": true, "ArrowLeft": true, "ArrowRight": true,
	"Home": true, "End": true, "PageUp": true, "PageDown": true, "Enter": true, "Space": true,
}

// key is a key press in Playwright's notation, split up.
type key struct {
	base                         string
	shift, ctrl, alt, meta, nvda bool
	// numLock is set for a numpad key pressed with Num Lock on (see
	// togglekeys.go): its digit keys are NVDA's numLockNumpad0 … 9 and
	// numpadDecimal, and Num Lock is a modifier of its / * - + keys.
	numLock bool
	// vo is VoiceOver's modifier, written VO+ (never NVDA's CapsLock+);
	// cmd is the Mac's Command key, written Command+ or Cmd+, and fn its Fn
	// key, written Fn+. Only VoiceOver's keys look at them (voiceover.go):
	// a VO key never reaches NVDA or the page.
	vo, cmd, fn bool
	// option is the Mac's Option key, written Option+ or Opt+: the same
	// physical key as Alt, so alt is set with it, but a Mac key, which
	// edits text as macOS does in an editable element (maceditkeys.go) and
	// is none of Chrome's Windows Alt keys (browserKey).
	option bool
	// rightAlt is set when the Alt (Option) key held is the right one,
	// written RightOption+ (RightOpt+, OptionRight+) or AltRight+
	// (RightAlt+), pressed as CDP's code AltRight, location 2. A bare Alt+
	// or Option+, as LeftOption+ and AltLeft+, is the left key (code
	// AltLeft, location 1), as Playwright presses it: on a Mac keyboard a
	// plain Option press doesn't say which. Only VoiceOver's "Which option
	// key" (vocommands.go) looks at it; NVDA, whose gestures name no side,
	// and the page hear an Alt key either way.
	rightAlt bool
	// rightMeta is set when the Command (Meta, Windows) key held is the
	// right one, written RightCommand+ (RightCmd+, CommandRight+) or
	// MetaRight+ (RightMeta+), pressed as code MetaRight, location 2; cmd or
	// meta is set with it as with the bare names. A bare Meta+ or Command+,
	// as LeftCommand+ and MetaLeft+, is the left key (code MetaLeft,
	// location 1), Playwright's Meta. Only VoiceOver's "Enable fast
	// searching" key (vonav.go) looks at it; NVDA, whose gestures name no
	// side, and the page hear a Meta key either way.
	rightMeta bool
}

func (k key) plain() bool { return !k.shift && !k.ctrl && !k.alt && !k.meta && !k.nvda && !k.vo }

// altF4 reports whether k is Alt+F4 with no other modifier: Windows' close
// key (WM_CLOSE) for the active top-level window. A wx dialog's default
// close handler (wxDialog::OnCloseWindow) acts as its Cancel button
// (wx.ID_CANCEL, as Escape), and Chrome's views dialogs and Windows' common
// dialogs close cancelled, so each non-page window closes on it exactly as
// on Escape. On the page it would close Chrome's window, which isn't
// simulated (browserkeys.go's cmdCloseWindow). The Mac's Option key is no
// Alt here: Option+F4 is no Windows key.
func (k key) altF4() bool {
	return strings.EqualFold(k.base, "F4") && k.alt && !k.option && !k.shift && !k.ctrl && !k.meta && !k.nvda && !k.vo && !k.cmd && !k.fn
}

// isChar reports whether k types a character (a letter, digit or symbol,
// with Shift at most).
func (k key) isChar() bool {
	return !k.ctrl && !k.alt && !k.meta && !k.nvda && !k.vo && utf8.RuneCountInString(k.base) == 1 && k.base != " "
}

// splitKeyParts splits key s at its "+" separators, keeping a "+" key
// ("Control++") as the last part.
func splitKeyParts(s string) []string {
	if strings.HasSuffix(s, "++") {
		return append(strings.Split(strings.TrimSuffix(s, "++"), "+"), "+")
	}
	return strings.Split(s, "+")
}

// withoutNVDAKey is key s without NVDA's modifier (NVDA+, Insert+, and
// CapsLock+, which perform splits off when Caps Lock is no NVDA key), as a
// key NVDA doesn't keep reaches the page: keyboardHandler never passes the
// NVDA key on. "NVDA+Control+F" is "Control+F", "NVDA+H" "h" (a capital on
// its own would be typed with Shift).
func withoutNVDAKey(s string) string {
	parts := splitKeyParts(s)
	if len(parts) < 2 {
		return s
	}
	var kept []string
	for _, m := range parts[:len(parts)-1] {
		switch strings.ToLower(m) {
		case "nvda", "insert", "capslock":
			continue
		}
		kept = append(kept, m)
	}
	if len(kept) == len(parts)-1 {
		return s
	}
	base := parts[len(parts)-1]
	if r, _ := utf8.DecodeRuneInString(base); len(kept) == 0 && utf8.RuneCountInString(base) == 1 && unicode.IsUpper(r) {
		base = strings.ToLower(base)
	}
	return strings.Join(append(kept, base), "+")
}

// insertForNVDAKey is key s with its NVDA key named as the key it is
// (nvdaKeyAlone), which is what Windows gets when NVDA passes a whole key
// through (keyboardHandler) or the NVDA key pressed twice, and a name
// Playwright knows: with the default NVDA keys "NVDA+h" is "Insert+h",
// "NVDA" "Insert". With only the numpad's Insert an NVDA key it is
// Numpad0 (VK_INSERT without the extended flag; Playwright sends it as key
// Insert, code Numpad0); with Caps Lock the only one, CapsLock.
func insertForNVDAKey(st *nvdaState, s string) string {
	name := nvdaKeyAlone(st)
	parts := splitKeyParts(s)
	for i, m := range parts {
		if strings.EqualFold(m, "nvda") {
			parts[i] = name
		}
	}
	return strings.Join(parts, "+")
}

func parseKey(s string) key {
	var k key
	if s == " " {
		return key{base: "Space"}
	}
	parts := strings.Split(s, "+")
	if strings.HasSuffix(s, "++") { // a "+" key with modifiers
		parts = append(strings.Split(strings.TrimSuffix(s, "++"), "+"), "+")
	} else if s == "+" {
		parts = []string{"+"}
	}
	k.base = parts[len(parts)-1]
	for _, m := range parts[:len(parts)-1] {
		switch strings.ToLower(m) {
		case "shift":
			k.shift = true
		case "control", "ctrl", "controlormeta":
			k.ctrl = true
		case "alt":
			k.alt = true
		case "option", "opt", "leftoption", "leftopt", "optionleft":
			k.alt, k.option = true, true
		case "rightoption", "rightopt", "optionright":
			k.alt, k.option, k.rightAlt = true, true, true
		case "altleft", "leftalt":
			k.alt = true
		case "altright", "rightalt":
			k.alt, k.rightAlt = true, true
		case "meta", "metaleft", "leftmeta":
			k.meta = true
		case "metaright", "rightmeta":
			k.meta, k.rightMeta = true, true
		case "nvda", "insert", "capslock":
			k.nvda = true
		case "vo":
			k.vo = true
		case "command", "cmd", "leftcommand", "leftcmd", "commandleft":
			k.cmd = true
		case "rightcommand", "rightcmd", "commandright":
			k.cmd, k.rightMeta = true, true
		case "fn":
			k.fn = true
		}
	}
	if k.base == " " {
		k.base = "Space"
	}
	// The Mac's Option pressed alone (Option, Opt): the Alt key, as the Mac's
	// (option), so none of Chrome's Windows keys (Alt alone focuses its app
	// menu button: browserkeys.go).
	if len(parts) == 1 && (strings.EqualFold(k.base, "option") || strings.EqualFold(k.base, "opt")) {
		k.base, k.option = "Alt", true
	}
	// A side's Option alone (LeftOption, RightOption) likewise.
	if side := optionSide(k.base); len(parts) == 1 && side != "" {
		k.base, k.option, k.rightAlt = "Alt", true, side == "AltRight"
	}
	// A capital letter on its own ("H") is typed with Shift. After another
	// modifier it is just the key's name, as NVDA and Playwright write them
	// ("NVDA+S", "Control+C", "VO+Command+H", "Command+R"): Shift is only
	// there when it is written.
	if r, _ := utf8.DecodeRuneInString(k.base); utf8.RuneCountInString(k.base) == 1 && unicode.IsUpper(r) {
		if !k.ctrl && !k.alt && !k.meta && !k.nvda && !k.vo && !k.cmd {
			k.shift = true
		}
		k.base = strings.ToLower(k.base)
	}
	return k
}

// moveChar moves the cursor by one character and says it; past the end of a
// line it goes on to the next one.
func moveChar(a *announcer, buf *vbuf, forward bool) {
	st := a.nvda
	fromLine, fromOffset := st.line, st.offset
	text := []rune(lineText(buf.lines[st.line]))
	switch {
	case forward && st.offset+1 < len(text):
		st.offset++
	case forward && st.line < len(buf.lines)-1:
		setCursor(st, buf, st.line+1, 0)
	case !forward && st.offset > 0:
		st.offset--
	case !forward && st.line > 0:
		setCursor(st, buf, st.line-1, 0)
		st.offset = max(0, utf8.RuneCountInString(lineText(buf.lines[st.line]))-1)
	}
	items := detailTransition(a, buf, fromLine, fromOffset)
	text = []rune(lineText(buf.lines[st.line]))
	sayNVDA(a, append(items, spellCharAt(a, buf, st.line, text, st.offset)...)...)
}

// detailTransition is what NVDA says, before the character or word it
// reads, for the fields a move by character or word took the cursor out of
// and into (speech's extraDetail): compared with the fields where the
// cursor was (fromLine, fromOffset), each one left, innermost first, says
// "out of …" (NVDABrowseExitDetail), and each one entered what it is,
// without its text (preset.BrowseDetail). The cursor's containers move on
// with it.
func detailTransition(a *announcer, buf *vbuf, fromLine, fromOffset int) []string {
	st := a.nvda
	from := detailStack(buf, fromLine, fromOffset)
	if w := st.wordEnd; w != nil && w.line == fromLine && w.offset == fromOffset {
		// The buffer is built again for each key: the fields are kept by
		// their backend node ids, a prefix of the stack at the cursor.
		from = slices.DeleteFunc(from, func(n int) bool { return !slices.Contains(w.ids, buf.nodes[n].ax.BackendNodeID) })
	}
	st.wordEnd = nil
	out := detailFieldsFrom(a, buf, from, st.line, st.offset, &st.cell)
	if s, ok := segAt(buf, st.line, st.offset); ok {
		st.stack = backendIDs(buf, segStack(buf, s))
	}
	// Then the text's format there, leaving an error said too
	// (extraDetail).
	if f, ok := segFormatAt(buf, st.line, st.offset); ok {
		out = append(out, formatSpeech(localeOf(a), buf, &st.format, f, true)...)
	}
	return out
}

// detailFields is detailTransition's fields: what NVDA says for the fields
// a move by character or word from (fromLine, fromOffset) to (line,
// offset) left and entered; cs is the table cell NVDA spoke last.
func detailFields(a *announcer, buf *vbuf, fromLine, fromOffset, line, offset int, cs *preset.NVDATableCellState) []string {
	return detailFieldsFrom(a, buf, detailStack(buf, fromLine, fromOffset), line, offset, cs)
}

// detailFieldsFrom is detailFields from the fields from (detailStack's
// nodes).
func detailFieldsFrom(a *announcer, buf *vbuf, from []int, line, offset int, cs *preset.NVDATableCellState) []string {
	return detailFieldsStacks(a, buf, from, detailStack(buf, line, offset), cs)
}

// detailFieldsStacks is detailFields from the fields from to the fields to
// (detailStack's nodes).
func detailFieldsStacks(a *announcer, buf *vbuf, from, to []int, cs *preset.NVDATableCellState) []string {
	k := 0
	for k < len(from) && k < len(to) && from[k] == to[k] {
		k++
	}
	loc := localeOf(a)
	var out []string
	for i := len(from) - 1; i >= k; i-- {
		out = append(out, preset.NVDABrowseExitDetail(loc, buf.settings, buf.nodes[from[i]].field)...)
	}
	inClickable := false
	for _, n := range to[k:] {
		f := buf.nodes[n].field
		if preset.NVDABrowseRole(f) != "LISTITEM" { // a marker here, not layout: it says "list item" instead
			out = append(out, clickableSpeech(loc, buf, n, &inClickable)...)
		} else if f.Clickable {
			inClickable = true
		}
		switch cat := buf.nodes[n].cat; {
		case cat == preset.BrowseCell:
			var said []string
			said, *cs = preset.NVDABrowseCell(loc, buf.settings, f, *cs)
			out = append(out, said...)
			continue
		case cat == preset.BrowseContainer && slices.Contains(tableRoles, f.Role):
			*cs = preset.NVDAEnterTable(*cs)
		}
		out = append(out, preset.NVDABrowseEnter(loc, buf.settings, f, preset.BrowseDetail)...)
		out = append(out, buf.math(n)...)
	}
	return out
}

// detailStack is the fields at offset off of line l that moving by
// character or word announces as it enters and leaves them, outermost
// first: the containers, markers and cells around the text there, list
// items, and the single-line field (a link, a button) it is in or around it
// (a heading holding a button: vbufNode.encloses).
func detailStack(buf *vbuf, l, off int) []int {
	if l < 0 || l >= len(buf.lines) {
		return nil
	}
	s, ok := segAt(buf, l, off)
	if !ok {
		return nil
	}
	var out []int
	for p := s.node; p >= 0; p = buf.nodes[p].parent {
		switch c := buf.nodes[p].cat; {
		case p == s.node && (s.field || c == preset.BrowseCell):
			out = append(out, p)
		case p != s.node && (c == preset.BrowseContainer || c == preset.BrowseMarker || c == preset.BrowseCell ||
			preset.NVDABrowseRole(buf.nodes[p].field) == "LISTITEM" || buf.nodes[p].field.Clickable || buf.nodes[p].encloses):
			out = append(out, p)
		}
	}
	slices.Reverse(out)
	return out
}

// moveWord moves the cursor to the next or previous word and says it, by
// NVDA's word unit (browseWordAt): forward to the end of the word at the
// cursor, back to the start of the word before it (OffsetsTextInfo.move),
// across lines.
func moveWord(a *announcer, buf *vbuf, forward bool) {
	st := a.nvda
	fromLine, fromOffset := st.line, st.offset
	text := []rune(lineText(buf.lines[st.line]))
	switch {
	case forward:
		if _, e := browseWordAt(wordUnitOf(st), buf, st.line, text, st.offset); e < len(text) {
			st.offset = e
		} else if st.line < len(buf.lines)-1 {
			setCursor(st, buf, st.line+1, 0)
		}
	case st.offset > 0:
		st.offset, _ = browseWordAt(wordUnitOf(st), buf, st.line, text, min(st.offset, len(text))-1)
	case st.line > 0:
		setCursor(st, buf, st.line-1, 0)
		if prev := []rune(lineText(buf.lines[st.line])); len(prev) > 0 {
			st.offset, _ = browseWordAt(wordUnitOf(st), buf, st.line, prev, len(prev)-1)
		}
	}
	items := detailTransition(a, buf, fromLine, fromOffset)
	text = []rune(lineText(buf.lines[st.line]))
	s, e := browseWordAt(wordUnitOf(st), buf, st.line, text, st.offset)
	items = append(items, browseWordSpeech(a, buf, st.line, text, s, e)...)
	sayNVDA(a, append(items, wordEndExits(a, buf, st.line, s, e)...)...)
}

// charName is the character at off as NVDA says it, in loc, under set: the
// character looked up as itself (processSpeechSymbol), so a space is
// "space", a tab "tab", and whitespace without a symbol (an em space) the
// character itself.
func charName(loc *nvdalocale.Locale, set *preset.NVDASettings, text []rune, off int) string {
	if off < 0 || off >= len(text) {
		return nvdalocale.T(loc, "", "blank")
	}
	return spellName(loc, set, string(text[off]))
}

// quickNavKey is one quick navigation command: what it looks for, and the
// element types it matches.
type quickNavKey struct {
	what  string // "heading", "link", …, as in "no next heading"
	match func(f preset.BrowseField) bool
}

// headingLevel is the heading level quick navigation key k (lower case)
// moves by: 1-9 for the digit keys (browseMode.py's
// _addQuickNavHeading(range(1, 10)), NVDA 2025.2 and later), 0 otherwise.
func headingLevel(k string) int {
	if len(k) == 1 && k[0] >= '1' && k[0] <= '9' {
		return int(k[0] - '0')
	}
	return 0
}

// quickNavError is what NVDA says when there's no next (or previous)
// element for quick navigation key k: "no next heading", or, for a heading
// level, "No next heading at level 2" (browseMode.py's nextError /
// prevError), in loc: each its own message in NVDA's catalogue.
func quickNavError(loc *nvdalocale.Locale, k string, forward bool) string {
	dir := "next"
	if !forward {
		dir = "previous"
	}
	if l := headingLevel(k); l > 0 {
		return nvdalocale.TNamed(loc, "", "No "+dir+" heading at level {i}", map[string]string{"i": strconv.Itoa(l)})
	}
	if k == "n" {
		if forward {
			return nvdalocale.T(loc, "", "no more text after a block of links")
		}
		return nvdalocale.T(loc, "", "no more text before a block of links")
	}
	return nvdalocale.T(loc, "", "no "+dir+" "+quickNavKeys[k].what)
}

// quickNavDoc is quick navigation key k's command description, as input
// help says it: "moves to the next heading", or "Moves to the next heading
// at level 2" (browseMode.py's nextDoc / prevDoc), in loc.
func quickNavDoc(loc *nvdalocale.Locale, k string, forward bool) string {
	dir := "next"
	if !forward {
		dir = "previous"
	}
	if l := headingLevel(k); l > 0 {
		return nvdalocale.TNamed(loc, "", "Moves to the "+dir+" heading at level {i}", map[string]string{"i": strconv.Itoa(l)})
	}
	if k == "n" {
		if forward {
			return nvdalocale.T(loc, "", "skips forward past a block of links")
		}
		return nvdalocale.T(loc, "", "skips backward past a block of links")
	}
	return nvdalocale.T(loc, "", "moves to the "+dir+" "+quickNavKeys[k].what)
}

func roleIn(roles ...string) func(preset.BrowseField) bool {
	return func(f preset.BrowseField) bool {
		for _, r := range roles {
			if f.Role == r {
				return true
			}
		}
		return false
	}
}

// nvdaRoleIs matches a field whose role to NVDA's buffer
// (preset.NVDABrowseRole) is one of kinds: gecko_ia2's searches match the
// role Chromium gives it on Windows (ROLE_SYSTEM_LINK, IA2_ROLE_HEADING,
// IA2_ROLE_LANDMARK, …), so a doc-noteref is a link, a doc-subtitle a
// heading, a doc-chapter a landmark.
func nvdaRoleIs(kinds ...string) func(preset.BrowseField) bool {
	return func(f preset.BrowseField) bool {
		return slices.Contains(kinds, preset.NVDABrowseRole(f))
	}
}

// linkNVDA is gecko_ia2's link search: ROLE_SYSTEM_LINK and
// STATE_SYSTEM_LINKED. Chromium gives kLink the state always, a DPUB link
// role only with a URL.
func linkNVDA(f preset.BrowseField) bool {
	return nvdaRoleIs("LINK")(f) && (f.Role == "link" || f.HasURL)
}

func headingAt(level int) func(preset.BrowseField) bool {
	return func(f preset.BrowseField) bool {
		return nvdaRoleIs("HEADING")(f) && f.Level != nil && *f.Level == level
	}
}

// formFieldNVDA is gecko_ia2's formField search in Chrome's buffer: a menu
// button, check box, combo box, list box, tree, button, radio button, tab
// or toggle button (a switch) that isn't read-only; a text field or combo
// box; or an editable root (a contenteditable editor, a number input's
// spin button). Not a slider, a check or radio menu item, a spin button
// that isn't editable, or a tree grid (a table to NVDA). A read-only text
// field or combo box is still found. A date or time input (Chromium's
// ROLE_SYSTEM_DROPLIST or ROLE_SYSTEM_GROUPING, neither editable) isn't,
// nor are its spin buttons; its picker button is. Nor is a colour input
// (IA2_ROLE_COLOR_CHOOSER, not editable), though the session reports it as
// a button.
func formFieldNVDA(f preset.BrowseField) bool {
	switch f.ChromeRole {
	case "Date", "DateTime", "InputTime", "ColorWell":
		return false
	}
	switch f.Role {
	case "textbox", "searchbox", "combobox":
		return true
	case "button", "checkbox", "listbox", "tree", "radio", "tab", "switch":
		if !f.ReadOnly {
			return true
		}
	}
	return f.Editable
}

// quickNavKeys are NVDA's single-letter quick navigation keys in browse
// mode (browseMode.py's qn table), with Shift moving backwards.
var quickNavKeys = map[string]quickNavKey{
	"h": {"heading", nvdaRoleIs("HEADING")},
	"1": {"heading", headingAt(1)},
	"2": {"heading", headingAt(2)},
	"3": {"heading", headingAt(3)},
	"4": {"heading", headingAt(4)},
	"5": {"heading", headingAt(5)},
	"6": {"heading", headingAt(6)},
	"7": {"heading", headingAt(7)},
	"8": {"heading", headingAt(8)},
	"9": {"heading", headingAt(9)},
	// ROLE_SYSTEM_LINK: link, doc-noteref, doc-backlink, doc-biblioref,
	// doc-glossref.
	// gecko_ia2 also needs STATE_SYSTEM_LINKED, which a DPUB link role gets
	// only from an anchor with an href (State::kLinked).
	"k": {"link", linkNVDA},
	"f": {"form field", formFieldNVDA},
	// ROLE_SYSTEM_LIST: list, listbox, and a <dl> (Chromium's
	// DescriptionList, which has no ARIA role).
	"l": {"list", nvdaRoleIs("LIST")},
	// ROLE_SYSTEM_LISTITEM: listitem, option, doc-biblioentry, doc-endnote;
	// not doc-footnote, which the buffer stores as IA2_ROLE_FOOTNOTE.
	"i": {"list item", nvdaRoleIs("LISTITEM")},
	// gecko_ia2's button search: ROLE_SYSTEM_PUSHBUTTON, BUTTONMENU (a menu
	// button) and IA2_ROLE_TOGGLE_BUTTON (a toggle button; Chrome's switch,
	// which its checkBox search takes by the ARIA role switch), as the
	// buffer stores them. Not a colour input, the buffer's
	// IA2_ROLE_COLOR_CHOOSER, though the session reports it as a button.
	"b": {"button", nvdaRoleIs("BUTTON", "MENUBUTTON", "TOGGLEBUTTON", "SWITCH")},
	"e": {"edit field", func(f preset.BrowseField) bool {
		return f.Role == "textbox" || f.Role == "searchbox" || f.Editable
	}},
	"r": {"radio button", roleIn("radio")},
	"c": {"combo box", roleIn("combobox")},
	"x": {"check box", roleIn("checkbox", "switch")},
	// ROLE_SYSTEM_GRAPHIC, a doc-cover's too. An image map
	// (IA2_ROLE_IMAGE_MAP) isn't, which gecko_ia2's graphic search takes.
	"g": {"graphic", nvdaRoleIs("GRAPHIC")},
	// IA2_ROLE_LANDMARK (gecko_ia2's first landmark alternative): the ARIA
	// landmarks and the DPUB ones (doc-chapter, doc-toc, …); a form, named
	// or not, by its xml-roles "form" (Chromium gives every kForm node it);
	// a named region (an unnamed one, kSectionWithoutName, has no
	// xml-roles).
	"d": {"landmark", func(f preset.BrowseField) bool {
		switch f.Role {
		case "form":
			return true
		case "region":
			return f.Name != ""
		}
		return nvdaRoleIs("LANDMARK")(f)
	}},
	"t": {"table", roleIn("table", "grid", "treegrid")},
	"s": {"separator", nvdaRoleIs("SEPARATOR")}, // a doc-pagebreak too
	"q": {"block quote", roleIn("blockquote")},
	"m": {"frame", roleIn("iframe")},
	"a": {"annotation", roleIn("deletion", "insertion")}, // Chrome's buffer: inserted and deleted content
	"v": {"visited link", func(f preset.BrowseField) bool { return linkNVDA(f) && f.Visited }},
	"u": {"unvisited link", func(f preset.BrowseField) bool { return linkNVDA(f) && !f.Visited }},
	// Embedded objects match by tag too (see embeddedObject); text paragraphs
	// and blocks past links aren't elements (see rarequicknav.go), and
	// errors aren't searchable in Chrome's buffer.
	"o": {"embedded object", roleIn("application", "dialog", "alertdialog")},
	"p": {"text paragraph", func(preset.BrowseField) bool { return false }},
	"n": {"block of links", func(preset.BrowseField) bool { return false }},
	"w": {"error", func(preset.BrowseField) bool { return false }},
}

// quickNav moves to the next (or previous) element quick navigation key name
// matches and reads it, or says there is none ("no next heading").
func quickNav(a *announcer, buf *vbuf, name string, forward bool) {
	switch name {
	case "p":
		textParagraphNav(a, buf, forward)
		return
	case "n":
		notLinkBlockNav(a, buf, forward)
		return
	case "w":
		// Chrome's buffer has no search for errors (gecko_ia2's
		// _searchableAttribsForNodeType): NVDA's NotImplementedError message.
		messageNVDA(a, tr(a, "Not supported in this document"))
		return
	}
	q := quickNavKeys[name]
	found := quickNavFind(a.nvda, buf, forward, func(n int) bool { return quickNavMatch(buf, n, q) })
	if found < 0 {
		messageNVDA(a, quickNavError(localeOf(a), name, forward))
		return
	}
	speakNode(a, buf, found)
}

// quickNavFind is the next (or previous) node after the cursor that match
// takes, -1 for none: going back, not one the cursor is inside (the
// buffer's search starts from the cursor's node).
func quickNavFind(st *nvdaState, buf *vbuf, forward bool, match func(n int) bool) int {
	cur := -1
	if s, ok := segAt(buf, st.line, st.offset); ok {
		cur = s.node
	}
	curOrder := -1
	if cur >= 0 {
		curOrder = buf.orderOf[cur]
	}
	found := -1
	if forward {
		for p := curOrder + 1; p < len(buf.order); p++ {
			if n := buf.order[p]; match(n) {
				found = n
				break
			}
		}
	} else {
		for p := curOrder - 1; p >= 0; p-- {
			if n := buf.order[p]; match(n) && !(cur >= 0 && buf.isInside(cur, n)) {
				found = n
				break
			}
		}
	}
	return found
}

func quickNavMatch(buf *vbuf, n int, q quickNavKey) bool {
	if buf.nodes[n].ax.Ignored {
		return false
	}
	if _, ok := buf.lineOf[n]; !ok {
		return false
	}
	if q.what == "embedded object" && embeddedTags[buf.dom.tag[buf.nodes[n].ax.BackendNodeID]] {
		return true
	}
	return q.match(buf.nodes[n].field)
}

// clickElJS is a JS statement that clicks the element el as Chromium's
// default action does (AXObject::OnNativeClickAction focuses a focusable
// element, then calls its AccessKeyAction): an HTML element by its click();
// an SVG element, which has none, by the simulated click SVGElement's
// AccessKeyAction dispatches (EventDispatcher::DispatchSimulatedClick, from
// accessibility): pointerdown, then mousedown (unless pointerdown was
// cancelled), pointerup, then mouseup (also skipped if pointerdown was
// cancelled; pointerup's result is not checked), then click, all bubbling
// and composed; the pointer events and click are PointerEvents of a primary
// mouse pointer, and only click has detail 1. Any other element (MathML,
// whose Element::AccessKeyAction does nothing) is only focused.
const clickElJS = `if (el instanceof HTMLElement) el.click();
  else if (el instanceof SVGElement) {
    ` + simulatedClickJS + `
  } else if (el.focus) el.focus();`

// simulatedClickJS is a JS statement dispatching on el the events of
// EventDispatcher::DispatchSimulatedClick (see clickElJS).
const simulatedClickJS = `const fire = (C, type, buttons, detail) => el.dispatchEvent(new C(type, { bubbles: true, cancelable: true, composed: true, view: window, detail, button: 0, buttons, pointerType: 'mouse', pointerId: 1, isPrimary: true }));
    const down = fire(PointerEvent, 'pointerdown', 1, 0);
    if (down) fire(MouseEvent, 'mousedown', 1, 0);
    fire(PointerEvent, 'pointerup', 0, 0);
    if (down) fire(MouseEvent, 'mouseup', 0, 0);
    fire(PointerEvent, 'click', 1, 1);`

// activateJS is how NVDA activates an element in browse mode: it focuses it
// and, unless it takes typed text (where focusing is the point), clicks it
// (clickElJS: an SVG element too).
const activateJS = `function () {
  const el = this.nodeType === 1 ? this : this.parentElement;
  if (!el) return;
  const typed = (el.tagName === 'INPUT' && !['checkbox', 'radio', 'button', 'submit', 'reset', 'image', 'file', 'color', 'range'].includes(el.type))
    || el.tagName === 'TEXTAREA' || el.tagName === 'SELECT' || el.isContentEditable;
  if (el.focus) el.focus();
  if (!typed) { ` + clickElJS + ` }
}`

// activation is what activate did.
type activation int

const (
	// activatedNothing: nothing under the cursor to activate (the document
	// itself), or math without MathML, with which NVDA does nothing.
	activatedNothing activation = iota
	// activatedElement: the element was clicked, or focused with NVDA
	// switching to focus mode.
	activatedElement
	// activatedMath: NVDA started its math interaction (or said MathCAT
	// refused the MathML), activate's string saying which.
	activatedMath
)

// activate activates the element under the reading cursor, as browseMode's
// _activatePosition does with NVDAObjectAtStart: math (an object of role
// math: a <math>, role="math", on an <img> only with MathML, see math.go)
// starts NVDA's math interaction on its MathML as NVDA+Alt+M does
// (mathPres.interactWithMathMl), nothing happening without MathML
// (NotImplementedError, LookupError: no click, no message); a field or
// widget NVDA can't operate in browse mode is focused and NVDA switches to
// focus mode, even when it already had focus (editable text that can't take
// focus, inside a contenteditable, focuses its editing host, the focusable
// element at the cursor); anything else is clicked, except the document
// itself (text right in <body> or <html>), to which nothing happens.
//
// With focusFirst (Enter or Space: script_activatePosition, not the
// Elements List's Activate, which calls _activatePosition alone) the
// innermost focusable element at the cursor is focused first
// (focusBeforeActivate): a focusable row or card around the text the cursor
// is on. NVDA set that focus itself, so its focus event overlaps the cursor
// (event_gainFocus's objPendingFocusBeforeActivate): nothing is said and
// NVDA stays in browse mode, a focusable table row included, and the object
// at the cursor is then activated. When the activation itself passes
// through, NVDA is in focus mode by the time that focus event is handled,
// after the script, and speaks it (nextHandler): that focus is left to the
// activation (the element itself, or a contenteditable's editing host),
// which focusByID has spoken in focus mode.
//
// The string is the result of the math interaction (activatedMath). moved,
// when not nil, reports whether the page's focus was moved first.
func activate(a *announcer, buf *vbuf, focusFirst bool, moved *bool) (activation, string, error) {
	s, ok := segAt(buf, a.nvda.line, a.nvda.offset)
	if !ok {
		return activatedNothing, "", nil
	}
	n := s.node
	if m := mathAtStart(buf, n); m >= 0 && segOffset(buf, a.nvda.line, n) == a.nvda.offset {
		// At the start of a single-line field (a link) that begins with
		// math, laid out as one segment here: NVDA's buffer has the math in
		// it as a field of its own, NVDAObjectAtStart there.
		n = m
	}
	for n >= 0 && (buf.nodes[n].ax.BackendNodeID == 0 || buf.nodes[n].internal == "StaticText") {
		n = buf.nodes[n].parent
	}
	if n < 0 {
		return activatedNothing, "", nil
	}
	var res struct {
		Object struct {
			ObjectID string `json:"objectId"`
		} `json:"object"`
	}
	if err := cdpSend(a.cdp, "DOM.resolveNode", map[string]any{"backendNodeId": buf.nodes[n].ax.BackendNodeID}, &res); err != nil {
		return activatedNothing, "", err
	}
	// A field or widget NVDA can't operate in browse mode is focused, and
	// NVDA switches to focus mode (with its sound) instead of clicking it.
	// Focus mode it entered this way ends by itself, as the automatic one
	// does, when focus moves on.
	fe, err := focusedOf(a.cdp, res.Object.ObjectID)
	if err != nil {
		return activatedNothing, "", err
	}
	if err := markFocused(a.cdp, res.Object.ObjectID, fe); err != nil {
		return activatedNothing, "", err
	}
	// Math as an object: role math; on an <img> only with MathML, else a
	// graphic (ia2Web.Math._get_role), clicked as any.
	ml, hasML, math := "", false, isMathNode(buf, n)
	if math {
		ml, hasML = mathMLOf(a, buf, n)
		math = hasML || tagOf(buf, n) != "img"
	}
	// shouldPassThrough: anything editable; else nothing that can't take
	// focus and hasn't it (but a popup menu), as a table cell of a focusable
	// row, which is clicked.
	pass := !math && fe != nil && preset.NVDAShouldPassThroughOnActivate(fe) &&
		(fe.Editable || fe.Focused || isFocusable(buf, n) || derefString(fe.Role) == "menu")
	if focusFirst && !pass {
		m, err := focusBeforeActivate(a, buf)
		if err != nil {
			return activatedNothing, "", err
		}
		if moved != nil {
			*moved = m
		}
	}
	if math {
		if !hasML {
			return activatedNothing, "", nil
		}
		result, err := startMathInteraction(a, a.nvda, ml)
		return activatedMath, result, err
	}
	if fe == nil {
		// Text right in <body> or <html>: its object is the document root,
		// which NVDA neither passes through on nor activates
		// (_activateNVDAObject stops at rootNVDAObject).
		return activatedNothing, "", nil
	}
	if pass {
		focused, err := focusByID(a, res.Object.ObjectID)
		if err != nil {
			return activatedNothing, "", err
		}
		if !focused && fe.Editable {
			// Text inside a contenteditable (a <p> in the editor), which
			// can't take focus itself: NVDA has focused the innermost
			// focusable element at its cursor first, the editing host
			// (_focusLastFocusableObject), and passes through on the
			// editable text whether or not its own focus took. The host's
			// focus event comes in focus mode, so it is spoken.
			n, obj, _, err := focusableAtCursor(a, buf)
			if err != nil {
				return activatedNothing, "", err
			}
			if n >= 0 {
				if focused, err = focusByID(a, obj); err != nil {
					return activatedNothing, "", err
				}
			}
		}
		if focused {
			switchMode(a, a.nvda, action.NVDAModeFocus, true)
			return activatedElement, "", nil
		}
	}
	var out struct {
		ExceptionDetails any `json:"exceptionDetails"`
	}
	if err := cdpSend(a.cdp, "Runtime.callFunctionOn", map[string]any{
		"objectId":            res.Object.ObjectID,
		"functionDeclaration": activateJS,
	}, &out); err != nil {
		return activatedNothing, "", err
	}
	if out.ExceptionDetails != nil {
		return activatedNothing, "", fmt.Errorf("session: activate: %v", out.ExceptionDetails)
	}
	return activatedElement, "", nil
}

// mathAtStart is the math a single-line field n (a link, laid out as one
// segment) begins with, through its first children, or -1: in NVDA's buffer
// the field's children are rendered, the math a field of its own there.
func mathAtStart(buf *vbuf, n int) int {
	if n < 0 || buf.nodes[n].cat != preset.BrowseSingleLine {
		return -1
	}
	for c := n; c >= 0; {
		if c != n && isMathNode(buf, c) {
			return c
		}
		next := -1
		for _, ch := range buf.nodes[c].children {
			if !buf.nodes[ch].ax.Ignored {
				next = ch
				break
			}
		}
		c = next
	}
	return -1
}

// focusBeforeActivate is _focusLastFocusableObject as script_activatePosition
// calls it: the innermost focusable element at the cursor is focused,
// silently in browse mode (focusSilently: NVDA's focus event overlaps the
// cursor), unless it is the document itself, an application, dialog or
// embedded object (_shouldSetFocusToObj) or NVDA's focus already. VoiceOver
// hears the page's focus move as any.
// It reports whether it moved the page's focus.
func focusBeforeActivate(a *announcer, buf *vbuf) (bool, error) {
	n, obj, _, err := focusableAtCursor(a, buf)
	if err != nil || n < 0 || n == buf.root || embeddedApp(buf, n) {
		return false, err
	}
	id := buf.nodes[n].ax.BackendNodeID
	if a.last != nil && a.last.NodeID == id {
		return false, nil
	}
	return true, focusSilently(a, id, obj)
}

// focusByID focuses the element with CDP object id obj (focusJS),
// reporting whether it has focus then. Its focus event is handled later,
// as any.
func focusByID(a *announcer, obj string) (bool, error) {
	var focused struct {
		Result struct {
			Value bool `json:"value"`
		} `json:"result"`
	}
	err := cdpSend(a.cdp, "Runtime.callFunctionOn", map[string]any{
		"objectId":            obj,
		"functionDeclaration": focusJS,
		"returnByValue":       true,
	}, &focused)
	return focused.Result.Value, err
}

// collapseOrExpand is browseMode's collapseOrExpandControl, for
// Alt+ArrowDown / Alt+ArrowUp in browse mode: the innermost focusable
// element at the cursor, when it takes the key itself
// (preset.NVDAExpandableControl), is focused, silently, as NVDA focuses it
// (_focusLastFocusableObject; the focus overlaps the cursor), and gets the
// key: it reports true for the key to go to the page. When it was collapsed
// NVDA switches to focus mode, and back to browse mode when focus next lands
// on it (event_gainFocus's currentExpandedControl), the list having closed.
func collapseOrExpand(a *announcer, buf *vbuf) (bool, error) {
	st := a.nvda
	n, obj, fe, err := focusableAtCursor(a, buf)
	if err != nil || n < 0 || !preset.NVDAExpandableControl(fe) {
		return false, err
	}
	id := buf.nodes[n].ax.BackendNodeID
	if err := focusSilently(a, id, obj); err != nil {
		return false, err
	}
	if preset.NVDACollapsedControl(fe) {
		switchMode(a, st, action.NVDAModeFocus, true)
		st.expandedControl = id
	}
	return true, nil
}

// focusableAtCursor is the innermost focusable element at the browse mode
// cursor (the buffer's focusableNVDAObjectAtStart): its node (-1 for
// none), CDP object id and what Chromium says of it.
func focusableAtCursor(a *announcer, buf *vbuf) (int, string, *preset.FocusedElement, error) {
	st := a.nvda
	s, ok := segAt(buf, st.line, st.offset)
	if !ok {
		return -1, "", nil, nil
	}
	n := s.node
	for n >= 0 && !(isFocusable(buf, n) && buf.nodes[n].ax.BackendNodeID != 0) {
		n = buf.nodes[n].parent
	}
	if n < 0 {
		return -1, "", nil, nil
	}
	var res struct {
		Object struct {
			ObjectID string `json:"objectId"`
		} `json:"object"`
	}
	if err := cdpSend(a.cdp, "DOM.resolveNode", map[string]any{"backendNodeId": buf.nodes[n].ax.BackendNodeID}, &res); err != nil {
		return -1, "", nil, err
	}
	fe, err := focusedOf(a.cdp, res.Object.ObjectID)
	if err != nil || fe == nil {
		return -1, "", nil, err
	}
	return n, res.Object.ObjectID, fe, nil
}

// markFocused sets fe.Focused from whether the element (CDP object id) is
// the active element of its root (document or shadow root). With no
// element (fe nil, as focusedOf gives for <body> and <html>) it does
// nothing.
func markFocused(s playwright.CDPSession, id string, fe *preset.FocusedElement) error {
	if fe == nil {
		return nil
	}
	var res struct {
		Result struct {
			Value bool `json:"value"`
		} `json:"result"`
	}
	if err := cdpSend(s, "Runtime.callFunctionOn", map[string]any{
		"objectId":            id,
		"functionDeclaration": "function () { return this.getRootNode().activeElement === this; }",
		"returnByValue":       true,
	}, &res); err != nil {
		return err
	}
	fe.Focused = res.Result.Value
	return nil
}

// focusSilently focuses the element with backendDOMNodeId id (CDP object
// obj) as NVDA focuses the element at its cursor itself: the focus overlaps
// the cursor, so nothing is said in browse mode (in focus mode, as
// focusAtCursor calls it, the focus is spoken). Already focused, nothing
// happens. Its focus event is handled before the key that follows.
func focusSilently(a *announcer, id int, obj string) error {
	_, err := focusKept(a, id, obj)
	return err
}

// focusKept is focusSilently, reporting whether the element still had
// focus when its focus() returned: false when a focus handler sent focus
// elsewhere (or it couldn't take it). Already focused, it reports true.
func focusKept(a *announcer, id int, obj string) (bool, error) {
	st := a.nvda
	if a.last != nil && a.last.NodeID == id {
		return true, nil
	}
	st.pendingFocus = id
	defer func() { st.pendingFocus = 0 }()
	var out struct {
		Result struct {
			Value bool `json:"value"`
		} `json:"result"`
	}
	if err := cdpSend(a.cdp, "Runtime.callFunctionOn", map[string]any{
		"objectId":            obj,
		"functionDeclaration": focusJS,
		"returnByValue":       true,
	}, &out); err != nil {
		return false, err
	}
	processLocked(a)
	return out.Result.Value, nil
}

// caretPassThrough is browseMode's _set_selection for a caret move with
// autoPassThroughOnCaretMove on: when the focusable element at the cursor
// is one NVDA can't operate in browse mode (shouldPassThrough with the
// caret's reason: an editable field, a combo box, …; not the widgets only
// focus switches for), it is focused, silently, and NVDA switches to
// focus mode, by itself (so focus moving on brings it back).
func caretPassThrough(a *announcer, buf *vbuf) error {
	n, obj, fe, err := focusableAtCursor(a, buf)
	if err != nil || n < 0 || embeddedApp(buf, n) {
		return err
	}
	if err := markFocused(a.cdp, obj, fe); err != nil {
		return err
	}
	if !preset.NVDAShouldPassThroughOnActivate(fe) {
		return nil
	}
	if err := focusSilently(a, buf.nodes[n].ax.BackendNodeID, obj); err != nil {
		return err
	}
	if a.nvda.leftField {
		// Out of one field onto another: still focus mode, nothing to report.
		a.nvda.mode, a.nvda.auto, a.nvda.leftField = action.NVDAModeFocus, true, false
		return nil
	}
	switchMode(a, a.nvda, action.NVDAModeFocus, true)
	return nil
}

// leaveFieldAtEdge is browseMode's event_caretMovementFailed with
// autoPassThroughOnCaretMove on: in focus mode, an arrow or Page Up / Down
// that can't move the focused field's caret puts NVDA's cursor at that
// edge of the field (its start going back, else its last character),
// switches to browse mode and reports true, for the key to run again
// there. Home and End never do, nor a field in an application with no
// browse mode document (an event of a tree interceptor it doesn't have).
func leaveFieldAtEdge(a *announcer, k key) bool {
	st := a.nvda
	if modeOf(st) != action.NVDAModeFocus || inAppNoDoc(st) || !nvdaSettingsOf(st).AutoPassThroughOnCaretMove || k.shift || k.alt || a.last == nil {
		return false
	}
	back := false
	switch k.base {
	case "ArrowLeft", "ArrowUp", "PageUp":
		back = true
	case "ArrowRight", "ArrowDown", "PageDown":
	default:
		return false
	}
	buf, err := vbufFor(a)
	if err != nil {
		return false
	}
	n, ok := buf.byBackend[a.last.NodeID]
	if !ok {
		return false
	}
	line, off, found := 0, 0, false
	for l, ln := range buf.lines {
		pos := 0
		for _, s := range ln.segs {
			c := utf8.RuneCountInString(s.text)
			if s.node == n || buf.isInside(s.node, n) {
				if back && !found {
					line, off, found = l, pos, true
				}
				if !back {
					line, off, found = l, pos+max(c-1, 0), true
				}
			}
			if c > 0 {
				pos += c + 1
			}
		}
	}
	if !found {
		return false
	}
	setCursor(st, buf, line, off)
	st.stack = backendIDs(buf, buf.stackOf(n))
	// Browse mode, its sound left for after the key's speech (see
	// finishLeavingField).
	st.mode, st.auto, st.leftField = action.NVDAModeBrowse, false, true
	return true
}

// finishLeavingField reports the mode once the key leaveFieldAtEdge passed
// on has run in browse mode, as NVDA's reportPassThrough does after the
// caret's speech: the browse mode sound, unless the move landed on another
// field, back in focus mode (no change to report).
func finishLeavingField(a *announcer) {
	st := a.nvda
	if !st.leftField {
		return
	}
	st.leftField = false
	if modeOf(st) == action.NVDAModeBrowse {
		st.mode = action.NVDAModeFocus
		switchMode(a, st, action.NVDAModeBrowse, false)
	}
}

// skimKey reports whether k is a browse mode command say all resumes after
// with allowSkimReadingInSayAll (its script's resumeSayAllMode is the
// caret's): moving by line, page, paragraph or sentence, quick navigation
// and the container keys, and NVDA+F3 / NVDA+Shift+F3.
func skimKey(k key) bool {
	switch {
	case k.nvda:
		return k.base == "F3" && !k.ctrl && !k.alt
	case k.base == "ArrowDown" || k.base == "ArrowUp":
		return !k.shift && !(k.ctrl && k.alt)
	case k.base == "PageDown" || k.base == "PageUp":
		return !k.shift && !k.ctrl && !k.alt
	case k.ctrl || k.alt || k.meta || !k.isChar():
		return false
	}
	if _, ok := containerKeyOf(k); ok {
		return true
	}
	return quickNavKeys[strings.ToLower(k.base)].match != nil || headingLevel(strings.ToLower(k.base)) > 0
}

// passThroughKey reports whether k is one of browse mode's passThrough
// gestures, which NVDA sends to the page after focusing the element at its
// cursor: Control, Shift, Control+Shift or Alt with Enter, the Applications
// key (Shift too) and Shift+F10.
func passThroughKey(k key) bool {
	if k.nvda || k.meta {
		return false
	}
	switch k.base {
	case "Enter", "NumpadEnter":
		return (k.ctrl || k.shift) && !k.alt || k.alt && !k.ctrl && !k.shift
	case "ContextMenu":
		return !k.ctrl && !k.alt
	case "F10":
		return k.shift && !k.ctrl && !k.alt
	}
	return false
}

// passThrough is browseMode's passThrough script: the focusable element at
// the cursor (not an application, dialog or embedded object:
// _shouldSetFocusToObj) is focused, silently, and the key goes on to the
// page.
func passThrough(a *announcer, buf *vbuf) error {
	n, obj, _, err := focusableAtCursor(a, buf)
	if err != nil || n < 0 || embeddedApp(buf, n) {
		return err
	}
	return focusSilently(a, buf.nodes[n].ax.BackendNodeID, obj)
}

// focusAtCursor is browseMode's _focusLastFocusableObject as entering focus
// mode by hand calls it (_set_disableAutoPassThrough: "since the user is
// switching to focus mode, they probably want to interact with the focus,
// so sync the focus here"): the innermost focusable element at the cursor is
// focused, unless it is the document itself, an application or embedded
// object (_shouldSetFocusToObj) or focused already. NVDA is in focus mode
// by then, so its focus event isn't the silent one focusSilently gives in
// browse mode (announceFocus's pendingFocus overlap is browse mode's only):
// event_gainFocus with passThrough on speaks it as any focus
// (_replayFocusEnteredEvents, then nextHandler), after the mode's sound.
// It reports whether focus ended on that element.
func focusAtCursor(a *announcer) (bool, error) {
	if a.cdp == nil {
		return false, nil
	}
	buf, err := vbufFor(a)
	if err != nil {
		return false, err
	}
	n, obj, _, err := focusableAtCursor(a, buf)
	if err != nil || n < 0 || n == buf.root || embeddedApp(buf, n) {
		return false, err
	}
	id := buf.nodes[n].ax.BackendNodeID
	if a.last != nil && a.last.NodeID == id {
		return false, nil
	}
	// A focus handler may have sent focus elsewhere: only report the move
	// when the element at the cursor kept it.
	return focusKept(a, id, obj)
}

// focusJS focuses an element, reporting whether it took focus (an element
// that can't is clicked instead, as NVDA's shouldPassThrough refuses
// one that isn't focusable).
const focusJS = `function () {
  const el = this.nodeType === 1 ? this : this.parentElement;
  if (!el || !el.focus) return false;
  el.focus();
  return document.activeElement === el;
}`

// speechStrings is last speech without its pitch markers: NVDA's window and
// NVDA+Control+X keep strings alone (isinstance(i, str)), while NVDA+X's
// first press speaks the markers again.
func speechStrings(speech []string) []string {
	return slices.DeleteFunc(slices.Clone(speech), isPitchMark)
}

// wordEndFields is nvdaState.wordEnd: the detailStack nodes NVDA's cache
// holds after a word, for the cursor at line, offset, by their backend
// node ids.
type wordEndFields struct {
	line, offset int
	ids          []int
}

// wordEndExits is what NVDA says after word [s, e) of line l when the
// space the word ends with is past the end of fields the word is in (see
// wordEndLeaves), the cursor staying at the word's start with the fields
// left no longer among those NVDA's cache has there (nvdaState.wordEnd
// and stack).
func wordEndExits(a *announcer, buf *vbuf, l, s, e int) []string {
	st := a.nvda
	out, kept, stack, ok := wordEndLeaves(a, buf, l, s, e)
	if !ok {
		return nil
	}
	st.wordEnd = &wordEndFields{line: l, offset: st.offset, ids: backendIDs(buf, kept)}
	st.stack = stack
	return out
}

// wordEndLeaves is "out of …" for each field word [s, e) of line l is in
// whose end the space the word ends with is past, innermost first, as
// NVDA's word (the text to the next word's start) holds their ends
// (getTextInfoSpeech's controlEnd within the text, getControlFieldSpeech's
// speakExitForOther): "highlighted  has comment  cat  out of highlighted"
// for <mark>cat</mark> has (NVDA's test_mark_browse and
// test_mark_aria_details). The buffer's lines join their pieces with that
// space, which is in the text after the field: the fields the next piece
// isn't in are left. kept are the detailStack nodes still around the
// space, and stack the containers NVDA remembers there (backend ids, as
// nvdaState.stack); ok is unset when the word leaves no field.
func wordEndLeaves(a *announcer, buf *vbuf, l, s, e int) (out []string, kept, stack []int, ok bool) {
	text := []rune(lineText(buf.lines[l]))
	if e <= s || e >= len(text) || !unicode.IsSpace(text[e-1]) {
		return nil, nil, nil, false
	}
	if _, hi := lineFieldBounds(buf, l, s); hi != e {
		return nil, nil, nil, false // the word ends inside its piece
	}
	from, next := detailStack(buf, l, s), detailStack(buf, l, e)
	k := commonPrefix(from, next)
	if k == len(from) {
		return nil, nil, nil, false
	}
	loc := localeOf(a)
	for i := len(from) - 1; i >= k; i-- {
		out = append(out, preset.NVDABrowseExitDetail(loc, buf.settings, buf.nodes[from[i]].field)...)
	}
	if cs, ok := segAt(buf, l, s); ok {
		if ns, ok := segAt(buf, l, e); ok {
			c := segStack(buf, cs)
			stack = backendIDs(buf, c[:commonPrefix(c, segStack(buf, ns))])
		}
	}
	return out, from[:k], stack, true
}

// commonPrefix is how many nodes a and b start with alike.
func commonPrefix(a, b []int) int {
	k := 0
	for k < len(a) && k < len(b) && a[k] == b[k] {
		k++
	}
	return k
}
