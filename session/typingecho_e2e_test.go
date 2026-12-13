package session

import (
	"reflect"
	"strings"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
)

// NVDA's typing echo settings: NVDA+2 cycles typed characters (Off, Only in
// edit controls, Always), NVDA+3 typed words (spoken as a non-word character
// ends them, never in a password field), NVDA+4 command keys (a command
// key's name before it does anything).
func TestE2ETypingEchoSettings(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, editingServer(t), "/edit")
	// The letters typed here ("ab") aren't English words: Chrome's spell
	// checker (spellcheck.go) would mark them, and NVDA play its error sound.
	SetBrowserSpellcheck(b, false)
	expect := func(label string, want []string, as ...action.Action) {
		t.Helper()
		if nvda, _, _ := browseStep(t, b, as...); !reflect.DeepEqual(nvda, want) {
			t.Errorf("%s: NVDA %q, want %q", label, nvda, want)
		}
	}
	if err := b.active.Focus("#t"); err != nil {
		t.Fatal(err)
	}
	browseStep(t, b)

	expect("NVDA+3", []string{"Speak typed words Only in edit controls"}, press("NVDA+3"))
	expect("words", []string{"h", "i", "hi", "space", "y", "o", "u"}, typeText("#t", "hi you"))
	expect("Enter ends the word", []string{"you"}, press("Enter"))
	expect("NVDA+2", []string{"Speak typed characters Always"}, press("NVDA+2"))
	expect("NVDA+2", []string{"Speak typed characters Off"}, press("NVDA+2"))
	expect("words only", []string{"ab"}, typeText("#t", "ab "))
	expect("NVDA+2", []string{"Speak typed characters Only in edit controls"}, press("NVDA+2"))
	// A password field's words aren't spoken; its characters are stars.
	expect("password", []string{"PIN", "edit", "protected", "blank", "star", "star", "star"}, typeText("#pw", "12 "))
	expect("NVDA+3", []string{"Speak typed words Always"}, press("NVDA+3"))
	expect("NVDA+3", []string{"Speak typed words Off"}, press("NVDA+3"))

	// Typed characters on a button: only with Always.
	if err := b.active.Focus("#open"); err != nil {
		t.Fatal(err)
	}
	browseStep(t, b)
	expect("x on a button", []string{}, press("x"))
	browseStep(t, b, press("NVDA+2")) // Always
	expect("x on a button, Always", []string{"x"}, press("x"))
	browseStep(t, b, press("NVDA+2"), press("NVDA+2")) // back to Only in edit controls

	// Speak command keys: a command key's name first, a character not.
	expect("NVDA+4", []string{"speak command keys on"}, press("NVDA+4"))
	expect("NVDA+t", []string{"NVDA plus t", "Edit - Google Chrome"}, press("NVDA+t"))
	if err := b.active.Focus("#t"); err != nil {
		t.Fatal(err)
	}
	browseStep(t, b)
	expect("typed", []string{"z"}, typeText("#t", "z"))
	expect("Home", []string{"home", "h"}, press("Home")) // the field starts "hi you…"
	// An NVDA+ key NVDA has no command for reaches the page without the NVDA
	// key: NVDA+H types "h", echoed as typed, after the key's name.
	expect("NVDA+h", []string{"NVDA plus h", "h"}, press("NVDA+h"))
	expect("NVDA+4 off", []string{"NVDA plus 4", "speak command keys off"}, press("NVDA+4"))
	expect("Home again", []string{"h"}, press("Home"))
	expect("NVDA+h, command keys off", []string{"h"}, press("NVDA+h"))
	if v, err := b.active.Locator("#t").InputValue(); err != nil || !strings.HasPrefix(v, "hhhi you") {
		t.Errorf("NVDA+h twice at the start: the field is %q (%v), want it to start \"hhhi you\"", v, err)
	}
}
