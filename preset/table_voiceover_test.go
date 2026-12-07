package preset

import (
	"reflect"
	"slices"
	"strings"
	"testing"
)

// voCell is a focused grid cell named name at row, column of a 3 by 2 grid
// named "People" (table 100), headed by its column's and row's headers.
func voCell(id, row, column int, name, colHeader, rowHeader string) *FocusedElement {
	return &FocusedElement{Role: ptr("gridcell"), Name: ptr(name), NodeID: id,
		Context: []ContextItem{{Role: "grid", Name: "People", TableRows: 3, TableColumns: 2}, {Role: "row"}},
		TableCell: &BrowseTableCell{Table: 100, Row: row, Column: column, GridRow: row, GridColumn: column,
			RowSpan: 1, ColumnSpan: 1, ColumnHeaders: colHeader, RowHeaders: rowHeader, TableRows: 3, TableColumns: 2}}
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
		{"into the grid", age, nil, []string{"People", "table", "3 rows, 2 columns", "30", "Age", "Ann", "row 2 of 3, column 2 of 2"}},
		{"next column", age, ann, []string{"30", "Age", "row 2 of 3, column 2 of 2"}},
		{"next row", bob, age, []string{"41", "Bob", "row 3 of 3, column 2 of 2"}},
		{"back", ann, bob, []string{"Ann", "Name", "row 2 of 3, column 1 of 2"}},
	} {
		if got := Announce(c.cur, c.prev, ""); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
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
		{"into the grid, header off", age, nil, []string{"People", "table", "3 rows, 2 columns", "30", "Age", "Ann", "row 2 of 3, column 2 of 2"}},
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
	if got, want := VoiceOverTableSize(*bob.TableCell), "3 rows, 2 columns"; got != want {
		t.Errorf("VO-Shift-T-T: %q, want %q", got, want)
	}

	// A single row and column, and a table with no size known.
	if got, want := tableSizeVoiceOver("table", 1, 1), "1 row, 1 column"; got != want {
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

// A focused grid says its size; its active descendant cell its headers and
// coordinates, as it moves only what changed.
func TestAnnounceVoiceOverActiveDescendantCell(t *testing.T) {
	grid := func(id int, name, header string, column int) *FocusedElement {
		return &FocusedElement{Role: ptr("grid"), Name: ptr("Scores"), NodeID: 10, TableRows: 1, TableColumns: 2,
			ActiveDescendant: &ActiveDescendant{Role: ptr("gridcell"), Name: ptr(name), NodeID: id,
				TableCell: &BrowseTableCell{Table: 10, Row: 1, Column: column, RowSpan: 1, ColumnSpan: 1,
					ColumnHeaders: header, TableRows: 1, TableColumns: 2}}}
	}
	first, second := grid(11, "1", "A", 1), grid(12, "2", "B", 2)
	if got, want := Announce(first, nil, ""), []string{"Scores", "table", "1 row, 2 columns", "1", "A", "row 1 of 1, column 1 of 2"}; !reflect.DeepEqual(got, want) {
		t.Errorf("focus: %q, want %q", got, want)
	}
	if got, want := Announce(second, first, ""), []string{"2", "B", "row 1 of 1, column 2 of 2"}; !reflect.DeepEqual(got, want) {
		t.Errorf("moved: %q, want %q", got, want)
	}
	// The VoiceOver cursor reading the active descendant's cell alone (its
	// place before, as the cursor's): only the changed column's header.
	cell := &FocusedElement{Role: second.ActiveDescendant.Role, Name: second.ActiveDescendant.Name, NodeID: 12, TableCell: second.ActiveDescendant.TableCell}
	if got, want := Announce(cell, &FocusedElement{TableCell: first.ActiveDescendant.TableCell}, ""), []string{"2", "B", "row 1 of 1, column 2 of 2"}; !reflect.DeepEqual(got, want) {
		t.Errorf("cursor: %q, want %q", got, want)
	}
	// An active descendant column header sorted descending says so after
	// its role.
	head := &FocusedElement{Role: ptr("grid"), Name: ptr("Scores"), NodeID: 10, TableRows: 1, TableColumns: 2,
		ActiveDescendant: &ActiveDescendant{Role: ptr("columnheader"), Name: ptr("B"), NodeID: 13,
			AXState: AXState{Sort: ptr("descending")}}}
	if got, want := Announce(head, second, ""), []string{"B", "column header", "sort down"}; !reflect.DeepEqual(got, want) {
		t.Errorf("sorted header: %q, want %q", got, want)
	}
}

// With VoiceOver's "Speak column and row numbers" off, a cell (focused, an
// active descendant, or the VoiceOver cursor's) says its content and
// headers without its coordinates; VO-Shift-T still says them, and NVDA's
// speech is the same either way.
func TestAnnounceVoiceOverRowColumnNumbersOff(t *testing.T) {
	off := VoiceOverOptions{RowColumnNumbersOff: true}
	ann := voCell(1, 2, 1, "Ann", "Name", "")
	age := voCell(2, 2, 2, "30", "Age", "Ann")
	if got, want := AnnounceWith(age, nil, "", off), []string{"People", "table", "3 rows, 2 columns", "30", "Age", "Ann"}; !reflect.DeepEqual(got, want) {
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
		ActiveDescendant: &ActiveDescendant{Role: ptr("gridcell"), Name: ptr("1"), NodeID: 11,
			TableCell: &BrowseTableCell{Table: 10, Row: 1, Column: 1, RowSpan: 1, ColumnSpan: 1, ColumnHeaders: "A", TableRows: 1, TableColumns: 2}}}
	if got, want := AnnounceWith(grid, nil, "", off), []string{"Scores", "table", "1 row, 2 columns", "1", "A"}; !reflect.DeepEqual(got, want) {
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
