package session

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/agenticcliorchestra/aclio-go-browser/nvdalocale"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// NVDA's settings dialog on one of its panels (globalCommands'
// activateGeneralSettingsDialog, NVDA+Control+G; onSpeechSettingsCommand,
// NVDA+Control+V; activateAudioSettingsDialog, NVDA+Control+U;
// activateMagnifierSettingsDialog, NVDA+Control+W;
// activateKeyboardSettingsDialog, NVDA+Control+K;
// activateMouseSettingsDialog, NVDA+Control+M;
// activateObjectPresentationDialog, NVDA+Control+O; activateBrowseModeDialog,
// NVDA+Control+B; activateDocumentFormattingDialog, NVDA+Control+D): a window
// of NVDA's own, in any mode with a document. NVDASettingsDialog opens on the
// panel with focus on its first control (MultiCategorySettingsDialog's
// setPostInitFocus = self.container.SetFocus), titled "NVDA Settings:
// Document Formatting (normal configuration)" (_getDialogTitle); the panel is
// a property page named by its title, described by its panelDescription
// (SettingsPanelAccessible), and each control in a group box (StaticBoxSizer)
// is in a grouping named by it. Keys go to the dialog while it is open, not
// the page, and NVDA speaks its controls as it speaks any object
// (preset.AnnounceNVDA). VoiceOver hears nothing of it.
//
// The panels' controls are gui/settingsDialogs.py's (GeneralSettingsPanel,
// SpeechSettingsPanel with the VoiceSettingsPanel it embeds,
// BrailleSettingsSubPanel (brailleCtls), AudioPanel,
// PrivacyAndSecuritySettingsPanel (see privacypanel.go), KeyboardSettingsPanel, MouseSettingsPanel, ReviewCursorPanel,
// ObjectPresentationPanel, BrowseModePanel, DocumentFormattingPanel,
// DocumentNavigationPanel, MathSettingsPanel (see mathpanel.go),
// TouchInteractionPanel, UwpOcrPanel, AdvancedPanel with the
// AdvancedPanelControls it holds), in their order,
// with their labels: those for settings preset.NVDASettings, the keyboard
// layout, the speech modes or the audio ducking and sound split state
// (audioState, which NVDA+Shift+D and NVDA+Alt+S cycle) or the braille
// mode, tether and automatic scroll rate (brailleConfig, which NVDA+Alt+T,
// NVDA+Control+T and NVDA+Alt+J / L change) have, and
// those for preset.NVDAInertSettings (Report tooltips, Small Caps, Cell
// borders, the General panel's, the Audio panel's output device, volume
// and awake time, the Braille panel's tables, …), which hold their value and are saved but
// change nothing said in a page. The Speech panel starts with its
// Synthesizer group (the synthesizer's description in a read-only edit, Enter
// there or its Change... button opening the Select Synthesizer dialog, see
// synthdialog.go) and the synthesizer's own settings, OneCore's (Voice, Rate,
// Rate boost, Pitch, Volume, Natural pause after punctuation; none with No
// speech): the synth settings ring's values, which they change at once, as
// NVDA's DriverSettingChanger does, Cancel loading them back from the
// configuration. Left out are the Advanced panel's other controls
// (the Microsoft UI Automation group's controls other than its Chromium
// combo box, …), and every control of the other categories (Vision,
// Magnifier, …), which the categories list still names (NVDA+Control+W
// opens the Magnifier panel with none). The Apply button is left
// out too. NVDA runs on a Windows without touch unless
// preset.NVDASettings.TouchScreen says otherwise (touchHandler.touchSupported):
// without one, Browse Mode's Touch navigation elements is disabled and the
// Touch Interaction category isn't listed (20 categories; 21 with it, after
// the Add-on Store). It runs as an installed copy, not in secure mode, with
// its update check: the General panel's controls are all enabled.
//
// Focus goes, with Tab, from the categories list ("&Categories:", a list
// view: its items say their place, "Speech 2 of 20") to the panel's
// controls, then OK and Cancel, then the list again. In the list the arrows,
// Home and End choose a category, whose panel the dialog shows
// (onCategoryChange; its title follows); Control+Tab and Control+Shift+Tab
// choose the next or previous one from anywhere (onCharHook), focus going
// into the panel when it wasn't on the list. A panel keeps its values while
// the dialog is open (catIdToInstanceMap). Space toggles a check box, the
// arrows choose a combo box's option and change a spin control's number
// (digits type one, replacing it as focus selects it: SelectOnFocusSpinCtrl)
// and a slider's (also PageUp, PageDown, Home and End: see sliderKey);
// in a check list box (CustomCheckListBox, its items check boxes) the arrows
// move between its items and Space toggles one. Alt with an access key goes
// to its control, toggling a check box only when no other control has that
// key; a shared key moves focus to the next control with it. Enter is OK
// (the dialog's default button): each panel shown is checked (isValid) and
// applied (not saved) as its onSave writes it, which is SetNVDASettings for those changed
// (and the keyboard layout and speech modes, as SetNVDAKeyboardLayout and
// SetNVDASpeechModes); Escape is Cancel, which drops them. Either way NVDA
// speaks the document's focus again, as the Elements List's Escape does.
//
// NVDA's speech dictionary dialogs run on the same machinery, a settingsPanel
// whose dict is set (see speechdictdialog.go), and its symbol pronunciation
// dialog, one whose symbols is set (see symbolsdialog.go), and its
// Configuration Profiles dialog, one whose profiles is set (see
// profilesdialog.go), and its Input Gestures dialog, one whose
// gestures is set (see gesturesdialog.go).

// settingsPanelKind is a category of NVDA's settings dialog, its place in
// the categories list (NVDASettingsDialog.categoryClasses, MathCAT and the
// add-on store there, not in secure mode; Touch Interaction only with a
// touch screen, see panelKinds).
type settingsPanelKind int

const (
	panelGeneral settingsPanelKind = iota
	panelSpeech
	panelBraille
	panelAudio
	panelPrivacy
	panelVision
	panelMagnifier
	panelKeyboard
	panelMouse
	panelReviewCursor
	panelInputComposition
	panelObjectPresentation
	panelBrowseMode
	panelDocumentFormatting
	panelDocumentNavigation
	panelRemote
	panelMath
	panelAddonStore
	panelTouch // only with a touch screen (panelKinds)
	panelWindowsOCR
	panelAdvanced
	panelCount // how many categories there are
)

// panelKinds are the categories d's list has, in its order: every one but
// Touch Interaction, which NVDASettingsDialog lists only where touch is
// supported (touchHandler.touchSupported, NVDASettings.TouchScreen).
func panelKinds(d *settingsPanel) []settingsPanelKind {
	var out []settingsPanelKind
	for kind := range panelCount {
		if kind == panelTouch && !d.base.TouchScreen {
			continue
		}
		out = append(out, kind)
	}
	return out
}

// The kinds of control a panel has.
type panelCtlKind int

const (
	ctlCheck     panelCtlKind = iota // wx.CheckBox
	ctlCombo                         // wx.Choice (and FeatureFlagCombo)
	ctlSpin                          // wx.SpinCtrl (SelectOnFocusSpinCtrl)
	ctlCheckList                     // CustomCheckListBox, its items check boxes
	ctlButton                        // wx.Button, which press presses
	ctlText                          // a read-only ExpandoTextCtrl, showing text
	ctlSlider                        // nvdaControls.EnhancedInputSlider (a wx.Slider)
	ctlEdit                          // a single-line wx.TextCtrl, which takes typing
	ctlReport                        // a report wx.ListCtrl (a speech dictionary dialog's entries)
	ctlRadioBox                      // a wx.RadioBox, focus on its chosen radio button
	ctlListBox                       // a wx.ListBox (the Configuration Profiles dialogs')
	ctlTreeView                      // a wx.TreeCtrl (the Input Gestures dialog's, see gesturesdialog.go)
)

// panelChoice is a combo box option or a check list box item: its message
// id, in context ctx. A FeatureFlagCombo's default option has dflt, the
// option whose behaviour the default has ("Default ({default})"). A
// language has its code lc, said after its name ("{desc}, {lc}"), the name
// Windows' (raw, not NVDA's message) unless NVDA names it itself
// (localesData). voiceDict is the voice's speech dictionary, named by its
// file ("Voice dictionary (%s)"). An option that is raw and has no lc is
// its id as it is ("."). A math language's region (Math panel) is its
// code, said after its name ("{lang} ({code})"); brailleAuto is the Math
// panel's "Automatic ({name})", named by the braille code NVDA's language
// stands for.
type panelChoice struct {
	ctx, id     string
	dflt        *panelChoice
	lc          string
	raw         bool
	voiceDict   bool
	region      string
	brailleAuto bool
	// autoTable is the Braille panel's "Automatic ({name})" table option
	// (brailleOutputTable, brailleInputTable), named by the table it stands
	// for in NVDA's language.
	autoTable int
	langName  bool // id is a language code, named in loc (languageName)
	// level is a heading level's touch label's {i} ("headings level {i}"), 0
	// for none.
	level int
}

// featureDefault is a FeatureFlagCombo's default option, behaving as the
// option ctx, id.
func featureDefault(ctx, id string) panelChoice {
	return panelChoice{id: "Default ({default})", dflt: &panelChoice{ctx: ctx, id: id}}
}

// panelSettings are the settings the panels read and write: NVDA's
// verbosity settings, its keyboard layout ("" is desktop), the speech
// modes NVDA+S cycles through (nil: all of them; excludedSpeechModes),
// whether NVDA starts after and during sign-in, its audio ducking mode,
// sound split state and the sound split states NVDA+Alt+S cycles through,
// OneCore's settings (the synth settings ring's values) and its braille
// mode, tether and automatic scroll rate.
type panelSettings struct {
	preset.NVDASettings
	layout      preset.NVDAKeyboardLayout
	speechModes []preset.NVDASpeechMode
	logon       logonSettings
	audio       audioState
	braille     brailleConfig
	ring        synthRing
}

// logonSettings are whether NVDA starts after sign-in and during sign-in
// (config.getStartAfterLogon and getStartOnLogonScreen; off, as NVDA's
// installer leaves them on a fresh install).
type logonSettings struct {
	afterLogon, onLogonScreen bool
}

// panelCtl is one of a panel's controls: its kind, its label (with the
// access key's "&"; in context labelCtx), the group box it is in ("" for
// none), its options (a combo box) or items (a check list box)
// or range (a spin control), how it reads its value from the settings (a
// check box: 1 checked; a combo box: the option's index; a spin control: the
// number; a check list box: a bit for each item checked) and writes it
// back, and when it is enabled (nil: always), from the dialog as it is now.
// A button has what pressing it does (press; nil for one opening a window
// that isn't simulated), and no setting; a read-only text box has the text
// it shows (text, a message id), no label and no setting; advanced is one
// of the Advanced panel's AdvancedPanelControls, which Restore defaults
// resets. A slider has a range (min, max) and the step PageUp and PageDown
// take (page). The Math panel's labels and group names are in context
// "math" (labelCtx, groupCtx); its Speech style combo box's options depend
// on the language chosen (choicesOf), and choosing another language
// changes them (changed, run as a combo box's option changes). An edit box
// holds text, which getText reads and setText writes (its get and set
// unused).
type panelCtl struct {
	kind      panelCtlKind
	label     string
	labelCtx  string
	group     string
	groupCtx  string
	choices   []panelChoice
	choicesOf func(d *settingsPanel) []panelChoice
	changed   func(d *settingsPanel)
	page      int
	min, max  int
	get       func(s panelSettings) int
	set       func(s *panelSettings, v int)
	enabled   func(d *settingsPanel) bool
	press     func(d *settingsPanel)
	text      string
	advanced  bool
	getText   func(s panelSettings) string
	setText   func(s *panelSettings, v string)
	// act is what a speech dictionary dialog's button does, giving the
	// result (see speechdictdialog.go); for the Speech panel's Change...
	// button, and its Synthesizer edit (Enter), opening the Select
	// Synthesizer dialog.
	act func(a *announcer, d *settingsPanel) string
	// labelSuffix follows the label's message (a driver setting's ":").
	labelSuffix string
	// textOf is a read-only text box's text in loc, when it isn't text's
	// message (the Synthesizer edit's synthesizer).
	textOf func(loc *nvdalocale.Locale, d *settingsPanel) string
	// shown, when set, says whether the control is there at all (a driver
	// setting the synthesizer has): one that isn't, Tab, its access key and
	// the window's objects don't reach.
	shown func(d *settingsPanel) bool
	// live: a driver setting, which applies as it changes
	// (DriverSettingChanger), not by OK (see applyLive).
	live bool
	// toggled, for a check box whose EVT_CHECKBOX acts at once (the
	// Privacy and Security panel's Make screen black), runs as Space or its
	// access key toggles it, its new value set: it speaks what NVDA says
	// and gives the result.
	toggled func(a *announcer, d *settingsPanel) string
}

// inert is a control of kind for k, one of preset.NVDAInertSettings, which
// holds its value and is saved but changes nothing said in a page.
func inert(kind panelCtlKind, group, label string, k preset.NVDAInertSetting) panelCtl {
	return panelCtl{kind: kind, group: group, label: label,
		get: func(s panelSettings) int { return preset.NVDAInertOf(s.NVDASettings, k) },
		set: func(s *panelSettings, v int) { preset.SetNVDAInert(&s.NVDASettings, k, v) },
	}
}

// inertCheck is a check box for k.
func inertCheck(group, label string, k preset.NVDAInertSetting) panelCtl {
	return inert(ctlCheck, group, label, k)
}

// inertCombo is a combo box for k, its options choices.
func inertCombo(group, label string, choices []panelChoice, k preset.NVDAInertSetting) panelCtl {
	c := inert(ctlCombo, group, label, k)
	c.choices = choices
	return c
}

// inertSpin is a spin control for k, from lo to hi.
func inertSpin(group, label string, lo, hi int, k preset.NVDAInertSetting) panelCtl {
	c := inert(ctlSpin, group, label, k)
	c.min, c.max = lo, hi
	return c
}

// panelButton is a button opening a window of NVDA's that isn't simulated.
func panelButton(group, label string) panelCtl {
	return panelCtl{kind: ctlButton, group: group, label: label,
		get: func(panelSettings) int { return 0 },
		set: func(*panelSettings, int) {}}
}

// check is a check box for a bool setting.
func check(group, label string, field func(s *preset.NVDASettings) *bool) panelCtl {
	return panelCtl{kind: ctlCheck, group: group, label: label,
		get: func(s panelSettings) int {
			if *field(&s.NVDASettings) {
				return 1
			}
			return 0
		},
		set: func(s *panelSettings, v int) { *field(&s.NVDASettings) = v == 1 },
	}
}

// enabledWith is c, enabled when on says so.
func enabledWith(c panelCtl, on func(d *settingsPanel) bool) panelCtl {
	c.enabled = on
	return c
}

// valueOf is the value of the shown panel's control labelled label.
func valueOf(d *settingsPanel, label string) int {
	return d.vals[ctlIndex(d.ctls, label)]
}

// tableHeaderValues are the Headers combo box's options' settings, in
// ReportTableHeaders' order.
var tableHeaderValues = []preset.NVDATableHeaders{preset.NVDATableHeadersOff, preset.NVDATableHeadersRowsAndColumns,
	preset.NVDATableHeadersRows, preset.NVDATableHeadersColumns}

// lineIndentationValues are the Line indentation reporting combo box's,
// in ReportLineIndentation's order.
var lineIndentationValues = []preset.NVDALineIndentation{preset.NVDAIndentationOff, preset.NVDAIndentationSpeech,
	preset.NVDAIndentationTones, preset.NVDAIndentationBoth}

// progressValues are the Progress bar output combo box's, in
// ObjectPresentationPanel.progressLabels' order.
var progressValues = []preset.NVDAProgressBarOutput{preset.NVDAProgressOff, preset.NVDAProgressSpeak,
	preset.NVDAProgressBeep, preset.NVDAProgressBoth}

// notSupportedValues are the "Report when switching to language is not
// supported" combo box's, in ReportNotSupportedLanguage's order.
var notSupportedValues = []preset.NVDANotSupportedReport{preset.NVDANotSupportedSpeech, preset.NVDANotSupportedBeep,
	preset.NVDANotSupportedOff}

// symbolLevelValues are the Punctuation/symbol level combo box's
// (CONFIGURABLE_SPEECH_SYMBOL_LEVELS).
var symbolLevelValues = []preset.NVDASymbolLevel{preset.NVDASymbolNone, preset.NVDASymbolSome,
	preset.NVDASymbolMost, preset.NVDASymbolAll}

// typingEchoValues are the Speak typed characters and words combo boxes'
// (TypingEcho).
var typingEchoValues = []preset.NVDATypingEcho{preset.NVDAEchoOff, preset.NVDAEchoEditControls, preset.NVDAEchoAlways}

// typingEchoChoices are their options.
var typingEchoChoices = []panelChoice{{id: "Off"}, {id: "Only in edit controls"}, {id: "Always"}}

// mouseTextUnitValues are the Text unit resolution combo box's
// (textInfos.MOUSE_TEXT_RESOLUTION_UNITS).
var mouseTextUnitValues = []preset.NVDAMouseTextUnit{preset.NVDAMouseCharacter, preset.NVDAMouseWord,
	preset.NVDAMouseLine, preset.NVDAMouseParagraph}

// enumCombo is a combo box choosing one of values, labelled by choices.
func enumCombo[T comparable](group, label string, choices []panelChoice, values []T, def T, field func(s *preset.NVDASettings) *T) panelCtl {
	return panelCtl{kind: ctlCombo, group: group, label: label, choices: choices,
		get: func(s panelSettings) int {
			v := *field(&s.NVDASettings)
			var zero T
			if v == zero {
				v = def
			}
			for i, x := range values {
				if x == v {
					return i
				}
			}
			return 0
		},
		set: func(s *panelSettings, v int) { *field(&s.NVDASettings) = values[v] },
	}
}

// speechModesLabel is the speech modes list's label.
const speechModesLabel = "&Modes available in the Cycle speech mode command:"

// repeatedSymbolsLabel is the "Count repeated symbols from" spin box's
// label (_appendRepeatedSymbolsThreshold).
const repeatedSymbolsLabel = "Count repeated symbols from (0 = off)"

// synthGroup is the Speech panel's Synthesizer group box.
const synthGroup = "Synthesizer"

// oneCoreShown reports whether the synthesizer has OneCore's settings: a
// driver setting's control is there while OneCore speaks (No speech has
// none: updateDriverSettings makes no control for it). eSpeak NG's own
// settings (Variant, Inflection, its voices) aren't simulated: OneCore's
// stand in for them (see synthdialog.go).
func oneCoreShown(d *settingsPanel) bool { return !synthSilent(d.nvda) }

// driverSetting is a control for one of OneCore's settings (VoiceSettingsPanel's
// _make…SettingControl), there while OneCore speaks, applying as it changes.
func driverSetting(c panelCtl) panelCtl {
	c.shown, c.live = oneCoreShown, true
	return c
}

