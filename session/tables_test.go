package session

import (
	"reflect"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// tableBuffer is a buffer of one table:
//
//	| Name (th)          | Score (th, colspan 2) |
//	| Ann (th, rowspan 2) | 1                    | 2 |
//	|                     | 3                    | 4 |
//
// Its cells are table cells (display table-cell, so lines of their own).
func tableBuffer(t *testing.T, dom pageDOM) *vbuf {
	t.Helper()
	nodes := []cdpAXNode{
		axn("1", "", "RootWebArea", true, "", "2"),
		axn("2", "1", "table", false, "", "3", "6", "10"),
		axn("3", "2", "row", false, "", "4", "5"),
		axn("4", "3", "columnheader", false, "Name", "41"),
		axn("41", "4", "StaticText", true, "Name"),
		axn("5", "3", "columnheader", false, "Score", "51"),
		axn("51", "5", "StaticText", true, "Score"),
		axn("6", "2", "row", false, "", "7", "8", "9"),
		axn("7", "6", "rowheader", false, "Ann", "71"),
		axn("71", "7", "StaticText", true, "Ann"),
		axn("8", "6", "cell", false, "", "81"),
		axn("81", "8", "StaticText", true, "1"),
		axn("9", "6", "cell", false, "", "91"),
		axn("91", "9", "StaticText", true, "2"),
		axn("10", "2", "row", false, "", "11", "12"),
		axn("11", "10", "cell", false, "", "111"),
		axn("111", "11", "StaticText", true, "3"),
		axn("12", "10", "cell", false, "", "121"),
		axn("121", "12", "StaticText", true, "4"),
	}
	display := map[int]string{2: "table"}
	for i := range nodes {
		nodes[i].BackendNodeID = i + 1
		if r := nodes[i].Role.Value; r == "columnheader" || r == "rowheader" || r == "cell" {
			display[i+1] = "table-cell"
		}
		if nodes[i].Role.Value == "row" {
			display[i+1] = "table-row"
		}
	}
	dom.display = display
	if dom.table == nil {
		dom.table = map[int]map[string]string{}
	}
	if dom.cellTag == nil {
		dom.cellTag = map[int]bool{}
	}
	// The th and td elements: Score spans two columns, Ann two rows.
	for _, id := range []int{4, 6, 9, 11, 13, 16, 18} {
		dom.cellTag[id] = true
	}
	dom.table[6] = map[string]string{"colspan": "2"}
	dom.table[9] = map[string]string{"rowspan": "2"}
	return vbufFromNodes(nodes, dom, nil)
}

// Chromium's grid: each cell in the first free column of its row, spanning
// its rowspan and colspan; headers head the columns and rows they span.
// Under Ann, spanning rows 2 and 3, row 3's cells are ARIA columns 1 and 2
// (see ariaColumns).
func TestTableGrid(t *testing.T) {
	buf := tableBuffer(t, pageDOM{})
	table := buf.nodes[1].field
	if table.Rows != 3 || table.Columns != 3 {
		t.Errorf("table %d rows, %d columns, want 3, 3", table.Rows, table.Columns)
	}
	for _, c := range []struct {
		node int
		want preset.BrowseTableCell
	}{
		{3, preset.BrowseTableCell{Table: 2, Row: 1, Column: 1, RowSpan: 1, ColumnSpan: 1}},
		{5, preset.BrowseTableCell{Table: 2, Row: 1, Column: 2, RowSpan: 1, ColumnSpan: 2}},
		{8, preset.BrowseTableCell{Table: 2, Row: 2, Column: 1, RowSpan: 2, ColumnSpan: 1, ColumnHeaders: "Name"}},
		{10, preset.BrowseTableCell{Table: 2, Row: 2, Column: 2, RowSpan: 1, ColumnSpan: 1, RowHeaders: "Ann", ColumnHeaders: "Score"}},
		{12, preset.BrowseTableCell{Table: 2, Row: 2, Column: 3, RowSpan: 1, ColumnSpan: 1, RowHeaders: "Ann", ColumnHeaders: "Score"}},
		{15, preset.BrowseTableCell{Table: 2, Row: 3, Column: 2, AriaColumn: 1, RowSpan: 1, ColumnSpan: 1, RowHeaders: "Ann", ColumnHeaders: "Score"}},
		{17, preset.BrowseTableCell{Table: 2, Row: 3, Column: 3, AriaColumn: 2, RowSpan: 1, ColumnSpan: 1, RowHeaders: "Ann", ColumnHeaders: "Score"}},
	} {
		got := buf.nodes[c.node].field.Cell
		c.want.GridRow, c.want.GridColumn = c.want.Row, c.want.Column // no aria-rowindex / aria-colindex here
		if c.want.AriaColumn == 0 {
			c.want.AriaColumn = c.want.Column
		}
		if got == nil || *got != c.want {
			t.Errorf("node %d cell = %+v, want %+v", c.node, got, c.want)
		}
		if cat := buf.nodes[c.node].cat; cat != preset.BrowseCell {
			t.Errorf("node %d category = %v, want a cell", c.node, cat)
		}
	}
}

// Reading the table line by line: the table, then each cell's row when it
// changed and its column when it changed, with its headers and spans.
func TestTableLines(t *testing.T) {
	buf := tableBuffer(t, pageDOM{})
	var cs preset.NVDATableCellState
	var stack []int
	var got [][]string
	for _, l := range buf.lines {
		var items []string
		items, stack = speakSegs(nil, buf, l.segs, stack, preset.BrowseCaret, &cs)
		got = append(got, items)
	}
	want := [][]string{
		{"table", "with 3 rows and 3 columns", "row 1", "column 1", "Name"},
		{"column 2", "through 3", "Score"},
		{"row 2", "through 3", "Name", "column 1", "Ann"},
		{"Ann", "row 2", "Score", "column 2", "1"},
		{"Score", "column 3", "2"},
		// Under Ann (rows 2 and 3), Chromium's ARIA column, which NVDA says,
		// is one less than the grid column (see ariaColumns).
		{"Ann", "row 3", "Score", "column 1", "3"},
		{"Score", "column 2", "4"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("lines =\n%q\nwant\n%q", got, want)
	}
}

// aria-rowindex (on the row) and aria-colindex give the numbers NVDA says,
// aria-rowcount the table's rows.
func TestTableAriaIndexes(t *testing.T) {
	dom := pageDOM{table: map[int]map[string]string{
		2:  {"aria-rowcount": "100"},
		8:  {"aria-rowindex": "40"}, // the second row
		16: {"aria-colindex": "7"},
	}}
	buf := tableBuffer(t, dom)
	if got := buf.nodes[1].field.Rows; got != 100 {
		t.Errorf("rows = %d, want 100", got)
	}
	if c := buf.nodes[10].field.Cell; c == nil || c.Row != 40 || c.Column != 2 || c.GridRow != 2 {
		t.Errorf("row 2 cell = %+v, want row 40, column 2", c)
	}
	if c := buf.nodes[15].field.Cell; c == nil || c.Row != 3 || c.Column != 7 {
		t.Errorf("row 3 cell = %+v, want row 3, column 7", c)
	}
}

// HTML's integer parsing for rowspan and colspan.
func TestHTMLInt(t *testing.T) {
	for in, want := range map[string]int{"2": 2, " 3x": 3, "+4": 4, "": 1, "x": 1, "0": 0, "-1": 1} {
		if got := htmlInt(in, 1); got != want {
			t.Errorf("htmlInt(%q) = %d, want %d", in, got, want)
		}
	}
}
