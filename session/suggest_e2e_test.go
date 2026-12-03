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
<script>
const c = document.getElementById('c'), l = document.getElementById('l');
c.addEventListener('input', () => { const on = c.value !== ''; l.hidden = !on; c.setAttribute('aria-expanded', on); });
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
}
