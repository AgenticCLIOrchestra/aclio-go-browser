// Package action is the vocabulary an agent uses to drive a browser: every
// action it may ask for, as a {type, data} discriminated union, the JSON schema
// for any chosen subset of them, and the validation every caller applies
// before performing one.
//
// The agent never touches the browser itself. It returns Actions as structured
// output, and the caller decides which of them to perform. Any combination of
// the built-in types can be offered to an agent (see the preset package).
//
// Each type has exactly one payload shape: no payload carries a sub-action
// string whose value changes what its other fields mean.
package action

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
)

// Type discriminates which payload an Action carries. Values are camelCase,
// like every JSON name in this package.
type Type string

const (
	TypeClick          Type = "click"
	TypeDoubleClick    Type = "doubleClick"
	TypeHover          Type = "hover"
	TypeMouseDown      Type = "mouseDown"
	TypeMouseUp        Type = "mouseUp"
	TypeScroll         Type = "scroll"
	TypeType           Type = "type"
	TypeFill           Type = "fill"
	TypePress          Type = "press"
	TypeWait           Type = "wait"
	TypeGoTo           Type = "goTo"
	TypeTabOpen        Type = "tabOpen"
	TypeTabSwitch      Type = "tabSwitch"
	TypeTabClose       Type = "tabClose"
	TypeJavascript     Type = "javascript"
	TypeScreenshot     Type = "screenshot"
	TypeCreateArtifact Type = "createArtifact"
	TypeReadArtifact   Type = "readArtifact"
	TypeListArtifacts  Type = "listArtifacts"
	TypeNVDAChangeMode Type = "nvdaChangeMode"
	TypeVOGesture      Type = "voGesture"
	TypeNVDATouch      Type = "nvdaTouch"
)

// NVDAMode is a mode of the simulated NVDA screen reader, set with
// TypeNVDAChangeMode. VoiceOver is a separate program: it stays on in every
// mode, NVDA's mode not touching it. How NVDA speaks (its speech
// mode, cycled with NVDA+S) isn't a mode: it applies in all of them.
type NVDAMode string

const (
	NVDAModeFocus           NVDAMode = "Focus" // the default
	NVDAModeBrowse          NVDAMode = "Browse"
	NVDAModeOneKeyPass      NVDAMode = "One-key pass-through"
	NVDAModeSleep           NVDAMode = "Sleep"
	NVDAModeInputHelp       NVDAMode = "Input help"
	NVDAModeReview          NVDAMode = "Review"
	NVDAModeNativeSelection NVDAMode = "Native selection"
)

// NVDAModes returns every NVDAMode, NVDAModeFocus first.
func NVDAModes() []NVDAMode {
	return []NVDAMode{NVDAModeFocus, NVDAModeBrowse, NVDAModeOneKeyPass,
		NVDAModeSleep, NVDAModeInputHelp, NVDAModeReview, NVDAModeNativeSelection}
}

// ResolveNVDAMode returns m, NVDAModeFocus for the zero value, or an error for
// a mode that isn't one of NVDAModes.
func ResolveNVDAMode(m NVDAMode) (NVDAMode, error) {
	if m == "" {
		return NVDAModeFocus, nil
	}
	if slices.Contains(NVDAModes(), m) {
		return m, nil
	}
	return "", fmt.Errorf("mode %q is not one of %q", m, NVDAModes())
}

// VOGestureName is one of VoiceOver's Trackpad Commander gestures, made with
// TypeVOGesture. Apple's table of them ("VoiceOver gestures on Mac",
// https://support.apple.com/guide/voiceover/vo27992/mac) gives what each
// does; the names are this package's. A "vo" gesture is made holding
// VoiceOver's modifier (Control-Option).
type VOGestureName string

