package session

import (
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// NVDA speaks symbols at its symbol level, which NVDA+P cycles; VoiceOver
// says them at its own punctuation level (Some), whatever NVDA's is.
func TestE2ESymbolLevel(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/blank")
	do(t, b, js(`document.body.innerHTML = '<div role="status" id="s"></div>'`))
	TakeAnnouncements(b)
	n := 0
	update := func() (vo, nvda []string) {
		t.Helper()
		n++
		text := "Q&A (" + string(rune('0'+n)) + ") #1"
		do(t, b, js(`document.getElementById('s').textContent = '`+text+`'`))
		return heardBoth(t, b, "", 700*time.Millisecond)
	}
	expect := func(label string, gotVO, gotNVDA, wantVO, wantNVDA []string) {
		t.Helper()
		if !reflect.DeepEqual(gotVO, wantVO) || !reflect.DeepEqual(gotNVDA, wantNVDA) {
			t.Errorf("%s: VoiceOver %q, NVDA %q; want VoiceOver %q, NVDA %q", label, gotVO, gotNVDA, wantVO, wantNVDA)
		}
	}
	vo, nvda := update()
	expect("some, the default", vo, nvda, []string{"Q ampersand A (1) number sign 1"}, []string{"Q and A (1) number 1"})
	for _, c := range []struct{ level, nvda string }{
		{"most", "Q and A left paren(2 right paren) number 1"},
		{"all", "Q and A left paren(3 right paren) number 1"},
		{"none", "Q A (4) 1"},
		{"some", "Q and A (5) number 1"},
	} {
		do(t, b, press("NVDA+p"))
		if _, said := heardBoth(t, b, "", 300*time.Millisecond); !reflect.DeepEqual(said, []string{"Symbol level " + c.level}) {
			t.Errorf("NVDA+P: NVDA %q, want Symbol level %s", said, c.level)
		}
		vo, nvda := update()
		expect(c.level, vo, nvda, []string{"Q ampersand A (" + string(rune('0'+n)) + ") number sign 1"}, []string{c.nvda})
	}
	// Runs of one symbol (symbolRepeatAnnounceThreshold, 4): a shorter one
	// is each symbol on its own, the lone dots no "..." symbol; VoiceOver's
	// text is its own.
	do(t, b, js(`document.getElementById('s').textContent = 'Loading... ****'`))
	vo, nvda = heardBoth(t, b, "", 700*time.Millisecond)
	expect("runs at some", vo, nvda, []string{"Loading... asterisk asterisk asterisk asterisk"}, []string{"Loading dot dot dot 4 star"})

	// NVDA's user speech dictionaries come before the symbols, in all its
	// speech: browse mode, say all, review, focus mode and typing echo. The
	// temporary one always applies, the voice's (the ring's voice, David)
	// and the default one while used. VoiceOver's speech is its own.
	do(t, b, js(`document.body.innerHTML = '<p>Hello lol world &amp; more</p><input aria-label="Note">'`))
	TakeAnnouncements(b)
	s := preset.NVDADefaults()
	s.SpeakTypedWords = preset.NVDAEchoAlways
	s.TemporaryDictionary = []preset.NVDASpeechDictEntry{{Pattern: "world", Replacement: "planet", Type: preset.NVDADictWord}}
	s.VoiceDictionaries = map[string][]preset.NVDASpeechDictEntry{
		preset.NVDAOneCoreVoices[0]: {{Pattern: "lol", Replacement: "laughing out loud", Type: preset.NVDADictWord}},
	}
	s.DefaultDictionary = []preset.NVDASpeechDictEntry{
		{Pattern: "hello", Replacement: "greetings"},
		{Pattern: `\bnote\b`, Replacement: "memo", Type: preset.NVDADictRegexp},
	}
	SetNVDASettings(b, &s)
	line := "greetings laughing out loud planet and more"
	has := func(label string, said []string, want string) {
		t.Helper()
		if !slices.Contains(said, want) {
			t.Errorf("%s: NVDA %q, want %q in it", label, said, want)
		}
	}
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse))
	nvda, vo, _ = browseStep(t, b, press("Control+Home"))
	has("browse mode", nvda, line)
	if slices.Contains(vo, line) {
		t.Errorf("VoiceOver %q took NVDA's dictionaries", vo)
	}
	nvda, _, _ = browseStep(t, b, press("NVDA+ArrowDown"))
	has("say all", nvda, line)
	browseStep(t, b, press("Control+Home"))
	nvda, _, _ = browseStep(t, b, press("Numpad8"))
	has("review", nvda, line)
	nvda, _, _ = browseStep(t, b, press("Tab"))
	has("focus mode", nvda, "memo") // pattern matched without case: "Note"
	nvda, _, _ = browseStep(t, b, typeText("input", "lol "))
	has("typing echo", nvda, "laughing out loud")
	// The default and the voice's off: the temporary one alone.
	s.UseDefaultDictionary, s.UseVoiceDictionary = false, false
	SetNVDASettings(b, &s)
	browseStep(t, b, press("Escape"), nvdaMode(action.NVDAModeBrowse))
	nvda, _, _ = browseStep(t, b, press("Control+Home"))
	has("dictionaries off", nvda, "Hello lol planet and more")
}
