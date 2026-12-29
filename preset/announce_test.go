package preset

import (
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func radioAsc() *FocusedElement {
	return &FocusedElement{
		Role: ptr("radio"), Name: ptr("Ascending"), NodeID: 7,
		Context:  []ContextItem{{Role: "main"}, {Role: "form", Name: "Prefs"}, {Role: "group", Name: "Sort by"}},
		AXState:  AXState{Checked: ptr("true")},
		PosInSet: ptr(1), SetSize: ptr(2), NVDAPosInSet: 1, NVDASetSize: 2,
	}
}

func TestAnnounceFull(t *testing.T) {
	got := Announce(radioAsc(), nil, "")
	want := []string{"Ascending", "selected", "radio button", "1 of 2", "Sort by", "group", "Prefs", "form"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Announce =\n%q\nwant\n%q", got, want)
	}
	// aria-keyshortcuts (AXKeyShortcutsValue), as written, last: after the
	// position and the description; the entered context's isn't said.
	fe := radioAsc()
	fe.Context[2].State.KeyShortcuts = ptr("Alt+S")
	fe.KeyShortcuts, fe.Description = ptr("Control+A"), ptr("Sorts up")
	got = Announce(fe, nil, "")
	want = []string{"Ascending", "selected", "radio button", "1 of 2", "Sorts up", "Control+A", "Sort by", "group", "Prefs", "form"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Announce with shortcuts =\n%q\nwant\n%q", got, want)
	}
	// An active descendant's too.
	box := &FocusedElement{Role: ptr("listbox"), Name: ptr("Fruit"), NodeID: 9,
		ActiveDescendant: &ActiveDescendant{Role: ptr("option"), Name: ptr("Apple"), NodeID: 10, AXState: AXState{KeyShortcuts: ptr("Alt+A")}}}
	got = Announce(box, nil, "")
	want = []string{"Apple", "Alt+A"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Announce active descendant =\n%q\nwant\n%q", got, want)
	}
	// An unnamed, empty text field: its role word, then "blank".
	got = Announce(&FocusedElement{Role: ptr("textbox"), NodeID: 11}, nil, "")
	want = []string{"edit text", "blank"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Announce unnamed empty textbox =\n%q\nwant\n%q", got, want)
	}
	// A textarea with text: name, value, then "text entry area" (real
	// VoiceOver with Chrome: "Message Hello, your scheduled export is ready.
	// text entry area").
	got = Announce(&FocusedElement{Role: ptr("textbox"), Name: ptr("Message"), Value: ptr("Hello, your scheduled export is ready."), NodeID: 12, AXState: AXState{Multiline: true, Editable: true}}, nil, "")
	want = []string{"Message", "Hello, your scheduled export is ready.", "text entry area"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Announce textarea =\n%q\nwant\n%q", got, want)
	}
	// The VoiceOver cursor on it says the same.
	got = AnnounceWith(&FocusedElement{Role: ptr("textbox"), Name: ptr("Message"), Value: ptr("Hello"), NodeID: 12, AXState: AXState{Multiline: true, Editable: true}}, nil, "", VoiceOverOptions{Cursor: true})
	want = []string{"Message", "Hello", "text entry area"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Announce textarea, VoiceOver cursor =\n%q\nwant\n%q", got, want)
	}
	// Per-control settings that aren't Custom, or another control's Custom,
	// keep the default order; Medium keeps a radio button's state.
	o := VoiceOverOptions{Controls: map[string]VoiceOverControlSetting{
		VoiceOverControlRadioButton: {Verbosity: VoiceOverControlMedium},
		VoiceOverControlCheckbox:    {Verbosity: VoiceOverControlCustom, Order: []VoiceOverSpeechPart{VoiceOverPartType}},
	}}
	got = AnnounceWith(radioAsc(), nil, "", o)
	want = []string{"Ascending", "selected", "radio button", "1 of 2", "Sort by", "group", "Prefs", "form"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("AnnounceWith other controls' settings =\n%q\nwant\n%q", got, want)
	}
	// At Low (AppleVis) a radio button leaves out its selection state.
	o.Controls[VoiceOverControlRadioButton] = VoiceOverControlSetting{Verbosity: VoiceOverControlLow}
	got = AnnounceWith(radioAsc(), nil, "", o)
	want = []string{"Ascending", "radio button", "1 of 2", "Sort by", "group", "Prefs", "form"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("AnnounceWith radio button at Low =\n%q\nwant\n%q", got, want)
	}
}

// A link keyboard focus reaches says its state words, "link", then its name,
// as real VoiceOver with Chrome and Safari does; the VoiceOver cursor
// reaching it says its name first; a Custom order for links wins over both.
// Other roles keep their name first.
func TestAnnounceVoiceOverLinkOrder(t *testing.T) {
	link := func(st AXState) *FocusedElement {
		return &FocusedElement{Role: ptr("link"), Name: ptr("Dashboards"), NodeID: 3, AXState: st}
	}
	cursor := VoiceOverOptions{Cursor: true}
	nameFirst := VoiceOverOptions{Controls: map[string]VoiceOverControlSetting{
		VoiceOverControlLink: {Verbosity: VoiceOverControlCustom, Order: []VoiceOverSpeechPart{VoiceOverPartName, VoiceOverPartStatus, VoiceOverPartType}}}}
	for _, c := range []struct {
		desc string
		fe   *FocusedElement
		o    VoiceOverOptions
		want []string
	}{
		{"focus", link(AXState{}), VoiceOverOptions{}, []string{"link", "Dashboards"}},
		{"focus, current page", link(AXState{Current: ptr("page")}), VoiceOverOptions{}, []string{"current page", "link", "Dashboards"}},
		{"focus, visited", link(AXState{Visited: true}), VoiceOverOptions{}, []string{"visited", "link", "Dashboards"}},
		{"cursor", link(AXState{}), cursor, []string{"Dashboards", "link"}},
		{"cursor, current page", link(AXState{Current: ptr("page")}), cursor, []string{"Dashboards", "current page", "link"}},
		{"focus, Custom order", link(AXState{Current: ptr("page")}), nameFirst, []string{"Dashboards", "current page", "link"}},
		{"focus, a button", &FocusedElement{Role: ptr("button"), Name: ptr("Save"), NodeID: 4}, VoiceOverOptions{}, []string{"Save", "button"}},
	} {
		if got := AnnounceWith(c.fe, nil, "", c.o); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: AnnounceWith = %q, want %q", c.desc, got, c.want)
		}
	}
}

// A heading says its role words first only when HeadingRoleFirst is set
// (voSayLast's "Last heading"); a Custom order still wins.
func TestAnnounceVoiceOverHeadingRoleFirst(t *testing.T) {
	heading := &FocusedElement{Role: ptr("heading"), Name: ptr("Welcome"), NodeID: 5, AXState: AXState{Level: ptr(1)}}
	link := &FocusedElement{Role: ptr("link"), Name: ptr("Dashboards"), NodeID: 3}
	custom := VoiceOverOptions{Cursor: true, HeadingRoleFirst: true, Controls: map[string]VoiceOverControlSetting{
		VoiceOverControlLink: {Verbosity: VoiceOverControlCustom, Order: []VoiceOverSpeechPart{VoiceOverPartType, VoiceOverPartName}}}}
	for _, c := range []struct {
		desc string
		fe   *FocusedElement
		o    VoiceOverOptions
		want []string
	}{
		{"role first", heading, VoiceOverOptions{Cursor: true, HeadingRoleFirst: true}, []string{"heading level 1", "Welcome"}},
		{"name first", heading, VoiceOverOptions{Cursor: true}, []string{"Welcome", "heading level 1"}},
		{"Custom order wins", link, custom, []string{"link", "Dashboards"}},
	} {
		if got := AnnounceWith(c.fe, nil, "", c.o); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: AnnounceWith = %q, want %q", c.desc, got, c.want)
		}
	}
}

// A control set to Custom in VoiceOver's "Additional options" says its parts
// in its order, that control alone; the containers around it, its key shortcuts
// after it and NVDA's speech are unchanged.
func TestAnnounceCustomOrder(t *testing.T) {
	custom := func(control string, parts ...VoiceOverSpeechPart) VoiceOverOptions {
		return VoiceOverOptions{Controls: map[string]VoiceOverControlSetting{
			control: {Verbosity: VoiceOverControlCustom, Order: parts}}}
	}
	statusFirst := custom(VoiceOverControlCheckbox, VoiceOverPartStatus, VoiceOverPartName, VoiceOverPartType, VoiceOverPartContent)
	agree := func() *FocusedElement {
		return &FocusedElement{Role: ptr("checkbox"), Name: ptr("Agree"), NodeID: 1, AXState: AXState{Checked: ptr("true")}}
	}
	pricing := func() *FocusedElement {
		return &FocusedElement{Role: ptr("heading"), Name: ptr("Pricing"), NodeID: 11, AXState: AXState{Level: ptr(2)}}
	}
	for _, c := range []struct {
		name string
		fe   *FocusedElement
		o    VoiceOverOptions
		want []string
	}{
		{"default", agree(), VoiceOverOptions{}, []string{"Agree", "checked", "checkbox"}},
		{"status first", agree(), statusFirst, []string{"checked", "Agree", "checkbox"}},
		{"status first, en-GB", agree(), statusFirst, []string{"ticked", "Agree", "tick box"}},
		// Type off: name and status, no role word (AppleVis: "Allow VoiceOver
		// to be controlled with AppleScript, checked").
		{"status, name: no type", agree(), custom(VoiceOverControlCheckbox, VoiceOverPartStatus, VoiceOverPartName), []string{"checked", "Agree"}},
		{"name, status: no type", agree(), custom(VoiceOverControlCheckbox, VoiceOverPartName, VoiceOverPartStatus), []string{"Agree", "checked"}},
		// The old names are aliases: role for type, value for content.
		{"aliases", agree(), custom(VoiceOverControlCheckbox, VoiceOverPartRole, VoiceOverPartName, VoiceOverPartValue, VoiceOverPartStatus), []string{"checkbox", "Agree", "checked"}},
		{"another control", radioAsc(), statusFirst, []string{"Ascending", "selected", "radio button", "1 of 2", "Sort by", "group", "Prefs", "form"}},
		// The position isn't a part: always said, after the ordered parts.
		{"radio, type first", radioAsc(), custom(VoiceOverControlRadioButton, VoiceOverPartType, VoiceOverPartName, VoiceOverPartStatus),
			[]string{"radio button", "Ascending", "selected", "1 of 2", "Sort by", "group", "Prefs", "form"}},
		// A part not listed isn't said; the description and key shortcuts
		// aren't parts and stay last.
		{"left out", &FocusedElement{Role: ptr("checkbox"), Name: ptr("Agree"), NodeID: 1, Description: ptr("Terms"),
			AXState: AXState{Checked: ptr("false"), Required: true, KeyShortcuts: ptr("Alt+A")}},
			custom(VoiceOverControlCheckbox, VoiceOverPartType, VoiceOverPartName),
			[]string{"checkbox", "Agree", "Terms", "Alt+A"}},
		// "clickable" is Status: Type off keeps it, Status off drops it.
		{"clickable, no type", &FocusedElement{Role: ptr("link"), Name: ptr("Home"), NodeID: 8, VoiceOverClickable: true},
			custom(VoiceOverControlLink, VoiceOverPartName, VoiceOverPartStatus),
			[]string{"Home", "clickable"}},
		{"clickable, no status", &FocusedElement{Role: ptr("link"), Name: ptr("Home"), NodeID: 8, VoiceOverClickable: true},
			custom(VoiceOverControlLink, VoiceOverPartType, VoiceOverPartName),
			[]string{"link", "Home"}},
		// Text (a <div onclick> said without a role word): its parts are
		// name and status. Custom isn't Low, so it keeps "clickable", even
		// with the default speech verbosity at Low.
		{"text, status first", &FocusedElement{Role: ptr("generic"), Name: ptr("Open settings"), NodeID: 9, VoiceOverClickable: true},
			VoiceOverOptions{SpeechVerbosity: VoiceOverSpeechVerbosityLow, Controls: map[string]VoiceOverControlSetting{
				VoiceOverControlText: {Verbosity: VoiceOverControlCustom, Order: []VoiceOverSpeechPart{VoiceOverPartStatus, VoiceOverPartName}}}},
			[]string{"clickable", "Open settings"}},
		{"text, no status", &FocusedElement{Role: ptr("generic"), Name: ptr("Open settings"), NodeID: 9, VoiceOverClickable: true},
			custom(VoiceOverControlText, VoiceOverPartName),
			[]string{"Open settings"}},
		// Content applies only to links, text fields and text areas: a
		// <select>'s value stays before its name, as by default, and Content
		// is ignored.
		{"select", &FocusedElement{Role: ptr("combobox"), Name: ptr("Size"), Value: ptr("Medium"), NodeID: 2,
			AXState: AXState{SelectElement: true, Expanded: ptr(false)}},
			custom(VoiceOverControlPopUpButton, VoiceOverPartType, VoiceOverPartName, VoiceOverPartStatus, VoiceOverPartContent),
			[]string{"button", "Medium", "Size", "menu pop-up", "collapsed"}},
		{"select, no name", &FocusedElement{Role: ptr("combobox"), Name: ptr("Size"), Value: ptr("Medium"), NodeID: 2,
			AXState: AXState{SelectElement: true, Expanded: ptr(false)}},
			custom(VoiceOverControlPopUpButton, VoiceOverPartStatus, VoiceOverPartType),
			[]string{"Medium", "menu pop-up", "collapsed", "button"}},
		// Status holds "required" and "invalid data" only where Chrome lists
		// AXRequired / AXInvalid: a <select> is a control without AXRequired,
		// a link has neither.
		{"select, required and invalid", &FocusedElement{Role: ptr("combobox"), Name: ptr("Size"), Value: ptr("Medium"), NodeID: 2,
			AXState: AXState{SelectElement: true, Expanded: ptr(false), Required: true, Invalid: ptr("true")}},
			custom(VoiceOverControlPopUpButton, VoiceOverPartStatus, VoiceOverPartType),
			[]string{"Medium", "menu pop-up", "collapsed", "invalid data", "button"}},
		{"link, required and invalid", &FocusedElement{Role: ptr("link"), Name: ptr("Home"), NodeID: 8, AXState: AXState{Required: true, Invalid: ptr("true")}},
			custom(VoiceOverControlLink, VoiceOverPartStatus, VoiceOverPartName, VoiceOverPartType),
			[]string{"Home", "link"}},
		{"slider", &FocusedElement{Role: ptr("slider"), Name: ptr("Volume"), Value: ptr("5"), NodeID: 9},
			custom(VoiceOverControlSlider, VoiceOverPartContent, VoiceOverPartType, VoiceOverPartName),
			[]string{"slider", "Volume", "5"}},
		// A text field: the placeholder is Content, "blank" with the type.
		{"text field", &FocusedElement{Role: ptr("textbox"), Name: ptr("Birthday"), NodeID: 3, AXState: AXState{Placeholder: ptr("MM/DD"), Required: true}},
			custom(VoiceOverControlTextField, VoiceOverPartType, VoiceOverPartStatus, VoiceOverPartName, VoiceOverPartContent),
			[]string{"edit text", "required", "Birthday", "MM/DD"}},
		{"text area, content first", &FocusedElement{Role: ptr("textbox"), Name: ptr("Notes"), Value: ptr("Hello"), NodeID: 10, AXState: AXState{Multiline: true}},
			custom(VoiceOverControlTextField, VoiceOverPartContent, VoiceOverPartName, VoiceOverPartType),
			[]string{"Hello", "Notes", "text entry area"}},
		{"text field, no content", &FocusedElement{Role: ptr("textbox"), Name: ptr("Email"), Value: ptr("a@b.c"), NodeID: 11},
			custom(VoiceOverControlTextField, VoiceOverPartName, VoiceOverPartType),
			[]string{"Email", "edit text"}},
		{"blank", &FocusedElement{Role: ptr("textbox"), NodeID: 4},
			custom(VoiceOverControlTextField, VoiceOverPartStatus, VoiceOverPartType, VoiceOverPartName),
			[]string{"edit text", "blank"}},
		// A name the same as the value is said once, where the first comes.
		{"same name and value", &FocusedElement{Role: ptr("textbox"), Name: ptr("Hi"), Value: ptr("Hi"), NodeID: 5},
			custom(VoiceOverControlTextField, VoiceOverPartContent, VoiceOverPartType, VoiceOverPartName),
			[]string{"Hi", "edit text"}},
		// An active descendant that is a control of its own.
		{"active descendant", &FocusedElement{Role: ptr("menu"), Name: ptr("File"), NodeID: 6,
			ActiveDescendant: &ActiveDescendant{Role: ptr("menuitemcheckbox"), Name: ptr("Wrap"), NodeID: 7, AXState: AXState{Checked: ptr("true")}}},
			custom(VoiceOverControlMenuItem, VoiceOverPartStatus, VoiceOverPartName),
			[]string{"checked", "Wrap", "menu", "File"}},
		// Headings and images (Apple's "headings, images, and more"): Type
		// is the role word; Content isn't one of their parts.
		{"heading default", pricing(), VoiceOverOptions{}, []string{"Pricing", "heading level 2"}},
		{"heading, type first", pricing(), custom(VoiceOverControlHeading, VoiceOverPartType, VoiceOverPartName),
			[]string{"heading level 2", "Pricing"}},
		{"heading, name only", pricing(), custom(VoiceOverControlHeading, VoiceOverPartName, VoiceOverPartContent),
			[]string{"Pricing"}},
		{"heading at the cursor", pricing(), func() VoiceOverOptions {
			o := custom(VoiceOverControlHeading, VoiceOverPartType, VoiceOverPartName)
			o.Cursor = true
			return o
		}(), []string{"heading level 2", "Pricing"}},
		// voSayLast's "Last heading" keeps its own role-first order.
		{"heading, last heading", pricing(), func() VoiceOverOptions {
			o := custom(VoiceOverControlHeading, VoiceOverPartName)
			o.HeadingRoleFirst = true
			return o
		}(), []string{"heading level 2", "Pricing"}},
		{"image default", &FocusedElement{Role: ptr("image"), Name: ptr("Red apple"), NodeID: 12}, VoiceOverOptions{}, []string{"Red apple", "image"}},
		{"image, name only", &FocusedElement{Role: ptr("image"), Name: ptr("Red apple"), NodeID: 12},
			custom(VoiceOverControlImage, VoiceOverPartName), []string{"Red apple"}},
		{"img, type first", &FocusedElement{Role: ptr("img"), Name: ptr("Red apple"), NodeID: 12},
			custom(VoiceOverControlImage, VoiceOverPartType, VoiceOverPartName), []string{"image", "Red apple"}},
		{"doc cover", &FocusedElement{Role: ptr("doc-cover"), Name: ptr("Book cover"), NodeID: 14},
			custom(VoiceOverControlImage, VoiceOverPartType, VoiceOverPartName), []string{"cover", "Book cover"}},
		{"graphics symbol", &FocusedElement{Role: ptr("graphics-symbol"), Name: ptr("Star"), NodeID: 13},
			custom(VoiceOverControlImage, VoiceOverPartType, VoiceOverPartName), []string{"graphics symbol", "Star"}},
		{"svg root", &FocusedElement{ChromeRole: "SvgRoot", Name: ptr("Map"), NodeID: 14},
			custom(VoiceOverControlImage, VoiceOverPartType, VoiceOverPartName), []string{"graphic", "Map"}},
		{"named canvas", &FocusedElement{Role: ptr("generic"), ChromeRole: "Canvas", Name: ptr("Chart"), NodeID: 15},
			custom(VoiceOverControlImage, VoiceOverPartType, VoiceOverPartName), []string{"image", "Chart"}},
		{"unlabeled graphic", &FocusedElement{Role: ptr("image"), Name: ptr("a.png"), NodeID: 16, VoiceOverImageAnnotation: VoiceOverImageSilentlyEligible},
			custom(VoiceOverControlImage, VoiceOverPartType, VoiceOverPartName), []string{"Unlabeled graphic", "a.png"}},
		// A link holding only an unlabeled image stays a link.
		{"link with an unlabeled image", &FocusedElement{Role: ptr("link"), Name: ptr("a.png"), NodeID: 17, VoiceOverImageAnnotation: VoiceOverImageSilentlyEligible},
			custom(VoiceOverControlImage, VoiceOverPartType), []string{"Unlabeled graphic", "a.png"}},
	} {
		lang := Language("")
		if strings.HasSuffix(c.name, "en-GB") {
			lang = LanguageEnGB
		}
		if got := AnnounceWith(c.fe, nil, lang, c.o); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: AnnounceWith =\n%q\nwant\n%q", c.name, got, c.want)
		}
		// NVDA doesn't read VoiceOver's settings: its feed in the merged
		// list is its own.
		nvda := AnnounceNVDA(nil, nil, c.fe, nil)
		if got := NVDASaid(AnnounceEachSinceWith(c.fe, nil, c.fe, nil, lang, c.o, nil, nil)); !reflect.DeepEqual(got, nvda) {
			t.Errorf("%s: NVDA said %q, want %q", c.name, got, nvda)
		}
	}

	// A change to the focused checkbox is its new state, then its name and
	// role, as with the default order.
	before, after := agree(), agree()
	before.Checked = ptr("false")
	if got, want := AnnounceWith(after, before, "", statusFirst), []string{"checked", "Agree", "checkbox"}; !reflect.DeepEqual(got, want) {
		t.Errorf("change: %q, want %q", got, want)
	}
	// Type first: the name and type in its order, after the state word;
	// without Type, no role word.
	if got, want := AnnounceWith(after, before, "", custom(VoiceOverControlCheckbox, VoiceOverPartType, VoiceOverPartStatus, VoiceOverPartName)), []string{"checked", "checkbox", "Agree"}; !reflect.DeepEqual(got, want) {
		t.Errorf("change, type first: %q, want %q", got, want)
	}
	if got, want := AnnounceWith(after, before, "", custom(VoiceOverControlCheckbox, VoiceOverPartStatus, VoiceOverPartName)), []string{"checked", "Agree"}; !reflect.DeepEqual(got, want) {
		t.Errorf("change, no type: %q, want %q", got, want)
	}

	// The rotor and Item Chooser list the name and type in the order.
	for _, c := range []struct {
		name string
		f    BrowseField
		o    VoiceOverOptions
		want string
	}{
		{"status first", BrowseField{Role: "checkbox", Name: "Agree"}, statusFirst, "Agree checkbox"},
		{"type first", BrowseField{Role: "checkbox", Name: "Agree"}, custom(VoiceOverControlCheckbox, VoiceOverPartType, VoiceOverPartName), "checkbox Agree"},
		{"role alias first", BrowseField{Role: "checkbox", Name: "Agree"}, custom(VoiceOverControlCheckbox, VoiceOverPartRole, VoiceOverPartName), "checkbox Agree"},
		{"status, name: no type", BrowseField{Role: "checkbox", Name: "Agree"}, custom(VoiceOverControlCheckbox, VoiceOverPartStatus, VoiceOverPartName), "Agree"},
		{"no type", BrowseField{Role: "link", Name: "Home"}, custom(VoiceOverControlLink, VoiceOverPartName), "Home"},
		{"no name", BrowseField{Role: "link", Name: "Home"}, custom(VoiceOverControlLink, VoiceOverPartType), "link"},
		{"neither", BrowseField{Role: "link", Name: "Home"}, custom(VoiceOverControlLink, VoiceOverPartStatus), "Home link"},
		{"pop-up button", BrowseField{Role: "combobox", Name: "Size", AXState: AXState{SelectElement: true}},
			custom(VoiceOverControlPopUpButton, VoiceOverPartType, VoiceOverPartName), "pop-up button Size"},
		{"another control", BrowseField{Role: "link", Name: "Home"}, custom(VoiceOverControlCheckbox, VoiceOverPartType, VoiceOverPartName), "Home link"},
		{"heading, type first", BrowseField{Role: "heading", Name: "Pricing", AXState: AXState{Level: ptr(2)}},
			custom(VoiceOverControlHeading, VoiceOverPartType, VoiceOverPartName), "heading level 2 Pricing"},
		{"heading default", BrowseField{Role: "heading", Name: "Pricing", AXState: AXState{Level: ptr(2)}}, VoiceOverOptions{}, "Pricing heading level 2"},
		{"image, name only", BrowseField{Role: "image", Name: "Red apple"}, custom(VoiceOverControlImage, VoiceOverPartName), "Red apple"},
		{"canvas, type first", BrowseField{Role: "generic", ChromeRole: "Canvas", Name: "Chart"}, custom(VoiceOverControlImage, VoiceOverPartType, VoiceOverPartName), "image Chart"},
		{"unlabeled graphic, type only", BrowseField{Role: "image", Name: "a.png", VoiceOverImageAnnotation: VoiceOverImageSilentlyEligible},
			custom(VoiceOverControlImage, VoiceOverPartType), "Unlabeled graphic"},
	} {
		if got := VoiceOverItemWith("", c.f, c.o); got != c.want {
			t.Errorf("%s: VoiceOverItemWith = %q, want %q", c.name, got, c.want)
		}
	}
}