// driverSlider is a numeric driver setting's EnhancedInputSlider, labelled
// "{displayNameWithAccelerator}:", 0 to 100, its line step minStep (1) and
// page largeStep (10).
func driverSlider(label string, field func(r *synthRing) *int) panelCtl {
	return driverSetting(panelCtl{kind: ctlSlider, label: label, labelSuffix: ":", min: 0, max: 100, page: 10,
		get: func(s panelSettings) int { return *field(&s.ring) },
		set: func(s *panelSettings, v int) { *field(&s.ring) = v }})
}

// driverCheck is a boolean driver setting's check box, labelled
// displayNameWithAccelerator (no colon); on is true unless inverted.
func driverCheck(label string, field func(r *synthRing) *bool, inverted bool) panelCtl {
	return driverSetting(panelCtl{kind: ctlCheck, label: label,
		get: func(s panelSettings) int { return boolInt(*field(&s.ring) != inverted) },
		set: func(s *panelSettings, v int) { *field(&s.ring) = (v == 1) != inverted }})
}

// speechCtls are SpeechSettingsPanel's controls: its Synthesizer group (a
// read-only ExpandoTextCtrl showing the synthesizer's description, Enter
// opening the Select Synthesizer dialog as its C&hange... button does), then
// those of the VoiceSettingsPanel it embeds, which its onSave saves: first
// the synthesizer's own settings (updateDriverSettings), OneCore's
// supportedSettings with prosody options and punctuation silence (a Windows
// 11 has UniversalApiContract 6): Voice, Rate, Rate boost, Pitch, Volume,
// Natural pause after punctuation; they are the driver's, the synth settings
// ring's values (see synthring.go), changed as their control changes.
var speechCtls = []panelCtl{
	{kind: ctlText, group: synthGroup, get: noGet, set: noSet,
		textOf: func(loc *nvdalocale.Locale, d *settingsPanel) string { return synthDescription(loc, d.shownSynth) }},
	{kind: ctlButton, group: synthGroup, label: "C&hange...", get: noGet, set: noSet},
	// availableVoices' displayNames, Windows' names, not NVDA's messages.
	driverSetting(panelCtl{kind: ctlCombo, label: "&Voice", labelSuffix: ":",
		choices: func() []panelChoice {
			var out []panelChoice
			for _, v := range ringVoices {
				out = append(out, panelChoice{id: v, raw: true})
			}
			return out
		}(),
		get: func(s panelSettings) int { return s.ring.voice },
		set: func(s *panelSettings, v int) { s.ring.voice = v }}),
	driverSlider("&Rate", func(r *synthRing) *int { return &r.rate }),
	driverCheck("Rate boos&t", func(r *synthRing) *bool { return &r.rateBoost }, false),
	driverSlider("&Pitch", func(r *synthRing) *int { return &r.pitch }),
	driverSlider("V&olume", func(r *synthRing) *int { return &r.volume }),
	driverCheck("Natural pause after punctuation", func(r *synthRing) *bool { return &r.noPunctuationPause }, true),
	check("", "Automatic language switching (when supported)", func(s *preset.NVDASettings) *bool { return &s.AutoLanguageSwitching }),
	check("", "Automatic dialect switching (when supported)", func(s *preset.NVDASettings) *bool { return &s.AutoDialectSwitching }),
	func() panelCtl {
		c := check("", "Report lan&guage changes while reading", func(s *preset.NVDASettings) *bool { return &s.ReportLanguage })
		c.labelCtx = "reportLanguage"
		return c
	}(),
	// Enabled with automatic language switching
	// (onAutoLanguageSwitchingChange).
	func() panelCtl {
		c := enumCombo("", "Report when switching to language is not s&upported by synthesizer", []panelChoice{
			{ctx: "reportLanguage", id: "Speech"}, {ctx: "reportLanguage", id: "Beep"}, {ctx: "reportLanguage", id: "Off"},
		}, notSupportedValues, preset.NVDANotSupportedSpeech, func(s *preset.NVDASettings) *preset.NVDANotSupportedReport { return &s.ReportNotSupportedLanguage })
		c.labelCtx = "reportLanguage"
		return enabledWith(c, func(d *settingsPanel) bool { return valueOf(d, "Automatic language switching (when supported)") == 1 })
	}(),
	enumCombo("", "Punctuation/symbol &level:", []panelChoice{
		{ctx: "symbolLevel", id: "none"}, {ctx: "symbolLevel", id: "some"}, {ctx: "symbolLevel", id: "most"}, {ctx: "symbolLevel", id: "all"},
	}, symbolLevelValues, preset.NVDASymbolSome, func(s *preset.NVDASettings) *preset.NVDASymbolLevel { return &s.SymbolLevel }),
	check("", "Trust voice's language when processing characters and symbols", func(s *preset.NVDASettings) *bool { return &s.TrustVoiceLanguage }),
	// A FeatureFlagCombo whose default behaviour is enabled: BoolFlag's
	// Default, Disabled and Enabled.
	{kind: ctlCombo, label: "Unicode normali&zation",
		choices: []panelChoice{featureDefault("", "Enabled"), {id: "Disabled"}, {id: "Enabled"}},
		get: func(s panelSettings) int {
			return cycleIndex(nvdaBoolFlagCycle, preset.NVDAUnicodeNormalization(s.NVDASettings), preset.NVDABoolFlagDefault)
		},
		set: func(s *panelSettings, v int) {
			preset.SetNVDAUnicodeNormalization(&s.NVDASettings, nvdaBoolFlagCycle[v])
		}},
	// SayAllReadingUnitFlag: "" is the default, a sentence.
	{kind: ctlCombo, label: "Say all reads by",
		choices: []panelChoice{featureDefault("sayAll", "Sentence where possible"), {ctx: "sayAll", id: "Sentence where possible"},
			{ctx: "sayAll", id: "Paragraph"}, {ctx: "sayAll", id: "Line"}},
		get: func(s panelSettings) int {
			return max(0, slices.Index([]preset.NVDASayAllUnit{"", preset.NVDASayAllSentence, preset.NVDASayAllParagraph, preset.NVDASayAllLine}, s.SayAllReadingUnit))
		},
		set: func(s *panelSettings, v int) {
			s.SayAllReadingUnit = []preset.NVDASayAllUnit{"", preset.NVDASayAllSentence, preset.NVDASayAllParagraph, preset.NVDASayAllLine}[v]
		}},
	// Enabled while normalization is (_onUnicodeNormalizationChange).
	enabledWith(check("", "Report '&Normalized' when navigating by character", func(s *preset.NVDASettings) *bool { return &s.ReportNormalizedForCharacterNavigation }),
		func(d *settingsPanel) bool { return valueOf(d, "Unicode normali&zation") != 1 }),
	// The symbol dictionaries a user sees: CLDR's alone.
	{kind: ctlCheckList, label: "E&xtra dictionaries for character and symbol processing:",
		choices: []panelChoice{{id: "Unicode Consortium data (including emoji)"}},
		get: func(s panelSettings) int {
			if s.CLDRSymbols {
				return 1
			}
			return 0
		},
		set: func(s *panelSettings, v int) { s.CLDRSymbols = v&1 != 0 }},
	// _appendRepeatedSymbolsThreshold: configSpec's range, 0 to 100. 0 is
	// NVDA's "off", the setting's NVDASymbolRepeatAnnounceOff (its 0 being
	// NVDA's default); 1 the panel refuses (speechInvalid).
	{kind: ctlSpin, label: repeatedSymbolsLabel, min: 0, max: 100,
		get: func(s panelSettings) int { return preset.NVDASymbolRepeatAnnounceThresholdOf(s.NVDASettings) },
		set: func(s *panelSettings, v int) {
			if v == 0 {
				v = preset.NVDASymbolRepeatAnnounceOff
			}
			s.SymbolRepeatAnnounceThreshold = v
		}},
	check("", "&Delayed descriptions for characters on cursor movement", func(s *preset.NVDASettings) *bool { return &s.DelayedCharacterDescriptions }),
	// The speech dictionaries a user sees (listAvailableSpeechDictDefinitions
	// for display, the temporary and builtin ones being mandatory, hidden),
	// sorted by name: the default dictionary, then the voice's, named by its
	// file (OneCore's, for the voice the synth settings ring has). Those
	// checked are speech.speechDictionaries (onSave), the ones NVDA applies.
	{kind: ctlCheckList, label: "Sp&eech dictionaries:",
		choices: []panelChoice{{id: "Default Dictionary"}, {id: "Voice dictionary (%s)", voiceDict: true}},
		get: func(s panelSettings) int {
			v := 0
			if s.UseDefaultDictionary {
				v |= 1
			}
			if s.UseVoiceDictionary {
				v |= 2
			}
			return v
		},
		set: func(s *panelSettings, v int) { s.UseDefaultDictionary, s.UseVoiceDictionary = v&1 != 0, v&2 != 0 }},
	// capPitchChange's range in configSpec (OneCore's section). Kept with
	// the inert settings, but a spelled capital is spoken at it (capItems).
	inertSpin("", "Capital pitch change percentage", -100, 100, preset.NVDACapPitchChange),
	check("", "Say &cap before capitals", func(s *preset.NVDASettings) *bool { return &s.SayCapForCapitals }),
	check("", "&Beep for capitals", func(s *preset.NVDASettings) *bool { return &s.BeepForCapitals }),
	inertCheck("", "Use &spelling functionality if supported", preset.NVDAUseSpellingFunctionality),
	{kind: ctlSpin, label: "Speak selected &text if it has fewer characters than", min: 1, max: 10000,
		get: func(s panelSettings) int { return preset.NVDAMaxSelectionReportingLengthOf(s.NVDASettings) },
		set: func(s *panelSettings, v int) { s.MaxSelectionReportingLength = v }},
	// speech.SpeechMode, in its order: those checked are the ones NVDA+S
	// cycles through.
	{kind: ctlCheckList, label: speechModesLabel,
		choices: []panelChoice{{ctx: "speechModes", id: "off"}, {ctx: "speechModes", id: "beeps"}, {ctx: "speechModes", id: "talk"}, {ctx: "speechModes", id: "on-demand"}},
		get: func(s panelSettings) int {
			modes := s.speechModes
			if modes == nil {
				modes = preset.NVDASpeechModes()
			}
			v := 0
			for i, m := range preset.NVDASpeechModes() {
				if slices.Contains(modes, m) {
					v |= 1 << i
				}
			}
			return v
		},
		set: func(s *panelSettings, v int) {
			modes := []preset.NVDASpeechMode{}
			for i, m := range preset.NVDASpeechModes() {
				if v&(1<<i) != 0 {
					modes = append(modes, m)
				}
			}
			if len(modes) == len(preset.NVDASpeechModes()) {
				modes = nil
			}
			s.speechModes = modes
		}},
}

// soundSplitModesLabel is the Audio panel's sound split modes list's label.
const soundSplitModesLabel = "&Modes available in the 'Cycle sound split mode' command:"

// modifierKeysLabel is the Keyboard panel's NVDA modifier keys list's label.
const modifierKeysLabel = "&Select NVDA Modifier Keys"

// soundSplitChoices are SoundSplitState's display strings, as the Audio
// panel's combo box and check list have them.
var soundSplitChoices = func() []panelChoice {
	var out []panelChoice
	for _, s := range soundSplitStates {
		out = append(out, panelChoice{ctx: s[0], id: s[1]})
	}
	return out
}()

// brailleCtls are the Braille panel's controls (BrailleSettingsPanel's,
// then those of the BrailleSettingsSubPanel it embeds), in its order. First
// its "Braille display" group: a read-only ExpandoTextCtrl showing the
// display (getCurrentAutoDisplayDescription, the display being auto:
// "Automatic"; the simulated display has no driver of NVDA's to name), Enter
// there opening the Select Braille Display dialog as its "C&hange..." button
// does (_enterTriggersOnChangeDisplay, onChangeDisplay; not simulated).
// Then "Output table" and "Input table" ("Automatic ({name})", named by the
// table getDefaultTableForCurLang gives NVDA's language, then the tables,
// inert: the simulated display shows print characters, and its braille
// keyboard reads UEB grade 1), "Braille mode" (BrailleMode's display
// strings: braille.mode, which NVDA+Alt+T toggles), and the follow cursors
// group (a group box with no label), which is disabled with the braille
// mode on speech output as the dialog's mode is (_onModeChange:
// followCursorGroupBox.Enable(not sel)): "Expand to computer braille for
// the word at the cursor" (inert), "Show cursor", "Blink cursor" (inert;
// enabled with Show cursor checked) and "Cursor blink rate (ms)" (inert, a
// spin control, 200 to 2000; enabled with Show cursor and Blink cursor
// checked, onShowCursorChange, onBlinkCursorChange), the "Cursor shape for
// focus" and "for review" combo boxes (CURSOR_SHAPES' labels; enabled with
// Show cursor checked), the "Show messages" combo box (ShowMessages'
// display strings), "Message timeout (sec)" spin control (configSpec's
// range, 1 to 20; enabled with Use timeout chosen, onShowMessagesChange:
// Enable(sel == 1)), "Tether Braille" (TetherTo's display strings:
// braille.tetherTo, which NVDA+Control+T cycles), "Move system caret when
// routing review cursor" (a FeatureFlagCombo whose default behaviour is
// Never, disabled with the dialog's tether to focus, onTetherToChange),
// "Read by paragraph", "Paragraph start marker" (ParagraphStartMarker's
// display strings, enabled with Read by paragraph checked,
// onReadByParagraphChange), "Focus context presentation"
// (focusContextPresentations' labels), "Show selection" (a
// FeatureFlagCombo, default Enabled), "Formatting display" (a
// FeatureFlagCombo, FontFormattingBrailleModeFlag's "Liblouis" and "Tags",
// default Liblouis), "Speak character when routing cursor
// in text" and "Speak when navigating by line or paragraph". After the
// group, "Text wrap" (a FeatureFlagCombo, BrailleTextWrapFlag's "Off",
// "Show mark when words are cut", "At word boundaries" and "At word or
// syllable boundaries", default At word boundaries), "Unicode
// normalization" (a FeatureFlagCombo, default Disabled), "Interrupt
// speech while scrolling" (one whose default is Enabled), "Automatic
// scroll rate" (an EnhancedInputSlider, 0 to 100, page 10: braille.
// autoScrollRate as a percentage of its range, which NVDA+Alt+J and
// NVDA+Alt+L change) and "Use Chinese word segmentation" (inert), always
// enabled: they are added to the panel, not the group, so the speech output
// mode leaves them enabled. The braille display driver's own settings
// (updateDriverSettings) are none: no driver of NVDA's is loaded.
var brailleCtls = []panelCtl{
	{kind: ctlText, group: brailleDisplayGroup, get: noGet, set: noSet, act: changeBrailleDisplay,
		textOf: func(loc *nvdalocale.Locale, _ *settingsPanel) string { return nvdalocale.T(loc, "", "Automatic") }},
	{kind: ctlButton, group: brailleDisplayGroup, label: "C&hange...", get: noGet, set: noSet, act: changeBrailleDisplay},
	inertCombo("", "&Output table:", brailleTableChoices(true), preset.NVDABrailleTranslationTable),
	inertCombo("", "&Input table:", brailleTableChoices(false), preset.NVDABrailleInputTable),
	// BrailleMode: follow cursors, display speech output.
	{kind: ctlCombo, label: brailleModeLabel, choices: []panelChoice{{id: "follow cursors"}, {id: "display speech output"}},
		get: func(s panelSettings) int { return boolInt(s.braille.speechOutput) },
		set: func(s *panelSettings, v int) { s.braille.speechOutput = v == 1 }},
	enabledWith(inertCheck("", "E&xpand to computer braille for the word at the cursor", preset.NVDABrailleExpandAtCursor),
		brailleFollowCursors),
	enabledWith(check("", "&Show cursor",
		func(s *preset.NVDASettings) *bool { return &s.BrailleShowCursor }), brailleFollowCursors),
	enabledWith(inertCheck("", "Blink cursor", preset.NVDABrailleCursorBlink), brailleShowsCursor),
	// A SelectOnFocusSpinCtrl, cursorBlinkRate's range in configSpec.
	enabledWith(inertSpin("", "Cursor blink rate (ms)", 200, 2000, preset.NVDABrailleCursorBlinkRate),
		func(d *settingsPanel) bool { return brailleShowsCursor(d) && valueOf(d, "Blink cursor") == 1 }),
	enabledWith(brailleShapeCombo("Cursor shape for &focus:", func(s *preset.NVDASettings) *int { return &s.BrailleCursorShapeFocus },
		preset.NVDABrailleCursorShapeFocusOf), brailleShowsCursor),
	enabledWith(brailleShapeCombo("Cursor shape for &review:", func(s *preset.NVDASettings) *int { return &s.BrailleCursorShapeReview },
		preset.NVDABrailleCursorShapeReviewOf), brailleShowsCursor),
	enabledWith(enumCombo("", "Show messages",
		[]panelChoice{{id: "Disabled"}, {id: "Use timeout"}, {id: "Show indefinitely"}},
		preset.NVDABrailleShowMessagesValues, preset.NVDABrailleMessagesUseTimeout,
		func(s *preset.NVDASettings) *preset.NVDABrailleShowMessages { return &s.BrailleShowMessages }),
		brailleFollowCursors),
	enabledWith(panelCtl{kind: ctlSpin, label: "Message &timeout (sec)", min: 1, max: 20,
		get: func(s panelSettings) int { return preset.NVDABrailleMessageTimeoutOf(s.NVDASettings) },
		set: func(s *panelSettings, v int) { s.BrailleMessageTimeout = v }},
		func(d *settingsPanel) bool { return brailleFollowCursors(d) && valueOf(d, "Show messages") == 1 }),
	// TetherTo: automatically, to focus, to review.
	enabledWith(panelCtl{kind: ctlCombo, label: brailleTetherLabel,
		choices: []panelChoice{{id: "automatically"}, {id: "to focus"}, {id: "to review"}},
		get:     func(s panelSettings) int { return int(s.braille.tether) },
		set:     func(s *panelSettings, v int) { s.braille.tether = brailleTether(v) }}, brailleFollowCursors),
	// ReviewRoutingMovesSystemCaretFlag's Default, Never, Only when
	// tethered automatically and Always.
	enabledWith(enumCombo("", "Move system caret when ro&uting review cursor",
		[]panelChoice{featureDefault("", "Never"), {id: "Never"}, {id: "Only when tethered automatically"}, {id: "Always"}},
		preset.NVDAReviewRoutingValues, preset.NVDAReviewRoutingDefault,
		func(s *preset.NVDASettings) *preset.NVDAReviewRouting { return &s.BrailleReviewRoutingMovesSystemCaret }),
		func(d *settingsPanel) bool {
			return brailleFollowCursors(d) && brailleTether(valueOf(d, brailleTetherLabel)) != tetherFocus
		}),
	enabledWith(check("", "Read by &paragraph",
		func(s *preset.NVDASettings) *bool { return &s.BrailleReadByParagraph }), brailleFollowCursors),
	enabledWith(enumCombo("", "Paragraph start marker:",
		func() []panelChoice {
			var out []panelChoice
			for _, l := range preset.NVDAParagraphStartMarkerLabels {
				out = append(out, panelChoice{ctx: "paragraphMarker", id: l})
			}
			return out
		}(),
		preset.NVDAParagraphStartMarkers, "",
		func(s *preset.NVDASettings) *string { return &s.BrailleParagraphStartMarker }),
		func(d *settingsPanel) bool { return brailleFollowCursors(d) && valueOf(d, "Read by &paragraph") == 1 }),
	enabledWith(enumCombo("", "Focus context presentation:",
		func() []panelChoice {
			var out []panelChoice
			for _, l := range preset.NVDABrailleFocusContextLabels {
				out = append(out, panelChoice{id: l})
			}
			return out
		}(),
		preset.NVDABrailleFocusContextValues, preset.NVDABrailleContextChanged,
		func(s *preset.NVDASettings) *preset.NVDABrailleFocusContext {
			return &s.BrailleFocusContextPresentation
		}),
		brailleFollowCursors),
	// BoolFlag's Default, Disabled and Enabled.
	enabledWith(panelCtl{kind: ctlCombo, label: "Show se&lection",
		choices: []panelChoice{featureDefault("", "Enabled"), {id: "Disabled"}, {id: "Enabled"}},
		get: func(s panelSettings) int {
			return cycleIndex(nvdaBoolFlagCycle, s.BrailleShowSelection, preset.NVDABoolFlagDefault)
		},
		set: func(s *panelSettings, v int) { s.BrailleShowSelection = nvdaBoolFlagCycle[v] }}, brailleFollowCursors),
	// FontFormattingBrailleModeFlag's Default, Liblouis and Tags.
	enabledWith(enumCombo("", "Formatting &display",
		[]panelChoice{featureDefault("", preset.NVDAFontFormattingLabels[1]), {id: preset.NVDAFontFormattingLabels[1]}, {id: preset.NVDAFontFormattingLabels[2]}},
		preset.NVDAFontFormattingValues, preset.NVDAFontFormattingDefault,
		func(s *preset.NVDASettings) *preset.NVDAFontFormattingDisplay { return &s.BrailleFontFormattingDisplay }),
		brailleFollowCursors),
	enabledWith(check("", "Spea&k character when routing cursor in text",
		func(s *preset.NVDASettings) *bool { return &s.BrailleSpeakOnRouting }), brailleFollowCursors),
	enabledWith(check("", "Speak when navigating by &line or paragraph",
		func(s *preset.NVDASettings) *bool { return &s.BrailleSpeakOnNavigatingByUnit }), brailleFollowCursors),
	// BrailleTextWrapFlag's Default, Off, Show mark when words are cut, At
	// word boundaries and At word or syllable boundaries.
	enumCombo("", "Text &wrap", brailleTextWrapChoices, preset.NVDABrailleTextWrapValues, preset.NVDABrailleTextWrapDefault,
		func(s *preset.NVDASettings) *preset.NVDABrailleTextWrap { return &s.BrailleTextWrap }),
	{kind: ctlCombo, label: "Unicode normali&zation",
		choices: []panelChoice{featureDefault("", "Disabled"), {id: "Disabled"}, {id: "Enabled"}},
		get: func(s panelSettings) int {
			return cycleIndex(nvdaBoolFlagCycle, s.BrailleUnicodeNormalization, preset.NVDABoolFlagDefault)
		},
		set: func(s *panelSettings, v int) { s.BrailleUnicodeNormalization = nvdaBoolFlagCycle[v] }},
	{kind: ctlCombo, label: "I&nterrupt speech while scrolling",
		choices: []panelChoice{featureDefault("", "Enabled"), {id: "Disabled"}, {id: "Enabled"}},
		get: func(s panelSettings) int {
			return cycleIndex(nvdaBoolFlagCycle, s.BrailleInterruptSpeechWhileScrolling, preset.NVDABoolFlagDefault)
		},
		set: func(s *panelSettings, v int) { s.BrailleInterruptSpeechWhileScrolling = nvdaBoolFlagCycle[v] }},
	// valueToPercentage("braille", "autoScrollRate"), 1 to 20; OK writes
	// percentageToValue's (saving it when moved).
	{kind: ctlSlider, label: "Auto&matic scroll rate", min: 0, max: 100, page: 10,
		get: func(s panelSettings) int { return brailleScrollPercent(s.braille.autoScrollRate()) },
		set: func(s *panelSettings, v int) { s.braille.scrollRate = brailleScrollRateOf(v) }},
	inertCheck("", "Use &Chinese word segmentation", preset.NVDAUseChineseWordSegmentation),
}

