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

// brailleOutPage has a line of three items, a button with a braille label
// and role description between two links, a paragraph longer than the
// braille display, a button, a group with a braille role description
// around a button, and a text field.
const brailleOutPage = `document.body.innerHTML = '<h1>Top</h1>'
	+ '<div><a href="#home">Home</a> <button aria-braillelabel="OK" aria-brailleroledescription="btn">Okay</button> <a href="#news">News</a></div>'
	+ '<p>The quick brown fox jumps over the lazy dog and then runs far away.</p>'
	+ '<button>Plain</button>'
	+ '<div role="group" aria-label="Sort by" aria-brailleroledescription="grp"><button>Name</button></div>'
	+ '<input aria-label="City" value="Paris">';`

// brailleStep is browseStep with the braille display's lines too.
func brailleStep(t *testing.T, b *Browser, as ...action.Action) (all []preset.Announcement, nvda, vo, braille, results []string) {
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
		if a.Braille {
			braille = append(braille, a.Text)
		}
	}
	return all, preset.NVDASaid(all), preset.VoiceOverSaid(all), braille, results
}

// brailleDots is the row of dots 7 and 8 under cells from to to (0-based,
// to excluded), after a newline, as preset.VoiceOverBrailleShow gives it.
func brailleDots(from, to int) string {
	return "\n" + strings.Repeat(" ", from) + strings.Repeat("⣀", to-from)
}

