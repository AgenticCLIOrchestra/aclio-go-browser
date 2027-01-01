package session

import (
	"reflect"
	"slices"
	"testing"
)

// With Grouping behavior Standard, VO-Right / VO-Left stop on each
// landmark's end after its last item: a navigation named or not, a named
// region, a complementary inside an unnamed section (no landmark, no end),
// nested ends innermost first. Another Grouping behavior has no ends.
func TestVoWalkStops(t *testing.T) {
	tr := voTreeOf([]cdpAXNode{
		voAXNode("1", "RootWebArea", true, "Page", "2", "20"),
		voAXNode("2", "main", false, "", "3", "4", "6", "8", "10"),
		voAXNode("3", "heading", false, "Case"),
		voAXNode("4", "navigation", false, "Primary", "5"),
		voAXNode("5", "button", false, "Go"),
		voAXNode("6", "navigation", false, "", "7"),
		voAXNode("7", "button", false, "Back"),
		voAXNode("8", "region", false, "", "9"),
		voAXNode("9", "complementary", false, "Related", "9b"),
		voAXNode("9b", "button", false, "More"),
		voAXNode("10", "region", false, "Filters", "11"),
		voAXNode("11", "button", false, "Apply"),
		voAXNode("20", "button", false, "End"),
	})
	id := func(s string) int { return tr.byID[s] }
	all := voFlat(tr, tr.root, nil)
	item := func(s string) voWalkStop { return voWalkStop{n: id(s)} }
	end := func(s string) voWalkStop { return voWalkStop{n: id(s), end: true} }
	want := []voWalkStop{
		item("2"), item("3"),
		item("4"), item("5"), end("4"),
		item("6"), item("7"), end("6"),
		item("8"), item("9"), item("9b"), end("9"),
		item("10"), item("11"), end("10"), end("2"),
		item("20"),
	}
	if got := voWalkStops(tr, all); !reflect.DeepEqual(got, want) {
		t.Errorf("Standard: stops %v, want %v", got, want)
	}
	tr.flatGroups = true
	var flat []voWalkStop
	for _, n := range all {
		flat = append(flat, voWalkStop{n: n})
	}
	if got := voWalkStops(tr, all); !reflect.DeepEqual(got, flat) {
		t.Errorf("groups not Standard: stops %v, want the items alone %v", got, flat)
	}
}

