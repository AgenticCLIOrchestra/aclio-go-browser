package session

import (
	"fmt"
	"strconv"
)

// VoiceOver's speech settings in the rotor (VO-Command-Shift-arrows):
//
//   - Apple's "Change the VoiceOver voice on Mac"
//     (https://support.apple.com/guide/voiceover/unac009/mac): "press and
//     hold VO-Command-Shift, press the Right Arrow key until you hear the
//     setting you want to adjust, then press the Up Arrow or Down Arrow key
//     to adjust the setting. Release the keys to apply the new setting."
//     Rate, Pitch and Volume, and switching to another voice (Left Arrow
//     until "Voice", then Down Arrow).
//   - macOS 10.13's changed commands (cpvokysdelta): "VO-Command-Shift-Left
//     Arrow or Right Arrow: Cycle through speech settings (such as voice,
//     rate, or pitch) in the rotor"; "VO-Command-Shift-Up Arrow or Down
//     Arrow: Increase or decrease the current speech setting (such as voice,
//     rate, or pitch) in the rotor".
//   - The 10.8 guide (_1207): the cycle starts at the setting adjusted last
//     ("If the last adjustment you made was to pitch, that's the first
//     setting you hear; for example, 'Pitch 50 percent.'"); the settings are
//     voice, rate, pitch, volume and intonation, and "The new settings are
//     applied only to the default voice."
//
// The settings are VoiceOver's alone, for the session: NVDA's synth
// settings ring (synthring.go) is apart. The first Left / Right Arrow of a
// press (VO-Command-Shift held: no other key or action since) says the setting
// adjusted last, Rate before any, as "<Setting> <value>" ("Rate 50
// percent"); the next ones move to the next / previous setting, round the
// ring. Up / Down Arrow change the setting by voSpeechStep within 0-100 and
// say the new value; at a limit, and on the one voice, VoiceOver plays its
// boundary sound and says nothing. Low confidence: the settings' order, the
// step, the voice's name and what a limit says. They change nothing else:
// the simulation's speech is text, with no rate, pitch, volume or voice.

// voSpeechSettings are the speech settings in the rotor, in order (low
// confidence on the order).
var voSpeechSettings = [voSpeechCount]string{"Voice", "Rate", "Pitch", "Volume", "Intonation"}

// voSpeechVoices are the voices the Voice setting goes through: one, its
// name a guess (low confidence; Apple's example voices aren't printed).
var voSpeechVoices = []string{"Samantha"}

const (
	// voSpeechRate is the Rate setting's index in voSpeechSettings, the
	// one a fresh session starts on.
	voSpeechRate = 1
	// voSpeechVoice is the Voice setting's index.
	voSpeechVoice = 0
	// voSpeechCount is the number of settings.
	voSpeechCount = 5
	// voSpeechStep is how much Up / Down Arrow change a percentage (low
	// confidence).
	voSpeechStep = 10
	// voSpeechDefault is every percentage's starting value.
	voSpeechDefault = 50
)

// voSpeechRotor is VoiceOver's speech settings, on its voState.
type voSpeechRotor struct {
	set bool // initialised (the zero value isn't VoiceOver's)
	// current is the setting the rotor is on, last the one adjusted last
	// (indexes into voSpeechSettings).
	current, last int
	// held is on while VO-Command-Shift is held: the last key was one of
	// the speech rotor's (voSpeechRelease and voSpeechAction clear it).
	held bool
	// ran is on when the key being handled was a speech rotor key
	// (voSpeechRelease lets go of the hold when it wasn't).
	ran bool
	// voice indexes voSpeechVoices; values are the percentages, by setting.
	voice  int
	values [voSpeechCount]int
}

// voSpeechRotorOf is a's speech settings, made the first time.
func voSpeechRotorOf(a *announcer) *voSpeechRotor {
	if a.vo == nil {
		a.vo = newVOState(a)
	}
	s := &a.vo.speech
	if !s.set {
		*s = voSpeechRotor{set: true, current: voSpeechRate, last: voSpeechRate}
		for i := range s.values {
			s.values[i] = voSpeechDefault
		}
	}
	return s
}

