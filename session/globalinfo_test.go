package session

import (
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/nvdalocale"
)

// NVDA's location messages: a text position in screen pixels, an object's
// edges as parts of the screen to one decimal.
func TestLocationMessages(t *testing.T) {
	r := screenRect{X: 192.6, Y: 108, W: 960, H: 54, ScreenW: 1920, ScreenH: 1080, OK: true}
	if got, want := positionedAt(nil, r), "Positioned at 192, 108"; got != want {
		t.Errorf("positionedAt = %q, want %q", got, want)
	}
	want := "Object edges positioned 10.0 percent from left edge of screen, 10.0 percent from top edge of screen, width is 50.0 percent of screen, height is 5.0 percent of screen"
	if got := objectEdges(nil, r); got != want {
		t.Errorf("objectEdges = %q", got)
	}
	// The second press of NVDA+Numpad Delete with nothing focused: the
	// document, a viewport filling the screen below a 120 pixel frame.
	doc := screenRect{X: 0, Y: 120, W: 1920, H: 960, ScreenW: 1920, ScreenH: 1080, OK: true}
	want = "Object edges positioned 0.0 percent from left edge of screen, 11.1 percent from top edge of screen, width is 100.0 percent of screen, height is 88.9 percent of screen"
	if got := objectEdges(nil, doc); got != want {
		t.Errorf("objectEdges(document) = %q", got)
	}
}

// NVDA+Shift+D's and NVDA+Alt+S's cycles from NVDA's defaults, and
// NVDA+Control+F1's message in Chrome and in NVDA's own window.
func TestAudioCyclesAndAppModuleInfo(t *testing.T) {
	st := &nvdaState{}
	for _, want := range []string{"Duck when outputting speech and sounds", "Always duck", "No ducking", "Duck when outputting speech and sounds"} {
		if got := cycleDucking(nil, st); got != want {
			t.Errorf("cycleDucking = %q, want %q", got, want)
		}
	}
	for _, want := range []string{"NVDA on the left and applications on the right", "NVDA on the left and applications in both channels", "Sound split disabled", "NVDA on the left and applications on the right"} {
		if got := cycleSoundSplit(nil, st); got != want {
			t.Errorf("cycleSoundSplit = %q, want %q", got, want)
		}
	}
	// A state not included goes to the first included one (Sound split disabled).
	st.audio.soundSplit = 5
	if got, want := cycleSoundSplit(nil, st), "Sound split disabled"; got != want {
		t.Errorf("cycleSoundSplit from 5 = %q, want %q", got, want)
	}
	if got, want := appModuleInfo(nil, false), " chrome.exe is currently running."; got != want {
		t.Errorf("appModuleInfo = %q, want %q", got, want)
	}
	if got, want := appModuleInfo(nil, true), " nvda module is loaded.  nvda.exe is currently running."; got != want {
		t.Errorf("appModuleInfo in NVDA's window = %q, want %q", got, want)
	}
}

// The sound split state's name in NVDA's language, from its pgettext
// context, and NVDA+Control+F1's from its format.
func TestAudioCyclesTranslated(t *testing.T) {
	loc, err := nvdalocale.Load(nvdalocale.Files{Code: "xx", Messages: []byte(`msgid ""
msgstr ""

msgctxt "SoundSplit"
msgid "Sound split disabled"
msgstr "SOUND SPLIT DISABLED"

msgid " %s is currently running."
msgstr " %s RUNNING."
`)}, nvdalocale.Files{Code: "en", Symbols: []byte("symbols:\n&\tand\tsome\n")})
	if err != nil {
		t.Fatal(err)
	}
	st := &nvdaState{audio: audioState{soundSplit: 3}}
	if got, want := cycleSoundSplit(loc, st), "SOUND SPLIT DISABLED"; got != want {
		t.Errorf("cycleSoundSplit = %q, want %q", got, want)
	}
	if got, want := appModuleInfo(loc, false), " chrome.exe RUNNING."; got != want {
		t.Errorf("appModuleInfo = %q, want %q", got, want)
	}
}
