package preset

import (
	"slices"
	"strconv"
	"strings"

	"github.com/agenticcliorchestra/aclio-go-browser/nvdalocale"
)

// NVDA's braille display output (Preset.NVDABraille), from its source:
//
//   - The labels, in one place below, are source/braille/labels.py's
//     roleLabels, positiveStateLabels, negativeStateLabels and
//     landmarkLabels, translated as NVDA translates them (its _() and
//     pgettext("braille landmark abbreviation", …)).
//   - An object's text is braille/regions/properties.py's
//     getPropertiesBraille, as NVDAObjectRegion.update
//     (braille/regions/NVDAObject.py) calls it: the name, the value
//     (not for silentValuesForRoles, nor a field with text of its own,
//     NVDAObjectHasUsefulText, whose text follows instead), the states
//     (controlTypes.processAndLabelStates with the braille tables, the
//     FOCUS reason), the role text, then the error message, the
//     description, details, keyboard shortcut, position, current,
//     placeholder and cell coordinates text, joined by TEXT_SEPARATOR, a
//     space. The role text is the author's aria-brailleroledescription
//     (ia2Web.Ia2Web._get_roleTextBraille reads Chromium's IA2 attribute
//     brailleroledescription, ax_platform_node_base.cc), else a landmark's
//     "lmk main" (NVDAObject._get_roleTextBraille), else its
//     aria-roledescription (roleText); else "h2" for a heading with a
//     level, "vlnk" for a visited link (its visited state dropped),
//     "mslst" for a multi-select list (with reportMultiSelect), nothing
//     for a silent role (silentRolesOnFocus) with a name, else the role's
//     label. aria-braillelabel is never read: NVDA's source has no
//     reference to it, so the name stays the accessible name.
//   - On focus, the display shows the focus ancestors that changed
//     (braille.focusContextPresentation's default "changedContext",
//     braille/buffers.py and braille/regions/focus.py: the display scrolls
//     back only as far as the first new ancestor), each one's region,
//     then the focus object's (getFocusContextRegions, getFocusRegions).
//   - In browse mode the display shows the line at the caret (a
//     CursorManagerRegion, braille/regions/textInfo.py): each field's
//     text where it starts (getControlFieldBraille) before its content,
//     "lst end" where a container ends.
//   - Live region text is shown as a braille message
//     (nvdaControllerInternal_reportLiveRegion,
//     source/NVDAHelper/__init__.py), not asleep; its
//     reportDynamicContentChanges (NVDA+5) gates the braille with the speech.

// nvdaBrailleRoleLabels are labels.py's roleLabels, by NVDA role name
// (nvdaRole.kind). A role not here shows its spoken label
// (role.displayString).
var nvdaBrailleRoleLabels = map[string]string{
	"WINDOW": "wnd", "DIALOG": "dlg", "CHECKBOX": "chk", "RADIOBUTTON": "rbtn",
	"EDITABLETEXT": "edt", "BUTTON": "btn", "MENUBAR": "mnubar", "MENUITEM": "mnuitem",
	"POPUPMENU": "mnu", "COMBOBOX": "cbo", "LIST": "lst", "GRAPHIC": "gra",
	"HELPBALLOON": "hlp", "TOOLTIP": "tltip", "LINK": "lnk", "TREEVIEW": "tv",
	"TREEVIEWITEM": "tvitem", "TABCONTROL": "tabctl", "PROGRESSBAR": "prgbar",
	"BUSY_INDICATOR": "bsyind", "SCROLLBAR": "scrlbar", "STATUSBAR": "stbar",
	"TABLE": "tbl", "TOOLBAR": "tlbar", "DROPDOWNBUTTON": "drbtn",
	"SEPARATOR":  "⠤⠤⠤⠤⠤", // not translated
	"BLOCKQUOTE": "bqt", "DOCUMENT": "doc", "APPLICATION": "app", "GROUPING": "grp",
	"CAPTION": "cap", "EMBEDDEDOBJECT": "embedded", "ENDNOTE": "enote", "FOOTNOTE": "fnote",
	"TERMINAL": "term", "SECTION": "sect", "TOGGLEBUTTON": "tgbtn", "SPLITBUTTON": "splbtn",
	"MENUBUTTON": "mnubtn", "SPINBUTTON": "spnbtn", "TREEVIEWBUTTON": "tvbtn", "MENU": "mnu",
	"PANEL": "pnl", "PASSWORDEDIT": "pwdedt", "DELETED_CONTENT": "del", "INSERTED_CONTENT": "ins",
	"LANDMARK": "lmk", "ARTICLE": "art", "REGION": "rgn", "FIGURE": "fig",
	"MARKED_CONTENT": "hlght", "COMMENT": "cmnt", "SUGGESTION": "sggstn",
	"DEFINITION": "definition", "SWITCH": "swtch",
}

