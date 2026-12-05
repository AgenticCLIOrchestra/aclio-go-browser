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

// A textarea's lines are the lines drawn, as Chromium gives NVDA them (its
// IA2 line boundary): a long line wrapped in it reads a drawn line at a
// time, by line and with NVDA+ArrowUp; by paragraph, the whole line between
// line breaks; say all by line, a drawn line a chunk.
func TestE2EWrappedTextareaLines(t *testing.T) {
	e2e(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<!doctype html><title>Wrap</title>
<textarea aria-label="Notes" rows="6" style="width: 12ch; font: 16px monospace; padding: 0; border: 0; overflow: hidden">alpha beta gamma delta
end</textarea>`)
	}))
	t.Cleanup(srv.Close)
	b := openAnnouncing(t, srv, "/")
	browseStep(t, b, nvdaMode(action.NVDAModeFocus), press("Tab"))
	home := func() { b.active.Evaluate(`() => document.activeElement.setSelectionRange(0, 0)`) }
	home()
	for _, s := range []struct {
		key  string
		want []string
	}{
		{"ArrowDown", []string{"gamma delta"}},
		{"NVDA+ArrowUp", []string{"gamma delta"}},
		{"ArrowDown", []string{"end"}},
		{"ArrowUp", []string{"gamma delta"}},
		{"ArrowUp", []string{"alpha beta "}},
	} {
		if nvda, _, _ := browseStep(t, b, press(s.key)); !reflect.DeepEqual(nvda, s.want) {
			t.Errorf("%s: NVDA %q, want %q", s.key, nvda, s.want)
		}
	}
	set := preset.NVDADefaults()
	set.SayAllReadingUnit = preset.NVDASayAllLine
	SetNVDASettings(b, &set)
	home()
	if nvda, _, _ := browseStep(t, b, press("NVDA+ArrowDown")); !reflect.DeepEqual(nvda, []string{"alpha beta", "gamma delta", "end"}) {
		t.Errorf("say all by line: NVDA %q", nvda)
	}
}
