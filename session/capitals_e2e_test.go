package session

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// NVDA's capital letter settings (sayCapForCapitals, beepForCapitals) as a
// capital is spelled: typed, and moved onto by character in browse mode.
// The pitch change (capPitchChange, 30 by default) wraps the beep and
// "cap", so its marker comes first.
func TestE2ECapitals(t *testing.T) {
	e2e(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<!doctype html><title>Caps</title><p>aB</p><label>Name <input></label>`)
	}))
	t.Cleanup(srv.Close)
	b := openAnnouncing(t, srv, "/")
	set := preset.NVDADefaults()
	set.SayCapForCapitals, set.BeepForCapitals = true, true
	SetNVDASettings(b, &set)
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"))
	if nvda, _, _ := browseStep(t, b, press("ArrowRight")); !reflect.DeepEqual(nvda, []string{"(higher pitch)", "(sound: capital beep)", "cap", "B"}) {
		t.Errorf("ArrowRight onto B: NVDA %q", nvda)
	}
	browseStep(t, b, press("Tab"))
	if nvda, _, _ := browseStep(t, b, press("Shift+Z")); !reflect.DeepEqual(nvda, []string{"(higher pitch)", "(sound: capital beep)", "cap", "Z"}) {
		t.Errorf("typed Z: NVDA %q", nvda)
	}

	// VoiceOver's own Change Pitch for capitals (its default) marks the
	// typed capital in its feed with its own "(higher pitch)" item; NVDA's
	// feed is the same whatever VoiceOver's setting, its marker an item of
	// NVDA's alone.
	defaults := preset.NVDADefaults()
	SetNVDASettings(b, &defaults)
	for _, c := range []struct {
		set preset.VoiceOverCapitals
		vo  []string
	}{
		{"", []string{"(higher pitch)", "Y"}},
		{preset.VoiceOverCapitalsSpeakCap, []string{"cap Y"}},
		{preset.VoiceOverCapitalsDoNothing, []string{"Y"}},
	} {
		SetVoiceOverCapitals(b, c.set)
		b.announcer.mu.Lock()
		before := len(b.announcer.said)
		b.announcer.mu.Unlock()
		nvda, vo, _ := browseStep(t, b, press("Shift+Y"))
		if !reflect.DeepEqual(nvda, []string{"(higher pitch)", "Y"}) || !reflect.DeepEqual(vo, c.vo) {
			t.Errorf("VoiceOver capitals %q, typed Y: NVDA %q, VoiceOver %q; want NVDA (higher pitch), Y and VoiceOver %q", c.set, nvda, vo, c.vo)
		}
		b.announcer.mu.Lock()
		for _, it := range b.announcer.said[before:] {
			if it.NVDA && it.VoiceOver {
				t.Errorf("VoiceOver capitals %q: %q shared by both readers", c.set, it.Text)
			}
		}
		b.announcer.mu.Unlock()
	}
}

// Delayed character descriptions (delayedCharacterDescriptions): moving by
// character, the character's description follows it, without "cap" but at
// the capital's pitch (getSingleCharDescription keeps capPitchChange); a
// typed character gets none.
func TestE2EDelayedDescriptions(t *testing.T) {
	e2e(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<!doctype html><title>Desc</title><p>aB,</p><label>Name <input></label>`)
	}))
	t.Cleanup(srv.Close)
	b := openAnnouncing(t, srv, "/")
	set := preset.NVDADefaults()
	set.DelayedCharacterDescriptions, set.SayCapForCapitals = true, true
	SetNVDASettings(b, &set)
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"))
	for _, s := range []struct {
		key  string
		want []string
	}{
		{"ArrowRight", []string{"(higher pitch)", "cap", "B", "(higher pitch)", "Bravo"}},
		{"ArrowRight", []string{"comma"}}, // no description
		{"Home", []string{"a", "Alfa"}},
	} {
		if nvda, _, _ := browseStep(t, b, press(s.key)); !reflect.DeepEqual(nvda, s.want) {
			t.Errorf("%s: NVDA %q, want %q", s.key, nvda, s.want)
		}
	}
	browseStep(t, b, press("Tab"))
	if nvda, _, _ := browseStep(t, b, press("x")); !reflect.DeepEqual(nvda, []string{"x"}) {
		t.Errorf("typed x: NVDA %q", nvda)
	}
	if nvda, _, _ := browseStep(t, b, press("ArrowLeft")); !reflect.DeepEqual(nvda, []string{"x", "Xray"}) {
		t.Errorf("ArrowLeft in the field: NVDA %q", nvda)
	}

	// NVDA's defaults otherwise (no "cap", no beep): the raised pitch is
	// all that tells B from b, on the letter and its description; a
	// negative change lowers it; 0, or the No speech synthesizer (no
	// PitchCommand), none.
	for _, c := range []struct {
		name  string
		pitch int
		synth synthDriver
		b     []string
	}{
		{"defaults", 30, synthOneCore, []string{"(higher pitch)", "B", "(higher pitch)", "Bravo"}},
		{"-20", -20, synthOneCore, []string{"(lower pitch)", "B", "(lower pitch)", "Bravo"}},
		{"0", 0, synthOneCore, []string{"B", "Bravo"}},
		{"No speech", 30, synthSilence, nil},
	} {
		set := preset.NVDADefaults()
		set.DelayedCharacterDescriptions = true
		preset.SetNVDAInert(&set, preset.NVDACapPitchChange, c.pitch)
		SetNVDASettings(b, &set)
		b.announcer.mu.Lock()
		setSynth(b.nvda, c.synth)
		b.announcer.mu.Unlock()
		browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"))
		if nvda, _, _ := browseStep(t, b, press("ArrowRight")); len(nvda)+len(c.b) > 0 && !reflect.DeepEqual(nvda, c.b) {
			t.Errorf("%s: ArrowRight onto B: NVDA %q, want %q", c.name, nvda, c.b)
		}
		if nvda, _, _ := browseStep(t, b, press("Home")); c.synth != synthSilence && !reflect.DeepEqual(nvda, []string{"a", "Alfa"}) {
			t.Errorf("%s: Home onto a: NVDA %q", c.name, nvda)
		}
	}
	b.announcer.mu.Lock()
	setSynth(b.nvda, synthOneCore)
	b.announcer.mu.Unlock()
}
