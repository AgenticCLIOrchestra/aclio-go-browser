package session

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
	"sync"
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
	// content, with the caret's dots 7-8 (cursorShapeFocus) under its cell;
	// the review cursor's line with dot 8 (cursorShapeReview).
	const navLine = "Main lmk navi smp lnk Home bttn Okay"
	browse := func(text string, col int) string { return text + "\n" + strings.Repeat(" ", col) + "⣀" }
	review := func(text string, col int) string { return text + "\n" + strings.Repeat(" ", col) + "⢀" }
	both(nvdaMode(action.NVDAModeBrowse))
	step(press("Control+Home"), []string{browse("h1 Top", 3)})
	// href="#home" is a same page link in the buffer: "smp" (INTERNAL_LINK).
	step(press("ArrowDown"), []string{browse(navLine, 22)})
	step(press("ArrowDown"), []string{browse("⣏⣿⣹ chk Agree", 8)})
	// Quick navigation shows the line it lands on.
	step(press("Shift+H"), []string{browse("h1 Top", 3)})

	// The review cursor's line (document review, following the caret).
	step(press("Numpad8"), []string{review("h1 Top", 3)})
	step(press("Numpad9"), []string{review(navLine, 22)})

	// A live region's text, as a braille message.
	step(js(`document.getElementById('s').textContent = 'Saved'`), []string{"Saved"})

	// Braille's keys: the display follows the tether.
	if _, _, results := both(press("NVDA+Control+T")); len(results) != 1 || !strings.Contains(results[0], "now follows focus and the browse mode caret, not the review cursor") {
		t.Errorf("NVDA+Control+T: %q", results)
	}
	// Tethered to focus, the review cursor's moves aren't shown; the
	// caret's are.
	step(press("Numpad7"), nil)
	step(press("ArrowDown"), []string{browse(navLine, 22)}) // the caret was on Top

	// NVDA's messages (ui.message's braille.handler.message), whatever
	// the tether: quick navigation's error, one-key pass-through. The next
	// thing shown after a key dismisses the message.
	step(press("h"), []string{"no next heading"})
	step(press("ArrowUp"), []string{browse("h1 Top", 3)})
	step(press("NVDA+F2"), []string{"Pass next key through"})
	step(press("Shift"), nil) // passed through: no key NVDA got
	step(press("ArrowDown"), []string{browse(navLine, 22)})
	// passThroughAudioIndication off: "Focus mode" / "Browse mode" are
	// messages too (browseMode.reportPassThrough).
	quiet := preset.NVDADefaults()
	quiet.PassThroughAudioIndication = false
	// Longer than the steps below take: a message's timeout ending shows
	// what went behind it.
	quiet.BrailleMessageTimeout = 20
	for _, b := range []*Browser{off, on} {
		SetNVDASettings(b, &quiet)
	}
	step(press("NVDA+Space"), []string{"Focus mode"})
	step(press("NVDA+Space"), []string{"Browse mode"})
	// Input help (NVDA+1) brailles each key it describes as a message
	// before speaking it (_handleInputHelp's brailleItems): the key's
	// name, the character when it is spoken and the description, joined
	// with two tabs. NVDA+1 to leave brailles its name, which "input help
	// off" replaces; a routing key dismisses it as any message.
	step(press("NVDA+1"), []string{"input help on. Press NVDA+1 again to"})
	step(press("h"), []string{"h\t\tmoves to the next heading"})
	step(press("NVDA+1"), []string{"NVDA+1", "input help off"})
	step(press("NVDA+Space"), []string{"Focus mode"})
	step(press("NVDA+1"), []string{"input help on. Press NVDA+1 again to"})
	step(press("Shift+1"), []string{"shift+1\t\t!"})
	step(press("NVDA+1"), []string{"NVDA+1", "input help off"})
	if _, _, _, nvda, results := nvdaBrailleStep(t, on, press("braille:routing1")); len(nvda) != 0 || len(results) != 1 || !strings.Contains(results[0], "dismissed the braille message") {
		t.Errorf("a routing key on input help's message: NVDA %q, results %q", nvda, results)
	}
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

	// An alert the page inserts (event_alert), an ariaNotify call
	// (event_UIA_notification's ui.message) and a toast
	// (Notification.event_alert), each a braille message: the alert's name
	// and "alert" (no braille label; its text, the description, left out),
	// the announcement's text, the toast's title and "wnd".
	for _, b := range []*Browser{off, on} {
		SetNVDASettings(b, nil)
		rememberPermission(b, srv.URL, []string{permNotifications}, permGranted)
	}
	step(js(`const al = document.createElement('div'); al.setAttribute('role', 'alert'); al.setAttribute('aria-label', 'Upload failed'); al.textContent = 'Try again'; document.body.append(al)`), []string{"Upload failed alert"})
	step(js(`const al = document.createElement('div'); al.setAttribute('role', 'alert'); al.textContent = 'Saved'; document.body.append(al)`), []string{"alert"})
	step(js(`document.ariaNotify('Saved')`), []string{"Saved"})
	step(js(`void new Notification('New message', { body: 'Ann: lunch?' })`), []string{"New message wnd"})
	// Report notifications off: the toast neither spoken nor brailled.
	noToasts := preset.NVDADefaults()
	noToasts.ReportHelpBalloons = false
	for _, b := range []*Browser{off, on} {
		SetNVDASettings(b, &noToasts)
	}
	step(js(`void new Notification('Muted', { body: 'x' })`), nil)
	// Speech off: the braille message all the same.
	for _, b := range []*Browser{off, on} {
		SetNVDASettings(b, nil)
		SetNVDASpeechModes(b, []preset.NVDASpeechMode{preset.NVDASpeechTalk, preset.NVDASpeechOff})
	}
	both(press("NVDA+s"))
	if NVDASpeechMode(on) != preset.NVDASpeechOff {
		t.Fatalf("speech mode %q, want off", NVDASpeechMode(on))
	}
	step(js(`document.ariaNotify('Quiet')`), []string{"Quiet"})
	both(press("NVDA+s"))
	for _, b := range []*Browser{off, on} {
		SetNVDASpeechModes(b, nil)
	}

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
	// The field's region shows its cursor on focus, on the blank cell after
	// its (empty) text.
	step(press("Tab"), []string{marks("Name edt", 9)})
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
	// A textarea's region is focusToHardLeft: the window starts at its text,
	// the line at the caret, "Notes mln edt " before it scrolled back to.
	step(press("Tab"), []string{marks("one", 0)})
	step(press("ArrowDown"), []string{marks("two", 0)})
	step(press("End"), []string{marks("two", 3)})
	// Shift+ArrowUp: the line break after "one" selected, the line the
	// caret is on (the first), its blank cell marked.
	step(press("Shift+ArrowUp"), []string{marks("one", 3)})

	// The display's own keys (braille:…), on the browser with it on alone:
	// with it off they do nothing, so the two would part.
	key := func(k string, want []string) (nvda, results []string) {
		t.Helper()
		_, got, _, nvda, results := nvdaBrailleStep(t, on, press(k))
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s: NVDA braille %q, want %q (results %q)", k, got, want, results)
		}
		return nvda, results
	}
	// braille.textWrap, a line whose 40th and 41st cells are in one word
	// ("cellular", cells 36-43): At word boundaries (the default) ends the
	// window after "braille "; At word or syllable boundaries after "cel",
	// where Pyphen's English hyphenates it (cel-lu-lar; "cellu" would end
	// past the edge), with the mark, and with the text in German
	// (lang="de", whose patterns aren't embedded) after "braille "; Off
	// fills the 40 cells; Show mark when words are cut 39 and the mark.
	// braille:scrollForward goes on from the window's end,
	// braille:scrollBack back to the start; routing key 40 lands on the
	// window's last cell.
	const wrapLine = "lnk Read about refreshable braille cellular and dot pins."
	for _, c := range []struct {
		wrap        preset.NVDABrailleTextWrap
		lang        string
		first, from string
		end         int
		routed      int
	}{
		{"", "", wrapLine[:34], "cells 36-", 35, -1},
		{preset.NVDABrailleTextWrapSyllableBoundaries, "", wrapLine[:38] + "⣀", "cells 39-", 38, 37},
		{preset.NVDABrailleTextWrapSyllableBoundaries, "de", wrapLine[:34], "cells 36-", 35, -1},
		{preset.NVDABrailleTextWrapNone, "", wrapLine[:40], "cells 41-", 40, 39},
		{preset.NVDABrailleTextWrapMarkWordCuts, "", wrapLine[:39] + "⣀", "cells 40-", 39, 38},
	} {
		s := preset.NVDADefaults()
		s.BrailleTextWrap = c.wrap
		SetNVDASettings(on, &s)
		lang := ""
		if c.lang != "" {
			lang = ` lang="` + c.lang + `"`
		}
		do(t, on, js(`document.body.innerHTML = '<p`+lang+`><a href="/x">Read about refreshable braille cellular and dot pins.</a></p>'`))
		do(t, on, nvdaMode(action.NVDAModeBrowse))
		nvdaBrailleStep(t, on)
		if _, got, _, _, _ := nvdaBrailleStep(t, on, press("Control+Home")); !reflect.DeepEqual(got, []string{browse(c.first, 4)}) {
			t.Errorf("text wrap %q %q: the long line %q, want %q", c.wrap, c.lang, got, browse(c.first, 4))
		}
		if nvda, results := key("braille:scrollForward", []string{wrapLine[c.end:]}); len(nvda) != 0 || len(results) != 1 || !strings.Contains(results[0], "scrolled forward to "+c.from) {
			t.Errorf("text wrap %q %q: scrollForward: NVDA %q, results %q, want %s", c.wrap, c.lang, nvda, results, c.from)
		}
		key("braille:scrollBack", []string{browse(c.first, 4)})
		if c.routed >= 0 {
			if nvda, _ := key("braille:routing40", []string{browse(c.first, c.routed)}); len(nvda) != 0 {
				t.Errorf("text wrap %q %q: routing said %q", c.wrap, c.lang, nvda)
			}
		}
	}
	SetNVDASettings(on, nil)
	// A 60 cell line on a 40 cell display: the window holds its first 40
	// cells, not cut (the 41st is a space: _calculateWindowRowBufferOffsets
	// finds it at the window's end), braille:scrollForward the rest from
	// that blank cell (_nextWindow), the caret's cell not in it;
	// braille:scrollBack the start.
	// Nothing is said.
	do(t, on, js(`document.body.innerHTML = '<p><a href="/x">Read about refreshable braille cells and their dot pins.</a></p><p><input aria-label="Name" value="kitchen"></p>'`))
	do(t, on, nvdaMode(action.NVDAModeBrowse))
	nvdaBrailleStep(t, on)
	if _, got, _, _, _ := nvdaBrailleStep(t, on, press("Control+Home")); !reflect.DeepEqual(got, []string{browse("lnk Read about refreshable braille cells", 4)}) {
		t.Errorf("the long line: %q", got)
	}
	if nvda, results := key("braille:scrollForward", []string{" and their dot pins."}); len(nvda) != 0 || len(results) != 1 || !strings.Contains(results[0], "scrolled forward to cells 41-60 of the 60") {
		t.Errorf("scrollForward: NVDA %q, results %q", nvda, results)
	}
	key("braille:scrollBack", []string{browse("lnk Read about refreshable braille cells", 4)})
	// Routing key 10 is on "about"'s "a": browse mode's caret moves there,
	// silently; the next character key goes on from it.
	if nvda, _ := key("braille:routing10", []string{browse("lnk Read about refreshable braille cells", 9)}); len(nvda) != 0 {
		t.Errorf("routing in browse mode said %q", nvda)
	}
	if _, _, _, nvda, _ := nvdaBrailleStep(t, on, press("ArrowRight")); !reflect.DeepEqual(nvda, []string{"b"}) {
		t.Errorf("ArrowRight after routing: NVDA %q, want b", nvda)
	}
	// A focused field: routing key 12 on "kitchen"'s first "t" puts the
	// caret there (setSelectionRange), silently; ArrowRight goes on to "c".
	do(t, on, nvdaMode(action.NVDAModeFocus))
	do(t, on, js(`document.querySelector('input').focus(); document.querySelector('input').setSelectionRange(0, 0)`))
	nvdaBrailleStep(t, on)
	if nvda, _ := key("braille:routing12", []string{marks("Name edt kitchen", 11)}); len(nvda) != 0 {
		t.Errorf("routing in a field said %q", nvda)
	}
	if _, got, _, nvda, _ := nvdaBrailleStep(t, on, press("ArrowRight")); !reflect.DeepEqual(nvda, []string{"c"}) || !reflect.DeepEqual(got, []string{marks("Name edt kitchen", 12)}) {
		t.Errorf("ArrowRight after routing: NVDA %q, braille %q; want c at cell 13", nvda, got)
	}
	// Speak character when routing cursor in text: the character said.
	spoken := preset.NVDADefaults()
	spoken.BrailleSpeakOnRouting = true
	SetNVDASettings(on, &spoken)
	if nvda, _ := key("braille:routing11", []string{marks("Name edt kitchen", 10)}); !reflect.DeepEqual(nvda, []string{"i"}) {
		t.Errorf("speakOnRouting: NVDA %q, want i", nvda)
	}
	SetNVDASettings(on, nil)
	// The braille keyboard: dots 1 2 (uncontracted, "b") typed at the caret.
	key("braille:dots1+2", []string{marks("Name edt kbitchen", 11)})

	// braille:nextLine / braille:previousLine: silent by default; with
	// speakOnNavigatingByUnit on NVDA cancels its speech and says the line
	// it moved to (_speakOnNavigatingByUnit), in browse mode and in a
	// focused field.
	do(t, on, js(`document.body.innerHTML = '<p>First line</p><p>Second line</p><p><textarea aria-label="Notes">one\ntwo</textarea></p>'`))
	do(t, on, nvdaMode(action.NVDAModeBrowse))
	nvdaBrailleStep(t, on)
	if _, got, _, _, _ := nvdaBrailleStep(t, on, press("Control+Home")); !reflect.DeepEqual(got, []string{browse("First line", 0)}) {
		t.Errorf("Control+Home: %q", got)
	}
	if nvda, results := key("braille:nextLine", []string{browse("Second line", 0)}); len(nvda) != 0 || len(results) != 1 || !strings.Contains(results[0], "Nothing was said") {
		t.Errorf("nextLine, speakOnNavigatingByUnit off: NVDA %q, results %q", nvda, results)
	}
	byUnit := preset.NVDADefaults()
	byUnit.BrailleSpeakOnNavigatingByUnit = true
	SetNVDASettings(on, &byUnit)
	if nvda, _ := key("braille:previousLine", []string{browse("First line", 0)}); !reflect.DeepEqual(nvda, []string{"First line"}) {
		t.Errorf("previousLine, speakOnNavigatingByUnit on: NVDA %q, want First line", nvda)
	}
	if nvda, results := key("braille:nextLine", []string{browse("Second line", 0)}); !reflect.DeepEqual(nvda, []string{"Second line"}) || len(results) != 1 || !strings.Contains(results[0], "said the line") {
		t.Errorf("nextLine, speakOnNavigatingByUnit on: NVDA %q, results %q", nvda, results)
	}
	// nvdaItems are NVDA's spoken items in all.
	nvdaItems := func(all []preset.Announcement) []preset.Announcement {
		return slices.DeleteFunc(slices.Clone(all), func(a preset.Announcement) bool { return !a.NVDA })
	}
	// It cancels what NVDA was saying first.
	all, _, _, _, _ := nvdaBrailleStep(t, on, press("ArrowUp"), press("braille:nextLine"))
	if said := nvdaItems(all); len(said) != 2 || said[0].Text != "First line" || !said[0].NVDACutOff || said[1].Text != "Second line" || said[1].NVDACutOff {
		t.Errorf("ArrowUp then nextLine: NVDA %+v, want First line cut off, then Second line", said)
	}

	// The scroll keys cancel NVDA's speech, as any key; with "Interrupt
	// speech while scrolling" Disabled they leave it running (the scroll
	// moving on to the next line silently, speakOnNavigatingByUnit off).
	SetNVDASettings(on, nil)
	all, _, _, _, _ = nvdaBrailleStep(t, on, press("ArrowUp"), press("braille:scrollForward"))
	if said := nvdaItems(all); len(said) != 1 || said[0].Text != "First line" || !said[0].NVDACutOff {
		t.Errorf("ArrowUp then scrollForward: NVDA %+v, want First line cut off", said)
	}
	noInterrupt := preset.NVDADefaults()
	noInterrupt.BrailleInterruptSpeechWhileScrolling = preset.NVDABoolFlagDisabled
	SetNVDASettings(on, &noInterrupt)
	all, _, _, _, _ = nvdaBrailleStep(t, on, press("ArrowUp"), press("braille:scrollForward"))
	if said := nvdaItems(all); len(said) != 1 || said[0].Text != "First line" || said[0].NVDACutOff {
		t.Errorf("ArrowUp then scrollForward, interruption disabled: NVDA %+v, want First line in full", said)
	}
	// Any other key still cancels it.
	all, _, _, _, _ = nvdaBrailleStep(t, on, press("ArrowUp"), press("braille:nextLine"))
	if said := nvdaItems(all); len(said) != 1 || !said[0].NVDACutOff {
		t.Errorf("ArrowUp then nextLine, interruption disabled: NVDA %+v, want First line cut off", said)
	}

	// Say all with interruption Disabled: the scroll key moves the caret on
	// and the line it moved to is spoken, not the say all mark's.
	noInterruptByUnit := noInterrupt
	noInterruptByUnit.BrailleSpeakOnNavigatingByUnit = true
	SetNVDASettings(on, &noInterruptByUnit)
	nvdaBrailleStep(t, on, press("Control+Home"))
	all, _, _, _, _ = nvdaBrailleStep(t, on, press("NVDA+ArrowDown"), press("braille:scrollForward"))
	if said := nvdaItems(all); len(said) == 0 || said[len(said)-1].Text != "Second line" {
		t.Errorf("say all then scrollForward, interruption disabled: NVDA %+v, want Second line last", said)
	}
	if _, _, _, nvda, _ := nvdaBrailleStep(t, on, press("NVDA+ArrowUp")); !reflect.DeepEqual(nvda, []string{"Second line"}) {
		t.Errorf("NVDA+ArrowUp after say all and scrollForward: NVDA %q, want Second line", nvda)
	}

	// A focused textarea: its caret moves by line, the line said.
	SetNVDASettings(on, &byUnit)
	do(t, on, nvdaMode(action.NVDAModeFocus))
	do(t, on, js(`document.querySelector('textarea').focus(); document.querySelector('textarea').setSelectionRange(0, 0)`))
	nvdaBrailleStep(t, on)
	if nvda, _ := key("braille:nextLine", []string{marks("two", 0)}); !reflect.DeepEqual(nvda, []string{"two"}) {
		t.Errorf("nextLine in a field: NVDA %q, want two", nvda)
	}
	if nvda, _ := key("braille:previousLine", []string{marks("one", 0)}); !reflect.DeepEqual(nvda, []string{"one"}) {
		t.Errorf("previousLine in a field: NVDA %q, want one", nvda)
	}
	SetNVDASettings(on, nil)

	// The cursor shape script follows the automatic tether: a review move
	// (Numpad8) tethers it to review, the document gaining focus (Shift+Tab
	// onto it) back to focus.
	tether := preset.NVDADefaults()
	tether.BrailleCursorShapeFocus, tether.BrailleCursorShapeReview = 0xC0, 0x80
	tether.Gestures = map[string]string{"kb:nvda+alt+s": "braille_cycleCursorShape"}
	SetNVDASettings(on, &tether)
	do(t, on, js(`document.body.innerHTML = '<p>Intro</p><button>Go</button>'`))
	do(t, on, nvdaMode(action.NVDAModeBrowse))
	// NVDA+Control+T above set the tether to focus: twice more is automatic.
	nvdaBrailleStep(t, on, press("NVDA+Control+T"), press("NVDA+Control+T"))
	nvdaBrailleStep(t, on, press("Control+Home"), press("Numpad8"))
	nvdaBrailleStep(t, on, press("NVDA+Alt+s"))
	if got := NVDASettings(on); got.BrailleCursorShapeFocus != 0xC0 || got.BrailleCursorShapeReview == 0x80 {
		t.Errorf("shape script after Numpad8: focus %#x review %#x, want the review shape changed", got.BrailleCursorShapeFocus, got.BrailleCursorShapeReview)
	}
	SetNVDASettings(on, &tether)
	do(t, on, nvdaMode(action.NVDAModeFocus))
	nvdaBrailleStep(t, on, press("Tab"), press("Numpad8"), press("Shift+Tab"))
	nvdaBrailleStep(t, on, press("NVDA+Alt+s"))
	if got := NVDASettings(on); got.BrailleCursorShapeFocus == 0xC0 || got.BrailleCursorShapeReview != 0x80 {
		t.Errorf("shape script after Shift+Tab onto the document: focus %#x review %#x, want the focus shape changed", got.BrailleCursorShapeFocus, got.BrailleCursorShapeReview)
	}
	// A read-only review command (NVDA+F9) after a focus change catches the
	// review cursor up with focus (isFocus) and leaves the tether on focus.
	SetNVDASettings(on, &tether)
	nvdaBrailleStep(t, on, press("Tab"), press("Shift+Tab"), press("NVDA+F9"))
	nvdaBrailleStep(t, on, press("NVDA+Alt+s"))
	if got := NVDASettings(on); got.BrailleCursorShapeFocus == 0xC0 || got.BrailleCursorShapeReview != 0x80 {
		t.Errorf("shape script after NVDA+F9: focus %#x review %#x, want the focus shape changed", got.BrailleCursorShapeFocus, got.BrailleCursorShapeReview)
	}
	// A window-review navigator move (NVDA+Numpad8 in the find bar, up to Chrome's window)
	// tethers to review too.
	SetNVDASettings(on, &tether)
	nvdaBrailleStep(t, on, press("Control+F"))
	nvdaBrailleStep(t, on, press("NVDA+Numpad8"))
	nvdaBrailleStep(t, on, press("NVDA+Alt+s"))
	if got := NVDASettings(on); got.BrailleCursorShapeFocus != 0xC0 || got.BrailleCursorShapeReview == 0x80 {
		t.Errorf("shape script after NVDA+Numpad8: focus %#x review %#x, want the review shape changed", got.BrailleCursorShapeFocus, got.BrailleCursorShapeReview)
	}
	nvdaBrailleStep(t, on, press("Escape"))
	SetNVDASettings(on, nil)

	// braille_reportFormatting: the formatting of the text under the cell,
	// as NVDA+F says it (and as a braille message, ui.message).
	do(t, on, nvdaMode(action.NVDAModeFocus))
	do(t, on, js(`document.body.innerHTML = '<p>Hello <b>bold</b> world</p><nav aria-label="Main"><input aria-label="Name" value="kitchen"></nav>'`))
	do(t, on, nvdaMode(action.NVDAModeBrowse))
	nvdaBrailleStep(t, on)
	if _, got, _, _, _ := nvdaBrailleStep(t, on, press("Control+Home")); !reflect.DeepEqual(got, []string{browse("Hello bold world", 0)}) {
		t.Errorf("Control+Home: %q", got)
	}
	_, shown, _, nvda, results := nvdaBrailleStep(t, on, press("braille:reportFormatting8"))
	if len(nvda) != 1 || !strings.Contains(nvda[0], "bold") || len(shown) != 1 || !strings.HasPrefix(nvda[0], shown[0]) || len(results) != 1 || !strings.Contains(results[0], "cell 8") {
		t.Errorf("reportFormatting on bold: NVDA %q, braille %q, results %q", nvda, shown, results)
	}
	if _, _, _, nvda, _ := nvdaBrailleStep(t, on, press("braille:reportFormatting2")); len(nvda) != 1 || strings.Contains(nvda[0], "bold") {
		t.Errorf("reportFormatting on Hello: NVDA %q", nvda)
	}
	// braille_selectRange in browse mode: NVDA's selection, from the first
	// cell's character up to the last's (not it), the change said.
	nvdaBrailleStep(t, on, press("ArrowLeft"), press("ArrowRight"))
	if _, _, _, nvda, results := nvdaBrailleStep(t, on, press("braille:routing6+routing1")); !reflect.DeepEqual(nvda, []string{"Hello selected"}) || len(results) != 1 || !strings.Contains(results[0], `"Hello"`) {
		t.Errorf("selectRange Hello: NVDA %q, results %q", nvda, results)
	}
	if _, _, _, nvda, _ := nvdaBrailleStep(t, on, press("braille:routing1+routing3")); !reflect.DeepEqual(nvda, []string{"llo unselected"}) {
		t.Errorf("selectRange He: NVDA %q", nvda)
	}
	// In native selection mode the page's selection is NVDA's. Its
	// "Native app selection mode enabled" is a braille message too
	// (ui.message), which a routing key dismisses first.
	if _, shown, _, nvda, _ := nvdaBrailleStep(t, on, press("NVDA+Shift+F10")); !reflect.DeepEqual(nvda, []string{"Native app selection mode enabled"}) || !reflect.DeepEqual(shown, []string{"Native app selection mode enabled"}) {
		t.Errorf("NVDA+Shift+F10: NVDA %q, braille %q", nvda, shown)
	}
	if _, _, _, nvda, results := nvdaBrailleStep(t, on, press("braille:routing1")); len(nvda) != 0 || len(results) != 1 || !strings.Contains(results[0], "dismissed the braille message") {
		t.Errorf("a routing key on the message: NVDA %q, results %q", nvda, results)
	}
	if _, _, _, nvda, _ := nvdaBrailleStep(t, on, press("braille:routing7+routing11")); !reflect.DeepEqual(nvda, []string{"bold selected", "He unselected"}) {
		t.Errorf("selectRange bold: NVDA %q", nvda)
	}
	if v, err := on.active.Evaluate(`() => window.getSelection().toString()`); err != nil || v != "bold" {
		t.Errorf("the page's selection in native selection mode: %v %v, want bold", v, err)
	}
	nvdaBrailleStep(t, on, press("NVDA+Shift+F10"))
	// In a focused field: the field's selection, which NVDA's auto select
	// detection says; a cell off its text (the landmark's) can't start it.
	do(t, on, nvdaMode(action.NVDAModeFocus))
	do(t, on, js(`document.querySelector('input').focus(); document.querySelector('input').setSelectionRange(0, 0)`))
	_, shown, _, _, _ = nvdaBrailleStep(t, on)
	if len(shown) == 0 || !strings.Contains(shown[len(shown)-1], "Main lmk") || !strings.Contains(shown[len(shown)-1], "kitchen") {
		t.Fatalf("the field focused: braille %q", shown)
	}
	at := len([]rune(strings.Split(shown[len(shown)-1], "\n")[0][:strings.Index(shown[len(shown)-1], "kitchen")])) + 1 // "kitchen"'s first cell
	if _, _, _, nvda, results := nvdaBrailleStep(t, on, press(fmt.Sprintf("braille:routing%d+routing%d", at, at+4))); !reflect.DeepEqual(nvda, []string{"kitc selected"}) || len(results) != 1 || !strings.Contains(results[0], "focused field") {
		t.Errorf("selectRange in a field: NVDA %q, results %q", nvda, results)
	}
	if v, err := on.active.Evaluate(`() => { const i = document.querySelector('input'); return i.selectionStart + ',' + i.selectionEnd; }`); err != nil || v != "0,4" {
		t.Errorf("the field's selection: %v %v, want 0,4", v, err)
	}
	if _, _, _, nvda, _ := nvdaBrailleStep(t, on, press(fmt.Sprintf("braille:routing1+routing%d", at+2))); !reflect.DeepEqual(nvda, []string{"Selection must start and end in text"}) {
		t.Errorf("selectRange from the landmark: NVDA %q", nvda)
	}
	if _, _, _, nvda, _ := nvdaBrailleStep(t, on, press("braille:routing1+routing3")); !reflect.DeepEqual(nvda, []string{"No selectable text under routing keys"}) {
		t.Errorf("selectRange on the landmark: NVDA %q", nvda)
	}
	if _, _, _, nvda, _ := nvdaBrailleStep(t, on, press("braille:reportFormatting2")); !reflect.DeepEqual(nvda, []string{"No formatting information"}) {
		t.Errorf("reportFormatting on the landmark: NVDA %q", nvda)
	}
	// The braille keyboard with Control held (braille:toggleControl): dots
	// 1 (a) is Control+A, selecting the field's text, not typing "a".
	if _, _, _, nvda, _ := nvdaBrailleStep(t, on, press("braille:toggleControl")); !reflect.DeepEqual(nvda, []string{"ctrl"}) {
		t.Errorf("toggleControl: NVDA %q", nvda)
	}
	nvdaBrailleStep(t, on, press("braille:dots1"))
	if v, err := on.active.Evaluate(`() => { const i = document.querySelector('input'); return i.value + ',' + i.selectionStart + ',' + i.selectionEnd; }`); err != nil || v != "kitchen,0,7" {
		t.Errorf("Control+A from the braille keyboard: %v %v, want kitchen,0,7", v, err)
	}
	if len(on.announcer.nvda.braille.input.mods) != 0 {
		t.Errorf("modifiers held after the character: %q", on.announcer.nvda.braille.input.mods)
	}

	// Asleep, the display's keys do nothing.
	do(t, on, nvdaMode(action.NVDAModeSleep))
	nvdaBrailleStep(t, on)
	if nvda, results := key("braille:routing9", nil); len(nvda) != 0 || len(results) != 1 || !strings.Contains(results[0], "asleep") {
		t.Errorf("asleep: NVDA %q, results %q", nvda, results)
	}
}

