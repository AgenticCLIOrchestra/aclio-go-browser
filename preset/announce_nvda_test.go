package preset

import (
	"reflect"
	"testing"
)

// The same events as the VoiceOver tests, in NVDA's wording and order:
// name, role, value, states, description, position, level.

func TestAnnounceNVDAFull(t *testing.T) {
	got := AnnounceNVDA(nil, nil, radioAsc(), nil)
	want := []string{"main landmark", "Prefs", "form", "Sort by", "grouping", "Ascending", "radio button", "checked", "1 of 2"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("AnnounceNVDA =\n%q\nwant\n%q", got, want)
	}
}

func TestAnnounceNVDARoles(t *testing.T) {
	for _, c := range []struct {
		fe   *FocusedElement
		want []string
	}{
		{&FocusedElement{Role: ptr("checkbox"), Name: ptr("Agree"), AXState: AXState{Checked: ptr("false"), Required: true, Invalid: ptr("true")}, Description: ptr("You must agree")},
			[]string{"Agree", "check box", "not checked", "required", "invalid entry", "You must agree"}},
		{&FocusedElement{Role: ptr("checkbox"), Name: ptr("All"), AXState: AXState{Checked: ptr("mixed")}}, []string{"All", "check box", "half checked"}},
		{&FocusedElement{Role: ptr("heading"), Name: ptr("Settings"), AXState: AXState{Level: ptr(2)}}, []string{"Settings", "heading", "level 2"}},
		{&FocusedElement{Role: ptr("combobox"), Name: ptr("Size"), Value: ptr("Large"), AXState: AXState{Expanded: ptr(false), HasPopup: ptr("listbox")}},
			[]string{"Size", "combo box", "Large", "collapsed"}},
		{&FocusedElement{Role: ptr("combobox"), Name: ptr("City"), AXState: AXState{Autocomplete: ptr("list"), Expanded: ptr(false), HasPopup: ptr("listbox")}},
			[]string{"City", "combo box", "collapsed", "has auto complete"}},
		{&FocusedElement{Role: ptr("button"), Name: ptr("Menu"), AXState: AXState{HasPopup: ptr("menu"), Expanded: ptr(true)}}, []string{"Menu", "menu button", "expanded", "subMenu"}},
		{&FocusedElement{Role: ptr("button"), Name: ptr("Share"), AXState: AXState{HasPopup: ptr("dialog")}}, []string{"Share", "menu button", "opens dialog"}},
		{&FocusedElement{Role: ptr("button"), Name: ptr("Bold"), AXState: AXState{Pressed: ptr("true")}}, []string{"Bold", "toggle button", "pressed"}},
		{&FocusedElement{Role: ptr("button"), Name: ptr("Italic"), AXState: AXState{Pressed: ptr("false")}}, []string{"Italic", "toggle button", "not pressed"}},
		{&FocusedElement{Role: ptr("button"), Name: ptr("Next"), AXState: AXState{RoleDescription: ptr("slide"), Disabled: true}}, []string{"Next", "slide", "unavailable"}},
		{&FocusedElement{Role: ptr("button"), Name: ptr("Save"), AXState: AXState{KeyShortcuts: ptr("Control+S")}}, []string{"Save", "button", "Control+S"}},
		{&FocusedElement{Role: ptr("switch"), Name: ptr("Wi-Fi"), AXState: AXState{Checked: ptr("true")}}, []string{"Wi-Fi", "switch", "on"}},
		{&FocusedElement{Role: ptr("switch"), Name: ptr("Wi-Fi"), AXState: AXState{Checked: ptr("false")}}, []string{"Wi-Fi", "switch", "off"}},
		{&FocusedElement{Role: ptr("slider"), Name: ptr("Vol"), Value: ptr("30"), Aria: map[string]string{"aria-valuetext": "30 percent"}}, []string{"Vol", "slider", "30 percent"}},
		{&FocusedElement{Role: ptr("textbox"), Name: ptr("Email"), Value: ptr("a@b.c"), AXState: AXState{ReadOnly: true}}, []string{"Email", "edit", "read only", "a@b.c"}}, // its text after the rest (getObjectSpeech's text content)
		{&FocusedElement{Role: ptr("link"), Name: ptr("Home"), Value: ptr("https://example.com/")}, []string{"Home", "link"}},
		{&FocusedElement{Role: ptr("tab"), Name: ptr("General"), AXState: AXState{Selected: ptr(true)}, PosInSet: ptr(1), SetSize: ptr(3)}, []string{"General", "tab", "selected", "1 of 3"}},
		{&FocusedElement{Role: ptr("menuitem"), Name: ptr("Copy"), PosInSet: ptr(2), SetSize: ptr(4)}, []string{"Copy", "2 of 4"}},
		{&FocusedElement{Role: ptr("menuitemcheckbox"), Name: ptr("Wrap"), AXState: AXState{Checked: ptr("false")}}, []string{"Wrap", "not checked"}},
		{&FocusedElement{Role: ptr("menuitemradio"), Name: ptr("Small"), AXState: AXState{Checked: ptr("true")}}, []string{"Small", "radio menu item", "checked"}},
		{&FocusedElement{Role: ptr("treeitem"), Name: ptr("src"), AXState: AXState{Level: ptr(1), Expanded: ptr(false)}}, []string{"level 1", "src", "collapsed"}},
		{&FocusedElement{Role: ptr("treeitem"), Name: ptr("Docs"), AXState: AXState{Checked: ptr("true")}}, []string{"Docs", "checked"}},
		{&FocusedElement{Role: ptr("treeitem"), Name: ptr("Music"), AXState: AXState{Checked: ptr("false")}}, []string{"Music", "not checked"}},
		{&FocusedElement{Role: ptr("treeitem"), Name: ptr("Photos"), AXState: AXState{Checked: ptr("mixed")}}, []string{"Photos", "half checked"}},
		{&FocusedElement{Role: ptr("option"), Name: ptr("Red"), AXState: AXState{Selected: ptr(false), Checked: ptr("true")}}, []string{"Red", "not selected", "checked"}},
		// A focusable generic element is Chrome's IA2_ROLE_SECTION: "section".
		{&FocusedElement{Role: ptr("generic"), Name: ptr("")}, []string{"section"}},
		{&FocusedElement{Role: ptr("generic"), Name: ptr("Copier")}, []string{"Copier", "section"}},
		{&FocusedElement{Role: ptr("generic"), ChromeRole: "Video", Name: ptr("Intro")}, []string{"Intro", "grouping"}},
		{&FocusedElement{Role: ptr("generic"), ChromeRole: "Canvas", Name: ptr("Chart")}, []string{"Chart", "canvas"}},
		{&FocusedElement{Role: ptr("generic"), ChromeRole: "LabelText", Name: ptr("Name")}, []string{"Name", "label"}},
		{&FocusedElement{Role: ptr("radio"), Name: ptr("Desc"), AXState: AXState{Checked: ptr("false")}}, []string{"Desc", "radio button", "not checked"}},
	} {
		if got := AnnounceNVDA(nil, nil, c.fe, nil); !reflect.DeepEqual(got, c.want) {
			t.Errorf("AnnounceNVDA(%s) = %q, want %q", deref(c.fe.Name), got, c.want)
		}
	}
}

