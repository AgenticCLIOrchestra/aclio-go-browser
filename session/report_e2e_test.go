package session

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
)

const reportPage = `<!doctype html><title>Report</title>
<main>
<h1>Report</h1>
<p>Plain <a href="/dest?x=1">dest</a> and <span role="link" tabindex="0">nowhere</span>.</p>
<p><mark aria-details="note">noted</mark> text</p>
<div id="note">A note   about it</div>
<p style="color: rgb(255, 0, 0); font: bold 12px Arial; text-align: center">Red<sup>2</sup></p>
<label for="q">Query</label> <input id="q" value="hello world">
<textarea id="t" aria-label="Notes">one
two</textarea>
<div id="copier" tabindex="0" aria-label="Copier" oncopy="event.clipboardData.setData('text/plain', 'custom'); event.preventDefault()">copier</div>
</main>`

// fontPlaceholder stands for the font in an expected NVDA+F message: the font
// is the one Chrome rendered with, which depends on the machine's fonts.
const fontPlaceholder = "<font>"

// withoutFont replaces the font (everything before the size) in NVDA+F
// messages with fontPlaceholder, as long as there is one.
func withoutFont(said []string) []string {
	out := make([]string, len(said))
	for i, s := range said {
		out[i] = s
		if m := regexp.MustCompile(`^(\S.*?) (\d+(\.\d+)? pt .*)$`).FindStringSubmatch(s); m != nil {
			out[i] = fontPlaceholder + " " + m[2]
		}
	}
	return out
}

// NVDA's report commands: the line, selection, focus, title, link
// destination, formatting, details and clipboard, at the browse mode cursor
// in browse mode and at the focus in focus mode; nothing reaches the page.
func TestE2EReportCommands(t *testing.T) {
	e2e(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, reportPage)
	}))
	t.Cleanup(srv.Close)
	b := openAnnouncing(t, srv, "/report")
	step := func(want []string, as ...action.Action) {
		t.Helper()
		nvda, vo, results := browseStep(t, b, as...)
		if len(want) == 1 && strings.HasPrefix(want[0], fontPlaceholder) {
			nvda = withoutFont(nvda)
		}
		if !reflect.DeepEqual(nvda, want) || len(vo) != 0 {
			t.Errorf("%v: NVDA %q (VoiceOver %q), want NVDA %q", as, nvda, vo, want)
		}
		if len(results) != 1 || results[0] != "NVDA reported this; nothing changed, and the key didn't reach the page." {
			t.Errorf("%v: results %q", as, results)
		}
	}

	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"))
	step([]string{"Report - Google Chrome"}, press("NVDA+t"))
	step([]string{"Report", "document", "focused", "read only"}, press("NVDA+Tab")) // nothing is focused: the document is Chromium's focus
	step([]string{"heading", "level 1", "Report"}, press("NVDA+ArrowUp"))
	step([]string{"<font> 24 pt black on white bold align left"}, press("NVDA+f"))
	step([]string{"Not a link."}, press("NVDA+k"))
	step([]string{"No additional details"}, press("NVDA+d"))
	step([]string{"No selection"}, press("NVDA+Shift+ArrowUp"))
	step([]string{"There is no text on the clipboard"}, press("Insert+c"))

	browseStep(t, b, press("k"))
	// The destination, as NVDA's symbol level ("some") speaks it: slashes and
	// "=" named, the colons and the address's dots kept, the "?" dropped.
	step([]string{"http: slash slash " + strings.TrimPrefix(srv.URL, "http://") + " slash dest x equals 1"}, press("NVDA+k"))
	step([]string{"<font> 12 pt bright blue on white underlined align left"}, press("NVDA+f"))
	browseStep(t, b, press("k"))
	step([]string{"Link has no apparent destination"}, press("NVDA+k"))

	browseStep(t, b, press("ArrowDown"))
	// <mark> is a highlighted container (Chrome's IA2_ROLE_MARK), read inline.
	step([]string{"highlighted", "has details", "noted", "out of highlighted", "text"}, press("NVDA+ArrowUp"))
	step([]string{"A note about it"}, press("NVDA+d"))
	browseStep(t, b, press("ArrowDown"), press("ArrowDown"))
	step([]string{"<font> 9 pt bright red on white bold align center"}, press("NVDA+f"))
	browseStep(t, b, press("ArrowUp"), press("ArrowUp"), press("Shift+ArrowRight"), press("Shift+ArrowRight"))
	step([]string{"no selected"}, press("NVDA+Shift+ArrowUp"))
	browseStep(t, b, press("Control+c"))
	step([]string{"no"}, press("NVDA+c"))

	// Focus mode: the focused element.
	browseStep(t, b, nvdaMode(action.NVDAModeFocus))
	if err := b.active.Focus("#q"); err != nil {
		t.Fatal(err)
	}
	browseStep(t, b)
	step([]string{"Query", "edit", "focused", "hello world"}, press("NVDA+Tab"))
	step([]string{"hello world"}, press("NVDA+ArrowUp"))
	step([]string{"No selection"}, press("NVDA+Shift+ArrowUp"))
	b.active.Evaluate(`() => document.getElementById('q').setSelectionRange(6, 11)`)
	// NVDA hears the page select it (its auto select detection).
	if nvda, _, _ := browseStep(t, b); !reflect.DeepEqual(nvda, []string{"world selected"}) {
		t.Errorf("selected by the page: NVDA %q", nvda)
	}
	resetRepeats(b) // the page changed between the presses: not a repeated press
	step([]string{"world selected"}, press("NVDA+Shift+ArrowUp"))
	browseStep(t, b, press("ControlOrMeta+c")) // the page copies its own selection
	step([]string{"world"}, press("NVDA+c"))
	if err := b.active.Focus("#t"); err != nil {
		t.Fatal(err)
	}
	b.active.Evaluate(`() => { const t = document.getElementById('t'); t.setSelectionRange(t.value.length, t.value.length); }`)
	browseStep(t, b)
	step([]string{"two"}, press("NVDA+ArrowUp"))
	if err := b.active.Focus("#copier"); err != nil {
		t.Fatal(err)
	}
	browseStep(t, b, press("ControlOrMeta+c")) // its copy handler sets its own text
	step([]string{"custom"}, press("NVDA+c"))

	// Nothing focused, in focus mode: NVDA+Tab reads the document with its
	// text (getObjectSpeech, doctext.go), as browse mode doesn't: its first
	// line, here its main landmark, an embedded object, unspoken; text
	// directly in the body, read; a selection of it, "selected …".
	b.active.Evaluate(`() => { document.activeElement.blur(); getSelection().removeAllRanges(); }`)
	browseStep(t, b)
	resetRepeats(b)
	step([]string{"Report", "document", "focused", "read only"}, press("NVDA+Tab"))
	b.active.Evaluate(`() => document.body.prepend("Intro text ")`)
	browseStep(t, b)
	resetRepeats(b)
	step([]string{"Report", "document", "focused", "read only", "Intro text"}, press("NVDA+Tab"))
	b.active.Evaluate(`() => { const r = document.createRange(); r.setStart(document.body.firstChild, 6); r.setEnd(document.body.firstChild, 10); getSelection().addRange(r); }`)
	browseStep(t, b)
	resetRepeats(b)
	step([]string{"Report", "document", "focused", "read only", "selected text"}, press("NVDA+Tab"))
}
