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
		// The summary is a text line of its own at the table's start
		// (gecko_ia2.cpp), before the first row.
		{"out of grouping", "table", "with 2 rows and 1 column", "Prices"},
		{"row 1", "column 1", "Item"},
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

// A tab panel is a property page, layout to NVDA's buffer named or not
// (getPresentationCategory): by line it says nothing, entering or leaving.
// Focus (Tab) or quick navigation into a named one says its name and role
// (getControlFieldSpeech's special case for groupings and tab pages); an
// unnamed one says nothing then too.
func TestE2EBrowseTabPanel(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/tabpanels")
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse))
	browseStep(t, b, press("Control+Home"))
	for _, want := range [][]string{
		{"Details content."}, // into the named panel
		{"Plain content."},   // into the unnamed one, out of the named one
		{"End"},
	} {
		if nvda, _, _ := browseStep(t, b, press("ArrowDown")); !reflect.DeepEqual(nvda, want) {
			t.Errorf("ArrowDown: NVDA %q, want %q", nvda, want)
		}
	}
	// From the selected tab (clicked: focus mode), its focusable panel, then
	// the unnamed one.
	browseStep(t, b, click("#t1"))
	for _, c := range []struct {
		key  string
		want []string
	}{
		{"Tab", []string{"Details", "property page", "Details content.", "(sound: browse mode)"}},
		{"Tab", []string{"Plain content."}},
	} {
		if nvda, _, _ := browseStep(t, b, press(c.key)); !reflect.DeepEqual(nvda, c.want) {
			t.Errorf("%s: NVDA %q, want %q", c.key, nvda, c.want)
		}
	}
}
