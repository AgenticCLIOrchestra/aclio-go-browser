package preset

import (
	"strings"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
)

// Browse mode's touch navigation element types are NVDA's registry, in its
// order (heading, its nine levels, then the qn() calls'), with their touch
// labels; NVDASettings.TouchNavigationElements takes only those, once each.
// The touch screen isn't a profile setting, touch.enabled is.
func TestNVDATouchNavigationElements(t *testing.T) {
	els := NVDATouchNavigationElements()
	if len(els) != 46 || els[0] != (NVDATouchElement{Type: "heading", Label: "headings"}) ||
		els[1] != (NVDATouchElement{Type: "heading1", Label: "headings level {i}", Level: 1}) ||
		els[10] != (NVDATouchElement{Type: "table", Label: "tables"}) || els[14] != (NVDATouchElement{Type: "formField", Label: "form fields"}) ||
		els[45] != (NVDATouchElement{Type: "reference", Label: "references"}) {
		t.Errorf("elements %+v", els)
	}
	s := NVDADefaults()
	s.TouchNavigationElements = []string{"heading", "link", "toggleButton"}
	if err := validateNVDASettings(s); err != nil {
		t.Errorf("valid types: %v", err)
	}
	for _, bad := range [][]string{{"headings"}, {"link", "link"}, {"Heading"}} {
		s.TouchNavigationElements = bad
		if err := validateNVDASettings(s); err == nil || !strings.Contains(err.Error(), "TouchNavigationElements") {
			t.Errorf("%q: %v, want an error", bad, err)
		}
	}
	if IsNVDAProfileKey("TouchScreen") || !IsNVDAProfileKey("TouchEnabled") || !IsNVDAProfileKey("TouchNavigationElements") {
		t.Error("profile keys: the touch screen is the machine's, touch.enabled and the touch elements nvda.ini's")
	}
}

// The nvdaTouch action needs a screen reader to hear it and a touch screen.
func TestNVDATouchActionPreset(t *testing.T) {
	p := Blind()
	p.Actions = append(p.Actions, action.TypeNVDATouch)
	if err := Validate(p); err == nil || !strings.Contains(err.Error(), "TouchScreen") {
		t.Errorf("nvdaTouch without a touch screen: %v", err)
	}
	s := NVDADefaults()
	s.TouchScreen = true
	p.NVDASettings = &s
	if err := Validate(p); err != nil {
		t.Errorf("nvdaTouch with a touch screen: %v", err)
	}
	p.Perceive.Focused = false
	if err := Validate(p); err == nil || !strings.Contains(err.Error(), "Perceive.Focused") {
		t.Errorf("nvdaTouch without Perceive.Focused: %v", err)
	}
	if Allows(Blind(), action.TypeNVDATouch) {
		t.Error("blind allows nvdaTouch: it is opt-in")
	}
}
