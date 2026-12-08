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
// of the text at the caret and review cursor, the battery status, the
// program's name and the audio ducking and sound split cycles; NVDA+B
// isn't simulated.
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
		{"NVDA+Shift+B", []string{"No system battery"}},
		{"NVDA+Control+F1", []string{"chrome dot exe is currently running."}}, // " chrome.exe …", its symbols spoken
		{"NVDA+Shift+D", []string{"Duck when outputting speech and sounds"}},
		{"NVDA+Shift+D", []string{"Always duck"}},
		{"NVDA+Shift+D", []string{"No ducking"}},
		{"NVDA+Alt+S", []string{"NVDA on the left and applications on the right"}},
		{"NVDA+Alt+S", []string{"NVDA on the left and applications in both channels"}},
		{"NVDA+Alt+S", []string{"Sound split disabled"}},
	}
	b.active.Evaluate(`() => window.keys.splice(0)`)
	for _, s := range steps {
		if nvda, _, _ := browseStep(t, b, press(s.key)); !reflect.DeepEqual(nvda, s.want) {
			t.Errorf("%s: NVDA %q, want %q", s.key, nvda, s.want)
		}
	}
	if v, err := b.active.Evaluate(`() => window.keys.join(",")`); err != nil || v != "" {
		t.Errorf("the page got %v (%v), want no key", v, err)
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
	got, _, _ := browseStep(t, b, press("NVDA+Shift+NumpadDecimal"))
	if !reflect.DeepEqual(got, nvda) {
		t.Errorf("NVDA+Shift+NumpadDecimal: NVDA %q, want the review cursor's place, %q", got, nvda)
	}
	// Pressed again, the navigator object's edges: the heading the review
	// cursor is on.
	got, _, _ = browseStep(t, b, press("NVDA+Shift+NumpadDecimal"))
	if want := []string{edgesOf(t, b, "h1")}; !reflect.DeepEqual(got, want) {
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
	got, _, _ = browseStep(t, b, press("NVDA+NumpadDecimal"))
	if want := []string{edgesOf(t, b, "#go")}; !reflect.DeepEqual(got, want) {
		t.Errorf("NVDA+NumpadDecimal pressed again on the button: NVDA %q, want %q", got, want)
	}
	// In focus mode, and in on-demand speech mode, where battery status and
	// app module info speak and the audio cycles change silently.
	if nvda, _, _ := browseStep(t, b, press("NVDA+Shift+B")); !reflect.DeepEqual(nvda, []string{"No system battery"}) {
		t.Errorf("NVDA+Shift+B in focus mode: NVDA %q", nvda)
	}
	browseStep(t, b, press("NVDA+s")) // on-demand
	for _, s := range []struct {
		key  string
		want []string
	}{
		{"NVDA+Shift+B", []string{"No system battery"}},
		{"NVDA+Control+F1", []string{"chrome dot exe is currently running."}}, // " chrome.exe …", its symbols spoken
		{"NVDA+Shift+D", []string{}},
		{"NVDA+Alt+S", []string{}},
	} {
		if nvda, _, results := browseStep(t, b, press(s.key)); (len(nvda) != 0 || len(s.want) != 0) && !reflect.DeepEqual(nvda, s.want) || len(results) != 1 || strings.Contains(results[0], "not simulated") {
			t.Errorf("%s on demand: NVDA %q, want %q; results %q", s.key, nvda, s.want, results)
		}
	}
	browseStep(t, b, press("NVDA+s"), press("NVDA+s"), press("NVDA+s")) // off, beeps, talk
	if nvda, _, _ := browseStep(t, b, press("NVDA+Shift+D")); !reflect.DeepEqual(nvda, []string{"Always duck"}) {
		t.Errorf("NVDA+Shift+D after on-demand: NVDA %q, want the mode after the silent change", nvda)
	}
	// In NVDA's own message window, whose process is NVDA's.
	browseStep(t, b, press("NVDA+x"), press("NVDA+x"))
	if nvda, _, _ := browseStep(t, b, press("NVDA+Control+F1")); len(nvda) != 1 || !strings.HasPrefix(nvda[0], "nvda module is loaded.") || !strings.Contains(nvda[0], "nvda dot exe is currently running.") {
		t.Errorf("NVDA+Control+F1 in a message window: NVDA %q", nvda)
	}
	if nvda, _, _ := browseStep(t, b, press("NVDA+Shift+B")); !reflect.DeepEqual(nvda, []string{"No system battery"}) {
		t.Errorf("NVDA+Shift+B in a message window: NVDA %q", nvda)
	}
}

// With the navigator on a frame's document, the edges are its frame's view:
// the iframe's content box, inside its border and padding.
func TestE2EGlobalInfoFrameEdges(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, pageServer(t, `<!doctype html><title>Framed</title><body style="margin:0">
<iframe title="Box" style="position:absolute;left:400px;top:300px;width:300px;height:150px;border:5px solid;padding:20px;box-sizing:content-box" srcdoc="<p>Inside</p>"></iframe>
<div id="box" style="position:absolute;left:425px;top:325px;width:300px;height:150px"></div>`), "/")
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"))
	browseStep(t, b, press("ArrowDown"))
	nvda, _, _ := browseStep(t, b, press("NVDA+Numpad8"))
	if !reflect.DeepEqual(nvda, []string{"document"}) {
		t.Fatalf("NVDA+Numpad8: NVDA %q, want the frame's document", nvda)
	}
	if got, _, _ := browseStep(t, b, press("NVDA+Shift+NumpadDecimal")); len(got) != 1 || !strings.HasPrefix(got[0], "Positioned at ") {
		t.Fatalf("NVDA+Shift+NumpadDecimal: NVDA %q", got)
	}
	got, _, _ := browseStep(t, b, press("NVDA+Shift+NumpadDecimal"))
	if want := []string{edgesOf(t, b, "#box")}; !reflect.DeepEqual(got, want) {
		t.Errorf("edges of the frame's document: NVDA %q, want its content box, %q", got, want)
	}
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