func TestAnnounceLanguages(t *testing.T) {
	cb := &FocusedElement{Role: ptr("checkbox"), Name: ptr("Agree"), NodeID: 1,
		AXState:     AXState{Checked: ptr("false"), Required: true, Invalid: ptr("true")},
		Description: ptr("You must agree")}
	us := Announce(cb, nil, LanguageEnUS)
	if want := []string{"Agree", "unchecked", "required", "invalid data", "checkbox", "You must agree"}; !reflect.DeepEqual(us, want) {
		t.Errorf("en-US = %q, want %q", us, want)
	}
	gb := Announce(cb, nil, LanguageEnGB)
	if want := []string{"Agree", "unticked", "required", "invalid data", "tick box", "You must agree"}; !reflect.DeepEqual(gb, want) {
		t.Errorf("en-GB = %q, want %q", gb, want)
	}
	if def := Announce(cb, nil, ""); !reflect.DeepEqual(def, us) {
		t.Errorf("default = %q, want en-US %q", def, us)
	}
	// Chromium's role descriptions are the same in both English variants.
	email := &FocusedElement{Role: ptr("textbox"), Name: ptr("Email"), NodeID: 2, AXState: AXState{InputType: "email"}}
	date := &FocusedElement{Role: ptr("textbox"), ChromeRole: "Date", Name: ptr("Born"), NodeID: 3}
	for _, lang := range []Language{LanguageEnUS, LanguageEnGB} {
		if got, want := Announce(email, nil, lang), []string{"Email", "email"}; !reflect.DeepEqual(got, want) {
			t.Errorf("%s email field = %q, want %q", lang, got, want)
		}
		if got, want := Announce(date, nil, lang), []string{"Born", "date picker"}; !reflect.DeepEqual(got, want) {
			t.Errorf("%s date field = %q, want %q", lang, got, want)
		}
		if got := VoiceOverWebAreaIn(lang); got != "web content" {
			t.Errorf("%s web area = %q, want %q", lang, got, "web content")
		}
	}

	// German: Chromium's ax_strings_de.xtb for the words Chrome hands
	// VoiceOver, English for VoiceOver's own ("unchecked", "required",
	// "invalid data").
	de := func(fe *FocusedElement) []string { return Announce(fe, nil, LanguageDe) }
	if got, want := de(cb), []string{"Agree", "unchecked", "required", "invalid data", "Kästchen", "You must agree"}; !reflect.DeepEqual(got, want) {
		t.Errorf("de checkbox = %q, want %q", got, want)
	}
	heading := &FocusedElement{Role: ptr("heading"), Name: ptr("Einstellungen"), NodeID: 4, AXState: AXState{Level: ptr(2)}}
	if got, want := de(heading), []string{"Einstellungen", "Überschrift 2"}; !reflect.DeepEqual(got, want) {
		t.Errorf("de heading = %q, want %q", got, want) // IDS_AX_ROLE_HEADING_WITH_LEVEL
	}
	if got, want := de(email), []string{"Email", "E-Mail"}; !reflect.DeepEqual(got, want) {
		t.Errorf("de email field = %q, want %q", got, want) // IDS_AX_ROLE_EMAIL
	}
	if got, want := de(date), []string{"Born", "Datumsauswahl"}; !reflect.DeepEqual(got, want) {
		t.Errorf("de date field = %q, want %q", got, want)
	}
	if got := VoiceOverWebAreaIn(LanguageDe); got != "HTML-Inhalte" {
		t.Errorf("de web area = %q, want %q", got, "HTML-Inhalte") // IDS_AX_ROLE_WEB_AREA
	}
	for _, c := range []struct {
		name string
		fe   *FocusedElement
		want string
	}{
		{"search field", &FocusedElement{Role: ptr("searchbox"), Name: ptr("Suche"), NodeID: 5}, "Feld für den Suchtext"},
		{"button", &FocusedElement{Role: ptr("button"), Name: ptr("Senden"), NodeID: 6}, "Button"},
		{"telephone", &FocusedElement{Role: ptr("textbox"), Name: ptr("Tel"), NodeID: 7, AXState: AXState{InputType: "tel"}}, "Telefonnummer"},
		{"week", &FocusedElement{Role: ptr("textbox"), ChromeRole: "DateTime", Name: ptr("Woche"), NodeID: 8, AXState: AXState{InputType: "week"}}, "Wochenauswahl"},
		{"toggle button", &FocusedElement{Role: ptr("button"), Name: ptr("Fett"), NodeID: 9, AXState: AXState{Pressed: ptr("false")}}, "Ein-/Aus-Button"},
		{"named status", &FocusedElement{Role: ptr("status"), Name: ptr("Gespeichert"), NodeID: 10}, "Status"},
		// AppKit's words stay English (low confidence).
		{"tree item", &FocusedElement{Role: ptr("treeitem"), Name: ptr("a.go"), NodeID: 11}, "outline row"},
		{"text field", &FocusedElement{Role: ptr("textbox"), Name: ptr("Name"), NodeID: 12}, "edit text"},
	} {
		if got := VoiceOverRoleWords(c.fe, LanguageDe, VoiceOverOptions{}); !slices.Contains(got, c.want) {
			t.Errorf("de %s role words = %q, want %q among them", c.name, got, c.want)
		}
	}

	// French: Chromium's ax_strings_fr.xtb, the same way, with VoiceOver's
	// own words in English.
	fr := func(fe *FocusedElement) []string { return Announce(fe, nil, LanguageFr) }
	if got, want := fr(cb), []string{"Agree", "unchecked", "required", "invalid data", "case à cocher", "You must agree"}; !reflect.DeepEqual(got, want) {
		t.Errorf("fr checkbox = %q, want %q", got, want)
	}
	// The role gate on "required" / "invalid data" is the same in every
	// language: a <select> says "invalid data" alone, a radio group
	// "required" alone, a link neither.
	sel := &FocusedElement{Role: ptr("combobox"), Name: ptr("Size"), Value: ptr("M"), NodeID: 20,
		AXState: AXState{SelectElement: true, Required: true, Invalid: ptr("true")}}
	group := &FocusedElement{Role: ptr("radiogroup"), Name: ptr("Size"), NodeID: 21, AXState: AXState{Required: true, Invalid: ptr("true")}}
	link := &FocusedElement{Role: ptr("link"), Name: ptr("Terms"), NodeID: 22, AXState: AXState{Required: true, Invalid: ptr("true")}}
	for _, lang := range []Language{LanguageEnUS, LanguageDe, LanguageFr, LanguageEs} {
		if got := Announce(sel, nil, lang); slices.Contains(got, "required") || !slices.Contains(got, "invalid data") {
			t.Errorf("%s select = %q, want \"invalid data\" without \"required\"", lang, got)
		}
		if got := Announce(group, nil, lang); !slices.Contains(got, "required") || slices.Contains(got, "invalid data") {
			t.Errorf("%s radio group = %q, want \"required\" without \"invalid data\"", lang, got)
		}
		if got := Announce(link, nil, lang); slices.Contains(got, "required") || slices.Contains(got, "invalid data") {
			t.Errorf("%s link = %q, want neither \"required\" nor \"invalid data\"", lang, got)
		}
	}
	if got, want := fr(heading), []string{"Einstellungen", "titre 2"}; !reflect.DeepEqual(got, want) {
		t.Errorf("fr heading = %q, want %q", got, want) // IDS_AX_ROLE_HEADING_WITH_LEVEL
	}
	if got, want := fr(email), []string{"Email", "e-mail"}; !reflect.DeepEqual(got, want) {
		t.Errorf("fr email field = %q, want %q", got, want) // IDS_AX_ROLE_EMAIL
	}
	if got, want := fr(date), []string{"Born", "sélecteur de date"}; !reflect.DeepEqual(got, want) {
		t.Errorf("fr date field = %q, want %q", got, want)
	}
	if got := VoiceOverWebAreaIn(LanguageFr); got != "Contenu HTML" {
		t.Errorf("fr web area = %q, want %q", got, "Contenu HTML") // IDS_AX_ROLE_WEB_AREA
	}
	for _, c := range []struct {
		name string
		fe   *FocusedElement
		want string
	}{
		{"search field", &FocusedElement{Role: ptr("searchbox"), Name: ptr("Recherche"), NodeID: 5}, "champ de recherche de texte"},
		{"spin button", &FocusedElement{Role: ptr("spinbutton"), Name: ptr("Quantité"), NodeID: 13}, "curseur"},
		{"button", &FocusedElement{Role: ptr("button"), Name: ptr("Envoyer"), NodeID: 6}, "bouton"},
		{"link", &FocusedElement{Role: ptr("link"), Name: ptr("Accueil"), NodeID: 14}, "Lien"},
		{"telephone", &FocusedElement{Role: ptr("textbox"), Name: ptr("Tél"), NodeID: 7, AXState: AXState{InputType: "tel"}}, "téléphone"},
		{"week", &FocusedElement{Role: ptr("textbox"), ChromeRole: "DateTime", Name: ptr("Semaine"), NodeID: 8, AXState: AXState{InputType: "week"}}, "sélecteur de semaine"},
		{"toggle button", &FocusedElement{Role: ptr("button"), Name: ptr("Gras"), NodeID: 9, AXState: AXState{Pressed: ptr("false")}}, "bouton d'activation/de désactivation"},
		{"named status", &FocusedElement{Role: ptr("status"), Name: ptr("Enregistré"), NodeID: 10}, "état"},
		// AppKit's words stay English (low confidence).
		{"tree item", &FocusedElement{Role: ptr("treeitem"), Name: ptr("a.go"), NodeID: 11}, "outline row"},
		{"text field", &FocusedElement{Role: ptr("textbox"), Name: ptr("Nom"), NodeID: 12}, "edit text"},
	} {
		if got := VoiceOverRoleWords(c.fe, LanguageFr, VoiceOverOptions{}); !slices.Contains(got, c.want) {
			t.Errorf("fr %s role words = %q, want %q among them", c.name, got, c.want)
		}
	}
	// Every DPUB role has its French word from the xtb (none falls back to
	// roleWords' English; some, "index" or "errata", are spelt the same).
	for role := range roleWords {
		if _, ok := voFrenchRoleWords[role]; strings.HasPrefix(role, "doc-") && !ok {
			t.Errorf("fr %s keeps the English %q", role, roleWords[role])
		}
	}
	if got, want := wordings[LanguageFr].menuChecked, "checkmark"; got != want {
		t.Errorf("fr menuChecked = %q, want %q", got, want)
	}

	// Spanish: Chromium's ax_strings_es.xtb, the same way, with VoiceOver's
	// own words in English.
	es := func(fe *FocusedElement) []string { return Announce(fe, nil, LanguageEs) }
	if got, want := es(cb), []string{"Agree", "unchecked", "required", "invalid data", "casilla de verificación", "You must agree"}; !reflect.DeepEqual(got, want) {
		t.Errorf("es checkbox = %q, want %q", got, want)
	}
	if got, want := es(heading), []string{"Einstellungen", "encabezado 2"}; !reflect.DeepEqual(got, want) {
		t.Errorf("es heading = %q, want %q", got, want) // IDS_AX_ROLE_HEADING_WITH_LEVEL
	}
	if got, want := es(email), []string{"Email", "correo electrónico"}; !reflect.DeepEqual(got, want) {
		t.Errorf("es email field = %q, want %q", got, want) // IDS_AX_ROLE_EMAIL
	}
	if got, want := es(date), []string{"Born", "selector de fecha"}; !reflect.DeepEqual(got, want) {
		t.Errorf("es date field = %q, want %q", got, want)
	}
	if got := VoiceOverWebAreaIn(LanguageEs); got != "Contenido HTML" {
		t.Errorf("es web area = %q, want %q", got, "Contenido HTML") // IDS_AX_ROLE_WEB_AREA
	}
	for _, c := range []struct {
		name string
		fe   *FocusedElement
		want string
	}{
		{"search field", &FocusedElement{Role: ptr("searchbox"), Name: ptr("Búsqueda"), NodeID: 5}, "campo para buscar texto"},
		{"spin button", &FocusedElement{Role: ptr("spinbutton"), Name: ptr("Cantidad"), NodeID: 13}, "secuenciador"},
		{"slider", &FocusedElement{Role: ptr("slider"), Name: ptr("Volumen"), NodeID: 15}, "control deslizante"},
		{"button", &FocusedElement{Role: ptr("button"), Name: ptr("Enviar"), NodeID: 6}, "botón"},
		{"link", &FocusedElement{Role: ptr("link"), Name: ptr("Inicio"), NodeID: 14}, "enlace"},
		{"telephone", &FocusedElement{Role: ptr("textbox"), Name: ptr("Tel"), NodeID: 7, AXState: AXState{InputType: "tel"}}, "teléfono"},
		{"week", &FocusedElement{Role: ptr("textbox"), ChromeRole: "DateTime", Name: ptr("Semana"), NodeID: 8, AXState: AXState{InputType: "week"}}, "selector de semana"},
		{"toggle button", &FocusedElement{Role: ptr("button"), Name: ptr("Negrita"), NodeID: 9, AXState: AXState{Pressed: ptr("false")}}, "botón de activación"},
		{"named status", &FocusedElement{Role: ptr("status"), Name: ptr("Guardado"), NodeID: 10}, "estado"},
		// AppKit's words stay English (low confidence).
		{"tree item", &FocusedElement{Role: ptr("treeitem"), Name: ptr("a.go"), NodeID: 11}, "outline row"},
		{"text field", &FocusedElement{Role: ptr("textbox"), Name: ptr("Nombre"), NodeID: 12}, "edit text"},
	} {
		if got := VoiceOverRoleWords(c.fe, LanguageEs, VoiceOverOptions{}); !slices.Contains(got, c.want) {
			t.Errorf("es %s role words = %q, want %q among them", c.name, got, c.want)
		}
	}
	// Every DPUB role has its Spanish word from the xtb.
	for role := range roleWords {
		if _, ok := voSpanishRoleWords[role]; strings.HasPrefix(role, "doc-") && !ok {
			t.Errorf("es %s keeps the English %q", role, roleWords[role])
		}
	}
	if got, want := wordings[LanguageEs].menuChecked, "checkmark"; got != want {
		t.Errorf("es menuChecked = %q, want %q", got, want)
	}
	// Italian, Brazilian Portuguese, Dutch, Japanese, Simplified and
	// Traditional Chinese, Korean, Russian, Swedish and Polish: Chromium's
	// ax_strings_<locale>.xtb, the same way, with VoiceOver's own words in
	// English.
	for _, c := range []struct {
		lang                                     Language
		dpub                                     map[string]string
		checkbox, heading, email, date, webArea  string
		search, spin, button, link, tel, week    string
		toggle, status, popUp, prompt, imageRole string
	}{
		{LanguageIt, voItalianRoleWords, "casella di controllo", "intestazione 2", "email", "selettore di data", "Contenuti HTML",
			"campo di testo della ricerca", "stepper", "pulsante", "link", "telefono", "selettore della settimana",
			"pulsante di attivazione o disattivazione", "stato", "pulsante popup",
			"Per accedere alle descrizioni mancanti delle immagini, apri il menu contestuale.", "immagine senza etichetta"},
		{LanguagePtBR, voPortugueseRoleWords, "caixa de seleção", "cabeçalho 2", "e-mail", "seletor de data", "Conteúdo HTML",
			"campo de texto da pesquisa", "stepper", "botão", "link", "telefone", "seletor de semana",
			`botão "alternar"`, "status", "botão pop-up",
			"Para acessar descrições ausentes de imagens, abra o menu de contexto.", "Imagem sem etiqueta"},
		{LanguageNl, voDutchRoleWords, "selectievakje", "koptekst 2", "e-mail", "datumkiezer", "HTML-content",
			"zoektekstveld", "stappenregelaar", "knop", "link", "telefoon", "weekkiezer",
			"schakelknop", "status", "pop-upknop",
			"Als je ontbrekende afbeeldingsbeschrijvingen wilt ophalen, open je het contextmenu.", "Ongelabelde afbeelding"},
		{LanguageJa, voJapaneseRoleWords, "チェックボックス", "見出し 2", "メール", "日付選択ツール", "HTML コンテンツ",
			"検索テキスト欄", "ステッパー", "ボタン", "リンク", "電話", "週選択ツール",
			"切り替えボタン", "ステータス", "ポップアップ ボタン",
			"画像の説明がない場合に取得するには、コンテキスト メニューを開きます。", "ラベルのない画像"},
		// Simplified and Traditional Chinese, Korean, Russian, Swedish and
		// Polish, the same way.
		{LanguageZhCN, voChineseSimplifiedRoleWords, "复选框", "标题 2", "邮箱", "日期选择器", "HTML 内容",
			"搜索文本字段", "步进器", "按钮", "链接", "电话号码", "星期选择器",
			"切换按钮", "状态", "弹出式按钮",
			"要获取缺失的图片说明，请打开上下文菜单。", "未加标签的图片"},
		{LanguageZhTW, voChineseTraditionalRoleWords, "核取方塊", "標題 2", "電子郵件", "日期選擇器", "HTML 內容",
			"搜尋文字欄位", "步進器", "按鈕", "連結", "電話", "週挑選器",
			"切換鈕", "狀態", "彈出式按鈕",
			"如要為缺少說明的圖片取得說明，請開啟內容選單。", "未標示的圖片"},
		{LanguageKo, voKoreanRoleWords, "체크박스", "제목 2", "이메일", "날짜 선택기", "HTML 콘텐츠",
			"검색어 입력란", "증감자", "버튼", "링크", "전화번호", "주 선택도구",
			"전환 버튼", "상태", "팝업 버튼",
			"누락된 이미지 설명을 확인하려면 컨텍스트 메뉴를 여세요.", "라벨이 없는 이미지"},
		{LanguageRu, voRussianRoleWords, "флажок", "заголовок 2", "электронная почта", "окно выбора даты", "HTML-содержание",
			"поле поиска", "счетчик", "кнопка", "ссылка", "телефон", "выбор недели",
			"кнопка-переключатель", "статус", "всплывающая кнопка",
			"Чтобы получить недостающие описания изображений, откройте контекстное меню.", "Изображение без описания"},
		{LanguageSv, voSwedishRoleWords, "kryssruta", "rubrik 2", "e-post", "datumväljare", "HTML-innehåll",
			"fält för söktext", "knappreglage", "knapp", "länk", "telefon", "veckoväljare",
			"växlingsknapp", "status", "popup-knapp",
			"Öppna snabbmenyn om du vill hämta en bildbeskrivning när en sådan saknas.", "Bild utan etikett"},
		{LanguagePl, voPolishRoleWords, "pole wyboru", "nagłówek 2", "e-mail", "selektor daty", "Treść HTML",
			"pole tekstowe wyszukiwania", "element kroczący", "przycisk", "link", "telefon", "selektor tygodnia",
			"przycisk przełączania", "stan", "przycisk wyskakującego okienka",
			"Aby uzyskać brakujące opisy obrazów, otwórz menu kontekstowe.", "Obraz bez etykiety"},
	} {
		say := func(fe *FocusedElement) []string { return Announce(fe, nil, c.lang) }
		if got, want := say(cb), []string{"Agree", "unchecked", "required", "invalid data", c.checkbox, "You must agree"}; !reflect.DeepEqual(got, want) {
			t.Errorf("%s checkbox = %q, want %q", c.lang, got, want) // IDS_AX_ROLE_CHECK_BOX
		}
		cbOn := &FocusedElement{Role: ptr("checkbox"), Name: ptr("Agree"), NodeID: 1, AXState: AXState{Checked: ptr("true")}}
		if got, want := say(cbOn), []string{"Agree", "checked", c.checkbox}; !reflect.DeepEqual(got, want) {
			t.Errorf("%s ticked checkbox = %q, want %q", c.lang, got, want)
		}
		if got, want := say(heading), []string{"Einstellungen", c.heading}; !reflect.DeepEqual(got, want) {
			t.Errorf("%s heading = %q, want %q", c.lang, got, want) // IDS_AX_ROLE_HEADING_WITH_LEVEL
		}
		if got, want := say(email), []string{"Email", c.email}; !reflect.DeepEqual(got, want) {
			t.Errorf("%s email field = %q, want %q", c.lang, got, want) // IDS_AX_ROLE_EMAIL
		}
		if got, want := say(date), []string{"Born", c.date}; !reflect.DeepEqual(got, want) {
			t.Errorf("%s date field = %q, want %q", c.lang, got, want) // IDS_AX_ROLE_DATE
		}
		if got := VoiceOverWebAreaIn(c.lang); got != c.webArea {
			t.Errorf("%s web area = %q, want %q", c.lang, got, c.webArea) // IDS_AX_ROLE_WEB_AREA
		}
		if got, want := VoiceOverImageNameIn(c.lang, "", VoiceOverImageEligible), c.prompt; got != want {
			t.Errorf("%s unlabeled image prompt = %q, want %q", c.lang, got, want)
		}
		if got := wordings[c.lang].unlabeledImage.role; got != c.imageRole {
			t.Errorf("%s unlabeled image role = %q, want %q", c.lang, got, c.imageRole)
		}
		if got := wordings[c.lang].popUpButton; got != c.popUp {
			t.Errorf("%s pop-up button = %q, want %q", c.lang, got, c.popUp)
		}
		for _, r := range []struct {
			name string
			fe   *FocusedElement
			want string
		}{
			{"search field", &FocusedElement{Role: ptr("searchbox"), Name: ptr("Q"), NodeID: 5}, c.search},
			{"spin button", &FocusedElement{Role: ptr("spinbutton"), Name: ptr("N"), NodeID: 13}, c.spin},
			{"button", &FocusedElement{Role: ptr("button"), Name: ptr("Go"), NodeID: 6}, c.button},
			{"link", &FocusedElement{Role: ptr("link"), Name: ptr("Home"), NodeID: 14}, c.link},
			{"telephone", &FocusedElement{Role: ptr("textbox"), Name: ptr("Tel"), NodeID: 7, AXState: AXState{InputType: "tel"}}, c.tel},
			{"week", &FocusedElement{Role: ptr("textbox"), ChromeRole: "DateTime", Name: ptr("W"), NodeID: 8, AXState: AXState{InputType: "week"}}, c.week},
			{"toggle button", &FocusedElement{Role: ptr("button"), Name: ptr("B"), NodeID: 9, AXState: AXState{Pressed: ptr("false")}}, c.toggle},
			{"named status", &FocusedElement{Role: ptr("status"), Name: ptr("OK"), NodeID: 10}, c.status},
			// AppKit's words stay English (low confidence).
			{"tree item", &FocusedElement{Role: ptr("treeitem"), Name: ptr("a.go"), NodeID: 11}, "outline row"},
			{"text field", &FocusedElement{Role: ptr("textbox"), Name: ptr("Name"), NodeID: 12}, "edit text"},
		} {
			if got := VoiceOverRoleWords(r.fe, c.lang, VoiceOverOptions{}); !slices.Contains(got, r.want) {
				t.Errorf("%s %s role words = %q, want %q among them", c.lang, r.name, got, r.want)
			}
		}
		// Every DPUB and graphics role has its word from the xtb.
		for role := range roleWords {
			if _, ok := c.dpub[role]; (strings.HasPrefix(role, "doc-") || strings.HasPrefix(role, "graphics-")) && !ok {
				t.Errorf("%s %s keeps the English %q", c.lang, role, roleWords[role])
			}
		}
		if got, want := wordings[c.lang].menuChecked, "checkmark"; got != want {
			t.Errorf("%s menuChecked = %q, want %q", c.lang, got, want)
		}
	}
	// Language words VoiceOver alone: NVDA's feed for the same element is
	// byte-identical whatever it is.
	nvdaFeed := func(fe *FocusedElement, lang Language) string {
		var b strings.Builder
		for _, a := range AnnounceAll(fe, nil, lang, nil, nil) {
			if a.NVDA {
				b.WriteString(strconv.Quote(a.Text) + "\n")
			}
		}
		return b.String()
	}
	for _, fe := range []*FocusedElement{cb, heading, email, date} {
		want := nvdaFeed(fe, LanguageEnUS)
		for _, lang := range Languages() {
			if got := nvdaFeed(fe, lang); got != want {
				t.Errorf("NVDA's feed with Language %s = %s, want %s as with en-US", lang, got, want)
			}
		}
	}
	// The rotor's word for a <select>.
	if got, want := VoiceOverItem(LanguageDe, BrowseField{Role: "combobox", Name: "Größe", AXState: AXState{SelectElement: true}}), "Größe Pop-up-Button"; got != want {
		t.Errorf("de VoiceOverItem(select) = %q, want %q", got, want)
	}
}

