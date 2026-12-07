package session

import (
	"slices"
	"strings"

	"github.com/agenticcliorchestra/aclio-go-browser/nvdalocale"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// The simulated NVDA's speech mode (NVDA's speech.SpeechMode), which applies
// in every NVDA mode: talk (the default), off, beeps or on-demand, cycled
// with NVDA+S as globalCommands' script_speechMode does. It changes only what
// NVDA says; VoiceOver is a separate screen reader and is unaffected.

// speechOf is st's speech mode, talk for the zero value.
func speechOf(st *nvdaState) preset.NVDASpeechMode {
	if st == nil || st.speech == "" {
		return preset.NVDASpeechTalk
	}
	return st.speech
}

// NVDASpeechMode is how b's simulated NVDA speaks: preset.NVDASpeechTalk
// until NVDA+S cycles it.
func NVDASpeechMode(b *Browser) preset.NVDASpeechMode {
	if b == nil {
		return preset.NVDASpeechTalk
	}
	return speechOf(b.nvda)
}

// SetNVDASpeechModes sets the speech modes NVDA+S cycles through on b (nil:
// all of them), as NVDA's excludedSpeechModes setting does. Run and Loop set
// the preset's (preset.AllowedNVDASpeechModes).
func SetNVDASpeechModes(b *Browser, modes []preset.NVDASpeechMode) {
	st := nvdaOf(b)
	if a := b.announcer; a != nil {
		a.mu.Lock()
		defer a.mu.Unlock()
	}
	st.speechCycle = slices.Clone(modes)
	savedConfig(st).speechCycle = slices.Clone(modes) // NVDA's saved ones too (see nvdaconfig.go)
}

// cycleSpeech moves to the next speech mode NVDA+S allows, in NVDA's order,
// and announces it ("Speech mode on-demand") in talk mode, as NVDA does
// before switching.
func cycleSpeech(a *announcer, st *nvdaState) {
	all := preset.NVDASpeechModes()
	allowed := st.speechCycle
	if allowed == nil {
		allowed = all
	}
	cur := slices.Index(all, speechOf(st))
	next := preset.NVDASpeechTalk
	found := false
	for _, after := range []bool{true, false} { // modes after the current one first
		for i, m := range all {
			if (i > cur) == after && slices.Contains(allowed, m) && m != speechOf(st) {
				next, found = m, true
				break
			}
		}
		if found {
			break
		}
	}
	st.speech = preset.NVDASpeechTalk
	sayNVDA(a, nvdalocale.TNamed(localeOf(a), "", "Speech mode {mode}",
		map[string]string{"mode": nvdalocale.T(localeOf(a), "speechModes", string(next))}))
	st.speech = next
}

// onDemand runs fn as one of NVDA's commands that report something
// (speakOnDemand in its source: say all, the review cursor's current line,
// word and character and its say all, input help), which NVDA speaks even in
// on-demand speech mode.
func onDemand(st *nvdaState, fn func()) {
	was := st.onDemand
	st.onDemand = true
	defer func() { st.onDemand = was }()
	fn()
}

// speechFilter applies NVDA's speech mode to items, which NVDA speaks as
// utterances separate utterances (speak calls): off says nothing; beeps
// beeps once per utterance instead (recorded as "(beep)"); on-demand says
// nothing unless a reporting command speaks; talk says them. Only NVDA's share is affected: what VoiceOver says stays, and
// NVDA's sounds (the browse / focus mode sounds) play in any speech mode.
func speechFilter(st *nvdaState, items []preset.Announcement, utterances int) []preset.Announcement {
	mode := speechOf(st)
	if mode == preset.NVDASpeechTalk || (mode == preset.NVDASpeechOnDemand && st.onDemand) {
		return items
	}
	out := make([]preset.Announcement, 0, len(items))
	spoke := false
	for _, it := range items {
		if !it.NVDA || strings.HasPrefix(it.Text, "(sound: ") {
			out = append(out, it)
			continue
		}
		spoke = true
		if it.VoiceOver {
			it.NVDA = false
			out = append(out, it)
		}
	}
	if spoke && mode == preset.NVDASpeechBeeps {
		// NVDA beeps once per speak call (speech.speak in beeps mode).
		for range max(utterances, 1) {
			out = append(out, preset.Announcement{Text: "(beep)", NVDA: true})
		}
	}
	return out
}
