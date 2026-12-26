package session

import (
	"reflect"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
)

// Control+A selects the whole document in browse mode (cursorManager's
// selectAll), NVDA saying the newly selected text, and again nothing, as
// nothing changed; Control+C copies it; moving drops it, after reading
// where the cursor went.
func TestE2ESelectAll(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/doc")
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"), press("ArrowDown"))
	all := "Welcome Read the terms first. bullet Apples bullet Pears Search Query Query Go"
	if nvda, _, _ := browseStep(t, b, press("Control+A")); !reflect.DeepEqual(nvda, []string{all + " selected"}) {
		t.Errorf("Control+A: NVDA %q", nvda)
	}
	if nvda, _, _ := browseStep(t, b, press("Control+A")); len(nvda) != 0 {
		t.Errorf("Control+A again: NVDA %q, want nothing", nvda)
	}
	if nvda, _, _ := browseStep(t, b, press("Control+C")); !reflect.DeepEqual(nvda, []string{"Copied to clipboard: " + all}) {
		t.Errorf("Control+C: NVDA %q", nvda)
	}
	if nvda, _, _ := browseStep(t, b, press("ArrowUp")); !reflect.DeepEqual(nvda, []string{"heading", "level 2", "Search", all + " unselected"}) {
		t.Errorf("ArrowUp: NVDA %q", nvda)
	}
	if nvda, _, _ := browseStep(t, b, press("Control+C")); !reflect.DeepEqual(nvda, []string{"No selection"}) {
		t.Errorf("Control+C after: NVDA %q", nvda)
	}
}

// From NVDA's maxSelectionReportingLength (512 characters) on, NVDA says
// how many characters were selected or unselected, not the text; NVDA's
// text has no line break between blocks (a <br>'s would count).
func TestE2ESelectAllLong(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/long")
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"))
	if nvda, _, _ := browseStep(t, b, press("Control+A")); !reflect.DeepEqual(nvda, []string{"539 characters selected"}) {
		t.Errorf("Control+A: NVDA %q", nvda)
	}
	if nvda, _, _ := browseStep(t, b, press("Control+Home")); !reflect.DeepEqual(nvda, []string{"This paragraph is fifty characters long, roughly.", "539 characters unselected"}) {
		t.Errorf("Control+Home: NVDA %q", nvda)
	}
}
