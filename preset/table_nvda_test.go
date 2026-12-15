package preset

import (
	"reflect"
	"testing"
)

// A cell says its row and column when they changed, its headers, its spans;
// the settings choose headers and coordinates; a new table speaks both.
func TestNVDABrowseCell(t *testing.T) {
	cell := func(row, col, rs, cs int) BrowseField {
		return BrowseField{Role: "cell", Cell: &BrowseTableCell{Table: 9, Row: row, Column: col, RowSpan: rs, ColumnSpan: cs,
			RowHeaders: "Ann", ColumnHeaders: "Score"}}
	}
	var st NVDATableCellState
	steps := []struct {
		f    BrowseField
		s    *NVDASettings
		want []string
	}{
		{cell(2, 2, 1, 1), nil, []string{"Ann", "row 2", "Score", "column 2"}},
		{cell(2, 3, 1, 1), nil, []string{"Score", "column 3"}},
		{cell(2, 3, 1, 1), nil, nil}, // the same cell again
		{cell(3, 3, 1, 1), nil, []string{"Ann", "row 3"}},
		{cell(4, 1, 2, 1), nil, []string{"Ann", "row 4", "through 5", "Score", "column 1"}},
		{cell(4, 2, 1, 3), nil, []string{"Ann", "row 4", "Score", "column 2", "through 4"}},
		{cell(6, 1, 2, 2), nil, []string{"Ann", "row 6", "Score", "column 1", "through row 7 column 2"}},
		{cell(8, 1, 1, 1), with(func(s *NVDASettings) { s.ReportTableHeaders = NVDATableHeadersOff }), []string{"row 8", "column 1"}}, // the column span changed
		{cell(9, 2, 1, 1), with(func(s *NVDASettings) { s.ReportTableHeaders = NVDATableHeadersColumns }), []string{"row 9", "Score", "column 2"}},
		{cell(10, 3, 1, 1), with(func(s *NVDASettings) { s.ReportTableCellCoords = false }), []string{"Ann", "Score"}},
		{cell(11, 3, 1, 1), with(func(s *NVDASettings) { s.ReportTables = false }), nil},
	}
	for i, s := range steps {
		var got []string
		got, st = NVDABrowseCell(nil, s.s, s.f, st)
		if !reflect.DeepEqual(got, s.want) {
			t.Errorf("%d: %q, want %q", i, got, s.want)
		}
	}
	// Entering a table forgets the last one: the same cell speaks both.
	st = NVDATableCellState{}
	_, st = NVDABrowseCell(nil, nil, cell(2, 2, 1, 1), st)
	if got, _ := NVDABrowseCell(nil, nil, cell(2, 2, 1, 1), NVDAEnterTable(st)); !reflect.DeepEqual(got, []string{"Ann", "row 2", "Score", "column 2"}) {
		t.Errorf("after entering the table: %q", got)
	}
	// A treegrid's cell is a table cell, its treegrid a table container
	// (gecko_ia2's ROLE_SYSTEM_TABLE), its row layout (a tree view item).
	tg := cell(2, 2, 1, 1)
	tg.Role = "gridcell"
	if got, _ := NVDABrowseCell(nil, nil, tg, NVDATableCellState{}); !reflect.DeepEqual(got, []string{"Ann", "row 2", "Score", "column 2"}) {
		t.Errorf("treegrid cell: %q", got)
	}
	for _, c := range []struct {
		f    BrowseField
		want BrowseCategory
	}{
		{tg, BrowseCell},
		{BrowseField{Role: "treegrid", Rows: 2, Columns: 2}, BrowseContainer},
		{BrowseField{Role: "row", InTreeGrid: true}, BrowseLayout},
	} {
		if got := NVDABrowseCategory(nil, c.f); got != c.want {
			t.Errorf("%s category = %v, want %v", c.f.Role, got, c.want)
		}
	}
	// Reading a cell by line never says "not selected" (CARET).
	ns := cell(2, 2, 1, 1)
	ns.Role = "gridcell"
	ns.AXState = AXState{Selected: ptr(false)}
	if got, _ := NVDABrowseCell(nil, nil, ns, NVDATableCellState{}); !reflect.DeepEqual(got, []string{"Ann", "row 2", "Score", "column 2"}) {
		t.Errorf("unselected grid cell: %q", got)
	}
	// A cell with no place in a table is layout.
	if got := NVDABrowseCategory(nil, BrowseField{Role: "cell"}); got != BrowseLayout {
		t.Errorf("cell outside a table = %v, want layout", got)
	}
}
