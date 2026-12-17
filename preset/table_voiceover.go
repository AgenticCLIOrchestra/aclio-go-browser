package preset

import (
	"slices"
	"strconv"
	"strings"
)

// VoiceOver's tables on Chrome. Chromium's Mac mapping gives a table and a
// grid the AXTable role ("table"), a cell and a grid cell AXCell, and gives
// VoiceOver each cell's row and column index ranges (AXRowIndexRange /
// AXColumnIndexRange), its header cells (AXColumnHeaderUIElements /
// AXRowHeaderUIElements) and the table's row and column counts
// (ax_platform_node_cocoa.mm). VoiceOver Utility's Web > Navigation has
// "Speak column and row numbers" on by default (with it off, Preset's
// VoiceOverRowColumnNumbersOff, a cell's coordinates are left out). So, in
// VoiceOver's feed:
//   - Focus entering a table (or landing on one): its name, "table", and its
//     size, columns first ("2 columns, 3 rows").
//   - Focus (or the active descendant, but for a grid's: see
//     gridFocusVoiceOver) landing on a cell or grid cell: its content, then
//     its column's header text when the column changed and its row's when
//     the row changed (since the cell before, in the same table), then its
//     coordinates ("row 2 of 3, column 2 of 2"). With
//     Verbosity > Announcements > "Speak header when navigating across a
//     table row" off (Preset's VoiceOverTableRowHeaderOff; on by default),
//     a cell reached across its row leaves the column header out.
//
// Apple doesn't publish the spoken strings. A table's size, columns first
// ("Revenue by quarter table 3 columns, 3 rows"), is as recorded with real
// VoiceOver on macOS 26.7.3 with Chrome 158 and Safari 26.6.2. A cell's
// coordinates are medium confidence, from bug reports ("Row 2 of 7", WebKit
// bug 235740; "Column 2, row 1", Mozilla bug 1628236). Both are kept in
// tableSizeVoiceOver and cellCoordsVoiceOver so they are easy to correct.

// tableRolesVoiceOver are the roles VoiceOver says a table's size for.
var tableRolesVoiceOver = []string{"table", "grid", "treegrid"}

// cellRolesVoiceOver are the roles VoiceOver gives a table cell's headers
// and coordinates for.
var cellRolesVoiceOver = []string{"cell", "gridcell"}

// tableSizeVoiceOver is a table's size as VoiceOver says it, columns first:
// "2 columns, 3 rows", "1 column, 1 row"; "" when either count is unknown.
func tableSizeVoiceOver(role string, rows, columns int) string {
	if !slices.Contains(tableRolesVoiceOver, role) || rows < 1 || columns < 1 {
		return ""
	}
	return plural(columns, "column", "columns") + ", " + plural(rows, "row", "rows")
}

// cellCoordsVoiceOver is cell c's place as VoiceOver says it with "Speak
// column and row numbers" on: "row 2 of 3, column 2 of 2", "of …" left out
// for a count that isn't known.
func cellCoordsVoiceOver(c BrowseTableCell) string {
	if c.Row < 1 || c.Column < 1 {
		return ""
	}
	of := func(n int) string {
		if n < 1 {
			return ""
		}
		return " of " + strconv.Itoa(n)
	}
	return "row " + strconv.Itoa(c.Row) + of(c.TableRows) + ", column " + strconv.Itoa(c.Column) + of(c.TableColumns)
}

func plural(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return strconv.Itoa(n) + " " + many
}

// cellSpeechVoiceOver is what VoiceOver says of where e, a cell or grid
// cell, is, after its content: its column's header text when the column
// changed since before (the cell spoken before, nil for none) or before was
// in another table, its row's header text likewise, and its coordinates
// when numbers is set (VoiceOver Utility's "Speak column and row numbers",
// Web > Navigation, on by default; VoiceOverOptions.RowColumnNumbersOff).
// With rowHeader unset (Verbosity > Announcements > "Speak header when
// navigating across a table row" off; VoiceOverOptions.TableRowHeaderOff),
// a cell reached across a row, in before's row of the same table, leaves
// out its column's header text; a cell reached from elsewhere still says
// it. Anything else says nothing.
func cellSpeechVoiceOver(e element, before *BrowseTableCell, numbers, rowHeader bool) []string {
	c := e.cell
	if c == nil || e.ignored || !slices.Contains(cellRolesVoiceOver, e.role) {
		return nil
	}
	same := before != nil && c.Table != 0 && before.Table == c.Table
	sameRow := same && c.Row == before.Row && c.RowSpan == before.RowSpan
	var out []string
	if (!same || c.Column != before.Column || c.ColumnSpan != before.ColumnSpan) && (rowHeader || !sameRow) {
		out = appendNonEmpty(out, strings.Split(c.ColumnHeaders, "\n")...)
	}
	if !sameRow {
		out = appendNonEmpty(out, strings.Split(c.RowHeaders, "\n")...)
	}
	if numbers {
		out = appendNonEmpty(out, cellCoordsVoiceOver(*c))
	}
	return out
}

