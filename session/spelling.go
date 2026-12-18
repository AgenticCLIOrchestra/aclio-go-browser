package session

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/agenticcliorchestra/aclio-go-browser/nvdalocale"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// NVDA's spelling (speech.speakSpelling), as its commands do on a second or
// third press: each character separately (in one speak call), by its symbol
// name ("space", "comma", see spellName), or with character descriptions by
// its description, which English has for the letters only (NVDA's
// characterDescriptions.dic: the NATO alphabet as NVDA spells it), other
// characters falling back to their name. Capitals are spoken as the letter,
// unless NVDASettings.SayCapForCapitals or BeepForCapitals say otherwise
// (see capItems; by default NVDA raises the pitch instead).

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
func spellItems(loc *nvdalocale.Locale, set *preset.NVDASettings, text string, descriptions bool) []string {
	return spellItemsIn(loc, loc, set, text, descriptions)
}

// spellItemsIn is spellItems with NVDA's wording ("blank", "cap") in msg,
// NVDA's own language, and the characters' names and descriptions in loc,
// the language spelled in (getSpellingSpeech's locale: NVDA's default
// language, speechLocale, for text without one).
func spellItemsIn(msg, loc *nvdalocale.Locale, set *preset.NVDASettings, text string, descriptions bool) []string {
	if text == "" {
		return []string{nvdalocale.T(msg, "", "blank")}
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
						out = append(out, capItems(msg, set, r, strings.Join(d, "、"))...)
					} else {
						out = append(out, capItems(msg, set, r, d[0])...)
					}
					continue
				}
			} else if d, ok := nvdaCharDescriptions[unicode.ToLower(r)]; ok {
				out = append(out, capItems(msg, set, r, d)...)
				continue
			}
		}
		out = append(out, capItems(msg, set, r, spellName(loc, set, string(r)))...)
	}
	return out
}

// capItems is character r, spoken as spoken, as NVDA spells it under set
// (_getSpellingCharAddCapNotification): a capital letter gets a beep first
// with beepForCapitals ("(sound: capital beep)"), and "cap" around it with
// sayCapForCapitals (loc's "cap %s"). Anything else is spoken as it is.
func capItems(loc *nvdalocale.Locale, set *preset.NVDASettings, r rune, spoken string) []string {
	if set == nil || !unicode.IsUpper(r) || !set.SayCapForCapitals && !set.BeepForCapitals {
		return []string{spoken}
	}
	var out []string
	if set.BeepForCapitals {
		out = append(out, "(sound: capital beep)")
	}
	if !set.SayCapForCapitals {
		return append(out, spoken)
	}
	before, after, _ := strings.Cut(nvdalocale.T(loc, "", "cap %s"), "%s")
	if b := strings.TrimSpace(before); b != "" {
		out = append(out, b)
	}
	out = append(out, spoken)
	if a := strings.TrimSpace(after); a != "" {
		out = append(out, a)
	}
	return out
}

// spellChar is the character at off of text as NVDA speaks it moving by
// character (charName), a capital as a's settings have it, in NVDA's
// default language (speechLocale: getSpellingSpeech without a locale).
func spellChar(a *announcer, text []rune, off int) []string {
	return spellCharIn(a, speechLocale(a), text, off)
}

// spellCharIn is spellChar with the character's symbol from loc (the
// text's language's; "cap" is NVDA's own).
func spellCharIn(a *announcer, loc *nvdalocale.Locale, text []rune, off int) []string {
	name := charName(loc, settingsOf(a), text, off)
	if off < 0 || off >= len(text) {
		return []string{name}
	}
	if items, ok := normalizedChar(loc, settingsOf(a), text[off]); ok {
		return append(capItems(localeOf(a), settingsOf(a), text[off], items[0]), items[1:]...)
	}
	return capItems(localeOf(a), settingsOf(a), text[off], name)
}

// spellCharAt is what NVDA says for the character at off of text, line l
// of buf, moved onto by character (spellChar, then delayedDescriptionIn), in
// its text's language: getSpellingSpeech's locale is the language, NVDA's
// default (speechLocale) for the default language's root unless
// autoDialectSwitching (textLanguage), and
// the switch to it is reported as reading's is (the language marked, see
// sayNVDA).
func spellCharAt(a *announcer, buf *vbuf, l int, text []rune, off int) []string {
	return spellCharAtIn(a, buf, l, text, off, true)
}

// spellCharAtIn is spellCharAt, with the delayed description only when
// delayed (getTextInfoSpeech gives it only moving by character; a word of
// one character is spelled without it).
func spellCharAtIn(a *announcer, buf *vbuf, l int, text []rune, off int, delayed bool) []string {
	code := ""
	if s, ok := segAt(buf, l, off); ok {
		code = buf.nodes[s.node].lang
	}
	loc := localeFor(a, textLanguage(a, code))
	items := spellCharIn(a, loc, text, off)
	if delayed {
		items = append(items, delayedDescriptionIn(a, loc, text, off)...)
	}
	if code == "" {
		return items
	}
	return append(append([]string{langItem(code)}, items...), langItem(""))
}

// delayedDescriptionIn is what follows the character at off of text moved
// onto by character with delayedCharacterDescriptions on in a's settings
// (getSingleCharDescription, after its second's pause): its descriptions,
// in loc (the text's language's; English's for one it lacks), joined by an
// ideographic comma; none for a character without one, or with the setting
// off.
func delayedDescriptionIn(a *announcer, loc *nvdalocale.Locale, text []rune, off int) []string {
	set := settingsOf(a)
	if set == nil || !set.DelayedCharacterDescriptions || off < 0 || off >= len(text) {
		return nil
	}
	r := unicode.ToLower(text[off])
	if loc != nil {
		if d := nvdalocale.Describe(loc, string(r)); len(d) > 0 {
			return []string{strings.Join(d, "、")}
		}
	}
	if d, ok := nvdaCharDescriptions[r]; ok {
		return []string{d}
	}
	return nil
}

// spellAtCaretIn is charAtCaret, a capital as a's settings have it, with
// the character's symbol from loc (the text's language's; "blank" and "cap"
// are NVDA's own).
func spellAtCaretIn(a *announcer, loc *nvdalocale.Locale, text []rune, caret int) []string {
	if caret < 0 || caret >= len(text) || text[caret] == '\n' {
		return []string{charAtCaret(localeOf(a), settingsOf(a), text, caret)}
	}
	name := charAtCaret(loc, settingsOf(a), text, caret)
	if items, ok := normalizedChar(loc, settingsOf(a), text[caret]); ok {
		return append(capItems(localeOf(a), settingsOf(a), text[caret], items[0]), items[1:]...)
	}
	return capItems(localeOf(a), settingsOf(a), text[caret], name)
}

// resetRepeats forgets the last key, so the next press isn't a repeat: an
// action other than a key press came between, or a new batch of actions
// starts (Perform: the agent's turns are seconds apart, past NVDA's
// multiPressTimeout).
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
// character its own item, in NVDA's default language (speechLocale), its
// wording ("blank", "cap") in its own.
func saySpelling(a *announcer, text string, descriptions bool) {
	sayNVDA(a, spellItemsIn(localeOf(a), speechLocale(a), settingsOf(a), text, descriptions)...)
}
