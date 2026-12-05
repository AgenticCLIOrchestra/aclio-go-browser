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
// keyboard shortcut, position ("2 of 5") and level ("level 2"). Its words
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
// its role and states, current and details, but not its name, value,
// description, keyboard shortcut or position, which that reason leaves out
// (its text under the pointer follows), in loc under settings s.
func NVDAMouseObject(loc *nvdalocale.Locale, s *NVDASettings, obj *FocusedElement) []string {
	if obj == nil || obj.Ignored {
		return nil
	}
	e := elementOf(obj)
	r := roleOfNVDA(e)
	out := appendNonEmpty(nil, roleWordNVDA(loc, e, r))
	out = append(out, stateWordsNVDA(loc, e, r, false)...)
	out = appendNonEmpty(out, currentNVDA(loc, e.state.Current))
	return append(out, detailsNVDA(loc, e.state.Details)...)
}

// NVDAReportFocus is what NVDA says for cur on NVDA+Tab (globalCommands'
// reportCurrentFocus, speaking the focus object with OutputReason.QUERY): the
// focused element alone, without the ancestors focus entered, or its active
// descendant when it has one (the object NVDA treats as focused), with its
// role always spoken, in locale loc under settings s. A table cell's row
// and column are said as they are on focus, when they differ from the cell
// NVDA spoke last (cur.LastCell, when tracked). It is nil for nil or an
// ignored element.
func NVDAReportFocus(loc *nvdalocale.Locale, s *NVDASettings, cur *FocusedElement) []string {
	out, _ := reportFocusNVDA(loc, s, cur)
	return out
}

// NVDAReportFocusCellAfter is NVDA's last spoken table cell (_speechState)
// after NVDAReportFocus(loc, s, cur), from cur.LastCell.
func NVDAReportFocusCellAfter(s *NVDASettings, cur *FocusedElement) NVDATableCellState {
	_, st := reportFocusNVDA(nil, s, cur)
	return st
}

func reportFocusNVDA(loc *nvdalocale.Locale, s *NVDASettings, cur *FocusedElement) ([]string, NVDATableCellState) {
	if cur == nil || cur.Ignored {
		return nil, NVDATableCellState{}
	}
	set := settingsOrDefaults(s)
	st := cur.LastCell
	e := elementOf(cur)
	if ad := cur.ActiveDescendant; ad != nil {
		if d := descendantOf(ad); !d.ignored {
			e = d
		}
	}
	out := announceElementNVDAAs(loc, set, e, nil, true, &st)
	return out, st
}

// NVDAUtteranceList is AnnounceNVDA(loc, s, cur, prev) split into NVDA's
// separate utterances (speak calls), in order.
func NVDAUtteranceList(loc *nvdalocale.Locale, s *NVDASettings, cur, prev *FocusedElement) [][]string {
	return utterancesNVDA(loc, settingsOrDefaults(s), cur, prev)
}

// NVDAFocusCellAfter is the table cell NVDA spoke last (its _speechState's
// oldTableID, oldRowNumber, …) once it has said AnnounceNVDA(nil, s, cur,
// prev): the last cell said on the way (an ancestor cell focus entered,
// the element, its active descendant), else the one before
// (cur.LastCell, when tracked).
func NVDAFocusCellAfter(s *NVDASettings, cur, prev *FocusedElement) NVDATableCellState {
	_, st := utterancesCellNVDA(nil, settingsOrDefaults(s), cur, prev)
	return st
}

// NVDAFocusCancelsSpeech reports whether NVDA cancels all its speech as
// focus moves from prev to cur: focus entered a menu bar, a menu or a menu
// item (NVDAObject.event_focusEntered's speech.cancelSpeech for MENUBAR,
// POPUPMENU and MENUITEM), which says nothing itself.
func NVDAFocusCancelsSpeech(cur, prev *FocusedElement) bool {
	if cur == nil || cur.Ignored {
		return false
	}
	var entered []ContextItem
	switch {
	case prev == nil || cur.NodeID == 0 || cur.NodeID != prev.NodeID:
		var prevCtx []ContextItem
		if prev != nil {
			prevCtx = prev.Context
		}
		entered = enteredContextNVDA(cur.Context, prevCtx)
		if ad := cur.ActiveDescendant; ad != nil {
			entered = append(slices.Clone(entered), ad.Context...)
		}
	case cur.ActiveDescendant != nil:
		ad, pad := cur.ActiveDescendant, prev.ActiveDescendant
		if pad == nil || ad.NodeID == 0 || ad.NodeID != pad.NodeID {
			var wasCtx []ContextItem
			if pad != nil {
				wasCtx = pad.Context
			}
			entered = enteredContextNVDA(ad.Context, wasCtx)
		}
	}
	return slices.ContainsFunc(entered, func(c ContextItem) bool { return nvdaMenuRoles[c.Role] })
}

