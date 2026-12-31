package preset

import (
	"slices"
	"strings"
	"testing"
)

// nvdaBrailleOf is what NVDA's braille display shows for fe focused from
// nothing: its context and its object, as the session joins them.
func nvdaBrailleOf(s *NVDASettings, fe *FocusedElement) string {
	ctx, obj, _ := NVDABrailleFocus(nil, s, fe, nil)
	return strings.TrimSpace(ctx + " " + obj)
}

// NVDA's braille role labels are labels.py's roleLabels.
func TestNVDABrailleRoleLabels(t *testing.T) {
	for _, c := range []struct {
		role, name string
		state      AXState
		want       string
	}{
		{"button", "Okay", AXState{}, "Okay btn"},
		{"link", "Home", AXState{}, "Home lnk"},
		{"textbox", "City", AXState{Editable: true}, "City edt"},
		// A combo box's typed popup has no braille label: its spoken one.
		{"combobox", "Fruit", AXState{Expanded: ptr(false)}, "Fruit + opens list cbo"},
		{"listbox", "Fruits", AXState{}, "Fruits lst"},
		{"dialog", "Settings", AXState{}, "Settings dlg"},
		{"treeitem", "", AXState{}, "tvitem"},
		{"img", "Logo", AXState{}, "Logo gra"},
		{"progressbar", "Upload", AXState{ValueText: ptr("50%")}, "Upload 50% prgbar"},
		{"tab", "General", AXState{Selected: ptr(true)}, "General sel tab"},
		{"switch", "Wi-Fi", AXState{Checked: ptr("true")}, "Wi-Fi ⣏⣿⣹ swtch"},
		{"heading", "Top", AXState{Level: ptr(2)}, "Top h2"},
		{"link", "Old", AXState{Visited: true}, "Old vlnk"},
		{"listbox", "Picks", AXState{Multiselectable: true}, "Picks lst"}, // reportMultiSelect off, NVDA's default
		{"menuitem", "Open", AXState{}, "Open"},                           // a silent role with a name
		{"menuitem", "", AXState{}, "mnuitem"},
		{"region", "News", AXState{}, "News rgn"},
		{"graphics-symbol", "Star", AXState{}, "Star gra"},
		{"graphics-document", "Chart", AXState{}, "Chart doc"},
		{"sectionfooter", "Card actions", AXState{}, "Card actions grp"},
		{"button", "Go", AXState{RoleDescription: ptr("action")}, "Go action"},
	} {
		role, name := c.role, c.name
		fe := &FocusedElement{Role: &role, Name: &name, AXState: c.state}
		if got := nvdaBrailleOf(nil, fe); got != c.want {
			t.Errorf("%s %q: %q, want %q", c.role, c.name, got, c.want)
		}
	}
	multi := NVDADefaults()
	multi.ReportMultiSelect = true
	listbox, picks := "listbox", "Picks"
	if got := nvdaBrailleOf(&multi, &FocusedElement{Role: &listbox, Name: &picks, AXState: AXState{Multiselectable: true}}); got != "Picks mslst" {
		t.Errorf("multi-select list with reportMultiSelect: %q, want \"Picks mslst\"", got)
	}
	// A radio button and a check box, with their state cells.
	radio, check := "radio", "checkbox"
	name := "Small"
	if got := nvdaBrailleOf(nil, &FocusedElement{Role: &radio, Name: &name, AXState: AXState{Checked: ptr("false")}}); got != "Small ⣏⣀⣹ rbtn" {
		t.Errorf("radio: %q", got)
	}
	if got := nvdaBrailleOf(nil, &FocusedElement{Role: &check, Name: &name, AXState: AXState{Checked: ptr("true")}}); got != "Small ⣏⣿⣹ chk" {
		t.Errorf("check box: %q", got)
	}
}

// getPropertiesBraille(name, role), the braille message of an alert or a
// toast: the name and the role's label alone.
func TestNVDABrailleNameRole(t *testing.T) {
	for _, c := range []struct {
		role, name string
		state      AXState
		desc       string
		want       string
	}{
		{"alert", "Saved", AXState{}, "", "Saved alert"},         // no braille label: the spoken one
		{"alert", "", AXState{}, "Your file was saved", "alert"}, // the description left out
		{"window", "Reminder", AXState{}, "", "Reminder wnd"},
		{"button", "Go", AXState{RoleDescription: ptr("action"), Pressed: ptr("true")}, "", "Go tgbtn"}, // no states or role description: NVDA's toggle button role
		{"menuitem", "Open", AXState{}, "", "Open"},                                                     // a silent role with a name
	} {
		role, name, desc := c.role, c.name, c.desc
		fe := &FocusedElement{Role: &role, Name: &name, Description: &desc, AXState: c.state}
		if got := NVDABrailleNameRole(nil, fe); got != c.want {
			t.Errorf("%s %q: %q, want %q", c.role, c.name, got, c.want)
		}
	}
	if got := NVDABrailleNameRole(nil, nil); got != "" {
		t.Errorf("nil: %q", got)
	}
}

