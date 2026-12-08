package session

import (
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
)

// A row or column header's aria-sort is a state to NVDA: "sorted
// ascending", "sorted descending", "sorted" for any other value, nothing
// for "none"; read with the header in browse mode and on focus. VoiceOver
// says "sort up" after a focused ascending header's role.
func TestE2ESortedHeaders(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/sorted")
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse))
	if nvda, _, _ := browseStep(t, b, press("Control+Home")); !reflect.DeepEqual(nvda, []string{"table", "with 2 rows and 4 columns", "row 1", "column 1", "sorted ascending", "Name"}) {
		t.Errorf("ascending: NVDA %q", nvda)
	}
	for _, want := range [][]string{
		{"column 2", "sorted descending", "Score"},
		{"column 3", "sorted", "Team"},
		{"column 4", "Notes"},
		{"row 2", "Name", "column 1", "Ann"}, // a data cell has no sort state
	} {
		if nvda, _, _ := browseStep(t, b, press("ArrowDown")); !reflect.DeepEqual(nvda, want) {
			t.Errorf("ArrowDown: NVDA %q, want %q", nvda, want)
		}
	}
	browseStep(t, b, nvdaMode(action.NVDAModeFocus))
	if err := b.active.Focus("[role=columnheader]"); err != nil {
		t.Fatal(err)
	}
	// In another table than the cell browse mode spoke last: its row and
	// column both, after its states.
	// VoiceOver says "sort up" after the header's role.
	nvda, vo, _ := browseStep(t, b)
	if !reflect.DeepEqual(nvda, []string{"table", "Date", "column header", "sorted ascending", "row 1", "column 1"}) {
		t.Errorf("focus: NVDA %q", nvda)
	}
	if len(vo) < 4 || vo[len(vo)-1] != onIn("column header", "table") || !reflect.DeepEqual(vo[len(vo)-4:len(vo)-1], []string{"Date", "column header", "sort up"}) || slices.Contains(vo, "sorted ascending") {
		t.Errorf("focus: VoiceOver %q, want it to end \"Date\", \"column header\", \"sort up\"", vo)
	}
	// Still focused, its sort set to "none": NVDA says "not sorted"
	// (_processNegativeStates), VoiceOver nothing (a sort change isn't
	// spoken).
	TakeAnnouncements(b)
	do(t, b, js(`document.querySelector('[role=columnheader]').setAttribute('aria-sort', 'none')`))
	if vo, nvda := heardBoth(t, b, "", 500*time.Millisecond); len(vo) != 0 || !reflect.DeepEqual(nvda, []string{"not sorted"}) {
		t.Errorf("sort none: VoiceOver %q, NVDA %q, want only NVDA's \"not sorted\"", vo, nvda)
	}
}
