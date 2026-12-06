package preset

// VoiceOver's hints (VoiceOver Utility > Verbosity > Hints): after a short
// pause on an item, VoiceOver speaks the instructions for using it ("Speak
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
// they can be corrected.
var voiceOverInstructions = map[string]string{
	"link":          "To click this link, press Control-Option-Space.",
	"button":        "To click this button, press Control-Option-Space.",
	"checkbox":      "To select or deselect this checkbox, press Control-Option-Space.",
	"text field":    "To enter text in this field, type.",
	"pop-up button": "To display a list of options, press Control-Option-Space.",
}

// instructionKind is the kind of item e is for voiceOverInstructions: a
// button that opens a popup and a combo box that isn't typed into (a native
// <select>) are pop-up buttons, as roleWord has them; "" for an item with no
// instructions.
func instructionKind(e element) string {
	switch e.role {
	case "link", "checkbox":
		return e.role
	case "button":
		if e.state.HasPopup != nil {
			return "pop-up button"
		}
		return "button"
	case "combobox":
		if e.state.Autocomplete == nil {
			return "pop-up button"
		}
	case "textbox", "searchbox":
		if !e.state.ReadOnly {
			return "text field"
		}
	}
	return ""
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
		return descendantOf(ad)
	}
	return elementOf(fe)
}

// hintOf is e's hint: its instructions, then its help tag.
func hintOf(e element) []string {
	if e.ignored {
		return nil
	}
	return appendNonEmpty(nil, voiceOverInstructions[instructionKind(e)], helpTagOf(e))
}

// VoiceOverHint is the hint VoiceOver speaks, after a pause, once Announce
// (cur, prev) has put its cursor on an item: the item's instructions
// (voiceOverInstructions), then its help tag (a description Chromium gives
// it as AXHelp: a title the name didn't use, say). It is nil when VoiceOver's
// cursor didn't land on an item (focus stayed on the element and its active
// descendant didn't move), or the item has no hint. The session speaks it
// only if nothing else is said in the meantime.
func VoiceOverHint(cur, prev *FocusedElement) []string {
	if cur == nil || cur.Ignored {
		return nil
	}
	if prev == nil || cur.NodeID == 0 || cur.NodeID != prev.NodeID {
		return hintOf(itemOf(cur))
	}
	ad, pad := cur.ActiveDescendant, prev.ActiveDescendant
	if ad != nil && (pad == nil || ad.NodeID == 0 || ad.NodeID != pad.NodeID) {
		return hintOf(descendantOf(ad))
	}
	return nil
}

// VoiceOverItemHint is the hint of the item the VoiceOver cursor is on with
// fe focused, as VO-Shift-N reads it: its instructions, then its help tag.
// nil when fe is nil or the item has none.
func VoiceOverItemHint(fe *FocusedElement) []string {
	if fe == nil || fe.Ignored {
		return nil
	}
	return hintOf(itemOf(fe))
}

// VoiceOverHelpTag is the help tag of the item the VoiceOver cursor is on
// with fe focused, as VO-Shift-H reads it; "" when it has none.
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
