package session

import (
	"encoding/json"
	"math"
	"strconv"
	"strings"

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
			sayNVDA(a, tr(a, onMsg))
		} else {
			sayNVDA(a, tr(a, off))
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
		sayNVDA(a, tr(a, "No progress bar updates"))
	case preset.NVDAProgressOff:
		s.ProgressBarOutput = preset.NVDAProgressSpeak
		sayNVDA(a, tr(a, "Speak progress bar updates"))
	case preset.NVDAProgressSpeak:
		s.ProgressBarOutput = preset.NVDAProgressBeep
		sayNVDA(a, tr(a, "Beep for progress bar updates"))
	default:
		s.ProgressBarOutput = preset.NVDAProgressBoth
		sayNVDA(a, tr(a, "Beep and speak progress bar updates"))
	}
	return "NVDA changed how it reports progress bar updates."
}

// valueChange handles a value entry from src's queue (its JSON, the ids of
// the elements whose range value changed): each that is a progress bar to
// NVDA, read from the accessibility tree while it is there, gets NVDA's
// progress bar update (progressUpdate), in any mode but sleep.
func valueChange(a *announcer, src queueSource, js string) {
	var v struct {
		IDs []int `json:"ids"`
	}
	if err := json.Unmarshal([]byte(js), &v); err != nil || a.nvda == nil {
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
			sayNVDA(a, progressUpdate(localeOf(a), a.nvda, fe.NodeID, value)...)
		}
	}
}

// NVDA's progress bar intervals (progressBarUpdates' beepPercentageInterval
// and speechPercentageInterval).
const (
	progressBeepInterval   = 1
	progressSpeechInterval = 10
)

// progressUpdate is what NVDA does when the value of progress bar node
// (a backendDOMNodeId) changes to value, as Chromium gives it (its
// aria-valuetext, else its value), under st's settings
// (behaviors.ProgressBar.event_valueChange): a beep, recorded as "(sound:
// progress beep 40%)", once the percentage moved by 1 since the last beep
// for it; "40 percent" once it moved by 10 since the last time it was
// spoken; per ProgressBarOutput. A value that isn't a number (a valuetext
// like "Step 2") says nothing, nor does an update while output is off.
func progressUpdate(loc *nvdalocale.Locale, st *nvdaState, node int, value string) []string {
	mode := st.settings.ProgressBarOutput
	if mode == preset.NVDAProgressOff {
		return nil
	}
	p, err := strconv.ParseFloat(strings.TrimSpace(strings.Trim(value, "%\x00")), 64)
	if err != nil || math.IsNaN(p) {
		return nil
	}
	p = math.Min(math.Max(0, p), 100)
	if st.progressBeep == nil {
		st.progressBeep, st.progressSpeech = map[int]float64{}, map[int]float64{}
	}
	var out []string
	if last, ok := st.progressBeep[node]; (mode == preset.NVDAProgressBeep || mode == preset.NVDAProgressBoth) &&
		(!ok || math.Abs(p-last) >= progressBeepInterval) {
		out = append(out, "(sound: progress beep "+strconv.Itoa(int(p))+"%)")
		st.progressBeep[node] = p
	}
	if last, ok := st.progressSpeech[node]; (mode == preset.NVDAProgressSpeak || mode == preset.NVDAProgressBoth) &&
		(!ok || math.Abs(p-last) >= progressSpeechInterval) {
		out = append(out, nvdalocale.TN(loc, "", "%d percent", "%d percent", int(p), int(p)))
		st.progressSpeech[node] = p
	}
	return out
}
