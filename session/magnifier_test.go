package session

import (
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// The magnifier's, braille's, touch support's and reload plugins' keys say
// what NVDA says, keep the state they cycle for the next press, and
// NVDA+Control+C / NVDA+Control+R save and revert it; the screen curtain
// stops and restarts the magnifier. Time passes as clock says.
func TestMagnifierAndBrailleKeys(t *testing.T) {
	now := time.Date(2026, 12, 15, 9, 0, 0, 0, time.Local)
	saved := clock
	clock = func() time.Time { return now }
	t.Cleanup(func() { clock = saved })
	b := &Browser{}
	b.announcer = &announcer{nvda: nvdaOf(b)}
	st := b.nvda
	s := preset.NVDADefaults()
	s.ScreenCurtainWarnOnLoad, s.ScreenCurtainPlayToggleSounds = false, false
	SetNVDASettings(b, &s)
	expect := func(key string, want ...string) string {
		t.Helper()
		b.announcer.said = nil
		handled, result, err := nvdaKey(b, key)
		if err != nil || !handled || result == nil {
			t.Fatalf("%s: handled %v, result %v, err %v", key, handled, result, err)
		}
		if strings.Contains(*result, "not simulated") {
			t.Errorf("%s: result %q", key, *result)
		}
		if got := preset.NVDASaid(b.announcer.said); !reflect.DeepEqual(got, want) && !(len(got) == 0 && len(want) == 0) {
			t.Errorf("%s: NVDA %q, want %q", key, got, want)
		}
		return *result
	}
	// curtain is NVDA+Control+Escape pressed repeats times before (its
	// script needs a page, which this test has none of).
	curtain := func(repeats int, want ...string) {
		t.Helper()
		b.announcer.said = nil
		toggleScreenCurtain(b.announcer, repeats)
		st.lastKey = ""
		if got := preset.NVDASaid(b.announcer.said); !reflect.DeepEqual(got, want) {
			t.Errorf("NVDA+Control+Escape (%d): NVDA %q, want %q", repeats, got, want)
		}
	}

	// The magnifier, off.
	expect("NVDA+Shift+i", "Cannot cycle color filters when Magnifier is not active.")
	expect("NVDA+Shift+l", "Cannot show screen overview when Magnifier is not active.")
	expect("NVDA+Shift+-", "Cannot zoom out when Magnifier is not active.")
	// Zooming in starts it, at its zoom.
	expect("NVDA+Shift+=", "Magnifier enabled")
	if !st.magnifier.running || !st.magnifierConf.enabled || st.magnifierConf.zoomLevel() != 200 {
		t.Errorf("after zooming in: %+v, %+v", st.magnifier, st.magnifierConf)
	}
	expect("NVDA+Shift+=", "2.5x")
	for _, want := range []string{"2.0x", "1.5x", "1.0x", "1.0x"} {
		expect("NVDA+Shift+-", want)
	}
	expect("NVDA+Shift+=", "1.5x")
	expect("NVDA+Shift+i", "Color filter Grayscale")
	expect("NVDA+Shift+i", "Color filter Inverted")
	expect("NVDA+Shift+i", "Color filter Normal")
	expect("NVDA+Shift+i", "Color filter Grayscale")
	// The overview, then back to normal view once it has zoomed back.
	expect("NVDA+Shift+l", "Showing entire screen")
	now = now.Add(time.Second)
	expect("NVDA+Shift+l", "The screen overview is already active")
	now = now.Add(2 * time.Second)
	expect("NVDA+Control+F3", "Back to normal view", "Plugins reloaded")
	expect("NVDA+Shift+w", "Magnifier disabled")
	expect("NVDA+Shift+w", "Magnifier enabled")

	// The screen curtain stops it silently, it can't start under the
	// curtain, and the curtain going off starts it again.
	curtain(0, "Temporary Screen curtain, enabled until next restart")
	if st.magnifier.running || !st.magnifierConf.enabled {
		t.Errorf("under the curtain: %+v, %+v", st.magnifier, st.magnifierConf)
	}
	expect("NVDA+Shift+i", "Cannot cycle color filters when Magnifier is not active.")
	expect("NVDA+Shift+w", "Cannot enable magnifier. Please disable screen curtain first.")
	curtain(0, "Screen curtain disabled")
	if !st.magnifier.running || !st.magnifierConf.enabled {
		t.Errorf("after the curtain: %+v, %+v", st.magnifier, st.magnifierConf)
	}

	// Braille.
	expect("NVDA+Control+t", "Braille tethered to focus")
	expect("NVDA+Control+t", "Braille tethered to review")
	expect("NVDA+Control+t", "Braille tethered automatically")
	expect("NVDA+Control+t", "Braille tethered to focus")
	expect("NVDA+Alt+l", "Scroll rate 50")
	expect("NVDA+Alt+j", "Scroll rate 47")
	expect("NVDA+Alt+j", "Scroll rate 45")
	// Automatic scroll: disabled only while the enabling call is pending.
	expect("NVDA+Alt+k", "Automatic scrolling enabled")
	now = now.Add(time.Second)
	expect("NVDA+Alt+k", "Automatic scrolling disabled")
	expect("NVDA+Alt+k", "Automatic scrolling enabled")
	now = now.Add(5 * time.Second)
	expect("NVDA+Alt+k", "Automatic scrolling enabled")
	expect("NVDA+Alt+t", "Braille mode display speech output")
	expect("NVDA+Control+t", "Action unavailable while the braille mode is set to speech output")
	now = now.Add(5 * time.Second)
	// Speech output: the call is made at once, so it never stays pending.
	expect("NVDA+Alt+k", "Automatic scrolling enabled")
	expect("NVDA+Alt+k", "Automatic scrolling enabled")
	expect("NVDA+Alt+t", "Braille mode follow cursors")
	expect("NVDA+Control+Alt+t", "Touch interaction not supported")

	// Saved and reverted with the configuration.
	expect("NVDA+Control+c", "Configuration saved")
	expect("NVDA+Shift+w", "Magnifier disabled")
	expect("NVDA+Control+t", "Braille tethered to review")
	expect("NVDA+Alt+l", "Scroll rate 47")
	expect("NVDA+Control+r", "Configuration applied")
	if !st.magnifier.running || st.magnifierConf.filter != filterGrayscale || st.magnifierConf.zoomLevel() != 150 || st.brailleConf.tether != tetherFocus || st.brailleConf.autoScrollRate() != 9.5 {
		t.Errorf("after NVDA+Control+R: %+v, %+v, %+v", st.magnifier, st.magnifierConf, st.brailleConf)
	}
	expect("NVDA+Shift+i", "Color filter Inverted")
	expect("NVDA+Control+r", "Configuration applied")
	expect("NVDA+Control+r")
	expect("NVDA+Control+r", "Configuration restored to factory defaults")
	if st.magnifier.running || st.magnifierConf != (magnifierConfig{}) || st.brailleConf != (brailleConfig{}) {
		t.Errorf("after factory defaults: %+v, %+v, %+v", st.magnifier, st.magnifierConf, st.brailleConf)
	}
	SetNVDASettings(b, &s) // the curtain's warning off again
	// A saved enabled magnifier under the screen curtain: the revert can't
	// start it, and magnifier.enabled goes off.
	expect("NVDA+Shift+w", "Magnifier enabled")
	expect("NVDA+Control+c", "Configuration saved")
	curtain(0, "Temporary Screen curtain, enabled until next restart")
	curtain(1, "Screen curtain enabled")
	expect("NVDA+Control+r", "Configuration applied") // the curtain's configuration has it off
	if st.curtain.running || !st.magnifier.running {
		t.Errorf("after reverting with the curtain off in the configuration: curtain %v, magnifier %+v", st.curtain.running, st.magnifier)
	}
	curtain(0, "Temporary Screen curtain, enabled until next restart")
	expect("NVDA+Shift+i", "Cannot cycle color filters when Magnifier is not active.")
	curtain(1, "Screen curtain enabled")
	expect("NVDA+Control+c", "Configuration saved")
	expect("NVDA+Control+r", "Configuration applied")
	if !st.curtain.running || st.magnifier.running || st.magnifierConf.enabled {
		t.Errorf("after reverting under the curtain: curtain %v, magnifier %+v, %+v", st.curtain.running, st.magnifier, st.magnifierConf)
	}

	// The keys of windows the simulation doesn't have say so, each.
	for _, k := range []string{"NVDA+Control+Z", "NVDA+Alt+R", "NVDA+Alt+Tab", "NVDA+Control+A"} {
		b.announcer.said = nil
		handled, result, _ := nvdaKey(b, k)
		if !handled || result == nil || !strings.HasPrefix(*result, "NVDA command not simulated: "+k) || len(b.announcer.said) != 0 {
			t.Errorf("%s: handled %v, result %v, said %+v", k, handled, result, b.announcer.said)
		}
	}

	// Asleep, the keys reach the page; in input help they are described.
	if err := setNVDAMode(b, action.NVDAModeSleep); err != nil {
		t.Fatal(err)
	}
	if handled, _, _ := nvdaKey(b, "NVDA+Shift+w"); handled {
		t.Error("asleep, NVDA+Shift+W was handled by NVDA")
	}
	setNVDAMode(b, action.NVDAModeFocus)
	nvdaKey(b, "NVDA+1")
	b.announcer.said = nil
	nvdaKey(b, "NVDA+Shift+w")
	if got := preset.NVDASaid(b.announcer.said); len(got) == 0 || !strings.Contains(got[len(got)-1], "Toggle the magnifier on and off") {
		t.Errorf("input help, NVDA+Shift+W: %q", got)
	}
}

// With a touch screen (NVDASettings.TouchScreen), NVDA+Control+Alt+T
// toggles touch.enabled, on by default ("Touch interaction disabled", then
// "enabled"), saved and reverted with the configuration; a new touch
// handler starts in object mode, and a 3-finger tap cycles text and object
// mode (browse mode needs a browse mode document). With touch off, NVDA
// takes no gesture. Input help describes a gesture instead, Speak command
// keys says its name first, and asleep NVDA does nothing with it. Without a
// touch screen, NVDA takes none.
func TestNVDATouchSupportKey(t *testing.T) {
	b := &Browser{}
	b.announcer = &announcer{nvda: nvdaOf(b)}
	st := b.nvda
	s := preset.NVDADefaults()
	s.TouchScreen = true
	SetNVDASettings(b, &s)
	expect := func(key string, want ...string) string {
		t.Helper()
		b.announcer.said = nil
		handled, result, err := nvdaKey(b, key)
		if err != nil || !handled || result == nil {
			t.Fatalf("%s: handled %v, result %v, err %v", key, handled, result, err)
		}
		if got := preset.NVDASaid(b.announcer.said); !reflect.DeepEqual(got, want) && !(len(got) == 0 && len(want) == 0) {
			t.Errorf("%s: NVDA %q, want %q", key, got, want)
		}
		return *result
	}
	touch := func(g action.NVDATouchGestureName, want ...string) string {
		t.Helper()
		b.announcer.said = nil
		result, err := nvdaTouchGesture(b, g, nil, "")
		if err != nil || result == nil {
			t.Fatalf("%s: result %v, err %v", g, result, err)
		}
		if got := preset.NVDASaid(b.announcer.said); !reflect.DeepEqual(got, want) && !(len(got) == 0 && len(want) == 0) {
			t.Errorf("%s: NVDA %q, want %q", g, got, want)
		}
		return *result
	}

	if res := expect("NVDA+Control+Alt+t", "Touch interaction disabled"); !strings.Contains(res, "touch.enabled") || st.settings.TouchEnabled {
		t.Errorf("NVDA+Control+Alt+T: %q, touch.enabled %v", res, st.settings.TouchEnabled)
	}
	if res := touch(action.NVDATouchThreeFingerTap); !strings.Contains(res, "touch interaction is off") {
		t.Errorf("3 finger tap with touch off: %q", res)
	}
	expect("NVDA+Control+Alt+t", "Touch interaction enabled")
	if !st.settings.TouchEnabled || !st.touch.on || st.touch.mode != touchModeObject {
		t.Errorf("enabled: touch.enabled %v, handler %+v", st.settings.TouchEnabled, st.touch)
	}
	touch(action.NVDATouchThreeFingerTap, "text mode")
	touch(action.NVDATouchThreeFingerTap, "object mode")
	touch(action.NVDATouchThreeFingerTap, "text mode")
	// A gesture text mode binds nothing to does nothing.
	if res := touch(action.NVDATouchTwoFingerFlickUp); !strings.Contains(res, "binds nothing") {
		t.Errorf("2 finger flick up in text mode: %q", res)
	}
	touch(action.NVDATouchHoverUp) // touch_hoverUp's text mode binding is the review cursor's current word: no page, no text
	// Saved and reverted; the handler the revert starts is in object mode.
	expect("NVDA+Control+c", "Configuration saved")
	expect("NVDA+Control+Alt+t", "Touch interaction disabled")
	expect("NVDA+Control+r", "Configuration applied")
	touch(action.NVDATouchThreeFingerTap, "text mode")
	if !st.settings.TouchEnabled {
		t.Error("after NVDA+Control+R: touch.enabled off")
	}

	// Speak command keys: the gesture's name, then what it does.
	st.settings.SpeakCommandKeys = true
	touch(action.NVDATouchThreeFingerTap, "3 finger tap", "object mode")
	st.settings.SpeakCommandKeys = false

	// Input help: the gesture's name and its script's description, as the
	// touch mode binds it; a hover isn't reported.
	nvdaKey(b, "NVDA+1")
	touch(action.NVDATouchThreeFingerTap, "3 finger tap", "Cycles between available touch modes")
	touch(action.NVDATouchTwoFingerFlickRight, "2 finger flick right", "Moves the navigator object to the next object")
	touch(action.NVDATouchFlickUp, "flick up", "Moves the navigator object to the object containing it")
	touch(action.NVDATouchDoubleTap, "double tap", "Performs the default action on the current navigator object (example: presses it if it is a button).")
	touch(action.NVDATouchTwoFingerDoubleTap, "2 finger double tap", "Shows the NVDA menu")
	touch(action.NVDATouchTapAndHold, "tap and hold", "Clicks the right mouse button at the current touch position. This is generally used to activate a context menu.")
	touch(action.NVDATouchTap, "tap", "Reports the object and content directly under your finger")
	touch(action.NVDATouchHover)
	touch(action.NVDATouchHoverUp, "hover up")
	if st.touch.mode != touchModeObject {
		t.Errorf("input help changed the touch mode: %v", st.touch.mode)
	}
	expect("NVDA+Control+Alt+t", "NVDA plus ctrl plus alt plus t", "Toggles the support of touch interaction")
	nvdaKey(b, "NVDA+1")
	st.touch.mode = touchModeText
	nvdaKey(b, "NVDA+1")
	touch(action.NVDATouchFlickDown, "flick down", "Moves the review cursor to the next line of the current navigator object and speaks it")
	touch(action.NVDATouchThreeFingerFlickDown, "3 finger flick down", "Reads from the review cursor up to the end of the current text, moving the review cursor as it goes")
	nvdaKey(b, "NVDA+1")

	// Asleep, nothing.
	if err := setNVDAMode(b, action.NVDAModeSleep); err != nil {
		t.Fatal(err)
	}
	if res := touch(action.NVDATouchThreeFingerTap); !strings.Contains(res, "asleep") || st.touch.mode != touchModeText {
		t.Errorf("asleep: %q, mode %v", res, st.touch.mode)
	}
	setNVDAMode(b, action.NVDAModeFocus)

	// Without a touch screen: not supported, and no gesture.
	s.TouchScreen = false
	SetNVDASettings(b, &s)
	expect("NVDA+Control+Alt+t", "Touch interaction not supported")
	if res := touch(action.NVDATouchThreeFingerTap); !strings.Contains(res, "no touch screen") {
		t.Errorf("3 finger tap without a touch screen: %q", res)
	}
}

// NVDA's 2026.3 touch gestures (hold, the pinches, the sequential flicks,
// an edge's) do nothing unbound; bound in NVDASettings.Gestures ("ts:",
// "ts(mode):") they run the script as its key does, Speak command keys
// saying their name first, input help naming them and the script. An edge
// gesture's binding fires only with EdgeGestures on; off, the edge is
// dropped. Touch typing mode leaves hover up's nothing as it was.
func TestNVDATouchBoundGestures(t *testing.T) {
	b := &Browser{}
	b.announcer = &announcer{nvda: nvdaOf(b)}
	st := b.nvda
	s := preset.NVDADefaults()
	s.TouchScreen = true
	s.Gestures = map[string]string{
		"ts:flickRightThenLeft":           "toggleSpeakCommandKeys",
		"ts(object):Left_flickUpThenDown": "toggleSpeakTypedWords",
		"ts(text):2finger_pinchOut":       "toggleSpeakCommandKeys",
		"ts:hold+tap":                     "nextHeading", // browse mode's: no browse mode document here
	}
	SetNVDASettings(b, &s)
	touch := func(g action.NVDATouchGestureName, edge action.NVDATouchEdge, want ...string) string {
		t.Helper()
		b.announcer.said = nil
		result, err := nvdaTouchGesture(b, g, nil, edge)
		if err != nil || result == nil {
			t.Fatalf("%s: result %v, err %v", g, result, err)
		}
		if got := preset.NVDASaid(b.announcer.said); !reflect.DeepEqual(got, want) && !(len(got) == 0 && len(want) == 0) {
			t.Errorf("%s from %q: NVDA %q, want %q (%q)", g, edge, got, want, *result)
		}
		return *result
	}
	// Object mode, a new handler's.
	if res := touch(action.NVDATouchFlickRightThenLeft, "", "speak command keys on"); !strings.Contains(res, "NVDA ran toggleSpeakCommandKeys") {
		t.Errorf("bound flick right then left: %q", res)
	}
	touch(action.NVDATouchFlickRightThenLeft, "", "flick right then left", "speak command keys off")
	// Unbound: nothing, said or done.
	for _, g := range []action.NVDATouchGestureName{action.NVDATouchFlickLeftThenRight, action.NVDATouchPinchIn, action.NVDATouchFlickDownThenUp} {
		if res := touch(g, ""); !strings.Contains(res, "binds nothing") {
			t.Errorf("unbound %s: %q", g, res)
		}
	}
	// ts(text): only in text mode.
	if res := touch(action.NVDATouchPinchOut, ""); !strings.Contains(res, "binds nothing") {
		t.Errorf("2 finger pinch out in object mode: %q", res)
	}
	// A browse mode script with no browse mode document runs nothing.
	if res := touch(action.NVDATouchHold, ""); !strings.Contains(res, "binds nothing") {
		t.Errorf("hold + tap bound to nextHeading, no document: %q", res)
	}
	// The edge binding: with edge gestures off, the edge is dropped (the
	// plain flick up then down, bound to nothing).
	typed := st.settings.SpeakTypedWords
	if res := touch(action.NVDATouchFlickUpThenDown, action.NVDATouchEdgeLeft); !strings.Contains(res, "binds nothing") || !strings.Contains(res, "edge gestures are off") {
		t.Errorf("edge gesture with edge gestures off: %q", res)
	}
	st.settings.EdgeGestures = true
	if res := touch(action.NVDATouchFlickUpThenDown, action.NVDATouchEdgeLeft, "Speak typed words Only in edit controls"); !strings.Contains(res, "NVDA ran toggleSpeakTypedWords") || st.settings.SpeakTypedWords == typed {
		t.Errorf("edge gesture with edge gestures on: %q, typed words %v", res, st.settings.SpeakTypedWords)
	}
	// Another edge, or none, isn't bound.
	touch(action.NVDATouchFlickUpThenDown, action.NVDATouchEdgeRight)
	touch(action.NVDATouchFlickUpThenDown, "")
	// An edge's tap isn't the plain tap: NVDA binds nothing to it.
	if res := touch(action.NVDATouchThreeFingerTap, action.NVDATouchEdgeTop); !strings.Contains(res, "binds nothing") || st.touch.mode != touchModeObject {
		t.Errorf("3 finger top edge tap: %q, mode %v", res, st.touch.mode)
	}
	// Input help names the gesture, and the script it is bound to.
	nvdaKey(b, "NVDA+1")
	touch(action.NVDATouchFlickRightThenLeft, "", "flick right then left", "Toggles on and off the speaking of command keys")
	touch(action.NVDATouchFlickUpThenDown, action.NVDATouchEdgeLeft, "left edge flick up then down", "Cycles through options for when to speak typed words.")
	touch(action.NVDATouchPinchIn, "", "2 finger pinch in")
	touch(action.NVDATouchHold, action.NVDATouchEdgeBottom, "hold plus bottom edge tap") // input help speaks at symbol level all
	nvdaKey(b, "NVDA+1")
	// Text mode: ts(text):2finger_pinchOut.
	touch(action.NVDATouchThreeFingerTap, "", "text mode")
	touch(action.NVDATouchPinchOut, "", "speak command keys on")
	st.settings.SpeakCommandKeys = false
	// Touch typing mode: hover up still finds no touch keyboard key.
	touch(action.NVDATouchThreeFingerTap, "", "object mode")
	if res := touch(action.NVDATouchHoverUp, ""); !strings.Contains(res, "touch typing mode is off") {
		t.Errorf("hover up, touch typing off: %q", res)
	}
	st.settings.TouchTyping = true
	if res := touch(action.NVDATouchHoverUp, ""); !strings.Contains(res, "touch typing mode on") {
		t.Errorf("hover up, touch typing on: %q", res)
	}
}

// A touch gesture's name is NVDA's (TouchInputGesture's display text), and
// browse mode's touch element types are its registry's, "default" first.
func TestNVDATouchGestureNames(t *testing.T) {
	for g, want := range map[action.NVDATouchGestureName]string{
		action.NVDATouchTap: "tap", action.NVDATouchHoverDown: "hover down", action.NVDATouchDoubleTap: "double tap",
		action.NVDATouchTapAndHold: "tap and hold", action.NVDATouchTwoFingerDoubleTap: "2 finger double tap",
		action.NVDATouchThreeFingerTap: "3 finger tap", action.NVDATouchTwoFingerFlickLeft: "2 finger flick left",
		action.NVDATouchThreeFingerFlickDown: "3 finger flick down", action.NVDATouchFlickUp: "flick up",
		action.NVDATouchHold: "hold + tap", action.NVDATouchPinchIn: "2 finger pinch in", action.NVDATouchPinchOut: "2 finger pinch out",
		action.NVDATouchFlickRightThenLeft: "flick right then left", action.NVDATouchFlickUpThenRight: "flick up then right",
		action.NVDATouchFlickDownThenLeft: "flick down then left", action.NVDATouchFlickLeftThenUp: "flick left then up",
	} {
		if got := nvdaTouchGestureName(nil, g, ""); got != want {
			t.Errorf("%s: %q, want %q", g, got, want)
		}
	}
	// From an edge: "{edgeLabel} {action}", then the plural and the fingers.
	for _, c := range []struct {
		g    action.NVDATouchGestureName
		edge action.NVDATouchEdge
		want string
	}{
		{action.NVDATouchFlickRight, action.NVDATouchEdgeLeft, "left edge flick right"},
		{action.NVDATouchFlickRightThenLeft, action.NVDATouchEdgeRight, "right edge flick right then left"},
		{action.NVDATouchDoubleTap, action.NVDATouchEdgeTop, "double top edge tap"},
		{action.NVDATouchTwoFingerFlickUp, action.NVDATouchEdgeBottom, "2 finger bottom edge flick up"},
		{action.NVDATouchHold, action.NVDATouchEdgeLeft, "hold + left edge tap"},
	} {
		if got := nvdaTouchGestureName(nil, c.g, c.edge); got != c.want {
			t.Errorf("%s from %s: %q, want %q", c.g, c.edge, got, c.want)
		}
	}
	// The Input Gestures dialog: "{main} ({source})", source "Touch screen"
	// and, for one touch mode's, its label.
	for id, want := range map[string]string{
		"ts:flickRightThenLeft":       "flick right then left (Touch screen)",
		"ts(object):left_flickRight":  "left edge flick right (Touch screen, object mode)",
		"TS(browse):tap+1finger_hold": "hold + tap (Touch screen, browse mode)",
		"ts(text):2finger_pinchIn":    "2 finger pinch in (Touch screen, text mode)",
	} {
		if got := gestureDisplay(nil, id); got != want {
			t.Errorf("%s in the Input Gestures dialog: %q, want %q", id, got, want)
		}
		if got := normalizeGestureID(id); got != preset.NormalizedNVDATouchGestureID(id) {
			t.Errorf("%s normalized: %q", id, got)
		}
	}
	for _, g := range action.NVDATouchGestures() {
		_, _, act, _, _ := action.NVDATouchParts(g)
		if _, ok := nvdaTouchActionNames[act]; !ok {
			t.Errorf("%s has no display name", g)
		}
	}
	// The scripts each touch mode binds.
	for _, c := range []struct {
		mode nvdaTouchMode
		g    action.NVDATouchGestureName
		want nvdaTouchScript
	}{
		{touchModeObject, action.NVDATouchFlickUp, nvdaTouchScript{kind: touchKey, key: "NVDA+numpad8"}},
		{touchModeObject, action.NVDATouchFlickDown, nvdaTouchScript{kind: touchKey, key: "NVDA+numpad2"}},
		{touchModeObject, action.NVDATouchTwoFingerFlickRight, nvdaTouchScript{kind: touchKey, key: "NVDA+numpad6"}},
		{touchModeObject, action.NVDATouchTwoFingerFlickLeft, nvdaTouchScript{kind: touchKey, key: "NVDA+numpad4"}},
		{touchModeObject, action.NVDATouchFlickRight, nvdaTouchScript{kind: touchKey, key: "NVDA+numpad3"}},
		{touchModeObject, action.NVDATouchFlickLeft, nvdaTouchScript{kind: touchKey, key: "NVDA+numpad9"}},
		{touchModeObject, action.NVDATouchTwoFingerFlickUp, nvdaTouchScript{kind: touchKey, key: "NVDA+numpad7"}},
		{touchModeObject, action.NVDATouchTwoFingerFlickDown, nvdaTouchScript{kind: touchKey, key: "NVDA+numpad1"}},
		{touchModeObject, action.NVDATouchHoverUp, nvdaTouchScript{kind: touchHoverUp}},
		{touchModeText, action.NVDATouchFlickUp, nvdaTouchScript{kind: touchKey, key: "numpad7"}},
		{touchModeText, action.NVDATouchFlickRight, nvdaTouchScript{kind: touchKey, key: "numpad3"}},
		{touchModeText, action.NVDATouchTwoFingerFlickLeft, nvdaTouchScript{kind: touchKey, key: "numpad4"}},
		{touchModeText, action.NVDATouchHoverUp, nvdaTouchScript{kind: touchKey, key: "numpad5"}},
		{touchModeText, action.NVDATouchThreeFingerFlickDown, nvdaTouchScript{kind: touchKey, key: "numpadPlus"}},
		{touchModeText, action.NVDATouchTwoFingerFlickUp, nvdaTouchScript{}},
		{touchModeBrowse, action.NVDATouchFlickDown, nvdaTouchScript{kind: touchNextType, forward: true}},
		{touchModeBrowse, action.NVDATouchFlickUp, nvdaTouchScript{kind: touchNextType}},
		{touchModeBrowse, action.NVDATouchFlickRight, nvdaTouchScript{kind: touchNextElement, forward: true}},
		{touchModeBrowse, action.NVDATouchTwoFingerFlickRight, nvdaTouchScript{}},
		{touchModeBrowse, action.NVDATouchDoubleTap, nvdaTouchScript{kind: touchKey, key: "NVDA+numpadEnter"}},
		{touchModeBrowse, action.NVDATouchTwoFingerDoubleTap, nvdaTouchScript{kind: touchKey, key: "NVDA+n"}},
		{touchModeText, action.NVDATouchTap, nvdaTouchScript{kind: touchNewExplore}},
		{touchModeText, action.NVDATouchHover, nvdaTouchScript{kind: touchExplore}},
		{touchModeObject, action.NVDATouchTapAndHold, nvdaTouchScript{kind: touchRightClick}},
		// NVDA binds none of its 2026.3 gestures.
		{touchModeObject, action.NVDATouchFlickRightThenLeft, nvdaTouchScript{}},
		{touchModeBrowse, action.NVDATouchFlickDownThenUp, nvdaTouchScript{}},
		{touchModeText, action.NVDATouchPinchIn, nvdaTouchScript{}},
		{touchModeObject, action.NVDATouchHold, nvdaTouchScript{}},
	} {
		if got := nvdaTouchScriptOf(c.mode, c.g); got != c.want {
			t.Errorf("%s in %s: %+v, want %+v", c.g, c.mode.label(), got, c.want)
		}
	}
	for _, s := range []nvdaTouchScript{{kind: touchKey, key: "NVDA+numpad8"}, {kind: touchKey, key: "numpad5"}, {kind: touchKey, key: "NVDA+n"}} {
		if nvdaTouchDoc(nil, s) == "" {
			t.Errorf("%+v has no description", s)
		}
	}
}

// With NVDA's braille display on (SetNVDABraille), braille's keys tell of
// the display instead of saying there is none; NVDA says the same, and
// shows what it says (ui.message) as a braille message, but with the
// braille mode on speech output.
func TestNVDABrailleKeys(t *testing.T) {
	now := time.Date(2026, 12, 22, 9, 0, 0, 0, time.Local)
	saved := clock
	clock = func() time.Time { return now }
	t.Cleanup(func() { clock = saved })
	b := &Browser{}
	b.announcer = &announcer{nvda: nvdaOf(b)}
	SetNVDABraille(b, true)
	brailled := func() []string {
		var out []string
		for _, a := range b.announcer.said {
			if a.NVDABraille {
				out = append(out, a.Text)
			}
		}
		return out
	}
	for _, c := range []struct{ key, want, said, braille string }{
		{"NVDA+Control+t", "its braille display now follows focus and the browse mode caret, not the review cursor", "Braille tethered to focus", "Braille tethered to focus"},
		{"NVDA+Alt+t", "its braille display now shows what NVDA speaks", "Braille mode display speech output", ""},
		{"NVDA+Alt+t", "its braille display follows focus and the review cursor again", "Braille mode follow cursors", "Braille mode follow cursors"},
		{"NVDA+Alt+k", "once started, its braille display scrolls forward every 4 seconds (its 40 cells at 10 cells a second)", "Automatic scrolling enabled", "Automatic scrolling enabled"},
		{"NVDA+Alt+k", "nothing changes on its braille display", "Automatic scrolling disabled", "Automatic scrolling disabled"},
		{"NVDA+Alt+l", "automatic scrolling (NVDA+Alt+K) scrolls its display forward every 3.809 seconds (its 40 cells at 10.5 cells a second)", "Scroll rate 50", "Scroll rate 50"},
	} {
		b.announcer.said = nil
		handled, result, err := nvdaKey(b, c.key)
		if err != nil || !handled || result == nil {
			t.Fatalf("%s: handled %v, result %v, err %v", c.key, handled, result, err)
		}
		if !strings.Contains(*result, c.want) || strings.Contains(*result, "there is no braille display") {
			t.Errorf("%s: result %q, want it to say %q", c.key, *result, c.want)
		}
		if got := preset.NVDASaid(b.announcer.said); !reflect.DeepEqual(got, []string{c.said}) {
			t.Errorf("%s: NVDA %q, want %q", c.key, got, c.said)
		}
		var want []string
		if c.braille != "" {
			want = []string{c.braille}
		}
		if got := brailled(); !reflect.DeepEqual(got, want) {
			t.Errorf("%s: NVDA braille %q, want %q", c.key, got, want)
		}
	}
	// Speech output mode: nothing on the display, as it shows the speech.
	b.nvda.brailleConf.speechOutput = true
	if nvdaBrailleShows(b.announcer, false, false) || nvdaBrailleShows(b.announcer, false, true) {
		t.Error("speech output mode: the display still follows cursors")
	}
	b.nvda.brailleConf = brailleConfig{tether: tetherReview}
	if nvdaBrailleShows(b.announcer, false, false) || !nvdaBrailleShows(b.announcer, true, false) || !nvdaBrailleShows(b.announcer, false, true) {
		t.Error("tethered to review: focus shown, or review or a live region not")
	}
	b.nvda.brailleConf = brailleConfig{}

	// A message stays messageTimeout seconds: what the display gets
	// meanwhile without a key goes behind it, shown when it ends; after a
	// key it dismisses the message at once.
	a, st := b.announcer, b.nvda
	show := func(text string) []string {
		t.Helper()
		a.said = nil
		nvdaShowBraille(a, text)
		return brailled()
	}
	a.said = nil
	st.keyCount++ // a key past "Scroll rate 50", still up
	nvdaShowBraille(a, "h1 Top")
	messageNVDA(a, "no next heading")
	if got := brailled(); !reflect.DeepEqual(got, []string{"h1 Top", "no next heading"}) {
		t.Errorf("a line, then a message: %q", got)
	}
	if got := show("lnk Home"); got != nil {
		t.Errorf("no key since the message: %q shown, want it behind the message", got)
	}
	now = now.Add(3999 * time.Millisecond)
	a.said = nil
	nvdaBrailleMessageEnded(a)
	if got := brailled(); got != nil || !st.braille.msg {
		t.Errorf("before the timeout: %q, message up %v", got, st.braille.msg)
	}
	now = now.Add(time.Millisecond)
	nvdaBrailleMessageEnded(a)
	if got := brailled(); !reflect.DeepEqual(got, []string{"lnk Home"}) || st.braille.msg {
		t.Errorf("the timeout ended: %q (message up %v), want what went behind it", got, st.braille.msg)
	}
	// Nothing went behind it: its end shows nothing new.
	a.said = nil
	messageNVDA(a, "no next link")
	now = now.Add(4 * time.Second)
	nvdaBrailleMessageEnded(a)
	if got := brailled(); !reflect.DeepEqual(got, []string{"no next link"}) {
		t.Errorf("a message alone: %q", got)
	}
	// After a key, the next thing shown dismisses it.
	a.said = nil
	messageNVDA(a, "no next link")
	st.keyCount++
	if got := show("lnk Home"); !reflect.DeepEqual(got, []string{"lnk Home"}) || st.braille.msg {
		t.Errorf("after a key: %q (message up %v), want the line shown", got, st.braille.msg)
	}
	// The timeout setting; shown indefinitely, only a key's next text
	// dismisses it.
	st.settings.BrailleMessageTimeout = 10
	messageNVDA(a, "caps lock on")
	if got, want := st.braille.msgEnd, now.Add(10*time.Second); !got.Equal(want) {
		t.Errorf("message timeout 10: ends %v, want %v", got, want)
	}
	st.settings.BrailleShowMessages = preset.NVDABrailleMessagesShowIndefinitely
	messageNVDA(a, "caps lock off")
	now = now.Add(time.Hour)
	nvdaBrailleMessageEnded(a)
	if got := show("h1 Top"); got != nil || !st.braille.msg {
		t.Errorf("shown indefinitely, an hour on: %q (message up %v), want it still up", got, st.braille.msg)
	}
	st.keyCount++
	if got := show("h1 Top"); !reflect.DeepEqual(got, []string{"h1 Top"}) {
		t.Errorf("shown indefinitely, after a key: %q", got)
	}
	// Disabled: NVDA says it, the display doesn't show it, live region
	// text included.
	st.settings.BrailleShowMessages = preset.NVDABrailleMessagesDisabled
	a.said = nil
	messageNVDA(a, "no next heading")
	nvdaBrailleLive(a, "Saved")
	if got := brailled(); got != nil || preset.NVDASaid(a.said)[0] != "no next heading" {
		t.Errorf("messages disabled: NVDA braille %q, NVDA %q", got, preset.NVDASaid(a.said))
	}
	// NVDA+Alt+K's call waits the message timeout; not with messages
	// disabled.
	b.announcer.said = nil
	if _, result, _ := nvdaKey(b, "NVDA+Alt+k"); result == nil || !strings.Contains(*result, "with braille messages disabled it starts at once") || !st.brailleScrollPending.Equal(now) {
		t.Errorf("NVDA+Alt+K with messages disabled: %v, pending %v", result, st.brailleScrollPending)
	}
	// With a display the scroll stays active: pressed again it cancels.
	if _, result, _ := nvdaKey(b, "NVDA+Alt+k"); result == nil || !strings.Contains(*result, "stopped") || !st.brailleScrollPending.IsZero() {
		t.Errorf("NVDA+Alt+K again with messages disabled: %v, pending %v", result, st.brailleScrollPending)
	}
	st.settings.BrailleShowMessages = ""
	now = now.Add(time.Second)
	if _, result, _ := nvdaKey(b, "NVDA+Alt+k"); result == nil || !strings.Contains(*result, "10 seconds") || !st.brailleScrollPending.Equal(now.Add(10*time.Second)) {
		t.Errorf("NVDA+Alt+K with a 10 second timeout: %v, pending %v", result, st.brailleScrollPending)
	}
	// After the wait the call has run and the scrolling is on: pressed
	// again it disables it; any shown message stops it too.
	now = now.Add(10 * time.Second)
	if _, result, _ := nvdaKey(b, "NVDA+Alt+k"); result == nil || !strings.Contains(*result, "stopped") || !st.brailleScrollPending.IsZero() {
		t.Errorf("NVDA+Alt+K after the timeout: %v, pending %v", result, st.brailleScrollPending)
	}
	nvdaKey(b, "NVDA+Alt+k")
	now = now.Add(10 * time.Second)
	messageNVDA(a, "no next heading")
	if !st.brailleScrollPending.IsZero() {
		t.Errorf("a message left the scrolling running: pending %v", st.brailleScrollPending)
	}
}
