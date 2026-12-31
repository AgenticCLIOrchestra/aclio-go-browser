package preset

import (
	"fmt"
	"slices"

	"github.com/agenticcliorchestra/aclio-go-browser/voiceoverlocale"
)

// VoiceOver Utility's Web > Navigation settings
// (https://support.apple.com/guide/voiceover/cpvouwebnavigation/mac), as
// Preset's VoiceOverNavigateBy, VoiceOverNavigateImages,
// VoiceOverWebAnnouncementsOff, VoiceOverRowColumnNumbersOff and
// VoiceOverGroupTableItems and VoiceOverAlwaysAllowKeyboardNav set them, and
// its Web > Web Rotor lists, as VoiceOverWebRotor sets them. The zero value
// of each is VoiceOver's default (taken as off for "Always allow keyboard
// commands to navigate websites", which Apple gives none for).

// VoiceOverNavigateBy is VoiceOver's "Navigate webpages by" setting: how the
// VoiceOver cursor moves through a webpage. Apple: DOM order, the default,
// "Move the VoiceOver cursor through a webpage based on the page's Document
// Object Model (DOM)"; Grouping items "Move the VoiceOver cursor from one
// group of information to the next, such as from one paragraph to the next
// paragraph", in any direction, to give context. Apple prints nothing
// VoiceOver says for a group: low confidence.
type VoiceOverNavigateBy string

const (
	VoiceOverNavigateDOMOrder VoiceOverNavigateBy = "dom order" // the default
	VoiceOverNavigateGrouping VoiceOverNavigateBy = "grouping items"
)

// VoiceOverNavigateBySettings returns every VoiceOverNavigateBy, in
// VoiceOver Utility's order.
func VoiceOverNavigateBySettings() []VoiceOverNavigateBy {
	return []VoiceOverNavigateBy{VoiceOverNavigateDOMOrder, VoiceOverNavigateGrouping}
}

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

// VoiceOverPageLoading is VoiceOver Utility's Web > General > "While a
// webpage loads" setting
// (https://support.apple.com/guide/voiceover/cpvouwebpageloading/mac):
// "Choose what you want to hear while a webpage is being displayed: Speak
// Progress, Play Tone, or Do Nothing"; "By default, VoiceOver speaks the
// percentage of the webpage that is loaded" (Chromium's AXLoadingProgress
// on the root web area).
type VoiceOverPageLoading string

const (
	VoiceOverPageLoadingSpeakProgress VoiceOverPageLoading = "speak progress" // the default
	VoiceOverPageLoadingPlayTone      VoiceOverPageLoading = "play tone"
	VoiceOverPageLoadingDoNothing     VoiceOverPageLoading = "do nothing"
)

// VoiceOverPageLoadingSettings returns every VoiceOverPageLoading, in
// VoiceOver Utility's order.
func VoiceOverPageLoadingSettings() []VoiceOverPageLoading {
	return []VoiceOverPageLoading{VoiceOverPageLoadingSpeakProgress, VoiceOverPageLoadingPlayTone, VoiceOverPageLoadingDoNothing}
}

// VoiceOver Utility's Navigation category
// (https://support.apple.com/guide/voiceover/cpvounav/mac), as Preset's
// VoiceOverInitialPosition, VoiceOverGrouping, VoiceOverCursorTrackingOff,
// VoiceOverMousePointer, VoiceOverCursorWrapping,
// VoiceOverSkipRedundantLabels, VoiceOverTabInteractOff,
// VoiceOverFastSearching and VoiceOverFastSearchKey set them. Apple states
// a default for Mouse pointer (Ignores VoiceOver cursor), and its Tab key
// page (https://support.apple.com/guide/voiceover/vo2753/mac) has
// "Automatically interact when using tab key" on; the others are taken as
// the behaviour simulated before they were (Keyboard focused item,
// Standard, synchronised, the rest off) and fast searching's key as Left
// Command: low confidence. The zero value of each is that default.

// VoiceOverInitialPosition is VoiceOver's "Initial position of VoiceOver
// cursor" setting: where its cursor starts in a page.
type VoiceOverInitialPosition string

const (
	VoiceOverInitialFocused   VoiceOverInitialPosition = "keyboard focused item" // the default (low confidence)
	VoiceOverInitialFirstItem VoiceOverInitialPosition = "first item in window"
)

// VoiceOverInitialPositionSettings returns every VoiceOverInitialPosition,
// in VoiceOver Utility's order.
func VoiceOverInitialPositionSettings() []VoiceOverInitialPosition {
	return []VoiceOverInitialPosition{VoiceOverInitialFocused, VoiceOverInitialFirstItem}
}

