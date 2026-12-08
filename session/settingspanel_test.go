package session

import (
	"reflect"
	"testing"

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

	// Escape drops the changes.
	open(a, panelObjectPresentation)
	if got, want := step(a, "Space"), []string{"not checked"}; !reflect.DeepEqual(got, want) {
		t.Errorf("object presentation Space: %q, want %q", got, want)
	}
	// Focus mode with an announced element, so closing needs no page.
	a.last = &preset.FocusedElement{}
	settingsPanelKeyPressed(a, &vbuf{}, parseKey("Escape"))
	if a.nvda.settingsPanel != nil {
		t.Error("still open after Escape")
	}
	if !a.nvda.settings.ReportKeyboardShortcuts {
		t.Error("Escape saved the change")
	}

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

	// Speech (NVDA+Control+V): the voice panel's controls, the dialog and
	// the property page as the other panels have them.
	a = &announcer{nvda: nvdaOf(&Browser{}), last: &preset.FocusedElement{}} // focus mode: closing needs no page
	if got, want := open(a, panelSpeech), []string{
		"NVDA Settings: Speech (normal configuration)", "dialog", "Speech", "property page",
		"Automatic language switching (when supported)", "check box", "checked",
	}; !reflect.DeepEqual(got, want) {
		t.Errorf("speech open: %q, want %q", got, want)
	}
	if got, want := step(a, "Alt+L"), []string{"Punctuation slash symbol level:", "combo box", "some", "collapsed", "Alt plus L"}; !reflect.DeepEqual(got, want) {
		t.Errorf("speech Alt+L: %q, want %q", got, want)
	}
	step(a, "ArrowDown")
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

	// Keyboard (NVDA+Control+K): the layout, a check list of modifier keys
	// (the Insert keys stay NVDA keys), typing echo. The symbol level just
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
	if got := step(a, "Space"); len(got) != 0 || a.nvda.settingsPanel.vals[1] != 0b111 {
		t.Errorf("an Insert key toggled: %q", got)
	}
	if got, want := step(a, "Alt+C"), []string{"Speak typed characters:", "combo box", "Only in edit controls", "collapsed", "Alt plus C"}; !reflect.DeepEqual(got, want) {
		t.Errorf("keyboard Alt+C: %q, want %q", got, want)
	}
	if got, want := step(a, "ArrowUp"), []string{"Off"}; !reflect.DeepEqual(got, want) {
		t.Errorf("typed characters ArrowUp: %q, want %q", got, want)
	}
	saveAndClose(a)
	if s := a.nvda.settings; s.SpeakTypedCharacters != preset.NVDAEchoOff || !s.CapsLockNVDAKey || a.nvda.layout != preset.NVDAKeyboardLaptop {
		t.Errorf("keyboard after OK: typed characters %q, Caps Lock %v, layout %q", s.SpeakTypedCharacters, s.CapsLockNVDAKey, a.nvda.layout)
	}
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
		"Enable mouse tracking", "check box", "checked", "Alt plus T",
	}; !reflect.DeepEqual(got, want) {
		t.Errorf("mouse open: %q, want %q", got, want)
	}
	step(a, "Tab")
	if got, want := step(a, "ArrowLeft"), []string{"line"}; !reflect.DeepEqual(got, want) {
		t.Errorf("text unit ArrowLeft: %q, want %q", got, want)
	}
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
	// Control+Tab: the next panel, Input Composition, has no control
	// simulated, so focus is on the list.
	if got, want := step(a, "Control+Tab"), []string{"Categories:", "list", "Alt plus C", "Input Composition", "11 of 20"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Control+Tab: %q, want %q", got, want)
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
		t.Errorf("after OK on three panels: text unit %q, follow focus %v, simple review mode %v, paragraph style %q", s.MouseTextUnit, s.FollowFocus, s.SimpleReviewMode, s.ParagraphStyle)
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
	if s := a.nvda.settings; !s.MouseTracking || s.FollowFocus {
		t.Errorf("Escape saved: mouse tracking %v, follow focus %v", s.MouseTracking, s.FollowFocus)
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
	// it, focus staying there, nothing said) sets the annotations back, but
	// with the warning box unchecked OK doesn't save them
	// (haveConfigDefaultsBeenRestored wants Speak passwords checked).
	d = advanced()
	step(a, "Tab")
	step(a, "Tab")
	if got := step(a, "Enter"); len(got) != 0 || a.nvda.settingsPanel == nil || d.ctls[d.focus].label != "Restore defaults" {
		t.Fatalf("Enter on Restore defaults: %q, want nothing, the dialog open on the button", got)
	}
	if d.vals[2] != 1 || d.vals[3] != 1 || d.vals[0] != 0 {
		t.Errorf("after Restore defaults: values %v, want the annotations checked, the warning box not", d.vals)
	}
	saveAndClose(a)
	if s := a.nvda.settings; s.ReportDetails || s.ReportAriaDescription {
		t.Errorf("defaults restored with the warning box unchecked were saved: details %v, aria-description %v", s.ReportDetails, s.ReportAriaDescription)
	}
	// With the warning box checked, they are.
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
	advanced()
	step(a, "Tab")
	step(a, "Space")
	for range 3 {
		step(a, "Tab")
	}
	step(a, "Space")
	step(a, "Shift+Tab")
	step(a, "Shift+Tab")
	step(a, "Shift+Tab")
	step(a, "Space")
	saveAndClose(a)
	if !reflect.DeepEqual(a.nvda.settings, preset.NVDADefaults()) {
		t.Errorf("Advanced with the warning box unchecked saved: %+v", a.nvda.settings)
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
