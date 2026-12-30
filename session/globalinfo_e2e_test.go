package session

import (
	"encoding/json"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
)

// NVDA's global information commands: the status line (none in Chrome),
// the time and date, the focused element's shortcut key, and the location
// of the text at the caret and review cursor, the battery status, the
// program's name and the audio ducking and sound split cycles; NVDA+B
// reading the page's objects.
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
	// Each run of the same key in one batch of actions: NVDA counts a
	// repeat only within multiPressTimeout.
	for i := 0; i < len(steps); {
		var presses []action.Action
		want := []string{}
		j := i
		for ; j < len(steps) && steps[j].key == steps[i].key; j++ {
			presses = append(presses, press(steps[j].key))
			want = append(want, steps[j].want...)
		}
		if nvda, _, _ := browseStep(t, b, presses...); !reflect.DeepEqual(nvda, want) {
			t.Errorf("%s ×%d: NVDA %q, want %q", steps[i].key, j-i, nvda, want)
		}
		if steps[i].key == "NVDA+F12" {
			// NVDA+F12 in the agent's next turn, straight after the batch
			// above: a first press again, the time.
			if nvda, _, _ := browseStep(t, b, press("NVDA+F12")); !reflect.DeepEqual(nvda, []string{"3:04 PM"}) {
				t.Errorf("NVDA+F12 in the next turn: NVDA %q, want the time", nvda)
			}
		}
		i = j
	}
	// NVDA's Audio panel (NVDA+Control+U) shows the ducking mode and sound
	// split state the keys left; VoiceOver hears none of it. Cycled on
	// round again after, back to NVDA's defaults.
	browseStep(t, b, press("NVDA+Shift+D"), press("NVDA+Alt+S"))
	if nvda, vo, _ := browseStep(t, b, press("NVDA+Control+U")); len(nvda) < 1 || nvda[0] != "NVDA Settings: Audio (normal configuration)" || len(vo) != 0 {
		t.Errorf("NVDA+Control+U: NVDA %q (VoiceOver %q)", nvda, vo)
	}
	if nvda, vo, _ := browseStep(t, b, press("Tab")); !reflect.DeepEqual(nvda, []string{"Audio ducking mode:", "combo box",
		"Duck when outputting speech and sounds", "collapsed", "Alt plus U"}) || len(vo) != 0 {
		t.Errorf("the Audio panel's ducking mode: NVDA %q (VoiceOver %q)", nvda, vo)
	}
	if nvda, vo, _ := browseStep(t, b, press("Alt+s")); !reflect.DeepEqual(nvda, []string{"Sound split mode:", "combo box",
		"NVDA on the left and applications on the right", "collapsed", "Alt plus S"}) || len(vo) != 0 {
		t.Errorf("the Audio panel's sound split mode: NVDA %q (VoiceOver %q)", nvda, vo)
	}
	browseStep(t, b, press("Escape"), press("NVDA+Shift+D"), press("NVDA+Shift+D"), press("NVDA+Alt+S"), press("NVDA+Alt+S"))
	// NVDA+Control+S opens the Select Synthesizer dialog on its choice
	// (VoiceOver hears none of it); Escape closes it, nothing changed.
	if nvda, vo, results := browseStep(t, b, press("NVDA+Control+s")); !reflect.DeepEqual(nvda, []string{"Select Synthesizer", "dialog",
		"Synthesizer:", "combo box", "Windows One Core voices", "collapsed", "Alt plus S"}) || len(vo) != 0 || len(results) != 1 || !strings.Contains(results[0], "Select Synthesizer dialog is open") {
		t.Errorf("NVDA+Control+S: NVDA %q (VoiceOver %q), results %q", nvda, vo, results)
	}
	browseStep(t, b, press("Escape"))
	if b.nvda.settingsPanel != nil || synthOf(b.nvda) != synthOneCore {
		t.Errorf("Escape in the Select Synthesizer dialog: still open %v, synthesizer %v", b.nvda.settingsPanel != nil, synthOf(b.nvda))
	}
	if v, err := b.active.Evaluate(`() => window.keys.join(",")`); err != nil || v != "" {
		t.Errorf("the page got %v (%v), want no key", v, err)
	}
	nvda, _, _ := browseStep(t, b, press("NVDA+NumpadDecimal"))
	if len(nvda) != 1 || !strings.HasPrefix(nvda[0], "Positioned at ") {
		t.Errorf("NVDA+NumpadDecimal: NVDA %q", nvda)
	}
	// Pressed again (and a third time) in the same batch, the focus
	// object's edges: with nothing focused, the document's, its web area's,
	// the viewport.
	viewport := edgesOf(t, b, "")
	nd := press("NVDA+NumpadDecimal")
	if got, _, _ := browseStep(t, b, nd, nd, nd); !reflect.DeepEqual(got, []string{nvda[0], viewport, viewport}) {
		t.Errorf("NVDA+NumpadDecimal pressed three times: NVDA %q, want the place, then the document's edges twice, %q", got, viewport)
	}
	got, _, _ := browseStep(t, b, press("NVDA+Shift+NumpadDecimal"))
	if !reflect.DeepEqual(got, nvda) {
		t.Errorf("NVDA+Shift+NumpadDecimal: NVDA %q, want the review cursor's place, %q", got, nvda)
	}
	// Pressed again, the navigator object's edges: the heading the review
	// cursor is on.
	snd := press("NVDA+Shift+NumpadDecimal")
	got, _, _ = browseStep(t, b, snd, snd)
	if want := []string{nvda[0], edgesOf(t, b, "h1")}; !reflect.DeepEqual(got, want) {
		t.Errorf("NVDA+Shift+NumpadDecimal pressed twice: NVDA %q, want the place and the navigator object's edges, %q", got, want)
	}
	// NVDA+B reads Chrome's window, its tool bar, then the page's objects
	// (say all over objects, see TestE2ESpeakForeground); VoiceOver hears
	// nothing of it.
	if nvda, vo, results := browseStep(t, b, press("NVDA+b")); len(nvda) < 3 || nvda[0] != "Doc - Google Chrome" || nvda[1] != "window" || nvda[2] != "tool bar" ||
		!slices.Contains(nvda, "document") || len(vo) != 0 ||
		len(results) != 1 || !strings.Contains(results[0], "say all over objects") {
		t.Errorf("NVDA+B: NVDA %q (VoiceOver %q), results %q", nvda, vo, results)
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
	// As NVDA speaks it on focus (getKeyboardShortcutsSpeech): a key of one
	// character by its symbol name, whatever the symbol level. Focus leaves
	// and comes back for it to be the focused element's.
	do(t, b, js(`document.getElementById('q').setAttribute('aria-keyshortcuts', 'Alt+?')`))
	for _, sel := range []string{"#go", "#q"} {
		if err := b.active.Focus(sel); err != nil {
			t.Fatal(err)
		}
		browseStep(t, b)
	}
	if nvda, _, _ := browseStep(t, b, press("Shift+Numpad2")); !reflect.DeepEqual(nvda, []string{"Alt plus question"}) {
		t.Errorf("Shift+Numpad2 on the field, Alt+?: NVDA %q", nvda)
	}
	if nvda, _, _ := browseStep(t, b, press("NVDA+NumpadDecimal")); len(nvda) != 1 || !strings.HasPrefix(nvda[0], "Positioned at ") {
		t.Errorf("NVDA+NumpadDecimal in focus mode: NVDA %q", nvda)
	}
	// On a button: where it is, then, pressed again, its edges.
	if err := b.active.Focus("#go"); err != nil {
		t.Fatal(err)
	}
	browseStep(t, b)
	// The button's shortcut key, then its place and edges (two presses in
	// one batch).
	if nvda, _, _ := browseStep(t, b, press("Shift+Numpad2")); !reflect.DeepEqual(nvda, []string{"No shortcut key"}) {
		t.Errorf("Shift+Numpad2 on the button: NVDA %q", nvda)
	}
	got, _, _ = browseStep(t, b, nd, nd)
	if want := edgesOf(t, b, "#go"); len(got) != 2 || !strings.HasPrefix(got[0], "Positioned at ") || got[1] != want {
		t.Errorf("NVDA+NumpadDecimal pressed twice on the button: NVDA %q, want its place, then %q", got, want)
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
	browseStep(t, b, press("Escape")) // the message window closes
	checkScreenCurtain(t, b)
}

// checkScreenCurtain runs NVDA+Control+Escape (toggleScreenCurtain) and the
// reportScreenCurtainState script, bound to NVDA+Alt+F9, in b's page: the
// warning dialog, its Yes and No, the temporary and the persisted curtain,
// a third press, warnOnLoad off, a configuration revert and on-demand speech
// mode. VoiceOver hears none of it, and no key reaches the page.
func checkScreenCurtain(t *testing.T, b *Browser) {
	t.Helper()
	s := NVDASettings(b)
	s.Gestures = map[string]string{"kb:nvda+alt+f9": "reportScreenCurtainState"}
	SetNVDASettings(b, &s)
	b.active.Evaluate(`() => window.keys.splice(0)`)
	// stepN presses key n times in one batch of actions (NVDA counts a
	// repeat only within multiPressTimeout) and returns what NVDA said, and
	// the last result last.
	stepN := func(key string, n int) []string {
		t.Helper()
		var presses []action.Action
		for range n {
			presses = append(presses, press(key))
		}
		nvda, vo, results := browseStep(t, b, presses...)
		if len(vo) != 0 {
			t.Errorf("%s: VoiceOver heard %q", key, vo)
		}
		if len(results) != n || slices.ContainsFunc(results, func(r string) bool { return strings.Contains(r, "not simulated") }) {
			t.Fatalf("%s ×%d: results %q", key, n, results)
		}
		return append(nvda, results[n-1])
	}
	// step presses key and returns what NVDA said, and the result last.
	step := func(key string) []string {
		t.Helper()
		return stepN(key, 1)
	}
	said := func(got []string) []string { return got[:len(got)-1] }
	tail := func(got []string, n int) []string { return said(got)[max(len(said(got))-n, 0):] }
	expectN := func(key string, n int, want ...string) []string {
		t.Helper()
		got := stepN(key, n)
		if !reflect.DeepEqual(said(got), want) && !(len(want) == 0 && len(said(got)) == 0) {
			t.Errorf("%s ×%d: NVDA %q, want %q", key, n, said(got), want)
		}
		return got
	}
	expect := func(key string, want ...string) []string {
		t.Helper()
		return expectN(key, 1, want...)
	}
	const (
		warning   = "Enabling Screen Curtain will make the screen of your computer completely black. Ensure you will be able to navigate without any use of your screen before continuing."
		temporary = "Temporary Screen curtain, enabled until next restart"
	)
	// openedIn checks got, what NVDA said, is the warning dialog read as it
	// opens on No.
	openedIn := func(key string, got []string, sound bool) {
		t.Helper()
		if sound {
			if len(got) == 0 || got[0] != "(sound: asterisk)" {
				t.Errorf("%s: NVDA %q, want the warning dialog's sound first", key, got)
				return
			}
			got = got[1:]
		}
		if len(got) < 4 || got[0] != "Warning" || got[1] != "dialog" || !strings.HasPrefix(got[2], warning) || !strings.HasSuffix(got[2], "Do you wish to continue?") ||
			!reflect.DeepEqual(got[3:], []string{"No", "button", "Alt plus N"}) {
			t.Errorf("%s: NVDA %q, want the warning dialog on No", key, got)
		}
	}
	opened := func(key string, sound bool) {
		t.Helper()
		openedIn(key, said(step(key)), sound)
	}

	// Pressed once, Yes: a temporary curtain.
	expect("NVDA+Alt+F9", "Screen curtain disabled")
	opened("NVDA+Control+Escape", true)
	if got := step("Alt+y"); !reflect.DeepEqual(tail(got, 2), []string{"(sound: screen curtain on)", temporary}) {
		t.Errorf("Yes: NVDA %q", said(got))
	}
	expect("NVDA+Alt+F9", temporary)
	// Pressed with the curtain on: disabled. Pressed again in the same
	// batch, quickly: the second press opens the dialog, a third reads it
	// again, and Yes enables the curtain until it is disabled.
	if got := said(stepN("NVDA+Control+Escape", 3)); len(got) < 2 || !reflect.DeepEqual(got[:2], []string{"(sound: screen curtain off)", "Screen curtain disabled"}) || len(got) != 15 {
		t.Errorf("NVDA+Control+Escape ×3: NVDA %q, want it disabled and the dialog opened and read again", got)
	} else {
		openedIn("NVDA+Control+Escape ×2", got[2:9], true)
		openedIn("NVDA+Control+Escape ×3", got[9:], false)
	}
	expect("NVDA+t", "Warning")
	expect("NVDA+n", "Action unavailable while a dialog requires a response")
	expect("Escape") // no fallback action: the dialog stays
	expect("Shift+Tab", "Yes", "button", "Alt plus Y")
	expect("Shift+Tab", "Always show a warning when enabling Screen Curtain", "check box", "checked", "Alt plus S")
	expect("Space", "not checked")
	expect("Tab", "Yes", "button", "Alt plus Y")
	if got := step("Enter"); !reflect.DeepEqual(tail(got, 2), []string{"(sound: screen curtain on)", "Screen curtain enabled"}) {
		t.Errorf("Yes pressed twice: NVDA %q", said(got))
	}
	expect("NVDA+Alt+F9", "Screen curtain enabled")
	// The configuration isn't saved: reverting to it turns the curtain off,
	// and the warning back on.
	expect("NVDA+Control+r", "(sound: screen curtain off)", "Configuration applied")
	expect("NVDA+Alt+F9", "Screen curtain disabled")

	// No says nothing more.
	opened("NVDA+Control+Escape", true)
	if got := step("Alt+n"); slices.ContainsFunc(said(got), func(s string) bool { return strings.Contains(s, "curtain") }) {
		t.Errorf("No: NVDA %q", said(got))
	}
	expect("NVDA+Alt+F9", "Screen curtain disabled")

	// Untick the warning, Yes: then no dialog. A quick second press makes
	// the temporary curtain persist, saying so without a sound; a third
	// repeats it.
	opened("NVDA+Control+Escape", true)
	expect("Alt+s", "Always show a warning when enabling Screen Curtain", "check box", "not checked", "Alt plus S")
	if got := step("Alt+y"); !reflect.DeepEqual(tail(got, 2), []string{"(sound: screen curtain on)", temporary}) {
		t.Errorf("Yes, unticked: NVDA %q", said(got))
	}
	expectN("NVDA+Control+Escape", 2, "(sound: screen curtain off)", "Screen curtain disabled", "(sound: screen curtain on)", "Screen curtain enabled")
	expect("NVDA+Alt+F9", "Screen curtain enabled")
	expect("NVDA+Control+Escape", "(sound: screen curtain off)", "Screen curtain disabled")
	expect("NVDA+Alt+F9", "Screen curtain disabled")
	expectN("NVDA+Control+Escape", 4, "(sound: screen curtain on)", temporary, "Screen curtain enabled", "Screen curtain enabled", "Screen curtain enabled")
	// In the agent's next turn, seconds later, a first press again: the
	// curtain, on, goes off.
	expect("NVDA+Control+Escape", "(sound: screen curtain off)", "Screen curtain disabled")
	expect("NVDA+Control+Escape", "(sound: screen curtain on)", temporary)
	expectN("NVDA+Control+Escape", 2, "(sound: screen curtain off)", "Screen curtain disabled", "(sound: screen curtain on)", "Screen curtain enabled")
	// Saved, the persisted curtain survives a revert.
	expect("NVDA+Control+c", "Configuration saved")
	expect("NVDA+Control+r", "Configuration applied")
	expect("NVDA+Alt+F9", "Screen curtain enabled")

	// In on-demand speech mode, only the sounds; the state is spoken.
	step("NVDA+s")
	expect("NVDA+Control+Escape", "(sound: screen curtain off)")
	expect("NVDA+Alt+F9", "Screen curtain disabled")
	expect("NVDA+Control+Escape", "(sound: screen curtain on)")
	step("NVDA+s")
	step("NVDA+s")
	step("NVDA+s") // off, beeps, talk
	expect("NVDA+Alt+F9", temporary)

	// A preset with the toggle sounds and the warning off: the curtain
	// toggles at once and silently, its messages still said.
	s = NVDASettings(b)
	s.ScreenCurtainPlayToggleSounds, s.ScreenCurtainWarnOnLoad = false, false
	SetNVDASettings(b, &s)
	expect("NVDA+Control+Escape", "Screen curtain disabled")
	expect("NVDA+Alt+F9", "Screen curtain disabled")
	expectN("NVDA+Control+Escape", 2, temporary, "Screen curtain enabled")
	if v, err := b.active.Evaluate(`() => window.keys.join(",")`); err != nil || v != "" {
		t.Errorf("the page got %v (%v), want no key", v, err)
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
	got, _, _ := browseStep(t, b, press("NVDA+Shift+NumpadDecimal"), press("NVDA+Shift+NumpadDecimal"))
	if len(got) != 2 || !strings.HasPrefix(got[0], "Positioned at ") {
		t.Fatalf("NVDA+Shift+NumpadDecimal twice: NVDA %q", got)
	}
	if want := []string{edgesOf(t, b, "#box")}; !reflect.DeepEqual(got[1:], want) {
		t.Errorf("edges of the frame's document: NVDA %q, want its content box, %q", got[1:], want)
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
