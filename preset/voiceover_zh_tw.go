package preset

// VoiceOver in Traditional Chinese (LanguageZhTW), as on a Mac whose system
// language is Traditional Chinese, with Chrome. Built as Spanish and the
// 0.449.0 languages are (voiceover_es.go, voiceover_ja.go, and German's
// voiceover_de.go, whose comment says where each word comes from).
//
// Chrome hands VoiceOver its own role descriptions (accessibilityRoleDescription
// in ui/accessibility/platform/ax_platform_node_cocoa.mm): the IDS_AX_ROLE_*
// strings of ui/strings/ax_strings.grd, and IDS_AX_ROLE_WEB_AREA for the page
// itself. Their Traditional Chinese is Chromium's
// ui/strings/translations/ax_strings_zh-TW.xtb (BSD-licensed), keyed by the
// same grit fingerprint ids as Spanish's, given with each word below. High
// confidence that these are the words Chrome hands VoiceOver; Chromium's
// translations are kept as they are, oddities included
// (the English "search" and "marquee", "資訊提供" for a feed, "參考書目" for
// both a bibliography entry and the bibliography, "參與名單" for both a credit
// and the credits, "章節附註" for both an endnote and the endnotes, "前言" for
// both a foreword and a preface, the spaces in "標題 2" and "HTML 內容").
//
// Everything else stays English, with low confidence, for the reasons and
// in the places German's comment gives: the roles AppKit names ("edit text",
// "outline", "tab group", "level indicator", "image", …), TetraLogical's
// recordings of English VoiceOver (voHeardWords but "status" and "audio"),
// and VoiceOver's own words: its states ("dimmed", "checked", …), popup
// words, counts and positions, voSelectMenuWords, voWords in the session and
// its hints, as Apple doesn't publish their Traditional Chinese.
//
// The language's voice (Detect Languages, session/volanguage.go) follows
// it: English text is read in VoiceOver's English voice, "(voice: English)",
// Chinese text in its own, "(voice: Chinese)" as it switches back.
// Simplified and Traditional Chinese share the root "zh", so Simplified
// Chinese text (lang="zh-CN") is read with no voice change, as pt-BR reads
// any "pt" text; whether a Mac switches between its Simplified and
// Traditional Chinese voices there isn't published (low confidence).

