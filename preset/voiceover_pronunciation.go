package preset

import (
	"fmt"
	"strings"
)

// VoiceOverPronunciation is one substitution of VoiceOver Utility's Speech >
// Pronunciation (https://support.apple.com/guide/voiceover/cpvousppronun/mac):
// Text, "Words, acronyms, or symbols for which you have specified a
// pronunciation", is said as Substitution, "Pronunciations you specified";
// IgnoreCase is its "Ignore Case" ("Ignore capitalization"). Its
// Application is always Google Chrome (or All Apps), so it has none.
type VoiceOverPronunciation struct {
	Text         string
	Substitution string
	IgnoreCase   bool
}

// validateVoiceOverPronunciations reports each problem of p's pronunciation
// substitutions: an empty Text (white space alone counts as empty), one
// that repeats an earlier entry's (ignoring case when either ignores it),
// an empty Substitution.
func validateVoiceOverPronunciations(p Preset) []error {
	var errs []error
	for i, e := range p.VoiceOverPronunciations {
		field := fmt.Sprintf("VoiceOverPronunciations[%d]", i)
		text := strings.TrimSpace(e.Text)
		switch {
		case text == "":
			errs = append(errs, fmt.Errorf("%s: empty text", field))
		default:
			for _, prev := range p.VoiceOverPronunciations[:i] {
				t := strings.TrimSpace(prev.Text)
				if t == text || (e.IgnoreCase || prev.IgnoreCase) && strings.EqualFold(t, text) {
					errs = append(errs, fmt.Errorf("%s: duplicate text %q", field, e.Text))
					break
				}
			}
		}
		if strings.TrimSpace(e.Substitution) == "" {
			errs = append(errs, fmt.Errorf("%s: empty substitution", field))
		}
	}
	return errs
}
