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

// brailleOutPage has a button with a braille label and role description,
// and a paragraph longer than the braille display.
const brailleOutPage = `document.body.innerHTML = '<h1>Top</h1>'
	+ '<button aria-braillelabel="OK" aria-brailleroledescription="btn">Okay</button>'
	+ '<p>The quick brown fox jumps over the lazy dog and then runs far away.</p>'
	+ '<button>Plain</button>';`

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

// VoiceOver's braille display output (preset's VoiceOverBraille): with it
// on, the item the VoiceOver cursor or focus lands on is shown in braille
// too, aria-braillelabel and aria-brailleroledescription in place of the
// name and role word; the panning chords move along the line. With it off
// nothing changes. NVDA never reads the braille attributes.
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
	step := func(key string, wantVO, wantBraille []string) {
		t.Helper()
		offAll, _, _, offBraille, offResults := brailleStep(t, off, press(key))
		onAll, nvda, vo, braille, results := brailleStep(t, on, press(key))
		// The cursor moving focus onto the button, NVDA says it by its
		// name, never its braille label.
		if !reflect.DeepEqual(vo, wantVO) || slices.Contains(nvda, "OK") {
			t.Errorf("%s: VoiceOver %q, NVDA %q; want VoiceOver %q", key, vo, nvda, wantVO)
		}
		if !reflect.DeepEqual(braille, wantBraille) {
			t.Errorf("%s: braille %q, want %q", key, braille, wantBraille)
		}
		if len(offBraille) != 0 {
			t.Errorf("%s with the display off: braille %q, want none", key, offBraille)
		}
		// Off, the feed is the same as on without its braille.
		spoken := slices.DeleteFunc(slices.Clone(onAll), func(a preset.Announcement) bool { return a.Braille })
		if !reflect.DeepEqual(offAll, spoken) || !reflect.DeepEqual(offResults, results) {
			t.Errorf("%s: off %+v (%q), on without braille %+v (%q)", key, offAll, offResults, spoken, results)
		}
	}
	browseStep(t, off, press("VO+Home"))
	browseStep(t, on, press("VO+Home"))
	step("VO+ArrowRight", []string{"Okay", "button"}, []string{"OK btn"})
	step("VO+ArrowRight", []string{"The quick brown fox jumps over the lazy dog and then runs far away."}, []string{"The quick brown fox jumps over the lazy "})

	// Panning (Braille Keyboard Input's d+Space / k+Space) moves along the
	// line, saying nothing; off, there is no display to pan.
	for _, b := range []*Browser{off, on} {
		browseStep(t, b, press("VO+Y"))
	}
	if _, _, vo, braille, results := brailleStep(t, on, press("k+Space")); len(vo) != 0 || !reflect.DeepEqual(braille, []string{"dog and then runs far away."}) || len(results) != 1 || !strings.Contains(results[0], "panned to cells 41-67 of the line's 67") {
		t.Errorf("k+Space: VoiceOver %q, braille %q, results %q", vo, braille, results)
	}
	if _, _, vo, braille, results := brailleStep(t, on, press("k+Space")); len(vo) != 0 || len(braille) != 0 || len(results) != 1 || !strings.Contains(results[0], "already shows the end") {
		t.Errorf("k+Space at the end: VoiceOver %q, braille %q, results %q", vo, braille, results)
	}
	if _, _, _, braille, results := brailleStep(t, on, press("d+Space")); !reflect.DeepEqual(braille, []string{"The quick brown fox jumps over the lazy "}) || len(results) != 1 || !strings.Contains(results[0], "panned to cells 1-40") {
		t.Errorf("d+Space: braille %q, results %q", braille, results)
	}
	if _, _, _, _, results := brailleStep(t, off, press("k+Space")); len(results) != 1 || !strings.Contains(results[0], "there is no braille display to pan here") {
		t.Errorf("k+Space with the display off: results %q", results)
	}
	for _, b := range []*Browser{off, on} {
		browseStep(t, b, press("VO+Y"))
	}

	// Focus landing on the button: VoiceOver's braille has the braille
	// label; NVDA says the name, never the braille label.
	for _, b := range []*Browser{off, on} {
		do(t, b, js(`document.querySelector('h1').tabIndex = -1; document.querySelector('h1').focus()`))
		TakeAnnouncements(b)
	}
	_, offNVDA, offVO, _, _ := brailleStep(t, off, press("Tab"))
	_, nvda, vo, braille, _ := brailleStep(t, on, press("Tab"))
	if !reflect.DeepEqual(nvda, offNVDA) || !reflect.DeepEqual(vo, offVO) || slices.Contains(nvda, "OK") || !slices.Contains(nvda, "Okay") {
		t.Errorf("Tab: NVDA %q, VoiceOver %q; off NVDA %q, VoiceOver %q", nvda, vo, offNVDA, offVO)
	}
	if len(braille) != 1 || !strings.Contains(braille[0], "OK btn") {
		t.Errorf("Tab: braille %q, want the button's line with OK btn", braille)
	}
}