// NVDA's braille state labels are labels.py's positiveStateLabels and
// negativeStateLabels, in NVDA's state order.
func TestNVDABrailleStateCells(t *testing.T) {
	for _, c := range []struct {
		role  string
		state AXState
		want  string
	}{
		{"checkbox", AXState{Checked: ptr("true")}, "Agree ⣏⣿⣹ chk"},
		{"checkbox", AXState{Checked: ptr("false")}, "Agree ⣏⣀⣹ chk"},
		{"checkbox", AXState{Checked: ptr("mixed")}, "Agree ⣏⣸⣹ chk"},
		{"checkbox", AXState{Checked: ptr("false"), Required: true, Disabled: true}, "Agree unavailable ⣏⣀⣹ req chk"},
		{"button", AXState{Pressed: ptr("true")}, "Agree ⢎⣿⡱ tgbtn"},
		{"button", AXState{Pressed: ptr("false")}, "Agree ⢎⣀⡱ tgbtn"},
		{"button", AXState{HasPopup: ptr("true"), Expanded: ptr(true)}, "Agree - submnu mnubtn"},
		{"option", AXState{Selected: ptr(false)}, "Agree nsel"},
		{"option", AXState{Selected: ptr(true)}, "Agree"}, // a selected list item's "sel" isn't shown on focus
		{"textbox", AXState{Editable: true, Required: true, Invalid: ptr("true"), ReadOnly: true, Multiline: true}, "Agree ro req invalid mln edt"},
		{"textbox", AXState{Editable: true, Autocomplete: ptr("list")}, "Agree ... edt"},
	} {
		role, name := c.role, "Agree"
		fe := &FocusedElement{Role: &role, Name: &name, AXState: c.state}
		if got := nvdaBrailleOf(nil, fe); got != c.want {
			t.Errorf("%s %+v: %q, want %q", c.role, c.state, got, c.want)
		}
	}
}

// The author's aria-brailleroledescription replaces the role label
// (ia2Web's roleTextBraille); aria-braillelabel is never used by NVDA, so
// the name stays: VoiceOver shows both.
func TestNVDABrailleRoleDescription(t *testing.T) {
	role, name := "button", "Okay"
	fe := &FocusedElement{Role: &role, Name: &name}
	fe.BrailleLabel, fe.BrailleRoleDescription = "OK", "bttn"
	if got := nvdaBrailleOf(nil, fe); got != "Okay bttn" {
		t.Errorf("NVDA braille %q, want \"Okay bttn\"", got)
	}
	sub := VoiceOverBrailleSubstitutions(fe, "", VoiceOverOptions{})
	if got := VoiceOverBrailleLine(AnnounceWith(fe, nil, "", VoiceOverOptions{}), sub); got != "OK bttn" {
		t.Errorf("VoiceOver braille %q, want \"OK bttn\"", got)
	}
	// aria-braillelabel alone changes nothing for NVDA.
	fe.BrailleRoleDescription = ""
	if got := nvdaBrailleOf(nil, fe); got != "Okay btn" {
		t.Errorf("NVDA braille with aria-braillelabel alone %q, want \"Okay btn\"", got)
	}
	// It wins over aria-roledescription, which wins over the role.
	fe.RoleDescription, fe.BrailleRoleDescription = ptr("push button"), "pbtn"
	if got := nvdaBrailleOf(nil, fe); got != "Okay pbtn" {
		t.Errorf("both role descriptions: %q, want \"Okay pbtn\"", got)
	}
	// Speech is unchanged: NVDA says neither braille attribute.
	if said := strings.Join(AnnounceNVDA(nil, nil, fe, nil), ", "); strings.Contains(said, "OK") || strings.Contains(said, "pbtn") {
		t.Errorf("NVDA says %q, with a braille attribute", said)
	}
	// A focus ancestor's too.
	cell := &FocusedElement{Role: &role, Name: &name, Context: []ContextItem{
		{Role: "group", Name: "Sort by", State: AXState{BrailleRoleDescription: "grp2", BrailleLabel: "Sort"}},
	}}
	if got := nvdaBrailleOf(nil, cell); got != "Sort by grp2 Okay btn" {
		t.Errorf("ancestor: %q, want \"Sort by grp2 Okay btn\"", got)
	}
}

// On focus the display starts at the first focus ancestor that is new
// (focusContextPresentation "changedContext"); a landmark is "lmk navi".
func TestNVDABrailleFocusContext(t *testing.T) {
	link, home, news := "link", "Home", "News"
	nav := ContextItem{Role: "navigation", Name: "Main"}
	list := ContextItem{Role: "list"}
	prev := &FocusedElement{Role: &link, Name: &home, NodeID: 1, Context: []ContextItem{nav, list}}
	ctx, obj, moved := NVDABrailleFocus(nil, nil, prev, nil)
	if ctx != "Main lmk navi lst" || obj != "Home lnk" || !moved {
		t.Errorf("first focus: %q %q %v", ctx, obj, moved)
	}
	cur := &FocusedElement{Role: &link, Name: &news, NodeID: 2, Context: []ContextItem{nav, list}}
	if ctx, obj, moved := NVDABrailleFocus(nil, nil, cur, prev); ctx != "" || obj != "News lnk" || !moved {
		t.Errorf("same context: %q %q %v", ctx, obj, moved)
	}
	// The same element changed: its text now, not moved.
	check, name := "checkbox", "Agree"
	was := &FocusedElement{Role: &check, Name: &name, NodeID: 3, AXState: AXState{Checked: ptr("false")}}
	now := &FocusedElement{Role: &check, Name: &name, NodeID: 3, AXState: AXState{Checked: ptr("true")}}
	if ctx, obj, moved := NVDABrailleFocus(nil, nil, now, was); ctx != "" || obj != "Agree ⣏⣿⣹ chk" || moved {
		t.Errorf("changed: %q %q %v", ctx, obj, moved)
	}
}

