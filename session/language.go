package session

import (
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
// reportLanguage on. The synthesizer is OneCore with its English (United
// States) voices, so English is all it supports (synthDriverHandler's
// languageIsSupported compares by root). Languages compare by their root
// ("de" for "de-CH"), as autoDialectSwitching is off by default; with it
// on, by the whole code (getLangToReport, speak's LangChangeCommand
// handling), the default language being the synthesizer's, en_US.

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

// synthLanguage is the synthesizer's language, NVDA's default language
// (OneCore's English (United States) voices, see synthring.go).
const synthLanguage = "en_US"

// synthLanguages are the language roots the synthesizer has voices for.
var synthLanguages = map[string]bool{"en": true}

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
	notSupported := set.AutoLanguageSwitching && set.ReportNotSupportedLanguage != preset.NVDANotSupportedOff && !synthLanguages[langRoot(code)]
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
// "" (NVDA's own) for its own language, or with languages off.
func textLanguage(a *announcer, code string) string {
	set := nvdaSettingsOf(a.nvda)
	if code == "" || !languagesOn(set) {
		return ""
	}
	if set.AutoDialectSwitching {
		if code == synthLanguage {
			return ""
		}
		return code
	}
	if code = langRoot(code); code == langRoot(nvdalocale.Code(localeOf(a))) {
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

// localeFor is the locale NVDA processes text in language code with: its
// own for "", the one given for code (SetNVDATextLocales), or for its root
// (a dialect's symbols fall back to its language's), else English's (nil).
func localeFor(a *announcer, code string) *nvdalocale.Locale {
	if code == "" {
		return localeOf(a)
	}
	if a.nvda == nil {
		return nil
	}
	if loc, ok := a.nvda.textLocales[code]; ok {
		return loc
	}
	return a.nvda.textLocales[langRoot(code)]
}
