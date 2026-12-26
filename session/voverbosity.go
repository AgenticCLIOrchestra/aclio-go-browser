package session

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"unicode"

	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// VoiceOver Utility's Verbosity > Text settings
// (https://support.apple.com/guide/voiceover/cpvouverbtext/mac), which the
// preset sets (preset.Preset's VoiceOverPunctuation, VoiceOverTypingEcho,
// VoiceOverCapitals, VoiceOverDeleting, VoiceOverLinks,
// VoiceOverTextAttributes and the six of votext.go) and VoiceOver's
// Verbosity rotor (VO+V) changes for the session:
//
//   - Punctuation (the text VoiceOver reads with its text commands, VO+L /
//     P / S and VO+Command+Page Down / Up, and what it echoes in a field
//     passing, pasting or selecting text): Some, the default, is the text as
//     it is; All names each punctuation mark or symbol ("Hello comma world
//     period"); None leaves them out but between letters or digits. A
//     custom punctuation group (SetVoiceOverPunctuationGroups) speaks at its
//     base level but for its entries' symbols, Ignored, Replaced or Removed
//     (voiceover_punctuation.go); the rotor lists the groups after None.
//   - Typing Echo ("While typing speak"): Characters and Words, the
//     default, Characters, Words or Nothing (voiceOverTyped).
//   - Capitals ("When reading a capital letter"): Speak Cap says "cap"
//     before a capital letter echoed alone in a field (typed, deleted,
//     passed) and read by VO+C; Play Tone puts "(sound: capital tone)"
//     before the letter; Change Pitch (the default) puts "(higher pitch)"
//     before it (voPitchMarks); Do Nothing writes nothing. Only a single
//     letter is marked: Apple's "letter or word" (a word in capitals) isn't
//     sourced enough to mark a word.
//   - Deleting Text ("When deleting text"): Change Pitch (the default) says
//     the deleted text after "(lower pitch)" (voPitchMarks); Speak says
//     "deleting" before it ("deleting", "c"; Apple's Text verbosity page:
//     "Hear “deleting,” then the text you're deleting", where AppleVis's
//     guide for macOS Sequoia 15.3 heard "Delete f"; medium confidence,
//     voWords); Play Tone says "(sound: delete tone)" in its place; Do
//     Nothing says nothing.
//   - Links ("When encountering a link/attachment"): Speak (the default)
//     says "link" before a link's text in VO+L / P / S; Play Tone says
//     "(sound: link tone)" in its place; Change Pitch "(different pitch)"
//     (voPitchMarks); Do Nothing says nothing.
//   - Text Attributes ("When text attributes change"): Do Nothing (taken as
//     the default), Play Tone or Speak Attributes: before text whose bold,
//     italic, underline or font size differs from the text read before, a
//     tone or the attributes that changed (voattributes.go).
//   - Repeated Punctuation, Repeated Spaces, Line Indentation, "When moving
//     the cursor", "When encountering a misspelled word" and "Read numbers
//     as" (votext.go). Their defaults keep what was simulated before they
//     were (Apple states none: low confidence).
//
// With them it keeps Verbosity > Speech > "Default Speech Verbosity"
// (https://support.apple.com/guide/voiceover/cpvouverbgeneral/mac: "High,
// Medium, or Low"; High by default), which the preset's
// VoiceOverSpeechVerbosity sets. The one thing Apple documents Low leaving
// out is the activity's name as a website switches to it (voactivity.go:
// "VoiceOver identifies the activity (if verbosity is set to Medium or
// High)"). Users report two more (AppleVis; medium-low confidence): at Low
// VoiceOver doesn't say a radio button's selection state ("Radio Button
// Status on Mac with Low Verbosity"), nor "clickable" on text ("What does
// 'Clickable' mean"). Both go by a control's effective level: its own in
// "Additional options" (SetVoiceOverControlVerbosity, voControlVerbosity),
// else the default (voSpeechVerbosity, passed to preset in voOptions;
// preset's voControlLow applies them). No source says what Medium leaves
// out, so it speaks as at High, as Low does otherwise. A control's Custom
// order is applied to its focus speech and its rotor and Item Chooser entry.
//
// The rotor (Apple's "Hear punctuation", "Change typing echo", and "To use
// the Verbosity rotor to change the default verbosity level while working,
// press VO-V"): VO+V opens it on the list used last (Verbosity, the default
// speech verbosity, the first time; its name is low confidence), saying the
// list's name and its current setting ("Verbosity High"). ArrowRight / ArrowLeft
// go to the next / previous list, saying the same; ArrowUp / ArrowDown say
// each setting in turn; Space (or Return) selects the one said, saying it
// again, and the rotor stays open; Escape or Fn+Tab closes it. Every key goes
// to it while it is open. Apple documents Punctuation, Typing Echo and Text
// Attributes in it; Capitals, Deleting Text and Links are of medium
// confidence, and the six lists after them (votext.go) of low confidence;
// the spoken setting names are VoiceOver Utility's menu
// wording (low confidence beyond it). NVDA hears none of it, and NVDA's own
// settings don't change.

