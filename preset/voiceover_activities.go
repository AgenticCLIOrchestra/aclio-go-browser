package preset

import (
	"fmt"
	"net/url"
	"slices"
	"strings"
)

// VoiceOver's activities, from Apple's Activities category of VoiceOver
// Utility (https://support.apple.com/guide/voiceover/activities-category-cpvouactivities/mac):
// an activity is a named set of settings ("Select the checkbox for the
// settings (such as Verbosity or Voices) you want to include in the
// activity"), tied to apps and websites ("Apps and Websites: Choose apps and
// websites to associate with an activity"), and used automatically while
// one of them is open. Apple's 10.9 appendix
// (https://help.apple.com/voiceover/info/guide/10.9/English.lproj/_1199.html)
// lists Verbosity, Voices, Navigation and Hot Spots among the settings it
// carries. Verbosity is carried as its Speech tab (with the per-control
// "Additional options"), Text, Announcements and Hints: Apple doesn't list
// the category setting by setting, so that is medium confidence. Hot Spots
// are carried as the activity's own set of hot spots (HotSpots; low
// confidence, as Apple prints nothing more). Its
// interaction commands (cpvokys07): "Open the Activity Chooser: VO-X",
// "Switch to the previous activity: VO-X-X". The session simulates them
// (session/voactivity.go); NVDA's configuration profiles
// (NVDASettings.Profiles) are separate.

// VoiceOverActivityDefault is the name the Activity Chooser gives VoiceOver's
// own settings, the session's (low confidence: Apple prints no words for
// the chooser); no activity may take it.
const VoiceOverActivityDefault = "Default"

// VoiceOverActivity is one of VoiceOver Utility's Activities: a Name, the
// Websites it is used on, and the settings it includes. A setting left at
// its zero value ("" or nil) isn't included: the session's own applies.
// Each included one is the plain Preset field it names (Punctuation is
// VoiceOverPunctuation, Hints is !VoiceOverHintsOff, and so on), and is
// validated the same way.
type VoiceOverActivity struct {
	// Name is the activity's name, as the Activity Chooser lists it and
	// VoiceOver says it on switching to it.
	Name string
	// Websites are the sites the activity is used on: an origin
	// ("https://example.com", "http://127.0.0.1:8080") matches every page
	// of it; a URL with a path or query ("https://example.com/docs/")
	// matches the pages whose URL starts with it. The first activity whose
	// website matches the active tab's top document is used. None means the
	// activity is only chosen by hand (VO+X).
	Websites []string

	// Verbosity > Text (VoiceOverPunctuation … VoiceOverNumbers).
	// Punctuation may name one of the preset's VoiceOverPunctuationGroups.
	Punctuation         VoiceOverPunctuation
	TypingEcho          VoiceOverTypingEcho
	Capitals            VoiceOverCapitals
	Deleting            VoiceOverDeleting
	Links               VoiceOverLinks
	TextAttributes      VoiceOverTextAttributes
	RepeatedPunctuation VoiceOverRepeatedPunctuation
	RepeatedSpaces      VoiceOverRepeatedSpaces
	Indentation         VoiceOverIndentation
	MovingCursor        VoiceOverMovingCursor
	Misspelled          VoiceOverMisspelled
	Numbers             VoiceOverNumbers
	// Verbosity > Speech (VoiceOverSpeechVerbosity).
	SpeechVerbosity VoiceOverSpeechVerbosity
	// Verbosity > Speech > "Additional options" (VoiceOverControlVerbosity):
	// with any entry, it is the whole per-control list while the activity is
	// in force, a control it leaves out at Default, as an activity's own
	// Speech tab would have it (medium confidence: Apple says the Verbosity
	// category can be included, not which of its settings it carries).
	ControlVerbosity map[string]VoiceOverControlSetting
	// Verbosity > Announcements (medium confidence, as ControlVerbosity):
	// ModifierKeys is VoiceOverModifierKeys, CapsLock !VoiceOverCapsLockOff,
	// TableRowHeader !VoiceOverTableRowHeaderOff, DialogText
	// !VoiceOverDialogTextOff, StatusChanges VoiceOverStatusChanges,
	// ProgressChanges VoiceOverProgressChanges, RowChanges
	// VoiceOverRowChanges, SizeUnits ("Speak size and position in")
	// VoiceOverSizeUnits and SpeakUnderMouse !VoiceOverSpeakUnderMouseOff.
	ModifierKeys    *bool
	CapsLock        *bool
	TableRowHeader  *bool
	DialogText      *bool
	StatusChanges   VoiceOverStatusChanges
	ProgressChanges VoiceOverProgressChanges
	RowChanges      VoiceOverRowChanges
	SizeUnits       VoiceOverSizeUnits
	SpeakUnderMouse *bool
	// Verbosity > Hints: Hints is !VoiceOverHintsOff, HelpTags
	// VoiceOverHelpTags, CustomActions VoiceOverCustomActions, MoreContent
	// VoiceOverMoreContent, PhoneticCharacters VoiceOverPhoneticCharacters.
	Hints              *bool
	HelpTags           VoiceOverHelpTags
	CustomActions      VoiceOverCustomActions
	MoreContent        VoiceOverMoreContent
	PhoneticCharacters *bool
	// Speech > Voices: DetectLanguages is !VoiceOverDetectLanguagesOff.
	DetectLanguages *bool
	// Web > Navigation (VoiceOverNavigateBy, VoiceOverNavigateImages,
	// !VoiceOverWebAnnouncementsOff, !VoiceOverRowColumnNumbersOff,
	// VoiceOverGroupTableItems, VoiceOverAlwaysAllowKeyboardNav).
	NavigateBy             VoiceOverNavigateBy
	NavigateImages         VoiceOverNavigateImages
	WebAnnouncements       *bool
	RowColumnNumbers       *bool
	GroupTableItems        *bool
	AlwaysAllowKeyboardNav *bool
	// HotSpots, when true, gives the activity its own hot spots: while it
	// is in force, VO+Shift+number sets them, VO+number jumps to them, the
	// Hot Spot Chooser lists them and so on, per tab and URL as the
	// session's are, and the session's own are back once it isn't. Hot
	// spots set under it are kept for the session. Apple's 10.9 appendix
	// lists "Verbosity, Voices, and Hot Spots" among an activity's settings
	// and prints nothing more: low confidence. Nil or false isn't included:
	// the session's hot spots are used.
	HotSpots *bool
}

