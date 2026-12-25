package session

import (
	"reflect"
	"strings"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
)

// NVDA's Input Gestures dialog, from its menu (Preferences > Input
// gestures...): J bound to nextArticle as a blind user binds it (the
// filter, the tree, Add, the key, the menu of its ids), OK saving it; J then
// moves by article in browse mode, and NVDA+Control+R keeps it. The page
// gets none of the dialog's keys, and VoiceOver hears none of it.
func TestE2EInputGesturesDialog(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/blank")
	do(t, b, js(`document.body.innerHTML = '<h1>Top</h1>'
		+ '<div role="article"><p>First news line</p><p>Second news line</p></div>'
		+ '<p>The end</p>';
		window.keys = []; addEventListener('keydown', (e) => window.keys.push(e.key), true)`))
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"))
	step := func(key string, want ...string) string {
		t.Helper()
		nvda, vo, results := browseStep(t, b, press(key))
		if len(vo) != 0 {
			t.Errorf("%s: VoiceOver heard %q", key, vo)
		}
		if want != nil && !reflect.DeepEqual(nvda, want) {
			t.Errorf("%s: NVDA %q, want %q", key, nvda, want)
		}
		if len(results) != 1 {
			t.Fatalf("%s: results %q", key, results)
		}
		return results[0]
	}
	// J isn't bound: it moves nowhere by article.
	if nvda, _, _ := browseStep(t, b, press("j")); len(nvda) > 0 && nvda[0] == "First news line" {
		t.Errorf("j before binding: NVDA %q", nvda)
	}
	browseStep(t, b, press("Control+Home"))
	b.active.Evaluate(`() => window.keys.splice(0)`)

	// The menu's Preferences > Input gestures...: focus on the tree.
	step("NVDA+n")
	step("p")
	step("n", "Input Gestures", "dialog", "tree view", "level 1", "Audio", "collapsed", "1 of 18")
	// Page Down moves by a page of the items shown, and typing selects the
	// next item starting with it, each read as the arrows read it.
	step("PageDown", "Mouse", "collapsed", "11 of 18", "level 1")
	step("s", "Speech", "collapsed", "13 of 18", "level 1")
	step("Home", "Audio", "collapsed", "1 of 18", "level 1")
	// The filter finds the script; Add waits for a key.
	step("Alt+f", "Filter by:", "edit", "Alt plus F", "blank")
	for _, k := range []string{"n", "e", "x", "t", "Space", "a", "r", "t"} {
		step(k)
	}
	step("Tab", "tree view", "Browse mode (1 result)", "expanded", "1 of 1", "level 1")
	step("ArrowDown", "level 2", "moves to the next article", "1 of 1")
	step("Alt+a", "tree view", "level 3", "Enter input gesture:", "1 of 1")
	if got := step("j", "context", "menu"); !strings.Contains(got, "kb:j") {
		t.Errorf("j captured: %q", got)
	}
	step("ArrowDown", "j (desktop keyboard)")
	step("ArrowDown", "j (keyboard, all layouts)")
	step("Enter", "Input Gestures", "dialog", "tree view", "j (keyboard, all layouts)", "1 of 1", "level 3")
	// The tree's context menu on the new gesture: Change and Remove.
	// Escape closes it, nothing changed; its R removes the gesture, and
	// the context menu of the script then has Add.
	step("ContextMenu", "context", "menu")
	step("ArrowDown", "Change", "h")
	step("ArrowDown", "Remove", "R")
	step("Escape", "Input Gestures", "dialog", "tree view", "j (keyboard, all layouts)", "1 of 1", "level 3")
	if got := step("Shift+F10", "context", "menu"); !strings.Contains(got, "Change, Remove") {
		t.Errorf("a gesture's context menu: %q", got)
	}
	step("r", "Input Gestures", "dialog", "tree view", "level 2", "moves to the next article", "1 of 1")
	if got := step("ContextMenu", "context", "menu"); !strings.Contains(got, "items: Add;") {
		t.Errorf("a script's context menu: %q", got)
	}
	step("a", "Input Gestures", "dialog", "tree view", "level 3", "Enter input gesture:", "1 of 1")
	step("j", "context", "menu")
	step("End", "j (keyboard, all layouts)")
	step("Enter", "Input Gestures", "dialog", "tree view", "j (keyboard, all layouts)", "1 of 1", "level 3")
	// OK (Enter in the filter) saves it.
	step("Shift+Tab")
	if got := step("Enter"); !strings.Contains(got, "saved") || b.nvda.settingsPanel != nil {
		t.Fatalf("OK: %q", got)
	}
	if got, want := NVDASettings(b).Gestures, map[string]string{"kb:j": "nextArticle"}; !reflect.DeepEqual(got, want) {
		t.Errorf("gestures after OK: %v, want %v", got, want)
	}
	if v, err := b.active.Evaluate(`() => window.keys.join(",")`); err != nil || v != "" {
		t.Errorf("the page got %v (%v), want no key", v, err)
	}

	// J moves by article in browse mode, as a preset's binding does.
	browseStep(t, b, press("Control+Home"))
	step("j", "First news line", "Second news line")
	step("j", "no next article")
	// NVDA+Control+R reloads gestures.ini as it is: J keeps its script.
	step("NVDA+Control+r")
	browseStep(t, b, press("Control+Home"))
	step("j", "First news line", "Second news line")

	// Alt+F4: while the dialog waits for a gesture, NVDA captures it as any
	// key (captureFunc has every key first); in the dialog it is Cancel, as
	// Escape (wxDialog's close handler), dropping that new gesture, NVDA
	// back in the document. The page gets neither.
	b.active.Evaluate(`() => window.keys.splice(0)`)
	step("NVDA+n")
	step("p")
	step("n", "Input Gestures", "dialog", "tree view", "level 1", "Audio", "collapsed", "1 of 18")
	step("Alt+f")
	for _, k := range []string{"n", "e", "x", "t", "Space", "a", "r", "t"} {
		step(k)
	}
	step("Tab")
	step("ArrowDown", "level 2", "moves to the next article", "collapsed", "1 of 1")
	step("Alt+a")
	if got := step("Alt+F4", "context", "menu"); !strings.Contains(got, "kb:alt+f4") || b.nvda.settingsPanel == nil {
		t.Errorf("Alt+F4 captured: %q", got)
	}
	step("ArrowDown")
	step("Enter")
	if got := step("Alt+F4"); !strings.Contains(got, "Cancel") || b.nvda.settingsPanel != nil {
		t.Errorf("Alt+F4 in the dialog: %q", got)
	}
	if got, want := NVDASettings(b).Gestures, map[string]string{"kb:j": "nextArticle"}; !reflect.DeepEqual(got, want) {
		t.Errorf("gestures after Alt+F4: %v, want %v", got, want)
	}
	if v, err := b.active.Evaluate(`() => window.keys.join(",")`); err != nil || v != "" {
		t.Errorf("the page got %v (%v), want no key", v, err)
	}

	// The Emulated system keyboard keys category (SCRCAT_KBEMU): the braille
	// keyboard's modifier toggles, bound as any script. The key holds Alt
	// and Shift for the next braille character, and lets go of them pressed
	// again, in input help too (bypassInputHelp).
	step("NVDA+n")
	step("p")
	step("n", "Input Gestures", "dialog", "tree view", "level 1", "Audio", "collapsed", "1 of 18")
	step("Alt+f")
	for _, k := range []string{"t", "o", "g", "g", "l", "e", "s", "Space", "a", "l", "t", "Space", "s", "h", "i", "f", "t"} {
		step(k)
	}
	step("Tab", "tree view", "Emulated system keyboard keys (2 results)", "expanded", "1 of 1", "level 1")
	step("ArrowDown", "level 2", "Virtually toggles the alt and shift keys to emulate a keyboard shortcut with braille input", "1 of 2")
	step("Alt+a")
	step("NVDA+Shift+F11", "context", "menu")
	step("End")
	step("Enter")
	step("Shift+Tab")
	if got := step("Enter"); !strings.Contains(got, "saved") || b.nvda.settingsPanel != nil {
		t.Fatalf("OK: %q", got)
	}
	if got := NVDASettings(b).Gestures["kb:f11+nvda+shift"]; got != "braille_toggleAltShift" {
		t.Errorf("gestures after OK: %v", NVDASettings(b).Gestures)
	}
	if got := step("NVDA+Shift+F11", "alt", "shift"); !strings.Contains(got, "alt+shift") {
		t.Errorf("braille_toggleAltShift: %q", got)
	}
	step("NVDA+1", "input help on. Press NVDA plus 1 again to turn it off.")
	step("NVDA+Shift+F11", "alt released", "shift released")
	step("NVDA+1", "NVDA plus 1", "input help off")

	// NVDA's default-bound commands are listed with their default gestures:
	// the Elements List's NVDA+F7, which Delete removes; OK saves it as
	// "None", after which NVDA+F7 opens nothing and reaches the page.
	step("NVDA+n")
	step("p")
	step("n")
	step("Alt+f")
	for _, k := range []string{"l", "i", "s", "t", "s", "Space", "v", "a", "r"} {
		step(k)
	}
	step("Tab", "tree view", "Browse mode (1 result)", "expanded", "1 of 1", "level 1")
	step("ArrowDown", "level 2", "Lists various types of elements in this document", "collapsed", "1 of 1")
	step("ArrowRight", "expanded")
	step("ArrowDown", "level 3", "NVDA plus f 7 (keyboard, all layouts)", "1 of 1")
	step("Delete", "level 2", "Lists various types of elements in this document", "1 of 1")
	step("Shift+Tab")
	if got := step("Enter"); !strings.Contains(got, "saved") || b.nvda.settingsPanel != nil {
		t.Fatalf("OK after removing NVDA+F7: %q", got)
	}
	if got := NVDASettings(b).Gestures["kb:f7+nvda"]; got != "None" {
		t.Errorf("gestures after removing NVDA+F7: %v", NVDASettings(b).Gestures)
	}
	b.active.Evaluate(`() => window.keys.splice(0)`)
	if got := step("NVDA+F7", []string{}...); got != nvdaUnbound || b.nvda.dialog != nil {
		t.Errorf("NVDA+F7 unbound: %q, Elements List %v", got, b.nvda.dialog != nil)
	}
	if v, _ := b.active.Evaluate(`() => window.keys.includes('F7')`); v != true {
		t.Errorf("NVDA+F7 unbound: the page's keys don't include F7")
	}
}
