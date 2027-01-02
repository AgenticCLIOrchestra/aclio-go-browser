package session

import (
	"reflect"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// Control+Alt+arrows move by cell on tableBuffer's grid, keeping the column
// a movement down started in through a cell spanning columns, and saying
// "Edge of table" (and the cell again) past the edge; NVDA+Control+Alt+Left
// reads the row without moving the cursor.
func TestTableNavigation(t *testing.T) {
	buf := tableBuffer(t, pageDOM{})
	b := &Browser{}
	a := &announcer{nvda: nvdaOf(b)}
	st := a.nvda
	speakLine(a, buf, 0) // Name
	a.said = nil
	steps := []struct {
		name string
		move tableMove
		axis tableAxis
		want []string
	}{
		{"next column", moveNext, axisColumn, []string{"column 2", "through 3", "Score"}},
		{"next row", moveNext, axisRow, []string{"Ann", "row 2", "Score", "column 2", "1"}},
		// Under Ann, which spans rows 2 and 3, "3" is in grid column 2 but is
		// Chromium's ARIA column 1, the column NVDA says (see ariaColumns).
		{"next row again", moveNext, axisRow, []string{"Ann", "row 3", "Score", "column 1", "3"}},
		{"past the last row", moveNext, axisRow, []string{"Edge of table", "3"}},
		{"previous column", movePrevious, axisColumn, []string{"row 2", "through 3", "Ann"}}, // column 1 again
		{"first row", moveFirst, axisRow, []string{"row 1", "Name"}},
		{"last column", moveLast, axisColumn, []string{"column 2", "through 3", "Score"}},
	}
	for _, s := range steps {
		a.said = nil
		tableMoveKey(a, buf, s.move, s.axis)
		if got := preset.NVDASaid(a.said); !reflect.DeepEqual(got, s.want) {
			t.Errorf("%s: %q, want %q", s.name, got, s.want)
		}
	}
	line, offset := st.line, st.offset
	a.said = nil
	tableReadKey(a, buf, axisColumn, true)
	if got, want := preset.NVDASaid(a.said), []string{"column 1", "Name", "column 2", "through 3", "Score"}; !reflect.DeepEqual(got, want) {
		t.Errorf("reading the row: %q, want %q", got, want)
	}
	if st.line != line || st.offset != offset {
		t.Errorf("reading the row moved the cursor to %d:%d", st.line, st.offset)
	}
	// The keys, which a rich text editor takes in focus mode too: Control+Alt
	// with the arrows, Page Up / Page Down and Home / End; NVDA+Control+Alt
	// with the arrows.
	for _, c := range []struct {
		k    key
		want bool
	}{
		{key{base: "ArrowDown", ctrl: true, alt: true}, true},
		{key{base: "PageDown", ctrl: true, alt: true}, true},
		{key{base: "End", ctrl: true, alt: true}, true},
		{key{base: "ArrowUp", ctrl: true, alt: true, nvda: true}, true},
		{key{base: "Home", ctrl: true, alt: true, nvda: true}, false},
		{key{base: "ArrowDown", ctrl: true, alt: true, shift: true}, false},
		{key{base: "ArrowDown", ctrl: true}, false},
		{key{base: "ArrowDown", alt: true}, false},
	} {
		if got := tableKey(c.k); got != c.want {
			t.Errorf("tableKey(%+v) = %v, want %v", c.k, got, c.want)
		}
	}
}

// An empty cell is a line of its own, read "blank".
func TestEmptyTableCell(t *testing.T) {
	nodes := []cdpAXNode{
		axn("1", "", "RootWebArea", true, "", "2"),
		axn("2", "1", "table", false, "", "3"),
		axn("3", "2", "row", false, "", "4", "5"),
		axn("4", "3", "cell", false, "", "41"),
		axn("41", "4", "StaticText", true, "A"),
		axn("5", "3", "cell", false, ""),
	}
	for i := range nodes {
		nodes[i].BackendNodeID = i + 1
	}
	buf := vbufFromNodes(nodes, pageDOM{display: map[int]string{4: "table-cell", 6: "table-cell"}}, nil)
	if len(buf.lines) != 2 {
		t.Fatalf("%d lines, want 2", len(buf.lines))
	}
	var cs preset.NVDATableCellState
	if got, _ := speakSegs(nil, buf, buf.lines[1].segs, nil, preset.BrowseCaret, &cs); !reflect.DeepEqual(got, []string{"table", "with 1 row and 2 columns", "row 1", "column 2", "blank"}) {
		t.Errorf("empty cell = %q", got)
	}
}
