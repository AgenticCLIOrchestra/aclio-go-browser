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

// Alt+Down and Up arrow in a text field move its caret by sentence, as
// NVDA does when Chrome doesn't, reading the sentence there: never past a
// line, nothing past the ends (the sentence read again). With skim
// reading, a move by sentence during say all goes on from there.
func TestE2EFieldSentenceNavigation(t *testing.T) {
	e2e(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<!doctype html><title>Sentences</title><textarea aria-label="Notes" rows="4">One. Two.
Three. Four.</textarea>`)
	}))
	t.Cleanup(srv.Close)
	b := openAnnouncing(t, srv, "/")
	browseStep(t, b, nvdaMode(action.NVDAModeFocus), press("Tab"))
	b.active.Evaluate(`() => document.activeElement.setSelectionRange(0, 0)`)
	for _, s := range []struct {
		key   string
		want  string
		caret int
	}{
		{"Alt+ArrowDown", "Two.", 5},
		{"Alt+ArrowDown", "Three.", 10},
		{"Alt+ArrowDown", "Four.", 17},
		{"Alt+ArrowDown", "Four.", 17}, // the last: nothing moves
		{"Alt+ArrowUp", "Three.", 10},
		{"Alt+ArrowUp", "Two.", 5},
		{"Alt+ArrowUp", "One.", 0},
		{"Alt+ArrowUp", "One.", 0},
	} {
		if nvda, _, _ := browseStep(t, b, press(s.key)); !reflect.DeepEqual(nvda, []string{s.want}) {
			t.Errorf("%s: NVDA %q, want %q", s.key, nvda, s.want)
		}
		if v, _ := b.active.Evaluate(`() => document.activeElement.selectionStart`); fmt.Sprint(v) != fmt.Sprint(s.caret) {
			t.Errorf("%s: caret at %v, want %d", s.key, v, s.caret)
		}
	}
	set := preset.NVDADefaults()
	set.AllowSkimReadingInSayAll = true
	SetNVDASettings(b, &set)
	// Say all (cut off, the caret back at One.), then Alt+Down: Two., unread,
	// and say all on from it.
	if nvda, _, _ := browseStep(t, b, press("NVDA+ArrowDown"), press("Alt+ArrowDown")); !reflect.DeepEqual(last(nvda, 4), []string{"Four.", "Two.", "Three.", "Four."}) {
		t.Errorf("skim by sentence: NVDA %q", nvda)
	}
}
