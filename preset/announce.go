package preset

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/agenticcliorchestra/aclio-go-browser/nvdalocale"
)

// Language is the language and spelling VoiceOver's announcement is worded
// in: the Mac's system language, which Chrome's own role descriptions follow
// too. NVDA's wording is NVDALocale's, apart from it, but for the words
// Chrome itself gives NVDA for an unlabeled image (its prompt,
// VoiceOverImageNameIn, and Windows' role, NVDAUnlabeledImageRoleIn), which
// follow Chrome's language too. The zero value means DefaultLanguage.
type Language string

const (
	LanguageEnUS Language = "en-US" // US English: "checkbox", "checked"
	LanguageEnGB Language = "en-GB" // British English: "tick box", "ticked"
	// LanguageDe is German: Chrome's role descriptions in German
	// ("Kästchen", "Überschrift 2", "HTML-Inhalte"; voiceover_de.go), the
	// words AppKit and VoiceOver supply still in English (low confidence:
	// Apple doesn't publish them).
	LanguageDe Language = "de"
	// LanguageFr is French: Chrome's role descriptions in French ("case à
	// cocher", "titre 2", "Contenu HTML"; voiceover_fr.go), the words AppKit
	// and VoiceOver supply still in English, as for German.
	LanguageFr Language = "fr"
	// LanguageEs is Spanish: Chrome's role descriptions in Spanish
	// ("casilla de verificación", "encabezado 2", "Contenido HTML";
	// voiceover_es.go), the words AppKit and VoiceOver supply still in
	// English, as for German and French.
	LanguageEs Language = "es"
	// LanguageIt is Italian: Chrome's role descriptions in Italian ("casella
	// di controllo", "intestazione 2", "Contenuti HTML"; voiceover_it.go), the
	// words AppKit and VoiceOver supply still in English, as for German.
	LanguageIt Language = "it"
	// LanguagePtBR is Brazilian Portuguese: Chrome's role descriptions in
	// Brazilian Portuguese ("caixa de seleção", "cabeçalho 2", "Conteúdo
	// HTML"; voiceover_pt_br.go), the words AppKit and VoiceOver supply still
	// in English, as for German.
	LanguagePtBR Language = "pt-BR"
	// LanguageNl is Dutch: Chrome's role descriptions in Dutch
	// ("selectievakje", "koptekst 2", "HTML-content"; voiceover_nl.go), the
	// words AppKit and VoiceOver supply still in English, as for German.
	LanguageNl Language = "nl"
	// LanguageJa is Japanese: Chrome's role descriptions in Japanese
	// ("チェックボックス", "見出し 2", "HTML コンテンツ"; voiceover_ja.go), the
	// words AppKit and VoiceOver supply still in English, as for German.
	LanguageJa Language = "ja"
	// LanguageZhCN is Simplified Chinese: Chrome's role descriptions in
	// Simplified Chinese ("复选框", "标题 2", "HTML 内容"; voiceover_zh_cn.go),
	// the words AppKit and VoiceOver supply still in English, as for German.
	LanguageZhCN Language = "zh-CN"
	// LanguageZhTW is Traditional Chinese: Chrome's role descriptions in
	// Traditional Chinese ("核取方塊", "標題 2", "HTML 內容";
	// voiceover_zh_tw.go), the words AppKit and VoiceOver supply still in
	// English, as for German.
	LanguageZhTW Language = "zh-TW"
	// LanguageKo is Korean: Chrome's role descriptions in Korean ("체크박스",
	// "제목 2", "HTML 콘텐츠"; voiceover_ko.go), the words AppKit and
	// VoiceOver supply still in English, as for German.
	LanguageKo Language = "ko"
	// LanguageRu is Russian: Chrome's role descriptions in Russian
	// ("флажок", "заголовок 2", "HTML-содержание"; voiceover_ru.go), the words
	// AppKit and VoiceOver supply still in English, as for German.
	LanguageRu Language = "ru"
	// LanguageSv is Swedish: Chrome's role descriptions in Swedish
	// ("kryssruta", "rubrik 2", "HTML-innehåll"; voiceover_sv.go), the words
	// AppKit and VoiceOver supply still in English, as for German.
	LanguageSv Language = "sv"
	// LanguagePl is Polish: Chrome's role descriptions in Polish ("pole
	// wyboru", "nagłówek 2", "Treść HTML"; voiceover_pl.go), the words AppKit
	// and VoiceOver supply still in English, as for German.
	LanguagePl Language = "pl"

	DefaultLanguage = LanguageEnUS
)

// Languages returns every supported Language.
func Languages() []Language {
	return []Language{LanguageEnUS, LanguageEnGB, LanguageDe, LanguageFr, LanguageEs, LanguageIt, LanguagePtBR, LanguageNl, LanguageJa,
		LanguageZhCN, LanguageZhTW, LanguageKo, LanguageRu, LanguageSv, LanguagePl}
}

// ResolveLanguage returns l, DefaultLanguage for the zero value, or an error
// for a language that isn't supported.
func ResolveLanguage(l Language) (Language, error) {
	if l == "" {
		return DefaultLanguage, nil
	}
	if slices.Contains(Languages(), l) {
		return l, nil
	}
	return "", fmt.Errorf("language %q is not supported (supported: %v)", l, Languages())
}

// wording is what a screen reader says, in one language. Modelled on
// VoiceOver's vocabulary ("edit text", "menu pop-up", "dimmed").
type wording struct {
	roles     map[string]string // ARIA role -> spoken role; "" or missing: not spoken
	checked   string            // a ticked checkbox
	unchecked string            // an unticked one
	// The other words Chromium hands VoiceOver as role descriptions, in the
	// language's ax_strings_<locale>.xtb (roleWords' comment):
	chromeRoles  map[string]string // by Chromium's internal role (voChromeRoleWords)
	textFields   map[string]string // a text field's, by input type (textFieldWords)
	dateTimes    map[string]string // a DateTime's, by input type, "" any other (dateTimeWords)
	headingLevel string            // a heading with its level, %d the level
	toggleButton string            // IDS_AX_ROLE_TOGGLE_BUTTON
	popUpButton  string            // a <select>'s in the rotor (VoiceOverItemWith)
	webArea      string            // VoiceOver's word for the web area (VoiceOverWebAreaIn)
	// unlabeledImage is voUnlabeledImageWords in the language (VoiceOverImageNameIn).
	unlabeledImage struct{ prompt, role string }
	// heard translates the voHeardWords Chromium supplies ("status",
	// "audio"); one missing stays as it is.
	heard map[string]string
	// menuChecked follows a native <select>'s menu item that is its current
	// value (voSelectMenuWords.checkmark).
	menuChecked string
	// noCellNumbers is VoiceOver's "Speak column and row numbers" off
	// (VoiceOverOptions.RowColumnNumbersOff).
	noCellNumbers bool
	// noRowHeader is VoiceOver's "Speak header when navigating across a
	// table row" off (VoiceOverOptions.TableRowHeaderOff).
	noRowHeader bool
	// noBlank leaves out voBlankWord: a role's words alone (VoiceOverRoleWords)
	// aren't an announcement of a field.
	noBlank bool
	// noClickable leaves out VoiceOverClickableWord: a role's words alone
	// (VoiceOverRoleWords) aren't an announcement of an element.
	noClickable bool
	// controls are VoiceOver's per-control settings
	// (VoiceOverOptions.Controls): a Custom order (customOrder) reorders
	// that control's speech.
	controls map[string]VoiceOverControlSetting
	// speech is VoiceOver's default speech verbosity
	// (VoiceOverOptions.SpeechVerbosity), the level of a control at Default
	// (voControlLow). Set only in voWording: NVDA's wording leaves it "".
	speech VoiceOverSpeechVerbosity
	// cursor is speech for the VoiceOver cursor reaching an item
	// (VoiceOverOptions.Cursor): a link keeps its name first (voRoleFirst),
	// a table cell says its place around its text (cursorCellVoiceOver).
	cursor bool
	// headingRoleFirst says a heading's role words before its name
	// (VoiceOverOptions.HeadingRoleFirst).
	headingRoleFirst bool
	// keepExpanded keeps a toggle button's "collapsed" / "expanded"
	// (voUnsaidExpanded): set only when it is read again because its
	// aria-expanded changed (voExpandedReread), which wasn't measured.
	keepExpanded bool
}

// roleWords are the spoken roles in English (en-GB's checkbox aside; another
// language replaces the words Chromium supplies, voiceover_de.go). A role that
// isn't here, or maps to "", isn't spoken (generic, paragraph, listitem, …).
// A grid is "table": Chromium's Mac mapping gives it AXTable, as a table. A
// cell's place is spoken instead of a role (see table_voiceover.go).
//
// VoiceOver speaks Chromium's AXRoleDescription (accessibilityRoleDescription
// in ui/accessibility/platform/ax_platform_node_cocoa.mm): for most roles
// Chromium's own localized role description (GetLocalizedStringForRoleDescription
// in browser_accessibility.cc, the strings in ui/strings/ax_strings.grd:
// "tooltip", "tree grid", "highlight", "deletion" and
// "insertion" (IDS_AX_ROLE_CONTENT_DELETION, _INSERTION), "comment",
// "suggestion", the doc-* roles' IDS_AX_ROLE_DOC_*;
// a searchbox IDS_AX_ROLE_SEARCH_BOX, "search box" on Windows only, "search
// text field" everywhere else),
// for a few AppKit's NSAccessibilityRoleDescription (a tree is AXOutline,
// "outline"; a tree item AXOutlineRow, voTreeItemWord). Where TetraLogical
// heard VoiceOver with Chrome say otherwise (a blockquote, which has no
// word; a status, said only when named), voHeardWords has it.
// A spinbutton, ARIA or a native <input type=number> (Blink gives both
// kSpinButton), is a "stepper": AXRole NSAccessibilityIncrementorRole, no
// subrole, and IDS_AX_ROLE_SPIN_BUTTON, whose macOS string (under
// is_macosx in ax_strings.grd; "spin button" elsewhere) is "stepper",
// described there as matching VoiceOver's own word for the control.
// TetraLogical's number input row, "incremental edit text number field"
// (VO-mac.html, macOS 15.5, rows not split between Chrome 139 and Safari
// 18.5), fits no word Chrome hands VoiceOver and is taken as Safari's.
// Medium-high confidence, from the source.
var roleWords = map[string]string{
	"alert": "alert", "alertdialog": "alert dialog", "application": "application",
	"article": "article", "banner": "banner", "button": "button",
	"cell": "", "columnheader": "column header", "combobox": "combo box",
	"comment": "comment", "complementary": "complementary", "contentinfo": "content information",
	"definition": "definition", "deletion": "deletion", "dialog": "dialog", "document": "document",
	"feed": "feed", "figure": "figure", "form": "form", "grid": "table",
	"gridcell": "", "group": "group", "heading": "heading", "image": "image",
	"img": "image", "insertion": "insertion", "link": "link", "list": "list", "listbox": "list box",
	"listitem": "", "log": "log", "main": "main", "mark": "highlight", "marquee": "marquee",
	"math": "math", "menu": "menu", "menubar": "menu bar", "menuitem": "menu item",
	"menuitemcheckbox": "menu item", "menuitemradio": "menu item",
	"meter": "level indicator", "navigation": "navigation", "note": "note",
	"option": "", "progressbar": "progress indicator", "radio": "radio button",
	"radiogroup": "radio group", "region": "region", "row": "", "rowheader": "row header",
	"scrollbar": "scroll bar", "search": "search", "searchbox": "search text field",
	"separator": "splitter", "slider": "slider", "spinbutton": "stepper",
	"status": "status", "suggestion": "suggestion", "switch": "switch", "tab": "tab", "table": "table",
	"tablist": "tab group", "tabpanel": "tab panel", "term": "term",
	"textbox": "edit text", "timer": "timer", "toolbar": "toolbar",
	"tooltip": "tooltip", "tree": "outline", "treegrid": "tree grid",
	"treeitem": voTreeItemWord,
	// DPUB-ARIA: each doc-x is Chromium's IDS_AX_ROLE_DOC_X.
	"doc-abstract": "abstract", "doc-acknowledgments": "acknowledgments",
	"doc-afterword": "afterword", "doc-appendix": "appendix", "doc-backlink": "back link",
	"doc-biblioentry": "bibliography entry", "doc-bibliography": "bibliography",
	"doc-biblioref": "bibliography reference", "doc-chapter": "chapter",
	"doc-colophon": "colophon", "doc-conclusion": "conclusion", "doc-cover": "cover",
	"doc-credit": "credit", "doc-credits": "credits", "doc-dedication": "dedication",
	"doc-endnote": "endnote", "doc-endnotes": "endnotes", "doc-epigraph": "epigraph",
	"doc-epilogue": "epilogue", "doc-errata": "errata", "doc-example": "example",
	"doc-footnote": "footnote", "doc-foreword": "foreword", "doc-glossary": "glossary",
	"doc-glossref": "glossary reference", "doc-index": "index",
	"doc-introduction": "introduction", "doc-noteref": "note reference",
	"doc-notice": "notice", "doc-pagebreak": "page break", "doc-pagefooter": "page footer",
	"doc-pageheader": "page header", "doc-pagelist": "page list", "doc-part": "part",
	"doc-preface": "preface", "doc-prologue": "prologue", "doc-pullquote": "pullquote",
	"doc-qna": "Q&A", "doc-subtitle": "subtitle", "doc-tip": "tip",
	"doc-toc": "table of contents",
	// WAI-ARIA Graphics: each graphics-x is Chromium's IDS_AX_ROLE_GRAPHICS_X
	// ("graphics document", "graphics object", "graphics symbol"), which
	// accessibilityRoleDescription returns for them (ax_platform_node_cocoa.mm;
	// GetLocalizedStringForRoleDescription, browser_accessibility.cc). A
	// graphics-document is an AXGroup with the AXDocument subrole, a
	// graphics-object an AXGroup: groups to the VoiceOver cursor
	// (VoiceOverGroupRoles), their word said named or not, as Chromium gives
	// it either way (as a "group"'s). A graphics-symbol is an AXImage, an
	// image to VoiceOver's image commands, said with its own word (only kImage
	// is left to AppKit's "image"). Medium confidence, from the source: no
	// recording of VoiceOver saying them was found.
	"graphics-document": "graphics document", "graphics-object": "graphics object",
	"graphics-symbol": "graphics symbol",
	// A <header> or <footer> scoped to an <article>, <aside>, <main>, <nav> or
	// <section> (no banner or contentinfo landmark), or role="sectionheader" /
	// "sectionfooter": Chromium's kSectionHeader / kSectionFooter, which
	// nativeRoleFromAXRole: maps to NSAccessibilityGroupRole, with the
	// AXSectionHeader / AXSectionFooter subroles (BuildSubroleMap,
	// ax_platform_node_cocoa.mm). accessibilityRoleDescription has no case
	// for them, so returns GetLocalizedStringForRoleDescription
	// (browser_accessibility.cc): IDS_AX_ROLE_SECTIONHEADER "section header"
	// and IDS_AX_ROLE_SECTIONFOOTER "section footer" (ax_strings.grd, no
	// macOS variant). Groups to the VoiceOver cursor (VoiceOverGroupRoles),
	// their word said named or not. High confidence on the words Chromium
	// hands VoiceOver; medium-low that VoiceOver speaks them as it does
	// Chromium's other AXGroup role descriptions ("article", "graphics
	// object"): no recording of VoiceOver saying them was found.
	"sectionheader": "section header", "sectionfooter": "section footer",
}

// VoiceOver's words for the roles Chromium leaves to AppKit
// (NSAccessibilityRoleDescription of its Mac role), as the comments in
// accessibilityRoleDescription name them. Apple doesn't publish these words.
const (
	// voTreeItemWord is a tree item's: AXRow with the AXOutlineRow subrole.
	// Medium confidence.
	voTreeItemWord = "outline row"
	// voSubmenuWord is a menuitem's, inside a menu (its parent has role
	// "menu"), that opens a submenu (aria-haspopup other than "false",
	// AXState.HasPopup), in place of "menu item". Not a menu bar's item (the
	// bug's desired behaviour for those is "menu") and not a menuitemcheckbox
	// or menuitemradio (the bug tests only menuitem): unsourced, so
	// unchanged. Chromium (ax_platform_node_cocoa.mm) gives a menu item no
	// subrole and no role description for a popup, so the word is AppKit's
	// and VoiceOver's: in
	// WebKit bug 216707 (https://bugs.webkit.org/show_bug.cgi?id=216707,
	// comment 10, 2023-11-30) "Submenus now correctly announced as
	// "submenu" by VO" (macOS 14.1.1, Chrome 119 and Safari 17.1), as the
	// native menu's "Facts, submenu" (comment 8). Medium confidence: a bug
	// verification, not an Apple document. A menu item that opens a dialog
	// (aria-haspopup="dialog") is a "button" instead, in a menu or in a
	// group in one (real VoiceOver with Chrome, measured on macOS 26.7.3 and
	// 27.2.1: "Schedule export button (4 of 7)", "Product rating button
	// Drill down group (1 of 2)"): Chromium keeps its menu item role and
	// gives the popup's type as AXPopupValue, which VoiceOver words.
	// "listbox", "tree" and "grid" weren't measured, so stay "submenu".
	voSubmenuWord = "submenu"
	// voColorWellWord is a colour input's (Chromium's ColorWell): AXColorWell.
	// Medium confidence.
	voColorWellWord = "color well"
	// voInputTimeWord is a time input's (Chromium's InputTime): AXRole
	// kAXTimeFieldRole, no subrole, and accessibilityRoleDescription
	// (ax_platform_node_cocoa.mm) skips Chromium's IDS_AX_ROLE_INPUT_TIME
	// ("time picker", Windows' and Linux's word) on purpose (`// Use
	// platform's "time field"`) for AppKit's NSAccessibilityRoleDescription.
	// TetraLogical's "current time value + 'time area'" (VO-mac.html, macOS
	// 15.5, rows not split between Chrome 139 and Safari 18.5) fits WebKit's
	// AXDateTimeArea, Safari's role, not Chrome's AXTimeField (w3c/aria PR
	// #2901), so neither it nor its value-before-name order is followed.
	// Medium confidence, from the source: no recording of VoiceOver with
	// Chrome on a time input was found, and whether VoiceOver speaks a word
	// of its own for AXTimeField rather than the role description is open.
	voInputTimeWord = "time field"
	// voSecureFieldWord is a password field's (AXState.Protected). Chromium
	// gives no role description for it (AppKit's would be "secure text
	// field"); VoiceOver rewords it, as it does "text field" to "edit text",
	// and TetraLogical heard "secure edit text" (macOS 15.5, Chrome 139).
	// Medium-high confidence.
	voSecureFieldWord = "secure edit text"
	// voTextAreaWord is a multi-line text field's (a <textarea>, a textbox
	// with aria-multiline="true": AXState.Multiline). Chromium gives it
	// NSAccessibilityTextAreaRole (BrowserAccessibilityCocoa's role: a text
	// field with kMultiline, not a spin button) and no role description of
	// its own (GetLocalizedStringForRoleDescription is empty for a plain
	// kTextField), so VoiceOver speaks AppKit's word for AXTextArea. Real
	// VoiceOver with Chrome on macOS 26.7.3 and 27.2.1: "Message Hello, your
	// scheduled export is ready. text entry area". High confidence.
	voTextAreaWord = "text entry area"
	// voBlankWord follows the role word of a text field with no value and
	// no name, or a name from its placeholder alone (isBlankTextField):
	// TetraLogical (VoiceOver with Chrome 139, macOS 15.5, VO-mac.html),
	// input[text]: "Announces as "edit text, blank" when there is no
	// associated label"; a labelled one is label + "edit text", with or
	// without a placeholder. A field named only by its placeholder says it
	// too: "Search dashboards edit text blank" (real VoiceOver with Chrome 158
	// and Safari 26.6.2, macOS 26.7.3). Medium confidence for that
	// single-line text input alone. Applying it to search fields, editable combo
	// boxes, textareas and contenteditable textboxes is an untested extension
	// (TetraLogical lists input[search] as plain "search text field"): low
	// confidence.
	voBlankWord = "blank"
	// VoiceOverClickableWord is what VoiceOver says of an element Chromium
	// gives the Press action (AXPress) only because it is clickable
	// (FocusedElement.VoiceOverClickable: a click handler of its own, not a
	// link, button or other control). Chromium's macOS accessibility adds
	// Press for any node whose AXNodeData::IsClickable() is true
	// (ax_platform_node_cocoa.mm, internalAccessibilityActionNames,
	// HasImplicitAction); James Craig (Apple) calls VoiceOver speaking
	// "clickable" on elements with click handlers that lack the expected
	// roles intentional (Mozilla bug 1679991); users hear it with Chrome on
	// macOS (AppleVis comments 184347 and 184382, axs-chrome-discuss).
	// Apple documents neither the word nor its place: it follows the item's
	// text and role, before its position, description and key shortcuts
	// ("Open settings", "clickable"). Low confidence on the place.
	VoiceOverClickableWord = "clickable"
	// voFileUploadWord is a file input's, as TetraLogical heard it. Medium
	// confidence.
	voFileUploadWord = "file upload button"
	// voSelectPopupWord is a native <select>'s popup state: TetraLogical
	// heard "[value], [name], menu pop-up, collapsed, button" in Chrome.
	voSelectPopupWord = "menu pop-up"
	// voPercentWord follows a progress bar's value, which VoiceOver says as a
	// percentage of its range (voiceOverValue): TetraLogical heard "current
	// percentage value" without its words. Low confidence on the form "40
	// percent".
	voPercentWord = "percent"
	// voHighlightWord is what the VoiceOver cursor says before a highlight's
	// (<mark>'s) text (VoiceOverRunWord): TetraLogical heard "highlighted"
	// (macOS 15.5, Chrome 139), where Chromium's role description
	// (IDS_AX_ROLE_MARK, roleWords' "mark") is "highlight". Medium-low
	// confidence on the word.
	voHighlightWord = "highlighted"
)

