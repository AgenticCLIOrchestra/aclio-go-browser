package session

import (
	"reflect"
	"strings"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
)

// NVDA's magnifier, braille, touch support and reload plugins keys on a
// page, in browse and focus mode: NVDA's own messages, not "not simulated";
// the magnified view pans within the screen, saying the edge only when it
// can't move; the keys of windows the simulation doesn't have say so, each.
// VoiceOver hears none of it, and no key reaches the page.
func TestE2ENVDAMagnifierAndBrailleKeys(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/doc")
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"))
	b.active.Evaluate(`() => window.keys.splice(0)`)
	expect := func(key string, want ...string) string {
		t.Helper()
		nvda, vo, results := browseStep(t, b, press(key))
		if len(vo) != 0 {
			t.Errorf("%s: VoiceOver heard %q", key, vo)
		}
		if len(results) != 1 || strings.Contains(results[0], "not simulated") {
			t.Errorf("%s: results %q", key, results)
		}
		if !reflect.DeepEqual(nvda, want) && !(len(nvda) == 0 && len(want) == 0) {
			t.Errorf("%s: NVDA %q, want %q", key, nvda, want)
		}
		if len(results) == 0 {
			return ""
		}
		return results[0]
	}

	// The magnifier, off: each key says it can't.
	expect("NVDA+Alt+ArrowLeft", "Cannot pan left when Magnifier is not active.")
	expect("NVDA+Shift+Alt+ArrowDown", "Cannot pan to bottom edge when Magnifier is not active.")
	expect("NVDA+Shift+-", "Cannot zoom out when Magnifier is not active.")
	expect("NVDA+Shift+i", "Cannot cycle color filters when Magnifier is not active.")
	expect("NVDA+Shift+l", "Cannot show screen overview when Magnifier is not active.")
	// On, zooming and cycling its color filter.
	expect("NVDA+Shift+w", "Magnifier enabled")
	expect("NVDA+Shift+=", "2.5x")
	expect("NVDA+Shift+-", "2.0x")
	expect("NVDA+Shift+i", "Color filter Grayscale")
	expect("NVDA+Shift+i", "Color filter Inverted")
	expect("NVDA+Shift+i", "Color filter Normal")
	// Panning: silent while it moves. The cursor is on the first line, at
	// the screen's left, so the view starts at its left edge.
	expect("NVDA+Alt+ArrowLeft", "left edge")
	expect("NVDA+Alt+ArrowRight")
	expect("NVDA+Alt+ArrowLeft")
	expect("NVDA+Alt+ArrowLeft", "left edge")
	expect("NVDA+Shift+Alt+ArrowRight")
	expect("NVDA+Shift+Alt+ArrowRight", "right edge")
	expect("NVDA+Alt+ArrowRight", "right edge")
	expect("NVDA+Shift+Alt+ArrowDown")
	expect("NVDA+Alt+ArrowDown", "bottom edge")
	expect("NVDA+Shift+Alt+ArrowUp")
	expect("NVDA+Shift+Alt+ArrowUp", "top edge")

	// Braille.
	expect("NVDA+Control+t", "Braille tethered to focus")
	expect("NVDA+Control+t", "Braille tethered to review")
	expect("NVDA+Control+t", "Braille tethered automatically")
	expect("NVDA+Alt+l", "Scroll rate 50")
	expect("NVDA+Alt+j", "Scroll rate 47")
	expect("NVDA+Alt+k", "Automatic scrolling enabled")
	expect("NVDA+Alt+k", "Automatic scrolling disabled")
	expect("NVDA+Alt+t", "Braille mode display speech output")
	expect("NVDA+Control+t", "Action unavailable while the braille mode is set to speech output")
	expect("NVDA+Alt+t", "Braille mode follow cursors")
	// Touch support and plugins.
	expect("NVDA+Control+Alt+t", "Touch interaction not supported")
	expect("NVDA+Control+F3", "Plugins reloaded")

	// In focus mode as in browse mode.
	browseStep(t, b, nvdaMode(action.NVDAModeFocus))
	expect("NVDA+Shift+w", "Magnifier disabled")
	expect("NVDA+Shift+=", "Magnifier enabled")
	expect("NVDA+Shift+=", "2.5x")
	expect("NVDA+Control+t", "Braille tethered to focus")

	// The keys of windows the simulation doesn't have: "not simulated",
	// naming the key.
	for _, k := range []string{"NVDA+Control+Z", "NVDA+Alt+R", "NVDA+Alt+Tab", "NVDA+Control+A"} {
		nvda, vo, results := browseStep(t, b, press(k))
		if len(nvda) != 0 || len(vo) != 0 || len(results) != 1 || !strings.HasPrefix(results[0], "NVDA command not simulated: "+k+" ") {
			t.Errorf("%s: NVDA %q, VoiceOver %q, results %q", k, nvda, vo, results)
		}
	}
	// The screen overview, last: "Back to normal view" comes about 3
	// seconds on, with whatever comes then.
	expect("NVDA+Shift+l", "Showing entire screen")
	expect("NVDA+Shift+l", "The screen overview is already active")
	if v, err := b.active.Evaluate(`() => window.keys.join(",")`); err != nil || v != "" {
		t.Errorf("the page got %v (%v), want no key", v, err)
	}
}