// brailleTextWrapChoices are the Braille panel's "Text wrap" combo box's
// choices: BrailleTextWrapFlag's display strings (pgettext context "braille
// text wrap"), after Default (At word boundaries).
var brailleTextWrapChoices = func() []panelChoice {
	ctx := preset.NVDABrailleTextWrapContext
	out := []panelChoice{featureDefault(ctx, preset.NVDABrailleTextWrapLabels[3])}
	for _, l := range preset.NVDABrailleTextWrapLabels[1:] {
		out = append(out, panelChoice{ctx: ctx, id: l})
	}
	return out
}()

// brailleShapeCombo is one of the Braille panel's cursor shape combo
// boxes, labelled label, for the shape field (of, its value with 0 as
// NVDA's default): CURSOR_SHAPES' labels, a shape not among them shown with no selection and no value
// (SetSelection never runs; OK saves it as cursorShapes[-1], All dots).
func brailleShapeCombo(label string, field func(s *preset.NVDASettings) *int, of func(preset.NVDASettings) int) panelCtl {
	var choices []panelChoice
	for _, c := range preset.NVDABrailleCursorShapes {
		choices = append(choices, panelChoice{id: c.Label})
	}
	return panelCtl{kind: ctlCombo, label: label, choices: choices,
		get: func(s panelSettings) int {
			v := of(s.NVDASettings)
			for i, c := range preset.NVDABrailleCursorShapes {
				if c.Shape == v {
					return i
				}
			}
			return -1 // no selection: NVDA's SetSelection never ran
		},
		set: func(s *panelSettings, v int) {
			if v < 0 {
				v = len(preset.NVDABrailleCursorShapes) - 1 // cursorShapes[-1]
			}
			*field(&s.NVDASettings) = preset.NVDABrailleCursorShapes[v].Shape
		}}
}

// brailleShowsCursor reports whether the Braille panel's cursor shape combo
// boxes are enabled: the follow cursors group enabled, Show cursor checked.
func brailleShowsCursor(d *settingsPanel) bool {
	return brailleFollowCursors(d) && valueOf(d, "&Show cursor") == 1
}

// brailleFollowCursors reports whether the Braille panel's follow cursors
// group is enabled: its Braille mode combo box on follow cursors
// (_onModeChange), whatever the mode is now.
func brailleFollowCursors(d *settingsPanel) bool {
	return valueOf(d, brailleModeLabel) == 0
}

// The Braille panel's labels its enable rules read.
const (
	brailleDisplayGroup = "Braille display"
	brailleModeLabel    = "Braille mode:"
	brailleTetherLabel  = "Tether B&raille:"
)

// brailleTableChoices are the Braille panel's Output table (output) or
// Input table options: "Automatic ({name})", named by the table
// "Automatic" stands for in NVDA's language, then the tables
// (preset.NVDABrailleTables), named by their display names.
func brailleTableChoices(output bool) []panelChoice {
	auto := panelChoice{id: "Automatic ({name})", autoTable: brailleInputTable}
	if output {
		auto.autoTable = brailleOutputTable
	}
	out := []panelChoice{auto}
	for _, t := range preset.NVDABrailleTables(output) {
		out = append(out, panelChoice{id: t.Name})
	}
	return out
}

// The kinds of table an "Automatic ({name})" option stands for
// (panelChoice's autoTable).
const (
	brailleOutputTable = 1
	brailleInputTable  = 2
)

// changeBrailleDisplay is the Braille panel's Change... button, and Enter
// in its Braille display text (_enterTriggersOnChangeDisplay): it opens
// NVDA's Select Braille Display dialog (onChangeDisplay), which the
// simulation doesn't have.
func changeBrailleDisplay(*announcer, *settingsPanel) string {
	return "NVDA's Braille settings: Change... (as Enter in the Braille display text) opens NVDA's Select Braille Display dialog, which the simulation doesn't have: nothing happened, focus is where it was."
}

// audioCtls are AudioPanel's controls. NVDA runs as an installed copy, with
// audio ducking supported and Windows' audio components there: all are
// enabled but the sound volume slider while it follows the voice's
// (_onSoundVolChange). The output devices are getOutputDevices'
// (includeDefault): the default one, the machine's own devices not being
// known here.
var audioCtls = []panelCtl{
	inertCombo("", "Audio output &device:", []panelChoice{{id: "Default output device"}}, preset.NVDAAudioOutputDevice),
	// AudioDuckingMode's display strings: the mode NVDA+Shift+D cycles.
	{kind: ctlCombo, label: "Audio d&ucking mode:",
		choices: func() []panelChoice {
			var out []panelChoice
			for _, m := range duckingModes {
				out = append(out, panelChoice{id: m})
			}
			return out
		}(),
		get: func(s panelSettings) int { return s.audio.ducking },
		set: func(s *panelSettings, v int) { s.audio.ducking = v }},
	inertCheck("", "Volume of NVDA sounds follows voice volume", preset.NVDASoundVolumeFollowsVoice),
	// An EnhancedInputSlider, 0 to 100 (soundVolume's range in configSpec);
	// wx.Slider's page, a tenth of it.
	enabledWith(func() panelCtl {
		c := inert(ctlSlider, "", "Volume of NVDA sounds", preset.NVDASoundVolume)
		c.min, c.max, c.page = 0, 100, 10
		return c
	}(), func(d *settingsPanel) bool { return valueOf(d, "Volume of NVDA sounds follows voice volume") == 0 }),
	// Every SoundSplitState: the state NVDA+Alt+S cycles.
	{kind: ctlCombo, label: "&Sound split mode:", choices: soundSplitChoices,
		get: func(s panelSettings) int { return s.audio.soundSplit },
		set: func(s *panelSettings, v int) { s.audio.soundSplit = v }},
	// The states NVDA+Alt+S cycles through (includedSoundSplitModes).
	{kind: ctlCheckList, label: soundSplitModesLabel, choices: soundSplitChoices,
		get: func(s panelSettings) int { return soundSplitModesOf(s.audio) },
		set: func(s *panelSettings, v int) { setSoundSplitModes(&s.audio, v) }},
	// A SelectOnFocusSpinCtrl, audioAwakeTime's range in configSpec.
	inertSpin("", "Time to &keep audio device awake after speech (seconds)", 0, 3600, preset.NVDAAudioAwakeTime),
}

// keyboardCtls are KeyboardSettingsPanel's controls.
var keyboardCtls = []panelCtl{
	// KeyboardInputGesture.LAYOUTS, sorted by name.
	{kind: ctlCombo, label: "&Keyboard layout:", choices: []panelChoice{{id: "desktop"}, {id: "laptop"}},
		get: func(s panelSettings) int {
			if s.layout == preset.NVDAKeyboardLaptop {
				return 1
			}
			return 0
		},
		set: func(s *panelSettings, v int) {
			s.layout = []preset.NVDAKeyboardLayout{preset.NVDAKeyboardDesktop, preset.NVDAKeyboardLaptop}[v]
		}},
	// NVDAKey: Caps Lock, numpad Insert, extended Insert, their bits in
	// NVDAModifierKeys. onSave writes the sum of the checked ones; isValid
	// refuses none (keyboardInvalid).
	{kind: ctlCheckList, label: modifierKeysLabel,
		choices: []panelChoice{{id: "caps lock"}, {id: "numpad insert"}, {id: "insert"}},
		get: func(s panelSettings) int {
			v := 0
			for i, on := range []bool{s.CapsLockNVDAKey, s.NumpadInsertNVDAKey, s.InsertNVDAKey} {
				if on {
					v |= 1 << i
				}
			}
			return v
		},
		set: func(s *panelSettings, v int) {
			s.CapsLockNVDAKey, s.NumpadInsertNVDAKey, s.InsertNVDAKey = v&1 != 0, v&2 != 0, v&4 != 0
		}},
	enumCombo("", "Speak typed &characters:", typingEchoChoices, typingEchoValues, preset.NVDAEchoEditControls,
		func(s *preset.NVDASettings) *preset.NVDATypingEcho { return &s.SpeakTypedCharacters }),
	enumCombo("", "Speak typed &words:", typingEchoChoices, typingEchoValues, preset.NVDAEchoOff,
		func(s *preset.NVDASettings) *preset.NVDATypingEcho { return &s.SpeakTypedWords }),
	check("", "Speech &interrupt for typed characters", func(s *preset.NVDASettings) *bool { return &s.SpeechInterruptForCharacters }),
	check("", "Speech i&nterrupt for Enter key", func(s *preset.NVDASettings) *bool { return &s.SpeechInterruptForEnter }),
	check("", "Allow skim &reading in Say All", func(s *preset.NVDASettings) *bool { return &s.AllowSkimReadingInSayAll }),
	check("", "&Beep if typing lowercase letters when caps lock is on", func(s *preset.NVDASettings) *bool { return &s.BeepForLowercaseWithCapsLock }),
	check("", "Speak c&ommand keys", func(s *preset.NVDASettings) *bool { return &s.SpeakCommandKeys }),
	// Disabled with spelling errors not reported (reportSpellingErrors2
	// off), as the panel is made.
	enabledWith(check("", "Play sound for &spelling errors while typing", func(s *preset.NVDASettings) *bool { return &s.AlertForSpellingErrors }),
		func(d *settingsPanel) bool { return d.base.ReportSpellingErrors }),
	inertCheck("", "Handle keys from other &applications", preset.NVDAHandleInjectedKeys),
	// multiPressTimeout's range in configSpec.
	inertSpin("", "&Multiple key press timeout (ms):", 100, 20000, preset.NVDAMultiPressTimeout),
}

// mouseCtls are MouseSettingsPanel's controls.
var mouseCtls = []panelCtl{
	check("", "Report mouse &shape changes", func(s *preset.NVDASettings) *bool { return &s.ReportMouseShapeChanges }),
	check("", "Enable mouse &tracking", func(s *preset.NVDASettings) *bool { return &s.MouseTracking }),
	enumCombo("", "Text &unit resolution:", []panelChoice{{id: "character"}, {id: "word"}, {id: "line"}, {id: "paragraph"}},
		mouseTextUnitValues, preset.NVDAMouseParagraph, func(s *preset.NVDASettings) *preset.NVDAMouseTextUnit { return &s.MouseTextUnit }),
	check("", "Report &object when mouse enters it", func(s *preset.NVDASettings) *bool { return &s.ReportObjectRoleOnMouseEnter }),
	check("", "&Play audio coordinates when mouse moves", func(s *preset.NVDASettings) *bool { return &s.AudioCoordinatesOnMouseMove }),
	check("", "&Brightness controls audio coordinates volume", func(s *preset.NVDASettings) *bool { return &s.AudioCoordinatesDetectBrightness }),
	inertCheck("", "Ignore mouse input from other &applications", preset.NVDAIgnoreInjectedMouseInput),
}

// reviewCursorCtls are ReviewCursorPanel's controls.
var reviewCursorCtls = []panelCtl{
	check("", "Follow system &focus", func(s *preset.NVDASettings) *bool { return &s.FollowFocus }),
	check("", "Follow System &Caret", func(s *preset.NVDASettings) *bool { return &s.FollowCaret }),
	check("", "Follow &mouse cursor", func(s *preset.NVDASettings) *bool { return &s.FollowMouse }),
	check("", "&Simple review mode", func(s *preset.NVDASettings) *bool { return &s.SimpleReviewMode }),
}

// inputCompositionCtls are InputCompositionPanel's controls, its five
// check boxes ([inputComposition]; see ime.go).
var inputCompositionCtls = []panelCtl{
	check("", "Automatically report all available &candidates", func(s *preset.NVDASettings) *bool { return &s.AutoReportAllCandidates }),
	check("", "Announce &selected candidate", func(s *preset.NVDASettings) *bool { return &s.AnnounceSelectedCandidate }),
	check("", "Always include short character &description when announcing candidates", func(s *preset.NVDASettings) *bool {
		return &s.AlwaysIncludeShortCharacterDescriptionInCandidateName
	}),
	check("", "Report changes to the &reading string", func(s *preset.NVDASettings) *bool { return &s.ReportReadingStringChanges }),
	check("", "Report changes to the &composition string", func(s *preset.NVDASettings) *bool { return &s.ReportCompositionStringChanges }),
}

// documentNavigationCtls are DocumentNavigationPanel's controls.
var documentNavigationCtls = []panelCtl{
	// ParagraphNavigationFlag, whose default behaviour is the
	// application's.
	{kind: ctlCombo, label: "&Paragraph style:",
		choices: []panelChoice{featureDefault("", "Handled by application"), {id: "Handled by application"},
			{id: "Single line break"}, {id: "Multi line break"}},
		get: func(s panelSettings) int {
			switch s.ParagraphStyle {
			case preset.NVDAParagraphSingleLineBreak:
				return 2
			case preset.NVDAParagraphMultiLineBreak:
				return 3
			}
			return 0
		},
		set: func(s *panelSettings, v int) {
			s.ParagraphStyle = []preset.NVDAParagraphStyle{preset.NVDAParagraphApplication, preset.NVDAParagraphApplication,
				preset.NVDAParagraphSingleLineBreak, preset.NVDAParagraphMultiLineBreak}[v]
		}},
	// WordNavigationUnitFlag, whose default behaviour is Auto.
	inertCombo("", "&Word Segmentation Standard:", []panelChoice{featureDefault("", "Automatic"), {id: "Automatic"},
		{id: "Chinese"}, {id: "Unicode (ICU)"}, {id: "Legacy (Uniscribe)"}}, preset.NVDAWordSegmentationStandard),
}