func TestAnnounceRoles(t *testing.T) {
	inMenu := []ContextItem{{Role: "menu"}}
	for _, c := range []struct {
		fe   *FocusedElement
		want []string
	}{
		{&FocusedElement{Role: ptr("heading"), Name: ptr("Settings"), AXState: AXState{Level: ptr(2)}}, []string{"Settings", "heading level 2"}},
		// An <svg> CDP gives as Chromium's SvgRoot (no ARIA role) is an
		// image to VoiceOver (NSAccessibilityImageRole).
		{&FocusedElement{ChromeRole: "SvgRoot", Name: ptr("Map")}, []string{"Map", "graphic"}},
		{&FocusedElement{Role: ptr("combobox"), Name: ptr("Size"), Value: ptr("Large"), AXState: AXState{Expanded: ptr(false), SelectElement: true}}, []string{"Large", "Size", "menu pop-up", "collapsed", "button"}},
		// An ARIA combo box isn't a native <select>: Chromium gives it to
		// VoiceOver as a combo box, with its popup (Blink's implicit listbox
		// when it has no aria-haspopup) as a state.
		{&FocusedElement{Role: ptr("combobox"), Name: ptr("City"), AXState: AXState{Editable: true, Expanded: ptr(false)}}, []string{"City", "list box pop-up", "collapsed", "combo box"}},
		{&FocusedElement{Role: ptr("combobox"), Name: ptr("City"), Value: ptr("Paris"), AXState: AXState{Editable: true, AtomicTextField: true, Expanded: ptr(true), HasPopup: ptr("listbox"), Required: true}}, []string{"City", "Paris", "list box pop-up", "expanded", "required", "combo box"}},
		{&FocusedElement{Role: ptr("combobox"), Name: ptr("City"), Value: ptr("x"), AXState: AXState{Editable: true, Expanded: ptr(false), HasPopup: ptr("listbox"), Required: true, Invalid: ptr("true")}}, []string{"City", "x", "list box pop-up", "collapsed", "invalid data", "combo box"}},
		{&FocusedElement{Role: ptr("combobox"), Name: ptr("Tag"), AXState: AXState{Editable: true, HasPopup: ptr("grid"), Placeholder: ptr("Pick one")}}, []string{"Tag", "Pick one", "grid pop-up", "combo box"}},
		// "required" and "invalid data" only where Chrome lists AXRequired
		// (ui::SupportsRequired) and AXInvalid (ui::IsControl): a <select>
		// (kComboBoxSelect) and a select-only combo box (kComboBoxMenuButton)
		// are controls without AXRequired; a link and a group have neither;
		// a radio group, a grid cell and a header have AXRequired alone; a
		// button with aria-haspopup (kPopUpButton) has no AXRequired.
		{&FocusedElement{Role: ptr("combobox"), Name: ptr("Size"), Value: ptr("Large"), AXState: AXState{Expanded: ptr(false), SelectElement: true, Required: true, Invalid: ptr("true")}}, []string{"Large", "Size", "menu pop-up", "collapsed", "invalid data", "button"}},
		{&FocusedElement{Role: ptr("combobox"), Name: ptr("Fruit"), AXState: AXState{Expanded: ptr(false), Required: true, Invalid: ptr("true")}}, []string{"Fruit", "list box pop-up", "collapsed", "invalid data", "combo box"}},
		// An ARIA 1.1 wrapper combobox (kComboBoxGrouping) has AXRequired, not AXInvalid.
		{&FocusedElement{Role: ptr("combobox"), ChromeRole: "ComboBoxGrouping", Name: ptr("City"), AXState: AXState{Expanded: ptr(false), Required: true, Invalid: ptr("true")}}, []string{"City", "list box pop-up", "collapsed", "required", "combo box"}},
		{&FocusedElement{Role: ptr("combobox"), Name: ptr("City"), AXState: AXState{ComboGrouping: true, Expanded: ptr(false), Required: true, Invalid: ptr("true")}}, []string{"City", "list box pop-up", "collapsed", "required", "combo box"}},
		{&FocusedElement{Role: ptr("link"), Name: ptr("Terms"), AXState: AXState{Required: true, Invalid: ptr("true")}}, []string{"link", "Terms"}},
		{&FocusedElement{Role: ptr("radiogroup"), Name: ptr("Size"), AXState: AXState{Required: true, Invalid: ptr("true")}}, []string{"Size", "required", "radio group"}},
		{&FocusedElement{Role: ptr("group"), Name: ptr("Address"), AXState: AXState{Required: true, Invalid: ptr("true")}}, []string{"Address", "group"}},
		{&FocusedElement{Role: ptr("option"), Name: ptr("Pears"), AXState: AXState{Invalid: ptr("true")}}, []string{"Pears"}},
		{&FocusedElement{Role: ptr("gridcell"), Name: ptr("Qty"), AXState: AXState{Required: true, Invalid: ptr("true")}}, []string{"Qty", "required"}},
		{&FocusedElement{Role: ptr("button"), Name: ptr("Menu"), AXState: AXState{HasPopup: ptr("menu"), Required: true, Invalid: ptr("true")}}, []string{"Menu", "menu pop-up", "invalid data", "button"}},
		{&FocusedElement{Role: ptr("button"), Name: ptr("Photo"), AXState: AXState{InputType: "file", Required: true, Invalid: ptr("true")}}, []string{"Photo", "required", "invalid data", "file upload button"}},
		{&FocusedElement{Role: ptr("textbox"), ChromeRole: "Date", Name: ptr("Born"), AXState: AXState{Required: true, Invalid: ptr("true")}}, []string{"Born", "required", "invalid data", "date picker"}},
		{&FocusedElement{Role: ptr("combobox"), Name: ptr("Fruit"), Value: ptr("Apple"), AXState: AXState{Expanded: ptr(false), HasPopup: ptr("listbox")}}, []string{"Fruit", "Apple", "list box pop-up", "collapsed", "combo box"}},
		{&FocusedElement{Role: ptr("combobox"), Name: ptr("City"), AXState: AXState{Autocomplete: ptr("list")}}, []string{"City", "list box pop-up", "combo box"}},
		{&FocusedElement{Role: ptr("button"), Name: ptr("Menu"), AXState: AXState{HasPopup: ptr("menu"), Expanded: ptr(true)}}, []string{"Menu", "menu pop-up", "expanded", "button"}},
		{&FocusedElement{Role: ptr("button"), Name: ptr("Share"), AXState: AXState{HasPopup: ptr("dialog")}}, []string{"Share", "dialog pop-up", "button"}},
		{&FocusedElement{Role: ptr("button"), Name: ptr("Pick"), AXState: AXState{HasPopup: ptr("listbox")}}, []string{"Pick", "list box pop-up", "button"}},
		{&FocusedElement{Role: ptr("button"), Name: ptr("More"), AXState: AXState{HasPopup: ptr("true")}}, []string{"More", "menu pop-up", "button"}},
		// A menuitem in a menu that opens a submenu is VoiceOver's "submenu"
		// (voSubmenuWord), with no popup state; one without, one in a menu bar
		// and a menuitemcheckbox stay as they were. The menu or menu bar focus
		// enters is said after the item (voMenuAfterItem).
		{&FocusedElement{Role: ptr("menuitem"), Name: ptr("Facts"), Context: inMenu, AXState: AXState{HasPopup: ptr("menu"), Expanded: ptr(false)}}, []string{"Facts", "collapsed", "submenu", "menu"}},
		{&FocusedElement{Role: ptr("menuitem"), Name: ptr("Facts"), Context: inMenu, AXState: AXState{HasPopup: ptr("true"), Expanded: ptr(true)}}, []string{"Facts", "expanded", "submenu", "menu"}},
		{&FocusedElement{Role: ptr("menuitemcheckbox"), Name: ptr("Ruler"), Context: inMenu, AXState: AXState{HasPopup: ptr("menu")}}, []string{"Ruler", "menu item", "menu"}},
		// One that opens a dialog is a "button" (measured), in a menu or in
		// a group in one; "listbox" wasn't measured and stays "submenu".
		{&FocusedElement{Role: ptr("menuitem"), Name: ptr("Schedule export"), Context: inMenu, AXState: AXState{HasPopup: ptr("dialog")}, PosInSet: ptr(4), SetSize: ptr(7)}, []string{"Schedule export", "button", "4 of 7", "menu"}},
		{&FocusedElement{Role: ptr("menuitem"), Name: ptr("Product rating"), Context: []ContextItem{{Role: "menu"}, {Role: "group", Name: "Drill down", VoiceOverPosInSet: 1, VoiceOverSetSize: 2}}, AXState: AXState{HasPopup: ptr("dialog")}}, []string{"Product rating", "button", "Drill down", "group", "1 of 2"}},
		// Unmeasured: a dialog item in a menu bar or with no menu stays "menu item".
		{&FocusedElement{Role: ptr("menuitem"), Name: ptr("Prefs"), Context: []ContextItem{{Role: "menubar"}}, AXState: AXState{HasPopup: ptr("dialog")}}, []string{"Prefs", "menu item", "menu bar"}},
		{&FocusedElement{Role: ptr("menuitem"), Name: ptr("Lone"), AXState: AXState{HasPopup: ptr("dialog")}}, []string{"Lone", "menu item"}},
		{&FocusedElement{Role: ptr("menuitem"), Name: ptr("Pick"), Context: inMenu, AXState: AXState{HasPopup: ptr("listbox")}}, []string{"Pick", "submenu", "menu"}},
		{&FocusedElement{Role: ptr("menuitem"), Name: ptr("View"), Context: []ContextItem{{Role: "menubar"}}, AXState: AXState{HasPopup: ptr("menu")}}, []string{"View", "menu item", "menu bar"}},
		{&FocusedElement{Role: ptr("menuitem"), Name: ptr("Open"), Context: inMenu, AXState: AXState{HasPopup: ptr("false")}}, []string{"Open", "menu item", "menu"}},
		{&FocusedElement{Role: ptr("menuitem"), Name: ptr("Open")}, []string{"Open", "menu item"}},
		// A focused menu's active descendant is VoiceOver's focus, the menu a
		// container entered, said after it; a list box's too, the list box not
		// said (voDescendantFocus).
		{&FocusedElement{Role: ptr("menu"), Name: ptr("More"), ActiveDescendant: &ActiveDescendant{Role: ptr("menuitem"), Name: ptr("Facts"), AXState: AXState{HasPopup: ptr("menu"), Expanded: ptr(false)}}}, []string{"Facts", "collapsed", "submenu", "menu", "More"}},
		{&FocusedElement{Role: ptr("listbox"), Name: ptr("More"), ActiveDescendant: &ActiveDescendant{Role: ptr("menuitem"), Name: ptr("Facts"), AXState: AXState{HasPopup: ptr("menu")}}}, []string{"Facts", "menu item"}},
		{&FocusedElement{Role: ptr("button"), Name: ptr("Photo"), Value: ptr("No file chosen"), AXState: AXState{InputType: "file"}}, []string{"No file chosen", "Photo", "file upload button"}},
		{&FocusedElement{Role: ptr("textbox"), Name: ptr("Password"), AXState: AXState{Protected: true, InputType: "password"}}, []string{"Password", "secure edit text"}},
		{&FocusedElement{Role: ptr("button"), Name: ptr("Bold"), AXState: AXState{Pressed: ptr("true")}}, []string{"Bold", "selected", "toggle button"}},
		{&FocusedElement{Role: ptr("button"), Name: ptr("Next"), AXState: AXState{RoleDescription: ptr("slide"), Disabled: true}}, []string{"Next", "dimmed", "slide"}},
		{&FocusedElement{Role: ptr("switch"), Name: ptr("Wi-Fi"), AXState: AXState{Checked: ptr("true")}}, []string{"Wi-Fi", "on", "switch"}},
		{&FocusedElement{Role: ptr("slider"), Name: ptr("Vol"), Value: ptr("30"), Aria: map[string]string{"aria-valuetext": "30 percent"}}, []string{"Vol", "30 percent", "slider"}},
		{&FocusedElement{Role: ptr("textbox"), Name: ptr("Email"), Value: ptr("a@b.c")}, []string{"Email", "a@b.c", "edit text"}},
		// An empty field's placeholder (AXPlaceholderValue), in the value's
		// place; a typed value silences it.
		{&FocusedElement{Role: ptr("textbox"), Name: ptr("Birthday"), AXState: AXState{Placeholder: ptr("MM/DD/YYYY")}}, []string{"Birthday", "MM/DD/YYYY", "edit text"}},
		{&FocusedElement{Role: ptr("textbox"), Name: ptr("Birthday"), Value: ptr("1"), AXState: AXState{Placeholder: ptr("MM/DD/YYYY")}}, []string{"Birthday", "1", "edit text"}},
		{&FocusedElement{Role: ptr("textbox"), Name: ptr("Email"), AXState: AXState{Placeholder: ptr("name@example.com"), Required: true, InputType: "email"}}, []string{"Email", "name@example.com", "required", "email"}},
		{&FocusedElement{Role: ptr("textbox"), Name: ptr("Find"), AXState: AXState{Placeholder: ptr("Find")}}, []string{"Find", "edit text"}},
		// An unnamed, empty text field says "blank" after its role word
		// (TetraLogical: "edit text, blank"), and so does one named only by its
		// placeholder (Chromium's macOS title is empty); a labelled one, with
		// or without a placeholder, one with a value, and a password field
		// don't.
		{&FocusedElement{Role: ptr("textbox")}, []string{"edit text", "blank"}},
		{&FocusedElement{Role: ptr("textbox"), AXState: AXState{Required: true}}, []string{"required", "edit text", "blank"}},
		{&FocusedElement{Role: ptr("textbox"), AXState: AXState{InputType: "email"}}, []string{"email", "blank"}},
		{&FocusedElement{Role: ptr("searchbox")}, []string{"search text field", "blank"}},
		{&FocusedElement{Role: ptr("combobox"), AXState: AXState{Editable: true}}, []string{"list box pop-up", "combo box", "blank"}},
		{&FocusedElement{Role: ptr("textbox"), Value: ptr("Hi")}, []string{"Hi", "edit text"}},
		{&FocusedElement{Role: ptr("textbox"), AXState: AXState{Placeholder: ptr("Search")}}, []string{"Search", "edit text", "blank"}},
		{&FocusedElement{Role: ptr("textbox"), Name: ptr("Search dashboards"), NameSources: []NameSource{{From: "placeholder", Value: "Search dashboards"}}}, []string{"Search dashboards", "edit text", "blank"}},
		{&FocusedElement{Role: ptr("textbox"), Name: ptr("Search dashboards"), NameSources: []NameSource{{From: "aria-placeholder", Value: "Search dashboards"}}}, []string{"Search dashboards", "edit text", "blank"}},
		{&FocusedElement{Role: ptr("textbox"), Name: ptr("Search dashboards"), Value: ptr("q"), NameSources: []NameSource{{From: "placeholder", Value: "Search dashboards"}}}, []string{"Search dashboards", "q", "edit text"}},
		{&FocusedElement{Role: ptr("textbox"), Name: ptr("Email"), NameSources: []NameSource{{From: "labelfor", Value: "Email"}, {From: "placeholder", Value: "name@company.com", Superseded: true}}, AXState: AXState{Placeholder: ptr("name@company.com"), InputType: "email"}}, []string{"Email", "name@company.com", "email"}},
		{&FocusedElement{Role: ptr("textbox"), Name: ptr("Search"), NameSources: []NameSource{{From: "labelfor", Value: "Search"}, {From: "placeholder", Value: "Search", Superseded: true}}, AXState: AXState{Placeholder: ptr("Search")}}, []string{"Search", "edit text"}},
		{&FocusedElement{Role: ptr("textbox"), AXState: AXState{Protected: true, InputType: "password"}}, []string{"secure edit text"}},
		{&FocusedElement{Role: ptr("combobox"), AXState: AXState{Expanded: ptr(false), HasPopup: ptr("listbox")}}, []string{"list box pop-up", "collapsed", "combo box"}},
		// A multi-line field (a <textarea>, a textbox with
		// aria-multiline="true") is AppKit's AXTextArea, a "text entry area",
		// its value before its role as a single-line field's (real VoiceOver
		// with Chrome: "Message Hello, your scheduled export is ready. text
		// entry area").
		{&FocusedElement{Role: ptr("textbox"), Name: ptr("Notes"), Value: ptr("Hello"), AXState: AXState{Multiline: true}}, []string{"Notes", "Hello", "text entry area"}},
		{&FocusedElement{Role: ptr("textbox"), Name: ptr("Notes"), Value: ptr("Hello"), AXState: AXState{Multiline: true, Required: true}}, []string{"Notes", "Hello", "required", "text entry area"}},
		{&FocusedElement{Role: ptr("textbox"), Name: ptr("Notes"), AXState: AXState{Multiline: true}}, []string{"Notes", "text entry area"}},
		{&FocusedElement{Role: ptr("textbox"), Value: ptr("Hello"), AXState: AXState{Multiline: true}}, []string{"Hello", "text entry area"}},
		{&FocusedElement{Role: ptr("textbox"), AXState: AXState{Multiline: true}}, []string{"text entry area", "blank"}},
		{&FocusedElement{Role: ptr("textbox"), Name: ptr("Untitled"), Value: ptr("Audit walkthrough document"), NameSources: []NameSource{{From: "placeholder", Value: "Untitled"}}, AXState: AXState{Multiline: true, Placeholder: ptr("Untitled")}}, []string{"Untitled", "Audit walkthrough document", "text entry area"}},
		// role="textbox" aria-multiline="true" on a contenteditable.
		{&FocusedElement{Role: ptr("textbox"), Name: ptr("Comment"), Value: ptr("Looks good"), AXState: AXState{Multiline: true, Editable: true}}, []string{"Comment", "Looks good", "text entry area"}},
		// A single-line one stays "edit text"; aria-roledescription wins
		// over "text entry area", as a search field keeps its own word.
		{&FocusedElement{Role: ptr("textbox"), Name: ptr("Comment"), Value: ptr("Looks good"), AXState: AXState{Editable: true}}, []string{"Comment", "Looks good", "edit text"}},
		{&FocusedElement{Role: ptr("textbox"), Name: ptr("Notes"), AXState: AXState{Multiline: true, RoleDescription: ptr("Note editor")}}, []string{"Notes", "note editor"}},
		{&FocusedElement{Role: ptr("searchbox"), Name: ptr("Query"), AXState: AXState{Multiline: true}}, []string{"Query", "search text field"}},
		{&FocusedElement{Role: ptr("generic"), Name: ptr("")}, []string{}},
		{&FocusedElement{Role: ptr("radio"), Name: ptr("Desc"), AXState: AXState{Checked: ptr("false")}}, []string{"Desc", "unselected", "radio button"}},
		// Chromium's AXRoleDescription: its localized role descriptions by
		// input type and internal role, AppKit's for a few.
		{&FocusedElement{Role: ptr("textbox"), Name: ptr("Email"), AXState: AXState{InputType: "email"}}, []string{"Email", "email"}},
		{&FocusedElement{Role: ptr("textbox"), Name: ptr("Phone"), AXState: AXState{InputType: "tel"}}, []string{"Phone", "telephone"}},
		{&FocusedElement{Role: ptr("textbox"), Name: ptr("Site"), AXState: AXState{InputType: "url"}}, []string{"Site", "url"}},
		{&FocusedElement{Role: ptr("textbox"), Name: ptr("Code"), AXState: AXState{InputType: "number"}}, []string{"Code", "edit text"}},
		{&FocusedElement{Role: ptr("textbox"), Name: ptr("Mail"), AXState: AXState{InputType: "email", RoleDescription: ptr("address")}}, []string{"Mail", "address"}},
		{&FocusedElement{Role: ptr("button"), Name: ptr("Intro"), AXState: AXState{RoleDescription: ptr("Slide Deck")}}, []string{"Intro", "slide deck"}},
		{&FocusedElement{Role: ptr("searchbox"), Name: ptr("Find")}, []string{"Find", "search text field"}},
		// A separator (an <hr>) says its orientation, horizontal by default,
		// as TetraLogical heard Chrome; a splitter control (with a value)
		// doesn't.
		{&FocusedElement{Role: ptr("separator")}, []string{"horizontal splitter"}},
		{&FocusedElement{Role: ptr("separator"), AXState: AXState{Orientation: ptr("vertical")}}, []string{"vertical splitter"}},
		{&FocusedElement{Role: ptr("separator"), Name: ptr("Panes"), AXState: AXState{ValueMin: ptr(0.0), ValueMax: ptr(100.0)}}, []string{"Panes", "splitter"}},
		{&FocusedElement{Role: ptr("textbox"), ChromeRole: "Date", Name: ptr("Born")}, []string{"Born", "date picker"}},
		{&FocusedElement{Role: ptr("textbox"), ChromeRole: "DateTime", Name: ptr("At"), AXState: AXState{InputType: "datetime-local"}}, []string{"At", "local date and time picker"}},
		{&FocusedElement{Role: ptr("textbox"), ChromeRole: "DateTime", Name: ptr("Wk"), AXState: AXState{InputType: "week"}}, []string{"Wk", "week picker"}},
		{&FocusedElement{Role: ptr("textbox"), ChromeRole: "DateTime", Name: ptr("Mo"), AXState: AXState{InputType: "month"}}, []string{"Mo", "month picker"}},
		{&FocusedElement{Role: ptr("textbox"), ChromeRole: "DateTime", Name: ptr("Any")}, []string{"Any", "date and time picker"}},
		{&FocusedElement{Role: ptr("textbox"), ChromeRole: "InputTime", Name: ptr("Time")}, []string{"Time", "time field"}},
		// A native number input and an ARIA spinbutton are both kSpinButton
		// (AXIncrementor): "stepper", its value after its name.
		{&FocusedElement{Role: ptr("spinbutton"), Name: ptr("Qty"), Value: ptr("3"), AXState: AXState{InputType: "number"}}, []string{"Qty", "3", "stepper"}},
		{&FocusedElement{Role: ptr("spinbutton"), Name: ptr("Count"), Value: ptr("5")}, []string{"Count", "5", "stepper"}},
		{&FocusedElement{Role: ptr("button"), ChromeRole: "ColorWell", Name: ptr("Ink")}, []string{"Ink", "color well"}},
		{&FocusedElement{ChromeRole: "DescriptionList", Name: ptr("")}, []string{"definition list"}},
		{&FocusedElement{Role: ptr("tooltip"), Name: ptr("Tip")}, []string{"Tip", "tooltip"}},
		{&FocusedElement{Role: ptr("treegrid"), Name: ptr("Files")}, []string{"Files", "tree grid"}},
		{&FocusedElement{Role: ptr("tree"), Name: ptr("Files")}, []string{"Files", "outline"}},
		{&FocusedElement{Role: ptr("treeitem"), Name: ptr("a.go")}, []string{"a.go", "outline row"}},
		{&FocusedElement{Role: ptr("mark"), Name: ptr("")}, []string{"highlight"}},
		// TetraLogical (VoiceOver with Chrome 139, voHeardWords): a blockquote
		// says no word; a named <output> its value (its text) then "status",
		// not its name, an unnamed one its text alone; a titled <abbr> its
		// title, "group", its text; a named <video> its name, "group", an
		// unnamed one nothing. A labelled <optgroup> as focus enters it:
		// its label, "dimmed".
		{&FocusedElement{Role: ptr("blockquote"), Name: ptr("")}, []string{}},
		{&FocusedElement{Role: ptr("blockquote"), Name: ptr(""), Context: []ContextItem{{Role: "blockquote"}}}, []string{}},
		{&FocusedElement{Role: ptr("status"), Name: ptr("Total"), Text: ptr("42")}, []string{"42", "status"}},
		{&FocusedElement{Role: ptr("status"), Name: ptr(""), Text: ptr("42")}, []string{"42"}},
		{&FocusedElement{Role: ptr("generic"), ChromeRole: "Abbr", Name: ptr("World Health Organization"), Text: ptr("WHO")}, []string{"World Health Organization", "group", "WHO"}},
		// A focusable one is named from its contents, its title its
		// description: the title is still said first.
		{&FocusedElement{Role: ptr("generic"), ChromeRole: "Abbr", Name: ptr("WHO"), NameSources: []NameSource{{From: "contents", Value: "WHO"}}, Description: ptr("World Health Organization"), AXState: AXState{DescriptionFrom: "title"}, Text: ptr("WHO")}, []string{"World Health Organization", "group", "WHO"}},
		{&FocusedElement{Role: ptr("generic"), ChromeRole: "Abbr", Name: ptr(""), Text: ptr("WHO")}, []string{}},
		{&FocusedElement{Role: ptr("generic"), ChromeRole: "Abbr", Name: ptr("UN"), NameSources: []NameSource{{From: "contents", Value: "UN"}}, Text: ptr("UN")}, []string{"UN"}},
		{&FocusedElement{Role: ptr("generic"), ChromeRole: "Video", Name: ptr("Intro")}, []string{"Intro", "group"}},
		{&FocusedElement{Role: ptr("generic"), ChromeRole: "Video", Name: ptr("")}, []string{}},
		// TetraLogical: a named <audio> its name then "audio", an unnamed
		// <audio controls> a "group"; an <embed> and an <object> a "frame"
		// (not Chromium's "embedded object"); a named <canvas> an "image", an
		// unnamed one nothing (its fallback content is read in its place).
		{&FocusedElement{Role: ptr("generic"), ChromeRole: "Audio", Name: ptr("Podcast")}, []string{"Podcast", "audio"}},
		{&FocusedElement{Role: ptr("generic"), ChromeRole: "Audio", Name: ptr("")}, []string{"group"}},
		{&FocusedElement{Role: ptr("generic"), ChromeRole: "EmbeddedObject", Name: ptr("")}, []string{"frame"}},
		{&FocusedElement{Role: ptr("generic"), ChromeRole: "EmbeddedObject", Name: ptr("Player")}, []string{"Player", "frame"}},
		{&FocusedElement{Role: ptr("generic"), ChromeRole: "PluginObject", Name: ptr("Movie")}, []string{"Movie", "frame"}},
		{&FocusedElement{Role: ptr("generic"), ChromeRole: "Canvas", Name: ptr("Chart")}, []string{"Chart", "image"}},
		{&FocusedElement{Role: ptr("generic"), ChromeRole: "Canvas", Name: ptr("")}, []string{}},
		// A control in a named <audio>: its name and "audio" as focus enters it.
		{&FocusedElement{Role: ptr("button"), Name: ptr("play"), Context: []ContextItem{{Role: "generic", ChromeRole: "Audio", Name: "Podcast"}}}, []string{"Podcast", "audio", "play", "button"}},
		{&FocusedElement{Role: ptr("option"), Name: ptr("Apple"), Context: []ContextItem{{Role: "listbox", Name: "Food"}, {Role: "group", Name: "Fruit", NameFrom: "aria-label"}}}, []string{"Apple", "Fruit", "group"}},
		{&FocusedElement{Role: ptr("option"), Name: ptr("Leek"), Context: []ContextItem{{Role: "listbox", Name: "Food"}, {Role: "group", Name: "Veg", NameFrom: "attribute"}}}, []string{"Leek", "Veg", "group"}},
		// Chromium's IDS_AX_ROLE_CONTENT_DELETION, _INSERTION, _COMMENT,
		// _SUGGESTION.
		{&FocusedElement{Role: ptr("deletion"), Name: ptr("Old")}, []string{"Old", "deletion"}},
		{&FocusedElement{Role: ptr("insertion"), Name: ptr("")}, []string{"insertion"}},
		{&FocusedElement{Role: ptr("comment"), Name: ptr("Note")}, []string{"Note", "comment"}},
		{&FocusedElement{Role: ptr("suggestion"), Name: ptr("")}, []string{"suggestion"}},
		{&FocusedElement{Role: ptr("group"), Name: ptr(""), AXState: AXState{DetailsElement: true}}, []string{"group"}},
		{&FocusedElement{Role: ptr("group"), Name: ptr("Sort")}, []string{"Sort", "group"}},
		{&FocusedElement{Role: ptr("doc-footnote"), Name: ptr("")}, []string{"footnote"}},
		{&FocusedElement{Role: ptr("doc-toc"), Name: ptr("Contents")}, []string{"Contents", "table of contents"}},
		{&FocusedElement{Role: ptr("doc-chapter"), Name: ptr("One")}, []string{"One", "chapter"}},
		{&FocusedElement{Role: ptr("doc-noteref"), Name: ptr("1")}, []string{"1", "note reference"}},
		{&FocusedElement{Role: ptr("doc-backlink"), Name: ptr("Back")}, []string{"Back", "back link"}},
		// WAI-ARIA Graphics: Chromium's IDS_AX_ROLE_GRAPHICS_DOCUMENT, _OBJECT,
		// _SYMBOL, said named or not (a graphics-symbol is an AXImage, but
		// keeps its own word, not AppKit's "image").
		{&FocusedElement{Role: ptr("graphics-document"), Name: ptr("Sales chart")}, []string{"Sales chart", "graphics document"}},
		{&FocusedElement{Role: ptr("graphics-document"), Name: ptr("")}, []string{"graphics document"}},
		{&FocusedElement{Role: ptr("graphics-object"), Name: ptr("Bar")}, []string{"Bar", "graphics object"}},
		{&FocusedElement{Role: ptr("graphics-object"), Name: ptr("")}, []string{"graphics object"}},
		{&FocusedElement{Role: ptr("graphics-symbol"), Name: ptr("Star")}, []string{"Star", "graphics symbol"}},
		// A scoped <header> / <footer>: Chromium's IDS_AX_ROLE_SECTIONHEADER,
		// _SECTIONFOOTER, said named or not.
		{&FocusedElement{Role: ptr("sectionheader"), Name: ptr("")}, []string{"section header"}},
		{&FocusedElement{Role: ptr("sectionheader"), Name: ptr("Intro")}, []string{"Intro", "section header"}},
		{&FocusedElement{Role: ptr("sectionfooter"), Name: ptr("")}, []string{"section footer"}},
		{&FocusedElement{Role: ptr("sectionfooter"), Name: ptr("Meta")}, []string{"Meta", "section footer"}},
		// TetraLogical (VoiceOver with Chrome 139): a progress bar's value as a
		// percentage of its range, its value text as it is, an indeterminate
		// one's none; a meter's value before its name, none when
		// aria-labelledby names it; a term's number among its list's terms.
		{&FocusedElement{Role: ptr("progressbar"), Value: ptr("0.4000000059604645"), AXState: AXState{ValueMin: ptr(0.0), ValueMax: ptr(1.0)}}, []string{"40 percent", "progress indicator"}},
		{&FocusedElement{Role: ptr("progressbar"), Name: ptr("Upload"), Value: ptr("40"), AXState: AXState{ValueMin: ptr(0.0), ValueMax: ptr(200.0)}}, []string{"Upload", "20 percent", "progress indicator"}},
		{&FocusedElement{Role: ptr("progressbar"), Name: ptr("Upload"), Value: ptr("10"), AXState: AXState{ValueMin: ptr(5.0), ValueMax: ptr(20.0)}}, []string{"Upload", "33 percent", "progress indicator"}},
		{&FocusedElement{Role: ptr("progressbar"), Name: ptr("Upload"), Value: ptr("3"), AXState: AXState{ValueMin: ptr(0.0), ValueMax: ptr(10.0)}, Aria: map[string]string{"aria-valuetext": "Step 3"}}, []string{"Upload", "Step 3", "progress indicator"}},
		{&FocusedElement{Role: ptr("progressbar"), Name: ptr("Upload"), AXState: AXState{ValueMin: ptr(0.0), ValueMax: ptr(1.0)}}, []string{"Upload", "progress indicator"}},
		{&FocusedElement{Role: ptr("meter"), Name: ptr("Disk"), Value: ptr("0.6"), AXState: AXState{ValueMin: ptr(0.0), ValueMax: ptr(1.0)}}, []string{"0.6", "Disk", "level indicator"}},
		{&FocusedElement{Role: ptr("meter"), Name: ptr("Disk"), Value: ptr("0.6"), NameSources: []NameSource{{From: "aria-labelledby", Value: "Disk"}}}, []string{"Disk", "level indicator"}},
		{&FocusedElement{Role: ptr("term"), Name: ptr("Apple"), PosInSet: ptr(1), SetSize: ptr(3)}, []string{"Apple", "term", "1 of 3"}},
		// aria-keyshortcuts (AXKeyShortcutsValue), as written (VoiceOver's
		// punctuation level says its "+" later), last; also when the
		// description is the help tag, said as the hint instead.
		{&FocusedElement{Role: ptr("button"), Name: ptr("Save"), AXState: AXState{KeyShortcuts: ptr("Control+S")}}, []string{"Save", "button", "Control+S"}},
		{&FocusedElement{Role: ptr("treeitem"), Name: ptr("a.go"), PosInSet: ptr(1), SetSize: ptr(2), AXState: AXState{KeyShortcuts: ptr("Control+Shift+L")}}, []string{"a.go", "outline row", "1 of 2", "Control+Shift+L"}},
		{&FocusedElement{Role: ptr("button"), Name: ptr("Undo"), Description: ptr("Undo typing"), AXState: AXState{DescriptionFrom: "title", KeyShortcuts: ptr("Meta+Z")}}, []string{"Undo", "button", "Meta+Z"}},
	} {
		if got := Announce(c.fe, nil, ""); !reflect.DeepEqual(got, c.want) {
			t.Errorf("Announce(%s) = %q, want %q", deref(c.fe.Name), got, c.want)
		}
	}
	// The word VoiceOver says before a run's text: its role description, a
	// highlight's voHighlightWord; none for another role.
	for role, want := range map[string]string{"deletion": "deletion", "insertion": "insertion", "comment": "comment", "suggestion": "suggestion", "mark": voHighlightWord, "blockquote": "", "link": "", "": ""} {
		for _, lang := range []Language{LanguageEnUS, LanguageEnGB, ""} {
			if got := VoiceOverRunWord(lang, role); got != want {
				t.Errorf("VoiceOverRunWord(%q, %q) = %q, want %q", lang, role, got, want)
			}
		}
	}
	// In German, Chromium's German role descriptions (ax_strings_de.xtb); a
	// highlight's word is VoiceOver's, English.
	for role, want := range map[string]string{"deletion": "Löschen", "insertion": "Einfügen", "comment": "Kommentar", "suggestion": "Vorschlag", "mark": voHighlightWord, "link": ""} {
		if got := VoiceOverRunWord(LanguageDe, role); got != want {
			t.Errorf("VoiceOverRunWord(de, %q) = %q, want %q", role, got, want)
		}
	}
	// Focus entering one says no word for it.
	inRuns := &FocusedElement{Role: ptr("button"), Name: ptr("Reply"), Context: []ContextItem{{Role: "comment"}, {Role: "suggestion"}, {Role: "insertion"}, {Role: "deletion"}}}
	if got := Announce(inRuns, nil, ""); !reflect.DeepEqual(got, []string{"Reply", "button"}) {
		t.Errorf("Announce(button in a comment, a suggestion, …) = %q, want [\"Reply\" \"button\"]", got)
	}
	// Focus entering a figure with no name says nothing for it; a named
	// figure, or one with a figcaption, says "figure" (not the caption as a name).
	inFigure := &FocusedElement{Role: ptr("link"), Name: ptr("Cat"), Context: []ContextItem{{Role: "figure"}}}
	if got := Announce(inFigure, nil, ""); !reflect.DeepEqual(got, []string{"link", "Cat"}) {
		t.Errorf("Announce(link in an unnamed figure) = %q, want [\"link\" \"Cat\"]", got)
	}
	nvdaUnnamed := AnnounceNVDA(nil, nil, inFigure, nil)
	inFigure.Context[0].HasFigcaption = true
	if got := Announce(inFigure, nil, ""); !reflect.DeepEqual(got, []string{"figure", "link", "Cat"}) {
		t.Errorf("Announce(link in a figure with a figcaption) = %q, want [\"figure\" \"link\" \"Cat\"]", got)
	}
	if got := AnnounceNVDA(nil, nil, inFigure, nil); !reflect.DeepEqual(got, nvdaUnnamed) {
		t.Errorf("AnnounceNVDA(link in a figure with a figcaption) = %q, want %q: NVDA doesn't read the caption", got, nvdaUnnamed)
	}
	inFigure.Context[0] = ContextItem{Role: "figure", Name: "Pets"}
	if got := Announce(inFigure, nil, ""); !reflect.DeepEqual(got, []string{"Pets", "figure", "link", "Cat"}) {
		t.Errorf("Announce(link in a named figure) = %q, want [\"Pets\" \"figure\" \"link\" \"Cat\"]", got)
	}
	// NVDA doesn't word by the input type or a <details>.
	for _, st := range []AXState{{InputType: "email"}, {InputType: "tel"}, {DetailsElement: true}} {
		plain := &FocusedElement{Role: ptr("textbox"), Name: ptr("F")}
		typed := &FocusedElement{Role: ptr("textbox"), Name: ptr("F"), AXState: st}
		if got, want := AnnounceNVDA(nil, nil, typed, nil), AnnounceNVDA(nil, nil, plain, nil); !reflect.DeepEqual(got, want) {
			t.Errorf("AnnounceNVDA(%+v) = %q, want %q", st, got, want)
		}
	}
}

