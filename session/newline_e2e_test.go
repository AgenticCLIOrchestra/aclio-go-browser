package session

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
)

// Enter in a text field (editableText's caret_newLine): the new line from
// its start to the caret, blank unsaid, so a plain Enter says nothing and a
// line the page starts (a continued list bullet) is read; Enter that
// doesn't move the caret (a single-line field) says nothing.
func TestE2ENewLine(t *testing.T) {
	e2e(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<!doctype html><title>Notes</title>
<textarea aria-label="Notes">1. one</textarea><input aria-label="Name" value="ab">
<script>
const n = document.querySelector('textarea');
n.addEventListener('keydown', (e) => {
  if (e.key !== 'Enter') return;
  const line = n.value.slice(n.value.lastIndexOf('\n', n.selectionStart - 1) + 1, n.selectionStart);
  const m = /^(\d+)\. /.exec(line);
  if (!m) return;
  e.preventDefault();
  n.setRangeText('\n' + (Number(m[1]) + 1) + '. ', n.selectionStart, n.selectionEnd, 'end');
});
</script>`)
	}))
	t.Cleanup(srv.Close)
	b := openAnnouncing(t, srv, "/")
	browseStep(t, b, nvdaMode(action.NVDAModeFocus), press("Tab"))
	b.active.Evaluate(`() => { const n = document.querySelector('textarea'); n.setSelectionRange(n.value.length, n.value.length); }`)
	if nvda, _, _ := browseStep(t, b, press("Enter")); !reflect.DeepEqual(nvda, []string{"2."}) {
		t.Errorf("Enter after a numbered item: NVDA %q, want the new number", nvda)
	}
	b.active.Evaluate(`() => { const n = document.querySelector('textarea'); n.value = 'plain'; n.setSelectionRange(5, 5); }`)
	if nvda, _, _ := browseStep(t, b, press("Enter")); len(nvda) != 0 {
		t.Errorf("plain Enter: NVDA %q, want nothing", nvda)
	}
	browseStep(t, b, press("Tab"))
	if nvda, _, _ := browseStep(t, b, press("Enter")); len(nvda) != 0 {
		t.Errorf("Enter in a single-line field: NVDA %q, want nothing", nvda)
	}
}
