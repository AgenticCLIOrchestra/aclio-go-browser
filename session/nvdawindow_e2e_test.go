package session

import (
	"reflect"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// checkNVDAWindowGlobals checks NVDA's global commands in one of its own
// windows open over b's page (title its title, focus what NVDA+Tab says of
// its focused control), as they run in any of NVDA's wx windows: NVDA+T
// says the title, NVDA+Tab the control, NVDA+X repeats that, NVDA+Space
// does nothing (the window has no tree interceptor), NVDA+S changes the
// speech mode, to on-demand, where NVDA+T and NVDA+Tab still speak. Speech
// goes back to talk after. No key reaches the page and VoiceOver hears none
// of it; the window stays open, for the caller's next steps in it.
func checkNVDAWindowGlobals(t *testing.T, b *Browser, title string, focus []string) {
	t.Helper()
	if _, err := b.active.Evaluate(`() => {
		if (!window.windowKeys) {
			window.windowKeys = [];
			addEventListener('keydown', (e) => window.windowKeys.push(e.key), true);
		}
		window.windowKeys.splice(0);
	}`); err != nil {
		t.Fatal(err)
	}
	for _, s := range []struct {
		key  string
		want []string
	}{
		{"NVDA+t", []string{title}},
		{"NVDA+Tab", focus},
		{"NVDA+x", focus},
		{"NVDA+Space", nil},
		{"NVDA+s", []string{"Speech mode on-demand"}},
		{"NVDA+t", []string{title}},
		{"NVDA+Tab", focus},
	} {
		nvda, vo, _ := browseStep(t, b, press(s.key))
		if len(nvda)+len(s.want) > 0 && !reflect.DeepEqual(nvda, s.want) || len(vo) != 0 {
			t.Errorf("%s in %q: NVDA %q (VoiceOver %q), want %q", s.key, title, nvda, vo, s.want)
		}
	}
	for range len(preset.NVDASpeechModes()) {
		if NVDASpeechMode(b) == preset.NVDASpeechTalk {
			break
		}
		browseStep(t, b, press("NVDA+s"))
	}
	if NVDASpeechMode(b) != preset.NVDASpeechTalk {
		t.Errorf("NVDA+S didn't come back to talk: %q", NVDASpeechMode(b))
	}
	if v, err := b.active.Evaluate(`() => window.windowKeys.length`); err != nil || v != 0 {
		t.Errorf("keys in %q reached the page: %v (%v)", title, v, err)
	}
}
