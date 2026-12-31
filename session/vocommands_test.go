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
	// "Which option key" is right by default: the right Option key runs the
	// command, a bare Option (the left key) doesn't.
	if !strings.Contains(msg, "right Option key") {
		t.Errorf("VO+Shift+K doesn't name the right Option key: %q", msg)
	}
	for _, s := range []string{"RightOption+R", "AltRight+R", "RightOpt+r", "OptionRight+R"} {
		if u, ok := voOptionKeyCommand(a, parseKey(s), ""); !ok || u.Command != "Open the rotor" {
			t.Errorf("%s with Option-key commands on: %+v, %v", s, u, ok)
		}
	}
	for _, s := range []string{"Option+R", "Alt+R", "Opt+r", "LeftOption+R", "AltLeft+R", "RightOption+Shift+R", "RightOption+T", "VO+R", "r", "Control+R"} {
		if _, ok := voOptionKeyCommand(a, parseKey(s), ""); ok {
			t.Errorf("%s matched Option+R on the right Option key", s)
		}
	}
	if got, _ := voUserDoc(a, parseKey("RightOption+R"), ""); got != "Open the rotor" {
		t.Errorf("keyboard help on RightOption+R: %q", got)
	}
	if got, ok := voUserDoc(a, parseKey("Alt+R"), ""); ok {
		t.Errorf("keyboard help on the left Option+R: %q", got)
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
	if _, ok := voOptionKeyCommand(a, parseKey("RightOption+,"), ""); !ok {
		t.Error("RightOption+, not matched")
	}
}

// TestVoiceOverOptionKeySide checks Commands > "Which option key": while
// Option-key commands are on, an assigned Option-key command runs only for
// the side it picks (right by default; a bare Option+ or Alt+ is the left
// key), the other side's keys left to the page and NVDA.
func TestVoiceOverOptionKeySide(t *testing.T) {
	cmds := []preset.VoiceOverCommandAssignment{{Command: "Open the rotor", Input: preset.VoiceOverInputOptionKey, Key: "Option+J"}}
	right := []string{"RightOption+J", "RightOpt+j", "OptionRight+J", "AltRight+J", "RightAlt+J"}
	left := []string{"Option+J", "Opt+j", "Alt+J", "LeftOption+J", "LeftOpt+j", "AltLeft+J", "LeftAlt+J"}
	for _, c := range []struct {
		which       preset.VoiceOverWhichOptionKey
		right, left bool
	}{
		{"", true, false},
		{preset.VoiceOverOptionKeyRight, true, false},
		{preset.VoiceOverOptionKeyLeft, false, true},
		{preset.VoiceOverOptionKeyEither, true, true},
	} {
		a := &announcer{vo: &voState{optionKeys: true}, voCommands: cmds, voCommander: voCommanderSettings{whichOption: c.which}}
		for _, s := range right {
			if _, ok := voOptionKeyCommand(a, parseKey(s), ""); ok != c.right {
				t.Errorf("%q: %s runs the command %v, want %v", c.which, s, ok, c.right)
			}
		}
		for _, s := range left {
			if _, ok := voOptionKeyCommand(a, parseKey(s), ""); ok != c.left {
				t.Errorf("%q: %s runs the command %v, want %v", c.which, s, ok, c.left)
			}
		}
		a.vo.optionKeys = false
		for _, s := range append(right, left...) {
			if _, ok := voOptionKeyCommand(a, parseKey(s), ""); ok {
				t.Errorf("%q: %s runs the command with Option-key commands off", c.which, s)
			}
		}
	}
	// The result of VO+Shift+K names the side.
	for which, want := range map[preset.VoiceOverWhichOptionKey]string{"": "right Option key", preset.VoiceOverOptionKeyLeft: "left Option key", preset.VoiceOverOptionKeyEither: "either Option key"} {
		a := &announcer{vo: &voState{}, voCommands: cmds, voCommander: voCommanderSettings{whichOption: which}}
		if msg := voToggleOptionKeys(a); !strings.Contains(msg, want) {
			t.Errorf("%q: VO+Shift+K says %q, want %q", which, msg, want)
		}
	}
}

