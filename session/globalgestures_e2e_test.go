package session

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// Keys a preset binds to globalCommands' unbound scripts (NVDA's Input
// Gestures): NVDA+Alt+L toggles report links, saying "report links off",
// and the next line is read without "link"; J, a character key, is trapped
// in browse mode (a beep), toggles with single letter navigation off and in
// focus mode; H keeps browse mode's quick navigation. NVDA+Shift+J,
// toggleKeyboardLayout, says "laptop layout", after which NVDA+L reads the
// current line, and "desktop layout" again. Input help describes
// the key with the script's description.
func TestE2ENVDACustomGlobalGestures(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/blank")
	do(t, b, js(`document.body.innerHTML = '<h1>Top</h1>'
		+ '<p>Intro</p>'
		+ '<p>See <a href="/docs">the docs</a> now</p>'
		+ '<p>Go <a href="/home">home</a> please</p>'
		+ '<p><input aria-label="Name"></p>'`))
	s := preset.NVDADefaults()
	s.Gestures = map[string]string{
		"kb:nvda+alt+l": "toggleReportLinks", "kb:j": "toggleReportLinks", "kb:h": "toggleReportHeadings",
		"kb:NVDA+shift+j": "toggleKeyboardLayout",
	}
	SetNVDASettings(b, &s)
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"), press("ArrowDown"))
	for i, c := range []struct {
		key   string
		want  []string
		links bool
	}{
		{"NVDA+Alt+l", []string{"report links off"}, false},
		{"ArrowDown", []string{"See", "the docs", "now"}, false},
		// J is a character key: browse mode traps it, its own binding
		// unused.
		{"j", []string{nvdaDefaultBeep}, false},
		{"NVDA+Alt+l", []string{"report links on"}, true},
		{"ArrowDown", []string{"Go", "link", "home", "please"}, true},
		// H keeps its quick navigation in browse mode.
		{"Shift+h", []string{"Top", "heading", "level 1"}, true},
		// With single letter navigation off, J goes on to the global binding.
		{"NVDA+Shift+Space", []string{"Single letter navigation off"}, true},
		{"j", []string{"report links off"}, false},
		{"NVDA+Shift+Space", []string{"Single letter navigation on"}, false},
	} {
		nvda, _, _ := browseStep(t, b, press(c.key))
		if !reflect.DeepEqual(nvda, c.want) {
			t.Errorf("%d: %s: NVDA %q, want %q", i, c.key, nvda, c.want)
		}
		if NVDASettings(b).ReportLinks != c.links {
			t.Errorf("%d: %s: report links %v, want %v", i, c.key, NVDASettings(b).ReportLinks, c.links)
		}
	}

	// toggleKeyboardLayout switches to the laptop layout, whose NVDA+L
	// reads the current line at once, and back; the saved layout stays
	// desktop.
	if nvda, _, _ := browseStep(t, b, press("NVDA+Shift+j")); !reflect.DeepEqual(nvda, []string{"laptop layout"}) {
		t.Errorf("toggleKeyboardLayout: NVDA %q, want laptop layout", nvda)
	}
	if NVDAKeyboardLayout(b) != preset.NVDAKeyboardLaptop {
		t.Errorf("layout %q after toggleKeyboardLayout, want laptop", NVDAKeyboardLayout(b))
	}
	if nvda, _, _ := browseStep(t, b, press("NVDA+l")); !reflect.DeepEqual(nvda, []string{"heading", "level 1", "Top"}) {
		t.Errorf("laptop layout, NVDA+L: NVDA %q, want the current line", nvda)
	}
	if nvda, _, _ := browseStep(t, b, press("NVDA+Shift+j")); !reflect.DeepEqual(nvda, []string{"desktop layout"}) {
		t.Errorf("toggleKeyboardLayout again: NVDA %q, want desktop layout", nvda)
	}
	if NVDAKeyboardLayout(b) != preset.NVDAKeyboardDesktop || savedConfig(b.nvda).layout == preset.NVDAKeyboardLaptop {
		t.Errorf("layout %q (saved %q) after toggling back, want desktop", NVDAKeyboardLayout(b), savedConfig(b.nvda).layout)
	}

	// Input help says the script's description; a key browse mode has its
	// own script for says that one's.
	browseStep(t, b, press("NVDA+1"))
	for _, c := range []struct {
		key  string
		want []string
	}{
		{"NVDA+Alt+l", []string{"NVDA plus alt plus l", "Toggles on and off the reporting of links"}},
		{"NVDA+Shift+j", []string{"NVDA plus shift plus j", "Toggles between desktop and laptop keyboard layout"}},
		{"h", []string{"h", "moves to the next heading"}},
		{"j", []string{"j"}},
	} {
		if nvda, _, _ := browseStep(t, b, press(c.key)); !reflect.DeepEqual(nvda, c.want) {
			t.Errorf("input help, %s: NVDA %q, want %q", c.key, nvda, c.want)
		}
	}
	browseStep(t, b, press("NVDA+1"))
	if NVDASettings(b).ReportLinks {
		t.Error("input help toggled report links")
	}
	if NVDAKeyboardLayout(b) != preset.NVDAKeyboardDesktop {
		t.Error("input help toggled the keyboard layout")
	}

	// In focus mode, in a text field, J toggles too and types nothing.
	browseStep(t, b, press("e"), press("Enter"))
	if NVDAMode(b) != action.NVDAModeFocus {
		t.Fatalf("mode %q in the field, want focus", NVDAMode(b))
	}
	nvda, _, _ := browseStep(t, b, press("j"))
	if !reflect.DeepEqual(nvda, []string{"report links on"}) || !NVDASettings(b).ReportLinks {
		t.Errorf("focus mode, j: NVDA %q, report links %v", nvda, NVDASettings(b).ReportLinks)
	}
	if v, _ := b.active.Evaluate(`() => document.querySelector('input').value`); v != "" {
		t.Errorf("the field has %q: the bound key reached the page", v)
	}
	if nvda, _, _ := browseStep(t, b, press("h")); !slices.Contains(nvda, "report headings off") || NVDASettings(b).ReportHeadings {
		t.Errorf("focus mode, h: NVDA %q, report headings %v", nvda, NVDASettings(b).ReportHeadings)
	}
}

