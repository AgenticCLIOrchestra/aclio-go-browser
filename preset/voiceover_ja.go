package preset

// VoiceOver in Japanese (LanguageJa), as on a Mac whose system language is
// Japanese, with Chrome. Built as Spanish is (voiceover_es.go, and German's
// voiceover_de.go, whose comment says where each word comes from).
//
// Chrome hands VoiceOver its own role descriptions (accessibilityRoleDescription
// in ui/accessibility/platform/ax_platform_node_cocoa.mm): the IDS_AX_ROLE_*
// strings of ui/strings/ax_strings.grd, and IDS_AX_ROLE_WEB_AREA for the page
// itself. Their Japanese is Chromium's
// ui/strings/translations/ax_strings_ja.xtb (BSD-licensed), keyed by the same
// grit fingerprint ids as Spanish's, given with each word below. High
// confidence that these are the words Chrome hands VoiceOver; Chromium's
// translations are kept as they are, oddities included ("捕捉" for
// complementary content, "セクション" for a region, "切り替え" for a switch,
// "注記" for both a note and a notice, "クレジット" for both a credit and the
// credits, "巻末注" for both an endnote and the endnotes, "備考" for a note
// reference, the full-width "Q＆A", the spaces in "アラート ダイアログ",
// "ラジオボタン グループ", "セクション ヘッダー" and "HTML コンテンツ").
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
// Japanese text in its own.