// nvdaBraillePositiveStates are labels.py's positiveStateLabels, by NVDA's
// State value (nvdaState.order): SELECTED, PRESSED, HALF_PRESSED, CHECKED,
// HALFCHECKED, READONLY, EXPANDED, COLLAPSED, HASPOPUP, PROTECTED, REQUIRED,
// INVALID_ENTRY, AUTOCOMPLETE, MULTILINE, CLICKABLE, SORTED_ASCENDING,
// SORTED_DESCENDING, HASLONGDESC, HASFORMULA, HASCOMMENT, ON,
// INTERNAL_LINK, MULTISELECTABLE. The cells (pressed, checked, on) aren't
// translated. A state not here shows its spoken label.
var nvdaBraillePositiveStates = map[int]string{
	2: "sel", 4: "⢎⣿⡱", 45: "⢎⣸⡱", 5: "⣏⣿⣹", 6: "⣏⣸⣹", 7: "ro", 8: "-", 9: "+",
	13: "submnu", 14: "***", 15: "req", 17: "invalid", 19: "...", 20: "mln",
	25: "clk", 32: "sorted asc", 33: "sorted desc", 34: "ldesc", 37: "frml", 38: "cmnt",
	46: "⣏⣿⣹", 51: "smp", 52: "msel",
}

// nvdaBrailleNegativeStates are labels.py's negativeStateLabels, by NVDA's
// State value: not SELECTED, not PRESSED, not CHECKED, not ON (off).
var nvdaBrailleNegativeStates = map[int]string{
	2: "nsel", 4: "⢎⣀⡱", 5: "⣏⣀⣹", 46: "⣏⣀⣹",
}

// nvdaBrailleLandmarks are labels.py's landmarkLabels, by ARIA landmark
// role (pgettext "braille landmark abbreviation").
var nvdaBrailleLandmarks = map[string]string{
	"banner": "bnnr", "complementary": "cmpl", "contentinfo": "cinf", "main": "main",
	"navigation": "navi", "search": "srch", "form": "form",
}

// nvdaNegativeStateWords are statesNVDA's words (in English) for a state
// that is off.
var nvdaNegativeStateWords = []string{"not selected", "not pressed", "not checked", "off"}

// nvdaBrailleLabel is braille label id in loc (NVDA's _(id)); the cells,
// which NVDA doesn't translate, as they are.
func nvdaBrailleLabel(loc *nvdalocale.Locale, id string) string {
	if strings.ContainsFunc(id, func(r rune) bool { return r >= 0x2800 && r <= 0x28FF }) {
		return id
	}
	return nvdalocale.T(loc, "", id)
}

// nvdaBrailleRole is r's label in braille (roleLabels), else its spoken
// label, in loc; "" for a role with no label.
func nvdaBrailleRole(loc *nvdalocale.Locale, r nvdaRole) string {
	if r.label == "" {
		return ""
	}
	if l, ok := nvdaBrailleRoleLabels[r.kind]; ok {
		return nvdaBrailleLabel(loc, l)
	}
	return roleLabelNVDA(loc, r)
}

// nvdaBrailleLandmark is "lmk main" for ARIA landmark role in loc ("" for a
// role that isn't one of landmarkLabels).
func nvdaBrailleLandmark(loc *nvdalocale.Locale, role string) string {
	l, ok := nvdaBrailleLandmarks[role]
	if !ok {
		return ""
	}
	return nvdaBrailleLabel(loc, nvdaBrailleRoleLabels["LANDMARK"]) + " " + nvdalocale.T(loc, "braille landmark abbreviation", l)
}

