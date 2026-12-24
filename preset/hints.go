package preset

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// VoiceOver's hints (VoiceOver Utility > Verbosity > Hints): after a
// short pause on an item, VoiceOver says where it is ("You are currently
// on a link.", "You are currently on a link, inside of a list.",
// voiceOverLocation), then speaks the instructions for using it ("Speak
// instructions for using the item in the VoiceOver cursor", on by default)
// and its help tag ("When an item has a help tag": Speak Help). VO-Shift-N
// reads the hint again, VO-Shift-H the help tag.
//
// Chromium (ax_platform_node_cocoa.mm's AXHelp) gives VoiceOver an element's
// description as the help tag unless it is from aria-describedby or
// aria-description: those go out as custom content ("description",
// AXCustomContentImportanceHigh), which VoiceOver speaks with the element
// (Announce). A <fieldset>'s is the help tag whatever its source.

// voiceOverInstructions are the instructions VoiceOver speaks in a hint, by
// the kind of item (instructionKind). Apple doesn't publish them: these are
// the ones commonly heard (low to medium confidence), kept here alone so
// they can be corrected. The group's "To enter this <role>, …" is the
// sentence AppleVis recorded (macOS Sequoia 15.3,
// https://www.applevis.com/guides/guide-verbosity-options-macos-voiceover:
// "You are currently on a table. To enter this table, press Control,
// Option, Shift, Down Arrow.") and egghead's "To enter the web area, …"
// (voiceOverLocation's comment): medium-low confidence, as both are of a
// native table or Safari's web area, not Chrome. Apple documents only the
// keys: VO-Space selects or clicks a control, VO-Shift-Down Arrow starts
// interacting with a group. A group's "<role>" is its role as VoiceOver
// speaks it ("list", "table"). The stepper's and splitter's follow the
// slider's pattern (low confidence): Apple's "Use sliders, steppers and
// splitters" (https://support.apple.com/guide/voiceover/mchlp2700/mac) has
// all three start interacting with VO-Shift-Down Arrow.
//
// Recorded with VoiceOver itself:
//   - "toggle button" (aria-pressed, Chromium's ToggleButton, an AXCheckBox
//     to VoiceOver with the role description "toggle button"): "You are
//     currently on a toggle button. To select or deselect this checkbox,
//     press Control-Option-Space." VoiceOver 12.4 with Chrome 111 in
//     https://github.com/w3c/aria-at/issues/925 and the ARIA-AT
//     VoiceOver+Chrome Toggle Button report
//     (https://aria-at.w3.org/report/2424/targets/162); Safari's the same in
//     http://adrianroselli.com/2021/10/switch-role-support.html. High
//     confidence for Chrome.
//   - "switch" (Chromium gives VoiceOver an AXCheckBox with the subrole
//     AXSwitch): the checkbox's sentence, the only one recorded (Roselli,
//     above, and https://github.com/ionic-team/ionic-framework/wiki/Accessibility).
//     No source has "this switch". Medium-low confidence for Chrome.
//   - "menu item" (a menuitem, menuitemcheckbox or menuitemradio, all
//     spoken "menu item"): "You are currently on a menu item. To choose
//     this menu item, press Control-Option-Space." ARIA-AT VoiceOver+Chrome
//     Navigation Menu Button (https://aria-at.w3.org/report/1205/targets/187);
//     Safari's the same in
//     https://op.europa.eu/en/web/accessibility/transcript-screen-readers-macos.
//     Medium-high confidence. A "submenu" (voSubmenuWord) keeps them, being
//     an AXMenuItem still: no source, low confidence.
//   - "radio button": "To select this option, press Control-Option-Space."
//     (https://github.com/w3c/aria/issues/1404 and
//     https://aria-at.w3.org/report/2346/targets/183, Safari: VoiceOver's
//     own wording for AXRadioButton). Medium confidence for Chrome.
//
// A disabled item has voiceOverDimmed in their place.
var voiceOverInstructions = map[string]string{
	"link":                "To click this link, press Control-Option-Space.",
	"button":              "To click this button, press Control-Option-Space.",
	"toggle button":       "To select or deselect this checkbox, press Control-Option-Space.",
	"checkbox":            "To select or deselect this checkbox, press Control-Option-Space.",
	"switch":              "To select or deselect this checkbox, press Control-Option-Space.",
	"radio button":        "To select this option, press Control-Option-Space.",
	"menu item":           "To choose this menu item, press Control-Option-Space.",
	"text field":          "To enter text in this field, type.",
	"button with a popup": "To display a list of options, press Control-Option-Space.",
	"slider":              "To begin interacting with this slider, press Control-Option-Shift-Down Arrow.",
	"stepper":             "To begin interacting with this stepper, press Control-Option-Shift-Down Arrow.",
	"splitter":            "To begin interacting with this splitter, press Control-Option-Shift-Down Arrow.",
	"tab":                 "To select this tab, press Control-Option-Space.",
	"disclosure triangle": "To expand or collapse this disclosure triangle, press Control-Option-Space.",
	"group":               "To enter this <role>, press Control-Option-Shift-Down Arrow.",
}

// voiceOverDimmed is what a hint has in place of the instructions of a
// disabled item (AXState.Disabled). VoiceOver 12.4 with Chrome 111
// (https://github.com/w3c/aria-at/issues/925): "You are currently on a
// button. This item is dimmed.", with no instructions. Recorded for a
// button (high confidence there); taken to hold for every item that would
// have instructions, a group excepted (it can still be entered, and none is
// recorded): low confidence beyond buttons.
const voiceOverDimmed = "This item is dimmed."

