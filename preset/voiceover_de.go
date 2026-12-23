package preset

// VoiceOver in German (LanguageDe), as on a Mac whose system language is
// German, with Chrome.
//
// Chrome hands VoiceOver its own role descriptions (accessibilityRoleDescription
// in ui/accessibility/platform/ax_platform_node_cocoa.mm): for most roles
// BrowserAccessibility::GetLocalizedStringForRoleDescription
// (ui/accessibility/platform/browser_accessibility.cc), the IDS_AX_ROLE_*
// strings of ui/strings/ax_strings.grd, and IDS_AX_ROLE_WEB_AREA for the
// page itself. Their German is Chromium's
// ui/strings/translations/ax_strings_de.xtb (BSD-licensed), keyed by each
// message's grit fingerprint id, given with each word below. High
// confidence that these are the words Chrome hands VoiceOver; Chromium's
// translations are kept as they are, oddities included ("Kopfzeile" for a
// heading, "Zahl" for a figure, "wechseln" for a switch, "Suchtaste" for a
// search landmark, the English "article", "main", "log", "marquee", "math",
// "note", "tab" and "tree").
//
// Everything else stays English, with low confidence: Apple publishes
// neither VoiceOver's German words nor AppKit's German role descriptions,
// and its German VoiceOver guide
// (https://support.apple.com/de-de/guide/voiceover/welcome/mac) names
// VoiceOver's commands and settings but doesn't print the words VoiceOver
// speaks for an element. That covers:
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
//     items"), "level N" after a heading other than Chromium's own (see
//     headingLevel), voSelectMenuWords, voWords in the session, and its
//     hints (hints.go), whole English sentences whose role words stay
//     English with them ("You are currently on a heading level 2, inside of
//     web content.").
//
// The language's voice (Detect Languages, session/volanguage.go) follows
// it: English text is read in VoiceOver's English voice, "(voice: English)",
// German text in its own.

