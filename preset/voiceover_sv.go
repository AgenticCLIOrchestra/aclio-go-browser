package preset

// VoiceOver in Swedish (LanguageSv), as on a Mac whose system language is
// Swedish, with Chrome. Built as Spanish and the 0.449.0 languages are
// (voiceover_es.go, voiceover_ja.go, and German's voiceover_de.go, whose
// comment says where each word comes from).
//
// Chrome hands VoiceOver its own role descriptions (accessibilityRoleDescription
// in ui/accessibility/platform/ax_platform_node_cocoa.mm): the IDS_AX_ROLE_*
// strings of ui/strings/ax_strings.grd, and IDS_AX_ROLE_WEB_AREA for the page
// itself. Their Swedish is Chromium's
// ui/strings/translations/ax_strings_sv.xtb (BSD-licensed), keyed by the same
// grit fingerprint ids as Spanish's, given with each word below. High
// confidence that these are the words Chrome hands VoiceOver; Chromium's
// translations are kept as they are, oddities included
// (the English "banner", "abstract" and "timer", "anm" for a note, "matte"
// for math, "markör" for a marquee, "huvud" for main content, "markerat" for
// a mark, "tabb" for a tab but "flikpanel" for its panel, "bild" for an SVG
// graphic, "resultat" for a conclusion, "undertext" for a subtitle, the
// capital in "Frågor och svar").
//
// Everything else stays English, with low confidence, for the reasons and
// in the places German's comment gives: the roles AppKit names ("edit text",
// "outline", "tab group", "level indicator", "image", …), TetraLogical's
// recordings of English VoiceOver (voHeardWords but "status" and "audio"),
// and VoiceOver's own words: its states ("dimmed", "checked", …), popup
// words, counts and positions, voSelectMenuWords, voWords in the session and
// its hints, as Apple doesn't publish their Swedish.
//
// The language's voice (Detect Languages, session/volanguage.go) follows
// it: English text is read in VoiceOver's English voice, "(voice: English)",
// Swedish text in its own.