// VoiceOverGroupRoles are the roles VoiceOver reads as a group: an item of
// its own that VO-Right then goes into (on a web page VoiceOver interacts
// with it automatically), VO-Shift-Right steps over and VO-Shift-Down
// interacts with. An ARIA role, or Chromium's internal one (a <dl>'s
// DescriptionList, an <iframe>'s Iframe, a <math>'s MathMLMath, whose
// parts VO-Shift-Down alone enters). A row of a table or grid that takes
// no focus is passed through, not stopped on (the session's voPassedRow).
// The nearest one an item is in is the container its hint names
// (voiceOverContainer); an item inside a frame is in the frame's own web
// area first.
var VoiceOverGroupRoles = map[string]bool{
	"list": true, "table": true, "grid": true, "treegrid": true, "tree": true, "listbox": true,
	"row": true, "group": true, "radiogroup": true, "toolbar": true, "menu": true, "menubar": true,
	"tablist": true, "tabpanel": true, "navigation": true, "main": true, "banner": true,
	"contentinfo": true, "complementary": true, "region": true, "form": true, "search": true,
	"article": true, "figure": true, "dialog": true, "alertdialog": true, "feed": true,
	"application": true, "document": true, "DescriptionList": true, "Iframe": true,
	"MathMLMath": true,
	// WAI-ARIA Graphics: Chromium gives VoiceOver a graphics-document and a
	// graphics-object as an AXGroup (nativeRoleFromAXRole:,
	// ax_platform_node_cocoa.mm), said with its role word named or not
	// (roleWords). A graphics-symbol is an AXImage, not a group.
	"graphics-document": true, "graphics-object": true,
	// A <header> / <footer> scoped to an <article>, <aside>, <main>, <nav> or
	// <section> (role sectionheader / sectionfooter):
	// Chromium's kSectionHeader / kSectionFooter, an AXGroup with the
	// AXSectionHeader / AXSectionFooter subrole (nativeRoleFromAXRole:,
	// BuildSubroleMap, ax_platform_node_cocoa.mm), said "section header" /
	// "section footer" (roleWords). Medium-low confidence that VoiceOver
	// reads them as its other groups: no recording was found.
	"sectionheader": true, "sectionfooter": true,
}

// A <blockquote> isn't among VoiceOverGroupRoles: TetraLogical heard
// VoiceOver with Chrome read its content as normal text (voHeardWords). A
// named <video> and a titled <abbr> are groups by their name
// (heardGroup), not by their role alone.

// VoiceOverUnnamedFigure reports whether an element of role with accessible
// name name, and hasFigcaption (a <figcaption> among its own children), is
// a figure VoiceOver doesn't read as one. TetraLogical (Chrome 139, macOS
// 15.5, https://tetralogical.github.io/screen-reader-HTML-support/VO-mac.html):
// "'Figure' is not announced if the element does not have an accessible
// name or contain a <figcaption> element", its content being read instead.
// The figcaption only makes the figure count: Chromium names no figure from
// it on macOS either (its figcaption-expected-mac.txt has a bare AXGroup),
// so VoiceOver says "figure" without a name, not the caption as one (medium
// confidence). Such a figure is no group for the VoiceOver cursor, no
// container a hint names, and says nothing as focus enters it; a named one
// or one with a figcaption keeps its "figure".
func VoiceOverUnnamedFigure(role, name string, hasFigcaption bool) bool {
	return role == "figure" && !hasFigcaption && strings.TrimSpace(name) == ""
}

// VoiceOver's hint starts with where its cursor is: "You are currently on
// <a> <role><position><inside>." The Gymnasium's transcript
// (https://thegymnasium.com/take5/introduction-to-screen-readers-using-voiceover)
// has "You are currently on a content information, inside of web content."
// for a footer reached from the rotor, and egghead's
// (https://egghead.io/lessons/screen-reader-navigate-a-webpage-with-voiceover-in-safari)
// "You are currently on web content. To enter the web area, press
// Control-Option-Shift-Down Arrow.": the sentence comes before the
// instructions, as an item of its own. Medium confidence. Both are Safari,
// whose web area is "web content", and Chrome's is too (VoiceOverWebArea).
//
// <a> is the article, "an" before a role word starting with a vowel sound
// (voiceOverArticle): Kevin Yank's Safari recording
// (https://kevinyank.com/posts/test-screen-reader-accessibility-with-voiceover-on-mac/)
// has "You are currently on an image, inside of web content." Medium-high
// confidence. <position> is a radio button's place in its group, ", 1 of
// 3" (posInSet of setSize): "You are currently on a radio button, 1 of 3."
// (https://github.com/w3c/aria/issues/1404,
// https://aria-at.w3.org/report/2346/targets/183; Safari, medium confidence
// for Chrome). No recording has it for another role: the menu item's
// (voiceOverInstructions) has none, so it is a radio button's alone.
// <inside> is voiceOverInside, nothing for an item directly in the page.
// The transcript's other form, "You are currently in a group." with no
// container, is a landmark's (voiceOverInLandmark).
const voiceOverLocation = "You are currently on <a> <role><position><inside>."

