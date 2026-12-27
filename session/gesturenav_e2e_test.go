package session

import (
	"reflect"
	"slices"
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
		{"Shift+Y", []string{"shift plus y", "moves to the previous toggle button"}}, // a script: no "Y"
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
		{"c", []string{"clickable", "Click me"}},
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
	// nothing more to say. role="math" on an <img> is a graphic (gecko_ia2,
	// #16007): G finds it, nextMath doesn't.
	do(t, b, js(`document.body.innerHTML = '<p>Top</p>'
		+ '<p>Half is <math><mfrac><mn>1</mn><mn>2</mn></mfrac></math> here</p>'
		+ '<div role="math" aria-label="y plus 1">y+1</div>'
		+ '<p><img role="math" alt="E equals m c squared" src="`+gif1x1+`"></p>'`))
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
		{"g", []string{"E equals m c squared", "graphic"}},
		{"Shift+Q", []string{"y plus 1", "math"}},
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

	// browseMode's activateLongDesc, which NVDA ships with no key, bound in
	// Gestures: in browse mode it says "No long description", even on an
	// image with longdesc (Chrome never gives NVDA State.HASLONGDESC), and
	// input help gives its description; in focus mode it doesn't run (no
	// ignoreTreeInterceptorPassThrough). VoiceOver hears nothing of it.
	do(t, b, js(`document.body.innerHTML = '<p><img alt="Chart" longdesc="/chart-description" src="`+gif1x1+`"></p>'`))
	s.Gestures = map[string]string{"kb:NVDA+shift+l": "activateLongDesc"}
	SetNVDASettings(b, &s)
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"))
	if nvda, vo, _ := browseStep(t, b, press("NVDA+Shift+l")); !reflect.DeepEqual(nvda, []string{"No long description"}) || len(vo) != 0 {
		t.Errorf("activateLongDesc: NVDA %q (VoiceOver %q)", nvda, vo)
	}
	browseStep(t, b, press("NVDA+1"))
	if nvda, _, _ := browseStep(t, b, press("NVDA+Shift+l")); !reflect.DeepEqual(nvda, []string{"NVDA plus shift plus l", "Shows the long description at this position if one is found."}) {
		t.Errorf("input help, activateLongDesc: NVDA %q", nvda)
	}
	browseStep(t, b, press("NVDA+1"), nvdaMode(action.NVDAModeFocus))
	if nvda, _, _ := browseStep(t, b, press("NVDA+Shift+l")); slices.Contains(nvda, "No long description") {
		t.Errorf("activateLongDesc in focus mode: NVDA %q", nvda)
	}
}

// sameStyle, differentStyle and verticalParagraph bound to keys: from plain
// text to the next bold run and back, past the rest of a run of the
// cursor's style (into the next paragraph when it reaches its end), to the
// next paragraph whose left edge on screen is the current one's, and
// NVDA's "No next same style text" (capitalised) / "no next vertically
// aligned paragraph" at the ends. The formatting is compared with every
// font setting off, NVDA's default, and isn't spoken.
func TestE2ENVDAStyleQuickNav(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/blank")
	do(t, b, js(`document.body.innerHTML = '<p>Plain start <b>bold one</b> plain middle <b>bold two</b> tail</p>'
		+ '<p><i>Italic line</i></p>'`))
	s := preset.NVDADefaults()
	s.Gestures = map[string]string{
		"kb:j": "nextSameStyle", "kb:shift+j": "previousSameStyle",
		"kb:y": "nextDifferentStyle", "kb:shift+y": "previousDifferentStyle",
		"kb:nvda+0": "nextVerticalParagraph", "kb:nvda+shift+0": "previousVerticalParagraph",
	}
	SetNVDASettings(b, &s)
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"))
	for _, c := range []struct {
		key  string
		want []string
	}{
		{"y", []string{"bold one"}},
		{"j", []string{"bold two"}},
		// Plain "tail" and the italic paragraph after it: no more bold.
		{"j", []string{"No next same style text"}},
		{"Shift+J", []string{"bold one"}},
		{"Shift+Y", []string{"Plain start"}},
		{"Shift+Y", []string{"No previous different style text"}},
		{"j", []string{"plain middle"}},
		{"y", []string{"bold two"}},
		{"y", []string{"tail"}},
		// Past "tail", the run reaching the paragraph's end, to the italic
		// paragraph.
		{"y", []string{"Italic line"}},
		{"y", []string{"No next different style text"}},
		{"Shift+J", []string{"No previous same style text"}},
	} {
		if nvda, _, _ := browseStep(t, b, press(c.key)); !reflect.DeepEqual(nvda, c.want) {
			t.Errorf("%s: NVDA %q, want %q", c.key, nvda, c.want)
		}
	}

	// Input help says the scripts' descriptions.
	browseStep(t, b, press("NVDA+1"))
	if nvda, _, _ := browseStep(t, b, press("y")); len(nvda) == 0 || nvda[len(nvda)-1] != "moves to the next different style text" {
		t.Errorf("input help, y: NVDA %q", nvda)
	}
	browseStep(t, b, press("NVDA+1"))

	// Vertically aligned paragraphs: the indented ones line up, the flush
	// ones too.
	do(t, b, js(`document.body.innerHTML = '<p>Flush one</p>'
		+ '<p style="margin-left: 40px">Indented one</p>'
		+ '<p>Flush two</p>'
		+ '<p style="margin-left: 40px">Indented <b>two</b></p>'`))
	browseStep(t, b, press("Control+Home"))
	for _, c := range []struct {
		key  string
		want []string
	}{
		{"NVDA+0", []string{"Flush two"}},
		{"ArrowUp", []string{"Indented one"}},
		{"NVDA+0", []string{"Indented", "two"}},
		{"NVDA+0", []string{"no next vertically aligned paragraph"}},
		{"NVDA+Shift+0", []string{"Indented one"}},
		{"NVDA+Shift+0", []string{"no previous vertically aligned paragraph"}},
	} {
		if nvda, _, _ := browseStep(t, b, press(c.key)); !reflect.DeepEqual(nvda, c.want) {
			t.Errorf("%s: NVDA %q, want %q", c.key, nvda, c.want)
		}
	}
}
