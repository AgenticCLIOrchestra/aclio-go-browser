package preset

// VoiceOver in Italian (LanguageIt), as on a Mac whose system language is
// Italian, with Chrome. Built as Spanish is (voiceover_es.go, and German's
// voiceover_de.go, whose comment says where each word comes from).
//
// Chrome hands VoiceOver its own role descriptions (accessibilityRoleDescription
// in ui/accessibility/platform/ax_platform_node_cocoa.mm): the IDS_AX_ROLE_*
// strings of ui/strings/ax_strings.grd, and IDS_AX_ROLE_WEB_AREA for the page
// itself. Their Italian is Chromium's
// ui/strings/translations/ax_strings_it.xtb (BSD-licensed), keyed by the same
// grit fingerprint ids as Spanish's, given with each word below. High
// confidence that these are the words Chrome hands VoiceOver; Chromium's
// translations are kept as they are, oddities included ("cursore" for a
// slider, "strumento per il passaggio ad altri elementi" for a switch,
// "evidenzia" for a mark, "immagine" for an SVG graphic, "piè di pagina" for
// both a footnote and a page footer, "suggerimento" for both a suggestion
// and a tip, the capitals in "Finestra di dialogo di avviso" and "Tab", the
// English "banner", "feed", "log", "main", "marquee", "timer", "abstract",
// "backlink" and "stepper").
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
// Italian text in its own.

