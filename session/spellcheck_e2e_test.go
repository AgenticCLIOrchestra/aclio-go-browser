package session

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
)

// Chrome's own spell checker, emulated (spellcheck.go): in a plain
// <textarea> or <input>, typing a space after "teh" plays NVDA's error sound
// (alertForSpellingErrors), and reading the word back, by word, by line, in
// browse mode or with NVDA+F, says "spelling error". spellcheck="false" and
// the emulation turned off silence both. VoiceOver at its default "When
// encountering a misspelled word" (Do Nothing) says nothing of it.
func TestE2EBrowserSpellcheck(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, pageServer(t, `<!doctype html><title>Spell</title>
<p>Top</p>
<textarea id="t" aria-label="Notes"></textarea>
<input id="u" aria-label="User">
<div id="ed" contenteditable="true" aria-label="Rich"></div>
<div spellcheck="false"><textarea id="off" aria-label="Code"></textarea></div>
<textarea id="later" aria-label="Later"></textarea>
<textarea id="back" aria-label="Back"></textarea>`), "/")
	var vo []string
	step := func(as ...action.Action) []string {
		t.Helper()
		nvda, v, _ := browseStep(t, b, as...)
		vo = append(vo, v...)
		return nvda
	}
	focus := func(sel string) {
		t.Helper()
		if err := b.active.Focus(sel); err != nil {
			t.Fatal(err)
		}
		step()
	}

	focus("#t")
	if nvda := step(typeText("#t", "teh")); slices.Contains(nvda, textErrorSound) {
		t.Errorf("teh, still typed: NVDA %q, want no error sound", nvda)
	}
	if nvda, want := step(typeText("#t", " ")), []string{"space", textErrorSound}; !reflect.DeepEqual(nvda, want) {
		t.Errorf("space after teh: NVDA %q, want %q", nvda, want)
	}
	if nvda := step(typeText("#t", "the cat ")); slices.Contains(nvda, textErrorSound) {
		t.Errorf("words spelled right: NVDA %q, want no error sound", nvda)
	}
	for _, s := range []struct {
		key  string
		want []string
	}{
		{"Home", []string{"spelling error", "t"}},
		{"ArrowRight", []string{"e"}},
		{"ArrowRight", []string{"h"}},
		{"ArrowRight", []string{"out of spelling error", "space"}},
		// By line: what changed since speech last ended (out of the error).
		{"ArrowDown", []string{"spelling error", "teh", "the cat"}},
		{"Home", []string{"spelling error", "t"}},
	} {
		if nvda := step(press(s.key)); !reflect.DeepEqual(nvda, s.want) {
			t.Errorf("%s: NVDA %q, want %q", s.key, nvda, s.want)
		}
	}
	if nvda, want := step(press("NVDA+ArrowUp")), []string{"teh", "the cat"}; !reflect.DeepEqual(nvda, want) {
		t.Errorf("NVDA+ArrowUp: NVDA %q, want %q", nvda, want) // in the error, as speech last ended
	}
	step(press("Control+Home"))
	if nvda := step(press("NVDA+F")); !strings.Contains(strings.Join(nvda, " "), "spelling error") {
		t.Errorf("NVDA+F on teh: NVDA %q, want spelling error", nvda)
	}

	// A text <input> too, while focused.
	focus("#u")
	if nvda, want := step(typeText("#u", "teh ")), []string{"t", "e", "h", "space", textErrorSound}; !reflect.DeepEqual(nvda, want) {
		t.Errorf("input: NVDA %q, want %q", nvda, want)
	}

	// A rich text editor: its text nodes have Chrome's markers in the
	// buffer it is read from.
	focus("#ed")
	if nvda := step(typeText("#ed", "teh ")); !slices.Contains(nvda, textErrorSound) {
		t.Errorf("contenteditable: NVDA %q, want the error sound", nvda)
	}
	if nvda, want := step(press("Home")), []string{"spelling error", "t"}; !reflect.DeepEqual(nvda, want) {
		t.Errorf("contenteditable, Home: NVDA %q, want %q", nvda, want)
	}

	// The caret back at the end of the word being typed: a mere move does not
	// unmark it (only an edit there does).
	focus("#back")
	step(typeText("#back", "the teh"))
	if nvda, want := step(press("Control+ArrowLeft")), []string{"spelling error", "teh"}; !reflect.DeepEqual(nvda, want) {
		t.Errorf("word left onto the word being typed: NVDA %q, want %q", nvda, want)
	}
	step(press("End"))
	if nvda, want := step(press("NVDA+ArrowUp")), []string{"the", "spelling error", "teh"}; !reflect.DeepEqual(nvda, want) {
		t.Errorf("line, caret back at the word's end: NVDA %q, want %q", nvda, want)
	}

	// The textarea keeps its markers once focus has left: browse mode reads
	// them.
	step(nvdaMode(action.NVDAModeBrowse))
	step(press("Control+Home"))
	if nvda, want := step(press("ArrowDown")), []string{"Notes", "edit", "multi line", "spelling error", "teh", "the cat"}; !reflect.DeepEqual(nvda, want) {
		t.Errorf("browse mode, the textarea's line: NVDA %q, want %q", nvda, want)
	}
	step(nvdaMode(action.NVDAModeFocus))

	// spellcheck="false", inherited: neither.
	focus("#off")
	if nvda := step(typeText("#off", "teh ")); slices.Contains(nvda, textErrorSound) {
		t.Errorf(`spellcheck="false": NVDA %q, want no error sound`, nvda)
	}
	if nvda, want := step(press("Control+ArrowLeft")), []string{"teh"}; !reflect.DeepEqual(nvda, want) {
		t.Errorf(`spellcheck="false", by word: NVDA %q, want %q`, nvda, want)
	}

	// The emulation off: neither.
	SetBrowserSpellcheck(b, false)
	focus("#later")
	if nvda := step(typeText("#later", "teh ")); slices.Contains(nvda, textErrorSound) {
		t.Errorf("spell check off: NVDA %q, want no error sound", nvda)
	}
	if nvda, want := step(press("Control+ArrowLeft")), []string{"teh"}; !reflect.DeepEqual(nvda, want) {
		t.Errorf("spell check off, by word: NVDA %q, want %q", nvda, want)
	}
	if nvda := step(press("NVDA+F")); strings.Contains(strings.Join(nvda, " "), "spelling error") {
		t.Errorf("spell check off, NVDA+F: NVDA %q, want no spelling error", nvda)
	}
	notVoiceOvers(t, "browser spell check", vo, textErrorSound, "spelling error", "misspelled")
}
