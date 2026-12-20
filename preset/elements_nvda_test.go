package preset

import "testing"

// The Elements List's labels, as NVDA's _getLabelForProperties builds them.
func TestNVDAElementsListLabel(t *testing.T) {
	for _, c := range []struct {
		kind, content string
		f             BrowseField
		want          string
	}{
		{"heading", " Welcome ", BrowseField{Role: "heading", Name: "Welcome"}, "Welcome"},
		{"landmark", "", BrowseField{Role: "navigation", Name: "Primary"}, "Primary; navigation"},
		{"landmark", "", BrowseField{Role: "main"}, "main"},
		// A form, named or not, by its landmark attribute.
		{"landmark", "", BrowseField{Role: "form"}, "form"},
		{"landmark", "", BrowseField{Role: "form", Name: "Prefs"}, "Prefs; form"},
		// A DPUB landmark has no landmark attribute: its name alone.
		{"landmark", "", BrowseField{Role: "doc-chapter", Name: "One"}, "One"},
		// Nor a named region (<section aria-label>, role="region"):
		// aria.landmarkRoles has no region.
		{"landmark", "", BrowseField{Role: "region", Name: "Sales"}, "Sales"},
		{"link", "1", BrowseField{Role: "doc-noteref", Name: "1", AXState: AXState{Visited: true}}, "1; visited"},
		{"link", "terms", BrowseField{Role: "link", Name: "terms", AXState: AXState{Visited: true}}, "terms; visited"},
		{"link", "", BrowseField{Role: "link", Name: "Home"}, "Home"},
		{"link", "", BrowseField{Role: "link"}, "Unlabeled"},
		{"button", "Go", BrowseField{Role: "button", Name: "Go"}, "Go"},
		{"formField", "Go", BrowseField{Role: "button", Name: "Go"}, "Go; button"},
		{"formField", "cats", BrowseField{Role: "textbox", Name: "Query", Value: "cats"}, "Query; edit; cats"},
		{"formField", "", BrowseField{Role: "checkbox", AXState: AXState{Checked: ptr("true")}}, "Unlabeled; check box; checked"},
		{"formField", "", BrowseField{Role: "textbox", ChromeRole: "Date", Name: "Born"}, "Born; date edit"},
		{"formField", "", BrowseField{Role: "textbox", ChromeRole: "InputTime", Name: "At"}, "At; grouping"},
		{"formField", "Ink", BrowseField{Role: "button", ChromeRole: "ColorWell", Name: "Ink"}, "Ink; color chooser"},
	} {
		if got := NVDAElementsListLabel(nil, nil, c.kind, c.f, c.content); got != c.want {
			t.Errorf("%s %+v: %q, want %q", c.kind, c.f, got, c.want)
		}
	}
}