// nvdaMenuRoles are the ARIA roles of the focus ancestors NVDA says nothing
// for, cancelling its speech instead (event_focusEntered): a menu bar, a
// menu and a menu item (and its checkable kinds).
var nvdaMenuRoles = map[string]bool{"menubar": true, "menu": true, "menuitem": true, "menuitemcheckbox": true, "menuitemradio": true}

// enteredContextNVDA is enteredContext as NVDA tells its focus ancestors
// apart: two table cells differ by their place in their tables too.
func enteredContextNVDA(cur, prev []ContextItem) []ContextItem {
	i := 0
	for i < len(cur) && i < len(prev) && cur[i] == prev[i] {
		i++
	}
	return cur[i:]
}

// utterancesNVDA is AnnounceNVDA split into NVDA's speak calls, each
// non-empty.
func utterancesNVDA(loc *nvdalocale.Locale, s NVDASettings, cur, prev *FocusedElement) [][]string {
	out, _ := utterancesCellNVDA(loc, s, cur, prev)
	return out
}

// startCellNVDA is the table cell NVDA spoke last as it speaks cur, after
// prev: cur.LastCell when the session tracks it, else the last cell said
// speaking prev (from none).
func startCellNVDA(s NVDASettings, cur, prev *FocusedElement) NVDATableCellState {
	if cur.TrackCell || prev == nil || prev.Ignored {
		return cur.LastCell
	}
	var st NVDATableCellState
	say := func(ctx []ContextItem, e element) {
		for _, c := range ctx {
			contextNVDA(nil, s, c, &st)
		}
		announceElementNVDAAs(nil, s, e, nil, false, &st)
	}
	say(prev.Context, elementOf(prev))
	if ad := prev.ActiveDescendant; ad != nil {
		say(ad.Context, descendantOf(ad))
	}
	return st
}

// utterancesCellNVDA is utterancesNVDA with the table cell NVDA spoke last
// after them.
func utterancesCellNVDA(loc *nvdalocale.Locale, s NVDASettings, cur, prev *FocusedElement) ([][]string, NVDATableCellState) {
	if cur == nil || cur.Ignored {
		return nil, NVDATableCellState{}
	}
	st := startCellNVDA(s, cur, prev)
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
		for _, c := range enteredContextNVDA(cur.Context, prevCtx) {
			add(contextNVDA(loc, s, c, &st))
		}
		now := elementOf(cur)
		add(announceElementNVDA(loc, s, now, before, &st))
		if ad := cur.ActiveDescendant; ad != nil {
			for _, c := range ad.Context {
				add(contextNVDA(loc, s, c, &st))
			}
			add(announceElementNVDA(loc, s, descendantOf(ad), &now, &st))
		}
		return out, st
	}

	now, before := elementOf(cur), elementOf(prev)
	var changed []string
	if now.name != before.name {
		changed = appendNonEmpty(changed, now.name)
	}
	add(append(changed, changedItemsNVDA(loc, now, before)...))
	switch ad, pad := cur.ActiveDescendant, prev.ActiveDescendant; {
	case ad == nil:
	case pad == nil || ad.NodeID == 0 || ad.NodeID != pad.NodeID:
		// NVDA treats the active descendant as focused: the groups around it
		// it moved into are announced first, as focus ancestors entered.
		var was *element
		var wasCtx []ContextItem
		if pad != nil {
			b := descendantOf(pad)
			was, wasCtx = &b, pad.Context
		}
		for _, c := range enteredContextNVDA(ad.Context, wasCtx) {
			add(contextNVDA(loc, s, c, &st))
		}
		add(announceElementNVDA(loc, s, descendantOf(ad), was, &st))
	default:
		a, b := descendantOf(ad), descendantOf(pad)
		var items []string
		if a.name != b.name {
			items = appendNonEmpty(items, a.name)
		}
		add(append(items, changedItemsNVDA(loc, a, b)...))
	}
	return out, st
}