// VoiceOver's braille display output (preset's VoiceOverBraille): with it
// on, the item the VoiceOver cursor or focus lands on is shown in braille
// too, with the items beside it on the same visual line, dots 7 and 8
// under it, aria-braillelabel and aria-brailleroledescription in place of
// the name and role word (an ancestor group's too, on focus); the panning
// chords move along the line, a word never split, and on to the next or
// previous line, the cursor staying put. With it off nothing changes. NVDA
// never reads the braille attributes.
func TestE2EVoiceOverBrailleOutput(t *testing.T) {
	e2e(t)
	srv := liveServer(t)
	off := openAnnouncing(t, srv, "/blank")
	on := openAnnouncing(t, srv, "/blank")
	SetVoiceOverBraille(on, true)
	if !VoiceOverBraille(on) || VoiceOverBraille(off) {
		t.Fatalf("VoiceOverBraille: on %v, off %v", VoiceOverBraille(on), VoiceOverBraille(off))
	}
	for _, b := range []*Browser{off, on} {
		SetVoiceOverHints(b, false)
		do(t, b, js(brailleOutPage))
		TakeAnnouncements(b)
	}
	// both does as on and off, and checks off's feed is on's without its
	// braille, NVDA never saying a braille label.
	both := func(as ...action.Action) (vo, braille, results []string) {
		t.Helper()
		offAll, _, _, offBraille, offResults := brailleStep(t, off, as...)
		onAll, nvda, vo, braille, results := brailleStep(t, on, as...)
		if slices.Contains(nvda, "OK") || slices.Contains(nvda, "btn") || slices.Contains(nvda, "grp") {
			t.Errorf("%v: NVDA %q, with a braille attribute", as[0].Type, nvda)
		}
		if len(offBraille) != 0 {
			t.Errorf("%v with the display off: braille %q, want none", as[0].Type, offBraille)
		}
		spoken := slices.DeleteFunc(slices.Clone(onAll), func(a preset.Announcement) bool { return a.Braille })
		if !reflect.DeepEqual(offAll, spoken) || !reflect.DeepEqual(offResults, results) {
			t.Errorf("%v: off %+v (%q), on without braille %+v (%q)", as[0].Type, offAll, offResults, spoken, results)
		}
		return vo, braille, results
	}
	step := func(key string, wantVO, wantBraille []string) {
		t.Helper()
		vo, braille, _ := both(press(key))
		if !reflect.DeepEqual(vo, wantVO) {
			t.Errorf("%s: VoiceOver %q, want %q", key, vo, wantVO)
		}
		if !reflect.DeepEqual(braille, wantBraille) {
			t.Errorf("%s: braille %q, want %q", key, braille, wantBraille)
		}
	}
	const items = "Home link OK btn News link"
	browseStep(t, off, press("VO+Home"))
	browseStep(t, on, press("VO+Home"))
	// The three items share a line: each shown with the others, dots 7 and
	// 8 under the cursor's.
	step("VO+ArrowRight", []string{"Home", "link"}, []string{items + brailleDots(0, 9)})
	step("VO+ArrowRight", []string{"Okay", "button"}, []string{items + brailleDots(10, 16)})
	step("VO+ArrowRight", []string{"News", "link"}, []string{items + brailleDots(17, 26)})
	// The paragraph is alone on its lines; its first window ends before
	// the word that doesn't fit.
	long := "The quick brown fox jumps over the lazy "
	step("VO+ArrowRight", []string{"The quick brown fox jumps over the lazy dog and then runs far away."}, []string{long + brailleDots(0, 40)})

	// Panning (Braille Keyboard Input's d+Space / k+Space) moves along the
	// line, then on to the next or previous one, saying nothing and leaving
	// the VoiceOver cursor where it is; off, there is no display to pan.
	for _, b := range []*Browser{off, on} {
		browseStep(t, b, press("VO+Y"))
	}
	pan := func(key, wantResult string, wantBraille []string) {
		t.Helper()
		_, _, vo, braille, results := brailleStep(t, on, press(key))
		if len(vo) != 0 || !reflect.DeepEqual(braille, wantBraille) || len(results) != 1 || !strings.Contains(results[0], wantResult) || !strings.Contains(results[0], "the VoiceOver cursor didn't move") {
			t.Errorf("%s: VoiceOver %q, braille %q, results %q; want braille %q, result with %q", key, vo, braille, results, wantBraille, wantResult)
		}
	}
	pan("k+Space", "panned to cells 41-67 of the line's 67", []string{"dog and then runs far away." + brailleDots(0, 27)})
	pan("k+Space", "panned on to the next line, cells 1-12 of the line's 12", []string{"Plain button"})
	pan("d+Space", "panned on to the previous line, cells 41-67", []string{"dog and then runs far away." + brailleDots(0, 27)})
	pan("d+Space", "panned to cells 1-40", []string{long + brailleDots(0, 40)})
	pan("d+Space", "panned on to the previous line, cells 1-26 of the line's 26", []string{items})
	if _, _, _, _, results := brailleStep(t, off, press("k+Space")); len(results) != 1 || !strings.Contains(results[0], "there is no braille display to pan here") {
		t.Errorf("k+Space with the display off: results %q", results)
	}
	for _, b := range []*Browser{off, on} {
		browseStep(t, b, press("VO+Y"))
	}
	// The cursor stayed on the paragraph: VO+ArrowRight goes on to Plain.
	step("VO+ArrowRight", []string{"Plain", "button"}, []string{"Plain button" + brailleDots(0, 12)})

	// Focus landing on the button: VoiceOver's braille has the braille
	// label, with its neighbours; NVDA says the name, never the label.
	for _, b := range []*Browser{off, on} {
		do(t, b, js(`document.querySelector('a').focus()`))
		TakeAnnouncements(b)
	}
	if vo, braille, _ := both(press("Tab")); !slices.Contains(vo, "Okay") || !reflect.DeepEqual(braille, []string{items + brailleDots(10, 16)}) {
		t.Errorf("Tab: VoiceOver %q, braille %q", vo, braille)
	}
	// Focus entering the group: its braille role description stands for
	// the role word VoiceOver speaks of it as context.
	both(press("Tab")) // News
	both(press("Tab")) // Plain
	if vo, braille, _ := both(press("Tab")); !slices.Contains(vo, "group") || len(braille) != 1 || !strings.Contains(braille[0], "grp") || strings.Contains(braille[0], "group") {
		t.Errorf("Tab into the group: VoiceOver %q, braille %q, want grp for group", vo, braille)
	}
	// A text field: the insertion point, dot 8 before it and dot 7 after.
	vo, braille, _ := both(js(`const i = document.querySelector('input'); i.focus(); i.setSelectionRange(2, 2)`))
	if len(braille) != 1 || !strings.Contains(braille[0], "Paris") || !strings.Contains(braille[0], "⢀⡀") {
		t.Errorf("text field: VoiceOver %q, braille %q, want the insertion point", vo, braille)
	} else if cells, dots, _ := strings.Cut(braille[0], "\n"); []rune(dots)[strings.Index(cells, "Paris")+1] != '⢀' {
		t.Errorf("text field: braille %q, want dot 8 under the a of Paris", braille)
	}
}

