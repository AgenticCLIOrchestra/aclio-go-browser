package preset

// VoiceOver in Spanish (LanguageEs), as on a Mac whose system language is
// Spanish, with Chrome. Built as French is (voiceover_fr.go, and German's
// voiceover_de.go, whose comment says where each word comes from).
//
// Chrome hands VoiceOver its own role descriptions (accessibilityRoleDescription
// in ui/accessibility/platform/ax_platform_node_cocoa.mm): the IDS_AX_ROLE_*
// strings of ui/strings/ax_strings.grd, and IDS_AX_ROLE_WEB_AREA for the page
// itself. Their Spanish is Chromium's
// ui/strings/translations/ax_strings_es.xtb (BSD-licensed), keyed by the same
// grit fingerprint ids as French's, given with each word below. High
// confidence that these are the words Chrome hands VoiceOver; Chromium's
// translations are kept as they are, oddities included ("cifra" for a
// figure, "tabulador" for a tab, "buscar" for a search landmark, "destacado"
// for a mark, "Preguntas" for a Q&A section, the capital in "Cuadro de
// diálogo de alerta", the English "banner", "feed" and "marquee", "epílogo"
// for both an afterword and an epilogue, "prefacio" for both a foreword and a
// preface, "índice" for both an index and a table of contents).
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
// Spanish text in its own.

