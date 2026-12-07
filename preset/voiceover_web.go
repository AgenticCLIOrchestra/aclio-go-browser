package preset

import (
	"fmt"
	"slices"
)

// VoiceOver Utility's Web > Navigation settings
// (https://support.apple.com/guide/voiceover/cpvouwebnavigation/mac), as
// Preset's VoiceOverNavigateImages, VoiceOverWebAnnouncementsOff,
// VoiceOverRowColumnNumbersOff and VoiceOverGroupTableItems set them. The
// zero value of each is VoiceOver's default. "Navigate webpages by" is DOM
// order, its default, always: Grouping items isn't simulated, nor is
// "Always allow keyboard commands to navigate websites".

// VoiceOverNavigateImages is VoiceOver's "Navigate Images" setting: which
// images the VoiceOver cursor stops on.
type VoiceOverNavigateImages string

const (
	VoiceOverImagesNever            VoiceOverNavigateImages = "never"
	VoiceOverImagesWithDescriptions VoiceOverNavigateImages = "with descriptions" // the default
	VoiceOverImagesAlways           VoiceOverNavigateImages = "always"
)

// VoiceOverNavigateImagesSettings returns every VoiceOverNavigateImages, in
// VoiceOver Utility's order.
func VoiceOverNavigateImagesSettings() []VoiceOverNavigateImages {
	return []VoiceOverNavigateImages{VoiceOverImagesNever, VoiceOverImagesWithDescriptions, VoiceOverImagesAlways}
}

// VoiceOverOptions are the VoiceOver settings that change its focus speech
// (AnnounceWith) beyond its language; the zero value is VoiceOver's
// defaults.
type VoiceOverOptions struct {
	// RowColumnNumbersOff is "Speak column and row numbers" off (Preset's
	// VoiceOverRowColumnNumbersOff): a table cell's speech leaves out its
	// "row 2 of 3, column 2 of 2".
	RowColumnNumbersOff bool
	// TableRowHeaderOff is Verbosity > Announcements > "Speak header when
	// navigating across a table row" off (Preset's
	// VoiceOverTableRowHeaderOff): a table cell reached across a row (in the
	// same row of the same table as the cell before) leaves out its column's
	// header text.
	TableRowHeaderOff bool
}

// validateVoiceOverWeb reports p's VoiceOver Web settings that are neither
// empty (the default) nor one of VoiceOver's.
func validateVoiceOverWeb(p Preset) []error {
	if v := p.VoiceOverNavigateImages; v != "" && !slices.Contains(VoiceOverNavigateImagesSettings(), v) {
		return []error{fmt.Errorf("VoiceOverNavigateImages: unknown setting %q", v)}
	}
	return nil
}
