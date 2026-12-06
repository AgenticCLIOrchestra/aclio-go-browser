package preset

import (
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/agenticcliorchestra/aclio-go-browser/nvdalocale"
)

// NVDA's wording, from its own source (controlTypes role and state labels,
// processAndLabelStates, speech.getPropertiesSpeech) and from how Chrome
// exposes each ARIA role to it on Windows (MSAA / IA2 roles). NVDA has one
// English locale, so there is no British variant.

// nvdaRole is how NVDA sees an element's role: its kind (NVDA's role name,
// which its speech rules depend on) and the label it speaks.
type nvdaRole struct {
	kind  string
	label string
}

// nvdaRoles maps each ARIA role to NVDA's role, as Chrome exposes it. A role
// that isn't here has no label (generic, paragraph, …).
var nvdaRoles = map[string]nvdaRole{
	"alert": {"ALERT", "alert"}, "alertdialog": {"DIALOG", "dialog"},
	"application": {"APPLICATION", "application"}, "article": {"ARTICLE", "article"},
	"banner": {"LANDMARK", "banner landmark"}, "button": {"BUTTON", "button"},
	"blockquote": {"BLOCKQUOTE", "block quote"},
	"deletion":   {"DELETED_CONTENT", "deleted"}, "insertion": {"INSERTED_CONTENT", "inserted"},
	"cell": {"TABLECELL", "cell"}, "checkbox": {"CHECKBOX", "check box"},
	"columnheader": {"TABLECOLUMNHEADER", "column header"}, "combobox": {"COMBOBOX", "combo box"},
	"complementary": {"LANDMARK", "complementary landmark"},
	"contentinfo":   {"LANDMARK", "content info landmark"},
	"definition":    {"DEFINITION", "definition"}, "dialog": {"DIALOG", "dialog"},
	"document": {"DOCUMENT", "document"}, "feed": {"GROUPING", "grouping"},
	"figure": {"FIGURE", "figure"}, "form": {"FORM", "form"}, "grid": {"TABLE", "table"},
	"gridcell": {"TABLECELL", "cell"}, "group": {"GROUPING", "grouping"},
	"heading": {"HEADING", "heading"}, "image": {"GRAPHIC", "graphic"}, "img": {"GRAPHIC", "graphic"},
	"link": {"LINK", "link"}, "list": {"LIST", "list"}, "listbox": {"LIST", "list"},
	"listitem": {"LISTITEM", "list item"}, "log": {"GROUPING", "grouping"},
	"main": {"LANDMARK", "main landmark"}, "marquee": {"ANIMATION", "animation"},
	"math": {"MATH", "math"}, "menu": {"POPUPMENU", "menu"}, "menubar": {"MENUBAR", "menu bar"},
	"menuitem": {"MENUITEM", "menu item"}, "menuitemcheckbox": {"CHECKMENUITEM", "check menu item"},
	"menuitemradio": {"RADIOMENUITEM", "radio menu item"}, "meter": {"PROGRESSBAR", "progress bar"},
	"navigation": {"LANDMARK", "navigation landmark"}, "note": {"NOTE", "note"},
	"option": {"LISTITEM", "list item"}, "progressbar": {"PROGRESSBAR", "progress bar"},
	"radio": {"RADIOBUTTON", "radio button"}, "radiogroup": {"GROUPING", "grouping"},
	"region": {"REGION", "region"}, "row": {"TABLEROW", "row"},
	"rowheader": {"TABLEROWHEADER", "row header"}, "scrollbar": {"SCROLLBAR", "scroll bar"},
	"search": {"LANDMARK", "search landmark"}, "searchbox": {"EDITABLETEXT", "edit"},
	"separator": {"SEPARATOR", "separator"}, "slider": {"SLIDER", "slider"},
	"spinbutton": {"SPINBUTTON", "spin button"}, "status": {"STATUSBAR", "status bar"},
	"switch": {"SWITCH", "switch"}, "tab": {"TAB", "tab"}, "table": {"TABLE", "table"},
	"tablist": {"TABCONTROL", "tab control"}, "tabpanel": {"PROPERTYPAGE", "property page"},
	"textbox": {"EDITABLETEXT", "edit"}, "toolbar": {"TOOLBAR", "tool bar"},
	"tooltip": {"TOOLTIP", "tool tip"}, "tree": {"TREEVIEW", "tree view"},
	"treegrid": {"TREEVIEW", "tree view"}, "treeitem": {"TREEVIEWITEM", "tree view item"},
	// Not ARIA roles: an <iframe> (Chrome's IA2_ROLE_INTERNAL_FRAME) and the
	// document inside it, as the session names them in browse fields and
	// focus context.
	"iframe": {"INTERNALFRAME", "frame"}, "frameDocument": {"DOCUMENT", "document"},
	// <mark>: Chrome's IA2_ROLE_MARK, NVDA's MARKED_CONTENT.
	"mark": {"MARKED_CONTENT", "highlighted"},
}

