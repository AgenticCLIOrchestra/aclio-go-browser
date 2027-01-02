package preset

import (
	"reflect"
	"slices"
	"testing"
)

// The same events as the VoiceOver tests, in NVDA's wording and order:
// name, role, value, states, description, position, level.

func TestAnnounceNVDAFull(t *testing.T) {
	got := AnnounceNVDA(nil, nil, radioAsc(), nil)
	want := []string{"main landmark", "Prefs", "form landmark", "Sort by", "grouping", "Ascending", "radio button", "checked", "1 of 2"}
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
			[]string{"Size", "combo box", "Large", "collapsed", "opens list"}},
		{&FocusedElement{Role: ptr("combobox"), Name: ptr("City"), AXState: AXState{Autocomplete: ptr("list"), Expanded: ptr(false), HasPopup: ptr("listbox")}},
			[]string{"City", "combo box", "collapsed", "has auto complete"}},
		// A placeholder only for an object with navigable text (_hasNavigableText).
		{&FocusedElement{Role: ptr("combobox"), Name: ptr("Fruit"), AXState: AXState{Placeholder: ptr("Pick one"), Expanded: ptr(false)}}, []string{"Fruit", "combo box", "collapsed", "opens list"}},
		{&FocusedElement{Role: ptr("listbox"), Name: ptr("Veg"), AXState: AXState{Placeholder: ptr("Pick one")}}, []string{"Veg", "list"}},
		{&FocusedElement{Role: ptr("combobox"), Name: ptr("Nut"), AXState: AXState{Placeholder: ptr("Pick one"), Editable: true, Expanded: ptr(false)}}, []string{"Nut", "combo box", "collapsed", "editable", "opens list", "Pick one", "blank"}},
		// A plain <div contenteditable>: Chromium's IA2_ROLE_SECTION, editable
		// and multi line (NVDA's test_i7562: "section  multi line  editable"),
		// "blank" when empty (the session reads its line instead).
		{&FocusedElement{Role: ptr("generic"), Aria: map[string]string{"aria-multiline": "false"}, AXState: AXState{Editable: true}}, []string{"section", "editable", "blank"}},
		{&FocusedElement{Role: ptr("generic"), AXState: AXState{Editable: true}}, []string{"section", "multi line", "editable", "blank"}},
		{&FocusedElement{Role: ptr("generic"), Name: ptr("Notes"), AXState: AXState{Editable: true}}, []string{"Notes", "section", "multi line", "editable", "blank"}},
		{&FocusedElement{Role: ptr("button"), Name: ptr("Menu"), AXState: AXState{HasPopup: ptr("menu"), Expanded: ptr(true)}}, []string{"Menu", "menu button", "expanded", "subMenu"}},
		{&FocusedElement{Role: ptr("button"), Name: ptr("Share"), AXState: AXState{HasPopup: ptr("dialog")}}, []string{"Share", "button", "opens dialog"}},
		{&FocusedElement{Role: ptr("button"), Name: ptr("Bold"), AXState: AXState{Pressed: ptr("true")}}, []string{"Bold", "toggle button", "pressed"}},
		{&FocusedElement{Role: ptr("button"), Name: ptr("Italic"), AXState: AXState{Pressed: ptr("false")}}, []string{"Italic", "toggle button", "not pressed"}},
		{&FocusedElement{Role: ptr("button"), Name: ptr("Bold"), AXState: AXState{Pressed: ptr("mixed")}}, []string{"Bold", "toggle button", "not pressed", "half checked"}},
		{&FocusedElement{Role: ptr("button"), Name: ptr("Next"), AXState: AXState{RoleDescription: ptr("slide"), Disabled: true}}, []string{"Next", "slide", "unavailable"}},
		{&FocusedElement{Role: ptr("button"), Name: ptr("Save"), AXState: AXState{KeyShortcuts: ptr("Control+S")}}, []string{"Save", "button", "Control+S"}},
		// The keyboard shortcut as getKeyboardShortcutsSpeech speaks it: a
		// key of one character by its symbol name, whatever its level ("?"
		// and "," are level all), each of the shortcuts two spaces separate;
		// key names and separators as they are.
		{&FocusedElement{Role: ptr("button"), Name: ptr("Help"), AXState: AXState{KeyShortcuts: ptr("Shift+?")}}, []string{"Help", "button", "Shift+question"}},
		{&FocusedElement{Role: ptr("button"), Name: ptr("Help"), AXState: AXState{KeyShortcuts: ptr("?")}}, []string{"Help", "button", "question"}},
		{&FocusedElement{Role: ptr("button"), Name: ptr("Help"), AXState: AXState{KeyShortcuts: ptr("?  Shift+/")}}, []string{"Help", "button", "question  Shift+slash"}},
		{&FocusedElement{Role: ptr("button"), Name: ptr("Next"), AXState: AXState{KeyShortcuts: ptr("Control + ,  Alt, F, N 1")}}, []string{"Next", "button", "Control + comma  Alt, F, N 1"}},
		{&FocusedElement{Role: ptr("button"), Name: ptr("Zoom"), AXState: AXState{KeyShortcuts: ptr("Control+Shift++  Control+PageDown")}}, []string{"Zoom", "button", "Control+Shift+plus  Control+PageDown"}},
		{&FocusedElement{Role: ptr("switch"), Name: ptr("Wi-Fi"), AXState: AXState{Checked: ptr("true")}}, []string{"Wi-Fi", "switch", "on"}},
		{&FocusedElement{Role: ptr("switch"), Name: ptr("Wi-Fi"), AXState: AXState{Checked: ptr("false")}}, []string{"Wi-Fi", "switch", "off"}},
		{&FocusedElement{Role: ptr("slider"), Name: ptr("Vol"), Value: ptr("30"), Aria: map[string]string{"aria-valuetext": "30 percent"}}, []string{"Vol", "slider", "30 percent"}},
		{&FocusedElement{Role: ptr("textbox"), Name: ptr("Email"), Value: ptr("a@b.c"), AXState: AXState{ReadOnly: true}}, []string{"Email", "edit", "read only", "a@b.c"}}, // its text after the rest (getObjectSpeech's text content)
		// Read only whatever the role (the session works it out where the
		// tree CDP gives leaves it out): said for an edit field and a check
		// box, not a spin button (processAndLabelStates drops it there).
		{&FocusedElement{Role: ptr("searchbox"), Name: ptr("Search"), Value: ptr("cats"), AXState: AXState{ReadOnly: true}}, []string{"Search", "edit", "read only", "cats"}},
		{&FocusedElement{Role: ptr("spinbutton"), Name: ptr("Qty"), Value: ptr("3"), AXState: AXState{ReadOnly: true}}, []string{"Qty", "spin button", "3"}},
		{&FocusedElement{Role: ptr("checkbox"), Name: ptr("Agree"), AXState: AXState{Checked: ptr("false"), ReadOnly: true}}, []string{"Agree", "check box", "not checked", "read only"}},
		{&FocusedElement{Role: ptr("link"), Name: ptr("Home"), Value: ptr("https://example.com/")}, []string{"Home", "link"}},
		{&FocusedElement{Role: ptr("tab"), Name: ptr("General"), AXState: AXState{Selected: ptr(true)}, PosInSet: ptr(1), SetSize: ptr(3), NVDAPosInSet: 1, NVDASetSize: 3}, []string{"General", "tab", "selected", "1 of 3"}},
		{&FocusedElement{Role: ptr("menuitem"), Name: ptr("Copy"), PosInSet: ptr(2), SetSize: ptr(4), NVDAPosInSet: 2, NVDASetSize: 4}, []string{"Copy", "2 of 4"}},
		{&FocusedElement{Role: ptr("menuitemcheckbox"), Name: ptr("Wrap"), AXState: AXState{Checked: ptr("false")}}, []string{"Wrap", "not checked"}},
		{&FocusedElement{Role: ptr("menuitemradio"), Name: ptr("Small"), AXState: AXState{Checked: ptr("true")}}, []string{"Small", "radio menu item", "checked"}},
		{&FocusedElement{Role: ptr("treeitem"), Name: ptr("src"), AXState: AXState{Level: ptr(1), Expanded: ptr(false)}}, []string{"level 1", "src", "collapsed"}},
		{&FocusedElement{Role: ptr("treeitem"), Name: ptr("Docs"), AXState: AXState{Checked: ptr("true")}}, []string{"Docs", "checked"}},
		{&FocusedElement{Role: ptr("treeitem"), Name: ptr("Music"), AXState: AXState{Checked: ptr("false")}}, []string{"Music", "not checked"}},
		{&FocusedElement{Role: ptr("treeitem"), Name: ptr("Photos"), AXState: AXState{Checked: ptr("mixed")}}, []string{"Photos", "half checked"}},
		{&FocusedElement{Role: ptr("option"), Name: ptr("Red"), AXState: AXState{Selected: ptr(false), Checked: ptr("true")}}, []string{"Red", "not selected", "checked"}},
		// An aria-roledescription is spoken even for the roles NVDA leaves
		// unspoken on focus (getPropertiesSpeech's roleText).
		{&FocusedElement{Role: ptr("option"), Name: ptr("Apple"), AXState: AXState{RoleDescription: ptr("fruit"), Selected: ptr(false)}, PosInSet: ptr(1), SetSize: ptr(3), NVDAPosInSet: 1, NVDASetSize: 3},
			[]string{"Apple", "fruit", "not selected", "1 of 3"}},
		{&FocusedElement{Role: ptr("menuitem"), Name: ptr("Bold"), AXState: AXState{RoleDescription: ptr("formatting command")}}, []string{"Bold", "formatting command"}},
		{&FocusedElement{Role: ptr("treeitem"), Name: ptr("src"), AXState: AXState{RoleDescription: ptr("folder"), Expanded: ptr(false)}}, []string{"src", "folder", "collapsed"}},
		{&FocusedElement{Role: ptr("listitem"), Name: ptr("Milk"), AXState: AXState{RoleDescription: ptr("grocery")}}, []string{"Milk", "grocery"}},
		// A focusable generic element is Chrome's IA2_ROLE_SECTION: "section".
		{&FocusedElement{Role: ptr("generic"), Name: ptr("")}, []string{"section"}},
		{&FocusedElement{Role: ptr("generic"), Name: ptr("Copier")}, []string{"Copier", "section"}},
		{&FocusedElement{Role: ptr("generic"), ChromeRole: "Video", Name: ptr("Intro")}, []string{"Intro", "grouping"}},
		// A <canvas> is ROLE_SYSTEM_GRAPHIC, IA2_ROLE_CANVAS only with fallback
		// content (kCanvasHasFallback): a graphic without, a canvas with.
		{&FocusedElement{Role: ptr("generic"), ChromeRole: "Canvas", Name: ptr("Chart")}, []string{"Chart", "graphic"}},
		{&FocusedElement{Role: ptr("generic"), ChromeRole: "Canvas", Name: ptr("Chart"), AXState: AXState{CanvasFallback: true}}, []string{"Chart", "canvas"}},
		{&FocusedElement{Role: ptr("generic"), ChromeRole: "LabelText", Name: ptr("Name")}, []string{"Name", "label"}},
		{&FocusedElement{Role: ptr("radio"), Name: ptr("Desc"), AXState: AXState{Checked: ptr("false")}}, []string{"Desc", "radio button", "not checked"}},
		// Chrome's Windows roles for the date, time and colour inputs
		// (IA2_ROLE_DATE_EDITOR, ROLE_SYSTEM_GROUPING, IA2_ROLE_COLOR_CHOOSER),
		// not their ARIA stand-ins'. Focused itself (Chrome's focus not on
		// one of its spin buttons), a date or time input isn't an edit field:
		// no text is read.
		{&FocusedElement{Role: ptr("textbox"), ChromeRole: "Date", Name: ptr("Born")}, []string{"Born", "date edit"}},
		{&FocusedElement{Role: ptr("textbox"), ChromeRole: "DateTime", Name: ptr("Week")}, []string{"Week", "date edit"}},
		{&FocusedElement{Role: ptr("textbox"), ChromeRole: "InputTime", Name: ptr("At")}, []string{"At", "grouping"}},
		// Chrome's focus on a date input's spin button (NVDAFocus): the date
		// editor entered, then the spin button, its name and value Chrome's.
		{&FocusedElement{Role: ptr("textbox"), ChromeRole: "Date", Name: ptr("Born"), NodeID: 3, NVDAFocus: &FocusedElement{
			Role: ptr("spinbutton"), Name: ptr("Month"), Value: ptr("0"), NodeID: 4,
			Context: []ContextItem{{Role: "textbox", ChromeRole: "Date", Name: "Born"}}}}, []string{"Born", "date edit", "Month", "spin button", "0"}},
		{&FocusedElement{Role: ptr("textbox"), ChromeRole: "InputTime", Name: ptr("At"), NodeID: 5, NVDAFocus: &FocusedElement{
			Role: ptr("spinbutton"), Name: ptr("Hours"), Value: ptr("0"), NodeID: 6,
			Context: []ContextItem{{Role: "textbox", ChromeRole: "InputTime", Name: "At"}}}}, []string{"At", "grouping", "Hours", "spin button", "0"}},
		// A media element's control: the grouping entered, then the button.
		{&FocusedElement{Role: ptr("generic"), ChromeRole: "Video", Name: ptr("Intro"), NodeID: 7, NVDAFocus: &FocusedElement{
			Role: ptr("button"), Name: ptr("play"), NodeID: 8,
			Context: []ContextItem{{Role: "generic", ChromeRole: "Video", Name: "Intro"}}}}, []string{"Intro", "grouping", "play", "button"}},
		{&FocusedElement{Role: ptr("button"), ChromeRole: "ColorWell", Name: ptr("Ink"), Value: ptr("#000000")}, []string{"Ink", "color chooser", "0% red 0% green 0% blue"}},
		{&FocusedElement{Role: ptr("button"), ChromeRole: "ColorWell", Name: ptr("Shade"), Value: ptr("#ff8000")}, []string{"Shade", "color chooser", "100% red 50% green 0% blue"}},
		// role=timer is ROLE_SYSTEM_CLOCK; comment and suggestion Chrome's
		// IA2_ROLE_COMMENT and IA2_ROLE_SUGGESTION.
		{&FocusedElement{Role: ptr("timer"), Name: ptr("Countdown")}, []string{"Countdown", "clock"}},
		{&FocusedElement{Role: ptr("comment"), Name: ptr("Note")}, []string{"Note", "comment"}},
		{&FocusedElement{Role: ptr("suggestion"), Name: ptr("Edit")}, []string{"Edit", "suggestion"}},
		// Focused itself, a menu bar or menu is spoken (only entering it as
		// focus ancestor is silent).
		{&FocusedElement{Role: ptr("menubar"), Name: ptr("Main")}, []string{"Main", "menu bar"}},
		{&FocusedElement{Role: ptr("menu"), Name: ptr("File")}, []string{"File", "menu"}},
		// role="math" and a <math> are math; on an <img> with no MathML it
		// is a graphic (ia2Web.Math._get_role, #16007), with MathML math.
		{&FocusedElement{Role: ptr("math"), Name: ptr("x squared")}, []string{"x squared", "math"}},
		{&FocusedElement{Role: ptr("generic"), ChromeRole: "MathMLMath", Name: ptr("y")}, []string{"y", "math"}},
		{&FocusedElement{Role: ptr("math"), Name: ptr("E equals m c squared"), AXState: AXState{MathGraphic: true}}, []string{"E equals m c squared", "graphic"}},
		{&FocusedElement{Role: ptr("math"), Name: ptr("a plus b"), MathSpeech: []string{"a plus b"}}, []string{"a plus b", "math", "a plus b"}},
		// A treegrid is a table to NVDA (ia2Web's Treegrid overlay); its
		// row a tree view item (Chromium's ROLE_SYSTEM_OUTLINEITEM), its
		// role unspoken when named, through a row group too. A row of a
		// table or grid stays a row, even inside a treegrid's cell.
		{&FocusedElement{Role: ptr("treegrid"), Name: ptr("Files")}, []string{"Files", "table"}},
		{&FocusedElement{Role: ptr("row"), Name: ptr("src"), NodeID: 30, AXState: AXState{Level: ptr(1), Expanded: ptr(true)}, NVDAPosInSet: 1, NVDASetSize: 2,
			Context: []ContextItem{{Role: "treegrid", Name: "Files"}}}, []string{"Files", "table", "level 1", "src", "expanded", "1 of 2"}},
		{&FocusedElement{Role: ptr("row"), Name: ptr("lib"), NodeID: 31, AXState: AXState{Expanded: ptr(false)},
			Context: []ContextItem{{Role: "treegrid", Name: "Files"}, {Role: "rowgroup"}}}, []string{"Files", "table", "lib", "collapsed"}},
		{&FocusedElement{Role: ptr("row"), Name: ptr(""), NodeID: 32, Context: []ContextItem{{Role: "treegrid"}}}, []string{"table", "tree view item"}},
		// Chromium's IsInTreeGrid looks at the parent (or a row group's
		// parent) only: a row in a plain group stays a row.
		{&FocusedElement{Role: ptr("row"), Name: ptr("a.go"), NodeID: 35, Context: []ContextItem{{Role: "treegrid", Name: "Files"}, {Role: "group"}}},
			[]string{"Files", "table", "a.go", "row"}},
		{&FocusedElement{Role: ptr("row"), Name: ptr("Ann"), NodeID: 33, Context: []ContextItem{{Role: "grid", Name: "People"}}}, []string{"People", "table", "Ann", "row"}},
		{&FocusedElement{Role: ptr("row"), Name: ptr("x"), NodeID: 34, Context: []ContextItem{{Role: "treegrid", Name: "Files"}, {Role: "row"}, {Role: "gridcell"}, {Role: "table", Name: "Inner"}}},
			[]string{"Files", "table", "cell", "Inner", "table", "x", "row"}},
		// A progress bar with no value nor value text is Chromium's
		// STATE_SYSTEM_MIXED, a busy indicator to NVDA (transformRoleStates),
		// its INDETERMINATE state unspoken; with a value, or a value text, a
		// progress bar. A meter is never one.
		{&FocusedElement{Role: ptr("progressbar"), Name: ptr("Loading"), AXState: AXState{ValueMin: ptr(0.0), ValueMax: ptr(100.0)}}, []string{"Loading", "busy indicator"}},
		{&FocusedElement{Role: ptr("progressbar"), Name: ptr("Upload"), Value: ptr("40")}, []string{"Upload", "progress bar", "40"}},
		{&FocusedElement{Role: ptr("progressbar"), Name: ptr("Step"), Aria: map[string]string{"aria-valuetext": "Waiting"}}, []string{"Step", "progress bar", "Waiting"}},
		{&FocusedElement{Role: ptr("meter"), Name: ptr("Fuel")}, []string{"Fuel", "progress bar"}},
		// An <img> with a <map> is Chromium's IA2_ROLE_IMAGE_MAP; a focused
		// <dt> or <time> its IA2_ROLE_TEXT_FRAME.
		{&FocusedElement{Role: ptr("image"), Name: ptr("Floor plan"), AXState: AXState{ImageMap: true}}, []string{"Floor plan", "image map"}},
		{&FocusedElement{Role: ptr("image"), Name: ptr("Logo")}, []string{"Logo", "graphic"}},
		{&FocusedElement{Role: ptr("term"), Name: ptr("Cat")}, []string{"Cat", "text frame"}},
		{&FocusedElement{Role: ptr("time"), Name: ptr("Noon")}, []string{"Noon", "text frame"}},
		// So are a focused <code>, <em>, <strong>, <sub> and <sup> (or their
		// ARIA roles): ComputeIA2Role's kCode, kEmphasis, kStrong,
		// kSubscript, kSuperscript.
		{&FocusedElement{Role: ptr("code"), Name: ptr("Hello")}, []string{"Hello", "text frame"}},
		{&FocusedElement{Role: ptr("emphasis"), Name: ptr("Hello")}, []string{"Hello", "text frame"}},
		{&FocusedElement{Role: ptr("strong"), Name: ptr("Hello")}, []string{"Hello", "text frame"}},
		{&FocusedElement{Role: ptr("subscript"), Name: ptr("2")}, []string{"2", "text frame"}},
		{&FocusedElement{Role: ptr("superscript"), Name: ptr("2")}, []string{"2", "text frame"}},
		// A row group is Chromium's ROLE_SYSTEM_GROUPING with no IA2 role.
		{&FocusedElement{Role: ptr("rowgroup"), Name: ptr("Totals")}, []string{"Totals", "grouping"}},
		// ARIA DPUB roles, as Chromium exposes them on Windows: its link
		// roles are ROLE_SYSTEM_LINK, doc-biblioentry and doc-endnote
		// ROLE_SYSTEM_LISTITEM (a named one's role unspoken), doc-footnote
		// IA2_ROLE_FOOTNOTE, doc-pagebreak a separator, doc-cover a graphic,
		// doc-subtitle IA2_ROLE_HEADING, doc-tip and doc-notice IA2_ROLE_NOTE,
		// doc-pagefooter / doc-pageheader IA2_ROLE_FOOTER / HEADER, doc-chapter
		// and the like IA2_ROLE_LANDMARK with no landmark attribute
		// ("landmark" alone); doc-abstract and the like IA2_ROLE_SECTION.
		{&FocusedElement{Role: ptr("doc-noteref"), Name: ptr("1")}, []string{"1", "link"}},
		{&FocusedElement{Role: ptr("doc-backlink"), Name: ptr("Back")}, []string{"Back", "link"}},
		{&FocusedElement{Role: ptr("doc-biblioref"), Name: ptr("[3]"), AXState: AXState{Visited: true}}, []string{"[3]", "link", "visited"}},
		{&FocusedElement{Role: ptr("doc-glossref"), Name: ptr("lemma")}, []string{"lemma", "link"}},
		{&FocusedElement{Role: ptr("doc-biblioentry"), Name: ptr("Smith 2020")}, []string{"Smith 2020"}},
		{&FocusedElement{Role: ptr("doc-endnote"), Name: ptr("")}, []string{"list item"}},
		{&FocusedElement{Role: ptr("doc-footnote"), Name: ptr("Note")}, []string{"Note", "foot note"}},
		{&FocusedElement{Role: ptr("doc-pagebreak"), Name: ptr("Page 5")}, []string{"Page 5", "separator"}},
		{&FocusedElement{Role: ptr("doc-cover"), Name: ptr("Cover")}, []string{"Cover", "graphic"}},
		{&FocusedElement{Role: ptr("doc-subtitle"), Name: ptr("A tale")}, []string{"A tale", "heading"}},
		{&FocusedElement{Role: ptr("doc-tip"), Name: ptr("Hint")}, []string{"Hint", "note"}},
		{&FocusedElement{Role: ptr("doc-notice"), Name: ptr("Warning")}, []string{"Warning", "note"}},
		{&FocusedElement{Role: ptr("doc-pagefooter"), Name: ptr("Foot")}, []string{"Foot", "footer"}},
		{&FocusedElement{Role: ptr("doc-pageheader"), Name: ptr("Head")}, []string{"Head", "header"}},
		{&FocusedElement{Role: ptr("doc-chapter"), Name: ptr("One")}, []string{"One", "landmark"}},
		{&FocusedElement{Role: ptr("doc-toc"), Name: ptr("Contents")}, []string{"Contents", "landmark"}},
		{&FocusedElement{Role: ptr("doc-abstract"), Name: ptr("Summary")}, []string{"Summary"}},
		{&FocusedElement{Role: ptr("doc-pullquote"), Name: ptr("Quote")}, []string{"Quote"}},
		// A table's <caption> and a <figcaption>: IA2_ROLE_CAPTION.
		{&FocusedElement{Role: ptr("caption"), Name: ptr("Fruits")}, []string{"Fruits", "caption"}},
		{&FocusedElement{ChromeRole: "Figcaption", Name: ptr("A cat")}, []string{"A cat", "caption"}},
		// WAI-ARIA Graphics: Chromium's ROLE_SYSTEM_GRAPHIC for a
		// graphics-symbol, ROLE_SYSTEM_DOCUMENT for a graphics-document; a
		// scoped <header> / <footer> (sectionheader / sectionfooter) is
		// ROLE_SYSTEM_GROUPING with no IA2 role.
		{&FocusedElement{Role: ptr("graphics-symbol"), Name: ptr("Star")}, []string{"Star", "graphic"}},
		{&FocusedElement{Role: ptr("graphics-document"), Name: ptr("Chart")}, []string{"Chart", "document"}},
		{&FocusedElement{Role: ptr("sectionheader"), Name: ptr("Intro")}, []string{"Intro", "grouping"}},
		{&FocusedElement{Role: ptr("sectionfooter"), Name: ptr("Card actions")}, []string{"Card actions", "grouping"}},
	} {
		if got := AnnounceNVDA(nil, nil, c.fe, nil); !reflect.DeepEqual(got, c.want) {
			t.Errorf("AnnounceNVDA(%s) = %q, want %q", deref(c.fe.Name), got, c.want)
		}
	}
}

