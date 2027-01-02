package session

import (
	"fmt"
	"strings"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/nvdalocale"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
	"github.com/mxschmitt/playwright-go"
)

// NVDA's touch interaction (touchHandler, the "ts" gestures of globalCommands
// and browseMode), with preset.NVDASettings.TouchScreen on: the simulated
// desktop then has a touch screen NVDA can use (touchHandler.touchSupported),
// and the nvdaTouch action makes NVDA's touch gestures. Off, as on a Windows
// without touch, NVDA+Control+Alt+T says "Touch interaction not supported"
// and NVDA takes no touch gesture.
//
// NVDA's touch handler runs while touch.enabled is on
// (NVDASettings.TouchEnabled, on by default; setTouchSupport):
// NVDA+Control+Alt+T toggles it ("Touch interaction disabled" / "Touch
// interaction enabled"). A new handler starts in object mode
// (TouchHandler._curTouchMode). Its touch modes (availableTouchModes) are
// text mode and object mode, and browse mode while NVDA is in browse mode
// in a document (_browseModeStateChange, on post_browseModeStateChange:
// entering browse mode, or a browse mode document gaining focus, adds it and
// switches to it; leaving it removes it, object mode taking its place). A
// 3-finger tap cycles them, saying the mode ("text mode", "object mode",
// "browse mode": script_touch_changeMode).
//
// A gesture runs the script its ids bind, the touch mode's
// ("ts(object):flickDown") before the plain one ("ts:double_tap"), browse
// mode's document before globalCommands:
//   - tap, hoverDown (touch_newExplore): the object under the finger is the
//     navigator object and the review position its text
//     (ScreenExplorer.updateReview), which NVDA reads as speakTextInfo over
//     makeTextInfo(obj) reads it (the object's range in the document, with
//     the fields it enters); hover (touch_explore) only when the object
//     under the finger changed. A layout object under it (an unnamed
//     section) reads nothing (presentationType). The browse mode cursor
//     doesn't move.
//   - double tap: the navigator object's default action (review_activate,
//     NVDA+Numpad Enter); 2-finger double tap: the NVDA menu (showGui,
//     NVDA+N); tap and hold: a right click at the review position
//     (touch_rightClick: the pointer moved there silently, then "Right
//     click", as Numpad Star), nothing for an object off screen or without
//     a location; hover up: nothing (touch_hoverUp, for touch keyboards).
//   - Object mode: flick up / down the parent / first child (NVDA+Numpad8 /
//     2), 2-finger flick right / left the next / previous object
//     (NVDA+Numpad6 / 4), flick right / left the next / previous in flow
//     (NVDA+Numpad3 / 9), 2-finger flick up / down the next / previous review
//     mode (NVDA+Numpad7 / 1).
//   - Text mode: flick up / down the review cursor's previous / next line
//     (Numpad7 / 9), flick left / right its previous / next character
//     (Numpad1 / 3), 2-finger flick left / right its previous / next word
//     (Numpad4 / 6), hover up its current word (Numpad5), 3-finger flick down
//     say all from it (Numpad Plus).
//   - Browse mode (browseMode.py's touch navigation): flick down / up select
//     the next / previous element type (script_nextBrowseElement), saying
//     its touch label: "default", then those
//     NVDASettings.TouchNavigationElements enables in the registry's order
//     ("headings", "tables", "links", "form fields", "lists" by default);
//     flick right / left move to the next / previous element of that type,
//     as its quick navigation key does (H, Shift+H), or with "default" to
//     the next / previous object in flow (NVDA+Numpad3 / 9). Each document
//     keeps its own type (_browseModeCurrentType).
//
// A script NVDA binds a key to as well runs as that key's script does
// (nvdaKey, st.touchKey set): no Num Lock, no command key spoken, no user
// binding of the key. Each gesture but hover and hover up cancels NVDA's
// speech first (speechEffectWhenExecuted); with Speak command keys on NVDA
// says the gesture's name ("flick right"). In input help a gesture says its
// name and its script's description ("3 finger tap", "Cycles between
// available touch modes") instead, hover saying nothing
// (reportInInputHelp). Asleep, NVDA does nothing with them. A gesture no
// script binds in the touch mode does nothing. With touch interaction off,
// a touch reaches Windows, whose own touch handling isn't simulated.
//
// NVDA 2026.3's gestures, hold (a finger held while another taps,
// "hold + tap"), the pinches ("2 finger pinch in") and the twelve
// sequential flicks ("flick right then left"), have no default binding:
// they do something only where NVDASettings.Gestures binds their ids
// ("ts:flickRightThenLeft", "ts(object):2finger_pinchIn") to one of
// preset.NVDABoundScripts (nvdaTouchBound), which then runs as its key
// does. A gesture from a screen edge (the action's edge) is that edge's
// ("ts:left_flickRight", "left edge flick right") only with
// NVDASettings.EdgeGestures on; NVDA binds nothing to one, so only a
// binding runs it. Off, the edge is dropped (touchHandler._getEdge) and it
// is the plain gesture. The edge isn't worked out from the point: the
// simulated screen's geometry isn't Windows'. A user binding of the browse
// mode document's (in browse mode; elementsList in focus mode too) comes
// before browse mode's own touch scripts, one of globalCommands' before
// NVDA's default touch bindings (scriptHandler.findScript).
//
// The settings dialog's Touch Interaction panel (settingspanel.go) sets
// touch.enabled, touch typing mode (NVDASettings.TouchTyping) and edge
// gestures. Touch typing mode only changes what hover up does on a key of
// Windows' touch keyboard, which isn't simulated: on a page a hover up
// does nothing either way.
//
// The gestures are NVDA's alone: VoiceOver's feed gets nothing of them,
// only what they did on the page.