// voItalianRoleWords are Chromium's Italian role descriptions for roleWords'
// roles (ax_strings_it.xtb, by message id); a role not here keeps
// roleWords' English word, one AppKit or VoiceOver supplies.
var voItalianRoleWords = map[string]string{
	"alert":         "avviso",                        // IDS_AX_ROLE_ALERT 9138385573473225930
	"alertdialog":   "Finestra di dialogo di avviso", // IDS_AX_ROLE_ALERT_DIALOG 1838681052457320736
	"application":   "applicazione",                  // IDS_AX_ROLE_APPLICATION 3924558731517983934
	"article":       "articolo",                      // IDS_AX_ROLE_ARTICLE 1342835525016946179
	"banner":        "banner",                        // IDS_AX_ROLE_BANNER 1359897965706325498
	"button":        "pulsante",                      // IDS_AX_ROLE_BUTTON 5643186887447432888
	"checkbox":      "casella di controllo",          // IDS_AX_ROLE_CHECK_BOX 2291999235780842123
	"columnheader":  "intestazione di colonna",       // IDS_AX_ROLE_COLUMN_HEADER 727747134524199931
	"comment":       "commento",                      // IDS_AX_ROLE_COMMENT 492244087561876220
	"complementary": "elementi complementari",        // IDS_AX_ROLE_COMPLEMENTARY 1188858454923323853
	"contentinfo":   "informazioni sui contenuti",    // IDS_AX_ROLE_CONTENT_INFO 7214187073215825913
	"definition":    "definizione",                   // IDS_AX_ROLE_DEFINITION 3486220673238053218
	"deletion":      "eliminazione",                  // IDS_AX_ROLE_CONTENT_DELETION 190587075670221089
	"dialog":        "finestra di dialogo",           // IDS_AX_ROLE_DIALOG 1281252709823657822
	"document":      "documento",                     // IDS_AX_ROLE_DOCUMENT 9062295712474918030
	"feed":          "feed",                          // IDS_AX_ROLE_FEED 663493177488814956
	"figure":        "figura",                        // IDS_AX_ROLE_FIGURE 5406322316791861025
	"form":          "modulo",                        // IDS_AX_ROLE_FORM 4597532268155981612
	"grid":          "tabella",                       // IDS_AX_ROLE_TABLE 3078740164268491126
	// IDS_AX_ROLE_HEADING 8597182159515967513, the word for a heading with no
	// level; a heading with one is headingLevel.
	"heading":       "intestazione",
	"insertion":     "inserimento",                                  // IDS_AX_ROLE_CONTENT_INSERTION 6981594929165378967
	"link":          "link",                                         // IDS_AX_ROLE_LINK 3040011195152428237
	"listbox":       "casella di riepilogo",                         // IDS_AX_ROLE_LIST_BOX 6023896073578205740
	"log":           "log",                                          // IDS_AX_ROLE_LOG 6637586476836377253
	"main":          "main",                                         // IDS_AX_ROLE_MAIN_CONTENT 8851136666856101339
	"mark":          "evidenzia",                                    // IDS_AX_ROLE_MARK 5608153257855394627
	"marquee":       "marquee",                                      // IDS_AX_ROLE_MARQUEE 1206619573307042055
	"math":          "elemento matematico",                          // IDS_AX_ROLE_MATH 9108370397979208512
	"menu":          "menu",                                         // IDS_AX_ROLE_MENU 966787709310836684
	"menubar":       "barra dei menu",                               // IDS_AX_ROLE_MENU_BAR 4248100235867064564
	"menuitem":      "voce di menu",                                 // IDS_AX_ROLE_MENU_ITEM 1018939186200882850
	"navigation":    "navigazione",                                  // IDS_AX_ROLE_NAVIGATIONAL_LINK 9048119486235211610
	"note":          "nota",                                         // IDS_AX_ROLE_NOTE 3086746722712840547
	"progressbar":   "indicatore di avanzamento",                    // IDS_AX_ROLE_PROGRESS_INDICATOR 5034860022980953847
	"radio":         "pulsante di opzione",                          // IDS_AX_ROLE_RADIO 8461852803063341183
	"radiogroup":    "gruppo pulsanti di opzione",                   // IDS_AX_ROLE_RADIO_GROUP 2896972712917208084
	"region":        "regione",                                      // IDS_AX_ROLE_REGION 1589122976691792535
	"rowheader":     "intestazione di riga",                         // IDS_AX_ROLE_ROW_HEADER 512758898067543763
	"scrollbar":     "barra di scorrimento",                         // IDS_AX_ROLE_SCROLL_BAR 3960700977367013758
	"search":        "ricerca",                                      // IDS_AX_ROLE_SEARCH 479989351350248267
	"searchbox":     "campo di testo della ricerca",                 // IDS_AX_ROLE_SEARCH_BOX, not Windows, 8053789581856978548
	"separator":     "barra di divisione",                           // IDS_AX_ROLE_SPLITTER 7891486169920085145
	"slider":        "cursore",                                      // IDS_AX_ROLE_SLIDER 1206693055195146388
	"spinbutton":    "stepper",                                      // IDS_AX_ROLE_SPIN_BUTTON, macOS, 6692633176391053278
	"status":        "stato",                                        // IDS_AX_ROLE_STATUS 1930711995431081526
	"suggestion":    "suggerimento",                                 // IDS_AX_ROLE_SUGGESTION 7034405885550056553
	"switch":        "strumento per il passaggio ad altri elementi", // IDS_AX_ROLE_SWITCH 3706100364254443312
	"tab":           "Tab",                                          // IDS_AX_ROLE_TAB 7491962110804786152
	"table":         "tabella",                                      // IDS_AX_ROLE_TABLE 3078740164268491126
	"tabpanel":      "riquadro a schede",                            // IDS_AX_ROLE_TAB_PANEL 4757246831282535685
	"term":          "termine",                                      // IDS_AX_ROLE_DESCRIPTION_TERM 3808586225841795776
	"timer":         "timer",                                        // IDS_AX_ROLE_TIMER 3175736971608411871
	"toolbar":       "barra degli strumenti",                        // IDS_AX_ROLE_TOOLBAR 8433900881053900389
	"tooltip":       "descrizione comando",                          // IDS_AX_ROLE_TOOLTIP 6755330956360078551
	"treegrid":      "griglia ad albero",                            // IDS_AX_ROLE_TREE_GRID 1821985195704844674
	"sectionheader": "intestazione della sezione",                   // IDS_AX_ROLE_SECTIONHEADER 7244618938296408319
	"sectionfooter": "piè di pagina della sezione",                  // IDS_AX_ROLE_SECTIONFOOTER 2305998414066445040
	// WAI-ARIA Graphics.
	"graphics-document": "documento grafico", // IDS_AX_ROLE_GRAPHICS_DOCUMENT 7661956066982048809
	"graphics-object":   "oggetto grafico",   // IDS_AX_ROLE_GRAPHICS_OBJECT 2657045182931379222
	"graphics-symbol":   "simbolo grafico",   // IDS_AX_ROLE_GRAPHICS_SYMBOL 8550857728288566671
	// DPUB-ARIA: IDS_AX_ROLE_DOC_*.
	"doc-abstract":        "abstract",                  // 5631759159893697722
	"doc-acknowledgments": "riconoscimenti",            // 6453774872122745852
	"doc-afterword":       "postfazione",               // 6166809985690652833
	"doc-appendix":        "appendice",                 // 4668956016107839909
	"doc-backlink":        "backlink",                  // 7529102961911894712
	"doc-biblioentry":     "voce bibliografica",        // 4912536737030637138
	"doc-bibliography":    "bibliografia",              // 6150588977291308318
	"doc-biblioref":       "riferimento bibliografico", // 6820615603175220800
	"doc-chapter":         "capitolo",                  // 8808573423886751634
	"doc-colophon":        "colophon",                  // 689129560213475294
	"doc-conclusion":      "conclusioni",               // 3920932319529768807
	"doc-cover":           "copertina",                 // 4742539557769756338
	"doc-credit":          "ringraziamento",            // 7353453495576941748
	"doc-credits":         "ringraziamenti",            // 1335095011850992622
	"doc-dedication":      "dedica",                    // 8474886197722836894
	"doc-endnote":         "nota finale",               // 1211441953136645838
	"doc-endnotes":        "note finali",               // 7405738980073107433
	"doc-epigraph":        "epigrafe",                  // 5093189678851173835
	"doc-epilogue":        "epilogo",                   // 5143125788380636750
	"doc-errata":          "errata corrige",            // 8531739829932800271
	"doc-example":         "esempio",                   // 1907737156431278478
	"doc-footnote":        "piè di pagina",             // 9168329111483466115
	"doc-foreword":        "premessa",                  // 4193965531860883258
	"doc-glossary":        "glossario",                 // 6213469881011901533
	"doc-glossref":        "riferimento glossario",     // 4446524499724042288
	"doc-index":           "indice",                    // 7681220483256441252
	"doc-introduction":    "introduzione",              // 576709008726043716
	"doc-noteref":         "riferimento note",          // 8105797009065549151
	"doc-notice":          "informativa",               // 8057695513531652401
	"doc-pagebreak":       "interruzione di pagina",    // 2311842470354187719
	"doc-pagefooter":      "piè di pagina",             // 1823704031293214298
	"doc-pageheader":      "intestazione della pagina", // 4293574643247337246
	"doc-pagelist":        "elenco pagine",             // 2158401438286456825
	"doc-part":            "parte",                     // 8415319359811155763
	"doc-preface":         "prefazione",                // 7139483182332611405
	"doc-prologue":        "prologo",                   // 3944740393230681990
	"doc-pullquote":       "citazione",                 // 1650423536718072820
	"doc-qna":             "Domande e risposte",        // 4384583879834880242
	"doc-subtitle":        "sottotitolo",               // 862370744433916922
	"doc-tip":             "suggerimento",              // 7647456547678091388
	"doc-toc":             "sommario",                  // 860475260694818407
}

