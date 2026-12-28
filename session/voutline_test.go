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

// VO-Command-Backslash's parent row: a tree item's nearest ancestor tree
// item, a flat tree's or treegrid's nearest earlier row of a lower level;
// none for a top-level row; a cell's row is the row it is in; a plain
// table's or grid's rows aren't an outline's.
func TestVoOutlineParent(t *testing.T) {
	node := func(id string, backend, level int, role string, children ...string) cdpAXNode {
		n := voAXNode(id, role, false, "", children...)
		n.BackendNodeID = backend
		if level > 0 {
			n = withAXProp(t, n, "level", level)
		}
		return n
	}
	tr := voTreeOf([]cdpAXNode{
		node("1", 300, 0, "RootWebArea", "10", "20", "30", "40"),
		// A nested tree: Sales (Q1 (Jan), Q2), Finance.
		node("10", 310, 0, "tree", "11", "15"),
		node("11", 311, 1, "treeitem", "12"),
		node("12", 312, 0, "group", "13", "14"),
		node("13", 313, 2, "treeitem", "13g"),
		node("13g", 0, 0, "group", "13a"),
		node("13a", 333, 3, "treeitem"),
		node("14", 314, 2, "treeitem"),
		node("15", 315, 1, "treeitem"),
		// A treegrid with aria-level rows: A (A1 (A1a), A2), B.
		node("20", 320, 0, "treegrid", "21", "22", "23", "24", "25"),
		node("21", 321, 1, "row", "21c"),
		node("21c", 351, 0, "gridcell"),
		node("22", 322, 2, "row", "22c"),
		node("22c", 352, 0, "gridcell"),
		node("23", 323, 3, "row"),
		node("24", 324, 2, "row"),
		node("25", 325, 1, "row"),
		// A plain grid's row isn't an outline row.
		node("30", 330, 0, "grid", "31"),
		node("31", 331, 2, "row"),
		node("40", 340, 0, "button"),
	})
	by := func(backend int) int { return tr.byBackend[backend] }
	for _, c := range []struct {
		name         string
		from, parent int // backends; 0 for none
		inOutline    bool
	}{
		{"Q1", 313, 311, true},
		{"Q2", 314, 311, true},
		{"Jan", 333, 313, true},
		{"Sales", 311, 0, true},
		{"Finance", 315, 0, true},
		{"A1", 322, 321, true},
		{"A1's cell", 352, 321, true},
		{"A1a", 323, 322, true},
		{"A2", 324, 321, true},
		{"A's cell", 351, 0, true},
		{"B", 325, 0, true},
		{"the tree", 310, 0, false},
		{"a grid row", 331, 0, false},
		{"a button", 340, 0, false},
	} {
		row, outline := voOutlineRow(tr, by(c.from))
		if (row >= 0) != c.inOutline {
			t.Errorf("%s: voOutlineRow = %d, %d; in an outline %v", c.name, row, outline, c.inOutline)
			continue
		}
		if row < 0 {
			continue
		}
		got := voOutlineParent(tr, row, outline)
		want := -1
		if c.parent != 0 {
			want = by(c.parent)
		}
		if got != want {
			t.Errorf("%s: parent %d, want %d", c.name, got, want)
		}
	}
	// The start: a node the cursor is on inside its item (a nested tree
	// item inside its parent's leaf item), else the item; never from the
	// tree itself.
	if got := voOutlineStart(tr, by(311), []int{by(340), by(313)}); got != by(313) {
		t.Errorf("voOutlineStart in Sales = %d, want Q1's %d", got, by(313))
	}
	if got := voOutlineStart(tr, by(310), []int{by(313)}); got != by(310) {
		t.Errorf("voOutlineStart on the tree = %d, want the tree", got)
	}
	if got := voOutlineStart(tr, -1, []int{by(313)}); got != -1 {
		t.Errorf("voOutlineStart with no item = %d", got)
	}
}
