package session

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// NVDA's settings dialog on a panel: focus starts on its first control, read
// with the dialog, the property page (its description) and the group box it
// is in; Tab skips disabled controls, Space toggles a check box, the arrows
// choose a combo box's option or step a spin control; Enter saves what
// changed, Escape drops it.
func TestSettingsPanel(t *testing.T) {
	step := func(a *announcer, k string) []string {
		t.Helper()
		from := len(a.said)
		settingsPanelKeyPressed(a, &vbuf{}, parseKey(k))
		return preset.NVDASaid(a.said[from:])
	}
	open := func(a *announcer, kind settingsPanelKind) []string {
		from := len(a.said)
		openSettingsPanel(a, kind)
		return preset.NVDASaid(a.said[from:])
	}

	b := &Browser{}
	a := &announcer{nvda: nvdaOf(b)}
	if got, want := open(a, panelDocumentFormatting), []string{
		"NVDA Settings: Document Formatting (normal configuration)", "dialog",
		"Document Formatting", "property page", "The following options control the types of document formatting reported by NVDA.",
		"Font", "grouping", "Font name", "check box", "not checked", "Alt plus F",
	}; !reflect.DeepEqual(got, want) {
		t.Errorf("open: %q, want %q", got, want)
	}
	d := a.nvda.settingsPanel
	for range 2 {
		step(a, "Tab")
	}
	if got, want := step(a, "ArrowDown"), []string{"Speech"}; !reflect.DeepEqual(got, want) {
		t.Errorf("font attributes ArrowDown: %q, want %q", got, want)
	}
	// Line indentation off: its Ignore blank lines check box is disabled,
	// so Tab passes it.
	for d.ctls[d.focus].label != "Line &indentation reporting:" {
		step(a, "Tab")
	}
	if got, want := step(a, "Tab"), []string{"Paragraph indentation", "check box", "not checked", "Alt plus P"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Tab past the disabled check box: %q, want %q", got, want)
	}
	for d.ctls[d.focus].label != "Arti&cles" {
		step(a, "Tab")
	}
	if got, want := step(a, "Space"), []string{"checked"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Space: %q, want %q", got, want)
	}
	if a.nvda.settings.ReportArticles {
		t.Error("articles on before OK")
	}
	saveAndClose(a)
	if a.nvda.settingsPanel != nil {
		t.Fatal("still open after Enter")
	}
	s := a.nvda.settings
	if !s.ReportArticles || !s.ReportFontAttributes {
		t.Errorf("after OK: articles %v, font attributes %v, want both on", s.ReportArticles, s.ReportFontAttributes)
	}
	want := preset.NVDADefaults()
	want.ReportArticles, want.ReportFontAttributes = true, true
	if !reflect.DeepEqual(s, want) {
		t.Errorf("OK changed more than the controls changed: %+v", s)
	}

	// Escape drops the changes. Report tooltips comes first, off.
	open(a, panelObjectPresentation)
	if got, want := step(a, "Space"), []string{"checked"}; !reflect.DeepEqual(got, want) {
		t.Errorf("object presentation Space: %q, want %q", got, want)
	}
	// Focus mode with an announced element, so closing needs no page.
	a.last = &preset.FocusedElement{}
	settingsPanelKeyPressed(a, &vbuf{}, parseKey("Escape"))
	if a.nvda.settingsPanel != nil {
		t.Error("still open after Escape")
	}
	if preset.NVDAInertOf(a.nvda.settings, preset.NVDAReportTooltips) != 0 {
		t.Error("Escape saved the change")
	}

	// Report notifications is ReportHelpBalloons (notifications.go), on by
	// default: Alt+N unchecks it, OK saves it.
	open(a, panelObjectPresentation)
	if got, want := step(a, "Alt+N"), []string{"Report notifications", "check box", "not checked", "Alt plus N"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Alt+N: %q, want %q", got, want)
	}
	saveAndClose(a)
	if a.nvda.settings.ReportHelpBalloons {
		t.Error("Report notifications still on after Alt+N and OK")
	}
	a.nvda.settings.ReportHelpBalloons = true

	// The Mouse panel's audio coordinates check boxes are
	// AudioCoordinatesOnMouseMove and AudioCoordinatesDetectBrightness
	// (mouse.go), off by default: Alt+P and Alt+B check them, OK saves them.
	open(a, panelMouse)
	if got, want := step(a, "Alt+P"), []string{"Play audio coordinates when mouse moves", "check box", "checked", "Alt plus P"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Alt+P: %q, want %q", got, want)
	}
	if got, want := step(a, "Alt+B"), []string{"Brightness controls audio coordinates volume", "check box", "checked", "Alt plus B"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Alt+B: %q, want %q", got, want)
	}
	saveAndClose(a)
	if s := a.nvda.settings; !s.AudioCoordinatesOnMouseMove || !s.AudioCoordinatesDetectBrightness {
		t.Errorf("after Alt+P, Alt+B and OK: audio coordinates %v, brightness %v; want both on", s.AudioCoordinatesOnMouseMove, s.AudioCoordinatesDetectBrightness)
	}
	a.nvda.settings.AudioCoordinatesOnMouseMove, a.nvda.settings.AudioCoordinatesDetectBrightness = false, false

	// A shared access key moves focus from control to control, the
	// categories list ("&Categories:") included.
	open(a, panelDocumentFormatting)
	var seen []string
	for range 5 {
		step(a, "Alt+C")
		d := a.nvda.settingsPanel
		if d.focus == panelCategories {
			seen = append(seen, categoriesLabel)
			continue
		}
		seen = append(seen, d.ctls[d.focus].label)
	}
	if want := []string{"&Colors", "Arti&cles", "&Clickable", categoriesLabel, "&Colors"}; !reflect.DeepEqual(seen, want) {
		t.Errorf("Alt+C: %q, want %q", seen, want)
	}
	if a.nvda.settings.ReportColor != preset.NVDADefaults().ReportColor {
		t.Error("a shared access key toggled a check box")
	}
	a.nvda.settingsPanel = nil

	// Browse mode: the spin controls.
	if got, want := open(a, panelBrowseMode), []string{
		"NVDA Settings: Browse Mode (normal configuration)", "dialog", "Browse Mode", "property page",
		"Maximum number of characters on one line", "spin button", "100", "Alt plus M",
	}; !reflect.DeepEqual(got, want) {
		t.Errorf("browse mode open: %q, want %q", got, want)
	}
	// NVDA's report commands, at the focused control (globalCommands run
	// in NVDA's own wx dialog): NVDA+T the dialog's title (_getDialogTitle),
	// NVDA+Tab the control (a query: its role and "focused"), NVDA+Up arrow
	// and NVDA+Shift+Up arrow the spin control's edit, its number selected
	// as focus selects it. They change nothing.
	reports := []struct{ key, what string }{
		{"NVDA+t", "NVDA Settings: Browse Mode (normal configuration)"},
		{"NVDA+Tab", "Maximum number of characters on one line|spin button|100|focused|Alt plus M"},
		{"NVDA+ArrowUp", "100"},
		{"NVDA+Shift+ArrowUp", "100 selected"},
	}
	for _, r := range reports {
		if got, want := step(a, r.key), strings.Split(r.what, "|"); !reflect.DeepEqual(got, want) {
			t.Errorf("browse mode %s: %q, want %q", r.key, got, want)
		}
	}
	// Pressed twice, NVDA+T spells the title.
	a.nvda.repeats = 1
	if got := step(a, "NVDA+t"); len(got) < 4 || got[0] != higherPitchMark || got[1] != "N" || got[2] != higherPitchMark || got[3] != "V" {
		t.Errorf("browse mode NVDA+T twice: %q, want the title spelled", got)
	}
	a.nvda.repeats = 0
	// In on-demand speech mode too (speakOnDemand).
	a.nvda.speech = preset.NVDASpeechOnDemand
	if got, want := step(a, "NVDA+t"), []string{"NVDA Settings: Browse Mode (normal configuration)"}; !reflect.DeepEqual(got, want) {
		t.Errorf("on-demand NVDA+T: %q, want %q", got, want)
	}
	a.nvda.speech = preset.NVDASpeechTalk
	// Other NVDA keys (NVDA+Space: no tree interceptor) do nothing.
	if got := step(a, "NVDA+Space"); len(got) != 0 {
		t.Errorf("NVDA+Space: %q, want nothing", got)
	}
	if d := a.nvda.settingsPanel; d == nil || d.vals[d.focus] != 100 {
		t.Fatal("a report command changed the dialog")
	}
	if got, want := step(a, "ArrowUp"), []string{"101"}; !reflect.DeepEqual(got, want) {
		t.Errorf("spin ArrowUp: %q, want %q", got, want)
	}
	step(a, "Tab")
	for _, k := range []string{"9", "9", "9"} {
		step(a, k)
	}
	for d := a.nvda.settingsPanel; d.ctls[d.focus].label != "Automatic focus mode for focus changes"; {
		step(a, "Tab")
	}
	if got, want := step(a, "Space"), []string{"not checked"}; !reflect.DeepEqual(got, want) {
		t.Errorf("auto pass-through Space: %q, want %q", got, want)
	}
	if got, want := step(a, "Shift+Tab"), []string{"Include layout tables", "check box", "not checked", "Alt plus A"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Shift+Tab: %q, want %q", got, want)
	}
	saveAndClose(a)
	s = a.nvda.settings
	if s.MaxLineLength != 101 || s.LinesPerPage != 150 || s.AutoPassThroughOnFocusChange {
		t.Errorf("after OK: max line length %d, lines per page %d (999 kept in range), auto pass-through %v", s.MaxLineLength, s.LinesPerPage, s.AutoPassThroughOnFocusChange)
	}
	// The line length goes down to 0 (NVDA 2027.2's min=0): no limit,
	// NVDAMaxLineLengthUnbounded, and below it the spin control stops.
	a.nvda.settings.MaxLineLength = 1
	open(a, panelBrowseMode)
	if got, want := step(a, "ArrowDown"), []string{"0"}; !reflect.DeepEqual(got, want) {
		t.Errorf("spin ArrowDown to 0: %q, want %q", got, want)
	}
	if got := step(a, "ArrowDown"); len(got) != 0 {
		t.Errorf("spin ArrowDown below 0: %q, want nothing", got)
	}
	saveAndClose(a)
	if s := a.nvda.settings; s.MaxLineLength != preset.NVDAMaxLineLengthUnbounded {
		t.Errorf("after OK at 0: max line length %d, want %d (no limit)", s.MaxLineLength, preset.NVDAMaxLineLengthUnbounded)
	}
	if got := open(a, panelBrowseMode); len(got) < 7 || got[6] != "0" {
		t.Errorf("reopened with no limit: %q, want the spin control at 0", got)
	}
	saveAndClose(a)
	if s := a.nvda.settings; s.MaxLineLength != preset.NVDAMaxLineLengthUnbounded {
		t.Errorf("reopened and saved: max line length %d, want %d", s.MaxLineLength, preset.NVDAMaxLineLengthUnbounded)
	}
	// Keep search history (virtualBuffers.findHistory), a FeatureFlagCombo:
	// Default (Enabled), Disabled, Enabled, each saved as itself.
	open(a, panelBrowseMode)
	if got, want := step(a, "Alt+K"), []string{"Keep search history", "combo box", "Default (Enabled)", "collapsed", "Alt plus K"}; !reflect.DeepEqual(got, want) {
		t.Errorf("keep search history: %q, want %q", got, want)
	}
	if got, want := step(a, "ArrowDown"), []string{"Disabled"}; !reflect.DeepEqual(got, want) {
		t.Errorf("keep search history ArrowDown: %q, want %q", got, want)
	}
	saveAndClose(a)
	if s := a.nvda.settings; s.FindHistory || preset.NVDAFindHistory(s) != preset.NVDABoolFlagDisabled {
		t.Errorf("search history after choosing Disabled: %v, %q", s.FindHistory, preset.NVDAFindHistory(s))
	}
	open(a, panelBrowseMode)
	step(a, "Alt+K")
	step(a, "End")
	saveAndClose(a)
	if s := a.nvda.settings; !s.FindHistory || preset.NVDAFindHistory(s) != preset.NVDABoolFlagEnabled {
		t.Errorf("search history after choosing Enabled: %v, %q", s.FindHistory, preset.NVDAFindHistory(s))
	}
	open(a, panelBrowseMode)
	if got, want := step(a, "Alt+K"), []string{"Keep search history", "combo box", "Enabled", "collapsed", "Alt plus K"}; !reflect.DeepEqual(got, want) {
		t.Errorf("keep search history reopened: %q, want %q", got, want)
	}
	step(a, "Home")
	saveAndClose(a)
	if s := a.nvda.settings; !s.FindHistory || preset.NVDAFindHistory(s) != preset.NVDABoolFlagDefault {
		t.Errorf("search history after choosing Default: %v, %q", s.FindHistory, preset.NVDAFindHistory(s))
	}

	// Speech (NVDA+Control+V): the voice panel's controls, the dialog and
	// the property page as the other panels have them.
	a = &announcer{nvda: nvdaOf(&Browser{}), last: &preset.FocusedElement{}} // focus mode: closing needs no page
	// It opens on the Synthesizer group's read-only edit (the synthesizer's
	// description, "OneCore" read "One Core" through NVDA's builtin
	// dictionary).
	if got, want := open(a, panelSpeech), []string{
		"NVDA Settings: Speech (normal configuration)", "dialog", "Speech", "property page",
		"Synthesizer", "grouping", "edit", "read only", "multi line", "Windows One Core voices",
	}; !reflect.DeepEqual(got, want) {
		t.Errorf("speech open: %q, want %q", got, want)
	}
	if got, want := step(a, "Alt+L"), []string{"Punctuation slash symbol level:", "combo box", "some", "collapsed", "Alt plus L"}; !reflect.DeepEqual(got, want) {
		t.Errorf("speech Alt+L: %q, want %q", got, want)
	}
	step(a, "ArrowDown")
	if got, want := step(a, "Tab"), []string{"Trust voice's language when processing characters and symbols", "check box", "checked"}; !reflect.DeepEqual(got, want) {
		t.Errorf("speech trust voice's language: %q, want %q", got, want)
	}
	// Unicode normalization disabled: Report 'Normalized' is too.
	if got, want := step(a, "Tab"), []string{"Unicode normalization", "combo box", "Default (Enabled)", "collapsed", "Alt plus Z"}; !reflect.DeepEqual(got, want) {
		t.Errorf("speech normalization: %q, want %q", got, want)
	}
	step(a, "ArrowDown")
	if got, want := step(a, "Tab"), []string{"Say all reads by", "combo box", "Default (Sentence where possible)", "collapsed"}; !reflect.DeepEqual(got, want) {
		t.Errorf("speech say all: %q, want %q", got, want)
	}
	if got, want := step(a, "Tab"), []string{"Extra dictionaries for character and symbol processing:", "list", "Alt plus X",
		"Unicode Consortium data (including emoji)", "check box", "checked"}; !reflect.DeepEqual(got, want) {
		t.Errorf("speech Tab past Report 'Normalized': %q, want %q", got, want)
	}
	step(a, "Space")
	// Unchecking talk asks first; No checks it again.
	step(a, "Alt+M")
	step(a, "ArrowDown")
	step(a, "ArrowDown")
	if got, want := step(a, "Space"), []string{"not checked", "Warning", "dialog",
		"You did not choose Talk as one of your speech mode options. Please note that this may result in no speech output at all. Are you sure you want to continue?",
		"Yes", "button"}; !reflect.DeepEqual(got, want) {
		t.Errorf("unchecking talk: %q, want %q", got, want)
	}
	// In the message box, NVDA's report commands answer at its button,
	// NVDA+T with the box's title.
	if got, want := step(a, "NVDA+t"), []string{"Warning"}; !reflect.DeepEqual(got, want) || a.nvda.settingsPanel.msg == nil {
		t.Errorf("message box NVDA+T: %q, want %q, the box still open", got, want)
	}
	if got, want := step(a, "NVDA+Tab"), []string{"Yes", "button", "focused"}; !reflect.DeepEqual(got, want) {
		t.Errorf("message box NVDA+Tab: %q, want %q", got, want)
	}
	step(a, "Tab")
	if got, want := step(a, "Enter"), []string{"NVDA Settings: Speech (normal configuration)", "dialog", "Speech", "property page",
		"Modes available in the Cycle speech mode command:", "list", "Alt plus M", "talk", "check box", "checked"}; !reflect.DeepEqual(got, want) {
		t.Errorf("No: %q, want %q", got, want)
	}
	// Fewer than two modes: OK shows why, and saves nothing.
	for _, k := range []string{"Home", "Space", "ArrowDown", "Space"} {
		step(a, k)
	}
	step(a, "End")
	step(a, "Space")
	if got, want := step(a, "Enter"), []string{"Invalid configuration", "dialog",
		"At least two speech modes have to be checked. Category: Speech Option: Modes available in the Cycle speech mode command",
		"OK", "button"}; !reflect.DeepEqual(got, want) || a.nvda.settingsPanel == nil {
		t.Errorf("OK with one mode: %q, want %q", got, want)
	}
	step(a, "Enter")
	step(a, "Space") // on-demand checked again
	saveAndClose(a)
	s = a.nvda.settings
	if s.SymbolLevel != preset.NVDASymbolMost || s.UnicodeNormalization || s.CLDRSymbols {
		t.Errorf("speech after OK: symbol level %q, normalization %v, CLDR %v", s.SymbolLevel, s.UnicodeNormalization, s.CLDRSymbols)
	}
	if want := []preset.NVDASpeechMode{preset.NVDASpeechTalk, preset.NVDASpeechOnDemand}; !reflect.DeepEqual(a.nvda.speechCycle, want) {
		t.Errorf("speech modes after OK: %q, want %q", a.nvda.speechCycle, want)
	}
	// "Count repeated symbols from (0 = off)": 0 to 100, at 4; 1 refused
	// (VoiceSettingsPanel.isValid, before the speech modes), 0 saved as
	// NVDASymbolRepeatAnnounceOff.
	open(a, panelSpeech)
	for d := a.nvda.settingsPanel; d.ctls[d.focus].label != repeatedSymbolsLabel; {
		step(a, "Tab")
	}
	for _, want := range []string{"3", "2", "1"} {
		if got := step(a, "ArrowDown"); !reflect.DeepEqual(got, []string{want}) {
			t.Errorf("repeated symbols ArrowDown: %q, want %q", got, want)
		}
	}
	if got, want := step(a, "Enter"), []string{"Invalid configuration", "dialog",
		// At the symbol level most, set above.
		`Count repeated symbols from must be 0 left paren(off right paren), or 2 or more. Category colon: quote Speech quote Option colon: quote Count repeated symbols from left paren(0 equals off right paren) quote`,
		"OK", "button"}; !reflect.DeepEqual(got, want) || a.nvda.settingsPanel == nil {
		t.Errorf("OK at 1: %q, want %q", got, want)
	}
	step(a, "Enter")
	if got := step(a, "ArrowDown"); !reflect.DeepEqual(got, []string{"0"}) {
		t.Errorf("repeated symbols ArrowDown to 0: %q", got)
	}
	saveAndClose(a)
	if s := a.nvda.settings; s.SymbolRepeatAnnounceThreshold != preset.NVDASymbolRepeatAnnounceOff {
		t.Errorf("after OK at 0: repeated symbols %d, want %d (off)", s.SymbolRepeatAnnounceThreshold, preset.NVDASymbolRepeatAnnounceOff)
	}
	// Audio (NVDA+Control+U): its ducking mode and sound split state are
	// those NVDA+Shift+D and NVDA+Alt+S cycle; an empty sound split modes
	// list can't be saved (AudioPanel.isValid); the modes saved are those
	// NVDA+Alt+S cycles through. A fresh NVDA, at the default symbol level.
	{
		a := &announcer{nvda: nvdaOf(&Browser{}), last: &preset.FocusedElement{}}
		cycleDucking(nil, a.nvda)
		cycleSoundSplit(nil, a.nvda) // NVDA on the left and applications on the right
		kind, ok := settingsPanelKey(parseKey("NVDA+Control+U"))
		if !ok || kind != panelAudio {
			t.Fatalf("NVDA+Control+U opens %v (%v), want the Audio panel", kind, ok)
		}
		if got, want := open(a, kind), []string{"NVDA Settings: Audio (normal configuration)", "dialog", "Audio", "property page",
			"Audio output device:", "combo box", "Default output device", "collapsed", "Alt plus D"}; !reflect.DeepEqual(got, want) {
			t.Errorf("NVDA+Control+U: %q, want %q", got, want)
		}
		if got := step(a, "ArrowDown"); len(got) != 0 {
			t.Errorf("output device ArrowDown: %q, want nothing (one device)", got)
		}
		if got, want := step(a, "Tab"), []string{"Audio ducking mode:", "combo box", "Duck when outputting speech and sounds", "collapsed", "Alt plus U"}; !reflect.DeepEqual(got, want) {
			t.Errorf("Tab to ducking: %q, want %q", got, want)
		}
		if got, want := step(a, "ArrowDown"), []string{"Always duck"}; !reflect.DeepEqual(got, want) {
			t.Errorf("ducking ArrowDown: %q, want %q", got, want)
		}
		if got, want := step(a, "Alt+S"), []string{"Sound split mode:", "combo box", "NVDA on the left and applications on the right", "collapsed", "Alt plus S"}; !reflect.DeepEqual(got, want) {
			t.Errorf("Alt+S: %q, want %q", got, want)
		}
		if got, want := step(a, "End"), []string{"NVDA in both channels and applications on the right"}; !reflect.DeepEqual(got, want) {
			t.Errorf("sound split End: %q, want %q", got, want)
		}
		if got, want := step(a, "Tab"), []string{"Modes available in the Cycle sound split mode' command:", "list", "Alt plus M",
			"Sound split disabled", "check box", "checked"}; !reflect.DeepEqual(got, want) {
			t.Errorf("Tab to the sound split modes: %q, want %q", got, want)
		}
		// Unchecked all: OK refuses.
		for _, k := range []string{"Space", "ArrowDown", "ArrowDown", "Space", "ArrowDown", "Space"} {
			step(a, k)
		}
		if got, want := step(a, "Enter"), []string{"Invalid configuration", "dialog",
			"At least one sound split mode has to be checked. Category: Audio Option: Modes available in the Cycle sound split mode' command",
			"OK", "button"}; !reflect.DeepEqual(got, want) || a.nvda.settingsPanel == nil {
			t.Errorf("OK with no sound split mode: %q, want %q", got, want)
		}
		step(a, "Enter")
		step(a, "End")
		step(a, "Space") // NVDA in both channels and applications on the right
		step(a, "ArrowUp")
		step(a, "Space") // NVDA in both channels and applications on the left
		if m, _ := invalidPanel(nil, a.nvda.settingsPanel); m != nil {
			t.Errorf("two sound split modes checked: %q", m.text)
		}
		saveAndClose(a)
		if au := a.nvda.audio; au.ducking != 2 || au.soundSplit != 7 || soundSplitModesOf(au) != 1<<6|1<<7 {
			t.Errorf("audio after OK: %+v, want Always duck, the last state, modes 6 and 7", au)
		}
		for _, want := range []string{"NVDA in both channels and applications on the left", "NVDA in both channels and applications on the right"} {
			if got := cycleSoundSplit(nil, a.nvda); got != want {
				t.Errorf("NVDA+Alt+S after OK: %q, want %q", got, want)
			}
		}
		// Reopened, the panel shows the state the keys left.
		cycleDucking(nil, a.nvda) // No ducking
		open(a, panelAudio)
		if d := a.nvda.settingsPanel; valueOf(d, "Audio d&ucking mode:") != 0 || valueOf(d, "&Sound split mode:") != 7 ||
			valueOf(d, soundSplitModesLabel) != 1<<6|1<<7 {
			t.Errorf("reopened: ducking %d, sound split %d, modes %b", valueOf(d, "Audio d&ucking mode:"), valueOf(d, "&Sound split mode:"), valueOf(d, soundSplitModesLabel))
		}
		settingsPanelKeyPressed(a, &vbuf{}, parseKey("Escape"))
		// The default modes, checked again, are kept as NVDA's default, so the
		// state equals the factory one.
		au := a.nvda.audio
		setSoundSplitModes(&au, defaultSoundSplitModes)
		if au.splitModes != 0 {
			t.Errorf("default sound split modes kept as %b, want 0", au.splitModes)
		}
		// NVDA+Control+W: the Magnifier panel, none of its controls simulated.
		kind, ok = settingsPanelKey(parseKey("NVDA+Control+W"))
		if !ok || kind != panelMagnifier {
			t.Fatalf("NVDA+Control+W opens %v (%v), want the Magnifier panel", kind, ok)
		}
		if got, want := open(a, kind), []string{"NVDA Settings: Magnifier (normal configuration)", "dialog",
			"Categories:", "list", "Alt plus C", "Magnifier", "7 of 20"}; !reflect.DeepEqual(got, want) {
			t.Errorf("NVDA+Control+W: %q, want %q", got, want)
		}
		settingsPanelKeyPressed(a, &vbuf{}, parseKey("Escape"))
		if _, ok := settingsPanelKey(parseKey("NVDA+Control+S")); ok {
			t.Error("NVDA+Control+S opens the settings dialog, want the Select Synthesizer dialog's key")
		}
	}

	// Unicode normalization's Enabled is saved, and shown again, as itself,
	// not as Default (Enabled).
	open(a, panelSpeech)
	if got, want := step(a, "Alt+Z"), []string{"Unicode normalization", "combo box", "Disabled", "collapsed", "Alt plus Z"}; !reflect.DeepEqual(got, want) {
		t.Errorf("speech normalization after OK: %q, want %q", got, want)
	}
	step(a, "ArrowDown")
	saveAndClose(a)
	if s := a.nvda.settings; !s.UnicodeNormalization || preset.NVDAUnicodeNormalization(s) != preset.NVDABoolFlagEnabled {
		t.Errorf("normalization after choosing Enabled: %v, %q", s.UnicodeNormalization, preset.NVDAUnicodeNormalization(s))
	}
	open(a, panelSpeech)
	if got, want := step(a, "Alt+Z"), []string{"Unicode normalization", "combo box", "Enabled", "collapsed", "Alt plus Z"}; !reflect.DeepEqual(got, want) {
		t.Errorf("speech normalization reopened: %q, want %q", got, want)
	}
	step(a, "Home")
	saveAndClose(a)
	if s := a.nvda.settings; !s.UnicodeNormalization || preset.NVDAUnicodeNormalization(s) != preset.NVDABoolFlagDefault {
		t.Errorf("normalization after choosing Default: %v, %q", s.UnicodeNormalization, preset.NVDAUnicodeNormalization(s))
	}

	// The speech dictionaries check list is speech.speechDictionaries:
	// unchecking the default dictionary saves it unused, the voice's still
	// used; checked again, both.
	open(a, panelSpeech)
	if got, want := step(a, "Alt+E"), []string{"Speech dictionaries colon:", "list", "Alt plus E", "Default Dictionary", "check box", "checked"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Alt+E: %q, want %q", got, want)
	}
	if got, want := step(a, "Space"), []string{"not checked"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Space on the default dictionary: %q, want %q", got, want)
	}
	saveAndClose(a)
	if s := a.nvda.settings; s.UseDefaultDictionary || !s.UseVoiceDictionary {
		t.Errorf("default dictionary unchecked: default %v, voice %v", s.UseDefaultDictionary, s.UseVoiceDictionary)
	}
	open(a, panelSpeech)
	step(a, "Alt+E")
	step(a, "Space")
	saveAndClose(a)
	if s := a.nvda.settings; !s.UseDefaultDictionary || !s.UseVoiceDictionary {
		t.Errorf("default dictionary checked again: default %v, voice %v", s.UseDefaultDictionary, s.UseVoiceDictionary)
	}

	// Keyboard (NVDA+Control+K): the layout, a check list of modifier keys
	// (each can be unchecked), typing echo. The symbol level just
	// saved, most, is NVDA's at once.
	if got, want := open(a, panelKeyboard), []string{
		"NVDA Settings colon: Keyboard left paren(normal configuration right paren)", "dialog", "Keyboard", "property page",
		"Keyboard layout colon:", "combo box", "desktop", "collapsed", "Alt plus K",
	}; !reflect.DeepEqual(got, want) {
		t.Errorf("keyboard open: %q, want %q", got, want)
	}
	a.nvda.settings.SymbolLevel = preset.NVDASymbolSome
	step(a, "ArrowDown")
	if got, want := step(a, "Tab"), []string{"Select NVDA Modifier Keys", "list", "Alt plus S", "caps lock", "check box", "not checked"}; !reflect.DeepEqual(got, want) {
		t.Errorf("keyboard modifiers: %q, want %q", got, want)
	}
	step(a, "Space")
	if got, want := step(a, "ArrowDown"), []string{"numpad insert", "check box", "checked"}; !reflect.DeepEqual(got, want) {
		t.Errorf("keyboard modifiers ArrowDown: %q, want %q", got, want)
	}
	if got, want := step(a, "Space"), []string{"not checked"}; !reflect.DeepEqual(got, want) || a.nvda.settingsPanel.vals[1] != 0b101 {
		t.Errorf("numpad insert unchecked: %q, want %q, value %03b", got, want, a.nvda.settingsPanel.vals[1])
	}
	if got, want := step(a, "ArrowDown"), []string{"insert", "check box", "checked"}; !reflect.DeepEqual(got, want) {
		t.Errorf("keyboard modifiers ArrowDown to insert: %q, want %q", got, want)
	}
	if got, want := step(a, "Space"), []string{"not checked"}; !reflect.DeepEqual(got, want) || a.nvda.settingsPanel.vals[1] != 0b001 {
		t.Errorf("insert unchecked: %q, want %q, value %03b", got, want, a.nvda.settingsPanel.vals[1])
	}
	// None checked: OK refuses (isValid, #2871), and the dialog stays open.
	for _, k := range []string{"ArrowUp", "ArrowUp", "Space"} {
		step(a, k)
	}
	if got, want := step(a, "Enter"), []string{"Invalid configuration", "dialog",
		"At least one key must be used as the NVDA key. Category: Keyboard Option: Select NVDA Modifier Keys",
		"OK", "button"}; !reflect.DeepEqual(got, want) || a.nvda.settingsPanel == nil {
		t.Errorf("OK with no NVDA key: %q, want %q", got, want)
	}
	if s := a.nvda.settings; !s.NumpadInsertNVDAKey || !s.InsertNVDAKey || s.CapsLockNVDAKey {
		t.Errorf("OK refused, yet the NVDA keys changed: %+v", s)
	}
	step(a, "Enter")
	step(a, "Space") // Caps Lock
	step(a, "End")
	step(a, "Space") // and Insert: the NVDA keys
	if got, want := step(a, "Alt+C"), []string{"Speak typed characters:", "combo box", "Only in edit controls", "collapsed", "Alt plus C"}; !reflect.DeepEqual(got, want) {
		t.Errorf("keyboard Alt+C: %q, want %q", got, want)
	}
	if got, want := step(a, "ArrowUp"), []string{"Off"}; !reflect.DeepEqual(got, want) {
		t.Errorf("typed characters ArrowUp: %q, want %q", got, want)
	}
	saveAndClose(a)
	if s := a.nvda.settings; s.SpeakTypedCharacters != preset.NVDAEchoOff || !s.CapsLockNVDAKey || s.NumpadInsertNVDAKey || !s.InsertNVDAKey || a.nvda.layout != preset.NVDAKeyboardLaptop {
		t.Errorf("keyboard after OK: typed characters %q, Caps Lock %v, numpad Insert %v, Insert %v, layout %q",
			s.SpeakTypedCharacters, s.CapsLockNVDAKey, s.NumpadInsertNVDAKey, s.InsertNVDAKey, a.nvda.layout)
	}
	a.nvda.settings.NumpadInsertNVDAKey = true
	// With spelling errors not reported, their sound is disabled.
	a.nvda.settings.ReportSpellingErrors = false
	open(a, panelKeyboard)
	for d := a.nvda.settingsPanel; d.focus != panelOK; {
		if d.focus >= 0 && d.ctls[d.focus].label == "Play sound for &spelling errors while typing" {
			t.Error("Tab reached the spelling errors sound with spelling errors off")
		}
		step(a, "Tab")
	}
	settingsPanelKeyPressed(a, &vbuf{}, parseKey("Escape"))
	a.nvda.settings.ReportSpellingErrors = true

	// Mouse (NVDA+Control+M), then the categories list: Shift+Tab from the
	// first control, arrows choosing a panel, whose title the dialog takes
	// without saying it again.
	if got, want := open(a, panelMouse), []string{
		"NVDA Settings: Mouse (normal configuration)", "dialog", "Mouse", "property page",
		"Report mouse shape changes", "check box", "not checked", "Alt plus S",
	}; !reflect.DeepEqual(got, want) {
		t.Errorf("mouse open: %q, want %q", got, want)
	}
	if got, want := step(a, "Tab"), []string{"Enable mouse tracking", "check box", "checked", "Alt plus T"}; !reflect.DeepEqual(got, want) {
		t.Errorf("mouse Tab: %q, want %q", got, want)
	}
	step(a, "Tab")
	if got, want := step(a, "ArrowLeft"), []string{"line"}; !reflect.DeepEqual(got, want) {
		t.Errorf("text unit ArrowLeft: %q, want %q", got, want)
	}
	step(a, "Shift+Tab")
	step(a, "Shift+Tab")
	if got, want := step(a, "Shift+Tab"), []string{"Categories:", "list", "Alt plus C", "Mouse", "9 of 20"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Shift+Tab to the categories: %q, want %q", got, want)
	}
	if got, want := step(a, "ArrowDown"), []string{"Review Cursor", "10 of 20"}; !reflect.DeepEqual(got, want) {
		t.Errorf("categories ArrowDown: %q, want %q", got, want)
	}
	if got, want := step(a, "Tab"), []string{"Review Cursor", "property page", "Follow system focus", "check box", "checked", "Alt plus F"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Tab into Review Cursor: %q, want %q", got, want)
	}
	step(a, "Space")
	step(a, "Tab")
	step(a, "Tab")
	if got, want := step(a, "Tab"), []string{"Simple review mode", "check box", "checked", "Alt plus S"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Tab to Simple review mode: %q, want %q", got, want)
	}
	if got, want := step(a, "Space"), []string{"not checked"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Space on Simple review mode: %q, want %q", got, want)
	}
	// Control+Tab: the next panel, Input Composition (InputCompositionPanel),
	// its five check boxes, all checked by default.
	if got, want := step(a, "Control+Tab"), []string{"Input Composition", "property page", "Automatically report all available candidates", "check box", "checked", "Alt plus C"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Control+Tab: %q, want %q", got, want)
	}
	if got, want := step(a, "Space"), []string{"not checked"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Space on Automatically report all available candidates: %q, want %q", got, want)
	}
	for _, want := range [][]string{
		{"Announce selected candidate", "check box", "checked", "Alt plus S"},
		{"Always include short character description when announcing candidates", "check box", "checked", "Alt plus D"},
		{"Report changes to the reading string", "check box", "checked", "Alt plus R"},
		{"Report changes to the composition string", "check box", "checked", "Alt plus C"},
	} {
		if got := step(a, "Tab"); !reflect.DeepEqual(got, want) {
			t.Errorf("Tab on Input Composition: %q, want %q", got, want)
		}
	}
	if got, want := step(a, "Space"), []string{"not checked"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Space on Report changes to the composition string: %q, want %q", got, want)
	}
	for range 5 {
		step(a, "Shift+Tab")
	}
	for range 4 {
		step(a, "ArrowDown")
	}
	if got, want := step(a, "Tab"), []string{"Document Navigation", "property page", "Paragraph style:", "combo box", "Default (Handled by application)", "collapsed", "Alt plus P"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Tab into Document Navigation: %q, want %q", got, want)
	}
	step(a, "ArrowDown")
	if got, want := step(a, "ArrowDown"), []string{"Single line break"}; !reflect.DeepEqual(got, want) {
		t.Errorf("paragraph style ArrowDown: %q, want %q", got, want)
	}
	if d := a.nvda.settingsPanel; d.kind != panelDocumentNavigation || settingsControlElement(nil, d).Context[0].Name != "NVDA Settings: Document Navigation (normal configuration)" {
		t.Errorf("dialog on %v, titled %q", d.kind, settingsControlElement(nil, d).Context[0].Name)
	}
	saveAndClose(a)
	s = a.nvda.settings
	if s.MouseTextUnit != preset.NVDAMouseLine || s.FollowFocus || s.SimpleReviewMode || s.ParagraphStyle != preset.NVDAParagraphSingleLineBreak {
		t.Errorf("after OK on four panels: text unit %q, follow focus %v, simple review mode %v, paragraph style %q", s.MouseTextUnit, s.FollowFocus, s.SimpleReviewMode, s.ParagraphStyle)
	}
	if s.AutoReportAllCandidates || !s.AnnounceSelectedCandidate || !s.AlwaysIncludeShortCharacterDescriptionInCandidateName ||
		!s.ReportReadingStringChanges || s.ReportCompositionStringChanges {
		t.Errorf("after OK, input composition: all candidates %v, selected %v, descriptions %v, reading %v, composition %v",
			s.AutoReportAllCandidates, s.AnnounceSelectedCandidate, s.AlwaysIncludeShortCharacterDescriptionInCandidateName,
			s.ReportReadingStringChanges, s.ReportCompositionStringChanges)
	}
	// Escape drops every panel's changes.
	open(a, panelMouse)
	step(a, "Space")
	step(a, "Shift+Tab")
	step(a, "ArrowDown")
	step(a, "Tab")
	step(a, "Space")
	a.last = &preset.FocusedElement{}
	settingsPanelKeyPressed(a, &vbuf{}, parseKey("Escape"))
	if s := a.nvda.settings; s.ReportMouseShapeChanges || s.FollowFocus {
		t.Errorf("Escape saved: mouse shape changes %v, follow focus %v", s.ReportMouseShapeChanges, s.FollowFocus)
	}

	// Advanced, the last category: its warning check box (unchecked), the
	// description its warning header and explanation; Restore defaults; the
	// Annotations group disabled until the warning box is checked.
	a = &announcer{nvda: nvdaOf(&Browser{}), last: &preset.FocusedElement{}}
	advanced := func() *settingsPanel {
		t.Helper()
		open(a, panelSpeech)
		step(a, "Shift+Tab")
		if got, want := step(a, "End"), []string{"Advanced", "20 of 20"}; !reflect.DeepEqual(got, want) {
			t.Errorf("categories End: %q, want %q", got, want)
		}
		return a.nvda.settingsPanel
	}
	advanced()
	if got, want := step(a, "Tab"), []string{"Advanced", "property page",
		"Warning! The following settings are for advanced users. Changing them may cause NVDA to function incorrectly. " +
			"Please only change these if you know what you are doing or have been specifically instructed by NVDA developers.",
		"I understand that changing these settings may cause NVDA to function incorrectly.", "check box", "not checked",
	}; !reflect.DeepEqual(got, want) {
		t.Errorf("Tab into Advanced: %q, want %q", got, want)
	}
	if d := a.nvda.settingsPanel; settingsControlElement(nil, d).Context[1].Description !=
		"Warning!\nThe following settings are for advanced users. Changing them may cause NVDA to function incorrectly. "+
			"Please only change these if you know what you are doing or have been specifically instructed by NVDA developers." {
		t.Errorf("Advanced description %q, want the header on its own line", settingsControlElement(nil, d).Context[1].Description)
	}
	if got, want := step(a, "Tab"), []string{"Restore defaults", "button"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Tab to Restore defaults: %q, want %q", got, want)
	}
	if got, want := step(a, "Tab"), []string{"OK", "button"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Tab past the disabled annotations: %q, want %q", got, want)
	}
	step(a, "Shift+Tab")
	step(a, "Shift+Tab")
	if got, want := step(a, "Space"), []string{"checked"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Space on the warning box: %q, want %q", got, want)
	}
	step(a, "Tab")
	// The NVDA Development group's scratchpad check box (its Open developer
	// scratchpad directory button disabled, as the box is unchecked), then
	// the Microsoft UI Automation group's controls, NVDA's options for each.
	for _, c := range []struct {
		key  string
		want []string
	}{
		{"Tab", []string{"NVDA Development", "grouping", "Enable loading custom code from Developer Scratchpad directory", "check box", "not checked"}},
		{"Tab", []string{"Microsoft UI Automation", "grouping", "Registration for UI Automation events and property changes:", "combo box",
			"Automatic (prefer selective)", "collapsed", "Alt plus S"}},
		{"ArrowDown", []string{"Selective"}},
		{"ArrowDown", []string{"Global"}},
		{"Tab", []string{"Use UI Automation to access Microsoft Word document controls", "combo box", "Default (Where suitable)", "collapsed", "Alt plus W"}},
		{"ArrowDown", []string{"Only when necessary"}},
		{"ArrowDown", []string{"Where suitable"}},
		{"ArrowDown", []string{"Always"}},
		{"Tab", []string{"Use UI Automation to access Microsoft Excel spreadsheet controls when available", "check box", "not checked", "Alt plus E"}},
		{"Tab", []string{"Windows Console support:", "combo box", "Automatic (prefer UIA)", "collapsed", "Alt plus O"}},
		{"ArrowDown", []string{"UIA when available"}},
		{"ArrowDown", []string{"Legacy"}},
	} {
		if got := step(a, c.key); !reflect.DeepEqual(got, c.want) {
			t.Errorf("Advanced %s: %q, want %q", c.key, got, c.want)
		}
	}
	// The Chromium combo box, its label's newline spoken as a space, its
	// options NVDA's.
	if got, want := step(a, "Tab"), []string{
		"Use UIA with Microsoft Edge and other Chromium based browsers when available:", "combo box", "Default (Only when necessary)", "collapsed", "Alt plus C",
	}; !reflect.DeepEqual(got, want) {
		t.Errorf("Tab to the UIA with Chromium combo box: %q, want %q", got, want)
	}
	for _, want := range []string{"Only when necessary", "Yes", "No"} {
		if got := step(a, "ArrowDown"); !reflect.DeepEqual(got, []string{want}) {
			t.Errorf("UIA with Chromium ArrowDown: %q, want %q", got, want)
		}
	}
	for range 3 {
		step(a, "ArrowUp")
	}
	if got, want := step(a, "Tab"), []string{"Use enhanced event processing (requires restart)", "combo box", "Default (Enabled)", "collapsed", "Alt plus H"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Tab to enhanced event processing: %q, want %q", got, want)
	}
	for _, want := range []string{"Disabled", "Enabled"} {
		if got := step(a, "ArrowDown"); !reflect.DeepEqual(got, []string{want}) {
			t.Errorf("enhanced event processing ArrowDown: %q, want %q", got, want)
		}
	}
	// Shift+Tab back to the console combo box and the others, set back to
	// their defaults.
	d = a.nvda.settingsPanel
	for _, l := range []string{"Use en&hanced event processing (requires restart)", "Windows C&onsole support:",
		"Use UI Automation to access Microsoft &Word document controls", "Regi&stration for UI Automation events and property changes:"} {
		for d.ctls[d.focus].label != l {
			step(a, "Shift+Tab")
		}
		step(a, "Home")
	}
	for d.ctls[d.focus].label != "Use en&hanced event processing (requires restart)" {
		step(a, "Tab")
	}
	if got, want := step(a, "Tab"), []string{"Annotations", "grouping", "Report has details' for structured annotations", "check box", "checked"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Tab to Report 'has details': %q, want %q", got, want)
	}
	step(a, "Space")
	if got, want := step(a, "Tab"), []string{"Report aria-description always", "check box", "checked"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Tab to Report aria-description always: %q, want %q", got, want)
	}
	step(a, "Space")
	saveAndClose(a)
	if s := a.nvda.settings; s.ReportDetails || s.ReportAriaDescription {
		t.Errorf("Advanced after OK: details %v, aria-description %v, want both off", s.ReportDetails, s.ReportAriaDescription)
	}
	if want := settingsWith(func(s *preset.NVDASettings) { s.ReportDetails, s.ReportAriaDescription = false, false }); !reflect.DeepEqual(a.nvda.settings, *want) {
		t.Errorf("Advanced OK changed more than its controls: %+v", a.nvda.settings)
	}
	// Made again, the warning box is unchecked. Restore defaults (Enter on
	// it, focus staying there, nothing said) sets the annotations back, and
	// OK saves them even with the warning box unchecked
	// (haveConfigDefaultsBeenRestored).
	d = advanced()
	step(a, "Tab")
	step(a, "Tab")
	if got := step(a, "Enter"); len(got) != 0 || a.nvda.settingsPanel == nil || d.ctls[d.focus].label != "Restore defaults" {
		t.Fatalf("Enter on Restore defaults: %q, want nothing, the dialog open on the button", got)
	}
	if valueOf(d, "Report 'has details' for structured annotations") != 1 || valueOf(d, "Report aria-description always") != 1 || d.vals[0] != 0 {
		t.Errorf("after Restore defaults: values %v, want the annotations checked, the warning box not", d.vals)
	}
	saveAndClose(a)
	if s := a.nvda.settings; !s.ReportDetails || !s.ReportAriaDescription {
		t.Errorf("defaults restored with the warning box unchecked: details %v, aria-description %v, want both on", s.ReportDetails, s.ReportAriaDescription)
	}
	// With the warning box checked, they are saved too.
	advanced()
	step(a, "Tab")
	step(a, "Space")
	step(a, "Tab")
	step(a, "Space")
	saveAndClose(a)
	if s := a.nvda.settings; !s.ReportDetails || !s.ReportAriaDescription {
		t.Errorf("defaults restored with the warning box checked: details %v, aria-description %v, want both on", s.ReportDetails, s.ReportAriaDescription)
	}
	// A change made, then the warning box unchecked: OK writes nothing of
	// the panel, and the warning box is never a setting.
	d = advanced()
	step(a, "Tab")
	step(a, "Space")
	for d.ctls[d.focus].label != "Report 'has details' for structured annotations" {
		step(a, "Tab")
	}
	step(a, "Space")
	for d.ctls[d.focus].label != advancedWarningLabel {
		step(a, "Shift+Tab")
	}
	step(a, "Space")
	saveAndClose(a)
	if !reflect.DeepEqual(a.nvda.settings, preset.NVDADefaults()) {
		t.Errorf("Advanced with the warning box unchecked saved: %+v", a.nvda.settings)
	}

	// After the Annotations group, in NVDA's order: the Braille group's
	// Report live regions, the Terminal programs group, the Speech group's
	// "Attempt to cancel speech for expired focus events:", Trim leading
	// silence, the SAPI 4 WASAPI combo box and "Use modern regular expression
	// engine for speech dictionary entries:", the Virtual Buffers group's
	// FeatureFlagCombo, the Editable Text group's caret movement timeout, the
	// Document Formatting group's transparent colors, the Debug logging
	// group's categories and error sound, then the text paragraph regular
	// expression's edit box, its text selected as Tab lands on it.
	d = advanced()
	step(a, "Tab")
	step(a, "Space")
	for d.ctls[d.focus].label != "Report aria-description always" {
		step(a, "Tab")
	}
	for _, c := range []struct {
		key  string
		want []string
	}{
		{"Tab", []string{"Braille", "grouping", "Report live regions:", "combo box", "Default (Enabled)", "collapsed"}},
		{"Tab", []string{"Terminal programs", "grouping", "Speak passwords in all enhanced terminals (may improve performance)", "check box", "not checked", "Alt plus P"}},
		{"Tab", []string{"Use enhanced typed character support in legacy Windows Console when available", "check box", "checked", "Alt plus Y"}},
		{"Tab", []string{"Diff algorithm:", "combo box", "Automatic (prefer Diff Match Patch)", "collapsed", "Alt plus D"}},
		{"ArrowDown", []string{"Diff Match Patch"}},
		{"ArrowDown", []string{"Difflib"}},
		{"ArrowUp", []string{"Diff Match Patch"}},
		{"ArrowUp", []string{"Automatic (prefer Diff Match Patch)"}},
		{"Tab", []string{"Speak new text in Windows Terminal via:", "combo box", "Default (Diffing)", "collapsed"}},
		{"ArrowDown", []string{"Diffing"}},
		{"ArrowDown", []string{"UIA notifications"}},
		{"Home", []string{"Default (Diffing)"}},
		{"Tab", []string{"Speech", "grouping", "Attempt to cancel speech for expired focus events:", "combo box", "Default (Yes)", "collapsed"}},
		{"ArrowDown", []string{"Yes"}},
		{"ArrowDown", []string{"No"}},
		{"Tab", []string{"Trim leading silence in speech audio", "check box", "checked"}},
		{"Tab", []string{"Use WASAPI for SAPI 4 audio output:", "combo box", "Default (Enabled)", "collapsed"}},
		{"Tab", []string{"Use modern regular expression engine for speech dictionary entries:", "combo box", "Default (Disabled)", "collapsed"}},
		{"ArrowDown", []string{"Disabled"}},
		{"ArrowDown", []string{"Enabled"}},
		{"Tab", []string{"Virtual Buffers", "grouping", "Load Chromium virtual buffer when document busy.", "combo box", "Default (Enabled)", "collapsed"}},
		{"ArrowDown", []string{"Disabled"}},
		{"Tab", []string{"Editable Text", "grouping", "Caret movement timeout (in ms)", "spin button", "100"}},
		{"Tab", []string{"Document Formatting", "grouping", "Report transparent color values", "check box", "not checked"}},
		// Its first item selected (Select(0)), its raw name spoken as
		// NVDA's builtin dictionary splits it.
		{"Tab", []string{"Debug logging", "grouping", "Enabled logging categories", "list", "hw Io", "check box", "not checked"}},
		{"ArrowDown", []string{"MSAA", "check box", "not checked"}},
		{"Space", []string{"checked"}},
		{"End", []string{"magnifier", "check box", "not checked"}},
		{"Tab", []string{"Play a sound for logged errors:", "combo box", "Only in NVDA test versions", "collapsed", "Alt plus R"}},
		{"ArrowDown", []string{"Yes"}},
		{"ArrowDown", []string{"No"}},
		{"Home", []string{"Only in NVDA test versions"}},
	} {
		if got := step(a, c.key); !reflect.DeepEqual(got, c.want) {
			t.Errorf("Advanced %s: %q, want %q", c.key, got, c.want)
		}
	}
	got := step(a, "Tab")
	if fe := settingsControlElement(nil, d); len(got) < 3 || !reflect.DeepEqual(got[:2], []string{"Regular expression for text paragraph navigation", "edit"}) ||
		!strings.HasPrefix(got[len(got)-1], "selected ") || *fe.Value != preset.NVDADefaultTextParagraphRegex || !d.editSel {
		t.Errorf("Tab to the regular expression: %q (value %q, selected %v), want its label, edit, its text selected", got, *fe.Value, d.editSel)
	}
	// Backspace over the selected text spells the last character (the caret
	// is at the end), deleting it all; the box is then blank.
	if got, want := step(a, "Backspace"), []string{"right paren"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Backspace over the selected text: %q, want %q", got, want)
	}
	if got, want := step(a, "ArrowDown"), []string{"blank"}; !reflect.DeepEqual(got, want) {
		t.Errorf("ArrowDown in the emptied box: %q, want %q", got, want)
	}
	// Typing replaces the selected text. A pattern that doesn't compile:
	// OK shows isValid's message box, naming the option, and the dialog
	// stays open; Enter closes the box, back in the edit box.
	if got, want := step(a, "["), []string{"left bracket"}; !reflect.DeepEqual(got, want) {
		t.Errorf("typing [: %q, want %q", got, want)
	}
	if got := step(a, "Enter"); a.nvda.settingsPanel == nil || d.msg == nil || len(got) == 0 {
		t.Fatalf("OK with an invalid regular expression: %q, the dialog closed (%v) or no message box", got, a.nvda.settingsPanel == nil)
	}
	if !strings.HasPrefix(d.msg.text, "Failed to compile text paragraph regular expression: ") ||
		!strings.HasSuffix(d.msg.text, "\n\nCategory: \"Advanced\"\nOption: \"Regular expression for text paragraph navigation\"") || d.msg.title != "Invalid configuration" {
		t.Errorf("the message box: %q, %q", d.msg.title, d.msg.text)
	}
	if got := step(a, "Enter"); d.msg != nil || !slices.Contains(got, "Regular expression for text paragraph navigation") || strings.HasPrefix(got[len(got)-1], "selected") {
		t.Errorf("Enter on the message box: %q, want back in the edit box, its text not selected", got)
	}
	if got, want := step(a, "Backspace"), []string{"left bracket"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Backspace: %q, want %q", got, want)
	}
	for _, k := range []string{"e", "n", "d"} {
		step(a, k)
	}
	if got, want := step(a, "ArrowUp"), []string{"end"}; !reflect.DeepEqual(got, want) {
		t.Errorf("ArrowUp in the edit box: %q, want %q", got, want)
	}
	saveAndClose(a)
	if want := settingsWith(func(s *preset.NVDASettings) {
		s.CancelExpiredFocusSpeech, s.LoadChromiumVBufOnBusyState, s.TextParagraphRegex = preset.NVDAExpiredFocusNo, preset.NVDABoolFlagDisabled, "end"
		s.SpeechDictsUseModernRegex = preset.NVDABoolFlagEnabled
		preset.SetNVDAInert(s, preset.NVDADebugLogCategories, 1<<1) // MSAA
	}); !reflect.DeepEqual(a.nvda.settings, *want) {
		t.Errorf("Advanced after OK: %+v", a.nvda.settings)
	}
	// Reopened, the panel shows them; Restore defaults sets them back, the
	// edit box's text too, and OK saves NVDA's defaults.
	d = advanced()
	step(a, "Tab")
	step(a, "Space")
	if valueOf(d, "Attempt to cancel speech for expired focus events:") != 2 || valueOf(d, "Load Chromium virtual buffer when document busy.") != 1 ||
		valueOf(d, "Use modern regular expression engine for speech dictionary entries:") != 2 ||
		valueOf(d, "Enabled logging categories") != 1<<1 ||
		d.texts[ctlIndex(d.ctls, textParagraphRegexLabel)] != "end" {
		t.Errorf("reopened: values %v, texts %q", d.vals, d.texts)
	}
	step(a, "Tab")
	step(a, "Space")
	if valueOf(d, "Attempt to cancel speech for expired focus events:") != 0 || valueOf(d, "Load Chromium virtual buffer when document busy.") != 0 ||
		valueOf(d, "Use modern regular expression engine for speech dictionary entries:") != 0 ||
		valueOf(d, "Enabled logging categories") != 0 ||
		d.texts[ctlIndex(d.ctls, textParagraphRegexLabel)] != preset.NVDADefaultTextParagraphRegex || valueOf(d, "Caret movement timeout (in ms)") != 100 {
		t.Errorf("after Restore defaults: values %v, texts %q", d.vals, d.texts)
	}
	saveAndClose(a)
	if !reflect.DeepEqual(a.nvda.settings, preset.NVDADefaults()) {
		t.Errorf("Restore defaults and OK: %+v, want NVDA's defaults", a.nvda.settings)
	}

	// Windows OCR (UwpOcrPanel): its language, the first Windows OCR has
	// when none is set, and two check boxes, off by default. OK writes all
	// three (onSave), the language too.
	if got, want := open(a, panelWindowsOCR), []string{
		"NVDA Settings: Windows OCR (normal configuration)", "dialog", "Windows OCR", "property page",
		"Recognition language:", "combo box", "English (United States)", "collapsed", "Alt plus L",
	}; !reflect.DeepEqual(got, want) {
		t.Errorf("Windows OCR open: %q, want %q", got, want)
	}
	if got, want := step(a, "Tab"), []string{"Periodically refresh recognized content", "check box", "not checked", "Alt plus R"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Tab to Periodically refresh: %q, want %q", got, want)
	}
	step(a, "Space")
	if got, want := step(a, "Tab"), []string{"Automatically say all on result", "check box", "not checked"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Tab to Automatically say all: %q, want %q", got, want)
	}
	step(a, "Space")
	saveAndClose(a)
	if want := settingsWith(func(s *preset.NVDASettings) {
		s.OCRLanguage, s.OCRAutoRefresh, s.OCRAutoSayAllOnResult = "en-US", true, true
	}); !reflect.DeepEqual(a.nvda.settings, *want) {
		t.Errorf("Windows OCR after OK: %+v", a.nvda.settings)
	}

	testSpeechPanelSynth(t)
	testPrivacyPanel(t)
}

