package session

import (
	"fmt"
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

// VO-Command-Backslash in an outline. Apple's tables page (mchlp2723): "In an
// outline view, to jump to the parent level of the current cell, press
// VO-Command-Backslash"; elsewhere the key is "Jump back to a parent folder",
// in the Finder (voOSKeys). Chromium gives VoiceOver a web tree as an outline
// (role description "outline"), its tree items as AXRow with the
// AXOutlineRow subrole, and a treegrid's rows as rows with a disclosure level
// (nativeRoleFromAXRole, accessibilityDisclosureLevel: kHierarchicalLevel - 1,
// ax_platform_node_cocoa.mm). Two facts limit what is known: the line "the
// first parent that is a treeitem" is only a comment inside
// accessibilityDisclosedByRow, which returns nil (as does
// accessibilityDisclosedRows), so Chrome gives VoiceOver no AXDisclosedByRow,
// only the disclosure level; and kTreeGrid maps to NSAccessibilityTableRole,
// not to an outline (only kTreeItem gets AXOutlineRow), so for VoiceOver a
// treegrid is a table, while Apple's command is for "an outline view". That
// real VoiceOver jumps at all in Chrome is inferred, not documented (low
// confidence), the treegrid case an inference from AXDisclosureLevel. So on,
// or inside, a tree item or a treegrid row or cell, the VoiceOver cursor goes
// to the parent row (voOutlineParent), as it reads an item: a focusable one
// takes focus and focus speech says it, and it is scrolled into view. On a
// top-level row it plays the boundary sound and stays (low confidence: Apple
// documents nothing for it; there are no words to keep in voWords). Off an
// outline row the key keeps voOSKey's answer. The key is VoiceOver's: it
// reaches neither the page nor NVDA (a focus change it makes is heard as any
// is, by both readers).

// voOutlineParentID is VO-Command-Backslash's voCommandID.
const voOutlineParentID = "vo+cmd+backslash"

// voOutlineParentDesc is Apple's words for VO-Command-Backslash in an
// outline, a table command (voTableCommands) said on an outline row
// (voCursorOnTableKey).
const voOutlineParentDesc = "Jump to the parent level of the current cell"

// voOutlineRow is the outline row tree node n is or is in, and its outline:
// the nearest tree item in a tree or treegrid, or row of a treegrid; -1, -1
// for none (a row of a table or grid, or no row).
func voOutlineRow(t *voTree, n int) (row, outline int) {
	row = -1
	for p := n; p >= 0; p = t.nodes[p].parent {
		nd := t.nodes[p]
		if nd.ignored {
			continue
		}
		switch nd.role {
		case "treeitem", "row":
			if row < 0 {
				row = p
			}
		case "tree", "treegrid":
			if row >= 0 && (t.nodes[row].role == "treeitem" || nd.role == "treegrid") {
				return row, p
			}
			return -1, -1
		case "table", "grid":
			return -1, -1
		}
	}
	return -1, -1
}

// voOutlineParent is the parent row of outline row row in outline: a tree
// item's nearest ancestor tree item (aria-owns included, as the tree has
// it), else the nearest row before it of a lower level (aria-level, a flat
// tree's or a treegrid's); -1 for a top-level row.
func voOutlineParent(t *voTree, row, outline int) int {
	if t.nodes[row].role == "treeitem" {
		for p := t.nodes[row].parent; p >= 0 && p != outline; p = t.nodes[p].parent {
			if nd := t.nodes[p]; !nd.ignored && nd.role == "treeitem" {
				return p
			}
		}
	}
	level := t.nodes[row].level
	if level <= 1 {
		return -1
	}
	parent, done := -1, false
	var walk func(int)
	walk = func(i int) {
		for _, c := range t.nodes[i].children {
			if done {
				return
			}
			if c == row {
				done = true
				return
			}
			if nd := t.nodes[c]; !nd.ignored && (nd.role == "treeitem" || nd.role == "row") && nd.level > 0 && nd.level < level {
				parent = c
			}
			walk(c)
		}
	}
	walk(outline)
	if !done {
		return -1
	}
	return parent
}

// voOutlineExact are the nodes of t the cursor is on more closely than its
// item, for voOutlineStart: the one focus put it on (cur.focus), the one it
// was put on (cur.item) and the focused element.
func voOutlineExact(a *announcer, t *voTree, cur *voCursor) []int {
	var out []int
	if n, ok := t.byBackend[cur.focus]; ok && cur.focus != 0 {
		out = append(out, n)
	}
	if n, ok := t.byID[cur.item]; ok && cur.item != "" {
		out = append(out, n)
	}
	if f := voFocused(a); f != nil && f.NodeID > 0 {
		if n, ok := t.byBackend[f.NodeID]; ok {
			out = append(out, n)
		}
	}
	return out
}

// voOutlineStart is the node VO-Command-Backslash starts from with the
// cursor on t's item: when the item is on or in an outline row, the first
// of exact inside it (a tree item is one item with its nested items,
// voLeafRoles), else the item.
func voOutlineStart(t *voTree, item int, exact []int) int {
	if item < 0 {
		return -1
	}
	if row, _ := voOutlineRow(t, item); row < 0 {
		return item // on the tree, not one of its rows
	}
	for _, n := range exact {
		for p := n; p >= 0; p = t.nodes[p].parent {
			if p == item {
				return n
			}
		}
	}
	return item
}

// voOutlineFrom is voOutlineStart's node, or, with the cursor on a tree whose
// focus is an active descendant (aria-activedescendant: Chromium gives it to
// VoiceOver as the focus, voFocusedNode) inside an outline row, that row's
// node.
func voOutlineFrom(a *announcer, t *voTree, item int, exact []int) int {
	start := voOutlineStart(t, item, exact)
	if row, _ := voOutlineRow(t, start); row >= 0 || item < 0 {
		return start
	}
	f := voFocused(a)
	if f == nil || f.ActiveDescendant == nil || f.ActiveDescendant.NodeID <= 0 {
		return start
	}
	if n, ok := t.byBackend[f.ActiveDescendant.NodeID]; ok {
		if r, _ := voOutlineRow(t, n); r >= 0 {
			for p := n; p >= 0; p = t.nodes[p].parent {
				if p == item {
					return n
				}
			}
		}
	}
	return start
}

// voOutlineParentKey does VO key k, VO-Command-Backslash, from tree node
// start (-1 for none), moving the cursor with moveTo (voCursorKey's).
func voOutlineParentKey(a *announcer, t *voTree, k key, start int, moveTo func(int) error) (*string, error) {
	row, outline := -1, -1
	if start >= 0 {
		row, outline = voOutlineRow(t, start)
	}
	if row < 0 {
		s, _ := voOSKey(a, k) // the Finder's parent folder
		return &s, nil
	}
	parent := voOutlineParent(t, row, outline)
	if parent < 0 {
		// A top-level row: no parent level (low confidence: Apple
		// documents nothing for it).
		sayVO(a, voSoundBoundary)
		s := fmt.Sprintf("VO+Command+Backslash (%q): the VoiceOver cursor is on a top-level row of the outline, which has no parent row, so it stayed (%s; low confidence: Apple doesn't document this case). %s",
			voOutlineParentDesc, voSoundPhrase(a, "VoiceOver plays its boundary sound", "VoiceOver says nothing"), voHandled)
		return &s, nil
	}
	if err := moveTo(parent); err != nil {
		return nil, err
	}
	what := "tree item"
	if t.nodes[parent].role == "row" {
		what = "row"
	}
	s := fmt.Sprintf("VO+Command+Backslash (%q): the VoiceOver cursor jumped to the parent row, the %s %q, reading it (focusing it when focusable). Low confidence: Chrome gives VoiceOver no disclosing row, only the disclosure level, and a treegrid is a table to it, so this jump is inferred, not documented. %s",
		voOutlineParentDesc, what, collapseSpace(t.nodes[parent].name), voHandled)
	return &s, nil
}

// voCursorInOutline reports whether VoiceOver's cursor is on or in an
// outline row (voOutlineRow), where VO-Command-Backslash jumps to the
// parent row.
func voCursorInOutline(a *announcer) bool {
	if a == nil || a.vo == nil || a.cdp == nil || a.page == nil {
		return false
	}
	t, n, err := voCursorItem(a)
	if err != nil || n < 0 {
		return false
	}
	cur := voCursorOf(a)
	row, _ := voOutlineRow(t, voOutlineFrom(a, t, n, voOutlineExact(a, t, cur)))
	return row >= 0
}

// voCursorOnTableKey reports whether the table command desc
// (voTableCommands) is what its key does where VoiceOver's cursor is: on an
// outline row for VO-Command-Backslash's, on a table cell for the others.
func voCursorOnTableKey(a *announcer, desc string) bool {
	if desc == voOutlineParentDesc {
		return voCursorInOutline(a)
	}
	return voCursorOnCell(a)
}