// Included names the settings a includes, as VoiceOverActivity's fields
// name them, in their order.
func (a VoiceOverActivity) Included() []string {
	var out []string
	add := func(name string, in bool) {
		if in {
			out = append(out, name)
		}
	}
	add("Punctuation", a.Punctuation != "")
	add("TypingEcho", a.TypingEcho != "")
	add("Capitals", a.Capitals != "")
	add("Deleting", a.Deleting != "")
	add("Links", a.Links != "")
	add("TextAttributes", a.TextAttributes != "")
	add("RepeatedPunctuation", a.RepeatedPunctuation != "")
	add("RepeatedSpaces", a.RepeatedSpaces != "")
	add("Indentation", a.Indentation != "")
	add("MovingCursor", a.MovingCursor != "")
	add("Misspelled", a.Misspelled != "")
	add("Numbers", a.Numbers != "")
	add("SpeechVerbosity", a.SpeechVerbosity != "")
	add("ControlVerbosity", len(a.ControlVerbosity) > 0)
	add("ModifierKeys", a.ModifierKeys != nil)
	add("CapsLock", a.CapsLock != nil)
	add("TableRowHeader", a.TableRowHeader != nil)
	add("DialogText", a.DialogText != nil)
	add("StatusChanges", a.StatusChanges != "")
	add("ProgressChanges", a.ProgressChanges != "")
	add("RowChanges", a.RowChanges != "")
	add("SizeUnits", a.SizeUnits != "")
	add("SpeakUnderMouse", a.SpeakUnderMouse != nil)
	add("Hints", a.Hints != nil)
	add("HelpTags", a.HelpTags != "")
	add("CustomActions", a.CustomActions != "")
	add("MoreContent", a.MoreContent != "")
	add("PhoneticCharacters", a.PhoneticCharacters != nil)
	add("DetectLanguages", a.DetectLanguages != nil)
	add("NavigateBy", a.NavigateBy != "")
	add("NavigateImages", a.NavigateImages != "")
	add("WebAnnouncements", a.WebAnnouncements != nil)
	add("RowColumnNumbers", a.RowColumnNumbers != nil)
	add("GroupTableItems", a.GroupTableItems != nil)
	add("AlwaysAllowKeyboardNav", a.AlwaysAllowKeyboardNav != nil)
	add("HotSpots", a.HotSpots != nil && *a.HotSpots)
	return out
}

