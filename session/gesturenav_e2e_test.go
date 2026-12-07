package session

import (
	"reflect"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// Keys a preset binds to browse mode's unbound quick navigation scripts
// (NVDA's Input Gestures): J / Shift+J to articles, Y / Shift+Y to toggle
// buttons, H to tabs instead of headings, and Alt+Shift+R to references,
// which Chrome's buffer can't search. Each reads what it moves to, or says
// NVDA's "no next …"; input help describes the key with the script's
// description.
func TestE2ENVDACustomQuickNav(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/blank")
	do(t, b, js(`document.body.innerHTML = '<h1>Top</h1>'
		+ '<article><p>Native article</p></article>'
		+ '<div role="article"><p>First news line</p><p>Second news line</p></div>'
		+ '<p><button aria-pressed="false">Mute</button> <button>Plain</button></p>'
		+ '<p><button role="switch" aria-checked="true">Wifi</button></p>'
		+ '<p>The end</p>'`))
	s := preset.NVDADefaults()
	s.Gestures = map[string]string{
		"kb:j": "nextArticle", "kb:shift+j": "previousArticle",
		"y": "nextToggleButton", "kb:shift+y": "previousToggleButton",
		"kb:h": "nextTab", "kb:alt+shift+r": "nextReference",
	}
	SetNVDASettings(b, &s)
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"))
	for _, c := range []struct {
		key  string
		want []string
	}{
		// The role="article" one, read whole (no readUnit): a native
		// <article> has no xml-roles, so it isn't found. Articles are
		// layout with reportArticles off, NVDA's default.
		{"j", []string{"First news line", "Second news line"}},
		{"j", []string{"no next article"}},
		{"y", []string{"Mute", "toggle button", "not pressed"}},
		// A switch is an IA2_ROLE_TOGGLE_BUTTON too.
		{"y", []string{"Wifi", "switch", "on"}},
		{"y", []string{"no next toggle button"}},
		{"Shift+Y", []string{"Mute", "toggle button", "not pressed"}},
		{"Shift+Y", []string{"no previous toggle button"}},
		{"Shift+J", []string{"First news line", "Second news line"}},
		{"Shift+J", []string{"no previous article"}},
		// H is bound to nextTab: it no longer moves by heading.
		{"h", []string{"no next tab"}},
		{"Alt+Shift+R", []string{"Not supported in this document"}},
	} {
		if nvda, _, _ := browseStep(t, b, press(c.key)); !reflect.DeepEqual(nvda, c.want) {
			t.Errorf("%s: NVDA %q, want %q", c.key, nvda, c.want)
		}
	}

	// Input help says the script's description.
	browseStep(t, b, press("NVDA+1"))
	for _, c := range []struct {
		key  string
		want []string
	}{
		{"j", []string{"j", "moves to the next article"}},
		{"Shift+Y", []string{"shift plus y", "Y", "moves to the previous toggle button"}},
		{"h", []string{"h", "moves to the next tab"}},
		{"k", []string{"k", "moves to the next link"}}, // unbound: its own
	} {
		if nvda, _, _ := browseStep(t, b, press(c.key)); !reflect.DeepEqual(nvda, c.want) {
			t.Errorf("input help, %s: NVDA %q, want %q", c.key, nvda, c.want)
		}
	}
	browseStep(t, b, press("NVDA+1"))

	// Groupings: a named role="group" or <fieldset>, not an unnamed one;
	// clickable elements, read by line.
	do(t, b, js(`document.body.innerHTML = '<div role="group"><p>Unnamed</p></div>'
		+ '<fieldset><legend>Address</legend><p>Street</p></fieldset>'
		+ '<div onclick="void 0">Click me</div>'`))
	s.Gestures = map[string]string{"kb:g": "nextGrouping", "kb:c": "nextClickable"}
	SetNVDASettings(b, &s)
	browseStep(t, b, press("Control+Home"))
	for _, c := range []struct {
		key  string
		want []string
	}{
		{"g", []string{"Address", "grouping", "Address", "Street"}},
		{"g", []string{"no next grouping"}},
		{"c", []string{"out of grouping", "clickable", "Click me"}},
		{"c", []string{"no next clickable element"}},
	} {
		if nvda, _, _ := browseStep(t, b, press(c.key)); !reflect.DeepEqual(nvda, c.want) {
			t.Errorf("%s: NVDA %q, want %q", c.key, nvda, c.want)
		}
	}

	// Menu items: a menu button, not a button with aria-haspopup="dialog"
	// (Chromium makes that a plain button). Review mode, entered from
	// browse mode, keeps the bindings.
	do(t, b, js(`document.body.innerHTML = '<h2>Top</h2>'
		+ '<button aria-haspopup="dialog">Open dialog</button>'
		+ '<button aria-haspopup="menu">File</button>'`))
	s.Gestures = map[string]string{"kb:m": "nextMenuItem"}
	SetNVDASettings(b, &s)
	browseStep(t, b, press("Control+Home"))
	if nvda, _, _ := browseStep(t, b, press("m")); len(nvda) == 0 || nvda[0] != "File" {
		t.Errorf("m: NVDA %q, want File's menu button, not the dialog button", nvda)
	}
	browseStep(t, b, press("Control+Home"), nvdaMode(action.NVDAModeReview))
	if nvda, _, _ := browseStep(t, b, press("m")); len(nvda) == 0 || nvda[0] != "File" {
		t.Errorf("m in review mode: NVDA %q, want File's menu button", nvda)
	}
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse))

	// Math: one field, its role (said by quick navigation) then MathCAT's
	// ClearSpeak; a role="math" element with no MathML is math too, with
	// nothing more to say.
	do(t, b, js(`document.body.innerHTML = '<p>Top</p>'
		+ '<p>Half is <math><mfrac><mn>1</mn><mn>2</mn></mfrac></math> here</p>'
		+ '<div role="math" aria-label="y plus 1">y+1</div>'`))
	s.Gestures = map[string]string{"kb:q": "nextMath", "kb:shift+q": "previousMath"}
	SetNVDASettings(b, &s)
	browseStep(t, b, press("Control+Home"))
	for _, c := range []struct {
		key  string
		want []string
	}{
		{"q", []string{"math", "1 half"}},
		{"q", []string{"y plus 1", "math"}},
		{"q", []string{"no next math formula"}},
		{"Shift+Q", []string{"math", "1 half"}},
		{"Shift+Q", []string{"no previous math formula"}},
	} {
		if nvda, _, _ := browseStep(t, b, press(c.key)); !reflect.DeepEqual(nvda, c.want) {
			t.Errorf("%s: NVDA %q, want %q", c.key, nvda, c.want)
		}
	}
	s.Gestures = map[string]string{"kb:g": "nextGrouping", "kb:c": "nextClickable", "kb:j": "nextArticle"}
	SetNVDASettings(b, &s)

	// In focus mode the bindings, browse mode's, don't apply; with single
	// letter navigation off, a bound character key reaches the page.
	browseStep(t, b, press("NVDA+Shift+Space"))
	if nvda, _, results := browseStep(t, b, press("j")); len(nvda) != 0 {
		t.Errorf("j, single letter navigation off: NVDA %q, results %q", nvda, results)
	}
	browseStep(t, b, press("NVDA+Shift+Space"), press("NVDA+Space"))
	if nvda, _, _ := browseStep(t, b, press("j")); len(nvda) != 0 {
		t.Errorf("j in focus mode: NVDA %q", nvda)
	}
}