// voRunRoles are the roles of a run of text VoiceOver marks as it reads it
// (VoiceOverRunWord). Chromium gives each to VoiceOver as an AXGroup, a
// deletion with the AXDeleteStyleGroup subrole, an insertion with
// AXInsertStyleGroup (BuildSubroleMap in ax_platform_node_cocoa.mm), and
// annotates the text in a highlight (AXHighlight), a suggestion
// (AXIsSuggestion) and its deletions and insertions (AXIsSuggestedDeletion,
// AXIsSuggestedInsertion; addTextAnnotationsIn:to:).
var voRunRoles = map[string]bool{"deletion": true, "insertion": true, "mark": true, "comment": true, "suggestion": true}

// VoiceOverRunWord is what VoiceOver says, in lang (the zero value meaning
// DefaultLanguage), before the text of a run of role role (a CDP role:
// "deletion" for <del>, "insertion" for <ins>, "mark", "comment",
// "suggestion"): its role description ("deletion", "insertion", "comment",
// "suggestion"), voHighlightWord for a highlight; "" for any other role.
// TetraLogical heard "deletion" and "insertion" with a <del>'s and an
// <ins>'s text (macOS 15.5, Chrome 139; medium confidence); a comment and a
// suggestion are taken to be said the same way (low confidence), and the
// word before the text (low confidence).
func VoiceOverRunWord(lang Language, role string) string {
	if !voRunRoles[role] {
		return ""
	}
	if role == "mark" {
		return voHighlightWord
	}
	w, ok := wordings[lang]
	if !ok {
		w = wordings[DefaultLanguage]
	}
	return w.roles[role]
}

// voPopupWords are the states VoiceOver says, before the role word, for a
// button that opens a popup and for a combo box that isn't a native
// <select>, by its aria-haspopup (AXState.HasPopup, Chromium's
// AXHasPopup / AXPopupValue; "true" is a menu). TetraLogical heard "dialog
// pop-up, button" in Chrome (medium confidence), and an input with a
// datalist as "list box pop-up, combobox" (Chrome 139, macOS 15.5), so
// "list box" is two words (medium confidence either way: it is heard, not
// printed); the other types are worded the same way (lower confidence),
// kept here alone so they can be corrected.
var voPopupWords = map[string]string{
	"true": "menu pop-up", "menu": "menu pop-up", "listbox": "list box pop-up",
	"tree": "tree pop-up", "grid": "grid pop-up", "dialog": "dialog pop-up",
}

// voHeardWords are VoiceOver's words for elements TetraLogical heard with
// Chrome 139 on macOS 15.5
// (https://tetralogical.github.io/screen-reader-HTML-support/VO-mac.html)
// other than Chromium's role descriptions have them, by ARIA role or
// Chromium's internal role (FocusedElement.ChromeRole). Each but the
// blockquote's is said only for an element with an accessible name
// (heardRoleWord); one without says none. As for <summary> and <hr>
// (voSummaryWord, separatorOrientation), the recordings are followed.
var voHeardWords = map[string]string{
	// An <output> or role=status: "VO only recognises the element as
	// "output/status" if the output element has an accessible name", and
	// "In Chrome, when the output element has an accessible name, it is
	// announced as output value + "status"": its text, then the word, its
	// name not said (statusName). Without a name, only its text. Medium
	// confidence (a Chrome note); extending it to any role=status, low.
	"status": "status",
	// An <abbr> with a title (Chromium names it from the title): "Expands
	// abbreviation if title attribute is present, announces as "group"": the
	// title, "group", then its text ("World Health Organization", "group",
	// "WHO"). Without a title, only its text. Medium-low confidence: no
	// Chrome-specific note.
	"Abbr": "group",
	// A <video> with an accessible name: its name then "group" in Chrome
	// ("video player" in Safari); "The video element is ignored by VO unless
	// an accessible name is provided", its controls read one by one. Medium
	// confidence (a Chrome note).
	"Video": "group",
	// An <audio> with an accessible name: its name then "audio" (aria-label
	// "the label then "audio""). Chromium gives VoiceOver an AXGroup with
	// no subrole and the role description IDS_AX_ROLE_AUDIO, "audio"
	// (ax_platform_node_cocoa.mm, browser_accessibility.cc), so the two
	// agree. TetraLogical notes the announcements are inconsistent across
	// browsers: medium-low confidence. Its controls are items of their own,
	// as a named video's. Without a name it is a "group"
	// (voUnnamedHeardWords).
	"Audio": "audio",
	// A <canvas> with an accessible name: "Announces as "image" when it has
	// an aria-label", its name first. Chromium gives VoiceOver an AXImage
	// with no role description of its own, so AppKit's "image" (medium
	// confidence). Without a name, its fallback content is read in its
	// place (one with none is skipped: Blink leaves it out of the tree).
	"Canvas": "image",
	// An <optgroup> (Chromium's group in a list box) labelled by aria-label
	// or aria-labelledby: "the label content is announced as "dimmed""
	// (VoiceOverLabelledOptGroup, VoiceOverOptGroupWords). Medium-low
	// confidence: no Chrome-specific note.
	voOptGroupKey: "dimmed",
	// A <blockquote>: "Reads content as normal text", "No additional
	// semantics conveyed": no word, no group, no hint (VO-Command-Q / W
	// still find it). Chromium gives VoiceOver the role description
	// "blockquote" (IDS_AX_ROLE_BLOCKQUOTE) on an AXGroup, and TetraLogical's
	// note may mean only that it isn't said while reading. Medium-low
	// confidence: no Chrome-specific note.
	"blockquote": "",
}

// voOptGroupKey is voHeardWords' key for a labelled <optgroup>'s word.
const voOptGroupKey = "optgroup"

// voUnnamedHeardWords are the words of the voHeardWords elements VoiceOver
// still says without an accessible name. An <audio controls> without one:
// TetraLogical heard "Audio Controls, group" "if the controls attribute is
// present". Chrome gives such an <audio> no name at all (its CDP name is
// empty), so "Audio Controls" isn't Chrome's: only "group" is kept (low
// confidence on what else VoiceOver says). Chromium gives VoiceOver the
// AXGroup it gives a named one, with "audio" as its role description;
// TetraLogical's recording wins. Its controls are items of their own.
var voUnnamedHeardWords = map[string]string{
	"Audio": "group",
}

// voHeardGroups are the voHeardWords elements VoiceOver reads as a group
// around their contents (heardGroup): a titled <abbr>, a named <video>, an
// <audio> named or not.
var voHeardGroups = map[string]bool{"Abbr": true, "Video": true, "Audio": true}

// heardKey is voHeardWords' key for an element of role role, Chromium's
// internal role chromeRole: chromeRole when voHeardWords has it, else role.
func heardKey(role, chromeRole string) string {
	if _, found := voHeardWords[chromeRole]; found && chromeRole != "" {
		return chromeRole
	}
	return role
}

// heardRoleWord is the role word voHeardWords gives an element of role
// role, Chromium's internal role chromeRole, with accessible name name: its
// word when it has a name (none for a blockquote), its
// voUnnamedHeardWords word when it hasn't ("" for most). ok is false when
// voHeardWords doesn't have it.
func heardRoleWord(role, chromeRole, name string) (word string, ok bool) {
	key := heardKey(role, chromeRole)
	if key == voOptGroupKey {
		return "", false
	}
	word, ok = voHeardWords[key]
	if !ok {
		return "", false
	}
	if strings.TrimSpace(name) == "" {
		return voUnnamedHeardWords[key], true
	}
	return word, true
}

// VoiceOverHeardName is the name to give heardRoleWord for an element of
// Chromium's internal role chromeRole named name from nameFrom
// (NameSource.From), its description from descFrom (AXState.DescriptionFrom):
// name, except for an <abbr> with no title: Chromium names a focusable one
// from its contents, which is no title unless its description is the title
// (descFrom "title"), so it has "" and VoiceOver says its text alone.
func VoiceOverHeardName(chromeRole, name, nameFrom, descFrom string) string {
	if chromeRole == "Abbr" && nameFrom == "contents" && descFrom != "title" {
		return ""
	}
	return name
}

// VoiceOverNamedRoleWord is the role word VoiceOver says for an element of
// role role (Chromium's internal role chromeRole) named name when
// voHeardWords has it ("status", "group", "audio", "image"; "" without a
// name, but an <audio>'s "group"); ok is false for any other role.
func VoiceOverNamedRoleWord(role, chromeRole, name string) (word string, ok bool) {
	return heardRoleWord(role, chromeRole, name)
}

// heardGroup reports whether VoiceOver reads an element of role
// role (Chromium's internal role chromeRole) named name as a group by
// voHeardWords: a named <video>, a titled <abbr>, an <audio> (voHeardGroups).
func heardGroup(role, chromeRole, name string) bool {
	w, ok := heardRoleWord(role, chromeRole, name)
	return ok && w != "" && voHeardGroups[heardKey(role, chromeRole)]
}

// VoiceOverHeardNamed reports whether an element of role role (Chromium's
// internal role chromeRole) named name is one voHeardWords gives a word,
// and VoiceOver says it: a named <output> or status, a titled <abbr>, a
// named <video> or <canvas>, an <audio> named or not (voUnnamedHeardWords).
// The VoiceOver cursor reads it as an item of its own; otherwise it is
// ignored, its contents read in its place.
func VoiceOverHeardNamed(role, chromeRole, name string) bool {
	w, ok := heardRoleWord(role, chromeRole, name)
	return ok && w != ""
}

// VoiceOverLabelledOptGroup reports whether a group of role role, named
// name from nameFrom (NameSource.From of its first source not superseded:
// "aria-label", "aria-labelledby", …), in a parent of role parentRole is an
// <optgroup> labelled by aria-label or aria-labelledby in a list box, which
// the VoiceOver cursor reads as its label then "dimmed"
// (VoiceOverOptGroupWords); focus speech says it as any group in a list
// box (voListGroupWords), after the option. An
// ARIA group in a list box, which Chromium gives VoiceOver the same way, is
// taken as one. It is no group to the VoiceOver cursor's hint.
func VoiceOverLabelledOptGroup(role, parentRole, nameFrom, name string) bool {
	return role == "group" && parentRole == "listbox" && strings.TrimSpace(name) != "" &&
		(nameFrom == "aria-label" || nameFrom == "aria-labelledby")
}

// VoiceOverOptGroupWords is what VoiceOver says of a labelled <optgroup>
// named name (VoiceOverLabelledOptGroup): "Fruit", "dimmed".
func VoiceOverOptGroupWords(name string) []string {
	return []string{name, voHeardWords[voOptGroupKey]}
}

// voChromeRoleWords are VoiceOver's words for Chromium's internal roles
// that CDP gives in place of an ARIA role (FocusedElement.ChromeRole), or
// with none (DescriptionList): Chromium's localized role descriptions
// (IDS_AX_ROLE_DATE, IDS_AX_ROLE_DESCRIPTION_LIST), or AppKit's. A DateTime
// is worded by its input type (dateTimeWord). An <iframe> is a "frame", as
// TetraLogical heard VoiceOver say it with Chrome 139 and macOS 15.5 (its
// title, then "frame") and as the rotor's Frames list has it (VoiceOverItem).
// A <math> (MathMLMath) is "math", as Apple has VoiceOver announce it
// before an equation (VoiceOverMath). An <svg> that keeps Chromium's SvgRoot
// (one with accessible children; Blink makes a childless one a kImage, said
// "image") is a "graphic": its AXRole is NSAccessibilityImageRole
// (ax_platform_node_cocoa.mm, nativeRoleFromAXRole:), but
// accessibilityRoleDescription leaves only kImage to AppKit's "image", and
// GetLocalizedStringForRoleDescription gives kSvgRoot IDS_AX_ROLE_GRAPHIC
// ("graphic"); medium confidence, from the source, not a recording. An
// <embed> (EmbeddedObject) and an <object> (PluginObject) are a "frame" too:
// TetraLogical heard both "Announces as 'frame'", VO-Command-F reaching them
// (the rotor's Frames list has them). Chromium gives VoiceOver an AXGroup
// with no subrole and IDS_AX_ROLE_EMBEDDED_OBJECT, "embedded object", as its
// role description; the recording wins, medium confidence.
// A date input (Date) is a "date picker": AXRole kAXDateFieldRole, no
// subrole, and GetLocalizedStringForRoleDescription's IDS_AX_ROLE_DATE
// (ax_strings.grd: "date picker"). TetraLogical's "current date/selected
// date + 'date area'" (VO-mac.html, macOS 15.5, rows not split between
// Chrome 139 and Safari 18.5) fits WebKit's AXDateTimeArea, which w3c/aria
// PR #2901 ("Update date input mapping to match WebKit") says is Safari's
// alone, Chrome giving AXDateField as HTML-AAM does; so neither it nor its
// value-before-name order is followed. Medium confidence, from the source:
// no recording of VoiceOver with Chrome on a date input was found.
var voChromeRoleWords = map[string]string{
	"SvgRoot":         "graphic",
	"Date":            "date picker",
	"ColorWell":       voColorWellWord,
	"InputTime":       voInputTimeWord,
	"DescriptionList": "definition list",
	"Iframe":          "frame",
	"MathMLMath":      "math",
	"EmbeddedObject":  "frame",
	"PluginObject":    "frame",
}

// VoiceOverImageAnnotation is Chrome's image annotation status for an image
// whose name is blank or trivial (VoiceOverImageName), as the session works
// it out from the page (Chromium's AXImageAnnotator, which the renderer runs
// whenever a screen reader is, with Google's image descriptions off):
// the first eligible image in a frame is VoiceOverImageEligible
// (kEligibleForAnnotation), every later one VoiceOverImageSilentlyEligible
// (kSilentlyEligibleForAnnotation). The zero value is none. Despite its
// name, NVDA's elements and buffer have it too, with Chrome's prompt in
// their name and, for an image, Chrome on Windows' role description
// (NVDAUnlabeledImageRoleIn) as their AXState.RoleDescription.
type VoiceOverImageAnnotation int

const (
	VoiceOverImageNone VoiceOverImageAnnotation = iota
	// VoiceOverImageEligible: Chrome adds its prompt to the name
	// (voUnlabeledImageWords.prompt) and VoiceOver says "Unlabeled graphic".
	VoiceOverImageEligible
	// VoiceOverImageSilentlyEligible: "Unlabeled graphic", the name as it is.
	VoiceOverImageSilentlyEligible
)

// voUnlabeledImageWords are Chrome's words for an image eligible for
// annotation (VoiceOverImageAnnotation):
//   - prompt, IDS_AX_IMAGE_ELIGIBLE_FOR_ANNOTATION, which
//     AXPlatformNodeBase::GetName (ax_platform_node_base.cc) appends to the
//     name of a kEligibleForAnnotation image
//     (BrowserAccessibility::GetLocalizedStringForImageAnnotationStatus;
//     nothing for a silently eligible one). ax_platform_node_cocoa.mm's
//     isNameFromLabel returns YES for that status, so VoiceOver gets it as
//     the image's description. NVDA 2025.3 with Chrome 143 says "unlabeled
//     graphic, to get missing image descriptions open the context menu"
//     (https://www.powermapper.com/tests/screen-readers/labelling/button-img-no-alt/),
//     and a VoiceOver user hears the prompt in Edge
//     (https://www.applevis.com/forum/macos-mac-apps/context-menu-microsoft-edge).
//     Medium confidence for the Mac string: Chrome's .grd holding it wasn't
//     read, so a Mac-only variant isn't ruled out.
//   - role, IDS_AX_UNLABELED_IMAGE_ROLE_DESCRIPTION, which
//     accessibilityRoleDescription (ax_platform_node_cocoa.mm) returns
//     through GetLocalizedRoleDescriptionForUnlabeledImage for both
//     eligible statuses, not lowercased as an aria-roledescription is
//     (https://github.com/imputnet/helium/issues/3078). Medium-high
//     confidence.
var voUnlabeledImageWords = struct{ prompt, role string }{
	prompt: "To get missing image descriptions, open the context menu.",
	role:   "Unlabeled graphic",
}

// VoiceOverUnlabeledImageRole is VoiceOver's role word for an image with
// an image annotation status ("Unlabeled graphic").
func VoiceOverUnlabeledImageRole() string { return voUnlabeledImageWords.role }

