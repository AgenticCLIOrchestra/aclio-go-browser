package preset

// VoiceOver in Korean (LanguageKo), as on a Mac whose system language is
// Korean, with Chrome. Built as Spanish and the 0.449.0 languages are
// (voiceover_es.go, voiceover_ja.go, and German's voiceover_de.go, whose
// comment says where each word comes from).
//
// Chrome hands VoiceOver its own role descriptions (accessibilityRoleDescription
// in ui/accessibility/platform/ax_platform_node_cocoa.mm): the IDS_AX_ROLE_*
// strings of ui/strings/ax_strings.grd, and IDS_AX_ROLE_WEB_AREA for the page
// itself. Their Korean is Chromium's
// ui/strings/translations/ax_strings_ko.xtb (BSD-licensed), keyed by the same
// grit fingerprint ids as Spanish's, given with each word below. High
// confidence that these are the words Chrome hands VoiceOver; Chromium's
// translations are kept as they are, oddities included
// ("항목" for a heading but "제목 2" for one with a level, the English
// "article", "log", "main", "marquee", "math", "note" and "tab", "지역" for a
// region, "상호 보완" for complementary content, "전환" for a switch, "도움말"
// for both a tooltip and a tip, "미주" for both an endnote and the endnotes,
// "출판사 이름" for a colophon).
//
// Everything else stays English, with low confidence, for the reasons and
// in the places German's comment gives: the roles AppKit names ("edit text",
// "outline", "tab group", "level indicator", "image", …), TetraLogical's
// recordings of English VoiceOver (voHeardWords but "status" and "audio"),
// and VoiceOver's own words: its states ("dimmed", "checked", …), popup
// words, counts and positions, voSelectMenuWords, voWords in the session and
// its hints, as Apple doesn't publish their Korean.
//
// The language's voice (Detect Languages, session/volanguage.go) follows
// it: English text is read in VoiceOver's English voice, "(voice: English)",
// Korean text in its own.

