package session

import (
	"encoding/json"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/agenticcliorchestra/aclio-go-browser/preset"
	"github.com/mxschmitt/playwright-go"
)

// Tables in NVDA's browse mode: each table's grid, as Chromium's table info
// (AXTableInfo) works it out and IAccessibleTable2 / IAccessibleTableCell
// give NVDA: the rows in document order (inside row groups, not inside a
// nested table), the cells of each row in document order, each in the first
// column its row has free (a cell spanning rows above takes columns in the
// rows below), spanning its rowspan and colspan. A column header heads every
// column it spans, a row header every row it spans.

// tableRoles are the roles of a table, whose rows and cells form a grid.
var tableRoles = []string{"table", "grid", "treegrid"}

// cellRoles are the roles of a table's cells.
var cellRoles = []string{"cell", "gridcell", "columnheader", "rowheader"}

// roleOfNode is node i's ARIA role ("" for an ignored node or an internal
// role).
func roleOfNode(b *vbuf, i int) string {
	n := b.nodes[i].ax
	if n.Ignored || n.Role == nil || n.Role.Type != "role" {
		return ""
	}
	return n.Role.Value
}

// collectRoles is the nodes inside i (i left out) with one of roles, in
// document order, not looking inside them nor inside a node with one of
// stop's roles.
func collectRoles(b *vbuf, i int, roles, stop []string) []int {
	var out []int
	var walk func(int)
	walk = func(n int) {
		for _, c := range b.nodes[n].children {
			r := roleOfNode(b, c)
			switch {
			case slices.Contains(roles, r):
				out = append(out, c)
			case slices.Contains(stop, r):
			default:
				walk(c)
			}
		}
	}
	walk(i)
	return out
}

// tableCellOf is one cell placed in its table's grid, from 0.
type tableCellOf struct {
	node, row, column, rowSpan, columnSpan int
}

// tableGrid is table node t's cells placed in its grid, and its row and
// column counts.
func tableGrid(b *vbuf, t int) (cells []tableCellOf, rows, columns int) {
	rowNodes := collectRoles(b, t, []string{"row"}, tableRoles)
	rows = len(rowNodes)
	taken := map[[2]int]bool{}
	for ri, r := range rowNodes {
		col := 0
		for _, c := range collectRoles(b, r, cellRoles, append([]string{"row"}, tableRoles...)) {
			for taken[[2]int{ri, col}] {
				col++
			}
			rs, cs := cellSpans(b, c)
			if rs == 0 || ri+rs > rows {
				rs = rows - ri // rowspan="0", or past the last row: to the last row
			}
			for y := ri; y < ri+rs; y++ {
				for x := col; x < col+cs; x++ {
					taken[[2]int{y, x}] = true
				}
			}
			cells = append(cells, tableCellOf{node: c, row: ri, column: col, rowSpan: rs, columnSpan: cs})
			col += cs
			columns = max(columns, col)
		}
	}
	return cells, rows, columns
}

// cellSpans is cell node c's rowspan and colspan: a <td> or <th>'s rowspan
// and colspan attributes (HTML's: colspan 1 to 1000, rowspan 0 to 65534,
// 0 spanning to the last row, 1 when missing or not a number), anything
// else's aria-rowspan and aria-colspan (1 or more, else 1).
func cellSpans(b *vbuf, c int) (rowSpan, colSpan int) {
	id := b.nodes[c].ax.BackendNodeID
	attrs := b.dom.table[id]
	if b.dom.cellTag[id] {
		colSpan = htmlInt(attrs["colspan"], 1)
		if colSpan < 1 {
			colSpan = 1
		}
		rowSpan = htmlInt(attrs["rowspan"], 1)
		return min(rowSpan, 65534), min(colSpan, 1000)
	}
	rowSpan, colSpan = htmlInt(attrs["aria-rowspan"], 1), htmlInt(attrs["aria-colspan"], 1)
	return max(rowSpan, 1), max(colSpan, 1)
}

// htmlInt is s parsed as HTML's non-negative integer (leading whitespace,
// digits, anything after ignored), def when it has none.
func htmlInt(s string, def int) int {
	s = strings.TrimLeft(s, " \t\n\f\r")
	s = strings.TrimPrefix(s, "+")
	end := 0
	for end < len(s) && s[end] >= '0' && s[end] <= '9' {
		end++
	}
	if end == 0 {
		return def
	}
	n, err := strconv.Atoi(s[:min(end, 9)])
	if err != nil {
		return def
	}
	return n
}

