package session

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
)

// Tab in browse mode (browseMode's _tabOverride): with NVDA's cursor moved
// away from the focus by the arrows, Tab focuses the next focusable element
// after the cursor, not after the focus; right after focus moved, the
// page's own order goes on.
func TestE2ETabOverride(t *testing.T) {
	e2e(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<!doctype html><title>Tab</title>
<p><a href="#1">One</a></p>
<p><a href="#2">Two</a></p>
<p>Some text</p>
<p><a href="#3">Three</a></p>`)
	}))
	t.Cleanup(srv.Close)
	b := openAnnouncing(t, srv, "/")
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"))
	focused := func() string {
		v, _ := b.active.Evaluate(`() => document.activeElement.textContent`)
		s, _ := v.(string)
		return s
	}
	// The cursor on One, which isn't focused: the next focusable after it.
	browseStep(t, b, press("Tab"))
	if got := focused(); got != "Two" {
		t.Fatalf("Tab from One: focus on %q, want Two", got)
	}
	// Back on One by arrow: Tab goes to Two again (focused: NVDA reads it),
	// where the page's order would go to Three.
	browseStep(t, b, press("ArrowUp"))
	nvda, _, _ := browseStep(t, b, press("Tab"))
	if got := focused(); got != "Two" || !reflect.DeepEqual(nvda, []string{"Two", "same page", "link"}) {
		t.Errorf("Tab from the cursor: focus on %q, NVDA %q; want Two read", got, nvda)
	}
	// Right after focus moved: the page's own order.
	browseStep(t, b, press("Tab"), press("Shift+Tab"))
	if got := focused(); got != "Two" {
		t.Errorf("Tab then Shift+Tab after focus moved: focus on %q, want Two (the page's order)", got)
	}
}