// voTextSettings are VoiceOver's Verbosity > Text settings, "" for each
// default.
type voTextSettings struct {
	punctuation preset.VoiceOverPunctuation
	// punctGroups are the custom punctuation groups punctuation may name
	// (SetVoiceOverPunctuationGroups).
	punctGroups []preset.VoiceOverPunctuationGroup
	// pronunciations are Speech > Pronunciation's substitutions
	// (SetVoiceOverPronunciations; voPronounce), for the page's text.
	pronunciations []preset.VoiceOverPronunciation
	typing         preset.VoiceOverTypingEcho
	capitals       preset.VoiceOverCapitals
	deleting       preset.VoiceOverDeleting
	links          preset.VoiceOverLinks
	attributes     preset.VoiceOverTextAttributes
	// The settings votext.go applies.
	repeatedPunct  preset.VoiceOverRepeatedPunctuation
	repeatedSpaces preset.VoiceOverRepeatedSpaces
	indentation    preset.VoiceOverIndentation
	cursor         preset.VoiceOverMovingCursor
	misspelled     preset.VoiceOverMisspelled
	numbers        preset.VoiceOverNumbers
	// phonetic is Verbosity > Hints > "Append phonetic pronunciation to
	// single characters" (SetVoiceOverPhoneticCharacters; voCapital).
	phonetic bool
	// speech is Verbosity > Speech > "Default Speech Verbosity"
	// (SetVoiceOverSpeechVerbosity; voSpeechVerbosity).
	speech preset.VoiceOverSpeechVerbosity
}

// voSpeechVerbosity is VoiceOver's default speech verbosity in s, High when
// unset. It is the one place that reads the setting. Apple documents one
// thing Low leaves out: the activity's name as a website switches to it
// ("VoiceOver identifies the activity (if verbosity is set to Medium or
// High)": voSiteActivitySaid). Users report two more (AppleVis, medium-low
// confidence), for a control at Default (voOptions passes the level to
// preset's voControlLow): a radio button's selection state and "clickable"
// on text. Below High, a table's blank columns are passed over, the table
// control at Default (voSkipBlankColumns). Otherwise no source says what
// Medium or Low leave out ("Choose
// the default verbosity level—High, Medium, or Low—for items on the
// screen"), so nothing else speaks otherwise for them yet. What they omit,
// once documented, goes through here.
func voSpeechVerbosity(s voTextSettings) preset.VoiceOverSpeechVerbosity {
	if s.speech == "" {
		return preset.VoiceOverSpeechVerbosityHigh
	}
	return s.speech
}

// voSpeechVerbosityNote is what a result adds when the speech verbosity is
// set below High: the level is kept, and speech is as at High, but for Low
// leaving out the activity's name as a website switches to it, a radio
// button's selection state and "clickable" on text.
func voSpeechVerbosityNote(s voTextSettings) string {
	switch voSpeechVerbosity(s) {
	case preset.VoiceOverSpeechVerbosityHigh:
		return ""
	case preset.VoiceOverSpeechVerbosityLow:
		return ` The level is set; this simulation speaks as at High but for what is documented or reported: at Low, VoiceOver doesn't name a VoiceOver activity as a website switches to it (Apple), and leaves out a radio button's selection state ("selected" / "unselected") and "clickable" on text (user reports), unless that control's own level in Additional options is above Low. Nothing else documents what Low leaves out, so otherwise unchanged speech is not a defect of the page.`
	}
	return " The level is set, but this simulation still speaks as at High: no source says what Medium leaves out (it still names a VoiceOver activity as a website switches to it, says a radio button's selection state and \"clickable\" on text, as High does), so unchanged speech is not a defect of the page."
}

// SetVoiceOverSpeechVerbosity sets VoiceOver Utility's Verbosity > Speech >
// "Default Speech Verbosity" for b (preset.Preset's VoiceOverSpeechVerbosity;
// "" is High, the default). Speech stays as at High for each level
// (voSpeechVerbosity), but for Low leaving out the activity's name as a
// website switches to it (voSiteActivitySaid), and, for a control at
// Default, a radio button's selection state and "clickable" on text
// (preset's voControlLow). NVDA is unaffected.
func SetVoiceOverSpeechVerbosity(b *Browser, v preset.VoiceOverSpeechVerbosity) {
	setVoiceOverText(b, func(s *voTextSettings) { s.speech = v })
}

// SetVoiceOverControlVerbosity sets VoiceOver Utility's Verbosity > Speech >
// "Additional options" for b (preset.Preset's VoiceOverControlVerbosity, by
// control; nil keeps every control at Default): "a list of controls for
// which you can individually set a verbosity level". A control's Low,
// Medium or High is kept (voControlVerbosity) and speech stays as at High,
// as for the default level, but for a radio button at Low leaving out its
// selection state and text at Low leaving out "clickable" (its own level
// wins over the default's either way); Custom says the control's parts in its order,
// as focus reaches it and in the rotor and Item Chooser (voOptions). NVDA is
// unaffected.
func SetVoiceOverControlVerbosity(b *Browser, c map[string]preset.VoiceOverControlSetting) {
	c = maps.Clone(c)
	if a := b.announcer; a != nil {
		a.mu.Lock()
		a.voControls = c
		a.mu.Unlock()
	}
	b.voiceOverControls = c
}

