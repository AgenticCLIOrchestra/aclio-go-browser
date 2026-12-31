package session

import (
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// NVDA+5 turns live regions off for NVDA (VoiceOver still speaks them); an
// alert the page inserts is still spoken. NVDA+5 again turns them back on.
func TestE2EReportDynamicContentChanges(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/blank")
	do(t, b, js(`document.body.innerHTML = '<div role="status" id="s"></div><div id="a"></div>'`))
	TakeAnnouncements(b)
	if nvda, _, _ := browseStep(t, b, press("NVDA+5")); !reflect.DeepEqual(nvda, []string{"report dynamic content changes off"}) {
		t.Errorf("NVDA+5: NVDA %q", nvda)
	}
	do(t, b, js(`document.getElementById('s').textContent = 'Saved'`))
	if vo, nvda := heardBoth(t, b, "", 700*time.Millisecond); !reflect.DeepEqual(vo, []string{"Saved"}) || len(nvda) != 0 {
		t.Errorf("status with changes off: VoiceOver %q, NVDA %q; want VoiceOver alone", vo, nvda)
	}
	do(t, b, js(`document.getElementById('a').innerHTML = '<div role="alert">Disk full</div>'`))
	if _, nvda := heardBoth(t, b, "", 700*time.Millisecond); !slices.Contains(nvda, "alert") {
		t.Errorf("alert with changes off: NVDA %q, want the alert", nvda)
	}
	if nvda, _, _ := browseStep(t, b, press("NVDA+5")); !reflect.DeepEqual(nvda, []string{"report dynamic content changes on"}) {
		t.Errorf("NVDA+5 again: NVDA %q", nvda)
	}
	do(t, b, js(`document.getElementById('s').textContent = 'Saved again'`))
	if _, nvda := heardBoth(t, b, "", 700*time.Millisecond); !reflect.DeepEqual(nvda, []string{"Saved again"}) {
		t.Errorf("status with changes on: NVDA %q", nvda)
	}
}

// A progress bar's value changes beep, by default; NVDA+U switches to beeps
// and speech, every 10 percent for speech. A <progress> element beeps too.
// A bar off screen says nothing, a bar replaced at the same place goes on
// from the last value there, and a focused bar beeps without its value.
func TestE2EProgressBarUpdates(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/blank")
	do(t, b, js(`document.body.innerHTML = '<div role="progressbar" id="p" aria-valuenow="0" aria-label="Upload"></div><progress id="q" max="100" value="0"></progress>'`))
	TakeAnnouncements(b)
	set := func(v string) []string {
		t.Helper()
		do(t, b, js(`document.getElementById('p').setAttribute('aria-valuenow', '`+v+`')`))
		_, nvda := heardBoth(t, b, "", 500*time.Millisecond)
		return nvda
	}
	if got, want := set("10"), []string{"(sound: progress beep 10%)"}; !reflect.DeepEqual(got, want) {
		t.Errorf("10: NVDA %q, want %q", got, want)
	}
	if nvda, _, _ := browseStep(t, b, press("NVDA+u")); !reflect.DeepEqual(nvda, []string{"Beep and speak progress bar updates"}) {
		t.Errorf("NVDA+U: NVDA %q", nvda)
	}
	if got, want := set("30"), []string{"(sound: progress beep 30%)", "30 percent"}; !reflect.DeepEqual(got, want) {
		t.Errorf("30: NVDA %q, want %q", got, want)
	}
	if got, want := set("35"), []string{"(sound: progress beep 35%)"}; !reflect.DeepEqual(got, want) {
		t.Errorf("35: NVDA %q, want %q", got, want)
	}
	do(t, b, js(`document.getElementById('q').value = 50`))
	if _, nvda := heardBoth(t, b, "", 500*time.Millisecond); !reflect.DeepEqual(nvda, []string{"(sound: progress beep 50%)", "50 percent"}) {
		t.Errorf("<progress> 50: NVDA %q", nvda)
	}
	browseStep(t, b, press("NVDA+u")) // off
	if got := set("90"); len(got) != 0 {
		t.Errorf("90 with updates off: NVDA %q, want nothing", got)
	}

	// A bar scrolled out of view (Chromium's STATE_SYSTEM_OFFSCREEN) neither
	// beeps nor speaks; NVDA keeps its last values by the place on screen,
	// so a bar the page replaces at the same place, with the same value,
	// doesn't beep again.
	SetNVDASettings(b, nil)
	do(t, b, js(`scrollTo(0, 0); document.body.innerHTML = '<div id="box"><div role="progressbar" id="p" aria-valuenow="0" aria-label="Upload" style="height:10px"></div></div><div style="height:3000px"></div><div role="progressbar" id="far" aria-valuenow="0" aria-label="Download" style="height:10px"></div>'`))
	TakeAnnouncements(b)
	do(t, b, js(`document.getElementById('far').setAttribute('aria-valuenow', '40')`))
	if _, nvda := heardBoth(t, b, "", 500*time.Millisecond); len(nvda) != 0 {
		t.Errorf("bar off screen: NVDA %q, want nothing", nvda)
	}
	if got, want := set("20"), []string{"(sound: progress beep 20%)"}; !reflect.DeepEqual(got, want) {
		t.Errorf("20: NVDA %q, want %q", got, want)
	}
	do(t, b, js(`document.getElementById('box').innerHTML = '<div role="progressbar" id="p" aria-valuenow="0" aria-label="Upload" style="height:10px"></div>'`))
	TakeAnnouncements(b)
	if got := set("20"); len(got) != 0 {
		t.Errorf("replaced bar at 20 again: NVDA %q, want nothing", got)
	}
	if got, want := set("25"), []string{"(sound: progress beep 25%)"}; !reflect.DeepEqual(got, want) {
		t.Errorf("replaced bar at 25: NVDA %q, want %q", got, want)
	}

	// A focused bar that beeps doesn't also speak its value (VoiceOver
	// still does, as a percentage of its range); one whose value isn't a
	// number speaks it.
	do(t, b, js(`const p = document.getElementById('p'); p.tabIndex = 0; p.focus()`))
	time.Sleep(300 * time.Millisecond)
	TakeAnnouncements(b)
	do(t, b, js(`document.getElementById('p').setAttribute('aria-valuenow', '50')`))
	if vo, nvda := heardBoth(t, b, "", 500*time.Millisecond); !reflect.DeepEqual(nvda, []string{"(sound: progress beep 50%)"}) || !reflect.DeepEqual(vo, []string{"50 percent"}) {
		t.Errorf("focused 50: NVDA %q, VoiceOver %q", nvda, vo)
	}
	do(t, b, js(`document.getElementById('p').setAttribute('aria-valuetext', 'Step 2')`))
	if _, nvda := heardBoth(t, b, "", 500*time.Millisecond); !reflect.DeepEqual(nvda, []string{"Step 2"}) {
		t.Errorf("focused Step 2: NVDA %q, want the value", nvda)
	}
}

// Document formatting settings: an article is layout by NVDA's default;
// reported, it is a container; with links off a link is read as text.
func TestE2EDocumentFormattingSettings(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/blank")
	do(t, b, js(`document.body.innerHTML = '<article><p>Hello <a href="/x">there</a></p></article><p>After</p>'`))
	TakeAnnouncements(b)
	read := func() [][]string {
		t.Helper()
		var lines [][]string
		browseStep(t, b, nvdaMode(action.NVDAModeBrowse))
		for _, k := range []string{"Control+Home", "ArrowDown"} {
			nvda, _, _ := browseStep(t, b, press(k))
			lines = append(lines, nvda)
		}
		browseStep(t, b, nvdaMode(action.NVDAModeFocus))
		return lines
	}
	if got, want := read(), [][]string{{"Hello", "link", "there"}, {"After"}}; !reflect.DeepEqual(got, want) {
		t.Errorf("defaults: %q, want %q", got, want)
	}
	s := preset.NVDADefaults()
	s.ReportArticles, s.ReportLinks = true, false
	SetNVDASettings(b, &s)
	if got, want := read(), [][]string{{"article", "Hello", "there"}, {"out of article", "After"}}; !reflect.DeepEqual(got, want) {
		t.Errorf("articles on, links off: %q, want %q", got, want)
	}

	// reportRevisions: inserted and deleted content says so; off, it is
	// layout, its text alone. VoiceOver is the same either way.
	do(t, b, js(`document.body.innerHTML = '<p>Edit <del>old</del> <ins>new</ins> text</p><p>After</p>'`))
	TakeAnnouncements(b)
	revisions := func() ([][]string, [][]string) {
		t.Helper()
		var nvdaLines, voLines [][]string
		browseStep(t, b, nvdaMode(action.NVDAModeBrowse))
		for _, k := range []string{"Control+Home", "ArrowDown"} {
			nvda, vo, _ := browseStep(t, b, press(k))
			nvdaLines, voLines = append(nvdaLines, nvda), append(voLines, vo)
		}
		browseStep(t, b, nvdaMode(action.NVDAModeFocus))
		return nvdaLines, voLines
	}
	SetNVDASettings(b, nil)
	on, voOn := revisions()
	if want := [][]string{{"Edit", "deleted", "old", "inserted", "new", "text"}, {"After"}}; !reflect.DeepEqual(on, want) {
		t.Errorf("revisions: %q, want %q", on, want)
	}
	s = preset.NVDADefaults()
	s.ReportRevisions = false
	SetNVDASettings(b, &s)
	off, voOff := revisions()
	if want := [][]string{{"Edit", "old", "new", "text"}, {"After"}}; !reflect.DeepEqual(off, want) {
		t.Errorf("revisions off: %q, want %q", off, want)
	}
	if !reflect.DeepEqual(voOn, voOff) {
		t.Errorf("VoiceOver %q with revisions on, %q off", voOn, voOff)
	}

	// The settings NVDA reads nothing of in a Chrome page
	// (preset.NVDAInertSettings: emphasis, style, pages, line numbers, line
	// spacing, cell borders, comments, …): each away from its default, NVDA
	// and VoiceOver say the same as with NVDA's defaults, line by line.
	do(t, b, js(`document.body.innerHTML = '<h1 style="line-height: 2">Title</h1>'
		+ '<p>Some <em>stressed</em> and <strong>strong</strong> <small style="font-variant: small-caps">caps</small> text</p>'
		+ '<table style="border: 2px solid red"><tr><th>Head</th></tr><tr><td style="border: 1px dashed blue">Cell</td></tr></table>'
		+ '<p title="tip"><a href="/x" title="A tooltip">Link</a> <span aria-label="note" role="comment">noted</span></p>'`))
	TakeAnnouncements(b)
	readAll := func() ([][]string, [][]string) {
		t.Helper()
		var nvdaLines, voLines [][]string
		browseStep(t, b, nvdaMode(action.NVDAModeBrowse))
		for _, k := range []string{"Control+Home", "ArrowDown", "ArrowDown", "ArrowDown", "ArrowDown"} {
			nvda, vo, _ := browseStep(t, b, press(k))
			nvdaLines, voLines = append(nvdaLines, nvda), append(voLines, vo)
		}
		browseStep(t, b, nvdaMode(action.NVDAModeFocus))
		return nvdaLines, voLines
	}
	SetNVDASettings(b, nil)
	nvdaDefault, voDefault := readAll()
	s = preset.NVDADefaults()
	for k, v := range map[preset.NVDAInertSetting]int{
		preset.NVDAReportEmphasis: 1, preset.NVDAReportStyle: 1, preset.NVDAReportPage: 0, preset.NVDAReportLineNumber: 1,
		preset.NVDAReportLineSpacing: 1, preset.NVDAReportCellBorders: 2, preset.NVDAReportComments: 0, preset.NVDAReportBookmarks: 0,
		preset.NVDAReportSmallCaps: 1, preset.NVDADetectFormatAfterCursor: 1, preset.NVDAReportTooltips: 1,
		preset.NVDAGuessPositionInfo: 1, preset.NVDAIndentToneDuration: 500,
		preset.NVDACapPitchChange: -50, preset.NVDAUseSpellingFunctionality: 0,
		preset.NVDAMultiPressTimeout: 100,
	} {
		preset.SetNVDAInert(&s, k, v)
	}
	SetNVDASettings(b, &s)
	nvdaInert, voInert := readAll()
	if !reflect.DeepEqual(nvdaInert, nvdaDefault) || !reflect.DeepEqual(voInert, voDefault) {
		t.Errorf("inert settings changed what is said: NVDA %q (VoiceOver %q), with the defaults %q (%q)", nvdaInert, voInert, nvdaDefault, voDefault)
	}
}

// Browse mode settings: with the audio indication off NVDA says the mode;
// with auto pass-through off, focus on a field leaves browse mode on; with
// trapping off, a key with no command reaches the page.
func TestE2EBrowseModeSettings(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/blank")
	do(t, b, js(`document.body.innerHTML = '<p>Top</p><input aria-label="Name"><p id="k"></p>';
		document.addEventListener('keydown', (e) => { document.getElementById('k').textContent += e.key; })`))
	TakeAnnouncements(b)
	s := preset.NVDADefaults()
	s.PassThroughAudioIndication, s.AutoPassThroughOnFocusChange, s.TrapNonCommandGestures = false, false, false
	SetNVDASettings(b, &s)
	if nvda, _, _ := browseStep(t, b, nvdaMode(action.NVDAModeBrowse)); !reflect.DeepEqual(nvda, []string{"Browse mode"}) {
		t.Errorf("entering browse mode: NVDA %q, want Browse mode", nvda)
	}
	browseStep(t, b, press("Control+Home"), press("Tab"))
	if got := NVDAMode(b); got != action.NVDAModeBrowse {
		t.Errorf("focus on a field with auto pass-through off: mode %q, want browse", got)
	}
	browseStep(t, b, press("Shift+Tab"))
	nvda, _, results := browseStep(t, b, press("z"))
	for _, r := range results {
		if strings.Contains(r, "no command is bound") {
			t.Errorf("z was trapped: %q", results)
		}
	}
	if slices.Contains(nvda, "(sound: default beep)") {
		t.Errorf("z with trapping off: NVDA %q, want no beep", nvda)
	}
	if typed, err := b.active.Evaluate(`() => document.getElementById('k').textContent`); err != nil || !strings.HasSuffix(typed.(string), "z") {
		t.Errorf("page saw %q (%v), want z", typed, err)
	}

	// The panel (NVDA+Control+B): Touch navigation elements is disabled on
	// a Windows without touch, so neither Tab nor its access key, Alt+O,
	// reaches it; Native selection mode is the last control before OK, after
	// Keep search history.
	browseStep(t, b, press("NVDA+Control+B"))
	if nvda, vo, results := browseStep(t, b, press("Alt+o")); len(nvda) != 0 || len(vo) != 0 || len(results) != 1 || !strings.Contains(results[0], "no control has that access key") {
		t.Errorf("Alt+O: NVDA %q (VoiceOver %q), results %q; want nothing said", nvda, vo, results)
	}
	var last, keep []string
	for range 30 {
		nvda, _, _ := browseStep(t, b, press("Tab"))
		if len(nvda) > 0 && nvda[0] == "Keep search history" {
			keep = nvda
		}
		if slices.Contains(nvda, "Touch navigation elements:") {
			t.Errorf("Tab reached Touch navigation elements: %q", nvda)
		}
		if reflect.DeepEqual(nvda, []string{"OK", "button"}) {
			break
		}
		last = nvda
	}
	if len(last) == 0 || last[0] != "Native selection mode on page load" {
		t.Errorf("before OK: NVDA %q, want Native selection mode on page load", last)
	}
	// Keep search history (virtualBuffers.findHistory) comes before it, a
	// FeatureFlagCombo on its default.
	if want := []string{"Keep search history", "combo box", "Default (Enabled)", "collapsed", "Alt plus K"}; !reflect.DeepEqual(keep, want) {
		t.Errorf("Keep search history: NVDA %q, want %q", keep, want)
	}
	browseStep(t, b, press("Escape"))

	// virtualBuffers.linesPerPage: Page Down / Page Up move 25 lines by
	// default, 5 set; maxLineLength: a line holds 100 characters by
	// default, 20 set, wrapping at a word.
	do(t, b, js(`let h = ''; for (let i = 1; i <= 40; i++) h += '<p>Line ' + i + '</p>';
		document.body.innerHTML = '<p>alpha bravo charlie delta echo foxtrot golf hotel india juliet</p>' + h`))
	SetNVDASettings(b, nil)
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse))
	for _, c := range []struct {
		label string
		set   func(*preset.NVDASettings)
		keys  []string
		want  [][]string
	}{
		{"defaults", nil, []string{"Control+Home", "PageDown", "PageUp"},
			[][]string{{"alpha bravo charlie delta echo foxtrot golf hotel india juliet"}, {"Line 25"}, {"alpha bravo charlie delta echo foxtrot golf hotel india juliet"}}},
		{"5 lines per page", func(s *preset.NVDASettings) { s.LinesPerPage = 5 }, []string{"Control+Home", "PageDown", "PageDown", "PageUp"},
			[][]string{{"alpha bravo charlie delta echo foxtrot golf hotel india juliet"}, {"Line 5"}, {"Line 10"}, {"Line 5"}}},
		{"20 characters a line", func(s *preset.NVDASettings) { s.MaxLineLength = 20 }, []string{"Control+Home", "ArrowDown", "ArrowDown", "ArrowDown"},
			[][]string{{"alpha bravo charlie"}, {"delta echo foxtrot"}, {"golf hotel india"}, {"juliet"}}},
	} {
		s := preset.NVDADefaults()
		if c.set != nil {
			c.set(&s)
		}
		SetNVDASettings(b, &s)
		var got [][]string
		for _, k := range c.keys {
			nvda, _, _ := browseStep(t, b, press(k))
			got = append(got, nvda)
		}
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: NVDA %q, want %q", c.label, got, c.want)
		}
	}

	// NVDA 2027.2's maxLineLength 0 (NVDAMaxLineLengthUnbounded): lines
	// aren't split by length, so a 150 character paragraph is one line,
	// which the default's 100 wraps.
	long := strings.TrimSpace(strings.Repeat("word ", 30))
	do(t, b, js(`document.body.innerHTML = '<p>`+long+`</p><p>Next</p>'`))
	for _, c := range []struct {
		label string
		max   int
		want  [][]string
	}{
		{"default line length", 0, [][]string{{strings.TrimSpace(strings.Repeat("word ", 20))}, {strings.TrimSpace(strings.Repeat("word ", 10))}}},
		{"no line length limit", preset.NVDAMaxLineLengthUnbounded, [][]string{{long}, {"Next"}}},
	} {
		s := preset.NVDADefaults()
		s.MaxLineLength = c.max
		SetNVDASettings(b, &s)
		var got [][]string
		for _, k := range []string{"Control+Home", "ArrowDown"} {
			nvda, _, _ := browseStep(t, b, press(k))
			got = append(got, nvda)
		}
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: NVDA %q, want %q", c.label, got, c.want)
		}
	}
}

