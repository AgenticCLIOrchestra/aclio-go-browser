package session

import (
	"reflect"
	"strings"
	"testing"
)

// modalPage has live regions behind and inside an aria-modal dialog, and a
// non-modal dialog, with helpers to update each, and a heading behind the
// aria-modal dialog and in it.
const modalPage = `<!doctype html><title>Modal</title>
<main>
  <h1>Home</h1>
  <p id="zoom" role="status">Zoom 100%</p>
  <button id="open">Open</button>
  <button id="plain">Plain</button>
</main>
<div id="dlg" role="dialog" aria-modal="true" aria-label="Settings" hidden>
  <h2>Options</h2>
  <p id="inner" role="status"></p>
  <button id="close">Close</button>
</div>
<div id="nonmodal" role="dialog" aria-label="Tools" hidden>
  <button id="tool">Tool</button>
</div>
<script>
const $ = (id) => document.getElementById(id);
$('open').onclick = () => { $('dlg').hidden = false; $('close').focus(); };
$('close').onclick = () => { $('dlg').hidden = true; $('open').focus(); };
$('plain').onclick = () => { $('nonmodal').hidden = false; $('tool').focus(); };
window.zoom = (z) => { $('zoom').textContent = 'Zoom ' + z + '%'; };
window.inner = (t) => { $('inner').textContent = t; };
</script>`

// modalRulesPage has a status region behind three kinds of modal dialog: an
// ARIA one in a wrapper, a native <dialog>, and an ARIA one in a shadow root.
const modalRulesPage = `<!doctype html><title>Modal rules</title>
<p id="zoom" role="status">Zoom 100%</p>
<button id="out">Out</button>
<div id="wrap" tabindex="-1">
  <div id="dlg" role="dialog" aria-modal="true" aria-label="Settings" tabindex="-1"><button id="close">Close</button></div>
</div>
<dialog id="nd"><button id="ndb">OK</button></dialog>
<div id="host"></div>
<script>
const $ = (id) => document.getElementById(id);
const root = $('host').attachShadow({ mode: 'open' });
root.innerHTML = '<div id="sd" role="dialog" aria-modal="true" aria-label="Shadow"><button id="sdb">Go</button></div>';
let n = 100;
window.zoom = () => { n++; $('zoom').textContent = 'Zoom ' + n + '%'; };
</script>`

// Blink's rules for the active modal dialog, as VoiceOver hears a region
// behind it: focus inside makes it active; focus on the dialog keeps it only
// if it was; focus on an element containing it keeps it; focus elsewhere,
// aria-modal taken away, the dialog closed, removed or hidden, end it. A
// dialog in a shadow root counts.
func TestE2EAriaModalRules(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, pageServer(t, modalRulesPage), "/")
	for _, c := range []struct {
		label, code string
		heard       bool // VoiceOver hears the region
	}{
		{"focus inside", "$('close').focus()", false},
		{"focus on the active dialog", "$('dlg').focus()", false},
		{"focus on its container", "$('wrap').focus()", false},
		{"aria-modal taken away", "$('dlg').removeAttribute('aria-modal')", true},
		{"focus on a dialog that wasn't active", "$('dlg').setAttribute('aria-modal', 'true'); $('dlg').focus()", true},
		{"focus inside again", "$('close').focus()", false},
		{"focus elsewhere", "$('out').focus()", true},
		{"inside, then removed", "$('close').focus(); $('wrap').remove()", true},
		{"native dialog shown modal", "$('nd').showModal()", false},
		{"native dialog closed", "$('nd').close()", true},
		{"a dialog in a shadow root", "$('host').shadowRoot.getElementById('sdb').focus()", false},
		{"which is hidden", "$('host').shadowRoot.getElementById('sd').hidden = true", true},
	} {
		_, vo, _ := browseStep(t, b, js(c.code), js("zoom()"))
		heard := false
		for _, s := range vo {
			if strings.HasPrefix(s, "Zoom ") {
				heard = true
			}
		}
		if heard != c.heard {
			t.Errorf("%s: VoiceOver %q, heard the region %v, want %v", c.label, vo, heard, c.heard)
		}
	}
}