// voChineseTraditionalRoleWords are Chromium's Traditional Chinese role
// descriptions for roleWords' roles (ax_strings_zh-TW.xtb, by message id); a
// role not here keeps roleWords' English word, one AppKit or VoiceOver
// supplies.
var voChineseTraditionalRoleWords = map[string]string{
	"alert":         "警示",     // IDS_AX_ROLE_ALERT 9138385573473225930
	"alertdialog":   "警示對話方塊", // IDS_AX_ROLE_ALERT_DIALOG 1838681052457320736
	"application":   "應用程式",   // IDS_AX_ROLE_APPLICATION 3924558731517983934
	"article":       "文章",     // IDS_AX_ROLE_ARTICLE 1342835525016946179
	"banner":        "橫幅",     // IDS_AX_ROLE_BANNER 1359897965706325498
	"button":        "按鈕",     // IDS_AX_ROLE_BUTTON 5643186887447432888
	"checkbox":      "核取方塊",   // IDS_AX_ROLE_CHECK_BOX 2291999235780842123
	"columnheader":  "欄標題",    // IDS_AX_ROLE_COLUMN_HEADER 727747134524199931
	"comment":       "評論",     // IDS_AX_ROLE_COMMENT 492244087561876220
	"complementary": "補充",     // IDS_AX_ROLE_COMPLEMENTARY 1188858454923323853
	"contentinfo":   "內容資訊",   // IDS_AX_ROLE_CONTENT_INFO 7214187073215825913
	"definition":    "定義",     // IDS_AX_ROLE_DEFINITION 3486220673238053218
	"deletion":      "刪除",     // IDS_AX_ROLE_CONTENT_DELETION 190587075670221089
	"dialog":        "對話方塊",   // IDS_AX_ROLE_DIALOG 1281252709823657822
	"document":      "文件",     // IDS_AX_ROLE_DOCUMENT 9062295712474918030
	"feed":          "資訊提供",   // IDS_AX_ROLE_FEED 663493177488814956
	"figure":        "圖表",     // IDS_AX_ROLE_FIGURE 5406322316791861025
	"form":          "表單",     // IDS_AX_ROLE_FORM 4597532268155981612
	"grid":          "表格",     // IDS_AX_ROLE_TABLE 3078740164268491126
	// IDS_AX_ROLE_HEADING 8597182159515967513, the word for a heading with no
	// level; a heading with one is headingLevel.
	"heading":       "標題",
	"insertion":     "插入",      // IDS_AX_ROLE_CONTENT_INSERTION 6981594929165378967
	"link":          "連結",      // IDS_AX_ROLE_LINK 3040011195152428237
	"listbox":       "清單方塊",    // IDS_AX_ROLE_LIST_BOX 6023896073578205740
	"log":           "記錄",      // IDS_AX_ROLE_LOG 6637586476836377253
	"main":          "主要元素",    // IDS_AX_ROLE_MAIN_CONTENT 8851136666856101339
	"mark":          "醒目顯示",    // IDS_AX_ROLE_MARK 5608153257855394627
	"marquee":       "marquee", // IDS_AX_ROLE_MARQUEE 1206619573307042055
	"math":          "數學",      // IDS_AX_ROLE_MATH 9108370397979208512
	"menu":          "選單",      // IDS_AX_ROLE_MENU 966787709310836684
	"menubar":       "選單列",     // IDS_AX_ROLE_MENU_BAR 4248100235867064564
	"menuitem":      "選單項目",    // IDS_AX_ROLE_MENU_ITEM 1018939186200882850
	"navigation":    "導覽",      // IDS_AX_ROLE_NAVIGATIONAL_LINK 9048119486235211610
	"note":          "附註",      // IDS_AX_ROLE_NOTE 3086746722712840547
	"progressbar":   "進度指標",    // IDS_AX_ROLE_PROGRESS_INDICATOR 5034860022980953847
	"radio":         "圓形按鈕",    // IDS_AX_ROLE_RADIO 8461852803063341183
	"radiogroup":    "圓形按鈕群組",  // IDS_AX_ROLE_RADIO_GROUP 2896972712917208084
	"region":        "區域",      // IDS_AX_ROLE_REGION 1589122976691792535
	"rowheader":     "列標題",     // IDS_AX_ROLE_ROW_HEADER 512758898067543763
	"scrollbar":     "捲軸",      // IDS_AX_ROLE_SCROLL_BAR 3960700977367013758
	"search":        "search",  // IDS_AX_ROLE_SEARCH 479989351350248267
	"searchbox":     "搜尋文字欄位",  // IDS_AX_ROLE_SEARCH_BOX, not Windows, 8053789581856978548
	"separator":     "分割器",     // IDS_AX_ROLE_SPLITTER 7891486169920085145
	"slider":        "滑桿",      // IDS_AX_ROLE_SLIDER 1206693055195146388
	"spinbutton":    "步進器",     // IDS_AX_ROLE_SPIN_BUTTON, macOS, 6692633176391053278
	"status":        "狀態",      // IDS_AX_ROLE_STATUS 1930711995431081526
	"suggestion":    "建議",      // IDS_AX_ROLE_SUGGESTION 7034405885550056553
	"switch":        "切換",      // IDS_AX_ROLE_SWITCH 3706100364254443312
	"tab":           "分頁",      // IDS_AX_ROLE_TAB 7491962110804786152
	"table":         "表格",      // IDS_AX_ROLE_TABLE 3078740164268491126
	"tabpanel":      "分頁面板",    // IDS_AX_ROLE_TAB_PANEL 4757246831282535685
	"term":          "字詞",      // IDS_AX_ROLE_DESCRIPTION_TERM 3808586225841795776
	"timer":         "計時器",     // IDS_AX_ROLE_TIMER 3175736971608411871
	"toolbar":       "工具列",     // IDS_AX_ROLE_TOOLBAR 8433900881053900389
	"tooltip":       "工具提示",    // IDS_AX_ROLE_TOOLTIP 6755330956360078551
	"treegrid":      "樹狀目錄網格",  // IDS_AX_ROLE_TREE_GRID 1821985195704844674
	"sectionheader": "小節標題",    // IDS_AX_ROLE_SECTIONHEADER 7244618938296408319
	"sectionfooter": "小節頁尾",    // IDS_AX_ROLE_SECTIONFOOTER 2305998414066445040
	// WAI-ARIA Graphics.
	"graphics-document": "圖形文件", // IDS_AX_ROLE_GRAPHICS_DOCUMENT 7661956066982048809
	"graphics-object":   "圖形物件", // IDS_AX_ROLE_GRAPHICS_OBJECT 2657045182931379222
	"graphics-symbol":   "圖形符號", // IDS_AX_ROLE_GRAPHICS_SYMBOL 8550857728288566671
	// DPUB-ARIA: IDS_AX_ROLE_DOC_*.
	"doc-abstract":        "摘要",       // 5631759159893697722
	"doc-acknowledgments": "鳴謝",       // 6453774872122745852
	"doc-afterword":       "後記",       // 6166809985690652833
	"doc-appendix":        "附錄",       // 4668956016107839909
	"doc-backlink":        "反向連結",     // 7529102961911894712
	"doc-biblioentry":     "參考書目",     // 4912536737030637138
	"doc-bibliography":    "參考書目",     // 6150588977291308318
	"doc-biblioref":       "參考書目資料",   // 6820615603175220800
	"doc-chapter":         "章節",       // 8808573423886751634
	"doc-colophon":        "版權頁標記",    // 689129560213475294
	"doc-conclusion":      "結論",       // 3920932319529768807
	"doc-cover":           "封面",       // 4742539557769756338
	"doc-credit":          "參與名單",     // 7353453495576941748
	"doc-credits":         "參與名單",     // 1335095011850992622
	"doc-dedication":      "獻辭",       // 8474886197722836894
	"doc-endnote":         "章節附註",     // 1211441953136645838
	"doc-endnotes":        "章節附註",     // 7405738980073107433
	"doc-epigraph":        "題詞",       // 5093189678851173835
	"doc-epilogue":        "結尾",       // 5143125788380636750
	"doc-errata":          "勘誤表",      // 8531739829932800271
	"doc-example":         "範例",       // 1907737156431278478
	"doc-footnote":        "註腳",       // 9168329111483466115
	"doc-foreword":        "前言",       // 4193965531860883258
	"doc-glossary":        "詞彙解釋",     // 6213469881011901533
	"doc-glossref":        "詞彙解釋參考資料", // 4446524499724042288
	"doc-index":           "索引",       // 7681220483256441252
	"doc-introduction":    "簡介",       // 576709008726043716
	"doc-noteref":         "附註參考資料",   // 8105797009065549151
	"doc-notice":          "聲明",       // 8057695513531652401
	"doc-pagebreak":       "分頁符號",     // 2311842470354187719
	"doc-pagefooter":      "頁尾",       // 1823704031293214298
	"doc-pageheader":      "頁首",       // 4293574643247337246
	"doc-pagelist":        "頁面清單",     // 2158401438286456825
	"doc-part":            "分輯",       // 8415319359811155763
	"doc-preface":         "前言",       // 7139483182332611405
	"doc-prologue":        "序言",       // 3944740393230681990
	"doc-pullquote":       "重要引述",     // 1650423536718072820
	"doc-qna":             "問與答",      // 4384583879834880242
	"doc-subtitle":        "副標題",      // 862370744433916922
	"doc-tip":             "提示",       // 7647456547678091388
	"doc-toc":             "目錄",       // 860475260694818407
}