// With Grouping behavior Standard in DOM order, VO-Right / VO-Left stop on
// the end of each list of more than one item and each <dl>: a list of two
// links, a list nested in its last item (inner end first), a list ending
// with a navigation (the list's end, then the navigation's), a <dl>. A
// one-item list has no end, a table an end of its own (TestVoWalkStopsTables);
// navigating by grouping items and another Grouping behavior none either.
func TestVoWalkStopsLists(t *testing.T) {
	tr := voTreeOf([]cdpAXNode{
		voAXNode("1", "RootWebArea", true, "Page", "2", "8", "20", "30", "40", "50", "60"),
		voAXNode("2", "list", false, "", "3", "5"),
		voAXNode("3", "listitem", false, "", "4"),
		voAXNode("4", "link", false, "One"),
		voAXNode("5", "listitem", false, "", "6"),
		voAXNode("6", "link", false, "Two"),
		voAXNode("8", "list", false, "", "9", "10"),
		voAXNode("9", "listitem", false, "", "9t"),
		voAXNode("9t", "StaticText", true, "Outer"),
		voAXNode("10", "listitem", false, "", "10t", "11"),
		voAXNode("10t", "StaticText", true, "Last"),
		voAXNode("11", "list", false, "", "12", "13"),
		voAXNode("12", "listitem", false, "", "12t"),
		voAXNode("12t", "StaticText", true, "Inner one"),
		voAXNode("13", "listitem", false, "", "13t"),
		voAXNode("13t", "StaticText", true, "Inner two"),
		voAXNode("20", "navigation", false, "", "21"),
		voAXNode("21", "list", false, "", "22", "23"),
		voAXNode("22", "listitem", false, "", "22l"),
		voAXNode("22l", "link", false, "Home"),
		voAXNode("23", "listitem", false, "", "23l"),
		voAXNode("23l", "link", false, "About"),
		voAXNode("30", "DescriptionList", true, "", "31", "32"),
		voAXNode("31", "term", false, "", "31t"),
		voAXNode("31t", "StaticText", true, "Term"),
		voAXNode("32", "definition", false, "", "32t"),
		voAXNode("32t", "StaticText", true, "Definition"),
		voAXNode("40", "list", false, "", "41"),
		voAXNode("41", "listitem", false, "", "41l"),
		voAXNode("41l", "link", false, "Only"),
		voAXNode("50", "table", false, "", "51"),
		voAXNode("51", "row", false, "", "52"),
		voAXNode("52", "cell", false, "", "52t"),
		voAXNode("52t", "StaticText", true, "Cell"),
		voAXNode("60", "paragraph", false, "", "60t"),
		voAXNode("60t", "StaticText", true, "After"),
	})
	all := voFlat(tr, tr.root, nil)
	got := voWalkStops(tr, all)
	// Each end with the last item stop before it, innermost first.
	type end struct{ after, group string }
	var gotEnds []end
	for i, s := range got {
		if !s.end {
			continue
		}
		j := i - 1
		for j >= 0 && got[j].end {
			j--
		}
		gotEnds = append(gotEnds, end{tr.nodes[got[j].n].id, tr.nodes[s.n].id})
	}
	last := func(group string) string {
		var l string
		for _, n := range all {
			if voUnder(tr, n, tr.byID[group]) {
				l = tr.nodes[n].id
			}
		}
		return l
	}
	wantEnds := []end{
		{last("2"), "2"},
		{last("11"), "11"}, {last("11"), "8"},
		{last("21"), "21"}, {last("21"), "20"},
		{last("30"), "30"},
		{last("50"), "50"},
	}
	if !reflect.DeepEqual(gotEnds, wantEnds) {
		t.Errorf("Standard: list ends %v, want %v (stops %v)", gotEnds, wantEnds, got)
	}
	// The end follows the list's last item straight away, the next item
	// after it.
	at := slices.Index(got, voWalkStop{n: tr.byID["2"], end: true})
	if at < 1 || got[at-1].n != tr.byID[last("2")] || got[at+1].n != tr.byID["8"] {
		t.Errorf("Standard: the first list's end at %d of %v", at, got)
	}
	tr.grouping = true
	for _, s := range voWalkStops(tr, all) {
		if s.end && !voLandmarkNode(tr, s.n) {
			t.Errorf("grouping items: a list end stop on %q", tr.nodes[s.n].id)
		}
	}
	tr.grouping, tr.flatGroups = false, true
	for _, s := range voWalkStops(tr, all) {
		if s.end {
			t.Errorf("groups not Standard: an end stop on %q", tr.nodes[s.n].id)
		}
	}
}

