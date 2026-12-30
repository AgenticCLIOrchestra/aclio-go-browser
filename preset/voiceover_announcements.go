package preset

import (
	"fmt"
	"slices"
)

// VoiceOver Utility's Verbosity > Announcements settings for changes under
// the VoiceOver cursor
// (https://support.apple.com/en-au/guide/voiceover/cpvouverbann/10/mac/27),
// as Preset's VoiceOverStatusChanges, VoiceOverProgressChanges and
// VoiceOverRowChanges set them (VoiceOverSizeUnits, below, is the tab's
// "Speak size and position in"). Chromium on macOS posts a value changed
// notification for an element's checked state, range value, selected value
// and text field value, a row count changed notification for a table's rows
// and an expanded changed notification for its expanded state
// (browser_accessibility_manager_mac.mm), for every element; VoiceOver speaks
// those of the item under its cursor. Each value is Apple's menu wording in
// lower case; the empty string is the default. Apple's "Hear changes in
// progress or status" (https://support.apple.com/guide/voiceover/vo14110/mac)
// says "By default, VoiceOver announces when the progress bar or status text
// in the VoiceOver cursor changes" (so not Do Nothing; it gives both a spoken
// example and a ticking sound): Speak Text / Speak Update is taken over Play
// Tone for status and progress (medium-low confidence; TetraLogical's
// contrary progress note is weighed in session/vocursorchange.go). Apple
// doesn't print the rows default: Speak Update is taken as it (low
// confidence).

// VoiceOverStatusChanges is VoiceOver's "When status text changes under
// VoiceOver cursor" setting.
type VoiceOverStatusChanges string

const (
	VoiceOverStatusPlayTone  VoiceOverStatusChanges = "play tone"
	VoiceOverStatusSpeakText VoiceOverStatusChanges = "speak text" // the default (medium-low confidence)
	VoiceOverStatusDoNothing VoiceOverStatusChanges = "do nothing"
)

// VoiceOverStatusChangesSettings returns every VoiceOverStatusChanges, in
// VoiceOver Utility's order.
func VoiceOverStatusChangesSettings() []VoiceOverStatusChanges {
	return []VoiceOverStatusChanges{VoiceOverStatusPlayTone, VoiceOverStatusSpeakText, VoiceOverStatusDoNothing}
}

// VoiceOverProgressChanges is VoiceOver's "When progress indicator changes
// under VoiceOver cursor" setting.
type VoiceOverProgressChanges string

const (
	VoiceOverProgressPlayTone    VoiceOverProgressChanges = "play tone"
	VoiceOverProgressSpeakUpdate VoiceOverProgressChanges = "speak update" // the default (medium-low confidence)
	VoiceOverProgressDoNothing   VoiceOverProgressChanges = "do nothing"
)

// VoiceOverProgressChangesSettings returns every VoiceOverProgressChanges,
// in VoiceOver Utility's order.
func VoiceOverProgressChangesSettings() []VoiceOverProgressChanges {
	return []VoiceOverProgressChanges{VoiceOverProgressPlayTone, VoiceOverProgressSpeakUpdate, VoiceOverProgressDoNothing}
}

// VoiceOverRowChanges is VoiceOver's "When number of rows change under
// VoiceOver cursor" setting.
type VoiceOverRowChanges string

const (
	VoiceOverRowsPlayTone    VoiceOverRowChanges = "play tone"
	VoiceOverRowsSpeakUpdate VoiceOverRowChanges = "speak update" // the default (low confidence)
	VoiceOverRowsDoNothing   VoiceOverRowChanges = "do nothing"
)

// VoiceOverRowChangesSettings returns every VoiceOverRowChanges, in
// VoiceOver Utility's order.
func VoiceOverRowChangesSettings() []VoiceOverRowChanges {
	return []VoiceOverRowChanges{VoiceOverRowsPlayTone, VoiceOverRowsSpeakUpdate, VoiceOverRowsDoNothing}
}

// VoiceOverSizeUnits is VoiceOver Utility's Verbosity > Announcements >
// "Speak size and position in" ("Choose how you want to hear size and
// position: Inches, Millimetres, or Points",
// https://support.apple.com/guide/voiceover/announcements-tab-cpvouverbann/mac),
// the unit of VO-Fn-F4-F4's insertion point, VO-Fn-F5-F5's pointer and
// VO-Fn-Command-F3's and VO-Fn-Command-F2's size and position. Apple doesn't
// print the default: its own example ("Insertion point is two inches right,
// five inches down from top-left corner of edit text", cpvokys03) and users'
// reports (AppleVis) use inches, so Inches is taken as it (medium-low
// confidence); the empty string is Inches.
type VoiceOverSizeUnits string

