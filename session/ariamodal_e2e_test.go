package session

import (
	"reflect"
	"testing"
)

// modalPage has live regions behind and inside an aria-modal dialog, and a
// non-modal dialog, with helpers to update each.
const modalPage = `<!doctype html><title>Modal</title>
<main>
  <p id="zoom" role="status">Zoom 100%</p>
  <button id="open">Open</button>
  <button id="plain">Plain</button>
</main>
<div id="dlg" role="dialog" aria-modal="true" aria-label="Settings" hidden>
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
		{"behind the modal", "zoom(110)", []string{"Zoom 110%"}, nil},
		{"inside the modal", "inner('Saved')", []string{"Saved"}, []string{"Saved"}},
		{"after closing", "document.getElementById('close').click(); zoom(120)", nil, []string{"Zoom 120%"}},
		{"behind a non-modal dialog", "document.getElementById('plain').click(); zoom(130)", nil, []string{"Zoom 130%"}},
	} {
		nvda, vo, _ := browseStep(t, b, js(c.code))
		// Only the live region's words are compared: focus moves say more.
		live := func(said []string) []string {
			var out []string
			for _, s := range said {
				if s == "Zoom 110%" || s == "Zoom 120%" || s == "Zoom 130%" || s == "Saved" {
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
