package preset

import (
	"strconv"

	"github.com/agenticcliorchestra/aclio-go-browser/nvdalocale"
)

// NVDA's table cells in browse mode, from its source: the cell attributes
// its Chrome virtual buffer takes from IAccessibleTableCell (gecko_ia2's
// fillTableCellInfo_IATable2, the header cells' text from virtualBuffers),
// and what speech says entering a cell (getControlFieldSpeech's table cell
// case and getPropertiesSpeech's row and column numbers, which remember
// the last cell spoken in _speechState).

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
	// table-rowheadertext / table-columnheadertext).
	RowHeaders, ColumnHeaders string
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
	out, st := cellCoordsNVDA(loc, set, *c, true, true, st)
	e := browseElement(f)
	out = append(out, stateWordsNVDA(loc, e, roleOfNVDA(e), false)...)
	out = appendNonEmpty(out, currentNVDA(loc, f.Current))
	return append(out, detailsNVDA(loc, f.Details)...), st
}

// cellCoordsNVDA is getPropertiesSpeech's table cell part for cell c under
// set, after st, and the state after it: its row's header text and "row 2"
// when the row changed (with "through 4" for a cell spanning rows), its
// column's header text and "column 3" when the column changed (with
// "through 5"), "through row 4 column 5" for one spanning both; the
// numbers only with reportTableCellCoords, the header texts as
// reportTableHeaders has them. withRow and withColumn are set when the row
// (rowNumber, rowSpan) and the column (columnNumber, columnSpan) are given
// at all: a row or column left out is neither said nor remembered.
func cellCoordsNVDA(loc *nvdalocale.Locale, set NVDASettings, c BrowseTableCell, withRow, withColumn bool, st NVDATableCellState) ([]string, NVDATableCellState) {
	coords := set.ReportTableCellCoords
	rowHeaders := set.ReportTableHeaders == NVDATableHeadersRowsAndColumns || set.ReportTableHeaders == NVDATableHeadersRows
	columnHeaders := set.ReportTableHeaders == NVDATableHeadersRowsAndColumns || set.ReportTableHeaders == NVDATableHeadersColumns
	if !withRow {
		c.Row, c.RowSpan = 0, 0
	}
	if !withColumn {
		c.Column, c.ColumnSpan = 0, 0
	}
	if c.Row <= 0 && c.Column <= 0 {
		return nil, st
	}
	rowSpan, columnSpan := max(c.RowSpan, 1), max(c.ColumnSpan, 1)
	same := c.Table != 0 && c.Table == st.Table
	if c.Table != 0 {
		st.Table = c.Table
	}
	var out []string
	if c.Row > 0 && (!same || c.Row != st.Row || rowSpan != st.RowSpan) {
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
	if c.Column > 0 && (!same || c.Column != st.Column || columnSpan != st.ColumnSpan) {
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
