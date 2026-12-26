package preset

import (
	"fmt"
	"slices"
	"sort"
	"strings"
)

// VoiceOver Utility's Verbosity > Speech > "Additional options"
// (https://support.apple.com/guide/voiceover/cpvouverbgeneral/mac): "Display
// a list of controls for which you can individually set a verbosity level.
// To set a control's verbosity level, select the control in the list, click
// its Verbosity pop-up menu, then choose a level (Default, Low, Medium, or
// High)", and "To customize or reorder the information VoiceOver provides
// (for example, to hear Status first), choose Custom from the control's
// Verbosity pop-up menu". Preset's VoiceOverControlVerbosity sets it.
//
// Apple's Speech tab page says the tab sets "a verbosity level for items,
// such as apps, checkboxes, headings, images, and more", but lists neither
// every item nor what Low and Medium leave out. So the controls are named by
// VoiceOver's role words (VoiceOverControls: the form controls low
// confidence, headings and images medium-high, as Apple names them; "text",
// static text without a role word, from AppleVis, medium-low). A control's
// effective level (its own, or the default speech verbosity,
// VoiceOverSpeechVerbosity, at Default) of Low leaves out what users report
// it leaving out (voControlLow, medium-low confidence): a radio button's
// selection state, and "clickable" on text. "table" (VoiceOverControlTable)
// is the table verbosity: below High, VoiceOver's cursor passes over a blank
// column (Apple; medium-low confidence that it is its own entry here).
// Otherwise Low, and Medium, speak as at High: no source says what else they
// leave out. The parts
// Custom reorders are VoiceOver's own list, as AppleVis's verbosity guide
// for macOS Sequoia 15.3
// (https://www.applevis.com/guides/guide-verbosity-options-macos-voiceover)
// gives it, reordered with Command-Up and Down Arrow: Name, Status, Content
// and Type (VoiceOverSpeechParts; medium confidence: one user guide).
// Custom's order is applied: to the focus speech of that control alone
// (AnnounceWith) and to its rotor and Item Chooser entry
// (VoiceOverItemWith); a heading voSayLast's "Last heading" says keeps its
// role-first order (voRoleFirst). NVDA is unaffected.

// VoiceOverControlLevel is a control's Verbosity pop-up menu in "Additional
// options": Default (the default speech verbosity, VoiceOverSpeechVerbosity),
// Low, Medium, High or Custom.
type VoiceOverControlLevel string

const (
	VoiceOverControlDefault VoiceOverControlLevel = "default" // the default; "" too
	VoiceOverControlLow     VoiceOverControlLevel = "low"
	VoiceOverControlMedium  VoiceOverControlLevel = "medium"
	VoiceOverControlHigh    VoiceOverControlLevel = "high"
	// VoiceOverControlCustom speaks the control's parts in its setting's
	// Order.
	VoiceOverControlCustom VoiceOverControlLevel = "custom"
)

// VoiceOverControlLevels returns every VoiceOverControlLevel, in the pop-up
// menu's order (Apple's "Default, Low, Medium, or High", then Custom).
func VoiceOverControlLevels() []VoiceOverControlLevel {
	return []VoiceOverControlLevel{VoiceOverControlDefault, VoiceOverControlLow, VoiceOverControlMedium, VoiceOverControlHigh, VoiceOverControlCustom}
}

// VoiceOverSpeechPart is one part of what VoiceOver says of a control as
// focus reaches it (announceElement), for a Custom order: one of the parts
// in VoiceOver's list (AppleVis: "Name", "Status", "Content", "Type").
type VoiceOverSpeechPart string