// Focus moving within the same group announces only the element, not the
// context it was already in; moving out to another landmark announces that.
func TestAnnounceContextDiff(t *testing.T) {
	prev := radioAsc()
	next := radioAsc()
	next.NodeID, next.Name, next.Checked, next.PosInSet, next.NVDAPosInSet = 8, ptr("Descending"), ptr("false"), ptr(2), 2
	if got, want := Announce(next, prev, ""), []string{"Descending", "unselected", "radio button", "2 of 2"}; !reflect.DeepEqual(got, want) {
		t.Errorf("same group = %q, want %q", got, want)
	}

	nav := &FocusedElement{Role: ptr("link"), Name: ptr("Home"), NodeID: 9,
		Context: []ContextItem{{Role: "navigation", Name: "Primary"}, {Role: "list", ListItems: 3}, {Role: "listitem"}}}
	if got, want := Announce(nav, prev, ""), []string{"list", "3 items", "link", "Home", "Primary", "navigation"}; !reflect.DeepEqual(got, want) {
		t.Errorf("into nav = %q, want %q", got, want)
	}
	// One item is "1 item"; an unknown count leaves "list" alone.
	nav.Context[1].ListItems = 1
	if got, want := Announce(nav, prev, ""), []string{"list", "1 item", "link", "Home", "Primary", "navigation"}; !reflect.DeepEqual(got, want) {
		t.Errorf("into one-item list = %q, want %q", got, want)
	}
	nav.Context[1].ListItems = 0
	if got, want := Announce(nav, prev, ""), []string{"list", "link", "Home", "Primary", "navigation"}; !reflect.DeepEqual(got, want) {
		t.Errorf("into list of unknown size = %q, want %q", got, want)
	}
	// NVDA's focus speech has no list item counts.
	nvdaBefore := AnnounceNVDA(nil, nil, nav, prev)
	nav.Context[1].ListItems = 3
	if got := AnnounceNVDA(nil, nil, nav, prev); !reflect.DeepEqual(got, nvdaBefore) {
		t.Errorf("NVDA into nav = %q, want %q (no count)", got, nvdaBefore)
	}

	// Into a menu, VoiceOver with Chrome says the item first with its "N of
	// M", then the menu's role and name, and no count of menu items (real
	// VoiceOver, macOS 26.7.3 and 27.2.1: "Rename menu item (1 of 3) menu
	// Actions"). Other containers entered are still said first; a landmark after.
	item := &FocusedElement{Role: ptr("menuitem"), Name: ptr("Rename"), NodeID: 20, PosInSet: ptr(1), SetSize: ptr(3),
		Context: []ContextItem{{Role: "navigation", Name: "Primary"}, {Role: "menu", Name: "Actions"}}}
	if got, want := Announce(item, prev, ""), []string{"Rename", "menu item", "1 of 3", "menu", "Actions", "Primary", "navigation"}; !reflect.DeepEqual(got, want) {
		t.Errorf("into menu = %q, want %q", got, want)
	}
	// A dialog's menu named like the dialog: the dialog first, the menu
	// after its first item ("Export to CSV menu item (1 of 2) menu Revenue
	// by region").
	export := &FocusedElement{Role: ptr("menuitem"), Name: ptr("Export to CSV"), NodeID: 23, PosInSet: ptr(1), SetSize: ptr(2),
		Context: []ContextItem{{Role: "dialog", Name: "Revenue by region"}, {Role: "menu", Name: "Revenue by region"}}}
	if got, want := Announce(export, prev, ""), []string{"Revenue by region", "dialog", "Export to CSV", "menu item", "1 of 2", "menu", "Revenue by region"}; !reflect.DeepEqual(got, want) {
		t.Errorf("into dialog's menu = %q, want %q", got, want)
	}
	// A menu bar and its menu, entered at once: the innermost first.
	sub := &FocusedElement{Role: ptr("menuitem"), Name: ptr("Open"), NodeID: 21, PosInSet: ptr(1), SetSize: ptr(1),
		Context: []ContextItem{{Role: "menubar", Name: "Main"}, {Role: "menu"}}}
	if got, want := Announce(sub, prev, ""), []string{"Open", "menu item", "1 of 1", "menu", "menu bar", "Main"}; !reflect.DeepEqual(got, want) {
		t.Errorf("into menu bar and menu = %q, want %q", got, want)
	}
	// Moving within the menu says no menu, and the item's position.
	next2 := &FocusedElement{Role: ptr("menuitem"), Name: ptr("Duplicate"), NodeID: 22, PosInSet: ptr(2), SetSize: ptr(3), Context: item.Context}
	if got, want := Announce(next2, item, ""), []string{"Duplicate", "menu item", "2 of 3"}; !reflect.DeepEqual(got, want) {
		t.Errorf("within menu = %q, want %q", got, want)
	}
}

// A focused control's checked, pressed or expanded state changing says the
// control again, as recorded with real VoiceOver (macOS 27.2.1) and Chrome:
// a checked or pressed change (NSAccessibilityValueChangedNotification) its
// new state word, name and role; an expanded change
// (kAXExpandedChangedNotification) the control as on focus, without its
// context. A checkbox's "mixed", a radio button and a menu item checkbox or
// radio get the same value change from Chromium and are taken to say the
// same (not recorded). Other unmeasured cases keep the bare state word.
func TestVoiceOverSaysControlAgain(t *testing.T) {
	ctx := []ContextItem{{Role: "form", Name: "Settings"}}
	for _, c := range []struct {
		name        string
		role        string
		chrome      string
		lang        Language
		before, cur AXState
		want        []string
	}{
		{"aria-pressed false to true", "button", "", "", AXState{Pressed: ptr("false")}, AXState{Pressed: ptr("true")}, []string{"selected", "Bold", "toggle button"}},
		{"aria-pressed true to false", "button", "", "", AXState{Pressed: ptr("true")}, AXState{Pressed: ptr("false")}, []string{"Bold", "toggle button"}},
		{"switch on", "switch", "", "", AXState{Checked: ptr("false")}, AXState{Checked: ptr("true")}, []string{"on", "Bold", "switch"}},
		{"switch off", "switch", "", "", AXState{Checked: ptr("true")}, AXState{Checked: ptr("false")}, []string{"off", "Bold", "switch"}},
		{"checkbox checked", "checkbox", "", "", AXState{Checked: ptr("false")}, AXState{Checked: ptr("true")}, []string{"checked", "Bold", "checkbox"}},
		{"checkbox unchecked", "checkbox", "", "", AXState{Checked: ptr("true")}, AXState{Checked: ptr("false")}, []string{"unchecked", "Bold", "checkbox"}},
		{"checkbox ticked en-GB", "checkbox", "", LanguageEnGB, AXState{Checked: ptr("false")}, AXState{Checked: ptr("true")}, []string{"ticked", "Bold", "tick box"}},
		{"checkbox unticked en-GB", "checkbox", "", LanguageEnGB, AXState{Checked: ptr("true")}, AXState{Checked: ptr("false")}, []string{"unticked", "Bold", "tick box"}},
		{"expanded", "button", "", "", AXState{Expanded: ptr(false)}, AXState{Expanded: ptr(true)}, []string{"Bold", "expanded", "button"}},
		{"collapsed", "button", "", "", AXState{Expanded: ptr(true)}, AXState{Expanded: ptr(false)}, []string{"Bold", "collapsed", "button"}},
		{"summary expanded", "button", "DisclosureTriangle", "", AXState{Expanded: ptr(false)}, AXState{Expanded: ptr(true)}, []string{"Bold", "expanded", "summary"}},
		// aria-expanded="true" given (EXPANDED); "false" given posts nothing
		// Chromium watches, and keeps its word.
		{"expanded given", "button", "", "", AXState{}, AXState{Expanded: ptr(true)}, []string{"Bold", "expanded", "button"}},
		{"collapsed given", "button", "", "", AXState{}, AXState{Expanded: ptr(false)}, []string{"collapsed"}},
		// A checked change with another notified one: the rest follows.
		{"checked and invalid", "checkbox", "", "", AXState{Checked: ptr("false")}, AXState{Checked: ptr("true"), Invalid: ptr("true")}, []string{"checked", "Bold", "checkbox", "invalid data"}},
		// The same notification from Chromium (not recorded, medium-low
		// confidence): "mixed" (Blink reads it as false on a switch, radio and
		// menu item radio), a radio button, a menu item checkbox or
		// radio say the control again too.
		{"mixed", "checkbox", "", "", AXState{Checked: ptr("false")}, AXState{Checked: ptr("mixed")}, []string{"mixed", "Bold", "checkbox"}},
		{"from mixed", "checkbox", "", "", AXState{Checked: ptr("mixed")}, AXState{Checked: ptr("true")}, []string{"checked", "Bold", "checkbox"}},
		{"menu item checkbox mixed", "menuitemcheckbox", "", "", AXState{Checked: ptr("true")}, AXState{Checked: ptr("mixed")}, []string{"mixed", "Bold", "menu item"}},
		{"radio", "radio", "", "", AXState{Checked: ptr("false")}, AXState{Checked: ptr("true")}, []string{"selected", "Bold", "radio button"}},
		{"radio unchecked", "radio", "", "", AXState{Checked: ptr("true")}, AXState{Checked: ptr("false")}, []string{"unselected", "Bold", "radio button"}},
		{"menu item checkbox", "menuitemcheckbox", "", "", AXState{Checked: ptr("false")}, AXState{Checked: ptr("true")}, []string{"checked", "Bold", "menu item"}},
		{"menu item checkbox unchecked", "menuitemcheckbox", "", "", AXState{Checked: ptr("true")}, AXState{Checked: ptr("false")}, []string{"unchecked", "Bold", "menu item"}},
		{"menu item radio", "menuitemradio", "", "", AXState{Checked: ptr("false")}, AXState{Checked: ptr("true")}, []string{"selected", "Bold", "menu item"}},
		{"menu item radio unchecked", "menuitemradio", "", "", AXState{Checked: ptr("true")}, AXState{Checked: ptr("false")}, []string{"Bold", "menu item"}},
		// Not measured: the bare state word, as before.
		{"toggle button mixed", "button", "", "", AXState{Pressed: ptr("false")}, AXState{Pressed: ptr("mixed")}, []string{"mixed"}},
		{"tree item", "treeitem", "", "", AXState{Expanded: ptr(false)}, AXState{Expanded: ptr(true)}, []string{"expanded"}},
		{"row", "row", "", "", AXState{Expanded: ptr(false)}, AXState{Expanded: ptr(true)}, []string{"expanded"}},
		{"invalid", "checkbox", "", "", AXState{Checked: ptr("true")}, AXState{Checked: ptr("true"), Invalid: ptr("true")}, []string{"invalid data"}},
		// A radio button is a control (AXInvalid listed): its checked
		// change goes on with "invalid data".
		{"radio checked and invalid", "radio", "", "", AXState{Checked: ptr("false")}, AXState{Checked: ptr("true"), Invalid: ptr("true")}, []string{"selected", "Bold", "radio button", "invalid data"}},
	} {
		fe := func(st AXState) *FocusedElement {
			return &FocusedElement{Role: ptr(c.role), ChromeRole: c.chrome, Name: ptr("Bold"), NodeID: 7, AXState: st, Context: ctx}
		}
		if got := Announce(fe(c.cur), fe(c.before), c.lang); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s = %q, want %q", c.name, got, c.want)
		}
	}
	// At Low (AppleVis) a radio button checked in place says no selection
	// state, but its other states; its own Medium says it again. A checkbox
	// keeps its state.
	low := VoiceOverOptions{SpeechVerbosity: VoiceOverSpeechVerbosityLow}
	medium := VoiceOverOptions{SpeechVerbosity: VoiceOverSpeechVerbosityLow, Controls: map[string]VoiceOverControlSetting{
		VoiceOverControlRadioButton: {Verbosity: VoiceOverControlMedium}}}
	for _, c := range []struct {
		name        string
		role        string
		o           VoiceOverOptions
		before, cur AXState
		want        []string
	}{
		{"radio at Low", "radio", low, AXState{Checked: ptr("false")}, AXState{Checked: ptr("true")}, []string{"Bold", "radio button"}},
		{"radio unchecked at Low", "radio", low, AXState{Checked: ptr("true")}, AXState{Checked: ptr("false")}, []string{"Bold", "radio button"}},
		{"radio checked and invalid at Low", "radio", low, AXState{Checked: ptr("false")}, AXState{Checked: ptr("true"), Invalid: ptr("true")}, []string{"Bold", "radio button", "invalid data"}},
		{"radio at Medium, default Low", "radio", medium, AXState{Checked: ptr("false")}, AXState{Checked: ptr("true")}, []string{"selected", "Bold", "radio button"}},
		{"checkbox at Low", "checkbox", low, AXState{Checked: ptr("false")}, AXState{Checked: ptr("true")}, []string{"checked", "Bold", "checkbox"}},
	} {
		fe := func(st AXState) *FocusedElement {
			return &FocusedElement{Role: ptr(c.role), Name: ptr("Bold"), NodeID: 7, AXState: st, Context: ctx}
		}
		if got := AnnounceWith(fe(c.cur), fe(c.before), "", c.o); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s = %q, want %q", c.name, got, c.want)
		}
	}
}

// At an effective level of Low (the radio button control's own, else the
// default speech verbosity) VoiceOver leaves out a radio button's
// "selected" / "unselected" (AppleVis, "Radio Button Status on Mac with Low
// Verbosity"), on focus and on the VoiceOver cursor, keeping its name, role,
// position, description and other states. Medium and High keep it, and
// NVDA's speech doesn't change.
func TestAnnounceVoiceOverLowRadio(t *testing.T) {
	express := func(checked string) *FocusedElement {
		return &FocusedElement{Role: ptr("radio"), Name: ptr("Express"), NodeID: 4, PosInSet: ptr(1), SetSize: ptr(3), NVDAPosInSet: 1, NVDASetSize: 3,
			Description: ptr("Next day"), AXState: AXState{Checked: ptr(checked), Required: true, Invalid: ptr("true"), Disabled: true}}
	}
	controls := func(l VoiceOverControlLevel) map[string]VoiceOverControlSetting {
		return map[string]VoiceOverControlSetting{VoiceOverControlRadioButton: {Verbosity: l}}
	}
	for _, c := range []struct {
		name    string
		checked string
		o       VoiceOverOptions
		state   bool
	}{
		{"default High", "true", VoiceOverOptions{}, true},
		{"default Medium", "true", VoiceOverOptions{SpeechVerbosity: VoiceOverSpeechVerbosityMedium}, true},
		{"default Low", "true", VoiceOverOptions{SpeechVerbosity: VoiceOverSpeechVerbosityLow}, false},
		{"default Low, unchecked", "false", VoiceOverOptions{SpeechVerbosity: VoiceOverSpeechVerbosityLow}, false},
		{"default Low, cursor", "true", VoiceOverOptions{SpeechVerbosity: VoiceOverSpeechVerbosityLow, Cursor: true}, false},
		{"default Low, control Default", "true", VoiceOverOptions{SpeechVerbosity: VoiceOverSpeechVerbosityLow, Controls: controls(VoiceOverControlDefault)}, false},
		{"default Low, control Medium", "true", VoiceOverOptions{SpeechVerbosity: VoiceOverSpeechVerbosityLow, Controls: controls(VoiceOverControlMedium)}, true},
		{"default Low, control High", "true", VoiceOverOptions{SpeechVerbosity: VoiceOverSpeechVerbosityLow, Controls: controls(VoiceOverControlHigh)}, true},
		{"default High, control Low", "false", VoiceOverOptions{Controls: controls(VoiceOverControlLow)}, false},
	} {
		got := AnnounceWith(express(c.checked), nil, "", c.o)
		word := map[string]string{"true": "selected", "false": "unselected"}[c.checked]
		want := []string{"Express", word, "required", "invalid data", "dimmed", "radio button", "1 of 3", "Next day"}
		if !c.state {
			want = slices.Delete(want, 1, 2)
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s = %q, want %q", c.name, got, want)
		}
	}
	// NVDA hears the same whatever VoiceOver's levels.
	low := VoiceOverOptions{SpeechVerbosity: VoiceOverSpeechVerbosityLow}
	if got, want := AnnounceEachSinceWith(express("true"), nil, express("true"), nil, "", low, nil, nil), AnnounceAll(express("true"), nil, "", nil, nil); !reflect.DeepEqual(NVDASaid(got), NVDASaid(want)) {
		t.Errorf("NVDA at VoiceOver's Low = %q, want %q", NVDASaid(got), NVDASaid(want))
	}
}