const (
	// General.
	VOGestureVORotateClockwise        VOGestureName = "voTwoFingerRotateClockwise"        // Trackpad Commander on
	VOGestureVORotateCounterclockwise VOGestureName = "voTwoFingerRotateCounterclockwise" // Trackpad Commander off
	VOGestureThreeFingerDoubleTap     VOGestureName = "threeFingerDoubleTap"              // mute or unmute VoiceOver
	VOGestureThreeFingerTripleTap     VOGestureName = "threeFingerTripleTap"              // the screen curtain
	// Navigation.
	VOGestureFlickRight            VOGestureName = "flickRight"            // the next item
	VOGestureFlickLeft             VOGestureName = "flickLeft"             // the previous item
	VOGestureThreeFingerFlickRight VOGestureName = "threeFingerFlickRight" // scroll
	VOGestureThreeFingerFlickLeft  VOGestureName = "threeFingerFlickLeft"  // scroll
	// Two-finger double-taps near the trackpad's edges.
	VOGestureTwoFingerDoubleTapTop    VOGestureName = "twoFingerDoubleTapTop"    // the menu bar (VO+M)
	VOGestureTwoFingerDoubleTapBottom VOGestureName = "twoFingerDoubleTapBottom" // the Dock (VO+D)
	VOGestureTwoFingerDoubleTapLeft   VOGestureName = "twoFingerDoubleTapLeft"   // the Application Chooser (VO+Fn+F1+F1)
	VOGestureTwoFingerDoubleTapRight  VOGestureName = "twoFingerDoubleTapRight"  // the Window Chooser (VO+Fn+F2+F2)
	// Interaction.
	VOGestureTouch                VOGestureName = "touch"                // speak the item in the VoiceOver cursor
	VOGestureTap                  VOGestureName = "tap"                  // speak the item in the VoiceOver cursor
	VOGestureDrag                 VOGestureName = "drag"                 // speak the item in the VoiceOver cursor
	VOGestureDoubleTap            VOGestureName = "doubleTap"            // select (activate) the item
	VOGestureSplitTap             VOGestureName = "splitTap"             // likewise
	VOGestureTwoFingerFlickRight  VOGestureName = "twoFingerFlickRight"  // start interacting
	VOGestureTwoFingerFlickLeft   VOGestureName = "twoFingerFlickLeft"   // stop interacting
	VOGestureThreeFingerFlickDown VOGestureName = "threeFingerFlickDown" // scroll one page
	VOGestureThreeFingerFlickUp   VOGestureName = "threeFingerFlickUp"   // scroll one page
	VOGestureTwoFingerScrub       VOGestureName = "twoFingerScrub"       // Escape
	VOGestureFlickDown            VOGestureName = "flickDown"            // the rotor's next item; a slider's decrease
	VOGestureFlickUp              VOGestureName = "flickUp"              // the rotor's previous item; a slider's increase
	// Text.
	VOGestureTwoFingerFlickUp   VOGestureName = "twoFingerFlickUp"   // read the page from the top
	VOGestureTwoFingerFlickDown VOGestureName = "twoFingerFlickDown" // read from the cursor to the end
	VOGestureThreeFingerTap     VOGestureName = "threeFingerTap"     // read the current scroll page
	VOGestureTwoFingerTap       VOGestureName = "twoFingerTap"       // pause or resume speaking
	VOGestureTripleTap          VOGestureName = "tripleTap"          // describe the item in the VoiceOver cursor
	// Rotor.
	VOGestureRotateClockwise        VOGestureName = "twoFingerRotateClockwise"        // the rotor's next list
	VOGestureRotateCounterclockwise VOGestureName = "twoFingerRotateCounterclockwise" // the rotor's previous list
)

// VOGestures returns every VOGestureName, the one turning Trackpad Commander
// on first.
func VOGestures() []VOGestureName {
	return []VOGestureName{
		VOGestureVORotateClockwise, VOGestureVORotateCounterclockwise, VOGestureThreeFingerDoubleTap, VOGestureThreeFingerTripleTap,
		VOGestureFlickRight, VOGestureFlickLeft, VOGestureThreeFingerFlickRight, VOGestureThreeFingerFlickLeft,
		VOGestureTwoFingerDoubleTapTop, VOGestureTwoFingerDoubleTapBottom, VOGestureTwoFingerDoubleTapLeft, VOGestureTwoFingerDoubleTapRight,
		VOGestureTouch, VOGestureTap, VOGestureDrag, VOGestureDoubleTap, VOGestureSplitTap,
		VOGestureTwoFingerFlickRight, VOGestureTwoFingerFlickLeft, VOGestureThreeFingerFlickDown, VOGestureThreeFingerFlickUp,
		VOGestureTwoFingerScrub, VOGestureFlickDown, VOGestureFlickUp,
		VOGestureTwoFingerFlickUp, VOGestureTwoFingerFlickDown, VOGestureThreeFingerTap, VOGestureTwoFingerTap, VOGestureTripleTap,
		VOGestureRotateClockwise, VOGestureRotateCounterclockwise,
	}
}