// voItalianChromeRoleWords are Chromium's Italian words for voChromeRoleWords'
// internal roles it supplies; a colour or time input (AppKit's) and an
// <iframe>, <embed> or <object> (TetraLogical's "frame") keep English.
var voItalianChromeRoleWords = map[string]string{
	"SvgRoot":         "immagine",              // IDS_AX_ROLE_GRAPHIC 4151657705144244502
	"Date":            "selettore di data",     // IDS_AX_ROLE_DATE 5516424706154626233
	"DescriptionList": "elenco di definizioni", // IDS_AX_ROLE_DESCRIPTION_LIST 8583702881314752957
	"MathMLMath":      "elemento matematico",   // IDS_AX_ROLE_MATH 9108370397979208512
}

// italianWording is LanguageIt's wording: Chromium's Italian words over the
// English ones (the comment at the top of this file).
func italianWording() wording {
	return wording{
		roles: withRoles(roleWords, voItalianRoleWords),
		// VoiceOver's own state words: English, low confidence.
		checked: "checked", unchecked: "unchecked",
		menuChecked: voSelectMenuWords.checkmark[LanguageIt],
		chromeRoles: withRoles(voChromeRoleWords, voItalianChromeRoleWords),
		textFields: map[string]string{
			"email": "email",    // IDS_AX_ROLE_EMAIL 901834265349196618
			"tel":   "telefono", // IDS_AX_ROLE_TELEPHONE 4160057747563657758
			"url":   "url",      // IDS_AX_ROLE_URL 6281763101136022427
		},
		dateTimes: map[string]string{
			"datetime-local": "selettore di data e ora locali", // IDS_AX_ROLE_DATE_TIME_LOCAL 8208673686607688524
			"week":           "selettore della settimana",      // IDS_AX_ROLE_WEEK 3670698553867754311
			"month":          "selettore del mese",             // IDS_AX_ROLE_MONTH 6696580792574109116
			"":               "selettore di data e ora",        // IDS_AX_ROLE_DATE_TIME 2335594187091864976
		},
		// IDS_AX_ROLE_HEADING_WITH_LEVEL 3557673793733683882, "intestazione <ph
		// name="HEADING_LEVEL" />". Low confidence, as for German, French and
		// Spanish: on the Mac VoiceOver adds the level to IDS_AX_ROLE_HEADING
		// ("intestazione") in its own words, which Apple doesn't publish;
		// Chromium's own Italian is used instead.
		headingLevel: "intestazione %d",
		toggleButton: "pulsante di attivazione o disattivazione", // IDS_AX_ROLE_TOGGLE_BUTTON 10623998915015855
		// IDS_AX_ROLE_POP_UP_BUTTON 2759744352195237655, a <select>'s; a
		// button with a popup is taken to say it too, low confidence.
		popUpButton: "pulsante popup",
		// IDS_AX_ROLE_WEB_AREA 7740050170769002709. Low confidence, as for
		// German, French and Spanish: English VoiceOver says its own "web
		// content" here, and its own Italian word isn't published.
		webArea: "Contenuti HTML",
		// ui/strings/translations/auto_image_annotation_strings_it.xtb, as
		// for German, French and Spanish; the role is the .grd's non-Windows
		// "Unlabeled image" string.
		unlabeledImage: struct{ prompt, role string }{
			prompt: "Per accedere alle descrizioni mancanti delle immagini, apri il menu contestuale.", // IDS_AX_IMAGE_ELIGIBLE_FOR_ANNOTATION 7745230546936012372
			role:   "immagine senza etichetta",                                                         // IDS_AX_UNLABELED_IMAGE_ROLE_DESCRIPTION 3685101356851116974
		},
		heard: map[string]string{
			"status": "stato", // IDS_AX_ROLE_STATUS 1930711995431081526
			"audio":  "audio", // IDS_AX_ROLE_AUDIO 2723001399770238859
		},
	}
}
