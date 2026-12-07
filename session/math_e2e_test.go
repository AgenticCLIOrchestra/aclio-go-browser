package session

import (
	"reflect"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
)

// NVDA reads math as MathCAT speaks it, with NVDA's defaults (ClearSpeak,
// medium verbosity): x²+1 by line is "x squared plus 1", its role left
// out. NVDA+Alt+M (in every mode, never reaching the page) or Enter on math
// in browse mode starts MathCAT's interaction: "math", then where MathCAT
// zoomed in to; the arrows, Space and Escape are the interaction's, and
// Escape gives focus back to the document, whose line is read again. Off
// math (at the review cursor or navigator object) NVDA+Alt+M says "Not
// math"; a role="math" element with no MathML (no data-mathml, no <math>
// child) is math NVDA has no MathML for: neither starts anything. Input
// help describes the commands. VoiceOver's reading of the math is as it
// always was.
func TestE2EMath(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/math")
	step := func(key string, want []string) []string {
		t.Helper()
		nvda, vo, results := browseStep(t, b, press(key))
		if !(reflect.DeepEqual(nvda, want) || len(nvda) == 0 && len(want) == 0) || len(vo) != 0 {
			t.Errorf("%s: NVDA %q (VoiceOver %q), want %q", key, nvda, vo, want)

		}
		return results
	}
	notMath := func(where string) {
		t.Helper()
		if nvda, vo, _ := browseStep(t, b, press("NVDA+Alt+M")); !reflect.DeepEqual(nvda, []string{"Not math"}) || len(vo) != 0 {
			t.Errorf("NVDA+Alt+M %s: NVDA %q (VoiceOver %q), want \"Not math\"", where, nvda, vo)
		}
	}

	// VoiceOver reads the math as Chromium's tree gives it, as before.
	voSteps(t, b, []voKeyStep{
		{"VO+ArrowRight", []string{"Before"}},
		{"VO+ArrowRight", []string{"Area"}},
		{"VO+ArrowRight", []string{"𝑥"}},
		{"VO+ArrowRight", []string{"2"}},
		{"VO+ArrowRight", []string{"plus"}},
		{"VO+ArrowRight", []string{"1"}},
		{"VO+ArrowRight", []string{"here"}},
	})

	// Focus mode, the review cursor on the document.
	browseStep(t, b, nvdaMode(action.NVDAModeFocus))
	notMath("in focus mode")

	// Browse mode, off math, then on the <math>: MathCAT's speech.
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"))
	notMath("on a paragraph")
	step("ArrowDown", []string{"Area"})
	step("ArrowDown", []string{"x squared plus 1"})

	// NVDA+Alt+M: MathCAT's navigation, zoomed in; ArrowRight moves within
	// the expression, Space reads where it is, Escape leaves.
	if results := step("NVDA+Alt+M", []string{"math", "x squared"}); !reflect.DeepEqual(results, []string{mathNavResult}) {
		t.Errorf("NVDA+Alt+M on <math>: results %q", results)
	}
	step("ArrowRight", []string{"plus"})
	step("ArrowRight", []string{"1"})
	step("Space", []string{"1"})
	step("ArrowUp", []string{"x squared plus 1"})
	step("Escape", []string{"Math", "document", "x squared plus 1"})
	// Back in browse mode: the arrows are its own again.
	step("ArrowUp", []string{"Area"})
	step("ArrowDown", []string{"x squared plus 1"})

	// Enter on the math starts the interaction too, never clicking it.
	step("Enter", []string{"math", "x squared"})
	step("ArrowLeft", []string{"start of math"})
	// Input help in the interaction: MathCAT's commands.
	browseStep(t, b, press("NVDA+1"))
	step("ArrowRight", []string{"right arrow", "Move to next item in math"})
	step("Escape", []string{"escape", "Exit math interaction"})
	browseStep(t, b, press("NVDA+1"))
	step("Escape", []string{"Math", "document", "x squared plus 1"})

	// A role="math" element without MathML: its name, nothing to interact
	// with.
	browseStep(t, b, press("Control+End"))
	if results := step("Enter", nil); len(results) != 1 {
		t.Errorf("Enter on role=\"math\" without MathML: results %q", results)
	}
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

	if keys, err := b.active.Evaluate(`() => window.keys.filter((k) => ['m', 'M', 'ArrowRight', 'ArrowLeft', 'Escape', 'Enter', ' '].includes(k)).length`); err != nil || keys != 0 {
		t.Errorf("NVDA's keys reached the page %v times (%v)", keys, err)
	}
	if clicks, err := b.active.Evaluate(`() => window.clicks`); err != nil || clicks != 0 {
		t.Errorf("the math was clicked %v times (%v)", clicks, err)
	}
}
