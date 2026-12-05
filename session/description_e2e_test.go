package session

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
)

// In browse mode NVDA speaks a description only where its
// getControlFieldSpeech does: an aria-describedby's on quick navigation and
// focus, not by line; an aria-description by line and in say all too, and
// entering a span NVDA otherwise doesn't announce.
func TestE2EBrowseDescription(t *testing.T) {
	e2e(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<!doctype html><title>Descriptions</title>
<p>Start</p>
<p><input aria-label="Name" aria-describedby="hint"></p>
<p id="hint">Enter your full name</p>
<p><input aria-label="Email" aria-description="Work address"></p>
<p>Visit <span aria-description="capital of France">Paris</span> soon</p>`)
	}))
	t.Cleanup(srv.Close)
	b := openAnnouncing(t, srv, "/")
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"))
	for _, want := range [][]string{
		{"Name", "edit"},
		{"Enter your full name"},
		{"Email", "edit", "Work address"},
		{"Visit", "capital of France", "Paris", "soon"},
	} {
		if nvda, _, _ := browseStep(t, b, press("ArrowDown")); !reflect.DeepEqual(nvda, want) {
			t.Errorf("ArrowDown: NVDA %q, want %q", nvda, want)
		}
	}
	browseStep(t, b, press("Control+Home"))
	if nvda, _, _ := browseStep(t, b, press("f")); !reflect.DeepEqual(nvda, []string{"Name", "edit", "Enter your full name"}) {
		t.Errorf("F: NVDA %q", nvda)
	}
	browseStep(t, b, press("Control+Home"))
	// The hint once, as its paragraph's text.
	if nvda, _, _ := browseStep(t, b, press("NVDA+ArrowDown")); !reflect.DeepEqual(nvda, []string{"Start", "Name", "edit",
		"Enter your full name", "Email", "edit", "Work address", "Visit", "capital of France", "Paris", "soon"}) {
		t.Errorf("say all: NVDA %q", nvda)
	}
	// Focus says the hint.
	browseStep(t, b, press("Control+Home"))
	if nvda, _, _ := browseStep(t, b, press("Tab")); !slices.Contains(nvda, "Enter your full name") {
		t.Errorf("Tab to Name: NVDA %q", nvda)
	}
}
