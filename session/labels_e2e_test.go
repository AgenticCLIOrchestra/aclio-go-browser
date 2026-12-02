package session

import (
	"reflect"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
)

// By line, NVDA says a field's name only when the reader won't meet it as
// text (speech's alwaysReportName, set by NVDA's buffer): an aria-label, or
// an aria-labelledby target that is hidden, is said with the field; a
// visible <label> or <legend> is read once, as text. A check box or button
// whose name is its content reads it as its text, and a table without a
// visible caption reads its name as its summary.
func TestE2EBrowseLabels(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/labels")
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse))
	if nvda, _, _ := browseStep(t, b, press("Control+Home")); !reflect.DeepEqual(nvda, []string{"Query", "edit"}) {
		t.Errorf("visible <label>: NVDA %q", nvda)
	}
	for _, want := range [][]string{
		{"Search", "edit"},                             // aria-label
		{"Hidden by CSS", "Secret", "edit"},            // aria-labelledby a hidden element
		{"check box", "not checked", "Agree"},          // a visible <label> after it, read as text
		{"check box", "not checked", "Subscribe"},      // aria-label: its name is its text
		{"button", "Close"},                            // an icon button: the same
		{"grouping", "Ship"},                           // a <legend>, read as text
		{"Inside"},                                     // the grouping's text
		{"out of grouping", "Pay", "grouping", "Card"}, // aria-label on a group
		{"out of grouping", "table", "with 2 rows and 1 column", "Prices", "row 1", "column 1", "Item"},
	} {
		if nvda, _, _ := browseStep(t, b, press("ArrowDown")); !reflect.DeepEqual(nvda, want) {
			t.Errorf("ArrowDown: NVDA %q, want %q", nvda, want)
		}
	}
	// Quick navigation says the name, label or not.
	browseStep(t, b, press("Control+Home"))
	if nvda, _, _ := browseStep(t, b, press("x")); !reflect.DeepEqual(nvda, []string{"Agree", "check box", "not checked"}) {
		t.Errorf("x: NVDA %q", nvda)
	}
}