// Focus landing on an item of a multi-item line words it as its neighbours
// are (name, then role word), not as the focus speech with its context: a
// link reached by Tab among links, a button in a group beside another.
func TestE2EVoiceOverBrailleFocusWording(t *testing.T) {
	e2e(t)
	srv := liveServer(t)
	b := openAnnouncing(t, srv, "/blank")
	SetVoiceOverBraille(b, true)
	SetVoiceOverHints(b, false)
	do(t, b, js(`document.body.innerHTML = '<p><a href="#0">L0</a> <a href="#1">L1</a> <a href="#2">L2</a> <a href="#3">L3</a></p>'
		+ '<div role="group" aria-label="Sort by"><button>Name</button> <button>Date</button></div>';
		document.querySelector('a').focus()`))
	TakeAnnouncements(b)
	_, _, _, braille, _ := brailleStep(t, b, press("Tab"), press("Tab"))
	want := "L0 link L1 link L2 link L3 link" + brailleDots(16, 23)
	if len(braille) != 2 || braille[1] != want {
		t.Errorf("Tab to L2: braille %q, want the second %q", braille, want)
	}
	do(t, b, js(`document.querySelectorAll('button')[0].focus()`))
	TakeAnnouncements(b)
	_, _, _, braille, _ = brailleStep(t, b, js(`document.querySelectorAll('button')[1].focus()`))
	if len(braille) != 1 || braille[0] != "Sort by group Name button Date button"+brailleDots(26, 37) {
		t.Errorf("focus on Date: braille %q, want the group once, the cursor on Date button", braille)
	}
}

// VoiceOver's braille has its own verbosity (Verbosity > Braille): the
// speech verbosity at Low leaves out a radio button's "selected" and
// "clickable" on text from speech, but the braille display shows both, as at
// High.
func TestE2EVoiceOverBrailleIgnoresSpeechVerbosity(t *testing.T) {
	e2e(t)
	srv := liveServer(t)
	high := openAnnouncing(t, srv, "/blank")
	low := openAnnouncing(t, srv, "/blank")
	SetVoiceOverSpeechVerbosity(low, preset.VoiceOverSpeechVerbosityLow)
	ctl := openAnnouncing(t, srv, "/blank")
	SetVoiceOverControlVerbosity(ctl, map[string]preset.VoiceOverControlSetting{
		preset.VoiceOverControlRadioButton: {Verbosity: preset.VoiceOverControlLow},
		preset.VoiceOverControlText:        {Verbosity: preset.VoiceOverControlLow},
	})
	for _, b := range []*Browser{high, low, ctl} {
		SetVoiceOverBraille(b, true)
		SetVoiceOverHints(b, false)
		do(t, b, js(`document.body.innerHTML = '<div tabindex="0" onclick="">Open settings</div>'
			+ '<div role="radiogroup" aria-label="Shipping"><div role="radio" aria-checked="true" tabindex="0">Express</div><div role="radio" aria-checked="false" tabindex="-1">Standard</div></div>';`))
		TakeAnnouncements(b)
	}
	for _, key := range []string{"Tab", "Tab"} {
		_, _, hiVO, hiBraille, _ := brailleStep(t, high, press(key))
		_, _, loVO, loBraille, _ := brailleStep(t, low, press(key))
		_, _, ctlVO, ctlBraille, _ := brailleStep(t, ctl, press(key))
		if !reflect.DeepEqual(hiBraille, ctlBraille) {
			t.Errorf("%s: braille at High %q, with controls at Low %q; want the same", key, hiBraille, ctlBraille)
		}
		if reflect.DeepEqual(hiVO, ctlVO) {
			t.Errorf("%s: speech with controls at Low %q is as at High; want it trimmed", key, ctlVO)
		}
		if len(hiBraille) == 0 || !reflect.DeepEqual(hiBraille, loBraille) {
			t.Errorf("%s: braille at High %q, at Low %q; want the same", key, hiBraille, loBraille)
		}
		if reflect.DeepEqual(hiVO, loVO) {
			t.Errorf("%s: speech at Low %q is as at High; want it trimmed", key, loVO)
		}
	}
}
