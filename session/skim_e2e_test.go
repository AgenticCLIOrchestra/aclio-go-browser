package session

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// Skim reading (allowSkimReadingInSayAll): a quick navigation key during
// say all moves, then say all goes on from there; off (the default), the
// key stops say all.
func TestE2ESkimReading(t *testing.T) {
	e2e(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<!doctype html><title>Skim</title><p>One</p><p>Two</p><h2>Middle</h2><p>Three</p><p>Four</p>`)
	}))
	t.Cleanup(srv.Close)
	b := openAnnouncing(t, srv, "/")
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse))
	last := func(nvda []string, n int) []string {
		if len(nvda) < n {
			return nvda
		}
		return nvda[len(nvda)-n:]
	}
	nvda, _, _ := browseStep(t, b, press("Control+Home"), press("NVDA+ArrowDown"), press("h"))
	if got := last(nvda, 3); !reflect.DeepEqual(got, []string{"Middle", "heading", "level 2"}) {
		t.Errorf("off: say all then H: NVDA ends %q, want the heading only", got)
	}
	set := preset.NVDADefaults()
	set.AllowSkimReadingInSayAll = true
	SetNVDASettings(b, &set)
	nvda, _, _ = browseStep(t, b, press("Control+Home"), press("NVDA+ArrowDown"), press("h"))
	// The heading, then say all again from its line to the end.
	if got := last(nvda, 8); !reflect.DeepEqual(got, []string{"Middle", "heading", "level 2", "heading", "level 2", "Middle", "Three", "Four"}) {
		t.Errorf("on: say all then H: NVDA ends %q, want say all on to the end", got)
	}
}
