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
			case voNumPadNotSimulated, voNumPadChar:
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
	// 1 / 2 read the previous / next character: no VO key does, so they are
	// NumPad Commander's own, simulated (voNumPadReadChar).
	for _, base := range []string{"Numpad1", "Numpad2"} {
		if c := voNumPadCommands[voNumPadCmd][base]; c.kind != voNumPadChar || c.key != "" {
			t.Errorf("Command+%s: %+v, want the character command with no VO key", base, c)
		}
	}
	if _, ok := voNumPadCommands[voNumPadCmd]["Numpad0"]; ok {
		t.Error("Command+Numpad0 is assigned, want it unassigned")
	}
	// Shift: the cursor-linking keys, as the chart words them.
	for base, want := range map[string][2]string{
		"Clear": {"VO+Shift+Fn+F5", "VoiceOver cursor to mouse"}, "NumpadEqual": {"VO+Fn+Command+F5", "Mouse to VoiceOver cursor"},
		"NumpadDivide": {"VO+Shift+Fn+F4", "VoiceOver cursor to keyboard"}, "NumpadMultiply": {"VO+Fn+Command+F4", "Keyboard to VoiceOver cursor"},
		"Numpad7": {"VO+Command+Backslash", "Move to parent row"}, "Numpad9": {"", "Jump to header"},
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

// Braille Keyboard Input's dots are the Perkins layout on the home row
// (AppleVis: F D S J K L A ; are dots 1-8), its characters uncontracted
// English braille (UEB grade 1), and its chords are written as the session
// writes two arrows together; every command chord is Apple's (103560).
func TestVOBrailleDots(t *testing.T) {
	for key, dot := range map[string]int{"f": 1, "d": 2, "s": 3, "j": 4, "k": 5, "l": 6, "a": 7, ";": 8} {
		if voBrailleDotKeys[key] != dot || voBrailleKeyOf[dot] != key {
			t.Errorf("%s: dot %d (key of the dot %q), want dot %d", key, voBrailleDotKeys[key], voBrailleKeyOf[dot], dot)
		}
	}
	if len(voBrailleDotKeys) != 8 {
		t.Errorf("%d dot keys, want 8", len(voBrailleDotKeys))
	}
	// The table: a = 1, b = 12, c = 14, d = 145, e = 15 … z = 1356, each
	// letter once; the punctuation; no cell is an indicator too.
	letters := map[string]rune{
		"1": 'a', "12": 'b', "14": 'c', "145": 'd', "15": 'e', "124": 'f', "1245": 'g', "125": 'h', "24": 'i', "245": 'j',
		"13": 'k', "123": 'l', "134": 'm', "1345": 'n', "135": 'o', "1234": 'p', "12345": 'q', "1235": 'r', "234": 's',
		"2345": 't', "136": 'u', "1236": 'v', "2456": 'w', "1346": 'x', "13456": 'y', "1356": 'z',
	}
	for cell, r := range letters {
		if got := voBrailleCells[cell]; got != r {
			t.Errorf("cell %s: %q, want %q", cell, got, r)
		}
	}
	seen := map[rune]string{}
	for cell, r := range voBrailleCells {
		if other, ok := seen[r]; ok {
			t.Errorf("%q is cells %s and %s", r, other, cell)
		}
		seen[r] = cell
		if cell == voBrailleCapital || cell == voBrailleNumeric {
			t.Errorf("cell %s is a character and an indicator", cell)
		}
		for _, d := range cell {
			if d < '1' || d > '6' {
				t.Errorf("cell %s isn't six-dot braille", cell)
			}
		}
	}
	for cell, r := range map[string]rune{"2": ',', "256": '.', "236": '?', "235": '!', "3": '\'', "36": '-'} {
		if voBrailleCells[cell] != r {
			t.Errorf("cell %s: %q, want %q", cell, voBrailleCells[cell], r)
		}
	}
	// Every command is Apple's: the chords once each, with Space but for
	// dot 7 and dot 8 alone, the VO keys commands the session has.
	chords := map[voBrailleChord]bool{}
	for _, row := range voBrailleCommands {
		c := voBrailleChordFor(row.dots, row.space)
		if chords[c] {
			t.Errorf("%s: listed twice", voBrailleName(c))
		}
		chords[c] = true
		if !row.space && row.dots != "7" && row.dots != "8" {
			t.Errorf("%s: a command without Space", voBrailleName(c))
		}
		if row.cmd.what == "" {
			t.Errorf("%s: no description", voBrailleName(c))
		}
		switch row.cmd.kind {
		case voBrailleKey:
			k := parseKey(row.cmd.key)
			if !k.vo || voCommandDoc(k) == "" {
				t.Errorf("%s: %q isn't a VO key with a command", voBrailleName(c), row.cmd.key)
			}
		case voBraillePage:
			if !slices.Contains([]string{"Tab", "Backspace", "Enter"}, row.cmd.key) {
				t.Errorf("%s: page key %q", voBrailleName(c), row.cmd.key)
			}
		case voBrailleEscape:
			if row.cmd.key != "Escape" {
				t.Errorf("%s: key %q, want Escape", voBrailleName(c), row.cmd.key)
			}
		case voBrailleSelect:
			if !slices.Contains([]string{"Shift+ArrowLeft", "Shift+ArrowRight"}, row.cmd.key) {
				t.Errorf("%s: select key %q", voBrailleName(c), row.cmd.key)
			}
		case voBrailleModifier, voBrailleModifierToggle:
			if voBrailleModBit(row.cmd.key) == 0 {
				t.Errorf("%s: modifier %q", voBrailleName(c), row.cmd.key)
			}
		default:
			if row.cmd.key != "" {
				t.Errorf("%s: key %q, want none", voBrailleName(c), row.cmd.key)
			}
		}
	}
	for written, want := range map[string]string{
		"f+Space": "VO+ArrowLeft", "j+Space": "VO+ArrowRight", "s+Space": "VO+ArrowUp", "l+Space": "VO+ArrowDown",
		"f+d+s+Space": "VO+Home", "j+k+l+Space": "VO+End", "d+s+l+Space": "VO+Shift+ArrowDown", "s+k+l+Space": "VO+Shift+ArrowUp",
		"s+l+Space": "VO+Space", "d+s+Space": "VO+Command+ArrowLeft", "k+l+Space": "VO+Command+ArrowRight",
		"f+d+Space": "Escape", "d+s+j+k+Space": "Tab", "d+j+Space": "VO+I", "d+s+j+Space": "VO+M", "d+k+Space": "VO+Shift+M",
		"f+d+s+j+k+Space": "VO+Shift+Q", "f+j+k+Space": "Backspace", "a": "Backspace", "a+Space": "Backspace",
		"f+k+Space": "Enter", ";": "Enter", ";+Space": "Enter",
	} {
		c, ok := voBrailleChordOf(written)
		cmd, known := voBrailleCommandOf(c)
		if !ok || !known || cmd.key != want || !voBrailleIsCommand(c) {
			t.Errorf("%s: %+v (%v, %v), want %s", written, cmd, ok, known, want)
		}
	}
	for _, written := range []string{"d+Space", "k+Space"} {
		c, _ := voBrailleChordOf(written)
		if cmd, _ := voBrailleCommandOf(c); cmd.kind != voBraillePan {
			t.Errorf("%s: %+v, want panning", written, cmd)
		}
	}
}

// A chord is the dot keys and Space pressed together, each once, in any
// order and case; its character comes from the table with UEB's capital
// and numeric indicators; Space alone is a space.
func TestVOBrailleChords(t *testing.T) {
	for in, want := range map[string]string{
		"f":           "f",
		"F":           "",
		"f+d":         "f+d",
		"d+f":         "f+d",
		"j+f":         "f+j",
		"d+k+Space":   "d+k+Space",
		"Space+k+d":   "d+k+Space",
		"Space":       "Space",
		" ":           "Space",
		"a":           "a",
		";":           ";",
		"Semicolon":   ";",
		"a+;+f":       "f+a+;",
		"f + j":       "f+j",
		"f+f":         "",
		"Space+Space": "",
		"Shift+f":     "",
		"VO+f":        "",
		"g":           "",
		"f+g":         "",
		"ArrowLeft":   "",
		"":            "",
	} {
		c, ok := voBrailleChordOf(in)
		got := ""
		if ok {
			got = voBrailleWritten(c)
		}
		if got != want {
			t.Errorf("voBrailleChordOf(%q) = %q, want %q", in, got, want)
		}
	}
	for in, want := range map[string]string{
		"f": "Dot 1", "f+j": "Dots 1-4", "f+j+k+Space": "Dots 1-4-5 + Space", "j+Space": "Dot 4 + Space", "Space": "Space", "a": "Dot 7",
	} {
		if c, _ := voBrailleChordOf(in); voBrailleName(c) != want {
			t.Errorf("%s: name %q, want %q", in, voBrailleName(c), want)
		}
	}

	// Off, nothing is taken; on, every chord, a command or not.
	a := &announcer{vo: &voState{}}
	if _, ok := voBrailleTakes(a, "f"); ok {
		t.Error("Braille Keyboard Input off took f")
	}
	a.vo.braille = true
	for _, in := range []string{"f", "f+d", "d+k+Space", "Space", "a", ";", "f+s+j+k+Space"} {
		if _, ok := voBrailleTakes(a, in); !ok {
			t.Errorf("voBrailleTakes(%q) didn't take it", in)
		}
	}
	for _, in := range []string{"g", "Enter", "ArrowRight", "VO+ArrowRight", "Command+a", "Shift+f", "NVDA+f"} {
		if _, ok := voBrailleTakes(a, in); ok {
			t.Errorf("voBrailleTakes(%q) took it", in)
		}
	}

	// Characters: f, f+d, f+j are a, b, c; Space a space; dot 6 makes the
	// next letter a capital, dots 3-4-5-6 the letters a to j digits up to
	// the next space.
	typed := ""
	for _, in := range []string{"f", "f+d", "f+j", "Space", "l", "d+s+j+k", "f+d+s", "Space", "s+j+k+l", "f", "f+d", "f+d+s", "Space", "f+d+s", "k+l", "Space", "s+j+k+l", "f", "d", "f+j"} {
		c, _ := voBrailleChordOf(in)
		if voBrailleIsCommand(c) {
			t.Errorf("%s: a command", in)
		}
		text, why := voBrailleCharOf(a, c)
		if text == "" && why == "" {
			t.Errorf("%s: no character and no reason", in)
		}
		typed += text
	}
	if want := "abc Tl 12l l 1,3"; typed != want {
		t.Errorf("typed %q, want %q", typed, want)
	}
	for _, in := range []string{"f+a", "j+k+l+;", "k"} {
		c, _ := voBrailleChordOf(in)
		if text, why := voBrailleCharOf(a, c); text != "" || why == "" {
			t.Errorf("%s: %q (%q), want nothing typed and why", in, text, why)
		}
	}

	// The Commands menu: Apple's commands in its order, named by their dots.
	cmds := voBrailleMenuCommands()
	if len(cmds) != len(voBrailleCommands) || cmds[0].key != "f+Space" || cmds[0].desc != "Move to previous item" || cmds[0].category != voBrailleCategory {
		t.Errorf("voBrailleMenuCommands: %d, first %+v", len(cmds), cmds[0])
	}
	if it := voCommandItem(voCommand{"f+j+k+Space", voBrailleCategory, "Map Braille key to Delete key"}); it.text != "Map Braille key to Delete key, Dots 1-4-5 + Space" {
		t.Errorf("the menu item: %q", it.text)
	}
	if c, _ := voBrailleChordOf("d+Space"); !strings.Contains(voBrailleNotDone(c, voBrailleCommand{kind: voBraillePan, what: "Pan braille to the left"}, true), "no braille display to pan") {
		t.Error("panning doesn't say there is no display")
	}

	// The commands the session has a VO key for run it; those with only a
	// Trackpad Commander gesture run its command; the rest aren't simulated.
	for written, want := range map[string]voBrailleCommand{
		"f+d+j+Space":       {voBrailleKey, "VO+F", "Find"},
		"f+d+s+k+Space":     {voBrailleKey, "VO+A", "Read contents of the VoiceOver Cursor"},
		"d+s+j+k+l+Space":   {voBrailleKey, "VO+T", "Read text attributes"},
		"d+s+k+l+Space":     {voBrailleKey, "VO+Shift+A", "Select all"},
		"f+d+k+Space":       {voBrailleKey, "VO+H", "Open VoiceOver Help"},
		"f+s+Space":         {voBrailleKey, "VO+K", "Keyboard Help"},
		"f+s+a+Space":       {voBrailleKey, "VO+K", "Keyboard Help"},
		"f+d+s+j+l+Space":   {voBrailleKey, "VO+Slash", "Create custom label"},
		"f+d+s+j+k+l+Space": {voBrailleKey, "VO+Shift+Fn+F11", "Toggle Screen Curtain on and off"},
		"f+s+l+Space":       {voBrailleKey, "VO+Fn+F8", "Open VoiceOver Utility"},
		"d+k+l+a+Space":     {voBrailleKey, "VO+Shift+D", "Go to Desktop"},
		"f+d+s+j+Space":     {voBrailleSpeechPause, "", "Pause or continue speech"},
		"f+s+j+Space":       {voBrailleSpeechMute, "", "Toggle speech on or off"},
		"f+s+j+a+Space":     {voBrailleSpeechMute, "", "Toggle Speech On or Off"},
		"d+j+l+Space":       {voBrailleScroll, "", "Scroll left one page"},
		"f+s+k+Space":       {voBrailleScroll, "", "Scroll right one page"},
		"s+j+k+l+Space":     {voBrailleScroll, "", "Scroll up one page"},
		"f+j+k+l+Space":     {voBrailleScroll, "", "Scroll down one page"},
		"s+j+Space":         {voBrailleScrollPage, "", "Speak page number or rows being displayed"},
		"d+j+k+l+Space":     {voBrailleReadTop, "", "Read page starting at the top"},
		"d+s+k+Space":       {voBrailleSelect, "Shift+ArrowLeft", "Select left"},
		"d+k+l+Space":       {voBrailleSelect, "Shift+ArrowRight", "Select right"},
		"f+s+j+k+Space":     {voBrailleHistory, "", "Toggle announcement history"},
		"j+a+Space":         {voBrailleModifier, "Shift", "Map Braille key to Shift key"},
		"j+;+Space":         {voBrailleModifierToggle, "Shift", "Map Braille key to toggle Shift key"},
		"f+a+Space":         {voBrailleModifier, "Meta", "Map Braille key to Command key"},
		"f+;+Space":         {voBrailleModifierToggle, "Meta", "Map Braille key to toggle Command key"},
		"s+a+Space":         {voBrailleModifier, "Control", "Map Braille key to Control key"},
		"s+;+Space":         {voBrailleModifierToggle, "Control", "Map Braille key to toggle Control key"},
		"d+a+Space":         {voBrailleModifier, "Alt", "Map Braille key to Option key"},
		"d+;+Space":         {voBrailleModifierToggle, "Alt", "Map Braille key to toggle Option key"},
		"k+a+Space":         {voBrailleModifier, "Fn", "Map Braille key to Fn key"},
		"k+;+Space":         {voBrailleModifierToggle, "Fn", "Map Braille key to toggle Fn key"},
	} {
		c, _ := voBrailleChordOf(written)
		if cmd, ok := voBrailleCommandOf(c); !ok || cmd != want {
			t.Errorf("%s: %+v, want %+v", written, cmd, want)
		}
	}
	for what, d := range map[string][2]int{"Scroll left one page": {-1, 0}, "Scroll right one page": {1, 0}, "Scroll up one page": {0, -1}, "Scroll down one page": {0, 1}} {
		if voBrailleScrollBy[what] != d {
			t.Errorf("%s: scrolls %v, want %v", what, voBrailleScrollBy[what], d)
		}
	}
	var left []string
	for _, row := range voBrailleCommands {
		if row.cmd.kind == voBrailleNotSimulated {
			left = append(left, row.dots)
		}
	}
	if want := []string{"345", "126", "45", "1245"}; !slices.Equal(left, want) {
		t.Errorf("not simulated: %v, want %v", left, want)
	}
	for _, written := range []string{"s+j+k+Space", "f+d+l+Space", "j+k+Space", "f+d+j+k+Space"} {
		c, _ := voBrailleChordOf(written)
		cmd, _ := voBrailleCommandOf(c)
		if got := voBrailleNotDone(c, cmd, true); !strings.HasSuffix(got, "this command isn't simulated: nothing happened, and the keys reached neither NVDA nor the page.") {
			t.Errorf("%s: %q, want it not simulated", written, got)
		}
	}
	// The announcement history, with no braille display, has none to show
	// it on, as panning.
	if c, _ := voBrailleChordOf("f+s+j+k+Space"); !strings.Contains(voBrailleNotDone(c, voBrailleCommand{kind: voBrailleHistory, what: "Toggle announcement history"}, true), "no braille display to show the announcement history on") {
		t.Error("the announcement history doesn't say there is no display")
	}
	// Select left / right outside a text field do nothing, and say so.
	sa := &announcer{vo: &voState{}}
	sel, _ := voBrailleChordOf("d+k+l+Space")
	selCmd, _ := voBrailleCommandOf(sel)
	if res, err := voBrailleDo(sa, sel, selCmd, false, voPauseTap{}); err != nil || res == nil || !strings.Contains(*res, "focus isn't in a text field, so VoiceOver selected nothing") || sa.vo.then != nil || len(sa.said) != 0 {
		t.Errorf("d+k+l+Space outside a text field: %v, %v, said %+v", res, err, sa.said)
	}
	// Toggle speech flips VoiceOver's mute as the three-finger double-tap
	// does, saying nothing; pause or continue pauses its speech.
	ma := &announcer{vo: &voState{}}
	mute, _ := voBrailleChordOf("f+s+j+Space")
	muteCmd, _ := voBrailleCommandOf(mute)
	for _, on := range []bool{true, false} {
		res, err := voBrailleDo(ma, mute, muteCmd, false, voPauseTap{})
		if err != nil || res == nil || ma.vo.muted != on || !strings.HasPrefix(*res, "Braille keyboard input, f+s+j+Space (Dots 1-3-4 + Space, Toggle speech on or off): VoiceOver's speech is ") || len(ma.said) != 0 {
			t.Errorf("f+s+j+Space: %v, %v, muted %v, said %+v", res, err, ma.vo.muted, ma.said)
		}
	}
	pause, _ := voBrailleChordOf("f+d+s+j+Space")
	pauseCmd, _ := voBrailleCommandOf(pause)
	if res, _ := voBrailleDo(ma, pause, pauseCmd, false, voPauseTap{}); res == nil || !strings.Contains(*res, "VoiceOver's speech is paused") || ma.vo.paused == nil {
		t.Errorf("f+d+s+j+Space: %v, paused %+v", res, ma.vo.paused)
	}
	// VoiceOver's open windows keep the keys.
	ma.vo.findOpen = true
	if res, _ := voBrailleDo(ma, mute, muteCmd, false, voPauseTap{}); res == nil || !strings.Contains(*res, "isn't simulated there") || ma.vo.muted {
		t.Errorf("f+s+j+Space in the Find field: %v, muted %v", res, ma.vo.muted)
	}

	// VO+Y turns it on and off, saying so; NVDA hears nothing.
	va := &announcer{vo: &voState{}}
	for i, want := range []string{"Braille keyboard input on", "Braille keyboard input off"} {
		va.said = nil
		msg, ok := voVisualKey(va, parseKey("VO+Y"))
		if !ok || va.vo.braille != (i == 0) || !strings.Contains(msg, "Turn Braille Keyboard Input on or off") {
			t.Errorf("VO+Y: %q, %v, braille %v", msg, ok, va.vo.braille)
		}
		if len(va.said) != 1 || va.said[0].Text != want || !va.said[0].VoiceOver || va.said[0].NVDA {
			t.Errorf("VO+Y said %+v, want %q", va.said, want)
		}
	}
	if va.nvda != nil {
		t.Errorf("VO+Y reached NVDA: %+v", va.nvda)
	}
}
