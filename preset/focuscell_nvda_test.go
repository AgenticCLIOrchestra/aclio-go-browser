package preset

import (
	"reflect"
	"testing"
)

// Table cells, menus and descriptions in NVDA's focus speech.

// tableButton is a button "Edit" in the unnamed cell at row, column 2 of
// table 7, its row headed by rowHeader, its column by "Action".
func tableButton(row int, rowHeader string, node int) *FocusedElement {
	return &FocusedElement{Role: ptr("button"), Name: ptr("Edit"), NodeID: node, Context: []ContextItem{
		{Role: "table", Name: "People"}, {Role: "row"},
		{Role: "cell", Cell: BrowseTableCell{Table: 7, Row: row, Column: 2, GridRow: row, GridColumn: 2, RowSpan: 1, ColumnSpan: 1, RowHeaders: rowHeader, ColumnHeaders: "Action"}},
	}}
}

// gridCell is grid cell name at row 2, column col of grid 3, headed by
// header.
func gridCell(name, header string, col, node int) *FocusedElement {
	return &FocusedElement{Role: ptr("gridcell"), Name: ptr(name), NodeID: node,
		Context: []ContextItem{{Role: "grid", Name: "Mail"}, {Role: "row"}},
		Cell:    &BrowseTableCell{Table: 3, Row: 2, Column: col, RowSpan: 1, ColumnSpan: 1, RowHeaders: "", ColumnHeaders: header}}
}

func TestAnnounceNVDATableCellFocus(t *testing.T) {
	first, second := tableButton(1, "Alice", 10), tableButton(2, "Bob", 11)
	// Into the table: the table, then the cell's row and column.
	if got, want := AnnounceNVDA(nil, nil, first, nil), []string{"People", "table", "Alice", "row 1", "Action", "column 2", "Edit", "button"}; !reflect.DeepEqual(got, want) {
		t.Errorf("into the table = %q, want %q", got, want)
	}
	// Down a row in the same column: the row's header and number, not the
	// column again.
	if got, want := AnnounceNVDA(nil, nil, second, first), []string{"Bob", "row 2", "Edit", "button"}; !reflect.DeepEqual(got, want) {
		t.Errorf("down a row = %q, want %q", got, want)
	}
	if got, want := NVDAUtterances(nil, second, first), 2; got != want {
		t.Errorf("NVDAUtterances = %d, want %d", got, want)
	}
	// reportTableCellCoords off: an unnamed cell is layout, so silent.
	set := NVDADefaults()
	set.ReportTableCellCoords = false
	if got, want := AnnounceNVDA(nil, &set, second, first), []string{"Edit", "button"}; !reflect.DeepEqual(got, want) {
		t.Errorf("coordinates off = %q, want %q", got, want)
	}
	// VoiceOver doesn't hear the cells.
	if got, want := Announce(second, first, LanguageEnUS), []string{"Edit", "button"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Announce = %q, want %q", got, want)
	}
}

func TestAnnounceNVDATrackedCell(t *testing.T) {
	first, second := tableButton(1, "Alice", 10), tableButton(2, "Bob", 11)
	// The cell NVDA spoke last is the session's (browse mode's too): the
	// same row in the same table says only the column.
	second.TrackCell, second.LastCell = true, NVDATableCellState{Table: 7, Row: 2, RowSpan: 1, Column: 1, ColumnSpan: 1}
	if got, want := AnnounceNVDA(nil, nil, second, first), []string{"Action", "column 2", "Edit", "button"}; !reflect.DeepEqual(got, want) {
		t.Errorf("tracked = %q, want %q", got, want)
	}
	if got, want := NVDAFocusCellAfter(nil, second, first), (NVDATableCellState{Table: 7, Row: 2, RowSpan: 1, Column: 2, ColumnSpan: 1}); got != want {
		t.Errorf("NVDAFocusCellAfter = %+v, want %+v", got, want)
	}
	// NVDA+Tab on the cell just spoken: nothing new about its place.
	second.LastCell = NVDAFocusCellAfter(nil, second, first)
	if got, want := NVDAReportFocus(nil, nil, gridCellAt(second.LastCell)), []string{"Alice", "cell"}; !reflect.DeepEqual(got, want) {
		t.Errorf("NVDAReportFocus = %q, want %q", got, want)
	}
	// From another table, it says the cell's place, and remembers it.
	other := gridCellAt(NVDATableCellState{Table: 7, Row: 2, RowSpan: 1, Column: 2, ColumnSpan: 1})
	other.LastCell = NVDATableCellState{Table: 9, Row: 1, RowSpan: 1, Column: 1, ColumnSpan: 1}
	if got, want := NVDAReportFocus(nil, nil, other), []string{"Alice", "cell", "row 2", "Name", "column 2"}; !reflect.DeepEqual(got, want) {
		t.Errorf("NVDAReportFocus = %q, want %q", got, want)
	}
	if got, want := NVDAReportFocusCellAfter(nil, other), (NVDATableCellState{Table: 7, Row: 2, RowSpan: 1, Column: 2, ColumnSpan: 1}); got != want {
		t.Errorf("NVDAReportFocusCellAfter = %+v, want %+v", got, want)
	}
}

// gridCellAt is a grid cell "Alice" at st's place, NVDA having spoken st
// last.
func gridCellAt(st NVDATableCellState) *FocusedElement {
	return &FocusedElement{Role: ptr("gridcell"), Name: ptr("Alice"), TrackCell: true, LastCell: st,
		Cell: &BrowseTableCell{Table: st.Table, Row: st.Row, Column: st.Column, RowSpan: 1, ColumnSpan: 1, ColumnHeaders: "Name"}}
}

