package preset

import (
	"strings"
	"sync"

	"github.com/agenticcliorchestra/aclio-go-browser/voiceoverlocale"
)

// VoiceOver in a locale (Preset.VoiceOverLocale), as on a Mac whose system
// language it is, with Chrome.
//
// Chrome hands VoiceOver its own role descriptions (accessibilityRoleDescription
// in ui/accessibility/platform/ax_platform_node_cocoa.mm): for most roles
// BrowserAccessibility::GetLocalizedStringForRoleDescription
// (ui/accessibility/platform/browser_accessibility.cc), the IDS_AX_ROLE_*
// strings of ui/strings/ax_strings.grd, and IDS_AX_ROLE_WEB_AREA for the
// page itself. Their translations are Chromium's
// ui/strings/translations/ax_strings_<locale>.xtb, keyed by each message's
// grit fingerprint id, which the tables here map each role to; the caller
// hands the files over (package voiceoverlocale). High confidence that these
// are the words Chrome hands VoiceOver; Chromium's translations are kept as
// they are, oddities included.
//
// Everything else stays English, with low confidence: Apple publishes
// neither VoiceOver's words nor AppKit's role descriptions in other
// languages. That covers:
//   - the roles accessibilityRoleDescription leaves to AppKit
//     (NSAccessibilityRoleDescription): a tree's "outline", a tree item's
//     voTreeItemWord, a tab list's "tab group", a meter's "level
//     indicator", a colour input's voColorWellWord, a time input's
//     voInputTimeWord, an image's "image"; and the roles Chromium gives no
//     role description, which AppKit's words name too: a text field's "edit
//     text", voTextAreaWord, voSecureFieldWord, "combo box", "group",
//     "list", a menu item checkbox's or radio's "menu item";
//   - TetraLogical's recordings of English VoiceOver (voHeardWords but
//     "status" and "audio", which are Chromium's: voSummaryWord,
//     voFileUploadWord, "frame", voHighlightWord), and voSubmenuWord;
//   - VoiceOver's own words: its states ("dimmed", "selected", "checked",
//     "unchecked", "required", "invalid data"), its popup words
//     (voPopupWords), counts and positions ("2 of 5", "row 2 of 3", "with 3
//     items"), voSelectMenuWords, voWords in the session, and its hints
//     (hints.go), whole English sentences whose role words stay English with
//     them ("You are currently on a heading level 2."). Those with a British
//     form follow Language.
//
// The locale's voice (Detect Languages, session/volanguage.go) is
// VoiceOver's own: English text is read in its English voice, "(voice:
// English)".