// Landmarks are "… landmark"; unnamed groupings are silent; lists and
// named regions are spoken.
func TestAnnounceNVDAContext(t *testing.T) {
	prev := radioAsc()
	next := radioAsc()
	next.NodeID, next.Name, next.Checked, next.PosInSet = 8, ptr("Descending"), ptr("false"), ptr(2)
	if got, want := AnnounceNVDA(nil, nil, next, prev), []string{"Descending", "radio button", "not checked", "2 of 2"}; !reflect.DeepEqual(got, want) {
		t.Errorf("same group = %q, want %q", got, want)
	}

	nav := &FocusedElement{Role: ptr("link"), Name: ptr("Home"), NodeID: 9,
		Context: []ContextItem{{Role: "navigation", Name: "Primary"}, {Role: "group"}, {Role: "list"}, {Role: "listitem"}}}
	if got, want := AnnounceNVDA(nil, nil, nav, prev), []string{"Primary", "navigation landmark", "list", "Home", "link"}; !reflect.DeepEqual(got, want) {
		t.Errorf("into nav = %q, want %q", got, want)
	}
	for role, want := range map[string]string{"banner": "banner landmark", "contentinfo": "content info landmark",
		"complementary": "complementary landmark", "search": "search landmark", "dialog": "dialog", "toolbar": "tool bar"} {
		fe := &FocusedElement{Role: ptr("button"), Name: ptr("Go"), NodeID: 1, Context: []ContextItem{{Role: role}}}
		if got := AnnounceNVDA(nil, nil, fe, nil); len(got) == 0 || got[0] != want {
			t.Errorf("%s context = %q, want %q first", role, got, want)
		}
	}
}