// Focus staying on the same element announces only what changed (a checked
// state says the control again), and nothing when nothing did.
func TestAnnounceSameElement(t *testing.T) {
	before := &FocusedElement{Role: ptr("checkbox"), Name: ptr("Agree"), NodeID: 3,
		AXState: AXState{Checked: ptr("false"), Required: true, Invalid: ptr("true")}}
	after := &FocusedElement{Role: ptr("checkbox"), Name: ptr("Agree"), NodeID: 3,
		AXState: AXState{Checked: ptr("true"), Required: true}}
	if got, want := Announce(after, before, LanguageEnGB), []string{"ticked", "Agree", "tick box"}; !reflect.DeepEqual(got, want) {
		t.Errorf("toggled = %q, want %q", got, want)
	}
	if got := Announce(after, after, ""); len(got) != 0 {
		t.Errorf("unchanged = %q, want nothing", got)
	}
	// A radio button and a menu item checkbox checked in place: the
	// control again, without its position (inferred from Chromium).
	radio := func(c string) *FocusedElement {
		return &FocusedElement{Role: ptr("radio"), Name: ptr("Express"), NodeID: 8, PosInSet: ptr(2), SetSize: ptr(3),
			Context: []ContextItem{{Role: "radiogroup", Name: "Shipping"}}, AXState: AXState{Checked: ptr(c)}}
	}
	if got, want := Announce(radio("true"), radio("false"), ""), []string{"selected", "Express", "radio button"}; !reflect.DeepEqual(got, want) {
		t.Errorf("radio checked = %q, want %q", got, want)
	}
	grid := func(c string) *FocusedElement {
		return &FocusedElement{Role: ptr("menuitemcheckbox"), Name: ptr("Show grid"), NodeID: 9, PosInSet: ptr(1), SetSize: ptr(2),
			Context: []ContextItem{{Role: "menu", Name: "View"}}, AXState: AXState{Checked: ptr(c)}}
	}
	if got, want := Announce(grid("true"), grid("false"), ""), []string{"checked", "Show grid", "menu item"}; !reflect.DeepEqual(got, want) {
		t.Errorf("menu item checkbox checked = %q, want %q", got, want)
	}

	// An editable field's value isn't re-read: VoiceOver echoes its keys
	// instead (the session's VoiceOver echo). A read-only one's and a
	// slider's are spoken.
	typed := &FocusedElement{Role: ptr("textbox"), Name: ptr("Email"), NodeID: 4, Value: ptr("a@b")}
	empty := &FocusedElement{Role: ptr("textbox"), Name: ptr("Email"), NodeID: 4}
	if got := Announce(typed, empty, ""); len(got) != 0 {
		t.Errorf("typed = %q, want nothing", got)
	}
	// Nor is the placeholder disappearing as the first character goes in,
	// or coming back when the field is cleared.
	ph := AXState{Placeholder: ptr("MM/DD/YYYY")}
	first := &FocusedElement{Role: ptr("textbox"), Name: ptr("Birthday"), NodeID: 6, Value: ptr("1"), AXState: ph}
	blank := &FocusedElement{Role: ptr("textbox"), Name: ptr("Birthday"), NodeID: 6, AXState: ph}
	if got := Announce(first, blank, ""); len(got) != 0 {
		t.Errorf("typed over placeholder = %q, want nothing", got)
	}
	if got := Announce(blank, first, ""); len(got) != 0 {
		t.Errorf("cleared to placeholder = %q, want nothing", got)
	}
	typed.ReadOnly, empty.ReadOnly = true, true
	if got, want := Announce(typed, empty, ""), []string{"a@b"}; !reflect.DeepEqual(got, want) {
		t.Errorf("read-only changed = %q, want %q", got, want)
	}
	slid := &FocusedElement{Role: ptr("slider"), Name: ptr("Volume"), NodeID: 5, Value: ptr("6")}
	was := &FocusedElement{Role: ptr("slider"), Name: ptr("Volume"), NodeID: 5, Value: ptr("5")}
	if got, want := Announce(slid, was, ""), []string{"6"}; !reflect.DeepEqual(got, want) {
		t.Errorf("slider = %q, want %q", got, want)
	}
	// A progress bar's new value as a percentage of its range; NVDA's is
	// its value as Chromium gives it.
	rng := AXState{ValueMin: ptr(0.0), ValueMax: ptr(200.0)}
	grown := &FocusedElement{Role: ptr("progressbar"), Name: ptr("Upload"), NodeID: 7, Value: ptr("100"), AXState: rng}
	small := &FocusedElement{Role: ptr("progressbar"), Name: ptr("Upload"), NodeID: 7, Value: ptr("40"), AXState: rng}
	if got, want := Announce(grown, small, ""), []string{"50 percent"}; !reflect.DeepEqual(got, want) {
		t.Errorf("progress bar = %q, want %q", got, want)
	}
	if got := AnnounceNVDA(nil, nil, grown, small); slices.ContainsFunc(got, func(s string) bool { return strings.Contains(s, "percent") }) {
		t.Errorf("NVDA progress bar = %q, want no VoiceOver percentage", got)
	}
}

// VoiceOver reads a tree's items as an outline's rows, as measured with
// real VoiceOver and Chrome on Folders > Sales (Q1, Q2), Marketing (Ads,
// Events), Finance: expanding or collapsing says "row N expanded" (N among
// the visible rows), a top-level item's position is of the visible rows, a
// nested item has none, the tree and its groups aren't said, and a move to
// an ancestor item says nothing. NVDA's speech is unchanged.
func TestAnnounceOutlineRows(t *testing.T) {
	folders := ContextItem{Role: "tree", Name: "Folders", NodeID: 1}
	main := ContextItem{Role: "main", NodeID: 2}
	item := func(id int, name string, pos, size int, expanded *bool, row, rows int, ctx ...ContextItem) *FocusedElement {
		fe := &FocusedElement{Role: ptr("treeitem"), Name: ptr(name), NodeID: id, PosInSet: ptr(pos), SetSize: ptr(size),
			AXState: AXState{Expanded: expanded, Selected: ptr(false)}, VoiceOverRow: row, VoiceOverTreeRows: rows,
			Context: ctx}
		return fe
	}
	button := &FocusedElement{Role: ptr("button"), Name: ptr("Before"), NodeID: 9, Context: []ContextItem{main}}
	salesItem := ContextItem{Role: "treeitem", Name: "Sales", NodeID: 10}
	group := ContextItem{Role: "group", NodeID: 11}
	salesClosed := item(10, "Sales", 1, 3, ptr(false), 1, 3, main, folders)
	salesOpen := item(10, "Sales", 1, 3, ptr(true), 1, 5, main, folders)
	q1 := item(12, "Q1", 1, 2, nil, 2, 5, main, folders, salesItem, group)
	q2 := item(13, "Q2", 2, 2, nil, 3, 5, main, folders, salesItem, group)
	mktClosed := item(20, "Marketing", 2, 3, ptr(false), 4, 5, main, folders)
	mktOpen := item(20, "Marketing", 2, 3, ptr(true), 4, 7, main, folders)
	for _, c := range []struct {
		name      string
		cur, prev *FocusedElement
		want      []string
	}{
		{"focus Sales", salesClosed, button, []string{"Sales", "collapsed", "outline row", "1 of 3"}},
		{"expand Sales", salesOpen, salesClosed, []string{"row 1 expanded"}},
		{"focus Q1", q1, salesOpen, []string{"Q1", "outline row"}},
		{"focus Q2", q2, q1, []string{"Q2", "outline row"}},
		{"back to Sales from Q2", salesOpen, q2, []string{}},
		// The same key press collapsing Sales and moving focus to it: the
		// row notification is still posted.
		{"collapse Sales from Q1", salesClosed, item(12, "Q1", 1, 2, nil, 2, 5, main, folders, ContextItem{Role: "treeitem", Name: "Sales", NodeID: 10, State: AXState{Expanded: ptr(true)}}, group), []string{"row 1 collapsed"}},
		{"focus Marketing", mktClosed, salesOpen, []string{"Marketing", "collapsed", "outline row", "2 of 5"}},
		{"expand Marketing", mktOpen, mktClosed, []string{"row 4 expanded"}},
		{"collapse Marketing", mktClosed, mktOpen, []string{"row 4 collapsed"}},
		{"Sales from Marketing", salesOpen, mktClosed, []string{"Sales", "expanded", "outline row", "1 of 5"}},
		{"collapse Sales", salesClosed, salesOpen, []string{"row 1 collapsed"}},
		// Entering from outside the tree, the landmark around it is said,
		// the tree isn't.
		{"from the page", salesClosed, nil, []string{"Sales", "collapsed", "outline row", "1 of 3", "main"}},
		// An item with aria-setsize keeps Chromium's numbers.
		{"aria-setsize", func() *FocusedElement {
			f := item(20, "Marketing", 2, 9, ptr(false), 4, 5, main, folders)
			f.Aria = map[string]string{"aria-setsize": "9"}
			return f
		}(), salesOpen, []string{"Marketing", "collapsed", "outline row", "2 of 9"}},
	} {
		if got := Announce(c.cur, c.prev, ""); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s = %q, want %q", c.name, got, c.want)
		}
	}
	if got := VoiceOverHint(salesOpen, q2, ""); got != nil {
		t.Errorf("hint back to Sales = %q, want none", got)
	}

	// Without a row number (not a tree item or a row of a treegrid, grid or table), expanding is
	// the state word alone, as before.
	disclosure := func(open bool) *FocusedElement {
		return &FocusedElement{Role: ptr("button"), Name: ptr("More"), NodeID: 30, AXState: AXState{Expanded: ptr(open)}}
	}
	if got, want := Announce(disclosure(true), disclosure(false), ""), []string{"More", "expanded", "button"}; !reflect.DeepEqual(got, want) {
		t.Errorf("button expanded = %q, want %q", got, want)
	}
	// A treegrid row says its row number too; its focus speech is as before.
	row := func(open bool) *FocusedElement {
		return &FocusedElement{Role: ptr("row"), Name: ptr("src"), NodeID: 31, VoiceOverRow: 2,
			Context: []ContextItem{{Role: "treegrid", Name: "Files", NodeID: 3}}, AXState: AXState{Expanded: ptr(open)}}
	}
	if got, want := Announce(row(true), row(false), ""), []string{"row 2 expanded"}; !reflect.DeepEqual(got, want) {
		t.Errorf("treegrid row expanded = %q, want %q", got, want)
	}

	// NVDA says the state change and the context as it did.
	if got := AnnounceNVDA(nil, nil, salesOpen, salesClosed); !slices.Contains(got, "expanded") {
		t.Errorf("NVDA expand Sales = %q, want expanded", got)
	}
	if got := AnnounceNVDA(nil, nil, salesOpen, q2); len(got) == 0 {
		t.Errorf("NVDA back to Sales = %q, want speech", got)
	}
}

// Focus staying on the same element: VoiceOver says only the changes
// Chromium on macOS posts it a notification for (checked, pressed, expanded,
// invalid, value, name), nothing for disabled, aria-current, aria-haspopup,
// required, visited or aria-selected. A selection toggling in place in a
// multi-selectable container (not a grid) re-reads the item in full.
func TestAnnounceUnnotifiedChanges(t *testing.T) {
	for _, c := range []struct {
		name         string
		before, cur  AXState
		role, chrome string
		want         []string
	}{
		{"disabled", AXState{}, AXState{Disabled: true}, "button", "", nil},
		{"enabled", AXState{Disabled: true}, AXState{}, "button", "", nil},
		{"aria-current", AXState{}, AXState{Current: ptr("page")}, "link", "", nil},
		{"aria-haspopup", AXState{}, AXState{HasPopup: ptr("menu")}, "button", "", nil},
		{"aria-haspopup on a combo box", AXState{}, AXState{HasPopup: ptr("dialog")}, "combobox", "", nil},
		{"required", AXState{}, AXState{Required: true}, "textbox", "", nil},
		{"visited", AXState{}, AXState{Visited: true}, "link", "", nil},
		{"tab selected", AXState{Selected: ptr(false)}, AXState{Selected: ptr(true)}, "tab", "", nil},
		{"checked and disabled", AXState{Checked: ptr("false")}, AXState{Checked: ptr("true"), Disabled: true}, "checkbox", "", []string{"checked", "Thing", "checkbox"}},
		// Expanding reads the control again, as on focus, aria-current
		// and all.
		{"expanded and current", AXState{Expanded: ptr(false)}, AXState{Expanded: ptr(true), Current: ptr("true")}, "button", "", []string{"Thing", "current", "expanded", "button"}},
		{"invalid and required", AXState{}, AXState{Invalid: ptr("true"), Required: true}, "textbox", "", []string{"invalid data"}},
		// Chromium lists AXInvalid only for a control (ui::IsControl): an
		// invalid change elsewhere says nothing; a <select> says it.
		{"link invalid", AXState{}, AXState{Invalid: ptr("true")}, "link", "", nil},
		{"radio group invalid", AXState{}, AXState{Invalid: ptr("true"), Required: true}, "radiogroup", "", nil},
		{"group invalid", AXState{}, AXState{Invalid: ptr("true")}, "group", "", nil},
		{"grid cell invalid", AXState{}, AXState{Invalid: ptr("true")}, "gridcell", "", nil},
		{"select invalid", AXState{SelectElement: true}, AXState{SelectElement: true, Invalid: ptr("true")}, "combobox", "", []string{"invalid data"}},
		{"pressed", AXState{Pressed: ptr("false")}, AXState{Pressed: ptr("true")}, "button", "", []string{"selected", "Thing", "toggle button"}},
		{"radio checked and disabled", AXState{Checked: ptr("false")}, AXState{Checked: ptr("true"), Disabled: true}, "radio", "", []string{"selected", "Thing", "radio button"}},
		// An option's checked change goes to its container (Chromium's
		// FireSelectedChildrenChangedNotification), not as a value change.
		{"option checked", AXState{Checked: ptr("false")}, AXState{Checked: ptr("true")}, "option", "", []string{"checked"}},
	} {
		fe := func(st AXState) *FocusedElement {
			return &FocusedElement{Role: ptr(c.role), ChromeRole: c.chrome, Name: ptr("Thing"), NodeID: 4, AXState: st}
		}
		if got := Announce(fe(c.cur), fe(c.before), ""); !reflect.DeepEqual(got, c.want) && (len(got) != 0 || len(c.want) != 0) {
			t.Errorf("%s = %q, want %q", c.name, got, c.want)
		}
	}

	// A focused option (roving tabindex) of a list box.
	pears := func(selected, multi bool) *FocusedElement {
		return &FocusedElement{Role: ptr("option"), Name: ptr("Pears"), NodeID: 12, PosInSet: ptr(2), SetSize: ptr(3),
			Context: []ContextItem{{Role: "main"}, {Role: "listbox", Name: "Fruit", State: AXState{Multiselectable: multi}}},
			AXState: AXState{Selected: ptr(selected)}}
	}
	if got, want := Announce(pears(true, true), pears(false, true), ""), []string{"Pears", "selected", "2 of 3"}; !reflect.DeepEqual(got, want) {
		t.Errorf("multi-select, selected = %q, want %q", got, want)
	}
	if got, want := Announce(pears(false, true), pears(true, true), ""), []string{"Pears", "2 of 3"}; !reflect.DeepEqual(got, want) {
		t.Errorf("multi-select, deselected = %q, want %q", got, want)
	}
	if got := Announce(pears(true, false), pears(false, false), ""); len(got) != 0 {
		t.Errorf("single-select, selected = %q, want nothing", got)
	}
	if got := Announce(pears(true, true), pears(true, true), ""); len(got) != 0 {
		t.Errorf("multi-select, unchanged = %q, want nothing", got)
	}

	// An active descendant: the same, unless it moved too.
	lb := func(multi bool, ad *ActiveDescendant) *FocusedElement {
		return &FocusedElement{Role: ptr("listbox"), Name: ptr("Fruit"), NodeID: 10, AXState: AXState{Multiselectable: multi}, ActiveDescendant: ad}
	}
	opt := func(id int, name string, selected bool) *ActiveDescendant {
		return &ActiveDescendant{Role: ptr("option"), Name: ptr(name), NodeID: id, AXState: AXState{Selected: ptr(selected)}, PosInSet: ptr(id - 10), SetSize: ptr(3)}
	}
	if got, want := Announce(lb(true, opt(12, "Pears", true)), lb(true, opt(12, "Pears", false)), ""), []string{"Pears", "selected", "2 of 3"}; !reflect.DeepEqual(got, want) {
		t.Errorf("active descendant, multi-select = %q, want %q", got, want)
	}
	if got := Announce(lb(false, opt(12, "Pears", true)), lb(false, opt(12, "Pears", false)), ""); len(got) != 0 {
		t.Errorf("active descendant, single-select = %q, want nothing", got)
	}
	if got, want := Announce(lb(true, opt(12, "Pears", true)), lb(true, opt(11, "Apples", false)), ""), []string{"Pears", "selected", "2 of 3"}; !reflect.DeepEqual(got, want) {
		t.Errorf("active descendant moved = %q, want %q", got, want)
	}

	// A tree item of a multi-selectable tree is re-read; a grid cell of a
	// multi-selectable grid isn't (Chromium posts SelectedRowsChanged).
	item := func(role, container string, selected bool) *FocusedElement {
		return &FocusedElement{Role: ptr(role), Name: ptr("Docs"), NodeID: 30,
			Context: []ContextItem{{Role: container, State: AXState{Multiselectable: true}}},
			AXState: AXState{Selected: ptr(selected)}}
	}
	if got, want := Announce(item("treeitem", "tree", true), item("treeitem", "tree", false), ""), []string{"Docs", "selected", "outline row"}; !reflect.DeepEqual(got, want) {
		t.Errorf("multi-select tree = %q, want %q", got, want)
	}
	if got := Announce(item("gridcell", "grid", true), item("gridcell", "grid", false), ""); len(got) != 0 {
		t.Errorf("multi-select grid = %q, want nothing", got)
	}

	// A disabled focus has no selection container: nothing is re-read.
	dis := func(selected bool) *FocusedElement {
		f := pears(selected, true)
		f.Disabled = true
		return f
	}
	if got := Announce(dis(true), dis(false), ""); len(got) != 0 {
		t.Errorf("disabled multi-select = %q, want nothing", got)
	}
}

// A visited link, aria-current and aria-pressed, as Chromium gives them to
// VoiceOver (AXVisited, AXARIACurrent, the "toggle button" role
// description): states before the role. On the focused element a pressed
// change is spoken (CHECKED_STATE_CHANGED), an aria-current one isn't:
// Chromium posts VoiceOver no notification for ARIA_CURRENT_CHANGED.
func TestAnnounceVisitedCurrentToggle(t *testing.T) {
	// See TestVoiceOverSaysControlAgain for what a pressed change says.
	for _, c := range []struct {
		fe   *FocusedElement
		want []string
	}{
		{&FocusedElement{Role: ptr("link"), Name: ptr("Home"), AXState: AXState{Visited: true}}, []string{"visited", "link", "Home"}},
		{&FocusedElement{Role: ptr("link"), Name: ptr("Home"), AXState: AXState{Current: ptr("page")}}, []string{"current page", "link", "Home"}},
		{&FocusedElement{Role: ptr("link"), Name: ptr("Home"), AXState: AXState{Visited: true, Current: ptr("page")}}, []string{"visited", "current page", "link", "Home"}},
		{&FocusedElement{Role: ptr("link"), Name: ptr("Two"), AXState: AXState{Current: ptr("true")}}, []string{"current", "link", "Two"}},
		{&FocusedElement{Role: ptr("link"), Name: ptr("Two"), AXState: AXState{Current: ptr("false")}}, []string{"link", "Two"}},
		{&FocusedElement{Role: ptr("button"), Name: ptr("Bold"), AXState: AXState{Pressed: ptr("true")}}, []string{"Bold", "selected", "toggle button"}},
		{&FocusedElement{Role: ptr("button"), Name: ptr("Bold"), AXState: AXState{Pressed: ptr("false")}}, []string{"Bold", "toggle button"}},
		{&FocusedElement{Role: ptr("button"), Name: ptr("Bold"), AXState: AXState{Pressed: ptr("mixed")}}, []string{"Bold", "mixed", "toggle button"}},
		{&FocusedElement{Role: ptr("button"), Name: ptr("Font"), AXState: AXState{Pressed: ptr("false"), HasPopup: ptr("menu")}}, []string{"Font", "toggle button"}},
		{&FocusedElement{Role: ptr("button"), Name: ptr("More"), ChromeRole: "DisclosureTriangle", AXState: AXState{Expanded: ptr(false)}}, []string{"More", "collapsed", "summary"}},
	} {
		if got := Announce(c.fe, nil, ""); !reflect.DeepEqual(got, c.want) {
			t.Errorf("Announce(%s %+v) = %q, want %q", deref(c.fe.Name), c.fe.AXState, got, c.want)
		}
	}

	tab := func(cur *string) *FocusedElement {
		return &FocusedElement{Role: ptr("link"), Name: ptr("Two"), NodeID: 5, AXState: AXState{Current: cur}}
	}
	if got := Announce(tab(ptr("step")), tab(nil), ""); len(got) != 0 {
		t.Errorf("becoming current = %q, want nothing", got)
	}
	if got := Announce(tab(ptr("page")), tab(ptr("step")), ""); len(got) != 0 {
		t.Errorf("current changing = %q, want nothing", got)
	}
	if got := Announce(tab(nil), tab(ptr("step")), ""); len(got) != 0 {
		t.Errorf("no longer current = %q, want nothing", got)
	}

	bold := func(p string) *FocusedElement {
		return &FocusedElement{Role: ptr("button"), Name: ptr("Bold"), NodeID: 6, AXState: AXState{Pressed: ptr(p)}}
	}
	if got, want := Announce(bold("true"), bold("false"), ""), []string{"selected", "Bold", "toggle button"}; !reflect.DeepEqual(got, want) {
		t.Errorf("pressed = %q, want %q", got, want)
	}
	if got, want := Announce(bold("false"), bold("true"), ""), []string{"Bold", "toggle button"}; !reflect.DeepEqual(got, want) {
		t.Errorf("unpressed = %q, want %q", got, want)
	}
}

// A toggle button (a button with aria-pressed) says no "collapsed" /
// "expanded" on focus or on the VoiceOver cursor: Chromium exposes it to
// macOS as a check box (kToggleButton -> NSAccessibilityCheckBoxRole), read
// with its value word and role only. Recorded on macOS 26.7.3 and 27.2.1 with
// Chrome: "Static period toggle button Custom period type group". The pressed
// one with aria-expanded="true" and the ones without aria-haspopup are
// inferred. A plain button keeps "collapsed"; an aria-expanded change on a
// focused toggle button keeps its word (not measured).
func TestAnnounceVoiceOverToggleButtonExpanded(t *testing.T) {
	toggle := func(name, pressed string, expanded bool, popup *string) *FocusedElement {
		return &FocusedElement{Role: ptr("button"), Name: ptr(name), NodeID: 7,
			AXState: AXState{Pressed: ptr(pressed), Expanded: ptr(expanded), HasPopup: popup}}
	}
	custom := VoiceOverOptions{Controls: map[string]VoiceOverControlSetting{
		VoiceOverControlButton: {Verbosity: VoiceOverControlCustom,
			Order: []VoiceOverSpeechPart{VoiceOverPartStatus, VoiceOverPartType, VoiceOverPartName}},
	}}
	for _, c := range []struct {
		fe   *FocusedElement
		o    VoiceOverOptions
		want []string
	}{
		{toggle("Static period", "false", false, ptr("dialog")), VoiceOverOptions{}, []string{"Static period", "toggle button"}},
		{toggle("Static period", "false", true, ptr("dialog")), VoiceOverOptions{}, []string{"Static period", "toggle button"}},
		{toggle("Static period", "false", false, nil), VoiceOverOptions{}, []string{"Static period", "toggle button"}},
		{toggle("Static period", "false", true, nil), VoiceOverOptions{}, []string{"Static period", "toggle button"}},
		{toggle("Static period", "true", true, ptr("dialog")), VoiceOverOptions{}, []string{"Static period", "selected", "toggle button"}},
		{toggle("Static period", "false", false, ptr("dialog")), VoiceOverOptions{Cursor: true}, []string{"Static period", "toggle button"}},
		{toggle("Static period", "true", true, nil), VoiceOverOptions{Cursor: true}, []string{"Static period", "selected", "toggle button"}},
		{toggle("Static period", "true", false, ptr("dialog")), custom, []string{"selected", "toggle button", "Static period"}},
		{&FocusedElement{Role: ptr("button"), Name: ptr("Filter details"), AXState: AXState{Expanded: ptr(false)}}, VoiceOverOptions{}, []string{"Filter details", "collapsed", "button"}},
		{&FocusedElement{Role: ptr("button"), Name: ptr("Filter details"), AXState: AXState{Expanded: ptr(true)}}, VoiceOverOptions{Cursor: true}, []string{"Filter details", "expanded", "button"}},
		{&FocusedElement{Role: ptr("button"), Name: ptr("Filter details"), AXState: AXState{Expanded: ptr(false)}}, custom, []string{"collapsed", "button", "Filter details"}},
	} {
		if got := AnnounceWith(c.fe, nil, "", c.o); !reflect.DeepEqual(got, c.want) {
			t.Errorf("AnnounceWith(%s %+v, %+v) = %q, want %q", deref(c.fe.Name), c.fe.AXState, c.o, got, c.want)
		}
	}

	// Case 41: Tab from one toggle to the next in the dialog's group.
	ctx := []ContextItem{{Role: "group", Name: "Custom period type"}}
	static := toggle("Static period", "false", false, ptr("dialog"))
	static.Context = ctx
	if got, want := Announce(static, nil, ""), []string{"Static period", "toggle button", "Custom period type", "group"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Tab onto Static period = %q, want %q", got, want)
	}
	relative := toggle("Relative period", "false", false, ptr("dialog"))
	relative.NodeID, relative.Context = 8, ctx
	if got, want := Announce(relative, static, ""), []string{"Relative period", "toggle button"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Tab onto Relative period = %q, want %q", got, want)
	}

	// aria-expanded changing on the focused toggle button: read again with
	// its new expanded state, as before (not measured).
	if got, want := Announce(toggle("Static period", "false", true, ptr("dialog")), toggle("Static period", "false", false, ptr("dialog")), ""),
		[]string{"Static period", "expanded", "toggle button"}; !reflect.DeepEqual(got, want) {
		t.Errorf("toggle button expanding = %q, want %q", got, want)
	}
	if got, want := Announce(toggle("Static period", "false", false, nil), toggle("Static period", "false", true, nil), ""),
		[]string{"Static period", "collapsed", "toggle button"}; !reflect.DeepEqual(got, want) {
		t.Errorf("toggle button collapsing = %q, want %q", got, want)
	}
}