// nvdaSilentRolesOnFocus are the roles NVDA doesn't speak on focus when the
// element has a name or a value; nvdaSilentValueRoles, those whose value it
// never speaks.
var (
	nvdaSilentRolesOnFocus = []string{"APPLICATION", "TABLECELL", "LISTITEM", "MENUITEM", "CHECKMENUITEM", "TREEVIEWITEM"}
	nvdaSilentValueRoles   = []string{"CHECKBOX", "RADIOBUTTON", "LINK", "MENUITEM"}
)

// roleOfNVDA is e's role as NVDA sees it in Chrome: a button with
// aria-pressed is a toggle button, one with a popup a menu button.
func roleOfNVDA(e element) nvdaRole {
	if e.role == "generic" && !e.state.Editable {
		// Chrome's IA2 roles for what has no ARIA role: a generic container
		// (a <div> or <span>) is an IA2_ROLE_SECTION, "section" to NVDA;
		// Chromium's internal roles map as its MSAA / IA2 roles do.
		switch e.chromeRole {
		case "":
			return nvdaRole{"SECTION", "section"}
		case "Video", "Audio":
			return nvdaRole{"GROUPING", "grouping"}
		case "Canvas":
			return nvdaRole{"CANVAS", "canvas"}
		case "Abbr":
			return nvdaRole{"TEXTFRAME", "text frame"}
		case "LabelText":
			return nvdaRole{"LABEL", "label"}
		case "EmbeddedObject", "PluginObject":
			return nvdaRole{"EMBEDDEDOBJECT", "embedded object"}
		case "Iframe":
			return nvdaRoles["iframe"]
		}
	}
	if e.role == "button" {
		switch {
		case e.state.Pressed != nil:
			return nvdaRole{"TOGGLEBUTTON", "toggle button"}
		case hasPopup(e):
			return nvdaRole{"MENUBUTTON", "menu button"}
		}
	}
	return nvdaRoles[e.role]
}

func hasPopup(e element) bool {
	return e.state.HasPopup != nil && *e.state.HasPopup != "" && *e.state.HasPopup != "false"
}

// AnnounceNVDA is Announce as NVDA says it in Chrome: the same events and the
// same rules about what is spoken when, in NVDA's wording and order, in
// locale loc (nil for NVDA's own English, as these docs give it), under
// settings s (nil for NVDA's defaults).
//
// Within an element, NVDA's order is name, role, value, states, description,
// keyboard shortcut, a table cell's place (its row's and column's headers
// and numbers, as they changed since the last cell NVDA spoke: see
// NVDATableCellAfter), position ("2 of 5") and level ("level 2"). Still
// focused, it says the changes NVDA's events speak: a new name that doesn't
// come from the contents, value, states, aria-current and description, and
// the states a focus ancestor gained. Its words
// differ from VoiceOver's: "edit", "check box", "not checked", "toggle button"
// and "pressed", "menu button" and "subMenu", "unavailable", "invalid entry",
// "main landmark", …. It doesn't speak the role of a named list item, menu
// item or tree item, says "not selected" for one that isn't selected, and
// leaves out unnamed groupings it passes through.
func AnnounceNVDA(loc *nvdalocale.Locale, s *NVDASettings, cur, prev *FocusedElement) []string {
	out := []string{}
	for _, u := range utterancesNVDA(loc, settingsOrDefaults(s), cur, prev) {
		out = append(out, u...)
	}
	return out
}

// NVDAUtterances is how many separate utterances (NVDA speak calls) make up
// AnnounceNVDA(loc, s, cur, prev): one for each ancestor focus enters
// (NVDA's focusEntered event), one for the element (gainFocus, or the
// change), and one for its active descendant. In beeps speech mode, NVDA
// beeps once for each.
func NVDAUtterances(s *NVDASettings, cur, prev *FocusedElement) int {
	return len(utterancesNVDA(nil, settingsOrDefaults(s), cur, prev))
}

// NVDAMouseObject is what NVDA says for obj as the mouse enters it, with
// reportObjectRoleOnMouseEnter on (speakObject with OutputReason.MOUSE):
// its role and states, an aria-description (with ReportAriaDescription),
// current and details (with ReportDetails), but not its name, value, other
// description, keyboard shortcut or position, which that reason leaves out
// (its text under the pointer follows), in loc under settings s.
func NVDAMouseObject(loc *nvdalocale.Locale, s *NVDASettings, obj *FocusedElement) []string {
	if obj == nil || obj.Ignored {
		return nil
	}
	set := settingsOrDefaults(s)
	e := elementOf(obj)
	r := roleOfNVDA(e)
	out := appendNonEmpty(nil, roleWordNVDA(loc, e, r))
	out = append(out, stateWordsNVDA(loc, set, e, r, false)...)
	// The description is left out, but an aria-description is still read
	// as an annotation (getObjectPropertiesSpeech's descriptionFrom).
	if set.ReportAriaDescription && e.state.DescriptionFromAria {
		out = appendNonEmpty(out, e.description)
	}
	out = appendNonEmpty(out, currentNVDA(loc, e.state.Current))
	return append(out, detailsOfNVDA(loc, set, e.state.Details)...)
}