// On a change, NVDA says the new value and the new states, negative ones
// included.
func TestAnnounceNVDASameElement(t *testing.T) {
	unticked := &FocusedElement{Role: ptr("checkbox"), Name: ptr("Agree"), NodeID: 3, AXState: AXState{Checked: ptr("false")}}
	ticked := &FocusedElement{Role: ptr("checkbox"), Name: ptr("Agree"), NodeID: 3, AXState: AXState{Checked: ptr("true")}}
	if got, want := AnnounceNVDA(nil, nil, ticked, unticked), []string{"checked"}; !reflect.DeepEqual(got, want) {
		t.Errorf("ticked = %q, want %q", got, want)
	}
	if got, want := AnnounceNVDA(nil, nil, unticked, ticked), []string{"not checked"}; !reflect.DeepEqual(got, want) {
		t.Errorf("unticked = %q, want %q", got, want)
	}
	if got := AnnounceNVDA(nil, nil, ticked, ticked); len(got) != 0 {
		t.Errorf("unchanged = %q, want nothing", got)
	}
	// An edit field's value change is silent (its typed characters are
	// echoed instead, see session); a slider's is spoken.
	typed := &FocusedElement{Role: ptr("textbox"), Name: ptr("Email"), NodeID: 4, Value: ptr("a@b")}
	empty := &FocusedElement{Role: ptr("textbox"), Name: ptr("Email"), NodeID: 4}
	if got := AnnounceNVDA(nil, nil, typed, empty); len(got) != 0 {
		t.Errorf("typed = %q, want nothing", got)
	}
	combo := func(v string) *FocusedElement {
		return &FocusedElement{Role: ptr("combobox"), Name: ptr("City"), NodeID: 6, Value: ptr(v), AXState: AXState{Editable: true}}
	}
	if got := AnnounceNVDA(nil, nil, combo("Pa"), combo("P")); len(got) != 0 {
		t.Errorf("editable combo box = %q, want nothing", got)
	}
	slider := func(v string) *FocusedElement {
		return &FocusedElement{Role: ptr("slider"), Name: ptr("Vol"), NodeID: 5, Value: ptr(v)}
	}
	if got, want := AnnounceNVDA(nil, nil, slider("40"), slider("30")), []string{"40"}; !reflect.DeepEqual(got, want) {
		t.Errorf("slider = %q, want %q", got, want)
	}
	if !NVDAEditable(typed) || NVDAEditable(&FocusedElement{Role: ptr("textbox"), AXState: AXState{ReadOnly: true}}) || NVDAEditable(slider("1")) || !NVDAEditable(combo("")) {
		t.Error("NVDAEditable: edit fields and editable elements, not read-only ones")
	}
}