// voSpanishRoleWords are Chromium's Spanish role descriptions for roleWords'
// roles (ax_strings_es.xtb, by message id); a role not here keeps
// roleWords' English word, one AppKit or VoiceOver supplies.
var voSpanishRoleWords = map[string]string{
	"alert":         "alerta",                         // IDS_AX_ROLE_ALERT 9138385573473225930
	"alertdialog":   "Cuadro de diálogo de alerta",    // IDS_AX_ROLE_ALERT_DIALOG 1838681052457320736
	"application":   "aplicación",                     // IDS_AX_ROLE_APPLICATION 3924558731517983934
	"article":       "artículo",                       // IDS_AX_ROLE_ARTICLE 1342835525016946179
	"banner":        "banner",                         // IDS_AX_ROLE_BANNER 1359897965706325498
	"button":        "botón",                          // IDS_AX_ROLE_BUTTON 5643186887447432888
	"checkbox":      "casilla de verificación",        // IDS_AX_ROLE_CHECK_BOX 2291999235780842123
	"columnheader":  "encabezado de columna",          // IDS_AX_ROLE_COLUMN_HEADER 727747134524199931
	"comment":       "comentario",                     // IDS_AX_ROLE_COMMENT 492244087561876220
	"complementary": "complementario",                 // IDS_AX_ROLE_COMPLEMENTARY 1188858454923323853
	"contentinfo":   "información sobre el contenido", // IDS_AX_ROLE_CONTENT_INFO 7214187073215825913
	"definition":    "definición",                     // IDS_AX_ROLE_DEFINITION 3486220673238053218
	"deletion":      "eliminación",                    // IDS_AX_ROLE_CONTENT_DELETION 190587075670221089
	"dialog":        "cuadro de diálogo",              // IDS_AX_ROLE_DIALOG 1281252709823657822
	"document":      "documento",                      // IDS_AX_ROLE_DOCUMENT 9062295712474918030
	"feed":          "feed",                           // IDS_AX_ROLE_FEED 663493177488814956
	"figure":        "cifra",                          // IDS_AX_ROLE_FIGURE 5406322316791861025
	"form":          "formulario",                     // IDS_AX_ROLE_FORM 4597532268155981612
	"grid":          "tabla",                          // IDS_AX_ROLE_TABLE 3078740164268491126
	// IDS_AX_ROLE_HEADING 8597182159515967513, the word for a heading with no
	// level; a heading with one is headingLevel.
	"heading":       "encabezado",
	"insertion":     "inserción",                // IDS_AX_ROLE_CONTENT_INSERTION 6981594929165378967
	"link":          "enlace",                   // IDS_AX_ROLE_LINK 3040011195152428237
	"listbox":       "cuadro de lista",          // IDS_AX_ROLE_LIST_BOX 6023896073578205740
	"log":           "registro",                 // IDS_AX_ROLE_LOG 6637586476836377253
	"main":          "principal",                // IDS_AX_ROLE_MAIN_CONTENT 8851136666856101339
	"mark":          "destacado",                // IDS_AX_ROLE_MARK 5608153257855394627
	"marquee":       "marquee",                  // IDS_AX_ROLE_MARQUEE 1206619573307042055
	"math":          "expresión matemática",     // IDS_AX_ROLE_MATH 9108370397979208512
	"menu":          "menú",                     // IDS_AX_ROLE_MENU 966787709310836684
	"menubar":       "barra de menús",           // IDS_AX_ROLE_MENU_BAR 4248100235867064564
	"menuitem":      "elemento de menú",         // IDS_AX_ROLE_MENU_ITEM 1018939186200882850
	"navigation":    "navegación",               // IDS_AX_ROLE_NAVIGATIONAL_LINK 9048119486235211610
	"note":          "nota",                     // IDS_AX_ROLE_NOTE 3086746722712840547
	"progressbar":   "indicador de progreso",    // IDS_AX_ROLE_PROGRESS_INDICATOR 5034860022980953847
	"radio":         "botón de selección",       // IDS_AX_ROLE_RADIO 8461852803063341183
	"radiogroup":    "grupo de selección",       // IDS_AX_ROLE_RADIO_GROUP 2896972712917208084
	"region":        "región",                   // IDS_AX_ROLE_REGION 1589122976691792535
	"rowheader":     "encabezado de fila",       // IDS_AX_ROLE_ROW_HEADER 512758898067543763
	"scrollbar":     "barra de desplazamiento",  // IDS_AX_ROLE_SCROLL_BAR 3960700977367013758
	"search":        "buscar",                   // IDS_AX_ROLE_SEARCH 479989351350248267
	"searchbox":     "campo para buscar texto",  // IDS_AX_ROLE_SEARCH_BOX, not Windows, 8053789581856978548
	"separator":     "divisor",                  // IDS_AX_ROLE_SPLITTER 7891486169920085145
	"slider":        "control deslizante",       // IDS_AX_ROLE_SLIDER 1206693055195146388
	"spinbutton":    "secuenciador",             // IDS_AX_ROLE_SPIN_BUTTON, macOS, 6692633176391053278
	"status":        "estado",                   // IDS_AX_ROLE_STATUS 1930711995431081526
	"suggestion":    "sugerencia",               // IDS_AX_ROLE_SUGGESTION 7034405885550056553
	"switch":        "interruptor",              // IDS_AX_ROLE_SWITCH 3706100364254443312
	"tab":           "tabulador",                // IDS_AX_ROLE_TAB 7491962110804786152
	"table":         "tabla",                    // IDS_AX_ROLE_TABLE 3078740164268491126
	"tabpanel":      "panel de pestaña",         // IDS_AX_ROLE_TAB_PANEL 4757246831282535685
	"term":          "término",                  // IDS_AX_ROLE_DESCRIPTION_TERM 3808586225841795776
	"timer":         "temporizador",             // IDS_AX_ROLE_TIMER 3175736971608411871
	"toolbar":       "barra de herramientas",    // IDS_AX_ROLE_TOOLBAR 8433900881053900389
	"tooltip":       "descripción emergente",    // IDS_AX_ROLE_TOOLTIP 6755330956360078551
	"treegrid":      "cuadrícula de árbol",      // IDS_AX_ROLE_TREE_GRID 1821985195704844674
	"sectionheader": "encabezado de sección",    // IDS_AX_ROLE_SECTIONHEADER 7244618938296408319
	"sectionfooter": "pie de página de sección", // IDS_AX_ROLE_SECTIONFOOTER 2305998414066445040
	// WAI-ARIA Graphics.
	"graphics-document": "documento gráfico", // IDS_AX_ROLE_GRAPHICS_DOCUMENT 7661956066982048809
	"graphics-object":   "objeto gráfico",    // IDS_AX_ROLE_GRAPHICS_OBJECT 2657045182931379222
	"graphics-symbol":   "símbolo gráfico",   // IDS_AX_ROLE_GRAPHICS_SYMBOL 8550857728288566671
	// DPUB-ARIA: IDS_AX_ROLE_DOC_*.
	"doc-abstract":        "resumen",                  // 5631759159893697722
	"doc-acknowledgments": "agradecimientos",          // 6453774872122745852
	"doc-afterword":       "epílogo",                  // 6166809985690652833
	"doc-appendix":        "apéndice",                 // 4668956016107839909
	"doc-backlink":        "enlace de retroceso",      // 7529102961911894712
	"doc-biblioentry":     "entrada bibliográfica",    // 4912536737030637138
	"doc-bibliography":    "bibliografía",             // 6150588977291308318
	"doc-biblioref":       "referencia bibliográfica", // 6820615603175220800
	"doc-chapter":         "capítulo",                 // 8808573423886751634
	"doc-colophon":        "colofón",                  // 689129560213475294
	"doc-conclusion":      "conclusión",               // 3920932319529768807
	"doc-cover":           "portada",                  // 4742539557769756338
	"doc-credit":          "crédito",                  // 7353453495576941748
	"doc-credits":         "créditos",                 // 1335095011850992622
	"doc-dedication":      "dedicatoria",              // 8474886197722836894
	"doc-endnote":         "nota final",               // 1211441953136645838
	"doc-endnotes":        "notas finales",            // 7405738980073107433
	"doc-epigraph":        "epígrafe",                 // 5093189678851173835
	"doc-epilogue":        "epílogo",                  // 5143125788380636750
	"doc-errata":          "errata",                   // 8531739829932800271
	"doc-example":         "ejemplo",                  // 1907737156431278478
	"doc-footnote":        "nota al pie",              // 9168329111483466115
	"doc-foreword":        "prefacio",                 // 4193965531860883258
	"doc-glossary":        "glosario",                 // 6213469881011901533
	"doc-glossref":        "referencia de glosario",   // 4446524499724042288
	"doc-index":           "índice",                   // 7681220483256441252
	"doc-introduction":    "introducción",             // 576709008726043716
	"doc-noteref":         "referencia de nota",       // 8105797009065549151
	"doc-notice":          "aviso",                    // 8057695513531652401
	"doc-pagebreak":       "salto de página",          // 2311842470354187719
	"doc-pagefooter":      "pie de página",            // 1823704031293214298
	"doc-pageheader":      "cabecera de página",       // 4293574643247337246
	"doc-pagelist":        "lista de páginas",         // 2158401438286456825
	"doc-part":            "parte",                    // 8415319359811155763
	"doc-preface":         "prefacio",                 // 7139483182332611405
	"doc-prologue":        "prólogo",                  // 3944740393230681990
	"doc-pullquote":       "cita",                     // 1650423536718072820
	"doc-qna":             "Preguntas",                // 4384583879834880242
	"doc-subtitle":        "subtítulo",                // 862370744433916922
	"doc-tip":             "consejo",                  // 7647456547678091388
	"doc-toc":             "índice",                   // 860475260694818407
}

