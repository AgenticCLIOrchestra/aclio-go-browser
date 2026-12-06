package session

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
)

const fieldsPage = `<!doctype html><title>Fields</title><main>
<p><a href="#end">Skip</a> <a href="/other">Other</a> <a href="/fields" aria-current="page">Home</a></p>
<label for="e">Email</label> <input id="e" placeholder="name@example.com">
<label for="p">Password</label> <input id="p" type="password">
<label for="n">Notes</label> <textarea id="n"></textarea>
<label for="c">Code</label> <input id="c" aria-invalid="true" aria-errormessage="err" value="12"> <span id="err">Code must be 6 digits</span>
<button aria-details="note">Save</button> <div role="comment" id="note">Check first</div>
<p id="end">End</p>
</main>`

func fieldsServer(t *testing.T) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		if r.URL.Path == "/other" {
			fmt.Fprint(w, `<!doctype html><title>Other</title><p>Other</p>`)
			return
		}
		fmt.Fprint(w, fieldsPage)
	}))
	t.Cleanup(srv.Close)
	return srv
}

// NVDA's field properties, in focus and browse mode: visited and same page
// links, aria-current, a placeholder (only while the field is empty),
// protected and multi line fields, an invalid field's aria-errormessage and
// aria-details ("has comment"). VoiceOver says only the visited links and
// aria-current, as its states.
func TestE2EFieldProperties(t *testing.T) {
	e2e(t)
	srv := fieldsServer(t)
	b := openAnnouncing(t, srv, "/other") // visited
	if err := Navigate(b, srv.URL+"/fields"); err != nil {
		t.Fatal(err)
	}
	browseStep(t, b)
	// The page loading put NVDA in browse mode (and read it): back to focus
	// mode, where VoiceOver speaks too.
	browseStep(t, b, nvdaMode(action.NVDAModeFocus))
	for _, c := range []struct{ nvda, vo []string }{
		{[]string{"main landmark", "Skip", "link"}, []string{"main", "Skip", "link", linkHint}},
		{[]string{"Other", "link", "visited"}, []string{"Other", "visited", "link", linkHint}},
		{[]string{"Home", "link", "visited", "current page"}, []string{"Home", "visited", "current page", "link", linkHint}}, // the page itself is visited
		{[]string{"Email", "edit", "name at example dot com", "blank"}, []string{"Email", "edit text", fieldHint}},           // NVDA's symbol level, "some"; then its empty text
		{[]string{"Password", "edit", "protected", "blank"}, []string{"Password", "edit text", fieldHint}},
		{[]string{"Notes", "edit", "multi line", "blank"}, []string{"Notes", "edit text", fieldHint}},
		{[]string{"Code", "edit", "invalid entry", "Code must be 6 digits", "selected 12"}, []string{"Code", "12", "invalid data", "edit text", fieldHint}}, // Tab selects its text; NVDA reads it last
		{[]string{"Save", "button", "has comment"}, []string{"Save", "button", buttonHint}},
	} {
		if nvda, vo, _ := browseStep(t, b, press("Tab")); !reflect.DeepEqual(nvda, c.nvda) || !reflect.DeepEqual(vo, c.vo) {
			t.Errorf("Tab: NVDA %q VoiceOver %q, want NVDA %q VoiceOver %q", nvda, vo, c.nvda, c.vo)
		}
	}
	// Typing into the empty field drops its placeholder.
	browseStep(t, b, typeText("#e", "a"))
	if err := b.active.Focus("#e"); err != nil {
		t.Fatal(err)
	}
	if nvda, _, _ := browseStep(t, b, press("NVDA+Tab")); !reflect.DeepEqual(nvda, []string{"Email", "edit", "focused", "a"}) {
		t.Errorf("Email with text: NVDA %q", nvda)
	}
	// Focused carries them.
	if err := b.active.Focus("#c"); err != nil {
		t.Fatal(err)
	}
	browseStep(t, b)
	if fe, err := Focused(b); err != nil || fe == nil || fe.ErrorMessage == nil || *fe.ErrorMessage != "Code must be 6 digits" {
		t.Errorf("Focused errorMessage: %+v, err %v", fe, err)
	}
	if err := b.active.Focus("a[aria-current]"); err != nil {
		t.Fatal(err)
	}
	browseStep(t, b)
	if fe, err := Focused(b); err != nil || fe == nil || fe.Current == nil || *fe.Current != "page" || !fe.Visited || fe.Aria["aria-current"] != "" {
		t.Errorf("Focused current / visited: %+v, err %v", fe, err)
	}

	b.active.Evaluate(`() => { document.getElementById('e').value = '' }`)
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse))
	for _, c := range []struct {
		key  string
		want []string
	}{
		// A link's states come before its role in browse mode; a link to the
		// page itself is same page too, fragment or not.
		{"Control+Home", []string{"same page", "link", "Skip", "visited", "link", "Other", "visited", "same page", "link", "current page", "Home"}},
		{"ArrowDown", []string{"Email", "edit", "name at example dot com", "Password", "edit", "protected", "Notes"}},
		{"ArrowDown", []string{"edit", "multi line"}}, // its visible <label> was read as text, on the line before
		{"ArrowDown", []string{"Code", "edit", "invalid entry", "12", "Code must be 6 digits", "Code must be 6 digits", "button", "has comment", "Save"}},
	} {
		if nvda, _, _ := browseStep(t, b, press(c.key)); !reflect.DeepEqual(nvda, c.want) {
			t.Errorf("%s: NVDA %q, want %q", c.key, nvda, c.want)
		}
	}
}