// VoiceOverWebArea is VoiceOver's English word for Chrome's root web area
// (AXWebArea) in every utterance: a page load, a tab entered, focus coming
// back from Chrome's UI or falling back to the page, VO-Fn-F3, the hints'
// location sentence and "out of web content". Real VoiceOver with Chrome
// said "Case 47 — Screen reader comparison lab web content" for it on macOS
// 26.7.3 and 27.2.1 (focus falling back to the page), not Chrome's
// AXRoleDescription "HTML content" (IDS_AX_ROLE_WEB_AREA in
// ui/strings/ax_strings.grd, which accessibilityRoleDescription in
// ax_platform_node_cocoa.mm returns for NSAccessibilityWebAreaRole): the
// object and its role description are the same whatever the utterance, so
// VoiceOver says its own word for AXWebArea, not Chromium's. AppleVis on
// macOS Sierra
// (https://www.applevis.com/blog/macos-1012-sierra-what-s-new-changed-blind-low-vision-users):
// items are no longer called "HTML content", "you will no longer hear 'stop
// interacting with HTML content'. Now, it's just 'out of web content'"; the
// Safari transcripts above have "inside of web content" and "You are
// currently on web content." too. Medium-high confidence: only the focus
// move was recorded with Chrome. A German VoiceOver's word is
// VoiceOverWebAreaIn's.
const VoiceOverWebArea = "web content"

// VoiceOverWebAreaFocus is VoiceOverWebArea, kept as an alias: the web area
// as focus falls back to it (the focused element removed, hidden or
// blurred), the one utterance recorded with Chrome.
//
// Deprecated: use VoiceOverWebAreaIn (or VoiceOverWebArea for English); this
// constant is English only.
const VoiceOverWebAreaFocus = VoiceOverWebArea

// voiceOverInside is the location sentence's container clause: ", inside of
// <container>", the container (voiceOverContainer) a group role with its
// article ("inside of a group", "inside of a table", as recorded in
// https://github.com/vocaro/EPUBLib/pull/412 and
// https://github.com/vocaro/EPUBLib/pull/508; no Chrome recording has a
// group container, for or against it: medium-low confidence). An item whose
// container is the web area (VoiceOverWebArea), directly in the page, has
// no such clause: the recordings of VoiceOver with Chrome 111 on macOS 12–13
// (https://github.com/w3c/aria-at/issues/925, ARIA-AT's toggle button and
// menu item reports, voiceOverInstructions) say "You are currently on a
// toggle button." and "You are currently on a button. This item is
// dimmed." Medium-high confidence. Only Safari's transcripts (The
// Gymnasium's and Kevin Yank's, above) have ", inside of web content".
// Chrome's window (VoiceOverWindowHint) keeps the clause for its own items
// and for the web area itself, their container being the window or a group.
const voiceOverInside = ", inside of <container>"

// voiceOverInLandmark is the whole hint of a landmark VoiceOver reads
// through (Grouping behavior Standard; the session marks it,
// FocusedElement.VoiceOverLandmark) with its cursor on it: it is already
// in it, the next VO-Right reading its first item, so there is no
// container, no instruction to enter it and no way out of the web area.
// VoiceOver (macOS 27.2.1) with Chrome, default settings, on a <nav
// aria-label="Primary">: "You are currently in a navigation." High
// confidence for a navigation; taken to hold for every landmark.
const voiceOverInLandmark = "You are currently in <a> <role>."

// No hint ends with "To exit this web area, press Control-Option-Shift-Up
// Arrow.": only Kevin Yank's Safari recording (above) has it, after "You are
// currently on an image, inside of web content." VoiceOver with Chrome
// leaves it out: the recordings in voiceOverInside's comment end with the
// instructions or "This item is dimmed.", and a landmark's
// (voiceOverInLandmark, macOS 27.2.1) with its location. Medium-high
// confidence for an item directly in the page.

// voiceOverArticle is the indefinite article VoiceOver says before word:
// "an" before a vowel sound ("an image", "an outline", "an edit text"),
// else "a" ("a button", "a heading level 2", "a Q&A"). A word whose first
// vowel letter is said with a consonant ("unit", "url", "user", "one",
// "euro") takes "a". Taken to be spoken English's rule (Kevin Yank's "an
// image"; voiceOverLocation): medium confidence beyond that word.
func voiceOverArticle(word string) string {
	w := strings.ToLower(word)
	for _, p := range []string{"uni", "url", "use", "usu", "uti", "eu", "one", "once"} {
		if strings.HasPrefix(w, p) {
			return "a"
		}
	}
	if w != "" && strings.ContainsRune("aeiou", rune(w[0])) {
		return "an"
	}
	return "a"
}

// voiceOverContainer is the role, as VoiceOver speaks it, of the container
// an item with ancestors ctx (outermost first) is in, for its hint: the
// nearest ancestor VoiceOver reads as a group (VoiceOverGroupRoles) that has
// a role word (a row has none, so its table is named; an unnamed figure,
// VoiceOverUnnamedFigure, and a labelled <optgroup>,
// VoiceOverLabelledOptGroup, are skipped; a named <video> or a titled
// <abbr> is a "group", heardGroup), else the web area
// (VoiceOverWebArea), which a frame's document is too. Which ancestor
// VoiceOver names is a guess (low confidence), kept here alone so it can be
// corrected. The word is bare: locationOf gives a group's its article.
func voiceOverContainer(ctx []ContextItem) string {
	for i := len(ctx) - 1; i >= 0; i-- {
		c := ctx[i]
		if c.Role == "frameDocument" || c.Role == "RootWebArea" || c.ChromeRole == "RootWebArea" {
			break
		}
		if !VoiceOverGroupRoles[c.Role] && !VoiceOverGroupRoles[c.ChromeRole] && !heardGroup(c.Role, c.ChromeRole, VoiceOverHeardName(c.ChromeRole, c.Name, c.NameFrom, c.State.DescriptionFrom)) {
			continue
		}
		if VoiceOverUnnamedFigure(c.Role, c.Name, c.HasFigcaption) {
			continue
		}
		if i > 0 && VoiceOverLabelledOptGroup(c.Role, ctx[i-1].Role, c.NameFrom, c.Name) {
			continue
		}
		if w := roleWord(element{role: c.Role, chromeRole: c.ChromeRole, name: c.Name, state: c.State}, wordings[DefaultLanguage]); w != "" {
			return w
		}
	}
	return VoiceOverWebArea
}

