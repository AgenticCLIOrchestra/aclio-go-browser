package session

import (
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// nvdaBraillePage has a heading, a navigation landmark with a link and a
// button with both braille attributes, a check box and a status region.
const nvdaBraillePage = `document.body.innerHTML = '<h1>Top</h1>'
	+ '<nav aria-label="Main"><a href="#home">Home</a> <button aria-braillelabel="OK" aria-brailleroledescription="bttn">Okay</button></nav>'
	+ '<p><input type="checkbox" id="c"><label for="c">Agree</label></p>'
	+ '<div role="status" id="s"></div>';`

// nvdaBrailleStep does as on b, and gives what NVDA showed on its braille
// display, VoiceOver on its, what NVDA said and the results.
func nvdaBrailleStep(t *testing.T, b *Browser, as ...action.Action) (all []preset.Announcement, nvdaBraille, voBraille, nvda, results []string) {
	t.Helper()
	for _, d := range Perform(b, as) {
		if !d.Succeeded {
			t.Fatalf("%v failed: %s", d.Action.Type, *d.Reason)
		}
		if d.Result != nil {
			results = append(results, *d.Result)
		}
	}
	time.Sleep(200 * time.Millisecond)
	all = TakeAnnouncements(b)
	for _, a := range all {
		switch {
		case a.NVDABraille:
			nvdaBraille = append(nvdaBraille, a.Text)
		case a.Braille:
			voBraille = append(voBraille, a.Text)
		}
	}
	return all, nvdaBraille, voBraille, preset.NVDASaid(all), results
}

// NVDA's braille display output (preset's NVDABraille): with it on, the
// focus (its new context first), the browse mode line and a live region's
// text are shown in NVDA's braille, with its role abbreviations and state
// cells, aria-brailleroledescription in place of the role and
// aria-braillelabel never used. Every other announcement, VoiceOver's
// braille included, is as with it off.
func TestE2ENVDABrailleOutput(t *testing.T) {
	e2e(t)
	srv := liveServer(t)
	off := openAnnouncing(t, srv, "/blank")
	on := openAnnouncing(t, srv, "/blank")
	SetNVDABraille(on, true)
	if !NVDABraille(on) || NVDABraille(off) {
		t.Fatalf("NVDABraille: on %v, off %v", NVDABraille(on), NVDABraille(off))
	}
	for _, b := range []*Browser{off, on} {
		SetVoiceOverHints(b, false)
		SetVoiceOverBraille(b, true)
		do(t, b, js(nvdaBraillePage))
		TakeAnnouncements(b)
	}
	// both does as on and off, and checks off's feed is on's without
	// NVDA's braille, NVDA never saying a braille attribute.
	both := func(as ...action.Action) (nvdaBraille, voBraille, results []string) {
		t.Helper()
		offAll, offNVDABraille, _, _, offResults := nvdaBrailleStep(t, off, as...)
		onAll, nvdaBraille, voBraille, nvda, results := nvdaBrailleStep(t, on, as...)
		if slices.Contains(nvda, "OK") || slices.Contains(nvda, "bttn") {
			t.Errorf("%v: NVDA %q, with a braille attribute", as[0].Type, nvda)
		}
		if len(offNVDABraille) != 0 {
			t.Errorf("%v with the display off: NVDA braille %q, want none", as[0].Type, offNVDABraille)
		}
		rest := slices.DeleteFunc(slices.Clone(onAll), func(a preset.Announcement) bool { return a.NVDABraille })
		if !reflect.DeepEqual(offAll, rest) {
			t.Errorf("%v: off %+v, on without NVDA's braille %+v", as[0].Type, offAll, rest)
		}
		// Only braille's own keys tell of the display.
		if !reflect.DeepEqual(offResults, results) && !(len(as) == 1 && as[0].Type == action.TypePress && strings.HasPrefix(as[0].Data.(action.Press).Key, "NVDA+")) {
			t.Errorf("%v: results off %q, on %q", as[0].Type, offResults, results)
		}
		return nvdaBraille, voBraille, results
	}
	step := func(a action.Action, want []string) []string {
		t.Helper()
		got, vo, _ := both(a)
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%v: NVDA braille %q, want %q", a, got, want)
		}
		return vo
	}

	// Focus, in focus mode: the new context, then the object.
	step(press("Tab"), []string{"Main lmk navi Home lnk"})
	// The same context: the object alone; the author's braille role, not
	// the braille label, which VoiceOver shows.
	if vo := step(press("Tab"), []string{"Okay bttn"}); len(vo) == 0 || !strings.Contains(vo[0], "OK bttn") || strings.Contains(vo[0], "Okay") {
		t.Errorf("VoiceOver braille %q, want OK bttn", vo)
	}
	step(press("Tab"), []string{"Agree ⣏⣀⣹ chk"})
	// The focus object changing: shown again, its state cell now checked.
	step(press("Space"), []string{"Agree ⣏⣿⣹ chk"})

	// Browse mode: the line at the caret, each field's text before its
	// content.
	both(nvdaMode(action.NVDAModeBrowse))
	step(press("Control+Home"), []string{"h1 Top"})
	// href="#home" is a same page link in the buffer: "smp" (INTERNAL_LINK).
	step(press("ArrowDown"), []string{"Main lmk navi smp lnk Home bttn Okay"})
	step(press("ArrowDown"), []string{"⣏⣿⣹ chk Agree"})
	// Quick navigation shows the line it lands on.
	step(press("Shift+H"), []string{"h1 Top"})

	// The review cursor's line (document review, following the caret).
	step(press("Numpad8"), []string{"h1 Top"})
	step(press("Numpad9"), []string{"Main lmk navi smp lnk Home bttn Okay"})

	// A live region's text, as a braille message.
	step(js(`document.getElementById('s').textContent = 'Saved'`), []string{"Saved"})

	// Braille's keys: the display follows the tether.
	if _, _, results := both(press("NVDA+Control+T")); len(results) != 1 || !strings.Contains(results[0], "now follows focus and the browse mode caret, not the review cursor") {
		t.Errorf("NVDA+Control+T: %q", results)
	}
	// Tethered to focus, the review cursor's moves aren't shown; the
	// caret's are.
	step(press("Numpad7"), nil)
	step(press("ArrowDown"), []string{"Main lmk navi smp lnk Home bttn Okay"}) // the caret was on Top

	// NVDA's messages (ui.message's braille.handler.message), whatever
	// the tether: quick navigation's error, one-key pass-through. The next
	// thing shown after a key dismisses the message.
	step(press("h"), []string{"no next heading"})
	step(press("ArrowUp"), []string{"h1 Top"})
	step(press("NVDA+F2"), []string{"Pass next key through"})
	step(press("Shift"), nil) // passed through: no key NVDA got
	step(press("ArrowDown"), []string{"Main lmk navi smp lnk Home bttn Okay"})
	// passThroughAudioIndication off: "Focus mode" / "Browse mode" are
	// messages too (browseMode.reportPassThrough).
	quiet := preset.NVDADefaults()
	quiet.PassThroughAudioIndication = false
	for _, b := range []*Browser{off, on} {
		SetNVDASettings(b, &quiet)
	}
	step(press("NVDA+Space"), []string{"Focus mode"})
	step(press("NVDA+Space"), []string{"Browse mode"})
	// Show messages Disabled: none is shown, NVDA saying them all the same.
	quiet.BrailleShowMessages = preset.NVDABrailleMessagesDisabled
	for _, b := range []*Browser{off, on} {
		SetNVDASettings(b, &quiet)
	}
	step(press("h"), nil)
	step(press("NVDA+F2"), nil)
	step(press("Shift"), nil)
	step(press("NVDA+Space"), nil)
	step(press("NVDA+Space"), nil)

	// A text field in focus mode (handleCaretMove): typing, the caret keys
	// and selecting show its region again, the line at the caret, with
	// the cursor's dots 7-8 (cursorShapeFocus) under the caret's cell, or
	// under each selected cell (showSelection), in a row of their own.
	for _, b := range []*Browser{off, on} {
		SetNVDASettings(b, nil)
	}
	both(nvdaMode(action.NVDAModeFocus))
	both(js(`document.body.innerHTML = '<input aria-label="Name"><textarea aria-label="Notes">one\ntwo</textarea>'`))
	// marks is text with row under it: dots 7-8 at each of cols.
	marks := func(text string, cols ...int) string {
		row := []rune(strings.Repeat(" ", slices.Max(cols)+1))
		for _, c := range cols {
			row[c] = '⣀'
		}
		return text + "\n" + string(row)
	}
	step(press("Tab"), []string{"Name edt"})
	step(press("c"), []string{marks("Name edt c", 10)})
	step(press("a"), []string{marks("Name edt ca", 11)})
	// After "t": on the blank cell after the text.
	step(press("t"), []string{marks("Name edt cat", 12)})
	step(press("ArrowLeft"), []string{marks("Name edt cat", 11)})
	// Shift+Home: "ca" selected, no cursor.
	step(press("Shift+Home"), []string{marks("Name edt cat", 9, 10)})
	// A caret that doesn't move shows nothing new.
	step(press("Home"), []string{marks("Name edt cat", 9)})
	step(press("ArrowLeft"), nil)
	// Typing through the type action (typeInField).
	step(typeText("input", "s"), []string{marks("Name edt scat", 10)})
	step(press("Backspace"), []string{marks("Name edt cat", 9)})
	// A textarea's other line is shown alone (hidePreviousRegions).
	step(press("Tab"), []string{"Notes mln edt one"})
	step(press("ArrowDown"), []string{marks("two", 0)})
	step(press("End"), []string{marks("two", 3)})
	// Shift+ArrowUp: the line break after "one" selected, the line the
	// caret is on (the first: the properties again), its blank cell marked.
	step(press("Shift+ArrowUp"), []string{marks("Notes mln edt one", 17)})
}