// nvdaUnlabeledImageRoles are IDS_AX_UNLABELED_IMAGE_ROLE_DESCRIPTION's
// Windows variant (ui/strings/auto_image_annotation_strings.grd's is_win
// message, 7533959249147584474 in auto_image_annotation_strings_*.xtb), the
// role description Chrome on Windows gives NVDA for an image with an image
// annotation status (VoiceOverImageAnnotation), by Chrome's language
// (Language): German's "Grafik ohne Label", Spanish's "Gráfico sin
// descripción", Italian's "Immagine senza etichetta" and Brazilian
// Portuguese's "Elemento gráfico sem etiqueta", Korean's "라벨이 없는 그래픽",
// Russian's "Графическое изображение без описания" and Polish's "Grafika
// bez etykiety" differ from the Mac's (voiceover_de.go, voiceover_es.go,
// voiceover_it.go, voiceover_pt_br.go, voiceover_ko.go, voiceover_ru.go,
// voiceover_pl.go), French's, Dutch's, Japanese's, both Chinese ones and
// Swedish's are the same. US and UK English, and any
// language not here, have voUnlabeledImageWords.role, the .grd's Windows
// string.
var nvdaUnlabeledImageRoles = map[Language]string{
	LanguageDe:   "Grafik ohne Label",
	LanguageFr:   "Image sans libellé",
	LanguageEs:   "Gráfico sin descripción",
	LanguageIt:   "Immagine senza etichetta",
	LanguagePtBR: "Elemento gráfico sem etiqueta",
	LanguageNl:   "Ongelabelde afbeelding",
	LanguageJa:   "ラベルのない画像",
	LanguageZhCN: "未加标签的图片",
	LanguageZhTW: "未標示的圖片",
	LanguageKo:   "라벨이 없는 그래픽",
	LanguageRu:   "Графическое изображение без описания",
	LanguageSv:   "Bild utan etikett",
	LanguagePl:   "Grafika bez etykiety",
}

// NVDAUnlabeledImageRoleIn is the role description Chrome on Windows gives
// NVDA for an image (Chromium's kImage alone) with an image annotation
// status, eligible or silently eligible, in Chrome's language lang:
// GetRoleDescriptionFromImageAnnotationStatusOrFromAttribute
// (ax_platform_node_base.cc), over an aria-roledescription, handed to NVDA
// as the IA2 roledescription attribute and get_localizedExtendedRole.
// NVDA speaks it as the role text as it is (Ia2Web._get_roleText), not
// lowercased: "Unlabeled graphic" in English, "Grafik ohne Label" in German.
// The session sets it as the element's AXState.RoleDescription, which NVDA's
// wording reads as any aria-roledescription. Chrome's prompt in the name is
// VoiceOverImageNameIn's, the same on Windows.
func NVDAUnlabeledImageRoleIn(lang Language) string {
	if r, ok := nvdaUnlabeledImageRoles[lang]; ok {
		return r
	}
	return voUnlabeledImageWords.role
}

// VoiceOverImageName is VoiceOverImageNameIn in the default language.
func VoiceOverImageName(name string, st VoiceOverImageAnnotation) string {
	return VoiceOverImageNameIn(DefaultLanguage, name, st)
}

// VoiceOverImageNameIn is the name Chrome gives VoiceOver for an element
// named name with image annotation status st: for VoiceOverImageEligible,
// Chrome's prompt in lang after the name, joined by ". " (alt="the" is "the.
// To get missing image descriptions, open the context menu." in English), or
// alone for a blank one; name as it is otherwise.
func VoiceOverImageNameIn(lang Language, name string, st VoiceOverImageAnnotation) string {
	if st != VoiceOverImageEligible {
		return name
	}
	w, ok := wordings[lang]
	if !ok {
		w = wordings[DefaultLanguage]
	}
	if strings.TrimSpace(name) == "" {
		return w.unlabeledImage.prompt
	}
	return name + ". " + w.unlabeledImage.prompt
}

// dateTimeWords are Chromium's words for its DateTime role (an <input> of
// type datetime-local, week or month) by the input type:
// IDS_AX_ROLE_DATE_TIME_LOCAL, IDS_AX_ROLE_WEEK, IDS_AX_ROLE_MONTH, otherwise ("")
// IDS_AX_ROLE_DATE_TIME (ax_strings.grd), which
// GetLocalizedStringForRoleDescription returns for kDateTime, whose AXRole
// is kAXDateFieldRole with no subrole (ax_platform_node_cocoa.mm). Medium
// confidence, from the source: TetraLogical's VO-mac.html has no rows for
// these types, and no recording with Chrome was found.
var dateTimeWords = map[string]string{
	"datetime-local": "local date and time picker", "week": "week picker",
	"month": "month picker", "": "date and time picker",
}

// dateTimeWord is w's word for a DateTime input of type inputType
// (dateTimeWords).
func dateTimeWord(w wording, inputType string) string {
	if word, ok := w.dateTimes[inputType]; ok {
		return word
	}
	return w.dateTimes[""]
}

// textFieldWords are Chromium's words for a text field by its input type
// (IDS_AX_ROLE_EMAIL, _TELEPHONE, _URL); any other type is the role's word.
var textFieldWords = map[string]string{"email": "email", "tel": "telephone", "url": "url"}

// wordings is the wording of each Language.
var wordings = map[Language]wording{
	LanguageEnUS: englishWording(LanguageEnUS, "checkbox", "checked", "unchecked"),
	LanguageEnGB: englishWording(LanguageEnGB, "tick box", "ticked", "unticked"),
	LanguageDe:   germanWording(),
	LanguageFr:   frenchWording(),
	LanguageEs:   spanishWording(),
	LanguageIt:   italianWording(),
	LanguagePtBR: portugueseWording(),
	LanguageNl:   dutchWording(),
	LanguageJa:   japaneseWording(),
	LanguageZhCN: chineseSimplifiedWording(),
	LanguageZhTW: chineseTraditionalWording(),
	LanguageKo:   koreanWording(),
	LanguageRu:   russianWording(),
	LanguageSv:   swedishWording(),
	LanguagePl:   polishWording(),
}

// englishWording is an English variant's wording: Chromium's English words
// but for the checkbox's, which en-GB's .xtb has as "Tick box", and VoiceOver's
// state words.
func englishWording(lang Language, checkbox, checked, unchecked string) wording {
	return wording{
		roles: withRoles(roleWords, map[string]string{"checkbox": checkbox}), checked: checked, unchecked: unchecked,
		menuChecked: voSelectMenuWords.checkmark[lang],
		chromeRoles: voChromeRoleWords, textFields: textFieldWords, dateTimes: dateTimeWords,
		// "heading" is Chromium's IDS_AX_ROLE_HEADING; "level N" VoiceOver's,
		// from the heading's AXValue.
		headingLevel: "heading level %d",
		toggleButton: "toggle button", popUpButton: "pop-up button", webArea: VoiceOverWebArea,
		unlabeledImage: voUnlabeledImageWords,
	}
}

// heardWord is voHeardWords' word in w's language (wording.heard).
func (w wording) heardWord(word string) string {
	if t, ok := w.heard[word]; ok {
		return t
	}
	return word
}

// withRoles is m with words' entries added or replaced.
func withRoles(m, words map[string]string) map[string]string {
	out := make(map[string]string, len(m)+len(words))
	for k, v := range m {
		out[k] = v
	}
	for k, v := range words {
		out[k] = v
	}
	return out
}

// VoiceOverWebAreaIn is Chrome's web area as VoiceOver says it in lang (the
// zero value meaning DefaultLanguage): VoiceOver's own word in English,
// "web content" (VoiceOverWebArea), not Chrome's AXRoleDescription "HTML
// content"; in German that AXRoleDescription, IDS_AX_ROLE_WEB_AREA's
// "HTML-Inhalte", low confidence, as VoiceOver's own German word for it
// isn't published. A hint, which stays English (voiceover_de.go), has
// VoiceOverWebArea.
func VoiceOverWebAreaIn(lang Language) string {
	w, ok := wordings[lang]
	if !ok {
		w = wordings[DefaultLanguage]
	}
	return w.webArea
}

// setRoles are the roles VoiceOver gives a position in ("2 of 5"); NVDA
// reads one for any role Chromium gives one (see announceElementNVDAWith).
// A description list's term (<dt>) is said with its number among the
// list's terms: TetraLogical (VoiceOver with Chrome 139): "in Chrome, the
// current dt list item number out of the overall number of dt elements is
// also announced".
var setRoles = map[string]bool{
	"radio": true, "option": true, "tab": true, "menuitem": true,
	"menuitemcheckbox": true, "menuitemradio": true, "treeitem": true,
	"listitem": true, "term": true,
}

// Announce returns what a screen reader says when cur is focused (or
// changes) right after prev was (nil when nothing was), in lang (the zero
// value meaning DefaultLanguage), one spoken item per string, in the order
// they are spoken. session.StartAnnouncing calls it for every focus change
// and every change to the focused element as it happens, so a batch of
// actions is heard step by step.
//
// Like a real screen reader, it only speaks about what happened:
//   - Focus moved to another element (or nothing was focused before): the
//     containers focus has entered (those not shared with prev's context: a
//     dialog with its count of items, a list or table with its size, …),
//     then the element (name, value, states, role, a table cell's headers
//     and coordinates, position, description), then its active descendant
//     if it has one; then the innermost group, the tab lists and logs
//     entered (voGroupAfterItem; a group in a list box or menu with its
//     place, voListGroupWords), and the landmark focus is in when it isn't
//     the one the VoiceOver cursor was in ("Note", "edit text", "main";
//     voLandmarkWords). A toolbar, heading or list box entered isn't said
//     (voUnsaidOnEntry); a menu entered is said after the element
//     (voMenuAfterItem).
//   - Focus stayed on the same element: only what changed (its name, value
//     or states), and its active
//     descendant if that moved (in full, a cell's headers only for the row
//     or column it moved to) or changed (only the change). Only the states
//     Chromium posts VoiceOver a notification for are said (checked,
//     pressed, expanded, invalid; not selected, visited, current, the popup,
//     required or dimmed, see voNotifiedStates); an item whose selection
//     toggles in a multi-selectable container is said again in full
//     (voSelectionReread). An editable combo box's active descendant is
//     its selected child, not a focus (VoiceOverEditableComboBox): a new
//     one says its name and position only, one going away as it
//     collapses with the value changed reads the combo box again
//     (voComboBoxReread), and expanding says the popup it controls after
//     "expanded" (voControlledPopupWords). Two changes say the control
//     again: a checkbox's, switch's, radio button's, menu item checkbox's
//     or radio's, or toggle button's checked or pressed state says the new
//     state word, then the name and role ("checked", "Agree", "checkbox"
//     after Space; a toggle button released, "Bold", "toggle button";
//     voToggleWords; the radio and menu item ones and "mixed" are inferred
//     from Chromium, not recorded), and expanding or collapsing anything
//     but a row, tree item or combo box reads it as on focus, without its
//     context ("Filter details", "expanded", "button"; voExpandedReread;
//     a toggle button keeps its "expanded" / "collapsed" there, not
//     measured).
//   - Nothing changed, nothing is focused, or the element is ignored:
//     nothing (an empty slice).
//
// The wording is modelled on VoiceOver. The order within an element is name,
// value, states, role, position, description (a native <select>, a file
// input and a meter say their value before their name; a link keyboard focus
// reaches says its states and role first, voRoleFirst). A toggle button
// (a button with aria-pressed) says no "collapsed" / "expanded"
// (voUnsaidExpanded).
func Announce(cur, prev *FocusedElement, lang Language) []string {
	return AnnounceWith(cur, prev, lang, VoiceOverOptions{})
}

// AnnounceWith is Announce with VoiceOver's settings o (Announce has its
// defaults): with "Speak column and row numbers" off, a table cell's
// coordinates are left out; with "Speak header when navigating across a
// table row" off, a cell reached across a row leaves out its column header;
// a control set to Custom in "Additional options" (o.Controls) says its
// parts in its order ("checked", "Agree", "checkbox" for Status first).
//
// The VoiceOver cursor is taken to have followed focus to prev (to be on
// the web area when prev is nil): AnnounceAtWith takes where it is.
func AnnounceWith(cur, prev *FocusedElement, lang Language, o VoiceOverOptions) []string {
	cur, prev = voFocusPair(cur, prev)
	var cursor []ContextItem
	if prev != nil {
		cursor = prev.Context
	}
	return announce(cur, prev, cursor, voWording(lang, o))
}

// AnnounceAtWith is AnnounceWith with the VoiceOver cursor on an item inside
// cursor (its containers, outermost first, the item itself last when it is
// a landmark or a dialog; nil for the web area): after a focus move, the
// landmark focus is in is said when it isn't the one the cursor was in
// (voLandmarkWords). The cursor follows focus, but stays where it was when
// focus is lost and moves as VoiceOver reads, so it needn't be on prev.
func AnnounceAtWith(cur, prev *FocusedElement, cursor []ContextItem, lang Language, o VoiceOverOptions) []string {
	cur, prev = voFocusPair(cur, prev)
	return announce(cur, prev, cursor, voWording(lang, o))
}

// VoiceOverFocus is the object VoiceOver has as its focus with fe focused:
// the object Chromium's accessibility focus is on inside fe's user agent
// shadow tree (FocusedElement.NVDAFocus: a date or time input's spin
// button, a media element's control), fe itself when there is none. On
// macOS Chromium fires NSAccessibilityFocusedUIElementChangedNotification
// for its manager's focus, that inner object, and value changes for it
// (browser_accessibility_manager_mac.mm), so VoiceOver follows it as NVDA
// does. Medium confidence: TetraLogical (VoiceOver with Chrome 139 on macOS
// 15.5) has a date input's fields moved between with Left/Right and
// adjusted with Up/Down, a time input's as steppers, and a named video's
// controls read one by one.
//
// The highlighted row of a popup Chrome draws for fe (FocusedElement.NVDAPopup:
// a <datalist> suggestion, a date picker's day, a time picker's value)
// comes first, as for NVDA: Chrome makes it the platform focus on macOS too
// (AXPlatformNode::SetPopupFocusOverride for the autofill popup, whose row
// text Chrome builds for VoiceOver, GetVoiceOverStringFromSuggestion; the
// focus inside Blink's date and time page popups, AXNodeObject::ChooserPopup),
// and TetraLogical has VoiceOver with Chrome arrowing through a datalist's
// suggestions. Low confidence for the wording (see voPopupRow).
//
// The element focus is on inside a web component's shadow root
// (ComponentFocus) is VoiceOver's focus too: Chromium builds one tree from
// the flat tree for every platform, its focus that inner element, and
// BrowserAccessibilityManagerMac posts its focus, value and expanded
// notifications for it as for the light DOM's.
func VoiceOverFocus(fe *FocusedElement) *FocusedElement {
	if fe == nil || fe.Ignored {
		return fe
	}
	if fe.NVDAPopup != nil {
		return voPopupRow(fe)
	}
	if fe.NVDAFocus == nil {
		return fe
	}
	in := *fe.NVDAFocus
	in.Unfocused = fe.Unfocused
	return &in
}

// voPopupRow is the highlighted row of the popup Chrome draws for fe
// (fe.NVDAPopup) as VoiceOver's focus, spoken as any focus moving there:
// the containers it enters, then the row's name, states and position, the
// same row data NVDA speaks. No recording of VoiceOver in these popups was
// found, so the wording, from the shared focus speech, is low confidence;
// what it gives is kept in this one table:
//
//	a <datalist> suggestion   "list box", "3 items", "Apple", "selected", "1 of 3"
//	                          then "Banana Yellow", "selected", "2 of 3"
//	a date picker's day       "table", "Monday, January 15, 2024", "selected"
//	                          ("current date" after "selected" on today)
//	a time picker's column    "Hours", "list box", "12 items", "09", "selected", "9 of 12"
//	a calendar's Clear button "Clear", "button"
//	closing the popup         the field again, with its new value
//
// A popup row has no hint (voiceOverHint). A calendar cell's place in its
// table (TableCell, which NVDA speaks) is left out, as it always was here.
func voPopupRow(fe *FocusedElement) *FocusedElement {
	in := *fe.NVDAPopup
	in.NVDAFocus, in.NVDAPopup = nil, nil
	in.TableCell = nil
	in.Unfocused = fe.Unfocused
	return &in
}

// voFocusPair is cur and prev as VoiceOver speaks them: focus staying on a
// date, time or media element (cur and prev the same node) while
// Chromium's focus is inside its shadow tree is VoiceOver's focus moving
// there or changing (VoiceOverFocus). A field after another is its name
// (Chrome's), its value, "stepper"; the same field with a new value says
// only that value, as any stepper's; a control after the media element
// itself (focused before its controls) is the control, the element not
// entered again. Focus first reaching the element (from another, or none)
// speaks the element: "Born", "date picker"; a named video's name, "group".
// The per-field wording is low confidence: nobody recorded it.
//
// Focus inside a web component's shadow root (ComponentFocus) is the inner
// element's alone, whether focus came from elsewhere or moved inside the
// host: Chromium's focus is never on the host then, so VoiceOver speaks
// the inner element ("More", "collapsed", "button"), as any focus moving
// there or changing, never the host first.
func voFocusPair(cur, prev *FocusedElement) (*FocusedElement, *FocusedElement) {
	if cur != nil && cur.ComponentFocus {
		cur = VoiceOverFocus(cur)
	}
	if prev != nil && prev.ComponentFocus {
		prev = VoiceOverFocus(prev)
	}
	if cur == nil || cur.Ignored || prev == nil || prev.Ignored || cur.NodeID == 0 || prev.NodeID != cur.NodeID {
		return cur, prev
	}
	if cur.NVDAPopup != nil || prev.NVDAPopup != nil {
		// Into, through or out of a popup Chrome draws for the element
		// (voPopupRow): VoiceOver's focus moves between its rows and the
		// element (or the object inside it), each a focus change. Back
		// from the popup, the element's containers aren't entered again:
		// VoiceOver says the element alone, with its new value.
		c, p := VoiceOverFocus(cur), VoiceOverFocus(prev)
		if cur.NVDAPopup == nil {
			back := *p
			back.Context = c.Context
			p = &back
		}
		return c, p
	}
	if cur.NVDAFocus == nil {
		return cur, prev
	}
	in := VoiceOverFocus(cur)
	if prev.NVDAFocus != nil {
		return in, VoiceOverFocus(prev)
	}
	was := *prev
	was.ActiveDescendant = nil
	if len(in.Context) > len(prev.Context) {
		was.Context = in.Context[:len(prev.Context)+1]
	}
	return in, &was
}

// voWording is the wording for lang with VoiceOver's settings o.
func voWording(lang Language, o VoiceOverOptions) wording {
	w, ok := wordings[lang]
	if !ok {
		w = wordings[DefaultLanguage]
	}
	w.noCellNumbers = o.RowColumnNumbersOff
	w.noRowHeader = o.TableRowHeaderOff
	w.controls = o.Controls
	w.speech = o.SpeechVerbosity
	w.cursor = o.Cursor
	w.headingRoleFirst = o.HeadingRoleFirst
	return w
}

