package preset

// VoiceOver in Simplified Chinese (LanguageZhCN), as on a Mac whose system
// language is Simplified Chinese, with Chrome. Built as Spanish and the
// 0.449.0 languages are (voiceover_es.go, voiceover_ja.go, and German's
// voiceover_de.go, whose comment says where each word comes from).
//
// Chrome hands VoiceOver its own role descriptions (accessibilityRoleDescription
// in ui/accessibility/platform/ax_platform_node_cocoa.mm): the IDS_AX_ROLE_*
// strings of ui/strings/ax_strings.grd, and IDS_AX_ROLE_WEB_AREA for the page
// itself. Their Simplified Chinese is Chromium's
// ui/strings/translations/ax_strings_zh-CN.xtb (BSD-licensed), keyed by the
// same grit fingerprint ids as Spanish's, given with each word below. High
// confidence that these are the words Chrome hands VoiceOver; Chromium's
// translations are kept as they are, oddities included
// (the English "marquee", "Feed" with its capital, "文章标记" for an article,
// "标签" for a tab, "参考书目" for a bibliography entry, the bibliography and
// a bibliography reference, "序言" for both a preface and a prologue, "尾注"
// for both an endnote and the endnotes, "提示" for both a tooltip and a tip,
// the spaces in "标题 2" and "HTML 内容").
//
// Everything else stays English, with low confidence, for the reasons and
// in the places German's comment gives: the roles AppKit names ("edit text",
// "outline", "tab group", "level indicator", "image", …), TetraLogical's
// recordings of English VoiceOver (voHeardWords but "status" and "audio"),
// and VoiceOver's own words: its states ("dimmed", "checked", …), popup
// words, counts and positions, voSelectMenuWords, voWords in the session and
// its hints, as Apple doesn't publish their Simplified Chinese.
//
// The language's voice (Detect Languages, session/volanguage.go) follows
// it: English text is read in VoiceOver's English voice, "(voice: English)",
// Chinese text in its own, "(voice: Chinese)" as it switches back.
// Simplified and Traditional Chinese share the root "zh", so Traditional
// Chinese text (lang="zh-TW") is read with no voice change, as pt-BR reads
// any "pt" text; whether a Mac switches between its Simplified and
// Traditional Chinese voices there isn't published (low confidence).

