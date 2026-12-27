package action

// Payload structs, one per Type. Their json, enum and description tags drive
// both decoding and the generated schema, so the two can't drift apart.
// Descriptions are prefixed with the action type because the Claude-dialect
// schema merges every allowed payload's fields into one object.

// Target picks an element: by CSS Selector or by the viewport Point it sits
// at. Exactly one must be set. Which kinds an agent may use is controlled by
// Targeting.
type Target struct {
	Selector *string `json:"selector,omitempty" description:"CSS selector of the element"`
	Point    *Point  `json:"point,omitempty" description:"viewport coordinates of the element, in CSS pixels"`
}

// Point is a position in the viewport, in CSS pixels.
type Point struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

// Click clicks the target once.
type Click struct {
	Target Target `json:"target" description:"click: the element to click (selector or point, not both)"`
}

// DoubleClick double-clicks the target.
type DoubleClick struct {
	Target Target `json:"target" description:"doubleClick: the element to double-click (selector or point, not both)"`
}

// Hover moves the pointer over the target.
type Hover struct {
	Target Target `json:"target" description:"hover: the element to move the pointer over (selector or point, not both)"`
}

// MouseDown presses the primary button, over Target if given, else wherever
// the pointer is.
type MouseDown struct {
	Target *Target `json:"target,omitempty" description:"mouseDown: where to press; omit to press at the current pointer position"`
}

// MouseUp releases the primary button, over Target if given, else wherever the
// pointer is.
type MouseUp struct {
	Target *Target `json:"target,omitempty" description:"mouseUp: where to release; omit to release at the current pointer position"`
}

// Scroll turns the mouse wheel at the current pointer position. Positive
// deltas scroll right and down. At least one delta must be non-zero.
type Scroll struct {
	DeltaX float64 `json:"deltaX,omitempty" description:"scroll: horizontal distance in CSS pixels, positive scrolls right"`
	DeltaY float64 `json:"deltaY,omitempty" description:"scroll: vertical distance in CSS pixels, positive scrolls down"`
}

// Typing is the payload of TypeType (it can't be called Type: that name is
// the action discriminator). It types Text key by key into the focused
// element, focusing Target first if given, appending to whatever the element
// holds; use Fill to replace the value instead.
//
// With Composition, Text is composed through an input method (an IME, as
// for Chinese, Japanese or Korean) instead: the input method shows each
// step's string in turn (and its candidate list, if any), then commits
// Text, the result, which goes into the field. The page gets composition
// events (compositionstart, compositionupdate, compositionend) rather than
// key events.
type Typing struct {
	Text        string            `json:"text" description:"type: the text to type; with composition, the result the input method commits"`
	Target      *Target           `json:"target,omitempty" description:"type: element to focus before typing; omit to type into the focused element"`
	Composition []CompositionStep `json:"composition,omitempty" description:"type: compose text through an input method (IME, as for Chinese, Japanese or Korean) instead of typing it key by key: the input method's successive composition (or reading) strings, before it commits text; omit to type key by key"`
}

// CompositionStep is one step of an input method's composition (see
// Typing): the whole string it shows then, and the candidate list it
// shows with it, if any.
type CompositionStep struct {
	Text       string   `json:"text" description:"type: the input method's whole composition string at this step (e.g. \"にほ\", then \"にほん\"), or its reading string with reading"`
	Reading    bool     `json:"reading,omitempty" description:"type: the step's text is the input method's reading string (shown in its own window, not the field), not the composition string"`
	Candidates []string `json:"candidates,omitempty" description:"type: the candidate list the input method shows at this step, in its order"`
	Selected   int      `json:"selected,omitempty" description:"type: 1-based position of the selected candidate in candidates; needed with candidates"`
}

// Fill replaces the value of the target input with Value. An empty Value
// clears it.
type Fill struct {
	Target Target `json:"target" description:"fill: the input to fill (selector or point, not both)"`
	Value  string `json:"value" description:"fill: the new value; empty clears the input"`
}

