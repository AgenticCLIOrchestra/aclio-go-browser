package session

import (
	"reflect"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
)

// VO+V opens VoiceOver's Verbosity rotor: ArrowRight / ArrowLeft say a list
// and its setting, ArrowUp / ArrowDown each setting, Space selects one, for
// the session, and Escape or Fn+Tab closes. Every key goes to the rotor while
// it is open, reaching neither the page nor NVDA. Typing echo Words then
// echoes only "hi" for "hi "; Speak Cap says "cap H"; Deleting Text Do Nothing
// says nothing for Backspace. NVDA's echo is unchanged throughout.
func TestE2EVoiceOverVerbosityRotor(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, editingServer(t), "/edit")
	value := func() string {
		t.Helper()
		v, err := b.active.InputValue("#t")
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	// rotor presses key with the rotor open (or opening it): VoiceOver says
	// wantVO, NVDA nothing, and the field doesn't change.
	rotor := func(key string, wantVO ...string) {
		t.Helper()
		was := value()
		nvda, vo, _ := browseStep(t, b, press(key))
		if len(vo)+len(wantVO) > 0 && !reflect.DeepEqual(vo, wantVO) {
			t.Errorf("%s: VoiceOver %q, want %q", key, vo, wantVO)
		}
		if len(nvda) > 0 {
			t.Errorf("%s: NVDA heard it, saying %q", key, nvda)
		}
		if now := value(); now != was {
			t.Errorf("%s reached the page: the field went from %q to %q", key, was, now)
		}
	}
	expect := func(label string, wantVO, wantNVDA []string, as ...action.Action) {
		t.Helper()
		nvda, vo, _ := browseStep(t, b, as...)
		if len(vo)+len(wantVO) > 0 && !reflect.DeepEqual(vo, wantVO) {
			t.Errorf("%s: VoiceOver %q, want %q", label, vo, wantVO)
		}
		if wantNVDA != nil && !reflect.DeepEqual(nvda, wantNVDA) {
			t.Errorf("%s: NVDA %q, want %q", label, nvda, wantNVDA)
		}
	}
	if err := b.active.Focus("#t"); err != nil {
		t.Fatal(err)
	}
	browseStep(t, b)

	rotor("VO+V", "Punctuation", "Some")
	rotor("h") // no command there
	rotor("ArrowRight", "Typing Echo", "Characters and Words")
	rotor("ArrowDown", "Words")
	rotor("Space", "Words")
	rotor("Escape")
	expect("words", []string{"hi"}, []string{"h", "i", "space"}, typeText("#t", "hi "))

	// It opens again on the list used last.
	rotor("VO+V", "Typing Echo", "Words")
	rotor("ArrowDown", "Characters")
	rotor("Enter", "Characters")
	rotor("ArrowRight", "Text Attributes", "Do Nothing")
	rotor("ArrowRight", "Capitals", "Change Pitch")
	rotor("ArrowDown", "Play Tone")
	rotor("ArrowDown", "Speak Cap")
	rotor("Space", "Speak Cap")
	rotor("ArrowRight", "Deleting Text", "Change Pitch")
	rotor("ArrowDown", "Play Tone")
	rotor("ArrowDown", "Speak")
	rotor("ArrowDown", "Do Nothing")
	rotor("ArrowDown") // the last setting: nothing said
	rotor("Space", "Do Nothing")
	rotor("Fn+Tab")
	expect("characters, speak cap", []string{"cap H", "space"}, nil, typeText("#t", "H "))
	expect("deleting do nothing", nil, []string{"space"}, press("Backspace"))
	if got := value(); got != "hi H" {
		t.Errorf("the field has %q, want %q", got, "hi H")
	}

	// The settings stay for the session.
	rotor("VO+V", "Deleting Text", "Do Nothing")
	rotor("ArrowLeft", "Capitals", "Speak Cap")
	rotor("Escape")
}
