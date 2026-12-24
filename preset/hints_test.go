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
	here := "You are currently on a button."
	hint := "To click this button, press Control-Option-Space."
	for _, c := range []struct {
		from     string
		fieldset bool
		announce []string
		hint     []string
	}{
		{"title", false, []string{"Save", "button"}, []string{here, hint, "Saves the draft"}},
		{"other", false, []string{"Save", "button"}, []string{here, hint, "Saves the draft"}},
		{"aria-describedby", false, []string{"Save", "button", "Saves the draft"}, []string{here, hint}},
		{"aria-description", false, []string{"Save", "button", "Saves the draft"}, []string{here, hint}},
		{"", false, []string{"Save", "button", "Saves the draft"}, []string{here, hint}},
		{"aria-describedby", true, []string{"Save", "button"}, []string{here, hint, "Saves the draft"}},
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
		"":                                 {here, hint, "Saves the draft"},
		VoiceOverHelpTagsSpeakHelp:         {here, hint, "Saves the draft"},
		VoiceOverHelpTagsSpeakNotification: {here, hint, "this item has a help tag"},
		VoiceOverHelpTagsDoNothing:         {here, hint},
	} {
		fe := button("title", false)
		if got := VoiceOverHint(fe, nil, tags); !reflect.DeepEqual(got, want) {
			t.Errorf("help tags %q: VoiceOverHint = %q, want %q", tags, got, want)
		}
		if got := VoiceOverHint(button("aria-describedby", false), nil, tags); !reflect.DeepEqual(got, []string{here, hint}) {
			t.Errorf("help tags %q, no help tag: VoiceOverHint = %q", tags, got)
		}
		if got := VoiceOverItemHint(fe); !reflect.DeepEqual(got, []string{here, hint, "Saves the draft"}) {
			t.Errorf("help tags %q: VoiceOverItemHint = %q", tags, got)
		}
	}
	// "Speak instructions for using the item in the VoiceOver cursor" off:
	// the hint is the help tag alone, as "When an item has a help tag" has
	// it; nothing with Do Nothing or no help tag. VO+Shift+N and VO+Shift+H
	// don't change.
	for tags, want := range map[VoiceOverHelpTags][]string{
		"":                                 {"Saves the draft"},
		VoiceOverHelpTagsSpeakHelp:         {"Saves the draft"},
		VoiceOverHelpTagsSpeakNotification: {"this item has a help tag"},
		VoiceOverHelpTagsDoNothing:         nil,
	} {
		fe := button("title", false)
		if got := VoiceOverInstructionlessHint(fe, nil, tags); !reflect.DeepEqual(got, want) {
			t.Errorf("instructions off, help tags %q: VoiceOverInstructionlessHint = %q, want %q", tags, got, want)
		}
		if got := VoiceOverInstructionlessHint(button("aria-describedby", false), nil, tags); got != nil {
			t.Errorf("instructions off, help tags %q, no help tag: VoiceOverInstructionlessHint = %q, want none", tags, got)
		}
		if got := VoiceOverInstructionlessHint(fe, fe, tags); got != nil {
			t.Errorf("instructions off, help tags %q, focus stayed: VoiceOverInstructionlessHint = %q, want none", tags, got)
		}
		if got := VoiceOverItemHint(fe); !reflect.DeepEqual(got, []string{here, hint, "Saves the draft"}) {
			t.Errorf("instructions off, help tags %q: VoiceOverItemHint = %q", tags, got)
		}
		if got := VoiceOverHelpTag(fe); got != "Saves the draft" {
			t.Errorf("instructions off, help tags %q: VoiceOverHelpTag = %q", tags, got)
		}
	}
	if got := VoiceOverHint(&FocusedElement{Role: ptr("heading"), Name: ptr("Intro"), NodeID: 4, Description: ptr("About"),
		AXState: AXState{DescriptionFrom: "title"}}, nil, VoiceOverHelpTagsDoNothing); !reflect.DeepEqual(got, []string{"You are currently on a heading."}) {
		t.Errorf("help tag alone, do nothing: VoiceOverHint = %q, want where it is alone", got)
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
		{&FocusedElement{Role: ptr("switch"), Name: ptr("Wi-Fi"), AXState: AXState{Checked: ptr("false")}}, []string{"To select or deselect this checkbox, press Control-Option-Space."}},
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
		{&FocusedElement{Role: ptr("button"), Name: ptr("Menu"), AXState: AXState{HasPopup: ptr("menu")}}, []string{"To display a list of options, press Control-Option-Space."}},
		{&FocusedElement{Role: ptr("button"), Name: ptr("Share"), AXState: AXState{HasPopup: ptr("dialog")}}, []string{"To display a list of options, press Control-Option-Space."}},
		// A file input ("file upload button") is a button.
		{&FocusedElement{Role: ptr("button"), Name: ptr("Photo"), AXState: AXState{InputType: "file"}}, []string{"To click this button, press Control-Option-Space."}},
		{&FocusedElement{Role: ptr("combobox"), Name: ptr("City"), AXState: AXState{Autocomplete: ptr("list"), Editable: true}}, []string{"To enter text in this field, type."}},
		{&FocusedElement{Role: ptr("heading"), Name: ptr("Intro")}, nil},
		{&FocusedElement{Role: ptr("radio"), Name: ptr("Small")}, []string{"To select this option, press Control-Option-Space."}},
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
		// A toggle button (aria-pressed), ahead of a popup as its role word,
		// is a checkbox to VoiceOver (aria-at#925, Chrome 111).
		{&FocusedElement{Role: ptr("button"), Name: ptr("Bold"), AXState: AXState{Pressed: ptr("false")}}, []string{"To select or deselect this checkbox, press Control-Option-Space."}},
		{&FocusedElement{Role: ptr("button"), Name: ptr("Mode"), AXState: AXState{Pressed: ptr("true"), HasPopup: ptr("menu")}}, []string{"To select or deselect this checkbox, press Control-Option-Space."}},
		// A group the cursor is on, not interacting: its role in the hint.
		{&FocusedElement{Role: ptr("list"), Name: ptr("Fruit"), VoiceOverGroup: true}, []string{"To enter this list, press Control-Option-Shift-Down Arrow."}},
		{&FocusedElement{Role: ptr("navigation"), Name: ptr("Main"), VoiceOverGroup: true}, []string{"To enter this navigation, press Control-Option-Shift-Down Arrow."}},
		{&FocusedElement{Role: ptr("table"), Name: ptr("People"), VoiceOverGroup: true}, []string{"To enter this table, press Control-Option-Shift-Down Arrow."}},
		{&FocusedElement{Role: ptr("row"), Name: ptr("Ann"), VoiceOverGroup: true}, []string{"To enter this group, press Control-Option-Shift-Down Arrow."}},
		{&FocusedElement{Role: ptr("list"), Name: ptr("Fruit")}, nil},
		// A menu item, a menu item checkbox or radio, and a submenu (low
		// confidence) are chosen.
		{&FocusedElement{Role: ptr("menuitem"), Name: ptr("Open")}, []string{"To choose this menu item, press Control-Option-Space."}},
		{&FocusedElement{Role: ptr("menuitemcheckbox"), Name: ptr("Wrap"), AXState: AXState{Checked: ptr("true")}}, []string{"To choose this menu item, press Control-Option-Space."}},
		{&FocusedElement{Role: ptr("menuitemradio"), Name: ptr("Small"), AXState: AXState{Checked: ptr("false")}}, []string{"To choose this menu item, press Control-Option-Space."}},
		{&FocusedElement{Role: ptr("menuitem"), Name: ptr("Facts"), Context: []ContextItem{{Role: "menu"}}, AXState: AXState{HasPopup: ptr("menu")}}, []string{"To choose this menu item, press Control-Option-Space."}},
		// A disabled item is dimmed in place of its instructions; one with
		// none and a group keep theirs.
		{&FocusedElement{Role: ptr("button"), Name: ptr("Go"), AXState: AXState{Disabled: true}}, []string{"This item is dimmed."}},
		{&FocusedElement{Role: ptr("button"), Name: ptr("Bold"), AXState: AXState{Pressed: ptr("false"), Disabled: true}}, []string{"This item is dimmed."}},
		{&FocusedElement{Role: ptr("textbox"), Name: ptr("Email"), AXState: AXState{Disabled: true}}, []string{"This item is dimmed."}},
		{&FocusedElement{Role: ptr("menuitem"), Name: ptr("Open"), AXState: AXState{Disabled: true}}, []string{"This item is dimmed."}},
		{&FocusedElement{Role: ptr("heading"), Name: ptr("Intro"), AXState: AXState{Disabled: true}}, nil},
		{&FocusedElement{Role: ptr("list"), Name: ptr("Fruit"), VoiceOverGroup: true, AXState: AXState{Disabled: true}}, []string{"To enter this list, press Control-Option-Shift-Down Arrow."}},
	} {
		// Every hint here starts with where the item is
		// (TestVoiceOverHintLocation); the instructions follow it, then, the
		// item being directly in the web area, nothing on how to leave it:
		// VoiceOver with Chrome says none.
		got := VoiceOverHint(c.fe, nil, "")
		if len(got) == 0 || !strings.HasPrefix(got[0], "You are currently on ") {
			t.Errorf("%s %q: VoiceOverHint = %q, want where it is first", *c.fe.Role, *c.fe.Name, got)
			continue
		}
		if strings.Contains(got[0], ", inside of web content") {
			t.Errorf("%s %q: VoiceOverHint = %q, want no web area container", *c.fe.Role, *c.fe.Name, got)
		}
		if slices.ContainsFunc(got, func(s string) bool { return strings.HasPrefix(s, "To exit this web area") }) {
			t.Errorf("%s %q: VoiceOverHint = %q, want no way out of the web area", *c.fe.Role, *c.fe.Name, got)
		}
		if got = got[1:]; len(got) == 0 {
			got = nil
		}
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s %q: VoiceOverHint's instructions = %q, want %q", *c.fe.Role, *c.fe.Name, got, c.want)
		}
	}
}