// With Grouping behavior Standard in DOM order, VO-Right / VO-Left stop on
// the end of each table walked cell by cell, after its last cell: a table,
// a table ending the last item of a list (the table's end, then the
// list's), a grid ending a <main> (the grid's end, then the landmark's), a
// treegrid. Chromium's layout table has none, nor a table grouped as one
// item (its cells not walked); navigating by grouping items and another
// Grouping behavior none either.
func TestVoWalkStopsTables(t *testing.T) {
	tr := voTreeOf([]cdpAXNode{
		voAXNode("1", "RootWebArea", true, "Page", "2", "10", "30", "40", "50", "60", "70"),
		voAXNode("2", "table", false, "Scores", "3", "5"),
		voAXNode("3", "row", false, "", "4"),
		voAXNode("4", "columnheader", false, "", "4t"),
		voAXNode("4t", "StaticText", true, "Name"),
		voAXNode("5", "row", false, "", "6"),
		voAXNode("6", "cell", false, "", "6t"),
		voAXNode("6t", "StaticText", true, "Ann"),
		voAXNode("10", "list", false, "", "11", "12"),
		voAXNode("11", "listitem", false, "", "11t"),
		voAXNode("11t", "StaticText", true, "First"),
		voAXNode("12", "listitem", false, "", "13"),
		voAXNode("13", "table", false, "", "14"),
		voAXNode("14", "row", false, "", "15"),
		voAXNode("15", "cell", false, "", "15t"),
		voAXNode("15t", "StaticText", true, "In list"),
		voAXNode("30", "main", false, "", "31"),
		voAXNode("31", "grid", false, "", "32"),
		voAXNode("32", "row", false, "", "33"),
		voAXNode("33", "gridcell", false, "", "33t"),
		voAXNode("33t", "StaticText", true, "In main"),
		voAXNode("40", "treegrid", false, "", "41"),
		voAXNode("41", "row", false, "", "42"),
		voAXNode("42", "gridcell", false, "", "42t"),
		voAXNode("42t", "StaticText", true, "Tree"),
		voAXNode("50", "LayoutTable", true, "", "51"),
		voAXNode("51", "LayoutTableRow", true, "", "52"),
		voAXNode("52", "LayoutTableCell", true, "", "52t"),
		voAXNode("52t", "StaticText", true, "Layout"),
		voAXNode("60", "table", false, "", "61"),
		voAXNode("61", "row", false, "", "62"),
		voAXNode("62", "cell", false, "", "62t"),
		voAXNode("62t", "StaticText", true, "Grouped"),
		voAXNode("70", "paragraph", false, "", "70t"),
		voAXNode("70t", "StaticText", true, "After"),
	})
	// Table "60" is grouped as one item (Group items within web tables):
	// its cells are not walked.
	grouped := func(n int) bool { return tr.nodes[n].id == "60" }
	all := voFlatGrouped(tr, tr.root, nil, grouped)
	got := voWalkStops(tr, all)
	type end struct{ after, group string }
	var gotEnds []end
	for i, s := range got {
		if !s.end {
			continue
		}
		j := i - 1
		for j >= 0 && got[j].end {
			j--
		}
		gotEnds = append(gotEnds, end{tr.nodes[got[j].n].id, tr.nodes[s.n].id})
	}
	last := func(group string) string {
		var l string
		for _, n := range all {
			if voUnder(tr, n, tr.byID[group]) {
				l = tr.nodes[n].id
			}
		}
		return l
	}
	wantEnds := []end{
		{last("2"), "2"},
		{last("13"), "13"}, {last("13"), "10"},
		{last("31"), "31"}, {last("31"), "30"},
		{last("40"), "40"},
	}
	if !reflect.DeepEqual(gotEnds, wantEnds) {
		t.Errorf("Standard: table ends %v, want %v (stops %v)", gotEnds, wantEnds, got)
	}
	// The table's end follows its last cell straight away, the list before
	// it next.
	at := slices.Index(got, voWalkStop{n: tr.byID["2"], end: true})
	if at < 1 || got[at-1].n != tr.byID[last("2")] || got[at+1].n != tr.byID["10"] {
		t.Errorf("Standard: the first table's end at %d of %v", at, got)
	}
	// Innermost first: the table's end before the list's, the grid's
	// before the landmark's.
	for _, pair := range [][2]string{{"13", "10"}, {"31", "30"}} {
		in := slices.Index(got, voWalkStop{n: tr.byID[pair[0]], end: true})
		out := slices.Index(got, voWalkStop{n: tr.byID[pair[1]], end: true})
		if in < 0 || out != in+1 {
			t.Errorf("Standard: %q's end at %d, %q's at %d, want it straight after", pair[0], in, pair[1], out)
		}
	}
	for _, n := range []int{tr.byID["2"], tr.byID["31"], tr.byID["40"]} {
		if w := voGroupEndWords(nil, tr, n); w != "end of table" {
			t.Errorf("%q's end says %q, want \"end of table\"", tr.nodes[n].id, w)
		}
	}
	tr.grouping = true
	for _, s := range voWalkStops(tr, all) {
		if s.end && slices.Contains(tableRoles, tr.nodes[s.n].role) {
			t.Errorf("grouping items: a table end stop on %q", tr.nodes[s.n].id)
		}
	}
	tr.grouping, tr.flatGroups = false, true
	for _, s := range voWalkStops(tr, all) {
		if s.end {
			t.Errorf("groups not Standard: an end stop on %q", tr.nodes[s.n].id)
		}
	}
}
