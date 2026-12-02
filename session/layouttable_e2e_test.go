package session

import (
	"reflect"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// A table Chromium guesses is for layout (no headers, one row) is layout
// to NVDA by default: its cells are read as plain lines, T skips it and
// table navigation doesn't count it. With IncludeLayoutTables on, it is a
// table like any other.
func TestE2ELayoutTable(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/layout")
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse))
	if nvda, _, _ := browseStep(t, b, press("Control+Home")); !reflect.DeepEqual(nvda, []string{"Left"}) {
		t.Errorf("layout table: NVDA %q", nvda)
	}
	if nvda, _, _ := browseStep(t, b, press("Control+Alt+ArrowRight")); !reflect.DeepEqual(nvda, []string{"Not in a table cell"}) {
		t.Errorf("Control+Alt+ArrowRight in a layout table: NVDA %q", nvda)
	}
	if nvda, _, _ := browseStep(t, b, press("t")); !reflect.DeepEqual(nvda, []string{"table", "with 2 rows and 2 columns", "row 1", "column 1", "Name"}) {
		t.Errorf("t: NVDA %q, want the data table", nvda)
	}

	set := preset.NVDADefaults()
	set.IncludeLayoutTables = true
	SetNVDASettings(b, &set)
	if nvda, _, _ := browseStep(t, b, press("Control+Home")); !reflect.DeepEqual(nvda, []string{"out of table", "table", "with 1 row and 2 columns", "row 1", "column 1", "Left"}) { // out of the data table T found
		t.Errorf("layout tables on: NVDA %q", nvda)
	}
	if nvda, _, _ := browseStep(t, b, press("Control+Alt+ArrowRight")); !reflect.DeepEqual(nvda, []string{"column 2", "Right"}) {
		t.Errorf("Control+Alt+ArrowRight, layout tables on: NVDA %q", nvda)
	}
}