const (
	// VoiceOverPartName is the control's name (AppleVis: "The name of the
	// object/item").
	VoiceOverPartName VoiceOverSpeechPart = "name"
	// VoiceOverPartStatus is its state words: "checked"/"unchecked",
	// "selected", "expanded"/"collapsed", "required", "invalid data",
	// "dimmed", "visited", and "clickable" (VoiceOverClickableWord).
	// AppleVis: "Gives a status about the item, dimmed, visited, clickable,
	// etc." (low confidence beyond those three: every state word is taken as
	// Status).
	VoiceOverPartStatus VoiceOverSpeechPart = "status"
	// VoiceOverPartContent is its value, or an empty field's placeholder.
	// AppleVis: "This option only applies for links, text areas, and text
	// fields" (hasContentPart); another control's value stays where
	// VoiceOver's default speech puts it, and the part is ignored for it.
	VoiceOverPartContent VoiceOverSpeechPart = "content"
	// VoiceOverPartType is its role word ("checkbox", "edit text"), with
	// what VoiceOver says right after it ("blank" for an empty field with
	// no name or named only by its placeholder).
	// AppleVis: "the type of the element (link, button, checkbox, combobox,
	// etc.)"; with Type off VoiceOver says "Allow VoiceOver to be controlled
	// with AppleScript, checked".
	VoiceOverPartType VoiceOverSpeechPart = "type"

	// VoiceOverPartRole is the name this simulation first gave Type, kept
	// as an alias of it so older presets still validate.
	//
	// Deprecated: use VoiceOverPartType.
	VoiceOverPartRole VoiceOverSpeechPart = "role"
	// VoiceOverPartValue is the name this simulation first gave Content,
	// kept as an alias of it so older presets still validate.
	//
	// Deprecated: use VoiceOverPartContent.
	VoiceOverPartValue VoiceOverSpeechPart = "value"
)

// VoiceOverSpeechParts returns every VoiceOverSpeechPart of VoiceOver's
// list, in AppleVis's order: name, status, content, type. The aliases
// (VoiceOverPartRole, VoiceOverPartValue) aren't in it. A control's position
// in its set ("1 of 2"), its description and its key shortcuts aren't parts
// of VoiceOver's list: they are always said, after the ordered parts, where
// VoiceOver's default speech says them.
func VoiceOverSpeechParts() []VoiceOverSpeechPart {
	return []VoiceOverSpeechPart{VoiceOverPartName, VoiceOverPartStatus, VoiceOverPartContent, VoiceOverPartType}
}

// voPartAliases are the part names this simulation first used, by the part
// of VoiceOver's list they stand for.
var voPartAliases = map[VoiceOverSpeechPart]VoiceOverSpeechPart{
	VoiceOverPartRole:  VoiceOverPartType,
	VoiceOverPartValue: VoiceOverPartContent,
}

// voDroppedParts are the parts this simulation first offered that aren't in
// VoiceOver's list, with why Validate rejects them.
var voDroppedParts = map[VoiceOverSpeechPart]string{
	"position":    `the position in its set ("1 of 2") isn't a part of VoiceOver's list: it is always said, after the ordered parts`,
	"description": "the description isn't a part of VoiceOver's list: it is always said, after the ordered parts",
}

// CanonicalVoiceOverPart is p as a part of VoiceOver's list: type for its
// alias "role", content for "value", p itself otherwise (also an unknown
// part).
func CanonicalVoiceOverPart(p VoiceOverSpeechPart) VoiceOverSpeechPart {
	if c, ok := voPartAliases[p]; ok {
		return c
	}
	return p
}

// CanonicalVoiceOverOrder is order with each part as CanonicalVoiceOverPart.
func CanonicalVoiceOverOrder(order []VoiceOverSpeechPart) []VoiceOverSpeechPart {
	canon := make([]VoiceOverSpeechPart, len(order))
	for i, p := range order {
		canon[i] = CanonicalVoiceOverPart(p)
	}
	return canon
}

// VoiceOverControlSetting is one control's setting in "Additional options".
type VoiceOverControlSetting struct {
	// Verbosity is its Verbosity pop-up menu, "" for Default.
	Verbosity VoiceOverControlLevel
	// Order is Custom's order: the parts VoiceOver says of the control
	// (VoiceOverSpeechParts: name, status, content, type; "role" and
	// "value" are accepted as aliases of type and content), in the order it
	// says them; a part not listed isn't said. Only with Verbosity Custom,
	// which needs it. Its position in its set, description and key
	// shortcuts (aria-keyshortcuts) are always said, after the ordered
	// parts.
	Order []VoiceOverSpeechPart
}