// Press presses one key or chord on the focused element, e.g. "Enter",
// "Tab", "Shift+Tab", "Control+A". NVDA's modifier is written "NVDA+"
// (or "Insert+", "CapsLock+") and VoiceOver's "VO+" ("VO+ArrowRight"): a
// screen reader's key goes to that screen reader.
type Press struct {
	Key string `json:"key" description:"press: key or chord to press, e.g. Enter, Tab, Shift+Tab; VO+ArrowRight is a VoiceOver key"`
}

// Wait pauses for Milliseconds (at most MaxWait), for pages that settle
// asynchronously.
type Wait struct {
	Milliseconds int `json:"milliseconds" description:"wait: how long to wait, in milliseconds"`
}

// GoTo navigates the active tab to URL: an absolute http(s) URL, about:blank,
// a root-relative path (/some/path) or a path relative to the current page
// (../some/path).
type GoTo struct {
	URL string `json:"url" description:"goTo: absolute http(s) URL, about:blank, root-relative path, or path relative to the current page"`
}

// TabOpen opens a new blank tab and makes it active.
type TabOpen struct{}

// TabSwitch makes the tab at the 1-based Index active.
type TabSwitch struct {
	Index int `json:"index" description:"tabSwitch/tabClose: 1-based position of the tab"`
}

// TabClose closes the tab at the 1-based Index (refused if it's the only one).
type TabClose struct {
	Index int `json:"index" description:"tabSwitch/tabClose: 1-based position of the tab"`
}

// NVDAChangeMode sets the simulated NVDA screen reader's mode. An empty Mode
// means NVDAModeFocus. VoiceOver, a separate program, stays on in every
// mode.
type NVDAChangeMode struct {
	Mode NVDAMode `json:"mode,omitempty" enum:"Focus,Browse,One-key pass-through,Sleep,Input help,Review,Native selection" description:"nvdaChangeMode: NVDA's mode (Focus if left out); NVDA puts a page, the start page included, in Browse by itself, or Focus with focus in a field; VoiceOver, a separate program, stays on in every mode"`
}

// VOGesture makes one of VoiceOver's Trackpad Commander gestures. Like a VO
// key it reaches VoiceOver alone (heard only while NVDA is in focus mode),
// never NVDA or the page; every gesture but the one turning Trackpad
// Commander on does nothing until it is on. Modifier, held with the
// gesture (Command, Option, Shift or Control), makes a gesture a preset's
// User command set (preset.Preset's VoiceOverCommands) assigns; the
// standard gestures take none.
type VOGesture struct {
	Gesture  VOGestureName     `json:"gesture" enum:"voTwoFingerRotateClockwise,voTwoFingerRotateCounterclockwise,threeFingerDoubleTap,threeFingerTripleTap,flickRight,flickLeft,threeFingerFlickRight,threeFingerFlickLeft,twoFingerDoubleTapTop,twoFingerDoubleTapBottom,twoFingerDoubleTapLeft,twoFingerDoubleTapRight,touch,tap,drag,doubleTap,splitTap,twoFingerFlickRight,twoFingerFlickLeft,threeFingerFlickDown,threeFingerFlickUp,twoFingerScrub,flickDown,flickUp,twoFingerFlickUp,twoFingerFlickDown,threeFingerTap,twoFingerTap,tripleTap,twoFingerRotateClockwise,twoFingerRotateCounterclockwise" description:"voGesture: a VoiceOver trackpad gesture; voTwoFingerRotateClockwise (VO + two-finger rotate) turns VoiceOver's Trackpad Commander on, voTwoFingerRotateCounterclockwise off"`
	Modifier VOGestureModifier `json:"modifier,omitempty" enum:"Command,Option,Shift,Control" description:"voGesture: a modifier held with the gesture, only for a gesture the preset's VoiceOver User command set assigns; omit it for the standard gestures"`
}

