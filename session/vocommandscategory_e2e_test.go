package session

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// sidePage is voicePage, the page's keys kept as key:code:location:altKey
// (takePageKeys).
const sidePage = voicePage + `
	document.addEventListener('keydown', (e) => window.keys.splice(window.keys.length - 1, 1, e.key + ':' + e.code + ':' + e.location + ':' + e.altKey), true);`

// Commands > "Which option key": with Option-key commands on, right Option+J
// runs the assigned command, the left Option+J (Option+J, LeftOption+J)
// reaches the page as a typed key, and NVDA hears it as it does with the
// commands off. The right key reaches the page as code AltRight, location 2.
func TestE2EVoiceOverOptionKeySide(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/blank")
	do(t, b, js(sidePage))
	SetVoiceOverCommands(b, []preset.VoiceOverCommandAssignment{
		{Command: "Find the next heading", Input: preset.VoiceOverInputOptionKey, Key: "Option+J"},
	})
	TakeAnnouncements(b)

	// Off: each side reaches the page, the right one as AltRight; what
	// NVDA hears is kept to compare.
	offNVDA := map[string][]string{}
	for key, want := range map[string]string{
		"Option+J":      "Alt:AltLeft:1:true",
		"LeftOption+J":  "Alt:AltLeft:1:true",
		"RightOption+J": "Alt:AltRight:2:true",
		"AltRight+J":    "Alt:AltRight:2:true",
	} {
		nvda, vo, _ := browseStep(t, b, press(key))
		offNVDA[key] = nvda
		got := takePageKeys(t, b)
		if len(vo) != 0 || len(got) != 2 || got[0] != want || !strings.HasSuffix(got[1], ":KeyJ:0:true") {
			t.Errorf("%s with Option-key commands off: VoiceOver %q, the page got %q, want %q then j with Alt", key, vo, got, want)
		}
	}

	// A preset's Option Key on (session.SetVoiceOverOptionKeyCommands)
	// turns them on, as VO+Shift+K would, "Which option key" right.
	SetVoiceOverOptionKeyCommands(b, true)
	nvda, vo, res := browseStep(t, b, press("RightOption+J"))
	if !slices.Equal(vo, []string{"Top", "heading level 1", onPage("heading level 1")}) || len(res) != 1 || !strings.Contains(res[0], `Option-key command for "Find the next heading"`) {
		t.Errorf("RightOption+J: NVDA %q, VoiceOver %q, results %q", nvda, vo, res)
	}
	if got := takePageKeys(t, b); len(got) != 0 {
		t.Errorf("RightOption+J: the page got %q, want nothing", got)
	}
	for _, key := range []string{"Option+J", "LeftOption+J"} {
		nvda, vo, res := browseStep(t, b, press(key))
		if len(vo) != 0 || len(res) > 0 && strings.Contains(res[0], "User command set") {
			t.Errorf("%s (the left key) with the right one picked: VoiceOver %q, results %q", key, vo, res)
		}
		if !reflect.DeepEqual(nvda, offNVDA[key]) {
			t.Errorf("%s: NVDA %q, want %q as with the commands off", key, nvda, offNVDA[key])
		}
		if got := takePageKeys(t, b); len(got) != 2 || got[0] != "Alt:AltLeft:1:true" {
			t.Errorf("%s: the page got %q, want the left Alt and j", key, got)
		}
	}
	// VO+Shift+K still turns them off.
	voSteps(t, b, []voKeyStep{{"VO+Shift+K", []string{"Option key commands off"}}})
	if _, vo, _ := browseStep(t, b, press("RightOption+J")); len(vo) != 0 || len(takePageKeys(t, b)) != 2 {
		t.Errorf("RightOption+J off again: VoiceOver %q, or the page didn't get it", vo)
	}

	// "left": the left key runs it, the right one types.
	SetVoiceOverWhichOptionKey(b, preset.VoiceOverOptionKeyLeft)
	SetVoiceOverOptionKeyCommands(b, true)
	if _, vo, _ := browseStep(t, b, press("Option+J")); !slices.Equal(vo, []string{"Mid", "heading level 2", onPage("heading level 2")}) {
		t.Errorf("Option+J under left: VoiceOver %q", vo)
	}
	if nvda, vo, _ := browseStep(t, b, press("RightOption+J")); len(vo) != 0 || !reflect.DeepEqual(nvda, offNVDA["RightOption+J"]) || len(takePageKeys(t, b)) != 2 {
		t.Errorf("RightOption+J under left: VoiceOver %q, NVDA %q (want %q), or the page didn't get it", vo, nvda, offNVDA["RightOption+J"])
	}

	// "either": both run it.
	SetVoiceOverWhichOptionKey(b, preset.VoiceOverOptionKeyEither)
	for _, key := range []string{"RightOption+J", "LeftOption+J"} {
		if _, vo, _ := browseStep(t, b, press(key)); len(vo) == 0 {
			t.Errorf("%s under either: VoiceOver said nothing", key)
		}
	}
	if got := takePageKeys(t, b); len(got) != 0 {
		t.Errorf("under either: the page got %q, want nothing", got)
	}
}

// Commands > "Also control VoiceOver with" NumPad and Trackpad: a preset's
// switch alone starts the session with the Commander on, and its toggle
// still turns it off.
func TestE2EVoiceOverCommandersFromPreset(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/blank")
	do(t, b, js(trackpadPage))
	TakeAnnouncements(b)
	SetVoiceOverNumPadCommander(b, true)
	SetVoiceOverTrackpadCommander(b, true)

	nvda, vo, res := browseStep(t, b, press("Numpad6"))
	if !slices.Equal(vo, []string{"Top", "heading level 1", onPage("heading level 1")}) || len(nvda) != 0 || len(res) == 0 || !strings.HasPrefix(res[len(res)-1], "NumPad Commander, Numpad6 (") {
		t.Errorf("Numpad6 with NumPad on: VoiceOver %q, NVDA %q, results %q", vo, nvda, res)
	}
	if got := takePageKeys(t, b); len(got) != 0 {
		t.Errorf("Numpad6: the page got %q", got)
	}
	// flickRight is VO+ArrowRight, with no rotate to turn it on first.
	nvda, vo, res = browseStep(t, b, voGesture(action.VOGestureFlickRight))
	if len(vo) == 0 || len(nvda) != 0 || len(res) != 1 || !strings.HasPrefix(res[0], "Trackpad Commander, flickRight") {
		t.Errorf("flickRight with Trackpad on: VoiceOver %q, NVDA %q, results %q", vo, nvda, res)
	}
	voSteps(t, b, []voKeyStep{{"VO+Clear", []string{"NumPad Commander off"}}})
	if _, vo, _ := browseStep(t, b, voGesture(action.VOGestureVORotateCounterclockwise)); !slices.Equal(vo, []string{"Trackpad Commander off"}) {
		t.Errorf("VO + two-finger rotate counterclockwise: VoiceOver %q", vo)
	}
	if nvda, vo, _ := browseStep(t, b, press("Numpad8")); len(vo) != 0 || len(nvda) == 0 {
		t.Errorf("Numpad8 with NumPad Commander off: VoiceOver %q, NVDA %q; want NVDA's review key", vo, nvda)
	}
}