// voKoreanRoleWords are Chromium's Korean role descriptions for roleWords'
// roles (ax_strings_ko.xtb, by message id); a role not here keeps
// roleWords' English word, one AppKit or VoiceOver supplies.
var voKoreanRoleWords = map[string]string{
	"alert":         "알림",      // IDS_AX_ROLE_ALERT 9138385573473225930
	"alertdialog":   "알림 대화상자", // IDS_AX_ROLE_ALERT_DIALOG 1838681052457320736
	"application":   "애플리케이션",  // IDS_AX_ROLE_APPLICATION 3924558731517983934
	"article":       "article", // IDS_AX_ROLE_ARTICLE 1342835525016946179
	"banner":        "배너",      // IDS_AX_ROLE_BANNER 1359897965706325498
	"button":        "버튼",      // IDS_AX_ROLE_BUTTON 5643186887447432888
	"checkbox":      "체크박스",    // IDS_AX_ROLE_CHECK_BOX 2291999235780842123
	"columnheader":  "열 헤더",    // IDS_AX_ROLE_COLUMN_HEADER 727747134524199931
	"comment":       "댓글",      // IDS_AX_ROLE_COMMENT 492244087561876220
	"complementary": "상호 보완",   // IDS_AX_ROLE_COMPLEMENTARY 1188858454923323853
	"contentinfo":   "콘텐츠 정보",  // IDS_AX_ROLE_CONTENT_INFO 7214187073215825913
	"definition":    "정의",      // IDS_AX_ROLE_DEFINITION 3486220673238053218
	"deletion":      "삭제",      // IDS_AX_ROLE_CONTENT_DELETION 190587075670221089
	"dialog":        "대화상자",    // IDS_AX_ROLE_DIALOG 1281252709823657822
	"document":      "문서",      // IDS_AX_ROLE_DOCUMENT 9062295712474918030
	"feed":          "피드",      // IDS_AX_ROLE_FEED 663493177488814956
	"figure":        "그림",      // IDS_AX_ROLE_FIGURE 5406322316791861025
	"form":          "양식",      // IDS_AX_ROLE_FORM 4597532268155981612
	"grid":          "표",       // IDS_AX_ROLE_TABLE 3078740164268491126
	// IDS_AX_ROLE_HEADING 8597182159515967513, the word for a heading with no
	// level; a heading with one is headingLevel.
	"heading":       "항목",
	"insertion":     "삽입",      // IDS_AX_ROLE_CONTENT_INSERTION 6981594929165378967
	"link":          "링크",      // IDS_AX_ROLE_LINK 3040011195152428237
	"listbox":       "목록 상자",   // IDS_AX_ROLE_LIST_BOX 6023896073578205740
	"log":           "log",     // IDS_AX_ROLE_LOG 6637586476836377253
	"main":          "main",    // IDS_AX_ROLE_MAIN_CONTENT 8851136666856101339
	"mark":          "강조표시",    // IDS_AX_ROLE_MARK 5608153257855394627
	"marquee":       "marquee", // IDS_AX_ROLE_MARQUEE 1206619573307042055
	"math":          "math",    // IDS_AX_ROLE_MATH 9108370397979208512
	"menu":          "메뉴",      // IDS_AX_ROLE_MENU 966787709310836684
	"menubar":       "메뉴 표시줄",  // IDS_AX_ROLE_MENU_BAR 4248100235867064564
	"menuitem":      "메뉴 항목",   // IDS_AX_ROLE_MENU_ITEM 1018939186200882850
	"navigation":    "탐색",      // IDS_AX_ROLE_NAVIGATIONAL_LINK 9048119486235211610
	"note":          "note",    // IDS_AX_ROLE_NOTE 3086746722712840547
	"progressbar":   "진행률 표시기", // IDS_AX_ROLE_PROGRESS_INDICATOR 5034860022980953847
	"radio":         "라디오 버튼",  // IDS_AX_ROLE_RADIO 8461852803063341183
	"radiogroup":    "라디오 그룹",  // IDS_AX_ROLE_RADIO_GROUP 2896972712917208084
	"region":        "지역",      // IDS_AX_ROLE_REGION 1589122976691792535
	"rowheader":     "행 헤더",    // IDS_AX_ROLE_ROW_HEADER 512758898067543763
	"scrollbar":     "스크롤바",    // IDS_AX_ROLE_SCROLL_BAR 3960700977367013758
	"search":        "검색",      // IDS_AX_ROLE_SEARCH 479989351350248267
	"searchbox":     "검색어 입력란", // IDS_AX_ROLE_SEARCH_BOX, not Windows, 8053789581856978548
	"separator":     "분할선",     // IDS_AX_ROLE_SPLITTER 7891486169920085145
	"slider":        "슬라이더",    // IDS_AX_ROLE_SLIDER 1206693055195146388
	"spinbutton":    "증감자",     // IDS_AX_ROLE_SPIN_BUTTON, macOS, 6692633176391053278
	"status":        "상태",      // IDS_AX_ROLE_STATUS 1930711995431081526
	"suggestion":    "추천",      // IDS_AX_ROLE_SUGGESTION 7034405885550056553
	"switch":        "전환",      // IDS_AX_ROLE_SWITCH 3706100364254443312
	"tab":           "tab",     // IDS_AX_ROLE_TAB 7491962110804786152
	"table":         "표",       // IDS_AX_ROLE_TABLE 3078740164268491126
	"tabpanel":      "탭 패널",    // IDS_AX_ROLE_TAB_PANEL 4757246831282535685
	"term":          "용어",      // IDS_AX_ROLE_DESCRIPTION_TERM 3808586225841795776
	"timer":         "타이머",     // IDS_AX_ROLE_TIMER 3175736971608411871
	"toolbar":       "툴바",      // IDS_AX_ROLE_TOOLBAR 8433900881053900389
	"tooltip":       "도움말",     // IDS_AX_ROLE_TOOLTIP 6755330956360078551
	"treegrid":      "트리 격자",   // IDS_AX_ROLE_TREE_GRID 1821985195704844674
	"sectionheader": "섹션 헤더",   // IDS_AX_ROLE_SECTIONHEADER 7244618938296408319
	"sectionfooter": "섹션 바닥글",  // IDS_AX_ROLE_SECTIONFOOTER 2305998414066445040
	// WAI-ARIA Graphics.
	"graphics-document": "그래픽 문서", // IDS_AX_ROLE_GRAPHICS_DOCUMENT 7661956066982048809
	"graphics-object":   "그래픽 객체", // IDS_AX_ROLE_GRAPHICS_OBJECT 2657045182931379222
	"graphics-symbol":   "그래픽 기호", // IDS_AX_ROLE_GRAPHICS_SYMBOL 8550857728288566671
	// DPUB-ARIA: IDS_AX_ROLE_DOC_*.
	"doc-abstract":        "초록",      // 5631759159893697722
	"doc-acknowledgments": "감사의 말",   // 6453774872122745852
	"doc-afterword":       "후기",      // 6166809985690652833
	"doc-appendix":        "부록",      // 4668956016107839909
	"doc-backlink":        "뒤로 링크",   // 7529102961911894712
	"doc-biblioentry":     "참고문헌 항목", // 4912536737030637138
	"doc-bibliography":    "참고문헌",    // 6150588977291308318
	"doc-biblioref":       "참고문헌 참조", // 6820615603175220800
	"doc-chapter":         "장",       // 8808573423886751634
	"doc-colophon":        "출판사 이름",  // 689129560213475294
	"doc-conclusion":      "결론",      // 3920932319529768807
	"doc-cover":           "표지",      // 4742539557769756338
	"doc-credit":          "크레딧",     // 7353453495576941748
	"doc-credits":         "저작권 표시",  // 1335095011850992622
	"doc-dedication":      "헌정사",     // 8474886197722836894
	"doc-endnote":         "미주",      // 1211441953136645838
	"doc-endnotes":        "미주",      // 7405738980073107433
	"doc-epigraph":        "제명",      // 5093189678851173835
	"doc-epilogue":        "에필로그",    // 5143125788380636750
	"doc-errata":          "정오표",     // 8531739829932800271
	"doc-example":         "예시",      // 1907737156431278478
	"doc-footnote":        "각주",      // 9168329111483466115
	"doc-foreword":        "서문",      // 4193965531860883258
	"doc-glossary":        "용어설명",    // 6213469881011901533
	"doc-glossref":        "용어 참조",   // 4446524499724042288
	"doc-index":           "색인",      // 7681220483256441252
	"doc-introduction":    "소개",      // 576709008726043716
	"doc-noteref":         "참고 자료",   // 8105797009065549151
	"doc-notice":          "안내문",     // 8057695513531652401
	"doc-pagebreak":       "페이지 나누기", // 2311842470354187719
	"doc-pagefooter":      "페이지 바닥글", // 1823704031293214298
	"doc-pageheader":      "페이지 헤더",  // 4293574643247337246
	"doc-pagelist":        "페이지 목록",  // 2158401438286456825
	"doc-part":            "부",       // 8415319359811155763
	"doc-preface":         "머리말",     // 7139483182332611405
	"doc-prologue":        "프롤로그",    // 3944740393230681990
	"doc-pullquote":       "인용문",     // 1650423536718072820
	"doc-qna":             "Q&A",     // 4384583879834880242
	"doc-subtitle":        "부제",      // 862370744433916922
	"doc-tip":             "도움말",     // 7647456547678091388
	"doc-toc":             "목차",      // 860475260694818407
}

