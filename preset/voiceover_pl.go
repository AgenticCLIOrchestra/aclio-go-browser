package preset

// VoiceOver in Polish (LanguagePl), as on a Mac whose system language is
// Polish, with Chrome. Built as Spanish and the 0.449.0 languages are
// (voiceover_es.go, voiceover_ja.go, and German's voiceover_de.go, whose
// comment says where each word comes from).
//
// Chrome hands VoiceOver its own role descriptions (accessibilityRoleDescription
// in ui/accessibility/platform/ax_platform_node_cocoa.mm): the IDS_AX_ROLE_*
// strings of ui/strings/ax_strings.grd, and IDS_AX_ROLE_WEB_AREA for the page
// itself. Their Polish is Chromium's
// ui/strings/translations/ax_strings_pl.xtb (BSD-licensed), keyed by the same
// grit fingerprint ids as Spanish's, given with each word below. High
// confidence that these are the words Chrome hands VoiceOver; Chromium's
// translations are kept as they are, oddities included
// (the English "alert", "article", "note", "search" and "tab", "transparent"
// for a marquee, "matematyczny" for math, "element kroczący" for a spin
// button, "grafika" for an SVG graphic, the capitals in "Wskazówka" and
// "Pytania i odpowiedzi", the non-breaking spaces (\u00a0) after "o" and "i",
// as Polish typesetting has them).
//
// Everything else stays English, with low confidence, for the reasons and
// in the places German's comment gives: the roles AppKit names ("edit text",
// "outline", "tab group", "level indicator", "image", …), TetraLogical's
// recordings of English VoiceOver (voHeardWords but "status" and "audio"),
// and VoiceOver's own words: its states ("dimmed", "checked", …), popup
// words, counts and positions, voSelectMenuWords, voWords in the session and
// its hints, as Apple doesn't publish their Polish.
//
// The language's voice (Detect Languages, session/volanguage.go) follows
// it: English text is read in VoiceOver's English voice, "(voice: English)",
// Polish text in its own.