// voRoleMessages are the message ids of Chromium's role descriptions for
// roleWords' roles; a role not here keeps roleWords' English word, one AppKit
// or VoiceOver supplies.
var voRoleMessages = map[string]string{
	"alert":               "9138385573473225930", // IDS_AX_ROLE_ALERT
	"alertdialog":         "1838681052457320736", // IDS_AX_ROLE_ALERT_DIALOG
	"application":         "3924558731517983934", // IDS_AX_ROLE_APPLICATION
	"article":             "1342835525016946179", // IDS_AX_ROLE_ARTICLE
	"banner":              "1359897965706325498", // IDS_AX_ROLE_BANNER
	"button":              "5643186887447432888", // IDS_AX_ROLE_BUTTON
	"checkbox":            "2291999235780842123", // IDS_AX_ROLE_CHECK_BOX
	"columnheader":        "727747134524199931",  // IDS_AX_ROLE_COLUMN_HEADER
	"comment":             "492244087561876220",  // IDS_AX_ROLE_COMMENT
	"complementary":       "1188858454923323853", // IDS_AX_ROLE_COMPLEMENTARY
	"contentinfo":         "7214187073215825913", // IDS_AX_ROLE_CONTENT_INFO
	"definition":          "3486220673238053218", // IDS_AX_ROLE_DEFINITION
	"deletion":            "190587075670221089",  // IDS_AX_ROLE_CONTENT_DELETION
	"dialog":              "1281252709823657822", // IDS_AX_ROLE_DIALOG
	"document":            "9062295712474918030", // IDS_AX_ROLE_DOCUMENT
	"feed":                "663493177488814956",  // IDS_AX_ROLE_FEED
	"figure":              "5406322316791861025", // IDS_AX_ROLE_FIGURE
	"form":                "4597532268155981612", // IDS_AX_ROLE_FORM
	"grid":                "3078740164268491126", // IDS_AX_ROLE_TABLE
	"heading":             "8597182159515967513", // IDS_AX_ROLE_HEADING
	"insertion":           "6981594929165378967", // IDS_AX_ROLE_CONTENT_INSERTION
	"link":                "3040011195152428237", // IDS_AX_ROLE_LINK
	"listbox":             "6023896073578205740", // IDS_AX_ROLE_LIST_BOX
	"log":                 "6637586476836377253", // IDS_AX_ROLE_LOG
	"main":                "8851136666856101339", // IDS_AX_ROLE_MAIN_CONTENT
	"mark":                "5608153257855394627", // IDS_AX_ROLE_MARK
	"marquee":             "1206619573307042055", // IDS_AX_ROLE_MARQUEE
	"math":                "9108370397979208512", // IDS_AX_ROLE_MATH
	"menu":                "966787709310836684",  // IDS_AX_ROLE_MENU
	"menubar":             "4248100235867064564", // IDS_AX_ROLE_MENU_BAR
	"menuitem":            "1018939186200882850", // IDS_AX_ROLE_MENU_ITEM
	"navigation":          "9048119486235211610", // IDS_AX_ROLE_NAVIGATIONAL_LINK
	"note":                "3086746722712840547", // IDS_AX_ROLE_NOTE
	"progressbar":         "5034860022980953847", // IDS_AX_ROLE_PROGRESS_INDICATOR
	"radio":               "8461852803063341183", // IDS_AX_ROLE_RADIO
	"radiogroup":          "2896972712917208084", // IDS_AX_ROLE_RADIO_GROUP
	"region":              "1589122976691792535", // IDS_AX_ROLE_REGION
	"rowheader":           "512758898067543763",  // IDS_AX_ROLE_ROW_HEADER
	"scrollbar":           "3960700977367013758", // IDS_AX_ROLE_SCROLL_BAR
	"search":              "479989351350248267",  // IDS_AX_ROLE_SEARCH
	"searchbox":           "8053789581856978548", // IDS_AX_ROLE_SEARCH_BOX
	"separator":           "7891486169920085145", // IDS_AX_ROLE_SPLITTER
	"slider":              "1206693055195146388", // IDS_AX_ROLE_SLIDER
	"spinbutton":          "6692633176391053278", // IDS_AX_ROLE_SPIN_BUTTON
	"status":              "1930711995431081526", // IDS_AX_ROLE_STATUS
	"suggestion":          "7034405885550056553", // IDS_AX_ROLE_SUGGESTION
	"switch":              "3706100364254443312", // IDS_AX_ROLE_SWITCH
	"tab":                 "7491962110804786152", // IDS_AX_ROLE_TAB
	"table":               "3078740164268491126", // IDS_AX_ROLE_TABLE
	"tabpanel":            "4757246831282535685", // IDS_AX_ROLE_TAB_PANEL
	"term":                "3808586225841795776", // IDS_AX_ROLE_DESCRIPTION_TERM
	"timer":               "3175736971608411871", // IDS_AX_ROLE_TIMER
	"toolbar":             "8433900881053900389", // IDS_AX_ROLE_TOOLBAR
	"tooltip":             "6755330956360078551", // IDS_AX_ROLE_TOOLTIP
	"treegrid":            "1821985195704844674", // IDS_AX_ROLE_TREE_GRID
	"sectionheader":       "7244618938296408319", // IDS_AX_ROLE_SECTIONHEADER
	"sectionfooter":       "2305998414066445040", // IDS_AX_ROLE_SECTIONFOOTER
	"graphics-document":   "7661956066982048809", // IDS_AX_ROLE_GRAPHICS_DOCUMENT
	"graphics-object":     "2657045182931379222", // IDS_AX_ROLE_GRAPHICS_OBJECT
	"graphics-symbol":     "8550857728288566671", // IDS_AX_ROLE_GRAPHICS_SYMBOL
	"doc-abstract":        "5631759159893697722",
	"doc-acknowledgments": "6453774872122745852",
	"doc-afterword":       "6166809985690652833",
	"doc-appendix":        "4668956016107839909",
	"doc-backlink":        "7529102961911894712",
	"doc-biblioentry":     "4912536737030637138",
	"doc-bibliography":    "6150588977291308318",
	"doc-biblioref":       "6820615603175220800",
	"doc-chapter":         "8808573423886751634",
	"doc-colophon":        "689129560213475294",
	"doc-conclusion":      "3920932319529768807",
	"doc-cover":           "4742539557769756338",
	"doc-credit":          "7353453495576941748",
	"doc-credits":         "1335095011850992622",
	"doc-dedication":      "8474886197722836894",
	"doc-endnote":         "1211441953136645838",
	"doc-endnotes":        "7405738980073107433",
	"doc-epigraph":        "5093189678851173835",
	"doc-epilogue":        "5143125788380636750",
	"doc-errata":          "8531739829932800271",
	"doc-example":         "1907737156431278478",
	"doc-footnote":        "9168329111483466115",
	"doc-foreword":        "4193965531860883258",
	"doc-glossary":        "6213469881011901533",
	"doc-glossref":        "4446524499724042288",
	"doc-index":           "7681220483256441252",
	"doc-introduction":    "576709008726043716",
	"doc-noteref":         "8105797009065549151",
	"doc-notice":          "8057695513531652401",
	"doc-pagebreak":       "2311842470354187719",
	"doc-pagefooter":      "1823704031293214298",
	"doc-pageheader":      "4293574643247337246",
	"doc-pagelist":        "2158401438286456825",
	"doc-part":            "8415319359811155763",
	"doc-preface":         "7139483182332611405",
	"doc-prologue":        "3944740393230681990",
	"doc-pullquote":       "1650423536718072820",
	"doc-qna":             "4384583879834880242",
	"doc-subtitle":        "862370744433916922",
	"doc-tip":             "7647456547678091388",
	"doc-toc":             "860475260694818407",
}

