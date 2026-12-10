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

// Unicode normalization (on by default): decorative Unicode text is read
// as plain text, and moving onto a character that normalises spells what
// it normalises to, then "normalized". A key bound to
// speech_cycleUnicodeNormalization cycles NVDA's three values, Disabled
// reading the text as it is, Enabled and Default normalising it.
func TestE2EUnicodeNormalization(t *testing.T) {
	e2e(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, "<!doctype html><title>Fancy</title><p>𝐁𝐨𝐥𝐝 text</p><p>ﬁx</p>")
	}))
	t.Cleanup(srv.Close)
	b := openAnnouncing(t, srv, "/")
	s := preset.NVDADefaults()
	s.Gestures = map[string]string{"kb:nvda+alt+u": "speech_cycleUnicodeNormalization"}
	SetNVDASettings(b, &s)
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse))
	for _, s := range []struct {
		key  string
		want []string
	}{
		{"Control+Home", []string{"Bold text"}},
		{"ArrowDown", []string{"fix"}},
		{"Home", []string{"f i", "normalized"}},
		{"NVDA+Alt+u", []string{"Speech Unicode normalization Disabled"}},
		{"Control+Home", []string{"𝐁𝐨𝐥𝐝 text"}},
		{"NVDA+Alt+u", []string{"Speech Unicode normalization Enabled"}},
		{"Control+Home", []string{"Bold text"}},
		{"NVDA+Alt+u", []string{"Speech Unicode normalization default (Enabled)"}},
		{"Control+Home", []string{"Bold text"}},
	} {
		if nvda, _, _ := browseStep(t, b, press(s.key)); !reflect.DeepEqual(nvda, s.want) {
			t.Errorf("%s: NVDA %q, want %q", s.key, nvda, s.want)
		}
	}
	if got := preset.NVDAUnicodeNormalization(NVDASettings(b)); got != preset.NVDABoolFlagDefault {
		t.Errorf("after three cycles: %q, want DEFAULT", got)
	}
}
