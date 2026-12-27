package preset

import (
	"encoding/json"
	"fmt"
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
// What VoiceOver showed on its braille display (Preset.VoiceOverBraille) is
// one "VoiceOver braille: …" line each (its dots 7-8 row lined up under it),
// after VoiceOver's feed; what NVDA showed on its (Preset.NVDABraille) one
// "NVDA braille: …" line each, after NVDA's feed.
// NVDA's part is one line when it said the same, and the
// whole is one line when neither said anything. NVDA's mode
// (State.NVDAMode) doesn't change it: VoiceOver, a separate program, speaks
// in every one of NVDA's modes. When NVDA has exited (State.NVDAExited), a
// line says so first, in place of the speech mode's reminder.
func DescribeAnnouncement(s State) string {
	if s.NVDAExited {
		return nvdaExitedNote + "\n" + describeAnnouncement(s)
	}
	if note := speechModeNote(s.NVDASpeechMode); note != "" {
		return note + "\n" + describeAnnouncement(s)
	}
	return describeAnnouncement(s)
}

// nvdaExitedNote reminds the agent that NVDA isn't running, as its user, who
// exited it, would know.
const nvdaExitedNote = `NVDA isn't running (it exited): it says nothing and every key reaches the page as pressed; VoiceOver goes on. An nvdaChangeMode action, where you have it, starts NVDA again; no key does.`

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
	braille, nvdaBraille := brailleLines(s.Announcement), nvdaBrailleLines(s.Announcement)
	if len(vo) == 0 && len(nvda) == 0 && braille == "" && nvdaBraille == "" {
		return "VoiceOver and NVDA said nothing this turn."
	}
	return describeSaid("VoiceOver", vo) + braille + "\n" + describeNVDA(vo, nvda) + nvdaBraille
}

// nvdaBrailleLines is what NVDA showed on its braille display
// (Preset.NVDABraille), one "NVDA braille: …" line each, each after a
// newline, in order, the row of its cursor's or selection's dots under its
// cells (NVDABrailleField) on a line of its own, lined up under them; ""
// when it showed nothing (always, with the display off).
func nvdaBrailleLines(as []Announcement) string {
	const prefix = "NVDA braille: "
	var b strings.Builder
	for _, a := range as {
		if a.NVDABraille {
			b.WriteString("\n" + prefix + strings.ReplaceAll(a.Text, "\n", "\n"+strings.Repeat(" ", len(prefix))))
		}
	}
	return b.String()
}

// brailleLines is what VoiceOver showed on its braille display
// (Preset.VoiceOverBraille), one "VoiceOver braille: …" line each, each
// after a newline, in order, the row of raised dots 7 and 8 under its cells
// (VoiceOverBrailleShow) on a line of its own, lined up under them; "" when
// it showed nothing (always, with the display off).
func brailleLines(as []Announcement) string {
	const prefix = "VoiceOver braille: "
	var b strings.Builder
	for _, a := range as {
		if a.Braille {
			b.WriteString("\n" + prefix + strings.ReplaceAll(a.Text, "\n", "\n"+strings.Repeat(" ", len(prefix))))
		}
	}
	return b.String()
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