// VoiceOverGrouping is VoiceOver's "Grouping behavior" setting: how the
// VoiceOver cursor treats areas and groups. Apple: Standard "press
// VO-Shift-Down Arrow to interact … On webpages, VoiceOver may interact with
// some groups automatically"; Bookend groups "VoiceOver marks where an area
// or group starts and ends"; Announce groups "announces when you enter or
// leave an area or group"; Ignore groups "doesn't identify or announce areas
// or groups"; "Tables always require interaction."
type VoiceOverGrouping string

const (
	VoiceOverGroupingStandard VoiceOverGrouping = "standard" // the default (low confidence)
	VoiceOverGroupingBookend  VoiceOverGrouping = "bookend groups"
	VoiceOverGroupingAnnounce VoiceOverGrouping = "announce groups"
	VoiceOverGroupingIgnore   VoiceOverGrouping = "ignore groups"
)

// VoiceOverGroupingSettings returns every VoiceOverGrouping, in VoiceOver
// Utility's order.
func VoiceOverGroupingSettings() []VoiceOverGrouping {
	return []VoiceOverGrouping{VoiceOverGroupingStandard, VoiceOverGroupingBookend, VoiceOverGroupingAnnounce, VoiceOverGroupingIgnore}
}

// VoiceOverMousePointer is VoiceOver's "Mouse pointer" setting: how the
// mouse pointer and the VoiceOver cursor go together.
type VoiceOverMousePointer string

const (
	VoiceOverPointerIgnores VoiceOverMousePointer = "ignores" // Ignores VoiceOver cursor, Apple's stated default
	VoiceOverPointerFollows VoiceOverMousePointer = "follows" // Follows VoiceOver cursor
	VoiceOverPointerMoves   VoiceOverMousePointer = "moves"   // Moves VoiceOver cursor
)

// VoiceOverMousePointerSettings returns every VoiceOverMousePointer, in
// VoiceOver Utility's order.
func VoiceOverMousePointerSettings() []VoiceOverMousePointer {
	return []VoiceOverMousePointer{VoiceOverPointerIgnores, VoiceOverPointerFollows, VoiceOverPointerMoves}
}

// VoiceOverFastSearchKey is VoiceOver Utility's Navigation > "Enable fast
// searching" key pop-up ("Quickly search for the next or previous element
// on the screen that begins with a specified letter"), its choices "Left
// Command Key" and "Right Command Key": the Command key fast searching
// takes. Apple's navigate by letters page
// (https://support.apple.com/guide/voiceover/vo14100/mac): "Press the
// specified Command key and the letter. For example, press Left
// Command-S", with Shift for the previous item ("Left Command-Shift-S").
// AppleVis's Deep Dive into VoiceOver Utility: "When fast searching is
// enabled, the other command key will behave normally." Apple states no
// default; "" is VoiceOverFastSearchLeft, listed first and Apple's example
// (low confidence).
type VoiceOverFastSearchKey string

const (
	VoiceOverFastSearchLeft  VoiceOverFastSearchKey = "left" // the default (low confidence)
	VoiceOverFastSearchRight VoiceOverFastSearchKey = "right"
)

// VoiceOverFastSearchKeySettings returns every VoiceOverFastSearchKey, in
// VoiceOver Utility's order.
func VoiceOverFastSearchKeySettings() []VoiceOverFastSearchKey {
	return []VoiceOverFastSearchKey{VoiceOverFastSearchLeft, VoiceOverFastSearchRight}
}

// Takes reports whether a Command key on the right (right) or the left
// (!right) side is fast searching's under k.
func (k VoiceOverFastSearchKey) Takes(right bool) bool {
	if k == VoiceOverFastSearchRight {
		return right
	}
	return !right // "left" and "", the default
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
	// Controls are Verbosity > Speech > "Additional options", by control
	// (Preset's VoiceOverControlVerbosity): a control set to Custom says its
	// parts in its Order (focus speech and VoiceOverItemWith); a control
	// whose level is Low (its own, or SpeechVerbosity for Default) leaves
	// out what voControlLow says; the other levels speak as at High. Nil keeps
	// VoiceOver's own order.
	Controls map[string]VoiceOverControlSetting
	// SpeechVerbosity is Verbosity > Speech > "Default Speech Verbosity"
	// (Preset's VoiceOverSpeechVerbosity; "" is High), the level of each
	// control of Controls at Default: at Low a radio button's selection
	// state and "clickable" on text are left out (voControlLow).
	SpeechVerbosity VoiceOverSpeechVerbosity
	// Cursor is speech for the VoiceOver cursor reaching an item (its own
	// words for it, or the focus change a cursor move makes), not for
	// keyboard focus moving: a link is then its name, then "link" ("Read
	// more", "link"), where keyboard focus reaching it says its state words
	// and "link" first ("current page", "link", "Dashboards"); a table
	// cell, header cells included, says its place around its text ("row 2
	// of 3", "Region", "Europe", "column 1 of 3"; cursorCellVoiceOver).
	Cursor bool
	// HeadingRoleFirst says a heading's role words ("heading level 1")
	// before its name, as real VoiceOver does for "Last heading".
	HeadingRoleFirst bool
	// Locale is the locale Chrome's words for VoiceOver are in (Preset's
	// VoiceOverLocale); nil is English.
	Locale *voiceoverlocale.Locale
}

