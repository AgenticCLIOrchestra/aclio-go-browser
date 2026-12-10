package session

import (
	"math"
	"slices"

	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// NVDA's Math settings panel (gui/settingsDialogs.py's MathSettingsPanel,
// activateMathSettings opening it, unbound by default): its controls, in its
// order, with its labels and options, all in context "math", reading
// NVDA's math settings (preset.NVDAMathSettings) as makeSettings does and
// writing them as onSave does, which then gives MathCAT the settings
// anew (applyMathSettings). Its Speech and Navigation groups' controls
// change how math is spoken and navigated; the Decimal separator, the
// Braille group's and the Application support group's hold their value
// (preset.NVDAInertSettings): MathCAT never gets the decimal separator
// (applyUserPreferences leaves it out), and there is no braille or Word.
//
// As in NVDA, onSave writes every control, changed or not: a chemistry
// option the panel doesn't offer (AsCompound) is saved as the one it shows
// (Spell it out), and "Reset to the default navigation mode for each new
// equation", which shows resetOverview, writes both resetNavMode and
// resetOverview. The sliders are EnhancedInputSlider: Up and Right add one,
// Down and Left take one away, PageUp and PageDown a page (wx.Slider's,
// a tenth of the range, at least 1), Home goes to the most, End to the
// least. Pause factor's slider is a log scale, 0 to 14: s is pauseFactor 0
// for 0, else round(9.5 × 1.4^s); a pauseFactor shows as round(log₁.₄(pf /
// 9.5)), kept in 0 to 14.

// mathCtl is c with its label and group in context "math".
func mathCtl(c panelCtl) panelCtl {
	c.labelCtx, c.groupCtx = "math", "math"
	return c
}

// mathChoices are options ids in context "math".
func mathChoices(ids ...string) []panelChoice {
	out := make([]panelChoice, len(ids))
	for i, id := range ids {
		out[i] = panelChoice{ctx: "math", id: id}
	}
	return out
}

// mathEnumCombo is a combo box for one of NVDA's math settings: values,
// labelled by choices, an unknown value showing the first (as
// _getEnumIndexFromConfigValue has it).
func mathEnumCombo[T comparable](group, label string, choices []panelChoice, values []T, def T, field func(m *preset.NVDAMathSettings) *T) panelCtl {
	return mathCtl(enumCombo(group, label, choices, values, def, func(s *preset.NVDASettings) *T { return field(&s.Math) }))
}

// mathCheck is a check box for one of NVDA's math settings.
func mathCheck(group, label string, field func(m *preset.NVDAMathSettings) *bool) panelCtl {
	return mathCtl(check(group, label, func(s *preset.NVDASettings) *bool { return field(&s.Math) }))
}

// mathLanguageNames are the math languages' names as the Language combo box
// shows them (LanguageInfo.description: getLanguageDescription, Windows'
// SLANGDISPLAYNAME as an English Windows has it; a region's "{lang}
// ({code})"), by code. Low confidence: Windows' names vary with its
// version.
var mathLanguageNames = map[string]string{
	"de": "German", "en-GB": "English (United Kingdom)", "en": "English", "es": "Spanish", "fi": "Finnish",
	"id": "Indonesian", "nb": "Norwegian Bokmål", "sv": "Swedish", "vi": "Vietnamese", "zh-TW": "Chinese (Traditional, Taiwan)",
}

// mathLanguageChoices are the Language combo box's options, in
// preset.NVDAMathLanguages' order.
var mathLanguageChoices = func() []panelChoice {
	var out []panelChoice
	for _, code := range preset.NVDAMathLanguages() {
		c := panelChoice{id: mathLanguageNames[code], raw: true}
		if len(code) > 2 {
			c.region = code
		}
		out = append(out, c)
	}
	return out
}()

// Labels the Math panel's controls look each other up by.
const (
	mathLanguageLabel = "Language:"
	mathStyleLabel    = "Speech style:"
)

// mathLanguageAt is the math language the Language combo box's option v
// is.
func mathLanguageAt(v int) string {
	langs := preset.NVDAMathLanguages()
	if v < 0 || v >= len(langs) {
		return langs[0]
	}
	return langs[v]
}

// mathStyleChoices are lang's speech styles as options: their names as they
// are (getSpeechStyles; "LiteralSpeak" isn't translated).
func mathStyleChoices(lang string) []panelChoice {
	var out []panelChoice
	for _, st := range preset.NVDAMathSpeechStyles(lang) {
		out = append(out, panelChoice{id: st, raw: true})
	}
	return out
}

// mathStyleIndex is the index of lang's speech style under s among its
// styles, 0 when it isn't one.
func mathStyleIndex(s preset.NVDASettings, lang string) int {
	return max(0, slices.Index(preset.NVDAMathSpeechStyles(lang), preset.NVDAMathSpeechStyleOf(s, lang)))
}

// mathPauseSlider is the Pause factor slider's position for pauseFactor pf
// (_getPauseFactorSliderValue).
func mathPauseSlider(pf int) int {
	if pf <= 0 {
		return 0
	}
	return max(0, min(14, int(math.Round(math.Log(float64(pf)/9.5)/math.Log(1.4)))))
}

// mathPauseFactor is pauseFactor for the Pause factor slider at position v
// (onSave).
func mathPauseFactor(v int) int {
	if v == 0 {
		return 0
	}
	return int(math.Round(9.5 * math.Pow(1.4, float64(v))))
}

// mathCtls are MathSettingsPanel's controls.
var mathCtls = []panelCtl{
	// Speech group.
	mathEnumCombo("Speech", "Impairment:", mathChoices("Learning disabilities", "Blindness", "Low vision"),
		[]preset.NVDAMathImpairment{preset.NVDAMathLearningDisability, preset.NVDAMathBlindness, preset.NVDAMathLowVision},
		preset.NVDAMathBlindness, func(m *preset.NVDAMathSettings) *preset.NVDAMathImpairment { return &m.Impairment }),
	// A language that isn't listed shows the first (languageIndex 0).
	// Choosing another reloads the speech styles (onLanguageChange): the
	// configured language's style when it is the configured one again,
	// else the first.
	mathCtl(panelCtl{kind: ctlCombo, group: "Speech", label: mathLanguageLabel, choices: mathLanguageChoices,
		get: func(s panelSettings) int {
			return max(0, slices.Index(preset.NVDAMathLanguages(), preset.NVDAMathLanguageOf(s.NVDASettings)))
		},
		set: func(s *panelSettings, v int) { s.Math.Language = mathLanguageAt(v) },
		changed: func(d *settingsPanel) {
			lang := mathLanguageAt(valueOf(d, mathLanguageLabel))
			v := 0
			if lang == preset.NVDAMathLanguageOf(d.base.NVDASettings) {
				v = mathStyleIndex(d.base.NVDASettings, lang)
			}
			d.vals[ctlIndex(d.ctls, mathStyleLabel)] = v
		}}),
	// DecimalSeparatorOption but Custom: Automatic, ".", ",".
	mathCtl(inertCombo("Speech", "Decimal separator for numbers:",
		[]panelChoice{{ctx: "math", id: "Automatic"}, {id: ".", raw: true}, {id: ",", raw: true}}, preset.NVDAMathDecimalSeparator)),
	// The styles of the language chosen; saved for the language saved
	// (updateConfigForSpeechStyle), which the Language combo box writes
	// first.
	mathCtl(panelCtl{kind: ctlCombo, group: "Speech", label: mathStyleLabel,
		choicesOf: func(d *settingsPanel) []panelChoice {
			return mathStyleChoices(mathLanguageAt(valueOf(d, mathLanguageLabel)))
		},
		get: func(s panelSettings) int {
			return mathStyleIndex(s.NVDASettings, preset.NVDAMathLanguageOf(s.NVDASettings))
		},
		set: func(s *panelSettings, v int) {
			lang := preset.NVDAMathLanguageOf(s.NVDASettings)
			if styles := preset.NVDAMathSpeechStyles(lang); v >= 0 && v < len(styles) {
				preset.SetNVDAMathSpeechStyle(&s.NVDASettings, lang, styles[v])
			}
		}}),
	mathEnumCombo("Speech", "Speech verbosity:", mathChoices("Terse", "Medium", "Verbose"),
		[]preset.NVDAMathVerbosity{preset.NVDAMathTerse, preset.NVDAMathMedium, preset.NVDAMathVerbose},
		preset.NVDAMathMedium, func(m *preset.NVDAMathSettings) *preset.NVDAMathVerbosity { return &m.Verbosity }),
	// mathRate's range in configSpec.
	mathCtl(panelCtl{kind: ctlSlider, group: "Speech", label: "Relative speech rate", min: 10, max: 100, page: 9,
		get: func(s panelSettings) int { return preset.NVDAMathRateOf(s.NVDASettings) },
		set: func(s *panelSettings, v int) { s.Math.MathRate = v }}),
	mathCtl(panelCtl{kind: ctlSlider, group: "Speech", label: "Pause factor", min: 0, max: 14, page: 1,
		get: func(s panelSettings) int { return mathPauseSlider(preset.NVDAMathPauseFactorOf(s.NVDASettings)) },
		set: func(s *panelSettings, v int) {
			s.Math.PauseFactor = mathPauseFactor(v)
			if s.Math.PauseFactor == 0 {
				s.Math.PauseFactor = preset.NVDAMathPauseFactorNone
			}
		}}),
	// Checked for any speechSound but None; saved as Beep or None.
	mathCtl(panelCtl{kind: ctlCheck, group: "Speech", label: "Beep at the beginning and end of math",
		get: func(s panelSettings) int {
			return boolInt(s.Math.SpeechSound != "" && s.Math.SpeechSound != preset.NVDAMathNoSound)
		},
		set: func(s *panelSettings, v int) {
			s.Math.SpeechSound = preset.NVDAMathNoSound
			if v == 1 {
				s.Math.SpeechSound = preset.NVDAMathBeep
			}
		}}),
	// ChemistryOption: AsCompound isn't offered.
	mathEnumCombo("Speech", "Chemical formulae:", mathChoices("Spell it out (H 2 O)", "Off (H sub 2 O)"),
		[]preset.NVDAMathChemistry{preset.NVDAMathSpellOut, preset.NVDAMathChemOff},
		preset.NVDAMathSpellOut, func(m *preset.NVDAMathSettings) *preset.NVDAMathChemistry { return &m.Chemistry }),
	// overview: Speak (off) or Describe overview (on).
	mathCtl(panelCtl{kind: ctlCombo, group: "Speech", label: "When entering an equation:", choices: mathChoices("Speak", "Describe overview"),
		get: func(s panelSettings) int { return boolInt(s.Math.Overview) },
		set: func(s *panelSettings, v int) { s.Math.Overview = v != 0 }}),
	// Navigation group.
	mathEnumCombo("Navigation", "Default navigation mode:", mathChoices("Enhanced", "Simple", "Character"),
		[]preset.NVDAMathNavMode{preset.NVDAMathEnhanced, preset.NVDAMathSimple, preset.NVDAMathCharacter},
		preset.NVDAMathEnhanced, func(m *preset.NVDAMathSettings) *preset.NVDAMathNavMode { return &m.NavMode }),
	// Shows resetOverview; writes resetNavMode and resetOverview.
	mathCtl(panelCtl{kind: ctlCheck, group: "Navigation", label: "Reset to the default navigation mode for each new equation",
		get: func(s panelSettings) int { return boolInt(s.Math.ResetOverview) },
		set: func(s *panelSettings, v int) { s.Math.ResetNavMode, s.Math.ResetOverview = v == 1, v == 1 }}),
	mathCheck("Navigation", "Automatically zoom out of two-dimensional notation",
		func(m *preset.NVDAMathSettings) *bool { return &m.AutoZoomOut }),
	mathEnumCombo("Navigation", "Navigation verbosity:", mathChoices("Terse", "Medium", "Verbose"),
		[]preset.NVDAMathVerbosity{preset.NVDAMathTerse, preset.NVDAMathMedium, preset.NVDAMathVerbose},
		preset.NVDAMathMedium, func(m *preset.NVDAMathSettings) *preset.NVDAMathVerbosity { return &m.NavVerbosity }),
	mathEnumCombo("Navigation", "Copy math as:", mathChoices("MathML", "LaTeX", "ASCIIMath", "Speech"),
		[]preset.NVDAMathCopyAs{preset.NVDAMathCopyMathML, preset.NVDAMathCopyLaTeX, preset.NVDAMathCopyASCIIMath, preset.NVDAMathCopySpeech},
		preset.NVDAMathCopyMathML, func(m *preset.NVDAMathSettings) *preset.NVDAMathCopyAs { return &m.CopyAs }),
	// Braille group: "Automatic ({name})", then the braille codes.
	mathCtl(inertCombo("Braille", "Output code:", func() []panelChoice {
		out := []panelChoice{{ctx: "math", id: "Automatic ({name})", brailleAuto: true}}
		for _, c := range preset.NVDAMathBrailleCodes() {
			out = append(out, panelChoice{id: c, raw: true})
		}
		return out
	}(), preset.NVDAMathBrailleCode)),
	mathCtl(inertCombo("Braille", "Highlight navigation focus with dots 7 and 8",
		mathChoices("Off", "First character", "Endpoints", "All"), preset.NVDAMathBrailleNavHighlight)),
	// Application support group.
	mathCtl(inertCheck("Application support", "Use native math support in Word and Outlook", preset.NVDAMathUseWordNativeMath)),
}
