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
