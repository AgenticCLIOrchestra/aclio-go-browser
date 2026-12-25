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
// the key with the script's description. J bound to mouseScrollDown turns
// the wheel where the pointer is, a tall page's scroll listener heard
// through its live region.
func TestE2ENVDACustomGlobalGestures(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/blank")
	do(t, b, js(`document.body.innerHTML = '<h1>Top</h1>'
		+ '<p>Intro <em>stressed</em></p>'
		+ '<p>See <a href="/docs">the docs</a> now</p>'
		+ '<p>Go <a href="/home">home</a> please</p>'
		+ '<p><input aria-label="Name"></p>'`))
	s := preset.NVDADefaults()
	s.Gestures = map[string]string{
		"kb:nvda+alt+l": "toggleReportLinks", "kb:j": "toggleReportLinks", "kb:h": "toggleReportHeadings",
		"kb:NVDA+shift+j": "toggleKeyboardLayout",
		"kb:nvda+alt+e":   "toggleReportEmphasis", "kb:nvda+alt+b": "toggleReportCellBorders", "kb:nvda+alt+g": "toggleReportPage",
		"kb:nvda+alt+o": "cycleOcrLanguage", "kb:nvda+alt+u": "toggleAutomaticRefreshOfRecogResult",
		"kb:nvda+alt+n": "toggleSpeakingOnNavigatingByUnit", "kb:nvda+alt+w": "braille_toggleSpeakOnRouting",
		"kb:nvda+alt+z": "braille_cycleShowMessages",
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
		{"NVDA+Alt+e", []string{"NVDA plus alt plus e", "Toggles on and off the reporting of emphasis"}},
		{"NVDA+Alt+b", []string{"NVDA plus alt plus b", "Cycles through the cell border reporting settings"}},
		{"NVDA+Alt+o", []string{"NVDA plus alt plus o", "Cycles through the available languages for Windows OCR"}},
		{"NVDA+Alt+u", []string{"NVDA plus alt plus u", "Toggle periodical refresh of a Windows OCR result"}},
		{"NVDA+Alt+n", []string{"NVDA plus alt plus n", "Toggles on and off speaking when navigating by lines or paragraph with braille"}},
		{"h", []string{"h", "moves to the next heading"}},
		{"j", []string{"j"}},
		// Trapped (script_trapNonCommandGesture), J has a script: no "J"
		// after its name (_get_inputHelpCharacter).
		{"Shift+J", []string{"shift plus j"}},
		{"Shift+h", []string{"shift plus h", "moves to the previous heading"}},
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

	// Windows OCR's scripts: the language, from none to Windows OCR's only
	// one (getLanguageDescription's name), and automatic refresh.
	for i, c := range []struct{ key, want string }{
		{"NVDA+Alt+o", "English (United States)"}, {"NVDA+Alt+o", "English (United States)"},
		{"NVDA+Alt+u", "Automatic refresh enabled"}, {"NVDA+Alt+u", "Automatic refresh disabled"},
	} {
		if nvda, vo, _ := browseStep(t, b, press(c.key)); !reflect.DeepEqual(nvda, []string{c.want}) || len(vo) != 0 {
			t.Errorf("OCR %d: %s: NVDA %q (VoiceOver %q), want %q", i, c.key, nvda, vo, c.want)
		}
	}
	if s := NVDASettings(b); s.OCRLanguage != "en-US" || s.OCRAutoRefresh {
		t.Errorf("after the OCR scripts: language %q, auto refresh %v; want en-US, off", s.OCRLanguage, s.OCRAutoRefresh)
	}

	// Braille's scripts (globalCommands.py's messages), with no braille
	// display too: speak on navigating by unit, speak on routing, show
	// messages' next mode. With the braille mode on speech output
	// (NVDA+Alt+T) they are blocked (gui.blockAction).
	for i, c := range []struct{ key, want string }{
		{"NVDA+Alt+n", "Speak when navigating by line or paragraph with braille on"},
		{"NVDA+Alt+w", "Enabled speak character when routing cursor in text"},
		{"NVDA+Alt+z", "Braille show messages Show indefinitely"},
		{"NVDA+Alt+T", "Braille mode display speech output"},
		{"NVDA+Alt+n", "Action unavailable while the braille mode is set to speech output"},
		{"NVDA+Alt+z", "Action unavailable while the braille mode is set to speech output"},
		{"NVDA+Alt+T", "Braille mode follow cursors"},
		{"NVDA+Alt+n", "Speak when navigating by line or paragraph with braille off"},
		{"NVDA+Alt+w", "Disabled speak character when routing cursor in text"},
		{"NVDA+Alt+z", "Braille show messages Disabled"},
		{"NVDA+Alt+z", "Braille show messages Use timeout"},
	} {
		if nvda, vo, _ := browseStep(t, b, press(c.key)); !reflect.DeepEqual(nvda, []string{c.want}) || len(vo) != 0 {
			t.Errorf("braille %d: %s: NVDA %q (VoiceOver %q), want %q", i, c.key, nvda, vo, c.want)
		}
		if i == 2 {
			if s := NVDASettings(b); !s.BrailleSpeakOnNavigatingByUnit || !s.BrailleSpeakOnRouting || s.BrailleShowMessages != preset.NVDABrailleMessagesShowIndefinitely {
				t.Errorf("after the braille toggles: by unit %v, on routing %v, show messages %q", s.BrailleSpeakOnNavigatingByUnit, s.BrailleSpeakOnRouting, s.BrailleShowMessages)
			}
		}
	}
	if s := NVDASettings(b); s.BrailleSpeakOnNavigatingByUnit || s.BrailleSpeakOnRouting || preset.NVDABrailleShowMessagesOf(s) != preset.NVDABrailleMessagesUseTimeout {
		t.Errorf("after the braille toggles back: by unit %v, on routing %v, show messages %q", s.BrailleSpeakOnNavigatingByUnit, s.BrailleSpeakOnRouting, s.BrailleShowMessages)
	}

	// The scripts whose settings change nothing said in a page: each says
	// its message (globalCommands.py's), and the line with emphasis reads as
	// it did, for NVDA and VoiceOver alike.
	if preset.NVDAInertOf(NVDASettings(b), preset.NVDAReportEmphasis) != 0 {
		t.Error("input help toggled report emphasis")
	}
	readIntro := func() ([]string, []string) {
		t.Helper()
		browseStep(t, b, press("Control+Home"))
		nvda, vo, _ := browseStep(t, b, press("ArrowDown"))
		return nvda, vo
	}
	nvdaBefore, voBefore := readIntro()
	for i, c := range []struct{ key, want string }{
		{"NVDA+Alt+e", "report emphasis on"}, {"NVDA+Alt+g", "report pages off"},
		{"NVDA+Alt+b", "Report cell borders Styles"}, {"NVDA+Alt+b", "Report cell borders Both Colors and Styles"},
	} {
		if nvda, vo, _ := browseStep(t, b, press(c.key)); !reflect.DeepEqual(nvda, []string{c.want}) || len(vo) != 0 {
			t.Errorf("%d: %s: NVDA %q (VoiceOver %q), want %q", i, c.key, nvda, vo, c.want)
		}
	}
	if s := NVDASettings(b); preset.NVDAInertOf(s, preset.NVDAReportEmphasis) != 1 || preset.NVDAInertOf(s, preset.NVDAReportPage) != 0 ||
		preset.NVDAInertOf(s, preset.NVDAReportCellBorders) != 2 {
		t.Errorf("after the toggles: emphasis %d, pages %d, cell borders %d; want 1, 0, 2", preset.NVDAInertOf(s, preset.NVDAReportEmphasis),
			preset.NVDAInertOf(s, preset.NVDAReportPage), preset.NVDAInertOf(s, preset.NVDAReportCellBorders))
	}
	if nvdaAfter, voAfter := readIntro(); len(nvdaBefore) == 0 || !reflect.DeepEqual(nvdaAfter, nvdaBefore) || !reflect.DeepEqual(voAfter, voBefore) {
		t.Errorf("the line with emphasis: NVDA %q (VoiceOver %q) after the toggles, %q (%q) before", nvdaAfter, voAfter, nvdaBefore, voBefore)
	}
	browseStep(t, b, press("NVDA+Alt+e"))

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

	// mouseScrollDown on J: the wheel turns one notch down where the
	// pointer is (deltaY 100), NVDA saying nothing itself; the page's scroll
	// listener fills a live region, which NVDA hears. mouseScrollUp goes
	// back; mouseScrollLeft finds nothing to scroll. Input help says the
	// script's description.
	// Replacing the page removes the focused field: VoiceOver says the page.
	browseStep(t, b, js(`document.body.innerHTML = '<div id="status" aria-live="polite"></div>'
		+ '<p id="top">Feed</p><div style="height: 4000px">Items</div>';
		window.__wheel = [];
		addEventListener('wheel', (e) => __wheel.push([e.deltaX, e.deltaY]));
		addEventListener('scroll', () => { document.getElementById('status').textContent = 'Loaded more'; }, { once: true });
		scrollTo(0, 0);`))
	s.Gestures = map[string]string{"kb:j": "mouseScrollDown", "kb:k": "mouseScrollUp", "kb:l": "mouseScrollLeft"}
	p := preset.Blind()
	p.NVDASettings = &s
	if err := preset.Validate(p); err != nil {
		t.Fatalf("Validate(kb:j = mouseScrollDown): %v", err)
	}
	SetNVDASettings(b, &s)
	// The pointer rests at the paragraph's centre, past its text: only the
	// web area is there, so VoiceOver's "Speak text under mouse after
	// delay" says nothing (as VO+Fn+F5 would describe the web area).
	if _, vo, _ := browseStep(t, b, nvdaMode(action.NVDAModeFocus), hover("#top")); len(vo) != 0 {
		t.Errorf("hover past the feed's text: VoiceOver %q, want nothing", vo)
	}
	scrollY := func() float64 {
		t.Helper()
		v, err := b.active.Evaluate(`() => scrollY`)
		if err != nil {
			t.Fatal(err)
		}
		return toFloat(v)
	}
	nvda, _, results := browseStep(t, b, press("j"))
	down := scrollY()
	if down <= 0 {
		t.Errorf("mouseScrollDown: scrollY %v, want the page scrolled down", down)
	}
	if !slices.Contains(nvda, "Loaded more") || slices.Contains(nvda, "Scroll down at the mouse position") {
		t.Errorf("mouseScrollDown: NVDA %q, want the live region and nothing of its own", nvda)
	}
	if r := strings.Join(results, " "); !strings.Contains(r, "mouseScrollDown") || !strings.Contains(r, "the page scrolled there") {
		t.Errorf("mouseScrollDown: result %q", r)
	}
	if v, _ := b.active.Evaluate(`() => JSON.stringify(__wheel)`); v != "[[0,100]]" {
		t.Errorf("mouseScrollDown: the page's wheel events %v, want one with deltaY 100", v)
	}
	if v, _ := b.active.Evaluate(`() => document.activeElement === document.body`); v != true {
		t.Error("mouseScrollDown: the key reached the page or moved focus")
	}
	_, _, results = browseStep(t, b, press("k"))
	// One notch back up (the live region's new line above kept the page's
	// content where it was: Chromium's scroll anchoring).
	if y := scrollY(); y >= down || !strings.Contains(strings.Join(results, " "), "the page scrolled there") {
		t.Errorf("mouseScrollUp: scrollY %v (%v before), result %q; want the page scrolled up", y, down, results)
	}
	_, _, results = browseStep(t, b, press("l"))
	if r := strings.Join(results, " "); !strings.Contains(r, "nothing scrolled there") {
		t.Errorf("mouseScrollLeft with nothing to scroll: result %q", r)
	}
	if v, _ := b.active.Evaluate(`() => JSON.stringify(__wheel)`); v != "[[0,100],[0,-100],[-100,0]]" {
		t.Errorf("the page's wheel events %v, want down, up, left", v)
	}
	browseStep(t, b, press("NVDA+1"))
	if nvda, _, _ := browseStep(t, b, press("j")); !reflect.DeepEqual(nvda, []string{"j", "Scroll down at the mouse position"}) {
		t.Errorf("input help, j: NVDA %q", nvda)
	}
	browseStep(t, b, press("NVDA+1"))

	// With the pointer over a same-origin iframe, the wheel scrolls the
	// frame's own content.
	do(t, b, js(`document.body.innerHTML = '<iframe id="frame" style="width: 300px; height: 200px; border: 0" '
		+ 'srcdoc="<body style=\'margin:0\'><div style=\'height: 3000px\'>Inner</div></body>"></iframe>';
		window.__wheel = [];`))
	if _, err := b.active.Evaluate(`() => new Promise((r) => {
		const f = document.getElementById('frame');
		if (f.contentDocument && f.contentDocument.readyState === 'complete' && f.contentDocument.body.firstChild) r(true);
		else f.addEventListener('load', () => r(true));
	})`); err != nil {
		t.Fatal(err)
	}
	// Over the frame's blank part (its centre, below "Inner") VoiceOver
	// says nothing: only the frame's web area is there.
	if _, vo, _ := browseStep(t, b, hover("#frame")); len(vo) != 0 {
		t.Errorf("hover over the frame's blank part: VoiceOver %q, want nothing", vo)
	}
	_, _, results = browseStep(t, b, press("j"))
	if v, _ := b.active.Evaluate(`() => document.getElementById('frame').contentWindow.scrollY`); toFloat(v) != 100 {
		t.Errorf("mouseScrollDown over an iframe: the frame's scrollY %v, want 100", v)
	}
	if r := strings.Join(results, " "); !strings.Contains(r, "the page scrolled there") {
		t.Errorf("mouseScrollDown over an iframe: result %q", r)
	}

	// NVDA's default-bound commands (preset.NVDABoundScripts): NVDA+F7
	// mapped to "None" opens no Elements List, the key reaching the page as
	// an unbound NVDA key does; NVDA+Shift+E bound to elementsList opens
	// it. H mapped to "None" is trapped in browse mode (a beep), Shift+H
	// keeping its quick navigation, and NVDA+Alt+H bound to nextHeading
	// moves to the next heading. Input help describes them as NVDA does.
	// VoiceOver, which reads no NVDASettings, hears the same as without them.
	do(t, b, js(`document.body.innerHTML = '<h1>Top</h1><p>Middle</p><h2>Sub</h2><p>End</p>';
		window.__keys = []; document.addEventListener('keydown', (e) => window.__keys.push(e.key));`))
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse))
	voFeed := func() []string {
		t.Helper()
		var out []string
		for _, k := range []string{"Control+Home", "h", "ArrowDown", "Shift+h", "ArrowDown", "ArrowDown"} {
			_, vo, _ := browseStep(t, b, press(k))
			out = append(out, strings.Join(vo, "|"))
		}
		return out
	}
	defaults := preset.NVDADefaults()
	SetNVDASettings(b, &defaults)
	voDefault := voFeed()
	s = preset.NVDADefaults()
	s.Gestures = map[string]string{"kb:nvda+f7": "None", "kb:nvda+shift+e": "elementsList", "kb:h": "None", "kb:nvda+alt+h": "nextHeading"}
	SetNVDASettings(b, &s)
	if got := voFeed(); !reflect.DeepEqual(got, voDefault) {
		t.Errorf("VoiceOver with NVDA's gestures rebound: %q, without: %q", got, voDefault)
	}
	browseStep(t, b, press("Control+Home"))
	if nvda, _, res := browseStep(t, b, press("NVDA+F7")); len(nvda) != 0 || b.nvda.dialog != nil || len(res) != 1 || res[0] != nvdaUnbound {
		t.Errorf("NVDA+F7 unbound: NVDA %q, result %q, Elements List %v", nvda, res, b.nvda.dialog != nil)
	}
	if v, _ := b.active.Evaluate(`() => window.__keys.includes('F7')`); v != true {
		t.Errorf("NVDA+F7 unbound: the page's keys %v, want F7", v)
	}
	if nvda, _, _ := browseStep(t, b, press("h")); !reflect.DeepEqual(nvda, []string{nvdaDefaultBeep}) {
		t.Errorf("h unbound: NVDA %q, want the trap's beep", nvda)
	}
	if nvda, _, _ := browseStep(t, b, press("NVDA+Alt+h")); !reflect.DeepEqual(nvda, []string{"Sub", "heading", "level 2"}) {
		t.Errorf("NVDA+Alt+H bound to nextHeading: NVDA %q", nvda)
	}
	if nvda, _, _ := browseStep(t, b, press("Shift+h")); !reflect.DeepEqual(nvda, []string{"Top", "heading", "level 1"}) {
		t.Errorf("Shift+H, its default kept: NVDA %q", nvda)
	}
	browseStep(t, b, press("NVDA+1"))
	for _, c := range []struct {
		key  string
		want []string
	}{
		{"NVDA+Shift+e", []string{"NVDA plus shift plus e", "Lists various types of elements in this document"}},
		{"NVDA+Alt+h", []string{"NVDA plus alt plus h", "moves to the next heading"}},
		{"NVDA+F7", []string{"NVDA plus f 7"}},
		{"h", []string{"h"}},
	} {
		if nvda, _, _ := browseStep(t, b, press(c.key)); !reflect.DeepEqual(nvda, c.want) {
			t.Errorf("input help, %s: NVDA %q, want %q", c.key, nvda, c.want)
		}
	}
	browseStep(t, b, press("NVDA+1"))
	if _, _, res := browseStep(t, b, press("NVDA+Shift+e")); b.nvda.dialog == nil {
		t.Errorf("NVDA+Shift+E bound to elementsList: no Elements List (%q)", res)
	}
	browseStep(t, b, press("Escape"))
	if b.nvda.dialog != nil {
		t.Error("the Elements List stayed open after Escape")
	}
}