// TestVoiceOverTextCheckerCommands checks the Text Checker's commands
// (vo14098; votextcheck.go): Start the Text Checker, Find Next and Find
// Previous Text Issue are keyless Text commands a User command set can name;
// with Option-key commands on, Option-D on the side "Which option key" picks
// is Start the Text Checker unless the User command set assigns that key; and
// off a text field each plays the not-found sound and says nothing.
func TestVoiceOverTextCheckerCommands(t *testing.T) {
	names := preset.VoiceOverCommandNames()
	for _, n := range []string{preset.VoiceOverStartTextCheckerCommand, preset.VoiceOverFindNextTextIssueCommand, preset.VoiceOverFindPreviousTextIssueCommand} {
		if c, ok := voCommandNamed(n); !ok || c != (voCommand{"", "Text", n}) {
			t.Errorf("voCommandNamed(%q) = %+v, %v; want a keyless Text command", n, c, ok)
		}
		if !slices.Contains(names, n) {
			t.Errorf("preset.VoiceOverCommandNames lacks %q", n)
		}
		if it := voCommandItem(voCommand{"", "Text", n}); it.text != n || it.key != "" {
			t.Errorf("the Commands menu's item for %q: %+v", n, it)
		}
	}
	if preset.VoiceOverStartTextCheckerCommand != "Start the Text Checker" {
		t.Errorf("Start the Text Checker is %q, not Apple's words", preset.VoiceOverStartTextCheckerCommand)
	}

	// Right Option-D: the built-in default while Option-key commands are on.
	a := &announcer{vo: &voState{optionKeys: true}}
	for _, s := range []string{"RightOption+D", "RightOption+d", "RightAlt+D"} {
		u, ok := voOptionKeyCommand(a, parseKey(s), "")
		if !ok || u.Command != preset.VoiceOverStartTextCheckerCommand || !voOptionKeyBuiltIn(u) {
			t.Errorf("%s: %+v, %v; want the built-in Start the Text Checker", s, u, ok)
		}
		if doc, ok := voUserDoc(a, parseKey(s), ""); !ok || doc != preset.VoiceOverStartTextCheckerCommand {
			t.Errorf("keyboard help on %s: %q, %v", s, doc, ok)
		}
	}
	for _, s := range []string{"Option+D", "LeftOption+D", "RightOption+Shift+D", "RightOption+Command+D", "RightOption+E"} {
		if u, ok := voOptionKeyCommand(a, parseKey(s), ""); ok {
			t.Errorf("%s runs %+v", s, u)
		}
	}
	a.voCommander.whichOption = preset.VoiceOverOptionKeyLeft
	if _, ok := voOptionKeyCommand(a, parseKey("Option+D"), ""); !ok {
		t.Error("Option+D under left isn't the Text Checker")
	}
	if _, ok := voOptionKeyCommand(a, parseKey("RightOption+D"), ""); ok {
		t.Error("RightOption+D under left is the Text Checker")
	}
	a.voCommander.whichOption = ""
	a.vo.optionKeys = false
	if _, ok := voOptionKeyCommand(a, parseKey("RightOption+D"), ""); ok {
		t.Error("RightOption+D is the Text Checker with Option-key commands off")
	}
	// A User command set's assignment of Option-D wins.
	u := &announcer{vo: &voState{optionKeys: true}, voCommands: []preset.VoiceOverCommandAssignment{
		{Command: "Open the rotor", Input: preset.VoiceOverInputOptionKey, Key: "Option+D"},
		{Command: preset.VoiceOverFindNextTextIssueCommand, Input: preset.VoiceOverInputKey, Key: "VO+Command+Shift+E"},
	}}
	if got, ok := voOptionKeyCommand(u, parseKey("RightOption+D"), ""); !ok || got.Command != "Open the rotor" || voOptionKeyBuiltIn(got) {
		t.Errorf("RightOption+D assigned: %+v, %v", got, ok)
	}
	if got, ok := voUserCommand(u, preset.VoiceOverInputKey, parseKey("VO+Command+Shift+E"), ""); !ok || got.Command != preset.VoiceOverFindNextTextIssueCommand {
		t.Errorf("VO+Command+Shift+E: %+v, %v", got, ok)
	}

	// Off a text field (no page): the not-found sound, nothing said.
	for _, n := range []string{preset.VoiceOverStartTextCheckerCommand, preset.VoiceOverFindNextTextIssueCommand, preset.VoiceOverFindPreviousTextIssueCommand} {
		d := &announcer{vo: &voState{}}
		if s, ok := voRunKeyless(d, n); !ok || len(d.said) != 1 || d.said[0].Text != voSoundNotFound || d.vo.menu != nil || !strings.Contains(s, "text field") {
			t.Errorf("%s off a text field: %q, %v, said %+v, menu %v", n, s, ok, d.said, d.vo.menu != nil)
		}
	}
}

