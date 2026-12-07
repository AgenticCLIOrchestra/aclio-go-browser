package preset

import (
	"strings"
	"testing"
)

// VoiceOver's Verbosity > Announcements settings: "" (the default) or one of
// VoiceOver Utility's, in its order.
func TestValidateVoiceOverAnnouncements(t *testing.T) {
	p := Blind()
	if err := Validate(p); err != nil {
		t.Fatalf("defaults: %v", err)
	}
	for _, s := range VoiceOverStatusChangesSettings() {
		p.VoiceOverStatusChanges = s
		if err := Validate(p); err != nil {
			t.Errorf("VoiceOverStatusChanges %q: %v", s, err)
		}
	}
	for _, s := range VoiceOverProgressChangesSettings() {
		p.VoiceOverProgressChanges = s
		if err := Validate(p); err != nil {
			t.Errorf("VoiceOverProgressChanges %q: %v", s, err)
		}
	}
	for _, s := range VoiceOverRowChangesSettings() {
		p.VoiceOverRowChanges = s
		if err := Validate(p); err != nil {
			t.Errorf("VoiceOverRowChanges %q: %v", s, err)
		}
	}
	if got := VoiceOverStatusChangesSettings(); len(got) != 3 || got[0] != VoiceOverStatusPlayTone || got[1] != VoiceOverStatusSpeakText || got[2] != VoiceOverStatusDoNothing {
		t.Errorf("status settings %q, want VoiceOver Utility's order", got)
	}
	p.VoiceOverStatusChanges = "speak"
	p.VoiceOverProgressChanges = "Speak Update"
	p.VoiceOverRowChanges = "beep"
	err := Validate(p)
	if err == nil {
		t.Fatal("want error for unknown VoiceOver announcement settings")
	}
	for _, want := range []string{`VoiceOverStatusChanges: unknown setting "speak"`,
		`VoiceOverProgressChanges: unknown setting "Speak Update"`, `VoiceOverRowChanges: unknown setting "beep"`} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q lacks %q", err, want)
		}
	}
}

// A row count change is worded as a table's size is.
func TestVoiceOverRowCount(t *testing.T) {
	for rows, want := range map[int]string{0: "0 rows", 1: "1 row", 3: "3 rows", -1: "0 rows"} {
		if got := VoiceOverRowCount(rows); got != want {
			t.Errorf("VoiceOverRowCount(%d) = %q, want %q", rows, got, want)
		}
	}
	if got, want := tableSizeVoiceOver("table", 3, 2), VoiceOverRowCount(3)+", 2 columns"; got != want {
		t.Errorf("table size %q, want it to start with %q", got, want)
	}
}

// A progress bar's value as VoiceOver hears it: its valuetext, else its
// value as a percentage of its range (0 to 100 when Chromium gives none);
// anything else isn't one.
func TestVoiceOverProgressValue(t *testing.T) {
	for _, c := range []struct {
		fe   *FocusedElement
		want string
		ok   bool
	}{
		{&FocusedElement{Role: ptr("progressbar"), Value: ptr("40")}, "40 percent", true},
		{&FocusedElement{Role: ptr("progressbar"), Value: ptr("40"), AXState: AXState{ValueMin: ptr(0.0), ValueMax: ptr(200.0)}}, "20 percent", true},
		{&FocusedElement{Role: ptr("progressbar"), Value: ptr("0.4000000059604645"), AXState: AXState{ValueMin: ptr(0.0), ValueMax: ptr(1.0)}}, "40 percent", true},
		{&FocusedElement{Role: ptr("progressbar"), Value: ptr("2"), Aria: map[string]string{"aria-valuetext": "Step 2"}}, "Step 2", true},
		{&FocusedElement{Role: ptr("progressbar"), Value: ptr("2"), AXState: AXState{ValueText: ptr("Step 2")}}, "Step 2", true},
		{&FocusedElement{Role: ptr("slider"), Value: ptr("40")}, "", false},
		{nil, "", false},
	} {
		if got, ok := VoiceOverProgressValue(c.fe); got != c.want || ok != c.ok {
			t.Errorf("%+v: %q %v, want %q %v", c.fe, got, ok, c.want, c.ok)
		}
	}
}

// NVDA's progress value (its beeps and speech) stays Chromium's value, not
// VoiceOver's percentage.
func TestNVDAProgressValueUnchanged(t *testing.T) {
	fe := &FocusedElement{Role: ptr("progressbar"), Value: ptr("40"), AXState: AXState{ValueMin: ptr(0.0), ValueMax: ptr(200.0)}}
	if got, ok := NVDAProgressValue(fe); got != "40" || !ok {
		t.Errorf("NVDAProgressValue = %q %v, want \"40\" true", got, ok)
	}
}
