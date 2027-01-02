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
	// AriaColumn is its ARIA column index as Chromium computes it
	// (AXTableInfo's aria_col_index, from 1; 0 when not known), which it
	// gives NVDA as the IA2 attribute colindex when it isn't the grid
	// column: the column NVDA says (see nvdaColumn). Under a cell spanning
	// rows it can be less than the grid column. VoiceOver doesn't use it.
	AriaColumn int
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
	// ColumnText and RowText are the cell's aria-colindextext and
	// aria-rowindextext, as Chromium gives them in its IA2 attributes
	// coltext and rowtext (only on a cell or header cell), RowText falling
	// back on its parent's as NVDA's cellCoordsText does; "" for none. NVDA
	// speaks them as the cell's coordinates in object speech only (see
	// cellCoordsTextNVDA): its browse mode buffer never takes them.
	// VoiceOver doesn't use them.
	ColumnText, RowText string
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
	cc := nvdaCell(*c)
	c = &cc
	out, st := cellPlaceNVDA(loc, set, *c, st, c.Row > 0, c.Column > 0, "")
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
// numbers are given at all; with neither, nothing but coordsText is said
// and st stays as it was. coordsText is the cell's coordinates text
// (cellCoordsText, "" for none, as browse mode always has it): when given it
// comes first, the header text still follows as the row or column changed,
// and no row or column number or "through" is said.
func cellPlaceNVDA(loc *nvdalocale.Locale, s NVDASettings, c BrowseTableCell, st NVDATableCellState, row, column bool, coordsText string) ([]string, NVDATableCellState) {
	var out []string
	if s.ReportTableCellCoords && coordsText != "" {
		out = append(out, coordsText)
	}
	if !row && !column {
		// No row or column number, so no table ID either (getObjectSpeech
		// passes _tableID only with one): the state stays as it was.
		return out, st
	}
	coords := s.ReportTableCellCoords && coordsText == ""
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
// With coordinates on, a cell with aria-colindextext or aria-rowindextext
// says its coordinates text (cellCoordsTextNVDA) instead of its numbers,
// even with tables off, which doesn't remove cellCoordsText. numbered
// reports whether a row or column number or the coordinates text is left
// in, which keeps the cell's role unspoken (getPropertiesSpeech's
// silentRolesOnFocus), except that an aria-roledescription is still spoken,
// before the place.
func focusCellNVDA(loc *nvdalocale.Locale, s NVDASettings, e element, st NVDATableCellState) (out []string, numbered bool, after NVDATableCellState) {
	if !cellNVDA(e) {
		return nil, false, st
	}
	cc := nvdaCell(*e.cell)
	c := &cc
	h := s.ReportTableHeaders
	row := c.Row > 0 && s.ReportTables && (s.ReportTableCellCoords || h == NVDATableHeadersRowsAndColumns || h == NVDATableHeadersRows)
	column := c.Column > 0 && s.ReportTables && (s.ReportTableCellCoords || h == NVDATableHeadersRowsAndColumns || h == NVDATableHeadersColumns)
	coordsText := cellCoordsTextNVDA(s, e)
	out, after = cellPlaceNVDA(loc, s, *c, st, row, column, coordsText)
	return out, row || column || coordsText != "", after
}

// cellNVDA reports whether e is a table cell NVDA speaks the place of: an
// unignored cell, grid cell, row header or column header with a place.
func cellNVDA(e element) bool {
	return e.cell != nil && !e.ignored && slices.Contains(cellKindsNVDA, roleOfNVDA(e).kind)
}

// cellCoordsTextNVDA is the coordinates text NVDA speaks for table cell e
// under s (IAccessible's cellCoordsText, which reportTableCellCoords off
// removes): its column text and row text ("B Monday"), the one it lacks
// its column or row number in the table's grid (IAccessibleTableCell's
// columnIndex / rowIndex + 1, not aria-colindex / aria-rowindex: "B 3");
// "" with neither text, coordinates off, or e not a cell.
func cellCoordsTextNVDA(s NVDASettings, e element) string {
	if !s.ReportTableCellCoords || !cellNVDA(e) {
		return ""
	}
	col, row := e.cell.ColumnText, e.cell.RowText
	if col == "" && row == "" {
		return ""
	}
	if col == "" {
		if e.cell.GridColumn < 1 {
			return ""
		}
		col = strconv.Itoa(e.cell.GridColumn)
	}
	if row == "" {
		if e.cell.GridRow < 1 {
			return ""
		}
		row = strconv.Itoa(e.cell.GridRow)
	}
	return col + " " + row
}

// nvdaCell is c with the column NVDA says as its Column: Chromium's ARIA
// column index (AriaColumn) when known, which NVDA takes from the IA2
// attribute colindex, or the cell's grid column, which Chromium gives
// when colindex would be the same (IAccessible's columnNumber, the
// virtual buffer's table-columnnumber-presentational, speech.py
// getPropertiesSpeech).
func nvdaCell(c BrowseTableCell) BrowseTableCell {
	if c.AriaColumn > 0 {
		c.Column = c.AriaColumn
	}
	return c
}