// Entering a listbox announces its active item, VoiceOver's focus, not the
// list box (voDescendantFocus); arrowing within it
// announces only the new item; a hidden item says nothing.
func TestAnnounceActiveDescendant(t *testing.T) {
	lb := func(ad *ActiveDescendant) *FocusedElement {
		return &FocusedElement{Role: ptr("listbox"), Name: ptr("Fruit"), NodeID: 10, ActiveDescendant: ad}
	}
	a := &ActiveDescendant{Role: ptr("option"), Name: ptr("Apple"), NodeID: 11, AXState: AXState{Selected: ptr(true)}, PosInSet: ptr(1), SetSize: ptr(3), NVDAPosInSet: 1, NVDASetSize: 3}
	b := &ActiveDescendant{Role: ptr("option"), Name: ptr("Banana"), NodeID: 12, AXState: AXState{Selected: ptr(true)}, PosInSet: ptr(2), SetSize: ptr(3), NVDAPosInSet: 2, NVDASetSize: 3}

	if got, want := Announce(lb(a), nil, ""), []string{"Apple", "selected", "1 of 3"}; !reflect.DeepEqual(got, want) {
		t.Errorf("enter = %q, want %q", got, want)
	}
	if got, want := Announce(lb(b), lb(a), ""), []string{"Banana", "selected", "2 of 3"}; !reflect.DeepEqual(got, want) {
		t.Errorf("arrow = %q, want %q", got, want)
	}
	hidden := &ActiveDescendant{NodeID: 13, AXState: AXState{Ignored: true, IgnoredReasons: []string{"ariaHiddenElement"}}}
	if got := Announce(lb(hidden), lb(a), ""); len(got) != 0 {
		t.Errorf("hidden item = %q, want nothing", got)
	}
}

// An editable combo box's active descendant is its selected child to
// VoiceOver (Chromium's kTextFieldWithComboBox posts a selected-children
// change, not a focus change): a new one says its name and position, no
// "selected"; one going away reads the combo box in full, value first,
// before the state change; expanding says the popup it controls after
// "expanded". A list box's own active descendant still says "selected"
// (TestAnnounceActiveDescendant).
func TestAnnounceVoiceOverEditableComboBox(t *testing.T) {
	popup := &ContextItem{Role: "listbox", Name: "Countries", ListItems: 4}
	cb := func(value string, expanded bool, ad *ActiveDescendant) *FocusedElement {
		fe := &FocusedElement{Role: ptr("combobox"), Name: ptr("Country"), Value: ptr(value), NodeID: 20,
			AXState: AXState{Editable: true, Expanded: ptr(expanded), Autocomplete: ptr("list")}, ActiveDescendant: ad, VoiceOverTextField: true}
		if expanded {
			fe.VoiceOverPopup = popup
		}
		return fe
	}
	opt := func(name string, id, pos int) *ActiveDescendant {
		return &ActiveDescendant{Role: ptr("option"), Name: ptr(name), NodeID: id, AXState: AXState{Selected: ptr(true)},
			PosInSet: ptr(pos), SetSize: ptr(4), NVDAPosInSet: pos, NVDASetSize: 4}
	}
	canada, chile := opt("Canada", 21, 1), opt("Chile", 22, 2)
	unknown := cb("c", true, nil)
	unknown.VoiceOverPopup = nil
	steps := []struct {
		name      string
		cur, prev *FocusedElement
		want      []string
		before    bool // VoiceOverComboBoxChange: spoken before the key's echo
	}{
		{"expand", cb("c", true, nil), cb("", false, nil), []string{"expanded", "list box", "Countries", "4 items"}, true},
		{"first option", cb("c", true, canada), cb("c", true, nil), []string{"Canada", "1 of 4"}, false},
		{"next option", cb("c", true, chile), cb("c", true, canada), []string{"Chile", "2 of 4"}, false},
		{"choose", cb("Chile", false, nil), cb("c", true, chile),
			[]string{"Chile", "Country", "list box pop-up", "collapsed", "combo box", "collapsed"}, true},
		{"popup unknown", unknown, cb("", false, nil), []string{"expanded"}, true},
		{"active descendant typed away", cb("ch", true, nil), cb("c", true, chile), []string{}, false},
		{"escape", cb("c", false, nil), cb("c", true, chile), []string{"collapsed"}, true},
	}
	for _, s := range steps {
		if got := Announce(s.cur, s.prev, ""); !reflect.DeepEqual(got, s.want) {
			t.Errorf("%s = %q, want %q", s.name, got, s.want)
		}
		if got := VoiceOverComboBoxChange(s.cur, s.prev); got != s.before {
			t.Errorf("%s: VoiceOverComboBoxChange = %v, want %v", s.name, got, s.before)
		}
	}

	// Not an editable combo box: a native <select>, a read-only combo box
	// (a select-only one), and one with a popup row Chrome draws.
	sel := cb("c", true, nil)
	sel.Editable, sel.SelectElement = false, true
	plain := cb("c", true, nil)
	plain.Editable = false
	drawn := cb("c", true, nil)
	drawn.NVDAPopup = &FocusedElement{Role: ptr("option"), Name: ptr("Canada"), NodeID: -1}
	rich := cb("c", true, nil)
	rich.VoiceOverTextField = false
	for name, fe := range map[string]*FocusedElement{"contenteditable": rich, "select": sel, "select-only": plain, "drawn popup": drawn} {
		if VoiceOverEditableComboBox(fe) {
			t.Errorf("%s: VoiceOverEditableComboBox = true", name)
		}
	}
	if !VoiceOverEditableComboBox(cb("", false, nil)) {
		t.Error("editable combo box: VoiceOverEditableComboBox = false")
	}
	// A select-only combo box's active descendant is still a focus.
	only := func(ad *ActiveDescendant) *FocusedElement {
		fe := cb("", true, ad)
		fe.Editable = false
		return fe
	}
	if got, want := Announce(only(chile), only(canada), ""), []string{"Chile", "selected", "2 of 4"}; !reflect.DeepEqual(got, want) {
		t.Errorf("select-only = %q, want %q", got, want)
	}
}

// A native <select>'s open dropdown is a native menu in Chrome on macOS:
// VoiceOver says "menu", its count of items and the highlighted item (with
// its checkmark when it is the current value), each item it moves to, and
// "Closing menu" then the <select> as on focus. NVDA reads it as a list box,
// as without the menu data.
func TestAnnounceSelectMenu(t *testing.T) {
	sel := func(value string, ad *ActiveDescendant) *FocusedElement {
		return &FocusedElement{Role: ptr("combobox"), Name: ptr("Fruit"), Value: ptr(value), NodeID: 10,
			AXState: AXState{SelectElement: true, Expanded: ptr(ad != nil), HasPopup: ptr("menu")}, ActiveDescendant: ad}
	}
	opt := func(pos int, name string, m SelectMenuItem) *ActiveDescendant {
		return &ActiveDescendant{Role: ptr("option"), Name: ptr(name), NodeID: -pos, AXState: AXState{Selected: ptr(true)},
			PosInSet: ptr(pos), SetSize: ptr(3), NVDAPosInSet: pos, NVDASetSize: 3, VoiceOverSelectMenu: &m}
	}
	// 3 options in a labelled group: 4 menu items.
	apple := opt(1, "Apple", SelectMenuItem{Checked: true, MenuItems: 4})
	banana := opt(2, "Banana", SelectMenuItem{MenuItems: 4})
	closed := sel("Apple", nil)
	for _, c := range []struct {
		name      string
		cur, prev *FocusedElement
		lang      Language
		want      []string
	}{
		{"open", sel("Apple", apple), closed, "", []string{"menu", "4 items", "Apple", "checkmark"}},
		{"open en-GB", sel("Apple", apple), closed, LanguageEnGB, []string{"menu", "4 items", "Apple", "tick"}},
		{"move", sel("Apple", banana), sel("Apple", apple), "", []string{"Banana"}},
		{"move back", sel("Apple", apple), sel("Apple", banana), "", []string{"Apple", "checkmark"}},
		{"nothing moved", sel("Apple", banana), sel("Apple", banana), "", []string{}},
		{"dimmed", sel("Apple", opt(3, "Cherry", SelectMenuItem{Dimmed: true, MenuItems: 4})), sel("Apple", banana), "", []string{"Cherry", "dimmed"}},
		{"nameless", sel("", opt(1, "", SelectMenuItem{Checked: true, MenuItems: 4})), sel("", nil), LanguageEnGB, []string{"menu", "4 items", "tick"}},
		{"close with a choice", sel("Banana", nil), sel("Apple", banana), "", []string{"Closing menu", "Banana", "Fruit", "menu pop-up", "collapsed", "button"}},
		{"close unchanged", closed, sel("Apple", banana), "", []string{"Closing menu", "Apple", "Fruit", "menu pop-up", "collapsed", "button"}},
	} {
		if got := Announce(c.cur, c.prev, c.lang); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s = %q, want %q", c.name, got, c.want)
		}
	}
	// NVDA: as a list box's active descendant, without the menu data too.
	plain := *banana
	plain.VoiceOverSelectMenu = nil
	plainApple := *apple
	plainApple.VoiceOverSelectMenu = nil
	if got, want := AnnounceNVDA(nil, nil, sel("Apple", banana), sel("Apple", apple)), AnnounceNVDA(nil, nil, sel("Apple", &plain), sel("Apple", &plainApple)); !reflect.DeepEqual(got, want) {
		t.Errorf("NVDA = %q, want %q", got, want)
	}
}

// NVDA says "not selected" for a selectable item that isn't selected, on
// arrival and when it is deselected in place; VoiceOver never does. For a
// selected one, VoiceOver says "selected" on arrival, NVDA only when it
// becomes selected (its state rules drop SELECTED on focus for a selectable
// list, tree or menu item). NVDA says no "not selected" for items that aren't
// selectable or whose role it doesn't report it for.
func TestAnnounceAllNotSelected(t *testing.T) {
	both := func(text string) Announcement { return Announcement{Text: text, VoiceOver: true, NVDA: true} }
	nvda := func(text string) Announcement { return Announcement{Text: text, NVDA: true} }
	lb := func(ad *ActiveDescendant) *FocusedElement {
		return &FocusedElement{Role: ptr("listbox"), Name: ptr("Fruit"), NodeID: 10, AXState: AXState{Multiselectable: true}, ActiveDescendant: ad}
	}
	opt := func(id int, name string, selected *bool) *ActiveDescendant {
		return &ActiveDescendant{Role: ptr("option"), Name: ptr(name), NodeID: id, AXState: AXState{Selected: selected}, PosInSet: ptr(id - 10), SetSize: ptr(3), NVDAPosInSet: id - 10, NVDASetSize: 3}
	}
	apple, banana := opt(11, "Apple", ptr(true)), opt(12, "Banana", ptr(false))

	if got, want := AnnounceAll(lb(banana), lb(apple), "", nil, nil), []Announcement{both("Banana"), nvda("not selected"), both("2 of 3")}; !reflect.DeepEqual(got, want) {
		t.Errorf("arrive on an unselected option = %v, want %v", got, want)
	}
	vo := func(text string) Announcement { return Announcement{Text: text, VoiceOver: true} }
	if got, want := AnnounceAll(lb(apple), lb(banana), "", nil, nil), []Announcement{both("Apple"), vo("selected"), both("1 of 3")}; !reflect.DeepEqual(got, want) {
		t.Errorf("arrive on a selected option = %v, want %v", got, want)
	}
	// In place, in a multi-selectable list box, VoiceOver says the option
	// again in full (Chromium's ReplaceNativeObject on the focus).
	deselected := opt(11, "Apple", ptr(false))
	if got, want := AnnounceAll(lb(deselected), lb(apple), "", nil, nil), []Announcement{vo("Apple"), vo("1 of 3"), nvda("not selected")}; !reflect.DeepEqual(got, want) {
		t.Errorf("deselect in place = %v, want %v", got, want)
	}
	if got, want := AnnounceAll(lb(apple), lb(deselected), "", nil, nil), []Announcement{vo("Apple"), both("selected"), vo("1 of 3")}; !reflect.DeepEqual(got, want) {
		t.Errorf("select in place = %v, want %v", got, want)
	}
	// Single-select lists too: NVDA's rule doesn't depend on multiselectable.
	single := &FocusedElement{Role: ptr("listbox"), Name: ptr("Fruit"), NodeID: 10, ActiveDescendant: banana}
	if got := NVDASaid(AnnounceAll(single, nil, "", nil, nil)); !slices.Contains(got, "not selected") {
		t.Errorf("single-select unselected option, NVDA = %q", got)
	}
	// An option with no aria-selected is "not selected" to NVDA too.
	if got, want := AnnounceAll(lb(opt(13, "Cherry", nil)), lb(banana), "", nil, nil), []Announcement{both("Cherry"), nvda("not selected"), both("3 of 3")}; !reflect.DeepEqual(got, want) {
		t.Errorf("option with no aria-selected = %v, want %v", got, want)
	}
	// Not selectable (no selected state on a non-option), or a role NVDA
	// doesn't report it for.
	for _, fe := range []*FocusedElement{
		{Role: ptr("treeitem"), Name: ptr("Docs"), NodeID: 22},
		{Role: ptr("checkbox"), Name: ptr("Agree"), NodeID: 23, AXState: AXState{Checked: ptr("false")}},
		{Role: ptr("tab"), Name: ptr("Home"), NodeID: 20, AXState: AXState{Selected: ptr(false)}},
		{Role: ptr("radio"), Name: ptr("Asc"), NodeID: 21, AXState: AXState{Checked: ptr("false")}},
	} {
		if got := NVDASaid(AnnounceAll(fe, nil, "", nil, nil)); slices.Contains(got, "not selected") {
			t.Errorf("%s: NVDA %q, want no not selected", deref(fe.Name), got)
		}
	}
	// A disabled option isn't selectable to Chromium: NVDA says
	// "unavailable" alone, and "selected" for a selected one; VoiceOver is
	// as before.
	disabled := func(id int, name string, selected *bool) *ActiveDescendant {
		ad := opt(id, name, selected)
		ad.AXState.Disabled = true
		return ad
	}
	if got, want := AnnounceAll(lb(disabled(13, "Cherry", ptr(false))), lb(banana), "", nil, nil), []Announcement{both("Cherry"), vo("dimmed"), nvda("unavailable"), both("3 of 3")}; !reflect.DeepEqual(got, want) {
		t.Errorf("disabled unselected option = %v, want %v", got, want)
	}
	if got, want := AnnounceAll(lb(disabled(13, "Cherry", nil)), lb(banana), "", nil, nil), []Announcement{both("Cherry"), vo("dimmed"), nvda("unavailable"), both("3 of 3")}; !reflect.DeepEqual(got, want) {
		t.Errorf("disabled option with no aria-selected = %v, want %v", got, want)
	}
	if got, want := AnnounceAll(lb(disabled(13, "Cherry", ptr(true))), lb(banana), "", nil, nil), []Announcement{both("Cherry"), nvda("unavailable"), both("selected"), vo("dimmed"), both("3 of 3")}; !reflect.DeepEqual(got, want) {
		t.Errorf("disabled selected option = %v, want %v", got, want)
	}
	// Announce stays VoiceOver's feed.
	if got := Announce(lb(banana), lb(apple), ""); slices.Contains(got, "not selected") {
		t.Errorf("Announce = %q, want no not selected", got)
	}
}

func TestAnnounceAllBlank(t *testing.T) {
	both := func(text string) Announcement { return Announcement{Text: text, VoiceOver: true, NVDA: true} }
	vo := func(text string) Announcement { return Announcement{Text: text, VoiceOver: true} }
	nvda := func(text string) Announcement { return Announcement{Text: text, NVDA: true} }
	// Both say "blank" for an unnamed, empty field; only NVDA for a named one.
	if got, want := AnnounceAll(&FocusedElement{Role: ptr("textbox"), NodeID: 1}, nil, "", nil, nil),
		[]Announcement{vo("edit text"), nvda("edit"), both("blank")}; !reflect.DeepEqual(got, want) {
		t.Errorf("unnamed empty field = %v, want %v", got, want)
	}
	if got, want := AnnounceAll(&FocusedElement{Role: ptr("textbox"), Name: ptr("Name"), NodeID: 2}, nil, "", nil, nil),
		[]Announcement{both("Name"), vo("edit text"), nvda("edit"), nvda("blank")}; !reflect.DeepEqual(got, want) {
		t.Errorf("named empty field = %v, want %v", got, want)
	}
}

// mergeFeeds keeps what both screen readers say as one item, and puts what
// only one says in its place, VoiceOver's before NVDA's; each feed comes back
// out unchanged.
func TestMergeFeeds(t *testing.T) {
	both := func(s string) Announcement { return Announcement{Text: s, VoiceOver: true, NVDA: true} }
	vo := func(s string) Announcement { return Announcement{Text: s, VoiceOver: true} }
	nvda := func(s string) Announcement { return Announcement{Text: s, NVDA: true} }
	for _, c := range []struct {
		name      string
		voice, nv []string
		want      []Announcement
	}{
		{"same", []string{"Save", "button"}, []string{"Save", "button"}, []Announcement{both("Save"), both("button")}},
		{"empty", []string{}, []string{}, []Announcement{}},
		{"reordered", []string{"Agree", "unchecked", "checkbox"}, []string{"Agree", "check box", "not checked"},
			[]Announcement{both("Agree"), vo("unchecked"), vo("checkbox"), nvda("check box"), nvda("not checked")}},
		{"shared role moves", []string{"Ascending", "selected", "radio button", "1 of 2"}, []string{"Ascending", "radio button", "checked", "1 of 2"},
			[]Announcement{both("Ascending"), vo("selected"), both("radio button"), nvda("checked"), both("1 of 2")}},
		{"only one", []string{"main"}, []string{"main landmark"}, []Announcement{vo("main"), nvda("main landmark")}},
		{"NVDA adds", []string{"Banana", "2 of 3"}, []string{"Banana", "not selected", "2 of 3"},
			[]Announcement{both("Banana"), nvda("not selected"), both("2 of 3")}},
		// A <select>: VoiceOver says its value first, NVDA last.
		{"select", []string{"Large", "Size", "menu pop-up", "collapsed", "button"}, []string{"Size", "combo box", "collapsed", "Large"},
			[]Announcement{vo("Large"), both("Size"), vo("menu pop-up"), nvda("combo box"), both("collapsed"), vo("button"), nvda("Large")}},
		// VoiceOver's feed reordered by a Custom order (Status first): the
		// shared items still pair as far as both orders allow, and NVDA's
		// feed is its own, in its order.
		{"custom order", []string{"checked", "Agree", "checkbox", "required"}, []string{"Agree", "check box", "checked", "required"},
			[]Announcement{vo("checked"), both("Agree"), vo("checkbox"), nvda("check box"), nvda("checked"), both("required")}},
		// Type off (status, name): VoiceOver says no role word at all.
		{"custom order, no type", []string{"checked", "Agree", "1 of 2"}, []string{"Agree", "check box", "checked", "1 of 2"},
			[]Announcement{vo("checked"), both("Agree"), nvda("check box"), nvda("checked"), both("1 of 2")}},
		{"custom order, role first", []string{"radio button", "Ascending", "selected", "1 of 2"}, []string{"Ascending", "radio button", "checked", "1 of 2"},
			[]Announcement{vo("radio button"), both("Ascending"), vo("selected"), nvda("radio button"), nvda("checked"), both("1 of 2")}},
	} {
		got := mergeFeeds(c.voice, c.nv)
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: got %+v\nwant %+v", c.name, got, c.want)
		}
		if v, n := VoiceOverSaid(got), NVDASaid(got); !reflect.DeepEqual(v, c.voice) || !reflect.DeepEqual(n, c.nv) {
			t.Errorf("%s: feeds %q / %q, want %q / %q", c.name, v, n, c.voice, c.nv)
		}
	}
}

func TestAnnounceSilence(t *testing.T) {
	if got := Announce(nil, radioAsc(), ""); got == nil || len(got) != 0 {
		t.Errorf("nothing focused = %#v, want empty non-nil", got)
	}
	if got := Announce(&FocusedElement{AXState: AXState{Ignored: true}}, nil, ""); len(got) != 0 {
		t.Errorf("ignored = %q", got)
	}
}

func TestResolveLanguage(t *testing.T) {
	if l, err := ResolveLanguage(""); err != nil || l != LanguageEnUS {
		t.Errorf("zero = %q, %v", l, err)
	}
	if l, err := ResolveLanguage(LanguageEnGB); err != nil || l != LanguageEnGB {
		t.Errorf("en-GB = %q, %v", l, err)
	}
	if l, err := ResolveLanguage("de"); err != nil || l != LanguageDe {
		t.Errorf("de = %q, %v", l, err)
	}
	if l, err := ResolveLanguage("fr"); err != nil || l != LanguageFr {
		t.Errorf("fr = %q, %v", l, err)
	}
	if l, err := ResolveLanguage("es"); err != nil || l != LanguageEs {
		t.Errorf("es = %q, %v", l, err)
	}
	for _, l := range []Language{"it", "pt-BR", "nl", "ja", "zh-CN", "zh-TW", "ko", "ru", "sv", "pl"} {
		if got, err := ResolveLanguage(l); err != nil || got != l {
			t.Errorf("%s = %q, %v", l, got, err)
		}
	}
	if _, err := ResolveLanguage("de-DE"); err == nil {
		t.Error("de-DE should be refused")
	} else if !strings.Contains(err.Error(), "de") || !strings.Contains(err.Error(), "en-GB") || !strings.Contains(err.Error(), "fr") || !strings.Contains(err.Error(), "es") {
		t.Errorf("error %q should list the supported languages", err)
	}
	if _, err := ResolveLanguage("fr-FR"); err == nil {
		t.Error("fr-FR should be refused")
	}
	if _, err := ResolveLanguage("pt"); err == nil {
		t.Error("pt should be refused: only Brazilian Portuguese, pt-BR, is supported")
	}
	if _, err := ResolveLanguage("zh"); err == nil {
		t.Error("zh should be refused: only zh-CN and zh-TW are supported")
	}
	p := Blind()
	p.Language = "fr"
	if err := Validate(p); err != nil {
		t.Errorf("Validate should accept French: %v", err)
	}
	for _, l := range []Language{LanguageIt, LanguagePtBR, LanguageNl, LanguageJa, LanguageZhCN, LanguageZhTW, LanguageKo, LanguageRu, LanguageSv, LanguagePl} {
		p.Language = l
		if err := Validate(p); err != nil {
			t.Errorf("Validate should accept %s: %v", l, err)
		}
	}
	p.Language = "fi"
	if err := Validate(p); err == nil {
		t.Error("Validate should refuse an unsupported language")
	}
}

