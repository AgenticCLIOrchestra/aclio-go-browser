package preset

import (
	"reflect"
	"slices"
	"strings"
	"testing"
)

// voCell is a focused cell named name at row, column of a 3 by 2 table
// named "People" (table 100), headed by its column's and row's headers. A
// table, not a grid: a grid's focused cell is read as VoiceOver reads a
// focused cell (gridFocusVoiceOver; see TestAnnounceVoiceOverGridFocusedCell).
func voCell(id, row, column int, name, colHeader, rowHeader string) *FocusedElement {
	return &FocusedElement{Role: ptr("cell"), Name: ptr(name), NodeID: id,
		Context: []ContextItem{{Role: "table", Name: "People", TableRows: 3, TableColumns: 2}, {Role: "row"}},
		TableCell: &BrowseTableCell{Table: 100, Row: row, Column: column, GridRow: row, GridColumn: column,
			RowSpan: 1, ColumnSpan: 1, ColumnHeaders: colHeader, RowHeaders: rowHeader, TableRows: 3, TableColumns: 2}}
}

// The VoiceOver cursor reaching a cell or header cell (the issue's case 24,
// as real VoiceOver with Chrome said it, macOS 27.2.1): "row R of N" and the
// row's header when the row changed since a cell of the same table, the
// column's header when the column changed (not for a column header), the
// text, then "column C of M" when the column changed; no "column header" /
// "row header". "Speak column and row numbers" off leaves the numbers out,
// "Speak header when navigating across a table row" off the column header
// across a row. Focus keeps its own wording.
func TestAnnounceVoiceOverCursorCell(t *testing.T) {
	// cell is the VoiceOver cursor's item (read alone) of role at row,
	// column of a 3 by 3 table, a header row and a row header column.
	cell := func(role string, row, column int, name, colHeader, rowHeader string) *FocusedElement {
		fe := voCell(10*row+column, row, column, name, colHeader, rowHeader)
		fe.Role, fe.Context = ptr(role), nil
		fe.TableCell.TableColumns = 3
		return fe
	}
	at := func(fe *FocusedElement) *FocusedElement { return &FocusedElement{TableCell: fe.TableCell} }
	region := cell("columnheader", 1, 1, "Region", "", "")
	q1 := cell("columnheader", 1, 2, "Q1", "", "")
	q2 := cell("columnheader", 1, 3, "Q2", "", "")
	europe := cell("rowheader", 2, 1, "Europe", "Region", "")
	eu1 := cell("cell", 2, 2, "1,000", "Q1", "Europe")
	america := cell("rowheader", 3, 1, "America", "Region", "")
	am1 := cell("cell", 3, 2, "2,000", "Q1", "America")
	cursor := VoiceOverOptions{Cursor: true}
	for _, c := range []struct {
		name      string
		cur, prev *FocusedElement
		o         VoiceOverOptions
		want      []string
	}{
		{"from the table", region, nil, cursor, []string{"Region", "column 1 of 3"}},
		{"header row", q1, at(region), cursor, []string{"Q1", "column 2 of 3"}},
		{"to the next row", europe, at(q2), cursor, []string{"row 2 of 3", "Region", "Europe", "column 1 of 3"}},
		{"along the row", eu1, at(europe), cursor, []string{"Q1", "1,000", "column 2 of 3"}},
		{"down the column", am1, at(eu1), cursor, []string{"row 3 of 3", "America", "2,000"}},
		{"up to the header row", q1, at(eu1), cursor, []string{"row 1 of 3", "Q1"}},
		{"from another table", eu1, &FocusedElement{TableCell: &BrowseTableCell{Table: 7, Row: 2, Column: 2}}, cursor, []string{"Q1", "1,000", "column 2 of 3"}},
		{"numbers off", america, at(q2), VoiceOverOptions{Cursor: true, RowColumnNumbersOff: true}, []string{"Region", "America"}},
		{"numbers off, down", am1, at(eu1), VoiceOverOptions{Cursor: true, RowColumnNumbersOff: true}, []string{"America", "2,000"}},
		{"header off, along the row", eu1, at(europe), VoiceOverOptions{Cursor: true, TableRowHeaderOff: true}, []string{"1,000", "column 2 of 3"}},
		{"header off, to the next row", europe, at(q2), VoiceOverOptions{Cursor: true, TableRowHeaderOff: true}, []string{"row 2 of 3", "Region", "Europe", "column 1 of 3"}},
		{"focus", eu1, at(europe), VoiceOverOptions{}, []string{"1,000", "Q1", "row 2 of 3, column 2 of 3"}},
		{"focus, header", q1, at(region), VoiceOverOptions{}, []string{"Q1", "column header"}},
	} {
		if got := AnnounceWith(c.cur, c.prev, "", c.o); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
}

// VoiceOver says a table's name, "table" and size as focus enters it, then
// a cell's content, its column header when the column changed, its row
// header when the row changed, and its coordinates.
func TestAnnounceVoiceOverTableCell(t *testing.T) {
	ann := voCell(1, 2, 1, "Ann", "Name", "")
	age := voCell(2, 2, 2, "30", "Age", "Ann")
	bob := voCell(3, 3, 2, "41", "Age", "Bob")
	for _, c := range []struct {
		name      string
		cur, prev *FocusedElement
		want      []string
	}{
		{"into the grid", age, nil, []string{"People", "table", "2 columns, 3 rows", "30", "Age", "Ann", "row 2 of 3, column 2 of 2"}},
		{"next column", age, ann, []string{"30", "Age", "row 2 of 3, column 2 of 2"}},
		{"next row", bob, age, []string{"41", "Bob", "row 3 of 3, column 2 of 2"}},
		{"back", ann, bob, []string{"Ann", "Name", "row 2 of 3, column 1 of 2"}},
	} {
		if got := Announce(c.cur, c.prev, ""); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}

	// aria-colindextext / aria-rowindextext are NVDA's alone: VoiceOver's
	// words don't change with them.
	for _, c := range []struct {
		cur, prev *FocusedElement
	}{{age, nil}, {age, ann}, {bob, age}} {
		cur, prev := *c.cur, c.prev
		cell := *cur.TableCell
		cell.ColumnText, cell.RowText = "B", "Monday"
		cur.TableCell = &cell
		if got, want := Announce(&cur, prev, ""), Announce(c.cur, prev, ""); !reflect.DeepEqual(got, want) {
			t.Errorf("index text, %s: %q, want %q", deref(cur.Name), got, want)
		}
	}

	// Another table's cell says both headers again.
	other := voCell(4, 2, 2, "x", "Age", "Ann")
	other.TableCell.Table = 200
	if got, want := Announce(other, age, ""), []string{"x", "Age", "Ann", "row 2 of 3, column 2 of 2"}; !reflect.DeepEqual(got, want) {
		t.Errorf("another table: %q, want %q", got, want)
	}

	// The VoiceOver cursor's cell before (no element, only its place) says
	// only the header that changed, as focus does; the cursor's item is
	// read alone, without its containers.
	cursorBefore := &FocusedElement{TableCell: age.TableCell}
	alone := *bob
	alone.Context = nil
	if got, want := Announce(&alone, cursorBefore, ""), []string{"41", "Bob", "row 3 of 3, column 2 of 2"}; !reflect.DeepEqual(got, want) {
		t.Errorf("after the cursor's cell: %q, want %q", got, want)
	}

	// "Speak header when navigating across a table row" off: a cell reached
	// across its row (focus, or the VoiceOver cursor's cell before) leaves
	// out its column header; one reached from another row, from outside
	// the table or from another table still says it. NVDA's speech is the
	// same either way.
	noHeader := VoiceOverOptions{TableRowHeaderOff: true}
	ageAlone := *age // the cursor's item, read without its containers
	ageAlone.Context = nil
	for _, c := range []struct {
		name      string
		cur, prev *FocusedElement
		want      []string
	}{
		{"into the grid, header off", age, nil, []string{"People", "table", "2 columns, 3 rows", "30", "Age", "Ann", "row 2 of 3, column 2 of 2"}},
		{"next column, header off", age, ann, []string{"30", "row 2 of 3, column 2 of 2"}},
		{"next row, header off", bob, age, []string{"41", "Bob", "row 3 of 3, column 2 of 2"}},
		{"back, header off", ann, bob, []string{"Ann", "Name", "row 2 of 3, column 1 of 2"}},
		{"another table, header off", other, age, []string{"x", "Age", "Ann", "row 2 of 3, column 2 of 2"}},
		{"after the cursor's cell, header off", &ageAlone, &FocusedElement{TableCell: ann.TableCell}, []string{"30", "row 2 of 3, column 2 of 2"}},
	} {
		if got := AnnounceWith(c.cur, c.prev, "", noHeader); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
	if got, want := AnnounceWith(age, ann, "", VoiceOverOptions{TableRowHeaderOff: true, RowColumnNumbersOff: true}), []string{"30"}; !reflect.DeepEqual(got, want) {
		t.Errorf("next column, header and numbers off: %q, want %q", got, want)
	}
	if on, off := AnnounceAllSinceWith(age, ann, ann, "", VoiceOverOptions{}, nil, nil), AnnounceAllSinceWith(age, ann, ann, "", noHeader, nil, nil); !reflect.DeepEqual(NVDASaid(on), NVDASaid(off)) {
		t.Errorf("NVDA with VoiceOver's header off: %q, want %q", NVDASaid(off), NVDASaid(on))
	}
	if got, want := VoiceOverColumnHeader(*age.TableCell), []string{"Age"}; !reflect.DeepEqual(got, want) {
		t.Errorf("VO-C, header off: %q, want %q", got, want)
	}

	// VoiceOver's table commands in a cell: VO-R, VO-C, VO-Shift-T and
	// VO-Shift-T-T.
	if got, want := VoiceOverRowHeader(*bob.TableCell), []string{"Bob"}; !reflect.DeepEqual(got, want) {
		t.Errorf("VO-R: %q, want %q", got, want)
	}
	if got, want := VoiceOverColumnHeader(BrowseTableCell{ColumnHeaders: "Age\n\nYears"}), []string{"Age", "Years"}; !reflect.DeepEqual(got, want) {
		t.Errorf("VO-C: %q, want %q", got, want)
	}
	if got := VoiceOverRowHeader(*ann.TableCell); got != nil {
		t.Errorf("VO-R with no row header: %q", got)
	}
	if got, want := VoiceOverCellCoords(*bob.TableCell), "row 3 of 3, column 2 of 2"; got != want {
		t.Errorf("VO-Shift-T: %q, want %q", got, want)
	}
	if got, want := VoiceOverTableSize(*bob.TableCell), "2 columns, 3 rows"; got != want {
		t.Errorf("VO-Shift-T-T: %q, want %q", got, want)
	}

	// A single row and column, and a table with no size known.
	if got, want := tableSizeVoiceOver("table", 1, 1), "1 column, 1 row"; got != want {
		t.Errorf("size: %q, want %q", got, want)
	}
	if got := tableSizeVoiceOver("table", 0, 2); got != "" {
		t.Errorf("unknown size: %q", got)
	}

	// A column header has its role and no coordinates.
	head := &FocusedElement{Role: ptr("columnheader"), Name: ptr("Age"), NodeID: 7,
		TableCell: &BrowseTableCell{Table: 100, Row: 1, Column: 2, RowSpan: 1, ColumnSpan: 1, TableRows: 3, TableColumns: 2}}
	if got, want := Announce(head, nil, ""), []string{"Age", "column header"}; !reflect.DeepEqual(got, want) {
		t.Errorf("column header: %q, want %q", got, want)
	}

	// A sorted header says its direction after its role: "sort up" for
	// ascending, "sort down" for descending, nothing for "other"; NVDA
	// keeps its "sorted ascending".
	for _, c := range []struct {
		role, sort string
		want       []string
	}{
		{"columnheader", "ascending", []string{"Age", "column header", "sort up"}},
		{"columnheader", "descending", []string{"Age", "column header", "sort down"}},
		{"rowheader", "ascending", []string{"Age", "row header", "sort up"}},
		{"columnheader", "other", []string{"Age", "column header"}},
	} {
		sorted := *head
		sorted.Role, sorted.Sort = ptr(c.role), ptr(c.sort)
		if got := Announce(&sorted, nil, ""); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s %s: %q, want %q", c.role, c.sort, got, c.want)
		}
	}
	sorted := *head
	sorted.Sort = ptr("ascending")
	if got := NVDASaid(AnnounceAllSince(&sorted, nil, nil, "", nil, nil)); !slices.ContainsFunc(got, func(s string) bool { return strings.Contains(s, "sorted ascending") }) ||
		slices.ContainsFunc(got, func(s string) bool { return strings.Contains(s, "sort up") }) {
		t.Errorf("NVDA, sorted header: %q, want \"sorted ascending\" and no \"sort up\"", got)
	}
	// The button inside a sorted header, focused from inside its table:
	// the header focus enters says its sort after its role.
	button := &FocusedElement{Role: ptr("button"), Name: ptr("Title"), NodeID: 8,
		Context: []ContextItem{{Role: "table", Name: "Books"}, {Role: "row"}, {Role: "columnheader", Name: "Title", State: AXState{Sort: ptr("ascending")}}}}
	inTable := &FocusedElement{NodeID: 9, Context: button.Context[:2]}
	if got, want := Announce(button, inTable, ""), []string{"Title", "column header", "sort up", "Title", "button"}; !reflect.DeepEqual(got, want) {
		t.Errorf("button in a sorted header: %q, want %q", got, want)
	}
	// A cell whose state carried a sort (not a header) says none.
	cellSorted := *voCell(9, 2, 2, "30", "Age", "Ann")
	cellSorted.Sort = ptr("ascending")
	if got := Announce(&cellSorted, nil, ""); slices.Contains(got, "sort up") {
		t.Errorf("cell with a sort: %q, want no \"sort up\"", got)
	}
}

// A focused grid's active row or cell is VoiceOver's focus (Chromium's
// focus notification for it): a row says its name and "row", a cell its
// text, "column C" and its row's name, and the table's name, role and size
// (columns first) follow unless the focus before was a cell of the same grid. The issue's
// recording of real VoiceOver with Chrome, a grid shaped like case 28.
func TestAnnounceVoiceOverActiveDescendantCell(t *testing.T) {
	rows := []string{"Name", "Weekly revenue", "Monthly costs", "Quarterly board pack"}
	cells := [][]string{nil, {"Weekly revenue", "3 people", "CSV"}, {"Monthly costs", "1 person", "PDF"}, {"Quarterly board pack", "12 people", "PDF"}}
	headers := []string{"Name", "Recipients", "Format"}
	// at is the grid with row r (from 1, the header row's 1) active, or its
	// cell in column c (from 1) when c > 0.
	at := func(r, c int) *FocusedElement {
		row := ContextItem{Role: "row", Name: rows[r-1]}
		ad := &ActiveDescendant{Role: ptr("row"), Name: ptr(rows[r-1]), NodeID: 100 + 10*r,
			Context: []ContextItem{{Role: "rowgroup"}}}
		if c > 0 {
			ad = &ActiveDescendant{Role: ptr("gridcell"), Name: ptr(cells[r-1][c-1]), NodeID: 100 + 10*r + c,
				Context: []ContextItem{{Role: "rowgroup"}, row},
				TableCell: &BrowseTableCell{Table: 10, Row: r, Column: c, RowSpan: 1, ColumnSpan: 1,
					ColumnHeaders: headers[c-1], TableRows: 4, TableColumns: 3}}
		}
		return &FocusedElement{Role: ptr("grid"), Name: ptr("Scheduled exports"), NodeID: 10, TableRows: 4, TableColumns: 3,
			Context: []ContextItem{{Role: "main"}}, ActiveDescendant: ad}
	}
	table := []string{"Scheduled exports", "table", "3 columns, 4 rows"}
	button := &FocusedElement{Role: ptr("button"), Name: ptr("Export"), NodeID: 5}
	steps := []struct {
		name      string
		cur, prev *FocusedElement
		want      []string
	}{
		// No "main", nothing of the grid before the row.
		{"focus into the grid", at(2, 0), button, append([]string{"Weekly revenue", "row"}, table...)},
		{"row to row", at(3, 0), at(2, 0), append([]string{"Monthly costs", "row"}, table...)},
		{"row to row", at(4, 0), at(3, 0), append([]string{"Quarterly board pack", "row"}, table...)},
		// No column header text, even for the sorted "Name".
		{"row to cell", at(4, 1), at(4, 0), append([]string{"Quarterly board pack", "column 1, row Quarterly board pack"}, table...)},
		{"cell to cell", at(4, 2), at(4, 1), []string{"12 people", "column 2, row Quarterly board pack"}},
		{"cell to cell", at(3, 2), at(4, 2), []string{"1 person", "column 2, row Monthly costs"}},
		{"cell to cell", at(2, 2), at(3, 2), []string{"3 people", "column 2, row Weekly revenue"}},
		{"cell to row", at(2, 0), at(2, 2), []string{"Weekly revenue", "row"}},
		// Focus back into the grid from a focused cell elsewhere.
		{"focused cell to the grid", at(2, 0), voCell(9, 2, 2, "30", "Age", "Ann"), append([]string{"Weekly revenue", "row"}, table...)},
		{"focus into the grid on a cell", at(3, 2), nil, append([]string{"1 person", "column 2, row Monthly costs"}, table...)},
	}
	for _, s := range steps {
		if got := Announce(s.cur, s.prev, ""); !reflect.DeepEqual(got, s.want) {
			t.Errorf("%s: %q, want %q", s.name, got, s.want)
		}
	}
	// A tree grid's row says its states before "row", and the tree grid's
	// own role word.
	tree := at(2, 0)
	tree.Role = ptr("treegrid")
	tree.ActiveDescendant.Expanded = ptr(false)
	if got, want := Announce(tree, button, ""), []string{"Weekly revenue", "collapsed", "row", "Scheduled exports", "tree grid", "3 columns, 4 rows"}; !reflect.DeepEqual(got, want) {
		t.Errorf("tree grid row: %q, want %q", got, want)
	}
	// The VoiceOver cursor reading a cell alone keeps the table navigation
	// wording: the changed column's header and its coordinates.
	cell := &FocusedElement{Role: ptr("gridcell"), Name: ptr("12 people"), NodeID: 142, TableCell: at(4, 2).ActiveDescendant.TableCell}
	if got, want := Announce(cell, &FocusedElement{TableCell: at(4, 1).ActiveDescendant.TableCell}, ""), []string{"12 people", "Recipients", "row 4 of 4, column 2 of 3"}; !reflect.DeepEqual(got, want) {
		t.Errorf("cursor: %q, want %q", got, want)
	}
	// An active descendant column header sorted descending says so after
	// its role.
	head := at(2, 2)
	head.ActiveDescendant = &ActiveDescendant{Role: ptr("columnheader"), Name: ptr("Recipients"), NodeID: 13,
		AXState: AXState{Sort: ptr("descending")}}
	if got, want := Announce(head, at(2, 2), ""), []string{"Recipients", "column header", "sort down"}; !reflect.DeepEqual(got, want) {
		t.Errorf("sorted header: %q, want %q", got, want)
	}
}

// With VoiceOver's "Speak column and row numbers" off, a cell (focused or
// the VoiceOver cursor's) says its content and headers without its
// coordinates, a grid's active cell its row without its column number;
// VO-Shift-T still says them, and NVDA's speech is the same either way.
func TestAnnounceVoiceOverRowColumnNumbersOff(t *testing.T) {
	off := VoiceOverOptions{RowColumnNumbersOff: true}
	ann := voCell(1, 2, 1, "Ann", "Name", "")
	age := voCell(2, 2, 2, "30", "Age", "Ann")
	if got, want := AnnounceWith(age, nil, "", off), []string{"People", "table", "2 columns, 3 rows", "30", "Age", "Ann"}; !reflect.DeepEqual(got, want) {
		t.Errorf("into the grid: %q, want %q", got, want)
	}
	if got, want := AnnounceWith(age, ann, "", off), []string{"30", "Age"}; !reflect.DeepEqual(got, want) {
		t.Errorf("next column: %q, want %q", got, want)
	}
	alone := *age
	alone.Context = nil
	if got, want := AnnounceWith(&alone, &FocusedElement{TableCell: ann.TableCell}, "", off), []string{"30", "Age"}; !reflect.DeepEqual(got, want) {
		t.Errorf("cursor: %q, want %q", got, want)
	}
	grid := &FocusedElement{Role: ptr("grid"), Name: ptr("Scores"), NodeID: 10, TableRows: 1, TableColumns: 2,
		ActiveDescendant: &ActiveDescendant{Role: ptr("gridcell"), Name: ptr("1"), NodeID: 11, Context: []ContextItem{{Role: "row", Name: "Ann"}},
			TableCell: &BrowseTableCell{Table: 10, Row: 1, Column: 1, RowSpan: 1, ColumnSpan: 1, ColumnHeaders: "A", TableRows: 1, TableColumns: 2}}}
	// A grid's active cell (gridFocusVoiceOver): its row by name, no column
	// number.
	if got, want := AnnounceWith(grid, nil, "", off), []string{"1", "row Ann", "Scores", "table", "2 columns, 1 row"}; !reflect.DeepEqual(got, want) {
		t.Errorf("active descendant: %q, want %q", got, want)
	}
	if got, want := VoiceOverCellCoords(*age.TableCell), "row 2 of 3, column 2 of 2"; got != want {
		t.Errorf("VO-Shift-T: %q, want %q", got, want)
	}
	if got, want := AnnounceWith(age, ann, "", VoiceOverOptions{}), Announce(age, ann, ""); !reflect.DeepEqual(got, want) {
		t.Errorf("defaults: %q, want Announce's %q", got, want)
	}
	nvda := func(feed []Announcement) []string {
		var out []string
		for _, a := range feed {
			if a.NVDA {
				out = append(out, a.Text)
			}
		}
		return out
	}
	if got, want := nvda(AnnounceAllSinceWith(age, ann, ann, "", off, nil, nil)), nvda(AnnounceAllSince(age, ann, ann, "", nil, nil)); !reflect.DeepEqual(got, want) {
		t.Errorf("NVDA: %q, want %q", got, want)
	}
}

// A grid's cells and rows taking real focus (roving tabindex) are read as
// its active row or cell is (gridFocusVoiceOver), and a row's or cell's
// description is said: a cell's before its text, a row's after its name.
// The focused cell's "selected" isn't said. The issue's recordings of real
// VoiceOver with Chrome (macOS 26.7.3 and 27.2.1): case 40, a pivot table
// whose cells take focus, and case 48, an active row with a description.
func TestAnnounceVoiceOverGridFocusedCell(t *testing.T) {
	rows := [][]string{{"Product category", "Product brand", "Sales"},
		{"Audio & Video Accessories", "Alpine", "$318.9 K"}, {"Audio & Video Accessories", "Bose", "$201.4 K"}}
	grid := ContextItem{Role: "grid", Name: "Product sales", TableRows: 3, TableColumns: 3, NodeID: 20}
	// cell is the focused cell at row r, column c (from 1), its row named
	// by its content.
	cell := func(r, c int) *FocusedElement {
		row := ContextItem{Role: "row", Name: strings.Join(rows[r-1], " ")}
		return &FocusedElement{Role: ptr("gridcell"), Name: ptr(rows[r-1][c-1]), NodeID: 200 + 10*r + c,
			Description: ptr("Drillable, press Enter to drill"), AXState: AXState{Selected: ptr(true), DescriptionFrom: "aria-describedby"},
			Context: []ContextItem{{Role: "main"}, grid, {Role: "rowgroup"}, row},
			TableCell: &BrowseTableCell{Table: 20, Row: r, Column: c, RowSpan: 1, ColumnSpan: 1,
				ColumnHeaders: rows[0][c-1], TableRows: 3, TableColumns: 3}}
	}
	button := &FocusedElement{Role: ptr("button"), Name: ptr("Refresh"), NodeID: 5}
	const drill = "Drillable, press Enter to drill"
	for _, s := range []struct {
		name      string
		cur, prev *FocusedElement
		want      []string
	}{
		{"Tab", cell(2, 1), button, []string{drill, "Audio & Video Accessories", "column 1, row Audio & Video Accessories Alpine $318.9 K", "Product sales", "table", "3 columns, 3 rows"}},
		{"ArrowDown", cell(3, 1), cell(2, 1), []string{drill, "Audio & Video Accessories", "column 1, row Audio & Video Accessories Bose $201.4 K"}},
		{"ArrowRight", cell(3, 2), cell(3, 1), []string{drill, "Bose", "column 2, row Audio & Video Accessories Bose $201.4 K"}},
	} {
		if got := Announce(s.cur, s.prev, ""); !reflect.DeepEqual(got, s.want) {
			t.Errorf("case 40, %s: %q, want %q", s.name, got, s.want)
		}
	}
	// The VoiceOver cursor reaching the cell keeps the table navigation
	// wording: across the row, the column's header, the text, the column.
	if got, want := AnnounceWith(cell(3, 2), cell(3, 1), "", VoiceOverOptions{Cursor: true}), []string{"Product brand", "Bose", "selected", "column 2 of 3", drill}; !reflect.DeepEqual(got, want) {
		t.Errorf("cursor: %q, want %q", got, want)
	}
	// A description from title is the hint (helpTagOf), not said first.
	titled := cell(3, 2)
	titled.DescriptionFrom = "title"
	if got, want := Announce(titled, cell(3, 1), ""), []string{"Bose", "column 2, row Audio & Video Accessories Bose $201.4 K"}; !reflect.DeepEqual(got, want) {
		t.Errorf("title description: %q, want %q", got, want)
	}

	// A focused row of a grid: its name, its description, "row", then the
	// table; a row with no name says its content.
	focusedRow := func(name, text, description string) *FocusedElement {
		return &FocusedElement{Role: ptr("row"), Name: ptr(name), Text: ptr(text), Description: ptr(description), NodeID: 230,
			Context: []ContextItem{grid, {Role: "rowgroup"}}}
	}
	if got, want := Announce(focusedRow("Bose", "", "Press Enter to open details"), button, ""), []string{"Bose", "Press Enter to open details", "row", "Product sales", "table", "3 columns, 3 rows"}; !reflect.DeepEqual(got, want) {
		t.Errorf("described row: %q, want %q", got, want)
	}
	if got, want := Announce(focusedRow("", "Audio & Video Accessories Bose $201.4 K", ""), cell(2, 1), ""), []string{"Audio & Video Accessories Bose $201.4 K", "row"}; !reflect.DeepEqual(got, want) {
		t.Errorf("unnamed row from a cell: %q, want %q", got, want)
	}
	// A tree grid's row taking focus isn't measured: as before.
	treeRow := focusedRow("src 4 KB", "", "")
	treeRow.Context = []ContextItem{{Role: "treegrid", Name: "Files", TableRows: 2, TableColumns: 2, NodeID: 30}}
	if got, want := Announce(treeRow, button, ""), []string{"Files", "tree grid", "2 columns, 2 rows", "src 4 KB"}; !reflect.DeepEqual(got, want) {
		t.Errorf("tree grid row: %q, want %q", got, want)
	}

	// Case 48: an active row named by its first cell, with an
	// aria-description.
	exports := &FocusedElement{Role: ptr("grid"), Name: ptr("List of scheduled exports"), NodeID: 40, TableRows: 2, TableColumns: 2,
		ActiveDescendant: &ActiveDescendant{Role: ptr("row"), Name: ptr("Audit walkthrough schedule"), NodeID: 41,
			Description: ptr("Press Enter to open details"), AXState: AXState{DescriptionFrom: "aria-description"}}}
	if got, want := Announce(exports, button, ""), []string{"Audit walkthrough schedule", "Press Enter to open details", "row", "List of scheduled exports", "table", "2 columns, 2 rows"}; !reflect.DeepEqual(got, want) {
		t.Errorf("case 48: %q, want %q", got, want)
	}
	// An active cell's description comes first, and its "selected" isn't
	// said.
	exports.ActiveDescendant = &ActiveDescendant{Role: ptr("gridcell"), Name: ptr("Weekly"), NodeID: 42, Description: ptr("Due Monday"),
		AXState: AXState{Selected: ptr(true)}, Context: []ContextItem{{Role: "row", Name: "Audit walkthrough schedule Weekly"}},
		TableCell: &BrowseTableCell{Table: 40, Row: 2, Column: 2, RowSpan: 1, ColumnSpan: 1}}
	if got, want := Announce(exports, button, ""), []string{"Due Monday", "Weekly", "column 2, row Audit walkthrough schedule Weekly", "List of scheduled exports", "table", "2 columns, 2 rows"}; !reflect.DeepEqual(got, want) {
		t.Errorf("described active cell: %q, want %q", got, want)
	}
}
