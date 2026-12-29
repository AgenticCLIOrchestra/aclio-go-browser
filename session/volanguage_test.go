package session

import (
	"reflect"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// VoiceOver's Detect Languages: a voice change before the page's text in
// another language, and back before its own wording or English text, each
// once; none with it off. The markers are VoiceOver's alone.
func TestVoiceOverDetectLanguagesMarkers(t *testing.T) {
	a := &announcer{}
	sayVO(a, langItem("fr-FR"), "Bonjour", langItem(""), "heading level 1")
	sayVO(a, langItem("fr"), "Merci", langItem(""))                      // still French: no change
	sayVO(a, langItem("en-GB"), "Colour", langItem(""), "link")          // English is VoiceOver's own
	sayVO(a, langItem("de-CH"), "Gruezi", langItem(""), voSoundBoundary) // a sound changes nothing
	sayVOOwn(a, "caps lock on")                                          // VoiceOver's own wording
	want := []string{"(voice: French)", "Bonjour", "(voice: English)", "heading level 1",
		"(voice: French)", "Merci", "(voice: English)", "Colour", "link",
		"(voice: German)", "Gruezi", voSoundBoundary, "(voice: English)", "caps lock on"}
	if got := preset.VoiceOverSaid(a.said); !reflect.DeepEqual(got, want) {
		t.Errorf("VoiceOver %q, want %q", got, want)
	}
	if got := preset.NVDASaid(a.said); len(got) != 0 {
		t.Errorf("NVDA %q, want nothing", got)
	}

	// An English VoiceOver names the voices of Korean, Russian, Swedish,
	// Polish and Chinese text by the language's English name, Chinese
	// whether Simplified or Traditional (their root "zh").
	en := &announcer{}
	sayVO(en, langItem("ko-KR"), "안녕하세요", langItem("ru"), "Привет", langItem("sv"), "Hej",
		langItem("pl"), "Cześć", langItem("zh-CN"), "你好", langItem("zh-TW"), "您好", langItem(""), "link")
	if got, want := preset.VoiceOverSaid(en.said), []string{"(voice: Korean)", "안녕하세요", "(voice: Russian)", "Привет",
		"(voice: Swedish)", "Hej", "(voice: Polish)", "Cześć", "(voice: Chinese)", "你好", "您好",
		"(voice: English)", "link"}; !reflect.DeepEqual(got, want) {
		t.Errorf("en: VoiceOver %q, want %q", got, want)
	}

	off := &announcer{voDetectLangsOff: true}
	sayVO(off, langItem("fr"), "Bonjour", langItem(""), "heading level 1")
	if got := preset.VoiceOverSaid(off.said); !reflect.DeepEqual(got, []string{"Bonjour", "heading level 1"}) {
		t.Errorf("off: VoiceOver %q", got)
	}
}

// The voice changes aren't speech: VO+Z and VO+Shift+C leave them out,
// cutting VoiceOver off doesn't cut them, its punctuation leaves them, "Mute
// sound effects" keeps them, and a muted VoiceOver has none. A text item NVDA
// says too gets VoiceOver's change as an item of VoiceOver's alone.
func TestVoiceOverDetectLanguagesNotSpeech(t *testing.T) {
	a := &announcer{voMuteSounds: true, voText: voTextSettings{punctuation: preset.VoiceOverPunctuationAll}}
	appendSaid(a, preset.Announcement{Text: "Salut !", VoiceOver: true, NVDA: true, VoiceOverLang: "fr"})
	if len(a.said) < 2 || a.said[0].Text != "(voice: French)" || !voVoiceMarker(a.said[0]) || a.said[0].NVDA {
		t.Fatalf("said %+v, want VoiceOver's change first, its alone", a.said)
	}
	if voCuttable(a.said[0]) {
		t.Error("the voice change is cut off as speech")
	}
	if !reflect.DeepEqual(a.vo.lastSpeech, []string{"Salut !"}) || len(a.vo.lastItems) != 1 || a.vo.lastItems[0].VoiceOverLang != "fr" {
		t.Errorf("VO+Z's speech %q (%+v), want the text alone, in its language", a.vo.lastSpeech, a.vo.lastItems)
	}
	// VO+Z, VoiceOver still French: no change.
	before := len(a.said)
	appendSaid(a, a.vo.lastItems...)
	if got := preset.VoiceOverSaid(a.said[before:]); len(got) == 0 || voVoiceMarker(a.said[before]) {
		t.Errorf("VO+Z: VoiceOver %q, want no voice change", got)
	}

	muted := &announcer{vo: &voState{muted: true}}
	sayVO(muted, langItem("fr"), "Bonjour", langItem(""))
	if got := preset.VoiceOverSaid(muted.said); len(got) != 0 {
		t.Errorf("muted: VoiceOver %q, want nothing", got)
	}
}

// voInLang marks the runs of text alone; liveLangOf finds a live region's
// nearest lang through its ancestors.
func TestVoiceOverLanguageMarks(t *testing.T) {
	isText := func(s string) bool { return s == "Bonjour" || s == "Salut" }
	got := voInLang("fr", []string{"bullet", "Bonjour", "Salut", "link"}, isText)
	want := []string{"bullet", voPageMark + "fr", "Bonjour", "Salut", langItem(""), "link"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("voInLang %q, want %q", got, want)
	}
	if got := voInLang("", []string{"Bonjour"}, isText); !reflect.DeepEqual(got, []string{voPageMark, "Bonjour", langItem("")}) {
		t.Errorf("no language: %q", got)
	}

	tb := newTestBatch()
	html := addEl(tb, 0, "HTML", "block", "lang", "en")
	div := addEl(tb, html, "DIV", "block", "lang", "fr-ca")
	region := addEl(tb, div, "DIV", "block", "aria-live", "polite")
	other := addEl(tb, html, "P", "block", "lang", " ")
	if got := liveLangOf(tb.b, region); got != "fr_CA" {
		t.Errorf("region in lang=fr-ca: %q", got)
	}
	if got := liveLangOf(tb.b, other); got != "en" {
		t.Errorf("an empty lang inherits: %q", got)
	}
	xp := addEl(tb, html, "P", "block", "xml:lang", "fr")
	if got := liveLangOf(tb.b, xp); got != "en" {
		t.Errorf("xml:lang is not AXLanguage: %q", got)
	}
	if got := liveLangOf(tb.b, 999); got != "" {
		t.Errorf("unknown node: %q", got)
	}
}

// A VoiceOver in a locale: its language, by its root, is its own voice, a
// page's code for it included where Chromium's differs, and English text is
// marked.
func TestVoiceOverDetectLanguagesMarkersLocale(t *testing.T) {
	for _, c := range []struct{ code, textLang, voice string }{
		{"de", "de-CH", "(voice: German)"},
		{"pt-BR", "pt", "(voice: Portuguese)"},
		// zh-CN and zh-TW share the root "zh": a Simplified Chinese VoiceOver
		// reads Traditional Chinese text in its own voice, with no voice
		// change (low confidence).
		{"zh-CN", "zh-TW", "(voice: Chinese)"},
		{"iw", "he", "(voice: Hebrew)"},
		{"no", "nb-NO", "(voice: Norwegian Bokmål)"},
	} {
		a := &announcer{voLocale: testVoiceOverLocale(t, c.code)}
		sayVO(a, langItem(c.textLang), "own", langItem(""), "TITLE 1")
		sayVO(a, langItem("en"), "Hello", langItem(""), "LINK")
		sayVOOwn(a, "caps lock on")
		if got, want := preset.VoiceOverSaid(a.said), []string{"own", "TITLE 1",
			"(voice: English)", "Hello", c.voice, "LINK", "caps lock on"}; !reflect.DeepEqual(got, want) {
			t.Errorf("%s: VoiceOver %q, want %q", c.code, got, want)
		}
	}
}

// SetVoiceOverLocale sets it before announcing starts and while it runs.
func TestSetVoiceOverLocale(t *testing.T) {
	loc := testVoiceOverLocale(t, "de")
	b := &Browser{}
	if VoiceOverLocale(nil) != nil || VoiceOverLocale(b) != nil {
		t.Error("VoiceOver isn't English to start with")
	}
	SetVoiceOverLocale(b, loc)
	if VoiceOverLocale(b) != loc {
		t.Error("the locale isn't kept for StartAnnouncing")
	}
	b.announcer = &announcer{}
	SetVoiceOverLocale(b, loc)
	if voLocaleOf(b.announcer) != loc || voOptions(b.announcer).Locale != loc {
		t.Error("the announcer doesn't speak it")
	}
	SetVoiceOverLocale(b, nil)
	if VoiceOverLocale(b) != nil || voLocaleOf(b.announcer) != nil {
		t.Error("nil doesn't put English back")
	}
}