// locationOf is the sentence a hint starts with for e, in ctx
// (voiceOverLocation): its role as VoiceOver speaks it (roleWord: "link",
// "content information", "heading level 2"; a group with none "group", as
// in its instructions), and its container. "" when VoiceOver speaks no role
// for e (static text, a run of marked text such as a deletion or a mark, a
// list item, a cell, an option): what it says for them isn't recorded.
// The role and a group container take their article (voiceOverArticle), a
// radio button its position. An item directly in the web area has no
// container clause (voiceOverInside): "You are currently on a link."
func locationOf(e element, ctx []ContextItem) string {
	if voRunRoles[e.role] {
		return ""
	}
	role := roleWord(e, wordings[DefaultLanguage])
	if role == "" && instructionKind(e) == "group" {
		role = "group"
	}
	if role == "" {
		return ""
	}
	position := ""
	if e.role == "radio" && e.posInSet > 0 && e.setSize > 0 {
		position = ", " + strconv.Itoa(e.posInSet) + " of " + strconv.Itoa(e.setSize)
	}
	inside := ""
	if container := voiceOverContainer(ctx); container != VoiceOverWebArea {
		inside = strings.Replace(voiceOverInside, "<container>", voiceOverArticle(container)+" "+container, 1)
	}
	return strings.NewReplacer("<a>", voiceOverArticle(role), "<role>", role, "<position>", position, "<inside>", inside).Replace(voiceOverLocation)
}

// instructionKind is the kind of item e is for voiceOverInstructions: a
// group the VoiceOver cursor is on without interacting with it (the session
// marks it, FocusedElement.VoiceOverGroup); a <summary> (Chromium's
// DisclosureTriangle, AXDisclosureTriangle to VoiceOver) a disclosure
// triangle, whose instructions keep that word though VoiceOver with Chrome
// speaks its role as "summary" (roleWord, voSummaryWord); a toggle button
// (aria-pressed) a toggle button, as roleWord has it ahead of a popup; a
// menu item, a menu item checkbox or radio and a submenu a menu item; a button
// that opens a popup, a native <select> (VoiceOver's "menu pop-up, button",
// popupWord) and a select-only ARIA combo box a button with a popup; an
// editable combo box a text field; a file input ("file upload button") a
// button; a search or password field ("search text field", "secure edit text") a
// text field; a spin button (AXIncrementor, VoiceOver's "stepper") a
// stepper, a native <input type=number> too: Blink gives it the same role
// and Chromium (ax_platform_node_cocoa.mm) maps kSpinButton to
// NSAccessibilityIncrementorRole, native or ARIA, so it has a stepper's
// instructions, not a text field's; a separator with a value
// (isSplitterControl: the splitter VO-Shift-Down Arrow interacts with,
// AXSplitter) a splitter; a switch (AXCheckBox, subrole AXSwitch) a switch;
// "" for an item with no instructions.
func instructionKind(e element) string {
	if e.group {
		return "group"
	}
	switch e.role {
	case "link", "checkbox", "switch", "slider", "tab":
		return e.role
	case "radio":
		return "radio button"
	case "menuitem", "menuitemcheckbox", "menuitemradio":
		return "menu item"
	case "spinbutton":
		return "stepper"
	case "separator":
		if isSplitterControl(e) {
			return "splitter"
		}
	case "button":
		switch {
		case isDisclosureTriangle(e):
			return "disclosure triangle"
		case e.state.Pressed != nil:
			return "toggle button"
		case e.state.HasPopup != nil && !isFileInput(e):
			return "button with a popup"
		}
		return "button"
	case "combobox":
		switch {
		case isSelect(e):
			return "button with a popup"
		case e.state.Editable:
			// An editable combo box (kTextFieldWithComboBox) is typed into as
			// a text field is, even when aria-readonly is set (CDP reports it
			// on a combo box), unlike a read-only textbox, which has no hint.
			// Low confidence.
			return "text field"
		default:
			// A select-only ARIA combo box (kComboBoxMenuButton) opens its
			// list as a <select> does. Low confidence, as above.
			return "button with a popup"
		}
	case "textbox", "searchbox":
		if !e.state.ReadOnly {
			return "text field"
		}
	}
	return ""
}

// instructionsOf is e's instructions (voiceOverInstructions), a group's
// with its role as VoiceOver speaks it ("group" when it speaks none);
// voiceOverDimmed in their place for a disabled item other than a group;
// "" for none.
func instructionsOf(e element) string {
	kind := instructionKind(e)
	s := voiceOverInstructions[kind]
	if s != "" && kind != "group" && e.state.Disabled {
		return voiceOverDimmed
	}
	if kind == "group" {
		role := roleWord(e, wordings[DefaultLanguage])
		if role == "" {
			role = "group"
		}
		s = strings.Replace(s, "<role>", role, 1)
	}
	return s
}