// voControlVerbosity is the verbosity VoiceOver keeps for control (one of
// preset.VoiceOverControls) under controls and the text settings s: its own
// level, or for Default the default speech verbosity (voSpeechVerbosity);
// Custom for a custom order. It names the level in results; speech gets it
// from preset's voControlLow, which works it out the same way from
// voOptions (Low leaves out a radio button's selection state and "clickable"
// on text; otherwise speech stays as at High).
func voControlVerbosity(s voTextSettings, controls map[string]preset.VoiceOverControlSetting, control string) preset.VoiceOverControlLevel {
	switch l := controls[control].Verbosity; l {
	case "", preset.VoiceOverControlDefault:
		return preset.VoiceOverControlLevel(voSpeechVerbosity(s))
	default:
		return l
	}
}

// voSkipBlankColumns reports whether VO-Right / VO-Left in a table pass over
// a blank column (votable.go) under controls and the text settings s.
// Apple, "Use VoiceOver to work with tables on Mac"
// (https://support.apple.com/guide/voiceover/mchlp2723/mac): blank columns
// are passed over "unless table verbosity is set to High". The table
// verbosity is the "table" control's effective level
// (preset.VoiceOverControlTable: its own, else the default speech
// verbosity, High by default, as Apple's Speech tab has it: "Choose the
// default verbosity level—High, Medium, or Low"), so at the defaults the
// cursor stops in a blank column. Medium-low confidence: Apple doesn't say
// whether "table" is its own entry in Additional options. Custom, which
// validation refuses for it, counts as Default. Only VoiceOver's keys read
// it: NVDA's table navigation is its own.
func voSkipBlankColumns(s voTextSettings, controls map[string]preset.VoiceOverControlSetting) bool {
	l := voControlVerbosity(s, controls, preset.VoiceOverControlTable)
	if l == preset.VoiceOverControlCustom {
		l = preset.VoiceOverControlLevel(voSpeechVerbosity(s))
	}
	return l != preset.VoiceOverControlHigh
}

// voControlVerbosityNote is what the Verbosity rotor's result adds about
// "Additional options": each control whose own level isn't Default (its
// level kept, speech as at High below High; Custom's order, by the names of
// VoiceOver's own parts: name, status, content, type, an alias "role" or
// "value" given as the part it stands for), "" when none.
func voControlVerbosityNote(s voTextSettings, controls map[string]preset.VoiceOverControlSetting) string {
	var lower, custom []string
	for _, c := range preset.VoiceOverControls() {
		set, ok := controls[c]
		if !ok || set.Verbosity == "" || set.Verbosity == preset.VoiceOverControlDefault {
			continue
		}
		if c == preset.VoiceOverControlTable {
			continue // no speech: voTableVerbosityNote
		}
		switch l := voControlVerbosity(s, controls, c); l {
		case preset.VoiceOverControlCustom:
			parts := make([]string, len(set.Order))
			for i, p := range set.Order {
				parts[i] = string(preset.CanonicalVoiceOverPart(p))
			}
			custom = append(custom, fmt.Sprintf("%s (%s)", c, strings.Join(parts, ", ")))
		case preset.VoiceOverControlLow, preset.VoiceOverControlMedium:
			lower = append(lower, fmt.Sprintf("%s %s", c, l))
		}
	}
	note := ""
	if len(lower) > 0 {
		note += fmt.Sprintf(" Per-control levels (Additional options) are kept: %s; their speech too is as at High, but a radio button at Low leaves out its selection state and text at Low \"clickable\".", strings.Join(lower, ", "))
	}
	if len(custom) > 0 {
		note += fmt.Sprintf(" Per-control custom orders (Additional options) apply, whatever this level: %s; a part not listed isn't said, and position, description and key shortcuts follow.", strings.Join(custom, "; "))
	}
	return note + voTableVerbosityNote(s, controls)
}

// voTableVerbosityNote is what the Verbosity rotor's result adds about the
// table verbosity (voSkipBlankColumns): whether VO+ArrowRight / VO+ArrowLeft
// pass over a blank column, and which level decides it.
func voTableVerbosityNote(s voTextSettings, controls map[string]preset.VoiceOverControlSetting) string {
	own := controls[preset.VoiceOverControlTable].Verbosity
	from := "the table level of Additional options"
	if own == "" || own == preset.VoiceOverControlDefault || own == preset.VoiceOverControlCustom {
		from = "the table verbosity follows this level"
	}
	if voSkipBlankColumns(s, controls) {
		return fmt.Sprintf(" In a table VO+ArrowRight / VO+ArrowLeft pass over a blank column (%s, below High; Apple, medium-low confidence).", from)
	}
	return fmt.Sprintf(" In a table VO+ArrowRight / VO+ArrowLeft stop in a blank column (%s, High; Apple, medium-low confidence).", from)
}

// voSpeakCap reports whether VoiceOver says "cap" before a capital letter.
func voSpeakCap(s voTextSettings) bool { return s.capitals == preset.VoiceOverCapitalsSpeakCap }

// voSpeakDeleted reports whether VoiceOver says the text deleted in a field
// (at Speak with "deleting" before it: voSayDeleteWord).
func voSpeakDeleted(s voTextSettings) bool {
	switch s.deleting {
	case "", preset.VoiceOverDeletingChangePitch, preset.VoiceOverDeletingSpeak:
		return true
	}
	return false
}

