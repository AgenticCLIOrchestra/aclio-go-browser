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
// NVDA+S cycles through (excludedSpeechModes), the synth settings ring's
// values (the synthesizer's rate, pitch, volume, voice and rate boost) and
// the audio ducking mode and sound split state NVDA+Shift+D and NVDA+Alt+S
// cycle (audioDuckingMode, soundSplitState), and the screen curtain's section
// (screenCurtain's enabled and warnOnLoad; see screencurtain.go), which a reset
// applies again: a curtain the configuration doesn't have enabled goes off. The saved copy starts as the
// preset's, as Run and Loop set them. NVDA's settings dialog applies its
// settings without saving them (only NVDA+Control+C, or
// saveConfigurationOnExit at exit, saves), so NVDA+Control+R undoes its
// changes too.
//
// A reset also restarts speech (speech.terminate and initialize), whose new
// SpeechState is in talk mode, and the synthesizer, whose new settings ring
// starts on its initial setting (Rate). NVDA's language (SetNVDALocale)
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
// defaults too) keeps them.

// nvdaConfig is NVDA's configuration as the simulation keeps it.
type nvdaConfig struct {
	settings    preset.NVDASettings
	layout      preset.NVDAKeyboardLayout
	speechCycle []preset.NVDASpeechMode
	ring        synthRing
	audio       audioState
	curtain     curtainConfig
}

// factoryConfig is NVDA's factory default configuration (its configSpec):
// its default settings, the desktop layout, no speech mode excluded from
// the cycle and the synthesizer's default settings.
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
	*savedConfig(st) = nvdaConfig{
		settings:    st.settings,
		layout:      st.layout,
		speechCycle: slices.Clone(st.speechCycle),
		ring:        st.ring,
		audio:       st.audio,
		curtain:     st.curtainConf,
	}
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
	st.ring, st.audio, st.curtainConf = c.ring, c.audio, c.curtain
	if st.ring.set {
		st.ring.current = ringInitial
	}
	st.speech = preset.NVDASpeechTalk
}

// configKey handles NVDA+Control+C and NVDA+Control+R (desktop gesture ids,
// repeats counting NVDA+Control+R's presses) and reports what to report
// back, false for any other key.
func configKey(a *announcer, st *nvdaState, id string, repeats int) (string, bool) {
	switch id {
	case gestureID(parseKey("NVDA+control+c")):
		saveConfig(st)
		sayNVDA(a, tr(a, "Configuration saved"))
		return "NVDA saved its configuration (its settings, keyboard layout, speech modes, synth settings, audio ducking, sound split and screen curtain): NVDA+Control+R now goes back to it. The key didn't reach the page.", true
	case gestureID(parseKey("NVDA+control+r")):
		switch repeats {
		case 0:
			resetConfig(st, false)
			applyCurtainConfig(a, st)
			sayNVDA(a, tr(a, "Configuration applied"))
			return "NVDA went back to its saved configuration (its settings, keyboard layout, speech modes, synth settings, audio ducking, sound split and screen curtain), and its speech mode to talk; the key didn't reach the page.", true
		case 2:
			resetConfig(st, true)
			applyCurtainConfig(a, st)
			sayNVDA(a, tr(a, "Configuration restored to factory defaults"))
			return "NVDA reset its configuration to its factory defaults (its settings, keyboard layout, speech modes, synth settings, audio ducking, sound split and screen curtain), and its speech mode to talk; the saved configuration is unchanged. The key didn't reach the page.", true
		}
		return "NVDA did nothing more (NVDA+Control+R pressed three times resets to factory defaults); the key didn't reach the page.", true
	}
	return "", false
}
