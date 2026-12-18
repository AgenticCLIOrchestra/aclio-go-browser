package session

import (
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// With "Always allow keyboard commands to navigate websites" off, Quick Nav
// leaves the arrows to a composite widget that moves with them and every
// Quick Nav key to a role="application"; elsewhere, with the setting on, for
// VO keys and for two arrows together, Quick Nav keeps them.
func TestVoiceOverQuickNavLeavesKey(t *testing.T) {
	listbox := &preset.FocusedElement{Role: ptrStr("listbox"), ActiveDescendant: &preset.ActiveDescendant{Role: ptrStr("option")}}
	option := &preset.FocusedElement{Role: ptrStr("option"), Context: []preset.ContextItem{{Role: "listbox"}}}
	inApp := &preset.FocusedElement{Role: ptrStr("button"), Context: []preset.ContextItem{{Role: "main"}, {Role: "application"}}}
	button := &preset.FocusedElement{Role: ptrStr("button"), Context: []preset.ContextItem{{Role: "main"}}}
	field := &preset.FocusedElement{Role: ptrStr("textbox"), Context: []preset.ContextItem{{Role: "application"}}}
	field.Editable = true
	for _, c := range []struct {
		name   string
		fe     *preset.FocusedElement
		always bool
		key    string
		chord  string
		want   bool
	}{
		{"ArrowDown in a list box", listbox, false, "ArrowDown", "", true},
		{"ArrowUp on a list box option", option, false, "ArrowUp", "", true},
		{"Shift+ArrowRight in a list box", listbox, false, "Shift+ArrowRight", "", true},
		{"ArrowDown in a list box, always allow", listbox, true, "ArrowDown", "", false},
		{"two arrows in a list box", listbox, false, "ArrowLeft+ArrowUp", "Left+Up", false},
		{"VO+ArrowDown in a list box", listbox, false, "VO+ArrowDown", "", false},
		{"ArrowRight on a plain button", button, false, "ArrowRight", "", false},
		{"a letter in a list box", listbox, false, "h", "", false},
		{"ArrowDown in an application", inApp, false, "ArrowDown", "", true},
		{"a letter in an application", inApp, false, "h", "", true},
		{"a letter in an application, always allow", inApp, true, "h", "", false},
		{"a letter on a plain button", button, false, "h", "", false},
		{"a letter in a text field", field, false, "h", "", false}, // single-key Quick Nav doesn't take it anyway
	} {
		a := &announcer{last: c.fe, vo: &voState{arrows: true, single: true}, voWeb: voWebSettings{alwaysAllowKeys: c.always}}
		if got := voQuickNavLeavesKey(a, parseKey(c.key), c.chord); got != c.want {
			t.Errorf("%s: leaves the key %v, want %v", c.name, got, c.want)
		}
	}
	// Quick Nav off for the kind of key: nothing to leave.
	a := &announcer{last: listbox, vo: &voState{single: true}}
	if voQuickNavLeavesKey(a, parseKey("ArrowDown"), "") {
		t.Error("ArrowDown with arrow-key Quick Nav off: want Quick Nav not involved")
	}
	if !voPageTakesChars(&announcer{last: inApp, vo: &voState{single: true}}) || voPageTakesChars(&announcer{last: listbox, vo: &voState{single: true}}) {
		t.Error("voPageTakesChars: want true in an application only")
	}
	// With "Always allow typing in text fields" off, a letter in a text
	// field is single-key Quick Nav's: a role="application" still leaves it
	// to the page (with "Always allow keyboard commands" off), a plain field
	// doesn't (Quick Nav takes it).
	plainField := &preset.FocusedElement{Role: ptrStr("textbox")}
	plainField.Editable = true
	for _, c := range []struct {
		name string
		fe   *preset.FocusedElement
		want bool
	}{
		{"a letter in a text field in an application, typing not always allowed", field, true},
		{"a letter in a plain text field, typing not always allowed", plainField, false},
	} {
		a := &announcer{last: c.fe, vo: &voState{arrows: true, single: true}, voQuickNav: voQuickNavSettings{typingOff: true}}
		if got := voQuickNavLeavesKey(a, parseKey("h"), ""); got != c.want {
			t.Errorf("%s: leaves the key %v, want %v", c.name, got, c.want)
		}
	}
}