// testSpeechPanelSynth: the Speech panel's Synthesizer group and OneCore's
// settings (VoiceSettingsPanel's driver settings), which are the synth
// settings ring's values and change it at once, Cancel loading them back;
// the Select Synthesizer dialog over it (Enter in the edit, Change...) and on
// its own (NVDA+Control+S); No speech silencing NVDA.
func testSpeechPanelSynth(t *testing.T) {
	a := &announcer{nvda: nvdaOf(&Browser{}), last: &preset.FocusedElement{}} // focus mode: closing needs no page
	step := func(k string) []string {
		t.Helper()
		from := len(a.said)
		settingsPanelKeyPressed(a, &vbuf{}, parseKey(k))
		return preset.NVDASaid(a.said[from:])
	}
	st := a.nvda
	ringOf(st).rate = 60 // NVDA+Control+ArrowUp twice
	openSettingsPanel(a, panelSpeech)
	d := st.settingsPanel
	for _, c := range []struct {
		key  string
		want []string
	}{
		{"Tab", []string{"Change dot dot dot", "button", "Alt plus H"}},
		{"Tab", []string{"Voice:", "combo box", "Microsoft David - English (United States)", "collapsed", "Alt plus V"}},
		{"ArrowDown", []string{"Microsoft Mark - English (United States)"}},
		{"Tab", []string{"Rate:", "slider", "60", "Alt plus R"}},
		{"PageUp", []string{"70"}},
		{"Tab", []string{"Rate boost", "check box", "not checked", "Alt plus T"}},
		{"Space", []string{"checked"}},
		{"Tab", []string{"Pitch:", "slider", "50", "Alt plus P"}},
		{"ArrowUp", []string{"51"}},
		{"Tab", []string{"Volume:", "slider", "50", "Alt plus O"}},
		{"Tab", []string{"Natural pause after punctuation", "check box", "checked"}},
		{"Space", []string{"not checked"}},
		{"Tab", []string{"Automatic language switching (when supported)", "check box", "checked"}},
	} {
		if got := step(c.key); !reflect.DeepEqual(got, c.want) {
			t.Errorf("Speech panel %s: %q, want %q", c.key, got, c.want)
		}
	}
	// Applied at once: the ring has them while the dialog is open.
	want := synthRing{set: true, current: ringInitial, voice: 1, rate: 70, rateBoost: true, pitch: 51, volume: 50, noPunctuationPause: true}
	if st.ring != want {
		t.Errorf("ring with the dialog open: %+v, want %+v", st.ring, want)
	}
	// The voice dictionary follows the voice at once (loadVoiceDict); the
	// panel's check list keeps the name it was made with.
	if got := voiceDictFile(st); got != "oneCore-Microsoft Mark - English (United States).dic" || d.voiceDict != "oneCore-Microsoft David - English (United States).dic" {
		t.Errorf("voice dictionary %q, the panel's %q", got, d.voiceDict)
	}
	// Cancel loads them back (onDiscard's loadSettings).
	step("Escape")
	if want := (synthRing{set: true, current: ringInitial, rate: 60, pitch: 50, volume: 50}); st.ring != want {
		t.Errorf("ring after Cancel: %+v, want %+v", st.ring, want)
	}
	// OK keeps them; the ring then says them.
	openSettingsPanel(a, panelSpeech)
	step("Alt+r")
	step("End")
	step("Enter")
	if st.settingsPanel != nil || st.ring.rate != 0 {
		t.Fatalf("after OK: dialog open %v, rate %d, want closed at 0", st.settingsPanel != nil, st.ring.rate)
	}
	from := len(a.said)
	synthRingKey(a, gestureID(parseKey("NVDA+control+upArrow")))
	if got := preset.NVDASaid(a.said[from:]); !reflect.DeepEqual(got, []string{"Rate 5"}) {
		t.Errorf("the ring after OK: %q, want Rate 5", got)
	}
	// Reopened, the panel shows the ring's values.
	openSettingsPanel(a, panelSpeech)
	d = st.settingsPanel
	if v := valueOf(d, "&Rate"); v != 5 {
		t.Errorf("Rate reopened: %d, want 5", v)
	}

	// Enter in the Synthesizer edit opens the Select Synthesizer dialog,
	// modal over the settings dialog, on its choice, the drivers
	// getSynthList finds, the synthesizer NVDA speaks with chosen.
	d.focus = 0
	if got, want := step("Enter"), []string{"Select Synthesizer", "dialog", "Synthesizer:", "combo box", "Windows One Core voices", "collapsed", "Alt plus S"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Enter in the Synthesizer edit: %q, want %q", got, want)
	}
	var names []string
	for _, ch := range ctlChoices(d, d.ctls[0]) {
		names = append(names, choiceLabel(nil, d, ch))
	}
	if want := []string{"eSpeak NG", "Microsoft Speech API version 5 (32 bit)", "Microsoft Speech API version 5 (64 bit)", "Windows OneCore voices", "No speech"}; !reflect.DeepEqual(names, want) {
		t.Errorf("the dialog's synthesizers: %q, want %q", names, want)
	}
	if got, want := step("NVDA+t"), []string{"Select Synthesizer"}; !reflect.DeepEqual(got, want) {
		t.Errorf("NVDA+T in the dialog: %q, want %q", got, want)
	}
	if got, want := step("Tab"), []string{"OK", "button"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Tab in the dialog: %q, want %q", got, want)
	}
	// Cancel: back in the edit, NVDA speaking the settings dialog anew.
	if got, want := step("Escape"), []string{"NVDA Settings: Speech (normal configuration)", "dialog", "Speech", "property page",
		"Synthesizer", "grouping", "edit", "read only", "multi line", "Windows One Core voices"}; !reflect.DeepEqual(got, want) || st.settingsPanel != d || d.synth != nil {
		t.Errorf("Cancel in the dialog: %q, want %q, the settings dialog open", got, want)
	}
	// eSpeak NG is simulated for its languages: OK switches to it, its
	// voice controls OneCore's still. Change... opens the dialog too, focus
	// going back to it.
	step("Tab")
	step("Space")
	step("Home")
	if step("Enter"); synthOf(st) != synthESpeak || d.synth != nil || d.ctls[d.focus].label != "C&hange..." {
		t.Errorf("eSpeak NG chosen: synthesizer %v, dialog %v, want eSpeak NG, back on Change...", synthOf(st), d.synth)
	}
	if !synthSupports(st, "fr") || !synthSupports(st, "de-CH") || synthSupports(st, "zh") || !ctlShown(d, d.ctls[ctlIndex(d.ctls, "&Voice")]) {
		t.Errorf("eSpeak NG chosen: French %v, Swiss German %v, Chinese (zh) %v; want French and German alone, the Voice control there",
			synthSupports(st, "fr"), synthSupports(st, "de-CH"), synthSupports(st, "zh"))
	}
	// SAPI 5 isn't simulated: OK keeps eSpeak NG, the result saying so.
	step("Space")
	step("Home")
	step("ArrowDown")
	if got := closeSynthDialog(a, nil, d, true); synthOf(st) != synthESpeak || !strings.Contains(got, "it kept eSpeak NG, as if Cancel had been pressed") {
		t.Errorf("SAPI 5 chosen: synthesizer %v, result %q; want eSpeak NG kept", synthOf(st), got)
	}
	// A change not yet applied is dropped as the voice panel is made anew.
	step("Alt+l")
	step("ArrowDown")
	// No speech: OK switches to it at once; NVDA says nothing from then on.
	step("Alt+h")
	step("End")
	if got := step("Enter"); len(got) != 0 || synthOf(st) != synthSilence || d.ctls[d.focus].label != "C&hange..." {
		t.Errorf("No speech chosen: said %q, synthesizer %v, focus %q", got, synthOf(st), d.ctls[d.focus].label)
	}
	if v := valueOf(d, "Punctuation/symbol &level:"); v != 1 {
		t.Errorf("symbol level after the synthesizer changed: %d, want some again (refreshGui)", v)
	}
	// The panel: the edit says No speech, no driver setting is there, the
	// voice dictionary is silence.dic.
	d.focus = 0
	if fe := settingsControlElement(nil, d); *fe.Value != "No speech" {
		t.Errorf("the Synthesizer edit: %q, want No speech", *fe.Value)
	}
	var tabs []string
	for _, i := range panelTabOrder(d)[1:4] {
		tabs = append(tabs, d.ctls[i].label)
	}
	if want := []string{"", "C&hange...", "Automatic language switching (when supported)"}; !reflect.DeepEqual(tabs, want) {
		t.Errorf("Tab order with No speech: %q, want %q", tabs, want)
	}
	if got := choiceLabel(nil, d, d.ctls[ctlIndex(d.ctls, "Sp&eech dictionaries:")].choices[1]); got != "Voice dictionary (silence.dic)" {
		t.Errorf("the voice dictionary with No speech: %q", got)
	}
	if got := step("Tab"); len(got) != 0 {
		t.Errorf("Tab with No speech: said %q, want nothing", got)
	}
	// The settings dialog's Cancel doesn't undo the switch.
	step("Escape")
	if synthOf(st) != synthSilence || st.ring.rate != 5 {
		t.Errorf("after Cancel: synthesizer %v, ring %+v, want No speech, OneCore's rate kept", synthOf(st), st.ring)
	}
	// The ring has no settings; sounds and beeps still play, VoiceOver
	// still speaks.
	from = len(a.said)
	if msg, _ := synthRingKey(a, gestureID(parseKey("NVDA+control+upArrow"))); len(a.said) != from || st.ring.rate != 5 || !strings.Contains(msg, "No speech") {
		t.Errorf("the ring with No speech: said %+v, rate %d, result %q", a.said[from:], st.ring.rate, msg)
	}
	items := []preset.Announcement{{Text: "link", NVDA: true}, {Text: "(sound: browse mode)", NVDA: true}, {Text: "(beep)", NVDA: true},
		{Text: "Home", NVDA: true, VoiceOver: true}, {Text: "heading", VoiceOver: true}}
	if got, want := synthFilter(st, items), []preset.Announcement{{Text: "(sound: browse mode)", NVDA: true}, {Text: "(beep)", NVDA: true},
		{Text: "Home", VoiceOver: true}, {Text: "heading", VoiceOver: true}}; !reflect.DeepEqual(got, want) {
		t.Errorf("No speech's filter: %+v, want %+v", got, want)
	}
	if !sayAllDropped(st, true) {
		t.Error("say all with No speech isn't stalled")
	}

	// NVDA+Control+S: the dialog on its own, focus on its choice (No
	// speech); NVDA says nothing until Windows OneCore voices is back.
	synthCommand(a)
	d = st.settingsPanel
	if d == nil || d.synth == nil || d.vals[0] != 4 {
		t.Fatalf("NVDA+Control+S: %+v", d)
	}
	from = len(a.said)
	sayNVDA(a, "unheard")
	step("ArrowUp")
	if step("Enter"); synthOf(st) != synthOneCore || st.settingsPanel != nil || st.ring.current != ringInitial || len(a.said) != from {
		t.Errorf("Windows OneCore voices chosen: said %+v, synthesizer %v, dialog %v, ring %+v", a.said[from:], synthOf(st), st.settingsPanel, st.ring)
	}
	sayNVDA(a, "heard")
	if got := preset.NVDASaid(a.said[from:]); !reflect.DeepEqual(got, []string{"heard"}) {
		t.Errorf("speech with OneCore back: %q", got)
	}
	from = len(a.said)
	synthCommand(a)
	if got, want := preset.NVDASaid(a.said[from:]), []string{"Select Synthesizer", "dialog", "Synthesizer:", "combo box", "Windows One Core voices", "collapsed", "Alt plus S"}; !reflect.DeepEqual(got, want) {
		t.Errorf("NVDA+Control+S: %q, want %q", got, want)
	}
	step("Escape")
	if st.settingsPanel != nil || synthOf(st) != synthOneCore {
		t.Errorf("Escape: dialog %v, synthesizer %v", st.settingsPanel, synthOf(st))
	}
}

