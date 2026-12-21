package session

import (
	"reflect"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/nvdalocale"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// testLocale is a made-up locale in NVDA's formats: a few of NVDA's
// messages, symbols and character descriptions, upper-cased.
func testLocale(t *testing.T) *nvdalocale.Locale {
	t.Helper()
	l, err := nvdalocale.Load(
		nvdalocale.Files{Code: "xx",
			Messages: []byte(`msgid ""
msgstr ""
"Plural-Forms: nplurals=2; plural=(n != 1);\n"

msgid "edit"
msgstr "EDIT"

msgid "required"
msgstr "REQUIRED"

msgid "button"
msgstr "BUTTON"

msgid "blank"
msgstr "BLANK"

msgid "Speech mode {mode}"
msgstr "SPEECH MODE {mode}"

msgctxt "speechModes"
msgid "on-demand"
msgstr "ON DEMAND"
`),
			Symbols:               []byte("symbols:\n\\t\tTAB\tchar\n&\tUND\tsome\n"),
			CharacterDescriptions: []byte("a\tAACHEN\tANTON\n"),
		},
		nvdalocale.Files{Code: "en",
			Symbols:               []byte("symbols:\n \tspace\tchar\n&\tand\tsome\n"),
			CharacterDescriptions: []byte("a\talfa\nb\tbravo\n"),
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	return l
}

// NVDA speaks in its locale: its wording. Its own text is processed in its
// default language (speech.getCurrentLanguage): with trustVoiceLanguage on
// (the default), the voice's, OneCore's English (United States) with no
// voice in the locale's language, so a live region's symbols and spelling
// are English's; off, the locale's. VoiceOver and the page's own text don't
// change.
func TestE2ENVDALocale(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, pageServer(t, `<!doctype html><title>Locale</title>
<label for="e">Email</label><input id="e" required value="ab"><button>Go</button><div role="status" id="s"></div>`), "/")
	SetNVDALocale(b, testLocale(t))
	if NVDALocale(b) == nil {
		t.Fatal("NVDALocale is nil after SetNVDALocale")
	}
	expect := func(label string, want []string, as ...action.Action) {
		t.Helper()
		if nvda, _, _ := browseStep(t, b, as...); !reflect.DeepEqual(nvda, want) {
			t.Errorf("%s: NVDA %q, want %q", label, nvda, want)
		}
	}
	expect("a field", []string{"Email", "EDIT", "REQUIRED", "selected ab"}, press("Tab"))
	expect("a button", []string{"Go", "BUTTON"}, press("Tab"))
	expect("a live region's symbols, the voice's", []string{"Q and A"}, js(`document.getElementById('s').textContent = 'Q&A'`))
	expect("a message", []string{"SPEECH MODE ON DEMAND"}, press("NVDA+s"))
	browseStep(t, b, press("NVDA+s"), press("NVDA+s"), press("NVDA+s")) // back to talk
	if err := b.active.Focus("#e"); err != nil {
		t.Fatal(err)
	}
	browseStep(t, b)
	// The line, spelled, then with character descriptions: the voice's
	// language's, English's. Languages off: followed, the page's text
	// (en-US, the browser's language, as it has no lang) would be spelled
	// in English's anyway.
	set := preset.NVDADefaults()
	set.AutoLanguageSwitching = false
	SetNVDASettings(b, &set)
	expect("spelled, the voice's", []string{"ab", "a", "b", "Alfa", "Bravo"}, press("NVDA+ArrowUp"), press("NVDA+ArrowUp"), press("NVDA+ArrowUp"))
	// trustVoiceLanguage off: NVDA's language, the locale's symbols, and its
	// descriptions first in a longer text, English's for a character it
	// doesn't describe.
	set.TrustVoiceLanguage = false
	SetNVDASettings(b, &set)
	expect("a live region's symbols, the locale's", []string{"Q UND A"}, js(`document.getElementById('s').textContent = ''`), js(`document.getElementById('s').textContent = 'Q&A'`))
	expect("spelled, the locale's", []string{"ab", "a", "b", "AACHEN", "bravo"}, press("NVDA+ArrowUp"), press("NVDA+ArrowUp"), press("NVDA+ArrowUp"))
	// VoiceOver isn't NVDA.
	if _, vo, _ := browseStep(t, b, press("Tab")); !reflect.DeepEqual(vo, []string{"Go", "button", onPage("button"), buttonHint, exitHint}) {
		t.Errorf("VoiceOver %q, want Go, button and its hint", vo)
	}
}

// Under a German NVDA, German text is reported as the synthesizer's
// (languageIsSupported) whatever NVDA's language: "German (not supported)"
// (in NVDA's language, "Deutsch") with OneCore's English voices, which NVDA
// processes its own text with; nothing with a German OneCore voice, which
// is then NVDA's default language.
func TestE2EGermanNVDAVoice(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, pageServer(t, `<!doctype html><html lang="en"><title>Voice</title>
<p>Start</p>
<p lang="de">Fragen &amp; Antworten</p>
<div role="status" id="s"></div></html>`), "/")
	SetNVDALocale(b, germanLocale(t))
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse))
	read := func(label string, want ...[]string) {
		t.Helper()
		browseStep(t, b, press("Control+Home"))
		for _, w := range want {
			if nvda, _, _ := browseStep(t, b, press("ArrowDown")); !reflect.DeepEqual(nvda, w) {
				t.Errorf("%s: NVDA %q, want %q", label, nvda, w)
			}
		}
	}
	live := func(label, text string, want ...string) {
		t.Helper()
		if nvda, _, _ := browseStep(t, b, js(`document.getElementById('s').textContent = '`+text+`'`)); !reflect.DeepEqual(nvda, want) {
			t.Errorf("%s: NVDA %q, want %q", label, nvda, want)
		}
	}
	read("English voices", []string{"Deutsch (not supported)", "Fragen UND Antworten"})
	live("English voices, a live region", "Q&A", "Q and A")
	set := preset.NVDADefaults()
	set.OneCoreVoiceLanguages = []string{"de-DE"}
	SetNVDASettings(b, &set)
	read("a German voice", []string{"Fragen UND Antworten"})
	live("a German voice, a live region", "R&D", "R UND D")
}

// A lone character is spelled with all its descriptions, joined as NVDA
// joins them.
func TestSpellItemsLocale(t *testing.T) {
	loc := testLocale(t)
	if got, want := spellItems(loc, nil, "a", true), []string{"AACHEN、ANTON"}; !reflect.DeepEqual(got, want) {
		t.Errorf("a: %q, want %q", got, want)
	}
	if got, want := spellItems(loc, nil, "", false), []string{"BLANK"}; !reflect.DeepEqual(got, want) {
		t.Errorf("empty: %q, want %q", got, want)
	}
	if got, want := spellItems(loc, nil, "a&", false), []string{"a", "UND"}; !reflect.DeepEqual(got, want) {
		t.Errorf("a&: %q, want %q", got, want)
	}
	if got := preset.NVDASaid([]preset.Announcement{{Text: charName(loc, nil, []rune(" "), 0), NVDA: true}}); !reflect.DeepEqual(got, []string{"space"}) {
		t.Errorf("a space: %q, want English's name", got)
	}
	// Each character looked up as itself (processSpeechSymbol): a tab by
	// the locale's name for it, whitespace without a symbol as itself.
	for in, want := range map[string]string{"\t": "TAB", "\u2003": "\u2003"} {
		if got := charName(loc, nil, []rune(in), 0); got != want {
			t.Errorf("charName(%q) = %q, want %q", in, got, want)
		}
	}
}
