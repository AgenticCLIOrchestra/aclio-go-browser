package preset

import (
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/agenticcliorchestra/aclio-go-browser/nvdalocale"
)

// NVDA's browse mode wording, from its source (speech.getControlFieldSpeech
// and textInfos.ControlField.getPresentationCategory): what NVDA says for the
// fields of its virtual buffer as the reading cursor enters and leaves them.

// BrowseField is one field (an element) of NVDA's browse mode virtual buffer,
// as the session builds it from Chromium's accessibility tree.
type BrowseField struct {
	Role string // ARIA role, as in FocusedElement.Role
	// ChromeRole is Chromium's internal role when Role stands in for one
	// (Date, ColorWell, …) or there is no ARIA role (DescriptionList), as
	// FocusedElement.ChromeRole: VoiceOver's role word (VoiceOverItem).
	ChromeRole string
	// HasURL is set when the element has a URL (Chromium's kLinked for an
	// anchor with an href): a DPUB link role is a link to K only then.
	HasURL      bool
	Name        string // accessible name
	Value       string
	Description string
	// AXState's DescriptionFromAria is set when the description came from
	// aria-description (NVDA's _description-from ARIA_DESCRIPTION, which
	// it tells, for Chromium, by the IA2 "description-from" object
	// attribute, which Chromium sets to "aria-description" only then):
	// with reportAriaDescription, spoken by line and in say all too, not
	// just on focus and quick navigation (see NVDABrowseDescription).
	AXState
	// Content is the field's text, for a field read as one piece (a link, a
	// button, a heading, …).
	Content string
	// ContentParts is Content in pieces when a named graphic inside the
	// field is a field of its own in NVDA's buffer (gecko_ia2 renders a
	// graphic's name as its text, its role kept): a link holding an image
	// with alt text and then text. Their texts, joined by spaces, are
	// Content. Nil when Content is plain text.
	ContentParts []BrowseContentPart
	Items        int  // a list: its items
	Rows         int  // a table: its rows
	Columns      int  // a table: its columns
	Editable     bool // takes typed text (a text field, a contenteditable)
	Nested       bool // inside another browse field (a dialog that is, say, a marker)
	// NameExplicit is set when the name doesn't come from the field's
	// content (Chromium's explicit-name: aria-label, aria-labelledby, a
	// <label>, <legend> or <caption>, a placeholder, a title, …).
	NameExplicit bool
	// Clickable is set when Chromium gives the field the "click" action
	// (NVDA's CLICKABLE state): it responds to mouse clicks itself and its
	// role has no other action (a link jumps, a button presses, a check box
	// checks, a text field activates), as a div with onclick.
	Clickable bool
	// LabelVisible is set when the element the name came from (the first of
	// a <label>, <legend> or aria-labelledby target, Chromium's labelled-by
	// relation) is rendered and has text, so the reader meets it as text.
	LabelVisible bool
	// LabelledByContent is set when an explicit name comes from an element
	// inside the field (its first labelled-by target: an aria-labelledby
	// pointing into it), NVDA's labelledByContent (gecko_ia2.cpp): its
	// buffer then leaves the name unsaid where the field says it with its
	// role (speech.py getControlFieldSpeech's general case), since its
	// content says it.
	LabelledByContent bool
	// Cell is where a table cell is in its table, nil for anything else and
	// for a cell outside a table with rows and columns.
	Cell *BrowseTableCell
	// InMenu is set when its nearest named ancestor is a menu: a menuitem
	// there that opens a popup is VoiceOver's "submenu".
	InMenu bool
	// InMenuGroup is set when its nearest named ancestor is a group whose
	// nearest named ancestor is a menu: a menuitem there that opens a dialog
	// is VoiceOver's "button", as in a menu.
	InMenuGroup bool
	// InTreeGrid is set for a row whose table is a treegrid: a tree view
	// item to NVDA (Chromium's ROLE_SYSTEM_OUTLINEITEM), whose start says
	// whether it is expanded or collapsed and its level (NVDABrowseEnter).
	InTreeGrid bool
	// BufferDetails are its aria-details targets' kinds as NVDA's page
	// buffer records them (gecko_ia2's fillVBufAriaDetails, the
	// detailsRoles attribute), which browse mode speaks instead of
	// AXState.Details (Chrome's details-roles, NVDA's object speech):
	// "comment" for a comment, "doc-footnote" for a footnote, "" for any
	// other target or one whose role the buffer doesn't learn; empty when
	// it has no aria-details (see the session's vbuf.bufferDetails).
	BufferDetails []string
	// VoiceOverImageAnnotation is as FocusedElement's, set (by the session)
	// in VoiceOver's own buffers and in NVDA's, whose Name it has already
	// augmented (VoiceOverImageName). In NVDA's, an image with it also has
	// Chrome on Windows' role description (NVDAUnlabeledImageRoleIn) as its
	// AXState.RoleDescription, which NVDA's buffer speaks as any.
	VoiceOverImageAnnotation VoiceOverImageAnnotation
}

