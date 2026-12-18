package session

import (
	"slices"
	"strings"

	"golang.org/x/text/language"
	"golang.org/x/text/language/display"

	"github.com/agenticcliorchestra/aclio-go-browser/nvdalocale"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// Text in another language (NVDA's autoLanguageSwitching, on by default):
// Chromium gives NVDA each text's language (its lang attribute, inherited),
// and NVDA's speech marks where it changes (LangChangeCommand), the fields
// around it in NVDA's own language. NVDA then processes the text with that
// language's symbols (speech.speak's processText), and its speech filter
// (languageHandling.getSpeechSequenceWithLangs) says, as reading switches to
// a language other than the one it last reported, "<language> (not
// supported)" when the synthesizer has no voice for it
// (reportNotSupportedLanguage, speech by default), else its name with
// reportLanguage on. What the synthesizer supports (synthDriverHandler's
// languageIsSupported, which compares by root) is its own (synthSupports):
// by default OneCore with its English (United States) voices, so English
// alone, plus the languages of NVDASettings.OneCoreVoiceLanguages; eSpeak
// NG's many languages once the Select Synthesizer dialog chooses it; none
// for No speech. Languages compare by their root
// ("de" for "de-CH"), as autoDialectSwitching is off by default; with it
// on, by the whole code (getLangToReport, speak's LangChangeCommand
// handling). Text in the default language (speechLanguageOf: the voice's
// with trustVoiceLanguage on, by default OneCore's en_US; else NVDA's own)
// and text without a language are processed in the default language.

// langMark starts an item of speech that is a language change, not text:
// langMark+"de" switches to German, langMark alone back to NVDA's own.
const langMark = "\x00lang:"

// langItem is the language change to code ("" for NVDA's own language).
func langItem(code string) string { return langMark + code }

// langRoot is NVDA's language code root of a lang attribute's value: "de"
// for "de-DE", "" for none.
func langRoot(v string) string {
	v = strings.ToLower(strings.TrimSpace(v))
	if i := strings.IndexAny(v, "-_"); i >= 0 {
		v = v[:i]
	}
	return v
}

// normalizeLang is a lang attribute's value as NVDA's language code
// (languageHandler.normalizeLanguage): "de_CH" for "de-ch", "" for none.
func normalizeLang(v string) string {
	v = strings.ReplaceAll(strings.TrimSpace(v), "-", "_")
	root, region, ok := strings.Cut(v, "_")
	if !ok {
		return strings.ToLower(root)
	}
	return strings.ToLower(root) + "_" + strings.ToUpper(region)
}

// langKey is language code as NVDA compares it under set: its root, unless
// autoDialectSwitching is on.
func langKey(set preset.NVDASettings, code string) string {
	if set.AutoDialectSwitching {
		return code
	}
	return langRoot(code)
}

// synthLanguage is the language of OneCore's English (United States)
// voices (see synthring.go), the Windows language's, which OneCore's
// default voice is when it has none in NVDA's language.
const synthLanguage = "en_US"

// speechLanguageOf is the language st's NVDA processes its own text in
// (speech.getCurrentLanguage): with trustVoiceLanguage on (the default),
// the synthesizer's voice's language, normalized; else, or when the voice
// has none (No speech's), NVDA's own language (languageHandler.getLanguage,
// its locale's code). It is the default language of speak (text without a
// language, or in its language's root unless autoDialectSwitching, is
// processed in it), of getSpellingSpeech (typed characters, spelling and
// character descriptions), of key names (shortcutKeys._getKeySpeech), input
// help, review_currentSymbol and MathCAT. NVDA's wording (its messages,
// roles and states) is its own language's whatever the voice's.
//
// OneCore's voice is its default (oneCore's _getDefaultVoice): the first
// whose language starts with NVDA's (an English NVDA's being the Windows
// language, en_US, which the machine is), so one of
// NVDASettings.OneCoreVoiceLanguages for another NVDA language, else the
// Windows language's, English (United States). eSpeak NG's is NVDA's
// language, as its driver starts with getLanguage().
func speechLanguageOf(st *nvdaState) string {
	var own string
	if st != nil {
		own = nvdalocale.Code(st.locale)
	} else {
		own = nvdalocale.Code(nil)
	}
	own = normalizeLang(own)
	if !nvdaSettingsOf(st).TrustVoiceLanguage {
		return own
	}
	switch synthOf(st) {
	case synthESpeak, synthSilence:
		return own
	}
	want := own
	if strings.HasPrefix(want, langRoot(synthLanguage)) {
		want = synthLanguage // _getDefaultVoice: the Windows language and country
	}
	for _, l := range synthLanguagesOf(st) {
		if l = normalizeLang(l); strings.HasPrefix(l, want) {
			return l
		}
	}
	return synthLanguage
}

// oneCoreLanguages are the languages of OneCore's English (United States)
// voices (NVDAOneCoreVoices), which every Windows has; a preset's
// NVDASettings.OneCoreVoiceLanguages adds the others installed.
var oneCoreLanguages = []string{synthLanguage}

// eSpeakLanguages are the languages eSpeak NG has voices for, those NVDA's
// espeak driver makes a voice of (_getAvailableVoices: one per
// espeak_ListVoices entry, with its language), as the list of the espeak-ng NVDA pins
// (nvaccess/espeak-ng) gives them: https://github.com/nvaccess/espeak-ng/blob/c6c19ba855410c788a0afbd9b517b9ae66f19986/docs/languages.md
// Only their roots matter (languageIsSupported compares by root), so each
// language's dialects are here once. Chinese is cmn (Mandarin), yue
// (Cantonese) and hak (Hakka): eSpeak NG has no voice whose language is
// zh, so a lang="zh" passage is "Chinese (not supported)" under it.
var eSpeakLanguages = []string{
	"af", "am", "an", "ar", "as", "az", "ba", "be", "bg", "bn", "bpy", "bs", "ca", "chr-US-Qaaa-x-west", "cmn", "cs", "cv", "cy",
	"da", "de", "el", "en-GB", "en-US", "en-029", "eo", "es", "es-419", "et", "eu", "fa", "fa-Latn", "fi", "fr-FR", "fr-BE", "fr-CH",
	"ga", "gd", "gn", "grc", "gu", "hak", "haw", "he", "hi", "hr", "ht", "hu", "hy", "hyw", "ia", "id", "io", "is", "it", "ja",
	"jbo", "ka", "kk", "kl", "kn", "ko", "kok", "ku", "ky", "la", "lb", "lfn", "lt", "ltg", "lv", "mi", "mk", "ml", "mr", "ms",
	"mt", "my", "nb", "nci", "ne", "nl", "nog", "om", "or", "pa", "pap", "piqd", "pl", "pt", "pt-BR", "py", "qdb", "qu", "quc",
	"qya", "ro", "ru", "ru-LV", "sd", "shn", "si", "sjn", "sk", "sl", "smj", "sq", "sr", "sv", "sw", "ta", "te", "th", "tk",
	"tn", "tr", "tt", "ug", "uk", "ur", "uz", "vi", "yue",
}

// synthLanguagesOf are the languages st's synthesizer has voices for (its
// availableLanguages, the languages of its availableVoices): OneCore's
// English (United States) and those NVDASettings.OneCoreVoiceLanguages
// adds; eSpeak NG's; none for No speech (silence's one voice has no
// language, None, which languageIsSupported skips), which speaks nothing
// anyway, though reportNotSupportedLanguage's beep is heard. SAPI 5 isn't
// simulated (choosing it keeps the synthesizer, see synthdialog.go).
func synthLanguagesOf(st *nvdaState) []string {
	switch synthOf(st) {
	case synthSilence:
		return nil
	case synthESpeak:
		return eSpeakLanguages
	}
	return append(slices.Clone(oneCoreLanguages), nvdaSettingsOf(st).OneCoreVoiceLanguages...)
}

// synthSupports reports whether st's synthesizer has a voice for language
// code (SynthDriver.languageIsSupported): its normalized code, or its root,
// is the root of one of its languages. No language ("") is supported.
func synthSupports(st *nvdaState, code string) bool {
	if code == "" {
		return true
	}
	root := langRoot(code)
	for _, l := range synthLanguagesOf(st) {
		if langRoot(l) == root {
			return true
		}
	}
	return false
}

// languageName is the name of language code in loc's language
// (languageHandler.getLanguageDescription, which asks Windows): "German",
// "German (Switzerland)".
func languageName(loc *nvdalocale.Locale, code string) string {
	ui, err := language.Parse(strings.ReplaceAll(nvdalocale.Code(loc), "_", "-"))
	if err != nil {
		ui = language.English
	}
	tag, err := language.Parse(strings.ReplaceAll(code, "_", "-"))
	if err != nil {
		return code
	}
	base, _ := tag.Base()
	n := display.Languages(ui).Name(base)
	if n == "" {
		return code
	}
	// A dialect as Windows names it: "<language> (<region>)", not CLDR's
	// "British English".
	if region, conf := tag.Region(); strings.Contains(code, "_") && conf == language.Exact {
		if r := display.Regions(ui).Name(region); r != "" {
			n += " (" + r + ")"
		}
	}
	return n
}

// languagesOn reports whether NVDA follows the text's language under set
// (languageHandling.shouldMakeLangChangeCommand).
func languagesOn(set preset.NVDASettings) bool {
	return set.AutoLanguageSwitching || set.ReportLanguage
}

// languageReport is what NVDA's speech filter says (in loc) as reading
// switches to language code (not NVDA's own), with text after it: nothing
// for the language it reported last; "<language> (not supported)" for one
// the synthesizer has no voice for (reportNotSupportedLanguage's speech;
// its name and a beep with beep; with off, as for a supported one); its
// name with reportLanguage.
func languageReport(a *announcer, code string) []string {
	st := a.nvda
	set := nvdaSettingsOf(st)
	if code == "" || !languagesOn(set) {
		return nil
	}
	if set.AutoLanguageSwitching { // getLangToReport
		code = langKey(set, code)
	}
	if code == st.lastLang {
		return nil
	}
	st.lastLang = code
	loc := localeOf(a)
	name := languageName(loc, code)
	// shouldReportNotSupported: autoLanguageSwitching, and
	// reportNotSupportedLanguage not off.
	notSupported := set.AutoLanguageSwitching && set.ReportNotSupportedLanguage != preset.NVDANotSupportedOff && !synthSupports(st, code)
	switch {
	case notSupported && set.ReportNotSupportedLanguage == preset.NVDANotSupportedBeep:
		return []string{name, "(sound: language not supported beep)"} // BeepCommand(500, 50)
	case notSupported:
		return []string{nvdalocale.TNamed(loc, "languageNotSupported", "{lang} (not supported)", map[string]string{"lang": name})}
	case set.ReportLanguage:
		return []string{name}
	}
	return nil
}

// textLanguage is the language text in language code is processed in:
// "" (NVDA's default, speechLanguageOf) for the default language (its root
// unless autoDialectSwitching, speak's LangChangeCommand handling and
// getSpellingSpeech's), or with languages off.
func textLanguage(a *announcer, code string) string {
	set := nvdaSettingsOf(a.nvda)
	if code == "" || !languagesOn(set) {
		return ""
	}
	def := speechLanguageOf(a.nvda)
	if set.AutoDialectSwitching {
		if normalizeLang(code) == def {
			return ""
		}
		return code
	}
	if code = langRoot(code); code == langRoot(def) {
		return ""
	}
	return code
}

// fieldLang marks, in field node n's speech items, its text (its content,
// or a name that is its text) with n's language, as NVDA reads a field's
// text in it and its role and states in its own (getTextInfoSpeech's
// LangChangeCommand before the text, fields in the default language).
func fieldLang(buf *vbuf, n int, items []string) []string {
	lang := buf.nodes[n].lang
	if lang == "" {
		return items
	}
	f := buf.nodes[n].field
	text := strings.TrimSpace(f.Content)
	if text == "" {
		text = strings.TrimSpace(f.Name)
	}
	if text == "" {
		return items
	}
	out := make([]string, 0, len(items)+2)
	for _, it := range items {
		if it == text {
			out = append(out, langItem(lang), it, langItem(""))
			continue
		}
		out = append(out, it)
	}
	return out
}

// localeFor is the locale NVDA processes text in language code with (its
// symbols and character descriptions; NVDA's wording stays localeOf's):
// for "", NVDA's default language's (speechLanguageOf). NVDA's own
// locale's for a language with its root, as NVDA has its own language's
// files, unless SetNVDATextLocales gives one for the very code; else the
// one given for code, or for its root (a dialect's symbols fall back to its
// language's), else English's (nil).
func localeFor(a *announcer, code string) *nvdalocale.Locale {
	def := code == ""
	if def {
		if a == nil || a.nvda == nil {
			return localeOf(a)
		}
		code = speechLanguageOf(a.nvda)
	}
	own := localeOf(a)
	sameRoot := langRoot(code) == langRoot(nvdalocale.Code(own))
	if def && sameRoot || a == nil || a.nvda == nil {
		return own
	}
	if loc, ok := a.nvda.textLocales[code]; ok {
		return loc
	}
	if sameRoot {
		return own
	}
	return a.nvda.textLocales[langRoot(code)]
}

// speechLocale is the locale NVDA processes its own text with, its default
// language's (localeFor's for "").
func speechLocale(a *announcer) *nvdalocale.Locale { return localeFor(a, "") }