// documentFormattingCtls are DocumentFormattingPanel's controls.
var documentFormattingCtls = []panelCtl{
	check("Font", "&Font name", func(s *preset.NVDASettings) *bool { return &s.ReportFontName }),
	check("Font", "Font &size", func(s *preset.NVDASettings) *bool { return &s.ReportFontSize }),
	// fontAttributeReporting is OutputMode's flags; ReportFontAttributes is
	// its speech, the braille bit kept beside it.
	{kind: ctlCombo, group: "Font", label: "Font attrib&utes",
		choices: []panelChoice{{id: "Off"}, {id: "Speech"}, {id: "Braille"}, {id: "Speech and braille"}},
		get:     func(s panelSettings) int { return preset.NVDAFontAttributeReporting(s.NVDASettings) },
		set:     func(s *panelSettings, v int) { preset.SetNVDAFontAttributeReporting(&s.NVDASettings, v) },
	},
	check("Font", "Su&perscripts and subscripts", func(s *preset.NVDASettings) *bool { return &s.ReportSuperscriptsAndSubscripts }),
	inertCheck("Font", "Small Caps", preset.NVDAReportSmallCaps),
	inertCheck("Font", "E&mphasis", preset.NVDAReportEmphasis),
	check("Font", "Highlighted (mar&ked) text", func(s *preset.NVDASettings) *bool { return &s.ReportHighlight }),
	inertCheck("Font", "St&yle", preset.NVDAReportStyle),
	check("Font", "&Colors", func(s *preset.NVDASettings) *bool { return &s.ReportColor }),
	inertCheck("Document information", "Commen&ts", preset.NVDAReportComments),
	inertCheck("Document information", "&Bookmarks", preset.NVDAReportBookmarks),
	check("Document information", "&Editor revisions", func(s *preset.NVDASettings) *bool { return &s.ReportRevisions }),
	// reportSpellingErrors2's flags (ReportSpellingErrors' members: speech,
	// sound, braille), ReportSpellingErrors and SpellingErrorReport with the
	// braille bit beside them (see preset.NVDASpellingErrorFlags).
	{kind: ctlCheckList, group: "Document information", label: "Spelling or grammar e&rrors",
		choices: []panelChoice{{ctx: "reportSpellingErrorsSetting", id: "Speech"}, {ctx: "reportSpellingErrorsSetting", id: "Sound"},
			{ctx: "reportSpellingErrorsSetting", id: "Braille"}},
		get: func(s panelSettings) int { return preset.NVDASpellingErrorFlags(s.NVDASettings) },
		set: func(s *panelSettings, v int) { preset.SetNVDASpellingErrorFlags(&s.NVDASettings, v) }},
	inertCheck("Pages and spacing", "&Pages", preset.NVDAReportPage),
	inertCheck("Pages and spacing", "Line &numbers", preset.NVDAReportLineNumber),
	enumCombo("Pages and spacing", "Line &indentation reporting:", []panelChoice{
		{ctx: "line indentation setting", id: "Off"}, {ctx: "line indentation setting", id: "Speech"},
		{ctx: "line indentation setting", id: "Tones"}, {ctx: "line indentation setting", id: "Both Speech and Tones"},
	}, lineIndentationValues, preset.NVDAIndentationOff, func(s *preset.NVDASettings) *preset.NVDALineIndentation { return &s.ReportLineIndentation }),
	// Enabled with line indentation reported (_onLineIndentationChange).
	enabledWith(check("Pages and spacing", "Ignore &blank lines for line indentation reporting", func(s *preset.NVDASettings) *bool { return &s.IgnoreBlankLinesForRLI }),
		func(d *settingsPanel) bool { return valueOf(d, "Line &indentation reporting:") != 0 }),
	// A wx.SpinCtrl, enabled with tones reported (Tones, Both Speech and
	// Tones; _onLineIndentationChange).
	enabledWith(inertSpin("Pages and spacing", "Indent tone &duration (ms):", 10, 2000, preset.NVDAIndentToneDuration),
		func(d *settingsPanel) bool { v := valueOf(d, "Line &indentation reporting:"); return v == 2 || v == 3 }),
	check("Pages and spacing", "&Paragraph indentation", func(s *preset.NVDASettings) *bool { return &s.ReportParagraphIndentation }),
	inertCheck("Pages and spacing", "&Line spacing", preset.NVDAReportLineSpacing),
	check("Pages and spacing", "&Alignment", func(s *preset.NVDASettings) *bool { return &s.ReportAlignment }),
	check("Table information", "&Tables", func(s *preset.NVDASettings) *bool { return &s.ReportTables }),
	enumCombo("Table information", "H&eaders", []panelChoice{{id: "Off"}, {id: "Rows and columns"}, {id: "Rows"}, {id: "Columns"}},
		tableHeaderValues, preset.NVDATableHeadersRowsAndColumns, func(s *preset.NVDASettings) *preset.NVDATableHeaders { return &s.ReportTableHeaders }),
	check("Table information", "Cell c&oordinates", func(s *preset.NVDASettings) *bool { return &s.ReportTableCellCoords }),
	// ReportCellBorders' display strings.
	inertCombo("Table information", "Cell &borders:", []panelChoice{{id: "Off"}, {id: "Styles"}, {id: "Both Colors and Styles"}},
		preset.NVDAReportCellBorders),
	check("Elements", "&Headings", func(s *preset.NVDASettings) *bool { return &s.ReportHeadings }),
	check("Elements", "Lin&ks", func(s *preset.NVDASettings) *bool { return &s.ReportLinks }),
	// Enabled with links reported (_onLinksChange).
	enabledWith(check("Elements", "Link type", func(s *preset.NVDASettings) *bool { return &s.ReportLinkType }),
		func(d *settingsPanel) bool { return valueOf(d, "Lin&ks") == 1 }),
	check("Elements", "&Graphics", func(s *preset.NVDASettings) *bool { return &s.ReportGraphics }),
	check("Elements", "&Lists", func(s *preset.NVDASettings) *bool { return &s.ReportLists }),
	check("Elements", "Block &quotes", func(s *preset.NVDASettings) *bool { return &s.ReportBlockQuotes }),
	check("Elements", "&Groupings", func(s *preset.NVDASettings) *bool { return &s.ReportGroupings }),
	check("Elements", "Lan&dmarks and regions", func(s *preset.NVDASettings) *bool { return &s.ReportLandmarks }),
	check("Elements", "Arti&cles", func(s *preset.NVDASettings) *bool { return &s.ReportArticles }),
	check("Elements", "Fra&mes", func(s *preset.NVDASettings) *bool { return &s.ReportFrames }),
	check("Elements", "&Figures and captions", func(s *preset.NVDASettings) *bool { return &s.ReportFigures }),
	check("Elements", "&Clickable", func(s *preset.NVDASettings) *bool { return &s.ReportClickable }),
	// Outside the group boxes, last.
	inertCheck("", "Report formatting chan&ges after the cursor (can cause a lag)", preset.NVDADetectFormatAfterCursor),
}

// browseModeCtls are BrowseModePanel's controls.
var browseModeCtls = []panelCtl{
	// The spin controls take 0 to 1000 (NVDA 2027.2's min=0) and 5 to 150.
	// 0 characters a line is NVDA's "lines are no longer split by length",
	// the setting's NVDAMaxLineLengthUnbounded (its 0 being NVDA's default).
	{kind: ctlSpin, label: "&Maximum number of characters on one line", min: 0, max: 1000,
		get: func(s panelSettings) int { return preset.NVDAMaxLineLengthOf(s.NVDASettings) },
		set: func(s *panelSettings, v int) {
			if v == 0 {
				v = preset.NVDAMaxLineLengthUnbounded
			}
			s.MaxLineLength = v
		}},
	{kind: ctlSpin, label: "&Number of lines per page", min: 5, max: 150,
		get: func(s panelSettings) int { return preset.NVDALinesPerPageOf(s.NVDASettings) },
		set: func(s *panelSettings, v int) { s.LinesPerPage = v }},
	check("", "Use &screen layout (when supported)", func(s *preset.NVDASettings) *bool { return &s.UseScreenLayout }),
	check("", "&Enable browse mode on page load", func(s *preset.NVDASettings) *bool { return &s.EnableOnPageLoad }),
	check("", "Automatic &Say All on page load", func(s *preset.NVDASettings) *bool { return &s.AutoSayAllOnPageLoad }),
	check("", "Include l&ayout tables", func(s *preset.NVDASettings) *bool { return &s.IncludeLayoutTables }),
	check("", "Automatic focus mode for focus changes", func(s *preset.NVDASettings) *bool { return &s.AutoPassThroughOnFocusChange }),
	check("", "Automatic focus mode for caret movement", func(s *preset.NVDASettings) *bool { return &s.AutoPassThroughOnCaretMove }),
	check("", "Audio indication of focus and browse modes", func(s *preset.NVDASettings) *bool { return &s.PassThroughAudioIndication }),
	check("", "&Trap all non-command gestures from reaching the document", func(s *preset.NVDASettings) *bool { return &s.TrapNonCommandGestures }),
	// A FeatureFlagCombo whose default behaviour is enabled: BoolFlag's
	// Default, Disabled and Enabled.
	{kind: ctlCombo, label: "&Keep search history",
		choices: []panelChoice{featureDefault("", "Enabled"), {id: "Disabled"}, {id: "Enabled"}},
		get: func(s panelSettings) int {
			return cycleIndex(nvdaBoolFlagCycle, preset.NVDAFindHistory(s.NVDASettings), preset.NVDABoolFlagDefault)
		},
		set: func(s *panelSettings, v int) {
			preset.SetNVDAFindHistory(&s.NVDASettings, nvdaBoolFlagCycle[v])
		}},
	// A FeatureFlagCombo: "Default (Disabled)", "Disabled", "Enabled"; on is
	// Enabled, off the default.
	{kind: ctlCombo, label: "Nati&ve selection mode on page load",
		choices: []panelChoice{featureDefault("", "Disabled"), {id: "Disabled"}, {id: "Enabled"}},
		get: func(s panelSettings) int {
			if s.NativeSelectionMode {
				return 2
			}
			return 0
		},
		set: func(s *panelSettings, v int) { s.NativeSelectionMode = v == 2 }},
	// Enabled only where touch is supported (touchHandler.touchSupported,
	// NVDASettings.TouchScreen); without it Tab and its access key never
	// reach it. Its items are browse mode's touch navigation element types,
	// every one in the registry's order, checked as
	// virtualBuffers.browseModeTouchNavigationElements has them (a bit
	// each, in that order).
	{kind: ctlCheckList, label: "T&ouch navigation elements:", choices: touchNavChoices,
		get: func(s panelSettings) int {
			on := preset.NVDATouchNavigationElementsOf(s.NVDASettings)
			v := 0
			for i, e := range preset.NVDATouchNavigationElements() {
				if slices.Contains(on, e.Type) {
					v |= 1 << i
				}
			}
			return v
		},
		set: func(s *panelSettings, v int) {
			var types []string
			for i, e := range preset.NVDATouchNavigationElements() {
				if v&(1<<i) != 0 {
					types = append(types, e.Type)
				}
			}
			cur := preset.NVDATouchNavigationElementsOf(s.NVDASettings)
			slices.Sort(cur)
			if sorted := slices.Sorted(slices.Values(types)); slices.Equal(sorted, cur) {
				return // unchanged: the setting stays as it was (nil, NVDA's default)
			}
			if types == nil {
				types = []string{}
			}
			s.TouchNavigationElements = types
		},
		enabled: func(d *settingsPanel) bool { return d.base.TouchScreen }},
}

// touchNavChoices are the Browse Mode panel's touch navigation element
// types, as its check list shows them (their touch labels).
var touchNavChoices = func() []panelChoice {
	var out []panelChoice
	for _, e := range preset.NVDATouchNavigationElements() {
		out = append(out, panelChoice{id: e.Label, level: e.Level})
	}
	return out
}()

// objectPresentationCtls are ObjectPresentationPanel's controls.
var objectPresentationCtls = []panelCtl{
	inertCheck("", "Report &tooltips", preset.NVDAReportTooltips),
	check("", "Report &notifications", func(s *preset.NVDASettings) *bool { return &s.ReportHelpBalloons }),
	check("", "Report object shortcut &keys", func(s *preset.NVDASettings) *bool { return &s.ReportKeyboardShortcuts }),
	check("", "Report object &position information", func(s *preset.NVDASettings) *bool { return &s.ReportPositionInfo }),
	inertCheck("", "&Guess object position information when unavailable", preset.NVDAGuessPositionInfo),
	check("", "Report when objects support &multiple selection", func(s *preset.NVDASettings) *bool { return &s.ReportMultiSelect }),
	check("", "Report object &descriptions", func(s *preset.NVDASettings) *bool { return &s.ReportObjectDescriptions }),
	enumCombo("", "Progress &bar output:", []panelChoice{{id: "off"}, {id: "Speak"}, {id: "Beep"}, {id: "Speak and beep"}},
		progressValues, preset.NVDAProgressBeep, func(s *preset.NVDASettings) *preset.NVDAProgressBarOutput { return &s.ProgressBarOutput }),
	check("", "Report backg&round progress bars", func(s *preset.NVDASettings) *bool { return &s.ReportBackgroundProgressBars }),
	check("", "Report dynamic &content changes", func(s *preset.NVDASettings) *bool { return &s.ReportDynamicContentChanges }),
	inertCheck("", "Play a sound when &auto-suggestions appear", preset.NVDAReportAutoSuggestionsWithSound),
}

// nvdaLanguages are the General panel's languages after "User default"
// (getAvailableLanguages(presentational=True): NVDA's locales with an nvda.mo, each "{desc},
// {lc}"), sorted by name. The names are Windows' (GetLocaleInfo's
// SLANGDISPLAYNAME, SLANGUAGE for a locale with a country), as an English
// Windows has them, except those NVDA names itself (localesData'
// LANG_NAMES_TO_LOCALIZED_DESCS, in context "languageName"). Low
// confidence: Windows' names, and so their order, vary with its version.
var nvdaLanguages = func() []panelChoice {
	out := []panelChoice{}
	for _, l := range [][2]string{
		{"af_ZA", "Afrikaans (South Africa)"}, {"sq", "Albanian"}, {"am", "Amharic"}, {"ar", "Arabic"},
		{"az", "Azerbaijani"}, {"bs", "Bosnian"},
		{"bg", "Bulgarian"}, {"ca", "Catalan"}, {"zh_CN", "Chinese (Simplified, China)"},
		{"zh_HK", "Chinese (Traditional, Hong Kong SAR)"}, {"zh_TW", "Chinese (Traditional, Taiwan)"},
		{"hr", "Croatian"}, {"cs", "Czech"}, {"da", "Danish"}, {"nl", "Dutch"}, {"en", "English"},
		{"fi", "Finnish"}, {"fr", "French"}, {"gl", "Galician"}, {"ka", "Georgian"}, {"de", "German"},
		{"de_CH", "German (Switzerland)"}, {"el", "Greek"}, {"he", "Hebrew"}, {"hi", "Hindi"},
		{"hu", "Hungarian"}, {"is", "Icelandic"}, {"id", "Indonesian"}, {"ga", "Irish"}, {"it", "Italian"},
		{"ja", "Japanese"}, {"kn", "Kannada"}, {"km", "Khmer"}, {"ko", "Korean"},
		{"ky", "Kyrgyz"}, {"lt", "Lithuanian"}, {"mk", "Macedonian"},
		{"mn", "Mongolian"}, {"ne", "Nepali"}, {"nb_NO", "Norwegian Bokmål (Norway)"},
		{"nn_NO", "Norwegian Nynorsk (Norway)"}, {"fa", "Persian"}, {"pl", "Polish"}, {"pt_BR", "Portuguese (Brazil)"},
		{"pt_PT", "Portuguese (Portugal)"}, {"pa", "Punjabi"}, {"ro", "Romanian"}, {"ru", "Russian"}, {"sr", "Serbian"},
		{"sk", "Slovak"}, {"sl", "Slovenian"}, {"es", "Spanish"}, {"es_CO", "Spanish (Colombia)"}, {"sv", "Swedish"},
		{"ta", "Tamil"}, {"th", "Thai"}, {"tr", "Turkish"}, {"tk", "Turkmen"}, {"uk", "Ukrainian"},
		{"ur", "Urdu"}, {"vi", "Vietnamese"},
	} {
		out = append(out, panelChoice{id: l[1], lc: l[0], raw: true})
	}
	// Named by NVDA, placed by their English names.
	for _, l := range [][2]string{{"an", "Aragonese"}, {"my", "Burmese"}, {"ckb", "Central Kurdish"},
		{"kmr", "Northern Kurdish"}, {"so", "Somali"}} {
		i := slices.IndexFunc(out, func(c panelChoice) bool { return c.id > l[1] })
		out = slices.Insert(out, i, panelChoice{ctx: "languageName", id: l[1], lc: l[0]})
	}
	return out
}()

// generalCtls are GeneralSettingsPanel's controls, all of them
// preset.NVDAInertSettings but the sign-in ones (Windows' registry) and the
// buttons, which open windows of NVDA's that aren't simulated (copying the
// settings asks for administrator rights, Change... opens Set NVDA Update
// Mirror). The Update mirror group's read-only text box shows the mirror,
// none ("No mirror", serverURL's default).
var generalCtls = []panelCtl{
	inertCombo("", "NVDA &Language (requires restart):", append([]panelChoice{{id: "User default"}}, nvdaLanguages...), preset.NVDALanguage),
	inertCheck("", "&Save configuration when exiting NVDA", preset.NVDASaveConfigurationOnExit),
	inertCheck("", "Sho&w exit options when exiting NVDA", preset.NVDAAskToExit),
	inertCheck("", "&Play sounds when starting or exiting NVDA", preset.NVDAPlayStartAndExitSounds),
	{kind: ctlCheck, label: "St&art NVDA after I sign in",
		get: func(s panelSettings) int { return boolInt(s.logon.afterLogon) },
		set: func(s *panelSettings, v int) { s.logon.afterLogon = v == 1 }},
	{kind: ctlCheck, label: "Use NVDA during sign-in (requires administrator privileges)",
		get: func(s panelSettings) int { return boolInt(s.logon.onLogonScreen) },
		set: func(s *panelSettings, v int) { s.logon.onLogonScreen = v == 1 }},
	panelButton("", "Use currently saved settings during sign-in and on secure screens (requires administrator privileges)"),
	inertCheck("", "Automatically check for &updates to NVDA", preset.NVDAAutoCheckForUpdates),
	inertCheck("", "Notify for &pending update on startup", preset.NVDAUpdateStartupNotify),
	{kind: ctlText, group: "Update mirror", text: "No mirror",
		get: func(panelSettings) int { return 0 },
		set: func(*panelSettings, int) {}},
	panelButton("Update mirror", "Change..."),
	inertCheck("", "Prevent &display from turning off during say all or reading with braille", preset.NVDAPreventDisplayTurningOff),
}

// touchInteractionCtls are TouchInteractionPanel's controls: Enable touch
// interaction support (touch.enabled, TouchEnabled), Touch typing mode
// (touch.touchTyping, TouchTyping) and Enable edge gestures
// (touch.edgeGestures, EdgeGestures), enabled where touch is supported
// (touchHandler.touchSupported, NVDASettings.TouchScreen), which it always
// is where the panel is listed. Its onSave writes all three, then
// setTouchSupport starts or stops the touch handler.
var touchInteractionCtls = []panelCtl{
	check("", "Enable touch interaction support", func(s *preset.NVDASettings) *bool { return &s.TouchEnabled }),
	check("", "&Touch typing mode", func(s *preset.NVDASettings) *bool { return &s.TouchTyping }),
	enabledWith(check("", "Enable &edge gestures", func(s *preset.NVDASettings) *bool { return &s.EdgeGestures }),
		func(d *settingsPanel) bool { return d.base.TouchScreen }),
}

// windowsOCRCtls are UwpOcrPanel's controls: Recognition language, its
// options Windows OCR's languages (preset.NVDAOCRLanguages) named by
// languageHandler.getLanguageDescription (named in NVDA's locale by
// languageName, as cycleOcrLanguage names them), the one set
// chosen, or the first when none is; Periodically refresh recognized content
// (OCRAutoRefresh) and Automatically say all on result
// (OCRAutoSayAllOnResult). Its onSave writes all three.
var windowsOCRCtls = []panelCtl{
	{kind: ctlCombo, label: "Recognition &language:",
		choices: func() []panelChoice {
			var out []panelChoice
			for _, lc := range preset.NVDAOCRLanguages {
				out = append(out, panelChoice{id: lc, langName: true})
			}
			return out
		}(),
		get: func(s panelSettings) int { return max(0, slices.Index(preset.NVDAOCRLanguages, s.OCRLanguage)) },
		set: func(s *panelSettings, v int) { s.OCRLanguage = preset.NVDAOCRLanguages[v] }},
	check("", "Periodically &refresh recognized content", func(s *preset.NVDASettings) *bool { return &s.OCRAutoRefresh }),
	check("", "Automatically say all on result", func(s *preset.NVDASettings) *bool { return &s.OCRAutoSayAllOnResult }),
}

