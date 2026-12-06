package session

import (
	"reflect"
	"strings"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
)

// Pressed a second time, NVDA's report commands and the review cursor's
// current line, word and character spell what they report; a third time
// with character descriptions (the character: its value). NVDA+T copies the
// title on the third press; NVDA+Shift+ArrowUp shows the selection in a
// window on the fourth. Another action between two presses makes the second
// a first press again.
func TestE2ERepeatedPresses(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/doc")
	type step = struct {
		key  string
		want []string
	}
	check := func(steps []step) {
		t.Helper()
		for _, s := range steps {
			if nvda, _, _ := browseStep(t, b, press(s.key)); !reflect.DeepEqual(nvda, s.want) {
				t.Errorf("%s: NVDA %q, want %q", s.key, nvda, s.want)
			}
		}
	}
	spelled := func(s string) []string {
		var out []string
		for _, r := range s {
			out = append(out, spellName(nil, nil, string(r)))
		}
		return out
	}

	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"))
	check([]step{
		{"NVDA+ArrowUp", []string{"heading", "level 1", "Welcome"}},
		{"NVDA+ArrowUp", spelled("Welcome")},
		{"NVDA+ArrowUp", []string{"Whiskey", "Echo", "Lima", "Charlie", "Oscar", "Mike", "Echo"}},
		{"Numpad2", []string{"W"}},
		{"Numpad2", []string{"Whiskey"}},
		{"Numpad2", []string{"87,", "0", "x", "5", "7"}},
		{"Numpad5", []string{"Welcome"}},
		{"Numpad5", spelled("Welcome")},
		{"Numpad8", []string{"heading", "level 1", "Welcome"}},
		{"Numpad8", spelled("Welcome")},
		{"NVDA+t", []string{"Doc - Google Chrome"}},
		{"NVDA+t", spelled("Doc - Google Chrome")},
		{"NVDA+t", []string{"Copied to clipboard: Doc - Google Chrome"}},
		{"NVDA+c", []string{"Doc - Google Chrome"}},
		{"NVDA+c", spelled("Doc - Google Chrome")},
	})
	if got := spelled("Doc - G"); !reflect.DeepEqual(got, []string{"D", "o", "c", "space", "dash", "space", "G"}) {
		t.Errorf("spelling = %q", got)
	}
	// Another action between: the second press is a first one again.
	browseStep(t, b, press("NVDA+t"), nvdaMode(action.NVDAModeBrowse))
	check([]step{{"NVDA+t", []string{"Doc - Google Chrome"}}})

	// Focus mode: the focused element's name, and the selection.
	browseStep(t, b, nvdaMode(action.NVDAModeFocus))
	b.active.Evaluate(`() => { const q = document.getElementById('q'); q.value = 'cats'; q.focus(); q.setSelectionRange(0, 4); }`)
	browseStep(t, b)
	check([]step{
		{"NVDA+Tab", []string{"Query", "edit", "focused", "selected cats"}}, // its text at the caret: what is selected
		{"NVDA+Tab", spelled("Query")},
		{"NVDA+Tab", []string{"Quebec", "Uniform", "Echo", "Romeo", "Yankee"}},
		{"NVDA+Shift+ArrowUp", []string{"cats selected"}},
		{"NVDA+Shift+ArrowUp", spelled("cats")},
		{"NVDA+Shift+ArrowUp", []string{"Charlie", "Alfa", "Tango", "Sierra"}},
	})
	// The fourth press: the selection in NVDA's message window, read as it opens.
	if nvda, _, results := browseStep(t, b, press("NVDA+Shift+ArrowUp")); !reflect.DeepEqual(nvda, []string{"NVDA Message", "dialog", "NVDA Message", "cats"}) || len(results) != 1 || !strings.Contains(results[0], "browseable message") {
		t.Errorf("fourth press: NVDA %q, results %q", nvda, results)
	}
}