// With a touch screen (NVDASettings.TouchScreen), the Browse Mode panel's
// "Touch navigation elements" check list is enabled, last: its items are
// every browse mode touch navigation element type's touch label, in the
// registry's order, checked as browseModeTouchNavigationElements has them
// (headings, links, form fields, lists, tables by default); OK writes the
// types checked, and the list left as it was keeps the setting (nil).
func TestSettingsPanelTouchNavigationElements(t *testing.T) {
	b := &Browser{}
	a := &announcer{nvda: nvdaOf(b)}
	s := preset.NVDADefaults()
	s.TouchScreen = true
	SetNVDASettings(b, &s)
	step := func(k string) []string {
		t.Helper()
		from := len(a.said)
		settingsPanelKeyPressed(a, &vbuf{}, parseKey(k))
		return preset.NVDASaid(a.said[from:])
	}
	openSettingsPanel(a, panelBrowseMode)
	d := a.nvda.settingsPanel
	var got []string
	for d.focus != panelOK {
		got = append(got, d.ctls[d.focus].label)
		step("Tab")
	}
	if got[len(got)-1] != "T&ouch navigation elements:" {
		t.Fatalf("Tab reaches %q, want the touch navigation list last", got)
	}
	c := d.ctls[ctlIndex(d.ctls, "T&ouch navigation elements:")]
	var labels []string
	for _, ch := range c.choices {
		labels = append(labels, choiceLabel(nil, d, ch))
	}
	if len(labels) != 46 || labels[0] != "headings" || labels[1] != "headings level 1" || labels[9] != "headings level 9" ||
		labels[10] != "tables" || labels[11] != "links" || labels[14] != "form fields" || labels[15] != "lists" || labels[45] != "references" {
		t.Errorf("items %q", labels)
	}
	// heading, table, link, formField, list checked.
	if v := valueOf(d, "T&ouch navigation elements:"); v != 1<<0|1<<10|1<<11|1<<14|1<<15 {
		t.Errorf("checked %b", v)
	}
	// Left as it was, OK keeps NVDA's default (nil).
	saveAndClose(a)
	if got := NVDASettings(b).TouchNavigationElements; got != nil {
		t.Errorf("OK with the list untouched: %q, want nil", got)
	}
	// Alt+O goes to it; ArrowDown to headings level 1, Space checks it;
	// ArrowDown to level 2 says it, not checked.
	openSettingsPanel(a, panelBrowseMode)
	d = a.nvda.settingsPanel
	if said := step("Alt+o"); len(said) == 0 || !slices.Contains(said, "headings") {
		t.Errorf("Alt+O: %q", said)
	}
	step("ArrowDown")
	if said := step("Space"); !reflect.DeepEqual(said, []string{"checked"}) {
		t.Errorf("Space: %q", said)
	}
	if said := step("ArrowDown"); len(said) == 0 || said[0] != "headings level 2" || !slices.Contains(said, "not checked") {
		t.Errorf("ArrowDown: %q", said)
	}
	saveAndClose(a)
	if got, want := NVDASettings(b).TouchNavigationElements, []string{"heading", "heading1", "table", "link", "formField", "list"}; !reflect.DeepEqual(got, want) {
		t.Errorf("OK: %q, want %q", got, want)
	}
	// Without a touch screen the list is disabled: Tab never reaches it.
	s.TouchScreen = false
	SetNVDASettings(b, &s)
	openSettingsPanel(a, panelBrowseMode)
	d = a.nvda.settingsPanel
	for d.focus != panelOK {
		if d.ctls[d.focus].label == "T&ouch navigation elements:" {
			t.Fatal("without a touch screen, Tab reached the touch navigation list")
		}
		step("Tab")
	}
	a.nvda.settingsPanel = nil
}