// VoiceOverRotorList is one of the lists of VoiceOver Utility's Web > Web
// Rotor pane ("specify which items to include, and in what order, in the
// VoiceOver rotor when viewing webpages",
// https://support.apple.com/guide/voiceover/cpvouwebrotor/mac), by the name
// the rotor says. Apple doesn't print the pane's items: the names of those
// off by default are of low to medium confidence.
type VoiceOverRotorList string

const (
	VoiceOverRotorHeadings     VoiceOverRotorList = "Headings"
	VoiceOverRotorLinks        VoiceOverRotorList = "Links"
	VoiceOverRotorFormControls VoiceOverRotorList = "Form Controls"
	VoiceOverRotorTables       VoiceOverRotorList = "Tables"
	VoiceOverRotorLandmarks    VoiceOverRotorList = "Landmarks"
	// VoiceOverRotorWindowSpots is the window's spots: the web spots the user
	// created and the auto web spots, the items VO-] / VO-[ move between.
	// Apple's rotor page (https://support.apple.com/guide/voiceover/mchlp2719/mac)
	// names "Window Spots" among the rotor's lists, but not where it sits in
	// the web rotor: low confidence.
	VoiceOverRotorWindowSpots  VoiceOverRotorList = "Window Spots"
	VoiceOverRotorWebSpots     VoiceOverRotorList = "Web Spots"
	VoiceOverRotorArticles     VoiceOverRotorList = "Articles"
	VoiceOverRotorVisitedLinks VoiceOverRotorList = "Visited Links"
	VoiceOverRotorImages       VoiceOverRotorList = "Images"
	VoiceOverRotorFrames       VoiceOverRotorList = "Frames"
	VoiceOverRotorButtons      VoiceOverRotorList = "Buttons"
	VoiceOverRotorTextFields   VoiceOverRotorList = "Text Fields"
	VoiceOverRotorCheckboxes   VoiceOverRotorList = "Checkboxes"
	VoiceOverRotorRadioGroups  VoiceOverRotorList = "Radio Groups"
	VoiceOverRotorLists        VoiceOverRotorList = "Lists"
	VoiceOverRotorStaticText   VoiceOverRotorList = "Static Text"
	// VoiceOverRotorLiveRegions is the page's live regions (aria-live polite
	// or assertive, or role alert, status, log, marquee or timer), each by
	// its name or text and its role word. Apple: "Live Regions are one
	// specific type of web announcement that you can access through the
	// rotor in VoiceOver Utility" (vo34654). Whether the rotor shows it by
	// default isn't documented: it is left out of VoiceOverRotorDefault (low
	// confidence).
	VoiceOverRotorLiveRegions VoiceOverRotorList = "Live Regions"
	// VoiceOverRotorNonVisitedLinks is the page's links not visited, beside
	// Visited Links. VoiceOverRotorAutoWebSpots is VoiceOver's auto web spots
	// alone ("automatically generated list of structural and significant
	// items on the page", WebAIM), without the web spots the user created.
	// VoiceOverRotorLines is each drawn line of the page's text, in reading
	// order. The macOS 12 VoiceOver guide lists all three among the Web
	// Rotor's 19 items
	// (https://irma.math.unistra.fr/~coornaer/Mathematics-in-the-dark/voiceover12/safari.html),
	// and WebAIM (https://webaim.org/articles/voiceover/) names Auto Web
	// Spots and Non-Visited Links as rotor categories; Apple's Web Rotor page
	// doesn't print them (medium confidence on the names). They are off by
	// default: Apple's default list (vo28035) and Mozilla bug 1662155 leave
	// them out.
	VoiceOverRotorNonVisitedLinks VoiceOverRotorList = "Non-Visited Links"
	VoiceOverRotorAutoWebSpots    VoiceOverRotorList = "Auto Web Spots"
	VoiceOverRotorLines           VoiceOverRotorList = "Lines"
)