// boolInt is 1 for true, 0 for false.
func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

// advancedWarningLabel is the Advanced panel's warning check box's label
// (enableControlsCheckBox).
const advancedWarningLabel = "I understand that changing these settings may cause NVDA to function incorrectly."

// advancedWarningChecked reports whether the Advanced panel's warning box is
// checked, enabling its other controls (onEnableControlsCheckBox).
func advancedWarningChecked(d *settingsPanel) bool { return valueOf(d, advancedWarningLabel) == 1 }

// advancedCtl is c, one of AdvancedPanelControls: enabled with the warning
// box checked (advancedControls.Enable) and reset by Restore defaults.
func advancedCtl(c panelCtl) panelCtl {
	c.advanced = true
	return enabledWith(c, advancedWarningChecked)
}

// textParagraphRegexLabel is the Advanced panel's text paragraph regular
// expression edit box's label (textParagraphRegexLabelText).
const textParagraphRegexLabel = "Regular expression for text paragraph navigation"

// uiaWithChromiumCtx is the context of the Advanced panel's "Use UIA with
// Microsoft Edge and other Chromium based browsers when available:" combo
// box's label and options.
const uiaWithChromiumCtx = "advanced.uiaWithChromium"

// uiaInChromiumYes is "Yes" (AllowUiaInChromium.YES), the
// NVDAAllowUIAInChromium value that has NVDA read Chrome through UI
// Automation.
const uiaInChromiumYes = 2

// uiaInChromiumCtl is the Microsoft UI Automation group's "Use UIA with
// Microsoft Edge and other Chromium based browsers when available:" combo
// box (UIAInChromiumCombo), its label split in half by a newline as NVDA's
// is, its access key C.
var uiaInChromiumCtl = func() panelCtl {
	c := inertCombo("Microsoft UI Automation", "Use UIA with Microsoft Edge and other \n&Chromium based browsers when available:",
		[]panelChoice{{ctx: uiaWithChromiumCtx, id: "Default (Only when necessary)"}, {ctx: uiaWithChromiumCtx, id: "Only when necessary"},
			{ctx: uiaWithChromiumCtx, id: "Yes"}, {ctx: uiaWithChromiumCtx, id: "No"}}, preset.NVDAAllowUIAInChromium)
	c.labelCtx = uiaWithChromiumCtx
	return c
}()

// boolFlagChoices are a BoolFlag FeatureFlagCombo's options, its default
// behaving as dflt ("Enabled" or "Disabled").
func boolFlagChoices(dflt string) []panelChoice {
	return []panelChoice{featureDefault("", dflt), {id: "Disabled"}, {id: "Enabled"}}
}

// scratchpadLabel is the NVDA Development group's scratchpad check box's
// label (scratchpadCheckBox).
const scratchpadLabel = "Enable loading custom code from Developer Scratchpad directory"

// toggleScratchpad is the scratchpad check box's EVT_CHECKBOX, the box of
// d just toggled: the Open developer scratchpad directory button is
// enabled as the box is checked (openScratchpadButton.Enable).
func toggleScratchpad(a *announcer, d *settingsPanel) string {
	d.pages[d.kind].scratchpadButton = d.vals[d.focus] == 1
	saySettingsControl(a, d)
	return settingsPanelName(d) + ": toggled the check box (" + panelApplyNote(d) + ")."
}

// scratchpadButtonEnabled reports whether the Open developer scratchpad
// directory button is enabled: the warning box checked (the panel's
// advancedControls enabled) and the button itself enabled, as it was made
// (enableScratchpadDir) or as the scratchpad check box was last toggled
// since. Restore defaults leaves it (SetValue fires no EVT_CHECKBOX).
func scratchpadButtonEnabled(d *settingsPanel) bool {
	p := d.pages[panelAdvanced]
	return advancedWarningChecked(d) && p != nil && p.scratchpadButton
}

// The scratchpad check box acts as it is toggled (set here:
// toggleScratchpad speaks through settingsPanels, which holds it).
func init() {
	advancedCtls[ctlIndex(advancedCtls, scratchpadLabel)].toggled = toggleScratchpad
}

// debugLogChoices are the Debug logging group's categories, raw names as
// NVDA lists them (logCategories).
var debugLogChoices = func() []panelChoice {
	var out []panelChoice
	for _, n := range preset.NVDADebugLogCategoryNames() {
		out = append(out, panelChoice{id: n, raw: true})
	}
	return out
}()

// advancedCtls are AdvancedPanel's controls: its warning group (a group
// box with no label, so a grouping NVDA doesn't speak) with the warning
// check box, not a setting (unchecked whenever the panel is made), and
// the Restore defaults button (always enabled, outside advancedControls),
// then every one of AdvancedPanelControls, in its order: the NVDA
// Development group's scratchpad check box (inert) and its Open developer
// scratchpad directory button (opening Explorer, not simulated; enabled
// with the check box, see scratchpadButtonEnabled); the Microsoft UI
// Automation group's event registration, Word, Excel, Windows Console
// support, "Use UIA with Microsoft Edge and other Chromium based browsers
// when available:" (its Yes not simulated: see uiaInChromiumNote) and
// enhanced event processing (all inert); its Annotations group; its
// Braille group's Report live regions (inert: see
// preset.NVDABrailleReportLiveRegions); its Terminal programs group (all
// inert; typed character support in legacy consoles enabled, as on Windows
// 10 1607 and later); its Speech group's "Attempt to cancel speech for
// expired focus events:" (a wx.Choice), Trim leading silence and the SAPI
// 4 WASAPI combo box (both inert) and "Use modern regular expression
// engine for speech dictionary entries:" (a FeatureFlagCombo: the speech
// dictionaries rewrite all NVDA speaks of the page); its Virtual Buffers
// group's FeatureFlagCombo; its Editable Text group's caret movement
// timeout and its Document Formatting group's transparent colors (both
// inert); its Debug logging group's categories (a CustomCheckListBox, its
// first item selected) and "Play a sound for logged errors:" (both
// inert); and last, outside the groups, the text paragraph regular
// expression's edit box. The access keys (S, W, E, O, C, H, P, Y, D, R)
// are each one control's; C is the categories list's too.
var advancedCtls = []panelCtl{
	{kind: ctlCheck, label: advancedWarningLabel,
		get: func(panelSettings) int { return 0 },
		set: func(*panelSettings, int) {}},
	{kind: ctlButton, label: "Restore defaults",
		get:   func(panelSettings) int { return 0 },
		set:   func(*panelSettings, int) {},
		press: restoreAdvancedDefaults},
	// development.enableScratchpadDir (inert), its EVT_CHECKBOX enabling
	// the button after it (toggleScratchpad, set in init).
	advancedCtl(inertCheck("NVDA Development", scratchpadLabel, preset.NVDAEnableScratchpadDir)),
	enabledWith(panelButton("NVDA Development", "Open developer scratchpad directory"), scratchpadButtonEnabled),
	// UIA.eventRegistration (inert): auto, selective, global.
	advancedCtl(inertCombo("Microsoft UI Automation", "Regi&stration for UI Automation events and property changes:",
		[]panelChoice{{id: "Automatic (prefer selective)"}, {id: "Selective"}, {id: "Global"}}, preset.NVDAUIAEventRegistration)),
	// UIA.allowInMSWord (inert): a wx.Choice, the option's index.
	func() panelCtl {
		const ctx = "advanced.uiaWithMSWord"
		c := inertCombo("Microsoft UI Automation", "Use UI Automation to access Microsoft &Word document controls",
			[]panelChoice{{ctx: ctx, id: "Default (Where suitable)"}, {ctx: ctx, id: "Only when necessary"},
				{ctx: ctx, id: "Where suitable"}, {ctx: ctx, id: "Always"}}, preset.NVDAAllowUIAInMSWord)
		c.labelCtx = ctx
		return advancedCtl(c)
	}(),
	advancedCtl(inertCheck("Microsoft UI Automation", "Use UI Automation to access Microsoft &Excel spreadsheet controls when available",
		preset.NVDAUseUIAInMSExcel)),
	// UIA.winConsoleImplementation (inert): auto, UIA, legacy.
	advancedCtl(inertCombo("Microsoft UI Automation", "Windows C&onsole support:",
		[]panelChoice{{id: "Automatic (prefer UIA)"}, {id: "UIA when available"}, {id: "Legacy"}}, preset.NVDAWinConsoleImplementation)),
	// UIA.allowInChromium (inert): a wx.Choice, the option's index.
	advancedCtl(uiaInChromiumCtl),
	// UIA.enhancedEventProcessing (inert): a BoolFlag FeatureFlagCombo
	// whose default behaviour is enabled.
	advancedCtl(inertCombo("Microsoft UI Automation", "Use en&hanced event processing (requires restart)",
		boolFlagChoices("Enabled"), preset.NVDAUIAEnhancedEventProcessing)),
	advancedCtl(check("Annotations", "Report 'has details' for structured annotations", func(s *preset.NVDASettings) *bool { return &s.ReportDetails })),
	advancedCtl(check("Annotations", "Report aria-description always", func(s *preset.NVDASettings) *bool { return &s.ReportAriaDescription })),
	// braille.reportLiveRegions (inert): a BoolFlag FeatureFlagCombo.
	advancedCtl(inertCombo("Braille", "Report live regions:", boolFlagChoices("Enabled"), preset.NVDABrailleReportLiveRegions)),
	advancedCtl(inertCheck("Terminal programs", "Speak &passwords in all enhanced terminals (may improve performance)",
		preset.NVDATerminalSpeakPasswords)),
	advancedCtl(inertCheck("Terminal programs", "Use enhanced t&yped character support in legacy Windows Console when available",
		preset.NVDAKeyboardSupportInLegacy)),
	// terminals.diffAlgo (inert): auto, dmp, difflib.
	advancedCtl(inertCombo("Terminal programs", "&Diff algorithm:",
		[]panelChoice{{id: "Automatic (prefer Diff Match Patch)"}, {id: "Diff Match Patch"}, {id: "Difflib"}}, preset.NVDATerminalDiffAlgo)),
	// terminals.wtStrategy (inert): a WindowsTerminalStrategyFlag
	// FeatureFlagCombo whose default behaviour is diffing.
	advancedCtl(inertCombo("Terminal programs", "Speak new text in Windows Terminal via:",
		[]panelChoice{featureDefault("", "Diffing"), {id: "Diffing"}, {id: "UIA notifications"}}, preset.NVDAWindowsTerminalStrategy)),
	// featureFlag.cancelExpiredFocusSpeech: the option's index.
	advancedCtl(panelCtl{kind: ctlCombo, group: "Speech", label: "Attempt to cancel speech for expired focus events:",
		choices: []panelChoice{{id: "Default (Yes)"}, {id: "Yes"}, {id: "No"}},
		get: func(s panelSettings) int {
			return max(0, min(int(s.CancelExpiredFocusSpeech), int(preset.NVDAExpiredFocusNo)))
		},
		set: func(s *panelSettings, v int) { s.CancelExpiredFocusSpeech = preset.NVDAExpiredFocusSpeech(v) }}),
	advancedCtl(inertCheck("Speech", "Trim leading silence in speech audio", preset.NVDATrimLeadingSilence)),
	// speech.useWASAPIForSAPI4 (inert): a BoolFlag FeatureFlagCombo whose
	// default behaviour is enabled.
	advancedCtl(inertCombo("Speech", "Use WASAPI for SAPI 4 audio output:", boolFlagChoices("Enabled"), preset.NVDAUseWASAPIForSAPI4)),
	// featureFlag.speechDictsUseModernRegex: a FeatureFlagCombo whose
	// default behaviour is disabled.
	advancedCtl(panelCtl{kind: ctlCombo, group: "Speech", label: "Use modern regular expression engine for speech dictionary entries:",
		choices: boolFlagChoices("Disabled"),
		get: func(s panelSettings) int {
			return cycleIndex(nvdaBoolFlagCycle, s.SpeechDictsUseModernRegex, preset.NVDABoolFlagDefault)
		},
		set: func(s *panelSettings, v int) { s.SpeechDictsUseModernRegex = nvdaBoolFlagCycle[v] }}),
	// A FeatureFlagCombo whose default behaviour is enabled: BoolFlag's
	// Default, Disabled and Enabled.
	advancedCtl(panelCtl{kind: ctlCombo, group: "Virtual Buffers", label: "Load Chromium virtual buffer when document busy.",
		choices: boolFlagChoices("Enabled"),
		get: func(s panelSettings) int {
			return cycleIndex(nvdaBoolFlagCycle, s.LoadChromiumVBufOnBusyState, preset.NVDABoolFlagDefault)
		},
		set: func(s *panelSettings, v int) { s.LoadChromiumVBufOnBusyState = nvdaBoolFlagCycle[v] }}),
	// A SelectOnFocusSpinCtrl, 0 to 2000.
	advancedCtl(inertSpin("Editable Text", "Caret movement timeout (in ms)", 0, 2000, preset.NVDACaretMoveTimeout)),
	advancedCtl(inertCheck("Document Formatting", "Report transparent color values", preset.NVDAReportTransparentColor)),
	// [debugLog] (inert): a CustomCheckListBox, a bit for each category.
	func() panelCtl {
		c := inert(ctlCheckList, "Debug logging", "Enabled logging categories", preset.NVDADebugLogCategories)
		c.choices = debugLogChoices
		return advancedCtl(c)
	}(),
	// featureFlag.playErrorSound (inert): a wx.Choice of PlayErrorSound's
	// display strings, the option's index.
	advancedCtl(inertCombo("Debug logging", "Play a sound for logged e&rrors:",
		[]panelChoice{{ctx: "advanced.playErrorSound", id: "Only in NVDA test versions"}, {ctx: "advanced.playErrorSound", id: "Yes"},
			{ctx: "advanced.playErrorSound", id: "No"}}, preset.NVDAPlayErrorSound)),
	// A wx.TextCtrl: virtualBuffers.textParagraphRegex, which isValid
	// compiles (advancedInvalid).
	advancedCtl(panelCtl{kind: ctlEdit, label: textParagraphRegexLabel,
		get:     func(panelSettings) int { return 0 },
		set:     func(*panelSettings, int) {},
		getText: func(s panelSettings) string { return preset.NVDATextParagraphRegexOf(s.NVDASettings) },
		setText: func(s *panelSettings, v string) { s.TextParagraphRegex = v }}),
}

// advancedInvalid is AdvancedPanel.isValid: the text paragraph regular
// expression doesn't compile, the message naming why (str(e): the regular
// expression engine's error, regexp2's here, not Python's re).
func advancedInvalid(p *settingsPage) (string, string, string) {
	i := ctlIndex(p.ctls, textParagraphRegexLabel)
	if _, err := preset.CompileNVDATextParagraphRegex(p.texts[i]); err != nil {
		return "Failed to compile text paragraph regular expression: %s", textParagraphRegexLabel, err.Error()
	}
	return "", "", ""
}

// restoreAdvancedDefaults is Restore defaults (restoreToDefaults): each of
// the shown Advanced panel's advancedControls takes its default value
// (configSpec's, preset.NVDADefaults), the warning box staying as it is,
// and the panel notes that defaults were restored (_defaultsRestored).
func restoreAdvancedDefaults(d *settingsPanel) {
	def := panelSettings{NVDASettings: preset.NVDADefaults()}
	for i, c := range d.ctls {
		if c.advanced {
			d.vals[i] = c.get(def)
			if c.getText != nil {
				d.texts[i] = c.getText(def)
			}
		}
	}
	d.pages[d.kind].restored = true
}

// advancedSaves is AdvancedPanel.onSave's rule: its controls are saved when
// the warning box is checked, or when haveConfigDefaultsBeenRestored, which
// asks for defaults restored and each control still at its default value
// (the Speak passwords box is compared to its default like the others).
func advancedSaves(p *settingsPage) bool {
	if p.vals[ctlIndex(p.ctls, advancedWarningLabel)] == 1 {
		return true
	}
	if !p.restored {
		return false
	}
	def := panelSettings{NVDASettings: preset.NVDADefaults()}
	for i, c := range p.ctls {
		if c.advanced && p.vals[i] != c.get(def) || c.advanced && c.getText != nil && p.texts[i] != c.getText(def) {
			return false
		}
	}
	return true
}

// settingsPanelInfo is a category: its title (in context titleCtx), its
// description (panelDescription; most have none), a header before it on its
// own line (descriptionHeader: AdvancedPanel's warningHeader, its own
// message), the controls simulated (none for most) and when onSave writes
// them (nil: always). A panel whose onSave writes every control, changed or
// not, has saveAll (the Math panel: one control writing two settings, an
// option it can't show written as the one it shows; the Windows OCR panel,
// whose language is written even when none was set); the others write those
// changed. Its description is in context descriptionCtx. A panel whose
// isValid can refuse has invalid, giving the message and option its
// _validationErrorMessageBox names ("" when it can be saved), and a detail
// the message formats in, if any (its "%s").
type settingsPanelInfo struct {
	title, titleCtx, description string
	descriptionCtx               string
	descriptionHeader            string
	ctls                         []panelCtl
	saves                        func(p *settingsPage) bool
	saveAll                      bool
	invalid                      func(p *settingsPage) (message, option, detail string)
}

// checkedCount is how many items check list box label checks in p.
func checkedCount(p *settingsPage, label string) int {
	n := 0
	for v := p.vals[ctlIndex(p.ctls, label)]; v != 0; v &= v - 1 {
		n++
	}
	return n
}

// speechInvalid is VoiceSettingsPanel.isValid: "Count repeated symbols from"
// at 1, then fewer than two speech modes.
func speechInvalid(p *settingsPage) (string, string, string) {
	if p.vals[ctlIndex(p.ctls, repeatedSymbolsLabel)] == 1 {
		return "Count repeated symbols from must be 0 (off), or 2 or more.", "Count repeated symbols from (0 = off)", ""
	}
	if checkedCount(p, speechModesLabel) >= 2 {
		return "", "", ""
	}
	return "At least two speech modes have to be checked.", "Modes available in the Cycle speech mode command", ""
}

// audioInvalid is AudioPanel.isValid: no sound split mode (sound split
// being available).
func audioInvalid(p *settingsPage) (string, string, string) {
	if checkedCount(p, soundSplitModesLabel) >= 1 {
		return "", "", ""
	}
	return "At least one sound split mode has to be checked.", "Modes available in the 'Cycle sound split mode' command", ""
}

// keyboardInvalid is KeyboardSettingsPanel.isValid (#2871): no NVDA
// modifier key checked.
func keyboardInvalid(p *settingsPage) (string, string, string) {
	if checkedCount(p, modifierKeysLabel) >= 1 {
		return "", "", ""
	}
	return "At least one key must be used as the NVDA key.", "Select NVDA Modifier Keys", ""
}

