package session

import (
	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// NVDA exiting and restarting: the Exit dialog's OK (gui/exit.py's
// ExitDialog.onOk), and NVDA+Q or the NVDA menu's Exit with "Show exit
// options when exiting NVDA" off (gui's onExitCommand), see nvdamenu.go.
//
// Exit is core.triggerNVDAExit, which queues _doShutdown, then core.main's
// shutdown: the configuration saved if saveConfigurationOnExit is on
// (config.saveOnExit), speech cancelled, NVDA's windows closed, the screen
// curtain disabled without persisting it (screenCurtain.terminate:
// disable(persist=False), its off sound with playToggleSounds), and
// exit.wav played with playStartAndExitSounds ("(sound: exit)"). From then
// on there is no NVDA: it speaks nothing and shows nothing on its braille
// display (no focus, typing, live region or key handled), its touch and
// braille display gestures do nothing, and, its keyboard hook gone, every
// key reaches the page as pressed (Insert+, Caps Lock no NVDA key). NVDA
// isn't started again by a key: Control+Alt+N, the desktop shortcut NVDA's
// installer creates, isn't simulated (it reaches the page). An nvdaChangeMode
// action starts NVDA again instead, as Restart's new copy starts (below),
// then sets the mode asked for.
//
// Restart (and Restart with add-ons disabled and debug logging enabled,
// Restart with debug logging enabled: the simulation has neither add-ons nor
// a debug log) is core.restart: triggerNVDAExit with a new NVDA instance,
// which starts once the old one has shut down as above. The new process
// keeps nothing of the old one's: it loads the saved configuration (what
// saveOnExit just wrote, or the last saved one, unsaved changes dropped),
// its configuration profiles inactive, and starts in focus mode, talk speech
// mode, awake, its temporary speech dictionary empty, its screen curtain the
// configuration's (one enabled "until next restart" gone), with no last
// speech for NVDA+X, no remembered caret positions, find history or log, and
// no browse mode document for any tab: each gets NVDA's first focus again
// (its cursor, focus or browse mode and native selection mode anew). It
// plays start.wav ("(sound: start)") with playStartAndExitSounds, starts the
// screen curtain if the configuration has it enabled, shows "NVDA started"
// (or "NVDA started with screen curtain enabled") on its braille display
// (core.main's braille.handler.message), and the focus event
// IAccessibleHandler.initialize queues for the current focus (or
// _setInitialFocus's) gives the active tab's document NVDA's first focus
// (see pageload.go), the focus spoken first, as on waking from sleep mode
// with a document loaded meanwhile (docLoaded's wake): browse mode, its
// sound, the title and say all, or focus mode on a focused field.
//
// triggerNVDAExit refuses while one of NVDA's modal message boxes waits
// for an answer (gui.message.isModalMessageBoxActive): NVDA doesn't exit.
//
// VoiceOver, a separate program, isn't touched by any of it: it goes on
// hearing the page as it did.

// NVDAExited reports whether b's simulated NVDA has exited (the Exit dialog's
// OK on Exit, or NVDA+Q with "Show exit options when exiting NVDA" off) and
// hasn't been started again: it says nothing and every key reaches the page.
// NVDAMode is then action.NVDAModeSleep, NVDA ignoring everything.
func NVDAExited(b *Browser) bool {
	return b != nil && b.announcer != nil && b.nvda != nil && b.nvda.exited
}

// nvdaExited reports whether NVDA has exited.
func nvdaExited(st *nvdaState) bool {
	return st != nil && st.exited
}

// exitRefused is the result when triggerNVDAExit refuses: one of NVDA's
// modal message boxes waits for an answer.
const exitRefused = "NVDA didn't exit: it refuses to while one of its message boxes waits for an answer (core.triggerNVDAExit only logs an error), so nothing happened and NVDA said nothing; the box keeps its focus (Enter or Escape closes it). The key didn't reach the page."

// exitNVDA shuts NVDA down (core.triggerNVDAExit, then core.main's
// shutdown), and returns what it did with its configuration, for the
// result.
func exitNVDA(a *announcer) string {
	st := a.nvda
	// _closeAllWindows: NVDA's own windows go, unanswered (a settings
	// dialog's changes not applied, its message box with it).
	st.dialog, st.settingsPanel, st.find, st.notFound, st.message, st.recog = nil, nil, nil, "", nil, nil
	st.nvdaMenu, st.exitDialog, st.factoryUndo, st.curtain.dialog = nil, nil, nil, nil
	st.math = nil
	st.bgHeld, st.bgFocus = false, nil
	saved := "dropped its unsaved configuration changes (\"Save configuration when exiting NVDA\" is off)"
	if preset.NVDAInertOf(st.settings, preset.NVDASaveConfigurationOnExit) != 0 {
		saveConfig(st) // config.saveOnExit
		saved = "saved its configuration first (\"Save configuration when exiting NVDA\" is on)"
	}
	// speech.cancelSpeech: what NVDA was saying in this batch is cut off.
	cutOffNVDA(a, a.batchFrom, len(a.said))
	stopSayAll(a)
	st.magnifier.running = false // _terminate(magnifier)
	if st.curtain.running {
		// screenCurtain.terminate: disable(persist=False), its sound.
		st.curtain.running = false
		curtainSound(a, st, false)
	}
	if preset.NVDAInertOf(st.settings, preset.NVDAPlayStartAndExitSounds) != 0 {
		sayNVDA(a, "(sound: exit)") // exit.wav, the last thing NVDA does
	}
	// No NVDA from here on: asleep to every check of the mode, and
	// silenced (speakUtterances) where sleep mode still speaks.
	st.exited = true
	st.mode, st.before, st.reviewBase, st.auto, st.inReview, st.native = action.NVDAModeSleep, "", "", false, false, false
	st.braille = nvdaBrailleState{}
	return saved
}

// startNVDA starts NVDA anew, as a new NVDA process starts (core.main): only
// what lives outside NVDA's process is kept (its saved configuration and
// files, the keyboard's lock keys, the clipboard, Chrome's own windows, the
// pointer), then the saved configuration is loaded, and the active tab's
// document gets NVDA's first focus.
func startNVDA(a *announcer) {
	old := a.nvda
	st := &nvdaState{
		settings: old.settings, saved: old.saved, profiles: old.profiles,
		locale: old.locale, textLocales: old.textLocales, modes: old.modes,
		keys: old.keys, clipboard: old.clipboard, clipboardPending: old.clipboardPending,
		logon: old.logon, spellcheckOff: old.spellcheckOff, typingBurst: old.typingBurst,
		jsDialog: old.jsDialog, omnibox: old.omnibox, findBar: old.findBar, findBarIdle: old.findBarIdle,
		chromeMenu: old.chromeMenu, chromeFindText: old.chromeFindText, toolbar: old.toolbar,
		perm: old.perm, downloads: old.downloads,
		mouseX: old.mouseX, mouseY: old.mouseY, leftLocked: old.leftLocked, rightLocked: old.rightLocked,
		mathcat: old.mathcat,
	}
	*old = *st
	st = old
	// The saved configuration (nvda.ini), the speech dictionaries' and
	// symbols' files as they are, the profiles inactive.
	resetConfig(st, false)
	st.settings.TemporaryDictionary = nil // speechDictHandler's temporary dictionary lives in the process
	applyMathSettings(st)
	nvdaTouchSync(a, st)
	if preset.NVDAInertOf(st.settings, preset.NVDAPlayStartAndExitSounds) != 0 {
		sayNVDA(a, "(sound: start)") // start.wav
	}
	applyResetConfig(a, st) // screenCurtain.initialize, the magnifier
	started := "NVDA started"
	if st.curtain.running {
		started = "NVDA started with screen curtain enabled"
	}
	nvdaBrailleMessage(a, tr(a, started)) // _getInitialBrailleMessage
	firstFocusAfterStart(a, st)
}

// firstFocusAfterStart is the focus event a new NVDA process gets for the
// focus (IAccessibleHandler.initialize, _setInitialFocus): on the page, its
// document's first focus with the focus spoken first; in Chrome's own
// windows, their focus.
func firstFocusAfterStart(a *announcer, st *nvdaState) {
	switch {
	case a.cdp == nil || a.page == nil:
	case st.chromeMenu != nil || st.findBar != nil:
		sayChromeUIAgain(a, st)
	case st.omnibox != nil:
		sayOmniboxAgain(a, st.omnibox)
	case toolbarFocused(st):
		sayToolbarAgain(a, st.toolbar)
	case permPromptFocused(st):
		sayPermPromptAgain(a, permPromptOf(st))
	case downloadBubbleFocused(st):
		sayDownloadBubbleAgain(a, st.downloads)
	case st.jsDialog != nil:
		// The page's dialog has focus: NVDA's first focus on it isn't
		// simulated (see jsdialog.go), so NVDA says nothing yet.
	case !firstFocusReady(a):
		// Still loading (its load gives the first focus) or a blank tab.
		focusAnew(a)
	default:
		docLoaded(a, st, true)
	}
}

// restartNVDA is core.restart: NVDA shuts down, then a new copy starts.
func restartNVDA(a *announcer) string {
	saved := exitNVDA(a)
	startNVDA(a)
	return saved
}