// voChineseSimplifiedRoleWords are Chromium's Simplified Chinese role
// descriptions for roleWords' roles (ax_strings_zh-CN.xtb, by message id); a
// role not here keeps roleWords' English word, one AppKit or VoiceOver
// supplies.
var voChineseSimplifiedRoleWords = map[string]string{
	"alert":         "提醒",    // IDS_AX_ROLE_ALERT 9138385573473225930
	"alertdialog":   "提醒对话框", // IDS_AX_ROLE_ALERT_DIALOG 1838681052457320736
	"application":   "应用",    // IDS_AX_ROLE_APPLICATION 3924558731517983934
	"article":       "文章标记",  // IDS_AX_ROLE_ARTICLE 1342835525016946179
	"banner":        "横幅",    // IDS_AX_ROLE_BANNER 1359897965706325498
	"button":        "按钮",    // IDS_AX_ROLE_BUTTON 5643186887447432888
	"checkbox":      "复选框",   // IDS_AX_ROLE_CHECK_BOX 2291999235780842123
	"columnheader":  "列标题",   // IDS_AX_ROLE_COLUMN_HEADER 727747134524199931
	"comment":       "评论",    // IDS_AX_ROLE_COMMENT 492244087561876220
	"complementary": "补充内容",  // IDS_AX_ROLE_COMPLEMENTARY 1188858454923323853
	"contentinfo":   "内容信息",  // IDS_AX_ROLE_CONTENT_INFO 7214187073215825913
	"definition":    "定义",    // IDS_AX_ROLE_DEFINITION 3486220673238053218
	"deletion":      "删除",    // IDS_AX_ROLE_CONTENT_DELETION 190587075670221089
	"dialog":        "对话框",   // IDS_AX_ROLE_DIALOG 1281252709823657822
	"document":      "文档",    // IDS_AX_ROLE_DOCUMENT 9062295712474918030
	"feed":          "Feed",  // IDS_AX_ROLE_FEED 663493177488814956
	"figure":        "图表",    // IDS_AX_ROLE_FIGURE 5406322316791861025
	"form":          "表单",    // IDS_AX_ROLE_FORM 4597532268155981612
	"grid":          "表格",    // IDS_AX_ROLE_TABLE 3078740164268491126
	// IDS_AX_ROLE_HEADING 8597182159515967513, the word for a heading with no
	// level; a heading with one is headingLevel.
	"heading":       "标题",
	"insertion":     "插入",      // IDS_AX_ROLE_CONTENT_INSERTION 6981594929165378967
	"link":          "链接",      // IDS_AX_ROLE_LINK 3040011195152428237
	"listbox":       "列表框",     // IDS_AX_ROLE_LIST_BOX 6023896073578205740
	"log":           "日志",      // IDS_AX_ROLE_LOG 6637586476836377253
	"main":          "主体内容",    // IDS_AX_ROLE_MAIN_CONTENT 8851136666856101339
	"mark":          "突出显示",    // IDS_AX_ROLE_MARK 5608153257855394627
	"marquee":       "marquee", // IDS_AX_ROLE_MARQUEE 1206619573307042055
	"math":          "数学",      // IDS_AX_ROLE_MATH 9108370397979208512
	"menu":          "菜单",      // IDS_AX_ROLE_MENU 966787709310836684
	"menubar":       "菜单栏",     // IDS_AX_ROLE_MENU_BAR 4248100235867064564
	"menuitem":      "菜单项",     // IDS_AX_ROLE_MENU_ITEM 1018939186200882850
	"navigation":    "导航",      // IDS_AX_ROLE_NAVIGATIONAL_LINK 9048119486235211610
	"note":          "备注",      // IDS_AX_ROLE_NOTE 3086746722712840547
	"progressbar":   "进度指示器",   // IDS_AX_ROLE_PROGRESS_INDICATOR 5034860022980953847
	"radio":         "单选按钮",    // IDS_AX_ROLE_RADIO 8461852803063341183
	"radiogroup":    "单选按钮组",   // IDS_AX_ROLE_RADIO_GROUP 2896972712917208084
	"region":        "区域",      // IDS_AX_ROLE_REGION 1589122976691792535
	"rowheader":     "行标题",     // IDS_AX_ROLE_ROW_HEADER 512758898067543763
	"scrollbar":     "滚动条",     // IDS_AX_ROLE_SCROLL_BAR 3960700977367013758
	"search":        "搜索",      // IDS_AX_ROLE_SEARCH 479989351350248267
	"searchbox":     "搜索文本字段",  // IDS_AX_ROLE_SEARCH_BOX, not Windows, 8053789581856978548
	"separator":     "分离器",     // IDS_AX_ROLE_SPLITTER 7891486169920085145
	"slider":        "滑块",      // IDS_AX_ROLE_SLIDER 1206693055195146388
	"spinbutton":    "步进器",     // IDS_AX_ROLE_SPIN_BUTTON, macOS, 6692633176391053278
	"status":        "状态",      // IDS_AX_ROLE_STATUS 1930711995431081526
	"suggestion":    "建议",      // IDS_AX_ROLE_SUGGESTION 7034405885550056553
	"switch":        "切换",      // IDS_AX_ROLE_SWITCH 3706100364254443312
	"tab":           "标签",      // IDS_AX_ROLE_TAB 7491962110804786152
	"table":         "表格",      // IDS_AX_ROLE_TABLE 3078740164268491126
	"tabpanel":      "标签面板",    // IDS_AX_ROLE_TAB_PANEL 4757246831282535685
	"term":          "字词",      // IDS_AX_ROLE_DESCRIPTION_TERM 3808586225841795776
	"timer":         "定时器",     // IDS_AX_ROLE_TIMER 3175736971608411871
	"toolbar":       "工具栏",     // IDS_AX_ROLE_TOOLBAR 8433900881053900389
	"tooltip":       "提示",      // IDS_AX_ROLE_TOOLTIP 6755330956360078551
	"treegrid":      "树状网格",    // IDS_AX_ROLE_TREE_GRID 1821985195704844674
	"sectionheader": "章节标题",    // IDS_AX_ROLE_SECTIONHEADER 7244618938296408319
	"sectionfooter": "章节页脚",    // IDS_AX_ROLE_SECTIONFOOTER 2305998414066445040
	// WAI-ARIA Graphics.
	"graphics-document": "图形文档", // IDS_AX_ROLE_GRAPHICS_DOCUMENT 7661956066982048809
	"graphics-object":   "图形对象", // IDS_AX_ROLE_GRAPHICS_OBJECT 2657045182931379222
	"graphics-symbol":   "图形符号", // IDS_AX_ROLE_GRAPHICS_SYMBOL 8550857728288566671
	// DPUB-ARIA: IDS_AX_ROLE_DOC_*.
	"doc-abstract":        "摘要",      // 5631759159893697722
	"doc-acknowledgments": "致谢",      // 6453774872122745852
	"doc-afterword":       "后记",      // 6166809985690652833
	"doc-appendix":        "附录",      // 4668956016107839909
	"doc-backlink":        "返回链接",    // 7529102961911894712
	"doc-biblioentry":     "参考书目",    // 4912536737030637138
	"doc-bibliography":    "参考书目",    // 6150588977291308318
	"doc-biblioref":       "参考书目",    // 6820615603175220800
	"doc-chapter":         "章节",      // 8808573423886751634
	"doc-colophon":        "版权页",     // 689129560213475294
	"doc-conclusion":      "总结",      // 3920932319529768807
	"doc-cover":           "封面",      // 4742539557769756338
	"doc-credit":          "感谢",      // 7353453495576941748
	"doc-credits":         "参与者名单",   // 1335095011850992622
	"doc-dedication":      "献辞",      // 8474886197722836894
	"doc-endnote":         "尾注",      // 1211441953136645838
	"doc-endnotes":        "尾注",      // 7405738980073107433
	"doc-epigraph":        "题词",      // 5093189678851173835
	"doc-epilogue":        "结语",      // 5143125788380636750
	"doc-errata":          "勘误表",     // 8531739829932800271
	"doc-example":         "示例",      // 1907737156431278478
	"doc-footnote":        "脚注",      // 9168329111483466115
	"doc-foreword":        "前言",      // 4193965531860883258
	"doc-glossary":        "词汇表",     // 6213469881011901533
	"doc-glossref":        "词汇表参考资料", // 4446524499724042288
	"doc-index":           "索引",      // 7681220483256441252
	"doc-introduction":    "简介",      // 576709008726043716
	"doc-noteref":         "备注参考资料",  // 8105797009065549151
	"doc-notice":          "通知",      // 8057695513531652401
	"doc-pagebreak":       "分页符",     // 2311842470354187719
	"doc-pagefooter":      "页脚",      // 1823704031293214298
	"doc-pageheader":      "页首",      // 4293574643247337246
	"doc-pagelist":        "页面列表",    // 2158401438286456825
	"doc-part":            "部分",      // 8415319359811155763
	"doc-preface":         "序言",      // 7139483182332611405
	"doc-prologue":        "序言",      // 3944740393230681990
	"doc-pullquote":       "重要引述",    // 1650423536718072820
	"doc-qna":             "问答",      // 4384583879834880242
	"doc-subtitle":        "副标题",     // 862370744433916922
	"doc-tip":             "提示",      // 7647456547678091388
	"doc-toc":             "目录",      // 860475260694818407
}