// BrowseContentPart is a piece of a single-line field's content: text, or
// a graphic inside the field, its name as its text, its role text RoleText
// when Chrome gives it one: an unlabeled image's "Unlabeled graphic"
// (NVDAUnlabeledImageRoleIn), said in place of "graphic".
type BrowseContentPart struct {
	Text     string
	Graphic  bool
	RoleText string
}

// BrowseCategory is how NVDA presents a field in browse mode.
type BrowseCategory int

const (
	// BrowseLayout fields aren't announced: only their content is read.
	BrowseLayout BrowseCategory = iota
	// BrowseSingleLine fields are read as one piece with their role and
	// states: links, headings, buttons, form fields, graphics, ….
	BrowseSingleLine
	// BrowseContainer fields are announced when the cursor enters them
	// ("list with 3 items", "main landmark") and, except landmarks, when it
	// leaves them ("out of list").
	BrowseContainer
	// BrowseMarker fields are announced on entry only (a separator).
	BrowseMarker
	// BrowseCell fields are table cells: entering one says where it is
	// ("row 2", "column 3", its headers; see NVDABrowseCell), and leaving
	// it says nothing.
	BrowseCell
)

// BrowseReason is why NVDA reads a field in browse mode.
type BrowseReason int

const (
	// BrowseCaret is moving the reading cursor by line, or say all: the
	// field's role and states come before its content.
	BrowseCaret BrowseReason = iota
	// BrowseQuickNav is a quick navigation key or a focus change: the
	// content comes first.
	BrowseQuickNav
	// BrowseDetail is moving the reading cursor by character or word
	// (speech's extraDetail): a field entered says what it is, not its
	// text (the character or word follows), and a list item is announced
	// ("list item", "level 2").
	BrowseDetail
)

// browseElement is f as Announce's element, for the shared NVDA wording: a
// date, time or colour input with its Chromium role (nvdaInputRoles), so
// it is worded as on focus, a <math> with its own (MathMLMath), a
// <figcaption> with its own (Figcaption, NVDA's caption), a <canvas>
// with its own (Canvas: a graphic, or with fallback content a canvas) and a
// <dl> with its own (DescriptionList, NVDA's list).
func browseElement(f BrowseField) element {
	e := element{role: f.Role, name: f.Name, value: f.Value, description: f.Description, state: f.AXState, inTreeGrid: f.InTreeGrid, inBuffer: true, clickable: f.Clickable}
	if _, ok := nvdaInputRoles[f.ChromeRole]; ok || f.ChromeRole == "MathMLMath" || f.ChromeRole == "Figcaption" || f.ChromeRole == "Canvas" || f.ChromeRole == "DescriptionList" {
		e.chromeRole = f.ChromeRole
	}
	return e
}

// BrowseControlValue is f's value as Chromium's GetValueForControl gives it:
// a range's aria-valuetext when it has one, else its value; a colour well's
// "100% red 0% green 0% blue", not its hex.
func BrowseControlValue(f BrowseField) string {
	if t := deref(f.ValueText); t != "" {
		return t
	}
	return valueNVDA(browseElement(f))
}

// NVDABrowseRole is the name of NVDA's role for f in its buffer (a
// controlTypes.Role name: "LINK", "LISTITEM", "LANDMARK", …; "" for none),
// from how Chromium exposes f's role on Windows: what gecko_ia2's quick
// navigation searches match, as they search the role Chromium gives the
// buffer, not the ARIA role (a doc-noteref is a link, a doc-chapter a
// landmark).
func NVDABrowseRole(f BrowseField) string {
	return roleOfNVDA(browseElement(f)).kind
}

// VoiceOverBufferCategory is NVDABrowseCategory for the session's VoiceOver
// buffer, which lays its lines out by it: the roles NVDA has only from
// Chromium's Windows roles (a DPUB doc-* role, a table's <caption>, a
// <figcaption>, a <dl>'s list, a graphics-document, a scoped <header> or
// <footer>) are left without a role there, as they were before NVDA had
// them, so VoiceOver's reading doesn't change with NVDA's (its own buffer
// has a <dl> as a list, voIsList). An unnamed form stays layout there, as
// it was before NVDA's buffer had it as a section container. A
// graphics-symbol, NVDA's graphic (Chromium's ROLE_SYSTEM_GRAPHIC), is one
// item there whatever NVDA's settings, as VoiceOver gets it as an image.
func VoiceOverBufferCategory(s *NVDASettings, f BrowseField) BrowseCategory {
	if strings.HasPrefix(f.Role, "doc-") || f.Role == "caption" || f.ChromeRole == "Figcaption" || f.ChromeRole == "DescriptionList" ||
		f.Role == "graphics-document" || f.Role == "sectionheader" || f.Role == "sectionfooter" {
		f.Role, f.ChromeRole = "", ""
	}
	// A <canvas>, NVDA's graphic or canvas, stays the generic container it
	// was there; the session makes a named one without fallback content an
	// item of its own.
	if f.ChromeRole == "Canvas" {
		f.ChromeRole = ""
	}
	if f.Role == "form" && f.Name == "" && NVDABrowseRole(f) == "FORM" {
		return BrowseLayout
	}
	// A graphics-symbol is an AXImage to VoiceOver (Chromium's
	// nativeRoleFromAXRole:): one item, as an image is, named or not.
	if f.Role == "graphics-symbol" {
		return BrowseSingleLine
	}
	return NVDABrowseCategory(s, f)
}