// AnnounceAll is Announce for both modelled screen readers: what VoiceOver
// says (Announce) and what NVDA says (AnnounceNVDA) for the same event,
// merged into one list, each item marked with who says it. What both say
// (e.g. the name) is one item for both; a word only one of them uses is its
// alone, before the next shared item, VoiceOver's first. lang words
// VoiceOver, nvda NVDA (nil for NVDA's own English); s are NVDA's settings
// (nil for its defaults).
func AnnounceAll(cur, prev *FocusedElement, lang Language, nvda *nvdalocale.Locale, s *NVDASettings) []Announcement {
	return AnnounceAllSince(cur, prev, prev, lang, nvda, s)
}

// AnnounceAllSince is AnnounceAll when the two screen readers last heard of
// the focus at different times: VoiceOver as voiceOverPrev, NVDA as
// nvdaPrev (NVDA hears some changes VoiceOver doesn't: see
// session.StartAnnouncing).
func AnnounceAllSince(cur, voiceOverPrev, nvdaPrev *FocusedElement, lang Language, nvda *nvdalocale.Locale, s *NVDASettings) []Announcement {
	return AnnounceAllSinceWith(cur, voiceOverPrev, nvdaPrev, lang, VoiceOverOptions{}, nvda, s)
}

// AnnounceAllSinceWith is AnnounceAllSince with VoiceOver's settings o
// (AnnounceWith); NVDA's speech doesn't depend on them.
func AnnounceAllSinceWith(cur, voiceOverPrev, nvdaPrev *FocusedElement, lang Language, o VoiceOverOptions, nvda *nvdalocale.Locale, s *NVDASettings) []Announcement {
	return AnnounceEachSinceWith(cur, voiceOverPrev, cur, nvdaPrev, lang, o, nvda, s)
}

// AnnounceEachSinceWith is AnnounceAllSinceWith when VoiceOver reads the
// focused element as voiceOverCur (named by its custom label, say) and NVDA
// as nvdaCur.
func AnnounceEachSinceWith(voiceOverCur, voiceOverPrev, nvdaCur, nvdaPrev *FocusedElement, lang Language, o VoiceOverOptions, nvda *nvdalocale.Locale, s *NVDASettings) []Announcement {
	return mergeFeeds(AnnounceWith(voiceOverCur, voiceOverPrev, lang, o), AnnounceNVDA(nvda, s, nvdaCur, nvdaPrev))
}

// AnnounceEachSinceAtWith is AnnounceEachSinceWith with the VoiceOver cursor
// on an item inside voiceOverCursor (AnnounceAtWith); NVDA's speech doesn't
// depend on it.
func AnnounceEachSinceAtWith(voiceOverCur, voiceOverPrev *FocusedElement, voiceOverCursor []ContextItem, nvdaCur, nvdaPrev *FocusedElement, lang Language, o VoiceOverOptions, nvda *nvdalocale.Locale, s *NVDASettings) []Announcement {
	return mergeFeeds(AnnounceAtWith(voiceOverCur, voiceOverPrev, voiceOverCursor, lang, o), AnnounceNVDA(nvda, s, nvdaCur, nvdaPrev))
}

// mergeFeeds marks each item of voiceOver and nvda with who says it, keeping
// each feed's order: the items both say are a longest common subsequence of
// the two, marked for both, and before each, what only VoiceOver then what
// only NVDA says leading up to it.
func mergeFeeds(voiceOver, nvda []string) []Announcement {
	// lcs[i][j] is the length of the longest common subsequence of
	// voiceOver[i:] and nvda[j:].
	lcs := make([][]int, len(voiceOver)+1)
	for i := range lcs {
		lcs[i] = make([]int, len(nvda)+1)
	}
	for i := len(voiceOver) - 1; i >= 0; i-- {
		for j := len(nvda) - 1; j >= 0; j-- {
			if voiceOver[i] == nvda[j] {
				lcs[i][j] = lcs[i+1][j+1] + 1
			} else {
				lcs[i][j] = max(lcs[i+1][j], lcs[i][j+1])
			}
		}
	}
	out := make([]Announcement, 0, len(voiceOver)+len(nvda))
	i, j := 0, 0
	for i < len(voiceOver) || j < len(nvda) {
		switch {
		case i < len(voiceOver) && j < len(nvda) && voiceOver[i] == nvda[j]:
			out = append(out, Announcement{Text: voiceOver[i], VoiceOver: true, NVDA: true})
			i, j = i+1, j+1
		case i < len(voiceOver) && (j == len(nvda) || lcs[i+1][j] >= lcs[i][j+1]):
			out = append(out, Announcement{Text: voiceOver[i], VoiceOver: true})
			i++
		default:
			out = append(out, Announcement{Text: nvda[j], NVDA: true})
			j++
		}
	}
	return out
}

// VoiceOverRoleWords is what VoiceOver says of fe taken as its role alone
// ("out of edit text"): AnnounceWith, without the voBlankWord a nameless text
// field gets.
func VoiceOverRoleWords(fe *FocusedElement, lang Language, o VoiceOverOptions) []string {
	w := voWording(lang, o)
	w.noBlank = true
	w.noClickable = true
	// A Custom order decides what is said on focus, not the role word that
	// "out of …" names.
	w.controls = nil
	return announce(fe, nil, nil, w)
}

// announce is VoiceOver's speech for cur after prev, the VoiceOver cursor
// having been on an item inside cursor (its containers, outermost first,
// the item too when it is one; nil for the web area), the reference for
// the landmark said after a focus move (voLandmarkWords).
func announce(cur, prev *FocusedElement, cursor []ContextItem, w wording) []string {
	if cur == nil || cur.Ignored {
		return []string{}
	}
	out := []string{}
	if prev == nil || cur.NodeID == 0 || cur.NodeID != prev.NodeID {
		// A grid's active or focused row or cell is VoiceOver's focus, said
		// alone with its table after it.
		if words, ok := gridFocusVoiceOver(cur, prev, w); ok {
			return words
		}
		var prevCtx []ContextItem
		if prev != nil {
			prevCtx = voFocusContext(prev)
		}
		// A menu's or list box's active descendant is VoiceOver's focus,
		// the menu or list box a container entered (voDescendantFocus).
		ctx := voFocusContext(cur)
		tree, nested, inTree := voOutlineOf(cur)
		if inTree {
			if voToAncestorRow(cur, prev) && !w.cursor {
				// The page moved focus to the parent row. The VoiceOver
				// cursor jumping there (VO-Command-Backslash) reads it as
				// it reads any item it lands on.
				return voAncestorExpansion(cur, prev)
			}
			// VoiceOver says nothing of the tree or of anything in it as
			// focus moves to one of its items.
			ctx = ctx[:tree]
		}
		entered := enteredContext(ctx, prevCtx)
		// Of the groups entered, only the innermost is said
		// (voInnermostGroup); a menu whose group is said isn't
		// (voListGroupWords).
		inner := voInnermostGroup(entered)
		unsaidMenu := -1
		if inner > 0 && entered[inner-1].Role == "menu" {
			unsaidMenu = inner - 1
		}
		// after is what is said of the entered menus, after the item
		// (voMenuAfterItem), the innermost first; trail what is said after
		// everything else (voGroupAfterItem), the innermost first.
		var after, trail []string
		for i, c := range entered {
			parent := ""
			if j := len(ctx) - len(entered) + i - 1; j >= 0 {
				parent = ctx[j].Role
			}
			if voSaidGroup(c) && i != inner {
				continue
			}
			word := contextRoleWord(c, w)
			switch {
			case word == "":
			case voLandmarkRoles[c.Role] || (voUnsaidOnEntry[c.Role] && !voPopupList(c, cur)) || i == unsaidMenu:
				// A landmark is said by voLandmarkWords, after the item; a
				// toolbar, a heading or a list box isn't said, nor a menu
				// around the group said.
			case voListGroup(c, parent):
				trail = append(voListGroupWords(c, word), trail...)
			case voDialogRoles[c.Role]:
				out = appendNonEmpty(out, c.Name, word, dialogSizeVoiceOver(c.DialogItems))
			case voMenuAfterItem[c.Role]:
				after = append(appendNonEmpty(nil, word, c.Name, menuSizeVoiceOver(c.MenuItems)), after...)
			case voGroupAfterItem(c):
				trail = append(appendNonEmpty(nil, c.Name, word), trail...)
			default:
				out = appendNonEmpty(out, c.Name, word, tableSizeVoiceOver(c.Role, c.TableRows, c.TableColumns),
					listSizeVoiceOver(c.Role, c.ListItems), sortSpeechVoiceOver(element{role: c.Role, state: c.State}))
			}
		}
		trail = append(trail, voLandmarkWords(cur.Context, cursor, w)...)
		before := spokenCellVoiceOver(prev)
		item := elementOf(cur)
		if inTree {
			item = voOutlineRow(item, cur, nested)
		}
		ad := cur.ActiveDescendant
		if voDescendantFocus(cur) {
			item, ad = descendantIn(cur, ad), nil
		}
		out = append(out, announceElement(item, w, before)...)
		out = append(out, after...)
		switch {
		case ad == nil:
		case ad.VoiceOverSelectMenu != nil:
			out = append(out, voSelectMenuOpening(ad, w)...)
		default:
			out = append(out, announceElement(descendantIn(cur, ad), w, before)...)
		}
		return append(out, trail...)
	}

	if words, ok := voSelectMenu(cur, prev, w); ok {
		return words
	}
	if item, ok := voSelectionReread(cur, prev); ok {
		return append(out, announceElement(item, w, spokenCellVoiceOver(prev))...)
	}
	now, before := elementOf(cur), elementOf(prev)
	// An editable combo box's active descendant is its selected child to
	// VoiceOver, not its focus (VoiceOverEditableComboBox).
	combo := VoiceOverEditableComboBox(cur)
	// Only the recorded case: it goes away as the combo box collapses with
	// its value changed (Enter on an option, not Escape).
	reread := combo && cur.ActiveDescendant == nil && prev.ActiveDescendant != nil && !expandedNow(cur) && expandedNow(prev) &&
		now.value != before.value
	switch {
	case reread:
		out = append(out, voComboBoxReread(now, w)...)
		out = append(out, changedItems(now, before, w, VoiceOverEditable(cur))...)
	case voExpandedReread(now, before):
		// The control again, as on focus: its value and other states are
		// in it, so nothing more of it is said. A toggle button keeps its
		// new expanded state here (not measured).
		rw := w
		rw.keepExpanded = true
		out = append(out, announceElement(now, rw, nil)...)
	case voToggleChanged(now, before):
		out = append(out, voToggleWords(now, w)...)
		// Its name and checked or pressed word are said; what else changed
		// (its value, invalid) follows.
		before.name = now.name
		before.state.Checked, before.state.Pressed = now.state.Checked, now.state.Pressed
		out = append(out, changedItems(now, before, w, VoiceOverEditable(cur))...)
	default:
		if now.name != before.name {
			out = appendNonEmpty(out, now.name)
		}
		out = append(out, voRowExpansion(changedItems(now, before, w, VoiceOverEditable(cur)), now, before, cur.VoiceOverRow)...)
	}
	if combo && expandedNow(cur) && !expandedNow(prev) {
		out = append(out, voControlledPopupWords(cur.VoiceOverPopup, w)...)
	}
	switch ad, pad := cur.ActiveDescendant, prev.ActiveDescendant; {
	case ad == nil:
	case pad == nil || ad.NodeID == 0 || ad.NodeID != pad.NodeID:
		if combo {
			out = append(out, voSelectedChildWords(descendantIn(cur, ad))...)
			break
		}
		if words, ok := gridFocusVoiceOver(cur, prev, w); ok {
			return append(out, words...)
		}
		out = append(out, announceElement(descendantIn(cur, ad), w, spokenCellVoiceOver(prev))...)
	default:
		a, b := descendantIn(cur, ad), descendantIn(prev, pad)
		if a.name != b.name {
			out = appendNonEmpty(out, a.name)
		}
		out = append(out, changedItems(a, b, w, false)...)
	}
	return out
}

// VoiceOverEditableComboBox reports whether fe is an editable combo box
// whose active descendant VoiceOver hears as its selected child, not as a
// focus: a combobox on an <input> or <textarea> (Chromium's
// kTextFieldWithComboBox: <input role="combobox">, and <input list>; a
// contenteditable one is a kComboBoxMenuButton, with a focus change), not
// a native <select>, with no popup row Chrome draws for it
// (FocusedElement.NVDAPopup) and no inner focus (NVDAFocus). On macOS
// Chromium's
// BrowserAccessibilityManagerMac::FireGeneratedEvent posts
// NSAccessibilitySelectedChildrenChangedNotification on such a combo box
// when its active descendant changes, not a focus change ("we don't want to
// post a focus change because this will take the focus out of the combo box
// where the user might be typing",
// ui/accessibility/platform/browser_accessibility_manager_mac.mm). A list
// box, tree or grid with its own active descendant gets a focus change.
func VoiceOverEditableComboBox(fe *FocusedElement) bool {
	return fe != nil && !fe.Ignored && deref(fe.Role) == "combobox" && fe.Editable && fe.VoiceOverTextField && !fe.SelectElement &&
		fe.NVDAPopup == nil && fe.NVDAFocus == nil
}

// VoiceOverComboBoxChange reports whether cur, an editable combo box
// (VoiceOverEditableComboBox) still focused after prev, expanded or
// collapsed: VoiceOver speaks that (kAXExpandedChangedNotification, the
// selected children changing to none) before its echo of the key that did
// it, as real VoiceOver with Chrome does ("expanded", "list box",
// "Countries", "4 items", then the typed "c").
func VoiceOverComboBoxChange(cur, prev *FocusedElement) bool {
	if !VoiceOverEditableComboBox(cur) || prev == nil || prev.Ignored || cur.NodeID == 0 || cur.NodeID != prev.NodeID {
		return false
	}
	return expandedNow(cur) != expandedNow(prev)
}

// expandedNow reports whether fe is expanded.
func expandedNow(fe *FocusedElement) bool {
	return fe != nil && fe.Expanded != nil && *fe.Expanded
}

// voComboBoxReread is what VoiceOver says of e, an editable combo box
// (VoiceOverEditableComboBox), when its active descendant goes away as it
// collapses (the recorded case; Enter on an option): its
// selected children change to none, and VoiceOver reads the combo box
// itself in full, as on focus without the context it is in, but its value
// first: "Chile", "Country", "list box pop-up", "collapsed", "combo box"
// (real VoiceOver, macOS 26.7.3, Chrome 158, Enter on an option). No
// placeholder or "blank" stands in for the value it said first.
func voComboBoxReread(e element, w wording) []string {
	var out []string
	if v := voiceOverValue(e); v != e.name {
		out = appendNonEmpty(out, v)
	}
	e.value = ""
	e.state.Placeholder = nil
	w.noBlank = true
	return append(out, announceElement(e, w, nil)...)
}

// voControlledPopupWords is what VoiceOver says, after "expanded", of the
// popup an editable combo box controls (FocusedElement.VoiceOverPopup): its
// role word, its name and, for a list box, its count of items: "list box",
// "Countries", "4 items" (real VoiceOver, macOS 26.7.3, Chrome 158).
// Chromium gives VoiceOver the aria-controls targets as AXLinkedUIElements
// (browser_accessibility_cocoa.mm). Nothing when it is unknown or has no
// role word.
func voControlledPopupWords(p *ContextItem, w wording) []string {
	if p == nil {
		return nil
	}
	word := contextRoleWord(*p, w)
	if word == "" {
		return nil
	}
	return appendNonEmpty(nil, word, p.Name, listSizeVoiceOver(p.Role, p.ListItems))
}

// voSelectedChildWords is what VoiceOver says of e, an editable combo box's
// new active descendant, heard as the combo box's selected child
// (VoiceOverEditableComboBox): its name and position only, no state word:
// "Canada", "1 of 4", where a list box's own active descendant, a focus
// change, says "Canada", "selected", "1 of 4" (real VoiceOver, macOS
// 26.7.3, Chrome 158).
func voSelectedChildWords(e element) []string {
	if e.ignored {
		return nil
	}
	out := appendNonEmpty(nil, e.name)
	if setRoles[e.role] && e.posInSet > 0 && e.setSize > 0 {
		out = append(out, strconv.Itoa(e.posInSet)+" of "+strconv.Itoa(e.setSize))
	}
	return out
}

// element is what Announce needs of a FocusedElement or an ActiveDescendant.
type element struct {
	ignored bool
	// inMenu is set when its parent is a menu (role "menu"): a menuitem there
	// that opens a popup is a "submenu" (voSubmenuWord).
	inMenu bool
	// inMenuGroup is set when its parent is a group whose parent is a menu: a
	// menuitem there that opens a dialog is a "button", as directly in a menu.
	inMenuGroup bool
	// inTreeGrid is set for a row whose table is a treegrid
	// (treeGridRowNVDA): a tree view item to NVDA.
	inTreeGrid bool
	// inBuffer is set for a browse mode field (browseElement): NVDA reads
	// its states from the virtual buffer, not the focus object's IAccessible.
	inBuffer   bool
	role       string
	chromeRole string // Chromium's internal role, when role stands in for one
	name       string
	// text is its text content (FocusedElement.Text): what VoiceOver says
	// of a status in place of its name (statusName), and of a titled <abbr>
	// after its role.
	text        string
	value       string
	description string
	// nvdaDialogText is the message text NVDA's Dialog overlay gives it as
	// its description when it has none (FocusedElement.NVDADialogText,
	// ContextItem.NVDADialogText; nvdaDescription). VoiceOver ignores it.
	nvdaDialogText string
	state          AXState
	posInSet       int
	setSize        int
	// nvdaPosInSet and nvdaSetSize are the position NVDA reads
	// (FocusedElement.NVDAPosInSet / NVDASetSize).
	nvdaPosInSet int
	nvdaSetSize  int
	// nvdaSelectedCells is how many items NVDA finds selected in its table
	// (FocusedElement.NVDASelectedCells).
	nvdaSelectedCells int
	// lastTreeLevel is the tree or list item level NVDA said first last
	// (FocusedElement.LastTreeLevel), when the session tracks it.
	lastTreeLevel *int
	trackLevel    bool
	// caret is an editable field's text at its caret (FocusedElement.Caret).
	caret *FieldCaret
	// nameFromContents is set when its name comes from its contents
	// (Chromium's NameFrom kContents).
	nameFromContents bool
	// nameFromLabelledBy is set when its name comes from aria-labelledby.
	nameFromLabelledBy bool
	// nameFrom is where its name comes from (nameFrom): a labelled
	// <optgroup> is one labelled by aria-label or aria-labelledby
	// (VoiceOverLabelledOptGroup).
	nameFrom string
	// valueText is set when value is a value text (Chromium's, else
	// aria-valuetext), not the number.
	valueText bool
	// cell is where it is in its table, when it is a table cell.
	cell *BrowseTableCell
	// tableRows and tableColumns are its size, when it is a table.
	tableRows, tableColumns int
	// focused and offscreen are Chromium's focused and off screen states,
	// which NVDA speaks only for a query (NVDAReportFocus sets them).
	focused, offscreen bool
	// group is set when the VoiceOver cursor is on it as a group it hasn't
	// interacted with (FocusedElement.VoiceOverGroup).
	group bool
	// landmark is set with group for a landmark VoiceOver reads through
	// (FocusedElement.VoiceOverLandmark).
	landmark bool
	// math is MathCAT's speech for it, when it is math
	// (FocusedElement.MathSpeech).
	math []string
	// voMath is VoiceOver's words for a <math>'s expression
	// (FocusedElement.VoiceOverMath).
	voMath string
	// voClickable is set when VoiceOver says "clickable" for it
	// (FocusedElement.VoiceOverClickable).
	voClickable bool
	// voImage is its image annotation status, which VoiceOver says as
	// "Unlabeled graphic" (FocusedElement.VoiceOverImageAnnotation).
	voImage VoiceOverImageAnnotation
}

