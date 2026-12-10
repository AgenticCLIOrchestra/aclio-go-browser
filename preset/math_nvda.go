package preset

import (
	"fmt"
	"maps"
	"slices"
	"sort"
	"strings"
)

// NVDAMathSettings are NVDA's math settings (config.conf["math"], its
// Math settings panel), the preferences NVDA gives MathCAT
// (mathPres/MathCAT/preferences.py's applyUserPreferences) as it starts and
// as the panel is saved: they change how math in a page is spoken
// (NVDA's speech for math in browse mode, on focus and the object
// navigator) and navigated (NVDA+Alt+M). VoiceOver's math is its own and
// doesn't change with them. Each "" or 0 is NVDA's default (configSpec's
// [math] section), as NVDAMathDefaults has it; NVDADefaults sets them all.
// The panel's Decimal separator, Braille and Application support controls
// change nothing in a page, even in NVDA (MathCAT never gets the decimal
// separator; there's no braille): they are NVDAInertSettings.
type NVDAMathSettings struct {
	// Impairment is whom MathCAT speaks for ([[speech]] impairment):
	// Blindness by default, LearningDisability or LowVision.
	Impairment NVDAMathImpairment
	// Language is the language MathCAT speaks math in ([[speech]] language,
	// "en" by default), one of NVDAMathLanguages ("de", "en-GB", "zh-TW", …),
	// whatever NVDA's own language is.
	Language string
	// SpeechStyles is the speech style for each math language ([[speech]]
	// [[<language>]] speechStyle), by Language's code: one of
	// NVDAMathSpeechStyles for it ("ClearSpeak", "SimpleSpeak",
	// "LiteralSpeak"). A language left out is spoken in ClearSpeak when it has
	// it, else in its first style (getConfigForSpeechStyle); see
	// NVDAMathSpeechStyleOf.
	SpeechStyles map[string]string
	// Verbosity is how much MathCAT says ([[speech]] verbosity): Terse,
	// Medium (the default) or Verbose ("end fraction", "end root").
	Verbosity NVDAMathVerbosity
	// MathRate is math's speech rate, a percentage of the text's
	// ([[speech]] mathRate): 10 to 100; 0 is NVDA's default, 100.
	MathRate int
	// PauseFactor is how long MathCAT's pauses are, a percentage
	// ([[speech]] pauseFactor): 1 to 1056; 0 is NVDA's default, 100, and
	// NVDAMathPauseFactorNone NVDA's 0, no pauses. Pauses aren't heard as
	// words, though with none MathCAT's runs of text are spoken as one.
	PauseFactor int
	// SpeechSound is NVDAMathBeep for a beep before and after math's speech,
	// "(sound: math start beep)" and "(sound: math end beep)" ([[speech]]
	// speechSound, "" or None by default).
	SpeechSound NVDAMathSpeechSound
	// Chemistry is how chemical formulae are read ([[speech]] chemistry):
	// SpellOut ("H 2 O", the default), AsCompound (which NVDA's panel
	// doesn't offer) or Off ("H sub 2 O").
	Chemistry NVDAMathChemistry
	// Overview: entering math in NVDA+Alt+M's navigation describes it
	// ("fraction") instead of speaking it ([[navigation]] overview, off by
	// default: the panel's "When entering an equation", Speak or Describe
	// overview).
	Overview bool
	// NavMode is the navigation mode NVDA+Alt+M starts in ([[navigation]]
	// navMode): Enhanced (the default), Simple or Character.
	NavMode NVDAMathNavMode
	// ResetNavMode and ResetOverview: each new equation starts in NavMode and
	// with Overview ([[navigation]] resetNavMode, off by default, and
	// resetOverview, on by default). The panel's "Reset to the default
	// navigation mode for each new equation" shows ResetOverview and saves
	// both.
	ResetNavMode  bool
	ResetOverview bool
	// NavVerbosity is how much NVDA+Alt+M's navigation says
	// ([[navigation]] navVerbosity): Terse, Medium (the default) or Verbose
	// ("zoom in", "move right" first).
	NavVerbosity NVDAMathVerbosity
	// AutoZoomOut: moving past the end of a fraction, root or script in
	// NVDA+Alt+M's navigation zooms out of it ([[navigation]] autoZoomOut,
	// on by default).
	AutoZoomOut bool
	// CopyAs is what Control+C copies in NVDA+Alt+M's navigation
	// ([[navigation]] copyAs): MathML (the default), LaTeX, ASCIIMath or
	// Speech, and says ("copy as mathml").
	CopyAs NVDAMathCopyAs
}