// helpTagOf is e's help tag: its description when Chromium gives it to
// VoiceOver as AXHelp (its source isn't aria-describedby or
// aria-description, or e is a fieldset), else "".
func helpTagOf(e element) string {
	if e.ignored || e.description == "" {
		return ""
	}
	switch {
	case e.state.Fieldset:
	case e.state.DescriptionFrom == "title", e.state.DescriptionFrom == "other":
	default:
		return ""
	}
	return e.description
}

// itemOf is the item the VoiceOver cursor is on with fe focused: its active
// descendant when it has one, else fe.
func itemOf(fe *FocusedElement) element {
	if ad := fe.ActiveDescendant; ad != nil {
		return descendantIn(fe, ad)
	}
	return elementOf(fe)
}

// itemContextOf is the ancestors, outermost first, of the item the
// VoiceOver cursor is on with fe focused (itemOf): fe's Context, then fe
// itself when the item is its active descendant.
func itemContextOf(fe *FocusedElement) []ContextItem {
	if fe.ActiveDescendant == nil {
		return fe.Context
	}
	return append(slices.Clip(fe.Context), ContextItem{Role: deref(fe.Role), Name: deref(fe.Name), State: fe.AXState, ChromeRole: fe.ChromeRole})
}

// VoiceOverHelpTags is VoiceOver Utility's Verbosity > Hints > "When an
// item has a help tag" setting
// (https://support.apple.com/guide/voiceover/hints-tab-cpvouverbhint/mac):
// "Choose how you want to hear the descriptions (called help tags or
// tooltips) that are displayed when the pointer rests briefly over an item."
// Each value is Apple's menu wording in lower case; the empty string is the
// default, taken to be Speak Help (low confidence: Apple doesn't print it).
type VoiceOverHelpTags string

const (
	VoiceOverHelpTagsDoNothing         VoiceOverHelpTags = "do nothing"
	VoiceOverHelpTagsSpeakNotification VoiceOverHelpTags = "speak notification"
	VoiceOverHelpTagsSpeakHelp         VoiceOverHelpTags = "speak help" // the default (low confidence)
)

// VoiceOverHelpTagsSettings returns every VoiceOverHelpTags, in VoiceOver
// Utility's order.
func VoiceOverHelpTagsSettings() []VoiceOverHelpTags {
	return []VoiceOverHelpTags{VoiceOverHelpTagsDoNothing, VoiceOverHelpTagsSpeakNotification, VoiceOverHelpTagsSpeakHelp}
}

// VoiceOverHelpTagNotification is what VoiceOver's hint after a pause has in
// place of an item's help tag with "When an item has a help tag" set to
// Speak Notification. Apple doesn't print it; AppleVis's verbosity guide
// (https://www.applevis.com/guides/guide-verbosity-options-macos-voiceover)
// has VoiceOver say "this item has a help tag" (medium confidence). It is
// speech in VoiceOver's own wording, not a sound: the punctuation level
// leaves it as it is, "Mute sound effects" keeps it and VO+Z repeats it.
const VoiceOverHelpTagNotification = "this item has a help tag"

// VoiceOverHelpTagSound is the old name of VoiceOverHelpTagNotification.
//
// Deprecated: use VoiceOverHelpTagNotification.
const VoiceOverHelpTagSound = VoiceOverHelpTagNotification

// VoiceOverCustomActions is VoiceOver Utility's Verbosity > Hints > "When
// an item has custom actions" setting
// (https://support.apple.com/guide/voiceover/hints-tab-cpvouverbhint/mac):
// what VoiceOver's hint after a pause has for an item with custom actions,
// which Chromium on macOS gives an element for its aria-actions targets
// (AXState.Actions). Each value is Apple's menu wording in lower case; the
// empty string is the default, taken to be Speak Actions (low confidence:
// Apple doesn't print it).
type VoiceOverCustomActions string

const (
	VoiceOverCustomActionsDoNothing    VoiceOverCustomActions = "do nothing"
	VoiceOverCustomActionsSpeakActions VoiceOverCustomActions = "speak actions" // the default (low confidence)
	VoiceOverCustomActionsPlaySound    VoiceOverCustomActions = "play sound"
)

// VoiceOverCustomActionsSettings returns every VoiceOverCustomActions, in
// VoiceOver Utility's order.
func VoiceOverCustomActionsSettings() []VoiceOverCustomActions {
	return []VoiceOverCustomActions{VoiceOverCustomActionsDoNothing, VoiceOverCustomActionsSpeakActions, VoiceOverCustomActionsPlaySound}
}

// VoiceOverActionsAvailable is the item of VoiceOver's hint after a pause for
// an item with custom actions, with "When an item has custom actions" set to
// Speak Actions. Apple doesn't print it: low confidence, VoiceOver's iOS and
// macOS wording as users quote it. It is VoiceOver's own speech.
const VoiceOverActionsAvailable = "Actions available"

// VoiceOverActionsSound is that item with the setting at Play Sound: the
// sound VoiceOver plays in its place (low confidence: Apple names no sound).
// "Mute sound effects" silences it, as it does VoiceOver's other sounds.
const VoiceOverActionsSound = "(sound: actions available)"

