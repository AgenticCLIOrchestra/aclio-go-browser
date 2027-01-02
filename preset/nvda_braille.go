package preset

import (
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/agenticcliorchestra/aclio-go-browser/hyphenation"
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
//   - A focused text field, its caret moving or its text changing
//     (handleCaretMove, its TextInfoRegion updated): its properties and the
//     line at the caret, with the cursor or selection marked under it
//     (NVDABrailleField).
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
	props, useful := nvdaBrailleProperties(loc, s, e, r)
	if !useful {
		return props
	}
	// Its TextInfoRegion: the line at the caret.
	line := strings.SplitN(e.value, "\n", 2)[0]
	if e.caret != nil && e.caret.Line != "" {
		line = e.caret.Line
	}
	return strings.Join(appendNonEmpty(appendNonEmpty(nil, props), strings.TrimSpace(line)), " ")
}

// nvdaBrailleProperties is nvdaBrailleObject's text without a field's text
// at its caret, and useful, set for a field whose text follows it (an
// editable field with text of its own, NVDAObjectHasUsefulText).
func nvdaBrailleProperties(loc *nvdalocale.Locale, s NVDASettings, e element, r nvdaRole) (string, bool) {
	if e.ignored {
		return "", false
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
	// The Dialog overlay's description too (NVDAObjectRegion reads
	// obj.description; nvdaDescription).
	if d := nvdaDescription(e); (s.ReportObjectDescriptions || (s.ReportAriaDescription && e.state.DescriptionFromAria)) && d != e.name {
		out = appendNonEmpty(out, d)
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
	return strings.Join(out, " "), useful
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
// outermost first, each with its text (one with none left out) and its DOM
// node.
func nvdaBrailleContext(loc *nvdalocale.Locale, s NVDASettings, ctx []ContextItem) []NVDABrailleRegion {
	var out []NVDABrailleRegion
	for _, c := range ctx {
		if !nvdaBrailleAncestor(s, c) {
			continue
		}
		e := contextElement(c)
		e.chromeRole = c.ChromeRole
		e.nvdaPosInSet, e.nvdaSetSize = c.NVDAPosInSet, c.NVDASetSize
		if text := nvdaBrailleObject(loc, s, e, contextRoleNVDA(c)); text != "" {
			out = append(out, NVDABrailleRegion{Text: text, NodeID: c.NodeID, Acts: NVDABrailleActs(c.Role)})
		}
	}
	return out
}

// NVDABrailleRegion is one region of NVDA's braille buffer on focus (an
// NVDAObjectRegion): its text, its object's DOM node (backendDOMNodeId, 0
// for none), and whether routing onto it activates it
// (NVDAObjectRegion.routeTo calls obj.doAction(): Chromium's
// IAccessibleAction doAction has an action only for an object with a
// default action, GetSupportedActions, so a container's raises
// NotImplementedError, which routeTo ignores).
type NVDABrailleRegion struct {
	Text   string
	NodeID int
	Acts   bool
}

// nvdaBrailleActionRoles are the roles whose object Chromium gives a default
// action (ax::mojom::DefaultActionVerb press, jump, check, select, activate,
// open), by ARIA or Chromium role.
var nvdaBrailleActionRoles = []string{
	"button", "link", "checkbox", "radio", "switch", "menuitem", "menuitemcheckbox", "menuitemradio",
	"tab", "option", "treeitem", "textbox", "searchbox", "combobox", "spinbutton", "slider",
	"togglebutton", "popupbutton", "menulistoption", "listboxoption", "radiobutton", "textfield",
	"textfieldwithcombobox", "comboboxselect", "comboboxmenubutton", "disclosuretriangle", "summary",
}

// NVDABrailleActs reports whether an object of role role has a default
// action, which routing onto its region does.
func NVDABrailleActs(role string) bool {
	return slices.Contains(nvdaBrailleActionRoles, strings.ToLower(role))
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
	regions, moved := NVDABrailleFocusRegions(loc, s, cur, prev)
	if len(regions) == 0 {
		return "", "", false
	}
	texts := make([]string, 0, len(regions)-1)
	for _, r := range regions[:len(regions)-1] {
		texts = append(texts, r.Text)
	}
	return strings.Join(texts, " "), regions[len(regions)-1].Text, moved
}

// NVDABrailleFocusRegions is NVDABrailleFocus as the buffer's regions, in
// order: the new focus ancestors' (ctx's), then the focus object's, always
// last (its text possibly empty), each with its DOM node and whether
// routing onto it activates it. The focus object has a default action
// (focusable, it is Blink's action element); its active descendant, NVDA's
// focus, by its role. nil when cur is nil or ignored. With
// BrailleFocusContextPresentation "fill" or "scroll" every focus ancestor
// that is shown is a region, not only those new since prev
// (getFocusContextRegions keeps the cached ones before the new ones).
func NVDABrailleFocusRegions(loc *nvdalocale.Locale, s *NVDASettings, cur, prev *FocusedElement) (regions []NVDABrailleRegion, moved bool) {
	set := settingsOrDefaults(s)
	cur, prev = nvdaFocusPair(cur, prev)
	if cur == nil || cur.Ignored {
		return nil, false
	}
	all := NVDABrailleFocusContextOf(set) != NVDABrailleContextChanged
	object := func(e element) string { return nvdaBrailleObject(loc, set, e, roleOfNVDA(e)) }
	focusObj := NVDABrailleRegion{Text: object(elementOf(cur)), NodeID: cur.NodeID, Acts: true}
	descendant := func(ad *ActiveDescendant) NVDABrailleRegion {
		return NVDABrailleRegion{Text: object(descendantNVDA(cur, ad)), NodeID: ad.NodeID, Acts: NVDABrailleActs(deref(ad.Role))}
	}
	if prev == nil || cur.NodeID == 0 || cur.NodeID != prev.NodeID {
		var prevCtx []ContextItem
		if prev != nil && !all {
			prevCtx = prev.Context
		}
		regions = nvdaBrailleContext(loc, set, enteredContextNVDA(cur.Context, prevCtx))
		if ad := cur.ActiveDescendant; ad != nil && !ad.Missing && !ad.Ignored {
			if focusObj.Text != "" {
				regions = append(regions, focusObj)
			}
			regions = append(regions, nvdaBrailleContext(loc, set, descendantContextNVDA(ad))...)
			return append(regions, descendant(ad)), true
		}
		return append(regions, focusObj), true
	}
	ad, pad := cur.ActiveDescendant, prev.ActiveDescendant
	if ad == nil || ad.Missing || ad.Ignored {
		return []NVDABrailleRegion{focusObj}, false
	}
	if pad == nil || pad.Missing || pad.Ignored || ad.NodeID == 0 || ad.NodeID != pad.NodeID {
		if all {
			// The element's own ancestors and itself, then the descendant's.
			regions = nvdaBrailleContext(loc, set, cur.Context)
			if focusObj.Text != "" {
				regions = append(regions, focusObj)
			}
			regions = append(regions, nvdaBrailleContext(loc, set, descendantContextNVDA(ad))...)
			return append(regions, descendant(ad)), true
		}
		var wasCtx []ContextItem
		if pad != nil && !pad.Missing && !pad.Ignored {
			wasCtx = descendantContextNVDA(pad)
		}
		regions = nvdaBrailleContext(loc, set, enteredContextNVDA(descendantContextNVDA(ad), wasCtx))
		return append(regions, descendant(ad)), true
	}
	return []NVDABrailleRegion{descendant(ad)}, false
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

// NVDABrailleNameRole is getPropertiesBraille(name=obj.name,
// role=obj.role), in loc: the braille message NVDA shows for an alert
// (IAccessible's event_alert) or a toast (Notification.event_alert). Only
// obj's name and role: no states, description or role description. The
// role is its braille label (roleLabels: Role.WINDOW's "wnd"), else its
// spoken label (Role.ALERT has none: "alert"); a named object of a role
// among silentRolesOnFocus shows its name alone. "" for nil.
func NVDABrailleNameRole(loc *nvdalocale.Locale, obj *FocusedElement) string {
	if obj == nil {
		return ""
	}
	e := elementOf(obj)
	r := roleOfNVDA(e)
	out := appendNonEmpty(nil, e.name)
	if e.name == "" || !slices.Contains(nvdaSilentRolesOnFocus, r.kind) {
		out = appendNonEmpty(out, nvdaBrailleRole(loc, r))
	}
	return strings.Join(out, " ")
}

// The braille display's cursor and selection (config.conf["braille"],
// NVDASettings' BrailleShowCursor, BrailleCursorShapeFocus,
// BrailleCursorShapeReview and BrailleShowSelection;
// brailleHandler._displayWithCursor, Region.update): with showCursor on
// (the default) cursorShapeFocus (192, dots 7-8, by default) at the caret
// with braille tethered to focus (cursorShapeReview, 128, dot 8, by
// default, is the review cursor's); with showSelection enabled (the
// default) each selected cell gets SELECTION_SHAPE (0xC0, dots 7-8,
// braille/constants.py). A shape is written as the Unicode braille pattern
// with those dots (U+2800 + the shape), under its cell.
const nvdaBrailleSelectionShape = 0xC0

// NVDABrailleCaret is a focused editable field's text and its reading unit
// at the caret (TextInfoRegion.update): the line the caret is on, or with
// a selection the line its unanchored end is on, the selection restricted
// to it.
type NVDABrailleCaret struct {
	// Value is the field's whole text, for its properties (its
	// placeholder shows while it is empty).
	Value string
	// Line is the reading unit's text, its line break left out; First is
	// set when it is the field's first line: on another,
	// TextInfoRegion.hidePreviousRegions hides the field's properties, the
	// line shown alone.
	Line  string
	First bool
	// Context is the focus context the display's buffer still has in front
	// of the field (the regions _doNewObject added; a caret move updates
	// only the field's region). Shown with the field's first line, single
	// or multiline, as focus showed it; a multiline field's other lines
	// are shown alone.
	Context string
	// Cursor is the caret's offset in Line (runes), -1 with a selection
	// (TextInfoRegion has no cursorPos then). Past the line's end it is
	// on the blank cell TextInfoRegion adds after the text.
	Cursor int
	// SelStart and SelEnd are the selection in Line (runes, the end
	// exclusive), equal for none. SelEnd past Line (the selection going
	// on past the line's end) takes in that blank cell too.
	SelStart, SelEnd int
	// Untranslated is the braille typed on a braille keyboard that hasn't
	// produced text yet (brailleInput's untranslatedBraille, Unicode
	// braille: a capital or number sign), "" for none: TextInfoRegion
	// shows it before the selection or cursor between INPUT_START_IND (⣏)
	// and INPUT_END_IND (" ⣹"), the cursor after it.
	Untranslated string
	// UntranslatedCursor is the braille input's cursor in Untranslated
	// (untranslatedCursorPos, in cells, clamped to them): the display's
	// cursor is under the cell after that many.
	UntranslatedCursor int
	// Offs, when set, is a line with its control fields' braille in it (a
	// rich text editor's, TextInfoRegion._addTextWithFields over Chromium's
	// compound text: NVDABrailleFieldStart, NVDABrailleClickable,
	// NVDABrailleFieldEnd, as browse mode's line has them): each rune of
	// Line's offset in the line's content (a field's text that of its
	// content's start, its end text that of its content's last character,
	// _addFieldText's contentPos), and Content whether the rune is content.
	// Cursor, SelStart and SelEnd stay offsets in the content, which
	// NVDABrailleCaretColumns takes to Line's cells.
	Offs    []int
	Content []bool
}

// NVDABrailleCaretColumns is where in c's Line (its cells, the blank cell
// after them at len(Line)) the cursor (-1 for none), the selection (start
// and end, the end exclusive; equal for none) and braille input's
// untranslated cells go. Without Offs they are c's own. With them, as
// TextInfoRegion.update reads the reading unit in three chunks (before the
// selection or cursor, the selection, after it), a cell going with the
// chunk its content offset is in: the cursor on the first content at or
// after the caret (shouldMoveCursorToFirstContent), or where the chunk
// after it starts when only field text follows or the caret is on a space
// a field's blank cell stands in for; a line ending in field
// text has no blank cell after it, so the cursor stays on its last cell.
// The selection runs from its first content cell to its last (field text
// before or after it outside it), and on to the cell after when it goes
// on past the line's end. The untranslated braille goes where the chunk
// before the cursor ends.
func NVDABrailleCaretColumns(c NVDABrailleCaret) (cursor, selStart, selEnd, input int) {
	line := []rune(c.Line)
	if len(c.Offs) == 0 || len(c.Offs) != len(line) || len(c.Content) != len(line) {
		return c.Cursor, c.SelStart, c.SelEnd, min(max(c.Cursor, 0), len(line))
	}
	n := len(line)
	// after is the first cell of the chunk from content offset off on.
	after := func(off int) int {
		for i, o := range c.Offs {
			if o >= off {
				return i
			}
		}
		return n
	}
	if c.SelStart < c.SelEnd {
		s0, s1 := -1, -1
		end := 0 // the content's length
		for i, o := range c.Offs {
			if !c.Content[i] {
				continue
			}
			end = max(end, o+1)
			if o >= c.SelStart && o < c.SelEnd {
				if s0 < 0 {
					s0 = i
				}
				s1 = i + 1
			}
		}
		if s0 < 0 {
			// Only the line's end (its line break) selected.
			s0 = after(c.SelStart)
			s1 = s0
		}
		if c.SelEnd > end {
			s1++
		}
		return -1, s0, s1, s0
	}
	if c.Cursor < 0 {
		return -1, 0, 0, 0
	}
	input = after(c.Cursor)
	cursor = input
	for i := input; i < n; i++ {
		if c.Content[i] {
			// On the caret's character; a caret on the space between two
			// pieces of text that a field's blank cell stands in for (which
			// has no cell of its own) stays where that chunk starts.
			if c.Offs[i] == c.Cursor {
				cursor = i
			}
			break
		}
	}
	if cursor >= n && !c.Content[n-1] {
		cursor = n - 1
	}
	return cursor, 0, 0, input
}

// The braille input indicators (braille/constants.py).
const (
	nvdaBrailleInputStart = "⣏"
	nvdaBrailleInputEnd   = " ⣹"
)

// NVDABrailleField is what NVDA's braille display shows for focus fe, an
// editable field, its caret c having moved or its text changed
// (BrailleHandler.handleCaretMove's pending caret update, the field's
// region updated): the field's properties (getPropertiesBraille, as
// NVDABrailleFocus has them) and its line at the caret, then, when a cell
// has a cursor or selection shape, a second row after a newline, one rune
// under each cell (a space for none, trailing ones left out): ⣀ (dots
// 7-8) under the caret's cell, or under each selected cell. In loc under
// settings s (nil for NVDA's defaults).
func NVDABrailleField(loc *nvdalocale.Locale, s *NVDASettings, fe *FocusedElement, c NVDABrailleCaret) string {
	text, _ := NVDABrailleFieldLayout(loc, s, fe, c)
	return text
}

// NVDABrailleFieldLayout is NVDABrailleField and textStart, the cell its
// line (the field's TextInfoRegion) starts at, after the context and the
// field's properties.
func NVDABrailleFieldLayout(loc *nvdalocale.Locale, s *NVDASettings, fe *FocusedElement, c NVDABrailleCaret) (out string, textStart int) {
	if fe == nil || fe.Ignored {
		return "", 0
	}
	set := settingsOrDefaults(s)
	e := elementOf(fe)
	e.value, e.caret = c.Value, nil
	props := ""
	if c.First {
		props, _ = nvdaBrailleProperties(loc, set, e, roleOfNVDA(e))
	}
	// The cursor, the selection and the untranslated braille in the line's
	// cells (its control fields' text among them).
	var input int
	c.Cursor, c.SelStart, c.SelEnd, input = NVDABrailleCaretColumns(c)
	// Field text after the input is separated from it by a blank cell
	// (_addFieldText, separate, with text before it).
	fieldAfter := len(c.Offs) > 0 && input < len(c.Content) && !c.Content[input]
	if m := NVDABrailleParagraphMarker(loc, set); m != "" {
		// getFormatFieldBraille at the reading unit's start: the marker
		// and a blank cell, mapped to the content's start, before the
		// text; the cursor and the selection move past them.
		shift := utf8.RuneCountInString(m) + 1
		c.Line = m + " " + c.Line
		input += shift
		if c.Cursor >= 0 {
			c.Cursor += shift
		}
		if c.SelStart < c.SelEnd {
			c.SelStart, c.SelEnd = c.SelStart+shift, c.SelEnd+shift
		}
	}
	if c.Untranslated != "" && c.SelStart >= c.SelEnd && c.Cursor >= 0 {
		// _addFieldText(INPUT_START_IND + text + INPUT_END_IND, separate=False)
		// after the chunk before the cursor; brailleCursorPos after the
		// untranslated cells.
		r := []rune(c.Line)
		at := min(input, len(r))
		sep := ""
		if fieldAfter {
			sep = " "
		}
		c.Line = string(r[:at]) + nvdaBrailleInputStart + c.Untranslated + nvdaBrailleInputEnd + sep + string(r[at:])
		c.Cursor = at + len([]rune(nvdaBrailleInputStart)) + min(max(c.UntranslatedCursor, 0), len([]rune(c.Untranslated)))
	}
	line := []rune(c.Line)
	text := strings.TrimRight(c.Line, " \t")
	base := 0
	if c.First && c.Context != "" {
		props = strings.TrimSpace(c.Context + " " + props)
	}
	if props != "" {
		base = len([]rune(props)) + 1
		text = strings.TrimRight(props+" "+c.Line, " \t")
	}
	// A line's leading blanks stay as cells (TextInfoRegion.update strips
	// only its line ending).
	col := func(i int) int { return base + i }
	var marks []rune
	mark := func(at int, shape rune) {
		for len(marks) <= at {
			marks = append(marks, ' ')
		}
		marks[at] = 0x2800 + shape
	}
	if c.SelStart < c.SelEnd {
		if NVDABrailleShowsSelection(set) {
			for i := c.SelStart; i < min(c.SelEnd, len(line)+1); i++ {
				mark(col(i), nvdaBrailleSelectionShape)
			}
		}
	} else if shape, ok := NVDABrailleCursorShapeOf(s, false); c.Cursor >= 0 && ok {
		mark(col(min(c.Cursor, len(line))), shape-0x2800)
	}
	if len(marks) == 0 {
		return text, base
	}
	return text + "\n" + strings.TrimRight(string(marks), " "), base
}

// NVDABrailleCellsOf is the cells of an NVDA braille announcement's Text
// (NVDABrailleField), without the row of cursor and selection shapes under
// them.
func NVDABrailleCellsOf(text string) string {
	cells, _, _ := strings.Cut(text, "\n")
	return cells
}

// NVDA's braille display's width and window (braille/buffers.py,
// brailleHandler.py), with NVDA's defaults: a display of
// NVDABrailleDefaultCells cells (brailleViewer.defaultCellCount, the
// simulated display having no driver of its own to give another), one row;
// braille.textWrap is NVDASettings.BrailleTextWrap (NVDABrailleWindowEnd).
// A buffer is written as an announcement's Text is: its cells, one rune
// each (a blank cell a space), then, when a cell has a cursor or selection
// shape, a newline and a row of them, one rune under each cell
// (NVDABrailleField).
const (
	// NVDABrailleDefaultCells is brailleViewer.defaultCellCount
	// (configSpec.py: "Devices with 40 cells are quite common").
	NVDABrailleDefaultCells = 40
	// NVDABrailleMinCells and NVDABrailleMaxCells are its range there.
	NVDABrailleMinCells = 20
	NVDABrailleMaxCells = 160
	// nvdaBrailleContinuationShape is CONTINUATION_SHAPE (0xC0, dots 7-8):
	// the cell after a window that cut a word (with At word boundaries
	// only where no space let it break; At word or syllable boundaries
	// after a syllable too; Show mark when words are cut).
	nvdaBrailleContinuationShape = 0xC0
)

// NVDABrailleDisplaySize is a display of n cells' size: n, or
// NVDABrailleDefaultCells for 0.
func NVDABrailleDisplaySize(n int) int {
	if n <= 0 {
		return NVDABrailleDefaultCells
	}
	return n
}

// NVDABrailleCursorShape is the cursor's shape as a braille pattern with
// NVDA's defaults (_displayWithCursor, showCursor on): cursorShapeFocus (⣀,
// dots 7-8) with braille tethered to focus, cursorShapeReview (⢀, dot 8)
// with it tethered to review (review set).
func NVDABrailleCursorShape(review bool) rune {
	shape, _ := NVDABrailleCursorShapeOf(nil, review)
	return shape
}

// NVDABrailleCursorShapeOf is the cursor's shape as a braille pattern under
// settings s (nil for NVDA's defaults): BrailleCursorShapeFocus with
// braille tethered to focus, BrailleCursorShapeReview with it tethered to
// review (review set); ok is false with BrailleShowCursor off, no cursor
// shown (_updateDisplay's _cursorBlinkUp).
func NVDABrailleCursorShapeOf(s *NVDASettings, review bool) (shape rune, ok bool) {
	set := settingsOrDefaults(s)
	if review {
		return 0x2800 + rune(NVDABrailleCursorShapeReviewOf(set)), set.BrailleShowCursor
	}
	return 0x2800 + rune(NVDABrailleCursorShapeFocusOf(set)), set.BrailleShowCursor
}

// NVDABrailleParagraphMarker is the paragraph start marker NVDA's braille
// shows before each reading unit under s, in loc (getParagraphStartMarker):
// "" unless BrailleReadByParagraph is on; the pilcrow translated
// (pgettext("paragraphMarker", "¶")).
func NVDABrailleParagraphMarker(loc *nvdalocale.Locale, s NVDASettings) string {
	if !s.BrailleReadByParagraph {
		return ""
	}
	if s.BrailleParagraphStartMarker == "¶" {
		return nvdalocale.T(loc, "paragraphMarker", "¶")
	}
	return s.BrailleParagraphStartMarker
}

// The formatting tags' delimiters (braille/formatting.py's
// FormatTagDelimiter), shapes NVDA doesn't translate.
const (
	nvdaFormatTagStart = "⣋"
	nvdaFormatTagEnd   = "⣙"
)

// nvdaFormattingMarkers are braille/formatting.py's
// fontAttributeFormattingMarkers in its order: each attribute's start and
// end marker (pgettext context "braille formatting symbol"), whether f has
// the attribute, and whether its marker is reported under s
// (FormattingMarker.shouldBeUsed: the spelling and grammar errors' with
// reportSpellingErrors2's braille bit, the others with
// fontAttributeReporting's).
var nvdaFormattingMarkers = []struct {
	start, end string
	spelling   bool
	has        func(f TextFormat) bool
}{
	{"⠃", "⡃", false, func(f TextFormat) bool { return f.Bold }},         // bold: "b", "b" plus dot 7
	{"⠊", "⡊", false, func(f TextFormat) bool { return f.Italic }},       // italic: "i"
	{"⠥", "⡥", false, func(f TextFormat) bool { return f.Underline }},    // underline: "u"
	{"⠎", "⡎", false, func(f TextFormat) bool { return f.Strike }},       // strikethrough: "s"
	{"⠑", "⡑", true, func(f TextFormat) bool { return f.SpellingError }}, // invalid-spelling: "e"
	{"⠛", "⡛", true, func(f TextFormat) bool { return f.GrammarError }},  // invalid-grammar: "g"
}

// NVDABrailleFormattingTags is the formatting tags NVDA's braille shows,
// in loc under s, where text formatted f follows text formatted old (nil
// for none: the field cache empty), as getFormatFieldBraille adds them to
// a format field's braille with braille.fontFormattingDisplay Tags
// (_getFormattingTags): for each marker reported (in
// fontAttributeFormattingMarkers' order: bold, italic, underline,
// strikethrough, spelling error, grammar error), its start marker where
// the attribute starts, its end marker where it ends
// (_appendFormattingMarker), all of them between one pair of delimiters
// (FormatTagDelimiter), "⣋⠃⠊⣙". "" with no change, or with another
// formatting display (NVDABrailleFontFormattingDisplayOf).
func NVDABrailleFormattingTags(loc *nvdalocale.Locale, s NVDASettings, old *TextFormat, f TextFormat) string {
	if NVDABrailleFontFormattingDisplayOf(s) != NVDAFontFormattingTags {
		return ""
	}
	fonts, spelling := NVDAFontAttributeReporting(s)&2 != 0, NVDASpellingErrorFlags(s)&4 != 0
	var b strings.Builder
	for _, m := range nvdaFormattingMarkers {
		if m.spelling && !spelling || !m.spelling && !fonts {
			continue
		}
		was := old != nil && m.has(*old)
		switch now := m.has(f); {
		case now && !was:
			b.WriteString(nvdalocale.T(loc, "braille formatting symbol", m.start))
		case was && !now:
			b.WriteString(nvdalocale.T(loc, "braille formatting symbol", m.end))
		}
	}
	if b.Len() == 0 {
		return ""
	}
	return nvdaFormatTagStart + b.String() + nvdaFormatTagEnd
}

// NVDABrailleFormatCache is an object's _brailleFormatFieldAttributesCache
// (TextInfoRegion._addTextWithFields): the format field braille last
// rendered of its text, which the formatting tags are worked out against.
// NVDA keeps it on the object (the browse mode document, a focused field)
// across lines and region updates, so the line after a bold run starts
// with bold's end tag, even shown again. The zero value is empty.
type NVDABrailleFormatCache struct {
	Last TextFormat
	Seen bool
}

// Tags is NVDABrailleFormattingTags for text formatted f after the format
// cached in c, which moves on to f (getFormatFieldBraille's
// fieldCache.update, whatever the formatting display). A nil c is empty
// and stays so.
func (c *NVDABrailleFormatCache) Tags(loc *nvdalocale.Locale, s NVDASettings, f TextFormat) string {
	if c == nil {
		return NVDABrailleFormattingTags(loc, s, nil, f)
	}
	var old *TextFormat
	if c.Seen {
		old = &c.Last
	}
	out := NVDABrailleFormattingTags(loc, s, old, f)
	c.Last, c.Seen = f, true
	return out
}

// NVDABrailleTaggedLine is a focused plain text field's line (an <input>'s
// or <textarea>'s, its formats each rune's) as TextInfoRegion's
// _addTextWithFields builds it from its runs of formatting, cache c being
// the field's: each run's formatting tags (c.Tags), field text mapped to
// the run's start (_addFieldText, after a blank cell when text comes
// before it), a blank cell between them and the run's text (_endsWithField),
// the text as it is. offs is each cell's offset in line, content whether it
// is the line's text, as NVDABrailleCaret's Offs and Content take them; ok
// is unset, and line left as it is, when no tag was added.
func NVDABrailleTaggedLine(loc *nvdalocale.Locale, s NVDASettings, line string, formats []TextFormat, c *NVDABrailleFormatCache) (text string, offs []int, content []bool, ok bool) {
	r := []rune(line)
	if len(r) == 0 || len(formats) != len(r) {
		return line, nil, nil, false
	}
	var b []rune
	add := func(t string, off int, isContent bool) {
		for i, ch := range []rune(t) {
			b = append(b, ch)
			if isContent {
				offs, content = append(offs, off+i), append(content, true)
			} else {
				offs, content = append(offs, off), append(content, false)
			}
		}
	}
	for start := 0; start < len(r); {
		end := start + 1
		for end < len(r) && formats[end] == formats[start] {
			end++
		}
		if tag := c.Tags(loc, s, formats[start]); tag != "" {
			if len(b) > 0 {
				add(" ", start, false)
			}
			add(tag, start, false)
			add(" ", start, false) // the blank cell before the run's text
			ok = true
		}
		add(string(r[start:end]), start, true)
		start = end
	}
	if !ok {
		return line, nil, nil, false
	}
	return string(b), offs, content, true
}

// nvdaBrailleRows is buffer text's cells and its row of shapes, the cells
// taken on with blank ones as far as the shapes go (TextInfoRegion's blank
// cell after its text, which the text leaves out).
func nvdaBrailleRows(text string) (cells, marks []rune) {
	c, m, _ := strings.Cut(text, "\n")
	cells, marks = []rune(c), []rune(m)
	for len(cells) < len(marks) {
		cells = append(cells, ' ')
	}
	return cells, marks
}

// NVDABrailleLength is how many cells buffer text has.
func NVDABrailleLength(text string) int {
	cells, _ := nvdaBrailleRows(text)
	return len(cells)
}

// NVDABrailleDefaultLanguage is the language NVDA's braille regions have
// where nothing gives them another (Region._getDefaultRegionLanguage: the
// braille table's, else NVDA's), with NVDA's defaults: English NVDA's
// automatic table, Unified English Braille grade 1 (en-ueb-g1.ctb, whose
// liblouis metadata says "#+language:en"), so "en", which Pyphen
// hyphenates with its British English patterns (NVDABrailleWindowEndIn).
const NVDABrailleDefaultLanguage = "en"

// NVDABrailleBuffer is what NVDABrailleWindowEndIn knows of a braille
// buffer beyond its text's cells. The zero value is a buffer of the text
// alone, all of it in NVDABrailleDefaultLanguage.
type NVDABrailleBuffer struct {
	// Lang is the language of the text at a cell of the buffer
	// (_getLanguageAtBufferPos: its region's _getLanguageAtPos), in NVDA's
	// language code form ("en_US", "de"); nil for
	// NVDABrailleDefaultLanguage everywhere.
	Lang func(cell int) string
	// End is the buffer's length in cells when it goes on past the text
	// with blank cells (a TextInfoRegion's blank cell after its text,
	// which the text leaves out); at most the text's length for none.
	End int
}

// NVDABrailleWindowEnd is NVDABrailleWindowEndIn for buffer text alone
// (a zero NVDABrailleBuffer).
func NVDABrailleWindowEnd(text string, start, size int, wrap NVDABrailleTextWrap) (end int, continued bool) {
	return NVDABrailleWindowEndIn(text, start, size, wrap, NVDABrailleBuffer{})
}

// NVDABrailleWindowEndIn is where the window of buffer text (in buffer b)
// starting at cell start ends (excluded) on a display of size cells under
// braille.textWrap wrap ("" or Default as At word boundaries), and whether
// a continuation mark follows it (_calculateWindowRowBufferOffsets, one
// row): size cells on, fewer at the buffer's end. Then, by wrap:
//   - Off (NONE): there, no mark;
//   - Show mark when words are cut (MARK_WORD_CUTS): a cell early when
//     a word is cut there (_isMidWordCut: the cells either side of the cut
//     not blank), CONTINUATION_SHAPE in its last cell;
//   - At word boundaries: after the last blank cell up to the one past the
//     window (rindex(cells, 0, start, end + 1)), and with none a word
//     longer than the display cut a cell early, CONTINUATION_SHAPE in its
//     last cell;
//   - At word or syllable boundaries: as At word boundaries, and when that
//     ends the window before the display's edge, the word it would end
//     before (from there to the next blank cell, punctuation and all:
//     bufferPositionsToRawText) is split at its last hyphenation point
//     still before the edge, CONTINUATION_SHAPE after it
//     (textUtils.hyphenation.getHyphenPositions with the language at the
//     word's start, b.Lang: Pyphen's positions, package hyphenation). With
//     no blank cell after the edge in the buffer (the index call's
//     ValueError), no point before the edge, or no dictionary for the
//     language (Pyphen's other than English aren't embedded here, so text
//     in another language wraps at words where NVDA may hyphenate it), it
//     stays at the word boundary.
func NVDABrailleWindowEndIn(text string, start, size int, wrap NVDABrailleTextWrap, b NVDABrailleBuffer) (end int, continued bool) {
	cells, _ := nvdaBrailleRows(text)
	n := len(cells)
	start = max(0, min(start, n))
	end = start + size
	if end > n {
		return n, false
	}
	// _isMidWordCut: never at the buffer's end.
	midWordCut := func() bool { return end < n && end > start+1 && cells[end-1] != ' ' && cells[end] != ' ' }
	mode := NVDABrailleTextWrapOf(NVDASettings{BrailleTextWrap: wrap})
	switch mode {
	case NVDABrailleTextWrapNone:
		return end, false
	case NVDABrailleTextWrapMarkWordCuts:
		if midWordCut() {
			return end - 1, true
		}
		return end, false
	}
	if end == n {
		// rindex reads cells[end] first: IndexError, and no mid-word cut at
		// the buffer's end.
		return end, false
	}
	for k := end; k >= start; k-- {
		if cells[k] == ' ' {
			if k < end {
				if mode == NVDABrailleTextWrapSyllableBoundaries {
					return nvdaBrailleSyllableEnd(cells, k+1, end, b)
				}
				return k + 1, false
			}
			return end, false
		}
	}
	if midWordCut() {
		return end - 1, true
	}
	return end, false
}

// nvdaBrailleSyllableEnd is At word or syllable boundaries' step after the
// word boundary: the window ending at cell end (after a blank cell) rather
// than at the display's edge oldEnd, the word from end split at its last
// hyphenation point before oldEnd, with the continuation mark; end, no
// mark, as it was otherwise (see NVDABrailleWindowEndIn).
func nvdaBrailleSyllableEnd(cells []rune, end, oldEnd int, b NVDABrailleBuffer) (int, bool) {
	// nextSpace = brailleCells.index(0, oldEnd, bufferEnd).
	next := -1
	for k := oldEnd; k < len(cells); k++ {
		if cells[k] == ' ' {
			next = k
			break
		}
	}
	if next < 0 {
		if b.End <= len(cells) {
			// ValueError: _isMidWordCut(end) is false just after a blank.
			return end, false
		}
		next = len(cells) // the buffer's blank cell after the text
	}
	lang := NVDABrailleDefaultLanguage
	if b.Lang != nil {
		lang = b.Lang(end)
	}
	// The simulation's cells are the raw text's characters, so
	// rawToBraillePos is the identity.
	pos := hyphenation.Positions(string(cells[end:next]), lang)
	for i := len(pos) - 1; i >= 0; i-- {
		if e := end + pos[i]; e < oldEnd {
			return e, true
		}
	}
	return end, false
}

// NVDABrailleWindowBack is the start of the window of buffer text that ends
// at cell end on a display of size cells, never before cell restrict (the
// region with focusToHardLeft), under braille.textWrap wrap
// (_set_windowEndPos): size cells back; with At word boundaries or At word
// or syllable boundaries (and Default), after the first block of blank
// cells from a cell before there, so as not to split a word.
func NVDABrailleWindowBack(text string, end, size, restrict int, wrap NVDABrailleTextWrap) int {
	cells, _ := nvdaBrailleRows(text)
	end = min(end, len(cells))
	start := end - size
	if start <= restrict {
		return restrict
	}
	if !NVDABrailleWrapsAtWords(wrap) {
		return start
	}
	for i := start - 1; i < end; i++ {
		if cells[i] != ' ' {
			continue
		}
		start = end - 1 // the loop running out: its last value
		for j := i; j < end; j++ {
			if cells[j] != ' ' {
				start = j
				break
			}
		}
		break
	}
	return start
}

// NVDABrailleWrapsAtWords reports whether braille.textWrap wrap ("" or
// Default as At word boundaries) breaks at word starts: At word boundaries
// and At word or syllable boundaries, not Off nor Show mark when words are
// cut, with which _set_windowEndPos scrolls back a display's width exactly
// and skips its paragraph start marker step.
func NVDABrailleWrapsAtWords(wrap NVDABrailleTextWrap) bool {
	switch NVDABrailleTextWrapOf(NVDASettings{BrailleTextWrap: wrap}) {
	case NVDABrailleTextWrapNone, NVDABrailleTextWrapMarkWordCuts:
		return false
	}
	return true
}

// NVDABrailleWindow is NVDABrailleWindowIn for buffer text alone (a zero
// NVDABrailleBuffer).
func NVDABrailleWindow(text string, start, size int, wrap NVDABrailleTextWrap) string {
	return NVDABrailleWindowIn(text, start, size, wrap, NVDABrailleBuffer{})
}

// NVDABrailleWindowIn is what the display of size cells shows of buffer
// text (in buffer b) from cell start under braille.textWrap wrap: the
// window's cells (NVDABrailleWindowEndIn), ⣀ (CONTINUATION_SHAPE) after
// them when a word is cut, and, when a cell in the window has a shape, the
// row of shapes under them; blank cells at the end left out.
func NVDABrailleWindowIn(text string, start, size int, wrap NVDABrailleTextWrap, b NVDABrailleBuffer) string {
	cells, marks := nvdaBrailleRows(text)
	start = max(0, min(start, len(cells)))
	end, continued := NVDABrailleWindowEndIn(text, start, size, wrap, b)
	shown := string(cells[start:end])
	if continued {
		shown += string(rune(0x2800 + nvdaBrailleContinuationShape))
	}
	shown = strings.TrimRight(shown, " ")
	var row string
	if start < len(marks) {
		row = strings.TrimRight(string(marks[start:min(end, len(marks))]), " ")
	}
	if row == "" {
		return shown
	}
	return shown + "\n" + row
}

// NVDABrailleWithCursor is buffer text with shape (NVDABrailleCursorShape)
// under cell at, its row of shapes taken on as far as at (other shapes
// kept), text as it is for at -1.
func NVDABrailleWithCursor(text string, at int, shape rune) string {
	if at < 0 {
		return text
	}
	c, m, _ := strings.Cut(text, "\n")
	marks := []rune(m)
	for len(marks) <= at {
		marks = append(marks, ' ')
	}
	marks[at] = shape
	return c + "\n" + strings.TrimRight(string(marks), " ")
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
		out = appendNonEmpty(out, description, currentNVDA(loc, f.Current), details)
		return strings.Join(out, " ")
	case cat == BrowseCell && f.Cell != nil:
		out = append(out, nvdaBrailleStates(loc, set, e, nvdaRole{})...)
		out = appendNonEmpty(out, description, details)
		c := nvdaCell(*f.Cell)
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