// NVDAMathImpairment is MathCAT's Impairment preference.
type NVDAMathImpairment string

const (
	NVDAMathLearningDisability NVDAMathImpairment = "LearningDisability"
	NVDAMathBlindness          NVDAMathImpairment = "Blindness" // the default
	NVDAMathLowVision          NVDAMathImpairment = "LowVision"
)

// NVDAMathVerbosity is MathCAT's Verbosity and NavVerbosity preferences.
type NVDAMathVerbosity string

const (
	NVDAMathTerse   NVDAMathVerbosity = "Terse"
	NVDAMathMedium  NVDAMathVerbosity = "Medium" // the default
	NVDAMathVerbose NVDAMathVerbosity = "Verbose"
)

// NVDAMathSpeechSound is MathCAT's SpeechSound preference.
type NVDAMathSpeechSound string

const (
	NVDAMathNoSound NVDAMathSpeechSound = "None" // the default
	NVDAMathBeep    NVDAMathSpeechSound = "Beep"
)

// NVDAMathChemistry is MathCAT's Chemistry preference.
type NVDAMathChemistry string

const (
	NVDAMathSpellOut   NVDAMathChemistry = "SpellOut" // the default
	NVDAMathAsCompound NVDAMathChemistry = "AsCompound"
	NVDAMathChemOff    NVDAMathChemistry = "Off"
)

// NVDAMathNavMode is MathCAT's NavMode preference.
type NVDAMathNavMode string

const (
	NVDAMathEnhanced  NVDAMathNavMode = "Enhanced" // the default
	NVDAMathSimple    NVDAMathNavMode = "Simple"
	NVDAMathCharacter NVDAMathNavMode = "Character"
)

// NVDAMathCopyAs is MathCAT's CopyAs preference.
type NVDAMathCopyAs string

const (
	NVDAMathCopyMathML    NVDAMathCopyAs = "MathML" // the default
	NVDAMathCopyLaTeX     NVDAMathCopyAs = "LaTeX"
	NVDAMathCopyASCIIMath NVDAMathCopyAs = "ASCIIMath"
	NVDAMathCopySpeech    NVDAMathCopyAs = "Speech"
)

// NVDAMathPauseFactorNone is PauseFactor's value for NVDA's 0, no pauses
// (0 being NVDA's default here).
const NVDAMathPauseFactorNone = -1

// NVDA's defaults for the math settings' numbers (configSpec), which 0
// stands for.
const (
	nvdaMathRate        = 100
	nvdaMathPauseFactor = 100
	nvdaMathLanguage    = "en"
)

// NVDAMathDefaults are NVDA's math settings by default (configSpec's
// [math]).
func NVDAMathDefaults() NVDAMathSettings {
	return NVDAMathSettings{
		Impairment:    NVDAMathBlindness,
		Language:      nvdaMathLanguage,
		Verbosity:     NVDAMathMedium,
		MathRate:      nvdaMathRate,
		PauseFactor:   nvdaMathPauseFactor,
		SpeechSound:   NVDAMathNoSound,
		Chemistry:     NVDAMathSpellOut,
		NavMode:       NVDAMathEnhanced,
		ResetOverview: true,
		NavVerbosity:  NVDAMathMedium,
		AutoZoomOut:   true,
		CopyAs:        NVDAMathCopyMathML,
	}
}