// VoiceOverMoreContent is VoiceOver Utility's Verbosity > Hints > "When an
// item has more content" setting
// (https://support.apple.com/guide/voiceover/hints-tab-cpvouverbhint/mac):
// "Choose how you want to hear that more content is available for the item
// in the VoiceOver cursor: Do Nothing, Speak Custom Content, or Play Sound.
// If more content is available for an item, press VO-Command-Slash to hear
// the content." macOS 13's guide calls the middle choice "Speak Help". The
// only custom content Chrome on macOS sends is the item's description from
// aria-describedby or aria-description (VoiceOverCustomContent, labelled
// VoiceOverCustomContentLabel); a fieldset's description, and one from
// another source, are its help tag instead ("When an item has a help tag",
// VoiceOverHelpTags), which this setting doesn't touch. Each value is
// Apple's menu wording in lower case; the empty string is the default,
// taken to be Speak Custom Content (low confidence: Apple doesn't print it).
//
// Low confidence on the whole: Chromium marks the content
// AXCustomContentImportanceHigh "so the description is spoken
// automatically rather than as 'More content available'", and Apple
// doesn't say whether this setting applies to High-importance content. The
// simulation takes it to: Speak Custom Content says the description with
// the item (as before), Play Sound plays VoiceOverMoreContentSound in its
// place, Do Nothing leaves it out. VO-Command-Slash reads it under all
// three. NVDA is unaffected.
type VoiceOverMoreContent string

const (
	VoiceOverMoreContentDoNothing          VoiceOverMoreContent = "do nothing"
	VoiceOverMoreContentSpeakCustomContent VoiceOverMoreContent = "speak custom content" // the default (low confidence)
	VoiceOverMoreContentPlaySound          VoiceOverMoreContent = "play sound"
)

// VoiceOverMoreContentSettings returns every VoiceOverMoreContent, in
// VoiceOver Utility's order.
func VoiceOverMoreContentSettings() []VoiceOverMoreContent {
	return []VoiceOverMoreContent{VoiceOverMoreContentDoNothing, VoiceOverMoreContentSpeakCustomContent, VoiceOverMoreContentPlaySound}
}

// VoiceOverMoreContentSound is the sound VoiceOver plays with an item that
// has custom content, in place of the content, with "When an item has more
// content" set to Play Sound (low confidence: Apple names no sound, as for
// VoiceOverActionsSound). "Mute sound effects" silences it, as it does
// VoiceOver's other sounds.
const VoiceOverMoreContentSound = "(sound: more content)"

// descriptionWords is what VoiceOver says of e's description with the item,
// with "When an item has more content" at more: nothing when the
// description is e's help tag (helpTagOf: the hint has it) or e has none;
// else the description for Speak Custom Content (or ""),
// VoiceOverMoreContentSound for Play Sound, nothing for Do Nothing.
func descriptionWords(e element, more VoiceOverMoreContent) string {
	if e.description == "" || helpTagOf(e) != "" {
		return ""
	}
	switch more {
	case VoiceOverMoreContentDoNothing:
		return ""
	case VoiceOverMoreContentPlaySound:
		return VoiceOverMoreContentSound
	}
	return e.description
}

// validateVoiceOverHints reports p's VoiceOverHelpTags,
// VoiceOverCustomActions and VoiceOverMoreContent when one is neither
// empty (the default) nor one of VoiceOver's.
func validateVoiceOverHints(p Preset) []error {
	var errs []error
	if p.VoiceOverHelpTags != "" && !slices.Contains(VoiceOverHelpTagsSettings(), p.VoiceOverHelpTags) {
		errs = append(errs, fmt.Errorf("VoiceOverHelpTags: unknown setting %q", p.VoiceOverHelpTags))
	}
	if p.VoiceOverCustomActions != "" && !slices.Contains(VoiceOverCustomActionsSettings(), p.VoiceOverCustomActions) {
		errs = append(errs, fmt.Errorf("VoiceOverCustomActions: unknown setting %q", p.VoiceOverCustomActions))
	}
	if p.VoiceOverMoreContent != "" && !slices.Contains(VoiceOverMoreContentSettings(), p.VoiceOverMoreContent) {
		errs = append(errs, fmt.Errorf("VoiceOverMoreContent: unknown setting %q", p.VoiceOverMoreContent))
	}
	return errs
}

// hintSettings are the VoiceOver Utility Verbosity > Hints settings a hint
// depends on: "When an item has a help tag" (tags), "When an item has
// custom actions" (actions) and "Speak instructions for using the item in
// the VoiceOver cursor" (instructions).
type hintSettings struct {
	tags         VoiceOverHelpTags
	actions      VoiceOverCustomActions
	instructions bool
}

// customActionsOf is the item of e's hint for its custom actions
// (AXState.Actions) as actions ("When an item has custom actions") has it:
// VoiceOverActionsAvailable (Speak Actions, the default),
// VoiceOverActionsSound (Play Sound) or nothing (Do Nothing); "" when e has
// none.
func customActionsOf(e element, actions VoiceOverCustomActions) string {
	if len(e.state.Actions) == 0 {
		return ""
	}
	switch actions {
	case VoiceOverCustomActionsDoNothing:
		return ""
	case VoiceOverCustomActionsPlaySound:
		return VoiceOverActionsSound
	}
	return VoiceOverActionsAvailable
}

