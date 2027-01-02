package preset

import (
	"fmt"
	"maps"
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
// that isn't here has no label (generic, none, …).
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
	// A <dd> (role="definition"): Chromium's ROLE_SYSTEM_GROUPING with no
	// IA2 role (MSAARole's kDefinition), a grouping to NVDA, an unnamed one
	// layout (Chrome exposes no DEFINITION: IAccessible/chromium.py).
	"definition": {"GROUPING", "grouping"}, "dialog": {"DIALOG", "dialog"},
	// A <thead>, <tbody> or <tfoot> (role="rowgroup"): Chromium's
	// ROLE_SYSTEM_GROUPING with no IA2 role (MSAARole's kRowGroup), a
	// grouping to NVDA, an unnamed one layout, like a definition.
	"rowgroup": {"GROUPING", "grouping"},
	"document": {"DOCUMENT", "document"}, "feed": {"GROUPING", "grouping"},
	"figure": {"FIGURE", "figure"}, "form": {"FORM", "form"}, "grid": {"TABLE", "table"},
	"gridcell": {"TABLECELL", "cell"}, "group": {"GROUPING", "grouping"},
	"heading": {"HEADING", "heading"}, "image": {"GRAPHIC", "graphic"}, "img": {"GRAPHIC", "graphic"},
	"link": {"LINK", "link"}, "list": {"LIST", "list"}, "listbox": {"LIST", "list"},
	"listitem": {"LISTITEM", "list item"}, "log": {"GROUPING", "grouping"},
	"main": {"LANDMARK", "main landmark"}, "marquee": {"ANIMATION", "animation"},
	"math": {"MATH", "math"}, "menu": {"POPUPMENU", "menu"}, "menubar": {"MENUBAR", "menu bar"},
	// A <p> (or role="paragraph"): Chrome's IA2_ROLE_PARAGRAPH, NVDA's
	// PARAGRAPH, said where NVDA speaks it as an object (focused, or the
	// navigator object with simple review mode off).
	"paragraph": {"PARAGRAPH", "paragraph"},
	"menuitem":  {"MENUITEM", "menu item"}, "menuitemcheckbox": {"CHECKMENUITEM", "check menu item"},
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
	// A treegrid is a table to NVDA: Chromium's ROLE_SYSTEM_OUTLINE with
	// xml-roles treegrid, which ia2Web's Treegrid overlay makes Role.TABLE
	// (and gecko_ia2's buffer ROLE_SYSTEM_TABLE, before anything else). Its
	// rows are tree view items (roleOfNVDA, treeGridRowNVDA).
	"treegrid": {"TABLE", "table"}, "treeitem": {"TREEVIEWITEM", "tree view item"},
	// Not ARIA roles: an <iframe> (Chrome's IA2_ROLE_INTERNAL_FRAME) and the
	// document inside it, as the session names them in browse fields and
	// focus context.
	"iframe": {"INTERNALFRAME", "frame"}, "frameDocument": {"DOCUMENT", "document"},
	// <mark>: Chrome's IA2_ROLE_MARK, NVDA's MARKED_CONTENT.
	"mark": {"MARKED_CONTENT", "highlighted"},
	// Chrome's ROLE_SYSTEM_CLOCK for a timer, its IA2_ROLE_COMMENT and
	// IA2_ROLE_SUGGESTION.
	"timer": {"CLOCK", "clock"}, "comment": {"COMMENT", "comment"}, "suggestion": {"SUGGESTION", "suggestion"},
	// Not ARIA roles: Chrome's own window objects above the page's document
	// (the session's object navigation), its top-level window and its
	// client view, Role.WINDOW and Role.PANE.
	"window": {"WINDOW", "window"}, "pane": {"PANE", "pane"},
	// A table's <caption>: Chromium's IA2_ROLE_CAPTION (ComputeIA2Role's
	// kCaption), NVDA's Role.CAPTION. A <figcaption> (Chromium's internal
	// Figcaption, also IA2_ROLE_CAPTION) is roleOfNVDA's.
	"caption": nvdaCaption,
	// WAI-ARIA Graphics, as Chromium exposes them on Windows (MSAARole in
	// ax_platform_node_win.cc, no IA2 role): a graphics-symbol is
	// ROLE_SYSTEM_GRAPHIC, a graphic (G finds it, the buffer renders its
	// name as content), a graphics-document ROLE_SYSTEM_DOCUMENT. A
	// graphics-object is ROLE_SYSTEM_PANE, layout, left out here.
	"graphics-symbol": {"GRAPHIC", "graphic"}, "graphics-document": {"DOCUMENT", "document"},
	// A <header> / <footer> scoped to an article, aside, main, nav or
	// section (or role="sectionheader" / "sectionfooter"): Chromium's
	// kSectionHeader / kSectionFooter, ROLE_SYSTEM_GROUPING with no IA2
	// role (ComputeIA2Role gives IA2_ROLE_SECTION only to kSection and
	// kSectionWithoutName), a grouping to NVDA, an unnamed one layout.
	"sectionheader": {"GROUPING", "grouping"}, "sectionfooter": {"GROUPING", "grouping"},
	// ARIA DPUB roles, as Chromium exposes them on Windows (MSAARole and
	// ComputeIA2Role in ax_platform_node_win.cc) and IAccessibleHandler
	// maps them. The link roles are ROLE_SYSTEM_LINK and linked (ui::IsLink).
	"doc-noteref": {"LINK", "link"}, "doc-backlink": {"LINK", "link"},
	"doc-biblioref": {"LINK", "link"}, "doc-glossref": {"LINK", "link"},
	// ROLE_SYSTEM_LISTITEM with no IA2 role.
	"doc-biblioentry": {"LISTITEM", "list item"}, "doc-endnote": {"LISTITEM", "list item"},
	// IA2_ROLE_FOOTNOTE (its MSAA role ROLE_SYSTEM_LISTITEM, but NVDA's
	// role, and its buffer's, are the IA2 role's).
	"doc-footnote":  {"FOOTNOTE", "foot note"},
	"doc-pagebreak": {"SEPARATOR", "separator"}, "doc-cover": {"GRAPHIC", "graphic"},
	"doc-subtitle": {"HEADING", "heading"},                           // IA2_ROLE_HEADING
	"doc-tip":      {"NOTE", "note"}, "doc-notice": {"NOTE", "note"}, // IA2_ROLE_NOTE
	"doc-pagefooter": {"FOOTER", "footer"}, "doc-pageheader": {"HEADER", "header"},
	// IA2_ROLE_LANDMARK, Role.LANDMARK with no landmark attribute: these
	// xml-roles aren't in aria.landmarkRoles (gecko_ia2's
	// _normalizeControlField, ia2Web's _get_landmark), so NVDA says
	// "landmark" alone (nvdaBareLandmark). doc-abstract, doc-colophon,
	// doc-credit, doc-dedication, doc-epigraph, doc-example, doc-pullquote
	// and doc-qna are IA2_ROLE_SECTION: layout, left out here as generic.
	"doc-acknowledgments": nvdaBareLandmark, "doc-afterword": nvdaBareLandmark,
	"doc-appendix": nvdaBareLandmark, "doc-bibliography": nvdaBareLandmark,
	"doc-chapter": nvdaBareLandmark, "doc-conclusion": nvdaBareLandmark,
	"doc-credits": nvdaBareLandmark, "doc-endnotes": nvdaBareLandmark,
	"doc-epilogue": nvdaBareLandmark, "doc-errata": nvdaBareLandmark,
	"doc-foreword": nvdaBareLandmark, "doc-glossary": nvdaBareLandmark,
	"doc-index": nvdaBareLandmark, "doc-introduction": nvdaBareLandmark,
	"doc-pagelist": nvdaBareLandmark, "doc-part": nvdaBareLandmark,
	"doc-preface": nvdaBareLandmark, "doc-prologue": nvdaBareLandmark,
	"doc-toc": nvdaBareLandmark,
}

// nvdaBareLandmark is Role.LANDMARK without a landmark attribute (an
// IA2_ROLE_LANDMARK whose xml-roles isn't one of aria.landmarkRoles), which
// NVDA speaks as its role alone, "landmark"; nvdaCaption is Role.CAPTION.
var (
	nvdaBareLandmark = nvdaRole{"LANDMARK", "landmark"}
	nvdaCaption      = nvdaRole{"CAPTION", "caption"}
)

// nvdaInputRoles are NVDA's roles for the inputs Chromium gives an internal
// role, which the session reports as a textbox or a button in its place
// (FocusedElement.ChromeRole): a date input's IA2_ROLE_DATE_EDITOR (type
// date, datetime-local, month or week), a time input's ROLE_SYSTEM_GROUPING
// (it has no IA2 role) and a colour input's IA2_ROLE_COLOR_CHOOSER.
var nvdaInputRoles = map[string]nvdaRole{
	"Date": {"DATEEDITOR", "date edit"}, "DateTime": {"DATEEDITOR", "date edit"},
	"InputTime": {"GROUPING", "grouping"}, "ColorWell": {"COLORCHOOSER", "color chooser"},
}

// behaviourKindNVDA is the role kind the session's NVDA behaviour is keyed
// on for e, whose role is r: r's, but a colour input's is a button's, the
// role the session reports for it. A date or time input keeps its own (a
// date editor, a grouping): Chrome's focus is on its Month / Day / Year
// (Hours / Minutes) spin buttons, which NVDA has as its focus
// (FocusedElement.NVDAFocus) and its buffer as fields of their own, so the
// input is neither an edit field nor in focus mode itself.
func behaviourKindNVDA(e element, r nvdaRole) string {
	if e.chromeRole == "ColorWell" {
		return "BUTTON"
	}
	return r.kind
}

// nvdaFocusOf is the object NVDA has as its focus for fe: the object
// Chromium's focus is on inside fe's user agent shadow tree
// (FocusedElement.NVDAFocus), with what the session tracks for fe's focus
// speech (the tree level, table cell and ancestor states NVDA last spoke)
// and fe's Unfocused; fe itself when there is none. The highlighted row of
// a popup Chrome draws for fe (FocusedElement.NVDAPopup) comes first: it is
// Chrome's focus while it is there.
func nvdaFocusOf(fe *FocusedElement) *FocusedElement {
	if fe == nil || fe.Ignored || (fe.NVDAFocus == nil && fe.NVDAPopup == nil) {
		return fe
	}
	src := fe.NVDAFocus
	if fe.NVDAPopup != nil {
		src = fe.NVDAPopup
	}
	in := *src
	in.NVDAFocus, in.NVDAPopup = nil, nil
	in.LastTreeLevel, in.TrackTreeLevel = fe.LastTreeLevel, fe.TrackTreeLevel
	in.LastTableCell, in.TrackTableCell = fe.LastTableCell, fe.TrackTableCell
	in.LastAncestorStates, in.TrackAncestorStates = fe.LastAncestorStates, fe.TrackAncestorStates
	in.Unfocused = fe.Unfocused
	return &in
}

