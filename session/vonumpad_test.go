package session

import (
	"slices"
	"strings"
	"testing"
)

// NumPad Commander's assignments are Apple's chart's (VONumPad.html): each
// runs a VO key the session has a command for, or says honestly why it does
// nothing more; the chart's unassigned keys have none.
func TestVONumPadCommands(t *testing.T) {
	for mod, cmds := range voNumPadCommands {
		if !slices.Contains(voNumPadMods, mod) {
			t.Errorf("modifier %q isn't one of voNumPadMods", mod)
		}
		for base, c := range cmds {
			if !slices.Contains(voNumPadKeys, base) {
				t.Errorf("%s+%s: not a keypad key", mod, base)
			}
			if c.what == "" {
				t.Errorf("%s+%s: no description", mod, base)
			}
			switch c.kind {
			case voNumPadNotSimulated:
				if c.key != "" {
					t.Errorf("%s+%s: key %q, want none", mod, base, c.key)
				}
			case voNumPadEscape:
				if c.key != "Escape" {
					t.Errorf("%s+%s: key %q, want Escape", mod, base, c.key)
				}
			default:
				k := parseKey(c.key)
				if !k.vo {
					t.Errorf("%s+%s: key %q isn't a VO key", mod, base, c.key)
				}
				doc := voCommandDoc(k)
				if dc, ok := voDoubleCommand(c.key); ok {
					doc = dc.desc
				}
				if doc == "" {
					t.Errorf("%s+%s: VO key %q has no command", mod, base, c.key)
				}
			}
		}
	}
	// Apple's chart, no modifier.
	for base, want := range map[string]string{
		"Clear": "VO+D", "NumpadEqual": "VO+M", "NumpadDivide": "VO+Fn+F2+F2", "NumpadMultiply": "VO+Shift+D",
		"Numpad7": "VO+Shift+ArrowUp", "Numpad8": "VO+ArrowUp", "Numpad9": "VO+Shift+ArrowDown", "NumpadSubtract": "VO+H",
		"Numpad4": "VO+ArrowLeft", "Numpad5": "VO+Space", "Numpad6": "VO+ArrowRight", "NumpadAdd": "VO+Shift+M",
		"Numpad1": "VO+I", "Numpad2": "VO+ArrowDown", "NumpadDecimal": "Escape",
	} {
		if got := voNumPadCommands[voNumPadPlain][base].key; got != want {
			t.Errorf("%s: key %q, want %q", base, got, want)
		}
	}
	for _, base := range []string{"Numpad3", "NumpadEnter", "Numpad0"} {
		if c, ok := voNumPadCommands[voNumPadPlain][base]; ok {
			t.Errorf("%s: %+v, want it unassigned", base, c)
		}
	}
	// Command reads text; 0 is unassigned.
	for base, want := range map[string]string{
		"Clear": "Read previous sentence", "NumpadEqual": "Read next sentence", "Numpad7": "Read previous word", "Numpad8": "Read next word",
		"Numpad4": "Read previous line", "Numpad5": "Read next line", "Numpad1": "Read previous character", "Numpad2": "Read next character",
		"NumpadDivide": "Find previous underline", "NumpadMultiply": "Find next underline", "Numpad9": "Find previous italic text",
		"NumpadSubtract": "Find next italic text", "Numpad6": "Find previous bold text", "NumpadAdd": "Find next bold text", "Numpad3": "Find",
		"NumpadEnter": "Select text in VoiceOver cursor", "NumpadDecimal": "Read text attributes",
	} {
		if got := voNumPadCommands[voNumPadCmd][base].what; got != want {
			t.Errorf("Command+%s: %q, want %q", base, got, want)
		}
	}
	if _, ok := voNumPadCommands[voNumPadCmd]["Numpad0"]; ok {
		t.Error("Command+Numpad0 is assigned, want it unassigned")
	}
	// Shift: the cursor-linking keys, as the chart words them.
	for base, want := range map[string][2]string{
		"Clear": {"VO+Shift+Fn+F5", "VoiceOver cursor to mouse"}, "NumpadEqual": {"VO+Fn+Command+F5", "Mouse to VoiceOver cursor"},
		"NumpadDivide": {"VO+Shift+Fn+F4", "VoiceOver cursor to keyboard"}, "NumpadMultiply": {"VO+Fn+Command+F4", "Keyboard to VoiceOver cursor"},
		"Numpad7": {"", "Move to parent row"}, "Numpad9": {"", "Jump to header"},
	} {
		if c := voNumPadCommands[voNumPadShift][base]; c.key != want[0] || c.what != want[1] {
			t.Errorf("Shift+%s: %+v, want %v", base, c, want)
		}
	}
	// Control: 5 alone, "click mouse".
	if c := voNumPadCommands[voNumPadControl]; len(c) != 1 || c["Numpad5"].key != "VO+Shift+Space" {
		t.Errorf("Control: %+v, want Numpad5 clicking the mouse alone", c)
	}
	// Keypad 0 held: web searching, previous / next pairs.
	for base, want := range map[string]string{
		"Clear": "VO+Command+Shift+T", "NumpadEqual": "VO+Command+T", "Numpad4": "VO+Command+Shift+H", "Numpad5": "VO+Command+H",
		"Numpad1": "VO+Command+Shift+L", "Numpad2": "VO+Command+L", "NumpadDecimal": "VO+U",
	} {
		if got := voNumPadCommands[voNumPadZero][base].key; got != want {
			t.Errorf("Numpad0+%s: key %q, want %q", base, got, want)
		}
	}

	// Keys as press actions write them.
	for in, want := range map[string][3]string{
		"Numpad8":                 {"", "Numpad8", "ok"},
		"numpad8":                 {"", "Numpad8", "ok"},
		"Clear":                   {"", "Clear", "ok"},
		"NumLock":                 {"", "Clear", "ok"},
		"Command+Numpad7":         {"Command", "Numpad7", "ok"},
		"Meta+NumpadAdd":          {"Command", "NumpadAdd", "ok"},
		"Option+Numpad7":          {"Option", "Numpad7", "ok"},
		"Alt+Numpad7":             {"Option", "Numpad7", "ok"},
		"Control+Numpad5":         {"Control", "Numpad5", "ok"},
		"Shift+NumpadDecimal":     {"Shift", "NumpadDecimal", "ok"},
		"Numpad0+Numpad4":         {"Numpad0", "Numpad4", "ok"},
		"Command+Shift+Numpad4":   {"Command+Shift", "Numpad4", "ok"},
		"VO+Numpad8":              {"", "", ""},
		"VO+Clear":                {"", "", ""},
		"NVDA+Numpad8":            {"", "", ""},
		"CapsLock+NumpadSubtract": {"", "", ""},
		"Digit8":                  {"", "", ""},
		"ArrowUp":                 {"", "", ""},
	} {
		mod, base, ok := voNumPadKeyOf(in)
		if got := [3]string{mod, base, map[bool]string{true: "ok"}[ok]}; got != want {
			t.Errorf("voNumPadKeyOf(%q) = %q, want %q", in, got, want)
		}
	}
	for _, c := range []struct{ mod, base, want string }{
		{"", "Numpad8", "Keypad 8"},
		{"", "Clear", "Clear"},
		{"Command", "Numpad7", "Command-Keypad 7"},
		{"Shift", "NumpadAdd", "Shift-Keypad Plus"},
		{"Numpad0", "Numpad4", "Keypad 0-Keypad 4"},
	} {
		if got := voNumPadName(c.mod, c.base); got != c.want {
			t.Errorf("voNumPadName(%q, %q) = %q, want %q", c.mod, c.base, got, c.want)
		}
	}

	// Off, it takes nothing; on, every keypad key, assigned or not.
	a := &announcer{vo: &voState{}}
	if _, _, _, ok := voNumPadTakes(a, "Numpad8"); ok {
		t.Error("NumPad Commander off took Numpad8")
	}
	a.vo.numPad = true
	for in, want := range map[string]string{"Numpad8": "Move up", "Numpad3": "", "Command+Shift+Numpad4": "", "Numpad0+Numpad5": "Find next heading"} {
		c, _, _, ok := voNumPadTakes(a, in)
		if !ok || c.what != want {
			t.Errorf("voNumPadTakes(%q) = %+v, %v; want %q", in, c, ok, want)
		}
	}
	for _, in := range []string{"NVDA+Numpad8", "VO+Numpad8", "Digit8", "8"} {
		if _, _, _, ok := voNumPadTakes(a, in); ok {
			t.Errorf("voNumPadTakes(%q) took it", in)
		}
	}

	// The Commands menu's list: every assignment, in the chart's order.
	cmds := voNumPadMenuCommands()
	n := 0
	for _, m := range voNumPadCommands {
		n += len(m)
	}
	if len(cmds) != n || cmds[0].key != "Clear" || cmds[0].desc != "Go to Dock" || cmds[0].category != voNumPadCategory {
		t.Errorf("voNumPadMenuCommands: %d, first %+v; want %d, Clear first", len(cmds), cmds[0], n)
	}
	if it := voCommandItem(voCommand{"Numpad0+Numpad4", voNumPadCategory, "Find previous heading"}); it.text != "Find previous heading, Keypad 0-Keypad 4" {
		t.Errorf("the menu item: %q", it.text)
	}
	if !strings.HasPrefix(voNumPadUnassigned("Numpad3"), "NumPad Commander, Numpad3: ") {
		t.Errorf("unassigned: %q", voNumPadUnassigned("Numpad3"))
	}
}
