package session

import (
	"strings"

	"github.com/agenticcliorchestra/aclio-go-browser/nvdalocale"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// NVDA's screen curtain (globalCommands' script_toggleScreenCurtain,
// NVDA+Control+Escape, and script_reportScreenCurtainState; screenCurtain's
// ScreenCurtain and WarnOnLoadDialog). The simulation shows no screen, so
// nothing visible changes: what is simulated is what NVDA says and plays.
//
// Each press first clears the last outcome message when it is a first press
// (getLastScriptRepeatCount() == 0), and makes an enabling temporary only
// then (_tempEnableScreenCurtain = scriptCount == 0). Then:
//   - With the warning dialog open, NVDA raises it and reads it again (the
//     foreground, then the focus, as a focus change): nothing else. A second
//     press there leaves _tempEnableScreenCurtain off, so its Yes enables
//     the curtain until it is disabled ("pressed twice").
//   - A third or later press with an outcome on record says it again.
//   - With the curtain on, a first press disables it (disable(persist=True):
//     screenCurtain.enabled off in the configuration) and says "Screen
//     curtain disabled".
//   - A first or second press otherwise enables it: with screenCurtain's
//     warnOnLoad on (configSpec's default) through WarnOnLoadDialog, a modal
//     warning dialog of NVDA's ("Warning"), which plays Windows' asterisk
//     sound as a WARNING MessageDialog is shown (MessageBeep(MB_ICONASTERISK))
//     with focus on its No button (the default); its "Always show a warning
//     when enabling Screen Curtain" check box is ticked from warnOnLoad. Yes
//     stores the check box in warnOnLoad, closes the dialog (focus goes back
//     where it was) and enables the curtain: "Temporary Screen curtain,
//     enabled until next restart" (screenCurtain.enabled left as it was) or
//     "Screen curtain enabled" (enable(persist=True)). No says nothing. The
//     dialog has no Cancel button and no fallback action: Escape does
//     nothing. With warnOnLoad off NVDA enables at once; a quick second press
//     while a temporary curtain runs only sets screenCurtain.enabled, saying
//     "Screen curtain enabled" with no sound.
//
// warnOnLoad is preset.NVDASettings.ScreenCurtainWarnOnLoad. Enabling and
// disabling play screenCurtainOn.wav and screenCurtainOff.wav while
// playToggleSounds is on (ScreenCurtainPlayToggleSounds, on by default;
// ScreenCurtain.enable and disable check it as they play), recorded as
// "(sound: screen curtain on)" and "(sound: screen curtain off)": sounds
// play in every speech mode. Off, the curtain toggles silently, its
// messages still said. The Privacy and Security panel's Screen Curtain group
// has check boxes for both, and one that toggles the curtain at once (see
// privacyCtls).
// toggleScreenCurtain isn't speakOnDemand, so its messages are silent in
// on-demand speech mode; reportScreenCurtainState is.
//
// NVDA refuses to enable the curtain from a recognition result only when
// that result refreshes itself and Windows' graphics capture is unsupported
// (recogUi._shouldBlockScreenCurtainEnable): with automatic refresh on
// (uwpOcr.autoRefresh) NVDA refuses only where Windows Graphics Capture is
// unsupported; the simulated Windows supports it, so NVDA+R's Result never
// refuses here.
//
// The curtain's state is kept in NVDA's configuration only as NVDA keeps it
// (screenCurtain.enabled; warnOnLoad and playToggleSounds with the rest of
// the settings): NVDA+Control+C saves it, and a
// configuration reset applies it again (post_configReset's _applyConfig),
// turning a temporary curtain, or one enabled since the last save, off.
// VoiceOver hears none of it.

// curtainConfig is the screen curtain's section of NVDA's configuration
// ([screenCurtain]) but for warnOnLoad and playToggleSounds, which are
// preset.NVDASettings' (ScreenCurtainWarnOnLoad,
// ScreenCurtainPlayToggleSounds).
type curtainConfig struct {
	enabled bool // enabled: the curtain is on at start (persisted)
}

// screenCurtain is the screen curtain's running state.
type screenCurtain struct {
	running bool   // ScreenCurtain.enabled: the screen is black
	temp    bool   // GlobalCommands._tempEnableScreenCurtain
	msg     string // GlobalCommands._toggleScreenCurtainMessage, "" for none
	dialog  *curtainDialog
}

// curtainDialog is NVDA's open WarnOnLoadDialog.
type curtainDialog struct {
	focus curtainControl
	warn  bool // the check box is ticked
	// running is whether the curtain ran when the dialog opened
	// (alreadyRunning, which _enableScreenCurtain keeps).
	running bool
	last    *preset.FocusedElement
	// panel: the Privacy and Security panel's "Make screen black" check box
	// opened it (_confirmEnableScreenCurtainWithUser), over the settings
	// dialog, not NVDA+Control+Escape.
	panel bool
}

// curtainControl is a control of the warning dialog, in tab order.
type curtainControl int

const (
	curtainCheck curtainControl = iota
	curtainYes
	curtainNo
)

const (
	curtainWarnTitle = "Warning"
	curtainWarnText  = "Enabling Screen Curtain will make the screen of your computer completely black. " +
		"Ensure you will be able to navigate without any use of your screen before continuing. " +
		"\n\nDo you wish to continue?"
	curtainCheckLabel = "Always &show a warning when enabling Screen Curtain" // pgettext "screenCurtain"
	curtainEnabled    = "Screen curtain enabled"
	curtainTemporary  = "Temporary Screen curtain, enabled until next restart"
	curtainDisabled   = "Screen curtain disabled"
	curtainOnSound    = "(sound: screen curtain on)"
	curtainOffSound   = "(sound: screen curtain off)"
	// curtainWarnBeep is a WARNING MessageDialog's MessageBeep(MB_ICONASTERISK),
	// Windows' asterisk sound, which speech can't cut off.
	curtainWarnBeep  = "(sound: asterisk)"
	curtainNodeCheck = 670
	curtainNodeYes   = 671
	curtainNodeNo    = 672
)

// toggleScreenCurtain is script_toggleScreenCurtain, repeats being the
// presses of the key just before; it returns what to report back.
func toggleScreenCurtain(a *announcer, repeats int) string {
	st := a.nvda
	c := &st.curtain
	if repeats == 0 {
		c.msg = ""
	}
	running := c.running
	c.temp = repeats == 0
	if d := c.dialog; d != nil {
		// Raise, cancelSpeech, then the foreground and the focus spoken as
		// a focus change.
		d.last = nil
		sayCurtainControl(a, d)
		if d.panel {
			// NVDA would open the script's own second WarnOnLoadDialog over
			// the panel's (_waitingOnScreenCurtainWarningDialog is set only by
			// the script); that isn't simulated: the panel's is read again.
			return "The Privacy and Security panel's screen curtain warning dialog is already open, and the simulation read it again (Yes enables the screen curtain until NVDA restarts, No unchecks the panel's check box). Real NVDA would open a second warning dialog of the script's own here; that isn't simulated. The key didn't reach the page."
		}
		if c.temp {
			return "NVDA's screen curtain warning dialog is already open: NVDA read it again (Yes enables the screen curtain until NVDA restarts, No doesn't). The key didn't reach the page."
		}
		return "NVDA's screen curtain warning dialog is already open: NVDA read it again, and as a second press Yes now enables the screen curtain until it is disabled (No doesn't). The key didn't reach the page."
	}
	if repeats >= 2 && c.msg != "" {
		messageNVDA(a, c.msg)
		return "NVDA said the screen curtain's last outcome again (a third press and later only repeat it); nothing changed, and the key didn't reach the page."
	}
	if running && repeats == 0 {
		disableCurtain(a, st)
		st.curtainConf.enabled = false // disable(persist=True)
		c.msg = tr(a, curtainDisabled)
		messageNVDA(a, c.msg)
		return "NVDA turned its screen curtain off (the screen would show again; nothing on the page changes). The key didn't reach the page."
	}
	if repeats > 1 {
		return "NVDA did nothing: a third press and later only repeat the screen curtain's last outcome, and there is none. The key didn't reach the page."
	}
	if !st.settings.ScreenCurtainWarnOnLoad {
		return enableCurtain(a, running)
	}
	d := &curtainDialog{focus: curtainNo, warn: true, running: running}
	c.dialog = d
	sayNVDA(a, curtainWarnBeep)
	sayCurtainControl(a, d)
	return "NVDA opened its screen curtain warning dialog (\"Warning\"), a modal dialog of its own, on its No button: keys go to it (Tab moves between its \"Always show a warning when enabling Screen Curtain\" check box, Yes and No; Space toggles the check box or presses a button, Enter presses the focused button, No on the check box; Alt+Y is Yes, Alt+N No; Escape and Alt+F4 do nothing). Yes enables the screen curtain, " +
		map[bool]string{true: "until NVDA restarts (pressed once)", false: "until it is disabled (pressed twice)"}[c.temp] + "."
}

// enableCurtain is _enableScreenCurtain (doEnable true): it enables the
// screen curtain, temporarily or not as _tempEnableScreenCurtain is now,
// running being whether it ran when the key was pressed, says the outcome,
// and returns what to report back.
func enableCurtain(a *announcer, running bool) string {
	st := a.nvda
	c := &st.curtain
	msg, what := curtainEnabled, "on until it is disabled (NVDA's configuration has it enabled: NVDA+Control+C saves that)"
	if c.temp {
		msg, what = curtainTemporary, "on until NVDA restarts (not in NVDA's configuration)"
	}
	switch {
	case running:
		st.curtainConf.enabled = true // settings["enabled"] = True: already on, no sound
	default:
		startCurtain(a, st)
		if !c.temp {
			st.curtainConf.enabled = true // enable(persist=True)
		}
	}
	c.msg = tr(a, msg)
	messageNVDA(a, c.msg)
	return "NVDA turned its screen curtain " + what + "; the screen would be black, but nothing on the page changes. The key didn't reach the page."
}

// curtainSound plays the screen curtain's on or off sound, while
// playToggleSounds is on (ScreenCurtain.enable and disable).
func curtainSound(a *announcer, st *nvdaState, on bool) {
	switch {
	case !st.settings.ScreenCurtainPlayToggleSounds:
	case on:
		sayNVDA(a, curtainOnSound)
	default:
		sayNVDA(a, curtainOffSound)
	}
}

// startCurtain turns the screen curtain on, with its sound (ScreenCurtain.enable):
// the magnifier stops first (onScreenCurtainEnabled).
func startCurtain(a *announcer, st *nvdaState) {
	magnifierCurtainOn(st)
	st.curtain.running = true
	curtainSound(a, st, true)
}

// disableCurtain turns the running screen curtain off, with its sound, and
// starts the magnifier it stopped again (onScreenCurtainDisabled).
func disableCurtain(a *announcer, st *nvdaState) {
	st.curtain.running = false
	curtainSound(a, st, false)
	magnifierCurtainOff(st)
}

// applyCurtainConfig is ScreenCurtain._applyConfig after a configuration
// reset: the curtain goes on or off as the configuration now has it, with
// its sound.
func applyCurtainConfig(a *announcer, st *nvdaState) {
	switch c := &st.curtain; {
	case st.curtainConf.enabled && !c.running:
		startCurtain(a, st)
	case !st.curtainConf.enabled && c.running:
		disableCurtain(a, st)
	}
}

// reportScreenCurtainState is script_reportScreenCurtainState.
func reportScreenCurtainState(a *announcer) {
	st := a.nvda
	switch {
	case st.curtain.running && !st.curtainConf.enabled:
		messageNVDA(a, tr(a, curtainTemporary))
	case st.curtain.running:
		messageNVDA(a, tr(a, curtainEnabled))
	default:
		messageNVDA(a, tr(a, curtainDisabled))
	}
}

// curtainElement is d's focused control as NVDA sees it, in loc.
func curtainElement(loc *nvdalocale.Locale, d *curtainDialog) *preset.FocusedElement {
	str := func(s string) *string { return &s }
	ctx := []preset.ContextItem{{Role: "dialog", Name: nvdalocale.T(loc, "", curtainWarnTitle), Description: nvdalocale.T(loc, "", curtainWarnText)}}
	button := func(label string, id int) *preset.FocusedElement {
		name, _ := stripAccel(label)
		fe := &preset.FocusedElement{Role: str("button"), Name: str(name), NodeID: id, Context: ctx}
		fe.KeyShortcuts = accelOf(label)
		return fe
	}
	switch d.focus {
	case curtainYes:
		return button(nvdalocale.T(loc, "", "&Yes"), curtainNodeYes)
	case curtainNo:
		return button(nvdalocale.T(loc, "", "&No"), curtainNodeNo)
	}
	label := nvdalocale.T(loc, "screenCurtain", curtainCheckLabel)
	name, _ := stripAccel(label)
	fe := &preset.FocusedElement{Role: str("checkbox"), Name: str(name), NodeID: curtainNodeCheck, Context: ctx}
	fe.Checked = str(map[bool]string{true: "true", false: "false"}[d.warn])
	fe.KeyShortcuts = accelOf(label)
	return fe
}

// sayCurtainControl says d's focused control, as NVDA speaks a focus change
// (or what changed in it) since the control it spoke last.
func sayCurtainControl(a *announcer, d *curtainDialog) {
	cur := curtainElement(localeOf(a), d)
	sayNVDA(a, preset.AnnounceNVDA(localeOf(a), settingsOf(a), cur, d.last)...)
	d.last = cur
}

// curtainDialogKey handles key k while the screen curtain's warning dialog
// is open, and returns what to report back.
func curtainDialogKey(a *announcer, buf *vbuf, k key) string {
	st := a.nvda
	d := st.curtain.dialog
	loc := localeOf(a)
	if cmd := windowReportCommand(k); cmd != reportNone {
		return nvdaWindowReport(a, nvdaWindow{what: "NVDA's screen curtain warning dialog", title: nvdalocale.T(loc, "", curtainWarnTitle), fe: curtainElement(loc, d)}, cmd, st.repeats)
	}
	answer := func(yes bool) string {
		st.curtain.dialog = nil
		if yes {
			st.settings.ScreenCurtainWarnOnLoad = d.warn // _exitDialog: warnOnLoad from the check box
		}
		if d.panel {
			return panelCurtainAnswer(a, buf, yes)
		}
		if !yes {
			return "NVDA closed its screen curtain warning dialog (No), back in " + returnFocus(a, buf) + ": the screen curtain stays off, and NVDA said nothing more."
		}
		where := returnFocus(a, buf)
		return "NVDA closed its screen curtain warning dialog (Yes), back in " + where + ". " + enableCurtain(a, d.running)
	}
	toggle := func() string {
		d.warn = !d.warn
		sayCurtainControl(a, d)
		return "NVDA's screen curtain warning dialog: the check box is now " + map[bool]string{true: "checked", false: "not checked"}[d.warn] + " (Yes stores it in NVDA's configuration)."
	}
	_, yesKey := stripAccel(nvdalocale.T(loc, "", "&Yes"))
	_, noKey := stripAccel(nvdalocale.T(loc, "", "&No"))
	_, checkKey := stripAccel(nvdalocale.T(loc, "screenCurtain", curtainCheckLabel))
	alt := k.alt && !k.ctrl && !k.meta && !k.nvda && singleChar(k)
	switch {
	case gestureID(k) == gestureID(parseKey("NVDA+control+escape")):
		return toggleScreenCurtain(a, st.repeats)
	case k.nvda || k.meta:
		return "NVDA's screen curtain warning dialog is open: that command isn't simulated there, and the key didn't reach the page."
	case k.plain() && k.base == "Escape", k.altF4():
		// No Cancel button and no fallback action (EscapeCode's default
		// finds neither a Cancel nor an OK button): the dialog stays. Alt+F4
		// (WM_CLOSE) finds the same none: MessageDialog._onCloseEvent vetoes
		// the close.
		what := "Escape does"
		if k.altF4() {
			what = "Alt+F4 does"
		}
		return "NVDA's screen curtain warning dialog has no Cancel button: " + what + " nothing there (choose Yes or No; the dialog keeps its focus), and the key didn't reach the page."
	case k.plain() && k.base == "Space" && d.focus == curtainCheck:
		return toggle()
	case k.plain() && (k.base == "Space" || k.base == "Enter"):
		// Enter presses the focused button, or the default one (No).
		return answer(d.focus == curtainYes)
	case alt && strings.EqualFold(k.base, string(yesKey)):
		return answer(true)
	case alt && strings.EqualFold(k.base, string(noKey)):
		return answer(false)
	case alt && strings.EqualFold(k.base, string(checkKey)):
		d.focus = curtainCheck
		return toggle()
	case (k.base == "Tab" || k.base == "ArrowDown" || k.base == "ArrowRight" || k.base == "ArrowUp" || k.base == "ArrowLeft") && !k.ctrl && !k.alt && !k.meta:
		// wxWidgets turns the arrows into navigation on buttons and check boxes.
		step := 1
		if k.shift || k.base == "ArrowUp" || k.base == "ArrowLeft" {
			step = 2
		}
		d.focus = (d.focus + curtainControl(step)) % 3
		sayCurtainControl(a, d)
		return "NVDA's screen curtain warning dialog: focus moved."
	}
	return "NVDA's screen curtain warning dialog is open: that key does nothing there, and it didn't reach the page."
}