// nameFromContents reports whether the name sources give a name that comes
// from the element's contents: the first one not superseded is "contents".
func nameFromContents(sources []NameSource) bool {
	return nameFrom(sources) == "contents"
}

// nameFrom is where the name sources' name comes from: the first one not
// superseded's From; "" for none.
func nameFrom(sources []NameSource) string {
	for _, ns := range sources {
		if !ns.Superseded {
			return ns.From
		}
	}
	return ""
}

// parentIsMenuGroup reports whether the nearest ancestor in ctx (outermost
// first) is a group whose own parent is a menu.
func parentIsMenuGroup(ctx []ContextItem) bool {
	n := len(ctx)
	return n > 1 && ctx[n-1].Role == "group" && ctx[n-2].Role == "menu"
}

// parentIsMenu reports whether the nearest ancestor in ctx (outermost
// first) is a menu.
func parentIsMenu(ctx []ContextItem) bool {
	return len(ctx) > 0 && ctx[len(ctx)-1].Role == "menu"
}

// treeGridRowNVDA reports whether an element with role, whose ancestors
// are ctx (outermost first), is a row of a treegrid: its parent, or its row
// group's parent, is the treegrid. Chromium exposes it on Windows as
// ROLE_SYSTEM_OUTLINEITEM only then (IsInTreeGrid); any other row stays a
// table row.
func treeGridRowNVDA(role string, ctx []ContextItem) bool {
	if role != "row" {
		return false
	}
	i := len(ctx) - 1
	if i >= 0 && ctx[i].Role == "rowgroup" {
		i--
	}
	return i >= 0 && ctx[i].Role == "treegrid"
}

func elementOf(fe *FocusedElement) element {
	return element{
		ignored: fe.Ignored, inMenu: parentIsMenu(fe.Context), inMenuGroup: parentIsMenuGroup(fe.Context), inTreeGrid: fe.InTreeGrid || treeGridRowNVDA(deref(fe.Role), fe.Context), role: deref(fe.Role), chromeRole: fe.ChromeRole, name: deref(fe.Name), text: deref(fe.Text),
		value: spokenValue(fe.Value, fe.ValueText, fe.Aria), description: deref(fe.Description), nvdaDialogText: fe.NVDADialogText,
		valueText: hasValueText(fe.ValueText, fe.Aria), nameFrom: nameFrom(fe.NameSources), nameFromLabelledBy: nameFrom(fe.NameSources) == "aria-labelledby",
		state: fe.AXState, posInSet: derefInt(fe.PosInSet), setSize: derefInt(fe.SetSize),
		nvdaPosInSet: fe.NVDAPosInSet, nvdaSetSize: fe.NVDASetSize, nvdaSelectedCells: fe.NVDASelectedCells,
		lastTreeLevel: fe.LastTreeLevel, trackLevel: fe.TrackTreeLevel, caret: fe.Caret,
		nameFromContents: nameFromContents(fe.NameSources), cell: fe.TableCell,
		tableRows: fe.TableRows, tableColumns: fe.TableColumns, group: fe.VoiceOverGroup, landmark: fe.VoiceOverGroup && fe.VoiceOverLandmark, math: fe.MathSpeech, voMath: fe.VoiceOverMath,
		voClickable: fe.VoiceOverClickable, voImage: fe.VoiceOverImageAnnotation,
	}
}

// descendantIn is fe's active descendant ad as VoiceOver sees it: ad's Context
// holds its ancestors inside fe, so when that is empty its parent is fe itself.
func descendantIn(fe *FocusedElement, ad *ActiveDescendant) element {
	e := descendantOf(ad)
	e.inMenu = parentIsMenu(ad.Context) || (len(ad.Context) == 0 && deref(fe.Role) == "menu")
	e.inMenuGroup = parentIsMenuGroup(ad.Context) ||
		(len(ad.Context) == 1 && ad.Context[0].Role == "group" && deref(fe.Role) == "menu")
	return e
}

func descendantOf(ad *ActiveDescendant) element {
	if ad.Missing {
		return element{ignored: true}
	}
	return element{
		ignored: ad.Ignored, role: deref(ad.Role), chromeRole: ad.ChromeRole, name: deref(ad.Name), text: deref(ad.Text),
		value: spokenValue(ad.Value, ad.ValueText, ad.Aria), description: deref(ad.Description),
		valueText: hasValueText(ad.ValueText, ad.Aria), nameFrom: nameFrom(ad.NameSources), nameFromLabelledBy: nameFrom(ad.NameSources) == "aria-labelledby",
		state: ad.AXState, posInSet: derefInt(ad.PosInSet), setSize: derefInt(ad.SetSize),
		nvdaPosInSet: ad.NVDAPosInSet, nvdaSetSize: ad.NVDASetSize, nvdaSelectedCells: ad.NVDASelectedCells,
		lastTreeLevel: ad.LastTreeLevel, trackLevel: ad.TrackTreeLevel,
		nameFromContents: nameFromContents(ad.NameSources), cell: ad.TableCell,
		voClickable: ad.VoiceOverClickable,
	}
}

// spokenValue is the value a screen reader reads: the human-readable value
// text when there is one (Chromium's, else aria-valuetext), else the value.
func spokenValue(value, valueText *string, aria map[string]string) string {
	if t := deref(valueText); t != "" {
		return t
	}
	if t := aria["aria-valuetext"]; t != "" {
		return t
	}
	return deref(value)
}

// hasValueText reports whether spokenValue gives a value text, not the value.
func hasValueText(valueText *string, aria map[string]string) bool {
	return deref(valueText) != "" || aria["aria-valuetext"] != ""
}

// voiceOverValue is the value VoiceOver says for e (its words; NVDA's are
// e.value): a progress bar's number as a percentage of its range
// (progressPercent); anything else's, or a progress bar's value text, as it
// is. TetraLogical (VoiceOver with Chrome 139 on macOS 15.5, VO-mac.html):
// "accessible name (if present) + current percentage value + 'progress
// indicator'". Chromium gives VoiceOver the number with its minimum and
// maximum (ax_platform_node_cocoa.mm), and VoiceOver makes the percentage.
func voiceOverValue(e element) string {
	if e.role != "progressbar" || e.valueText || e.value == "" {
		return e.value
	}
	if p, ok := progressPercent(e.value, e.state.ValueMin, e.state.ValueMax); ok {
		return p
	}
	return e.value
}

// progressPercent is value, a progress bar's number, as VoiceOver says it:
// round((value - min) / (max - min) × 100) followed by voPercentWord ("40
// percent"). min and max are Chromium's; it always gives them (0 and 1 for a
// native <progress> without max, HTMLProgressElement's, 0 and 100 for ARIA's
// defaults), and 0 and 100 stand in when one is missing. False when value
// isn't a number or the range is empty.
func progressPercent(value string, valueMin, valueMax *float64) (string, bool) {
	v, err := strconv.ParseFloat(strings.TrimSpace(value), 64)
	if err != nil {
		return "", false
	}
	lo, hi := 0.0, 100.0
	if valueMin != nil {
		lo = *valueMin
	}
	if valueMax != nil {
		hi = *valueMax
	}
	if hi <= lo {
		return "", false
	}
	return strconv.Itoa(int(math.Round((v-lo)/(hi-lo)*100))) + " " + voPercentWord, true
}

// announceElement is e announced in full: name, value (voiceOverValue; an
// empty field's placeholder in its place; a native <select>'s, a file
// input's and a meter's value comes before the name: "Medium, Size, menu
// pop-up, collapsed, button"; a meter named by aria-labelledby says none),
// states, role ("blank" after it for an empty text field with no name or one
// named only by its placeholder, isBlankTextField), a table's size, a table
// cell's headers and coordinates (after before, the cell spoken before it,
// nil for none: see cellSpeechVoiceOver; the VoiceOver cursor reaching a
// cell or header cell says its row and headers before its name, no role
// word, and its column after: cursorCellVoiceOver), a header's sort direction
// (sortSpeechVoiceOver), "clickable" for an element clickable by a click
// handler alone (VoiceOverClickableWord), position, description, key
// shortcuts (appendKeyShortcutsVoiceOver). A description VoiceOver gets as the help
// tag (helpTagOf) isn't spoken here but as the hint (VoiceOverHint). An
// ignored element says nothing. A control set to Custom in VoiceOver's
// "Additional options" (w.controls) says its parts in its order instead
// (announceInOrder). A link keyboard focus reaches says its states and role
// before its name (voRoleFirst). A toggle button's "collapsed" / "expanded"
// isn't said (voUnsaidExpanded).
func announceElement(e element, w wording, before *BrowseTableCell) []string {
	if e.ignored {
		return nil
	}
	e = voUnsaidExpanded(e, w)
	var out []string
	value := voiceOverValue(e)
	if isMeter(e) && e.nameFromLabelledBy {
		// TetraLogical: "If the [meter] element is labelled using the
		// aria-labelledby attribute, the value is not announced by VO in
		// Chrome."
		value = ""
	}
	if e.voMath != "" && e.chromeRole == "MathMLMath" {
		return voMathWords(e, w)
	}
	// voSayLast's "Last heading" keeps its recorded role-first wording
	// (voRoleFirst), whatever a heading's Custom order.
	if order := customOrder(w.controls, e); order != nil && !(w.headingRoleFirst && e.role == "heading") {
		return announceInOrder(e, w, before, value, order)
	}
	name := e.name
	if e.role == "status" {
		name, value = statusName(e, value)
	}
	if t := abbrTitle(e); t != "" {
		name = t
	}
	cursorCell := cursorCellVoiceOver(e, w)
	if cursorCell {
		out = append(out, cursorCellLeadVoiceOver(e, before, !w.noCellNumbers, !w.noRowHeader)...)
	}
	roleFirst := voRoleFirst(e, w)
	if roleFirst {
		out = append(out, stateWords(e, w)...)
		out = appendNonEmpty(out, roleWord(e, w))
	}
	if valueFirst(e) {
		out = appendNonEmpty(out, value)
		if name != value {
			out = appendNonEmpty(out, name)
		}
	} else {
		out = appendNonEmpty(out, name)
		if value != name {
			out = appendNonEmpty(out, value)
		}
	}
	// An empty field's placeholder (Chromium's AXPlaceholderValue), in its
	// value's place: VoiceOver says "My birthday, M M D D Y Y Y Y, edit text".
	// A typed value silences it.
	if p := deref(e.state.Placeholder); e.value == "" && p != name {
		out = appendNonEmpty(out, p)
	}
	if !roleFirst {
		out = append(out, stateWords(e, w)...)
		if !cursorCell || deref(e.state.RoleDescription) != "" {
			out = appendNonEmpty(out, roleWord(e, w))
		}
	}
	if t := abbrText(e); t != "" {
		out = append(out, t)
	}
	if isBlankTextField(e) && !w.noBlank {
		out = append(out, voBlankWord)
	}
	out = appendNonEmpty(out, tableSizeVoiceOver(e.role, e.tableRows, e.tableColumns))
	if cursorCell {
		out = appendNonEmpty(out, cursorCellColumnVoiceOver(e, before, !w.noCellNumbers))
	} else {
		out = append(out, cellSpeechVoiceOver(e, before, !w.noCellNumbers, !w.noRowHeader)...)
	}
	out = appendNonEmpty(out, sortSpeechVoiceOver(e))
	if voSaysClickable(e, w) {
		out = append(out, VoiceOverClickableWord)
	}
	if setRoles[e.role] && e.posInSet > 0 && e.setSize > 0 {
		out = append(out, strconv.Itoa(e.posInSet)+" of "+strconv.Itoa(e.setSize))
	}
	out = appendNonEmpty(out, descriptionWords(e))
	return appendKeyShortcutsVoiceOver(out, e)
}

// voToggleButton reports whether e is Chromium's toggle button: a button
// with aria-pressed (AXObject::ButtonRoleType, ahead of any popup).
func voToggleButton(e element) bool {
	return e.role == "button" && e.state.Pressed != nil
}

// voUnsaidExpanded is e without its expanded state when it is a toggle
// button (voToggleButton) and w doesn't keep it (wording.keepExpanded).
// Chromium exposes a toggle button to macOS as a check box
// (kToggleButton -> NSAccessibilityCheckBoxRole, subrole AXToggleButton,
// ax_platform_node_cocoa.mm), its pressed state as its value. It lists
// AXExpanded too (browser_accessibility_cocoa.mm), but VoiceOver reads the
// check box-style control with its value word and role only: recorded on
// macOS 26.7.3 and 27.2.1 with Chrome, Tab onto <button aria-pressed="false"
// aria-haspopup="dialog" aria-expanded="false"> says "Static period",
// "toggle button", not "collapsed". Not measured: a pressed one with
// aria-expanded="true", one without aria-haspopup (both inferred the same),
// and aria-expanded changing on a focused one (voExpandedReread keeps the
// word).
func voUnsaidExpanded(e element, w wording) element {
	if voToggleButton(e) && !w.keepExpanded {
		e.state.Expanded = nil
	}
	return e
}

// voRoleFirst reports whether VoiceOver says e's state words and role word
// before its name: a link keyboard focus reaches (not the VoiceOver cursor,
// w.cursor). Recorded with real VoiceOver on macOS 26.7.3 with Chrome 158 and
// Safari 26.6.2, which agree: Tab onto a link says "link", "Edit Revenue";
// onto the current page's, "current page", "link", "Dashboards"; the
// VoiceOver cursor reaching one (VO-Command-L) says "Read more", "link".
// Chromium only exposes the attributes (AXARIACurrent, AXVisited, the link
// role in ax_platform_node_cocoa.mm): the order is VoiceOver's. A heading is
// also said role first when w.headingRoleFirst is set
// (VoiceOverOptions.HeadingRoleFirst, voSayLast's "Last heading", "heading
// level 1", then its name, as recorded). Other roles weren't seen said role
// first.
func voRoleFirst(e element, w wording) bool {
	if w.headingRoleFirst && e.role == "heading" {
		return true
	}
	return !w.cursor && voControlOf(e) == VoiceOverControlLink
}

// voMathWords is what VoiceOver says for e, a <math> with an expression
// (element.voMath): "math" first, as Apple has VoiceOver announce it
// before an equation, then the expression in words ("x squared"), in place
// of a name; then its description and key shortcuts, as any element's.
func voMathWords(e element, w wording) []string {
	out := appendNonEmpty(nil, roleWord(e, w))
	out = append(out, e.voMath)
	out = appendNonEmpty(out, descriptionWords(e))
	return appendKeyShortcutsVoiceOver(out, e)
}

// announceInOrder is announceElement for a control set to Custom in
// VoiceOver's "Additional options" (customOrder): e's parts of VoiceOver's
// list (name, status, content, type) in order, each as announceElement
// words it, a part not in order left out. value is the value VoiceOver says
// (announceElement's). Content (the value, or an empty field's placeholder)
// applies only to a link, text field or text area (hasContentPart): another
// control's value stays where VoiceOver's default speech has it, before
// its name (valueFirst) or after it, at the start when the order has no
// name, and Content is ignored for it. The name and the value are said once
// when they are the same text, where the first of them comes. Status is the
// state words and "clickable" (AppleVis: "dimmed, visited, clickable,
// etc."). Type carries what follows the role word (an empty field with no
// name or named only by its placeholder: "blank", a table's size, a cell's
// headers and coordinates, a sort direction). The position in its set, the
// description and the key shortcuts aren't parts: they are always said,
// after the ordered parts, in VoiceOver's default order.
func announceInOrder(e element, w wording, before *BrowseTableCell, value string, order []VoiceOverSpeechPart) []string {
	var out []string
	content := hasContentPart(e)
	nameSaid, valueSaid := false, false
	sayName := func() {
		if e.name != "" && !(valueSaid && value == e.name) {
			out = append(out, e.name)
			nameSaid = true
		}
	}
	sayValue := func() {
		if value != "" && !(nameSaid && value == e.name) {
			out = append(out, value)
			valueSaid = true
		}
		if p := deref(e.state.Placeholder); e.value == "" && p != e.name {
			out = appendNonEmpty(out, p)
		}
	}
	if !content && !slices.Contains(order, VoiceOverPartName) {
		sayValue()
	}
	for _, part := range order {
		switch part {
		case VoiceOverPartName:
			switch {
			case content:
				sayName()
			case valueFirst(e):
				sayValue()
				sayName()
			default:
				sayName()
				sayValue()
			}
		case VoiceOverPartContent:
			if content {
				sayValue()
			}
		case VoiceOverPartStatus:
			out = append(out, stateWords(e, w)...)
			if voSaysClickable(e, w) {
				out = append(out, VoiceOverClickableWord)
			}
		case VoiceOverPartType:
			out = appendNonEmpty(out, roleWord(e, w))
			if isBlankTextField(e) && !w.noBlank {
				out = append(out, voBlankWord)
			}
			out = appendNonEmpty(out, tableSizeVoiceOver(e.role, e.tableRows, e.tableColumns))
			out = append(out, cellSpeechVoiceOver(e, before, !w.noCellNumbers, !w.noRowHeader)...)
			out = appendNonEmpty(out, sortSpeechVoiceOver(e))
		}
	}
	if setRoles[e.role] && e.posInSet > 0 && e.setSize > 0 {
		out = append(out, strconv.Itoa(e.posInSet)+" of "+strconv.Itoa(e.setSize))
	}
	out = appendNonEmpty(out, descriptionWords(e))
	return appendKeyShortcutsVoiceOver(out, e)
}

// appendKeyShortcutsVoiceOver appends e's aria-keyshortcuts, as one item and
// as written ("Control+S"; VoiceOver's punctuation level then says the "+":
// "Control plus S"), to what VoiceOver says of it in full. Chromium gives
// VoiceOver the raw string as AXKeyShortcutsValue (ax_platform_node_cocoa.mm),
// and VoiceOver speaks it on focus and with VO-Right Arrow (WebKit bug 221997,
// verified fixed on macOS 14.1.1 with Chrome 119). Low confidence: no source
// gives VoiceOver's words or their place; it goes last, after the position and
// the description (also when the description is the help tag), before the
// hint.
func appendKeyShortcutsVoiceOver(out []string, e element) []string {
	return appendNonEmpty(out, deref(e.state.KeyShortcuts))
}

