package preset

// VoiceOver in Russian (LanguageRu), as on a Mac whose system language is
// Russian, with Chrome. Built as Spanish and the 0.449.0 languages are
// (voiceover_es.go, voiceover_ja.go, and German's voiceover_de.go, whose
// comment says where each word comes from).
//
// Chrome hands VoiceOver its own role descriptions (accessibilityRoleDescription
// in ui/accessibility/platform/ax_platform_node_cocoa.mm): the IDS_AX_ROLE_*
// strings of ui/strings/ax_strings.grd, and IDS_AX_ROLE_WEB_AREA for the page
// itself. Their Russian is Chromium's
// ui/strings/translations/ax_strings_ru.xtb (BSD-licensed), keyed by the same
// grit fingerprint ids as Spanish's, given with each word below. High
// confidence that these are the words Chrome hands VoiceOver; Chromium's
// translations are kept as they are, oddities included
// (the English "article", "log", "main", "marquee", "math", "note" and "tab",
// "узнать определение" (find out the definition) for a definition,
// "переключить" (to switch) for a switch, "запрос" (query) for a term,
// "приложение" for both an application and an appendix, "изображение" for an
// SVG graphic, "заголовок страницы" for a page header).
//
// Everything else stays English, with low confidence, for the reasons and
// in the places German's comment gives: the roles AppKit names ("edit text",
// "outline", "tab group", "level indicator", "image", …), TetraLogical's
// recordings of English VoiceOver (voHeardWords but "status" and "audio"),
// and VoiceOver's own words: its states ("dimmed", "checked", …), popup
// words, counts and positions, voSelectMenuWords, voWords in the session and
// its hints, as Apple doesn't publish their Russian.
//
// The language's voice (Detect Languages, session/volanguage.go) follows
// it: English text is read in VoiceOver's English voice, "(voice: English)",
// Russian text in its own.