// nvdaTouchMode is a touch mode (touchHandler.TouchMode).
type nvdaTouchMode int

const (
	touchModeText nvdaTouchMode = iota
	touchModeObject
	touchModeBrowse
)

// label is m's display string.
func (m nvdaTouchMode) label() string {
	return [...]string{"text mode", "object mode", "browse mode"}[m]
}

// id is m's value (TouchMode), as a "ts(mode):" gesture id names it.
func (m nvdaTouchMode) id() string {
	return [...]string{"text", "object", "browse"}[m]
}

// nvdaTouchState is NVDA's touch handler: whether it runs, its touch mode,
// the touch modes available, the browse mode state last notified, what its
// screen explorer read last and each document's browse mode element type.
type nvdaTouchState struct {
	on   bool // touchHandler.handler is not None
	mode nvdaTouchMode
	// browseAvail: BROWSE is in availableTouchModes (module state: it
	// outlives a handler).
	browseAvail bool
	// browse is the browse mode state post_browseModeStateChange last
	// told, for the document docPage showed at docURL.
	browse  bool
	docPage playwright.Page
	docURL  string
	// explorePos is the object whose text the screen explorer read last
	// (_pos): a backendDOMNodeId, 0 for none.
	explorePos int
	// types is each document's _browseModeCurrentType ("" for default).
	types map[playwright.Page]nvdaTouchDocType
}

// nvdaTouchDocType is a document's browse mode touch element type.
type nvdaTouchDocType struct {
	url, typ string
}

// nvdaTouchSupported reports whether st's NVDA has a touch screen.
func nvdaTouchSupported(st *nvdaState) bool {
	return nvdaSettingsOf(st).TouchScreen
}

// nvdaTouchInBrowse reports whether NVDA is in browse mode in a document
// (the mode it was in, in its own modes: input help, sleep, review).
func nvdaTouchInBrowse(a *announcer, st *nvdaState) bool {
	m := modeOf(st)
	switch m {
	case action.NVDAModeReview, action.NVDAModeInputHelp, action.NVDAModeOneKeyPass, action.NVDAModeSleep:
		m = st.before
		if m == action.NVDAModeReview {
			m = st.reviewBase // asleep, … over review mode
		}
	}
	return m == action.NVDAModeBrowse && a != nil && a.cdp != nil && a.page != nil && !st.noDoc
}

// nvdaTouchSync brings st's touch handler up to date: it starts (in object
// mode, its screen explorer new) or stops as touch.enabled says
// (setTouchSupport, handlePostConfigProfileSwitch), then hears the browse
// mode state, if it changed or another document has it
// (_browseModeStateChange, which does nothing without a handler).
func nvdaTouchSync(a *announcer, st *nvdaState) {
	if a == nil || st == nil || !nvdaTouchSupported(st) {
		return
	}
	t := &st.touch
	if on := nvdaSettingsOf(st).TouchEnabled; on != t.on {
		t.on = on
		t.mode, t.explorePos = touchModeObject, 0
	}
	browse := nvdaTouchInBrowse(a, st)
	var page playwright.Page
	url := ""
	if browse {
		page, url = a.page, a.page.URL()
	}
	newDoc := browse && (page != t.docPage || !nvdaTouchSameDoc(t.docURL, url))
	if browse == t.browse && !newDoc {
		return
	}
	t.browse, t.docPage, t.docURL = browse, page, url
	if !t.on {
		return
	}
	if browse {
		t.browseAvail, t.mode = true, touchModeBrowse
		return
	}
	t.browseAvail = false
	if t.mode == touchModeBrowse {
		t.mode = touchModeObject
	}
}

// nvdaTouchModes are the touch modes available (availableTouchModes).
func nvdaTouchModes(t *nvdaTouchState) []nvdaTouchMode {
	if t.browseAvail {
		return []nvdaTouchMode{touchModeText, touchModeObject, touchModeBrowse}
	}
	return []nvdaTouchMode{touchModeText, touchModeObject}
}

