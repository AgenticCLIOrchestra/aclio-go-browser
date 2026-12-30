package preset

import (
	"reflect"
	"slices"
	"testing"
)

// gridCell is a focused grid cell named name at row, column of table (in
// a grid named "People" for table 100), its column headed by header.
func gridCell(id, table, row, column int, name, header string) *FocusedElement {
	grid := "People"
	if table != 100 {
		grid = "Other"
	}
	return &FocusedElement{Role: ptr("gridcell"), Name: ptr(name), NodeID: id,
		Context:   []ContextItem{{Role: "grid", Name: grid}, {Role: "row"}},
		TableCell: &BrowseTableCell{Table: table, Row: row, Column: column, GridRow: row, GridColumn: column, RowSpan: 1, ColumnSpan: 1, ColumnHeaders: header}}
}

// Focus on a grid cell says its row and column headers and numbers after
// the rest, the row's only when the row changed and the column's only when
// the column did, since the last cell spoken in the same table.
func TestAnnounceNVDAGridCell(t *testing.T) {
	ann := gridCell(1, 100, 2, 1, "Ann", "Name")
	age := gridCell(2, 100, 2, 2, "30", "Age")
	bob := gridCell(3, 100, 3, 2, "41", "Age")
	other := gridCell(4, 200, 2, 2, "x", "")
	for _, c := range []struct {
		name      string
		cur, prev *FocusedElement
		want      []string
	}{
		{"into the grid", ann, nil, []string{"People", "table", "Ann", "row 2", "Name", "column 1"}},
		{"same row", age, ann, []string{"30", "Age", "column 2"}},
		{"same column", bob, age, []string{"41", "row 3"}},
		{"another table", other, age, []string{"Other", "table", "x", "row 2", "column 2"}},
	} {
		if got := AnnounceNVDA(nil, nil, c.cur, c.prev); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
	// Spans: "through", the row's and the column's, or both at the end.
	span := func(rows, columns int) *FocusedElement {
		fe := gridCell(5, 100, 4, 2, "Total", "")
		fe.TableCell.RowSpan, fe.TableCell.ColumnSpan, fe.TableCell.RowHeaders = rows, columns, "Sum"
		fe.Context = nil
		return fe
	}
	for _, c := range []struct {
		cell *FocusedElement
		want []string
	}{
		{span(2, 1), []string{"Total", "Sum", "row 4", "through 5", "column 2"}},
		{span(1, 3), []string{"Total", "Sum", "row 4", "column 2", "through 4"}},
		{span(2, 2), []string{"Total", "Sum", "row 4", "column 2", "through row 5 column 3"}},
	} {
		if got := AnnounceNVDA(nil, nil, c.cell, nil); !reflect.DeepEqual(got, c.want) {
			t.Errorf("span %d×%d: %q, want %q", c.cell.TableCell.RowSpan, c.cell.TableCell.ColumnSpan, got, c.want)
		}
	}
	// After the description and keyboard shortcut, before aria-current.
	rich := gridCell(6, 100, 2, 1, "Ann", "Name")
	rich.Context, rich.Description, rich.KeyShortcuts, rich.Current = nil, ptr("Owner"), ptr("Alt+A"), ptr("true")
	if got, want := AnnounceNVDA(nil, nil, rich, nil), []string{"Ann", "Owner", "Alt+A", "row 2", "Name", "column 1", "current"}; !reflect.DeepEqual(got, want) {
		t.Errorf("order: %q, want %q", got, want)
	}
	// A column header is a cell too; its own text doesn't head it.
	head := &FocusedElement{Role: ptr("columnheader"), Name: ptr("Age"), NodeID: 7,
		TableCell: &BrowseTableCell{Table: 100, Row: 1, Column: 2, RowSpan: 1, ColumnSpan: 1}}
	if got, want := AnnounceNVDA(nil, nil, head, nil), []string{"Age", "column header", "row 1", "column 2"}; !reflect.DeepEqual(got, want) {
		t.Errorf("column header: %q, want %q", got, want)
	}
	// A treegrid's cell: the treegrid entered as a table, its row (a tree
	// view item) not presented, the cell's place said.
	tgCell := gridCell(8, 300, 2, 1, "a.go", "Name")
	tgCell.Context = []ContextItem{{Role: "treegrid", Name: "Files"}, {Role: "row", Name: "a.go 2 KB", State: AXState{Level: ptr(2)}}}
	if got, want := AnnounceNVDA(nil, nil, tgCell, nil), []string{"Files", "table", "a.go", "row 2", "Name", "column 1"}; !reflect.DeepEqual(got, want) {
		t.Errorf("treegrid cell: %q, want %q", got, want)
	}
	// A selected cell: focus says no "selected" when its grid has it alone
	// selected (getObjectPropertiesSpeech's getSelectedItemsCount(2) == 1),
	// "selected" with two or more, or when the count is unknown. A header
	// follows the same rule. VoiceOver says "selected" either way for a
	// table's cell, never for a grid's focused cell.
	selectedCell := func(count int) *FocusedElement {
		fe := gridCell(9, 100, 2, 1, "Ann", "Name")
		fe.Selected, fe.NVDASelectedCells = ptr(true), count
		return fe
	}
	for _, c := range []struct {
		name string
		cell *FocusedElement
		want []string
	}{
		{"only selected cell", selectedCell(1), []string{"People", "table", "Ann", "row 2", "Name", "column 1"}},
		{"two selected cells", selectedCell(2), []string{"People", "table", "Ann", "selected", "row 2", "Name", "column 1"}},
		{"count unknown", selectedCell(0), []string{"People", "table", "Ann", "selected", "row 2", "Name", "column 1"}},
	} {
		if got := AnnounceNVDA(nil, nil, c.cell, nil); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
	disabled := selectedCell(1)
	disabled.Disabled = true
	if got, want := AnnounceNVDA(nil, nil, disabled, nil), []string{"People", "table", "Ann", "unavailable", "selected", "row 2", "Name", "column 1"}; !reflect.DeepEqual(got, want) {
		t.Errorf("only selected, disabled cell: %q, want %q", got, want)
	}
	selHead := &FocusedElement{Role: ptr("columnheader"), Name: ptr("Age"), NodeID: 10, NVDASelectedCells: 1, AXState: AXState{Selected: ptr(true)},
		TableCell: &BrowseTableCell{Table: 100, Row: 1, Column: 2, RowSpan: 1, ColumnSpan: 1}}
	if got, want := AnnounceNVDA(nil, nil, selHead, nil), []string{"Age", "column header", "row 1", "column 2"}; !reflect.DeepEqual(got, want) {
		t.Errorf("only selected column header: %q, want %q", got, want)
	}
	// The active descendant cell of a focused grid, alone selected, then
	// with another selected.
	adCell := func(count int) *FocusedElement {
		return &FocusedElement{Role: ptr("grid"), Name: ptr("People"), NodeID: 100,
			ActiveDescendant: &ActiveDescendant{Role: ptr("gridcell"), Name: ptr("Ann"), NodeID: 11, NVDASelectedCells: count,
				Context: []ContextItem{{Role: "row"}}, AXState: AXState{Selected: ptr(true)},
				TableCell: &BrowseTableCell{Table: 100, Row: 2, Column: 1, GridRow: 2, GridColumn: 1, RowSpan: 1, ColumnSpan: 1, ColumnHeaders: "Name"}}}
	}
	if got := AnnounceNVDA(nil, nil, adCell(1), nil); slices.Contains(got, "selected") || !slices.Contains(got, "Ann") {
		t.Errorf("only selected active descendant: %q, want no \"selected\"", got)
	}
	if got := AnnounceNVDA(nil, nil, adCell(2), nil); !slices.Contains(got, "selected") {
		t.Errorf("two selected, active descendant: %q, want \"selected\"", got)
	}
	// "selected" is VoiceOver's alone for a table's cell; a grid's focused
	// cell says it to neither (gridFocusVoiceOver).
	tableCell := selectedCell(1)
	tableCell.Role, tableCell.Context = ptr("cell"), []ContextItem{{Role: "table", Name: "People"}, {Role: "row"}}
	all := AnnounceAll(tableCell, nil, "", nil, nil)
	if i := slices.IndexFunc(all, func(a Announcement) bool { return a.Text == "selected" }); i < 0 || !all[i].VoiceOver || all[i].NVDA {
		t.Errorf("AnnounceAll, only selected cell: %+v, want \"selected\" for VoiceOver only", all)
	}
	if got := Announce(selectedCell(1), nil, ""); slices.Contains(got, "selected") {
		t.Errorf("VoiceOver, selected grid cell: %q, want no \"selected\"", got)
	}
	// VoiceOver words it its own way (see TestAnnounceVoiceOverGridFocusedCell).
	if got, want := Announce(age, ann, ""), []string{"30", "column 2"}; !reflect.DeepEqual(got, want) {
		t.Errorf("VoiceOver: %q, want %q", got, want)
	}

	// aria-colindextext / aria-rowindextext (IAccessible's cellCoordsText):
	// "column-text row-text" takes the numbers' place, the missing one the
	// cell's grid number (not its aria-rowindex / aria-colindex); no row,
	// column or "through" is said; header text still comes as the row or
	// column changes.
	for _, c := range []struct {
		name      string
		cur, prev *FocusedElement
		want      []string
	}{
		{"both texts", coordsCell(11, 3, 2, "30", "B", "Monday"), nil, []string{"People", "table", "30", "B Monday", "Ann", "Age"}},
		{"column text only", coordsCell(11, 3, 2, "30", "B", ""), nil, []string{"People", "table", "30", "B 3", "Ann", "Age"}},
		{"row text only", coordsCell(11, 3, 2, "30", "", "Monday"), nil, []string{"People", "table", "30", "2 Monday", "Ann", "Age"}},
		{"same row", coordsCell(12, 3, 3, "x", "C", "Monday"), coordsCell(11, 3, 2, "30", "B", "Monday"), []string{"x", "C Monday", "Age"}},
		{"same cell's row and column", coordsCell(11, 3, 2, "30", "B", "Monday"), gridCell(13, 100, 3, 2, "y", "Age"), []string{"30", "B Monday"}},
	} {
		if got := AnnounceNVDA(nil, nil, c.cur, c.prev); !reflect.DeepEqual(got, c.want) {
			t.Errorf("index text, %s: %q, want %q", c.name, got, c.want)
		}
	}
	aria := coordsCell(11, 3, 2, "30", "B", "")
	aria.TableCell.Row, aria.TableCell.Column = 10, 5 // aria-rowindex / aria-colindex
	if got, want := AnnounceNVDA(nil, nil, aria, nil), []string{"People", "table", "30", "B 3", "Ann", "Age"}; !reflect.DeepEqual(got, want) {
		t.Errorf("index text, aria-rowindex: %q, want %q", got, want)
	}
	spanned := coordsCell(11, 3, 2, "Total", "B", "Monday")
	spanned.Context, spanned.TableCell.RowSpan, spanned.TableCell.ColumnSpan = nil, 2, 2
	if got, want := AnnounceNVDA(nil, nil, spanned, nil), []string{"Total", "B Monday", "Ann", "Age"}; !reflect.DeepEqual(got, want) {
		t.Errorf("index text, spanning: %q, want %q", got, want)
	}
	// After the description and keyboard shortcut, before aria-current.
	richText := coordsCell(11, 3, 2, "30", "B", "Monday")
	richText.Context, richText.Description, richText.KeyShortcuts, richText.Current = nil, ptr("Owner"), ptr("Alt+A"), ptr("true")
	if got, want := AnnounceNVDA(nil, nil, richText, nil), []string{"30", "Owner", "Alt+A", "B Monday", "Ann", "Age", "current"}; !reflect.DeepEqual(got, want) {
		t.Errorf("index text, order: %q, want %q", got, want)
	}
	// It counts as a number for the role: an unnamed cell's stays unspoken.
	unnamed := coordsCell(11, 3, 2, "", "B", "Monday")
	unnamed.Context, unnamed.TableCell.RowHeaders, unnamed.TableCell.ColumnHeaders = nil, "", ""
	if got, want := AnnounceNVDA(nil, nil, unnamed, nil), []string{"B Monday"}; !reflect.DeepEqual(got, want) {
		t.Errorf("index text, unnamed: %q, want %q", got, want)
	}
	// Browse mode's buffer never takes them: still the numbers.
	f := BrowseField{Role: "cell", Cell: coordsCell(11, 3, 2, "30", "B", "Monday").TableCell}
	if got, _ := NVDABrowseCell(nil, nil, f, NVDATableCellState{}); !reflect.DeepEqual(got, []string{"Ann", "row 3", "Age", "column 2"}) {
		t.Errorf("index text, browse mode: %q, want the numbers", got)
	}
	// NVDA+Tab, NVDA+Numpad5 and say all over objects say it too.
	if got, want := NVDAReportFocus(nil, nil, coordsCell(11, 3, 2, "30", "B", "Monday")), []string{"30", "cell", "focused", "B Monday"}; !reflect.DeepEqual(got, want) {
		t.Errorf("index text, query: %q, want %q", got, want)
	}
	if got := NVDAReportFocus(nil, nil, gridCell(11, 100, 3, 2, "30", "Age")); !reflect.DeepEqual(got, []string{"30", "cell", "focused"}) {
		t.Errorf("query, no index text: %q, want %q", got, []string{"30", "cell", "focused"})
	}
	var st NVDATableCellState
	if got, want := NVDASayAllObject(nil, nil, coordsCell(11, 3, 2, "30", "B", "Monday"), &st), []string{"30", "B Monday", "Ann", "Age"}; !reflect.DeepEqual(got, want) {
		t.Errorf("index text, say all: %q, want %q", got, want)
	}
	if want := (NVDATableCellState{Table: 100, Row: 3, RowSpan: 1, Column: 2, ColumnSpan: 1}); st != want {
		t.Errorf("index text, say all: state %+v, want %+v", st, want)
	}
}

// coordsCell is a focused grid cell named name at row, column of the
// "People" grid (table 100), with aria-colindextext colText and
// aria-rowindextext rowText, in row "Ann" and column "Age".
func coordsCell(id, row, column int, name, colText, rowText string) *FocusedElement {
	fe := gridCell(id, 100, row, column, name, "Age")
	fe.TableCell.RowHeaders, fe.TableCell.ColumnText, fe.TableCell.RowText = "Ann", colText, rowText
	return fe
}

// ReportTableHeaders, ReportTableCellCoords and ReportTables, as
// _objectSpeech_calculateAllowedProps has them: a row's number (and with it
// its header) goes with coordinates off unless row headers are reported, a
// column's likewise, and both with tables off; with a number left, an
// unnamed cell's role stays unspoken.
func TestAnnounceNVDAGridCellSettings(t *testing.T) {
	cell := func(name string) *FocusedElement {
		fe := gridCell(1, 100, 2, 3, name, "Age")
		fe.Context, fe.TableCell.RowHeaders = nil, "Ann"
		return fe
	}
	set := func(h NVDATableHeaders, coords, tables bool) *NVDASettings {
		s := NVDADefaults()
		s.ReportTableHeaders, s.ReportTableCellCoords, s.ReportTables = h, coords, tables
		return &s
	}
	for _, c := range []struct {
		name string
		s    *NVDASettings
		cell *FocusedElement
		want []string
	}{
		{"defaults", nil, cell("30"), []string{"30", "Ann", "row 2", "Age", "column 3"}},
		{"headers off", set(NVDATableHeadersOff, true, true), cell("30"), []string{"30", "row 2", "column 3"}},
		{"rows", set(NVDATableHeadersRows, true, true), cell("30"), []string{"30", "Ann", "row 2", "column 3"}},
		{"columns", set(NVDATableHeadersColumns, true, true), cell("30"), []string{"30", "row 2", "Age", "column 3"}},
		{"no coordinates", set(NVDATableHeadersRowsAndColumns, false, true), cell("30"), []string{"30", "Ann", "Age"}},
		{"no coordinates, columns", set(NVDATableHeadersColumns, false, true), cell("30"), []string{"30", "Age"}},
		{"no coordinates, rows", set(NVDATableHeadersRows, false, true), cell("30"), []string{"30", "Ann"}},
		{"nothing", set(NVDATableHeadersOff, false, true), cell("30"), []string{"30"}},
		{"tables off", set(NVDATableHeadersRowsAndColumns, true, false), cell("30"), []string{"30"}},
		{"unnamed", nil, cell(""), []string{"Ann", "row 2", "Age", "column 3"}},
		{"unnamed, nothing", set(NVDATableHeadersOff, false, true), cell(""), []string{"cell"}},
		{"unnamed, tables off", set(NVDATableHeadersRowsAndColumns, true, false), cell(""), []string{"cell"}},
	} {
		if got := AnnounceNVDA(nil, c.s, c.cell, nil); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
	// The coordinates text (aria-colindextext / aria-rowindextext) goes
	// with coordinates off (cellCoordsText and includeTableCellCoords), not
	// with tables off, which leaves it alone; it keeps an unnamed cell's
	// role unspoken.
	text := func(name string) *FocusedElement {
		fe := cell(name)
		fe.TableCell.ColumnText, fe.TableCell.RowText = "C", "Monday"
		return fe
	}
	for _, c := range []struct {
		name string
		s    *NVDASettings
		cell *FocusedElement
		want []string
	}{
		{"index text", nil, text("30"), []string{"30", "C Monday", "Ann", "Age"}},
		{"index text, headers off", set(NVDATableHeadersOff, true, true), text("30"), []string{"30", "C Monday"}},
		{"index text, no coordinates", set(NVDATableHeadersRowsAndColumns, false, true), text("30"), []string{"30", "Ann", "Age"}},
		{"index text, nothing", set(NVDATableHeadersOff, false, true), text("30"), []string{"30"}},
		{"index text, tables off", set(NVDATableHeadersRowsAndColumns, true, false), text("30"), []string{"30", "C Monday"}},
		{"index text, unnamed, tables off", set(NVDATableHeadersRowsAndColumns, true, false), text(""), []string{"C Monday"}},
		{"index text, unnamed, nothing", set(NVDATableHeadersOff, false, true), text(""), []string{"cell"}},
	} {
		if got := AnnounceNVDA(nil, c.s, c.cell, nil); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
	if got := NVDAReportFocus(nil, set(NVDATableHeadersRowsAndColumns, false, true), text("30")); slices.Contains(got, "C Monday") {
		t.Errorf("query, no coordinates: %q, want no \"C Monday\"", got)
	}
	// With tables off the row and column aren't given, nor the table:
	// NVDA's state stays as it was.
	if st := NVDATableCellAfter(set(NVDATableHeadersRowsAndColumns, true, false), text("30"), nil); st != (NVDATableCellState{}) {
		t.Errorf("index text, tables off: state after = %+v, want none", st)
	}

	// A number left out isn't remembered: with coordinates off and column
	// headers only, the next cell in the same row still says its column.
	s := set(NVDATableHeadersColumns, false, true)
	st := NVDATableCellAfter(s, cell("30"), nil)
	if want := (NVDATableCellState{Table: 100, Column: 3, ColumnSpan: 1}); st != want {
		t.Errorf("state after = %+v, want %+v", st, want)
	}
}

// Tracked (the session's _speechState, shared with browse mode), the cell
// is compared with the last one NVDA spoke, not the element before; and
// NVDATableCellAfter keeps it. An active descendant cell follows the same
// rules.
func TestAnnounceNVDATrackedGridCell(t *testing.T) {
	age := gridCell(2, 100, 2, 2, "30", "Age")
	age.TrackTableCell, age.LastTableCell = true, NVDATableCellState{Table: 100, Row: 2, RowSpan: 1, Column: 1, ColumnSpan: 1}
	if got, want := AnnounceNVDA(nil, nil, age, nil), []string{"People", "table", "30", "Age", "column 2"}; !reflect.DeepEqual(got, want) {
		t.Errorf("tracked: %q, want %q", got, want)
	}
	if got, want := NVDATableCellAfter(nil, age, nil), (NVDATableCellState{Table: 100, Row: 2, RowSpan: 1, Column: 2, ColumnSpan: 1}); got != want {
		t.Errorf("NVDATableCellAfter = %+v, want %+v", got, want)
	}

	// A cell with a coordinates text updates the state as one with numbers:
	// moving within its row then says only the column's header.
	text := coordsCell(3, 2, 3, "41", "C", "Monday")
	text.TrackTableCell, text.LastTableCell = true, NVDATableCellState{Table: 100, Row: 2, RowSpan: 1, Column: 2, ColumnSpan: 1}
	if got, want := AnnounceNVDA(nil, nil, text, nil), []string{"People", "table", "41", "C Monday", "Age"}; !reflect.DeepEqual(got, want) {
		t.Errorf("tracked, index text: %q, want %q", got, want)
	}
	if got, want := NVDATableCellAfter(nil, text, nil), (NVDATableCellState{Table: 100, Row: 2, RowSpan: 1, Column: 3, ColumnSpan: 1}); got != want {
		t.Errorf("NVDATableCellAfter, index text = %+v, want %+v", got, want)
	}

	grid := func(ad *FocusedElement) *FocusedElement {
		return &FocusedElement{Role: ptr("grid"), Name: ptr("People"), NodeID: 10, ActiveDescendant: &ActiveDescendant{
			Role: ad.Role, Name: ad.Name, NodeID: ad.NodeID, TableCell: ad.TableCell, Context: []ContextItem{{Role: "row"}}}}
	}
	first, next := grid(gridCell(1, 10, 2, 1, "Ann", "Name")), grid(gridCell(2, 10, 2, 2, "30", "Age"))
	if got, want := AnnounceNVDA(nil, nil, first, nil), []string{"People", "table", "Ann", "row 2", "Name", "column 1"}; !reflect.DeepEqual(got, want) {
		t.Errorf("active descendant: %q, want %q", got, want)
	}
	if got, want := AnnounceNVDA(nil, nil, next, first), []string{"30", "Age", "column 2"}; !reflect.DeepEqual(got, want) {
		t.Errorf("active descendant moved: %q, want %q", got, want)
	}
	if got, want := NVDATableCellAfter(nil, next, first), (NVDATableCellState{Table: 10, Row: 2, RowSpan: 1, Column: 2, ColumnSpan: 1}); got != want {
		t.Errorf("NVDATableCellAfter, active descendant = %+v, want %+v", got, want)
	}
}

// A name that comes from the contents changing isn't spoken (Chromium fires
// no name change for it), one from aria-label is; VoiceOver speaks both.
func TestAnnounceNVDANameChange(t *testing.T) {
	button := func(name, from string) *FocusedElement {
		return &FocusedElement{Role: ptr("button"), Name: ptr(name), NodeID: 3, NameSources: []NameSource{{From: from, Value: name}}}
	}
	if got := AnnounceNVDA(nil, nil, button("Pause", "contents"), button("Play", "contents")); len(got) != 0 {
		t.Errorf("contents: %q, want nothing", got)
	}
	if got, want := Announce(button("Pause", "contents"), button("Play", "contents"), ""), []string{"Pause"}; !reflect.DeepEqual(got, want) {
		t.Errorf("contents, VoiceOver: %q, want %q", got, want)
	}
	if got, want := AnnounceNVDA(nil, nil, button("Pause", "aria-label"), button("Play", "aria-label")), []string{"Pause"}; !reflect.DeepEqual(got, want) {
		t.Errorf("aria-label: %q, want %q", got, want)
	}
	// A contents name outranked by aria-label is the label's.
	labelled := button("Stop", "aria-label")
	labelled.NameSources = append(labelled.NameSources, NameSource{From: "contents", Value: "Pause", Superseded: true})
	if got, want := AnnounceNVDA(nil, nil, labelled, button("Play", "aria-label")), []string{"Stop"}; !reflect.DeepEqual(got, want) {
		t.Errorf("superseded contents: %q, want %q", got, want)
	}
	// The same for an active descendant.
	lb := func(name, from string) *FocusedElement {
		return &FocusedElement{Role: ptr("listbox"), Name: ptr("Fruit"), NodeID: 10, ActiveDescendant: &ActiveDescendant{
			Role: ptr("option"), Name: ptr(name), NodeID: 11, NameSources: []NameSource{{From: from, Value: name}}, AXState: AXState{Selected: ptr(true)}}}
	}
	if got := AnnounceNVDA(nil, nil, lb("Pear", "contents"), lb("Apple", "contents")); len(got) != 0 {
		t.Errorf("active descendant, contents: %q, want nothing", got)
	}
	if got, want := AnnounceNVDA(nil, nil, lb("Pear", "aria-label"), lb("Apple", "aria-label")), []string{"Pear"}; !reflect.DeepEqual(got, want) {
		t.Errorf("active descendant, aria-label: %q, want %q", got, want)
	}
}

// A changed description is spoken (event_descriptionChange), even with
// object descriptions off; VoiceOver says nothing of it.
func TestAnnounceNVDADescriptionChange(t *testing.T) {
	button := func(desc string) *FocusedElement {
		return &FocusedElement{Role: ptr("button"), Name: ptr("Save"), NodeID: 3, Description: ptr(desc)}
	}
	if got, want := AnnounceNVDA(nil, nil, button("Saved"), button("Unsaved changes")), []string{"Saved"}; !reflect.DeepEqual(got, want) {
		t.Errorf("description: %q, want %q", got, want)
	}
	off := NVDADefaults()
	off.ReportObjectDescriptions = false
	if got, want := AnnounceNVDA(nil, &off, button("Saved"), button("Unsaved changes")), []string{"Saved"}; !reflect.DeepEqual(got, want) {
		t.Errorf("descriptions off: %q, want %q", got, want)
	}
	if got := AnnounceNVDA(nil, nil, button(""), button("Unsaved changes")); len(got) != 0 {
		t.Errorf("description gone: %q, want nothing", got)
	}
	if got := Announce(button("Saved"), button("Unsaved changes"), ""); len(got) != 0 {
		t.Errorf("VoiceOver: %q, want nothing", got)
	}
	// One changed to the name's text is still spoken: getObjectPropertiesSpeech
	// drops a description equal to the name for every reason but CHANGE.
	if got, want := AnnounceNVDA(nil, nil, button("Save"), button("Unsaved changes")), []string{"Save"}; !reflect.DeepEqual(got, want) {
		t.Errorf("description changed to the name: %q, want %q", got, want)
	}
	// Focus landing on it doesn't say it; VoiceOver does.
	if got, want := AnnounceNVDA(nil, nil, button("Save"), nil), []string{"Save", "button"}; !reflect.DeepEqual(got, want) {
		t.Errorf("focus, description equal to the name: %q, want %q", got, want)
	}
	if got, want := Announce(button("Save"), nil, ""), []string{"Save", "button", "Save"}; !reflect.DeepEqual(got, want) {
		t.Errorf("VoiceOver, description equal to the name: %q, want %q", got, want)
	}
}

// A focus ancestor's state changing is spoken (event_stateChange): a
// column header's sort as the button in it is pressed. VoiceOver says
// nothing of it.
func TestAnnounceNVDAAncestorState(t *testing.T) {
	button := func(sort *string) *FocusedElement {
		return &FocusedElement{Role: ptr("button"), Name: ptr("Date"), NodeID: 3, Context: []ContextItem{
			{Role: "table", Name: "Mail"}, {Role: "row"}, {Role: "columnheader", Name: "Date", State: AXState{Sort: sort}}}}
	}
	for _, c := range []struct {
		from, to *string
		want     []string
	}{
		{nil, ptr("ascending"), []string{"sorted ascending"}},
		{ptr("ascending"), ptr("descending"), []string{"sorted descending"}},
		// A sort lost says "not sorted" (_processNegativeStates, #10890).
		{ptr("descending"), nil, []string{"not sorted"}},
		{ptr("other"), nil, []string{"not sorted"}},
		{nil, nil, nil},
	} {
		got := AnnounceNVDA(nil, nil, button(c.to), button(c.from))
		if !reflect.DeepEqual(got, c.want) && (len(got) != 0 || len(c.want) != 0) {
			t.Errorf("%s to %s: %q, want %q", deref(c.from), deref(c.to), got, c.want)
		}
		if got := Announce(button(c.to), button(c.from), ""); len(got) != 0 {
			t.Errorf("VoiceOver, %s to %s: %q, want nothing", deref(c.from), deref(c.to), got)
		}
	}
	// Negative states too, each ancestor its own utterance, outermost first,
	// before the focused element's own change.
	row := func(selected bool, pressed string) *FocusedElement {
		return &FocusedElement{Role: ptr("button"), Name: ptr("Star"), NodeID: 4, AXState: AXState{Pressed: ptr(pressed)}, Context: []ContextItem{
			{Role: "grid", Name: "Mail"}, {Role: "row", State: AXState{Selected: ptr(selected)}}, {Role: "gridcell", State: AXState{Selected: ptr(selected)}}}}
	}
	// An unnamed row is never spoken as context, so its state cache is
	// empty: all its current states are said, no lost ones. An unnamed cell
	// is spoken as focus enters it (its place, with cell coordinates on),
	// but a lost selection isn't said for it either: event_stateChange
	// speaks a focus ancestor with OutputReason.CHANGE, and it isn't
	// FOCUSED, which _processNegativeStates needs for "not selected".
	if got, want := NVDAUtteranceList(nil, nil, row(false, "true"), row(true, "false")), [][]string{{"pressed"}}; !reflect.DeepEqual(got, want) {
		t.Errorf("unselected: %q, want %q", got, want)
	}
	if got, want := NVDAUtteranceList(nil, nil, row(true, "false"), row(false, "false")), [][]string{{"selected"}, {"selected"}}; !reflect.DeepEqual(got, want) {
		t.Errorf("selected: %q, want %q", got, want)
	}
	named := func(selected bool) *FocusedElement {
		fe := row(selected, "false")
		fe.Context[1].Name = "Row one"
		return fe
	}
	if got := NVDAUtteranceList(nil, nil, named(false), named(true)); len(got) != 0 {
		t.Errorf("named row unselected: %q, want nothing", got)
	}
	// Focusable ancestors (a row and a cell with tabindex) aren't FOCUSED
	// either: still nothing.
	focusable := func(selected bool) *FocusedElement {
		fe := named(selected)
		fe.Context[1].Focusable, fe.Context[2].Focusable = true, true
		return fe
	}
	if got := NVDAUtteranceList(nil, nil, focusable(false), focusable(true)); len(got) != 0 {
		t.Errorf("focusable row unselected: %q, want nothing", got)
	}
	// "not checked" likewise (an ancestor check box unchecked), but a lost
	// half checked state still says it (#6946, whether focused or not).
	box := func(checked string) *FocusedElement {
		return &FocusedElement{Role: ptr("button"), Name: ptr("Edit"), NodeID: 7, Context: []ContextItem{
			{Role: "checkbox", Name: "Done", Focusable: true, State: AXState{Checked: ptr(checked)}}}}
	}
	for _, c := range []struct {
		from, to string
		want     [][]string
	}{
		{"true", "false", nil},
		{"false", "true", [][]string{{"checked"}}},
		{"mixed", "false", [][]string{{"not checked"}}},
	} {
		if got := NVDAUtteranceList(nil, nil, box(c.to), box(c.from)); !reflect.DeepEqual(got, c.want) && (len(got) != 0 || len(c.want) != 0) {
			t.Errorf("ancestor check box %s to %s: %q, want %q", c.from, c.to, got, c.want)
		}
	}
	// VoiceOver's feed doesn't depend on whether they can take focus.
	for _, c := range []struct{ cur, prev *FocusedElement }{
		{row(false, "true"), row(true, "false")}, {named(false), named(true)}, {box("false"), box("true")},
	} {
		want := Announce(c.cur, c.prev, "")
		for _, fe := range []*FocusedElement{c.cur, c.prev} {
			for i := range fe.Context {
				fe.Context[i].Focusable = !fe.Context[i].Focusable
			}
		}
		if got := Announce(c.cur, c.prev, ""); !reflect.DeepEqual(got, want) {
			t.Errorf("VoiceOver, focusable flipped: %q, want %q", got, want)
		}
	}
	// The first change stores the cache: a layout row's next change compares
	// with the states it had, so a lost one is said, until focus moves.
	var st NVDAAncestorStates
	step := func(cur, prev *FocusedElement) [][]string {
		cur.TrackAncestorStates, cur.LastAncestorStates = true, st
		got := NVDAUtteranceList(nil, nil, cur, prev)
		st = NVDAAncestorStatesAfter(nil, cur, prev)
		return got
	}
	for _, c := range []struct {
		name      string
		cur, prev *FocusedElement
		want      [][]string
	}{
		{"tracked, selected", row(true, "false"), row(false, "false"), [][]string{{"selected"}, {"selected"}}},
		{"tracked, unselected", row(false, "false"), row(true, "false"), nil},
		{"focus moved", func() *FocusedElement { fe := row(true, "false"); fe.NodeID = 5; return fe }(), row(false, "false"), [][]string{{"Star", "toggle button", "not pressed"}}},
	} {
		if got := step(c.cur, c.prev); !reflect.DeepEqual(got, c.want) && (len(got) != 0 || len(c.want) != 0) {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
	if !reflect.DeepEqual(st, NVDAAncestorStates{}) {
		t.Errorf("after focus moved: %v, want none", st)
	}
	// An ancestor's aria-invalid changing alone isn't heard; its next heard
	// change says it too. A presented (named) group, its cache filled.
	group := func(invalid *string, expanded bool) *FocusedElement {
		return &FocusedElement{Role: ptr("button"), Name: ptr("Pick"), NodeID: 6, Context: []ContextItem{
			{Role: "group", Name: "Address", State: AXState{Invalid: invalid, Expanded: ptr(expanded)}}}}
	}
	for _, c := range []struct {
		name      string
		cur, prev *FocusedElement
		want      [][]string
	}{
		{"ancestor invalid", group(ptr("true"), false), group(nil, false), nil},
		{"ancestor expanded", group(ptr("true"), true), group(ptr("true"), false), [][]string{{"expanded", "invalid entry"}}},
		{"ancestor collapsed", group(ptr("true"), false), group(ptr("true"), true), [][]string{{"collapsed"}}},
	} {
		if got := step(c.cur, c.prev); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
	if got := Announce(group(ptr("true"), false), group(nil, false), ""); len(got) != 0 {
		t.Errorf("VoiceOver, ancestor invalid: %q, want nothing", got)
	}
	// Moving focus speaks the ancestors entered, not their states' changes.
	moved := row(true, "true")
	moved.NodeID = 5
	if got, want := AnnounceNVDA(nil, nil, moved, row(false, "true")), []string{"Star", "toggle button", "pressed"}; !reflect.DeepEqual(got, want) {
		t.Errorf("moved: %q, want %q", got, want)
	}
}
