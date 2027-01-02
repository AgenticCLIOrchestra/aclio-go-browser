package session

import (
	"reflect"
	"strings"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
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
// none of it; it reads a <math> its own way: "math", then its expression in
// words, its parts reached by interacting with it.
func TestE2EMath(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/math")
	step := func(what string, want []string, as ...action.Action) []string {
		t.Helper()
		nvda, vo, results := browseStep(t, b, as...)
		if !reflect.DeepEqual(nvda, want) && (len(nvda) != 0 || len(want) != 0) || len(vo) != 0 {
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

	// VoiceOver reads the <math> as one item, "math"
	// and its expression in words, with the group's hint; VO+Shift+ArrowDown
	// interacts with its parts (x²'s base and exponent), VO+ArrowRight /
	// VO+ArrowLeft step through them without leaving it, VO+Shift+ArrowUp
	// stops interacting. NVDA hears none of it.
	mathHint := "To enter this math, press Control-Option-Shift-Down Arrow."
	for _, s := range []struct {
		key  string
		want []string
	}{
		{"VO+ArrowRight", []string{"Before"}},
		{"VO+ArrowRight", []string{"Area"}},
		{"VO+ArrowRight", []string{"math", "x squared", onPage("math"), mathHint}},
		{"VO+Shift+ArrowDown", []string{voSoundInteract, "x"}},
		{"VO+ArrowRight", []string{"squared"}},
		{"VO+ArrowRight", []string{voSoundBoundary}},
		{"VO+ArrowLeft", []string{"x"}},
		{"VO+Shift+ArrowUp", []string{voSoundStopInteracting, "out of math"}},
		{"VO+ArrowRight", []string{"here"}},
		{"VO+ArrowLeft", []string{"math", "x squared", onPage("math"), mathHint}},
	} {
		if nvda, vo, _ := browseStep(t, b, press(s.key)); len(nvda) != 0 || !reflect.DeepEqual(vo, s.want) {
			t.Errorf("%s: VoiceOver %q (NVDA %q), want %q", s.key, vo, nvda, s.want)
		}
	}

	// A part with parts of its own is a group, left as one: "out of group".
	do(t, b, js(`document.querySelector('p:nth-of-type(2)').insertAdjacentHTML('afterend',
		'<p id="nest"><math><mfrac><mi>a</mi><mi>b</mi></mfrac><mo>+</mo><mn>1</mn></math></p>')`))
	for _, s := range []struct {
		key  string
		want []string
	}{
		{"VO+ArrowRight", []string{"here"}},
		{"VO+ArrowRight", []string{"math", "a over b plus 1", onPage("math"), mathHint}},
		{"VO+Shift+ArrowDown", []string{voSoundInteract, "a over b", "You are currently on a group, inside of a math.", "To enter this group, press Control-Option-Shift-Down Arrow."}},
		{"VO+Shift+ArrowDown", []string{voSoundInteract, "a"}},
		{"VO+Shift+ArrowUp", []string{voSoundStopInteracting, "out of group"}},
		{"VO+Shift+ArrowUp", []string{voSoundStopInteracting, "out of math"}},
	} {
		if nvda, vo, _ := browseStep(t, b, press(s.key)); len(nvda) != 0 || !reflect.DeepEqual(vo, s.want) {
			t.Errorf("%s: VoiceOver %q (NVDA %q), want %q", s.key, vo, nvda, s.want)
		}
	}
	do(t, b, js(`document.getElementById('nest').remove()`))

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

	// Enter (or Space) on math in browse mode (_activatePosition on a
	// Role.MATH object) starts the same interaction, with no click.
	do(t, b, js(`window.mathClicks = 0; for (const m of document.querySelectorAll('math, [role="math"]')) m.addEventListener('click', () => window.mathClicks++)`))
	mathClicks := func() string {
		t.Helper()
		v, err := b.active.Evaluate(`() => String(window.mathClicks)`)
		if err != nil {
			t.Fatal(err)
		}
		s, _ := v.(string)
		return s
	}
	// The listeners make the math clickable (gecko_ia2's
	// IAccessibleAction_click: State.CLICKABLE), which NVDA says among a math
	// field's states, MATH not being one of controlTypes' clickableRoles.
	step("ArrowUp back to the math", []string{"clickable", "x", "squared"}, press("ArrowUp"))
	if results := step("Enter on <math>", []string{"math", "in base", "x"}, press("Enter")); len(results) != 1 || !strings.Contains(results[0], "started interacting with the math") || mathClicks() != "0" {
		t.Errorf("Enter on <math>: results %q, clicks %s", results, mathClicks())
	}
	step("ArrowRight after Enter", []string{"in exponent", "2"}, press("ArrowRight"))
	step("Escape after Enter", []string{"Math", "document", "clickable", "x", "squared"}, press("Escape"))
	step("Space on <math>", []string{"math", "in base", "x"}, press("Space"))
	browseStep(t, b, press("Escape"))

	// A role="math" element without MathML.
	browseStep(t, b, press("Control+End"))
	notMath(`on role="math" without MathML`)
	// Enter: NVDA finds no MathML (LookupError) and does nothing, silently,
	// without clicking it.
	if results := step(`Enter on role="math" without MathML`, nil, press("Enter")); len(results) != 1 || !strings.Contains(results[0], "nothing to activate") || mathClicks() != "0" || NVDAMode(b) != action.NVDAModeBrowse {
		t.Errorf(`Enter on role="math" without MathML: results %q, clicks %s, mode %q`, results, mathClicks(), NVDAMode(b))
	}

	// The Elements List's Activate on a link that starts with math: the
	// object at its start is the math (_activatePosition with
	// info.NVDAObjectAtStart), so its interaction starts, the link neither
	// clicked nor focused (no _focusLastFocusableObject).
	do(t, b, js(`document.body.insertAdjacentHTML('afterbegin', '<p id="zw"><a href="#nowhere" id="zl"><math><mi>z</mi></math> link</a></p>');
		document.getElementById('zl').addEventListener('click', (e) => { e.preventDefault(); window.mathClicks++ })`))
	browseStep(t, b, press("Control+Home"), press("NVDA+F7"))
	if results := step("Elements List Activate on the math link", []string{"math", "zoomed in all of the way", "z"}, press("Enter")); len(results) != 1 || !strings.Contains(results[0], "started interacting with the math") || mathClicks() != "0" {
		t.Errorf("Elements List Activate on the math link: results %q, clicks %s", results, mathClicks())
	}
	if v, _ := b.active.Evaluate(`() => document.activeElement.id`); v == "zl" {
		t.Errorf("Elements List Activate focused the link")
	}
	browseStep(t, b, press("Escape"))
	do(t, b, js(`document.getElementById('zw').remove()`))
	browseStep(t, b, press("Control+End"))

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

	// role="math" on an <img> is a graphic to NVDA (#16007): focused with
	// no MathML, its alt text then "graphic"; with data-mathml it is math
	// as an object. In browse mode it is a graphic either way: read by line
	// ("graphic", then its alt text) and by G, not math to NVDA+Alt+M at
	// the review cursor. VoiceOver says what it said before.
	do(t, b, js(`document.body.insertAdjacentHTML('beforeend',
		'<p><img role="math" tabindex="0" id="emc" alt="E equals m c squared" src="`+gif1x1+`"></p>'
		+ '<p><img role="math" tabindex="0" id="ab" alt="a over b" data-mathml="<math><mfrac><mi>a</mi><mi>b</mi></mfrac></math>" src="`+gif1x1+`"></p>')`))
	if nvda, vo, _ := browseStep(t, b, js(`document.getElementById('emc').focus()`)); !reflect.DeepEqual(nvda, []string{"E equals m c squared", "graphic"}) || !reflect.DeepEqual(vo, []string{"E equals m c squared", "math", onPage("math")}) {
		t.Errorf(`focus on <img role="math">: NVDA %q, VoiceOver %q`, nvda, vo)
	}
	step(`NVDA+Tab on <img role="math">`, []string{"E equals m c squared", "graphic", "focused"}, press("NVDA+Tab"))
	if nvda, vo, _ := browseStep(t, b, js(`document.getElementById('ab').focus()`)); !reflect.DeepEqual(nvda, []string{"a over b", "math", "a", "over", "b"}) || !reflect.DeepEqual(vo, []string{"a over b", "math", onPage("math")}) {
		t.Errorf(`focus on <img role="math" data-mathml>: NVDA %q, VoiceOver %q`, nvda, vo)
	}
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"))
	step("G to the <img role=\"math\">", []string{"E equals m c squared", "graphic"}, press("g"))
	notMath(`on <img role="math">`)
	step("ArrowDown to the <img role=\"math\" data-mathml>", []string{"graphic", "a over b"}, press("ArrowDown"))
	step("G past the last graphic", []string{"no next graphic"}, press("g"))
	step("Shift+G", []string{"E equals m c squared", "graphic"}, press("Shift+G"))

	// Enter on them: focused first, silently (VoiceOver hearing the focus
	// move as any, "clickable" for the listener added), then activated.
	// Without MathML a graphic, clicked; with it math as an object, its
	// interaction started, with no click.
	do(t, b, js(`document.getElementById('emc').blur(); window.imgClicks = '';
		for (const id of ['emc', 'ab']) document.getElementById(id).addEventListener('click', () => window.imgClicks += id)`))
	imgClicks := func() string {
		t.Helper()
		v, _ := b.active.Evaluate(`() => window.imgClicks`)
		s, _ := v.(string)
		return s
	}
	nvda, vo, _ := browseStep(t, b, press("Enter"))
	if len(nvda) != 0 || !reflect.DeepEqual(vo, []string{"E equals m c squared", "math", "clickable", onPage("math")}) || imgClicks() != "emc" {
		t.Errorf(`Enter on <img role="math">: NVDA %q, VoiceOver %q, clicks %q`, nvda, vo, imgClicks())
	}
	step(`ArrowDown to the <img role="math" data-mathml>`, []string{"graphic", "clickable", "a over b"}, press("ArrowDown"))
	nvda, vo, results := browseStep(t, b, press("Enter"))
	if !reflect.DeepEqual(nvda, []string{"math", "in numerator", "a"}) || !reflect.DeepEqual(vo, []string{"a over b", "math", "clickable", onPage("math")}) || imgClicks() != "emc" || len(results) != 1 || !strings.Contains(results[0], "started interacting with the math") {
		t.Errorf(`Enter on <img role="math" data-mathml>: NVDA %q, VoiceOver %q, clicks %q, results %q`, nvda, vo, imgClicks(), results)
	}
}

// gif1x1 is a 1×1 GIF image, as a data URL.
const gif1x1 = "data:image/gif;base64,R0lGODlhAQABAIAAAP///wAAACH5BAEAAAAALAAAAAABAAEAAAICRAEAOw=="

// NVDA's math settings change what NVDA says for math, as MathCAT gets
// them: a preset's SimpleSpeak, Verbose and beep in browse mode, on focus
// and in NVDA+Alt+M's navigation, which starts in the Character mode; the
// Math settings panel (activateMathSettings, bound in Input Gestures) back
// to ClearSpeak, applied by OK, the math read anew under it. VoiceOver says
// what it says with NVDA's defaults.
func TestE2EMathSettings(t *testing.T) {
	e2e(t)
	const frac = `<math><mfrac><mn>1</mn><mrow><mi>x</mi><mo>+</mo><mn>1</mn></mrow></mfrac></math>`
	open := func(s *preset.NVDASettings) *Browser {
		t.Helper()
		b := openAnnouncing(t, liveServer(t), "/math")
		SetNVDASettings(b, s)
		do(t, b, js(`document.body.insertAdjacentHTML('afterbegin', '<p>`+frac+`</p>')`),
			js(`document.body.insertAdjacentHTML('beforeend', '<div role="math" tabindex="0" id="g" data-mathml="`+frac+`"></div>')`))
		return b
	}
	focusVO := func(b *Browser) []string {
		t.Helper()
		browseStep(t, b, nvdaMode(action.NVDAModeFocus))
		_, vo, _ := browseStep(t, b, js(`document.getElementById('g').focus()`))
		return vo
	}
	defaultVO := focusVO(open(nil))

	s := preset.NVDADefaults()
	s.Math.SpeechStyles = map[string]string{"en": "SimpleSpeak"}
	s.Math.Verbosity, s.Math.SpeechSound, s.Math.NavMode = preset.NVDAMathVerbose, preset.NVDAMathBeep, preset.NVDAMathCharacter
	s.Gestures = map[string]string{"kb:nvda+alt+j": "activateMathSettings"}
	b := open(&s)
	step := func(what string, want []string, as ...action.Action) {
		t.Helper()
		if nvda, vo, results := browseStep(t, b, as...); !reflect.DeepEqual(nvda, want) || len(vo) != 0 {
			t.Errorf("%s: NVDA %q (VoiceOver %q, results %q), want %q", what, nvda, vo, results, want)
		}
	}
	simple := []string{"(sound: math start beep)", "fraction", "1 over", "x", "plus 1", "end fraction", "(sound: math end beep)"}
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse))
	step("Control+Home to the math", simple, press("Control+Home"))
	step("NVDA+Alt+M", []string{"math", "in numerator", "1"}, press("NVDA+Alt+M"))
	step("ArrowRight", []string{"in denominator", "x"}, press("ArrowRight"))
	browseStep(t, b, press("Escape"))
	if vo := focusVO(b); !reflect.DeepEqual(vo, defaultVO) {
		t.Errorf("VoiceOver on focused math %q with the settings, %q without", vo, defaultVO)
	}
	if got := b.announcer.last; got == nil || !reflect.DeepEqual(got.MathSpeech, simple) {
		t.Errorf("focused math's speech %q, want %q", got.MathSpeech, simple)
	}

	// The Math panel: Speech style back to ClearSpeak, OK.
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse))
	if nvda, _, _ := browseStep(t, b, press("NVDA+Alt+J")); len(nvda) < 4 || nvda[0] != "NVDA Settings: Math (normal configuration)" {
		t.Fatalf("activateMathSettings: NVDA %q", nvda)
	}
	for range 3 {
		browseStep(t, b, press("Tab"))
	}
	step("Speech style ArrowUp", []string{"Clear Speak"}, press("ArrowUp"))
	browseStep(t, b, press("Enter"))
	step("Control+Home after OK", []string{"(sound: math start beep)", "the fraction with numerator 1", "and denominator", "x", "plus 1",
		"end fraction", "(sound: math end beep)"}, press("Control+Home"))
}