// With focus moving the navigator object off (NVDA+7), the navigator stays
// where it was when focus moves.
func TestE2EFocusMovesNavigatorObject(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/blank")
	do(t, b, js(`document.body.innerHTML = '<button>One</button><button>Two</button>'`), press("Tab"))
	TakeAnnouncements(b)
	if nvda, _, _ := browseStep(t, b, press("NVDA+7")); !reflect.DeepEqual(nvda, []string{"focus moves navigator object off"}) {
		t.Errorf("NVDA+7: NVDA %q", nvda)
	}
	browseStep(t, b, press("Tab"))
	if nvda, _, _ := browseStep(t, b, press("NVDA+Numpad5")); !slices.Contains(nvda, "One") {
		t.Errorf("navigator object after focus moved with NVDA+7 off: NVDA %q, want One", nvda)
	}
}

// NVDA's settings dialog (NVDA+Control+D, NVDA+Control+B): keys go to it,
// VoiceOver hearing none of it. Tab to Articles, Space ticks it and Enter
// (OK) saves it: an article is announced in browse mode. Escape (Cancel)
// drops it instead. Unticking automatic focus mode for focus changes keeps
// browse mode as Tab lands on a field.
func TestE2ENVDASettingsPanels(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/blank")
	do(t, b, js(`document.body.innerHTML = '<article><p>Hello</p></article><p>After</p><input aria-label="Name">'`))
	TakeAnnouncements(b)
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"))
	// tabTo tabs through the dialog to the control labelled label.
	tabTo := func(label string) {
		t.Helper()
		for range 80 {
			nvda, vo, _ := browseStep(t, b, press("Tab"))
			if len(vo) != 0 {
				t.Errorf("VoiceOver heard the dialog: %q", vo)
			}
			if slices.Contains(nvda, label) {
				return
			}
		}
		t.Fatalf("Tab never reached %q", label)
	}
	articles := func(ok string) []string {
		t.Helper()
		nvda, vo, _ := browseStep(t, b, press("NVDA+Control+D"))
		if want := []string{"NVDA Settings: Document Formatting (normal configuration)", "dialog", "Document Formatting", "property page"}; len(nvda) < 4 || !reflect.DeepEqual(nvda[:4], want) || len(vo) != 0 {
			t.Errorf("NVDA+Control+D: NVDA %q (VoiceOver %q), want %q first", nvda, vo, want)
		}
		tabTo("Articles")
		if nvda, _, _ := browseStep(t, b, press("Space")); !reflect.DeepEqual(nvda, []string{"checked"}) {
			t.Errorf("Space on Articles: NVDA %q, want checked", nvda)
		}
		if nvda, vo, _ := browseStep(t, b, press(ok)); !slices.Contains(nvda, "document") || len(vo) != 0 {
			t.Errorf("%s: NVDA %q (VoiceOver %q), want the document again", ok, nvda, vo)
		}
		nvda, _, _ = browseStep(t, b, press("Control+Home"))
		return nvda
	}
	if got, want := articles("Escape"), []string{"Hello"}; !reflect.DeepEqual(got, want) || NVDASettings(b).ReportArticles {
		t.Errorf("Escape: the top line %q, want %q (articles %v)", got, want, NVDASettings(b).ReportArticles)
	}
	// Alt+F4 (WM_CLOSE) is Cancel as Escape is (SettingsDialog.onCancel):
	// the change dropped, NVDA back in the document.
	if got, want := articles("Alt+F4"), []string{"Hello"}; !reflect.DeepEqual(got, want) || NVDASettings(b).ReportArticles || b.nvda.settingsPanel != nil {
		t.Errorf("Alt+F4: the top line %q, want %q (articles %v)", got, want, NVDASettings(b).ReportArticles)
	}
	if got, want := articles("Enter"), []string{"article", "Hello"}; !reflect.DeepEqual(got, want) || !NVDASettings(b).ReportArticles {
		t.Errorf("Enter: the top line %q, want %q (articles %v)", got, want, NVDASettings(b).ReportArticles)
	}
	// Emphasis (Alt+M, shared with Frames: focus moves to it), ticked and
	// saved, changes nothing said in the page: back into the article from
	// below, NVDA says it as before.
	browseStep(t, b, press("ArrowDown"))
	browseStep(t, b, press("NVDA+Control+D"))
	if nvda, vo, _ := browseStep(t, b, press("Alt+m")); !reflect.DeepEqual(nvda, []string{"Emphasis", "check box", "not checked", "Alt plus M"}) || len(vo) != 0 {
		t.Errorf("Alt+M: NVDA %q (VoiceOver %q)", nvda, vo)
	}
	browseStep(t, b, press("Space"), press("Enter"))
	if nvda, _, _ := browseStep(t, b, press("Control+Home")); !reflect.DeepEqual(nvda, []string{"article", "Hello"}) ||
		preset.NVDAInertOf(NVDASettings(b), preset.NVDAReportEmphasis) != 1 {
		t.Errorf("emphasis on: the top line %q, want article, Hello (emphasis %d)", nvda, preset.NVDAInertOf(NVDASettings(b), preset.NVDAReportEmphasis))
	}

	nvda, vo, _ := browseStep(t, b, press("NVDA+Control+B"))
	if len(nvda) < 2 || nvda[0] != "NVDA Settings: Browse Mode (normal configuration)" || len(vo) != 0 {
		t.Errorf("NVDA+Control+B: NVDA %q (VoiceOver %q)", nvda, vo)
	}
	// NVDA's global commands run in the dialog (see nvdawindow.go): NVDA+T
	// says its title (_getDialogTitle), the report commands answer at the
	// spin control, its number selected.
	checkNVDAWindowGlobals(t, b, "NVDA Settings: Browse Mode (normal configuration)",
		[]string{"Maximum number of characters on one line", "spin button", "100", "focused", "Alt plus M"})
	for _, s := range []struct {
		key  string
		want []string
	}{
		{"NVDA+ArrowUp", []string{"100"}},
		{"NVDA+Shift+ArrowUp", []string{"100 selected"}},
	} {
		if nvda, vo, _ := browseStep(t, b, press(s.key)); !reflect.DeepEqual(nvda, s.want) || len(vo) != 0 {
			t.Errorf("%s in the settings dialog: NVDA %q (VoiceOver %q), want %q", s.key, nvda, vo, s.want)
		}
	}
	tabTo("Automatic focus mode for focus changes")
	if nvda, _, _ := browseStep(t, b, press("Space")); !reflect.DeepEqual(nvda, []string{"not checked"}) {
		t.Errorf("Space on automatic focus mode: NVDA %q, want not checked", nvda)
	}
	browseStep(t, b, press("Enter"))
	if NVDASettings(b).AutoPassThroughOnFocusChange {
		t.Error("automatic focus mode for focus changes still on after OK")
	}
	browseStep(t, b, press("Control+Home"), press("Tab"))
	if got := NVDAMode(b); got != action.NVDAModeBrowse {
		t.Errorf("Tab onto the field: mode %q, want browse", got)
	}

	// NVDA+Control+G, V, U, W, K and M open the General, Speech, Audio,
	// Magnifier, Keyboard and Mouse panels, none of them "not simulated";
	// VoiceOver hears none of it.
	for _, c := range []struct{ key, title string }{
		{"NVDA+Control+G", "General"}, {"NVDA+Control+V", "Speech"}, {"NVDA+Control+U", "Audio"}, {"NVDA+Control+W", "Magnifier"},
		{"NVDA+Control+K", "Keyboard"}, {"NVDA+Control+M", "Mouse"},
	} {
		nvda, vo, results := browseStep(t, b, press(c.key))
		want := []string{"NVDA Settings: " + c.title + " (normal configuration)", "dialog", c.title, "property page"}
		if c.title == "Magnifier" {
			// None of its controls is simulated: focus is on the categories list.
			want = []string{"NVDA Settings: Magnifier (normal configuration)", "dialog", "Categories:", "list"}
		}
		if len(nvda) < 4 || !reflect.DeepEqual(nvda[:4], want) || len(vo) != 0 || strings.Contains(strings.Join(results, " "), "not simulated") {
			t.Errorf("%s: NVDA %q (VoiceOver %q, %q), want %q first", c.key, nvda, vo, results, want)
		}
		browseStep(t, b, press("Escape"))
	}
	// The Mouse panel's "Play audio coordinates when mouse moves" (Alt+P):
	// OK turns it on, and a hover beeps before NVDA's mouse speech;
	// VoiceOver hears no beep. Alt+P and OK again turn it off.
	if nvda, _, _ := browseStep(t, b, press("NVDA+Control+M"), press("Alt+p")); len(nvda) < 4 ||
		!reflect.DeepEqual(nvda[len(nvda)-4:], []string{"Play audio coordinates when mouse moves", "check box", "checked", "Alt plus P"}) {
		t.Errorf("Mouse panel Alt+P: NVDA %q", nvda)
	}
	browseStep(t, b, press("Enter"))
	if !NVDASettings(b).AudioCoordinatesOnMouseMove {
		t.Error("Play audio coordinates when mouse moves off after Alt+P and OK")
	}
	// VoiceOver says the item under the pointer itself ("Speak text under
	// mouse after delay"), as VO+Fn+F5 does: the paragraph's centre, past
	// its text, is the article's. No beep.
	nvda, vo, _ = browseStep(t, b, hover("article p"))
	if len(nvda) != 2 || !strings.HasPrefix(nvda[0], audioCoordinatesSound) || nvda[1] != "Hello" ||
		!reflect.DeepEqual(vo, []string{"article"}) {
		t.Errorf("hover with audio coordinates: NVDA %q (VoiceOver %q), want the beep, then Hello (VoiceOver article alone)", nvda, vo)
	}
	browseStep(t, b, press("NVDA+Control+M"), press("Alt+p"), press("Enter"))
	if NVDASettings(b).AudioCoordinatesOnMouseMove {
		t.Error("Play audio coordinates when mouse moves still on after Alt+P and OK again")
	}
	// The Speech panel starts with its Synthesizer group (the synthesizer's
	// description in a read-only edit, then Change...), then OneCore's
	// settings, then the voice panel's others, in NVDA's order.
	for i, s := range []struct {
		key  string
		want []string
	}{
		{"NVDA+Control+V", []string{"NVDA Settings: Speech (normal configuration)", "dialog", "Speech", "property page",
			"Synthesizer", "grouping", "edit", "read only", "multi line", "Windows One Core voices"}},
		{"Tab", []string{"Change dot dot dot", "button", "Alt plus H"}},
		{"Tab", []string{"Voice:", "combo box", "Microsoft David - English (United States)", "collapsed", "Alt plus V"}},
		{"Tab", []string{"Rate:", "slider", "50", "Alt plus R"}},
		{"Tab", []string{"Rate boost", "check box", "not checked", "Alt plus T"}},
		{"Tab", []string{"Pitch:", "slider", "50", "Alt plus P"}},
		{"Tab", []string{"Volume:", "slider", "50", "Alt plus O"}},
		{"Tab", []string{"Natural pause after punctuation", "check box", "checked"}},
		{"Tab", []string{"Automatic language switching (when supported)", "check box", "checked"}},
		// Change... (Alt+H) opens the Select Synthesizer dialog over it.
		{"Alt+h", []string{"Select Synthesizer", "dialog", "Synthesizer:", "combo box", "Windows One Core voices", "collapsed", "Alt plus S"}},
		{"ArrowUp", []string{"Microsoft Speech API version 5 (64 bit)"}},
		{"Escape", []string{"NVDA Settings: Speech (normal configuration)", "dialog", "Speech", "property page",
			"Synthesizer", "grouping", "Change dot dot dot", "button", "Alt plus H"}},
	} {
		if nvda, vo, _ := browseStep(t, b, press(s.key)); !reflect.DeepEqual(nvda, s.want) || len(vo) != 0 {
			t.Errorf("Speech panel %d %s: NVDA %q (VoiceOver %q), want %q", i, s.key, nvda, vo, s.want)
		}
	}
	browseStep(t, b, press("Escape"))

	// Speak typed characters Off (Keyboard) silences typing echo; Escape
	// first leaves it on.
	do(t, b, js(`document.body.innerHTML = '<input aria-label="Name"><textarea aria-label="Notes" rows="6">A1\nA2\n\nB1\nB2</textarea>'`))
	browseStep(t, b, nvdaMode(action.NVDAModeFocus), press("Tab"))
	typedChars := func(ok string) []string {
		t.Helper()
		browseStep(t, b, press("NVDA+Control+K"))
		if nvda, _, _ := browseStep(t, b, press("Alt+C"), press("ArrowUp")); !reflect.DeepEqual(nvda, []string{"Speak typed characters:", "combo box", "Only in edit controls", "collapsed", "Alt plus C", "Off"}) {
			t.Errorf("Speak typed characters Off: NVDA %q", nvda)
		}
		browseStep(t, b, press(ok))
		nvda, _, _ := browseStep(t, b, press("x"))
		return nvda
	}
	if got, want := typedChars("Escape"), []string{"x"}; !reflect.DeepEqual(got, want) {
		t.Errorf("typing after Escape: NVDA %q, want %q", got, want)
	}
	if got, want := typedChars("Alt+F4"), []string{"x"}; !reflect.DeepEqual(got, want) {
		t.Errorf("typing after Alt+F4: NVDA %q, want %q", got, want)
	}
	if got := typedChars("Enter"); len(got) != 0 || NVDASettings(b).SpeakTypedCharacters != preset.NVDAEchoOff {
		t.Errorf("typing after Enter: NVDA %q, want nothing (typed characters %q)", got, NVDASettings(b).SpeakTypedCharacters)
	}

	// Paragraph style, on the Document Navigation panel, which only the
	// categories list reaches: single line break, and Control+ArrowDown in
	// the text area moves by line, NVDA moving the caret itself.
	browseStep(t, b, press("Tab"))
	b.active.Evaluate(`() => document.activeElement.setSelectionRange(0, 0)`)
	browseStep(t, b, press("NVDA+Control+M"))
	if nvda, _, _ := browseStep(t, b, press("Shift+Tab")); !reflect.DeepEqual(nvda, []string{"Categories:", "list", "Alt plus C", "Mouse", "9 of 20"}) {
		t.Errorf("Shift+Tab to the categories: NVDA %q", nvda)
	}
	for range 6 {
		browseStep(t, b, press("ArrowDown"))
	}
	if nvda, _, _ := browseStep(t, b, press("Tab")); len(nvda) < 3 || nvda[0] != "Document Navigation" || nvda[2] != "Paragraph style:" {
		t.Errorf("Tab into Document Navigation: NVDA %q", nvda)
	}
	if nvda, _, _ := browseStep(t, b, press("ArrowDown"), press("ArrowDown")); !reflect.DeepEqual(nvda, []string{"Handled by application", "Single line break"}) {
		t.Errorf("paragraph style: NVDA %q", nvda)
	}
	browseStep(t, b, press("Enter"))
	if got := NVDASettings(b).ParagraphStyle; got != preset.NVDAParagraphSingleLineBreak {
		t.Errorf("paragraph style after OK: %q", got)
	}
	if nvda, _, _ := browseStep(t, b, press("Control+ArrowDown")); !reflect.DeepEqual(nvda, []string{"A 2"}) {
		t.Errorf("Control+ArrowDown by single line break: NVDA %q, want A 2", nvda)
	}

	// Advanced, the last category: Tab reaches its warning check box, then
	// Restore defaults; the Annotations group is disabled until the warning
	// box is checked, so Tab goes on to OK, and after Space it reaches the
	// group. Escape drops it all.
	browseStep(t, b, press("NVDA+Control+V"), press("Shift+Tab"))
	if nvda, _, _ := browseStep(t, b, press("End")); !reflect.DeepEqual(nvda, []string{"Advanced", "20 of 20"}) {
		t.Errorf("End in the categories: NVDA %q", nvda)
	}
	nvda, vo, _ = browseStep(t, b, press("Tab"))
	if want := []string{"Advanced", "property page",
		"Warning! The following settings are for advanced users. Changing them may cause NVDA to function incorrectly. " +
			"Please only change these if you know what you are doing or have been specifically instructed by NVDA developers.",
		"I understand that changing these settings may cause NVDA to function incorrectly.", "check box", "not checked",
	}; !reflect.DeepEqual(nvda, want) || len(vo) != 0 {
		t.Errorf("Tab into Advanced: NVDA %q (VoiceOver %q), want %q", nvda, vo, want)
	}
	for _, want := range [][]string{{"Restore defaults", "button"}, {"OK", "button"}} {
		if nvda, _, _ := browseStep(t, b, press("Tab")); !reflect.DeepEqual(nvda, want) {
			t.Errorf("Tab with the warning box unchecked: NVDA %q, want %q", nvda, want)
		}
	}
	browseStep(t, b, press("Shift+Tab"), press("Shift+Tab"), press("Space"), press("Tab"))
	// Every one of AdvancedPanelControls, in NVDA's order, with its labels:
	// the NVDA Development group (its button disabled, the box unchecked),
	// the Microsoft UI Automation group, then the Annotations group.
	for _, want := range [][]string{
		{"NVDA Development", "grouping", "Enable loading custom code from Developer Scratchpad directory", "check box", "not checked"},
		{"Microsoft UI Automation", "grouping", "Registration for UI Automation events and property changes:", "combo box",
			"Automatic (prefer selective)", "collapsed", "Alt plus S"},
		{"Use UI Automation to access Microsoft Word document controls", "combo box", "Default (Where suitable)", "collapsed", "Alt plus W"},
		{"Use UI Automation to access Microsoft Excel spreadsheet controls when available", "check box", "not checked", "Alt plus E"},
		{"Windows Console support:", "combo box", "Automatic (prefer UIA)", "collapsed", "Alt plus O"},
		{"Use UIA with Microsoft Edge and other Chromium based browsers when available:", "combo box", "Default (Only when necessary)", "collapsed", "Alt plus C"},
		{"Use enhanced event processing (requires restart)", "combo box", "Default (Enabled)", "collapsed", "Alt plus H"},
		{"Annotations", "grouping", "Report has details' for structured annotations", "check box", "checked"},
		{"Report aria-description always", "check box", "checked"},
		{"Braille", "grouping", "Report live regions:", "combo box", "Default (Enabled)", "collapsed"},
		{"Terminal programs", "grouping", "Speak passwords in all enhanced terminals (may improve performance)", "check box", "not checked", "Alt plus P"},
		{"Use enhanced typed character support in legacy Windows Console when available", "check box", "checked", "Alt plus Y"},
		{"Diff algorithm:", "combo box", "Automatic (prefer Diff Match Patch)", "collapsed", "Alt plus D"},
		{"Speak new text in Windows Terminal via:", "combo box", "Default (Diffing)", "collapsed"},
		{"Speech", "grouping", "Attempt to cancel speech for expired focus events:", "combo box", "Default (Yes)", "collapsed"},
		{"Trim leading silence in speech audio", "check box", "checked"},
		{"Use WASAPI for SAPI 4 audio output:", "combo box", "Default (Enabled)", "collapsed"},
		{"Use modern regular expression engine for speech dictionary entries:", "combo box", "Default (Disabled)", "collapsed"},
		{"Virtual Buffers", "grouping", "Load Chromium virtual buffer when document busy.", "combo box", "Default (Enabled)", "collapsed"},
		{"Editable Text", "grouping", "Caret movement timeout (in ms)", "spin button", "100"},
		{"Document Formatting", "grouping", "Report transparent color values", "check box", "not checked"},
		{"Debug logging", "grouping", "Enabled logging categories", "list", "hw Io", "check box", "not checked"},
		{"Play a sound for logged errors:", "combo box", "Only in NVDA test versions", "collapsed", "Alt plus R"},
	} {
		if nvda, vo, _ := browseStep(t, b, press("Tab")); !reflect.DeepEqual(nvda, want) || len(vo) != 0 {
			t.Errorf("Tab with the warning box checked: NVDA %q (VoiceOver %q), want %q", nvda, vo, want)
		}
	}
	// Checking the scratchpad box enables the Open developer scratchpad
	// directory button after it.
	tabTo("NVDA Development")
	browseStep(t, b, press("Space"))
	if nvda, _, _ := browseStep(t, b, press("Tab")); !reflect.DeepEqual(nvda, []string{"Open developer scratchpad directory", "button"}) {
		t.Errorf("Tab with the scratchpad box checked: NVDA %q, want the Open developer scratchpad directory button", nvda)
	}
	tabTo("Report has details' for structured annotations") // the opening quote unspoken at symbol level some
	browseStep(t, b, press("Space"), press("Escape"))
	if !NVDASettings(b).ReportDetails || preset.NVDAInertOf(NVDASettings(b), preset.NVDAEnableScratchpadDir) != 0 {
		t.Error("Escape saved the Advanced panel")
	}
	// Its Chromium combo box's Yes (UI Automation) is saved, OK's result
	// saying the simulation doesn't have it; Restore defaults and OK put it back.
	browseStep(t, b, press("NVDA+Control+V"), press("Shift+Tab"), press("End"), press("Tab"), press("Space"))
	tabTo("Use UIA with Microsoft Edge and other Chromium based browsers when available:")
	if nvda, _, _ := browseStep(t, b, press("ArrowDown")); len(nvda) == 0 || nvda[len(nvda)-1] != "Only when necessary" {
		t.Errorf("ArrowDown on the Chromium combo box: NVDA %q, want Only when necessary last", nvda)
	}
	if _, _, results := browseStep(t, b, press("ArrowDown"), press("Enter")); len(results) == 0 ||
		!strings.Contains(results[len(results)-1], "\"Use UIA with Microsoft Edge and other Chromium based browsers when available\" is Yes, which the simulation doesn't have") {
		t.Errorf("OK with UIA in Chromium Yes: results %q, want it said not simulated", results)
	}
	if got := preset.NVDAInertOf(NVDASettings(b), preset.NVDAAllowUIAInChromium); got != 2 {
		t.Errorf("UIA in Chromium after OK: %d, want 2 (Yes)", got)
	}
	browseStep(t, b, press("NVDA+Control+V"), press("Shift+Tab"), press("End"), press("Tab"), press("Tab"), press("Enter"), press("Tab"), press("Enter"))
	if got := preset.NVDAInertOf(NVDASettings(b), preset.NVDAAllowUIAInChromium); got != 0 || !NVDASettings(b).ReportDetails {
		t.Errorf("UIA in Chromium after Restore defaults and OK: %d, want 0 (Default)", got)
	}

	// Its Speech, Virtual Buffers and text paragraph controls, with NVDA's
	// labels and defaults: No for expired focus speech, the speech
	// dictionaries' modern regular expression engine Enabled, the busy document's
	// buffer Disabled, and a regular expression typed into its edit box
	// (its text selected as Tab lands on it, so typing replaces it). OK
	// applies them: P then finds the paragraph the expression finds.
	browseStep(t, b, press("NVDA+Control+V"), press("Shift+Tab"), press("End"), press("Tab"), press("Space"))
	tabTo("Attempt to cancel speech for expired focus events:")
	if nvda, _, _ := browseStep(t, b, press("End")); !reflect.DeepEqual(nvda, []string{"No"}) {
		t.Errorf("End on expired focus speech: NVDA %q, want No", nvda)
	}
	nvda, _, _ = browseStep(t, b, press("Tab"), press("Tab"), press("Tab"))
	if want := []string{"Use modern regular expression engine for speech dictionary entries:", "combo box", "Default (Disabled)", "collapsed"}; len(nvda) < len(want) || !reflect.DeepEqual(nvda[len(nvda)-len(want):], want) {
		t.Errorf("Tab to the speech dictionary regular expression engine: NVDA %q, want %q last", nvda, want)
	}
	if nvda, _, _ := browseStep(t, b, press("End")); !reflect.DeepEqual(nvda, []string{"Enabled"}) {
		t.Errorf("End on the speech dictionary regular expression engine: NVDA %q, want Enabled", nvda)
	}
	nvda, _, _ = browseStep(t, b, press("Tab"))
	if want := []string{"Virtual Buffers", "grouping", "Load Chromium virtual buffer when document busy.", "combo box", "Default (Enabled)", "collapsed"}; len(nvda) < len(want) || !reflect.DeepEqual(nvda[len(nvda)-len(want):], want) {
		t.Errorf("Tab to the Virtual Buffers group: NVDA %q, want %q last", nvda, want)
	}
	browseStep(t, b, press("ArrowDown"))
	tabTo("Regular expression for text paragraph navigation")
	browseStep(t, b, press("t"), press("w"), press("o"), press("Enter"))
	if s := NVDASettings(b); s.SpeechDictsUseModernRegex != preset.NVDABoolFlagEnabled {
		t.Errorf("Advanced after OK: speech dictionary regex %q, want ENABLED", s.SpeechDictsUseModernRegex)
	}
	if s := NVDASettings(b); s.CancelExpiredFocusSpeech != preset.NVDAExpiredFocusNo || s.LoadChromiumVBufOnBusyState != preset.NVDABoolFlagDisabled || s.TextParagraphRegex != "two" {
		t.Errorf("Advanced after OK: expired focus %d, busy %q, regex %q", s.CancelExpiredFocusSpeech, s.LoadChromiumVBufOnBusyState, s.TextParagraphRegex)
	}
	do(t, b, js(`document.body.innerHTML = '<p>One.</p><p>Then two here</p><p>Three.</p>'`))
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"))
	if nvda, _, _ := browseStep(t, b, press("p")); !reflect.DeepEqual(nvda, []string{"Then two here"}) {
		t.Errorf("p with the regular expression two: NVDA %q", nvda)
	}
	SetNVDASettings(b, nil)
	do(t, b, js(`document.body.innerHTML = '<input aria-label="Name"><textarea aria-label="Notes" rows="6">A1\nA2\n\nB1\nB2</textarea>'`))
	browseStep(t, b, nvdaMode(action.NVDAModeFocus), press("Tab"))

	// Windows OCR, before it: Recognition language (Windows OCR's one), then
	// its two check boxes. OK writes all three, the language included.
	browseStep(t, b, press("NVDA+Control+V"), press("Shift+Tab"), press("End"))
	if nvda, _, _ := browseStep(t, b, press("ArrowUp")); !reflect.DeepEqual(nvda, []string{"Windows OCR", "19 of 20"}) {
		t.Errorf("ArrowUp to Windows OCR: NVDA %q", nvda)
	}
	nvda, vo, _ = browseStep(t, b, press("Tab"))
	if want := []string{"Windows OCR", "property page", "Recognition language:", "combo box", "English (United States)", "collapsed", "Alt plus L"}; !reflect.DeepEqual(nvda, want) || len(vo) != 0 {
		t.Errorf("Tab into Windows OCR: NVDA %q (VoiceOver %q), want %q", nvda, vo, want)
	}
	if nvda, _, _ := browseStep(t, b, press("Tab")); !reflect.DeepEqual(nvda, []string{"Periodically refresh recognized content", "check box", "not checked", "Alt plus R"}) {
		t.Errorf("Tab to Periodically refresh: NVDA %q", nvda)
	}
	browseStep(t, b, press("Space"), press("Tab"), press("Space"), press("Enter"))
	if s := NVDASettings(b); s.OCRLanguage != "en-US" || !s.OCRAutoRefresh || !s.OCRAutoSayAllOnResult {
		t.Errorf("Windows OCR after OK: language %q, auto refresh %v, say all on result %v; want en-US, on, on", s.OCRLanguage, s.OCRAutoRefresh, s.OCRAutoSayAllOnResult)
	}

	// Privacy and Security (activatePrivacyAndSecuritySettings, bound
	// here): the Screen Curtain group, then General, in NVDA's order. Make
	// screen black asks with the screen curtain's warning dialog; its Yes
	// turns the curtain on at once (its sound, then focus back on the box,
	// checked); Cancel turns it off again (onDiscard), with its sound.
	ps := NVDASettings(b)
	ps.Gestures = map[string]string{"kb:nvda+alt+f9": "activatePrivacyAndSecuritySettings"}
	SetNVDASettings(b, &ps)
	const privacyTitle = "NVDA Settings: Privacy and Security (normal configuration)"
	blackBox := []string{"Screen Curtain", "grouping", "Make screen black (immediate effect)", "check box"}
	for i, s := range []struct {
		key  string
		want []string
	}{
		{"NVDA+Alt+F9", append([]string{privacyTitle, "dialog", "Privacy and Security", "property page"}, append(blackBox, "not checked")...)},
		{"Tab", []string{"Always show a warning when enabling Screen Curtain", "check box", "checked", "Alt plus S"}},
		{"Tab", []string{"Play sound when toggling Screen Curtain", "check box", "checked", "Alt plus P"}},
		{"Tab", []string{"General", "grouping", "Logging level:", "combo box", "info", "collapsed", "Alt plus O"}},
		{"Tab", []string{"Allow NV Access to gather NVDA usage statistics", "check box", "not checked"}},
		{"Tab", []string{"OK", "button"}},
		{"Shift+Tab", []string{"Privacy and Security", "property page", "General", "grouping", "Allow NV Access to gather NVDA usage statistics", "check box", "not checked"}},
	} {
		if nvda, vo, results := browseStep(t, b, press(s.key)); !reflect.DeepEqual(nvda, s.want) || len(vo) != 0 || strings.Contains(strings.Join(results, " "), "not simulated") {
			t.Errorf("Privacy and Security %d %s: NVDA %q (VoiceOver %q, %q), want %q", i, s.key, nvda, vo, results, s.want)
		}
	}
	for range 4 {
		browseStep(t, b, press("Shift+Tab"))
	}
	nvda, vo, _ = browseStep(t, b, press("Space"))
	if len(nvda) < 7 || !reflect.DeepEqual(nvda[:4], []string{"(sound: asterisk)", "checked", "Warning", "dialog"}) ||
		!reflect.DeepEqual(nvda[len(nvda)-3:], []string{"No", "button", "Alt plus N"}) || len(vo) != 0 {
		t.Errorf("Space on Make screen black: NVDA %q (VoiceOver %q), want the warning dialog", nvda, vo)
	}
	if nvda, vo, _ := browseStep(t, b, press("Alt+y")); !reflect.DeepEqual(nvda, append([]string{"(sound: screen curtain on)", privacyTitle, "dialog", "Privacy and Security", "property page"}, append(blackBox, "checked")...)) || len(vo) != 0 {
		t.Errorf("Yes: NVDA %q (VoiceOver %q), want the curtain's sound, then the box checked", nvda, vo)
	}
	if !b.nvda.curtain.running || b.nvda.curtainConf.enabled {
		t.Errorf("Yes: curtain running %v, enabled %v; want a temporary curtain", b.nvda.curtain.running, b.nvda.curtainConf.enabled)
	}
	if nvda, vo, _ := browseStep(t, b, press("Escape")); len(nvda) < 2 || nvda[0] != "(sound: screen curtain off)" || len(vo) != 0 {
		t.Errorf("Cancel: NVDA %q (VoiceOver %q), want the curtain's off sound, then the document", nvda, vo)
	}
	if b.nvda.curtain.running || b.nvda.settingsPanel != nil {
		t.Errorf("Cancel: curtain running %v, dialog %v", b.nvda.curtain.running, b.nvda.settingsPanel)
	}
	SetNVDASettings(b, nil)

	// The Speech panel's "Speech dictionaries" check list is
	// speech.speechDictionaries: with the voice's dictionary unchecked, its
	// entries stop; the temporary dictionary's, always applied, go on.
	ds := preset.NVDADefaults()
	ds.TemporaryDictionary = []preset.NVDASpeechDictEntry{{Pattern: "one", Replacement: "uno", Type: preset.NVDADictWord}}
	ds.VoiceDictionaries = map[string][]preset.NVDASpeechDictEntry{preset.NVDAOneCoreVoices[0]: {{Pattern: "two", Replacement: "dos", Type: preset.NVDADictWord}}}
	SetNVDASettings(b, &ds)
	do(t, b, js(`document.body.innerHTML = '<p>one two three</p>'`))
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse))
	if nvda, _, _ := browseStep(t, b, press("Control+Home")); !reflect.DeepEqual(nvda, []string{"uno dos three"}) {
		t.Errorf("both dictionaries: NVDA %q, want uno dos three", nvda)
	}
	browseStep(t, b, press("NVDA+Control+V"), press("Alt+e"))
	if nvda, vo, _ := browseStep(t, b, press("ArrowDown")); len(nvda) != 3 || !strings.HasPrefix(nvda[0], "Voice dictionary (one Core-Microsoft David") || nvda[2] != "checked" || len(vo) != 0 {
		t.Errorf("ArrowDown to the voice dictionary: NVDA %q (VoiceOver %q)", nvda, vo)
	}
	browseStep(t, b, press("Space"), press("Enter"))
	if s := NVDASettings(b); !s.UseDefaultDictionary || s.UseVoiceDictionary {
		t.Errorf("voice dictionary unchecked: default %v, voice %v", s.UseDefaultDictionary, s.UseVoiceDictionary)
	}
	if nvda, _, _ := browseStep(t, b, press("Control+Home")); !reflect.DeepEqual(nvda, []string{"uno two three"}) {
		t.Errorf("the voice dictionary off: NVDA %q, want uno two three", nvda)
	}
}
