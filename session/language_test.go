package session

import (
	"slices"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/nvdalocale"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// germanLocale is a made-up German locale in NVDA's formats: its symbols
// and character descriptions upper-cased, over English's.
func germanLocale(t *testing.T) *nvdalocale.Locale {
	t.Helper()
	l, err := nvdalocale.Load(
		nvdalocale.Files{Code: "de",
			Symbols:               []byte("symbols:\n&\tUND\tsome\n"),
			CharacterDescriptions: []byte("a\tANTON\n"),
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

// NVDA's default language (speech.getCurrentLanguage): the voice's with
// trustVoiceLanguage on, OneCore's default voice the first in NVDA's
// language, else English (United States)'s; eSpeak NG's NVDA's language;
// NVDA's own with the setting off, or for No speech's voice.
func TestSpeechLanguageOf(t *testing.T) {
	de := germanLocale(t)
	for _, c := range []struct {
		name   string
		locale *nvdalocale.Locale
		synth  synthDriver
		voices []string
		trust  bool
		want   string
	}{
		{"English NVDA, OneCore", nil, synthOneCore, nil, true, "en_US"},
		{"English NVDA, OneCore with a British voice", nil, synthOneCore, []string{"en-GB"}, true, "en_US"},
		{"English NVDA, trust off", nil, synthOneCore, nil, false, "en"},
		{"English NVDA, eSpeak NG", nil, synthESpeak, nil, true, "en"},
		{"German NVDA, English voices", de, synthOneCore, nil, true, "en_US"},
		{"German NVDA, a German voice", de, synthOneCore, []string{"fr-FR", "de-DE"}, true, "de_DE"},
		{"German NVDA, a German voice, trust off", de, synthOneCore, []string{"de-DE"}, false, "de"},
		{"German NVDA, trust off", de, synthOneCore, nil, false, "de"},
		{"German NVDA, eSpeak NG", de, synthESpeak, nil, true, "de"},
		{"German NVDA, No speech", de, synthSilence, nil, true, "de"},
	} {
		set := preset.NVDADefaults()
		set.OneCoreVoiceLanguages = c.voices
		set.TrustVoiceLanguage = c.trust
		st := &nvdaState{settings: set, locale: c.locale, synth: c.synth}
		if got := speechLanguageOf(st); got != c.want {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
	if got := speechLanguageOf(nil); got != "en_US" {
		t.Errorf("no NVDA: %q, want en_US", got)
	}
}

// NVDA's own text is processed in its default language: under a German
// NVDA with English voices, English's symbols and descriptions (nil), its
// wording German's; German text in German's, NVDA having its files; with a
// German voice, or trustVoiceLanguage off, German's.
func TestSpeechLocale(t *testing.T) {
	de := germanLocale(t)
	set := preset.NVDADefaults()
	a := &announcer{nvda: &nvdaState{settings: set, locale: de}}
	if loc := speechLocale(a); loc != nil {
		t.Errorf("English voices: %q, want English's (nil)", nvdalocale.Code(loc))
	}
	if loc := localeFor(a, "de"); loc != de {
		t.Errorf("German text: %q, want NVDA's German", nvdalocale.Code(loc))
	}
	if got := textLanguage(a, "de_DE"); got != "de" {
		t.Errorf("textLanguage(de_DE): %q, want de", got)
	}
	if got := textLanguage(a, "en_GB"); got != "" {
		t.Errorf("textLanguage(en_GB): %q, want the default", got)
	}
	if got, want := spellItemsIn(localeOf(a), speechLocale(a), settingsOf(a), capPitch(a), "a&", true), []string{"Alfa", "and"}; !slices.Equal(got, want) {
		t.Errorf("spelled: %q, want %q", got, want)
	}
	if got, want := typedEchoIn(localeOf(a), speechLocale(a), settingsOf(a), capPitch(a), '&', false), []string{"and"}; !slices.Equal(got, want) {
		t.Errorf("typed: %q, want %q", got, want)
	}
	if loc, ok := preset.NVDASpeechLocaleOf(settingsOf(a)); !ok || loc != nil {
		t.Errorf("settings' speech locale: %v %v, want English's (nil)", loc, ok)
	}
	a.nvda.settings.OneCoreVoiceLanguages = []string{"de-DE"}
	if loc := speechLocale(a); loc != de {
		t.Errorf("a German voice: %q, want German's", nvdalocale.Code(loc))
	}
	if got := textLanguage(a, "de"); got != "" {
		t.Errorf("a German voice, textLanguage(de): %q, want the default", got)
	}
	if got := textLanguage(a, "en_US"); got != "en" {
		t.Errorf("a German voice, textLanguage(en_US): %q, want en", got)
	}
	if _, ok := preset.NVDASpeechLocaleOf(settingsOf(a)); ok {
		t.Error("a German voice: the settings carry a speech locale, want none (NVDA's own)")
	}
	a.nvda.settings.OneCoreVoiceLanguages = nil
	a.nvda.settings.TrustVoiceLanguage = false
	if loc := speechLocale(a); loc != de {
		t.Errorf("trust off: %q, want German's", nvdalocale.Code(loc))
	}
	if got, want := spellItemsIn(localeOf(a), speechLocale(a), settingsOf(a), capPitch(a), "a&", true), []string{"ANTON", "UND"}; !slices.Equal(got, want) {
		t.Errorf("trust off, spelled: %q, want %q", got, want)
	}
}
