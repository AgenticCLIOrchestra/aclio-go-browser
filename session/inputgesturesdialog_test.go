package session

import (
	"reflect"
	"strings"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// NVDA's Input Gestures dialog over Gestures: its tree of categories,
// scripts and gestures, the filter (every word, in any order), Add (a
// pending "Enter input gesture:", the next key, the popup menu of its
// identifiers), the duplicate's "Gesture already assigned" message box,
// Change, Remove and Delete, OK writing Gestures and Cancel dropping it,
// Reset asking first and emptying Gestures at once; a script Gestures
// refuses stays unbindable, with validation's reason.
func TestInputGesturesDialog(t *testing.T) {
	b := &Browser{}
	a := &announcer{nvda: nvdaOf(b)}
	a.last = &preset.FocusedElement{} // focus mode with an announced element: closing needs no page
	s := preset.NVDADefaults()
	s.Gestures = map[string]string{"kb:nvda+alt+l": "toggleReportLinks", "kb:j": "nextArticle"}
	a.nvda.settings = s
	step := func(k string, want ...string) string {
		t.Helper()
		from := len(a.said)
		result, ok := gesturesCapture(a, parseKey(k))
		if !ok {
			result = settingsPanelKeyPressed(a, &vbuf{}, parseKey(k))
		}
		if got := preset.NVDASaid(a.said[from:]); want != nil && !reflect.DeepEqual(got, want) {
			t.Errorf("%s: NVDA said %q, want %q", k, got, want)
		}
		return result
	}
	open := func(want ...string) {
		t.Helper()
		from := len(a.said)
		openGesturesDialog(a)
		if got := preset.NVDASaid(a.said[from:]); !reflect.DeepEqual(got, want) {
			t.Errorf("open: NVDA said %q, want %q", got, want)
		}
	}
	open("Input Gestures", "dialog", "tree view", "level 1", "Braille", "collapsed", "1 of 15")
	d := a.nvda.settingsPanel
	if got := settingsWindow(nil, d).title; got != "Input Gestures" {
		t.Errorf("title %q", got)
	}
	var cats []string
	for _, c := range d.gestures.cats {
		cats = append(cats, c.name)
	}
	if want := []string{"Braille", "Browse mode", "Configuration", "Document formatting", "Input", "Magnifier", "Miscellaneous",
		"Mouse", "Object navigation", "Remote Access", "Speech", "System caret", "System focus", "Text review", "Tools"}; !reflect.DeepEqual(cats, want) {
		t.Errorf("categories %q, want %q", cats, want)
	}
	// A category takes no button: Tab passes Add, Change and Remove.
	step("Tab", "Reset to factory defaults", "button", "Alt plus D")
	step("Shift+Tab", "tree view", "Braille", "collapsed", "1 of 15", "level 1")
	step("ArrowDown", "Browse mode", "collapsed", "2 of 15", "level 1")
	step("ArrowRight", "expanded", "28 items")
	step("ArrowDown", "level 2", "moves to the next article", "collapsed", "1 of 28")
	step("ArrowRight", "expanded", "1 item")
	step("ArrowDown", "level 3", "j (keyboard, all layouts)", "1 of 1")
	step("ArrowLeft", "level 2", "moves to the next article", "expanded", "1 of 28")

	// The same key again: "Gesture already assigned", then the prompt is
	// back and the next key is taken.
	step("Alt+a", "tree view", "level 3", "Enter input gesture:", "2 of 2")
	if got := step("j", "j (desktop keyboard)"); !strings.Contains(got, "popup menu") {
		t.Errorf("j: %q", got)
	}
	step("ArrowDown", "j (keyboard, all layouts)")
	if got := step("Enter", "Gesture already assigned", "dialog", "This gesture is already assigned to this script.", "OK", "button"); !strings.Contains(got, "Gesture already assigned") {
		t.Errorf("duplicate: %q", got)
	}
	step("Enter", "Input Gestures", "dialog", "tree view", "Enter input gesture:", "2 of 2", "level 3")
	// The prompt takes any key, Escape too; Escape in the menu takes the
	// layout's identifier, which Gestures can't take.
	step("Escape", "escape (desktop keyboard)")
	if got := step("Escape", "Input Gestures", "dialog", "tree view", "level 2", "moves to the next article", "expanded", "1 of 28"); !strings.Contains(got, "only gestures for all keyboard layouts") {
		t.Errorf("layout's identifier: %q", got)
	}
	// A key another script has: refused (Gestures gives a key one script).
	step("Alt+a")
	step("NVDA+Alt+l")
	step("End", "NVDA plus alt plus l (keyboard, all layouts)")
	if got := step("Enter"); !strings.Contains(got, "toggleReportLinks") {
		t.Errorf("another script's key: %q", got)
	}
	// Shift+J, for all layouts: added after J.
	step("Alt+a")
	step("Shift+j", "shift plus j (desktop keyboard)")
	step("ArrowDown", "shift plus j (keyboard, all layouts)")
	step("Enter", "Input Gestures", "dialog", "tree view", "shift plus j (keyboard, all layouts)", "2 of 2", "level 3")
	// Change J to NVDA+Alt+J; Remove takes Shift+J off.
	step("ArrowUp", "j (keyboard, all layouts)", "1 of 2", "level 3")
	step("Alt+h", "tree view", "Enter input gesture:", "2 of 2", "level 3")
	step("NVDA+Alt+j")
	step("End")
	step("Enter", "Input Gestures", "dialog", "tree view", "NVDA plus alt plus j (keyboard, all layouts)", "2 of 2", "level 3")
	step("ArrowUp", "shift plus j (keyboard, all layouts)", "1 of 2", "level 3")
	// Delete leaves focus on the tree item at that place, its text changed:
	// NVDA says its new name.
	step("Delete", "NVDA plus alt plus j (keyboard, all layouts)")

	// The filter: every word, in any order, ignoring case; a category says
	// how many scripts it keeps, expanded when 10 or fewer are left.
	step("Alt+f", "Filter by:", "edit", "Alt plus F", "blank")
	for _, k := range []string{"L", "i", "n", "k", "s", "Space", "t", "o", "g", "g", "l", "e"} {
		step(k)
	}
	step("Tab", "tree view", "level 1", "Document formatting (1 result)", "expanded", "1 of 1")
	step("ArrowDown", "level 2", "Toggles on and off the reporting of links", "collapsed", "1 of 1")
	step("Tab", "Add", "button", "Alt plus A")
	if got := step("Enter"); !strings.Contains(got, "waits for a gesture") {
		t.Errorf("Add: %q", got)
	}
	// Tab is a key like any other while a gesture is awaited.
	step("Tab", "tab (desktop keyboard)")
	step("ArrowDown")
	step("Enter")
	// A script Gestures refuses: Add says why, and does nothing.
	for _, k := range []string{"m", "a", "g", "n", "i", "f"} {
		step("Alt+f")
		for range 30 {
			step("Backspace")
		}
		step(k)
	}
	gd := d.gestures
	gesturesFilter(gd, "magnifier mouse")
	if len(gesturesShown(gd)) != 1 || len(gesturesShown(gd)[0].scripts) != 1 || gesturesShown(gd)[0].scripts[0].info.Script != "toggleFollowMouse" {
		t.Fatalf("filter on \"magnifier mouse\": %+v", gesturesShown(gd))
	}
	gd.sel = gestureNode{cat: gesturesShown(gd)[0], script: gesturesShown(gd)[0].scripts[0], gesture: -1}
	if got := gesturesAdd(a, d); !strings.Contains(got, "isn't simulated (it is the magnifier's, which isn't simulated)") {
		t.Errorf("Add on toggleFollowMouse: %q", got)
	}
	if gd.pending != nil {
		t.Error("Add on a refused script awaits a gesture")
	}

	// OK writes Gestures: the bindings kept as they were written, the new
	// ones as the dialog writes them.
	if got := step("Enter"); !strings.Contains(got, "saved") {
		t.Errorf("OK: %q", got)
	}
	want := map[string]string{"kb:nvda+alt+l": "toggleReportLinks", "kb:tab": "toggleReportLinks", "kb:alt+nvda+j": "nextArticle"}
	if got := a.nvda.settings.Gestures; !reflect.DeepEqual(got, want) {
		t.Errorf("Gestures after OK: %v, want %v", got, want)
	}
	if err := preset.NVDAGesturesError(a.nvda.settings.Gestures); err != nil {
		t.Errorf("Gestures after OK: %v", err)
	}

	// Cancel drops what Remove did.
	openGesturesDialog(a)
	d = a.nvda.settingsPanel
	gd = d.gestures
	gesturesFilter(gd, "next article")
	gd.expanded = map[any]bool{gesturesShown(gd)[0]: true, gesturesShown(gd)[0].scripts[0]: true}
	gd.sel = gestureNode{cat: gesturesShown(gd)[0], script: gesturesShown(gd)[0].scripts[0], gesture: 0}
	step("Delete")
	step("Escape")
	if got := a.nvda.settings.Gestures; !reflect.DeepEqual(got, want) {
		t.Errorf("Gestures after Cancel: %v, want %v", got, want)
	}

	// Reset asks first (No the default); Yes empties Gestures at once,
	// whatever Cancel does after.
	openGesturesDialog(a)
	step("Alt+d", "Reset gestures", "dialog", strings.Join(strings.Fields(gesturesResetText), " "), "No", "button")
	step("Enter", "Input Gestures", "dialog", "Reset to factory defaults", "button", "Alt plus D")
	if a.nvda.settings.Gestures == nil {
		t.Error("No reset the gestures")
	}
	step("Alt+d")
	step("y", "Input Gestures", "dialog", "tree view", "Braille", "collapsed", "1 of 15", "level 1")
	if a.nvda.settings.Gestures != nil {
		t.Errorf("Gestures after Yes: %v", a.nvda.settings.Gestures)
	}
	step("Escape")
	if a.nvda.settings.Gestures != nil || a.nvda.settingsPanel != nil {
		t.Errorf("after Cancel: Gestures %v, dialog %v", a.nvda.settings.Gestures, a.nvda.settingsPanel)
	}
}

// The dialog's gesture names: "{main} ({source})", NVDA first, then the
// other modifiers and the key, by NVDA's key labels.
func TestInputGesturesDisplay(t *testing.T) {
	for id, want := range map[string]string{
		"kb:alt+nvda+l":           "NVDA+alt+l (keyboard, all layouts)",
		"kb(laptop):alt+nvda+l":   "NVDA+alt+l (laptop keyboard)",
		"kb:ctrl+shift+downarrow": "ctrl+shift+down arrow (keyboard, all layouts)",
		"kb:control+tab":          "ctrl+tab (keyboard, all layouts)",
		"j":                       "j (keyboard, all layouts)",
		"kb:numpadplus":           "numpad plus (keyboard, all layouts)",
	} {
		if got := gestureDisplay(nil, id); got != want {
			t.Errorf("gestureDisplay(%q) = %q, want %q", id, got, want)
		}
	}
}
