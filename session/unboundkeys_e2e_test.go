package session

import (
	"reflect"
	"strings"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
)

// An NVDA key NVDA binds no command to reaches the page without the NVDA
// key, as NVDA lets it through (inputCore's NoInputGestureAction, which
// keyboardHandler passes on, trapping only the NVDA modifier): NVDA+H types
// "h" in a field, echoed as typing is, and named first with speak command
// keys on. Browse mode's keys are unbound in focus mode, so they reach the
// page too (NVDA+V types "v", NVDA+F3 is F3), while in browse mode NVDA+V
// still toggles screen layout. A bound key NVDA's simulation doesn't perform
// (NVDA+Control+G, its settings dialog) still does nothing.
func TestE2EUnboundNVDAKeys(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/doc")
	browseStep(t, b, click("#q"))
	value := func() string {
		v, err := b.active.Evaluate(`() => document.getElementById('q').value`)
		if err != nil {
			t.Fatal(err)
		}
		return v.(string)
	}
	keys := func() string {
		v, err := b.active.Evaluate(`() => window.keys.splice(0).join(",")`)
		if err != nil {
			t.Fatal(err)
		}
		return v.(string)
	}
	keys()

	nvda, _, results := browseStep(t, b, press("NVDA+h"))
	if !reflect.DeepEqual(nvda, []string{"h"}) || value() != "h" || keys() != "h" {
		t.Errorf("NVDA+H in the field: NVDA %q, value %q", nvda, value())
	}
	if len(results) != 1 || !strings.Contains(results[0], "without the NVDA key, as h.") {
		t.Errorf("NVDA+H in the field: results %q", results)
	}
	if nvda, _, _ := browseStep(t, b, press("NVDA+v")); !reflect.DeepEqual(nvda, []string{"v"}) || value() != "hv" || keys() != "v" {
		t.Errorf("NVDA+V in focus mode: NVDA %q, value %q", nvda, value())
	}
	if browseStep(t, b, press("CapsLock+Shift+Space")); value() != "hv " || keys() != "Shift, " {
		t.Errorf("NVDA+Shift+Space in focus mode: value %q", value())
	}
	if browseStep(t, b, press("Insert+F3")); keys() != "F3" {
		t.Error("NVDA+F3 in focus mode didn't reach the page as F3")
	}

	// Speak command keys: the key is named, then its character echoed.
	browseStep(t, b, press("NVDA+4"))
	if nvda, _, _ := browseStep(t, b, press("NVDA+h")); !reflect.DeepEqual(nvda, []string{"insert plus h", "h"}) || value() != "hv h" {
		t.Errorf("NVDA+H with speak command keys: NVDA %q, value %q", nvda, value())
	}
	browseStep(t, b, press("NVDA+4"))
	keys()

	nvda, _, results = browseStep(t, b, press("NVDA+Control+G"))
	if len(nvda) != 0 || len(results) != 1 || results[0] != "NVDA command not simulated: nothing happened, and the key didn't reach the page." {
		t.Errorf("NVDA+Control+G: NVDA %q, results %q", nvda, results)
	}
	if k := keys(); k != "" || value() != "hv h" {
		t.Errorf("NVDA+Control+G reached the page: keys %q, value %q", k, value())
	}

	// Browse mode: NVDA+V is its command; NVDA+H is bound nowhere.
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse))
	keys()
	if nvda, _, _ := browseStep(t, b, press("NVDA+v")); !reflect.DeepEqual(nvda, []string{"Use screen layout off"}) || keys() != "" {
		t.Errorf("NVDA+V in browse mode: NVDA %q", nvda)
	}
	if browseStep(t, b, press("NVDA+h")); keys() != "h" {
		t.Error("NVDA+H in browse mode didn't reach the page as h")
	}
}