// voPolishRoleWords are Chromium's Polish role descriptions for roleWords'
// roles (ax_strings_pl.xtb, by message id); a role not here keeps
// roleWords' English word, one AppKit or VoiceOver supplies.
var voPolishRoleWords = map[string]string{
	"alert":         "alert",                    // IDS_AX_ROLE_ALERT 9138385573473225930
	"alertdialog":   "okno dialogowe alertu",    // IDS_AX_ROLE_ALERT_DIALOG 1838681052457320736
	"application":   "aplikacja",                // IDS_AX_ROLE_APPLICATION 3924558731517983934
	"article":       "article",                  // IDS_AX_ROLE_ARTICLE 1342835525016946179
	"banner":        "baner",                    // IDS_AX_ROLE_BANNER 1359897965706325498
	"button":        "przycisk",                 // IDS_AX_ROLE_BUTTON 5643186887447432888
	"checkbox":      "pole wyboru",              // IDS_AX_ROLE_CHECK_BOX 2291999235780842123
	"columnheader":  "nagłówek kolumny",         // IDS_AX_ROLE_COLUMN_HEADER 727747134524199931
	"comment":       "komentarz",                // IDS_AX_ROLE_COMMENT 492244087561876220
	"complementary": "pomocniczy",               // IDS_AX_ROLE_COMPLEMENTARY 1188858454923323853
	"contentinfo":   "informacje o\u00a0treści", // IDS_AX_ROLE_CONTENT_INFO 7214187073215825913
	"definition":    "definicja",                // IDS_AX_ROLE_DEFINITION 3486220673238053218
	"deletion":      "usunięcie",                // IDS_AX_ROLE_CONTENT_DELETION 190587075670221089
	"dialog":        "okno dialogowe",           // IDS_AX_ROLE_DIALOG 1281252709823657822
	"document":      "dokument",                 // IDS_AX_ROLE_DOCUMENT 9062295712474918030
	"feed":          "kanał",                    // IDS_AX_ROLE_FEED 663493177488814956
	"figure":        "figura",                   // IDS_AX_ROLE_FIGURE 5406322316791861025
	"form":          "formularz",                // IDS_AX_ROLE_FORM 4597532268155981612
	"grid":          "tabela",                   // IDS_AX_ROLE_TABLE 3078740164268491126
	// IDS_AX_ROLE_HEADING 8597182159515967513, the word for a heading with no
	// level; a heading with one is headingLevel.
	"heading":       "nagłówek",
	"insertion":     "wstawienie",                 // IDS_AX_ROLE_CONTENT_INSERTION 6981594929165378967
	"link":          "link",                       // IDS_AX_ROLE_LINK 3040011195152428237
	"listbox":       "pole listy",                 // IDS_AX_ROLE_LIST_BOX 6023896073578205740
	"log":           "dziennik",                   // IDS_AX_ROLE_LOG 6637586476836377253
	"main":          "główny",                     // IDS_AX_ROLE_MAIN_CONTENT 8851136666856101339
	"mark":          "podświetlenie",              // IDS_AX_ROLE_MARK 5608153257855394627
	"marquee":       "transparent",                // IDS_AX_ROLE_MARQUEE 1206619573307042055
	"math":          "matematyczny",               // IDS_AX_ROLE_MATH 9108370397979208512
	"menu":          "menu",                       // IDS_AX_ROLE_MENU 966787709310836684
	"menubar":       "pasek menu",                 // IDS_AX_ROLE_MENU_BAR 4248100235867064564
	"menuitem":      "element menu",               // IDS_AX_ROLE_MENU_ITEM 1018939186200882850
	"navigation":    "nawigacja",                  // IDS_AX_ROLE_NAVIGATIONAL_LINK 9048119486235211610
	"note":          "note",                       // IDS_AX_ROLE_NOTE 3086746722712840547
	"progressbar":   "wskaźnik postępu",           // IDS_AX_ROLE_PROGRESS_INDICATOR 5034860022980953847
	"radio":         "przycisk opcji",             // IDS_AX_ROLE_RADIO 8461852803063341183
	"radiogroup":    "grupa przycisków opcji",     // IDS_AX_ROLE_RADIO_GROUP 2896972712917208084
	"region":        "region",                     // IDS_AX_ROLE_REGION 1589122976691792535
	"rowheader":     "nagłówek wiersza",           // IDS_AX_ROLE_ROW_HEADER 512758898067543763
	"scrollbar":     "pasek przewijania",          // IDS_AX_ROLE_SCROLL_BAR 3960700977367013758
	"search":        "search",                     // IDS_AX_ROLE_SEARCH 479989351350248267
	"searchbox":     "pole tekstowe wyszukiwania", // IDS_AX_ROLE_SEARCH_BOX, not Windows, 8053789581856978548
	"separator":     "podział",                    // IDS_AX_ROLE_SPLITTER 7891486169920085145
	"slider":        "suwak",                      // IDS_AX_ROLE_SLIDER 1206693055195146388
	"spinbutton":    "element kroczący",           // IDS_AX_ROLE_SPIN_BUTTON, macOS, 6692633176391053278
	"status":        "stan",                       // IDS_AX_ROLE_STATUS 1930711995431081526
	"suggestion":    "sugestia",                   // IDS_AX_ROLE_SUGGESTION 7034405885550056553
	"switch":        "przełącznik",                // IDS_AX_ROLE_SWITCH 3706100364254443312
	"tab":           "tab",                        // IDS_AX_ROLE_TAB 7491962110804786152
	"table":         "tabela",                     // IDS_AX_ROLE_TABLE 3078740164268491126
	"tabpanel":      "panel karty",                // IDS_AX_ROLE_TAB_PANEL 4757246831282535685
	"term":          "termin",                     // IDS_AX_ROLE_DESCRIPTION_TERM 3808586225841795776
	"timer":         "licznik czasu",              // IDS_AX_ROLE_TIMER 3175736971608411871
	"toolbar":       "pasek narzędzi",             // IDS_AX_ROLE_TOOLBAR 8433900881053900389
	"tooltip":       "etykietka",                  // IDS_AX_ROLE_TOOLTIP 6755330956360078551
	"treegrid":      "siatka drzewa",              // IDS_AX_ROLE_TREE_GRID 1821985195704844674
	"sectionheader": "nagłówek sekcji",            // IDS_AX_ROLE_SECTIONHEADER 7244618938296408319
	"sectionfooter": "stopka sekcji",              // IDS_AX_ROLE_SECTIONFOOTER 2305998414066445040
	// WAI-ARIA Graphics.
	"graphics-document": "dokument graficzny", // IDS_AX_ROLE_GRAPHICS_DOCUMENT 7661956066982048809
	"graphics-object":   "obiekt graficzny",   // IDS_AX_ROLE_GRAPHICS_OBJECT 2657045182931379222
	"graphics-symbol":   "symbol graficzny",   // IDS_AX_ROLE_GRAPHICS_SYMBOL 8550857728288566671
	// DPUB-ARIA: IDS_AX_ROLE_DOC_*.
	"doc-abstract":        "streszczenie",                // 5631759159893697722
	"doc-acknowledgments": "podziękowania",               // 6453774872122745852
	"doc-afterword":       "posłowie",                    // 6166809985690652833
	"doc-appendix":        "dodatek",                     // 4668956016107839909
	"doc-backlink":        "link zwrotny",                // 7529102961911894712
	"doc-biblioentry":     "pozycja bibliograficzna",     // 4912536737030637138
	"doc-bibliography":    "bibliografia",                // 6150588977291308318
	"doc-biblioref":       "odniesienie bibliograficzne", // 6820615603175220800
	"doc-chapter":         "rozdział",                    // 8808573423886751634
	"doc-colophon":        "kolofon",                     // 689129560213475294
	"doc-conclusion":      "podsumowanie",                // 3920932319529768807
	"doc-cover":           "okładka",                     // 4742539557769756338
	"doc-credit":          "twórcy",                      // 7353453495576941748
	"doc-credits":         "autorzy",                     // 1335095011850992622
	"doc-dedication":      "dedykacja",                   // 8474886197722836894
	"doc-endnote":         "przypis końcowy",             // 1211441953136645838
	"doc-endnotes":        "przypisy końcowe",            // 7405738980073107433
	"doc-epigraph":        "epigraf",                     // 5093189678851173835
	"doc-epilogue":        "epilog",                      // 5143125788380636750
	"doc-errata":          "errata",                      // 8531739829932800271
	"doc-example":         "przykład",                    // 1907737156431278478
	"doc-footnote":        "przypis",                     // 9168329111483466115
	"doc-foreword":        "przedmowa",                   // 4193965531860883258
	"doc-glossary":        "słownik",                     // 6213469881011901533
	"doc-glossref":        "odniesienie do słownika",     // 4446524499724042288
	"doc-index":           "indeks",                      // 7681220483256441252
	"doc-introduction":    "wprowadzenie",                // 576709008726043716
	"doc-noteref":         "odsyłacz",                    // 8105797009065549151
	"doc-notice":          "uwaga",                       // 8057695513531652401
	"doc-pagebreak":       "podział strony",              // 2311842470354187719
	"doc-pagefooter":      "stopka strony",               // 1823704031293214298
	"doc-pageheader":      "nagłówek strony",             // 4293574643247337246
	"doc-pagelist":        "lista stron",                 // 2158401438286456825
	"doc-part":            "część",                       // 8415319359811155763
	"doc-preface":         "wstęp",                       // 7139483182332611405
	"doc-prologue":        "prolog",                      // 3944740393230681990
	"doc-pullquote":       "cytat",                       // 1650423536718072820
	"doc-qna":             "Pytania i\u00a0odpowiedzi",   // 4384583879834880242
	"doc-subtitle":        "podtytuł",                    // 862370744433916922
	"doc-tip":             "Wskazówka",                   // 7647456547678091388
	"doc-toc":             "spis treści",                 // 860475260694818407
}