// The rotor's and Item Chooser's items: the name, then VoiceOver's role.
func TestVoiceOverItem(t *testing.T) {
	for _, c := range []struct {
		f    BrowseField
		lang Language
		want string
	}{
		{BrowseField{Role: "heading", Name: "Welcome", AXState: AXState{Level: ptr(1)}}, "", "Welcome heading level 1"},
		{BrowseField{Role: "link", Name: "Home"}, "", "Home link"},
		{BrowseField{Role: "textbox", Name: "Query"}, "", "Query edit text"},
		{BrowseField{Role: "checkbox", Name: "Agree"}, LanguageEnGB, "Agree tick box"},
		{BrowseField{Role: "main"}, "", "main"},
		{BrowseField{Role: "iframe", Name: "Pay"}, "", "Pay frame"},
		{BrowseField{Role: "button", Content: "Go"}, "", "Go button"},
		{BrowseField{Role: "paragraph", Name: "Text"}, "", "Text"},
		// The same words as focus speech (roleWord).
		{BrowseField{Role: "textbox", Name: "Email", AXState: AXState{InputType: "email"}}, "", "Email email"},
		{BrowseField{Role: "textbox", Name: "Phone", AXState: AXState{InputType: "tel"}}, LanguageEnGB, "Phone telephone"},
		{BrowseField{Role: "textbox", ChromeRole: "Date", Name: "Born"}, "", "Born date picker"},
		{BrowseField{Role: "textbox", ChromeRole: "DateTime", Name: "Wk", AXState: AXState{InputType: "week"}}, "", "Wk week picker"},
		{BrowseField{Role: "button", ChromeRole: "ColorWell", Name: "Ink"}, "", "Ink color well"},
		{BrowseField{ChromeRole: "SvgRoot", Name: "Map"}, "", "Map graphic"},
		{BrowseField{ChromeRole: "DescriptionList", Content: "a b"}, "", "a b definition list"},
		{BrowseField{Role: "group", Content: "More", AXState: AXState{DetailsElement: true}}, "", "More group"},
		{BrowseField{Role: "button", ChromeRole: "DisclosureTriangle", Name: "More"}, "", "More summary"},
		{BrowseField{Role: "treegrid", Name: "Files"}, "", "Files tree grid"},
		{BrowseField{Role: "tooltip", Content: "Tip"}, "", "Tip tooltip"},
		{BrowseField{Role: "doc-toc", Name: "Contents"}, "", "Contents table of contents"},
		{BrowseField{Role: "searchbox", Name: "Find"}, "", "Find search text field"},
		{BrowseField{Role: "textbox", Name: "PIN", AXState: AXState{Protected: true}}, "", "PIN secure edit text"},
		{BrowseField{Role: "combobox", Name: "Size", AXState: AXState{RoleDescription: ptr("picker")}}, "", "Size picker"},
		{BrowseField{Role: "button", Name: "Next", AXState: AXState{HasPopup: ptr("menu"), RoleDescription: ptr("Slide")}}, "", "Next slide"},
		{BrowseField{Role: "combobox", Name: "Size", AXState: AXState{SelectElement: true}}, "", "Size pop-up button"},
		// An item has no states, required and invalid or not.
		{BrowseField{Role: "combobox", Name: "Size", AXState: AXState{SelectElement: true, Required: true, Invalid: ptr("true")}}, "", "Size pop-up button"},
		{BrowseField{Role: "link", Name: "Terms", AXState: AXState{Required: true, Invalid: ptr("true")}}, "", "Terms link"},
		{BrowseField{Role: "radiogroup", Name: "Size", AXState: AXState{Required: true, Invalid: ptr("true")}}, "", "Size radio group"},
		// An ARIA combo box, editable or select-only, is AppKit's "combo box".
		{BrowseField{Role: "combobox", Name: "City", Editable: true}, "", "City combo box"},
		{BrowseField{Role: "combobox", Name: "City", AXState: AXState{Editable: true, HasPopup: ptr("listbox")}}, "", "City combo box"},
		{BrowseField{Role: "combobox", Name: "Fruit"}, "", "Fruit combo box"},
		{BrowseField{Role: "button", Name: "Share", AXState: AXState{HasPopup: ptr("dialog")}}, "", "Share pop-up button"},
		{BrowseField{Role: "button", Name: "Photo", AXState: AXState{InputType: "file"}}, "", "Photo file upload button"},
		// A submenu item is "submenu", not a "pop-up button".
		{BrowseField{Role: "menuitem", Name: "Facts", InMenu: true, AXState: AXState{HasPopup: ptr("menu")}}, "", "Facts submenu"},
		{BrowseField{Role: "menuitem", Name: "Open"}, "", "Open menu item"},
		// No value or position in an item: only the name and role.
		{BrowseField{Role: "progressbar", Name: "Upload", AXState: AXState{ValueMin: ptr(0.0), ValueMax: ptr(1.0)}}, "", "Upload progress indicator"},
		{BrowseField{Role: "meter", Name: "Disk"}, "", "Disk level indicator"},
		{BrowseField{Role: "term", Content: "Apple"}, "", "Apple term"},
		// TetraLogical's words (voHeardWords): a named status, video or abbr
		// has its word, an unnamed one none; a blockquote none.
		{BrowseField{Role: "status", Name: "Total"}, "", "Total status"},
		{BrowseField{Role: "status", Content: "42"}, "", "42"},
		{BrowseField{Role: "generic", ChromeRole: "Video", Name: "Intro"}, "", "Intro group"},
		{BrowseField{Role: "generic", ChromeRole: "Video"}, "", ""},
		{BrowseField{Role: "generic", ChromeRole: "Audio", Name: "Podcast"}, "", "Podcast audio"},
		{BrowseField{Role: "generic", ChromeRole: "Audio"}, "", "group"},
		{BrowseField{Role: "generic", ChromeRole: "Canvas", Name: "Chart"}, "", "Chart image"},
		{BrowseField{Role: "generic", ChromeRole: "Canvas", Content: "Fallback"}, "", "Fallback"},
		// An <embed> and an <object> are frames, as an iframe (the rotor's
		// Frames list).
		{BrowseField{Role: "generic", ChromeRole: "EmbeddedObject", Name: "Player"}, "", "Player frame"},
		{BrowseField{Role: "generic", ChromeRole: "PluginObject"}, "", "frame"},
		{BrowseField{Role: "generic", ChromeRole: "Abbr", Name: "World Health Organization"}, "", "World Health Organization group"},
		{BrowseField{Role: "generic", ChromeRole: "Abbr", Content: "WHO"}, "", "WHO"},
		{BrowseField{Role: "blockquote", Content: "Quoted"}, "", "Quoted"},
	} {
		if got := VoiceOverItem(c.lang, c.f); got != c.want {
			t.Errorf("VoiceOverItem(%+v) = %q, want %q", c.f, got, c.want)
		}
	}
}

// A role's words alone leave out the "blank" of an empty field, but not a
// page's own role description of "blank".
func TestVoiceOverRoleWords(t *testing.T) {
	if got, want := VoiceOverRoleWords(&FocusedElement{Role: ptr("textbox")}, "", VoiceOverOptions{}), []string{"edit text"}; !reflect.DeepEqual(got, want) {
		t.Errorf("textbox = %q, want %q", got, want)
	}
	// "out of text entry area" for a multi-line one, without "blank".
	if got, want := VoiceOverRoleWords(&FocusedElement{Role: ptr("textbox"), AXState: AXState{Multiline: true}}, "", VoiceOverOptions{}), []string{"text entry area"}; !reflect.DeepEqual(got, want) {
		t.Errorf("multi-line textbox = %q, want %q", got, want)
	}
	// A Custom order doesn't change the role word "out of …" names.
	o := VoiceOverOptions{Controls: map[string]VoiceOverControlSetting{
		VoiceOverControlTextField: {Verbosity: VoiceOverControlCustom, Order: []VoiceOverSpeechPart{VoiceOverPartName}}}}
	if got, want := VoiceOverRoleWords(&FocusedElement{Role: ptr("textbox")}, "", o), []string{"edit text"}; !reflect.DeepEqual(got, want) {
		t.Errorf("textbox, custom name only = %q, want %q", got, want)
	}
	if got, want := VoiceOverRoleWords(&FocusedElement{Role: ptr("group"), AXState: AXState{RoleDescription: ptr("blank")}}, "", VoiceOverOptions{}), []string{"blank"}; !reflect.DeepEqual(got, want) {
		t.Errorf("roledescription blank = %q, want %q", got, want)
	}
	// An <svg> root (Chromium's SvgRoot) is a "graphic" to VoiceOver; NVDA's
	// speech of it is as without the internal role.
	svg := &FocusedElement{ChromeRole: "SvgRoot", Name: ptr("Map")}
	if got, want := VoiceOverRoleWords(&FocusedElement{ChromeRole: "SvgRoot"}, "", VoiceOverOptions{}), []string{"graphic"}; !reflect.DeepEqual(got, want) {
		t.Errorf("svg root = %q, want %q", got, want)
	}
	if got, want := AnnounceNVDA(nil, nil, svg, nil), AnnounceNVDA(nil, nil, &FocusedElement{Name: ptr("Map")}, nil); !reflect.DeepEqual(got, want) {
		t.Errorf("NVDA, svg root = %q, want %q as with no internal role", got, want)
	}
	// An <audio>, an <embed>, an <object> and a <canvas> have VoiceOver's
	// words as TetraLogical heard them ("out of audio", "out of group",
	// "out of frame"): the role alone (the session's voRoleWords) and a
	// named one's word (VoiceOverNamedRoleWord). NVDA keeps its own
	// ("grouping", "embedded object", and "graphic" for a canvas without
	// fallback content).
	for _, c := range []struct {
		chromeRole string
		vo         []string // the role alone, unnamed
		name       string
		named      string // a named one's word ("" for none from voHeardWords)
		nvda       []string
	}{
		{"Audio", []string{"group"}, "Podcast", "audio", []string{"Podcast", "grouping"}},
		{"EmbeddedObject", []string{"frame"}, "", "", []string{"embedded object"}},
		{"PluginObject", []string{"frame"}, "", "", []string{"embedded object"}},
		{"Canvas", []string{}, "Chart", "image", []string{"Chart", "graphic"}},
	} {
		if got := VoiceOverRoleWords(&FocusedElement{Role: ptr("generic"), ChromeRole: c.chromeRole}, "", VoiceOverOptions{}); !reflect.DeepEqual(got, c.vo) {
			t.Errorf("VoiceOver %s = %q, want %q", c.chromeRole, got, c.vo)
		}
		if c.named != "" {
			if got, ok := VoiceOverNamedRoleWord("generic", c.chromeRole, c.name); !ok || got != c.named {
				t.Errorf("VoiceOver named %s = %q, %v, want %q", c.chromeRole, got, ok, c.named)
			}
		}
		if got := AnnounceNVDA(nil, nil, &FocusedElement{Role: ptr("generic"), ChromeRole: c.chromeRole, Name: ptr(c.name)}, nil); !reflect.DeepEqual(got, c.nvda) {
			t.Errorf("NVDA %s = %q, want %q", c.chromeRole, got, c.nvda)
		}
	}
}

// A <math> with its expression in VoiceOver's words (VoiceOverMath, set by
// the session) is "math", then the expression, in focus speech and the
// Item Chooser; without, it is "math" alone. NVDA's speech doesn't use the
// words: its math is MathCAT's (MathSpeech).
func TestAnnounceVoiceOverMath(t *testing.T) {
	fe := &FocusedElement{ChromeRole: "MathMLMath", Name: ptr(""), VoiceOverMath: "x squared", MathSpeech: []string{"x", "squared"}}
	if got := Announce(fe, nil, DefaultLanguage); !reflect.DeepEqual(got, []string{"math", "x squared"}) {
		t.Errorf("VoiceOver: %q, want \"math\", \"x squared\"", got)
	}
	without := *fe
	without.VoiceOverMath = ""
	if got := Announce(&without, nil, DefaultLanguage); !reflect.DeepEqual(got, []string{"math"}) {
		t.Errorf("VoiceOver without words: %q, want \"math\"", got)
	}
	if got, want := AnnounceNVDA(nil, nil, fe, nil), AnnounceNVDA(nil, nil, &without, nil); !reflect.DeepEqual(got, want) {
		t.Errorf("NVDA: %q, want %q as without VoiceOver's words", got, want)
	}
	if got := VoiceOverItem(DefaultLanguage, BrowseField{ChromeRole: "MathMLMath", Content: "a over b"}); got != "math a over b" {
		t.Errorf("Item Chooser: %q, want \"math a over b\"", got)
	}
}

// An element clickable by its click handler alone (VoiceOverClickable, set
// by the session) is "clickable" to VoiceOver after its text and role,
// before its position and description, as focus lands on it and as its
// active descendant; not in its role words ("out of …") nor in the rotor or
// Item Chooser. NVDA's focus speech doesn't change; in the merged feed the
// word is VoiceOver's alone.
func TestAnnounceVoiceOverClickable(t *testing.T) {
	div := &FocusedElement{Role: ptr("generic"), Name: ptr("Open settings"), NodeID: 3, VoiceOverClickable: true}
	if got, want := Announce(div, nil, DefaultLanguage), []string{"Open settings", "clickable"}; !reflect.DeepEqual(got, want) {
		t.Errorf("div onclick = %q, want %q", got, want)
	}
	li := &FocusedElement{Role: ptr("listitem"), Name: ptr("Item"), NodeID: 4, PosInSet: ptr(1), SetSize: ptr(2), Description: ptr("More"), VoiceOverClickable: true}
	if got, want := Announce(li, nil, DefaultLanguage), []string{"Item", "clickable", "1 of 2", "More"}; !reflect.DeepEqual(got, want) {
		t.Errorf("li onclick = %q, want %q", got, want)
	}
	h := &FocusedElement{Role: ptr("heading"), Name: ptr("Title"), NodeID: 5, AXState: AXState{Level: ptr(2)}, VoiceOverClickable: true}
	if got := Announce(h, nil, DefaultLanguage); !slices.Equal(got[len(got)-1:], []string{"clickable"}) || slices.Index(got, "clickable") < slices.Index(got, "heading level 2") {
		t.Errorf("heading onclick = %q, want \"clickable\" after the role", got)
	}
	// The same element again, unchanged: nothing.
	if got := Announce(div, div, DefaultLanguage); len(got) != 0 {
		t.Errorf("same element = %q, want nothing", got)
	}
	plain := *div
	plain.VoiceOverClickable = false
	if got := Announce(&plain, nil, DefaultLanguage); slices.Contains(got, "clickable") {
		t.Errorf("not clickable = %q", got)
	}
	ad := &FocusedElement{Role: ptr("listbox"), Name: ptr("Fruit"), NodeID: 10,
		ActiveDescendant: &ActiveDescendant{Role: ptr("generic"), Name: ptr("Apple"), NodeID: 11, VoiceOverClickable: true}}
	if got, want := Announce(ad, nil, DefaultLanguage), []string{"Apple", "clickable"}; !reflect.DeepEqual(got, want) {
		t.Errorf("active descendant = %q, want %q", got, want)
	}
	if got := VoiceOverRoleWords(div, DefaultLanguage, VoiceOverOptions{}); slices.Contains(got, "clickable") {
		t.Errorf("role words = %q, want no clickable", got)
	}
	if got, want := AnnounceNVDA(nil, nil, div, nil), AnnounceNVDA(nil, nil, &plain, nil); !reflect.DeepEqual(got, want) {
		t.Errorf("NVDA = %q, want %q as when not clickable", got, want)
	}
	if got := AnnounceAll(div, nil, DefaultLanguage, nil, nil); !slices.Contains(got, Announcement{Text: "clickable", VoiceOver: true}) || slices.Contains(NVDASaid(got), "clickable") {
		t.Errorf("merged = %v, want clickable VoiceOver's alone", got)
	}
	if got := VoiceOverItem(DefaultLanguage, BrowseField{Role: "generic", Name: "Open settings", Clickable: true}); got != "Open settings" {
		t.Errorf("Item Chooser = %q, want \"Open settings\"", got)
	}

	// Text (VoiceOverControlText) at an effective level of Low leaves out
	// "clickable" (AppleVis, "What does 'Clickable' mean"), on focus and on
	// the VoiceOver cursor; the text control's own level wins over the
	// default. A heading or button keeps it; NVDA doesn't change.
	text := func(l VoiceOverControlLevel) map[string]VoiceOverControlSetting {
		return map[string]VoiceOverControlSetting{VoiceOverControlText: {Verbosity: l}}
	}
	lowDefault := VoiceOverSpeechVerbosityLow
	btn := &FocusedElement{Role: ptr("button"), Name: ptr("Go"), NodeID: 6, VoiceOverClickable: true}
	for _, c := range []struct {
		name string
		fe   *FocusedElement
		o    VoiceOverOptions
		want []string
	}{
		{"text Low", div, VoiceOverOptions{Controls: text(VoiceOverControlLow)}, []string{"Open settings"}},
		{"text Low, cursor", div, VoiceOverOptions{Controls: text(VoiceOverControlLow), Cursor: true}, []string{"Open settings"}},
		{"default Low", div, VoiceOverOptions{SpeechVerbosity: lowDefault}, []string{"Open settings"}},
		{"default Low, text Medium", div, VoiceOverOptions{SpeechVerbosity: lowDefault, Controls: text(VoiceOverControlMedium)}, []string{"Open settings", "clickable"}},
		{"default Medium", div, VoiceOverOptions{SpeechVerbosity: VoiceOverSpeechVerbosityMedium}, []string{"Open settings", "clickable"}},
		{"default High", div, VoiceOverOptions{}, []string{"Open settings", "clickable"}},
		{"paragraph default Low", &FocusedElement{Role: ptr("paragraph"), Name: ptr("Read on"), NodeID: 7, VoiceOverClickable: true},
			VoiceOverOptions{SpeechVerbosity: lowDefault}, []string{"Read on"}},
		{"active descendant default Low", ad, VoiceOverOptions{SpeechVerbosity: lowDefault}, []string{"Apple"}},
		{"button default Low", btn, VoiceOverOptions{SpeechVerbosity: lowDefault}, []string{"Go", "button", "clickable"}},
		{"heading default Low", h, VoiceOverOptions{SpeechVerbosity: lowDefault}, []string{"Title", "heading level 2", "clickable"}},
		{"list item default Low", li, VoiceOverOptions{SpeechVerbosity: lowDefault}, []string{"Item", "clickable", "1 of 2", "More"}},
	} {
		if got := AnnounceWith(c.fe, nil, DefaultLanguage, c.o); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s = %q, want %q", c.name, got, c.want)
		}
	}
	low := VoiceOverOptions{SpeechVerbosity: lowDefault, Controls: text(VoiceOverControlLow)}
	if got, want := AnnounceEachSinceWith(div, nil, div, nil, DefaultLanguage, low, nil, nil), AnnounceAll(div, nil, DefaultLanguage, nil, nil); !reflect.DeepEqual(NVDASaid(got), NVDASaid(want)) {
		t.Errorf("NVDA at VoiceOver's Low = %q, want %q", NVDASaid(got), NVDASaid(want))
	}
}

// VoiceOver follows the highlighted row of a popup Chrome draws for the
// focused element (FocusedElement.NVDAPopup) as its focus: the list box it
// enters with its count, the row's name, "selected" and its place; a
// calendar day's "current date" on today; no hint on a row; back from the
// popup, the element again with its new value and its hint, its
// containers not entered again.
func TestAnnounceVoiceOverPopupRow(t *testing.T) {
	main := []ContextItem{{Role: "main"}}
	field := func(value string, row *FocusedElement) *FocusedElement {
		return &FocusedElement{Role: ptr("combobox"), Name: ptr("Fruit"), Value: ptr(value), NodeID: 5, Context: main, NVDAPopup: row}
	}
	row := func(id int, name string) *FocusedElement {
		return &FocusedElement{Role: ptr("option"), Name: ptr(name), NodeID: -id, AXState: AXState{Selected: ptr(true)},
			PosInSet: ptr(id), SetSize: ptr(3), NVDAPosInSet: id, NVDASetSize: 3, Context: []ContextItem{{Role: "listbox", ListItems: 3}}}
	}
	if got, want := Announce(field("", row(1, "Apple")), field("", nil), ""), []string{"list box", "3 items", "Apple", "selected", "1 of 3"}; !reflect.DeepEqual(got, want) {
		t.Errorf("open = %q, want %q", got, want)
	}
	if got, want := Announce(field("", row(2, "Banana")), field("", row(1, "Apple")), ""), []string{"Banana", "selected", "2 of 3"}; !reflect.DeepEqual(got, want) {
		t.Errorf("move = %q, want %q", got, want)
	}
	if h := VoiceOverHint(field("", row(2, "Banana")), field("", row(1, "Apple")), ""); h != nil {
		t.Errorf("hint on a row = %q, want none", h)
	}
	back := Announce(field("Banana", nil), field("", row(2, "Banana")), "")
	if len(back) == 0 || back[0] != "Fruit" || !slices.Contains(back, "Banana") || slices.Contains(back, "main") {
		t.Errorf("close = %q, want the field alone with its new value", back)
	}
	if h := VoiceOverHint(field("Banana", nil), field("", row(2, "Banana")), ""); h == nil {
		t.Error("close: no hint for the field")
	}
	// NVDA's speech doesn't depend on ListItems.
	if got, want := AnnounceNVDA(nil, nil, field("", row(1, "Apple")), field("", nil)), []string{"list", "Apple", "1 of 3"}; !reflect.DeepEqual(got, want) {
		t.Errorf("NVDA open = %q, want %q", got, want)
	}
	// A calendar day, today.
	date := &FocusedElement{Role: ptr("textbox"), ChromeRole: "Date", Name: ptr("Born"), NodeID: 7, Context: main}
	today := *date
	today.NVDAPopup = &FocusedElement{Role: ptr("gridcell"), Name: ptr("Monday, January 15, 2024"), NodeID: -8, AXState: AXState{Selected: ptr(true), Current: ptr("date")},
		Context: append(slices.Clone(main), ContextItem{Role: "textbox", ChromeRole: "Date", Name: "Born"}, ContextItem{Role: "grid"})}
	if got := Announce(&today, date, ""); !slices.Contains(got, "Monday, January 15, 2024") || !slices.Contains(got, "selected") || !slices.Contains(got, "current date") {
		t.Errorf("today = %q, want the day, selected, current date", got)
	}
}

// VoiceOver with Chrome says the landmark focus enters after the element,
// only the innermost one, and only when it isn't the landmark the
// VoiceOver cursor was in; a toolbar isn't said; a dialog is said before
// the element with its count of items. The moves are those recorded with
// real VoiceOver on macOS 27.2.1 and Chrome 158.
func TestAnnounceVoiceOverLandmarks(t *testing.T) {
	main := ContextItem{Role: "main"}
	note := &FocusedElement{Role: ptr("textbox"), Name: ptr("Note"), NodeID: 1, AXState: AXState{Editable: true}, Context: []ContextItem{main}}
	menu := &FocusedElement{Role: ptr("button"), Name: ptr("Menu"), NodeID: 2, Context: []ContextItem{{Role: "banner"}}}
	home := &FocusedElement{Role: ptr("link"), Name: ptr("Home"), NodeID: 3, Context: []ContextItem{main, {Role: "navigation", Name: "Sections"}}}
	date := &FocusedElement{Role: ptr("button"), Name: ptr("Date"), NodeID: 4, Context: []ContextItem{main, {Role: "region", Name: "Filters"}}}
	region := &FocusedElement{Role: ptr("button"), Name: ptr("Region"), NodeID: 5, Context: []ContextItem{main, {Role: "toolbar", Name: "Filters toolbar"}}}
	back := &FocusedElement{Role: ptr("button"), Name: ptr("Back"), NodeID: 6, Context: []ContextItem{main}}
	opener := &FocusedElement{Role: ptr("button"), Name: ptr("Delete dashboard"), NodeID: 7, Context: []ContextItem{main}}
	cancel := &FocusedElement{Role: ptr("button"), Name: ptr("Cancel"), NodeID: 8,
		Context: []ContextItem{{Role: "dialog", Name: "Delete dashboard", Description: "Delete this dashboard?", DialogItems: 2}}}
	more := &FocusedElement{Role: ptr("button"), Name: ptr("More"), NodeID: 9, Context: []ContextItem{main, {Role: "article"}, {Role: "sectionheader"}}}
	share := &FocusedElement{Role: ptr("button"), Name: ptr("Share"), NodeID: 10, Context: []ContextItem{main, {Role: "article"}, {Role: "sectionfooter"}}}
	for _, c := range []struct {
		name      string
		cur, prev *FocusedElement
		cursor    []ContextItem
		want      []string
	}{
		{"nothing focused, cursor on the web area, into main", note, nil, nil, []string{"Note", "edit text", "main"}},
		{"main to banner", menu, note, note.Context, []string{"Menu", "button", "banner"}},
		{"banner to main", note, menu, menu.Context, []string{"Note", "edit text", "main"}},
		{"main to nav", home, note, note.Context, []string{"link", "Home", "Sections", "navigation"}},
		{"nav to region", date, home, home.Context, []string{"Date", "button", "Filters", "region"}},
		{"region to toolbar in main", region, date, date.Context, []string{"Region", "button", "main"}},
		{"toolbar to main", back, region, region.Context, []string{"Back", "button"}},
		{"into a dialog", cancel, opener, opener.Context, []string{"Delete dashboard", "dialog", "with 2 items", "Cancel", "button"}},
		{"dialog closes, back in main", opener, cancel, cancel.Context, []string{"Delete dashboard", "button", "main"}},
		// After a blur the cursor stays on the item in main (prev nil).
		{"after a blur, cursor in main", note, nil, back.Context, []string{"Note", "edit text"}},
		// Case 03: the cursor read into main before Tab.
		{"cursor read into main", note, nil, []ContextItem{main, {Role: "paragraph"}}, []string{"Note", "edit text"}},
		// The cursor on the landmark itself is in it.
		{"cursor on main itself", note, nil, []ContextItem{main}, []string{"Note", "edit text"}},
		// A scoped <header> / <footer> is no landmark (Chromium's
		// kSectionHeader / kSectionFooter, an AXGroup): said as a group as
		// focus enters it, before the item, and no landmark after it.
		{"main into an article's section header", more, note, note.Context, []string{"article", "section header", "More", "button"}},
		{"section header to section footer", share, more, more.Context, []string{"section footer", "Share", "button"}},
		{"section footer to main", back, share, share.Context, []string{"Back", "button"}},
	} {
		if got := AnnounceAtWith(c.cur, c.prev, c.cursor, "", VoiceOverOptions{}); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: AnnounceAtWith = %q, want %q", c.name, got, c.want)
		}
	}
	// AnnounceWith takes the cursor to have followed focus to prev.
	if got, want := AnnounceWith(note, menu, "", VoiceOverOptions{}), []string{"Note", "edit text", "main"}; !reflect.DeepEqual(got, want) {
		t.Errorf("AnnounceWith banner to main = %q, want %q", got, want)
	}
	if got, want := AnnounceWith(back, region, "", VoiceOverOptions{}), []string{"Back", "button"}; !reflect.DeepEqual(got, want) {
		t.Errorf("AnnounceWith toolbar to main = %q, want %q", got, want)
	}
	// An unknown count leaves "dialog" alone.
	noCount := *cancel
	noCount.Context = []ContextItem{{Role: "dialog", Name: "Delete dashboard"}}
	if got, want := AnnounceWith(&noCount, opener, "", VoiceOverOptions{}), []string{"Delete dashboard", "dialog", "Cancel", "button"}; !reflect.DeepEqual(got, want) {
		t.Errorf("dialog of unknown size = %q, want %q", got, want)
	}
	// An unnamed region or form isn't a landmark: nothing is said of it.
	plain := &FocusedElement{Role: ptr("button"), Name: ptr("Go"), NodeID: 9, Context: []ContextItem{main, {Role: "form"}}}
	if got, want := AnnounceWith(plain, back, "", VoiceOverOptions{}), []string{"Go", "button"}; !reflect.DeepEqual(got, want) {
		t.Errorf("unnamed form = %q, want %q", got, want)
	}
	// A fieldset, a tab list and a log entered are said after the element.
	for _, c := range []struct {
		ctx  ContextItem
		want []string
	}{
		{ContextItem{Role: "group", Name: "Delivery"}, []string{"Express", "button", "Delivery", "group"}},
		{ContextItem{Role: "tablist", Name: "Report views"}, []string{"Express", "button", "Report views", "tab group"}},
		{ContextItem{Role: "log", Name: "Chat messages"}, []string{"Express", "button", "Chat messages", "log"}},
	} {
		fe := &FocusedElement{Role: ptr("button"), Name: ptr("Express"), NodeID: 10, Context: []ContextItem{main, c.ctx}}
		if got := AnnounceWith(fe, back, "", VoiceOverOptions{}); !reflect.DeepEqual(got, c.want) {
			t.Errorf("into %s = %q, want %q", c.ctx.Role, got, c.want)
		}
	}
	// NVDA's speech doesn't depend on the cursor.
	nvda := AnnounceNVDA(nil, nil, note, nil)
	if got := NVDASaid(AnnounceEachSinceAtWith(note, nil, back.Context, note, nil, "", VoiceOverOptions{}, nil, nil)); !reflect.DeepEqual(got, nvda) {
		t.Errorf("NVDA said %q, want %q", got, nvda)
	}
}