// Groups around an active descendant (inside the focused element) are
// announced as NVDA enters them, and context descriptions after the name
// and role.
func TestAnnounceNVDADescendantContext(t *testing.T) {
	opt := func(id int, name, group string) *ActiveDescendant {
		ad := &ActiveDescendant{Role: ptr("option"), Name: ptr(name), NodeID: id}
		if group != "" {
			ad.Context = []ContextItem{{Role: "group", Name: group}}
		}
		return ad
	}
	lb := func(ad *ActiveDescendant) *FocusedElement {
		return &FocusedElement{Role: ptr("listbox"), Name: ptr("Food"), NodeID: 10, ActiveDescendant: ad}
	}
	if got, want := AnnounceNVDA(nil, nil, lb(opt(11, "Apple", "Fruit")), nil), []string{"Food", "list", "Fruit", "grouping", "Apple", "not selected"}; !reflect.DeepEqual(got, want) {
		t.Errorf("entering = %q, want %q", got, want)
	}
	if got, want := AnnounceNVDA(nil, nil, lb(opt(12, "Pear", "Fruit")), lb(opt(11, "Apple", "Fruit"))), []string{"Pear", "not selected"}; !reflect.DeepEqual(got, want) {
		t.Errorf("same group = %q, want %q", got, want)
	}
	if got, want := AnnounceNVDA(nil, nil, lb(opt(13, "Leek", "Vegetables")), lb(opt(12, "Pear", "Fruit"))), []string{"Vegetables", "grouping", "Leek", "not selected"}; !reflect.DeepEqual(got, want) {
		t.Errorf("next group = %q, want %q", got, want)
	}
	// VoiceOver is unchanged: the same with or without the groups.
	if with, without := Announce(lb(opt(13, "Leek", "Vegetables")), lb(opt(12, "Pear", "Fruit")), ""), Announce(lb(opt(13, "Leek", "")), lb(opt(12, "Pear", "")), ""); !reflect.DeepEqual(with, without) {
		t.Errorf("VoiceOver with groups %q, without %q", with, without)
	}
	dlg := &FocusedElement{Role: ptr("button"), Name: ptr("OK"), Context: []ContextItem{{Role: "alertdialog", Name: "Delete?", Description: "This can't be undone."}}}
	if got, want := AnnounceNVDA(nil, nil, dlg, nil), []string{"Delete?", "dialog", "This can't be undone.", "OK", "button"}; !reflect.DeepEqual(got, want) {
		t.Errorf("dialog = %q, want %q", got, want)
	}
}

// Options: no role when named; "not selected" when unselected, nothing when
// selected on focus; "selected" when it becomes selected.
func TestAnnounceNVDAActiveDescendant(t *testing.T) {
	lb := func(ad *ActiveDescendant) *FocusedElement {
		return &FocusedElement{Role: ptr("listbox"), Name: ptr("Fruit"), NodeID: 10, ActiveDescendant: ad}
	}
	opt := func(id int, name string, selected bool, pos int) *ActiveDescendant {
		return &ActiveDescendant{Role: ptr("option"), Name: ptr(name), NodeID: id, AXState: AXState{Selected: ptr(selected)}, PosInSet: ptr(pos), SetSize: ptr(3)}
	}
	a, b := opt(11, "Apple", true, 1), opt(12, "Banana", false, 2)
	if got, want := AnnounceNVDA(nil, nil, lb(a), nil), []string{"Fruit", "list", "Apple", "1 of 3"}; !reflect.DeepEqual(got, want) {
		t.Errorf("enter = %q, want %q", got, want)
	}
	if got, want := AnnounceNVDA(nil, nil, lb(b), lb(a)), []string{"Banana", "not selected", "2 of 3"}; !reflect.DeepEqual(got, want) {
		t.Errorf("arrow = %q, want %q", got, want)
	}
	if got, want := AnnounceNVDA(nil, nil, lb(opt(12, "Banana", true, 2)), lb(b)), []string{"selected"}; !reflect.DeepEqual(got, want) {
		t.Errorf("select = %q, want %q", got, want)
	}
	hidden := &ActiveDescendant{NodeID: 13, AXState: AXState{Ignored: true}}
	if got := AnnounceNVDA(nil, nil, lb(hidden), lb(a)); len(got) != 0 {
		t.Errorf("hidden item = %q, want nothing", got)
	}
}