// ValidateVOGesture reports an error for a gesture that isn't one of
// VOGestures.
func ValidateVOGesture(g VOGestureName) error {
	if g == "" {
		return errors.New("gesture is empty")
	}
	if !slices.Contains(VOGestures(), g) {
		return fmt.Errorf("gesture %q is not one of %q", g, VOGestures())
	}
	return nil
}

// NVDATouchGestureName is one of the touch screen gestures NVDA binds
// scripts to, made with TypeNVDATouch on a preset whose NVDA has a touch
// screen (preset.NVDASettings.TouchScreen). Each is NVDA's touch gesture id
// ("ts:" and touchTracker's action, its finger count and plural before it),
// in this package's camelCase: "threeFingerTap" is ts:3finger_tap,
// "doubleTap" ts:double_tap, "twoFingerFlickRight" ts:2finger_flickRight,
// "flickRightThenLeft" ts:flickRightThenLeft (NVDATouchIDs has them all).
type NVDATouchGestureName string

const (
	NVDATouchTap                  NVDATouchGestureName = "tap"                  // ts:tap: what is under the finger (a point)
	NVDATouchHoverDown            NVDATouchGestureName = "hoverDown"            // ts:hoverDown: likewise (a point)
	NVDATouchHover                NVDATouchGestureName = "hover"                // ts:hover: only what changed (a point)
	NVDATouchHoverUp              NVDATouchGestureName = "hoverUp"              // ts:hoverUp: text mode's current word
	NVDATouchDoubleTap            NVDATouchGestureName = "doubleTap"            // ts:double_tap: the navigator object's default action
	NVDATouchTapAndHold           NVDATouchGestureName = "tapAndHold"           // ts:tapAndHold: a right click
	NVDATouchTwoFingerDoubleTap   NVDATouchGestureName = "twoFingerDoubleTap"   // ts:2finger_double_tap: the NVDA menu
	NVDATouchThreeFingerTap       NVDATouchGestureName = "threeFingerTap"       // ts:3finger_tap: the next touch mode
	NVDATouchFlickUp              NVDATouchGestureName = "flickUp"              // ts:flickUp
	NVDATouchFlickDown            NVDATouchGestureName = "flickDown"            // ts:flickDown
	NVDATouchFlickLeft            NVDATouchGestureName = "flickLeft"            // ts:flickLeft
	NVDATouchFlickRight           NVDATouchGestureName = "flickRight"           // ts:flickRight
	NVDATouchTwoFingerFlickUp     NVDATouchGestureName = "twoFingerFlickUp"     // ts:2finger_flickUp
	NVDATouchTwoFingerFlickDown   NVDATouchGestureName = "twoFingerFlickDown"   // ts:2finger_flickDown
	NVDATouchTwoFingerFlickLeft   NVDATouchGestureName = "twoFingerFlickLeft"   // ts:2finger_flickLeft
	NVDATouchTwoFingerFlickRight  NVDATouchGestureName = "twoFingerFlickRight"  // ts:2finger_flickRight
	NVDATouchThreeFingerFlickDown NVDATouchGestureName = "threeFingerFlickDown" // ts:3finger_flickDown: text mode's say all

	// NVDA binds none of the gestures below by default (NVDA 2026.3's
	// touchTracker.TouchAction): they do something only where
	// preset.NVDASettings.Gestures binds them.

	// NVDATouchHold is a finger held on the screen (touchTracker's hold)
	// while another one taps: ts:hold+tap. NVDA never emits a hold on its
	// own (MultiTouchTracker.emitTrackers drops isolated holds, a held
	// finger being a hover), only as the held part of another action.
	NVDATouchHold     NVDATouchGestureName = "hold"
	NVDATouchPinchIn  NVDATouchGestureName = "pinchIn"  // ts:2finger_pinchIn: two fingers moving toward each other
	NVDATouchPinchOut NVDATouchGestureName = "pinchOut" // ts:2finger_pinchOut: two fingers moving apart
	// Sequential flicks: two flicks in quick succession (ts:flickRightThenLeft).
	NVDATouchFlickRightThenLeft NVDATouchGestureName = "flickRightThenLeft"
	NVDATouchFlickLeftThenRight NVDATouchGestureName = "flickLeftThenRight"
	NVDATouchFlickUpThenDown    NVDATouchGestureName = "flickUpThenDown"
	NVDATouchFlickDownThenUp    NVDATouchGestureName = "flickDownThenUp"
	NVDATouchFlickRightThenUp   NVDATouchGestureName = "flickRightThenUp"
	NVDATouchFlickRightThenDown NVDATouchGestureName = "flickRightThenDown"
	NVDATouchFlickLeftThenUp    NVDATouchGestureName = "flickLeftThenUp"
	NVDATouchFlickLeftThenDown  NVDATouchGestureName = "flickLeftThenDown"
	NVDATouchFlickUpThenRight   NVDATouchGestureName = "flickUpThenRight"
	NVDATouchFlickUpThenLeft    NVDATouchGestureName = "flickUpThenLeft"
	NVDATouchFlickDownThenRight NVDATouchGestureName = "flickDownThenRight"
	NVDATouchFlickDownThenLeft  NVDATouchGestureName = "flickDownThenLeft"
)