// settingsPanels are the categories, in the categories list's order.
var settingsPanels = [panelCount]settingsPanelInfo{
	panelGeneral: {title: "General", ctls: generalCtls},
	panelSpeech:  {title: "Speech", ctls: speechCtls, invalid: speechInvalid},
	panelBraille: {title: "Braille", ctls: brailleCtls},
	// AudioPanel.onSave writes the sound split and ducking settings, changed
	// or not.
	panelAudio:            {title: "Audio", ctls: audioCtls, saveAll: true, invalid: audioInvalid},
	panelPrivacy:          {title: "Privacy and Security", ctls: privacyCtls},
	panelVision:           {title: "Vision", description: "Configure visual aids."},
	panelMagnifier:        {title: "Magnifier"},
	panelKeyboard:         {title: "Keyboard", ctls: keyboardCtls, invalid: keyboardInvalid},
	panelMouse:            {title: "Mouse", ctls: mouseCtls},
	panelReviewCursor:     {title: "Review Cursor", ctls: reviewCursorCtls},
	panelInputComposition: {title: "Input Composition", ctls: inputCompositionCtls},
	panelObjectPresentation: {title: "Object Presentation",
		description: "Configure how much information NVDA will present about controls." +
			" These options apply to focus reporting and NVDA object navigation," +
			" but not when reading text content e.g. web content with browse mode.", ctls: objectPresentationCtls},
	panelBrowseMode: {title: "Browse Mode", ctls: browseModeCtls},
	panelDocumentFormatting: {title: "Document Formatting",
		description: "The following options control the types of document formatting reported by NVDA.", ctls: documentFormattingCtls},
	panelDocumentNavigation: {title: "Document Navigation", ctls: documentNavigationCtls},
	panelRemote:             {title: "Remote Access", titleCtx: "remote"},
	panelMath: {title: "Math", titleCtx: "math", descriptionCtx: "math",
		description: "The following options control the presentation of mathematical content.", ctls: mathCtls, saveAll: true},
	panelAddonStore: {title: "Add-on Store"},
	// Listed only where touch is supported (panelKinds).
	panelTouch:      {title: "Touch Interaction", ctls: touchInteractionCtls, saveAll: true},
	panelWindowsOCR: {title: "Windows OCR", ctls: windowsOCRCtls, saveAll: true},
	panelAdvanced: {title: "Advanced", descriptionHeader: "Warning!",
		description: "The following settings are for advanced users. " +
			"Changing them may cause NVDA to function incorrectly. " +
			"Please only change these if you know what you are doing or " +
			"have been specifically instructed by NVDA developers.",
		ctls: advancedCtls, saves: advancedSaves, invalid: advancedInvalid},
}

// ctlIndex is the index of the control labelled label in ctls.
func ctlIndex(ctls []panelCtl, label string) int {
	for i, c := range ctls {
		if c.label == label {
			return i
		}
	}
	panic("session: no settings control " + label)
}

// Where focus is when it isn't on one of the shown panel's controls.
const (
	panelOK         = -1
	panelCancel     = -2
	panelCategories = -3 // the categories list
)

// categoriesLabel is the categories list's label.
const categoriesLabel = "&Categories:"

// settingsPage is a panel the dialog has shown: its controls, their values
// (as get reads them), for a check list box the item selected, and whether
// its defaults were restored (the Advanced panel's _defaultsRestored). texts
// are its edit boxes' text (getText's; "" for the other controls).
type settingsPage struct {
	ctls     []panelCtl
	vals     []int
	texts    []string
	sel      []int
	restored bool
	// scratchpadButton: the Advanced panel's Open developer scratchpad
	// directory button is enabled in itself (see scratchpadButtonEnabled).
	scratchpadButton bool
}

// panelMessage is a message box over the dialog (gui.messageBox): its
// title and text, and its buttons, Yes and No (focus on No when no) or OK;
// onNo is what No does, onYes what Yes does and onOK what OK does (each
// before focus goes back to the dialog). okCancel makes the two buttons
// OK and Cancel (Escape is Cancel; no: focus on Cancel, wx.CANCEL_DEFAULT),
// Yes and No's places. after, when set, is what pressing a button does
// instead (cancel: No, Cancel), the box closed: it says what NVDA says and
// gives the result (the Configuration Profiles dialogs', which may close).
type panelMessage struct {
	title, text string
	yesNo, no   bool
	onNo, onYes func()
	onOK        func()
	okCancel    bool
	after       func(cancel bool) string
}

// settingsPanel is the open settings dialog.
type settingsPanel struct {
	kind  settingsPanelKind // the category shown
	pages map[settingsPanelKind]*settingsPage
	// shown are the categories pages has, in the order they were first
	// shown (catIdToInstanceMap's), the order _validateAllPanels checks.
	shown []settingsPanelKind
	// ctls, vals, texts and sel are the shown panel's (its page's).
	ctls  []panelCtl
	vals  []int
	texts []string
	sel   []int
	base  panelSettings // the settings as the dialog opened
	focus int           // a control's index, or panelOK / panelCancel / panelCategories
	// spinText is what was typed into the focused spin control, nil while
	// it shows its value (selected, as focus selects it).
	spinText []rune
	// editSel: the focused edit box's text is all selected, as tabbing
	// into it selects it (typing replaces it).
	editSel bool
	last    *preset.FocusedElement // the control NVDA spoke last
	// accessFrom is what was spoken last before an access key took focus
	// to a button (nil otherwise), for a button that opens nothing to
	// speak the focus move.
	accessFrom *preset.FocusedElement
	msg        *panelMessage // a message box, while one is open
	// voiceDict is the voice's speech dictionary's file, as the Speech
	// panel names it (see voiceDictFile).
	voiceDict string
	// dict: the dialog is a speech dictionary dialog (with its entry
	// dialog, while open), not the settings dialog: its controls are
	// ctls, with no categories list (see speechdictdialog.go).
	dict *dictDialog
	// symbols: the dialog is the symbol pronunciation dialog (with its Add
	// Symbol dialog, while open), not the settings dialog (see
	// symbolsdialog.go).
	symbols *symbolsDialog
	// setFocus: focus was put on the control by SetFocus, not by Tab, so an
	// edit box's text isn't selected.
	setFocus bool
	// synth: the Select Synthesizer dialog is open, on its own or over the
	// settings dialog (see synthdialog.go).
	synth *synthDialog
	// profiles: the Configuration Profiles dialog is open, with the window
	// it opened (see profilesdialog.go).
	profiles *profilesDialog
	// gestures: the Input Gestures dialog is open (see gesturesdialog.go).
	gestures *gesturesDialog
	// menu is the popup menu open over the dialog, if one is (see
	// popupmenu.go): a list's or tree's context menu, the Input Gestures
	// dialog's menu of a key's ids.
	menu *popupMenu
	// nvda is the NVDA whose settings dialog or Select Synthesizer dialog
	// this is (nil for the others): the synthesizer it shows, and the one
	// whose settings the Speech panel's driver settings change at once.
	nvda *nvdaState
	// shownSynth is the synthesizer the Speech panel's Synthesizer edit
	// shows: the one when the panel opened, refreshed by OK in the modal
	// dialog (updateCurrentSynth), not by the modeless one NVDA+Control+S
	// opens.
	shownSynth synthDriver
	// ringConf are the synthesizer's settings as the configuration has
	// them (config.conf's, which Cancel loads back: onDiscard's
	// loadSettings): as the dialog opened, or as NVDA+Control+C saved,
	// NVDA+Control+R loaded or a synthesizer switch saved them since.
	ringConf synthRing
	// privacy is what the Privacy and Security panel keeps beside its
	// controls, once it is made (see privacypanel.go).
	privacy *privacyPage
}

// settingsPanelKey is the panel key k opens (NVDA+Control+G, V, U, W, K, M,
// O, B or D), if any.
func settingsPanelKey(k key) (settingsPanelKind, bool) {
	if !k.nvda || !k.ctrl || k.shift || k.alt || k.meta {
		return 0, false
	}
	switch strings.ToLower(k.base) {
	case "g":
		return panelGeneral, true
	case "v":
		return panelSpeech, true
	case "u":
		return panelAudio, true
	case "w":
		return panelMagnifier, true
	case "k":
		return panelKeyboard, true
	case "m":
		return panelMouse, true
	case "d":
		return panelDocumentFormatting, true
	case "b":
		return panelBrowseMode, true
	case "o":
		return panelObjectPresentation, true
	}
	return 0, false
}

// panelSettingsOf are NVDA's settings now, as the panels read them.
func panelSettingsOf(st *nvdaState) panelSettings {
	return panelSettings{NVDASettings: st.settings, layout: st.layout, speechModes: slices.Clone(st.speechCycle), logon: st.logon,
		audio: st.audio, ring: ringNow(st), braille: st.brailleConf}
}

// voiceDictFile is the voice's speech dictionary's file name, as the Speech
// panel names it: OneCore's, for the synth settings ring's voice
// (createVoiceDictFileName's "{synth}-{voice}.dic"), or with No speech,
// which has no voice setting, "silence.dic" (VoiceSpeechDictDefinition.load's
// "{synth}.dic").
func voiceDictFile(st *nvdaState) string {
	if synthSilent(st) {
		return synthDrivers[synthSilence].name + ".dic"
	}
	return "oneCore-" + ringVoice(st) + ".dic"
}

// voiceDictKey is the voice dictionary's key in NVDASettings.VoiceDictionaries:
// the ring's voice, or "silence" for No speech's silence.dic.
func voiceDictKey(st *nvdaState) string {
	if synthSilent(st) {
		return synthDrivers[synthSilence].name
	}
	return ringVoice(st)
}

// openSettingsPanel opens NVDA's settings dialog on panel kind, focus on its
// first control, its values the settings as they are now.
func openSettingsPanel(a *announcer, kind settingsPanelKind) {
	d := &settingsPanel{pages: map[settingsPanelKind]*settingsPage{}, base: panelSettingsOf(a.nvda), voiceDict: voiceDictFile(a.nvda),
		nvda: a.nvda, shownSynth: synthOf(a.nvda), ringConf: ringNow(a.nvda)}
	showPanel(d, kind)
	d.focus = firstControl(d)
	a.nvda.settingsPanel = d
	saySettingsControl(a, d)
}

// settingsPanelOpened is the result for the agent of opening NVDA's
// settings dialog on panel kind.
func settingsPanelOpened(kind settingsPanelKind) string {
	note := ""
	if len(settingsPanels[kind].ctls) == 0 {
		note = " (none of that panel's controls is simulated: focus is on the categories list)"
	}
	return "NVDA opened its settings dialog on its " + settingsPanels[kind].title + " panel" + note + ": keys go to it (Tab and Shift+Tab between the categories list, the panel's controls and the buttons; arrows in the categories list, or Control+Tab, switch panels; Space toggles a check box or a check list item, typing goes into an edit box, arrows change a combo box, a spin control or a slider (a slider also takes PageUp / PageDown and Home / End) or move in a check list; Enter is OK, applying the settings without saving them (NVDA+Control+C saves), Escape or Alt+F4 is Cancel, dropping them)."
}

// showPanel shows category kind's panel, made from the settings the dialog
// opened with the first time it is shown (_getCategoryPanel), as it was
// left after.
func showPanel(d *settingsPanel, kind settingsPanelKind) {
	p, ok := d.pages[kind]
	if !ok {
		p = &settingsPage{ctls: settingsPanels[kind].ctls}
		for _, c := range p.ctls {
			p.vals = append(p.vals, c.get(d.base))
			text := ""
			if c.getText != nil {
				text = c.getText(d.base)
			}
			p.texts = append(p.texts, text)
			p.sel = append(p.sel, 0) // Select(0)
		}
		d.pages[kind] = p
		d.shown = append(d.shown, kind)
		if kind == panelPrivacy {
			makePrivacyPage(d, p)
		}
		if kind == panelAdvanced {
			p.scratchpadButton = p.vals[ctlIndex(p.ctls, scratchpadLabel)] == 1
		}
	}
	d.kind, d.ctls, d.vals, d.texts, d.sel = kind, p.ctls, p.vals, p.texts, p.sel
}

// firstControl is where focus goes into the shown panel: its first enabled
// control, or the categories list when none is simulated.
func firstControl(d *settingsPanel) int {
	if order := panelTabOrder(d); order[1] >= 0 {
		return order[1]
	}
	return panelCategories
}

// ctlShown reports whether control c is there in d (see panelCtl's shown).
func ctlShown(d *settingsPanel, c panelCtl) bool { return c.shown == nil || c.shown(d) }

// applyLive applies control i of d's shown panel, a driver setting, to the
// synthesizer as it changes (DriverSettingChanger: OneCore's settings, the
// synth settings ring's values, at once).
func applyLive(d *settingsPanel, i int) {
	c := d.ctls[i]
	if !c.live || d.nvda == nil {
		return
	}
	s := panelSettingsOf(d.nvda)
	c.set(&s, d.vals[i])
	d.nvda.ring = s.ring
}

// ctlApplyNote is when a change in control c of d takes effect, for the
// agent.
func ctlApplyNote(d *settingsPanel, c panelCtl) string {
	if c.live {
		return "applied at once, as NVDA's synthesizer settings are (the synth settings ring has it); Cancel puts it back, NVDA+Control+C saves"
	}
	return panelApplyNote(d)
}

// panelTabOrder is the controls focus reaches, in order: the categories
// list, the panel's enabled controls, then OK and Cancel.
func panelTabOrder(d *settingsPanel) []int {
	out := []int{panelCategories}
	if ownDialog(d) {
		out = nil // a speech dictionary dialog or the symbols one has no categories list
	}
	for i, c := range d.ctls {
		if ctlShown(d, c) && (c.enabled == nil || c.enabled(d)) {
			out = append(out, i)
		}
	}
	if d.profiles != nil && !profilesHasOK(d) {
		return append(out, panelCancel) // Close alone
	}
	return append(out, panelOK, panelCancel)
}

// choiceLabel is combo box option or check list item ch's label in loc, in
// dialog d.
func choiceLabel(loc *nvdalocale.Locale, d *settingsPanel, ch panelChoice) string {
	switch {
	case ch.dflt != nil:
		return nvdalocale.TNamed(loc, "", ch.id, map[string]string{"default": nvdalocale.T(loc, ch.dflt.ctx, ch.dflt.id)})
	case ch.voiceDict:
		return nvdalocale.TF(loc, ch.ctx, ch.id, d.voiceDict)
	case ch.region != "":
		return nvdalocale.TNamed(loc, "math", "{lang} ({code})", map[string]string{"lang": ch.id, "code": ch.region})
	case ch.langName:
		return languageName(loc, normalizeLang(ch.id))
	case ch.brailleAuto:
		return nvdalocale.TNamed(loc, ch.ctx, ch.id, map[string]string{"name": preset.NVDAMathAutoBrailleCode(nvdalocale.Code(loc))})
	case ch.autoTable != 0:
		t := preset.NVDABrailleAutoTable(nvdalocale.Code(loc), ch.autoTable == brailleOutputTable)
		return nvdalocale.TNamed(loc, ch.ctx, ch.id, map[string]string{"name": nvdalocale.T(loc, "", t.Name)})
	case ch.lc != "":
		desc := ch.id
		if !ch.raw {
			desc = nvdalocale.T(loc, ch.ctx, ch.id)
		}
		return nvdalocale.TNamed(loc, "", "{desc}, {lc}", map[string]string{"desc": desc, "lc": ch.lc})
	case ch.level > 0:
		return nvdalocale.TNamed(loc, ch.ctx, ch.id, map[string]string{"i": strconv.Itoa(ch.level)})
	case ch.raw:
		return ch.id
	}
	return nvdalocale.T(loc, ch.ctx, ch.id)
}

// ctlChoices are combo box c's options in dialog d, as they are now.
func ctlChoices(d *settingsPanel, c panelCtl) []panelChoice {
	if c.choicesOf != nil {
		return c.choicesOf(d)
	}
	return c.choices
}

// panelTitle is category kind's title in loc.
func panelTitle(loc *nvdalocale.Locale, kind settingsPanelKind) string {
	p := settingsPanels[kind]
	return nvdalocale.T(loc, p.titleCtx, p.title)
}

// ctlLabel is control c's label in loc, with its access key's "&".
func ctlLabel(loc *nvdalocale.Locale, c panelCtl) string {
	if c.label == "" {
		return "" // a read-only text box: not gettext's header
	}
	return nvdalocale.T(loc, c.labelCtx, c.label) + c.labelSuffix
}

// NodeIDs of the dialog's objects, to tell whether focus moved: each
// panel's controls and their items have their own.
const (
	nodeOK          = 700
	nodeCancel      = 701
	nodeMsgYes      = 720
	nodeMsgNo       = 721
	nodeMsgOK       = 722
	nodeCategory    = 900   // + the category's place
	nodeControl     = 10000 // + the category's place * 1000 + the control's * 10 (+ 1 + an item's)
	nodeMsgFirst    = nodeMsgYes
	nodeMsgLast     = nodeMsgOK
	nodeControlStep = 10
)

// settingsDialogTitle is d's title in loc, as NVDASettingsDialog's
// _getDialogTitle makes it: "NVDA Settings: <category> (<profile>)", the
// profile being edited (config.conf.profiles[-1]) or, with none, or on a
// panel of a base-only section (General, Magnifier, Remote Access, Math,
// Add-on Store, Privacy and Security), "normal configuration".
func settingsDialogTitle(loc *nvdalocale.Locale, d *settingsPanel) string {
	if ownDialog(d) {
		return ownWindowTitle(loc, d)
	}
	profile := nvdalocale.T(loc, "", "normal configuration")
	switch d.kind {
	case panelGeneral, panelMagnifier, panelAddonStore, panelRemote, panelMath, panelPrivacy:
	default:
		if d.nvda != nil && editedProfileName(d.nvda) != "" {
			profile = editedProfileName(d.nvda)
		}
	}
	return nvdalocale.T(loc, "", "NVDA Settings") + ": " + panelTitle(loc, d.kind) + " (" + profile + ")"
}