// NVDA's Touch Interaction panel (TouchInteractionPanel), listed after the
// Add-on Store only with a touch screen: its three check boxes, Enable touch
// interaction support (touch.enabled, checked), Touch typing mode and
// Enable edge gestures (off). OK saves them, the touch handler stopping
// with touch interaction off; NVDA+Control+R puts back the saved ones and
// NVDA+Control+C saves them.
func TestSettingsPanelTouchInteraction(t *testing.T) {
	b := &Browser{}
	b.announcer = &announcer{nvda: nvdaOf(b), last: &preset.FocusedElement{}}
	a, st := b.announcer, b.nvda
	step := func(k string) []string {
		t.Helper()
		from := len(a.said)
		settingsPanelKeyPressed(a, &vbuf{}, parseKey(k))
		return preset.NVDASaid(a.said[from:])
	}
	// Without a touch screen: not listed.
	openSettingsPanel(a, panelAddonStore)
	if got, want := step("ArrowDown"), []string{"Windows OCR", "19 of 20"}; !reflect.DeepEqual(got, want) {
		t.Errorf("no touch screen, ArrowDown from the Add-on Store: %q, want %q", got, want)
	}
	a.nvda.settingsPanel = nil

	s := preset.NVDADefaults()
	s.TouchScreen = true
	SetNVDASettings(b, &s)
	openSettingsPanel(a, panelAddonStore)
	if got, want := step("ArrowDown"), []string{"Touch Interaction", "19 of 21"}; !reflect.DeepEqual(got, want) {
		t.Errorf("ArrowDown from the Add-on Store: %q, want %q", got, want)
	}
	if got, want := step("ArrowDown"), []string{"Windows OCR", "20 of 21"}; !reflect.DeepEqual(got, want) {
		t.Errorf("ArrowDown from Touch Interaction: %q, want %q", got, want)
	}
	if got, want := step("End"), []string{"Advanced", "21 of 21"}; !reflect.DeepEqual(got, want) {
		t.Errorf("End: %q, want %q", got, want)
	}
	// Control+Shift+Tab from Windows OCR, on the list: Touch Interaction.
	step("ArrowUp")
	if got, want := step("Control+Shift+Tab"), []string{"Touch Interaction", "19 of 21"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Control+Shift+Tab from Windows OCR: %q, want %q", got, want)
	}
	a.nvda.settingsPanel = nil

	from := len(a.said)
	openSettingsPanel(a, panelTouch)
	if got, want := preset.NVDASaid(a.said[from:]), []string{
		"NVDA Settings: Touch Interaction (normal configuration)", "dialog", "Touch Interaction", "property page",
		"Enable touch interaction support", "check box", "checked",
	}; !reflect.DeepEqual(got, want) {
		t.Errorf("open: %q, want %q", got, want)
	}
	if got, want := step("Tab"), []string{"Touch typing mode", "check box", "not checked", "Alt plus T"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Tab: %q, want %q", got, want)
	}
	step("Space")
	if got, want := step("Tab"), []string{"Enable edge gestures", "check box", "not checked", "Alt plus E"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Tab: %q, want %q", got, want)
	}
	if got, want := step("Space"), []string{"checked"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Space: %q, want %q", got, want)
	}
	step("Shift+Tab")
	step("Shift+Tab")
	if got, want := step("Space"), []string{"not checked"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Space on Enable touch interaction support: %q, want %q", got, want)
	}
	step("Enter")
	if st.settingsPanel != nil {
		t.Fatal("Enter left the dialog open")
	}
	if got := st.settings; got.TouchEnabled || !got.TouchTyping || !got.EdgeGestures {
		t.Errorf("OK: touch.enabled %v, touchTyping %v, edgeGestures %v; want off, on, on", got.TouchEnabled, got.TouchTyping, got.EdgeGestures)
	}
	if res, err := nvdaTouchGesture(b, action.NVDATouchThreeFingerTap, nil, ""); err != nil || !strings.Contains(*res, "touch interaction is off") {
		t.Errorf("a gesture after touch interaction was turned off: %v, %v", *res, err)
	}

	// NVDA+Control+R: the saved configuration (the preset's).
	nvdaKey(b, "NVDA+Control+r")
	if got := st.settings; !got.TouchEnabled || got.TouchTyping || got.EdgeGestures {
		t.Errorf("NVDA+Control+R: touch.enabled %v, touchTyping %v, edgeGestures %v; want on, off, off", got.TouchEnabled, got.TouchTyping, got.EdgeGestures)
	}
	// Edge gestures on, saved (NVDA+Control+C), then changed and reverted.
	openSettingsPanel(a, panelTouch)
	step("Alt+e")
	step("Enter")
	nvdaKey(b, "NVDA+Control+c")
	st.settings.EdgeGestures = false
	nvdaKey(b, "NVDA+Control+r")
	if !st.settings.EdgeGestures {
		t.Error("NVDA+Control+R after NVDA+Control+C: edge gestures off, want the saved on")
	}
	// Edge gestures on, the edge's binding runs.
	st.settings.Gestures = map[string]string{"ts:left_flickRight": "toggleSpeakCommandKeys"}
	if res, err := nvdaTouchGesture(b, action.NVDATouchFlickRight, nil, action.NVDATouchEdgeLeft); err != nil || !strings.Contains(*res, "toggleSpeakCommandKeys") || !st.settings.SpeakCommandKeys {
		t.Errorf("left edge flick right: %v, %v", *res, err)
	}
}

// Each panel's controls Tab reaches with NVDA's defaults, in
// gui/settingsDialogs.py's order, with its labels and access keys ("&").
func TestSettingsPanelTabOrder(t *testing.T) {
	for kind, want := range map[settingsPanelKind][]string{
		panelGeneral: {"NVDA &Language (requires restart):", "&Save configuration when exiting NVDA",
			"Sho&w exit options when exiting NVDA", "&Play sounds when starting or exiting NVDA", "St&art NVDA after I sign in",
			"Use NVDA during sign-in (requires administrator privileges)",
			"Use currently saved settings during sign-in and on secure screens (requires administrator privileges)",
			"Automatically check for &updates to NVDA", "Notify for &pending update on startup", "", "Change...",
			"Prevent &display from turning off during say all or reading with braille"},
		// The Synthesizer group (its edit has no label), then OneCore's
		// settings.
		panelSpeech: {"", "C&hange...", "&Voice", "&Rate", "Rate boos&t", "&Pitch", "V&olume", "Natural pause after punctuation",
			"Automatic language switching (when supported)", "Automatic dialect switching (when supported)",
			"Report lan&guage changes while reading", "Report when switching to language is not s&upported by synthesizer",
			"Punctuation/symbol &level:", "Trust voice's language when processing characters and symbols", "Unicode normali&zation",
			"Say all reads by", "Report '&Normalized' when navigating by character", "E&xtra dictionaries for character and symbol processing:",
			"Count repeated symbols from (0 = off)", "&Delayed descriptions for characters on cursor movement", "Sp&eech dictionaries:", "Capital pitch change percentage",
			"Say &cap before capitals", "&Beep for capitals", "Use &spelling functionality if supported",
			"Speak selected &text if it has fewer characters than", speechModesLabel},
		panelAudio: {"Audio output &device:", "Audio d&ucking mode:", "Volume of NVDA sounds follows voice volume",
			"Volume of NVDA sounds", "&Sound split mode:", soundSplitModesLabel,
			"Time to &keep audio device awake after speech (seconds)"},
		panelKeyboard: {"&Keyboard layout:", "&Select NVDA Modifier Keys", "Speak typed &characters:", "Speak typed &words:",
			"Speech &interrupt for typed characters", "Speech i&nterrupt for Enter key", "Allow skim &reading in Say All",
			"&Beep if typing lowercase letters when caps lock is on", "Speak c&ommand keys", "Play sound for &spelling errors while typing",
			"Handle keys from other &applications", "&Multiple key press timeout (ms):"},
		panelMouse: {"Report mouse &shape changes", "Enable mouse &tracking", "Text &unit resolution:", "Report &object when mouse enters it",
			"&Play audio coordinates when mouse moves", "&Brightness controls audio coordinates volume", "Ignore mouse input from other &applications"},
		panelObjectPresentation: {"Report &tooltips", "Report &notifications", "Report object shortcut &keys",
			"Report object &position information", "&Guess object position information when unavailable",
			"Report when objects support &multiple selection", "Report object &descriptions", "Progress &bar output:",
			"Report backg&round progress bars", "Report dynamic &content changes", "Play a sound when &auto-suggestions appear"},
		// Touch navigation elements is disabled on a Windows without touch.
		panelBrowseMode: {"&Maximum number of characters on one line", "&Number of lines per page", "Use &screen layout (when supported)",
			"&Enable browse mode on page load", "Automatic &Say All on page load", "Include l&ayout tables",
			"Automatic focus mode for focus changes", "Automatic focus mode for caret movement", "Audio indication of focus and browse modes",
			"&Trap all non-command gestures from reaching the document", "&Keep search history", "Nati&ve selection mode on page load"},
		// Line indentation off: Ignore blank lines and Indent tone duration
		// are disabled.
		panelDocumentFormatting: {"&Font name", "Font &size", "Font attrib&utes", "Su&perscripts and subscripts", "Small Caps", "E&mphasis",
			"Highlighted (mar&ked) text", "St&yle", "&Colors", "Commen&ts", "&Bookmarks", "&Editor revisions", "Spelling or grammar e&rrors",
			"&Pages", "Line &numbers", "Line &indentation reporting:", "&Paragraph indentation", "&Line spacing", "&Alignment", "&Tables",
			"H&eaders", "Cell c&oordinates", "Cell &borders:", "&Headings", "Lin&ks", "Link type", "&Graphics", "&Lists", "Block &quotes",
			"&Groupings", "Lan&dmarks and regions", "Arti&cles", "Fra&mes", "&Figures and captions", "&Clickable",
			"Report formatting chan&ges after the cursor (can cause a lag)"},
		panelDocumentNavigation: {"&Paragraph style:", "&Word Segmentation Standard:"},
		// MathSettingsPanel: no access keys.
		panelMath: {"Impairment:", "Language:", "Decimal separator for numbers:", "Speech style:", "Speech verbosity:",
			"Relative speech rate", "Pause factor", "Beep at the beginning and end of math", "Chemical formulae:",
			"When entering an equation:", "Default navigation mode:", "Reset to the default navigation mode for each new equation",
			"Automatically zoom out of two-dimensional notation", "Navigation verbosity:", "Copy math as:", "Output code:",
			"Highlight navigation focus with dots 7 and 8", "Use native math support in Word and Outlook"},
		panelWindowsOCR: {"Recognition &language:", "Periodically &refresh recognized content", "Automatically say all on result"},
		// The Screen Curtain group, then the General group.
		panelPrivacy: {"Make screen black (immediate effect)", "Always &show a warning when enabling Screen Curtain",
			"&Play sound when toggling Screen Curtain", "L&ogging level:", "Allow NV Access to gather NVDA usage statistics"},
		// The warning box unchecked: AdvancedPanelControls are disabled.
		panelAdvanced: {advancedWarningLabel, "Restore defaults"},
	} {
		a := &announcer{nvda: nvdaOf(&Browser{})}
		openSettingsPanel(a, kind)
		d := a.nvda.settingsPanel
		var got []string
		for d.focus != panelOK {
			got = append(got, d.ctls[d.focus].label)
			settingsPanelKeyPressed(a, &vbuf{}, parseKey("Tab"))
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s: Tab reaches %q, want %q", settingsPanels[kind].title, got, want)
		}
	}
	// The Advanced panel with its warning box checked: every one of
	// AdvancedPanelControls, in its order (NVDA Development, Microsoft UI
	// Automation, Annotations, Braille, Terminal programs, Speech, Virtual
	// Buffers, Editable Text, Document Formatting, Debug logging, then the
	// text paragraph regular expression). The Open developer scratchpad
	// directory button is disabled while the scratchpad box is unchecked.
	advancedOrder := []string{advancedWarningLabel, "Restore defaults",
		scratchpadLabel,
		"Regi&stration for UI Automation events and property changes:", "Use UI Automation to access Microsoft &Word document controls",
		"Use UI Automation to access Microsoft &Excel spreadsheet controls when available", "Windows C&onsole support:",
		"Use UIA with Microsoft Edge and other \n&Chromium based browsers when available:", "Use en&hanced event processing (requires restart)",
		"Report 'has details' for structured annotations", "Report aria-description always",
		"Report live regions:",
		"Speak &passwords in all enhanced terminals (may improve performance)",
		"Use enhanced t&yped character support in legacy Windows Console when available", "&Diff algorithm:", "Speak new text in Windows Terminal via:",
		"Attempt to cancel speech for expired focus events:", "Trim leading silence in speech audio", "Use WASAPI for SAPI 4 audio output:",
		"Use modern regular expression engine for speech dictionary entries:",
		"Load Chromium virtual buffer when document busy.",
		"Caret movement timeout (in ms)", "Report transparent color values",
		"Enabled logging categories", "Play a sound for logged e&rrors:",
		"Regular expression for text paragraph navigation",
	}
	a := &announcer{nvda: nvdaOf(&Browser{})}
	openSettingsPanel(a, panelAdvanced)
	d := a.nvda.settingsPanel
	tabs := func() []string {
		var got []string
		for d.focus != panelOK {
			got = append(got, d.ctls[d.focus].label)
			settingsPanelKeyPressed(a, &vbuf{}, parseKey("Tab"))
		}
		return got
	}
	settingsPanelKeyPressed(a, &vbuf{}, parseKey("Space"))
	if got := tabs(); !reflect.DeepEqual(got, advancedOrder) {
		t.Errorf("Advanced, warning box checked: Tab reaches %q, want %q", got, advancedOrder)
	}
	// Checking the scratchpad box enables the button after it
	// (EVT_CHECKBOX); Restore defaults unchecks the box (SetValue, no
	// event), the button staying enabled; unchecking the box disables it.
	withButton := slices.Insert(slices.Clone(advancedOrder), 3, "Open developer scratchpad directory")
	d.focus = ctlIndex(d.ctls, scratchpadLabel)
	settingsPanelKeyPressed(a, &vbuf{}, parseKey("Space"))
	d.focus = ctlIndex(d.ctls, advancedWarningLabel)
	if got := tabs(); !reflect.DeepEqual(got, withButton) {
		t.Errorf("scratchpad box checked: Tab reaches %q, want %q", got, withButton)
	}
	d.focus = ctlIndex(d.ctls, "Restore defaults")
	settingsPanelKeyPressed(a, &vbuf{}, parseKey("Space"))
	d.focus = ctlIndex(d.ctls, advancedWarningLabel)
	if got := tabs(); valueOf(d, scratchpadLabel) != 0 || !reflect.DeepEqual(got, withButton) {
		t.Errorf("after Restore defaults: scratchpad box %d, Tab reaches %q, want unchecked, %q", valueOf(d, scratchpadLabel), got, withButton)
	}
	d.focus = ctlIndex(d.ctls, scratchpadLabel)
	settingsPanelKeyPressed(a, &vbuf{}, parseKey("Space"))
	settingsPanelKeyPressed(a, &vbuf{}, parseKey("Space"))
	d.focus = ctlIndex(d.ctls, advancedWarningLabel)
	if got := tabs(); !reflect.DeepEqual(got, advancedOrder) {
		t.Errorf("scratchpad box unchecked: Tab reaches %q, want %q", got, advancedOrder)
	}
	// Made with enableScratchpadDir on, the button is enabled at once,
	// still disabled with the warning box unchecked.
	a = &announcer{nvda: nvdaOf(&Browser{})}
	preset.SetNVDAInert(&a.nvda.settings, preset.NVDAEnableScratchpadDir, 1)
	openSettingsPanel(a, panelAdvanced)
	d = a.nvda.settingsPanel
	if got := tabs(); !reflect.DeepEqual(got, []string{advancedWarningLabel, "Restore defaults"}) {
		t.Errorf("scratchpad on, the warning box unchecked: Tab reaches %q", got)
	}
	d.focus = ctlIndex(d.ctls, advancedWarningLabel)
	settingsPanelKeyPressed(a, &vbuf{}, parseKey("Space"))
	if got := tabs(); !reflect.DeepEqual(got, withButton) {
		t.Errorf("scratchpad on: Tab reaches %q, want %q", got, withButton)
	}
}