// VoiceOverRotorDefault returns the Web Rotor's lists on by default, in
// order. Apple's "Use the trackpad gestures rotor" (vo28035): on webpages
// the lists "vary based on the items you selected in the Web Rotor tab…
// By default, they include Links, Headings, Form Controls, Tables,
// Landmarks, and Frames" (high confidence that these, Frames among them,
// are on by default). Apple gives no order and its "include" isn't
// exhaustive: Headings stays first, Frames follows Landmarks, and Window
// Spots, Web Spots and Articles stay. Articles is on by default as in
// Mozilla bug 1662155, where Marco Zehe writes that the items with bugs of
// their own (under bug 1613749: headings, links, form elements, tables,
// landmarks, articles) are on by default, and images, the individual form
// controls, lists, static text and visited links are not (medium
// confidence; it has frames off too, which Apple's page overrides). Web
// Spots holds the web spots the user created (the sweet spot first), then
// VoiceOver's auto web spots. Window Spots sits just after Links, before Form
// Controls, as in Apple's webpage summary example ("14 headers 52 links 8
// window spots 1 form control"), where the summary follows the rotor's order
// (low confidence: Apple's rotor page only names it among the rotor's lists,
// "such as Window Spots, Headings, or Audio Graphs").
func VoiceOverRotorDefault() []VoiceOverRotorList {
	return []VoiceOverRotorList{VoiceOverRotorHeadings, VoiceOverRotorLinks, VoiceOverRotorWindowSpots,
		VoiceOverRotorFormControls, VoiceOverRotorTables, VoiceOverRotorLandmarks, VoiceOverRotorFrames,
		VoiceOverRotorWebSpots, VoiceOverRotorArticles}
}

// VoiceOverRotorListsAll returns every VoiceOverRotorList: those on by
// default first, in their default order (VoiceOverRotorDefault), then the
// others.
func VoiceOverRotorListsAll() []VoiceOverRotorList {
	return append(VoiceOverRotorDefault(),
		VoiceOverRotorVisitedLinks, VoiceOverRotorImages, VoiceOverRotorButtons,
		VoiceOverRotorTextFields, VoiceOverRotorCheckboxes, VoiceOverRotorRadioGroups, VoiceOverRotorLists,
		VoiceOverRotorStaticText, VoiceOverRotorLiveRegions,
		VoiceOverRotorNonVisitedLinks, VoiceOverRotorAutoWebSpots, VoiceOverRotorLines)
}

// validateVoiceOverWeb reports p's VoiceOver Web settings that are neither
// empty (the default) nor one of VoiceOver's.
func validateVoiceOverWeb(p Preset) []error {
	var errs []error
	if v := p.VoiceOverNavigateBy; v != "" && !slices.Contains(VoiceOverNavigateBySettings(), v) {
		errs = append(errs, fmt.Errorf("VoiceOverNavigateBy: unknown setting %q", v))
	}
	if v := p.VoiceOverNavigateImages; v != "" && !slices.Contains(VoiceOverNavigateImagesSettings(), v) {
		errs = append(errs, fmt.Errorf("VoiceOverNavigateImages: unknown setting %q", v))
	}
	if v := p.VoiceOverInitialPosition; v != "" && !slices.Contains(VoiceOverInitialPositionSettings(), v) {
		errs = append(errs, fmt.Errorf("VoiceOverInitialPosition: unknown setting %q", v))
	}
	if v := p.VoiceOverGrouping; v != "" && !slices.Contains(VoiceOverGroupingSettings(), v) {
		errs = append(errs, fmt.Errorf("VoiceOverGrouping: unknown setting %q", v))
	}
	if v := p.VoiceOverMousePointer; v != "" && !slices.Contains(VoiceOverMousePointerSettings(), v) {
		errs = append(errs, fmt.Errorf("VoiceOverMousePointer: unknown setting %q", v))
	}
	if v := p.VoiceOverFastSearchKey; v != "" && !slices.Contains(VoiceOverFastSearchKeySettings(), v) {
		errs = append(errs, fmt.Errorf("VoiceOverFastSearchKey: unknown setting %q", v))
	}
	if v := p.VoiceOverPageLoading; v != "" && !slices.Contains(VoiceOverPageLoadingSettings(), v) {
		errs = append(errs, fmt.Errorf("VoiceOverPageLoading: unknown setting %q", v))
	}
	if p.VoiceOverWebRotor != nil {
		if len(p.VoiceOverWebRotor) == 0 {
			errs = append(errs, fmt.Errorf("VoiceOverWebRotor must include at least one list (nil is VoiceOver's default)"))
		}
		for i, l := range p.VoiceOverWebRotor {
			switch {
			case !slices.Contains(VoiceOverRotorListsAll(), l):
				errs = append(errs, fmt.Errorf("VoiceOverWebRotor: unknown list %q", l))
			case slices.Contains(p.VoiceOverWebRotor[:i], l):
				errs = append(errs, fmt.Errorf("VoiceOverWebRotor: list %q given twice", l))
			}
		}
	}
	return errs
}
