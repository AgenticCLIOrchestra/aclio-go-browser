package preset

import (
	"reflect"
	"slices"
	"strings"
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
		if got := VoiceOverHint(fe, nil, ""); !reflect.DeepEqual(got, c.hint) {
			t.Errorf("%q (fieldset %v): VoiceOverHint = %q, want %q", c.from, c.fieldset, got, c.hint)
		}
		if got := VoiceOverItemHint(fe); !reflect.DeepEqual(got, c.hint) {
			t.Errorf("%q (fieldset %v): VoiceOverItemHint = %q, want %q", c.from, c.fieldset, got, c.hint)
		}
		if got := AnnounceNVDA(nil, nil, fe, nil); !reflect.DeepEqual(got, []string{"Save", "button", "Saves the draft"}) {
			t.Errorf("%q (fieldset %v): AnnounceNVDA = %q", c.from, c.fieldset, got)
		}
	}
	// The new instructions are VoiceOver's alone: NVDA reads a radio
	// button, a disclosure triangle and a group the cursor is on as before.
	for _, fe := range []*FocusedElement{
		{Role: ptr("radio"), Name: ptr("Small"), Description: ptr("Fits a cup"), AXState: AXState{DescriptionFrom: "title"}},
		{Role: ptr("button"), Name: ptr("More"), ChromeRole: "DisclosureTriangle", Description: ptr("Shows details"), AXState: AXState{DescriptionFrom: "title"}},
		{Role: ptr("list"), Name: ptr("Fruit"), Description: ptr("Picked today"), AXState: AXState{DescriptionFrom: "title"}},
	} {
		plain := AnnounceNVDA(nil, nil, fe, nil)
		g := *fe
		g.VoiceOverGroup = true
		if got := AnnounceNVDA(nil, nil, &g, nil); !reflect.DeepEqual(got, plain) {
			t.Errorf("%s: AnnounceNVDA marked as a group = %q, want %q", *fe.Role, got, plain)
		}
		if !slices.Contains(plain, *fe.Description) || slices.ContainsFunc(plain, func(s string) bool { return strings.HasPrefix(s, "To ") }) {
			t.Errorf("%s: AnnounceNVDA = %q, want its description and no instructions", *fe.Role, plain)
		}
	}
	if got := VoiceOverHelpTag(button("title", false)); got != "Saves the draft" {
		t.Errorf("VoiceOverHelpTag(title) = %q", got)
	}
	if got := VoiceOverHelpTag(button("aria-describedby", false)); got != "" {
		t.Errorf("VoiceOverHelpTag(aria-describedby) = %q, want none", got)
	}
	// "When an item has a help tag": Speak Help (the default) speaks it,
	// Speak Notification has a sound in its place, Do Nothing leaves it out;
	// instructions, VO+Shift+N and VO+Shift+H don't change, nor a hint with
	// no help tag.
	for tags, want := range map[VoiceOverHelpTags][]string{
		"":                                 {hint, "Saves the draft"},
		VoiceOverHelpTagsSpeakHelp:         {hint, "Saves the draft"},
		VoiceOverHelpTagsSpeakNotification: {hint, "(sound: help tag)"},
		VoiceOverHelpTagsDoNothing:         {hint},
	} {
		fe := button("title", false)
		if got := VoiceOverHint(fe, nil, tags); !reflect.DeepEqual(got, want) {
			t.Errorf("help tags %q: VoiceOverHint = %q, want %q", tags, got, want)
		}
		if got := VoiceOverHint(button("aria-describedby", false), nil, tags); !reflect.DeepEqual(got, []string{hint}) {
			t.Errorf("help tags %q, no help tag: VoiceOverHint = %q", tags, got)
		}
		if got := VoiceOverItemHint(fe); !reflect.DeepEqual(got, []string{hint, "Saves the draft"}) {
			t.Errorf("help tags %q: VoiceOverItemHint = %q", tags, got)
		}
	}
	if got := VoiceOverHint(&FocusedElement{Role: ptr("heading"), Name: ptr("Intro"), NodeID: 4, Description: ptr("About"),
		AXState: AXState{DescriptionFrom: "title"}}, nil, VoiceOverHelpTagsDoNothing); got != nil {
		t.Errorf("help tag alone, do nothing: VoiceOverHint = %q, want none", got)
	}
	bad := Blind()
	bad.VoiceOverHelpTags = "speak tooltip"
	if err := Validate(bad); err == nil || !strings.Contains(err.Error(), "VoiceOverHelpTags") {
		t.Errorf("unknown help tag setting: Validate = %v", err)
	}
	for _, v := range VoiceOverHelpTagsSettings() {
		p := Blind()
		p.VoiceOverHelpTags = v
		if err := Validate(p); err != nil {
			t.Errorf("help tags %q: Validate = %v", v, err)
		}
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
		// Worded by input type ("email", "telephone", "url"), still text fields.
		{&FocusedElement{Role: ptr("textbox"), Name: ptr("Mail"), AXState: AXState{InputType: "email"}}, []string{"To enter text in this field, type."}},
		{&FocusedElement{Role: ptr("textbox"), Name: ptr("Phone"), AXState: AXState{InputType: "tel"}}, []string{"To enter text in this field, type."}},
		{&FocusedElement{Role: ptr("textbox"), Name: ptr("Site"), AXState: AXState{InputType: "url"}}, []string{"To enter text in this field, type."}},
		// A password field ("secure edit text") is a text field too.
		{&FocusedElement{Role: ptr("textbox"), Name: ptr("PIN"), AXState: AXState{Protected: true}}, []string{"To enter text in this field, type."}},
		{&FocusedElement{Role: ptr("textbox"), Name: ptr("Id"), AXState: AXState{ReadOnly: true}}, nil},
		{&FocusedElement{Role: ptr("combobox"), Name: ptr("Size"), AXState: AXState{SelectElement: true}}, []string{"To display a list of options, press Control-Option-Space."}},
		// A select-only ARIA combo box opens its list as a <select> does; an
		// editable one is typed into as a text field is (low confidence).
		{&FocusedElement{Role: ptr("combobox"), Name: ptr("Fruit")}, []string{"To display a list of options, press Control-Option-Space."}},
		{&FocusedElement{Role: ptr("combobox"), Name: ptr("Town"), AXState: AXState{Editable: true}}, []string{"To enter text in this field, type."}},
		{&FocusedElement{Role: ptr("combobox"), Name: ptr("Town"), AXState: AXState{Editable: true, HasPopup: ptr("listbox")}}, []string{"To enter text in this field, type."}},
		{&FocusedElement{Role: ptr("combobox"), Name: ptr("Town"), AXState: AXState{Editable: true, ReadOnly: true}}, nil},
		{&FocusedElement{Role: ptr("button"), Name: ptr("Menu"), AXState: AXState{HasPopup: ptr("menu")}}, []string{"To display a list of options, press Control-Option-Space."}},
		{&FocusedElement{Role: ptr("button"), Name: ptr("Share"), AXState: AXState{HasPopup: ptr("dialog")}}, []string{"To display a list of options, press Control-Option-Space."}},
		// A file input ("file upload button") is a button.
		{&FocusedElement{Role: ptr("button"), Name: ptr("Photo"), AXState: AXState{InputType: "file"}}, []string{"To click this button, press Control-Option-Space."}},
		{&FocusedElement{Role: ptr("combobox"), Name: ptr("City"), AXState: AXState{Autocomplete: ptr("list"), Editable: true}}, []string{"To enter text in this field, type."}},
		{&FocusedElement{Role: ptr("heading"), Name: ptr("Intro")}, nil},
		{&FocusedElement{Role: ptr("radio"), Name: ptr("Small")}, []string{"To select this radio button, press Control-Option-Space."}},
		{&FocusedElement{Role: ptr("slider"), Name: ptr("Volume")}, []string{"To begin interacting with this slider, press Control-Option-Shift-Down Arrow."}},
		// A stepper (an ARIA spin button, or a number input, which Chromium
		// gives VoiceOver as AXIncrementor too) and a splitter (a separator
		// with a value) are interacted with as a slider is; an <hr> isn't.
		{&FocusedElement{Role: ptr("spinbutton"), Name: ptr("Seats")}, []string{"To begin interacting with this stepper, press Control-Option-Shift-Down Arrow."}},
		{&FocusedElement{Role: ptr("spinbutton"), Name: ptr("Age"), AXState: AXState{InputType: "number"}}, []string{"To begin interacting with this stepper, press Control-Option-Shift-Down Arrow."}},
		{&FocusedElement{Role: ptr("separator"), Name: ptr("Panes"), Value: ptr("50")}, []string{"To begin interacting with this splitter, press Control-Option-Shift-Down Arrow."}},
		{&FocusedElement{Role: ptr("separator"), Name: ptr("Panes"), AXState: AXState{ValueMin: ptr(0.0), ValueMax: ptr(100.0)}}, []string{"To begin interacting with this splitter, press Control-Option-Shift-Down Arrow."}},
		{&FocusedElement{Role: ptr("separator"), Name: ptr("")}, nil},
		{&FocusedElement{Role: ptr("tab"), Name: ptr("Prices")}, []string{"To select this tab, press Control-Option-Space."}},
		{&FocusedElement{Role: ptr("button"), Name: ptr("More"), ChromeRole: "DisclosureTriangle"}, []string{"To expand or collapse this disclosure triangle, press Control-Option-Space."}},
		{&FocusedElement{Role: ptr("button"), Name: ptr("More"), ChromeRole: "DisclosureTriangleGrouped"}, []string{"To expand or collapse this disclosure triangle, press Control-Option-Space."}},
		// A toggle button is a button, ahead of a popup, as its role word.
		{&FocusedElement{Role: ptr("button"), Name: ptr("Bold"), AXState: AXState{Pressed: ptr("false")}}, []string{"To click this button, press Control-Option-Space."}},
		{&FocusedElement{Role: ptr("button"), Name: ptr("Mode"), AXState: AXState{Pressed: ptr("true"), HasPopup: ptr("menu")}}, []string{"To click this button, press Control-Option-Space."}},
		// A group the cursor is on, not interacting: its role in the hint.
		{&FocusedElement{Role: ptr("list"), Name: ptr("Fruit"), VoiceOverGroup: true}, []string{"To start interacting with the items in this list, press Control-Option-Shift-Down Arrow."}},
		{&FocusedElement{Role: ptr("navigation"), Name: ptr("Main"), VoiceOverGroup: true}, []string{"To start interacting with the items in this navigation, press Control-Option-Shift-Down Arrow."}},
		{&FocusedElement{Role: ptr("table"), Name: ptr("People"), VoiceOverGroup: true}, []string{"To start interacting with the items in this table, press Control-Option-Shift-Down Arrow."}},
		{&FocusedElement{Role: ptr("row"), Name: ptr("Ann"), VoiceOverGroup: true}, []string{"To start interacting with the items in this group, press Control-Option-Shift-Down Arrow."}},
		{&FocusedElement{Role: ptr("list"), Name: ptr("Fruit")}, nil},
	} {
		if got := VoiceOverHint(c.fe, nil, ""); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s %q: VoiceOverHint = %q, want %q", *c.fe.Role, *c.fe.Name, got, c.want)
		}
	}
}

