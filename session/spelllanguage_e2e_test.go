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

// Spelling a line (NVDA+ArrowUp pressed twice) spells it in its language,
// as NVDA's spellTextInfo does, with no switch reported (it adds no
// language change): in browse mode and in a focused text field.
func TestE2ESpellLineLanguage(t *testing.T) {
	e2e(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, `<!doctype html><html lang="en"><title>Spell</title><p lang="de">A&amp;B</p><input lang="de" aria-label="Feld" value="C&amp;D"></html>`)
	}))
	t.Cleanup(srv.Close)
	b := openAnnouncing(t, srv, "/")
	SetNVDATextLocales(b, map[string]*nvdalocale.Locale{"de": testLocale(t)})
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"))
	if nvda, _, _ := browseStep(t, b, press("NVDA+ArrowUp"), press("NVDA+ArrowUp")); !reflect.DeepEqual(last(nvda, 5), []string{"(higher pitch)", "A", "UND", "(higher pitch)", "B"}) {
		t.Errorf("browse mode line spelled: NVDA %q", nvda)
	}
	browseStep(t, b, press("Tab"), nvdaMode(action.NVDAModeFocus))
	if nvda, _, _ := browseStep(t, b, press("NVDA+ArrowUp"), press("NVDA+ArrowUp")); !reflect.DeepEqual(last(nvda, 5), []string{"(higher pitch)", "C", "UND", "(higher pitch)", "D"}) {
		t.Errorf("field line spelled: NVDA %q", nvda)
	}
}

// Moving by character spells in the text's language (getSpellingSpeech's
// locale): its symbols, the switch to it reported as reading's is; a
// dialect of NVDA's own language is its own unless autoDialectSwitching.
func TestE2ESpellingLanguage(t *testing.T) {
	e2e(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, `<!doctype html><html lang="en"><title>Spell</title><p>A&amp;</p><p lang="de">&amp;x</p><p lang="de-CH">&amp;</p></html>`)
	}))
	t.Cleanup(srv.Close)
	b := openAnnouncing(t, srv, "/")
	SetNVDATextLocales(b, map[string]*nvdalocale.Locale{"de": testLocale(t)})
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"))
	for _, s := range []struct {
		key  string
		want []string
	}{
		{"End", []string{"and"}},
		{"ArrowRight", []string{"German (not supported)", "UND"}},
		{"ArrowRight", []string{"x"}}, // German still the last reported
		{"ArrowLeft", []string{"UND"}},
		{"ArrowLeft", []string{"and"}}, // English: reported only with reportLanguage
		{"ArrowRight", []string{"German (not supported)", "UND"}},
	} {
		if nvda, _, _ := browseStep(t, b, press(s.key)); !reflect.DeepEqual(nvda, s.want) {
			t.Errorf("%s: NVDA %q, want %q", s.key, nvda, s.want)
		}
	}
	// Swiss German: German to NVDA (no report after German) unless
	// autoDialectSwitching, either way spelled with German's symbols.
	browseStep(t, b, press("ArrowRight")) // x
	if nvda, _, _ := browseStep(t, b, press("ArrowRight")); !reflect.DeepEqual(nvda, []string{"UND"}) {
		t.Errorf("into de-CH: NVDA %q", nvda)
	}
	set := preset.NVDADefaults()
	set.AutoDialectSwitching = true
	SetNVDASettings(b, &set)
	browseStep(t, b, press("ArrowLeft")) // back to x, in German
	if nvda, _, _ := browseStep(t, b, press("ArrowRight")); !reflect.DeepEqual(nvda, []string{"German (Switzerland) (not supported)", "UND"}) {
		t.Errorf("into de-CH with dialects: NVDA %q", nvda)
	}
	// Languages off: NVDA's own symbols, nothing reported.
	set = preset.NVDADefaults()
	set.AutoLanguageSwitching = false
	SetNVDASettings(b, &set)
	if nvda, _, _ := browseStep(t, b, press("ArrowRight")); !reflect.DeepEqual(nvda, []string{"and"}) {
		t.Errorf("languages off: NVDA %q", nvda)
	}
}
