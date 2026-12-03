package session

import (
	"reflect"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
)

// An application or dialog is outside the page's browse mode document, as
// NVDA's Chrome buffer has it: by line the page reads it as a marker, its
// name its text ("application", "Editor"), not its contents. Focus in the
// application has no browse mode document: keys reach the page, silently
// in focus mode, until NVDA+Space makes the application one of its own.
// A dialog is a document of its own: focus entering it says the dialog,
// and browse mode then reads only inside it.
func TestE2EEmbeddedApps(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/app")
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse))
	if nvda, _, _ := browseStep(t, b, press("Control+Home")); !reflect.DeepEqual(nvda, []string{"Before"}) {
		t.Errorf("top: NVDA %q", nvda)
	}
	steps := []struct {
		key  string
		want []string
		mode action.NVDAMode
	}{
		{"ArrowDown", []string{"application", "Editor"}, action.NVDAModeBrowse},
		{"ArrowDown", []string{"dialog", "Settings"}, action.NVDAModeBrowse},
		{"ArrowDown", []string{"After"}, action.NVDAModeBrowse},
		{"Shift+o", []string{"Settings", "dialog"}, action.NVDAModeBrowse}, // quick navigation: name first
		{"Control+Home", []string{"Before"}, action.NVDAModeBrowse},
		// Into the application: focus mode, no sound; a letter reaches the page.
		{"Tab", []string{"Editor", "application", "Bold", "button"}, action.NVDAModeFocus},
		{"h", nil, action.NVDAModeFocus},
		// NVDA+Space: the application becomes a browse mode document.
		{"NVDA+Space", []string{"(sound: browse mode)"}, action.NVDAModeBrowse},
		{"ArrowDown", []string{"button", "Bold"}, action.NVDAModeBrowse}, // only the application's contents
		// Into the dialog: its own document, the dialog said first.
		{"Tab", []string{"Settings", "dialog", "OK", "button"}, action.NVDAModeBrowse},
		{"Control+Home", []string{"button", "OK"}, action.NVDAModeBrowse},
		{"ArrowDown", []string{"button", "OK"}, action.NVDAModeBrowse},
	}
	for _, s := range steps {
		nvda, _, _ := browseStep(t, b, press(s.key))
		if len(nvda)+len(s.want) > 0 && !reflect.DeepEqual(nvda, s.want) {
			t.Errorf("%s: NVDA %q, want %q", s.key, nvda, s.want)
		}
		if got := NVDAMode(b); got != s.mode {
			t.Errorf("%s: mode %q, want %q", s.key, got, s.mode)
		}
	}
	// Back in the page's document, its cursor is where it was.
	browseStep(t, b, press("NVDA+Control+Space"))
	if nvda, _, _ := browseStep(t, b, press("ArrowDown")); !reflect.DeepEqual(nvda, []string{"application", "Editor"}) {
		t.Errorf("ArrowDown back in the page: NVDA %q", nvda)
	}
}