// sortWordsVoiceOver are VoiceOver's words for a row or column header's
// sort direction (AXState.Sort). Chromium gives VoiceOver the direction on
// headers only (NSAccessibilitySortDirectionAttribute:
// AXAscendingSortDirection, AXDescendingSortDirection); a11ysupport.io
// heard VoiceOver (with Safari) say "Title, button, column 2 of 3, sort up"
// for aria-sort="ascending", and nothing for "none". "sort down" follows by
// symmetry; "other" has no direction to say. Low-medium confidence: kept
// here so it is easy to correct. NVDA's own words ("sorted ascending") are
// stateWordsNVDA's.
var sortWordsVoiceOver = map[string]string{"ascending": "sort up", "descending": "sort down"}

// sortSpeechVoiceOver is what VoiceOver says of header e's sort direction,
// after its role and any coordinates: "sort up", "sort down"; "" for none,
// or for anything but a row or column header. A sorted header focus enters
// (the button inside it focused) says it too, after its role.
func sortSpeechVoiceOver(e element) string {
	if e.ignored || e.state.Sort == nil || (e.role != "columnheader" && e.role != "rowheader") {
		return ""
	}
	return sortWordsVoiceOver[*e.state.Sort]
}

// VoiceOver's table commands with the VoiceOver cursor on a cell (Apple's
// VoiceOver guide, interaction commands): VO-R says the cell's row header,
// VO-C its column header, VO-Shift-T its row and column numbers and
// VO-Shift-T-T the table's dimensions, in the words focus speech uses.

// VoiceOverRowHeader is what VO-R says in cell c: its row's header text, a
// header cell an item ("" lines left out); nil for none.
func VoiceOverRowHeader(c BrowseTableCell) []string {
	return appendNonEmpty(nil, strings.Split(c.RowHeaders, "\n")...)
}

// VoiceOverColumnHeader is what VO-C says in cell c: its column's header
// text, a header cell an item; nil for none.
func VoiceOverColumnHeader(c BrowseTableCell) []string {
	return appendNonEmpty(nil, strings.Split(c.ColumnHeaders, "\n")...)
}

// VoiceOverCellCoords is what VO-Shift-T says in cell c: "row 2 of 3,
// column 2 of 3" (cellCoordsVoiceOver); "" when its place isn't known. It is an
// explicit command, so it says them with "Speak column and row numbers" off
// too (medium confidence).
func VoiceOverCellCoords(c BrowseTableCell) string {
	return cellCoordsVoiceOver(c)
}

// VoiceOverTableSize is what VO-Shift-T-T says in cell c: its table's
// dimensions, columns first, "3 columns, 3 rows" (tableSizeVoiceOver); ""
// when a count isn't known.
func VoiceOverTableSize(c BrowseTableCell) string {
	return tableSizeVoiceOver("table", c.TableRows, c.TableColumns)
}

// VoiceOver's focus on a grid's active row or cell. For a grid (or tree grid)
// keeping DOM focus, Chromium's BrowserAccessibilityManagerMac::FireGeneratedEvent
// has no special case for ACTIVE_DESCENDANT_CHANGED, so VoiceOver gets
// NSAccessibilityFocusedUIElementChangedNotification for the new active row
// or cell (browser_accessibility_manager_mac.mm), and reads it as a focused
// row or cell, not with the table navigation wording above. Measured with
// real VoiceOver (macOS 27.2.1) and Chrome, a grid labelled "Scheduled
// exports" (4 rows, 3 columns), rows named by their first cell:
//   - A row: its name, then "row" ("Monthly costs row"); the role always.
//   - A cell: its text, then "column C, row <row name>" ("12 people column
//     2, row Quarterly board pack"): no "of M", the row by its name, and no
//     column header text, even for a sorted or described header.
//   - Then the table's name, "table" and its size, columns first
//     ("Scheduled exports table 3 columns, 4 rows"), unless the previous
//     focus (or active descendant) was a cell of the same grid: said on
//     entering the grid, row → row and row → cell, not cell → cell or
//     cell → row.
//   - Entering the grid, no landmark ("main") and nothing of the grid
//     before the row or cell.
// The same speech for rows wrapped in an unnamed div and rows directly in
// their rowgroup. Not measured: a row with no name (its role alone here), a
// cell with a row header of its own, a tree grid (its role word here, as the
// grid's), and "Speak column and row numbers" off (here the column number is
// left out, the row, said by its name, kept). An active column or row header
// isn't a row or cell: announceElement speaks it, as before.