// The controls whose settings change nothing said (preset.NVDAInertSettings)
// hold their value while the dialog is open, OK applies them, NVDA+Control+C
// saves and NVDA+Control+R reverts them; the sign-in check boxes are
// Windows', which NVDA+Control+R leaves. NVDA+Control+G opens the General
// panel.
func TestSettingsPanelInert(t *testing.T) {
	step := func(a *announcer, k string) []string {
		t.Helper()
		from := len(a.said)
		settingsPanelKeyPressed(a, &vbuf{}, parseKey(k))
		return preset.NVDASaid(a.said[from:])
	}
	a := &announcer{nvda: nvdaOf(&Browser{}), last: &preset.FocusedElement{}}
	kind, ok := settingsPanelKey(parseKey("NVDA+Control+G"))
	if !ok || kind != panelGeneral {
		t.Fatalf("NVDA+Control+G opens %v (%v), want the General panel", kind, ok)
	}
	openSettingsPanel(a, kind)
	if got, want := preset.NVDASaid(a.said), []string{"NVDA Settings: General (normal configuration)", "dialog", "General", "property page",
		"NVDA Language (requires restart):", "combo box", "User default", "collapsed", "Alt plus L"}; !reflect.DeepEqual(got, want) {
		t.Errorf("NVDA+Control+G: %q, want %q", got, want)
	}
	for _, want := range [][]string{{"Afrikaans (South Africa), af ZA"}, {"Albanian, sq"}, {"Amharic, am"}, {"Arabic, ar"}, {"Aragonese, an"}} {
		if got := step(a, "ArrowDown"); !reflect.DeepEqual(got, want) {
			t.Errorf("language ArrowDown: %q, want %q", got, want)
		}
	}
	if got, want := step(a, "End"), []string{"Vietnamese, vi"}; !reflect.DeepEqual(got, want) {
		t.Errorf("language End: %q, want %q", got, want)
	}
	// The sign-in check box, Space; the buttons do nothing; the mirror's
	// read-only text box.
	step(a, "Alt+A")
	for d := a.nvda.settingsPanel; d.ctls[d.focus].kind != ctlText; {
		step(a, "Tab")
	}
	if got, want := step(a, "Shift+Tab"), []string{"Notify for pending update on startup", "check box", "checked", "Alt plus P"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Shift+Tab: %q, want %q", got, want)
	}
	if got := step(a, "Tab"); len(got) < 4 || got[0] != "Update mirror" || got[1] != "grouping" || !slices.Contains(got, "read only") || got[len(got)-1] != "No mirror" {
		t.Errorf("the mirror's text box: %q", got)
	}
	if got, want := step(a, "Tab"), []string{"Change dot dot dot", "button"}; !reflect.DeepEqual(got, want) { // "..." a run of 3, each dot on its own
		t.Errorf("Tab to Change...: %q, want %q", got, want)
	}
	if got := step(a, "Space"); len(got) != 0 || a.nvda.settingsPanel == nil {
		t.Errorf("Space on Change...: %q, want nothing, the dialog still open", got)
	}
	saveAndClose(a)
	st := a.nvda
	if preset.NVDAInertOf(st.settings, preset.NVDALanguage) != len(nvdaLanguages) || !st.logon.afterLogon {
		t.Errorf("after OK: language %d, start after sign-in %v", preset.NVDAInertOf(st.settings, preset.NVDALanguage), st.logon.afterLogon)
	}
	// The languages are in order, by name.
	for i := 1; i < len(nvdaLanguages); i++ {
		if nvdaLanguages[i-1].id >= nvdaLanguages[i].id {
			t.Errorf("languages out of order: %q before %q", nvdaLanguages[i-1].id, nvdaLanguages[i].id)
		}
	}

	// Document Formatting: Alt+M is shared (Emphasis, Frames), and Alt+T
	// (Comments, Tables), so they move focus. Tones for line
	// indentation enable Indent tone duration. Escape drops it, OK applies.
	openSettingsPanel(a, panelDocumentFormatting)
	if got, want := step(a, "Alt+M"), []string{"Emphasis", "check box", "not checked", "Alt plus M"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Alt+M: %q, want %q", got, want)
	}
	step(a, "Space")
	if got, want := step(a, "Alt+T"), []string{"Document information", "grouping", "Comments", "check box", "checked", "Alt plus T"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Alt+T: %q, want %q", got, want)
	}
	if preset.NVDAInertOf(st.settings, preset.NVDAReportEmphasis) != 0 {
		t.Error("emphasis on before OK")
	}
	step(a, "Alt+I")
	step(a, "ArrowDown")
	step(a, "ArrowDown")
	step(a, "Tab")
	if got, want := step(a, "Tab"), []string{"Indent tone duration (ms):", "spin button", "40", "Alt plus D"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Tab to Indent tone duration: %q, want %q", got, want)
	}
	step(a, "ArrowUp")
	if got, want := step(a, "Alt+B"), []string{"Table information", "grouping", "Cell borders:", "combo box", "Off", "collapsed", "Alt plus B"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Alt+B: %q, want %q", got, want)
	}
	step(a, "ArrowDown")
	settingsPanelKeyPressed(a, &vbuf{}, parseKey("Escape"))
	if !reflect.DeepEqual(st.settings.ReportLineIndentation, preset.NVDALineIndentation("")) || preset.NVDAInertOf(st.settings, preset.NVDAReportEmphasis) != 0 {
		t.Error("Escape applied the Document Formatting panel")
	}
	openSettingsPanel(a, panelDocumentFormatting)
	for _, k := range []string{"Alt+M", "Space", "Alt+T", "Space", "Alt+I", "ArrowDown", "ArrowDown", "Tab", "Tab", "ArrowUp", "Alt+B", "ArrowDown"} {
		step(a, k)
	}
	saveAndClose(a)
	for k, want := range map[preset.NVDAInertSetting]int{preset.NVDAReportEmphasis: 1, preset.NVDAReportComments: 0,
		preset.NVDAIndentToneDuration: 41, preset.NVDAReportCellBorders: 1} {
		if got := preset.NVDAInertOf(st.settings, k); got != want {
			t.Errorf("after OK: %s %d, want %d", k, got, want)
		}
	}
	// Reopened, the dialog shows them.
	openSettingsPanel(a, panelDocumentFormatting)
	if d := a.nvda.settingsPanel; valueOf(d, "E&mphasis") != 1 || valueOf(d, "Cell &borders:") != 1 {
		t.Errorf("reopened: emphasis %d, cell borders %d", valueOf(d, "E&mphasis"), valueOf(d, "Cell &borders:"))
	}
	settingsPanelKeyPressed(a, &vbuf{}, parseKey("Escape"))

	// The Speech panel's voice dictionary is named by the ring's voice.
	openSettingsPanel(a, panelSpeech)
	step(a, "Alt+E")
	if got, want := step(a, "ArrowDown"), []string{"Voice dictionary (one Core-Microsoft David - English (United States) dot dic)", "check box", "checked"}; !reflect.DeepEqual(got, want) {
		t.Errorf("speech dictionaries ArrowDown: %q, want %q", got, want)
	}
	if got, want := *settingsControlElement(nil, a.nvda.settingsPanel).Name, "Voice dictionary (oneCore-Microsoft David - English (United States).dic)"; got != want {
		t.Errorf("voice dictionary named %q, want %q", got, want)
	}
	step(a, "Space")
	if got, want := step(a, "Tab"), []string{"Capital pitch change percentage", "spin button", "30"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Tab to capital pitch: %q, want %q", got, want)
	}
	// The capital pitch change is a real setting: a capital spelled is
	// marked at its pitch, none at 0, lower for a negative change.
	if got := spellItemsIn(nil, nil, settingsOf(a), capPitch(a), "B", false); !reflect.DeepEqual(got, []string{"(higher pitch)", "B"}) {
		t.Errorf("B spelled at 30: %q", got)
	}
	step(a, "0") // replaces the selected number
	saveAndClose(a)
	if got := spellItemsIn(nil, nil, settingsOf(a), capPitch(a), "B", false); preset.NVDAInertOf(st.settings, preset.NVDACapPitchChange) != 0 || !reflect.DeepEqual(got, []string{"B"}) {
		t.Errorf("B spelled at %d: %q, want no marker at 0", preset.NVDAInertOf(st.settings, preset.NVDACapPitchChange), got)
	}
	openSettingsPanel(a, panelSpeech)
	for d := a.nvda.settingsPanel; d.ctls[d.focus].label != "Capital pitch change percentage"; {
		step(a, "Tab")
	}
	for range 20 {
		step(a, "ArrowDown")
	}
	saveAndClose(a)
	if got := spellItemsIn(nil, nil, settingsOf(a), capPitch(a), "B", false); preset.NVDAInertOf(st.settings, preset.NVDACapPitchChange) != -20 || !reflect.DeepEqual(got, []string{"(lower pitch)", "B"}) {
		t.Errorf("B spelled at %d: %q, want lower pitch at -20", preset.NVDAInertOf(st.settings, preset.NVDACapPitchChange), got)
	}
	if !st.settings.UseDefaultDictionary || st.settings.UseVoiceDictionary {
		t.Errorf("speech dictionaries default %v, voice %v; want the default one alone", st.settings.UseDefaultDictionary, st.settings.UseVoiceDictionary)
	}

	// Object Presentation: Alt+T is Report tooltips' alone, so it toggles it.
	openSettingsPanel(a, panelObjectPresentation)
	step(a, "Tab")
	if got, want := step(a, "Alt+T"), []string{"Report tooltips", "check box", "checked", "Alt plus T"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Alt+T: %q, want %q", got, want)
	}
	// Report background progress bars isn't inert: it is
	// NVDASettings.ReportBackgroundProgressBars.
	if got, want := step(a, "Alt+R"), []string{"Report background progress bars", "check box", "checked", "Alt plus R"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Alt+R: %q, want %q", got, want)
	}
	if st.settings.ReportBackgroundProgressBars {
		t.Error("background progress bars on before OK")
	}
	saveAndClose(a)
	if preset.NVDAInertOf(st.settings, preset.NVDAReportTooltips) != 1 {
		t.Error("Report tooltips off after Alt+T and OK")
	}
	if !st.settings.ReportBackgroundProgressBars {
		t.Error("Report background progress bars off after Alt+R and OK")
	}

	// Mouse: Ignore mouse input from other applications stays inert;
	// Report mouse shape changes and the audio coordinates check boxes
	// are NVDASettings' fields now.
	openSettingsPanel(a, panelMouse)
	step(a, "Space")
	step(a, "Alt+P")
	step(a, "Alt+A")
	saveAndClose(a)
	if !st.settings.ReportMouseShapeChanges || preset.NVDAInertOf(st.settings, preset.NVDAIgnoreInjectedMouseInput) != 1 ||
		!st.settings.AudioCoordinatesOnMouseMove || st.settings.AudioCoordinatesDetectBrightness {
		t.Errorf("Mouse after OK: shape changes %v, ignore injected %d, audio coordinates %v, brightness %v; want on, 1, on, off",
			st.settings.ReportMouseShapeChanges, preset.NVDAInertOf(st.settings, preset.NVDAIgnoreInjectedMouseInput),
			st.settings.AudioCoordinatesOnMouseMove, st.settings.AudioCoordinatesDetectBrightness)
	}

	// Audio: the sound volume slider is disabled while it follows the
	// voice's (_onSoundVolChange); the awake time is a spin control.
	openSettingsPanel(a, panelAudio)
	step(a, "Tab")
	if got, want := step(a, "Tab"), []string{"Volume of NVDA sounds follows voice volume", "check box", "not checked"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Tab to follows voice volume: %q, want %q", got, want)
	}
	if got, want := step(a, "Tab"), []string{"Volume of NVDA sounds", "slider", "100"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Tab to the volume: %q, want %q", got, want)
	}
	if got, want := step(a, "PageDown"), []string{"90"}; !reflect.DeepEqual(got, want) {
		t.Errorf("volume PageDown: %q, want %q", got, want)
	}
	step(a, "Shift+Tab")
	step(a, "Space")
	if got := step(a, "Tab"); len(got) < 1 || got[0] != "Sound split mode:" {
		t.Errorf("Tab with the volume following the voice's: %q, want the slider skipped", got)
	}
	if got, want := step(a, "Alt+K"), []string{"Time to keep audio device awake after speech (seconds)", "spin button", "30", "Alt plus K"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Alt+K: %q, want %q", got, want)
	}
	step(a, "ArrowDown")
	saveAndClose(a)
	for k, want := range map[preset.NVDAInertSetting]int{preset.NVDASoundVolumeFollowsVoice: 1, preset.NVDASoundVolume: 90,
		preset.NVDAAudioAwakeTime: 29, preset.NVDAAudioOutputDevice: 0} {
		if got := preset.NVDAInertOf(st.settings, k); got != want {
			t.Errorf("after OK: %s %d, want %d", k, got, want)
		}
	}

	// Advanced, its warning box checked: Use UIA with Microsoft Edge and
	// other Chromium based browsers when available (Default (Only when
	// necessary), Alt+C), Trim leading silence in speech audio (on), Caret
	// movement timeout (100, 0 to 2000) and Report transparent color
	// values (off), then the controls that don't touch Chrome (NVDA
	// Development, the rest of Microsoft UI Automation, Braille, Terminal
	// programs, SAPI 4 WASAPI, Debug logging). Its Yes isn't simulated: OK
	// says so.
	openSettingsPanel(a, panelAdvanced)
	// Alt+C is the categories list's too ("&Categories:"): with the
	// warning box unchecked, the combo box is disabled, so it goes there;
	// with it checked, it goes to the combo box first, the one after focus.
	advancedPanel := a.nvda.settingsPanel
	if got := step(a, "Alt+C"); advancedPanel.focus != panelCategories || len(got) == 0 || got[0] != "Categories:" {
		t.Errorf("Alt+C with the warning box unchecked: %q, focus %d, want the categories list", got, advancedPanel.focus)
	}
	step(a, "Tab")
	step(a, "Space")
	if got, want := step(a, "Alt+C"), []string{"Microsoft UI Automation", "grouping",
		"Use UIA with Microsoft Edge and other Chromium based browsers when available:", "combo box", "Default (Only when necessary)", "collapsed", "Alt plus C",
	}; !reflect.DeepEqual(got, want) {
		t.Errorf("Alt+C: %q, want %q", got, want)
	}
	step(a, "ArrowDown")
	if got, want := step(a, "ArrowDown"), []string{"Yes"}; !reflect.DeepEqual(got, want) {
		t.Errorf("UIA with Chromium ArrowDown: %q, want %q", got, want)
	}
	for d := a.nvda.settingsPanel; d.ctls[d.focus].label != "Trim leading silence in speech audio"; {
		step(a, "Tab")
	}
	if got, want := step(a, "Space"), []string{"not checked"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Space on Trim leading silence: %q, want %q", got, want)
	}
	for range 3 {
		step(a, "Tab")
	}
	if got, want := step(a, "Tab"), []string{"Editable Text", "grouping", "Caret movement timeout (in ms)", "spin button", "100"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Tab to the caret movement timeout: %q, want %q", got, want)
	}
	for _, k := range []string{"2", "5", "0", "0"} {
		step(a, k)
	}
	if got, want := step(a, "Tab"), []string{"Document Formatting", "grouping", "Report transparent color values", "check box", "not checked"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Tab to transparent colors: %q, want %q", got, want)
	}
	step(a, "Space")
	// The controls that don't touch Chrome, each set away from its default.
	for _, c := range []struct {
		label string
		keys  []string
	}{
		{scratchpadLabel, []string{"Space"}},
		{"Regi&stration for UI Automation events and property changes:", []string{"End"}},
		{"Use UI Automation to access Microsoft &Word document controls", []string{"End"}},
		{"Use UI Automation to access Microsoft &Excel spreadsheet controls when available", []string{"Space"}},
		{"Windows C&onsole support:", []string{"End"}},
		{"Use en&hanced event processing (requires restart)", []string{"ArrowDown"}},
		{"Report live regions:", []string{"ArrowDown"}},
		{"Speak &passwords in all enhanced terminals (may improve performance)", []string{"Space"}},
		{"Use enhanced t&yped character support in legacy Windows Console when available", []string{"Space"}},
		{"&Diff algorithm:", []string{"End"}},
		{"Speak new text in Windows Terminal via:", []string{"End"}},
		{"Use WASAPI for SAPI 4 audio output:", []string{"End"}},
		{"Enabled logging categories", []string{"End", "Space"}},
		{"Play a sound for logged e&rrors:", []string{"ArrowDown"}},
	} {
		advancedPanel.focus = ctlIndex(advancedPanel.ctls, c.label)
		for _, k := range c.keys {
			step(a, k)
		}
	}
	saveAndClose(a)
	for k, want := range map[preset.NVDAInertSetting]int{
		preset.NVDAEnableScratchpadDir: 1, preset.NVDAUIAEventRegistration: 2, preset.NVDAAllowUIAInMSWord: 3, preset.NVDAUseUIAInMSExcel: 1,
		preset.NVDAWinConsoleImplementation: 2, preset.NVDAUIAEnhancedEventProcessing: 1, preset.NVDABrailleReportLiveRegions: 1,
		preset.NVDATerminalSpeakPasswords: 1, preset.NVDAKeyboardSupportInLegacy: 0, preset.NVDATerminalDiffAlgo: 2,
		preset.NVDAWindowsTerminalStrategy: 2, preset.NVDAUseWASAPIForSAPI4: 2, preset.NVDADebugLogCategories: 1 << 18,
		preset.NVDAPlayErrorSound: 1,
	} {
		if got := preset.NVDAInertOf(st.settings, k); got != want {
			t.Errorf("Advanced after OK: %s %d, want %d", k, got, want)
		}
	}
	for k, want := range map[preset.NVDAInertSetting]int{preset.NVDATrimLeadingSilence: 0, preset.NVDACaretMoveTimeout: 2000,
		preset.NVDAReportTransparentColor: 1, preset.NVDAAllowUIAInChromium: uiaInChromiumYes} {
		if got := preset.NVDAInertOf(st.settings, k); got != want {
			t.Errorf("Advanced after OK: %s %d, want %d (kept in range)", k, got, want)
		}
	}
	if note := uiaInChromiumNote(st, advancedPanel); !strings.Contains(note, "is Yes, which the simulation doesn't have") {
		t.Errorf("Advanced OK with UIA in Chromium Yes: note %q, want it said not simulated", note)
	}
	// The other values are IAccessible2's, as the simulation reads Chrome:
	// no note, nor without the Advanced panel shown.
	for v := range 4 {
		preset.SetNVDAInert(&st.settings, preset.NVDAAllowUIAInChromium, v)
		if note := uiaInChromiumNote(st, advancedPanel); (note != "") != (v == uiaInChromiumYes) {
			t.Errorf("UIA in Chromium %d: note %q", v, note)
		}
	}
	if note := uiaInChromiumNote(st, &settingsPanel{pages: map[settingsPanelKind]*settingsPage{}}); note != "" {
		t.Errorf("UIA in Chromium Yes, the Advanced panel not shown: note %q", note)
	}
	preset.SetNVDAInert(&st.settings, preset.NVDAAllowUIAInChromium, uiaInChromiumYes)

	// Privacy and Security: the logging level (info) and usage statistics
	// (off). A new level above info asks first, as OK saves: "Warning",
	// focus on Yes (the first button); No keeps the level, the rest saved.
	// debug (unredacted) asks with "High risk logging level"; disabled,
	// below info, doesn't ask.
	openSettingsPanel(a, panelPrivacy)
	if got, want := step(a, "Alt+O"), []string{"General", "grouping", "Logging level:", "combo box", "info", "collapsed", "Alt plus O"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Alt+O: %q, want %q", got, want)
	}
	if got, want := step(a, "ArrowDown"), []string{"debug warning"}; !reflect.DeepEqual(got, want) {
		t.Errorf("logging level ArrowDown: %q, want %q", got, want)
	}
	if got, want := step(a, "Tab"), []string{"Allow NV Access to gather NVDA usage statistics", "check box", "not checked"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Tab to usage statistics: %q, want %q", got, want)
	}
	step(a, "Space")
	if got, want := step(a, "Enter"), []string{"(sound: asterisk)", "Warning", "dialog", logWarnText, "Yes", "button"}; !reflect.DeepEqual(got, want) {
		t.Errorf("OK with debug warning: %q, want %q", got, want)
	}
	if st.settingsPanel == nil || st.settingsPanel.msg == nil {
		t.Fatal("OK with debug warning: no message box")
	}
	if step(a, "Tab"); st.settingsPanel.msg == nil || !st.settingsPanel.msg.no {
		t.Error("Tab in the message box: focus not on No")
	}
	step(a, "Enter")
	if st.settingsPanel != nil || preset.NVDAInertOf(st.settings, preset.NVDALoggingLevel) != 1 || preset.NVDAInertOf(st.settings, preset.NVDAAllowUsageStats) != 1 {
		t.Errorf("No: dialog %v, logging level %d, usage statistics %d; want closed, info kept, statistics allowed", st.settingsPanel,
			preset.NVDAInertOf(st.settings, preset.NVDALoggingLevel), preset.NVDAInertOf(st.settings, preset.NVDAAllowUsageStats))
	}
	openSettingsPanel(a, panelPrivacy)
	step(a, "Alt+O")
	step(a, "End")
	if got := step(a, "Enter"); len(got) < 4 || got[1] != "High risk logging level" || got[3] != strings.ReplaceAll(logUnredactedWarning, `"`, "") { // quotes unspoken at symbol level some
		t.Errorf("OK with debug (unredacted): %q", got)
	}
	step(a, "y")
	if st.settingsPanel != nil || preset.NVDAInertOf(st.settings, preset.NVDALoggingLevel) != 5 {
		t.Errorf("Yes: dialog %v, logging level %d; want closed, debug (unredacted)", st.settingsPanel, preset.NVDAInertOf(st.settings, preset.NVDALoggingLevel))
	}
	openSettingsPanel(a, panelPrivacy)
	step(a, "Alt+O")
	step(a, "Home")
	if step(a, "Enter"); st.settingsPanel != nil || preset.NVDAInertOf(st.settings, preset.NVDALoggingLevel) != 0 {
		t.Errorf("OK with disabled: dialog %v, logging level %d; want closed, disabled", st.settingsPanel, preset.NVDAInertOf(st.settings, preset.NVDALoggingLevel))
	}

	// NVDA+Control+R goes back to the saved configuration (factory
	// defaults here), the sign-in check box staying; after NVDA+Control+C
	// it keeps them.
	saveConfig(st)
	resetConfig(st, true)
	if !reflect.DeepEqual(st.settings, preset.NVDADefaults()) || !st.logon.afterLogon {
		t.Errorf("factory reset: inert settings kept (%v), or start after sign-in reset (%v)", !reflect.DeepEqual(st.settings, preset.NVDADefaults()), st.logon.afterLogon)
	}
	resetConfig(st, false)
	if preset.NVDAInertOf(st.settings, preset.NVDAReportEmphasis) != 1 || preset.NVDAInertOf(st.settings, preset.NVDALanguage) == 0 || preset.NVDAInertOf(st.settings, preset.NVDACaretMoveTimeout) != 2000 ||
		preset.NVDAInertOf(st.settings, preset.NVDAAllowUsageStats) != 1 || preset.NVDAInertOf(st.settings, preset.NVDAAllowUIAInChromium) != uiaInChromiumYes ||
		preset.NVDAInertOf(st.settings, preset.NVDAEnableScratchpadDir) != 1 || preset.NVDAInertOf(st.settings, preset.NVDADebugLogCategories) != 1<<18 ||
		preset.NVDAInertOf(st.settings, preset.NVDAPlayErrorSound) != 1 || preset.NVDAInertOf(st.settings, preset.NVDAWindowsTerminalStrategy) != 2 {
		t.Error("NVDA+Control+R lost the saved inert settings")
	}
	// The speech dictionaries' entries are NVDA's .dic files, not its
	// configuration: a reset keeps them, putting back only which
	// dictionaries are used (the saved default one alone; factory defaults
	// both).
	entries := []preset.NVDASpeechDictEntry{{Pattern: "D", Replacement: "default", CaseSensitive: true}}
	temp := []preset.NVDASpeechDictEntry{{Pattern: "T", Replacement: "temporary", CaseSensitive: true}}
	voices := map[string][]preset.NVDASpeechDictEntry{ringVoices[0]: {{Pattern: "V", Replacement: "voice", CaseSensitive: true}}}
	st.settings.DefaultDictionary, st.settings.VoiceDictionaries, st.settings.TemporaryDictionary = entries, voices, temp
	st.settings.UseDefaultDictionary = false
	// The temporary one always applies; the others while checked.
	spoken := func() string { return nvdaUserDicts(st)("T V D") }
	if got := spoken(); got != "temporary V D" {
		t.Errorf("both dictionaries off: %q, want the temporary one alone", got)
	}
	kept := func(when string) {
		t.Helper()
		if !reflect.DeepEqual(st.settings.DefaultDictionary, entries) || !reflect.DeepEqual(st.settings.VoiceDictionaries, voices) || !reflect.DeepEqual(st.settings.TemporaryDictionary, temp) {
			t.Errorf("%s: dictionary entries %+v, %+v, %+v; want them kept", when, st.settings.DefaultDictionary, st.settings.VoiceDictionaries, st.settings.TemporaryDictionary)
		}
	}
	resetConfig(st, false)
	if !st.settings.UseDefaultDictionary || st.settings.UseVoiceDictionary {
		t.Errorf("NVDA+Control+R: dictionaries default %v, voice %v; want the saved default one alone", st.settings.UseDefaultDictionary, st.settings.UseVoiceDictionary)
	}
	kept("NVDA+Control+R")
	if got := spoken(); got != "temporary V default" {
		t.Errorf("the default dictionary alone: %q", got)
	}
	resetConfig(st, true)
	if !st.settings.UseDefaultDictionary || !st.settings.UseVoiceDictionary {
		t.Errorf("factory reset: dictionaries default %v, voice %v; want both", st.settings.UseDefaultDictionary, st.settings.UseVoiceDictionary)
	}
	kept("factory reset")
	if got := spoken(); got != "temporary voice default" {
		t.Errorf("both dictionaries: %q", got)
	}
	// Natural pause after punctuation is OneCore's, changing nothing said:
	// unchecked, it holds at once, NVDA+Control+C saves it with the ring's
	// values, NVDA+Control+R reverts to it, factory defaults check it.
	a.last = &preset.FocusedElement{}
	openSettingsPanel(a, panelSpeech)
	for d := st.settingsPanel; d.ctls[d.focus].label != "Natural pause after punctuation"; {
		step(a, "Tab")
	}
	step(a, "Space")
	saveAndClose(a)
	if !st.ring.noPunctuationPause {
		t.Error("Natural pause after punctuation still on after Space and OK")
	}
	saveConfig(st)
	st.ring.noPunctuationPause = false
	resetConfig(st, false)
	if !st.ring.noPunctuationPause {
		t.Error("NVDA+Control+R lost the saved Natural pause after punctuation")
	}
	resetConfig(st, true)
	if ringOf(st).noPunctuationPause {
		t.Error("factory defaults: Natural pause after punctuation off")
	}
}