// toggleTouchSupport is NVDA+Control+Alt+T (script_toggleTouchSupport) on a
// desktop with a touch screen: touch.enabled flips, the handler starting or
// stopping, and NVDA says so. It returns the result to report.
func toggleTouchSupport(a *announcer, st *nvdaState) string {
	nvdaTouchSync(a, st)
	st.settings.TouchEnabled = !st.settings.TouchEnabled
	nvdaTouchSync(a, st)
	if st.settings.TouchEnabled {
		messageNVDA(a, tr(a, "Touch interaction enabled"))
		return "NVDA turned its touch interaction on (touch.enabled): it takes touch gestures (the nvdaTouch action) again, in object mode."
	}
	messageNVDA(a, tr(a, "Touch interaction disabled"))
	return "NVDA turned its touch interaction off (touch.enabled): it takes no touch gestures until NVDA+Control+Alt+T turns it on again."
}

// nvdaTouchScriptKind is what a touch gesture's script does.
type nvdaTouchScriptKind int

const (
	touchNone        nvdaTouchScriptKind = iota // no script: nothing happens
	touchKey                                    // a script NVDA binds key to as well
	touchChangeMode                             // touch_changeMode
	touchNewExplore                             // touch_newExplore
	touchExplore                                // touch_explore
	touchHoverUp                                // touch_hoverUp: nothing on the web
	touchRightClick                             // touch_rightClick
	touchNextType                               // nextBrowseElement / prevBrowseElement
	touchNextElement                            // nextSelectedElement / prevSelectedElement
	touchBound                                  // one of NVDABoundScripts, bound in Gestures
)

// nvdaTouchScript is the script a gesture runs.
type nvdaTouchScript struct {
	kind    nvdaTouchScriptKind
	key     string // touchKey's desktop key, in NVDA's gesture notation
	forward bool   // touchNextType and touchNextElement's direction
	// bound is touchBound's script.
	bound *preset.NVDABoundScript
}

// nvdaTouchTextKeys are globalCommands' ts(text) bindings, by gesture: the
// review cursor's scripts, as their desktop keys.
var nvdaTouchTextKeys = map[action.NVDATouchGestureName]string{
	action.NVDATouchFlickUp: "numpad7", action.NVDATouchFlickDown: "numpad9",
	action.NVDATouchFlickLeft: "numpad1", action.NVDATouchFlickRight: "numpad3",
	action.NVDATouchTwoFingerFlickLeft: "numpad4", action.NVDATouchTwoFingerFlickRight: "numpad6",
	action.NVDATouchHoverUp: "numpad5", action.NVDATouchThreeFingerFlickDown: "numpadPlus",
}

// nvdaTouchObjectKeys are globalCommands' ts(object) bindings: object
// navigation and the review modes.
var nvdaTouchObjectKeys = map[action.NVDATouchGestureName]string{
	action.NVDATouchFlickUp: "NVDA+numpad8", action.NVDATouchFlickDown: "NVDA+numpad2",
	action.NVDATouchTwoFingerFlickRight: "NVDA+numpad6", action.NVDATouchTwoFingerFlickLeft: "NVDA+numpad4",
	action.NVDATouchFlickRight: "NVDA+numpad3", action.NVDATouchFlickLeft: "NVDA+numpad9",
	action.NVDATouchTwoFingerFlickUp: "NVDA+numpad7", action.NVDATouchTwoFingerFlickDown: "NVDA+numpad1",
}

// nvdaTouchScriptOf is the script gesture g runs in touch mode m: browse
// mode's document's ts(browse) scripts first, then globalCommands'
// ts(mode) ones, then its plain ts ones.
func nvdaTouchScriptOf(m nvdaTouchMode, g action.NVDATouchGestureName) nvdaTouchScript {
	if m == touchModeBrowse {
		switch g {
		case action.NVDATouchFlickDown, action.NVDATouchFlickUp:
			return nvdaTouchScript{kind: touchNextType, forward: g == action.NVDATouchFlickDown}
		case action.NVDATouchFlickRight, action.NVDATouchFlickLeft:
			return nvdaTouchScript{kind: touchNextElement, forward: g == action.NVDATouchFlickRight}
		}
	}
	keys := map[nvdaTouchMode]map[action.NVDATouchGestureName]string{touchModeText: nvdaTouchTextKeys, touchModeObject: nvdaTouchObjectKeys}[m]
	if k, ok := keys[g]; ok {
		return nvdaTouchScript{kind: touchKey, key: k}
	}
	switch g {
	case action.NVDATouchTap, action.NVDATouchHoverDown:
		return nvdaTouchScript{kind: touchNewExplore}
	case action.NVDATouchHover:
		return nvdaTouchScript{kind: touchExplore}
	case action.NVDATouchHoverUp:
		return nvdaTouchScript{kind: touchHoverUp}
	case action.NVDATouchDoubleTap:
		return nvdaTouchScript{kind: touchKey, key: "NVDA+numpadEnter"}
	case action.NVDATouchTwoFingerDoubleTap:
		return nvdaTouchScript{kind: touchKey, key: "NVDA+n"}
	case action.NVDATouchThreeFingerTap:
		return nvdaTouchScript{kind: touchChangeMode}
	case action.NVDATouchTapAndHold:
		return nvdaTouchScript{kind: touchRightClick}
	}
	return nvdaTouchScript{}
}

