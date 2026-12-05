package session

import (
	"reflect"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
)

// inPlacePage has a field whose aria-describedby error the page rewrites on
// Enter, a toggle button whose text changes (aria-pressed set to the same
// value), a button whose aria-label changes, one named by an
// aria-labelledby target whose text changes, and a button in a column
// header that sorts it.
const inPlacePage = `<!doctype html><title>In place</title>
<label for="email">Email</label> <input id="email" aria-describedby="err"> <span id="err">Required</span>
<button id="play" aria-pressed="false">Play</button>
<button id="mute" aria-label="Mute">x</button>
<button id="count" aria-labelledby="n">+</button> <span id="n">3 items</span>
<table><tr><th aria-sort="none"><button id="sort">Name</button></th></tr><tr><td>Ann</td></tr></table>
<script>
document.getElementById('email').addEventListener('keydown', (e) => {
  if (e.key === 'Enter') document.getElementById('err').textContent = 'Enter an email address with at sign';
});
document.getElementById('play').addEventListener('click', (e) => {
  e.target.textContent = 'Pause'; e.target.setAttribute('aria-pressed', 'false');
});
document.getElementById('mute').addEventListener('click', (e) => e.target.setAttribute('aria-label', 'Unmute'));
document.getElementById('count').addEventListener('click', () => { document.getElementById('n').textContent = '4 items'; });
document.getElementById('sort').addEventListener('click', (e) => e.target.closest('th').setAttribute('aria-sort', 'ascending'));
</script>`

// Changes in place as NVDA hears them from Chromium: a changed description
// is spoken (descriptionChange); a name change only when the name doesn't
// come from contents (Chromium fires no NAMECHANGE then), so a button's
// text going "Play" → "Pause" is silent; a focus ancestor's state change is
// spoken (stateChange, #10890), "sorted ascending". VoiceOver says what it
// said before: the name changes of the focused element, nothing for the
// rest.
func TestE2EInPlaceChanges(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, pageServer(t, inPlacePage), "/")
	browseStep(t, b, nvdaMode(action.NVDAModeFocus))
	for _, c := range []struct {
		name     string
		focus    string
		act      action.Action
		nvda, vo []string
	}{
		{"describedby error rewritten", "#email", press("Enter"), []string{"Enter an email address with at sign"}, []string{}},
		{"button text from contents", "#play", press("Enter"), []string{}, []string{"Pause"}},
		{"aria-label changed", "#mute", press("Enter"), []string{"Unmute"}, []string{"Unmute"}},
		{"labelledby target text changed", "#count", press("Enter"), []string{"4 items"}, []string{}},
		{"column header sorted", "#sort", press("Enter"), []string{"sorted ascending"}, []string{}},
	} {
		if err := b.active.Focus(c.focus); err != nil {
			t.Fatal(err)
		}
		browseStep(t, b)
		nvda, vo, _ := browseStep(t, b, c.act)
		if !reflect.DeepEqual(nvda, c.nvda) {
			t.Errorf("%s: NVDA %q, want %q", c.name, nvda, c.nvda)
		}
		if !reflect.DeepEqual(vo, c.vo) {
			t.Errorf("%s: VoiceOver %q, want %q", c.name, vo, c.vo)
		}
	}
}
