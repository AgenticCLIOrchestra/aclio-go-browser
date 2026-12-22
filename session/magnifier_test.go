package session

import (
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// The magnifier's, braille's, touch support's and reload plugins' keys say
// what NVDA says, keep the state they cycle for the next press, and
// NVDA+Control+C / NVDA+Control+R save and revert it; the screen curtain
// stops and restarts the magnifier. Time passes as clock says.
func TestMagnifierAndBrailleKeys(t *testing.T) {
	now := time.Date(2026, 12, 15, 9, 0, 0, 0, time.Local)
	saved := clock
	clock = func() time.Time { return now }
	t.Cleanup(func() { clock = saved })
	b := &Browser{}
	b.announcer = &announcer{nvda: nvdaOf(b)}
	st := b.nvda
	s := preset.NVDADefaults()
	s.ScreenCurtainWarnOnLoad, s.ScreenCurtainPlayToggleSounds = false, false
	SetNVDASettings(b, &s)
	expect := func(key string, want ...string) string {
		t.Helper()
		b.announcer.said = nil
		handled, result, err := nvdaKey(b, key)
		if err != nil || !handled || result == nil {
			t.Fatalf("%s: handled %v, result %v, err %v", key, handled, result, err)
		}
		if strings.Contains(*result, "not simulated") {
			t.Errorf("%s: result %q", key, *result)
		}
		if got := preset.NVDASaid(b.announcer.said); !reflect.DeepEqual(got, want) && !(len(got) == 0 && len(want) == 0) {
			t.Errorf("%s: NVDA %q, want %q", key, got, want)
		}
		return *result
	}
	// curtain is NVDA+Control+Escape pressed repeats times before (its
	// script needs a page, which this test has none of).
	curtain := func(repeats int, want ...string) {
		t.Helper()
		b.announcer.said = nil
		toggleScreenCurtain(b.announcer, repeats)
		st.lastKey = ""
		if got := preset.NVDASaid(b.announcer.said); !reflect.DeepEqual(got, want) {
			t.Errorf("NVDA+Control+Escape (%d): NVDA %q, want %q", repeats, got, want)
		}
	}

	// The magnifier, off.
	expect("NVDA+Shift+i", "Cannot cycle color filters when Magnifier is not active.")
	expect("NVDA+Shift+l", "Cannot show screen overview when Magnifier is not active.")
	expect("NVDA+Shift+-", "Cannot zoom out when Magnifier is not active.")
	// Zooming in starts it, at its zoom.
	expect("NVDA+Shift+=", "Magnifier enabled")
	if !st.magnifier.running || !st.magnifierConf.enabled || st.magnifierConf.zoomLevel() != 200 {
		t.Errorf("after zooming in: %+v, %+v", st.magnifier, st.magnifierConf)
	}
	expect("NVDA+Shift+=", "2.5x")
	for _, want := range []string{"2.0x", "1.5x", "1.0x", "1.0x"} {
		expect("NVDA+Shift+-", want)
	}
	expect("NVDA+Shift+=", "1.5x")
	expect("NVDA+Shift+i", "Color filter Grayscale")
	expect("NVDA+Shift+i", "Color filter Inverted")
	expect("NVDA+Shift+i", "Color filter Normal")
	expect("NVDA+Shift+i", "Color filter Grayscale")
	// The overview, then back to normal view once it has zoomed back.
	expect("NVDA+Shift+l", "Showing entire screen")
	now = now.Add(time.Second)
	expect("NVDA+Shift+l", "The screen overview is already active")
	now = now.Add(2 * time.Second)
	expect("NVDA+Control+F3", "Back to normal view", "Plugins reloaded")
	expect("NVDA+Shift+w", "Magnifier disabled")
	expect("NVDA+Shift+w", "Magnifier enabled")

	// The screen curtain stops it silently, it can't start under the
	// curtain, and the curtain going off starts it again.
	curtain(0, "Temporary Screen curtain, enabled until next restart")
	if st.magnifier.running || !st.magnifierConf.enabled {
		t.Errorf("under the curtain: %+v, %+v", st.magnifier, st.magnifierConf)
	}
	expect("NVDA+Shift+i", "Cannot cycle color filters when Magnifier is not active.")
	expect("NVDA+Shift+w", "Cannot enable magnifier. Please disable screen curtain first.")
	curtain(0, "Screen curtain disabled")
	if !st.magnifier.running || !st.magnifierConf.enabled {
		t.Errorf("after the curtain: %+v, %+v", st.magnifier, st.magnifierConf)
	}

	// Braille.
	expect("NVDA+Control+t", "Braille tethered to focus")
	expect("NVDA+Control+t", "Braille tethered to review")
	expect("NVDA+Control+t", "Braille tethered automatically")
	expect("NVDA+Control+t", "Braille tethered to focus")
	expect("NVDA+Alt+l", "Scroll rate 50")
	expect("NVDA+Alt+j", "Scroll rate 47")
	expect("NVDA+Alt+j", "Scroll rate 45")
	// Automatic scroll: disabled only while the enabling call is pending.
	expect("NVDA+Alt+k", "Automatic scrolling enabled")
	now = now.Add(time.Second)
	expect("NVDA+Alt+k", "Automatic scrolling disabled")
	expect("NVDA+Alt+k", "Automatic scrolling enabled")
	now = now.Add(5 * time.Second)
	expect("NVDA+Alt+k", "Automatic scrolling enabled")
	expect("NVDA+Alt+t", "Braille mode display speech output")
	expect("NVDA+Control+t", "Action unavailable while the braille mode is set to speech output")
	now = now.Add(5 * time.Second)
	// Speech output: the call is made at once, so it never stays pending.
	expect("NVDA+Alt+k", "Automatic scrolling enabled")
	expect("NVDA+Alt+k", "Automatic scrolling enabled")
	expect("NVDA+Alt+t", "Braille mode follow cursors")
	expect("NVDA+Control+Alt+t", "Touch interaction not supported")

	// Saved and reverted with the configuration.
	expect("NVDA+Control+c", "Configuration saved")
	expect("NVDA+Shift+w", "Magnifier disabled")
	expect("NVDA+Control+t", "Braille tethered to review")
	expect("NVDA+Alt+l", "Scroll rate 47")
	expect("NVDA+Control+r", "Configuration applied")
	if !st.magnifier.running || st.magnifierConf.filter != filterGrayscale || st.magnifierConf.zoomLevel() != 150 || st.brailleConf.tether != tetherFocus || st.brailleConf.autoScrollRate() != 9.5 {
		t.Errorf("after NVDA+Control+R: %+v, %+v, %+v", st.magnifier, st.magnifierConf, st.brailleConf)
	}
	expect("NVDA+Shift+i", "Color filter Inverted")
	expect("NVDA+Control+r", "Configuration applied")
	expect("NVDA+Control+r")
	expect("NVDA+Control+r", "Configuration restored to factory defaults")
	if st.magnifier.running || st.magnifierConf != (magnifierConfig{}) || st.brailleConf != (brailleConfig{}) {
		t.Errorf("after factory defaults: %+v, %+v, %+v", st.magnifier, st.magnifierConf, st.brailleConf)
	}
	SetNVDASettings(b, &s) // the curtain's warning off again
	// A saved enabled magnifier under the screen curtain: the revert can't
	// start it, and magnifier.enabled goes off.
	expect("NVDA+Shift+w", "Magnifier enabled")
	expect("NVDA+Control+c", "Configuration saved")
	curtain(0, "Temporary Screen curtain, enabled until next restart")
	curtain(1, "Screen curtain enabled")
	expect("NVDA+Control+r", "Configuration applied") // the curtain's configuration has it off
	if st.curtain.running || !st.magnifier.running {
		t.Errorf("after reverting with the curtain off in the configuration: curtain %v, magnifier %+v", st.curtain.running, st.magnifier)
	}
	curtain(0, "Temporary Screen curtain, enabled until next restart")
	expect("NVDA+Shift+i", "Cannot cycle color filters when Magnifier is not active.")
	curtain(1, "Screen curtain enabled")
	expect("NVDA+Control+c", "Configuration saved")
	expect("NVDA+Control+r", "Configuration applied")
	if !st.curtain.running || st.magnifier.running || st.magnifierConf.enabled {
		t.Errorf("after reverting under the curtain: curtain %v, magnifier %+v, %+v", st.curtain.running, st.magnifier, st.magnifierConf)
	}

	// The keys of windows the simulation doesn't have say so, each.
	for _, k := range []string{"NVDA+Control+Z", "NVDA+Alt+R", "NVDA+Alt+Tab", "NVDA+Control+A"} {
		b.announcer.said = nil
		handled, result, _ := nvdaKey(b, k)
		if !handled || result == nil || !strings.HasPrefix(*result, "NVDA command not simulated: "+k) || len(b.announcer.said) != 0 {
			t.Errorf("%s: handled %v, result %v, said %+v", k, handled, result, b.announcer.said)
		}
	}

	// Asleep, the keys reach the page; in input help they are described.
	if err := setNVDAMode(b, action.NVDAModeSleep); err != nil {
		t.Fatal(err)
	}
	if handled, _, _ := nvdaKey(b, "NVDA+Shift+w"); handled {
		t.Error("asleep, NVDA+Shift+W was handled by NVDA")
	}
	setNVDAMode(b, action.NVDAModeFocus)
	nvdaKey(b, "NVDA+1")
	b.announcer.said = nil
	nvdaKey(b, "NVDA+Shift+w")
	if got := preset.NVDASaid(b.announcer.said); len(got) == 0 || !strings.Contains(got[len(got)-1], "Toggle the magnifier on and off") {
		t.Errorf("input help, NVDA+Shift+W: %q", got)
	}
}

// With NVDA's braille display on (SetNVDABraille), braille's keys tell of
// the display instead of saying there is none; NVDA says the same.
func TestNVDABrailleKeys(t *testing.T) {
	now := time.Date(2026, 12, 22, 9, 0, 0, 0, time.Local)
	saved := clock
	clock = func() time.Time { return now }
	t.Cleanup(func() { clock = saved })
	b := &Browser{}
	b.announcer = &announcer{nvda: nvdaOf(b)}
	SetNVDABraille(b, true)
	for _, c := range []struct{ key, want, said string }{
		{"NVDA+Control+t", "its braille display now follows focus and the browse mode caret, not the review cursor", "Braille tethered to focus"},
		{"NVDA+Alt+t", "its braille display now shows what NVDA speaks", "Braille mode display speech output"},
		{"NVDA+Alt+t", "its braille display follows focus and the review cursor again", "Braille mode follow cursors"},
		{"NVDA+Alt+k", "the simulated braille display gives each thing it shows whole", "Automatic scrolling enabled"},
		{"NVDA+Alt+k", "nothing changes on its braille display", "Automatic scrolling disabled"},
		{"NVDA+Alt+l", "the simulated braille display gives each thing it shows whole, so nothing scrolls", "Scroll rate 50"},
	} {
		b.announcer.said = nil
		handled, result, err := nvdaKey(b, c.key)
		if err != nil || !handled || result == nil {
			t.Fatalf("%s: handled %v, result %v, err %v", c.key, handled, result, err)
		}
		if !strings.Contains(*result, c.want) || strings.Contains(*result, "there is no braille display") {
			t.Errorf("%s: result %q, want it to say %q", c.key, *result, c.want)
		}
		if got := preset.NVDASaid(b.announcer.said); !reflect.DeepEqual(got, []string{c.said}) {
			t.Errorf("%s: NVDA %q, want %q", c.key, got, c.said)
		}
	}
	// Speech output mode: nothing on the display, as it shows the speech.
	b.nvda.brailleConf.speechOutput = true
	if nvdaBrailleShows(b.announcer, false, false) || nvdaBrailleShows(b.announcer, false, true) {
		t.Error("speech output mode: the display still follows cursors")
	}
	b.nvda.brailleConf = brailleConfig{tether: tetherReview}
	if nvdaBrailleShows(b.announcer, false, false) || !nvdaBrailleShows(b.announcer, true, false) || !nvdaBrailleShows(b.announcer, false, true) {
		t.Error("tethered to review: focus shown, or review or a live region not")
	}
}
