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
// Apple lists neither the controls, nor the names of the parts it reorders,
// nor what Low and Medium leave out. So the controls are named by VoiceOver's
// role words (VoiceOverControls, low confidence), the parts are those of
// VoiceOver's focus speech (VoiceOverSpeechParts, low confidence), and a
// control's Low or Medium level is kept but speaks as at High, as the default
// level does (VoiceOverSpeechVerbosity). Custom's order is applied: to the
// focus speech of that control alone (AnnounceWith) and to its rotor and
// Item Chooser entry (VoiceOverItemWith). NVDA is unaffected.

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
// focus reaches it (announceElement), for a Custom order.
type VoiceOverSpeechPart string

const (
	// VoiceOverPartName is the control's name.
	VoiceOverPartName VoiceOverSpeechPart = "name"
	// VoiceOverPartValue is its value, or an empty field's placeholder.
	VoiceOverPartValue VoiceOverSpeechPart = "value"
	// VoiceOverPartStatus is its state words: "checked", "selected",
	// "collapsed", "required", "dimmed", … (Apple's "Status").
	VoiceOverPartStatus VoiceOverSpeechPart = "status"
	// VoiceOverPartRole is its role word ("checkbox", "edit text"), with
	// what VoiceOver says right after it (an unnamed empty field's "blank").
	VoiceOverPartRole VoiceOverSpeechPart = "role"
	// VoiceOverPartPosition is its position in its set ("1 of 2").
	VoiceOverPartPosition VoiceOverSpeechPart = "position"
	// VoiceOverPartDescription is its description (when VoiceOver speaks it
	// rather than giving it as the help tag).
	VoiceOverPartDescription VoiceOverSpeechPart = "description"
)

// VoiceOverSpeechParts returns every VoiceOverSpeechPart, in the order
// VoiceOver says them by default (a <select>'s, a file input's and a
// meter's value come before the name, and a textarea's after the role).
func VoiceOverSpeechParts() []VoiceOverSpeechPart {
	return []VoiceOverSpeechPart{VoiceOverPartName, VoiceOverPartValue, VoiceOverPartStatus,
		VoiceOverPartRole, VoiceOverPartPosition, VoiceOverPartDescription}
}

// VoiceOverControlSetting is one control's setting in "Additional options".
type VoiceOverControlSetting struct {
	// Verbosity is its Verbosity pop-up menu, "" for Default.
	Verbosity VoiceOverControlLevel
	// Order is Custom's order: the parts VoiceOver says of the control, in
	// the order it says them; a part not listed isn't said. Only with
	// Verbosity Custom, which needs it. Its key shortcuts
	// (aria-keyshortcuts) stay last.
	Order []VoiceOverSpeechPart
}

// Controls named in "Additional options", by VoiceOver's role word for them
// (low confidence: Apple doesn't print the list).
const (
	VoiceOverControlButton      = "button"
	VoiceOverControlCheckbox    = "checkbox"
	VoiceOverControlComboBox    = "combo box"
	VoiceOverControlLink        = "link"
	VoiceOverControlMenuItem    = "menu item"
	VoiceOverControlPopUpButton = "pop-up button"
	VoiceOverControlRadioButton = "radio button"
	VoiceOverControlSlider      = "slider"
	VoiceOverControlSwitch      = "switch"
	VoiceOverControlTab         = "tab"
	VoiceOverControlTextField   = "text field"
)

// VoiceOverControls returns every control VoiceOverControlVerbosity can be
// keyed by, in alphabetical order.
func VoiceOverControls() []string {
	return []string{VoiceOverControlButton, VoiceOverControlCheckbox, VoiceOverControlComboBox,
		VoiceOverControlLink, VoiceOverControlMenuItem, VoiceOverControlPopUpButton,
		VoiceOverControlRadioButton, VoiceOverControlSlider, VoiceOverControlSwitch,
		VoiceOverControlTab, VoiceOverControlTextField}
}

// voControlOf is the control of "Additional options" e is, "" for none: a
// checkbox (role checkbox), a radio button, a switch, a pop-up button (a
// native <select> and a button opening a popup: Chromium's
// NSAccessibilityPopUpButtonRole, as VoiceOverItem says), another button, a
// link, a text field (a textbox or searchbox), a combo box (any other
// combobox, isComboBox), a slider, a tab, a menu item (any of the three menu
// item roles).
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
	}
	return ""
}

// customOrder is the Custom order controls set for e, nil when its control
// has none.
func customOrder(controls map[string]VoiceOverControlSetting, e element) []VoiceOverSpeechPart {
	if len(controls) == 0 {
		return nil
	}
	if c, ok := controls[voControlOf(e)]; ok && c.Verbosity == VoiceOverControlCustom {
		return c.Order
	}
	return nil
}

// validateVoiceOverControls reports each entry of p's
// VoiceOverControlVerbosity that VoiceOver Utility couldn't have: an
// unknown control or level, Custom without an order, an order without
// Custom, an unknown part, a part listed twice, a Custom order with neither
// name nor role.
func validateVoiceOverControls(p Preset) []error {
	var errs []error
	keys := make([]string, 0, len(p.VoiceOverControlVerbosity))
	for k := range p.VoiceOverControlVerbosity {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := VoiceOverSpeechParts()
	for _, k := range keys {
		c := p.VoiceOverControlVerbosity[k]
		field := fmt.Sprintf("VoiceOverControlVerbosity[%q]", k)
		if !slices.Contains(VoiceOverControls(), k) {
			errs = append(errs, fmt.Errorf("%s: unknown control %q: it must be one of %s", field, k, strings.Join(VoiceOverControls(), ", ")))
		}
		if v := c.Verbosity; v != "" && !slices.Contains(VoiceOverControlLevels(), v) {
			errs = append(errs, fmt.Errorf("%s: unknown verbosity %q: it must be one of %v", field, v, VoiceOverControlLevels()))
		}
		switch {
		case c.Verbosity == VoiceOverControlCustom && len(c.Order) == 0:
			errs = append(errs, fmt.Errorf("%s: custom verbosity needs an Order: the parts to say, in order (%v)", field, parts))
		case c.Verbosity != VoiceOverControlCustom && len(c.Order) > 0:
			errs = append(errs, fmt.Errorf("%s: Order is only used with the custom verbosity, not %q", field, c.Verbosity))
		}
		if len(c.Order) > 0 && !slices.Contains(c.Order, VoiceOverPartName) && !slices.Contains(c.Order, VoiceOverPartRole) {
			errs = append(errs, fmt.Errorf("%s: Order must include name or role: a control with neither says nothing (%v)", field, c.Order))
		}
		for i, part := range c.Order {
			if !slices.Contains(parts, part) {
				errs = append(errs, fmt.Errorf("%s: unknown part %q in Order: it must be one of %v", field, part, parts))
			} else if slices.Contains(c.Order[:i], part) {
				errs = append(errs, fmt.Errorf("%s: part %q is listed twice in Order: each part has one place", field, part))
			}
		}
	}
	return errs
}