// Keys a preset binds to globalCommands' unbound scripts that report
// something: the language at the caret ("German (not supported)"; the
// page's own, the browser's en-US, "English (United States)"), the symbol
// at the review cursor ("and"; pressed twice, in a window), the link's
// destination in a window, the caret's, focus's and navigator object's
// locations, the configuration profile, simple review mode's toggle and the
// Review Cursor, Advanced and Math panels, in browse and focus mode; in
// on-demand speech mode only those marked speakOnDemand speak.
func TestE2ENVDACustomGlobalGesturesReports(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/blank")
	do(t, b, js(`document.body.innerHTML = '<p lang="de">Guten Tag</p>'
		+ '<p>&amp; more</p>'
		+ '<p><a href="/docs">the docs</a></p>'
		+ '<p><input aria-label="Name"></p>'`))
	s := preset.NVDADefaults()
	s.Gestures = map[string]string{
		"kb:nvda+alt+c": "reportCaretLanguage", "kb:nvda+alt+y": "review_currentSymbol",
		"kb:nvda+alt+n": "reportLinkDestinationInWindow", "kb:nvda+alt+p": "reportActiveConfigurationProfile",
		"kb:nvda+alt+s": "toggleSimpleReviewMode", "kb:nvda+alt+r": "activateReviewCursorDialog",
		"kb:nvda+alt+o": "reportFocusObjectLocation", "kb:nvda+alt+v": "reportCaretLocation",
		"kb:nvda+alt+b": "reportCurrentNavigatorObjectLocation", "kb:nvda+alt+w": "reportReviewCursorLocation",
		"kb:nvda+alt+a": "activateAdvancedSettings", "kb:nvda+alt+m": "activateMathSettings",
	}
	SetNVDASettings(b, &s)
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"))
	for i, c := range []struct {
		key  string
		want []string // nil: not checked
	}{
		{"NVDA+Alt+c", []string{"German (not supported)"}},
		{"NVDA+Alt+y", []string{"No symbol replacement"}}, // "G"
		{"NVDA+Alt+p", []string{"normal configuration profile active"}},
		{"NVDA+Alt+s", []string{"Simple review mode off"}},
		{"NVDA+Alt+s", []string{"Simple review mode on"}},
		{"ArrowDown", nil},
		{"NVDA+Alt+c", []string{"English (United States)"}},
		{"NVDA+Alt+y", []string{"and"}},
		{"NVDA+Alt+n", []string{"Not a link."}},
	} {
		nvda, _, results := browseStep(t, b, press(c.key))
		if c.want != nil && !reflect.DeepEqual(nvda, c.want) {
			t.Errorf("%d: %s: NVDA %q, want %q", i, c.key, nvda, c.want)
		}
		if len(results) != 1 {
			t.Errorf("%d: %s: results %q", i, c.key, results)
		}
	}
	if NVDASettings(b).SimpleReviewMode != true {
		t.Error("simple review mode left off")
	}
	// Pressed twice, the symbol and its replacement in a window.
	browseStep(t, b, press("NVDA+Alt+y"))
	if b.nvda.message != nil {
		t.Error("review_currentSymbol once opened a window")
	}
	browseStep(t, b, press("NVDA+Alt+y"))
	if m := b.nvda.message; m == nil || m.title != "Expanded symbol (English (United States))" || m.text != "Character: &\nReplacement: and" {
		t.Errorf("review_currentSymbol twice: message %+v", m)
	}
	browseStep(t, b, press("Escape"))
	// The link's destination, in a window at the first press.
	browseStep(t, b, press("ArrowDown"))
	if _, _, results := browseStep(t, b, press("NVDA+Alt+n")); len(results) != 1 || !strings.Contains(results[0], "window") {
		t.Errorf("reportLinkDestinationInWindow: results %q", results)
	}
	if m := b.nvda.message; m == nil || m.title != "Destination of: the docs" || !strings.HasSuffix(m.text, "/docs") {
		t.Errorf("reportLinkDestinationInWindow: message %+v", m)
	}
	browseStep(t, b, press("Escape"))
	// Locations, in screen pixels and as parts of the screen.
	for _, c := range []struct{ key, prefix string }{
		{"NVDA+Alt+v", "Positioned at "},
		{"NVDA+Alt+w", "Positioned at "},
		{"NVDA+Alt+b", "Object edges positioned "},
		{"NVDA+Alt+o", "Object edges positioned "},
	} {
		if nvda, _, _ := browseStep(t, b, press(c.key)); len(nvda) != 1 || !strings.HasPrefix(nvda[0], c.prefix) {
			t.Errorf("%s: NVDA %q, want %q…", c.key, nvda, c.prefix)
		}
	}
	// On-demand speech: the speakOnDemand scripts speak, the toggle doesn't.
	b.nvda.speech = preset.NVDASpeechOnDemand
	if nvda, _, _ := browseStep(t, b, press("NVDA+Alt+c")); !reflect.DeepEqual(nvda, []string{"English (United States)"}) {
		t.Errorf("on-demand, reportCaretLanguage: NVDA %q", nvda)
	}
	if nvda, _, _ := browseStep(t, b, press("NVDA+Alt+s")); len(nvda) != 0 || NVDASettings(b).SimpleReviewMode {
		t.Errorf("on-demand, toggleSimpleReviewMode: NVDA %q, simple review mode %v", nvda, NVDASettings(b).SimpleReviewMode)
	}
	b.nvda.speech = preset.NVDASpeechTalk
	browseStep(t, b, press("NVDA+Alt+s"))
	// The Review Cursor panel opens; Escape cancels it.
	browseStep(t, b, press("NVDA+Alt+r"))
	if d := b.nvda.settingsPanel; d == nil || d.kind != panelReviewCursor {
		t.Errorf("activateReviewCursorDialog: panel %+v", d)
	}
	browseStep(t, b, press("Escape"))
	if b.nvda.settingsPanel != nil {
		t.Error("the Review Cursor panel stayed open")
	}
	// The Advanced panel opens on its warning check box; Math's has no
	// controls, so focus is on the categories list.
	for _, c := range []struct {
		key  string
		kind settingsPanelKind
		want []string
	}{
		{"NVDA+Alt+a", panelAdvanced, []string{"NVDA Settings: Advanced (normal configuration)", "dialog", "Advanced", "property page",
			"Warning! The following settings are for advanced users. Changing them may cause NVDA to function incorrectly. " +
				"Please only change these if you know what you are doing or have been specifically instructed by NVDA developers.",
			"I understand that changing these settings may cause NVDA to function incorrectly.", "check box", "not checked"}},
		{"NVDA+Alt+m", panelMath, []string{"NVDA Settings: Math (normal configuration)", "dialog", "Categories:", "list", "Alt plus C", "Math", "17 of 20"}},
	} {
		nvda, _, results := browseStep(t, b, press(c.key))
		if d := b.nvda.settingsPanel; d == nil || d.kind != c.kind {
			t.Errorf("%s: panel %+v, want %s", c.key, d, settingsPanels[c.kind].title)
		}
		if !reflect.DeepEqual(nvda, c.want) {
			t.Errorf("%s: NVDA %q, want %q", c.key, nvda, c.want)
		}
		if len(results) != 1 || !strings.Contains(results[0], settingsPanels[c.kind].title+" panel") {
			t.Errorf("%s: results %q", c.key, results)
		}
		browseStep(t, b, press("Escape"))
		if b.nvda.settingsPanel != nil {
			t.Errorf("%s: the panel stayed open", c.key)
		}
	}
	// In focus mode, in the field: its language, and the focus's location.
	browseStep(t, b, press("e"), press("Enter"))
	if NVDAMode(b) != action.NVDAModeFocus {
		t.Fatalf("mode %q in the field, want focus", NVDAMode(b))
	}
	if nvda, _, _ := browseStep(t, b, press("NVDA+Alt+c")); !reflect.DeepEqual(nvda, []string{"English (United States)"}) {
		t.Errorf("focus mode, reportCaretLanguage: NVDA %q", nvda)
	}
	if nvda, _, _ := browseStep(t, b, press("NVDA+Alt+o")); len(nvda) != 1 || !strings.HasPrefix(nvda[0], "Object edges positioned ") {
		t.Errorf("focus mode, reportFocusObjectLocation: NVDA %q", nvda)
	}
	if v, _ := b.active.Evaluate(`() => document.querySelector('input').value`); v != "" {
		t.Errorf("the field has %q: a bound key reached the page", v)
	}
}
