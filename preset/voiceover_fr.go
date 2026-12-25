package preset

// VoiceOver in French (LanguageFr), as on a Mac whose system language is
// French, with Chrome. Built as German is (voiceover_de.go, whose comment
// says where each word comes from).
//
// Chrome hands VoiceOver its own role descriptions (accessibilityRoleDescription
// in ui/accessibility/platform/ax_platform_node_cocoa.mm): the IDS_AX_ROLE_*
// strings of ui/strings/ax_strings.grd, and IDS_AX_ROLE_WEB_AREA for the page
// itself. Their French is Chromium's
// ui/strings/translations/ax_strings_fr.xtb (BSD-licensed), keyed by the same
// grit fingerprint ids as German's, given with each word below. High
// confidence that these are the words Chrome hands VoiceOver; Chromium's
// translations are kept as they are, oddities included ("en-tête" for a
// heading, "nombre" for a figure, "mettre en surbrillance" for a mark,
// "rechercher" for a search landmark, "tabulation" for a tab, "curseur" for
// both a slider and a spin button, the capital in "Lien", the period in
// "math.", the English "marquee").
//
// Everything else stays English, with low confidence, for the reasons and
// in the places German's comment gives: the roles AppKit names ("edit text",
// "outline", "tab group", "level indicator", "image", …), TetraLogical's
// recordings of English VoiceOver (voHeardWords but "status" and "audio"),
// and VoiceOver's own words: its states, popup words, counts and positions,
// voSelectMenuWords, voWords in the session and its hints.
//
// The language's voice (Detect Languages, session/volanguage.go) follows
// it: English text is read in VoiceOver's English voice, "(voice: English)",
// French text in its own.