const (
	VoiceOverSizeInches      VoiceOverSizeUnits = "inches" // the default (medium-low confidence)
	VoiceOverSizeMillimeters VoiceOverSizeUnits = "millimeters"
	VoiceOverSizePoints      VoiceOverSizeUnits = "points"
)

// VoiceOverSizeUnitsSettings returns every VoiceOverSizeUnits, in VoiceOver
// Utility's order.
func VoiceOverSizeUnitsSettings() []VoiceOverSizeUnits {
	return []VoiceOverSizeUnits{VoiceOverSizeInches, VoiceOverSizeMillimeters, VoiceOverSizePoints}
}

// VoiceOverRowCount is the rows part of the table size VoiceOver says
// (tableSizeVoiceOver, after the columns): "3 rows", "1 row". It is not
// what Speak Update says when the row count changes ("2 rows added").
func VoiceOverRowCount(rows int) string {
	return plural(max(rows, 0), "row", "rows")
}

// VoiceOverProgressValue is a progress bar's value as VoiceOver says it
// (voiceOverValue: its value text, else its number as a percentage of its
// range, "40 percent"), which VoiceOver speaks as it changes under its
// cursor; false when fe isn't a progress bar (as NVDAProgressValue has it).
func VoiceOverProgressValue(fe *FocusedElement) (string, bool) {
	if _, ok := NVDAProgressValue(fe); !ok {
		return "", false
	}
	return voiceOverValue(elementOf(fe)), true
}

// validateVoiceOverAnnouncements reports each of p's VoiceOver announcement
// settings that is neither empty (the default) nor one of VoiceOver's.
func validateVoiceOverAnnouncements(p Preset) []error {
	var errs []error
	check := func(field, v string, ok bool) {
		if v != "" && !ok {
			errs = append(errs, fmt.Errorf("%s: unknown setting %q", field, v))
		}
	}
	check("VoiceOverStatusChanges", string(p.VoiceOverStatusChanges), slices.Contains(VoiceOverStatusChangesSettings(), p.VoiceOverStatusChanges))
	check("VoiceOverProgressChanges", string(p.VoiceOverProgressChanges), slices.Contains(VoiceOverProgressChangesSettings(), p.VoiceOverProgressChanges))
	check("VoiceOverRowChanges", string(p.VoiceOverRowChanges), slices.Contains(VoiceOverRowChangesSettings(), p.VoiceOverRowChanges))
	check("VoiceOverSizeUnits", string(p.VoiceOverSizeUnits), slices.Contains(VoiceOverSizeUnitsSettings(), p.VoiceOverSizeUnits))
	check("VoiceOverModifier", string(p.VoiceOverModifier), slices.Contains(VoiceOverModifierSettings(), p.VoiceOverModifier))
	return errs
}

// VoiceOverModifier is VoiceOver Utility's General > "VoiceOver modifier"
// (https://support.apple.com/guide/voiceover/voiceover-modifier-unac048/mac):
// the key or keys VO stands for. Apple: "By default, you can use either Caps
// Lock or Control-Option as the VoiceOver modifier" (vo2681), and "When you
// use Caps Lock as the VoiceOver modifier, to type uppercase letters, you
// must quickly press the Caps Lock key twice". A press written VO+ is
// VoiceOver's under every choice; Control+Alt+ stays the keys it is (NVDA's
// Control+Alt+arrows), so "caps lock" and "caps lock or control option"
// behave the same here. The empty string is "control option" (Caps Lock
// the keyboard's), kept as the default so that NVDA, which shares the
// keyboard, hears Caps Lock as it always did; Apple's default is opt-in.
type VoiceOverModifier string

const (
	VoiceOverModifierEither        VoiceOverModifier = "caps lock or control option" // Apple's default
	VoiceOverModifierControlOption VoiceOverModifier = "control option"              // the zero value's keys
	VoiceOverModifierCapsLock      VoiceOverModifier = "caps lock"
)

// VoiceOverModifierSettings returns every VoiceOverModifier.
func VoiceOverModifierSettings() []VoiceOverModifier {
	return []VoiceOverModifier{VoiceOverModifierEither, VoiceOverModifierControlOption, VoiceOverModifierCapsLock}
}

// CapsLock reports whether Caps Lock is a VoiceOver modifier under m.
func (m VoiceOverModifier) CapsLock() bool {
	return m == VoiceOverModifierEither || m == VoiceOverModifierCapsLock
}