// nvdaFocusPair is cur and prev as NVDA has them (nvdaFocusOf). Focus
// going from the element itself into its shadow tree (a <video> focused,
// then its play button) doesn't enter the element again: it was NVDA's
// focus, which api.setFocusObject counts among the old focus ancestors.
func nvdaFocusPair(cur, prev *FocusedElement) (*FocusedElement, *FocusedElement) {
	c, p := nvdaFocusOf(cur), nvdaFocusOf(prev)
	if c != cur && p == prev && prev != nil && !prev.Ignored && cur.NodeID != 0 && prev.NodeID == cur.NodeID && len(c.Context) > len(prev.Context) && c.Context[len(prev.Context)].Role == deref(prev.Role) {
		was := *prev
		was.Context = c.Context[:len(prev.Context)+1]
		p = &was
	}
	return c, p
}

// valueNVDA is the value NVDA reads for e: e's, but a colour input's (a
// ColorWell) is Chromium's GetValueForColorWell on Windows, percentages
// ("100% red 0% green 0% blue") from the input's #rrggbb, by integer
// division.
func valueNVDA(e element) string {
	if e.chromeRole != "ColorWell" || len(e.value) != 7 || e.value[0] != '#' {
		return e.value
	}
	c, err := strconv.ParseUint(e.value[1:], 16, 32)
	if err != nil {
		return e.value
	}
	return fmt.Sprintf("%d%% red %d%% green %d%% blue", (c>>16&255)*100/255, (c>>8&255)*100/255, (c&255)*100/255)
}

// nvdaSilentRolesOnFocus are the roles NVDA doesn't speak on focus when the
// element has a name or a value; nvdaSilentValueRoles, those whose value it
// never speaks (controlTypes' silentValuesForRoles: a busy indicator's "0",
// Chromium's get_accValue for it, among them).
var (
	nvdaSilentRolesOnFocus = []string{"PANE", "APPLICATION", "TABLECELL", "LISTITEM", "MENUITEM", "CHECKMENUITEM", "TREEVIEWITEM"}
	nvdaSilentValueRoles   = []string{"CHECKBOX", "RADIOBUTTON", "LINK", "MENUITEM", "APPLICATION", "BUSY_INDICATOR"}
)

// NVDA's roles for what Chromium exposes on Windows with a role of its own:
// an indeterminate progress bar (busyIndicatorNVDA), an image with a map
// (Chromium's IA2_ROLE_IMAGE_MAP, NVDA's Role.IMAGEMAP) and Chromium's
// IA2_ROLE_TEXT_FRAME (NVDA's TEXTFRAME).
var (
	nvdaBusyIndicator = nvdaRole{"BUSY_INDICATOR", "busy indicator"}
	nvdaImageMap      = nvdaRole{"IMAGEMAP", "image map"}
	nvdaTextFrame     = nvdaRole{"TEXTFRAME", "text frame"}
)

// busyIndicatorNVDA reports whether e is a busy indicator to NVDA: a
// progress bar (role="progressbar" or a <progress>; not a meter, another
// Chromium role) with no value text and no value, which Chromium gives
// STATE_SYSTEM_MIXED (MSAAState's kProgressIndicator case) and
// controlTypes.transformRoleStates makes Role.BUSY_INDICATOR, its state
// INDETERMINATE, which NVDA never speaks.
func busyIndicatorNVDA(e element) bool {
	return e.role == "progressbar" && e.value == "" && !e.valueText && deref(e.state.ValueText) == ""
}

// progressBarNVDA reports whether an element of NVDA role kind is a
// progress bar to NVDA's ProgressBar overlay, which is keyed on Chromium's
// ROLE_SYSTEM_PROGRESSBAR (IAccessible's findOverlayClasses): a progress
// bar or meter, or a busy indicator.
func progressBarNVDA(kind string) bool {
	return kind == "PROGRESSBAR" || kind == "BUSY_INDICATOR"
}

// roleOfNVDA is e's role as NVDA sees it in Chrome: a button with
// aria-pressed is a toggle button, one with a popup other than a dialog a
// menu button (popUpButtonNVDA); a date, time or colour input has the role
// Chromium gives it on Windows (nvdaInputRoles), not its ARIA stand-in's.
func roleOfNVDA(e element) nvdaRole {
	if r, ok := nvdaInputRoles[e.chromeRole]; ok {
		return r
	}
	// A <math>, which has no ARIA role: Chromium's MathMLMath is
	// ROLE_SYSTEM_EQUATION (ax_platform_node_win.cc), NVDA's Role.MATH.
	if e.chromeRole == "MathMLMath" {
		return nvdaRoles["math"]
	}
	// A <figcaption>, which has no ARIA role: Chromium's Figcaption is
	// IA2_ROLE_CAPTION, NVDA's Role.CAPTION.
	if e.chromeRole == "Figcaption" {
		return nvdaCaption
	}
	// A <dl>, which has no ARIA role: Chromium's DescriptionList is
	// ROLE_SYSTEM_LIST with no IA2 role (ax_platform_node_win.cc), NVDA's
	// Role.LIST, so L finds it and browse mode reads it as a list.
	if e.chromeRole == "DescriptionList" {
		return nvdaRoles["list"]
	}
	// role="math" on an <img> with no MathML: NVDA's Math object is a
	// graphic (ia2Web.Math._get_role, #16007: publishers setting role=math
	// on images with alt text).
	if e.role == "math" && e.state.MathGraphic {
		return nvdaRoles["image"]
	}
	if e.role == "generic" && (!e.state.Editable || e.focusable) {
		// Chrome's IA2 roles for what has no ARIA role: a generic container
		// (a <div> or <span>) is an IA2_ROLE_SECTION, "section" to NVDA;
		// Chromium's internal roles map as its MSAA / IA2 roles do. A
		// focusable one that is editable (a plain <div contenteditable>, the
		// editor itself) is one too (NVDA's test_i7562: "section  multi
		// line  editable  before"); the editable containers inside an
		// editor, which aren't focusable, keep no role.
		switch e.chromeRole {
		case "":
			return nvdaRole{"SECTION", "section"}
		case "Video", "Audio":
			return nvdaRole{"GROUPING", "grouping"}
		// A <canvas> is ROLE_SYSTEM_GRAPHIC, with IA2_ROLE_CANVAS over it
		// only with fallback content (ax_platform_node_win.cc's
		// kCanvasHasFallback), which IAccessibleHandler takes first: a
		// canvas then, a graphic without.
		case "Canvas":
			if e.state.CanvasFallback {
				return nvdaRole{"CANVAS", "canvas"}
			}
			return nvdaRoles["image"]
		case "Abbr":
			return nvdaTextFrame
		case "LabelText":
			return nvdaRole{"LABEL", "label"}
		case "EmbeddedObject", "PluginObject":
			return nvdaRole{"EMBEDDEDOBJECT", "embedded object"}
		case "Iframe":
			return nvdaRoles["iframe"]
		}
	}
	if busyIndicatorNVDA(e) {
		return nvdaBusyIndicator
	}
	// An <img> with a <map>: Chromium's IA2_ROLE_IMAGE_MAP (ComputeIA2Role's
	// kImage with children, IsImageWithMap), IAccessibleHandler's
	// Role.IMAGEMAP.
	if (e.role == "image" || e.role == "img") && e.state.ImageMap {
		return nvdaImageMap
	}
	// A <dt> (role="term"), a <time>, a <code>, an <em>, a <strong>, a
	// <sub> or a <sup> (or their ARIA roles): Chromium's IA2_ROLE_TEXT_FRAME
	// (ComputeIA2Role's kTerm, kTime, kCode, kEmphasis, kStrong,
	// kSubscript, kSuperscript), which IAccessibleHandler makes
	// Role.TEXTFRAME over the MSAA role (ROLE_SYSTEM_TEXT or
	// ROLE_SYSTEM_GROUPING). Said where NVDA speaks it as an object
	// (focused, queried, object review); as a focus ancestor and in browse
	// mode, NVDA has it as layout.
	switch e.role {
	case "term", "time", "code", "emphasis", "strong", "subscript", "superscript":
		return nvdaTextFrame
	}
	// A row of a treegrid: Chromium's ROLE_SYSTEM_OUTLINEITEM, with no IA2
	// role (ax_platform_node_win.cc's MSAARole, IsInTreeGrid), which NVDA's
	// IAccessibleHandler makes Role.TREEVIEWITEM.
	if e.role == "row" && e.inTreeGrid {
		return nvdaRoles["treeitem"]
	}
	if e.role == "button" {
		switch {
		case e.state.Pressed != nil:
			return nvdaRole{"TOGGLEBUTTON", "toggle button"}
		case popUpButtonNVDA(e):
			return nvdaRole{"MENUBUTTON", "menu button"}
		}
	}
	return nvdaRoles[e.role]
}

// genericEditorNVDA reports whether e, of NVDA role r, is a focusable
// editable generic element, a plain <div contenteditable> with no role:
// Chromium's IA2_ROLE_SECTION with IA2_STATE_EDITABLE and
// IA2_STATE_MULTI_LINE, whose EDITABLE NVDA keeps as it is focusable and
// not an edit field ("section  multi line  editable").
func genericEditorNVDA(e element, r nvdaRole) bool {
	return r.kind == "SECTION" && e.role == "generic" && e.focusable && e.state.Editable
}

func hasPopup(e element) bool {
	return e.state.HasPopup != nil && *e.state.HasPopup != "" && *e.state.HasPopup != "false"
}

// popupNVDA is the IA2 haspopup value Chromium gives NVDA for e, "" for
// none: its aria-haspopup (AXState.HasPopup), else, as Blink's
// ComputeHasPopupForSerialization does, "listbox" for a combo box that
// isn't a native <select> (a <select> gets "menu", which NVDA doesn't say on
// a combo box either). A native Windows dialog's combo box (Win32) is an
// MSAA object with no IA2 attributes, so it gets none.
func popupNVDA(e element) string {
	if hasPopup(e) {
		return *e.state.HasPopup
	}
	if isComboBox(e) && !e.state.Win32 {
		return "listbox"
	}
	return ""
}

