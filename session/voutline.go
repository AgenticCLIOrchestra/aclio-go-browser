package session

import (
	"slices"
	"strings"
	"sync"

	"github.com/agenticcliorchestra/aclio-go-browser/preset"
	"github.com/mxschmitt/playwright-go"
)

// outlineRows gives fe, the focused element with backendDOMNodeId node and
// ancestors ctx (backendDOMNodeIds ids, outermost first), what VoiceOver
// reads of its place in its tree: its row number
// (preset.FocusedElement.VoiceOverRow) when it is a tree item in a tree or
// treegrid or a row of a treegrid, grid or table, and for a tree item in a tree the tree's
// count of visible tree items (VoiceOverTreeRows). Both are left 0 when the
// tree can't be read.
func outlineRows(s playwright.CDPSession, fe *preset.FocusedElement, node int, ctx []preset.ContextItem, ids []int) {
	if fe.Role == nil || len(ids) != len(ctx) || node == 0 {
		return
	}
	container := outlineContainer(*fe.Role, ctx)
	if container < 0 || ids[container] == 0 {
		return
	}
	rows := outlineRowsOf(s, ids[container])
	list := rows.rows
	if *fe.Role == "row" {
		list = rows.tableRows
	}
	if i := slices.Index(list, node); i >= 0 {
		fe.VoiceOverRow = i + 1
	}
	if ctx[container].Role == "tree" {
		fe.VoiceOverTreeRows = rows.treeItems
	}
}

// outlineContainer is the index in ctx (outermost first) of the tree,
// treegrid, grid or table whose rows an element with role is among, as VoiceOver numbers
// them: a tree item's nearest tree or treegrid (Chromium's
// treeItemRowIndex), a row's nearest treegrid, grid or table (its
// GetTableRowRowIndex; Chromium posts the row notification for any row); -1 for anything else.
func outlineContainer(role string, ctx []preset.ContextItem) int {
	for i := len(ctx) - 1; i >= 0; i-- {
		switch r := ctx[i].Role; {
		case role == "treeitem" && (r == "tree" || r == "treegrid"):
			return i
		case role == "row" && (r == "treegrid" || r == "table" || r == "grid"):
			return i
		}
	}
	return -1
}

// treeRows is what outlineRowsOf reads of a tree, treegrid, grid or table.
type treeRows struct {
	// rows are its rows (tree items and rows, AXRow on macOS), depth
	// first, as backendDOMNodeIds (0 for one without a DOM node).
	rows []int
	// treeItems is how many of them are tree items (a tree's AXRows,
	// getTreeItemDescendantNodeIds).
	treeItems int
	// tableRows are the rows of a table, grid or treegrid as Chromium's
	// AXTableInfo lists them (GetTableRowRowIndex): found through ignored
	// nodes, generic containers, groups and row groups, never inside a row.
	tableRows []int
}

// outlineRowsOf is tree's (a backendDOMNodeId's) rows, kept in treeRowCache
// until the page changes something inside the tree (elementChanged, as a
// list's count is: an item expanded shows its group's items); empty when
// they can't be read.
func outlineRowsOf(s playwright.CDPSession, tree int) treeRows {
	key := gridKey{s, tree}
	treeRowCache.mu.Lock()
	r, ok := treeRowCache.m[key]
	treeRowCache.mu.Unlock()
	if changed := elementChanged(s, tree, treeChangedJS); ok && !changed {
		return r
	}
	r = readOutlineRows(s, tree)
	treeRowCache.mu.Lock()
	defer treeRowCache.mu.Unlock()
	if len(r.rows) == 0 {
		delete(treeRowCache.m, key)
		return r
	}
	if len(treeRowCache.m) >= 256 {
		clear(treeRowCache.m)
	}
	treeRowCache.m[key] = r
	return r
}

// treeRowCache keeps each tree's rows until it changes inside.
var treeRowCache = struct {
	mu sync.Mutex
	m  map[gridKey]treeRows
}{m: map[gridKey]treeRows{}}

// treeChangedJS is listChangedJS for a tree, treegrid, grid or table: it watches its
// rows (role treeitem or row, a <tr>) for being shown or hidden, under its
// own property names.
var treeChangedJS = strings.NewReplacer(
	"li, [role=listitem]", "[role=treeitem], [role=row], tr",
	"__aclioList", "__aclioTree",
).Replace(listChangedJS)

// readOutlineRows reads tree's accessibility subtree for its rows
// (voOutlineRows); empty when it can't be read.
func readOutlineRows(s playwright.CDPSession, tree int) treeRows {
	var sub struct {
		Nodes []cdpAXNode `json:"nodes"`
	}
	if cdpSend(s, "Accessibility.queryAXTree", map[string]any{"backendNodeId": tree}, &sub) != nil || len(sub.Nodes) == 0 {
		return treeRows{}
	}
	t := voTreeOf(sub.Nodes)
	n, ok := t.byBackend[tree]
	if !ok {
		return treeRows{}
	}
	r := voOutlineRows(t, n)
	r.tableRows = voTableRows(t, n)
	return r
}

// voTableRows is the rows of the table, grid or treegrid at node n of t as
// AXTableInfo's FindRows lists them: it looks through ignored nodes,
// generic containers, groups and row groups, and takes a row without going
// into it.
func voTableRows(t *voTree, n int) []int {
	var rows []int
	var walk func(int)
	walk = func(i int) {
		for _, c := range t.nodes[i].children {
			nd := t.nodes[c]
			switch {
			case !nd.ignored && nd.role == "row":
				rows = append(rows, nd.backend)
			case nd.ignored, nd.role == "generic", nd.role == "group", nd.role == "rowgroup":
				walk(c)
			}
		}
	}
	walk(n)
	return rows
}

// voOutlineRows is the rows under node n of t, depth first, as Chromium on
// macOS counts them for a row's AXIndex (findRowIndex: every descendant
// whose role is AXRow, a tree item or a row) and a tree's AXRows (its tree
// item descendants). Only nodes in Chromium's tree count: an ignored node's
// (a hidden group's, a collapsed item's children) don't, though its
// children that aren't ignored do.
func voOutlineRows(t *voTree, n int) treeRows {
	var r treeRows
	var walk func(int)
	walk = func(i int) {
		for _, c := range t.nodes[i].children {
			if nd := t.nodes[c]; !nd.ignored && (nd.role == "treeitem" || nd.role == "row") {
				r.rows = append(r.rows, nd.backend)
				if nd.role == "treeitem" {
					r.treeItems++
				}
			}
			walk(c)
		}
	}
	walk(n)
	return r
}