// The Word Segmentation Standard: OK on the Document Navigation panel with
// Chinese loads cppjieba (postSave), which stays loaded under another
// standard; a dialog not showing the panel loads nothing. Legacy
// (Uniscribe) is saved, the result saying it isn't simulated.
func TestSettingsPanelWordSegmentation(t *testing.T) {
	a := &announcer{nvda: nvdaOf(&Browser{}), last: &preset.FocusedElement{}}
	choose := func(v int) *settingsPanel {
		t.Helper()
		openSettingsPanel(a, panelDocumentNavigation)
		d := a.nvda.settingsPanel
		settingsPanelKeyPressed(a, &vbuf{}, parseKey("Tab"))
		if got := d.ctls[d.focus].label; got != "&Word Segmentation Standard:" {
			t.Fatalf("Tab to %q", got)
		}
		for range v {
			settingsPanelKeyPressed(a, &vbuf{}, parseKey("ArrowDown"))
		}
		saveAndClose(a)
		return d
	}
	preset.SetNVDAInert(&a.nvda.settings, preset.NVDAWordSegmentationStandard, wordSegStandardChinese)
	openSettingsPanel(a, panelBrowseMode)
	saveAndClose(a)
	if a.nvda.jiebaLoaded {
		t.Error("OK without the Document Navigation panel loaded cppjieba")
	}
	preset.SetNVDAInert(&a.nvda.settings, preset.NVDAWordSegmentationStandard, 0)
	if d := choose(1); a.nvda.jiebaLoaded || wordSegNote(a.nvda, d) != "" || wordUnitOf(a.nvda) != (wordUnit{}) {
		t.Errorf("Automatic: cppjieba %v, note %q, unit %+v", a.nvda.jiebaLoaded, wordSegNote(a.nvda, d), wordUnitOf(a.nvda))
	}
	choose(1) // Automatic to Chinese
	if u := wordUnitOf(a.nvda); u != (wordUnit{seg: wordSegChinese, jieba: true}) {
		t.Errorf("Chinese: %+v, want cppjieba's", u)
	}
	choose(1) // Unicode (ICU)
	if u := wordUnitOf(a.nvda); u != (wordUnit{seg: wordSegICU, jieba: true}) {
		t.Errorf("Unicode (ICU) after Chinese: %+v, want cppjieba still loaded", u)
	}
	d := choose(1) // Legacy (Uniscribe)
	if got := preset.NVDAInertOf(a.nvda.settings, preset.NVDAWordSegmentationStandard); got != wordSegStandardUniscribe || !strings.Contains(wordSegNote(a.nvda, d), "Legacy (Uniscribe)") {
		t.Errorf("Legacy (Uniscribe): saved %d, note %q", got, wordSegNote(a.nvda, d))
	}
}

// saveAndClose is OK without the page: the settings saved, the dialog
// closed (returnToDocument needs a page).
func saveAndClose(a *announcer) {
	d := a.nvda.settingsPanel
	commitSpin(d)
	saveSettingsPanel(a.nvda, d)
	a.nvda.settingsPanel = nil
}

// NVDA's Math panel (MathSettingsPanel): its controls read with their
// groups; the Speech style's options follow the language chosen
// (onLanguageChange); the sliders; OK saves every control as onSave does
// (resetNavMode with resetOverview, an option it can't show as the one it
// shows) and gives MathCAT the settings, so math is spoken anew under them.
func TestSettingsPanelMath(t *testing.T) {
	step := func(a *announcer, k string) []string {
		t.Helper()
		from := len(a.said)
		settingsPanelKeyPressed(a, &vbuf{}, parseKey(k))
		return preset.NVDASaid(a.said[from:])
	}
	to := func(a *announcer, label string) {
		t.Helper()
		for d := a.nvda.settingsPanel; d.focus < 0 || d.ctls[d.focus].label != label; {
			step(a, "Tab")
		}
	}
	a := &announcer{nvda: nvdaOf(&Browser{}), last: &preset.FocusedElement{}}
	const ml = "<math><mfrac><mn>1</mn><mrow><mi>x</mi><mo>+</mo><mn>1</mn></mrow></mfrac></math>"
	spoken := func() []string {
		t.Helper()
		from := len(a.said)
		said := withoutLangItems(mathSpeech(a, ml))
		if len(a.said) != from {
			t.Fatalf("math speech said %q first", preset.NVDASaid(a.said[from:]))
		}
		return said
	}
	clear := []string{"the fraction with numerator 1", "and denominator", "x", "plus 1"}
	if got := spoken(); !reflect.DeepEqual(got, clear) {
		t.Fatalf("default math speech %q, want %q", got, clear)
	}

	from := len(a.said)
	openSettingsPanel(a, panelMath)
	if got, want := preset.NVDASaid(a.said[from:]), []string{"NVDA Settings: Math (normal configuration)", "dialog", "Math", "property page",
		"The following options control the presentation of mathematical content.", "Speech", "grouping", "Impairment:", "combo box",
		"Blindness", "collapsed"}; !reflect.DeepEqual(got, want) {
		t.Errorf("open: %q, want %q", got, want)
	}
	// The languages, then their styles.
	if got, want := step(a, "Tab"), []string{"Language:", "combo box", "English", "collapsed"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Tab to Language: %q, want %q", got, want)
	}
	if got, want := step(a, "ArrowUp"), []string{"English (United Kingdom) (en-GB)"}; !reflect.DeepEqual(got, want) {
		t.Errorf("language ArrowUp: %q, want %q", got, want)
	}
	if got, want := step(a, "End"), []string{"Chinese (Traditional, Taiwan) (zh-TW)"}; !reflect.DeepEqual(got, want) {
		t.Errorf("language End: %q, want %q", got, want)
	}
	to(a, mathStyleLabel)
	d := a.nvda.settingsPanel
	if got := len(ctlChoices(d, d.ctls[d.focus])); got != 2 {
		t.Errorf("zh-TW: %d styles, want SimpleSpeak and LiteralSpeak", got)
	}
	if got, want := *settingsControlElement(nil, d).Value, "SimpleSpeak"; got != want {
		t.Errorf("zh-TW's style %q, want %q", got, want)
	}
	step(a, "Shift+Tab")
	step(a, "Shift+Tab")
	for range 7 {
		step(a, "ArrowUp")
	}
	if got := mathLanguageAt(valueOf(d, mathLanguageLabel)); got != "en" {
		t.Fatalf("language %q, want en", got)
	}
	to(a, mathStyleLabel)
	if got, want := step(a, "ArrowDown"), []string{"Simple Speak"}; !reflect.DeepEqual(got, want) {
		t.Errorf("style ArrowDown: %q, want %q", got, want)
	}
	if got, want := step(a, "Tab"), []string{"Speech verbosity:", "combo box", "Medium", "collapsed"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Tab to Speech verbosity: %q, want %q", got, want)
	}
	step(a, "ArrowDown")
	if got, want := step(a, "Tab"), []string{"Relative speech rate", "slider", "100"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Tab to the rate: %q, want %q", got, want)
	}
	for _, c := range [][2]string{{"ArrowUp", ""}, {"PageDown", "91"}, {"ArrowLeft", "90"}, {"ArrowRight", "91"}, {"End", "10"}, {"Home", "100"}} {
		k, want := c[0], c[1]
		if got := step(a, k); want == "" && len(got) != 0 || want != "" && !reflect.DeepEqual(got, []string{want}) {
			t.Errorf("rate %s: %q, want %q", k, got, want)
		}
	}
	if got, want := step(a, "Tab"), []string{"Pause factor", "slider", "7"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Tab to the pause factor: %q, want %q", got, want)
	}
	step(a, "Home")
	if got, want := step(a, "Tab"), []string{"Beep at the beginning and end of math", "check box", "not checked"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Tab to the beep: %q, want %q", got, want)
	}
	step(a, "Space")
	saveAndClose(a)
	m := a.nvda.settings.Math
	if m.Verbosity != preset.NVDAMathVerbose || m.SpeechSound != preset.NVDAMathBeep || preset.NVDAMathSpeechStyleOf(a.nvda.settings, "en") != "SimpleSpeak" ||
		preset.NVDAMathPauseFactorOf(a.nvda.settings) != 1056 || preset.NVDAMathRateOf(a.nvda.settings) != 100 || m.Language != "en" {
		t.Errorf("after OK: %+v", m)
	}
	// onSave writes resetNavMode as the box shows resetOverview, on.
	if !m.ResetNavMode || !m.ResetOverview {
		t.Errorf("after OK: resetNavMode %v, resetOverview %v; want both on", m.ResetNavMode, m.ResetOverview)
	}
	// MathCAT has them now: SimpleSpeak, Verbose, the beeps.
	want := []string{"(sound: math start beep)", "fraction", "1 over", "x", "plus 1", "end fraction", "(sound: math end beep)"}
	if got := spoken(); !reflect.DeepEqual(got, want) {
		t.Errorf("math speech after OK %q, want %q", got, want)
	}
	if v, err := a.nvda.mathcat.GetPreference("Verbosity"); err != nil || v != "Verbose" {
		t.Errorf("MathCAT's verbosity after OK %q (%v), want Verbose", v, err)
	}

	// A chemistry option the panel doesn't offer shows as, and is saved as,
	// Spell it out; the pause slider at 0 is NVDA's pauseFactor 0.
	set := preset.NVDADefaults()
	set.Math.Chemistry = preset.NVDAMathAsCompound
	a.nvda.settings = set
	openSettingsPanel(a, panelMath)
	to(a, "Pause factor")
	step(a, "End")
	saveAndClose(a)
	if got := a.nvda.settings.Math; got.Chemistry != preset.NVDAMathSpellOut || got.PauseFactor != preset.NVDAMathPauseFactorNone {
		t.Errorf("after OK: chemistry %q, pause factor %d; want SpellOut, %d", got.Chemistry, got.PauseFactor, preset.NVDAMathPauseFactorNone)
	}
	// Escape drops the panel: MathCAT keeps what it has, ClearSpeak with no
	// pauses (no break between its runs of text).
	openSettingsPanel(a, panelMath)
	to(a, "Speech style:")
	step(a, "ArrowUp")
	settingsPanelKeyPressed(a, &vbuf{}, parseKey("Escape"))
	if got, want := spoken(), []string{"the fraction with numerator 1 and denominator", "x", "plus 1"}; !reflect.DeepEqual(got, want) {
		t.Errorf("math speech after OK then Escape %q, want %q", got, want)
	}
	// A preset's settings (SetNVDASettings) reach the running MathCAT too:
	// SimpleSpeak with the beep.
	b := &Browser{}
	a = &announcer{nvda: nvdaOf(b), last: &preset.FocusedElement{}}
	b.nvda = a.nvda
	if got := spoken(); !reflect.DeepEqual(got, clear) {
		t.Errorf("math speech with defaults %q, want %q", got, clear)
	}
	set = preset.NVDADefaults()
	set.Math.SpeechSound, set.Math.SpeechStyles = preset.NVDAMathBeep, map[string]string{"en": "SimpleSpeak"}
	SetNVDASettings(b, &set)
	if got, want := spoken(), []string{"(sound: math start beep)", "fraction", "1 over", "x", "plus 1", "end fraction", "(sound: math end beep)"}; !reflect.DeepEqual(got, want) {
		t.Errorf("math speech after SetNVDASettings %q, want %q", got, want)
	}
	for p, want := range map[int]int{100: 7, 50: 5, 1056: 14, 1: 0, 0: 0} {
		if got := mathPauseSlider(p); got != want {
			t.Errorf("pause factor %d on the slider: %d, want %d", p, got, want)
		}
	}
	if mathPauseFactor(7) != 100 || mathPauseFactor(5) != 51 || mathPauseFactor(0) != 0 {
		t.Errorf("slider 7, 5, 0: pause factor %d, %d, %d; want 100, 51, 0", mathPauseFactor(7), mathPauseFactor(5), mathPauseFactor(0))
	}
}