// positiveAttr is attribute name of node i as a positive integer, 0 when it
// has none.
func positiveAttr(b *vbuf, i int, name string) int {
	v, err := strconv.Atoi(strings.TrimSpace(b.dom.table[b.nodes[i].ax.BackendNodeID][name]))
	if err != nil || v < 1 {
		return 0
	}
	return v
}

// assignTableCells gives each table's field its row and column counts (its
// aria-rowcount / aria-colcount when positive, NVDA's presentational counts)
// and each of its cells' fields their place (preset.BrowseTableCell): row
// and column (aria-rowindex, on the cell or its row, and aria-colindex when
// set), spans, and the text of their row's and column's header cells, the
// cell itself left out. A table with no rows or no columns gives its cells
// no place, as NVDA's buffer has no table there.
func assignTableCells(b *vbuf) {
	for t := range b.nodes {
		if !slices.Contains(tableRoles, roleOfNode(b, t)) {
			continue
		}
		cells, rows, columns := tableGrid(b, t)
		f := &b.nodes[t].field
		f.Rows, f.Columns = rows, columns
		if n := positiveAttr(b, t, "aria-rowcount"); n > 0 {
			f.Rows = n
		}
		if n := positiveAttr(b, t, "aria-colcount"); n > 0 {
			f.Columns = n
		}
		for node, cell := range tableCellPlaces(b, t, cells, rows, columns, b.textOf) {
			b.nodes[node].field.Cell = cell
		}
	}
}

// tableCellPlaces is where each of table t's cells (its grid: cells, rows
// and columns) is, by node: its row and column (aria-rowindex, on the cell
// or its row, and aria-colindex when set), spans, and the text of its row's
// and column's header cells (each header's headerText), the cell itself
// left out. A table with no rows or no columns gives its cells no place.
func tableCellPlaces(b *vbuf, t int, cells []tableCellOf, rows, columns int, headerText func(int) string) map[int]*preset.BrowseTableCell {
	out := map[int]*preset.BrowseTableCell{}
	if rows == 0 || columns == 0 {
		return out
	}
	rowHeaders, colHeaders := map[int][]int{}, map[int][]int{}
	for _, c := range cells {
		switch roleOfNode(b, c.node) {
		case "columnheader":
			for x := c.column; x < c.column+c.columnSpan; x++ {
				colHeaders[x] = append(colHeaders[x], c.node)
			}
		case "rowheader":
			for y := c.row; y < c.row+c.rowSpan; y++ {
				rowHeaders[y] = append(rowHeaders[y], c.node)
			}
		}
	}
	headersText := func(headers []int, self int) string {
		var parts []string
		for _, h := range headers {
			if h == self {
				continue // a header doesn't head itself (virtualBuffers skips the self-reference)
			}
			if s := strings.TrimSpace(headerText(h)); s != "" {
				parts = append(parts, s)
			}
		}
		return strings.Join(parts, "\n")
	}
	for _, c := range cells {
		cell := &preset.BrowseTableCell{
			Table: b.nodes[t].ax.BackendNodeID,
			Row:   c.row + 1, Column: c.column + 1,
			GridRow: c.row + 1, GridColumn: c.column + 1,
			RowSpan: c.rowSpan, ColumnSpan: c.columnSpan,
			RowHeaders:    headersText(rowHeaders[c.row], c.node),
			ColumnHeaders: headersText(colHeaders[c.column], c.node),
		}
		if n := positiveAttr(b, c.node, "aria-rowindex"); n > 0 {
			cell.Row = n
		} else if p := b.nodes[c.node].parent; p >= 0 {
			for ; p >= 0 && p != t; p = b.nodes[p].parent {
				if roleOfNode(b, p) == "row" {
					if n := positiveAttr(b, p, "aria-rowindex"); n > 0 {
						cell.Row = n
					}
					break
				}
			}
		}
		if n := positiveAttr(b, c.node, "aria-colindex"); n > 0 {
			cell.Column = n
		}
		out[c.node] = cell
	}
	return out
}

// focusedCell is where table cell node cell (its backendDOMNodeId) is in
// table node table, for focus speech (preset.FocusedElement.TableCell): the
// table's grid worked out as browse mode's, from the table's accessibility
// subtree and its elements' table attributes, the header cells' text their
// accessible names (IAccessibleTableCell's header cells, which NVDA names
// them by in focus mode). nil when it can't be read, or the cell isn't in
// the grid.
func focusedCell(s playwright.CDPSession, table, cell int) *preset.BrowseTableCell {
	key := gridKey{s, table}
	grid, changed := cachedPlaces(gridCache, key), tableChanged(s, table)
	if grid == nil || changed {
		if grid = tableGridPlaces(s, table); grid == nil {
			dropPlaces(gridCache, key)
			return nil
		}
		cachePlaces(gridCache, key, grid)
	}
	if c := grid[cell]; c != nil {
		cp := *c
		return &cp
	}
	return nil
}