// NVDA's braille Formatting display (NVDASettings.BrailleFontFormattingDisplay)
// with font attributes and spelling errors reported in speech and braille:
// with Tags, getFormatFieldBraille's formatting tags show where the
// formatting changes, ⣋⠃⣙ before bold text and ⣋⡃⣙ after it in browse
// mode's line, ⣋⠑⣙ before a word Chrome's spell checker marks and ⣋⡑⣙
// after it in a focused <textarea>'s line; with Liblouis (the default) the
// display shows the text alone. NVDA's speech and VoiceOver's braille and
// speech are the same either way.
func TestE2ENVDABrailleFormattingTags(t *testing.T) {
	e2e(t)
	srv := pageServer(t, `<!doctype html><title>Tags</title>
<p>Some <b>bold</b> text</p>
<p>Plain</p>
<textarea id="t" aria-label="Notes"></textarea>`)
	liblouis := openAnnouncing(t, srv, "/")
	tags := openAnnouncing(t, srv, "/")
	for i, b := range []*Browser{liblouis, tags} {
		SetNVDABraille(b, true)
		SetVoiceOverBraille(b, true)
		s := preset.NVDADefaults()
		preset.SetNVDAFontAttributeReporting(&s, 3) // speech and braille
		preset.SetNVDASpellingErrorFlags(&s, 5)     // speech and braille
		if i == 1 {
			s.BrailleFontFormattingDisplay = preset.NVDAFontFormattingTags
		}
		SetNVDASettings(b, &s)
	}
	// both does as on each, checks everything but NVDA's braille is the
	// same, and gives each one's NVDA braille.
	both := func(as ...action.Action) (plain, tagged []string) {
		t.Helper()
		lAll, plain, _, _, _ := nvdaBrailleStep(t, liblouis, as...)
		tAll, tagged, _, _, _ := nvdaBrailleStep(t, tags, as...)
		drop := func(all []preset.Announcement) []preset.Announcement {
			return slices.DeleteFunc(slices.Clone(all), func(a preset.Announcement) bool { return a.NVDABraille })
		}
		if l, g := drop(lAll), drop(tAll); !reflect.DeepEqual(l, g) {
			t.Errorf("%v: Liblouis %+v, Tags %+v (but NVDA's braille)", as[0].Type, l, g)
		}
		return plain, tagged
	}
	last := func(s []string) string {
		if len(s) == 0 {
			return ""
		}
		return preset.NVDABrailleCellsOf(s[len(s)-1])
	}

	both(nvdaMode(action.NVDAModeBrowse))
	plain, tagged := both(press("Control+Home"))
	if got := last(plain); got != "Some bold text" {
		t.Errorf("Liblouis, the bold line: %q", got)
	}
	if got, want := last(tagged), "Some ⣋⠃⣙ bold ⣋⡃⣙ text"; got != want {
		t.Errorf("Tags, the bold line: %q, want %q", got, want)
	}
	// "text" isn't bold: the next line has no end tag.
	if _, tagged := both(press("ArrowDown")); last(tagged) != "Plain" {
		t.Errorf("Tags, the next line: %q, want Plain", tagged)
	}

	both(nvdaMode(action.NVDAModeFocus))
	both(click("#t"))
	plain, tagged = both(typeText("#t", "teh cat"))
	if got := last(plain); !strings.HasSuffix(got, "teh cat") || strings.ContainsAny(got, "⣋⣙") {
		t.Errorf("Liblouis, the misspelt word: %q", got)
	}
	if got, want := last(tagged), "⣋⠑⣙ teh ⣋⡑⣙  cat"; !strings.HasSuffix(got, want) {
		t.Errorf("Tags, the misspelt word: %q, want it to end %q", got, want)
	}
}

