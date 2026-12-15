package preset

import (
	"slices"
	"strconv"

	"github.com/agenticcliorchestra/aclio-go-browser/nvdalocale"
)

// NVDA's table cells in browse mode, from its source: the cell attributes
// its Chrome virtual buffer takes from IAccessibleTableCell (gecko_ia2's
// fillTableCellInfo_IATable2, the header cells' text from virtualBuffers),
// and what speech says entering a cell (getControlFieldSpeech's table cell
// case and getPropertiesSpeech's row and column numbers, which remember
// the last cell spoken in _speechState). In focus mode, a focused cell's
// place is spoken as part of the object (getObjectSpeech), with the same
// state.

// BrowseTableCell is where a table cell (a cell, grid cell, row header or
// column header) is in its table, as Chromium gives NVDA.
type BrowseTableCell struct {
	// Table identifies the cell's table (its backendDOMNodeId).
	Table int
	// Row and Column are the cell's row and column, from 1: its
	// aria-rowindex / aria-colindex when it has one (NVDA's presentational
	// number), else its place in the table's grid.
	Row, Column int
	// GridRow and GridColumn are its place in the table's grid, from 1,
	// whatever its aria-rowindex / aria-colindex (NVDA's table-rownumber /
	// table-columnnumber): table navigation goes by them.
	GridRow, GridColumn int
	// RowSpan and ColumnSpan are how many rows and columns it spans (1 or
	// more).
	RowSpan, ColumnSpan int
	// RowHeaders and ColumnHeaders are the text of its row's and column's
	// header cells, itself left out, one per line (NVDA's
	// table-rowheadertext / table-columnheadertext; in focus mode, the
	// header cells' accessible names, IAccessibleTableCell's).
	RowHeaders, ColumnHeaders string
	// TableRows and TableColumns are its table's row and column counts
	// (aria-rowcount / aria-colcount when positive, else the grid's), which
	// VoiceOver gives a cell's coordinates against ("row 2 of 5"): set for
	// focus speech (FocusedElement.TableCell), 0 in browse mode. NVDA's
	// speech doesn't use them.
	TableRows, TableColumns int
}

// NVDATableCellState is the cell NVDA spoke last (_speechState's
// oldTableID, oldRowNumber, oldRowSpan, oldColumnNumber, oldColumnSpan): it
// says a cell's row only when the row changed, and its column only when
// the column did. Its zero value is no cell yet.
type NVDATableCellState struct {
	Table, Row, RowSpan, Column, ColumnSpan int
}

// NVDAEnterTable is st once the cursor enters a table ("table with 3 rows
// and 2 columns"): NVDA forgets the table, so the next cell's row and
// column are both spoken, even in the table spoken last.
func NVDAEnterTable(st NVDATableCellState) NVDATableCellState {
	st.Table = 0
	return st
}

// NVDABrowseCell is what NVDA says when the cursor enters cell f in browse
// mode, in loc under settings s (nil for NVDA's defaults), after st, and the
// state after it. The row's header text and "row 2" come when the row
// changed, with "through 4" for a cell spanning rows; then the column's
// header text and "column 3" when the column changed, with "through 5" for
// one spanning columns; a cell spanning both says "through row 4 column 5"
// instead. Its states, aria-current and details follow. A field that isn't
// a cell says nothing, leaving st as it was.
func NVDABrowseCell(loc *nvdalocale.Locale, s *NVDASettings, f BrowseField, st NVDATableCellState) ([]string, NVDATableCellState) {
	set := settingsOrDefaults(s)
	c := f.Cell
	if c == nil || NVDABrowseCategory(&set, f) != BrowseCell {
		return nil, st
	}
	out, st := cellPlaceNVDA(loc, set, *c, st, c.Row > 0, c.Column > 0)
	e := browseElement(f)
	out = append(out, stateWordsNVDA(loc, set, e, roleOfNVDA(e), nvdaSayAll)...)
	out = appendNonEmpty(out, currentNVDA(loc, f.Current))
	return append(out, detailsNVDA(loc, f.BufferDetails)...), st
}