// NVDA reads its own position, Chromium's (NVDAPosInSet / NVDASetSize), for
// any role, and only when it makes sense (0 < number <= total); VoiceOver
// keeps PosInSet / SetSize, for its roles.
func TestAnnounceNVDAPosition(t *testing.T) {
	// An option wrapped in a <div>: 1 of 1 to the DOM count, 3 of 5 to Chromium.
	opt := &FocusedElement{Role: ptr("option"), Name: ptr("Cherry"), NodeID: 1, AXState: AXState{Selected: ptr(true)},
		PosInSet: ptr(1), SetSize: ptr(1), NVDAPosInSet: 3, NVDASetSize: 5}
	if got, want := AnnounceNVDA(nil, nil, opt, nil), []string{"Cherry", "3 of 5"}; !reflect.DeepEqual(got, want) {
		t.Errorf("NVDA = %q, want %q", got, want)
	}
	if got, want := Announce(opt, nil, ""), []string{"Cherry", "selected", "1 of 1"}; !reflect.DeepEqual(got, want) {
		t.Errorf("VoiceOver = %q, want %q", got, want)
	}
	// An article in a feed: NVDA has no list of roles.
	art := &FocusedElement{Role: ptr("article"), Name: ptr("News"), NodeID: 2, NVDAPosInSet: 2, NVDASetSize: 4}
	if got := AnnounceNVDA(nil, nil, art, nil); got[len(got)-1] != "2 of 4" {
		t.Errorf("article: NVDA = %q, want it to end in 2 of 4", got)
	}
	if got := Announce(art, nil, ""); slices.Contains(got, "2 of 4") {
		t.Errorf("article: VoiceOver = %q, want no position", got)
	}
	// No position past the total, or without one.
	for _, p := range [][2]int{{6, 5}, {2, 0}, {0, 3}} {
		it := &FocusedElement{Role: ptr("menuitem"), Name: ptr("Copy"), NodeID: 3, NVDAPosInSet: p[0], NVDASetSize: p[1]}
		if got, want := AnnounceNVDA(nil, nil, it, nil), []string{"Copy"}; !reflect.DeepEqual(got, want) {
			t.Errorf("%d of %d: NVDA = %q, want %q", p[0], p[1], got, want)
		}
	}
	// An active descendant's too, on NVDA+Tab (QUERY).
	lb := &FocusedElement{Role: ptr("listbox"), Name: ptr("Fruit"), NodeID: 10, ActiveDescendant: &ActiveDescendant{
		Role: ptr("option"), Name: ptr("Fig"), NodeID: 11, PosInSet: ptr(1), SetSize: ptr(1), NVDAPosInSet: 4, NVDASetSize: 5}}
	if got := NVDAReportFocus(nil, nil, lb); !slices.Contains(got, "4 of 5") || slices.Contains(got, "1 of 1") {
		t.Errorf("NVDA+Tab = %q, want 4 of 5", got)
	}
}