// statusName is the name and value VoiceOver says for e, a status (an
// <output>, role=status), whose value VoiceOver says is value: its value,
// else its text, in place of both (voHeardWords' "status": "announced as
// output value + "status""), its name not said. A named one's role word
// follows (heardRoleWord); an unnamed one says its text alone.
func statusName(e element, value string) (string, string) {
	if value == "" {
		value = collapseSpaces(e.text)
	}
	return "", value
}

// abbrTitle is the title VoiceOver says first for e when e is a titled
// <abbr> (Chromium's Abbr; voHeardWords): its name, which Chromium takes
// from the title, or, for a focusable one Chromium names from its contents,
// its description when that is the title. "" for anything else.
func abbrTitle(e element) string {
	if e.chromeRole != "Abbr" {
		return ""
	}
	if e.nameFromContents {
		if e.state.DescriptionFrom == "title" && strings.TrimSpace(e.description) != "" {
			return e.description
		}
		return "" // named from its contents: no title
	}
	return strings.TrimSpace(e.name)
}

// abbrText is what VoiceOver says after the role word of e when e is a
// titled <abbr> (abbrTitle): its text ("World Health Organization",
// "group", "WHO"; voHeardWords). "" for anything else, or when the text is
// the title.
func abbrText(e element) string {
	title := abbrTitle(e)
	if title == "" {
		return ""
	}
	if t := collapseSpaces(e.text); t != title {
		return t
	}
	return ""
}

