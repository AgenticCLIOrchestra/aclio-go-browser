package session

import (
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// With speechInterruptForCharacters off, a character typed while NVDA is
// still saying a focus announcement doesn't cut it off (a command key still
// does); with speechInterruptForEnter off, Enter doesn't either. The
// defaults cut it off.
func TestE2ESpeechInterruptSettings(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/form")
	// cut is whether NVDA's "Second" (Tab's focus speech) was cut off by
	// the keys after it in one batch.
	cut := func(after ...action.Action) bool {
		t.Helper()
		do(t, b, js(`document.getElementById('a').focus(); document.getElementById('b').value = ''`))
		TakeAnnouncements(b)
		do(t, b, append([]action.Action{press("Tab")}, after...)...)
		heard, c := false, false
		for _, a := range TakeAnnouncements(b) {
			if !a.NVDA && a.NVDACutOff {
				t.Errorf("%q: VoiceOver's alone, marked cut off", a.Text)
			}
			if a.NVDA && a.Text == "Second" {
				heard, c = true, a.NVDACutOff
			}
		}
		if !heard {
			t.Fatalf("Tab: NVDA didn't say Second")
		}
		return c
	}
	if !cut(typeText("#b", "x")) {
		t.Errorf("defaults: typing didn't cut off the focus announcement")
	}
	if !cut(press("Enter")) {
		t.Errorf("defaults: Enter didn't cut off the focus announcement")
	}
	s := preset.NVDADefaults()
	s.SpeechInterruptForCharacters = false
	SetNVDASettings(b, &s)
	if cut(typeText("#b", "x")) {
		t.Errorf("speechInterruptForCharacters off: typing cut off the focus announcement")
	}
	if cut(press("Shift+X"), press("Space")) {
		t.Errorf("speechInterruptForCharacters off: Shift+X, Space cut off the focus announcement")
	}
	if !cut(press("Enter")) {
		t.Errorf("speechInterruptForCharacters off: Enter didn't cut off the focus announcement")
	}
	if !cut(press("Control+a")) {
		t.Errorf("speechInterruptForCharacters off: Control+A didn't cut off the focus announcement")
	}
	s = preset.NVDADefaults()
	s.SpeechInterruptForEnter = false
	SetNVDASettings(b, &s)
	if cut(press("Enter")) {
		t.Errorf("speechInterruptForEnter off: Enter cut off the focus announcement")
	}
	if !cut(typeText("#b", "x")) {
		t.Errorf("speechInterruptForEnter off: typing didn't cut off the focus announcement")
	}
}

// reportAriaDescription, reportDetails and reportLinkType off each leave out
// their words in browse mode; the defaults keep them. An aria-description
// is told apart from an aria-describedby's: only it is left out by line, and
// quick navigation still reads it.
func TestE2EAnnotationSettings(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/blank")
	do(t, b, js(`document.body.innerHTML = '<p><button aria-description="Saves the draft">Save</button></p>' +
		'<p><button aria-describedby="d">Send</button></p><p id="d">Sends it</p>' +
		'<p><button aria-details="c">Edit</button></p><div role="comment" id="c">Check this</div>' +
		'<p><a href="#d">terms</a></p>'`))
	TakeAnnouncements(b)
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse))
	read := func() [][]string {
		t.Helper()
		var lines [][]string
		for _, k := range []string{"Control+Home", "ArrowDown", "ArrowDown", "ArrowDown", "ArrowDown", "ArrowDown"} {
			nvda, _, _ := browseStep(t, b, press(k))
			lines = append(lines, nvda)
		}
		return lines
	}
	defaults := [][]string{
		{"button", "Saves the draft", "Save"},
		{"button", "Sends it", "Send"},
		{"Sends it"},
		{"button", "has comment", "Edit"},
		{"Check this"},
		{"same page", "link", "terms"},
	}
	if got := read(); !reflect.DeepEqual(got, defaults) {
		t.Errorf("defaults: %q, want %q", got, defaults)
	}
	for _, c := range []struct {
		name string
		set  func(*preset.NVDASettings)
		line int
		want []string
	}{
		{"reportAriaDescription off", func(s *preset.NVDASettings) { s.ReportAriaDescription = false }, 0, []string{"button", "Save"}},
		{"reportDetails off", func(s *preset.NVDASettings) { s.ReportDetails = false }, 3, []string{"button", "Edit"}},
		{"reportLinkType off", func(s *preset.NVDASettings) { s.ReportLinkType = false }, 5, []string{"link", "terms"}},
	} {
		s := preset.NVDADefaults()
		c.set(&s)
		SetNVDASettings(b, &s)
		want := slices.Clone(defaults)
		want[c.line] = c.want
		if got := read(); !reflect.DeepEqual(got, want) {
			t.Errorf("%s: %q, want %q", c.name, got, want)
		}
	}
	// Quick navigation reads an aria-description with
	// reportObjectDescriptions, reportAriaDescription off or not.
	s := preset.NVDADefaults()
	s.ReportAriaDescription = false
	SetNVDASettings(b, &s)
	browseStep(t, b, press("Control+Home"))
	if nvda, _, _ := browseStep(t, b, press("b")); !reflect.DeepEqual(nvda, []string{"Send", "button", "Sends it"}) {
		t.Errorf("reportAriaDescription off, b: %q", nvda)
	}
	if nvda, _, _ := browseStep(t, b, press("Shift+b")); !reflect.DeepEqual(nvda, []string{"Save", "button", "Saves the draft"}) {
		t.Errorf("reportAriaDescription off, Shift+B: %q", nvda)
	}
	// On focus, an aria-description is spoken with descriptions off; an
	// aria-describedby's isn't.
	s = preset.NVDADefaults()
	s.ReportObjectDescriptions = false
	SetNVDASettings(b, &s)
	browseStep(t, b, nvdaMode(action.NVDAModeFocus))
	do(t, b, js(`document.querySelector('button').focus()`))
	if _, nvda := heardBoth(t, b, "Saves the draft", 700*time.Millisecond); !reflect.DeepEqual(nvda, []string{"Save", "button", "Saves the draft"}) {
		t.Errorf("descriptions off, focus on an aria-description: NVDA %q", nvda)
	}
	do(t, b, js(`document.querySelectorAll('button')[1].focus()`))
	if _, nvda := heardBoth(t, b, "button", 700*time.Millisecond); !reflect.DeepEqual(nvda, []string{"Send", "button"}) {
		t.Errorf("descriptions off, focus on an aria-describedby: NVDA %q", nvda)
	}
}
