package session

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
)

// Say all (NVDA+ArrowDown) reads to the end of the page, however long, and
// leaves the cursor on the last line.
func TestE2ESayAllToEnd(t *testing.T) {
	e2e(t)
	var page strings.Builder
	page.WriteString(`<!doctype html><title>Many</title>`)
	for i := 1; i <= 250; i++ {
		fmt.Fprintf(&page, "<p>Line %d</p>", i)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, page.String())
	}))
	t.Cleanup(srv.Close)
	b := openAnnouncing(t, srv, "/")
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"))
	nvda, _, results := browseStep(t, b, press("NVDA+ArrowDown"))
	if len(nvda) != 250 || nvda[0] != "Line 1" || nvda[249] != "Line 250" {
		t.Errorf("say all: %d items, %q … %q", len(nvda), nvda[0], nvda[len(nvda)-1])
	}
	if !reflect.DeepEqual(results, []string{"NVDA read 250 lines with say all, to the end of the page."}) {
		t.Errorf("results %q", results)
	}
	if nvda, _, _ := browseStep(t, b, press("NVDA+ArrowUp")); !reflect.DeepEqual(nvda, []string{"Line 250"}) {
		t.Errorf("NVDA+ArrowUp after: %q", nvda)
	}
}

// A key in the same batch cuts say all off before any of it is heard, and
// NVDA's cursor stays where say all started (say all moves it line by line
// as it speaks); in a later batch, or after a wait, say all was heard to
// the end and the cursor is on the last line.
func TestE2ESayAllCutOff(t *testing.T) {
	e2e(t)
	var page strings.Builder
	page.WriteString(`<!doctype html><title>Lines</title>`)
	for i := 1; i <= 10; i++ {
		fmt.Fprintf(&page, "<p>Line %d</p>", i)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, page.String())
	}))
	t.Cleanup(srv.Close)
	b := openAnnouncing(t, srv, "/")
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"), press("ArrowDown")) // Line 2
	last := func(nvda []string) string {
		if len(nvda) == 0 {
			return ""
		}
		return nvda[len(nvda)-1]
	}
	if nvda, _, _ := browseStep(t, b, press("NVDA+ArrowDown"), press("ArrowDown")); last(nvda) != "Line 3" {
		t.Errorf("say all cut off by ArrowDown: then %q, want Line 3 (the cursor stayed on Line 2)", last(nvda))
	}
	browseStep(t, b, press("NVDA+ArrowDown"))
	if nvda, _, _ := browseStep(t, b, press("ArrowUp")); last(nvda) != "Line 9" {
		t.Errorf("say all heard, then ArrowUp: %q, want Line 9", last(nvda))
	}
	wait := action.Action{Type: action.TypeWait, Data: action.Wait{Milliseconds: 10}}
	if nvda, _, _ := browseStep(t, b, press("Control+Home"), press("NVDA+ArrowDown"), wait, press("ArrowUp")); last(nvda) != "Line 9" {
		t.Errorf("say all, a wait, then ArrowUp: %q, want Line 9", last(nvda))
	}
}

// NVDA+F pressed twice shows the formatting in a browseable message, saying
// nothing; a third time does nothing. NVDA+Shift+F (at the review cursor)
// does the same. Another key in between starts over.
func TestE2EFormattingTwice(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/doc")
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"))
	shown := "NVDA showed the formatting in a window of its own (a browseable message titled \"Formatting\"), saying nothing; the key didn't reach the page."
	for _, k := range []string{"NVDA+f", "NVDA+Shift+f"} {
		if nvda, _, _ := browseStep(t, b, press(k)); len(nvda) != 1 {
			t.Errorf("%s: NVDA %q, want the formatting", k, nvda)
		}
		if nvda, _, results := browseStep(t, b, press(k)); len(nvda) != 0 || !reflect.DeepEqual(results, []string{shown}) {
			t.Errorf("%s twice: NVDA %q, results %q", k, nvda, results)
		}
		if nvda, _, results := browseStep(t, b, press(k)); len(nvda) != 0 || !reflect.DeepEqual(results, []string{"NVDA did nothing more; the key didn't reach the page."}) {
			t.Errorf("%s three times: NVDA %q, results %q", k, nvda, results)
		}
		browseStep(t, b, press("ArrowDown"))
		if nvda, _, _ := browseStep(t, b, press(k)); len(nvda) != 1 {
			t.Errorf("%s after another key: NVDA %q, want the formatting", k, nvda)
		}
		browseStep(t, b, press("Control+Home"))
	}
}
