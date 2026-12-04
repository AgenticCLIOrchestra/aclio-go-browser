package session

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
)

// Alt+ArrowDown / Alt+ArrowUp in browse mode on a control that takes them
// itself (browseMode's collapseOrExpandControl): NVDA focuses it, saying
// nothing, and hands it the key; a collapsed one puts NVDA in focus mode,
// with its sound, then the page expands it ("expanded"). Focus landing on
// it again brings NVDA back to browse mode. Anywhere else the keys move by
// sentence.
func TestE2ECollapseOrExpand(t *testing.T) {
	e2e(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<!doctype html><title>Expand</title>
<p>Pick a city.</p>
<label for="c">City</label> <input id="c" role="combobox" aria-expanded="false" aria-controls="l">
<ul id="l" role="listbox" hidden><li role="option">Paris</li></ul>
<p>The end.</p>
<script>
const c = document.getElementById('c'), l = document.getElementById('l');
c.addEventListener('keydown', (e) => {
  if (e.altKey && (e.key === 'ArrowDown' || e.key === 'ArrowUp')) {
    const open = e.key === 'ArrowDown'; l.hidden = !open; c.setAttribute('aria-expanded', open);
    e.preventDefault();
  }
  if (e.key === 'Enter') { l.hidden = true; c.setAttribute('aria-expanded', false); c.blur(); setTimeout(() => c.focus(), 20); }
});
</script>`)
	}))
	t.Cleanup(srv.Close)
	b := openAnnouncing(t, srv, "/")
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"))
	if nvda, _, _ := browseStep(t, b, press("Alt+ArrowDown")); !reflect.DeepEqual(nvda, []string{"City", "combo box", "collapsed"}) {
		t.Errorf("Alt+ArrowDown on text: NVDA %q, want the next sentence", nvda)
	}
	// On the label, NVDA moves by sentence too; F puts the cursor on the
	// field itself.
	browseStep(t, b, press("f"))
	nvda, _, results := browseStep(t, b, press("Alt+ArrowDown"))
	if !reflect.DeepEqual(nvda, []string{"(sound: focus mode)", "expanded"}) || len(results) != 1 {
		t.Errorf("Alt+ArrowDown on the combo box: NVDA %q, results %q", nvda, results)
	}
	if got := NVDAMode(b); got != action.NVDAModeFocus {
		t.Errorf("mode = %q, want focus", got)
	}
	wait := action.Action{Type: action.TypeWait, Data: action.Wait{Milliseconds: 100}}
	// The page collapses it, then focus leaves it and comes back.
	if nvda, _, _ := browseStep(t, b, press("Enter"), wait); !reflect.DeepEqual(nvda, []string{"(sound: browse mode)", "City", "combo box", "collapsed", "blank"}) { // an empty editable combo box
		t.Errorf("Enter, focus back on it: NVDA %q", nvda)
	}
	if got := NVDAMode(b); got != action.NVDAModeBrowse {
		t.Errorf("mode after focus returned = %q, want browse", got)
	}
}