// contextNVDA is what NVDA says entering ancestor c under s, after the
// table cell st (moved on to c, when it is one): its name, role and
// description, and a table cell's row and column as they changed. An
// unnamed grouping is layout to NVDA, and the items it passes through
// (list items, rows, tree items) aren't announced as context, so it says
// nothing for them; a menu bar, menu or menu item cancels NVDA's speech
// instead (see NVDAFocusCancelsSpeech).
func contextNVDA(loc *nvdalocale.Locale, s NVDASettings, c ContextItem, st *NVDATableCellState) []string {
	r := nvdaRoles[c.Role]
	// Not presentable focus ancestors (isPresentableFocusAncestor: list
	// items and tree items, and in Chrome table rows).
	silent := []string{"LISTITEM", "TABLEROW", "TREEVIEWITEM"}
	// Layout to NVDA (NVDAObject.presentationType): an unnamed grouping or
	// frame, a landmark or region with reportLandmarks off, an unnamed
	// table with reportTables off, and an unnamed cell with reportTables or
	// reportTableCellCoords off.
	unnamed := c.Name == "" && c.Description == ""
	if r.label == "" || nvdaMenuRoles[c.Role] || slices.Contains(silent, r.kind) || ((r.kind == "GROUPING" || r.kind == "INTERNALFRAME") && c.Name == "") ||
		(!s.ReportLandmarks && (r.kind == "LANDMARK" || r.kind == "REGION" || (r.kind == "FORM" && c.Name != ""))) ||
		(!s.ReportTables && r.kind == "TABLE" && unnamed) ||
		(r.kind == "TABLECELL" && unnamed && (!s.ReportTables || !s.ReportTableCellCoords)) {
		return nil
	}
	description := c.Description
	if !s.ReportObjectDescriptions || description == c.Name {
		description = ""
	}
	var cell *BrowseTableCell
	if c.Cell != (BrowseTableCell{}) {
		cell = &c.Cell
	}
	withRow, withColumn := cellPropsNVDA(s, cell)
	out := appendNonEmpty(nil, c.Name)
	// Focus entered speaks as focus does: a cell's role is left out when it
	// has a name or a row or column number.
	if !(r.kind == "TABLECELL" && (c.Name != "" || withRow || withColumn)) {
		out = appendNonEmpty(out, roleLabelNVDA(loc, r))
	}
	out = appendNonEmpty(out, description)
	if cell != nil {
		var coords []string
		coords, *st = cellCoordsNVDA(loc, s, *cell, withRow, withColumn, *st)
		out = append(out, coords...)
	}
	return out
}

