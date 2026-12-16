package preset

import (
	"fmt"
	"slices"
)

// VoiceOver Utility's Verbosity > Text settings
// (https://support.apple.com/guide/voiceover/cpvouverbtext/mac), as
// Preset's VoiceOverPunctuation, VoiceOverTypingEcho, VoiceOverCapitals,
// VoiceOverDeleting, VoiceOverLinks, VoiceOverTextAttributes,
// VoiceOverRepeatedPunctuation, VoiceOverRepeatedSpaces,
// VoiceOverIndentation, VoiceOverMovingCursor, VoiceOverMisspelled and
// VoiceOverNumbers set them, with Verbosity > Speech's
// VoiceOverSpeechVerbosity. Each value is Apple's menu wording in lower
// case (where Apple prints only a description, its words: low confidence);
// the empty string is VoiceOver's default. VoiceOver's Verbosity rotor
// (VO+V) changes them for the session.

// VoiceOverPunctuation is VoiceOver's "Punctuation" setting: how much
// punctuation it speaks in the text it reads. Besides its three levels it
// may name one of Preset's VoiceOverPunctuationGroups
// (voiceover_punctuation.go).
type VoiceOverPunctuation string

const (
	VoiceOverPunctuationSome VoiceOverPunctuation = "some" // the default
	VoiceOverPunctuationAll  VoiceOverPunctuation = "all"
	VoiceOverPunctuationNone VoiceOverPunctuation = "none"
)

// VoiceOverPunctuations returns every VoiceOverPunctuation, in VoiceOver
// Utility's order.
func VoiceOverPunctuations() []VoiceOverPunctuation {
	return []VoiceOverPunctuation{VoiceOverPunctuationAll, VoiceOverPunctuationSome, VoiceOverPunctuationNone}
}

// VoiceOverTypingEcho is VoiceOver's "While typing speak" setting.
type VoiceOverTypingEcho string

const (
	VoiceOverTypingCharactersAndWords VoiceOverTypingEcho = "characters and words" // the default
	VoiceOverTypingCharacters         VoiceOverTypingEcho = "characters"
	VoiceOverTypingWords              VoiceOverTypingEcho = "words"
	VoiceOverTypingNothing            VoiceOverTypingEcho = "nothing"
)

// VoiceOverTypingEchoes returns every VoiceOverTypingEcho, in VoiceOver
// Utility's order.
func VoiceOverTypingEchoes() []VoiceOverTypingEcho {
	return []VoiceOverTypingEcho{VoiceOverTypingCharacters, VoiceOverTypingWords, VoiceOverTypingCharactersAndWords, VoiceOverTypingNothing}
}

// VoiceOverCapitals is VoiceOver's "When reading a capital letter" setting.
type VoiceOverCapitals string

const (
	VoiceOverCapitalsChangePitch VoiceOverCapitals = "change pitch" // the default
	VoiceOverCapitalsPlayTone    VoiceOverCapitals = "play tone"
	VoiceOverCapitalsSpeakCap    VoiceOverCapitals = "speak cap"
	VoiceOverCapitalsDoNothing   VoiceOverCapitals = "do nothing"
)

// VoiceOverCapitalsSettings returns every VoiceOverCapitals, in VoiceOver
// Utility's order.
func VoiceOverCapitalsSettings() []VoiceOverCapitals {
	return []VoiceOverCapitals{VoiceOverCapitalsChangePitch, VoiceOverCapitalsPlayTone, VoiceOverCapitalsSpeakCap, VoiceOverCapitalsDoNothing}
}

// VoiceOverDeleting is VoiceOver's "When deleting text" setting.
type VoiceOverDeleting string

const (
	VoiceOverDeletingChangePitch VoiceOverDeleting = "change pitch" // the default
	VoiceOverDeletingPlayTone    VoiceOverDeleting = "play tone"
	VoiceOverDeletingSpeak       VoiceOverDeleting = "speak"
	VoiceOverDeletingDoNothing   VoiceOverDeleting = "do nothing"
)

// VoiceOverDeletingSettings returns every VoiceOverDeleting, in VoiceOver
// Utility's order.
func VoiceOverDeletingSettings() []VoiceOverDeleting {
	return []VoiceOverDeleting{VoiceOverDeletingChangePitch, VoiceOverDeletingPlayTone, VoiceOverDeletingSpeak, VoiceOverDeletingDoNothing}
}