// nvdaBrailleStates are e's states (role r) as NVDA brailles them
// (processAndLabelStates with the braille tables, OutputReason.FOCUS), in
// NVDA's State order, with drop's State values left out.
func nvdaBrailleStates(loc *nvdalocale.Locale, s NVDASettings, e element, r nvdaRole, drop ...int) []string {
	var out []string
	for _, st := range statesNVDA(nil, s, e, r, nvdaFocus) {
		if slices.Contains(drop, st.order) {
			continue
		}
		table := nvdaBraillePositiveStates
		if slices.Contains(nvdaNegativeStateWords, st.word) {
			table = nvdaBrailleNegativeStates
		}
		if l, ok := table[st.order]; ok {
			out = append(out, nvdaBrailleLabel(loc, l))
		} else {
			out = append(out, nvdalocale.T(loc, "", st.word))
		}
	}
	return out
}

// nvdaBrailleDetails is getPropertiesBraille's details part for an
// object's aria-details targets of kinds (Chrome's details-roles, or the
// buffer's): "details" first for any target whose role NVDA has none for
// (_getAnnotationProperty), then "has cmnt" or "has fnote" for each
// comment or footnote, in loc; "" for none.
func nvdaBrailleDetails(loc *nvdalocale.Locale, kinds []string) string {
	if len(kinds) == 0 {
		return ""
	}
	var out []string
	generic := false
	for _, k := range kinds {
		switch k {
		case "comment":
			out = append(out, nvdalocale.TF(loc, "", "has %s", nvdaBrailleLabel(loc, nvdaBrailleRoleLabels["COMMENT"])))
		case "doc-footnote":
			out = append(out, nvdalocale.TF(loc, "", "has %s", nvdaBrailleLabel(loc, nvdaBrailleRoleLabels["FOOTNOTE"])))
		default:
			generic = true
		}
	}
	if generic {
		out = append([]string{nvdalocale.T(loc, "", "details")}, out...)
	}
	return strings.Join(out, " ")
}

// nvdaBrailleRoleText is the role text NVDA's focus object gives braille
// for e (role r), "" for none: its aria-brailleroledescription
// (Ia2Web._get_roleTextBraille), else a landmark's "lmk navi"
// (NVDAObject._get_roleTextBraille: a landmark role, or a form, whose
// xml-roles Chromium sets to "form"), else its aria-roledescription
// (Ia2Web._get_roleText).
func nvdaBrailleRoleText(loc *nvdalocale.Locale, e element, r nvdaRole) string {
	if e.state.BrailleRoleDescription != "" {
		return e.state.BrailleRoleDescription
	}
	if r.kind == "LANDMARK" || r.kind == "FORM" {
		if l := nvdaBrailleLandmark(loc, e.role); l != "" {
			return l
		}
	}
	return deref(e.state.RoleDescription)
}

// nvdaBrailleObject is NVDAObjectRegion's text for e (role r) under s
// (getPropertiesBraille with the focus object's properties), in loc. An
// editable field's text at its caret follows (its TextInfoRegion) instead
// of its value.
func nvdaBrailleObject(loc *nvdalocale.Locale, s NVDASettings, e element, r nvdaRole) string {
	if e.ignored {
		return ""
	}
	var out []string
	out = appendNonEmpty(out, e.name)
	useful := editableNVDA(e, r)
	roleText := nvdaBrailleRoleText(loc, e, r)
	level := 0
	if s.ReportPositionInfo && e.state.Level != nil {
		level = *e.state.Level
	}
	coords := cellCoordsTextNVDA(s, e)
	var drop []int
	if roleText == "" {
		switch {
		case r.kind == "HEADING" && level > 0:
			roleText = nvdalocale.TF(loc, "", "h%s", strconv.Itoa(level))
			level = 0
		case r.kind == "LINK" && e.state.Visited:
			drop = append(drop, 11) // VISITED
			roleText = nvdalocale.T(loc, "", "vlnk")
		case r.kind == "LIST" && e.state.Multiselectable && s.ReportMultiSelect:
			drop = append(drop, 52) // MULTISELECTABLE
			roleText = nvdalocale.T(loc, "", "mslst")
		case (e.name != "" || coords != "") && slices.Contains(nvdaSilentRolesOnFocus, r.kind):
		default:
			roleText = nvdaBrailleRole(loc, r)
		}
	}
	if v := valueNVDA(e); v != "" && !useful && !slices.Contains(nvdaSilentValueRoles, r.kind) {
		out = append(out, v)
	}
	out = append(out, nvdaBrailleStates(loc, s, e, r, drop...)...)
	out = appendNonEmpty(out, roleText)
	if e.state.Invalid != nil {
		out = appendNonEmpty(out, deref(e.state.ErrorMessage))
	}
	if (s.ReportObjectDescriptions || (s.ReportAriaDescription && e.state.DescriptionFromAria)) && e.description != e.name {
		out = appendNonEmpty(out, e.description)
	}
	out = appendNonEmpty(out, nvdaBrailleDetails(loc, e.state.Details))
	if s.ReportKeyboardShortcuts {
		out = appendNonEmpty(out, NVDAKeyboardShortcuts(loc, &s, deref(e.state.KeyShortcuts)))
	}
	if s.ReportPositionInfo && 0 < e.nvdaPosInSet && e.nvdaPosInSet <= e.nvdaSetSize {
		out = append(out, nvdalocale.TNamed(loc, "", "{number} of {total}",
			map[string]string{"number": strconv.Itoa(e.nvdaPosInSet), "total": strconv.Itoa(e.nvdaSetSize)}))
	}
	if level > 0 {
		out = append(out, nvdalocale.TF(loc, "", "lv %s", strconv.Itoa(level)))
	}
	out = appendNonEmpty(out, currentNVDA(loc, e.state.Current))
	if e.value == "" {
		out = appendNonEmpty(out, deref(e.state.Placeholder))
	}
	out = appendNonEmpty(out, coords)
	if useful {
		// Its TextInfoRegion: the line at the caret.
		line := strings.SplitN(e.value, "\n", 2)[0]
		if e.caret != nil && e.caret.Line != "" {
			line = e.caret.Line
		}
		out = appendNonEmpty(out, strings.TrimSpace(line))
	}
	return strings.Join(out, " ")
}