// nvdaTouchDocs are the touch scripts' descriptions (globalCommands' and
// browseMode's), as input help says them; touch_hoverUp has none.
var nvdaTouchDocs = map[nvdaTouchScriptKind]string{
	touchChangeMode: "Cycles between available touch modes",
	touchNewExplore: "Reports the object and content directly under your finger",
	touchExplore:    "Reports the new object or content under your finger if different to where your finger was last",
	touchRightClick: "Clicks the right mouse button at the current touch position. This is generally used to activate a context menu.",
}

// nvdaTouchDoc is script s's description in loc, "" for none.
func nvdaTouchDoc(loc *nvdalocale.Locale, s nvdaTouchScript) string {
	switch s.kind {
	case touchKey:
		return nvdalocale.T(loc, "", nvdaGlobalCommandDocs[s.key])
	case touchNextType:
		if s.forward {
			return nvdalocale.T(loc, "", "Selects the next element type for browse mode touch navigation")
		}
		return nvdalocale.T(loc, "", "Selects the previous element type for browse mode touch navigation")
	case touchNextElement:
		if s.forward {
			return nvdalocale.T(loc, "", "Moves to the next element of the selected type in browse mode touch navigation")
		}
		return nvdalocale.T(loc, "", "Moves to the previous element of the selected type in browse mode touch navigation")
	case touchBound:
		return boundScriptDoc(loc, *s.bound)
	case touchNone, touchHoverUp:
		return ""
	}
	return nvdalocale.T(loc, "", nvdaTouchDocs[s.kind])
}

// nvdaTouchActionNames are touchTracker.TouchAction's display strings
// (pgettext "touch action"), by its value.
var nvdaTouchActionNames = map[string]string{
	"tap": "tap", "hold": "hold", "tapandhold": "tap and hold",
	"flickup": "flick up", "flickdown": "flick down", "flickleft": "flick left", "flickright": "flick right",
	"hoverdown": "hover down", "hover": "hover", "hoverup": "hover up",
	"pinchin": "pinch in", "pinchout": "pinch out",
	"flickrightthenleft": "flick right then left", "flickleftthenright": "flick left then right",
	"flickupthendown": "flick up then down", "flickdownthenup": "flick down then up",
	"flickrightthenup": "flick right then up", "flickrightthendown": "flick right then down",
	"flickleftthenup": "flick left then up", "flickleftthendown": "flick left then down",
	"flickupthenright": "flick up then right", "flickupthenleft": "flick up then left",
	"flickdownthenright": "flick down then right", "flickdownthenleft": "flick down then left",
}

// nvdaTouchGestureName is g's display name in loc, made from edge ("" for
// none) (TouchInputGesture.getDisplayTextForIdentifier): "3 finger tap",
// "double tap", "2 finger flick right", "flick right then left", "left
// edge flick right" ("{edgeLabel} {action}", then the plural and the
// fingers), "hold + tap" (the held fingers' action, " + ", the other's).
func nvdaTouchGestureName(loc *nvdalocale.Locale, g action.NVDATouchGestureName, edge action.NVDATouchEdge) string {
	fingers, plural, act, held, _ := action.NVDATouchParts(g)
	name := nvdalocale.T(loc, "touch action", nvdaTouchActionNames[act])
	if edge != "" {
		name = nvdalocale.TNamed(loc, "", "{edgeLabel} {action}", map[string]string{
			"edgeLabel": nvdalocale.T(loc, "touch edge", string(edge)+" edge"), "action": name})
	}
	if plural != "" {
		name = nvdalocale.TNamed(loc, "", plural+" {action}", map[string]string{"action": name})
	}
	if fingers > 1 {
		name = nvdalocale.TNNamed(loc, "", "{numFingers} finger {action}", "{numFingers} finger {action}", fingers,
			map[string]string{"numFingers": fmt.Sprint(fingers), "action": name})
	}
	if held {
		// A 1finger_hold: the finger count isn't said for one finger.
		name = nvdalocale.T(loc, "touch action", "hold") + " + " + name
	}
	return name
}

// nvdaTouchFullIDs are gesture g's ids from edge in touch mode m, in
// NVDA's order (TouchInputGesture.identifiers, normalized): each id's
// touch mode's ("ts(object):flickright") before its plain one.
func nvdaTouchFullIDs(m nvdaTouchMode, g action.NVDATouchGestureName, edge action.NVDATouchEdge) []string {
	var out []string
	for _, id := range action.NVDATouchIDs(g, edge) {
		out = append(out, "ts("+m.id()+"):"+id, "ts:"+id)
	}
	return out
}