// voJapaneseRoleWords are Chromium's Japanese role descriptions for roleWords'
// roles (ax_strings_ja.xtb, by message id); a role not here keeps
// roleWords' English word, one AppKit or VoiceOver supplies.
var voJapaneseRoleWords = map[string]string{
	"alert":         "アラート",       // IDS_AX_ROLE_ALERT 9138385573473225930
	"alertdialog":   "アラート ダイアログ", // IDS_AX_ROLE_ALERT_DIALOG 1838681052457320736
	"application":   "アプリケーション",   // IDS_AX_ROLE_APPLICATION 3924558731517983934
	"article":       "記事",         // IDS_AX_ROLE_ARTICLE 1342835525016946179
	"banner":        "バナー",        // IDS_AX_ROLE_BANNER 1359897965706325498
	"button":        "ボタン",        // IDS_AX_ROLE_BUTTON 5643186887447432888
	"checkbox":      "チェックボックス",   // IDS_AX_ROLE_CHECK_BOX 2291999235780842123
	"columnheader":  "列見出し",       // IDS_AX_ROLE_COLUMN_HEADER 727747134524199931
	"comment":       "コメント",       // IDS_AX_ROLE_COMMENT 492244087561876220
	"complementary": "捕捉",         // IDS_AX_ROLE_COMPLEMENTARY 1188858454923323853
	"contentinfo":   "コンテンツの情報",   // IDS_AX_ROLE_CONTENT_INFO 7214187073215825913
	"definition":    "定義",         // IDS_AX_ROLE_DEFINITION 3486220673238053218
	"deletion":      "削除",         // IDS_AX_ROLE_CONTENT_DELETION 190587075670221089
	"dialog":        "ダイアログ",      // IDS_AX_ROLE_DIALOG 1281252709823657822
	"document":      "ドキュメント",     // IDS_AX_ROLE_DOCUMENT 9062295712474918030
	"feed":          "フィード",       // IDS_AX_ROLE_FEED 663493177488814956
	"figure":        "図",          // IDS_AX_ROLE_FIGURE 5406322316791861025
	"form":          "フォーム",       // IDS_AX_ROLE_FORM 4597532268155981612
	"grid":          "表",          // IDS_AX_ROLE_TABLE 3078740164268491126
	// IDS_AX_ROLE_HEADING 8597182159515967513, the word for a heading with no
	// level; a heading with one is headingLevel.
	"heading":       "見出し",
	"insertion":     "挿入",          // IDS_AX_ROLE_CONTENT_INSERTION 6981594929165378967
	"link":          "リンク",         // IDS_AX_ROLE_LINK 3040011195152428237
	"listbox":       "リストボックス",     // IDS_AX_ROLE_LIST_BOX 6023896073578205740
	"log":           "ログ",          // IDS_AX_ROLE_LOG 6637586476836377253
	"main":          "本文",          // IDS_AX_ROLE_MAIN_CONTENT 8851136666856101339
	"mark":          "ハイライト",       // IDS_AX_ROLE_MARK 5608153257855394627
	"marquee":       "マーキー",        // IDS_AX_ROLE_MARQUEE 1206619573307042055
	"math":          "数式",          // IDS_AX_ROLE_MATH 9108370397979208512
	"menu":          "メニュー",        // IDS_AX_ROLE_MENU 966787709310836684
	"menubar":       "メニューバー",      // IDS_AX_ROLE_MENU_BAR 4248100235867064564
	"menuitem":      "メニュー項目",      // IDS_AX_ROLE_MENU_ITEM 1018939186200882850
	"navigation":    "ナビゲーション",     // IDS_AX_ROLE_NAVIGATIONAL_LINK 9048119486235211610
	"note":          "注記",          // IDS_AX_ROLE_NOTE 3086746722712840547
	"progressbar":   "プログレスバー",     // IDS_AX_ROLE_PROGRESS_INDICATOR 5034860022980953847
	"radio":         "ラジオボタン",      // IDS_AX_ROLE_RADIO 8461852803063341183
	"radiogroup":    "ラジオボタン グループ", // IDS_AX_ROLE_RADIO_GROUP 2896972712917208084
	"region":        "セクション",       // IDS_AX_ROLE_REGION 1589122976691792535
	"rowheader":     "行見出し",        // IDS_AX_ROLE_ROW_HEADER 512758898067543763
	"scrollbar":     "スクロールバー",     // IDS_AX_ROLE_SCROLL_BAR 3960700977367013758
	"search":        "検索",          // IDS_AX_ROLE_SEARCH 479989351350248267
	"searchbox":     "検索テキスト欄",     // IDS_AX_ROLE_SEARCH_BOX, not Windows, 8053789581856978548
	"separator":     "分割バー",        // IDS_AX_ROLE_SPLITTER 7891486169920085145
	"slider":        "スライダ",        // IDS_AX_ROLE_SLIDER 1206693055195146388
	"spinbutton":    "ステッパー",       // IDS_AX_ROLE_SPIN_BUTTON, macOS, 6692633176391053278
	"status":        "ステータス",       // IDS_AX_ROLE_STATUS 1930711995431081526
	"suggestion":    "提案",          // IDS_AX_ROLE_SUGGESTION 7034405885550056553
	"switch":        "切り替え",        // IDS_AX_ROLE_SWITCH 3706100364254443312
	"tab":           "タブ",          // IDS_AX_ROLE_TAB 7491962110804786152
	"table":         "表",           // IDS_AX_ROLE_TABLE 3078740164268491126
	"tabpanel":      "タブパネル",       // IDS_AX_ROLE_TAB_PANEL 4757246831282535685
	"term":          "用語",          // IDS_AX_ROLE_DESCRIPTION_TERM 3808586225841795776
	"timer":         "タイマー",        // IDS_AX_ROLE_TIMER 3175736971608411871
	"toolbar":       "ツールバー",       // IDS_AX_ROLE_TOOLBAR 8433900881053900389
	"tooltip":       "ツールチップ",      // IDS_AX_ROLE_TOOLTIP 6755330956360078551
	"treegrid":      "ツリーグリッド",     // IDS_AX_ROLE_TREE_GRID 1821985195704844674
	"sectionheader": "セクション ヘッダー",  // IDS_AX_ROLE_SECTIONHEADER 7244618938296408319
	"sectionfooter": "セクション フッター",  // IDS_AX_ROLE_SECTIONFOOTER 2305998414066445040
	// WAI-ARIA Graphics.
	"graphics-document": "図形ドキュメント", // IDS_AX_ROLE_GRAPHICS_DOCUMENT 7661956066982048809
	"graphics-object":   "図形オブジェクト", // IDS_AX_ROLE_GRAPHICS_OBJECT 2657045182931379222
	"graphics-symbol":   "図形記号",     // IDS_AX_ROLE_GRAPHICS_SYMBOL 8550857728288566671
	// DPUB-ARIA: IDS_AX_ROLE_DOC_*.
	"doc-abstract":        "概要",      // 5631759159893697722
	"doc-acknowledgments": "謝辞",      // 6453774872122745852
	"doc-afterword":       "後書き",     // 6166809985690652833
	"doc-appendix":        "付録",      // 4668956016107839909
	"doc-backlink":        "言及リンク",   // 7529102961911894712
	"doc-biblioentry":     "文献情報",    // 4912536737030637138
	"doc-bibliography":    "参考文献",    // 6150588977291308318
	"doc-biblioref":       "文献参照",    // 6820615603175220800
	"doc-chapter":         "章",       // 8808573423886751634
	"doc-colophon":        "奥付",      // 689129560213475294
	"doc-conclusion":      "まとめ",     // 3920932319529768807
	"doc-cover":           "表紙",      // 4742539557769756338
	"doc-credit":          "クレジット",   // 7353453495576941748
	"doc-credits":         "クレジット",   // 1335095011850992622
	"doc-dedication":      "献辞",      // 8474886197722836894
	"doc-endnote":         "巻末注",     // 1211441953136645838
	"doc-endnotes":        "巻末注",     // 7405738980073107433
	"doc-epigraph":        "題辞",      // 5093189678851173835
	"doc-epilogue":        "エピローグ",   // 5143125788380636750
	"doc-errata":          "正誤表",     // 8531739829932800271
	"doc-example":         "例",       // 1907737156431278478
	"doc-footnote":        "脚注",      // 9168329111483466115
	"doc-foreword":        "前書き",     // 4193965531860883258
	"doc-glossary":        "用語集",     // 6213469881011901533
	"doc-glossref":        "用語参照",    // 4446524499724042288
	"doc-index":           "索引",      // 7681220483256441252
	"doc-introduction":    "序論",      // 576709008726043716
	"doc-noteref":         "備考",      // 8105797009065549151
	"doc-notice":          "注記",      // 8057695513531652401
	"doc-pagebreak":       "改ページ",    // 2311842470354187719
	"doc-pagefooter":      "ページフッター", // 1823704031293214298
	"doc-pageheader":      "ページヘッダー", // 4293574643247337246
	"doc-pagelist":        "ページリスト",  // 2158401438286456825
	"doc-part":            "部",       // 8415319359811155763
	"doc-preface":         "序文",      // 7139483182332611405
	"doc-prologue":        "プロローグ",   // 3944740393230681990
	"doc-pullquote":       "引用",      // 1650423536718072820
	"doc-qna":             "Q＆A",     // 4384583879834880242
	"doc-subtitle":        "副題",      // 862370744433916922
	"doc-tip":             "ヒント",     // 7647456547678091388
	"doc-toc":             "目次",      // 860475260694818407
}

