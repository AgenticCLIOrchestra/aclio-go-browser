package session

import (
	"slices"
	"strings"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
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
	messageNVDA(a, nvdalocale.TNamed(localeOf(a), "", "Speech mode {mode}",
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

// stalledSayAll is which say all at the caret is waiting, its speech dropped
// by the speech mode (nvdaState's sayAllWaiting).
type stalledSayAll int

const (
	sayAllNotWaiting   stalledSayAll = iota
	sayAllDocWaiting                 // the browse mode document's
	sayAllFieldWaiting               // the focused field's
)

// sayAllDropped reports whether NVDA's speech mode drops say all's speech,
// which then never reaches the synthesizer (speech.speak): in off and beeps
// mode always; in on-demand mode unless the say all was started from a
// script (SayAllHandler.startedFromScript: NVDA+Down arrow, Numpad plus, the
// table say all, but not the say all of a page that loads). Say all moves
// the caret or the review cursor only from a CallbackCommand at the start
// of each chunk's speech (say-all:lineReached), which asks for the next
// chunk too, so a say all whose speech is dropped moves nothing and stalls
// (see stallSayAll). With the No speech synthesizer the speech reaches it,
// but it reaches no index (silence's speak notifies nothing), so no
// CallbackCommand runs either: say all stalls the same way, whatever the
// speech mode (see synthdialog.go).
func sayAllDropped(st *nvdaState, fromScript bool) bool {
	if synthSilent(st) {
		return true
	}
	switch speechOf(st) {
	case preset.NVDASpeechOff, preset.NVDASpeechBeeps:
		return true
	case preset.NVDASpeechOnDemand:
		return !fromScript && modeOf(st) != action.NVDAModeInputHelp && !st.underInputHelp
	}
	return false
}

// stallSayAll records what NVDA gives for a say all whose speech the speech
// mode drops (sayAllDropped): in beeps mode one beep, for the first chunks
// speakWithoutPauses hands to speech.speak (those up to the first pause, or
// ten of them, or all of them as finish flushes them), whose
// CallbackCommand never runs, so no other chunk follows; in off and
// on-demand mode nothing. Say all is left running, waiting (waiting, for
// skim reading: the next key stops it, as cancelSpeech does, see
// cutOffForKey), and the cursor stays where it was.
func stallSayAll(a *announcer, waiting stalledSayAll) {
	st := a.nvda
	st.sayAllChunks = nil
	st.sayAllWaiting = waiting
	st.stallSilent = synthSilent(st)
	if speechOf(st) == preset.NVDASpeechBeeps {
		a.said = append(a.said, preset.Announcement{Text: "(beep)", NVDA: true})
	}
}

// stalledResult is the action result for a say all whose speech the speech
// mode dropped: what reads and moves says nothing and moves nothing.
func stalledResult(st *nvdaState, what string) string {
	heard := "said nothing"
	if speechOf(st) == preset.NVDASpeechBeeps {
		heard = "beeped once"
	}
	stallSilent := st.stallSilent
	st.stallSilent = false
	if synthSilent(st) {
		return "NVDA's say all " + heard + " and read nothing: its synthesizer is No speech, which speaks nothing and reaches no index, and say all moves " + what +
			" only as each chunk's speech starts, so it didn't move. Say all waits until the next key stops it."
	}
	if stallSilent {
		return "NVDA's say all " + heard + " and read nothing: its say all configuration profile's synthesizer is No speech, which speaks nothing and reaches no index, and say all moves " + what +
			" only as each chunk's speech starts, so it didn't move. Say all waits until the next key stops it, which exits the profile (" + activeProfileNote(st) + ")."
	}
	return "NVDA's say all " + heard + " and read nothing: speech mode " + string(speechOf(st)) +
		" drops its speech, and say all moves " + what + " only as each chunk's speech starts, so it didn't move. Say all waits until the next key stops it."
}

// speechFilter applies NVDA's speech mode to items, which NVDA speaks as
// utterances separate utterances (speak calls): off says nothing; beeps
// beeps once per utterance instead (recorded as "(beep)"); on-demand says
// nothing unless a reporting command speaks, or while input help is on
// (speech.speak lets everything through then, inputCore.manager's
// isInputHelpActive: what input help says, and anything else that comes
// meanwhile, a focus change or a live region); talk says them. Only NVDA's share is affected: what VoiceOver says stays, and
// NVDA's sounds (the browse / focus mode sounds) play in any speech mode.
func speechFilter(st *nvdaState, items []preset.Announcement, utterances int) []preset.Announcement {
	mode := speechOf(st)
	if mode == preset.NVDASpeechTalk || (mode == preset.NVDASpeechOnDemand && (st.onDemand || modeOf(st) == action.NVDAModeInputHelp || st.underInputHelp)) {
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
