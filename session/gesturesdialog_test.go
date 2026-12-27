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
	if got, want := said(from), []string{"Input Gestures", "dialog", "tree view", "level 1", "Audio", "collapsed", "1 of 18"}; !reflect.DeepEqual(got, want) {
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
	if want := []string{"Audio", "Braille", "Browse mode", "Configuration", "Configuration profiles", "Document formatting", "Emulated system keyboard keys", "Input",
		"Math navigation", "Miscellaneous", "Mouse", "Object navigation", "Speech", "System caret", "System focus", "System status", "Text review", "Tools"}; !reflect.DeepEqual(cats, want) {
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
	step("ArrowDown", "Braille", "collapsed", "2 of 18", "level 1")
	step("ArrowDown", "Browse mode", "collapsed", "3 of 18", "level 1")
	step("d", "Document formatting", "collapsed", "6 of 18", "level 1")
	step("ArrowRight", "expanded")
	step("ArrowDown")
	// A category's context menu is empty: nothing pops up.
	step("ArrowLeft", "level 1", "Document formatting", "expanded", "6 of 18")
	if got := step("Applications", []string{}...); !strings.Contains(got, "empty") {
		t.Errorf("a category's context menu: %q", got)
	}
	// Type-ahead (the tree view's incremental search) among the items
	// shown, on their text: "s" the next item starting with s, "s" again
	// the one after, letters typed together (one batch) extending the
	// search; with no match the tree beeps. Page Up / Page Down move by a
	// page of the items shown, clamped at either end.
	step("s", "Speech", "collapsed", "13 of 18", "level 1")
	step("s", "System caret", "collapsed", "14 of 18", "level 1")
	a.nvda.typingBurst = true
	if got := step("y", []string{}...); !strings.Contains(got, "stays selected") {
		t.Errorf("sy: %q", got)
	}
	a.nvda.typingBurst = false
	if got := step("q", []string{}...); !strings.Contains(got, "beeped") {
		t.Errorf("q: %q", got)
	}
	step("d", "Document formatting", "expanded", "6 of 18", "level 1")
	step("t", "level 2", "Toggles on and off reporting if clickable", "6 of 35")
	step("t", "Toggles on and off the ignoring of blank lines for line indentation reporting", "7 of 35", "level 2")
	step("Home", "level 1", "Audio", "collapsed", "1 of 18")
	step("PageDown", "level 2", "Cycles through the cell border reporting settings", "5 of 35")
	step("PageDown", "Toggles on and off the reporting of font size changes", "15 of 35", "level 2")
	step("PageUp", "Cycles through the cell border reporting settings", "5 of 35", "level 2")
	step("End", "level 1", "Tools", "collapsed", "18 of 18")
	if got := step("PageDown", []string{}...); !strings.Contains(got, "no more items") {
		t.Errorf("PageDown at the bottom: %q", got)
	}
	step("PageUp", "Input", "collapsed", "8 of 18", "level 1")
	step("Home", "Audio", "collapsed", "1 of 18", "level 1")
	if got := step("PageUp", []string{}...); !strings.Contains(got, "no more items") {
		t.Errorf("PageUp at the top: %q", got)
	}
	step("d", "Document formatting", "expanded", "6 of 18", "level 1")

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
	found := false
	for _, c := range gd.all {
		for _, sc := range c.scripts {
			if sc.script == "toggleReportLinks" {
				found = c.name == "Document formatting" && reflect.DeepEqual(sc.gestures, []string{"kb:j+nvda+shift"})
			}
		}
	}
	if !found {
		t.Error("toggleReportLinks doesn't list kb:j+nvda+shift")
	}
	step("Alt+f")
	// ("links of" would keep browse mode's "skips … past a block of links".)
	for _, k := range []string{"l", "i", "n", "k", "s", "Space", "r", "e", "p"} {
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

// NVDA's default-bound commands in the Input Gestures dialog: listed under
// their categories with their default gestures, their descriptions those
// input help gives; removing a default saves it as "None" (OK), adding it
// back drops the "None"; toggleIncludeLayoutTables and activateLongDesc are
// listed, with none.
func TestInputGesturesDialogDefaults(t *testing.T) {
	for _, s := range preset.NVDABoundScripts() {
		if got := boundScriptDoc(nil, s); got != s.Doc {
			t.Errorf("%s: input help says %q, preset has %q", s.Script, got, s.Doc)
		}
		if cat, _ := preset.NVDAScriptCategory(s.Script); cat == "" || cat != s.Category {
			t.Errorf("%s: category %q", s.Script, cat)
		}
	}
	b := &Browser{}
	a := &announcer{nvda: nvdaOf(b)}
	b.announcer = a
	a.last = &preset.FocusedElement{}
	s := preset.NVDADefaults()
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
	script := func(name string) (string, *gestureScript) {
		for _, c := range st.settingsPanel.gestures.all {
			for _, sc := range c.scripts {
				if sc.script == name {
					return c.name, sc
				}
			}
		}
		return "", nil
	}
	openGesturesDialog(a)
	for name, want := range map[string][]string{
		"elementsList":                   {"kb:f7+nvda"},
		"activatePosition":               {"kb:enter", "kb:numpadenter", "kb:space"},
		"nextHeading":                    {"kb:h"},
		"previousHeading2":               {"kb:2+shift"},
		"nextRow":                        {"kb:alt+control+downarrow"},
		"toggleVirtualBufferPassThrough": {"kb:nvda+space"},
		"dateTime":                       {"kb:f12+nvda"},
		preset.NVDALayoutTablesScript:    nil,
		preset.NVDALongDescScript:        nil,
	} {
		cat, sc := script(name)
		if sc == nil {
			t.Errorf("%s isn't listed", name)
			continue
		}
		if !reflect.DeepEqual(sc.gestures, want) {
			t.Errorf("%s: gestures %q, want %q", name, sc.gestures, want)
		}
		if b, _ := preset.NVDABoundScriptOf(name); cat != b.Category {
			t.Errorf("%s under %q, want %q", name, cat, b.Category)
		}
	}
	if cat, sc := script(preset.NVDALayoutTablesScript); cat != "Browse mode" || sc.display != "Toggles on and off the inclusion of layout tables in browse mode" {
		t.Errorf("toggleIncludeLayoutTables: %q under %q", sc.display, cat)
	}
	if cat, sc := script(preset.NVDALongDescScript); cat != "Browse mode" || sc.display != "Shows the long description at this position if one is found." {
		t.Errorf("activateLongDesc: %q under %q", sc.display, cat)
	}
	if cat, _ := script("dateTime"); cat != "System status" {
		t.Errorf("dateTime under %q", cat)
	}
	// Remove NVDA+F7 from the Elements List: saved as "None".
	step("Alt+f")
	for _, k := range []string{"L", "i", "s", "t", "s", "Space", "v", "a", "r"} {
		step(k)
	}
	step("Tab", "tree view", "Browse mode (1 result)", "expanded", "1 of 1", "level 1")
	step("ArrowDown", "level 2", "Lists various types of elements in this document", "collapsed", "1 of 1")
	step("ArrowRight", "expanded")
	step("ArrowDown", "level 3", "NVDA plus f 7 (keyboard, all layouts)", "1 of 1")
	step("Delete", "level 2", "Lists various types of elements in this document", "1 of 1")
	step("Shift+Tab")
	step("Enter")
	if got, want := NVDASettings(b).Gestures, map[string]string{"kb:f7+nvda": "None"}; !reflect.DeepEqual(got, want) {
		t.Errorf("after removing NVDA+F7: %v, want %v", got, want)
	}
	if got, ok := boundScript(st, parseKey("NVDA+F7")); !ok || got != preset.NVDAUnbind {
		t.Errorf("NVDA+F7: %q, %v", got, ok)
	}
	// Listed without it; adding it back drops the "None".
	openGesturesDialog(a)
	if _, sc := script("elementsList"); len(sc.gestures) != 0 {
		t.Errorf("elementsList after removing NVDA+F7: %q", sc.gestures)
	}
	step("Alt+f")
	for _, k := range []string{"L", "i", "s", "t", "s", "Space", "v", "a", "r"} {
		step(k)
	}
	step("Tab")
	step("ArrowDown")
	step("Alt+a")
	gestureCaptured(a, parseKey("NVDA+F7"), false)
	step("ArrowDown")
	step("ArrowDown", "NVDA plus f 7 (keyboard, all layouts)")
	step("Enter")
	step("Shift+Tab")
	step("Shift+Tab")
	step("Shift+Tab")
	step("Enter")
	if got := NVDASettings(b).Gestures; got != nil {
		t.Errorf("after adding NVDA+F7 back: %v, want none", got)
	}
}

// A default gesture is read as the key nvdaKey's commands compare, cased as
// Playwright names it, so a key bound to its script runs as that key does.
func TestInputGesturesDialogDefaultKeys(t *testing.T) {
	for g, want := range map[string]key{
		"kb:NVDA+f7":                     {base: "F7", nvda: true},
		"kb:NVDA+shift+space":            {base: "Space", nvda: true, shift: true},
		"kb:control+alt+downArrow":       {base: "ArrowDown", ctrl: true, alt: true},
		"kb:control+alt+pageUp":          {base: "PageUp", ctrl: true, alt: true},
		"kb:NVDA+control+alt+rightArrow": {base: "ArrowRight", nvda: true, ctrl: true, alt: true},
		"kb:enter":                       {base: "Enter"},
		"kb:NVDA+tab":                    {base: "Tab", nvda: true},
		"kb:NVDA+control+escape":         {base: "Escape", nvda: true, ctrl: true},
		"kb:NVDA+alt+home":               {base: "Home", nvda: true, alt: true},
		"kb:h":                           {base: "h"},
	} {
		got := defaultGestureKey(g)
		if got.base != want.base || got.nvda != want.nvda || got.ctrl != want.ctrl || got.alt != want.alt || got.shift != want.shift {
			t.Errorf("%s: %+v, want %+v", g, got, want)
		}
	}
	for _, s := range preset.NVDABoundScripts() {
		if len(s.Gestures) > 0 && gestureID(defaultGestureKey(s.Gestures[0])) != gestureID(gestureKey(s.Gestures[0])) {
			t.Errorf("%s: %s read as %q", s.Script, s.Gestures[0], gestureID(defaultGestureKey(s.Gestures[0])))
		}
	}
}

// A user gesture hides the key's default in its own class only; removing a
// default whose key binds another script isn't saved, so it is refused.
func TestInputGesturesDialogSameKey(t *testing.T) {
	find := func(cats []*gestureCat, name string) *gestureScript {
		for _, c := range cats {
			for _, s := range c.scripts {
				if s.script == name {
					return s
				}
			}
		}
		return nil
	}
	cats := gestureCats(nil, map[string]string{"kb:h": "nextLink"})
	if got := find(cats, "nextHeading").gestures; len(got) != 0 {
		t.Errorf("nextHeading lists %q with H bound to nextLink", got)
	}
	if got := find(cats, "nextLink").gestures; !reflect.DeepEqual(got, []string{"kb:h", "kb:k"}) {
		t.Errorf("nextLink lists %q", got)
	}
	cats = gestureCats(nil, map[string]string{"kb:h": "dateTime"})
	if got := find(cats, "nextHeading").gestures; !reflect.DeepEqual(got, []string{"kb:h"}) {
		t.Errorf("nextHeading lists %q with H bound to a globalCommands script", got)
	}

	st := &nvdaState{settings: preset.NVDASettings{Gestures: map[string]string{"kb:nvda+f7": "dateTime"}}}
	gd := &gesturesDialog{all: gestureCats(nil, st.settings.Gestures)}
	el := find(gd.all, "elementsList")
	if !reflect.DeepEqual(el.gestures, []string{"kb:f7+nvda"}) {
		t.Fatalf("elementsList lists %q", el.gestures)
	}
	if msg := removalBlocked(st, gd, el, "kb:f7+nvda"); msg == "" {
		t.Error("removing NVDA+F7 from the Elements List with it bound to dateTime wasn't refused")
	}
	st.settings.Gestures = nil
	if msg := removalBlocked(st, gd, el, "kb:f7+nvda"); msg != "" {
		t.Errorf("plain removal refused: %s", msg)
	}
	el.removed = []string{"kb:f7+nvda"}
	if msg := addBlocked(st, gd, find(gd.all, "dateTime"), "kb:f7+nvda"); msg == "" {
		t.Error("giving a removed default key to a globalCommands script wasn't refused")
	}
	el.removed = nil
	st.settings.Gestures = map[string]string{"kb:nvda+f7": preset.NVDAUnbind}
	gd = &gesturesDialog{all: gestureCats(nil, st.settings.Gestures)}
	if msg := addBlocked(st, gd, find(gd.all, "dateTime"), "kb:f7+nvda"); msg == "" {
		t.Error("giving a key saved as None to a globalCommands script wasn't refused")
	}
}
