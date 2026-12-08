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
		// A role="document" in an application is outside the page's
		// document too, in one of its own; so is a dialog in an application.
		{&preset.FocusedElement{Role: str("document"), Name: str("Message"), Context: []preset.ContextItem{{Role: "application"}}}, true},
		{&preset.FocusedElement{Role: str("button"), Context: []preset.ContextItem{{Role: "application"}, {Role: "document", Name: "Message"}}}, true},
		{&preset.FocusedElement{Role: str("button"), Context: []preset.ContextItem{{Role: "application"}, {Role: "dialog", Name: "D"}}}, true},
	} {
		if got := inEmbeddedApp(c.fe); got != c.want {
			t.Errorf("inEmbeddedApp(%+v) = %v, want %v", c.fe, got, c.want)
		}
	}
	// Where focus is among NVDA's browse mode documents (innermostApp):
	// "application" in none, else the root of its own, "" in the page's.
	editable := preset.AXState{Editable: true}
	for _, c := range []struct {
		fe        *preset.FocusedElement
		innerDocs bool
		role      string
		name      string
	}{
		{&preset.FocusedElement{Role: str("button")}, true, "", ""},
		{&preset.FocusedElement{Role: str("button"), Context: []preset.ContextItem{{Role: "application", Name: "Editor"}}}, true, "application", ""},
		{&preset.FocusedElement{Role: str("button"), Context: []preset.ContextItem{{Role: "dialog", Name: "Settings"}}}, true, "dialog", "Settings"},
		{&preset.FocusedElement{Role: str("dialog"), Name: str("Settings")}, true, "dialog", "Settings"},
		{&preset.FocusedElement{Role: str("button"), Context: []preset.ContextItem{{Role: "dialog", Name: "Outer"}, {Role: "alertdialog", Name: "Inner"}}}, true, "alertdialog", "Inner"},
		// A dialog in an application: no document of its own.
		{&preset.FocusedElement{Role: str("button"), Context: []preset.ContextItem{{Role: "application"}, {Role: "dialog", Name: "D"}}}, true, "application", ""},
		// A role="document" in an application: its own.
		{&preset.FocusedElement{Role: str("document"), Name: str("Message"), Context: []preset.ContextItem{{Role: "application"}}}, true, "document", "Message"},
		{&preset.FocusedElement{Role: str("link"), Context: []preset.ContextItem{{Role: "application"}, {Role: "document", Name: "Message"}, {Role: "paragraph"}}}, true, "document", "Message"},
		// A dialog in that document has one of its own again.
		{&preset.FocusedElement{Role: str("button"), Context: []preset.ContextItem{{Role: "application"}, {Role: "document", Name: "Message"}, {Role: "dialog", Name: "Inner"}}}, true, "dialog", "Inner"},
		// An application in it has none.
		{&preset.FocusedElement{Role: str("button"), Context: []preset.ContextItem{{Role: "application"}, {Role: "document", Name: "Message"}, {Role: "application"}}}, true, "application", ""},
		// Not an editable document (no READONLY), nor with enableOnPageLoad off.
		{&preset.FocusedElement{Role: str("document"), Name: str("Draft"), AXState: editable, Context: []preset.ContextItem{{Role: "application"}}}, true, "application", ""},
		{&preset.FocusedElement{Role: str("paragraph"), Context: []preset.ContextItem{{Role: "application"}, {Role: "document", State: editable}}}, true, "application", ""},
		{&preset.FocusedElement{Role: str("document"), Name: str("Message"), Context: []preset.ContextItem{{Role: "application"}}}, false, "application", ""},
		// A role="document" in the page is part of the page's.
		{&preset.FocusedElement{Role: str("document"), Name: str("Message")}, true, "", ""},
		{&preset.FocusedElement{Role: str("button"), AXState: preset.AXState{Ignored: true}, Context: []preset.ContextItem{{Role: "dialog"}}}, true, "", ""},
	} {
		role, item := innermostApp(c.fe, c.innerDocs)
		if role != c.role || item.Name != c.name {
			t.Errorf("innermostApp(%+v, %v) = %q, %q, want %q, %q", c.fe, c.innerDocs, role, item.Name, c.role, c.name)
		}
	}
}