// settingsControlElement is d's focused control as NVDA sees it, in loc.
func settingsControlElement(loc *nvdalocale.Locale, d *settingsPanel) *preset.FocusedElement {
	str := func(s string) *string { return &s }
	num := func(n int) *int { return &n }
	if m := d.msg; m != nil {
		ctx := []preset.ContextItem{{Role: "dialog", Name: m.title, Description: m.text}}
		yes, no := "Yes", "No"
		if m.okCancel {
			yes, no = "OK", "Cancel"
		}
		switch {
		case !m.yesNo:
			return &preset.FocusedElement{Role: str("button"), Name: str(nvdalocale.T(loc, "", "OK")), NodeID: nodeMsgOK, Context: ctx}
		case m.no:
			return &preset.FocusedElement{Role: str("button"), Name: str(nvdalocale.T(loc, "", no)), NodeID: nodeMsgNo, Context: ctx}
		}
		return &preset.FocusedElement{Role: str("button"), Name: str(nvdalocale.T(loc, "", yes)), NodeID: nodeMsgYes, Context: ctx}
	}
	if m := d.menu; m != nil {
		return popupMenuElement(loc, m)
	}
	if d.dict != nil {
		return dictControlElement(loc, d)
	}
	if d.symbols != nil {
		return symbolsControlElement(loc, d)
	}
	if d.synth != nil {
		return synthControlElement(loc, d)
	}
	if d.profiles != nil {
		return profilesControlElement(loc, d)
	}
	if d.gestures != nil {
		return gesturesControlElement(loc, d)
	}
	p := settingsPanels[d.kind]
	title := panelTitle(loc, d.kind)
	ctx := []preset.ContextItem{{Role: "dialog", Name: settingsDialogTitle(loc, d)}}
	switch d.focus {
	case panelOK:
		return &preset.FocusedElement{Role: str("button"), Name: str(nvdalocale.T(loc, "", "OK")), NodeID: nodeOK, Context: ctx}
	case panelCancel:
		return &preset.FocusedElement{Role: str("button"), Name: str(nvdalocale.T(loc, "", "Cancel")), NodeID: nodeCancel, Context: ctx}
	case panelCategories:
		// A list view (SysListView32) labelled by "&Categories:"; its items
		// say their place (ListItem's positionInfo).
		label := nvdalocale.T(loc, "", categoriesLabel)
		name, _ := stripAccel(label)
		list := preset.ContextItem{Role: "list", Name: name}
		list.State.KeyShortcuts = accelOf(label)
		kinds := panelKinds(d)
		pos := slices.Index(kinds, d.kind) + 1
		return &preset.FocusedElement{Role: str("listitem"), Name: str(title), NodeID: nodeCategory + int(d.kind),
			PosInSet: num(pos), SetSize: num(len(kinds)), NVDAPosInSet: pos, NVDASetSize: len(kinds),
			Context: append(ctx, list)}
	}
	ctx = append(ctx, preset.ContextItem{Role: "tabpanel", Name: title})
	if p.description != "" {
		desc := nvdalocale.T(loc, p.descriptionCtx, p.description)
		if p.descriptionHeader != "" {
			desc = nvdalocale.T(loc, "", p.descriptionHeader) + "\n" + desc
		}
		ctx[len(ctx)-1].Description = desc
	}
	c := d.ctls[d.focus]
	if c.group != "" {
		ctx = append(ctx, preset.ContextItem{Role: "group", Name: nvdalocale.T(loc, c.groupCtx, c.group)})
	}
	label := ctlLabel(loc, c)
	name, _ := stripAccel(label)
	id := nodeControl + int(d.kind)*1000 + d.focus*nodeControlStep
	v := d.vals[d.focus]
	if c.kind == ctlCheckList {
		// The list, labelled, and its selected item, a check box
		// (ListCtrlAccessible).
		list := preset.ContextItem{Role: "list", Name: name}
		list.State.KeyShortcuts = accelOf(label)
		i := d.sel[d.focus]
		fe := &preset.FocusedElement{Role: str("checkbox"), Name: str(choiceLabel(loc, d, c.choices[i])), NodeID: id + 1 + i,
			Context: append(ctx, list)}
		fe.Checked = str(strconv.FormatBool(v&(1<<i) != 0))
		return fe
	}
	fe := &preset.FocusedElement{Name: str(name), NodeID: id, Context: ctx}
	fe.KeyShortcuts = accelOf(label)
	switch c.kind {
	case ctlCheck:
		fe.Role, fe.Checked = str("checkbox"), str(strconv.FormatBool(v == 1))
	case ctlCombo:
		collapsed := false
		fe.Role, fe.Expanded, fe.Win32 = str("combobox"), &collapsed, true
		if v >= 0 { // a list with no selection has no value
			fe.Value = str(choiceLabel(loc, d, ctlChoices(d, c)[v]))
		}
	case ctlButton:
		fe.Role = str("button")
	case ctlText:
		// A read-only multi-line edit with no label of its own, showing its
		// text.
		text := nvdalocale.T(loc, "", c.text)
		if c.textOf != nil {
			text = c.textOf(loc, d)
		}
		fe.Role, fe.Value = str("textbox"), str(text)
		fe.ReadOnly, fe.Multiline = true, true
	case ctlEdit:
		// A single-line edit, labelled, its value the text.
		fe.Role, fe.Value = str("textbox"), str(d.texts[d.focus])
	case ctlSlider:
		// A trackbar: its value the position (MSAA's).
		fe.Role, fe.Value = str("slider"), str(strconv.Itoa(v))
	case ctlSpin:
		text := strconv.Itoa(v)
		if d.spinText != nil {
			text = string(d.spinText)
		}
		fe.Role, fe.Value = str("spinbutton"), str(text)
	}
	return fe
}

// isMessageNode reports whether fe is a message box's button.
func isMessageNode(fe *preset.FocusedElement) bool {
	return fe != nil && fe.NodeID >= nodeMsgFirst && fe.NodeID <= nodeMsgLast
}

// saySettingsControl says d's focused control, as NVDA speaks a focus change
// (or what changed in it) since the control it spoke last. The dialog is
// the same window whichever panel it shows: its title changing isn't
// spoken.
func saySettingsControl(a *announcer, d *settingsPanel) {
	if d.gestures != nil {
		gesturesFocusTree(d) // see gesturesdialog.go
	}
	cur := settingsControlElement(localeOf(a), d)
	prev := d.last
	if d.gestures != nil {
		// A tree view item: NVDA's last tree level (oldTreeLevel) is kept
		// across all its speech.
		cur.TrackTreeLevel, cur.LastTreeLevel = true, a.nvda.treeLevel
		defer func() {
			if prev == nil || prev.NodeID != cur.NodeID {
				a.nvda.treeLevel = preset.NVDATreeLevelAfter(settingsOf(a), cur, a.nvda.treeLevel)
			}
		}()
	}
	// (A speech dictionary dialog's entry dialog is a window of its own,
	// whose title is spoken.)
	if !ownDialog(d) && prev != nil && !isMessageNode(prev) && !isMessageNode(cur) && len(prev.Context) > 0 && len(cur.Context) > 0 {
		p := *prev
		p.Context = slices.Clone(prev.Context)
		p.Context[0] = cur.Context[0]
		prev = &p
	}
	// From a speech dictionary dialog's list to one of its items, the list
	// isn't new: NVDA's old focus line has the old focus too.
	if ownDialog(d) && prev != nil && (prev.NodeID == nodeDictListEmpty || prev.NodeID == nodeSymListEmpty) && len(cur.Context) == 2 && cur.Context[1].Role == "list" {
		p := *prev
		p.Context = cur.Context
		prev = &p
	}
	// Focus coming to an edit box from another of the dialog's controls
	// selects its text (Windows' dialog manager, for an edit taking
	// DLGC_HASSETSEL), which NVDA reads "selected <text>"
	// (getPreselectedTextSpeech) instead of its line. Back from a message
	// box, its selection is as it was; put there by SetFocus (setFocus),
	// nothing is selected.
	spoken := cur
	if d.msg == nil && d.focus >= 0 && d.ctls[d.focus].kind == ctlEdit && (prev == nil || prev.NodeID != cur.NodeID) {
		switch {
		case d.setFocus:
			d.editSel = false
		case prev == nil || !isMessageNode(prev):
			d.editSel = d.texts[d.focus] != ""
		}
		if d.editSel {
			c := *cur
			c.Value = nil
			spoken = &c
		}
	}
	loc := localeOf(a)
	items := preset.AnnounceNVDA(loc, settingsOf(a), spoken, prev)
	if spoken != cur {
		if i := len(items) - 1; i >= 0 && items[i] == nvdalocale.T(loc, "", "blank") {
			items = items[:i] // there is text: it's said selected
		}
		items = append(items, nvdalocale.TF(loc, "", "selected %s", d.texts[d.focus]))
	}
	sayNVDA(a, items...)
	d.last = cur
	d.setFocus = false
}

// panelApplyNote is when a change in d takes effect, for the agent.
func panelApplyNote(d *settingsPanel) string {
	switch {
	case d.dict != nil && d.dict.entry != nil:
		return "taken by the entry dialog's OK"
	case d.dict != nil:
		return "applied by OK"
	case d.symbols != nil && d.symbols.add != nil:
		return "taken by the Add Symbol dialog's OK"
	case d.symbols != nil:
		return "applied by OK, which saves it at once"
	case d.synth != nil:
		return "OK switches NVDA's synthesizer to it"
	case d.profiles != nil:
		return profilesApplyNote(d)
	case d.gestures != nil:
		return "saved by OK"
	}
	return "applied by OK, not saved: NVDA+Control+C saves"
}

// editKey handles k in edit box c, its caret at the end of its text: a
// typed character is added (replacing the text while it is all selected;
// echoed as NVDA echoes typing), Backspace takes the last one off (or all of
// a selected text, spelling the last character as NVDA does), and Up and Down arrow, which can't move
// in a single line, have NVDA say its line.
func editKey(a *announcer, d *settingsPanel, k key, name string) string {
	text := []rune(d.texts[d.focus])
	switch {
	case (k.base == "ArrowDown" || k.base == "ArrowUp") && k.plain():
		d.editSel = false
		if docBlank(string(text)) {
			sayNVDA(a, nvdalocale.T(localeOf(a), "", "blank"))
		} else {
			sayNVDA(a, string(text))
		}
		return name + ": the edit box has one line, which NVDA read."
	case k.base == "Backspace" && k.plain():
		switch {
		case len(text) == 0:
			return name + ": the edit box is empty."
		case d.editSel:
			// NVDA spells the one character before the caret, which
			// Tab's select-all left at the end; the selection goes.
			sayNVDA(a, spellChar(a, []rune{text[len(text)-1]}, 0)...)
			text, d.editSel = nil, false
		default:
			r := text[len(text)-1]
			text = text[:len(text)-1]
			sayNVDA(a, spellChar(a, []rune{r}, 0)...)
		}
	case (k.plain() || k.shift) && (singleChar(k) || k.base == "Space"):
		r, _ := typedRune(k)
		if d.editSel {
			text, d.editSel = nil, false
		}
		text = append(text, r)
		if preset.NVDATypedCharactersOf(a.nvda.settings) != preset.NVDAEchoOff {
			sayNVDA(a, spellChar(a, []rune{r}, 0)...)
		}
	default:
		return name + ": that key does nothing in the edit box (only typing at its end, Backspace and the Up and Down arrows are simulated)."
	}
	d.texts[d.focus] = string(text)
	if changed := d.ctls[d.focus].changed; changed != nil {
		changed(d) // EVT_TEXT (the symbol pronunciation dialog's filter and replacement)
	}
	d.last = settingsControlElement(localeOf(a), d)
	return name + ": edited the text (" + panelApplyNote(d) + ")."
}

// commitSpin ends typing in the focused spin control: its number is what was
// typed, kept in its range (as the control does when focus leaves it).
func commitSpin(d *settingsPanel) {
	if d.spinText == nil || d.focus < 0 {
		d.spinText = nil
		return
	}
	c := d.ctls[d.focus]
	if n, err := strconv.Atoi(string(d.spinText)); err == nil {
		d.vals[d.focus] = max(c.min, min(n, c.max))
	}
	d.spinText = nil
}

// settingsPanelName is the shown panel's name for the agent ("NVDA's
// Document Formatting settings").
func settingsPanelName(d *settingsPanel) string {
	if ownDialog(d) {
		return "NVDA's " + ownWindowTitle(nil, d)
	}
	return "NVDA's " + settingsPanels[d.kind].title + " settings"
}

// switchCategory shows category kind, with focus on the categories list
// (onList) or in the panel.
func switchCategory(a *announcer, d *settingsPanel, kind settingsPanelKind, onList bool) string {
	commitSpin(d)
	showPanel(d, kind)
	name := settingsPanelName(d)
	if onList {
		d.focus = panelCategories
		saySettingsControl(a, d)
		return name + ": the dialog shows that panel (" + panelControlsNote(d) + "); focus is on the categories list."
	}
	d.focus = firstControl(d)
	saySettingsControl(a, d)
	return name + ": the dialog shows that panel (" + panelControlsNote(d) + ") with focus in it."
}

// panelControlsNote says whether the shown panel has controls simulated.
func panelControlsNote(d *settingsPanel) string {
	if len(d.ctls) == 0 {
		return "none of its controls is simulated: Tab goes from the list to OK"
	}
	return "Tab goes from the list into it"
}

// settingsPanelKeyPressed handles key k while the dialog is open, and returns what
// to report back.
func settingsPanelKeyPressed(a *announcer, buf *vbuf, k key) string {
	d := a.nvda.settingsPanel
	// NVDA's report commands, at the focused control (see nvdawindow.go).
	if cmd := windowReportCommand(k); cmd != reportNone {
		return nvdaWindowReport(a, settingsWindow(localeOf(a), d), cmd, a.nvda.repeats)
	}
	// Alt+F4 (WM_CLOSE) closes the active window as Escape does: a wx
	// dialog's close handler presses its Cancel button (SettingsDialog's
	// and MultiCategorySettingsDialog's onCancel, dropping unsaved
	// changes; the entry, Add Symbol, profile and synthesizer dialogs'
	// wx.ID_CANCEL), Close where that is the escape button (the triggers
	// dialog, the Configuration Profiles dialog), and a message box takes
	// its fallback action, Escape's (gui.message.MessageDialog.
	// _onCloseEvent, vetoed where Escape does nothing). Over a popup menu
	// Alt+F4 isn't simulated, as in NVDA's menu (see popupMenuKey).
	if k.altF4() && d.menu == nil {
		k = key{base: "Escape"}
	}
	if d.msg != nil {
		return panelMessageKey(a, d, k)
	}
	if d.menu != nil {
		// A popup menu over the dialog (see popupmenu.go).
		return popupMenuKey(a, d, k)
	}
	name := settingsPanelName(d)
	if d.dict != nil && d.dict.entry == nil && d.focus == dictList {
		// The dictionary dialog's list (see speechdictdialog.go).
		if msg, ok := dictListKey(a, d, k); ok {
			return msg
		}
	}
	if d.symbols != nil && d.symbols.add == nil && d.focus == symList {
		// The symbol pronunciation dialog's list (see symbolsdialog.go).
		if msg, ok := symbolsListKey(a, d, k); ok {
			return msg
		}
	}
	if d.profiles != nil {
		// The Configuration Profiles dialog's lists and default button (see
		// profilesdialog.go).
		d.profiles.buf = buf // the document focus goes back to as it closes
		if msg, ok := profilesKey(a, d, k); ok {
			return msg
		}
	}
	if d.gestures != nil {
		// The Input Gestures dialog's tree (see
		// gesturesdialog.go).
		if msg, ok := gesturesKey(a, d, k); ok {
			return msg
		}
	}
	switch {
	case k.base == "Escape" && !k.ctrl && !k.alt && !k.nvda:
		return closeSettingsPanel(a, buf, d, false)
	case d.synth != nil && gestureID(k) == gestureID(parseKey("NVDA+control+s")):
		// MultiInstanceErrorWithDialog: the open dialog is focused.
		d.last = nil
		saySettingsControl(a, d)
		return name + " is already open: NVDA focused it."
	case d.profiles == nil && gestureID(k) == gestureID(parseKey("NVDA+control+p")):
		// activateConfigProfilesDialog (see profilesdialog.go).
		return profilesCommand(a, buf)
	case !ownDialog(d) && gestureID(k) == gestureID(parseKey("NVDA+control+s")):
		// The settings dialog is modeless: the script opens the dialog over it.
		return openSynthOverPanel(a, d, false)
	case k.nvda || k.meta:
		return name + " dialog is open: that command isn't simulated there, and the key didn't reach the page."
	case k.alt && !k.ctrl && singleChar(k):
		r, _ := utf8.DecodeRuneInString(strings.ToLower(k.base))
		return accessKeyPressed(a, d, r, name)
	case k.base == "Tab" && k.ctrl && !k.alt && ownDialog(d):
		return name + ": Control+Tab does nothing in this dialog (it has no categories), and it didn't reach the page."
	case k.base == "Tab" && k.ctrl && !k.alt:
		// onCharHook: the next or previous category, wrapping.
		kinds := panelKinds(d)
		i := slices.Index(kinds, d.kind)
		next := (i + 1) % len(kinds)
		if k.shift {
			next = (i - 1 + len(kinds)) % len(kinds)
		}
		return switchCategory(a, d, kinds[next], d.focus == panelCategories)
	case k.base == "Tab" && !k.ctrl && !k.alt:
		commitSpin(d)
		order := panelTabOrder(d)
		i := max(0, slices.Index(order, d.focus))
		if k.shift {
			i = (i - 1 + len(order)) % len(order)
		} else {
			i = (i + 1) % len(order)
		}
		d.focus = order[i]
		saySettingsControl(a, d)
		return name + ": focus moved to the next control."
	case k.base == "Enter" && !k.ctrl && !k.alt && d.focus >= 0 && d.ctls[d.focus].kind == ctlButton:
		// A focused button takes Enter, not the dialog's default one.
		return pressPanelButton(a, d, d.ctls[d.focus], name)
	case k.base == "Enter" && !k.ctrl && !k.alt && d.focus >= 0 && d.ctls[d.focus].kind == ctlText && d.ctls[d.focus].act != nil:
		// The Speech panel's Synthesizer edit: Enter is Change...
		// (_enterTriggersOnChangeSynth), not OK.
		return d.ctls[d.focus].act(a, d)
	case k.base == "Enter" && !k.ctrl && !k.alt:
		commitSpin(d)
		return closeSettingsPanel(a, buf, d, d.focus != panelCancel)
	case k.base == "Space" && k.plain() && (d.focus == panelOK || d.focus == panelCancel):
		return closeSettingsPanel(a, buf, d, d.focus == panelOK)
	}
	if d.focus == panelCategories {
		kinds := panelKinds(d)
		i := slices.Index(kinds, d.kind)
		switch {
		case (k.base == "ArrowDown" || k.base == "ArrowUp") && k.plain():
			step := 1
			if k.base == "ArrowUp" {
				step = -1
			}
			if i+step < 0 || i+step >= len(kinds) {
				return name + ": no more categories that way in the list."
			}
			i += step
		case k.base == "Home" && k.plain():
			i = 0
		case k.base == "End" && k.plain():
			i = len(kinds) - 1
		default:
			return name + ": that key does nothing in the categories list, and it didn't reach the page."
		}
		if kinds[i] == d.kind {
			return name + ": that category is already chosen."
		}
		return switchCategory(a, d, kinds[i], true)
	}
	if d.focus < 0 {
		return name + ": that key does nothing on the button, and it didn't reach the page."
	}
	c := d.ctls[d.focus]
	switch c.kind {
	case ctlCheck:
		if k.base == "Space" && k.plain() {
			d.vals[d.focus] = 1 - d.vals[d.focus]
			if c.toggled != nil {
				return c.toggled(a, d)
			}
			applyLive(d, d.focus)
			saySettingsControl(a, d)
			return name + ": toggled the check box (" + ctlApplyNote(d, c) + ")."
		}
	case ctlCombo:
		choices := ctlChoices(d, c)
		old := d.vals[d.focus]
		step := map[string]int{"ArrowDown": 1, "ArrowRight": 1, "ArrowUp": -1, "ArrowLeft": -1}
		if s, ok := step[k.base]; ok && k.plain() {
			v := d.vals[d.focus] + s
			if v < 0 || v >= len(choices) {
				return name + ": no more options that way in the combo box."
			}
			d.vals[d.focus] = v
		} else if (k.base == "Home" || k.base == "End") && k.plain() {
			d.vals[d.focus] = 0
			if k.base == "End" {
				d.vals[d.focus] = len(choices) - 1
			}
		} else {
			break
		}
		if c.changed != nil && d.vals[d.focus] != old {
			c.changed(d)
		}
		applyLive(d, d.focus)
		saySettingsControl(a, d)
		return name + ": chose another option in the combo box (" + ctlApplyNote(d, c) + ")."
	case ctlSpin:
		return spinKey(a, d, c, k, name)
	case ctlSlider:
		return sliderKey(a, d, c, k, name)
	case ctlCheckList:
		return checkListKey(a, d, c, k, name)
	case ctlEdit:
		return editKey(a, d, k, name)
	case ctlButton:
		if k.base == "Space" && k.plain() {
			return pressPanelButton(a, d, c, name)
		}
	case ctlRadioBox:
		if msg, ok := radioKey(a, d, c, k, name); ok {
			return msg
		}
	}
	return name + ": that key does nothing here, and it didn't reach the page."
}

