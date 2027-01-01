package session

import (
	"fmt"
	"slices"
	"time"

	"github.com/agenticcliorchestra/aclio-go-browser/nvdalocale"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// NVDA's global information commands (globalCommands), in any mode NVDA
// takes keys in, spoken on demand too:
//
//   - NVDA+End (reportStatusLine): Chrome's window has no status bar object
//     (api.getStatusBar finds none at the window's bottom left), so NVDA
//     says "No status line found", however often it is pressed.
//   - NVDA+F12 (dateTime): the time ("3:04 PM", no seconds, as Windows'
//     clock shows by default); pressed twice, the date ("Wednesday,
//     December 2, 2026"), in US English formats.
//   - Shift+Numpad2 (reportFocusObjectAccelerator): the focused element's
//     keyboard shortcut (aria-keyshortcuts, as NVDA speaks it on focus), or
//     "No shortcut key".
//   - NVDA+Numpad Delete (reportCaretLocation): the location of the text
//     at the caret: in browse mode, the top left of the element the cursor
//     is in (a virtual buffer's point is its field's object's location),
//     otherwise of the focused element, in screen pixels ("Positioned at
//     120, 340"); NVDA+Shift+Numpad Delete (reportReviewCursorLocation)
//     the same at the review cursor, or, reviewing an object, its edges as
//     parts of the screen ("Object edges positioned 2.0 percent from left
//     edge of screen, …"). With no location, "No location information".
//     Pressed again (getLastScriptRepeatCount() > 0, so a third press too),
//     NVDA+Numpad Delete says the focus object's locationText
//     (reportFocusObjectLocation), NVDA+Shift+Numpad Delete the navigator
//     object's (reportCurrentNavigatorObjectLocation): its edges as parts
//     of the screen. The focus object is the focused element, or with
//     nothing focused the document, whose location in Chromium is its web
//     area's: the viewport.
//   - NVDA+Shift+B (say_battery_status): the machine is a desktop, whose
//     power status has BatteryFlag's NO_SYSTEM_BATTERY set, so NVDA says
//     "No system battery" (winAPI._powerTracking).
//   - NVDA+Control+F1 (reportAppModuleInfo): NVDA has no app module for
//     Chrome, so only " chrome.exe is currently running." (its leading
//     space NVDA's); in NVDA's own browseable message window, whose process
//     is NVDA's, " nvda module is loaded.  nvda.exe is currently running."
//
// And, not spoken on demand (their scripts aren't speakOnDemand):
//
//   - NVDA+Shift+D (cycleAudioDuckingMode): an installed NVDA supports
//     audio ducking, so the mode moves on from NVDA's default (No ducking)
//     and its name is said.
//   - NVDA+Alt+S (cycleSoundSplit): the sound split state moves on through
//     includedSoundSplitModes (the Audio panel's check list; by default:
//     disabled, NVDA on the left and applications on the right, NVDA on the
//     left and applications in both channels) and its name is said; every
//     audio session is stereo, so no warning follows.
//
// NVDA+B (speakForeground), say all over the foreground window's objects,
// is in foreground.go. NVDA+Control+Escape (toggleScreenCurtain) is in
// screencurtain.go.

// clock is the time NVDA+F12 reports (time.Now; tests replace it).
var clock = time.Now

// sayDateTime says the time, or the date when pressed again (repeats > 0).
func sayDateTime(a *announcer, repeats int) {
	if repeats == 0 {
		messageNVDA(a, clock().Format("3:04 PM"))
		return
	}
	messageNVDA(a, clock().Format("Monday, January 2, 2006"))
}

// sayShortcutKey says the focused element's keyboard shortcut as NVDA
// speaks it (shortcutKeys.speakKeyboardShortcuts,
// preset.NVDAKeyboardShortcuts), or "No shortcut key".
func sayShortcutKey(a *announcer) {
	if fe := a.last; fe != nil && !fe.Ignored && fe.KeyShortcuts != nil && *fe.KeyShortcuts != "" {
		sayNVDA(a, preset.NVDAKeyboardShortcuts(localeOf(a), settingsOf(a), *fe.KeyShortcuts))
		return
	}
	messageNVDA(a, tr(a, "No shortcut key"))
}

// screenRect is an element's box in screen pixels, and the screen's size,
// as Chromium gives NVDA locations: the page's CSS pixels offset by the
// window's place and its frame, times the device pixel ratio.
type screenRect struct {
	X, Y, W, H, ScreenW, ScreenH float64
	OK                           bool
}

// screenRectJS is the element this is (or a text node's parent) in screen
// pixels (screenRect).
const screenRectJS = `function () {
  const el = this.nodeType === 1 ? this : this.parentElement;
  if (!el) return { OK: false };
  const r = el.getBoundingClientRect();
  if (!r.width && !r.height) return { OK: false };
  const dpr = window.devicePixelRatio || 1;
  const frameX = Math.max(0, (window.outerWidth - window.innerWidth) / 2);
  const frameY = Math.max(0, window.outerHeight - window.innerHeight - frameX);
  return {
    X: (window.screenX + frameX + r.left) * dpr, Y: (window.screenY + frameY + r.top) * dpr,
    W: r.width * dpr, H: r.height * dpr,
    ScreenW: window.screen.width * dpr, ScreenH: window.screen.height * dpr, OK: true,
  };
}`

// objectRectJS is the object this is in screen pixels (screenRect), as an
// object's location (NVDAObject.location) has it: a document, or its body or
// root element (what document.activeElement gives with nothing focused), is
// its web area, whose bounds in Chromium are the window's inner area (the
// viewport, a frame's document its frame's view); anything else as
// screenRectJS.
const objectRectJS = `function () {
  const doc = this.nodeType === 9 ? this : this.ownerDocument;
  if (doc && (this === doc || this === doc.body || this === doc.documentElement)) {
    const w = doc.defaultView || window;
    if (!w.innerWidth && !w.innerHeight) return { OK: false };
    // A frame's window has the top window's place and outer size but its
    // own inner size: the place is the top window's, plus the content-box offsets of the
    // frame elements up to it.
    let top = w, offX = 0, offY = 0;
    try {
      while (top.frameElement) {
        const r = top.frameElement.getBoundingClientRect();
        const cs = top.parent.getComputedStyle(top.frameElement);
        offX += r.left + top.frameElement.clientLeft + (parseFloat(cs.paddingLeft) || 0);
        offY += r.top + top.frameElement.clientTop + (parseFloat(cs.paddingTop) || 0);
        top = top.parent;
      }
    } catch (e) {}
    const dpr = w.devicePixelRatio || 1;
    const frameX = Math.max(0, (top.outerWidth - top.innerWidth) / 2);
    const frameY = Math.max(0, top.outerHeight - top.innerHeight - frameX);
    return {
      X: (top.screenX + frameX + offX) * dpr, Y: (top.screenY + frameY + offY) * dpr,
      W: w.innerWidth * dpr, H: w.innerHeight * dpr,
      ScreenW: w.screen.width * dpr, ScreenH: w.screen.height * dpr, OK: true,
    };
  }
  return (` + screenRectJS + `).call(this);
}`

// rectOf is the screen box of the element with object id.
func rectOf(a *announcer, id string) (screenRect, error) {
	var r screenRect
	err := callOn(a, id, screenRectJS, &r)
	return r, err
}

// positionedAt is NVDA's text location message for r ("Positioned at
// {x}, {y}"), in loc.
func positionedAt(loc *nvdalocale.Locale, r screenRect) string {
	return nvdalocale.TNamed(loc, "", "Positioned at {x}, {y}", map[string]string{
		"x": fmt.Sprint(int(r.X)), "y": fmt.Sprint(int(r.Y))})
}

// objectEdges is NVDA's object location message for r (the object's edges
// as parts of the screen), in loc.
func objectEdges(loc *nvdalocale.Locale, r screenRect) string {
	pct := func(v, of float64) string { return fmt.Sprintf("%.1f", v/of*100) }
	return nvdalocale.TNamed(loc, "",
		"Object edges positioned {left:.1f} percent from left edge of screen, {top:.1f} percent from top edge of screen, width is {width:.1f} percent of screen, height is {height:.1f} percent of screen",
		map[string]string{ // the .1f spec applied here
			"left": pct(r.X, r.ScreenW), "top": pct(r.Y, r.ScreenH),
			"width": pct(r.W, r.ScreenW), "height": pct(r.H, r.ScreenH),
		})
}

// sayCaretLocation says where the text at the caret is (NVDA+Numpad
// Delete).
func sayCaretLocation(a *announcer, browse bool) error {
	defer a.cdp.Send("Runtime.releaseObjectGroup", map[string]any{"objectGroup": reportGroup}) //nolint:errcheck // best-effort cleanup
	id, err := caretObject(a, browse)
	if err != nil {
		return err
	}
	r, err := rectOf(a, id)
	if err != nil {
		return err
	}
	if !r.OK {
		messageNVDA(a, tr(a, "No location information"))
		return nil
	}
	sayNVDA(a, positionedAt(localeOf(a), r))
	return nil
}

// sayReviewLocation says where the review cursor's text is (NVDA+Shift+
// Numpad Delete), or, reviewing an object, the object's edges.
func sayReviewLocation(a *announcer, st *nvdaState) error {
	defer a.cdp.Send("Runtime.releaseObjectGroup", map[string]any{"objectGroup": reportGroup}) //nolint:errcheck // best-effort cleanup
	full, err := vbufFor(a)
	if err != nil {
		return err
	}
	n := reviewNodeAt(a, st, full)
	for n >= 0 && full.nodes[n].ax.BackendNodeID == 0 {
		n = full.nodes[n].parent
	}
	if n < 0 {
		messageNVDA(a, tr(a, "No location information"))
		return nil
	}
	id, err := resolveBackend(a.cdp, full.nodes[n].ax.BackendNodeID, reportGroup)
	if err != nil {
		return err
	}
	r, err := rectOf(a, id)
	if err != nil {
		return err
	}
	switch {
	case !r.OK:
		messageNVDA(a, tr(a, "No location information"))
	case reviewModeOf(st) == reviewObject:
		sayNVDA(a, objectEdges(localeOf(a), r))
	default:
		sayNVDA(a, positionedAt(localeOf(a), r))
	}
	return nil
}

// audioState is the audio configuration the simulation keeps of NVDA's: its
// audio ducking mode (config's audioDuckingMode, an
// audioDucking.AudioDuckingMode) and sound split state (soundSplitState, an
// audio.SoundSplitState), both 0 (No ducking, Sound split disabled) by
// default, and the sound split states NVDA+Alt+S cycles through
// (includedSoundSplitModes; see soundSplitModesOf).
type audioState struct {
	ducking, soundSplit int
	// splitModes has a bit for each state included, by value; 0 is NVDA's
	// default, defaultSoundSplitModes (the Audio panel never saves none).
	splitModes int
}

// duckingModes are AudioDuckingMode's display strings, by value.
var duckingModes = []string{"No ducking", "Duck when outputting speech and sounds", "Always duck"}

// soundSplitStates are SoundSplitState's display strings, by value, each
// with its pgettext context ("" for none).
var soundSplitStates = [][2]string{
	{"SoundSplit", "Sound split disabled"},
	{"SoundSplit", "NVDA in both channels and applications in both channels"},
	{"", "NVDA on the left and applications on the right"},
	{"", "NVDA on the left and applications in both channels"},
	{"", "NVDA on the right and applications on the left"},
	{"", "NVDA on the right and applications in both channels"},
	{"", "NVDA in both channels and applications on the left"},
	{"", "NVDA in both channels and applications on the right"},
}

// defaultSoundSplitModes are the states NVDA's configuration includes by
// default (includedSoundSplitModes = int_list(default=list(0, 2, 3))), a bit
// for each.
const defaultSoundSplitModes = 1<<0 | 1<<2 | 1<<3

// soundSplitModesOf are the states au includes, a bit for each.
func soundSplitModesOf(au audioState) int {
	if au.splitModes == 0 {
		return defaultSoundSplitModes
	}
	return au.splitModes
}

// setSoundSplitModes sets the states au includes to modes, a bit for each,
// NVDA's default kept as 0.
func setSoundSplitModes(au *audioState, modes int) {
	if modes == defaultSoundSplitModes {
		modes = 0
	}
	au.splitModes = modes
}

// includedSoundSplitModes are the states st's NVDA+Alt+S cycles through, in
// order.
func includedSoundSplitModes(st *nvdaState) []int {
	var out []int
	modes := soundSplitModesOf(st.audio)
	for i := range soundSplitStates {
		if modes&(1<<i) != 0 {
			out = append(out, i)
		}
	}
	return out
}

// cycleDucking moves st's audio ducking mode on to the next
// (script_cycleAudioDuckingMode) and returns its name, in loc.
func cycleDucking(loc *nvdalocale.Locale, st *nvdaState) string {
	st.audio.ducking = (st.audio.ducking + 1) % len(duckingModes)
	return nvdalocale.T(loc, "", duckingModes[st.audio.ducking])
}

// cycleSoundSplit moves st's sound split state on to the next of
// includedSoundSplitModes, or to their first when it isn't one of them
// (soundSplit._toggleSoundSplitState), and returns its name, in loc.
func cycleSoundSplit(loc *nvdalocale.Locale, st *nvdaState) string {
	included := includedSoundSplitModes(st)
	i := slices.Index(included, st.audio.soundSplit)
	st.audio.soundSplit = included[(i+1)%len(included)]
	s := soundSplitStates[st.audio.soundSplit]
	return nvdalocale.T(loc, s[0], s[1])
}

// appModuleInfo is what NVDA+Control+F1 says, in loc: in NVDA's own window
// (inNVDA: a browseable message or one of its dialogs, in NVDA's process)
// that its nvda app module is loaded and nvda.exe running, else that
// chrome.exe, which NVDA has no app module for, is running.
func appModuleInfo(loc *nvdalocale.Locale, inNVDA bool) string {
	running := func(exe string) string { return nvdalocale.TF(loc, "", " %s is currently running.", exe) }
	if inNVDA {
		return nvdalocale.TF(loc, "", " %s module is loaded. ", "nvda") + running("nvda.exe")
	}
	return running("chrome.exe")
}
