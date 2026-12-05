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

// With reportLanguage on and autoLanguageSwitching off, NVDA still follows
// the text's language (shouldMakeLangChangeCommand): it names each
// language it switches to by its whole code (getLangToReport keeps the
// region, so "de-DE" then "de" are two), never "(not supported)" (that is
// autoLanguageSwitching's), and processes the text with the language's
// symbols.
func TestE2EReportLanguageWithoutSwitching(t *testing.T) {
	e2e(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<!doctype html><html lang="en"><title>Lang</title>
<p>Start</p>
<p lang="de-DE">Fragen &amp; Antworten</p>
<p lang="de">Noch</p>
<p>Back</p>
</html>`)
	}))
	t.Cleanup(srv.Close)
	b := openAnnouncing(t, srv, "/")
	SetNVDATextLocales(b, map[string]*nvdalocale.Locale{"de": testLocale(t)})
	set := preset.NVDADefaults()
	set.AutoLanguageSwitching, set.ReportLanguage = false, true
	SetNVDASettings(b, &set)
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse))
	for _, s := range []struct {
		key  string
		want []string
	}{
		{"Control+Home", []string{"English", "Start"}},
		{"ArrowDown", []string{"German (Germany)", "Fragen UND Antworten"}},
		{"ArrowDown", []string{"German", "Noch"}},
		{"ArrowDown", []string{"English", "Back"}},
	} {
		if nvda, _, _ := browseStep(t, b, press(s.key)); !reflect.DeepEqual(nvda, s.want) {
			t.Errorf("%s: NVDA %q, want %q", s.key, nvda, s.want)
		}
	}
}