// voChineseTraditionalChromeRoleWords are Chromium's Traditional Chinese
// words for voChromeRoleWords' internal roles it supplies; a colour or time
// input (AppKit's) and an <iframe>, <embed> or <object> (TetraLogical's
// "frame") keep English.
var voChineseTraditionalChromeRoleWords = map[string]string{
	"SvgRoot":         "圖形",    // IDS_AX_ROLE_GRAPHIC 4151657705144244502
	"Date":            "日期選擇器", // IDS_AX_ROLE_DATE 5516424706154626233
	"DescriptionList": "定義清單",  // IDS_AX_ROLE_DESCRIPTION_LIST 8583702881314752957
	"MathMLMath":      "數學",    // IDS_AX_ROLE_MATH 9108370397979208512
}

// chineseTraditionalWording is LanguageZhTW's wording: Chromium's Traditional
// Chinese words over the English ones (the comment at the top of this
// file).
func chineseTraditionalWording() wording {
	return wording{
		roles: withRoles(roleWords, voChineseTraditionalRoleWords),
		// VoiceOver's own state words: English, low confidence.
		checked: "checked", unchecked: "unchecked",
		menuChecked: voSelectMenuWords.checkmark[LanguageZhTW],
		chromeRoles: withRoles(voChromeRoleWords, voChineseTraditionalChromeRoleWords),
		textFields: map[string]string{
			"email": "電子郵件", // IDS_AX_ROLE_EMAIL 901834265349196618
			"tel":   "電話",   // IDS_AX_ROLE_TELEPHONE 4160057747563657758
			"url":   "網址",   // IDS_AX_ROLE_URL 6281763101136022427
		},
		dateTimes: map[string]string{
			"datetime-local": "當地日期和時間挑選器", // IDS_AX_ROLE_DATE_TIME_LOCAL 8208673686607688524
			"week":           "週挑選器",       // IDS_AX_ROLE_WEEK 3670698553867754311
			"month":          "月份挑選器",      // IDS_AX_ROLE_MONTH 6696580792574109116
			"":               "日期和時間選擇器",   // IDS_AX_ROLE_DATE_TIME 2335594187091864976
		},
		// IDS_AX_ROLE_HEADING_WITH_LEVEL 3557673793733683882, "標題 <ph
		// name="HEADING_LEVEL" />". Low confidence, as for German, French and
		// Spanish: on the Mac VoiceOver adds the level to IDS_AX_ROLE_HEADING
		// ("標題") in its own words, which Apple doesn't publish;
		// Chromium's own Traditional Chinese is used instead.
		headingLevel: "標題 %d",
		toggleButton: "切換鈕", // IDS_AX_ROLE_TOGGLE_BUTTON 10623998915015855
		// IDS_AX_ROLE_POP_UP_BUTTON 2759744352195237655, a <select>'s; a
		// button with a popup is taken to say it too, low confidence.
		popUpButton: "彈出式按鈕",
		// IDS_AX_ROLE_WEB_AREA 7740050170769002709. Low confidence, as for
		// German, French and Spanish: English VoiceOver says its own "web
		// content" here, and its own Traditional Chinese word isn't published.
		webArea: "HTML 內容",
		// ui/strings/translations/auto_image_annotation_strings_zh-TW.xtb, as
		// for German, French and Spanish; the role is the .grd's non-Windows
		// "Unlabeled image" string.
		unlabeledImage: struct{ prompt, role string }{
			prompt: "如要為缺少說明的圖片取得說明，請開啟內容選單。", // IDS_AX_IMAGE_ELIGIBLE_FOR_ANNOTATION 7745230546936012372
			role:   "未標示的圖片",                  // IDS_AX_UNLABELED_IMAGE_ROLE_DESCRIPTION 3685101356851116974
		},
		heard: map[string]string{
			"status": "狀態", // IDS_AX_ROLE_STATUS 1930711995431081526
			"audio":  "音訊", // IDS_AX_ROLE_AUDIO 2723001399770238859
		},
	}
}
