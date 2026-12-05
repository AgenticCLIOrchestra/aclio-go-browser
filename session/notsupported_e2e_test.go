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

// reportNotSupportedLanguage: speech (the default) says "German (not
// supported)"; beep says its name, then a beep; off nothing, or its name
// with reportLanguage.
func TestE2EReportNotSupportedLanguage(t *testing.T) {
	e2e(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<!doctype html><html lang="en"><title>Lang</title><p>Start</p><p lang="de">Hallo</p></html>`)
	}))
	t.Cleanup(srv.Close)
	b := openAnnouncing(t, srv, "/")
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse))
	for _, c := range []struct {
		mode   preset.NVDANotSupportedReport
		report bool
		want   []string
	}{
		{"", false, []string{"German (not supported)", "Hallo"}},
		{preset.NVDANotSupportedBeep, false, []string{"German", "(sound: language not supported beep)", "Hallo"}},
		{preset.NVDANotSupportedOff, false, []string{"Hallo"}},
		{preset.NVDANotSupportedOff, true, []string{"German", "Hallo"}},
	} {
		set := preset.NVDADefaults()
		set.ReportNotSupportedLanguage, set.ReportLanguage = c.mode, c.report
		SetNVDASettings(b, &set)
		browseStep(t, b, press("Control+Home"))
		if nvda, _, _ := browseStep(t, b, press("ArrowDown")); !reflect.DeepEqual(nvda, c.want) {
			t.Errorf("%q (reportLanguage %v): NVDA %q, want %q", c.mode, c.report, nvda, c.want)
		}
	}
}
