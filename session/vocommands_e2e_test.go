package session

import (
	"fmt"
	"reflect"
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

	voUserSectionCommands(t)
	voUserReadAllSkip(t)
}

// voSectionPage has a banner, a navigation, a main and, after them, a
// paragraph to make a web spot of; the first paragraph puts the VoiceOver
// cursor before the banner.
const voSectionPage = `<!doctype html><title>Sections</title>
<p>Intro</p>
<header><p>Site header</p></header>
<nav aria-label="Site"><p>Nav text</p></nav>
<main><p>Main text</p></main>
<p>The end.</p>
<script>window.keys = []; document.addEventListener('keydown', (e) => window.keys.push(e.key), true);</script>`

// voUserSectionCommands: "Move to Next Section" and "Move to Previous
// Section" (vo35709), assigned keys, step through the window spots and
// landmarks in the page's order, then play the not found sound; the
// Commands menu lists them and keyboard help says the user's keys. NVDA
// hears none of it, and the page gets no key.
func voUserSectionCommands(t *testing.T) {
	t.Helper()
	b := openAnnouncing(t, pageServer(t, voSectionPage), "/")
	SetVoiceOverCommands(b, []preset.VoiceOverCommandAssignment{
		{Command: preset.VoiceOverMoveToNextSectionCommand, Input: preset.VoiceOverInputKey, Key: "VO+Shift+Y"},
		{Command: preset.VoiceOverMoveToPreviousSectionCommand, Input: preset.VoiceOverInputKey, Key: "VO+Command+Shift+Y"},
	})
	TakeAnnouncements(b)
	// A web spot on the last paragraph, then back to the top.
	do(t, b, press("VO+Command+End"))
	TakeAnnouncements(b)
	voSteps(t, b, []voKeyStep{{"VO+Command+Shift+}", []string{"Web spot created"}}})
	do(t, b, press("VO+Command+Home"))
	TakeAnnouncements(b)
	want := [][]string{
		{"Site header banner", "You are currently in a banner."},
		{"Site navigation", "You are currently in a navigation."},
		{"Main text main", "You are currently in a main."},
		{"The end."},
	}
	var got [][]string
	for range want {
		nvda, vo, res := browseStep(t, b, press("VO+Shift+Y"))
		got = append(got, vo)
		if len(nvda) != 0 || len(res) != 1 || !strings.Contains(res[0], `VO key for "Move to Next Section"`) || !strings.Contains(res[0], "next section") {
			t.Errorf("VO+Shift+Y: NVDA %q, results %q", nvda, res)
		}
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Move to Next Section from the top: VoiceOver %q, want %q", got, want)
	}
	if nvda, vo, res := browseStep(t, b, press("VO+Shift+Y")); len(nvda) != 0 || !slices.Equal(vo, []string{voSoundNotFound}) || len(res) != 1 || !strings.Contains(res[0], "no next section") {
		t.Errorf("VO+Shift+Y past the last section: NVDA %q, VoiceOver %q, results %q", nvda, vo, res)
	}
	if nvda, vo, _ := browseStep(t, b, press("VO+Command+Shift+Y")); len(nvda) != 0 || !reflect.DeepEqual(vo, want[2]) {
		t.Errorf("Move to Previous Section from the web spot: NVDA %q, VoiceOver %q, want %q", nvda, vo, want[2])
	}
	voSteps(t, b, []voKeyStep{
		{"VO+K", []string{"keyboard help on"}},
		{"VO+Shift+Y", []string{"Control-Option-Shift-Y", preset.VoiceOverMoveToNextSectionCommand}},
		{"VO+Command+Shift+Y", []string{"Control-Option-Shift-Command-Y", preset.VoiceOverMoveToPreviousSectionCommand}},
		{"Escape", []string{"keyboard help off"}},
	})
	if got := takePageKeys(t, b); len(got) != 0 {
		t.Errorf("the page got %q, want nothing", got)
	}
}