// TestSettingsPanelSynthShortcut: NVDA+Control+S in the settings dialog opens
// the Select Synthesizer dialog modeless (popupSettingsDialog's Show): OK
// rebuilds the voice controls but not the Speech panel's Synthesizer edit,
// and focus goes back to the control that has it; in the dialog itself the key
// focuses it again.
func TestSettingsPanelSynthShortcut(t *testing.T) {
	a := &announcer{nvda: nvdaOf(&Browser{}), last: &preset.FocusedElement{}}
	st := a.nvda
	key := func(k string) string {
		t.Helper()
		return settingsPanelKeyPressed(a, &vbuf{}, parseKey(k))
	}
	openSettingsPanel(a, panelSpeech)
	d := st.settingsPanel
	d.focus = -1
	for i, c := range d.ctls {
		if c.shown != nil && ctlShown(d, c) {
			d.focus = i // a driver setting, gone under No speech
			break
		}
	}
	if d.focus < 0 {
		t.Fatalf("no driver setting in the Speech panel")
	}
	if got := key("NVDA+control+s"); !strings.Contains(got, "modeless") || d.synth == nil || d.synth.modal {
		t.Fatalf("NVDA+Control+S over the settings dialog: %q, dialog %v", got, d.synth)
	}
	if got := key("NVDA+control+s"); !strings.Contains(got, "already open") {
		t.Errorf("NVDA+Control+S in the dialog: %q, want it focused again", got)
	}
	key("End") // No speech
	got := key("Enter")
	if synthOf(st) != synthSilence || d.synth != nil || strings.Contains(got, "Speech panel's control") || !strings.Contains(got, "has focus there") {
		t.Errorf("OK in the modeless dialog: synthesizer %v, result %q", synthOf(st), got)
	}
	if d.focus != firstControl(d) || !ctlShown(d, d.ctls[d.focus]) {
		t.Errorf("focus after the driver setting was destroyed: %d, want the first control %d", d.focus, firstControl(d))
	}
	d.focus = 0
	if fe := settingsControlElement(nil, d); *fe.Value != "Windows OneCore voices" {
		t.Errorf("the Synthesizer edit after the modeless dialog: %q, want the old description", *fe.Value)
	}
	// Change... is modal: OK refreshes the edit.
	d.focus = 1
	key("Enter")
	if !d.synth.modal {
		t.Fatalf("Change... opened a modeless dialog")
	}
	key("End")
	got = key("Enter")
	if !strings.Contains(got, "Speech panel's control that opened it") {
		t.Errorf("OK in the modal dialog: %q", got)
	}
	d.focus = 0
	if fe := settingsControlElement(nil, d); *fe.Value != "No speech" {
		t.Errorf("the Synthesizer edit after Change...: %q", *fe.Value)
	}
}

// testPrivacyPanel: the Privacy and Security panel's Screen Curtain group.
// "Make screen black (immediate effect)" toggles the curtain at once, as
// _ensureScreenCurtainEnableState does: through the warning dialog with
// warnOnLoad on (Yes stores its check box, which the panel's own box then
// shows; No unchecks the box), with the curtain's sounds while
// playToggleSounds is on and none while it is off, temporarily (OK writes
// screenCurtain.enabled only for a toggled box); Cancel puts the curtain
// back (onDiscard).
func testPrivacyPanel(t *testing.T) {
	a := &announcer{nvda: nvdaOf(&Browser{}), last: &preset.FocusedElement{}}
	st := a.nvda
	said := func(f func()) []string {
		from := len(a.said)
		f()
		return preset.NVDASaid(a.said[from:])
	}
	step := func(k string) []string {
		return said(func() { settingsPanelKeyPressed(a, &vbuf{}, parseKey(k)) })
	}
	dialogKey := func(k string) []string {
		return said(func() { curtainDialogKey(a, &vbuf{}, parseKey(k)) })
	}
	const (
		warning = "Enabling Screen Curtain will make the screen of your computer completely black. Ensure you will be able to navigate without any use of your screen before continuing."
		title   = "NVDA Settings: Privacy and Security (normal configuration)"
	)
	warned := func(what string, got []string) {
		t.Helper()
		if len(got) < 7 || !reflect.DeepEqual(got[:4], []string{"(sound: asterisk)", "checked", "Warning", "dialog"}) ||
			!strings.HasPrefix(got[4], warning) || !strings.HasSuffix(got[4], "Do you wish to continue?") ||
			!reflect.DeepEqual(got[5:], []string{"No", "button", "Alt plus N"}) {
			t.Errorf("%s: NVDA %q, want the warning dialog's sound, the box checked, then the dialog on No", what, got)
		}
	}
	back := func(state string) []string {
		return []string{title, "dialog", "Privacy and Security", "property page", "Screen Curtain", "grouping",
			"Make screen black (immediate effect)", "check box", state}
	}

	if got, want := said(func() { openSettingsPanel(a, panelPrivacy) }), back("not checked"); !reflect.DeepEqual(got, want) {
		t.Errorf("open: %q, want %q", got, want)
	}
	// Checked: the warning dialog over the settings dialog; No unchecks
	// the box, the curtain staying off.
	warned("Space", step("Space"))
	if st.curtain.dialog == nil || !st.curtain.dialog.panel || st.curtain.running {
		t.Fatalf("Space: dialog %+v, running %v", st.curtain.dialog, st.curtain.running)
	}
	if got, want := dialogKey("Alt+n"), back("not checked"); !reflect.DeepEqual(got, want) {
		t.Errorf("No: %q, want %q", got, want)
	}
	d := st.settingsPanel
	if st.curtain.dialog != nil || st.curtain.running || valueOf(d, curtainBlackLabel) != 0 || d.privacy.changed {
		t.Errorf("after No: dialog %v, running %v, box %d, changed %v", st.curtain.dialog, st.curtain.running, valueOf(d, curtainBlackLabel), d.privacy.changed)
	}
	// Checked again, the warning unticked in the dialog, Yes: the curtain's
	// sound, then focus back on the box; warnOnLoad is off at once, and
	// the panel's warning box shows it.
	warned("Space again", step("Space"))
	dialogKey("Alt+s")
	if got, want := dialogKey("Alt+y"), append([]string{"(sound: screen curtain on)"}, back("checked")...); !reflect.DeepEqual(got, want) {
		t.Errorf("Yes: %q, want %q", got, want)
	}
	if !st.curtain.running || st.curtainConf.enabled || st.settings.ScreenCurtainWarnOnLoad || valueOf(d, curtainCheckLabel) != 0 || !d.privacy.changed {
		t.Errorf("after Yes: running %v, enabled %v, warnOnLoad %v, warning box %d, changed %v",
			st.curtain.running, st.curtainConf.enabled, st.settings.ScreenCurtainWarnOnLoad, valueOf(d, curtainCheckLabel), d.privacy.changed)
	}
	// Cancel turns it off again (onDiscard), with its sound; warnOnLoad,
	// which the dialog stored, stays off.
	if got := step("Escape"); len(got) == 0 || got[0] != "(sound: screen curtain off)" {
		t.Errorf("Cancel: %q, want the curtain's off sound first", got)
	}
	if st.settingsPanel != nil || st.curtain.running || st.curtainConf.enabled || st.settings.ScreenCurtainWarnOnLoad {
		t.Errorf("after Cancel: dialog %v, running %v, enabled %v, warnOnLoad %v", st.settingsPanel, st.curtain.running, st.curtainConf.enabled, st.settings.ScreenCurtainWarnOnLoad)
	}

	// warnOnLoad off: checked, the curtain goes on at once, its sound
	// before the box's state, with no message; OK writes enabled.
	openSettingsPanel(a, panelPrivacy)
	if got, want := step("Space"), []string{"(sound: screen curtain on)", "checked"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Space, no warning: %q, want %q", got, want)
	}
	if !st.curtain.running || st.curtainConf.enabled {
		t.Errorf("Space, no warning: running %v, enabled %v; want a temporary curtain", st.curtain.running, st.curtainConf.enabled)
	}
	saveAndClose(a)
	if !st.curtain.running || !st.curtainConf.enabled {
		t.Errorf("OK: running %v, enabled %v; want the curtain enabled", st.curtain.running, st.curtainConf.enabled)
	}
	// Opened with the curtain on, the box is checked; OK with it untouched
	// writes nothing of it. The sounds unchecked, toggling is silent.
	openSettingsPanel(a, panelPrivacy)
	d = st.settingsPanel
	if valueOf(d, curtainBlackLabel) != 1 || valueOf(d, curtainSoundsLabel) != 1 {
		t.Errorf("reopened: box %d, sounds %d, want both checked", valueOf(d, curtainBlackLabel), valueOf(d, curtainSoundsLabel))
	}
	if got, want := step("Alt+P"), []string{"Play sound when toggling Screen Curtain", "check box", "not checked", "Alt plus P"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Alt+P: %q, want %q", got, want)
	}
	saveAndClose(a)
	if st.settings.ScreenCurtainPlayToggleSounds || !st.curtainConf.enabled {
		t.Errorf("OK: playToggleSounds %v, enabled %v", st.settings.ScreenCurtainPlayToggleSounds, st.curtainConf.enabled)
	}
	openSettingsPanel(a, panelPrivacy)
	if got, want := step("Space"), []string{"not checked"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Space with the sounds off: %q, want %q", got, want)
	}
	if got := step("Escape"); slices.Contains(got, "(sound: screen curtain on)") || !st.curtain.running {
		t.Errorf("Cancel with the sounds off: %q, running %v; want the curtain back on silently", got, st.curtain.running)
	}
	if got := said(func() { toggleScreenCurtain(a, 0) }); !reflect.DeepEqual(got, []string{"Screen curtain disabled"}) {
		t.Errorf("NVDA+Control+Escape with the sounds off: %q", got)
	}
	// NVDA+Control+R puts the saved settings back (factory defaults here):
	// the warning and the sounds on.
	resetConfig(st, false)
	if !st.settings.ScreenCurtainWarnOnLoad || !st.settings.ScreenCurtainPlayToggleSounds {
		t.Errorf("NVDA+Control+R: warnOnLoad %v, playToggleSounds %v, want both on", st.settings.ScreenCurtainWarnOnLoad, st.settings.ScreenCurtainPlayToggleSounds)
	}
}