// gridKey names a table (its backendDOMNodeId) in a CDP session.
type gridKey struct {
	s     playwright.CDPSession
	table int
}

// gridCache keeps each table's cell places (by cell backendDOMNodeId) until
// the page changes something inside the table (tableChanged), so arrowing
// through a large grid doesn't read the table again for every cell.
var gridCache = &placesCache{m: map[gridKey]map[int]*preset.BrowseTableCell{}}

type placesCache struct {
	mu sync.Mutex
	m  map[gridKey]map[int]*preset.BrowseTableCell
}

// cachedPlaces is table k's cell places in c; nil when it holds none.
func cachedPlaces(c *placesCache, k gridKey) map[int]*preset.BrowseTableCell {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.m[k]
}

// cachePlaces keeps v as table k's cell places in c, emptying c first when
// it holds 32 tables.
func cachePlaces(c *placesCache, k gridKey, v map[int]*preset.BrowseTableCell) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.m) >= 32 {
		clear(c.m)
	}
	c.m[k] = v
}

// dropPlaces forgets table k's cell places in c.
func dropPlaces(c *placesCache, k gridKey) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.m, k)
}

// tableChangedJS watches the table it is called on for a mutation inside it
// that can move its cells or change its header cells' names (the first call
// starts the watch and counts as a change), and says whether there was one
// since the last call. Only the attributes that can do that are watched, so
// a grid's roving tabindex or selection moving doesn't make it read again
// on every key. A class or style can hide rows (a filtered grid), so one
// on the table, a row group or a row counts when it showed or hid a row
// under it: whether each row is rendered is kept from when the grid was
// last read, so a "selected" class moving between rows with the focus
// doesn't count. On a cell, where they often follow the focus, they never
// count. The observer's callback gets the records once the mutation's
// microtask runs, after which takeRecords is empty, so the callback marks
// the table dirty; takeRecords still catches a mutation whose records
// weren't delivered yet.
const tableChangedJS = `function() {
  if (!this.__aclioGridWatch) {
    const t = this;
    const rowSel = 'tr, [role=row]';
    const shown = (r) => r.getClientRects().length > 0;
    const seen = new WeakMap();
    const snapshot = () => { for (const r of t.querySelectorAll(rowSel)) seen.set(r, shown(r)); };
    const rowish = (n) => n === t || ['TR', 'TBODY', 'THEAD', 'TFOOT'].includes(n.tagName) ||
      ['row', 'rowgroup'].includes(n.getAttribute('role'));
    // Whether a class or style change on n showed or hid a row under it.
    const toggled = (n) => {
      const rows = n.matches(rowSel) ? [n] : [...n.querySelectorAll(rowSel)];
      let any = false;
      for (const r of rows) {
        const now = shown(r);
        if (seen.get(r) !== now) any = true;
        seen.set(r, now);
      }
      return any;
    };
    const moves = (records) => {
      let any = false;
      for (const m of records) {
        if (m.type !== 'attributes' || (m.attributeName !== 'class' && m.attributeName !== 'style')) any = true;
        else if (rowish(m.target) && toggled(m.target)) any = true;
      }
      return any;
    };
    const o = new MutationObserver((records) => { if (moves(records)) t.__aclioGridDirty = true; });
    o.observe(this, { childList: true, characterData: true, subtree: true, attributeFilter: [
      'role', 'aria-rowindex', 'aria-colindex', 'aria-rowspan', 'aria-colspan', 'rowspan', 'colspan',
      'headers', 'scope', 'aria-label', 'aria-labelledby', 'hidden', 'aria-hidden', 'aria-owns',
      'class', 'style'] });
    this.__aclioGridWatch = o;
    this.__aclioGridMoves = moves;
    this.__aclioGridSnapshot = snapshot;
    this.__aclioGridDirty = false;
    snapshot();
    return true;
  }
  const changed = this.__aclioGridMoves(this.__aclioGridWatch.takeRecords()) || this.__aclioGridDirty;
  this.__aclioGridDirty = false;
  // The grid is read again: keep which rows it has rendered now.
  if (changed) this.__aclioGridSnapshot();
  return changed;
}`

