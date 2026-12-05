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

// Which keys cancel NVDA's speech: any but a modifier alone or a volume key.
func TestCancelsSpeech(t *testing.T) {
	for k, want := range map[string]bool{
		"Tab": true, "a": true, "Enter": true, "NVDA+t": true, "Control+c": true, "Shift+Tab": true,
		"Shift": false, "Control": false, "NVDA": false, "AudioVolumeUp": false,
	} {
		if got := cancelsSpeech(preset.NVDADefaults(), parseKey(k), false); got != want {
			t.Errorf("cancelsSpeech(%q) = %v, want %v", k, got, want)
		}
	}
}

// With speechInterruptForCharacters off, a character key (Shift at most)
// and a toggle key don't cancel NVDA's speech, a command key still does;
// with speechInterruptForEnter off, Enter doesn't. In input help every key
// does.
func TestCancelsSpeechSettings(t *testing.T) {
	noChars := preset.NVDADefaults()
	noChars.SpeechInterruptForCharacters = false
	noEnter := preset.NVDADefaults()
	noEnter.SpeechInterruptForEnter = false
	for _, c := range []struct {
		s    preset.NVDASettings
		key  string
		want bool
	}{
		{noChars, "a", false}, {noChars, "Shift+a", false}, {noChars, "Space", false}, {noChars, ",", false},
		{noChars, "CapsLock", false}, {noChars, "NumLock", false}, {noChars, "Shift+CapsLock", false}, {noChars, "Control+NumLock", false},
		{noChars, "Alt+ScrollLock", false}, {preset.NVDADefaults(), "Shift+CapsLock", true},
		{noChars, "Tab", true}, {noChars, "Enter", true}, {noChars, "Control+c", true}, {noChars, "NVDA+t", true}, {noChars, "ArrowDown", true},
		{noEnter, "Enter", false}, {noEnter, "Shift+Enter", false}, {noEnter, "NumpadEnter", false},
		{noEnter, "a", true}, {noEnter, "Tab", true},
	} {
		if got := cancelsSpeech(c.s, parseKey(c.key), false); got != c.want {
			t.Errorf("cancelsSpeech(characters %v, Enter %v, %q) = %v, want %v",
				c.s.SpeechInterruptForCharacters, c.s.SpeechInterruptForEnter, c.key, got, c.want)
		}
	}
	if !cancelsSpeech(noChars, parseKey("a"), true) {
		t.Error("a key in input help doesn't cancel speech")
	}
}