// NVDAReportFocus is what NVDA says for cur on NVDA+Tab (globalCommands'
// reportCurrentFocus, speaking the focus object with OutputReason.QUERY): the
// focused element alone, without the ancestors focus entered, or its active
// descendant when it has one (the object NVDA treats as focused), with its
// role always spoken, in locale loc under settings s. It is nil for nil or
// an ignored element.
func NVDAReportFocus(loc *nvdalocale.Locale, s *NVDASettings, cur *FocusedElement) []string {
	if cur == nil || cur.Ignored {
		return nil
	}
	set := settingsOrDefaults(s)
	if ad := cur.ActiveDescendant; ad != nil {
		if d := descendantOf(ad); !d.ignored {
			return announceElementNVDAAs(loc, set, d, nil, true)
		}
	}
	return announceElementNVDAAs(loc, set, elementOf(cur), nil, true)
}

// NVDAUtteranceList is AnnounceNVDA(loc, s, cur, prev) split into NVDA's
// separate utterances (speak calls), in order.
func NVDAUtteranceList(loc *nvdalocale.Locale, s *NVDASettings, cur, prev *FocusedElement) [][]string {
	return utterancesNVDA(loc, settingsOrDefaults(s), cur, prev)
}

// utterancesNVDA is AnnounceNVDA split into NVDA's speak calls, each
// non-empty.
func utterancesNVDA(loc *nvdalocale.Locale, s NVDASettings, cur, prev *FocusedElement) [][]string {
	out, _, _ := speechNVDA(loc, s, cur, prev)
	return out
}

// NVDATableCellAfter is the table cell NVDA last spoke (speech's
// _speechState) once it has said AnnounceNVDA(loc, s, cur, prev): a focused
// table cell, or its active descendant, whose row or column it spoke
// (cur.LastTableCell, when cur.TrackTableCell, is the one before).
func NVDATableCellAfter(s *NVDASettings, cur, prev *FocusedElement) NVDATableCellState {
	_, st, _ := speechNVDA(nil, settingsOrDefaults(s), cur, prev)
	return st
}

// NVDAAncestorStates is which focus ancestors NVDA has had a state change
// for since focus last moved: event_stateChange stores the ancestor's
// _speakObjectPropertiesCache, which for a layout ancestor (never spoken
// as focus entered it) is empty until then. By depth from the innermost (1
// the innermost), in the focused element's context and in its active
// descendant's. An ancestor isn't told from another with the same role,
// name and description (two unnamed rows), so a focus move forgets them
// all.
type NVDAAncestorStates struct {
	Context, Descendant []int
}

// NVDAAncestorStatesAfter is which focus ancestors NVDA has had a state
// change for once it has said AnnounceNVDA(loc, s, cur, prev)
// (cur.LastAncestorStates, when cur.TrackAncestorStates, is the set
// before).
func NVDAAncestorStatesAfter(s *NVDASettings, cur, prev *FocusedElement) NVDAAncestorStates {
	_, _, st := speechNVDA(nil, settingsOrDefaults(s), cur, prev)
	return st
}

// cellStateBefore is the table cell NVDA last spoke before speaking cur
// after prev: cur.LastTableCell when tracked, else the cell it spoke for
// prev and its active descendant.
func cellStateBefore(s NVDASettings, cur, prev *FocusedElement) NVDATableCellState {
	if cur.TrackTableCell {
		return cur.LastTableCell
	}
	var st NVDATableCellState
	if prev == nil || prev.Ignored {
		return st
	}
	_, _, st = focusCellNVDA(nil, s, elementOf(prev), st)
	if ad := prev.ActiveDescendant; ad != nil {
		_, _, st = focusCellNVDA(nil, s, descendantOf(ad), st)
	}
	return st
}

