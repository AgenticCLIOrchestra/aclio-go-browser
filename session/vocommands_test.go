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
	// The commands with no key Apple says can be assigned: Move to Next /
	// Previous Section (vo35709) under Navigation, the Read All fast
	// forward and rewind (vo2706; low-confidence names) under Text.
	for name, category := range map[string]string{
		preset.VoiceOverMoveToNextSectionCommand:     "Navigation",
		preset.VoiceOverMoveToPreviousSectionCommand: "Navigation",
		preset.VoiceOverFastForwardReadAllCommand:    "Text",
		preset.VoiceOverRewindReadAllCommand:         "Text",
	} {
		if !slices.Contains(names, name) {
			t.Errorf("preset.VoiceOverCommandNames lacks %q", name)
		}
		if got, ok := voCommandNamed(name); !ok || got != (voCommand{"", category, name}) {
			t.Errorf("voCommandNamed(%q) = %+v, %v; want no key under %s", name, got, ok, category)
		}
	}
	if preset.VoiceOverMoveToNextSectionCommand != "Move to Next Section" || preset.VoiceOverMoveToPreviousSectionCommand != "Move to Previous Section" ||
		preset.VoiceOverFastForwardReadAllCommand != "Fast forward during Read All" || preset.VoiceOverRewindReadAllCommand != "Rewind during Read All" {
		t.Error("the section and Read All commands' names changed")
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
	if s, ok, _ := voRunKeyless(d, preset.VoiceOverDropMarkedItemCommand); !ok || !d.vo.dropHotSpot || !voOwnKeys(d.vo) || !strings.Contains(s, "hot spot") ||
		len(d.said) != 1 || d.said[0].Text != "Press the number key for the hot spot" {
		t.Errorf("Drop Marked Item: %q, %v, waiting %v, said %+v", s, ok, d.vo.dropHotSpot, d.said)
	}

	// Move to Next / Previous Section (vo35709) and the Read All fast
	// forward and rewind (vo2706), given keys: the keys match them, keyboard
	// help says them, and the Commands menu lists them under their
	// categories, with and without the user's keys.
	sec := &announcer{vo: &voState{}, voCommands: []preset.VoiceOverCommandAssignment{
		{Command: preset.VoiceOverMoveToNextSectionCommand, Input: preset.VoiceOverInputKey, Key: "VO+Shift+Y"},
		{Command: preset.VoiceOverMoveToPreviousSectionCommand, Input: preset.VoiceOverInputKey, Key: "VO+Command+Shift+Y"},
		{Command: preset.VoiceOverFastForwardReadAllCommand, Input: preset.VoiceOverInputKey, Key: "VO+Command+Fn+F12"},
		{Command: preset.VoiceOverRewindReadAllCommand, Input: preset.VoiceOverInputQuickNav, Key: "z"},
	}}
	for k, want := range map[string]string{
		"VO+Shift+Y": preset.VoiceOverMoveToNextSectionCommand, "VO+Command+Shift+Y": preset.VoiceOverMoveToPreviousSectionCommand,
		"VO+Command+Fn+F12": preset.VoiceOverFastForwardReadAllCommand,
	} {
		if u, ok := voUserCommand(sec, preset.VoiceOverInputKey, parseKey(k), ""); !ok || u.Command != want {
			t.Errorf("%s: %+v, %v; want %q", k, u, ok, want)
		}
		if doc, ok := voUserDoc(sec, parseKey(k), ""); !ok || doc != want {
			t.Errorf("keyboard help on %s: %q, %v; want %q", k, doc, ok, want)
		}
	}
	sec.vo.single = true
	if u, ok := voQuickNavUserCommand(sec, parseKey("z"), ""); !ok || u.Command != preset.VoiceOverRewindReadAllCommand {
		t.Errorf("Quick Nav z: %+v, %v", u, ok)
	}
	if got := voQuickNavDoc(sec, parseKey("z"), ""); got != preset.VoiceOverRewindReadAllCommand {
		t.Errorf("keyboard help on Quick Nav z: %q", got)
	}
	var secMenu []string
	for _, c := range voAllCommandsFor(sec) {
		secMenu = append(secMenu, c.category+": "+voCommandItem(c).text)
	}
	for _, want := range []string{
		"Navigation: " + preset.VoiceOverMoveToNextSectionCommand, "Navigation: " + preset.VoiceOverMoveToPreviousSectionCommand,
		"Text: " + preset.VoiceOverFastForwardReadAllCommand, "Text: " + preset.VoiceOverRewindReadAllCommand,
		"Navigation: " + preset.VoiceOverMoveToNextSectionCommand + ", Control-Option-Shift-Y",
		"Text: " + preset.VoiceOverFastForwardReadAllCommand + ", Control-Option-Command-Fn-F12",
	} {
		if !slices.Contains(secMenu, want) {
			t.Errorf("Commands menu lacks %q: %q", want, secMenu)
		}
	}
	// Not reading, fast forward and rewind do nothing and say so.
	for _, name := range []string{preset.VoiceOverFastForwardReadAllCommand, preset.VoiceOverRewindReadAllCommand} {
		if s, ok, err := voRunKeyless(sec, name); !ok || err != nil || !strings.Contains(s, "wasn't reading") || len(sec.said) != 0 {
			t.Errorf("%s not reading: %q, %v, %v, said %+v", name, s, ok, err, sec.said)
		}
	}
	// A Read All still being said in the batch is what a key cuts off; one
	// before the batch, cut off already, or on another tab isn't.
	rd := &announcer{batching: true, batchFrom: 1, vo: &voState{}, said: []preset.Announcement{
		{Text: "Earlier", VoiceOver: true}, {Text: "One", VoiceOver: true}, {Text: "Two", VoiceOver: true},
	}}
	rd.vo.reading = &voReading{from: 1, to: 3, ids: []string{"1", "2"}}
	if voStillReading(rd) != rd.vo.reading {
		t.Error("a Read All in the batch isn't still being read")
	}
	rd.vo.reading.page = "other tab"
	if voStillReading(rd) != nil {
		t.Error("a Read All on another tab is still being read")
	}
	rd.vo.reading.page = nil
	rd.vo.reading.from = 0
	if voStillReading(rd) != nil {
		t.Error("a Read All from before the batch is still being read")
	}
	rd.vo.reading.from = 1
	cutOffVO(rd, 1, 3)
	if voStillReading(rd) != nil || !rd.said[1].VoiceOverCutOff {
		t.Error("a Read All cut off is still being read")
	}
	rd.batching = false
	if voStillReading(rd) != nil {
		t.Error("a Read All is still being read outside a batch")
	}
	// A Read All that moved the cursor, cut off in the batch, leaves it on
	// the item being read, the first; VO-B's (not moved), a cut that misses
	// its first item, or a cursor moved since, stay.
	tr := &voTree{nodes: []voNode{{id: "1", parent: -1}, {id: "2", parent: -1}}, byID: map[string]int{"1": 0, "2": 1}, root: -1}
	for _, c := range []struct {
		name     string
		moved    bool
		from     int
		item     string
		wantItem string
	}{
		{"cut off", true, 1, "2", "1"},
		{"VO+B", false, 1, "2", "2"},
		{"cut after its first item", true, 2, "2", "2"},
		{"cursor moved since", true, 1, "x", "x"},
	} {
		rd.batching = true
		for i := range rd.said {
			rd.said[i].VoiceOverCutOff = false
		}
		cur := &voCursor{item: "2"}
		rd.vo.reading = &voReading{from: 1, to: 3, ids: []string{"1", "2"}}
		if c.moved {
			voReadingMoved(rd, cur, tr)
		}
		cur.item = c.item
		cutOffVO(rd, c.from, 3)
		if cur.item != c.wantItem {
			t.Errorf("%s: the cursor is on %q, want %q", c.name, cur.item, c.wantItem)
		}
	}
	rd.batching = false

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