// Chromium on macOS prunes everything outside an open aria-modal dialog that
// focus is in, so VoiceOver doesn't hear a live region behind it; NVDA, on
// Windows, where nothing is pruned, does. A region inside the dialog, and
// any region once the dialog closes or in a non-modal dialog, is heard by
// both.
func TestE2EAriaModalLiveRegions(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, pageServer(t, modalPage), "/")
	browseStep(t, b, click("#open"))
	for _, c := range []struct {
		label, code string
		nvda, vo    []string
	}{
		// Both say "%" "percent" (NVDA's symbol level and VoiceOver's
		// punctuation level, "some" by default).
		{"behind the modal", "zoom(110)", []string{"Zoom 110 percent"}, nil},
		{"inside the modal", "inner('Saved')", []string{"Saved"}, []string{"Saved"}},
		{"after closing", "document.getElementById('close').click(); zoom(120)", []string{"Zoom 120 percent"}, []string{"Zoom 120 percent"}},
		{"behind a non-modal dialog", "document.getElementById('plain').click(); zoom(130)", []string{"Zoom 130 percent"}, []string{"Zoom 130 percent"}},
	} {
		nvda, vo, _ := browseStep(t, b, js(c.code))
		// Only the live region's words are compared: focus moves say more.
		live := func(said []string) []string {
			var out []string
			for _, s := range said {
				if strings.HasPrefix(s, "Zoom 1") || s == "Saved" {
					out = append(out, s)
				}
			}
			return out
		}
		wantNVDA := c.nvda
		if wantNVDA == nil {
			wantNVDA = c.vo
		}
		if !reflect.DeepEqual(live(nvda), wantNVDA) || !reflect.DeepEqual(live(vo), c.vo) {
			t.Errorf("%s: NVDA %q, VoiceOver %q; want NVDA %q, VoiceOver %q", c.label, nvda, vo, wantNVDA, c.vo)
		}
	}
}

// With focus in an open aria-modal dialog, the VoiceOver cursor, its find
// commands, single-key Quick Nav and VO+A stay in the dialog, as Chromium
// on macOS prunes everything else from what VoiceOver gets (livemodal.go):
// VO+ArrowRight / ArrowLeft play the boundary sound at its ends (the
// dialog itself its first stop), VO+Command+Shift+H, Quick Nav B and 1
// don't reach the heading and buttons behind it. Once it closes, they all
// reach the page again.
func TestE2EVoiceOverAriaModalCursor(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, pageServer(t, modalPage), "/")
	browseStep(t, b, click("#open")) // focus on #close
	TakeAnnouncements(b)
	options := []string{"Options", "heading level 2", "You are currently on a heading level 2, inside of a dialog."}
	closeBtn := []string{"Close", "button", "You are currently on a button, inside of a dialog.", buttonHint}
	voSteps(t, b, []voKeyStep{
		{"VO+ArrowRight", []string{voSoundBoundary}},
		{"VO+ArrowLeft", options},
		{"VO+ArrowLeft", []string{"Settings", "dialog", "You are currently on a dialog.", "To enter this dialog, press Control-Option-Shift-Down Arrow."}},
		{"VO+ArrowLeft", []string{voSoundBoundary}},
		{"VO+Command+H", options},
		{"VO+Command+Shift+H", []string{voSoundNotFound}},
		{"VO+Command+J", closeBtn},
		{"VO+Command+Shift+J", []string{voSoundNotFound}},
		{"VO+Home", options},
		{"VO+A", []string{"Options", "heading level 2", "Close", "button"}},
		{"VO+Q", []string{"Single-Key Quick Nav on"}},
		{"Shift+B", []string{voSoundNotFound}},
		{"h", []string{"Heading not found"}},
		{"Shift+H", options},
		{"1", []string{voSoundNotFound}},
		{"Shift+1", []string{voSoundNotFound}},
		{"VO+Q", []string{"Single-Key Quick Nav off"}},
	})
	// Focus lost, to the body around the dialog: it stays the active one.
	browseStep(t, b, js("document.activeElement.blur()"))
	TakeAnnouncements(b)
	voSteps(t, b, []voKeyStep{
		// The cursor, with focus, is on no item: back from the end, the
		// dialog's heading, not Home.
		{"VO+Command+Shift+H", options},
		{"VO+Command+Shift+H", []string{voSoundNotFound}},
		{"VO+Command+Shift+B", []string{voSoundNotFound}},
	})
	// VO+End enters the dialog to its last item, focus following (NVDA says
	// the focus change its own way, as before).
	if _, vo, _ := browseStep(t, b, press("VO+End")); !reflect.DeepEqual(vo, append([]string{"Settings", "dialog", "with 2 items"}, closeBtn...)) {
		t.Errorf("VO+End with focus lost: VoiceOver %q", vo)
	}
	voSteps(t, b, []voKeyStep{{"VO+ArrowRight", []string{voSoundBoundary}}})
	// Closed: focus back on Open, the whole page is VoiceOver's again.
	browseStep(t, b, click("#close"))
	TakeAnnouncements(b)
	home := []string{"Home", "heading level 1", "You are currently on a heading level 1, inside of a main."}
	open := []string{"Open", "button", "You are currently on a button, inside of a main.", buttonHint}
	voSteps(t, b, []voKeyStep{
		{"VO+ArrowLeft", []string{"Zoom 100 percent"}},
		{"VO+ArrowLeft", home},
		{"VO+Command+Shift+H", []string{voSoundNotFound}},
		{"VO+Command+J", open},
		{"VO+Command+Shift+H", home},
		{"VO+A", []string{"Home", "heading level 1", "Zoom 100 percent", "Open", "button", "Plain", "button"}},
		{"VO+Q", []string{"Single-Key Quick Nav on"}},
		{"Shift+B", open},
		{"Shift+1", home},
		{"b", open},
		{"VO+Q", []string{"Single-Key Quick Nav off"}},
	})
}

