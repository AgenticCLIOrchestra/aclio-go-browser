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
			Symbols:               []byte("symbols:\n&\tUND\tsome\n"),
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

// NVDA speaks in its locale: its wording, symbols and spelling; VoiceOver
// and the page's own text don't change.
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
	expect("a live region's symbols", []string{"Q UND A"}, js(`document.getElementById('s').textContent = 'Q&A'`))
	expect("a message", []string{"SPEECH MODE ON DEMAND"}, press("NVDA+s"))
	browseStep(t, b, press("NVDA+s"), press("NVDA+s"), press("NVDA+s")) // back to talk
	// Spelled with the locale's descriptions, English's where it has none.
	if err := b.active.Focus("#e"); err != nil {
		t.Fatal(err)
	}
	browseStep(t, b)
	// The line, spelled, then with character descriptions: the locale's
	// first in a longer text, English's for a character it doesn't describe.
	// Languages off: followed, the page's text (en-US, the browser's
	// language, as it has no lang) would be spelled in English's.
	set := preset.NVDADefaults()
	set.AutoLanguageSwitching = false
	SetNVDASettings(b, &set)
	expect("spelled", []string{"ab", "a", "b", "AACHEN", "bravo"}, press("NVDA+ArrowUp"), press("NVDA+ArrowUp"), press("NVDA+ArrowUp"))
	// VoiceOver isn't NVDA.
	if _, vo, _ := browseStep(t, b, press("Tab")); !reflect.DeepEqual(vo, []string{"Go", "button", onPage("button"), buttonHint, exitHint}) {
		t.Errorf("VoiceOver %q, want Go, button and its hint", vo)
	}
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
}