// nvdaBrailleAncestor reports whether NVDA's braille shows ancestor c as
// focus context under s (isPresentableFocusAncestor): as its speech
// presents it (presentableNVDA), and a menu bar, menu or menu item too,
// which speech cancels for but braille shows.
func nvdaBrailleAncestor(s NVDASettings, c ContextItem) bool {
	r := contextRoleNVDA(c)
	return presentableNVDA(s, c) || (r.label != "" && slices.Contains(nvdaCancelRoles, r.kind))
}

// nvdaBrailleContext is the regions of the ancestors of ctx braille shows,
// each its text, outermost first.
func nvdaBrailleContext(loc *nvdalocale.Locale, s NVDASettings, ctx []ContextItem) []string {
	var out []string
	for _, c := range ctx {
		if !nvdaBrailleAncestor(s, c) {
			continue
		}
		e := contextElement(c)
		e.chromeRole = c.ChromeRole
		e.nvdaPosInSet, e.nvdaSetSize = c.NVDAPosInSet, c.NVDASetSize
		out = appendNonEmpty(out, nvdaBrailleObject(loc, s, e, contextRoleNVDA(c)))
	}
	return out
}

// NVDABrailleFocus is what NVDA's braille display shows for cur, focused
// (or changed) after prev, in focus mode, in loc under settings s (nil for
// NVDA's defaults; NVDA's braille follows its own focus, as nvdaFocusOf
// has it): the regions of the focus ancestors that are new since prev
// (focusContextPresentation "changedContext", ctx, outermost first, joined
// by spaces) and the focus object's (obj: getPropertiesBraille's text,
// its active descendant's after it when it has one, as NVDA's focus).
// moved reports that the focus went to another object (another element,
// or another active descendant): ctx is then the display's start. When it
// didn't, ctx is "" and obj the focus object's text now (handleUpdate),
// after the context the display already shows.
func NVDABrailleFocus(loc *nvdalocale.Locale, s *NVDASettings, cur, prev *FocusedElement) (ctx, obj string, moved bool) {
	set := settingsOrDefaults(s)
	cur, prev = nvdaFocusPair(cur, prev)
	if cur == nil || cur.Ignored {
		return "", "", false
	}
	now := elementOf(cur)
	object := func(e element) string { return nvdaBrailleObject(loc, set, e, roleOfNVDA(e)) }
	if prev == nil || cur.NodeID == 0 || cur.NodeID != prev.NodeID {
		var prevCtx []ContextItem
		if prev != nil {
			prevCtx = prev.Context
		}
		regions := nvdaBrailleContext(loc, set, enteredContextNVDA(cur.Context, prevCtx))
		text := object(now)
		if ad := cur.ActiveDescendant; ad != nil && !ad.Missing && !ad.Ignored {
			regions = appendNonEmpty(regions, text)
			regions = append(regions, nvdaBrailleContext(loc, set, descendantContextNVDA(ad))...)
			text = object(descendantNVDA(cur, ad))
		}
		return strings.Join(regions, " "), text, true
	}
	ad, pad := cur.ActiveDescendant, prev.ActiveDescendant
	if ad == nil || ad.Missing || ad.Ignored {
		return "", object(now), false
	}
	if pad == nil || pad.Missing || pad.Ignored || ad.NodeID == 0 || ad.NodeID != pad.NodeID {
		var wasCtx []ContextItem
		if pad != nil && !pad.Missing && !pad.Ignored {
			wasCtx = descendantContextNVDA(pad)
		}
		regions := nvdaBrailleContext(loc, set, enteredContextNVDA(descendantContextNVDA(ad), wasCtx))
		return strings.Join(regions, " "), object(descendantNVDA(cur, ad)), true
	}
	return "", object(descendantNVDA(cur, ad)), false
}