// voGermanRoleWords are Chromium's German role descriptions for roleWords'
// roles (ax_strings_de.xtb, by message id); a role not here keeps
// roleWords' English word, one AppKit or VoiceOver supplies.
var voGermanRoleWords = map[string]string{
	"alert":         "Benachrichtigung",                     // IDS_AX_ROLE_ALERT 9138385573473225930
	"alertdialog":   "Dialogfeld für eine Benachrichtigung", // IDS_AX_ROLE_ALERT_DIALOG 1838681052457320736
	"application":   "Anwendung",                            // IDS_AX_ROLE_APPLICATION 3924558731517983934
	"article":       "article",                              // IDS_AX_ROLE_ARTICLE 1342835525016946179
	"banner":        "Banner",                               // IDS_AX_ROLE_BANNER 1359897965706325498
	"button":        "Button",                               // IDS_AX_ROLE_BUTTON 5643186887447432888
	"checkbox":      "Kästchen",                             // IDS_AX_ROLE_CHECK_BOX 2291999235780842123
	"columnheader":  "Spaltenüberschrift",                   // IDS_AX_ROLE_COLUMN_HEADER 727747134524199931
	"comment":       "Kommentar",                            // IDS_AX_ROLE_COMMENT 492244087561876220
	"complementary": "ergänzend",                            // IDS_AX_ROLE_COMPLEMENTARY 1188858454923323853
	"contentinfo":   "Informationen zum Inhalt",             // IDS_AX_ROLE_CONTENT_INFO 7214187073215825913
	"definition":    "Definition",                           // IDS_AX_ROLE_DEFINITION 3486220673238053218
	"deletion":      "Löschen",                              // IDS_AX_ROLE_CONTENT_DELETION 190587075670221089
	"dialog":        "Kleines Fenster",                      // IDS_AX_ROLE_DIALOG 1281252709823657822
	"document":      "Dokument",                             // IDS_AX_ROLE_DOCUMENT 9062295712474918030
	"feed":          "Feed",                                 // IDS_AX_ROLE_FEED 663493177488814956
	"figure":        "Zahl",                                 // IDS_AX_ROLE_FIGURE 5406322316791861025
	"form":          "Formular",                             // IDS_AX_ROLE_FORM 4597532268155981612
	"grid":          "Tabelle",                              // IDS_AX_ROLE_TABLE 3078740164268491126
	// IDS_AX_ROLE_HEADING 8597182159515967513, the word for a heading with no
	// level; a heading with one is headingLevel.
	"heading":       "Kopfzeile",
	"insertion":     "Einfügen",                   // IDS_AX_ROLE_CONTENT_INSERTION 6981594929165378967
	"link":          "Link",                       // IDS_AX_ROLE_LINK 3040011195152428237
	"listbox":       "Listenfeld",                 // IDS_AX_ROLE_LIST_BOX 6023896073578205740
	"log":           "log",                        // IDS_AX_ROLE_LOG 6637586476836377253
	"main":          "main",                       // IDS_AX_ROLE_MAIN_CONTENT 8851136666856101339
	"mark":          "Hervorheben",                // IDS_AX_ROLE_MARK 5608153257855394627
	"marquee":       "marquee",                    // IDS_AX_ROLE_MARQUEE 1206619573307042055
	"math":          "math",                       // IDS_AX_ROLE_MATH 9108370397979208512
	"menu":          "Menü",                       // IDS_AX_ROLE_MENU 966787709310836684
	"menubar":       "Menüleiste",                 // IDS_AX_ROLE_MENU_BAR 4248100235867064564
	"menuitem":      "Menüpunkt",                  // IDS_AX_ROLE_MENU_ITEM 1018939186200882850
	"navigation":    "Navigation",                 // IDS_AX_ROLE_NAVIGATIONAL_LINK 9048119486235211610
	"note":          "note",                       // IDS_AX_ROLE_NOTE 3086746722712840547
	"progressbar":   "Fortschrittsanzeige",        // IDS_AX_ROLE_PROGRESS_INDICATOR 5034860022980953847
	"radio":         "Optionsfeld",                // IDS_AX_ROLE_RADIO 8461852803063341183
	"radiogroup":    "Optionsfeldgruppe",          // IDS_AX_ROLE_RADIO_GROUP 2896972712917208084
	"region":        "Region",                     // IDS_AX_ROLE_REGION 1589122976691792535
	"rowheader":     "Zeilenüberschrift",          // IDS_AX_ROLE_ROW_HEADER 512758898067543763
	"scrollbar":     "Bildlaufleiste",             // IDS_AX_ROLE_SCROLL_BAR 3960700977367013758
	"search":        "Suchtaste",                  // IDS_AX_ROLE_SEARCH 479989351350248267
	"searchbox":     "Feld für den Suchtext",      // IDS_AX_ROLE_SEARCH_BOX, not Windows, 8053789581856978548
	"separator":     "Teilungsfunktion",           // IDS_AX_ROLE_SPLITTER 7891486169920085145
	"slider":        "Schieberegler",              // IDS_AX_ROLE_SLIDER 1206693055195146388
	"spinbutton":    "Stepper",                    // IDS_AX_ROLE_SPIN_BUTTON, macOS, 6692633176391053278
	"status":        "Status",                     // IDS_AX_ROLE_STATUS 1930711995431081526
	"suggestion":    "Vorschlag",                  // IDS_AX_ROLE_SUGGESTION 7034405885550056553
	"switch":        "wechseln",                   // IDS_AX_ROLE_SWITCH 3706100364254443312
	"tab":           "tab",                        // IDS_AX_ROLE_TAB 7491962110804786152
	"table":         "Tabelle",                    // IDS_AX_ROLE_TABLE 3078740164268491126
	"tabpanel":      "Tabsteuerfeld",              // IDS_AX_ROLE_TAB_PANEL 4757246831282535685
	"term":          "Begriff",                    // IDS_AX_ROLE_DESCRIPTION_TERM 3808586225841795776
	"timer":         "Timer",                      // IDS_AX_ROLE_TIMER 3175736971608411871
	"toolbar":       "Symbolleiste",               // IDS_AX_ROLE_TOOLBAR 8433900881053900389
	"tooltip":       "Kurzinfo",                   // IDS_AX_ROLE_TOOLTIP 6755330956360078551
	"treegrid":      "Baumraster",                 // IDS_AX_ROLE_TREE_GRID 1821985195704844674
	"sectionheader": "Überschrift des Abschnitts", // IDS_AX_ROLE_SECTIONHEADER 7244618938296408319
	"sectionfooter": "Fußzeile des Abschnitts",    // IDS_AX_ROLE_SECTIONFOOTER 2305998414066445040
	// WAI-ARIA Graphics.
	"graphics-document": "Grafikdokument", // IDS_AX_ROLE_GRAPHICS_DOCUMENT 7661956066982048809
	"graphics-object":   "Grafikobjekt",   // IDS_AX_ROLE_GRAPHICS_OBJECT 2657045182931379222
	"graphics-symbol":   "Grafiksymbol",   // IDS_AX_ROLE_GRAPHICS_SYMBOL 8550857728288566671
	// DPUB-ARIA: IDS_AX_ROLE_DOC_*.
	"doc-abstract":        "Zusammenfassung",      // 5631759159893697722
	"doc-acknowledgments": "Danksagung",           // 6453774872122745852
	"doc-afterword":       "Nachwort",             // 6166809985690652833
	"doc-appendix":        "Anhang",               // 4668956016107839909
	"doc-backlink":        "Rückverweis",          // 7529102961911894712
	"doc-biblioentry":     "Bibliografieeintrag",  // 4912536737030637138
	"doc-bibliography":    "Bibliografie",         // 6150588977291308318
	"doc-biblioref":       "Bibliografiereferenz", // 6820615603175220800
	"doc-chapter":         "Kapitel",              // 8808573423886751634
	"doc-colophon":        "Kolophon",             // 689129560213475294
	"doc-conclusion":      "Fazit",                // 3920932319529768807
	"doc-cover":           "Titelseite",           // 4742539557769756338
	"doc-credit":          "Danksagung",           // 7353453495576941748
	"doc-credits":         "Mitwirkende",          // 1335095011850992622
	"doc-dedication":      "Widmung",              // 8474886197722836894
	"doc-endnote":         "Endnote",              // 1211441953136645838
	"doc-endnotes":        "Endnoten",             // 7405738980073107433
	"doc-epigraph":        "Motto",                // 5093189678851173835
	"doc-epilogue":        "Epilog",               // 5143125788380636750
	"doc-errata":          "Druckfehler",          // 8531739829932800271
	"doc-example":         "Beispiel",             // 1907737156431278478
	"doc-footnote":        "Fußnote",              // 9168329111483466115
	"doc-foreword":        "Vorwort",              // 4193965531860883258
	"doc-glossary":        "Glossar",              // 6213469881011901533
	"doc-glossref":        "Glossarreferenz",      // 4446524499724042288
	"doc-index":           "Index",                // 7681220483256441252
	"doc-introduction":    "Einleitung",           // 576709008726043716
	"doc-noteref":         "Hinweisreferenz",      // 8105797009065549151
	"doc-notice":          "Bemerkung",            // 8057695513531652401
	"doc-pagebreak":       "Seitenumbruch",        // 2311842470354187719
	"doc-pagefooter":      "Fußzeile",             // 1823704031293214298
	"doc-pageheader":      "Kopfzeile",            // 4293574643247337246
	"doc-pagelist":        "Seitenliste",          // 2158401438286456825
	"doc-part":            "Teil",                 // 8415319359811155763
	"doc-preface":         "Vorbemerkung",         // 7139483182332611405
	"doc-prologue":        "Prolog",               // 3944740393230681990
	"doc-pullquote":       "Textzitat",            // 1650423536718072820
	"doc-qna":             "Fragen und Antworten", // 4384583879834880242
	"doc-subtitle":        "Untertitel",           // 862370744433916922
	"doc-tip":             "Tipp",                 // 7647456547678091388
	"doc-toc":             "Inhaltsverzeichnis",   // 860475260694818407
}