// speechNVDA is utterancesNVDA, with the table cell NVDA last spoke after
// it (NVDATableCellAfter) and the focus ancestors it has had a state change
// for (NVDAAncestorStatesAfter).
func speechNVDA(loc *nvdalocale.Locale, s NVDASettings, cur, prev *FocusedElement) ([][]string, NVDATableCellState, NVDAAncestorStates) {
	if cur == nil {
		return nil, NVDATableCellState{}, NVDAAncestorStates{}
	}
	cell := cellStateBefore(s, cur, prev)
	var anc NVDAAncestorStates
	if cur.TrackAncestorStates {
		anc = cur.LastAncestorStates
	}
	if cur.Ignored {
		return nil, cell, anc
	}
	var out [][]string
	add := func(items []string) {
		if len(items) > 0 {
			out = append(out, items)
		}
	}
	if prev == nil || cur.NodeID == 0 || cur.NodeID != prev.NodeID {
		var prevCtx []ContextItem
		var before *element
		if prev != nil {
			prevCtx = prev.Context
			b := elementOf(prev)
			before = &b
		}
		for _, c := range enteredContext(cur.Context, prevCtx) {
			add(contextNVDA(loc, s, c))
		}
		now := elementOf(cur)
		add(announceElementNVDA(loc, s, now, before, &cell))
		if ad := cur.ActiveDescendant; ad != nil {
			for _, c := range ad.Context {
				add(contextNVDA(loc, s, c))
			}
			add(announceElementNVDA(loc, s, descendantOf(ad), &now, &cell))
		}
		return out, cell, NVDAAncestorStates{}
	}

	// A focus ancestor's state changing is spoken (event_stateChange on a
	// focus ancestor), outermost first.
	said, changed := ancestorStatesNVDA(loc, s, cur.Context, prev.Context, anc.Context)
	for _, items := range said {
		add(items)
	}
	anc.Context = changed
	now, before := elementOf(cur), elementOf(prev)
	add(append(nameChangeNVDA(now, before), changedItemsNVDA(loc, s, now, before)...))
	switch ad, pad := cur.ActiveDescendant, prev.ActiveDescendant; {
	case ad == nil:
		anc.Descendant = nil
	case pad == nil || ad.NodeID == 0 || ad.NodeID != pad.NodeID:
		anc.Descendant = nil
		// NVDA treats the active descendant as focused: the groups around it
		// it moved into are announced first, as focus ancestors entered.
		var was *element
		var wasCtx []ContextItem
		if pad != nil {
			b := descendantOf(pad)
			was, wasCtx = &b, pad.Context
		}
		for _, c := range enteredContext(ad.Context, wasCtx) {
			add(contextNVDA(loc, s, c))
		}
		add(announceElementNVDA(loc, s, descendantOf(ad), was, &cell))
	default:
		said, anc.Descendant = ancestorStatesNVDA(loc, s, ad.Context, pad.Context, anc.Descendant)
		for _, items := range said {
			add(items)
		}
		a, b := descendantOf(ad), descendantOf(pad)
		add(append(nameChangeNVDA(a, b), changedItemsNVDA(loc, s, a, b)...))
	}
	return out, cell, anc
}

// nameChangeNVDA is what NVDA says when e, still focused, has a name other
// than before's: the new name (event_nameChange), unless it comes from its
// contents, when Chromium fires no name change (only text inserted and
// removed), as for a button whose text goes from "Play" to "Pause".
func nameChangeNVDA(e, before element) []string {
	if e.ignored || e.name == before.name || e.nameFromContents {
		return nil
	}
	return appendNonEmpty(nil, e.name)
}

// ancestorStatesNVDA is what NVDA says when focus ancestors (cur, as they
// were in prev; the same element focused) change states: for each, the
// state words it gained, the negative ones included (event_stateChange,
// speaking its states with OutputReason.CHANGE), one utterance each,
// outermost first. They are matched from the innermost, by role. had is
// which of them (by depth from the innermost) NVDA has had a state change
// for since focus moved; it is given back with those changing now added.
func ancestorStatesNVDA(loc *nvdalocale.Locale, s NVDASettings, cur, prev []ContextItem, had []int) ([][]string, []int) {
	had = slices.Clone(had)
	// The words for a state that is off, which NVDA says only for a state
	// lost (never from an empty cache).
	var negatives []string
	for _, w := range []string{"not selected", "not pressed", "not checked", "off"} {
		negatives = append(negatives, nvdalocale.T(loc, "", w))
	}
	var out [][]string
	for i := 1; i <= len(cur) && i <= len(prev); i++ {
		c, p := cur[len(cur)-i], prev[len(prev)-i]
		if c.Role != p.Role {
			break
		}
		e, b := element{role: c.Role, state: c.State}, element{role: p.Role, state: p.State}
		// NVDA's change filter compares with the object's speech cache, which
		// is filled once the ancestor was spoken. A layout one (unnamed
		// grouping, row or cell; contextNVDA says nothing for it) isn't as
		// focus enters it, so its cache is empty until its first state change
		// stores it: NVDA then says all its current states, and no lost ones.
		// After that, it compares with the states it had.
		now, was := stateWordsNVDA(loc, s, e, roleOfNVDA(e), true), stateWordsNVDA(loc, s, b, roleOfNVDA(b), true)
		empty := !slices.Contains(had, i) && c.Name == "" && len(contextNVDA(loc, s, c)) == 0
		var gained []string
		for _, w := range now {
			if empty && !slices.Contains(negatives, w) || !empty && !slices.Contains(was, w) {
				gained = append(gained, w)
			}
		}
		if len(gained) > 0 {
			out = append(out, gained)
		}
		if !slices.Equal(now, was) && !slices.Contains(had, i) {
			had = append(had, i)
		}
	}
	slices.Reverse(out)
	return out, had
}

