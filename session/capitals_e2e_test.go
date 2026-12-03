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

// NVDA's capital letter settings (sayCapForCapitals, beepForCapitals) as a
// capital is spelled: typed, and moved onto by character in browse mode.
func TestE2ECapitals(t *testing.T) {
	e2e(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<!doctype html><title>Caps</title><p>aB</p><label>Name <input></label>`)
	}))
	t.Cleanup(srv.Close)
	b := openAnnouncing(t, srv, "/")
	set := preset.NVDADefaults()
	set.SayCapForCapitals, set.BeepForCapitals = true, true
	SetNVDASettings(b, &set)
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"))
	if nvda, _, _ := browseStep(t, b, press("ArrowRight")); !reflect.DeepEqual(nvda, []string{"(sound: capital beep)", "cap", "B"}) {
		t.Errorf("ArrowRight onto B: NVDA %q", nvda)
	}
	browseStep(t, b, press("Tab"))
	if nvda, _, _ := browseStep(t, b, press("Shift+Z")); !reflect.DeepEqual(nvda, []string{"(sound: capital beep)", "cap", "Z"}) {
		t.Errorf("typed Z: NVDA %q", nvda)
	}
}