// voSayDeleteWord reports whether VoiceOver says "deleting" before the text
// deleted in a field: Deleting Text at Speak (Apple's Text verbosity page:
// "Hear “deleting,” then the text you're deleting"; AppleVis, macOS Sequoia
// 15.3, heard "Delete" instead: "deleting 'f' produces 'Delete f'"; medium
// confidence, Apple's wording kept). Change Pitch says the text at a lower
// pitch instead (voDeletePitched).
func voSayDeleteWord(s voTextSettings) bool { return s.deleting == preset.VoiceOverDeletingSpeak }

// voDeletePitched reports whether VoiceOver says the text deleted in a
// field at a changed pitch: Deleting Text at Change Pitch, the default
// ("Hear the text you're deleting in a different voice pitch than other
// text"), marked by voDeletePitch before it.
func voDeletePitched(s voTextSettings) bool {
	return s.deleting == "" || s.deleting == preset.VoiceOverDeletingChangePitch
}

// The markers of VoiceOver's Change Pitch settings (voWords), each an item
// of its own just before the text VoiceOver speaks at a changed pitch, as
// NVDA's capital pitch is marked (spelling.go's capItems): a capital letter
// (voCapital), deleted text (voiceOverEdit), a link's text in the text
// commands (voLinkWordOf) and a misspelled word (voMisspelledMark).
var (
	voCapitalPitch    = voWords["capitalPitch"]
	voDeletePitch     = voWords["deletePitch"]
	voLinkPitch       = voWords["linkPitch"]
	voMisspelledPitch = voWords["misspelledPitch"]
)

// voPitchItemMark goes before a pitch marker's text where VoiceOver's code
// writes it (voPitchItem); sayVO makes it an Own item, the only kind
// voPitchMarker takes for a marker, so a page's own "(lower pitch)" never is.
const voPitchItemMark = "\uE0A0"

// voPitchItem is the pitch marker text as sayVO takes it.
func voPitchItem(text string) string { return voPitchItemMark + text }

// voPitchMarks are the texts of VoiceOver's pitch markers.
var voPitchMarks = []string{voCapitalPitch, voDeletePitch, voLinkPitch, voMisspelledPitch}

// voIsPitchMark reports whether s is one of VoiceOver's pitch markers.
func voIsPitchMark(s string) bool { return slices.Contains(voPitchMarks, s) }

// voPitchMarker reports whether it is one of VoiceOver's pitch markers
// ("(higher pitch)"), which, like its voice changes (voVoiceMarker), isn't
// speech: VO+Z doesn't repeat it, VO+Shift+C doesn't copy it
// (rememberVoiceOverSpeech), its text settings leave it as it is
// (speakVoiceOverSymbols), cutting VoiceOver off doesn't cut it
// (voCuttable), "Mute sound effects" keeps it (a pitch isn't a sound
// effect) and a muted VoiceOver (votrackpad.go) has none, saying nothing at
// any pitch. It is VoiceOver's item alone: NVDA's own "(higher pitch)"
// (spelling.go) is an item of NVDA's, never one shared with VoiceOver's
// (the merged focus speech, preset's mergeFeeds, has no pitch markers).
func voPitchMarker(it preset.Announcement) bool {
	return it.VoiceOver && it.Own && !it.NVDA && voIsPitchMark(it.Text)
}

// voStripPitchMarks is s without the pitch markers standing in it (voTones),
// the text around them joined by a space; s itself when it has none.
func voStripPitchMarks(s string) string {
	if !strings.Contains(s, voLinkPitchMark) && !strings.Contains(s, voMisspelledPitchMark) {
		return s
	}
	var kept []string
	for _, p := range voSplitMarks(s) {
		if p != voLinkPitchMark && p != voMisspelledPitchMark {
			kept = append(kept, p)
		}
	}
	return strings.Join(kept, " ")
}

// voNonSpeechMarker reports whether it is a marker in VoiceOver's feed that
// isn't speech: a voice change (voVoiceMarker) or a pitch change
// (voPitchMarker).
func voNonSpeechMarker(it preset.Announcement) bool {
	return voVoiceMarker(it) || voPitchMarker(it)
}

// Sounds VoiceOver plays for Play Tone, in place of deleted text, of "cap"
// and of "link" (the names are low confidence, like VoiceOver's other sounds).
const (
	voDeleteTone  = "(sound: delete tone)"
	voCapitalTone = "(sound: capital tone)"
)

// voDeleteTonePlayed reports whether VoiceOver plays a tone for deleted text.
func voDeleteTonePlayed(s voTextSettings) bool {
	return s.deleting == preset.VoiceOverDeletingPlayTone
}

// voLinkTonePlayed reports whether VoiceOver plays a tone in place of "link".
func voLinkTonePlayed(s voTextSettings) bool { return s.links == preset.VoiceOverLinksPlayTone }

// voLinkPitched reports whether VoiceOver says a link's text at a changed
// pitch in place of "link" ("Hear the link text or attachment name in a
// different voice pitch"), marked by voLinkPitch before it.
func voLinkPitched(s voTextSettings) bool { return s.links == preset.VoiceOverLinksChangePitch }