// contextNVDA is what NVDA says entering ancestor c under s: its name, role
// and description. An unnamed grouping is layout to NVDA, and the items it
// passes through (list items, rows, cells, tree items) aren't announced as
// context, so it says nothing for them.
func contextNVDA(loc *nvdalocale.Locale, s NVDASettings, c ContextItem) []string {
	r := nvdaRoles[c.Role]
	silent := []string{"LISTITEM", "TABLEROW", "TABLECELL", "TREEVIEWITEM"}
	// Layout to NVDA (NVDAObject.presentationType): an unnamed grouping or
	// frame, a landmark or region with reportLandmarks off, and an unnamed
	// table with reportTables off.
	if r.label == "" || slices.Contains(silent, r.kind) || ((r.kind == "GROUPING" || r.kind == "INTERNALFRAME") && c.Name == "") ||
		(!s.ReportLandmarks && (r.kind == "LANDMARK" || r.kind == "REGION" || (r.kind == "FORM" && c.Name != ""))) ||
		(!s.ReportTables && r.kind == "TABLE" && c.Name == "" && c.Description == "") {
		return nil
	}
	description := c.Description
	if !s.ReportObjectDescriptions && (!s.ReportAriaDescription || !c.DescriptionFromAria) {
		description = ""
	}
	return appendNonEmpty(nil, c.Name, roleLabelNVDA(loc, r), description)
}

// roleLabelNVDA is r's label in loc: NVDA's role label (controlTypes'
// displayString), a landmark's being its landmark word (aria's, "main")
// and "landmark", as speech puts them together.
func roleLabelNVDA(loc *nvdalocale.Locale, r nvdaRole) string {
	switch {
	case r.label == "":
		return ""
	case r.kind == "LANDMARK":
		word := strings.TrimSuffix(r.label, " landmark")
		return nvdalocale.T(loc, "aria", word) + " " + nvdalocale.T(loc, "", "landmark")
	case r.label == "tab":
		return nvdalocale.T(loc, "controlType", r.label)
	}
	return nvdalocale.T(loc, "", r.label)
}

// levelNVDA is NVDA's "level 2", in loc.
func levelNVDA(loc *nvdalocale.Locale, level int) string {
	return nvdalocale.TF(loc, "", "level %s", strconv.Itoa(level))
}

// announceElementNVDA is e announced in full, in NVDA's order, under s.
// before is the element announced just before, if any: a tree item's level
// is spoken first, and only when it differs from before's.
// treeLevelChanged reports whether tree or list item e's level differs
// from the one NVDA last said first (its oldTreeLevel, when tracked; else
// the element before's).
func treeLevelChanged(e element, before *element) bool {
	if e.trackLevel {
		return e.lastTreeLevel == nil || *e.lastTreeLevel != *e.state.Level
	}
	return before == nil || before.state.Level == nil || *before.state.Level != *e.state.Level
}

// NVDATreeLevelAfter is NVDA's oldTreeLevel after it speaks cur on focus
// (or its active descendant), from last: a tree or list item's level when
// NVDA said it first (it differed from last), else last.
func NVDATreeLevelAfter(s *NVDASettings, cur *FocusedElement, last *int) *int {
	if cur == nil || cur.Ignored || !settingsOrDefaults(s).ReportPositionInfo {
		return last
	}
	update := func(e element) {
		kind := roleOfNVDA(e).kind
		if e.state.Level != nil && (kind == "TREEVIEWITEM" || kind == "LISTITEM") && (last == nil || *last != *e.state.Level) {
			l := *e.state.Level
			last = &l
		}
	}
	update(elementOf(cur))
	if ad := cur.ActiveDescendant; ad != nil && !ad.Missing && !ad.Ignored {
		update(descendantOf(ad))
	}
	return last
}

// cell, when not nil, is the table cell NVDA last spoke, which a table
// cell's place is said after, and is updated.
func announceElementNVDA(loc *nvdalocale.Locale, s NVDASettings, e element, before *element, cell *NVDATableCellState) []string {
	return announceElementNVDAWith(loc, s, e, before, false, cell)
}

// announceElementNVDAAs is announceElementNVDA, for a query (NVDA's
// OutputReason.QUERY, as NVDA+Tab asks) when query is set: the role is then
// always spoken, even for the roles NVDA leaves unspoken on focus. The
// description, keyboard shortcut and position (index and level) are left
// out when s turns them off (getObjectPropertiesSpeech's allowProperties).
func announceElementNVDAAs(loc *nvdalocale.Locale, s NVDASettings, e element, before *element, query bool) []string {
	return announceElementNVDAWith(loc, s, e, before, query, nil)
}

