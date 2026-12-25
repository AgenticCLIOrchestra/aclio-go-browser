package session

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// A rich text editor (contenteditable) in focus mode is read through its
// fields, as NVDA reads Chromium's: by line the list, its items' bullets
// and the link are announced, a paragraph's margin is no blank line; by
// character entering and leaving the link is said.
func TestE2ERichEditor(t *testing.T) {
	e2e(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<!doctype html><title>Editor</title>
<div contenteditable="true" aria-label="Body" role="textbox" aria-multiline="true">
<h2>Notes</h2>
<p>See <a href="#x">the docs</a> now</p>
<ul><li>One</li><li>Two</li></ul>
<p>End</p>
</div>`)
	}))
	t.Cleanup(srv.Close)
	b := openAnnouncing(t, srv, "/")
	// Focus reads the caret's line with its fields, as a move by line does.
	if nvda, _, _ := browseStep(t, b, press("Tab")); !reflect.DeepEqual(nvda[len(nvda)-3:], []string{"heading", "level 2", "Notes"}) {
		t.Errorf("focus: NVDA %q, want the first line with its heading", nvda)
	}
	for _, s := range []struct {
		key  string
		want []string
	}{
		{"ArrowDown", []string{"See", "same page", "link", "the docs", "now"}},
		{"ArrowRight", []string{"e"}},
		{"ArrowRight", []string{"e"}},
		{"ArrowRight", []string{"space"}},
		{"ArrowRight", []string{"same page", "link", "t"}},
		{"ArrowLeft", []string{"out of link", "space"}},
		{"ArrowDown", []string{"list", "with 2 items", "bullet", "One"}},
		{"ArrowDown", []string{"bullet", "Two"}},
		{"ArrowDown", []string{"out of list", "End"}},
		{"ArrowUp", []string{"list", "with 2 items", "bullet", "Two"}},
	} {
		if nvda, _, _ := browseStep(t, b, press(s.key)); !reflect.DeepEqual(nvda, s.want) {
			t.Errorf("%s: NVDA %q, want %q", s.key, nvda, s.want)
		}
	}
	// NVDA+Tab: the editor, then its line at the caret now.
	if nvda, _, _ := browseStep(t, b, press("NVDA+Tab")); !reflect.DeepEqual(nvda, []string{"Body", "edit", "focused", "multi line", "bullet", "Two"}) {
		t.Errorf("NVDA+Tab: NVDA %q, want the line at the caret last", nvda)
	}
	// NVDA+Up arrow: the line with its fields, as moving by line reads it.
	browseStep(t, b, press("ArrowUp")) // One
	browseStep(t, b, press("ArrowUp")) // See the docs now
	if nvda, _, _ := browseStep(t, b, press("NVDA+ArrowUp")); !reflect.DeepEqual(nvda, []string{"See", "same page", "link", "the docs", "now"}) {
		t.Errorf("NVDA+Up arrow: NVDA %q", nvda)
	}
	// Say all from the caret: to the editor's end by sentence, with the
	// fields entered and left, the caret left at the last chunk.
	b.active.Evaluate(`() => window.getSelection().collapse(document.querySelector('p').firstChild, 0)`) // the line's start
	want := []string{"See", "same page", "link", "the docs", "now", "list", "with 2 items", "bullet", "One", "bullet", "Two", "out of list", "End"}
	if nvda, _, _ := browseStep(t, b, press("NVDA+ArrowDown")); !reflect.DeepEqual(nvda, want) {
		t.Errorf("say all: NVDA %q, want %q", nvda, want)
	}
	if nvda, _, _ := browseStep(t, b, press("NVDA+ArrowUp")); !reflect.DeepEqual(nvda, []string{"End"}) {
		t.Errorf("after say all, the caret's line: NVDA %q", nvda)
	}
	// NVDA's braille display: the line at the caret with its control fields'
	// braille (TextInfoRegion._addTextWithFields), the heading's "h2", the
	// same page link's "smp lnk", the editor's own role never; the cursor
	// (⣀) under the caret's character, never on field text.
	SetNVDABraille(b, true)
	cursor := func(text string, col int) string { return text + "\n" + strings.Repeat(" ", col) + "⣀" }
	for _, s := range []struct {
		key  string
		want string
	}{
		{"Control+Home", cursor("h2 Notes", 3)},
		{"ArrowDown", cursor("See smp lnk the docs now", 0)},
		{"ArrowRight", cursor("See smp lnk the docs now", 1)},
		{"ArrowRight", cursor("See smp lnk the docs now", 2)},
		// On the space before the link: the blank cell before "smp lnk".
		{"ArrowRight", cursor("See smp lnk the docs now", 3)},
		{"ArrowRight", cursor("See smp lnk the docs now", 12)},
		{"ArrowRight", cursor("See smp lnk the docs now", 13)},
		// The list: "lst2" where it starts, "lst end" where it ends; the
		// bullets are the items' text (Chromium's list markers).
		{"ArrowDown", cursor("lst2 • One", 7)},
		{"ArrowDown", cursor("• Two lst end", 2)},
		{"ArrowDown", cursor("End", 3)},
	} {
		if _, braille, _, _, _ := nvdaBrailleStep(t, b, press(s.key)); !reflect.DeepEqual(braille, []string{s.want}) {
			t.Errorf("%s: NVDA braille %q, want %q", s.key, braille, s.want)
		}
	}
}

// With reportParagraphIndentation, a rich text editor's paragraph with a
// first line indent (CSS text-indent) says it as it changes, in inches, as
// NVDA's focused text has it ("no first line indent" back at none).
func TestE2ERichEditorParagraphIndent(t *testing.T) {
	e2e(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<!doctype html><title>Editor</title>
<div contenteditable="true" aria-label="Body" role="textbox" aria-multiline="true"><p style="text-indent: 1in">Indented</p><p>Plain</p></div>`)
	}))
	t.Cleanup(srv.Close)
	b := openAnnouncing(t, srv, "/")
	set := preset.NVDADefaults()
	set.ReportParagraphIndentation = true
	SetNVDASettings(b, &set)
	if nvda, _, _ := browseStep(t, b, press("Tab")); len(nvda) < 2 || !reflect.DeepEqual(nvda[len(nvda)-2:], []string{"first line indent 1.00 inch", "Indented"}) {
		t.Errorf("focus: NVDA %q", nvda)
	}
	for _, s := range []struct {
		key  string
		want []string
	}{
		{"ArrowDown", []string{"no first line indent", "Plain"}},
		{"ArrowUp", []string{"first line indent 1.00 inch", "Indented"}},
	} {
		if nvda, _, _ := browseStep(t, b, press(s.key)); !reflect.DeepEqual(nvda, s.want) {
			t.Errorf("%s: NVDA %q, want %q", s.key, nvda, s.want)
		}
	}
}

