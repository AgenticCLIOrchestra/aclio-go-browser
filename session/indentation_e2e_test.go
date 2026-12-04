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

// reportLineIndentation: moving by line in a text field, a line indented
// otherwise than the last says so first ("4 space", "tab", "no indent"),
// as speech or tones; off (the default), nothing.
func TestE2ELineIndentation(t *testing.T) {
	e2e(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, "<!doctype html><title>Code</title><textarea aria-label=\"Code\" rows=\"6\">if x:\n    y = 1\n    z = 2\n\tw\nend</textarea>")
	}))
	t.Cleanup(srv.Close)
	b := openAnnouncing(t, srv, "/")
	set := preset.NVDADefaults()
	set.ReportLineIndentation = preset.NVDAIndentationSpeech
	SetNVDASettings(b, &set)
	browseStep(t, b, nvdaMode(action.NVDAModeFocus), press("Tab"), press("Control+Home"))
	for _, s := range []struct {
		key  string
		want []string
	}{
		{"ArrowDown", []string{"4 space", "y equals 1"}},
		{"ArrowDown", []string{"z equals 2"}}, // the same indentation
		{"ArrowDown", []string{"tab", "w"}},
		{"ArrowDown", []string{"no indent", "end"}},
	} {
		if nvda, _, _ := browseStep(t, b, press(s.key)); !reflect.DeepEqual(nvda, s.want) {
			t.Errorf("%s: NVDA %q, want %q", s.key, nvda, s.want)
		}
	}
	set.ReportLineIndentation = preset.NVDAIndentationTones
	SetNVDASettings(b, &set)
	if nvda, _, _ := browseStep(t, b, press("ArrowUp")); !reflect.DeepEqual(nvda, []string{"(sound: indent tone 247 Hz)", "w"}) {
		t.Errorf("ArrowUp with tones: NVDA %q", nvda)
	}
}
