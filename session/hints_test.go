package session

import (
	"reflect"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// descriptionFrom tells the description's source apart in Blink's order:
// aria-describedby (when its targets have text), aria-description, a title,
// then another native source.
func TestDescriptionFrom(t *testing.T) {
	for _, c := range []struct {
		desc string
		d    describedFrom
		want string
	}{
		{"", describedFrom{Title: "Saves"}, ""},
		{"Enter your name", describedFrom{DescribedBy: true, Title: "Enter your name"}, "aria-describedby"},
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
	want := []string{"To start interacting with the items in this list, press Control-Option-Shift-Down Arrow."}
	if h := preset.VoiceOverItemHint(got); !reflect.DeepEqual(h, want) {
		t.Errorf("list group: hint %q, want %q", h, want)
	}
	if list.VoiceOverGroup {
		t.Error("voAsGroup changed the element it was given")
	}
	empty := &preset.FocusedElement{Role: ptrStr("list"), Name: ptrStr("")}
	if g := voAsGroup(tr, tr.byID["4"], empty); g.VoiceOverGroup || preset.VoiceOverItemHint(g) != nil {
		t.Errorf("empty list: marked %v, hint %q", g.VoiceOverGroup, preset.VoiceOverItemHint(g))
	}
	radio := &preset.FocusedElement{Role: ptrStr("radio"), Name: ptrStr("Small")}
	want = []string{"To select this radio button, press Control-Option-Space."}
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
		{"6", &preset.FocusedElement{Role: ptrStr("group"), Name: ptrStr(""), AXState: preset.AXState{DetailsElement: true}}, "details"},
	} {
		want := []string{"To start interacting with the items in this " + c.role + ", press Control-Option-Shift-Down Arrow."}
		if h := preset.VoiceOverItemHint(voAsGroup(tr, tr.byID[c.id], c.fe)); !reflect.DeepEqual(h, want) {
			t.Errorf("%s group: hint %q, want %q", c.role, h, want)
		}
	}
}