// voChromeRoleMessages are the message ids of voChromeRoleWords' internal
// roles Chromium supplies; a colour or time input (AppKit's) and an
// <iframe>, <embed> or <object> (TetraLogical's "frame") keep English.
var voChromeRoleMessages = map[string]string{
	"SvgRoot":         "4151657705144244502", // IDS_AX_ROLE_GRAPHIC
	"Date":            "5516424706154626233", // IDS_AX_ROLE_DATE
	"DescriptionList": "8583702881314752957", // IDS_AX_ROLE_DESCRIPTION_LIST
	"MathMLMath":      "9108370397979208512", // IDS_AX_ROLE_MATH
}

// voTextFieldMessages are the message ids of textFieldWords.
var voTextFieldMessages = map[string]string{
	"email": "901834265349196618",  // IDS_AX_ROLE_EMAIL
	"tel":   "4160057747563657758", // IDS_AX_ROLE_TELEPHONE
	"url":   "6281763101136022427", // IDS_AX_ROLE_URL
}

// voDateTimeMessages are the message ids of dateTimeWords.
var voDateTimeMessages = map[string]string{
	"datetime-local": "8208673686607688524", // IDS_AX_ROLE_DATE_TIME_LOCAL
	"week":           "3670698553867754311", // IDS_AX_ROLE_WEEK
	"month":          "6696580792574109116", // IDS_AX_ROLE_MONTH
	"":               "2335594187091864976", // IDS_AX_ROLE_DATE_TIME
}

// voHeardMessages are the message ids of the voHeardWords Chromium supplies.
var voHeardMessages = map[string]string{
	"status": "1930711995431081526", // IDS_AX_ROLE_STATUS
	"audio":  "2723001399770238859", // IDS_AX_ROLE_AUDIO
}

