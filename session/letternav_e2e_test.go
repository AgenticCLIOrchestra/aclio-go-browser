package session

import (
	"reflect"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
)

// NVDA+Shift+Space turns single letter navigation off: character keys
// (letters, punctuation, Space) then reach the page, while the other
// browse mode keys stay NVDA's; on again, letters jump. A new page starts
// with it on.
func TestE2ESingleLetterNavigation(t *testing.T) {
	e2e(t)
	srv := liveServer(t)
	b := openAnnouncing(t, srv, "/doc")
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"))
	keys := func() []string {
		t.Helper()
		v, err := b.active.Evaluate(`() => window.keys.splice(0)`)
		if err != nil {
			t.Fatal(err)
		}
		var out []string
		for _, k := range v.([]any) {
			out = append(out, k.(string))
		}
		return out
	}
	keys()
	if nvda, _, _ := browseStep(t, b, press("NVDA+Shift+Space")); !reflect.DeepEqual(nvda, []string{"Single letter navigation off"}) {
		t.Errorf("NVDA+Shift+Space: NVDA %q", nvda)
	}
	if got := NVDAMode(b); got != action.NVDAModeBrowse {
		t.Errorf("mode = %q, want browse still", got)
	}
	keys()
	// z has no command: with letters off it reaches the page, unbeeped
	// (getAlternativeScript returns None before trapping).
	for _, k := range []string{"h", "Shift+H", ",", "Space", "z"} {
		if nvda, _, results := browseStep(t, b, press(k)); len(nvda) != 0 || len(results) != 0 {
			t.Errorf("%q with letters off: NVDA %q, results %q", k, nvda, results)
		}
	}
	if got, want := keys(), []string{"h", "Shift", "H", ",", " ", "z"}; !reflect.DeepEqual(got, want) {
		t.Errorf("the page got %q, want %q", got, want)
	}
	if nvda, _, _ := browseStep(t, b, press("ArrowDown")); len(nvda) == 0 {
		t.Error("ArrowDown didn't read a line with letters off")
	}
	if nvda, _, _ := browseStep(t, b, press("NVDA+Shift+Space")); !reflect.DeepEqual(nvda, []string{"Single letter navigation on"}) {
		t.Errorf("NVDA+Shift+Space again: NVDA %q", nvda)
	}
	if nvda, _, _ := browseStep(t, b, press("h")); !reflect.DeepEqual(nvda, []string{"Search", "heading", "level 2"}) {
		t.Errorf("h with letters on: NVDA %q", nvda)
	}

	// Off again, then a new page: on.
	browseStep(t, b, press("NVDA+Shift+Space"))
	browseStep(t, b, goTo(srv.URL+"/doc"), press("Control+Home"))
	if nvda, _, _ := browseStep(t, b, press("h")); !reflect.DeepEqual(nvda, []string{"Search", "heading", "level 2"}) {
		t.Errorf("h on a new page: NVDA %q", nvda)
	}
}