// NVDATouchGestures returns every NVDATouchGestureName, tap first, NVDA's
// default-bound ones before the others.
func NVDATouchGestures() []NVDATouchGestureName {
	return []NVDATouchGestureName{
		NVDATouchTap, NVDATouchHoverDown, NVDATouchHover, NVDATouchHoverUp,
		NVDATouchDoubleTap, NVDATouchTapAndHold, NVDATouchTwoFingerDoubleTap, NVDATouchThreeFingerTap,
		NVDATouchFlickUp, NVDATouchFlickDown, NVDATouchFlickLeft, NVDATouchFlickRight,
		NVDATouchTwoFingerFlickUp, NVDATouchTwoFingerFlickDown, NVDATouchTwoFingerFlickLeft, NVDATouchTwoFingerFlickRight,
		NVDATouchThreeFingerFlickDown,
		NVDATouchHold, NVDATouchPinchIn, NVDATouchPinchOut,
		NVDATouchFlickRightThenLeft, NVDATouchFlickLeftThenRight, NVDATouchFlickUpThenDown, NVDATouchFlickDownThenUp,
		NVDATouchFlickRightThenUp, NVDATouchFlickRightThenDown, NVDATouchFlickLeftThenUp, NVDATouchFlickLeftThenDown,
		NVDATouchFlickUpThenRight, NVDATouchFlickUpThenLeft, NVDATouchFlickDownThenRight, NVDATouchFlickDownThenLeft,
	}
}

// NVDATouchEdge is the screen edge a touch gesture starts from
// (touchTracker.TouchEdge), which NVDA puts in the gesture's id
// ("ts:left_flickRight") only while edge gestures are on
// (preset.NVDASettings.EdgeGestures, touch.edgeGestures).
type NVDATouchEdge string

const (
	NVDATouchEdgeLeft   NVDATouchEdge = "left"
	NVDATouchEdgeRight  NVDATouchEdge = "right"
	NVDATouchEdgeTop    NVDATouchEdge = "top"
	NVDATouchEdgeBottom NVDATouchEdge = "bottom"
)

// NVDATouchEdges returns every NVDATouchEdge, in TouchEdge's order.
func NVDATouchEdges() []NVDATouchEdge {
	return []NVDATouchEdge{NVDATouchEdgeLeft, NVDATouchEdgeRight, NVDATouchEdgeTop, NVDATouchEdgeBottom}
}

// nvdaTouchPart is a gesture's finger count, plural (touch gesture
// counterNames), action (touchTracker.TouchAction's value) and whether a
// finger is held as it is made (hold+).
type nvdaTouchPart struct {
	fingers int
	plural  string
	action  string
	held    bool
}