// NVDABrowseCategory is how NVDA presents f in browse mode under settings s
// (nil for NVDA's defaults): a field whose document formatting setting is off
// (reportLinks, reportHeadings, …, reportArticles, off by default) is layout.
// A colour input is presented as the session's button (behaviourKindNVDA); a
// date input is a date editor, layout to NVDA, and a time input a grouping,
// their spin buttons single-line fields of their own.
func NVDABrowseCategory(s *NVDASettings, f BrowseField) BrowseCategory {
	e := browseElement(f)
	kind := behaviourKindNVDA(e, roleOfNVDA(e))
	if layoutNVDA(settingsOrDefaults(s), kind, f.Name, f.Role != "listbox" || f.ReadOnly) {
		return BrowseLayout
	}
	switch kind {
	case "TABLECELL", "TABLEROWHEADER", "TABLECOLUMNHEADER":
		if f.Cell != nil {
			return BrowseCell
		}
		return BrowseLayout
	case "DELETED_CONTENT", "INSERTED_CONTENT", // layout with reportRevisions off (layoutNVDA)
		"LINK", "HEADING", "BUTTON", "RADIOBUTTON", "CHECKBOX", "SWITCH", "GRAPHIC", "MENUITEM", "TAB",
		"COMBOBOX", "SLIDER", "SPINBUTTON", "PROGRESSBAR", "BUSY_INDICATOR", "TOGGLEBUTTON", "MENUBUTTON", "TREEVIEW",
		"CHECKMENUITEM", "RADIOMENUITEM":
		return BrowseSingleLine
	case "EDITABLETEXT":
		if f.Multiline {
			return BrowseContainer
		}
		return BrowseSingleLine
	case "LIST":
		if f.Role == "listbox" && !f.ReadOnly { // a list box takes focus; a plain (or read-only) list is a container
			return BrowseSingleLine
		}
		return BrowseContainer
	// A foot note (doc-footnote, Chromium's IA2_ROLE_FOOTNOTE) is a marker
	// (getPresentationCategory), announced on entry only.
	case "SEPARATOR", "MATH", "FOOTNOTE":
		return BrowseMarker
	case "DIALOG", "APPLICATION":
		if f.Nested {
			return BrowseMarker
		}
		return BrowseLayout
	case "GROUPING", "REGION":
		if f.Name == "" {
			return BrowseLayout
		}
		return BrowseContainer
	// A form, named or not: Chromium gives every kForm node the xml-roles
	// "form" (ax_platform_node_win.cc's IA2Role comment; Blink's
	// GetRoleStringForSerialization for a landmark, ui::IsLandmark), which
	// gecko_ia2's _normalizeControlField keeps as the landmark attribute
	// though an unnamed form is IA2_ROLE_SECTION: a container
	// (getPresentationCategory), layout with reportLandmarks off
	// (layoutNVDA).
	case "FORM":
		return BrowseContainer
	// A caption (a <figcaption> or a table's <caption>): layout with
	// reportFigures off (layoutNVDA).
	case "BLOCKQUOTE", "FIGURE", "TOOLBAR", "MENUBAR", "POPUPMENU", "TABLE", "ARTICLE", "LANDMARK", "INTERNALFRAME",
		"MARKED_CONTENT", "CAPTION":
		return BrowseContainer
	}
	if f.Editable {
		return BrowseContainer
	}
	return BrowseLayout
}

// nameIsContentNVDA reports whether NVDA's buffer takes f's name as its
// content (the Gecko / Chromium backend's nameIsContent): a link, button,
// toggle or menu button, menu item, graphic, heading or tab, and a check
// box or radio button whose label isn't visible elsewhere.
func nameIsContentNVDA(kind string, f BrowseField) bool {
	switch kind {
	case "LINK", "BUTTON", "TOGGLEBUTTON", "MENUBUTTON", "MENUITEM", "GRAPHIC", "HEADING", "TAB":
		return true
	case "APPLICATION", "DIALOG": // an embedded app (gecko_ia2's isEmbeddedApp), its contents not rendered
		return f.Nested
	case "CHECKBOX", "RADIOBUTTON":
		return !f.LabelVisible
	}
	return false
}

// NVDANameIsContent reports whether NVDA's buffer takes f's name as its
// content (gecko_ia2's nameIsContent; see nameIsContentNVDA): it then has no
// name attribute of f (gecko_ia2 adds one only when !nameIsContent), only its
// text. With an explicit name (aria-label, aria-labelledby: Chromium's
// explicit-name) the buffer renders that name as the field's text in place of
// its children (renderChildren is false for nameIsContent && nameIsExplicit),
// so a link's or button's own text isn't in the buffer at all.
func NVDANameIsContent(f BrowseField) bool {
	e := browseElement(f)
	return nameIsContentNVDA(behaviourKindNVDA(e, roleOfNVDA(e)), f)
}

