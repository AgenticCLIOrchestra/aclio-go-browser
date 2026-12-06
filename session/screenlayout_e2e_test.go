package session

import (
	"reflect"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
)

// NVDA+V turns screen layout off ("Use screen layout off"): a new line
// starts at each link, button or field, so "Read the terms first." reads
// in two lines; on again, they rejoin. NVDA+F5 says "Refreshed" and reads
// the top line, the cursor there. Both are browse mode's.
func TestE2EScreenLayoutAndRefresh(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/doc")
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"))
	if nvda, _, _ := browseStep(t, b, press("NVDA+v")); !reflect.DeepEqual(nvda, []string{"Use screen layout off"}) {
		t.Errorf("NVDA+V: NVDA %q", nvda)
	}
	browseStep(t, b, press("Control+Home"))
	for _, want := range [][]string{
		{"Read the"},
		{"same page", "link", "terms", "first."},
	} {
		if nvda, _, _ := browseStep(t, b, press("ArrowDown")); !reflect.DeepEqual(nvda, want) {
			t.Errorf("ArrowDown, screen layout off: NVDA %q, want %q", nvda, want)
		}
	}
	if got := NVDASettings(b).UseScreenLayout; got {
		t.Error("UseScreenLayout still on")
	}
	if nvda, _, _ := browseStep(t, b, press("NVDA+v")); !reflect.DeepEqual(nvda, []string{"Use screen layout on"}) {
		t.Errorf("NVDA+V again: NVDA %q", nvda)
	}
	browseStep(t, b, press("Control+Home"))
	if nvda, _, _ := browseStep(t, b, press("ArrowDown")); !reflect.DeepEqual(nvda, []string{"Read the", "same page", "link", "terms", "first."}) {
		t.Errorf("ArrowDown, screen layout on: NVDA %q", nvda)
	}

	browseStep(t, b, press("ArrowDown"))
	if nvda, _, _ := browseStep(t, b, press("NVDA+F5")); !reflect.DeepEqual(nvda, []string{"Refreshed", "main landmark", "heading", "level 1", "Welcome"}) {
		t.Errorf("NVDA+F5: NVDA %q", nvda)
	}
	if nvda, _, _ := browseStep(t, b, press("ArrowDown")); !reflect.DeepEqual(nvda, []string{"Read the", "same page", "link", "terms", "first."}) {
		t.Errorf("ArrowDown after NVDA+F5: NVDA %q", nvda)
	}

	// In focus mode NVDA has no command for it: the page gets V.
	browseStep(t, b, nvdaMode(action.NVDAModeFocus))
	b.active.Evaluate(`() => window.keys.splice(0)`)
	if nvda, _, results := browseStep(t, b, press("NVDA+v")); len(nvda) != 0 || len(results) != 1 || results[0] != nvdaUnbound {
		t.Errorf("NVDA+V in focus mode: NVDA %q, results %q", nvda, results)
	}
	if v, err := b.active.Evaluate(`() => window.keys.join(",")`); err != nil || v != "v" {
		t.Errorf("NVDA+V in focus mode: the page got %v (%v), want v", v, err)
	}
}