// nvdaTouchParts are each gesture's parts.
var nvdaTouchParts = map[NVDATouchGestureName]nvdaTouchPart{
	NVDATouchTap: {1, "", "tap", false}, NVDATouchHoverDown: {1, "", "hoverdown", false},
	NVDATouchHover: {1, "", "hover", false}, NVDATouchHoverUp: {1, "", "hoverup", false},
	NVDATouchDoubleTap: {1, "double", "tap", false}, NVDATouchTapAndHold: {1, "", "tapandhold", false},
	NVDATouchTwoFingerDoubleTap: {2, "double", "tap", false}, NVDATouchThreeFingerTap: {3, "", "tap", false},
	NVDATouchFlickUp: {1, "", "flickup", false}, NVDATouchFlickDown: {1, "", "flickdown", false},
	NVDATouchFlickLeft: {1, "", "flickleft", false}, NVDATouchFlickRight: {1, "", "flickright", false},
	NVDATouchTwoFingerFlickUp: {2, "", "flickup", false}, NVDATouchTwoFingerFlickDown: {2, "", "flickdown", false},
	NVDATouchTwoFingerFlickLeft: {2, "", "flickleft", false}, NVDATouchTwoFingerFlickRight: {2, "", "flickright", false},
	NVDATouchThreeFingerFlickDown: {3, "", "flickdown", false},
	NVDATouchHold:                 {1, "", "tap", true},
	// A pinch is two fingers' (MultiTouchTracker's numFingers=2).
	NVDATouchPinchIn: {2, "", "pinchin", false}, NVDATouchPinchOut: {2, "", "pinchout", false},
	NVDATouchFlickRightThenLeft: {1, "", "flickrightthenleft", false}, NVDATouchFlickLeftThenRight: {1, "", "flickleftthenright", false},
	NVDATouchFlickUpThenDown: {1, "", "flickupthendown", false}, NVDATouchFlickDownThenUp: {1, "", "flickdownthenup", false},
	NVDATouchFlickRightThenUp: {1, "", "flickrightthenup", false}, NVDATouchFlickRightThenDown: {1, "", "flickrightthendown", false},
	NVDATouchFlickLeftThenUp: {1, "", "flickleftthenup", false}, NVDATouchFlickLeftThenDown: {1, "", "flickleftthendown", false},
	NVDATouchFlickUpThenRight: {1, "", "flickupthenright", false}, NVDATouchFlickUpThenLeft: {1, "", "flickupthenleft", false},
	NVDATouchFlickDownThenRight: {1, "", "flickdownthenright", false}, NVDATouchFlickDownThenLeft: {1, "", "flickdownthenleft", false},
}

// NVDATouchParts are gesture g's finger count, its plural ("double" for a
// double tap, "" for none), its action (touchTracker.TouchAction's value:
// "tap", "flickrightthenleft", "pinchin") and whether it is made with a
// finger held (hold+); ok is false for a gesture that isn't one of
// NVDATouchGestures.
func NVDATouchParts(g NVDATouchGestureName) (fingers int, plural, act string, held, ok bool) {
	p, ok := nvdaTouchParts[g]
	return p.fingers, p.plural, p.action, p.held, ok
}

// NVDATouchIDs are gesture g's ids from edge ("" for none), as NVDA's
// TouchInputGesture.identifiers has them without their source ("ts:",
// "ts(object):"), normalized (inputCore.normalizeGestureIdentifier: lower
// case, the "+" parts sorted): "2finger_double_tap", "left_flickright",
// "2finger_pinchin". A gesture made with a finger held has two, with the
// held fingers counted first ("1finger_hold+tap", "hold+tap"). Nil for a
// gesture that isn't one of NVDATouchGestures.
func NVDATouchIDs(g NVDATouchGestureName, edge NVDATouchEdge) []string {
	p, ok := nvdaTouchParts[g]
	if !ok {
		return nil
	}
	id := ""
	if p.fingers > 1 {
		id += fmt.Sprintf("%dfinger_", p.fingers)
	}
	if p.plural != "" {
		id += p.plural + "_"
	}
	if edge != "" {
		id += string(edge) + "_"
	}
	id += p.action
	if !p.held {
		return []string{id}
	}
	norm := func(parts ...string) string {
		slices.Sort(parts)
		return strings.Join(parts, "+")
	}
	return []string{norm("1finger_hold", id), norm("hold", id)}
}

// NVDATouchTakesPoint reports whether gesture g is made at a point on the
// screen NVDA reads (tap, hoverDown, hover): it needs one, and the other
// gestures take none.
func NVDATouchTakesPoint(g NVDATouchGestureName) bool {
	return g == NVDATouchTap || g == NVDATouchHoverDown || g == NVDATouchHover
}