// NVDAUsefulContent reports whether text is content NVDA's buffer counts
// (nodeHasUsefulContent): more than 3 characters, or one that isn't white
// space or a private use character (an icon font's glyph). A field whose
// name is its content shows its name instead of text that isn't.
func NVDAUsefulContent(text string) bool {
	if utf8.RuneCountInString(text) > 3 {
		return true
	}
	for _, r := range text {
		if !unicode.IsSpace(r) && !unicode.Is(unicode.Co, r) {
			return true
		}
	}
	return false
}

// NVDAAlwaysReportName reports whether NVDA says f's name as the reading
// cursor enters it by line or in say all (speech's alwaysReportName; quick
// navigation and focus always say it): a landmark or region's, and an
// explicit name (not taken from the field's content) that isn't its
// content and whose label isn't visible elsewhere, as an aria-label on a
// text field. A text field with a visible <label> doesn't repeat it: the
// label was read as text.
func NVDAAlwaysReportName(f BrowseField) bool {
	e := browseElement(f)
	kind := behaviourKindNVDA(e, roleOfNVDA(e))
	if kind == "LANDMARK" || kind == "REGION" {
		return true
	}
	if !f.NameExplicit || nameIsContentNVDA(kind, f) || kind == "TABLE" {
		return false
	}
	return f.Name == "" || !f.LabelVisible
}

// NVDAAnnouncedOnFocus reports whether f is a layout field NVDA's buffer
// still announces when a focus change or a quick navigation key takes the
// cursor into it (see NVDABrowseEnter): a named property page (a tab
// panel). getPresentationCategory leaves a property page as layout, named
// or not, but getControlFieldSpeech gives a named one's name and role on
// focus and quick navigation ("Details", "property page"); by line, and
// leaving it, NVDA says nothing.
func NVDAAnnouncedOnFocus(s *NVDASettings, f BrowseField) bool {
	return f.Name != "" && NVDABrowseRole(f) == "PROPERTYPAGE" && NVDABrowseCategory(s, f) == BrowseLayout
}

// NVDABrowseDescription is f's description as NVDA speaks it when the reading
// cursor enters f in browse mode for reason, under settings s (nil for NVDA's
// defaults; speech.getControlFieldSpeech): an aria-description, read as an
// annotation, for every reason with reportAriaDescription (on by default;
// _reportDescriptionAsAnnotation), any other (aria-describedby, title, or
// an aria-description with it off) only on quick navigation and focus, with
// reportObjectDescriptions on. A description that is the field's text isn't
// repeated (the buffer's descriptionIsContent, which an annotation too
// requires); one equal to the name is (only focus and object speech drop
// that).
func NVDABrowseDescription(s *NVDASettings, f BrowseField, reason BrowseReason) string {
	if f.Description == "" || f.Description == f.Content {
		return ""
	}
	set := settingsOrDefaults(s)
	if (set.ReportAriaDescription && f.DescriptionFromAria) || (reason == BrowseQuickNav && set.ReportObjectDescriptions) {
		return f.Description
	}
	return ""
}

