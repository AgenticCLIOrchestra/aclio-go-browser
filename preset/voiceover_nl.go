package preset

// VoiceOver in Dutch (LanguageNl), as on a Mac whose system language is
// Dutch, with Chrome. Built as Spanish is (voiceover_es.go, and German's
// voiceover_de.go, whose comment says where each word comes from).
//
// Chrome hands VoiceOver its own role descriptions (accessibilityRoleDescription
// in ui/accessibility/platform/ax_platform_node_cocoa.mm): the IDS_AX_ROLE_*
// strings of ui/strings/ax_strings.grd, and IDS_AX_ROLE_WEB_AREA for the page
// itself. Their Dutch is Chromium's
// ui/strings/translations/ax_strings_nl.xtb (BSD-licensed), keyed by the same
// grit fingerprint ids as Spanish's, given with each word below. High
// confidence that these are the words Chrome hands VoiceOver; Chromium's
// translations are kept as they are, oddities included ("kop" for a heading
// but "koptekst" for a heading with its level, "hoofd" for main content,
// "markeren" for a mark, "afbeelding" for an SVG graphic, "bronvermelding"
// for both a credit and the credits, "voorwoord" for both a foreword and a
// preface, the capital in "Gegevens over de content", "app" for an
// application, the English "banner", "feed", "marquee", "scrollbar",
// "tooltip", "timer", "back link", "pullquote", "Q&A" and "tip").
//
// Everything else stays English, with low confidence, for the reasons and
// in the places German's comment gives: the roles AppKit names ("edit text",
// "outline", "tab group", "level indicator", "image", …), TetraLogical's
// recordings of English VoiceOver (voHeardWords but "status" and "audio"),
// and VoiceOver's own words: its states ("dimmed", …), popup words, counts
// and positions, voSelectMenuWords, voWords in the session and its hints.
//
// The language's voice (Detect Languages, session/volanguage.go) follows
// it: English text is read in VoiceOver's English voice, "(voice: English)",
// Dutch text in its own.