// Controls named in "Additional options", by VoiceOver's role word for them.
// Apple's Speech tab page names "apps, checkboxes, headings, images, and
// more" and prints no full list: headings and images are medium-high
// confidence, the other form controls low.
const (
	VoiceOverControlButton   = "button"
	VoiceOverControlCheckbox = "checkbox"
	VoiceOverControlComboBox = "combo box"
	// VoiceOverControlHeading is a heading; its Type is "heading level N".
	// Custom's parts for it are low confidence: AppleVis gives only Name,
	// Status, Content and Type in general, and Content isn't one of its
	// parts (hasContentPart).
	VoiceOverControlHeading = "heading"
	// VoiceOverControlImage is an image (role image / img, a
	// graphics-symbol, a doc-cover, a named <canvas>, an <svg> Chromium
	// keeps as SvgRoot, or an image VoiceOver says as "Unlabeled graphic");
	// its Type is its role word ("image", "graphics symbol", "cover",
	// "graphic", "Unlabeled graphic"). Custom's parts for it are low
	// confidence, as a heading's.
	VoiceOverControlImage       = "image"
	VoiceOverControlLink        = "link"
	VoiceOverControlMenuItem    = "menu item"
	VoiceOverControlPopUpButton = "pop-up button"
	VoiceOverControlRadioButton = "radio button"
	VoiceOverControlSlider      = "slider"
	VoiceOverControlSwitch      = "switch"
	VoiceOverControlTab         = "tab"
	// VoiceOverControlTable is the table verbosity Apple's "Use VoiceOver
	// to work with tables on Mac"
	// (https://support.apple.com/guide/voiceover/mchlp2723/mac) names:
	// blank columns are passed over with the arrow keys "unless table
	// verbosity is set to High". Its effective level (its own when not
	// Default, else the default speech verbosity, High by default, as for
	// any control) below High has VO-Right / VO-Left pass over a column
	// with nothing in any cell; at High they stop in it (the session's
	// voSkipBlankColumns). Medium-low confidence: Apple's Speech tab page
	// doesn't list Additional options' entries, so "table" being its own
	// entry there is inferred from the guide's wording. It sets no speech
	// of an element, so Custom doesn't apply to it.
	VoiceOverControlTable = "table"
	// VoiceOverControlText is text VoiceOver says without a role word:
	// static text, or a generic or paragraph element with text (a <div
	// onclick> "Open settings"; voIsText). Chromium gives only static text
	// the static-text role; a generic or paragraph is an AXGroup with no
	// role word, counted as text by inference (low confidence). AppleVis,
	// "What does 'Clickable'
	// mean" (https://www.applevis.com/forum/macos-mac-apps/what-does-clickable-mean),
	// names it "Text" in Verbosity > Speech's list (medium-low confidence:
	// user reports). Custom's parts for it are name and status: it has no
	// content (hasContentPart) and no type (no role word).
	VoiceOverControlText      = "text"
	VoiceOverControlTextField = "text field"
)

// VoiceOverControls returns every control VoiceOverControlVerbosity can be
// keyed by, in alphabetical order.
func VoiceOverControls() []string {
	return []string{VoiceOverControlButton, VoiceOverControlCheckbox, VoiceOverControlComboBox,
		VoiceOverControlHeading, VoiceOverControlImage, VoiceOverControlLink, VoiceOverControlMenuItem,
		VoiceOverControlPopUpButton, VoiceOverControlRadioButton, VoiceOverControlSlider, VoiceOverControlSwitch,
		VoiceOverControlTab, VoiceOverControlTable, VoiceOverControlText, VoiceOverControlTextField}
}

// voControlLow reports whether control's effective level under w is Low:
// its own level in w.controls when that isn't Default, else VoiceOver's
// default speech verbosity (w.speech). Custom is no level, so never Low.
// What VoiceOver leaves out at Low, from user reports (AppleVis, medium-low
// confidence; Apple's Speech page names the levels but not what they omit):
//
//   - a radio button's selection state ("selected" / "unselected";
//     stateWords). AppleVis, "Radio Button Status on Mac with Low Verbosity"
//     (https://www.applevis.com/forum/macos-mac-apps/radio-button-status-mac-low-verbosity):
//     "by default, VoiceOver doesn't announce the status of radio buttons
//     when verbosity is set to Low", fixed by setting Radio Button to
//     Medium, "which announces their selection state";
//   - "clickable" (VoiceOverClickableWord) on text (VoiceOverControlText;
//     voSaysClickable). AppleVis, "What does 'Clickable' mean": setting the
//     Text control to Low drops it; one user with the default at Low but
//     Text at Medium still heard it, so the control's own level wins (one
//     commenter remembers the opposite).
//
// Medium speaks as High: no source says what it leaves out. Only
// VoiceOver's wording sets w.speech and w.controls (voWording), so NVDA's
// speech never changes.
func voControlLow(w wording, control string) bool {
	switch l := w.controls[control].Verbosity; l {
	case "", VoiceOverControlDefault:
		return w.speech == VoiceOverSpeechVerbosityLow
	default:
		return l == VoiceOverControlLow
	}
}