// NVDABrowseEnter is what NVDA says when the reading cursor enters f in
// browse mode, for reason, in locale loc (nil for NVDA's own English) under
// settings s (nil for NVDA's defaults). A single-line field is read whole,
// its content included; a container or marker says what it is; a layout
// field says nothing but its aria-description, but for a named property
// page (a tab panel) on focus and quick navigation, its name and role
// (NVDAAnnouncedOnFocus).
func NVDABrowseEnter(loc *nvdalocale.Locale, s *NVDASettings, f BrowseField, reason BrowseReason) []string {
	set := settingsOrDefaults(s)
	e := browseElement(f)
	r := roleOfNVDA(e)
	role := browseRoleWordNVDA(loc, e, r, f)
	kind := behaviourKindNVDA(e, r) // a colour input behaves as the session's button
	states := stateWordsNVDA(loc, set, e, r, nvdaSayAll)
	level := ""
	if f.Level != nil && r.kind == "HEADING" {
		level = levelNVDA(loc, *f.Level)
	}
	shortcut := ""
	if set.ReportKeyboardShortcuts {
		shortcut = NVDAKeyboardShortcuts(loc, &set, deref(f.KeyShortcuts))
	}
	cat := NVDABrowseCategory(&set, f)
	description := NVDABrowseDescription(&set, f, reason)
	// By character or word, a list item is a marker
	// (getPresentationCategory's extraDetail), its level after its role.
	if reason == BrowseDetail && r.kind == "LISTITEM" && cat == BrowseLayout && set.ReportLists {
		if !NVDAAlwaysReportName(f) {
			f.Name = ""
		}
		out := appendNonEmpty(nil, f.Name, role)
		out = append(out, states...)
		out = appendNonEmpty(out, description)
		if f.Level != nil && set.ReportPositionInfo {
			out = append(out, levelNVDA(loc, *f.Level))
		}
		return out
	}
	switch {
	case reason == BrowseDetail:
		// The character or word read next is the text.
		f.Content, f.ContentParts = "", nil
	case (f.NameExplicit || !NVDAUsefulContent(f.Content)) && f.Name != "" && !f.Editable && nameIsContentNVDA(kind, f):
		// A field whose name is its content, named explicitly (a link with
		// an aria-label: gecko_ia2 doesn't render its children) or with no
		// useful text of its own (an icon button, its glyph a private use
		// character; a check box with an aria-label), shows its name as
		// its text, said once.
		f.Content, f.ContentParts = f.Name, nil
	}
	// By line or in say all, the name only when NVDA always reports it. A
	// table's never, but its buffer has the table's summary as text at its
	// start, on a line of its own (the session's tableSummary).
	if r.kind == "TABLE" {
		// NVDA's table case has no description at all.
		description = ""
	}
	if reason != BrowseQuickNav && !NVDAAlwaysReportName(f) {
		f.Name = ""
	}
	// On focus and by quick navigation, a named grouping, property page (a
	// tab panel), landmark or region entered says its name and role alone,
	// whatever its category: getControlFieldSpeech's special case comes
	// before any category check, so a property page, which
	// getPresentationCategory leaves as layout, says it too
	// (NVDAAnnouncedOnFocus). A grouping, landmark or region made layout by
	// its document formatting setting is left out here.
	if reason == BrowseQuickNav && f.Name != "" && (cat == BrowseContainer || r.kind == "PROPERTYPAGE") &&
		(r.kind == "GROUPING" || r.kind == "PROPERTYPAGE" || r.kind == "LANDMARK" || r.kind == "REGION") {
		return appendNonEmpty(nil, f.Name, role)
	}
	// The general cases leave out a name the field's own content gives
	// (labelledByContent: "It will be spoken by the subsequent controlFields
	// instead").
	if f.LabelledByContent {
		f.Name = ""
	}
	switch cat {
	case BrowseSingleLine:
		contentFirst := reason == BrowseQuickNav && !f.Editable &&
			kind != "EDITABLETEXT" && r.kind != "COMBOBOX" && r.kind != "TREEVIEW" && r.kind != "LIST"
		var out []string
		if contentFirst {
			out = append(out, browseContentNVDA(loc, &set, f, reason)...)
		}
		// A name taken from the field's content isn't an attribute of a
		// field whose name is its content (gecko_ia2 adds the name only
		// when !nameIsContent): its text is all that is read.
		if f.Name != f.Content && (f.NameExplicit || !nameIsContentNVDA(kind, f)) {
			out = appendNonEmpty(out, f.Name)
		}
		if r.kind == "LINK" { // a link's states come before its role
			out = append(out, states...)
			out = appendNonEmpty(out, role)
		} else {
			out = appendNonEmpty(out, role)
			out = append(out, states...)
		}
		out = appendNonEmpty(out, currentNVDA(loc, f.Current))
		out = append(out, detailsNVDA(loc, f.BufferDetails)...)
		value := valueNVDA(browseElement(f))
		// The buffer has no value of a field: gecko_ia2 renders a node's value
		// as its text only when it has no text of its own (a slider), so a
		// spin button with text (a date input's "mm") reads that alone.
		if value == f.Name || value == f.Content || slices.Contains(nvdaSilentValueRoles, r.kind) || (r.kind == "SPINBUTTON" && f.Content != "") {
			value = ""
		}
		if f.Value == "" && f.Content == "" {
			value = deref(f.Placeholder) // an empty field's placeholder, in its value's place
		}
		out = appendNonEmpty(out, value, description, level, shortcut)
		if !contentFirst {
			out = append(out, browseContentNVDA(loc, &set, f, reason)...)
		}
		if f.Invalid != nil {
			out = appendNonEmpty(out, deref(f.ErrorMessage))
		}
		return out
	case BrowseContainer:
		out := appendNonEmpty(nil, f.Name, role)
		out = append(out, states...)
		switch {
		case r.kind == "TABLE" && f.Rows > 0 && f.Columns > 0:
			out = append(out, rowAndColumnCountNVDA(loc, f.Rows, f.Columns))
		case r.kind == "LIST" && f.Items > 0:
			out = append(out, nvdalocale.TN(loc, "", "with %s item", "with %s items", f.Items, strconv.Itoa(f.Items)))
		}
		out = appendNonEmpty(out, currentNVDA(loc, f.Current))
		out = append(out, detailsNVDA(loc, f.BufferDetails)...)
		return appendNonEmpty(out, description, level)
	case BrowseMarker:
		// Math's role only by quick navigation and focus: by line, in say
		// all and by character or word (OutputReason.CARET, SAYALL),
		// getPropertiesSpeech leaves it out, MathCAT's speech following.
		if r.kind == "MATH" && reason != BrowseQuickNav {
			role = ""
		}
		out := appendNonEmpty(nil, f.Name, role)
		out = append(out, states...)
		out = appendNonEmpty(out, description)
		// An embedded application or dialog shows its name as its text,
		// after its role by line ("application", "Editor").
		if (r.kind == "APPLICATION" || r.kind == "DIALOG") && reason != BrowseQuickNav && f.Name != f.Content {
			out = appendNonEmpty(out, f.Content)
		}
		return out
	case BrowseCell:
		// As the first cell spoken in its table; NVDABrowseCell, given the
		// cell spoken before, leaves out what didn't change.
		out, _ := NVDABrowseCell(loc, &set, f, NVDATableCellState{})
		return out
	}
	// A field NVDA doesn't announce still says its aria-description as the
	// cursor enters it, with reportAriaDescription (speech's
	// _reportDescriptionAsAnnotation), after its details ("has details", "has
	// comment": hasDetails).
	var out []string
	out = append(out, detailsNVDA(loc, f.BufferDetails)...)
	if set.ReportAriaDescription && f.DescriptionFromAria {
		out = appendNonEmpty(out, description)
	}
	// A tree view item (a treegrid's row) then says whether it is expanded
	// or collapsed, and its level, without its role (getControlFieldSpeech's
	// special case for TREEVIEWITEM, its level not gated by any setting).
	if r.kind == "TREEVIEWITEM" {
		if f.Expanded != nil {
			out = append(out, nvdalocale.T(loc, "", map[bool]string{true: "expanded", false: "collapsed"}[*f.Expanded]))
		}
		if f.Level != nil {
			out = append(out, levelNVDA(loc, *f.Level))
		}
	}
	return out
}

