package session

import (
	"fmt"
	"slices"

	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// The VoiceOver cursor in a table, as Apple's VoiceOver guide gives it
// (interaction commands, "Navigate tables", "Navigate webpage tables"):
//
//   - VoiceOver navigates tables differently: with the cursor on a cell,
//     VO-Up / VO-Down move up and down its column and, while VoiceOver is
//     interacting with the table, VO-Right / VO-Left along its row; at the
//     table's edge it stays, playing its boundary sound. A column with
//     nothing in any cell is passed over by VO-Right / VO-Left "unless table
//     verbosity is set to High" (Apple, "Use VoiceOver to work with tables
//     on Mac"): the table verbosity is the "table" control of Additional
//     options, else the default speech verbosity, whose default is High
//     (voSkipBlankColumns), so by default the cursor stops in a blank
//     column, said as any empty cell is (medium-low confidence: Apple
//     doesn't say whether "table" is its own entry in Additional options).
//     A table the cursor walked into with VO-Right (the page's
//     groups entered automatically) is walked on through and out of the same
//     way, cell by cell, its caption and rows no stops (voTableCaption,
//     voPassedRow).
//   - VO-Home / VO-End go to the table's first / last cell; VO-Command-Y /
//     VO-Command-Shift-Y to the same row of the next / previous column.
//   - Interacting with a table (VO-Shift-Down) lands on its first cell, and
//     stopping (VO-Shift-Up) from a cell goes back to the table.
//   - VO-R says the cell's row header, VO-R-R reads the row from the cursor
//     to its end; VO-C says its column header, VO-C-C reads the column from
//     the cursor down; VO-Shift-T says its row and column numbers,
//     VO-Shift-T-T the table's dimensions (preset's VoiceOver table words).
//
// A cell reached, header cells included, is spoken in the VoiceOver
// cursor's table wording (preset.VoiceOverOptions.Cursor): "row R of N" and
// its row's header when the row changed since the cell VoiceOver spoke
// before, its column's header when the column changed, its content, then
// "column C of M" when the column changed. The places, headers and counts
// are those Chromium gives VoiceOver (AXRowIndexRange,
// AXColumnHeaderUIElements, AXRowCount, …), the grid focus speech reads
// (tableInfoOf).

// voGridCell is a table cell as the VoiceOver cursor moves through it: its
// item in the cursor's tree, its place, and whether nothing is in it.
type voGridCell struct {
	node  int
	place preset.BrowseTableCell
	blank bool
}

// voGrid is a table's cells, by the slots of its grid they cover.
type voGrid struct {
	cells []voGridCell
	// at is the cell (its index in cells) covering each slot, (row,
	// column) of the grid from 1.
	at            map[[2]int]int
	rows, columns int
	// blankColumn is set for a column no cell with something in it covers.
	blankColumn map[int]bool
}

// newVoGrid lays cells out in their table's grid (GridRow, GridColumn and
// spans); a slot two cells claim is the first's in reading order.
func newVoGrid(cells []voGridCell) *voGrid {
	slices.SortStableFunc(cells, func(x, y voGridCell) int {
		if x.place.GridRow != y.place.GridRow {
			return x.place.GridRow - y.place.GridRow
		}
		return x.place.GridColumn - y.place.GridColumn
	})
	g := &voGrid{cells: cells, at: map[[2]int]int{}, blankColumn: map[int]bool{}}
	filled := map[int]bool{}
	for i, c := range cells {
		p := c.place
		for r := p.GridRow; r < p.GridRow+max(p.RowSpan, 1); r++ {
			for col := p.GridColumn; col < p.GridColumn+max(p.ColumnSpan, 1); col++ {
				if _, taken := g.at[[2]int{r, col}]; !taken {
					g.at[[2]int{r, col}] = i
				}
				g.rows, g.columns = max(g.rows, r), max(g.columns, col)
				if !c.blank {
					filled[col] = true
				}
			}
		}
	}
	for col := 1; col <= g.columns; col++ {
		if !filled[col] {
			g.blankColumn[col] = true
		}
	}
	return g
}

// cellAt is the cell covering slot (r, c), -1 for none.
func (g *voGrid) cellAt(r, c int) int {
	if i, ok := g.at[[2]int{r, c}]; ok {
		return i
	}
	return -1
}

// indexOf is the cell that is tree item n, -1 for none.
func (g *voGrid) indexOf(n int) int {
	return slices.IndexFunc(g.cells, func(c voGridCell) bool { return c.node == n })
}

// step is the next cell from cell i along its row (dc 1 right, -1 left) or
// its column (dr 1 down, -1 up), passing over empty slots and, when
// skipBlank, blank columns; -1 at the table's edge.
func (g *voGrid) step(i, dr, dc int, skipBlank bool) int {
	p := g.cells[i].place
	r, c := p.GridRow, p.GridColumn
	switch {
	case dc > 0:
		c = p.GridColumn + max(p.ColumnSpan, 1)
	case dc < 0:
		c = p.GridColumn - 1
	case dr > 0:
		r = p.GridRow + max(p.RowSpan, 1)
	case dr < 0:
		r = p.GridRow - 1
	}
	for ; r >= 1 && r <= g.rows && c >= 1 && c <= g.columns; r, c = r+dr, c+dc {
		j := g.cellAt(r, c)
		if j < 0 || j == i || skipBlank && dc != 0 && g.blankColumn[c] {
			continue
		}
		return j
	}
	return -1
}

// corner is the table's first cell (its first slot with one, in reading
// order), or its last; -1 for none.
func (g *voGrid) corner(last bool) int {
	for k := range g.rows * g.columns {
		if last {
			k = g.rows*g.columns - 1 - k
		}
		if i := g.cellAt(k/g.columns+1, k%g.columns+1); i >= 0 {
			return i
		}
	}
	return -1
}

// rest is the cells from cell i to the end of its row (along), or to the
// bottom of its column, each once, in order.
func (g *voGrid) rest(i int, along bool) []int {
	p := g.cells[i].place
	var out []int
	for r, c := p.GridRow, p.GridColumn; r <= g.rows && c <= g.columns; {
		if j := g.cellAt(r, c); j >= 0 && !slices.Contains(out, j) {
			out = append(out, j)
		}
		if along {
			c++
		} else {
			r++
		}
	}
	return out
}

// column is the cells covering cell i's column, from the table's top, each
// once, in order.
func (g *voGrid) column(i int) []int {
	c := g.cells[i].place.GridColumn
	var out []int
	for r := 1; r <= g.rows; r++ {
		if j := g.cellAt(r, c); j >= 0 && !slices.Contains(out, j) {
			out = append(out, j)
		}
	}
	return out
}

// voSortTarget is where VO-Vertical Line takes the VoiceOver cursor from
// cell i of grid g (Apple's VoiceOver guide: "Jump to the sort button in a
// column header", VO-Vertical Line; "Press VO-Vertical Line to jump to the
// sort button in a column header, then press VO-Space bar"): the first
// column header of the cell's column, from the top, with a button in it,
// that button; else with a sort order (aria-sort other than "none"), the
// header itself. -1 for none ("Many tables can't be sorted"). A cell whose
// row has a row header too opens the header menu instead (voHeaderChoices),
// and the key pressed again on the sort button goes back to the cell
// (voTableKey); Apple writes both for tables in general, with app tables in
// mind (low confidence on the web).
func voSortTarget(a *announcer, t *voTree, g *voGrid, i int) int {
	for _, j := range g.column(i) {
		h := g.cells[j].node
		if t.nodes[h].role != "columnheader" {
			continue
		}
		if s := voSortTargetIn(a, t, h); s >= 0 {
			return s
		}
	}
	return -1
}

// voSortTargetIn is header cell h's sort button: the first button inside
// it, else h itself when it has a sort order (aria-sort other than "none");
// -1 for neither.
func voSortTargetIn(a *announcer, t *voTree, h int) int {
	if b := voButtonIn(t, h); b >= 0 {
		return b
	}
	if fe := voElement(a, t, h); fe != nil && fe.Sort != nil {
		return h
	}
	return -1
}

// voHeaderChoice is one entry of VO-Vertical Line's header menu: a header
// cell (its backendDOMNodeId), said by its text and its role.
type voHeaderChoice struct {
	backend    int
	text, role string
}

// voHeaderChoices is VO-Vertical Line's header menu for cell i of grid g,
// nil when the cell's row has no row header or its column no column header.
// Apple's VoiceOver guide (Navigate tables): "If a row header also exists,
// pressing VO-Vertical Line displays a menu where you choose a column or row
// header ... Press VO-Right Arrow until you hear the header you want, then
// press the Space bar"; the navigation commands table: "If the table also
// has a row header, a menu appears". Its entries are the column header
// (the first of the cell's column, from the top, with a sort button, else
// the first) then the row header (the same along the cell's row, from the
// left), each said by its text and its role word ("column header", "row
// header").
func voHeaderChoices(a *announcer, t *voTree, g *voGrid, i int) []voHeaderChoice {
	pick := func(cells []int, role string) int {
		first := -1
		for _, j := range cells {
			h := g.cells[j].node
			if t.nodes[h].role != role || t.nodes[h].backend == 0 {
				continue
			}
			if first < 0 {
				first = h
			}
			if voSortTargetIn(a, t, h) >= 0 {
				return h
			}
		}
		return first
	}
	var row []int
	for c := 1; c <= g.columns; c++ {
		if j := g.cellAt(g.cells[i].place.GridRow, c); j >= 0 && !slices.Contains(row, j) {
			row = append(row, j)
		}
	}
	// The row header first: most tables have none, and picking the column
	// header costs CDP round trips per candidate.
	rh := pick(row, "rowheader")
	if rh < 0 {
		return nil
	}
	col := pick(g.column(i), "columnheader")
	if col < 0 {
		return nil
	}
	choice := func(h int, word string) voHeaderChoice {
		if w := voRoleWords(a, t, h); w != "" {
			word = w
		}
		return voHeaderChoice{backend: t.nodes[h].backend, text: voItemText(t, h), role: word}
	}
	return []voHeaderChoice{choice(col, "column header"), choice(rh, "row header")}
}

// voSayHeaderChoice says the header menu's selected entry: its text, then
// its role.
func voSayHeaderChoice(a *announcer, m *voMenu) {
	h := m.headers[m.sel]
	sayVO(a, h.text, h.role)
}

// voHeaderMenuName names the header menu in a result.
const voHeaderMenuName = "VoiceOver's header menu"

// voHeaderMenuKey handles k while VO-Vertical Line's header menu is open:
// as VoiceOver's other menus, it takes every key. VO-Right / VO-Left move
// through its entries (no wrap, nothing said at its end); Space or Return,
// with or without VO, close it and move the VoiceOver cursor to the chosen
// header's sort button, as VO-Vertical Line does (voTableKey, with
// cur.sortPick); Escape or Fn-Tab close it, the cursor staying.
func voHeaderMenuKey(a *announcer, k key) (string, error) {
	m := a.vo.menu
	others := k.ctrl || k.alt || k.meta || k.cmd || k.nvda || k.shift
	switch {
	case (k.base == "Escape" && !others && !k.vo) || (k.fn && k.base == "Tab"):
		a.vo.menu = nil
		return voHeaderMenuName + " closed; the VoiceOver cursor stayed on its cell.", nil
	case (k.base == "ArrowRight" || k.base == "ArrowLeft") && k.vo && !others && !k.fn:
		step := 1
		if k.base == "ArrowLeft" {
			step = -1
		}
		if m.sel+step < 0 || m.sel+step >= len(m.headers) {
			return voHeaderMenuName + ": no header that way; the selection stayed and nothing was said.", nil
		}
		m.sel += step
		voSayHeaderChoice(a, m)
		return fmt.Sprintf("%s selected the %s %q (Space goes to its sort button).", voHeaderMenuName, m.headers[m.sel].role, m.headers[m.sel].text), nil
	case (k.base == "Space" || k.base == "Enter" || k.base == "NumpadEnter") && !others && !k.fn:
		a.vo.menu = nil
		cur := voCursorOf(a)
		cur.sortPick = m.headers[m.sel].backend
		defer func() { cur.sortPick = 0 }()
		msg, err := voCursorKey(a, key{base: "|", vo: true})
		if msg == nil {
			return "", err
		}
		return voHeaderMenuName + " closed. " + *msg, err
	}
	return voHeaderMenuName + " is open: that key does nothing there, and it reached neither the page nor NVDA (VO+ArrowRight / VO+ArrowLeft move, Space chooses, Escape closes it).", nil
}

// voInTableBeforeFocus has focus speech go on, as the VoiceOver cursor
// moves focus onto tree node n inside a header cell (the sort button
// VO-Vertical Line jumps to), from inside n's containers down to its table,
// which the cursor is already in: VoiceOver enters only the header (its
// name, role and sort) before the button. NVDA's previous element is
// untouched; the caller clears it after the move.
func voInTableBeforeFocus(a *announcer, t *voTree, n int) {
	if !t.nodes[n].focusable || slices.Contains(cellRoles, t.nodes[n].role) {
		return // a header cell itself: moveTo's voCellBeforeFocus
	}
	var ctx []preset.ContextItem
	voElementWith(a, t, n, func(_ string, fe *preset.FocusedElement) { ctx = fe.Context })
	for i := len(ctx) - 1; i >= 0; i-- {
		if slices.Contains(tableRoles, ctx[i].Role) {
			a.voCellPrev = &preset.FocusedElement{Context: slices.Clone(ctx[:i+1])}
			return
		}
	}
}

// voSayHeaderIfFocused says the header (name, role, sort) before the sort
// button n when focus is on it already, as it sounds when focus enters it:
// a cell that takes no focus left it there. Said as the cursor's move, not
// focus (NVDA hears no focus move).
func voSayHeaderIfFocused(a *announcer, t *voTree, n, header int) {
	f := voFocused(a)
	if f == nil || f.NodeID != t.nodes[n].backend || header < 0 || header == n {
		return
	}
	words := []string{voItemText(t, header)}
	if w := voRoleWords(a, t, header); w != "" {
		words = append(words, w)
	}
	if fe := voElement(a, t, header); fe != nil && fe.Sort != nil {
		if w := map[string]string{"ascending": "sort up", "descending": "sort down"}[*fe.Sort]; w != "" {
			words = append(words, w)
		}
	}
	sayVO(a, words...)
}

// voButtonIn is the first button inside tree node n (not n itself), in
// reading order; -1 for none.
func voButtonIn(t *voTree, n int) int {
	for _, c := range t.nodes[n].children {
		if !t.nodes[c].ignored && t.nodes[c].role == "button" {
			return c
		}
		if b := voButtonIn(t, c); b >= 0 {
			return b
		}
	}
	return -1
}

// voTableOf is the table tree node n is a cell of (its innermost ancestor
// with a table role), -1 when it isn't a table cell.
func voTableOf(t *voTree, n int) int {
	if n < 0 || t.nodes[n].ignored || !slices.Contains(cellRoles, t.nodes[n].role) {
		return -1
	}
	for p := t.nodes[n].parent; p >= 0; p = t.nodes[p].parent {
		if !t.nodes[p].ignored && slices.Contains(tableRoles, t.nodes[p].role) {
			return p
		}
	}
	return -1
}

// voGridOf is table tree node table's grid, its cells the VoiceOver
// cursor's items; nil when it can't be read or has no cells.
func voGridOf(a *announcer, t *voTree, table int) *voGrid {
	if table < 0 || t.nodes[table].backend == 0 {
		return nil
	}
	info := tableInfoOf(a.cdp, t.nodes[table].backend)
	if info == nil {
		return nil
	}
	var cells []voGridCell
	for backend, place := range info.places {
		n, ok := t.byBackend[backend]
		if !ok || voTableOf(t, n) != table || place.GridRow < 1 || place.GridColumn < 1 {
			continue
		}
		if it, _ := voLocate(t, n); it != n {
			continue
		}
		cells = append(cells, voGridCell{node: n, place: *place, blank: voItemText(t, n) == "" && !voHasInner(t, n)})
	}
	if len(cells) == 0 {
		return nil
	}
	return newVoGrid(cells)
}

// voCellPlace is where tree item n is in its table, as focus speech has
// it; nil when it isn't a table cell.
func voCellPlace(a *announcer, t *voTree, n int) *preset.BrowseTableCell {
	table := voTableOf(t, n)
	if table < 0 || t.nodes[table].backend == 0 || t.nodes[n].backend == 0 {
		return nil
	}
	info := tableInfoOf(a.cdp, t.nodes[table].backend)
	if info == nil || info.places[t.nodes[n].backend] == nil {
		return nil
	}
	p := *info.places[t.nodes[n].backend]
	return &p
}

// voCellBeforeFocus has focus speech go on from before, the cell (or
// header) VoiceOver's cursor spoke last, when the cursor moving onto cell
// item n (at place) is about to move focus there: VoiceOver says the header
// that changed since the cell it spoke, whether focus or its cursor reached
// that one, and nothing of the containers its cursor is already in
// (voCellContext), whether anything was focused before or not. It gives
// back what undoes it, for when focus didn't move. NVDA's previous element
// is untouched.
func voCellBeforeFocus(a *announcer, t *voTree, n int, before, place *preset.BrowseTableCell) func() {
	node := t.nodes[n]
	if before == nil || place == nil || !node.focusable || node.backend == 0 || voFocusID(a) == node.backend {
		return func() {}
	}
	var cp preset.FocusedElement
	if prev := a.last; prev != nil {
		if a.voFor != nil && a.voFor == a.last && a.voLast != nil {
			prev = a.voLast
		}
		cp = *prev
	}
	cp.ActiveDescendant, cp.TableCell = nil, before
	a.voCellPrev = &cp
	return func() { a.voCellPrev = nil }
}

// voCellContext is prev, voCellBeforeFocus's stand-in for the cell the
// VoiceOver cursor spoke last, as VoiceOver's previous element for fe, the
// cell the cursor moved focus onto: in the same table, it is inside fe's
// containers down to that table, as the cursor was, so focus speech enters
// none of them again.
func voCellContext(prev, fe *preset.FocusedElement) *preset.FocusedElement {
	if fe == nil || fe.TableCell == nil || prev.TableCell == nil || fe.TableCell.Table == 0 || prev.TableCell.Table != fe.TableCell.Table {
		return prev
	}
	for i := len(fe.Context) - 1; i >= 0; i-- {
		if slices.Contains(tableRoles, fe.Context[i].Role) {
			cp := *prev
			cp.Context = fe.Context[:i+1]
			return &cp
		}
	}
	return prev
}

// voTableKey handles VO key k when it is one of VoiceOver's table commands
// (above) where the cursor is, item (-1 for none) inside the groups stack,
// moveTo moving the cursor (voCursorKey's): it reports whether it was, and
// what to report back. Outside a table, VO-C is left to the text commands.
func voTableKey(a *announcer, t *voTree, k key, item int, stack []int, cur *voCursor, moveTo func(int) error) (*string, bool, error) {
	handled := func(s string) (*string, bool, error) { return &s, true, nil }
	plain := !k.shift && !k.ctrl && !k.alt && !k.meta && !k.cmd && !k.fn && !k.nvda
	shiftOnly := k.shift && !k.ctrl && !k.alt && !k.meta && !k.cmd && !k.fn && !k.nvda
	cmdY := (k.cmd || k.meta) && !k.ctrl && !k.alt && !k.fn && !k.nvda && k.base == "y"

	// Interacting with a table lands on its first cell.
	if shiftOnly && k.base == "ArrowDown" && item >= 0 && slices.Contains(tableRoles, t.nodes[item].role) && voTreeKind(t, item) == voGroup {
		g := voGridOf(a, t, item)
		if g == nil {
			return nil, false, nil
		}
		sayVO(a, voSoundInteract) // before moveTo, which notes the cell's hint
		if err := moveTo(g.cells[g.corner(false)].node); err != nil {
			return nil, true, err
		}
		cur.table = t.nodes[item].id
		return handled("VoiceOver is interacting with the table, on its first cell: VO+ArrowRight / VO+ArrowLeft move along the row, VO+ArrowDown / VO+ArrowUp down and up the column, VO+Shift+ArrowUp stops interacting. " + voHandled)
	}

	if a.vo != nil && a.vo.textCommand && plain && k.base == "c" {
		return nil, false, nil
	}
	// VO-Vertical Line ("VO+|"; with Shift it is the page's statistics).
	sortKey := plain && k.base == "|"
	// Pressed again with the cursor still on the sort button it moved to,
	// or that button's header, it goes back to the cell it left (Apple:
	// "When you're done sorting columns, press VO-Vertical Line"), said as
	// the table cursor says a cell, focus following when the cell takes it.
	if sortKey && cur.sortFrom != 0 && cur.sortPick == 0 && item >= 0 && t.nodes[item].backend != 0 &&
		(t.nodes[item].backend == cur.sortButton || t.nodes[item].backend == cur.sortHeader) {
		if n, ok := t.byBackend[cur.sortFrom]; ok {
			if cell, _ := voLocate(t, n); cell >= 0 {
				was := cur.sortTable
				if h, ok := t.byBackend[cur.sortHeader]; ok {
					// The cell says what changed since the header the
					// cursor is on, as a move from that header does.
					cur.cell = voCellPlace(a, t, h)
				}
				if err := moveTo(cell); err != nil {
					return nil, true, err
				}
				cur.table = was
				return handled("VoiceOver moved its cursor back to the cell VO+| left (focus too, when it can take focus). " + voHandled)
			}
		}
	}
	table := voTableOf(t, item)
	if cur.table != "" && (table < 0 || t.nodes[table].id != cur.table) {
		cur.table = "" // the cursor has left the table it interacted with
	}
	// interacting is set while VoiceOver is interacting with the cell's
	// table; walked into with VO-Right, VO-Right / VO-Left walk on.
	interacting := cur.table != ""
	var g *voGrid
	i := -1
	if table >= 0 {
		if g = voGridOf(a, t, table); g != nil {
			i = g.indexOf(item)
		}
	}
	if sortKey {
		target, header, what := -1, -1, "the column header of its column"
		switch {
		case cur.sortPick != 0:
			// The header the header menu chose (voHeaderMenuKey).
			if h, ok := t.byBackend[cur.sortPick]; ok && i >= 0 {
				header, target = h, voSortTargetIn(a, t, h)
				what = "the " + map[bool]string{true: "row", false: "column"}[t.nodes[h].role == "rowheader"] + " header chosen"
			}
		case i >= 0:
			if choices := voHeaderChoices(a, t, g, i); choices != nil {
				// The cell's row has a row header too: the header menu.
				// Apple prints no words for its title (voWords'
				// "headerMenu", low confidence).
				m := &voMenu{url: a.page.URL(), headers: choices, lists: []voList{{name: voWords["headerMenu"]}}}
				a.vo.menu = m
				sayVO(a, m.lists[0].name)
				voSayHeaderChoice(a, m)
				return handled(fmt.Sprintf("The cell's row has a row header too, so VoiceOver opened its header menu, on the column header %q: VO+ArrowRight / VO+ArrowLeft move between the column header and the row header %q, Space (or Return) goes to the chosen header's sort button, Escape closes it, the cursor staying. Keys go to it, not the page or NVDA. ", choices[0].text, choices[1].text) + voHandled)
			}
			target = voSortTarget(a, t, g, i)
		}
		if target < 0 {
			sayVO(a, voSoundNotFound)
			return handled("VoiceOver found no sort button in " + what + " (" + voSoundPhrase(a, "it plays a sound and says nothing", "it says nothing") + "): its cursor stayed. " + voHandled)
		}
		if header < 0 {
			header = target
			for p := target; p >= 0; p = t.nodes[p].parent {
				if slices.Contains(cellRoles, t.nodes[p].role) {
					header = p
					break
				}
			}
		}
		from, was := t.nodes[item].backend, cur.table
		voInTableBeforeFocus(a, t, target)
		if item != header {
			voSayHeaderIfFocused(a, t, target, header) // the cursor comes from outside the header
		}
		err := moveTo(target)
		a.voCellPrev = nil // focus speech took it, or focus didn't move
		if err != nil {
			return nil, true, err
		}
		cur.sortButton, cur.sortHeader, cur.sortFrom, cur.sortTable = t.nodes[target].backend, t.nodes[header].backend, from, was
		return handled("VoiceOver moved its cursor to the sort button in " + what + " (VO+Space presses it; VO+| again goes back to the cell). " + voHandled)
	}
	if i < 0 {
		// Off a table's cells VO-Up / VO-Down move by line (voCursorKey).
		switch {
		case cmdY || plain && k.base == "r" || shiftOnly && k.base == "t":
			return handled("The VoiceOver cursor isn't on a table cell: this table command did nothing (VO+R, VO+C as a header, VO+Shift+T and VO+Command+Y work in a table's cells). " + voHandled)
		}
		return nil, false, nil
	}
	place := g.cells[i].place
	move := func(j int, edge string) (*string, bool, error) {
		if j < 0 {
			sayVO(a, voSoundBoundary)
			return handled("The VoiceOver cursor is at " + edge + ": it didn't move (" + voSoundPhrase(a, "VoiceOver plays its boundary sound", "VoiceOver says nothing") + "). " + voHandled)
		}
		if err := moveTo(g.cells[j].node); err != nil {
			return nil, true, err
		}
		return handled(voHandled)
	}
	read := func(cells []int) []string {
		var out []string
		for _, j := range cells {
			if s := voItemText(t, g.cells[j].node); s != "" {
				out = append(out, s)
			}
		}
		return out
	}
	switch {
	case shiftOnly && k.base == "ArrowUp" && slices.Contains(stack, table):
		sayVO(a, voSoundStopInteracting)
		voSetItem(cur, t, table)
		cur.cell, cur.table = nil, ""
		if _, err := voFocus(a, t, table); err != nil {
			return nil, true, err
		}
		if w := voRoleWords(a, t, table); w != "" {
			sayVOOwn(a, "out of "+w)
		}
		return handled(voHandled)
	case plain && k.base == "ArrowRight" && interacting:
		return move(g.step(i, 0, 1, voSkipBlankColumns(a.voText, a.voControls)), "the last cell of its row, the table's edge")
	case plain && k.base == "ArrowLeft" && interacting:
		return move(g.step(i, 0, -1, voSkipBlankColumns(a.voText, a.voControls)), "the first cell of its row, the table's edge")
	case plain && k.base == "ArrowDown":
		return move(g.step(i, 1, 0, false), "the bottom of its column, the table's edge")
	case plain && k.base == "ArrowUp":
		return move(g.step(i, -1, 0, false), "the top of its column, the table's edge")
	case plain && (k.base == "Home" || k.base == "End"):
		j := g.corner(k.base == "End")
		if j == i {
			j = -1
		}
		return move(j, map[bool]string{true: "the table's last cell", false: "the table's first cell"}[k.base == "End"])
	case cmdY && !k.shift:
		return move(g.step(i, 0, 1, false), "the table's last column")
	case cmdY:
		return move(g.step(i, 0, -1, false), "the table's first column")
	case plain && k.base == "r" && cur.repeats%2 == 1:
		sayVO(a, read(g.rest(i, true))...)
		return handled("VoiceOver read the row from the VoiceOver cursor to its end; the cursor stayed. " + voHandled)
	case plain && k.base == "r":
		h := preset.VoiceOverRowHeader(place)
		if len(h) == 0 {
			return handled("This cell's row has no header: VoiceOver said nothing. " + voHandled)
		}
		sayVO(a, h...)
		return handled("VoiceOver said the cell's row header (VO+R again reads the row from the cursor). " + voHandled)
	case plain && k.base == "c" && cur.repeats%2 == 1:
		sayVO(a, read(g.rest(i, false))...)
		return handled("VoiceOver read the column from the VoiceOver cursor down; the cursor stayed. " + voHandled)
	case plain && k.base == "c":
		h := preset.VoiceOverColumnHeader(place)
		if len(h) == 0 {
			return handled("This cell's column has no header: VoiceOver said nothing. " + voHandled)
		}
		sayVO(a, h...)
		return handled("VoiceOver said the cell's column header (VO+C again reads the column down from the cursor). " + voHandled)
	case shiftOnly && k.base == "t" && cur.repeats%2 == 1:
		sayVOOwn(a, preset.VoiceOverTableSize(place))
		return handled("VoiceOver said the table's dimensions. " + voHandled)
	case shiftOnly && k.base == "t":
		sayVOOwn(a, preset.VoiceOverCellCoords(place))
		return handled("VoiceOver said the cell's row and column numbers (VO+Shift+T again says the table's dimensions). " + voHandled)
	}
	return nil, false, nil
}
