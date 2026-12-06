package session

import "testing"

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
		{"Control+Alt+Shift+N", key{base: "n", ctrl: true, alt: true, shift: true}},
	} {
		if got := parseKey(c.in); got != c.want {
			t.Errorf("parseKey(%q) = %+v, want %+v", c.in, got, c.want)
		}
	}
}