// voPolishChromeRoleWords are Chromium's Polish words for voChromeRoleWords'
// internal roles it supplies; a colour or time input (AppKit's) and an
// <iframe>, <embed> or <object> (TetraLogical's "frame") keep English.
var voPolishChromeRoleWords = map[string]string{
	"SvgRoot":         "grafika",         // IDS_AX_ROLE_GRAPHIC 4151657705144244502
	"Date":            "selektor daty",   // IDS_AX_ROLE_DATE 5516424706154626233
	"DescriptionList": "lista definicji", // IDS_AX_ROLE_DESCRIPTION_LIST 8583702881314752957
	"MathMLMath":      "matematyczny",    // IDS_AX_ROLE_MATH 9108370397979208512
}

// polishWording is LanguagePl's wording: Chromium's Polish words over the
// English ones (the comment at the top of this file).
func polishWording() wording {
	return wording{
		roles: withRoles(roleWords, voPolishRoleWords),
		// VoiceOver's own state words: English, low confidence.
		checked: "checked", unchecked: "unchecked",
		menuChecked: voSelectMenuWords.checkmark[LanguagePl],
		chromeRoles: withRoles(voChromeRoleWords, voPolishChromeRoleWords),
		textFields: map[string]string{
			"email": "e-mail",  // IDS_AX_ROLE_EMAIL 901834265349196618
			"tel":   "telefon", // IDS_AX_ROLE_TELEPHONE 4160057747563657758
			"url":   "url",     // IDS_AX_ROLE_URL 6281763101136022427
		},
		dateTimes: map[string]string{
			"datetime-local": "selektor lokalnej daty i\u00a0godziny", // IDS_AX_ROLE_DATE_TIME_LOCAL 8208673686607688524
			"week":           "selektor tygodnia",                     // IDS_AX_ROLE_WEEK 3670698553867754311
			"month":          "selektor miesięcy",                     // IDS_AX_ROLE_MONTH 6696580792574109116
			"":               "selektor daty i godziny",               // IDS_AX_ROLE_DATE_TIME 2335594187091864976
		},
		// IDS_AX_ROLE_HEADING_WITH_LEVEL 3557673793733683882, "nagłówek <ph
		// name="HEADING_LEVEL" />". Low confidence, as for German, French and
		// Spanish: on the Mac VoiceOver adds the level to IDS_AX_ROLE_HEADING
		// ("nagłówek") in its own words, which Apple doesn't publish;
		// Chromium's own Polish is used instead.
		headingLevel: "nagłówek %d",
		toggleButton: "przycisk przełączania", // IDS_AX_ROLE_TOGGLE_BUTTON 10623998915015855
		// IDS_AX_ROLE_POP_UP_BUTTON 2759744352195237655, a <select>'s; a
		// button with a popup is taken to say it too, low confidence.
		popUpButton: "przycisk wyskakującego okienka",
		// IDS_AX_ROLE_WEB_AREA 7740050170769002709. Low confidence, as for
		// German, French and Spanish: English VoiceOver says its own "web
		// content" here, and its own Polish word isn't published.
		webArea: "Treść HTML",
		// ui/strings/translations/auto_image_annotation_strings_pl.xtb, as
		// for German, French and Spanish; the role is the .grd's non-Windows
		// "Unlabeled image" string.
		unlabeledImage: struct{ prompt, role string }{
			prompt: "Aby uzyskać brakujące opisy obrazów, otwórz menu kontekstowe.", // IDS_AX_IMAGE_ELIGIBLE_FOR_ANNOTATION 7745230546936012372
			role:   "Obraz bez etykiety",                                            // IDS_AX_UNLABELED_IMAGE_ROLE_DESCRIPTION 3685101356851116974
		},
		heard: map[string]string{
			"status": "stan",   // IDS_AX_ROLE_STATUS 1930711995431081526
			"audio":  "dźwięk", // IDS_AX_ROLE_AUDIO 2723001399770238859
		},
	}
}
