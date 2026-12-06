package session

import (
	"reflect"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
)

// NVDA+Alt+M is NVDA's in every mode and never reaches the page: off math
// (at the review cursor or navigator object) NVDA says "Not math"; on a
// <math> it would start MathCAT's interaction, which the simulation doesn't
// run, and says nothing. A role="math" element with no MathML (no
// data-mathml, no <math> child) isn't math to NVDA. Input help describes the
// command.
func TestE2EMath(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/math")
	const notSimulated = "NVDA command not simulated: NVDA would start MathCAT's interaction with the math at its review cursor or navigator object, but the simulation doesn't run MathCAT. Nothing happened, and the key didn't reach the page."
	notMath := func(where string) {
		t.Helper()
		if nvda, vo, _ := browseStep(t, b, press("NVDA+Alt+M")); !reflect.DeepEqual(nvda, []string{"Not math"}) || len(vo) != 0 {
			t.Errorf("NVDA+Alt+M %s: NVDA %q (VoiceOver %q), want \"Not math\"", where, nvda, vo)
		}
	}

	// Focus mode, the review cursor on the document.
	browseStep(t, b, nvdaMode(action.NVDAModeFocus))
	notMath("in focus mode")

	// Browse mode, off math, then on the <math>'s text.
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"))
	notMath("on a paragraph")
	browseStep(t, b, press("ArrowDown"))
	if nvda, _, _ := browseStep(t, b, press("ArrowDown")); !reflect.DeepEqual(nvda, []string{"x"}) {
		t.Fatalf("ArrowDown to the math: NVDA %q", nvda)
	}
	if nvda, _, results := browseStep(t, b, press("NVDA+Alt+M")); len(nvda) != 0 || !reflect.DeepEqual(results, []string{notSimulated}) {
		t.Errorf("NVDA+Alt+M on <math>: NVDA %q, results %q", nvda, results)
	}

	// A role="math" element without MathML.
	browseStep(t, b, press("Control+End"))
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

	if keys, err := b.active.Evaluate(`() => window.keys.filter((k) => k === 'm' || k === 'M').length`); err != nil || keys != 0 {
		t.Errorf("M reached the page %v times (%v)", keys, err)
	}
}