// voRussianRoleWords are Chromium's Russian role descriptions for roleWords'
// roles (ax_strings_ru.xtb, by message id); a role not here keeps
// roleWords' English word, one AppKit or VoiceOver supplies.
var voRussianRoleWords = map[string]string{
	"alert":         "оповещение",                    // IDS_AX_ROLE_ALERT 9138385573473225930
	"alertdialog":   "диалоговое окно с оповещением", // IDS_AX_ROLE_ALERT_DIALOG 1838681052457320736
	"application":   "приложение",                    // IDS_AX_ROLE_APPLICATION 3924558731517983934
	"article":       "article",                       // IDS_AX_ROLE_ARTICLE 1342835525016946179
	"banner":        "баннер",                        // IDS_AX_ROLE_BANNER 1359897965706325498
	"button":        "кнопка",                        // IDS_AX_ROLE_BUTTON 5643186887447432888
	"checkbox":      "флажок",                        // IDS_AX_ROLE_CHECK_BOX 2291999235780842123
	"columnheader":  "заголовок столбца",             // IDS_AX_ROLE_COLUMN_HEADER 727747134524199931
	"comment":       "комментарий",                   // IDS_AX_ROLE_COMMENT 492244087561876220
	"complementary": "дополнительно",                 // IDS_AX_ROLE_COMPLEMENTARY 1188858454923323853
	"contentinfo":   "информация о содержании",       // IDS_AX_ROLE_CONTENT_INFO 7214187073215825913
	"definition":    "узнать определение",            // IDS_AX_ROLE_DEFINITION 3486220673238053218
	"deletion":      "удаление",                      // IDS_AX_ROLE_CONTENT_DELETION 190587075670221089
	"dialog":        "диалоговое окно",               // IDS_AX_ROLE_DIALOG 1281252709823657822
	"document":      "документ",                      // IDS_AX_ROLE_DOCUMENT 9062295712474918030
	"feed":          "лента",                         // IDS_AX_ROLE_FEED 663493177488814956
	"figure":        "фигура",                        // IDS_AX_ROLE_FIGURE 5406322316791861025
	"form":          "форма",                         // IDS_AX_ROLE_FORM 4597532268155981612
	"grid":          "таблица",                       // IDS_AX_ROLE_TABLE 3078740164268491126
	// IDS_AX_ROLE_HEADING 8597182159515967513, the word for a heading with no
	// level; a heading with one is headingLevel.
	"heading":       "заголовок",
	"insertion":     "вставка",                   // IDS_AX_ROLE_CONTENT_INSERTION 6981594929165378967
	"link":          "ссылка",                    // IDS_AX_ROLE_LINK 3040011195152428237
	"listbox":       "список",                    // IDS_AX_ROLE_LIST_BOX 6023896073578205740
	"log":           "log",                       // IDS_AX_ROLE_LOG 6637586476836377253
	"main":          "main",                      // IDS_AX_ROLE_MAIN_CONTENT 8851136666856101339
	"mark":          "выделение",                 // IDS_AX_ROLE_MARK 5608153257855394627
	"marquee":       "marquee",                   // IDS_AX_ROLE_MARQUEE 1206619573307042055
	"math":          "math",                      // IDS_AX_ROLE_MATH 9108370397979208512
	"menu":          "меню",                      // IDS_AX_ROLE_MENU 966787709310836684
	"menubar":       "панель меню",               // IDS_AX_ROLE_MENU_BAR 4248100235867064564
	"menuitem":      "элемент меню",              // IDS_AX_ROLE_MENU_ITEM 1018939186200882850
	"navigation":    "навигация",                 // IDS_AX_ROLE_NAVIGATIONAL_LINK 9048119486235211610
	"note":          "note",                      // IDS_AX_ROLE_NOTE 3086746722712840547
	"progressbar":   "индикатор хода выполнения", // IDS_AX_ROLE_PROGRESS_INDICATOR 5034860022980953847
	"radio":         "переключатель",             // IDS_AX_ROLE_RADIO 8461852803063341183
	"radiogroup":    "группа переключателей",     // IDS_AX_ROLE_RADIO_GROUP 2896972712917208084
	"region":        "регион",                    // IDS_AX_ROLE_REGION 1589122976691792535
	"rowheader":     "заголовок строки",          // IDS_AX_ROLE_ROW_HEADER 512758898067543763
	"scrollbar":     "полоса прокрутки",          // IDS_AX_ROLE_SCROLL_BAR 3960700977367013758
	"search":        "поиск",                     // IDS_AX_ROLE_SEARCH 479989351350248267
	"searchbox":     "поле поиска",               // IDS_AX_ROLE_SEARCH_BOX, not Windows, 8053789581856978548
	"separator":     "разделитель",               // IDS_AX_ROLE_SPLITTER 7891486169920085145
	"slider":        "ползунок",                  // IDS_AX_ROLE_SLIDER 1206693055195146388
	"spinbutton":    "счетчик",                   // IDS_AX_ROLE_SPIN_BUTTON, macOS, 6692633176391053278
	"status":        "статус",                    // IDS_AX_ROLE_STATUS 1930711995431081526
	"suggestion":    "рекомендация",              // IDS_AX_ROLE_SUGGESTION 7034405885550056553
	"switch":        "переключить",               // IDS_AX_ROLE_SWITCH 3706100364254443312
	"tab":           "tab",                       // IDS_AX_ROLE_TAB 7491962110804786152
	"table":         "таблица",                   // IDS_AX_ROLE_TABLE 3078740164268491126
	"tabpanel":      "панель вкладок",            // IDS_AX_ROLE_TAB_PANEL 4757246831282535685
	"term":          "запрос",                    // IDS_AX_ROLE_DESCRIPTION_TERM 3808586225841795776
	"timer":         "таймер",                    // IDS_AX_ROLE_TIMER 3175736971608411871
	"toolbar":       "панель инструментов",       // IDS_AX_ROLE_TOOLBAR 8433900881053900389
	"tooltip":       "подсказка",                 // IDS_AX_ROLE_TOOLTIP 6755330956360078551
	"treegrid":      "сетка в виде дерева",       // IDS_AX_ROLE_TREE_GRID 1821985195704844674
	"sectionheader": "заголовок раздела",         // IDS_AX_ROLE_SECTIONHEADER 7244618938296408319
	"sectionfooter": "нижний колонтитул раздела", // IDS_AX_ROLE_SECTIONFOOTER 2305998414066445040
	// WAI-ARIA Graphics.
	"graphics-document": "графический документ", // IDS_AX_ROLE_GRAPHICS_DOCUMENT 7661956066982048809
	"graphics-object":   "графический объект",   // IDS_AX_ROLE_GRAPHICS_OBJECT 2657045182931379222
	"graphics-symbol":   "графический символ",   // IDS_AX_ROLE_GRAPHICS_SYMBOL 8550857728288566671
	// DPUB-ARIA: IDS_AX_ROLE_DOC_*.
	"doc-abstract":        "аннотация",                  // 5631759159893697722
	"doc-acknowledgments": "благодарности",              // 6453774872122745852
	"doc-afterword":       "послесловие",                // 6166809985690652833
	"doc-appendix":        "приложение",                 // 4668956016107839909
	"doc-backlink":        "обратная ссылка",            // 7529102961911894712
	"doc-biblioentry":     "запись в библиографии",      // 4912536737030637138
	"doc-bibliography":    "библиография",               // 6150588977291308318
	"doc-biblioref":       "ссылка на библиографию",     // 6820615603175220800
	"doc-chapter":         "глава",                      // 8808573423886751634
	"doc-colophon":        "выпускные данные",           // 689129560213475294
	"doc-conclusion":      "заключение",                 // 3920932319529768807
	"doc-cover":           "обложка",                    // 4742539557769756338
	"doc-credit":          "упоминание",                 // 7353453495576941748
	"doc-credits":         "выходные сведения",          // 1335095011850992622
	"doc-dedication":      "посвящение",                 // 8474886197722836894
	"doc-endnote":         "концевая сноска",            // 1211441953136645838
	"doc-endnotes":        "концевые сноски",            // 7405738980073107433
	"doc-epigraph":        "эпиграф",                    // 5093189678851173835
	"doc-epilogue":        "эпилог",                     // 5143125788380636750
	"doc-errata":          "список опечаток",            // 8531739829932800271
	"doc-example":         "пример",                     // 1907737156431278478
	"doc-footnote":        "сноска",                     // 9168329111483466115
	"doc-foreword":        "предисловие",                // 4193965531860883258
	"doc-glossary":        "словарь",                    // 6213469881011901533
	"doc-glossref":        "ссылка на словарную статью", // 4446524499724042288
	"doc-index":           "указатель",                  // 7681220483256441252
	"doc-introduction":    "введение",                   // 576709008726043716
	"doc-noteref":         "ссылка на примечание",       // 8105797009065549151
	"doc-notice":          "примечание",                 // 8057695513531652401
	"doc-pagebreak":       "разрыв страницы",            // 2311842470354187719
	"doc-pagefooter":      "нижний колонтитул страницы", // 1823704031293214298
	"doc-pageheader":      "заголовок страницы",         // 4293574643247337246
	"doc-pagelist":        "список страниц",             // 2158401438286456825
	"doc-part":            "часть",                      // 8415319359811155763
	"doc-preface":         "вступление",                 // 7139483182332611405
	"doc-prologue":        "пролог",                     // 3944740393230681990
	"doc-pullquote":       "цитата в виде врезки",       // 1650423536718072820
	"doc-qna":             "Вопросы и ответы",           // 4384583879834880242
	"doc-subtitle":        "подзаголовок",               // 862370744433916922
	"doc-tip":             "совет",                      // 7647456547678091388
	"doc-toc":             "оглавление",                 // 860475260694818407
}

