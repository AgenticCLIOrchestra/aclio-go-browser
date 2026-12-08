package session

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
)

// NVDA's global information commands: the status line (none in Chrome),
// the time and date, the focused element's shortcut key, and the location
// of the text at the caret and review cursor; NVDA+B isn't simulated.
func TestE2EGlobalInfoCommands(t *testing.T) {
	e2e(t)
	saved := clock
	clock = func() time.Time { return time.Date(2026, 12, 2, 15, 4, 59, 0, time.Local) }
	t.Cleanup(func() { clock = saved })
	b := openAnnouncing(t, liveServer(t), "/doc")
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"))
	steps := []struct {
		key  string
		want []string
	}{
		{"NVDA+End", []string{"No status line found"}},
		{"NVDA+End", []string{"No status line found"}},
		{"NVDA+F12", []string{"3:04 PM"}},
		{"NVDA+F12", []string{"Wednesday, December 2, 2026"}},
		{"Shift+Numpad2", []string{"No shortcut key"}}, // nothing focused
	}
	for _, s := range steps {
		if nvda, _, _ := browseStep(t, b, press(s.key)); !reflect.DeepEqual(nvda, s.want) {
			t.Errorf("%s: NVDA %q, want %q", s.key, nvda, s.want)
		}
	}
	nvda, _, _ := browseStep(t, b, press("NVDA+NumpadDecimal"))
	if len(nvda) != 1 || !strings.HasPrefix(nvda[0], "Positioned at ") {
		t.Errorf("NVDA+NumpadDecimal: NVDA %q", nvda)
	}
	// Pressed again (and a third time), the focus object's edges: with
	// nothing focused, the document's, its web area's, the viewport.
	viewport := []string{edgesOf(t, b, "")}
	for i := range 2 {
		if got, _, _ := browseStep(t, b, press("NVDA+NumpadDecimal")); !reflect.DeepEqual(got, viewport) {
			t.Errorf("NVDA+NumpadDecimal pressed again (%d): NVDA %q, want the document's edges, %q", i+1, got, viewport)
		}
	}
	if got, _, _ := browseStep(t, b, press("NVDA+Shift+NumpadDecimal")); !reflect.DeepEqual(got, nvda) {
		t.Errorf("NVDA+Shift+NumpadDecimal: NVDA %q, want the review cursor's place, %q", got, nvda)
	}
	// Pressed again, the navigator object's edges: the heading the review
	// cursor is on.
	if got, want := pressedAgain(t, b, "NVDA+Shift+NumpadDecimal"), []string{edgesOf(t, b, "h1")}; !reflect.DeepEqual(got, want) {
		t.Errorf("NVDA+Shift+NumpadDecimal pressed again: NVDA %q, want the navigator object's edges, %q", got, want)
	}
	if nvda, _, results := browseStep(t, b, press("NVDA+b")); len(nvda) != 0 || len(results) != 1 || !strings.Contains(results[0], "not simulated") {
		t.Errorf("NVDA+B: NVDA %q, results %q", nvda, results)
	}
	// A key NVDA has no command for reaches the page without the NVDA key,
	// in browse mode too: with it, H is no character browse mode traps.
	b.active.Evaluate(`() => window.keys.splice(0)`)
	if nvda, _, results := browseStep(t, b, press("NVDA+h")); len(nvda) != 0 || len(results) != 1 || results[0] != nvdaUnbound {
		t.Errorf("NVDA+H: NVDA %q, results %q", nvda, results)
	}
	if v, err := b.active.Evaluate(`() => window.keys.join(",")`); err != nil || v != "h" {
		t.Errorf("NVDA+H: the page got %v (%v), want h", v, err)
	}
	// A focused element with aria-keyshortcuts.
	do(t, b, js(`document.getElementById('q').setAttribute('aria-keyshortcuts', 'Alt+Q')`))
	browseStep(t, b, nvdaMode(action.NVDAModeFocus))
	if err := b.active.Focus("#q"); err != nil {
		t.Fatal(err)
	}
	browseStep(t, b)
	if nvda, _, _ := browseStep(t, b, press("Shift+Numpad2")); !reflect.DeepEqual(nvda, []string{"Alt plus Q"}) {
		t.Errorf("Shift+Numpad2 on the field: NVDA %q", nvda)
	}
	if nvda, _, _ := browseStep(t, b, press("NVDA+NumpadDecimal")); len(nvda) != 1 || !strings.HasPrefix(nvda[0], "Positioned at ") {
		t.Errorf("NVDA+NumpadDecimal in focus mode: NVDA %q", nvda)
	}
	// On a button: where it is, then, pressed again, its edges.
	if err := b.active.Focus("#go"); err != nil {
		t.Fatal(err)
	}
	browseStep(t, b)
	// Another key first: moving focus isn't one, so the next press would be
	// a repeated one.
	if nvda, _, _ := browseStep(t, b, press("Shift+Numpad2")); !reflect.DeepEqual(nvda, []string{"No shortcut key"}) {
		t.Errorf("Shift+Numpad2 on the button: NVDA %q", nvda)
	}
	if nvda, _, _ := browseStep(t, b, press("NVDA+NumpadDecimal")); len(nvda) != 1 || !strings.HasPrefix(nvda[0], "Positioned at ") {
		t.Errorf("NVDA+NumpadDecimal on the button: NVDA %q", nvda)
	}
	if got, want := pressedAgain(t, b, "NVDA+NumpadDecimal"), []string{edgesOf(t, b, "#go")}; !reflect.DeepEqual(got, want) {
		t.Errorf("NVDA+NumpadDecimal pressed again on the button: NVDA %q, want %q", got, want)
	}
}

// pressedAgain presses key, the key just pressed, again: what NVDA said.
func pressedAgain(t *testing.T, b *Browser, key string) []string {
	t.Helper()
	nvda, _, _ := browseStep(t, b, press(key))
	return nvda
}

// edgesOf is NVDA's object location message for the element selector
// matches, or with no selector the document (the viewport).
func edgesOf(t *testing.T, b *Browser, selector string) string {
	t.Helper()
	v, err := b.active.Evaluate(`(sel) => (`+objectRectJS+`).call(sel ? document.querySelector(sel) : document)`, selector)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	var r screenRect
	if err := json.Unmarshal(raw, &r); err != nil || !r.OK {
		t.Fatalf("edgesOf(%q): %s (%v)", selector, raw, err)
	}
	return objectEdges(nil, r)
}
