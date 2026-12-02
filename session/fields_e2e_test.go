package session

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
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
// aria-details ("has comment"). VoiceOver says none of them.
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
		{[]string{"main landmark", "Skip", "link"}, []string{"main", "Skip", "link"}},
		{[]string{"Other", "link", "visited"}, []string{"Other", "link"}},
		{[]string{"Home", "link", "visited", "current page"}, []string{"Home", "link"}},        // the page itself is visited
		{[]string{"Email", "edit", "name at example dot com"}, []string{"Email", "edit text"}}, // NVDA's symbol level, "some"
		{[]string{"Password", "edit", "protected"}, []string{"Password", "edit text"}},
		{[]string{"Notes", "edit", "multi line"}, []string{"Notes", "edit text"}},
		{[]string{"Code", "edit", "12", "invalid entry", "Code must be 6 digits"}, []string{"Code", "12", "invalid data", "edit text"}},
		{[]string{"Save", "button", "has comment"}, []string{"Save", "button"}},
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
	if nvda, _, _ := browseStep(t, b, press("NVDA+Tab")); !reflect.DeepEqual(nvda, []string{"Email", "edit", "a"}) {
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