// Focus on an editable field reads its text at the caret, after the rest
// (NVDA's getObjectSpeech, which leaves out the value of an object with
// navigable text): a multi-line field the caret's line, not all of it.
func TestE2EFieldCaretText(t *testing.T) {
	e2e(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<!doctype html><title>Caret</title>
<label for="n">Notes</label><textarea id="n">First line
Second line</textarea><button>Go</button>`)
	}))
	t.Cleanup(srv.Close)
	b := openAnnouncing(t, srv, "/")
	browseStep(t, b, nvdaMode(action.NVDAModeFocus))
	b.active.Evaluate(`() => { const n = document.getElementById('n'); n.focus(); n.setSelectionRange(15, 15); }`)
	if nvda, _, _ := browseStep(t, b); !reflect.DeepEqual(nvda, []string{"Notes", "edit", "multi line", "Second line"}) {
		t.Errorf("focus on the field: NVDA %q", nvda)
	}
	// NVDA+Tab reads it as it is now: the caret back on the first line.
	b.active.Evaluate(`() => document.getElementById('n').setSelectionRange(0, 0)`)
	if nvda, _, _ := browseStep(t, b, press("NVDA+Tab")); !reflect.DeepEqual(nvda, []string{"Notes", "edit", "focused", "multi line", "First line"}) {
		t.Errorf("NVDA+Tab: NVDA %q", nvda)
	}
}

// A password field's text is read as Chromium exposes it: a bullet for
// each UTF-16 code unit of its value (an emoji is two), whatever
// -webkit-text-security the page sets (Chrome's own style for a password
// input is disc, !important), the caret's offsets the page's.
func TestE2EPasswordMask(t *testing.T) {
	e2e(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, "<!doctype html><title>Masks</title>"+
			"<input type=\"password\" aria-label=\"Square\" value=\"a\U0001F600b\" style=\"-webkit-text-security: square\">")
	}))
	t.Cleanup(srv.Close)
	b := openAnnouncing(t, srv, "/")
	browseStep(t, b, nvdaMode(action.NVDAModeFocus), press("Tab"))
	b.active.Evaluate(`() => document.activeElement.setSelectionRange(0, 0)`)
	// Right arrow moves past a, then past the emoji's two code units, then
	// past b: a bullet, a bullet, then the end.
	for _, want := range [][]string{{"bullet"}, {"bullet"}, {"blank"}} {
		if nvda, _, _ := browseStep(t, b, press("ArrowRight")); !reflect.DeepEqual(nvda, want) {
			t.Errorf("Right arrow: NVDA %q, want %q", nvda, want)
		}
	}
	if v, _ := b.active.Evaluate(`() => document.activeElement.selectionStart`); fmt.Sprint(v) != "4" {
		t.Errorf("caret at %v, want the end (4 code units)", v)
	}
}

// A field's caret is placed in its text by character, however the page
// counts it: an emoji before the caret (two UTF-16 code units, one
// character) doesn't shift what is read at it. NVDA names the emoji by its
// CLDR name ("grinning face").
func TestE2EFieldCaretPastEmoji(t *testing.T) {
	e2e(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, "<!doctype html><title>Emoji</title><textarea aria-label=\"Notes\">\U0001F600xy\n\U0001F600 Two</textarea>")
	}))
	t.Cleanup(srv.Close)
	b := openAnnouncing(t, srv, "/")
	browseStep(t, b, nvdaMode(action.NVDAModeFocus), press("Tab"))
	b.active.Evaluate(`() => document.querySelector('textarea').setSelectionRange(0, 0)`)
	for _, s := range []struct {
		key  string
		want []string
	}{
		{"ArrowRight", []string{"x"}},
		{"ArrowRight", []string{"y"}},
		{"ArrowDown", []string{"grinning face Two"}},
	} {
		if nvda, _, _ := browseStep(t, b, press(s.key)); !reflect.DeepEqual(nvda, s.want) {
			t.Errorf("%s: NVDA %q, want %q", s.key, nvda, s.want)
		}
	}
	// Say all from the second line's start (four code units in, three
	// characters) reads all of it.
	b.active.Evaluate(`() => document.querySelector('textarea').setSelectionRange(4, 4)`)
	if nvda, _, _ := browseStep(t, b, press("NVDA+ArrowDown")); len(nvda) != 1 || !strings.HasSuffix(nvda[0], "Two") || !strings.HasPrefix(nvda[0], "grinning face") {
		t.Errorf("say all: NVDA %q", nvda)
	}
}
