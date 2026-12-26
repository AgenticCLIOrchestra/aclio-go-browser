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
	if IsNVDAProfileKey("TouchScreen") || !IsNVDAProfileKey("TouchEnabled") || !IsNVDAProfileKey("TouchNavigationElements") ||
		!IsNVDAProfileKey("TouchTyping") || !IsNVDAProfileKey("EdgeGestures") {
		t.Error("profile keys: the touch screen is the machine's, touch.enabled, touchTyping, edgeGestures and the touch elements nvda.ini's")
	}
}

// NVDASettings.Gestures binds NVDA's touch gesture ids ("ts:",
// "ts(mode):"), in any case and "+" order, to NVDA's default-bound
// commands; an id the nvdaTouch action can't make, a touch mode NVDA
// hasn't, another script or the same gesture twice is refused.
func TestNVDATouchGestureBindings(t *testing.T) {
	s := NVDADefaults()
	s.Gestures = map[string]string{
		"ts:flickRightThenLeft":       "dateTime",
		"ts(object):flickDownThenUp":  "nextHeading",
		"TS:Left_FlickRight":          "elementsList",
		"ts:tap+hold":                 "showGui",
		"ts(browse):2finger_pinchIn":  "toggleIncludeLayoutTables",
		"ts(text):double_bottom_tap":  "dateTime",
		"ts:flickRight":               "dateTime",
		"kb:j":                        "nextArticle",
		"ts(object):1finger_hold+tap": "title",
	}
	if err := validateNVDASettings(s); err != nil {
		t.Errorf("valid touch bindings: %v", err)
	}
	for id, script := range map[string]string{
		"ts:swipe":                      "dateTime",    // no such action
		"ts:middle_flickRight":          "dateTime",    // no such edge
		"ts:4finger_flickrightthenleft": "dateTime",    // the action makes none
		"ts(review):flickRight":         "dateTime",    // no such touch mode
		"ts:flickUpThenDown":            "nextArticle", // not one of NVDABoundScripts
		"ts:flickDownThenLeft":          "None",        // unbinding isn't simulated
		"ts:pinchIn":                    "dateTime",    // a pinch is 2finger_
	} {
		s.Gestures = map[string]string{id: script}
		if err := validateNVDASettings(s); err == nil || !strings.Contains(err.Error(), id) {
			t.Errorf("%q: %q: %v, want an error", id, script, err)
		}
	}
	s.Gestures = map[string]string{"ts:hold+tap": "dateTime", "ts:TAP+HOLD": "title"}
	if err := validateNVDASettings(s); err == nil || !strings.Contains(err.Error(), "same touch gesture") {
		t.Errorf("the same gesture twice: %v", err)
	}
	for id, want := range map[string]string{
		"ts:flickRightThenLeft":       "ts:flickrightthenleft",
		"TS(Object):tap+1finger_hold": "ts(object):1finger_hold+tap",
		"ts:left_flickRight":          "ts:left_flickright",
	} {
		if got := NormalizedNVDATouchGestureID(id); got != want {
			t.Errorf("%q normalized: %q, want %q", id, got, want)
		}
	}
	if _, _, g, ok := NVDATouchGestureID("ts(browse):left_2finger_flickUp"); ok {
		t.Errorf("edge before the finger count: %+v, want none (NVDA writes 2finger_left_flickup)", g)
	}
	if mode, _, g, ok := NVDATouchGestureID("ts(browse):2finger_left_flickUp"); !ok || mode != "browse" ||
		g != (NVDATouchGestureOf{Gesture: action.NVDATouchTwoFingerFlickUp, Edge: action.NVDATouchEdgeLeft}) {
		t.Errorf("2finger_left_flickUp: %q %+v %v", mode, g, ok)
	}
	if IsNVDATouchGestureID("kb:t") || !IsNVDATouchGestureID("ts:whatever") {
		t.Error("IsNVDATouchGestureID")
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
