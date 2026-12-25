package session

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/nvdalocale"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// richEditorServer serves a page with a rich text editor (contenteditable)
// holding body.
func richEditorServer(t *testing.T, body string) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, `<!doctype html><html lang="en"><title>Editor</title>
<div contenteditable="true" aria-label="Body" role="textbox" aria-multiline="true">`+body+`</div></html>`)
	}))
	t.Cleanup(srv.Close)
	return srv
}

// In a rich text editor in focus mode, Control+Alt with the arrows, Page Up
// / Page Down and Home / End move by table cell, and NVDA+Control+Alt with
// the arrows read a row, as in browse mode (Chromium's editor is a document
// with table navigation): the key doesn't reach the page, the caret moves
// to the cell, and the editor's speech goes on from there.
func TestE2ERichEditorTableNavigation(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, richEditorServer(t, `<p>Intro</p>
<table><tr><th>Name</th><th>Age</th></tr><tr><td>Ann</td><td>30</td></tr><tr><td>Bob</td><td>41</td></tr></table>`), "/")
	browseStep(t, b, press("Tab"))
	// Outside a table: nothing moves.
	if nvda, _, _ := browseStep(t, b, press("Control+Alt+ArrowDown")); !reflect.DeepEqual(nvda, []string{"Not in a table cell"}) {
		t.Errorf("outside a table: NVDA %q", nvda)
	}
	browseStep(t, b, press("ArrowDown")) // into the table's first cell
	for _, s := range []struct {
		key  string
		want []string
	}{
		{"Control+Alt+ArrowDown", []string{"row 2", "Ann"}},
		{"Control+Alt+ArrowRight", []string{"Age", "column 2", "30"}},
		{"Control+Alt+ArrowDown", []string{"row 3", "41"}},
		{"Control+Alt+ArrowDown", []string{"Edge of table", "41"}},
		{"Control+Alt+PageUp", []string{"row 1", "Age"}},
		{"Control+Alt+Home", []string{"column 1", "Name"}},
		{"Control+Alt+End", []string{"column 2", "Age"}},
		{"NVDA+Control+Alt+ArrowLeft", []string{"column 1", "Name", "column 2", "Age"}},
		{"ArrowRight", []string{"g"}}, // the caret is in the cell Control+Alt+End moved to
		{"Control+Alt+ArrowLeft", []string{"column 1", "Name"}},
	} {
		if nvda, _, _ := browseStep(t, b, press(s.key)); !reflect.DeepEqual(nvda, s.want) {
			t.Errorf("%s: NVDA %q, want %q", s.key, nvda, s.want)
		}
	}
}

// NVDA's own paragraph styles move a rich text editor's caret by paragraph
// too, the key not reaching the page: by single line breaks to the line
// after one ending in a line break (a paragraph the editor wraps is one,
// read whole), by multiple line breaks to the next run of lines after a
// blank one (here none: the editor is one).
func TestE2ERichEditorParagraphStyle(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, richEditorServer(t, `<p>One</p><p style="width: 8em">Alpha beta gamma delta epsilon zeta eta theta</p><p>Three</p>`), "/")
	browseStep(t, b, press("Tab"))
	for _, c := range []struct {
		style preset.NVDAParagraphStyle
		steps [][2]string
	}{
		{preset.NVDAParagraphSingleLineBreak, [][2]string{
			{"Control+ArrowDown", "Alpha beta gamma delta epsilon zeta eta theta"}, {"Control+ArrowDown", "Three"},
			{"Control+ArrowDown", "No next paragraph"}, {"Control+ArrowUp", "Alpha beta gamma delta epsilon zeta eta theta"},
			{"Control+ArrowUp", "One"}, {"Control+ArrowUp", "No previous paragraph"}, {"ArrowRight", "n"},
		}},
		{preset.NVDAParagraphMultiLineBreak, [][2]string{
			{"Control+ArrowDown", "No next paragraph"}, {"Control+ArrowUp", "No previous paragraph"},
		}},
	} {
		set := preset.NVDADefaults()
		set.ParagraphStyle = c.style
		SetNVDASettings(b, &set)
		for _, s := range c.steps {
			if nvda, _, _ := browseStep(t, b, press(s[0])); !reflect.DeepEqual(nvda, []string{s[1]}) {
				t.Errorf("%s, %s: NVDA %q, want %q", c.style, s[0], nvda, s[1])
			}
		}
	}
}

// Alt+ArrowDown / ArrowUp move a rich text editor's caret by sentence as
// NVDA does a field's (never past the end of a paragraph, and past either
// end the sentence again), reading the sentence with its fields; the text
// is read in its language, the switch reported, by sentence and by
// character, as a field's.
func TestE2ERichEditorSentencesAndLanguage(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, richEditorServer(t, `<p>One. Two <a href="#x">docs</a> here.</p><p lang="de">Vier &amp; fünf. Sechs.</p>`), "/")
	// German text: Chrome's (English) spell checker would mark it for NVDA (spellcheck.go).
	SetBrowserSpellcheck(b, false)
	SetNVDATextLocales(b, map[string]*nvdalocale.Locale{"de": testLocale(t)})
	browseStep(t, b, press("Tab"))
	for _, s := range []struct {
		key  string
		want []string
	}{
		{"Alt+ArrowDown", []string{"Two", "same page", "link", "docs", "here."}},
		{"Alt+ArrowDown", []string{"German (not supported)", "Vier UND fünf."}},
		{"Alt+ArrowDown", []string{"Sechs."}},
		{"Alt+ArrowDown", []string{"Sechs."}},
		{"Alt+ArrowUp", []string{"Vier UND fünf."}},
		{"ArrowRight", []string{"i"}},
		{"Alt+ArrowUp", []string{"Vier UND fünf."}},
		{"Alt+ArrowUp", []string{"Two", "same page", "link", "docs", "here."}},
		{"Alt+ArrowUp", []string{"One."}},
		{"Alt+ArrowUp", []string{"One."}},
	} {
		if nvda, _, _ := browseStep(t, b, press(s.key)); !reflect.DeepEqual(nvda, s.want) {
			t.Errorf("%s: NVDA %q, want %q", s.key, nvda, s.want)
		}
	}
	// By character into the German text: its symbols.
	browseStep(t, b, press("ArrowDown"))
	for _, s := range []struct {
		key  string
		want []string
	}{
		{"Home", []string{"(higher pitch)", "V"}},
		{"ArrowRight", []string{"i"}},
		{"ArrowRight", []string{"e"}},
		{"ArrowRight", []string{"r"}},
		{"ArrowRight", []string{"space"}},
		{"ArrowRight", []string{"UND"}},
	} {
		if nvda, _, _ := browseStep(t, b, press(s.key)); !reflect.DeepEqual(nvda, s.want) {
			t.Errorf("%s: NVDA %q, want %q", s.key, nvda, s.want)
		}
	}
}
