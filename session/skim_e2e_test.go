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
	nvda, _, _ := browseStep(t, b, press("Control+Home"), press("NVDA+ArrowDown"), press("h"))
	if got := last(nvda, 3); !reflect.DeepEqual(got, []string{"Middle", "heading", "level 2"}) {
		t.Errorf("off: say all then H: NVDA ends %q, want the heading only", got)
	}
	set := preset.NVDADefaults()
	set.AllowSkimReadingInSayAll = true
	SetNVDASettings(b, &set)
	nvda, _, _ = browseStep(t, b, press("Control+Home"), press("NVDA+ArrowDown"), press("h"))
	// After the say all cut off (to Four), say all again from the heading's
	// line to the end, the heading not reported by the key first
	// (willSayAllResume).
	if got, want := last(nvda, 6), []string{"Four", "heading", "level 2", "Middle", "Three", "Four"}; !reflect.DeepEqual(got, want) {
		t.Errorf("on: say all then H: NVDA ends %q, want %q", got, want)
	}
	// No next heading: the key's message stays, and say all goes on from
	// the cursor, where it was.
	nvda, _, _ = browseStep(t, b, press("NVDA+ArrowDown"), press("h"))
	if got, want := last(nvda, 2), []string{"no next heading", "Four"}; !reflect.DeepEqual(got, want) {
		t.Errorf("on: say all then H with none after: NVDA ends %q, want %q", got, want)
	}
	// NVDA+F3 finding nothing: the message stays too (doFindText doesn't
	// look at willSayAllResume), and say all goes on from the cursor.
	browseStep(t, b, press("Control+Home"), press("NVDA+Control+F"), typeKeys("Four"), press("Enter"))
	nvda, _, _ = browseStep(t, b, press("NVDA+ArrowDown"), press("NVDA+F3"))
	if got, want := last(nvda, 2), []string{"No next occurrence", "Four"}; !reflect.DeepEqual(got, want) {
		t.Errorf("on: say all then NVDA+F3 with none after: NVDA ends %q, want %q", got, want)
	}
}

// last is the last n items of said (all of it when shorter): what follows
// a say all cut off in the same step.
func last(said []string, n int) []string {
	if len(said) < n {
		return said
	}
	return said[len(said)-n:]
}

// Skim reading in a focused field: a move by line during say all there
// moves the caret without reading its line, and say all goes on from the
// caret; a move by character stops it.
func TestE2EFieldSkimReading(t *testing.T) {
	e2e(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<!doctype html><title>Skim</title><textarea aria-label="Notes" rows="6">One
Two
Three
Four</textarea>`)
	}))
	t.Cleanup(srv.Close)
	b := openAnnouncing(t, srv, "/")
	set := preset.NVDADefaults()
	set.AllowSkimReadingInSayAll = true
	SetNVDASettings(b, &set)
	browseStep(t, b, press("Tab"))
	home := func() { b.active.Evaluate(`() => document.activeElement.setSelectionRange(0, 0)`) }
	home()
	// Say all (to Four) cut off before any was heard, the caret is back at
	// One: Down arrow goes to Two, unread, and say all reads from there.
	if nvda, _, _ := browseStep(t, b, press("NVDA+ArrowDown"), press("ArrowDown")); !reflect.DeepEqual(last(nvda, 4), []string{"Four", "Two", "Three", "Four"}) {
		t.Errorf("say all then Down arrow: NVDA %q, want say all on from Two", nvda)
	}
	home()
	if nvda, _, _ := browseStep(t, b, press("NVDA+ArrowDown"), press("ArrowRight")); !reflect.DeepEqual(last(nvda, 2), []string{"Four", "n"}) {
		t.Errorf("say all then Right arrow: NVDA %q, want the character only", nvda)
	}
	// Off (the default), Down arrow stops say all and reads its line.
	SetNVDASettings(b, nil)
	home()
	if nvda, _, _ := browseStep(t, b, press("NVDA+ArrowDown"), press("ArrowDown")); !reflect.DeepEqual(last(nvda, 2), []string{"Four", "Two"}) {
		t.Errorf("off: say all then Down arrow: NVDA %q, want the line only", nvda)
	}
}