// voSpeakLink reports whether VoiceOver says "link" before a link's text.
func voSpeakLink(s voTextSettings) bool {
	return s.links == "" || s.links == preset.VoiceOverLinksSpeak
}

// voEchoCharacters and voEchoWords report what VoiceOver echoes as keys type.
func voEchoCharacters(s voTextSettings) bool {
	return s.typing == "" || s.typing == preset.VoiceOverTypingCharactersAndWords || s.typing == preset.VoiceOverTypingCharacters
}

func voEchoWords(s voTextSettings) bool {
	return s.typing == "" || s.typing == preset.VoiceOverTypingCharactersAndWords || s.typing == preset.VoiceOverTypingWords
}

// voSpeech is how VoiceOver words what it echoes in a field: its language
// and its text verbosity settings.
type voSpeech struct {
	lang preset.Language
	text voTextSettings
}

// voSpeechOf is a's VoiceOver's voSpeech.
func voSpeechOf(a *announcer) voSpeech {
	return voSpeech{lang: a.lang, text: a.voText}
}

// voTextOf is a's VoiceOver's text settings, the defaults for no announcer.
func voTextOf(a *announcer) voTextSettings {
	if a == nil {
		return voTextSettings{}
	}
	return a.voText
}

// setVoiceOverText changes b's VoiceOver text settings with set, on its
// announcer too.
func setVoiceOverText(b *Browser, set func(*voTextSettings)) {
	if a := b.announcer; a != nil {
		a.mu.Lock()
		defer a.mu.Unlock()
		set(&a.voText)
	}
	set(&b.voiceOverText)
}

// SetVoiceOverPunctuation sets VoiceOver's Verbosity > Text > Punctuation
// for b (preset.Preset's VoiceOverPunctuation; "" is Some, the default). v
// may name one of the custom groups SetVoiceOverPunctuationGroups gives.
func SetVoiceOverPunctuation(b *Browser, v preset.VoiceOverPunctuation) {
	setVoiceOverText(b, func(s *voTextSettings) { s.punctuation = v })
}

// SetVoiceOverPunctuationGroups sets VoiceOver Utility's custom punctuation
// groups for b (preset.Preset's VoiceOverPunctuationGroups; nil for none):
// SetVoiceOverPunctuation and the Verbosity rotor's Punctuation list, after
// None, may choose one. NVDA is unaffected.
func SetVoiceOverPunctuationGroups(b *Browser, groups []preset.VoiceOverPunctuationGroup) {
	groups = slices.Clone(groups)
	setVoiceOverText(b, func(s *voTextSettings) { s.punctGroups = groups })
}

// SetVoiceOverPronunciations sets VoiceOver Utility's Speech >
// Pronunciation substitutions for b (preset.Preset's
// VoiceOverPronunciations; nil for none): the page's text VoiceOver reads
// says each entry's Substitution for its Text (voPronounce). NVDA is
// unaffected.
func SetVoiceOverPronunciations(b *Browser, prons []preset.VoiceOverPronunciation) {
	prons = slices.Clone(prons)
	setVoiceOverText(b, func(s *voTextSettings) { s.pronunciations = prons })
}

// SetVoiceOverTypingEcho sets VoiceOver's Verbosity > Text > "While typing
// speak" for b (preset.Preset's VoiceOverTypingEcho; "" is Characters and
// Words, the default).
func SetVoiceOverTypingEcho(b *Browser, v preset.VoiceOverTypingEcho) {
	setVoiceOverText(b, func(s *voTextSettings) { s.typing = v })
}

// SetVoiceOverCapitals sets VoiceOver's Verbosity > Text > "When reading a
// capital letter" for b (preset.Preset's VoiceOverCapitals; "" is Change
// Pitch, the default).
func SetVoiceOverCapitals(b *Browser, v preset.VoiceOverCapitals) {
	setVoiceOverText(b, func(s *voTextSettings) { s.capitals = v })
}

// SetVoiceOverDeleting sets VoiceOver's Verbosity > Text > "When deleting
// text" for b (preset.Preset's VoiceOverDeleting; "" is Change Pitch, the
// default).
func SetVoiceOverDeleting(b *Browser, v preset.VoiceOverDeleting) {
	setVoiceOverText(b, func(s *voTextSettings) { s.deleting = v })
}

// SetVoiceOverLinks sets VoiceOver's Verbosity > Text > "When encountering a
// link/attachment" for b (preset.Preset's VoiceOverLinks; "" is Speak, the
// default).
func SetVoiceOverLinks(b *Browser, v preset.VoiceOverLinks) {
	setVoiceOverText(b, func(s *voTextSettings) { s.links = v })
}

// SetVoiceOverPhoneticCharacters turns VoiceOver Utility's Verbosity > Hints >
// "Append phonetic pronunciation to single characters" on or off for b
// (preset.Preset's VoiceOverPhoneticCharacters; off by default): "when
// VoiceOver reads text by character, it says 'a alpha n november t tango.'"
// Every single character VoiceOver says (voCapital: VO+C, VO+W's spelling,
// VO+Fn+F3's character, the typing echo, a character passed or deleted in a
// field) is followed by its phonetic word (voPhonetic). NVDA is unaffected.
func SetVoiceOverPhoneticCharacters(b *Browser, on bool) {
	setVoiceOverText(b, func(s *voTextSettings) { s.phonetic = on })
}

