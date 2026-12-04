package session

import (
	"reflect"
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
}
