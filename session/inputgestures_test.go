package session

import (
	"maps"
	"reflect"
	"strings"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// NVDA's Input Gestures dialog (InputGesturesDialog): it opens on its tree,
// the first category selected; the filter narrows the tree to the scripts
// with every word typed, each category with its results; Add captures the
// next key that isn't a modifier, a menu offering its layout's id and all
// layouts'; a gesture the script has already opens "Gesture already
// assigned"; Delete removes a gesture; OK writes NVDASettings.Gestures,
// Cancel drops the changes; Reset to factory defaults empties the user's
// gestures at once.
func TestInputGesturesDialog(t *testing.T) {
	b := &Browser{}
	a := &announcer{nvda: nvdaOf(b)}
	a.last = &preset.FocusedElement{} // focus mode with an announced element: closing needs no page
	b.announcer = a
	said := func(from int) []string { return preset.NVDASaid(a.said[from:]) }
	// step presses k in the dialog (the capture first, as nvdaKey does) and
	// checks what NVDA says, when want isn't nil.
	step := func(k string, want ...string) string {
		t.Helper()
		from := len(a.said)
		result, ok := gesturesCapture(a, a.nvda, parseKey(k))
		if !ok {
			result = settingsPanelKeyPressed(a, &vbuf{}, parseKey(k))
		}
		if got := said(from); want != nil && !reflect.DeepEqual(got, want) {
			t.Errorf("%s: NVDA said %q, want %q", k, got, want)
		}
		return result
	}
	typeText := func(text string) {
		for _, c := range text {
			k := string(c)
			if c == ' ' {
				k = "Space"
			}
			step(k)
		}
	}
	open := func(want ...string) {
		t.Helper()
		from := len(a.said)
		if r := gesturesCommand(a, &vbuf{}); !strings.Contains(r, "opened its Input Gestures dialog") {
			t.Errorf("open: %q", r)
		}
		if got := said(from); !reflect.DeepEqual(got, want) {
			t.Errorf("open: NVDA said %q, want %q", got, want)
		}
	}
	dateTime := "If pressed once, reports the current time. If pressed twice, reports the current date"

	open("Input Gestures", "dialog", "tree view", "level 1", "Audio", "collapsed", "1 of 21")
	if got, want := settingsWindow(nil, a.nvda.settingsPanel).title, "Input Gestures"; got != want {
		t.Errorf("title %q, want %q", got, want)
	}
	step("ArrowDown", "Braille", "collapsed", "2 of 21", "level 1")
	step("ArrowRight", "expanded", "26 items")
	step("ArrowLeft", "collapsed")
	// A category: Add, Change and Remove are disabled (Tab passes them), and
	// its context menu has nothing.
	step("Tab", "Reset to factory defaults", "button", "Alt plus D")
	step("Shift+Tab", "tree view", "Braille", "collapsed", "2 of 21", "level 1")
	if got := step("Applications", []string{}...); !strings.Contains(got, "showed nothing") {
		t.Errorf("Applications on a category: %q", got)
	}
	step("Shift+Tab", "Filter by:", "edit", "Alt plus F", "blank")
	typeText("current date")
	step("Tab", "tree view", "System status (1 result)", "expanded", "1 of 1", "level 1")
	step("ArrowDown", "level 2", dateTime, "collapsed", "1 of 1")
	step("ArrowRight", "expanded", "1 item")
	step("ArrowDown", "level 3", "NVDA plus f 12 (keyboard, all layouts)", "1 of 1")
	step("Tab", "Change", "button", "Alt plus H")
	step("Shift+Tab", "tree view", "NVDA plus f 12 (keyboard, all layouts)", "1 of 1", "level 3")
	step("ArrowUp", "level 2", dateTime, "expanded", "1 of 1")

	// Add: the next key, but a modifier alone, is the gesture.
	step("Alt+a", "tree view", "level 3", "Enter input gesture:", "2 of 2")
	if got := step("Shift", []string{}...); !strings.Contains(got, "still waits") {
		t.Errorf("Shift alone: %q", got)
	}
	step("NVDA+Shift+j", "Context", "menu")
	step("ArrowDown", "NVDA plus shift plus j (desktop keyboard)")
	step("ArrowDown", "NVDA plus shift plus j (keyboard, all layouts)")
	step("Enter", "Input Gestures", "dialog", "tree view", "NVDA plus shift plus j (keyboard, all layouts)", "2 of 2", "level 3")
	// The same gesture again: NVDA refuses it, then waits for another.
	step("ArrowUp")
	step("ArrowUp", "level 2", dateTime, "expanded", "1 of 1")
	step("Alt+a", "tree view", "level 3", "Enter input gesture:", "3 of 3")
	step("NVDA+Shift+j", "Context", "menu")
	step("ArrowDown")
	step("ArrowDown")
	step("Enter", "Gesture already assigned", "dialog", "This gesture is already assigned to this script.", "OK", "button")
	step("Enter", "Input Gestures", "dialog", "tree view", "Enter input gesture:", "3 of 3", "level 3")
	// Escape is a gesture too; closing the menu takes its first id.
	step("Escape", "Context", "menu")
	step("Escape", "Input Gestures", "dialog", "tree view", "escape (desktop keyboard)", "3 of 3", "level 3")
	// Delete removes it: it was last, so its script is selected.
	step("Delete", "level 2", dateTime, "expanded", "1 of 1")

	// Cancel drops the gesture.
	step("Escape")
	if got := NVDASettings(b).Gestures; len(got) != 0 {
		t.Fatalf("Cancel wrote Gestures %v", got)
	}
	// Again, with OK: written as gestures.ini has it.
	open("Input Gestures", "dialog", "tree view", "level 1", "Audio", "collapsed", "1 of 21")
	step("Shift+Tab")
	typeText("current date")
	step("Tab")
	step("ArrowDown")
	step("Alt+a")
	step("NVDA+Shift+j")
	step("ArrowDown")
	step("ArrowDown")
	step("Enter")
	step("Tab", "Change", "button", "Alt plus H")
	step("Tab", "Remove", "button", "Alt plus R")
	step("Tab")
	step("Tab", "OK", "button")
	if got := step("Enter", []string{}...); !strings.Contains(got, "saved its Input Gestures dialog's changes") {
		t.Errorf("OK: %q", got)
	}
	if got, want := NVDASettings(b).Gestures, map[string]string{"kb:j+nvda+shift": "dateTime"}; !maps.Equal(got, want) {
		t.Fatalf("OK wrote Gestures %v, want %v", got, want)
	}
	p := preset.Blind()
	set := NVDASettings(b)
	p.NVDASettings = &set
	if err := preset.Validate(p); err != nil {
		t.Errorf("Gestures written don't validate: %v", err)
	}
	// The dialog lists it first under its script.
	open("Input Gestures", "dialog", "tree view", "level 1", "Audio", "collapsed", "1 of 21")
	for _, c := range a.nvda.settingsPanel.gestures.all {
		for _, s := range c.scripts {
			if s.script == "dateTime" {
				var ids []string
				for _, g := range s.gestures {
					ids = append(ids, g.id)
				}
				if want := []string{"kb:j+nvda+shift", "kb:f12+nvda"}; !reflect.DeepEqual(ids, want) {
					t.Errorf("dateTime's gestures %q, want %q", ids, want)
				}
			}
		}
	}
	// Removing a factory gesture unbinds it (None).
	step("Shift+Tab")
	typeText("current date")
	step("Tab")
	step("ArrowDown")
	step("ArrowRight")
	step("ArrowDown")
	step("ArrowDown", "NVDA plus f 12 (keyboard, all layouts)", "2 of 2", "level 3")
	step("Alt+r", "tree view", "level 2", dateTime, "expanded", "1 of 1")
	step("Tab")
	step("Tab")
	step("Tab", "OK", "button")
	step("Enter")
	if got, want := NVDASettings(b).Gestures, map[string]string{"kb:j+nvda+shift": "dateTime", "kb:f12+nvda": "None"}; !maps.Equal(got, want) {
		t.Fatalf("OK wrote Gestures %v, want %v", got, want)
	}
	// NVDA+Control+R keeps them: gestures.ini isn't nvda.ini.
	resetConfig(a.nvda, false)
	if got := NVDASettings(b).Gestures; len(got) != 2 {
		t.Errorf("NVDA+Control+R left Gestures %v", got)
	}

	// Reset to factory defaults: No keeps them, Yes empties them at once.
	open("Input Gestures", "dialog", "tree view", "level 1", "Audio", "collapsed", "1 of 21")
	step("Alt+d", "Reset gestures", "dialog", "Are you sure you want to reset all gestures to their factory defaults? All of your user defined gestures, whether previously set or defined during this session, will be lost. This cannot be undone.", "No", "button")
	step("Enter")
	if got := NVDASettings(b).Gestures; len(got) != 2 {
		t.Errorf("No reset Gestures to %v", got)
	}
	step("Alt+d")
	step("ArrowLeft", "Yes", "button")
	step("Enter", "Input Gestures", "dialog", "tree view", "Audio", "collapsed", "1 of 21", "level 1")
	if got := NVDASettings(b).Gestures; len(got) != 0 {
		t.Errorf("Yes left Gestures %v", got)
	}
	step("Escape")
	if got := NVDASettings(b).Gestures; len(got) != 0 {
		t.Errorf("Cancel after a reset brought Gestures back: %v", got)
	}
}

// The filter: every word, in any order, ignoring case; the categories
// collapsed, all expanded for 10 scripts or fewer.
func TestInputGesturesFilter(t *testing.T) {
	b := &Browser{}
	a := &announcer{nvda: nvdaOf(b)}
	b.announcer = a
	gd := newGesturesDialog(a)
	n := 0
	for _, c := range gd.all {
		n += len(c.scripts)
	}
	filterGestures(gd, "DATE current")
	if len(gd.filtered) != 1 || len(gd.filtered[0].scripts) != 1 || gd.filtered[0].scripts[0].script != "dateTime" || !gd.filtered[0].expanded {
		t.Fatalf("filtered on DATE current: %+v", gd.filtered)
	}
	if got, want := gestureCatName(gd, gd.filtered[0]), "System status (1 result)"; got != want {
		t.Errorf("category %q, want %q", got, want)
	}
	filterGestures(gd, "toggles")
	m := 0
	for _, c := range gd.filtered {
		m += len(c.scripts)
		if c.expanded {
			t.Errorf("%s expanded", c.name)
		}
	}
	if m <= 10 || m >= n {
		t.Errorf("toggles: %d of %d scripts", m, n)
	}
	filterGestures(gd, "")
	if gd.filterOn || len(gestureCats(gd)) != len(gd.all) {
		t.Error("an empty filter doesn't list everything")
	}
}

// Gestures as the dialog names them (_formatGesture, inputCore's
// getDisplayTextForGestureIdentifier).
func TestFormatGesture(t *testing.T) {
	for id, want := range map[string]string{
		"kb:f12+nvda":                  "NVDA+f12 (keyboard, all layouts)",
		"kb(laptop):control+l+nvda":    "NVDA+ctrl+l (laptop keyboard)",
		"kb(desktop):numpad7+shift":    "shift+numpad 7 (desktop keyboard)",
		"kb:tab":                       "tab (keyboard, all layouts)",
		"ts(object):2finger_flickdown": "2 finger flick down (Touch screen, object mode)",
		"ts:double_tap":                "double tap (Touch screen)",
		"ts(text):flickright":          "flick right (Touch screen, text mode)",
		"bk:dot1+dot2+space":           "space with dot 12 (braille keyboard)",
		"bk:dots":                      "any dots (braille keyboard)",
	} {
		if got := formatGesture(nil, id); got != want {
			t.Errorf("%s: %q, want %q", id, got, want)
		}
	}
}

// A key bound for the layout ("kb(desktop):…") wins over the same key bound
// for all layouts ("kb:…"), as scriptHandler._findScript walks the
// identifiers.
func TestBoundScriptLayoutFirst(t *testing.T) {
	st := &nvdaState{settings: preset.NVDADefaults()}
	st.settings.Gestures = map[string]string{"kb:alt+j+nvda": "toggleReportLinks", "kb(desktop):alt+j+nvda": "dateTime"}
	for range 50 {
		if got, ok := boundScript(st, parseKey("nvda+alt+j")); !ok || got != "dateTime" {
			t.Fatalf("desktop: %q, %v", got, ok)
		}
	}
	st.layout = preset.NVDAKeyboardLaptop
	if got, ok := boundScript(st, parseKey("nvda+alt+j")); !ok || got != "toggleReportLinks" {
		t.Fatalf("laptop: %q, %v", got, ok)
	}
	// Keys parseKey canonicalizes still resolve.
	st.settings.Gestures = map[string]string{"kb:control+shift++": "dateTime"}
	if got, ok := boundScript(st, parseKey("ctrl+shift++")); !ok || got != "dateTime" {
		t.Fatalf("plus: %q, %v", got, ok)
	}
}

// Removing a factory gesture from one script keeps another script's user
// binding of the key; adding a gesture that replaces a binding says so.
func TestCommitGesturesKeepsOtherBinding(t *testing.T) {
	st := &nvdaState{settings: preset.NVDADefaults()}
	st.settings.Gestures = map[string]string{"kb:h": "dateTime"}
	gd := &gesturesDialog{st: st, all: []*gestureCat{{scripts: []*gestureScript{
		{script: "nextHeading", removed: map[string]*gestureVM{"kb:h": {id: "kb:h"}}},
	}}}}
	user, dropped, _ := commitGestures(&settingsPanel{gestures: gd})
	if user["kb:h"] != "dateTime" || len(dropped) != 0 {
		t.Errorf("remove: %v, dropped %v", user, dropped)
	}
	gd.all[0].scripts = []*gestureScript{{name: "Report link", script: "toggleReportLinks", removed: map[string]*gestureVM{}, added: []*gestureVM{{id: "kb:h"}}}}
	user, dropped, _ = commitGestures(&settingsPanel{gestures: gd})
	if user["kb:h"] != "toggleReportLinks" || len(dropped) != 1 {
		t.Errorf("add: %v, dropped %v", user, dropped)
	}
}
