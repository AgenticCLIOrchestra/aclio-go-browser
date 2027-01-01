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
// one-item list and a table have no end; navigating by grouping items and
// another Grouping behavior none either.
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