// voJapaneseChromeRoleWords are Chromium's Japanese words for voChromeRoleWords'
// internal roles it supplies; a colour or time input (AppKit's) and an
// <iframe>, <embed> or <object> (TetraLogical's "frame") keep English.
var voJapaneseChromeRoleWords = map[string]string{
	"SvgRoot":         "グラフィック",  // IDS_AX_ROLE_GRAPHIC 4151657705144244502
	"Date":            "日付選択ツール", // IDS_AX_ROLE_DATE 5516424706154626233
	"DescriptionList": "定義リスト",   // IDS_AX_ROLE_DESCRIPTION_LIST 8583702881314752957
	"MathMLMath":      "数式",      // IDS_AX_ROLE_MATH 9108370397979208512
}

// japaneseWording is LanguageJa's wording: Chromium's Japanese words over the
// English ones (the comment at the top of this file).
func japaneseWording() wording {
	return wording{
		roles: withRoles(roleWords, voJapaneseRoleWords),
		// VoiceOver's own state words: English, low confidence.
		checked: "checked", unchecked: "unchecked",
		menuChecked: voSelectMenuWords.checkmark[LanguageJa],
		chromeRoles: withRoles(voChromeRoleWords, voJapaneseChromeRoleWords),
		textFields: map[string]string{
			"email": "メール", // IDS_AX_ROLE_EMAIL 901834265349196618
			"tel":   "電話",  // IDS_AX_ROLE_TELEPHONE 4160057747563657758
			"url":   "URL", // IDS_AX_ROLE_URL 6281763101136022427
		},
		dateTimes: map[string]string{
			"datetime-local": "ローカル日時選択ツール", // IDS_AX_ROLE_DATE_TIME_LOCAL 8208673686607688524
			"week":           "週選択ツール",      // IDS_AX_ROLE_WEEK 3670698553867754311
			"month":          "月の選択ツール",     // IDS_AX_ROLE_MONTH 6696580792574109116
			"":               "日時選択ツール",     // IDS_AX_ROLE_DATE_TIME 2335594187091864976
		},
		// IDS_AX_ROLE_HEADING_WITH_LEVEL 3557673793733683882, "見出し <ph
		// name="HEADING_LEVEL" />". Low confidence, as for German, French and
		// Spanish: on the Mac VoiceOver adds the level to IDS_AX_ROLE_HEADING
		// ("見出し") in its own words, which Apple doesn't publish;
		// Chromium's own Japanese is used instead.
		headingLevel: "見出し %d",
		toggleButton: "切り替えボタン", // IDS_AX_ROLE_TOGGLE_BUTTON 10623998915015855
		// IDS_AX_ROLE_POP_UP_BUTTON 2759744352195237655, a <select>'s; a
		// button with a popup is taken to say it too, low confidence.
		popUpButton: "ポップアップ ボタン",
		// IDS_AX_ROLE_WEB_AREA 7740050170769002709. Low confidence, as for
		// German, French and Spanish: English VoiceOver says its own "web
		// content" here, and its own Japanese word isn't published.
		webArea: "HTML コンテンツ",
		// ui/strings/translations/auto_image_annotation_strings_ja.xtb, as
		// for German, French and Spanish; the role is the .grd's non-Windows
		// "Unlabeled image" string.
		unlabeledImage: struct{ prompt, role string }{
			prompt: "画像の説明がない場合に取得するには、コンテキスト メニューを開きます。", // IDS_AX_IMAGE_ELIGIBLE_FOR_ANNOTATION 7745230546936012372
			role:   "ラベルのない画像",                            // IDS_AX_UNLABELED_IMAGE_ROLE_DESCRIPTION 3685101356851116974
		},
		heard: map[string]string{
			"status": "ステータス", // IDS_AX_ROLE_STATUS 1930711995431081526
			"audio":  "音声",    // IDS_AX_ROLE_AUDIO 2723001399770238859
		},
	}
}
