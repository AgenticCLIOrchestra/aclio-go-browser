package session

import (
	"reflect"
	"testing"
)

// The alerts NVDA reports from a batch: at the outermost nodes inserted,
// then at those revealed, each once; hidden, focused-in and empty ones left
// out; with their parts.
func TestNVDALiveAlerts(t *testing.T) {
	str := func(s string) *string { return &s }
	tb := newTestBatch()
	body := addEl(tb, 0, "BODY", "block")
	// Inserted: a section with an alert in it, and a button inside the
	// section (inserted with it, not on its own).
	section := addEl(tb, body, "SECTION", "block")
	alert := addEl(tb, section, "DIV", "block", "role", "alert")
	p := addEl(tb, alert, "P", "block")
	addText(tb, p, " Saved ")
	undo := addEl(tb, alert, "BUTTON", "inline-block")
	setNode(tb, undo, func(n *liveNode) { n.Focusable = true })
	h := addEl(tb, alert, "H2", "block")
	addText(tb, h, "Done")
	addText(tb, addEl(tb, alert, "SCRIPT", "none"), "x")
	addEl(tb, alert, "UL", "none") // hidden
	// Revealed: an element given the role, and one shown.
	given := addEl(tb, body, "DIV", "block", "role", "alert")
	addText(tb, given, "Now")
	shownAlert := addEl(tb, body, "DIV", "block", "role", "alert")
	addText(tb, shownAlert, "Shown")
	// Inserted but left out: empty, hidden, focus in it.
	empty := addEl(tb, body, "DIV", "block", "role", "alert")
	addText(tb, empty, "  ")
	hidden := addEl(tb, body, "DIV", "none", "role", "alert")
	addText(tb, hidden, "no")
	focusIn := addEl(tb, body, "DIV", "block", "role", "alert")
	field := addEl(tb, focusIn, "INPUT", "inline-block")
	tb.b.Focus = field
	tb.b.Added = []int{section, undo, empty, hidden, focusIn, section}
	tb.b.Records = []liveRecord{
		{Type: "childList", Target: body, Added: []int{section, empty, hidden, focusIn}},
		{Type: "attributes", Target: given, Attr: "role", Old: str("status")},
		{Type: "attributes", Target: shownAlert, Attr: "hidden", Old: str("")},
		{Type: "attributes", Target: alert, Attr: "aria-hidden", Old: str("false")}, // not a reveal
	}
	want := []nvdaAlert{
		{id: alert, parts: []nvdaAlertPart{{kind: 't', text: "Saved"}, {kind: 'f', id: undo}, {kind: 's', id: h}}},
		{id: given},
		{id: shownAlert},
	}
	if got := nvdaLiveAlerts(tb.b); !reflect.DeepEqual(got, want) {
		t.Errorf("alerts\n%+v\nwant\n%+v", got, want)
	}
}

func TestLiveRevealed(t *testing.T) {
	str := func(s string) *string { return &s }
	tb := newTestBatch()
	alert := addEl(tb, 0, "DIV", "block", "role", "Alert status")
	plain := addEl(tb, 0, "DIV", "block", "aria-hidden", "false")
	stillHidden := addEl(tb, 0, "DIV", "block", "hidden", "")
	for _, c := range []struct {
		name string
		r    liveRecord
		want bool
	}{
		{"given the role", liveRecord{Type: "attributes", Target: alert, Attr: "role", Old: nil}, true},
		{"was an alert already", liveRecord{Type: "attributes", Target: alert, Attr: "role", Old: str(" ALERT ")}, false},
		{"aria-hidden taken away", liveRecord{Type: "attributes", Target: plain, Attr: "aria-hidden", Old: str("TRUE")}, true},
		{"aria-hidden wasn't true", liveRecord{Type: "attributes", Target: plain, Attr: "aria-hidden", Old: str("false")}, false},
		{"hidden taken away", liveRecord{Type: "attributes", Target: plain, Attr: "hidden", Old: str("")}, true},
		{"hidden added", liveRecord{Type: "attributes", Target: stillHidden, Attr: "hidden", Old: nil}, false},
		{"hidden changed", liveRecord{Type: "attributes", Target: stillHidden, Attr: "hidden", Old: str("")}, false},
	} {
		if got := liveRevealed(tb.b, c.r); got != c.want {
			t.Errorf("%s: %v, want %v", c.name, got, c.want)
		}
	}
}
