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

// Delayed character descriptions (delayedCharacterDescriptions): moving by
// character, the character's description follows it, without "cap"; a
// typed character gets none.
func TestE2EDelayedDescriptions(t *testing.T) {
	e2e(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<!doctype html><title>Desc</title><p>aB,</p><label>Name <input></label>`)
	}))
	t.Cleanup(srv.Close)
	b := openAnnouncing(t, srv, "/")
	set := preset.NVDADefaults()
	set.DelayedCharacterDescriptions, set.SayCapForCapitals = true, true
	SetNVDASettings(b, &set)
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"))
	for _, s := range []struct {
		key  string
		want []string
	}{
		{"ArrowRight", []string{"cap", "B", "Bravo"}},
		{"ArrowRight", []string{"comma"}}, // no description
		{"Home", []string{"a", "Alfa"}},
	} {
		if nvda, _, _ := browseStep(t, b, press(s.key)); !reflect.DeepEqual(nvda, s.want) {
			t.Errorf("%s: NVDA %q, want %q", s.key, nvda, s.want)
		}
	}
	browseStep(t, b, press("Tab"))
	if nvda, _, _ := browseStep(t, b, press("x")); !reflect.DeepEqual(nvda, []string{"x"}) {
		t.Errorf("typed x: NVDA %q", nvda)
	}
	if nvda, _, _ := browseStep(t, b, press("ArrowLeft")); !reflect.DeepEqual(nvda, []string{"x", "Xray"}) {
		t.Errorf("ArrowLeft in the field: NVDA %q", nvda)
	}
}
