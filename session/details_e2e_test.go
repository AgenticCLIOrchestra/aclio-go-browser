package session

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
)

const detailsPage = `<!doctype html><title>Details</title>
<button id="save" aria-details="n1 n2">Save</button>
<button id="plain">Plain</button>
<div id="n1">First <img alt="chart" src="data:image/gif;base64,R0lGODlhAQABAAAAACw="> note, total <input aria-label="Total" value="42"><span aria-live="off">muted</span></div>
<div id="n2" role="comment">Second</div>`

// NVDA+D reports the first aria-details target, then, pressed again on the
// same element, the next (after the last, the first again). A summary is
// NVDA's text of the target: its text with each object's text in place (an
// image's name, a field's value), an aria-live="off" part left out.
func TestE2EDetailsCycling(t *testing.T) {
	e2e(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, detailsPage)
	}))
	t.Cleanup(srv.Close)
	b := openAnnouncing(t, srv, "/details")
	if err := b.active.Focus("#save"); err != nil {
		t.Fatal(err)
	}
	browseStep(t, b)
	first := []string{"First chart note, total 42"}
	for i, want := range [][]string{first, {"Second"}, first} {
		if nvda, _, _ := browseStep(t, b, press("NVDA+d")); !reflect.DeepEqual(nvda, want) {
			t.Errorf("press %d: NVDA %q, want %q", i+1, nvda, want)
		}
	}
	// Another action between doesn't matter: the same element goes on.
	browseStep(t, b, nvdaMode(action.NVDAModeFocus))
	if nvda, _, _ := browseStep(t, b, press("NVDA+d")); !reflect.DeepEqual(nvda, []string{"Second"}) {
		t.Errorf("after another action: NVDA %q, want Second", nvda)
	}
	// Another element starts again; one with none has no details.
	if err := b.active.Focus("#plain"); err != nil {
		t.Fatal(err)
	}
	browseStep(t, b)
	if nvda, _, _ := browseStep(t, b, press("NVDA+d")); !reflect.DeepEqual(nvda, []string{"No additional details"}) {
		t.Errorf("plain: NVDA %q", nvda)
	}
	if err := b.active.Focus("#save"); err != nil {
		t.Fatal(err)
	}
	browseStep(t, b)
	if nvda, _, _ := browseStep(t, b, press("NVDA+d")); !reflect.DeepEqual(nvda, first) {
		t.Errorf("back on Save: NVDA %q, want the first again", nvda)
	}
}
