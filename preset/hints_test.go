package preset

import (
	"reflect"
	"testing"
)

// A description from a title (or another native source) is VoiceOver's help
// tag, spoken as the hint, last; one from aria-describedby or
// aria-description is spoken with the element, as an unknown source is. A
// fieldset's is the help tag whatever its source. NVDA reads every one as
// before.
func TestVoiceOverHelpTagDescriptions(t *testing.T) {
	button := func(from string, fieldset bool) *FocusedElement {
		return &FocusedElement{Role: ptr("button"), Name: ptr("Save"), NodeID: 3, Description: ptr("Saves the draft"),
			AXState: AXState{DescriptionFrom: from, Fieldset: fieldset}}
	}
	hint := "To click this button, press Control-Option-Space."
	for _, c := range []struct {
		from     string
		fieldset bool
		announce []string
		hint     []string
	}{
		{"title", false, []string{"Save", "button"}, []string{hint, "Saves the draft"}},
		{"other", false, []string{"Save", "button"}, []string{hint, "Saves the draft"}},
		{"aria-describedby", false, []string{"Save", "button", "Saves the draft"}, []string{hint}},
		{"aria-description", false, []string{"Save", "button", "Saves the draft"}, []string{hint}},
		{"", false, []string{"Save", "button", "Saves the draft"}, []string{hint}},
		{"aria-describedby", true, []string{"Save", "button"}, []string{hint, "Saves the draft"}},
	} {
		fe := button(c.from, c.fieldset)
		if got := Announce(fe, nil, ""); !reflect.DeepEqual(got, c.announce) {
			t.Errorf("%q (fieldset %v): Announce = %q, want %q", c.from, c.fieldset, got, c.announce)
		}
		if got := VoiceOverHint(fe, nil); !reflect.DeepEqual(got, c.hint) {
			t.Errorf("%q (fieldset %v): VoiceOverHint = %q, want %q", c.from, c.fieldset, got, c.hint)
		}
		if got := VoiceOverItemHint(fe); !reflect.DeepEqual(got, c.hint) {
			t.Errorf("%q (fieldset %v): VoiceOverItemHint = %q, want %q", c.from, c.fieldset, got, c.hint)
		}
		if got := AnnounceNVDA(nil, nil, fe, nil); !reflect.DeepEqual(got, []string{"Save", "button", "Saves the draft"}) {
			t.Errorf("%q (fieldset %v): AnnounceNVDA = %q", c.from, c.fieldset, got)
		}
	}
	if got := VoiceOverHelpTag(button("title", false)); got != "Saves the draft" {
		t.Errorf("VoiceOverHelpTag(title) = %q", got)
	}
	if got := VoiceOverHelpTag(button("aria-describedby", false)); got != "" {
		t.Errorf("VoiceOverHelpTag(aria-describedby) = %q, want none", got)
	}
	// VO-Command-Slash's custom content is the description Chromium sends
	// as custom content: never the help tag.
	for from, want := range map[string]string{"aria-describedby": "Saves the draft", "aria-description": "Saves the draft", "": "Saves the draft", "title": "", "other": ""} {
		if got := VoiceOverCustomContent(button(from, false)); got != want {
			t.Errorf("VoiceOverCustomContent(%q) = %q, want %q", from, got, want)
		}
	}
	if got := VoiceOverCustomContent(button("aria-describedby", true)); got != "" {
		t.Errorf("VoiceOverCustomContent(fieldset) = %q, want none", got)
	}
}

// The instructions by role, in one table.
func TestVoiceOverInstructions(t *testing.T) {
	for _, c := range []struct {
		fe   *FocusedElement
		want []string
	}{
		{&FocusedElement{Role: ptr("link"), Name: ptr("Home")}, []string{"To click this link, press Control-Option-Space."}},
		{&FocusedElement{Role: ptr("button"), Name: ptr("Go")}, []string{"To click this button, press Control-Option-Space."}},
		{&FocusedElement{Role: ptr("checkbox"), Name: ptr("Agree")}, []string{"To select or deselect this checkbox, press Control-Option-Space."}},
		{&FocusedElement{Role: ptr("textbox"), Name: ptr("Email")}, []string{"To enter text in this field, type."}},
		{&FocusedElement{Role: ptr("searchbox"), Name: ptr("Search")}, []string{"To enter text in this field, type."}},
		{&FocusedElement{Role: ptr("textbox"), Name: ptr("Id"), AXState: AXState{ReadOnly: true}}, nil},
		{&FocusedElement{Role: ptr("combobox"), Name: ptr("Size")}, []string{"To display a list of options, press Control-Option-Space."}},
		{&FocusedElement{Role: ptr("button"), Name: ptr("Menu"), AXState: AXState{HasPopup: ptr("menu")}}, []string{"To display a list of options, press Control-Option-Space."}},
		{&FocusedElement{Role: ptr("combobox"), Name: ptr("City"), AXState: AXState{Autocomplete: ptr("list")}}, nil},
		{&FocusedElement{Role: ptr("heading"), Name: ptr("Intro")}, nil},
	} {
		if got := VoiceOverHint(c.fe, nil); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s %q: VoiceOverHint = %q, want %q", *c.fe.Role, *c.fe.Name, got, c.want)
		}
	}
}

// A hint comes only when VoiceOver's cursor lands on an item: focus moving
// to the element, or its active descendant moving; it is the active
// descendant's when there is one.
func TestVoiceOverHintOnlyOnLanding(t *testing.T) {
	link := &FocusedElement{Role: ptr("link"), Name: ptr("Home"), NodeID: 4}
	if got := VoiceOverHint(link, link); got != nil {
		t.Errorf("focus stayed: VoiceOverHint = %q, want none", got)
	}
	if got := VoiceOverHint(link, &FocusedElement{NodeID: 5}); len(got) != 1 {
		t.Errorf("focus moved: VoiceOverHint = %q", got)
	}
	opt := func(id int) *FocusedElement {
		return &FocusedElement{Role: ptr("listbox"), Name: ptr("Fruit"), NodeID: 9,
			ActiveDescendant: &ActiveDescendant{Role: ptr("option"), Name: ptr("Apple"), NodeID: id,
				Description: ptr("Red"), AXState: AXState{DescriptionFrom: "title"}}}
	}
	if got := VoiceOverHint(opt(2), opt(1)); !reflect.DeepEqual(got, []string{"Red"}) {
		t.Errorf("active descendant moved: VoiceOverHint = %q", got)
	}
	if got := VoiceOverHint(opt(2), opt(2)); got != nil {
		t.Errorf("active descendant stayed: VoiceOverHint = %q", got)
	}
	if got := Announce(opt(2), opt(1), ""); !reflect.DeepEqual(got, []string{"Apple"}) {
		t.Errorf("active descendant moved: Announce = %q, want its help tag left for the hint", got)
	}
	if got := VoiceOverItemHint(nil); got != nil {
		t.Errorf("nothing focused: VoiceOverItemHint = %q", got)
	}
}