// ValidateNVDATouch reports an error for a gesture that isn't one of
// NVDATouchGestures, a tap or hover without a point, a point given with
// another gesture, and an edge that isn't one of NVDATouchEdges.
func ValidateNVDATouch(t NVDATouch) error {
	switch {
	case t.Gesture == "":
		return errors.New("gesture is empty")
	case !slices.Contains(NVDATouchGestures(), t.Gesture):
		return fmt.Errorf("gesture %q is not one of %q", t.Gesture, NVDATouchGestures())
	case NVDATouchTakesPoint(t.Gesture) && t.Point == nil:
		return fmt.Errorf("gesture %q needs a point: where on the page the finger touches", t.Gesture)
	case !NVDATouchTakesPoint(t.Gesture) && t.Point != nil:
		return fmt.Errorf("gesture %q takes no point (only tap, hoverDown and hover do)", t.Gesture)
	case t.Edge != "" && !slices.Contains(NVDATouchEdges(), t.Edge):
		return fmt.Errorf("edge %q is not one of %q", t.Edge, NVDATouchEdges())
	}
	return nil
}

// Data is an Action's payload. It is a closed set: only the payload structs in
// this package implement it.
type Data interface {
	isData()
}

// Action is one thing the agent wants done: Type plus the matching Data
// payload. It serialises as {"type": "...", "data": {...}}.
type Action struct {
	Type Type `json:"type"`
	Data Data `json:"data"`
}

// UnmarshalJSON decodes the {"type", "data"} envelope into the payload struct
// registered for Type. Unknown types are an error. Decoding checks shape only;
// call Validate for the rules a payload must satisfy.
func (a *Action) UnmarshalJSON(b []byte) error {
	var env struct {
		Type Type            `json:"type"`
		Data json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(b, &env); err != nil {
		return err
	}

	e, ok := lookup(env.Type)
	if !ok {
		return fmt.Errorf("unknown action type %q", env.Type)
	}
	d, err := e.decode(env.Data)
	if err != nil {
		return fmt.Errorf("decoding %s data: %w", env.Type, err)
	}

	a.Type = env.Type
	a.Data = d
	return nil
}

// Performed is the outcome of attempting an Action, reported back to the
// agent. Attempted is true once the action was started; Succeeded only if it
// completed. Reason carries the failure message when it didn't. Result carries
// data the action returns to the agent (readArtifact: the artifact's content;
// listArtifacts: the artifact names).
type Performed struct {
	Action
	Attempted bool    `json:"attempted"`
	Succeeded bool    `json:"succeeded"`
	Reason    *string `json:"reason,omitempty"`
	Result    *string `json:"result,omitempty"`
}

// VOGestureModifier is a modifier held with a VoiceOver trackpad gesture
// (VOGesture's Modifier), for a gesture a User command set assigns (Apple,
// vo14096: "Trackpad: Choose a modifier key (such as Command), then choose
// the gesture to assign to the command"). The list is low confidence: Apple
// names only Command.
type VOGestureModifier string

// The modifiers a VoiceOver trackpad gesture can be made with.
const (
	VOGestureModifierCommand VOGestureModifier = "Command"
	VOGestureModifierOption  VOGestureModifier = "Option"
	VOGestureModifierShift   VOGestureModifier = "Shift"
	VOGestureModifierControl VOGestureModifier = "Control"
)

// VOGestureModifiers returns every VOGestureModifier.
func VOGestureModifiers() []VOGestureModifier {
	return []VOGestureModifier{VOGestureModifierCommand, VOGestureModifierOption, VOGestureModifierShift, VOGestureModifierControl}
}

// ValidateVOGestureModifier reports an error for a modifier that is neither
// empty nor one of VOGestureModifiers, or one given with the gestures that
// turn Trackpad Commander on and off, which already have VO.
func ValidateVOGestureModifier(g VOGestureName, m VOGestureModifier) error {
	if m == "" {
		return nil
	}
	if !slices.Contains(VOGestureModifiers(), m) {
		return fmt.Errorf("modifier %q is not one of %q", m, VOGestureModifiers())
	}
	if g == VOGestureVORotateClockwise || g == VOGestureVORotateCounterclockwise {
		return fmt.Errorf("gesture %q is made with VO and takes no other modifier", g)
	}
	return nil
}