// voFrenchRoleWords are Chromium's French role descriptions for roleWords'
// roles (ax_strings_fr.xtb, by message id); a role not here keeps
// roleWords' English word, one AppKit or VoiceOver supplies.
var voFrenchRoleWords = map[string]string{
	"alert":         "alerte",                      // IDS_AX_ROLE_ALERT 9138385573473225930
	"alertdialog":   "boîte de dialogue d'alerte",  // IDS_AX_ROLE_ALERT_DIALOG 1838681052457320736
	"application":   "application",                 // IDS_AX_ROLE_APPLICATION 3924558731517983934
	"article":       "article",                     // IDS_AX_ROLE_ARTICLE 1342835525016946179
	"banner":        "bannière",                    // IDS_AX_ROLE_BANNER 1359897965706325498
	"button":        "bouton",                      // IDS_AX_ROLE_BUTTON 5643186887447432888
	"checkbox":      "case à cocher",               // IDS_AX_ROLE_CHECK_BOX 2291999235780842123
	"columnheader":  "en-tête de colonne",          // IDS_AX_ROLE_COLUMN_HEADER 727747134524199931
	"comment":       "commentaire",                 // IDS_AX_ROLE_COMMENT 492244087561876220
	"complementary": "complémentaire",              // IDS_AX_ROLE_COMPLEMENTARY 1188858454923323853
	"contentinfo":   "informations sur le contenu", // IDS_AX_ROLE_CONTENT_INFO 7214187073215825913
	"definition":    "définition",                  // IDS_AX_ROLE_DEFINITION 3486220673238053218
	"deletion":      "suppression",                 // IDS_AX_ROLE_CONTENT_DELETION 190587075670221089
	"dialog":        "boîte de dialogue",           // IDS_AX_ROLE_DIALOG 1281252709823657822
	"document":      "document",                    // IDS_AX_ROLE_DOCUMENT 9062295712474918030
	"feed":          "flux",                        // IDS_AX_ROLE_FEED 663493177488814956
	"figure":        "nombre",                      // IDS_AX_ROLE_FIGURE 5406322316791861025
	"form":          "formulaire",                  // IDS_AX_ROLE_FORM 4597532268155981612
	"grid":          "tableau",                     // IDS_AX_ROLE_TABLE 3078740164268491126
	// IDS_AX_ROLE_HEADING 8597182159515967513, the word for a heading with no
	// level; a heading with one is headingLevel.
	"heading":       "en-tête",
	"insertion":     "insertion",                   // IDS_AX_ROLE_CONTENT_INSERTION 6981594929165378967
	"link":          "Lien",                        // IDS_AX_ROLE_LINK 3040011195152428237
	"listbox":       "zone de liste",               // IDS_AX_ROLE_LIST_BOX 6023896073578205740
	"log":           "journal",                     // IDS_AX_ROLE_LOG 6637586476836377253
	"main":          "principal",                   // IDS_AX_ROLE_MAIN_CONTENT 8851136666856101339
	"mark":          "mettre en surbrillance",      // IDS_AX_ROLE_MARK 5608153257855394627
	"marquee":       "marquee",                     // IDS_AX_ROLE_MARQUEE 1206619573307042055
	"math":          "math.",                       // IDS_AX_ROLE_MATH 9108370397979208512
	"menu":          "menu",                        // IDS_AX_ROLE_MENU 966787709310836684
	"menubar":       "barre de menu",               // IDS_AX_ROLE_MENU_BAR 4248100235867064564
	"menuitem":      "élément de menu",             // IDS_AX_ROLE_MENU_ITEM 1018939186200882850
	"navigation":    "navigation",                  // IDS_AX_ROLE_NAVIGATIONAL_LINK 9048119486235211610
	"note":          "remarque",                    // IDS_AX_ROLE_NOTE 3086746722712840547
	"progressbar":   "indicateur de progression",   // IDS_AX_ROLE_PROGRESS_INDICATOR 5034860022980953847
	"radio":         "case d'option",               // IDS_AX_ROLE_RADIO 8461852803063341183
	"radiogroup":    "groupe de cases d'option",    // IDS_AX_ROLE_RADIO_GROUP 2896972712917208084
	"region":        "région",                      // IDS_AX_ROLE_REGION 1589122976691792535
	"rowheader":     "en-tête de ligne",            // IDS_AX_ROLE_ROW_HEADER 512758898067543763
	"scrollbar":     "barre de défilement",         // IDS_AX_ROLE_SCROLL_BAR 3960700977367013758
	"search":        "rechercher",                  // IDS_AX_ROLE_SEARCH 479989351350248267
	"searchbox":     "champ de recherche de texte", // IDS_AX_ROLE_SEARCH_BOX, not Windows, 8053789581856978548
	"separator":     "séparateur",                  // IDS_AX_ROLE_SPLITTER 7891486169920085145
	"slider":        "curseur",                     // IDS_AX_ROLE_SLIDER 1206693055195146388
	"spinbutton":    "curseur",                     // IDS_AX_ROLE_SPIN_BUTTON, macOS, 6692633176391053278
	"status":        "état",                        // IDS_AX_ROLE_STATUS 1930711995431081526
	"suggestion":    "suggestion",                  // IDS_AX_ROLE_SUGGESTION 7034405885550056553
	"switch":        "interrupteur",                // IDS_AX_ROLE_SWITCH 3706100364254443312
	"tab":           "tabulation",                  // IDS_AX_ROLE_TAB 7491962110804786152
	"table":         "tableau",                     // IDS_AX_ROLE_TABLE 3078740164268491126
	"tabpanel":      "panneau des onglets",         // IDS_AX_ROLE_TAB_PANEL 4757246831282535685
	"term":          "terme",                       // IDS_AX_ROLE_DESCRIPTION_TERM 3808586225841795776
	"timer":         "minuteur",                    // IDS_AX_ROLE_TIMER 3175736971608411871
	"toolbar":       "barre d'outils",              // IDS_AX_ROLE_TOOLBAR 8433900881053900389
	"tooltip":       "info-bulle",                  // IDS_AX_ROLE_TOOLTIP 6755330956360078551
	"treegrid":      "arborescence",                // IDS_AX_ROLE_TREE_GRID 1821985195704844674
	"sectionheader": "en-tête de section",          // IDS_AX_ROLE_SECTIONHEADER 7244618938296408319
	"sectionfooter": "pied de page de section",     // IDS_AX_ROLE_SECTIONFOOTER 2305998414066445040
	// WAI-ARIA Graphics.
	"graphics-document": "document graphique", // IDS_AX_ROLE_GRAPHICS_DOCUMENT 7661956066982048809
	"graphics-object":   "objet graphique",    // IDS_AX_ROLE_GRAPHICS_OBJECT 2657045182931379222
	"graphics-symbol":   "symbole graphique",  // IDS_AX_ROLE_GRAPHICS_SYMBOL 8550857728288566671
	// DPUB-ARIA: IDS_AX_ROLE_DOC_*.
	"doc-abstract":        "résumé",                    // 5631759159893697722
	"doc-acknowledgments": "remerciements",             // 6453774872122745852
	"doc-afterword":       "postface",                  // 6166809985690652833
	"doc-appendix":        "annexe",                    // 4668956016107839909
	"doc-backlink":        "lien entrant",              // 7529102961911894712
	"doc-biblioentry":     "entrée bibliographique",    // 4912536737030637138
	"doc-bibliography":    "bibliographie",             // 6150588977291308318
	"doc-biblioref":       "référence bibliographique", // 6820615603175220800
	"doc-chapter":         "chapitre",                  // 8808573423886751634
	"doc-colophon":        "achevé d'imprimer",         // 689129560213475294
	"doc-conclusion":      "conclusion",                // 3920932319529768807
	"doc-cover":           "couverture",                // 4742539557769756338
	"doc-credit":          "crédit",                    // 7353453495576941748
	"doc-credits":         "crédits",                   // 1335095011850992622
	"doc-dedication":      "dédicace",                  // 8474886197722836894
	"doc-endnote":         "note de fin",               // 1211441953136645838
	"doc-endnotes":        "notes de fin",              // 7405738980073107433
	"doc-epigraph":        "épigraphe",                 // 5093189678851173835
	"doc-epilogue":        "épilogue",                  // 5143125788380636750
	"doc-errata":          "errata",                    // 8531739829932800271
	"doc-example":         "exemple",                   // 1907737156431278478
	"doc-footnote":        "note de bas de page",       // 9168329111483466115
	"doc-foreword":        "avant-propos",              // 4193965531860883258
	"doc-glossary":        "glossaire",                 // 6213469881011901533
	"doc-glossref":        "référence de glossaire",    // 4446524499724042288
	"doc-index":           "index",                     // 7681220483256441252
	"doc-introduction":    "introduction",              // 576709008726043716
	"doc-noteref":         "référence de note",         // 8105797009065549151
	"doc-notice":          "notification",              // 8057695513531652401
	"doc-pagebreak":       "saut de page",              // 2311842470354187719
	"doc-pagefooter":      "pied de page",              // 1823704031293214298
	"doc-pageheader":      "en-tête de page",           // 4293574643247337246
	"doc-pagelist":        "liste des pages",           // 2158401438286456825
	"doc-part":            "partie",                    // 8415319359811155763
	"doc-preface":         "préface",                   // 7139483182332611405
	"doc-prologue":        "prologue",                  // 3944740393230681990
	"doc-pullquote":       "témoignage",                // 1650423536718072820
	"doc-qna":             "Questions/Réponses",        // 4384583879834880242
	"doc-subtitle":        "sous-titre",                // 862370744433916922
	"doc-tip":             "conseil",                   // 7647456547678091388
	"doc-toc":             "sommaire",                  // 860475260694818407
}

