package preset

import (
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
	if sub := VoiceOverBrailleSubstitutions(fe, "", VoiceOverOptions{}); sub != nil {
		t.Errorf("no braille attributes: %v, want nil", sub)
	}
	fe.BrailleLabel, fe.BrailleRoleDescription = "OK", "btn"
	sub := VoiceOverBrailleSubstitutions(fe, "", VoiceOverOptions{})
	if got := VoiceOverBrailleLine(AnnounceWith(fe, nil, "", VoiceOverOptions{}), sub); got != "OK btn" {
		t.Errorf("braille %q (%v), want \"OK btn\"", got, sub)
	}
	// Speech is unchanged: the attributes are braille's alone.
	if said := AnnounceWith(fe, nil, "", VoiceOverOptions{}); strings.Join(said, ", ") != "Okay, button" {
		t.Errorf("VoiceOver says %q, want Okay, button", said)
	}
	if said := strings.Join(AnnounceNVDA(nil, nil, fe, nil), ", "); strings.Contains(said, "OK,") || strings.Contains(said, "btn") {
		t.Errorf("NVDA says %q, with a braille attribute", said)
	}
}

func TestVoiceOverBrailleWindow(t *testing.T) {
	line := strings.Repeat("a", VoiceOverBrailleCells) + "bc"
	for _, c := range []struct {
		start int
		want  string
	}{
		{0, strings.Repeat("a", VoiceOverBrailleCells)},
		{VoiceOverBrailleCells, "bc"},
		{len(line), ""},
		{-3, strings.Repeat("a", VoiceOverBrailleCells)},
	} {
		if got := VoiceOverBrailleWindow(line, c.start); got != c.want {
			t.Errorf("start %d: %q, want %q", c.start, got, c.want)
		}
	}
}
