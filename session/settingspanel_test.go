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
	a.nvda.settingsPanel = nil
	if !a.nvda.settings.ReportKeyboardShortcuts {
		t.Error("Escape saved the change")
	}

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
}

// saveAndClose is OK without the page: the settings saved, the dialog
// closed (returnToDocument needs a page).
func saveAndClose(a *announcer) {
	d := a.nvda.settingsPanel
	commitSpin(d)
	a.nvda.settings = savedSettings(a.nvda.settings, d)
	a.nvda.settingsPanel = nil
}