func TestAnnounceNVDAGridFocus(t *testing.T) {
	name, email := gridCell("Alice", "Name", 1, 20), gridCell("alice@example.com", "Email", 2, 21)
	// Arrowing right: the new column's header and number only.
	if got, want := AnnounceNVDA(nil, nil, email, name), []string{"alice@example.com", "Email", "column 2"}; !reflect.DeepEqual(got, want) {
		t.Errorf("right = %q, want %q", got, want)
	}
	// Coordinates off: the header alone.
	set := NVDADefaults()
	set.ReportTableCellCoords = false
	if got, want := AnnounceNVDA(nil, &set, email, name), []string{"alice@example.com", "Email"}; !reflect.DeepEqual(got, want) {
		t.Errorf("coordinates off = %q, want %q", got, want)
	}
	// An unnamed cell with a row or column has no role spoken.
	empty := gridCell("", "Notes", 3, 22)
	if got, want := AnnounceNVDA(nil, nil, empty, email), []string{"Notes", "column 3"}; !reflect.DeepEqual(got, want) {
		t.Errorf("unnamed = %q, want %q", got, want)
	}
	// Tables off: no row or column, and the unnamed cell's role is back.
	set = NVDADefaults()
	set.ReportTables = false
	if got, want := AnnounceNVDA(nil, &set, empty, email), []string{"cell"}; !reflect.DeepEqual(got, want) {
		t.Errorf("tables off = %q, want %q", got, want)
	}
	// The same through aria-activedescendant.
	grid := func(ad *FocusedElement) *FocusedElement {
		return &FocusedElement{Role: ptr("grid"), Name: ptr("Mail"), NodeID: 30, ActiveDescendant: &ActiveDescendant{
			Role: ad.Role, Name: ad.Name, NodeID: ad.NodeID, Context: []ContextItem{{Role: "row"}}, Cell: ad.Cell}}
	}
	if got, want := AnnounceNVDA(nil, nil, grid(email), grid(name)), []string{"alice@example.com", "Email", "column 2"}; !reflect.DeepEqual(got, want) {
		t.Errorf("active descendant = %q, want %q", got, want)
	}
}

func TestAnnounceNVDASpannedCell(t *testing.T) {
	fe := &FocusedElement{Role: ptr("gridcell"), Name: ptr("Total"),
		Cell: &BrowseTableCell{Table: 1, Row: 3, Column: 1, RowSpan: 2, ColumnSpan: 1}}
	if got, want := AnnounceNVDA(nil, nil, fe, nil), []string{"Total", "row 3", "through 4", "column 1"}; !reflect.DeepEqual(got, want) {
		t.Errorf("AnnounceNVDA = %q, want %q", got, want)
	}
}

func TestAnnounceNVDAMenuContext(t *testing.T) {
	prev := &FocusedElement{Role: ptr("button"), Name: ptr("File"), NodeID: 1, AXState: AXState{HasPopup: ptr("menu")}}
	cur := &FocusedElement{Role: ptr("menuitem"), Name: ptr("Open"), NodeID: 2, Context: []ContextItem{
		{Role: "menubar", Name: "App"}, {Role: "menuitem", Name: "File"}, {Role: "menu", Name: "File"}}}
	if got, want := AnnounceNVDA(nil, nil, cur, prev), []string{"Open"}; !reflect.DeepEqual(got, want) {
		t.Errorf("AnnounceNVDA = %q, want %q", got, want)
	}
	if !NVDAFocusCancelsSpeech(cur, prev) {
		t.Error("NVDAFocusCancelsSpeech = false entering a menu, want true")
	}
	// Within the menu, nothing is entered: nothing cancelled.
	next := &FocusedElement{Role: ptr("menuitemcheckbox"), Name: ptr("Wrap"), NodeID: 3, Context: cur.Context, AXState: AXState{Checked: ptr("true")}}
	if NVDAFocusCancelsSpeech(next, cur) {
		t.Error("NVDAFocusCancelsSpeech = true within the menu, want false")
	}
	if got, want := AnnounceNVDA(nil, nil, next, cur), []string{"Wrap", "checked"}; !reflect.DeepEqual(got, want) {
		t.Errorf("AnnounceNVDA = %q, want %q", got, want)
	}
	// VoiceOver still says the menu.
	if got := Announce(cur, prev, LanguageEnUS); reflect.DeepEqual(got, []string{"Open"}) {
		t.Errorf("Announce = %q: VoiceOver changed", got)
	}
}

func TestAnnounceNVDADescriptionIsName(t *testing.T) {
	fe := &FocusedElement{Role: ptr("button"), Name: ptr("Save"), Description: ptr("Save")}
	if got, want := AnnounceNVDA(nil, nil, fe, nil), []string{"Save", "button"}; !reflect.DeepEqual(got, want) {
		t.Errorf("AnnounceNVDA = %q, want %q", got, want)
	}
	if got, want := NVDAReportFocus(nil, nil, fe), []string{"Save", "button"}; !reflect.DeepEqual(got, want) {
		t.Errorf("NVDAReportFocus = %q, want %q", got, want)
	}
	other := &FocusedElement{Role: ptr("button"), Name: ptr("Save"), Description: ptr("Saves the draft")}
	if got, want := AnnounceNVDA(nil, nil, other, nil), []string{"Save", "button", "Saves the draft"}; !reflect.DeepEqual(got, want) {
		t.Errorf("AnnounceNVDA = %q, want %q", got, want)
	}
}
