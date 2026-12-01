package session

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/agenticcliorchestra/aclio-go-browser/nvdalocale"
)

// NVDA's spelling (speech.speakSpelling), as its commands do on a second or
// third press: each character separately (in one speak call), by its symbol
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

// spellItems is text spelled as NVDA does (_getSpellingSpeechWithoutCharMode),
// in loc: "blank" for no text, trailing spaces dropped (unless it is all
// spaces), then each character. With descriptions, a character is described
// by loc's characterDescriptions.dic (English's for one it lacks, as
// getCharacterDescription falls back): a lone character by all its
// descriptions, joined by an ideographic comma, one in longer text by its
// first.
func spellItems(loc *nvdalocale.Locale, text string, descriptions bool) []string {
	if text == "" {
		return []string{nvdalocale.T(loc, "", "blank")}
	}
	if strings.TrimSpace(text) != "" {
		text = strings.TrimRightFunc(text, unicode.IsSpace)
	}
	lone := utf8.RuneCountInString(text) == 1
	var out []string
	for _, r := range text {
		if descriptions {
			if loc != nil {
				if d := nvdalocale.Describe(loc, string(unicode.ToLower(r))); len(d) > 0 {
					if lone {
						out = append(out, strings.Join(d, "、"))
					} else {
						out = append(out, d[0])
					}
					continue
				}
			} else if d, ok := nvdaCharDescriptions[unicode.ToLower(r)]; ok {
				out = append(out, d)
				continue
			}
		}
		out = append(out, spellName(loc, string(r)))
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

// saySpelling says text spelled: one speak call (speakSpelling), each
// character its own item.
func saySpelling(a *announcer, text string, descriptions bool) {
	sayNVDA(a, spellItems(localeOf(a), text, descriptions)...)
}