// browseContentNVDA is f's content as NVDA reads it entering f for reason
// under settings set: its text, each graphic in it (ContentParts) a field of
// its own whose name is its text, said with its role "graphic" (none with
// reportGraphics off, the graphic then layout): after its text on quick
// navigation and focus (speech's _shouldSpeakContentFirst, the role at the
// graphic's end), before it by line and in say all.
func browseContentNVDA(loc *nvdalocale.Locale, set *NVDASettings, f BrowseField, reason BrowseReason) []string {
	if len(f.ContentParts) == 0 {
		return appendNonEmpty(nil, f.Content)
	}
	var out []string
	for _, p := range f.ContentParts {
		if !p.Graphic || !set.ReportGraphics {
			out = appendNonEmpty(out, p.Text)
			continue
		}
		role := p.RoleText
		if role == "" {
			role = roleLabelNVDA(loc, nvdaRole{"GRAPHIC", "graphic"})
		}
		if reason == BrowseQuickNav {
			out = appendNonEmpty(out, p.Text, role)
		} else {
			out = appendNonEmpty(out, role, p.Text)
		}
	}
	return out
}

// browseRoleWordNVDA is the role NVDA's buffer speaks for f: an unnamed
// form is Chromium's IA2_ROLE_SECTION (ax_platform_node_win.cc's IA2Role),
// "section" (getControlFieldSpeech speaks its role, not "form landmark",
// as it isn't Role.LANDMARK); a named one IA2_ROLE_FORM, "form".
func browseRoleWordNVDA(loc *nvdalocale.Locale, e element, r nvdaRole, f BrowseField) string {
	if r.kind == "FORM" && f.Name == "" && deref(e.state.RoleDescription) == "" {
		return roleLabelNVDA(loc, nvdaRole{"SECTION", "section"})
	}
	return roleWordNVDA(loc, e, r)
}

// NVDABrowseExit is what NVDA says when the reading cursor leaves f in browse
// mode: "out of list", "out of table", …, for a container that isn't a
// landmark, and nothing otherwise, in loc under settings s.
func NVDABrowseExit(loc *nvdalocale.Locale, s *NVDASettings, f BrowseField) []string {
	e := browseElement(f)
	r := roleOfNVDA(e)
	if NVDABrowseCategory(s, f) != BrowseContainer || r.kind == "LANDMARK" {
		return nil
	}
	role := browseRoleWordNVDA(loc, e, r, f)
	if role == "" {
		return nil
	}
	return []string{nvdalocale.TF(loc, "", "out of %s", role)}
}

// NVDABrowseExitDetail is what NVDA says when moving by character or word
// takes the reading cursor out of f (getControlFieldSpeech's
// speakExitForOther): "out of …" for a container, landmarks included, and
// for a single-line field ("out of link"); nothing for a marker, a list
// item or a cell.
func NVDABrowseExitDetail(loc *nvdalocale.Locale, s *NVDASettings, f BrowseField) []string {
	e := browseElement(f)
	r := roleOfNVDA(e)
	if c := NVDABrowseCategory(s, f); c != BrowseContainer && c != BrowseSingleLine {
		return nil
	}
	role := browseRoleWordNVDA(loc, e, r, f)
	if role == "" {
		return nil
	}
	return []string{nvdalocale.TF(loc, "", "out of %s", role)}
}

// NVDAShouldPassThrough reports whether NVDA switches from browse mode to
// focus mode by itself when focus lands on fe (browseMode.shouldPassThrough,
// for a focus change): anything editable (Chromium's editable state, which
// NVDA checks whatever the role: an edit field, or a contenteditable <div>,
// <p> or <h2> and what is inside it), and a widget NVDA can't operate in
// browse mode (a combo box, list box, slider, tab list, menu, tree, spin
// button, grid cell, …), a radio button, tab, menu item or option, or
// anything inside a toolbar. A list item, read-only by default in Chromium,
// stays in browse mode unless its list is focusable (#13221). NVDA decides
// on its focus object, fe's active descendant when fe has one
// (nvdaFocusObjectOf): a grid or tree grid whose active descendant is a
// row, a cell or a header switches.
func NVDAShouldPassThrough(fe *FocusedElement) bool {
	return shouldPassThroughNVDA(fe, true)
}

