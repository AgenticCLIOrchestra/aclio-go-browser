package session

import (
	"reflect"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
)

// A button or link whose only text is an icon font's glyph (a private use
// character, not useful content to NVDA's buffer) reads its name as its
// text; one with real text keeps the text, its aria-label said only by
// quick navigation and focus.
func TestE2EIconFontNames(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/icons")
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse))
	if nvda, _, _ := browseStep(t, b, press("Control+Home")); !reflect.DeepEqual(nvda, []string{"button", "Close"}) {
		t.Errorf("icon button: NVDA %q", nvda)
	}
	for _, want := range [][]string{
		{"link", "Home"},
		{"link", "X"},
	} {
		if nvda, _, _ := browseStep(t, b, press("ArrowDown")); !reflect.DeepEqual(nvda, want) {
			t.Errorf("ArrowDown: NVDA %q, want %q", nvda, want)
		}
	}
	if nvda, _, _ := browseStep(t, b, press("Shift+k")); !reflect.DeepEqual(nvda, []string{"Home", "link"}) {
		t.Errorf("Shift+k: NVDA %q", nvda)
	}
	browseStep(t, b, press("k"))
	if nvda, _, _ := browseStep(t, b, press("Shift+k"), press("k")); !reflect.DeepEqual(nvda, []string{"Home", "link", "X", "Close dialog", "link"}) {
		t.Errorf("k: NVDA %q", nvda)
	}
}
