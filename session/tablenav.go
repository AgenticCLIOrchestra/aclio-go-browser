package session

import (
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// NVDA's table navigation in browse mode (documentBase's
// DocumentWithTableNavigation, with virtualBuffers' cell lookup):
// Control+Alt+arrows move to the next / previous row or column,
// Control+Alt+Page Up / Page Down to the first / last row, Control+Alt+Home /
// End to the first / last column, reading the cell they land on; with NVDA,
// NVDA+Control+Alt+Right / Down read on along the row / column from the
// cell, and NVDA+Control+Alt+Left / Up read the whole row / column without
// moving. Cells are found by their place in the grid (table-rownumber /
// table-columnnumber), not their aria-rowindex / aria-colindex.

type tableAxis int

const (
	axisNone tableAxis = iota
	axisRow
	axisColumn
)

type tableMove int

const (
	moveNone tableMove = iota
	moveNext
	movePrevious
	moveFirst
	moveLast
)

// tableSelection is where table navigation last moved (NVDA's
// _lastTableSelection): moving on along the same axis from that cell keeps
// the column (or row) it started in, so a cell spanning several isn't
// where the movement goes on from.
type tableSelection struct {
	set              bool
	lastRow, lastCol int
	axis             tableAxis
	trueRow, rowSpan int
	trueCol, colSpan int
}

// gridCell is a cell's place in its table's grid, and its node.
type gridCell struct {
	node, table, row, col, rowSpan, colSpan int
}

// gridCellOf is node n's place, if it is a table cell.
func gridCellOf(buf *vbuf, n int) (gridCell, bool) {
	c := buf.nodes[n].field.Cell
	if c == nil {
		return gridCell{}, false
	}
	return gridCell{node: n, table: c.Table, row: c.GridRow, col: c.GridColumn,
		rowSpan: max(c.RowSpan, 1), colSpan: max(c.ColumnSpan, 1)}, true
}

// cellAtCursor is the innermost table cell the reading cursor is in.
func cellAtCursor(buf *vbuf, st *nvdaState) (gridCell, bool) {
	if st.line < 0 || st.line >= len(buf.lines) {
		return gridCell{}, false
	}
	s, ok := segAt(buf, st.line, st.offset)
	if !ok {
		return gridCell{}, false
	}
	for n := s.node; n >= 0; n = buf.nodes[n].parent {
		if c, ok := gridCellOf(buf, n); ok {
			return c, true
		}
	}
	return gridCell{}, false
}

// tableCells are table's cells, in document order.
func tableCells(buf *vbuf, table int) []gridCell {
	var out []gridCell
	for _, n := range buf.order {
		if c, ok := gridCellOf(buf, n); ok && c.table == table {
			out = append(out, c)
		}
	}
	return out
}

// cellAt is the first cell of cells at row and column exactly
// (virtualBuffers' _getTableCellAt).
func cellAt(cells []gridCell, row, col int) (gridCell, bool) {
	for _, c := range cells {
		if c.row == row && c.col == col {
			return c, true
		}
	}
	return gridCell{}, false
}

// covers reports whether c covers row and column.
func covers(c gridCell, row, col int) bool {
	return c.row <= row && row < c.row+c.rowSpan && c.col <= col && col < c.col+c.colSpan
}

// nearestCell is the cell next to cur along axis, in direction move (next or
// previous), searched from the cell at the cursor, pos in cells
// (virtualBuffers' _getNearestTableCell): the cell at the destination
// exactly, else the one covering it, looking in move's direction. Moving to
// the next column, NVDA then means to look back for a cell spanning rows
// from above, but its loop only checks the last thing it passed: the table
// itself, whose cell is the table's last, which never covers it. So a cell
// spanning down from an earlier row isn't reached that way.
func nearestCell(cells []gridCell, pos int, cur gridCell, move tableMove, axis tableAxis) (gridCell, bool) {
	destRow, destCol := cur.row, cur.col
	switch {
	case axis == axisRow && move == moveNext:
		destRow += cur.rowSpan
	case axis == axisRow:
		destRow--
	case move == moveNext:
		destCol += cur.colSpan
	default:
		destCol--
	}
	if destCol < 1 {
		return gridCell{}, false
	}
	if c, ok := cellAt(cells, destRow, destCol); ok {
		return c, true
	}
	if move == moveNext {
		for _, c := range cells[pos+1:] {
			if covers(c, destRow, destCol) {
				return c, true
			}
			if c.row > destRow {
				break
			}
		}
		return gridCell{}, false
	}
	for i := pos - 1; i >= 0; i-- {
		if covers(cells[i], destRow, destCol) {
			return cells[i], true
		}
	}
	return gridCell{}, false
}

// firstOrLastCell is the first or last cell of cur's row or column
// (documentBase's _getFirstOrLastTableCell): the cell at column (or row) 1,
// or at the table's last, else the nearest one back from there.
func firstOrLastCell(cells []gridCell, pos int, cur gridCell, move tableMove, axis tableAxis) (gridCell, bool) {
	destRow, destCol := cur.row, cur.col
	if move == moveFirst {
		if axis == axisColumn {
			destCol = 1
		} else {
			destRow = 1
		}
	} else {
		rows, cols := 0, 0
		for _, c := range cells {
			rows, cols = max(rows, c.row+c.rowSpan-1), max(cols, c.col+c.colSpan-1)
		}
		if axis == axisColumn {
			destCol = cols
		} else {
			destRow = rows
		}
	}
	if c, ok := cellAt(cells, destRow, destCol); ok {
		return c, true
	}
	back := movePrevious
	if move == moveFirst {
		back = moveNext
	}
	return nearestCell(cells, pos, gridCell{table: cur.table, row: destRow, col: destCol, rowSpan: 1, colSpan: 1}, back, axis)
}

// findCell is the cell table navigation goes to from the cursor
// (_tableFindNewCell): move along axis (moveNone: the cell at the cursor),
// from the cell at the cursor, or from where the last movement along the
// same axis started in it. edge is set when there is no such cell, cur is
// the cell at the cursor (as table navigation sees it), and ok is false when
// the cursor isn't in a table cell. sel is the new tableSelection.
func findCell(buf *vbuf, st *nvdaState, move tableMove, axis tableAxis) (found, cur gridCell, sel tableSelection, edge, ok bool) {
	cur, ok = cellAtCursor(buf, st)
	if !ok {
		return gridCell{}, gridCell{}, tableSelection{}, false, false
	}
	cells := tableCells(buf, cur.table)
	pos := 0
	for i, c := range cells {
		if c.node == cur.node {
			pos = i
		}
	}
	if ts := st.tableSel; ts.set && cur.row == ts.lastRow && cur.col == ts.lastCol && ts.axis == axis {
		if axis == axisRow {
			cur.col, cur.colSpan = ts.trueCol, ts.colSpan
		} else {
			cur.row, cur.rowSpan = ts.trueRow, ts.rowSpan
		}
	}
	switch move {
	case moveNext, movePrevious:
		found, ok = nearestCell(cells, pos, cur, move, axis)
	case moveFirst, moveLast:
		found, ok = firstOrLastCell(cells, pos, cur, move, axis)
	default:
		found, ok = cellAt(cells, cur.row, cur.col)
	}
	if !ok {
		found, ok = cellAt(cells, cur.row, cur.col)
		edge = true
		if !ok {
			return gridCell{}, cur, tableSelection{}, true, true // NVDA can't find the cell it started on
		}
	}
	if move != moveNone {
		sel = tableSelection{set: true, lastRow: found.row, lastCol: found.col, axis: axis,
			trueRow: found.row, rowSpan: found.rowSpan, trueCol: found.col, colSpan: found.colSpan}
		if axis == axisColumn {
			sel.trueRow, sel.rowSpan = cur.row, cur.rowSpan
		}
		if axis == axisRow {
			sel.trueCol, sel.colSpan = cur.col, cur.colSpan
		}
	}
	return found, cur, sel, edge, true
}

// cellSegs are the segments of cell c's lines inside it, and its first line.
func cellSegs(buf *vbuf, c gridCell) ([]vbufSeg, int, bool) {
	first, ok := buf.lineOf[c.node]
	if !ok {
		return nil, 0, false
	}
	var segs []vbufSeg
	for l := first; l < len(buf.lines); l++ {
		in := segsIn(buf, l, c.node)
		if len(in) == 0 {
			break
		}
		segs = append(segs, in...)
	}
	return segs, first, true
}

// speakCell reads cell c whole, as NVDA's speakTextInfo does with the
// cell's text, from where the cursor's containers are, and moves the cursor
// to its start when move is set.
func speakCell(a *announcer, buf *vbuf, c gridCell, move bool) {
	st := a.nvda
	segs, l, ok := cellSegs(buf, c)
	if !ok {
		return
	}
	items, _ := speakSegs(localeOf(a), buf, segs, nodesOf(buf, st.stack), preset.BrowseCaret, &st.cell)
	sayNVDA(a, items...)
	// The containers at the cell's start, the cell among them, as NVDA
	// remembers them for what it reads next.
	st.stack = backendIDs(buf, segStack(buf, segs[0]))
	if move {
		setCursor(st, buf, l, segOffset(buf, l, c.node))
	}
}

// tableMoveKey moves along axis as Control+Alt+arrows and their Page Up /
// Page Down / Home / End do (_tableMovementScriptHelper): "Not in a table
// cell" outside one, "Edge of table" and the cell again where there is no
// further cell, else the cell it lands on.
func tableMoveKey(a *announcer, buf *vbuf, move tableMove, axis tableAxis) string {
	st := a.nvda
	found, _, sel, edge, ok := findCell(buf, st, move, axis)
	if !ok {
		messageNVDA(a, tr(a, "Not in a table cell"))
		return "The reading cursor isn't in a table cell: nothing moved."
	}
	if edge {
		messageNVDA(a, tr(a, "Edge of table"))
		if found.table == 0 {
			return "NVDA is at the edge of the table and couldn't find the cell it started from: nothing moved."
		}
	}
	st.sel = nil // the cursor moving drops the selection
	speakCell(a, buf, found, true)
	st.tableSel = sel
	if edge {
		return "NVDA is at the edge of the table: the reading cursor stayed in its cell."
	}
	return "NVDA moved its reading cursor to that table cell."
}

// tableReadKey reads along a row (axis axisColumn) or a column (axisRow)
// cell by cell, as NVDA+Control+Alt+arrows do (_tableSayAll): from the
// first cell when first is set (speakRow / speakColumn, the cursor staying
// where it was), else from the cell at the cursor on to the last
// (sayAllRow / sayAllColumn, the cursor moving along).
func tableReadKey(a *announcer, buf *vbuf, axis tableAxis, first bool) string {
	st := a.nvda
	move := moveNone
	if first {
		move = moveFirst
	}
	cell, _, _, edge, ok := findCell(buf, st, move, axis)
	if !ok {
		messageNVDA(a, tr(a, "Not in a table cell"))
		return "The reading cursor isn't in a table cell: nothing was read."
	}
	if edge {
		messageNVDA(a, tr(a, "Edge of table"))
		if cell.table == 0 {
			return "NVDA couldn't find the cell to start from: nothing was read."
		}
	}
	old := st.tableSel
	sel := tableSelection{set: true, lastRow: cell.row, lastCol: cell.col, axis: axis,
		trueRow: cell.row, rowSpan: cell.rowSpan, trueCol: cell.col, colSpan: cell.colSpan}
	if old.set && old.axis == axis && axis == axisColumn {
		sel.trueRow, sel.rowSpan = old.trueRow, old.rowSpan
	}
	if old.set && old.axis == axis && axis == axisRow {
		sel.trueCol, sel.colSpan = old.trueCol, old.colSpan
	}
	st.tableSel = sel
	// It is a say all (SayAllHandler.readText(CURSOR.TABLE, …,
	// startedFromScript=True)): when the speech mode drops its speech, the
	// cursor stays (see stallSayAll).
	st.sayAllScript, st.sayAllWaiting = true, sayAllNotWaiting
	defer sayAllProfile(st)() // its profile while it reads (see profiles.go): its synthesizer may be No speech
	if sayAllDropped(st, true) {
		stallSayAll(a, sayAllNotWaiting) // a table say all: no caret skim reading resumes it
		return stalledResult(st, "its reading cursor")
	}
	line, offset := st.line, st.offset
	n := 0
	onDemand(st, func() {
		for cur := cell; ; {
			speakCell(a, buf, cur, true)
			n++
			next, _, nsel, edge, ok := findCell(buf, st, moveNext, axis)
			if !ok || edge {
				break
			}
			st.tableSel = nsel
			cur = next
		}
	})
	if first {
		st.line, st.offset = line, offset // speakRow / speakColumn don't move the cursor
		return "NVDA read the cells without moving its reading cursor."
	}
	return "NVDA read on cell by cell, moving its reading cursor to the last one."
}

// tableMoveKeys are the table navigation keys that move, with Control+Alt:
// by row or column, to the first or last row (Page Up / Page Down) or
// column (Home / End).
var tableMoveKeys = map[string]struct {
	move tableMove
	axis tableAxis
}{
	"ArrowDown": {moveNext, axisRow}, "ArrowUp": {movePrevious, axisRow},
	"ArrowRight": {moveNext, axisColumn}, "ArrowLeft": {movePrevious, axisColumn},
	"PageUp": {moveFirst, axisRow}, "PageDown": {moveLast, axisRow},
	"Home": {moveFirst, axisColumn}, "End": {moveLast, axisColumn},
}

// tableReadKeys are the table navigation keys that read, with
// NVDA+Control+Alt: along the row or column from the cell (first unset),
// or all of it.
var tableReadKeys = map[string]struct {
	axis  tableAxis
	first bool
}{
	"ArrowRight": {axisColumn, false}, "ArrowDown": {axisRow, false},
	"ArrowLeft": {axisColumn, true}, "ArrowUp": {axisRow, true},
}

// tableKey reports whether k is a table navigation key (tableMoveKeys
// with Control+Alt, tableReadKeys with NVDA+Control+Alt).
func tableKey(k key) bool {
	if !k.ctrl || !k.alt || k.shift || k.meta {
		return false
	}
	if k.nvda {
		_, ok := tableReadKeys[k.base]
		return ok
	}
	_, ok := tableMoveKeys[k.base]
	return ok
}
