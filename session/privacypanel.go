package session

import (
	"github.com/agenticcliorchestra/aclio-go-browser/nvdalocale"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// NVDA's Privacy and Security settings panel (gui/settingsDialogs.py's
// PrivacyAndSecuritySettingsPanel, activatePrivacyAndSecuritySettings
// opening it, unbound by default): its controls, in makeSettings' order,
// with its labels. The screen curtain is available (the Windows
// Magnification API initialises), NVDA's logging level isn't forced and it
// has its update check (an installed copy), so all are enabled.
//
//   - The "Screen Curtain" group: "Make screen black (immediate effect)",
//     ticked from the running curtain (ScreenCurtain.enabled) as the panel is
//     made, then the warning's check box (WARN_ON_LOAD_CHECKBOX_TEXT, ticked
//     from warnOnLoad, preset.NVDASettings.ScreenCurtainWarnOnLoad) and "Play
//     sound when toggling Screen Curtain" (playToggleSounds,
//     ScreenCurtainPlayToggleSounds).
//   - The "General" group: "Logging level:" (LoggingLevel's display strings,
//     info by default) and "Allow NV Access to gather NVDA usage
//     statistics" (update.allowUsageStats, off), preset.NVDAInertSettings
//     (NVDALoggingLevel, NVDAAllowUsageStats): there is no log here.
//
// Toggling "Make screen black" acts at once (_ensureScreenCurtainEnableState):
// checked with the curtain off, it asks first when warnOnLoad is on (the
// configuration's, not the panel's check box), opening the screen curtain's
// WarnOnLoadDialog over the settings dialog (see screencurtain.go): its Yes
// stores its check box in warnOnLoad, the panel's own box reloaded from it,
// and enables the curtain; No unticks the panel's box. Enabling is
// enable(persist=False): until NVDA restarts, the on sound with
// playToggleSounds on, and no message (unlike NVDA+Control+Escape's).
// Unchecked with the curtain on, it is disable(persist=False), with the off
// sound. Either way the panel notes the box changed. With the curtain
// already as the box now says (NVDA+Control+Escape works in the dialog),
// nothing happens.
//
// OK (onSave) writes screenCurtain.enabled only if the box was toggled, so a
// temporary curtain isn't made lasting; warnOnLoad, playToggleSounds and
// the usage statistics are written; the logging level only if it differs
// from the panel's, and a level above info (debug warning, input/output,
// debug) only after its "Warning" message box (a WARNING MessageDialog: the
// asterisk sound, Yes and No, focus on Yes, the first button, no fallback
// action) is answered Yes; debug (unredacted)'s is "High risk logging
// level". No keeps the level as it was, saving the rest. Cancel (onDiscard)
// puts the running curtain back as it was when the panel was made (enable
// or disable, with its sound) and screenCurtain.enabled with it.
// VoiceOver hears none of it.

// The Privacy and Security panel's labels.
const (
	curtainGroup         = "Screen Curtain"
	curtainBlackLabel    = "Make screen black (immediate effect)"
	curtainSoundsLabel   = "&Play sound when toggling Screen Curtain"
	loggingLevelLabel    = "L&ogging level:"
	usageStatsLabel      = "Allow NV Access to gather NVDA usage statistics"
	privacyGeneralGroup  = "General"
	logLevelInfo         = 1 // LoggingLevel.INFO's index
	logLevelUnredacted   = 5 // LoggingLevel.DEBUG_UNREDACTED's index
	logWarnTitle         = "Warning"
	logUnredactedTitle   = "High risk logging level"
	logWarnText          = "Setting the logging level above info may record sensitive information such as typed input, speech output, or other private data in the log. Only enable higher logging levels temporarily while troubleshooting. Do you want to continue?"
	logUnredactedWarning = "Setting the logging level to \"debug (unredacted)\" will write sensitive information to the log without redaction, including passwords, API keys, or other private data. Only enable this temporarily if you explicitly need unredacted diagnostic logs. Do you want to continue?"
)

// privacyCtls are PrivacyAndSecuritySettingsPanel's controls.
var privacyCtls = []panelCtl{
	// Its value is the running curtain's, set as the panel is made
	// (showPanel); OK writes it only as savePrivacy says. Toggling it runs
	// toggleCurtainCheck (set in init).
	{kind: ctlCheck, group: curtainGroup, label: curtainBlackLabel, get: noGet, set: noSet},
	func() panelCtl {
		c := check(curtainGroup, curtainCheckLabel, func(s *preset.NVDASettings) *bool { return &s.ScreenCurtainWarnOnLoad })
		c.labelCtx = "screenCurtain"
		return c
	}(),
	check(curtainGroup, curtainSoundsLabel, func(s *preset.NVDASettings) *bool { return &s.ScreenCurtainPlayToggleSounds }),
	// LoggingLevel's display strings, in its order.
	inertCombo(privacyGeneralGroup, loggingLevelLabel, []panelChoice{{id: "disabled"}, {id: "info"}, {id: "debug warning"},
		{id: "input/output"}, {id: "debug"}, {id: "debug (unredacted)"}}, preset.NVDALoggingLevel),
	inertCheck(privacyGeneralGroup, usageStatsLabel, preset.NVDAAllowUsageStats),
}

// The Make screen black box acts as it is toggled (set here:
// toggleCurtainCheck speaks through settingsPanels, which holds it).
func init() {
	privacyCtls[ctlIndex(privacyCtls, curtainBlackLabel)].toggled = toggleCurtainCheck
}

// privacyPage is what the Privacy and Security panel keeps beside its
// controls: the curtain as the panel was made (_cachedScreenCurtainConfigEnabled,
// _cachedScreenCurtainEnabled), whether its "Make screen black" box was
// toggled (_screenCurtainCheckboxChanged), the logging level it was made
// with (_savedLogLevel), and whether OK asked to confirm a logging level
// above info and what the answer was.
type privacyPage struct {
	confEnabled, running   bool
	changed                bool
	savedLog               int
	logAsked, logConfirmed bool
}

// makePrivacyPage notes, as the Privacy and Security panel of d is made
// (page p), the curtain and logging level as they are, and ticks its
// screen curtain check boxes from them (the configuration's now).
func makePrivacyPage(d *settingsPanel, p *settingsPage) {
	st := d.nvda
	if st == nil {
		return
	}
	d.privacy = &privacyPage{confEnabled: st.curtainConf.enabled, running: st.curtain.running,
		savedLog: p.vals[ctlIndex(p.ctls, loggingLevelLabel)]}
	p.vals[ctlIndex(p.ctls, curtainBlackLabel)] = boolInt(st.curtain.running)
	p.vals[ctlIndex(p.ctls, curtainCheckLabel)] = boolInt(st.settings.ScreenCurtainWarnOnLoad)
	p.vals[ctlIndex(p.ctls, curtainSoundsLabel)] = boolInt(st.settings.ScreenCurtainPlayToggleSounds)
}

// toggleCurtainCheck is _ensureScreenCurtainEnableState, the "Make screen
// black" box of d just toggled: the curtain's sound plays, or the warning
// dialog opens (its asterisk), as the box's event runs, before NVDA speaks
// the box's new state.
func toggleCurtainCheck(a *announcer, d *settingsPanel) string {
	st := a.nvda
	name := settingsPanelName(d)
	on := d.vals[d.focus] == 1
	switch {
	case on && !st.curtain.running && st.settings.ScreenCurtainWarnOnLoad:
		// _confirmEnableScreenCurtainWithUser: WarnOnLoadDialog, its check
		// box ticked from warnOnLoad, focus on No.
		w := &curtainDialog{focus: curtainNo, warn: true, panel: true}
		st.curtain.dialog = w
		sayNVDA(a, curtainWarnBeep)
		saySettingsControl(a, d)
		sayCurtainControl(a, w)
		return name + ": checked Make screen black; NVDA opened its screen curtain warning dialog (\"Warning\") over the settings dialog, on its No button: keys go to it (Tab moves between its \"Always show a warning when enabling Screen Curtain\" check box, Yes and No; Space toggles the check box or presses a button; Alt+Y is Yes, Alt+N No; Escape does nothing). Yes enables the screen curtain until NVDA restarts, No unchecks the box."
	case on && !st.curtain.running:
		st.curtain.running = true // enable(persist=False)
		curtainSound(a, st, true)
		d.privacy.changed = true
		saySettingsControl(a, d)
		return name + ": checked Make screen black: NVDA turned its screen curtain on at once, until NVDA restarts (the screen would be black; nothing on the page changes). OK writes it to NVDA's configuration (NVDA+Control+C then saves it); Cancel turns it off again."
	case !on && st.curtain.running:
		disableCurtain(a, st) // disable(persist=False)
		d.privacy.changed = true
		saySettingsControl(a, d)
		return name + ": unchecked Make screen black: NVDA turned its screen curtain off at once. OK writes it to NVDA's configuration (NVDA+Control+C then saves it); Cancel turns it on again."
	}
	saySettingsControl(a, d)
	return name + ": toggled Make screen black; the screen curtain already was " + map[bool]string{true: "on", false: "off"}[on] + ", so nothing changed."
}

// panelCurtainAnswer is the rest of _ensureScreenCurtainEnableState as the
// warning dialog the panel opened closes (Yes: yes): the panel's warning
// box reloaded from warnOnLoad, the curtain enabled (enable(persist=False),
// its sound) or the "Make screen black" box unticked, then focus back on
// it.
func panelCurtainAnswer(a *announcer, buf *vbuf, yes bool) string {
	st := a.nvda
	d := st.settingsPanel
	if d == nil || d.privacy == nil {
		return "NVDA closed its screen curtain warning dialog, back in " + returnFocus(a, buf) + "."
	}
	p := d.pages[panelPrivacy]
	p.vals[ctlIndex(p.ctls, curtainCheckLabel)] = boolInt(st.settings.ScreenCurtainWarnOnLoad)
	what := "No: the Make screen black box is unchecked again, the screen curtain stays off"
	if yes {
		if !st.curtain.running {
			st.curtain.running = true
			curtainSound(a, st, true)
		}
		d.privacy.changed = true
		what = "Yes: NVDA turned its screen curtain on, until NVDA restarts (OK writes it to NVDA's configuration, Cancel turns it off again)"
	} else {
		p.vals[ctlIndex(p.ctls, curtainBlackLabel)] = 0
	}
	return "NVDA closed its screen curtain warning dialog (" + what + "), back in " + returnFocus(a, buf) + "."
}

// discardPrivacy is the Privacy and Security panel's onDiscard (Cancel):
// the running curtain back as it was when the panel was made, with its
// sound, and screenCurtain.enabled with it.
func discardPrivacy(a *announcer, st *nvdaState, d *settingsPanel) {
	pr := d.privacy
	if pr == nil {
		return
	}
	if st.curtain.running != pr.running {
		if pr.running {
			st.curtain.running = true
			curtainSound(a, st, true)
		} else {
			disableCurtain(a, st)
		}
	}
	st.curtainConf.enabled = pr.confEnabled
}

// savePrivacy is the rest of the Privacy and Security panel's onSave, s
// being the settings savedSettings made: screenCurtain.enabled from the
// "Make screen black" box only if it was toggled, the logging level only
// if it differs from the panel's and is info or below, or was confirmed.
func savePrivacy(st *nvdaState, d *settingsPanel, s *panelSettings) {
	pr := d.privacy
	if pr == nil {
		return
	}
	p := d.pages[panelPrivacy]
	if pr.changed {
		st.curtainConf.enabled = p.vals[ctlIndex(p.ctls, curtainBlackLabel)] == 1
	}
	level := p.vals[ctlIndex(p.ctls, loggingLevelLabel)]
	if level == pr.savedLog || level > logLevelInfo && !pr.logConfirmed {
		preset.SetNVDAInert(&s.NVDASettings, preset.NVDALoggingLevel, preset.NVDAInertOf(st.settings, preset.NVDALoggingLevel))
	}
}

// confirmLogLevel is _confirmLogLevelChange, asked by OK before d's panels
// are saved when the Privacy and Security panel's logging level is a new
// one above info: NVDA's warning message box, opened over the dialog, its
// answer then saving and closing it. It returns what to report back, ""
// when there is nothing to ask.
func confirmLogLevel(a *announcer, buf *vbuf, d *settingsPanel) string {
	pr := d.privacy
	if pr == nil || pr.logAsked {
		return ""
	}
	p := d.pages[panelPrivacy]
	level := p.vals[ctlIndex(p.ctls, loggingLevelLabel)]
	if level == pr.savedLog || level <= logLevelInfo {
		return ""
	}
	pr.logAsked = true
	title, text := logWarnTitle, logWarnText
	if level == logLevelUnredacted {
		title, text = logUnredactedTitle, logUnredactedWarning
	}
	loc := localeOf(a)
	sayNVDA(a, curtainWarnBeep) // DialogType.WARNING's MessageBeep(MB_ICONASTERISK)
	openPanelMessage(a, d, &panelMessage{
		title: nvdalocale.T(loc, "", title),
		text:  nvdalocale.T(loc, "", text),
		yesNo: true,
		after: func(no bool) string {
			pr.logConfirmed = !no
			answer := "Yes: the logging level is saved"
			if no {
				answer = "No: the logging level stays as it was, the rest is saved"
			}
			return "NVDA's \"" + title + "\" message box: answered " + answer + ". " + closeSettingsPanel(a, buf, d, true)
		},
	})
	return "NVDA's \"" + title + "\" message box asks whether to set the logging level above info (focus on Yes; Tab moves to No; Escape does nothing): Yes saves it, No keeps the level as it was; either way the settings dialog is then applied and closed."
}