// A native <dialog> opened with showModal() confines the VoiceOver cursor
// too: Chromium makes the page behind it inert, and it is the active modal
// dialog by Blink's rules (livemodal.go).
func TestE2EVoiceOverNativeModalCursor(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, pageServer(t, modalRulesPage), "/")
	browseStep(t, b, js("$('nd').showModal()")) // focus on its OK button
	TakeAnnouncements(b)
	voSteps(t, b, []voKeyStep{
		{"VO+ArrowRight", []string{voSoundBoundary}},
		{"VO+ArrowLeft", []string{"dialog", "You are currently on a dialog."}},
		{"VO+ArrowLeft", []string{voSoundBoundary}},
		{"VO+A", []string{"dialog", "OK", "button"}},
		{"VO+Command+Shift+J", []string{voSoundNotFound}}, // not Out, behind it
	})
}

// A dialog inside a landmark: Chromium makes the dialog's ancestors inert and
// ignored, so VoiceOver gets the dialog directly under the web area; the
// <main> around it is not an item, not in the "inside of" hint, and VO+End
// from the dialog stays on the dialog, the last top-level item (it does not
// enter it).
func TestE2EVoiceOverAriaModalInLandmark(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, pageServer(t, `<!doctype html><title>Landmark</title>
<nav><a href="#">Behind</a></nav><main><h1>Home</h1><div role=dialog aria-modal=true aria-label=Settings><h2>Options</h2><button id=close>Close</button></div><p>After</p></main>
<script>document.getElementById('close').focus()</script>`), "/")
	browseStep(t, b, js("document.getElementById('close').blur(),document.getElementById('close').focus()"))
	TakeAnnouncements(b)
	voSteps(t, b, []voKeyStep{
		{"VO+ArrowLeft", []string{"Options", "heading level 2", "You are currently on a heading level 2, inside of a dialog."}},
		{"VO+ArrowLeft", []string{"Settings", "dialog", "You are currently on a dialog.", "To enter this dialog, press Control-Option-Shift-Down Arrow."}},
		{"VO+ArrowLeft", []string{voSoundBoundary}},
		{"VO+End", []string{"Settings", "dialog", "You are currently on a dialog.", "To enter this dialog, press Control-Option-Shift-Down Arrow."}},
	})
}
