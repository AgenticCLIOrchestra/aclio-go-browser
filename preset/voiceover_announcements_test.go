package preset

import (
	"slices"
	"strings"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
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
	for _, s := range VoiceOverSizeUnitsSettings() {
		p.VoiceOverSizeUnits = s
		if err := Validate(p); err != nil {
			t.Errorf("VoiceOverSizeUnits %q: %v", s, err)
		}
	}
	if got := VoiceOverStatusChangesSettings(); len(got) != 3 || got[0] != VoiceOverStatusPlayTone || got[1] != VoiceOverStatusSpeakText || got[2] != VoiceOverStatusDoNothing {
		t.Errorf("status settings %q, want VoiceOver Utility's order", got)
	}
	// "Speak size and position in": Inches, Millimetres, or Points.
	if got := VoiceOverSizeUnitsSettings(); len(got) != 3 || got[0] != VoiceOverSizeInches || got[1] != VoiceOverSizeMillimeters || got[2] != VoiceOverSizePoints {
		t.Errorf("size unit settings %q, want VoiceOver Utility's order", got)
	}
	for _, s := range VoiceOverModifierSettings() {
		p.VoiceOverModifier = s
		if err := Validate(p); err != nil {
			t.Errorf("VoiceOverModifier %q: %v", s, err)
		}
	}
	// Caps Lock is VoiceOver's under "caps lock" and either; "" (the
	// default) and "control option" leave it the keyboard's.
	for m, want := range map[VoiceOverModifier]bool{"": false, VoiceOverModifierControlOption: false, VoiceOverModifierCapsLock: true, VoiceOverModifierEither: true} {
		if m.CapsLock() != want {
			t.Errorf("VoiceOverModifier(%q).CapsLock() = %v, want %v", m, !want, want)
		}
	}
	p.VoiceOverStatusChanges = "speak"
	p.VoiceOverProgressChanges = "Speak Update"
	p.VoiceOverRowChanges = "beep"
	p.VoiceOverSizeUnits = "Inches"
	p.VoiceOverModifier = "Caps Lock"
	err := Validate(p)
	if err == nil {
		t.Fatal("want error for unknown VoiceOver announcement settings")
	}
	for _, want := range []string{`VoiceOverStatusChanges: unknown setting "speak"`,
		`VoiceOverProgressChanges: unknown setting "Speak Update"`, `VoiceOverRowChanges: unknown setting "beep"`,
		`VoiceOverSizeUnits: unknown setting "Inches"`, `VoiceOverModifier: unknown setting "Caps Lock"`} {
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
	if got, want := tableSizeVoiceOver("table", 3, 2), "2 columns, "+VoiceOverRowCount(3); got != want {
		t.Errorf("table size %q, want it to end with %q", got, want)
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

// VoiceOver Utility's Navigation settings: "" (the default) or one of
// VoiceOver Utility's, in its order; an unknown one is refused.
func TestValidateVoiceOverNavigation(t *testing.T) {
	p := Blind()
	for _, v := range VoiceOverInitialPositionSettings() {
		p.VoiceOverInitialPosition = v
		if err := Validate(p); err != nil {
			t.Errorf("VoiceOverInitialPosition %q: %v", v, err)
		}
	}
	for _, v := range VoiceOverGroupingSettings() {
		p.VoiceOverGrouping = v
		if err := Validate(p); err != nil {
			t.Errorf("VoiceOverGrouping %q: %v", v, err)
		}
	}
	for _, v := range VoiceOverMousePointerSettings() {
		p.VoiceOverMousePointer = v
		if err := Validate(p); err != nil {
			t.Errorf("VoiceOverMousePointer %q: %v", v, err)
		}
	}
	p.VoiceOverCursorTrackingOff, p.VoiceOverCursorWrapping, p.VoiceOverSkipRedundantLabels = true, true, true
	p.VoiceOverTabInteractOff, p.VoiceOverFastSearching = true, true
	if err := Validate(p); err != nil {
		t.Errorf("Navigation switches on: %v", err)
	}
	// "Enable fast searching"'s key: "", "left" or "right", Left Command
	// first (and the default), as the pop-up lists them.
	for _, v := range append(VoiceOverFastSearchKeySettings(), "") {
		p.VoiceOverFastSearchKey = v
		if err := Validate(p); err != nil {
			t.Errorf("VoiceOverFastSearchKey %q: %v", v, err)
		}
	}
	if got := VoiceOverFastSearchKeySettings(); len(got) != 2 || got[0] != VoiceOverFastSearchLeft || got[1] != VoiceOverFastSearchRight {
		t.Errorf("fast search key settings %q, want left, right", got)
	}
	for _, c := range []struct {
		k           VoiceOverFastSearchKey
		right, left bool
	}{{"", false, true}, {VoiceOverFastSearchLeft, false, true}, {VoiceOverFastSearchRight, true, false}} {
		if c.k.Takes(true) != c.right || c.k.Takes(false) != c.left {
			t.Errorf("%q takes right %v, left %v; want %v, %v", c.k, c.k.Takes(true), c.k.Takes(false), c.right, c.left)
		}
	}
	p.VoiceOverFastSearchKey = "Right Command Key"
	if err := Validate(p); err == nil || !strings.Contains(err.Error(), `VoiceOverFastSearchKey: unknown setting "Right Command Key"`) {
		t.Errorf("error %v, want the unknown fast search key setting", err)
	}
	p.VoiceOverFastSearchKey = ""
	if got := VoiceOverGroupingSettings(); len(got) != 4 || got[0] != VoiceOverGroupingStandard || got[1] != VoiceOverGroupingBookend ||
		got[2] != VoiceOverGroupingAnnounce || got[3] != VoiceOverGroupingIgnore {
		t.Errorf("grouping settings %q, want VoiceOver Utility's order", got)
	}
	if got := VoiceOverMousePointerSettings(); len(got) != 3 || got[0] != VoiceOverPointerIgnores || got[1] != VoiceOverPointerFollows || got[2] != VoiceOverPointerMoves {
		t.Errorf("mouse pointer settings %q, want VoiceOver Utility's order", got)
	}
	if got := VoiceOverInitialPositionSettings(); len(got) != 2 || got[0] != VoiceOverInitialFocused || got[1] != VoiceOverInitialFirstItem {
		t.Errorf("initial position settings %q, want VoiceOver Utility's order", got)
	}
	p.VoiceOverInitialPosition = "first item"
	p.VoiceOverGrouping = "Bookend"
	p.VoiceOverMousePointer = "follow"
	err := Validate(p)
	if err == nil {
		t.Fatal("want error for unknown VoiceOver Navigation settings")
	}
	for _, want := range []string{`VoiceOverInitialPosition: unknown setting "first item"`,
		`VoiceOverGrouping: unknown setting "Bookend"`, `VoiceOverMousePointer: unknown setting "follow"`} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q lacks %q", err, want)
		}
	}
}

// TestValidateVoiceOverQuickNav checks VoiceOver Utility's Commands > Quick
// Nav options: "Left and right arrow keys" is "" (the default) or one of its
// four choices, in VoiceOver Utility's order; the two switches are any value.
func TestValidateVoiceOverQuickNav(t *testing.T) {
	p := Blind()
	for _, v := range append(VoiceOverQuickNavLeftRightSettings(), "") {
		p.VoiceOverQuickNavLeftRight = v
		if err := Validate(p); err != nil {
			t.Errorf("VoiceOverQuickNavLeftRight %q: %v", v, err)
		}
	}
	if got := VoiceOverQuickNavLeftRightSettings(); len(got) != 4 || got[0] != VoiceOverLeftRightArrow || got[1] != VoiceOverLeftRightSingle ||
		got[2] != VoiceOverLeftRightBoth || got[3] != VoiceOverLeftRightNothing {
		t.Errorf("Left and right arrow keys settings %q, want VoiceOver Utility's order", got)
	}
	p.VoiceOverQuickNavTypingOff, p.VoiceOverQuickNavToggleTone = true, true
	if err := Validate(p); err != nil {
		t.Errorf("Quick Nav switches on: %v", err)
	}
	p.VoiceOverQuickNavLeftRight = "toggle"
	err := Validate(p)
	if err == nil || !strings.Contains(err.Error(), `VoiceOverQuickNavLeftRight: unknown setting "toggle"`) {
		t.Errorf("error %v, want the unknown Left and right arrow keys setting", err)
	}
}

// TestValidateVoiceOverTrackpadOptions checks VoiceOver Utility's Commands >
// Trackpad Options: off (the defaults) in any preset; on, each needs the
// voGesture action (Trackpad Commander), which the blind preset allows.
func TestValidateVoiceOverTrackpadOptions(t *testing.T) {
	p := Blind()
	if !Allows(p, action.TypeVOGesture) {
		t.Fatal("the blind preset doesn't allow voGesture")
	}
	p.VoiceOverTrackpadScrollContent, p.VoiceOverTrackpadAutoSelect, p.VoiceOverTrackpadPauseSpeech = true, true, true
	if err := Validate(p); err != nil {
		t.Errorf("Trackpad Options on with voGesture: %v", err)
	}
	p.Actions = slices.DeleteFunc(slices.Clone(p.Actions), func(a action.Type) bool { return a == action.TypeVOGesture })
	err := Validate(p)
	for _, name := range []string{"VoiceOverTrackpadScrollContent", "VoiceOverTrackpadAutoSelect", "VoiceOverTrackpadPauseSpeech"} {
		if want := name + " needs the voGesture action"; err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("error %v, want %q", err, want)
		}
	}
	p.VoiceOverTrackpadScrollContent, p.VoiceOverTrackpadAutoSelect, p.VoiceOverTrackpadPauseSpeech = false, false, false
	if err := Validate(p); err != nil {
		t.Errorf("Trackpad Options off without voGesture: %v", err)
	}
}

