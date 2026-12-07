package session

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
)

// NVDA speaks math as MathCAT does (ClearSpeak, English): a <math> is a
// marker of its own in browse mode, its MathML's speech in place of
// Chromium's text, without the role by line and in say all ("x", "squared
// plus 1" for x²+1), with it on focus and NVDA+Tab ("math", "1 half").
// NVDA+Alt+M is NVDA's in every mode and never reaches the page: off math
// (at the review cursor or navigator object) NVDA says "Not math"; on math
// it starts MathCAT's interaction ("math", then MathCAT's ZoomIn), which has
// the keys: arrows run MathCAT's navigation commands and speak what they
// return, Escape leaves. Enter on math in browse mode starts it too. A
// role="math" element with no MathML (no data-mathml, no <math> child)
// isn't math to NVDA+Alt+M. Input help describes the commands.
func TestE2EMath(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/math")
	notMath := func(where string) {
		t.Helper()
		if nvda, vo, _ := browseStep(t, b, press("NVDA+Alt+M")); !reflect.DeepEqual(nvda, []string{"Not math"}) || len(vo) != 0 {
			t.Errorf("NVDA+Alt+M %s: NVDA %q (VoiceOver %q), want \"Not math\"", where, nvda, vo)
		}
	}
	step := func(what string, key string, want ...string) []string {
		t.Helper()
		nvda, vo, results := browseStep(t, b, press(key))
		if !slices.Equal(nvda, want) || len(vo) != 0 {
			t.Errorf("%s (%s): NVDA %q (VoiceOver %q), want %q", what, key, nvda, vo, want)
		}
		return results
	}

	// Focus mode, the review cursor on the document.
	browseStep(t, b, nvdaMode(action.NVDAModeFocus))
	notMath("in focus mode")

	// Browse mode: by line, the math is MathCAT's speech, without "math".
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"))
	notMath("on a paragraph")
	step("ArrowDown", "ArrowDown", "Area")
	step("ArrowDown to the math", "ArrowDown", "x", "squared plus 1")
	step("ArrowDown past the math", "ArrowDown", "here")
	step("ArrowUp to the math", "ArrowUp", "x", "squared plus 1")

	// NVDA+Alt+M on it: MathCAT's navigation, which has the keys.
	if results := step("NVDA+Alt+M on <math>", "NVDA+Alt+M", "math", "x", "squared"); len(results) != 1 || !strings.HasPrefix(results[0], "NVDA started its math interaction") {
		t.Errorf("NVDA+Alt+M on <math>: results %q", results)
	}
	step("MoveNext", "ArrowRight", "plus")
	step("MoveNext", "ArrowRight", "1")
	step("MovePrevious", "ArrowLeft", "plus")
	step("ZoomOut", "ArrowUp", "x", "squared plus 1")
	step("ZoomIn", "ArrowDown", "x", "squared")
	browseStep(t, b, press("NVDA+1"))
	step("input help in the math", "ArrowRight", "right arrow", "Move to next item in math")
	step("input help in the math", "Escape", "escape", "Exit math interaction")
	browseStep(t, b, press("NVDA+1"))
	if results := step("a letter in the math", "x"); len(results) != 1 || !strings.Contains(results[0], "math interaction has the keys") {
		t.Errorf("x in the math: results %q", results)
	}
	if results := step("Escape", "Escape"); len(results) != 1 || !strings.Contains(results[0], "left its math interaction") {
		t.Errorf("Escape: results %q", results)
	}
	step("ArrowDown after leaving the math", "ArrowDown", "here")

	// Enter on the math starts the interaction too.
	step("ArrowUp to the math", "ArrowUp", "x", "squared plus 1")
	step("Enter on the math", "Enter", "math", "x", "squared")
	step("Escape", "Escape")

	// Say all reads the math as by line.
	if nvda, _, _ := browseStep(t, b, press("Control+Home"), press("NVDA+ArrowDown")); !reflect.DeepEqual(nvda, []string{"Before", "Before", "Area", "x", "squared plus 1", "here", "Plain text", "1 half", "y plus 1"}) {
		t.Errorf("say all: NVDA %q", nvda)
	}

	// Focus on a focusable <math>: its role, then its speech, in browse
	// mode, on NVDA+Tab and in focus mode.
	step("Tab to the math", "Tab", "math", "1 half")
	step("NVDA+Tab on the math", "NVDA+Tab", "math", "focused", "1 half")
	browseStep(t, b, nvdaMode(action.NVDAModeFocus), press("Shift+Tab"))
	step("Tab to the math in focus mode", "Tab", "math", "1 half")
	// NVDA+Alt+M there, and Escape back to the focus, spoken again.
	step("NVDA+Alt+M on the focused math", "NVDA+Alt+M", "math", "in numerator", "1")
	step("Escape in focus mode", "Escape", "math", "1 half")

	// A role="math" element without MathML.
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+End"))
	notMath(`on role="math" without MathML`)

	// Review mode.
	browseStep(t, b, press("Control+Home"), nvdaMode(action.NVDAModeReview))
	notMath("in review mode")

	// Input help.
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("NVDA+1"))
	if nvda, _, _ := browseStep(t, b, press("NVDA+Alt+M")); !reflect.DeepEqual(nvda, []string{"insert plus alt plus m", "Begins interaction with math content"}) {
		t.Errorf("NVDA+Alt+M in input help: NVDA %q", nvda)
	}
	browseStep(t, b, press("NVDA+1"))

	if keys, err := b.active.Evaluate(`() => window.keys.filter((k) => k === 'm' || k === 'M' || k === 'x').length`); err != nil || keys != 0 {
		t.Errorf("M or X reached the page %v times (%v)", keys, err)
	}
}
