package preset

import (
	"reflect"
	"slices"
	"testing"
)

// Browse mode wording: single-line fields read whole (role first when moving
// by line, content first for quick navigation and focus), containers
// announced on entry and left with "out of …" (but not landmarks).
// Useful content as NVDA's nodeHasUsefulContent counts it: more than 3
// characters, or one that isn't white space or private use.
func TestNVDAUsefulContent(t *testing.T) {
	for text, want := range map[string]bool{"": false, "  ": false, "": false, "": false, "a": true, "    ": true, "X": true} {
		if got := NVDAUsefulContent(text); got != want {
			t.Errorf("NVDAUsefulContent(%q) = %v, want %v", text, got, want)
		}
	}
}

// By character or word (BrowseDetail), a field entered says what it is but
// not its text, a list item is a marker with its level, and leaving a
// single-line field or any container (a landmark too) says "out of …".
func TestNVDABrowseDetail(t *testing.T) {
	for _, c := range []struct {
		name string
		f    BrowseField
		want []string
	}{
		{"link", BrowseField{Role: "link", Name: "terms", Content: "terms"}, []string{"link"}},
		{"list item", BrowseField{Role: "listitem", AXState: AXState{Level: ptr(2)}}, []string{"list item", "level 2"}},
		{"list", BrowseField{Role: "list", Items: 2}, []string{"list", "with 2 items"}},
		{"edit with a label", BrowseField{Role: "textbox", Name: "Query", NameExplicit: true, LabelVisible: true}, []string{"edit"}},
		{"unnamed form", BrowseField{Role: "form"}, []string{"section"}},
		// An option of a read-only list box, entered by character (CARET):
		// never "not selected", which only focus says; a disabled selected
		// one, not selectable to Chromium, keeps "selected".
		{"unselected option", BrowseField{Role: "option", Name: "Pear", Content: "Pear", AXState: AXState{Selected: ptr(false)}}, []string{"list item"}},
		{"option, no aria-selected", BrowseField{Role: "option", Name: "Pear", Content: "Pear"}, []string{"list item"}},
		{"selected option", BrowseField{Role: "option", Name: "Pear", Content: "Pear", AXState: AXState{Selected: ptr(true)}}, []string{"list item"}},
		{"disabled selected option", BrowseField{Role: "option", Name: "Pear", Content: "Pear", AXState: AXState{Selected: ptr(true), Disabled: true}}, []string{"list item", "unavailable", "selected"}},
	} {
		if got := NVDABrowseEnter(nil, nil, c.f, BrowseDetail); !reflect.DeepEqual(got, c.want) {
			t.Errorf("enter %s: %q, want %q", c.name, got, c.want)
		}
	}
	noLists := NVDADefaults()
	noLists.ReportLists = false
	if got := NVDABrowseEnter(nil, &noLists, BrowseField{Role: "listitem", AXState: AXState{Level: ptr(2)}}, BrowseDetail); got != nil {
		t.Errorf("list item, lists off: %q", got)
	}
	for _, c := range []struct {
		f    BrowseField
		want []string
	}{
		{BrowseField{Role: "link", Content: "terms"}, []string{"out of link"}},
		{BrowseField{Role: "main"}, []string{"out of main landmark"}},
		{BrowseField{Role: "list", Items: 2}, []string{"out of list"}},
		{BrowseField{Role: "listitem"}, nil},
		{BrowseField{Role: "form"}, []string{"out of section"}},
		{BrowseField{Role: "separator"}, nil},
	} {
		if got := NVDABrowseExitDetail(nil, nil, c.f); !reflect.DeepEqual(got, c.want) {
			t.Errorf("exit %s: %q, want %q", c.f.Role, got, c.want)
		}
	}
}

