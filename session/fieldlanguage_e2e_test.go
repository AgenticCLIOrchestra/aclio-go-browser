package session

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/nvdalocale"
)

// A focused text field's text is read in its language (its nearest lang),
// as Chromium gives NVDA a field's text: by character, word and line its
// symbols, the switch to it reported once; typed characters stay in NVDA's
// own (speakTypedCharacters spells with no language).
func TestE2EFieldLanguage(t *testing.T) {
	e2e(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, `<!doctype html><html lang="en"><title>Field</title>
<div lang="de"><textarea aria-label="Notiz" rows="3">A&amp;B
Zwei</textarea></div></html>`)
	}))
	t.Cleanup(srv.Close)
	b := openAnnouncing(t, srv, "/")
	// German text: Chrome's (English) spell checker would mark it for NVDA (spellcheck.go).
	SetBrowserSpellcheck(b, false)
	SetNVDATextLocales(b, map[string]*nvdalocale.Locale{"de": testLocale(t)})
	browseStep(t, b, nvdaMode(action.NVDAModeFocus), press("Tab"))
	b.active.Evaluate(`() => document.activeElement.setSelectionRange(0, 0)`)
	for _, s := range []struct {
		key  string
		want []string
	}{
		{"ArrowRight", []string{"German (not supported)", "UND"}},
		{"ArrowRight", []string{"(higher pitch)", "B"}}, // German was the last reported
		{"NVDA+ArrowUp", []string{"A UND B"}},
		{"ArrowDown", []string{"Zwei"}},
		{"End", []string{"blank"}},
		{"&", []string{"and"}}, // typed: NVDA's own symbols
	} {
		if nvda, _, _ := browseStep(t, b, press(s.key)); !reflect.DeepEqual(nvda, s.want) {
			t.Errorf("%s: NVDA %q, want %q", s.key, nvda, s.want)
		}
	}
}
