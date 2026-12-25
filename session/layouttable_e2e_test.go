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

	// documentBase's toggleIncludeLayoutTables, which NVDA ships with no
	// key, bound in Gestures: in browse mode it flips the setting, saying
	// "layout tables off" / "layout tables on" (input help giving its
	// description); in focus mode it doesn't run (no
	// ignoreTreeInterceptorPassThrough), NVDA+Shift+L doing what it does by
	// default. VoiceOver hears nothing of it.
	set = preset.NVDADefaults()
	set.Gestures = map[string]string{"kb:nvda+shift+l": "toggleIncludeLayoutTables"}
	SetNVDASettings(b, &set)
	if nvda, vo, _ := browseStep(t, b, press("NVDA+Shift+l")); !reflect.DeepEqual(nvda, []string{"layout tables on"}) || len(vo) != 0 || !NVDASettings(b).IncludeLayoutTables {
		t.Errorf("toggleIncludeLayoutTables: NVDA %q (VoiceOver %q), layout tables %v", nvda, vo, NVDASettings(b).IncludeLayoutTables)
	}
	browseStep(t, b, press("Control+End"))
	if nvda, _, _ := browseStep(t, b, press("Control+Home")); !reflect.DeepEqual(nvda, []string{"table", "with 1 row and 2 columns", "row 1", "column 1", "Left"}) {
		t.Errorf("toggled on: NVDA %q", nvda)
	}
	if nvda, _, _ := browseStep(t, b, press("NVDA+Shift+l")); !reflect.DeepEqual(nvda, []string{"layout tables off"}) || NVDASettings(b).IncludeLayoutTables {
		t.Errorf("toggleIncludeLayoutTables again: NVDA %q, layout tables %v", nvda, NVDASettings(b).IncludeLayoutTables)
	}
	if nvda, _, _ := browseStep(t, b, press("Control+Alt+ArrowRight")); !reflect.DeepEqual(nvda, []string{"Not in a table cell"}) {
		t.Errorf("toggled off, Control+Alt+ArrowRight: NVDA %q", nvda)
	}
	browseStep(t, b, press("NVDA+1"))
	if nvda, _, _ := browseStep(t, b, press("NVDA+Shift+l")); !reflect.DeepEqual(nvda, []string{"NVDA plus shift plus l", "Toggles on and off the inclusion of layout tables in browse mode"}) {
		t.Errorf("input help: NVDA %q", nvda)
	}
	browseStep(t, b, press("NVDA+1"))
	browseStep(t, b, nvdaMode(action.NVDAModeFocus))
	browseStep(t, b, press("NVDA+Shift+l"))
	if NVDASettings(b).IncludeLayoutTables {
		t.Error("toggleIncludeLayoutTables ran in focus mode")
	}
}