func TestNVDABrowseEnter(t *testing.T) {
	for _, c := range []struct {
		name   string
		f      BrowseField
		reason BrowseReason
		want   []string
	}{
		{"heading by line", BrowseField{Role: "heading", Name: "Welcome", Content: "Welcome", AXState: AXState{Level: ptr(1)}}, BrowseCaret, []string{"heading", "level 1", "Welcome"}},
		{"heading by H", BrowseField{Role: "heading", Name: "Welcome", Content: "Welcome", AXState: AXState{Level: ptr(1)}}, BrowseQuickNav, []string{"Welcome", "heading", "level 1"}},
		// A mixed toggle button is NVDA's half checked, with not pressed before it.
		{"mixed toggle button by line", BrowseField{Role: "button", Name: "Bold", Content: "Bold", AXState: AXState{Pressed: ptr("mixed")}}, BrowseCaret, []string{"toggle button", "not pressed", "half checked", "Bold"}},
		{"link by line", BrowseField{Role: "link", Name: "terms", Content: "terms"}, BrowseCaret, []string{"link", "terms"}},
		{"link by K", BrowseField{Role: "link", Name: "terms", Content: "terms"}, BrowseQuickNav, []string{"terms", "link"}},
		{"edit by E", BrowseField{Role: "textbox", Name: "Query", Value: "cats"}, BrowseQuickNav, []string{"Query", "edit", "cats"}},
		// A keyboard shortcut as getKeyboardShortcutsSpeech speaks it.
		{"button with a shortcut by B", BrowseField{Role: "button", Name: "Help", Content: "Help", AXState: AXState{KeyShortcuts: ptr("Shift+?")}}, BrowseQuickNav, []string{"Help", "button", "Shift+question"}},
		{"button with two shortcuts by line", BrowseField{Role: "button", Name: "Help", Content: "Help", AXState: AXState{KeyShortcuts: ptr("?  Control+S")}}, BrowseCaret, []string{"button", "question  Control+S", "Help"}},
		// By line, a name only when it isn't met as text: an aria-label (on a
		// check box, its text), not a visible <label>.
		{"check box, aria-label", BrowseField{Role: "checkbox", Name: "Agree", NameExplicit: true, AXState: AXState{Checked: ptr("false")}}, BrowseCaret, []string{"check box", "not checked", "Agree"}},
		{"check box, label", BrowseField{Role: "checkbox", Name: "Agree", NameExplicit: true, LabelVisible: true, AXState: AXState{Checked: ptr("false")}}, BrowseCaret, []string{"check box", "not checked"}},
		{"check box, label, by X", BrowseField{Role: "checkbox", Name: "Agree", NameExplicit: true, LabelVisible: true, AXState: AXState{Checked: ptr("false")}}, BrowseQuickNav, []string{"Agree", "check box", "not checked"}},
		// Browse mode reads with CARET, SAYALL or QUICKNAV, never FOCUS:
		// no "not selected" (_processNegativeStates), and "selected" dropped
		// on a selectable check box but kept on a disabled one, which
		// Chromium doesn't make selectable.
		{"unselected check box by line", BrowseField{Role: "checkbox", Name: "Agree", NameExplicit: true, LabelVisible: true, AXState: AXState{Checked: ptr("false"), Selected: ptr(false)}}, BrowseCaret, []string{"check box", "not checked"}},
		{"unselected check box by X", BrowseField{Role: "checkbox", Name: "Agree", NameExplicit: true, LabelVisible: true, AXState: AXState{Checked: ptr("false"), Selected: ptr(false)}}, BrowseQuickNav, []string{"Agree", "check box", "not checked"}},
		{"selected check box by line", BrowseField{Role: "checkbox", Name: "Agree", NameExplicit: true, LabelVisible: true, AXState: AXState{Checked: ptr("false"), Selected: ptr(true)}}, BrowseCaret, []string{"check box", "not checked"}},
		{"disabled selected check box by line", BrowseField{Role: "checkbox", Name: "Agree", NameExplicit: true, LabelVisible: true, AXState: AXState{Checked: ptr("false"), Selected: ptr(true), Disabled: true}}, BrowseCaret, []string{"check box", "unavailable", "selected", "not checked"}},
		{"edit, aria-label", BrowseField{Role: "textbox", Name: "Query", NameExplicit: true, Value: "cats"}, BrowseCaret, []string{"Query", "edit", "cats"}},
		{"edit, label", BrowseField{Role: "textbox", Name: "Query", NameExplicit: true, LabelVisible: true, Value: "cats"}, BrowseCaret, []string{"edit", "cats"}},
		// A name-is-content field named explicitly shows its name in place
		// of its children (gecko_ia2's renderChildren false), said once.
		{"link, aria-label", BrowseField{Role: "link", Name: "Close", NameExplicit: true, Content: "X"}, BrowseCaret, []string{"link", "Close"}},
		{"link, long text and aria-label", BrowseField{Role: "link", Name: "Read more about exports", NameExplicit: true, Content: "Read more", AXState: AXState{SamePage: true}, HasURL: true}, BrowseCaret, []string{"same page", "link", "Read more about exports"}},
		{"link, long text and aria-label by K", BrowseField{Role: "link", Name: "Read more about exports", NameExplicit: true, Content: "Read more", AXState: AXState{SamePage: true}, HasURL: true}, BrowseQuickNav, []string{"Read more about exports", "same page", "link"}},
		{"link, text is its name, by K", BrowseField{Role: "link", Name: "Read more", Content: "Read more", AXState: AXState{SamePage: true}, HasURL: true}, BrowseQuickNav, []string{"Read more", "same page", "link"}},
		{"button, text and aria-label", BrowseField{Role: "button", Name: "Close dialog", NameExplicit: true, Content: "Close"}, BrowseCaret, []string{"button", "Close dialog"}},
		{"button, text and aria-label by B", BrowseField{Role: "button", Name: "Close dialog", NameExplicit: true, Content: "Close"}, BrowseQuickNav, []string{"Close dialog", "button"}},
		{"icon button", BrowseField{Role: "button", Name: "Close", NameExplicit: true}, BrowseCaret, []string{"button", "Close"}},
		{"icon font button", BrowseField{Role: "button", Name: "Close", NameExplicit: true, Content: ""}, BrowseCaret, []string{"button", "Close"}},
		{"icon font button by B", BrowseField{Role: "button", Name: "Close", NameExplicit: true, Content: ""}, BrowseQuickNav, []string{"Close", "button"}},
		{"link with text and aria-label", BrowseField{Role: "link", Name: "Close", NameExplicit: true, Content: "X"}, BrowseQuickNav, []string{"Close", "link"}},
		{"named group, legend", BrowseField{Role: "group", Name: "Ship", NameExplicit: true, LabelVisible: true}, BrowseCaret, []string{"grouping"}},
		{"named group, aria-label", BrowseField{Role: "group", Name: "Ship", NameExplicit: true}, BrowseCaret, []string{"Ship", "grouping"}},
		{"plain list", BrowseField{Role: "list", Items: 3}, BrowseCaret, []string{"list", "with 3 items"}},
		{"one item", BrowseField{Role: "list", Items: 1}, BrowseCaret, []string{"list", "with 1 item"}},
		// A <dl> (Chromium's DescriptionList, ROLE_SYSTEM_LIST, read-only by
		// default) is a list to NVDA's buffer.
		{"dl by line", BrowseField{ChromeRole: "DescriptionList", Items: 4}, BrowseCaret, []string{"list", "with 4 items"}},
		{"dl by L", BrowseField{ChromeRole: "DescriptionList", Items: 4, Content: "Apple"}, BrowseQuickNav, []string{"list", "with 4 items"}},
		// The name of a table with no visible caption is its summary, text on a
		// line of its own in the buffer (the session's tableSummary), not
		// field speech.
		{"table, aria-label", BrowseField{Role: "table", Name: "Prices", NameExplicit: true, Rows: 3, Columns: 4}, BrowseCaret, []string{"table", "with 3 rows and 4 columns"}},
		{"table, caption", BrowseField{Role: "table", Name: "Prices", NameExplicit: true, LabelVisible: true, Rows: 3, Columns: 4}, BrowseCaret, []string{"table", "with 3 rows and 4 columns"}},
		{"table by T", BrowseField{Role: "table", Name: "Prices", NameExplicit: true, Rows: 3, Columns: 4}, BrowseQuickNav, []string{"Prices", "table", "with 3 rows and 4 columns"}},
		{"main", BrowseField{Role: "main"}, BrowseCaret, []string{"main landmark"}},
		{"named nav by D", BrowseField{Role: "navigation", Name: "Primary"}, BrowseQuickNav, []string{"Primary", "navigation landmark"}},
		{"unnamed group", BrowseField{Role: "group"}, BrowseCaret, nil},
		{"separator", BrowseField{Role: "separator"}, BrowseCaret, []string{"separator"}},
		{"paragraph", BrowseField{Role: "paragraph"}, BrowseCaret, nil},
		// A date, time or colour input by Chrome's Windows role: a date input
		// is a date editor, layout (its spin buttons are fields of their own,
		// their text the buffer's, not their value), a named time input a
		// grouping, a colour input the session's button; a timer, comment or
		// suggestion is layout (its text, no role).
		{"date input by line", BrowseField{Role: "textbox", ChromeRole: "Date", Name: "Born", NameExplicit: true, Content: "mm / dd / yyyy"}, BrowseCaret, nil},
		{"date input's spin button by line", BrowseField{Role: "spinbutton", Name: "Month", NameExplicit: true, Value: "0", Content: "mm"}, BrowseCaret, []string{"Month", "spin button", "mm"}},
		{"date input's spin button by F", BrowseField{Role: "spinbutton", Name: "Month", NameExplicit: true, Value: "0", Content: "mm"}, BrowseQuickNav, []string{"mm", "Month", "spin button"}},
		{"spin button with no text", BrowseField{Role: "spinbutton", Name: "Qty", NameExplicit: true, Value: "3"}, BrowseCaret, []string{"Qty", "spin button", "3"}},
		{"time input by line", BrowseField{Role: "textbox", ChromeRole: "InputTime", Name: "At", NameExplicit: true, Content: "--:--"}, BrowseCaret, []string{"At", "grouping"}},
		{"colour input by line", BrowseField{Role: "button", ChromeRole: "ColorWell", Name: "Ink", NameExplicit: true, Value: "#000000"}, BrowseCaret, []string{"color chooser", "0% red 0% green 0% blue", "Ink"}},
		{"timer", BrowseField{Role: "timer", Content: "5"}, BrowseCaret, nil},
		{"comment", BrowseField{Role: "comment", Content: "Check"}, BrowseCaret, nil},
		// A progress bar with no value is a busy indicator, single-line, its
		// value a blank (gecko_ia2's EMPTY_TEXT_NODE); with one a progress
		// bar. A <dd> is an unnamed grouping, layout; an image map layout too
		// (its area links alone).
		{"busy indicator by line", BrowseField{Role: "progressbar", Name: "Loading", NameExplicit: true}, BrowseCaret, []string{"Loading", "busy indicator"}},
		{"progress bar by line", BrowseField{Role: "progressbar", Name: "Upload", NameExplicit: true, Value: "40"}, BrowseCaret, []string{"Upload", "progress bar", "40"}},
		{"definition", BrowseField{Role: "definition", Content: "A cat"}, BrowseCaret, nil},
		{"image map", BrowseField{Role: "image", Name: "Floor plan", NameExplicit: true, AXState: AXState{ImageMap: true}}, BrowseCaret, nil},
		// A treegrid is a table to NVDA's buffer (gecko_ia2), its rows tree
		// view items: a row's start says expanded or collapsed and its level,
		// not its role, for every reason; a row of a table says nothing.
		{"treegrid by line", BrowseField{Role: "treegrid", Name: "Files", NameExplicit: true, Rows: 3, Columns: 2}, BrowseCaret, []string{"table", "with 3 rows and 2 columns"}},
		{"treegrid by T", BrowseField{Role: "treegrid", Name: "Files", NameExplicit: true, Rows: 3, Columns: 2}, BrowseQuickNav, []string{"Files", "table", "with 3 rows and 2 columns"}},
		{"treegrid row", BrowseField{Role: "row", Name: "src", InTreeGrid: true, AXState: AXState{Expanded: ptr(true), Level: ptr(1)}}, BrowseCaret, []string{"expanded", "level 1"}},
		{"collapsed treegrid row by T", BrowseField{Role: "row", Name: "lib", InTreeGrid: true, AXState: AXState{Expanded: ptr(false), Level: ptr(2)}}, BrowseQuickNav, []string{"collapsed", "level 2"}},
		{"treegrid leaf row by character", BrowseField{Role: "row", InTreeGrid: true, AXState: AXState{Level: ptr(3)}}, BrowseDetail, []string{"level 3"}},
		{"treegrid row, nothing to say", BrowseField{Role: "row", InTreeGrid: true}, BrowseCaret, nil},
		{"table row", BrowseField{Role: "row", AXState: AXState{Expanded: ptr(true), Level: ptr(1)}}, BrowseCaret, nil},
		// ARIA DPUB roles by Chromium's Windows roles: a doc-noteref is a link
		// (its states before its role), a doc-chapter a landmark with no
		// landmark attribute ("landmark", its name always reported), a
		// doc-footnote a marker ("foot note"), a doc-pagebreak a separator, a
		// doc-cover a graphic, a doc-subtitle a heading, a doc-biblioentry a
		// list item (a marker only by character or word); a doc-tip (a note)
		// and a doc-abstract (a section) are layout.
		{"doc-noteref by line", BrowseField{Role: "doc-noteref", Name: "1", Content: "1", AXState: AXState{Visited: true}}, BrowseCaret, []string{"visited", "link", "1"}},
		{"doc-noteref by K", BrowseField{Role: "doc-noteref", Name: "1", Content: "1"}, BrowseQuickNav, []string{"1", "link"}},
		{"doc-chapter by line", BrowseField{Role: "doc-chapter", Name: "One", NameExplicit: true}, BrowseCaret, []string{"One", "landmark"}},
		{"doc-chapter by D", BrowseField{Role: "doc-chapter", Name: "One", NameExplicit: true}, BrowseQuickNav, []string{"One", "landmark"}},
		{"doc-chapter by character", BrowseField{Role: "doc-chapter", Name: "One", NameExplicit: true}, BrowseDetail, []string{"One", "landmark"}},
		{"doc-footnote by line", BrowseField{Role: "doc-footnote", Content: "A note."}, BrowseCaret, []string{"foot note"}},
		{"doc-pagebreak by line", BrowseField{Role: "doc-pagebreak"}, BrowseCaret, []string{"separator"}},
		{"doc-cover by G", BrowseField{Role: "doc-cover", Name: "Cover", Content: "Cover"}, BrowseQuickNav, []string{"Cover", "graphic"}},
		{"doc-subtitle by line", BrowseField{Role: "doc-subtitle", Name: "A tale", Content: "A tale"}, BrowseCaret, []string{"heading", "A tale"}},
		{"doc-biblioentry by line", BrowseField{Role: "doc-biblioentry", Content: "Smith"}, BrowseCaret, nil},
		{"doc-endnote by character", BrowseField{Role: "doc-endnote", Content: "Smith"}, BrowseDetail, []string{"list item"}},
		{"doc-tip by line", BrowseField{Role: "doc-tip", Content: "Hint"}, BrowseCaret, nil},
		{"doc-abstract by line", BrowseField{Role: "doc-abstract", Name: "Summary", NameExplicit: true, Content: "Text"}, BrowseCaret, nil},
		// A <figcaption> or a table's <caption> (IA2_ROLE_CAPTION) is a
		// container with reportFigures.
		{"figcaption by line", BrowseField{ChromeRole: "Figcaption", Name: "A cat", Content: "A cat"}, BrowseCaret, []string{"caption"}},
		{"table caption by line", BrowseField{Role: "caption", Content: "Fruits"}, BrowseCaret, []string{"caption"}},
		// An unnamed form is IA2_ROLE_SECTION with the landmark attribute
		// "form" (xml-roles): a container said by its role, "section"; a named
		// one IA2_ROLE_FORM, "form".
		{"unnamed form by line", BrowseField{Role: "form"}, BrowseCaret, []string{"section"}},
		{"unnamed form by D", BrowseField{Role: "form"}, BrowseQuickNav, []string{"section"}},
		{"named form by D", BrowseField{Role: "form", Name: "Prefs", NameExplicit: true}, BrowseQuickNav, []string{"Prefs", "form"}},
		// A tab panel is a property page, layout to getPresentationCategory,
		// named or not: by focus and quick navigation a named one says its
		// name and role (getControlFieldSpeech's special case), by line and
		// by character nothing; an unnamed one nothing ever.
		{"named tab panel by focus", BrowseField{Role: "tabpanel", Name: "Details", NameExplicit: true, LabelVisible: true, Content: "Details content."}, BrowseQuickNav, []string{"Details", "property page"}},
		{"named tab panel by line", BrowseField{Role: "tabpanel", Name: "Details", NameExplicit: true, LabelVisible: true, Content: "Details content."}, BrowseCaret, nil},
		{"named tab panel by character", BrowseField{Role: "tabpanel", Name: "Details", NameExplicit: true, LabelVisible: true, Content: "Details content."}, BrowseDetail, nil},
		{"unnamed tab panel by focus", BrowseField{Role: "tabpanel", Content: "Details content."}, BrowseQuickNav, nil},
		{"unnamed tab panel by line", BrowseField{Role: "tabpanel", Content: "Details content."}, BrowseCaret, nil},
	} {
		if got := NVDABrowseEnter(nil, nil, c.f, c.reason); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
	for _, c := range []struct {
		f    BrowseField
		want []string
	}{
		{BrowseField{Role: "list", Items: 2}, []string{"out of list"}},
		{BrowseField{Role: "table"}, []string{"out of table"}},
		{BrowseField{Role: "treegrid"}, []string{"out of table"}},
		{BrowseField{Role: "row", InTreeGrid: true, AXState: AXState{Expanded: ptr(true)}}, nil},
		{BrowseField{Role: "main"}, nil},
		{BrowseField{Role: "link"}, nil},
		{BrowseField{Role: "doc-chapter", Name: "One"}, nil},
		{BrowseField{Role: "doc-footnote"}, nil},
		{BrowseField{ChromeRole: "Figcaption"}, []string{"out of caption"}},
		{BrowseField{ChromeRole: "DescriptionList", Items: 4}, []string{"out of list"}},
		{BrowseField{Role: "form"}, []string{"out of section"}},
		{BrowseField{Role: "form", Name: "Prefs"}, []string{"out of form"}},
		{BrowseField{Role: "caption"}, []string{"out of caption"}},
		// By line, a landmark (Role.LANDMARK) is left silently, named or
		// not; a named region isn't one to speech (gecko_ia2 makes it
		// Role.REGION, and "region" isn't in aria.landmarkRoles), so leaving
		// it says "out of region" (speakExitForLine). Focus and quick
		// navigation say no "out of …" at all (session's focusFrom).
		{BrowseField{Role: "navigation", Name: "Primary"}, nil},
		{BrowseField{Role: "navigation"}, nil},
		{BrowseField{Role: "complementary", Name: "Related"}, nil},
		{BrowseField{Role: "region", Name: "Filters"}, []string{"out of region"}},
		{BrowseField{Role: "region"}, nil}, // unnamed: layout
		{BrowseField{Role: "tabpanel", Name: "Details"}, nil},
	} {
		if got := NVDABrowseExit(nil, nil, c.f); !reflect.DeepEqual(got, c.want) {
			t.Errorf("exit %s %s: %q, want %q", c.f.Role, c.f.ChromeRole, got, c.want)
		}
	}
	// By character or word a landmark is left with "out of landmark"
	// (speakExitForOther), a link with "out of link".
	if got, want := NVDABrowseExitDetail(nil, nil, BrowseField{Role: "doc-chapter", Name: "One"}), []string{"out of landmark"}; !reflect.DeepEqual(got, want) {
		t.Errorf("exit doc-chapter by character: %q, want %q", got, want)
	}
	if got, want := NVDABrowseExitDetail(nil, nil, BrowseField{Role: "doc-noteref", Content: "1"}), []string{"out of link"}; !reflect.DeepEqual(got, want) {
		t.Errorf("exit doc-noteref by character: %q, want %q", got, want)
	}
	// With reportLandmarks off a DPUB landmark and a form, named or not, are
	// layout; with reportFigures off a caption is.
	off := NVDADefaults()
	off.ReportLandmarks, off.ReportFigures = false, false
	for _, f := range []BrowseField{{Role: "doc-chapter", Name: "One"}, {Role: "form"}, {Role: "form", Name: "Prefs"}, {ChromeRole: "Figcaption"}, {Role: "caption"}} {
		if got := NVDABrowseCategory(&off, f); got != BrowseLayout {
			t.Errorf("%s %s with its setting off: category %v, want layout", f.Role, f.ChromeRole, got)
		}
	}
	// A <code>, <em>, <strong>, <sub> or <sup> (TEXTFRAME, as a <dt> or
	// <time>) is layout in NVDA's buffer, named or not; so is an unnamed
	// row group, a named one a grouping's container.
	for _, f := range []BrowseField{{Role: "term", Name: "Cat"}, {Role: "code"}, {Role: "code", Name: "Hello"}, {Role: "emphasis"},
		{Role: "strong", Name: "Hello"}, {Role: "subscript"}, {Role: "superscript", Name: "2"}, {Role: "rowgroup"}} {
		if got := NVDABrowseCategory(nil, f); got != BrowseLayout {
			t.Errorf("%s %q: category %v, want layout", f.Role, f.Name, got)
		}
		if got := NVDABrowseEnter(nil, nil, f, BrowseCaret); got != nil {
			t.Errorf("enter %s %q = %q, want nothing", f.Role, f.Name, got)
		}
	}
	if got := NVDABrowseCategory(nil, BrowseField{Role: "rowgroup", Name: "Totals"}); got != BrowseContainer {
		t.Errorf("named rowgroup: category %v, want container", got)
	}
	// VoiceOver's buffer keeps these roles as it had them: layout.
	for _, f := range []BrowseField{{Role: "doc-chapter", Name: "One"}, {Role: "doc-noteref", Content: "1"}, {Role: "doc-footnote"},
		{ChromeRole: "Figcaption"}, {Role: "caption"}, {Role: "form"}, {ChromeRole: "DescriptionList", Items: 4}} {
		if got := VoiceOverBufferCategory(nil, f); got != BrowseLayout {
			t.Errorf("VoiceOver %s %s: category %v, want layout", f.Role, f.ChromeRole, got)
		}
	}
	// A tab panel is layout, named or not, to NVDA's and VoiceOver's
	// buffers; NVDA announces a named one on focus and quick navigation.
	for _, c := range []struct {
		f         BrowseField
		announced bool
	}{
		{BrowseField{Role: "tabpanel", Name: "Details"}, true},
		{BrowseField{Role: "tabpanel"}, false},
		{BrowseField{Role: "group", Name: "Ship"}, false},
		{BrowseField{Role: "region", Name: "Plain"}, false},
	} {
		if c.f.Role == "tabpanel" {
			if got := NVDABrowseCategory(nil, c.f); got != BrowseLayout {
				t.Errorf("tab panel %q: category %v, want layout", c.f.Name, got)
			}
			if got := VoiceOverBufferCategory(nil, c.f); got != BrowseLayout {
				t.Errorf("VoiceOver tab panel %q: category %v, want layout", c.f.Name, got)
			}
		}
		if got := NVDAAnnouncedOnFocus(nil, c.f); got != c.announced {
			t.Errorf("NVDAAnnouncedOnFocus %s %q: %v, want %v", c.f.Role, c.f.Name, got, c.announced)
		}
	}
}

// A graphic inside a link is a field of its own in NVDA's buffer, its alt
// its text, its role after it on quick navigation and focus, before it by
// line; the link's name, taken from its contents, isn't said apart. With
// reportGraphics off the graphic is layout, its text alone.
func TestNVDABrowseGraphicInLink(t *testing.T) {
	link := BrowseField{Role: "link", Name: "Quarterly report Quarterly report", Content: "Quarterly report Quarterly report",
		ContentParts: []BrowseContentPart{{Text: "Quarterly report", Graphic: true}, {Text: "Quarterly report"}}, AXState: AXState{SamePage: true}}
	off := NVDADefaults()
	off.ReportGraphics = false
	for _, c := range []struct {
		name   string
		s      *NVDASettings
		f      BrowseField
		reason BrowseReason
		want   []string
	}{
		{"by K", nil, link, BrowseQuickNav, []string{"Quarterly report", "graphic", "Quarterly report", "same page", "link"}},
		{"by line", nil, link, BrowseCaret, []string{"same page", "link", "graphic", "Quarterly report", "Quarterly report"}},
		{"by character", nil, link, BrowseDetail, []string{"same page", "link"}},
		{"graphics off, by K", &off, link, BrowseQuickNav, []string{"Quarterly report", "Quarterly report", "same page", "link"}},
		// A name from the contents that isn't the text, not said; an
		// explicit one is, in place of the text.
		{"name from contents", nil, BrowseField{Role: "link", Name: "Read more", Content: "Read"}, BrowseQuickNav, []string{"Read", "link"}},
		{"explicit name", nil, BrowseField{Role: "link", Name: "Read more", NameExplicit: true, Content: "Read"}, BrowseQuickNav, []string{"Read more", "link"}},
		// A link holding only an image: its name as its text.
		{"image only", nil, BrowseField{Role: "link", Name: "Quarterly report", AXState: AXState{SamePage: true}}, BrowseQuickNav, []string{"Quarterly report", "same page", "link"}},
	} {
		if got := NVDABrowseEnter(nil, c.s, c.f, c.reason); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
}

// A description (aria-describedby, title) is spoken on quick navigation and
// focus only, with reportObjectDescriptions; an aria-description by line, in
// say all and by character or word too, and entering a layout field. One
// that is the field's text or name isn't repeated.
func TestNVDABrowseDescription(t *testing.T) {
	described := BrowseField{Role: "textbox", Name: "Name", NameExplicit: true, Description: "Enter your full name"}
	aria := described
	aria.DescriptionFromAria = true
	span := BrowseField{Role: "generic", Content: "Paris", Description: "capital of France", AXState: AXState{DescriptionFromAria: true}}
	noDesc := NVDADefaults()
	noDesc.ReportObjectDescriptions = false
	for _, c := range []struct {
		name   string
		s      *NVDASettings
		f      BrowseField
		reason BrowseReason
		want   []string
	}{
		{"describedby by line", nil, described, BrowseCaret, []string{"Name", "edit"}},
		{"describedby by word", nil, described, BrowseDetail, []string{"Name", "edit"}},
		{"describedby by F", nil, described, BrowseQuickNav, []string{"Name", "edit", "Enter your full name"}},
		{"describedby by F, descriptions off", &noDesc, described, BrowseQuickNav, []string{"Name", "edit"}},
		{"aria-description by line", nil, aria, BrowseCaret, []string{"Name", "edit", "Enter your full name"}},
		{"aria-description by word", nil, aria, BrowseDetail, []string{"Name", "edit", "Enter your full name"}},
		{"aria-description, descriptions off", &noDesc, aria, BrowseCaret, []string{"Name", "edit", "Enter your full name"}},
		{"description is the name", nil, BrowseField{Role: "textbox", Name: "Name", NameExplicit: true, Description: "Name"}, BrowseQuickNav, []string{"Name", "edit", "Name"}},
		{"description is the text", nil, BrowseField{Role: "button", Name: "Save", Content: "Save", Description: "Save", AXState: AXState{DescriptionFromAria: true}}, BrowseCaret, []string{"button", "Save"}},
		{"layout, aria-description", nil, span, BrowseCaret, []string{"capital of France"}},
		{"layout, title", nil, BrowseField{Role: "generic", Content: "Paris", Description: "capital of France"}, BrowseQuickNav, nil},
		{"list by L", nil, BrowseField{Role: "list", Items: 2, Description: "Steps"}, BrowseQuickNav, []string{"list", "with 2 items", "Steps"}},
		{"list by line", nil, BrowseField{Role: "list", Items: 2, Description: "Steps"}, BrowseCaret, []string{"list", "with 2 items"}},
	} {
		if got := NVDABrowseEnter(nil, c.s, c.f, c.reason); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
}

// NVDA switches to focus mode by itself in fields and widgets it can't
// operate in browse mode, not on links and buttons.
func TestNVDAShouldPassThrough(t *testing.T) {
	for role, want := range map[string]bool{
		"textbox": true, "searchbox": true, "combobox": true, "listbox": true, "option": true, "slider": true,
		"spinbutton": true, "tree": true, "treeitem": true, "menu": true, "menuitem": true, "radio": true, "tab": true,
		"gridcell": true, "link": false, "button": false, "checkbox": false, "heading": false, "list": false,
		"listitem": false,
	} {
		if got := NVDAShouldPassThrough(&FocusedElement{Role: ptr(role)}); got != want {
			t.Errorf("%s: %v, want %v", role, got, want)
		}
	}
	inToolbar := &FocusedElement{Role: ptr("button"), Context: []ContextItem{{Role: "toolbar"}}}
	if !NVDAShouldPassThrough(inToolbar) {
		t.Error("a button in a toolbar should switch to focus mode")
	}
	// A date or time input doesn't switch itself, not an edit field to NVDA
	// (a date editor, a grouping); Chrome's focus on one of its spin buttons
	// (NVDAFocus) does (ALWAYS_SWITCH_TO_PASS_THROUGH_ROLES). A colour input
	// doesn't, as a button, nor does a media element's play button.
	for chrome, want := range map[string]bool{"Date": false, "DateTime": false, "InputTime": false} {
		fe := &FocusedElement{Role: ptr("textbox"), ChromeRole: chrome}
		if got := NVDAShouldPassThrough(fe); got != want {
			t.Errorf("%s: %v, want %v", chrome, got, want)
		}
		fe.NVDAFocus = &FocusedElement{Role: ptr("spinbutton"), Name: ptr("Month")}
		if !NVDAShouldPassThrough(fe) {
			t.Errorf("%s's spin button should switch to focus mode", chrome)
		}
	}
	if NVDAShouldPassThrough(&FocusedElement{Role: ptr("generic"), ChromeRole: "Video", NVDAFocus: &FocusedElement{Role: ptr("button"), Name: ptr("play")}}) {
		t.Error("a video's play button shouldn't switch")
	}
	if NVDAShouldPassThrough(&FocusedElement{Role: ptr("button"), ChromeRole: "ColorWell"}) {
		t.Error("a colour input shouldn't switch")
	}
	// Read-only widgets stay in browse mode, except the fields NVDA lets
	// through anyway (a read-only text field still switches).
	if NVDAShouldPassThrough(&FocusedElement{Role: ptr("slider"), AXState: AXState{ReadOnly: true}}) {
		t.Error("a read-only slider shouldn't switch")
	}
	if !NVDAShouldPassThrough(&FocusedElement{Role: ptr("textbox"), AXState: AXState{ReadOnly: true}}) {
		t.Error("a read-only text field should switch")
	}
	// A list item is read-only by default in Chromium, so stays in browse
	// mode, unless its list is focusable (#13221); an option isn't.
	inList := &FocusedElement{Role: ptr("listitem"), Context: []ContextItem{{Role: "list"}}}
	if NVDAShouldPassThrough(inList) {
		t.Error("a list item in a plain list shouldn't switch")
	}
	inFocusable := &FocusedElement{Role: ptr("listitem"), Context: []ContextItem{{Role: "list", Focusable: true}}}
	if !NVDAShouldPassThrough(inFocusable) {
		t.Error("a list item in a focusable list should switch")
	}
	nested := &FocusedElement{Role: ptr("listitem"), Context: []ContextItem{{Role: "list", Focusable: true}, {Role: "group"}}}
	if NVDAShouldPassThrough(nested) {
		t.Error("a list item whose parent isn't the focusable list shouldn't switch")
	}
	if !NVDAShouldPassThrough(&FocusedElement{Role: ptr("option"), Context: []ContextItem{{Role: "listbox"}}}) {
		t.Error("an option should switch")
	}
	// NVDA checks the EDITABLE state whatever the role, ahead of the
	// read-only check: a contenteditable <div>, <p> or <h2> switches.
	// Disabled (UNAVAILABLE), the read-only check comes first: a read-only
	// one stays, another switches by its EDITABLE state among the
	// always-switch conditions, as a disabled edit field does.
	for _, role := range []string{"generic", "paragraph", "heading"} {
		fe := &FocusedElement{Role: ptr(role), Name: ptr("Notes"), AXState: AXState{Editable: true}}
		if !NVDAShouldPassThrough(fe) {
			t.Errorf("a contenteditable %s should switch", role)
		}
		fe.ReadOnly = true
		if !NVDAShouldPassThrough(fe) {
			t.Errorf("a read-only contenteditable %s should switch", role)
		}
		fe.Disabled = true
		if NVDAShouldPassThrough(fe) {
			t.Errorf("a disabled read-only contenteditable %s shouldn't switch", role)
		}
		fe.ReadOnly = false
		if !NVDAShouldPassThrough(fe) {
			t.Errorf("a disabled contenteditable %s should switch", role)
		}
		if NVDAShouldPassThrough(&FocusedElement{Role: ptr(role)}) {
			t.Errorf("a plain %s shouldn't switch", role)
		}
	}
	// Chromium clears the editable state on a focusable tree item or option
	// (aria-activedescendant in an editor), so a read-only one stays in
	// browse mode as without it; and on a native <select>'s options.
	for _, role := range []string{"treeitem", "option"} {
		fe := &FocusedElement{Role: ptr(role), AXState: AXState{Editable: true, ReadOnly: true}}
		if NVDAShouldPassThrough(fe) {
			t.Errorf("a focused read-only %s in an editor shouldn't switch", role)
		}
	}
	if NVDAShouldPassThrough(&FocusedElement{Role: ptr("generic"), ChromeRole: "MenuListOption", AXState: AXState{Editable: true, ReadOnly: true}}) {
		t.Error("a native select's option has no editable state")
	}
}

// A grid or tree grid keeping DOM focus switches by its active descendant,
// NVDA's focus object (Chromium's focus event is for it): a row, a cell or
// a header is always passed through. With none, or a missing or ignored
// one (Chromium's focus stays on the container), the container decides.
func TestNVDAShouldPassThroughActiveDescendant(t *testing.T) {
	for _, container := range []string{"grid", "treegrid"} {
		for role, want := range map[string]bool{
			"row": true, "gridcell": true, "cell": true, "columnheader": true, "rowheader": true,
		} {
			fe := &FocusedElement{Role: ptr(container), ActiveDescendant: &ActiveDescendant{Role: ptr(role), Context: []ContextItem{{Role: "rowgroup"}}}}
			if got := NVDAShouldPassThrough(fe); got != want {
				t.Errorf("%s, active %s: %v, want %v", container, role, got, want)
			}
		}
		for name, ad := range map[string]*ActiveDescendant{
			"none":    nil,
			"missing": {Missing: true},
			"ignored": {Role: ptr("row"), AXState: AXState{Ignored: true}},
		} {
			if NVDAShouldPassThrough(&FocusedElement{Role: ptr(container), ActiveDescendant: ad}) {
				t.Errorf("%s, %s active descendant: should stay in browse mode", container, name)
			}
		}
	}
	// A read-only grid's cell still switches (#5118); a read-only slider as
	// an active descendant doesn't, its own state deciding.
	ro := &FocusedElement{Role: ptr("grid"), AXState: AXState{ReadOnly: true}, ActiveDescendant: &ActiveDescendant{Role: ptr("gridcell"), AXState: AXState{ReadOnly: true}}}
	if !NVDAShouldPassThrough(ro) {
		t.Error("a read-only grid's active cell should switch")
	}
	if NVDAShouldPassThrough(&FocusedElement{Role: ptr("group"), ActiveDescendant: &ActiveDescendant{Role: ptr("slider"), AXState: AXState{ReadOnly: true}}}) {
		t.Error("a read-only active slider shouldn't switch")
	}
	// A toolbar's active button: NVDA walks up from it to the toolbar.
	if !NVDAShouldPassThrough(&FocusedElement{Role: ptr("toolbar"), ActiveDescendant: &ActiveDescendant{Role: ptr("button")}}) {
		t.Error("a toolbar's active button should switch")
	}
	// Activation decides on the container, as before: a menu's active item
	// isn't clicked in place of the menu.
	if !NVDAShouldPassThroughOnActivate(&FocusedElement{Role: ptr("menu"), ActiveDescendant: &ActiveDescendant{Role: ptr("menuitem")}}) {
		t.Error("activating a menu with an active item should switch")
	}
}

// Activating in browse mode switches to focus mode for fields and widgets
// NVDA can't operate there; a radio button, tab, menu item or option, or a
// button in a toolbar (focus-change-only roles), is clicked instead.
func TestNVDAShouldPassThroughOnActivate(t *testing.T) {
	for role, want := range map[string]bool{
		"textbox": true, "combobox": true, "listbox": true, "slider": true, "spinbutton": true, "tree": true,
		"radio": false, "tab": false, "menuitem": false, "link": false, "button": false, "checkbox": false,
		"listitem": false, "option": true,
	} {
		if got := NVDAShouldPassThroughOnActivate(&FocusedElement{Role: ptr(role)}); got != want {
			t.Errorf("%s: %v, want %v", role, got, want)
		}
	}
	inToolbar := &FocusedElement{Role: ptr("button"), Context: []ContextItem{{Role: "toolbar"}}}
	if NVDAShouldPassThroughOnActivate(inToolbar) {
		t.Error("a button in a toolbar should be clicked")
	}
	// Editable text, a contenteditable or what is inside it (a paragraph of
	// the editor, which Chromium makes editable too), switches.
	for _, role := range []string{"generic", "paragraph", "heading"} {
		if !NVDAShouldPassThroughOnActivate(&FocusedElement{Role: ptr(role), AXState: AXState{Editable: true}}) {
			t.Errorf("activating editable %s should switch", role)
		}
	}
	// A tree item that isn't focused keeps its editable state.
	if !NVDAShouldPassThroughOnActivate(&FocusedElement{Role: ptr("treeitem"), AXState: AXState{Editable: true, ReadOnly: true}}) {
		t.Error("activating a read-only editable tree item should switch")
	}
	// A list item, read-only by default, is clicked, unless it has focus and
	// its list is focusable (#13221: NVDA tests the focused state).
	for _, focusable := range []bool{false, true} {
		for _, focused := range []bool{false, true} {
			li := &FocusedElement{Role: ptr("listitem"), Focused: focused, Context: []ContextItem{{Role: "list", Focusable: focusable}}}
			if got, want := NVDAShouldPassThroughOnActivate(li), focused && focusable; got != want {
				t.Errorf("a list item (list focusable %v, focused %v): %v, want %v", focusable, focused, got, want)
			}
		}
	}
}

func TestNVDABrowseTableDescriptionNotSpoken(t *testing.T) {
	f := BrowseField{Role: "table", Rows: 2, Columns: 2, Description: "Sales"}
	for _, s := range NVDABrowseEnter(nil, nil, f, BrowseQuickNav) {
		if s == "Sales" {
			t.Errorf("table by T spoke its description")
		}
	}
	// NVDA's table case (tableSeq) has no description at all.
	named := BrowseField{Role: "table", Name: "Prices", NameExplicit: true, Rows: 2, Columns: 2, Description: "Sales"}
	if got, want := NVDABrowseEnter(nil, nil, named, BrowseQuickNav), []string{"Prices", "table", "with 2 rows and 2 columns"}; !reflect.DeepEqual(got, want) {
		t.Errorf("named table by T: %q, want %q", got, want)
	}
}

// Escape in focus mode NVDA entered by itself reaches the page on a menu
// item or table cell (IGNORE_DISABLE_PASS_THROUGH_WHEN_FOCUSED_ROLES), and
// switches back to browse mode on anything else, headers included.
func TestNVDAEscapeGoesToPage(t *testing.T) {
	for role, want := range map[string]bool{
		"menuitem": true, "menuitemcheckbox": true, "menuitemradio": true, "gridcell": true, "cell": true,
		"columnheader": false, "rowheader": false, "textbox": false, "combobox": false, "listbox": false,
		"option": false, "menu": false, "tab": false, "treeitem": false, "row": false, "slider": false,
	} {
		if got := NVDAEscapeGoesToPage(&FocusedElement{Role: ptr(role)}); got != want {
			t.Errorf("%s: %v, want %v", role, got, want)
		}
	}
	if NVDAEscapeGoesToPage(nil) || NVDAEscapeGoesToPage(&FocusedElement{Role: ptr("menuitem"), AXState: AXState{Ignored: true}}) {
		t.Error("no focus, or an ignored one, should switch back to browse mode")
	}
	if NVDAEscapeGoesToPage(&FocusedElement{Role: ptr("textbox"), ChromeRole: "Date"}) {
		t.Error("a date input should switch back to browse mode")
	}
	// NVDA's focus object is a grid's active descendant: its cell takes
	// Escape, its header or row doesn't, nor does the grid without one.
	for role, want := range map[string]bool{"gridcell": true, "columnheader": false, "row": false} {
		fe := &FocusedElement{Role: ptr("grid"), ActiveDescendant: &ActiveDescendant{Role: ptr(role)}}
		if got := NVDAEscapeGoesToPage(fe); got != want {
			t.Errorf("grid, active %s: %v, want %v", role, got, want)
		}
	}
	if NVDAEscapeGoesToPage(&FocusedElement{Role: ptr("grid"), ActiveDescendant: &ActiveDescendant{Missing: true}}) {
		t.Error("a grid with a missing active descendant should switch back to browse mode")
	}
}

// Alt+Arrow on a grid whose active descendant is a cell: the cell, a
// focusable field to NVDA, takes the key; a plain group's active button
// doesn't, nor does one with a missing active descendant.
func TestNVDAExpandableControlActiveDescendant(t *testing.T) {
	if !NVDAExpandableControl(&FocusedElement{Role: ptr("grid"), ActiveDescendant: &ActiveDescendant{Role: ptr("gridcell")}}) {
		t.Error("a grid's active cell should take Alt+Arrow")
	}
	if NVDAExpandableControl(&FocusedElement{Role: ptr("group"), ActiveDescendant: &ActiveDescendant{Role: ptr("button")}}) {
		t.Error("a group's active button shouldn't take Alt+Arrow")
	}
	expanded := true
	if !NVDAExpandableControl(&FocusedElement{Role: ptr("group"), ActiveDescendant: &ActiveDescendant{Role: ptr("button"), AXState: AXState{Expanded: &expanded}}}) {
		t.Error("an expanded active button should take Alt+Arrow")
	}
}

// The collapsed state comes from NVDA's focus object: a treegrid's active row.
func TestNVDACollapsedControlActiveDescendant(t *testing.T) {
	no, yes := false, true
	row := func(x *bool) *FocusedElement {
		return &FocusedElement{Role: ptr("treegrid"), ActiveDescendant: &ActiveDescendant{Role: ptr("row"), AXState: AXState{Expanded: x}}}
	}
	if !NVDACollapsedControl(row(&no)) {
		t.Error("a collapsed active row should count as collapsed")
	}
	if NVDACollapsedControl(row(&yes)) || NVDACollapsedControl(row(nil)) {
		t.Error("an expanded active row, or one without the state, isn't collapsed")
	}
	if NVDACollapsedControl(&FocusedElement{Role: ptr("treegrid"), AXState: AXState{Expanded: &no}, ActiveDescendant: &ActiveDescendant{Role: ptr("row"), AXState: AXState{Expanded: &yes}}}) {
		t.Error("the active row decides, not the container")
	}
	if !NVDACollapsedControl(&FocusedElement{Role: ptr("button"), AXState: AXState{Expanded: &no}}) {
		t.Error("a collapsed focused button is collapsed")
	}
}

// A menuStart moves NVDA's focus only to a menu (ROLE_SYSTEM_MENUPOPUP), and
// is ignored after a focus event in its batch to a menu or menu item
// (ROLE_SYSTEM_MENUITEM: menuitem, menuitemcheckbox, menuitemradio), the
// active descendant being the focus when there is one.
func TestNVDAMenuStartRoles(t *testing.T) {
	for role, want := range map[string][2]bool{
		"menu": {true, true}, "menuitem": {false, true}, "menuitemcheckbox": {false, true}, "menuitemradio": {false, true},
		"menubar": {false, false}, "button": {false, false}, "listbox": {false, false}, "option": {false, false},
	} {
		fe := &FocusedElement{Role: ptr(role)}
		if got := [2]bool{NVDAMenuPopup(fe), NVDAMenuFocus(fe)}; got != want {
			t.Errorf("%s: popup, menu focus = %v, want %v", role, got, want)
		}
	}
	if NVDAMenuPopup(nil) || NVDAMenuFocus(nil) || NVDAMenuPopup(&FocusedElement{Role: ptr("menu"), AXState: AXState{Ignored: true}}) {
		t.Error("no element, or an ignored menu, is no menu")
	}
	box := &FocusedElement{Role: ptr("combobox"), ActiveDescendant: &ActiveDescendant{Role: ptr("menuitem")}}
	if !NVDAMenuFocus(box) {
		t.Error("an active descendant menu item is a menu focus")
	}
	menu := &FocusedElement{Role: ptr("menu"), ActiveDescendant: &ActiveDescendant{Role: ptr("option")}}
	if NVDAMenuFocus(menu) {
		t.Error("an active descendant option is no menu focus")
	}
}

// A <canvas> without fallback content is a graphic in NVDA's buffer
// (Chromium's ROLE_SYSTEM_GRAPHIC with no IA2 role): one line, its name
// its content, found by G, read as an image is. One with fallback
// content is a canvas (IA2_ROLE_CANVAS), layout around its content.
// VoiceOver's buffer keeps a canvas as it was, a generic container.
func TestNVDABrowseCanvas(t *testing.T) {
	canvas := BrowseField{Role: "generic", ChromeRole: "Canvas", Name: "Chart", NameExplicit: true, Content: "Chart"}
	image := BrowseField{Role: "image", Name: "Chart", NameExplicit: true, Content: "Chart"}
	if got := NVDABrowseRole(canvas); got != "GRAPHIC" {
		t.Errorf("canvas: role %q, want GRAPHIC", got)
	}
	if got := NVDABrowseCategory(nil, canvas); got != BrowseSingleLine {
		t.Errorf("canvas: category %v, want single-line", got)
	}
	if !NVDANameIsContent(canvas) {
		t.Error("canvas: name isn't its content, want it is (a graphic's)")
	}
	for _, reason := range []BrowseReason{BrowseCaret, BrowseQuickNav} {
		got, want := NVDABrowseEnter(nil, nil, canvas, reason), NVDABrowseEnter(nil, nil, image, reason)
		if !reflect.DeepEqual(got, want) || !slices.Contains(got, "graphic") {
			t.Errorf("canvas, reason %v: enter %q, want %q as an image, with \"graphic\"", reason, got, want)
		}
	}
	fallback := BrowseField{Role: "generic", ChromeRole: "Canvas", Content: "Sales", AXState: AXState{CanvasFallback: true}}
	if got := NVDABrowseRole(fallback); got != "CANVAS" {
		t.Errorf("canvas with fallback: role %q, want CANVAS", got)
	}
	if got := NVDABrowseCategory(nil, fallback); got != BrowseLayout {
		t.Errorf("canvas with fallback: category %v, want layout", got)
	}
	if got := NVDABrowseEnter(nil, nil, fallback, BrowseCaret); got != nil {
		t.Errorf("canvas with fallback: enter %q, want nothing", got)
	}
	for _, f := range []BrowseField{canvas, fallback} {
		if got := VoiceOverBufferCategory(nil, f); got != BrowseLayout {
			t.Errorf("VoiceOver canvas %+v: category %v, want layout", f, got)
		}
	}
}
