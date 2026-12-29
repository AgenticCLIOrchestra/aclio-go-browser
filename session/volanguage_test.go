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

	// A French VoiceOver (Preset.Language "fr"): French is its own voice,
	// English text is marked, as for German.
	fr := &announcer{lang: preset.LanguageFr}
	sayVO(fr, langItem("fr-CA"), "Bonjour", langItem(""), "titre 1")
	sayVO(fr, langItem("en"), "Hello", langItem(""), "Lien")
	sayVOOwn(fr, "caps lock on")
	if got, want := preset.VoiceOverSaid(fr.said), []string{"Bonjour", "titre 1",
		"(voice: English)", "Hello", "(voice: French)", "Lien", "caps lock on"}; !reflect.DeepEqual(got, want) {
		t.Errorf("fr: VoiceOver %q, want %q", got, want)
	}

	// A Spanish VoiceOver (Preset.Language "es"), as French.
	es := &announcer{lang: preset.LanguageEs}
	sayVO(es, langItem("es-MX"), "Hola", langItem(""), "encabezado 1")
	sayVO(es, langItem("en"), "Hello", langItem(""), "enlace")
	sayVOOwn(es, "caps lock on")
	if got, want := preset.VoiceOverSaid(es.said), []string{"Hola", "encabezado 1",
		"(voice: English)", "Hello", "(voice: Spanish)", "enlace", "caps lock on"}; !reflect.DeepEqual(got, want) {
		t.Errorf("es: VoiceOver %q, want %q", got, want)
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

// An Italian, Brazilian Portuguese, Dutch, Japanese, Simplified or
// Traditional Chinese, Korean, Russian, Swedish or Polish VoiceOver, as
// Spanish: its language (pt-BR's root "pt", zh-CN's and zh-TW's "zh") is
// its own voice, English text is marked.
func TestVoiceOverDetectLanguagesMarkersNewLanguages(t *testing.T) {
	for _, c := range []struct {
		lang                          preset.Language
		textLang, text, heading, link string
		voice                         string
	}{
		{preset.LanguageIt, "it-CH", "Ciao", "intestazione 1", "link", "(voice: Italian)"},
		{preset.LanguagePtBR, "pt", "Olá", "cabeçalho 1", "link", "(voice: Portuguese)"},
		{preset.LanguageNl, "nl-BE", "Hallo", "koptekst 1", "link", "(voice: Dutch)"},
		{preset.LanguageJa, "ja-JP", "こんにちは", "見出し 1", "リンク", "(voice: Japanese)"},
		// zh-CN and zh-TW share the root "zh": a Simplified Chinese VoiceOver
		// reads Traditional Chinese text in its own voice, and the other way
		// round, with no voice change (low confidence).
		{preset.LanguageZhCN, "zh-TW", "您好", "标题 1", "链接", "(voice: Chinese)"},
		{preset.LanguageZhTW, "zh-CN", "你好", "標題 1", "連結", "(voice: Chinese)"},
		{preset.LanguageKo, "ko-KR", "안녕하세요", "제목 1", "링크", "(voice: Korean)"},
		{preset.LanguageRu, "ru", "Привет", "заголовок 1", "ссылка", "(voice: Russian)"},
		{preset.LanguageSv, "sv-FI", "Hej", "rubrik 1", "länk", "(voice: Swedish)"},
		{preset.LanguagePl, "pl-PL", "Cześć", "nagłówek 1", "link", "(voice: Polish)"},
	} {
		a := &announcer{lang: c.lang}
		sayVO(a, langItem(c.textLang), c.text, langItem(""), c.heading)
		sayVO(a, langItem("en"), "Hello", langItem(""), c.link)
		sayVOOwn(a, "caps lock on")
		if got, want := preset.VoiceOverSaid(a.said), []string{c.text, c.heading,
			"(voice: English)", "Hello", c.voice, c.link, "caps lock on"}; !reflect.DeepEqual(got, want) {
			t.Errorf("%s: VoiceOver %q, want %q", c.lang, got, want)
		}
	}
}
