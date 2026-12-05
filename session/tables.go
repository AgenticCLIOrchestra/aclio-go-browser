package session

import (
	"slices"
	"strconv"
	"strings"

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
		if rows == 0 || columns == 0 {
			continue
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
		headerText := func(headers []int, self int) string {
			var parts []string
			for _, h := range headers {
				if h == self {
					continue // a header doesn't head itself (virtualBuffers skips the self-reference)
				}
				if s := strings.TrimSpace(b.textOf(h)); s != "" {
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
				RowHeaders:    headerText(rowHeaders[c.row], c.node),
				ColumnHeaders: headerText(colHeaders[c.column], c.node),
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
			b.nodes[c.node].field.Cell = cell
			b.nodes[c.node].rowHeaders, b.nodes[c.node].columnHeaders = rowHeaders[c.row], colHeaders[c.column]
		}
	}
}

// focusCell is where the cell, grid cell, row header or column header
// with backendDOMNodeId id is in its table, as Chromium gives NVDA for a
// focused object (IAccessibleTableCell): its place as browse mode has it
// (assignTableCells), its header texts its row's and column's header
// cells' names (IAccessible's _tableHeaderTextHelper: each header's
// accName, itself left out, one per line). false when it has no place.
func focusCell(b *vbuf, id int) (preset.BrowseTableCell, bool) {
	n, ok := b.byBackend[id]
	if !ok || b.nodes[n].field.Cell == nil {
		return preset.BrowseTableCell{}, false
	}
	c := *b.nodes[n].field.Cell
	names := func(headers []int) string {
		var parts []string
		for _, h := range headers {
			if h == n || b.nodes[h].ax.Name == nil {
				continue // Chromium gives a cell as its own header: NVDA leaves it out
			}
			if s := b.nodes[h].ax.Name.Value; s != "" {
				parts = append(parts, s)
			}
		}
		return strings.Join(parts, "\n")
	}
	c.RowHeaders, c.ColumnHeaders = names(b.nodes[n].rowHeaders), names(b.nodes[n].columnHeaders)
	return c, true
}

// addTableCells gives focused element fe, its active descendant and the
// cells among their ancestors (fe.Context's backendDOMNodeIds ctxIDs, its
// active descendant's adIDs) their places in their tables (focusCell),
// from the virtual buffer of the page s is attached to, built only when
// one of them is a cell.
func addTableCells(s playwright.CDPSession, fe *preset.FocusedElement, ctxIDs, adIDs []int) {
	isCell := func(r *string) bool { return r != nil && slices.Contains(cellRoles, *r) }
	inCell := func(ctx []preset.ContextItem) bool {
		return slices.ContainsFunc(ctx, func(c preset.ContextItem) bool { return slices.Contains(cellRoles, c.Role) })
	}
	ad := fe.ActiveDescendant
	if ad != nil && (ad.Missing || ad.Ignored) {
		ad = nil
	}
	if !isCell(fe.Role) && !inCell(fe.Context) && (ad == nil || !isCell(ad.Role) && !inCell(ad.Context)) {
		return
	}
	buf, err := buildVbuf(s, nil, nil)
	if err != nil {
		return
	}
	cellsOf := func(ctx []preset.ContextItem, ids []int) {
		// ids line up with the end of ctx (frames' context may come first).
		off := len(ctx) - len(ids)
		for i := range ctx {
			if i-off < 0 || !slices.Contains(cellRoles, ctx[i].Role) {
				continue
			}
			if c, ok := focusCell(buf, ids[i-off]); ok {
				ctx[i].Cell = c
			}
		}
	}
	cellsOf(fe.Context, ctxIDs)
	if isCell(fe.Role) {
		if c, ok := focusCell(buf, fe.NodeID); ok {
			fe.Cell = &c
		}
	}
	if ad != nil {
		cellsOf(ad.Context, adIDs)
		if isCell(ad.Role) {
			if c, ok := focusCell(buf, ad.NodeID); ok {
				ad.Cell = &c
			}
		}
	}
}