// nvdaMathLanguages are the math languages, as NVDA's Math panel lists them
// (localization.getLanguages): the language folders of MathCAT's rules
// (MathCAT 0.7.2's, as NVDA bundles them) with a *_Rules.yaml, in their
// order, each region of one (a subfolder: en's gb, zh's tw) before it as
// "en-GB"; zh, whose rules are only in its tw folder, is there as zh-TW
// alone. Each has its speech styles' rules files (ClearSpeak_Rules.yaml,
// …), a region's its own and its language's.
var nvdaMathLanguages = []struct {
	code   string
	styles []string
}{
	{"de", []string{"ClearSpeak", "SimpleSpeak"}},
	{"en-GB", []string{"ClearSpeak", "SimpleSpeak"}},
	{"en", []string{"ClearSpeak", "SimpleSpeak"}},
	{"es", []string{"ClearSpeak", "SimpleSpeak"}},
	{"fi", []string{"ClearSpeak", "SimpleSpeak"}},
	{"id", []string{"ClearSpeak", "SimpleSpeak"}},
	{"nb", []string{"ClearSpeak", "SimpleSpeak"}},
	{"sv", []string{"ClearSpeak", "SimpleSpeak"}},
	{"vi", []string{"ClearSpeak", "SimpleSpeak"}},
	{"zh-TW", []string{"SimpleSpeak"}},
}

// NVDAMathLanguages are the math languages' codes, in the order NVDA's Math
// panel lists them: "de", "en-GB", "en", "es", "fi", "id", "nb", "sv", "vi",
// "zh-TW".
func NVDAMathLanguages() []string {
	out := make([]string, len(nvdaMathLanguages))
	for i, l := range nvdaMathLanguages {
		out[i] = l.code
	}
	return out
}

// NVDAMathSpeechStyles are math language lang's speech styles, as NVDA's
// Math panel lists them (localization.getSpeechStyles): its rules files'
// styles, sorted, then LiteralSpeak, which has none. nil for a language
// that isn't one of NVDAMathLanguages.
func NVDAMathSpeechStyles(lang string) []string {
	for _, l := range nvdaMathLanguages {
		if l.code == lang {
			styles := slices.Clone(l.styles)
			sort.Strings(styles)
			return append(styles, "LiteralSpeak")
		}
	}
	return nil
}

// NVDAMathLanguageOf is s's math language, "" being "en".
func NVDAMathLanguageOf(s NVDASettings) string {
	if s.Math.Language == "" {
		return nvdaMathLanguage
	}
	return s.Math.Language
}

// NVDAMathSpeechStyleOf is s's speech style for math language lang
// (getConfigForSpeechStyle): the one set for it, else ClearSpeak when lang
// has it, else its first.
func NVDAMathSpeechStyleOf(s NVDASettings, lang string) string {
	if st := s.Math.SpeechStyles[lang]; st != "" {
		return st
	}
	return nvdaMathDefaultStyle(lang)
}

// nvdaMathDefaultStyle is lang's speech style when none is set for it.
func nvdaMathDefaultStyle(lang string) string {
	styles := NVDAMathSpeechStyles(lang)
	if len(styles) == 0 || slices.Contains(styles, "ClearSpeak") {
		return "ClearSpeak"
	}
	return styles[0]
}

// SetNVDAMathSpeechStyle sets s's speech style for math language lang
// (updateConfigForSpeechStyle). s's SpeechStyles is copied first, so a
// copy of s keeps its own; lang's default style is kept as unset.
func SetNVDAMathSpeechStyle(s *NVDASettings, lang, style string) {
	m := maps.Clone(s.Math.SpeechStyles)
	if style == "" || style == nvdaMathDefaultStyle(lang) {
		delete(m, lang)
	} else {
		if m == nil {
			m = map[string]string{}
		}
		m[lang] = style
	}
	if len(m) == 0 {
		m = nil
	}
	s.Math.SpeechStyles = m
}