// NVDAMenuPopup reports whether fe is a menu to NVDA (Chromium's
// ROLE_SYSTEM_MENUPOPUP, NVDA's POPUPMENU): what a menuStart event moves
// NVDA's focus to (IAccessibleHandler.processMenuStartWinEvent: "menuStart
// on anything other than a menu is silly").
func NVDAMenuPopup(fe *FocusedElement) bool {
	if fe == nil || fe.Ignored {
		return false
	}
	return roleOfNVDA(elementOf(fe)).kind == "POPUPMENU"
}

// NVDAMenuFocus reports whether NVDA's focus fe is a menu or a menu item
// (ROLE_SYSTEM_MENUPOPUP or ROLE_SYSTEM_MENUITEM, which Chromium gives
// menuitem, menuitemcheckbox and menuitemradio alike): its active
// descendant when it has one, the object Chromium's focus event is for.
// After a focus event like that, processMenuStartWinEvent ignores a
// menuStart in the same batch ("Focus has already been set to a menu or
// menu item").
func NVDAMenuFocus(fe *FocusedElement) bool {
	fe = nvdaFocusOf(fe)
	if fe == nil {
		return false
	}
	e := elementOf(fe)
	if ad := fe.ActiveDescendant; ad != nil && !ad.Missing {
		e = descendantNVDA(fe, ad)
	}
	if e.ignored {
		return false
	}
	switch roleOfNVDA(e).kind {
	case "POPUPMENU", "MENUITEM", "CHECKMENUITEM", "RADIOMENUITEM":
		return true
	}
	return false
}

// NVDAShouldPassThroughOnActivate reports whether activating fe in browse
// mode (Enter or Space on it) focuses it and switches to focus mode instead
// of clicking it, as browseMode's _activatePosition does when
// shouldPassThrough (with no reason) holds: anything editable (Chromium's
// editable state, whatever the role: an edit field, or a contenteditable and
// what is inside it), or a widget
// NVDA can't operate in browse mode (a combo box, list box, option, slider,
// tab list, menu, tree, spin button, grid cell, …). Unlike on a focus change,
// a radio button, tab or menu item, or anything inside a toolbar, is clicked.
// So is a list item, read-only by default in Chromium (an option isn't),
// unless it has focus (fe.Focused) and its list is focusable (#13221).
func NVDAShouldPassThroughOnActivate(fe *FocusedElement) bool {
	return shouldPassThroughNVDA(fe, false)
}

// NVDAEscapeGoesToPage reports whether Escape in focus mode NVDA entered by
// itself reaches the page with NVDA staying in focus mode, rather than
// switching back to browse mode: when the focused element fe is a menu
// item, a check or radio menu item or a table cell (browseMode's
// IGNORE_DISABLE_PASS_THROUGH_WHEN_FOCUSED_ROLES, which
// script_disablePassThrough sends the key for: ARIA menus get Escape
// unconditionally, #3215). A column or row header isn't one. As NVDA tests
// api.getFocusObject(), fe's active descendant decides when it has one
// (nvdaFocusObjectOf): a grid's active cell.
func NVDAEscapeGoesToPage(fe *FocusedElement) bool {
	e, _, ok := nvdaFocusObjectOf(fe)
	if !ok {
		return false
	}
	switch behaviourKindNVDA(e, roleOfNVDA(e)) {
	case "MENUITEM", "RADIOMENUITEM", "CHECKMENUITEM", "TABLECELL":
		return true
	}
	return false
}

// alwaysPassThroughNVDA is browseMode's ALWAYS_SWITCH_TO_PASS_THROUGH_ROLES:
// widgets NVDA can't operate in browse mode.
var alwaysPassThroughNVDA = []string{"COMBOBOX", "EDITABLETEXT", "LIST", "LISTITEM", "SLIDER", "TABCONTROL", "MENUBAR",
	"POPUPMENU", "TREEVIEW", "TREEVIEWITEM", "SPINBUTTON", "TABLEROW", "TABLECELL", "TABLEROWHEADER", "TABLECOLUMNHEADER"}

// NVDAExpandableControl reports whether fe, the focusable element at the
// browse mode cursor, takes Alt+ArrowDown / Alt+ArrowUp itself, so NVDA
// hands it the key instead of moving by sentence (browseMode's
// _isExpandableControlAtCaret): a widget NVDA can't operate in browse mode,
// or one that is collapsed or expanded, has auto complete or a popup. fe's
// active descendant stands in for fe when it has one (nvdaFocusObjectOf):
// NVDA tests the innermost focusable field at its caret, and Chromium makes
// an active descendant focusable (IsLikelyARIAActiveDescendant), so this is
// right when the cursor is on the active item.
func NVDAExpandableControl(fe *FocusedElement) bool {
	e, _, ok := nvdaFocusObjectOf(fe)
	if !ok {
		return false
	}
	if slices.Contains(alwaysPassThroughNVDA, behaviourKindNVDA(e, roleOfNVDA(e))) {
		return true
	}
	return e.state.Expanded != nil || e.state.HasPopup != nil || e.state.Autocomplete != nil
}