// announceElementNVDAWith is announceElementNVDAAs, saying where a table
// cell is when cell is set (the table cell NVDA last spoke, then updated):
// its row's and column's headers and numbers, as they changed, after the
// description and keyboard shortcut (getPropertiesSpeech).
func announceElementNVDAWith(loc *nvdalocale.Locale, s NVDASettings, e element, before *element, query bool, cell *NVDATableCellState) []string {
	if e.ignored {
		return nil
	}
	r := roleOfNVDA(e)
	var place []string
	numbered := false
	if cell != nil {
		place, numbered, *cell = focusCellNVDA(loc, s, e, *cell)
	}
	var out []string
	// The level ("level 2": Chromium's hierarchical level, of a tree item,
	// a list item by the lists around it, a treegrid row, a heading) comes
	// last; a tree or list item's comes first instead when it differs from
	// the last one NVDA spoke (getPropertiesSpeech's oldTreeLevel, here
	// before's).
	levelLast := s.ReportPositionInfo && e.state.Level != nil
	if levelLast && (r.kind == "TREEVIEWITEM" || r.kind == "LISTITEM") && treeLevelChanged(e, before) {
		out = append(out, levelNVDA(loc, *e.state.Level))
		levelLast = false
	}
	out = appendNonEmpty(out, e.name)
	value := e.value
	// An editable field has navigable text: NVDA reads its text at the
	// caret after the rest instead of its value (getObjectSpeech's
	// shouldReportTextContent).
	navigable := editableNVDA(e, r)
	if slices.Contains(nvdaSilentValueRoles, r.kind) || value == e.name || navigable {
		value = ""
	}
	if query || !slices.Contains(nvdaSilentRolesOnFocus, r.kind) || (e.name == "" && value == "" && !numbered) {
		out = appendNonEmpty(out, roleWordNVDA(loc, e, r))
	}
	out = appendNonEmpty(out, value)
	out = append(out, stateWordsNVDA(loc, s, e, r, false)...)
	// An aria-description is read as an annotation even with descriptions
	// off (getObjectPropertiesSpeech's descriptionFrom, with
	// reportAriaDescription).
	if s.ReportObjectDescriptions || (s.ReportAriaDescription && e.state.DescriptionFromAria) {
		out = appendNonEmpty(out, e.description)
	}
	if s.ReportKeyboardShortcuts {
		out = appendNonEmpty(out, deref(e.state.KeyShortcuts))
	}
	out = append(out, place...)
	out = appendNonEmpty(out, currentNVDA(loc, e.state.Current))
	out = append(out, detailsOfNVDA(loc, s, e.state.Details)...)
	// Its position, Chromium's groupPosition, for any role, when it makes
	// sense (getPropertiesSpeech: 0 < indexInGroup <= similarItemsInGroup).
	if s.ReportPositionInfo && 0 < e.nvdaPosInSet && e.nvdaPosInSet <= e.nvdaSetSize {
		out = append(out, nvdalocale.TNamed(loc, "", "{number} of {total}",
			map[string]string{"number": strconv.Itoa(e.nvdaPosInSet), "total": strconv.Itoa(e.nvdaSetSize)}))
	}
	if levelLast {
		out = append(out, levelNVDA(loc, *e.state.Level))
	}
	if e.state.Invalid != nil {
		out = appendNonEmpty(out, deref(e.state.ErrorMessage))
	}
	// The placeholder only while the field is empty, after the rest
	// (speech's _getPlaceholderSpeechIfTextEmpty).
	if e.value == "" {
		out = appendNonEmpty(out, deref(e.state.Placeholder))
	}
	switch {
	case navigable && e.value != "":
		out = appendNonEmpty(out, caretTextNVDA(loc, e))
	case navigable:
		// Its empty line, after the placeholder (getTextInfoSpeech's blank).
		out = append(out, nvdalocale.T(loc, "", "blank"))
	}
	return out
}

// caretTextNVDA is what NVDA reads, in loc, of editable field e's text as
// focus lands on it (getObjectSpeech's text content): its selected text,
// "selected …" (getPreselectedTextSpeech; past 512 characters, how many),
// else the line at its caret ("blank" for an empty one). Not knowing the
// caret, its value's first line.
func caretTextNVDA(loc *nvdalocale.Locale, e element) string {
	c := FieldCaret{Line: strings.SplitN(e.value, "\n", 2)[0]}
	if e.caret != nil {
		c = *e.caret
	}
	if c.Rich && c.Selected == "" {
		return "" // a rich text editor's line, read with its fields by the session
	}
	if c.Selected != "" {
		text := c.Selected
		if n := utf8.RuneCountInString(text) - strings.Count(text, "\n"); n >= 512 {
			text = nvdalocale.TN(loc, "", "%d character", "%d characters", n, n)
		} else {
			text = strings.Join(strings.Fields(text), " ")
		}
		return nvdalocale.TF(loc, "", "selected %s", text)
	}
	if strings.TrimSpace(c.Line) == "" {
		return nvdalocale.T(loc, "", "blank")
	}
	return strings.TrimSpace(c.Line)
}