// A hint comes only when VoiceOver's cursor lands on an item: focus moving
// to the element, or its active descendant moving; it is the active
// descendant's when there is one.
func TestVoiceOverHintOnlyOnLanding(t *testing.T) {
	link := &FocusedElement{Role: ptr("link"), Name: ptr("Home"), NodeID: 4}
	if got := VoiceOverHint(link, link, ""); got != nil {
		t.Errorf("focus stayed: VoiceOverHint = %q, want none", got)
	}
	if got := VoiceOverHint(link, &FocusedElement{NodeID: 5}, ""); len(got) != 1 {
		t.Errorf("focus moved: VoiceOverHint = %q", got)
	}
	opt := func(id int) *FocusedElement {
		return &FocusedElement{Role: ptr("listbox"), Name: ptr("Fruit"), NodeID: 9,
			ActiveDescendant: &ActiveDescendant{Role: ptr("option"), Name: ptr("Apple"), NodeID: id,
				Description: ptr("Red"), AXState: AXState{DescriptionFrom: "title"}}}
	}
	if got := VoiceOverHint(opt(2), opt(1), ""); !reflect.DeepEqual(got, []string{"Red"}) {
		t.Errorf("active descendant moved: VoiceOverHint = %q", got)
	}
	if got := VoiceOverHint(opt(2), opt(2), ""); got != nil {
		t.Errorf("active descendant stayed: VoiceOverHint = %q", got)
	}
	if got := Announce(opt(2), opt(1), ""); !reflect.DeepEqual(got, []string{"Apple"}) {
		t.Errorf("active descendant moved: Announce = %q, want its help tag left for the hint", got)
	}
	if got := VoiceOverItemHint(nil); got != nil {
		t.Errorf("nothing focused: VoiceOverItemHint = %q", got)
	}
	radio := func(id int) *FocusedElement {
		return &FocusedElement{Role: ptr("radio"), Name: ptr("Small"), NodeID: id}
	}
	if got := VoiceOverHint(radio(6), radio(6), ""); got != nil {
		t.Errorf("radio stayed focused: VoiceOverHint = %q, want none", got)
	}
	if got := VoiceOverHint(radio(7), radio(6), ""); !reflect.DeepEqual(got, []string{"To select this radio button, press Control-Option-Space."}) {
		t.Errorf("radio landed on: VoiceOverHint = %q", got)
	}
	// A stepper and a splitter: the hint when focus lands on them, none
	// while it stays; VO-Shift-N reads it.
	for _, c := range []struct {
		fe   func(id int) *FocusedElement
		want []string
	}{
		{func(id int) *FocusedElement {
			return &FocusedElement{Role: ptr("spinbutton"), Name: ptr("Seats"), Value: ptr("2"), NodeID: id}
		}, []string{"To begin interacting with this stepper, press Control-Option-Shift-Down Arrow."}},
		{func(id int) *FocusedElement {
			return &FocusedElement{Role: ptr("separator"), Name: ptr("Panes"), Value: ptr("50"), NodeID: id}
		}, []string{"To begin interacting with this splitter, press Control-Option-Shift-Down Arrow."}},
	} {
		if got := VoiceOverHint(c.fe(11), c.fe(11), ""); got != nil {
			t.Errorf("%s stayed focused: VoiceOverHint = %q, want none", *c.fe(0).Role, got)
		}
		if got := VoiceOverHint(c.fe(11), &FocusedElement{NodeID: 10}, ""); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s landed on: VoiceOverHint = %q, want %q", *c.fe(0).Role, got, c.want)
		}
		if got := VoiceOverItemHint(c.fe(11)); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: VoiceOverItemHint = %q, want %q", *c.fe(0).Role, got, c.want)
		}
	}
	// A group the cursor landed on (the session marks it) has the hint to
	// interact with it, then its help tag; VO-Shift-N reads the same.
	list := &FocusedElement{Role: ptr("list"), Name: ptr("Fruit"), NodeID: 8, VoiceOverGroup: true,
		Description: ptr("Picked today"), AXState: AXState{DescriptionFrom: "title"}}
	want := []string{"To start interacting with the items in this list, press Control-Option-Shift-Down Arrow.", "Picked today"}
	if got := VoiceOverItemHint(list); !reflect.DeepEqual(got, want) {
		t.Errorf("group: VoiceOverItemHint = %q, want %q", got, want)
	}
}