// voSaysClickable reports whether VoiceOver says VoiceOverClickableWord for
// e under w: e is clickable by a click handler alone (element.voClickable),
// w doesn't leave it out (wording.noClickable), and e isn't text at Low
// (voControlLow). A button, link or other control keeps it.
func voSaysClickable(e element, w wording) bool {
	if !e.voClickable || w.noClickable {
		return false
	}
	return !(voControlOf(e) == VoiceOverControlText && voControlLow(w, VoiceOverControlText))
}

// voIsText reports whether e is text VoiceOver says without a role word
// (VoiceOverControlText): static text, a generic, or a paragraph, with a
// name or text and no role word. Only static text is VoiceOver's static-text
// role in Chromium; a generic or paragraph is an AXGroup, counted as text by
// inference from AppleVis (low confidence). (An <img> or <canvas> kept as generic has
// one, as do a role description and Chromium's own roles VoiceOver names).
func voIsText(e element) bool {
	switch e.role {
	case "StaticText", "generic", "paragraph":
	default:
		return false
	}
	if e.name == "" && e.text == "" {
		return false
	}
	return roleWord(e, wordings[DefaultLanguage]) == ""
}

// voControlOf is the control of "Additional options" e is, "" for none: a
// checkbox (role checkbox), a radio button, a switch, a pop-up button (a
// native <select> and a button opening a popup: Chromium's
// NSAccessibilityPopUpButtonRole, as VoiceOverItem says), another button, a
// link, a text field (a textbox or searchbox), a combo box (any other
// combobox, isComboBox), a slider, a tab, a menu item (any of the three menu
// item roles), a heading, an image (role image / img; a graphics-symbol and
// a doc-cover, Chromium's AXImage with its own word; a named <canvas>,
// which VoiceOver says as an "image", heardRoleWord; an <svg> Chromium
// keeps as SvgRoot, a "graphic"). An image VoiceOver says as "Unlabeled
// graphic" (e.voImage) is an image too, but only after the controls: a
// link holding only an unlabeled image has the annotation too, and stays
// a link. Last, text that is none of these and that VoiceOver says without
// a role word (voIsText: static text, a generic or paragraph with text).
func voControlOf(e element) string {
	switch {
	case popupWord(e) != "" && !isComboBox(e):
		return VoiceOverControlPopUpButton
	case isComboBox(e):
		return VoiceOverControlComboBox
	}
	switch e.role {
	case "checkbox":
		return VoiceOverControlCheckbox
	case "radio":
		return VoiceOverControlRadioButton
	case "switch":
		return VoiceOverControlSwitch
	case "button":
		return VoiceOverControlButton
	case "link":
		return VoiceOverControlLink
	case "textbox", "searchbox":
		return VoiceOverControlTextField
	case "slider":
		return VoiceOverControlSlider
	case "tab":
		return VoiceOverControlTab
	case "menuitem", "menuitemcheckbox", "menuitemradio":
		return VoiceOverControlMenuItem
	case "heading":
		return VoiceOverControlHeading
	case "image", "img", "graphics-symbol", "doc-cover":
		return VoiceOverControlImage
	}
	if e.chromeRole == "SvgRoot" {
		return VoiceOverControlImage
	}
	if e.chromeRole == "Canvas" {
		if word, _ := heardRoleWord(e.role, e.chromeRole, e.name); word == "image" {
			return VoiceOverControlImage
		}
	}
	if e.voImage != VoiceOverImageNone {
		return VoiceOverControlImage
	}
	if voIsText(e) {
		return VoiceOverControlText
	}
	return ""
}

// customOrder is the Custom order controls set for e, nil when its control
// has none, each part as CanonicalVoiceOverPart (an alias as the part it
// stands for).
func customOrder(controls map[string]VoiceOverControlSetting, e element) []VoiceOverSpeechPart {
	if len(controls) == 0 {
		return nil
	}
	c, ok := controls[voControlOf(e)]
	if !ok || c.Verbosity != VoiceOverControlCustom || len(c.Order) == 0 {
		return nil
	}
	return CanonicalVoiceOverOrder(c.Order)
}

// hasContentPart reports whether e has a Content part in VoiceOver's list
// (AppleVis: "This option only applies for links, text areas, and text
// fields"): a link, or a text field or text area (a textbox or searchbox).
// Another control's value isn't moved by a Custom order.
func hasContentPart(e element) bool {
	switch voControlOf(e) {
	case VoiceOverControlLink, VoiceOverControlTextField:
		return true
	}
	return false
}

