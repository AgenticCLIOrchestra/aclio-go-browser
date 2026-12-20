package session

import "strings"

// readOnlyDOM is what Blink's AXNodeObject::Restriction reads of an element,
// besides its role and whether it is disabled, to tell whether it is read
// only. The tree CDP gives has the read-only state only for a grid, a grid
// cell, a text field, a column or row header and a tree grid
// (RoleAllowsReadonly in inspector_type_builder_helper.cc), though Chromium
// gives screen readers the restriction on any role (NVDA's READONLY,
// VoiceOver's value that can't be set), so the rest is worked out from
// these (domReadOnly). focusedElementJS reads them for the focused element
// and its active descendant (domRole), pageDOM for browse mode.
type readOnlyDOM struct {
	Tag             string  `json:"tag"`             // its tag name, lower case
	ReadOnlyAttr    bool    `json:"readonlyAttr"`    // it has a readonly attribute
	AriaReadOnly    *string `json:"ariaReadOnly"`    // its aria-readonly attribute, nil when absent
	ContentEditable *string `json:"contentEditable"` // its contenteditable attribute, nil when absent
}

// domReadOnly reports whether an element with role and chromeRole (see
// ariaRole), disabled or not, whose <input> type attribute (lower case) is
// inputType and with d is read only, as Blink's Restriction has it:
//   - never when disabled (the restriction is then kDisabled);
//   - a <textarea> with readonly, or an <input> of a text-field type (text,
//     search, email, tel, url, password, number) with readonly, whatever its
//     aria-readonly says;
//   - otherwise its aria-readonly, where its role supports it
//     (SupportsARIAReadOnly: ariaReadOnlySupported, and no contenteditable
//     attribute that makes it editable), any value but "false" (and empty
//     or "undefined", which are none) being true, as AriaBooleanAttribute
//     reads it.
//
// A cell or header inside a grid, and a grid cell taking its grid's
// read-only state, are left to the tree CDP gives, which has them.
func domReadOnly(role *string, chromeRole string, disabled bool, inputType string, d readOnlyDOM) bool {
	if disabled {
		return false
	}
	if d.ReadOnlyAttr && (d.Tag == "textarea" || d.Tag == "input" && textFieldInput(inputType)) {
		return true
	}
	if d.AriaReadOnly == nil || !ariaReadOnlySupported(role, chromeRole) || contentEditableSet(d.ContentEditable) {
		return false
	}
	v := *d.AriaReadOnly
	return v != "" && !strings.EqualFold(v, "undefined") && !strings.EqualFold(v, "false")
}

// textFieldInput reports whether an <input> with type attribute t (lower
// case, "" for none) is a text field to Blink (HTMLInputElement's
// IsTextField: text, search, email, tel, url, password and number, and an
// unknown or missing type, which is text). A date or time input isn't.
func textFieldInput(t string) bool {
	switch t {
	case "hidden", "checkbox", "radio", "file", "submit", "image", "reset", "button",
		"color", "range", "date", "datetime-local", "month", "time", "week":
		return false
	}
	return true
}

// ariaReadOnlySupported reports whether a role supports aria-readonly
// (ui::IsReadOnlySupported), with its ARIA role (see ariaRole) or
// Chromium's internal role chromeRole: CheckBox, ColorWell, the combo
// boxes, Date, DateTime, Grid, GridCell, InputTime, ListBox,
// MenuItemCheckBox, MenuItemRadio, MenuListPopup, RadioButton, RadioGroup,
// SearchBox, Slider, SpinButton, Switch, TextField and TreeGrid. Not a
// button, a tab, a tree, an option or the rest.
func ariaReadOnlySupported(role *string, chromeRole string) bool {
	switch chromeRole {
	case "ColorWell", "Date", "DateTime", "InputTime", "MenuListPopup":
		return true
	}
	if role == nil {
		return false
	}
	switch *role {
	case "checkbox", "combobox", "grid", "gridcell", "listbox", "menuitemcheckbox", "menuitemradio",
		"radio", "radiogroup", "searchbox", "slider", "spinbutton", "switch", "textbox", "treegrid":
		return true
	}
	return false
}

// contentEditableSet reports whether a contenteditable attribute v (nil
// for none) makes its element editable (Blink's
// HasContentEditableAttributeSet: "", "true" or "plaintext-only", in any
// case), which then ignores aria-readonly.
func contentEditableSet(v *string) bool {
	if v == nil {
		return false
	}
	return *v == "" || strings.EqualFold(*v, "true") || strings.EqualFold(*v, "plaintext-only")
}