// A browse mode field's text where it starts and ends on the line.
func TestNVDABrailleFields(t *testing.T) {
	for _, c := range []struct {
		f       BrowseField
		cat     BrowseCategory
		content string
		start   string
		end     string
	}{
		{BrowseField{Role: "link", Name: "Home", Content: "Home"}, BrowseSingleLine, "Home", "lnk", ""},
		{BrowseField{Role: "heading", Name: "Top", Content: "Top", AXState: AXState{Level: ptr(2)}}, BrowseSingleLine, "Top", "h2", ""},
		{BrowseField{Role: "list", Items: 3}, BrowseContainer, "", "lst3", "lst end"},
		{BrowseField{Role: "navigation", Name: "Main"}, BrowseContainer, "", "Main lmk navi", ""},
		{BrowseField{Role: "button", Name: "Okay", Content: "Okay", AXState: AXState{BrailleRoleDescription: "bttn", BrailleLabel: "OK"}}, BrowseSingleLine, "Okay", "bttn", ""},
		{BrowseField{Role: "checkbox", Name: "Agree", NameExplicit: true, LabelVisible: true, AXState: AXState{Checked: ptr("true")}}, BrowseSingleLine, "", "⣏⣿⣹ chk", ""},
		{BrowseField{Role: "textbox", Name: "City", NameExplicit: true, Editable: true}, BrowseSingleLine, "", "City edt", ""},
		{BrowseField{Role: "textbox", Name: "Notes", NameExplicit: true, Editable: true, AXState: AXState{Multiline: true}}, BrowseContainer, "", "Notes mln edt", "edt end"},
		{BrowseField{Role: "separator"}, BrowseMarker, "", "⠤⠤⠤⠤⠤", ""},
		{BrowseField{Role: "table", Rows: 2, Columns: 2}, BrowseContainer, "", "tbl", "tbl end"},
		{BrowseField{Role: "cell", Cell: &BrowseTableCell{Row: 2, Column: 1, RowSpan: 1, ColumnSpan: 1, ColumnHeaders: "Name"}}, BrowseCell, "", "r2 Name c1", ""},
	} {
		if got := NVDABrailleFieldStart(nil, nil, c.f, c.cat, c.content); got != c.start {
			t.Errorf("%s start: %q, want %q", c.f.Role, got, c.start)
		}
		if got := NVDABrailleFieldEnd(nil, c.f, c.cat); got != c.end {
			t.Errorf("%s end: %q, want %q", c.f.Role, got, c.end)
		}
	}
}

// DescribeAnnouncement renders NVDA's braille after NVDA's feed.
func TestDescribeAnnouncementNVDABraille(t *testing.T) {
	s := State{Announcement: []Announcement{
		{Text: "Okay", VoiceOver: true, NVDA: true},
		{Text: "button", VoiceOver: true, NVDA: true},
		{Text: "OK bttn", Braille: true},
		{Text: "Okay bttn", NVDABraille: true},
	}}
	want := "VoiceOver said, in order:\n- Okay\n- button\nVoiceOver braille: OK bttn\nNVDA said the same.\nNVDA braille: Okay bttn"
	if got := DescribeAnnouncement(s); got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
	alone := State{Announcement: []Announcement{{Text: "Saved", NVDABraille: true}}}
	if got := DescribeAnnouncement(alone); got != "VoiceOver said nothing this turn.\nNVDA said the same.\nNVDA braille: Saved" {
		t.Errorf("braille alone: %q", got)
	}
	// A text field's cursor row, lined up under its cells.
	field := State{Announcement: []Announcement{{Text: "Name edt cat\n            ⣀", NVDABraille: true}}}
	if got, want := DescribeAnnouncement(field), "VoiceOver said nothing this turn.\nNVDA said the same.\nNVDA braille: Name edt cat\n                          ⣀"; got != want {
		t.Errorf("cursor row: got\n%s\nwant\n%s", got, want)
	}
}

