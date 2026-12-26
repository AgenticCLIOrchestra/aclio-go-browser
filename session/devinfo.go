package session

import (
	"fmt"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// NVDA+F1 (globalCommands.script_navigatorObject_devInfo, category Tools):
// NVDA logs "Developer info for navigator object:" and the navigator
// object's devInfo, one item per line, at level INFO (NVDA's default
// loggingLevel, so it is logged), with activateLogViewer: logHandler
// activates the Log Viewer, moves its caret to the end of the log text and
// then writes the entry, so the caret lands on the entry's first line, its
// header ("{levelname} - {codepath} ({asctime}) - {threadName} ({thread}):",
// the time as %H:%M:%S.%03d).
//
// devInfo is, for a Chrome web object (an IAccessible2 object: each class
// appends to its base's):
//
//   - NVDAObject._get_devInfo: name, role (controlTypes.Role's name),
//     processID, roleText, states (controlTypes.State names, comma-joined),
//     isFocusable, hasFocus, Python object, Python class mro, description,
//     location (a RectLTWH), value (cut at 250 characters with
//     " (truncated)"), TextInfo, then the app module's devInfo
//     (appModuleHandler.AppModule._get_devInfo: NVDA has no app module for
//     Chrome, so the base AppModule, named "appModuleHandler").
//   - Window._get_devInfo: windowHandle, windowClassName
//     ('Chrome_RenderWidgetHostHWND'), windowControlID, windowStyle,
//     extendedWindowStyle, windowThreadID, windowText, displayText.
//   - IAccessible._get_devInfo: IAccessibleObject, IAccessibleChildID, the
//     event parameters, accName, accRole (oleacc's ROLE_ name), accState
//     (each oleacc STATE_ name whose bits are set, in oleacc's order, then
//     the number: STATE_SYSTEM_INDETERMINATE, an alias of MIXED, and
//     STATE_SYSTEM_VALID, 0x7FFFFFFF, come with them), accDescription,
//     accValue, and for IAccessible2 its windowHandle, uniqueID, role (an
//     oleacc ROLE_ or IA2_ROLE_ name), states (IA2_STATE_ names, then the
//     number), attributes (the raw "name:value;" string) and relations
//     ("<type> * <targets>", comma-joined).
//
// What NVDA gets from Chrome is what Chromium's AXPlatformNodeWin gives
// (ui/accessibility/platform/ax_platform_node_win.cc): MSAARole,
// ComputeIA2Role (0 meaning the MSAA role), MSAAState, ComputeIA2State,
// AXPlatformNodeBase::ComputeAttributes, get_uniqueID (negative),
// get_accValue (a link's URL, the document's URL) and
// AXPlatformRelationWin::EnumerateRelationships; NVDA's states are those
// mapped from them (IAccessibleHandler's IAccessibleStatesToNVDAStates and
// IAccessible2StatesToNVDAStates) with IAccessible's, ia2Web's and
// chromium.py's changes. The simulation builds them from the snapshot's
// node (its role, states, properties and relations) and the element's DOM
// (tag, CSS display, id, class, …).
//
// Values the simulation can't know are fixed stand-ins shaped as NVDA logs
// them (devInfoPlaceholders): the process, window and thread ids, the
// window's control id and styles, the Python object's and the COM
// pointer's addresses, the RPC binding handle; the IA2 unique id is the
// node's DOM node id, negated. Python prints a set's states in its hash
// order; the simulation gives them in controlTypes.State's order.

// devInfoPlaceholders are the stand-ins for what only a running Windows,
// Chrome and NVDA know.
const (
	devInfoProcessID     = 7412       // chrome.exe's process
	devInfoWindowHandle  = 1312346    // the Chrome_RenderWidgetHostHWND
	devInfoControlID     = 1159264    // its windowControlID
	devInfoWindowStyle   = 1445986304 // WS_CHILD | WS_VISIBLE | WS_CLIPSIBLINGS | WS_CLIPCHILDREN | …
	devInfoExStyle       = 32         // WS_EX_TRANSPARENT
	devInfoWindowThread  = 11592      // the window's thread
	devInfoNVDAThread    = 7316       // NVDA's MainThread, in the log entry's header
	devInfoObjectAddress = "0x000001F2C3D4E5F0"
	devInfoCOMPointer    = "<POINTER(IAccessible2) ptr=0x1f2c3d4e600 at 1f2c3e0a1c0>"
	devInfoBindingHandle = "c_long(1923456)"
	devInfoCodePath      = "globalCommands.GlobalCommands.script_navigatorObject_devInfo"
)

// oleaccStates are oleacc's STATE_ constants, in the module's order (the
// order NVDA lists the set ones in), STATE_SYSTEM_NORMAL (0) left out: it
// matches no bit.
var oleaccStates = []struct {
	name string
	bit  int
}{
	{"STATE_SYSTEM_UNAVAILABLE", 0x1}, {"STATE_SYSTEM_SELECTED", 0x2}, {"STATE_SYSTEM_FOCUSED", 0x4},
	{"STATE_SYSTEM_PRESSED", 0x8}, {"STATE_SYSTEM_CHECKED", 0x10}, {"STATE_SYSTEM_MIXED", 0x20},
	{"STATE_SYSTEM_INDETERMINATE", 0x20}, {"STATE_SYSTEM_READONLY", 0x40}, {"STATE_SYSTEM_HOTTRACKED", 0x80},
	{"STATE_SYSTEM_DEFAULT", 0x100}, {"STATE_SYSTEM_EXPANDED", 0x200}, {"STATE_SYSTEM_COLLAPSED", 0x400},
	{"STATE_SYSTEM_BUSY", 0x800}, {"STATE_SYSTEM_FLOATING", 0x1000}, {"STATE_SYSTEM_MARQUEED", 0x2000},
	{"STATE_SYSTEM_ANIMATED", 0x4000}, {"STATE_SYSTEM_INVISIBLE", 0x8000}, {"STATE_SYSTEM_OFFSCREEN", 0x10000},
	{"STATE_SYSTEM_SIZEABLE", 0x20000}, {"STATE_SYSTEM_MOVEABLE", 0x40000}, {"STATE_SYSTEM_SELFVOICING", 0x80000},
	{"STATE_SYSTEM_FOCUSABLE", 0x100000}, {"STATE_SYSTEM_SELECTABLE", 0x200000}, {"STATE_SYSTEM_LINKED", 0x400000},
	{"STATE_SYSTEM_TRAVERSED", 0x800000}, {"STATE_SYSTEM_MULTISELECTABLE", 0x1000000},
	{"STATE_SYSTEM_EXTSELECTABLE", 0x2000000}, {"STATE_SYSTEM_ALERT_LOW", 0x4000000},
	{"STATE_SYSTEM_ALERT_MEDIUM", 0x8000000}, {"STATE_SYSTEM_ALERT_HIGH", 0x10000000},
	{"STATE_SYSTEM_PROTECTED", 0x20000000}, {"STATE_SYSTEM_HASPOPUP", 0x40000000},
	{"STATE_SYSTEM_VALID", 0x7FFFFFFF},
}

// The oleacc states Chromium sets (MSAAState).
const (
	msaaUnavailable     = 0x1
	msaaSelected        = 0x2
	msaaFocused         = 0x4
	msaaPressed         = 0x8
	msaaChecked         = 0x10
	msaaMixed           = 0x20
	msaaReadOnly        = 0x40
	msaaExpanded        = 0x200
	msaaCollapsed       = 0x400
	msaaBusy            = 0x800
	msaaOffscreen       = 0x10000
	msaaFocusable       = 0x100000
	msaaSelectable      = 0x200000
	msaaLinked          = 0x400000
	msaaTraversed       = 0x800000
	msaaMultiselectable = 0x1000000
	msaaExtSelectable   = 0x2000000
	msaaProtected       = 0x20000000
	msaaHasPopup        = 0x40000000
)

// ia2States are IAccessible2's IA2_STATE_ constants, in its type library's
// order.
var ia2States = []struct {
	name string
	bit  int
}{
	{"IA2_STATE_ACTIVE", 0x1}, {"IA2_STATE_ARMED", 0x2}, {"IA2_STATE_DEFUNCT", 0x4}, {"IA2_STATE_EDITABLE", 0x8},
	{"IA2_STATE_HORIZONTAL", 0x10}, {"IA2_STATE_ICONIFIED", 0x20}, {"IA2_STATE_INVALID_ENTRY", 0x40},
	{"IA2_STATE_MANAGES_DESCENDANTS", 0x80}, {"IA2_STATE_MODAL", 0x100}, {"IA2_STATE_MULTI_LINE", 0x200},
	{"IA2_STATE_OPAQUE", 0x400}, {"IA2_STATE_REQUIRED", 0x800}, {"IA2_STATE_SELECTABLE_TEXT", 0x1000},
	{"IA2_STATE_SINGLE_LINE", 0x2000}, {"IA2_STATE_STALE", 0x4000}, {"IA2_STATE_SUPPORTS_AUTOCOMPLETION", 0x8000},
	{"IA2_STATE_TRANSIENT", 0x10000}, {"IA2_STATE_VERTICAL", 0x20000}, {"IA2_STATE_CHECKABLE", 0x40000},
	{"IA2_STATE_PINNED", 0x80000},
}

const (
	ia2Editable       = 0x8
	ia2Horizontal     = 0x10
	ia2InvalidEntry   = 0x40
	ia2Modal          = 0x100
	ia2MultiLine      = 0x200
	ia2Opaque         = 0x400
	ia2Required       = 0x800
	ia2SelectableText = 0x1000
	ia2SingleLine     = 0x2000
	ia2Autocompletion = 0x8000
	ia2Vertical       = 0x20000
	ia2Checkable      = 0x40000
)

// nvdaStateOrder is controlTypes.State's members in value order: the order
// the simulation lists an object's states in.
var nvdaStateOrder = []string{
	"UNAVAILABLE", "FOCUSED", "SELECTED", "BUSY", "PRESSED", "CHECKED", "HALFCHECKED", "READONLY",
	"EXPANDED", "COLLAPSED", "INVISIBLE", "VISITED", "LINKED", "HASPOPUP", "PROTECTED", "REQUIRED",
	"DEFUNCT", "INVALID_ENTRY", "MODAL", "AUTOCOMPLETE", "MULTILINE", "ICONIFIED", "OFFSCREEN",
	"SELECTABLE", "FOCUSABLE", "CLICKABLE", "EDITABLE", "CHECKABLE", "DRAGGABLE", "DRAGGING",
	"DROPTARGET", "SORTED", "SORTED_ASCENDING", "SORTED_DESCENDING", "HASLONGDESC", "PINNED",
	"HASFORMULA", "HASCOMMENT", "OBSCURED", "CROPPED", "OVERFLOWING", "UNLOCKED", "HAS_ARIA_DETAILS",
	"HASNOTE", "INDETERMINATE", "HALF_PRESSED", "ON", "HASPOPUP_DIALOG", "HASPOPUP_GRID",
	"HASPOPUP_LIST", "HASPOPUP_TREE", "INTERNAL_LINK", "MULTISELECTABLE",
}

// IAccessibleHandler's IAccessibleStatesToNVDAStates and
// IAccessible2StatesToNVDAStates.
var (
	msaaToNVDA = []struct {
		bit   int
		state string
	}{
		{msaaTraversed, "VISITED"}, {msaaUnavailable, "UNAVAILABLE"}, {msaaFocused, "FOCUSED"},
		{msaaSelected, "SELECTED"}, {msaaBusy, "BUSY"}, {msaaPressed, "PRESSED"}, {msaaChecked, "CHECKED"},
		{msaaMixed, "HALFCHECKED"}, {msaaReadOnly, "READONLY"}, {msaaExpanded, "EXPANDED"},
		{msaaCollapsed, "COLLAPSED"}, {msaaOffscreen, "OFFSCREEN"}, {0x8000, "INVISIBLE"},
		{msaaLinked, "LINKED"}, {msaaHasPopup, "HASPOPUP"}, {msaaProtected, "PROTECTED"},
		{msaaSelectable, "SELECTABLE"}, {msaaFocusable, "FOCUSABLE"}, {msaaMultiselectable, "MULTISELECTABLE"},
	}
	ia2ToNVDA = []struct {
		bit   int
		state string
	}{
		{ia2Required, "REQUIRED"}, {0x4, "DEFUNCT"}, {ia2InvalidEntry, "INVALID_ENTRY"}, {ia2Modal, "MODAL"},
		{ia2Autocompletion, "AUTOCOMPLETE"}, {ia2MultiLine, "MULTILINE"}, {0x20, "ICONIFIED"},
		{ia2Editable, "EDITABLE"}, {0x80000, "PINNED"}, {ia2Checkable, "CHECKABLE"},
	}
)

// chromiumRole is Chromium's MSAA role (an oleacc ROLE_SYSTEM_ name) and
// IA2 role (an IA2_ROLE_ name, "" when ComputeIA2Role gives 0, so that
// IAccessible2::role is the MSAA role) for a role.
type chromiumRole struct{ msaa, ia2 string }

// chromiumRoles are MSAARole and ComputeIA2Role for the roles the snapshot
// gives (ARIA roles as CDP names them, and Chromium's internal roles).
var chromiumRoles = map[string]chromiumRole{
	"alert": {"ROLE_SYSTEM_ALERT", ""}, "alertdialog": {"ROLE_SYSTEM_DIALOG", ""},
	"application": {"ROLE_SYSTEM_APPLICATION", ""}, "article": {"ROLE_SYSTEM_DOCUMENT", ""},
	"banner": {"ROLE_SYSTEM_GROUPING", "IA2_ROLE_LANDMARK"}, "blockquote": {"ROLE_SYSTEM_GROUPING", "IA2_ROLE_BLOCK_QUOTE"},
	"button": {"ROLE_SYSTEM_PUSHBUTTON", ""}, "caption": {"ROLE_SYSTEM_GROUPING", "IA2_ROLE_CAPTION"},
	"cell": {"ROLE_SYSTEM_CELL", ""}, "checkbox": {"ROLE_SYSTEM_CHECKBUTTON", ""},
	"code": {"ROLE_SYSTEM_TEXT", "IA2_ROLE_TEXT_FRAME"}, "columnheader": {"ROLE_SYSTEM_COLUMNHEADER", ""},
	"combobox": {"ROLE_SYSTEM_COMBOBOX", ""}, "comment": {"ROLE_SYSTEM_GROUPING", "IA2_ROLE_COMMENT"},
	"complementary": {"ROLE_SYSTEM_GROUPING", "IA2_ROLE_LANDMARK"}, "contentinfo": {"ROLE_SYSTEM_GROUPING", "IA2_ROLE_LANDMARK"},
	"definition": {"ROLE_SYSTEM_GROUPING", ""}, "deletion": {"ROLE_SYSTEM_GROUPING", "IA2_ROLE_CONTENT_DELETION"},
	"dialog": {"ROLE_SYSTEM_DIALOG", ""}, "document": {"ROLE_SYSTEM_DOCUMENT", ""},
	"emphasis": {"ROLE_SYSTEM_TEXT", "IA2_ROLE_TEXT_FRAME"}, "feed": {"ROLE_SYSTEM_GROUPING", ""},
	"figure": {"ROLE_SYSTEM_GROUPING", ""}, "generic": {"ROLE_SYSTEM_GROUPING", "IA2_ROLE_SECTION"},
	"grid": {"ROLE_SYSTEM_TABLE", ""}, "gridcell": {"ROLE_SYSTEM_CELL", ""}, "group": {"ROLE_SYSTEM_GROUPING", ""},
	"heading": {"ROLE_SYSTEM_GROUPING", "IA2_ROLE_HEADING"}, "iframe": {"ROLE_SYSTEM_DOCUMENT", "IA2_ROLE_INTERNAL_FRAME"},
	"image": {"ROLE_SYSTEM_GRAPHIC", ""}, "img": {"ROLE_SYSTEM_GRAPHIC", ""},
	"insertion": {"ROLE_SYSTEM_GROUPING", "IA2_ROLE_CONTENT_INSERTION"}, "link": {"ROLE_SYSTEM_LINK", ""},
	"list": {"ROLE_SYSTEM_LIST", ""}, "listbox": {"ROLE_SYSTEM_LIST", ""}, "listitem": {"ROLE_SYSTEM_LISTITEM", ""},
	"log": {"ROLE_SYSTEM_GROUPING", ""}, "main": {"ROLE_SYSTEM_GROUPING", "IA2_ROLE_LANDMARK"},
	"mark": {"ROLE_SYSTEM_GROUPING", "IA2_ROLE_MARK"}, "marquee": {"ROLE_SYSTEM_ANIMATION", ""},
	"math": {"ROLE_SYSTEM_EQUATION", ""}, "menu": {"ROLE_SYSTEM_MENUPOPUP", ""}, "menubar": {"ROLE_SYSTEM_MENUBAR", ""},
	"menuitem": {"ROLE_SYSTEM_MENUITEM", ""}, "menuitemcheckbox": {"ROLE_SYSTEM_MENUITEM", "IA2_ROLE_CHECK_MENU_ITEM"},
	"menuitemradio": {"ROLE_SYSTEM_MENUITEM", "IA2_ROLE_RADIO_MENU_ITEM"}, "meter": {"ROLE_SYSTEM_PROGRESSBAR", ""},
	"navigation": {"ROLE_SYSTEM_GROUPING", "IA2_ROLE_LANDMARK"}, "note": {"ROLE_SYSTEM_GROUPING", "IA2_ROLE_NOTE"},
	"option": {"ROLE_SYSTEM_LISTITEM", ""}, "paragraph": {"ROLE_SYSTEM_GROUPING", "IA2_ROLE_PARAGRAPH"},
	"progressbar": {"ROLE_SYSTEM_PROGRESSBAR", ""}, "radio": {"ROLE_SYSTEM_RADIOBUTTON", ""},
	"radiogroup": {"ROLE_SYSTEM_GROUPING", ""}, "region": {"ROLE_SYSTEM_PANE", "IA2_ROLE_LANDMARK"},
	"row": {"ROLE_SYSTEM_ROW", ""}, "rowgroup": {"ROLE_SYSTEM_GROUPING", ""}, "rowheader": {"ROLE_SYSTEM_ROWHEADER", ""},
	"scrollbar": {"ROLE_SYSTEM_SCROLLBAR", ""}, "search": {"ROLE_SYSTEM_GROUPING", "IA2_ROLE_LANDMARK"},
	"searchbox": {"ROLE_SYSTEM_TEXT", ""}, "separator": {"ROLE_SYSTEM_SEPARATOR", ""},
	"slider": {"ROLE_SYSTEM_SLIDER", ""}, "spinbutton": {"ROLE_SYSTEM_SPINBUTTON", ""},
	"status": {"ROLE_SYSTEM_STATUSBAR", ""}, "strong": {"ROLE_SYSTEM_TEXT", "IA2_ROLE_TEXT_FRAME"},
	"subscript": {"ROLE_SYSTEM_GROUPING", "IA2_ROLE_TEXT_FRAME"}, "suggestion": {"ROLE_SYSTEM_GROUPING", "IA2_ROLE_SUGGESTION"},
	"superscript": {"ROLE_SYSTEM_GROUPING", "IA2_ROLE_TEXT_FRAME"}, "switch": {"ROLE_SYSTEM_CHECKBUTTON", "IA2_ROLE_TOGGLE_BUTTON"},
	"tab": {"ROLE_SYSTEM_PAGETAB", ""}, "table": {"ROLE_SYSTEM_TABLE", ""}, "tablist": {"ROLE_SYSTEM_PAGETABLIST", ""},
	"tabpanel": {"ROLE_SYSTEM_PROPERTYPAGE", ""}, "term": {"ROLE_SYSTEM_LISTITEM", "IA2_ROLE_TEXT_FRAME"},
	"textbox": {"ROLE_SYSTEM_TEXT", ""}, "time": {"ROLE_SYSTEM_GROUPING", "IA2_ROLE_TEXT_FRAME"},
	"timer": {"ROLE_SYSTEM_CLOCK", ""}, "toolbar": {"ROLE_SYSTEM_TOOLBAR", ""}, "tooltip": {"ROLE_SYSTEM_TOOLTIP", ""},
	"tree": {"ROLE_SYSTEM_OUTLINE", ""}, "treegrid": {"ROLE_SYSTEM_OUTLINE", ""}, "treeitem": {"ROLE_SYSTEM_OUTLINEITEM", ""},
	// WAI-ARIA Graphics and scoped <header> / <footer> (MSAARole's
	// kGraphicsSymbol, kGraphicsDocument, kSectionHeader, kSectionFooter).
	"graphics-symbol": {"ROLE_SYSTEM_GRAPHIC", ""}, "graphics-document": {"ROLE_SYSTEM_DOCUMENT", ""},
	"sectionheader": {"ROLE_SYSTEM_GROUPING", ""}, "sectionfooter": {"ROLE_SYSTEM_GROUPING", ""},
	// ARIA DPUB roles (MSAARole's and ComputeIA2Role's kDoc… cases).
	"doc-cover":    {"ROLE_SYSTEM_GRAPHIC", ""},
	"doc-backlink": {"ROLE_SYSTEM_LINK", ""}, "doc-biblioref": {"ROLE_SYSTEM_LINK", ""},
	"doc-glossref": {"ROLE_SYSTEM_LINK", ""}, "doc-noteref": {"ROLE_SYSTEM_LINK", ""},
	"doc-biblioentry": {"ROLE_SYSTEM_LISTITEM", ""}, "doc-endnote": {"ROLE_SYSTEM_LISTITEM", ""},
	"doc-footnote":   {"ROLE_SYSTEM_LISTITEM", "IA2_ROLE_FOOTNOTE"},
	"doc-pagebreak":  {"ROLE_SYSTEM_SEPARATOR", ""},
	"doc-pagefooter": {"ROLE_SYSTEM_GROUPING", "IA2_ROLE_FOOTER"}, "doc-pageheader": {"ROLE_SYSTEM_GROUPING", "IA2_ROLE_HEADER"},
	"doc-subtitle": {"ROLE_SYSTEM_GROUPING", "IA2_ROLE_HEADING"},
	"doc-tip":      {"ROLE_SYSTEM_GROUPING", "IA2_ROLE_NOTE"}, "doc-notice": {"ROLE_SYSTEM_GROUPING", "IA2_ROLE_NOTE"},
	"doc-acknowledgments": dpubLandmark, "doc-afterword": dpubLandmark, "doc-appendix": dpubLandmark,
	"doc-bibliography": dpubLandmark, "doc-chapter": dpubLandmark, "doc-conclusion": dpubLandmark,
	"doc-credits": dpubLandmark, "doc-endnotes": dpubLandmark, "doc-epilogue": dpubLandmark,
	"doc-errata": dpubLandmark, "doc-foreword": dpubLandmark, "doc-glossary": dpubLandmark,
	"doc-index": dpubLandmark, "doc-introduction": dpubLandmark, "doc-pagelist": dpubLandmark,
	"doc-part": dpubLandmark, "doc-preface": dpubLandmark, "doc-prologue": dpubLandmark, "doc-toc": dpubLandmark,
	"doc-abstract": dpubSection, "doc-colophon": dpubSection, "doc-credit": dpubSection,
	"doc-dedication": dpubSection, "doc-epigraph": dpubSection, "doc-example": dpubSection,
	"doc-pullquote": dpubSection, "doc-qna": dpubSection,
	// Chromium's internal roles.
	"RootWebArea": {"ROLE_SYSTEM_DOCUMENT", ""}, "StaticText": {"ROLE_SYSTEM_STATICTEXT", ""},
	"InlineTextBox": {"ROLE_SYSTEM_STATICTEXT", ""}, "LineBreak": {"ROLE_SYSTEM_WHITESPACE", ""},
	"LabelText": {"ROLE_SYSTEM_TEXT", "IA2_ROLE_LABEL"}, "Legend": {"ROLE_SYSTEM_TEXT", "IA2_ROLE_LABEL"},
	"Abbr": {"ROLE_SYSTEM_TEXT", "IA2_ROLE_TEXT_FRAME"}, "Canvas": {"ROLE_SYSTEM_GRAPHIC", ""},
	"Video": {"ROLE_SYSTEM_GROUPING", ""}, "Audio": {"ROLE_SYSTEM_GROUPING", ""},
	"Iframe": {"ROLE_SYSTEM_DOCUMENT", "IA2_ROLE_INTERNAL_FRAME"}, "Date": {"ROLE_SYSTEM_DROPLIST", "IA2_ROLE_DATE_EDITOR"},
	"DateTime": {"ROLE_SYSTEM_DROPLIST", "IA2_ROLE_DATE_EDITOR"}, "InputTime": {"ROLE_SYSTEM_GROUPING", ""},
	"ColorWell": {"ROLE_SYSTEM_TEXT", "IA2_ROLE_COLOR_CHOOSER"}, "MathMLMath": {"ROLE_SYSTEM_EQUATION", ""},
	"DescriptionList": {"ROLE_SYSTEM_LIST", ""}, "Figcaption": {"ROLE_SYSTEM_GROUPING", "IA2_ROLE_CAPTION"},
	"Details": {"ROLE_SYSTEM_GROUPING", ""}, "Ruby": {"ROLE_SYSTEM_GROUPING", "IA2_ROLE_SECTION"},
	"EmbeddedObject": {"ROLE_SYSTEM_CLIENT", "IA2_ROLE_EMBEDDED_OBJECT"}, "PluginObject": {"ROLE_SYSTEM_CLIENT", "IA2_ROLE_EMBEDDED_OBJECT"},
}

// dpubLandmark and dpubSection are Chromium's roles for the DPUB landmark
// roles (doc-chapter, …) and its section ones (doc-abstract, …).
var (
	dpubLandmark = chromiumRole{"ROLE_SYSTEM_GROUPING", "IA2_ROLE_LANDMARK"}
	dpubSection  = chromiumRole{"ROLE_SYSTEM_GROUPING", "IA2_ROLE_SECTION"}
)

// chromiumLink reports whether key is one of Chromium's link roles
// (ui::IsLink: link, doc-backlink, doc-biblioref, doc-glossref,
// doc-noteref), which get their URL as their accValue and a link-target
// attribute. STATE_SYSTEM_LINKED is kLink's always, the others' only for an
// anchor with an href (State::kLinked).
func chromiumLink(key string) bool {
	switch key {
	case "link", "doc-backlink", "doc-biblioref", "doc-glossref", "doc-noteref":
		return true
	}
	return false
}

// readOnlyByDefault are the roles Chromium gives STATE_SYSTEM_READONLY
// unless richly editable (ShouldHaveReadonlyStateByDefault).
var readOnlyByDefault = []string{"article", "definition", "list", "DescriptionList", "document", "RootWebArea",
	"image", "img", "listitem", "progressbar", "term", "timer", "toolbar", "tooltip"}

// devInfoRelation is one of an object's IA2 relations: its type and
// target count.
type devInfoRelation struct {
	kind    string
	targets int
}

// devInfoObject is what NVDA+F1 logs of an object.
type devInfoObject struct {
	name        *string // IAccessible::accName (nil: Chromium has none, S_FALSE)
	role        string  // NVDA's role (controlTypes.Role's name)
	roleText    *string // aria-roledescription
	description *string
	value       *string // NVDAObject.value (nil: None)
	accValue    string
	location    *[4]int // left, top, width, height in screen pixels; nil: none
	pyClass     devInfoClass
	appVersion  string // Chrome's version, as its file's product version
	accRole     string
	accState    int
	ia2Role     string // "" means the MSAA role
	ia2State    int
	attributes  string // the IA2 attribute string, "" for none
	relations   []devInfoRelation
	uniqueID    int    // IAccessible2::uniqueID (negative)
	linkInPage  bool   // a link to a place in its own page (ia2Web's linkType: INTERNAL_LINK)
	gridcell    bool   // xml-roles has gridcell (ia2Web adds FOCUSABLE)
	haspopup    string // the haspopup attribute's value
	sort        string // the sort attribute's value
}

// devInfoClass is the class NVDA makes of a Chrome object (NVDAObjects'
// DynamicNVDAObjectType from IAccessible's, chromium's and ia2Web's
// overlay classes): their single base when one class covers the rest.
type devInfoClass int

const (
	classIa2Web devInfoClass = iota
	classDocument
	classEditor
	classEditorChunk
	classToggleButton
	classSwitch
	classTreegrid
)

// devInfoMRO is each class's __mro__, by module and class name.
var devInfoMRO = func() map[devInfoClass][]string {
	tail := []string{"NVDAObjects.IAccessible.ia2Web.Ia2Web", "NVDAObjects.IAccessible.IAccessible",
		"NVDAObjects.window.Window", "NVDAObjects.NVDAObject"}
	base := []string{"documentBase.TextContainerObject", "baseObject.ScriptableObject",
		"baseObject.AutoPropertyObject", "garbageHandler.TrackedObject", "object"}
	join := func(parts ...[]string) []string { return slices.Concat(parts...) }
	return map[devInfoClass][]string{
		classIa2Web:       join(tail, base),
		classDocument:     join([]string{"NVDAObjects.IAccessible.chromium.Document", "NVDAObjects.IAccessible.ia2Web.Document"}, tail, base),
		classEditorChunk:  join([]string{"NVDAObjects.IAccessible.ia2Web.EditorChunk"}, tail, base),
		classToggleButton: join([]string{"NVDAObjects.IAccessible.chromium.ToggleButton"}, tail, base),
		classSwitch:       join([]string{"NVDAObjects.IAccessible.ia2Web.Switch"}, tail, base),
		classTreegrid:     join([]string{"NVDAObjects.IAccessible.ia2Web.Treegrid"}, tail, base),
		// ia2Web.Editor(Ia2Web, documentBase.DocumentWithTableNavigation):
		// C3 puts DocumentWithTableNavigation after NVDAObject.
		classEditor: join([]string{"NVDAObjects.IAccessible.chromium.Editor", "NVDAObjects.IAccessible.ia2Web.Editor"},
			tail, []string{"documentBase.DocumentWithTableNavigation"}, base),
	}
}()

// pyRepr is Python's repr of string s.
func pyRepr(s string) string {
	q := '\''
	if strings.ContainsRune(s, '\'') && !strings.ContainsRune(s, '"') {
		q = '"'
	}
	var b strings.Builder
	b.WriteRune(q)
	for _, r := range s {
		switch {
		case r == '\\' || r == q:
			b.WriteRune('\\')
			b.WriteRune(r)
		case r == '\n':
			b.WriteString(`\n`)
		case r == '\r':
			b.WriteString(`\r`)
		case r == '\t':
			b.WriteString(`\t`)
		case r == ' ' || unicode.IsPrint(r):
			b.WriteRune(r)
		case r < 0x100:
			fmt.Fprintf(&b, `\x%02x`, r)
		case r < 0x10000:
			fmt.Fprintf(&b, `\u%04x`, r)
		default:
			fmt.Fprintf(&b, `\U%08x`, r)
		}
	}
	b.WriteRune(q)
	return b.String()
}

// pyOptRepr is Python's repr of s, None for nil.
func pyOptRepr(s *string) string {
	if s == nil {
		return "None"
	}
	return pyRepr(*s)
}

// formatLongDevInfo is NVDAObject._formatLongDevInfoString: a string's
// repr, cut at 250 characters with " (truncated)".
func formatLongDevInfo(s *string) string {
	if s == nil {
		return "None"
	}
	if utf8.RuneCountInString(*s) > 250 {
		return pyRepr(string([]rune(*s)[:250])) + " (truncated)"
	}
	return pyRepr(*s)
}

func pyBool(b bool) string {
	if b {
		return "True"
	}
	return "False"
}

// flagNames is the names of flags' set bits, comma-joined, then the number
// in parentheses, as NVDA lists accState and IA2 states.
func flagNames(flags []struct {
	name string
	bit  int
}, v int) string {
	var names []string
	for _, f := range flags {
		if v&f.bit != 0 {
			names = append(names, f.name)
		}
	}
	return strings.Join(names, ", ") + fmt.Sprintf(" (%d)", v)
}

// devInfoStates are the NVDA states of o, from its MSAA and IA2 states as
// IAccessible._get_states and its subclasses make them.
func devInfoStates(o *devInfoObject) []string {
	set := map[string]bool{}
	for _, m := range msaaToNVDA {
		if o.accState&m.bit != 0 {
			set[m.state] = true
		}
	}
	// controlTypes.transformRoleStates: an indeterminate progress bar, a
	// busy indicator (preset.NVDARoleName).
	if (o.role == "PROGRESSBAR" || o.role == "BUSY_INDICATOR") && set["HALFCHECKED"] {
		delete(set, "HALFCHECKED")
		set["INDETERMINATE"] = true
	}
	for _, m := range ia2ToNVDA {
		if o.ia2State&m.bit != 0 {
			set[m.state] = true
		}
	}
	if o.role != "LIST" && o.role != "LISTITEM" && set["READONLY"] {
		delete(set, "EDITABLE")
	}
	switch o.sort {
	case "ascending":
		set["SORTED_ASCENDING"] = true
	case "descending":
		set["SORTED_DESCENDING"] = true
	case "other":
		set["SORTED"] = true
	}
	if set["HASPOPUP"] && set["AUTOCOMPLETE"] {
		delete(set, "HASPOPUP")
	}
	if set["HALFCHECKED"] {
		delete(set, "CHECKED")
	}
	// ia2Web.Ia2Web._get_states.
	if o.gridcell {
		set["FOCUSABLE"] = true
	}
	if set["HASPOPUP"] {
		if s, ok := map[string]string{"dialog": "HASPOPUP_DIALOG", "grid": "HASPOPUP_GRID", "listbox": "HASPOPUP_LIST", "tree": "HASPOPUP_TREE"}[o.haspopup]; ok {
			delete(set, "HASPOPUP")
			set[s] = true
		}
	}
	if o.role == "LINK" && set["LINKED"] && o.linkInPage {
		set["INTERNAL_LINK"] = true
	}
	// chromium.ToggleButton: "the checkable state is exposed erroneously".
	if o.pyClass == classToggleButton {
		delete(set, "CHECKABLE")
	}
	// ia2Web.Switch._get_states: no PRESSED or CHECKABLE, CHECKED is ON.
	if o.pyClass == classSwitch {
		delete(set, "PRESSED")
		delete(set, "CHECKABLE")
		if set["CHECKED"] {
			delete(set, "CHECKED")
			set["ON"] = true
		}
	}
	var out []string
	for _, s := range nvdaStateOrder {
		if set[s] {
			out = append(out, s)
		}
	}
	return out
}

// devInfoLines is o's devInfo, as NVDA logs it.
func devInfoLines(o *devInfoObject) []string {
	states := devInfoStates(o)
	location := "None"
	if o.location != nil {
		l := o.location
		location = fmt.Sprintf("RectLTWH(left=%d, top=%d, width=%d, height=%d)", l[0], l[1], l[2], l[3])
	}
	mro := devInfoMRO[o.pyClass]
	classes := make([]string, len(mro))
	for i, c := range mro {
		classes[i] = "<class '" + c + "'>"
	}
	textInfo := "NVDAObjects.IAccessible.IA2TextTextInfo"
	if o.pyClass == classEditor {
		textInfo = "NVDAObjects.IAccessible.chromium.EditorTextInfo"
	}
	accValue := o.accValue
	attrs := "None"
	if o.attributes != "" {
		attrs = pyRepr(o.attributes)
	}
	var rels []string
	for _, r := range o.relations {
		rels = append(rels, fmt.Sprintf("%s * %d", r.kind, r.targets))
	}
	ia2Role := o.ia2Role
	if ia2Role == "" {
		ia2Role = o.accRole
	}
	return []string{
		"name: " + pyOptRepr(o.name),
		"role: " + o.role,
		fmt.Sprintf("processID: %d", devInfoProcessID),
		"roleText: " + pyOptRepr(o.roleText),
		"states: " + strings.Join(states, ", "),
		"isFocusable: " + pyBool(slices.Contains(states, "FOCUSABLE")),
		"hasFocus: " + pyBool(slices.Contains(states, "FOCUSED")),
		"Python object: <" + mro[0] + " object at " + devInfoObjectAddress + ">",
		"Python class mro: (" + strings.Join(classes, ", ") + ")",
		"description: " + pyOptRepr(o.description),
		"location: " + location,
		"value: " + formatLongDevInfo(o.value),
		"TextInfo: <class '" + textInfo + "'>",
		fmt.Sprintf("appModule: AppModule(appModuleHandler, appName='chrome', processID=%d)", devInfoProcessID),
		"appModule.productName: 'Google Chrome'",
		"appModule.productVersion: " + pyRepr(o.appVersion),
		"appModule.helperLocalBindingHandle: " + devInfoBindingHandle,
		"appModule.appArchitecture: 'AMD64'",
		fmt.Sprintf("windowHandle: %d", devInfoWindowHandle),
		"windowClassName: 'Chrome_RenderWidgetHostHWND'",
		fmt.Sprintf("windowControlID: %d", devInfoControlID),
		fmt.Sprintf("windowStyle: %d", devInfoWindowStyle),
		fmt.Sprintf("extendedWindowStyle: %d", devInfoExStyle),
		fmt.Sprintf("windowThreadID: %d", devInfoWindowThread),
		"windowText: 'Chrome Legacy Window'",
		"displayText: ''",
		"IAccessibleObject: " + devInfoCOMPointer,
		"IAccessibleChildID: 0",
		fmt.Sprintf("IAccessible event parameters: windowHandle=%d, objectID=-4, childID=%d", devInfoWindowHandle, o.uniqueID),
		"IAccessible accName: " + formatLongDevInfo(o.name),
		"IAccessible accRole: " + o.accRole,
		"IAccessible accState: " + flagNames(oleaccStates, o.accState),
		"IAccessible accDescription: " + formatLongDevInfo(o.description),
		"IAccessible accValue: " + formatLongDevInfo(&accValue),
		fmt.Sprintf("IAccessible2 windowHandle: %d", devInfoWindowHandle),
		fmt.Sprintf("IAccessible2 uniqueID: %d", o.uniqueID),
		"IAccessible2 role: " + ia2Role,
		"IAccessible2 states: " + flagNames(ia2States, o.ia2State),
		"IAccessible2 attributes: " + attrs,
		"IAccessible2 relations: " + strings.Join(rels, ", "),
	}
}

// devInfoLogEntry is NVDA's log entry for lines, logged at time hms (as
// %H:%M:%S.%03d): its header, the message's first line, then lines, each
// ending in a newline, as the log file has them.
func devInfoLogEntry(hms string, lines []string) string {
	header := fmt.Sprintf("INFO - %s (%s) - MainThread (%d):", devInfoCodePath, hms, devInfoNVDAThread)
	return header + "\nDeveloper info for navigator object:\n" + strings.Join(lines, "\n") + "\n"
}

// sanitizeIA2 is AXPlatformNodeBase::SanitizeStringAttribute: backslash,
// colon, comma, equals and semicolon escaped with a backslash, line breaks
// made spaces.
func sanitizeIA2(s string) string {
	return strings.NewReplacer(`\`, `\\`, ":", `\:`, ",", `\,`, "=", `\=`, ";", `\;`, "\r", " ", "\n", " ").Replace(s)
}

// landmarkXMLRoles is the xml-roles Chromium gives an element with no role
// attribute whose role key is a landmark (Blink's
// GetRoleStringForSerialization, ui::IsLandmark): its ARIA role. Every form
// has it, named or not (ax_platform_node_win.cc's IA2Role: "every kForm
// node carries the "form" xml-roles attribute"); an unnamed region doesn't,
// as Blink makes it kSectionWithoutName.
func landmarkXMLRoles(key, name string) string {
	if !slices.Contains([]string{"banner", "complementary", "contentinfo", "form", "main", "navigation", "region", "search"}, key) ||
		key == "region" && name == "" {
		return ""
	}
	return key
}

// devInfoDOM is what the simulation takes of the object's DOM node for its
// IA2 attributes and location.
type devInfoDOM struct {
	Tag, Display, Role, ID, Class, Type, InputName, Src, Href, Target string
	MaxLength                                                         int
	Atomic                                                            bool // an <input> or <textarea>
}

// devInfoDOMJS gathers devInfoDOM on the node this is.
const devInfoDOMJS = `function () {
  const out = { Tag: '', Display: '', Role: '', ID: '', Class: '', Type: '', InputName: '', Src: '', Href: '', Target: '', MaxLength: 0, Atomic: false };
  if (this.nodeType === 9) { out.Tag = '#document'; return out; }
  if (this.nodeType !== 1) return out;
  const el = this;
  out.Tag = el.localName;
  out.Display = getComputedStyle(el).display;
  out.Role = el.getAttribute('role') || '';
  out.ID = el.id || '';
  out.Class = el.getAttribute('class') || '';
  const input = el.localName === 'input', area = el.localName === 'textarea';
  out.Atomic = input || area;
  if (input) out.Type = (el.type || 'text').toLowerCase();
  if (input || area || el.localName === 'select') out.InputName = el.getAttribute('name') || '';
  if ((input || area) && el.maxLength > 0) out.MaxLength = el.maxLength;
  if (el.localName === 'img' && el.src) out.Src = el.src;
  if (el.href !== undefined && typeof el.href === 'string') out.Href = el.href;
  else if (el.href && el.href.baseVal !== undefined) out.Href = el.href.baseVal;
  out.Target = el.getAttribute('target') || '';
  return out;
}`

// axString is ax's property name as a string ("" when absent).
func axString(ax cdpAXNode, name string) (string, bool) {
	for _, p := range ax.Properties {
		if p.Name == name {
			switch v := p.Value.Value.(type) {
			case string:
				return v, true
			case bool:
				return fmt.Sprint(v), true
			case float64:
				return fmt.Sprint(v), true
			}
			return "", true
		}
	}
	return "", false
}

// axRelated is the backend ids of ax's relation property name's targets.
func axRelated(ax cdpAXNode, name string) []int {
	var ids []int
	for _, p := range ax.Properties {
		if p.Name == name {
			for _, r := range p.Value.RelatedNodes {
				if r.BackendDOMNodeID != 0 {
					ids = append(ids, r.BackendDOMNodeID)
				}
			}
		}
	}
	return ids
}

// ia2Relations are Chromium's relations from int list attributes and
// their reverses, in ax::mojom::IntListAttribute's order, with CDP's names
// for them.
var ia2Relations = []struct{ cdp, forward, reverse string }{
	{"controls", "controllerFor", "controlledBy"},
	{"details", "details", "detailsFor"},
	{"describedby", "describedBy", "descriptionFor"},
	{"errormessage", "error", "errorFor"},
	{"flowto", "flowsTo", "flowsFrom"},
	{"labelledby", "labelledBy", "labelFor"},
}

// nameFromIA2 is Chromium's name-from for the snapshot node's name source,
// and whether it is an explicit name (the explicit-name attribute).
func nameFromIA2(ax cdpAXNode) (string, bool) {
	if ax.Name == nil {
		return "", false
	}
	for _, src := range ax.Name.Sources {
		if src.Value == nil || src.Superseded || src.Value.Value == "" {
			continue
		}
		switch {
		case src.Type == "contents":
			return "contents", false
		case src.Type == "placeholder" || src.Attribute == "placeholder" || src.Attribute == "aria-placeholder":
			return "placeholder", true
		case src.Attribute == "title" || src.NativeSource == "title" && src.Type != "relatedElement":
			return "tooltip", true
		case src.Attribute == "value":
			return "value", true
		case src.NativeSource == "tablecaption":
			return "caption", true
		case src.Type == "relatedElement" || src.NativeSource != "":
			return "related-element", true
		}
		return "attribute", true
	}
	return "", false
}

// collectDevInfo builds the devInfo object of node n of buf.
func collectDevInfo(a *announcer, buf *vbuf, n int) (*devInfoObject, error) {
	node := buf.nodes[n]
	ax, f := node.ax, node.field
	fe := objectElement(buf, n)
	internal := node.internal
	key := f.Role
	if internal == "RootWebArea" || internal == "StaticText" || internal == "LineBreak" || internal == "InlineTextBox" {
		key = internal
	}
	if _, ok := chromiumRoles[f.ChromeRole]; ok && f.ChromeRole != "" {
		key = f.ChromeRole
	}
	var dom devInfoDOM
	if err := callOnNode(a, buf, n, devInfoDOMJS, &dom); err != nil {
		return nil, err
	}
	var rect screenRect
	if err := callOnNode(a, buf, n, objectRectJS, &rect); err != nil {
		return nil, err
	}
	var offscreen bool
	if err := callOnNode(a, buf, n, offscreenJS, &offscreen); err != nil {
		offscreen = false
	}
	o := &devInfoObject{uniqueID: -ax.BackendNodeID, linkInPage: f.SamePage}
	if o.uniqueID == 0 {
		o.uniqueID = -1
	}
	// Roles.
	r, ok := chromiumRoles[key]
	if !ok {
		r = chromiumRole{"ROLE_SYSTEM_GROUPING", "IA2_ROLE_SECTION"} // an unnamed section, say
	}
	switch key {
	case "button":
		switch {
		case f.Pressed != nil:
			r = chromiumRole{"ROLE_SYSTEM_PUSHBUTTON", "IA2_ROLE_TOGGLE_BUTTON"} // kToggleButton
		case f.HasPopup != nil && *f.HasPopup != "" && *f.HasPopup != "false" && *f.HasPopup != "dialog":
			r = chromiumRole{"ROLE_SYSTEM_BUTTONMENU", ""} // kPopUpButton (ButtonRoleType: not for a dialog popup)
		}
	case "form":
		if f.Name == "" {
			r.ia2 = "IA2_ROLE_SECTION"
		} else {
			r.ia2 = "IA2_ROLE_FORM"
		}
	case "region":
		if f.Name == "" {
			r = chromiumRole{"ROLE_SYSTEM_GROUPING", "IA2_ROLE_SECTION"} // kSectionWithoutName
		}
	case "row":
		if rowInTreeGrid(buf, n) { // NVDA's TREEVIEWITEM (NVDARoleName)
			r.msaa = "ROLE_SYSTEM_OUTLINEITEM"
		}
	case "image", "img":
		if f.ImageMap { // ComputeIA2Role's IsImageWithMap: NVDA's IMAGEMAP
			r.ia2 = "IA2_ROLE_IMAGE_MAP"
		}
	case "Canvas":
		if f.CanvasFallback { // kCanvasHasFallback: NVDA's CANVAS, a GRAPHIC without
			r.ia2 = "IA2_ROLE_CANVAS"
		}
	}
	o.accRole, o.ia2Role = r.msaa, r.ia2
	o.role = preset.NVDARoleName(fe)
	if o.role == "" {
		switch key {
		case "RootWebArea":
			o.role = "DOCUMENT"
		case "StaticText", "InlineTextBox":
			o.role = "STATICTEXT"
		case "LineBreak":
			o.role = "WHITESPACE"
		default:
			o.role = "SECTION"
		}
	}
	toggle := r.ia2 == "IA2_ROLE_TOGGLE_BUTTON" && key != "switch"
	if toggle {
		o.role = "TOGGLEBUTTON"
	}
	// Name, description, value.
	if f.Name != "" {
		name := f.Name
		o.name = &name
	}
	if f.RoleDescription != nil && *f.RoleDescription != "" {
		o.roleText = f.RoleDescription
	}
	if f.Description != "" {
		d := f.Description
		o.description = &d
	}
	// accValue (GetValueAttributeAsBstr): the document's URL, a link's.
	switch {
	case key == "RootWebArea":
		o.accValue = a.page.URL()
	case chromiumLink(key):
		o.accValue = dom.Href
	default:
		o.accValue = f.Value
	}
	if rect.OK {
		o.location = &[4]int{int(rect.X), int(rect.Y), int(rect.W), int(rect.H)}
	}
	// MSAA states (MSAAState).
	st := 0
	focusable := isFocusable(buf, n)
	editable, _ := axString(ax, "editable")
	richlyEditable := editable == "richtext"
	if f.Busy && !(key == "RootWebArea" && len(node.children) > 0) {
		st |= msaaBusy
	}
	if f.Expanded != nil {
		if *f.Expanded {
			st |= msaaExpanded
		} else {
			st |= msaaCollapsed
		}
	}
	if focusable {
		st |= msaaFocusable
	}
	if f.HasPopup != nil && *f.HasPopup != "" && *f.HasPopup != "false" {
		st |= msaaHasPopup
		o.haspopup = *f.HasPopup
	}
	if key == "link" || chromiumLink(key) && dom.Href != "" {
		st |= msaaLinked
	}
	if f.Multiselectable {
		st |= msaaExtSelectable | msaaMultiselectable
	}
	if offscreen {
		st |= msaaOffscreen
	}
	if f.Protected {
		st |= msaaProtected
	}
	if f.Selected != nil && !f.Disabled {
		st |= msaaSelectable
		if *f.Selected {
			st |= msaaSelected
		}
	}
	if f.Visited {
		st |= msaaTraversed
	}
	checked := f.Checked
	if key == "button" && f.Pressed != nil {
		checked = f.Pressed
	}
	if checked != nil {
		switch *checked {
		case "true":
			switch {
			case toggle:
				st |= msaaPressed
			case key == "switch":
				st |= msaaPressed | msaaChecked
			default:
				st |= msaaChecked
			}
		case "mixed":
			st |= msaaMixed
		}
	}
	switch {
	case f.Disabled:
		st |= msaaUnavailable
	case f.ReadOnly:
		st |= msaaReadOnly
	case !richlyEditable && slices.Contains(readOnlyByDefault, key):
		st |= msaaReadOnly
	}
	if key == "EmbeddedObject" || key == "PluginObject" {
		st |= msaaUnavailable
	}
	if chromiumFocused(a, buf, n) || key == "menubar" {
		st |= msaaFocused
	}
	if key == "progressbar" && f.Value == "" && (f.ValueText == nil || *f.ValueText == "") {
		st |= msaaMixed
	}
	o.accState = st
	// IA2 states (ComputeIA2State).
	is := ia2Opaque
	if checked != nil && !toggle {
		is |= ia2Checkable
	}
	if f.Invalid != nil && *f.Invalid != "" && *f.Invalid != "false" {
		is |= ia2InvalidEntry
	}
	if f.Required {
		is |= ia2Required
	}
	if f.Orientation != nil {
		switch *f.Orientation {
		case "vertical":
			is |= ia2Vertical
		case "horizontal":
			is |= ia2Horizontal
		}
	}
	if editable != "" {
		is |= ia2Editable
	}
	textField := key == "textbox" || key == "searchbox" || key == "combobox" && editable != ""
	if textField {
		if f.Multiline {
			is |= ia2MultiLine
		} else {
			is |= ia2SingleLine
		}
		is |= ia2SelectableText
	}
	if f.Autocomplete != nil && *f.Autocomplete != "" && *f.Autocomplete != "none" {
		is |= ia2Autocompletion
	}
	if f.Modal {
		is |= ia2Modal
	}
	if (key == "treeitem" || key == "option") && focusable {
		is &^= ia2Editable
	}
	o.ia2State = is
	// The class NVDA makes of it.
	switch {
	case is&ia2Editable != 0 && st&msaaFocusable != 0:
		o.pyClass = classEditor
	case is&ia2Editable != 0:
		o.pyClass = classEditorChunk
	case toggle:
		o.pyClass = classToggleButton
	case key == "treegrid": // ia2Web's Treegrid overlay (ROLE_SYSTEM_OUTLINE, xml-roles treegrid): Role.TABLE
		o.pyClass = classTreegrid
	case r.msaa == "ROLE_SYSTEM_DOCUMENT" && key != "article", r.msaa == "ROLE_SYSTEM_APPLICATION", r.msaa == "ROLE_SYSTEM_DIALOG":
		o.pyClass = classDocument
	}
	// NVDA's value: accValue, None when only white space
	// (IAccessible._get_value); ia2Web.Document's is None.
	if v := o.accValue; o.pyClass != classDocument && (v == "" || strings.TrimSpace(v) != "") {
		o.value = &v
	}
	// IA2 attributes (ComputeAttributes), in Chromium's order.
	var attrs []string
	add := func(name, value string) { attrs = append(attrs, name+":"+sanitizeIA2(value)) }
	if dom.Display != "" {
		add("display", dom.Display)
	}
	if dom.Tag != "" {
		add("tag", dom.Tag)
	}
	xmlRoles := dom.Role
	if xmlRoles == "" {
		xmlRoles = landmarkXMLRoles(key, f.Name)
	}
	if xmlRoles != "" {
		add("xml-roles", xmlRoles)
		o.gridcell = slices.Contains(strings.Fields(xmlRoles), "gridcell")
		// ia2Web.findExtraOverlayClasses: the first xml-role is switch.
		if o.pyClass == classIa2Web && strings.Fields(xmlRoles)[0] == "switch" {
			o.pyClass = classSwitch
		}
	}
	if f.Placeholder != nil && *f.Placeholder != "" {
		add("placeholder", *f.Placeholder)
	}
	if f.Autocomplete != nil && *f.Autocomplete != "" && *f.Autocomplete != "none" {
		add("autocomplete", *f.Autocomplete)
	}
	if o.roleText != nil {
		add("roledescription", *o.roleText)
	}
	if f.Description != "" {
		switch {
		case f.DescriptionFromAria:
			add("description", f.Description)
			add("description-from", "aria-description")
		case f.DescriptionFrom == "aria-describedby" || len(axRelated(ax, "describedby")) > 0:
			from := "aria-describedby"
			for _, id := range axRelated(ax, "describedby") {
				if m, ok := buf.byBackend[id]; ok && buf.nodes[m].field.Role == "tooltip" {
					from = "tooltip"
				}
			}
			add("description-from", from)
		case f.DescriptionFrom == "title":
			add("description-from", "tooltip")
		}
	}
	if f.KeyShortcuts != nil && *f.KeyShortcuts != "" {
		add("keyshortcuts", *f.KeyShortcuts)
	}
	if f.Level != nil && *f.Level > 0 {
		add("level", fmt.Sprint(*f.Level))
	}
	if pos, size := bufNVDAPosition(buf, n); pos > 0 && size > 0 {
		add("setsize", fmt.Sprint(size))
		add("posinset", fmt.Sprint(pos))
	}
	if checked != nil && !toggle {
		add("checkable", "true")
	}
	live, hasLive := axString(ax, "live")
	root := axRelated(ax, "root")
	isRoot := hasLive && (len(root) == 0 || root[0] == ax.BackendNodeID)
	relevant, hasRelevant := axString(ax, "relevant")
	atomic, hasAtomic := axString(ax, "atomic")
	if hasLive && isRoot {
		add("live", live)
		if hasRelevant {
			add("relevant", relevant)
		}
		if hasAtomic {
			add("atomic", atomic)
		}
	}
	if f.Busy {
		add("busy", "true")
	}
	if hasLive {
		add("container-live", live)
		if hasRelevant {
			add("container-relevant", relevant)
		}
		if hasAtomic {
			add("container-atomic", atomic)
		}
	}
	if from, explicit := nameFromIA2(ax); from != "" {
		add("name-from", from)
		if explicit {
			add("explicit-name", "true")
		}
	}
	if o.haspopup != "" {
		add("haspopup", o.haspopup)
	}
	if f.Current != nil && *f.Current != "" {
		add("current", *f.Current)
	}
	if f.Sort != nil && (key == "columnheader" || key == "rowheader") {
		o.sort = *f.Sort
		add("sort", *f.Sort)
	}
	if slices.Contains([]string{"progressbar", "meter", "slider", "scrollbar", "spinbutton"}, key) || f.SelectElement {
		v := f.Value
		if f.ValueText != nil && *f.ValueText != "" {
			v = *f.ValueText
		}
		if v != "" {
			add("valuetext", v)
		}
	}
	if dom.Class != "" {
		add("class", dom.Class)
	}
	if dom.ID != "" {
		add("id", dom.ID)
	}
	if dom.InputName != "" {
		add("html-input-name", dom.InputName)
	}
	if dom.Src != "" && (key == "img" || key == "image") {
		add("src", dom.Src)
	}
	if textField && dom.Atomic {
		add("text-model", "a1")
	}
	switch {
	case key == "searchbox":
		add("text-input-type", "search")
	case textField && dom.Atomic && dom.Type != "":
		add("text-input-type", dom.Type)
	}
	if len(f.Details) > 0 {
		add("details-from", "aria-details")
		add("details-roles", strings.Join(f.Details, " ")) // already Chrome's, sorted and each once
	}
	if chromiumLink(key) && dom.Target != "" {
		add("link-target", dom.Target)
	}
	if dom.MaxLength > 0 {
		add("maxlength", fmt.Sprint(dom.MaxLength))
	}
	if len(attrs) > 0 {
		o.attributes = strings.Join(attrs, ";") + ";"
	}
	// Relations (EnumerateRelationships): its own, then their reverses.
	for _, rel := range ia2Relations {
		if c := len(axRelated(ax, rel.cdp)); c > 0 {
			o.relations = append(o.relations, devInfoRelation{rel.forward, c})
		}
	}
	for _, rel := range ia2Relations {
		c := 0
		for i := range buf.nodes {
			if i != n && slices.Contains(axRelated(buf.nodes[i].ax, rel.cdp), ax.BackendNodeID) {
				c++
			}
		}
		if c > 0 {
			o.relations = append(o.relations, devInfoRelation{rel.reverse, c})
		}
	}
	return o, nil
}

// chromeVersion is the browser's version, as Chrome's file version has it
// ("139.0.7258.5"), from its user agent; "" when unknown.
func chromeVersion(a *announcer) string {
	var ua string
	if err := evalValue(a, `navigator.userAgent`, &ua); err != nil {
		return ""
	}
	for _, f := range strings.Fields(ua) {
		if v, ok := strings.CutPrefix(f, "Chrome/"); ok {
			return v
		}
		if v, ok := strings.CutPrefix(f, "HeadlessChrome/"); ok {
			return v
		}
	}
	return ""
}

// logViewerTitle is the Log Viewer's title (gui.logViewer.LogViewer).
const logViewerTitle = "NVDA Log Viewer"

// navigatorDevInfo is NVDA+F1: the navigator object's devInfo logged, and
// the Log Viewer opened on it.
func navigatorDevInfo(a *announcer, st *nvdaState) (string, error) {
	defer a.cdp.Send("Runtime.releaseObjectGroup", map[string]any{"objectGroup": reportGroup}) //nolint:errcheck // best-effort cleanup
	full, err := vbufFor(a)
	if err != nil {
		return "", err
	}
	var text string
	n := -1
	if len(full.nodes) > 0 {
		n = navNode(a, st, full)
	}
	hms := clock().Format("15:04:05.000")
	if n >= 0 {
		o, err := collectDevInfo(a, full, n)
		if err != nil {
			return "", err
		}
		o.appVersion = chromeVersion(a)
		text = devInfoLogEntry(hms, devInfoLines(o))
	} else {
		text = fmt.Sprintf("INFO - %s (%s) - MainThread (%d):\nNo developer info for navigator object\n", devInfoCodePath, hms, devInfoNVDAThread)
	}
	st.logText += text
	openLogViewer(a, text)
	return "NVDA logged developer info for its navigator object (its role, states, IAccessible2 role, states, attributes and relations, as Chrome exposes them) and opened its Log Viewer on it, a window of its own: keys go to its read-only text (the arrows, Control+arrows, Home / End and Control+Home / End move its caret and NVDA reads there; Shift selects; Control+C copies), Escape or Alt+F4 closes it.", nil
}

// openLogViewer shows text, NVDA's new log entry, in the Log Viewer
// (gui.logViewer: a frame titled "NVDA Log Viewer" holding a read-only
// multi-line edit, which takes focus) with the caret on its first line, as
// NVDA says it: the foreground window's title, then the focused edit (its
// role and states) and its line at the caret. Not a browse mode document:
// no "dialog" and no say all.
func openLogViewer(a *announcer, text string) {
	st := a.nvda
	m := &browseableMsg{title: logViewerTitle, text: text, logViewer: true}
	m.lines = strings.Split(text, "\n") // the last one empty: the text ends in a newline
	m.doc = newTextResult(text, func(text []rune, o int) (int, int) {
		return lineWordAt(winWordUnit(st, true), text, o, false)
	}, false)
	m.caret.anchoredAtStart = true
	st.message = m
	// The window's own speech isn't a command's report: in on-demand
	// speech mode it is silent.
	was := st.onDemand
	st.onDemand = false
	defer func() { st.onDemand = was }()
	sayLogViewer(a, m)
}

// sayLogViewer says the Log Viewer m as focus lands in it: the foreground
// window's title, then the focused edit (its role and states) and its line
// at the caret.
func sayLogViewer(a *announcer, m *browseableMsg) {
	sayNVDA(a, logViewerTitle)
	// controlTypes' states are spoken in value order: READONLY before
	// MULTILINE; FOCUSABLE and FOCUSED aren't spoken on focus.
	sayNVDA(a, tr(a, "edit"), tr(a, "read only"), tr(a, "multi line"))
	sayLogLine(a, m)
}

// sayLogLine says the Log Viewer's line at the caret ("blank" when empty).
func sayLogLine(a *announcer, m *browseableMsg) {
	if l := m.lines[messageCaretLine(m)]; strings.TrimSpace(l) != "" {
		sayNVDA(a, l)
		return
	}
	sayNVDA(a, tr(a, "blank"))
}

// logSel is the Log Viewer's selection as its edit has it: its anchor and
// its active end, the caret.
func logSel(m *browseableMsg) (anchor, active int) {
	if m.caret.anchoredAtStart {
		return m.caret.start, m.caret.end
	}
	return m.caret.end, m.caret.start
}

// setLogSel selects from anchor to active (the caret) in the Log Viewer.
func setLogSel(m *browseableMsg, anchor, active int) {
	n := len(m.doc.text)
	anchor, active = min(max(anchor, 0), n), min(max(active, 0), n)
	if anchor <= active {
		m.caret = docCaret{start: anchor, end: active, anchoredAtStart: true}
	} else {
		m.caret = docCaret{start: active, end: anchor}
	}
}

// logLineBounds is the line of text p is on: its start, and its end (its
// line feed, or the text's end).
func logLineBounds(text []rune, p int) (int, int) {
	p = min(max(p, 0), len(text))
	s, e := p, p
	for s > 0 && text[s-1] != '\n' {
		s--
	}
	for e < len(text) && text[e] != '\n' {
		e++
	}
	return s, e
}

// logMove is where the Log Viewer's edit (a Windows rich edit) takes its
// caret from p for key k (its Shift aside), and the unit NVDA reads there
// (editableText's caret scripts): Left / Right arrow a character, Home /
// End the line's start / end (by character), Up / Down arrow the line above
// / below at the same column (by line), Control+Left / Right arrow the word
// before / the next one (words as winWordUnit has them, a line feed a word
// of its own), Control+Up / Down arrow the paragraph's start / the next one
// (a line here, read as one), Control+Home / End the text's start / end
// (by line), Page Up / Down a page of lines up / down at the same column
// (by line). ok is false for any other key.
func logMove(m *browseableMsg, k key, p, page int) (to int, unit recogUnit, ok bool) {
	text := m.doc.text
	ls, le := logLineBounds(text, p)
	switch {
	case k.alt || k.meta || k.nvda:
		return p, 0, false
	case k.ctrl && k.base == "Home":
		return 0, recogLine, true
	case k.ctrl && k.base == "End":
		return len(text), recogLine, true
	case k.ctrl && k.base == "ArrowLeft":
		if p == 0 {
			return 0, recogWordUnit, true
		}
		s, _ := m.doc.unitAt(recogWordUnit, p-1)
		return s, recogWordUnit, true
	case k.ctrl && k.base == "ArrowRight":
		if p >= len(text) {
			return len(text), recogWordUnit, true
		}
		_, e := m.doc.unitAt(recogWordUnit, p)
		return min(e, len(text)), recogWordUnit, true
	case k.ctrl && k.base == "ArrowUp":
		if p > ls {
			return ls, recogLine, true
		}
		s, _ := logLineBounds(text, ls-1)
		return s, recogLine, true
	case k.ctrl && k.base == "ArrowDown":
		return min(le+1, len(text)), recogLine, true
	case k.ctrl:
		return p, 0, false
	case k.base == "ArrowLeft":
		return max(p-1, 0), recogCharacter, true
	case k.base == "ArrowRight":
		return min(p+1, len(text)), recogCharacter, true
	case k.base == "Home":
		return ls, recogCharacter, true
	case k.base == "End":
		return le, recogCharacter, true
	case k.base == "PageUp" || k.base == "PageDown":
		return logLines(text, p, ls, page, k.base == "PageDown"), recogLine, true
	case k.base == "ArrowUp":
		if ls == 0 {
			return p, recogLine, true // the first line: the caret stays
		}
		s, e := logLineBounds(text, ls-1)
		return min(s+p-ls, e), recogLine, true
	case k.base == "ArrowDown":
		if le >= len(text) {
			return p, recogLine, true // the last line: the caret stays
		}
		s, e := logLineBounds(text, le+1)
		return min(s+p-ls, e), recogLine, true
	}
	return p, 0, false
}

// sayLogUnit is what NVDA reads of unit u at the Log Viewer's caret p as it
// moves (speakTextInfo, reason CARET, in an edit): the character, spelled
// with its symbol, the word, or the line; "blank" on a line feed or at the
// end of the text.
func sayLogUnit(a *announcer, m *browseableMsg, u recogUnit, p int) {
	text := m.doc.text
	blank := p >= len(text) || text[p] == '\n'
	switch {
	case u == recogLine:
		sayLogLine(a, m)
	case blank:
		sayNVDA(a, tr(a, "blank"))
	case u == recogCharacter:
		loc := speechLocale(a) // the log has no language: NVDA's default
		sayNVDA(a, append(spellAtCaretIn(a, loc, text, p), delayedDescriptionIn(a, loc, text, p)...)...)
	default:
		s, e := m.doc.unitAt(recogWordUnit, p)
		sayNVDA(a, lineWordSpeech(a, text, s, e)...)
	}
}

// logCaretMoved is review.handleCaretMove as the Log Viewer's caret moves:
// in object review, with the review cursor following the caret
// (reviewCursor.followCaret) and the navigator object on the edit, the
// review cursor goes to the caret.
func logCaretMoved(a *announcer, m *browseableMsg) {
	st := a.nvda
	if a.cdp == nil || st.message != m || !nvdaSettingsOf(st).FollowCaret || reviewModeOf(st) != reviewObject {
		return
	}
	t := focusedWindowTree(a, st)
	if t == nil || t.focus < 0 {
		return
	}
	if cur := winSync(a, st, t); cur == t.focus {
		st.winNav.line, st.winNav.offset = runeLinePos(m.doc.text, messageCaretPos(m))
	}
}

// logViewerKey handles key k (pressed repeats times before it) in the Log
// Viewer, a read-only multi-line edit with NVDA's editable text scripts
// (editableText.EditableText): the caret keys (logMove) move its caret and
// NVDA reads the unit there (sayLogUnit), what was selected said
// unselected (auto select detection); Shift with them, and Control+A,
// select ("… selected" / "… unselected"); Control+C copies the selection,
// NVDA saying nothing (the edit copies it: not a script of NVDA's); Escape
// closes it (onOutputKeyDown), back where the focus was; NVDA+Up arrow
// reads the line, NVDA+Down arrow reads on to the end, NVDA+Shift+Up arrow
// the selection, NVDA+T the title.
func logViewerKey(a *announcer, buf *vbuf, k key, repeats int) string {
	st := a.nvda
	m := st.message
	const notSimulated = "NVDA's Log Viewer is open: that key isn't simulated there, and it didn't reach the page."
	const reported = "NVDA reported this in its Log Viewer; nothing changed."
	text := m.doc.text
	anchor, active := logSel(m)
	old := selection{anchor, active}
	switch {
	case k.base == "Escape" && !k.ctrl && !k.alt && !k.nvda && !k.shift, k.altF4():
		// Alt+F4 closes the frame as Escape does (LogViewer.onClose).
		st.message = nil
		returnToDocument(a, buf)
		return "NVDA closed its Log Viewer, back in the page."
	case k.nvda && !k.ctrl && !k.alt && !k.meta:
		msg := notSimulated
		onDemand(st, func() {
			switch {
			case k.base == "ArrowUp" && !k.shift:
				if l := m.lines[messageCaretLine(m)]; repeats > 0 && strings.TrimSpace(l) != "" {
					saySpelling(a, l, repeats > 1)
				} else {
					sayLogLine(a, m)
				}
				msg = "NVDA read the Log Viewer's line at its caret; nothing changed."
			case k.base == "ArrowUp" && k.shift:
				sayWindowSelection(a, messageSelectedText(m), repeats)
				msg = reported
			case k.base == "ArrowDown" && !k.shift:
				last := len(m.lines) - 1
				for l := messageCaretLine(m); l <= last; l++ {
					if strings.TrimSpace(m.lines[l]) != "" {
						sayNVDA(a, m.lines[l])
					}
				}
				messageCaretToLine(m, last)
				logCaretMoved(a, m)
				msg = "NVDA read its Log Viewer to the end."
			case strings.EqualFold(k.base, "t") && !k.shift:
				sayNVDA(a, logViewerTitle)
				msg = reported
			}
		})
		return msg
	case k.ctrl && !k.shift && !k.alt && !k.meta && strings.EqualFold(k.base, "a"):
		setLogSel(m, 0, len(text))
		speakSelectionChange(a, text, old, selection{0, len(text)}, false)
		logCaretMoved(a, m)
		return "NVDA's Log Viewer: all its text is selected."
	case k.ctrl && !k.shift && !k.alt && !k.meta && strings.EqualFold(k.base, "c"):
		t := messageSelectedText(m)
		if len(t) == 0 {
			return "NVDA's Log Viewer has no selection: its edit copied nothing, and NVDA said nothing."
		}
		if !writeClipboard(a, string(t)) {
			return "NVDA's Log Viewer couldn't copy its selection; NVDA said nothing."
		}
		return "NVDA's Log Viewer copied its selected text to the clipboard; NVDA said nothing, as it says nothing copying in an edit."
	}
	to, unit, ok := logMove(m, k, active, linesPerPage(a))
	if !ok {
		return notSimulated
	}
	if k.shift {
		setLogSel(m, anchor, to)
		a2, c2 := logSel(m)
		speakSelectionChange(a, text, old, selection{a2, c2}, false)
		logCaretMoved(a, m)
		return "NVDA's Log Viewer: its selection changed."
	}
	if anchor != active && unit == recogCharacter && (k.base == "ArrowLeft" || k.base == "ArrowRight") {
		// An edit's Left / Right arrow over a selection collapses it to its
		// start / end.
		s, e := selectionBounds(old)
		to = s
		if k.base == "ArrowRight" {
			to = e
		}
	}
	setLogSel(m, to, to)
	sayLogUnit(a, m, unit, to)
	speakSelectionChange(a, text, old, selection{to, to}, false)
	logCaretMoved(a, m)
	switch unit {
	case recogCharacter:
		return "NVDA read the Log Viewer's character at its caret."
	case recogWordUnit:
		return "NVDA read the Log Viewer's word at its caret."
	}
	return "NVDA read a line of its Log Viewer."
}

// logLines is the caret n lines below (down) or above p in text, at p's
// column (ls is p's line start), stopping at the last or first line.
func logLines(text []rune, p, ls, n int, down bool) int {
	s, e := ls, 0
	for i := 0; i < n; i++ {
		_, le := logLineBounds(text, s)
		if down {
			if le >= len(text) {
				break
			}
			s = le + 1
		} else {
			if s == 0 {
				break
			}
			s, _ = logLineBounds(text, s-1)
		}
	}
	_, e = logLineBounds(text, s)
	return min(s+p-ls, e)
}