// editableNVDA reports whether NVDA treats e as editable text: an edit field
// or anything editable.
func editableNVDA(e element, r nvdaRole) bool {
	return r.kind == "EDITABLETEXT" || e.state.Editable
}

// NVDAEditable reports whether fe is an editable field NVDA echoes typing in
// and speaks the caret of (speech.isFocusEditable): editable and not read
// only.
func NVDAEditable(fe *FocusedElement) bool {
	if fe == nil || fe.Ignored {
		return false
	}
	e := elementOf(fe)
	return editableNVDA(e, roleOfNVDA(e)) && !fe.ReadOnly
}

// currentNVDA is NVDA's word for an aria-current value (controlTypes'
// IsCurrent): "current page", "current step", …, "current" for true, and ""
// for none, in loc.
func currentNVDA(loc *nvdalocale.Locale, c *string) string {
	switch v := deref(c); v {
	case "page", "step", "location", "date", "time":
		return nvdalocale.T(loc, "", "current "+v)
	case "true":
		return nvdalocale.T(loc, "", "current")
	}
	return ""
}

// detailsOfNVDA is detailsNVDA as NVDA speaks an object, under s: nothing
// with reportDetails off (_objectSpeech_calculateAllowedProps' hasDetails
// and detailsRoles). Its browse mode text speech (getControlFieldSpeech)
// doesn't check the setting, so it calls detailsNVDA.
func detailsOfNVDA(loc *nvdalocale.Locale, s NVDASettings, kinds []string) []string {
	if !s.ReportDetails {
		return nil
	}
	return detailsNVDA(loc, kinds)
}

// detailsNVDA is NVDA's "has …" for each kind of aria-details target
// (speech's hasDetails with Chrome's details-roles): "has comment", "has
// foot note" ("has %s" with the role's label), and "has details" for any
// other, once each, in loc.
func detailsNVDA(loc *nvdalocale.Locale, kinds []string) []string {
	var out []string
	for _, k := range []struct{ kind, role string }{{"comment", "comment"}, {"doc-footnote", "foot note"}, {"", ""}} {
		for _, d := range kinds {
			if d == k.kind || (k.kind == "" && d != "comment" && d != "doc-footnote") {
				if k.role == "" {
					out = append(out, nvdalocale.T(loc, "", "has details"))
				} else {
					out = append(out, nvdalocale.TF(loc, "", "has %s", nvdalocale.T(loc, "", k.role)))
				}
				break
			}
		}
	}
	return out
}

// roleWordNVDA is e's role as NVDA speaks it: its aria-roledescription if it
// has one, otherwise NVDA's label, in loc.
func roleWordNVDA(loc *nvdalocale.Locale, e element, r nvdaRole) string {
	if d := deref(e.state.RoleDescription); d != "" {
		return d
	}
	return roleLabelNVDA(loc, r)
}

// changedItemsNVDA is what NVDA says when e is still focused but has changed
// since before: its new value, then the state words it didn't have
// (including the negative ones, e.g. "not checked").
func changedItemsNVDA(loc *nvdalocale.Locale, s NVDASettings, e, before element) []string {
	if e.ignored {
		return nil
	}
	r := roleOfNVDA(e)
	var out []string
	// An editable field's value change isn't spoken
	// (EditableTextWithAutoSelectDetection): its typed characters are.
	if e.value != before.value && !slices.Contains(nvdaSilentValueRoles, r.kind) && !editableNVDA(e, r) {
		out = appendNonEmpty(out, e.value)
	}
	was := stateWordsNVDA(loc, s, before, roleOfNVDA(before), true)
	for _, w := range stateWordsNVDA(loc, s, e, r, true) {
		if !slices.Contains(was, w) {
			out = append(out, w)
		}
	}
	// A changed aria-current is reported (ia2Web's IA2AttributeChange); none
	// at all says nothing.
	if deref(e.state.Current) != deref(before.state.Current) {
		out = appendNonEmpty(out, currentNVDA(loc, e.state.Current))
	}
	// A changed description is spoken (event_descriptionChange, with
	// OutputReason.CHANGE, whatever reportObjectDescriptions says): Chromium
	// fires EVENT_OBJECT_DESCRIPTIONCHANGE. None at all says nothing.
	if e.description != before.description {
		out = appendNonEmpty(out, e.description)
	}
	return out
}

// nvdaState is one state word, with NVDA's State value, which orders them.
type nvdaState struct {
	order int
	word  string
}