// NVDABrailleObject is what NVDA's braille display shows for obj with
// braille tethered to the review cursor, as object navigation moves the
// navigator object to it (ReviewNVDAObjectRegion, then its text for a
// field with text of its own), in loc under settings s.
func NVDABrailleObject(loc *nvdalocale.Locale, s *NVDASettings, obj *FocusedElement) string {
	if obj == nil || obj.Ignored {
		return ""
	}
	e := elementOf(obj)
	return nvdaBrailleObject(loc, settingsOrDefaults(s), e, roleOfNVDA(e))
}

// NVDABrailleFieldStart is browse mode field f's text where it starts on
// the braille display's line (getControlFieldBraille with reportStart), by
// its presentation category cat, in loc under settings s; content is the
// text that follows it on the line, which a field's value isn't repeated
// for. A layout field shows its aria-description, current and details
// alone; a table cell its row and column numbers ("r2 c3", with
// reportTableCellCoords) and its column's header text; any other field
// getPropertiesBraille's text with its buffer's properties: its name only
// where NVDA always reports it (NVDAAlwaysReportName), its role text the
// author's aria-brailleroledescription (the buffer's roleTextBraille,
// gecko_ia2), else its aria-roledescription, else a landmark's "lmk main",
// else its role's, a list's with its item count ("lst3").
func NVDABrailleFieldStart(loc *nvdalocale.Locale, s *NVDASettings, f BrowseField, cat BrowseCategory, content string) string {
	set := settingsOrDefaults(s)
	e := browseElement(f)
	r := roleOfNVDA(e)
	var details string
	if set.ReportDetails {
		details = nvdaBrailleDetails(loc, f.BufferDetails)
	}
	description := ""
	if set.ReportAriaDescription && f.DescriptionFromAria && f.Description != f.Content {
		description = f.Description
	}
	var out []string
	switch {
	case cat == BrowseLayout:
		out = appendNonEmpty(out, description, details, currentNVDA(loc, f.Current))
		return strings.Join(out, " ")
	case cat == BrowseCell && f.Cell != nil:
		out = append(out, nvdaBrailleStates(loc, set, e, nvdaRole{})...)
		out = appendNonEmpty(out, description, details)
		c := *f.Cell
		if c.Row > 0 && set.ReportTableCellCoords {
			if c.RowSpan > 1 {
				out = append(out, nvdalocale.TNamed(loc, "", "r{rowNumber}-{rowSpan}",
					map[string]string{"rowNumber": strconv.Itoa(c.Row), "rowSpan": strconv.Itoa(c.Row + c.RowSpan - 1)}))
			} else {
				out = append(out, nvdalocale.TNamed(loc, "", "r{rowNumber}", map[string]string{"rowNumber": strconv.Itoa(c.Row)}))
			}
		}
		if c.Column > 0 {
			if set.ReportTableHeaders == NVDATableHeadersRowsAndColumns || set.ReportTableHeaders == NVDATableHeadersColumns {
				out = appendNonEmpty(out, strings.Join(strings.Fields(c.ColumnHeaders), " "))
			}
			if set.ReportTableCellCoords {
				if c.ColumnSpan > 1 {
					out = append(out, nvdalocale.TNamed(loc, "", "c{columnNumber}-{columnSpan}",
						map[string]string{"columnNumber": strconv.Itoa(c.Column), "columnSpan": strconv.Itoa(c.Column + c.ColumnSpan - 1)}))
				} else {
					out = append(out, nvdalocale.TNamed(loc, "", "c{columnNumber}", map[string]string{"columnNumber": strconv.Itoa(c.Column)}))
				}
			}
		}
		out = appendNonEmpty(out, currentNVDA(loc, f.Current))
		return strings.Join(out, " ")
	}
	if NVDAAlwaysReportName(f) {
		out = appendNonEmpty(out, f.Name)
	}
	roleText := f.BrailleRoleDescription
	if roleText == "" {
		roleText = deref(f.RoleDescription)
	}
	if roleText == "" && r.kind == "LANDMARK" {
		roleText = nvdaBrailleLandmark(loc, f.Role)
	}
	level := 0
	if f.Level != nil {
		level = *f.Level
	}
	var drop []int
	if roleText == "" && r.kind != "MATH" {
		switch {
		case r.kind == "FORM" && f.Name == "":
			// An unnamed form is Chromium's IA2_ROLE_SECTION.
			roleText = nvdaBrailleRole(loc, nvdaRole{"SECTION", "section"})
		case r.kind == "HEADING" && level > 0:
			roleText = nvdalocale.TF(loc, "", "h%s", strconv.Itoa(level))
			level = 0
		case r.kind == "LINK" && f.Visited:
			drop = append(drop, 11) // VISITED
			roleText = nvdalocale.T(loc, "", "vlnk")
		case r.kind == "LIST":
			if f.Multiselectable && set.ReportMultiSelect {
				drop = append(drop, 52) // MULTISELECTABLE
				roleText = nvdalocale.T(loc, "", "mslst")
			} else {
				roleText = nvdaBrailleRole(loc, r)
			}
			if f.Items > 0 {
				roleText += strconv.Itoa(f.Items) // its _childcontrolcount, appended as it is
			}
			level = 0 // positionInfo is the child count alone
		case f.Name != "" && slices.Contains(nvdaSilentRolesOnFocus, r.kind):
		default:
			roleText = nvdaBrailleRole(loc, r)
		}
	}
	if v := valueNVDA(e); v != "" && v != content && !f.Editable && !editableNVDA(e, r) && !slices.Contains(nvdaSilentValueRoles, r.kind) {
		out = append(out, v)
	}
	out = append(out, nvdaBrailleStates(loc, set, e, r, drop...)...)
	out = appendNonEmpty(out, roleText)
	out = appendNonEmpty(out, description, details)
	if set.ReportKeyboardShortcuts {
		out = appendNonEmpty(out, NVDAKeyboardShortcuts(loc, &set, deref(f.KeyShortcuts)))
	}
	if level > 0 {
		out = append(out, nvdalocale.TF(loc, "", "lv %s", strconv.Itoa(level)))
	}
	out = appendNonEmpty(out, currentNVDA(loc, f.Current))
	if content == "" {
		out = appendNonEmpty(out, deref(f.Placeholder))
	}
	return strings.Join(out, " ")
}

// NVDABrailleFieldEnd is browse mode field f's text where it ends on the
// braille display's line ("%s end" with its role text: "lst end", "tbl
// end"), for a container that isn't a landmark, in loc; "" otherwise.
func NVDABrailleFieldEnd(loc *nvdalocale.Locale, f BrowseField, cat BrowseCategory) string {
	e := browseElement(f)
	r := roleOfNVDA(e)
	if cat != BrowseContainer || r.kind == "LANDMARK" {
		return ""
	}
	roleText := f.BrailleRoleDescription
	if roleText == "" {
		roleText = deref(f.RoleDescription)
	}
	if roleText == "" {
		if r.kind == "FORM" && f.Name == "" {
			r = nvdaRole{"SECTION", "section"}
		}
		roleText = nvdaBrailleRole(loc, r)
	}
	if roleText == "" {
		return ""
	}
	return nvdalocale.TF(loc, "", "%s end", roleText)
}

// NVDABrailleClickable is "clk" in loc, which NVDA's braille shows before
// a clickable layout field (reportClickable).
func NVDABrailleClickable(loc *nvdalocale.Locale) string {
	return nvdaBrailleLabel(loc, nvdaBraillePositiveStates[25])
}