// NVDAMathRateOf is s's MathRate, 0 being 100.
func NVDAMathRateOf(s NVDASettings) int {
	if s.Math.MathRate == 0 {
		return nvdaMathRate
	}
	return s.Math.MathRate
}

// NVDAMathPauseFactorOf is s's PauseFactor as NVDA's config has it: 0 being
// 100, and NVDAMathPauseFactorNone NVDA's 0.
func NVDAMathPauseFactorOf(s NVDASettings) int {
	switch s.Math.PauseFactor {
	case 0:
		return nvdaMathPauseFactor
	case NVDAMathPauseFactorNone:
		return 0
	}
	return s.Math.PauseFactor
}

// orMath is v, or def for "".
func orMath[T ~string](v, def T) T {
	if v == "" {
		return def
	}
	return v
}

// NVDAMathPrefs are the preferences NVDA gives MathCAT under s, in the
// order applyUserPreferences sets them (MathCATUserPreferences' Speech,
// Navigation and Braille categories; BrailleCode, set from the braille
// table, is left out: there is no braille), booleans as "true" / "false".
// SubjectArea is configSpec's "General" (no control sets it).
func NVDAMathPrefs(s NVDASettings) [][2]string {
	m := s.Math
	lang := NVDAMathLanguageOf(s)
	b := func(v bool) string {
		if v {
			return "true"
		}
		return "false"
	}
	highlight := []string{"Off", "FirstChar", "EndPoints", "All"}
	h := NVDAInertOf(s, NVDAMathBrailleNavHighlight)
	if h < 0 || h >= len(highlight) {
		h = NVDAInertDefault(NVDAMathBrailleNavHighlight)
	}
	return [][2]string{
		{"Impairment", string(orMath(m.Impairment, NVDAMathBlindness))},
		{"Language", lang},
		{"Verbosity", string(orMath(m.Verbosity, NVDAMathMedium))},
		{"MathRate", fmt.Sprint(NVDAMathRateOf(s))},
		{"PauseFactor", fmt.Sprint(NVDAMathPauseFactorOf(s))},
		{"SpeechSound", string(orMath(m.SpeechSound, NVDAMathNoSound))},
		{"SpeechStyle", NVDAMathSpeechStyleOf(s, lang)},
		{"SubjectArea", "General"},
		{"Chemistry", string(orMath(m.Chemistry, NVDAMathSpellOut))},
		{"NavMode", string(orMath(m.NavMode, NVDAMathEnhanced))},
		{"ResetNavMode", b(m.ResetNavMode)},
		{"Overview", b(m.Overview)},
		{"ResetOverview", b(m.ResetOverview)},
		{"NavVerbosity", string(orMath(m.NavVerbosity, NVDAMathMedium))},
		{"AutoZoomOut", b(m.AutoZoomOut)},
		{"CopyAs", string(orMath(m.CopyAs, NVDAMathCopyMathML))},
		{"BrailleNavHighlight", highlight[h]},
	}
}