// voCapital is name, said for the single character r, with "cap" before it
// when r is a capital letter and VoiceOver speaks capitals so, a tone item
// before it when VoiceOver plays one, or the pitch marker voCapitalPitch
// before it at Change Pitch, the default ("Hear the letter or word in a
// different voice pitch than lowercase text"). With phonetic characters on
// (s.phonetic), r's phonetic word follows name ("a alpha", "cap A alpha")
// unless name is that word already (VO+C pressed twice) or r has none
// (punctuation, white space).
func voCapital(s voTextSettings, r rune, name string) []string {
	if p, ok := voPhonetic[unicode.ToLower(r)]; ok && s.phonetic && name != p {
		name += " " + p
	}
	if unicode.IsUpper(r) {
		switch {
		case voSpeakCap(s):
			return []string{"cap " + name}
		case s.capitals == preset.VoiceOverCapitalsPlayTone:
			return []string{voCapitalTone, name}
		case s.capitals == "" || s.capitals == preset.VoiceOverCapitalsChangePitch:
			return []string{voPitchItem(voCapitalPitch), name}
		}
	}
	return []string{name}
}

// voVerbosityList is one of the Verbosity rotor's lists: its name, its
// settings' names in VoiceOver Utility's order, and how it reads and sets
// the setting.
type voVerbosityList struct {
	name   string
	labels []string
	get    func(voTextSettings) int
	set    func(*voTextSettings, int)
}

// voVerbosityOf is a rotor list over values (labels its names), def the
// default, field the setting.
func voVerbosityOf[T ~string](name string, labels []string, values []T, def T, field func(*voTextSettings) *T) voVerbosityList {
	return voVerbosityList{
		name:   name,
		labels: labels,
		get: func(s voTextSettings) int {
			v := *field(&s)
			if v == "" {
				v = def
			}
			return max(slices.Index(values, v), 0)
		},
		set: func(s *voTextSettings, i int) { *field(s) = values[i] },
	}
}

// voPunctuationList is the Verbosity rotor's Punctuation list: All, Some
// and None, then each of groups by its name ("use the Verbosity rotor to
// switch between the standard punctuation levels and your custom groups";
// their place after None is low confidence). A setting naming no group of
// them is Some, as voPunctuationGroup speaks it.
func voPunctuationList(groups []preset.VoiceOverPunctuationGroup) voVerbosityList {
	labels := []string{"All", "Some", "None"}
	values := preset.VoiceOverPunctuations()
	for _, g := range groups {
		labels = append(labels, g.Name)
		values = append(values, preset.VoiceOverPunctuation(g.Name))
	}
	return voVerbosityList{
		name:   "Punctuation",
		labels: labels,
		get: func(s voTextSettings) int {
			if i := slices.Index(values, s.punctuation); i >= 0 {
				return i
			}
			return slices.Index(values, preset.VoiceOverPunctuationSome)
		},
		set: func(s *voTextSettings, i int) { s.punctuation = values[i] },
	}
}

// voVerbosityListsOf are the Verbosity rotor's lists under the text
// settings s: voVerbosityLists, with s's custom punctuation groups in the
// Punctuation list.
func voVerbosityListsOf(s voTextSettings) []voVerbosityList {
	if len(s.punctGroups) == 0 {
		return voVerbosityLists
	}
	lists := slices.Clone(voVerbosityLists)
	for i, l := range lists {
		if l.name == "Punctuation" {
			lists[i] = voPunctuationList(s.punctGroups)
		}
	}
	return lists
}