// voSwedishRoleWords are Chromium's Swedish role descriptions for roleWords'
// roles (ax_strings_sv.xtb, by message id); a role not here keeps
// roleWords' English word, one AppKit or VoiceOver supplies.
var voSwedishRoleWords = map[string]string{
	"alert":         "varning",              // IDS_AX_ROLE_ALERT 9138385573473225930
	"alertdialog":   "varningsruta",         // IDS_AX_ROLE_ALERT_DIALOG 1838681052457320736
	"application":   "program",              // IDS_AX_ROLE_APPLICATION 3924558731517983934
	"article":       "artikel",              // IDS_AX_ROLE_ARTICLE 1342835525016946179
	"banner":        "banner",               // IDS_AX_ROLE_BANNER 1359897965706325498
	"button":        "knapp",                // IDS_AX_ROLE_BUTTON 5643186887447432888
	"checkbox":      "kryssruta",            // IDS_AX_ROLE_CHECK_BOX 2291999235780842123
	"columnheader":  "kolumnrubrik",         // IDS_AX_ROLE_COLUMN_HEADER 727747134524199931
	"comment":       "kommentar",            // IDS_AX_ROLE_COMMENT 492244087561876220
	"complementary": "kompletterande",       // IDS_AX_ROLE_COMPLEMENTARY 1188858454923323853
	"contentinfo":   "innehållsinformation", // IDS_AX_ROLE_CONTENT_INFO 7214187073215825913
	"definition":    "definition",           // IDS_AX_ROLE_DEFINITION 3486220673238053218
	"deletion":      "borttagning",          // IDS_AX_ROLE_CONTENT_DELETION 190587075670221089
	"dialog":        "dialogruta",           // IDS_AX_ROLE_DIALOG 1281252709823657822
	"document":      "dokument",             // IDS_AX_ROLE_DOCUMENT 9062295712474918030
	"feed":          "flöde",                // IDS_AX_ROLE_FEED 663493177488814956
	"figure":        "figur",                // IDS_AX_ROLE_FIGURE 5406322316791861025
	"form":          "formulär",             // IDS_AX_ROLE_FORM 4597532268155981612
	"grid":          "tabell",               // IDS_AX_ROLE_TABLE 3078740164268491126
	// IDS_AX_ROLE_HEADING 8597182159515967513, the word for a heading with no
	// level; a heading with one is headingLevel.
	"heading":       "rubrik",
	"insertion":     "infogning",             // IDS_AX_ROLE_CONTENT_INSERTION 6981594929165378967
	"link":          "länk",                  // IDS_AX_ROLE_LINK 3040011195152428237
	"listbox":       "listruta",              // IDS_AX_ROLE_LIST_BOX 6023896073578205740
	"log":           "logg",                  // IDS_AX_ROLE_LOG 6637586476836377253
	"main":          "huvud",                 // IDS_AX_ROLE_MAIN_CONTENT 8851136666856101339
	"mark":          "markerat",              // IDS_AX_ROLE_MARK 5608153257855394627
	"marquee":       "markör",                // IDS_AX_ROLE_MARQUEE 1206619573307042055
	"math":          "matte",                 // IDS_AX_ROLE_MATH 9108370397979208512
	"menu":          "meny",                  // IDS_AX_ROLE_MENU 966787709310836684
	"menubar":       "menyfält",              // IDS_AX_ROLE_MENU_BAR 4248100235867064564
	"menuitem":      "menyalternativ",        // IDS_AX_ROLE_MENU_ITEM 1018939186200882850
	"navigation":    "navigering",            // IDS_AX_ROLE_NAVIGATIONAL_LINK 9048119486235211610
	"note":          "anm",                   // IDS_AX_ROLE_NOTE 3086746722712840547
	"progressbar":   "förloppsindikator",     // IDS_AX_ROLE_PROGRESS_INDICATOR 5034860022980953847
	"radio":         "alternativknapp",       // IDS_AX_ROLE_RADIO 8461852803063341183
	"radiogroup":    "alternativknappsgrupp", // IDS_AX_ROLE_RADIO_GROUP 2896972712917208084
	"region":        "område",                // IDS_AX_ROLE_REGION 1589122976691792535
	"rowheader":     "radrubrik",             // IDS_AX_ROLE_ROW_HEADER 512758898067543763
	"scrollbar":     "scrollningslist",       // IDS_AX_ROLE_SCROLL_BAR 3960700977367013758
	"search":        "sök",                   // IDS_AX_ROLE_SEARCH 479989351350248267
	"searchbox":     "fält för söktext",      // IDS_AX_ROLE_SEARCH_BOX, not Windows, 8053789581856978548
	"separator":     "delare",                // IDS_AX_ROLE_SPLITTER 7891486169920085145
	"slider":        "skjutreglage",          // IDS_AX_ROLE_SLIDER 1206693055195146388
	"spinbutton":    "knappreglage",          // IDS_AX_ROLE_SPIN_BUTTON, macOS, 6692633176391053278
	"status":        "status",                // IDS_AX_ROLE_STATUS 1930711995431081526
	"suggestion":    "förslag",               // IDS_AX_ROLE_SUGGESTION 7034405885550056553
	"switch":        "växel",                 // IDS_AX_ROLE_SWITCH 3706100364254443312
	"tab":           "tabb",                  // IDS_AX_ROLE_TAB 7491962110804786152
	"table":         "tabell",                // IDS_AX_ROLE_TABLE 3078740164268491126
	"tabpanel":      "flikpanel",             // IDS_AX_ROLE_TAB_PANEL 4757246831282535685
	"term":          "term",                  // IDS_AX_ROLE_DESCRIPTION_TERM 3808586225841795776
	"timer":         "timer",                 // IDS_AX_ROLE_TIMER 3175736971608411871
	"toolbar":       "verktygsfält",          // IDS_AX_ROLE_TOOLBAR 8433900881053900389
	"tooltip":       "beskrivning",           // IDS_AX_ROLE_TOOLTIP 6755330956360078551
	"treegrid":      "träddiagram",           // IDS_AX_ROLE_TREE_GRID 1821985195704844674
	"sectionheader": "avsnittsrubrik",        // IDS_AX_ROLE_SECTIONHEADER 7244618938296408319
	"sectionfooter": "avsnittets sidfot",     // IDS_AX_ROLE_SECTIONFOOTER 2305998414066445040
	// WAI-ARIA Graphics.
	"graphics-document": "grafiskt dokument", // IDS_AX_ROLE_GRAPHICS_DOCUMENT 7661956066982048809
	"graphics-object":   "grafiskt objekt",   // IDS_AX_ROLE_GRAPHICS_OBJECT 2657045182931379222
	"graphics-symbol":   "grafisk symbol",    // IDS_AX_ROLE_GRAPHICS_SYMBOL 8550857728288566671
	// DPUB-ARIA: IDS_AX_ROLE_DOC_*.
	"doc-abstract":        "abstract",                 // 5631759159893697722
	"doc-acknowledgments": "författarens tack",        // 6453774872122745852
	"doc-afterword":       "efterord",                 // 6166809985690652833
	"doc-appendix":        "bilaga",                   // 4668956016107839909
	"doc-backlink":        "bakåtlänk",                // 7529102961911894712
	"doc-biblioentry":     "bibliografipost",          // 4912536737030637138
	"doc-bibliography":    "bibliografi",              // 6150588977291308318
	"doc-biblioref":       "bibliografisk referens",   // 6820615603175220800
	"doc-chapter":         "kapitel",                  // 8808573423886751634
	"doc-colophon":        "kolofon",                  // 689129560213475294
	"doc-conclusion":      "resultat",                 // 3920932319529768807
	"doc-cover":           "omslag",                   // 4742539557769756338
	"doc-credit":          "erkännande",               // 7353453495576941748
	"doc-credits":         "medverkande",              // 1335095011850992622
	"doc-dedication":      "tillägnan",                // 8474886197722836894
	"doc-endnote":         "slutnot",                  // 1211441953136645838
	"doc-endnotes":        "slutnoter",                // 7405738980073107433
	"doc-epigraph":        "epigraf",                  // 5093189678851173835
	"doc-epilogue":        "epilog",                   // 5143125788380636750
	"doc-errata":          "errata",                   // 8531739829932800271
	"doc-example":         "exempel",                  // 1907737156431278478
	"doc-footnote":        "fotnot",                   // 9168329111483466115
	"doc-foreword":        "förord",                   // 4193965531860883258
	"doc-glossary":        "ordlista",                 // 6213469881011901533
	"doc-glossref":        "hänvisning till ordlista", // 4446524499724042288
	"doc-index":           "index",                    // 7681220483256441252
	"doc-introduction":    "inledning",                // 576709008726043716
	"doc-noteref":         "referensnot",              // 8105797009065549151
	"doc-notice":          "anmärkning",               // 8057695513531652401
	"doc-pagebreak":       "sidbrytning",              // 2311842470354187719
	"doc-pagefooter":      "sidfot",                   // 1823704031293214298
	"doc-pageheader":      "sidhuvud",                 // 4293574643247337246
	"doc-pagelist":        "sidlista",                 // 2158401438286456825
	"doc-part":            "del",                      // 8415319359811155763
	"doc-preface":         "företal",                  // 7139483182332611405
	"doc-prologue":        "prolog",                   // 3944740393230681990
	"doc-pullquote":       "utvalt citat",             // 1650423536718072820
	"doc-qna":             "Frågor och svar",          // 4384583879834880242
	"doc-subtitle":        "undertext",                // 862370744433916922
	"doc-tip":             "tips",                     // 7647456547678091388
	"doc-toc":             "innehållsförteckning",     // 860475260694818407
}