// VoiceOverActivityWebsiteMatches reports whether website (one of a
// VoiceOverActivity's Websites) matches page, a page's URL: an origin
// matches every page of it, a URL with a path or query the pages whose URL
// (without its fragment) starts with it.
func VoiceOverActivityWebsiteMatches(website, page string) bool {
	w, err := url.Parse(website)
	if err != nil || w.Scheme == "" {
		return false
	}
	p, err := url.Parse(page)
	if err != nil {
		return false
	}
	if voActivityIsOrigin(w) {
		return w.Host != "" && strings.EqualFold(w.Scheme, p.Scheme) && strings.EqualFold(w.Host, p.Host)
	}
	page, _, _ = strings.Cut(page, "#")
	website, _, _ = strings.Cut(website, "#")
	return strings.HasPrefix(page, website)
}

// voActivityIsOrigin reports whether u is an origin alone: no path but
// "/", no query.
func voActivityIsOrigin(u *url.URL) bool {
	return (u.Path == "" || u.Path == "/") && u.RawQuery == "" && !u.ForceQuery
}

// VoiceOverActivityFor is the index in acts of the activity used on page (a
// page's URL): the first with a website matching it; -1 for none, where
// VoiceOver's own settings apply.
func VoiceOverActivityFor(acts []VoiceOverActivity, page string) int {
	for i, a := range acts {
		if slices.ContainsFunc(a.Websites, func(w string) bool { return VoiceOverActivityWebsiteMatches(w, page) }) {
			return i
		}
	}
	return -1
}