// nvdaTouchBound is the script st's Gestures bind gesture g from edge to
// in touch mode m, as NVDA's findScript finds it, mode being the mode NVDA
// is in (the one it was in, in input help): the browse mode document's
// (in browse mode; elementsList in focus mode too) for any of the
// gesture's ids before globalCommands', each class taking its ids in their
// order. doc reports whether it is the document's. ok is false when
// Gestures binds the gesture to nothing that runs.
func nvdaTouchBound(a *announcer, st *nvdaState, mode action.NVDAMode, m nvdaTouchMode, g action.NVDATouchGestureName, edge action.NVDATouchEdge) (s preset.NVDABoundScript, doc, ok bool) {
	gestures := nvdaSettingsOf(st).Gestures
	if len(gestures) == 0 {
		return preset.NVDABoundScript{}, false, false
	}
	byID := map[string]string{}
	for id, script := range gestures {
		if preset.IsNVDATouchGestureID(id) {
			byID[preset.NormalizedNVDATouchGestureID(id)] = script
		}
	}
	var global *preset.NVDABoundScript
	for _, id := range nvdaTouchFullIDs(m, g, edge) {
		b, found := preset.NVDABoundScriptOf(byID[id])
		if !found {
			continue
		}
		if !b.Document() {
			if global == nil {
				global = &b
			}
			continue
		}
		// The tree interceptor's scripts, unless it passes keys through
		// (focus mode), but ignoreTreeInterceptorPassThrough's.
		if browseDocKeys(a, st) && (browseLike(st, mode) || b.Focus) {
			return b, true, true
		}
	}
	if global != nil {
		return *global, false, true
	}
	return preset.NVDABoundScript{}, false, false
}

// keyText is k as nvdaKey reads it ("NVDA+control+alt+ArrowDown").
func keyText(k key) string {
	var parts []string
	for _, m := range []struct {
		on   bool
		name string
	}{{k.nvda, "NVDA"}, {k.ctrl, "control"}, {k.alt, "alt"}, {k.shift, "shift"}, {k.meta, "meta"}} {
		if m.on {
			parts = append(parts, m.name)
		}
	}
	return strings.Join(append(parts, k.base), "+")
}