// voChineseSimplifiedChromeRoleWords are Chromium's Simplified Chinese
// words for voChromeRoleWords' internal roles it supplies; a colour or time
// input (AppKit's) and an <iframe>, <embed> or <object> (TetraLogical's
// "frame") keep English.
var voChineseSimplifiedChromeRoleWords = map[string]string{
	"SvgRoot":         "图形",    // IDS_AX_ROLE_GRAPHIC 4151657705144244502
	"Date":            "日期选择器", // IDS_AX_ROLE_DATE 5516424706154626233
	"DescriptionList": "定义列表",  // IDS_AX_ROLE_DESCRIPTION_LIST 8583702881314752957
	"MathMLMath":      "数学",    // IDS_AX_ROLE_MATH 9108370397979208512
}

// chineseSimplifiedWording is LanguageZhCN's wording: Chromium's Simplified
// Chinese words over the English ones (the comment at the top of this
// file).
func chineseSimplifiedWording() wording {
	return wording{
		roles: withRoles(roleWords, voChineseSimplifiedRoleWords),
		// VoiceOver's own state words: English, low confidence.
		checked: "checked", unchecked: "unchecked",
		menuChecked: voSelectMenuWords.checkmark[LanguageZhCN],
		chromeRoles: withRoles(voChromeRoleWords, voChineseSimplifiedChromeRoleWords),
		textFields: map[string]string{
			"email": "邮箱",   // IDS_AX_ROLE_EMAIL 901834265349196618
			"tel":   "电话号码", // IDS_AX_ROLE_TELEPHONE 4160057747563657758
			"url":   "网址",   // IDS_AX_ROLE_URL 6281763101136022427
		},
		dateTimes: map[string]string{
			"datetime-local": "当地日期和时间选择器", // IDS_AX_ROLE_DATE_TIME_LOCAL 8208673686607688524
			"week":           "星期选择器",      // IDS_AX_ROLE_WEEK 3670698553867754311
			"month":          "月份选择器",      // IDS_AX_ROLE_MONTH 6696580792574109116
			"":               "日期和时间选择器",   // IDS_AX_ROLE_DATE_TIME 2335594187091864976
		},
		// IDS_AX_ROLE_HEADING_WITH_LEVEL 3557673793733683882, "标题 <ph
		// name="HEADING_LEVEL" />". Low confidence, as for German, French and
		// Spanish: on the Mac VoiceOver adds the level to IDS_AX_ROLE_HEADING
		// ("标题") in its own words, which Apple doesn't publish;
		// Chromium's own Simplified Chinese is used instead.
		headingLevel: "标题 %d",
		toggleButton: "切换按钮", // IDS_AX_ROLE_TOGGLE_BUTTON 10623998915015855
		// IDS_AX_ROLE_POP_UP_BUTTON 2759744352195237655, a <select>'s; a
		// button with a popup is taken to say it too, low confidence.
		popUpButton: "弹出式按钮",
		// IDS_AX_ROLE_WEB_AREA 7740050170769002709. Low confidence, as for
		// German, French and Spanish: English VoiceOver says its own "web
		// content" here, and its own Simplified Chinese word isn't published.
		webArea: "HTML 内容",
		// ui/strings/translations/auto_image_annotation_strings_zh-CN.xtb, as
		// for German, French and Spanish; the role is the .grd's non-Windows
		// "Unlabeled image" string.
		unlabeledImage: struct{ prompt, role string }{
			prompt: "要获取缺失的图片说明，请打开上下文菜单。", // IDS_AX_IMAGE_ELIGIBLE_FOR_ANNOTATION 7745230546936012372
			role:   "未加标签的图片",              // IDS_AX_UNLABELED_IMAGE_ROLE_DESCRIPTION 3685101356851116974
		},
		heard: map[string]string{
			"status": "状态", // IDS_AX_ROLE_STATUS 1930711995431081526
			"audio":  "音频", // IDS_AX_ROLE_AUDIO 2723001399770238859
		},
	}
}
