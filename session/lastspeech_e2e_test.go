package session

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
)

// NVDA+X repeats NVDA's last speech, its last utterance (a focus change's
// element, not the landmark it entered first); pressed again it shows it in a
// window. NVDA+Control+X copies it, its pieces joined by two spaces, or says
// "Nothing to copy".
func TestE2ELastSpeech(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/doc")
	browseStep(t, b)
	check := func(key string, want []string) {
		t.Helper()
		if nvda, _, _ := browseStep(t, b, press(key)); !reflect.DeepEqual(nvda, want) {
			t.Errorf("%s: NVDA %q, want %q", key, nvda, want)
		}
	}
	if nvda, _, res := browseStep(t, b, press("NVDA+x")); len(nvda) != 0 || len(res) != 1 || !strings.Contains(res[0], "nothing to repeat") {
		t.Errorf("nothing said yet: NVDA %q, results %q", nvda, res)
	}
	check("NVDA+Control+x", []string{"Nothing to copy"})

	browseStep(t, b, nvdaMode(action.NVDAModeBrowse))
	line := []string{"main landmark", "heading", "level 1", "Welcome"} // one utterance: the line
	check("Control+Home", line)
	check("NVDA+x", line)
	// In the agent's next turn, seconds later, past NVDA's
	// multiPressTimeout: a first press, said again.
	check("NVDA+x", line)
	// Pressed again in the same batch: the "Last spoken information"
	// window, read as it opens (its one line, the speech joined by two
	// spaces); Escape closes it.
	if nvda, _, res := browseStep(t, b, press("NVDA+x"), press("NVDA+x")); !reflect.DeepEqual(nvda, append(slices.Clone(line), "Last spoken information", "dialog", "Last spoken information", "main landmark  heading  level 1  Welcome")) || len(res) != 2 || !strings.Contains(res[1], "browseable message") {
		t.Errorf("second press: NVDA %q, results %q", nvda, res)
	}
	check("Escape", []string{"Doc", "document", "heading", "level 1", "Welcome"})
	// The last utterance is now the line read back in the page.
	check("NVDA+Control+x", []string{"Copied to clipboard: heading  level 1  Welcome"})
	check("NVDA+c", []string{"heading  level 1  Welcome"})

	// A focus change: its last utterance, the element.
	browseStep(t, b, nvdaMode(action.NVDAModeFocus))
	if err := b.active.Focus("#q"); err != nil {
		t.Fatal(err)
	}
	if nvda, _, _ := browseStep(t, b); len(nvda) < 2 || nvda[len(nvda)-1] != "blank" {
		t.Fatalf("focus: NVDA %q", nvda)
	}
	check("NVDA+x", []string{"Query", "edit", "blank"})
}
