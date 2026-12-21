package session

import (
	"slices"
	"strings"

	"github.com/agenticcliorchestra/aclio-go-browser/nvdalocale"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// NVDA's synthesizer (synthDriverHandler) and its Select Synthesizer dialog
// (gui/settingsDialogs.py's SynthesizerSelectionDialog), a window of NVDA's
// own. NVDA+Control+S (globalCommands' activateSynthesizerDialog,
// blockAction.when(MODAL_DIALOG_OPEN)) opens it as gui's
// onSelectSynthesizerCommand does (popupSettingsDialog: Show, not modal); the
// Speech panel's Change... button, and Enter in its Synthesizer edit
// (_enterTriggersOnChangeSynth), open it modal over the settings dialog
// (onChangeSynth: ShowModal). It runs on the settings dialog's machinery
// (settingspanel.go: its controls, focus and report commands; nvdawindow.go:
// NVDA's global commands work in it as in NVDA's other windows), a
// settingsPanel whose synth is set.
//
// It is titled "Select Synthesizer" and has one control, the "&Synthesizer:"
// choice (a wx.Choice), focused (postInit), on the synthesizer NVDA speaks
// with, then OK and Cancel. Its options are getSynthList's: the drivers whose
// check() passes on a stock 64-bit Windows 11 with NVDA installed, sorted by
// description (strxfrm; here case-folded, in NVDA's language), "No speech"
// last: eSpeak NG (its description isn't translated), Microsoft Speech API
// version 5 (32 bit) (sapi5_32: the 32-bit synth driver host NVDA ships and
// the WOW64 sapi.spVoice key Windows has), Microsoft Speech API version 5 (64
// bit), Windows OneCore voices, No speech. Microsoft Speech Platform and
// Microsoft Speech API version 4 need runtimes Windows doesn't have, so they
// aren't listed.
//
// OK (onOk) switches NVDA's synthesizer (setSynth, which first saves the
// outgoing one's settings: handlePreConfigProfileSwitch), at once and for
// good: the settings dialog's Cancel doesn't undo it; config.conf's
// speech.synth, which NVDA+Control+C saves and NVDA+Control+R reverts, is the
// new one, in the configuration profile being edited (see profiles.go: a
// profile's synthesizer is switched to as it is activated). Opened from Change..., the Speech panel then shows the new
// synthesizer's description and its voice panel is made anew (onChangeSynth,
// onPanelActivated, refreshGui: every VoiceSettingsPanel control from the
// configuration as it is, changes not yet applied dropped), the voice's
// speech dictionary named for the new synthesizer; focus goes back to the
// control that opened it (the edit or Change...). Opened from NVDA+Control+S, focus goes back to the page. Cancel
// changes nothing.
//
// Simulated are OneCore (Windows OneCore voices, NVDA's default: the
// synth settings ring's Voice, Rate, Rate boost, Pitch and Volume, see
// synthring.go) and No speech (silence): no settings, so the ring says "No
// settings", and its speak drops everything, so nothing NVDA speaks is
// recorded while it is the synthesizer (synthFilter) but NVDA's sounds and
// beeps (tones and wave files, which don't go through the synthesizer), and a
// say all, whose chunks move the cursor only as the synthesizer reaches their
// index (No speech reaches none), stalls. Its voice dictionary is
// "silence.dic" (no voice setting). eSpeak NG is simulated for the languages
// it has voices for (eSpeakLanguages, see language.go), so text in French or
// German switches voice without "(not supported)"; its voices, variants and
// settings (Variant, Inflection) are its espeak-ng-data files, not in NVDA's
// source, so OneCore's stand in for them: the synth settings ring, the
// Speech panel's voice controls and the voice dictionary stay OneCore's.
// SAPI 5 can't be simulated faithfully (its voices are the machine's):
// choosing one, OK keeps the synthesizer, the result saying so.
//
// VoiceOver hears none of it, and No speech doesn't silence it.

// synthDriver is one of the synthesizer drivers getSynthList finds; its zero
// value is OneCore, NVDA's default ("auto": defaultSynthPriorityList's first).
type synthDriver int

const (
	synthOneCore synthDriver = iota
	synthSilence
	synthESpeak
	synthSAPI5x86
	synthSAPI5
)

// synthDriverInfo is a driver's name, its description (a message id, raw
// when NVDA doesn't translate it) and whether the simulation has it.
type synthDriverInfo struct {
	name, description string
	raw, simulated    bool
}

// synthDrivers are the drivers getSynthList finds on a stock install.
var synthDrivers = map[synthDriver]synthDriverInfo{
	synthOneCore:  {name: "oneCore", description: "Windows OneCore voices", simulated: true},
	synthSilence:  {name: "silence", description: "No speech", simulated: true},
	synthESpeak:   {name: "espeak", description: "eSpeak NG", raw: true, simulated: true}, // its languages; OneCore's settings stand in for its own
	synthSAPI5x86: {name: "sapi5_32", description: "Microsoft Speech API version 5 (32 bit)"},
	synthSAPI5:    {name: "sapi5", description: "Microsoft Speech API version 5 (64 bit)"},
}

// synthOf is the synthesizer NVDA speaks with in st.
func synthOf(st *nvdaState) synthDriver {
	if st == nil {
		return synthOneCore
	}
	return st.synth
}

// synthDescription is driver s's description in loc.
func synthDescription(loc *nvdalocale.Locale, s synthDriver) string {
	info := synthDrivers[s]
	if info.raw {
		return info.description
	}
	return nvdalocale.T(loc, "", info.description)
}

// synthList is getSynthList in loc: the drivers sorted by description, No
// speech last.
func synthList(loc *nvdalocale.Locale) []synthDriver {
	out := []synthDriver{synthESpeak, synthSAPI5x86, synthSAPI5, synthOneCore}
	slices.SortStableFunc(out, func(x, y synthDriver) int {
		return strings.Compare(strings.ToLower(synthDescription(loc, x)), strings.ToLower(synthDescription(loc, y)))
	})
	return append(out, synthSilence)
}

// synthSilent reports whether NVDA's synthesizer is No speech.
func synthSilent(st *nvdaState) bool { return synthOf(st) == synthSilence }

// synthFilter drops what NVDA speaks while its synthesizer is No speech
// (silence's speak ignores all but index commands): its sounds and beeps,
// which don't go through the synthesizer, stay, and so does what VoiceOver
// says.
func synthFilter(st *nvdaState, items []preset.Announcement) []preset.Announcement {
	if !synthSilent(st) {
		return items
	}
	out := make([]preset.Announcement, 0, len(items))
	for _, it := range items {
		switch {
		case !it.NVDA || strings.HasPrefix(it.Text, "(sound: ") || it.Text == "(beep)":
			out = append(out, it)
		case it.VoiceOver:
			it.NVDA = false
			out = append(out, it)
		}
	}
	return out
}

// setSynth switches NVDA's synthesizer to s (synthDriverHandler.setSynth):
// the outgoing one's settings are saved to the configuration first
// (handlePreConfigProfileSwitch), so an open settings dialog's Cancel then
// loads those. The ring has no settings with No speech; OneCore after it
// starts on its initial setting (updateSupportedSettings, no previous
// setting), after OneCore where it was.
func setSynth(st *nvdaState, s synthDriver) {
	if d := st.settingsPanel; d != nil {
		d.ringConf = ringNow(st)
	}
	if s == synthSilence && st.ring.set {
		st.ring.current = ringInitial
	}
	st.synth = s
}

// synthDialog is the open Select Synthesizer dialog: the drivers its list
// has, in order, and, opened from the Speech panel's Change..., the settings
// dialog's page under it (nil for NVDA+Control+S's).
type synthDialog struct {
	drivers []synthDriver
	under   *dictPage
	// modal: opened by Change... (ShowModal), not NVDA+Control+S (Show).
	modal bool
}

// synthDialogLabel is the dialog's choice's label.
const synthDialogLabel = "&Synthesizer:"

// synthDialogCtls are SynthesizerSelectionDialog's controls.
var synthDialogCtls = []panelCtl{{kind: ctlCombo, label: synthDialogLabel, get: noGet, set: noSet,
	choicesOf: func(d *settingsPanel) []panelChoice {
		var out []panelChoice
		for _, s := range d.synth.drivers {
			info := synthDrivers[s]
			out = append(out, panelChoice{id: info.description, raw: info.raw})
		}
		return out
	}}}

// NodeIDs of the dialog's objects.
const (
	nodeSynthOK     = 740
	nodeSynthCancel = 741
	nodeSynthChoice = 742
)

// synthDialogTitle is the dialog's title in loc.
func synthDialogTitle(loc *nvdalocale.Locale) string {
	return nvdalocale.T(loc, "", "Select Synthesizer")
}

// synthDialogName is the dialog for the agent.
const synthDialogName = "NVDA's Select Synthesizer dialog"

// synthControlElement is d's focused control (the Select Synthesizer
// dialog's) as NVDA sees it, in loc.
func synthControlElement(loc *nvdalocale.Locale, d *settingsPanel) *preset.FocusedElement {
	str := func(s string) *string { return &s }
	ctx := []preset.ContextItem{{Role: "dialog", Name: synthDialogTitle(loc)}}
	switch d.focus {
	case panelOK:
		return &preset.FocusedElement{Role: str("button"), Name: str(nvdalocale.T(loc, "", "OK")), NodeID: nodeSynthOK, Context: ctx}
	case panelCancel:
		return &preset.FocusedElement{Role: str("button"), Name: str(nvdalocale.T(loc, "", "Cancel")), NodeID: nodeSynthCancel, Context: ctx}
	}
	c := d.ctls[d.focus]
	label := ctlLabel(loc, c)
	name, _ := stripAccel(label)
	collapsed := false
	fe := &preset.FocusedElement{Role: str("combobox"), Name: str(name), Value: str(choiceLabel(loc, d, ctlChoices(d, c)[d.vals[d.focus]])),
		NodeID: nodeSynthChoice, Context: ctx}
	fe.Expanded, fe.Win32 = &collapsed, true
	fe.KeyShortcuts = accelOf(label)
	return fe
}

// synthDialogPage is a new dialog's page: its choice on the synthesizer NVDA
// speaks with, focused.
func synthDialogPage(st *nvdaState, sd *synthDialog) dictPage {
	return dictPage{ctls: synthDialogCtls, vals: []int{max(0, slices.Index(sd.drivers, synthOf(st)))}, texts: []string{""},
		sel: []int{0}, focus: 0}
}

// synthCommand is NVDA+Control+S (onSelectSynthesizerCommand): the dialog.
// It returns the result. While another of NVDA's windows is open, the key
// is that window's, as the settings dialog's keys are; while a modal message
// box waits, NVDA says "Action unavailable while a dialog requires a
// response" (blockAction, see nvdaKey).
func synthCommand(a *announcer) string {
	st := a.nvda
	sd := &synthDialog{drivers: synthList(localeOf(a))}
	d := &settingsPanel{pages: map[settingsPanelKind]*settingsPage{}, base: panelSettingsOf(st), voiceDict: voiceDictFile(st), synth: sd, nvda: st}
	setDictPage(d, synthDialogPage(st, sd))
	st.settingsPanel = d
	saySettingsControl(a, d)
	return synthDialogOpened()
}

// synthDialogOpened is the result for the agent of opening the dialog.
func synthDialogOpened() string {
	return synthDialogName + " is open: keys go to it (its Synthesizer combo box, focused, lists eSpeak NG, the two Microsoft Speech API version 5, Windows OneCore voices and No speech: " +
		"the arrows choose one; Tab to OK and Cancel; Enter is OK, switching NVDA's synthesizer, Escape or Alt+F4 is Cancel). Windows OneCore voices and No speech are simulated, eSpeak NG for its languages only (its voices and settings stay OneCore's)."
}

// changeSynth is the Speech panel's Change... button, and Enter in its
// Synthesizer edit (onChangeSynth): the dialog, modal over the settings
// dialog.
func changeSynth(a *announcer, d *settingsPanel) string {
	return openSynthOverPanel(a, d, true)
}

// openSynthOverPanel opens the dialog over the settings dialog: modal from
// Change..., modeless from NVDA+Control+S (popupSettingsDialog's Show), where
// OK doesn't refresh the Synthesizer edit and focus goes back to whichever
// settings dialog control has it.
func openSynthOverPanel(a *announcer, d *settingsPanel, modal bool) string {
	sd := &synthDialog{drivers: synthList(localeOf(a)), modal: modal, under: &dictPage{ctls: d.ctls, vals: d.vals, texts: d.texts, sel: d.sel, focus: d.focus}}
	d.synth = sd
	setDictPage(d, synthDialogPage(a.nvda, sd))
	saySettingsControl(a, d)
	if !modal {
		return synthDialogName + " is open over the settings dialog (modeless): keys go to it (the arrows choose a synthesizer in its Synthesizer combo box; Enter is OK, switching NVDA's synthesizer at once and rebuilding the Speech panel's voice controls, but not its Synthesizer edit; Escape or Alt+F4 is Cancel; either goes back to the settings dialog's focused control). Windows OneCore voices and No speech are simulated, eSpeak NG for its languages only (its voices and settings stay OneCore's)."
	}
	return synthDialogName + " is open over the settings dialog (modal): keys go to it (the arrows choose a synthesizer in its Synthesizer combo box; Enter is OK, switching NVDA's synthesizer at once, Escape or Alt+F4 is Cancel; either goes back to the control that opened it). Windows OneCore voices and No speech are simulated, eSpeak NG for its languages only (its voices and settings stay OneCore's)."
}

// speechOwnCtls is how many of the Speech panel's controls are
// SpeechSettingsPanel's own (its Synthesizer group), before the
// VoiceSettingsPanel's.
const speechOwnCtls = 2

// refreshVoicePanel is the Speech panel's voice panel made anew after the
// synthesizer changed (refreshGui): its controls from NVDA's settings as they
// are, the voice's dictionary named for the synthesizer.
func refreshVoicePanel(st *nvdaState, d *settingsPanel) {
	p, ok := d.pages[panelSpeech]
	if !ok {
		return
	}
	s := panelSettingsOf(st)
	for i := speechOwnCtls; i < len(p.ctls); i++ {
		c := p.ctls[i]
		p.vals[i], p.sel[i] = c.get(s), 0
		if c.getText != nil {
			p.texts[i] = c.getText(s)
		}
	}
	d.voiceDict = voiceDictFile(st)
}

// closeSynthDialog closes d's Select Synthesizer dialog: with ok (onOk) NVDA
// switches to the synthesizer chosen, one the simulation has; else nothing
// changes. Opened from the Speech panel, focus goes back to the control that
// opened it, NVDA speaking the settings dialog's focus anew; opened from
// NVDA+Control+S, back to the page.
func closeSynthDialog(a *announcer, buf *vbuf, d *settingsPanel, ok bool) string {
	st := a.nvda
	sd := d.synth
	chosen := sd.drivers[d.vals[0]]
	d.synth = nil
	info := synthDrivers[chosen]
	what := ""
	switch {
	case !ok:
		what = "NVDA closed its Select Synthesizer dialog without changing its synthesizer (Cancel)"
	case !info.simulated:
		what = "NVDA would now speak with " + info.description + ", which the simulation can't do faithfully (" + synthUnsimulated(chosen) +
			"): it kept " + synthDrivers[synthOf(st)].description + ", as if Cancel had been pressed"
	default:
		setSynth(st, chosen)
		what = "NVDA switched its synthesizer to " + info.description + " (OK: applied at once, kept by the settings dialog's Cancel; NVDA+Control+C saves it, NVDA+Control+R reverts it)"
		switch chosen {
		case synthSilence:
			what += ": NVDA's speech is silent from now on, its sounds and beeps still heard, until the synthesizer is changed back (NVDA+Control+S, or NVDA+Control+R to the saved configuration)"
		case synthESpeak:
			what += ": text in a language eSpeak NG has a voice for (French, German, Spanish and most others) is now read in it without \"(not supported)\"; " + synthUnsimulated(chosen)
		}
	}
	if sd.under != nil {
		setDictPage(d, *sd.under)
		if ok && info.simulated {
			refreshVoicePanel(st, d)
			if d.focus < 0 || d.focus >= len(d.ctls) || !ctlShown(d, d.ctls[d.focus]) {
				// refreshGui destroyed the focused control: wx moves focus to
				// the dialog's first focusable control.
				d.focus = firstControl(d)
			}
		}
		d.last = nil
		saySettingsControl(a, d)
		if !sd.modal {
			return what + "; back in its settings dialog, on the control that has focus there."
		}
		if ok {
			d.shownSynth = synthOf(st)
		}
		return what + "; back in its settings dialog, on the Speech panel's control that opened it."
	}
	st.settingsPanel = nil
	returnToDocument(a, buf)
	return what + "; back in the document."
}

// synthUnsimulated says what of driver s isn't simulated, and why: eSpeak
// NG's voices and settings (its languages are), SAPI 5 whole.
func synthUnsimulated(s synthDriver) string {
	if s == synthESpeak {
		return "its voices, variants and Inflection aren't simulated (they are the espeak-ng-data files NVDA ships, which its source doesn't have): " +
			"the synth settings ring, the Speech panel's voice controls and the voice dictionary stay Windows OneCore voices' (Voice, Rate, Rate boost, Pitch, Volume)"
	}
	return "its voices are the ones installed on the machine"
}

// The Speech panel's Synthesizer edit and Change... button open the dialog
// (set here: changeSynth speaks through settingsPanels, which holds them).
func init() {
	for i := range speechOwnCtls {
		speechCtls[i].act = changeSynth
	}
}
