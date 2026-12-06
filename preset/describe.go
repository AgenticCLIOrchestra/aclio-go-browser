package preset

import (
	"encoding/json"
	"fmt"
	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"slices"
	"strings"
)

// The Describe* functions are the building blocks the built-in presets use to
// render State for the agent. They are exported so custom presets can reuse
// them, alone or via Combine.

// DescribeFiles points the agent at the captured screenshot and DOM files.
func DescribeFiles(s State) string {
	return fmt.Sprintf("- Screenshot (PNG): %s\n- Full DOM (HTML): %s", s.ScreenshotPath, s.DOMPath)
}

// DescribeFocused gives the screen-reader view of the focused element.
func DescribeFocused(s State) string {
	if s.Focused == nil {
		return "No element is currently focused."
	}
	b, _ := json.Marshal(s.Focused)
	return "Current focused element: " + string(b)
}

// DescribeAnnouncement gives what the two screen readers said this turn
// (State.Announcement), VoiceOver's feed then NVDA's, each one spoken item per
// line, in order, an item a reader cut itself off from marked "(cut off)".
// NVDA's part is one line when it said the same, and the
// whole is one line when neither said anything. While NVDA's mode
// (State.NVDAMode) isn't Focus, VoiceOver is off: it says so first, then
// what VoiceOver said before it was turned off, if anything, then NVDA's
// feed in full.
func DescribeAnnouncement(s State) string {
	if note := speechModeNote(s.NVDASpeechMode); note != "" {
		return note + "\n" + describeAnnouncement(s)
	}
	return describeAnnouncement(s)
}

// speechModeNote reminds the agent how NVDA speaks when it isn't talking
// normally, as the user who set it would know; "" for talk.
func speechModeNote(m NVDASpeechMode) string {
	switch m {
	case NVDASpeechOff:
		return `NVDA's speech mode is "off" (NVDA+S changes it): NVDA says nothing.`
	case NVDASpeechBeeps:
		return `NVDA's speech mode is "beeps" (NVDA+S changes it): NVDA beeps instead of speaking, shown as "(beep)".`
	case NVDASpeechOnDemand:
		return `NVDA's speech mode is "on-demand" (NVDA+S changes it): NVDA speaks only when you ask it to report something (say all, the review cursor's current line, word or character, input help).`
	}
	return ""
}

func describeAnnouncement(s State) string {
	vo, nvda := voiceOverLines(s.Announcement), nvdaLines(s.Announcement)
	if s.NVDAMode != "" && s.NVDAMode != action.NVDAModeFocus {
		out := fmt.Sprintf("VoiceOver is off because NVDA's mode is set to %q, not %q. Set it back to %q with %s to hear VoiceOver again.",
			s.NVDAMode, action.NVDAModeFocus, action.NVDAModeFocus, action.TypeNVDAChangeMode)
		if len(vo) > 0 {
			out += "\nBefore it was turned off, " + describeSaid("VoiceOver", vo)
		}
		return out + "\n" + describeSaid("NVDA", nvda)
	}
	if len(vo) == 0 && len(nvda) == 0 {
		return "VoiceOver and NVDA said nothing this turn."
	}
	return describeSaid("VoiceOver", vo) + "\n" + describeNVDA(vo, nvda)
}

func describeNVDA(vo, nvda []string) string {
	if slices.Equal(vo, nvda) {
		return "NVDA said the same."
	}
	return describeSaid("NVDA", nvda)
}

// nvdaLines is NVDA's feed as the agent reads it: an item NVDA cut itself
// off from marked "(cut off)".
func nvdaLines(as []Announcement) []string {
	lines := []string{}
	for _, a := range as {
		switch {
		case !a.NVDA:
		case a.NVDACutOff:
			lines = append(lines, a.Text+" (cut off)")
		default:
			lines = append(lines, a.Text)
		}
	}
	return lines
}

// voiceOverLines is VoiceOver's feed as the agent reads it: an item
// VoiceOver cut itself off from marked "(cut off)".
func voiceOverLines(as []Announcement) []string {
	lines := []string{}
	for _, a := range as {
		switch {
		case !a.VoiceOver:
		case a.VoiceOverCutOff:
			lines = append(lines, a.Text+" (cut off)")
		default:
			lines = append(lines, a.Text)
		}
	}
	return lines
}

func describeSaid(reader string, said []string) string {
	if len(said) == 0 {
		return reader + " said nothing this turn."
	}
	return reader + " said, in order:\n- " + strings.Join(said, "\n- ")
}

// DescribeTabs lists the open tabs as compact JSON, one object per tab.
func DescribeTabs(s State) string {
	tabs := s.Tabs
	if tabs == nil {
		tabs = []Tab{}
	}
	b, _ := json.Marshal(tabs)
	return "Open tabs (you act on the one with \"active\":true; tabSwitch/tabClose take a 1-based index):\n" + string(b)
}

// Combine returns a Describe that runs each of fns and joins their output with
// a blank line.
func Combine(fns ...func(State) string) func(State) string {
	return func(s State) string {
		parts := make([]string, len(fns))
		for i, f := range fns {
			parts[i] = f(s)
		}
		return strings.Join(parts, "\n\n")
	}
}