// NVDA+Alt+K's automatic scroll moves browse mode's caret a line each
// interval (4 seconds: 40 cells at 10 a second), once its call has run
// after the message timeout, as braille:scrollForward at the end of the
// window does (nextLine); at the document's end it stops. A focus change
// (_doNewObject) and NVDA+Alt+K again stop it.
func TestE2ENVDABrailleOutputAutoScroll(t *testing.T) {
	e2e(t)
	var mu sync.Mutex
	now := time.Date(2026, 12, 23, 9, 0, 0, 0, time.Local)
	saved := clock
	clock = func() time.Time { mu.Lock(); defer mu.Unlock(); return now }
	t.Cleanup(func() { clock = saved })
	b := openAnnouncing(t, liveServer(t), "/blank")
	SetNVDABraille(b, true)
	do(t, b, js(nvdaBraillePage))
	nvdaBrailleStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"))
	browse := func(text string, col int) string { return text + "\n" + strings.Repeat(" ", col) + "⣀" }
	const navLine = "Main lmk navi smp lnk Home bttn Okay"
	wait := func(d time.Duration) []string {
		t.Helper()
		mu.Lock()
		now = now.Add(d)
		mu.Unlock()
		var out []string
		for _, a := range TakeAnnouncements(b) {
			if a.NVDABraille {
				out = append(out, a.Text)
			}
		}
		return out
	}
	scrolling := func() bool {
		b.announcer.mu.Lock()
		defer b.announcer.mu.Unlock()
		return nvdaBrailleScrolling(b.announcer.nvda, clock())
	}
	start := func() {
		t.Helper()
		if _, _, _, _, res := nvdaBrailleStep(t, b, press("NVDA+Alt+K")); len(res) != 1 || !strings.Contains(res[0], "scrolls forward every 4 seconds") {
			t.Fatalf("NVDA+Alt+K: %q", res)
		}
	}
	start()
	if got := wait(7900 * time.Millisecond); got != nil {
		t.Errorf("before the first scroll: NVDA braille %q", got)
	}
	if got, want := wait(100*time.Millisecond), []string{browse(navLine, 22)}; !reflect.DeepEqual(got, want) {
		t.Errorf("the first scroll: NVDA braille %q, want %q", got, want)
	}
	if got, want := wait(4*time.Second), []string{browse("⣏⣀⣹ chk Agree", 8)}; !reflect.DeepEqual(got, want) {
		t.Errorf("the second scroll: NVDA braille %q, want %q", got, want)
	}
	wait(time.Minute)
	if scrolling() {
		t.Error("the document's end left the scrolling running")
	}
	// A focus change stops it.
	nvdaBrailleStep(t, b, press("Control+Home"))
	start()
	if got := wait(8 * time.Second); !reflect.DeepEqual(got, []string{browse(navLine, 22)}) {
		t.Errorf("started again: NVDA braille %q", got)
	}
	nvdaBrailleStep(t, b, press("Tab"))
	if scrolling() {
		t.Error("a focus change left the scrolling running")
	}
	wait(time.Minute)
	// NVDA+Alt+K again stops it.
	nvdaBrailleStep(t, b, press("Control+Home"))
	start()
	wait(8 * time.Second)
	if _, _, _, _, res := nvdaBrailleStep(t, b, press("NVDA+Alt+K")); len(res) != 1 || !strings.Contains(res[0], "stopped braille's automatic scrolling") || scrolling() {
		t.Errorf("NVDA+Alt+K again: %q", res)
	}
	if got := wait(time.Minute); got != nil {
		t.Errorf("stopped, a minute on: NVDA braille %q", got)
	}
}

