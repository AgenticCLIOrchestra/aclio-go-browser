package preset

import (
	"fmt"
	"slices"
)

// NVDATouchElement is one of browse mode's touch navigation element types
// (BrowseModeTreeInterceptor._browseTouchNavRegistry, filled by addQuickNav's
// touchLabel): its item type, as NVDASettings.TouchNavigationElements and
// virtualBuffers.browseModeTouchNavigationElements name it, and its touch
// label, the plural NVDA says as a flick down / up selects it and the
// Browse Mode panel's "Touch navigation elements" list shows ("headings").
// A heading level's label is "headings level {i}" with Level set.
type NVDATouchElement struct {
	Type  string
	Label string
	Level int // a heading level's (heading1 to heading9), 0 for the others
}

// nvdaTouchElements are the registry's entries, in browseMode.py's order:
// addQuickNav for heading, then _addQuickNavHeading(range(1, 10)), then
// the other qn() calls.
var nvdaTouchElements = func() []NVDATouchElement {
	out := []NVDATouchElement{{Type: "heading", Label: "headings"}}
	for i := 1; i <= 9; i++ {
		out = append(out, NVDATouchElement{Type: fmt.Sprintf("heading%d", i), Label: "headings level {i}", Level: i})
	}
	for _, e := range [][2]string{
		{"table", "tables"}, {"link", "links"}, {"visitedLink", "visited links"}, {"unvisitedLink", "unvisited links"},
		{"formField", "form fields"}, {"list", "lists"}, {"listItem", "list items"}, {"button", "buttons"},
		{"edit", "edit fields"}, {"frame", "frames"}, {"separator", "separators"}, {"radioButton", "radio buttons"},
		{"comboBox", "combo boxes"}, {"checkBox", "check boxes"}, {"graphic", "graphics"}, {"blockQuote", "block quotes"},
		{"notLinkBlock", "non-link blocks"}, {"landmark", "landmarks"}, {"embeddedObject", "embedded objects"},
		{"annotation", "annotations"}, {"error", "errors"}, {"slider", "sliders"}, {"clickable", "clickable elements"},
		{"article", "articles"}, {"grouping", "groupings"}, {"tab", "tabs"}, {"figure", "figures"},
		{"menuItem", "menu items"}, {"toggleButton", "toggle buttons"}, {"progressBar", "progress bars"},
		{"math", "math formulas"}, {"textParagraph", "text paragraphs"}, {"verticalParagraph", "vertical paragraphs"},
		{"sameStyle", "same style"}, {"differentStyle", "different style"}, {"reference", "references"},
	} {
		out = append(out, NVDATouchElement{Type: e[0], Label: e[1]})
	}
	return out
}()

// NVDATouchNavigationElements are browse mode's touch navigation element
// types, in NVDA's order (the registry's, which the Browse Mode panel lists
// and a flick down cycles in).
func NVDATouchNavigationElements() []NVDATouchElement { return slices.Clone(nvdaTouchElements) }

// nvdaTouchDefaultElements is configSpec's
// browseModeTouchNavigationElements default.
var nvdaTouchDefaultElements = []string{"heading", "link", "formField", "list", "table"}

// NVDATouchNavigationElementsOf are the element types s enables for
// browse mode touch navigation: its TouchNavigationElements, NVDA's
// default for nil.
func NVDATouchNavigationElementsOf(s NVDASettings) []string {
	if s.TouchNavigationElements == nil {
		return slices.Clone(nvdaTouchDefaultElements)
	}
	return slices.Clone(s.TouchNavigationElements)
}

// IsNVDATouchNavigationElement reports whether t is one of
// NVDATouchNavigationElements' types.
func IsNVDATouchNavigationElement(t string) bool {
	return slices.ContainsFunc(nvdaTouchElements, func(e NVDATouchElement) bool { return e.Type == t })
}

// validateNVDATouchNavigationElements refuses an element type browse mode's
// touch navigation doesn't have, and one given twice.
func validateNVDATouchNavigationElements(types []string) []error {
	var errs []error
	seen := map[string]bool{}
	for _, t := range types {
		switch {
		case !IsNVDATouchNavigationElement(t):
			errs = append(errs, fmt.Errorf("NVDASettings.TouchNavigationElements: unknown element type %q", t))
		case seen[t]:
			errs = append(errs, fmt.Errorf("NVDASettings.TouchNavigationElements: %q given twice", t))
		}
		seen[t] = true
	}
	return errs
}
