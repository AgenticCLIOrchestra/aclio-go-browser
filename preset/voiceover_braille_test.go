package preset

import (
	"reflect"
	"slices"
	"strings"
	"testing"
)

func TestVoiceOverBrailleLine(t *testing.T) {
	for _, c := range []struct {
		name   string
		spoken []string
		sub    map[string]string
		want   string
	}{
		{"as spoken", []string{"Okay", "button"}, nil, "Okay button"},
		{"label and role", []string{"Okay", "button"}, map[string]string{"Okay": "OK", "button": "btn"}, "OK btn"},
		{"once each", []string{"Okay", "Okay", "button"}, map[string]string{"Okay": "OK"}, "OK Okay button"},
		{"sounds left out", []string{"(sound: link tone)", "Home"}, nil, "Home"},
		{"label for no name", []string{"button"}, map[string]string{"": "OK"}, "OK button"},
		{"collapsed name", []string{"  Okay  now "}, map[string]string{"Okay now": "OK"}, "OK"},
		{"nothing", nil, nil, ""},
	} {
		if got := VoiceOverBrailleLine(c.spoken, c.sub); got != c.want {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
}

func TestVoiceOverBrailleSubstitutions(t *testing.T) {
	role, name := "button", "Okay"
	fe := &FocusedElement{Role: &role, Name: &name}
	fe.BrailleLabel, fe.BrailleRoleDescription = "OK", "bttn"
	sub := VoiceOverBrailleSubstitutions(fe, "", VoiceOverOptions{})
	if got := VoiceOverBrailleLine(AnnounceWith(fe, nil, "", VoiceOverOptions{}), sub); got != "OK bttn" {
		t.Errorf("braille %q (%v), want \"OK bttn\": aria-brailleroledescription wins", got, sub)
	}
	fe.BrailleRoleDescription = ""
	sub = VoiceOverBrailleSubstitutions(fe, "", VoiceOverOptions{})
	if got := VoiceOverBrailleLine(AnnounceWith(fe, nil, "", VoiceOverOptions{}), sub); got != "OK btn" {
		t.Errorf("braille label alone: %q (%v), want \"OK btn\"", got, sub)
	}
	// Speech is unchanged: the attributes are braille's alone.
	if said := AnnounceWith(fe, nil, "", VoiceOverOptions{}); strings.Join(said, ", ") != "Okay, button" {
		t.Errorf("VoiceOver says %q, want Okay, button", said)
	}
	if said := strings.Join(AnnounceNVDA(nil, nil, fe, nil), ", "); strings.Contains(said, "OK,") || strings.Contains(said, "btn") {
		t.Errorf("NVDA says %q, with a braille attribute", said)
	}
}

// Without aria-brailleroledescription the role word is abbreviated after
// the item's text (voBrailleTable); other role words, a name that is a role
// word, and an author's aria-roledescription stay as spoken.
func TestVoiceOverBrailleSubstitutionsAbbreviations(t *testing.T) {
	el := func(role, name string, set func(*FocusedElement)) *FocusedElement {
		fe := &FocusedElement{Role: &role, Name: &name}
		if set != nil {
			set(fe)
		}
		return fe
	}
	level := func(n int) func(*FocusedElement) { return func(fe *FocusedElement) { fe.Level = &n } }
	o := VoiceOverOptions{Cursor: true}
	for _, c := range []struct {
		name string
		fe   *FocusedElement
		want string
	}{
		{"link", el("link", "Home", nil), "Home lnk"},
		{"button", el("button", "Submit", nil), "Submit btn"},
		{"edit text", el("textbox", "Email", nil), "Email ed"},
		{"search field", el("searchbox", "Find", nil), "Find sch"},
		{"heading level 1", el("heading", "Welcome", level(1)), "Welcome 1 hd"},
		{"heading level 3", el("heading", "Intro", level(3)), "Intro 3 hd"},
		{"visited link", el("link", "Home", func(fe *FocusedElement) { fe.Visited = true }), "Home vlnk"},
		{"name is a role word", el("button", "Link", nil), "Link btn"},
		{"unknown: secure edit text", el("textbox", "Password", func(fe *FocusedElement) { fe.Protected = true }), "Password secure edit text"},
		{"unknown: email", el("textbox", "Mail", func(fe *FocusedElement) { fe.InputType = "email" }), "Mail email"},
		{"unknown: checkbox", el("checkbox", "Agree", nil), ""},
		{"author role description", el("button", "Go", func(fe *FocusedElement) { d := "Button"; fe.RoleDescription = &d }), "Go button"},
		{"braille role description wins", el("link", "Home", func(fe *FocusedElement) { fe.BrailleRoleDescription = "LINK" }), "Home LINK"},
	} {
		spoken := AnnounceWith(c.fe, nil, "", o)
		got := VoiceOverBrailleLine(spoken, VoiceOverBrailleSubstitutions(c.fe, "", o))
		if c.want == "" {
			// Not abbreviated: shown as spoken.
			c.want = VoiceOverBrailleLine(spoken, nil)
		}
		if got != c.want {
			t.Errorf("%s: braille %q (spoken %q), want %q", c.name, got, spoken, c.want)
		}
	}
	// Speech is unchanged.
	fe := el("link", "Home", func(fe *FocusedElement) { fe.Visited = true })
	before := AnnounceWith(fe, nil, "", VoiceOverOptions{})
	VoiceOverBrailleSubstitutions(fe, "", VoiceOverOptions{})
	if after := AnnounceWith(fe, nil, "", VoiceOverOptions{}); !reflect.DeepEqual(before, after) || !slices.Contains(after, "visited") || !slices.Contains(after, "link") {
		t.Errorf("VoiceOver says %q after braille, %q before; want visited and link spoken", after, before)
	}
	if sub := VoiceOverBrailleSubstitutions(el("checkbox", "Agree", nil), "", o); sub != nil {
		t.Errorf("checkbox: %v, want nil", sub)
	}
	// In the focus speech's order the role word comes first.
	if got := VoiceOverBrailleLine([]string{"visited", "link", "Home"}, VoiceOverBrailleSubstitutions(fe, "", VoiceOverOptions{})); got != "vlnk Home" {
		t.Errorf("visited link focus: %q, want \"vlnk Home\"", got)
	}
}

func TestVoiceOverBrailleWindow(t *testing.T) {
	line := strings.Repeat("a", VoiceOverBrailleCells) + "bc"
	for _, wrap := range []bool{false, true} {
		for _, c := range []struct {
			start int
			want  string
		}{
			{0, strings.Repeat("a", VoiceOverBrailleCells)},
			{VoiceOverBrailleCells, "bc"},
			{len(line), ""},
			{-3, strings.Repeat("a", VoiceOverBrailleCells)},
		} {
			// A word longer than the display is split either way.
			if got := VoiceOverBrailleWindow(line, c.start, wrap); got != c.want {
				t.Errorf("wrap %v, start %d: %q, want %q", wrap, c.start, got, c.want)
			}
		}
	}

	// Word wrap: a word the window's end would split goes on to the next
	// window, shown after panning; without it, the window ends in it.
	words := strings.Repeat("x", 37) + " fox jumps"
	if got := VoiceOverBrailleWindows(words, true); !reflect.DeepEqual(got, []int{0, 38}) {
		t.Errorf("wrapped windows %v, want [0 38]", got)
	}
	if got := VoiceOverBrailleWindow(words, 0, true); got != strings.Repeat("x", 37)+" " {
		t.Errorf("wrapped first window %q", got)
	}
	if got := VoiceOverBrailleWindow(words, 38, true); got != "fox jumps" {
		t.Errorf("wrapped second window %q, want fox jumps", got)
	}
	if got := VoiceOverBrailleWindows(words, false); !reflect.DeepEqual(got, []int{0, 40}) {
		t.Errorf("unwrapped windows %v, want [0 40]", got)
	}
	if got := VoiceOverBrailleWindow(words, 0, false); got != strings.Repeat("x", 37)+" fo" {
		t.Errorf("unwrapped first window %q", got)
	}
	// A window ending just before a space, or just after one, splits nothing.
	exact := strings.Repeat("y", VoiceOverBrailleCells) + " z"
	if got := VoiceOverBrailleWindows(exact, true); !reflect.DeepEqual(got, []int{0, 40}) {
		t.Errorf("exact windows %v, want [0 40]", got)
	}
	if got := VoiceOverBrailleWindows("", true); !reflect.DeepEqual(got, []int{0}) {
		t.Errorf("empty line windows %v, want [0]", got)
	}
	if got := VoiceOverBrailleWindowAt(words, 39, true); got != 38 {
		t.Errorf("window at cell 39: %d, want 38", got)
	}
	if got := VoiceOverBrailleWindowAt(words, 10, true); got != 0 {
		t.Errorf("window at cell 10: %d, want 0", got)
	}
}

// Multi-item mode: the items side by side, the cursor's cells known, dots
// 7 and 8 under them; the insertion point's dot 8 and dot 7 either side.
func TestVoiceOverBrailleItems(t *testing.T) {
	row := VoiceOverBrailleItems([]string{"Home lnk", "", "OK btn", "News lnk"}, 2)
	if row.Line != "Home lnk OK btn News lnk" || row.From != 9 || row.To != 15 || row.Insertion != -1 {
		t.Fatalf("row %+v", row)
	}
	if got := VoiceOverBrailleShow(row, 0, VoiceOverBrailleLayout{}); got != "Home lnk OK btn News lnk\n         ⣀⣀⣀⣀⣀⣀" {
		t.Errorf("shown %q", got)
	}
	for _, l := range []VoiceOverBrailleLayout{{SingleItem: true}, {CursorDotsOff: true}} {
		if got := VoiceOverBrailleShow(row, 0, l); got != row.Line {
			t.Errorf("%+v: shown %q, want no dots", l, got)
		}
	}
	if got := VoiceOverBrailleItems([]string{"Top heading"}, -1); got.From != got.To {
		t.Errorf("no cursor: %+v", got)
	}

	field := VoiceOverBrailleInsertion(VoiceOverBrailleItems([]string{"Name", "Ann edit text"}, 1), "Ann", 2)
	if field.Insertion != 7 {
		t.Fatalf("insertion %+v, want before cell 7", field)
	}
	if got := VoiceOverBrailleShow(field, 0, VoiceOverBrailleLayout{}); got != "Name Ann edit text\n     ⣀⢀⡀⣀⣀⣀⣀⣀⣀⣀⣀⣀⣀" {
		t.Errorf("insertion shown %q", got)
	}
	if got := VoiceOverBrailleShow(field, 0, VoiceOverBrailleLayout{SingleItem: true}); got != "Name Ann edit text\n      ⢀⡀" {
		t.Errorf("insertion, single item: %q", got)
	}
	if got := VoiceOverBrailleInsertion(field, "Bob", 0); got != field {
		t.Errorf("value not shown: %+v", got)
	}
	if got := VoiceOverBrailleCellsOf("Name Ann\n ⣀"); got != "Name Ann" {
		t.Errorf("cells of: %q", got)
	}
}

// The ancestor context's braille attributes swap its words as the
// element's do.
func TestVoiceOverBrailleContextSubstitutions(t *testing.T) {
	c := ContextItem{Role: "group", Name: "Sort by"}
	if sub := VoiceOverBrailleContextSubstitutions(c, "", VoiceOverOptions{}); sub != nil {
		t.Errorf("no attributes: %v", sub)
	}
	c.State.BrailleLabel, c.State.BrailleRoleDescription = "Sort", "grp"
	sub := VoiceOverBrailleContextSubstitutions(c, "", VoiceOverOptions{})
	if sub["Sort by"] != "Sort" || sub["group"] != "grp" {
		t.Errorf("context substitutions %v", sub)
	}
}