// A focused text field's region after its caret moved or its text changed
// (NVDABrailleField): its properties and its line at the caret, with ⣀
// (cursorShapeFocus, dots 7-8) under the caret's cell or each selected
// cell (SELECTION_SHAPE) on a row of its own.
func TestNVDABrailleFieldsCaret(t *testing.T) {
	textbox, name, notes, placeholder := "textbox", "Name", "Notes", "Your name"
	input := &FocusedElement{Role: &textbox, Name: &name, NodeID: 1, AXState: AXState{Placeholder: &placeholder}}
	area := &FocusedElement{Role: &textbox, Name: &notes, NodeID: 2, AXState: AXState{Multiline: true}}
	// link is a rich text editor's second line "See the docs now" with a
	// link on "the docs" (offsets 4-11) as NVDA's braille has it: "lnk"
	// and its blank cells mapped to the link's start.
	link := func(c NVDABrailleCaret) NVDABrailleCaret {
		c.Value, c.Line = "Notes\nSee the docs now\n", "See lnk the docs now"
		c.Offs = []int{0, 1, 2, 3, 4, 4, 4, 4, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15}
		c.Content = make([]bool, len(c.Offs))
		for i := range c.Content {
			c.Content[i] = i < 4 || i >= 8
		}
		return c
	}
	for _, c := range []struct {
		name string
		fe   *FocusedElement
		c    NVDABrailleCaret
		want string
	}{
		// After the text: the blank cell TextInfoRegion adds.
		{"typed", input, NVDABrailleCaret{Value: "cat", Line: "cat", First: true, Cursor: 3}, "Name edt cat\n            ⣀"},
		{"on t", input, NVDABrailleCaret{Value: "cat", Line: "cat", First: true, Cursor: 2}, "Name edt cat\n           ⣀"},
		{"selected", input, NVDABrailleCaret{Value: "cat", Line: "cat", First: true, Cursor: -1, SelStart: 0, SelEnd: 2}, "Name edt cat\n         ⣀⣀"},
		// Empty: its placeholder, the cursor after it.
		{"empty", input, NVDABrailleCaret{Line: "", First: true, Cursor: 0}, "Name edt Your name\n                   ⣀"},
		{"first line", area, NVDABrailleCaret{Value: "one\ntwo", Line: "one", First: true, Cursor: 0}, "Notes mln edt one\n              ⣀"},
		{"first line with context", area, NVDABrailleCaret{Value: "one\ntwo", Line: "one", First: true, Context: "N lmk navi", Cursor: 0}, "N lmk navi Notes mln edt one\n                         ⣀"},
		// Another line: alone (hidePreviousRegions).
		{"next line", area, NVDABrailleCaret{Value: "one\ntwo", Line: "two", Cursor: 1}, "two\n ⣀"},
		{"blank line", area, NVDABrailleCaret{Value: "one\n", Line: "", Cursor: 0}, "\n⣀"},
		// The selection past the line's end: its blank cell too.
		{"line break selected", area, NVDABrailleCaret{Value: "one\ntwo", Line: "one", First: true, Cursor: -1, SelStart: 2, SelEnd: 4}, "Notes mln edt one\n                ⣀⣀"},
		// Leading blanks stay as cells.
		{"indented", area, NVDABrailleCaret{Value: "x\n  two", Line: "  two", Cursor: 3}, "  two\n   ⣀"},
		{"context", input, NVDABrailleCaret{Value: "c", Line: "c", First: true, Cursor: 1, Context: "F lmk form"}, "F lmk form Name edt c\n                     ⣀"},
		// A rich text editor's line with its control fields' text (Offs):
		// the cursor on the first content at or after the caret, the field
		// text before it skipped (on the space before the link, which "lnk"'s
		// blank cell stands in for, that cell); the selection over its
		// content only.
		{"rich link start", area, link(NVDABrailleCaret{Cursor: 4}), "See lnk the docs now\n        ⣀"},
		{"rich before link", area, link(NVDABrailleCaret{Cursor: 3}), "See lnk the docs now\n   ⣀"},
		{"rich on e", area, link(NVDABrailleCaret{Cursor: 1}), "See lnk the docs now\n ⣀"},
		{"rich in link", area, link(NVDABrailleCaret{Cursor: 8}), "See lnk the docs now\n            ⣀"},
		{"rich end", area, link(NVDABrailleCaret{Cursor: 16}), "See lnk the docs now\n                    ⣀"},
		{"rich link selected", area, link(NVDABrailleCaret{Cursor: -1, SelStart: 4, SelEnd: 12}), "See lnk the docs now\n        ⣀⣀⣀⣀⣀⣀⣀⣀"},
		{"rich across link", area, link(NVDABrailleCaret{Cursor: -1, SelStart: 1, SelEnd: 6}), "See lnk the docs now\n ⣀⣀⣀⣀⣀⣀⣀⣀⣀"},
		{"rich line break selected", area, link(NVDABrailleCaret{Cursor: -1, SelStart: 13, SelEnd: 17}), "See lnk the docs now\n                 ⣀⣀⣀⣀"},
		{"rich untranslated", area, link(NVDABrailleCaret{Cursor: 4, Untranslated: "⠠"}), "See ⣏⠠ ⣹ lnk the docs now\n     ⣀"},
		{"rich space selected", area, link(NVDABrailleCaret{Cursor: -1, SelStart: 3, SelEnd: 4}), "See lnk the docs now\n   ⣀"},
		{"rich space and t selected", area, link(NVDABrailleCaret{Cursor: -1, SelStart: 3, SelEnd: 5}), "See lnk the docs now\n   ⣀⣀⣀⣀⣀⣀"},
		// The first line: the editor's properties, then the heading's text.
		{"rich heading", area, NVDABrailleCaret{Value: "Notes\n", Line: "h2 Notes", First: true, Cursor: 0,
			Offs: []int{0, 0, 0, 0, 1, 2, 3, 4}, Content: []bool{false, false, false, true, true, true, true, true}}, "Notes mln edt h2 Notes\n                 ⣀"},
		// Ending in field text: no blank cell after it, the cursor on its last.
		{"rich list end", area, NVDABrailleCaret{Value: "One\nTwo\n", Line: "Two lst end", Cursor: 3,
			Offs: []int{0, 1, 2, 2, 2, 2, 2, 2, 2, 2, 2}, Content: []bool{true, true, true, false, false, false, false, false, false, false, false}}, "Two lst end\n          ⣀"},
	} {
		if got := NVDABrailleField(nil, nil, c.fe, c.c); got != c.want {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
		if got := NVDABrailleCellsOf(c.want); strings.Contains(got, "\n") {
			t.Errorf("%s: cells %q", c.name, got)
		}
	}
	// On focus, the text as before, with no cursor row.
	value := "cat"
	focused := *input
	focused.Value = &value
	if got := nvdaBrailleOf(nil, &focused); got != "Name edt cat" {
		t.Errorf("focus: %q", got)
	}
}

// NVDA's braille window (braille/buffers.py), textWrap by default
// (AT_WORD_BOUNDARIES):
// a display's width at a time, broken after a blank cell rather than in a
// word, a word longer than the display cut a cell early with the
// continuation mark (dots 7-8); scrolling back breaks after the first
// blank cells; the cursor's shapes. Then each textWrap value.
func TestNVDABrailleWindow(t *testing.T) {
	if NVDABrailleDisplaySize(0) != 40 || NVDABrailleDisplaySize(20) != 20 {
		t.Errorf("display size: %d, %d", NVDABrailleDisplaySize(0), NVDABrailleDisplaySize(20))
	}
	if NVDABrailleCursorShape(false) != '⣀' || NVDABrailleCursorShape(true) != '⢀' {
		t.Errorf("cursor shapes %q %q, want ⣀ (192) and ⢀ (128)", NVDABrailleCursorShape(false), NVDABrailleCursorShape(true))
	}
	// 69 cells: "lnk ", seven words of 7 and " end of it".
	line := "lnk " + strings.TrimSpace(strings.Repeat("abcdefg ", 7)) + " end of it"
	if n := NVDABrailleLength(line); n != 69 {
		t.Fatalf("length %d", n)
	}
	end, cont := NVDABrailleWindowEnd(line, 0, 40, "")
	// Cell 40 is inside "abcdefg" (cells 36-42): the window ends after the
	// blank cell at 35.
	if end != 36 || cont {
		t.Errorf("first window ends at %d (continued %v), want 36", end, cont)
	}
	if got, want := NVDABrailleWindow(line, 0, 40, ""), line[:35]; got != want {
		t.Errorf("first window %q, want %q", got, want)
	}
	if got, want := NVDABrailleWindow(line, end, 40, ""), line[36:]; got != want {
		t.Errorf("second window %q, want %q", got, want)
	}
	// The window just fitting: no cut.
	if end, cont := NVDABrailleWindowEnd(line, 36, 40, ""); end != 69 || cont {
		t.Errorf("last window ends at %d (%v)", end, cont)
	}
	// A blank cell right after the window: it ends at the display's width.
	exact := strings.Repeat("x", 40) + " y"
	if end, _ := NVDABrailleWindowEnd(exact, 0, 40, ""); end != 40 {
		t.Errorf("exact: ends at %d, want 40", end)
	}
	// No blank cell: cut a cell early, the continuation mark after it.
	long := strings.Repeat("w", 50)
	if end, cont := NVDABrailleWindowEnd(long, 0, 40, ""); end != 39 || !cont {
		t.Errorf("long word: %d %v, want 39 true", end, cont)
	}
	if got, want := NVDABrailleWindow(long, 0, 40, ""), strings.Repeat("w", 39)+"⣀"; got != want {
		t.Errorf("long word window %q, want %q", got, want)
	}
	// Scrolling back from the second window: 40 back, then after the first
	// blank cells from a cell before.
	if got := NVDABrailleWindowBack(line, 36, 40, 0, ""); got != 0 {
		t.Errorf("back from 36: %d, want 0", got)
	}
	if got := NVDABrailleWindowBack(line, 69, 40, 0, ""); got != 36 {
		t.Errorf("back from the end: %d, want 36 (after the blank at 35)", got)
	}
	if got := NVDABrailleWindowBack(line, 69, 40, 50, ""); got != 50 {
		t.Errorf("back with focusToHardLeft at 50: %d", got)
	}
	// braille.textWrap (_calculateWindowRowBufferOffsets,
	// _set_windowEndPos), by value: where the first window ends and whether
	// the continuation mark shows, what it shows, where the next starts
	// (_nextWindow: at the end), and where scrolling back from the end and
	// from the second window starts.
	for _, c := range []struct {
		wrap        NVDABrailleTextWrap
		end         int
		cont        bool
		shown       string
		back, back2 int
	}{
		// Default, its behaviour At word boundaries.
		{"", 36, false, line[:35], 36, 0},
		{NVDABrailleTextWrapDefault, 36, false, line[:35], 36, 0},
		{NVDABrailleTextWrapWordBoundaries, 36, false, line[:35], 36, 0},
		// At word or syllable boundaries: "abcdefg", the word cut at the
		// edge, split where Pyphen's English (NVDA's default region
		// language "en": its British patterns) hyphenates it, "ab-cdefg",
		// with the mark; scrolling back as At word boundaries.
		{NVDABrailleTextWrapSyllableBoundaries, 38, true, line[:38] + "⣀", 36, 0},
		// Off: every cell filled, the word cut with no mark; back a
		// display's width exactly.
		{NVDABrailleTextWrapNone, 40, false, line[:40], 29, 0},
		// Show mark when words are cut: cells 39 and 40 ("d", "e") both
		// non-blank, so a cell early with the mark; back a display's width.
		{NVDABrailleTextWrapMarkWordCuts, 39, true, line[:39] + "⣀", 29, 0},
	} {
		end, cont := NVDABrailleWindowEnd(line, 0, 40, c.wrap)
		if end != c.end || cont != c.cont {
			t.Errorf("%q: first window ends at %d (continued %v), want %d (%v)", c.wrap, end, cont, c.end, c.cont)
		}
		if got := NVDABrailleWindow(line, 0, 40, c.wrap); got != c.shown {
			t.Errorf("%q: first window %q, want %q", c.wrap, got, c.shown)
		}
		if got, want := NVDABrailleWindow(line, end, 40, c.wrap), line[end:]; got != want {
			t.Errorf("%q: second window %q, want %q", c.wrap, got, want)
		}
		if got := NVDABrailleWindowBack(line, 69, 40, 0, c.wrap); got != c.back {
			t.Errorf("%q: back from the end: %d, want %d", c.wrap, got, c.back)
		}
		if got := NVDABrailleWindowBack(line, end, 40, 0, c.wrap); got != c.back2 {
			t.Errorf("%q: back from the second window: %d, want %d", c.wrap, got, c.back2)
		}
		if got := NVDABrailleWindowBack(line, 69, 40, 50, c.wrap); got != 50 {
			t.Errorf("%q: back with focusToHardLeft at 50: %d", c.wrap, got)
		}
		if got, want := NVDABrailleWrapsAtWords(c.wrap), c.wrap != NVDABrailleTextWrapNone && c.wrap != NVDABrailleTextWrapMarkWordCuts; got != want {
			t.Errorf("%q: wraps at words %v, want %v", c.wrap, got, want)
		}
	}
	// At word or syllable boundaries with a real word: "cellular" (cells
	// 35-42) crosses the edge at 40; Pyphen's English splits it
	// cel-lu-lar (3 and 5), and 35+5 isn't before the edge, so the window
	// ends after "cel" with the mark, and the next starts at "lular".
	const words = "lnk Read about refreshable braille cellular and dot pins."
	syl := NVDABrailleTextWrapSyllableBoundaries
	langOf := func(l string) NVDABrailleBuffer {
		return NVDABrailleBuffer{Lang: func(int) string { return l }}
	}
	for _, c := range []struct {
		name string
		text string
		size int
		b    NVDABrailleBuffer
		end  int
		cont bool
	}{
		{"default language", words, 40, NVDABrailleBuffer{}, 38, true},
		{"en_US", words, 40, langOf("en_US"), 38, true},
		{"en_AU (en's dictionary)", words, 40, langOf("en_AU"), 38, true},
		// The language at the word's start (_getLanguageAtBufferPos(end)).
		{"English from the word", words, 40, NVDABrailleBuffer{Lang: func(i int) string {
			if i < 35 {
				return "de"
			}
			return "en_US"
		}}, 38, true},
		// No dictionary here (Pyphen's German isn't embedded), none in
		// Pyphen (Japanese), no language: the word boundary.
		{"de", words, 40, langOf("de"), 35, false},
		{"ja", words, 40, langOf("ja"), 35, false},
		{"no language", words, 40, langOf(""), 35, false},
		// The last point before the edge: 35+5 before 41.
		{"41 cells", words, 41, NVDABrailleBuffer{}, 40, true},
		// No point before the edge: 35+3 isn't before 38.
		{"38 cells", words, 38, NVDABrailleBuffer{}, 35, false},
		// No blank cell after the edge (brailleCells.index's ValueError):
		// the word boundary, unless the buffer has one past the text (a
		// TextInfoRegion's).
		{"last word", words[:43], 40, NVDABrailleBuffer{}, 35, false},
		{"last word, blank cell after", words[:43], 40, NVDABrailleBuffer{End: 44}, 38, true},
	} {
		end, cont := NVDABrailleWindowEndIn(c.text, 0, c.size, syl, c.b)
		if end != c.end || cont != c.cont {
			t.Errorf("syllables, %s: ends at %d (continued %v), want %d (%v)", c.name, end, cont, c.end, c.cont)
		}
		// The other settings don't look at the language nor the end.
		for _, wrap := range []NVDABrailleTextWrap{"", NVDABrailleTextWrapWordBoundaries, NVDABrailleTextWrapNone, NVDABrailleTextWrapMarkWordCuts} {
			e1, c1 := NVDABrailleWindowEndIn(c.text, 0, c.size, wrap, c.b)
			if e2, c2 := NVDABrailleWindowEnd(c.text, 0, c.size, wrap); e1 != e2 || c1 != c2 {
				t.Errorf("%q, %s: %d %v with the buffer, %d %v without", wrap, c.name, e1, c1, e2, c2)
			}
		}
	}
	if got, want := NVDABrailleWindow(words, 0, 40, syl), "lnk Read about refreshable braille cel⣀"; got != want {
		t.Errorf("syllables: first window %q, want %q", got, want)
	}
	if got, want := NVDABrailleWindowIn(words, 38, 40, syl, langOf("en_US")), "lular and dot pins."; got != want {
		t.Errorf("syllables: second window %q, want %q", got, want)
	}
	if got := NVDABrailleWindowBack(words, 38, 40, 0, syl); got != 0 {
		t.Errorf("syllables: back from the second window: %d, want 0", got)
	}
	// A word longer than the display: Off cuts it with no mark, the others
	// a cell early with it.
	if end, cont := NVDABrailleWindowEnd(long, 0, 40, NVDABrailleTextWrapNone); end != 40 || cont {
		t.Errorf("Off, long word: %d %v, want 40 false", end, cont)
	}
	if got, want := NVDABrailleWindow(long, 0, 40, NVDABrailleTextWrapNone), strings.Repeat("w", 40); got != want {
		t.Errorf("Off, long word window %q, want %q", got, want)
	}
	if got, want := NVDABrailleWindow(long, 0, 40, NVDABrailleTextWrapMarkWordCuts), strings.Repeat("w", 39)+"⣀"; got != want {
		t.Errorf("mark word cuts, long word window %q, want %q", got, want)
	}
	// Show mark when words are cut: a blank cell after the window or
	// ending it is no cut, nor is the buffer's end.
	for _, text := range []string{exact, strings.Repeat("x", 39) + " yz", strings.Repeat("x", 40)} {
		if end, cont := NVDABrailleWindowEnd(text, 0, 40, NVDABrailleTextWrapMarkWordCuts); end != 40 || cont {
			t.Errorf("mark word cuts, %q: %d %v, want 40 false", text, end, cont)
		}
	}
	// The row of shapes goes with its cells.
	marked := NVDABrailleWithCursor(line, 40, '⣀')
	if got := NVDABrailleWindow(marked, 0, 40, ""); strings.Contains(got, "\n") {
		t.Errorf("cursor in the next window shown in the first: %q", got)
	}
	if got, want := NVDABrailleWindow(marked, 36, 40, ""), line[36:]+"\n    ⣀"; got != want {
		t.Errorf("cursor's window %q, want %q", got, want)
	}
	// The cursor on the blank cell after the text.
	if got, want := NVDABrailleWindow(NVDABrailleWithCursor("cat", 3, '⢀'), 0, 40, ""), "cat\n   ⢀"; got != want {
		t.Errorf("cursor after the text %q, want %q", got, want)
	}
}

// The regions on focus: the new ancestors', then the focus object's, each
// with its node and whether routing onto it activates it.
func TestNVDABrailleFocusRegions(t *testing.T) {
	link, home := "link", "Home"
	nav := ContextItem{Role: "navigation", Name: "Main", NodeID: 7}
	fe := &FocusedElement{Role: &link, Name: &home, NodeID: 9, Context: []ContextItem{nav}}
	regions, moved := NVDABrailleFocusRegions(nil, nil, fe, nil)
	want := []NVDABrailleRegion{{Text: "Main lmk navi", NodeID: 7}, {Text: "Home lnk", NodeID: 9, Acts: true}}
	if !moved || len(regions) != 2 || regions[0] != want[0] || regions[1] != want[1] {
		t.Errorf("regions %+v (moved %v), want %+v", regions, moved, want)
	}
	// Untranslated braille input in a field: between ⣏ and " ⣹", the
	// cursor after it.
	textbox, name := "textbox", "Name"
	input := &FocusedElement{Role: &textbox, Name: &name, NodeID: 1}
	got, base := NVDABrailleFieldLayout(nil, nil, input, NVDABrailleCaret{Value: "ab", Line: "ab", First: true, Cursor: 2, Untranslated: "⠼", UntranslatedCursor: 1})
	if want := "Name edt ab⣏⠼ ⣹\n             ⣀"; got != want || base != 9 {
		t.Errorf("untranslated: %q (text at %d), want %q at 9", got, base, want)
	}
	// Two cells, the input's cursor routed onto the first: ⣀ under the cell
	// after it.
	got, _ = NVDABrailleFieldLayout(nil, nil, input, NVDABrailleCaret{Value: "ab", Line: "ab", First: true, Cursor: 2, Untranslated: "⠠⠠", UntranslatedCursor: 0})
	if want := "Name edt ab⣏⠠⠠ ⣹\n            ⣀"; got != want {
		t.Errorf("untranslated, cursor 0: %q, want %q", got, want)
	}
}

// The Braille panel's presentation settings in a focused field's region:
// Show cursor off shows no cursor (a selection still marked), each cursor
// shape its own cell (Dots 7 and 8 ⣀, Dot 8 ⢀, All dots ⣿), Show
// selection disabled no selection marks, and reading by paragraph the
// paragraph start marker and a blank cell before the text, the cursor
// after them.
func TestNVDABrailleFieldsPresentation(t *testing.T) {
	textbox, name := "textbox", "Name"
	input := &FocusedElement{Role: &textbox, Name: &name, NodeID: 1}
	typed := NVDABrailleCaret{Value: "cat", Line: "cat", First: true, Cursor: 3}
	selected := NVDABrailleCaret{Value: "cat", Line: "cat", First: true, Cursor: -1, SelStart: 0, SelEnd: 2}
	with := func(f func(s *NVDASettings)) *NVDASettings {
		s := NVDADefaults()
		f(&s)
		return &s
	}
	for _, c := range []struct {
		name string
		s    *NVDASettings
		c    NVDABrailleCaret
		want string
	}{
		{"cursor off", with(func(s *NVDASettings) { s.BrailleShowCursor = false }), typed, "Name edt cat"},
		{"cursor off, selected", with(func(s *NVDASettings) { s.BrailleShowCursor = false }), selected, "Name edt cat\n         ⣀⣀"},
		{"dot 8", with(func(s *NVDASettings) { s.BrailleCursorShapeFocus = 0x80 }), typed, "Name edt cat\n            ⢀"},
		{"all dots", with(func(s *NVDASettings) { s.BrailleCursorShapeFocus = 0xFF }), typed, "Name edt cat\n            ⣿"},
		// The review shape isn't the caret's.
		{"review shape", with(func(s *NVDASettings) { s.BrailleCursorShapeReview = 0xFF }), typed, "Name edt cat\n            ⣀"},
		{"selection disabled", with(func(s *NVDASettings) { s.BrailleShowSelection = NVDABoolFlagDisabled }), selected, "Name edt cat"},
		{"selection enabled", with(func(s *NVDASettings) { s.BrailleShowSelection = NVDABoolFlagEnabled }), selected, "Name edt cat\n         ⣀⣀"},
		{"pilcrow", with(func(s *NVDASettings) { s.BrailleReadByParagraph, s.BrailleParagraphStartMarker = true, "¶" }), typed,
			"Name edt ¶ cat\n              ⣀"},
		{"double space", with(func(s *NVDASettings) { s.BrailleReadByParagraph, s.BrailleParagraphStartMarker = true, " " }), selected,
			"Name edt   cat\n           ⣀⣀"},
		// A marker without reading by paragraph isn't shown.
		{"marker alone", with(func(s *NVDASettings) { s.BrailleParagraphStartMarker = "¶" }), typed, "Name edt cat\n            ⣀"},
	} {
		if got := NVDABrailleField(nil, c.s, input, c.c); got != c.want {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
	// Formatting display Tags, font attributes and spelling errors in
	// speech and braille: a field's runs of formatting
	// (TextInfoRegion._addTextWithFields) each have their tags before them,
	// a blank cell between, the field text mapped to the run's start. The
	// cache is the field's: shown again, the line after a bold end starts
	// with bold's end tag. By default, nothing changes.
	tags := with(func(s *NVDASettings) {
		s.BrailleFontFormattingDisplay = NVDAFontFormattingTags
		SetNVDAFontAttributeReporting(s, 3)
		SetNVDASpellingErrorFlags(s, 5)
	})
	plain, misspelt, bold := TextFormat{}, TextFormat{SpellingError: true}, TextFormat{Bold: true}
	formats := []TextFormat{misspelt, misspelt, misspelt, plain, plain, plain, plain}
	if _, _, _, ok := NVDABrailleTaggedLine(nil, NVDADefaults(), "teh cat", formats, nil); ok {
		t.Error("default settings: the line has tags")
	}
	var fc NVDABrailleFormatCache
	text, offs, content, ok := NVDABrailleTaggedLine(nil, *tags, "teh cat", formats, &fc)
	if want := "⣋⠑⣙ teh ⣋⡑⣙  cat"; text != want || !ok {
		t.Errorf("misspelt word: %q %v, want %q", text, ok, want)
	}
	if want := []int{0, 0, 0, 0, 0, 1, 2, 3, 3, 3, 3, 3, 3, 4, 5, 6}; !slices.Equal(offs, want) {
		t.Errorf("misspelt word's offsets %v, want %v", offs, want)
	}
	if want := []bool{false, false, false, false, true, true, true, false, false, false, false, false, true, true, true, true}; !slices.Equal(content, want) {
		t.Errorf("misspelt word's content %v, want %v", content, want)
	}
	if got, want := NVDABrailleField(nil, tags, input, NVDABrailleCaret{Value: "teh cat", Line: text, First: true, Cursor: 1, Offs: offs, Content: content}),
		"Name edt ⣋⠑⣙ teh ⣋⡑⣙  cat\n              ⣀"; got != want {
		t.Errorf("misspelt word in the field: %q, want %q", got, want)
	}
	fc = NVDABrailleFormatCache{}
	ab := []TextFormat{plain, plain, bold}
	if text, _, _, _ := NVDABrailleTaggedLine(nil, *tags, "a b", ab, &fc); text != "a  ⣋⠃⣙ b" {
		t.Errorf("bold to the end: %q", text)
	}
	if text, _, _, _ := NVDABrailleTaggedLine(nil, *tags, "a b", ab, &fc); text != "⣋⡃⣙ a  ⣋⠃⣙ b" {
		t.Errorf("bold to the end, shown again: %q, want bold's end tag first (the cache kept)", text)
	}
	for review, want := range map[bool]rune{false: '⣿', true: '⢀'} {
		s := NVDADefaults()
		s.BrailleCursorShapeFocus = 0xFF
		if got, ok := NVDABrailleCursorShapeOf(&s, review); got != want || !ok {
			t.Errorf("shape (review %v) = %q %v, want %q", review, got, ok, want)
		}
		s.BrailleShowCursor = false
		if _, ok := NVDABrailleCursorShapeOf(&s, review); ok {
			t.Errorf("shape (review %v) shown with the cursor off", review)
		}
	}
}

// focusContextPresentation "fill" and "scroll": every focus ancestor is a
// region, not only those new since the last focus.
func TestNVDABrailleFocusContextPresentation(t *testing.T) {
	link, home, news := "link", "Home", "News"
	nav := ContextItem{Role: "navigation", Name: "Main"}
	list := ContextItem{Role: "list"}
	prev := &FocusedElement{Role: &link, Name: &home, NodeID: 1, Context: []ContextItem{nav, list}}
	cur := &FocusedElement{Role: &link, Name: &news, NodeID: 2, Context: []ContextItem{nav, list}}
	for _, v := range []NVDABrailleFocusContext{NVDABrailleContextFill, NVDABrailleContextScroll} {
		s := NVDADefaults()
		s.BrailleFocusContextPresentation = v
		if ctx, obj, moved := NVDABrailleFocus(nil, &s, cur, prev); ctx != "Main lmk navi lst" || obj != "News lnk" || !moved {
			t.Errorf("%s, same context: %q %q %v", v, ctx, obj, moved)
		}
	}
	s := NVDADefaults()
	if ctx, _, _ := NVDABrailleFocus(nil, &s, cur, prev); ctx != "" {
		t.Errorf("changedContext, same context: %q", ctx)
	}
}
