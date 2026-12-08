package session

import (
	"reflect"
	"slices"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// Keys a preset binds to globalCommands' unbound scripts (NVDA's Input
// Gestures): NVDA+Alt+L toggles report links, saying "report links off",
// and the next line is read without "link"; J, a character key, is trapped
// in browse mode (a beep), toggles with single letter navigation off and in
// focus mode; H keeps browse mode's quick navigation. Input help describes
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

	// Input help says the script's description; a key browse mode has its
	// own script for says that one's.
	browseStep(t, b, press("NVDA+1"))
	for _, c := range []struct {
		key  string
		want []string
	}{
		{"NVDA+Alt+l", []string{"NVDA plus alt plus l", "Toggles on and off the reporting of links"}},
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