const (
	// IDS_AX_ROLE_HEADING_WITH_LEVEL, with the placeholder
	// voHeadingLevelPlaceholder. Low confidence: on the Mac Chromium hands
	// VoiceOver IDS_AX_ROLE_HEADING and VoiceOver adds the level from AXValue
	// in its own words, which Apple doesn't publish; Chromium's own words for
	// a heading with its level are used in their place.
	voHeadingLevelMessage     = "3557673793733683882"
	voHeadingLevelPlaceholder = "{HEADING_LEVEL}"
	voToggleButtonMessage     = "10623998915015855" // IDS_AX_ROLE_TOGGLE_BUTTON
	// IDS_AX_ROLE_POP_UP_BUTTON, a <select>'s (kComboBoxSelect); a button
	// with a popup (kPopUpButton, AppKit's "popup button") is taken to say it
	// too, low confidence.
	voPopUpButtonMessage = "2759744352195237655"
	// IDS_AX_ROLE_WEB_AREA. Low confidence: English VoiceOver says its own
	// "web content" here, not Chromium's "HTML content", and its own word in
	// other languages isn't published.
	voWebAreaMessage = "7740050170769002709"
	// ui/strings/auto_image_annotation_strings.grd's:
	// IDS_AX_IMAGE_ELIGIBLE_FOR_ANNOTATION, and
	// IDS_AX_UNLABELED_IMAGE_ROLE_DESCRIPTION's non-Windows string, the one a
	// Mac hands VoiceOver, and its Windows one, NVDA's.
	voUnlabeledImagePromptMessage = "7745230546936012372"
	voUnlabeledImageRoleMessage   = "3685101356851116974"
	nvdaUnlabeledImageRoleMessage = "7533959249147584474"
)

// localeWordingKey is what a locale's wording depends on.
type localeWordingKey struct {
	lang Language
	loc  *voiceoverlocale.Locale
}

// localeWordings are the wordings localeWording has made: one is needed for
// each announcement, and a program loads few locales.
var localeWordings sync.Map // localeWordingKey -> wording

// localeWording is lang's wording with Chromium's words in loc over it;
// lang's own for a nil loc. The words loc lacks, and those Chromium doesn't
// supply, stay lang's.
func localeWording(lang Language, loc *voiceoverlocale.Locale) wording {
	if _, ok := wordings[lang]; !ok {
		lang = DefaultLanguage
	}
	w := wordings[lang]
	if loc == nil {
		return w
	}
	key := localeWordingKey{lang, loc}
	if made, ok := localeWordings.Load(key); ok {
		return made.(wording)
	}
	w.roles = withRoles(w.roles, localeWords(loc, voRoleMessages))
	w.chromeRoles = withRoles(w.chromeRoles, localeWords(loc, voChromeRoleMessages))
	w.textFields = withRoles(w.textFields, localeWords(loc, voTextFieldMessages))
	w.dateTimes = withRoles(w.dateTimes, localeWords(loc, voDateTimeMessages))
	w.heard = localeWords(loc, voHeardMessages)
	w.toggleButton = localeWord(loc, voToggleButtonMessage, w.toggleButton)
	w.popUpButton = localeWord(loc, voPopUpButtonMessage, w.popUpButton)
	w.unlabeledImage.prompt = localeWord(loc, voUnlabeledImagePromptMessage, w.unlabeledImage.prompt)
	w.unlabeledImage.role = localeWord(loc, voUnlabeledImageRoleMessage, w.unlabeledImage.role)
	// VoiceOver's own English words for these are known, unlike other
	// languages', and win over Chromium's in an English locale ("en-GB").
	if code := strings.ToLower(voiceoverlocale.Code(loc)); code != "en" && !strings.HasPrefix(code, "en-") {
		w.webArea = localeWord(loc, voWebAreaMessage, w.webArea)
		if h, ok := voiceoverlocale.Message(loc, voHeadingLevelMessage); ok && strings.Contains(h, voHeadingLevelPlaceholder) {
			// Chromium's no-break space before the level is spoken as a space.
			h = strings.ReplaceAll(h, "\u00a0", " ")
			w.headingLevel = strings.Replace(strings.ReplaceAll(h, "%", "%%"), voHeadingLevelPlaceholder, "%d", 1)
		}
	}
	localeWordings.Store(key, w)
	return w
}

// localeWords are loc's words for messages, ids by key; one loc lacks is
// left out.
func localeWords(loc *voiceoverlocale.Locale, messages map[string]string) map[string]string {
	out := make(map[string]string, len(messages))
	for k, id := range messages {
		if word, ok := voiceoverlocale.Message(loc, id); ok {
			out[k] = word
		}
	}
	return out
}

// localeWord is loc's word for message id, english when it has none.
func localeWord(loc *voiceoverlocale.Locale, id, english string) string {
	if word, ok := voiceoverlocale.Message(loc, id); ok {
		return word
	}
	return english
}