// voSwedishChromeRoleWords are Chromium's Swedish words for voChromeRoleWords'
// internal roles it supplies; a colour or time input (AppKit's) and an
// <iframe>, <embed> or <object> (TetraLogical's "frame") keep English.
var voSwedishChromeRoleWords = map[string]string{
	"SvgRoot":         "bild",             // IDS_AX_ROLE_GRAPHIC 4151657705144244502
	"Date":            "datumväljare",     // IDS_AX_ROLE_DATE 5516424706154626233
	"DescriptionList": "definitionslista", // IDS_AX_ROLE_DESCRIPTION_LIST 8583702881314752957
	"MathMLMath":      "matte",            // IDS_AX_ROLE_MATH 9108370397979208512
}

// swedishWording is LanguageSv's wording: Chromium's Swedish words over the
// English ones (the comment at the top of this file).
func swedishWording() wording {
	return wording{
		roles: withRoles(roleWords, voSwedishRoleWords),
		// VoiceOver's own state words: English, low confidence.
		checked: "checked", unchecked: "unchecked",
		menuChecked: voSelectMenuWords.checkmark[LanguageSv],
		chromeRoles: withRoles(voChromeRoleWords, voSwedishChromeRoleWords),
		textFields: map[string]string{
			"email": "e-post",     // IDS_AX_ROLE_EMAIL 901834265349196618
			"tel":   "telefon",    // IDS_AX_ROLE_TELEPHONE 4160057747563657758
			"url":   "webbadress", // IDS_AX_ROLE_URL 6281763101136022427
		},
		dateTimes: map[string]string{
			"datetime-local": "datum- och tidsväljare för lokal tid", // IDS_AX_ROLE_DATE_TIME_LOCAL 8208673686607688524
			"week":           "veckoväljare",                         // IDS_AX_ROLE_WEEK 3670698553867754311
			"month":          "månadsväljare",                        // IDS_AX_ROLE_MONTH 6696580792574109116
			"":               "datum- och tidsväljare",               // IDS_AX_ROLE_DATE_TIME 2335594187091864976
		},
		// IDS_AX_ROLE_HEADING_WITH_LEVEL 3557673793733683882, "rubrik <ph
		// name="HEADING_LEVEL" />". Low confidence, as for German, French and
		// Spanish: on the Mac VoiceOver adds the level to IDS_AX_ROLE_HEADING
		// ("rubrik") in its own words, which Apple doesn't publish;
		// Chromium's own Swedish is used instead.
		headingLevel: "rubrik %d",
		toggleButton: "växlingsknapp", // IDS_AX_ROLE_TOGGLE_BUTTON 10623998915015855
		// IDS_AX_ROLE_POP_UP_BUTTON 2759744352195237655, a <select>'s; a
		// button with a popup is taken to say it too, low confidence.
		popUpButton: "popup-knapp",
		// IDS_AX_ROLE_WEB_AREA 7740050170769002709. Low confidence, as for
		// German, French and Spanish: English VoiceOver says its own "web
		// content" here, and its own Swedish word isn't published.
		webArea: "HTML-innehåll",
		// ui/strings/translations/auto_image_annotation_strings_sv.xtb, as
		// for German, French and Spanish; the role is the .grd's non-Windows
		// "Unlabeled image" string.
		unlabeledImage: struct{ prompt, role string }{
			prompt: "Öppna snabbmenyn om du vill hämta en bildbeskrivning när en sådan saknas.", // IDS_AX_IMAGE_ELIGIBLE_FOR_ANNOTATION 7745230546936012372
			role:   "Bild utan etikett",                                                         // IDS_AX_UNLABELED_IMAGE_ROLE_DESCRIPTION 3685101356851116974
		},
		heard: map[string]string{
			"status": "status", // IDS_AX_ROLE_STATUS 1930711995431081526
			"audio":  "ljud",   // IDS_AX_ROLE_AUDIO 2723001399770238859
		},
	}
}