// stateWordsNVDA are e's states as NVDA speaks them, ordered by NVDA's State
// values, following its processAndLabelStates. change is set when the
// element changed while focused (NVDA's OutputReason.CHANGE) rather than
// gained focus. The words are NVDA's state labels, in loc; set's
// reportLinkType and reportMultiSelect filter them.
func stateWordsNVDA(loc *nvdalocale.Locale, set NVDASettings, e element, r nvdaRole, change bool) []string {
	st := e.state
	var ss []nvdaState
	add := func(order int, word string) { ss = append(ss, nvdaState{order, word}) }
	if st.Disabled {
		add(0, "unavailable")
	}
	// An option with no aria-selected is selectable and not selected to NVDA
	// too (Chrome exposes every option as selectable).
	if st.Selected != nil || e.role == "option" {
		selected := st.Selected != nil && *st.Selected
		silentWhenSelected := []string{"LISTITEM", "TREEVIEWITEM", "MENUITEM", "TABLEROW", "CHECKBOX"}
		negativeWhenNot := []string{"LISTITEM", "TREEVIEWITEM", "TABLEROW", "TABLECELL", "TABLECOLUMNHEADER", "TABLEROWHEADER", "CHECKBOX"}
		switch {
		case selected && (change || !slices.Contains(silentWhenSelected, r.kind)):
			add(2, "selected")
		case !selected && slices.Contains(negativeWhenNot, r.kind):
			add(2, "not selected")
		}
	}
	// aria-busy: Chromium's STATE_SYSTEM_BUSY (not on a document with
	// content), NVDA's busy.
	if st.Busy && r.kind != "DOCUMENT" {
		add(3, "busy")
	}
	if r.kind == "TOGGLEBUTTON" {
		switch *st.Pressed {
		case "true":
			add(4, "pressed")
		case "mixed":
			add(45, "half pressed")
		default:
			add(4, "not pressed")
		}
	}
	// Chromium gives a checked state (and NVDA the CHECKABLE state) to any
	// element that can be checked, including tree items and options with
	// aria-checked, and NVDA speaks it on all of them, "not checked" too.
	if st.Checked != nil {
		switch c := *st.Checked; r.kind {
		case "SWITCH":
			if c == "true" {
				add(46, "on")
			} else {
				add(46, "off")
			}
		default:
			switch c {
			case "true":
				add(5, "checked")
			case "mixed":
				add(6, "half checked")
			default:
				add(5, "not checked")
			}
		}
	}
	if st.ReadOnly && (r.kind == "EDITABLETEXT" || r.kind == "CHECKBOX") {
		add(7, "read only")
	}
	popup := hasPopup(e) && r.kind != "COMBOBOX" && st.Autocomplete == nil
	if st.Expanded != nil && !(r.kind == "MENUITEM" && popup) {
		if *st.Expanded {
			add(8, "expanded")
		} else {
			add(9, "collapsed")
		}
	}
	if popup {
		switch *st.HasPopup {
		case "dialog":
			add(47, "opens dialog")
		case "grid":
			add(48, "opens grid")
		case "listbox":
			add(49, "opens list")
		case "tree":
			add(50, "opens tree")
		default:
			add(13, "subMenu")
		}
	}
	if st.Required {
		add(15, "required")
	}
	if st.Invalid != nil {
		add(17, "invalid entry")
	}
	if st.Autocomplete != nil {
		add(19, "has auto complete")
	}
	// A link's visited and same page states (NVDA drops both on other
	// roles; same page, its link type, also with reportLinkType off); a
	// password field's protected and a multi-line field's multi line
	// states.
	if r.kind == "LINK" {
		if st.Visited {
			add(11, "visited")
		}
		if st.SamePage && set.ReportLinkType {
			add(51, "same page")
		}
	}
	// Chromium's multiselectable (STATE_SYSTEM_MULTISELECTABLE), only with
	// reportMultiSelect and never on an item, row, cell or check box.
	if st.Multiselectable && set.ReportMultiSelect &&
		!slices.Contains([]string{"LISTITEM", "TREEVIEWITEM", "MENUITEM", "TABLEROW", "TABLECELL", "CHECKBOX"}, r.kind) {
		add(52, "multi-select")
	}
	if st.Protected {
		add(14, "protected")
	}
	// A header's sort order (Chromium's sort attribute, NVDA's SORTED states).
	if st.Sort != nil {
		switch *st.Sort {
		case "ascending":
			add(32, "sorted ascending")
		case "descending":
			add(33, "sorted descending")
		default:
			add(31, "sorted")
		}
	}
	if st.Multiline {
		add(20, "multi line")
	}
	slices.SortStableFunc(ss, func(a, b nvdaState) int { return a.order - b.order })
	out := make([]string, len(ss))
	for i, s := range ss {
		out[i] = nvdalocale.T(loc, "", s.word)
	}
	return out
}
