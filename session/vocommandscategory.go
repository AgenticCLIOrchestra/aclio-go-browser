package session

import "github.com/agenticcliorchestra/aclio-go-browser/preset"

// VoiceOver Utility's Commands category
// (https://support.apple.com/guide/voiceover/commands-category-voe7adb19917/mac):
// "Also control VoiceOver with" NumPad ("Use NumPad keys to control
// VoiceOver"), Option Key ("Use an Option key to control VoiceOver") and
// Trackpad ("Use trackpad gestures to control VoiceOver"), and "Which option
// key" (Apple, vo2681: "By default, use the right Option key. To use the
// left Option key or either Option key, click the 'Which option key' pop-up
// menu, then choose an option."). The preset sets them (preset.Preset's
// VoiceOverOptionKeyCommands, VoiceOverWhichOptionKey,
// VoiceOverNumPadCommander, VoiceOverTrackpadCommander).
//
//   - Each switch on starts the session with its toggle on: Option-key
//     commands (voState.optionKeys, VO-Shift-K), NumPad Commander
//     (voState.numPad, VO-Clear), Trackpad Commander (voState.trackpad, the
//     VO two-finger rotate). The toggles still flip them for the session.
//     Apple states no default for them; off, the zero value, is the
//     behaviour simulated before.
//   - "Which option key": while Option-key commands are on, an assigned
//     Option-key command runs only for the Option key on the side it picks
//     (voOptionKeyCommand). The other side's Option keys stay typed keys,
//     reaching the page and NVDA as when the commands are off (inferred,
//     medium confidence: Apple doesn't say, and on a Mac that key keeps its
//     Option meaning), so Left Option+E still types under "right". A bare
//     Option+ or Alt+ is the left key (key.rightAlt).
//
// NVDA is unaffected: it hears every Option key VoiceOver doesn't take, as
// before, and its own gestures are NVDASettings.Gestures.

// voCommanderSettings are VoiceOver's Commands category's "Also control
// VoiceOver with" switches and "Which option key", the zero value its
// defaults.
type voCommanderSettings struct {
	optionKeys, numPad, trackpad bool
	whichOption                  preset.VoiceOverWhichOptionKey
}

// newVOState is a's VoiceOver state as it starts: the Commands category's
// switches on as the preset set them.
func newVOState(a *announcer) *voState {
	s := a.voCommander
	return &voState{optionKeys: s.optionKeys, numPad: s.numPad, trackpad: s.trackpad}
}

// setVoiceOverCommander changes b's Commands category settings with set, on
// its announcer too. start, if not nil, is a switch's toggle, on as asked:
// it is set on VoiceOver's state too when there is one, and turned on, it
// makes that state (newVOState) when VoiceOver has none yet, since the keys
// and gestures that check the toggle find nothing on before VoiceOver first
// takes one.
func setVoiceOverCommander(b *Browser, set func(*voCommanderSettings), start func(*voState), on bool) {
	if a := b.announcer; a != nil {
		a.mu.Lock()
		defer a.mu.Unlock()
		set(&a.voCommander)
		switch {
		case start == nil:
		case a.vo != nil:
			start(a.vo)
		case on:
			a.vo = newVOState(a)
		}
	}
	set(&b.voiceOverCommander)
}

// SetVoiceOverOptionKeyCommands turns VoiceOver's Commands > "Also control
// VoiceOver with" Option Key on or off for b (preset.Preset's
// VoiceOverOptionKeyCommands; off by default): on, the session starts with
// Option-key commands on, as after VO+Shift+K.
func SetVoiceOverOptionKeyCommands(b *Browser, on bool) {
	setVoiceOverCommander(b, func(s *voCommanderSettings) { s.optionKeys = on }, func(v *voState) { v.optionKeys = on }, on)
}

// SetVoiceOverWhichOptionKey sets VoiceOver's Commands > "Which option key"
// for b (preset.Preset's VoiceOverWhichOptionKey; "" is "right", Apple's
// default): the Option key whose assigned commands run while Option-key
// commands are on.
func SetVoiceOverWhichOptionKey(b *Browser, w preset.VoiceOverWhichOptionKey) {
	setVoiceOverCommander(b, func(s *voCommanderSettings) { s.whichOption = w }, nil, false)
}

// SetVoiceOverNumPadCommander turns VoiceOver's Commands > "Also control
// VoiceOver with" NumPad on or off for b (preset.Preset's
// VoiceOverNumPadCommander; off by default): on, the session starts with
// NumPad Commander on, as after VO+Clear.
func SetVoiceOverNumPadCommander(b *Browser, on bool) {
	setVoiceOverCommander(b, func(s *voCommanderSettings) { s.numPad = on }, func(v *voState) { v.numPad = on }, on)
}

// SetVoiceOverTrackpadCommander turns VoiceOver's Commands > "Also control
// VoiceOver with" Trackpad on or off for b (preset.Preset's
// VoiceOverTrackpadCommander; off by default): on, the session starts with
// Trackpad Commander on, as after the VO two-finger rotate clockwise.
func SetVoiceOverTrackpadCommander(b *Browser, on bool) {
	setVoiceOverCommander(b, func(s *voCommanderSettings) { s.trackpad = on }, func(v *voState) { v.trackpad = on }, on)
}

// voOptionSideText says which Option key a's Option-key commands take, for
// a result.
func voOptionSideText(a *announcer) string {
	switch a.voCommander.whichOption {
	case preset.VoiceOverOptionKeyLeft:
		return `pressed with the left Option key ("Which option key" is left: Option+J, LeftOption+J or Alt+J; RightOption+ keys reach the page and NVDA as typed keys)`
	case preset.VoiceOverOptionKeyEither:
		return `pressed with either Option key ("Which option key" is either: Option+J, LeftOption+J or RightOption+J)`
	}
	return `pressed with the right Option key ("Which option key" is right, the default: RightOption+J or AltRight+J; Option+, LeftOption+ and Alt+ are the left key, which reaches the page and NVDA as a typed key)`
}

// voOptionSideTakes reports whether Option key k is on the side a's "Which
// option key" picks for Option-key commands (right by default).
func voOptionSideTakes(a *announcer, k key) bool {
	return a.voCommander.whichOption.Takes(k.rightAlt)
}