// voGermanChromeRoleWords are Chromium's German words for voChromeRoleWords'
// internal roles it supplies; a colour or time input (AppKit's) and an
// <iframe>, <embed> or <object> (TetraLogical's "frame") keep English.
var voGermanChromeRoleWords = map[string]string{
	"SvgRoot":         "Grafik",           // IDS_AX_ROLE_GRAPHIC 4151657705144244502
	"Date":            "Datumsauswahl",    // IDS_AX_ROLE_DATE 5516424706154626233
	"DescriptionList": "Definitionsliste", // IDS_AX_ROLE_DESCRIPTION_LIST 8583702881314752957
	"MathMLMath":      "math",             // IDS_AX_ROLE_MATH 9108370397979208512
}

// germanWording is LanguageDe's wording: Chromium's German words over the
// English ones (the comment at the top of this file).
func germanWording() wording {
	return wording{
		roles: withRoles(roleWords, voGermanRoleWords),
		// VoiceOver's own state words: English, low confidence.
		checked: "checked", unchecked: "unchecked",
		menuChecked: voSelectMenuWords.checkmark[LanguageDe],
		chromeRoles: withRoles(voChromeRoleWords, voGermanChromeRoleWords),
		textFields: map[string]string{
			"email": "E-Mail",        // IDS_AX_ROLE_EMAIL 901834265349196618
			"tel":   "Telefonnummer", // IDS_AX_ROLE_TELEPHONE 4160057747563657758
			"url":   "URL",           // IDS_AX_ROLE_URL 6281763101136022427
		},
		dateTimes: map[string]string{
			"datetime-local": "lokale Datums- und Uhrzeitauswahl", // IDS_AX_ROLE_DATE_TIME_LOCAL 8208673686607688524
			"week":           "Wochenauswahl",                     // IDS_AX_ROLE_WEEK 3670698553867754311
			"month":          "Monatsauswahl",                     // IDS_AX_ROLE_MONTH 6696580792574109116
			"":               "Datums- und Uhrzeitauswahl",        // IDS_AX_ROLE_DATE_TIME 2335594187091864976
		},
		// IDS_AX_ROLE_HEADING_WITH_LEVEL 3557673793733683882, "Überschrift
		// <ph name="HEADING_LEVEL"/>" (a no-break space before the level,
		// spoken as a space). Low confidence: on the Mac Chromium hands
		// VoiceOver IDS_AX_ROLE_HEADING ("Kopfzeile") and VoiceOver adds the
		// level from AXValue in its own words, which Apple doesn't publish;
		// Chromium's own German for a heading with its level is used in
		// their place.
		headingLevel: "Überschrift %d",
		toggleButton: "Ein-/Aus-Button", // IDS_AX_ROLE_TOGGLE_BUTTON 10623998915015855
		// IDS_AX_ROLE_POP_UP_BUTTON 2759744352195237655, a <select>'s
		// (kComboBoxSelect); a button with a popup (kPopUpButton, AppKit's
		// "popup button") is taken to say it too, low confidence.
		popUpButton: "Pop-up-Button",
		// IDS_AX_ROLE_WEB_AREA 7740050170769002709. Low confidence: English
		// VoiceOver says its own "web content" here, not Chromium's "HTML
		// content", and its own German word isn't published.
		webArea: "HTML-Inhalte",
		// ui/strings/translations/auto_image_annotation_strings_de.xtb; the role
		// is the .grd's non-Windows "Unlabeled image" string, the one a Mac hands VoiceOver.
		unlabeledImage: struct{ prompt, role string }{
			prompt: "Wenn du fehlende Bildbeschreibungen abrufen möchtest, öffne das Kontextmenü.", // IDS_AX_IMAGE_ELIGIBLE_FOR_ANNOTATION 7745230546936012372
			role:   "Bild ohne Label",                                                              // IDS_AX_UNLABELED_IMAGE_ROLE_DESCRIPTION 3685101356851116974
		},
		heard: map[string]string{
			"status": "Status", // IDS_AX_ROLE_STATUS 1930711995431081526
			"audio":  "Audio",  // IDS_AX_ROLE_AUDIO 2723001399770238859
		},
	}
}
