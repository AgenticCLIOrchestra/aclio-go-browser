package session

import "github.com/agenticcliorchestra/aclio-go-browser/preset"

// nvdaUserDicts is st's NVDA's user speech dictionaries as a function of
// text (preset.NVDAProcessSpeechDicts): its settings' temporary
// dictionary, the voice's for the synth settings ring's voice, and the
// default one, as speechDictHandler.processText applies them before the
// builtin one (builtinDict). nil for no NVDA (NVDA's defaults: no
// entries).
func nvdaUserDicts(st *nvdaState) func(string) string {
	if st == nil {
		return nil
	}
	s := st.settings
	if len(s.TemporaryDictionary) == 0 && len(s.VoiceDictionaries) == 0 && len(s.DefaultDictionary) == 0 {
		return nil
	}
	voice := ringVoices[0]
	if st.ring.set {
		voice = ringVoices[st.ring.voice]
	}
	return func(text string) string { return preset.NVDAProcessSpeechDicts(s, voice, text) }
}

// keepSpeechDictEntries puts from's speech dictionaries' entries in s: they
// are NVDA's .dic files (the temporary one in memory), not its
// configuration, so going back to a configuration (core.resetConfiguration)
// leaves them as they are; only which dictionaries are used
// (speech.speechDictionaries) goes back.
func keepSpeechDictEntries(s *preset.NVDASettings, from preset.NVDASettings) {
	s.DefaultDictionary, s.VoiceDictionaries, s.TemporaryDictionary = from.DefaultDictionary, from.VoiceDictionaries, from.TemporaryDictionary
}
