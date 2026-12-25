package session

import (
	"encoding/json"
	"math"
	"strconv"
	"strings"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/nvdalocale"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// NVDA's verbosity settings (preset.NVDASettings) that its keys toggle, and
// the progress bar updates one of them governs.

// toggleSetting toggles the setting key (NVDA+key: "5", "6", "7", "u", "m",
// or "v" in browse mode) changes, saying its new state as NVDA does
// (globalCommands' toggleReportDynamicContentChanges,
// toggleCaretMovesReviewCursor, toggleFocusMovesNavigatorObject,
// toggleProgressBarOutput and toggleMouseTracking; virtualBuffers'
// _toggleScreenLayout), and returns the result for the agent.
func toggleSetting(a *announcer, st *nvdaState, key string) string {
	s := &st.settings
	onOff := func(on bool, off, onMsg string) {
		if on {
			messageNVDA(a, tr(a, onMsg))
		} else {
			messageNVDA(a, tr(a, off))
		}
	}
	switch key {
	case "5":
		s.ReportDynamicContentChanges = !s.ReportDynamicContentChanges
		onOff(s.ReportDynamicContentChanges, "report dynamic content changes off", "report dynamic content changes on")
		return "NVDA changed whether it reports dynamic content changes (live regions)."
	case "6":
		s.FollowCaret = !s.FollowCaret
		onOff(s.FollowCaret, "caret moves review cursor off", "caret moves review cursor on")
		return "NVDA changed whether the browse mode cursor moves the review cursor."
	case "7":
		s.FollowFocus = !s.FollowFocus
		onOff(s.FollowFocus, "focus moves navigator object off", "focus moves navigator object on")
		return "NVDA changed whether focus moves the navigator object."
	case "m":
		s.MouseTracking = !s.MouseTracking
		onOff(s.MouseTracking, "Mouse tracking off", "Mouse tracking on")
		return "NVDA changed whether it speaks what is under the mouse pointer as it moves."
	case "v":
		s.UseScreenLayout = !s.UseScreenLayout
		onOff(s.UseScreenLayout, "Use screen layout off", "Use screen layout on")
		if s.UseScreenLayout {
			return "NVDA's browse mode keeps links, buttons and fields on the line with their text again."
		}
		return "NVDA's browse mode now starts a new line at each link, button, field and other inline element."
	}
	// NVDA+U: beep, then both, off, speak, and beep again.
	switch s.ProgressBarOutput {
	case preset.NVDAProgressBoth:
		s.ProgressBarOutput = preset.NVDAProgressOff
		messageNVDA(a, tr(a, "No progress bar updates"))
	case preset.NVDAProgressOff:
		s.ProgressBarOutput = preset.NVDAProgressSpeak
		messageNVDA(a, tr(a, "Speak progress bar updates"))
	case preset.NVDAProgressSpeak:
		s.ProgressBarOutput = preset.NVDAProgressBeep
		messageNVDA(a, tr(a, "Beep for progress bar updates"))
	default:
		s.ProgressBarOutput = preset.NVDAProgressBoth
		messageNVDA(a, tr(a, "Beep and speak progress bar updates"))
	}
	return "NVDA changed how it reports progress bar updates."
}

// valueChange handles a value entry from src's queue (its JSON, the ids of
// the elements whose range value changed): each that is a progress bar to
// NVDA, read from the accessibility tree while it is there, gets what
// NVDA's ProgressBar.event_valueChange does with it (progressBarChange),
// in any mode but sleep (asleep, NVDA handles no events). A hidden bar
// (STATE_SYSTEM_INVISIBLE: ignored) isn't a progress bar to
// preset.NVDAProgressValue and gets nothing. A focused bar's value change
// is said here alone: NVDA's focus speech leaves a progress bar's value
// changes out (preset.AnnounceNVDA).
func valueChange(a *announcer, src queueSource, js string) {
	var v struct {
		IDs []int `json:"ids"`
	}
	if err := json.Unmarshal([]byte(js), &v); err != nil || a.nvda == nil || modeOf(a.nvda) == action.NVDAModeSleep {
		return
	}
	for _, id := range v.IDs {
		obj := liveNodeObject(a, src, id)
		if obj == "" {
			continue
		}
		fe, err := focusedOf(a.cdp, obj)
		if err != nil || fe == nil {
			continue
		}
		if value, ok := preset.NVDAProgressValue(fe); ok {
			sayNVDA(a, progressBarChange(localeOf(a), a.nvda, value, isFocusObject(a, fe),
				func() bool { return nodeOffscreen(a, obj) },
				func() progressPlace { r, _ := rectOf(a, obj); return progressPlaceOf(r) })...)
		}
	}
}

// progressBarChange is what NVDA says when a progress bar's value changes
// to value, as Chromium gives it (its aria-valuetext, else its value),
// under st's settings (behaviors.ProgressBar.event_valueChange): with
// output on, the bar on screen and a value that is a number, the beep or
// percentage progressUpdate has for the bar's centre on screen (at) and
// nothing else. With output off, a bar Chromium has off screen (offscreen:
// offscreenJS, its STATE_SYSTEM_OFFSCREEN) or a value that isn't a number
// (a valuetext like "Step 2"), NVDA leaves the change to
// NVDAObject.event_valueChange instead, which speaks the new value only
// when the bar is the focus object (focus: the focused element, or its
// active descendant). offscreen and at are asked for only when needed.
// With one of NVDA's own windows in front (pageInBackground) the change
// gives nothing, unless ReportBackgroundProgressBars is on
// (eventHandler.shouldAcceptEvent's valueChange exception, then
// ProgressBar.event_valueChange's isInForeground check): then the bar
// beeps or speaks as in the foreground, its value never spoken as the
// focus object's, the focus being NVDA's window's.
func progressBarChange(loc *nvdalocale.Locale, st *nvdaState, value string, focus bool, offscreen func() bool, at func() progressPlace) []string {
	if pageInBackground(st) {
		if !st.settings.ReportBackgroundProgressBars {
			return nil
		}
		focus = false
	}
	p, ok := progressPercent(value)
	if st.settings.ProgressBarOutput == preset.NVDAProgressOff || offscreen() || !ok {
		if focus && value != "" {
			return []string{value}
		}
		return nil
	}
	return progressUpdate(loc, st, at(), p)
}

// nodeOffscreen reports whether the node with object id is off screen to
// Chromium (offscreenJS); false when that can't be told.
func nodeOffscreen(a *announcer, id string) bool {
	var off bool
	if callOn(a, id, offscreenJS, &off) != nil {
		return false
	}
	return off
}

// isFocusObject reports whether fe is NVDA's focus object: the focused
// element, or its active descendant when it has one.
func isFocusObject(a *announcer, fe *preset.FocusedElement) bool {
	f := a.last
	if f == nil || f.Ignored || fe.NodeID == 0 {
		return false
	}
	if ad := f.ActiveDescendant; ad != nil && !ad.Missing && !ad.Ignored && ad.NodeID != 0 {
		return ad.NodeID == fe.NodeID
	}
	return f.NodeID == fe.NodeID
}

// progressPlace is where a progress bar is on screen, as NVDA's
// progressValueCache keys it: the centre of its location in whole screen
// pixels (left + width // 2, top + height // 2).
type progressPlace struct{ x, y int }

// progressPlaceOf is the progressPlace of a bar whose box on screen is r
// (screenRect, as Chromium gives NVDA locations, in whole pixels); (0, 0)
// when it has none, as NVDA takes a location it can't get.
func progressPlaceOf(r screenRect) progressPlace {
	if !r.OK {
		return progressPlace{}
	}
	left, top, width, height := int(r.X), int(r.Y), int(r.W), int(r.H)
	return progressPlace{left + width/2, top + height/2}
}

// NVDA's progress bar intervals (progressBarUpdates' beepPercentageInterval
// and speechPercentageInterval).
const (
	progressBeepInterval   = 1
	progressSpeechInterval = 10
)

// progressPercent is the percentage NVDA's progress bar reads from value,
// as Chromium gives it (its aria-valuetext, else its value): the number,
// any "%" or NUL around it stripped, clamped to 0..100; false when it isn't
// a number (a valuetext like "Step 2").
func progressPercent(value string) (float64, bool) {
	p, err := strconv.ParseFloat(strings.TrimSpace(strings.Trim(value, "%\x00")), 64)
	if err != nil || math.IsNaN(p) {
		return 0, false
	}
	return math.Min(math.Max(0, p), 100), true
}

// progressUpdate is what NVDA does when the value of the progress bar at
// place at on screen changes to percentage p, under st's settings
// (behaviors.ProgressBar.event_valueChange): a beep, recorded as "(sound:
// progress beep 40%)", once the percentage moved by 1 since the last beep
// at that place; "40 percent" once it moved by 10 since it was last spoken
// there; per ProgressBarOutput (nothing while it is off). The last values
// are kept by place, not by element (progressValueCache's "beep,x,y" and
// "speech,x,y", shared by all bars): a bar the page re-creates in the same
// place goes on from the one before.
func progressUpdate(loc *nvdalocale.Locale, st *nvdaState, at progressPlace, p float64) []string {
	mode := st.settings.ProgressBarOutput
	if mode == preset.NVDAProgressOff {
		return nil
	}
	if st.progressBeep == nil {
		st.progressBeep, st.progressSpeech = map[progressPlace]float64{}, map[progressPlace]float64{}
	}
	var out []string
	if last, ok := st.progressBeep[at]; (mode == preset.NVDAProgressBeep || mode == preset.NVDAProgressBoth) &&
		(!ok || math.Abs(p-last) >= progressBeepInterval) {
		out = append(out, "(sound: progress beep "+strconv.Itoa(int(p))+"%)")
		st.progressBeep[at] = p
	}
	if last, ok := st.progressSpeech[at]; (mode == preset.NVDAProgressSpeak || mode == preset.NVDAProgressBoth) &&
		(!ok || math.Abs(p-last) >= progressSpeechInterval) {
		out = append(out, nvdalocale.TN(loc, "", "%d percent", "%d percent", int(p), int(p)))
		st.progressSpeech[at] = p
	}
	return out
}