// A header's sort order is a state, among the others in NVDA's order.
func TestAnnounceNVDASort(t *testing.T) {
	for sort, want := range map[string]string{"ascending": "sorted ascending", "descending": "sorted descending", "other": "sorted"} {
		fe := &FocusedElement{Role: ptr("columnheader"), Name: ptr("Date"), AXState: AXState{Sort: ptr(sort)}}
		if got := AnnounceNVDA(nil, nil, fe, nil); !reflect.DeepEqual(got, []string{"Date", "column header", want}) {
			t.Errorf("%s: %q", sort, got)
		}
	}
}

// Tracked (the session's oldTreeLevel), the level is compared with the
// last one said first, not the element before; NVDATreeLevelAfter keeps it.
func TestAnnounceNVDATrackedTreeLevel(t *testing.T) {
	item := func(level int, name string, last *int) *FocusedElement {
		return &FocusedElement{Role: ptr("treeitem"), Name: ptr(name), NodeID: level*10 + len(name), AXState: AXState{Level: ptr(level)},
			TrackTreeLevel: true, LastTreeLevel: last}
	}
	button := &FocusedElement{Role: ptr("button"), Name: ptr("Go"), NodeID: 99}
	// After a button (no level), a level 1 item when level 1 was last said: last.
	if got, want := AnnounceNVDA(nil, nil, item(1, "lib", ptr(1)), button), []string{"lib", "level 1"}; !reflect.DeepEqual(got, want) {
		t.Errorf("same as last said = %q, want %q", got, want)
	}
	if got, want := AnnounceNVDA(nil, nil, item(2, "a.go", ptr(1)), button), []string{"level 2", "a.go"}; !reflect.DeepEqual(got, want) {
		t.Errorf("changed = %q, want %q", got, want)
	}
	if got := NVDATreeLevelAfter(nil, item(2, "a.go", ptr(1)), ptr(1)); got == nil || *got != 2 {
		t.Errorf("after a level 2 item: %v", got)
	}
	if got := NVDATreeLevelAfter(nil, button, ptr(3)); got == nil || *got != 3 {
		t.Errorf("after a button: %v, want 3 kept", got)
	}
}

// A tree or list item's level is said first when it changed, else last
// (getPropertiesSpeech's oldTreeLevel); position info off, not at all.
func TestAnnounceNVDATreeLevel(t *testing.T) {
	for _, role := range []string{"treeitem", "listitem"} {
		item := func(id, level int, name string) *FocusedElement {
			return &FocusedElement{Role: ptr(role), Name: ptr(name), NodeID: id, AXState: AXState{Level: ptr(level)}}
		}
		if got, want := AnnounceNVDA(nil, nil, item(2, 1, "lib"), item(1, 1, "src")), []string{"lib", "level 1"}; !reflect.DeepEqual(got, want) {
			t.Errorf("%s, same level = %q, want %q", role, got, want)
		}
		if got, want := AnnounceNVDA(nil, nil, item(3, 2, "a.go"), item(2, 1, "lib")), []string{"level 2", "a.go"}; !reflect.DeepEqual(got, want) {
			t.Errorf("%s, deeper = %q, want %q", role, got, want)
		}
		if got, want := AnnounceNVDA(nil, nil, item(3, 2, "a.go"), nil), []string{"level 2", "a.go"}; !reflect.DeepEqual(got, want) {
			t.Errorf("%s, first = %q, want %q", role, got, want)
		}
		off := NVDADefaults()
		off.ReportPositionInfo = false
		if got, want := AnnounceNVDA(nil, &off, item(3, 2, "a.go"), item(2, 1, "lib")), []string{"a.go"}; !reflect.DeepEqual(got, want) {
			t.Errorf("%s, position info off = %q, want %q", role, got, want)
		}
	}
}

func TestAnnounceNVDASilence(t *testing.T) {
	if got := AnnounceNVDA(nil, nil, nil, radioAsc()); got == nil || len(got) != 0 {
		t.Errorf("nothing focused = %#v, want empty non-nil", got)
	}
	if got := AnnounceNVDA(nil, nil, &FocusedElement{AXState: AXState{Ignored: true}}, nil); len(got) != 0 {
		t.Errorf("ignored = %q", got)
	}
}

