package session

import (
	"reflect"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
)

// NVDA's buffer shows an interactive list box or a tree as its selected
// item only (gecko_ia2's renderSelectedItemOnly): the first selected, else
// the first; a read-only list box is a list container, its options its
// items.
func TestE2ESelectedItemOnly(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/lists")
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"))
	for _, want := range [][]string{
		{"Fruit", "list", "Banana", "Veg", "list", "Leek"}, // Banana selected; nothing selected in Veg: its first
		{"Files", "tree view", "bullet lib"},
		{"Fixed", "list", "with 2 items", "One"},
		{"Two"},
		{"out of list", "End"},
	} {
		if nvda, _, _ := browseStep(t, b, press("ArrowDown")); !reflect.DeepEqual(nvda, want) {
			t.Errorf("ArrowDown: NVDA %q, want %q", nvda, want)
		}
	}
}
