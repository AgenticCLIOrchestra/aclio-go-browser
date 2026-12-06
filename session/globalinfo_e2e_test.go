package session

import (
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
)

// NVDA's global information commands: the status line (none in Chrome),
// the time and date, the focused element's shortcut key, and the location
// of the text at the caret and review cursor; NVDA+B isn't simulated.
func TestE2EGlobalInfoCommands(t *testing.T) {
	e2e(t)
	saved := clock
	clock = func() time.Time { return time.Date(2026, 12, 2, 15, 4, 59, 0, time.Local) }
	t.Cleanup(func() { clock = saved })
	b := openAnnouncing(t, liveServer(t), "/doc")
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"))
	steps := []struct {
		key  string
		want []string
	}{
		{"NVDA+End", []string{"No status line found"}},
		{"NVDA+End", []string{"No status line found"}},
		{"NVDA+F12", []string{"3:04 PM"}},
		{"NVDA+F12", []string{"Wednesday, December 2, 2026"}},
		{"Shift+Numpad2", []string{"No shortcut key"}}, // nothing focused
	}
	for _, s := range steps {
		if nvda, _, _ := browseStep(t, b, press(s.key)); !reflect.DeepEqual(nvda, s.want) {
			t.Errorf("%s: NVDA %q, want %q", s.key, nvda, s.want)
		}
	}
	nvda, _, _ := browseStep(t, b, press("NVDA+NumpadDecimal"))
	if len(nvda) != 1 || !strings.HasPrefix(nvda[0], "Positioned at ") {
		t.Errorf("NVDA+NumpadDecimal: NVDA %q", nvda)
	}
	if got, _, _ := browseStep(t, b, press("NVDA+Shift+NumpadDecimal")); !reflect.DeepEqual(got, nvda) {
		t.Errorf("NVDA+Shift+NumpadDecimal: NVDA %q, want the review cursor's place, %q", got, nvda)
	}
	if nvda, _, results := browseStep(t, b, press("NVDA+b")); len(nvda) != 0 || len(results) != 1 || !strings.Contains(results[0], "not simulated") {
		t.Errorf("NVDA+B: NVDA %q, results %q", nvda, results)
	}
	// A key NVDA has no command for reaches the page without the NVDA key,
	// in browse mode too: with it, H is no character browse mode traps.
	b.active.Evaluate(`() => window.keys.splice(0)`)
	if nvda, _, results := browseStep(t, b, press("NVDA+h")); len(nvda) != 0 || len(results) != 1 || results[0] != nvdaUnbound {
		t.Errorf("NVDA+H: NVDA %q, results %q", nvda, results)
	}
	if v, err := b.active.Evaluate(`() => window.keys.join(",")`); err != nil || v != "h" {
		t.Errorf("NVDA+H: the page got %v (%v), want h", v, err)
	}
	// A focused element with aria-keyshortcuts.
	do(t, b, js(`document.getElementById('q').setAttribute('aria-keyshortcuts', 'Alt+Q')`))
	browseStep(t, b, nvdaMode(action.NVDAModeFocus))
	if err := b.active.Focus("#q"); err != nil {
		t.Fatal(err)
	}
	browseStep(t, b)
	if nvda, _, _ := browseStep(t, b, press("Shift+Numpad2")); !reflect.DeepEqual(nvda, []string{"Alt plus Q"}) {
		t.Errorf("Shift+Numpad2 on the field: NVDA %q", nvda)
	}
	if nvda, _, _ := browseStep(t, b, press("NVDA+NumpadDecimal")); len(nvda) != 1 || !strings.HasPrefix(nvda[0], "Positioned at ") {
		t.Errorf("NVDA+NumpadDecimal in focus mode: NVDA %q", nvda)
	}
}
