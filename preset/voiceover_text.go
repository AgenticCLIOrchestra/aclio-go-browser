package preset

import (
	"fmt"
	"slices"
)

// VoiceOver Utility's Verbosity > Text settings
// (https://support.apple.com/guide/voiceover/cpvouverbtext/mac), as
// Preset's VoiceOverPunctuation, VoiceOverTypingEcho, VoiceOverCapitals,
// VoiceOverDeleting, VoiceOverLinks and VoiceOverTextAttributes set them. Each value is Apple's menu
// wording in lower case; the empty string is VoiceOver's default. VoiceOver's
// Verbosity rotor (VO+V) changes them for the session.

// VoiceOverPunctuation is VoiceOver's "Punctuation" setting: how much
// punctuation it speaks in the text it reads.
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

// validateVoiceOverText reports each of p's VoiceOver text verbosity
// settings that is neither empty (the default) nor one of VoiceOver's.
func validateVoiceOverText(p Preset) []error {
	var errs []error
	check := func(field, v string, ok bool) {
		if v != "" && !ok {
			errs = append(errs, fmt.Errorf("%s: unknown setting %q", field, v))
		}
	}
	check("VoiceOverPunctuation", string(p.VoiceOverPunctuation), slices.Contains(VoiceOverPunctuations(), p.VoiceOverPunctuation))
	check("VoiceOverTypingEcho", string(p.VoiceOverTypingEcho), slices.Contains(VoiceOverTypingEchoes(), p.VoiceOverTypingEcho))
	check("VoiceOverCapitals", string(p.VoiceOverCapitals), slices.Contains(VoiceOverCapitalsSettings(), p.VoiceOverCapitals))
	check("VoiceOverDeleting", string(p.VoiceOverDeleting), slices.Contains(VoiceOverDeletingSettings(), p.VoiceOverDeleting))
	check("VoiceOverLinks", string(p.VoiceOverLinks), slices.Contains(VoiceOverLinksSettings(), p.VoiceOverLinks))
	check("VoiceOverTextAttributes", string(p.VoiceOverTextAttributes), slices.Contains(VoiceOverTextAttributesSettings(), p.VoiceOverTextAttributes))
	return errs
}