// hintOf is e's hint, e in ctx (its ancestors, outermost first),
// each part an item of its own: where it is (locationOf: "You are
// currently on a link.", "You are currently on a link, inside of a
// list."), its instructions (or voiceOverDimmed), with no sentence on
// leaving the web area after them (voiceOverInside), its access key
// (accessKeyOf: "Access key available: S"), its custom actions as
// s.actions ("When an item has custom actions") has them (customActionsOf:
// "Actions available"; after the access key, low confidence for the
// order), then its help tag as s.tags ("When an item has a help tag") has
// it: the help tag itself (Speak Help, the default),
// VoiceOverHelpTagNotification in its place (Speak Notification) or nothing
// (Do Nothing). A landmark VoiceOver reads through has voiceOverInLandmark
// in place of the location and instructions. With s.instructions false
// ("Speak instructions for using the item in the VoiceOver cursor" off) it
// is the custom actions and the help tag alone, each as its own setting has
// it: the location, instructions and access key are taken for instructions
// (low confidence for the location, the access key and the custom actions:
// Apple doesn't say).
func hintOf(e element, ctx []ContextItem, s hintSettings) []string {
	if e.ignored {
		return nil
	}
	if len(ctx) > 0 && VoiceOverLabelledOptGroup(e.role, ctx[len(ctx)-1].Role, e.nameFrom, e.name) {
		// Said as its label, "dimmed" (VoiceOverOptGroupWords): no group to
		// interact with, no role to place. Low confidence.
		return nil
	}
	tag := hintTagOf(e, s.tags)
	actions := customActionsOf(e, s.actions)
	if !s.instructions {
		return appendNonEmpty(nil, actions, tag)
	}
	if role := roleWord(e, wordings[DefaultLanguage]); e.group && e.landmark && role != "" {
		in := strings.NewReplacer("<a>", voiceOverArticle(role), "<role>", role).Replace(voiceOverInLandmark)
		return appendNonEmpty(nil, in, accessKeyOf(e), actions, tag)
	}
	return appendNonEmpty(nil, locationOf(e, ctx), instructionsOf(e), accessKeyOf(e), actions, tag)
}

// hintTagOf is what e's hint has for its help tag as tags ("When an item
// has a help tag") has it: the help tag itself (Speak Help, the default),
// VoiceOverHelpTagNotification in its place (Speak Notification) or nothing
// (Do Nothing); "" with none.
func hintTagOf(e element, tags VoiceOverHelpTags) string {
	tag := helpTagOf(e)
	if tag == abbrTitle(e) {
		tag = "" // said first, as the abbreviation's title
	}
	if tag != "" {
		switch tags {
		case VoiceOverHelpTagsDoNothing:
			tag = ""
		case VoiceOverHelpTagsSpeakNotification:
			tag = VoiceOverHelpTagNotification
		}
	}
	return tag
}

// voiceOverEnterWebArea is the web area's instructions in its hint with
// VoiceOver's cursor on it from outside, in Chrome's window (VO-Shift-Up
// Arrow out of the page): egghead's recording (voiceOverLocation's comment)
// "You are currently on web content. To enter the web area, press
// Control-Option-Shift-Down Arrow." Medium-low confidence: Safari's.
const voiceOverEnterWebArea = "To enter the web area, press Control-Option-Shift-Down Arrow."

// VoiceOverWindowHint is the hint of fe, an item of Chrome's window outside
// its web area as VoiceOver's cursor reaches it there (the tab strip, the
// toolbar, a tab, a toolbar button, the address bar), or of the web area
// itself (fe's Role "RootWebArea"), as tags and instructions have it, as
// VoiceOverHint is for an item of the page: the same location sentence
// (voiceOverLocation), "You are currently on a toolbar, inside of
// <window>.", its instructions (or voiceOverDimmed), its access key, then
// its help tag. Its container is the window, named by its title (named:
// said as it is), or the group the item is in, a role word that takes its
// article ("tab group", "toolbar"), so it keeps the container clause
// (voiceOverInside). It has no sentence on leaving the web area, the item
// being outside it. The web area has no article, as egghead's
// "You are currently on web content." has none, and voiceOverEnterWebArea
// for its instructions. Low confidence beyond those recordings: Apple
// prints none of it.
func VoiceOverWindowHint(fe *FocusedElement, container string, named bool, tags VoiceOverHelpTags, instructions bool) []string {
	if fe == nil || fe.Ignored {
		return nil
	}
	e := elementOf(fe)
	tag := hintTagOf(e, tags)
	if !instructions {
		return appendNonEmpty(nil, tag)
	}
	if !named {
		container = voiceOverArticle(container) + " " + container
	}
	inside := strings.Replace(voiceOverInside, "<container>", container, 1)
	if deref(fe.Role) == "RootWebArea" {
		location := strings.NewReplacer("<a> ", "", "<role>", VoiceOverWebArea, "<position>", "", "<inside>", inside).Replace(voiceOverLocation)
		return appendNonEmpty(nil, location, voiceOverEnterWebArea, tag)
	}
	role := roleWord(e, wordings[DefaultLanguage])
	if role == "" && e.group {
		role = "group"
	}
	if role == "" {
		return appendNonEmpty(nil, tag)
	}
	location := strings.NewReplacer("<a>", voiceOverArticle(role), "<role>", role, "<position>", "", "<inside>", inside).Replace(voiceOverLocation)
	return appendNonEmpty(nil, location, instructionsOf(e), accessKeyOf(e), tag)
}

// VoiceOverAccessKey is how VoiceOver's hint announces an item's HTML
// accesskey (Chromium's AXAccessKey), <key> its key: Apple's "Access key
// available: S" for a link.
const VoiceOverAccessKey = "Access key available: <key>"