// voSpanishChromeRoleWords are Chromium's Spanish words for voChromeRoleWords'
// internal roles it supplies; a colour or time input (AppKit's) and an
// <iframe>, <embed> or <object> (TetraLogical's "frame") keep English.
var voSpanishChromeRoleWords = map[string]string{
	"SvgRoot":         "gráfico",               // IDS_AX_ROLE_GRAPHIC 4151657705144244502
	"Date":            "selector de fecha",     // IDS_AX_ROLE_DATE 5516424706154626233
	"DescriptionList": "lista de definiciones", // IDS_AX_ROLE_DESCRIPTION_LIST 8583702881314752957
	"MathMLMath":      "expresión matemática",  // IDS_AX_ROLE_MATH 9108370397979208512
}

// spanishWording is LanguageEs's wording: Chromium's Spanish words over the
// English ones (the comment at the top of this file).
func spanishWording() wording {
	return wording{
		roles: withRoles(roleWords, voSpanishRoleWords),
		// VoiceOver's own state words: English, low confidence.
		checked: "checked", unchecked: "unchecked",
		menuChecked: voSelectMenuWords.checkmark[LanguageEs],
		chromeRoles: withRoles(voChromeRoleWords, voSpanishChromeRoleWords),
		textFields: map[string]string{
			"email": "correo electrónico", // IDS_AX_ROLE_EMAIL 901834265349196618
			"tel":   "teléfono",           // IDS_AX_ROLE_TELEPHONE 4160057747563657758
			"url":   "URL",                // IDS_AX_ROLE_URL 6281763101136022427
		},
		dateTimes: map[string]string{
			"datetime-local": "selector de fecha y hora locales", // IDS_AX_ROLE_DATE_TIME_LOCAL 8208673686607688524
			"week":           "selector de semana",               // IDS_AX_ROLE_WEEK 3670698553867754311
			"month":          "selector de mes",                  // IDS_AX_ROLE_MONTH 6696580792574109116
			"":               "selector de fecha y hora",         // IDS_AX_ROLE_DATE_TIME 2335594187091864976
		},
		// IDS_AX_ROLE_HEADING_WITH_LEVEL 3557673793733683882, "encabezado <ph
		// name="HEADING_LEVEL" />". Low confidence, as for German and French:
		// on the Mac VoiceOver adds the level to IDS_AX_ROLE_HEADING
		// ("encabezado") in its own words, which Apple doesn't publish;
		// Chromium's own Spanish is used instead.
		headingLevel: "encabezado %d",
		toggleButton: "botón de activación", // IDS_AX_ROLE_TOGGLE_BUTTON 10623998915015855
		// IDS_AX_ROLE_POP_UP_BUTTON 2759744352195237655, a <select>'s; a
		// button with a popup is taken to say it too, low confidence.
		popUpButton: "botón emergente",
		// IDS_AX_ROLE_WEB_AREA 7740050170769002709. Low confidence, as for
		// German and French: English VoiceOver says its own "web content"
		// here, and its own Spanish word isn't published.
		webArea: "Contenido HTML",
		// ui/strings/translations/auto_image_annotation_strings_es.xtb, as for
		// German and French; the role is the .grd's non-Windows "Unlabeled
		// image" string.
		unlabeledImage: struct{ prompt, role string }{
			prompt: "Para obtener las descripciones de las imágenes, abre el menú contextual.", // IDS_AX_IMAGE_ELIGIBLE_FOR_ANNOTATION 7745230546936012372
			role:   "Imagen sin descripción",                                                   // IDS_AX_UNLABELED_IMAGE_ROLE_DESCRIPTION 3685101356851116974
		},
		heard: map[string]string{
			"status": "estado", // IDS_AX_ROLE_STATUS 1930711995431081526
			"audio":  "audio",  // IDS_AX_ROLE_AUDIO 2723001399770238859
		},
	}
}
