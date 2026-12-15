package session

import (
	"reflect"
	"strings"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
)

// NVDA's synth settings ring: it starts on Rate, NVDA+Control+arrows move
// along it and change the setting by its step (5), Page Up / Page Down by
// 20, within 0 to 100, each saying "<setting> <value>".
func TestE2ESynthSettingsRing(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/doc")
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse))
	for _, s := range []struct {
		key  string
		want string
	}{
		{"NVDA+Control+ArrowUp", "Rate 55"},
		{"NVDA+Control+PageDown", "Rate 35"},
		{"NVDA+Control+ArrowRight", "Rate boost off"},
		{"NVDA+Control+ArrowUp", "Rate boost on"},
		{"NVDA+Control+ArrowRight", "Pitch 50"},
		{"NVDA+Control+ArrowRight", "Volume 50"},
		{"NVDA+Control+PageUp", "Volume 70"},
		{"NVDA+Control+PageUp", "Volume 90"},
		{"NVDA+Control+PageUp", "Volume 100"},
		{"NVDA+Control+ArrowRight", "Voice Microsoft David - English (United States)"},
		{"NVDA+Control+ArrowDown", "Voice Microsoft David - English (United States)"},
		{"NVDA+Control+ArrowUp", "Voice Microsoft Mark - English (United States)"},
		{"NVDA+Control+ArrowLeft", "Volume 100"},
	} {
		if nvda, _, _ := browseStep(t, b, press(s.key)); !reflect.DeepEqual(nvda, []string{s.want}) {
			t.Errorf("%s: NVDA %q, want %q", s.key, nvda, s.want)
		}
	}

	// The Speech panel's voice controls are the ring's settings: they show
	// what the ring left, and change it at once (OK keeps it, Cancel puts
	// it back).
	browseStep(t, b, press("NVDA+Control+V"))
	for _, s := range []struct {
		key  string
		want []string
	}{
		{"Alt+v", []string{"Voice:", "combo box", "Microsoft Mark - English (United States)", "collapsed", "Alt plus V"}},
		{"ArrowDown", []string{"Microsoft Zira - English (United States)"}},
		{"Alt+r", []string{"Rate:", "slider", "35", "Alt plus R"}},
		{"ArrowUp", []string{"36"}},
		{"Alt+o", []string{"Volume:", "slider", "100", "Alt plus O"}},
		{"End", []string{"0"}},
	} {
		if nvda, vo, _ := browseStep(t, b, press(s.key)); !reflect.DeepEqual(nvda, s.want) || len(vo) != 0 {
			t.Errorf("Speech panel %s: NVDA %q (VoiceOver %q), want %q", s.key, nvda, vo, s.want)
		}
	}
	browseStep(t, b, press("Escape"))
	for _, s := range []struct {
		key  string
		want string
	}{
		{"NVDA+Control+ArrowRight", "Voice Microsoft Mark - English (United States)"},
		{"NVDA+Control+ArrowLeft", "Volume 100"},
	} {
		if nvda, _, _ := browseStep(t, b, press(s.key)); !reflect.DeepEqual(nvda, []string{s.want}) {
			t.Errorf("after Cancel, %s: NVDA %q, want %q", s.key, nvda, s.want)
		}
	}
	browseStep(t, b, press("NVDA+Control+V"), press("Alt+r"), press("ArrowUp"), press("Enter"))
	for _, s := range []struct {
		key  string
		want string
	}{
		{"NVDA+Control+ArrowLeft", "Pitch 50"},
		{"NVDA+Control+ArrowLeft", "Rate boost on"},
		{"NVDA+Control+ArrowLeft", "Rate 36"},
	} {
		if nvda, _, _ := browseStep(t, b, press(s.key)); !reflect.DeepEqual(nvda, []string{s.want}) {
			t.Errorf("after OK, %s: NVDA %q, want %q", s.key, nvda, s.want)
		}
	}

	// With No speech (NVDA+Control+S), the ring has no settings and NVDA
	// says nothing; Windows OneCore voices back, the ring is on Rate.
	browseStep(t, b, press("NVDA+Control+s"), press("End"), press("Enter"))
	if nvda, _, results := browseStep(t, b, press("NVDA+Control+ArrowUp")); len(nvda) != 0 || len(results) != 1 || !strings.Contains(results[0], "no settings") {
		t.Errorf("the ring with No speech: NVDA %q, results %q", nvda, results)
	}
	browseStep(t, b, press("NVDA+Control+s"), press("ArrowUp"), press("Enter"))
	if nvda, _, _ := browseStep(t, b, press("NVDA+Control+ArrowUp")); !reflect.DeepEqual(nvda, []string{"Rate 41"}) {
		t.Errorf("the ring with OneCore back: NVDA %q, want Rate 41", nvda)
	}
}