// voFrenchChromeRoleWords are Chromium's French words for voChromeRoleWords'
// internal roles it supplies; a colour or time input (AppKit's) and an
// <iframe>, <embed> or <object> (TetraLogical's "frame") keep English.
var voFrenchChromeRoleWords = map[string]string{
	"SvgRoot":         "élément graphique",    // IDS_AX_ROLE_GRAPHIC 4151657705144244502
	"Date":            "sélecteur de date",    // IDS_AX_ROLE_DATE 5516424706154626233
	"DescriptionList": "liste de définitions", // IDS_AX_ROLE_DESCRIPTION_LIST 8583702881314752957
	"MathMLMath":      "math.",                // IDS_AX_ROLE_MATH 9108370397979208512
}

// frenchWording is LanguageFr's wording: Chromium's French words over the
// English ones (the comment at the top of this file).
func frenchWording() wording {
	return wording{
		roles: withRoles(roleWords, voFrenchRoleWords),
		// VoiceOver's own state words: English, low confidence.
		checked: "checked", unchecked: "unchecked",
		menuChecked: voSelectMenuWords.checkmark[LanguageFr],
		chromeRoles: withRoles(voChromeRoleWords, voFrenchChromeRoleWords),
		textFields: map[string]string{
			"email": "e-mail",    // IDS_AX_ROLE_EMAIL 901834265349196618
			"tel":   "téléphone", // IDS_AX_ROLE_TELEPHONE 4160057747563657758
			"url":   "URL",       // IDS_AX_ROLE_URL 6281763101136022427
		},
		dateTimes: map[string]string{
			"datetime-local": "sélecteur de date et d'heure locales", // IDS_AX_ROLE_DATE_TIME_LOCAL 8208673686607688524
			"week":           "sélecteur de semaine",                 // IDS_AX_ROLE_WEEK 3670698553867754311
			"month":          "sélecteur de mois",                    // IDS_AX_ROLE_MONTH 6696580792574109116
			"":               "sélecteur de date et d'heure",         // IDS_AX_ROLE_DATE_TIME 2335594187091864976
		},
		// IDS_AX_ROLE_HEADING_WITH_LEVEL 3557673793733683882, "titre <ph
		// name="HEADING_LEVEL"/>" (a no-break space before the level, spoken
		// as a space). Low confidence, as for German: on the Mac VoiceOver
		// adds the level to IDS_AX_ROLE_HEADING ("en-tête") in its own words,
		// which Apple doesn't publish; Chromium's own French is used instead.
		headingLevel: "titre %d",
		toggleButton: "bouton d'activation/de désactivation", // IDS_AX_ROLE_TOGGLE_BUTTON 10623998915015855
		// IDS_AX_ROLE_POP_UP_BUTTON 2759744352195237655, a <select>'s; a
		// button with a popup is taken to say it too, low confidence.
		popUpButton: "bouton pop-up",
		// IDS_AX_ROLE_WEB_AREA 7740050170769002709. Low confidence, as for
		// German's "HTML-Inhalte": English VoiceOver says its own "web
		// content" here, and its own French word isn't published.
		webArea: "Contenu HTML",
		// ui/strings/translations/auto_image_annotation_strings_fr.xtb, as for
		// German; the role is the .grd's non-Windows "Unlabeled image" string.
		unlabeledImage: struct{ prompt, role string }{
			prompt: "Pour obtenir les descriptions d'image manquantes, ouvrez le menu contextuel.", // IDS_AX_IMAGE_ELIGIBLE_FOR_ANNOTATION 7745230546936012372
			role:   "Image sans libellé",                                                           // IDS_AX_UNLABELED_IMAGE_ROLE_DESCRIPTION 3685101356851116974
		},
		heard: map[string]string{
			"status": "état",  // IDS_AX_ROLE_STATUS 1930711995431081526
			"audio":  "audio", // IDS_AX_ROLE_AUDIO 2723001399770238859
		},
	}
}