// TestVoiceOverCommanderStart checks Commands > "Also control VoiceOver
// with": each switch the preset turns on starts VoiceOver's state with its
// toggle on, the toggles still flip it, and the setters reach a running
// announcer, its state too.
func TestVoiceOverCommanderStart(t *testing.T) {
	b := &Browser{}
	SetVoiceOverOptionKeyCommands(b, true)
	SetVoiceOverNumPadCommander(b, true)
	SetVoiceOverTrackpadCommander(b, true)
	SetVoiceOverWhichOptionKey(b, preset.VoiceOverOptionKeyEither)
	want := voCommanderSettings{optionKeys: true, numPad: true, trackpad: true, whichOption: preset.VoiceOverOptionKeyEither}
	if b.voiceOverCommander != want {
		t.Fatalf("settings %+v, want %+v", b.voiceOverCommander, want)
	}
	a := &announcer{voCommander: b.voiceOverCommander}
	v := newVOState(a)
	if !v.optionKeys || !v.numPad || !v.trackpad {
		t.Errorf("state %+v doesn't start with the switches on", v)
	}
	a.vo = v
	voToggleOptionKeys(a)
	voToggleNumPad(a, parseKey("VO+Clear"))
	if a.vo.optionKeys || a.vo.numPad {
		t.Error("VO+Shift+K / VO+Clear don't turn them off")
	}
	// The defaults: all off.
	if v := newVOState(&announcer{}); v.optionKeys || v.numPad || v.trackpad {
		t.Errorf("default state %+v", v)
	}
	// A running announcer: its settings and state follow.
	b = &Browser{}
	b.announcer = &announcer{vo: &voState{}}
	SetVoiceOverNumPadCommander(b, true)
	SetVoiceOverOptionKeyCommands(b, true)
	SetVoiceOverTrackpadCommander(b, true)
	SetVoiceOverWhichOptionKey(b, preset.VoiceOverOptionKeyLeft)
	if v := b.announcer.vo; !v.numPad || !v.optionKeys || !v.trackpad || b.announcer.voCommander.whichOption != preset.VoiceOverOptionKeyLeft {
		t.Errorf("running announcer: state %+v, settings %+v", v, b.announcer.voCommander)
	}
}

// A preset's switch on reaches an announcer whose VoiceOver hasn't taken a
// key yet (no state): its state is made with the switch on; off makes none.
func TestVoiceOverCommanderBeforeFirstKey(t *testing.T) {
	b := &Browser{}
	b.announcer = &announcer{}
	SetVoiceOverOptionKeyCommands(b, false)
	SetVoiceOverWhichOptionKey(b, preset.VoiceOverOptionKeyRight)
	if b.announcer.vo != nil {
		t.Error("switches off made VoiceOver's state")
	}
	SetVoiceOverNumPadCommander(b, true)
	if v := b.announcer.vo; v == nil || !v.numPad || v.optionKeys || v.trackpad {
		t.Errorf("NumPad on before the first key: state %+v", v)
	}
	b.announcer.vo = nil
	SetVoiceOverOptionKeyCommands(b, true)
	if _, ok := voOptionKeyCommand(&announcer{vo: b.announcer.vo, voCommands: []preset.VoiceOverCommandAssignment{{Command: "Open the rotor", Input: preset.VoiceOverInputOptionKey, Key: "Option+J"}}}, parseKey("RightOption+J"), ""); !ok {
		t.Error("RightOption+J doesn't run with Option Key on before the first key")
	}
}