// nvdaTouchGesture makes touch gesture g (at p, for tap, hoverDown and
// hover; from edge, "" for none) on b's touch screen, as NVDA's touch
// handler executes it (_executeGesture, inputCore's executeGesture), and
// returns what to report back.
func nvdaTouchGesture(b *Browser, g action.NVDATouchGestureName, p *action.Point, edge action.NVDATouchEdge) (res *string, err error) {
	msg := func(s string) (*string, error) { return &s, nil }
	if _, _, _, _, ok := action.NVDATouchParts(g); !ok {
		return nil, fmt.Errorf("unknown NVDA touch gesture %q", g)
	}
	a := b.announcer
	if a == nil {
		return msg("NVDA isn't running in this session: the touch gesture did nothing.")
	}
	a.mu.Lock()
	locked := true
	defer func() {
		if locked {
			a.mu.Unlock()
		}
	}()
	if a.nvda == nil {
		a.nvda = nvdaOf(b)
	}
	processLocked(a)
	st := a.nvda
	if !nvdaTouchSupported(st) {
		return msg("The simulated desktop has no touch screen (the preset's NVDASettings.TouchScreen is off): the touch gesture did nothing.")
	}
	if nvdaExited(st) {
		return msg("NVDA isn't running (it exited): it took no touch gesture, and Windows' own handling of the touch isn't simulated, so nothing happened.")
	}
	nvdaTouchSync(a, st)
	if !st.touch.on {
		return msg("NVDA's touch interaction is off (touch.enabled; NVDA+Control+Alt+T turns it on): NVDA took no touch gesture, and Windows' own handling of the touch isn't simulated, so nothing happened.")
	}
	mode := modeOf(st)
	if mode == action.NVDAModeSleep {
		return msg("NVDA is asleep (sleep mode): its touch gestures don't run, so the gesture did nothing.")
	}
	// The edge is in the gesture's ids only with edge gestures on
	// (touchHandler._getEdge returns None otherwise).
	if edge != "" && !nvdaSettingsOf(st).EdgeGestures {
		edge = ""
		defer func() {
			if res != nil {
				s := *res + " (NVDA's edge gestures are off (NVDASettings.EdgeGestures, the Touch Interaction panel's \"Enable edge gestures\"), so it took the gesture as the plain one, not its edge's.)"
				res = &s
			}
		}()
	}
	name := nvdaTouchGestureName(localeOf(a), g, edge)
	script := nvdaTouchScript{} // NVDA's default touch bindings have no edge
	if edge == "" {
		script = nvdaTouchScriptOf(st.touch.mode, g)
	}
	// A binding of Gestures: the document's before browse mode's own touch
	// scripts, globalCommands' before NVDA's default ones.
	helpMode := mode
	if mode == action.NVDAModeInputHelp {
		helpMode = st.before
	}
	if bound, doc, ok := nvdaTouchBound(a, st, helpMode, st.touch.mode, g, edge); ok &&
		(doc || script.kind != touchNextType && script.kind != touchNextElement) {
		script = nvdaTouchScript{kind: touchBound, bound: &bound}
	}
	// The gesture's speech effect, before input help or its script:
	// SPEECHEFFECT_CANCEL, but none for hover and hover up.
	if g != action.NVDATouchHover && g != action.NVDATouchHoverUp {
		cancelSpeechNVDA(a)
	}
	if gesturesCapturing(st) {
		return msg("NVDA's Input Gestures dialog waits for a key: taking a touch gesture there isn't simulated, so nothing happened.")
	}
	if mode == action.NVDAModeInputHelp {
		if g == action.NVDATouchHover {
			// reportInInputHelp is False: only logged.
			return msg("NVDA's input help doesn't report a hover: nothing happened.")
		}
		onDemand(st, func() {
			doc := nvdaTouchDoc(localeOf(a), script)
			// _handleInputHelp's braille message before its speech: the
			// gesture's displayName, then its script's description.
			nvdaBrailleMessage(a, inputHelpBraille(name, "", doc))
			sayNVDASymbolsAll(a, name)
			if doc != "" {
				sayNVDA(a, doc)
			}
		})
		return msg("NVDA input help described this touch gesture instead of performing it: nothing happened.")
	}
	if nvdaSettingsOf(st).SpeakCommandKeys {
		sayNVDA(a, name) // executeGesture: speakCommandKeys and shouldReportAsCommand
	}
	modeName := st.touch.mode.label()
	ran := ""
	switch script.kind {
	case touchNone:
		return msg(fmt.Sprintf("NVDA binds nothing to this gesture in %s (and NVDASettings.Gestures doesn't bind it): nothing happened.", modeName))
	case touchHoverUp:
		if nvdaSettingsOf(st).TouchTyping {
			return msg("NVDA's hover up presses a key of Windows' touch keyboard with touch typing mode on, but the navigator object isn't one (the touch keyboard isn't simulated): nothing happened.")
		}
		return msg("NVDA's hover up does something only on a touch keyboard, and touch typing mode is off (a key there takes a double tap): nothing happened.")
	case touchBound:
		ran = "NVDA ran " + script.bound.Script + ", the script NVDASettings.Gestures binds this touch gesture to. "
		if keylessScript(script.bound.Script) {
			return msg(runKeylessScript(a, st, script.bound.Script, "touch gesture"))
		}
		script = nvdaTouchScript{kind: touchKey, key: keyText(defaultGestureKey(script.bound.Gestures[0]))}
	case touchChangeMode:
		t := &st.touch
		modes := nvdaTouchModes(t)
		i := 0
		for j, m := range modes {
			if m == t.mode {
				i = j
			}
		}
		t.mode = modes[(i+1)%len(modes)]
		messageNVDA(a, tr(a, t.mode.label()))
		return msg(fmt.Sprintf("NVDA's touch mode is now %s: flicks do what that mode binds.", t.mode.label()))
	case touchNewExplore, touchExplore:
		res, err := nvdaTouchExplore(a, st, p.X, p.Y, script.kind == touchNewExplore)
		return &res, err
	case touchRightClick:
		res, err := nvdaTouchRightClick(a, st)
		return &res, err
	case touchNextType:
		return msg(nvdaTouchNextType(a, st, script.forward))
	case touchNextElement:
		if typ := nvdaTouchTypeOf(a, st); typ != "" {
			res, err := nvdaTouchNextElement(a, st, typ, script.forward)
			return &res, err
		}
		// "default": navigatorObject_nextInFlow / previousInFlow.
		key := "NVDA+numpad9"
		if script.forward {
			key = "NVDA+numpad3"
		}
		script = nvdaTouchScript{kind: touchKey, key: key}
	}
	// A script NVDA binds a key to as well: as that key runs it, in the
	// mode NVDA is in (one-key pass-through is the keyboard's alone).
	pass := mode == action.NVDAModeOneKeyPass
	if pass {
		unstack(st)
	}
	st.touchKey = true
	a.mu.Unlock()
	locked = false
	handled, result, err := nvdaKey(b, script.key)
	a.mu.Lock()
	locked = true
	st.touchKey = false
	if pass {
		stackOver(st)
		st.mode = action.NVDAModeOneKeyPass
	}
	if err != nil {
		return nil, err
	}
	if !handled {
		return msg(ran + "NVDA did nothing with this touch gesture.")
	}
	if result == nil || *result == "" || *result == nvdaHandled {
		return msg(ran + "NVDA handled this touch gesture.")
	}
	return msg(ran + strings.Replace(*result, "the key didn't reach the page", "the gesture didn't reach the page", 1))
}