// NVDA+Tab speaks the focus object alone (its active descendant when it has
// one), and its role even where focus leaves it unspoken, with
// OutputReason.QUERY's states: "focused" (Chromium's STATE_SYSTEM_FOCUSED on
// the focus), a list item's "selected", ordered by NVDA's State values.
func TestNVDAReportFocus(t *testing.T) {
	opt := &ActiveDescendant{Role: ptr("option"), Name: ptr("Apple"), NodeID: 11, AXState: AXState{Selected: ptr(true)}, PosInSet: ptr(1), SetSize: ptr(3)}
	lb := &FocusedElement{Role: ptr("listbox"), Name: ptr("Fruit"), NodeID: 10, ActiveDescendant: opt,
		Context: []ContextItem{{Role: "main"}}}
	if got, want := NVDAReportFocus(nil, nil, lb), []string{"Apple", "list item", "focused", "selected", "1 of 3"}; !reflect.DeepEqual(got, want) {
		t.Errorf("listbox = %q, want %q", got, want)
	}
	item := &FocusedElement{Role: ptr("menuitem"), Name: ptr("Open"), Context: []ContextItem{{Role: "menu", Name: "File"}}}
	if got, want := NVDAReportFocus(nil, nil, item), []string{"Open", "menu item", "focused"}; !reflect.DeepEqual(got, want) {
		t.Errorf("menu item = %q, want %q", got, want)
	}
	// A link: focused (1), visited (11), linked (12), in that order.
	link := &FocusedElement{Role: ptr("link"), Name: ptr("Home"), AXState: AXState{Visited: true}}
	if got, want := NVDAReportFocus(nil, nil, link), []string{"Home", "link", "focused", "visited", "linked"}; !reflect.DeepEqual(got, want) {
		t.Errorf("link = %q, want %q", got, want)
	}
	// An unselected option: no "not selected" for a query.
	other := &ActiveDescendant{Role: ptr("option"), Name: ptr("Pear"), NodeID: 12, AXState: AXState{Selected: ptr(false)}, PosInSet: ptr(2), SetSize: ptr(3)}
	lb2 := &FocusedElement{Role: ptr("listbox"), Name: ptr("Fruit"), NodeID: 10, ActiveDescendant: other}
	if got, want := NVDAReportFocus(nil, nil, lb2), []string{"Pear", "list item", "focused", "2 of 3"}; !reflect.DeepEqual(got, want) {
		t.Errorf("unselected option = %q, want %q", got, want)
	}
	// "not checked" still is; a modal dialog is "modal", one off screen
	// "off screen".
	box := &FocusedElement{Role: ptr("checkbox"), Name: ptr("Agree"), AXState: AXState{Checked: ptr("false")}}
	if got, want := NVDAReportFocus(nil, nil, box), []string{"Agree", "check box", "focused", "not checked"}; !reflect.DeepEqual(got, want) {
		t.Errorf("check box = %q, want %q", got, want)
	}
	dlg := &FocusedElement{Role: ptr("dialog"), Name: ptr("Settings"), Offscreen: true, AXState: AXState{Modal: true}}
	if got, want := NVDAReportFocus(nil, nil, dlg), []string{"Settings", "dialog", "focused", "modal", "off screen"}; !reflect.DeepEqual(got, want) {
		t.Errorf("dialog = %q, want %q", got, want)
	}
	// A read-only edit field, and the document (Chromium's root web area,
	// read only by default).
	edit := &FocusedElement{Role: ptr("textbox"), Name: ptr("Code"), Value: ptr("42"), AXState: AXState{ReadOnly: true, Editable: true}}
	if got, want := NVDAReportFocus(nil, nil, edit), []string{"Code", "edit", "focused", "read only", "42"}; !reflect.DeepEqual(got, want) {
		t.Errorf("read-only edit = %q, want %q", got, want)
	}
	doc := &FocusedElement{Role: ptr("document"), Name: ptr("Shop")}
	if got, want := NVDAReportFocus(nil, nil, doc), []string{"Shop", "document", "focused", "read only"}; !reflect.DeepEqual(got, want) {
		t.Errorf("document = %q, want %q", got, want)
	}
	// Focus announcements are unchanged.
	if got, want := AnnounceNVDA(nil, nil, link, nil), []string{"Home", "link", "visited"}; !reflect.DeepEqual(got, want) {
		t.Errorf("focus on link = %q, want %q", got, want)
	}
	if got, want := AnnounceNVDA(nil, nil, lb2, nil), []string{"Fruit", "list", "Pear", "not selected", "2 of 3"}; !reflect.DeepEqual(got, want) {
		t.Errorf("focus on listbox = %q, want %q", got, want)
	}
	if got := NVDAReportFocus(nil, nil, nil); got != nil {
		t.Errorf("nil = %q", got)
	}
}