// tableChanged is whether table (a backendDOMNodeId) changed inside since
// it was last asked about; true when that can't be told.
func tableChanged(s playwright.CDPSession, table int) bool {
	var node struct {
		Object struct {
			ObjectID string `json:"objectId"`
		} `json:"object"`
	}
	if cdpSend(s, "DOM.resolveNode", map[string]any{"backendNodeId": table}, &node) != nil || node.Object.ObjectID == "" {
		return true
	}
	defer cdpSend(s, "Runtime.releaseObject", map[string]any{"objectId": node.Object.ObjectID}, &struct{}{})
	var res struct {
		Result struct {
			Value bool `json:"value"`
		} `json:"result"`
		ExceptionDetails json.RawMessage `json:"exceptionDetails"`
	}
	if cdpSend(s, "Runtime.callFunctionOn", map[string]any{
		"objectId":            node.Object.ObjectID,
		"functionDeclaration": tableChangedJS,
		"returnByValue":       true,
	}, &res) != nil || res.ExceptionDetails != nil {
		return true
	}
	return res.Result.Value
}

// tableGridPlaces reads table (a backendDOMNodeId) and gives its cells'
// places by cell backendDOMNodeId; nil when it can't be read.
func tableGridPlaces(s playwright.CDPSession, table int) map[int]*preset.BrowseTableCell {
	var tree struct {
		Nodes []cdpAXNode `json:"nodes"`
	}
	if cdpSend(s, "Accessibility.queryAXTree", map[string]any{"backendNodeId": table}, &tree) != nil {
		return nil
	}
	var desc struct {
		Node domNode `json:"node"`
	}
	if cdpSend(s, "DOM.describeNode", map[string]any{"backendNodeId": table, "depth": -1}, &desc) != nil {
		return nil
	}
	b := &vbuf{byBackend: map[int]int{}, dom: pageDOM{table: map[int]map[string]string{}, cellTag: map[int]bool{}}}
	var walk func(n domNode)
	walk = func(n domNode) {
		if n.NodeType == 1 {
			tag := strings.ToLower(n.NodeName)
			if tag == "td" || tag == "th" {
				b.dom.cellTag[n.BackendNodeID] = true
			}
			for i := 0; i+1 < len(n.Attributes); i += 2 {
				if name := strings.ToLower(n.Attributes[i]); slices.Contains(tableAttrs, name) {
					if b.dom.table[n.BackendNodeID] == nil {
						b.dom.table[n.BackendNodeID] = map[string]string{}
					}
					b.dom.table[n.BackendNodeID][name] = n.Attributes[i+1]
				}
			}
		}
		for _, c := range n.Children {
			walk(c)
		}
	}
	walk(desc.Node)
	index := make(map[string]int, len(tree.Nodes))
	for i, n := range tree.Nodes {
		index[n.NodeID] = i
		b.nodes = append(b.nodes, vbufNode{ax: n, parent: -1})
		if _, dup := b.byBackend[n.BackendNodeID]; n.BackendNodeID != 0 && !dup {
			b.byBackend[n.BackendNodeID] = i
		}
	}
	for i, n := range tree.Nodes {
		for _, c := range n.ChildIDs {
			if ci, ok := index[c]; ok && b.nodes[ci].parent == -1 && ci != i {
				b.nodes[ci].parent = i
				b.nodes[i].children = append(b.nodes[i].children, ci)
			}
		}
	}
	t, ok := b.byBackend[table]
	if !ok {
		return nil
	}
	name := func(i int) string {
		if n := b.nodes[i].ax.Name; n != nil {
			return n.Value
		}
		return ""
	}
	cells, rows, columns := tableGrid(b, t)
	out := map[int]*preset.BrowseTableCell{}
	for node, place := range tableCellPlaces(b, t, cells, rows, columns, name) {
		out[b.nodes[node].ax.BackendNodeID] = place
	}
	return out
}

// domNode is a DOM node as DOM.describeNode gives it.
type domNode struct {
	BackendNodeID int       `json:"backendNodeId"`
	NodeType      int       `json:"nodeType"`
	NodeName      string    `json:"nodeName"`
	Attributes    []string  `json:"attributes"`
	Children      []domNode `json:"children"`
}

// cellTable is the backendDOMNodeId of the table a node with role, whose
// ancestors are ctx (with backendDOMNodeIds ids), is a cell of: its
// innermost ancestor with a table role, 0 when it isn't a table cell.
func cellTable(role *string, ctx []preset.ContextItem, ids []int) int {
	if role == nil || !slices.Contains(cellRoles, *role) || len(ids) != len(ctx) {
		return 0
	}
	for i := len(ctx) - 1; i >= 0; i-- {
		if slices.Contains(tableRoles, ctx[i].Role) {
			return ids[i]
		}
	}
	return 0
}