// accessKeyOf is the item of e's hint announcing its access key
// (VoiceOverAccessKey), the key as written, upper-cased as in Apple's
// example (low confidence); "" when e has none.
func accessKeyOf(e element) string {
	if e.state.AccessKey == "" {
		return ""
	}
	return strings.Replace(VoiceOverAccessKey, "<key>", strings.ToUpper(e.state.AccessKey), 1)
}

// VoiceOverHint is the hint VoiceOver speaks, after a pause, once Announce
// (cur, prev) has put its cursor on an item: where the item is
// (voiceOverLocation, its container taken from cur's Context), its
// instructions (voiceOverInstructions), its access key (accessKeyOf), its
// custom actions ("Actions available", customActionsOf), then its help tag
// (a description Chromium gives it as AXHelp: a title the name didn't use,
// say) as tags, VoiceOver's "When an item has a help tag", has it (hintOf;
// "" is the default, Speak Help). "When an item has custom actions" is at
// its default, Speak Actions (VoiceOverHintWith sets it). It is nil when
// VoiceOver's cursor didn't land on an item (focus stayed on the element
// and its active descendant didn't move), or the item has no hint. With
// prev nil it is the hint of the item the cursor is on with cur focused.
// The session speaks it only if nothing else is said in the meantime.
func VoiceOverHint(cur, prev *FocusedElement, tags VoiceOverHelpTags) []string {
	return voiceOverHint(cur, prev, hintSettings{tags: tags, instructions: true})
}

// VoiceOverInstructionlessHint is VoiceOverHint with VoiceOver Utility's
// "Speak instructions for using the item in the VoiceOver cursor" off
// (Preset.VoiceOverInstructionsOff): the item's custom actions ("Actions
// available") and help tag alone, the help tag as tags has it (the help
// tag, or VoiceOverHelpTagNotification; nil for Do Nothing), without where
// the item is, its instructions and its access key.
func VoiceOverInstructionlessHint(cur, prev *FocusedElement, tags VoiceOverHelpTags) []string {
	return voiceOverHint(cur, prev, hintSettings{tags: tags})
}

// VoiceOverHintWith is VoiceOverHint (instructions true) or
// VoiceOverInstructionlessHint (false) with "When an item has custom
// actions" set to actions ("" is the default, Speak Actions): the item's
// custom actions (AXState.Actions, from aria-actions) are
// VoiceOverActionsAvailable, VoiceOverActionsSound, or left out (Do
// Nothing).
func VoiceOverHintWith(cur, prev *FocusedElement, tags VoiceOverHelpTags, actions VoiceOverCustomActions, instructions bool) []string {
	return voiceOverHint(cur, prev, hintSettings{tags: tags, actions: actions, instructions: instructions})
}

// voiceOverHint is VoiceOverHint, with the hint settings s.
func voiceOverHint(cur, prev *FocusedElement, s hintSettings) []string {
	if cur == nil || cur.Ignored {
		return nil
	}
	if cur.NVDAPopup != nil {
		return nil // a popup row Chrome draws has no hint (voPopupRow)
	}
	cur, prev = voFocusPair(cur, prev) // VoiceOver's focus inside a date, time or media element
	if prev == nil || cur.NodeID == 0 || cur.NodeID != prev.NodeID {
		if voToAncestorRow(cur, prev) {
			return nil // VoiceOver says nothing of a move to the parent row
		}
		return hintOf(itemOf(cur), itemContextOf(cur), s)
	}
	ad, pad := cur.ActiveDescendant, prev.ActiveDescendant
	if ad != nil && (pad == nil || ad.NodeID == 0 || ad.NodeID != pad.NodeID) {
		return hintOf(descendantIn(cur, ad), itemContextOf(cur), s)
	}
	return nil
}

// VoiceOverItemHint is the hint of the item the VoiceOver cursor is on with
// fe focused, as VO-Shift-N reads it: where it is, its instructions, its
// access key, its custom actions ("Actions available"), then its help tag,
// whatever "Speak instructions for using the item in the VoiceOver
// cursor", "When an item has custom actions" and "When an item has a help
// tag" are. nil when fe is nil or the item has none.
func VoiceOverItemHint(fe *FocusedElement) []string {
	if fe == nil || fe.Ignored {
		return nil
	}
	return hintOf(itemOf(fe), itemContextOf(fe), hintSettings{tags: VoiceOverHelpTagsSpeakHelp, actions: VoiceOverCustomActionsSpeakActions, instructions: true})
}

// VoiceOverHelpTag is the help tag of the item the VoiceOver cursor is on
// with fe focused, as VO-Shift-H reads it whatever "When an item has a help
// tag" is; "" when it has none.
func VoiceOverHelpTag(fe *FocusedElement) string {
	if fe == nil || fe.Ignored {
		return ""
	}
	return helpTagOf(itemOf(fe))
}

// VoiceOverCustomContentLabel is the label Chromium gives the custom content
// it sends VoiceOver (ax_platform_node_cocoa.mm's
// accessibilityCustomContent): the item's description.
const VoiceOverCustomContentLabel = "description"

// VoiceOverCustomContent is the custom content of the item the VoiceOver
// cursor is on with fe focused, as VO-Command-Slash reads it: its
// description when Chromium sends it as custom content (from
// aria-describedby or aria-description, not the help tag); "" for none.
func VoiceOverCustomContent(fe *FocusedElement) string {
	if fe == nil || fe.Ignored {
		return ""
	}
	e := itemOf(fe)
	if e.ignored || helpTagOf(e) != "" {
		return ""
	}
	return e.description
}
