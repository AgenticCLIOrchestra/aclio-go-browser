package session

import (
	"reflect"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
)

// NVDA+Alt+Home / NVDA+Alt+End move the review cursor to the selection's
// first / last character and say it, the review cursor then reading from
// there; with nothing selected, "No selection". In focus mode, the focused
// field's selection.
func TestE2EReviewToSelection(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/doc")
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"), press("ArrowDown")) // "Read the terms first."
	if nvda, _, _ := browseStep(t, b, press("NVDA+Alt+Home")); !reflect.DeepEqual(nvda, []string{"No selection"}) {
		t.Errorf("nothing selected: NVDA %q", nvda)
	}
	browseStep(t, b, press("Shift+Control+ArrowRight"), press("Shift+Control+ArrowRight")) // "Read the "
	if nvda, _, _ := browseStep(t, b, press("NVDA+Alt+Home")); !reflect.DeepEqual(nvda, []string{"(higher pitch)", "R"}) {
		t.Errorf("NVDA+Alt+Home: NVDA %q", nvda)
	}
	if nvda, _, _ := browseStep(t, b, press("Numpad3")); !reflect.DeepEqual(nvda, []string{"e"}) {
		t.Errorf("Numpad3 from there: NVDA %q", nvda)
	}
	if nvda, _, _ := browseStep(t, b, press("NVDA+Alt+End")); !reflect.DeepEqual(nvda, []string{"space"}) {
		t.Errorf("NVDA+Alt+End: NVDA %q", nvda)
	}
	if nvda, _, _ := browseStep(t, b, press("Numpad1")); !reflect.DeepEqual(nvda, []string{"e"}) {
		t.Errorf("Numpad1 from there: NVDA %q", nvda)
	}

	// Focus mode: the field's selection.
	browseStep(t, b, nvdaMode(action.NVDAModeFocus))
	do(t, b, js(`const q = document.getElementById('q'); q.value = 'cats and dogs'; q.focus(); q.setSelectionRange(5, 8)`))
	browseStep(t, b)
	if nvda, _, _ := browseStep(t, b, press("NVDA+Alt+Home")); !reflect.DeepEqual(nvda, []string{"a"}) {
		t.Errorf("field, NVDA+Alt+Home: NVDA %q", nvda)
	}
	if nvda, _, _ := browseStep(t, b, press("NVDA+Alt+End")); !reflect.DeepEqual(nvda, []string{"d"}) {
		t.Errorf("field, NVDA+Alt+End: NVDA %q", nvda)
	}
	// The page collapsing it: NVDA hears that (its auto select detection).
	if nvda, _, _ := browseStep(t, b, js(`document.getElementById('q').setSelectionRange(2, 2)`)); !reflect.DeepEqual(nvda, []string{"and unselected"}) {
		t.Errorf("field, collapsed by the page: NVDA %q", nvda)
	}
	if nvda, _, _ := browseStep(t, b, press("NVDA+Alt+End")); !reflect.DeepEqual(nvda, []string{"No selection"}) {
		t.Errorf("field, collapsed: NVDA %q", nvda)
	}
}