// collapseSpaces is s with its runs of white space one space, trimmed.
func collapseSpaces(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

// valueFirst reports whether VoiceOver says e's value before its name: a
// native <select>'s, a file input's and a meter's (TetraLogical: "[value] +
// [name] + 'menu pop-up collapsed, button'", "No file selected/file name +
// label + 'file upload button'", "current value + fallback
// content/accessible name + 'level indicator'"). The fallback content is not
// modelled as a name (Chromium gives a meter none), so only the value says.
func valueFirst(e element) bool {
	return isSelect(e) || isFileInput(e) || isMeter(e)
}

// isTextField reports whether e is a text field VoiceOver says "edit text"
// (or its input type's word, or "text entry area" when multi-line) for: a
// textbox, a searchbox or an editable combo box.
func isTextField(e element) bool {
	switch e.role {
	case "textbox", "searchbox":
		return true
	case "combobox":
		return e.state.Editable
	}
	return false
}

// isBlankTextField reports whether VoiceOver says voBlankWord after e's role
// word: a text field (isTextField) with no value whose name is empty or comes
// from its placeholder (placeholderNamed), whatever the placeholder. Only a
// single-line text input is tested (medium confidence); the other field types
// are an untested extension (low confidence), see voBlankWord. A password
// field (AXState.Protected) doesn't: VoiceOver never reveals its text, and
// TetraLogical says nothing of "blank" for it.
func isBlankTextField(e element) bool {
	return isTextField(e) && !e.state.Protected && e.value == "" &&
		(e.name == "" || placeholderNamed(e.nameFrom))
}

// placeholderNamed reports whether a name from nameFrom comes from the
// placeholder ("placeholder" or "aria-placeholder": Chromium's NameFrom
// kPlaceholder). On macOS Chromium never exposes such a name as the title
// (AXPlatformNodeCocoa's accessibilityTitle returns "" for it), only as
// AXPlaceholderValue, so VoiceOver gets a field with no title, which it says
// "blank" for as it does an unnamed one (real VoiceOver with Chrome 158 and
// Safari 26.6.2, macOS 26.7.3: "Search dashboards edit text blank").
func placeholderNamed(nameFrom string) bool {
	return nameFrom == "placeholder" || nameFrom == "aria-placeholder"
}

// isMeter reports whether e is a meter (a <meter> or role=meter).
func isMeter(e element) bool {
	return e.role == "meter"
}

// isSelect reports whether e is a native <select> (AXState.SelectElement, not
// editable): CDP gives it as a plain combobox, as it does an ARIA combo box,
// but Chromium (ax_platform_node_cocoa.mm, +nativeRoleFromAXRole:) gives
// only kComboBoxSelect to VoiceOver as NSAccessibilityPopUpButtonRole, with
// the role description IDS_AX_ROLE_POP_UP_BUTTON. An editable ARIA combo box
// (kTextFieldWithComboBox) and a select-only one (kComboBoxMenuButton, a
// <div role=combobox>) are NSAccessibilityComboBoxRole: see isComboBox.
func isSelect(e element) bool {
	return e.role == "combobox" && e.state.SelectElement && !e.state.Editable
}

// isComboBox reports whether e is a combo box VoiceOver gets as one
// (NSAccessibilityComboBoxRole, AppKit's "combo box"): any combobox but a
// native <select> (isSelect).
func isComboBox(e element) bool {
	return e.role == "combobox" && !isSelect(e)
}

// comboBoxPopupWord is the popup state VoiceOver says for a combo box that
// isn't a native <select>: Chromium's AXPopupValue, its aria-haspopup
// (AXState.HasPopup) worded as voPopupWords, else "listbox", Blink's
// implicit popup for a combo box: "City, list box pop-up, collapsed, combo
// box".
func comboBoxPopupWord(e element) string {
	p := "listbox"
	if h := deref(e.state.HasPopup); h != "" && h != "false" {
		p = h
	}
	if w, ok := voPopupWords[p]; ok {
		return w
	}
	return voPopupWords["listbox"]
}

// isFileInput reports whether e is an <input type="file">.
func isFileInput(e element) bool {
	return e.role == "button" && e.state.InputType == "file"
}

// popupWord is the popup state VoiceOver says for e, before its role word:
// a native <select>'s voSelectPopupWord; another combo box's
// (comboBoxPopupWord, "list box pop-up" by default); a button's with
// aria-haspopup (not a toggle button, a <summary> or a file input, which
// have their own role words) from voPopupWords; "" for none.
func popupWord(e element) string {
	switch {
	case isSelect(e):
		return voSelectPopupWord
	case isComboBox(e):
		return comboBoxPopupWord(e)
	case e.role == "button" && e.state.HasPopup != nil && !voToggleButton(e) &&
		!isDisclosureTriangle(e) && !isFileInput(e):
		return voPopupWords[*e.state.HasPopup]
	}
	return ""
}

// changedItems is what VoiceOver says when e is still focused but has
// changed since before: its new value, then the state words it didn't have
// among those Chromium notifies it of (voNotifiedStates).
// The value of an editable field (one VoiceOverEditable accepts) isn't spoken:
// Chromium tells VoiceOver only the text inserted or deleted
// (AXTextChangeValues), which VoiceOver echoes as its typing settings say
// (the session's VoiceOver echo, of a key or of a change no key made),
// never the whole value.
func changedItems(e, before element, w wording, editable bool) []string {
	if e.ignored {
		return nil
	}
	var out []string
	if v := voiceOverValue(e); v != voiceOverValue(before) && !editable {
		out = appendNonEmpty(out, v)
	}
	was := stateWords(voNotifiedStates(before), w)
	for _, s := range stateWords(voNotifiedStates(e), w) {
		if !slices.Contains(was, s) {
			out = append(out, s)
		}
	}
	return out
}

// voToggleChanged reports whether e, still focused, is a checkbox, a switch,
// a radio button, a menu item checkbox or radio, or a toggle button (a
// button with aria-pressed) whose checked or pressed state changed since
// before. Chromium posts that change (CHECKED_STATE_CHANGED, from
// kCheckedState, which holds aria-checked and aria-pressed,
// ax_event_generator.cc) to VoiceOver as
// NSAccessibilityValueChangedNotification for every role but a list box
// option (BrowserAccessibilityManagerMac::FireGeneratedEvent,
// browser_accessibility_manager_mac.mm), and VoiceOver says the control
// again (voToggleWords). Measured with real VoiceOver (macOS 27.2.1) and
// Chrome for a checkbox, a switch and a toggle button. A checkbox or menu item checkbox
// going to or from "mixed" (Blink reads it as false on a switch, radio and
// menu item radio), a radio button and a menu item checkbox or radio
// get the same notification from Chromium, so they are taken to be said the
// same way: inferred from Chromium's code, not recorded (medium-low
// confidence). Left out: a toggle button going to or from "mixed", and an
// option (whose change Chromium posts as a selected-children change on its
// container, or not at all), a row, a tree item and a combo box.
func voToggleChanged(e, before element) bool {
	switch {
	case e.ignored || before.ignored:
		return false
	case e.role == "checkbox" || e.role == "switch" || e.role == "radio" || e.role == "menuitemcheckbox" || e.role == "menuitemradio":
		return e.state.Checked != nil && before.state.Checked != nil && *e.state.Checked != *before.state.Checked
	case e.role == "button" && e.state.Pressed != nil && before.state.Pressed != nil:
		p, was := *e.state.Pressed, *before.state.Pressed
		return p != was && p != "mixed" && was != "mixed"
	}
	return false
}

// voOutlineOf is where fe is when it is a tree item in a tree (role
// "tree": Chromium's AXOutline on macOS, whose items VoiceOver reads as an
// outline's rows): tree is the tree's index in fe.Context, nested whether
// a tree item is between them (fe is in another item's group, at any
// depth). ok is false when fe isn't a tree item, or the nearest tree or
// treegrid around it is a treegrid, whose rows' focus speech wasn't
// measured.
func voOutlineOf(fe *FocusedElement) (tree int, nested, ok bool) {
	if deref(fe.Role) != "treeitem" {
		return 0, false, false
	}
	for i := len(fe.Context) - 1; i >= 0; i-- {
		switch fe.Context[i].Role {
		case "tree":
			return i, nested, true
		case "treegrid":
			return 0, false, false
		case "treeitem":
			nested = true
		}
	}
	return 0, false, false
}

// voOutlineRow is item, the focused tree item fe in a tree (voOutlineOf),
// as real VoiceOver with Chrome reads it as focus lands on it (measured on
// macOS 27.2.1, Folders > Sales (Q1, Q2), Marketing (Ads, Events),
// Finance): a nested item says no position ("Q1 outline row"); a top-level
// item's position is its place among its siblings of the tree's count of
// visible rows (FocusedElement.VoiceOverTreeRows), "Marketing collapsed
// outline row (2 of 5)" with Sales open. An item with aria-posinset or
// aria-setsize keeps Chromium's numbers (AXARIAPosInSet / AXARIASetSize),
// which weren't measured in a tree.
func voOutlineRow(item element, fe *FocusedElement, nested bool) element {
	switch {
	case nested:
		item.posInSet, item.setSize = 0, 0
	case fe.VoiceOverTreeRows > 0 && fe.Aria["aria-posinset"] == "" && fe.Aria["aria-setsize"] == "":
		item.setSize = fe.VoiceOverTreeRows
	}
	return item
}

// voToAncestorRow reports whether focus moved from prev, a tree item in a
// tree (voOutlineOf), to cur, one of its ancestor tree items (ArrowLeft
// from Q1 to Sales): real VoiceOver with Chrome says nothing then, though
// it reads the same item focused from elsewhere (Marketing to Sales).
func voToAncestorRow(cur, prev *FocusedElement) bool {
	if prev == nil || cur.NodeID == 0 {
		return false
	}
	if _, _, ok := voOutlineOf(prev); !ok {
		return false
	}
	for _, c := range prev.Context {
		if c.Role == "treeitem" && c.NodeID == cur.NodeID {
			return true
		}
	}
	return false
}

// voToggleWords is what VoiceOver says of e when its checked or pressed
// state changes with focus on it (voToggleChanged): the new state word, then
// its name and role, "selected", "Bold", "toggle button"; "on", "Dark mode",
// "switch"; "ticked", "Remember me", "tick box" in British English. A toggle
// button released has no state word: "Bold", "toggle button". Inferred, not
// recorded (medium-low confidence): "mixed", "Select all", "checkbox";
// "selected" / "unselected", "Express", "radio button"; "checked", "Show
// grid", "menu item"; a menu item radio unchecked has no state word. Its
// position ("2 of 3") isn't said again. Whether a
// description is said again isn't measured; it isn't. A control set to
// Custom (w.controls) says its name and type in its order, the type only if
// the order has it (not measured).
func voToggleWords(e element, w wording) []string {
	toggle := element{role: e.role, chromeRole: e.chromeRole}
	toggle.state.Checked, toggle.state.Pressed = e.state.Checked, e.state.Pressed
	out := stateWords(toggle, w)
	parts := []VoiceOverSpeechPart{VoiceOverPartName, VoiceOverPartType}
	if order := customOrder(w.controls, e); order != nil {
		parts = order
	}
	for _, p := range parts {
		switch p {
		case VoiceOverPartName:
			out = appendNonEmpty(out, e.name)
		case VoiceOverPartType:
			out = appendNonEmpty(out, roleWord(e, w))
		}
	}
	return out
}

// voAncestorExpansion is what VoiceOver says of a move to an ancestor row
// (voToAncestorRow): nothing for a plain move, as measured; but when the
// same key press changed the ancestor's aria-expanded (prev's context item
// for it had the other state), Chromium still posts its row notification, so
// "row N collapsed" (voRowExpansion).
func voAncestorExpansion(cur, prev *FocusedElement) []string {
	out := []string{}
	if cur.AXState.Expanded == nil {
		return out
	}
	for _, c := range prev.Context {
		if c.Role == "treeitem" && c.NodeID == cur.NodeID && c.State.Expanded != nil && *c.State.Expanded != *cur.AXState.Expanded {
			word := "collapsed"
			if *cur.AXState.Expanded {
				word = "expanded"
			}
			now, before := elementOf(cur), elementOf(cur)
			before.state.Expanded = c.State.Expanded
			return voRowExpansion([]string{word}, now, before, cur.VoiceOverRow)
		}
	}
	return out
}

// voRowExpansion is words, what VoiceOver says of e changed in place since
// before (changedItems), with e's new expanded or collapsed state said as
// a row's: "row 4 expanded", row being e's row number
// (FocusedElement.VoiceOverRow; 0 leaves words as they are). For a tree
// item, or a row of a treegrid, grid or table, whose aria-expanded changes, Chromium posts
// NSAccessibilityRowExpandedNotification / RowCollapsedNotification, not
// kAXExpandedChangedNotification (BrowserAccessibilityManagerMac::
// FireGeneratedEvent, its EXPANDED and COLLAPSED cases), which VoiceOver
// words with the row's AXIndex plus 1.
func voRowExpansion(words []string, e, before element, row int) []string {
	if row <= 0 || e.state.Expanded == nil || (before.state.Expanded != nil && *before.state.Expanded == *e.state.Expanded) {
		return words
	}
	word := "collapsed"
	if *e.state.Expanded {
		word = "expanded"
	}
	out := slices.Clone(words)
	if i := slices.Index(out, word); i >= 0 {
		out[i] = "row " + strconv.Itoa(row) + " " + word
	}
	return out
}

// voExpandedReread reports whether e, still focused, was expanded or
// collapsed since before, so VoiceOver reads it again as on focus, without
// the context it is in: "Filter details", "expanded", "button". Chromium
// posts EXPANDED and COLLAPSED (ax_event_generator.cc) as
// kAXExpandedChangedNotification for anything but a row or a tree item
// (BrowserAccessibilityManagerMac::FireGeneratedEvent), and real VoiceOver
// (macOS 27.2.1) with Chrome says the control again. A row and a tree item
// (NSAccessibilityRowExpanded/CollapsedNotification) say "row N expanded" /
// "row N collapsed" (voRowExpansion), the bare word only when their row
// number is unknown; a combo box keeps "expanded" / "collapsed" alone: not
// measured. Chromium fires
// EXPANDED for aria-expanded="true" given to an element without it too (it
// gains kExpanded), but nothing for aria-expanded="false" given to one
// (kCollapsed isn't watched), which keeps its "collapsed".
func voExpandedReread(e, before element) bool {
	if e.ignored || before.ignored || e.state.Expanded == nil {
		return false
	}
	if was := before.state.Expanded; was == nil && !*e.state.Expanded || was != nil && *was == *e.state.Expanded {
		return false
	}
	switch e.role {
	case "row", "treeitem", "combobox":
		return false
	}
	return true
}

// voNotifiedStates is e without the states whose change Chromium on macOS
// never posts VoiceOver a notification for, so VoiceOver says nothing of
// them when the focused element (or its active descendant) changes
// (BrowserAccessibilityManagerMac::FireGeneratedEvent,
// ui/accessibility/platform/browser_accessibility_manager_mac.mm):
// ARIA_CURRENT_CHANGED returns with no notification ("Ask Apple for a
// notification. There currently is none"), and SELECTED_CHANGED,
// ENABLED_CHANGED, REQUIRED_STATE_CHANGED and HASPOPUP_CHANGED are among its
// "Currently unused events on this platform"; nor is a link's visited state
// notified. So the words for aria-selected ("selected"), visited,
// aria-current ("current page"), the popup ("menu pop-up"), required and
// disabled ("dimmed") are left out. Checked, pressed (CHECKED_STATE_CHANGED,
// a value change), expanded (kAXExpandedChangedNotification; a tree item's
// or a row's is a row notification instead, voRowExpansion) and invalid
// (kAXInvalidStatusChangedNotification) stay, invalid only on a control
// (voIsControl, applied by stateWords): Chromium posts the notification for
// any role, but lists AXInvalid only for a control, so a link's or a radio
// group's invalid change says nothing. A selection toggling in a
// multi-selectable container re-reads the item instead (voSelectionReread).
func voNotifiedStates(e element) element {
	e.state.Selected = nil
	e.state.Visited = false
	e.state.Current = nil
	e.state.HasPopup = nil
	e.state.Required = false
	e.state.Disabled = false
	return e
}

// voSelectionContainers are the roles Chromium takes as a container with
// selectable children (ui::IsContainerWithSelectableChildren), the
// selection container PlatformGetSelectionContainer finds for an item.
var voSelectionContainers = map[string]bool{
	"combobox": true, "grid": true, "listbox": true, "menu": true, "menubar": true,
	"radiogroup": true, "tablist": true, "toolbar": true, "tree": true, "treegrid": true,
}

// voTableLike are the selection containers Chromium treats as tables
// (ui::IsTableLike): their selection changing posts
// NSAccessibilitySelectedRowsChangedNotification, with no re-read. Only roles
// of voSelectionContainers matter ("table" isn't a selection container).
var voTableLike = map[string]bool{"grid": true, "treegrid": true}

// voSelectionReread is the item VoiceOver says again in full as focus stays
// on it while its selected state toggles in a multi-selectable container:
// Chromium's SELECTED_CHILDREN_CHANGED on the focus's selection container
// (its innermost ancestor in voSelectionContainers), when that is
// multi-selectable, isn't table-like (voTableLike) and neither the focus nor
// the active descendant moved, calls ReplaceNativeObject() on the focus
// ("VoiceOver does not read anything if selection changes on the currently
// focused object, and the focus did not move"; "Force announcement of
// current focus / activedescendant"), so VoiceOver announces it as a new
// focus, without the context it already entered ("Pears, selected, 2 of
// 3"). The focus is the active descendant when there is one. Only the
// focus's own selected toggle is modelled: Chromium also re-reads when a
// sibling's selection changes (range selection, Ctrl+A) while the focus stays
// selected, which the page doesn't report. A disabled focus is never re-read.
// Medium confidence on the wording. ok is false otherwise: a single-select
// container's selection change is a "currently unused" SELECTED_CHANGED, or
// a SelectedChildrenChanged on the container VoiceOver says nothing of for
// the focus.
func voSelectionReread(cur, prev *FocusedElement) (item element, ok bool) {
	type anc struct {
		role  string
		state AXState
	}
	var chain []anc
	for _, c := range cur.Context {
		chain = append(chain, anc{c.Role, c.State})
	}
	var was element
	switch ad, pad := cur.ActiveDescendant, prev.ActiveDescendant; {
	case ad == nil && pad == nil:
		item, was = elementOf(cur), elementOf(prev)
	case ad != nil && pad != nil && ad.NodeID != 0 && ad.NodeID == pad.NodeID:
		item, was = descendantIn(cur, ad), descendantIn(prev, pad)
		chain = append(chain, anc{deref(cur.Role), cur.AXState})
		for _, c := range ad.Context {
			chain = append(chain, anc{c.Role, c.State})
		}
	default:
		return element{}, false
	}
	selected := func(e element) bool { return e.state.Selected != nil && *e.state.Selected }
	// A disabled item has no selection container (AXNode::
	// GetSelectionContainer), so nothing is re-read.
	if item.ignored || item.state.Disabled || selected(item) == selected(was) {
		return element{}, false
	}
	for i := len(chain) - 1; i >= 0; i-- {
		if c := chain[i]; voSelectionContainers[c.role] {
			return item, c.state.Multiselectable && !voTableLike[c.role]
		}
	}
	return element{}, false
}

// VoiceOver can say only the attributes Chrome lists for an element
// (AXPlatformNodeCocoa's internalAccessibilityAttributeNames,
// https://source.chromium.org/chromium/chromium/src/+/main:ui/accessibility/platform/ax_platform_node_cocoa.mm):
// AXInvalid ("invalid data") is listed only for ui::IsControl roles (voIsControl),
// AXRequired ("required") only for ui::SupportsRequired roles
// (voSupportsRequired), both role lists in
// https://source.chromium.org/chromium/chromium/src/+/main:ui/accessibility/ax_role_properties.cc.
// The new NSAccessibility API is no second path: supportsNewAccessibilityAPIMethod:
// maps no method to either attribute, and isAccessibilitySelectorAllowed: names
// neither. Confidence: medium-low, read from Chromium's source, not recorded.
// The legacy accessibilityAttributeValue: still answers AXInvalid or AXRequired
// on any role when asked by name, so this holds only if VoiceOver asks for the
// attributes Chrome lists, which is taken to be so. stateWords applies both
// gates, so focus speech, the VoiceOver cursor, Custom order's Status, state
// changes (changedItems), table cells and braille (built from the spoken
// items) follow; NVDA's IA2 states take another path and don't.

// voIsControl reports whether e is one of Chromium's ui::IsControl roles,
// whose AXInvalid VoiceOver can read: a button (kButton, kToggleButton,
// kPopUpButton, a color well, a <summary>), checkbox, combo box (a <select>,
// a select-only or an editable one), date or time input, list box, menu item
// (plain, checkbox or radio), radio button, scroll bar, search box, slider,
// spin button, switch, tab, text field, tree, tree grid or tree item. Not a
// link, a group, a radio group, a grid cell, a header or an option (an
// option of a <select>, kMenuListOption, is a control, but CDP gives it as
// any other option and on macOS it sits in Chrome's native menu).
func voIsControl(e element) bool {
	if e.chromeRole == "ComboBoxGrouping" || e.state.ComboGrouping {
		// An ARIA 1.1 wrapper combobox (kComboBoxGrouping) is not in IsControl.
		return false
	}
	switch e.chromeRole {
	case "ColorWell", "Date", "DateTime", "DisclosureTriangle", "DisclosureTriangleGrouped", "InputTime", "ListGrid", "PdfActionableHighlight":
		return true
	}
	switch e.role {
	case "button", "checkbox", "combobox", "listbox", "menuitem", "menuitemcheckbox", "menuitemradio",
		"radio", "scrollbar", "searchbox", "slider", "spinbutton", "switch", "tab", "textbox",
		"tree", "treegrid", "treeitem":
		return true
	}
	return false
}

// voSupportsRequired reports whether e is one of Chromium's
// ui::SupportsRequired roles, whose AXRequired VoiceOver can read: a plain
// button (kButton, a file input) or a toggle button, a checkbox, an editable
// combo box (kTextFieldWithComboBox), a date or time input, a list box, a
// radio button, a radio group, a search box, a slider, a spin button, a
// switch, a text field, a tree, a tree grid, a grid cell and a column or row
// header. Not a <select> (kComboBoxSelect) or a select-only combo box
// (kComboBoxMenuButton), a button with aria-haspopup (kPopUpButton, as
// popupWord tells it), a color well, a <summary>, a link or a group.
func voSupportsRequired(e element) bool {
	if e.chromeRole == "ComboBoxGrouping" || e.state.ComboGrouping {
		// kComboBoxGrouping is in SupportsRequired, editable or not.
		return true
	}
	switch e.chromeRole {
	case "Date", "DateTime", "InputTime":
		return true
	case "ColorWell", "DisclosureTriangle", "DisclosureTriangleGrouped":
		return false
	}
	switch e.role {
	case "button":
		return e.state.HasPopup == nil || voToggleButton(e) || isFileInput(e)
	case "combobox":
		// kTextFieldWithComboBox is an atomic text field (<input>,
		// <textarea>) only; a focusable contenteditable one is
		// kComboBoxMenuButton, which is not in SupportsRequired.
		return e.state.Editable && e.state.AtomicTextField
	case "checkbox", "columnheader", "gridcell", "listbox", "radio", "radiogroup", "rowheader",
		"searchbox", "slider", "spinbutton", "switch", "textbox", "tree", "treegrid":
		return true
	}
	return false
}

// stateWords are e's states as spoken, in a fixed order; a popup's
// (popupWord) comes before "collapsed" / "expanded". A toggle button's
// "collapsed" / "expanded" is left out before it gets here on focus and on
// the VoiceOver cursor (voUnsaidExpanded), not by stateWords. "required" and
// "invalid data" are said only for the roles Chrome lists AXRequired
// (voSupportsRequired) and AXInvalid (voIsControl) for.
func stateWords(e element, w wording) []string {
	var out []string
	st := e.state
	if st.Checked != nil {
		switch c := *st.Checked; {
		case e.role == "radio" || e.role == "menuitemradio":
			switch {
			case e.role == "radio" && voControlLow(w, VoiceOverControlRadioButton):
				// At Low VoiceOver doesn't say a radio button's selection
				// state (voControlLow).
			case c == "true":
				out = append(out, "selected")
			case c == "false" && e.role == "radio":
				// TetraLogical: "selected/unselected, radio button".
				out = append(out, "unselected")
			}
		case e.role == "switch":
			out = append(out, map[string]string{"true": "on", "false": "off", "mixed": "mixed"}[c])
		default:
			out = append(out, map[string]string{"true": w.checked, "false": w.unchecked, "mixed": "mixed"}[c])
		}
	}
	if st.Pressed != nil {
		switch *st.Pressed {
		case "true":
			out = append(out, "selected")
		case "mixed":
			out = append(out, "mixed")
		}
	}
	if st.Selected != nil && *st.Selected && !slices.Contains(out, "selected") {
		out = append(out, "selected")
	}
	if st.Visited {
		out = append(out, "visited")
	}
	if c := currentWord(st.Current); c != "" {
		out = append(out, c)
	}
	if p := popupWord(e); p != "" {
		out = append(out, p)
	}
	if st.Expanded != nil {
		if *st.Expanded {
			out = append(out, "expanded")
		} else {
			out = append(out, "collapsed")
		}
	}
	if st.Required && voSupportsRequired(e) {
		out = append(out, "required")
	}
	if st.Invalid != nil && voIsControl(e) {
		out = append(out, "invalid data")
	}
	if st.Disabled {
		out = append(out, "dimmed")
	}
	return out
}

// currentWord is VoiceOver's word for an aria-current value (Chromium's
// AXARIACurrent): "current page", "current step", …, "current" for true,
// and "" for none or false.
func currentWord(c *string) string {
	switch v := deref(c); v {
	case "page", "step", "location", "date", "time":
		return "current " + v
	case "true":
		return "current"
	}
	return ""
}

// isDisclosureTriangle reports whether e is a <summary>: Chromium's
// DisclosureTriangle or DisclosureTriangleGrouped (AXDisclosureTriangle to
// VoiceOver), which VoiceOver with Chrome speaks as "summary"
// (voSummaryWord).
func isDisclosureTriangle(e element) bool {
	return e.chromeRole == "DisclosureTriangle" || e.chromeRole == "DisclosureTriangleGrouped"
}

// roleWord is e's role as spoken: its aria-roledescription if it has one;
// TetraLogical's word where it heard VoiceOver with Chrome say otherwise
// (voHeardWords: "status" and "group" only with a name, none for a
// blockquote); Chromium's word for its internal role (voChromeRoleWords, dateTimeWord:
// "date picker", "week picker", "color well", "definition list", …);
// "summary" for a <summary> (voSummaryWord); "heading level N"; "secure
// edit text" for a password field; "email", "telephone" or "url" for a
// text field of that input type; "text entry area" for any other
// multi-line textbox (voTextAreaWord); "toggle button" for a
// button with aria-pressed (Chromium's toggle button role, which wins over a
// popup); "file upload button" for a file input; "button" for a native
// <select> (isSelect), whose popup, like a button's, is a state
// (popupWord); "submenu" for a menuitem in a menu with aria-haspopup
// (voSubmenuWord), which has no popup state; otherwise the wording's word
// for the role ("combo box" for any other combo box, AppKit's word for
// NSAccessibilityComboBoxRole, as Chromium gives kTextFieldWithComboBox and
// kComboBoxMenuButton no role description of its own).
func roleWord(e element, w wording) string {
	if e.voImage != VoiceOverImageNone {
		// accessibilityRoleDescription checks the annotation status first, whatever
		// the role: a link holding only an unlabeled image has it too.
		return w.unlabeledImage.role
	}
	if d := deref(e.state.RoleDescription); d != "" {
		return strings.ToLower(d) // Chromium lowercases it for VoiceOver
	}
	if e.chromeRole == "DateTime" {
		return dateTimeWord(w, e.state.InputType)
	}
	if word, ok := heardRoleWord(e.role, e.chromeRole, VoiceOverHeardName(e.chromeRole, e.name, e.nameFrom, e.state.DescriptionFrom)); ok {
		return w.heardWord(word)
	}
	if word, ok := w.chromeRoles[e.chromeRole]; ok {
		return word
	}
	switch e.role {
	case "textbox":
		if e.state.Protected {
			return voSecureFieldWord
		}
		if word, ok := w.textFields[e.state.InputType]; ok {
			return word
		}
		if e.state.Multiline {
			return voTextAreaWord
		}
	case "heading":
		if e.state.Level != nil {
			return fmt.Sprintf(w.headingLevel, *e.state.Level)
		}
	case "button":
		if isDisclosureTriangle(e) {
			return voSummaryWord
		}
		if voToggleButton(e) {
			return w.toggleButton
		}
		if isFileInput(e) {
			return voFileUploadWord
		}
	case "combobox":
		if isSelect(e) {
			return w.roles["button"]
		}
	case "separator":
		if !isSplitterControl(e) {
			return separatorOrientation(e) + " " + w.roles[e.role]
		}
	case "menuitem":
		switch h := deref(e.state.HasPopup); {
		case h == "dialog" && (e.inMenu || e.inMenuGroup):
			return w.roles["button"]
		case e.inMenu && h != "" && h != "false":
			return voSubmenuWord
		}
	}
	return w.roles[e.role]
}

// voSummaryWord is the role VoiceOver with Chrome speaks for a <summary>
// (isDisclosureTriangle). TetraLogical heard VoiceOver with Chrome 139 on
// macOS 15.5 (https://tetralogical.github.io/screen-reader-HTML-support/VO-mac.html)
// say a <summary> as its content, "expanded" or "collapsed", then "summary"
// (Safari: "disclosure triangle, group"), and a <details> as "group" ("in
// Safari 'summary', 'group' on additional browsers"). Medium confidence:
// the recordings disagree with Chromium's string table
// (ui/strings/ax_strings.grd), whose IDS_AX_ROLE_DISCLOSURE_TRIANGLE is
// "disclosure triangle" and IDS_AX_ROLE_DETAILS "details"; as for other
// Chrome results (an <hr>'s "horizontal splitter", separatorOrientation),
// TetraLogical's recordings are followed. VO+Backslash still treats a
// <summary> as Apple's disclosure triangle (AXDisclosureTriangle), and
// its hint still says "disclosure triangle" (instructionKind); NVDA's
// words are its own ("button").
const voSummaryWord = "summary"

// separatorOrientation is a separator's orientation as VoiceOver says it
// before "splitter" (AXOrientation): aria-orientation, "horizontal" by
// default (an <hr>, ARIA's default for the separator role). TetraLogical
// heard an <hr> as "horizontal splitter" with macOS 15.5 and Chrome 139
// (medium confidence).
func separatorOrientation(e element) string {
	if o := deref(e.state.Orientation); o == "vertical" {
		return o
	}
	return "horizontal"
}

// isSplitterControl reports whether separator e is a splitter control (a
// focusable separator, which ARIA gives a value), not a static <hr> or
// role="separator": it keeps the bare "splitter".
func isSplitterControl(e element) bool {
	return e.value != "" || e.state.ValueMin != nil || e.state.ValueMax != nil || e.state.ValueText != nil
}

// listSizeVoiceOver is what VoiceOver says after "list" as focus enters a
// list: its count of list items ("3 items", "1 item"), as the VoiceOver
// cursor says it of a list group; "" for another role or an unknown count.
// TetraLogical's VoiceOver on macOS results record a list as "list, X
// items" (https://tetralogical.github.io/screen-reader-HTML-support/VO-mac.html),
// though not specifically as focus enters it, and Apple doesn't print it:
// medium-low confidence. A list box says its count of options the same way
// when it is known: the session gives it only for the list box of a popup
// Chrome draws (a datalist's suggestions, a time picker's column; see
// voPopupRow), low confidence.
func listSizeVoiceOver(role string, items int) string {
	if (role != "list" && role != "listbox") || items < 1 {
		return ""
	}
	return plural(items, "item", "items")
}

// voDescendantFocus reports whether VoiceOver's focus, fe focused, is fe's
// active descendant, fe one of its containers: fe is a menu, menu bar or
// list box (voDescendantFocusRoles) whose active descendant is inside it,
// there and not ignored. On macOS Chromium posts
// NSAccessibilityFocusedUIElementChangedNotification for the active
// descendant (BrowserAccessibilityManager's
// GetFocusFromThisOrDescendantFrame and GetActiveDescendant, which keep fe
// when it is missing or ignored; FireGeneratedEvent on
// ACTIVE_DESCENDANT_CHANGED), but for a tree and an editable combo box
// (VoiceOverEditableComboBox). Real VoiceOver with Chrome, recorded on
// macOS 26.7.3 and 27.2.1, says a focused menu pointing at its first item
// as "Summarize menu item (1 of 5) menu Options 5 items": the item, then
// the menu as any menu entered (voMenuAfterItem), with its items' explicit
// set size (ContextItem.MenuItems). A list box gets the same focus change,
// so its active option is said as a focused option is, the list box a
// container entered and not said (voUnsaidOnEntry): "Apple selected 1 of
// 2", as tabbing to an option in a list box says "1-3M selected (1 of 4)"
// (recorded on macOS 26.7.3 and 27.2.1). Medium confidence: there is no
// recording of a list box with an active descendant itself. A grid
// (gridFocusVoiceOver), a tree (voOutlineOf) and a native <select>'s
// dropdown (voSelectMenu) keep their speech.
func voDescendantFocus(fe *FocusedElement) bool {
	ad := fe.ActiveDescendant
	if ad == nil || ad.Missing || ad.Ignored || ad.Outside || ad.VoiceOverSelectMenu != nil || !voDescendantFocusRoles[deref(fe.Role)] {
		return false
	}
	_, _, inTree := voOutlineOf(fe)
	return !inTree
}

// voDescendantFocusRoles are the roles of a focused element whose active
// descendant is VoiceOver's focus (voDescendantFocus): a menu and a menu
// bar, said after the item (voMenuAfterItem), and a list box, not said
// (voUnsaidOnEntry).
var voDescendantFocusRoles = map[string]bool{"menu": true, "menubar": true, "listbox": true}

// voFocusContext is the containers, outermost first, of VoiceOver's focus
// with fe focused: fe's Context, or with its active descendant the focus
// (voDescendantFocus) fe too, with the count of items VoiceOver says for
// it, a menu or menu bar, when the item, its child, has an explicit
// aria-setsize (ContextItem.MenuItems), then the item's own ancestors
// inside fe.
func voFocusContext(fe *FocusedElement) []ContextItem {
	if !voDescendantFocus(fe) {
		return fe.Context
	}
	ad := fe.ActiveDescendant
	ctx := itemContextOf(fe)
	if ad.AriaSetSize && len(ad.Context) == 0 && voMenuAfterItem[deref(fe.Role)] {
		ctx[len(ctx)-1].MenuItems = derefInt(ad.SetSize)
	}
	if deref(fe.Role) == "listbox" {
		// The groups between a list box and its active option are not said:
		// a focused option in a group says the group's place instead of its
		// own (voListGroupWords), which an active descendant doesn't have.
		return ctx
	}
	return append(ctx, ad.Context...)
}

// voMenuAfterItem are the roles of the containers VoiceOver with Chrome
// says after the item, not before it, as focus enters them: their role
// word and their name if any, the innermost first, with no count of menu
// items unless it is a focused menu whose active descendant, a child of it,
// has an explicit aria-setsize ("menu", "Options", "5 items";
// ContextItem.MenuItems, voDescendantFocus, which takes a focused list
// box's active descendant as the focus too, its list box unsaid:
// voDescendantFocusRoles); the item keeps its own "N of M"
// (not one in a group said with its place, whose menu isn't said:
// voListGroupWords). Real VoiceOver with Chrome, recorded on macOS 26.7.3
// with Chrome 158, says opening a menu button's menu as "Rename menu item
// (1 of 3) menu Actions", and a dialog's menu named like the dialog as
// "Export to CSV menu item (1 of 2) menu Revenue by region"; measured on
// macOS 27.2.1, opening the menu says "Rename menu item (1 of 3) menu
// Actions" again. Medium confidence for role="menu",
// low for "menubar", which follows the same rule with no recording of its
// own. ARIA-AT's older "VoiceOver for macOS 11.6 or later and Chrome"
// recording (https://aria-at.w3.org/report/1205/targets/187: "W3C Home
// Page menu item menu WAI-ARIA Quick Links 6 items") has the same order,
// with the menu's count and no position, which current VoiceOver doesn't
// say. Safari says the menu first ("menu 6 items W3C Home Page",
// https://aria-at.w3.org/report/163639/targets/364), so the order is
// Chrome's. A landmark (voLandmarkWords), a group, tab list or log
// (voGroupAfterItem) is said after the item too, a toolbar, heading or
// list box not at all (voUnsaidOnEntry); every other container is said
// before the item, name first (contextRoleWord). NVDA's speech
// (enteredContextNVDA) doesn't use it.
var voMenuAfterItem = map[string]bool{"menu": true, "menubar": true}

// VoiceOverLandmark reports whether a container with role and name is a
// landmark to VoiceOver: banner, complementary, contentinfo, main,
// navigation and search, and a form or region only with a name. Chromium
// gives them a landmark subrole (BuildSubroleMap in
// ui/accessibility/platform/ax_platform_node_cocoa.mm), and drops a form's
// when it has no name (AXSubrole); a region with no name is a generic
// container in Chromium's tree. A toolbar, a group or a dialog isn't one.
func VoiceOverLandmark(role, name string) bool {
	switch role {
	case "banner", "complementary", "contentinfo", "main", "navigation", "search":
		return true
	case "form", "region":
		return name != ""
	}
	return false
}

// voLandmarkRoles are the roles a landmark (VoiceOverLandmark) can have: none
// of them is said before the item as focus enters it, a landmark being said
// after it (voLandmarkWords).
var voLandmarkRoles = map[string]bool{
	"banner": true, "complementary": true, "contentinfo": true, "main": true,
	"navigation": true, "search": true, "form": true, "region": true,
}

// voUnsaidOnEntry are the roles of containers VoiceOver with Chrome doesn't
// say as focus enters them: a toolbar, recorded with real VoiceOver on
// macOS 27.2.1 with Chrome 158 (focus moving from a named region to a
// button in a role="toolbar" in main says "Region button main"); a
// heading around the focus (Tab to a role="button" in a role="heading"
// says "Rename document Audit walkthrough document button") and a list box
// around a focused option ("1-3M selected (1 of 4)" tabbing into a list
// box), recorded with real VoiceOver and Chrome on macOS 26.7.3 and
// 27.2.1. Not measured: a heading around a link or form field, a
// single-select list box. The list box of a popup Chrome draws keeps its
// "list box", "3 items" (voPopupList).
var voUnsaidOnEntry = map[string]bool{"toolbar": true, "heading": true, "listbox": true}

// voPopupList reports whether c, entered by focus moving to cur, is the
// list box of a popup Chrome draws (voPopupRow: cur has no DOM node, its
// ID negative, or the list box its count of rows), which VoiceOver is
// taken to say as it did before list boxes went unsaid (voUnsaidOnEntry):
// no recording of these popups was found.
func voPopupList(c ContextItem, cur *FocusedElement) bool {
	return c.Role == "listbox" && (cur.NodeID < 0 || c.ListItems > 0)
}

// voDialogRoles are the roles VoiceOver with Chrome says as a dialog as
// focus enters it, before the item: its name, its role and its count of
// items (dialogSizeVoiceOver). Recorded with real VoiceOver on macOS 27.2.1
// with Chrome 158 ("Delete dashboard dialogue with 2 items", "Cancel
// button", in the system's British English voice; "dialog with 4 items" in
// US English on macOS 26.7.3).
var voDialogRoles = map[string]bool{"dialog": true, "alertdialog": true}

// dialogSizeVoiceOver is what VoiceOver says after a dialog's role as focus
// enters it: its count of items (ContextItem.DialogItems), "with 2 items",
// "with 1 item"; "" for an unknown count. How VoiceOver counts them wasn't
// measured (a paragraph and a button were 2): low confidence.
func dialogSizeVoiceOver(items int) string {
	if items < 1 {
		return ""
	}
	return "with " + plural(items, "item", "items")
}

// voGroupAfterItem reports whether VoiceOver with Chrome says c after the
// item as focus enters it, its name then its role: a group (a fieldset,
// "Delivery group"), a tab list ("Report views tab group") or a log ("Chat
// messages log"), as recorded with real VoiceOver on macOS 26.7.3 with
// Chrome 158, the innermost first. Of two groups entered at once only the
// innermost is said (voInnermostGroup), and a group in a list box or menu
// has its position (voListGroupWords). Not the date, time or media element
// an NVDAFocus is inside (ChromeRole), said before the object as before.
func voGroupAfterItem(c ContextItem) bool {
	return c.ChromeRole == "" && (c.Role == "group" || c.Role == "tablist" || c.Role == "log")
}

// voSaidGroup reports whether c is a group VoiceOver says after the item as
// focus enters it (voGroupAfterItem, voListGroup): a group that isn't the
// date, time or media element an NVDAFocus is inside.
func voSaidGroup(c ContextItem) bool {
	return c.Role == "group" && c.ChromeRole == ""
}

// voInnermostGroup is the index in entered (the containers focus has just
// entered, outermost first) of the innermost group (voSaidGroup), -1 for
// none: VoiceOver with Chrome says only that one, as recorded with real
// VoiceOver on macOS 26.7.3 (Tab to a button in an <svg role="group">
// named "Total Sales, series 1 of 1. …" in a role="group" "Combo chart"
// says "… button Total Sales, series 1 of 1. … group", not "Combo chart
// group"). Groups nested more than one deep weren't measured.
func voInnermostGroup(entered []ContextItem) int {
	for i := len(entered) - 1; i >= 0; i-- {
		if voSaidGroup(entered[i]) {
			return i
		}
	}
	return -1
}

// voListGroup reports whether c, whose parent has role parent, is a group
// in a list box or a menu (an <optgroup>, a menu's group of items), said
// after the item with its place among the parent's children
// (voListGroupWords).
func voListGroup(c ContextItem, parent string) bool {
	return voSaidGroup(c) && (parent == "listbox" || parent == "menu")
}

// voListGroupWords is what VoiceOver with Chrome says of a group in a list
// box or menu (voListGroup) as focus enters it, after the item: its name,
// its role word word, then its place among the parent's items and groups
// (ContextItem.VoiceOverPosInSet: "YEAR", "group", "2 of 3"). The item in
// it says no position of its own (VoiceOver counts its parent's children,
// and the group is the row it numbers), and a menu around the group isn't
// said ("Increase in 2022 menu item EXPLAIN group (2 of 2)"). Recorded
// with real VoiceOver and Chrome on macOS 26.7.3 and 27.2.1 for a list box
// with an option then two labelled groups ("This year to date (YTD) YEAR
// group (2 of 3)") and for a menu of two groups (the menu recorded on
// macOS 26.7.3 only). An unnamed group says "group" and its place.
func voListGroupWords(c ContextItem, word string) []string {
	out := appendNonEmpty(nil, c.Name, word)
	if c.VoiceOverPosInSet > 0 && c.VoiceOverSetSize > 0 {
		out = append(out, strconv.Itoa(c.VoiceOverPosInSet)+" of "+strconv.Itoa(c.VoiceOverSetSize))
	}
	return out
}

// voLandmarkWords is what VoiceOver with Chrome says of the landmark as
// focus moves to an element inside ctx (its containers) with the VoiceOver
// cursor last on an item inside cursor (AnnounceAtWith), after the element:
// the name and role of ctx's innermost landmark (VoiceOverLandmark), only
// when it isn't where the cursor was, that is when the landmarks and
// dialogs around the two differ ("Note", "edit text", "main" from the web
// area; nothing moving within main). Leaving a region or a dialog for a
// control directly in main says "main"; a dialog entered says itself
// before the item (voDialogRoles), not a landmark. Recorded with real
// VoiceOver on macOS 27.2.1 with Chrome 158 for banner, main, navigation
// and a named region, one level deep; complementary, contentinfo, form and
// search follow the same rule unrecorded (low confidence). NVDA's speech
// doesn't use it.
func voLandmarkWords(ctx, cursor []ContextItem, w wording) []string {
	in, was := voLandmarkPath(ctx), voLandmarkPath(cursor)
	if len(in) == 0 || slices.EqualFunc(in, was, func(a, b ContextItem) bool { return a.Role == b.Role && a.Name == b.Name }) {
		return nil
	}
	l := in[len(in)-1]
	if voDialogRoles[l.Role] {
		return nil
	}
	return appendNonEmpty(nil, l.Name, contextRoleWord(l, w))
}

// voLandmarkPath is the landmarks (VoiceOverLandmark) and dialogs in ctx,
// outermost first.
func voLandmarkPath(ctx []ContextItem) []ContextItem {
	var out []ContextItem
	for _, c := range ctx {
		if VoiceOverLandmark(c.Role, c.Name) || voDialogRoles[c.Role] {
			out = append(out, c)
		}
	}
	return out
}

// menuSizeVoiceOver is what VoiceOver says after "menu" as a native
// <select>'s dropdown opens (voSelectMenuOpening): its count of items
// (SelectMenuItem.MenuItems: "4 items", "1 item"); "" for an unknown count.
func menuSizeVoiceOver(items int) string {
	if items < 1 {
		return ""
	}
	return plural(items, "item", "items")
}

// voSelectMenuWords are VoiceOver's words for a native <select>'s open
// dropdown. Chrome on macOS shows it as a native macOS menu (NSMenu), not a
// list box, and VoiceOver reads it as a menu (voSelectMenu). Medium-low
// confidence overall: one old Chrome recording and TetraLogical.
var voSelectMenuWords = struct {
	// menu, then the menu's count of items (menuSizeVoiceOver), opens it,
	// before the highlighted item: "menu 4 items tick", VoiceOver with
	// Chrome 79 on macOS 10.15.3, a <select> of 4 options whose current
	// one, highlighted, has no text
	// (https://github.com/mui/material-ui/issues/19563). The count is the
	// NSMenu's items: the options and the group labels (each a dimmed
	// item), not the <hr> separators (low confidence: not recorded).
	menu string
	// closing is said as it closes, with a choice (Enter, Tab, Alt+arrows)
	// or with Escape, before the <select> said as on focus ("Closing menu,
	// Thirty, Age, collapsed, button", the same MUI issue).
	closing string
	// checkmark follows the item that is the <select>'s current value, by
	// language: "option content + checkmark if currently selected"
	// (TetraLogical, VoiceOver with Chrome 139 on macOS 15.5,
	// https://tetralogical.github.io/screen-reader-HTML-support/VO-mac.html);
	// en-GB's "tick", as in the MUI recording. No "selected" and no
	// "N of M" for the highlight; no "menu item" either (low confidence):
	// Chromium tried exposing the options as NSAccessibilityMenuItemRole and
	// reverted it on 2024-12-17 (https://issues.chromium.org/issues/40773609).
	checkmark map[Language]string
	// dimmed follows a disabled item: "VO announces that you are on a dimmed
	// menu item" (Carbon,
	// https://v10.carbondesignsystem.com/components/select/accessibility/).
	// The dropdown never highlights one, so this is for completeness.
	dimmed string
}{
	menu:    "menu",
	closing: "Closing menu",
	// German, French, Spanish, Italian, Brazilian Portuguese, Dutch,
	// Japanese, Simplified and Traditional Chinese, Korean, Russian, Swedish
	// and Polish keep the English word: VoiceOver's own, which Apple
	// doesn't publish (low confidence).
	checkmark: map[Language]string{LanguageEnUS: "checkmark", LanguageEnGB: "tick", LanguageDe: "checkmark", LanguageFr: "checkmark", LanguageEs: "checkmark",
		LanguageIt: "checkmark", LanguagePtBR: "checkmark", LanguageNl: "checkmark", LanguageJa: "checkmark",
		LanguageZhCN: "checkmark", LanguageZhTW: "checkmark", LanguageKo: "checkmark", LanguageRu: "checkmark", LanguageSv: "checkmark", LanguagePl: "checkmark"},
	dimmed: "dimmed",
}

// voSelectMenu is what VoiceOver says when focus stays on a native <select>
// (cur and prev the same node) whose open dropdown, a native menu
// (ActiveDescendant.VoiceOverSelectMenu), opened, moved or closed: opening,
// the menu, its count and the highlighted item (voSelectMenuOpening); moving,
// the item (voSelectMenuItem); closing, "Closing menu" then the <select> as
// on focus ("Dates", "Fruit", "menu pop-up", "collapsed", "button"). ok is
// false when neither cur nor prev has an open dropdown.
func voSelectMenu(cur, prev *FocusedElement, w wording) (words []string, ok bool) {
	ad, pad := cur.ActiveDescendant, prev.ActiveDescendant
	wasOpen := pad != nil && pad.VoiceOverSelectMenu != nil
	switch {
	case ad != nil && ad.VoiceOverSelectMenu != nil && !wasOpen:
		return voSelectMenuOpening(ad, w), true
	case ad != nil && ad.VoiceOverSelectMenu != nil:
		if ad.NodeID == pad.NodeID && deref(ad.Name) == deref(pad.Name) && *ad.VoiceOverSelectMenu == *pad.VoiceOverSelectMenu {
			return []string{}, true
		}
		return voSelectMenuItem(ad, w), true
	case wasOpen:
		return append([]string{voSelectMenuWords.closing}, announceElement(elementOf(cur), w, nil)...), true
	}
	return nil, false
}

// voSelectMenuOpening is what VoiceOver says as a native <select>'s dropdown
// opens on ad, its highlighted item: "menu", "6 items", "Apples",
// "checkmark".
func voSelectMenuOpening(ad *ActiveDescendant, w wording) []string {
	out := appendNonEmpty(nil, voSelectMenuWords.menu, menuSizeVoiceOver(ad.VoiceOverSelectMenu.MenuItems))
	return append(out, voSelectMenuItem(ad, w)...)
}

// voSelectMenuItem is what VoiceOver says of ad, the highlighted item of a
// native <select>'s open dropdown: its text (nothing when it has none), then
// the checkmark when it is the current value, "dimmed" when it is disabled.
func voSelectMenuItem(ad *ActiveDescendant, w wording) []string {
	m := ad.VoiceOverSelectMenu
	out := appendNonEmpty([]string{}, strings.TrimSpace(deref(ad.Name)))
	if m.Checked {
		out = append(out, w.menuChecked)
	}
	if m.Dimmed {
		out = append(out, voSelectMenuWords.dimmed)
	}
	return out
}

// contextRoleWord is the role VoiceOver speaks for c as focus enters it: the
// wording's word for its role (a <details> is a plain group, see
// voSummaryWord's comment). A deletion, insertion, comment or suggestion
// around the focus has none: VoiceOver says its word with its text
// (VoiceOverRunWord), not as focus enters it; nor has a figure with no name
// (VoiceOverUnnamedFigure). Where TetraLogical heard otherwise
// (voHeardWords) its word: none for a blockquote or an unnamed status,
// "group" for a named <video> or an unnamed <audio>, "audio" for a named
// one.
func contextRoleWord(c ContextItem, w wording) string {
	if VoiceOverUnnamedFigure(c.Role, c.Name, c.HasFigcaption) {
		return ""
	}
	if voRunRoles[c.Role] && c.Role != "mark" {
		return ""
	}
	if word, ok := heardRoleWord(c.Role, c.ChromeRole, VoiceOverHeardName(c.ChromeRole, c.Name, c.NameFrom, c.State.DescriptionFrom)); ok {
		return w.heardWord(word)
	}
	return w.roles[c.Role]
}

// VoiceOverItem is f as VoiceOver's rotor menus and Item Chooser list it, in
// lang (the zero value meaning DefaultLanguage): its name (its text when it
// has none), then its role as VoiceOver speaks it ("Welcome heading level
// 1", "Home link", "Query edit text"); an iframe, an <embed> and an
// <object> are a "frame", a named <canvas> an "image". Either may be
// missing.
func VoiceOverItem(lang Language, f BrowseField) string {
	return VoiceOverItemWith(lang, f, VoiceOverOptions{})
}

// VoiceOverItemWith is VoiceOverItem with VoiceOver's settings o: a control
// set to Custom in "Additional options" (o.Controls) lists its name and type
// (its role word) in its order ("checkbox Agree" for type, name), leaving
// out either when the order does (both stay when it leaves out both, which
// Validate rejects: only an unvalidated preset reaches that). The list has
// no states and no content, so a Status or Content first changes nothing
// there.
func VoiceOverItemWith(lang Language, f BrowseField, o VoiceOverOptions) string {
	w := voWording(lang, o)
	name := f.Name
	if name == "" {
		name = f.Content
	}
	e := element{role: f.Role, chromeRole: f.ChromeRole, name: f.Name, state: f.AXState, inMenu: f.InMenu, inMenuGroup: f.InMenuGroup, voImage: f.VoiceOverImageAnnotation}
	role := roleWord(e, w)
	if popupWord(e) != "" && !isComboBox(e) && deref(f.AXState.RoleDescription) == "" {
		// The rotor and Item Chooser list Chromium's AXRoleDescription, "pop
		// up button", for a <select> and a popup button; the popup type as a
		// state is only in focus speech. Another combo box has no role
		// description from Chromium, so it is AppKit's "combo box".
		role = w.popUpButton
	}
	if f.Role == "iframe" && role == "" {
		role = "frame"
	}
	if f.ChromeRole == "MathMLMath" && f.Content != "" {
		// A <math>: "math", then its expression in words, as VoiceOver
		// says it (VoiceOverMath; the session puts the words in Content).
		return role + " " + f.Content
	}
	if order := customOrder(w.controls, e); order != nil {
		n, r := slices.Index(order, VoiceOverPartName), slices.Index(order, VoiceOverPartType)
		switch {
		case n < 0 && r < 0:
		case n < 0:
			name = ""
		case r < 0:
			role = ""
		case r < n:
			if name == "" || role == "" {
				return name + role
			}
			return role + " " + name
		}
	}
	switch {
	case name == "":
		return role
	case role == "":
		return name
	}
	return name + " " + role
}

// enteredContext is the part of cur not shared with prev, counted from the
// outermost: the contexts focus has just moved into. An ancestor is the same
// by its role, name and description, whatever its states, and a figure by
// whether it has a figcaption (HasFigcaption).
func enteredContext(cur, prev []ContextItem) []ContextItem {
	i := 0
	for i < len(cur) && i < len(prev) && sameContext(cur[i], prev[i]) && cur[i].HasFigcaption == prev[i].HasFigcaption {
		i++
	}
	return cur[i:]
}

// sameContext reports whether a and b have the same role, name and
// description.
func sameContext(a, b ContextItem) bool {
	return a.Role == b.Role && a.Name == b.Name && a.Description == b.Description
}

func appendNonEmpty(out []string, items ...string) []string {
	for _, s := range items {
		if s != "" {
			out = append(out, s)
		}
	}
	return out
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func derefInt(i *int) int {
	if i == nil {
		return 0
	}
	return *i
}

// NameSourcesFrom is where the name sources' name comes from: the first one
// not superseded's From ("contents", "aria-label", …); "" for none.
func NameSourcesFrom(sources []NameSource) string { return nameFrom(sources) }