// nvdaTouchTypeOf is the browse mode touch element type of a's document
// ("" for default), as it selected it last.
func nvdaTouchTypeOf(a *announcer, st *nvdaState) string {
	d, ok := st.touch.types[a.page]
	if !ok || !nvdaTouchSameDoc(d.url, a.page.URL()) {
		return ""
	}
	return d.typ
}

// nvdaTouchNextType is a flick down / up in browse touch mode
// (script_nextBrowseElement / script_prevBrowseElement): the next or
// previous of the element types enabled, "default" first, selected for
// a's document, and said.
func nvdaTouchNextType(a *announcer, st *nvdaState, forward bool) string {
	enabled := map[string]bool{}
	for _, t := range preset.NVDATouchNavigationElementsOf(nvdaSettingsOf(st)) {
		enabled[t] = true
	}
	types := []preset.NVDATouchElement{{Label: "default"}}
	for _, e := range preset.NVDATouchNavigationElements() {
		if enabled[e.Type] {
			types = append(types, e)
		}
	}
	cur := nvdaTouchTypeOf(a, st)
	i := -1
	if !forward {
		i = 0
	}
	for j, e := range types {
		if e.Type == cur {
			i = j
		}
	}
	if forward {
		i = (i + 1) % len(types)
	} else {
		i = (i - 1 + len(types)) % len(types)
	}
	if st.touch.types == nil {
		st.touch.types = map[playwright.Page]nvdaTouchDocType{}
	}
	st.touch.types[a.page] = nvdaTouchDocType{url: a.page.URL(), typ: types[i].Type}
	label := nvdaTouchElementLabel(localeOf(a), types[i])
	messageNVDA(a, label)
	if types[i].Type == "" {
		return "NVDA's browse mode touch navigation now moves by object (default): a flick right / left goes to the next / previous object in flow."
	}
	return "NVDA's browse mode touch navigation now moves by " + nvdaTouchElementLabel(nil, types[i]) + ": a flick right / left goes to the next / previous one."
}

// nvdaTouchElementLabel is e's touch label in loc ("headings", "headings
// level 2"; "default" for the default type).
func nvdaTouchElementLabel(loc *nvdalocale.Locale, e preset.NVDATouchElement) string {
	if e.Level > 0 {
		return nvdalocale.TNamed(loc, "", e.Label, map[string]string{"i": fmt.Sprint(e.Level)})
	}
	return nvdalocale.T(loc, "", e.Label)
}

// nvdaTouchQuickNavKeys are the element types quick navigation keys move
// by (addQuickNav's key), for those whose script the simulation runs as
// that key's (quickNav); the others are gestureQuickNav's.
var nvdaTouchQuickNavKeys = map[string]string{
	"heading": "h", "heading1": "1", "heading2": "2", "heading3": "3", "heading4": "4", "heading5": "5",
	"heading6": "6", "heading7": "7", "heading8": "8", "heading9": "9", "table": "t", "link": "k",
	"visitedLink": "v", "unvisitedLink": "u", "formField": "f", "list": "l", "listItem": "i", "button": "b",
	"edit": "e", "frame": "m", "separator": "s", "radioButton": "r", "comboBox": "c", "checkBox": "x",
	"graphic": "g", "blockQuote": "q", "notLinkBlock": "n", "landmark": "d", "embeddedObject": "o",
	"annotation": "a", "error": "w", "textParagraph": "p",
}

// nvdaTouchNextElement is a flick right / left in browse touch mode with
// element type typ selected (script_nextSelectedElement): its quick
// navigation script (script_nextHeading, …) runs, as its key's does, and
// the browse mode cursor's move is followed as quick navigation's is (the
// review cursor, the page's scroll, braille).
func nvdaTouchNextElement(a *announcer, st *nvdaState, typ string, forward bool) (string, error) {
	buf, err := vbufFor(a)
	if err != nil {
		return "", err
	}
	if len(buf.lines) == 0 {
		sayNVDA(a, tr(a, "blank"))
		return "NVDA's browse mode document is empty: nothing to move to.", nil
	}
	from, focusMoves := saveCursor(st), st.focusMoves
	if k, ok := nvdaTouchQuickNavKeys[typ]; ok {
		quickNav(a, buf, k, forward)
	} else {
		gestureQuickNav(a, buf, typ, forward)
	}
	if st.line == from.line && st.offset == from.offset {
		return "NVDA's browse mode cursor didn't move: there is none in that direction.", nil
	}
	st.caretByFocus = false
	reviewFollow(st)
	if st.focusMoves == focusMoves {
		nvdaScrollToCaret(a, buf) // _set_selection(reason=QUICKNAV)
		if st.sel == nil {
			nvdaBrailleCursorMoved(a, buf)
		}
	}
	return "NVDA's browse mode cursor moved to the " + map[bool]string{true: "next", false: "previous"}[forward] + " one of the selected type (" + typ + "); focus didn't move.", nil
}

