package session

import (
	"reflect"
	"strings"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
)

// Math as NVDA speaks it, through MathCAT (ClearSpeak, NVDA's default): in
// browse mode a <math> is one line, MathCAT's speech its text ("x
// squared"); focused, it is "math" and MathCAT's speech. NVDA+Alt+M is
// NVDA's in every mode and never reaches the page: off math (at the review
// cursor or navigator object) NVDA says "Not math"; on a <math> it starts
// MathCAT's interaction ("math", then MathCAT zooming in), whose arrows
// move through the expression, Control+C copies it as MathML and Escape
// leaves, the document and the line at the cursor announced again. A
// role="math" element with no MathML (no data-mathml, no <math> child)
// isn't math to NVDA. Input help describes the commands. VoiceOver hears
// none of it.
func TestE2EMath(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/math")
	step := func(what string, want []string, as ...action.Action) []string {
		t.Helper()
		nvda, vo, results := browseStep(t, b, as...)
		if !reflect.DeepEqual(nvda, want) || len(vo) != 0 {
			t.Errorf("%s: NVDA %q (VoiceOver %q, results %q), want %q", what, nvda, vo, results, want)
		}
		return results
	}
	notMath := func(where string) {
		t.Helper()
		step("NVDA+Alt+M "+where, []string{"Not math"}, press("NVDA+Alt+M"))
	}

	// Focus mode, the review cursor on the document.
	browseStep(t, b, nvdaMode(action.NVDAModeFocus))
	notMath("in focus mode")

	// Browse mode, off math, then on the <math>: one line, MathCAT's
	// ClearSpeak ("x" said as a character, then "squared"), its role left
	// out by line.
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"))
	notMath("on a paragraph")
	step("ArrowDown", []string{"Area"}, press("ArrowDown"))
	step("ArrowDown to the math", []string{"x", "squared"}, press("ArrowDown"))
	step("ArrowDown past the math", []string{"here"}, press("ArrowDown"))
	step("ArrowUp back to the math", []string{"x", "squared"}, press("ArrowUp"))

	// NVDA+Alt+M: MathCAT's interaction, arrows moving through it.
	if results := step("NVDA+Alt+M on <math>", []string{"math", "in base", "x"}, press("NVDA+Alt+M")); len(results) != 1 {
		t.Errorf("NVDA+Alt+M on <math>: results %q", results)
	}
	step("ArrowRight", []string{"in exponent", "2"}, press("ArrowRight"))
	step("ArrowUp", []string{"out of exponent", "x", "squared"}, press("ArrowUp"))
	step("Enter", []string{"x", "squared", "inside of nothing more"}, press("Enter"))
	step("Control+C", []string{"copy as mathml"}, press("Control+C"))
	// The navigation position, the <msup>, MathCAT's ids removed, in a
	// <math> with MathML's namespace.
	if got := b.nvda.clipboard; !strings.HasPrefix(got, "<math xmlns='http://www.w3.org/1998/Math/MathML'>\n <msup>") || !strings.HasSuffix(got, "</msup>\n</math>") {
		t.Errorf("Control+C copied %q", got)
	}
	step("Control+Shift+ArrowUp", []string{"x", "squared"}, press("Control+Shift+ArrowUp"))
	// Input help names the math commands.
	browseStep(t, b, press("NVDA+1"))
	step("input help, ArrowRight", []string{"right arrow", "Move to next item in math"}, press("ArrowRight"))
	step("input help, Escape", []string{"escape", "Exit math interaction"}, press("Escape"))
	step("input help, Shift+3", []string{"shift plus 3", "Read placemarker 3 in math"}, press("Shift+3")) // a script: no character
	browseStep(t, b, press("NVDA+1"))
	notMath("while interacting")
	// Escape: back to the document, which says so and reads its line.
	step("Escape", []string{"Math", "document", "x", "squared"}, press("Escape"))
	step("ArrowDown after Escape", []string{"here"}, press("ArrowDown"))

	// A role="math" element without MathML.
	browseStep(t, b, press("Control+End"))
	notMath(`on role="math" without MathML`)

	// Review mode.
	browseStep(t, b, press("Control+Home"), nvdaMode(action.NVDAModeReview))
	notMath("in review mode")

	// Input help.
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("NVDA+1"))
	step("NVDA+Alt+M in input help", []string{"NVDA plus alt plus m", "Begins interaction with math content"}, press("NVDA+Alt+M"))
	browseStep(t, b, press("NVDA+1"))

	if keys, err := b.active.Evaluate(`() => window.keys.filter((k) => k === 'm' || k === 'M' || k === 'Escape' || k === 'ArrowRight').length`); err != nil || keys != 0 {
		t.Errorf("math keys reached the page %v times (%v)", keys, err)
	}

	// Focused math: "math", then MathCAT's speech (getObjectSpeech).
	// VoiceOver says its role, as before.
	do(t, b, js(`document.body.insertAdjacentHTML('beforeend',
		'<div role="math" tabindex="0" id="frac" data-mathml="<math><mfrac><mi>a</mi><mi>b</mi></mfrac></math>"></div>')`))
	browseStep(t, b, nvdaMode(action.NVDAModeFocus))
	if nvda, vo, _ := browseStep(t, b, js(`document.getElementById('frac').focus()`)); !reflect.DeepEqual(nvda, []string{"math", "a", "over", "b"}) || !reflect.DeepEqual(vo, []string{"math", onPage("math")}) {
		t.Errorf("focus on math: NVDA %q, VoiceOver %q", nvda, vo)
	}
	step("NVDA+Tab on math", []string{"math", "focused", "a", "over", "b"}, press("NVDA+Tab"))
}
