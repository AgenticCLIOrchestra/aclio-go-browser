package session

import (
	"reflect"
	"slices"
	"testing"
)

// voEntryPage has the containers of the issue's recorded cases 37, 43, 51,
// 52 and 53: a role="button" in a heading, a multi-select list box, a list
// box holding an option then two labelled groups of options, a button in
// two nested groups, and a menu of two groups.
const voEntryPage = `<!doctype html><title>Entry</title>
<button id="start">Start</button>
<div role="heading" aria-level="1">
  <div id="rename" tabindex="0" role="button" aria-label="Rename document Audit walkthrough document"><div>Audit walkthrough document</div></div>
</div>
<div role="listbox" aria-label="Legend: Customer age" aria-multiselectable="true">
  <div role="option" id="age" tabindex="0" aria-selected="true">1-3M</div>
  <div role="option" tabindex="-1" aria-selected="false">3-6M</div>
  <div role="option" tabindex="-1" aria-selected="false">6-12M</div>
  <div role="option" tabindex="-1" aria-selected="false">12M+</div>
</div>
<div role="listbox" aria-label="Select a date range">
  <div role="option" id="all" tabindex="0" aria-selected="true">All time</div>
  <div role="group" aria-labelledby="yh"><div role="presentation" id="yh">YEAR</div>
    <div role="option" id="ytd" tabindex="-1" aria-selected="false">This year to date (YTD)</div>
    <div role="option" id="year" tabindex="-1" aria-selected="false">This year</div>
    <div role="option" tabindex="-1" aria-selected="false">Last year</div></div>
  <div role="group" aria-labelledby="qh"><div role="presentation" id="qh">QUARTER</div>
    <div role="option" tabindex="-1" aria-selected="false">This quarter</div></div>
</div>
<div role="group" aria-label="Combo chart">
  <svg role="group" aria-label="Total Sales, series 1 of 1. Line with 2 data points." width="20" height="20">
    <circle id="point" role="button" tabindex="0" aria-label="Date - Year: 2021, Total Sales: $642." cx="10" cy="10" r="8"></circle>
  </svg>
</div>
<div role="menu" aria-label="Choose drill action">
  <div role="group" aria-label="DRILL DOWN"><div role="menuitem" id="quarter" tabindex="-1">Date - Quarter/Year</div></div>
  <div role="group" aria-label="EXPLAIN"><div role="menuitem" id="increase" tabindex="-1">Increase in 2022</div></div>
</div>`

// VoiceOver with Chrome doesn't say a heading or a list box as focus
// enters it, says only the innermost group entered, and says a group in a
// list box or menu after the item with its place among the parent's
// children, the item in it with no position and the menu unsaid; an
// option directly in a list box holding groups counts among its options
// and groups. The rows recorded with real VoiceOver on macOS 26.7.3 and
// 27.2.1 (hints apart; VoiceOver's punctuation level says "$" and "/").
func TestE2EVoiceOverContainersOnEntry(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, pageServer(t, voEntryPage), "/")
	for _, c := range []struct {
		sel, name string
		want      []string
		unsaid    []string
	}{
		{"#start", "start", []string{"Start", "button"}, nil},
		{"#rename", "case 43: a button in a heading", []string{"Rename document Audit walkthrough document", "button"}, []string{"heading"}},
		{"#age", "case 51: into a multi-select list box", []string{"1-3M", "selected", "1 of 4"}, []string{"list box", "Legend: Customer age"}},
		{"#all", "case 37: into a list box with groups", []string{"All time", "selected", "1 of 3"}, []string{"list box", "Select a date range"}},
		{"#ytd", "case 37: into its group YEAR", []string{"This year to date (YTD)", "YEAR", "group", "2 of 3"}, []string{"dimmed", "1 of 3"}},
		{"#year", "case 37: within the group", []string{"This year"}, []string{"2 of 3", "YEAR"}},
		{"#point", "case 52: into two nested groups", []string{"Date - Year: 2021, Total Sales: dollar sign 642.", "button", "Total Sales, series 1 of 1. Line with 2 data points.", "group"}, []string{"Combo chart"}},
		{"#quarter", "case 52: into a menu's group", []string{"Date - Quarter slash Year", "menu item", "DRILL DOWN", "group", "1 of 2"}, []string{"1 of 1", "menu", "Choose drill action"}},
		{"#increase", "case 52: to the menu's next group", []string{"Increase in 2022", "menu item", "EXPLAIN", "group", "2 of 2"}, []string{"1 of 1", "menu", "Choose drill action"}},
	} {
		if err := b.active.Focus(c.sel); err != nil {
			t.Fatal(err)
		}
		_, vo, _ := browseStep(t, b)
		if len(vo) < len(c.want) || !reflect.DeepEqual(vo[:len(c.want)], c.want) {
			t.Errorf("%s: VoiceOver %q, want it to start %q", c.name, vo, c.want)
		}
		for _, w := range c.unsaid {
			if slices.Contains(vo, w) {
				t.Errorf("%s: VoiceOver %q says %q", c.name, vo, w)
			}
		}
	}
}