// cellPropsNVDA reports whether NVDA gives table cell c's row (rowNumber
// and rowSpan) and its column (columnNumber and columnSpan) to its speech
// under s (_objectSpeech_calculateAllowedProps): not with reportTables off,
// nor with reportTableCellCoords off unless reportTableHeaders says that
// axis's headers. Both are false for no cell.
func cellPropsNVDA(s NVDASettings, c *BrowseTableCell) (row, column bool) {
	if c == nil || !s.ReportTables {
		return false, false
	}
	h := s.ReportTableHeaders
	row = c.Row > 0 && (s.ReportTableCellCoords || h == NVDATableHeadersRowsAndColumns || h == NVDATableHeadersRows)
	column = c.Column > 0 && (s.ReportTableCellCoords || h == NVDATableHeadersRowsAndColumns || h == NVDATableHeadersColumns)
	return row, column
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

// announceElementNVDA is e announced on focus; st is the table cell NVDA
// spoke last, moved on to e when it is a cell (see announceElementNVDAAs).
func announceElementNVDA(loc *nvdalocale.Locale, s NVDASettings, e element, before *element, st *NVDATableCellState) []string {
	return announceElementNVDAAs(loc, s, e, before, false, st)
}

// announceElementNVDAAs is announceElementNVDA, for a query (NVDA's
// OutputReason.QUERY, as NVDA+Tab asks) when query is set: the role is then
// always spoken, even for the roles NVDA leaves unspoken on focus. The
// description, keyboard shortcut and position (index and level) are left
// out when s turns them off (getObjectPropertiesSpeech's allowProperties),
// and a description that is the name always is. A table cell's row and
// column follow its keyboard shortcut, each only when it differs from the
// cell NVDA spoke last (*st, moved on to e's; see cellCoordsNVDA), and
// with either its role isn't spoken on focus.
func announceElementNVDAAs(loc *nvdalocale.Locale, s NVDASettings, e element, before *element, query bool, st *NVDATableCellState) []string {
	if e.ignored {
		return nil
	}
	r := roleOfNVDA(e)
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
	withRow, withColumn := cellPropsNVDA(s, e.cell)
	if query || !slices.Contains(nvdaSilentRolesOnFocus, r.kind) || (e.name == "" && value == "" && !withRow && !withColumn) {
		out = appendNonEmpty(out, roleWordNVDA(loc, e, r))
	}
	out = appendNonEmpty(out, value)
	out = append(out, stateWordsNVDA(loc, e, r, false)...)
	// A description that is the name is left out (getObjectPropertiesSpeech:
	// "prevent duplicate speech due to description matching name").
	if s.ReportObjectDescriptions && e.description != e.name {
		out = appendNonEmpty(out, e.description)
	}
	if s.ReportKeyboardShortcuts {
		out = appendNonEmpty(out, deref(e.state.KeyShortcuts))
	}
	if e.cell != nil && st != nil {
		var coords []string
		coords, *st = cellCoordsNVDA(loc, s, *e.cell, withRow, withColumn, *st)
		out = append(out, coords...)
	}
	out = appendNonEmpty(out, currentNVDA(loc, e.state.Current))
	out = append(out, detailsNVDA(loc, e.state.Details)...)
	if s.ReportPositionInfo && setRoles[e.role] && e.posInSet > 0 && e.setSize > 0 {
		out = append(out, nvdalocale.TNamed(loc, "", "{number} of {total}",
			map[string]string{"number": strconv.Itoa(e.posInSet), "total": strconv.Itoa(e.setSize)}))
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
		// A plain field's first line indent before its line, as its text's
		// format is first read on focus (reportParagraphIndentation); a
		// query reads the field NVDA has read already, nothing new.
		if s.ReportParagraphIndentation && !query {
			out = appendNonEmpty(out, fieldIndentNVDA(loc, e))
		}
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

// fieldIndentNVDA is what NVDA says, in loc, of editable field e's first
// line indent as focus reads its line: "first line indent 0.50 inches",
// when it has one and the line has text (not its selection, nor a rich
// text editor's line, which the session reads with its format).
func fieldIndentNVDA(loc *nvdalocale.Locale, e element) string {
	c := e.caret
	if c == nil || c.Rich || c.Selected != "" || c.FirstLineIndentMM == 0 || strings.TrimSpace(c.Line) == "" {
		return ""
	}
	return firstLineIndent(loc, TextFormat{FirstLineIndentMM: c.FirstLineIndentMM})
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
func changedItemsNVDA(loc *nvdalocale.Locale, e, before element) []string {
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
	was := stateWordsNVDA(loc, before, roleOfNVDA(before), true)
	for _, s := range stateWordsNVDA(loc, e, r, true) {
		if !slices.Contains(was, s) {
			out = append(out, s)
		}
	}
	// A changed aria-current is reported (ia2Web's IA2AttributeChange); none
	// at all says nothing.
	if deref(e.state.Current) != deref(before.state.Current) {
		out = appendNonEmpty(out, currentNVDA(loc, e.state.Current))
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
// gained focus. The words are NVDA's state labels, in loc.
func stateWordsNVDA(loc *nvdalocale.Locale, e element, r nvdaRole, change bool) []string {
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
	// roles); a password field's protected and a multi-line field's multi
	// line states.
	if r.kind == "LINK" {
		if st.Visited {
			add(11, "visited")
		}
		if st.SamePage {
			add(51, "same page")
		}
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