// A landmark VoiceOver reads through (Grouping behavior Standard, the
// session's VoiceOverLandmark) has "You are currently in <a> <role>." alone
// for its hint, as VoiceOver (macOS 27.2.1) with Chrome said it on a
// navigation: no container, no instruction to enter it, no way out of the
// web area. Its access key and help tag still follow. A group that is no
// landmark, and a landmark not marked a group (the cursor interacting with
// it), keep theirs.
func TestVoiceOverLandmarkHint(t *testing.T) {
	inMain := []ContextItem{{Role: "main"}}
	for _, c := range []struct {
		fe   *FocusedElement
		want []string
	}{
		{&FocusedElement{Role: ptr("navigation"), Name: ptr("Primary"), VoiceOverGroup: true, VoiceOverLandmark: true, Context: inMain},
			[]string{"You are currently in a navigation."}},
		{&FocusedElement{Role: ptr("navigation"), Name: ptr(""), VoiceOverGroup: true, VoiceOverLandmark: true},
			[]string{"You are currently in a navigation."}},
		{&FocusedElement{Role: ptr("region"), Name: ptr("Filters"), VoiceOverGroup: true, VoiceOverLandmark: true},
			[]string{"You are currently in a region."}},
		{&FocusedElement{Role: ptr("complementary"), Name: ptr("Related"), VoiceOverGroup: true, VoiceOverLandmark: true, AXState: AXState{AccessKey: "r"}},
			[]string{"You are currently in a complementary.", "Access key available: R"}},
		// Not marked a landmark (another Grouping behavior): a group's hint.
		{&FocusedElement{Role: ptr("navigation"), Name: ptr("Primary"), VoiceOverGroup: true, Context: inMain},
			[]string{"You are currently on a navigation, inside of a main.", "To enter this navigation, press Control-Option-Shift-Down Arrow."}},
		// A landmark mark without the group's is ignored.
		{&FocusedElement{Role: ptr("navigation"), Name: ptr("Primary"), VoiceOverLandmark: true, Context: inMain},
			[]string{"You are currently on a navigation, inside of a main."}},
	} {
		if got := VoiceOverHint(c.fe, nil, ""); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s %q: VoiceOverHint = %q, want %q", *c.fe.Role, *c.fe.Name, got, c.want)
		}
	}
}

