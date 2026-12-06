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

// Control+ArrowDown / ArrowUp in a text field with NVDA's own paragraph
// styles: NVDA moves the caret itself, the key not reaching the page, and
// speaks the paragraph; by single line breaks every line is one, by
// multiple the runs between blank lines are, "No next paragraph" past them.
func TestE2EFieldParagraphStyles(t *testing.T) {
	e2e(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<!doctype html><title>Paragraphs</title><textarea aria-label="Notes" rows="6">A1
A2

B1
B2</textarea>
<script>let keys = 0; document.querySelector('textarea').addEventListener('keydown', e => { if (e.ctrlKey) keys++; });</script>`)
	}))
	t.Cleanup(srv.Close)
	b := openAnnouncing(t, srv, "/")
	browseStep(t, b, nvdaMode(action.NVDAModeFocus), press("Tab"))
	home := func() { b.active.Evaluate(`() => document.activeElement.setSelectionRange(0, 0)`) }
	steps := func(style preset.NVDAParagraphStyle, want [][]string) {
		t.Helper()
		set := preset.NVDADefaults()
		set.ParagraphStyle = style
		SetNVDASettings(b, &set)
		home()
		for i, w := range want {
			key := "Control+ArrowDown"
			if i >= 3 {
				key = "Control+ArrowUp"
			}
			if nvda, _, _ := browseStep(t, b, press(key)); !reflect.DeepEqual(nvda, w) {
				t.Errorf("%s %s (step %d): NVDA %q, want %q", style, key, i, nvda, w)
			}
		}
	}
	steps(preset.NVDAParagraphSingleLineBreak, [][]string{{"A 2"}, {"blank"}, {"B 1"}, {"blank"}, {"A 2"}, {"A 1"}})
	steps(preset.NVDAParagraphMultiLineBreak, [][]string{{"B 1 B 2"}, {"No next paragraph"}, {"No next paragraph"}, {"A 1 A 2"}, {"No previous paragraph"}})
	if v, _ := b.active.Evaluate(`() => keys`); fmt.Sprint(v) != "0" {
		t.Errorf("the page got %v Control keys, want none", v)
	}
}