// Keys a preset binds to globalCommands' unbound scripts that report
// something: the language at the caret ("German (not supported)"; the
// page's own, the browser's en-US, "English (United States)"), the symbol
// at the review cursor ("and"; pressed twice, in a window), the link's
// destination in a window, the caret's, focus's and navigator object's
// locations, the configuration profile (the normal configuration, then a
// profile Chrome's trigger activates, its triggers toggled), simple review
// mode's toggle and the
// Review Cursor, Advanced, Braille and Input Composition panels, in
// browse and focus mode; in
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
		"kb:nvda+alt+a": "activateAdvancedSettings",
		"kb:nvda+alt+x": "toggleReportComments",
		"kb:nvda+alt+l": "activateBrailleSettingsDialog", "kb:nvda+alt+i": "activateInputCompositionDialog",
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
	// With a profile Chrome's trigger activates, reportActiveConfigurationProfile
	// names it; toggleConfigProfileTriggers takes the triggered profile off
	// the stack and puts it back.
	s = NVDASettings(b)
	s.Gestures["kb:nvda+alt+t"] = "toggleConfigProfileTriggers"
	s.Profiles = []preset.NVDAProfile{{Name: "Web", Triggers: []preset.NVDAProfileTrigger{preset.NVDATriggerChrome}}}
	SetNVDASettings(b, &s)
	for i, c := range []struct {
		key  string
		want []string
	}{
		{"NVDA+Alt+p", []string{"Web configuration profile active"}},
		{"NVDA+Alt+t", []string{"Configuration profile triggers disabled"}},
		{"NVDA+Alt+p", []string{"normal configuration profile active"}},
		{"NVDA+Alt+t", []string{"Configuration profile triggers enabled"}},
		{"NVDA+Alt+p", []string{"Web configuration profile active"}},
	} {
		nvda, _, results := browseStep(t, b, press(c.key))
		if !reflect.DeepEqual(nvda, c.want) {
			t.Errorf("profile %d: %s: NVDA %q, want %q", i, c.key, nvda, c.want)
		}
		if len(results) != 1 {
			t.Errorf("profile %d: %s: results %q", i, c.key, results)
		}
	}
	s.Profiles = nil // the settings dialog's title back to (normal configuration)
	SetNVDASettings(b, &s)
	// Pressed twice, the symbol and its replacement in a window.
	browseStep(t, b, press("NVDA+Alt+y"))
	if b.nvda.message != nil {
		t.Error("review_currentSymbol once opened a window")
	}
	browseStep(t, b, press("NVDA+Alt+y"), press("NVDA+Alt+y"))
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
	// toggleReportComments isn't speakOnDemand either: it toggles silently.
	if nvda, _, _ := browseStep(t, b, press("NVDA+Alt+x")); len(nvda) != 0 || preset.NVDAInertOf(NVDASettings(b), preset.NVDAReportComments) != 0 {
		t.Errorf("on-demand, toggleReportComments: NVDA %q, comments %d", nvda, preset.NVDAInertOf(NVDASettings(b), preset.NVDAReportComments))
	}
	b.nvda.speech = preset.NVDASpeechTalk
	browseStep(t, b, press("NVDA+Alt+s"))
	if nvda, _, _ := browseStep(t, b, press("NVDA+Alt+x")); !reflect.DeepEqual(nvda, []string{"report comments on"}) {
		t.Errorf("toggleReportComments: NVDA %q, want report comments on", nvda)
	}
	// The Review Cursor panel opens; Escape cancels it.
	browseStep(t, b, press("NVDA+Alt+r"))
	if d := b.nvda.settingsPanel; d == nil || d.kind != panelReviewCursor {
		t.Errorf("activateReviewCursorDialog: panel %+v", d)
	}
	browseStep(t, b, press("Escape"))
	if b.nvda.settingsPanel != nil {
		t.Error("the Review Cursor panel stayed open")
	}
	// The Advanced panel opens on its warning check box.
	for _, c := range []struct {
		key  string
		kind settingsPanelKind
		want []string
	}{
		{"NVDA+Alt+a", panelAdvanced, []string{"NVDA Settings: Advanced (normal configuration)", "dialog", "Advanced", "property page",
			"Warning! The following settings are for advanced users. Changing them may cause NVDA to function incorrectly. " +
				"Please only change these if you know what you are doing or have been specifically instructed by NVDA developers.",
			"I understand that changing these settings may cause NVDA to function incorrectly.", "check box", "not checked"}},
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
	// The Braille panel opens on its first control, the Braille display
	// group's read-only edit (BrailleSettingsPanel's displayNameCtrl).
	if nvda, vo, _ := browseStep(t, b, press("NVDA+Alt+l")); len(vo) != 0 || len(nvda) < 8 || !reflect.DeepEqual(nvda[:8],
		[]string{"NVDA Settings: Braille (normal configuration)", "dialog", "Braille", "property page", "Braille display", "grouping", "edit", "read only"}) {
		t.Errorf("NVDA+Alt+l: NVDA %q (VoiceOver %q)", nvda, vo)
	}
	browseStep(t, b, press("Escape"))
	// The Input Composition panel, none of whose controls is simulated,
	// opens with focus on the categories list, as NVDA+Control+W's
	// Magnifier panel; VoiceOver hears none of it.
	for _, c := range []struct {
		key  string
		kind settingsPanelKind
	}{{"NVDA+Alt+i", panelInputComposition}} {
		title := settingsPanels[c.kind].title
		want := []string{"NVDA Settings: " + title + " (normal configuration)", "dialog", "Categories:", "list"}
		nvda, vo, results := browseStep(t, b, press(c.key))
		if d := b.nvda.settingsPanel; d == nil || d.kind != c.kind {
			t.Errorf("%s: panel %+v, want %s", c.key, d, title)
		}
		if len(nvda) < 4 || !reflect.DeepEqual(nvda[:4], want) || len(vo) != 0 {
			t.Errorf("%s: NVDA %q (VoiceOver %q), want %q first", c.key, nvda, vo, want)
		}
		if len(results) != 1 || !strings.Contains(results[0], title+" panel (none of that panel's controls is simulated") {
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

// Keys a preset binds to NVDA 2027.2's line part scripts: the line cut at
// the caret, from its start up to it (readLineStartToCaret, the character
// at the caret left out) or from it to its end (readCaretToLineEnd, that
// character included), and the review cursor's (review_readFromLineStart,
// review_readToLineEnd), in browse mode, in a text field and with the
// review cursor; pressed twice spelled, three times with character
// descriptions; spoken in on-demand speech mode too (speakOnDemand).
// VoiceOver hears none of it, and nothing reaches the page.
func TestE2ENVDALinePartGestures(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/blank")
	do(t, b, js(`document.body.innerHTML = '<p>hello world</p>'
		+ '<p><textarea aria-label="Notes">the cat\nsecond</textarea></p>'`))
	s := preset.NVDADefaults()
	s.Gestures = map[string]string{
		"kb:nvda+alt+d": "readLineStartToCaret", "kb:nvda+alt+e": "readCaretToLineEnd",
		"kb:nvda+alt+f": "review_readFromLineStart", "kb:nvda+alt+g": "review_readToLineEnd",
	}
	SetNVDASettings(b, &s)
	type step struct {
		key  string
		want []string
	}
	check := func(what string, steps []step) {
		t.Helper()
		// A run of the same key goes in one batch: repeats count only there.
		for i := 0; i < len(steps); {
			j := i
			var as []action.Action
			var want []string
			for ; j < len(steps) && steps[j].key == steps[i].key; j++ {
				as = append(as, press(steps[j].key))
				want = append(want, steps[j].want...)
			}
			nvda, vo, results := browseStep(t, b, as...)
			if !reflect.DeepEqual(nvda, want) || len(vo) != 0 {
				t.Errorf("%s %d: %s: NVDA %q (VoiceOver %q), want NVDA %q", what, i, steps[i].key, nvda, vo, want)
			}
			if len(results) != len(as) {
				t.Errorf("%s %d: %s: results %q", what, i, steps[i].key, results)
			}
			i = j
		}
	}
	spelled := []string{"w", "o", "r", "l", "d"}
	described := []string{"Whiskey", "Oscar", "Romeo", "Lima", "Delta"}

	// Browse mode: the browse mode cursor on "w".
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"))
	for range 6 {
		browseStep(t, b, press("ArrowRight"))
	}
	check("browse", []step{
		{"NVDA+Alt+d", []string{"hello"}},
		{"NVDA+Alt+e", []string{"world"}},
		{"NVDA+Alt+e", spelled},
		{"NVDA+Alt+e", described},
		{"NVDA+Alt+d", []string{"hello"}},
		{"NVDA+Alt+d", []string{"h", "e", "l", "l", "o"}},
	})
	// The browse mode cursor didn't move.
	if st := b.nvda; st.line != 0 || st.offset != 6 {
		t.Errorf("the browse mode cursor moved to line %d offset %d", st.line, st.offset)
	}
	// At the line's start, nothing before it: "blank".
	browseStep(t, b, press("Home"))
	check("browse, line start", []step{
		{"NVDA+Alt+d", []string{"blank"}},
		{"NVDA+Alt+e", []string{"hello world"}},
	})

	// The review cursor: moved to "w" on the same line, the browse mode
	// cursor staying at its start.
	browseStep(t, b, press("Numpad8"))
	for range 6 {
		browseStep(t, b, press("Numpad3"))
	}
	check("review", []step{
		{"NVDA+Alt+f", []string{"hello"}},
		{"NVDA+Alt+g", []string{"world"}},
		{"NVDA+Alt+g", spelled},
		{"NVDA+Alt+g", described},
		{"NVDA+Alt+d", []string{"blank"}}, // the caret's, still at the line's start
	})

	// On-demand speech: they all speak.
	b.nvda.speech = preset.NVDASpeechOnDemand
	check("on-demand", []step{
		{"NVDA+Alt+f", []string{"hello"}},
		{"NVDA+Alt+e", []string{"hello world"}},
	})
	b.nvda.speech = preset.NVDASpeechTalk

	// A text field, in focus mode: its line at its caret, on "c".
	browseStep(t, b, nvdaMode(action.NVDAModeFocus))
	if err := b.active.Focus("textarea"); err != nil {
		t.Fatal(err)
	}
	b.active.Evaluate(`() => document.activeElement.setSelectionRange(4, 4)`)
	browseStep(t, b)
	resetRepeats(b)
	check("field", []step{
		{"NVDA+Alt+d", []string{"the"}},
		{"NVDA+Alt+e", []string{"cat"}},
		{"NVDA+Alt+e", []string{"c", "a", "t"}},
		{"NVDA+Alt+e", []string{"Charlie", "Alfa", "Tango"}},
	})
	// At the line's end, nothing after it.
	b.active.Evaluate(`() => document.activeElement.setSelectionRange(7, 7)`)
	browseStep(t, b)
	resetRepeats(b)
	check("field, line end", []step{
		{"NVDA+Alt+e", []string{"blank"}},
		{"NVDA+Alt+d", []string{"the cat"}},
	})
	if v, _ := b.active.Evaluate(`() => document.activeElement.value`); v != "the cat\nsecond" {
		t.Errorf("the field has %q: a bound key reached the page", v)
	}
}

// A link's text is cut like any other text on the line (NVDA's buffer holds
// it as text): from the start up to a caret inside it the line is read
// "Visit", the link announced, "ex"; from it to the end "ample", the link
// already entered, "now".
func TestE2ENVDALinePartInLink(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/blank")
	do(t, b, js(`document.body.innerHTML = '<p>Visit <a href="#x">example</a> now</p>'`))
	s := preset.NVDADefaults()
	s.Gestures = map[string]string{"kb:nvda+alt+d": "readLineStartToCaret", "kb:nvda+alt+e": "readCaretToLineEnd"}
	SetNVDASettings(b, &s)
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"))
	for range 8 { // on the link's "a"
		browseStep(t, b, press("ArrowRight"))
	}
	for _, c := range []struct {
		key  string
		want []string
	}{
		{"NVDA+Alt+d", []string{"Visit", "same page", "link", "ex"}},
		{"NVDA+Alt+e", []string{"same page", "link", "ample", "now"}},
	} {
		nvda, vo, _ := browseStep(t, b, press(c.key))
		if !reflect.DeepEqual(nvda, c.want) || len(vo) != 0 {
			t.Errorf("%s: NVDA %q (VoiceOver %q), want %q", c.key, nvda, vo, c.want)
		}
	}
}

// A caret in a link's later text nodes: the link's text before it is counted.
func TestE2ENVDALinePartRichLinkNodes(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/blank")
	do(t, b, js(`document.body.innerHTML = '<div contenteditable role="textbox" aria-label="Ed"><p>alpha <a href="#y">one <b>two</b></a> gamma</p></div>'`))
	s := preset.NVDADefaults()
	s.Gestures = map[string]string{"kb:nvda+alt+d": "readLineStartToCaret", "kb:nvda+alt+e": "readCaretToLineEnd"}
	SetNVDASettings(b, &s)
	browseStep(t, b, nvdaMode(action.NVDAModeFocus))
	if err := b.active.Focus("[contenteditable]"); err != nil {
		t.Fatal(err)
	}
	b.active.Evaluate(`() => { const t = document.querySelector('a b').firstChild; getSelection().collapse(t, 1) }`)
	browseStep(t, b)
	resetRepeats(b)
	for _, c := range []struct {
		key  string
		want []string
	}{
		{"NVDA+Alt+d", []string{"alpha", "same page", "link", "one t"}},
		{"NVDA+Alt+e", []string{"same page", "link", "wo", "gamma"}},
	} {
		nvda, vo, _ := browseStep(t, b, press(c.key))
		if !reflect.DeepEqual(nvda, c.want) || len(vo) != 0 {
			t.Errorf("%s: NVDA %q (VoiceOver %q), want %q", c.key, nvda, vo, c.want)
		}
	}
}

// In a rich editor a caret inside a link is found in the link's text: the
// line is cut there, not read from the editor's first line.
func TestE2ENVDALinePartRichLink(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/blank")
	do(t, b, js(`document.body.innerHTML = '<div contenteditable role="textbox" aria-label="Ed"><p>alpha <a href="#y">beta</a> gamma</p></div>'`))
	s := preset.NVDADefaults()
	s.Gestures = map[string]string{"kb:nvda+alt+d": "readLineStartToCaret", "kb:nvda+alt+e": "readCaretToLineEnd"}
	SetNVDASettings(b, &s)
	browseStep(t, b, nvdaMode(action.NVDAModeFocus))
	if err := b.active.Focus("[contenteditable]"); err != nil {
		t.Fatal(err)
	}
	b.active.Evaluate(`() => { const t = document.querySelector('a').firstChild; getSelection().collapse(t, 2) }`)
	browseStep(t, b)
	resetRepeats(b)
	for _, c := range []struct {
		key  string
		want []string
	}{
		{"NVDA+Alt+d", []string{"alpha", "same page", "link", "be"}},
		{"NVDA+Alt+e", []string{"same page", "link", "ta", "gamma"}},
	} {
		nvda, vo, _ := browseStep(t, b, press(c.key))
		if !reflect.DeepEqual(nvda, c.want) || len(vo) != 0 {
			t.Errorf("%s: NVDA %q (VoiceOver %q), want %q", c.key, nvda, vo, c.want)
		}
	}
}