// A hint starts with where the item is: "You are currently on a <role>,
// inside of a <container>.", the role as VoiceOver speaks it, the container
// the nearest ancestor VoiceOver reads as a group with a role word, else the
// web area ("web content", with no article; a frame's too), each with "a"
// or "an". An item directly in the web area names no container ("You are
// currently on a link.") and its hint says nothing on how to leave the web
// area, as VoiceOver with Chrome has it. An item VoiceOver speaks no role
// for has none. NVDA reads the same elements as before.
func TestVoiceOverHintLocation(t *testing.T) {
	// An item directly in the web area has no container clause, as VoiceOver
	// with Chrome says it ("You are currently on a toggle button.").
	on := func(role, in string) string {
		if in == "web content" {
			return "You are currently on " + voiceOverArticle(role) + " " + role + "."
		}
		return "You are currently on " + voiceOverArticle(role) + " " + role + ", inside of " + voiceOverArticle(in) + " " + in + "."
	}
	// The articles, spelt out.
	for _, c := range []struct{ word, want string }{
		{"image", "an"}, {"outline", "an"}, {"edit text", "an"}, {"article", "an"}, {"alert dialog", "an"},
		{"button", "a"}, {"heading level 2", "a"}, {"url", "a"}, {"Q&A", "a"}, {"unit", "a"}, {"", "a"},
	} {
		if got := voiceOverArticle(c.word); got != c.want {
			t.Errorf("voiceOverArticle(%q) = %q, want %q", c.word, got, c.want)
		}
	}
	for _, c := range []struct {
		what string
		fe   *FocusedElement
		want []string
	}{
		{"image", &FocusedElement{Role: ptr("image"), Name: ptr("Logo")},
			[]string{"You are currently on an image."}},
		{"link in a list", &FocusedElement{Role: ptr("link"), Name: ptr("Home"), Context: []ContextItem{{Role: "list"}}},
			[]string{"You are currently on a link, inside of a list.", "To click this link, press Control-Option-Space."}},
		{"link in an article", &FocusedElement{Role: ptr("link"), Name: ptr("Home"), Context: []ContextItem{{Role: "article"}}},
			[]string{"You are currently on a link, inside of an article.", "To click this link, press Control-Option-Space."}},
		// A scoped <header> / <footer> is a group, the container a hint
		// names (Chromium's "section header" / "section footer").
		{"link in a section header", &FocusedElement{Role: ptr("link"), Name: ptr("Home"), Context: []ContextItem{{Role: "article"}, {Role: "sectionheader"}}},
			[]string{"You are currently on a link, inside of a section header.", "To click this link, press Control-Option-Space."}},
		{"button in a section footer", &FocusedElement{Role: ptr("button"), Name: ptr("Share"), Context: []ContextItem{{Role: "article"}, {Role: "sectionfooter"}}},
			[]string{"You are currently on a button, inside of a section footer.", "To click this button, press Control-Option-Space."}},
		{"section header itself", &FocusedElement{Role: ptr("sectionheader"), Name: ptr(""), Context: []ContextItem{{Role: "article"}}},
			[]string{"You are currently on a section header, inside of an article."}},
		{"toggle button", &FocusedElement{Role: ptr("button"), Name: ptr("Bold"), AXState: AXState{Pressed: ptr("true")}},
			[]string{"You are currently on a toggle button.", "To select or deselect this checkbox, press Control-Option-Space."}},
		{"dimmed button", &FocusedElement{Role: ptr("button"), Name: ptr("Go"), AXState: AXState{Disabled: true}},
			[]string{"You are currently on a button.", "This item is dimmed."}},
		// A multi-line text field is a "text entry area", a single-line one
		// "edit text"; both are typed into.
		{"textarea", &FocusedElement{Role: ptr("textbox"), Name: ptr("Message"), AXState: AXState{Multiline: true}},
			[]string{"You are currently on a text entry area.", "To enter text in this field, type."}},
		{"text field", &FocusedElement{Role: ptr("textbox"), Name: ptr("Subject")},
			[]string{"You are currently on an edit text.", "To enter text in this field, type."}},
		// A radio button's position follows its role.
		{"radio 1 of 3", &FocusedElement{Role: ptr("radio"), Name: ptr("Small"), PosInSet: ptr(1), SetSize: ptr(3), Context: []ContextItem{{Role: "radiogroup"}}},
			[]string{"You are currently on a radio button, 1 of 3, inside of a radio group.", "To select this option, press Control-Option-Space."}},
		{"radio 2 of 3 on the page", &FocusedElement{Role: ptr("radio"), Name: ptr("Medium"), PosInSet: ptr(2), SetSize: ptr(3)},
			[]string{"You are currently on a radio button, 2 of 3.", "To select this option, press Control-Option-Space."}},
		// No other role's (menu item: none recorded).
		{"menu item 2 of 3", &FocusedElement{Role: ptr("menuitem"), Name: ptr("Open"), PosInSet: ptr(2), SetSize: ptr(3), Context: []ContextItem{{Role: "menu"}}},
			[]string{"You are currently on a menu item, inside of a menu.", "To choose this menu item, press Control-Option-Space."}},
	} {
		if got := VoiceOverHint(c.fe, nil, ""); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: VoiceOverHint = %q, want %q", c.what, got, c.want)
		}
		if got := VoiceOverItemHint(c.fe); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: VoiceOverItemHint = %q, want %q", c.what, got, c.want)
		}
	}
	link := func(ctx ...ContextItem) *FocusedElement {
		return &FocusedElement{Role: ptr("link"), Name: ptr("Home"), NodeID: 4, Context: ctx}
	}
	for _, c := range []struct {
		what string
		fe   *FocusedElement
		want []string
	}{
		{"top-level link", link(), []string{on("link", "web content"), "To click this link, press Control-Option-Space."}},
		{"link in a list", link(ContextItem{Role: "navigation", Name: "Site"}, ContextItem{Role: "list"}, ContextItem{Role: "listitem"}),
			[]string{on("link", "list"), "To click this link, press Control-Option-Space."}},
		{"link in a navigation", link(ContextItem{Role: "main"}, ContextItem{Role: "navigation", Name: "Site"}, ContextItem{Role: "paragraph"}),
			[]string{on("link", "navigation"), "To click this link, press Control-Option-Space."}},
		// A row has no role word: its table is named.
		{"link in a cell", link(ContextItem{Role: "table"}, ContextItem{Role: "row"}, ContextItem{Role: "cell"}),
			[]string{on("link", "table"), "To click this link, press Control-Option-Space."}},
		{"link in a <dl>", link(ContextItem{ChromeRole: "DescriptionList"}, ContextItem{Role: "definition"}),
			[]string{on("link", "definition list"), "To click this link, press Control-Option-Space."}},
		{"link in a custom group", link(ContextItem{Role: "region", State: AXState{RoleDescription: ptr("Slide")}}),
			[]string{on("link", "slide"), "To click this link, press Control-Option-Space."}},
		// A figure with no name isn't one to VoiceOver: the container around
		// it is named. A named one, or one with a figcaption, is.
		{"link in an unnamed figure", link(ContextItem{Role: "main"}, ContextItem{Role: "figure"}),
			[]string{on("link", "main"), "To click this link, press Control-Option-Space."}},
		{"link in a named figure", link(ContextItem{Role: "main"}, ContextItem{Role: "figure", Name: "My cat"}),
			[]string{on("link", "figure"), "To click this link, press Control-Option-Space."}},
		{"link in a figure with a figcaption", link(ContextItem{Role: "main"}, ContextItem{Role: "figure", HasFigcaption: true}),
			[]string{on("link", "figure"), "To click this link, press Control-Option-Space."}},
		// A frame's document is a web area: the list around the frame isn't
		// named.
		{"link in a frame", link(ContextItem{Role: "list"}, ContextItem{Role: "iframe"}, ContextItem{Role: "frameDocument"}),
			[]string{on("link", "web content"), "To click this link, press Control-Option-Space."}},
		// A <summary> is a "summary" and its <details> a "group" (as
		// VoiceOver with Chrome says them); its instructions still name a
		// disclosure triangle.
		{"summary in a <details>", &FocusedElement{Role: ptr("button"), Name: ptr("More"), ChromeRole: "DisclosureTriangle", Context: []ContextItem{{Role: "group", State: AXState{DetailsElement: true}}}},
			[]string{on("summary", "group"), "To expand or collapse this disclosure triangle, press Control-Option-Space."}},
		// A menu item that opens a submenu is a "submenu" (voSubmenuWord),
		// still chosen as a menu item (low confidence).
		{"submenu item", &FocusedElement{Role: ptr("menuitem"), Name: ptr("Facts"), Context: []ContextItem{{Role: "menu"}}, AXState: AXState{HasPopup: ptr("menu"), Expanded: ptr(false)}},
			[]string{on("submenu", "menu"), "To choose this menu item, press Control-Option-Space."}},
		{"menu item", &FocusedElement{Role: ptr("menuitem"), Name: ptr("Open")}, []string{on("menu item", "web content"), "To choose this menu item, press Control-Option-Space."}},
		// Items with no instructions.
		{"footer", &FocusedElement{Role: ptr("contentinfo"), Name: ptr("")}, []string{on("content information", "web content")}},
		{"heading", &FocusedElement{Role: ptr("heading"), Name: ptr("Intro"), AXState: AXState{Level: ptr(2)}, Context: []ContextItem{{Role: "main"}}},
			[]string{on("heading level 2", "main")}},
		{"image", &FocusedElement{Role: ptr("image"), Name: ptr("Logo")}, []string{on("image", "web content")}},
		{"list item", &FocusedElement{Role: ptr("listitem"), Name: ptr("Tea"), Context: []ContextItem{{Role: "list"}}}, nil},
		// A group keeps its instructions after it, its container the group
		// around it.
		{"list group", &FocusedElement{Role: ptr("list"), Name: ptr("Fruit"), VoiceOverGroup: true, Context: []ContextItem{{Role: "complementary"}}},
			[]string{on("list", "complementary"), "To enter this list, press Control-Option-Shift-Down Arrow."}},
		// An iframe the VoiceOver cursor is on is a frame, a group.
		{"frame", &FocusedElement{Role: ptr("generic"), ChromeRole: "Iframe", Name: ptr("Checkout"), VoiceOverGroup: true, Context: []ContextItem{{Role: "main"}}},
			[]string{on("frame", "main"), "To enter this frame, press Control-Option-Shift-Down Arrow."}},
		// TetraLogical's words (voHeardWords): a blockquote is no group, so
		// its container is named; a named video is a "group", around its
		// controls too, an unnamed one isn't; a named status is a "status",
		// an unnamed one has no role to place; a titled abbr a "group".
		{"link in a blockquote", link(ContextItem{Role: "main"}, ContextItem{Role: "blockquote"}, ContextItem{Role: "paragraph"}),
			[]string{on("link", "main"), "To click this link, press Control-Option-Space."}},
		{"blockquote", &FocusedElement{Role: ptr("blockquote"), Name: ptr("")}, nil},
		{"named video", &FocusedElement{Role: ptr("generic"), ChromeRole: "Video", Name: ptr("Intro"), VoiceOverGroup: true, Context: []ContextItem{{Role: "main"}}},
			[]string{on("group", "main"), "To enter this group, press Control-Option-Shift-Down Arrow."}},
		{"button in a named video", &FocusedElement{Role: ptr("button"), Name: ptr("play"), Context: []ContextItem{{Role: "main"}, {ChromeRole: "Video", Name: "Intro"}}},
			[]string{on("button", "group"), "To click this button, press Control-Option-Space."}},
		{"button in an unnamed video", &FocusedElement{Role: ptr("button"), Name: ptr("play"), Context: []ContextItem{{Role: "main"}, {ChromeRole: "Video"}}},
			[]string{on("button", "main"), "To click this button, press Control-Option-Space."}},
		// An <audio> is a group around its controls, named "audio" or
		// unnamed "group"; an <embed> or <object> a "frame"; a named
		// <canvas> an "image".
		{"named audio", &FocusedElement{Role: ptr("generic"), ChromeRole: "Audio", Name: ptr("Podcast"), VoiceOverGroup: true, Context: []ContextItem{{Role: "main"}}},
			[]string{on("audio", "main"), "To enter this audio, press Control-Option-Shift-Down Arrow."}},
		{"button in a named audio", &FocusedElement{Role: ptr("button"), Name: ptr("play"), Context: []ContextItem{{Role: "main"}, {ChromeRole: "Audio", Name: "Podcast"}}},
			[]string{on("button", "audio"), "To click this button, press Control-Option-Space."}},
		{"button in an unnamed audio", &FocusedElement{Role: ptr("button"), Name: ptr("play"), Context: []ContextItem{{Role: "main"}, {ChromeRole: "Audio"}}},
			[]string{on("button", "group"), "To click this button, press Control-Option-Space."}},
		{"embed", &FocusedElement{Role: ptr("generic"), ChromeRole: "EmbeddedObject", Name: ptr("")}, []string{on("frame", "web content")}},
		{"object", &FocusedElement{Role: ptr("generic"), ChromeRole: "PluginObject", Name: ptr("Movie")}, []string{on("frame", "web content")}},
		{"named canvas", &FocusedElement{Role: ptr("generic"), ChromeRole: "Canvas", Name: ptr("Chart")}, []string{on("image", "web content")}},
		{"unnamed canvas", &FocusedElement{Role: ptr("generic"), ChromeRole: "Canvas", Name: ptr("")}, nil},
		{"named status", &FocusedElement{Role: ptr("status"), Name: ptr("Total"), Text: ptr("42")}, []string{on("status", "web content")}},
		{"unnamed status", &FocusedElement{Role: ptr("status"), Name: ptr(""), Text: ptr("42")}, nil},
		{"titled abbr", &FocusedElement{Role: ptr("generic"), ChromeRole: "Abbr", Name: ptr("World Health Organization"), Text: ptr("WHO")}, []string{on("group", "web content")}},
		{"focusable titled abbr", &FocusedElement{Role: ptr("generic"), ChromeRole: "Abbr", Name: ptr("WHO"), NameSources: []NameSource{{From: "contents", Value: "WHO"}}, Description: ptr("World Health Organization"), AXState: AXState{DescriptionFrom: "title"}, Text: ptr("WHO")}, []string{on("group", "web content")}},
		// A labelled optgroup says its label, "dimmed": no hint of its own,
		// and its options' container is the list box. One labelled
		// otherwise (<optgroup label>) is a group.
		{"labelled optgroup", &FocusedElement{Role: ptr("group"), Name: ptr("Fruit"), NameSources: []NameSource{{From: "aria-label", Value: "Fruit"}}, VoiceOverGroup: true, Context: []ContextItem{{Role: "listbox", Name: "Food"}}}, nil},
		{"link in a labelled optgroup", link(ContextItem{Role: "listbox", Name: "Food"}, ContextItem{Role: "group", Name: "Fruit", NameFrom: "aria-labelledby"}),
			[]string{on("link", "list box"), "To click this link, press Control-Option-Space."}},
		{"link in an optgroup labelled otherwise", link(ContextItem{Role: "listbox", Name: "Food"}, ContextItem{Role: "group", Name: "Veg", NameFrom: "attribute"}),
			[]string{on("link", "group"), "To click this link, press Control-Option-Space."}},
		// A <math> the cursor is on is "math", a group: VO-Shift-Down
		// interacts with its parts (preset/hints.go's group instructions); a
		// part with parts of its own is a group inside the math.
		{"math", &FocusedElement{ChromeRole: "MathMLMath", Name: ptr(""), VoiceOverGroup: true, VoiceOverMath: "x squared", Context: []ContextItem{{Role: "paragraph"}}},
			[]string{on("math", "web content"), "To enter this math, press Control-Option-Shift-Down Arrow."}},
		{"fraction in math", &FocusedElement{ChromeRole: "MathMLFraction", Name: ptr(""), VoiceOverGroup: true, Context: []ContextItem{{ChromeRole: "MathMLMath"}}},
			[]string{on("group", "math"), "To enter this group, press Control-Option-Shift-Down Arrow."}},
	} {
		if got := VoiceOverHint(c.fe, nil, ""); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: VoiceOverHint = %q, want %q", c.what, got, c.want)
		}
		if got := VoiceOverItemHint(c.fe); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: VoiceOverItemHint = %q, want %q", c.what, got, c.want)
		}
		// Instructions off: where it is is left out with them (low
		// confidence), each help tag setting alike.
		for _, tags := range VoiceOverHelpTagsSettings() {
			if got := VoiceOverInstructionlessHint(c.fe, nil, tags); got != nil {
				t.Errorf("%s, instructions off, help tags %q: VoiceOverInstructionlessHint = %q, want none", c.what, tags, got)
			}
		}
		before := AnnounceNVDA(nil, nil, c.fe, nil)
		if slices.ContainsFunc(before, func(s string) bool { return strings.HasPrefix(s, "You are currently") }) {
			t.Errorf("%s: AnnounceNVDA = %q, want no hint", c.what, before)
		}
	}
	// An active descendant is inside the focused element: a tree item in
	// its tree ("outline").
	tree := &FocusedElement{Role: ptr("tree"), Name: ptr("Files"), NodeID: 9, Context: []ContextItem{{Role: "main"}},
		ActiveDescendant: &ActiveDescendant{Role: ptr("treeitem"), Name: ptr("src"), NodeID: 2}}
	if got := VoiceOverItemHint(tree); len(got) != 1 || got[0] != on(voTreeItemWord, "outline") {
		t.Errorf("tree item: VoiceOverItemHint = %q", got)
	}
	if len(tree.Context) != 1 {
		t.Errorf("tree item's hint changed the focused element's context: %v", tree.Context)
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
	if got := VoiceOverHint(link, &FocusedElement{NodeID: 5}, ""); !reflect.DeepEqual(got, []string{"You are currently on a link.", "To click this link, press Control-Option-Space."}) {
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
	// Instructions off: the help tag, only on landing too.
	if got := VoiceOverInstructionlessHint(opt(2), opt(1), VoiceOverHelpTagsSpeakHelp); !reflect.DeepEqual(got, []string{"Red"}) {
		t.Errorf("instructions off, active descendant moved: VoiceOverInstructionlessHint = %q", got)
	}
	if got := VoiceOverInstructionlessHint(opt(2), opt(2), VoiceOverHelpTagsSpeakHelp); got != nil {
		t.Errorf("instructions off, active descendant stayed: VoiceOverInstructionlessHint = %q", got)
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
	if got := VoiceOverHint(radio(7), radio(6), ""); !reflect.DeepEqual(got, []string{"You are currently on a radio button.", "To select this option, press Control-Option-Space."}) {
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
		}, []string{"You are currently on a stepper.", "To begin interacting with this stepper, press Control-Option-Shift-Down Arrow."}},
		{func(id int) *FocusedElement {
			return &FocusedElement{Role: ptr("separator"), Name: ptr("Panes"), Value: ptr("50"), NodeID: id}
		}, []string{"You are currently on a splitter.", "To begin interacting with this splitter, press Control-Option-Shift-Down Arrow."}},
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
	want := []string{"You are currently on a list.", "To enter this list, press Control-Option-Shift-Down Arrow.", "Picked today"}
	if got := VoiceOverItemHint(list); !reflect.DeepEqual(got, want) {
		t.Errorf("group: VoiceOverItemHint = %q, want %q", got, want)
	}
}

// An item with an HTML accesskey (Chromium's AXAccessKey) has "Access key
// available: <key>" in its hint, after its instructions and before its help
// tag, the key upper-cased as in Apple's example. Focus speech, VoiceOver's
// item wording and NVDA (focus, browse mode, the Elements List) don't say
// it.
func TestVoiceOverHintAccessKey(t *testing.T) {
	// <a href=x accesskey=s>Home</a>
	link := func(key string) *FocusedElement {
		return &FocusedElement{Role: ptr("link"), Name: ptr("Home"), NodeID: 4, AXState: AXState{AccessKey: key}}
	}
	want := []string{"You are currently on a link.", "To click this link, press Control-Option-Space.", "Access key available: S"}
	if got := VoiceOverHint(link("s"), nil, ""); !reflect.DeepEqual(got, want) {
		t.Errorf("VoiceOverHint = %q, want %q", got, want)
	}
	if got := VoiceOverItemHint(link("s")); !reflect.DeepEqual(got, want) {
		t.Errorf("VoiceOverItemHint = %q, want %q", got, want)
	}
	if got := VoiceOverHint(link("s"), link("s"), ""); got != nil {
		t.Errorf("focus stayed: VoiceOverHint = %q, want none", got)
	}
	// Before the help tag.
	titled := link("s")
	titled.Description, titled.DescriptionFrom = ptr("Go home"), "title"
	if got := VoiceOverItemHint(titled); !reflect.DeepEqual(got, append(slices.Clone(want), "Go home")) {
		t.Errorf("with a help tag: VoiceOverItemHint = %q", got)
	}
	// Instructions off: the access key goes with them (low confidence), the
	// help tag stays as "When an item has a help tag" has it.
	for tags, want := range map[VoiceOverHelpTags][]string{
		VoiceOverHelpTagsSpeakHelp:         {"Go home"},
		VoiceOverHelpTagsSpeakNotification: {VoiceOverHelpTagNotification},
		VoiceOverHelpTagsDoNothing:         nil,
	} {
		if got := VoiceOverInstructionlessHint(titled, nil, tags); !reflect.DeepEqual(got, want) {
			t.Errorf("instructions off, help tags %q: VoiceOverInstructionlessHint = %q, want %q", tags, got, want)
		}
		if got := VoiceOverInstructionlessHint(link("s"), nil, tags); got != nil {
			t.Errorf("instructions off, help tags %q, no help tag: VoiceOverInstructionlessHint = %q, want none", tags, got)
		}
	}
	// An item with no instructions still has it.
	heading := &FocusedElement{Role: ptr("heading"), Name: ptr("Intro"), AXState: AXState{Level: ptr(2), AccessKey: "1"}}
	if got := VoiceOverItemHint(heading); !reflect.DeepEqual(got, []string{"You are currently on a heading level 2.", "Access key available: 1"}) {
		t.Errorf("heading: VoiceOverItemHint = %q", got)
	}
	submenu := &FocusedElement{Role: ptr("menuitem"), Name: ptr("Facts"), Context: []ContextItem{{Role: "menu"}}, AXState: AXState{HasPopup: ptr("menu"), AccessKey: "f"}}
	if got := VoiceOverItemHint(submenu); !reflect.DeepEqual(got, []string{"You are currently on a submenu, inside of a menu.", "To choose this menu item, press Control-Option-Space.", "Access key available: F"}) {
		t.Errorf("submenu item: VoiceOverItemHint = %q", got)
	}
	// An active descendant's.
	lb := &FocusedElement{Role: ptr("listbox"), Name: ptr("Fruit"), NodeID: 9,
		ActiveDescendant: &ActiveDescendant{Role: ptr("option"), Name: ptr("Apple"), NodeID: 2, AXState: AXState{AccessKey: "a"}}}
	if got := VoiceOverItemHint(lb); !reflect.DeepEqual(got, []string{"Access key available: A"}) {
		t.Errorf("active descendant: VoiceOverItemHint = %q", got)
	}
	// Nothing else speaks it.
	if got, before := Announce(link("s"), nil, ""), Announce(link(""), nil, ""); !reflect.DeepEqual(got, before) {
		t.Errorf("Announce = %q, want %q", got, before)
	}
	if got, before := AnnounceNVDA(nil, nil, link("s"), nil), AnnounceNVDA(nil, nil, link(""), nil); !reflect.DeepEqual(got, before) {
		t.Errorf("AnnounceNVDA = %q, want %q (unchanged)", got, before)
	}
	field := func(key string) BrowseField {
		return BrowseField{Role: "link", Name: "Home", AXState: AXState{AccessKey: key}}
	}
	if got, before := NVDABrowseEnter(nil, nil, field("s"), BrowseCaret), NVDABrowseEnter(nil, nil, field(""), BrowseCaret); !reflect.DeepEqual(got, before) {
		t.Errorf("NVDABrowseEnter = %q, want %q (unchanged)", got, before)
	}
	if got, before := NVDAElementsListLabel(nil, nil, "link", field("s"), "Home"), NVDAElementsListLabel(nil, nil, "link", field(""), "Home"); got != before {
		t.Errorf("NVDAElementsListLabel = %q, want %q (unchanged)", got, before)
	}
	if got, before := VoiceOverItem(DefaultLanguage, field("s")), VoiceOverItem(DefaultLanguage, field("")); got != before {
		t.Errorf("VoiceOverItem = %q, want %q", got, before)
	}
}

// A tab with aria-actions (Chromium's custom actions on macOS): its hint
// has "Actions available" where the access key goes, after it, before the
// help tag, as "When an item has custom actions" has it; NVDA's speech and
// VoiceOver's own speech don't change.
func TestVoiceOverHintCustomActions(t *testing.T) {
	// <div role="tab" aria-actions="close1">Inbox</div>, its close button
	// <button id="close1" aria-label="Close">.
	tab := func(actions ...AXAction) *FocusedElement {
		return &FocusedElement{Role: ptr("tab"), Name: ptr("Inbox"), NodeID: 4, Context: []ContextItem{{Role: "tablist"}},
			AXState: AXState{Selected: ptr(true), Actions: actions}}
	}
	closeAct := AXAction{Name: "Close", NodeID: 7}
	base := []string{"You are currently on a tab, inside of a tab group.", "To select this tab, press Control-Option-Space."}
	with := func(extra ...string) []string { return append(slices.Clone(base), extra...) }
	if got := VoiceOverHint(tab(closeAct), nil, ""); !reflect.DeepEqual(got, with(VoiceOverActionsAvailable)) {
		t.Errorf("default: VoiceOverHint = %q", got)
	}
	if VoiceOverActionsAvailable != "Actions available" {
		t.Errorf("VoiceOverActionsAvailable = %q", VoiceOverActionsAvailable)
	}
	for actions, want := range map[VoiceOverCustomActions][]string{
		"":                                 with(VoiceOverActionsAvailable),
		VoiceOverCustomActionsSpeakActions: with(VoiceOverActionsAvailable),
		VoiceOverCustomActionsPlaySound:    with("(sound: actions available)"),
		VoiceOverCustomActionsDoNothing:    base,
	} {
		if got := VoiceOverHintWith(tab(closeAct), nil, "", actions, true); !reflect.DeepEqual(got, want) {
			t.Errorf("custom actions %q: VoiceOverHintWith = %q, want %q", actions, got, want)
		}
		// Two targets: still one item.
		if got := VoiceOverHintWith(tab(closeAct, AXAction{Name: "Pin", NodeID: 8}), nil, "", actions, true); !reflect.DeepEqual(got, want) {
			t.Errorf("custom actions %q, two targets: VoiceOverHintWith = %q, want %q", actions, got, want)
		}
		// None: no item.
		if got := VoiceOverHintWith(tab(), nil, "", actions, true); !reflect.DeepEqual(got, base) {
			t.Errorf("custom actions %q, no actions: VoiceOverHintWith = %q, want %q", actions, got, base)
		}
	}
	// After the access key, before the help tag.
	both := tab(closeAct)
	both.AccessKey = "i"
	both.Description, both.DescriptionFrom = ptr("Your mail"), "title"
	if got := VoiceOverHint(both, nil, ""); !reflect.DeepEqual(got, with("Access key available: I", VoiceOverActionsAvailable, "Your mail")) {
		t.Errorf("with an access key and a help tag: VoiceOverHint = %q", got)
	}
	// Instructions off: it stays, as its own setting has it, with the help
	// tag (low confidence).
	if got := VoiceOverHintWith(both, nil, VoiceOverHelpTagsDoNothing, "", false); !reflect.DeepEqual(got, []string{VoiceOverActionsAvailable}) {
		t.Errorf("instructions off: VoiceOverHintWith = %q", got)
	}
	if got := VoiceOverHintWith(both, nil, "", VoiceOverCustomActionsDoNothing, false); !reflect.DeepEqual(got, []string{"Your mail"}) {
		t.Errorf("instructions off, do nothing: VoiceOverHintWith = %q", got)
	}
	if got := VoiceOverInstructionlessHint(both, nil, ""); !reflect.DeepEqual(got, []string{VoiceOverActionsAvailable, "Your mail"}) {
		t.Errorf("VoiceOverInstructionlessHint = %q", got)
	}
	// VO+Shift+N reads it whatever the setting.
	if got := VoiceOverItemHint(tab(closeAct)); !reflect.DeepEqual(got, with(VoiceOverActionsAvailable)) {
		t.Errorf("VoiceOverItemHint = %q", got)
	}
	// Focus stayed: no hint.
	if got := VoiceOverHint(tab(closeAct), tab(closeAct), ""); got != nil {
		t.Errorf("focus stayed: VoiceOverHint = %q, want none", got)
	}
	// An active descendant's own.
	lb := &FocusedElement{Role: ptr("listbox"), Name: ptr("Mail"), NodeID: 9,
		ActiveDescendant: &ActiveDescendant{Role: ptr("option"), Name: ptr("Hello"), NodeID: 2, AXState: AXState{Actions: []AXAction{{Name: "Delete", NodeID: 3}}}}}
	if got := VoiceOverItemHint(lb); !reflect.DeepEqual(got, []string{VoiceOverActionsAvailable}) {
		t.Errorf("active descendant: VoiceOverItemHint = %q", got)
	}
	// Nothing else speaks it.
	if got, before := Announce(tab(closeAct), nil, ""), Announce(tab(), nil, ""); !reflect.DeepEqual(got, before) {
		t.Errorf("Announce = %q, want %q", got, before)
	}
	if got, before := AnnounceNVDA(nil, nil, tab(closeAct), nil), AnnounceNVDA(nil, nil, tab(), nil); !reflect.DeepEqual(got, before) {
		t.Errorf("AnnounceNVDA = %q, want %q (unchanged)", got, before)
	}
	// The setting's values, in VoiceOver Utility's order.
	if got := VoiceOverCustomActionsSettings(); !reflect.DeepEqual(got, []VoiceOverCustomActions{"do nothing", "speak actions", "play sound"}) {
		t.Errorf("VoiceOverCustomActionsSettings = %q", got)
	}
}

// "When an item has more content": Speak Custom Content (the default) says
// an aria-describedby / aria-description description with the item, Play
// Sound plays "(sound: more content)" in its place, Do Nothing leaves it
// out, for focus speech, the VoiceOver cursor and a Custom order alike.
// VO+Command+Slash reads it whatever the setting; a help tag (a title, a
// fieldset's description) and NVDA are unchanged.
func TestVoiceOverMoreContent(t *testing.T) {
	button := func(from string, fieldset bool) *FocusedElement {
		return &FocusedElement{Role: ptr("button"), Name: ptr("Save"), NodeID: 3, Description: ptr("Saves a draft"),
			AXState: AXState{DescriptionFrom: from, Fieldset: fieldset}}
	}
	if VoiceOverMoreContentSound != "(sound: more content)" {
		t.Errorf("VoiceOverMoreContentSound = %q", VoiceOverMoreContentSound)
	}
	custom := map[string]VoiceOverControlSetting{VoiceOverControlButton: {Verbosity: VoiceOverControlCustom,
		Order: []VoiceOverSpeechPart{VoiceOverPartType, VoiceOverPartName}}}
	for more, said := range map[VoiceOverMoreContent][]string{
		"":                                     {"Saves a draft"},
		VoiceOverMoreContentSpeakCustomContent: {"Saves a draft"},
		VoiceOverMoreContentPlaySound:          {"(sound: more content)"},
		VoiceOverMoreContentDoNothing:          nil,
	} {
		for _, from := range []string{"aria-describedby", "aria-description", ""} {
			fe := button(from, false)
			want := append([]string{"Save", "button"}, said...)
			if got := AnnounceWith(fe, nil, "", VoiceOverOptions{MoreContent: more}); !reflect.DeepEqual(got, want) {
				t.Errorf("%q, %q: AnnounceWith = %q, want %q", more, from, got, want)
			}
			if got := AnnounceWith(fe, nil, "", VoiceOverOptions{MoreContent: more, Cursor: true}); !reflect.DeepEqual(got, want) {
				t.Errorf("%q, %q: AnnounceWith at the cursor = %q, want %q", more, from, got, want)
			}
			want = append([]string{"button", "Save"}, said...)
			if got := AnnounceWith(fe, nil, "", VoiceOverOptions{MoreContent: more, Controls: custom}); !reflect.DeepEqual(got, want) {
				t.Errorf("%q, %q: AnnounceWith with a Custom order = %q, want %q", more, from, got, want)
			}
			if got := VoiceOverCustomContent(fe); got != "Saves a draft" {
				t.Errorf("%q, %q: VoiceOverCustomContent = %q", more, from, got)
			}
			// NVDA's half of the merged list doesn't change.
			var nvda, nvdaDefault []string
			for _, it := range AnnounceAllSinceWith(fe, nil, nil, "", VoiceOverOptions{MoreContent: more}, nil, nil) {
				if it.NVDA {
					nvda = append(nvda, it.Text)
				}
			}
			for _, it := range AnnounceAllSinceWith(fe, nil, nil, "", VoiceOverOptions{}, nil, nil) {
				if it.NVDA {
					nvdaDefault = append(nvdaDefault, it.Text)
				}
			}
			if !reflect.DeepEqual(nvda, nvdaDefault) || !slices.Contains(nvda, "Saves a draft") {
				t.Errorf("%q, %q: NVDA's items = %q, want %q with the description", more, from, nvda, nvdaDefault)
			}
		}
		// A help tag is the hint's, whatever the setting.
		for _, fe := range []*FocusedElement{button("title", false), button("aria-describedby", true)} {
			if got := AnnounceWith(fe, nil, "", VoiceOverOptions{MoreContent: more}); !reflect.DeepEqual(got, []string{"Save", "button"}) {
				t.Errorf("%q, help tag %q: AnnounceWith = %q", more, fe.DescriptionFrom, got)
			}
			if got := VoiceOverHelpTag(fe); got != "Saves a draft" {
				t.Errorf("%q, help tag %q: VoiceOverHelpTag = %q", more, fe.DescriptionFrom, got)
			}
		}
		// No description: nothing, not even the sound.
		plain := &FocusedElement{Role: ptr("button"), Name: ptr("Save"), NodeID: 3}
		if got := AnnounceWith(plain, nil, "", VoiceOverOptions{MoreContent: more}); !reflect.DeepEqual(got, []string{"Save", "button"}) {
			t.Errorf("%q, no description: AnnounceWith = %q", more, got)
		}
	}
	if got := VoiceOverMoreContentSettings(); !reflect.DeepEqual(got, []VoiceOverMoreContent{"do nothing", "speak custom content", "play sound"}) {
		t.Errorf("VoiceOverMoreContentSettings = %q", got)
	}
	for _, v := range VoiceOverMoreContentSettings() {
		if errs := validateVoiceOverHints(Preset{VoiceOverMoreContent: v}); errs != nil {
			t.Errorf("%q: validateVoiceOverHints = %v", v, errs)
		}
	}
	if errs := validateVoiceOverHints(Preset{VoiceOverMoreContent: "speak help"}); len(errs) != 1 {
		t.Errorf(`"speak help": validateVoiceOverHints = %v, want one error`, errs)
	}
}

// An item of Chrome's window outside the web area (VoiceOver's cursor out of
// the page with VO-Shift-Up Arrow) has the same location sentence, inside
// of the window by its title or of the group it is in, its instructions,
// and no way out of the web area; the web area itself has the way back in.
func TestVoiceOverWindowHint(t *testing.T) {
	sel := true
	for _, c := range []struct {
		fe        *FocusedElement
		container string
		named     bool
		want      []string
	}{
		{&FocusedElement{Role: ptr("RootWebArea"), Name: ptr("Shop")}, "Shop", true,
			[]string{"You are currently on web content, inside of Shop.", "To enter the web area, press Control-Option-Shift-Down Arrow."}},
		{&FocusedElement{Role: ptr("toolbar"), Name: ptr(""), VoiceOverGroup: true}, "Shop", true,
			[]string{"You are currently on a toolbar, inside of Shop.", "To enter this toolbar, press Control-Option-Shift-Down Arrow."}},
		{&FocusedElement{Role: ptr("tablist"), Name: ptr(""), VoiceOverGroup: true}, "Shop", true,
			[]string{"You are currently on a tab group, inside of Shop.", "To enter this tab group, press Control-Option-Shift-Down Arrow."}},
		{&FocusedElement{Role: ptr("tab"), Name: ptr("Shop"), AXState: AXState{Selected: &sel}}, "tab group", false,
			[]string{"You are currently on a tab, inside of a tab group.", "To select this tab, press Control-Option-Space."}},
		{&FocusedElement{Role: ptr("button"), Name: ptr("Back"), AXState: AXState{Disabled: true}}, "toolbar", false,
			[]string{"You are currently on a button, inside of a toolbar.", "This item is dimmed."}},
		{&FocusedElement{Role: ptr("button"), Name: ptr("Chrome"), AXState: AXState{HasPopup: ptr("menu")}}, "toolbar", false,
			[]string{"You are currently on a button, inside of a toolbar.", "To display a list of options, press Control-Option-Space."}},
	} {
		if got := VoiceOverWindowHint(c.fe, c.container, c.named, "", true); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s %q: VoiceOverWindowHint = %q, want %q", *c.fe.Role, *c.fe.Name, got, c.want)
		}
		if got := VoiceOverWindowHint(c.fe, c.container, c.named, "", false); got != nil {
			t.Errorf("%s %q, instructions off: VoiceOverWindowHint = %q, want none", *c.fe.Role, *c.fe.Name, got)
		}
	}
	if got := VoiceOverWindowHint(nil, "Shop", true, "", true); got != nil {
		t.Errorf("no item: VoiceOverWindowHint = %q, want none", got)
	}
}
