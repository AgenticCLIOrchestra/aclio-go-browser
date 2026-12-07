package session

import (
	"strconv"

	"github.com/agenticcliorchestra/aclio-go-browser/nvdalocale"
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
// nothing else: the simulation's speech has no rate, pitch or voice.

// synthRing is the ring's position and its settings' values.
type synthRing struct {
	current             int // index into ringSettings
	voice               int // index into ringVoices
	rate, pitch, volume int
	set                 bool // initialised (the zero value isn't NVDA's)
	rateBoost           bool
}

// ringSettings are the ring's settings, in OneCore's order, by display
// name (NVDA's "synth setting" context).
var ringSettings = []string{"Voice", "Rate", "Rate boost", "Pitch", "Volume"}

// ringVoices are OneCore's English (United States) voices.
var ringVoices = []string{
	"Microsoft David - English (United States)",
	"Microsoft Mark - English (United States)",
	"Microsoft Zira - English (United States)",
}

// ringInitial is the setting the ring starts on, Rate
// (initialSettingsRingSetting).
const ringInitial = 1

// ringOf is st's ring, initialised to NVDA's defaults the first time.
func ringOf(st *nvdaState) *synthRing {
	r := &st.ring
	if !r.set {
		*r = synthRing{set: true, current: ringInitial, rate: 50, pitch: 50, volume: 50}
	}
	return r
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
	r := ringOf(a.nvda)
	if move != 0 {
		r.current = (r.current + move + len(ringSettings)) % len(ringSettings)
	} else {
		ringChange(r, step)
	}
	loc := localeOf(a)
	sayNVDA(a, nvdalocale.T(loc, "synth setting", ringSettings[r.current])+" "+ringValue(loc, r))
	return "NVDA's synth settings ring: the setting changed (the simulation's speech has no rate, pitch or voice, so nothing else did); the key didn't reach the page.", true
}
