package session

import (
	"reflect"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// descriptionFrom tells the description's source apart in Blink's order:
// aria-describedby (when the tree lists its targets: their text, typed in or
// computed, as an <img>'s alt), aria-description, a title,
// then another native source.
func TestDescriptionFrom(t *testing.T) {
	for _, c := range []struct {
		desc string
		d    describedFrom
		want string
	}{
		{"", describedFrom{Title: "Saves"}, ""},
		{"Enter your name", describedFrom{DescribedBy: true, Title: "Enter your name"}, "aria-describedby"},
		{"opens in a new window", describedFrom{DescribedBy: true}, "aria-describedby"},
		{"Saves the draft", describedFrom{DescribedBy: true, AriaDescription: "Saves the draft", Title: "Saves the draft"}, "aria-describedby"},
		{"Work  address", describedFrom{AriaDescription: "Work address", Title: "Work address"}, "aria-description"},
		{"Saves the draft", describedFrom{Title: " Saves\nthe draft "}, "title"},
		{"Saves the draft", describedFrom{Title: "Other"}, "other"},
		{"Caption", describedFrom{}, "other"},
	} {
		if got := descriptionFrom(c.desc, c.d); got != c.want {
			t.Errorf("descriptionFrom(%q, %+v) = %q, want %q", c.desc, c.d, got, c.want)
		}
	}
}

// VO+Shift+N and VO+Shift+H are VoiceOver's keys, any case; Control+Alt
// isn't VO.
func TestVoiceOverHintKeys(t *testing.T) {
	for _, c := range []struct {
		in   string
		want key
	}{
		{"VO+Shift+N", key{base: "n", vo: true, shift: true}},
		{"vo+shift+h", key{base: "h", vo: true, shift: true}},
		{"Shift+VO+N", key{base: "n", vo: true, shift: true}}, // the modifiers in any order
		{"Control+Alt+Shift+N", key{base: "n", ctrl: true, alt: true, shift: true}},
	} {
		if got := parseKey(c.in); got != c.want {
			t.Errorf("parseKey(%q) = %+v, want %+v", c.in, got, c.want)
		}
	}
}

// "Speak instructions for using the item in the VoiceOver cursor" off leaves
// the help tag alone in the hint after a pause, as "When an item has a help
// tag" has it; hints off (both off) leaves nothing. A group need not be
// marked for a help tag alone.
func TestVoiceOverInstructionsOff(t *testing.T) {
	b := &Browser{announcer: &announcer{}}
	a := b.announcer
	// <button title="Saves the draft">Save</button>
	save := &preset.FocusedElement{Role: ptrStr("button"), Name: ptrStr("Save"), NodeID: 3, Description: ptrStr("Saves the draft"),
		AXState: preset.AXState{DescriptionFrom: "title"}}
	full := []string{"You are currently on a button, inside of HTML content.", "To click this button, press Control-Option-Space.", "To exit this web area, press Control-Option-Shift-Up Arrow.", "Saves the draft"}
	if got := voHintOf(a, save, nil); !reflect.DeepEqual(got, full) || !voHintNeedsGroup(a) || !VoiceOverInstructions(b) {
		t.Errorf("default: hint %q, needs group %v", got, voHintNeedsGroup(a))
	}
	SetVoiceOverInstructions(b, false)
	if VoiceOverInstructions(b) || !a.instructionsOff || voHintNeedsGroup(a) {
		t.Errorf("instructions off: VoiceOverInstructions %v, announcer %v, needs group %v", VoiceOverInstructions(b), a.instructionsOff, voHintNeedsGroup(a))
	}
	for tags, want := range map[preset.VoiceOverHelpTags][]string{
		"":                                {"Saves the draft"},
		preset.VoiceOverHelpTagsSpeakHelp: {"Saves the draft"},
		preset.VoiceOverHelpTagsSpeakNotification: {preset.VoiceOverHelpTagNotification},
		preset.VoiceOverHelpTagsDoNothing:         nil,
	} {
		SetVoiceOverHelpTags(b, tags)
		if got := voHintOf(a, save, nil); !reflect.DeepEqual(got, want) {
			t.Errorf("instructions off, help tags %q: hint %q, want %q", tags, got, want)
		}
		a.hint = nil
		noteItemHint(a, save)
		if !reflect.DeepEqual(a.hint, want) {
			t.Errorf("instructions off, help tags %q: noted %q, want %q", tags, a.hint, want)
		}
	}
	SetVoiceOverHelpTags(b, "")
	SetVoiceOverHints(b, false)
	if got := voHintOf(a, save, nil); got != nil {
		t.Errorf("hints off: hint %q, want none", got)
	}
	SetVoiceOverHints(b, true)
	SetVoiceOverInstructions(b, true)
	if got := voHintOf(a, save, nil); !reflect.DeepEqual(got, full) {
		t.Errorf("instructions back on: hint %q, want %q", got, full)
	}
}

// The VoiceOver cursor on a group it hasn't interacted with (a list with
// items) marks it, so its hint is the instructions to interact with it; an
// empty list (an item of its own) and a leaf aren't marked, and the element
// it was given isn't changed.
func TestVoAsGroupHint(t *testing.T) {
	tr := voTreeOf([]cdpAXNode{
		voAXNode("1", "RootWebArea", true, "Shop", "2", "4", "5"),
		voAXNode("2", "list", false, "Fruit", "3"),
		voAXNode("3", "listitem", false, "", "3t"),
		voAXNode("4", "list", false, ""),
		voAXNode("5", "radio", false, "Small"),
		voAXNode("3t", "StaticText", true, "Apples"),
	})
	list := &preset.FocusedElement{Role: ptrStr("list"), Name: ptrStr("Fruit")}
	got := voAsGroup(tr, tr.byID["2"], list)
	want := []string{"You are currently on a list, inside of HTML content.", "To enter this list, press Control-Option-Shift-Down Arrow.", "To exit this web area, press Control-Option-Shift-Up Arrow."}
	if h := preset.VoiceOverItemHint(got); !reflect.DeepEqual(h, want) {
		t.Errorf("list group: hint %q, want %q", h, want)
	}
	if list.VoiceOverGroup {
		t.Error("voAsGroup changed the element it was given")
	}
	empty := &preset.FocusedElement{Role: ptrStr("list"), Name: ptrStr("")}
	if g := voAsGroup(tr, tr.byID["4"], empty); g.VoiceOverGroup || !reflect.DeepEqual(preset.VoiceOverItemHint(g), []string{"You are currently on a list, inside of HTML content.", "To exit this web area, press Control-Option-Shift-Up Arrow."}) {
		t.Errorf("empty list: marked %v, hint %q", g.VoiceOverGroup, preset.VoiceOverItemHint(g))
	}
	radio := &preset.FocusedElement{Role: ptrStr("radio"), Name: ptrStr("Small")}
	want = []string{"You are currently on a radio button, inside of HTML content.", "To select this option, press Control-Option-Space.", "To exit this web area, press Control-Option-Shift-Up Arrow."}
	if h := preset.VoiceOverItemHint(voAsGroup(tr, tr.byID["5"], radio)); !reflect.DeepEqual(h, want) {
		t.Errorf("radio: hint %q, want %q", h, want)
	}
	if voAsGroup(tr, -1, nil) != nil {
		t.Error("no element: want nil")
	}
	// A group's hint has its role as VoiceOver speaks it, Chromium's role
	// description: a tree grid, a <dl> (Chromium's DescriptionList, no
	// ARIA role) and a <details> (CDP's group).
	tr = voTreeOf([]cdpAXNode{
		voAXNode("1", "RootWebArea", true, "Shop", "2", "4", "6"),
		voAXNode("2", "treegrid", false, "Files", "3"),
		voAXNode("3", "row", false, "a.go"),
		voAXNode("4", "DescriptionList", true, "", "5"),
		voAXNode("5", "term", false, "Tea"),
		voAXNode("6", "group", false, "", "7"),
		voAXNode("7", "button", false, "More"),
	})
	for _, c := range []struct {
		id   string
		fe   *preset.FocusedElement
		role string
	}{
		{"2", &preset.FocusedElement{Role: ptrStr("treegrid"), Name: ptrStr("Files")}, "tree grid"},
		{"4", &preset.FocusedElement{ChromeRole: "DescriptionList", Name: ptrStr("")}, "definition list"},
		{"6", &preset.FocusedElement{Role: ptrStr("group"), Name: ptrStr(""), AXState: preset.AXState{DetailsElement: true}}, "group"},
	} {
		want := []string{"You are currently on a " + c.role + ", inside of HTML content.", "To enter this " + c.role + ", press Control-Option-Shift-Down Arrow.", "To exit this web area, press Control-Option-Shift-Up Arrow."}
		if h := preset.VoiceOverItemHint(voAsGroup(tr, tr.byID[c.id], c.fe)); !reflect.DeepEqual(h, want) {
			t.Errorf("%s group: hint %q, want %q", c.role, h, want)
		}
	}
	// An item read alone has no context: the hint names the group VoiceOver's
	// tree has it in (voInTree), the web area at the top, a row's table
	// (a row has no role word), a <dl> by its internal role.
	tr = voTreeOf([]cdpAXNode{
		voAXNode("1", "RootWebArea", true, "Shop", "2", "5", "8", "10", "12"),
		voAXNode("2", "navigation", false, "Site", "3"),
		voAXNode("3", "list", false, "", "4"),
		voAXNode("4", "listitem", false, "", "4l"),
		voAXNode("4l", "link", false, "Home"),
		voAXNode("5", "table", false, "People", "6"),
		voAXNode("6", "row", false, "", "7"),
		voAXNode("7", "cell", false, "", "7b"),
		voAXNode("7b", "button", false, "Edit"),
		voAXNode("8", "DescriptionList", true, "", "9"),
		voAXNode("9", "heading", false, "Tea"),
		voAXNode("10", "group", false, "", "11"),
		voAXNode("11", "heading", false, "InDetails"),
		voAXNode("12", "region", false, "", "13"),
		voAXNode("13", "button", false, "Next"),
	})
	// Ancestors read for what their role word takes besides the role.
	tr.nodes[tr.byID["10"]].backend, tr.nodes[tr.byID["12"]].backend = 10, 12
	slide := "slide"
	states := func(b int) preset.AXState {
		switch b {
		case 10:
			return preset.AXState{DetailsElement: true}
		case 12:
			return preset.AXState{RoleDescription: &slide}
		}
		return preset.AXState{}
	}
	link := &preset.FocusedElement{Role: ptrStr("link"), Name: ptrStr("Home")}
	for _, c := range []struct {
		id   string
		fe   *preset.FocusedElement
		want string
	}{
		{"4l", link, "You are currently on a link, inside of a list."},
		{"3", &preset.FocusedElement{Role: ptrStr("list"), Name: ptrStr("")}, "You are currently on a list, inside of a navigation."},
		// A landmark VoiceOver reads through (Grouping behavior Standard): it is
		// in it already (vonav.go).
		{"2", &preset.FocusedElement{Role: ptrStr("navigation"), Name: ptrStr("Site")}, "You are currently in a navigation."},
		{"7b", &preset.FocusedElement{Role: ptrStr("button"), Name: ptrStr("Edit")}, "You are currently on a button, inside of a table."},
		{"9", &preset.FocusedElement{Role: ptrStr("heading"), Name: ptrStr("Tea")}, "You are currently on a heading, inside of a definition list."},
		{"11", &preset.FocusedElement{Role: ptrStr("heading"), Name: ptrStr("InDetails")}, "You are currently on a heading, inside of a group."},
		{"13", &preset.FocusedElement{Role: ptrStr("button"), Name: ptrStr("Next")}, "You are currently on a button, inside of a slide."},
	} {
		if h := preset.VoiceOverItemHint(voInTree(tr, tr.byID[c.id], states, voAsGroup(tr, tr.byID[c.id], c.fe))); len(h) == 0 || h[0] != c.want {
			t.Errorf("%s: hint %q, want %q first", c.id, h, c.want)
		}
	}
	if link.Context != nil {
		t.Error("voInTree changed the element it was given")
	}
	// An unnamed region is no landmark: a group's hint. With another
	// Grouping behavior (flatGroups) a landmark is a group like any other.
	nav := &preset.FocusedElement{Role: ptrStr("navigation"), Name: ptrStr("Site")}
	region := &preset.FocusedElement{Role: ptrStr("region"), Name: ptrStr(""), AXState: preset.AXState{RoleDescription: &slide}}
	if g := voAsGroup(tr, tr.byID["12"], region); !g.VoiceOverGroup || g.VoiceOverLandmark {
		t.Errorf("unnamed region: group %v, landmark %v, want a group alone", g.VoiceOverGroup, g.VoiceOverLandmark)
	}
	tr.flatGroups = true
	if g := voAsGroup(tr, tr.byID["2"], nav); !g.VoiceOverGroup || g.VoiceOverLandmark {
		t.Errorf("navigation, groups not Standard: group %v, landmark %v, want a group alone", g.VoiceOverGroup, g.VoiceOverLandmark)
	}
}