// NVDATouch makes one of the touch screen gestures NVDA binds, on a
// preset whose NVDA has a touch screen (preset.NVDASettings.TouchScreen):
// NVDA's alone, as its keys are, never VoiceOver's (which hears only what
// the gesture did on the page). What a flick does follows NVDA's touch mode
// (text, object, or browse in a browse mode document), which threeFingerTap
// cycles. Point, in the viewport's CSS pixels, is where the finger touches,
// for tap, hoverDown and hover alone. Edge is the screen edge the gesture
// starts from, which NVDA tells apart only with its edge gestures on
// (preset.NVDASettings.EdgeGestures); "" for none.
type NVDATouch struct {
	Gesture NVDATouchGestureName `json:"gesture" enum:"tap,hoverDown,hover,hoverUp,doubleTap,tapAndHold,twoFingerDoubleTap,threeFingerTap,flickUp,flickDown,flickLeft,flickRight,twoFingerFlickUp,twoFingerFlickDown,twoFingerFlickLeft,twoFingerFlickRight,threeFingerFlickDown,hold,pinchIn,pinchOut,flickRightThenLeft,flickLeftThenRight,flickUpThenDown,flickDownThenUp,flickRightThenUp,flickRightThenDown,flickLeftThenUp,flickLeftThenDown,flickUpThenRight,flickUpThenLeft,flickDownThenRight,flickDownThenLeft" description:"nvdaTouch: an NVDA touch screen gesture; threeFingerTap cycles NVDA's touch modes (text, object, browse); hold (a finger held while another taps), the pinches and the sequential flicks (flickRightThenLeft) do something only where NVDA's input gestures bind them"`
	Point   *Point               `json:"point,omitempty" description:"nvdaTouch: where the finger touches, in viewport CSS pixels; only for tap, hoverDown and hover"`
	Edge    NVDATouchEdge        `json:"edge,omitempty" enum:"left,right,top,bottom" description:"nvdaTouch: the screen edge the gesture starts from; NVDA tells it apart (\"left edge flick right\") only with its edge gestures on, else it is the plain gesture; omit it for the middle of the screen"`
}

// Javascript evaluates Code in the active page.
type Javascript struct {
	Code string `json:"code" description:"javascript: script to evaluate in the active page"`
}

// Artifacts are files the agent leaves for the caller, in the artifacts
// directory. They are create-only: no action edits, overwrites, renames or
// deletes one, so whatever the agent produces stays as first written.

// Screenshot saves the artifact {Name}.png: the element at Target if given,
// else the whole page if FullPage, else the visible viewport. FullPage and
// Target are mutually exclusive. An artifact of the same name fails the
// action.
type Screenshot struct {
	Name     string  `json:"name" description:"screenshot/createArtifact/readArtifact: plain file name, no directories; screenshot adds .png"`
	FullPage bool    `json:"fullPage,omitempty" description:"screenshot: capture the whole scrollable page; not with target"`
	Target   *Target `json:"target,omitempty" description:"screenshot: capture only this element; not with fullPage"`
}

// CreateArtifact creates the artifact Name with Content. An artifact of the
// same name fails the action.
type CreateArtifact struct {
	Name    string `json:"name" description:"screenshot/createArtifact/readArtifact: plain file name, no directories; screenshot adds .png"`
	Content string `json:"content" description:"createArtifact: the file's contents"`
}

// ReadArtifact reads the artifact Name. Its content comes back in
// Performed.Result.
type ReadArtifact struct {
	Name string `json:"name" description:"screenshot/createArtifact/readArtifact: plain file name, no directories; screenshot adds .png"`
}

// ListArtifacts lists the names of every artifact so far. They come back in
// Performed.Result.
type ListArtifacts struct{}

func (Click) isData()          {}
func (DoubleClick) isData()    {}
func (Hover) isData()          {}
func (MouseDown) isData()      {}
func (MouseUp) isData()        {}
func (Scroll) isData()         {}
func (Typing) isData()         {}
func (Fill) isData()           {}
func (Press) isData()          {}
func (Wait) isData()           {}
func (GoTo) isData()           {}
func (TabOpen) isData()        {}
func (TabSwitch) isData()      {}
func (TabClose) isData()       {}
func (NVDAChangeMode) isData() {}
func (VOGesture) isData()      {}
func (NVDATouch) isData()      {}
func (Javascript) isData()     {}
func (Screenshot) isData()     {}
func (CreateArtifact) isData() {}
func (ReadArtifact) isData()   {}
func (ListArtifacts) isData()  {}