// VoiceOverLinks is VoiceOver's "When encountering a link/attachment"
// setting.
type VoiceOverLinks string

const (
	VoiceOverLinksSpeak       VoiceOverLinks = "speak" // the default (medium confidence)
	VoiceOverLinksChangePitch VoiceOverLinks = "change pitch"
	VoiceOverLinksPlayTone    VoiceOverLinks = "play tone"
	VoiceOverLinksDoNothing   VoiceOverLinks = "do nothing"
)

// VoiceOverLinksSettings returns every VoiceOverLinks, in VoiceOver
// Utility's order.
func VoiceOverLinksSettings() []VoiceOverLinks {
	return []VoiceOverLinks{VoiceOverLinksSpeak, VoiceOverLinksChangePitch, VoiceOverLinksPlayTone, VoiceOverLinksDoNothing}
}

// VoiceOverTextAttributes is VoiceOver's "When text attributes change"
// setting: what it does before text whose bold, italic, underline or font
// size differs from the text it read before.
type VoiceOverTextAttributes string

const (
	// VoiceOverTextAttributesDoNothing is taken as the default (Apple doesn't
	// state it; low confidence).
	VoiceOverTextAttributesDoNothing VoiceOverTextAttributes = "do nothing"
	VoiceOverTextAttributesPlayTone  VoiceOverTextAttributes = "play tone"
	VoiceOverTextAttributesSpeak     VoiceOverTextAttributes = "speak attributes"
)

// VoiceOverTextAttributesSettings returns every VoiceOverTextAttributes, in
// VoiceOver Utility's order.
func VoiceOverTextAttributesSettings() []VoiceOverTextAttributes {
	return []VoiceOverTextAttributes{VoiceOverTextAttributesDoNothing, VoiceOverTextAttributesPlayTone, VoiceOverTextAttributesSpeak}
}

// VoiceOverRepeatedPunctuation is VoiceOver's "Repeated punctuation"
// setting: "Choose how you want to hear repeated punctuation: always, with a
// count, or a specific number of times" (a run of two or more of the same
// mark, "!!!").
type VoiceOverRepeatedPunctuation string

const (
	// VoiceOverRepeatedPunctuationAlways is taken as the default (Apple
	// doesn't state it; low confidence): each mark as the punctuation
	// setting has it.
	VoiceOverRepeatedPunctuationAlways VoiceOverRepeatedPunctuation = "always"
	// VoiceOverRepeatedPunctuationCount says the run as a count: "3
	// exclamation points".
	VoiceOverRepeatedPunctuationCount VoiceOverRepeatedPunctuation = "with a count"
	// VoiceOverRepeatedPunctuationTimes says no more of the run than a
	// number of marks (VoiceOver Utility's number isn't simulated: 3).
	VoiceOverRepeatedPunctuationTimes VoiceOverRepeatedPunctuation = "a specific number of times"
)

// VoiceOverRepeatedPunctuationSettings returns every
// VoiceOverRepeatedPunctuation, in Apple's order.
func VoiceOverRepeatedPunctuationSettings() []VoiceOverRepeatedPunctuation {
	return []VoiceOverRepeatedPunctuation{VoiceOverRepeatedPunctuationAlways, VoiceOverRepeatedPunctuationCount, VoiceOverRepeatedPunctuationTimes}
}

// VoiceOverRepeatedSpaces is VoiceOver's "Repeated spaces" setting: "Hear
// repeated spaces as a count or sound effect, or choose not to hear repeated
// spaces."
type VoiceOverRepeatedSpaces string

const (
	// VoiceOverRepeatedSpacesCount says "4 spaces" (low confidence: Apple
	// prints no words). AppleVis's verbosity guide for macOS Sequoia 15.3
	// heard "Two Space" for two spaces and notes that "it should say Two
	// Spaces"; the plural is kept until that is confirmed: if VoiceOver says
	// the singular, correct session's voWords "spaces" (voiceover.go;
	// votext.go's voCountOf says it).
	VoiceOverRepeatedSpacesCount    VoiceOverRepeatedSpaces = "speak count"
	VoiceOverRepeatedSpacesPlayTone VoiceOverRepeatedSpaces = "play tone"
	// VoiceOverRepeatedSpacesDoNothing is taken as the default (Apple
	// doesn't state it; low confidence).
	VoiceOverRepeatedSpacesDoNothing VoiceOverRepeatedSpaces = "do nothing"
)

