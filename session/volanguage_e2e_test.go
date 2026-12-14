package session

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
)

// VoiceOver's Detect Languages (volanguage.go): the page's text in another
// language than VoiceOver's own (its nearest lang) has "(voice: French)"
// before it, and VoiceOver's own wording or English text "(voice: English)"
// as it switches back; text with no lang is read in English, whatever its
// words. So for the VoiceOver cursor, VO+L, VO+Z (which repeats no marker),
// focus speech and a live region. NVDA's feed never has them. Off, no
// markers.
func TestE2EVoiceOverDetectLanguages(t *testing.T) {
	e2e(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, `<!doctype html><html lang="en"><title>Voices</title>
<p>Hello there</p>
<p lang="fr">Bonjour tout le monde</p>
<p>Ceci est sans lang</p>
<h2 lang="fr-CA">Allons-y</h2>
<button lang="de">Weiter</button>
<button onclick="document.getElementById('s').textContent = 'Merci beaucoup'">Go</button>
<div role="status" lang="fr" id="s"></div>
</html>`)
	}))
	t.Cleanup(srv.Close)
	b := openAnnouncing(t, srv, "/")
	SetVoiceOverHints(b, false) // in English, after the role word: no change
	steps := []struct {
		key  string
		want []string
	}{
		{"VO+ArrowRight", []string{"Hello there"}},
		{"VO+ArrowRight", []string{"(voice: French)", "Bonjour tout le monde"}},
		{"VO+L", []string{"Bonjour tout le monde"}}, // still French
		{"VO+Z", []string{"Bonjour tout le monde"}}, // the marker isn't repeated
		{"VO+ArrowRight", []string{"(voice: English)", "Ceci est sans lang"}},
		{"VO+ArrowRight", []string{"(voice: French)", "Allons-y", "(voice: English)", "heading level 2"}},
		{"Tab", []string{"(voice: German)", "Weiter", "(voice: English)", "button"}},
		{"Tab", []string{"Go", "button"}},
		{"Space", []string{"(voice: French)", "Merci beaucoup"}},
	}
	for _, s := range steps {
		nvda, vo, _ := browseStep(t, b, press(s.key))
		if !reflect.DeepEqual(vo, s.want) {
			t.Errorf("%s: VoiceOver %q, want %q", s.key, vo, s.want)
		}
		for _, n := range nvda {
			if strings.HasPrefix(n, "(voice: ") {
				t.Errorf("%s: NVDA %q has VoiceOver's voice change", s.key, nvda)
			}
		}
	}
	SetVoiceOverDetectLanguages(b, false)
	if _, vo, _ := browseStep(t, b, press("Shift+Tab")); !reflect.DeepEqual(vo, []string{"Weiter", "button"}) {
		t.Errorf("off: VoiceOver %q, want no voice change", vo)
	}
}