// NVDACollapsedControl reports whether NVDA's focus object for fe, once fe
// is focused (its active descendant when it has one, nvdaFocusObjectOf), is
// collapsed: _collapseOrExpandControl_scriptHelper reads
// api.getFocusObject().states, so a collapsed active row switches to focus
// mode as a collapsed container does.
func NVDACollapsedControl(fe *FocusedElement) bool {
	e, _, ok := nvdaFocusObjectOf(fe)
	return ok && e.state.Expanded != nil && !*e.state.Expanded
}

// nvdaFocusObjectOf is NVDA's focus object for fe (nvdaFocusOf) as an
// element, with its ancestors, outermost first. That is fe's active
// descendant when it has one Chromium exposes, the object Chromium fires
// its focus event for (BrowserAccessibilityManager::GetActiveDescendant),
// its ancestors fe's, fe itself and its own inside fe (descendantNVDA: a
// tree grid's row is a tree view item); else fe, with its own. A missing,
// invisible or ignored active descendant leaves fe, as Chromium falls back
// to the container then. False when there is no focus object, or an
// ignored one.
func nvdaFocusObjectOf(fe *FocusedElement) (element, []ContextItem, bool) {
	fe = nvdaFocusOf(fe)
	if fe == nil || fe.Ignored {
		return element{}, nil, false
	}
	if ad := fe.ActiveDescendant; ad != nil && !ad.Missing && !ad.Ignored {
		ctx := append(append(slices.Clone(fe.Context), nvdaFocusAncestorOf(fe)), ad.Context...)
		return descendantNVDA(fe, ad), ctx, true
	}
	return elementOf(fe), fe.Context, true
}

// editableStateNVDA reports whether NVDA gets State.EDITABLE for e
// (IA2_STATE_EDITABLE): Chromium's editable state, which everything inside
// a contenteditable has, whatever its role, except where Chromium clears it
// (AXPlatformNodeWin::IA2State): on a tree item or list box option that is
// focusable (focusable; the Google Slides workaround for
// aria-activedescendant), and on a native <select>'s popup and options.
func editableStateNVDA(e element, focusable bool) bool {
	if !e.state.Editable {
		return false
	}
	switch e.chromeRole {
	case "MenuListPopup", "MenuListOption":
		return false
	}
	if e.role == "treeitem" || e.role == "option" {
		return !focusable
	}
	return true
}

// shouldPassThroughNVDA is browseMode.shouldPassThrough for fe: on a focus
// change (focus) or a manual activation. A focus change is decided on
// NVDA's focus object, fe's active descendant when it has one
// (nvdaFocusObjectOf), which has the focused state; an activation on fe.
func shouldPassThroughNVDA(fe *FocusedElement, focus bool) bool {
	fe = nvdaFocusOf(fe)
	if fe == nil || fe.Ignored {
		return false
	}
	e, ctx, focused := elementOf(fe), fe.Context, fe.Focused
	if focus {
		e, ctx, _ = nvdaFocusObjectOf(fe)
		focused = true
	}
	// A colour input as the session's button (behaviourKindNVDA); a date or
	// time input's spin button, NVDA's focus in its place (nvdaFocusOf), is
	// always passed through.
	r := nvdaRole{kind: behaviourKindNVDA(e, roleOfNVDA(e))}
	// EDITABLE and not UNAVAILABLE switches, whatever the role, ahead of the
	// focusable and read-only checks: a contenteditable <div>, <p> or <h2>
	// as well as an edit field.
	editable := r.kind == "EDITABLETEXT" || editableStateNVDA(e, focused)
	if editable && !e.state.Disabled {
		return true
	}
	always := alwaysPassThroughNVDA
	onFocus := []string{"LISTITEM", "RADIOBUTTON", "TAB", "MENUITEM", "RADIOMENUITEM", "CHECKMENUITEM"}
	// Read-only: a read-only restriction, or one of the roles Chromium makes
	// read-only by default on Windows (a plain list, a list item, …; not an
	// option).
	if e.state.ReadOnly || readOnlyByDefaultNVDA(e) {
		// #13221: a focused list item (it has the focused state, as on a
		// focus change, or as the item Enter or Space is on) whose list is
		// focusable is passed through, read-only as both are (Slack's
		// message list).
		if r.kind == "LISTITEM" && focused && len(ctx) > 0 {
			if p := ctx[len(ctx)-1]; contextRoleNVDA(p).kind == "LIST" && p.Focusable {
				return true
			}
		}
		if !slices.Contains([]string{"EDITABLETEXT", "COMBOBOX", "TABLEROW", "TABLECELL", "TABLEROWHEADER", "TABLECOLUMNHEADER"}, r.kind) {
			return false
		}
	}
	if slices.Contains(always, r.kind) || editableStateNVDA(e, focused) {
		return true
	}
	if !focus {
		return false
	}
	if slices.Contains(onFocus, r.kind) {
		return true
	}
	for _, c := range ctx {
		if c.Role == "toolbar" {
			return true
		}
	}
	return false
}
