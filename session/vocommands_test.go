package session

import (
	"slices"
	"strings"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// Every command a User command set can name (preset.VoiceOverCommandNames)
// is one the session runs, and every command the Commands menu or Quick Nav
// lists is one a User command set can name.
func TestVoiceOverCommandNames(t *testing.T) {
	names := preset.VoiceOverCommandNames()
	for _, n := range names {
		if _, ok := voCommandNamed(n); !ok {
			t.Errorf("preset names %q, which the session has no command for", n)
		}
	}
	for _, c := range append(voAllCommands(), voSingleKeyCommands()...) {
		if !slices.Contains(names, c.desc) {
			t.Errorf("%s (%q) isn't one of preset.VoiceOverCommandNames", c.key, c.desc)
		}
	}
	// The descriptions commands had before Apple's current words still name
	// them, a hot spot number's its own number's.
	for old, want := range map[string]voCommand{
		"Open the rotor":    {"VO+U", "Navigation", "Open the VoiceOver rotor"},
		"Move to next item": {"VO+ArrowRight", "Navigation", "Move the VoiceOver cursor to the right"},
		"Move to previous item without interacting with groups":          {"VO+Shift+ArrowLeft", "Interaction", "Navigate without automatically interacting with a group on a webpage"},
		"Read from the VoiceOver cursor to the end":                      {"VO+A", "Web", "Read from the current location on a webpage to the end of the page"},
		"Read the row header":                                            {"VO+R", "Interaction", "Read the row header in a table"},
		"Create a web spot":                                              {"VO+Command+Shift+}", "Navigation", "Create a window spot"},
		"Hear webpage statistics":                                        {"VO+Shift+I", "Web", "Read webpage statistics"},
		"Read from the beginning of the webpage to the current location": {"VO+B", "Web", "Read from the beginning of a webpage to the current location"},
		"Jump to hot spot 3":                                             {"VO+3", "Navigation", "Jump to a hot spot"},
		"Toggle watching hot spot 0 for changes":                         {"VO+Command+Shift+0", "Navigation", "Toggles watching a hot spot for changes"},
	} {
		if !slices.Contains(names, old) {
			t.Errorf("preset.VoiceOverCommandNames lacks the earlier %q", old)
		}
		if got, ok := voCommandNamed(old); !ok || got != want {
			t.Errorf("voCommandNamed(%q) = %+v, %v; want %+v", old, got, ok, want)
		}
	}
	// VO-Y, Braille Keyboard Input (macOS 26): a User command set can name it.
	if got, ok := voCommandNamed("Turn Braille Keyboard Input on or off"); !ok || got != (voCommand{"VO+Y", "General", "Turn Braille Keyboard Input on or off"}) {
		t.Errorf("voCommandNamed(Turn Braille Keyboard Input on or off) = %+v, %v; want VO+Y under General", got, ok)
	}
	// The commands Apple's tables list that the simulation already did.
	for _, n := range []string{"Double-click the mouse", "Spell the word at the cursor phonetically", "Read the column header in a table",
		"Read the network status of your Mac", "Resize a window", "Move an object", "Read webpage statistics"} {
		if !slices.Contains(names, n) {
			t.Errorf("preset.VoiceOverCommandNames lacks %q", n)
		}
	}
	for l, f := range voFindKeys {
		what := strings.Replace(f.what, "colour", "color", 1)
		if got := preset.VoiceOverFindTargets()[l]; got != what {
			t.Errorf("find letter %s: preset %q, session %q", l, got, what)
		}
	}
	for l, d := range voSingleKeys {
		if got := preset.VoiceOverQuickNavTargets()[l]; got != d.what {
			t.Errorf("Quick Nav letter %s: preset %q, session %q", l, got, d.what)
		}
	}
}

// A User command set's Quick Nav key overrides or extends single-key and
// arrow-key Quick Nav, its VO key replaces the built-in one, its Option-key
// command runs only while VO+Shift+K has turned them on, and keyboard help
// and the Commands menu describe them.
func TestVoiceOverUserCommands(t *testing.T) {
	a := &announcer{vo: &voState{single: true, arrows: true}, voCommands: []preset.VoiceOverCommandAssignment{
		{Command: "Find the next heading", Input: preset.VoiceOverInputQuickNav, Key: "y"},
		{Command: "Find the next link", Input: preset.VoiceOverInputQuickNav, Key: "b"},
		{Command: "Open the rotor", Input: preset.VoiceOverInputQuickNav, Key: "arrowleft+arrowdown"},
		{Command: "Read the current line", Input: preset.VoiceOverInputKey, Key: "VO+U"},
		{Command: "Open the rotor", Input: preset.VoiceOverInputOptionKey, Key: "Option+R"},
		{Command: "Find the next button", Input: preset.VoiceOverInputKey, Key: "VO+Shift+Y"},
		{Command: "Open the Item Chooser", Input: preset.VoiceOverInputTrackpad, Key: "Command+flickRight"},
	}}

	// Quick Nav: y added, b reassigned, Left+Down reassigned.
	if u, ok := voQuickNavUserCommand(a, parseKey("y"), ""); !ok || u.Command != "Find the next heading" {
		t.Errorf("y: %+v, %v", u, ok)
	}
	if _, ok := voQuickNavUserCommand(a, parseKey("Y"), ""); ok {
		t.Error("Shift+Y matched y")
	}
	if u, ok := voQuickNavUserCommand(a, parseKey("ArrowDown+ArrowLeft"), "Down+Left"); !ok || u.Command != "Open the rotor" {
		t.Errorf("Left+Down: %+v, %v", u, ok)
	}
	if got := voQuickNavDoc(a, parseKey("b"), ""); got != "Find the next link" {
		t.Errorf("keyboard help on b: %q", got)
	}
	if got := voQuickNavDoc(a, parseKey("Shift+b"), ""); got != "Find the previous button" {
		t.Errorf("keyboard help on Shift+B: %q (the built-in one stays)", got)
	}
	if got := voQuickNavDoc(a, parseKey("ArrowLeft+ArrowDown"), "Down+Left"); got != "Open the rotor" {
		t.Errorf("keyboard help on Left+Down: %q", got)
	}
	var quick []string
	for _, c := range voQuickNavCommandsFor(a, true, true) {
		quick = append(quick, voCommandItem(c).text)
	}
	for _, want := range []string{"Find the next heading, Y", "Find the next link, B", "Open the rotor, Left Arrow-Down Arrow", "Find the previous button, Shift-B"} {
		if !slices.Contains(quick, want) {
			t.Errorf("Quick Nav commands lack %q: %q", want, quick)
		}
	}
	for _, gone := range []string{"Find the next button, B", "Stop interacting with an item, Left Arrow-Down Arrow"} {
		if slices.Contains(quick, gone) {
			t.Errorf("Quick Nav commands keep %q", gone)
		}
	}
	// Single-key Quick Nav off: y is the page's.
	a.vo.single = false
	if _, ok := voQuickNavUserCommand(a, parseKey("y"), ""); ok {
		t.Error("y taken with single-key Quick Nav off")
	}
	if slices.ContainsFunc(voQuickNavCommandsFor(a, true, false), func(c voCommand) bool { return c.key == "y" }) {
		t.Error("y listed with single-key Quick Nav off")
	}
	a.vo.single = true

	// VO keys: VO+U replaced, VO+Shift+Y added; keyboard help says them.
	if got, _ := voUserDoc(a, parseKey("VO+U"), ""); got != "Read the current line" {
		t.Errorf("keyboard help on VO+U: %q", got)
	}
	if got, _ := voUserDoc(a, parseKey("VO+Shift+Y"), ""); got != "Find the next button" {
		t.Errorf("keyboard help on VO+Shift+Y: %q", got)
	}
	if _, ok := voUserDoc(a, parseKey("VO+Shift+U"), ""); ok {
		t.Error("VO+Shift+U has a user command")
	}
	var all []string
	for _, c := range voAllCommandsFor(a) {
		all = append(all, c.category+": "+voCommandItem(c).text)
	}
	for _, want := range []string{"Navigation: Read the current line, Control-Option-U", "Find: Find the next button, Control-Option-Shift-Y",
		"Navigation: Open the rotor, Option-R", "Navigation: Read the current line, Control-Option-L"} {
		if !slices.Contains(all, want) {
			t.Errorf("Commands menu lacks %q", want)
		}
	}
	if slices.Contains(all, "Navigation: Open the rotor, Control-Option-U") {
		t.Error("Commands menu keeps VO+U's built-in command")
	}

	// Option-key commands: off until VO+Shift+K.
	if _, ok := voOptionKeyCommand(a, parseKey("Option+R"), ""); ok {
		t.Error("Option+R ran with Option-key commands off")
	}
	if _, ok := voUserDoc(a, parseKey("Alt+R"), ""); ok {
		t.Error("keyboard help describes Option+R with Option-key commands off")
	}
	if msg, ok := voOSKey(a, parseKey("VO+Shift+K")); ok {
		t.Errorf("VO+Shift+K leaves the browser: %q", msg)
	}
	msg := voToggleOptionKeys(a)
	if !a.vo.optionKeys || !strings.Contains(msg, "on") || !strings.Contains(msg, "assigns 1 of them") || len(a.said) != 1 || a.said[0].Text != "Option key commands on" || !a.said[0].Own {
		t.Errorf("VO+Shift+K: %q, said %+v", msg, a.said)
	}
	for _, s := range []string{"Option+R", "Alt+R", "Opt+r"} {
		if u, ok := voOptionKeyCommand(a, parseKey(s), ""); !ok || u.Command != "Open the rotor" {
			t.Errorf("%s with Option-key commands on: %+v, %v", s, u, ok)
		}
	}
	for _, s := range []string{"Option+Shift+R", "Option+T", "VO+R", "r", "Control+R"} {
		if _, ok := voOptionKeyCommand(a, parseKey(s), ""); ok {
			t.Errorf("%s matched Option+R", s)
		}
	}
	if got, _ := voUserDoc(a, parseKey("Alt+R"), ""); got != "Open the rotor" {
		t.Errorf("keyboard help on Option+R: %q", got)
	}
	voToggleOptionKeys(a)
	if a.vo.optionKeys || a.said[len(a.said)-1].Text != "Option key commands off" {
		t.Errorf("VO+Shift+K again: on %v, said %+v", a.vo.optionKeys, a.said)
	}

	// Trackpad: the modified gesture, not the standard one.
	if u, ok := voUserGesture(a, action.VOGestureModifierCommand, action.VOGestureFlickRight); !ok || u.Command != "Open the Item Chooser" {
		t.Errorf("Command+flickRight: %+v, %v", u, ok)
	}
	if _, ok := voUserGesture(a, action.VOGestureModifierShift, action.VOGestureFlickRight); ok {
		t.Error("Shift+flickRight matched")
	}

	// A command runs as its built-in key does.
	for name, key := range map[string]string{"Open the rotor": "VO+U", "Find the next button": "b", "Find the next heading": "VO+Command+H",
		"Find the next heading level 2": "2", "Open the Commands menu": "VO+H+H", preset.VoiceOverToggleRegionCommand: "", preset.VoiceOverToggleWebNavigationCommand: "",
		preset.VoiceOverDropMarkedItemCommand: "", "Mark an item for drag and drop": "VO+Comma", "Drop the marked item in front of the cursor location": "VO+<"} {
		if c, ok := voCommandNamed(name); !ok || c.key != key {
			t.Errorf("voCommandNamed(%q) = %+v, %v; want key %q", name, c, ok, key)
		}
	}

	// "Drop Marked Item" (vo14056), given a key: the key matches it, keyboard
	// help says it, and running it asks for a hot spot's number, the next
	// key being VoiceOver's.
	d := &announcer{vo: &voState{}, voCommands: []preset.VoiceOverCommandAssignment{
		{Command: preset.VoiceOverDropMarkedItemCommand, Input: preset.VoiceOverInputKey, Key: "VO+Command+Comma"},
	}}
	if u, ok := voUserCommand(d, preset.VoiceOverInputKey, parseKey("VO+Command+,"), ""); !ok || u.Command != preset.VoiceOverDropMarkedItemCommand {
		t.Errorf("VO+Command+, : %+v, %v", u, ok)
	}
	if doc, ok := voUserDoc(d, parseKey("VO+Command+Comma"), ""); !ok || doc != preset.VoiceOverDropMarkedItemCommand {
		t.Errorf("keyboard help on VO+Command+Comma: %q, %v", doc, ok)
	}
	if s, ok := voRunKeyless(d, preset.VoiceOverDropMarkedItemCommand); !ok || !d.vo.dropHotSpot || !voOwnKeys(d.vo) || !strings.Contains(s, "hot spot") ||
		len(d.said) != 1 || d.said[0].Text != "Press the number key for the hot spot" {
		t.Errorf("Drop Marked Item: %q, %v, waiting %v, said %+v", s, ok, d.vo.dropHotSpot, d.said)
	}

	// The Built-in command set: nothing.
	b := &announcer{vo: &voState{single: true, arrows: true, optionKeys: true}}
	if _, ok := voQuickNavUserCommand(b, parseKey("b"), ""); ok {
		t.Error("Built-in: b has a user command")
	}
	if _, ok := voOptionKeyCommand(b, parseKey("Option+R"), ""); ok {
		t.Error("Built-in: Option+R has a user command")
	}
	if len(voAllCommandsFor(b)) != len(voAllCommands()) {
		t.Error("Built-in: the Commands menu changed")
	}
}

func TestVoiceOverUserPunctuationNames(t *testing.T) {
	a := &announcer{vo: &voState{single: true, arrows: true, optionKeys: true}, voCommands: []preset.VoiceOverCommandAssignment{
		{Command: "Find the next heading", Input: preset.VoiceOverInputQuickNav, Key: "Comma"},
		{Command: "Find the next link", Input: preset.VoiceOverInputQuickNav, Key: "Slash"},
		{Command: "Find the next button", Input: preset.VoiceOverInputQuickNav, Key: "Period"},
		{Command: "Find the next list", Input: preset.VoiceOverInputQuickNav, Key: "Semicolon"},
		{Command: "Find the next table", Input: preset.VoiceOverInputQuickNav, Key: "Equal"},
		{Command: "Find the next image", Input: preset.VoiceOverInputQuickNav, Key: "Backslash"},
		{Command: "Read the current line", Input: preset.VoiceOverInputKey, Key: "VO+Quote"},
		{Command: "Open the rotor", Input: preset.VoiceOverInputKey, Key: "VO+Minus"},
		{Command: "Open the Item Chooser", Input: preset.VoiceOverInputOptionKey, Key: "Option+Comma"},
	}}
	for _, k := range []string{",", "/", ".", ";", "=", "\\"} {
		if _, ok := voQuickNavUserCommand(a, parseKey(k), ""); !ok {
			t.Errorf("Quick Nav %q not matched", k)
		}
	}
	for _, k := range []string{"VO+'", "VO+-"} {
		if _, ok := voUserCommand(a, preset.VoiceOverInputKey, parseKey(k), ""); !ok {
			t.Errorf("VO key %q not matched", k)
		}
	}
	if _, ok := voOptionKeyCommand(a, parseKey("Option+,"), ""); !ok {
		t.Error("Option+, not matched")
	}
}
