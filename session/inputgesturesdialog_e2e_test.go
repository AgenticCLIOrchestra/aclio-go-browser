package session

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
)

// NVDA's Input Gestures dialog from its menu (Preferences > Input
// gestures...): a command found with the filter, K bound to it by
// keyboard (the popup menu's all layouts item), OK; then K moves to the
// next article, over browse mode's own K (links). No key reaches the page
// while the dialog is open, and NVDA's global commands work there. Reset
// to factory defaults gives K back to browse mode at once. VoiceOver hears
// none of it.
func TestE2ENVDAInputGesturesDialog(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/blank")
	do(t, b, js(`document.body.innerHTML = '<h1>Top</h1>'
		+ '<p>See <a href="/docs">the docs</a></p>'
		+ '<div role="article"><p>First news line</p><p>Second news line</p></div>'
		+ '<p>The end</p>'`))
	do(t, b, js(`window.keys = []; addEventListener('keydown', (e) => window.keys.push(e.key), true)`))
	page := func(label string, key string, want []string) {
		t.Helper()
		browseStep(t, b, press("Control+Home"))
		if nvda, _, _ := browseStep(t, b, press(key)); !reflect.DeepEqual(nvda, want) {
			t.Errorf("%s: %s: NVDA %q, want %q", label, key, nvda, want)
		}
	}
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse))
	page("before", "k", []string{"the docs", "link"})
	b.active.Evaluate(`() => window.keys.splice(0)`)
	step := func(key string, want ...string) []string {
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
		return append(nvda, results[0])
	}

	// The menu's Input gestures...: focus on the tree's first category.
	step("NVDA+n")
	step("p")
	step("n", "Input Gestures", "dialog", "tree view", "level 1", "Braille", "collapsed", "1 of 15")
	focus := step("NVDA+Tab")
	checkNVDAWindowGlobals(t, b, "Input Gestures", focus[:len(focus)-1])
	// The filter: "article next" keeps "moves to the next article".
	step("Alt+f", "Filter by:", "edit", "Alt plus F", "blank")
	for _, k := range []string{"a", "r", "t", "i", "c", "l", "e", "Space", "n", "e", "x", "t"} {
		step(k)
	}
	step("Tab", "tree view", "Browse mode (1 result)", "expanded", "1 of 1", "level 1")
	step("ArrowDown", "level 2", "moves to the next article", "1 of 1")
	// Add: the next key is the gesture, all layouts chosen in the popup menu.
	step("Alt+a", "tree view", "level 3", "Enter input gesture:", "1 of 1")
	step("k", "k (desktop keyboard)")
	step("ArrowDown", "k (keyboard, all layouts)")
	step("Enter", "Input Gestures", "dialog", "tree view", "k (keyboard, all layouts)", "1 of 1", "level 3")
	// OK (Enter in the filter edit) writes Gestures.
	step("Alt+f")
	if got := step("Enter"); !strings.Contains(got[len(got)-1], "back in the document") {
		t.Errorf("OK: %q", got)
	}
	if got, want := NVDASettings(b).Gestures, map[string]string{"kb:k": "nextArticle"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Gestures after OK: %v, want %v", got, want)
	}
	if v, err := b.active.Evaluate(`() => window.keys.length`); err != nil || v != 0 {
		t.Errorf("keys reached the page while the dialog was open: %v (%v)", v, err)
	}
	// K moves to the next article now, not the next link.
	page("bound", "k", []string{"First news line", "Second news line"})

	// Reset to factory defaults: asked first; Yes empties Gestures at once,
	// even though the dialog is then cancelled.
	step("NVDA+n")
	step("p")
	step("n")
	nvda := step("Alt+d")
	if !slices.Contains(nvda, "Reset gestures") || !slices.Contains(nvda, "No") {
		t.Errorf("Reset: %q", nvda)
	}
	step("y")
	step("Escape")
	if got := NVDASettings(b).Gestures; got != nil {
		t.Errorf("Gestures after Reset: %v", got)
	}
	page("reset", "k", []string{"the docs", "link"})
}
