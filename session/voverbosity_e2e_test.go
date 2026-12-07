package session

import (
	"reflect"
	"strings"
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

	// Text Attributes: Do Nothing (the default) says nothing of a change;
	// Play Tone plays a tone before text whose bold, italic, underline or
	// size differs from the text read before; Speak Attributes says what
	// changed. NVDA hears none of it.
	b = openAnnouncing(t, pageServer(t, `<!doctype html><title>Styles</title>
<p>Plain start</p><p><b>Bold middle</b></p><p>Plain end</p><p><i>Slanted</i></p>
<div contenteditable="true" id="ed">ab<b>cd</b></div>`), "/")
	vo := func(label string, wantVO []string, key string) {
		t.Helper()
		nvda, vo, _ := browseStep(t, b, press(key))
		if len(vo)+len(wantVO) > 0 && !reflect.DeepEqual(vo, wantVO) {
			t.Errorf("%s: VoiceOver %q, want %q", label, vo, wantVO)
		}
		if len(nvda) > 0 && strings.HasPrefix(key, "VO+") {
			t.Errorf("%s: NVDA heard it, saying %q", label, nvda)
		}
	}
	vo("do nothing", []string{"Plain start"}, "VO+ArrowRight")
	vo("do nothing", []string{"Bold middle"}, "VO+ArrowRight")
	vo("open", []string{"Punctuation", "Some"}, "VO+V")
	vo("next", []string{"Typing Echo", "Characters and Words"}, "ArrowRight")
	vo("next", []string{"Text Attributes", "Do Nothing"}, "ArrowRight")
	vo("tone", []string{"Play Tone"}, "ArrowDown")
	vo("select", []string{"Play Tone"}, "Space")
	vo("close", nil, "Escape")
	vo("tone", []string{voAttributeTone, "Plain end"}, "VO+ArrowRight")
	vo("tone, same", []string{"Plain end"}, "VO+L")
	vo("open", []string{"Text Attributes", "Play Tone"}, "VO+V")
	vo("speak", []string{"Speak Attributes"}, "ArrowDown")
	vo("select", []string{"Speak Attributes"}, "Space")
	vo("close", nil, "Escape")
	vo("speak", []string{"italic", "Slanted"}, "VO+ArrowRight")
	vo("speak, VO+L", []string{"Slanted"}, "VO+L")
	vo("speak, top", []string{"not italic", "Plain start"}, "VO+Shift+Home")
	_, got, _ := browseStep(t, b, press("VO+A"))
	if want := []string{"Plain start", "bold", "Bold middle", "not bold", "Plain end", "italic", "Slanted"}; len(got) < len(want) || !reflect.DeepEqual(got[:len(want)], want) {
		t.Errorf("speak, VO+A: VoiceOver %q, want it to start %q", got, want)
	}
	// The caret's echo in a rich text editor: plain text after VO+A ended
	// on the editor's plain text, then bold text.
	if _, err := b.active.Evaluate(`() => { const e = document.getElementById('ed'); e.focus(); const r = document.createRange(); r.setStart(e.firstChild, 1); r.collapse(true); const s = getSelection(); s.removeAllRanges(); s.addRange(r); }`); err != nil {
		t.Fatal(err)
	}
	browseStep(t, b)
	vo("caret, plain", []string{"b"}, "ArrowRight")
	vo("caret, bold", []string{"bold", "c"}, "ArrowRight")
}