// Chrome's image annotation (VoiceOverImageAnnotation, set by the session):
// an eligible image's name has Chrome's prompt after it ("the. To get …"),
// or alone, and VoiceOver says it "Unlabeled graphic", not lowercased and
// over an aria-roledescription; a silently eligible one keeps its name with
// the same role word. A link holding such an image keeps its "link". The
// rotor's and Item Chooser's item and the hint use the same word. NVDA's
// speech doesn't use the status itself, but the role description Chrome on
// Windows gives an image with it (NVDAUnlabeledImageRoleIn), which the
// session sets on NVDA's copy.
func TestVoiceOverUnlabeledImage(t *testing.T) {
	const prompt = "To get missing image descriptions, open the context menu."
	for _, c := range []struct {
		name string
		st   VoiceOverImageAnnotation
		want string
	}{
		{"", VoiceOverImageEligible, prompt},
		{"  ", VoiceOverImageEligible, prompt},
		{"the", VoiceOverImageEligible, "the. " + prompt},
		{"the", VoiceOverImageSilentlyEligible, "the"},
		{"", VoiceOverImageSilentlyEligible, ""},
		{"Red apple", VoiceOverImageNone, "Red apple"},
	} {
		if got := VoiceOverImageName(c.name, c.st); got != c.want {
			t.Errorf("VoiceOverImageName(%q, %d) = %q, want %q", c.name, c.st, got, c.want)
		}
	}
	if got := VoiceOverUnlabeledImageRole(); got != "Unlabeled graphic" {
		t.Errorf("role = %q, want Unlabeled graphic", got)
	}
	eligible := &FocusedElement{Role: ptr("image"), Name: ptr(VoiceOverImageName("", VoiceOverImageEligible)), VoiceOverImageAnnotation: VoiceOverImageEligible}
	if got, want := Announce(eligible, nil, ""), []string{prompt, "Unlabeled graphic"}; !reflect.DeepEqual(got, want) {
		t.Errorf("eligible = %q, want %q", got, want)
	}
	silent := &FocusedElement{Role: ptr("image"), Name: ptr("a.png"), VoiceOverImageAnnotation: VoiceOverImageSilentlyEligible}
	if got, want := Announce(silent, nil, ""), []string{"a.png", "Unlabeled graphic"}; !reflect.DeepEqual(got, want) {
		t.Errorf("silently eligible = %q, want %q", got, want)
	}
	desc := &FocusedElement{Role: ptr("img"), Name: ptr(""), AXState: AXState{RoleDescription: ptr("Chart")}, VoiceOverImageAnnotation: VoiceOverImageSilentlyEligible}
	if got, want := VoiceOverRoleWords(desc, "", VoiceOverOptions{}), []string{"Unlabeled graphic"}; !reflect.DeepEqual(got, want) {
		t.Errorf("with a roledescription = %q, want %q", got, want)
	}
	if got, want := Announce(&FocusedElement{Role: ptr("image"), Name: ptr("a.png")}, nil, ""), []string{"a.png", "image"}; !reflect.DeepEqual(got, want) {
		t.Errorf("no status = %q, want %q", got, want)
	}
	link := &FocusedElement{Role: ptr("link"), Name: ptr(prompt), VoiceOverImageAnnotation: VoiceOverImageEligible}
	// accessibilityRoleDescription looks at the status alone, not the role.
	if got := Announce(link, nil, ""); !slices.Contains(got, "Unlabeled graphic") || slices.Contains(got, "link") || !slices.Contains(got, prompt) {
		t.Errorf("link holding an eligible image = %q, want its prompt and Unlabeled graphic, not link", got)
	}
	if got, want := VoiceOverItem("", BrowseField{Role: "image", Name: prompt, VoiceOverImageAnnotation: VoiceOverImageEligible}), prompt+" Unlabeled graphic"; got != want {
		t.Errorf("item = %q, want %q", got, want)
	}
	if got, want := VoiceOverItem("", BrowseField{Role: "image", VoiceOverImageAnnotation: VoiceOverImageSilentlyEligible}), "Unlabeled graphic"; got != want {
		t.Errorf("silent item = %q, want %q", got, want)
	}
	if got := strings.Join(VoiceOverHint(eligible, nil, ""), " "); !strings.Contains(got, "You are currently on an Unlabeled graphic") {
		t.Errorf("hint = %q, want it on an Unlabeled graphic", got)
	}
	plain := &FocusedElement{Role: ptr("image"), Name: ptr("")}
	marked := &FocusedElement{Role: ptr("image"), Name: ptr(""), VoiceOverImageAnnotation: VoiceOverImageEligible}
	if got, want := AnnounceNVDA(nil, nil, marked, nil), AnnounceNVDA(nil, nil, plain, nil); !reflect.DeepEqual(got, want) {
		t.Errorf("NVDA = %q, want %q as without the status", got, want)
	}
	// NVDA's copy, as the session makes it (nvdaImageFocused): Chrome's
	// prompt in the name and, on Windows, the role description
	// "Unlabeled graphic" (an IA2 roledescription, kept as it is), which
	// NVDA speaks as the role text; the Windows string by Chrome's language.
	for lang, want := range map[Language]string{
		LanguageEnUS: "Unlabeled graphic", LanguageEnGB: "Unlabeled graphic", "": "Unlabeled graphic",
		LanguageDe: "Grafik ohne Label", LanguageFr: "Image sans libellé", LanguageEs: "Gráfico sin descripción",
		LanguageIt: "Immagine senza etichetta", LanguagePtBR: "Elemento gráfico sem etiqueta", LanguageNl: "Ongelabelde afbeelding",
		LanguageJa: "ラベルのない画像", LanguageZhCN: "未加标签的图片", LanguageZhTW: "未標示的圖片", LanguageKo: "라벨이 없는 그래픽",
		LanguageRu: "Графическое изображение без описания", LanguageSv: "Bild utan etikett", LanguagePl: "Grafika bez etykiety",
	} {
		if got := NVDAUnlabeledImageRoleIn(lang); got != want {
			t.Errorf("NVDAUnlabeledImageRoleIn(%q) = %q, want %q", lang, got, want)
		}
	}
	role := NVDAUnlabeledImageRoleIn(LanguageEnUS)
	nvda := &FocusedElement{Role: ptr("image"), Name: ptr(prompt), NodeID: 3, AXState: AXState{RoleDescription: &role}, VoiceOverImageAnnotation: VoiceOverImageEligible}
	if got, want := AnnounceNVDA(nil, nil, nvda, nil), []string{prompt, "Unlabeled graphic"}; !reflect.DeepEqual(got, want) {
		t.Errorf("NVDA, eligible image = %q, want %q", got, want)
	}
	// A graphic inside a link or button, its role text in place of "graphic".
	part := BrowseField{Role: "button", Content: "the", ContentParts: []BrowseContentPart{{Text: "the", Graphic: true, RoleText: role}}}
	if got, want := NVDABrowseEnter(nil, nil, part, BrowseCaret), []string{"button", "Unlabeled graphic", "the"}; !reflect.DeepEqual(got, want) {
		t.Errorf("NVDA, button by line = %q, want %q", got, want)
	}
	if got, want := NVDABrowseEnter(nil, nil, part, BrowseQuickNav), []string{"the", "Unlabeled graphic", "button"}; !reflect.DeepEqual(got, want) {
		t.Errorf("NVDA, button by quick navigation = %q, want %q", got, want)
	}
}

// Focus inside a web component's shadow root (ComponentFocus) is
// VoiceOver's focus too: Chromium's focus is the inner element, never the
// host, so VoiceOver speaks it as any focus ("More", "collapsed",
// "button"), its expanded change as the control read again, and a move
// to another element inside the host as a focus move.
func TestVoiceOverComponentFocus(t *testing.T) {
	host := func(in *FocusedElement) *FocusedElement {
		in.Context = []ContextItem{{Role: "generic"}}
		return &FocusedElement{Role: ptr("generic"), NodeID: 10, NVDAFocus: in, ComponentFocus: true}
	}
	more := func(expanded bool) *FocusedElement {
		return host(&FocusedElement{Role: ptr("button"), Name: ptr("More"), NodeID: 11, AXState: AXState{Expanded: ptr(expanded)}})
	}
	field := host(&FocusedElement{Role: ptr("textbox"), Name: ptr("Name"), NodeID: 12, Description: ptr("Your full name"), AXState: AXState{Editable: true}, VoiceOverTextField: true})
	start := &FocusedElement{Role: ptr("button"), Name: ptr("Start"), NodeID: 1}
	if got := VoiceOverFocus(more(false)); got == nil || got.NodeID != 11 {
		t.Errorf("VoiceOverFocus = %+v, want the inner button", got)
	}
	for _, c := range []struct {
		name      string
		cur, prev *FocusedElement
		want      []string
	}{
		{"focus reaching the host", more(false), start, []string{"More", "collapsed", "button"}},
		{"from nothing", more(false), nil, []string{"More", "collapsed", "button"}},
		{"expanded in place", more(true), more(false), []string{"More", "expanded", "button"}},
		{"moving inside the host", field, more(true), []string{"Name", "edit text", "Your full name"}},
		{"leaving the host", start, field, []string{"Start", "button"}},
	} {
		if got := Announce(c.cur, c.prev, ""); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: VoiceOver %q, want %q", c.name, got, c.want)
		}
	}
	combo := host(&FocusedElement{Role: ptr("combobox"), NodeID: 13, AXState: AXState{Editable: true}, VoiceOverTextField: true})
	if !VoiceOverEditableComboBox(VoiceOverFocus(combo)) || VoiceOverEditableComboBox(combo) {
		t.Error("an editable combo box inside a component: VoiceOver's focus is it, the host isn't one")
	}
}

// Focused reports "generic" for an element whose Chromium role is internal
// and has no nearer ARIA role (a <dl>, a <legend>, a <ruby>, …), where it
// once reported no role: what each screen reader says keys on its Chromium
// role, and is the same either way.
func TestGenericInternalRoleSpeech(t *testing.T) {
	for _, chromeRole := range []string{"DescriptionList", "Legend", "Figcaption", "Ruby", "RubyAnnotation", "LayoutTable", "LayoutTableRow", "LayoutTableCell", "MenuListPopup", "IframePresentational", "SvgRoot"} {
		none := &FocusedElement{ChromeRole: chromeRole, Name: ptr("Fruit")}
		generic := &FocusedElement{Role: ptr("generic"), ChromeRole: chromeRole, Name: ptr("Fruit")}
		if a, b := Announce(none, nil, DefaultLanguage), Announce(generic, nil, DefaultLanguage); !reflect.DeepEqual(a, b) {
			t.Errorf("%s: VoiceOver says %q with role generic, %q with none", chromeRole, b, a)
		}
		if a, b := VoiceOverHint(none, nil, ""), VoiceOverHint(generic, nil, ""); !reflect.DeepEqual(a, b) {
			t.Errorf("%s: VoiceOver's hint is %q with role generic, %q with none", chromeRole, b, a)
		}
		if a, b := AnnounceNVDA(nil, nil, none, nil), AnnounceNVDA(nil, nil, generic, nil); !reflect.DeepEqual(a, b) {
			t.Errorf("%s: NVDA says %q with role generic, %q with none", chromeRole, b, a)
		}
		if a, b := NVDARoleName(none), NVDARoleName(generic); a != b {
			t.Errorf("%s: NVDA's role is %q with role generic, %q with none", chromeRole, b, a)
		}
	}
}

// VoiceOver with Chrome doesn't say a heading or a list box focus enters,
// says only the innermost of the groups entered, and says a group in a list
// box or menu after the item with its place among the parent's children
// (the item in it with no position of its own, the menu around it unsaid):
// the rows recorded with real VoiceOver on macOS 26.7.3 and 27.2.1 (cases
// 37, 43, 51, 52 and 53).
func TestAnnounceVoiceOverContainersOnEntry(t *testing.T) {
	main := ContextItem{Role: "main"}
	start := &FocusedElement{Role: ptr("button"), Name: ptr("Start"), NodeID: 1, Context: []ContextItem{main}}
	selected := AXState{Selected: ptr(true)}
	rename := &FocusedElement{Role: ptr("button"), Name: ptr("Rename document Audit walkthrough document"), NodeID: 2,
		Context: []ContextItem{main, {Role: "heading", Name: "Rename document Audit walkthrough document"}}}
	age := &FocusedElement{Role: ptr("option"), Name: ptr("1-3M"), NodeID: 3, AXState: selected, PosInSet: ptr(1), SetSize: ptr(4),
		Context: []ContextItem{main, {Role: "listbox", Name: "Legend: Customer age", State: AXState{Multiselectable: true}}}}
	dates := ContextItem{Role: "listbox", Name: "Select a date range"}
	year := ContextItem{Role: "group", Name: "YEAR", NameFrom: "aria-labelledby", VoiceOverPosInSet: 2, VoiceOverSetSize: 3}
	allTime := &FocusedElement{Role: ptr("option"), Name: ptr("All time"), NodeID: 4, AXState: selected, PosInSet: ptr(1), SetSize: ptr(3),
		Context: []ContextItem{main, dates}}
	ytd := &FocusedElement{Role: ptr("option"), Name: ptr("This year to date (YTD)"), NodeID: 5, Context: []ContextItem{main, dates, year}}
	thisYear := &FocusedElement{Role: ptr("option"), Name: ptr("This year"), NodeID: 6, Context: []ContextItem{main, dates, year}}
	series := []ContextItem{main, {Role: "group", Name: "Combo chart"}, {Role: "group", Name: "Total Sales, series 1 of 1. Line with 2 data points."}}
	point := &FocusedElement{Role: ptr("button"), Name: ptr("Date - Year: 2021, Total Sales: $642."), NodeID: 7, Context: series}
	drill := ContextItem{Role: "menu", Name: "Choose drill action"}
	quarter := &FocusedElement{Role: ptr("menuitem"), Name: ptr("Date - Quarter/Year"), NodeID: 8, AXState: AXState{HasPopup: ptr("dialog")},
		Context: append(slices.Clone(series), drill, ContextItem{Role: "group", Name: "DRILL DOWN", VoiceOverPosInSet: 1, VoiceOverSetSize: 2})}
	increase := &FocusedElement{Role: ptr("menuitem"), Name: ptr("Increase in 2022"), NodeID: 9,
		Context: append(slices.Clone(series), drill, ContextItem{Role: "group", Name: "EXPLAIN", VoiceOverPosInSet: 2, VoiceOverSetSize: 2})}
	for _, c := range []struct {
		name      string
		cur, prev *FocusedElement
		want      []string
	}{
		{"case 43: a button in a heading", rename, start, []string{"Rename document Audit walkthrough document", "button"}},
		{"case 51: into a multi-select list box", age, start, []string{"1-3M", "selected", "1 of 4"}},
		{"case 37: into a list box with groups", allTime, start, []string{"All time", "selected", "1 of 3"}},
		{"case 37: into its group YEAR", ytd, allTime, []string{"This year to date (YTD)", "YEAR", "group", "2 of 3"}},
		{"case 37: within the group", thisYear, ytd, []string{"This year"}},
		{"case 52: into two nested groups", point, start, []string{"Date - Year: 2021, Total Sales: $642.", "button", "Total Sales, series 1 of 1. Line with 2 data points.", "group"}},
		{"case 52: into a menu's group", quarter, point, []string{"Date - Quarter/Year", "button", "DRILL DOWN", "group", "1 of 2"}},
		{"case 52: to the menu's next group", increase, quarter, []string{"Increase in 2022", "menu item", "EXPLAIN", "group", "2 of 2"}},
	} {
		if got := AnnounceAtWith(c.cur, c.prev, c.prev.Context, "", VoiceOverOptions{}); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: AnnounceAtWith = %q, want %q", c.name, got, c.want)
		}
	}
	// A group in a list box with no measured place says its name and role.
	unplaced := *ytd
	unplaced.Context = []ContextItem{main, dates, {Role: "group", Name: "YEAR"}}
	if got, want := AnnounceAtWith(&unplaced, allTime, allTime.Context, "", VoiceOverOptions{}), []string{"This year to date (YTD)", "YEAR", "group"}; !reflect.DeepEqual(got, want) {
		t.Errorf("group with no place = %q, want %q", got, want)
	}
	// A toolbar, as before, and a group outside a list box or menu, said
	// after the item with no place.
	fieldset := &FocusedElement{Role: ptr("radio"), Name: ptr("Express"), NodeID: 10, PosInSet: ptr(1), SetSize: ptr(2),
		Context: []ContextItem{main, {Role: "group", Name: "Delivery", VoiceOverPosInSet: 1, VoiceOverSetSize: 1}}}
	if got, want := AnnounceAtWith(fieldset, start, start.Context, "", VoiceOverOptions{}), []string{"Express", "radio button", "1 of 2", "Delivery", "group"}; !reflect.DeepEqual(got, want) {
		t.Errorf("fieldset = %q, want %q", got, want)
	}
}

// A focused menu with an active descendant: VoiceOver's focus is the item
// (Chromium's focus on macOS), the menu a container entered, said after it
// with its items' explicit set size (voDescendantFocus, case 50).
func TestAnnounceVoiceOverFocusedMenuActiveDescendant(t *testing.T) {
	main := ContextItem{Role: "main"}
	more := &FocusedElement{Role: ptr("button"), Name: ptr("More actions"), NodeID: 1, Context: []ContextItem{main}}
	inDialog := []ContextItem{main, {Role: "dialog", Name: "Column chart"}}
	menu := func(ad *ActiveDescendant) *FocusedElement {
		return &FocusedElement{Role: ptr("menu"), Name: ptr("Options"), NodeID: 2, Context: inDialog, ActiveDescendant: ad}
	}
	summarize := menu(&ActiveDescendant{Role: ptr("menuitem"), Name: ptr("Summarize"), NodeID: 3, PosInSet: ptr(1), SetSize: ptr(5), AriaSetSize: true})
	ask := menu(&ActiveDescendant{Role: ptr("menuitem"), Name: ptr("Ask about this"), NodeID: 4, PosInSet: ptr(2), SetSize: ptr(5), AriaSetSize: true})
	// No aria-setsize: VoiceOver counts the items itself, and says no count
	// for the menu.
	counted := menu(&ActiveDescendant{Role: ptr("menuitem"), Name: ptr("Summarize"), NodeID: 3, PosInSet: ptr(1), SetSize: ptr(3)})
	// An item in a group in the menu: the group is said, not the menu; the
	// item keeps its explicit position.
	grouped := menu(&ActiveDescendant{Role: ptr("menuitem"), Name: ptr("Product rating"), NodeID: 5, PosInSet: ptr(1), SetSize: ptr(2), AriaSetSize: true,
		AXState: AXState{HasPopup: ptr("dialog")}, Context: []ContextItem{{Role: "group", Name: "Drill down"}}})
	// A missing active descendant leaves the menu the focus.
	missing := menu(&ActiveDescendant{Missing: true})
	// A menu bar follows the same rule.
	bar := &FocusedElement{Role: ptr("menubar"), Name: ptr("Main"), NodeID: 6, Context: []ContextItem{main},
		ActiveDescendant: &ActiveDescendant{Role: ptr("menuitem"), Name: ptr("File"), NodeID: 7, PosInSet: ptr(1), SetSize: ptr(3), AriaSetSize: true}}
	for _, c := range []struct {
		name      string
		cur, prev *FocusedElement
		want      []string
	}{
		{"case 50: Enter", summarize, more, []string{"Column chart", "dialog", "Summarize", "menu item", "1 of 5", "menu", "Options", "5 items"}},
		{"case 50: ArrowDown", ask, summarize, []string{"Ask about this", "menu item", "2 of 5"}},
		{"no aria-setsize", counted, more, []string{"Column chart", "dialog", "Summarize", "menu item", "1 of 3", "menu", "Options"}},
		{"item in a group", grouped, more, []string{"Column chart", "dialog", "Product rating", "button", "1 of 2", "Drill down", "group"}},
		{"missing active descendant", missing, more, []string{"Column chart", "dialog", "Options", "menu"}},
		{"menu bar", bar, more, []string{"File", "menu item", "1 of 3", "menu bar", "Main", "3 items"}},
	} {
		if got := AnnounceAtWith(c.cur, c.prev, c.prev.Context, "", VoiceOverOptions{}); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: AnnounceAtWith = %q, want %q", c.name, got, c.want)
		}
	}
}

// A focused list box with an active descendant: VoiceOver's focus is the
// option, as when the option itself takes focus (Chromium posts its focus
// change for it on macOS), the list box a container entered and not said
// (voDescendantFocus, voUnsaidOnEntry). NVDA is unchanged.
func TestAnnounceVoiceOverFocusedListBoxActiveDescendant(t *testing.T) {
	main := ContextItem{Role: "main"}
	more := &FocusedElement{Role: ptr("button"), Name: ptr("More actions"), NodeID: 1, Context: []ContextItem{main}}
	listbox := func(ad *ActiveDescendant) *FocusedElement {
		return &FocusedElement{Role: ptr("listbox"), Name: ptr("Fruit"), NodeID: 8, Context: []ContextItem{main}, ActiveDescendant: ad}
	}
	apple := listbox(&ActiveDescendant{Role: ptr("option"), Name: ptr("Apple"), NodeID: 9, PosInSet: ptr(1), SetSize: ptr(2),
		AXState: AXState{Selected: ptr(true)}})
	pear := listbox(&ActiveDescendant{Role: ptr("option"), Name: ptr("Pear"), NodeID: 10, PosInSet: ptr(2), SetSize: ptr(2),
		AXState: AXState{Selected: ptr(false)}})
	// An explicit aria-setsize gives the list box no count, unlike a menu.
	explicit := listbox(&ActiveDescendant{Role: ptr("option"), Name: ptr("Apple"), NodeID: 9, PosInSet: ptr(1), SetSize: ptr(3), AriaSetSize: true})
	grouped := listbox(&ActiveDescendant{Role: ptr("option"), Name: ptr("This year"), NodeID: 11, PosInSet: ptr(1), SetSize: ptr(2),
		AXState: AXState{Selected: ptr(true)}, Context: []ContextItem{{Role: "group", Name: "YEAR"}}})
	missing := listbox(&ActiveDescendant{Missing: true})
	ignored := listbox(&ActiveDescendant{Role: ptr("option"), Name: ptr("Apple"), AXState: AXState{Ignored: true}})
	for _, c := range []struct {
		name      string
		cur, prev *FocusedElement
		want      []string
	}{
		{"focus", apple, more, []string{"Apple", "selected", "1 of 2"}},
		{"ArrowDown", pear, apple, []string{"Pear", "2 of 2"}},
		{"aria-setsize", explicit, more, []string{"Apple", "1 of 3"}},
		{"group of the active descendant not said", grouped, more, []string{"This year", "selected", "1 of 2"}},
		{"missing active descendant", missing, more, []string{"Fruit", "list box"}},
		{"ignored active descendant", ignored, more, []string{"Fruit", "list box"}},
	} {
		if got := AnnounceAtWith(c.cur, c.prev, c.prev.Context, "", VoiceOverOptions{}); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: AnnounceAtWith = %q, want %q", c.name, got, c.want)
		}
	}
}
