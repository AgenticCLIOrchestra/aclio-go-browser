package session

import (
	"reflect"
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
