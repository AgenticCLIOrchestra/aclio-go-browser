package session

import (
	"reflect"
	"strings"
	"testing"
	"unicode"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
)

// Pressed a second time, NVDA's report commands and the review cursor's
// current line, word and character spell what they report; a third time
// with character descriptions (the character: its value). NVDA+T copies the
// title on the third press; NVDA+Shift+ArrowUp shows the selection in a
// window on the fourth. Another action between two presses makes the second
// a first press again. Presses count as repeated only within one batch of
// actions (Perform), as NVDA counts them only within multiPressTimeout: the
// same key in the agent's next turn is a first press.
func TestE2ERepeatedPresses(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/doc")
	type step = struct {
		key  string
		want []string
	}
	// check presses each run of the same key in one batch of actions, as
	// NVDA counts a repeat only within multiPressTimeout: the batch says
	// what each press says, in turn (what a later press cuts off is still
	// in it, marked).
	check := func(steps []step) {
		t.Helper()
		for i := 0; i < len(steps); {
			var presses []action.Action
			want := []string{}
			j := i
			for ; j < len(steps) && steps[j].key == steps[i].key; j++ {
				presses = append(presses, press(steps[j].key))
				want = append(want, steps[j].want...)
			}
			if nvda, _, _ := browseStep(t, b, presses...); !reflect.DeepEqual(nvda, want) {
				t.Errorf("%s ×%d: NVDA %q, want %q", steps[i].key, j-i, nvda, want)
			}
			i = j
		}
	}
	// Spelled as NVDA spells it by default: a capital at a higher pitch
	// (capPitchChange 30).
	spelled := func(s string) []string {
		var out []string
		for _, r := range s {
			if unicode.IsUpper(r) {
				out = append(out, "(higher pitch)")
			}
			out = append(out, spellName(nil, nil, string(r)))
		}
		return out
	}

	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"))
	check([]step{
		{"NVDA+ArrowUp", []string{"heading", "level 1", "Welcome"}},
		{"NVDA+ArrowUp", spelled("Welcome")},
		{"NVDA+ArrowUp", []string{"(higher pitch)", "Whiskey", "Echo", "Lima", "Charlie", "Oscar", "Mike", "Echo"}},
		{"Numpad2", []string{"(higher pitch)", "W"}},
		{"Numpad2", []string{"(higher pitch)", "Whiskey"}},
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
	if got := spelled("Doc - G"); !reflect.DeepEqual(got, []string{"(higher pitch)", "D", "o", "c", "space", "dash", "space", "(higher pitch)", "G"}) {
		t.Errorf("spelling = %q", got)
	}
	// Another action between: the second press is a first one again.
	if nvda, _, _ := browseStep(t, b, press("NVDA+t"), nvdaMode(action.NVDAModeBrowse), press("NVDA+t")); !reflect.DeepEqual(nvda, []string{"Doc - Google Chrome", "Doc - Google Chrome"}) {
		t.Errorf("NVDA+t, another action, NVDA+t: NVDA %q", nvda)
	}
	// The same key in the agent's next turn, seconds later, past NVDA's
	// multiPressTimeout: a first press again. NVDA+ArrowUp reads the line
	// each time, NVDA+T over three turns never spells or copies.
	for i := range 2 {
		if nvda, _, _ := browseStep(t, b, press("NVDA+ArrowUp")); !reflect.DeepEqual(nvda, []string{"heading", "level 1", "Welcome"}) {
			t.Errorf("NVDA+ArrowUp, turn %d: NVDA %q", i+1, nvda)
		}
	}
	for i := range 3 {
		if nvda, _, _ := browseStep(t, b, press("NVDA+t")); !reflect.DeepEqual(nvda, []string{"Doc - Google Chrome"}) {
			t.Errorf("NVDA+t, turn %d: NVDA %q", i+1, nvda)
		}
	}

	// Focus mode: the focused element's name, and the selection.
	browseStep(t, b, nvdaMode(action.NVDAModeFocus))
	b.active.Evaluate(`() => { const q = document.getElementById('q'); q.value = 'cats'; q.focus(); q.setSelectionRange(0, 4); }`)
	browseStep(t, b)
	check([]step{
		{"NVDA+Tab", []string{"Query", "edit", "focused", "selected cats"}}, // its text at the caret: what is selected
		{"NVDA+Tab", spelled("Query")},
		{"NVDA+Tab", []string{"(higher pitch)", "Quebec", "Uniform", "Echo", "Romeo", "Yankee"}},
		{"NVDA+Shift+ArrowUp", []string{"cats selected"}},
		{"NVDA+Shift+ArrowUp", spelled("cats")},
		{"NVDA+Shift+ArrowUp", []string{"Charlie", "Alfa", "Tango", "Sierra"}},
	})
	// The fourth press: the selection in NVDA's message window, read as it opens.
	up := press("NVDA+Shift+ArrowUp")
	nvda, _, results := browseStep(t, b, up, up, up, up)
	if want := []string{"NVDA Message", "dialog", "NVDA Message", "cats"}; len(nvda) < len(want) || !reflect.DeepEqual(nvda[len(nvda)-len(want):], want) || len(results) != 4 || !strings.Contains(results[3], "browseable message") {
		t.Errorf("fourth press: NVDA %q, results %q", nvda, results)
	}
}