// voDutchRoleWords are Chromium's Dutch role descriptions for roleWords'
// roles (ax_strings_nl.xtb, by message id); a role not here keeps
// roleWords' English word, one AppKit or VoiceOver supplies.
var voDutchRoleWords = map[string]string{
	"alert":         "melding",                    // IDS_AX_ROLE_ALERT 9138385573473225930
	"alertdialog":   "dialoogvenster met melding", // IDS_AX_ROLE_ALERT_DIALOG 1838681052457320736
	"application":   "app",                        // IDS_AX_ROLE_APPLICATION 3924558731517983934
	"article":       "artikel",                    // IDS_AX_ROLE_ARTICLE 1342835525016946179
	"banner":        "banner",                     // IDS_AX_ROLE_BANNER 1359897965706325498
	"button":        "knop",                       // IDS_AX_ROLE_BUTTON 5643186887447432888
	"checkbox":      "selectievakje",              // IDS_AX_ROLE_CHECK_BOX 2291999235780842123
	"columnheader":  "kolomkop",                   // IDS_AX_ROLE_COLUMN_HEADER 727747134524199931
	"comment":       "reactie",                    // IDS_AX_ROLE_COMMENT 492244087561876220
	"complementary": "aanvullend",                 // IDS_AX_ROLE_COMPLEMENTARY 1188858454923323853
	"contentinfo":   "Gegevens over de content",   // IDS_AX_ROLE_CONTENT_INFO 7214187073215825913
	"definition":    "definitie",                  // IDS_AX_ROLE_DEFINITION 3486220673238053218
	"deletion":      "verwijdering",               // IDS_AX_ROLE_CONTENT_DELETION 190587075670221089
	"dialog":        "dialoogvenster",             // IDS_AX_ROLE_DIALOG 1281252709823657822
	"document":      "document",                   // IDS_AX_ROLE_DOCUMENT 9062295712474918030
	"feed":          "feed",                       // IDS_AX_ROLE_FEED 663493177488814956
	"figure":        "figuur",                     // IDS_AX_ROLE_FIGURE 5406322316791861025
	"form":          "formulier",                  // IDS_AX_ROLE_FORM 4597532268155981612
	"grid":          "tabel",                      // IDS_AX_ROLE_TABLE 3078740164268491126
	// IDS_AX_ROLE_HEADING 8597182159515967513, the word for a heading with no
	// level; a heading with one is headingLevel.
	"heading":       "kop",
	"insertion":     "invoeging",               // IDS_AX_ROLE_CONTENT_INSERTION 6981594929165378967
	"link":          "link",                    // IDS_AX_ROLE_LINK 3040011195152428237
	"listbox":       "keuzelijst",              // IDS_AX_ROLE_LIST_BOX 6023896073578205740
	"log":           "logboek",                 // IDS_AX_ROLE_LOG 6637586476836377253
	"main":          "hoofd",                   // IDS_AX_ROLE_MAIN_CONTENT 8851136666856101339
	"mark":          "markeren",                // IDS_AX_ROLE_MARK 5608153257855394627
	"marquee":       "marquee",                 // IDS_AX_ROLE_MARQUEE 1206619573307042055
	"math":          "wiskunde",                // IDS_AX_ROLE_MATH 9108370397979208512
	"menu":          "menu",                    // IDS_AX_ROLE_MENU 966787709310836684
	"menubar":       "menubalk",                // IDS_AX_ROLE_MENU_BAR 4248100235867064564
	"menuitem":      "menu-item",               // IDS_AX_ROLE_MENU_ITEM 1018939186200882850
	"navigation":    "navigatie",               // IDS_AX_ROLE_NAVIGATIONAL_LINK 9048119486235211610
	"note":          "opmerking",               // IDS_AX_ROLE_NOTE 3086746722712840547
	"progressbar":   "voortgangsindicator",     // IDS_AX_ROLE_PROGRESS_INDICATOR 5034860022980953847
	"radio":         "keuzerondje",             // IDS_AX_ROLE_RADIO 8461852803063341183
	"radiogroup":    "groep met keuzerondjes",  // IDS_AX_ROLE_RADIO_GROUP 2896972712917208084
	"region":        "regio",                   // IDS_AX_ROLE_REGION 1589122976691792535
	"rowheader":     "rijkop",                  // IDS_AX_ROLE_ROW_HEADER 512758898067543763
	"scrollbar":     "scrollbar",               // IDS_AX_ROLE_SCROLL_BAR 3960700977367013758
	"search":        "zoeken",                  // IDS_AX_ROLE_SEARCH 479989351350248267
	"searchbox":     "zoektekstveld",           // IDS_AX_ROLE_SEARCH_BOX, not Windows, 8053789581856978548
	"separator":     "splitser",                // IDS_AX_ROLE_SPLITTER 7891486169920085145
	"slider":        "schuifregelaar",          // IDS_AX_ROLE_SLIDER 1206693055195146388
	"spinbutton":    "stappenregelaar",         // IDS_AX_ROLE_SPIN_BUTTON, macOS, 6692633176391053278
	"status":        "status",                  // IDS_AX_ROLE_STATUS 1930711995431081526
	"suggestion":    "suggestie",               // IDS_AX_ROLE_SUGGESTION 7034405885550056553
	"switch":        "schakelaar",              // IDS_AX_ROLE_SWITCH 3706100364254443312
	"tab":           "tab",                     // IDS_AX_ROLE_TAB 7491962110804786152
	"table":         "tabel",                   // IDS_AX_ROLE_TABLE 3078740164268491126
	"tabpanel":      "deelvenster met tabblad", // IDS_AX_ROLE_TAB_PANEL 4757246831282535685
	"term":          "term",                    // IDS_AX_ROLE_DESCRIPTION_TERM 3808586225841795776
	"timer":         "timer",                   // IDS_AX_ROLE_TIMER 3175736971608411871
	"toolbar":       "werkbalk",                // IDS_AX_ROLE_TOOLBAR 8433900881053900389
	"tooltip":       "tooltip",                 // IDS_AX_ROLE_TOOLTIP 6755330956360078551
	"treegrid":      "boomstructuur",           // IDS_AX_ROLE_TREE_GRID 1821985195704844674
	"sectionheader": "koptekst van sectie",     // IDS_AX_ROLE_SECTIONHEADER 7244618938296408319
	"sectionfooter": "voettekst van sectie",    // IDS_AX_ROLE_SECTIONFOOTER 2305998414066445040
	// WAI-ARIA Graphics.
	"graphics-document": "grafisch document", // IDS_AX_ROLE_GRAPHICS_DOCUMENT 7661956066982048809
	"graphics-object":   "grafisch object",   // IDS_AX_ROLE_GRAPHICS_OBJECT 2657045182931379222
	"graphics-symbol":   "grafisch symbool",  // IDS_AX_ROLE_GRAPHICS_SYMBOL 8550857728288566671
	// DPUB-ARIA: IDS_AX_ROLE_DOC_*.
	"doc-abstract":        "uittreksel",              // 5631759159893697722
	"doc-acknowledgments": "dankwoord",               // 6453774872122745852
	"doc-afterword":       "nawoord",                 // 6166809985690652833
	"doc-appendix":        "bijlage",                 // 4668956016107839909
	"doc-backlink":        "back link",               // 7529102961911894712
	"doc-biblioentry":     "bibliografievermelding",  // 4912536737030637138
	"doc-bibliography":    "bibliografie",            // 6150588977291308318
	"doc-biblioref":       "bibliografiereferentie",  // 6820615603175220800
	"doc-chapter":         "hoofdstuk",               // 8808573423886751634
	"doc-colophon":        "colofon",                 // 689129560213475294
	"doc-conclusion":      "conclusie",               // 3920932319529768807
	"doc-cover":           "omslag",                  // 4742539557769756338
	"doc-credit":          "bronvermelding",          // 7353453495576941748
	"doc-credits":         "bronvermelding",          // 1335095011850992622
	"doc-dedication":      "opgedragen aan",          // 8474886197722836894
	"doc-endnote":         "eindnoot",                // 1211441953136645838
	"doc-endnotes":        "eindnoten",               // 7405738980073107433
	"doc-epigraph":        "epigraaf",                // 5093189678851173835
	"doc-epilogue":        "epiloog",                 // 5143125788380636750
	"doc-errata":          "drukfouten",              // 8531739829932800271
	"doc-example":         "voorbeeld",               // 1907737156431278478
	"doc-footnote":        "voetnoot",                // 9168329111483466115
	"doc-foreword":        "voorwoord",               // 4193965531860883258
	"doc-glossary":        "woordenlijst",            // 6213469881011901533
	"doc-glossref":        "woordenlijstreferentie",  // 4446524499724042288
	"doc-index":           "index",                   // 7681220483256441252
	"doc-introduction":    "inleiding",               // 576709008726043716
	"doc-noteref":         "opmerkingsreferentie",    // 8105797009065549151
	"doc-notice":          "kennisgeving",            // 8057695513531652401
	"doc-pagebreak":       "pagina-einde",            // 2311842470354187719
	"doc-pagefooter":      "voettekst van de pagina", // 1823704031293214298
	"doc-pageheader":      "koptekst van de pagina",  // 4293574643247337246
	"doc-pagelist":        "paginalijst",             // 2158401438286456825
	"doc-part":            "deel",                    // 8415319359811155763
	"doc-preface":         "voorwoord",               // 7139483182332611405
	"doc-prologue":        "proloog",                 // 3944740393230681990
	"doc-pullquote":       "pullquote",               // 1650423536718072820
	"doc-qna":             "Q&A",                     // 4384583879834880242
	"doc-subtitle":        "ondertitel",              // 862370744433916922
	"doc-tip":             "tip",                     // 7647456547678091388
	"doc-toc":             "inhoudsopgave",           // 860475260694818407
}

