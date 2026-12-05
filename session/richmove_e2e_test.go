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

// richMovePage is a rich text editor of three paragraphs, the last with a
// link and a run of German, which counts the Control keys it gets.
const richMovePage = `<!doctype html><html lang="en"><title>Editor</title>
<div contenteditable="true" aria-label="Body" role="textbox" aria-multiline="true"><p>One. Two.</p><p>Three.</p><p>See <a href="#x">the docs</a> now. <span lang="de">Ja</span></p></div>
<script>let keys = 0; document.querySelector('[contenteditable]').addEventListener('keydown', e => { if (e.ctrlKey) keys++; });</script></html>`

// Alt+Down and Up arrow in a rich text editor move its caret by sentence
// as in a plain field, over its text as NVDA's compound TextInfo has it,
// and read the sentence with its fields.
func TestE2ERichEditorSentences(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, pageServer(t, richMovePage), "/")
	browseStep(t, b, nvdaMode(action.NVDAModeFocus), press("Tab"))
	b.active.Evaluate(`() => window.getSelection().collapse(document.querySelector('p').firstChild, 0)`)
	for _, s := range []struct {
		key  string
		want []string
	}{
		{"Alt+ArrowDown", []string{"Two."}},
		{"Alt+ArrowDown", []string{"Three."}},
		{"Alt+ArrowDown", []string{"See", "same page", "link", "the docs", "now."}},
		{"Alt+ArrowUp", []string{"Three."}},
		{"Alt+ArrowUp", []string{"Two."}},
		{"Alt+ArrowUp", []string{"One."}},
		{"Alt+ArrowUp", []string{"One."}}, // the first: nothing moves
	} {
		if nvda, _, _ := browseStep(t, b, press(s.key)); !reflect.DeepEqual(nvda, s.want) {
			t.Errorf("%s: NVDA %q, want %q", s.key, nvda, s.want)
		}
	}
	// The caret went with it: the line it is on now.
	if nvda, _, _ := browseStep(t, b, press("NVDA+ArrowUp")); !reflect.DeepEqual(nvda, []string{"One. Two."}) {
		t.Errorf("NVDA+Up arrow: NVDA %q", nvda)
	}
}

// Control+ArrowDown / ArrowUp in a rich text editor with NVDA's own
// paragraph styles: NVDA moves the caret by its lines, the key not
// reaching the page, and speaks the paragraph.
func TestE2ERichEditorParagraphStyles(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, pageServer(t, richMovePage), "/")
	browseStep(t, b, nvdaMode(action.NVDAModeFocus), press("Tab"))
	set := preset.NVDADefaults()
	set.ParagraphStyle = preset.NVDAParagraphSingleLineBreak
	SetNVDASettings(b, &set)
	b.active.Evaluate(`() => window.getSelection().collapse(document.querySelector('p').firstChild, 0)`)
	for _, s := range []struct {
		key  string
		want []string
	}{
		{"Control+ArrowDown", []string{"Three."}},
		{"Control+ArrowDown", []string{"See the docs now. Ja"}},
		{"Control+ArrowDown", []string{"No next paragraph"}},
		{"Control+ArrowUp", []string{"Three."}},
		{"Control+ArrowUp", []string{"One. Two."}},
	} {
		if nvda, _, _ := browseStep(t, b, press(s.key)); !reflect.DeepEqual(nvda, s.want) {
			t.Errorf("%s: NVDA %q, want %q", s.key, nvda, s.want)
		}
	}
	if v, _ := b.active.Evaluate(`() => keys`); fmt.Sprint(v) != "0" {
		t.Errorf("the page got %v Control keys, want none", v)
	}
}

// A rich text editor's text is read in its language in focus mode: moving
// by character into a run of German reports the switch and spells it with
// German's symbols.
func TestE2ERichEditorLanguage(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, pageServer(t, richMovePage), "/")
	SetNVDATextLocales(b, map[string]*nvdalocale.Locale{"de": testLocale(t)})
	browseStep(t, b, nvdaMode(action.NVDAModeFocus), press("Tab"))
	b.active.Evaluate(`() => window.getSelection().collapse(document.querySelector('span').firstChild, 0)`)
	if nvda, _, _ := browseStep(t, b, press("ArrowRight")); !reflect.DeepEqual(nvda, []string{"German (not supported)", "a"}) {
		t.Errorf("ArrowRight: NVDA %q", nvda)
	}
	if nvda, _, _ := browseStep(t, b, press("ArrowLeft")); !reflect.DeepEqual(nvda, []string{"J"}) { // German was the last reported
		t.Errorf("ArrowLeft: NVDA %q", nvda)
	}
	// Into English text (the page's language: nothing said, but now the
	// last reported), then by word back into German: reported again.
	b.active.Evaluate(`() => window.getSelection().collapse(document.querySelector('a').nextSibling, 3)`)
	browseStep(t, b, press("ArrowLeft"))
	b.active.Evaluate(`() => window.getSelection().collapse(document.querySelector('span').firstChild, 2)`)
	if nvda, _, _ := browseStep(t, b, press("Control+ArrowLeft")); !reflect.DeepEqual(nvda, []string{"German (not supported)", "Ja"}) {
		t.Errorf("Control+ArrowLeft: NVDA %q", nvda)
	}
}

// With reportParagraphIndentation, a plain text field's first line indent
// is said as focus reads its line, and again only as it changes.
func TestE2EFieldParagraphIndent(t *testing.T) {
	e2e(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<!doctype html><title>Indent</title><textarea aria-label="Notes" rows="3" style="text-indent: 0.5in">One
Two</textarea>`)
	}))
	t.Cleanup(srv.Close)
	b := openAnnouncing(t, srv, "/")
	set := preset.NVDADefaults()
	set.ReportParagraphIndentation = true
	SetNVDASettings(b, &set)
	if nvda, _, _ := browseStep(t, b, nvdaMode(action.NVDAModeFocus), press("Tab")); len(nvda) < 2 || !reflect.DeepEqual(nvda[len(nvda)-2:], []string{"first line indent 0.50 inches", "One"}) {
		t.Errorf("focus: NVDA %q", nvda)
	}
	if nvda, _, _ := browseStep(t, b, press("ArrowDown")); !reflect.DeepEqual(nvda, []string{"Two"}) {
		t.Errorf("ArrowDown: NVDA %q", nvda)
	}
	b.active.Evaluate(`() => { document.activeElement.style.textIndent = '0'; }`)
	if nvda, _, _ := browseStep(t, b, press("ArrowUp")); !reflect.DeepEqual(nvda, []string{"no first line indent", "One"}) {
		t.Errorf("ArrowUp: NVDA %q", nvda)
	}
}
