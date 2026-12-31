package session

import (
	"slices"

	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// NVDA's saved configuration (config.conf as saved to nvda.ini), and the
// keys that save it and go back to it (globalCommands'
// script_saveConfiguration and script_revertConfiguration, gui's
// onSaveConfigurationCommand, onRevertToSavedConfigurationCommand and
// onRevertToDefaultConfigurationCommand):
//   - NVDA+Control+C saves the configuration (config.conf.save()) and says
//     "Configuration saved".
//   - NVDA+Control+R reloads the saved configuration (core.resetConfiguration)
//     and says "Configuration applied"; pressed three times
//     (getLastScriptRepeatCount() == 2) it reloads NVDA's factory defaults
//     (resetConfiguration(factoryDefaults=True)) and says "Configuration
//     restored to factory defaults". The second press, and the fourth and
//     later, do nothing.
//
// The configuration here is what the simulation keeps of it: the settings
// (SetNVDASettings, NVDA+2 to NVDA+7, NVDA+P, NVDA+U, NVDA+M, NVDA+V, the
// settings dialog), the keyboard layout (keyboardLayout), the speech modes
// NVDA+S cycles through (excludedSpeechModes), the synthesizer (speech.synth,
// which the Select Synthesizer dialog changes; see synthdialog.go), the synth
// settings ring's values (OneCore's rate, pitch, volume, voice and rate
// boost, with its natural pause after punctuation, which the Speech panel
// changes too) and the audio ducking mode and sound split state NVDA+Shift+D and NVDA+Alt+S
// cycle (audioDuckingMode, soundSplitState), and the screen curtain's section
// (screenCurtain's enabled here, its warnOnLoad and playToggleSounds with the
// settings; see screencurtain.go), which a reset
// applies again: a curtain the configuration doesn't have enabled goes off,
// and the magnifier's (enabled, zoom, filter) and braille's (mode, tetherTo,
// autoScrollRate) sections (see magnifier.go): a reset stops the magnifier
// and starts it again if the configuration has it enabled. The saved copy starts as the
// preset's, as Run and Loop set them. NVDA's settings dialog applies its
// settings without saving them (only NVDA+Control+C, or
// saveConfigurationOnExit at exit, saves), so NVDA+Control+R undoes its
// changes too. The synthesizer's settings the Speech panel changes apply at
// once (DriverSettingChanger) and an open settings dialog's Cancel loads them
// back from the configuration (loadSettings): from what NVDA+Control+C saved
// or NVDA+Control+R loaded while it was open, if either was pressed
// (settingsPanel's ringConf).
//
// A reset also restarts speech (speech.terminate and initialize), whose new
// SpeechState is in talk mode, and the synthesizer (the configuration's,
// OneCore for factory defaults), whose new settings ring starts on its
// initial setting (Rate). NVDA's language (SetNVDALocale)
// isn't touched: the factory default, "Windows", is the machine's. Nor are the
// speech dictionaries' entries (NVDASettings' DefaultDictionary,
// VoiceDictionaries and TemporaryDictionary): they are NVDA's .dic files, not
// nvda.ini, so a reset keeps them (keepSpeechDictEntries); which dictionaries
// are used (speech.speechDictionaries) is saved and reset with the rest.
// Nor are the user symbol pronunciations (NVDASettings.UserSymbols): they
// are NVDA's symbols-<locale>.dic files, which the symbol pronunciation
// dialog's OK writes, and resetConfiguration only reloads
// characterProcessing (terminate, initialize), which reads them again as
// they are: NVDA+Control+C doesn't save them, NVDA+Control+R (factory
// defaults too) keeps them. Nor are the user's input gestures
// (NVDASettings.Gestures): they are gestures.ini, which the Input Gestures
// dialog's OK writes (see gesturesdialog.go), and resetConfiguration
// reloads it as it is (inputCore.manager.loadUserGestureMap), so
// NVDA+Control+R and factory defaults keep them. So do they the languages
// of the OneCore voices installed (NVDASettings.OneCoreVoiceLanguages),
// which are Windows', not NVDA's configuration, and Windows' Sticky Keys
// (NVDASettings.StickyKeys and its two flags).
//
// The configuration profiles (NVDASettings.Profiles; see profiles.go) stack
// over the normal configuration: what NVDA+Control+C saves as nvda.ini is
// the normal configuration (normalConfig), and each profile's changes go to
// its own file (save()'s dirty profiles, saveProfiles); the keys that change
// a setting with a profile edited change the profile, the synthesizer and
// its settings included (normalVoice is nvda.ini's). NVDA+Control+R (and
// factory defaults) empties the profile stack and drops the profiles'
// unsaved changes (config.conf.reset, resetProfiles); the profiles, their
// saved settings and their triggers stay.

// nvdaConfig is NVDA's configuration as the simulation keeps it.
type nvdaConfig struct {
	settings    preset.NVDASettings
	layout      preset.NVDAKeyboardLayout
	speechCycle []preset.NVDASpeechMode
	ring        synthRing
	synth       synthDriver // speech.synth
	audio       audioState
	curtain     curtainConfig
	magnifier   magnifierConfig
	braille     brailleConfig
}

// factoryConfig is NVDA's factory default configuration (its configSpec):
// its default settings, the desktop layout, no speech mode excluded from
// the cycle and the synthesizer's default settings ("auto": OneCore).
func factoryConfig() nvdaConfig {
	return nvdaConfig{settings: preset.NVDADefaults()}
}

// savedConfig is st's saved configuration: NVDA's factory defaults until the
// preset's are set or NVDA+Control+C saves.
func savedConfig(st *nvdaState) *nvdaConfig {
	if st.saved == nil {
		c := factoryConfig()
		st.saved = &c
	}
	return st.saved
}

// saveConfig saves st's configuration (NVDA+Control+C).
func saveConfig(st *nvdaState) {
	if d := st.settingsPanel; d != nil {
		// pre_configSave: the synthesizer saves its settings, those an open
		// Speech panel changed too, which its Cancel then loads.
		d.ringConf = ringNow(st)
	}
	voice := normalVoice(st) // nvda.ini's speech section, as the settings
	*savedConfig(st) = nvdaConfig{
		settings:    normalConfig(st), // nvda.ini: the profiles' files are written too (saveProfiles)
		layout:      st.layout,
		speechCycle: slices.Clone(st.speechCycle),
		ring:        voice.ring,
		synth:       voice.synth,
		audio:       st.audio,
		curtain:     st.curtainConf,
		magnifier:   st.magnifierConf,
		braille:     st.brailleConf,
	}
	saveProfiles(st)
}

// resetConfig puts back the saved configuration in st, or with
// factoryDefaults NVDA's factory defaults (core.resetConfiguration), and
// restarts speech in talk mode and the synth settings ring on its initial
// setting.
func resetConfig(st *nvdaState, factoryDefaults bool) {
	c := *savedConfig(st)
	if factoryDefaults {
		c = factoryConfig()
	}
	entries := st.settings
	st.settings, st.layout, st.speechCycle = c.settings, c.layout, slices.Clone(c.speechCycle)
	keepSpeechDictEntries(&st.settings, entries)
	st.settings.UserSymbols = entries.UserSymbols // NVDA's symbols-<locale>.dic files, not nvda.ini
	st.settings.Gestures = entries.Gestures       // gestures.ini, which loadUserGestureMap reloads as it is
	// The OneCore voices Windows has installed, not nvda.ini.
	st.settings.OneCoreVoiceLanguages = entries.OneCoreVoiceLanguages
	// Windows' Sticky Keys flags (stickykeys.go), not nvda.ini either.
	st.settings.StickyKeys = entries.StickyKeys
	st.settings.StickyKeysAudibleFeedback = entries.StickyKeysAudibleFeedback
	st.settings.StickyKeysLockModifiers = entries.StickyKeysLockModifiers
	st.ring, st.synth, st.audio, st.curtainConf = c.ring, c.synth, c.audio, c.curtain
	st.magnifierConf, st.brailleConf = c.magnifier, c.braille
	resetProfiles(st) // the stack emptied, the profiles' unsaved changes dropped
	if st.ring.set {
		st.ring.current = ringInitial
	}
	if d := st.settingsPanel; d != nil {
		d.ringConf = ringNow(st) // the synthesizer's settings as loaded
	}
	st.speech = preset.NVDASpeechTalk
	loadJieba(st, true) // core.resetConfiguration: textUtils._wordSeg.initialize()
}

// configKey handles NVDA+Control+C and NVDA+Control+R (desktop gesture ids,
// repeats counting NVDA+Control+R's presses) and reports what to report
// back, false for any other key.
func configKey(a *announcer, st *nvdaState, id string, repeats int) (string, bool) {
	switch id {
	case gestureID(parseKey("NVDA+control+c")):
		saveConfig(st)
		messageNVDA(a, tr(a, "Configuration saved"))
		return "NVDA saved its configuration (its settings, keyboard layout, speech modes, synthesizer and its settings, audio ducking, sound split, screen curtain, magnifier and braille): NVDA+Control+R now goes back to it. The key didn't reach the page.", true
	case gestureID(parseKey("NVDA+control+r")):
		switch repeats {
		case 0:
			resetConfig(st, false)
			applyResetConfig(a, st)
			messageNVDA(a, tr(a, "Configuration applied"))
			return "NVDA went back to its saved configuration (its settings, keyboard layout, speech modes, synthesizer and its settings, audio ducking, sound split, screen curtain, magnifier and braille), and its speech mode to talk; the key didn't reach the page.", true
		case 2:
			resetConfig(st, true)
			applyResetConfig(a, st)
			messageNVDA(a, tr(a, "Configuration restored to factory defaults"))
			return "NVDA reset its configuration to its factory defaults (its settings, keyboard layout, speech modes, synthesizer and its settings, audio ducking, sound split, screen curtain, magnifier and braille), and its speech mode to talk; the saved configuration is unchanged. The key didn't reach the page.", true
		}
		return "NVDA did nothing more (NVDA+Control+R pressed three times resets to factory defaults); the key didn't reach the page.", true
	}
	return "", false
}
