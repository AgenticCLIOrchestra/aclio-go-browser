package session

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
)

// A field's suggestions opening and closing: Chromium changes the combo
// box's expanded state, which NVDA, the combo box being focused, speaks
// (stateChange), after the typed character or, on Backspace, the character
// deleted (its script speaks that before the queued events run). NVDA's
// suggestion sounds play only for UIA's controllerFor event, never over
// IA2 in a browser, so there are none.
func TestE2ESuggestions(t *testing.T) {
	e2e(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<!doctype html><title>Suggest</title>
<label for="c">City</label><input id="c" role="combobox" aria-expanded="false" aria-autocomplete="list" aria-controls="l">
<ul id="l" role="listbox" hidden><li role="option">Paris</li><li role="option">Prague</li></ul>
<label for="k">Country</label><input id="k" role="combobox" aria-expanded="false" aria-autocomplete="inline">
<script>
const c = document.getElementById('c'), l = document.getElementById('l');
c.addEventListener('input', () => { const on = c.value !== ''; l.hidden = !on; c.setAttribute('aria-expanded', on); });
// An inline autocomplete: the rest of the first match typed in, selected.
const k = document.getElementById('k'), names = ['Canada', 'Chile'];
k.addEventListener('input', (e) => {
  if (e.inputType !== 'insertText') return;
  const typed = k.value.slice(0, k.selectionStart);
  const m = names.find((n) => n.length > typed.length && n.toLowerCase().startsWith(typed.toLowerCase()));
  if (!m) return;
  k.value = typed + m.slice(typed.length);
  k.setSelectionRange(typed.length, k.value.length);
});
</script>`)
	}))
	t.Cleanup(srv.Close)
	b := openAnnouncing(t, srv, "/")
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Tab"))
	for _, s := range []struct {
		key  string
		want []string
	}{
		{"p", []string{"p", "expanded"}},
		{"Backspace", []string{"p", "collapsed"}},
	} {
		if nvda, _, _ := browseStep(t, b, press(s.key)); !reflect.DeepEqual(nvda, s.want) {
			t.Errorf("%s: NVDA %q, want %q", s.key, nvda, s.want)
		}
	}
	// An inline autocomplete selecting its completion: NVDA's auto select
	// detection speaks the whole new selection, the text having changed
	// (generalize), after the typed character; typed on, the selection that
	// shrank "… selected instead"; Backspace, the character before the caret
	// (the selection's end), then "selection removed".
	browseStep(t, b, press("Tab"))
	for _, s := range []struct {
		label string
		do    action.Action
		want  []string
	}{
		{"C", typeText("#k", "C"), []string{"C", "anada selected"}},
		{"a", press("a"), []string{"a", "nada selected instead"}},
		{"n", press("n"), []string{"n", "ada selected instead"}},
		{"Backspace", press("Backspace"), []string{"a", "selection removed"}},
		{"ArrowLeft", press("ArrowLeft"), []string{"n"}},
		{"Shift+End", press("Shift+End"), []string{"n selected"}},
	} {
		if nvda, _, _ := browseStep(t, b, s.do); !reflect.DeepEqual(nvda, s.want) {
			t.Errorf("inline %s: NVDA %q, want %q", s.label, nvda, s.want)
		}
	}
	if v, _ := b.active.Evaluate(`() => document.getElementById('k').value`); v != "Can" {
		t.Errorf("value %q, want Can", v)
	}
}
