package session

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
)

// NVDA switches to focus mode on anything with the EDITABLE state, whatever
// its role (browseMode.shouldPassThrough): a contenteditable <div>, <p> or
// <h2> with no role="textbox". Tab to one switches, and a key typed then
// reaches the editor; Enter on the editor's text, which can't take focus
// itself, focuses the editing host and switches too.
func TestE2ENVDAContentEditablePassThrough(t *testing.T) {
	e2e(t)
	for _, editor := range []string{
		`<div contenteditable="true" id="ed" aria-label="Notes"><p>Hello</p></div>`,
		`<p contenteditable="true" id="ed">Hello</p>`,
		`<h2 contenteditable="true" id="ed">Hello</h2>`,
	} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/html")
			fmt.Fprintf(w, `<!doctype html><title>Editor</title><p>Start</p>%s<p>End</p>`, editor)
		}))
		t.Cleanup(srv.Close)
		active := func(b *Browser) string {
			v, _ := b.active.Evaluate(`() => document.activeElement.id`)
			s, _ := v.(string)
			return s
		}

		b := openAnnouncing(t, srv, "/")
		browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"))
		nvda, _, _ := browseStep(t, b, press("Tab"))
		if NVDAMode(b) != action.NVDAModeFocus || len(nvda) == 0 || nvda[0] != "(sound: focus mode)" {
			t.Errorf("%s, Tab: mode %q, NVDA %q, want focus mode with its sound first", editor, NVDAMode(b), nvda)
		}
		browseStep(t, b, press("a"))
		if v, _ := b.active.Evaluate(`() => document.getElementById('ed').textContent`); v == "Hello" {
			t.Errorf("%s, a in focus mode: the editor's text is still %q", editor, v)
		}

		b = openAnnouncing(t, srv, "/")
		browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"), press("ArrowDown"))
		nvda, _, _ = browseStep(t, b, press("Enter"))
		if NVDAMode(b) != action.NVDAModeFocus || active(b) != "ed" || len(nvda) == 0 || nvda[0] != "(sound: focus mode)" {
			t.Errorf("%s, Enter on its text: mode %q, focus %q, NVDA %q, want focus mode on the editor", editor, NVDAMode(b), active(b), nvda)
		}
	}
}
