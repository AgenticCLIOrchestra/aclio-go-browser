package session

import (
	"slices"
	"strings"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// NVDA cuts itself off within a batch of actions: a key it gets cancels what
// it was saying, and focus moving on cancels the focus speech it left; a
// wait lets speech finish, and live region speech isn't cut by focus
// moving. Cut-off items stay, marked.
func TestE2ESpeechCutOff(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/form")
	// heard is NVDA's items from the batch, each with whether it was cut off.
	heard := func(as ...action.Action) map[string]bool {
		t.Helper()
		do(t, b, as...)
		out := map[string]bool{}
		for _, a := range TakeAnnouncements(b) {
			if a.NVDA {
				out[a.Text] = out[a.Text] || a.NVDACutOff
			}
			if !a.NVDA && a.NVDACutOff {
				t.Errorf("%q: VoiceOver's alone, marked cut off", a.Text)
			}
		}
		return out
	}
	expect := func(label string, got map[string]bool, cut, whole []string) {
		t.Helper()
		for _, s := range cut {
			if c, ok := got[s]; !ok || !c {
				t.Errorf("%s: %q heard %v, cut off %v; want cut off (all: %v)", label, s, ok, c, got)
			}
		}
		for _, s := range whole {
			if c, ok := got[s]; !ok || c {
				t.Errorf("%s: %q heard %v, cut off %v; want heard whole (all: %v)", label, s, ok, c, got)
			}
		}
	}
	reset := func() {
		t.Helper()
		do(t, b, js(`document.activeElement && document.activeElement.blur()`))
		TakeAnnouncements(b)
	}

	// from puts focus on the first field, its speech taken.
	from := func() {
		t.Helper()
		do(t, b, js(`document.getElementById('a').focus()`))
		TakeAnnouncements(b)
	}
	from()
	expect("Tab, Tab", heard(press("Tab"), press("Tab")), []string{"Second"}, []string{"Save"})
	from()
	expect("Tab, wait, Tab", heard(press("Tab"), action.Action{Type: action.TypeWait, Data: action.Wait{Milliseconds: 300}}, press("Tab")),
		nil, []string{"Second", "Save"})

	// Typing: each key cuts off the echo of the one before.
	from()
	expect("typing", heard(typeText("#a", "xy")), []string{"x"}, []string{"y"})

	// Focus moved twice by the page: the first element's speech is cut off.
	reset()
	expect("focus, focus", heard(js(`document.getElementById('a').focus(); document.getElementById('b').focus()`)),
		[]string{"First"}, []string{"Second"})

	// A live region: focus moving doesn't cut it off, a key does.
	do(t, b, js(`document.body.insertAdjacentHTML('beforeend', '<div role="status" id="st"></div>')`))
	reset()
	expect("live, then focus", heard(js(`document.getElementById('st').textContent = 'Saved'; setTimeout(() => document.getElementById('a').focus(), 0)`)),
		nil, []string{"Saved", "First"})
	expect("live, then a key", heard(js(`document.getElementById('st').textContent = 'Saved again'`), press("Tab")),
		[]string{"Saved again"}, []string{"Second"})

	// The agent's view: marked in NVDA's feed.
	from()
	do(t, b, press("Tab"), press("Tab"))
	got := preset.DescribeAnnouncement(preset.State{Announcement: TakeAnnouncements(b)})
	if lines := strings.Split(got, "\n"); !slices.Contains(lines, "- Second (cut off)") || !slices.Contains(lines, "- Save") {
		t.Errorf("described:\n%s", got)
	}
}

// Which keys cancel NVDA's speech: any but a modifier alone or a volume key;
// with speechInterruptForCharacters off not a character, Space or a lock
// key, with speechInterruptForEnter off not Enter, and in input help any.
func TestCancelsSpeech(t *testing.T) {
	d := preset.NVDADefaults()
	for k, want := range map[string]bool{
		"Tab": true, "a": true, "Enter": true, "NVDA+t": true, "Control+c": true, "Shift+Tab": true,
		"Shift": false, "Control": false, "NVDA": false, "AudioVolumeUp": false,
	} {
		if got := cancelsSpeech(parseKey(k), d, false); got != want {
			t.Errorf("cancelsSpeech(%q) = %v, want %v", k, got, want)
		}
	}
	noChars := d
	noChars.SpeechInterruptForCharacters = false
	for k, want := range map[string]bool{
		"a": false, "H": false, "Shift+h": false, "1": false, " ": false, "Space": false, ",": false, "CapsLock": false,
		"Tab": true, "Control+c": true, "NVDA+t": true, "ArrowDown": true, "Control+Space": true, "Enter": true, "Backspace": true,
	} {
		if got := cancelsSpeech(parseKey(k), noChars, false); got != want {
			t.Errorf("speechInterruptForCharacters off: cancelsSpeech(%q) = %v, want %v", k, got, want)
		}
		if !cancelsSpeech(parseKey(k), noChars, true) {
			t.Errorf("input help: cancelsSpeech(%q) = false", k)
		}
	}
	noEnter := d
	noEnter.SpeechInterruptForEnter = false
	for k, want := range map[string]bool{"Enter": false, "a": true, "Tab": true, "Control+Enter": false} {
		if got := cancelsSpeech(parseKey(k), noEnter, false); got != want {
			t.Errorf("speechInterruptForEnter off: cancelsSpeech(%q) = %v, want %v", k, got, want)
		}
	}
}