// Landmarks are "… landmark"; unnamed groupings are silent; lists and
// named regions are spoken.
func TestAnnounceNVDAContext(t *testing.T) {
	prev := radioAsc()
	next := radioAsc()
	next.NodeID, next.Name, next.Checked, next.PosInSet, next.NVDAPosInSet = 8, ptr("Descending"), ptr("false"), ptr(2), 2
	if got, want := AnnounceNVDA(nil, nil, next, prev), []string{"Descending", "radio button", "not checked", "2 of 2"}; !reflect.DeepEqual(got, want) {
		t.Errorf("same group = %q, want %q", got, want)
	}
	// The down arrow checks the radio it moves to (README's example).
	next.Checked = ptr("true")
	if got, want := AnnounceNVDA(nil, nil, next, prev), []string{"Descending", "radio button", "checked", "2 of 2"}; !reflect.DeepEqual(got, want) {
		t.Errorf("arrow down = %q, want %q", got, want)
	}

	nav := &FocusedElement{Role: ptr("link"), Name: ptr("Home"), NodeID: 9,
		Context: []ContextItem{{Role: "navigation", Name: "Primary"}, {Role: "group"}, {Role: "list"}, {Role: "listitem"}}}
	if got, want := AnnounceNVDA(nil, nil, nav, prev), []string{"Primary", "navigation landmark", "list", "Home", "link"}; !reflect.DeepEqual(got, want) {
		t.Errorf("into nav = %q, want %q", got, want)
	}
	for role, want := range map[string]string{"banner": "banner landmark", "contentinfo": "content info landmark",
		"complementary": "complementary landmark", "search": "search landmark", "dialog": "dialog", "toolbar": "tool bar",
		// Chrome's ROLE_SYSTEM_CLOCK, IA2_ROLE_COMMENT and IA2_ROLE_SUGGESTION,
		// content to NVDA even unnamed.
		"timer": "clock", "comment": "comment", "suggestion": "suggestion",
		// DPUB roles: IA2_ROLE_LANDMARK with no landmark attribute,
		// IA2_ROLE_NOTE, IA2_ROLE_FOOTNOTE; a table's caption IA2_ROLE_CAPTION.
		"doc-chapter": "landmark", "doc-appendix": "landmark", "doc-tip": "note",
		"doc-footnote": "foot note", "caption": "caption"} {
		fe := &FocusedElement{Role: ptr("button"), Name: ptr("Go"), NodeID: 1, Context: []ContextItem{{Role: role}}}
		if got := AnnounceNVDA(nil, nil, fe, nil); len(got) == 0 || got[0] != want {
			t.Errorf("%s context = %q, want %q first", role, got, want)
		}
	}

	// A DPUB landmark is said by its name and "landmark", but not with
	// reportLandmarks off (isPresentableFocusAncestor: layout); a DPUB
	// section (IA2_ROLE_SECTION) is layout, named or not.
	chapter := &FocusedElement{Role: ptr("doc-noteref"), Name: ptr("1"), NodeID: 3, Context: []ContextItem{{Role: "doc-chapter", Name: "One"}}}
	if got, want := AnnounceNVDA(nil, nil, chapter, nil), []string{"One", "landmark", "1", "link"}; !reflect.DeepEqual(got, want) {
		t.Errorf("into doc-chapter = %q, want %q", got, want)
	}
	noLandmarks := NVDADefaults()
	noLandmarks.ReportLandmarks = false
	if got, want := AnnounceNVDA(nil, &noLandmarks, chapter, nil), []string{"1", "link"}; !reflect.DeepEqual(got, want) {
		t.Errorf("into doc-chapter, reportLandmarks off = %q, want %q", got, want)
	}
	for _, role := range []string{"doc-abstract", "doc-colophon", "doc-credit", "doc-dedication", "doc-epigraph", "doc-example", "doc-pullquote", "doc-qna"} {
		fe := &FocusedElement{Role: ptr("link"), Name: ptr("more"), NodeID: 4, Context: []ContextItem{{Role: role, Name: "Part"}}}
		if got, want := AnnounceNVDA(nil, nil, fe, nil), []string{"more", "link"}; !reflect.DeepEqual(got, want) {
			t.Errorf("into %s = %q, want %q", role, got, want)
		}
	}

	// An alert focus enters says its message text, its Dialog overlay's
	// description (NVDADialogText), after "alert"; not with object
	// descriptions off, and its own description wins. VoiceOver ignores
	// the text: its speech and braille are as without it.
	alertText := func(text, desc string) *FocusedElement {
		return &FocusedElement{Role: ptr("button"), Name: ptr("Save"), NodeID: 5,
			Context: []ContextItem{{Role: "alert", NVDADialogText: text, Description: desc, NodeID: 6}}}
	}
	if got, want := AnnounceNVDA(nil, nil, alertText("Unsaved", ""), nil), []string{"alert", "Unsaved", "Save", "button"}; !reflect.DeepEqual(got, want) {
		t.Errorf("into alert = %q, want %q", got, want)
	}
	noDesc := NVDADefaults()
	noDesc.ReportObjectDescriptions = false
	if got, want := AnnounceNVDA(nil, &noDesc, alertText("Unsaved", ""), nil), []string{"alert", "Save", "button"}; !reflect.DeepEqual(got, want) {
		t.Errorf("into alert, descriptions off = %q, want %q", got, want)
	}
	if got, want := AnnounceNVDA(nil, nil, alertText("Unsaved", "Draft"), nil), []string{"alert", "Draft", "Save", "button"}; !reflect.DeepEqual(got, want) {
		t.Errorf("into described alert = %q, want %q", got, want)
	}
	// Its text changing between two focus moves inside it doesn't enter it
	// again, for either reader.
	moved := alertText("Unsaved, 2 changes", "")
	moved.NodeID, moved.Name = 7, ptr("Discard")
	if got, want := AnnounceNVDA(nil, nil, moved, alertText("Unsaved", "")), []string{"Discard", "button"}; !reflect.DeepEqual(got, want) {
		t.Errorf("alert text changed = %q, want %q", got, want)
	}
	if got := enteredContext(moved.Context, alertText("Unsaved", "").Context); len(got) != 0 {
		t.Errorf("VoiceOver entered %+v, want none", got)
	}
	if with, without := Announce(alertText("Unsaved", ""), nil, ""), Announce(alertText("", ""), nil, ""); !reflect.DeepEqual(with, without) {
		t.Errorf("VoiceOver with the alert's text %q, without %q", with, without)
	}
	if with, without := VoiceOverBrailleContextSubstitutions(alertText("Unsaved", "").Context[0], "", VoiceOverOptions{}),
		VoiceOverBrailleContextSubstitutions(alertText("", "").Context[0], "", VoiceOverOptions{}); !reflect.DeepEqual(with, without) {
		t.Errorf("VoiceOver braille with the alert's text %q, without %q", with, without)
	}

	// A paragraph is layout to NVDA, named or not: it isn't said as focus
	// enters a control inside it.
	for _, name := range []string{"", "Intro"} {
		fe := &FocusedElement{Role: ptr("link"), Name: ptr("terms"), NodeID: 2, Context: []ContextItem{{Role: "paragraph", Name: name}}}
		if got, want := AnnounceNVDA(nil, nil, fe, nil), []string{"terms", "link"}; !reflect.DeepEqual(got, want) {
			t.Errorf("link in paragraph %q = %q, want %q", name, got, want)
		}
	}

	// With an aria-roledescription it is content, even unnamed.
	rd := &FocusedElement{Role: ptr("link"), Name: ptr("docs"), NodeID: 2, Context: []ContextItem{{Role: "paragraph", State: AXState{RoleDescription: ptr("note")}}}}
	if got, want := AnnounceNVDA(nil, nil, rd, nil), []string{"note", "docs", "link"}; !reflect.DeepEqual(got, want) {
		t.Errorf("link in paragraph with roledescription = %q, want %q", got, want)
	}

	// An ancestor's position, Chromium's groupPosition, which FOCUSENTERED
	// keeps: after aria-current and details (getPropertiesSpeech), with
	// reportObjectPositionInformation alone (not reportArticles). A feed is
	// a grouping to NVDA (ROLE_SYSTEM_GROUPING).
	art := &FocusedElement{Role: ptr("link"), Name: ptr("Read"), NodeID: 5, Context: []ContextItem{{Role: "feed", Name: "News"},
		{Role: "article", Name: "Post", NVDAPosInSet: 3, NVDASetSize: 10, State: AXState{Current: ptr("true"), Details: []string{"comment"}}}}}
	if got, want := AnnounceNVDA(nil, nil, art, nil), []string{"News", "grouping", "Post", "article", "current", "has comment", "3 of 10", "Read", "link"}; !reflect.DeepEqual(got, want) {
		t.Errorf("into third article = %q, want %q", got, want)
	}
	noArticles := NVDADefaults()
	noArticles.ReportArticles = false
	if got, want := AnnounceNVDA(nil, &noArticles, art, nil), []string{"News", "grouping", "Post", "article", "current", "has comment", "3 of 10", "Read", "link"}; !reflect.DeepEqual(got, want) {
		t.Errorf("into third article, reportArticles off = %q, want %q", got, want)
	}
	noPosition := NVDADefaults()
	noPosition.ReportPositionInfo = false
	if got, want := AnnounceNVDA(nil, &noPosition, art, nil), []string{"News", "grouping", "Post", "article", "current", "has comment", "Read", "link"}; !reflect.DeepEqual(got, want) {
		t.Errorf("into third article, reportObjectPositionInformation off = %q, want %q", got, want)
	}
	reply := &FocusedElement{Role: ptr("button"), Name: ptr("Reply"), NodeID: 6, Context: []ContextItem{{Role: "comment", Name: "Ann", NVDAPosInSet: 2, NVDASetSize: 2}}}
	if got, want := AnnounceNVDA(nil, nil, reply, nil), []string{"Ann", "comment", "2 of 2", "Reply", "button"}; !reflect.DeepEqual(got, want) {
		t.Errorf("into second comment = %q, want %q", got, want)
	}
	// A nonsensical one (no index, or past the total) isn't said.
	for _, p := range [][2]int{{0, 10}, {11, 10}} {
		fe := &FocusedElement{Role: ptr("button"), Name: ptr("Reply"), NodeID: 6, Context: []ContextItem{{Role: "comment", Name: "Ann", NVDAPosInSet: p[0], NVDASetSize: p[1]}}}
		if got, want := AnnounceNVDA(nil, nil, fe, nil), []string{"Ann", "comment", "Reply", "button"}; !reflect.DeepEqual(got, want) {
			t.Errorf("into comment at %v = %q, want %q", p, got, want)
		}
	}
	// The ancestors NVDA doesn't present stay silent, position and all.
	tree := &FocusedElement{Role: ptr("link"), Name: ptr("Leaf"), NodeID: 7, Context: []ContextItem{{Role: "list"},
		{Role: "listitem", NVDAPosInSet: 2, NVDASetSize: 4}, {Role: "tree", Name: "Files"}, {Role: "treeitem", Name: "src", NVDAPosInSet: 1, NVDASetSize: 3}}}
	if got, want := AnnounceNVDA(nil, nil, tree, nil), []string{"list", "Files", "tree view", "Leaf", "link"}; !reflect.DeepEqual(got, want) {
		t.Errorf("into list item and tree item = %q, want %q", got, want)
	}

	// Tab from a control in a plain paragraph into a link in one with an
	// aria-roledescription enters it: the roledescription tells them apart.
	prevP := &FocusedElement{Role: ptr("textbox"), Name: ptr("q"), NodeID: 1, Context: []ContextItem{{Role: "paragraph"}}}
	if got, want := AnnounceNVDA(nil, nil, rd, prevP), []string{"note", "docs", "link"}; !reflect.DeepEqual(got, want) {
		t.Errorf("into paragraph with roledescription = %q, want %q", got, want)
	}

	// A menu bar, a menu and a menu item say nothing as focus enters them:
	// NVDA cancels its speech instead, cutting off what it said before.
	file := &FocusedElement{Role: ptr("menuitem"), Name: ptr("File"), NodeID: 20, Context: []ContextItem{
		{Role: "navigation", Name: "Primary"}, {Role: "menubar", Name: "Main"}}}
	if got, want := AnnounceNVDA(nil, nil, file, nil), []string{"Primary", "navigation landmark", "File"}; !reflect.DeepEqual(got, want) {
		t.Errorf("into menu bar = %q, want %q", got, want)
	}
	if n, ok := NVDAFocusCancel(nil, file, nil); !ok || n != 2 {
		t.Errorf("into menu bar: cancel %v after %d items, want after 2", ok, n)
	}
	sub := &FocusedElement{Role: ptr("menuitem"), Name: ptr("Open"), NodeID: 21, Context: []ContextItem{
		{Role: "navigation", Name: "Primary"}, {Role: "menubar", Name: "Main"}, {Role: "menuitem", Name: "File"}, {Role: "menu", Name: "File"}}}
	if got, want := AnnounceNVDA(nil, nil, sub, file), []string{"Open"}; !reflect.DeepEqual(got, want) {
		t.Errorf("into menu = %q, want %q", got, want)
	}
	if n, ok := NVDAFocusCancel(nil, sub, file); !ok || n != 0 {
		t.Errorf("into menu: cancel %v after %d items, want after 0", ok, n)
	}
	if _, ok := NVDAFocusCancel(nil, nav, prev); ok {
		t.Error("into nav: NVDA cancelled its speech")
	}
	if got := Announce(file, nil, ""); !slices.Contains(got, "menu bar") {
		t.Errorf("VoiceOver into menu bar = %q, want its menu bar", got)
	}

	// A menu NVDA's focus moves to on a menuStart (shown while the page's
	// focus stays on its button) is spoken as focus: the ancestors it
	// enters, then its name and "menu"; focus coming back to the button
	// enters the button's.
	trigger := &FocusedElement{Role: ptr("button"), Name: ptr("Actions"), NodeID: 22, Context: []ContextItem{{Role: "main"}}}
	popup := &FocusedElement{Role: ptr("menu"), Name: ptr("Actions"), NodeID: 23, Context: []ContextItem{
		{Role: "main"}, {Role: "region", Name: "Tools"}}}
	if got, want := AnnounceNVDA(nil, nil, popup, trigger), []string{"Tools", "region", "Actions", "menu"}; !reflect.DeepEqual(got, want) {
		t.Errorf("menuStart = %q, want %q", got, want)
	}
	if got, want := AnnounceNVDA(nil, nil, trigger, popup), []string{"Actions", "button"}; !reflect.DeepEqual(got, want) {
		t.Errorf("back from the menu = %q, want %q", got, want)
	}

	// A table cell focus enters says where it is, as a focused cell does:
	// its row's and column's headers and numbers, as they changed. Rows stay
	// silent.
	link := func(id int, name string, cell ContextItem) *FocusedElement {
		return &FocusedElement{Role: ptr("link"), Name: ptr(name), NodeID: id, Context: []ContextItem{
			{Role: "table", Name: "People"}, {Role: "row"}, cell}}
	}
	cell := func(name string, row, col int, header string) ContextItem {
		return ContextItem{Role: "cell", Name: name, TableCell: &BrowseTableCell{Table: 5, Row: row, Column: col,
			GridRow: row, GridColumn: col, RowSpan: 1, ColumnSpan: 1, ColumnHeaders: header}}
	}
	ann := link(30, "Ann", cell("", 2, 1, "Name"))
	if got, want := AnnounceNVDA(nil, nil, ann, nil), []string{"People", "table", "row 2", "Name", "column 1", "Ann", "link"}; !reflect.DeepEqual(got, want) {
		t.Errorf("into cell = %q, want %q", got, want)
	}
	mail := link(31, "Mail", cell("", 2, 2, "Contact"))
	if got, want := AnnounceNVDA(nil, nil, mail, ann), []string{"Contact", "column 2", "Mail", "link"}; !reflect.DeepEqual(got, want) {
		t.Errorf("next cell = %q, want %q", got, want)
	}
	if st := NVDATableCellAfter(nil, mail, ann); st != (NVDATableCellState{Table: 5, Row: 2, RowSpan: 1, Column: 2, ColumnSpan: 1}) {
		t.Errorf("cell after = %+v", st)
	}
	// A named cell's aria-roledescription is spoken (getPropertiesSpeech's
	// roleText wins over silentRolesOnFocus), before its place.
	task := cell("Buy milk", 2, 1, "Name")
	task.State.RoleDescription = ptr("task")
	if got, want := AnnounceNVDA(nil, nil, link(34, "Edit", task), nil), []string{"People", "table", "Buy milk", "task", "row 2", "Name", "column 1", "Edit", "link"}; !reflect.DeepEqual(got, want) {
		t.Errorf("named cell with a role description = %q, want %q", got, want)
	}
	named := link(32, "Bob", cell("Bob", 3, 1, "Name"))
	if got, want := AnnounceNVDA(nil, nil, named, mail), []string{"Bob", "row 3", "Name", "column 1", "Bob", "link"}; !reflect.DeepEqual(got, want) {
		t.Errorf("named cell = %q, want %q", got, want)
	}
	spans := cell("", 1, 1, "")
	spans.TableCell.RowSpan, spans.TableCell.ColumnSpan = 2, 3
	if got, want := AnnounceNVDA(nil, nil, link(33, "All", spans), nil), []string{"People", "table", "row 1", "column 1", "through row 2 column 3", "All", "link"}; !reflect.DeepEqual(got, want) {
		t.Errorf("spanning cell = %q, want %q", got, want)
	}
	coordsOff := NVDADefaults()
	coordsOff.ReportTableCellCoords = false
	if got, want := AnnounceNVDA(nil, &coordsOff, ann, nil), []string{"People", "table", "Ann", "link"}; !reflect.DeepEqual(got, want) {
		t.Errorf("unnamed cell, coordinates off = %q, want %q", got, want)
	}
	if got, want := AnnounceNVDA(nil, &coordsOff, named, nil), []string{"People", "table", "Bob", "Name", "Bob", "link"}; !reflect.DeepEqual(got, want) {
		t.Errorf("named cell, coordinates off = %q, want %q", got, want)
	}
	tablesOff := NVDADefaults()
	tablesOff.ReportTables = false
	if got, want := AnnounceNVDA(nil, &tablesOff, ann, nil), []string{"People", "table", "Ann", "link"}; !reflect.DeepEqual(got, want) {
		t.Errorf("tables off = %q, want %q", got, want)
	}
	if with, without := Announce(ann, nil, ""), Announce(link(30, "Ann", ContextItem{Role: "cell"}), nil, ""); !reflect.DeepEqual(with, without) {
		t.Errorf("VoiceOver with the cell's place %q, without %q", with, without)
	}

	// An entered ancestor's states, aria-current and details are spoken;
	// its value, level and keyboard shortcut (but a list's) aren't. One with
	// an aria-roledescription is spoken unnamed; a progress bar or an edit
	// field isn't.
	for _, c := range []struct {
		ctx  ContextItem
		want []string
	}{
		{ContextItem{Role: "radiogroup", Name: "Size", State: AXState{Required: true, Invalid: ptr("true"), KeyShortcuts: ptr("Alt+S")}}, []string{"Size", "grouping", "required", "invalid entry"}},
		{ContextItem{Role: "region", Name: "News", State: AXState{Current: ptr("page"), Details: []string{"*", "comment"}}}, []string{"News", "region", "current page", "has details", "has comment"}},
		{ContextItem{Role: "list", State: AXState{Level: ptr(2), KeyShortcuts: ptr("Alt+L")}}, []string{"list", "Alt+L"}},
		{ContextItem{Role: "list", State: AXState{KeyShortcuts: ptr("Alt+!")}}, []string{"list", "Alt+bang"}},
		{ContextItem{Role: "radiogroup", Name: "Size", State: AXState{KeyShortcuts: ptr("?")}}, []string{"Size", "grouping"}},
		{ContextItem{Role: "group", State: AXState{RoleDescription: ptr("carousel")}}, []string{"carousel"}},
		{ContextItem{Role: "group", Description: "Pick one"}, []string{"grouping", "Pick one"}},
		{ContextItem{Role: "tabpanel"}, nil},
		{ContextItem{Role: "progressbar", Name: "Upload"}, nil},
		{ContextItem{Role: "textbox", Name: "Notes"}, nil},
		{ContextItem{Role: "row", Name: "Ann 30", State: AXState{Selected: ptr(true)}}, nil},
		// The date, time or media element an NVDAFocus is inside: Chrome's
		// Windows role (a date editor is a presentable focus ancestor).
		{ContextItem{Role: "textbox", ChromeRole: "Date", Name: "Born"}, []string{"Born", "date edit"}},
		{ContextItem{Role: "textbox", ChromeRole: "InputTime", Name: "At"}, []string{"At", "grouping"}},
		{ContextItem{Role: "generic", ChromeRole: "Video", Name: "Intro"}, []string{"Intro", "grouping"}},
		{ContextItem{Role: "generic", ChromeRole: "Video"}, nil},
		// A <dd> is Chromium's ROLE_SYSTEM_GROUPING: unnamed, layout.
		{ContextItem{Role: "definition"}, nil},
		{ContextItem{Role: "definition", Name: "Meaning"}, []string{"Meaning", "grouping"}},
		// An image focus is inside (an <area>'s) has children: an image map.
		{ContextItem{Role: "image", Name: "Floor plan", State: AXState{ImageMap: true}}, []string{"Floor plan", "image map"}},
		{ContextItem{Role: "image", Name: "Chart"}, []string{"Chart", "graphic"}},
		// A <dt> or <time> NVDA passes through is layout (TEXTFRAME).
		{ContextItem{Role: "term", Name: "Cat"}, nil},
		// So is a <code>, <em>, <strong>, <sub> or <sup>, named or not.
		{ContextItem{Role: "code"}, nil},
		{ContextItem{Role: "code", Name: "Hello"}, nil},
		{ContextItem{Role: "emphasis"}, nil},
		{ContextItem{Role: "emphasis", Name: "Hello"}, nil},
		{ContextItem{Role: "strong"}, nil},
		{ContextItem{Role: "strong", Name: "Hello"}, nil},
		{ContextItem{Role: "subscript"}, nil},
		{ContextItem{Role: "subscript", Name: "2"}, nil},
		{ContextItem{Role: "superscript"}, nil},
		{ContextItem{Role: "superscript", Name: "2"}, nil},
		// A row group is ROLE_SYSTEM_GROUPING: unnamed, layout.
		{ContextItem{Role: "rowgroup"}, nil},
		{ContextItem{Role: "rowgroup", Name: "Totals"}, []string{"Totals", "grouping"}},
	} {
		fe := &FocusedElement{Role: ptr("button"), Name: ptr("Go"), NodeID: 40, Context: []ContextItem{c.ctx}}
		if got, want := AnnounceNVDA(nil, nil, fe, nil), append(c.want, "Go", "button"); !reflect.DeepEqual(got, want) {
			t.Errorf("%s context = %q, want %q", c.ctx.Role, got, want)
		}
	}

	// Chrome's focus in a date input's shadow tree (NVDAFocus): tabbing in
	// enters the date editor, then the Month spin button; moving to the Day
	// field is a focus change inside it; a new value in the field is a value
	// change of the focus. VoiceOver says the input as Tab reaches it, then
	// follows Chrome's focus to the next field, a stepper.
	main := []ContextItem{{Role: "main"}}
	born := func(name, value string, id int) *FocusedElement {
		return &FocusedElement{Role: ptr("textbox"), ChromeRole: "Date", Name: ptr("Born"), NodeID: 50, Context: main,
			NVDAFocus: &FocusedElement{Role: ptr("spinbutton"), Name: ptr(name), Value: ptr(value), NodeID: id,
				Context: append(slices.Clone(main), ContextItem{Role: "textbox", ChromeRole: "Date", Name: "Born"})}}
	}
	start := &FocusedElement{Role: ptr("button"), Name: ptr("Start"), NodeID: 49, Context: main}
	month, day := born("Month", "0", 51), born("Day", "0", 52)
	for _, c := range []struct {
		name      string
		cur, prev *FocusedElement
		want      []string
	}{
		{"Tab in", month, start, []string{"Born", "date edit", "Month", "spin button", "0"}},
		{"to the next field", day, month, []string{"Day", "spin button", "0"}},
		{"a new value", born("Day", "1", 52), day, []string{"1"}},
		{"back out", start, day, []string{"Start", "button"}},
	} {
		if got := AnnounceNVDA(nil, nil, c.cur, c.prev); !reflect.DeepEqual(got, c.want) {
			t.Errorf("date input, %s = %q, want %q", c.name, got, c.want)
		}
	}
	if got, want := Announce(month, start, ""), []string{"Born", "date picker"}; !reflect.DeepEqual(got, want) {
		t.Errorf("date input: VoiceOver %q, want %q", got, want)
	}
	if got, want := Announce(day, month, ""), []string{"Day", "0", "stepper"}; !reflect.DeepEqual(got, want) {
		t.Errorf("date input, to the next field: VoiceOver %q, want %q", got, want)
	}
	if NVDAEditable(month) || VoiceOverEditable(VoiceOverFocus(month)) {
		t.Error("date input: the focus of NVDA and of VoiceOver, a spin button, isn't editable")
	}
	// From the media element focused itself into its play button: the
	// grouping was NVDA's focus, so it isn't entered again.
	video := &FocusedElement{Role: ptr("generic"), ChromeRole: "Video", Name: ptr("Intro"), NodeID: 60, Context: main}
	play := *video
	play.NVDAFocus = &FocusedElement{Role: ptr("button"), Name: ptr("play"), NodeID: 61,
		Context: append(slices.Clone(main), ContextItem{Role: "generic", ChromeRole: "Video", Name: "Intro"})}
	if got, want := AnnounceNVDA(nil, nil, &play, video), []string{"play", "button"}; !reflect.DeepEqual(got, want) {
		t.Errorf("into the video's controls = %q, want %q", got, want)
	}
	pause := play
	pause.NVDAFocus = &FocusedElement{Role: ptr("button"), Name: ptr("pause"), NodeID: 61, Context: play.NVDAFocus.Context}
	if got, want := AnnounceNVDA(nil, nil, &pause, &play), []string{"pause"}; !reflect.DeepEqual(got, want) {
		t.Errorf("play pressed = %q, want %q", got, want)
	}

	// A treegrid entered is a table (ia2Web's Treegrid), named, with no
	// size (rowCount and columnCount are for a query only); its rows are
	// tree view items, never presented as focus ancestors. Its active
	// descendant row is one too, the treegrid being the focus.
	tg := []ContextItem{{Role: "main"}, {Role: "treegrid", Name: "Files"}}
	src := &FocusedElement{Role: ptr("row"), Name: ptr("src"), NodeID: 70, Context: tg, NVDAPosInSet: 1, NVDASetSize: 2,
		AXState: AXState{Expanded: ptr(true), Level: ptr(1)}}
	if got, want := AnnounceNVDA(nil, nil, src, nil), []string{"main landmark", "Files", "table", "level 1", "src", "expanded", "1 of 2"}; !reflect.DeepEqual(got, want) {
		t.Errorf("into a treegrid = %q, want %q", got, want)
	}
	cellIn := &FocusedElement{Role: ptr("gridcell"), Name: ptr("2 KB"), NodeID: 71,
		Context: append(slices.Clone(tg), ContextItem{Role: "row", Name: "src", State: AXState{Expanded: ptr(true)}})}
	if got, want := AnnounceNVDA(nil, nil, cellIn, src), []string{"2 KB"}; !reflect.DeepEqual(got, want) {
		t.Errorf("row to its cell = %q, want %q", got, want)
	}
	owner := &FocusedElement{Role: ptr("treegrid"), Name: ptr("Files"), NodeID: 72, Context: []ContextItem{{Role: "main"}},
		ActiveDescendant: &ActiveDescendant{Role: ptr("row"), Name: ptr("lib"), NodeID: 73, AXState: AXState{Expanded: ptr(false)}}}
	if got, want := AnnounceNVDA(nil, nil, owner, nil), []string{"main landmark", "Files", "table", "lib", "collapsed"}; !reflect.DeepEqual(got, want) {
		t.Errorf("treegrid with an active descendant row = %q, want %q", got, want)
	}
	if got, want := NVDAReportFocus(nil, nil, &FocusedElement{Role: ptr("treegrid"), Name: ptr("Files"), TableRows: 3, TableColumns: 2}),
		[]string{"Files", "table", "focused", "with 3 rows and 2 columns"}; !reflect.DeepEqual(got, want) {
		t.Errorf("NVDA+Tab on a treegrid = %q, want %q", got, want)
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
	// Still focused, a table cell around it is no focus change: nothing of
	// it is said again, nor does a menu around it cancel speech.
	inCell := func(checked string) *FocusedElement {
		return &FocusedElement{Role: ptr("checkbox"), Name: ptr("Done"), NodeID: 7, AXState: AXState{Checked: ptr(checked)}, Context: []ContextItem{
			{Role: "grid", Name: "Tasks"}, {Role: "row"}, {Role: "gridcell", TableCell: &BrowseTableCell{Table: 2, Row: 1, Column: 1, GridRow: 1, GridColumn: 1}},
			{Role: "menu", Name: "Actions"}}}
	}
	if got, want := AnnounceNVDA(nil, nil, inCell("true"), inCell("false")), []string{"checked"}; !reflect.DeepEqual(got, want) {
		t.Errorf("in a cell = %q, want %q", got, want)
	}
	if _, ok := NVDAFocusCancel(nil, inCell("true"), inCell("false")); ok {
		t.Error("in a cell: NVDA cancelled its speech")
	}
}

// Chromium fires no state change NVDA hears for aria-invalid or
// aria-autocomplete alone, so their change isn't spoken; NVDA's speech
// cache keeps the states it last spoke, and the next state change it hears
// of says the difference too.
func TestAnnounceNVDASilentStates(t *testing.T) {
	field := func(invalid, autocomplete *string, required bool) *FocusedElement {
		return &FocusedElement{Role: ptr("textbox"), Name: ptr("Email"), NodeID: 4,
			AXState: AXState{Editable: true, Invalid: invalid, Autocomplete: autocomplete, Required: required}}
	}
	var st NVDAAncestorStates
	step := func(cur, prev *FocusedElement) []string {
		cur.TrackAncestorStates, cur.LastAncestorStates = true, st
		got := AnnounceNVDA(nil, nil, cur, prev)
		st = NVDAAncestorStatesAfter(nil, cur, prev)
		return got
	}
	valid, invalid := field(nil, nil, false), field(ptr("true"), nil, false)
	if got := step(invalid, valid); len(got) != 0 {
		t.Errorf("invalid: %q, want nothing", got)
	}
	// VoiceOver's speech is unchanged.
	if got, want := Announce(invalid, valid, ""), []string{"invalid data"}; !reflect.DeepEqual(got, want) {
		t.Errorf("VoiceOver: %q, want %q", got, want)
	}
	// Untracked, the element before stands for what NVDA spoke.
	if got := AnnounceNVDA(nil, nil, field(nil, ptr("list"), false), valid); len(got) != 0 {
		t.Errorf("autocomplete: %q, want nothing", got)
	}
	if got, want := AnnounceNVDA(nil, nil, field(nil, ptr("list"), true), field(nil, nil, false)), []string{"required", "has auto complete"}; !reflect.DeepEqual(got, want) {
		t.Errorf("required and autocomplete: %q, want %q", got, want)
	}
	// A heard change (required) says it with the pending invalid state, in
	// NVDA's State order; then the cache holds both.
	if got, want := step(field(ptr("true"), nil, true), field(ptr("true"), nil, false)), []string{"required", "invalid entry"}; !reflect.DeepEqual(got, want) {
		t.Errorf("required: %q, want %q", got, want)
	}
	if len(st.Cached) != 0 {
		t.Errorf("after a heard change: %v, want no record", st.Cached)
	}
	// Valid then invalid again before a heard change: nothing is pending.
	if got := step(field(nil, nil, true), field(ptr("true"), nil, true)); len(got) != 0 {
		t.Errorf("valid: %q, want nothing", got)
	}
	if got := step(field(ptr("true"), nil, true), field(nil, nil, true)); len(got) != 0 {
		t.Errorf("invalid once more: %q, want nothing", got)
	}
	if len(st.Cached) != 0 {
		t.Errorf("back to the spoken states: %v, want no record", st.Cached)
	}
	// A lost invalid state is never said (_processNegativeStates has no
	// negative for it): a heard change then says only its own states.
	if got := step(field(nil, nil, true), field(ptr("true"), nil, true)); len(got) != 0 {
		t.Errorf("valid at last: %q, want nothing", got)
	}
	if got := step(field(nil, nil, false), field(nil, nil, true)); len(got) != 0 {
		t.Errorf("not required: %q, want nothing", got)
	}
	if got, want := step(field(nil, nil, true), field(nil, nil, false)), []string{"required"}; !reflect.DeepEqual(got, want) {
		t.Errorf("required again: %q, want %q", got, want)
	}
	// Focus moving forgets the record: NVDA speaks the new focus whole.
	if got := step(field(ptr("true"), nil, false), field(nil, nil, false)); len(got) != 0 {
		t.Errorf("invalid before moving: %q", got)
	}
	other := &FocusedElement{Role: ptr("button"), Name: ptr("Send"), NodeID: 9}
	step(other, field(ptr("true"), nil, false))
	if !reflect.DeepEqual(st, NVDAAncestorStates{}) {
		t.Errorf("after focus moved: %v, want none", st)
	}
	// A disabled item isn't selectable to Chromium (AXNodeData::IsSelectable,
	// no STATE_SYSTEM_SELECTABLE): on focus NVDA says no "not selected" for
	// it, and doesn't silence its "selected" as it does a selectable item's.
	for _, c := range []struct {
		role     string
		selected *bool
		want     []string
	}{
		{"option", nil, []string{"Pear", "unavailable"}},
		{"option", ptr(false), []string{"Pear", "unavailable"}},
		{"option", ptr(true), []string{"Pear", "unavailable", "selected"}},
		{"treeitem", ptr(false), []string{"Pear", "unavailable"}},
		{"treeitem", ptr(true), []string{"Pear", "unavailable", "selected"}},
		{"row", ptr(false), []string{"Pear", "row", "unavailable"}},
		{"row", ptr(true), []string{"Pear", "row", "unavailable", "selected"}},
		{"gridcell", ptr(false), []string{"Pear", "unavailable"}},
		{"columnheader", ptr(false), []string{"Pear", "column header", "unavailable"}},
		{"rowheader", ptr(false), []string{"Pear", "row header", "unavailable"}},
	} {
		fe := &FocusedElement{Role: ptr(c.role), Name: ptr("Pear"), NodeID: 30, AXState: AXState{Disabled: true, Selected: c.selected}}
		if got := AnnounceNVDA(nil, nil, fe, nil); !reflect.DeepEqual(got, c.want) {
			t.Errorf("disabled %s, selected %v: %q, want %q", c.role, c.selected != nil && *c.selected, got, c.want)
		}
	}
	// Enabled, they are as before.
	for _, c := range []struct {
		role     string
		selected *bool
		want     []string
	}{
		{"option", nil, []string{"Pear", "not selected"}},
		{"option", ptr(true), []string{"Pear"}},
		{"treeitem", ptr(false), []string{"Pear", "not selected"}},
		{"row", ptr(true), []string{"Pear", "row"}},
		{"gridcell", ptr(false), []string{"Pear", "not selected"}},
	} {
		fe := &FocusedElement{Role: ptr(c.role), Name: ptr("Pear"), NodeID: 31, AXState: AXState{Selected: c.selected}}
		if got := AnnounceNVDA(nil, nil, fe, nil); !reflect.DeepEqual(got, c.want) {
			t.Errorf("enabled %s, selected %v: %q, want %q", c.role, c.selected != nil && *c.selected, got, c.want)
		}
	}
	// One that can't take focus (an object NVDA reviews: a grid row or an
	// option with no tabindex) is SELECTABLE but not FOCUSABLE: no "not
	// selected" (_processNegativeStates needs both), its other states as
	// before. VoiceOver's speech doesn't depend on it.
	for _, c := range []struct {
		role     string
		selected *bool
		checked  *string
		want     []string
	}{
		{"option", nil, nil, []string{"Pear"}},
		{"option", ptr(false), nil, []string{"Pear"}},
		{"option", ptr(true), nil, []string{"Pear"}},
		{"treeitem", ptr(false), nil, []string{"Pear"}},
		{"row", ptr(false), nil, []string{"Pear", "row"}},
		{"row", ptr(true), nil, []string{"Pear", "row"}},
		{"gridcell", ptr(false), nil, []string{"Pear"}},
		{"gridcell", ptr(true), nil, []string{"Pear", "selected"}},
		{"columnheader", ptr(false), nil, []string{"Pear", "column header"}},
		{"checkbox", ptr(false), ptr("false"), []string{"Pear", "check box", "not checked"}},
	} {
		fe := &FocusedElement{Role: ptr(c.role), Name: ptr("Pear"), NodeID: 32, Unfocusable: true, AXState: AXState{Selected: c.selected, Checked: c.checked}}
		if got := AnnounceNVDA(nil, nil, fe, nil); !reflect.DeepEqual(got, c.want) {
			t.Errorf("unfocusable %s, selected %v: %q, want %q", c.role, c.selected != nil && *c.selected, got, c.want)
		}
		want := Announce(fe, nil, "")
		fe.Unfocusable = false
		if got := Announce(fe, nil, ""); !reflect.DeepEqual(got, want) {
			t.Errorf("VoiceOver, %s focusable: %q, want %q", c.role, got, want)
		}
	}
	// A change on the focus itself (State.FOCUSED) says "not selected" and
	// "not checked"; on an element whose active descendant is NVDA's focus,
	// a focus ancestor then, neither.
	item := func(selected bool, checked string) *FocusedElement {
		return &FocusedElement{Role: ptr("treeitem"), Name: ptr("Pear"), NodeID: 33, AXState: AXState{Selected: ptr(selected), Checked: ptr(checked)}}
	}
	if got, want := AnnounceNVDA(nil, nil, item(false, "false"), item(true, "true")), []string{"not selected", "not checked"}; !reflect.DeepEqual(got, want) {
		t.Errorf("focused item unselected: %q, want %q", got, want)
	}
	withCell := func(selected, cellSelected bool) *FocusedElement {
		return &FocusedElement{Role: ptr("row"), Name: ptr("Pear"), NodeID: 34, AXState: AXState{Selected: ptr(selected)},
			ActiveDescendant: &ActiveDescendant{NodeID: 35, Role: ptr("gridcell"), Name: ptr("Ripe"), AXState: AXState{Selected: ptr(cellSelected)}}}
	}
	if got := AnnounceNVDA(nil, nil, withCell(false, true), withCell(true, true)); len(got) != 0 {
		t.Errorf("row around its active cell unselected: %q, want nothing", got)
	}
	if got, want := AnnounceNVDA(nil, nil, withCell(true, true), withCell(false, true)), []string{"selected"}; !reflect.DeepEqual(got, want) {
		t.Errorf("row around its active cell selected: %q, want %q", got, want)
	}
	if got, want := AnnounceNVDA(nil, nil, withCell(true, false), withCell(true, true)), []string{"not selected"}; !reflect.DeepEqual(got, want) {
		t.Errorf("active cell unselected: %q, want %q", got, want)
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
	// A group around the active descendant says its states too, and a menu
	// around it nothing (NVDA cancels its speech).
	sized := opt(14, "Small", "")
	sized.Context = []ContextItem{{Role: "group", Name: "Sizes", State: AXState{Disabled: true}}}
	if got, want := AnnounceNVDA(nil, nil, lb(sized), lb(opt(13, "Leek", "Vegetables"))), []string{"Sizes", "grouping", "unavailable", "Small", "not selected"}; !reflect.DeepEqual(got, want) {
		t.Errorf("group with states = %q, want %q", got, want)
	}
	inMenu := opt(15, "Cut", "")
	inMenu.Context = []ContextItem{{Role: "menu", Name: "Edit"}}
	if got, want := AnnounceNVDA(nil, nil, lb(inMenu), lb(sized)), []string{"Cut", "not selected"}; !reflect.DeepEqual(got, want) {
		t.Errorf("menu = %q, want %q", got, want)
	}
	// A disabled option in a group: "unavailable", no "not selected" (not
	// selectable to Chromium).
	off := opt(16, "Plum", "Fruit")
	off.AXState = AXState{Disabled: true}
	if got, want := AnnounceNVDA(nil, nil, lb(off), lb(opt(13, "Leek", "Vegetables"))), []string{"Fruit", "grouping", "Plum", "unavailable"}; !reflect.DeepEqual(got, want) {
		t.Errorf("disabled option in a group = %q, want %q", got, want)
	}
	if _, ok := NVDAFocusCancel(nil, lb(inMenu), lb(sized)); !ok {
		t.Error("menu: NVDA didn't cancel its speech")
	}
}

// An element focus lands on with a live active descendant is NVDA's
// innermost focus ancestor entered, not its focus (Chromium fires the focus
// event on the descendant): a menu or menu bar says nothing and cancels
// speech; a list box or grid is said as an ancestor entered. A missing
// active descendant leaves the element NVDA's focus.
func TestAnnounceNVDAFocusedActiveDescendantAncestor(t *testing.T) {
	btn := &FocusedElement{Role: ptr("button"), Name: ptr("Rating"), NodeID: 1}
	// Case 39: a drill menu, its item in a labelled group.
	drill := &FocusedElement{Role: ptr("menu"), Name: ptr("Choose drill action"), NodeID: 10, ActiveDescendant: &ActiveDescendant{
		Role: ptr("menuitem"), Name: ptr("Product rating"), NodeID: 11, AXState: AXState{HasPopup: ptr("dialog")},
		PosInSet: ptr(1), SetSize: ptr(2), NVDAPosInSet: 1, NVDASetSize: 2,
		Context: []ContextItem{{Role: "group", Name: "Drill down"}},
	}}
	if got, want := AnnounceNVDA(nil, nil, drill, btn), []string{"Drill down", "grouping", "Product rating", "opens dialog", "1 of 2"}; !reflect.DeepEqual(got, want) {
		t.Errorf("drill menu = %q, want %q", got, want)
	}
	if n, ok := NVDAFocusCancel(nil, drill, btn); !ok || n != 0 {
		t.Errorf("drill menu: cancel %v after %d items, want cancelled after 0", ok, n)
	}
	if got := NVDAUtterances(nil, drill, btn); got != 2 {
		t.Errorf("drill menu: %d utterances, want 2", got)
	}
	// Case 50: a dialog holding a widget menu; the dialog entered before the
	// menu is cut off by its cancel.
	opts := &FocusedElement{Role: ptr("menu"), Name: ptr("Options"), NodeID: 20,
		Context: []ContextItem{{Role: "dialog", Name: "Column chart"}},
		ActiveDescendant: &ActiveDescendant{Role: ptr("menuitem"), Name: ptr("Summarize"), NodeID: 21,
			PosInSet: ptr(1), SetSize: ptr(5), NVDAPosInSet: 1, NVDASetSize: 5}}
	if got, want := AnnounceNVDA(nil, nil, opts, btn), []string{"Column chart", "dialog", "Summarize", "1 of 5"}; !reflect.DeepEqual(got, want) {
		t.Errorf("widget menu = %q, want %q", got, want)
	}
	if n, ok := NVDAFocusCancel(nil, opts, btn); !ok || n != 2 {
		t.Errorf("widget menu: cancel %v after %d items, want cancelled after 2", ok, n)
	}
	// A menu bar is the same.
	bar := &FocusedElement{Role: ptr("menubar"), Name: ptr("Main"), NodeID: 30,
		ActiveDescendant: &ActiveDescendant{Role: ptr("menuitem"), Name: ptr("File"), NodeID: 31}}
	if got := AnnounceNVDA(nil, nil, bar, btn); slices.Contains(got, "Main") || slices.Contains(got, "menu bar") {
		t.Errorf("menu bar = %q, want no menu bar", got)
	}
	if _, ok := NVDAFocusCancel(nil, bar, btn); !ok {
		t.Error("menu bar: NVDA didn't cancel its speech")
	}
	// A list box and a grid are said as ancestors entered, no cancel.
	lb := &FocusedElement{Role: ptr("listbox"), Name: ptr("Fruit"), NodeID: 40,
		ActiveDescendant: &ActiveDescendant{Role: ptr("option"), Name: ptr("Apple"), NodeID: 41, AXState: AXState{Selected: ptr(true)}}}
	if got, want := AnnounceNVDA(nil, nil, lb, btn), []string{"Fruit", "list", "Apple"}; !reflect.DeepEqual(got, want) {
		t.Errorf("list box = %q, want %q", got, want)
	}
	if got := NVDAUtterances(nil, lb, btn); got != 2 {
		t.Errorf("list box: %d utterances, want 2", got)
	}
	if _, ok := NVDAFocusCancel(nil, lb, btn); ok {
		t.Error("list box: NVDA cancelled its speech")
	}
	grid := &FocusedElement{Role: ptr("grid"), Name: ptr("Files"), NodeID: 50,
		ActiveDescendant: &ActiveDescendant{Role: ptr("gridcell"), Name: ptr("lib"), NodeID: 51,
			Context: []ContextItem{{Role: "row"}}}}
	if got := AnnounceNVDA(nil, nil, grid, btn); len(got) < 2 || got[0] != "Files" || got[1] != "table" {
		t.Errorf("grid = %q, want Files · table first", got)
	}
	if _, ok := NVDAFocusCancel(nil, grid, btn); ok {
		t.Error("grid: NVDA cancelled its speech")
	}
	// A missing active descendant: the menu is NVDA's focus, spoken whole.
	gone := &FocusedElement{Role: ptr("menu"), Name: ptr("Options"), NodeID: 60, ActiveDescendant: &ActiveDescendant{Missing: true}}
	if got, want := AnnounceNVDA(nil, nil, gone, btn), []string{"Options", "menu"}; !reflect.DeepEqual(got, want) {
		t.Errorf("menu, active descendant missing = %q, want %q", got, want)
	}
}

// Options: no role when named; "not selected" when unselected, nothing when
// selected on focus; "selected" when it becomes selected.
func TestAnnounceNVDAActiveDescendant(t *testing.T) {
	lb := func(ad *ActiveDescendant) *FocusedElement {
		return &FocusedElement{Role: ptr("listbox"), Name: ptr("Fruit"), NodeID: 10, ActiveDescendant: ad}
	}
	opt := func(id int, name string, selected bool, pos int) *ActiveDescendant {
		return &ActiveDescendant{Role: ptr("option"), Name: ptr(name), NodeID: id, AXState: AXState{Selected: ptr(selected)}, PosInSet: ptr(pos), SetSize: ptr(3), NVDAPosInSet: pos, NVDASetSize: 3}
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
	// A disabled option isn't selectable to Chromium: no "not selected",
	// and "selected" said on arrival.
	disabled := func(id int, name string, selected bool, pos int) *ActiveDescendant {
		ad := opt(id, name, selected, pos)
		ad.AXState.Disabled = true
		return ad
	}
	if got, want := AnnounceNVDA(nil, nil, lb(disabled(14, "Cherry", false, 3)), lb(b)), []string{"Cherry", "unavailable", "3 of 3"}; !reflect.DeepEqual(got, want) {
		t.Errorf("arrow to a disabled option = %q, want %q", got, want)
	}
	if got, want := AnnounceNVDA(nil, nil, lb(disabled(14, "Cherry", true, 3)), lb(b)), []string{"Cherry", "unavailable", "selected", "3 of 3"}; !reflect.DeepEqual(got, want) {
		t.Errorf("arrow to a disabled selected option = %q, want %q", got, want)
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
	// Still focused, a header losing its sort says "not sorted"
	// (_processNegativeStates); one changing it says the new one alone.
	// VoiceOver says nothing of either.
	header := func(role string, sort *string) *FocusedElement {
		return &FocusedElement{Role: ptr(role), Name: ptr("Date"), NodeID: 2, AXState: AXState{Sort: sort}}
	}
	for _, role := range []string{"columnheader", "rowheader"} {
		for _, c := range []struct {
			from, to *string
			want     []string
		}{
			{ptr("ascending"), nil, []string{"not sorted"}},
			{ptr("descending"), nil, []string{"not sorted"}},
			{ptr("other"), nil, []string{"not sorted"}},
			{ptr("ascending"), ptr("descending"), []string{"sorted descending"}},
			{nil, ptr("other"), []string{"sorted"}},
		} {
			if got := AnnounceNVDA(nil, nil, header(role, c.to), header(role, c.from)); !reflect.DeepEqual(got, c.want) {
				t.Errorf("%s, %s to %s: %q, want %q", role, deref(c.from), deref(c.to), got, c.want)
			}
			if got := Announce(header(role, c.to), header(role, c.from), ""); len(got) != 0 {
				t.Errorf("VoiceOver, %s, %s to %s: %q, want nothing", role, deref(c.from), deref(c.to), got)
			}
		}
	}
	// In NVDA's state order: "not sorted" (State.SORTED) after "selected".
	sel := header("columnheader", nil)
	sel.AXState.Selected = ptr(true)
	was := header("columnheader", ptr("ascending"))
	was.AXState.Selected = ptr(false)
	if got, want := AnnounceNVDA(nil, nil, sel, was), []string{"selected", "not sorted"}; !reflect.DeepEqual(got, want) {
		t.Errorf("selected, sort lost: %q, want %q", got, want)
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
	// A treegrid's row is a tree view item to NVDA: its level first when it
	// changed (oldTreeLevel), last when it didn't, NVDATreeLevelAfter
	// keeping it. A table's row has its level last always.
	files := []ContextItem{{Role: "treegrid", Name: "Files"}}
	row := func(id, level int, name string, ctx []ContextItem) *FocusedElement {
		return &FocusedElement{Role: ptr("row"), Name: ptr(name), NodeID: id, AXState: AXState{Level: ptr(level)}, Context: ctx}
	}
	if got, want := AnnounceNVDA(nil, nil, row(2, 1, "lib", files), row(1, 1, "src", files)), []string{"lib", "level 1"}; !reflect.DeepEqual(got, want) {
		t.Errorf("treegrid row, same level = %q, want %q", got, want)
	}
	if got, want := AnnounceNVDA(nil, nil, row(3, 2, "a.go", files), row(2, 1, "lib", files)), []string{"level 2", "a.go"}; !reflect.DeepEqual(got, want) {
		t.Errorf("treegrid row, deeper = %q, want %q", got, want)
	}
	if got := NVDATreeLevelAfter(nil, row(3, 2, "a.go", files), ptr(1)); got == nil || *got != 2 {
		t.Errorf("treegrid row: tree level after = %v, want 2", got)
	}
	grid := []ContextItem{{Role: "grid", Name: "People"}}
	if got, want := AnnounceNVDA(nil, nil, row(5, 2, "Ann", grid), row(4, 1, "Bob", grid)), []string{"Ann", "row", "level 2"}; !reflect.DeepEqual(got, want) {
		t.Errorf("grid row = %q, want %q", got, want)
	}
	if got := NVDATreeLevelAfter(nil, row(5, 2, "Ann", grid), ptr(1)); got == nil || *got != 1 {
		t.Errorf("grid row: tree level after = %v, want 1", got)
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

// aria-pressed="mixed" is Chromium's STATE_SYSTEM_MIXED, NVDA's
// HALFCHECKED (HALF_PRESSED is UIA's only), so NVDA says "not pressed
// half checked", and on a change what _processNegativeStates gives.
func TestAnnounceNVDAMixedToggleButton(t *testing.T) {
	bold := func(pressed string) *FocusedElement {
		return &FocusedElement{Role: ptr("button"), Name: ptr("Bold"), NodeID: 5, AXState: AXState{Pressed: ptr(pressed)}}
	}
	if got, want := AnnounceNVDA(nil, nil, bold("mixed"), nil), []string{"Bold", "toggle button", "not pressed", "half checked"}; !reflect.DeepEqual(got, want) {
		t.Errorf("focus = %q, want %q", got, want)
	}
	if got, want := NVDAReportFocus(nil, nil, bold("mixed")), []string{"Bold", "toggle button", "focused", "not pressed", "half checked"}; !reflect.DeepEqual(got, want) {
		t.Errorf("NVDA+Tab = %q, want %q", got, want)
	}
	for _, c := range []struct {
		from, to string
		want     []string
	}{
		{"true", "mixed", []string{"not pressed", "half checked"}},
		{"false", "mixed", []string{"half checked"}},
		{"mixed", "false", []string{"not checked"}},
		{"mixed", "true", []string{"pressed", "not checked"}},
		{"true", "false", []string{"not pressed"}},
		{"false", "true", []string{"pressed"}},
	} {
		if got := AnnounceNVDA(nil, nil, bold(c.to), bold(c.from)); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s to %s = %q, want %q", c.from, c.to, got, c.want)
		}
	}
	// A check box's lost half checked state needs no extra word.
	box := func(checked string) *FocusedElement {
		return &FocusedElement{Role: ptr("checkbox"), Name: ptr("All"), NodeID: 6, AXState: AXState{Checked: ptr(checked)}}
	}
	for _, c := range []struct {
		from, to string
		want     []string
	}{
		{"mixed", "false", []string{"not checked"}},
		{"mixed", "true", []string{"checked"}},
	} {
		if got := AnnounceNVDA(nil, nil, box(c.to), box(c.from)); !reflect.DeepEqual(got, c.want) {
			t.Errorf("check box %s to %s = %q, want %q", c.from, c.to, got, c.want)
		}
	}
}

// NVDA+Tab speaks the focus object alone (its active descendant when it has
// one), and its role even where focus leaves it unspoken, with NVDA's query
// states (focused, linked, selected).
func TestNVDAReportFocus(t *testing.T) {
	opt := &ActiveDescendant{Role: ptr("option"), Name: ptr("Apple"), NodeID: 11, AXState: AXState{Selected: ptr(true)}, PosInSet: ptr(1), SetSize: ptr(3), NVDAPosInSet: 1, NVDASetSize: 3}
	lb := &FocusedElement{Role: ptr("listbox"), Name: ptr("Fruit"), NodeID: 10, ActiveDescendant: opt,
		Context: []ContextItem{{Role: "main"}}}
	if got, want := NVDAReportFocus(nil, nil, lb), []string{"Apple", "list item", "focused", "selected", "1 of 3"}; !reflect.DeepEqual(got, want) {
		t.Errorf("listbox = %q, want %q", got, want)
	}
	item := &FocusedElement{Role: ptr("menuitem"), Name: ptr("Open"), Context: []ContextItem{{Role: "menu", Name: "File"}}}
	if got, want := NVDAReportFocus(nil, nil, item), []string{"Open", "menu item", "focused"}; !reflect.DeepEqual(got, want) {
		t.Errorf("menu item = %q, want %q", got, want)
	}
	// Its keyboard shortcut, as getKeyboardShortcutsSpeech speaks it.
	help := &FocusedElement{Role: ptr("button"), Name: ptr("Help"), AXState: AXState{KeyShortcuts: ptr("Shift+?")}}
	if got, want := NVDAReportFocus(nil, nil, help), []string{"Help", "button", "focused", "Shift+question"}; !reflect.DeepEqual(got, want) {
		t.Errorf("keyboard shortcut = %q, want %q", got, want)
	}
	if got := NVDAReportFocus(nil, &NVDASettings{}, help); slices.Contains(got, "Shift+question") {
		t.Errorf("keyboard shortcut with ReportKeyboardShortcuts off = %q", got)
	}
	// A focused <code> is Chromium's IA2_ROLE_TEXT_FRAME on NVDA+Tab too.
	code := &FocusedElement{Role: ptr("code"), Name: ptr("Hello"), Context: []ContextItem{{Role: "strong"}}}
	if got, want := NVDAReportFocus(nil, nil, code), []string{"Hello", "text frame", "focused"}; !reflect.DeepEqual(got, want) {
		t.Errorf("code = %q, want %q", got, want)
	}
	if got := NVDAReportFocus(nil, nil, nil); got != nil {
		t.Errorf("nil = %q", got)
	}
	// A focused alert says its message text (its Dialog overlay's
	// description) after its states; VoiceOver doesn't.
	alert := &FocusedElement{Role: ptr("alert"), Name: ptr(""), NVDADialogText: "Unsaved changes"}
	if got, want := NVDAReportFocus(nil, nil, alert), []string{"alert", "focused", "Unsaved changes"}; !reflect.DeepEqual(got, want) {
		t.Errorf("alert = %q, want %q", got, want)
	}
	if got := Announce(alert, nil, ""); slices.Contains(got, "Unsaved changes") {
		t.Errorf("VoiceOver alert = %q, want no dialog text", got)
	}
	// A link in a table cell: the link alone, not the cell's place.
	link := &FocusedElement{Role: ptr("link"), Name: ptr("Ann"), Context: []ContextItem{{Role: "table", Name: "People"}, {Role: "row"},
		{Role: "cell", TableCell: &BrowseTableCell{Table: 1, Row: 2, Column: 1, GridRow: 2, GridColumn: 1}}}}
	if got, want := NVDAReportFocus(nil, nil, link), []string{"Ann", "link", "focused", "linked"}; !reflect.DeepEqual(got, want) {
		t.Errorf("link in a cell = %q, want %q", got, want)
	}
	// A description equal to the name isn't spoken (getObjectPropertiesSpeech
	// drops it but for CHANGE): an icon button whose title repeats its
	// aria-label, on NVDA+Tab, on focus, and for an ancestor focus enters.
	// VoiceOver keeps it, a title being its help tag.
	closeBtn := &FocusedElement{Role: ptr("button"), Name: ptr("Close"), NodeID: 5, Description: ptr("Close"), AXState: AXState{DescriptionFrom: "title"},
		Context: []ContextItem{{Role: "group", Name: "Toolbar", Description: "Toolbar"}}}
	if got, want := NVDAReportFocus(nil, nil, closeBtn), []string{"Close", "button", "focused"}; !reflect.DeepEqual(got, want) {
		t.Errorf("description equal to the name = %q, want %q", got, want)
	}
	if got, want := AnnounceNVDA(nil, nil, closeBtn, nil), []string{"Toolbar", "grouping", "Close", "button"}; !reflect.DeepEqual(got, want) {
		t.Errorf("focus, description equal to the name = %q, want %q", got, want)
	}
	// One that differs is still said, the ancestor's too.
	other := *closeBtn
	other.Description = ptr("Close the panel")
	other.Context = []ContextItem{{Role: "group", Name: "Toolbar", Description: "Panel tools"}}
	if got, want := NVDAReportFocus(nil, nil, &other), []string{"Close", "button", "focused", "Close the panel"}; !reflect.DeepEqual(got, want) {
		t.Errorf("description = %q, want %q", got, want)
	}
	if got, want := AnnounceNVDA(nil, nil, &other, nil), []string{"Toolbar", "grouping", "Panel tools", "Close", "button", "Close the panel"}; !reflect.DeepEqual(got, want) {
		t.Errorf("focus, description = %q, want %q", got, want)
	}
	if got, want := Announce(closeBtn, nil, ""), []string{"Close", "button", "Toolbar", "group"}; !reflect.DeepEqual(got, want) {
		t.Errorf("VoiceOver = %q, want %q", got, want)
	}
	if got := VoiceOverItemHint(closeBtn); len(got) == 0 || got[len(got)-1] != "Close" {
		t.Errorf("VoiceOver hint = %q, want its help tag \"Close\" last", got)
	}
}

// NVDA+B's say all over objects speaks each with OutputReason.SAYALL:
// focus's allowed properties (no table size, an edit's line instead of its
// value) without the query-only states ("focused", "read only" on any
// role) and without "not selected", which only focus says; a math
// object's role is left out.
func TestNVDASayAllObject(t *testing.T) {
	cases := []struct {
		label string
		cur   *FocusedElement
		want  []string
	}{
		{"button", &FocusedElement{Role: ptr("button"), Name: ptr("Save")}, []string{"Save", "button"}},
		{"unselected option", &FocusedElement{Role: ptr("option"), Name: ptr("Pear"), AXState: AXState{Selected: ptr(false)}},
			[]string{"Pear"}},
		{"unchecked check box", &FocusedElement{Role: ptr("checkbox"), Name: ptr("Agree"), AXState: AXState{Checked: ptr("false")}},
			[]string{"Agree", "check box", "not checked"}},
		{"table", &FocusedElement{Role: ptr("table"), Name: ptr("People"), TableRows: 3, TableColumns: 2}, []string{"People", "table"}},
		{"document", &FocusedElement{Role: ptr("document"), Name: ptr("Shop"), AXState: AXState{ReadOnly: true}}, []string{"Shop", "document"}},
		{"edit", &FocusedElement{Role: ptr("textbox"), Name: ptr("Notes"), Value: ptr("one\ntwo")}, []string{"Notes", "edit", "one"}},
		{"math", &FocusedElement{Role: ptr("math"), Name: ptr(""), MathSpeech: []string{"x squared"}}, []string{"x squared"}},
		// An alert's message text, its Dialog overlay's description.
		{"alert", &FocusedElement{Role: ptr("alert"), Name: ptr(""), NVDADialogText: "Saved"}, []string{"alert", "Saved"}},
		{"alert dialog", &FocusedElement{Role: ptr("alertdialog"), Name: ptr("Delete?"), NVDADialogText: "This can't be undone."},
			[]string{"Delete?", "dialog", "This can't be undone."}},
	}
	for _, c := range cases {
		if got := NVDASayAllObject(nil, nil, c.cur, nil); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s = %q, want %q", c.label, got, c.want)
		}
	}
	if got := NVDASayAllObject(nil, nil, nil, nil); got != nil {
		t.Errorf("nil = %q", got)
	}

	// A list item's level goes first only when it differs from the last
	// one said, and a table cell says its row and column as they changed
	// (getPropertiesSpeech's oldTreeLevel and oldRowNumber / oldColumnNumber),
	// both carried from one object to the next.
	var level *int
	var cell NVDATableCellState
	say := func(fe *FocusedElement) []string {
		c := *fe
		c.TrackTreeLevel, c.LastTreeLevel = true, level
		got := NVDASayAllObject(nil, nil, &c, &cell)
		level = NVDATreeLevelAfter(nil, &c, level)
		return got
	}
	one, two := 1, 1
	item := func(name string, l *int) *FocusedElement {
		return &FocusedElement{Role: ptr("listitem"), Name: ptr(name), AXState: AXState{Level: l}}
	}
	if got, want := say(item("One", &one)), []string{"level 1", "One"}; !reflect.DeepEqual(got, want) {
		t.Errorf("first list item = %q, want %q", got, want)
	}
	if got, want := say(item("Two", &two)), []string{"Two", "level 1"}; !reflect.DeepEqual(got, want) {
		t.Errorf("second list item = %q, want %q", got, want)
	}
	td := func(name string, row int) *FocusedElement {
		return &FocusedElement{Role: ptr("cell"), Name: ptr(name),
			TableCell: &BrowseTableCell{Table: 7, Row: row, Column: 1, GridRow: row, GridColumn: 1, RowSpan: 1, ColumnSpan: 1}}
	}
	if got := say(td("a", 1)); !slices.Contains(got, "row 1") || !slices.Contains(got, "column 1") {
		t.Errorf("first cell = %q, want its row and column", got)
	}
	if got := say(td("b", 2)); !slices.Contains(got, "row 2") || slices.Contains(got, "column 1") {
		t.Errorf("next row's cell = %q, want its row only", got)
	}
}

// NVDA+Tab and NVDA+Numpad5 speak with OutputReason.QUERY: the states focus
// drops are kept, in NVDA's State order, "not selected" is never said, and a
// table says its size.
func TestNVDAReportFocusQueryStates(t *testing.T) {
	cases := []struct {
		label string
		cur   *FocusedElement
		want  []string
	}{
		{"button", &FocusedElement{Role: ptr("button"), Name: ptr("Save")}, []string{"Save", "button", "focused"}},
		{"visited link", &FocusedElement{Role: ptr("link"), Name: ptr("Home"), AXState: AXState{Visited: true}},
			[]string{"Home", "link", "focused", "visited", "linked"}},
		{"unfocused link (NVDA+Numpad5)", &FocusedElement{Role: ptr("link"), Name: ptr("Home"), Unfocused: true},
			[]string{"Home", "link", "linked"}},
		{"unselected option", &FocusedElement{Role: ptr("option"), Name: ptr("Pear"), AXState: AXState{Selected: ptr(false)}},
			[]string{"Pear", "list item", "focused"}},
		{"selected tree item", &FocusedElement{Role: ptr("treeitem"), Name: ptr("src"), Unfocused: true, AXState: AXState{Selected: ptr(true)}},
			[]string{"src", "tree view item", "selected"}},
		{"unchecked check box", &FocusedElement{Role: ptr("checkbox"), Name: ptr("Agree"), AXState: AXState{Checked: ptr("false")}},
			[]string{"Agree", "check box", "focused", "not checked"}},
		{"modal dialog", &FocusedElement{Role: ptr("dialog"), Name: ptr("Edit"), AXState: AXState{Modal: true}},
			[]string{"Edit", "dialog", "focused", "modal"}},
		{"off screen button", &FocusedElement{Role: ptr("button"), Name: ptr("Next"), Offscreen: true},
			[]string{"Next", "button", "focused", "off screen"}},
		{"read only list", &FocusedElement{Role: ptr("list"), Name: ptr(""), Unfocused: true}, []string{"list", "read only"}},
		{"read only button", &FocusedElement{Role: ptr("button"), Name: ptr("Go"), AXState: AXState{ReadOnly: true}},
			[]string{"Go", "button", "focused", "read only"}},
		{"collapsed submenu item", &FocusedElement{Role: ptr("menuitem"), Name: ptr("Recent"), AXState: AXState{HasPopup: ptr("menu"), Expanded: ptr(false)}},
			[]string{"Recent", "menu item", "focused", "collapsed", "subMenu"}},
		{"document, nothing focused", &FocusedElement{Role: ptr("document"), Name: ptr("Shop")}, []string{"Shop", "document", "focused", "read only"}},
		{"menu bar (NVDA+Numpad5)", &FocusedElement{Role: ptr("menubar"), Name: ptr("App"), Unfocused: true}, []string{"App", "menu bar", "focused"}},
		{"grid", &FocusedElement{Role: ptr("grid"), Name: ptr("Scores"), TableRows: 3, TableColumns: 2},
			[]string{"Scores", "table", "focused", "with 3 rows and 2 columns"}},
		// The only selected cell of its grid: focus drops "selected"
		// (getObjectPropertiesSpeech), a query keeps it.
		{"only selected cell", &FocusedElement{Role: ptr("gridcell"), Name: ptr("Ann"), NVDASelectedCells: 1, AXState: AXState{Selected: ptr(true)}},
			[]string{"Ann", "cell", "focused", "selected"}},
		// Disabled (not selectable to Chromium): a query keeps "selected",
		// never says "not selected".
		{"disabled selected option", &FocusedElement{Role: ptr("option"), Name: ptr("Pear"), AXState: AXState{Disabled: true, Selected: ptr(true)}},
			[]string{"Pear", "list item", "unavailable", "focused", "selected"}},
		{"disabled unselected option", &FocusedElement{Role: ptr("option"), Name: ptr("Pear"), AXState: AXState{Disabled: true, Selected: ptr(false)}},
			[]string{"Pear", "list item", "unavailable", "focused"}},
		{"table, rows only", &FocusedElement{Role: ptr("table"), Name: ptr("Log"), Unfocused: true, TableRows: 1},
			[]string{"Log", "table", "with 1 row"}},
		// An image is read-only by default to Chromium; role="math" on an
		// <img>, a graphic to NVDA, is still Chromium's math, which isn't.
		{"image (NVDA+Numpad5)", &FocusedElement{Role: ptr("image"), Name: ptr("A cat"), Unfocused: true}, []string{"A cat", "graphic", "read only"}},
		{"img role=math, no MathML", &FocusedElement{Role: ptr("math"), Name: ptr("E equals m c squared"), AXState: AXState{MathGraphic: true}},
			[]string{"E equals m c squared", "graphic", "focused"}},
	}
	for _, c := range cases {
		if got := NVDAReportFocus(nil, nil, c.cur); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s = %q, want %q", c.label, got, c.want)
		}
	}
	// Focus speech is as it was: no "focused" or "linked", "not selected" said.
	if got, want := AnnounceNVDA(nil, nil, &FocusedElement{Role: ptr("option"), Name: ptr("Pear"), NodeID: 1, AXState: AXState{Selected: ptr(false)}}, nil),
		[]string{"Pear", "not selected"}; !reflect.DeepEqual(got, want) {
		t.Errorf("option on focus = %q, want %q", got, want)
	}
	if got, want := AnnounceNVDA(nil, nil, &FocusedElement{Role: ptr("option"), Name: ptr("Pear"), NodeID: 1, AXState: AXState{Disabled: true, Selected: ptr(false)}}, nil),
		[]string{"Pear", "unavailable"}; !reflect.DeepEqual(got, want) {
		t.Errorf("disabled option on focus = %q, want %q", got, want)
	}
	if got, want := AnnounceNVDA(nil, nil, &FocusedElement{Role: ptr("link"), Name: ptr("Home"), NodeID: 2}, nil), []string{"Home", "link"}; !reflect.DeepEqual(got, want) {
		t.Errorf("link on focus = %q, want %q", got, want)
	}
	// After a table size, NVDA forgets the table it spoke last.
	st := NVDATableCellState{Table: 7, Row: 2, RowSpan: 1, Column: 1, ColumnSpan: 1}
	grid := &FocusedElement{Role: ptr("grid"), TableRows: 3, TableColumns: 2}
	if got := NVDAReportFocusCell(grid, st); got.Table != 0 || got.Row != 2 {
		t.Errorf("after a grid = %+v, want the table forgotten", got)
	}
	if got := NVDAReportFocusCell(&FocusedElement{Role: ptr("button")}, st); got != st {
		t.Errorf("after a button = %+v, want %+v", got, st)
	}
	// VoiceOver doesn't change.
	plain := &FocusedElement{Role: ptr("link"), Name: ptr("Home"), NodeID: 3}
	marked := &FocusedElement{Role: ptr("link"), Name: ptr("Home"), NodeID: 3, Unfocused: true, Offscreen: true}
	if a, b := Announce(plain, nil, DefaultLanguage), Announce(marked, nil, DefaultLanguage); !reflect.DeepEqual(a, b) {
		t.Errorf("VoiceOver %q, with Unfocused and Offscreen %q", a, b)
	}
	math := &FocusedElement{Role: ptr("math"), Name: ptr("E equals m c squared"), NodeID: 4}
	graphic := &FocusedElement{Role: ptr("math"), Name: ptr("E equals m c squared"), NodeID: 4, AXState: AXState{MathGraphic: true}}
	if a, b := Announce(math, nil, DefaultLanguage), Announce(graphic, nil, DefaultLanguage); !reflect.DeepEqual(a, b) {
		t.Errorf("VoiceOver %q, with MathGraphic %q", a, b)
	}
}

// An editable root web area (designMode) is a focusable DOCUMENT with
// Chromium's IA2_STATE_EDITABLE, which NVDA says ("editable"); a document
// role element that isn't the root web area keeps saying none, and a
// rich text editor's line is read by the session.
func TestAnnounceNVDAEditableDocument(t *testing.T) {
	role, name, text := "document", "Design", "Hello world"
	fe := &FocusedElement{Role: &role, Name: &name, Value: &text, ChromeRole: "RootWebArea", Caret: &FieldCaret{Rich: true}}
	fe.Editable = true
	if got, want := AnnounceNVDA(nil, nil, fe, nil), []string{"Design", "document", "editable"}; !reflect.DeepEqual(got, want) {
		t.Errorf("editable root web area: %q, want %q", got, want)
	}
	if !NVDAEditable(fe) {
		t.Error("the editable root web area isn't editable to NVDA")
	}
	fe.ChromeRole = ""
	if got := AnnounceNVDA(nil, nil, fe, nil); slices.Contains(got, "editable") {
		t.Errorf("editable document element: %q, want no editable state", got)
	}
}

// An unnamed form is a presentable focus ancestor, "form landmark" (Chromium
// gives it xml-roles "form"; _get_roleText), and layout with ReportLandmarks off.
func TestAnnounceNVDAUnnamedFormFocus(t *testing.T) {
	fe := &FocusedElement{Role: ptr("textbox"), Name: ptr("Email"), NodeID: 1, Context: []ContextItem{{Role: "form"}}}
	want := []string{"form landmark", "Email", "edit", "blank"}
	if got := AnnounceNVDA(nil, nil, fe, nil); !reflect.DeepEqual(got, want) {
		t.Errorf("unnamed form = %q, want %q", got, want)
	}
	s := NVDADefaults()
	s.ReportLandmarks = false
	want = []string{"Email", "edit", "blank"}
	if got := AnnounceNVDA(nil, &s, fe, nil); !reflect.DeepEqual(got, want) {
		t.Errorf("unnamed form, landmarks off = %q, want %q", got, want)
	}
}

// A named form is "form landmark" too, spoken as an object: Chromium gives
// every kForm node xml-roles "form" (IA2_ROLE_FORM when named), which
// Ia2Web._get_landmark keeps as xmlRoles[0], so _get_roleText is the
// landmark's. As a focus ancestor, as the navigator object (object review,
// NVDA+Tab) and under the mouse. Layout with ReportLandmarks off; an
// aria-roledescription still wins (Ia2Web._get_roleText).
func TestAnnounceNVDANamedFormObject(t *testing.T) {
	fe := &FocusedElement{Role: ptr("textbox"), Name: ptr("Email"), NodeID: 1, Context: []ContextItem{{Role: "form", Name: "Prefs"}}}
	want := []string{"Prefs", "form landmark", "Email", "edit", "blank"}
	if got := AnnounceNVDA(nil, nil, fe, nil); !reflect.DeepEqual(got, want) {
		t.Errorf("focus entering a named form = %q, want %q", got, want)
	}
	s := NVDADefaults()
	s.ReportLandmarks = false
	want = []string{"Email", "edit", "blank"}
	if got := AnnounceNVDA(nil, &s, fe, nil); !reflect.DeepEqual(got, want) {
		t.Errorf("named form, landmarks off = %q, want %q", got, want)
	}
	fe.Context[0].State.RoleDescription = ptr("preferences")
	want = []string{"Prefs", "preferences", "Email", "edit", "blank"}
	if got := AnnounceNVDA(nil, nil, fe, nil); !reflect.DeepEqual(got, want) {
		t.Errorf("named form with aria-roledescription = %q, want %q", got, want)
	}

	form := &FocusedElement{Role: ptr("form"), Name: ptr("Prefs"), NodeID: 2}
	want = []string{"Prefs", "form landmark"}
	if got := AnnounceNVDA(nil, nil, form, nil); !reflect.DeepEqual(got, want) {
		t.Errorf("named form as the navigator object = %q, want %q", got, want)
	}
	if got, want := NVDAReportFocus(nil, nil, form), []string{"Prefs", "form landmark", "focused"}; !reflect.DeepEqual(got, want) {
		t.Errorf("named form, NVDA+Tab = %q, want %q", got, want)
	}
	if got, want := NVDAMouseObject(nil, nil, form), []string{"form landmark"}; !reflect.DeepEqual(got, want) {
		t.Errorf("named form under the mouse = %q, want %q", got, want)
	}
	unnamed := &FocusedElement{Role: ptr("form"), NodeID: 3}
	if got, want := AnnounceNVDA(nil, nil, unnamed, nil), []string{"form landmark"}; !reflect.DeepEqual(got, want) {
		t.Errorf("unnamed form as the navigator object = %q, want %q", got, want)
	}
	form.AXState.RoleDescription = ptr("preferences")
	if got, want := AnnounceNVDA(nil, nil, form, nil), []string{"Prefs", "preferences"}; !reflect.DeepEqual(got, want) {
		t.Errorf("named form with aria-roledescription as the navigator object = %q, want %q", got, want)
	}
}

// A button's role by its aria-haspopup, as Blink's ButtonRoleType gives it:
// a popup other than a dialog makes it kPopUpButton (ROLE_SYSTEM_BUTTONMENU,
// "menu button"); a dialog popup leaves it kButton ("button"), still saying
// "opens dialog". On focus, in browse mode by line and by quick navigation,
// and as NVDA+F1's role.
func TestNVDAButtonPopupRoles(t *testing.T) {
	for _, c := range []struct {
		popup  string
		kind   string
		focus  []string
		browse []string // by line
		quick  []string
	}{
		{"menu", "MENUBUTTON", []string{"More actions", "menu button", "collapsed", "subMenu"},
			[]string{"menu button", "collapsed", "subMenu", "More actions"}, []string{"More actions", "menu button", "collapsed", "subMenu"}},
		{"true", "MENUBUTTON", []string{"More actions", "menu button", "collapsed", "subMenu"},
			[]string{"menu button", "collapsed", "subMenu", "More actions"}, []string{"More actions", "menu button", "collapsed", "subMenu"}},
		{"listbox", "MENUBUTTON", []string{"More actions", "menu button", "collapsed", "opens list"},
			[]string{"menu button", "collapsed", "opens list", "More actions"}, []string{"More actions", "menu button", "collapsed", "opens list"}},
		{"tree", "MENUBUTTON", []string{"More actions", "menu button", "collapsed", "opens tree"},
			[]string{"menu button", "collapsed", "opens tree", "More actions"}, []string{"More actions", "menu button", "collapsed", "opens tree"}},
		{"grid", "MENUBUTTON", []string{"More actions", "menu button", "collapsed", "opens grid"},
			[]string{"menu button", "collapsed", "opens grid", "More actions"}, []string{"More actions", "menu button", "collapsed", "opens grid"}},
		{"dialog", "BUTTON", []string{"More actions", "button", "collapsed", "opens dialog"},
			[]string{"button", "collapsed", "opens dialog", "More actions"}, []string{"More actions", "button", "collapsed", "opens dialog"}},
		{"false", "BUTTON", []string{"More actions", "button", "collapsed"},
			[]string{"button", "collapsed", "More actions"}, []string{"More actions", "button", "collapsed"}},
		{"", "BUTTON", []string{"More actions", "button", "collapsed"},
			[]string{"button", "collapsed", "More actions"}, []string{"More actions", "button", "collapsed"}},
	} {
		st := AXState{HasPopup: ptr(c.popup), Expanded: ptr(false)}
		fe := &FocusedElement{Role: ptr("button"), Name: ptr("More actions"), AXState: st}
		if got := AnnounceNVDA(nil, nil, fe, nil); !reflect.DeepEqual(got, c.focus) {
			t.Errorf("aria-haspopup=%q focus: %q, want %q", c.popup, got, c.focus)
		}
		if got := NVDARoleName(fe); got != c.kind {
			t.Errorf("aria-haspopup=%q NVDARoleName: %q, want %q", c.popup, got, c.kind)
		}
		f := BrowseField{Role: "button", Name: "More actions", Content: "More actions", AXState: st}
		if got := NVDABrowseRole(f); got != c.kind {
			t.Errorf("aria-haspopup=%q NVDABrowseRole: %q, want %q", c.popup, got, c.kind)
		}
		if got := NVDABrowseCategory(nil, f); got != BrowseSingleLine {
			t.Errorf("aria-haspopup=%q category: %v, want single-line", c.popup, got)
		}
		if got := NVDABrowseEnter(nil, nil, f, BrowseCaret); !reflect.DeepEqual(got, c.browse) {
			t.Errorf("aria-haspopup=%q by line: %q, want %q", c.popup, got, c.browse)
		}
		if got := NVDABrowseEnter(nil, nil, f, BrowseQuickNav); !reflect.DeepEqual(got, c.quick) {
			t.Errorf("aria-haspopup=%q quick nav: %q, want %q", c.popup, got, c.quick)
		}
	}
}

// A combo box's popup, as Ia2Web._get_states and processAndLabelStates give
// it: the generic HASPOPUP (aria-haspopup true or menu, a native <select>'s
// menu) is dropped on a combo box, a typed one ("opens list", "opens
// dialog") is said. A combo box with no aria-haspopup (or false) has Blink's
// implicit listbox; a native <select> has menu; autocomplete drops the
// popup in focus mode; a native Windows dialog's combo box has no IA2
// haspopup. On focus and in browse mode by quick navigation.
func TestNVDAComboBoxPopup(t *testing.T) {
	for _, c := range []struct {
		label  string
		name   string
		value  string
		state  AXState
		focus  []string
		browse []string
	}{
		{"implicit listbox", "Size", "Large", AXState{Expanded: ptr(false)},
			[]string{"Size", "combo box", "Large", "collapsed", "opens list"}, []string{"Size", "combo box", "collapsed", "opens list", "Large"}},
		{"haspopup false", "Size", "Large", AXState{Expanded: ptr(false), HasPopup: ptr("false")},
			[]string{"Size", "combo box", "Large", "collapsed", "opens list"}, []string{"Size", "combo box", "collapsed", "opens list", "Large"}},
		{"haspopup dialog", "Date", "", AXState{Expanded: ptr(false), HasPopup: ptr("dialog")},
			[]string{"Date", "combo box", "collapsed", "opens dialog"}, []string{"Date", "combo box", "collapsed", "opens dialog"}},
		{"haspopup grid", "Date", "", AXState{Expanded: ptr(false), HasPopup: ptr("grid")},
			[]string{"Date", "combo box", "collapsed", "opens grid"}, []string{"Date", "combo box", "collapsed", "opens grid"}},
		{"haspopup tree", "Folder", "", AXState{Expanded: ptr(false), HasPopup: ptr("tree")},
			[]string{"Folder", "combo box", "collapsed", "opens tree"}, []string{"Folder", "combo box", "collapsed", "opens tree"}},
		{"haspopup menu", "Size", "Large", AXState{Expanded: ptr(false), HasPopup: ptr("menu")},
			[]string{"Size", "combo box", "Large", "collapsed"}, []string{"Size", "combo box", "collapsed", "Large"}},
		{"haspopup true", "Size", "Large", AXState{Expanded: ptr(false), HasPopup: ptr("true")},
			[]string{"Size", "combo box", "Large", "collapsed"}, []string{"Size", "combo box", "collapsed", "Large"}},
		{"native select", "Fruit", "Apples", AXState{Expanded: ptr(false), SelectElement: true},
			[]string{"Fruit", "combo box", "Apples", "collapsed"}, []string{"Fruit", "combo box", "collapsed", "Apples"}},
		{"native select menu", "Fruit", "Apples", AXState{Expanded: ptr(false), SelectElement: true, HasPopup: ptr("menu")},
			[]string{"Fruit", "combo box", "Apples", "collapsed"}, []string{"Fruit", "combo box", "collapsed", "Apples"}},
	} {
		fe := &FocusedElement{Role: ptr("combobox"), Name: ptr(c.name), AXState: c.state}
		if c.value != "" {
			fe.Value = ptr(c.value)
		}
		if got := AnnounceNVDA(nil, nil, fe, nil); !reflect.DeepEqual(got, c.focus) {
			t.Errorf("%s focus: %q, want %q", c.label, got, c.focus)
		}
		f := BrowseField{Role: "combobox", Name: c.name, Content: c.value, AXState: c.state}
		if got := NVDABrowseEnter(nil, nil, f, BrowseQuickNav); !reflect.DeepEqual(got, c.browse) {
			t.Errorf("%s quick nav: %q, want %q", c.label, got, c.browse)
		}
	}
	// Autocomplete drops the popup, implicit or typed, in focus mode.
	for _, p := range []*string{nil, ptr("listbox"), ptr("dialog")} {
		fe := &FocusedElement{Role: ptr("combobox"), Name: ptr("City"), AXState: AXState{Autocomplete: ptr("list"), Expanded: ptr(false), HasPopup: p}}
		if got, want := AnnounceNVDA(nil, nil, fe, nil), []string{"City", "combo box", "collapsed", "has auto complete"}; !reflect.DeepEqual(got, want) {
			t.Errorf("autocomplete haspopup=%q focus: %q, want %q", deref(p), got, want)
		}
		// Browse mode reads the buffer, which keeps the popup.
		popup := "opens list"
		if p != nil && *p == "dialog" {
			popup = "opens dialog"
		}
		f := BrowseField{Role: "combobox", Name: "City", AXState: AXState{Autocomplete: ptr("list"), Expanded: ptr(false), HasPopup: p}}
		if got, want := NVDABrowseEnter(nil, nil, f, BrowseQuickNav), []string{"City", "combo box", "collapsed", "has auto complete", popup}; !reflect.DeepEqual(got, want) {
			t.Errorf("autocomplete haspopup=%q quick nav: %q, want %q", deref(p), got, want)
		}
	}
}

// An editable combo box with its list box popup outside it, driven by
// aria-activedescendant: "editable" (kept on a focusable combo box), the
// list box entered with the first option made active (NVDA's focus), not
// again within it, and the combo box read whole once the active descendant
// goes (Chromium's focus back on it). A native <select> closing its popup,
// and a native Windows dialog's combo box, are left as they were.
func TestAnnounceNVDAComboBoxPopup(t *testing.T) {
	combo := func(expanded bool, value string, ad *ActiveDescendant) *FocusedElement {
		fe := &FocusedElement{Role: ptr("combobox"), Name: ptr("Country"), Value: ptr(value), NodeID: 10, ActiveDescendant: ad, Context: []ContextItem{{Role: "main"}}}
		fe.Expanded, fe.Autocomplete, fe.Editable = ptr(expanded), ptr("list"), true
		return fe
	}
	opt := func(id int, name string, pos int) *ActiveDescendant {
		return &ActiveDescendant{Role: ptr("option"), Name: ptr(name), NodeID: id, AXState: AXState{Selected: ptr(true)}, NVDAPosInSet: pos, NVDASetSize: 4,
			OutsideContext: []ContextItem{{Role: "listbox", Name: "Countries"}}, Outside: true, SharedContext: 0}
	}
	for _, c := range []struct {
		label     string
		cur, prev *FocusedElement
		want      []string
	}{
		{"focus", combo(false, "", nil), nil, []string{"main landmark", "Country", "combo box", "collapsed", "has auto complete", "editable", "blank"}},
		{"first option", combo(true, "c", opt(11, "Canada", 1)), combo(true, "c", nil), []string{"Countries", "list", "Canada", "1 of 4"}},
		{"next option", combo(true, "c", opt(12, "Chile", 2)), combo(true, "c", opt(11, "Canada", 1)), []string{"Chile", "2 of 4"}},
		{"option chosen", combo(false, "Chile", nil), combo(true, "c", opt(12, "Chile", 2)),
			[]string{"main landmark", "Country", "combo box", "collapsed", "has auto complete", "editable", "Chile"}},
		{"popup under the same ancestors", combo(false, "Chile", nil), combo(true, "c", func() *ActiveDescendant { a := opt(12, "Chile", 2); a.SharedContext = 1; return a }()),
			[]string{"Country", "combo box", "collapsed", "has auto complete", "editable", "Chile"}},
		{"list box hidden, attribute left", combo(false, "Chile", &ActiveDescendant{Missing: true, NodeID: 12}), combo(true, "c", opt(12, "Chile", 2)),
			[]string{"main landmark", "Country", "combo box", "collapsed", "has auto complete", "editable", "Chile"}},
	} {
		if got := AnnounceNVDA(nil, nil, c.cur, c.prev); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s = %q, want %q", c.label, got, c.want)
		}
	}
	// A native <select>: its popup closing says what changed.
	sel := func(expanded bool, value string, ad *ActiveDescendant) *FocusedElement {
		fe := &FocusedElement{Role: ptr("combobox"), Name: ptr("Fruit"), Value: ptr(value), NodeID: 20, ActiveDescendant: ad}
		fe.Expanded, fe.SelectElement = ptr(expanded), true
		return fe
	}
	dates := &ActiveDescendant{Role: ptr("option"), Name: ptr("Dates"), NodeID: 21, Context: []ContextItem{{Role: "listbox"}}}
	if got, want := AnnounceNVDA(nil, nil, sel(false, "Dates", nil), sel(true, "Apples", dates)), []string{"Dates", "collapsed"}; !reflect.DeepEqual(got, want) {
		t.Errorf("native select closing = %q, want %q", got, want)
	}
	native := combo(false, "", nil)
	native.Autocomplete, native.Win32 = nil, true
	if got, want := AnnounceNVDA(nil, nil, native, nil), []string{"main landmark", "Country", "combo box", "collapsed", "blank"}; !reflect.DeepEqual(got, want) {
		t.Errorf("native Windows combo box = %q, want %q", got, want)
	}
}

// A menu item drops "collapsed"/"expanded" only for the generic popup
// (processAndLabelStates: State.HASPOPUP, from aria-haspopup true or menu);
// one opening a dialog, grid, list or tree keeps it (Ia2Web._get_states made
// it HASPOPUP_DIALOG and the like), in focus, browse mode and on a change. A
// query keeps it for every value.
func TestNVDAMenuItemPopupExpanded(t *testing.T) {
	for _, c := range []struct {
		popup string
		word  string
		keeps bool
	}{
		{"true", "subMenu", false},
		{"menu", "subMenu", false},
		{"dialog", "opens dialog", true},
		{"grid", "opens grid", true},
		{"listbox", "opens list", true},
		{"tree", "opens tree", true},
	} {
		inMenu := []ContextItem{{Role: "menu", Name: "Edit"}}
		closed := &FocusedElement{Role: ptr("menuitem"), Name: ptr("Settings…"), NodeID: 5, Context: inMenu,
			AXState: AXState{HasPopup: ptr(c.popup), Expanded: ptr(false)}}
		open := &FocusedElement{Role: ptr("menuitem"), Name: ptr("Settings…"), NodeID: 5, Context: inMenu,
			AXState: AXState{HasPopup: ptr(c.popup), Expanded: ptr(true)}}
		focus := []string{"Settings…", c.word}
		if c.keeps {
			focus = []string{"Settings…", "collapsed", c.word}
		}
		if got := AnnounceNVDA(nil, nil, closed, nil); !reflect.DeepEqual(got, focus) {
			t.Errorf("aria-haspopup=%q focus: %q, want %q", c.popup, got, focus)
		}
		query := []string{"Settings…", "menu item", "focused", "collapsed", c.word}
		if got := NVDAReportFocus(nil, nil, closed); !reflect.DeepEqual(got, query) {
			t.Errorf("aria-haspopup=%q query: %q, want %q", c.popup, got, query)
		}
		var change []string
		if c.keeps {
			change = []string{"expanded"}
		}
		if got := AnnounceNVDA(nil, nil, open, closed); !slices.Equal(got, change) {
			t.Errorf("aria-haspopup=%q expanded: %q, want %q", c.popup, got, change)
		}
		f := BrowseField{Role: "menuitem", Name: "Settings…", Content: "Settings…", AXState: closed.AXState}
		browse := []string{"menu item", c.word, "Settings…"}
		if c.keeps {
			browse = []string{"menu item", "collapsed", c.word, "Settings…"}
		}
		if got := NVDABrowseEnter(nil, nil, f, BrowseCaret); !reflect.DeepEqual(got, browse) {
			t.Errorf("aria-haspopup=%q by line: %q, want %q", c.popup, got, browse)
		}
	}
}

// A focused <dl> (Chromium's DescriptionList, no ARIA role) is NVDA's LIST in
// its developer info, as roleOfNVDA says it.
func TestNVDARoleNameDescriptionList(t *testing.T) {
	if got := NVDARoleName(&FocusedElement{ChromeRole: "DescriptionList"}); got != "LIST" {
		t.Errorf("NVDARoleName: %q, want LIST", got)
	}
}

// A focus ancestor that is the same node with the same role isn't entered
// again though its name changed (NVDA compares the objects): a heading named
// by its content, its button swapped for a text field. Another node with the
// same role and name, or the same node with another role, is entered.
func TestNVDAEnteredContextSameNode(t *testing.T) {
	heading := func(id int, name string) []ContextItem {
		return []ContextItem{{Role: "heading", Name: name, NodeID: id, State: AXState{Level: ptr(1)}}}
	}
	for _, c := range []struct {
		cur, prev []ContextItem
		entered   int
	}{
		{heading(7, "Audit walkthrough document"), heading(7, "Rename document Audit walkthrough document"), 0},
		{heading(7, "Audit"), heading(8, "Audit"), 0}, // same role and name: as before
		{heading(7, "Audit"), heading(8, "Other"), 1},
		{heading(0, "Audit"), heading(0, "Other"), 1}, // no node to go by
		{[]ContextItem{{Role: "group", Name: "Audit", NodeID: 7}}, heading(7, "Other"), 1},
	} {
		if got := enteredContextNVDA(c.cur, c.prev); len(got) != c.entered {
			t.Errorf("enteredContextNVDA(%+v, %+v) = %+v, want %d entered", c.cur, c.prev, got, c.entered)
		}
	}
	prev := &FocusedElement{Role: ptr("button"), Name: ptr("Rename document Audit walkthrough document"), NodeID: 20,
		Context: heading(7, "Rename document Audit walkthrough document")}
	cur := &FocusedElement{Role: ptr("textbox"), Name: ptr("Rename"), NodeID: 21, Context: heading(7, "Audit walkthrough document")}
	if got := AnnounceNVDA(nil, nil, cur, prev); len(got) == 0 || got[0] != "Rename" || slices.Contains(got, "heading") {
		t.Errorf("AnnounceNVDA = %q, want no heading", got)
	}
}

// A combo box's popup option outside it is NVDA's focus too (Chromium's
// GetActiveDescendant checks no containment): the combo box is not an
// ancestor entered, only the option's own are.
func TestAnnounceNVDAFocusedActiveDescendantOutsideLeavesElementOut(t *testing.T) {
	btn := &FocusedElement{Role: ptr("button"), Name: ptr("Go"), NodeID: 1}
	combo := &FocusedElement{Role: ptr("combobox"), Name: ptr("City"), NodeID: 40, ActiveDescendant: &ActiveDescendant{
		Role: ptr("option"), Name: ptr("Rome"), NodeID: 41, PosInSet: ptr(2), SetSize: ptr(2), NVDAPosInSet: 2, NVDASetSize: 2,
		OutsideContext: []ContextItem{{Role: "listbox", Name: "Cities"}}, Outside: true}}
	got := AnnounceNVDA(nil, nil, combo, btn)
	want := []string{"Cities", "list", "Rome", "not selected", "2 of 2"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("outside option = %q, want %q", got, want)
	}
}