// voKoreanChromeRoleWords are Chromium's Korean words for voChromeRoleWords'
// internal roles it supplies; a colour or time input (AppKit's) and an
// <iframe>, <embed> or <object> (TetraLogical's "frame") keep English.
var voKoreanChromeRoleWords = map[string]string{
	"SvgRoot":         "그래픽",    // IDS_AX_ROLE_GRAPHIC 4151657705144244502
	"Date":            "날짜 선택기", // IDS_AX_ROLE_DATE 5516424706154626233
	"DescriptionList": "정의 목록",  // IDS_AX_ROLE_DESCRIPTION_LIST 8583702881314752957
	"MathMLMath":      "math",   // IDS_AX_ROLE_MATH 9108370397979208512
}

// koreanWording is LanguageKo's wording: Chromium's Korean words over the
// English ones (the comment at the top of this file).
func koreanWording() wording {
	return wording{
		roles: withRoles(roleWords, voKoreanRoleWords),
		// VoiceOver's own state words: English, low confidence.
		checked: "checked", unchecked: "unchecked",
		menuChecked: voSelectMenuWords.checkmark[LanguageKo],
		chromeRoles: withRoles(voChromeRoleWords, voKoreanChromeRoleWords),
		textFields: map[string]string{
			"email": "이메일",  // IDS_AX_ROLE_EMAIL 901834265349196618
			"tel":   "전화번호", // IDS_AX_ROLE_TELEPHONE 4160057747563657758
			"url":   "URL",  // IDS_AX_ROLE_URL 6281763101136022427
		},
		dateTimes: map[string]string{
			"datetime-local": "로컬 날짜 및 시간 선택도구", // IDS_AX_ROLE_DATE_TIME_LOCAL 8208673686607688524
			"week":           "주 선택도구",          // IDS_AX_ROLE_WEEK 3670698553867754311
			"month":          "월 선택 도구",         // IDS_AX_ROLE_MONTH 6696580792574109116
			"":               "날짜 및 시간 선택기",     // IDS_AX_ROLE_DATE_TIME 2335594187091864976
		},
		// IDS_AX_ROLE_HEADING_WITH_LEVEL 3557673793733683882, "제목 <ph
		// name="HEADING_LEVEL" />". Low confidence, as for German, French and
		// Spanish: on the Mac VoiceOver adds the level to IDS_AX_ROLE_HEADING
		// ("항목") in its own words, which Apple doesn't publish;
		// Chromium's own Korean is used instead.
		headingLevel: "제목 %d",
		toggleButton: "전환 버튼", // IDS_AX_ROLE_TOGGLE_BUTTON 10623998915015855
		// IDS_AX_ROLE_POP_UP_BUTTON 2759744352195237655, a <select>'s; a
		// button with a popup is taken to say it too, low confidence.
		popUpButton: "팝업 버튼",
		// IDS_AX_ROLE_WEB_AREA 7740050170769002709. Low confidence, as for
		// German, French and Spanish: English VoiceOver says its own "web
		// content" here, and its own Korean word isn't published.
		webArea: "HTML 콘텐츠",
		// ui/strings/translations/auto_image_annotation_strings_ko.xtb, as
		// for German, French and Spanish; the role is the .grd's non-Windows
		// "Unlabeled image" string.
		unlabeledImage: struct{ prompt, role string }{
			prompt: "누락된 이미지 설명을 확인하려면 컨텍스트 메뉴를 여세요.", // IDS_AX_IMAGE_ELIGIBLE_FOR_ANNOTATION 7745230546936012372
			role:   "라벨이 없는 이미지",                      // IDS_AX_UNLABELED_IMAGE_ROLE_DESCRIPTION 3685101356851116974
		},
		heard: map[string]string{
			"status": "상태",  // IDS_AX_ROLE_STATUS 1930711995431081526
			"audio":  "오디오", // IDS_AX_ROLE_AUDIO 2723001399770238859
		},
	}
}