// voDutchChromeRoleWords are Chromium's Dutch words for voChromeRoleWords'
// internal roles it supplies; a colour or time input (AppKit's) and an
// <iframe>, <embed> or <object> (TetraLogical's "frame") keep English.
var voDutchChromeRoleWords = map[string]string{
	"SvgRoot":         "afbeelding",     // IDS_AX_ROLE_GRAPHIC 4151657705144244502
	"Date":            "datumkiezer",    // IDS_AX_ROLE_DATE 5516424706154626233
	"DescriptionList": "definitielijst", // IDS_AX_ROLE_DESCRIPTION_LIST 8583702881314752957
	"MathMLMath":      "wiskunde",       // IDS_AX_ROLE_MATH 9108370397979208512
}

// dutchWording is LanguageNl's wording: Chromium's Dutch words over the
// English ones (the comment at the top of this file).
func dutchWording() wording {
	return wording{
		roles: withRoles(roleWords, voDutchRoleWords),
		// VoiceOver's own state words: English, low confidence.
		checked: "checked", unchecked: "unchecked",
		menuChecked: voSelectMenuWords.checkmark[LanguageNl],
		chromeRoles: withRoles(voChromeRoleWords, voDutchChromeRoleWords),
		textFields: map[string]string{
			"email": "e-mail",   // IDS_AX_ROLE_EMAIL 901834265349196618
			"tel":   "telefoon", // IDS_AX_ROLE_TELEPHONE 4160057747563657758
			"url":   "url",      // IDS_AX_ROLE_URL 6281763101136022427
		},
		dateTimes: map[string]string{
			"datetime-local": "lokale datum- en tijdkiezer", // IDS_AX_ROLE_DATE_TIME_LOCAL 8208673686607688524
			"week":           "weekkiezer",                  // IDS_AX_ROLE_WEEK 3670698553867754311
			"month":          "maandkiezer",                 // IDS_AX_ROLE_MONTH 6696580792574109116
			"":               "datum- en tijdkiezer",        // IDS_AX_ROLE_DATE_TIME 2335594187091864976
		},
		// IDS_AX_ROLE_HEADING_WITH_LEVEL 3557673793733683882, "koptekst <ph
		// name="HEADING_LEVEL" />". Low confidence, as for German, French and
		// Spanish: on the Mac VoiceOver adds the level to IDS_AX_ROLE_HEADING
		// ("kop") in its own words, which Apple doesn't publish;
		// Chromium's own Dutch is used instead.
		headingLevel: "koptekst %d",
		toggleButton: "schakelknop", // IDS_AX_ROLE_TOGGLE_BUTTON 10623998915015855
		// IDS_AX_ROLE_POP_UP_BUTTON 2759744352195237655, a <select>'s; a
		// button with a popup is taken to say it too, low confidence.
		popUpButton: "pop-upknop",
		// IDS_AX_ROLE_WEB_AREA 7740050170769002709. Low confidence, as for
		// German, French and Spanish: English VoiceOver says its own "web
		// content" here, and its own Dutch word isn't published.
		webArea: "HTML-content",
		// ui/strings/translations/auto_image_annotation_strings_nl.xtb, as
		// for German, French and Spanish; the role is the .grd's non-Windows
		// "Unlabeled image" string.
		unlabeledImage: struct{ prompt, role string }{
			prompt: "Als je ontbrekende afbeeldingsbeschrijvingen wilt ophalen, open je het contextmenu.", // IDS_AX_IMAGE_ELIGIBLE_FOR_ANNOTATION 7745230546936012372
			role:   "Ongelabelde afbeelding",                                                              // IDS_AX_UNLABELED_IMAGE_ROLE_DESCRIPTION 3685101356851116974
		},
		heard: map[string]string{
			"status": "status", // IDS_AX_ROLE_STATUS 1930711995431081526
			"audio":  "audio",  // IDS_AX_ROLE_AUDIO 2723001399770238859
		},
	}
}
