package session

import (
	"fmt"
	"math"
	"time"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/nvdalocale"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// NVDA's magnifier (globalCommands' magnifier scripts, _magnifier's
// commands), braille's tether, mode and automatic scroll keys, touch
// support's key and the reload plugins key, in every mode NVDA takes keys
// in. The simulation shows no screen and has no braille display, so nothing
// visible changes: what is simulated is what NVDA says, and the state it
// keeps for the next press.
//
// The magnifier (full-screen, NVDA's default view):
//   - NVDA+Shift+W (toggleMagnifier) starts it ("Magnifier enabled") or
//     stops it ("Magnifier disabled"); start and stop keep magnifier.enabled
//     in the configuration in step. While the screen curtain is on it can't
//     start: NVDA says MagnifierStartError's "Cannot enable magnifier. Please
//     disable screen curtain first." and magnifier.enabled goes off.
//   - NVDA+Shift+= and NVDA+Shift+- (zoom) move the zoom by STEP_FACTOR (50)
//     within 100 and 5000 (it stays put past either) and say
//     ZoomLevel.zoomMessage ("2.5x"); magnifier.zoom keeps it. With the
//     magnifier off, zooming in starts it (toggleMagnifier, the zoom as it
//     was) and zooming out says magnifierIsActiveVerify's "Cannot zoom out
//     when Magnifier is not active.".
//   - NVDA+Alt+arrows and NVDA+Shift+Alt+arrows (pan) move the magnified
//     view by panStep (10) percent of the width it shows, or to the screen's
//     edge, silently; a pan that can't move says PAN_ACTION_TO_EDGE_MESSAGES
//     ("left edge"). The view is kept within the screen
//     (_getScreenLimits, centre mode). It is centred on what it tracks, NVDA's
//     system focus position (the caret, browse mode's cursor in browse mode,
//     as NVDA+Numpad Delete places it), until a pan; it follows that position
//     again once it moves (_managePanning). Mouse, review cursor and navigator
//     object tracking aren't simulated.
//   - NVDA+Shift+I (toggleFilter) cycles the color filter (Normal, Grayscale,
//     Inverted; magnifier.filter) and says "Color filter Grayscale".
//   - NVDA+Shift+L (startSpotlight) shows the entire screen: "Showing entire
//     screen", or "The screen overview is already active" while it shows. The
//     overview zooms out (40 steps of 12 ms), waits 2 seconds for the mouse,
//     which doesn't move here, and zooms back, then NVDA says "Back to normal
//     view": that is said with what comes next once the time has passed.
//   - With the magnifier off, a key that needs it says "Cannot {action} when
//     Magnifier is not active." ("pan left", "cycle color filters", "show
//     screen overview").
//   - The screen curtain turning on stops a running magnifier silently
//     (onScreenCurtainEnabled), magnifier.enabled unchanged; turning it off
//     starts it again (onScreenCurtainDisabled).
//
// NVDA+Control+C saves magnifier.enabled, zoom and filter with the rest of
// the configuration; NVDA+Control+R (and factory defaults) stops the
// magnifier (terminate, not persisted), loads them and starts it again,
// silently, if the configuration has it enabled (initialize), unless the
// screen curtain is on, when magnifier.enabled goes off instead.
//
// Braille, with no braille display (braille.handler isn't enabled):
//   - NVDA+Control+T (braille_toggleTether) cycles braille.tetherTo
//     (automatically, to focus, to review) and says "Braille tethered to
//     focus"; with the braille mode on speech output it is blocked: "Action
//     unavailable while the braille mode is set to speech output".
//   - NVDA+Alt+T (toggleBrailleMode) cycles braille.mode and says "Braille
//     mode display speech output" / "Braille mode follow cursors".
//   - NVDA+Alt+K (toggleBrailleAutoScroll) says "Automatic scrolling enabled",
//     and schedules braille.handler.autoScroll messageTimeout (4) seconds on
//     (at once with the braille mode on speech output); with no display it
//     never scrolls, so a press says "Automatic scrolling disabled" only while
//     an enabling one is still pending, then "enabled" again. With a display
//     the call starts the automatic scroll (nvdaBrailleAutoScroll).
//   - NVDA+Alt+L and NVDA+Alt+J move braille.autoScrollRate by 0.5 within 1
//     and 20 and say "Scroll rate 50", the rate as a percentage of its range
//     (valueToPercentage).
//
// NVDA+Control+C saves braille.tetherTo, mode and autoScrollRate;
// NVDA+Control+R reverts them.
//
// NVDA+Control+Alt+T (toggleTouchSupport) says "Touch interaction not
// supported" when the simulated desktop has no touch screen
// (NVDASettings.TouchScreen off: touchHandler.setTouchSupport raises
// NotImplementedError), so touch.enabled stays as it was; with one, it
// toggles touch.enabled, "Touch interaction disabled" / "Touch interaction
// enabled" (see nvdatouch.go). NVDA+Control+F3 (reloadPlugins) says
// "Plugins reloaded".
//
// NVDA+Control+Z (the Python console), NVDA+Alt+R and NVDA+Alt+Tab (Remote
// Access) and NVDA+Control+A (the braille display selection dialog) open
// windows the simulation doesn't have: each says so. VoiceOver hears none of
// it.

// magnifierConfig is NVDA's [magnifier] configuration section, as far as the
// simulation keeps it; its zero value is NVDA's defaults.
type magnifierConfig struct {
	enabled bool
	zoom    int // percent; 0 is the default, 200
	filter  magnifierFilter
}

// zoomLevel is c's zoom, in percent.
func (c magnifierConfig) zoomLevel() int {
	if c.zoom == 0 {
		return magnifierDefaultZoom
	}
	return c.zoom
}

// magnifierFilter is a magnifier color filter (_magnifier's Filter), in
// NVDA's order.
type magnifierFilter int

const (
	filterNormal magnifierFilter = iota
	filterGrayscale
	filterInverted
	filterCount
)

// label is f's display string (pgettext "magnifier").
func (f magnifierFilter) label() string {
	return [...]string{"Normal", "Grayscale", "Inverted"}[f]
}

const (
	magnifierDefaultZoom = 200  // configSpec's magnifier.zoom
	magnifierMinZoom     = 100  // ZoomLevel.MIN_ZOOM
	magnifierMaxZoom     = 5000 // ZoomLevel.MAX_ZOOM
	magnifierZoomStep    = 50   // ZoomLevel.STEP_FACTOR
	magnifierPanStep     = 10   // configSpec's magnifier.panStep
	// overviewDuration is how long the screen overview shows (SpotlightManager):
	// 40 animation steps of 12 ms out, the 2 second mouse idle check, and 40
	// back.
	overviewDuration = 2*40*12*time.Millisecond + 2*time.Second
)

// magnifierState is the running magnifier (a FullScreenMagnifier).
type magnifierState struct {
	running bool // _isActive
	// curtainStopped is _screenCurtainIsActive: the screen curtain stopped
	// it, and starts it again when it goes off.
	curtainStopped bool
	// x, y are the magnified view's centre (currentCoordinates), in screen
	// pixels; placed is false until it was placed on what it tracks.
	x, y   int
	placed bool
	// manual is _isManualPanning: a pan moved the view off what it tracks.
	manual bool
	// tracked is the system focus position it tracked last, trackedSet
	// whether there is one.
	tracked    [2]int
	trackedSet bool
	// overviewEnd is when the screen overview (NVDA+Shift+L) ends, saying
	// "Back to normal view", while overviewOn.
	overviewEnd time.Time
	overviewOn  bool
}

// brailleConfig is NVDA's [braille] configuration section, as far as the
// simulation keeps it; its zero value is NVDA's defaults.
type brailleConfig struct {
	speechOutput bool // mode: speechOutput, not followCursors
	tether       brailleTether
	scrollRate   float64 // autoScrollRate; 0 is the default, 10
	// autoReview is where automatic tethering points: the review cursor
	// after it or the navigator object moved (handleReviewMove), focus after
	// focus or the caret moved (handleGainFocus, handleCaretMove).
	autoReview bool
}

// autoScrollRate is c's braille.autoScrollRate.
func (c brailleConfig) autoScrollRate() float64 {
	if c.scrollRate == 0 {
		return brailleDefaultScrollRate
	}
	return c.scrollRate
}

// brailleTether is braille.tetherTo (TetherTo), in NVDA's order.
type brailleTether int

const (
	tetherAuto brailleTether = iota
	tetherFocus
	tetherReview
	tetherCount
)

// follows is what NVDA's braille display follows tethered t
// (BrailleHandler.handleGainFocus, handleCaretMove, handleReviewMove).
func (t brailleTether) follows() string {
	return [...]string{"focus, the browse mode caret and, as it moves, the review cursor", "focus and the browse mode caret, not the review cursor", "the review cursor alone, not focus or the browse mode caret"}[t]
}

// label is t's display string.
func (t brailleTether) label() string {
	return [...]string{"automatically", "to focus", "to review"}[t]
}

const (
	brailleDefaultScrollRate = 10.0 // configSpec's braille.autoScrollRate
	brailleMinScrollRate     = 1.0
	brailleMaxScrollRate     = 20.0
	brailleScrollRateStep    = 0.5
)

// brailleScrollPercent is automatic scroll rate rate as a percentage of
// its range (valueToPercentage, Python's round, to even), as NVDA+Alt+L
// says it and the Braille panel's slider shows it.
func brailleScrollPercent(rate float64) int {
	return int(math.RoundToEven((rate - brailleMinScrollRate) / (brailleMaxScrollRate - brailleMinScrollRate) * 100))
}

// brailleScrollRateOf is the automatic scroll rate at percentage pct of its
// range (percentageToValue), as the Braille panel's OK writes it.
func brailleScrollRateOf(pct int) float64 {
	pct = min(max(pct, 0), 100)
	return brailleMinScrollRate + (brailleMaxScrollRate-brailleMinScrollRate)*(float64(pct)/100)
}

// panActions are the pan keys (desktop gesture ids): the action as
// magnifierIsActiveVerify names it (MagnifierAction's display string,
// pgettext "magnifier action"), its PAN_ACTION_TO_EDGE_MESSAGES message, its
// direction, and whether it goes to the edge.
var panActions = func() map[string]panAction {
	m := map[string]panAction{}
	for g, p := range map[string]panAction{
		"nvda+alt+leftarrow":        {"pan left", "left edge", -1, 0, false},
		"nvda+alt+rightarrow":       {"pan right", "right edge", 1, 0, false},
		"nvda+alt+uparrow":          {"pan up", "top edge", 0, -1, false},
		"nvda+alt+downarrow":        {"pan down", "bottom edge", 0, 1, false},
		"nvda+shift+alt+leftarrow":  {"pan to left edge", "left edge", -1, 0, true},
		"nvda+shift+alt+rightarrow": {"pan to right edge", "right edge", 1, 0, true},
		"nvda+shift+alt+uparrow":    {"pan to top edge", "top edge", 0, -1, true},
		"nvda+shift+alt+downarrow":  {"pan to bottom edge", "bottom edge", 0, 1, true},
	} {
		m[gestureID(parseKey(g))] = p
	}
	return m
}()

// panAction is one of panActions.
type panAction struct {
	action, edge string
	dx, dy       int
	toEdge       bool
}

// magnifierBrailleKey handles the magnifier's, braille's, touch support's
// and reload plugins' keys, and the keys of windows the simulation doesn't
// have, k being the desktop gesture; it reports what to report back, false
// for any other key.
func magnifierBrailleKey(a *announcer, st *nvdaState, k key, mode action.NVDAMode) (string, bool, error) {
	id := gestureID(k)
	is := func(g string) bool { return id == gestureID(parseKey(g)) }
	const kept = " The key didn't reach the page."
	if p, ok := panActions[id]; ok {
		if a.cdp == nil {
			return "", false, nil
		}
		if !magnifierActive(a, st, p.action) {
			return "NVDA's magnifier is off, so it couldn't pan (NVDA+Shift+W turns it on)." + kept, true, nil
		}
		moved, err := panMagnifier(a, st, p.dx, p.dy, p.toEdge, mode)
		if err != nil {
			return "", true, err
		}
		if !moved {
			messageNVDA(a, nvdalocale.T(localeOf(a), "magnifier", p.edge))
			return "NVDA's magnified view is already at the screen's " + p.edge + ", so it didn't move." + kept, true, nil
		}
		return "NVDA panned its magnified view (silently; nothing on the page changes)." + kept, true, nil
	}
	switch {
	case is("NVDA+shift+w"):
		return toggleMagnifier(a, st) + kept, true, nil
	case is("NVDA+shift+="), is("NVDA+shift+-"):
		in := is("NVDA+shift+=")
		m := &st.magnifier
		if !m.running {
			if in {
				return toggleMagnifier(a, st) + kept, true, nil
			}
			magnifierActive(a, st, "zoom out")
			return "NVDA's magnifier is off, so it couldn't zoom out (NVDA+Shift+W or NVDA+Shift+= turns it on)." + kept, true, nil
		}
		z := st.magnifierConf.zoomLevel()
		if in && z+magnifierZoomStep <= magnifierMaxZoom {
			z += magnifierZoomStep
		} else if !in && z-magnifierZoomStep >= magnifierMinZoom {
			z -= magnifierZoomStep
		}
		st.magnifierConf.zoom = z
		messageNVDA(a, zoomMessage(a, z))
		return fmt.Sprintf("NVDA's magnifier now zooms %s (magnifier.zoom %d percent, from 1.0x to 50.0x); nothing on the page changes.", zoomMessage(nil, z), z) + kept, true, nil
	case is("NVDA+shift+i"):
		if !magnifierActive(a, st, "cycle color filters") {
			return "NVDA's magnifier is off, so its color filter didn't change (NVDA+Shift+W turns it on)." + kept, true, nil
		}
		c := &st.magnifierConf
		c.filter = (c.filter + 1) % filterCount
		loc := localeOf(a)
		messageNVDA(a, nvdalocale.TNamed(loc, "magnifier", "Color filter {filter}", map[string]string{"filter": nvdalocale.T(loc, "magnifier", c.filter.label())}))
		return "NVDA's magnifier now shows the screen with its " + c.filter.label() + " color filter; nothing on the page changes." + kept, true, nil
	case is("NVDA+shift+l"):
		if !magnifierActive(a, st, "show screen overview") {
			return "NVDA's magnifier is off, so it showed no screen overview (NVDA+Shift+W turns it on)." + kept, true, nil
		}
		m := &st.magnifier
		if m.overviewOn && clock().Before(m.overviewEnd) {
			messageNVDA(a, nvdalocale.T(localeOf(a), "magnifier", "The screen overview is already active"))
			return "NVDA's magnifier is still showing the entire screen; nothing changed." + kept, true, nil
		}
		overviewEnded(a)
		m.overviewOn, m.overviewEnd = true, clock().Add(overviewDuration)
		messageNVDA(a, nvdalocale.T(localeOf(a), "magnifier", "Showing entire screen"))
		return "NVDA's magnifier zoomed out to show the entire screen for about 3 seconds, then zooms back and says \"Back to normal view\" (with what comes next); nothing on the page changes." + kept, true, nil
	case is("NVDA+control+t"):
		c := &st.brailleConf
		if c.speechOutput {
			// blockAction.when(BRAILLE_MODE_SPEECH_OUTPUT)
			messageNVDA(a, tr(a, "Action unavailable while the braille mode is set to speech output"))
			return "NVDA left braille's tether as it was: the braille mode is set to speech output (NVDA+Alt+T changes it)." + kept, true, nil
		}
		c.tether = (c.tether + 1) % tetherCount
		messageNVDA(a, nvdalocale.TF(localeOf(a), "", "Braille tethered %s", tr(a, c.tether.label())))
		if a.nvdaBrailleOut {
			return "NVDA tethered braille " + c.tether.label() + " (braille.tetherTo): its braille display now follows " + c.tether.follows() + "." + kept, true, nil
		}
		return "NVDA tethered braille " + c.tether.label() + " (braille.tetherTo); there is no braille display, so nothing else changes." + kept, true, nil
	case is("NVDA+alt+t"):
		c := &st.brailleConf
		c.speechOutput = !c.speechOutput
		label := map[bool]string{false: "follow cursors", true: "display speech output"}[c.speechOutput]
		messageNVDA(a, nvdalocale.TNamed(localeOf(a), "", "Braille mode {brailleMode}", map[string]string{"brailleMode": tr(a, label)}))
		switch {
		case a.nvdaBrailleOut && c.speechOutput:
			return "NVDA set its braille mode to " + label + " (braille.mode): its braille display now shows what NVDA speaks, already in NVDA's feed, so no \"NVDA braille\" lines are given until NVDA+Alt+T sets it back to follow cursors." + kept, true, nil
		case a.nvdaBrailleOut:
			return "NVDA set its braille mode to " + label + " (braille.mode): its braille display follows focus and the review cursor again (braille.tetherTo " + c.tether.label() + ")." + kept, true, nil
		}
		return "NVDA set its braille mode to " + label + " (braille.mode); there is no braille display, so nothing else changes." + kept, true, nil
	case is("NVDA+alt+k"):
		now := clock()
		// With a display, the call that ran once its wait ended started the
		// scrolling (autoScroll sets _autoScrollCallLater).
		running := a.nvdaBrailleOut && nvdaBrailleScrolling(st, now)
		if !running && (st.brailleScrollPending.IsZero() || !now.Before(st.brailleScrollPending)) {
			messageNVDA(a, tr(a, "Automatic scrolling enabled"))
			nvdaBrailleAutoScrollClear(st)
			st.brailleScrollPending = now
			// The call waits braille.messageTimeout, but not with messages
			// Disabled or the mode on speech output.
			set := nvdaSettingsOf(st)
			secs := preset.NVDABrailleMessageTimeoutOf(set)
			again := fmt.Sprintf(" (pressed again within its message timeout, %d seconds, it says it disabled it)", secs)
			if secs == 1 {
				again = " (pressed again within its message timeout, 1 second, it says it disabled it)"
			}
			switch {
			case preset.NVDABrailleShowMessagesOf(set) == preset.NVDABrailleMessagesDisabled && a.nvdaBrailleOut:
				// The call runs at once and, with a display, starts the
				// scrolling (autoScroll sets _autoScrollCallLater): it stays
				// active until cancelled.
				again = " (with braille messages disabled it starts at once, and pressed again it says it disabled it)"
			case preset.NVDABrailleShowMessagesOf(set) == preset.NVDABrailleMessagesDisabled:
				again = " (with braille messages disabled it starts at once, so pressed again it starts it again)"
			case a.nvdaBrailleOut && st.brailleConf.speechOutput:
				again = " (it starts at once, and pressed again it says it disabled it)"
			case a.nvdaBrailleOut:
				st.brailleScrollPending = now.Add(time.Duration(secs) * time.Second)
				again = fmt.Sprintf(" (it starts after its message timeout, %d seconds, and pressed again it says it disabled it)", secs)
				if secs == 1 {
					again = " (it starts after its message timeout, 1 second, and pressed again it says it disabled it)"
				}
			case !st.brailleConf.speechOutput:
				st.brailleScrollPending = now.Add(time.Duration(secs) * time.Second)
			}
			if a.nvdaBrailleOut && st.brailleConf.speechOutput {
				return "NVDA starts braille's automatic scrolling" + again + ": its braille display shows NVDA's speech (braille mode speech output), which isn't simulated, so nothing simulated scrolls." + kept, true, nil
			}
			if a.nvdaBrailleOut {
				return "NVDA starts braille's automatic scrolling" + again + ": once started, its braille display scrolls forward " + nvdaBrailleAutoScrollEvery(a) + ", as braille:scrollForward does (at the end of what it shows, to the next line), until the document's end, a focus change, a braille message, a routing key or NVDA+Alt+K again stops it." + kept, true, nil
			}
			return "NVDA would start braille's automatic scrolling, but there is no braille display, so nothing scrolls" + again + "." + kept, true, nil
		}
		messageNVDA(a, tr(a, "Automatic scrolling disabled"))
		nvdaBrailleAutoScrollClear(st)
		if running {
			return "NVDA stopped braille's automatic scrolling, which had started: its braille display stays where it scrolled to." + kept, true, nil
		}
		if a.nvdaBrailleOut {
			return "NVDA cancelled braille's automatic scrolling before it began; nothing changes on its braille display." + kept, true, nil
		}
		return "NVDA cancelled braille's automatic scrolling before it began; there is no braille display, so nothing changes." + kept, true, nil
	case is("NVDA+alt+l"), is("NVDA+alt+j"):
		step := brailleScrollRateStep
		if is("NVDA+alt+j") {
			step = -step
		}
		c := &st.brailleConf
		// A scroll started meanwhile fixed its interval at the rate then.
		nvdaBrailleAutoScroll(a)
		c.scrollRate = min(max(c.autoScrollRate()+step, brailleMinScrollRate), brailleMaxScrollRate)
		pct := brailleScrollPercent(c.scrollRate)
		now := clock()
		running := a.nvdaBrailleOut && nvdaBrailleScrolling(st, now)
		pending := a.nvdaBrailleOut && !st.brailleScrollPending.IsZero() && now.Before(st.brailleScrollPending)
		messageNVDA(a, nvdalocale.TNamed(localeOf(a), "", "Scroll rate {rate}", map[string]string{"rate": fmt.Sprint(pct)}))
		if a.nvdaBrailleOut {
			set := fmt.Sprintf("NVDA set braille's automatic scroll rate to %d percent (braille.autoScrollRate %g)", pct, c.scrollRate)
			switch {
			case running && !nvdaBrailleScrolling(st, now):
				// braille.handler.message: autoScroll(enable=False).
				return set + "; showing it as a braille message stopped the automatic scrolling that was running, so its display stays where it scrolled to. Started again (NVDA+Alt+K), it scrolls forward " + nvdaBrailleAutoScrollEvery(a) + "." + kept, true, nil
			case running:
				return set + fmt.Sprintf("; the automatic scrolling running keeps the interval fixed when it started (every %g seconds); started again (NVDA+Alt+K), it scrolls forward ", st.brailleScrollEvery.Seconds()) + nvdaBrailleAutoScrollEvery(a) + "." + kept, true, nil
			case pending:
				return set + ": the automatic scrolling NVDA+Alt+K is about to start scrolls its display forward " + nvdaBrailleAutoScrollEvery(a) + "." + kept, true, nil
			}
			return set + ": automatic scrolling (NVDA+Alt+K) scrolls its display forward " + nvdaBrailleAutoScrollEvery(a) + "." + kept, true, nil
		}
		return fmt.Sprintf("NVDA set braille's automatic scroll rate to %d percent (braille.autoScrollRate %g); there is no braille display, so nothing scrolls.", pct, c.scrollRate) + kept, true, nil
	case is("NVDA+control+alt+t") && nvdaTouchSupported(st):
		return toggleTouchSupport(a, st) + kept, true, nil
	case is("NVDA+control+alt+t"):
		messageNVDA(a, tr(a, "Touch interaction not supported"))
		return "NVDA found no touch screen on the simulated desktop, so touch interaction stays as it was." + kept, true, nil
	case is("NVDA+control+f3"):
		messageNVDA(a, tr(a, "Plugins reloaded"))
		return "NVDA reloaded its app modules and global plugins; the simulation has none of its own, so nothing else changes." + kept, true, nil
	case is("NVDA+control+z"):
		return "NVDA command not simulated: NVDA+Control+Z opens NVDA's Python console, a developer's window the simulation doesn't have. Nothing happened, and the key didn't reach the page.", true, nil
	case is("NVDA+alt+r"):
		return "NVDA command not simulated: NVDA+Alt+R connects to or disconnects from Remote Access (another computer running NVDA), which the simulation doesn't have. Nothing happened, and the key didn't reach the page.", true, nil
	case is("NVDA+alt+tab"):
		return "NVDA command not simulated: NVDA+Alt+Tab switches the keyboard between this computer and the one Remote Access controls, which the simulation doesn't have. Nothing happened, and the key didn't reach the page.", true, nil
	case is("NVDA+control+a"):
		return "NVDA command not simulated: NVDA+Control+A opens NVDA's Select Braille Display dialog, which the simulation doesn't have (it has no braille display). Nothing happened, and the key didn't reach the page.", true, nil
	}
	return "", false, nil
}

// zoomMessage is ZoomLevel.zoomMessage for zoom (percent), in a's locale
// (English for nil).
func zoomMessage(a *announcer, zoom int) string {
	return nvdalocale.TNamed(localeOf(a), "magnifier", "{zoomLevel}x", map[string]string{"zoomLevel": fmt.Sprintf("%.1f", float64(zoom)/100)})
}

// magnifierActive is magnifierIsActiveVerify: whether the magnifier runs,
// saying that it can't do action when it doesn't.
func magnifierActive(a *announcer, st *nvdaState, action string) bool {
	if st.magnifier.running {
		return true
	}
	loc := localeOf(a)
	messageNVDA(a, nvdalocale.TNamed(loc, "magnifier", "Cannot {action} when Magnifier is not active.", map[string]string{"action": nvdalocale.T(loc, "magnifier action", action)}))
	return false
}

// toggleMagnifier is _magnifier.commands.toggleMagnifier; it returns what
// to report back.
func toggleMagnifier(a *announcer, st *nvdaState) string {
	m := &st.magnifier
	loc := localeOf(a)
	if m.running {
		m.running = false
		st.magnifierConf.enabled = false // stop(): setEnabled
		messageNVDA(a, nvdalocale.T(loc, "magnifier", "Magnifier disabled"))
		return "NVDA turned its magnifier off (magnifier.enabled off); nothing on the page changes."
	}
	if st.curtain.running {
		// _isBlockedByScreenCurtain: MagnifierStartError; start()'s finally
		// setEnabled(isActive()).
		st.magnifierConf.enabled = false
		messageNVDA(a, nvdalocale.T(loc, "magnifier", "Cannot enable magnifier. Please disable screen curtain first."))
		return "NVDA couldn't turn its magnifier on while the screen curtain is on (NVDA+Control+Escape turns the curtain off)."
	}
	startMagnifier(st)
	st.magnifierConf.enabled = true
	messageNVDA(a, nvdalocale.T(loc, "magnifier", "Magnifier enabled"))
	return "NVDA turned its full-screen magnifier on (magnifier.enabled on), zoomed " + zoomMessage(nil, st.magnifierConf.zoomLevel()) +
		" with its " + st.magnifierConf.filter.label() + " color filter: the screen would be magnified around NVDA's focus, but nothing on the page changes. NVDA+Shift+= and NVDA+Shift+- zoom, NVDA+Alt+arrows pan, NVDA+Shift+I changes the color filter."
}

// startMagnifier is _startMagnifier: the view goes to what it tracks.
func startMagnifier(st *nvdaState) {
	st.magnifier.running = true
	st.magnifier.placed = false
}

// magnifierCurtainOn is onScreenCurtainEnabled, as the screen curtain
// turns on.
func magnifierCurtainOn(st *nvdaState) {
	m := &st.magnifier
	m.curtainStopped = m.running
	m.running = false
}

// magnifierCurtainOff is onScreenCurtainDisabled, as the screen curtain
// turns off: a magnifier it stopped starts again, magnifier.enabled with it.
func magnifierCurtainOff(st *nvdaState) {
	m := &st.magnifier
	if !m.curtainStopped {
		return
	}
	m.curtainStopped = false
	startMagnifier(st)
	st.magnifierConf.enabled = true
}

// applyResetConfig applies what core.resetConfiguration does after
// resetConfig changed st's configuration: the magnifier stops (terminate,
// not persisted), the screen curtain goes as the configuration has it
// (post_configReset), then the magnifier starts again if the configuration
// has it enabled (initialize), which the screen curtain prevents.
func applyResetConfig(a *announcer, st *nvdaState) {
	st.magnifier.running, st.magnifier.curtainStopped, st.magnifier.manual = false, false, false
	applyCurtainConfig(a, st)
	if st.magnifierConf.enabled {
		if st.curtain.running {
			st.magnifierConf.enabled = false // start()'s finally: setEnabled(False)
		} else {
			startMagnifier(st)
		}
	}
}

// overviewEnded says "Back to normal view" once the screen overview has
// ended (SpotlightManager._stopSpotlight).
func overviewEnded(a *announcer) {
	if a == nil || a.nvda == nil {
		return
	}
	m := &a.nvda.magnifier
	if m.overviewOn && !clock().Before(m.overviewEnd) {
		m.overviewOn = false
		messageNVDA(a, nvdalocale.T(localeOf(a), "magnifier", "Back to normal view"))
	}
}

// magnifierGeometryJS is the screen's size in screen pixels.
const magnifierGeometryJS = `(() => {
  const dpr = window.devicePixelRatio || 1;
  return { W: window.screen.width * dpr, H: window.screen.height * dpr };
})()`

// panMagnifier is Magnifier._pan, after the view follows what it tracks
// (_managePanning, getCurrentFocusCoordinates): it moves the view by dx, dy
// steps, or to the edge dx, dy points to, and reports whether it moved.
func panMagnifier(a *announcer, st *nvdaState, dx, dy int, toEdge bool, mode action.NVDAMode) (bool, error) {
	m := &st.magnifier
	// The system focus position: the caret's (browse mode's cursor's)
	// place, as NVDA+Numpad Delete gives it; the last one without one.
	defer a.cdp.Send("Runtime.releaseObjectGroup", map[string]any{"objectGroup": reportGroup}) //nolint:errcheck // best-effort cleanup
	id, err := caretObject(a, mode == action.NVDAModeBrowse)
	if err != nil {
		return false, err
	}
	r, err := rectOf(a, id)
	if err != nil {
		return false, err
	}
	// The screen's size comes with the rect; only without one is it asked.
	g := struct{ W, H float64 }{r.ScreenW, r.ScreenH}
	if !r.OK {
		if err := evalValue(a, magnifierGeometryJS, &g); err != nil {
			return false, err
		}
	}
	if g.W <= 0 || g.H <= 0 {
		return false, nil
	}
	p := m.tracked
	if r.OK && (int(r.X) != 0 || int(r.Y) != 0) {
		p = [2]int{int(r.X), int(r.Y)}
	}
	ratio := float64(st.magnifierConf.zoomLevel()) / 100
	visW, visH := g.W/ratio, g.H/ratio
	minX, minY := int(visW/2), int(visH/2)
	maxX, maxY := int(g.W-visW/2), int(g.H-visH/2)
	clamp := func(x, y int) (int, int) { return max(minX, min(x, maxX)), max(minY, min(y, maxY)) }
	if !m.trackedSet || p != m.tracked {
		m.tracked, m.trackedSet, m.manual = p, true, false
	}
	if !m.manual || !m.placed {
		m.x, m.y = clamp(p[0], p[1])
		m.placed = true
	}
	x, y := m.x, m.y
	step := int(visW * magnifierPanStep / 100)
	switch {
	case toEdge && dx < 0:
		x = minX
	case toEdge && dx > 0:
		x = maxX
	case toEdge && dy < 0:
		y = minY
	case toEdge && dy > 0:
		y = maxY
	case dx < 0:
		x = max(minX, x-step)
	case dx > 0:
		x = min(maxX, x+step)
	case dy < 0:
		y = max(minY, y-step)
	default:
		y = min(maxY, y+step)
	}
	m.manual = true
	moved := x != m.x || y != m.y
	m.x, m.y = clamp(x, y)
	return moved, nil
}

// nvdaBrailleAutoScrollEvery describes the automatic scroll's interval at
// braille.autoScrollRate now on a's display (_calculateAutoScrollTimeout),
// for a result: "every 4 seconds (its 40 cells at 10 cells a second)".
func nvdaBrailleAutoScrollEvery(a *announcer) string {
	return fmt.Sprintf("every %g seconds (its %d cells at %g cells a second)", nvdaBrailleAutoScrollInterval(a).Seconds(), nvdaBrailleSize(a), a.nvda.brailleConf.autoScrollRate())
}

// nvdaBrailleScrolling reports whether NVDA+Alt+K's pending call has run by
// now (its wait ended), which with a display started the automatic scrolling.
func nvdaBrailleScrolling(st *nvdaState, now time.Time) bool {
	return !st.brailleScrollPending.IsZero() && !now.Before(st.brailleScrollPending)
}