// VoiceOverRepeatedSpacesSettings returns every VoiceOverRepeatedSpaces, in
// Apple's order.
func VoiceOverRepeatedSpacesSettings() []VoiceOverRepeatedSpaces {
	return []VoiceOverRepeatedSpaces{VoiceOverRepeatedSpacesCount, VoiceOverRepeatedSpacesPlayTone, VoiceOverRepeatedSpacesDoNothing}
}

// VoiceOverIndentation is VoiceOver's "Line Indentation" setting: "Hear
// leading whitespace spoken as the number of spaces and tabs, or as the
// level of indentation (spoken or sounded)."
type VoiceOverIndentation string

const (
	VoiceOverIndentationSpacesAndTabs VoiceOverIndentation = "speak spaces and tabs" // "4 spaces"
	VoiceOverIndentationLevel         VoiceOverIndentation = "speak level"           // "indent level 1"
	VoiceOverIndentationLevelTone     VoiceOverIndentation = "play level tone"
	// VoiceOverIndentationDoNothing is taken as the default (Apple doesn't
	// state it; low confidence).
	VoiceOverIndentationDoNothing VoiceOverIndentation = "do nothing"
)

// VoiceOverIndentationSettings returns every VoiceOverIndentation, in
// Apple's order.
func VoiceOverIndentationSettings() []VoiceOverIndentation {
	return []VoiceOverIndentation{VoiceOverIndentationSpacesAndTabs, VoiceOverIndentationLevel, VoiceOverIndentationLevelTone, VoiceOverIndentationDoNothing}
}

// VoiceOverMovingCursor is VoiceOver's "When moving the cursor" setting.
type VoiceOverMovingCursor string

const (
	// VoiceOverMovingCursorPassed is taken as the default (Apple doesn't
	// state it; low confidence), as simulated before.
	VoiceOverMovingCursorPassed VoiceOverMovingCursor = "speak text the cursor passes"
	VoiceOverMovingCursorRight  VoiceOverMovingCursor = "speak text to the right of the cursor"
)

// VoiceOverMovingCursorSettings returns every VoiceOverMovingCursor, in
// Apple's order.
func VoiceOverMovingCursorSettings() []VoiceOverMovingCursor {
	return []VoiceOverMovingCursor{VoiceOverMovingCursorPassed, VoiceOverMovingCursorRight}
}

// VoiceOverMisspelled is VoiceOver's "When encountering a misspelled word"
// setting.
type VoiceOverMisspelled string

const (
	// VoiceOverMisspelledDoNothing is taken as the default (Apple doesn't
	// state it; low confidence).
	VoiceOverMisspelledDoNothing   VoiceOverMisspelled = "do nothing"
	VoiceOverMisspelledPlayTone    VoiceOverMisspelled = "play tone"
	VoiceOverMisspelledSpeak       VoiceOverMisspelled = "speak attributes"
	VoiceOverMisspelledChangePitch VoiceOverMisspelled = "change pitch"
)

// VoiceOverMisspelledSettings returns every VoiceOverMisspelled, in Apple's
// order.
func VoiceOverMisspelledSettings() []VoiceOverMisspelled {
	return []VoiceOverMisspelled{VoiceOverMisspelledDoNothing, VoiceOverMisspelledPlayTone, VoiceOverMisspelledSpeak, VoiceOverMisspelledChangePitch}
}

// VoiceOverNumbers is VoiceOver's "Read numbers as" setting.
type VoiceOverNumbers string

const (
	// VoiceOverNumbersWords is taken as the default (Apple doesn't state
	// it; low confidence).
	VoiceOverNumbersWords  VoiceOverNumbers = "words"
	VoiceOverNumbersDigits VoiceOverNumbers = "digits" // "123" is "1 2 3"
)

// VoiceOverNumbersSettings returns every VoiceOverNumbers, in Apple's order.
func VoiceOverNumbersSettings() []VoiceOverNumbers {
	return []VoiceOverNumbers{VoiceOverNumbersWords, VoiceOverNumbersDigits}
}

