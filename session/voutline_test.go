package session

import (
	"reflect"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// A tree's rows are its tree items, depth first, a collapsed item's hidden
// group (ignored) left out, through generic wrappers; a tree's AXRows are
// its tree items.
func TestVoOutlineRows(t *testing.T) {
	node := func(id string, backend int, role string, children ...string) cdpAXNode {
		n := voAXNode(id, role, false, "", children...)
		n.BackendNodeID = backend
		return n
	}
	hidden := node("9", 109, "group", "10")
	hidden.Ignored = true
	ads := node("10", 110, "treeitem")
	ads.Ignored = true
	tr := voTreeOf([]cdpAXNode{
		node("1", 101, "tree", "2", "6", "8"),
		node("2", 102, "treeitem", "2t", "3"),
		voAXNode("2t", "StaticText", true, "Sales"),
		node("3", 103, "group", "4", "5"),
		node("4", 104, "treeitem"),
		node("5", 105, "generic", "5a"),
		node("5a", 115, "treeitem"),
		node("6", 106, "treeitem", "9"),
		hidden,
		ads,
		node("8", 108, "treeitem"),
	})
	got := voOutlineRows(tr, tr.byBackend[101])
	want := treeRows{rows: []int{102, 104, 115, 106, 108}, treeItems: 5}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("voOutlineRows = %+v, want %+v", got, want)
	}
}

// A row is numbered among its table's rows as AXTableInfo finds them: not
// those inside another row.
func TestVoTableRows(t *testing.T) {
	node := func(id string, backend int, role string, children ...string) cdpAXNode {
		n := voAXNode(id, role, false, "", children...)
		n.BackendNodeID = backend
		return n
	}
	tr := voTreeOf([]cdpAXNode{
		node("1", 201, "treegrid", "2", "7", "9"),
		node("2", 202, "row", "3"),
		node("3", 203, "gridcell", "4"),
		node("4", 204, "tree", "5", "6"),
		node("5", 205, "treeitem"),
		node("6", 206, "treeitem"),
		node("7", 207, "rowgroup", "8"),
		node("8", 208, "row"),
		node("9", 209, "row"),
	})
	got := voTableRows(tr, tr.byBackend[201])
	if want := []int{202, 208, 209}; !reflect.DeepEqual(got, want) {
		t.Errorf("voTableRows = %v, want %v", got, want)
	}
}

// A tree item is numbered in its nearest tree or treegrid, a row in its
// treegrid, grid or table (the nearest).
func TestOutlineContainer(t *testing.T) {
	ctx := func(roles ...string) []preset.ContextItem {
		var c []preset.ContextItem
		for _, r := range roles {
			c = append(c, preset.ContextItem{Role: r})
		}
		return c
	}
	for _, c := range []struct {
		role  string
		ctx   []preset.ContextItem
		index int
	}{
		{"treeitem", ctx("main", "tree", "treeitem", "group"), 1},
		{"treeitem", ctx("treegrid", "row"), 0},
		{"row", ctx("main", "treegrid", "rowgroup"), 1},
		{"row", ctx("treegrid", "gridcell", "table"), 2},
		{"row", ctx("grid"), 0},
		{"button", ctx("tree", "treeitem"), -1},
	} {
		if got := outlineContainer(c.role, c.ctx); got != c.index {
			t.Errorf("outlineContainer(%s, %v) = %d, want %d", c.role, c.ctx, got, c.index)
		}
	}
}
