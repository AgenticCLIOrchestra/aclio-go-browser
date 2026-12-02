package session

import (
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// The focus is outside the page's browse mode document in (or on) an
// application, dialog or embedded object.
func TestInEmbeddedApp(t *testing.T) {
	str := func(s string) *string { return &s }
	for _, c := range []struct {
		fe   *preset.FocusedElement
		want bool
	}{
		{nil, false},
		{&preset.FocusedElement{Role: str("button")}, false},
		{&preset.FocusedElement{Role: str("button"), Context: []preset.ContextItem{{Role: "main"}}}, false},
		{&preset.FocusedElement{Role: str("button"), Context: []preset.ContextItem{{Role: "application", Name: "Editor"}}}, true},
		{&preset.FocusedElement{Role: str("button"), Context: []preset.ContextItem{{Role: "dialog"}}}, true},
		{&preset.FocusedElement{Role: str("application")}, true},
		{&preset.FocusedElement{Role: str("generic"), ChromeRole: "EmbeddedObject"}, true},
		{&preset.FocusedElement{Role: str("button"), AXState: preset.AXState{Ignored: true}, Context: []preset.ContextItem{{Role: "dialog"}}}, false},
	} {
		if got := inEmbeddedApp(c.fe); got != c.want {
			t.Errorf("inEmbeddedApp(%+v) = %v, want %v", c.fe, got, c.want)
		}
	}
}
