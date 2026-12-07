package session

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
)

// The page's JavaScript dialogs are held open as Chrome's, and NVDA reads
// them as focus lands in them: the dialog ("<site> says", its text), then
// the focused control. Keys go to the dialog until it closes; closing it,
// NVDA speaks the page's focus again. VoiceOver hears none of it.
func TestE2EJavaScriptDialogs(t *testing.T) {
	e2e(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		switch r.URL.Path {
		case "/leave":
			fmt.Fprint(w, `<!doctype html><title>Draft</title><a id="away" href="/away">Away</a>
<script>addEventListener('beforeunload', (e) => { e.preventDefault(); e.returnValue = ''; });</script>`)
		case "/away":
			fmt.Fprint(w, `<!doctype html><title>Away</title><p>Gone</p>`)
		default:
			fmt.Fprint(w, `<!doctype html><title>Dialogs</title>
<button id="a" onclick="window.r = alert('Saved')">Save</button>
<button id="c" onclick="window.r = confirm('Delete?')">Delete</button>
<button id="p" onclick="window.r = prompt('Name?', 'Ann')">Name</button>`)
		}
	}))
	t.Cleanup(srv.Close)
	b := openAnnouncing(t, srv, "/")
	title := strings.TrimPrefix(srv.URL, "http://") + " says"
	result := func() any {
		v, err := b.active.Evaluate(`() => window.r`)
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	ends := func(said, want []string) bool {
		return len(said) >= len(want) && reflect.DeepEqual(said[len(said)-len(want):], want)
	}
	noDialog := func(what string, vo []string) {
		t.Helper()
		if slices.ContainsFunc(vo, func(s string) bool { return strings.Contains(s, "says") || s == "OK" }) {
			t.Errorf("%s: VoiceOver %q heard the dialog", what, vo)
		}
	}

	// alert(): the dialog, its text and its OK button; Enter closes it, NVDA
	// back on the page's focus (the button the click focused, which the
	// dialog froze before the screen readers heard it).
	nvda, vo, results := browseStep(t, b, click("#a"))
	if !ends(nvda, []string{title, "dialog", "Saved", "OK", "button"}) {
		t.Errorf("alert: NVDA %q", nvda)
	}
	noDialog("alert", vo)
	if len(results) != 1 || !strings.Contains(results[0], "JavaScript alert dialog") || !strings.Contains(results[0], "Escape") {
		t.Errorf("alert: results %q", results)
	}
	if fe, err := Focused(b); err != nil || fe == nil || fe.Name == nil || *fe.Name != "OK" {
		t.Errorf("Focused with the alert open: %+v (%v)", fe, err)
	}
	if nvda, vo, _ := browseStep(t, b, press("Enter")); !reflect.DeepEqual(nvda, []string{"Save", "button"}) || len(vo) == 0 || vo[0] != "Save" {
		t.Errorf("Enter on the alert: NVDA %q, VoiceOver %q", nvda, vo)
	}
	if dialogOpen(gateOf(b)) {
		t.Fatal("the alert is still open")
	}

	// confirm(), from the keyboard in browse mode: Tab to the button, Enter
	// opens it; Enter presses OK (true), NVDA back in the document, reading
	// its line. Tab to
	// Cancel, then Space (false).
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Tab"))
	nvda, _, _ = browseStep(t, b, press("Enter"))
	if !ends(nvda, []string{title, "dialog", "Delete?", "OK", "button"}) {
		t.Errorf("confirm: NVDA %q", nvda)
	}
	if nvda, _, _ := browseStep(t, b, press("Enter")); !reflect.DeepEqual(nvda, []string{"Dialogs", "document", "button", "Save", "button", "Delete", "button", "Name"}) {
		t.Errorf("Enter on the confirm: NVDA %q", nvda)
	}
	if r := result(); r != true {
		t.Errorf("confirm, Enter: %v", r)
	}
	browseStep(t, b, press("Enter"))
	if nvda, _, _ := browseStep(t, b, press("Tab")); !reflect.DeepEqual(nvda, []string{"Cancel", "button"}) {
		t.Errorf("Tab in the confirm: NVDA %q", nvda)
	}
	browseStep(t, b, press("Space"))
	if r := result(); r != false {
		t.Errorf("confirm, Cancel: %v", r)
	}
	browseStep(t, b, nvdaMode(action.NVDAModeFocus))

	// prompt(): the field has the default text, selected; typing replaces
	// it, echoed, and OK returns it. Escape returns null.
	nvda, _, _ = browseStep(t, b, click("#p"))
	if !ends(nvda, []string{title, "dialog", "Name?", "edit", "selected Ann"}) {
		t.Errorf("prompt: NVDA %q", nvda)
	}
	// Already selected: select all says nothing, as in NVDA.
	if nvda, _, _ := browseStep(t, b, press("Control+a")); len(nvda) != 0 {
		t.Errorf("select all with the text selected: NVDA %q", nvda)
	}
	if nvda, _, _ := browseStep(t, b, typeKeys("Bob")); !reflect.DeepEqual(nvda, []string{"B", "o", "b"}) {
		t.Errorf("typing in the prompt: NVDA %q", nvda)
	}
	if nvda, _, _ := browseStep(t, b, press("Control+a")); !reflect.DeepEqual(nvda, []string{"Bob selected"}) {
		t.Errorf("select all after typing: NVDA %q", nvda)
	}
	browseStep(t, b, press("Enter"))
	if r := result(); r != "Bob" {
		t.Errorf("prompt: %v, want Bob", r)
	}
	browseStep(t, b, click("#p"), press("Escape"))
	if r := result(); r != nil {
		t.Errorf("prompt, Escape: %v, want null", r)
	}

	// While it is open, an action on the page fails rather than hang.
	browseStep(t, b, click("#a"))
	if d := Perform(b, []action.Action{click("#c")}); d[0].Succeeded {
		t.Error("a click with the alert open succeeded")
	}
	browseStep(t, b, press("Escape"))

	// beforeunload: Leave site?, Leave focused; Cancel keeps the page.
	if err := Navigate(b, srv.URL+"/leave"); err != nil {
		t.Fatal(err)
	}
	TakeAnnouncements(b)
	nvda, vo, _ = browseStep(t, b, click("#away"))
	if !ends(nvda, []string{"Leave site?", "dialog", "Changes you made may not be saved.", "Leave", "button"}) {
		t.Errorf("beforeunload: NVDA %q", nvda)
	}
	noDialog("beforeunload", vo)
	if nvda, _, _ := browseStep(t, b, press("Tab")); !reflect.DeepEqual(nvda, []string{"Cancel", "button"}) {
		t.Errorf("Tab in beforeunload: NVDA %q", nvda)
	}
	browseStep(t, b, press("Enter"))
	if u := b.active.URL(); !strings.HasSuffix(u, "/leave") {
		t.Errorf("Cancel left the page: %s", u)
	}
}
