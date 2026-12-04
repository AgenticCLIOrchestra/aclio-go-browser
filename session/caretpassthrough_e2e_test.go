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

// autoPassThroughOnCaretMove: the browse mode cursor moving onto a field
// focuses it and switches to focus mode (its sound after the line); an
// arrow that can't move the field's caret goes back to browse mode and on
// from the field's edge (the sound after that line).
func TestE2EAutoPassThroughOnCaretMove(t *testing.T) {
	e2e(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<!doctype html><title>Caret</title>
<p>Before</p>
<p><input aria-label="Name" value="ab"></p>
<p>After</p>`)
	}))
	t.Cleanup(srv.Close)
	b := openAnnouncing(t, srv, "/")
	set := preset.NVDADefaults()
	set.AutoPassThroughOnCaretMove = true
	SetNVDASettings(b, &set)
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"))
	steps := []struct {
		key  string
		want []string
		mode action.NVDAMode
	}{
		{"ArrowDown", []string{"Name", "edit", "ab", "(sound: focus mode)"}, action.NVDAModeFocus},
		{"End", []string{"blank"}, action.NVDAModeFocus},
		{"ArrowDown", []string{"ab", "After", "(sound: browse mode)"}, action.NVDAModeBrowse}, // the field's line, then on
		{"ArrowUp", []string{"Name", "edit", "ab", "(sound: focus mode)"}, action.NVDAModeFocus},
		{"Home", []string{"a"}, action.NVDAModeFocus},
		{"ArrowUp", []string{"ab", "Before", "(sound: browse mode)"}, action.NVDAModeBrowse},
	}
	for _, s := range steps {
		if nvda, _, _ := browseStep(t, b, press(s.key)); !reflect.DeepEqual(nvda, s.want) {
			t.Errorf("%s: NVDA %q, want %q", s.key, nvda, s.want)
		}
		if got := NVDAMode(b); got != s.mode {
			t.Errorf("%s: mode %q, want %q", s.key, got, s.mode)
		}
	}
}