// validateVoiceOverControls reports each entry of p's
// VoiceOverControlVerbosity that VoiceOver Utility couldn't have: an
// unknown control or level, Custom without an order, an order without
// Custom, an unknown part (position and description, which this simulation
// once offered, with why they aren't parts), a part listed twice (an alias
// counts as the part it stands for), a Custom order with neither name nor
// type, for text (VoiceOverControlText, whose parts are name and status)
// an order without name or with content or type, and Custom for table
// (VoiceOverControlTable), which speaks no element.
func validateVoiceOverControls(p Preset) []error {
	return validateVoiceOverControlMap("VoiceOverControlVerbosity", p.VoiceOverControlVerbosity)
}

// validateVoiceOverControlMap is validateVoiceOverControls for controls, the
// field named name (a preset's VoiceOverControlVerbosity or an activity's
// ControlVerbosity).
func validateVoiceOverControlMap(name string, controls map[string]VoiceOverControlSetting) []error {
	var errs []error
	keys := make([]string, 0, len(controls))
	for k := range controls {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := VoiceOverSpeechParts()
	for _, k := range keys {
		c := controls[k]
		field := fmt.Sprintf("%s[%q]", name, k)
		if !slices.Contains(VoiceOverControls(), k) {
			errs = append(errs, fmt.Errorf("%s: unknown control %q: it must be one of %s", field, k, strings.Join(VoiceOverControls(), ", ")))
		}
		if v := c.Verbosity; v != "" && !slices.Contains(VoiceOverControlLevels(), v) {
			errs = append(errs, fmt.Errorf("%s: unknown verbosity %q: it must be one of %v", field, v, VoiceOverControlLevels()))
		}
		switch {
		case k == VoiceOverControlTable && c.Verbosity == VoiceOverControlCustom:
			errs = append(errs, fmt.Errorf("%s: custom verbosity doesn't apply to table: its level only decides whether VO+ArrowRight / VO+ArrowLeft pass over blank columns (default, low, medium or high)", field))
			continue
		case c.Verbosity == VoiceOverControlCustom && len(c.Order) == 0:
			errs = append(errs, fmt.Errorf("%s: custom verbosity needs an Order: the parts to say, in order (%v)", field, parts))
		case c.Verbosity != VoiceOverControlCustom && len(c.Order) > 0:
			errs = append(errs, fmt.Errorf("%s: Order is only used with the custom verbosity, not %q", field, c.Verbosity))
		}
		canon := CanonicalVoiceOverOrder(c.Order)
		text := k == VoiceOverControlText
		switch {
		case len(c.Order) == 0:
		case text && !slices.Contains(canon, VoiceOverPartName):
			errs = append(errs, fmt.Errorf("%s: Order must include name: text has no type, so without its name it says nothing (%v)", field, c.Order))
		case !slices.Contains(canon, VoiceOverPartName) && !slices.Contains(canon, VoiceOverPartType):
			errs = append(errs, fmt.Errorf("%s: Order must include name or type: a control with neither says nothing (%v)", field, c.Order))
		}
		for i, part := range c.Order {
			switch why, dropped := voDroppedParts[part]; {
			case dropped:
				errs = append(errs, fmt.Errorf("%s: part %q in Order is no longer accepted: %s; remove it (the parts are %v)", field, part, why, parts))
			case !slices.Contains(parts, canon[i]):
				errs = append(errs, fmt.Errorf("%s: unknown part %q in Order: it must be one of %v (role and value are accepted for type and content)", field, part, parts))
			case text && (canon[i] == VoiceOverPartContent || canon[i] == VoiceOverPartType):
				errs = append(errs, fmt.Errorf("%s: part %s doesn't apply to text, which has no content and no role word: its parts are name and status", field, voPartLabel(part, canon[i])))
			case slices.Contains(canon[:i], canon[i]):
				errs = append(errs, fmt.Errorf("%s: part %s is listed twice in Order: each part has one place", field, voPartLabel(part, canon[i])))
			}
		}
	}
	return errs
}

// voPartLabel names part as written in an Order, with the part it stands for
// when that differs ("value" (content)).
func voPartLabel(written, canon VoiceOverSpeechPart) string {
	if written == canon {
		return fmt.Sprintf("%q", written)
	}
	return fmt.Sprintf("%q (%s)", written, canon)
}
