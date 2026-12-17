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
//   - Focus (or the active descendant) landing on a cell or grid cell: its
//     content, then its column's header text when the column changed and
//     its row's when the row changed (since the cell before, in the same
//     table), then its coordinates ("row 2 of 3, column 2 of 2"). With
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
// dimensions, columns first, "3 columns, 3 rows" (tableSizeVoiceOver); "" when a count
// isn't known.
func VoiceOverTableSize(c BrowseTableCell) string {
	return tableSizeVoiceOver("table", c.TableRows, c.TableColumns)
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