// cellPlaceNVDA is what NVDA says of where cell c is, under s, after st
// (getPropertiesSpeech's table cell part), and the state after it: the
// row's header text and "row 2" ("through 4" for a cell spanning rows)
// when row is set and the row changed, the column's likewise when column
// is set and the column changed, and "through row 4 column 5" for a cell
// spanning both. row and column are whether the cell's row and column
// numbers are given at all; with neither, nothing is said and st stays as
// it was.
func cellPlaceNVDA(loc *nvdalocale.Locale, s NVDASettings, c BrowseTableCell, st NVDATableCellState, row, column bool) ([]string, NVDATableCellState) {
	if !row && !column {
		return nil, st
	}
	coords := s.ReportTableCellCoords
	rowHeaders := s.ReportTableHeaders == NVDATableHeadersRowsAndColumns || s.ReportTableHeaders == NVDATableHeadersRows
	columnHeaders := s.ReportTableHeaders == NVDATableHeadersRowsAndColumns || s.ReportTableHeaders == NVDATableHeadersColumns
	// A span left out with its number counts as 1, as NVDA defaults it.
	rowSpan, columnSpan := 1, 1
	if row {
		rowSpan = max(c.RowSpan, 1)
	}
	if column {
		columnSpan = max(c.ColumnSpan, 1)
	}
	same := c.Table != 0 && c.Table == st.Table
	if c.Table != 0 {
		st.Table = c.Table
	}
	var out []string
	if row && (!same || c.Row != st.Row || rowSpan != st.RowSpan) {
		if rowHeaders {
			out = appendNonEmpty(out, c.RowHeaders)
		}
		if coords {
			out = append(out, nvdalocale.TF(loc, "", "row %s", strconv.Itoa(c.Row)))
			if rowSpan > 1 && columnSpan <= 1 {
				out = append(out, nvdalocale.TNamed(loc, "", "through {endRow}",
					map[string]string{"endRow": strconv.Itoa(c.Row + rowSpan - 1)}))
			}
		}
		st.Row, st.RowSpan = c.Row, rowSpan
	}
	if column && (!same || c.Column != st.Column || columnSpan != st.ColumnSpan) {
		if columnHeaders {
			out = appendNonEmpty(out, c.ColumnHeaders)
		}
		if coords {
			out = append(out, nvdalocale.TF(loc, "", "column %s", strconv.Itoa(c.Column)))
			if columnSpan > 1 && rowSpan <= 1 {
				out = append(out, nvdalocale.TNamed(loc, "", "through {endCol}",
					map[string]string{"endCol": strconv.Itoa(c.Column + columnSpan - 1)}))
			}
		}
		st.Column, st.ColumnSpan = c.Column, columnSpan
	}
	if coords && rowSpan > 1 && columnSpan > 1 {
		out = append(out, nvdalocale.TNamed(loc, "", "through row {row} column {column}", map[string]string{
			"row": strconv.Itoa(c.Row + rowSpan - 1), "column": strconv.Itoa(c.Column + columnSpan - 1)}))
	}
	return out, st
}

// cellKindsNVDA are NVDA's roles of a table cell.
var cellKindsNVDA = []string{"TABLECELL", "TABLEROWHEADER", "TABLECOLUMNHEADER"}

// focusCellNVDA is what NVDA says of where e, a table cell, is as it
// speaks it on focus (getObjectSpeech with OutputReason.FOCUS), under s,
// after st, and the state after it. Its row number and span are left out
// with tables off, or with coordinates off and no row headers reported; its
// column's likewise with no column headers (_objectSpeech_calculateAllowedProps).
// numbered reports whether a row or column number is left in, which keeps
// the cell's role unspoken (getPropertiesSpeech's silentRolesOnFocus).
func focusCellNVDA(loc *nvdalocale.Locale, s NVDASettings, e element, st NVDATableCellState) (out []string, numbered bool, after NVDATableCellState) {
	c := e.cell
	if c == nil || e.ignored || !slices.Contains(cellKindsNVDA, roleOfNVDA(e).kind) {
		return nil, false, st
	}
	h := s.ReportTableHeaders
	row := c.Row > 0 && s.ReportTables && (s.ReportTableCellCoords || h == NVDATableHeadersRowsAndColumns || h == NVDATableHeadersRows)
	column := c.Column > 0 && s.ReportTables && (s.ReportTableCellCoords || h == NVDATableHeadersRowsAndColumns || h == NVDATableHeadersColumns)
	out, after = cellPlaceNVDA(loc, s, *c, st, row, column)
	return out, row || column, after
}
