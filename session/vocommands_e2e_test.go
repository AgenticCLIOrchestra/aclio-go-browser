package session

import (
	"slices"
	"strings"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// A preset's VoiceOver User command set: a Quick Nav letter added and one
// reassigned, a Shift-arrow added to arrow-key Quick Nav, a VO key, and an
// Option-key command that runs only while VO+Shift+K has turned them on;
// keyboard help describes them. None of it reaches the page or NVDA.
func TestE2EVoiceOverUserCommands(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/blank")
	do(t, b, js(voicePage))
	SetVoiceOverCommands(b, []preset.VoiceOverCommandAssignment{
		{Command: "Find the next heading", Input: preset.VoiceOverInputQuickNav, Key: "y"},
		{Command: "Find the next link", Input: preset.VoiceOverInputQuickNav, Key: "b"},
		{Command: "Find the previous heading", Input: preset.VoiceOverInputQuickNav, Key: "Shift+ArrowUp"},
		{Command: "Find the next button", Input: preset.VoiceOverInputKey, Key: "VO+Shift+Y"},
		{Command: "Find the next heading", Input: preset.VoiceOverInputOptionKey, Key: "Option+J"},
	})
	TakeAnnouncements(b)
	voSteps(t, b, []voKeyStep{
		{"VO+Q", []string{"Single-Key Quick Nav on"}},
		{"y", []string{"Top", "heading level 1", onPage("heading level 1")}},
		// b is the next link now; Shift+B stays the previous button.
		{"b", []string{"Go there", "link", onPage("link"), linkHint}},
		{"Shift+B", []string{"Save", "button", onPage("button"), buttonHint}},
		{"VO+Shift+Y", []string{"Cancel", "button", onPage("button"), buttonHint}},
		{"VO+Q", []string{"Single-Key Quick Nav off"}},
		{"VO+Shift+Q", []string{"Quick Nav on"}},
		{"Shift+ArrowUp", []string{"Mid", "heading level 2", onPage("heading level 2")}},
		{"VO+Shift+Q", []string{"Quick Nav off"}},
	})
	if got := takePageKeys(t, b); len(got) != 0 {
		t.Errorf("the page got %q, want nothing", got)
	}
	_, _, res := browseStep(t, b, press("VO+Shift+Y"))
	if len(res) != 1 || !strings.Contains(res[0], `VO key for "Find the next button" in VoiceOver's User command set`) {
		t.Errorf("VO+Shift+Y: results %q", res)
	}

	// Option+J: the page's until VO+Shift+K, then VoiceOver's on the right Option key
	// (RightOption+J, "Which option key" right by default).
	if _, vo, _ := browseStep(t, b, press("Option+J")); len(vo) != 0 || len(takePageKeys(t, b)) == 0 {
		t.Errorf("Option+J with Option-key commands off: VoiceOver %q, or the page didn't get it", vo)
	}
	voSteps(t, b, []voKeyStep{
		{"VO+Shift+K", []string{"Option key commands on"}},
		{"RightOption+J", []string{"End", "heading level 2", onPage("heading level 2")}},
	})
	nvda, vo, res := browseStep(t, b, press("RightOption+Shift+J"))
	if len(vo) != 0 || len(res) > 0 && strings.Contains(res[0], "User command set") {
		t.Errorf("RightOption+Shift+J, unassigned: NVDA %q, VoiceOver %q, results %q", nvda, vo, res)
	}
	takePageKeys(t, b)
	if _, _, res := browseStep(t, b, press("RightOption+J")); len(res) != 1 || !strings.Contains(res[0], `Option-key command for "Find the next heading"`) {
		t.Errorf("RightOption+J: results %q", res)
	}
	if got := takePageKeys(t, b); len(got) != 0 {
		t.Errorf("the page got %q, want nothing", got)
	}

	// Keyboard help describes the user's keys.
	voSteps(t, b, []voKeyStep{
		{"VO+K", []string{"keyboard help on"}},
		{"VO+Shift+Y", []string{"Control-Option-Shift-Y", "Find the next button"}},
		{"RightOption+J", []string{"Option-J", "Find the next heading"}},
		{"Escape", []string{"keyboard help off"}},
		{"VO+Shift+K", []string{"Option key commands off"}},
	})
	if _, vo, _ := browseStep(t, b, press("Option+J")); len(vo) != 0 || len(takePageKeys(t, b)) == 0 {
		t.Errorf("Option+J with Option-key commands off again: VoiceOver %q, or the page didn't get it", vo)
	}

	// In NVDA's browse mode an assigned Option key is still VoiceOver's:
	// Alt+J (RightOption+J, "Which option key" right by default) is not one
	// of NVDA's browse mode keys, so it reaches neither.
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse))
	browseStep(t, b, press("VO+Shift+K"))
	if _, _, res := browseStep(t, b, press("RightOption+J")); len(res) != 1 || !strings.Contains(res[0], `Option-key command for "Find the next heading"`) {
		t.Errorf("RightOption+J in browse mode: results %q", res)
	}
	if got := takePageKeys(t, b); len(got) != 0 {
		t.Errorf("RightOption+J in browse mode: the page got %q, want nothing", got)
	}
	browseStep(t, b, press("VO+Shift+K"))
	takePageKeys(t, b)

	// A modified trackpad gesture with no command: nothing.
	browseStep(t, b, action.Action{Type: action.TypeVOGesture, Data: action.VOGesture{Gesture: action.VOGestureVORotateClockwise}})
	_, vo, res = browseStep(t, b, action.Action{Type: action.TypeVOGesture, Data: action.VOGesture{Gesture: action.VOGestureFlickRight, Modifier: action.VOGestureModifierShift}})
	if len(vo) != 0 || len(res) != 1 || !strings.Contains(res[0], "no command for this gesture with Shift") {
		t.Errorf("Shift+flickRight: VoiceOver %q, results %q", vo, res)
	}
	if len(takePageKeys(t, b)) != 0 {
		t.Error("the page got keys from the gestures")
	}

	// A command named by its earlier description ("Open the rotor", now
	// Apple's "Open the VoiceOver rotor") still runs, and a command Apple's
	// tables list that the simulation already did can be assigned.
	SetVoiceOverCommands(b, []preset.VoiceOverCommandAssignment{
		{Command: "Open the rotor", Input: preset.VoiceOverInputKey, Key: "VO+Shift+Y"},
		{Command: "Resize a window", Input: preset.VoiceOverInputKey, Key: "VO+Command+Shift+Y"},
		{Command: "Read the battery status of your Mac", Input: preset.VoiceOverInputKey, Key: "VO+Command+Shift+Z"},
	})
	_, vo, res = browseStep(t, b, press("VO+Shift+Y"))
	if len(vo) == 0 || len(res) != 1 || !strings.Contains(res[0], `VO key for "Open the rotor"`) || !strings.Contains(res[0], "rotor") || !voMenuOpen(b) {
		t.Errorf("VO+Shift+Y (Open the rotor): VoiceOver %q, results %q", vo, res)
	}
	browseStep(t, b, press("Escape"))
	_, vo, res = browseStep(t, b, press("VO+Command+Shift+Y"))
	if len(vo) != 0 || len(res) != 1 || !strings.Contains(res[0], `VO key for "Resize a window"`) || !strings.Contains(res[0], "resizing Chrome's window by VoiceOver isn't simulated") {
		t.Errorf("VO+Command+Shift+Y (Resize a window): VoiceOver %q, results %q", vo, res)
	}
	_, vo, res = browseStep(t, b, press("VO+Command+Shift+Z"))
	if len(vo) != 0 || len(res) != 1 || !strings.Contains(res[0], `VO key for "Read the battery status of your Mac"`) || !strings.Contains(res[0], "battery status") {
		t.Errorf("VO+Command+Shift+Z (Read the battery status of your Mac): VoiceOver %q, results %q", vo, res)
	}
	voSteps(t, b, []voKeyStep{
		{"VO+K", []string{"keyboard help on"}},
		{"VO+Shift+Y", []string{"Control-Option-Shift-Y", "Open the rotor"}},
		{"VO+Command+Shift+Y", []string{"Control-Option-Shift-Command-Y", "Resize a window"}},
		{"Escape", []string{"keyboard help off"}},
	})
	if len(takePageKeys(t, b)) != 0 {
		t.Error("the page got the User command set's keys")
	}

	// "Toggle Web Navigation DOM or Group" has no key of its own (Apple,
	// vo2711): assigned one, it switches Navigate webpages by to grouping
	// items and back, and keyboard help describes it.
	SetVoiceOverCommands(b, []preset.VoiceOverCommandAssignment{
		{Command: preset.VoiceOverToggleWebNavigationCommand, Input: preset.VoiceOverInputKey, Key: "VO+Command+Shift+G"},
	})
	_, vo, res = browseStep(t, b, press("VO+Command+Shift+G"))
	if !slices.Equal(vo, []string{"Groups, web navigation"}) || len(res) != 1 || !strings.Contains(res[0], `VO key for "Toggle Web Navigation DOM or Group"`) || !strings.Contains(res[0], "grouping items") {
		t.Errorf("VO+Command+Shift+G (Toggle Web Navigation DOM or Group): VoiceOver %q, results %q", vo, res)
	}
	voSteps(t, b, []voKeyStep{
		{"VO+Command+Shift+G", []string{"DOM, web navigation"}},
		{"VO+K", []string{"keyboard help on"}},
		{"VO+Command+Shift+G", []string{"Control-Option-Shift-Command-G", "Toggle Web Navigation DOM or Group"}},
		{"Escape", []string{"keyboard help off"}},
	})
	if len(takePageKeys(t, b)) != 0 {
		t.Error("the page got the toggle's key")
	}

	// With "Always allow typing in text fields" off, the user's Quick Nav
	// key works in a text field too: y finds the heading after the field.
	SetVoiceOverQuickNavTyping(b, false)
	SetVoiceOverCommands(b, []preset.VoiceOverCommandAssignment{{Command: "Find the next heading", Input: preset.VoiceOverInputQuickNav, Key: "y"}})
	do(t, b, click("#f"))
	TakeAnnouncements(b)
	voSteps(t, b, []voKeyStep{
		{"VO+Q", []string{"Single-Key Quick Nav on"}},
		{"y", []string{"End", "heading level 2", onPage("heading level 2")}},
		{"VO+Q", []string{"Single-Key Quick Nav off"}},
	})
	if got := takePageKeys(t, b); len(got) != 0 {
		t.Errorf("y in the text field, typing not always allowed: the page got %q, want nothing", got)
	}
	SetVoiceOverQuickNavTyping(b, true)
	do(t, b, js(`document.activeElement.blur()`))
	TakeAnnouncements(b)
}
