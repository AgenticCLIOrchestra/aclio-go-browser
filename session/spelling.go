package session

import (
	"strings"
	"unicode"
)

// NVDA's spelling (speech.speakSpelling), as its commands do on a second or
// third press: each character separately (one utterance each), by its symbol
// name ("space", "comma", see spellName), or with character descriptions by
// its description, which English has for the letters only (NVDA's
// characterDescriptions.dic: the NATO alphabet as NVDA spells it), other
// characters falling back to their name. Capitals are spoken as the letter
// (NVDA's sayCapForCapitals is off by default; it raises the pitch instead).

var nvdaCharDescriptions = map[rune]string{
	'a': "Alfa", 'b': "Bravo", 'c': "Charlie", 'd': "Delta", 'e': "Echo", 'f': "Foxtrot", 'g': "Golf",
	'h': "Hotel", 'i': "India", 'j': "Juliet", 'k': "Kilo", 'l': "Lima", 'm': "Mike", 'n': "November",
	'o': "Oscar", 'p': "Papa", 'q': "Quebec", 'r': "Romeo", 's': "Sierra", 't': "Tango", 'u': "Uniform",
	'v': "Victor", 'w': "Whiskey", 'x': "Xray", 'y': "Yankee", 'z': "Zulu",
}

// spellItems is text spelled as NVDA does (_getSpellingSpeechWithoutCharMode):
// "blank" for no text, trailing spaces dropped (unless it is all spaces),
// then each character.
func spellItems(text string, descriptions bool) []string {
	if text == "" {
		return []string{"blank"}
	}
	if strings.TrimSpace(text) != "" {
		text = strings.TrimRightFunc(text, unicode.IsSpace)
	}
	var out []string
	for _, r := range text {
		if descriptions {
			if d, ok := nvdaCharDescriptions[unicode.ToLower(r)]; ok {
				out = append(out, d)
				continue
			}
		}
		out = append(out, spellName(string(r)))
	}
	return out
}

// resetRepeats forgets the last key, so the next press isn't a repeat: an
// action other than a key press came between.
func resetRepeats(b *Browser) {
	if b.nvda == nil {
		return
	}
	if a := b.announcer; a != nil {
		a.mu.Lock()
		defer a.mu.Unlock()
	}
	b.nvda.lastKey, b.nvda.repeats = "", 0
}

// saySpelling says text spelled, each character its own utterance.
func saySpelling(a *announcer, text string, descriptions bool) {
	for _, item := range spellItems(text, descriptions) {
		sayNVDA(a, item)
	}
}