// nvdaTouchExplore is touch_newExplore (fresh) and touch_explore: the
// screen explorer moves to (x, y), the page's viewport's CSS pixels
// (ScreenExplorer.moveTo, updateReview on).
func nvdaTouchExplore(a *announcer, st *nvdaState, x, y float64, fresh bool) (string, error) {
	const none = "NVDA found nothing to read under the finger."
	if a.cdp == nil {
		return none, nil
	}
	m, err := mouseChunk(a, x, y)
	if err != nil || m.buf == nil {
		return none, err
	}
	full, err := vbufFor(a)
	if err != nil {
		return "", err
	}
	n, ok := full.byBackend[m.buf.nodes[m.obj].ax.BackendNodeID]
	if !ok {
		return none, nil
	}
	// The object under the finger, but not a layout one (an unnamed
	// section): presentationType content, or a paragraph.
	if presType(full, n) == presLayout && full.nodes[n].field.Role != "paragraph" {
		return none, nil
	}
	t := &st.touch
	id := full.nodes[n].ax.BackendNodeID
	// Its text in the document: makeTextInfo(obj), at its first line.
	at := n
	for at >= 0 {
		if _, ok := full.lineOf[at]; ok {
			break
		}
		at = full.nodes[at].parent
	}
	if at < 0 {
		return none, nil
	}
	nvdaBrailleAutoTether(a, true) // the navigator object moved
	reviewAt(a, st, full, n)       // setNavigatorObject, setReviewPosition
	if !fresh && id == t.explorePos {
		return "NVDA's screen explorer is still on the same object: it said nothing.", nil
	}
	t.explorePos = id
	cancelSpeechNVDA(a)
	// speakTextInfo(pos, reason=CARET): the browse mode cursor stays.
	browse := saveCursor(st)
	speakFocusNode(a, full, at)
	loadCursor(st, browse)
	return "NVDA read what is under the finger and made it its navigator object (the review cursor is there); focus and the browse mode cursor didn't move.", nil
}

// touchRectJS is the element this is (or a text node's parent) in the
// page's CSS pixels, and the viewport's size: [left, top, width, height,
// viewport width, viewport height], or null without a box.
const touchRectJS = `function () {
  const el = this.nodeType === 1 ? this : this.parentElement;
  if (!el) return null;
  const r = el.getBoundingClientRect();
  return r.width || r.height ? [r.left, r.top, r.width, r.height, window.innerWidth, window.innerHeight] : null;
}`

// nvdaTouchRightClick is touch_rightClick: the pointer goes to the review
// position's start (pointAtStart), silently (winUser.setCursorPos), and the
// right button clicks there, as Numpad Star does (script_rightMouseClick:
// "Right click"). An object off screen, or with no location, is left
// alone (State.OFFSCREEN, INVISIBLE).
func nvdaTouchRightClick(a *announcer, st *nvdaState) (string, error) {
	const left = "NVDA's navigator object is off screen or has no location: the tap and hold did nothing."
	if a.cdp == nil {
		return left, nil
	}
	defer a.cdp.Send("Runtime.releaseObjectGroup", map[string]any{"objectGroup": reportGroup}) //nolint:errcheck // best-effort cleanup
	full, err := vbufFor(a)
	if err != nil {
		return "", err
	}
	n := reviewNodeAt(a, st, full)
	for n >= 0 && full.nodes[n].ax.BackendNodeID == 0 {
		n = full.nodes[n].parent
	}
	if n < 0 {
		return left, nil
	}
	id, err := resolveBackend(a.cdp, full.nodes[n].ax.BackendNodeID, reportGroup)
	if err != nil {
		return "", err
	}
	var r []float64
	if err := callOn(a, id, touchRectJS, &r); err != nil {
		return "", err
	}
	if len(r) != 6 || r[0]+r[2] <= 0 || r[1]+r[3] <= 0 || r[0] >= r[4] || r[1] >= r[5] {
		return left, nil
	}
	x, y := r[0]+1, r[1]+1
	if err := a.page.Mouse().Move(x, y); err != nil {
		return "", err
	}
	st.mouseX, st.mouseY = x, y
	_, res, err := mouseButtonKey(a, parseKey("numpadMultiply"))
	return res + " (NVDA moved it to its review position first.)", err
}

// nvdaTouchSameDoc reports whether url is still the document at was: the
// same URL, or its fragment alone changed.
func nvdaTouchSameDoc(was, url string) bool {
	return was == url || sameDocument(was, url)
}