// validateVoiceOverActivities is what is wrong with p's VoiceOverActivities:
// an empty, padded, duplicate or reserved name, a website that isn't an
// absolute http(s) or file URL or is given twice, an activity including no
// setting (HotSpots false is none), and an unknown setting (checked as the
// plain fields are).
func validateVoiceOverActivities(p Preset) []error {
	var errs []error
	names := map[string]int{}
	sites := map[string]int{}
	for i, a := range p.VoiceOverActivities {
		at := fmt.Sprintf("VoiceOverActivities[%d]", i)
		name := strings.TrimSpace(a.Name)
		switch {
		case name == "":
			errs = append(errs, fmt.Errorf("%s: empty name", at))
		case name != a.Name:
			errs = append(errs, fmt.Errorf("%s: name %q has leading or trailing white space", at, a.Name))
		case strings.EqualFold(name, VoiceOverActivityDefault):
			errs = append(errs, fmt.Errorf("%s: name %q is the Activity Chooser's name for VoiceOver's own settings", at, a.Name))
		default:
			if j, ok := names[strings.ToLower(name)]; ok {
				errs = append(errs, fmt.Errorf("%s: name %q is VoiceOverActivities[%d]'s already", at, a.Name, j))
			} else {
				names[strings.ToLower(name)] = i
			}
		}
		for j, w := range a.Websites {
			wf := fmt.Sprintf("%s.Websites[%d]", at, j)
			u, err := url.Parse(w)
			switch {
			case err != nil || strings.TrimSpace(w) != w || w == "":
				errs = append(errs, fmt.Errorf("%s: %q is not a URL", wf, w))
				continue
			case u.Scheme != "http" && u.Scheme != "https" && u.Scheme != "file":
				errs = append(errs, fmt.Errorf("%s: %q is not an http, https or file URL (an origin, \"https://example.com\", or a URL prefix)", wf, w))
				continue
			case u.Scheme != "file" && u.Host == "":
				errs = append(errs, fmt.Errorf("%s: %q has no host", wf, w))
				continue
			}
			key := strings.ToLower(w)
			if voActivityIsOrigin(u) {
				key = strings.ToLower(u.Scheme + "://" + u.Host)
			}
			if k, ok := sites[key]; ok {
				errs = append(errs, fmt.Errorf("%s: %q is an activity's website already (VoiceOverActivities[%d])", wf, w, k))
				continue
			}
			sites[key] = i
		}
		if len(a.Included()) == 0 {
			msg := "includes no setting: it would be VoiceOver's own settings"
			if a.HotSpots != nil {
				msg += " (HotSpots false keeps the session's hot spots)"
			}
			errs = append(errs, fmt.Errorf("%s: %s", at, msg))
		}
		check := func(field, v string, ok bool) {
			if v != "" && !ok {
				errs = append(errs, fmt.Errorf("%s.%s: unknown setting %q", at, field, v))
			}
		}
		_, group := VoiceOverPunctuationGroupOf(p.VoiceOverPunctuationGroups, a.Punctuation)
		check("Punctuation", string(a.Punctuation), group || slices.Contains(VoiceOverPunctuations(), a.Punctuation))
		check("TypingEcho", string(a.TypingEcho), slices.Contains(VoiceOverTypingEchoes(), a.TypingEcho))
		check("Capitals", string(a.Capitals), slices.Contains(VoiceOverCapitalsSettings(), a.Capitals))
		check("Deleting", string(a.Deleting), slices.Contains(VoiceOverDeletingSettings(), a.Deleting))
		check("Links", string(a.Links), slices.Contains(VoiceOverLinksSettings(), a.Links))
		check("TextAttributes", string(a.TextAttributes), slices.Contains(VoiceOverTextAttributesSettings(), a.TextAttributes))
		check("RepeatedPunctuation", string(a.RepeatedPunctuation), slices.Contains(VoiceOverRepeatedPunctuationSettings(), a.RepeatedPunctuation))
		check("RepeatedSpaces", string(a.RepeatedSpaces), slices.Contains(VoiceOverRepeatedSpacesSettings(), a.RepeatedSpaces))
		check("Indentation", string(a.Indentation), slices.Contains(VoiceOverIndentationSettings(), a.Indentation))
		check("MovingCursor", string(a.MovingCursor), slices.Contains(VoiceOverMovingCursorSettings(), a.MovingCursor))
		check("Misspelled", string(a.Misspelled), slices.Contains(VoiceOverMisspelledSettings(), a.Misspelled))
		check("Numbers", string(a.Numbers), slices.Contains(VoiceOverNumbersSettings(), a.Numbers))
		check("SpeechVerbosity", string(a.SpeechVerbosity), slices.Contains(VoiceOverSpeechVerbositySettings(), a.SpeechVerbosity))
		errs = append(errs, validateVoiceOverControlMap(at+".ControlVerbosity", a.ControlVerbosity)...)
		check("StatusChanges", string(a.StatusChanges), slices.Contains(VoiceOverStatusChangesSettings(), a.StatusChanges))
		check("ProgressChanges", string(a.ProgressChanges), slices.Contains(VoiceOverProgressChangesSettings(), a.ProgressChanges))
		check("RowChanges", string(a.RowChanges), slices.Contains(VoiceOverRowChangesSettings(), a.RowChanges))
		check("SizeUnits", string(a.SizeUnits), slices.Contains(VoiceOverSizeUnitsSettings(), a.SizeUnits))
		check("HelpTags", string(a.HelpTags), slices.Contains(VoiceOverHelpTagsSettings(), a.HelpTags))
		check("CustomActions", string(a.CustomActions), slices.Contains(VoiceOverCustomActionsSettings(), a.CustomActions))
		check("MoreContent", string(a.MoreContent), slices.Contains(VoiceOverMoreContentSettings(), a.MoreContent))
		check("NavigateBy", string(a.NavigateBy), slices.Contains(VoiceOverNavigateBySettings(), a.NavigateBy))
		check("NavigateImages", string(a.NavigateImages), slices.Contains(VoiceOverNavigateImagesSettings(), a.NavigateImages))
	}
	return errs
}