// NVDA+Numpad5 speaks the navigator object with OutputReason.QUERY:
// "focused" only when it is focused, "read only" on the roles Chromium
// gives it by default, "linked" on a link, a list, tree or menu item's
// "selected", and a table's row and column counts after its keyboard
// shortcut.
func TestNVDAReportObject(t *testing.T) {
	table := &FocusedElement{Role: ptr("table"), Name: ptr("Prices"), TableRows: 3, TableColumns: 2,
		AXState: AXState{KeyShortcuts: ptr("Alt+P"), Current: ptr("true")}}
	if got, want := NVDAReportObject(nil, nil, table, false), []string{"Prices", "table", "Alt+P", "with 3 rows and 2 columns", "current"}; !reflect.DeepEqual(got, want) {
		t.Errorf("table = %q, want %q", got, want)
	}
	one := &FocusedElement{Role: ptr("table"), Name: ptr("Row"), TableRows: 1, TableColumns: 0}
	if got, want := NVDAReportObject(nil, nil, one, false), []string{"Row", "table", "with 1 row"}; !reflect.DeepEqual(got, want) {
		t.Errorf("one row = %q, want %q", got, want)
	}
	// Focus never says the counts.
	if got, want := AnnounceNVDA(nil, nil, table, nil), []string{"Prices", "table", "Alt+P", "current"}; !reflect.DeepEqual(got, want) {
		t.Errorf("focus on table = %q, want %q", got, want)
	}
	link := &FocusedElement{Role: ptr("link"), Name: ptr("Home")}
	if got, want := NVDAReportObject(nil, nil, link, false), []string{"Home", "link", "linked"}; !reflect.DeepEqual(got, want) {
		t.Errorf("link = %q, want %q", got, want)
	}
	if got, want := NVDAReportObject(nil, nil, link, true), []string{"Home", "link", "focused", "linked"}; !reflect.DeepEqual(got, want) {
		t.Errorf("focused link = %q, want %q", got, want)
	}
	li := &FocusedElement{Role: ptr("listitem"), Name: ptr("Milk"), PosInSet: ptr(1), SetSize: ptr(2)}
	if got, want := NVDAReportObject(nil, nil, li, false), []string{"Milk", "list item", "read only", "1 of 2"}; !reflect.DeepEqual(got, want) {
		t.Errorf("list item = %q, want %q", got, want)
	}
	opt := &FocusedElement{Role: ptr("option"), Name: ptr("Banana"), PosInSet: ptr(2), SetSize: ptr(3), AXState: AXState{Selected: ptr(true)}}
	if got, want := NVDAReportObject(nil, nil, opt, true), []string{"Banana", "list item", "focused", "selected", "2 of 3"}; !reflect.DeepEqual(got, want) {
		t.Errorf("selected option = %q, want %q", got, want)
	}
	// A menu item with a submenu keeps its expanded state.
	sub := &FocusedElement{Role: ptr("menuitem"), Name: ptr("Recent"), AXState: AXState{HasPopup: ptr("menu"), Expanded: ptr(false)}}
	if got, want := NVDAReportObject(nil, nil, sub, false), []string{"Recent", "menu item", "collapsed", "subMenu"}; !reflect.DeepEqual(got, want) {
		t.Errorf("submenu item = %q, want %q", got, want)
	}
	if got := NVDAReportObject(nil, nil, nil, false); got != nil {
		t.Errorf("nil = %q", got)
	}
}