// validateNVDAMath is what is wrong with m, nil when nothing is: each value
// one configSpec takes ("" or 0 for NVDA's default), the language and
// speech styles ones NVDA's Math panel lists.
func validateNVDAMath(m NVDAMathSettings) []error {
	var errs []error
	bad := func(field string, v any, ok []string) {
		errs = append(errs, fmt.Errorf("NVDASettings.Math.%s: unknown value %q (%s, or \"\" for NVDA's default)", field, v, strings.Join(ok, ", ")))
	}
	for _, e := range []struct {
		field string
		v     string
		ok    []string
	}{
		{"Impairment", string(m.Impairment), []string{string(NVDAMathLearningDisability), string(NVDAMathBlindness), string(NVDAMathLowVision)}},
		{"Verbosity", string(m.Verbosity), []string{string(NVDAMathTerse), string(NVDAMathMedium), string(NVDAMathVerbose)}},
		{"SpeechSound", string(m.SpeechSound), []string{string(NVDAMathNoSound), string(NVDAMathBeep)}},
		{"Chemistry", string(m.Chemistry), []string{string(NVDAMathSpellOut), string(NVDAMathAsCompound), string(NVDAMathChemOff)}},
		{"NavMode", string(m.NavMode), []string{string(NVDAMathEnhanced), string(NVDAMathSimple), string(NVDAMathCharacter)}},
		{"NavVerbosity", string(m.NavVerbosity), []string{string(NVDAMathTerse), string(NVDAMathMedium), string(NVDAMathVerbose)}},
		{"CopyAs", string(m.CopyAs), []string{string(NVDAMathCopyMathML), string(NVDAMathCopyLaTeX), string(NVDAMathCopyASCIIMath), string(NVDAMathCopySpeech)}},
		{"Language", m.Language, NVDAMathLanguages()},
	} {
		if e.v != "" && !slices.Contains(e.ok, e.v) {
			bad(e.field, e.v, e.ok)
		}
	}
	langs := slices.Sorted(maps.Keys(m.SpeechStyles))
	for _, lang := range langs {
		styles := NVDAMathSpeechStyles(lang)
		switch st := m.SpeechStyles[lang]; {
		case styles == nil:
			errs = append(errs, fmt.Errorf("NVDASettings.Math.SpeechStyles: %q isn't a math language (%s)", lang, strings.Join(NVDAMathLanguages(), ", ")))
		case st != "" && !slices.Contains(styles, st):
			errs = append(errs, fmt.Errorf("NVDASettings.Math.SpeechStyles[%q]: unknown style %q (%s, or \"\" for NVDA's default)", lang, st, strings.Join(styles, ", ")))
		}
	}
	if m.MathRate != 0 && (m.MathRate < 10 || m.MathRate > 100) {
		errs = append(errs, fmt.Errorf("NVDASettings.Math.MathRate: %d is out of range (10 to 100, or 0 for NVDA's default)", m.MathRate))
	}
	if m.PauseFactor != 0 && m.PauseFactor != NVDAMathPauseFactorNone && (m.PauseFactor < 1 || m.PauseFactor > 1056) {
		errs = append(errs, fmt.Errorf("NVDASettings.Math.PauseFactor: %d is out of range (1 to 1056, 0 for NVDA's default, or %d for NVDA's 0, no pauses)", m.PauseFactor, NVDAMathPauseFactorNone))
	}
	return errs
}

// NVDAMathBrailleCodes are the math braille codes NVDA's Math panel offers
// after "Automatic" (preferences.getBrailleCodes: MathCAT's braille rules
// folders, in their order), which NVDAMathBrailleCode's index counts from 1.
func NVDAMathBrailleCodes() []string {
	return []string{"ASCIIMath", "ASCIIMath-fi", "CMU", "LaTeX", "Nemeth", "Swedish", "UEB", "Vietnam"}
}

// NVDAMathAutoBrailleCode is the braille code NVDA's Math panel's
// "Automatic" stands for with NVDA's language lang
// (preferences.getAutoBrailleCode): by the language's root, ASCIIMath for
// one it doesn't name.
func NVDAMathAutoBrailleCode(lang string) string {
	root, _, _ := strings.Cut(strings.ReplaceAll(lang, "-", "_"), "_")
	code, ok := map[string]string{
		"af": "UEB", "an": "CMU", "ca": "CMU", "da": "LaTeX", "de": "LaTeX", "en": "UEB", "es": "CMU",
		"fi": "ASCIIMath-fi", "ga": "UEB", "gl": "CMU", "mn": "UEB", "nb": "LaTeX", "nn": "LaTeX",
		"pt": "CMU", "ro": "UEB", "sv": "Swedish", "vi": "Vietnam",
	}[root]
	if !ok {
		return "ASCIIMath"
	}
	return code
}
