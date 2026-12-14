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

// aria-busy on the focused element: Chromium's busy state, which NVDA says
// ("busy"), in its state order.
func TestE2EBusyState(t *testing.T) {
	e2e(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		if r.URL.Path == "/body" {
			fmt.Fprint(w, `<!doctype html><title>Feed</title><body aria-busy="true"><p>Loading the feed.</p></body>`)
			return
		}
		fmt.Fprint(w, `<!doctype html><title>Busy</title><button aria-busy="true">Load</button>`)
	}))
	t.Cleanup(srv.Close)
	b := openAnnouncing(t, srv, "/")
	if nvda, _, _ := browseStep(t, b, nvdaMode(action.NVDAModeFocus), press("Tab")); !reflect.DeepEqual(nvda, []string{"Load", "button", "busy"}) {
		t.Errorf("focus: NVDA %q", nvda)
	}

	// "Load Chromium virtual buffer when document busy." Disabled
	// (loadChromiumVBufOnBusyState): a document busy to NVDA gets no browse
	// mode document. aria-busy on <body> doesn't make the root web area
	// busy, so that page loads in browse mode.
	s := preset.NVDADefaults()
	s.LoadChromiumVBufOnBusyState = preset.NVDABoolFlagDisabled
	SetNVDASettings(b, &s)
	if nvda, _, _ := browseStep(t, b, goTo(srv.URL+"/body")); !reflect.DeepEqual(nvda, []string{"(sound: browse mode)", "Feed", "Loading the feed."}) || NVDAMode(b) != action.NVDAModeBrowse {
		t.Errorf("loading a page with a busy body: NVDA %q, mode %q; want browse mode", nvda, NVDAMode(b))
	}

	// A root web area still loading and empty (document.open() without
	// close) is busy to NVDA (Chromium's STATE_SYSTEM_BUSY on a document
	// with no children). Its first focus: with the flag Default, browse
	// mode as for any page; Disabled, focus mode, silently, the document
	// spoken as a focus, "busy".
	busyLoad := func(flag preset.NVDABoolFlag) []string {
		t.Helper()
		browseStep(t, b, goTo(srv.URL+"/body"), nvdaMode(action.NVDAModeFocus))
		s := preset.NVDADefaults()
		s.LoadChromiumVBufOnBusyState = flag
		SetNVDASettings(b, &s)
		do(t, b, js(`document.open(); document.write('<title>Loading</title>')`))
		TakeAnnouncements(b)
		a := b.announcer
		a.mu.Lock()
		if _, ok := busyRootWebArea(a); !ok {
			t.Error("the opened document isn't busy to NVDA")
		}
		pageLoad(a, `{"focused":false}`)
		a.mu.Unlock()
		return preset.NVDASaid(TakeAnnouncements(b))
	}
	if nvda := busyLoad(preset.NVDABoolFlagDefault); !reflect.DeepEqual(nvda, []string{"(sound: browse mode)", "Loading", "document"}) || NVDAMode(b) != action.NVDAModeBrowse {
		t.Errorf("a busy document, Default: NVDA %q, mode %q; want browse mode", nvda, NVDAMode(b))
	}
	if nvda := busyLoad(preset.NVDABoolFlagDisabled); !reflect.DeepEqual(nvda, []string{"Loading", "document", "busy"}) || NVDAMode(b) != action.NVDAModeFocus {
		t.Errorf("a busy document, Disabled: NVDA %q, mode %q; want focus mode, the document busy", nvda, NVDAMode(b))
	}
}
