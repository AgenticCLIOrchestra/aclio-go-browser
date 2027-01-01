package session

import (
	"strconv"

	"github.com/agenticcliorchestra/aclio-go-browser/nvdalocale"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// NVDA's synth settings ring (synthSettingsRing, globalCommands'
// next/previousSynthSetting and increase/decreaseSynthSetting): the
// default synthesizer's settings that are in the ring, those of OneCore
// (NVDA's default on Windows 10 and 11, with prosody options): Voice, Rate,
// Rate boost, Pitch, Volume, starting on Rate (initialSettingsRingSetting).
// NVDA+Control+ArrowRight / ArrowLeft move to the next / previous setting,
// NVDA+Control+ArrowUp / ArrowDown change it by its step (5),
// NVDA+Control+Page Up / Page Down by twice its large step (20), each
// saying "<setting> <value>" ("Rate 55"). The numbers start at 50 (the
// settings' default), between 0 and 100; Rate boost is on or off; the
// voices are OneCore's English (United States) ones. The settings change
// nothing else: the simulation's speech has no rate, pitch or voice. They are
// the driver's: the Speech panel's voice controls show them and change them
// at once (settingspanel.go), and the No speech synthesizer has none, the
// ring then saying "No settings" (synthdialog.go). They are config.conf's,
// so the configuration profile being edited gets them, and a profile's are
// loaded as it is activated (see profiles.go).

// synthRing is the ring's position and OneCore's settings' values: those in
// the ring, and "Natural pause after punctuation" (punctuationSilence, on by
// default; availableInSettingsRing False), which the Speech panel shows.
// They are OneCore's (config.conf's speech.oneCore section), kept while
// another synthesizer speaks (see synthdialog.go).
type synthRing struct {
	current             int // index into ringSettings
	voice               int // index into ringVoices
	rate, pitch, volume int
	set                 bool // initialised (the zero value isn't NVDA's)
	rateBoost           bool
	noPunctuationPause  bool // Natural pause after punctuation off
}

// ringSettings are the ring's settings, in OneCore's order, by display
// name (NVDA's "synth setting" context).
var ringSettings = []string{"Voice", "Rate", "Rate boost", "Pitch", "Volume"}

// ringVoices are OneCore's English (United States) voices.
var ringVoices = preset.NVDAOneCoreVoices

// ringInitial is the setting the ring starts on, Rate
// (initialSettingsRingSetting).
const ringInitial = 1

// ringOf is st's ring, initialised to NVDA's defaults the first time.
func ringOf(st *nvdaState) *synthRing {
	r := &st.ring
	if !r.set {
		*r = defaultRing()
	}
	return r
}

// defaultRing is the ring as NVDA starts it: OneCore's defaults, on Rate.
func defaultRing() synthRing {
	return synthRing{set: true, current: ringInitial, rate: 50, pitch: 50, volume: 50}
}

// ringNow is st's ring as it is, NVDA's defaults when unset, st unchanged.
func ringNow(st *nvdaState) synthRing {
	return ringOrDefault(st.ring)
}

// ringOrDefault is r as it is, NVDA's defaults when unset.
func ringOrDefault(r synthRing) synthRing {
	if !r.set {
		return defaultRing()
	}
	return r
}

// ringValuesFrom is r with from's settings' values, its position kept (the
// driver's loadSettings, which leaves the ring where it is).
func ringValuesFrom(r, from synthRing) synthRing {
	if !from.set {
		from = defaultRing()
	}
	if r.set {
		from.current = r.current
	}
	return from
}

// ringValue is the current setting's value as NVDA reports it, in loc.
func ringValue(loc *nvdalocale.Locale, r *synthRing) string {
	switch r.current {
	case 0:
		return ringVoices[r.voice]
	case 1:
		return strconv.Itoa(r.rate)
	case 2:
		if r.rateBoost {
			return nvdalocale.T(loc, "", "on")
		}
		return nvdalocale.T(loc, "", "off")
	case 3:
		return strconv.Itoa(r.pitch)
	}
	return strconv.Itoa(r.volume)
}

// ringChange changes the current setting by step (a voice by one, rate
// boost to on for up and off for down), within its bounds.
func ringChange(r *synthRing, step int) {
	clamp := func(v int) int { return max(0, min(100, v+step)) }
	switch r.current {
	case 0:
		d := 1
		if step < 0 {
			d = -1
		}
		r.voice = max(0, min(len(ringVoices)-1, r.voice+d))
	case 1:
		r.rate = clamp(r.rate)
	case 2:
		r.rateBoost = step > 0
	case 3:
		r.pitch = clamp(r.pitch)
	default:
		r.volume = clamp(r.volume)
	}
}

// synthRingKey handles the ring's keys (desktop gesture ids), saying
// "<setting> <value>", and reports false for any other key.
func synthRingKey(a *announcer, id string) (string, bool) {
	moves := map[string]int{"NVDA+control+rightArrow": 1, "NVDA+control+leftArrow": -1}
	steps := map[string]int{"NVDA+control+upArrow": 5, "NVDA+control+downArrow": -5,
		"NVDA+control+pageUp": 20, "NVDA+control+pageDown": -20}
	var move, step int
	found := false
	for g, m := range moves {
		if gestureID(parseKey(g)) == id {
			move, found = m, true
		}
	}
	for g, s := range steps {
		if gestureID(parseKey(g)) == id {
			step, found = s, true
		}
	}
	if !found {
		return "", false
	}
	loc := localeOf(a)
	if synthOf(a.nvda) == synthSilence {
		// No speech has no settings: the ring has none (its settings None),
		// so each key says NO_SETTINGS_MSG, which No speech doesn't speak.
		messageNVDA(a, nvdalocale.T(loc, "", "No settings"))
		return "NVDA's synth settings ring has no settings: NVDA's synthesizer is No speech, which has none, so nothing changed (and NVDA's \"No settings\" wasn't heard); the key didn't reach the page.", true
	}
	r := ringOf(a.nvda)
	if move != 0 {
		r.current = (r.current + move + len(ringSettings)) % len(ringSettings)
	} else {
		ringChange(r, step)
	}
	messageNVDA(a, nvdalocale.T(loc, "synth setting", ringSettings[r.current])+" "+ringValue(loc, r))
	return "NVDA's synth settings ring: the setting changed (the simulation's speech has no rate, pitch or voice, so nothing else did); the key didn't reach the page.", true
}