// With reportLineIndentation, a rich text editor's line read by line says
// its indentation first when it differs from the last read in the editor:
// the white space it keeps (pre-wrap) or the no-break spaces typed in it.
func TestE2ERichEditorIndentation(t *testing.T) {
	e2e(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, `<!doctype html><title>Editor</title>
<div contenteditable="true" aria-label="Code" role="textbox" aria-multiline="true" style="white-space: pre-wrap"><div>if x:</div><div>    y = 1</div><div>    z = 2</div><div>end</div></div>
<div contenteditable="true" aria-label="Notes" role="textbox" aria-multiline="true"><p>Top</p><p>&nbsp;&nbsp;Sub</p></div>`)
	}))
	t.Cleanup(srv.Close)
	b := openAnnouncing(t, srv, "/")
	set := preset.NVDADefaults()
	set.ReportLineIndentation = preset.NVDAIndentationSpeech
	SetNVDASettings(b, &set)
	if nvda, _, _ := browseStep(t, b, press("Tab")); !reflect.DeepEqual(nvda[len(nvda)-1:], []string{"if x:"}) {
		t.Errorf("focus: NVDA %q, want the first line, no indentation", nvda)
	}
	for _, s := range []struct {
		key  string
		want []string
	}{
		{"ArrowDown", []string{"4 space", "y equals 1"}},
		{"ArrowDown", []string{"z equals 2"}}, // the same indentation
		{"ArrowDown", []string{"no indent", "end"}},
		{"Tab", nil}, // the next editor: its own cache
		{"ArrowDown", []string{"2 space", "Sub"}},
		{"ArrowUp", []string{"no indent", "Top"}},
	} {
		nvda, _, _ := browseStep(t, b, press(s.key))
		if s.want != nil && !reflect.DeepEqual(nvda, s.want) {
			t.Errorf("%s: NVDA %q, want %q", s.key, nvda, s.want)
		}
	}
}

// In a rich text editor, selecting and deleting read the editor's text as
// NVDA does, its lines the virtual buffer's: a paragraph's margin and the
// source's white space aren't text.
func TestE2ERichEditorSelectDelete(t *testing.T) {
	e2e(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<!doctype html><title>Editor</title>
<div contenteditable="true" aria-label="Body" role="textbox" aria-multiline="true">
<p>One two</p>
<p>Three</p>
</div>`)
	}))
	t.Cleanup(srv.Close)
	b := openAnnouncing(t, srv, "/")
	// What is left after deleting ("Thre") isn't a word: Chrome's spell checker would mark it (spellcheck.go).
	SetBrowserSpellcheck(b, false)
	browseStep(t, b, press("Tab"))
	for _, s := range []struct {
		key  string
		want []string
	}{
		{"Shift+ArrowDown", []string{"One two selected"}},
		{"Shift+ArrowRight", []string{"T selected"}},
		{"Shift+ArrowLeft", []string{"T unselected"}},
		{"ArrowDown", []string{"Three", "One two unselected"}}, // the selection collapsed: NVDA's auto select detection
		{"End", []string{"blank"}},
		{"Backspace", []string{"e"}},
		{"Home", []string{"(higher pitch)", "T"}},
		{"Delete", []string{"h"}},
	} {
		if nvda, _, _ := browseStep(t, b, press(s.key)); !reflect.DeepEqual(nvda, s.want) {
			t.Errorf("%s: NVDA %q, want %q", s.key, nvda, s.want)
		}
	}
}