// gridRolesVoiceOver are the focused roles whose active row or cell
// VoiceOver reads as a focused row or cell (gridFocusVoiceOver).
var gridRolesVoiceOver = []string{"grid", "treegrid"}

// voRowWord is VoiceOver's word for a focused row (AXRow): "row".
const voRowWord = "row"

// gridFocusVoiceOver is what VoiceOver says as cur, a focused grid or tree
// grid, has a new active descendant that is a row or a cell, prev the focus
// before (nil for none); false for anything else. See above.
func gridFocusVoiceOver(cur, prev *FocusedElement, w wording) ([]string, bool) {
	ad := cur.ActiveDescendant
	if ad == nil || ad.Missing || ad.Ignored || ad.VoiceOverSelectMenu != nil || !slices.Contains(gridRolesVoiceOver, deref(cur.Role)) {
		return nil, false
	}
	e := descendantIn(cur, ad)
	var out []string
	switch {
	case e.role == "row":
		out = appendNonEmpty(out, e.name)
		out = append(out, stateWords(e, w)...)
		word := roleWord(e, w)
		if word == "" {
			word = voRowWord
		}
		out = append(out, word)
	case slices.Contains(cellRolesVoiceOver, e.role):
		text := e.name
		if text == "" {
			text = e.text
		}
		out = appendNonEmpty(out, text)
		out = append(out, stateWords(e, w)...)
		out = appendNonEmpty(out, gridCellPlaceVoiceOver(e.cell, ad.Context, !w.noCellNumbers))
	default:
		return nil, false
	}
	if !focusWasCellInVoiceOver(prev, cur.NodeID) {
		grid := elementOf(cur)
		out = appendNonEmpty(out, grid.name, roleWord(grid, w), gridSizeVoiceOver(cur.TableRows, cur.TableColumns))
	}
	return out, true
}

// gridCellPlaceVoiceOver is a focused grid cell's place as VoiceOver says
// it: "column 2, row Quarterly board pack", the column c's (from
// aria-colindex when it has one), the row the name of the nearest row in
// ctx (its ancestors); the column left out when it isn't known or numbers
// is unset, the row when it has no name.
func gridCellPlaceVoiceOver(c *BrowseTableCell, ctx []ContextItem, numbers bool) string {
	var parts []string
	if numbers && c != nil && c.Column > 0 {
		parts = append(parts, "column "+strconv.Itoa(c.Column))
	}
	for i := len(ctx) - 1; i >= 0; i-- {
		if ctx[i].Role == "row" {
			if ctx[i].Name != "" {
				parts = append(parts, voRowWord+" "+ctx[i].Name)
			}
			break
		}
	}
	return strings.Join(parts, ", ")
}

// gridSizeVoiceOver is a focused grid's size as VoiceOver says it after a
// row or cell focus lands on: columns first, "3 columns, 4 rows"; "" when
// either count is unknown.
func gridSizeVoiceOver(rows, columns int) string {
	if rows < 1 || columns < 1 {
		return ""
	}
	return plural(columns, "column", "columns") + ", " + plural(rows, "row", "rows")
}

// focusWasCellInVoiceOver reports whether VoiceOver's focus in fe was a cell
// or grid cell of the table with node ID table: its active descendant when
// it has one, else fe itself. A cell of another table, or one whose table
// isn't known, doesn't count.
func focusWasCellInVoiceOver(fe *FocusedElement, table int) bool {
	c := spokenCellVoiceOver(fe)
	if c == nil || c.Table != table {
		return false
	}
	if ad := fe.ActiveDescendant; ad != nil {
		return slices.Contains(cellRolesVoiceOver, deref(ad.Role))
	}
	return !fe.Ignored && slices.Contains(cellRolesVoiceOver, deref(fe.Role))
}

// spokenCellVoiceOver is the table cell VoiceOver last spoke for fe: its
// active descendant's when it has one, else its own; nil for none.
func spokenCellVoiceOver(fe *FocusedElement) *BrowseTableCell {
	if fe == nil {
		return nil
	}
	if ad := fe.ActiveDescendant; ad != nil {
		if ad.Missing || ad.Ignored {
			return nil
		}
		return ad.TableCell
	}
	return fe.TableCell
}
