package session

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
)

// Chrome's print preview (printpreview.go): a page's window.print() from a
// button, and Control+P in browse and focus mode, open it; NVDA says the
// dialog and its focused Print button, Tab and Shift+Tab go round
// Destination, Print and Cancel, Escape or Enter on Cancel or Print close
// it, and NVDA says focus coming back to the document. VoiceOver hears
// nothing of it. A page cancelling Control+P's keydown keeps it closed.
func TestE2EPrintDialog(t *testing.T) {
	e2e(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<!doctype html><title>Invoice</title><main>
<p>Invoice 42</p>
<button id="p" onclick="window.printed = (window.printed || 0) + 1; window.print(); window.after = true">Print invoice</button>
<button id="o">Other</button>
</main>
<script>addEventListener('keydown', (e) => { if (window.block && e.ctrlKey && e.key.toLowerCase() === 'p') e.preventDefault(); });</script>`)
	}))
	t.Cleanup(srv.Close)
	b := openAnnouncing(t, srv, "/")
	opened := []string{"Print", "dialog", "Print", "button"}
	destination := []string{"Destination", "combo box", "Microsoft Print to PDF", "collapsed"}
	open := func(what string, as ...action.Action) {
		t.Helper()
		nvda, vo, results := browseStep(t, b, as...)
		if !slices.Equal(nvda, opened) || len(vo) != 0 {
			t.Errorf("%s: NVDA %q, VoiceOver %q; want NVDA %q, VoiceOver nothing", what, nvda, vo, opened)
		}
		if len(results) == 0 || !strings.Contains(results[len(results)-1], "print preview") || !strings.Contains(results[len(results)-1], "Printing itself isn't simulated") {
			t.Errorf("%s: results %q", what, results)
		}
		if !dialogOpen(gateOf(b)) {
			t.Fatalf("%s: no print preview", what)
		}
	}
	closed := func(what string) {
		t.Helper()
		if dialogOpen(gateOf(b)) {
			t.Fatalf("%s: the print preview is still open", what)
		}
	}

	// In browse mode, NVDA says the document, then the line at its cursor.
	browseBack := []string{"Invoice", "document", "button", "Print invoice", "button", "Other"}

	// window.print() from a button, in browse mode: Enter on it.
	browseStep(t, b, js(`document.getElementById('p').focus()`), nvdaMode(action.NVDAModeBrowse))
	open("Enter on Print invoice", press("Enter"))
	if v, _ := b.active.Evaluate(`window.printed`); v != 1 {
		t.Errorf("the button's handler ran %v times", v)
	}
	if d := Perform(b, []action.Action{click("#o")}); d[0].Succeeded || d[0].Reason == nil || !strings.Contains(*d[0].Reason, "print preview") {
		t.Errorf("a click with the print preview open: %+v", d[0])
	}
	for _, s := range []struct {
		key  string
		nvda []string
	}{
		{"Tab", []string{"Cancel", "button"}},
		{"Tab", destination},
		{"Tab", []string{"Print", "button"}},
		{"Shift+Tab", destination},
		{"Shift+Tab", []string{"Cancel", "button"}},
		{"NVDA+t", []string{"Print"}},
		{"a", nil},
	} {
		if nvda, vo, _ := browseStep(t, b, press(s.key)); !slices.Equal(nvda, s.nvda) || len(vo) != 0 {
			t.Errorf("%s in the print preview: NVDA %q, VoiceOver %q, want %q, nothing", s.key, nvda, vo, s.nvda)
		}
	}
	if nvda, vo, _ := browseStep(t, b, press("VO+ArrowRight")); len(nvda) != 0 || len(vo) != 0 || !dialogOpen(gateOf(b)) {
		t.Errorf("VO+ArrowRight in the print preview: NVDA %q, VoiceOver %q", nvda, vo)
	}
	// Escape: focus back in the document, in browse mode the document then
	// the line at the cursor; VoiceOver says nothing.
	nvda, vo, results := browseStep(t, b, press("Escape"))
	closed("Escape")
	if want := browseBack; !slices.Equal(nvda, want) || len(vo) != 0 {
		t.Errorf("Escape: NVDA %q, VoiceOver %q, want %q, nothing", nvda, vo, want)
	}
	if len(results) != 1 || !strings.Contains(results[0], "without printing") {
		t.Errorf("Escape: results %q", results)
	}

	// Control+P in browse mode; Enter on Cancel closes it.
	open("Control+P in browse mode", press("Control+P"))
	browseStep(t, b, press("Tab"))
	nvda, vo, results = browseStep(t, b, press("Enter"))
	closed("Cancel")
	if want := browseBack; !slices.Equal(nvda, want) || len(vo) != 0 || len(results) != 1 || !strings.Contains(results[0], "Pressed Cancel") {
		t.Errorf("Cancel: NVDA %q, VoiceOver %q, results %q", nvda, vo, results)
	}

	// Control+P in focus mode; Enter on Print closes it, printing nothing.
	browseStep(t, b, nvdaMode(action.NVDAModeFocus))
	open("Control+P in focus mode", press("Control+P"))
	nvda, vo, results = browseStep(t, b, press("Enter"))
	closed("Print")
	if want := []string{"Invoice", "document", "main landmark", "Print invoice", "button"}; !slices.Equal(nvda, want) || len(vo) != 0 {
		t.Errorf("Print in focus mode: NVDA %q, VoiceOver %q, want %q, nothing", nvda, vo, want)
	}
	if len(results) != 1 || !strings.Contains(results[0], "Pressed Print") || !strings.Contains(results[0], "isn't simulated") {
		t.Errorf("Print: results %q", results)
	}

	// The page cancels Control+P's keydown: Chrome opens nothing.
	browseStep(t, b, js(`window.block = true`))
	nvda, vo, results = browseStep(t, b, press("Control+P"))
	if dialogOpen(gateOf(b)) || len(nvda) != 0 || len(vo) != 0 || len(results) != 1 || !strings.Contains(results[0], "cancelled") {
		t.Errorf("Control+P cancelled: NVDA %q, VoiceOver %q, results %q", nvda, vo, results)
	}

	// A click opens it too; VoiceOver's hint for the frozen page is dropped.
	open("click on Print invoice", click("#p"))
	browseStep(t, b, press("Escape"))
	closed("Escape")
}
