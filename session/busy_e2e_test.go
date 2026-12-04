package session

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
)

// aria-busy on the focused element: Chromium's busy state, which NVDA says
// ("busy"), in its state order.
func TestE2EBusyState(t *testing.T) {
	e2e(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<!doctype html><title>Busy</title><button aria-busy="true">Load</button>`)
	}))
	t.Cleanup(srv.Close)
	b := openAnnouncing(t, srv, "/")
	if nvda, _, _ := browseStep(t, b, nvdaMode(action.NVDAModeFocus), press("Tab")); !reflect.DeepEqual(nvda, []string{"Load", "button", "busy"}) {
		t.Errorf("focus: NVDA %q", nvda)
	}
}
