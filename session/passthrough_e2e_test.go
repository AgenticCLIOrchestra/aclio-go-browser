package session

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
)

// Browse mode's passThrough keys (Control, Shift, Control+Shift or Alt
// with Enter, the Applications key, Shift+F10): NVDA focuses the element at
// its cursor, saying nothing, and the key reaches the page there; Enter
// alone still activates. The page's own answer (a status) is heard; then,
// the page not cancelling the contextmenu event Shift+F10 fires, Chrome's
// context menu takes focus on its first item, NVDA cutting the status off
// (chromeui.go), and Escape closes it.
func TestE2EPassThroughKeys(t *testing.T) {
	e2e(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<!doctype html><title>Pass</title>
<p>Intro</p>
<button type="button" id="b">Save</button>
<div role="status" id="s"></div>
<script>
document.getElementById('b').addEventListener('keydown', (e) => {
  if (e.key !== 'Enter' && e.key !== 'F10' && e.key !== 'ContextMenu') return;
  const mods = (e.ctrlKey ? 'control ' : '') + (e.shiftKey ? 'shift ' : '') + (e.altKey ? 'alt ' : '');
  document.getElementById('s').textContent = 'got ' + mods + e.key + (document.activeElement === e.target ? ' focused' : '');
});
</script>`)
	}))
	t.Cleanup(srv.Close)
	b := openAnnouncing(t, srv, "/")
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"))
	browseStep(t, b, press("b"))
	wait := action.Action{Type: action.TypeWait, Data: action.Wait{Milliseconds: 100}}
	for _, s := range []struct {
		key  string
		want []string
	}{
		{"Shift+Enter", []string{"got shift Enter focused"}},
		{"Control+Enter", []string{"got control Enter focused"}},
		{"Shift+F10", []string{"got shift F 10 focused", "Back Alt plus Left Arrow", "B"}},
	} {
		if nvda, _, _ := browseStep(t, b, press(s.key), wait); !reflect.DeepEqual(nvda, s.want) {
			t.Errorf("%s: NVDA %q, want %q", s.key, nvda, s.want)
		}
		if got := NVDAMode(b); got != action.NVDAModeBrowse {
			t.Errorf("%s: mode %q, want browse", s.key, got)
		}
	}
	if !chromeMenuOpen(b) {
		t.Fatal("Shift+F10: Chrome's context menu didn't open")
	}
	browseStep(t, b, press("Escape"))
	if chromeMenuOpen(b) || NVDAMode(b) != action.NVDAModeBrowse {
		t.Errorf("Escape: menu %v, mode %q", chromeMenuOpen(b), NVDAMode(b))
	}
}