// NVDA's Braille panel (BrailleSettingsSubPanel): in its follow cursors
// group, Show cursor and the cursor shape combo boxes (enabled with Show
// cursor checked), its Show messages combo box (Disabled, Use timeout, Show
// indefinitely) and Message timeout (sec) spin control (1 to 20), enabled
// with Use timeout alone (onShowMessagesChange), Move system caret when
// routing review cursor, Read by paragraph and Paragraph start marker,
// Focus context presentation, Show selection, Formatting display (Default
// (Liblouis), Liblouis, Tags), and its Speak character when routing cursor
// in text and Speak when navigating by line or paragraph check boxes, all
// disabled with the braille mode on speech output
// (followCursorGroupBox); Unicode normalization and Interrupt speech while
// scrolling (FeatureFlagCombos, Default (Disabled) and Default (Enabled))
// stay enabled. OK applies them; NVDA+Control+C and NVDA+Control+R save
// and revert them.
func TestSettingsPanelBraille(t *testing.T) {
	step := func(a *announcer, k string) []string {
		t.Helper()
		from := len(a.said)
		settingsPanelKeyPressed(a, &vbuf{}, parseKey(k))
		return preset.NVDASaid(a.said[from:])
	}
	// tabTo tabs to the control first saying label, and returns what it
	// said.
	tabTo := func(a *announcer, label string) []string {
		t.Helper()
		for range 20 {
			if got := step(a, "Tab"); len(got) > 0 && got[0] == label {
				return got
			}
		}
		t.Fatalf("no %q control", label)
		return nil
	}
	a := &announcer{nvda: nvdaOf(&Browser{}), last: &preset.FocusedElement{}}
	st := a.nvda
	openSettingsPanel(a, panelBraille)
	if got, want := preset.NVDASaid(a.said), []string{"NVDA Settings: Braille (normal configuration)", "dialog", "Braille", "property page",
		"Braille display", "grouping", "edit", "read only", "multi line", "Automatic"}; !reflect.DeepEqual(got, want) {
		t.Errorf("the Braille panel: %q, want %q", got, want)
	}
	// Tab goes through NVDA's controls in its order, with its wording.
	for _, want := range [][]string{
		{"Change dot dot dot", "button", "Alt plus H"},
		{"Output table:", "combo box", "Automatic (Unified English Braille Code grade 1)", "collapsed", "Alt plus O"},
		{"Input table:", "combo box", "Automatic (Unified English Braille Code grade 1)", "collapsed", "Alt plus I"},
		{"Braille mode:", "combo box", "follow cursors", "collapsed"},
		{"Expand to computer braille for the word at the cursor", "check box", "checked", "Alt plus X"},
		{"Show cursor", "check box", "checked", "Alt plus S"},
		{"Blink cursor", "check box", "checked"},
		{"Cursor blink rate (ms)", "spin button", "500"},
		{"Cursor shape for focus:", "combo box", "Dots 7 and 8", "collapsed", "Alt plus F"},
		{"Cursor shape for review:", "combo box", "Dot 8", "collapsed", "Alt plus R"},
		{"Show messages", "combo box", "Use timeout", "collapsed"},
		{"Message timeout (sec)", "spin button", "4", "Alt plus T"},
		{"Tether Braille:", "combo box", "automatically", "collapsed", "Alt plus R"},
		{"Move system caret when routing review cursor", "combo box", "Default (Never)", "collapsed", "Alt plus U"},
	} {
		if got := step(a, "Tab"); !reflect.DeepEqual(got, want) {
			t.Errorf("Tab: %q, want %q", got, want)
		}
	}
	for _, want := range [][]string{
		{"Interrupt speech while scrolling", "combo box", "Default (Enabled)", "collapsed", "Alt plus N"},
		{"Automatic scroll rate", "slider", "47", "Alt plus M"},
		{"Use Chinese word segmentation", "check box", "checked", "Alt plus C"},
		{"OK", "button"},
	} {
		if got := tabTo(a, want[0]); !reflect.DeepEqual(got, want) {
			t.Errorf("Tab: %q, want %q", got, want)
		}
	}
	// Tab from the categories list goes into the panel at its Braille
	// display text.
	step(a, "Tab")
	if got, want := step(a, "Tab"), []string{"Categories:", "list", "Alt plus C", "Braille", "3 of 20"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Tab to the categories list: %q, want %q", got, want)
	}
	if got, want := step(a, "Tab"), []string{"Braille", "property page", "Braille display", "grouping", "edit", "read only", "multi line", "Automatic"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Tab from the categories list: %q, want %q", got, want)
	}
	// Enter in the display's text is Change..., whose Select Braille
	// Display dialog isn't simulated: the dialog stays open.
	if r := settingsPanelKeyPressed(a, &vbuf{}, parseKey("Enter")); st.settingsPanel == nil || !strings.Contains(r, "Select Braille Display") {
		t.Errorf("Enter in the Braille display text: %q, open %v", r, st.settingsPanel != nil)
	}
	settingsPanelKeyPressed(a, &vbuf{}, parseKey("Escape"))
	openSettingsPanel(a, panelBraille)
	if got, want := tabTo(a, "Show messages"), []string{"Show messages", "combo box", "Use timeout", "collapsed"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Tab to Show messages: %q, want %q", got, want)
	}
	if got, want := step(a, "Tab"), []string{"Message timeout (sec)", "spin button", "4", "Alt plus T"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Tab to Message timeout: %q, want %q", got, want)
	}
	if got, want := step(a, "ArrowUp"), []string{"5"}; !reflect.DeepEqual(got, want) {
		t.Errorf("ArrowUp: %q, want %q", got, want)
	}
	if got, want := tabTo(a, "Speak character when routing cursor in text"), []string{"Speak character when routing cursor in text", "check box", "not checked", "Alt plus K"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Tab to speak on routing: %q, want %q", got, want)
	}
	if got, want := step(a, "Space"), []string{"checked"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Space: %q, want %q", got, want)
	}
	if got, want := step(a, "Tab"), []string{"Speak when navigating by line or paragraph", "check box", "not checked", "Alt plus L"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Tab to speak on navigating: %q, want %q", got, want)
	}
	if got, want := step(a, "Space"), []string{"checked"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Space: %q, want %q", got, want)
	}
	// Text wrap, after the follow cursors group (BrailleTextWrapFlag's
	// display strings, pgettext "braille text wrap").
	if got, want := step(a, "Tab"), []string{"Text wrap", "combo box", "Default (At word boundaries)", "collapsed", "Alt plus W"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Tab to Text wrap: %q, want %q", got, want)
	}
	for _, want := range []string{"Off", "Show mark when words are cut", "At word boundaries", "At word or syllable boundaries"} {
		if got := step(a, "ArrowDown"); !reflect.DeepEqual(got, []string{want}) {
			t.Errorf("ArrowDown on Text wrap: %q, want %q", got, want)
		}
	}
	step(a, "ArrowUp")
	step(a, "ArrowUp") // Show mark when words are cut
	if got, want := step(a, "Tab"), []string{"Unicode normalization", "combo box", "Default (Disabled)", "collapsed", "Alt plus Z"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Tab to Unicode normalization: %q, want %q", got, want)
	}
	if got, want := step(a, "Tab"), []string{"Interrupt speech while scrolling", "combo box", "Default (Enabled)", "collapsed", "Alt plus N"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Tab to interrupt speech: %q, want %q", got, want)
	}
	if got, want := step(a, "ArrowDown"), []string{"Disabled"}; !reflect.DeepEqual(got, want) {
		t.Errorf("ArrowDown: %q, want %q", got, want)
	}
	saveAndClose(a)
	if st.settings.BrailleMessageTimeout != 5 || preset.NVDABrailleShowMessagesOf(st.settings) != preset.NVDABrailleMessagesUseTimeout {
		t.Errorf("after OK: show messages %q, timeout %d; want useTimeout, 5", st.settings.BrailleShowMessages, st.settings.BrailleMessageTimeout)
	}
	if s := st.settings; !s.BrailleSpeakOnRouting || !s.BrailleSpeakOnNavigatingByUnit || s.BrailleInterruptSpeechWhileScrolling != preset.NVDABoolFlagDisabled {
		t.Errorf("after OK: speak on routing %v, speak on navigating %v, interrupt %q; want true, true, DISABLED",
			s.BrailleSpeakOnRouting, s.BrailleSpeakOnNavigatingByUnit, s.BrailleInterruptSpeechWhileScrolling)
	}
	if s := st.settings; s.BrailleTextWrap != preset.NVDABrailleTextWrapMarkWordCuts {
		t.Errorf("after OK: text wrap %q, want MARK_WORD_CUTS", s.BrailleTextWrap)
	}
	saveConfig(st) // NVDA+Control+C

	// Disabled: the timeout is disabled, so Tab goes past it.
	openSettingsPanel(a, panelBraille)
	tabTo(a, "Show messages")
	if got, want := step(a, "ArrowUp"), []string{"Disabled"}; !reflect.DeepEqual(got, want) {
		t.Errorf("ArrowUp: %q, want %q", got, want)
	}
	if got, want := step(a, "Tab"), []string{"Tether Braille:", "combo box", "automatically", "collapsed", "Alt plus R"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Tab with Disabled: %q, want %q (the timeout disabled)", got, want)
	}
	step(a, "Shift+Tab")
	step(a, "ArrowDown")
	if got, want := step(a, "ArrowDown"), []string{"Show indefinitely"}; !reflect.DeepEqual(got, want) {
		t.Errorf("ArrowDown: %q, want %q", got, want)
	}
	if got := step(a, "Tab"); len(got) == 0 || got[0] != "Tether Braille:" {
		t.Errorf("Tab with Show indefinitely: %q, want the tether combo box (the timeout disabled)", got)
	}
	tabTo(a, "Speak character when routing cursor in text")
	step(a, "Space") // speak on routing off
	step(a, "Tab")
	step(a, "Space") // speak on navigating off
	if got, want := step(a, "Tab"), []string{"Text wrap", "combo box", "Show mark when words are cut", "collapsed", "Alt plus W"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Tab to Text wrap: %q, want %q (saved)", got, want)
	}
	step(a, "ArrowDown")
	step(a, "ArrowDown") // At word or syllable boundaries
	tabTo(a, "Interrupt speech while scrolling")
	if got, want := step(a, "ArrowDown"), []string{"Enabled"}; !reflect.DeepEqual(got, want) {
		t.Errorf("ArrowDown on interrupt speech: %q, want %q", got, want)
	}
	saveAndClose(a)
	if s := st.settings; s.BrailleShowMessages != preset.NVDABrailleMessagesShowIndefinitely || s.BrailleSpeakOnRouting ||
		s.BrailleSpeakOnNavigatingByUnit || s.BrailleInterruptSpeechWhileScrolling != preset.NVDABoolFlagEnabled {
		t.Errorf("after OK: show messages %q, speak on routing %v, speak on navigating %v, interrupt %q; want showIndefinitely, false, false, ENABLED",
			s.BrailleShowMessages, s.BrailleSpeakOnRouting, s.BrailleSpeakOnNavigatingByUnit, s.BrailleInterruptSpeechWhileScrolling)
	}
	if st.settings.BrailleTextWrap != preset.NVDABrailleTextWrapSyllableBoundaries {
		t.Errorf("after OK: text wrap %q, want AT_WORD_OR_SYLLABLE_BOUNDARIES", st.settings.BrailleTextWrap)
	}
	resetConfig(st, false) // NVDA+Control+R
	if st.settings.BrailleTextWrap != preset.NVDABrailleTextWrapMarkWordCuts {
		t.Errorf("after NVDA+Control+R: text wrap %q, want the saved MARK_WORD_CUTS", st.settings.BrailleTextWrap)
	}
	if preset.NVDABrailleShowMessagesOf(st.settings) != preset.NVDABrailleMessagesUseTimeout || st.settings.BrailleMessageTimeout != 5 {
		t.Errorf("after NVDA+Control+R: show messages %q, timeout %d; want the saved useTimeout, 5", st.settings.BrailleShowMessages, st.settings.BrailleMessageTimeout)
	}
	if s := st.settings; !s.BrailleSpeakOnRouting || !s.BrailleSpeakOnNavigatingByUnit || s.BrailleInterruptSpeechWhileScrolling != preset.NVDABoolFlagDisabled {
		t.Errorf("after NVDA+Control+R: speak on routing %v, speak on navigating %v, interrupt %q; want the saved true, true, DISABLED",
			s.BrailleSpeakOnRouting, s.BrailleSpeakOnNavigatingByUnit, s.BrailleInterruptSpeechWhileScrolling)
	}

	// The presentation settings: Show cursor unchecked disables Blink
	// cursor, the blink rate and the shapes (Tab goes past them,
	// onShowCursorChange); Blink cursor unchecked disables the rate
	// (onBlinkCursorChange); Read by paragraph checked enables the marker.
	openSettingsPanel(a, panelBraille)
	tabTo(a, "Show cursor")
	if got, want := step(a, "Space"), []string{"not checked"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Space on Show cursor: %q, want %q", got, want)
	}
	if got := step(a, "Tab"); len(got) == 0 || got[0] != "Show messages" {
		t.Errorf("Tab with Show cursor unchecked: %q, want Show messages (the blink controls and shapes disabled)", got)
	}
	step(a, "Shift+Tab")
	step(a, "Space") // Show cursor checked again
	if got, want := step(a, "Tab"), []string{"Blink cursor", "check box", "checked"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Tab to Blink cursor: %q, want %q", got, want)
	}
	step(a, "Space") // Blink cursor unchecked
	if got := step(a, "Tab"); len(got) == 0 || got[0] != "Cursor shape for focus:" {
		t.Errorf("Tab with Blink cursor unchecked: %q, want the focus shape (the blink rate disabled)", got)
	}
	step(a, "Shift+Tab")
	step(a, "Space") // Blink cursor checked again
	if got, want := step(a, "Tab"), []string{"Cursor blink rate (ms)", "spin button", "500"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Tab to the blink rate: %q, want %q", got, want)
	}
	if got, want := step(a, "ArrowUp"), []string{"501"}; !reflect.DeepEqual(got, want) {
		t.Errorf("ArrowUp on the blink rate: %q, want %q", got, want)
	}
	if got, want := step(a, "Tab"), []string{"Cursor shape for focus:", "combo box", "Dots 7 and 8", "collapsed", "Alt plus F"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Tab to the focus shape: %q, want %q", got, want)
	}
	if got, want := step(a, "ArrowDown"), []string{"Dot 8"}; !reflect.DeepEqual(got, want) {
		t.Errorf("ArrowDown: %q, want %q", got, want)
	}
	if got, want := step(a, "Tab"), []string{"Cursor shape for review:", "combo box", "Dot 8", "collapsed", "Alt plus R"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Tab to the review shape: %q, want %q", got, want)
	}
	if got, want := step(a, "ArrowDown"), []string{"All dots"}; !reflect.DeepEqual(got, want) {
		t.Errorf("ArrowDown: %q, want %q", got, want)
	}
	tabTo(a, "Move system caret when routing review cursor")
	if got, want := step(a, "ArrowDown"), []string{"Never"}; !reflect.DeepEqual(got, want) {
		t.Errorf("ArrowDown on review routing: %q, want %q", got, want)
	}
	step(a, "ArrowDown")
	if got, want := step(a, "Tab"), []string{"Read by paragraph", "check box", "not checked", "Alt plus P"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Tab to Read by paragraph: %q, want %q", got, want)
	}
	if got := step(a, "Tab"); len(got) == 0 || got[0] != "Focus context presentation:" {
		t.Errorf("Tab with Read by paragraph unchecked: %q, want Focus context presentation (the marker disabled)", got)
	}
	step(a, "Shift+Tab")
	step(a, "Space") // Read by paragraph checked
	if got, want := step(a, "Tab"), []string{"Paragraph start marker:", "combo box", "No paragraph start marker (default)", "collapsed"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Tab to the marker: %q, want %q", got, want)
	}
	if got, want := step(a, "ArrowDown"), []string{"Double space (  )"}; !reflect.DeepEqual(got, want) {
		t.Errorf("ArrowDown: %q, want %q", got, want)
	}
	step(a, "ArrowDown") // Pilcrow (¶)
	if got, want := step(a, "Tab"), []string{"Focus context presentation:", "combo box", "Fill display for context changes", "collapsed"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Tab to focus context: %q, want %q", got, want)
	}
	if got, want := step(a, "ArrowDown"), []string{"Always fill display"}; !reflect.DeepEqual(got, want) {
		t.Errorf("ArrowDown: %q, want %q", got, want)
	}
	if got, want := step(a, "Tab"), []string{"Show selection", "combo box", "Default (Enabled)", "collapsed", "Alt plus L"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Tab to Show selection: %q, want %q", got, want)
	}
	if got, want := step(a, "ArrowDown"), []string{"Disabled"}; !reflect.DeepEqual(got, want) {
		t.Errorf("ArrowDown: %q, want %q", got, want)
	}
	// Formatting display, right after Show selection (a FeatureFlagCombo of
	// FontFormattingBrailleModeFlag, default Liblouis).
	if got, want := step(a, "Tab"), []string{"Formatting display", "combo box", "Default (Liblouis)", "collapsed", "Alt plus D"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Tab to Formatting display: %q, want %q", got, want)
	}
	for _, want := range []string{"Liblouis", "Tags"} {
		if got := step(a, "ArrowDown"); !reflect.DeepEqual(got, []string{want}) {
			t.Errorf("ArrowDown on Formatting display: %q, want %q", got, want)
		}
	}
	tabTo(a, "Unicode normalization")
	step(a, "ArrowDown")
	if got, want := step(a, "ArrowDown"), []string{"Enabled"}; !reflect.DeepEqual(got, want) {
		t.Errorf("ArrowDown on Unicode normalization: %q, want %q", got, want)
	}
	saveAndClose(a)
	check := func(when string, s preset.NVDASettings) {
		t.Helper()
		if !s.BrailleShowCursor || s.BrailleCursorShapeFocus != 0x80 || s.BrailleCursorShapeReview != 0xFF ||
			s.BrailleReviewRoutingMovesSystemCaret != preset.NVDAReviewRoutingAutoTethered || !s.BrailleReadByParagraph ||
			s.BrailleParagraphStartMarker != "¶" || s.BrailleFocusContextPresentation != preset.NVDABrailleContextFill ||
			s.BrailleShowSelection != preset.NVDABoolFlagDisabled || s.BrailleUnicodeNormalization != preset.NVDABoolFlagEnabled ||
			s.BrailleFontFormattingDisplay != preset.NVDAFontFormattingTags {
			t.Errorf("%s: show cursor %v, shapes %d %d, review routing %q, by paragraph %v %q, context %q, selection %q, normalization %q, formatting display %q", when,
				s.BrailleShowCursor, s.BrailleCursorShapeFocus, s.BrailleCursorShapeReview, s.BrailleReviewRoutingMovesSystemCaret,
				s.BrailleReadByParagraph, s.BrailleParagraphStartMarker, s.BrailleFocusContextPresentation, s.BrailleShowSelection,
				s.BrailleUnicodeNormalization, s.BrailleFontFormattingDisplay)
		}
	}
	check("after OK", st.settings)
	if got := preset.NVDAInertOf(st.settings, preset.NVDABrailleCursorBlinkRate); got != 501 {
		t.Errorf("after OK: cursor blink rate %d, want 501", got)
	}
	saveConfig(st)
	st.settings.BrailleShowCursor, st.settings.BrailleFocusContextPresentation = false, preset.NVDABrailleContextScroll
	st.settings.BrailleFontFormattingDisplay = preset.NVDAFontFormattingDefault
	resetConfig(st, false)
	check("after NVDA+Control+R", st.settings)

	// Tethered to focus, Move system caret when routing review cursor is
	// disabled (onTetherToChange).
	st.brailleConf.tether = tetherFocus
	openSettingsPanel(a, panelBraille)
	d := st.settingsPanel
	if c := d.ctls[ctlIndex(d.ctls, "Move system caret when ro&uting review cursor")]; c.enabled(d) {
		t.Error("tethered to focus: the review routing combo box is enabled")
	}
	settingsPanelKeyPressed(a, &vbuf{}, parseKey("Escape"))
	st.brailleConf.tether = tetherAuto

	// The braille mode on speech output: the group is disabled; the
	// display, the tables, the mode and the controls after the group
	// (added to sHelper, not the group) are not.
	st.brailleConf.speechOutput = true
	openSettingsPanel(a, panelBraille)
	d = st.settingsPanel
	outside := []string{"", "C&hange...", "&Output table:", "&Input table:", brailleModeLabel, "Text &wrap", "Unicode normali&zation",
		"I&nterrupt speech while scrolling", "Auto&matic scroll rate", "Use &Chinese word segmentation"}
	for i, c := range d.ctls {
		if want := slices.Contains(outside, c.label); c.enabled != nil && c.enabled(d) != want || c.enabled == nil && !want {
			t.Errorf("speech output mode: %s (%d) enabled %v, want %v", c.label, i, c.enabled == nil || c.enabled(d), want)
		}
	}
	if got, want := tabTo(a, "Braille mode:"), []string{"Braille mode:", "combo box", "display speech output", "collapsed"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Tab to Braille mode: %q, want %q", got, want)
	}
	if got := step(a, "Tab"); len(got) == 0 || got[0] != "Text wrap" {
		t.Errorf("Tab with display speech output: %q, want Text wrap (the group disabled)", got)
	}
	settingsPanelKeyPressed(a, &vbuf{}, parseKey("Escape"))
}

// The Braille panel's Braille mode and Tether Braille combo boxes are
// braille.mode and braille.tetherTo, which NVDA+Alt+T and NVDA+Control+T
// change: choosing an option enables or disables the follow cursors group
// (_onModeChange) and the review routing combo box (onTetherToChange) at
// once, and OK sets them (onSave). Its Automatic scroll rate slider is
// braille.autoScrollRate as a percentage of its range (valueToPercentage),
// written back as percentageToValue's; the tables, Expand to computer
// braille, the blink settings and Use Chinese word segmentation are inert.
func TestSettingsPanelBrailleModeAndTether(t *testing.T) {
	a := &announcer{nvda: nvdaOf(&Browser{}), last: &preset.FocusedElement{}}
	st := a.nvda
	saidOf := func(f func()) []string {
		from := len(a.said)
		f()
		return preset.NVDASaid(a.said[from:])
	}
	step := func(k string) []string {
		t.Helper()
		from := len(a.said)
		settingsPanelKeyPressed(a, &vbuf{}, parseKey(k))
		return preset.NVDASaid(a.said[from:])
	}
	tabTo := func(label string) []string {
		t.Helper()
		for range 40 {
			if got := step("Tab"); len(got) > 0 && got[0] == label {
				return got
			}
		}
		t.Fatalf("no %q control", label)
		return nil
	}
	openSettingsPanel(a, panelBraille)
	tabTo("Output table:")
	if got, want := step("ArrowDown"), []string{"Afrikaans grade 1"}; !reflect.DeepEqual(got, want) {
		t.Errorf("ArrowDown on Output table: %q, want %q", got, want)
	}
	tabTo("Braille mode:")
	if got, want := step("ArrowDown"), []string{"display speech output"}; !reflect.DeepEqual(got, want) {
		t.Errorf("ArrowDown on Braille mode: %q, want %q", got, want)
	}
	if got := step("Tab"); len(got) == 0 || got[0] != "Text wrap" {
		t.Errorf("Tab after display speech output: %q, want Text wrap (the group disabled at once)", got)
	}
	step("Shift+Tab")
	step("ArrowUp") // follow cursors
	if got := step("Tab"); len(got) == 0 || got[0] != "Expand to computer braille for the word at the cursor" {
		t.Errorf("Tab after follow cursors: %q, want Expand to computer braille (the group enabled again)", got)
	}
	step("Space") // Expand to computer braille off
	if got, want := tabTo("Tether Braille:"), []string{"Tether Braille:", "combo box", "automatically", "collapsed", "Alt plus R"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Tab to Tether Braille: %q, want %q", got, want)
	}
	if got, want := step("ArrowDown"), []string{"to focus"}; !reflect.DeepEqual(got, want) {
		t.Errorf("ArrowDown on Tether Braille: %q, want %q", got, want)
	}
	if got := step("Tab"); len(got) == 0 || got[0] != "Read by paragraph" {
		t.Errorf("Tab tethered to focus: %q, want Read by paragraph (the review routing combo box disabled at once)", got)
	}
	step("Shift+Tab")
	if got, want := step("ArrowDown"), []string{"to review"}; !reflect.DeepEqual(got, want) {
		t.Errorf("ArrowDown on Tether Braille: %q, want %q", got, want)
	}
	if got := step("Tab"); len(got) == 0 || got[0] != "Move system caret when routing review cursor" {
		t.Errorf("Tab tethered to review: %q, want the review routing combo box", got)
	}
	tabTo("Automatic scroll rate")
	if got, want := step("ArrowRight"), []string{"48"}; !reflect.DeepEqual(got, want) {
		t.Errorf("ArrowRight on the scroll rate: %q, want %q", got, want)
	}
	if got, want := step("Tab"), []string{"Use Chinese word segmentation", "check box", "checked", "Alt plus C"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Tab to Chinese word segmentation: %q, want %q", got, want)
	}
	step("Space")
	saveAndClose(a)
	if c := st.brailleConf; c.speechOutput || c.tether != tetherReview || c.scrollRate != 1+19*0.48 {
		t.Errorf("after OK: speech output %v, tether %v, scroll rate %v; want false, to review, %v", c.speechOutput, c.tether, c.scrollRate, 1+19*0.48)
	}
	for k, want := range map[preset.NVDAInertSetting]int{
		preset.NVDABrailleTranslationTable: 1, preset.NVDABrailleInputTable: 0, preset.NVDABrailleExpandAtCursor: 0,
		preset.NVDAUseChineseWordSegmentation: 0, preset.NVDABrailleCursorBlink: 1, preset.NVDABrailleCursorBlinkRate: 500,
	} {
		if got := preset.NVDAInertOf(st.settings, k); got != want {
			t.Errorf("after OK: %s %d, want %d", k, got, want)
		}
	}
	// NVDA+Alt+L then says the rate the panel set, a step on.
	if got := saidOf(func() { magnifierBrailleKey(a, st, parseKey("NVDA+alt+l"), action.NVDAModeBrowse) }); !reflect.DeepEqual(got, []string{"Scroll rate 51"}) {
		t.Errorf("NVDA+Alt+L after the panel: %q, want Scroll rate 51", got)
	}

	// Display speech output chosen in the panel is NVDA+Alt+T's mode: the
	// panel opens with it, and NVDA+Control+T is then refused.
	openSettingsPanel(a, panelBraille)
	tabTo("Braille mode:")
	step("ArrowDown")
	saveAndClose(a)
	if !st.brailleConf.speechOutput {
		t.Error("after OK with display speech output: the braille mode follows cursors")
	}
	if got := saidOf(func() { magnifierBrailleKey(a, st, parseKey("NVDA+control+t"), action.NVDAModeBrowse) }); !reflect.DeepEqual(got, []string{"Action unavailable while the braille mode is set to speech output"}) {
		t.Errorf("NVDA+Control+T after the panel set speech output: %q", got)
	}
	// NVDA+Alt+T and NVDA+Control+T change what the panel shows.
	magnifierBrailleKey(a, st, parseKey("NVDA+alt+t"), action.NVDAModeBrowse)
	magnifierBrailleKey(a, st, parseKey("NVDA+control+t"), action.NVDAModeBrowse) // to review → automatically
	openSettingsPanel(a, panelBraille)
	if got := tabTo("Braille mode:"); len(got) < 3 || got[2] != "follow cursors" {
		t.Errorf("Braille mode after NVDA+Alt+T: %q, want follow cursors", got)
	}
	if got := tabTo("Tether Braille:"); len(got) < 3 || got[2] != "automatically" {
		t.Errorf("Tether Braille after NVDA+Control+T: %q, want automatically", got)
	}
	settingsPanelKeyPressed(a, &vbuf{}, parseKey("Escape"))
}

// The Output and Input tables' "Automatic" option names the table
// getDefaultTableForCurLang gives NVDA's language: the language's, its
// root's, else Unified English Braille Code grade 1.
func TestSettingsPanelBrailleAutoTable(t *testing.T) {
	for _, c := range []struct {
		lang          string
		output, input string
	}{
		{"en", "en-ueb-g1.ctb", "en-ueb-g1.ctb"},
		{"de", "de-g1.ctb", "de-g1-detailed.ctb"},
		{"de_CH", "de-g1.ctb", "de-g1-detailed.ctb"},
		{"bg", "bg.utb", "bg.ctb"},
		{"zh_TW", "zh-tw.ctb", "zh-tw.ctb"},
		{"xx", "en-ueb-g1.ctb", "en-ueb-g1.ctb"},
	} {
		if got := preset.NVDABrailleAutoTable(c.lang, true).File; got != c.output {
			t.Errorf("%s: output table %s, want %s", c.lang, got, c.output)
		}
		if got := preset.NVDABrailleAutoTable(c.lang, false).File; got != c.input {
			t.Errorf("%s: input table %s, want %s", c.lang, got, c.input)
		}
	}
	if got := choiceLabel(nil, &settingsPanel{}, brailleTableChoices(true)[0]); got != "Automatic (Unified English Braille Code grade 1)" {
		t.Errorf("the output table's first option: %q", got)
	}
	out, in := preset.NVDABrailleTables(true), preset.NVDABrailleTables(false)
	if len(out) != 220 || len(in) != 199 || out[0].Name != "Afrikaans grade 1" {
		t.Errorf("%d output tables (first %q), %d input tables; want 220 (Afrikaans grade 1), 199", len(out), out[0].Name, len(in))
	}
}

// A cursor shape that isn't one of NVDA's three shows with no selection
// and no value; ArrowDown goes to the first, and OK with no change saves
// cursorShapes[-1] (All dots, 255).
func TestSettingsPanelBrailleUnknownShape(t *testing.T) {
	a := &announcer{nvda: nvdaOf(&Browser{}), last: &preset.FocusedElement{}}
	st := a.nvda
	st.settings.BrailleCursorShapeFocus = 0x01
	step := func(k string) []string {
		from := len(a.said)
		settingsPanelKeyPressed(a, &vbuf{}, parseKey(k))
		return preset.NVDASaid(a.said[from:])
	}
	openSettingsPanel(a, panelBraille)
	// toShape tabs to the focus shape, giving what it says.
	toShape := func() []string {
		for range 10 {
			if got := step("Tab"); len(got) > 0 && got[0] == "Cursor shape for focus:" {
				return got
			}
		}
		return nil
	}
	got := toShape()
	if len(got) < 3 || got[0] != "Cursor shape for focus:" || got[1] != "combo box" || got[2] != "collapsed" {
		t.Errorf("Tab to the focus shape: %q, want no value between combo box and collapsed", got)
	}
	saveAndClose(a)
	if st.settings.BrailleCursorShapeFocus != 0xFF {
		t.Errorf("OK saved the focus shape %#x, want 0xff", st.settings.BrailleCursorShapeFocus)
	}
	st.settings.BrailleCursorShapeFocus = 0x01
	openSettingsPanel(a, panelBraille)
	toShape()
	first := step("ArrowDown")
	if len(first) != 1 || first[0] != "Dots 7 and 8" {
		t.Errorf("ArrowDown: %q, want the first shape (Dots 7 and 8)", first)
	}
}