// voVerbosityLists are the Verbosity rotor's lists, in order: the default
// speech verbosity ("To use the Verbosity rotor to change the default
// verbosity level while working, press VO-V"; its name on the rotor is low
// confidence), Apple's documented three Text settings, then the three of
// medium confidence, then the six of low confidence (votext.go). Each list's
// settings are in VoiceOver Utility's order but Typing Echo's. Punctuation's
// lists the built-in levels alone here; voVerbosityListsOf adds the custom
// groups.
var voVerbosityLists = []voVerbosityList{
	voVerbosityOf("Verbosity", []string{"High", "Medium", "Low"},
		preset.VoiceOverSpeechVerbositySettings(), preset.VoiceOverSpeechVerbosityHigh,
		func(s *voTextSettings) *preset.VoiceOverSpeechVerbosity { return &s.speech }),
	voPunctuationList(nil),
	// Typing Echo from the default on: ArrowDown goes from Characters and
	// Words to Words (low confidence on the rotor's order; VoiceOver Utility
	// lists Characters first).
	voVerbosityOf("Typing Echo", []string{"Characters and Words", "Words", "Characters", "Nothing"},
		[]preset.VoiceOverTypingEcho{preset.VoiceOverTypingCharactersAndWords, preset.VoiceOverTypingWords, preset.VoiceOverTypingCharacters, preset.VoiceOverTypingNothing}, preset.VoiceOverTypingCharactersAndWords,
		func(s *voTextSettings) *preset.VoiceOverTypingEcho { return &s.typing }),
	voVerbosityOf("Text Attributes", []string{"Do Nothing", "Play Tone", "Speak Attributes"},
		preset.VoiceOverTextAttributesSettings(), preset.VoiceOverTextAttributesDoNothing,
		func(s *voTextSettings) *preset.VoiceOverTextAttributes { return &s.attributes }),
	voVerbosityOf("Capitals", []string{"Change Pitch", "Play Tone", "Speak Cap", "Do Nothing"},
		preset.VoiceOverCapitalsSettings(), preset.VoiceOverCapitalsChangePitch,
		func(s *voTextSettings) *preset.VoiceOverCapitals { return &s.capitals }),
	voVerbosityOf("Deleting Text", []string{"Change Pitch", "Play Tone", "Speak", "Do Nothing"},
		preset.VoiceOverDeletingSettings(), preset.VoiceOverDeletingChangePitch,
		func(s *voTextSettings) *preset.VoiceOverDeleting { return &s.deleting }),
	voVerbosityOf("Links", []string{"Speak", "Change Pitch", "Play Tone", "Do Nothing"},
		preset.VoiceOverLinksSettings(), preset.VoiceOverLinksSpeak,
		func(s *voTextSettings) *preset.VoiceOverLinks { return &s.links }),
	// The rest of VoiceOver Utility's Text settings (votext.go): their
	// names on the rotor are Apple's descriptions, low confidence.
	voVerbosityOf("Repeated Punctuation", []string{"Always", "With a Count", "A Specific Number of Times"},
		preset.VoiceOverRepeatedPunctuationSettings(), preset.VoiceOverRepeatedPunctuationAlways,
		func(s *voTextSettings) *preset.VoiceOverRepeatedPunctuation { return &s.repeatedPunct }),
	voVerbosityOf("Repeated Spaces", []string{"Speak Count", "Play Tone", "Do Nothing"},
		preset.VoiceOverRepeatedSpacesSettings(), preset.VoiceOverRepeatedSpacesDoNothing,
		func(s *voTextSettings) *preset.VoiceOverRepeatedSpaces { return &s.repeatedSpaces }),
	voVerbosityOf("Line Indentation", []string{"Speak Spaces and Tabs", "Speak Level", "Play Level Tone", "Do Nothing"},
		preset.VoiceOverIndentationSettings(), preset.VoiceOverIndentationDoNothing,
		func(s *voTextSettings) *preset.VoiceOverIndentation { return &s.indentation }),
	voVerbosityOf("Moving the Cursor", []string{"Speak Text the Cursor Passes", "Speak Text to the Right of the Cursor"},
		preset.VoiceOverMovingCursorSettings(), preset.VoiceOverMovingCursorPassed,
		func(s *voTextSettings) *preset.VoiceOverMovingCursor { return &s.cursor }),
	voVerbosityOf("Misspelled Words", []string{"Do Nothing", "Play Tone", "Speak Attributes", "Change Pitch"},
		preset.VoiceOverMisspelledSettings(), preset.VoiceOverMisspelledDoNothing,
		func(s *voTextSettings) *preset.VoiceOverMisspelled { return &s.misspelled }),
	voVerbosityOf("Numbers", []string{"Words", "Digits"},
		preset.VoiceOverNumbersSettings(), preset.VoiceOverNumbersWords,
		func(s *voTextSettings) *preset.VoiceOverNumbers { return &s.numbers }),
}

// voVerbosityName names the Verbosity rotor in a result.
const voVerbosityName = "VoiceOver's Verbosity rotor"

// voOpenVerbosity opens the Verbosity rotor (VO+V) on the list used last,
// saying its name and current setting.
func voOpenVerbosity(a *announcer) string {
	list := max(slices.IndexFunc(voVerbosityListsOf(a.voText), func(l voVerbosityList) bool { return l.name == a.vo.verbosity }), 0)
	m := &voMenu{verbosity: true, url: a.page.URL(), list: list}
	a.vo.menu = m
	voShowVerbosity(a, m)
	l := voVerbosityListsOf(a.voText)[list]
	return fmt.Sprintf("%s opened on %s, now %q: ArrowRight / ArrowLeft go to the next / previous setting (Verbosity, Punctuation, Typing Echo, Text Attributes, Capitals, Deleting Text, Links, Repeated Punctuation, Repeated Spaces, Line Indentation, Moving the Cursor, Misspelled Words, Numbers), ArrowUp / ArrowDown say each value, Space selects the one said (for the session), Escape closes. Keys go to it, not the page.",
		voVerbosityName, l.name, l.labels[m.sel])
}

// voShowVerbosity puts m on its list's current setting and says the list's
// name and that setting.
func voShowVerbosity(a *announcer, m *voMenu) {
	l := voVerbosityListsOf(a.voText)[m.list]
	m.sel = l.get(a.voText)
	a.vo.verbosity = l.name
	sayVO(a, l.name, l.labels[m.sel])
}

