package session

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/nvdalocale"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// Text in another language (autoLanguageSwitching): read with that
// language's symbols, after "German (not supported)" (the synthesizer's
// voices are English), which NVDA says again only after reporting another
// language; fields stay in NVDA's own language. Off, the page's language
// is ignored.
func TestE2ELanguageSwitching(t *testing.T) {
	e2e(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<!doctype html><html lang="en"><title>Lang</title>
<p>Q&amp;A here</p>
<p lang="de-DE">Fragen &amp; Antworten</p>
<p lang="de">Noch &amp; mehr</p>
<p>Back</p>
<p lang="de">Wieder</p>
<p lang="de"><a href="#h">Hilfe &amp; Rat</a></p>
</html>`)
	}))
	t.Cleanup(srv.Close)
	b := openAnnouncing(t, srv, "/")
	SetNVDATextLocales(b, map[string]*nvdalocale.Locale{"de": testLocale(t)})
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse))
	for _, s := range []struct {
		key  string
		want []string
	}{
		{"Control+Home", []string{"Q and A here"}},
		{"ArrowDown", []string{"German (not supported)", "Fragen UND Antworten"}},
		{"ArrowDown", []string{"Noch UND mehr"}}, // German was the last reported
		{"ArrowDown", []string{"Back"}},
		{"ArrowDown", []string{"German (not supported)", "Wieder"}}, // English came between
	} {
		if nvda, _, _ := browseStep(t, b, press(s.key)); !reflect.DeepEqual(nvda, s.want) {
			t.Errorf("%s: NVDA %q, want %q", s.key, nvda, s.want)
		}
	}
	// A link's text in its language, its role in NVDA's: by line (German
	// still the last reported) and by quick navigation (English between).
	if nvda, _, _ := browseStep(t, b, press("ArrowDown")); !reflect.DeepEqual(nvda, []string{"same page", "link", "Hilfe UND Rat"}) {
		t.Errorf("the link's line: NVDA %q", nvda)
	}
	if nvda, _, _ := browseStep(t, b, press("Control+Home"), press("k")); !reflect.DeepEqual(nvda[len(nvda)-4:], []string{"German (not supported)", "Hilfe UND Rat", "same page", "link"}) {
		t.Errorf("K to the link: NVDA %q", nvda)
	}
	set := preset.NVDADefaults()
	set.AutoLanguageSwitching = false
	SetNVDASettings(b, &set)
	if nvda, _, _ := browseStep(t, b, press("Control+Home"), press("ArrowDown")); !reflect.DeepEqual(nvda[len(nvda)-1:], []string{"Fragen and Antworten"}) {
		t.Errorf("switching off: NVDA %q", nvda)
	}
}

// A live region in another language is spoken as NVDA speaks any live
// region, a message (ui.message, or nvdaHelper's speakText): in NVDA's own
// language and symbols, with no language reported, autoLanguageSwitching
// on or not.
func TestE2ELiveRegionLanguage(t *testing.T) {
	e2e(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<!doctype html><html lang="en"><title>Lang</title>
<button onclick="document.getElementById('s').textContent = 'Fragen & Antworten'">Go</button>
<div role="status" lang="de" id="s"></div>
</html>`)
	}))
	t.Cleanup(srv.Close)
	b := openAnnouncing(t, srv, "/")
	SetNVDATextLocales(b, map[string]*nvdalocale.Locale{"de": testLocale(t)})
	browseStep(t, b, press("Tab"))
	if nvda, _, _ := browseStep(t, b, press("Space")); !reflect.DeepEqual(nvda, []string{"Fragen and Antworten"}) {
		t.Errorf("live region: NVDA %q, want it in NVDA's language", nvda)
	}
}