// VoiceOverSpeechVerbosity is VoiceOver Utility's Verbosity > Speech >
// "Default Speech Verbosity" (https://support.apple.com/guide/voiceover/cpvouverbgeneral/mac):
// "Choose the default verbosity level—High, Medium, or Low—for items on the
// screen." "By default, VoiceOver provides a high level of detail"
// (https://support.apple.com/guide/voiceover/vo27984/mac). Apple documents
// one thing Low leaves out: VoiceOver "identifies the activity" a website
// switches to only "if verbosity is set to Medium or High"
// (https://support.apple.com/guide/voiceover/use-voiceover-activities-vo35752/mac).
// Otherwise it doesn't say what Medium or Low leave out, so the simulation
// speaks at High for each (the session keeps the setting, for when that is
// known).
type VoiceOverSpeechVerbosity string

const (
	VoiceOverSpeechVerbosityHigh   VoiceOverSpeechVerbosity = "high" // the default
	VoiceOverSpeechVerbosityMedium VoiceOverSpeechVerbosity = "medium"
	VoiceOverSpeechVerbosityLow    VoiceOverSpeechVerbosity = "low"
)

// VoiceOverSpeechVerbositySettings returns every VoiceOverSpeechVerbosity, in
// Apple's order.
func VoiceOverSpeechVerbositySettings() []VoiceOverSpeechVerbosity {
	return []VoiceOverSpeechVerbosity{VoiceOverSpeechVerbosityHigh, VoiceOverSpeechVerbosityMedium, VoiceOverSpeechVerbosityLow}
}

// validateVoiceOverText reports each of p's VoiceOver text verbosity
// settings (and its default speech verbosity) that is neither empty (the
// default) nor one of VoiceOver's (VoiceOverPunctuation may name one of its
// custom groups), and each problem of its custom punctuation groups.
func validateVoiceOverText(p Preset) []error {
	var errs []error
	check := func(field, v string, ok bool) {
		if v != "" && !ok {
			errs = append(errs, fmt.Errorf("%s: unknown setting %q", field, v))
		}
	}
	check("VoiceOverSpeechVerbosity", string(p.VoiceOverSpeechVerbosity), slices.Contains(VoiceOverSpeechVerbositySettings(), p.VoiceOverSpeechVerbosity))
	_, group := VoiceOverPunctuationGroupOf(p.VoiceOverPunctuationGroups, p.VoiceOverPunctuation)
	check("VoiceOverPunctuation", string(p.VoiceOverPunctuation), group || slices.Contains(VoiceOverPunctuations(), p.VoiceOverPunctuation))
	errs = append(errs, validateVoiceOverPunctuationGroups(p)...)
	errs = append(errs, validateVoiceOverPronunciations(p)...)
	check("VoiceOverTypingEcho", string(p.VoiceOverTypingEcho), slices.Contains(VoiceOverTypingEchoes(), p.VoiceOverTypingEcho))
	check("VoiceOverCapitals", string(p.VoiceOverCapitals), slices.Contains(VoiceOverCapitalsSettings(), p.VoiceOverCapitals))
	check("VoiceOverDeleting", string(p.VoiceOverDeleting), slices.Contains(VoiceOverDeletingSettings(), p.VoiceOverDeleting))
	check("VoiceOverLinks", string(p.VoiceOverLinks), slices.Contains(VoiceOverLinksSettings(), p.VoiceOverLinks))
	check("VoiceOverTextAttributes", string(p.VoiceOverTextAttributes), slices.Contains(VoiceOverTextAttributesSettings(), p.VoiceOverTextAttributes))
	check("VoiceOverRepeatedPunctuation", string(p.VoiceOverRepeatedPunctuation), slices.Contains(VoiceOverRepeatedPunctuationSettings(), p.VoiceOverRepeatedPunctuation))
	check("VoiceOverRepeatedSpaces", string(p.VoiceOverRepeatedSpaces), slices.Contains(VoiceOverRepeatedSpacesSettings(), p.VoiceOverRepeatedSpaces))
	check("VoiceOverIndentation", string(p.VoiceOverIndentation), slices.Contains(VoiceOverIndentationSettings(), p.VoiceOverIndentation))
	check("VoiceOverMovingCursor", string(p.VoiceOverMovingCursor), slices.Contains(VoiceOverMovingCursorSettings(), p.VoiceOverMovingCursor))
	check("VoiceOverMisspelled", string(p.VoiceOverMisspelled), slices.Contains(VoiceOverMisspelledSettings(), p.VoiceOverMisspelled))
	check("VoiceOverNumbers", string(p.VoiceOverNumbers), slices.Contains(VoiceOverNumbersSettings(), p.VoiceOverNumbers))
	return errs
}