// A focused field's caret moving between lines that look the same (a second
// blank line) is movement: one long catch-up still runs every step due,
// ending at the field's end.
func TestE2ENVDABrailleOutputAutoScrollIdenticalLines(t *testing.T) {
	e2e(t)
	var mu sync.Mutex
	now := time.Date(2026, 12, 23, 9, 0, 0, 0, time.Local)
	saved := clock
	clock = func() time.Time { mu.Lock(); defer mu.Unlock(); return now }
	t.Cleanup(func() { clock = saved })
	b := openAnnouncing(t, liveServer(t), "/blank")
	SetNVDABraille(b, true)
	do(t, b, js(`document.body.innerHTML = '<textarea aria-label="Notes">one\ntwo\n\n\nfive\nsix\nseven</textarea>'; var t = document.querySelector('textarea'); t.focus(); t.setSelectionRange(0, 0)`))
	nvdaBrailleStep(t, b, press("Control+Home"))
	if _, _, _, _, res := nvdaBrailleStep(t, b, press("NVDA+Alt+K")); len(res) != 1 || !strings.Contains(res[0], "scrolls forward every 4 seconds") {
		t.Fatalf("NVDA+Alt+K: %q", res)
	}
	mu.Lock()
	now = now.Add(60 * time.Second)
	mu.Unlock()
	nvdaBrailleStep(t, b, press("NVDA+Alt+K")) // catches up (and stops it, if it still ran)
	b.announcer.mu.Lock()
	c := caretOf(b.announcer)
	b.announcer.mu.Unlock()
	if want := len("one\ntwo\n\n\nfive\nsix\n"); !c.OK || c.Start < want {
		t.Errorf("caret at %d after the long catch-up, want the last line (from %d)", c.Start, want)
	}
}