// voSpeechArrow reports whether k is VO-Command-Shift with an arrow, the
// speech settings rotor's keys.
func voSpeechArrow(k key) bool {
	if !(k.cmd || k.meta) || !k.shift || k.ctrl || k.alt || k.nvda {
		return false
	}
	switch k.base {
	case "ArrowLeft", "ArrowRight", "ArrowUp", "ArrowDown":
		return true
	}
	return false
}

// voSpeechRelease lets go of VO-Command-Shift unless the key just handled was
// one of the speech rotor's as VoiceOver took it (with the VO lock on or from a
// User command set the key as written isn't the VO one): the next press
// starts at the setting adjusted last.
func voSpeechRelease(a *announcer) {
	if a.vo != nil && !a.vo.speech.ran {
		a.vo.speech.held = false
	}
}

// voSpeechAction lets go of VO-Command-Shift for an action of b's that isn't
// a press (perform); a press is voiceOverKey's.
func voSpeechAction(b *Browser) {
	a := b.announcer
	if a == nil {
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.vo != nil {
		a.vo.speech.held = false
	}
}

// voSpeechValue is setting i's value as VoiceOver says it: the voice's
// name, or the percentage ("50 percent").
func voSpeechValue(s *voSpeechRotor, i int) string {
	if i == voSpeechVoice {
		return voSpeechVoices[s.voice]
	}
	return strconv.Itoa(s.values[i]) + " percent"
}

// voSpeechUnaffected ends the key's results.
const voSpeechUnaffected = "The setting is VoiceOver's own, for the session; the speech text is unaffected (the simulation's speech is text, with no voice, rate, pitch, volume or intonation), and NVDA's synth settings are apart. " + voHandled

// voSpeechKey does VO-Command-Shift-arrow k (voSpeechArrow) and reports
// what happened.
func voSpeechKey(a *announcer, k key) string {
	s := voSpeechRotorOf(a)
	first := !s.held
	s.ran = true
	s.held = true
	if first {
		s.current = s.last // the cycle starts at the setting adjusted last
	}
	name := voSpeechSettings[s.current]
	switch k.base {
	case "ArrowLeft", "ArrowRight":
		if !first {
			d := 1
			if k.base == "ArrowLeft" {
				d = len(voSpeechSettings) - 1
			}
			s.current = (s.current + d) % len(voSpeechSettings)
			name = voSpeechSettings[s.current]
		}
		value := voSpeechValue(s, s.current)
		sayVOOwn(a, name+" "+value)
		return fmt.Sprintf("VoiceOver's speech settings rotor is on %s, %s: VO+Command+Shift+ArrowUp / ArrowDown increase / decrease it, VO+Command+Shift+ArrowRight / ArrowLeft move to the next / previous setting. %s", name, value, voSpeechUnaffected)
	}
	up := k.base == "ArrowUp"
	changed := false
	if s.current == voSpeechVoice {
		v := s.voice - 1
		if !up {
			v = s.voice + 1
		}
		if v >= 0 && v < len(voSpeechVoices) {
			s.voice, changed = v, true
		}
	} else {
		v := s.values[s.current] - voSpeechStep
		if up {
			v = s.values[s.current] + voSpeechStep
		}
		v = max(0, min(100, v))
		if v != s.values[s.current] {
			s.values[s.current], changed = v, true
		}
	}
	if !changed {
		sayVO(a, voSoundBoundary)
		return fmt.Sprintf("VoiceOver's speech setting %s is at its limit (%s): it played its boundary sound and said nothing; nothing changed. %s", name, voSpeechValue(s, s.current), voHandled)
	}
	s.last = s.current
	value := voSpeechValue(s, s.current)
	sayVOOwn(a, value)
	return fmt.Sprintf("VoiceOver's speech setting %s changed to %s. %s", name, value, voSpeechUnaffected)
}
