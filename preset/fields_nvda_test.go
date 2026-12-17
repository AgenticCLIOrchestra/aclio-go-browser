package preset

import (
	"reflect"
	"testing"
)

// NVDA's field properties in focus speech, in its order: name, role, value,
// states (visited 11, protected 14, multi line 20), description, current,
// has details, position, level, the error message while invalid, the
// placeholder while empty, and an edit field's text, "blank" when empty.
func TestAnnounceNVDAFieldProperties(t *testing.T) {
	for _, c := range []struct {
		fe   *FocusedElement
		want []string
	}{
		{&FocusedElement{Role: ptr("link"), Name: ptr("Home"), AXState: AXState{Visited: true, SamePage: true, Current: ptr("page")}},
			[]string{"Home", "link", "visited", "same page", "current page"}},
		{&FocusedElement{Role: ptr("button"), Name: ptr("Step 2"), AXState: AXState{Current: ptr("true")}}, []string{"Step 2", "button", "current"}},
		{&FocusedElement{Role: ptr("textbox"), Name: ptr("PIN"), AXState: AXState{Protected: true, Required: true}}, []string{"PIN", "edit", "protected", "required", "blank"}},
		{&FocusedElement{Role: ptr("textbox"), Name: ptr("Notes"), AXState: AXState{Multiline: true}}, []string{"Notes", "edit", "multi line", "blank"}},
		{&FocusedElement{Role: ptr("textbox"), Name: ptr("Email"), AXState: AXState{Placeholder: ptr("name@example.com")}}, []string{"Email", "edit", "name@example.com", "blank"}},
		{&FocusedElement{Role: ptr("textbox"), Name: ptr("Email"), Value: ptr("a"), AXState: AXState{Placeholder: ptr("name@example.com")}}, []string{"Email", "edit", "a"}},
		{&FocusedElement{Role: ptr("textbox"), Name: ptr("Code"), AXState: AXState{Invalid: ptr("true"), ErrorMessage: ptr("Too short")}}, []string{"Code", "edit", "invalid entry", "Too short", "blank"}},
		{&FocusedElement{Role: ptr("textbox"), Name: ptr("Code"), AXState: AXState{ErrorMessage: ptr("Too short")}}, []string{"Code", "edit", "blank"}}, // valid: no message
		{&FocusedElement{Role: ptr("button"), Name: ptr("Save"), AXState: AXState{Details: []string{"*", "comment", "doc-footnote"}}}, // Chrome's order, one each
			[]string{"Save", "button", "has details", "has comment", "has foot note"}},
		// A definition and a plain div: "has details" for each of Chrome's entries.
		{&FocusedElement{Role: ptr("button"), Name: ptr("Note"), AXState: AXState{Details: []string{"*", "definition"}}}, []string{"Note", "button", "has details", "has details"}},
		{&FocusedElement{Role: ptr("button"), Name: ptr("Visit"), AXState: AXState{Visited: true}}, []string{"Visit", "button"}},       // links only
		{&FocusedElement{Role: ptr("grid"), Name: ptr("Results"), AXState: AXState{Busy: true}}, []string{"Results", "table", "busy"}}, // aria-busy
	} {
		if got := AnnounceNVDA(nil, nil, c.fe, nil); !reflect.DeepEqual(got, c.want) {
			t.Errorf("AnnounceNVDA(%s) = %q, want %q", *c.fe.Name, got, c.want)
		}
	}
	// A change of aria-current is spoken; losing it says nothing.
	tab := func(cur *string) *FocusedElement {
		return &FocusedElement{Role: ptr("link"), Name: ptr("Two"), NodeID: 5, AXState: AXState{Current: cur}}
	}
	if got := AnnounceNVDA(nil, nil, tab(ptr("step")), tab(nil)); !reflect.DeepEqual(got, []string{"current step"}) {
		t.Errorf("becoming current = %q", got)
	}
	if got := AnnounceNVDA(nil, nil, tab(nil), tab(ptr("step"))); len(got) != 0 {
		t.Errorf("no longer current = %q", got)
	}
	// VoiceOver says them as its states, before the role (and a focused
	// link's role before its name).
	if got := Announce(&FocusedElement{Role: ptr("link"), Name: ptr("Home"), AXState: AXState{Visited: true, Current: ptr("page")}}, nil, ""); !reflect.DeepEqual(got, []string{"visited", "current page", "link", "Home"}) {
		t.Errorf("VoiceOver = %q", got)
	}
}

// In browse mode a link's states come before its role, and an empty
// field's placeholder takes its value's place.
func TestNVDABrowseEnterFieldProperties(t *testing.T) {
	for _, c := range []struct {
		f    BrowseField
		want []string
	}{
		{BrowseField{Role: "link", Content: "Skip", AXState: AXState{SamePage: true, Visited: true}}, []string{"visited", "same page", "link", "Skip"}},
		{BrowseField{Role: "textbox", Name: "Email", NameExplicit: true, AXState: AXState{Placeholder: ptr("name@example.com")}}, []string{"Email", "edit", "name@example.com"}},
		{BrowseField{Role: "textbox", Name: "Code", NameExplicit: true, Value: "12", AXState: AXState{Invalid: ptr("true"), ErrorMessage: ptr("Too short")}},
			[]string{"Code", "edit", "invalid entry", "12", "Too short"}},
		{BrowseField{Role: "button", Content: "Save", BufferDetails: []string{"comment"}, AXState: AXState{Details: []string{"comment"}, Current: ptr("step")}}, []string{"button", "current step", "has comment", "Save"}},
		// The buffer's kinds, not Chrome's details-roles: a comment before
		// the button is "has details" there; each kind once, comment first.
		{BrowseField{Role: "button", Content: "Save", BufferDetails: []string{""}, AXState: AXState{Details: []string{"comment"}}}, []string{"button", "has details", "Save"}},
		{BrowseField{Role: "button", Content: "Save", BufferDetails: []string{"", "doc-footnote", "comment"}, AXState: AXState{Details: []string{"*", "comment", "doc-footnote"}}}, []string{"button", "has comment", "has foot note", "has details", "Save"}},
	} {
		if got := NVDABrowseEnter(nil, nil, c.f, BrowseCaret); !reflect.DeepEqual(got, c.want) {
			t.Errorf("NVDABrowseEnter(%+v) = %q, want %q", c.f, got, c.want)
		}
	}
}