// popUpButtonNVDA is whether a button's popup makes it Chromium's
// kPopUpButton (ROLE_SYSTEM_BUTTONMENU, NVDA's MENUBUTTON): any popup but a
// dialog, which Blink's AXObject::ButtonRoleType leaves a kButton (NVDA's
// BUTTON), as screen readers take the button menu role as a tip to leave the
// virtual buffer. A dialog popup still says "opens dialog" (hasPopup).
func popUpButtonNVDA(e element) bool {
	return hasPopup(e) && *e.state.HasPopup != "dialog"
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
// come from the contents, value (but not a progress bar's, which the
// session's progress bar updates say), states, aria-current and description, and
// the states a focus ancestor gained. Its words
// differ from VoiceOver's: "edit", "check box", "not checked", "toggle button"
// and "pressed", "menu button" and "subMenu", "unavailable", "invalid entry",
// "main landmark", …. It doesn't speak the role of a named list item, menu
// item or tree item, says "not selected" for one that isn't selected, and
// leaves out unnamed groupings it passes through. An ancestor focus enters
// is spoken as NVDA's focusEntered event speaks it (focusEnteredNVDA): with
// its states, aria-current and details, a table cell with its place; a
// menu bar, menu or menu item not at all (NVDA cancels its speech instead,
// see NVDAFocusCancel). Focus landing on an element with an active
// descendant (not missing or ignored) makes the descendant NVDA's focus, as
// Chromium fires its focus event there, and the element the innermost
// ancestor focus enters, spoken by those rules: a focused menu says
// nothing, a list box or grid its name and role. For one outside the
// element (a combo box's popup option) the element is not an ancestor:
// those entered are the element's own up to where they meet the option's,
// then the option's own.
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
// change; focus landing on it with an active descendant, it is an ancestor
// entered, the one before), and one for its active descendant. In beeps
// speech mode, NVDA beeps once for each.
func NVDAUtterances(s *NVDASettings, cur, prev *FocusedElement) int {
	return len(utterancesNVDA(nil, settingsOrDefaults(s), cur, prev))
}

// NVDAMouseObject is what NVDA says for obj as the mouse enters it, with
// reportObjectRoleOnMouseEnter on (speakObject with OutputReason.MOUSE):
// its role and states, an aria-description (with ReportAriaDescription),
// current and details (with ReportDetails), but not its name, value, other
// description, keyboard shortcut or position, which that reason leaves out
// (its text under the pointer follows), in loc under settings s. An
// aria-description equal to the name is still read: with the name left
// out, getObjectPropertiesSpeech's check against it never matches.
func NVDAMouseObject(loc *nvdalocale.Locale, s *NVDASettings, obj *FocusedElement) []string {
	if obj == nil || obj.Ignored {
		return nil
	}
	set := settingsOrDefaults(s)
	e := elementOf(obj)
	r := roleOfNVDA(e)
	out := appendNonEmpty(nil, objectRoleWordNVDA(loc, e, r))
	// Its states for OutputReason.MOUSE: no "not selected", and a selected
	// cell keeps "selected" though it is its table's only one.
	out = append(out, stateWordsNVDA(loc, set, e, r, nvdaMouse)...)
	// The description is left out, but an aria-description is still read
	// as an annotation (getObjectPropertiesSpeech's descriptionFrom).
	if set.ReportAriaDescription && e.state.DescriptionFromAria {
		out = appendNonEmpty(out, e.description)
	}
	out = appendNonEmpty(out, currentNVDA(loc, e.state.Current))
	return append(out, detailsOfNVDA(loc, set, e.state.Details)...)
}

// NVDANameAndStates is what NVDA says for obj with speechObjectProperties'
// name and states alone, for focus (speakObjectProperties(obj, name=True,
// states=True, reason=FOCUS)): its name and the states it has, without its
// role, as NVDA reads a browse mode document's root before the say all of
// its first focus (browseMode's event_treeInterceptor_gainFocus), in loc
// under settings s. It is nil for nil or an ignored element.
func NVDANameAndStates(loc *nvdalocale.Locale, s *NVDASettings, obj *FocusedElement) []string {
	if obj == nil || obj.Ignored {
		return nil
	}
	e := elementOf(obj)
	out := appendNonEmpty(nil, e.name)
	return append(out, stateWordsNVDA(loc, settingsOrDefaults(s), e, roleOfNVDA(e), nvdaFocus)...)
}

// NVDAReportFocus is what NVDA says for cur on NVDA+Tab (globalCommands'
// reportCurrentFocus, speaking the focus object with OutputReason.QUERY): the
// focused element alone, without the ancestors focus entered, or its active
// descendant when it has one (the object NVDA treats as focused), with its
// role always spoken, in locale loc under settings s. It is nil for nil or
// an ignored element. NVDA+Numpad5 (navigatorObject_current) speaks the
// navigator object the same way.
//
// Its states follow NVDA's query rules (see stateWordsNVDA): "focused"
// (Chromium's focus, which an active descendant is; not with
// cur.Unfocused, but always on a menu bar), "linked" on a link, "modal",
// "off screen" (cur.Offscreen), "selected" and "read only" on any role, and
// no "not selected". A table cell with aria-colindextext or
// aria-rowindextext (cur.TableCell's ColumnText / RowText) says its
// coordinates text ("B Monday") after its description and keyboard
// shortcut, with coordinates on; its row and column, the ones NVDA spoke
// last, aren't said again. A table, grid or tree grid says its size
// ("with 3 rows and 2 columns", cur.TableRows and TableColumns), after a
// cell's place and before aria-current, NVDA's rowCount and columnCount, which
// only a query allows (see NVDAReportFocusCell).
func NVDAReportFocus(loc *nvdalocale.Locale, s *NVDASettings, cur *FocusedElement) []string {
	e, ok := reportFocusElement(cur)
	if !ok {
		return nil
	}
	return announceElementNVDAAs(loc, settingsOrDefaults(s), e, nil, true)
}

// NVDASayAllObject is what NVDA says for obj as its say all over objects
// reads it (NVDA+B, speakForeground: sayAll's _ObjectsReader speaks each
// object with OutputReason.SAYALL), in locale loc under settings s: obj
// alone, without the ancestors focus enters, with what focus speech allows
// (getObjectSpeech: no table size, which only a query allows; an edit's
// line instead of its value), and the states processAndLabelStates keeps
// for a reason that is neither FOCUS nor QUERY: no "focused", no "not
// selected". A math object's role is left out (getPropertiesSpeech), its
// MathCAT speech kept. A list or tree item's level goes first when it
// differs from obj.LastTreeLevel (with obj.TrackTreeLevel), and a table
// cell (obj.TableCell) says its row and column as they changed from *cell,
// which is updated, when cell isn't nil. It is nil for nil or an ignored
// element.
func NVDASayAllObject(loc *nvdalocale.Locale, s *NVDASettings, obj *FocusedElement, cell *NVDATableCellState) []string {
	if obj == nil || obj.Ignored {
		return nil
	}
	return announceElementNVDAWith(loc, settingsOrDefaults(s), elementOf(obj), nil, nvdaSayAll, cell)
}

// NVDAReportFocusCell is the table cell NVDA last spoke, st before, once it
// has said NVDAReportFocus(cur): with a table size said, NVDA forgets the
// table (getPropertiesSpeech sets _speechState.oldTableID to None), so the
// next cell is read as entering a new table.
func NVDAReportFocusCell(cur *FocusedElement, st NVDATableCellState) NVDATableCellState {
	if e, ok := reportFocusElement(cur); ok && (e.tableRows != 0 || e.tableColumns != 0) {
		return NVDAEnterTable(st)
	}
	return st
}

// reportFocusElement is the element NVDAReportFocus speaks for cur, with
// Chromium's focused and off screen states; false for none.
func reportFocusElement(cur *FocusedElement) (element, bool) {
	cur = nvdaFocusOf(cur)
	if cur == nil || cur.Ignored {
		return element{}, false
	}
	e := elementOf(cur)
	if ad := cur.ActiveDescendant; ad != nil {
		if d := descendantNVDA(cur, ad); !d.ignored {
			e = d
		}
	}
	// Chromium sets STATE_SYSTEM_FOCUSED on its focus and on any visible
	// menu bar.
	e.focused = !cur.Unfocused || roleOfNVDA(e).kind == "MENUBAR"
	e.offscreen = cur.Offscreen
	return e, true
}

// NVDAUtteranceList is AnnounceNVDA(loc, s, cur, prev) split into NVDA's
// separate utterances (speak calls), in order.
func NVDAUtteranceList(loc *nvdalocale.Locale, s *NVDASettings, cur, prev *FocusedElement) [][]string {
	return utterancesNVDA(loc, settingsOrDefaults(s), cur, prev)
}

// utterancesNVDA is AnnounceNVDA split into NVDA's speak calls, each
// non-empty.
func utterancesNVDA(loc *nvdalocale.Locale, s NVDASettings, cur, prev *FocusedElement) [][]string {
	return speechNVDA(loc, s, cur, prev).said
}

// NVDATableCellAfter is the table cell NVDA last spoke (speech's
// _speechState) once it has said AnnounceNVDA(loc, s, cur, prev): a focused
// table cell, its active descendant, or a table cell focus entered, whose
// row or column it spoke (cur.LastTableCell, when cur.TrackTableCell, is
// the one before).
func NVDATableCellAfter(s *NVDASettings, cur, prev *FocusedElement) NVDATableCellState {
	return speechNVDA(nil, settingsOrDefaults(s), cur, prev).cell
}

// NVDAFocusCancel reports whether NVDA cancels its speech as it speaks cur
// after prev (AnnounceNVDA): focus entering a menu bar, a menu or a menu
// item (NVDAObject.event_focusEntered calls speech.cancelSpeech for them
// instead of speaking them). What NVDA was still saying is cut off then,
// and so are the first n items of AnnounceNVDA(loc, s, cur, prev), those
// it said for the ancestors focus entered before that one.
func NVDAFocusCancel(s *NVDASettings, cur, prev *FocusedElement) (n int, cancelled bool) {
	sp := speechNVDA(nil, settingsOrDefaults(s), cur, prev)
	if sp.cancelAt < 0 {
		return 0, false
	}
	for _, u := range sp.said[:sp.cancelAt] {
		n += len(u)
	}
	return n, true
}

// NVDAAncestorStates is which focus ancestors NVDA has had a state change
// for since focus last moved: event_stateChange stores the ancestor's
// _speakObjectPropertiesCache, which for a layout ancestor (never spoken
// as focus entered it) is empty until then. By depth from the innermost (1
// the innermost), in the focused element's context and in its active
// descendant's. An ancestor isn't told from another with the same role,
// name and description (two unnamed rows), so a focus move forgets them
// all.
//
// Cached and DescendantCached are, for the focused element (depth 0) and
// its focus ancestors (by depth, as above), and for its active descendant
// and the ancestors in its context, the states NVDA last spoke (its
// _speakObjectPropertiesCache) that Chromium changes without telling NVDA
// (NVDACachedStates), kept only while the element's differ from them.
type NVDAAncestorStates struct {
	Context, Descendant      []int
	Cached, DescendantCached map[int]NVDACachedStates
}

// NVDACachedStates is an element's aria-invalid and aria-autocomplete as
// NVDA last spoke its states. Chromium tells NVDA of neither changing: its
// AXEventGenerator gives an invalid state change only INVALID_STATUS_CHANGED
// (no WIN_IACCESSIBLE_STATE_CHANGED, as checked, has-popup, restriction and
// the boolean states get), which BrowserAccessibilityManagerWin makes UI
// Automation events alone, and AUTO_COMPLETE_CHANGED is unused on Windows.
// NVDA, reading Chrome through IAccessible2, says nothing then, but its
// speech cache keeps the states it last spoke: the next state change it
// does hear of on the element (event_stateChange) says the difference too.
type NVDACachedStates struct {
	Invalid, Autocomplete *string
}

// cachedStatesOf is st's states that Chromium changes silently for NVDA.
func cachedStatesOf(st AXState) NVDACachedStates {
	return NVDACachedStates{Invalid: st.Invalid, Autocomplete: st.Autocomplete}
}

// sameCachedStates reports whether a and b are the same states.
func sameCachedStates(a, b NVDACachedStates) bool {
	return deref(a.Invalid) == deref(b.Invalid) && (a.Invalid == nil) == (b.Invalid == nil) &&
		deref(a.Autocomplete) == deref(b.Autocomplete) && (a.Autocomplete == nil) == (b.Autocomplete == nil)
}

// stateChangeNVDA is how NVDA hears of e's states changing since before
// (the same element, still the focus or a focus ancestor), given cached,
// its record of the states NVDA last spoke for it that Chromium changes
// silently (nil when they are before's). heard reports whether Chromium
// fires a state change NVDA speaks (event_stateChange: an IAccessible
// state, or ia2Web's IA2AttributeChange for sort and aria-current); was is
// then the element as NVDA last spoke its states, to compare e's with. A
// change to aria-invalid or aria-autocomplete alone isn't heard. after is
// the record once NVDA has handled it: none once heard (NVDA's cache then
// holds e's states), otherwise the states NVDA still has cached, while
// they differ from e's.
func stateChangeNVDA(loc *nvdalocale.Locale, s NVDASettings, e, before element, cached *NVDACachedStates) (was element, heard bool, after *NVDACachedStates) {
	silent := func(x element) element {
		x.state.Invalid, x.state.Autocomplete = nil, nil
		return x
	}
	se, sb := silent(e), silent(before)
	sb.focused = e.focused // the state rules of e as it is now
	heard = !slices.Equal(stateWordsNVDA(loc, s, se, roleOfNVDA(se), nvdaChange), stateWordsNVDA(loc, s, sb, roleOfNVDA(sb), nvdaChange)) ||
		deref(e.state.Current) != deref(before.state.Current)
	last := cachedStatesOf(before.state)
	if cached != nil {
		last = *cached
	}
	was = before
	was.state.Invalid, was.state.Autocomplete = last.Invalid, last.Autocomplete
	if heard || sameCachedStates(last, cachedStatesOf(e.state)) {
		return was, heard, nil
	}
	return was, false, &last
}

// cachedAt is m's record for depth i, nil when there is none.
func cachedAt(m map[int]NVDACachedStates, i int) *NVDACachedStates {
	if c, ok := m[i]; ok {
		return &c
	}
	return nil
}

// setCachedAt stores c as m's record for depth i (none when c is nil),
// giving back m.
func setCachedAt(m map[int]NVDACachedStates, i int, c *NVDACachedStates) map[int]NVDACachedStates {
	if c == nil {
		delete(m, i)
		return m
	}
	if m == nil {
		m = map[int]NVDACachedStates{}
	}
	m[i] = *c
	return m
}

// NVDAAncestorStatesAfter is which focus ancestors NVDA has had a state
// change for, and the states it last spoke that Chromium changes silently
// (Cached, DescendantCached), once it has said AnnounceNVDA(loc, s, cur,
// prev) (cur.LastAncestorStates, when cur.TrackAncestorStates, is the set
// before; callers must feed the result back through it, or deferred speech
// like "required invalid entry" is lost).
func NVDAAncestorStatesAfter(s *NVDASettings, cur, prev *FocusedElement) NVDAAncestorStates {
	return speechNVDA(nil, settingsOrDefaults(s), cur, prev).ancestors
}

// cellStateBefore is the table cell NVDA last spoke before speaking cur
// after prev: cur.LastTableCell when tracked, else the cell it spoke for
// prev (the table cells it is in, then itself) and its active descendant.
func cellStateBefore(s NVDASettings, cur, prev *FocusedElement) NVDATableCellState {
	if cur.TrackTableCell {
		return cur.LastTableCell
	}
	var st NVDATableCellState
	if prev == nil || prev.Ignored {
		return st
	}
	for _, c := range prev.Context {
		if c.TableCell != nil && presentableNVDA(s, c) {
			_, _, st = focusCellNVDA(nil, s, contextElement(c), st)
		}
	}
	_, _, st = focusCellNVDA(nil, s, elementOf(prev), st)
	if ad := prev.ActiveDescendant; ad != nil {
		_, _, st = focusCellNVDA(nil, s, descendantNVDA(prev, ad), st)
	}
	return st
}

// nvdaSpeech is what NVDA says for a focus change or a change on the
// focused element (its speak calls, said), the table cell it last spoke
// after it (NVDATableCellAfter), the focus ancestors it has had a state
// change for and the silently changed states it last spoke
// (NVDAAncestorStatesAfter), and cancelAt: how many of said's
// utterances come before NVDA cancelled its speech, focus entering a menu
// (NVDAFocusCancel), -1 when it didn't.
type nvdaSpeech struct {
	said      [][]string
	cell      NVDATableCellState
	ancestors NVDAAncestorStates
	cancelAt  int
}

// speechNVDA is utterancesNVDA, with the table cell NVDA last spoke after
// it, the focus ancestors it has had a state change for, and where it
// cancelled its speech (see nvdaSpeech).
func speechNVDA(loc *nvdalocale.Locale, s NVDASettings, cur, prev *FocusedElement) nvdaSpeech {
	cur, prev = nvdaFocusPair(cur, prev)
	if cur == nil {
		return nvdaSpeech{cancelAt: -1}
	}
	sp := nvdaSpeech{cell: cellStateBefore(s, cur, prev), cancelAt: -1}
	if cur.TrackAncestorStates {
		sp.ancestors = cur.LastAncestorStates
		sp.ancestors.Cached = maps.Clone(sp.ancestors.Cached)
		sp.ancestors.DescendantCached = maps.Clone(sp.ancestors.DescendantCached)
	}
	if cur.Ignored {
		return sp
	}
	add := func(items []string) {
		if len(items) > 0 {
			sp.said = append(sp.said, items)
		}
	}
	// enter is NVDA's focusEntered event on each of ctx, outermost first:
	// none on a refocus, the focus difference level past the ancestors
	// (api.setFocusObject).
	enter := func(ctx []ContextItem) {
		if cur.Refocus {
			return
		}
		for _, c := range ctx {
			items, cancel := focusEnteredNVDA(loc, s, c, &sp.cell)
			if cancel {
				sp.cancelAt = len(sp.said)
			}
			add(items)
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
		now := elementOf(cur)
		if ad := cur.ActiveDescendant; ad != nil && !ad.Missing && !ad.Ignored {
			// Chromium fires the focus event on the active descendant
			// (GetActiveDescendant), so NVDA's focus is the item and the
			// element is the innermost focus ancestor it enters
			// (event_focusEntered): a menu says nothing and cancels speech,
			// a list box or grid is said as an ancestor entered.
			if ad.Outside {
				// The option is no part of the element, so the element is
				// not one of its ancestors.
				shared := min(ad.SharedContext, len(cur.Context))
				enter(enteredContextNVDA(append(slices.Clone(cur.Context[:shared]), ad.OutsideContext...), prevCtx))
			} else {
				enter(enteredContextNVDA(append(slices.Clone(cur.Context), nvdaFocusAncestorOf(cur)), prevCtx))
				enter(descendantContextNVDA(ad))
			}
			add(announceElementNVDA(loc, s, descendantNVDA(cur, ad), &now, &sp.cell))
			sp.ancestors = NVDAAncestorStates{}
			return sp
		}
		enter(enteredContextNVDA(cur.Context, prevCtx))
		add(announceElementNVDA(loc, s, now, before, &sp.cell))
		if ad := cur.ActiveDescendant; ad != nil {
			enter(descendantContextNVDA(ad))
			add(announceElementNVDA(loc, s, descendantNVDA(cur, ad), &now, &sp.cell))
		}
		sp.ancestors = NVDAAncestorStates{}
		return sp
	}

	// A focus ancestor's state changing is spoken (event_stateChange on a
	// focus ancestor), outermost first.
	anc := &sp.ancestors
	said, changed, cached := ancestorStatesNVDA(loc, s, cur.Context, prev.Context, anc.Context, anc.Cached)
	for _, items := range said {
		add(items)
	}
	anc.Context = changed
	now, before := elementOf(cur), elementOf(prev)
	if pad, ad := prev.ActiveDescendant, cur.ActiveDescendant; pad != nil && !pad.Missing && !pad.Ignored &&
		(ad == nil || pad.Outside && (ad.Missing || ad.Ignored)) && !cur.SelectElement {
		// The active descendant NVDA had as its focus gone (the attribute
		// removed, or a popup's option hidden or ignored: Chromium's GetFocus
		// then gives the element itself), the focus is back on the element,
		// which NVDA reads whole, as focused anew. Of its ancestors it
		// enters those past where the option's line met them
		// (api.setFocusObject): none for a popup under the same ones. A
		// native <select> closing its popup is left as it was.
		if pad.Outside && pad.SharedContext < len(cur.Context) {
			enter(cur.Context[pad.SharedContext:])
		}
		b := descendantNVDA(prev, pad)
		add(announceElementNVDA(loc, s, now, &b, &sp.cell))
		sp.ancestors = NVDAAncestorStates{}
		return sp
	}
	// The element has State.FOCUSED unless its active descendant is NVDA's
	// focus (Chromium's GetFocus gives the descendant), making it a focus
	// ancestor: no "not selected" or "not checked" on its change.
	ad := cur.ActiveDescendant
	now.focused = ad == nil || ad.Missing || ad.Ignored
	items, c := changedItemsNVDA(loc, s, now, before, cachedAt(cached, 0))
	anc.Cached = setCachedAt(cached, 0, c)
	add(append(nameChangeNVDA(now, before), items...))
	switch ad, pad := cur.ActiveDescendant, prev.ActiveDescendant; {
	case ad == nil:
		anc.Descendant, anc.DescendantCached = nil, nil
	case pad == nil || ad.NodeID == 0 || ad.NodeID != pad.NodeID ||
		(pad.Missing || pad.Ignored) && !ad.Missing && !ad.Ignored:
		anc.Descendant, anc.DescendantCached = nil, nil
		// NVDA treats the active descendant as focused: the groups around it
		// it moved into are announced first, as focus ancestors entered. One
		// shown again after being hidden or ignored (the attribute left set)
		// is a new focus too: the focus was on the element itself.
		var was *element
		var wasCtx []ContextItem
		if pad != nil && !pad.Missing && !pad.Ignored {
			b := descendantNVDA(prev, pad)
			was, wasCtx = &b, descendantContextNVDA(pad)
		}
		enter(enteredContextNVDA(descendantContextNVDA(ad), wasCtx))
		add(announceElementNVDA(loc, s, descendantNVDA(cur, ad), was, &sp.cell))
	default:
		said, anc.Descendant, cached = ancestorStatesNVDA(loc, s, ad.Context, pad.Context, anc.Descendant, anc.DescendantCached)
		for _, items := range said {
			add(items)
		}
		a, b := descendantNVDA(cur, ad), descendantNVDA(prev, pad)
		a.focused = true // NVDA's focus, State.FOCUSED to Chromium
		items, c := changedItemsNVDA(loc, s, a, b, cachedAt(cached, 0))
		anc.DescendantCached = setCachedAt(cached, 0, c)
		add(append(nameChangeNVDA(a, b), items...))
	}
	return sp
}

// enteredContextNVDA is enteredContext as NVDA tells its focus ancestors
// apart: by the aria-roledescription and the table cell they are too, so
// moving to a cell like the one left (two cells with the same name in a row)
// enters it, and so does gaining or changing a roledescription. The same
// node (its NodeID, when both have one) with the same role stays the same
// ancestor though its name or description changed (NVDA compares the
// objects, IAccessible's IA2 unique id): a heading named by its content,
// its button swapped for a text field holding other text.
func enteredContextNVDA(cur, prev []ContextItem) []ContextItem {
	i := 0
	for i < len(cur) && i < len(prev) &&
		(sameContext(cur[i], prev[i]) || cur[i].NodeID != 0 && cur[i].NodeID == prev[i].NodeID && cur[i].Role == prev[i].Role) &&
		deref(cur[i].State.RoleDescription) == deref(prev[i].State.RoleDescription) &&
		sameCellNVDA(cur[i].TableCell, prev[i].TableCell) {
		i++
	}
	return cur[i:]
}

// sameCellNVDA reports whether a and b are the same place in the same table
// (or both not a table cell).
func sameCellNVDA(a, b *BrowseTableCell) bool {
	if a == nil || b == nil {
		return a == b
	}
	return a.Table == b.Table && a.GridRow == b.GridRow && a.GridColumn == b.GridColumn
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
// cached is the states NVDA last spoke for them that Chromium changes
// without telling it (by depth; NVDAAncestorStates.Cached), given back
// updated: a change to those alone isn't spoken (stateChangeNVDA), and the
// next one NVDA hears of says them too.
func ancestorStatesNVDA(loc *nvdalocale.Locale, s NVDASettings, cur, prev []ContextItem, had []int, cached map[int]NVDACachedStates) ([][]string, []int, map[int]NVDACachedStates) {
	had = slices.Clone(had)
	cached = maps.Clone(cached)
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
		e.inTreeGrid, b.inTreeGrid = treeGridRowNVDA(c.Role, cur[:len(cur)-i]), treeGridRowNVDA(p.Role, prev[:len(prev)-i])
		b, heard, after := stateChangeNVDA(loc, s, e, b, cachedAt(cached, i))
		cached = setCachedAt(cached, i, after)
		if !heard {
			continue
		}
		// NVDA's change filter compares with the object's speech cache, which
		// is filled once the ancestor was spoken. One NVDA doesn't present
		// (an unnamed grouping or row, a menu; presentableNVDA) isn't as
		// focus enters it, so its cache is empty until its first state change
		// stores it: NVDA then says all its current states, and no lost ones.
		// After that, it compares with the states it had (as it last spoke
		// them). A table cell NVDA presents was spoken, its place too.
		// A sort lost says "not sorted" (gainedStatesNVDA), as for the sorted
		// column header around the focused button that sorts it (NVDA's
		// event_stateChange, #10890).
		var gained []string
		if !slices.Contains(had, i) && c.Name == "" && !presentableNVDA(s, c) {
			for _, w := range stateWordsNVDA(loc, s, e, roleOfNVDA(e), nvdaChange) {
				if !slices.Contains(negatives, w) {
					gained = append(gained, w)
				}
			}
		} else {
			gained = gainedStatesNVDA(loc, s, e, b)
		}
		if len(gained) > 0 {
			out = append(out, gained)
		}
		if !slices.Contains(had, i) {
			had = append(had, i)
		}
	}
	slices.Reverse(out)
	return out, had, cached
}

// descendantNVDA is fe's active descendant ad as NVDA sees it
// (descendantOf): a row of a treegrid, fe or one of its ancestors or ad's,
// is a tree view item.
func descendantNVDA(fe *FocusedElement, ad *ActiveDescendant) element {
	e := descendantOf(ad)
	if fe != nil {
		ctx := append(slices.Clone(fe.Context), ContextItem{Role: deref(fe.Role)})
		e.inTreeGrid = treeGridRowNVDA(e.role, append(ctx, ad.Context...))
	}
	return e
}

// descendantContextNVDA is active descendant ad's ancestors NVDA's focus
// line has past the focused element's: those inside it (Context), or, for
// one outside it, its own past those they share (OutsideContext).
func descendantContextNVDA(ad *ActiveDescendant) []ContextItem {
	if len(ad.Context) > 0 {
		return ad.Context
	}
	return ad.OutsideContext
}

// nvdaFocusAncestorOf is fe as the focus ancestor NVDA enters when its
// active descendant is NVDA's focus (Chromium fires its focus event there,
// GetActiveDescendant): fe's role, name, description, states and place,
// focusable.
func nvdaFocusAncestorOf(fe *FocusedElement) ContextItem {
	return ContextItem{
		Role: deref(fe.Role), Name: deref(fe.Name), Description: deref(fe.Description), NVDADialogText: fe.NVDADialogText,
		DescriptionFromAria: fe.DescriptionFromAria, State: fe.AXState, ChromeRole: fe.ChromeRole,
		NodeID: fe.NodeID, NVDAPosInSet: fe.NVDAPosInSet, NVDASetSize: fe.NVDASetSize,
		TableCell: fe.TableCell, Focusable: true,
	}
}

// nvdaDescription is e's description as NVDA reads it as an object: its
// own, or with none, the message text its Dialog overlay gives it
// (Dialog._get_description, getDialogText; element.nvdaDialogText), which
// the session sets for an alert, alert dialog or native <dialog>.
func nvdaDescription(e element) string {
	if e.description != "" {
		return e.description
	}
	return e.nvdaDialogText
}

// contextElement is ancestor c as an element.
func contextElement(c ContextItem) element {
	return element{role: c.Role, name: c.Name, description: c.Description, nvdaDialogText: c.NVDADialogText, state: c.State, cell: c.TableCell, focusable: c.Focusable}
}

// focusEnteredNVDA is what NVDA does as focus enters ancestor c under s
// (NVDAObject.event_focusEntered). A menu bar, a menu or a menu item says
// nothing: NVDA cancels its speech instead (cancel). An ancestor it
// presents (presentableNVDA) is spoken as getObjectSpeech speaks it with
// OutputReason.FOCUSENTERED, as on focus but without its value, its level
// and its keyboard shortcut (but a list's): its name, its role (its
// aria-roledescription, if any, spoken even for a named cell; otherwise a
// named cell's role is left unspoken, as on focus),
// its states (FOCUSENTERED's: no "not selected", which only focus says),
// its description (not one equal to its name, which
// getObjectPropertiesSpeech drops), and for a table cell its place (its row's
// header text and number, its column's, as they changed since the cell
// NVDA spoke last, cell, which is updated), then aria-current and details,
// then its position (Chromium's groupPosition: an article of a feed, a
// comment, a tab) with reportObjectPositionInformation.
func focusEnteredNVDA(loc *nvdalocale.Locale, s NVDASettings, c ContextItem, cell *NVDATableCellState) (items []string, cancel bool) {
	r := contextRoleNVDA(c)
	if slices.Contains(nvdaCancelRoles, r.kind) {
		return nil, true
	}
	if !presentableNVDA(s, c) {
		return nil, false
	}
	e := contextElement(c)
	e.chromeRole = c.ChromeRole
	var place []string
	numbered := false
	if cell != nil {
		place, numbered, *cell = focusCellNVDA(loc, s, e, *cell)
	}
	out := appendNonEmpty(nil, c.Name)
	if deref(c.State.RoleDescription) != "" || !slices.Contains(nvdaSilentRolesOnFocus, r.kind) || (c.Name == "" && !numbered) {
		out = appendNonEmpty(out, objectRoleWordNVDA(loc, e, r))
	}
	out = append(out, stateWordsNVDA(loc, s, e, r, nvdaFocusEntered)...)
	// An alert with no description of its own: its message text, its
	// Dialog overlay's description (nvdaDescription).
	if d := nvdaDescription(e); (s.ReportObjectDescriptions || (s.ReportAriaDescription && c.DescriptionFromAria)) && d != c.Name {
		out = appendNonEmpty(out, d)
	}
	if r.kind == "LIST" && s.ReportKeyboardShortcuts {
		out = appendNonEmpty(out, NVDAKeyboardShortcuts(loc, &s, deref(c.State.KeyShortcuts)))
	}
	out = append(out, place...)
	out = appendNonEmpty(out, currentNVDA(loc, c.State.Current))
	out = append(out, detailsOfNVDA(loc, s, c.State.Details)...)
	// Its position, which FOCUSENTERED keeps (only positionInfo_level
	// goes), when it makes sense (getPropertiesSpeech: 0 < indexInGroup <=
	// similarItemsInGroup).
	if s.ReportPositionInfo && 0 < c.NVDAPosInSet && c.NVDAPosInSet <= c.NVDASetSize {
		out = append(out, nvdalocale.TNamed(loc, "", "{number} of {total}",
			map[string]string{"number": strconv.Itoa(c.NVDAPosInSet), "total": strconv.Itoa(c.NVDASetSize)}))
	}
	return out, false
}

// nvdaCancelRoles are the roles NVDA cancels its speech for as focus enters
// them, saying nothing for them (event_focusEntered): Chromium's menu bar
// (ROLE_SYSTEM_MENUBAR), menu (ROLE_SYSTEM_MENUPOPUP) and menu item.
var nvdaCancelRoles = []string{"MENUBAR", "POPUPMENU", "MENUITEM"}

// presentableNVDA reports whether NVDA presents ancestor c as focus enters
// it under s (isPresentableFocusAncestor, Ia2Web's): not when its
// presentation type is layout (_get_presentationType: a landmark or region
// with reportLandmarks off; with no name and no description, a grouping, a
// frame, a property page, a form or a region, a table with reportTables
// off, a table cell with reportTables or reportTableCellCoords off; one
// with an aria-roledescription is content, even unnamed), and never a tree
// item, list item, progress bar, edit field or row, nor a menu bar, menu or
// menu item (focusEntered cancels speech for those instead), nor a role
// NVDA has no label for, nor a paragraph without an aria-roledescription
// (layout, named or not). A date editor (the date input an NVDAFocus spin
// button is in) isn't left out (NVDAObject._get_isPresentableFocusAncestor).
func presentableNVDA(s NVDASettings, c ContextItem) bool {
	r := contextRoleNVDA(c)
	if r.label == "" || slices.Contains(nvdaCancelRoles, r.kind) ||
		slices.Contains([]string{"TREEVIEWITEM", "LISTITEM", "PROGRESSBAR", "EDITABLETEXT", "TABLEROW"}, r.kind) {
		return false
	}
	if !s.ReportLandmarks && (r.kind == "LANDMARK" || r.kind == "REGION" || r.kind == "FORM") {
		return false
	}
	if deref(c.State.RoleDescription) != "" {
		return true
	}
	if r.kind == "PARAGRAPH" {
		return false
	}
	if strings.TrimSpace(c.Name) == "" && strings.TrimSpace(c.Description) == "" {
		switch r.kind {
		case "GROUPING", "INTERNALFRAME", "PROPERTYPAGE", "REGION":
			return false
		case "TABLE":
			return s.ReportTables
		case "TABLECELL":
			return s.ReportTables && s.ReportTableCellCoords
		}
	}
	return true
}

// contextRoleNVDA is ancestor c's role to NVDA: its ARIA role's, but the
// date, time or media element an NVDAFocus is inside has the role Chromium
// gives it on Windows (roleOfNVDA: a date editor, a grouping). A <canvas>
// the focus is inside has fallback content, the focus among it: a canvas.
func contextRoleNVDA(c ContextItem) nvdaRole {
	if c.ChromeRole == "Canvas" {
		c.State.CanvasFallback = true
	}
	if c.ChromeRole != "" {
		return roleOfNVDA(element{role: c.Role, chromeRole: c.ChromeRole, state: c.State})
	}
	if c.State.ImageMap {
		return roleOfNVDA(element{role: c.Role, state: c.State})
	}
	return nvdaRoles[c.Role]
}

// roleLabelNVDA is r's label in loc: NVDA's role label (controlTypes'
// displayString), a landmark's being its landmark word (aria's, "main")
// and "landmark", as speech puts them together.
func roleLabelNVDA(loc *nvdalocale.Locale, r nvdaRole) string {
	switch {
	case r.label == "":
		return ""
	case r == nvdaBareLandmark:
		return nvdalocale.T(loc, "", "landmark")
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
	cur = nvdaFocusOf(cur)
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
		update(descendantNVDA(cur, ad))
	}
	return last
}

// cell, when not nil, is the table cell NVDA last spoke, which a table
// cell's place is said after, and is updated.
func announceElementNVDA(loc *nvdalocale.Locale, s NVDASettings, e element, before *element, cell *NVDATableCellState) []string {
	return announceElementNVDAWith(loc, s, e, before, nvdaFocus, cell)
}

// announceElementNVDAAs is announceElementNVDA, for a query (NVDA's
// OutputReason.QUERY, as NVDA+Tab asks) when query is set: the role is then
// always spoken, even for the roles NVDA leaves unspoken on focus, its
// states follow NVDA's query rules (stateWordsNVDA with nvdaQuery) and a
// table says its size (rowAndColumnCountNVDA). The description, keyboard shortcut and position (index and level) are left
// out when s turns them off (getObjectPropertiesSpeech's allowProperties).
func announceElementNVDAAs(loc *nvdalocale.Locale, s NVDASettings, e element, before *element, query bool) []string {
	reason := nvdaFocus
	if query {
		reason = nvdaQuery
	}
	return announceElementNVDAWith(loc, s, e, before, reason, nil)
}

// announceElementNVDAWith is announceElementNVDAAs for reason (nvdaFocus,
// nvdaQuery or nvdaSayAll), saying where a table cell is when cell is set
// (the table cell NVDA last spoke, then updated): its row's and column's
// headers and numbers, as they changed, after the description and keyboard
// shortcut (getPropertiesSpeech). A cell's coordinates text
// (aria-colindextext / aria-rowindextext, cellCoordsTextNVDA) takes the
// numbers' place, and is said with cell nil too (a query).
func announceElementNVDAWith(loc *nvdalocale.Locale, s NVDASettings, e element, before *element, reason nvdaReason, cell *NVDATableCellState) []string {
	if e.ignored {
		return nil
	}
	query := reason == nvdaQuery
	r := roleOfNVDA(e)
	var place []string
	numbered := false
	if cell != nil {
		place, numbered, *cell = focusCellNVDA(loc, s, e, *cell)
	} else if t := cellCoordsTextNVDA(s, e); t != "" {
		// A query's cell repeats the row and column NVDA spoke last, so
		// only its coordinates text, which isn't checked against them, is
		// said.
		place, numbered = []string{t}, true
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
	value := valueNVDA(e)
	// An editable field has navigable text: NVDA reads its text at the
	// caret after the rest instead of its value (getObjectSpeech's
	// shouldReportTextContent).
	navigable := editableNVDA(e, r)
	if slices.Contains(nvdaSilentValueRoles, r.kind) || value == e.name || navigable {
		value = ""
	}
	// A role NVDA leaves unspoken on focus (silentRolesOnFocus) is spoken
	// when the element has no name, value or place, or has an
	// aria-roledescription (getPropertiesSpeech's roleText, which wins).
	// Say all leaves math's role out (getPropertiesSpeech, for CARET and
	// SAYALL): its MathCAT speech follows.
	if (query || deref(e.state.RoleDescription) != "" || !slices.Contains(nvdaSilentRolesOnFocus, r.kind) || (e.name == "" && value == "" && !numbered)) &&
		(reason != nvdaSayAll || r.kind != "MATH") {
		out = appendNonEmpty(out, objectRoleWordNVDA(loc, e, r))
	}
	out = appendNonEmpty(out, value)
	out = append(out, stateWordsNVDA(loc, s, e, r, reason)...)
	// An aria-description is read as an annotation even with descriptions
	// off (getObjectPropertiesSpeech's descriptionFrom, with
	// reportAriaDescription). One equal to the name, whatever its source,
	// isn't spoken: getObjectPropertiesSpeech drops it "to prevent duplicate
	// speech" for every reason but CHANGE. An alert, alert dialog or native
	// <dialog> with none of its own has its message text (nvdaDescription).
	if d := nvdaDescription(e); (s.ReportObjectDescriptions || (s.ReportAriaDescription && e.state.DescriptionFromAria)) && d != e.name {
		out = appendNonEmpty(out, d)
	}
	if s.ReportKeyboardShortcuts {
		out = appendNonEmpty(out, NVDAKeyboardShortcuts(loc, &s, deref(e.state.KeyShortcuts)))
	}
	out = append(out, place...)
	// A table's size, which only a query allows (rowCount and columnCount).
	if query {
		out = appendNonEmpty(out, rowAndColumnCountNVDA(loc, e.tableRows, e.tableColumns))
	}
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
	// (speech's _getPlaceholderSpeechIfTextEmpty), and only for an object
	// with navigable text (shouldReportTextContent needs _hasNavigableText).
	if navigable && e.value == "" {
		out = appendNonEmpty(out, deref(e.state.Placeholder))
	}
	switch {
	case navigable && e.value != "":
		out = appendNonEmpty(out, caretTextNVDA(loc, s, e))
	case navigable:
		// Its empty line, after the placeholder (getTextInfoSpeech's blank).
		out = append(out, nvdalocale.T(loc, "", "blank"))
	}
	// Math ends with MathCAT's speech for it (getObjectSpeech's Role.MATH
	// case), when it has MathML.
	if r.kind == "MATH" {
		out = append(out, e.math...)
	}
	return out
}

// rowAndColumnCountNVDA is NVDA's table size for rows and columns, in loc
// (speech's _rowAndColumnCountText): "with {rowCountTranslation} and
// {colCountTranslation}", each its own plural, "with N rows" or "with N
// columns" with only one, "" with neither.
func rowAndColumnCountNVDA(loc *nvdalocale.Locale, rows, columns int) string {
	switch {
	case rows != 0 && columns != 0:
		r := nvdalocale.TNNamed(loc, "", "{rowCount} row", "{rowCount} rows", rows,
			map[string]string{"rowCount": strconv.Itoa(rows)})
		c := nvdalocale.TNNamed(loc, "", "{columnCount} column", "{columnCount} columns", columns,
			map[string]string{"columnCount": strconv.Itoa(columns)})
		return nvdalocale.TNamed(loc, "", "with {rowCountTranslation} and {colCountTranslation}",
			map[string]string{"rowCountTranslation": r, "colCountTranslation": c})
	case columns != 0:
		return nvdalocale.TN(loc, "", "with %s column", "with %s columns", columns, strconv.Itoa(columns))
	case rows != 0:
		return nvdalocale.TN(loc, "", "with %s row", "with %s rows", rows, strconv.Itoa(rows))
	}
	return ""
}

// caretTextNVDA is what NVDA reads, in loc, of editable field e's text as
// focus lands on it (getObjectSpeech's text content): its selected text,
// "selected …" (getPreselectedTextSpeech; from s's
// MaxSelectionReportingLength characters on, 512 by default, how many),
// else the line at its caret ("blank" for an empty one). Not knowing the
// caret, its value's first line.
func caretTextNVDA(loc *nvdalocale.Locale, s NVDASettings, e element) string {
	c := FieldCaret{Line: strings.SplitN(e.value, "\n", 2)[0]}
	if e.caret != nil {
		c = *e.caret
	}
	if c.Rich && c.Selected == "" {
		return "" // a rich text editor's line, read with its fields by the session
	}
	if c.Selected != "" {
		text := c.Selected
		// Every character counts, the field's line feeds included
		// (len(text) in speech's _isSelectionShortEnoughToSpeak and
		// _getSelectionMessageSpeech); spoken, white space is collapsed.
		if n := utf8.RuneCountInString(text); n >= NVDAMaxSelectionReportingLengthOf(s) {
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
	return behaviourKindNVDA(e, r) == "EDITABLETEXT" || e.state.Editable
}

// NVDAEditable reports whether fe is an editable field NVDA echoes typing in
// and speaks the caret of (speech.isFocusEditable): editable and not read
// only. A date or time input's spin button (its NVDAFocus) isn't, so typed
// digits aren't echoed with speakTypedCharacters "editControls".
func NVDAEditable(fe *FocusedElement) bool {
	fe = nvdaFocusOf(fe)
	if fe == nil || fe.Ignored {
		return false
	}
	e := elementOf(fe)
	return editableNVDA(e, roleOfNVDA(e)) && !fe.ReadOnly
}

// VoiceOverEditable reports whether fe is a field VoiceOver treats as
// editable text (echoing typing, not speaking its value as it changes):
// an edit field or anything editable, and a date or time input, which takes
// typed text, not read only. Callers pass VoiceOver's focus
// (VoiceOverFocus): with Chrome's inner focus read that is the spin button,
// which isn't editable.
func VoiceOverEditable(fe *FocusedElement) bool {
	if fe == nil || fe.Ignored {
		return false
	}
	e := elementOf(fe)
	switch e.chromeRole {
	case "Date", "DateTime", "InputTime":
		return !fe.ReadOnly
	}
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

// detailsOfNVDA is what NVDA says of an object's aria-details, under s,
// from roles, Chrome's details-roles (AXState.Details): nothing with
// reportDetails off (_objectSpeech_calculateAllowedProps' hasDetails and
// detailsRoles); otherwise one "has …" per entry, in Chrome's order, none
// dropped (IA2WebAnnotation._rolesGenerator maps each through chromium's
// supportedAriaDetailsRoles and getPropertiesSpeech says each): "has
// comment" for comment, "has foot note" for doc-footnote, "has details"
// for any other ("*", definition, doc-endnote, popover: None), in loc. So
// a plain div, a comment and a footnote are "has details", "has comment",
// "has foot note", and a definition and a plain div "has details" twice.
// Browse mode's text speech (getControlFieldSpeech) reads the buffer's
// detailsRoles instead and doesn't check the setting (detailsNVDA).
func detailsOfNVDA(loc *nvdalocale.Locale, s NVDASettings, roles []string) []string {
	if !s.ReportDetails {
		return nil
	}
	var out []string
	for _, r := range roles {
		out = append(out, detailNVDA(loc, r))
	}
	return out
}

// detailNVDA is NVDA's "has …" for an aria-details target of kind k, in
// loc: "has comment", "has foot note" ("has %s" with the role's label), and
// "has details" for any other kind.
func detailNVDA(loc *nvdalocale.Locale, k string) string {
	switch k {
	case "comment":
		return nvdalocale.TF(loc, "", "has %s", nvdalocale.T(loc, "", "comment"))
	case "doc-footnote":
		return nvdalocale.TF(loc, "", "has %s", nvdalocale.T(loc, "", "foot note"))
	}
	return nvdalocale.T(loc, "", "has details")
}

// detailsNVDA is what NVDA's browse mode says of a field's aria-details,
// from kinds, the buffer's (BrowseField.BufferDetails): NVDA makes a set
// of them (gecko_ia2's _normalizeControlField), so each once. A Python
// set's order is not one to rely on; this takes comment, foot note,
// details, in loc.
func detailsNVDA(loc *nvdalocale.Locale, kinds []string) []string {
	var out []string
	for _, k := range []string{"comment", "doc-footnote", ""} {
		for _, d := range kinds {
			if d == k || (k == "" && d != "comment" && d != "doc-footnote") {
				out = append(out, detailNVDA(loc, k))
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

// objectRoleWordNVDA is e's role as NVDA speaks it for e as an object
// (getObjectSpeech: focus, focus entering it, object review, the mouse), in
// loc. A form, named or not, is "form landmark": Chromium gives every kForm
// node the xml-roles "form" (ax_platform_node_win.cc's IA2Role), which
// Ia2Web._get_landmark keeps as xmlRoles[0], so NVDAObject._get_roleText is
// the landmark's label and "landmark". An aria-roledescription still wins
// (Ia2Web._get_roleText). The browse mode buffer doesn't use this: its
// getControlFieldSpeech says "landmark" only for Role.LANDMARK
// (browseRoleWordNVDA).
func objectRoleWordNVDA(loc *nvdalocale.Locale, e element, r nvdaRole) string {
	if r.kind == "FORM" && e.role == "form" && deref(e.state.RoleDescription) == "" {
		return nvdalocale.T(loc, "aria", "form") + " " + nvdalocale.T(loc, "", "landmark")
	}
	return roleWordNVDA(loc, e, r)
}

// changedItemsNVDA is what NVDA says when e is still focused but has changed
// since before: its new value, then the state words it didn't have
// (including the negative ones, e.g. "not checked") when NVDA hears of a
// state change (stateChangeNVDA: not of aria-invalid or aria-autocomplete
// alone), compared with the states it last spoke (cached, its record of
// those Chromium changes silently; nil when they are before's). The record
// after it is given back.
func changedItemsNVDA(loc *nvdalocale.Locale, s NVDASettings, e, before element, cached *NVDACachedStates) ([]string, *NVDACachedStates) {
	if e.ignored {
		return nil, cached
	}
	r := roleOfNVDA(e)
	var out []string
	// An editable field's value change isn't spoken
	// (EditableTextWithAutoSelectDetection): its typed characters are.
	// A progress bar's isn't spoken here either: its value change event is
	// ProgressBar.event_valueChange's, which beeps or speaks a percentage,
	// or leaves it to the generic one that speaks the value (the session's
	// progress bar updates).
	if valueNVDA(e) != valueNVDA(before) && !slices.Contains(nvdaSilentValueRoles, r.kind) && !editableNVDA(e, r) && !progressBarNVDA(r.kind) {
		out = appendNonEmpty(out, valueNVDA(e))
	}
	spoken, heard, after := stateChangeNVDA(loc, s, e, before, cached)
	if heard {
		out = append(out, gainedStatesNVDA(loc, s, e, spoken)...)
	}
	// A changed aria-current is reported (ia2Web's IA2AttributeChange); none
	// at all says nothing.
	if deref(e.state.Current) != deref(before.state.Current) {
		out = appendNonEmpty(out, currentNVDA(loc, e.state.Current))
	}
	// A changed description is spoken (event_descriptionChange, with
	// OutputReason.CHANGE, whatever reportObjectDescriptions says): Chromium
	// fires EVENT_OBJECT_DESCRIPTIONCHANGE. None at all says nothing. One
	// changed to the name's text is still spoken: getObjectPropertiesSpeech
	// keeps it for CHANGE.
	if e.description != before.description {
		out = appendNonEmpty(out, e.description)
	}
	return out, after
}

// readOnlyByDefaultNVDA reports whether Chromium gives e
// STATE_SYSTEM_READONLY without a read-only restriction: its document
// structure roles (ShouldHaveReadonlyStateByDefault: article, definition,
// description list, document, image, list, list item, progress bar, the
// root web area, term, timer, toolbar, tooltip), unless it is richly
// editable or disabled (Chromium's restriction then is unavailable).
func readOnlyByDefaultNVDA(e element) bool {
	// Math NVDA has as a graphic is Chromium's math (kMath), not an image.
	if e.state.Editable || e.state.Disabled || e.state.MathGraphic {
		return false
	}
	switch e.role {
	case "article", "definition", "document", "frameDocument", "image", "img", "list", "listitem",
		"progressbar", "term", "timer", "toolbar", "tooltip", "DescriptionList":
		return true
	}
	return e.chromeRole == "DescriptionList" || e.chromeRole == "RootWebArea"
}

// nvdaState is one state word, with NVDA's State value, which orders them.
type nvdaState struct {
	order int
	word  string
}

// nvdaReason is why NVDA speaks an element's states (its OutputReason),
// which processAndLabelStates filters them by.
type nvdaReason int

const (
	// nvdaFocus: the element gained focus (OutputReason.FOCUS), and the
	// speech that uses the same rules.
	nvdaFocus nvdaReason = iota
	// nvdaChange: the element changed while focused, or while focus is
	// inside it (OutputReason.CHANGE; event_stateChange speaks the focus
	// and its focus ancestors). Only the focus has State.FOCUSED
	// (element.focused), which "not selected" and "not checked" need.
	nvdaChange
	// nvdaQuery: the user asked for it, NVDA+Tab or NVDA+Numpad5
	// (OutputReason.QUERY).
	nvdaQuery
	// nvdaSayAll: say all over objects reads it (OutputReason.SAYALL,
	// NVDA+B), and so does browse mode reading its buffer, by line,
	// character or word, say all, table navigation or quick navigation
	// (CARET, SAYALL or QUICKNAV): focus's rules, but no "not selected",
	// which only focus (or a change on the focus) says
	// (_processNegativeStates leaves it out for caret movement).
	nvdaSayAll
	// nvdaFocusEntered: focus moved into the element, an ancestor of the
	// focus (event_focusEntered, OutputReason.FOCUSENTERED): focus's rules,
	// but no "not selected"; "not checked" is still said.
	nvdaFocusEntered
	// nvdaMouse: the mouse entered the element (OutputReason.MOUSE):
	// focus's rules, but no "not selected", and a selected cell keeps its
	// "selected" though it is its table's only one (speech's rule for that
	// is focus's alone).
	nvdaMouse
)

// stateWordsNVDA are e's states as NVDA speaks them for reason, ordered by
// NVDA's State values, following its processAndLabelStates. The words are
// NVDA's state labels, in loc; set's reportLinkType and reportMultiSelect
// filter them.
//
// For a query, _processPositiveStates returns before its focus and change
// filters, so it keeps what they drop: "focused" (e.focused), "linked" (on
// every link), "modal", "off screen" (e.offscreen), "selected" on any role,
// "read only" on any role (Chromium's restriction, or its read only by
// default: readOnlyByDefaultNVDA) and a submenu item's expanded or
// collapsed state. "not selected" is said only for a focusable object
// (e.focusable) on focus, or on a change to the focus itself (e.focused),
// never for a query, focus entering it or the mouse
// (_processNegativeStates); "not checked" on all but a change to an object
// that isn't the focus; "not pressed" and "off" always.
func stateWordsNVDA(loc *nvdalocale.Locale, set NVDASettings, e element, r nvdaRole, reason nvdaReason) []string {
	ss := statesNVDA(loc, set, e, r, reason)
	out := make([]string, len(ss))
	for i, s := range ss {
		out[i] = s.word
	}
	return out
}

// statesNVDA are stateWordsNVDA's words (in loc) with their order, NVDA's
// State values, in that order.
func statesNVDA(loc *nvdalocale.Locale, set NVDASettings, e element, r nvdaRole, reason nvdaReason) []nvdaState {
	st := e.state
	change, query := reason == nvdaChange, reason == nvdaQuery
	var ss []nvdaState
	add := func(order int, word string) { ss = append(ss, nvdaState{order, word}) }
	if st.Disabled {
		add(0, "unavailable")
	}
	if query && e.focused {
		add(1, "focused")
	}
	// An option with no aria-selected is selectable and not selected to NVDA
	// too (Chrome exposes every option as selectable). A disabled one isn't
	// selectable (AXNodeData::IsSelectable: no STATE_SYSTEM_SELECTABLE) but
	// keeps STATE_SYSTEM_SELECTED, so NVDA neither says "not selected" for
	// it nor drops its "selected", both needing SELECTABLE.
	if st.Selected != nil || e.role == "option" {
		selected := st.Selected != nil && *st.Selected
		selectable := !st.Disabled
		silentWhenSelected := []string{"LISTITEM", "TREEVIEWITEM", "MENUITEM", "TABLEROW", "CHECKBOX"}
		negativeWhenNot := []string{"LISTITEM", "TREEVIEWITEM", "TABLEROW", "TABLECELL", "TABLECOLUMNHEADER", "TABLEROWHEADER", "CHECKBOX"}
		// getObjectPropertiesSpeech, for focus only: a selectable, focusable,
		// selected object whose selectionContainer (a cell's table) has
		// exactly one item selected drops SELECTED, the one selected item
		// being the focus. Of the roles not already silent, it decides for
		// a cell or header (a tab has no selectionContainer). A disabled one
		// isn't selectable in Chromium, so it keeps SELECTED.
		onlySelected := reason == nvdaFocus && e.nvdaSelectedCells == 1 && !st.Disabled &&
			slices.Contains([]string{"TABLECELL", "TABLECOLUMNHEADER", "TABLEROWHEADER"}, r.kind)
		// _processNegativeStates: negative SELECTED only for an object that
		// is SELECTABLE and FOCUSABLE (Chromium's focusable state: a grid row
		// with aria-selected but no tabindex isn't), for focus or a change
		// on the focus itself (State.FOCUSED; a focus ancestor
		// event_stateChange speaks never has it). Focus entering it, the
		// mouse, a query and browse mode leave it out.
		negative := selectable && e.focusable && (reason == nvdaFocus || change && e.focused)
		switch {
		case selected && onlySelected:
		case selected && (change || query || !selectable || !slices.Contains(silentWhenSelected, r.kind)):
			add(2, "selected")
		case !selected && negative && slices.Contains(negativeWhenNot, r.kind):
			add(2, "not selected")
		}
	}
	// aria-busy: Chromium's STATE_SYSTEM_BUSY (not on a document with
	// content), NVDA's busy.
	if st.Busy && r.kind != "DOCUMENT" {
		add(3, "busy")
	}
	// aria-pressed="mixed" is Chromium's CheckedState::kMixed, which it
	// gives NVDA as STATE_SYSTEM_MIXED (State.HALFCHECKED) on any role. NVDA
	// sets HALF_PRESSED only on its UIA path, so with none here it says "not
	// pressed" too (_processNegativeStates): "not pressed half checked".
	if r.kind == "TOGGLEBUTTON" {
		switch *st.Pressed {
		case "true":
			add(4, "pressed")
		case "mixed":
			add(4, "not pressed")
			add(6, "half checked")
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
				// _processNegativeStates: not on a change to an object
				// that isn't the focus (a focus ancestor).
				if !change || e.focused {
					add(5, "not checked")
				}
			}
		}
	}
	switch {
	case query && (st.ReadOnly || readOnlyByDefaultNVDA(e)):
		add(7, "read only")
	case st.ReadOnly && (behaviourKindNVDA(e, r) == "EDITABLETEXT" || r.kind == "CHECKBOX"):
		add(7, "read only")
	}
	// The popup NVDA says: Ia2Web._get_states maps IA2's haspopup through
	// aria.ariaHaspopupValuesToNVDAStates (true and menu stay HASPOPUP,
	// "subMenu"; dialog, grid, listbox and tree become the typed
	// HASPOPUP_DIALOG and so on), after IAccessible._get_states has dropped
	// HASPOPUP with AUTOCOMPLETE (the focus object only: the browse mode
	// buffer maps the popup in gecko_ia2._normalizeControlField with no
	// AUTOCOMPLETE check). On a combo box processAndLabelStates drops
	// only the generic HASPOPUP, so a typed one is still said: "opens list"
	// (popupNVDA gives a combo box Blink's implicit listbox).
	kind := popupNVDA(e)
	generic := kind == "true" || kind == "menu"
	if (st.Autocomplete != nil && !e.inBuffer) || (r.kind == "COMBOBOX" && generic) {
		kind = ""
	}
	popup := kind != ""
	// A menu item drops its expanded state only for the generic popup
	// (processAndLabelStates: State.HASPOPUP, from aria-haspopup true or
	// menu, "subMenu"); one opening a dialog, grid, list or tree keeps it, as
	// Ia2Web._get_states has made its popup HASPOPUP_DIALOG and the like. A
	// query keeps it for every value.
	submenu := popup && generic
	if st.Expanded != nil && (query || !(r.kind == "MENUITEM" && submenu)) {
		if *st.Expanded {
			add(8, "expanded")
		} else {
			add(9, "collapsed")
		}
	}
	if popup {
		switch kind {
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
	// A focusable editable generic element (a plain <div contenteditable>)
	// is a non-atomic text field root to Chromium (AXNodeData::IsTextField),
	// multi line as a contenteditable is, so IA2_STATE_MULTI_LINE
	// (ax_platform_node_win.cc), which CDP doesn't report for it: NVDA's
	// test_i7562 hears "section  multi line  editable".
	if st.Multiline || genericEditorNVDA(e, r) && !e.singleLine {
		add(20, "multi line")
	}
	// An editable root web area (designMode="on"), combo box (an <input>
	// with role="combobox" or a list) or focusable generic element (a plain
	// <div contenteditable>, a SECTION): Chromium's IA2_STATE_EDITABLE on a
	// focusable DOCUMENT, COMBOBOX or SECTION, whose EDITABLE NVDA drops
	// only on an EDITABLETEXT or an object that isn't focusable
	// (_processPositiveStates). A native Windows dialog's combo box (Win32)
	// has no IA2 states.
	// A browse mode field with Chromium's click action (gecko_ia2's
	// IAccessibleAction_click: State.CLICKABLE), kept with reportClickable
	// for a role not clickable by itself (_processPositiveStates'
	// clickableRoles): "Inbox  table  clickable  with 5 rows and 3 columns"
	// (NVDA's test_ariaTreeGrid_browseMode). A layout field says it on its
	// own instead (getTextInfoSpeech's inClickable, the session's
	// clickableSpeech).
	if e.inBuffer && e.clickable && set.ReportClickable && !slices.Contains(clickableRolesNVDA, r.kind) {
		add(25, "clickable")
	}
	if st.Editable && !st.Win32 && ((r.kind == "DOCUMENT" && e.chromeRole == "RootWebArea") || r.kind == "COMBOBOX" || genericEditorNVDA(e, r)) {
		add(26, "editable")
	}
	if query {
		// Chromium's STATE_SYSTEM_LINKED on every link, IA2_STATE_MODAL (a
		// modal dialog) and STATE_SYSTEM_OFFSCREEN.
		if r.kind == "LINK" {
			add(12, "linked")
		}
		if st.Modal {
			add(18, "modal")
		}
		if e.offscreen {
			add(22, "off screen")
		}
	}
	slices.SortStableFunc(ss, func(a, b nvdaState) int { return a.order - b.order })
	for i := range ss {
		ss[i].word = nvdalocale.T(loc, "", ss[i].word)
	}
	return ss
}

// notSortedNVDA is NVDA's "not sorted" in loc: State.SORTED's
// negativeDisplayString, _("not %s") % _("sorted").
func notSortedNVDA(loc *nvdalocale.Locale) string {
	return nvdalocale.TF(loc, "", "not %s", nvdalocale.T(loc, "", "sorted"))
}

// hasStateNVDA reports whether ss has a state of NVDA's value order.
func hasStateNVDA(ss []nvdaState, order int) bool {
	return slices.ContainsFunc(ss, func(st nvdaState) bool { return st.order == order })
}

// gainedStatesNVDA is what NVDA says of e's states on a change from was
// (OutputReason.CHANGE), in its state order: the words e has that was
// hadn't, and "not sorted" when was was sorted (aria-sort ascending,
// descending or other) and e isn't: _processNegativeStates adds
// State.SORTED to the negatives when a sorted state was lost and none is
// left (going from ascending to descending says only "sorted descending").
// Chromium tells NVDA of a header's sort change (SORT_CHANGED, an IA2
// attribute change). And "not checked" when was was half checked and e
// is neither checked nor half checked: _processNegativeStates adds
// State.CHECKED to the negatives then, whatever the role, so a toggle
// button going from mixed to not pressed says "not checked", and from
// mixed to pressed "pressed not checked".
func gainedStatesNVDA(loc *nvdalocale.Locale, s NVDASettings, e, was element) []string {
	was.focused = e.focused // the rules of e as it is now (State.FOCUSED)
	before := statesNVDA(loc, s, was, roleOfNVDA(was), nvdaChange)
	now := statesNVDA(loc, s, e, roleOfNVDA(e), nvdaChange)
	var ss []nvdaState
	for _, st := range now {
		if !slices.ContainsFunc(before, func(b nvdaState) bool { return b.word == st.word }) {
			ss = append(ss, st)
		}
	}
	if was.state.Sort != nil && e.state.Sort == nil {
		ss = append(ss, nvdaState{31, notSortedNVDA(loc)})
	}
	// State.HALFCHECKED (6) lost and no State.CHECKED (5) left; a "not
	// checked" e already has is among ss.
	if hasStateNVDA(before, 6) && !hasStateNVDA(now, 6) && !hasStateNVDA(now, 5) {
		ss = append(ss, nvdaState{5, nvdalocale.T(loc, "", "not checked")})
	}
	slices.SortStableFunc(ss, func(a, b nvdaState) int { return a.order - b.order })
	out := make([]string, len(ss))
	for i, st := range ss {
		out[i] = st.word
	}
	return out
}

// clickableRolesNVDA are the roles NVDA doesn't say "clickable" for, being
// clickable by themselves (controlTypes' clickableRoles).
var clickableRolesNVDA = []string{"LINK", "BUTTON", "CHECKBOX", "RADIOBUTTON", "TOGGLEBUTTON", "MENUITEM", "TAB",
	"SLIDER", "DOCUMENT", "CHECKMENUITEM", "RADIOMENUITEM"}