// voRussianChromeRoleWords are Chromium's Russian words for voChromeRoleWords'
// internal roles it supplies; a colour or time input (AppKit's) and an
// <iframe>, <embed> or <object> (TetraLogical's "frame") keep English.
var voRussianChromeRoleWords = map[string]string{
	"SvgRoot":         "изображение",      // IDS_AX_ROLE_GRAPHIC 4151657705144244502
	"Date":            "окно выбора даты", // IDS_AX_ROLE_DATE 5516424706154626233
	"DescriptionList": "список описаний",  // IDS_AX_ROLE_DESCRIPTION_LIST 8583702881314752957
	"MathMLMath":      "math",             // IDS_AX_ROLE_MATH 9108370397979208512
}

// russianWording is LanguageRu's wording: Chromium's Russian words over the
// English ones (the comment at the top of this file).
func russianWording() wording {
	return wording{
		roles: withRoles(roleWords, voRussianRoleWords),
		// VoiceOver's own state words: English, low confidence.
		checked: "checked", unchecked: "unchecked",
		menuChecked: voSelectMenuWords.checkmark[LanguageRu],
		chromeRoles: withRoles(voChromeRoleWords, voRussianChromeRoleWords),
		textFields: map[string]string{
			"email": "электронная почта", // IDS_AX_ROLE_EMAIL 901834265349196618
			"tel":   "телефон",           // IDS_AX_ROLE_TELEPHONE 4160057747563657758
			"url":   "url",               // IDS_AX_ROLE_URL 6281763101136022427
		},
		dateTimes: map[string]string{
			"datetime-local": "выбор местного времени и даты", // IDS_AX_ROLE_DATE_TIME_LOCAL 8208673686607688524
			"week":           "выбор недели",                  // IDS_AX_ROLE_WEEK 3670698553867754311
			"month":          "поле для выбора месяца",        // IDS_AX_ROLE_MONTH 6696580792574109116
			"":               "окно выбора даты и времени",    // IDS_AX_ROLE_DATE_TIME 2335594187091864976
		},
		// IDS_AX_ROLE_HEADING_WITH_LEVEL 3557673793733683882, "заголовок <ph
		// name="HEADING_LEVEL" />". Low confidence, as for German, French and
		// Spanish: on the Mac VoiceOver adds the level to IDS_AX_ROLE_HEADING
		// ("заголовок") in its own words, which Apple doesn't publish;
		// Chromium's own Russian is used instead.
		headingLevel: "заголовок %d",
		toggleButton: "кнопка-переключатель", // IDS_AX_ROLE_TOGGLE_BUTTON 10623998915015855
		// IDS_AX_ROLE_POP_UP_BUTTON 2759744352195237655, a <select>'s; a
		// button with a popup is taken to say it too, low confidence.
		popUpButton: "всплывающая кнопка",
		// IDS_AX_ROLE_WEB_AREA 7740050170769002709. Low confidence, as for
		// German, French and Spanish: English VoiceOver says its own "web
		// content" here, and its own Russian word isn't published.
		webArea: "HTML-содержание",
		// ui/strings/translations/auto_image_annotation_strings_ru.xtb, as
		// for German, French and Spanish; the role is the .grd's non-Windows
		// "Unlabeled image" string.
		unlabeledImage: struct{ prompt, role string }{
			prompt: "Чтобы получить недостающие описания изображений, откройте контекстное меню.", // IDS_AX_IMAGE_ELIGIBLE_FOR_ANNOTATION 7745230546936012372
			role:   "Изображение без описания",                                                    // IDS_AX_UNLABELED_IMAGE_ROLE_DESCRIPTION 3685101356851116974
		},
		heard: map[string]string{
			"status": "статус", // IDS_AX_ROLE_STATUS 1930711995431081526
			"audio":  "аудио",  // IDS_AX_ROLE_AUDIO 2723001399770238859
		},
	}
}