// TestValidateVoiceOverCommandsCategory checks VoiceOver Utility's Commands
// category's "Also control VoiceOver with" switches and "Which option key":
// the switches any value (Trackpad needing the voGesture action), the pop-up
// "" or one of its three choices, "right" (Apple's default) first, and the
// side rule each choice makes.
func TestValidateVoiceOverCommandsCategory(t *testing.T) {
	p := Blind()
	p.VoiceOverOptionKeyCommands, p.VoiceOverNumPadCommander, p.VoiceOverTrackpadCommander = true, true, true
	for _, v := range append(VoiceOverWhichOptionKeySettings(), "") {
		p.VoiceOverWhichOptionKey = v
		if err := Validate(p); err != nil {
			t.Errorf("VoiceOverWhichOptionKey %q: %v", v, err)
		}
	}
	if got := VoiceOverWhichOptionKeySettings(); len(got) != 3 || got[0] != VoiceOverOptionKeyRight || got[1] != VoiceOverOptionKeyLeft || got[2] != VoiceOverOptionKeyEither {
		t.Errorf("Which option key settings %q, want right, left, either", got)
	}
	for _, c := range []struct {
		w           VoiceOverWhichOptionKey
		right, left bool
	}{
		{"", true, false}, {VoiceOverOptionKeyRight, true, false},
		{VoiceOverOptionKeyLeft, false, true}, {VoiceOverOptionKeyEither, true, true},
	} {
		if c.w.Takes(true) != c.right || c.w.Takes(false) != c.left {
			t.Errorf("%q takes right %v, left %v; want %v, %v", c.w, c.w.Takes(true), c.w.Takes(false), c.right, c.left)
		}
	}
	p.VoiceOverWhichOptionKey = "Right Option"
	err := Validate(p)
	if err == nil || !strings.Contains(err.Error(), `VoiceOverWhichOptionKey: unknown setting "Right Option"`) {
		t.Errorf("error %v, want the unknown Which option key setting", err)
	}
	p.VoiceOverWhichOptionKey = ""
	p.Actions = slices.DeleteFunc(slices.Clone(p.Actions), func(a action.Type) bool { return a == action.TypeVOGesture })
	err = Validate(p)
	if want := "VoiceOverTrackpadCommander needs the voGesture action"; err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("error %v, want %q", err, want)
	}
	if err != nil && (strings.Contains(err.Error(), "VoiceOverOptionKeyCommands") || strings.Contains(err.Error(), "VoiceOverNumPadCommander")) {
		t.Errorf("error %v: Option Key and NumPad need no gesture", err)
	}
	p.VoiceOverTrackpadCommander = false
	if err := Validate(p); err != nil {
		t.Errorf("Option Key and NumPad on without voGesture: %v", err)
	}
}