// voVerbosityKey handles k while the Verbosity rotor is open.
func voVerbosityKey(a *announcer, k key) string {
	m := a.vo.menu
	l := voVerbosityListsOf(a.voText)[m.list]
	mods := k.ctrl || k.alt || k.meta || k.cmd || k.nvda || k.vo || k.shift
	switch {
	case (k.base == "Escape" && !mods) || (k.fn && k.base == "Tab"):
		a.vo.menu = nil
		return voVerbosityName + " closed; its settings stay for the session. Keys reach the page again."
	case (k.base == "ArrowLeft" || k.base == "ArrowRight") && !mods:
		n := len(voVerbosityListsOf(a.voText))
		if k.base == "ArrowRight" {
			m.list = (m.list + 1) % n
		} else {
			m.list = (m.list - 1 + n) % n
		}
		voShowVerbosity(a, m)
		l = voVerbosityListsOf(a.voText)[m.list]
		return fmt.Sprintf("%s is on %s, now %q (ArrowUp / ArrowDown say its values, Space selects one).", voVerbosityName, l.name, l.labels[m.sel])
	case (k.base == "ArrowDown" || k.base == "ArrowUp") && !mods:
		step := 1
		if k.base == "ArrowUp" {
			step = -1
		}
		if m.sel+step < 0 || m.sel+step >= len(l.labels) {
			return fmt.Sprintf("%s: %s has no value that way; nothing was said.", voVerbosityName, l.name)
		}
		m.sel += step
		sayVO(a, l.labels[m.sel])
		return fmt.Sprintf("%s says %s's value %q (Space selects it; it isn't selected yet).", voVerbosityName, l.name, l.labels[m.sel])
	case (k.base == "Space" || k.base == "Enter" || k.base == "NumpadEnter") && !mods:
		l.set(&a.voText, m.sel)
		if a.voAct.base != nil {
			// "For the session": it outlives the activity in force, which
			// restores the session's own settings on leaving.
			l.set(&a.voAct.base.text, m.sel)
		}
		if l.name == "Text Attributes" {
			voSeedAttrs(a)
		}
		sayVO(a, l.labels[m.sel])
		note := ""
		if l.name == "Verbosity" {
			note = voSpeechVerbosityNote(a.voText) + voControlVerbosityNote(a.voText, a.voControls)
		}
		return fmt.Sprintf("%s set %s to %q for the session; it is still open (Escape closes it).%s", voVerbosityName, l.name, l.labels[m.sel], note)
	}
	return voVerbosityName + " is open: that key does nothing there, and it reached neither the page nor NVDA (Escape closes it)."
}

// voLinksSilent reports whether VoiceOver says nothing before a link's text:
// neither "link", nor a tone, nor a pitch marker (Do Nothing).
func voLinksSilent(s voTextSettings) bool {
	return !voSpeakLink(s) && !voLinkTonePlayed(s) && !voLinkPitched(s)
}

// SetVoiceOverTextAttributes sets VoiceOver's Verbosity > Text > "When text
// attributes change" for b (preset.Preset's VoiceOverTextAttributes; "" is
// Do Nothing, taken as the default).
func SetVoiceOverTextAttributes(b *Browser, v preset.VoiceOverTextAttributes) {
	setVoiceOverText(b, func(s *voTextSettings) { s.attributes = v })
}

// SetVoiceOverRepeatedPunctuation sets VoiceOver's Verbosity > Text >
// "Repeated punctuation" for b (preset.Preset's
// VoiceOverRepeatedPunctuation; "" is Always, taken as the default).
func SetVoiceOverRepeatedPunctuation(b *Browser, v preset.VoiceOverRepeatedPunctuation) {
	setVoiceOverText(b, func(s *voTextSettings) { s.repeatedPunct = v })
}

// SetVoiceOverRepeatedSpaces sets VoiceOver's Verbosity > Text > "Repeated
// spaces" for b (preset.Preset's VoiceOverRepeatedSpaces; "" is Do Nothing,
// taken as the default).
func SetVoiceOverRepeatedSpaces(b *Browser, v preset.VoiceOverRepeatedSpaces) {
	setVoiceOverText(b, func(s *voTextSettings) { s.repeatedSpaces = v })
}

// SetVoiceOverIndentation sets VoiceOver's Verbosity > Text > "Line
// Indentation" for b (preset.Preset's VoiceOverIndentation; "" is Do
// Nothing, taken as the default).
func SetVoiceOverIndentation(b *Browser, v preset.VoiceOverIndentation) {
	setVoiceOverText(b, func(s *voTextSettings) { s.indentation = v })
}

// SetVoiceOverMovingCursor sets VoiceOver's Verbosity > Text > "When moving
// the cursor" for b (preset.Preset's VoiceOverMovingCursor; "" is Speak Text
// the Cursor Passes, taken as the default).
func SetVoiceOverMovingCursor(b *Browser, v preset.VoiceOverMovingCursor) {
	setVoiceOverText(b, func(s *voTextSettings) { s.cursor = v })
}

// SetVoiceOverMisspelled sets VoiceOver's Verbosity > Text > "When
// encountering a misspelled word" for b (preset.Preset's
// VoiceOverMisspelled; "" is Do Nothing, taken as the default).
func SetVoiceOverMisspelled(b *Browser, v preset.VoiceOverMisspelled) {
	setVoiceOverText(b, func(s *voTextSettings) { s.misspelled = v })
}

// SetVoiceOverNumbers sets VoiceOver's Verbosity > Text > "Read numbers as"
// for b (preset.Preset's VoiceOverNumbers; "" is Words, taken as the
// default).
func SetVoiceOverNumbers(b *Browser, v preset.VoiceOverNumbers) {
	setVoiceOverText(b, func(s *voTextSettings) { s.numbers = v })
}
