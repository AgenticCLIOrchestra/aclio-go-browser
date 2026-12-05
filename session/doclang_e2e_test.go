package session

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// A document's own language, as Blink gives its text: with no lang, its
// Content-Language header's; an iframe's document has its own, not the
// page's (here the browser's en-US, the frame having neither); a field in
// the page has the header's too.
func TestE2EDocumentLanguage(t *testing.T) {
	e2e(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		switch r.URL.Path {
		case "/frame":
			fmt.Fprint(w, `<!doctype html><title>Frame</title><p>Hello</p>`)
		default:
			w.Header().Set("Content-Language", "de, en")
			fmt.Fprint(w, `<!doctype html><title>Seite</title><p>Hallo</p><iframe src="/frame" title="Rahmen"></iframe><input aria-label="Feld" value="Wort">`)
		}
	}))
	t.Cleanup(srv.Close)
	b := openAnnouncing(t, srv, "/")
	set := preset.NVDADefaults()
	set.ReportLanguage = true
	SetNVDASettings(b, &set)
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse))
	if nvda, _, _ := browseStep(t, b, press("Control+Home")); !reflect.DeepEqual(nvda, []string{"German (not supported)", "Hallo"}) {
		t.Errorf("the page's text: NVDA %q, want the header's German", nvda)
	}
	var said []string
	for i := 0; i < 4 && !strings.Contains(strings.Join(said, " "), "Hello"); i++ {
		said, _, _ = browseStep(t, b, press("ArrowDown"))
	}
	if !reflect.DeepEqual(last(said, 2), []string{"English (United States)", "Hello"}) && !reflect.DeepEqual(last(said, 2), []string{"English", "Hello"}) {
		t.Errorf("the frame's text: NVDA %q, want it in English, its own", said)
	}
	if err := b.active.Focus("input"); err != nil {
		t.Fatal(err)
	}
	browseStep(t, b, nvdaMode(action.NVDAModeFocus))
	b.active.Evaluate(`() => document.activeElement.setSelectionRange(0, 0)`)
	if nvda, _, _ := browseStep(t, b, press("ArrowRight")); !reflect.DeepEqual(nvda, []string{"German (not supported)", "o"}) {
		t.Errorf("the field's text: NVDA %q, want the header's German", nvda)
	}
}