// voUserReadAllSkip: "Fast forward during Read All", assigned a key and
// pressed after VO+A in the same batch, cuts off the item VoiceOver was
// reading and reads on from the next; "Rewind during Read All" reads on
// from the item before. Not reading, they do nothing. NVDA hears none of it.
func voUserReadAllSkip(t *testing.T) {
	t.Helper()
	b := openAnnouncing(t, pageServer(t, `<!doctype html><title>Feed</title>
<p>One.</p><p>Two.</p><p>Three.</p>
<script>window.keys = []; document.addEventListener('keydown', (e) => window.keys.push(e.key), true);</script>`), "/")
	SetVoiceOverCommands(b, []preset.VoiceOverCommandAssignment{
		{Command: preset.VoiceOverFastForwardReadAllCommand, Input: preset.VoiceOverInputKey, Key: "VO+Shift+Y"},
		{Command: preset.VoiceOverRewindReadAllCommand, Input: preset.VoiceOverInputKey, Key: "VO+Command+Shift+Y"},
	})
	TakeAnnouncements(b)
	if nvda, vo, res := browseStep(t, b, press("VO+Shift+Y")); len(nvda) != 0 || len(vo) != 0 || len(res) != 1 || !strings.Contains(res[0], "wasn't reading") {
		t.Errorf("fast forward not reading: NVDA %q, VoiceOver %q, results %q", nvda, vo, res)
	}
	type said struct {
		text string
		cut  bool
	}
	run := func(keys ...string) ([]said, []string) {
		t.Helper()
		var as []action.Action
		for _, k := range keys {
			as = append(as, press(k))
		}
		var res []string
		for _, d := range Perform(b, as) {
			if !d.Succeeded {
				t.Fatalf("%v failed: %s", d.Action.Type, *d.Reason)
			}
			if d.Result != nil {
				res = append(res, *d.Result)
			}
		}
		var out []said
		for _, a := range TakeAnnouncements(b) {
			if a.NVDA {
				t.Errorf("NVDA said %q", a.Text)
			}
			if a.VoiceOver {
				out = append(out, said{a.Text, a.VoiceOverCutOff})
			}
		}
		return out, res
	}
	do(t, b, press("VO+Command+Home"))
	TakeAnnouncements(b)
	got, res := run("VO+A", "VO+Shift+Y")
	want := []said{{"One.", true}, {"Two.", true}, {"Three.", true}, {"Two.", false}, {"Three.", false}}
	if !reflect.DeepEqual(got, want) || len(res) != 2 || !strings.Contains(res[1], "Fast forward during Read All") || !strings.Contains(res[1], "next item") {
		t.Errorf("VO+A then fast forward: VoiceOver %+v, want %+v; results %q", got, want, res)
	}
	// Fast forward twice: each skips one more item.
	do(t, b, press("VO+Command+Home"))
	TakeAnnouncements(b)
	got, _ = run("VO+A", "VO+Shift+Y", "VO+Shift+Y")
	if n := len(got); n == 0 || got[n-1] != (said{"Three.", false}) || slices.ContainsFunc(got[:n-1], func(s said) bool { return !s.cut }) {
		t.Errorf("VO+A then fast forward twice: VoiceOver %+v, want all cut off but the last Three.", got)
	}
	// Rewind from Two.: the item before, One., then on to the end.
	do(t, b, press("VO+Command+Home"), press("VO+ArrowRight"))
	TakeAnnouncements(b)
	got, res = run("VO+A", "VO+Command+Shift+Y")
	want = []said{{"Two.", true}, {"Three.", true}, {"One.", false}, {"Two.", false}, {"Three.", false}}
	if !reflect.DeepEqual(got, want) || len(res) != 2 || !strings.Contains(res[1], "Rewind during Read All") {
		t.Errorf("VO+A then rewind: VoiceOver %+v, want %+v; results %q", got, want, res)
	}
	// VO+A cut off by Control in the same batch leaves the cursor on the item
	// it was reading, One.: VO+ArrowRight goes on to Two.
	do(t, b, press("VO+Command+Home"))
	TakeAnnouncements(b)
	got, _ = run("VO+A", "Control", "VO+ArrowRight")
	if n := len(got); n == 0 || got[n-1] != (said{"Two.", false}) {
		t.Errorf("VO+A, Control, VO+ArrowRight: VoiceOver %+v, want Two. last", got)
	}
	takePageKeys(t, b) // Control alone reaches the page, as it does in Chrome
	// The page isn't left scrolled to the last item: the first is on screen.
	tall := openAnnouncing(t, pageServer(t, `<!doctype html><title>Tall</title>`+strings.Repeat(`<p style="margin:40px">P.</p>`, 60)), "/")
	do(t, tall, press("VO+Command+Home"))
	TakeAnnouncements(tall)
	for _, d := range Perform(tall, []action.Action{press("VO+A"), press("Control")}) {
		if !d.Succeeded {
			t.Fatalf("%v failed: %s", d.Action.Type, *d.Reason)
		}
	}
	if y, err := tall.active.Evaluate(`() => window.scrollY`); err != nil || fmt.Sprint(y) != "0" {
		t.Errorf("VO+A, Control on a tall page: scrollY %v (%v), want 0", y, err)
	}
	// VO+A heard in full: the cursor ends on the last item, and VO+ArrowRight
	// in a later batch finds nothing after it.
	do(t, b, press("VO+Command+Home"))
	TakeAnnouncements(b)
	run("VO+A")
	if _, vo, _ := browseStep(t, b, press("VO+ArrowRight")); !slices.Contains(vo, "(sound: boundary)") {
		t.Errorf("VO+A then VO+ArrowRight in a later batch: VoiceOver %q, want (sound: boundary)", vo)
	}
	// Grouping set to ignore groups: the list is no stop, rewind still works.
	gsrv := pageServer(t, `<!doctype html><title>Feed</title>
<ul><li>One.</li><li>Two.</li></ul><p>Three.</p>`)
	g := openAnnouncing(t, gsrv, "/")
	SetVoiceOverGrouping(g, preset.VoiceOverGroupingIgnore)
	SetVoiceOverCommands(g, []preset.VoiceOverCommandAssignment{
		{Command: preset.VoiceOverRewindReadAllCommand, Input: preset.VoiceOverInputKey, Key: "VO+Command+Shift+Y"},
	})
	// Auto-speak reads the page on load, flat groups included: rewind in the same batch.
	SetVoiceOverAutoSpeak(g, true)
	var gres []string
	for _, d := range Perform(g, []action.Action{goTo(gsrv.URL), press("VO+Command+Shift+Y")}) {
		if d.Result != nil {
			gres = append(gres, *d.Result)
		}
	}
	SetVoiceOverAutoSpeak(g, false)
	var gsaid []string
	for _, a := range TakeAnnouncements(g) {
		if a.VoiceOver && !a.VoiceOverCutOff {
			gsaid = append(gsaid, a.Text)
		}
	}
	for _, r := range gres {
		if strings.Contains(r, "no longer in the page") {
			t.Errorf("rewind after auto-speak with groups ignored: results %q", gres)
		}
	}
	if i := slices.Index(gsaid, "bullet"); i < 0 || !slices.Contains(gsaid[i:], "One.") || gsaid[len(gsaid)-1] != "Three." {
		t.Errorf("rewind after auto-speak with groups ignored: speech %q, want bullet, One., 1 of 2, ... Three.", gsaid)
	}
	// After the batch, VoiceOver finished reading: nothing to fast forward.
	if nvda, vo, res := browseStep(t, b, press("VO+Shift+Y")); len(nvda) != 0 || len(vo) != 0 || len(res) != 1 || !strings.Contains(res[0], "wasn't reading") {
		t.Errorf("fast forward after the batch: NVDA %q, VoiceOver %q, results %q", nvda, vo, res)
	}
	// The Commands menu lists both pairs.
	_, vo, _ := browseStep(t, b, press("VO+H+H"))
	if len(vo) == 0 {
		t.Fatal("VO+H+H said nothing")
	}
	var items []string
	a := b.announcer
	a.mu.Lock()
	if m := a.vo.menu; m != nil {
		for _, l := range m.lists {
			for _, it := range l.items {
				items = append(items, l.name+": "+it.text)
			}
		}
	}
	a.mu.Unlock()
	browseStep(t, b, press("Escape"))
	for _, w := range []string{
		"Navigation: " + preset.VoiceOverMoveToNextSectionCommand, "Navigation: " + preset.VoiceOverMoveToPreviousSectionCommand,
		"Text: " + preset.VoiceOverFastForwardReadAllCommand + ", Control-Option-Shift-Y", "Text: " + preset.VoiceOverRewindReadAllCommand + ", Control-Option-Shift-Command-Y",
	} {
		if !slices.Contains(items, w) {
			t.Errorf("the Commands menu lacks %q", w)
		}
	}
	if got := takePageKeys(t, b); len(got) != 0 {
		t.Errorf("the page got %q, want nothing", got)
	}
}
