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
// characters falling back to their name. A capital is spoken as the letter,
// at a higher pitch by default (capPitchChange, marked "(higher pitch)"),
// with a beep or "cap" as NVDASettings.BeepForCapitals and
// SayCapForCapitals say (see capItems).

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
// A capital's pitch is set's capPitchChange, as with a synthesizer that
// supports PitchCommand.
func spellItems(loc *nvdalocale.Locale, set *preset.NVDASettings, text string, descriptions bool) []string {
	return spellItemsIn(loc, loc, set, setCapPitch(set), text, descriptions)
}

// spellItemsIn is spellItems with NVDA's wording ("blank", "cap") in msg,
// NVDA's own language, and the characters' names and descriptions in loc,
// the language spelled in (getSpellingSpeech's locale: NVDA's default
// language, speechLocale, for text without one), a capital's pitch changed
// by pitch (capPitch).
func spellItemsIn(msg, loc *nvdalocale.Locale, set *preset.NVDASettings, pitch int, text string, descriptions bool) []string {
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
						out = append(out, capItems(msg, set, pitch, r, strings.Join(d, "、"))...)
					} else {
						out = append(out, capItems(msg, set, pitch, r, d[0])...)
					}
					continue
				}
			} else if d, ok := nvdaCharDescriptions[unicode.ToLower(r)]; ok {
				out = append(out, capItems(msg, set, pitch, r, d)...)
				continue
			}
		}
		out = append(out, capItems(msg, set, pitch, r, spellName(loc, set, string(r)))...)
	}
	return out
}

// Pitch markers: the pitch NVDA speaks a spelled capital at
// (_getSpellingCharAddCapNotification's PitchCommand(offset=capPitchChange)
// around it), an item before it, as sounds are ("(sound: …)"). It is
// speech, so the speech modes off and beeps drop it, but it isn't text:
// symbols leave it out. NVDA+X's last speech keeps it (spoken again), but
// the text of it (the window, NVDA+Control+X) leaves it out.
const (
	higherPitchMark = "(higher pitch)"
	lowerPitchMark  = "(lower pitch)"
)

// isPitchMark reports whether item s is a pitch marker.
func isPitchMark(s string) bool { return s == higherPitchMark || s == lowerPitchMark }

// capPitch is the pitch change NVDA spells a capital with under a's
// settings (getSpellingSpeech, getSingleCharDescription): the
// synthesizer's capPitchChange (speech.<synth>.capPitchChange, kept once
// for both: every synthesizer but No speech, i.e. eSpeak NG, OneCore and
// SAPI5, supports PitchCommand), 0 for No speech,
// which doesn't.
func capPitch(a *announcer) int {
	if a == nil || a.nvda == nil || synthSilent(a.nvda) {
		return 0
	}
	return setCapPitch(settingsOf(a))
}

// setCapPitch is set's capPitchChange (0 for no settings).
func setCapPitch(set *preset.NVDASettings) int {
	if set == nil {
		return 0
	}
	return preset.NVDAInertOf(*set, preset.NVDACapPitchChange)
}

// capItems is character r, spoken as spoken, as NVDA spells it under set
// (_getSpellingCharAddCapNotification): a capital letter is spoken at a
// pitch changed by pitch (capPitch: "(higher pitch)" first, "(lower pitch)"
// for a negative change, nothing for 0), gets a beep with beepForCapitals
// ("(sound: capital beep)"), and "cap" around it with sayCapForCapitals
// (loc's "cap %s"), in that order: the pitch wraps the rest. Anything else
// is spoken as it is.
func capItems(loc *nvdalocale.Locale, set *preset.NVDASettings, pitch int, r rune, spoken string) []string {
	if set == nil || !unicode.IsUpper(r) {
		return []string{spoken}
	}
	var out []string
	switch {
	case pitch > 0:
		out = append(out, higherPitchMark)
	case pitch < 0:
		out = append(out, lowerPitchMark)
	}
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
		return append(capItems(localeOf(a), settingsOf(a), capPitch(a), text[off], items[0]), items[1:]...)
	}
	return capItems(localeOf(a), settingsOf(a), capPitch(a), text[off], name)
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
// off. A capital's keeps its pitch change (capPitch: "continuing the
// shifted pitch is more intuitive"), without the beep or "cap" (#14239).
func delayedDescriptionIn(a *announcer, loc *nvdalocale.Locale, text []rune, off int) []string {
	set := settingsOf(a)
	if set == nil || !set.DelayedCharacterDescriptions || off < 0 || off >= len(text) {
		return nil
	}
	r := unicode.ToLower(text[off])
	desc := ""
	if loc != nil {
		if d := nvdalocale.Describe(loc, string(r)); len(d) > 0 {
			desc = strings.Join(d, "、")
		}
	}
	if desc == "" {
		desc = nvdaCharDescriptions[r]
	}
	if desc == "" {
		return nil
	}
	return capItems(nil, &preset.NVDASettings{}, capPitch(a), text[off], desc)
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
		return append(capItems(localeOf(a), settingsOf(a), capPitch(a), text[caret], items[0]), items[1:]...)
	}
	return capItems(localeOf(a), settingsOf(a), capPitch(a), text[caret], name)
}

// resetRepeats forgets the last key, so the next press isn't a repeat: an
// action other than a key press came between, or a new batch of actions
// starts (Perform: the agent's turns are seconds apart, past NVDA's
// multiPressTimeout).
func resetRepeats(b *Browser) {
	b.voCapsPresses = 0 // VoiceOver's double-pressed Caps Lock too (vokeyannounce.go)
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
	sayNVDA(a, spellItemsIn(localeOf(a), speechLocale(a), settingsOf(a), capPitch(a), text, descriptions)...)
}
