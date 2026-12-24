package session

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// The NVDA key's passed second press, Insert or NVDA, is captured as kb:insert,
// shown as "insert" (keyboardHandler.py l.340, mainKeyName).
func TestPassedNVDAKeyGestureCapture(t *testing.T) {
	b := &Browser{}
	a := &announcer{nvda: nvdaOf(b)}
	b.announcer = a
	a.last = &preset.FocusedElement{}
	s := preset.NVDADefaults()
	SetNVDASettings(b, &s)
	openGesturesDialog(a)
	for _, k := range []string{"Insert", "NVDA"} {
		d := b.nvda.settingsPanel
		d.gestures.capturing = true
		d.gestures.pending = &gestureScript{display: "x", script: "x"}
		gestureCaptured(a, parseKey(k), true)
		m := d.menu
		if m == nil || m.ids[1] != "kb:insert" || m.labels[1] != "insert (keyboard, all layouts)" {
			t.Errorf("%s: menu %+v", k, m)
		}
	}
}

// NVDA's Input Gestures dialog, with no page: the tree of the scripts a key
// can be given, its filter, Add (a key captured, then the menu of its ids),
// "Gesture already assigned", Delete, the context menu, OK saving to
// NVDASettings.Gestures (which NVDA+Control+R keeps), Reset to factory
// defaults, and Cancel.
func TestInputGesturesDialog(t *testing.T) {
	b := &Browser{}
	a := &announcer{nvda: nvdaOf(b)}
	b.announcer = a
	a.last = &preset.FocusedElement{} // focus mode with an announced element: closing needs no page
	s := preset.NVDADefaults()
	s.Gestures = map[string]string{"kb:NVDA+shift+j": "toggleReportLinks"}
	SetNVDASettings(b, &s)
	st := b.nvda
	said := func(from int) []string { return preset.NVDASaid(a.said[from:]) }
	step := func(k string, want ...string) string {
		t.Helper()
		from := len(a.said)
		result := settingsPanelKeyPressed(a, &vbuf{}, parseKey(k))
		if got := said(from); want != nil && !reflect.DeepEqual(got, want) {
			t.Errorf("%s: NVDA said %q, want %q (%s)", k, got, want, result)
		}
		return result
	}
	capture := func(k string, want ...string) string {
		t.Helper()
		if !gesturesCapturing(st) {
			t.Fatalf("%s: the dialog isn't waiting for a key", k)
		}
		from := len(a.said)
		result := gestureCaptured(a, parseKey(k), false)
		if got := said(from); want != nil && !reflect.DeepEqual(got, want) {
			t.Errorf("capture %s: NVDA said %q, want %q", k, got, want)
		}
		return result
	}

	from := len(a.said)
	openGesturesDialog(a)
	if got, want := said(from), []string{"Input Gestures", "dialog", "tree view", "level 1", "Braille", "collapsed", "1 of 14"}; !reflect.DeepEqual(got, want) {
		t.Errorf("open: NVDA said %q, want %q", got, want)
	}
	if got := settingsWindow(nil, st.settingsPanel).title; got != "Input Gestures" {
		t.Errorf("title %q", got)
	}
	// The categories, sorted; the user's gesture under its script.
	var cats []string
	for _, c := range st.settingsPanel.gestures.all {
		cats = append(cats, c.name)
	}
	if want := []string{"Braille", "Browse mode", "Configuration", "Document formatting", "Emulated system keyboard keys", "Input", "Miscellaneous", "Mouse", "Object navigation",
		"Speech", "System caret", "System focus", "Text review", "Tools"}; !reflect.DeepEqual(cats, want) {
		t.Errorf("categories %q, want %q", cats, want)
	}
	// The braille display's routing scripts under Braille, the braille
	// keyboard's modifier toggles under Emulated system keyboard keys
	// (SCRCAT_KBEMU), by their descriptions.
	listed := func(cat string) []string {
		var out []string
		for _, c := range st.settingsPanel.gestures.all {
			if c.name == cat {
				for _, s := range c.scripts {
					out = append(out, s.display)
				}
			}
		}
		return out
	}
	for _, want := range []string{"Reports formatting info for the text under this braille cell", "Selects the text from the first up to the last braille cell"} {
		if got := listed("Braille"); !slices.Contains(got, want) {
			t.Errorf("Braille lists %q, without %q", got, want)
		}
	}
	if got := listed("Emulated system keyboard keys"); len(got) != 11 || got[0] != "Virtually toggles the alt and shift keys to emulate a keyboard shortcut with braille input" ||
		!slices.Contains(got, "Virtually toggles the left windows key to emulate a keyboard shortcut with braille input") {
		t.Errorf("Emulated system keyboard keys lists %q", got)
	}
	step("ArrowDown", "Browse mode", "collapsed", "2 of 14", "level 1")
	step("ArrowDown", "Configuration", "collapsed", "3 of 14", "level 1")
	step("ArrowDown", "Document formatting", "collapsed", "4 of 14", "level 1")
	step("ArrowRight", "expanded")
	step("ArrowDown")
	// A category's context menu is empty: nothing pops up.
	step("ArrowLeft", "level 1", "Document formatting", "expanded", "4 of 14")
	if got := step("Applications", []string{}...); !strings.Contains(got, "empty") {
		t.Errorf("a category's context menu: %q", got)
	}
	// Type-ahead (the tree view's incremental search) among the items
	// shown, on their text: "s" the next item starting with s, "s" again
	// the one after, letters typed together (one batch) extending the
	// search; with no match the tree beeps. Page Up / Page Down move by a
	// page of the items shown, clamped at either end.
	step("s", "Speech", "collapsed", "10 of 14", "level 1")
	step("s", "System caret", "collapsed", "11 of 14", "level 1")
	a.nvda.typingBurst = true
	if got := step("y", []string{}...); !strings.Contains(got, "stays selected") {
		t.Errorf("sy: %q", got)
	}
	a.nvda.typingBurst = false
	if got := step("q", []string{}...); !strings.Contains(got, "beeped") {
		t.Errorf("q: %q", got)
	}
	step("d", "Document formatting", "expanded", "4 of 14", "level 1")
	step("t", "level 2", "Toggles on and off reporting if clickable", "6 of 35")
	step("t", "Toggles on and off the ignoring of blank lines for line indentation reporting", "7 of 35", "level 2")
	step("Home", "level 1", "Braille", "collapsed", "1 of 14")
	step("PageDown", "level 2", "Toggles on and off the ignoring of blank lines for line indentation reporting", "7 of 35")
	step("PageDown", "Toggles on and off the reporting of graphics", "17 of 35", "level 2")
	step("PageUp", "Toggles on and off the ignoring of blank lines for line indentation reporting", "7 of 35", "level 2")
	step("End", "level 1", "Tools", "collapsed", "14 of 14")
	if got := step("PageDown", []string{}...); !strings.Contains(got, "no more items") {
		t.Errorf("PageDown at the bottom: %q", got)
	}
	step("PageUp", "level 2", "Toggles reporting spelling or grammar errors in braille", "35 of 35")
	step("Home", "level 1", "Braille", "collapsed", "1 of 14")
	if got := step("PageUp", []string{}...); !strings.Contains(got, "no more items") {
		t.Errorf("PageUp at the top: %q", got)
	}
	step("d", "Document formatting", "expanded", "4 of 14", "level 1")

	// The filter: an AND of words, ignoring case; 10 or fewer scripts, so
	// the categories are expanded.
	step("Alt+f", "Filter by:", "edit", "Alt plus F", "blank")
	for _, k := range []string{"N", "e", "x", "t", "Space", "a", "r", "t"} {
		step(k)
	}
	step("Tab", "tree view", "Browse mode (1 result)", "expanded", "1 of 1", "level 1")
	step("ArrowDown", "level 2", "moves to the next article", "1 of 1")
	step("Tab", "Add", "button", "Alt plus A")
	if got := step("Enter", "tree view", "level 3", "Enter input gesture:", "1 of 1"); !strings.Contains(got, "next key") {
		t.Errorf("Add: %q", got)
	}
	// While a key is awaited, Add, Change and Remove are disabled.
	if order := panelTabOrder(st.settingsPanel); len(order) != 5 {
		t.Errorf("tab order while a key is awaited: %v", order)
	}
	capture("j", "context", "menu")
	step("ArrowDown", "j (desktop keyboard)")
	step("ArrowDown", "j (keyboard, all layouts)")
	step("Enter", "Input Gestures", "dialog", "tree view", "j (keyboard, all layouts)", "1 of 1", "level 3")
	// The same key again: "Gesture already assigned", then the wait again.
	step("ArrowLeft", "level 2", "moves to the next article", "expanded", "1 of 1")
	step("Alt+a")
	capture("j")
	step("ArrowUp", "j (keyboard, all layouts)")
	if got := step("Enter", "Gesture already assigned", "dialog", "This gesture is already assigned to this script.", "OK", "button"); !strings.Contains(got, "Gesture already assigned") {
		t.Errorf("same key: %q", got)
	}
	step("Enter", "Input Gestures", "dialog", "tree view", "Enter input gesture:", "2 of 2", "level 3")
	// Escape in the ids' menu takes the first, the layout's.
	capture("Shift+J")
	step("Escape", "Input Gestures", "dialog", "tree view", "shift plus j (desktop keyboard)", "2 of 2", "level 3")
	// Delete removes it, the one before then selected.
	step("Delete", "j (keyboard, all layouts)", "1 of 1", "level 3")
	// The context menu: Escape closes it.
	step("Enter", "context", "menu")
	step("ArrowDown", "Change", "h")
	step("Escape", "Input Gestures", "dialog", "tree view", "j (keyboard, all layouts)", "1 of 1", "level 3")

	// OK (Enter in the filter) saves: kb:j runs nextArticle.
	step("Shift+Tab")
	if got := step("Enter"); !strings.Contains(got, "saved") || st.settingsPanel != nil {
		t.Fatalf("OK: %q", got)
	}
	want := map[string]string{"kb:NVDA+shift+j": "toggleReportLinks", "kb:j": "nextArticle"}
	if got := NVDASettings(b).Gestures; !reflect.DeepEqual(got, want) {
		t.Errorf("gestures after OK: %v, want %v", got, want)
	}
	if script, ok := boundScript(st, parseKey("j")); !ok || script != "nextArticle" {
		t.Errorf("j: %q, %v", script, ok)
	}
	// NVDA+Control+R keeps them: gestures.ini isn't nvda.ini.
	resetConfig(st, false)
	if got := NVDASettings(b).Gestures; !reflect.DeepEqual(got, want) {
		t.Errorf("gestures after revert: %v, want %v", got, want)
	}

	// The dialog lists them as NVDA normalizes them; a layout's gesture
	// works in that layout only. Change replaces one.
	openGesturesDialog(a)
	gd := st.settingsPanel.gestures
	if got := gd.all[3].scripts; len(got) == 0 {
		t.Fatal("no Document formatting scripts")
	}
	found := false
	for _, sc := range gd.all[3].scripts {
		if sc.script == "toggleReportLinks" {
			found = reflect.DeepEqual(sc.gestures, []string{"kb:j+nvda+shift"})
		}
	}
	if !found {
		t.Error("toggleReportLinks doesn't list kb:j+nvda+shift")
	}
	step("Alt+f")
	for _, k := range []string{"l", "i", "n", "k", "s", "Space", "o", "f"} {
		step(k)
	}
	step("Tab", "tree view", "Document formatting (1 result)", "expanded", "1 of 1", "level 1")
	step("ArrowDown", "level 2", "Toggles on and off the reporting of links", "collapsed", "1 of 1")
	step("ArrowRight", "expanded")
	step("ArrowDown", "level 3", "NVDA plus shift plus j (keyboard, all layouts)", "1 of 1")
	step("Applications", "context", "menu")
	step("h", "Input Gestures", "dialog", "tree view", "Enter input gesture:", "1 of 1", "level 3")
	capture("NVDA+Alt+L")
	step("Escape", "Input Gestures", "dialog", "tree view", "NVDA plus alt plus l (desktop keyboard)", "1 of 1", "level 3")
	step("Shift+Tab")
	step("Enter")
	want = map[string]string{"kb(desktop):alt+l+nvda": "toggleReportLinks", "kb:j": "nextArticle"}
	if got := NVDASettings(b).Gestures; !reflect.DeepEqual(got, want) {
		t.Errorf("gestures after Change: %v, want %v", got, want)
	}
	if script, ok := boundScript(st, parseKey("NVDA+alt+l")); !ok || script != "toggleReportLinks" {
		t.Errorf("NVDA+Alt+L in the desktop layout: %q, %v", script, ok)
	}
	st.layout = preset.NVDAKeyboardLaptop
	if script, ok := boundScript(st, parseKey("NVDA+alt+l")); ok {
		t.Errorf("NVDA+Alt+L in the laptop layout: %q", script)
	}
	st.layout = ""

	// Reset to factory defaults asks first (No the default), then clears
	// and saves at once; Cancel doesn't bring them back.
	openGesturesDialog(a)
	step("Alt+d", "Reset gestures", "dialog", strings.Join(strings.Fields(gestureResetAsk), " "), "No", "button")
	step("Enter", "Input Gestures", "dialog", "Reset to factory defaults", "button", "Alt plus D")
	if NVDASettings(b).Gestures == nil {
		t.Error("No reset the gestures")
	}
	step("Alt+d")
	step("Tab", "Yes", "button")
	step("Enter")
	if got := NVDASettings(b).Gestures; got != nil {
		t.Errorf("gestures after Reset: %v", got)
	}
	step("Escape")
	if st.settingsPanel != nil || NVDASettings(b).Gestures != nil {
		t.Errorf("after Cancel: dialog %v, gestures %v", st.settingsPanel, NVDASettings(b).Gestures)
	}

	// Alt+F4 (WM_CLOSE) is as Escape: the "Reset gestures" box, a Yes/No
	// message box with no Cancel, has no fallback action, so it stays
	// (MessageDialog._onCloseEvent vetoes the close) as it does on Escape;
	// in the dialog it is Cancel (wxDialog's close handler), dropping the
	// gesture just added.
	openGesturesDialog(a)
	step("Alt+f")
	for _, k := range []string{"N", "e", "x", "t", "Space", "a", "r", "t"} {
		step(k)
	}
	step("Tab")
	step("ArrowDown", "level 2", "moves to the next article", "1 of 1")
	step("Alt+a")
	capture("j", "context", "menu")
	step("Enter", "Input Gestures", "dialog", "tree view", "j (desktop keyboard)", "1 of 1", "level 3")
	step("Alt+d", "Reset gestures", "dialog", strings.Join(strings.Fields(gestureResetAsk), " "), "No", "button")
	esc := step("Escape", []string{}...)
	if got := step("Alt+F4", []string{}...); got != esc || st.settingsPanel == nil || st.settingsPanel.msg == nil {
		t.Errorf("Alt+F4 in the Reset gestures box: %q, want %q as Escape, the box still open", got, esc)
	}
	step("Enter", "Input Gestures", "dialog", "Reset to factory defaults", "button", "Alt plus D")
	if got := step("Alt+F4"); st.settingsPanel != nil || NVDASettings(b).Gestures != nil || !strings.Contains(got, "Cancel") {
		t.Errorf("Alt+F4 in the dialog: %q, dialog %v, gestures %v", got, st.settingsPanel, NVDASettings(b).Gestures)
	}
}
