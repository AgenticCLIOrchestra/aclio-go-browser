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

// Alt+ArrowDown / Alt+ArrowUp in browse mode on a control that takes them
// itself (browseMode's collapseOrExpandControl): NVDA focuses it, saying
// nothing, and hands it the key; a collapsed one puts NVDA in focus mode,
// with its sound, then the page expands it ("expanded"). Focus landing on
// it again next brings NVDA back to browse mode; focus lost to the document
// first ("<title> document" and its first line) forgets it, NVDA staying in focus mode.
// Anywhere else the keys move by sentence.
func TestE2ECollapseOrExpand(t *testing.T) {
	e2e(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<!doctype html><title>Expand</title>
<p>Pick a city.</p>
<label for="c">City</label> <input id="c" role="combobox" aria-expanded="false" aria-controls="l">
<ul id="l" role="listbox" hidden><li role="option">Paris</li></ul>
<p>The end.</p>
<details id="more"><summary>More</summary><p>Hidden text</p></details>
<script>
const c = document.getElementById('c'), l = document.getElementById('l');
c.addEventListener('keydown', (e) => {
  if (e.altKey && (e.key === 'ArrowDown' || e.key === 'ArrowUp')) {
    const open = e.key === 'ArrowDown'; l.hidden = !open; c.setAttribute('aria-expanded', open);
    e.preventDefault();
  }
  if (e.key === 'Enter') { l.hidden = true; c.setAttribute('aria-expanded', false); c.blur(); setTimeout(() => c.focus(), 300); }
});
</script>`)
	}))
	t.Cleanup(srv.Close)
	b := openAnnouncing(t, srv, "/")
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"))
	if nvda, _, _ := browseStep(t, b, press("Alt+ArrowDown")); !reflect.DeepEqual(nvda, []string{"City", "combo box", "collapsed", "editable", "opens list"}) {
		t.Errorf("Alt+ArrowDown on text: NVDA %q, want the next sentence", nvda)
	}
	// On the label, NVDA moves by sentence too; F puts the cursor on the
	// field itself.
	browseStep(t, b, press("f"))
	nvda, _, results := browseStep(t, b, press("Alt+ArrowDown"))
	if !reflect.DeepEqual(nvda, []string{"(sound: focus mode)", "expanded"}) || len(results) != 1 {
		t.Errorf("Alt+ArrowDown on the combo box: NVDA %q, results %q", nvda, results)
	}
	if got := NVDAMode(b); got != action.NVDAModeFocus {
		t.Errorf("mode = %q, want focus", got)
	}
	// The page collapses it and blurs it (the document has focus: NVDA says
	// so, and forgets the expanded control), then focuses it again, NVDA
	// staying in focus mode.
	wait := action.Action{Type: action.TypeWait, Data: action.Wait{Milliseconds: 500}}
	if nvda, _, _ := browseStep(t, b, press("Enter"), wait); !reflect.DeepEqual(nvda, []string{"Expand", "document", "City", "combo box", "collapsed", "editable", "opens list", "blank"}) { // an empty editable combo box
		t.Errorf("Enter, focus lost and back on it: NVDA %q", nvda)
	}
	if got := NVDAMode(b); got != action.NVDAModeFocus {
		t.Errorf("mode after focus returned = %q, want focus", got)
	}
	// With text directly in the body, the document's first line follows
	// "document" (getObjectSpeech, doctext.go); the paragraph before was an
	// embedded object, unspoken.
	browseStep(t, b, js(`document.body.prepend("Choose ")`))
	if nvda, _, _ := browseStep(t, b, press("Enter"), wait); !reflect.DeepEqual(nvda, []string{"Expand", "document", "Choose", "City", "combo box", "collapsed", "editable", "opens list", "blank"}) {
		t.Errorf("Enter with text in the body: NVDA %q", nvda)
	}
	browseStep(t, b, js(`document.body.firstChild.remove()`))
	// VoiceOver's VO-Backslash opens and closes a disclosure triangle (a
	// <summary>) by clicking it; the state change is heard as any is, as
	// when Enter toggles it (the <details> element's open attribute: NVDA
	// alone hears of it, a focus ancestor's state).
	browseStep(t, b, nvdaMode(action.NVDAModeFocus))
	if _, vo, _ := browseStep(t, b, press("VO+Shift+End")); !slices.Contains(vo, "More") {
		t.Fatalf("VO+Shift+End: VoiceOver %q, want the summary", vo)
	}
	open := func() bool {
		t.Helper()
		v, err := b.active.Evaluate(`() => document.getElementById('more').open`)
		if err != nil {
			t.Fatal(err)
		}
		return v.(bool)
	}
	type heard struct{ nvda, vo []string }
	usual := map[bool]heard{}
	for i, want := range []bool{true, false, true, false} {
		key := "Enter" // the page's own toggle first, heard as usual
		if i >= 2 {
			key = "VO+Backslash"
		}
		nvda, vo, results := browseStep(t, b, press(key))
		if open() != want {
			t.Errorf("%s: open %v, want %v", key, open(), want)
		}
		if key == "Enter" {
			usual[want] = heard{nvda, vo}
			continue
		}
		if len(results) == 0 || !strings.Contains(results[0], "disclosure triangle") {
			t.Errorf("VO+Backslash: results %q", results)
		}
		state := map[bool]string{true: "expanded", false: "collapsed"}[want]
		if !slices.Contains(nvda, state) {
			t.Errorf("VO+Backslash: NVDA %q, want %q heard", nvda, state)
		}
		if u, ok := usual[want]; ok && (!sameSpeech(nvda, u.nvda) || !sameSpeech(vo, u.vo)) {
			t.Errorf("VO+Backslash: NVDA %q, VoiceOver %q; Enter: NVDA %q, VoiceOver %q", nvda, vo, u.nvda, u.vo)
		}
	}
	// On text, it does nothing.
	browseStep(t, b, press("VO+Shift+Home"))
	if nvda, vo, results := browseStep(t, b, press("VO+Backslash")); len(nvda) != 0 || len(vo) != 0 || !strings.Contains(results[0], "isn't a disclosure triangle") {
		t.Errorf("VO+Backslash on text: NVDA %q, VoiceOver %q, results %q", nvda, vo, results)
	}
}