// accessKeyPressed is Alt with access key r in d. Controls sharing the key
// (a radio box's radio buttons each have their own): each press goes to
// the next one after the focused control, wrapping. A lone one is used as
// well: a check box toggled, a radio button chosen, a speech dictionary
// dialog's button pressed (a settings panel's buttons have no access key).
// A radio box's own label goes to its chosen radio button.
func accessKeyPressed(a *announcer, d *settingsPanel, r rune, name string) string {
	loc := localeOf(a)
	type hit struct{ ctl, item int } // item: a radio button's, -1 for the control
	var hits []hit
	order := panelTabOrder(d)
	pos := func(h hit) int { return slices.Index(order, h.ctl)*1000 + h.item + 1 }
	for _, i := range order {
		label := ""
		switch {
		case i == panelCategories:
			label = nvdalocale.T(loc, "", categoriesLabel)
		case i >= 0:
			label = ctlLabel(loc, d.ctls[i])
		}
		if _, acc := stripAccel(label); label != "" && acc == r {
			hits = append(hits, hit{i, -1})
		}
		if i >= 0 && d.ctls[i].kind == ctlRadioBox {
			for j, ch := range d.ctls[i].choices {
				if _, acc := stripAccel(nvdalocale.T(loc, ch.ctx, ch.id)); acc == r {
					hits = append(hits, hit{i, j})
				}
			}
		}
	}
	if len(hits) == 0 {
		return name + ": no control has that access key."
	}
	commitSpin(d)
	at := slices.Index(order, d.focus) * 1000
	if d.focus >= 0 && d.ctls[d.focus].kind == ctlRadioBox {
		at += d.vals[d.focus] + 1
	}
	h := hits[0]
	for _, x := range hits {
		if pos(x) > at {
			h = x
			break
		}
	}
	d.focus = h.ctl
	switch {
	case h.item >= 0:
		// Focus on a radio button (an auto radio button) chooses it.
		d.vals[h.ctl] = h.item
		saySettingsControl(a, d)
		return name + ": chose that radio button (" + panelApplyNote(d) + ")."
	case len(hits) == 1 && h.ctl >= 0 && d.ctls[h.ctl].kind == ctlCheck:
		d.vals[h.ctl] = 1 - d.vals[h.ctl]
		if t := d.ctls[h.ctl].toggled; t != nil {
			return t(a, d)
		}
		applyLive(d, h.ctl)
		saySettingsControl(a, d)
		return name + ": toggled that check box (" + ctlApplyNote(d, d.ctls[h.ctl]) + ")."
	case len(hits) == 1 && h.ctl >= 0 && d.ctls[h.ctl].act != nil:
		// BM_CLICK: the button takes focus as it is pressed; what it
		// opens or focuses is spoken.
		d.accessFrom, d.last = d.last, settingsControlElement(loc, d)
		defer func() { d.accessFrom = nil }()
		return pressPanelButton(a, d, d.ctls[h.ctl], name)
	}
	saySettingsControl(a, d)
	return name + ": focus moved to that control."
}

// pressPanelButton presses button c (Restore defaults), focus staying on it;
// NVDA says nothing, as setting the controls' values fires no event. A
// button opening a window of NVDA's that isn't simulated does nothing.
func pressPanelButton(a *announcer, d *settingsPanel, c panelCtl, name string) string {
	if c.act != nil {
		return c.act(a, d)
	}
	if c.press == nil {
		return name + ": " + c.label + " opens a window of NVDA's (or Windows') that isn't simulated: nothing happened, focus is still on the button."
	}
	c.press(d)
	return name + ": pressed " + c.label + ": the panel's controls are back to NVDA's defaults, " +
		"applied by OK (not saved: NVDA+Control+C saves)."
}

// checkListKey handles k in check list box c: the arrows, Home and End move
// between its items, Space toggles the selected one.
func checkListKey(a *announcer, d *settingsPanel, c panelCtl, k key, name string) string {
	i := d.sel[d.focus]
	switch {
	case (k.base == "ArrowDown" || k.base == "ArrowUp") && k.plain():
		next := i + 1
		if k.base == "ArrowUp" {
			next = i - 1
		}
		if next < 0 || next >= len(c.choices) {
			return name + ": no more items that way in the list."
		}
		d.sel[d.focus] = next
	case (k.base == "Home" || k.base == "End") && k.plain():
		d.sel[d.focus] = 0
		if k.base == "End" {
			d.sel[d.focus] = len(c.choices) - 1
		}
	case k.base == "Space" && k.plain():
		d.vals[d.focus] ^= 1 << i
		saySettingsControl(a, d)
		// _onSpeechModesListChange: unchecking talk asks first.
		if c.label == speechModesLabel && c.choices[i].id == "talk" && d.vals[d.focus]&(1<<i) == 0 {
			focus := d.focus
			openPanelMessage(a, d, &panelMessage{
				title: nvdalocale.T(localeOf(a), "", "Warning"),
				text: nvdalocale.T(localeOf(a), "", "You did not choose Talk as one of your speech mode options. "+
					"Please note that this may result in no speech output at all. Are you sure you want to continue?"),
				yesNo: true,
				onNo:  func() { d.vals[focus] |= 1 << i },
			})
			return name + ": unchecked talk; NVDA's \"Warning\" message box asks whether to continue (Yes keeps it unchecked, No checks it again)."
		}
		return name + ": toggled that item (applied by OK, not saved: NVDA+Control+C saves)."
	default:
		return name + ": that key does nothing in the list, and it didn't reach the page."
	}
	saySettingsControl(a, d)
	return name + ": moved to another item in the list."
}

// openPanelMessage opens message box m over d, focus on its first button.
func openPanelMessage(a *announcer, d *settingsPanel, m *panelMessage) {
	d.msg = m
	saySettingsControl(a, d)
}

// panelMessageKey handles k while a message box is open over d: Enter or
// Space presses the focused button (Yes, No or OK), Y and N (with Alt or
// not) Yes and No, Escape OK (a Yes/No box has no Cancel; an OK/Cancel box's
// Escape is Cancel, and Y and N do nothing); Tab, Shift+Tab and the arrows
// move between its two buttons. Closing it, focus goes back to
// the control it had.
func panelMessageKey(a *announcer, d *settingsPanel, k key) string {
	m := d.msg
	where := "its settings dialog"
	if ownDialog(d) {
		where = "its " + ownWindowTitle(nil, d) + " dialog"
	}
	press := func(no bool) string {
		d.msg = nil
		if m.after != nil {
			return m.after(m.yesNo && no)
		}
		switch {
		case m.yesNo && no && m.onNo != nil:
			m.onNo()
		case m.yesNo && !no && m.onYes != nil:
			m.onYes()
		case !m.yesNo && m.onOK != nil:
			m.onOK()
		}
		saySettingsControl(a, d)
		if !m.yesNo {
			return "NVDA closed its \"" + m.title + "\" message box: back in " + where + ", nothing applied."
		}
		if no {
			return "NVDA's \"" + m.title + "\" message box: answered No, back in " + where + "."
		}
		return "NVDA's \"" + m.title + "\" message box: answered Yes, back in " + where + "."
	}
	plain := !k.ctrl && !k.nvda && !k.meta
	switch {
	case (k.base == "Enter" || k.base == "Space") && plain && !k.alt:
		return press(m.no)
	case !m.yesNo && k.base == "Escape" && plain && !k.alt:
		return press(false)
	case m.okCancel && k.base == "Escape" && plain && !k.alt:
		return press(true) // Cancel
	case m.yesNo && !m.okCancel && plain && (strings.EqualFold(k.base, "y") || strings.EqualFold(k.base, "n")):
		return press(strings.EqualFold(k.base, "n"))
	case m.yesNo && plain && !k.alt && slices.Contains([]string{"Tab", "ArrowLeft", "ArrowRight", "ArrowUp", "ArrowDown"}, k.base):
		m.no = !m.no
		saySettingsControl(a, d)
		return "NVDA's \"" + m.title + "\" message box: focus moved to the other button."
	}
	return "NVDA's \"" + m.title + "\" message box is open over " + where + ": that key does nothing there, and it didn't reach the page."
}

// spinKey handles k in spin control c: the arrows step its number, a digit
// types one (replacing the number, selected, at first), Backspace deletes.
func spinKey(a *announcer, d *settingsPanel, c panelCtl, k key, name string) string {
	switch {
	case (k.base == "ArrowUp" || k.base == "ArrowDown") && k.plain():
		commitSpin(d)
		v := d.vals[d.focus] + 1
		if k.base == "ArrowDown" {
			v = d.vals[d.focus] - 1
		}
		if v < c.min || v > c.max {
			return name + ": the spin control is at its limit."
		}
		d.vals[d.focus] = v
		saySettingsControl(a, d)
		return name + ": changed the number (applied by OK, not saved: NVDA+Control+C saves)."
	case k.base == "Backspace" && k.plain():
		if d.spinText == nil {
			// The number is selected: Backspace deletes it all.
			sayNVDA(a, strconv.Itoa(d.vals[d.focus]))
			d.spinText = []rune{}
		} else if len(d.spinText) > 0 {
			r := d.spinText[len(d.spinText)-1]
			d.spinText = d.spinText[:len(d.spinText)-1]
			sayNVDA(a, spellChar(a, []rune{r}, 0)...)
		} else {
			return name + ": the spin control is empty."
		}
		d.last = settingsControlElement(localeOf(a), d)
		return name + ": deleted from the spin control."
	case k.plain() && len(k.base) == 1 && k.base[0] >= '0' && k.base[0] <= '9':
		if d.spinText == nil {
			d.spinText = []rune{}
		}
		d.spinText = append(d.spinText, rune(k.base[0]))
		if preset.NVDATypedCharactersOf(a.nvda.settings) != preset.NVDAEchoOff {
			sayNVDA(a, spellChar(a, []rune{rune(k.base[0])}, 0)...)
		}
		d.last = settingsControlElement(localeOf(a), d)
		return name + ": typed into the spin control (kept in its range as focus leaves it)."
	}
	return name + ": that key does nothing in the spin control."
}

// invalidPanel is the message box NVDA shows when a panel shown can't be
// saved (_validateAllPanels, the first panel in the order they were shown
// whose isValid refuses: VoiceSettingsPanel's fewer than two speech modes,
// AudioPanel's no sound split mode, KeyboardSettingsPanel's no NVDA key,
// AdvancedPanel's text paragraph regular
// expression that doesn't compile, whose message formats detail in), with its
// message in English for the agent; nil when all can.
func invalidPanel(loc *nvdalocale.Locale, d *settingsPanel) (*panelMessage, string) {
	for _, kind := range d.shown {
		invalid := settingsPanels[kind].invalid
		if invalid == nil {
			continue
		}
		msg, option, detail := invalid(d.pages[kind])
		if msg == "" {
			continue
		}
		message := nvdalocale.T(loc, "", msg)
		if detail != "" {
			message, msg = nvdalocale.TF(loc, "", msg, detail), fmt.Sprintf(msg, detail)
		}
		text := nvdalocale.TNamed(loc, "", "{message}\n\nCategory: \"{category}\"\nOption: \"{option}\"", map[string]string{
			"message":  message,
			"category": panelTitle(loc, kind),
			"option":   nvdalocale.T(loc, "", option),
		})
		return &panelMessage{title: nvdalocale.T(loc, "", "Invalid configuration"), text: text}, msg
	}
	return nil, ""
}

// savedSettings are s with d's panels saved (onSave): each control whose
// value differs from what s gives it writes its setting (every control, on
// a panel with saveAll), on a panel whose onSave writes (the Advanced
// panel's only as advancedSaves says).
func savedSettings(s panelSettings, d *settingsPanel) panelSettings {
	for kind := range panelCount {
		p, ok := d.pages[kind]
		if !ok {
			continue
		}
		if saves := settingsPanels[kind].saves; saves != nil && !saves(p) {
			continue
		}
		for i, c := range p.ctls {
			if c.live {
				continue // the driver's, applied as it changed (onSave's saveSettings saves the driver as it is)
			}
			if settingsPanels[kind].saveAll || c.get(s) != p.vals[i] || p.vals[i] < 0 {
				c.set(&s, p.vals[i])
			}
			if c.getText != nil && (settingsPanels[kind].saveAll || c.getText(s) != p.texts[i]) {
				c.setText(&s, p.texts[i])
			}
		}
	}
	return s
}

// saveSettingsPanel saves d's panels to NVDA's settings, keyboard layout,
// speech modes and audio state. The Math panel, when shown, then gives
// MathCAT the math settings anew (its onSave's
// MathCATUserPreferences.fromNVDAConfig().apply()); the Document
// Navigation panel loads cppjieba with the Word Segmentation Standard
// Chinese (its postSave's textUtils._wordSeg.initialize()).
func saveSettingsPanel(st *nvdaState, d *settingsPanel) {
	s := savedSettings(panelSettingsOf(st), d)
	savePrivacy(st, d, &s)
	st.settings, st.layout, st.speechCycle, st.logon, st.audio = s.NVDASettings, s.layout, s.speechModes, s.logon, s.audio
	st.brailleConf = s.braille
	if _, ok := d.pages[panelMath]; ok {
		applyMathSettings(st)
	}
	if _, ok := d.pages[panelDocumentNavigation]; ok {
		loadJieba(st, false)
	}
}

// wordSegNote is what closing the settings dialog with OK adds for the
// Word Segmentation Standard the Document Navigation panel saved, if shown:
// Legacy (Uniscribe) isn't simulated.
func wordSegNote(st *nvdaState, d *settingsPanel) string {
	if _, ok := d.pages[panelDocumentNavigation]; !ok ||
		preset.NVDAInertOf(st.settings, preset.NVDAWordSegmentationStandard) != wordSegStandardUniscribe {
		return ""
	}
	return " Its Word Segmentation Standard is Legacy (Uniscribe), which the simulation doesn't have: Uniscribe's word breaks are Windows' own (ScriptBreak, native code with no port), so words still follow Unicode (ICU)."
}

// uiaInChromiumNote is what closing the settings dialog with OK adds for
// the Advanced panel, if shown, leaving "Use UIA with Microsoft Edge and
// other Chromium based browsers when available:" at Yes: NVDA would read
// Chrome through UI Automation (_isUIAWindowHelper), which the simulation
// doesn't have.
func uiaInChromiumNote(st *nvdaState, d *settingsPanel) string {
	if _, ok := d.pages[panelAdvanced]; !ok ||
		preset.NVDAInertOf(st.settings, preset.NVDAAllowUIAInChromium) != uiaInChromiumYes {
		return ""
	}
	return " Its \"Use UIA with Microsoft Edge and other Chromium based browsers when available\" is Yes, which the simulation doesn't have: NVDA would read Chrome through UI Automation (UIA browse mode), not IAccessible2, so the page is still read as with IAccessible2 (Default (Only when necessary))."
}

// closeSettingsPanel closes d: with ok (OK, onOk) the panels shown are
// checked and saved (onSave), else (Cancel) dropped. NVDA speaks the
// document's focus again either way. A panel that can't be saved keeps the
// dialog open, with NVDA's message box saying why.
func closeSettingsPanel(a *announcer, buf *vbuf, d *settingsPanel, ok bool) string {
	if d.dict != nil {
		return closeDictDialog(a, buf, d, ok)
	}
	if d.symbols != nil {
		return closeSymbolsDialog(a, buf, d, ok)
	}
	if d.synth != nil {
		return closeSynthDialog(a, buf, d, ok)
	}
	if d.profiles != nil {
		return closeProfilesDialog(a, d, ok)
	}
	if d.gestures != nil {
		return closeGesturesDialog(a, buf, d, ok)
	}
	st := a.nvda
	name := settingsPanelName(d)
	if ok {
		if m, why := invalidPanel(localeOf(a), d); m != nil {
			openPanelMessage(a, d, m)
			why = strings.ToLower(why[:1]) + strings.TrimSuffix(why[1:], ".")
			return "NVDA didn't save: its \"" + m.title + "\" message box says " + why + " (Enter closes it, back in the dialog)."
		}
		if msg := confirmLogLevel(a, buf, d); msg != "" {
			return msg
		}
		saveSettingsPanel(st, d)
		if _, shown := d.pages[panelTouch]; shown {
			// TouchInteractionPanel.onSave: setTouchSupport(touch.enabled).
			nvdaTouchSync(a, st)
		}
	} else if _, shown := d.pages[panelSpeech]; shown {
		// VoiceSettingsPanel.onDiscard: the synthesizer loads its settings
		// back from the configuration (loadSettings), dropping what the
		// Speech panel's driver settings changed.
		st.ring = ringValuesFrom(st.ring, d.ringConf)
	}
	if !ok {
		discardPrivacy(a, st, d) // PrivacyAndSecuritySettingsPanel.onDiscard
	}
	st.settingsPanel = nil
	returnToDocument(a, buf)
	if ok {
		return "NVDA applied " + name + " (OK; NVDA+Control+C saves it) and closed its settings dialog, back in the document." + wordSegNote(st, d) + uiaInChromiumNote(st, d)
	}
	return "NVDA closed its settings dialog without applying " + name + " (Cancel), back in the document."
}

// sliderKey handles k in slider c (EnhancedInputSlider.onSliderChar, the
// trackbar's own Left and Right): Up and Right add one, Down and Left take
// one away, PageUp and PageDown a page, Home goes to the most and End to
// the least, each kept in its range. NVDA says the new value.
func sliderKey(a *announcer, d *settingsPanel, c panelCtl, k key, name string) string {
	v := d.vals[d.focus]
	if !k.plain() {
		return name + ": that key does nothing on the slider."
	}
	switch k.base {
	case "ArrowUp", "ArrowRight":
		v++
	case "ArrowDown", "ArrowLeft":
		v--
	case "PageUp":
		v += c.page
	case "PageDown":
		v -= c.page
	case "Home":
		v = c.max
	case "End":
		v = c.min
	default:
		return name + ": that key does nothing on the slider."
	}
	v = max(c.min, min(v, c.max))
	if v == d.vals[d.focus] {
		return name + ": the slider is at its limit."
	}
	d.vals[d.focus] = v
	applyLive(d, d.focus)
	saySettingsControl(a, d)
	return name + ": moved the slider (" + ctlApplyNote(d, c) + ")."
}
