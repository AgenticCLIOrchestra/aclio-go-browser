package agent

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	aclio "github.com/agenticcliorchestra/aclio-go"
	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/nvdalocale"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
	"github.com/agenticcliorchestra/aclio-go/prompt"
)

// renderInitial renders req's template and returns it with the response
// schema the agent must answer with.
func renderInitial(req InitialRequest) (text, schema string, err error) {
	if strings.TrimSpace(req.Prompt) == "" {
		return "", "", errors.New("agent: Prompt is required (DefaultInitialPrompt is ours)")
	}
	if !strings.Contains(req.Prompt, PlaceholderTask) {
		return "", "", fmt.Errorf("agent: the initial prompt must contain %s, or the agent never sees the task", PlaceholderTask)
	}
	if strings.TrimSpace(req.Task) == "" {
		return "", "", errors.New("agent: Task is required")
	}
	pageState, schema, err := prepare(req.Preset, req.State, req.Request)
	if err != nil {
		return "", "", err
	}

	examples := req.Examples
	if examples == nil {
		examples = DefaultExamples()
	}

	text, err = render(req.Prompt, map[string]prompt.Param{
		"task":            prompt.Text(req.Task),
		"page_state":      prompt.Text(pageState),
		"response_schema": prompt.JSON(json.RawMessage(schema)),
		"examples":        prompt.Text(RenderExamples(ExamplesFor(req.Preset, examples))),
		"artifacts":       prompt.Text(artifactsGuide(req.Preset)),
		"screen_reader":   prompt.Text(screenReaderText(req.Preset)),
	})
	return text, schema, err
}

// renderSubsequent renders req's template and returns it with the response
// schema the agent must answer with.
func renderSubsequent(req SubsequentRequest) (text, schema string, err error) {
	if strings.TrimSpace(req.Prompt) == "" {
		return "", "", errors.New("agent: Prompt is required (DefaultSubsequentPrompt is ours)")
	}
	pageState, schema, err := prepare(req.Preset, req.State, req.Request)
	if err != nil {
		return "", "", err
	}
	performed := req.Performed
	if performed == nil {
		performed = []action.Performed{}
	}

	text, err = render(req.Prompt, map[string]prompt.Param{
		"performed_actions": prompt.JSON(performed),
		"page_state":        prompt.Text(pageState),
	})
	return text, schema, err
}

// prepare checks what every turn needs and returns the page description and
// the response schema, in the dialect of base.Provider (the one sent to it).
func prepare(p preset.Preset, st preset.State, base aclio.Request) (pageState, schema string, err error) {
	if err := preset.Validate(p); err != nil {
		return "", "", fmt.Errorf("agent: %w", err)
	}
	if err := checkDir(base.Dir); err != nil {
		return "", "", err
	}
	rel, err := relativeState(st, base.Dir)
	if err != nil {
		return "", "", err
	}
	s, err := ResponseSchema(p, aclio.SchemaDialect(base.Provider))
	if err != nil {
		return "", "", fmt.Errorf("agent: %w", err)
	}
	b, err := json.Marshal(s)
	if err != nil {
		return "", "", fmt.Errorf("agent: encoding the response schema: %w", err)
	}
	return p.Describe(rel), string(b), nil
}

// render binds only the params whose placeholder the template uses, so a
// custom template may leave any of them out. Any other placeholder left in the
// template is an error.
func render(tmpl string, params map[string]prompt.Param) (string, error) {
	used := make(map[string]prompt.Param, len(params))
	for key, p := range params {
		if strings.Contains(tmpl, "{"+key+"}") {
			used[key] = p
		}
	}
	res, err := prompt.Render(tmpl, used)
	if err != nil {
		return "", fmt.Errorf("agent: rendering prompt: %w", err)
	}
	if len(res.Unreplaced) > 0 {
		return "", fmt.Errorf("agent: prompt has unknown placeholders: %s", strings.Join(res.Unreplaced, ", "))
	}
	return res.LLM, nil
}

// screenReaderText explains the screen readers' output and the focused
// element when p perceives the focused element, and is empty otherwise, so
// an agent that hears no screen reader isn't told about one.
func screenReaderText(p preset.Preset) string {
	if !p.Perceive.Focused {
		return ""
	}
	text := strings.TrimSpace(screenReaderGuide)
	switch p.Language {
	case preset.LanguageDe:
		text += "\n\n" + voiceOverGermanGuide
	case preset.LanguageFr:
		text += "\n\n" + voiceOverFrenchGuide
	case preset.LanguageEs:
		text += "\n\n" + voiceOverSpanishGuide
	case preset.LanguageIt:
		text += "\n\n" + voiceOverItalianGuide
	case preset.LanguagePtBR:
		text += "\n\n" + voiceOverPortugueseGuide
	case preset.LanguageNl:
		text += "\n\n" + voiceOverDutchGuide
	case preset.LanguageJa:
		text += "\n\n" + voiceOverJapaneseGuide
	case preset.LanguageZhCN:
		text += "\n\n" + voiceOverChineseSimplifiedGuide
	case preset.LanguageZhTW:
		text += "\n\n" + voiceOverChineseTraditionalGuide
	case preset.LanguageKo:
		text += "\n\n" + voiceOverKoreanGuide
	case preset.LanguageRu:
		text += "\n\n" + voiceOverRussianGuide
	case preset.LanguageSv:
		text += "\n\n" + voiceOverSwedishGuide
	case preset.LanguagePl:
		text += "\n\n" + voiceOverPolishGuide
	}
	if code := nvdalocale.Code(p.NVDALocale); code != "en" {
		text += "\n\n" + fmt.Sprintf(nvdaLocaleGuide, code, voiceOverLanguageName(p.Language))
	}
	text += "\n\n" + nvdaProgressGuide
	if p.BrowserSpellcheckOff {
		text += "\n\n" + browserSpellcheckOffGuide
	}
	if p.VoiceOverHintsOff {
		text += "\n\n" + voiceOverHintsOffGuide
	}
	if p.VoiceOverBraille {
		text += "\n\n" + voiceOverBrailleGuide
	}
	if p.NVDABraille {
		text += "\n\n" + nvdaBrailleGuide
		if n := preset.NVDABrailleDisplaySize(p.NVDABrailleCells); n != preset.NVDABrailleDefaultCells {
			text += " " + fmt.Sprintf(`NVDA's braille display is %d cells wide here (40 by default): its window holds %d cells, and its routing keys are braille:routing1 to braille:routing%d.`, n, n, n)
		}
	}
	if g := voiceOverHintsDiffGuide(p); g != "" {
		text += "\n\n" + g
	}
	if p.VoiceOverSpeakSummary {
		text += "\n\n" + voiceOverSummaryGuide
	}
	if p.VoiceOverAutoSpeak {
		text += "\n\n" + voiceOverAutoSpeakGuide
	}
	switch p.VoiceOverPageLoading {
	case preset.VoiceOverPageLoadingPlayTone:
		text += "\n\n" + voiceOverPageLoadingToneGuide
	case preset.VoiceOverPageLoadingDoNothing:
		text += "\n\n" + voiceOverPageLoadingOffGuide
	}
	if g := voiceOverPunctuationGuide(p); g != "" {
		text += "\n\n" + g
	}
	if g := voiceOverPronunciationGuide(p); g != "" {
		text += "\n\n" + g
	}
	if g := voiceOverTextDiffGuide(p); g != "" {
		text += "\n\n" + g
	}
	if g := voiceOverAnnounceDiffGuide(p); g != "" {
		text += "\n\n" + g
	}
	if p.VoiceOverMuteSounds {
		text += "\n\n" + voiceOverMuteSoundsGuide
	}
	if p.VoiceOverMacSelectKeys {
		text += "\n\n" + voiceOverMacSelectKeysGuide
	}
	if p.VoiceOverMacColorPanel {
		text += "\n\n" + voiceOverMacColorPanelGuide
	}
	if p.VoiceOverDetectLanguagesOff {
		text += "\n\n" + fmt.Sprintf(voiceOverDetectLanguagesOffGuide, voiceOverLanguageName(p.Language))
	}
	if g := voiceOverWebDiffGuide(p); g != "" {
		text += "\n\n" + g
	}
	if g := voiceOverCommandsGuide(p); g != "" {
		text += "\n\n" + g
	}
	if g := voiceOverQuickNavDiffGuide(p); g != "" {
		text += "\n\n" + g
	}
	if g := voiceOverTrackpadDiffGuide(p); g != "" {
		text += "\n\n" + g
	}
	if g := voiceOverActivitiesGuide(p); g != "" {
		text += "\n\n" + g
	}
	if g := voiceOverNavDiffGuide(p); g != "" {
		text += "\n\n" + g
	}
	if g := nvdaSettingsDiffGuide(p); g != "" {
		text += "\n\n" + g
	}
	if preset.Allows(p, action.TypeNVDAChangeMode) {
		text += "\n\n" + nvdaModeGuide(p)
	}
	if preset.Allows(p, action.TypeVOGesture) {
		text += "\n\n" + fmt.Sprintf(voiceOverGestureGuide, action.TypeVOGesture)
	}
	if preset.Allows(p, action.TypeNVDATouch) {
		text += "\n\n" + fmt.Sprintf(nvdaTouchGuide, action.TypeNVDATouch)
	}
	if preset.Allows(p, action.TypePress) {
		text += "\n\n" + nvdaEditingGuide + "\n\n" + nvdaReportGuide + "\n\n" + voiceOverReportGuide + "\n\n" + nvdaReviewGuide + "\n\n" + nvdaSettingsKeysGuide +
			"\n\n" + nvdaExitGuide(p) + "\n\n" + nvdaElementsListGuide + "\n\n" + voiceOverKeysGuide + "\n\n" + voiceOverRotorGuide + "\n\n" + voiceOverFindGuide
		if g := nvdaSpeechGuide(p); g != "" {
			text += "\n\n" + g
		}
		if p.NVDAKeyboardLayout == preset.NVDAKeyboardLaptop {
			text += "\n\n" + nvdaLaptopGuide
		}
	}
	return text
}

// nvdaLocaleGuide tells an agent whose preset has NVDA speak another language
// (its code filled in) that NVDA's words aren't the English ones quoted.
const nvdaLocaleGuide = `NVDA speaks in its user's language here (NVDA's %q locale): its roles,
states, messages and key names are that language's, not the English words
quoted here, which only name them. Symbol names and spelling follow its voice's
language ("Trust voice's language", on by default): English with only English
voices installed. VoiceOver speaks %s. The page's own text is as the page
has it, in either.`

// voiceOverLanguageName is the language VoiceOver speaks with Preset.Language
// lang, in English: "English" for either English variant (and the zero
// value), "German", "French", "Spanish", "Italian", "Brazilian
// Portuguese", "Dutch", "Japanese", "Simplified Chinese", "Traditional
// Chinese", "Korean", "Russian", "Swedish", "Polish".
func voiceOverLanguageName(lang preset.Language) string {
	switch lang {
	case preset.LanguageDe:
		return "German"
	case preset.LanguageFr:
		return "French"
	case preset.LanguageEs:
		return "Spanish"
	case preset.LanguageIt:
		return "Italian"
	case preset.LanguagePtBR:
		return "Brazilian Portuguese"
	case preset.LanguageNl:
		return "Dutch"
	case preset.LanguageJa:
		return "Japanese"
	case preset.LanguageZhCN:
		return "Simplified Chinese"
	case preset.LanguageZhTW:
		return "Traditional Chinese"
	case preset.LanguageKo:
		return "Korean"
	case preset.LanguageRu:
		return "Russian"
	case preset.LanguageSv:
		return "Swedish"
	case preset.LanguagePl:
		return "Polish"
	}
	return "English"
}

// voiceOverGermanGuide tells an agent whose preset has VoiceOver speak German
// (Preset.Language "de") which of its words are German.
const voiceOverGermanGuide = `VoiceOver speaks German here, as on a Mac set to German: the role words Chrome hands it
are Chrome's German ones ("Überschrift 2" for a heading level 2, "Kästchen" for a checkbox, "Link", "Button",
"E-Mail", "Feld für den Suchtext", "HTML-Inhalte" for the page), not the English words quoted here, which only
name them. Words macOS and VoiceOver supply themselves stay English in its feed ("edit text", "outline row", "tab
group", states such as "selected", "dimmed" or "checked", counts such as "2 of 5", and its hints), as Apple doesn't
publish their German. Its own voice is German: German text is read with no "(voice: …)" marker, English text
gets "(voice: English)", and "(voice: German)" marks it switching back. NVDA's words are its own, apart from
VoiceOver's.`

// voiceOverFrenchGuide tells an agent whose preset has VoiceOver speak French
// (Preset.Language "fr") which of its words are French.
const voiceOverFrenchGuide = `VoiceOver speaks French here, as on a Mac set to French: the role words Chrome hands it
are Chrome's French ones ("titre 2" for a heading level 2, "case à cocher" for a checkbox, "Lien", "bouton",
"e-mail", "champ de recherche de texte", "Contenu HTML" for the page), not the English words quoted here, which
only name them. Words macOS and VoiceOver supply themselves stay English in its feed ("edit text", "outline row",
"tab group", states such as "selected", "dimmed" or "checked", counts such as "2 of 5", and its hints), as Apple
doesn't publish their French. Its own voice is French: French text is read with no "(voice: …)" marker, English
text gets "(voice: English)", and "(voice: French)" marks it switching back. NVDA's words are its own, apart from
VoiceOver's.`

// voiceOverSpanishGuide tells an agent whose preset has VoiceOver speak
// Spanish (Preset.Language "es") which of its words are Spanish.
const voiceOverSpanishGuide = `VoiceOver speaks Spanish here, as on a Mac set to Spanish: the role words Chrome hands it
are Chrome's Spanish ones ("encabezado 2" for a heading level 2, "casilla de verificación" for a checkbox, "enlace",
"botón", "correo electrónico", "campo para buscar texto", "Contenido HTML" for the page), not the English words
quoted here, which only name them. Words macOS and VoiceOver supply themselves stay English in its feed ("edit
text", "outline row", "tab group", states such as "selected", "dimmed" or "checked", counts such as "2 of 5", and
its hints), as Apple doesn't publish their Spanish. Its own voice is Spanish: Spanish text is read with no "(voice:
…)" marker, English text gets "(voice: English)", and "(voice: Spanish)" marks it switching back. NVDA's words are
its own, apart from VoiceOver's.`

// voiceOverItalianGuide tells an agent whose preset has VoiceOver speak
// Italian (Preset.Language "it") which of its words are Italian.
const voiceOverItalianGuide = `VoiceOver speaks Italian here, as on a Mac set to Italian: the role words Chrome hands it
are Chrome's Italian ones ("intestazione 2" for a heading level 2, "casella di controllo" for a checkbox, "link",
"pulsante", "email", "campo di testo della ricerca", "Contenuti HTML" for the page), not the English words quoted
here, which only name them. Words macOS and VoiceOver supply themselves stay English in its feed ("edit text",
"outline row", "tab group", states such as "selected", "dimmed" or "checked", counts such as "2 of 5", and its
hints), as Apple doesn't publish their Italian. Its own voice is Italian: Italian text is read with no "(voice: …)"
marker, English text gets "(voice: English)", and "(voice: Italian)" marks it switching back. NVDA's words are its
own, apart from VoiceOver's.`

// voiceOverPortugueseGuide tells an agent whose preset has VoiceOver speak
// Brazilian Portuguese (Preset.Language "pt-BR") which of its words are
// Portuguese.
const voiceOverPortugueseGuide = `VoiceOver speaks Brazilian Portuguese here, as on a Mac set to Portuguese (Brazil): the role
words Chrome hands it are Chrome's Brazilian Portuguese ones ("cabeçalho 2" for a heading level 2,
"caixa de seleção" for a checkbox, "link", "botão", "e-mail", "campo de texto da pesquisa", "Conteúdo HTML" for
the page), not the English words quoted here, which only name them. Words macOS and VoiceOver supply themselves
stay English in its feed ("edit text", "outline row", "tab group", states such as "selected", "dimmed" or
"checked", counts such as "2 of 5", and its hints), as Apple doesn't publish their Portuguese. Its own voice is
Portuguese: Portuguese text is read with no "(voice: …)" marker, English text gets "(voice: English)", and
"(voice: Portuguese)" marks it switching back. NVDA's words are its own, apart from VoiceOver's.`

// voiceOverDutchGuide tells an agent whose preset has VoiceOver speak Dutch
// (Preset.Language "nl") which of its words are Dutch.
const voiceOverDutchGuide = `VoiceOver speaks Dutch here, as on a Mac set to Dutch: the role words Chrome hands it are
Chrome's Dutch ones ("koptekst 2" for a heading level 2, "selectievakje" for a checkbox, "link", "knop", "e-mail",
"zoektekstveld", "HTML-content" for the page), not the English words quoted here, which only name them. Words macOS
and VoiceOver supply themselves stay English in its feed ("edit text", "outline row", "tab group", states such as
"selected", "dimmed" or "checked", counts such as "2 of 5", and its hints), as Apple doesn't publish their Dutch.
Its own voice is Dutch: Dutch text is read with no "(voice: …)" marker, English text gets "(voice: English)", and
"(voice: Dutch)" marks it switching back. NVDA's words are its own, apart from VoiceOver's.`

// voiceOverJapaneseGuide tells an agent whose preset has VoiceOver speak
// Japanese (Preset.Language "ja") which of its words are Japanese.
const voiceOverJapaneseGuide = `VoiceOver speaks Japanese here, as on a Mac set to Japanese: the role words Chrome hands it
are Chrome's Japanese ones ("見出し 2" for a heading level 2, "チェックボックス" for a checkbox, "リンク", "ボタン",
"メール", "検索テキスト欄", "HTML コンテンツ" for the page), not the English words quoted here, which only name them.
Words macOS and VoiceOver supply themselves stay English in its feed ("edit text", "outline row", "tab group",
states such as "selected", "dimmed" or "checked", counts such as "2 of 5", and its hints), as Apple doesn't publish
their Japanese. Its own voice is Japanese: Japanese text is read with no "(voice: …)" marker, English text gets
"(voice: English)", and "(voice: Japanese)" marks it switching back. NVDA's words are its own, apart from
VoiceOver's.`

// voiceOverChineseSimplifiedGuide tells an agent whose preset has VoiceOver
// speak Simplified Chinese (Preset.Language "zh-CN") which of its words are
// Chinese.
const voiceOverChineseSimplifiedGuide = `VoiceOver speaks Simplified Chinese here, as on a Mac set to Chinese, Simplified: the role
words Chrome hands it are Chrome's Simplified Chinese ones ("标题 2" for a heading level 2, "复选框" for a checkbox,
"链接", "按钮", "邮箱", "搜索文本字段", "HTML 内容" for the page), not the English words quoted here, which only name
them. Words macOS and VoiceOver supply themselves stay English in its feed ("edit text", "outline row", "tab group",
states such as "selected", "dimmed" or "checked", counts such as "2 of 5", and its hints), as Apple doesn't publish
their Chinese. Its own voice is Chinese: Chinese text, Simplified or Traditional, is read with no "(voice: …)"
marker, English text gets "(voice: English)", and "(voice: Chinese)" marks it switching back. NVDA's words are its
own, apart from VoiceOver's.`

// voiceOverChineseTraditionalGuide tells an agent whose preset has
// VoiceOver speak Traditional Chinese (Preset.Language "zh-TW") which of its
// words are Chinese.
const voiceOverChineseTraditionalGuide = `VoiceOver speaks Traditional Chinese here, as on a Mac set to Chinese, Traditional: the role
words Chrome hands it are Chrome's Traditional Chinese ones ("標題 2" for a heading level 2, "核取方塊" for a
checkbox, "連結", "按鈕", "電子郵件", "搜尋文字欄位", "HTML 內容" for the page), not the English words quoted here,
which only name them. Words macOS and VoiceOver supply themselves stay English in its feed ("edit text", "outline
row", "tab group", states such as "selected", "dimmed" or "checked", counts such as "2 of 5", and its hints), as
Apple doesn't publish their Chinese. Its own voice is Chinese: Chinese text, Traditional or Simplified, is read with
no "(voice: …)" marker, English text gets "(voice: English)", and "(voice: Chinese)" marks it switching back.
NVDA's words are its own, apart from VoiceOver's.`

// voiceOverKoreanGuide tells an agent whose preset has VoiceOver speak
// Korean (Preset.Language "ko") which of its words are Korean.
const voiceOverKoreanGuide = `VoiceOver speaks Korean here, as on a Mac set to Korean: the role words Chrome hands it are
Chrome's Korean ones ("제목 2" for a heading level 2, though a heading with no level is "항목", "체크박스" for a
checkbox, "링크", "버튼", "이메일", "검색어 입력란", "HTML 콘텐츠" for the page), not the English words quoted here,
which only name them. Words macOS and VoiceOver supply themselves stay English in its feed ("edit text", "outline
row", "tab group", states such as "selected", "dimmed" or "checked", counts such as "2 of 5", and its hints), as
Apple doesn't publish their Korean. Its own voice is Korean: Korean text is read with no "(voice: …)" marker,
English text gets "(voice: English)", and "(voice: Korean)" marks it switching back. NVDA's words are its own,
apart from VoiceOver's.`

// voiceOverRussianGuide tells an agent whose preset has VoiceOver speak
// Russian (Preset.Language "ru") which of its words are Russian.
const voiceOverRussianGuide = `VoiceOver speaks Russian here, as on a Mac set to Russian: the role words Chrome hands it are
Chrome's Russian ones ("заголовок 2" for a heading level 2, "флажок" for a checkbox, "ссылка", "кнопка",
"электронная почта", "поле поиска", "HTML-содержание" for the page), not the English words quoted here, which only
name them. Words macOS and VoiceOver supply themselves stay English in its feed ("edit text", "outline row", "tab
group", states such as "selected", "dimmed" or "checked", counts such as "2 of 5", and its hints), as Apple doesn't
publish their Russian. Its own voice is Russian: Russian text is read with no "(voice: …)" marker, English text
gets "(voice: English)", and "(voice: Russian)" marks it switching back. NVDA's words are its own, apart from
VoiceOver's.`

// voiceOverSwedishGuide tells an agent whose preset has VoiceOver speak
// Swedish (Preset.Language "sv") which of its words are Swedish.
const voiceOverSwedishGuide = `VoiceOver speaks Swedish here, as on a Mac set to Swedish: the role words Chrome hands it are
Chrome's Swedish ones ("rubrik 2" for a heading level 2, "kryssruta" for a checkbox, "länk", "knapp", "e-post",
"fält för söktext", "HTML-innehåll" for the page), not the English words quoted here, which only name them. Words
macOS and VoiceOver supply themselves stay English in its feed ("edit text", "outline row", "tab group", states such
as "selected", "dimmed" or "checked", counts such as "2 of 5", and its hints), as Apple doesn't publish their
Swedish. Its own voice is Swedish: Swedish text is read with no "(voice: …)" marker, English text gets "(voice:
English)", and "(voice: Swedish)" marks it switching back. NVDA's words are its own, apart from VoiceOver's.`

// voiceOverPolishGuide tells an agent whose preset has VoiceOver speak
// Polish (Preset.Language "pl") which of its words are Polish.
const voiceOverPolishGuide = `VoiceOver speaks Polish here, as on a Mac set to Polish: the role words Chrome hands it are
Chrome's Polish ones ("nagłówek 2" for a heading level 2, "pole wyboru" for a checkbox, "link", "przycisk",
"e-mail", "pole tekstowe wyszukiwania", "Treść HTML" for the page), not the English words quoted here, which only
name them. Words macOS and VoiceOver supply themselves stay English in its feed ("edit text", "outline row", "tab
group", states such as "selected", "dimmed" or "checked", counts such as "2 of 5", and its hints), as Apple doesn't
publish their Polish. Its own voice is Polish: Polish text is read with no "(voice: …)" marker, English text gets
"(voice: English)", and "(voice: Polish)" marks it switching back. NVDA's words are its own, apart from VoiceOver's.`

// voiceOverKeysGuide explains VoiceOver's keys and its VoiceOver cursor, for
// a preset that allows pressing keys.
const voiceOverKeysGuide = `VoiceOver's keys are written VO+ (VoiceOver's Control-Option): press
"VO+ArrowRight" to hear what a VoiceOver user hears reading the page with the
VoiceOver cursor, item by item in DOM order, text, headings and images
included, images only with alt text (Tab only reaches what can be focused).
VO+ArrowRight / VO+ArrowLeft move to the next / previous item in the page:
coming to a list, table, group or landmark they say it first ("list",
"2 items"), then go on into its items and out after its last, as VoiceOver
interacts with a web page's groups automatically. VO+Shift+ArrowRight /
VO+Shift+ArrowLeft move to the next / previous item at the same level,
stepping over groups; VO+Home / VO+End go to the first / last item there,
VO+Shift+Home / VO+Shift+End (or VO+Command+Home / VO+Command+End) to the
first / last item of the page.
VO+Shift+ArrowDown interacts with the group under the cursor (moves in
among its items), VO+Shift+ArrowUp stops ("out of list").
VO+Space performs the item's default action (clicks it). VO+Shift+Space
clicks the mouse at the item's centre (real pointer events; again right away,
a double-click). VO+Return selects (clicks) an option, list or menu item.
VO+Backslash opens or closes a disclosure triangle (a summary, or an element
with aria-expanded). VO+Command+Slash reads the item's additional content (its
aria-describedby / aria-description text, as "description" and the text).
VO+Shift+L describes an image (its name; real VoiceOver describes it
with Apple Intelligence; whether it also reads the alt text isn't documented). VO+Shift+R opens the image
recognition menu (Image Description, as VO+Shift+L; Screen Description and Ask
About Image aren't simulated). VO+Command+Space opens the item's
Actions menu (Press, Increment / Decrement, Show menu, as the item has them,
then one action per aria-actions target, named by it: Return clicks the target):
ArrowUp / ArrowDown move through it, Return performs, Escape closes, and keys
go to it while it is open. VO+Shift+Escape, and VO+Shift+ArrowUp at the page's
top level, leave the web area for Chrome's window ("out of web content"): there
VO+ArrowRight / VO+ArrowLeft move among the tab strip, the toolbar and the web
area, VO+Shift+ArrowDown interacts with the tab strip or toolbar (VO+Space
activates a tab, presses Back, Forward or Reload, focuses the address bar) or,
on the web area, goes back into the page.
VO+Shift+S starts scroll mode (arrows scroll, PageUp / PageDown a page,
Shift+PageUp / Shift+PageDown horizontally; Escape or Fn+Tab stops).
VO+A reads from the
VoiceOver cursor to the end, VO+B from the top of the page to the cursor
(which stays). VO+L / VO+P / VO+S / VO+W / VO+C read the line,
paragraph, sentence, word and character there; VO+W again spells the word,
VO+C again says the character phonetically ("alpha"). VO+T says the
attributes of the text there ("16 point, bold": size, bold, italic, underline,
strikethrough, a colour other than black; no font name). VO+Command+PageDown /
VO+Command+PageUp read the next / previous sentence, going on past the
paragraph; VO+Shift+PageDown / VO+Shift+PageUp the next / previous paragraph,
the cursor moving to its first item (a boundary sound at the first or last).
VO+Shift+A selects the text of the item in the VoiceOver cursor (in a focused
text field, all its text) and says it, then "selected". VO+Shift+I reads
the page's statistics, each rotor list with items counted ("The Shop page has 3 headers 12 links 2 form controls 4 landmarks"). In a table,
VO+Shift+ArrowDown lands on its first cell; then VO+ArrowRight / VO+ArrowLeft
move along the row (a blank column, nothing in any cell, is a stop at the
table verbosity High, the default, and passed over at Medium or Low: the
"table" level of Additional options, else the default speech verbosity;
medium-low confidence; walked into with VO+ArrowRight instead, they walk on
through the rows and out) and VO+ArrowDown /
VO+ArrowUp down and up the column, each cell said with the header that
changed and "row 3 of 3, column 2 of 3"; VO+Home / VO+End go to the first /
last cell, VO+Command+Y / VO+Command+Shift+Y to the next / previous column.
In a cell VO+R says the row header (twice: reads the row on from the cursor),
VO+C the column header (twice: reads the column down), VO+Shift+T the row
and column numbers (twice: the table's size, "3 columns, 3 rows"). VO+|
jumps to the sort button in the cell's column header (VO+Space presses it);
when the cell's row has a row header too it opens a small header menu instead
(the column header, then the row header, each said with its role:
VO+ArrowRight / VO+ArrowLeft move, Space or Return goes to that header's
sort button, Escape closes; keys go to it while it is open), and VO+| again
on the sort button or its header goes back to the cell. The
VoiceOver cursor is VoiceOver's own, apart from NVDA's: landing on a focusable item focuses it
(that focus change is announced by both readers, as any is), and moving focus
(Tab) brings the cursor there; the rotor (below) moves the same cursor. A VO+
key goes to VoiceOver alone: it never reaches the page, NVDA ignores it, and
what it says is in VoiceOver's feed only, but for a focus change it makes.
VO+Y turns VoiceOver's Braille Keyboard Input on or off: while it is on (and
NVDA isn't in browse mode) the home-row keys f d s j k l a ; are braille dots
1-8 pressed together as one key ("f+j"): without Space a chord types a
braille character into the focused text field ("f+j" types "c"), with Space
it is a braille command ("j+Space" the next item, "f+d+Space" Escape).
VoiceOver is a separate program: it stays on, and its keys work, whatever
NVDA's mode.`

// nvdaProgressGuide explains NVDA's progress bar updates.
const nvdaProgressGuide = `When a progress bar's value changes, NVDA beeps, its pitch rising with the
percentage: shown as "(sound: progress beep 40%)", one for each percent it
moved.`

// browserSpellcheckOffGuide tells an agent whose preset turns Chrome's spell
// checker off that neither NVDA nor VoiceOver hears markers of it.
const browserSpellcheckOffGuide = `Chrome's spell checker is off here: NVDA reports no spelling errors, and
VoiceOver no misspelled words, in the words typed or read in editable fields,
only those the page itself marks.`

// voiceOverBrailleGuide tells an agent whose preset turns on VoiceOver's
// braille display output (preset.Preset's VoiceOverBraille) what it shows.
const voiceOverBrailleGuide = `VoiceOver shows each item its cursor or focus lands on on a braille display
here, given as "VoiceOver braille: …" after what VoiceOver said: the parts it
speaks of each item, with aria-braillelabel in place of the name and
aria-brailleroledescription in place of the role word. Unless the preset
turns VoiceOver Utility's "Show multiple items" off, the line also has the
items beside it on the same visual line of the page, with a second row of ⣀
(dots 7 and 8) under the cursor's item; ⢀ and ⡀ (dots 8 and 7) either side
of a text field's insertion point. With Braille Keyboard Input on (VO+Y),
d+Space and k+Space pan the display left and right, a word never split, on
to the previous or next line at either end, without moving the VoiceOver
cursor.`

// nvdaBrailleGuide tells an agent whose preset turns on NVDA's braille
// display output (preset.Preset's NVDABraille) what it shows.
const nvdaBrailleGuide = `NVDA shows what it reports on a braille display here, given as "NVDA braille:
…" after what NVDA said: on focus the ancestors that changed and the focused
object, in browse mode the line at the caret (by line, quick navigation and
say all), in a focused text field after each key that types, deletes, moves the
caret or selects its line at the caret again, with its review cursor the line
or object reviewed, and as messages live region text and what NVDA
says of a command ("no next heading", "Pass next key through", "caps lock
on"). A message stays 4 seconds, or until the
next thing shown after a key. It is worded as NVDA's braille is: abbreviated
roles ("btn", "lnk", "edt", "h2", "lst end"), state cells (⣏⣿⣹ checked, ⣏⣀⣹
not checked, ⣏⣸⣹ half checked), and the author's aria-brailleroledescription
in place of the role. NVDA never reads aria-braillelabel.

The display is 40 cells wide: you are given only the window it shows, a long
line cut at a word with the rest a scroll away. A second row marks the cursor
under its cell: ⣀ (dots 7 and 8) for a text field's caret, browse mode's caret
and each selected cell, ⢀ (dot 8) for the review cursor. Press its keys as
keys: braille:scrollForward and braille:scrollBack pan the window (past either
end to the next or previous line), braille:routing1 to braille:routing40 route
to that cell (moving a field's caret, browse mode's caret or the review cursor
there, silently; on the cursor's own cell, or on an object with an action, they activate it),
braille:previousLine and braille:nextLine move by line silently,
braille:toFocus shows the focus again. Two or more routing keys at once,
braille:routing3+routing9, select the text from the first cell up to the last
(in browse mode or a focused field) and NVDA says what is selected;
braille:reportFormatting3 says the formatting of the text under that cell, as
NVDA+F does. Its braille keyboard types: braille:dots1+2
presses those dots (uncontracted English braille), braille:space a space,
braille:dot7 erases the last cell, braille:dot8 enters, braille:dot7+8 translates
what is pending. braille:toggleControl (also toggleShift, toggleAlt,
toggleWindows, toggleNVDAKey, toggleControlShift, toggleAltShift,
toggleWindowsShift, toggleNVDAKeyShift, toggleControlAlt,
toggleControlAltShift) holds that modifier for the next character typed on the
braille keyboard, which then is pressed as a shortcut (braille:toggleControl
then braille:dots1 is Control+A); pressed again it lets go. The keys do nothing
while NVDA sleeps.`

// voiceOverHintsOffGuide tells an agent whose preset turns VoiceOver's hints
// off that it won't hear them.
const voiceOverHintsOffGuide = `VoiceOver's hints are off here: it speaks no instructions or help tag after a
pause on an item. VO+Shift+N and VO+Shift+H still read them.`

// voiceOverHintsDiffGuide says which of VoiceOver's other Verbosity > Hints
// settings p sets apart from the defaults ("Speak instructions for using the
// item in the VoiceOver cursor", "When an item has a help tag", "When an
// item has custom actions", "When an item has more content", "Append
// phonetic pronunciation to single characters"), "" for none. The
// instructions, help tag and custom actions settings aren't named when the
// hints are off altogether.
func voiceOverHintsDiffGuide(p preset.Preset) string {
	var lines []string
	// What is left of the hint with the instructions off: the custom
	// actions item, as its own setting has it.
	actions := ""
	switch p.VoiceOverCustomActions {
	case preset.VoiceOverCustomActionsDoNothing:
	case preset.VoiceOverCustomActionsPlaySound:
		actions = `"` + preset.VoiceOverActionsSound + `" for an item with custom actions (aria-actions)`
	default:
		actions = `"` + preset.VoiceOverActionsAvailable + `" for an item with custom actions (aria-actions)`
	}
	if !p.VoiceOverHintsOff && p.VoiceOverInstructionsOff && p.VoiceOverHelpTags == preset.VoiceOverHelpTagsDoNothing {
		if actions == "" {
			lines = append(lines, "VoiceOver speaks no hint after a pause here (no instructions, no help tag): VO+Shift+N and VO+Shift+H still read them.")
		} else {
			lines = append(lines, "VoiceOver speaks no hint after a pause here (no instructions, no help tag), but for "+actions+": VO+Shift+N and VO+Shift+H still read them.")
		}
	} else if !p.VoiceOverHintsOff {
		if p.VoiceOverInstructionsOff {
			also := ""
			if actions != "" {
				also = " (and " + actions + ")"
			}
			lines = append(lines, "VoiceOver speaks no instructions here: its hint after a pause on an item has only the item's help tag (a title)"+also+", not where the item is, how to use it or its access key. VO+Shift+N still reads the whole hint.")
		}
		switch p.VoiceOverHelpTags {
		case preset.VoiceOverHelpTagsDoNothing:
			lines = append(lines, "VoiceOver's hint after a pause leaves out the item's help tag (a title) here: VO+Shift+H still reads it.")
		case preset.VoiceOverHelpTagsSpeakNotification:
			lines = append(lines, `VoiceOver's hint after a pause has "`+preset.VoiceOverHelpTagNotification+`" in place of the item's help tag (a title) here: VO+Shift+H reads it.`)
		}
	}
	if !p.VoiceOverHintsOff {
		switch p.VoiceOverCustomActions {
		case preset.VoiceOverCustomActionsDoNothing:
			lines = append(lines, `VoiceOver's hint after a pause leaves out "`+preset.VoiceOverActionsAvailable+`" for an item with custom actions (aria-actions) here: VO+Shift+N still says it, and VO+Command+Space still lists the actions.`)
		case preset.VoiceOverCustomActionsPlaySound:
			lines = append(lines, `VoiceOver's hint after a pause plays "`+preset.VoiceOverActionsSound+`" in place of "`+preset.VoiceOverActionsAvailable+`" for an item with custom actions (aria-actions) here: VO+Command+Space lists the actions.`)
		}
	}
	// "When an item has more content": no effect on Chrome's description
	// (high importance), and not part of the hint, so named with the hints off too.
	if more := p.VoiceOverMoreContent; more == preset.VoiceOverMoreContentDoNothing || more == preset.VoiceOverMoreContentPlaySound {
		lines = append(lines, `VoiceOver's "When an item has more content" is `+moreContentName(more)+` here, which doesn't change what it says: Chrome marks an item's aria-describedby / aria-description text high importance, so VoiceOver still says it with the item (low confidence: Apple doesn't say whether the setting applies to it). VO+Command+Slash reads it too.`)
	}
	if p.VoiceOverPhoneticCharacters {
		lines = append(lines, `VoiceOver appends the phonetic word to each single character it says here (typed, deleted or passed in a field, VO+C, VO+W spelling): "a alpha", "1 one"; punctuation and spaces as before.`)
	}
	return strings.Join(lines, "\n")
}

// voiceOverSummaryGuide tells an agent whose preset turns on VoiceOver's
// "Speak webpage summary" what it hears when a page loads.
const voiceOverSummaryGuide = `VoiceOver's webpage summary is on here: when a page loads, after its title and
"web content", VoiceOver says how many items each of its rotor's lists has
there, leaving out the empty ones ("The Shop page has 3 headers 12 links 2
window spots 1 form control").`

// voiceOverAutoSpeakGuide tells an agent whose preset turns on VoiceOver's
// "Automatically speak the webpage" what it hears when a page loads.
const voiceOverAutoSpeakGuide = `VoiceOver automatically speaks the webpage here: when a page loads, after its
title, VoiceOver reads the page from the top as VO+A does, and its VoiceOver
cursor ends on the last item read.`

// voiceOverPageLoadingToneGuide and voiceOverPageLoadingOffGuide tell an
// agent whose preset sets VoiceOver's "While a webpage loads" to Play Tone
// or Do Nothing what it hears while a page loads, in place of the progress
// the screen reader guide describes.
const (
	voiceOverPageLoadingToneGuide = `While a page loads, VoiceOver plays a tone here, "(sound: page loading tone)",
about once a second, instead of saying how much has loaded.`
	voiceOverPageLoadingOffGuide = `While a page loads, VoiceOver says nothing here: it doesn't say how much has
loaded.`
)

// voiceOverMuteSoundsGuide is the screen reader guide's note for a preset
// with VoiceOver Utility's Sound > "Mute sound effects" on.
const voiceOverMuteSoundsGuide = `VoiceOver's sound effects are muted here (VoiceOver Utility's "Mute sound
effects"): VoiceOver plays none of its "(sound: …)" items, neither its sounds (boundary, not found, interact, secure
character, …) nor the tones its "Play Tone" settings play (link, attribute, status, page loading, indentation, help
tag, …), so VO+ArrowRight past the last item says nothing. Its speech is unchanged, and NVDA's sounds and beeps still
play. An action's result words it the same way: where VoiceOver would play a sound, it says VoiceOver says nothing.`

// voiceOverMacSelectKeysGuide is the screen reader guide's note for a preset
// with VoiceOverMacSelectKeys on.
const voiceOverMacSelectKeysGuide = `Native dropdowns (` + "`<select>`" + `) take a Mac's keys here, not
Windows': on a closed dropdown, ArrowUp, ArrowDown, Space, F4 and Alt+ArrowUp / ArrowDown open its menu, and
VoiceOver says "menu", its count of items and the highlighted option ("menu, 3 items, Medium, checkmark"), as on a
Mac; the value stays until you choose an option in the open menu (arrow keys, then Enter). ArrowLeft, ArrowRight,
Home, End, PageUp and PageDown don't change a closed dropdown (they scroll the page), and Enter doesn't open it (it
submits its form, if the form has an enabled submit button). NVDA hears the same page, as if it ran on a Mac.`

// voiceOverMacColorPanelGuide is the screen reader guide's note for a preset
// with VoiceOverMacColorPanel on.
const voiceOverMacColorPanelGuide = `Colour inputs (` + "`<input type=\"color\">`" + `) open a Mac's colour picker here, not
Windows' Color dialog: AppKit's Colors panel, which VoiceOver announces as "Colors", "window". It has Red, Green and
Blue sliders (0 to 255; Tab moves between them, the arrow keys change the focused one by 1) and a "Hex Color #"
field (type six hex digits, then Return); these control names are low confidence. There is no OK and no Cancel:
each change gives the input its colour at once and fires ` + "`input`" + ` on the page. Command+W or Escape closes
the panel, and so does a click on the page; closing fires ` + "`change`" + ` once if the colour changed, and
VoiceOver reads the page's focus again. Other page actions fail while the panel is open.
NVDA hears the same panel and page, in its own words, as if it ran on a Mac.`

// voiceOverDetectLanguagesOffGuide is the screen reader guide's note for a
// preset with VoiceOver Utility's Speech > Voices > "Detect Languages" off.
const voiceOverDetectLanguagesOffGuide = `VoiceOver's "Detect Languages" is off here: VoiceOver reads all text in its own
(%s) voice, whatever the page's lang says, so its feed has no "(voice: …)" markers and can't tell you whether
text in another language is marked with its lang. NVDA's language switching is unchanged.`

// voiceOverPunctuationGuide tells an agent whose preset sets VoiceOver's
// punctuation level to All or None, or to one of its custom punctuation
// groups, how that changes VoiceOver's text, and names the groups the
// Verbosity rotor offers; "" at Some, the default, which the screen reader
// guide describes, without groups.
func voiceOverPunctuationGuide(p preset.Preset) string {
	text := ""
	level := p.VoiceOverPunctuation
	if g, ok := preset.VoiceOverPunctuationGroupOf(p.VoiceOverPunctuationGroups, level); ok {
		text = voiceOverPunctuationGroupGuide(g)
	} else {
		text = voiceOverPunctuationLevelGuide(level)
	}
	if len(p.VoiceOverPunctuationGroups) > 0 {
		names := make([]string, len(p.VoiceOverPunctuationGroups))
		for i, g := range p.VoiceOverPunctuationGroups {
			names[i] = strconv.Quote(g.Name)
		}
		if text != "" {
			text += "\n"
		}
		text += "VoiceOver's Verbosity rotor (VO+V) lists the custom punctuation groups " + strings.Join(names, ", ") + " after None."
	}
	return text
}

// voiceOverPronunciationGuide tells an agent whose preset sets VoiceOver's
// Speech > Pronunciation substitutions what each one says in place of its
// text; "" for none.
func voiceOverPronunciationGuide(p preset.Preset) string {
	if len(p.VoiceOverPronunciations) == 0 {
		return ""
	}
	subs := make([]string, len(p.VoiceOverPronunciations))
	for i, e := range p.VoiceOverPronunciations {
		subs[i] = strconv.Quote(strings.TrimSpace(e.Text)) + " is said as " + strconv.Quote(strings.TrimSpace(e.Substitution))
		if e.IgnoreCase {
			subs[i] += " (ignoring case)"
		}
	}
	return `VoiceOver has pronunciation substitutions here (VoiceOver Utility's Speech > Pronunciation): ` + strings.Join(subs, "; ") + `.
They change the page's text VoiceOver reads (whole words, by case unless ignoring it; a symbol wherever it is), before
its punctuation level, not its own wording (role words, hints, counts) nor a single character it names alone (VO+C,
a typed character), so VoiceOver's feed doesn't show that text as written. NVDA reads it as written.`
}

// voiceOverPunctuationLevelGuide is voiceOverPunctuationGuide's text for a
// built-in level: All or None, "" for Some.
func voiceOverPunctuationLevelGuide(level preset.VoiceOverPunctuation) string {
	switch level {
	case preset.VoiceOverPunctuationAll:
		return `VoiceOver's punctuation level is All here: it names sentence punctuation too,
"comma", "period", "question mark", "apostrophe", "left paren" and the rest, so
"Stop, look." is "Stop comma look period".`
	case preset.VoiceOverPunctuationNone:
		return `VoiceOver's punctuation level is None here: it drops keyboard and math symbols
instead of naming them, so "a+b@x.com" is "a b x.com"; sentence punctuation stays.`
	}
	return ""
}

// voiceOverPunctuationGroupGuide is voiceOverPunctuationGuide's text for
// the custom punctuation group g: its base level and its entries.
func voiceOverPunctuationGroupGuide(g preset.VoiceOverPunctuationGroup) string {
	base := g.Base
	if base == "" {
		base = preset.VoiceOverPunctuationSome
	}
	label := map[preset.VoiceOverPunctuation]string{
		preset.VoiceOverPunctuationAll:  "All",
		preset.VoiceOverPunctuationSome: "Some",
		preset.VoiceOverPunctuationNone: "None",
	}[base]
	var entries []string
	for _, e := range g.Entries {
		switch e.Action {
		case preset.VoiceOverPunctuationReplace:
			entries = append(entries, fmt.Sprintf("%q is said as %q", e.Symbol, strings.TrimSpace(e.Replacement)))
		case preset.VoiceOverPunctuationRemove:
			entries = append(entries, fmt.Sprintf("%q is removed", e.Symbol))
		case preset.VoiceOverPunctuationIgnore:
			entries = append(entries, fmt.Sprintf("%q is ignored (left unnamed, as written)", e.Symbol))
		}
	}
	text := fmt.Sprintf("VoiceOver's punctuation is the custom group %q here, based on %s: every symbol\nwithout an entry is spoken as at %s", g.Name, label, label)
	if len(entries) > 0 {
		text += "; " + strings.Join(entries, ", ")
	}
	return text + ". Single characters (VO+C, a character typed) keep their names."
}

// nvdaSettingsKeysGuide explains the keys that toggle NVDA's settings, for a
// preset that allows pressing keys.
const nvdaSettingsKeysGuide = `NVDA's setting keys, in every mode: NVDA+5 turns NVDA's reporting of live
regions off and on ("report dynamic content changes off"; an alert is still
spoken), NVDA+6 whether moving the browse mode cursor moves the review cursor,
NVDA+7 whether focus moves the navigator object, NVDA+U cycles progress
bar updates: beeps (the default), beeps and speech ("40 percent", every 10
percent), none, speech, and NVDA+M turns mouse tracking off and on (on, a
hover action makes NVDA speak the text under the pointer). Numpad Slash /
Numpad Star click the left / right mouse button where the pointer is;
NVDA+Numpad Slash moves the pointer to the review cursor, and NVDA+Numpad
Star makes the object under the pointer the navigator object.`

// nvdaExitGuide explains exiting and restarting NVDA (NVDA+Q), for a preset
// that allows pressing keys, and how p lets NVDA start again.
func nvdaExitGuide(p preset.Preset) string {
	again := `Nothing starts it again in this session (Control+Alt+N, the desktop
shortcut, isn't simulated and reaches the page).`
	if preset.Allows(p, action.TypeNVDAChangeMode) {
		again = fmt.Sprintf(`No key starts it again (Control+Alt+N, the desktop shortcut, isn't
simulated and reaches the page): an %s action does, as a restart, then sets the
mode you asked for.`, action.TypeNVDAChangeMode)
	}
	return `NVDA+Q (or the NVDA menu's Exit, NVDA+N) opens NVDA's Exit dialog: Up and Down
arrow choose Exit or Restart (the two "Restart with …" choices restart it the
same way here), Enter is OK, Escape Cancel. OK on Exit really exits NVDA, as
NVDA+Q does at once with "Show exit options when exiting NVDA" off: it saves
its configuration first if "Save configuration when exiting NVDA" is on, plays its exit
sound ("(sound: exit)"), and is then no longer running: it says nothing at all
(no focus, typing or live region), and every key reaches the page as pressed,
the snapshot reminding you each turn. ` + again + ` OK on Restart starts a new
NVDA ("(sound: exit)", "(sound: start)") with only its saved configuration
(unsaved changes are kept only if "Save configuration when exiting NVDA" is on): sleep
mode, the temporary speech dictionary, a screen curtain enabled until restart,
the speech mode and NVDA+X's last speech are reset, every tab's browse mode
cursor starts anew, and NVDA reads the page as it does a page it meets the
first time. VoiceOver, a separate program, is never affected.`
}

// nvdaElementsListGuide explains NVDA's Elements List, for a preset that
// allows pressing keys.
const nvdaElementsListGuide = `NVDA+F7 opens NVDA's Elements List, a dialog of NVDA's own that gets your keys
until it closes: focus starts in a tree of the page's links (or the type you
used last), on the one at or before NVDA's cursor. Shift+Tab reaches the
"Type:" radio buttons (arrows choose Links, Headings, Form fields, Buttons or
Landmarks; Alt+K, Alt+H, Alt+F, Alt+B, Alt+D too), Tab the "Filter by:" field
(type to keep only the elements containing that text) and the Activate, Move to
and Cancel buttons. In the tree, the arrows move (headings are nested by level)
and typing a letter jumps to the next element starting with it. Enter
activates a link or button, or moves NVDA's cursor to any other element and
reads it; Escape closes the dialog.

In browse mode, NVDA+Control+F opens NVDA's Find dialog, which also gets your
keys: type the text (it replaces the text you searched for last, which the
dialog shows selected; ArrowDown and ArrowUp go through earlier searches) and
press Enter. NVDA searches from its cursor, ignoring case unless you check
"Case sensitive" (Alt+S), moves its cursor to the match and reads from there
to the end of the line; when nothing matches, its "0 matches" message box
opens, and Enter closes it. NVDA+F3 finds the next match, NVDA+Shift+F3 the
previous one; when there is none, NVDA says "No next occurrence" or "No
previous occurrence", opens no window and leaves its cursor where it was.`

// voiceOverRotorGuide explains VoiceOver's rotor and Item Chooser, for a
// preset that allows pressing keys.
const voiceOverRotorGuide = `VoiceOver has keys of its own, written with its VO+ modifier (never NVDA+ or
CapsLock+, which are NVDA's). They work in every NVDA mode, only VoiceOver
speaks for them, and they never reach NVDA or the page. VO+U opens VoiceOver's rotor menus, on the list used last (the first time
Headings; then Links, Window Spots (the items
VO+] / VO+[ walk), Form Controls, Tables, Landmarks, Frames, Web Spots (the web spots you created, the sweet spot first,
then the auto web spots), and Articles, each even when the page has none of its items, unless this
preset changes the lists, as you are told below): ArrowRight /
ArrowLeft go to the next / previous list, saying "<Name> menu" and its selected item ("No items in",
"Articles menu" when it is empty), and ArrowUp /
ArrowDown move through its items ("Welcome heading level 1"). Typing letters
keeps only the items containing them; in Headings, a digit keeps only headings
of that level. Backspace (Delete) shows all items again. Enter or Space jumps (a space in a "type" action after text is part of the filter)
there: VoiceOver's cursor moves to the item, and focus too if it can take
focus; Escape closes without moving. Keys go to the rotor, not the page, while
it is open. VO+Command+ArrowRight / ArrowLeft turn the rotor to another list,
and VO+Command+ArrowDown / ArrowUp then move to the next / previous item of
that kind. VO+Shift+U speaks the address of the link VoiceOver's cursor is on.
VO+I opens VoiceOver's Item Chooser, every item in the window in order, used
as the rotor's lists are. VO+V opens VoiceOver's Verbosity rotor: ArrowRight /
ArrowLeft go to the next / previous setting, saying it and its value
("Verbosity High", VoiceOver's default speech verbosity; then Punctuation,
Typing Echo, Text Attributes, Capitals, Deleting Text, Links, Repeated
Punctuation, Repeated Spaces, Line Indentation, Moving the Cursor, Misspelled
Words, Numbers), ArrowUp / ArrowDown say each value, Space (or Return) selects
the one said, for the rest of the session, and Escape closes it. Keys go to
it, not the page, until it closes. Verbosity Medium or Low is kept, and this
simulation speaks as at High but for what is documented or reported at Low:
VoiceOver doesn't name an activity as a website switches to it, doesn't say a
radio button's selection state ("selected" / "unselected") and doesn't say
"clickable" on text (a control's own level in Additional options, when not
Default, wins over this one). No source says what Medium leaves out, so
unchanged speech after it is not a defect of the page. At Medium and Low
VO+ArrowRight / VO+ArrowLeft in a table also pass over blank columns, unless
the table level of Additional options is High (Apple; medium-low confidence).`

// voiceOverTextDiffGuide says which of VoiceOver's Verbosity > Text settings
// and its default speech verbosity p sets to something other than
// VoiceOver's default, "" when none.
func voiceOverTextDiffGuide(p preset.Preset) string {
	var lines []string
	switch p.VoiceOverSpeechVerbosity {
	case preset.VoiceOverSpeechVerbosityMedium:
		lines = append(lines, fmt.Sprintf(`VoiceOver's default speech verbosity is %q, but this simulation speaks as at "high" (no source says what Medium leaves out): unchanged speech is not a defect of the page. Below High, unless the table level of Additional options is High, VO+ArrowRight / VO+ArrowLeft pass over a table's blank columns (Apple; medium-low confidence).`, p.VoiceOverSpeechVerbosity))
	case preset.VoiceOverSpeechVerbosityLow:
		lines = append(lines, fmt.Sprintf(`VoiceOver's default speech verbosity is %q, but this simulation speaks as at "high" but for what is documented or reported at Low: VoiceOver doesn't name an activity as a website switches to it, and, for a control at Default, doesn't say a radio button's selection state ("selected" / "unselected") or "clickable" on text. Nothing else documents what Low leaves out, so otherwise unchanged speech is not a defect of the page. Below High, unless the table level of Additional options is High, VO+ArrowRight / VO+ArrowLeft pass over a table's blank columns (Apple; medium-low confidence).`, p.VoiceOverSpeechVerbosity))
	}
	lines = append(lines, voiceOverControlDiffLines(p)...)
	switch p.VoiceOverTypingEcho {
	case preset.VoiceOverTypingCharacters:
		lines = append(lines, `VoiceOver's typing echo is "characters": it says each typed character, not the word it finishes.`)
	case preset.VoiceOverTypingWords:
		lines = append(lines, `VoiceOver's typing echo is "words": it says each word a space or punctuation finishes, not each typed character.`)
	case preset.VoiceOverTypingNothing:
		lines = append(lines, `VoiceOver's typing echo is "nothing": it says nothing as you type.`)
	}
	switch p.VoiceOverCapitals {
	case preset.VoiceOverCapitalsSpeakCap:
		lines = append(lines, `VoiceOver says "cap" before a capital letter it echoes in a field or reads with VO+C ("cap H").`)
	case preset.VoiceOverCapitalsDoNothing:
		lines = append(lines, `VoiceOver gives a capital letter no cue: no "(higher pitch)" before it.`)
	}
	switch p.VoiceOverDeleting {
	case preset.VoiceOverDeletingPlayTone:
		lines = append(lines, `VoiceOver plays a tone for the text you delete in a field: "(sound: delete tone)", not the text.`)
	case preset.VoiceOverDeletingDoNothing:
		lines = append(lines, "VoiceOver doesn't say the text you delete in a field.")
	case preset.VoiceOverDeletingSpeak:
		lines = append(lines, `VoiceOver says "deleting" before the text you delete in a field ("deleting", "c").`)
	}
	switch p.VoiceOverLinks {
	case preset.VoiceOverLinksPlayTone:
		lines = append(lines, `VoiceOver's VO+L, VO+P and VO+S play "(sound: link tone)" before a link's text, not "link".`)
	case preset.VoiceOverLinksChangePitch:
		lines = append(lines, `VoiceOver's VO+L, VO+P and VO+S say a link's text at a different pitch, not after "link": "(different pitch)" just before it marks the link.`)
	case preset.VoiceOverLinksDoNothing:
		lines = append(lines, `VoiceOver's VO+L, VO+P and VO+S don't say "link" before a link's text.`)
	}
	switch p.VoiceOverTextAttributes {
	case preset.VoiceOverTextAttributesSpeak:
		lines = append(lines, `VoiceOver says the text attributes that changed ("bold", "not bold", "24 point") before text whose bold, italic, underline or font size differs from the text it read before.`)
	case preset.VoiceOverTextAttributesPlayTone:
		lines = append(lines, `VoiceOver plays "(sound: attribute tone)" before text whose bold, italic, underline or font size differs from the text it read before.`)
	}
	switch p.VoiceOverRepeatedPunctuation {
	case preset.VoiceOverRepeatedPunctuationCount:
		lines = append(lines, `VoiceOver says repeated punctuation as a count ("!!!" is "3 exclamation points").`)
	case preset.VoiceOverRepeatedPunctuationTimes:
		lines = append(lines, `VoiceOver says no more than 3 marks of repeated punctuation ("!!!!!" as "!!!").`)
	}
	switch p.VoiceOverRepeatedSpaces {
	case preset.VoiceOverRepeatedSpacesCount:
		lines = append(lines, `VoiceOver says repeated spaces inside text as a count ("4 spaces").`)
	case preset.VoiceOverRepeatedSpacesPlayTone:
		lines = append(lines, `VoiceOver plays "(sound: spaces tone)" for repeated spaces inside text.`)
	}
	switch p.VoiceOverIndentation {
	case preset.VoiceOverIndentationSpacesAndTabs:
		lines = append(lines, `Before a line the caret arrives on in a field, VoiceOver says its indentation in spaces and tabs ("4 spaces", "1 tab").`)
	case preset.VoiceOverIndentationLevel:
		lines = append(lines, `Before a line the caret arrives on in a field, VoiceOver says its indentation level ("indent level 1": a tab or 4 spaces a level).`)
	case preset.VoiceOverIndentationLevelTone:
		lines = append(lines, `Before a line the caret arrives on in a field, VoiceOver plays its indentation level ("(sound: indent level 1)").`)
	}
	if p.VoiceOverMovingCursor == preset.VoiceOverMovingCursorRight {
		lines = append(lines, `When an arrow moves the caret in a field, VoiceOver says the character (after a word move, the word) to the right of the caret, not the text the caret passed.`)
	}
	switch p.VoiceOverMisspelled {
	case preset.VoiceOverMisspelledSpeak:
		lines = append(lines, `VoiceOver says "misspelled" before a misspelled word it reads or the caret passes.`)
	case preset.VoiceOverMisspelledPlayTone:
		lines = append(lines, `VoiceOver plays "(sound: misspelled tone)" before a misspelled word it reads or the caret passes.`)
	case preset.VoiceOverMisspelledChangePitch:
		lines = append(lines, `VoiceOver lowers its pitch for a misspelled word it reads or the caret passes: "(lower pitch)" just before the word.`)
	}
	if p.VoiceOverNumbers == preset.VoiceOverNumbersDigits {
		lines = append(lines, `VoiceOver reads numbers as digits ("123" is "1 2 3").`)
	}
	if len(lines) == 0 {
		return ""
	}
	return "VoiceOver's verbosity settings here differ from its defaults. " + strings.Join(lines, " ")
}

// voiceOverControlDiffLines says which controls p sets a verbosity of their
// own for in VoiceOver's Verbosity > Speech > "Additional options", in
// preset.VoiceOverControls' order: a custom order as it is spoken, a Low or
// Medium level as kept but spoken as at High, but for what a radio button and
// text leave out at Low. Default and High say nothing.
func voiceOverControlDiffLines(p preset.Preset) []string {
	var lines []string
	for _, c := range preset.VoiceOverControls() {
		set, ok := p.VoiceOverControlVerbosity[c]
		if !ok {
			continue
		}
		if c == preset.VoiceOverControlTable {
			// The table level sets no speech: it decides blank columns.
			switch set.Verbosity {
			case preset.VoiceOverControlLow, preset.VoiceOverControlMedium:
				lines = append(lines, fmt.Sprintf(`VoiceOver's table verbosity is %q (Additional options): VO+ArrowRight / VO+ArrowLeft pass over a table's blank columns, as below High (Apple; medium-low confidence that it is its own entry).`, set.Verbosity))
			case preset.VoiceOverControlHigh:
				if v := p.VoiceOverSpeechVerbosity; v != "" && v != preset.VoiceOverSpeechVerbosityHigh {
					lines = append(lines, `VoiceOver's table verbosity is "high" (Additional options): VO+ArrowRight / VO+ArrowLeft stop in a table's blank columns, whatever the default speech verbosity.`)
				}
			}
			continue
		}
		switch set.Verbosity {
		case preset.VoiceOverControlCustom:
			parts := make([]string, len(set.Order))
			for i, part := range set.Order {
				parts[i] = string(preset.CanonicalVoiceOverPart(part))
			}
			lines = append(lines, fmt.Sprintf(`VoiceOver speaks %s in a custom order (Additional options): %s (VoiceOver's parts: name, status, content, type), as focus or the VoiceOver cursor reaches it, then its position, description and key shortcuts, which aren't parts and are always said; the rotor and Item Chooser list its name and type (role word) in that order. A part not listed isn't said; content applies only to a link, text field or text area.`, withArticle(c), strings.Join(parts, ", ")))
		case preset.VoiceOverControlLow, preset.VoiceOverControlMedium:
			omit := ""
			if set.Verbosity == preset.VoiceOverControlLow {
				switch c {
				case preset.VoiceOverControlRadioButton:
					omit = ` but for its selection state ("selected" / "unselected"), which VoiceOver leaves out at Low`
				case preset.VoiceOverControlText:
					omit = ` but for "clickable", which VoiceOver leaves out at Low`
				}
			}
			lines = append(lines, fmt.Sprintf(`VoiceOver's speech verbosity for %s is %q (Additional options), but this simulation speaks it as at "high"%s (no source says what else the lower levels leave out): unchanged speech is not a defect of the page.`, withArticle(c), set.Verbosity, omit))
		}
	}
	return lines
}

// voiceOverAnnounceDiffGuide says which of VoiceOver's Verbosity >
// Announcements settings (changes under its cursor, Caps Lock, modifier
// keys, a table row's header, text in dialog boxes, size and position units)
// p sets to something other than VoiceOver's default, "" when none.
func voiceOverAnnounceDiffGuide(p preset.Preset) string {
	var lines []string
	switch p.VoiceOverStatusChanges {
	case preset.VoiceOverStatusPlayTone:
		lines = append(lines, `When the text of a status under the VoiceOver cursor changes, VoiceOver plays "(sound: status tone)" instead of saying a status that isn't live.`)
	case preset.VoiceOverStatusDoNothing:
		lines = append(lines, "VoiceOver doesn't say the text of a status under its cursor as it changes (its live region still speaks).")
	}
	switch p.VoiceOverProgressChanges {
	case preset.VoiceOverProgressPlayTone:
		lines = append(lines, `When a progress bar under the VoiceOver cursor changes, VoiceOver plays "(sound: progress tone)", not its new value.`)
	case preset.VoiceOverProgressDoNothing:
		lines = append(lines, "VoiceOver says nothing when a progress bar under its cursor changes.")
	}
	switch p.VoiceOverRowChanges {
	case preset.VoiceOverRowsPlayTone:
		lines = append(lines, `When the number of rows of a table under the VoiceOver cursor changes, VoiceOver plays "(sound: rows tone)", not "5 rows added".`)
	case preset.VoiceOverRowsDoNothing:
		lines = append(lines, "VoiceOver says nothing when the number of rows of a table under its cursor changes.")
	}
	switch p.VoiceOverSizeUnits {
	case preset.VoiceOverSizeMillimeters, preset.VoiceOverSizePoints:
		lines = append(lines, fmt.Sprintf(`VoiceOver speaks size and position in %s, not inches: VO+Fn+F4 twice in a text field ("Insertion point is 50 %s right, 5 %s down from top-left corner of edit text"), VO+Fn+F5 twice and three times (the pointer's x and y) and VO+Fn+Command+F3 / F2 (an item's or the window's width, height and position), a CSS pixel being a point (1/72 inch).`, p.VoiceOverSizeUnits, p.VoiceOverSizeUnits, p.VoiceOverSizeUnits))
	}
	if p.VoiceOverTableRowHeaderOff {
		lines = append(lines, `VoiceOver doesn't speak a cell's column header as it moves across a table row (to another cell of the same row); VO+C still says it.`)
	}
	if p.VoiceOverDialogTextOff {
		lines = append(lines, `VoiceOver doesn't automatically speak text in dialog boxes: as a JavaScript dialog, the file chooser's Open dialog or a permission prompt opens, it says only the focused control ("OK", "button"), not the dialog's title, "dialog" or its message; VO+ArrowRight / VO+ArrowLeft still read them (NVDA's dialog speech is unchanged).`)
	}
	if p.VoiceOverCapsLockOff {
		lines = append(lines, `VoiceOver doesn't say "caps lock on" / "caps lock off" when Caps Lock is pressed (NVDA still does).`)
	}
	if p.VoiceOverModifierKeys {
		lines = append(lines, `VoiceOver names a modifier key pressed on its own: "shift", "control", "option" (Alt), "command" (Meta).`)
	}
	if p.VoiceOverSpeakUnderMouseOff {
		lines = append(lines, `VoiceOver doesn't speak the text under the mouse: a hover says nothing in its feed unless its mouse pointer moves its cursor (NVDA's mouse tracking still speaks).`)
	}
	if len(lines) == 0 {
		return ""
	}
	return "VoiceOver's announcement settings here differ from its defaults. " + strings.Join(lines, " ")
}

// voiceOverWebDiffGuide says which of VoiceOver's Web > Navigation and Web
// Rotor settings p sets to something other than VoiceOver's default, "" when none.
func voiceOverWebDiffGuide(p preset.Preset) string {
	var lines []string
	if p.VoiceOverNavigateBy == preset.VoiceOverNavigateGrouping {
		lines = append(lines, `VoiceOver navigates webpages by grouping items: VO+ArrowRight / VO+ArrowLeft move from one group of information to the next (a paragraph, heading, list item, cell, or run of text), each read whole with "link" before each link's text; VO+ArrowUp / VO+ArrowDown move to the group above or below on the screen; VO+Shift+ArrowDown interacts with a group to reach its links and controls one by one. A list of more than one item is one stop ("list", "3 items"), stepped over: interact with it (VO+Shift+ArrowDown) to move through its items; VO+ArrowRight on its last says "end of list". The Commands menu's "Toggle Web Navigation DOM or Group" (VO+H+H, its Web category, type "dom", Return) switches back to DOM order.`)
	}
	switch p.VoiceOverNavigateImages {
	case preset.VoiceOverImagesNever:
		lines = append(lines, `VoiceOver's "Navigate Images" is "never": the VoiceOver cursor (VO+ArrowRight / VO+ArrowLeft) skips every image, with alt text or not.`)
	case preset.VoiceOverImagesAlways:
		lines = append(lines, `VoiceOver's "Navigate Images" is "always": the VoiceOver cursor also stops on images without alt text, said as "image".`)
	}
	if p.VoiceOverWebAnnouncementsOff {
		lines = append(lines, `VoiceOver's web announcements are off: it says nothing when a live region changes or the page calls ariaNotify (NVDA still speaks them), except a role=status under the VoiceOver cursor, and VO+N doesn't list them. "Toggle announcements for web region" (the Commands menu's Web category) can't bring them back while this setting is off.`)
	}
	if p.VoiceOverRowColumnNumbersOff {
		lines = append(lines, `VoiceOver doesn't speak a table cell's row and column numbers ("row 2 of 3, column 2 of 2") as it reaches the cell; VO+Shift+T still says them.`)
	}
	if p.VoiceOverGroupTableItems {
		lines = append(lines, `VoiceOver's table item grouping is on: VO+ArrowRight / VO+ArrowLeft take a table as one item, said by its name and size ("2 columns, 3 rows"), and step over it; VO+Shift+ArrowDown interacts with its cells (VO+Command+= turns it off for the table the cursor is on or in).`)
	}
	if p.VoiceOverAlwaysAllowKeyboardNav {
		lines = append(lines, `VoiceOver always allows keyboard commands to navigate websites: Quick Nav takes its keys even where focus is in a widget that handles them itself (the arrows in a list box, grid, tree grid, tree, menu, menu bar, tab list, radio group, slider, spin button or combo box, every key in a role=application), so they don't reach the page while Quick Nav is on.`)
	}
	if p.VoiceOverWebRotor != nil && !slices.Equal(p.VoiceOverWebRotor, preset.VoiceOverRotorDefault()) {
		names := make([]string, len(p.VoiceOverWebRotor))
		for i, l := range p.VoiceOverWebRotor {
			names[i] = string(l)
		}
		lines = append(lines, `VoiceOver's rotor (VO+U, VO+Command+ArrowLeft / ArrowRight, arrow-key Quick Nav, and VO+ArrowUp / ArrowDown by its list) has these lists, in this order: `+strings.Join(names, ", ")+` (each even when the page has none of its items). The page load summary and VO+Shift+I count these lists' items, in this order, leaving out the empty ones; single-key Quick Nav, the find commands and VO+Command+N / F are unchanged.`)
	}
	if len(lines) == 0 {
		return ""
	}
	return "VoiceOver's web navigation settings here differ from its defaults. " + strings.Join(lines, " ")
}

// voiceOverNavDiffGuide says which of VoiceOver Utility's Navigation
// settings p sets to something other than the default, "" when none.
func voiceOverNavDiffGuide(p preset.Preset) string {
	var lines []string
	if p.VoiceOverInitialPosition == preset.VoiceOverInitialFirstItem {
		lines = append(lines, `The VoiceOver cursor's initial position is the first item in the window: when a page loads or a tab is entered with nothing focused, VoiceOver says the web area, then the page's first item, its cursor there.`)
	}
	switch p.VoiceOverGrouping {
	case preset.VoiceOverGroupingBookend:
		lines = append(lines, `VoiceOver's grouping behavior is "bookend groups": the VoiceOver cursor doesn't stop on a group (a list, landmark, …), VO+ArrowRight / VO+ArrowLeft go straight to its items, VoiceOver saying its role ("list") as the cursor enters it and "end of" its role ("end of list") as it leaves. Tables always require interaction: a table is one item, VO+Shift+ArrowDown enters its cells.`)
	case preset.VoiceOverGroupingAnnounce:
		lines = append(lines, `VoiceOver's grouping behavior is "announce groups": the VoiceOver cursor doesn't stop on a group (a list, landmark, …), VO+ArrowRight / VO+ArrowLeft go straight to its items, VoiceOver saying its role ("list") as the cursor enters it and "out of" its role ("out of list") as it leaves. Tables always require interaction: a table is one item, VO+Shift+ArrowDown enters its cells.`)
	case preset.VoiceOverGroupingIgnore:
		lines = append(lines, `VoiceOver's grouping behavior is "ignore groups": the VoiceOver cursor doesn't stop on a group (a list, landmark, …) nor say it, VO+ArrowRight / VO+ArrowLeft going straight to its items. Tables always require interaction: a table is one item, VO+Shift+ArrowDown enters its cells.`)
	}
	if p.VoiceOverCursorTrackingOff {
		lines = append(lines, `VoiceOver doesn't synchronize keyboard focus and its cursor: each tab starts with cursor tracking off (the VoiceOver cursor doesn't follow focus, nor focus the cursor) until VO+Shift+Fn+F3 turns it on.`)
	}
	switch p.VoiceOverMousePointer {
	case preset.VoiceOverPointerFollows:
		lines = append(lines, `VoiceOver's mouse pointer follows its cursor: each move of the VoiceOver cursor moves the real pointer to the item (mouseover events), as VO+Fn+Command+F5 does.`)
	case preset.VoiceOverPointerMoves:
		lines = append(lines, `VoiceOver's mouse pointer moves its cursor: a hover moves the VoiceOver cursor to the item under the pointer, which VoiceOver says, as VO+Shift+Fn+F5 does.`)
	}
	if p.VoiceOverCursorWrapping {
		lines = append(lines, `VoiceOver's cursor wrapping is on: VO+ArrowRight on the last item goes to the first one, VO+ArrowLeft on the first to the last (likewise with Shift, and VO+ArrowDown / VO+ArrowUp past the last / first group when navigating by grouping items), with no boundary sound.`)
	}
	if p.VoiceOverSkipRedundantLabels {
		lines = append(lines, `VoiceOver skips redundant labels: a control whose name it has just said (its label's text, read by the VoiceOver cursor) is said without it ("edit text" alone); NVDA still says it.`)
	}
	if p.VoiceOverTabInteractOff {
		lines = append(lines, `VoiceOver doesn't interact automatically when Tab focuses a slider, stepper, splitter or text field: Tab only focuses it (no interact sound), and VO+ArrowRight / VO+ArrowLeft move on to other items; VO+Shift+ArrowDown interacts with it.`)
	}
	if p.VoiceOverFastSearching {
		lines = append(lines, `VoiceOver's fast searching is on: Meta+letter (Command), out of a text field, moves the VoiceOver cursor to the next item starting with that letter (Meta+Shift+letter the previous one), the key reaching neither NVDA nor the page.`)
	}
	if len(lines) == 0 {
		return ""
	}
	return "VoiceOver's navigation settings here differ from its defaults. " + strings.Join(lines, " ")
}

// voiceOverQuickNavDiffGuide says which of VoiceOver Utility's Commands >
// Quick Nav options p sets to something other than the default, "" when
// none.
func voiceOverQuickNavDiffGuide(p preset.Preset) string {
	var lines []string
	if p.VoiceOverQuickNavTypingOff {
		lines = append(lines, `VoiceOver doesn't always allow typing in text fields: while single-key Quick Nav is on (and NVDA's browse mode doesn't take the keys), a character key typed or pressed in a focused text field is VoiceOver's Quick Nav key (h the next heading, …) and doesn't reach the field, unless VoiceOver is interacting with the field (VO+Shift+ArrowDown on it; VO+Shift+ArrowUp stops). To type there, interact with the field first, or turn single-key Quick Nav off with VO+Q.`)
	}
	switch p.VoiceOverQuickNavLeftRight {
	case preset.VoiceOverLeftRightSingle:
		lines = append(lines, `ArrowLeft+ArrowRight (pressed together) turns single-key Quick Nav on and off, as VO+Q does, not arrow-key Quick Nav (VO+Shift+Q still does that).`)
	case preset.VoiceOverLeftRightBoth:
		lines = append(lines, `ArrowLeft+ArrowRight (pressed together) turns arrow-key and single-key Quick Nav on and off together: both on when both are off, otherwise both off.`)
	case preset.VoiceOverLeftRightNothing:
		lines = append(lines, `ArrowLeft+ArrowRight (pressed together) does nothing for VoiceOver: it reaches the page while arrow-key Quick Nav is off, and does nothing while it is on; VO+Q and VO+Shift+Q turn Quick Nav on and off.`)
	}
	if p.VoiceOverQuickNavToggleTone {
		muted := ""
		if p.VoiceOverMuteSounds {
			muted = ` (muted here with the other sound effects, so turning Quick Nav on or off is silent)`
		}
		lines = append(lines, `When Quick Nav is turned on or off, VoiceOver plays a tone, "(sound: quick nav on)" / "(sound: quick nav off)", instead of saying "Quick Nav on" or "Single-Key Quick Nav on"`+muted+`.`)
	}
	if len(lines) == 0 {
		return ""
	}
	return "VoiceOver's Quick Nav options here differ from its defaults. " + strings.Join(lines, " ")
}

// voiceOverTrackpadDiffGuide says which of VoiceOver Utility's Commands >
// Trackpad Options p turns on (all are off by default), "" when none.
func voiceOverTrackpadDiffGuide(p preset.Preset) string {
	var lines []string
	if p.VoiceOverTrackpadScrollContent {
		lines = append(lines, `The scroll gesture moves content instead of the scroll bar: each three-finger flick scrolls the opposite way, the content following the finger (threeFingerFlickDown scrolls the page up, threeFingerFlickUp down, threeFingerFlickRight left, threeFingerFlickLeft right).`)
	}
	if p.VoiceOverTrackpadAutoSelect {
		lines = append(lines, `VoiceOver automatically selects items in lists and tables: a touch, tap or drag on an option, row, grid cell or tree item itself (not a control such as a link inside it) of a list box, grid, tree grid or tree also selects it as the finger lifts (a click, as VO+Return; a Command-click adding it while VO+Command+Return's multiple selection is on there), the page's change heard as any. Flicks and VO keys don't select.`)
	}
	if p.VoiceOverTrackpadPauseSpeech {
		lines = append(lines, `VoiceOver pauses speech when the finger isn't touching the trackpad: what a drag says is paused as its finger lifts, unheard unless the next touch, drag or twoFingerTap resumes it before VoiceOver says anything new (a resuming drag pauses it again as it lifts; new speech, a wait or the end of the actions drops it).`)
	}
	if len(lines) == 0 {
		return ""
	}
	return "VoiceOver's Trackpad Options here differ from its defaults. " + strings.Join(lines, " ")
}

// voiceOverCommandsGuide says which inputs p's VoiceOver User command set
// (VoiceOverCommands) assigns, "" for the Built-in command set.
func voiceOverCommandsGuide(p preset.Preset) string {
	if p.VoiceOverCommands == nil {
		return ""
	}
	if len(p.VoiceOverCommands) == 0 {
		return `VoiceOver uses its User command set, which assigns no input of its own: its keys are the Built-in ones.`
	}
	kinds := map[preset.VoiceOverCommandInput]string{
		preset.VoiceOverInputKey:       "the VO key %s runs %q",
		preset.VoiceOverInputOptionKey: "the Option-key command %s runs %q while VO+Shift+K has turned Option-key commands on",
		preset.VoiceOverInputQuickNav:  "the Quick Nav key %s runs %q while Quick Nav is on (single-key Quick Nav for a character, arrow-key Quick Nav for arrows)",
		preset.VoiceOverInputTrackpad:  "the trackpad gesture %s (the voGesture action with that modifier, Trackpad Commander on) runs %q",
	}
	var lines []string
	for _, c := range p.VoiceOverCommands {
		if f, ok := kinds[c.Input]; ok {
			lines = append(lines, fmt.Sprintf(f, c.Key, c.Command))
		}
	}
	return "VoiceOver uses its User command set: " + strings.Join(lines, "; ") + ". Each replaces what its key did by default, the command's own keys still working; keyboard help (VO+K) and the Commands menu (VO+H+H) describe them. They reach neither the page nor NVDA."
}

// voiceOverActivitiesGuide says which of p's VoiceOver Activities
// (VoiceOverActivities) is in force where, and what each sets; "" for none.
func voiceOverActivitiesGuide(p preset.Preset) string {
	if len(p.VoiceOverActivities) == 0 {
		return ""
	}
	var lines []string
	for _, a := range p.VoiceOverActivities {
		where := "no website (VO+X chooses it)"
		if len(a.Websites) > 0 {
			where = strings.Join(a.Websites, ", ")
		}
		lines = append(lines, fmt.Sprintf("%q is in force on %s and sets %s", a.Name, where, strings.Join(a.Included(), ", ")))
	}
	def := preset.VoiceOverActivityDefault
	return "VoiceOver has activities, sets of its settings tied to websites: " + strings.Join(lines, "; ") +
		fmt.Sprintf(`. On any other page VoiceOver's own settings above (%q) are in force. The activity follows the active tab's page as it loads or navigates and as the tab changes: switching to a website's activity, VoiceOver says the activity's name (before the page's title on a page load; not at Low speech verbosity), and leaving the site for its own settings says nothing. VO+X opens the Activity Chooser (%s and the activities; Enter uses one until the page changes), VO+X+X switches to the previous activity, each saying the activity's name. NVDA is unaffected.`, def, def)
}

// nvdaSettingDiffs name the settings NVDA reads differently from its
// defaults, for nvdaSettingsDiffGuide: each with what it means when off.
var nvdaSettingDiffs = []struct {
	on   func(preset.NVDASettings) bool
	name string
}{
	{func(s preset.NVDASettings) bool { return s.ReportObjectDescriptions }, "descriptions"},
	{func(s preset.NVDASettings) bool { return s.ReportPositionInfo }, `positions ("2 of 5") and a focused element's level`},
	{func(s preset.NVDASettings) bool { return s.ReportKeyboardShortcuts }, "keyboard shortcuts"},
	{func(s preset.NVDASettings) bool { return s.ReportDynamicContentChanges }, "live regions"},
	{func(s preset.NVDASettings) bool { return s.ReportLinks }, "links in browse mode"},
	{func(s preset.NVDASettings) bool { return s.ReportGraphics }, "graphics in browse mode"},
	{func(s preset.NVDASettings) bool { return s.ReportHeadings }, "headings in browse mode"},
	{func(s preset.NVDASettings) bool { return s.ReportLists }, "lists in browse mode"},
	{func(s preset.NVDASettings) bool { return s.ReportTables }, "tables in browse mode"},
	{func(s preset.NVDASettings) bool { return s.ReportTableCellCoords }, `table cells' row and column numbers`},
	{func(s preset.NVDASettings) bool { return s.ReportBlockQuotes }, "block quotes in browse mode"},
	{func(s preset.NVDASettings) bool { return s.ReportGroupings }, "groupings in browse mode"},
	{func(s preset.NVDASettings) bool { return s.ReportLandmarks }, "landmarks and regions"},
	{func(s preset.NVDASettings) bool { return s.ReportArticles }, "articles in browse mode"},
	{func(s preset.NVDASettings) bool { return s.IncludeLayoutTables }, "layout tables (tables Chrome guesses are only for layout) as tables"},
	{func(s preset.NVDASettings) bool { return s.ReportFigures }, "figures in browse mode"},
	{func(s preset.NVDASettings) bool { return s.ReportFrames }, "frames in browse mode"},
	{func(s preset.NVDASettings) bool { return s.ReportHighlight }, "highlighted text in browse mode"},
	{func(s preset.NVDASettings) bool { return s.ReportClickable }, `"clickable" in browse mode`},
	{func(s preset.NVDASettings) bool { return s.ReportSpellingErrors }, "spelling and grammar errors as text is read"},
	{func(s preset.NVDASettings) bool { return s.ReportRevisions }, `inserted and deleted content ("inserted", "deleted") in browse mode`},
	{func(s preset.NVDASettings) bool { return s.ReportFontName }, "the font as text is read"},
	{func(s preset.NVDASettings) bool { return s.ReportFontSize }, "the font size as text is read"},
	{func(s preset.NVDASettings) bool { return s.ReportFontAttributes }, "bold, italic, strikethrough and underline as text is read"},
	{func(s preset.NVDASettings) bool { return s.ReportSuperscriptsAndSubscripts }, "superscripts and subscripts as text is read"},
	{func(s preset.NVDASettings) bool { return s.ReportColor }, "colors as text is read"},
	{func(s preset.NVDASettings) bool { return s.ReportAlignment }, "alignment as text is read"},
	{func(s preset.NVDASettings) bool { return s.ReportParagraphIndentation }, "a paragraph's first line indent in focused text"},
	{func(s preset.NVDASettings) bool { return s.SayCapForCapitals }, `"cap" with a capital letter spelled`},
	{func(s preset.NVDASettings) bool { return s.BeepForCapitals }, "a beep before a capital letter spelled"},
	{func(s preset.NVDASettings) bool { return s.DelayedCharacterDescriptions }, `a character's description after it, moving by character ("b", "Bravo")`},
	{func(s preset.NVDASettings) bool { return s.AutoLanguageSwitching }, `text in another language in that language ("German (not supported)" first)`},
	{func(s preset.NVDASettings) bool { return s.ReportLanguage }, "the language as reading switches to another"},
	{func(s preset.NVDASettings) bool { return s.AutoDialectSwitching }, `languages told apart by dialect ("English (United Kingdom)")`},
	{func(s preset.NVDASettings) bool { return s.ReportNotSupportedLanguage == preset.NVDANotSupportedBeep }, `a language without a voice as its name and a beep, not "(not supported)"`},
	{func(s preset.NVDASettings) bool { return s.ReportNotSupportedLanguage == preset.NVDANotSupportedOff }, `no "(not supported)" for a language without a voice`},
	{func(s preset.NVDASettings) bool { return s.AutoPassThroughOnCaretMove }, "focus mode as the browse mode cursor moves onto a field (and back past its edge)"},
	{func(s preset.NVDASettings) bool {
		return s.ReportLineIndentation != "" && s.ReportLineIndentation != preset.NVDAIndentationOff
	}, `a line's indentation, moving by line in a text field ("4 space")`},
	{func(s preset.NVDASettings) bool {
		return s.MouseTextUnit != "" && s.MouseTextUnit != preset.NVDAMouseParagraph
	}, "only a line, word or character of the text under the mouse, not its paragraph"},
	{func(s preset.NVDASettings) bool { return s.FollowMouse }, "the review cursor following the mouse"},
	{func(s preset.NVDASettings) bool { return s.AudioCoordinatesOnMouseMove }, `a beep as the mouse pointer moves ("(sound: audio coordinates 550 Hz, left 42, right 42)": pitch for its height, left/right for its place across) before the mouse speech`},
	{func(s preset.NVDASettings) bool { return s.AudioCoordinatesDetectBrightness }, "the audio coordinates beep's volume following the brightness under the mouse pointer (quieter over dark)"},
	{func(s preset.NVDASettings) bool { return s.ReportMouseShapeChanges }, `the mouse pointer's shape as it changes, after the mouse speech, with mouse tracking off too ("Edit cursor" over text, "Unknown cursor" over a link, "Normal cursor" for the arrow)`},
	{func(s preset.NVDASettings) bool { return s.ReportBackgroundProgressBars }, "progress bar updates while one of NVDA's own windows (the Elements List, a dialog, a message) is in front of the page"},
	{func(s preset.NVDASettings) bool { return s.AllowSkimReadingInSayAll }, "say all going on after a move during it (skim reading)"},
	{func(s preset.NVDASettings) bool { return s.SayAllReadingUnit == preset.NVDASayAllParagraph }, "say all reading a paragraph at a time, not a sentence"},
	{func(s preset.NVDASettings) bool { return s.SayAllReadingUnit == preset.NVDASayAllLine }, "say all reading a line at a time, not a sentence"},
	{func(s preset.NVDASettings) bool { return s.UnicodeNormalization }, `decorative Unicode text as plain text ("𝐁𝐨𝐥𝐝" as "Bold")`},
	{func(s preset.NVDASettings) bool { return s.ReportLinkType }, `"same page" for a link into the page`},
	{func(s preset.NVDASettings) bool { return s.ReportMultiSelect }, `"multi-select" for a list box, tree or grid that allows several selected`},
	{func(s preset.NVDASettings) bool { return s.ReportDetails }, `"has details" ("has comment", "has foot note") for aria-details on focus`},
	{func(s preset.NVDASettings) bool { return s.ReportAriaDescription }, "aria-descriptions while reading (and on focus with descriptions off)"},
	{func(s preset.NVDASettings) bool { return s.AlertForSpellingErrors }, `an error sound ("(sound: text error)") for a word typed with a spelling error`},
	{func(s preset.NVDASettings) bool { return s.AutoReportAllCandidates }, "an input method's whole candidate list as it shows"},
	{func(s preset.NVDASettings) bool { return s.AnnounceSelectedCandidate }, "an input method's selected candidate (and its description)"},
	{func(s preset.NVDASettings) bool { return s.AlwaysIncludeShortCharacterDescriptionInCandidateName }, `each character of an input method's candidate named "{symbol} as in {description}"`},
	{func(s preset.NVDASettings) bool { return s.ReportReadingStringChanges }, "the characters an input method's reading string inserts"},
	{func(s preset.NVDASettings) bool { return s.ReportCompositionStringChanges }, "the characters an input method's composition string inserts"},
	{func(s preset.NVDASettings) bool { return s.SpeakCommandKeys }, `command keys' names as they are pressed ("NVDA plus t"; NVDA+4 toggles it)`},
}

// nvdaSettingsDiffGuide tells the agent how p's NVDA settings differ from
// NVDA's defaults, or is empty when they don't.
func nvdaSettingsDiffGuide(p preset.Preset) string {
	if p.NVDASettings == nil {
		return ""
	}
	s, d := *p.NVDASettings, preset.NVDADefaults()
	var on, off []string
	for _, x := range nvdaSettingDiffs {
		switch {
		case x.on(s) && !x.on(d):
			on = append(on, x.name)
		case !x.on(s) && x.on(d):
			off = append(off, x.name)
		}
	}
	var lines []string
	if len(off) > 0 {
		lines = append(lines, "NVDA doesn't announce "+strings.Join(off, ", ")+" (its settings turn them off): their text is read as plain text.")
	}
	if len(on) > 0 {
		lines = append(lines, "NVDA announces "+strings.Join(on, ", ")+" too (on in its settings, off by default).")
	}
	if s.ReportTableHeaders != d.ReportTableHeaders {
		lines = append(lines, fmt.Sprintf("NVDA's table header reporting is %q (rows and columns by default).", s.ReportTableHeaders))
	}
	if len(s.OneCoreVoiceLanguages) > 0 {
		lines = append(lines, fmt.Sprintf(`Windows has OneCore voices for %s too, besides English (United States): while NVDA speaks with Windows OneCore voices, text marked in one of their languages (or a dialect of it) switches voice without "(not supported)".`,
			strings.Join(s.OneCoreVoiceLanguages, ", ")))
	}
	if s.ProgressBarOutput != d.ProgressBarOutput {
		lines = append(lines, fmt.Sprintf("NVDA's progress bar updates are %q.", s.ProgressBarOutput))
	}
	if !s.EnableOnPageLoad {
		lines = append(lines, "A page that loads, and the page you start on, start in focus mode, not browse mode.")
	}
	if s.ReportObjectRoleOnMouseEnter {
		lines = append(lines, "As the mouse pointer enters an object, NVDA says its role and states before its text.")
	}
	if !s.MouseTracking {
		lines = append(lines, "NVDA doesn't speak what is under the mouse pointer as it moves (mouse tracking off).")
	}
	if !s.ReportHelpBalloons {
		lines = append(lines, "NVDA doesn't speak the page's web notifications (Report notifications off): a notification the page shows is silent.")
	}
	if s.ParagraphStyle == preset.NVDAParagraphMultiLineBreak {
		lines = append(lines, `Control+ArrowDown / ArrowUp move between runs of lines separated by a blank line, read as plain text ("No next paragraph" when there's none), as NVDA's "multiple line breaks" paragraph style does.`)
	}
	if !s.UseScreenLayout {
		lines = append(lines, "NVDA's browse mode starts a new line at each link, button, field and other inline element (screen layout off).")
	}
	if !s.AutoSayAllOnPageLoad {
		lines = append(lines, `A page that loads in browse mode isn't read through: NVDA says "<title> document" and the first line.`)
	}
	if s.NativeSelectionMode {
		lines = append(lines, "Each page starts in native selection mode (silently), when it loads or NVDA is first in browse mode there: NVDA's selection is mirrored into the page's, and Control+C in browse mode reaches the page.")
	}
	if !s.PassThroughAudioIndication {
		lines = append(lines, `NVDA says "Focus mode" / "Browse mode" instead of playing its mode sounds.`)
	}
	if !s.AutoPassThroughOnFocusChange {
		lines = append(lines, "NVDA doesn't switch between browse and focus mode by itself when focus moves.")
	}
	if !s.TrapNonCommandGestures {
		lines = append(lines, "In browse mode, a key with no NVDA command reaches the page.")
	}
	if !s.FindHistory {
		lines = append(lines, `NVDA's Find dialog (NVDA+Control+F) keeps no search history: its "Type the text you wish to find" field is a plain edit (still holding the text searched for last), ArrowUp / ArrowDown recall nothing, and searches aren't remembered in a history.`)
	}
	if !s.FollowCaret {
		lines = append(lines, "Moving the browse mode cursor doesn't move the review cursor (NVDA+6 turns it on).")
	}
	if !s.FollowFocus {
		lines = append(lines, "Focus doesn't move the navigator object (NVDA+7 turns it on).")
	}
	if !s.SimpleReviewMode {
		lines = append(lines, "Simple review mode is off: NVDA+Numpad8 / 2 / 4 / 6 (NVDA+Shift+arrows on a laptop) walk the plain object tree, stopping on unnamed sections, paragraphs, groupings and empty text too; the flattened view (NVDA+Numpad3 / 9) still skips them.")
	}
	if !s.SpeechInterruptForCharacters {
		lines = append(lines, "A typed character doesn't cut NVDA's speech off; command keys still do.")
	}
	if !s.SpeechInterruptForEnter {
		lines = append(lines, "Enter doesn't cut NVDA's speech off.")
	}
	if s.CapsLockNVDAKey {
		lines = append(lines, "Caps Lock is one of NVDA's modifier keys: CapsLock+ is NVDA+, and Caps Lock pressed alone does nothing.")
	}
	if !s.InsertNVDAKey {
		lines = append(lines, "Insert is no NVDA modifier key: it is a plain key that reaches the page, and Insert+ is Insert pressed, then the key (write NVDA+ for NVDA's keys).")
	}
	if !s.NumpadInsertNVDAKey {
		lines = append(lines, "The numpad's Insert (Numpad0 with Num Lock off) is no NVDA modifier key: Numpad0+ is Numpad0 pressed, then the key.")
	}
	if !s.BeepForLowercaseWithCapsLock {
		lines = append(lines, "NVDA doesn't beep for a lowercase letter typed with Caps Lock on.")
	}
	if l := preset.NVDASymbolLevelOf(s); l != preset.NVDASymbolLevelOf(d) {
		lines = append(lines, fmt.Sprintf("NVDA's symbol level is %q (some by default; NVDA+P cycles it).", l))
	}
	if c := preset.NVDATypedCharactersOf(s); c != preset.NVDATypedCharactersOf(d) {
		lines = append(lines, fmt.Sprintf("NVDA's typed character echo is %q (only in edit controls by default; NVDA+2 cycles it).", c))
	}
	if w := preset.NVDATypedWordsOf(s); w != preset.NVDATypedWordsOf(d) {
		lines = append(lines, fmt.Sprintf("NVDA's typed word echo is %q (off by default; NVDA+3 cycles it).", w))
	}
	if speech, sound, on := preset.NVDASpellingErrorsOf(s); on {
		switch {
		case sound && speech:
			lines = append(lines, `Entering a spelling or grammar error as text is read, NVDA plays its error sound ("(sound: text error)") before saying "spelling error" / "grammar error".`)
		case sound:
			lines = append(lines, `Entering a spelling or grammar error as text is read, NVDA plays its error sound ("(sound: text error)") instead of saying "spelling error" / "grammar error".`)
		case !speech:
			lines = append(lines, "NVDA reports spelling and grammar errors in braille only: reading text doesn't say them.")
		}
	}
	if n := preset.NVDAMaxLineLengthOf(s); n == 0 {
		lines = append(lines, "NVDA's browse mode lines aren't split by length (at most 100 characters by default): a paragraph's text stays on one line.")
	} else if n != preset.NVDAMaxLineLengthOf(d) {
		lines = append(lines, fmt.Sprintf("NVDA's browse mode lines hold at most %d characters (100 by default): longer text goes on on the next line.", n))
	}
	if n := preset.NVDALinesPerPageOf(s); n != preset.NVDALinesPerPageOf(d) {
		lines = append(lines, fmt.Sprintf("In browse mode Page Down / Page Up move %d lines (25 by default).", n))
	}
	if n := preset.NVDAMaxSelectionReportingLengthOf(s); n != preset.NVDAMaxSelectionReportingLengthOf(d) {
		lines = append(lines, fmt.Sprintf(`From %d characters on (512 by default), NVDA says how many characters a selection has ("%d characters selected") instead of its text.`, n, n+27))
	}
	if g := nvdaGesturesGuide(s.Gestures); g != "" {
		lines = append(lines, g)
	}
	if !s.CLDRSymbols {
		lines = append(lines, `NVDA's Unicode CLDR symbol dictionary is off: emoji and other characters it names ("✅" as "check mark button") are left as they are.`)
	}
	if n := preset.NVDASymbolRepeatAnnounceThresholdOf(s); n == 0 {
		lines = append(lines, `NVDA's "Count repeated symbols from" is 0 (off; 4 by default): a run of one symbol is said one symbol at a time ("****" as "star star star star"), never as a count.`)
	} else if n != preset.NVDASymbolRepeatAnnounceThresholdOf(d) {
		lines = append(lines, fmt.Sprintf(`NVDA counts runs of %d or more of one symbol (4 by default; "Count repeated symbols from"; a lone symbol is never counted, so 1 acts as 2): such a run is said as its count and name ("%d star"), a shorter one one symbol at a time.`, max(n, 2), max(n, 2)))
	}
	if m := nvdaMathGuide(s); m != "" {
		lines = append(lines, m)
	}
	if p.NVDABraille {
		if s.BrailleSpeakOnRouting {
			lines = append(lines, `NVDA's "Speak character when routing cursor in text" is on: a routing key that moves a cursor in text says the character it lands on.`)
		}
		if s.BrailleSpeakOnNavigatingByUnit {
			lines = append(lines, `NVDA's "Speak when navigating by line or paragraph" is on: braille:previousLine and braille:nextLine (and the scroll keys past either end) cut NVDA's speech off and say the line they move to.`)
		}
		if !preset.NVDABrailleInterruptsSpeechWhileScrolling(s) {
			lines = append(lines, `NVDA's "Interrupt speech while scrolling" is Disabled: braille:scrollForward and braille:scrollBack leave NVDA's speech running.`)
		}
		if !s.BrailleShowCursor {
			lines = append(lines, `NVDA's braille "Show cursor" is off: the display shows no cursor cell under the caret or review cursor.`)
		} else if preset.NVDABrailleCursorShapeFocusOf(s) != preset.NVDABrailleCursorShapeFocusOf(d) || preset.NVDABrailleCursorShapeReviewOf(s) != preset.NVDABrailleCursorShapeReviewOf(d) {
			f, _ := preset.NVDABrailleCursorShapeOf(&s, false)
			r, _ := preset.NVDABrailleCursorShapeOf(&s, true)
			lines = append(lines, fmt.Sprintf(`NVDA's braille cursor is %c under the caret and %c under the review cursor (⣀ and ⢀ by default).`, f, r))
		}
		if !preset.NVDABrailleShowsSelection(s) {
			lines = append(lines, `NVDA's braille "Show selection" is Disabled: a selection isn't marked under its cells.`)
		}
		switch preset.NVDABrailleFocusContextOf(s) {
		case preset.NVDABrailleContextFill:
			lines = append(lines, `NVDA's braille focus context presentation is "Always fill display": a new object shows all its containers before it, as many as fit.`)
		case preset.NVDABrailleContextScroll:
			lines = append(lines, `NVDA's braille focus context presentation is "Only when scrolling back": a new object's window starts at the object, its containers a braille:scrollBack away.`)
		}
		switch preset.NVDABrailleTextWrapOf(s) {
		case preset.NVDABrailleTextWrapNone:
			lines = append(lines, `NVDA's braille "Text wrap" is "Off": each window fills every cell, cutting words with no mark, and braille:scrollBack goes back a display's width exactly.`)
		case preset.NVDABrailleTextWrapMarkWordCuts:
			lines = append(lines, `NVDA's braille "Text wrap" is "Show mark when words are cut": each window fills its cells, and where it cuts a word it ends a cell early with ⣀ (dots 7-8) after it; braille:scrollBack goes back a display's width exactly.`)
		case preset.NVDABrailleTextWrapSyllableBoundaries:
			lines = append(lines, `NVDA's braille "Text wrap" is "At word or syllable boundaries": each window ends at a word start, as At word boundaries, unless the word cut at the display's edge has a syllable (hyphenation) point before the edge in its language: then the window ends after that syllable with ⣀ (dots 7-8) after it, and the next window starts with the rest of the word; braille:scrollBack goes back to a word start.`)
		}
		if preset.NVDABrailleFontFormattingDisplayOf(s) == preset.NVDAFontFormattingTags {
			if preset.NVDABrailleShowsFormattingTags(s) {
				lines = append(lines, `NVDA's braille "Formatting display" is "Tags": where the formatting reported in braille changes, the display shows a tag between ⣋ and ⣙ before the text (⣋⠃⣙ where bold starts, ⣋⡃⣙ where it ends; ⠊ italic, ⠥ underline, ⠎ strikethrough, ⠑ spelling error, ⠛ grammar error, dot 7 added at the end).`)
			} else {
				lines = append(lines, `NVDA's braille "Formatting display" is "Tags", but neither font attributes nor spelling errors are reported in braille, so no tag shows.`)
			}
		}
		if preset.NVDABrailleNormalizes(s) {
			lines = append(lines, `NVDA's braille Unicode normalization is Enabled: the display shows text NFKC-normalised ("ﬁ" as "fi").`)
		}
		if s.BrailleReadByParagraph {
			lines = append(lines, `NVDA's braille "Read by paragraph" is on: the display shows a paragraph at a time, and braille:previousLine / braille:nextLine move by paragraph.`)
		}
		if rr := preset.NVDABrailleReviewRoutingOf(s); rr != preset.NVDABrailleReviewRoutingOf(d) {
			lines = append(lines, fmt.Sprintf(`NVDA's "Move system caret when routing review cursor" is "%s".`, preset.NVDAReviewRoutingLabels[slices.Index(preset.NVDAReviewRoutingValues, rr)]))
		}
		switch preset.NVDABrailleShowMessagesOf(s) {
		case preset.NVDABrailleMessagesDisabled:
			lines = append(lines, `NVDA's braille display shows no messages (Show messages "Disabled"): no live region text and nothing NVDA says of a command.`)
		case preset.NVDABrailleMessagesShowIndefinitely:
			lines = append(lines, `NVDA's braille messages stay until the next thing shown after a key (Show messages "Show indefinitely").`)
		default:
			if n := preset.NVDABrailleMessageTimeoutOf(s); n != preset.NVDABrailleMessageTimeoutOf(d) {
				lines = append(lines, fmt.Sprintf(`NVDA's braille messages stay %d seconds (4 by default), or until the next thing shown after a key.`, n))
			}
		}
	}
	if len(lines) == 0 {
		return ""
	}
	return "NVDA's settings here differ from its defaults. " + strings.Join(lines, " ")
}

// nvdaGesturesGuide tells the agent which keys gestures (NVDASettings'
// Gestures) bind to NVDA's unbound quick navigation scripts and to its
// unbound globalCommands scripts (setting toggles, and commands that report
// something or open a settings panel), to NVDA's default-bound commands
// (preset.NVDABoundScripts, toggleIncludeLayoutTables and activateLongDesc
// among them) and which default keys it unbinds ("None"), or is empty when
// none are bound.
func nvdaGesturesGuide(gestures map[string]string) string {
	ids := make([]string, 0, len(gestures))
	for id := range gestures {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	var binds, globals, reports, rebound, unbound, touch, notes []string
	for _, id := range ids {
		if preset.IsNVDATouchGestureID(id) {
			if s, ok := preset.NVDABoundScriptOf(gestures[id]); ok {
				touch = append(touch, fmt.Sprintf("%s: %s (%s)", id, s.Doc, s.Script))
			}
			continue
		}
		parts := strings.Split(preset.NVDAGestureKey(id), "+")
		for i, p := range parts[:len(parts)-1] {
			switch p {
			case "nvda":
				parts[i] = "NVDA"
			case "ctrl", "control":
				parts[i] = "Control"
			case "windows":
				parts[i] = "Meta"
			default:
				parts[i] = strings.ToUpper(p[:1]) + p[1:]
			}
		}
		name := strings.Join(parts, "+")
		if script := gestures[id]; preset.IsNVDAGlobalSettingScript(script) {
			globals = append(globals, fmt.Sprintf("%s: %s (%s)", name, preset.NVDAGlobalScriptDoc(script), script))
			continue
		} else if preset.IsNVDAGlobalScript(script) {
			reports = append(reports, fmt.Sprintf("%s: %s (%s)", name, preset.NVDAGlobalScriptDoc(script), script))
			continue
		} else if s, ok := preset.NVDABoundScriptOf(script); ok {
			rebound = append(rebound, fmt.Sprintf("%s: %s (%s)", name, s.Doc, script))
			switch script {
			case preset.NVDALayoutTablesScript:
				notes = append(notes, `toggleIncludeLayoutTables, which NVDA has no key for, includes or leaves out layout tables in browse mode, saying "layout tables on" / "layout tables off"`)
			case preset.NVDALongDescScript:
				notes = append(notes, `activateLongDesc, which NVDA has no key for, says "No long description" in browse mode (Chrome gives NVDA no long description to show)`)
			}
			continue
		} else if script == preset.NVDAUnbind {
			unbound = append(unbound, name)
			continue
		}
		item, forward, ok := preset.NVDAGestureScript(gestures[id])
		if !ok {
			continue
		}
		binds = append(binds, fmt.Sprintf("%s %s", name, preset.NVDAGestureDoc(item, forward)))
	}
	var out []string
	if len(binds) > 0 {
		out = append(out, "In browse mode, keys bound in NVDA's Input Gestures run quick navigation commands NVDA has no key for by default, instead of what the key did: "+
			strings.Join(binds, "; ")+`. Each reads the item it moves to (a clickable element by line), or says "no next …" / "no previous …" when there is none.`)
	}
	if len(globals) > 0 {
		out = append(out, "Keys bound in NVDA's Input Gestures change NVDA settings NVDA has no key for by default, in any mode, and NVDA says the new state (\"report links off\"): "+
			strings.Join(globals, "; ")+".")
	}
	if len(reports) > 0 {
		out = append(out, "Keys bound in NVDA's Input Gestures run NVDA commands that report something or open its settings dialog, in any mode, changing nothing (pressed twice in the same list of actions, some show what they report in a window): "+
			strings.Join(reports, "; ")+".")
	}
	if len(rebound) > 0 {
		intro := "Keys bound in NVDA's Input Gestures run NVDA commands that have keys of their own, as those keys do (browse mode's and table navigation's in browse mode only, the Elements List in focus mode too, global commands wherever the document doesn't keep the key)"
		if len(notes) > 0 {
			intro += "; " + strings.Join(notes, "; ")
		}
		out = append(out, intro+": "+
			strings.Join(rebound, "; ")+".")
	}
	if len(unbound) > 0 {
		out = append(out, "These keys of NVDA's commands are unbound in NVDA's Input Gestures (\"None\"): they run nothing, an NVDA key reaching the page without NVDA, a character key in browse mode kept from the page with a beep while non-command keys are trapped, any other key reaching the page: "+
			strings.Join(unbound, ", ")+".")
	}
	if len(touch) > 0 {
		out = append(out, "Touch gestures bound in NVDA's Input Gestures (the nvdaTouch action makes them; \"ts(object):\" binds one in that touch mode alone, an edge's, \"left_flickRight\", fires only with NVDA's edge gestures on) run NVDA commands as their keys do: "+
			strings.Join(touch, "; ")+".")
	}
	if len(globals) > 0 || len(reports) > 0 {
		out = append(out, "In browse mode a key the document has a command for (a quick navigation letter, an arrow) keeps it, and a character key with no command is kept from the page with a beep while non-command keys are trapped; in a text field its caret keys keep theirs.")
	}
	return strings.Join(out, " ")
}

// voiceOverFindGuide explains VoiceOver's find commands and Quick Nav, for
// a preset that allows pressing keys.
const voiceOverFindGuide = `VoiceOver's find commands and Quick Nav move the same VoiceOver cursor
(focus following it onto an item that can take focus). VO+Command with
a letter jumps to the next item of a kind, with Shift the previous one: H
heading, M heading of the same level, L link, V visited link, X list, T table,
J control, G graphic, P plain text, E misspelled word, Q blockquote, W
blockquote of the same level, D a different kind of item, S the same kind, B /
I / U bold / italic / underlined text, C / K / O a style / colour / font
change. VO+F opens VoiceOver's Find field (type the text, then Enter); VO+G /
VO+Shift+G find it again forwards / backwards. VO+Command+N / VO+Command+F
(with Shift, back) move to the next auto web spot (a heading or landmark) /
frame. VO+Command+Shift+} sets a web spot on the item in the VoiceOver cursor
("Web spot created"; pressed again at once, "Sweet spot set": it leads the
rotor's Web Spots list), VO+Command+Shift+{ removes it, and VO+Command+] /
VO+Command+[ move to the next / previous web spot (kept per tab and page);
VO+] / VO+[ to the next / previous window spot of all (web and auto web
spots). Hot spots: VO+Shift+1 … 0 sets that one on the cursor's item ("Hot
spot 1 set"; on its item again, removes it), VO+1 … 0 jumps there,
VO+Command+1 … 0 says its item, VO+} / VO+{ move between them, VO+Shift+X
opens the Hot Spot Chooser, and VO+Command+Shift+1 … 0 toggles watching it:
a change to its text or value is then said by VoiceOver as its new text,
wherever the cursor is.
VoiceOver says the item it lands on; "(sound: not found)" means it found
nothing (it plays a sound).
VO+Q turns single-key Quick Nav on and off: letters outside text fields then
jump instead of reaching the page (b button, h heading, 1-6 heading of that
level, l link, t table, w landmark, r text field, c form control, i image,
s static text, and the other find letters above; with Shift, back).
VO+Shift+Q (or ArrowLeft+ArrowRight) turns arrow-key Quick Nav on and off: the
arrows then don't reach the page; ArrowLeft / ArrowRight are VO+ArrowLeft /
VO+ArrowRight, Shift+ArrowLeft / Shift+ArrowRight VO+Shift+ArrowLeft /
VO+Shift+ArrowRight, ArrowRight+ArrowDown / ArrowLeft+ArrowDown are
VO+Shift+ArrowDown / VO+Shift+ArrowUp (start / stop interacting), and
ArrowUp+ArrowDown is VO+Space (press the item); ArrowLeft+ArrowUp /
ArrowRight+ArrowUp turn the rotor (as VO+Command+ArrowLeft / ArrowRight do)
and ArrowUp / ArrowDown move by it (as VO+Command+ArrowUp / ArrowDown do).
Unless told below that VoiceOver always allows keyboard commands to navigate
websites, Quick Nav leaves a key the focused widget handles itself to the page:
the single arrows in a list box, grid, tree grid, tree, menu, menu bar, tab list, radio group,
slider, spin button or combo box, and every key in a role=application. Where
a key is both NVDA's and Quick Nav's, NVDA wins: while NVDA is in "Browse"
mode (or another mode that takes the keys: native selection, input help,
one-key pass-through, review from browse mode), Quick Nav waits, and letters and arrows are NVDA's as
before; VO+ keys, and VoiceOver's open menus, Find field, label field,
keyboard help and VO lock, still take theirs.`

// nvdaReviewGuide explains NVDA's review cursor and object navigation, for a
// preset that allows pressing keys.
const nvdaReviewGuide = `NVDA's review cursor reads the page without moving focus, the page or the
browse mode cursor, in every mode (its numpad keys don't reach the page):
Numpad7 / Numpad8 / Numpad9 the previous / current / next line, Numpad4 / 5 / 6
the word, Numpad1 / 2 / 3 the character, Shift+Numpad7 / Shift+Numpad9 the top
/ bottom line, Shift+Numpad1 / Shift+Numpad3 the start / end of the line,
NumpadAdd reads to the end ("Top", "Bottom", "Left", "Right" at the edges). It
reviews the navigator object's text (object review, the default: the focused
element) or the whole page (document review, which moving the browse mode
cursor switches to); NVDA+Numpad7 / NVDA+Numpad1 switch to the next / previous
review mode ("Document review", "Object review", "Screen review", which in a
browser reads nothing). The navigator object follows focus; NVDA+Numpad8 /
NVDA+Numpad2 / NVDA+Numpad4 / NVDA+Numpad6 move it to the parent / first
child / previous / next object (layout objects are skipped), NVDA+Numpad5
says it, NVDA+NumpadSubtract moves it back to focus, NVDA+Shift+NumpadSubtract
moves focus to it, and NVDA+NumpadEnter activates what is at the review
cursor. NVDA+F9 marks the start of text to copy, NVDA+F10 selects from there to
the review cursor and, pressed again right after in the same list of actions, copies it; NVDA+Shift+F
reports the formatting at the review cursor; NVDA+Alt+Home / NVDA+Alt+End
move it to the first / last character of the selection. Pressed again right away in the same list of actions,
Numpad8 and Numpad5 spell the line or word (a third time with character
descriptions), and Numpad2 gives the character's description, then its value;
NVDA+Numpad5 spells the navigator object's text, then copies it to the
clipboard; NVDA+Shift+NumpadSubtract moves the browse mode cursor (or the
focused field's caret) to the review cursor and reads that line.`

// nvdaLaptopGuide tells an agent whose preset uses NVDA's laptop keyboard
// layout where the keys above are.
const nvdaLaptopGuide = `NVDA uses its laptop keyboard layout here: the numpad and these desktop keys
do nothing, and the same commands are on other keys. Review cursor:
NVDA+ArrowUp / NVDA+Shift+. / NVDA+ArrowDown the previous / current / next line,
NVDA+Control+ArrowLeft / NVDA+Control+. / NVDA+Control+ArrowRight the word,
NVDA+ArrowLeft / NVDA+. / NVDA+ArrowRight the character, NVDA+Control+Home /
NVDA+Control+End the top / bottom, NVDA+Home / NVDA+End the start / end of the
line, NVDA+Shift+A reads to the end. Review modes: NVDA+PageUp / NVDA+PageDown.
Objects: NVDA+Shift+ArrowUp / ArrowDown / ArrowLeft / ArrowRight for parent /
first child / previous / next, NVDA+Shift+O the current one, NVDA+Backspace to
focus, NVDA+Enter activates. Say all is NVDA+A, the current line NVDA+L, the
selection NVDA+Shift+S, and sleep mode NVDA+Shift+Z.`

// nvdaEditingGuide explains what NVDA says in an editable field in focus
// mode, for a preset that allows pressing keys.
const nvdaEditingGuide = `In an editable field in focus mode, NVDA doesn't read the field's value as it
changes: it speaks each character you type ("c", "space", "comma"; "star" in a
password field), and what the caret lands on when you move it: the character
(ArrowLeft / ArrowRight, Home / End; "blank" past the end), the word
(Control+ArrowLeft / ArrowRight) or the line (ArrowUp / ArrowDown). Backspace
says the character it deleted, Delete the character now at the caret, and Shift
with those keys says what became selected. NVDA+ArrowUp reads the whole line.
NVDA+2 and NVDA+3 cycle whether NVDA speaks typed characters and typed words
("Off", "Only in edit controls", "Always"), and NVDA+4 whether it names each
command key you press ("speak command keys on").`

// nvdaReportGuide explains NVDA's report commands, for a preset that allows
// pressing keys.
const nvdaReportGuide = `NVDA's report commands work in browse and focus mode alike (press them; they
look at the browse mode cursor in "Browse", else at the focused element, and
change nothing): NVDA+ArrowUp the current line, NVDA+Shift+ArrowUp the selected
text ("… selected" or "No selection"), NVDA+Tab the focused element ("Report
document" when nothing is), NVDA+T the window title, NVDA+K the destination of
the link at the cursor ("Not a link."), NVDA+F the formatting (font, size,
colors, bold, …), NVDA+D the details (aria-details) of the element at the
cursor ("No additional details"; pressed again on the same element, its next
details target), and NVDA+C the text on the clipboard. Press
one again right away, in the same list of actions (no other action between; in a later turn it is a first press) and NVDA+ArrowUp, NVDA+Shift+ArrowUp,
NVDA+Tab, NVDA+T and NVDA+C spell it, character by character ("D", "o",
"space"); a third time with character descriptions ("Delta", "Oscar"), except
NVDA+T, which then copies the title. NVDA+X repeats the last thing NVDA said,
and NVDA+Control+X copies it ("Copied to clipboard: …"). Pressed twice in the same list of actions, NVDA+X,
NVDA+F and NVDA+K (NVDA+Shift+ArrowUp four times) open a window of NVDA's own
that it reads aloud; it takes your keys (arrows read its lines, Alt+C copies)
until Escape closes it.`

// voiceOverReportGuide explains VoiceOver's report commands, for a preset
// that allows pressing keys.
const voiceOverReportGuide = `VoiceOver's own keys are written VO+ (Control+Option on a Mac). They reach
neither the page nor NVDA, and VoiceOver alone speaks for them, whatever
NVDA's mode: VO+Z repeats the last thing VoiceOver said, VO+Shift+C copies
it to the clipboard silently (NVDA+C then reads it), VO+Fn+F3 describes the item
in the VoiceOver cursor and VO+Fn+F4 the focused item, with its state (VO+Fn+F4
again right away in a text item: "Insertion point is 1 inch right, 0.39 inches
down from top-left corner of edit text"), VO+Fn+Command+F3
the cursor item's width and height and the part of the screen it is in (again
right away: its position on the screen and what overlaps it), VO+Fn+F3 in a text
field VoiceOver interacts with the word and character there (again: its total
and visible lines), VO+Fn+F2 reads the window's title, VO+Fn+F7
the date and time, and VO+Tab lets the next key through to the page. Fn plus a
number key stands in for the function key (VO+Fn+4), and Fn with ArrowLeft /
ArrowRight / ArrowUp / ArrowDown for Home / End / PageUp / PageDown
(VO+Fn+ArrowRight is VO+End).`

// voiceOverGestureGuide explains the voGesture action (its type filled in),
// for a preset that allows it.
const voiceOverGestureGuide = `The %s action makes a VoiceOver trackpad gesture (VoiceOver's Trackpad
Commander), heard by VoiceOver alone while NVDA is in "Focus" mode, as a VO+
key: it cuts VoiceOver's speech off and reaches neither NVDA nor the page.
Gestures do nothing until "voTwoFingerRotateClockwise" (VO with a two-finger
rotate clockwise) turns Trackpad Commander on ("Trackpad Commander on");
"voTwoFingerRotateCounterclockwise" turns it off. Most gestures are a VO key's
command, said the same (touch, tap and drag speak the cursor's item, and
"twoFingerFlickUp" reads from the top): "flickRight" / "flickLeft" VO+ArrowRight /
VO+ArrowLeft, "doubleTap" or "splitTap" VO+Space, "twoFingerFlickRight" /
"twoFingerFlickLeft" VO+Shift+ArrowDown / VO+Shift+ArrowUp (start / stop
interacting), "twoFingerRotateClockwise" / "twoFingerRotateCounterclockwise"
VO+Command+ArrowRight / ArrowLeft (turn the rotor), "flickDown" / "flickUp"
the rotor's next / previous item (VO+Command+ArrowDown / ArrowUp, silent past the last;
on a slider or stepper VoiceOver interacts with, VO+ArrowDown / VO+ArrowUp),
"twoFingerFlickDown" VO+A, "twoFingerFlickUp" reads the page from the top,
"threeFingerTap" says the scroll page ("Page N of M", and the horizontal page when the page scrolls sideways), "tripleTap" VO+Fn+F3, "touch", "tap" or "drag" say
the item in the VoiceOver cursor (a blank-area sound when none), "twoFingerScrub" Escape in
VoiceOver's menus, Find field, label field, keyboard help and scroll mode (VO+Shift+S).
In VoiceOver's open menus (Actions menu, rotor menus, Item Chooser, choosers)
"flickDown" / "flickUp" are ArrowDown / ArrowUp and "doubleTap" or "splitTap"
Return, choosing the item; other gestures do nothing there. The two-finger
double-taps near the trackpad's edges are keys too: "twoFingerDoubleTapTop"
VO+M (the menu bar), "twoFingerDoubleTapBottom" VO+D (the Dock),
"twoFingerDoubleTapLeft" VO+Fn+F1+F1 (the Application Chooser),
"twoFingerDoubleTapRight" VO+Fn+F2+F2 (the Window Chooser). Muting
("threeFingerDoubleTap"), the screen curtain ("threeFingerTripleTap")
and pausing speech ("twoFingerTap") have no simulated effect beyond cutting
VoiceOver's speech off. The three-finger flicks ("threeFingerFlickDown" /
"threeFingerFlickUp" / "threeFingerFlickRight" / "threeFingerFlickLeft")
scroll the page one viewport (silent; (sound: boundary) at the limit).`

// nvdaTouchGuide explains the nvdaTouch action (its type filled in), for a
// preset that allows it (its NVDA has a touch screen).
const nvdaTouchGuide = `The %s action makes one of NVDA's touch screen gestures, NVDA's alone as its
keys are: VoiceOver's feed gets nothing of it, only what it did on the page.
NVDA+Control+Alt+T turns NVDA's touch interaction off ("Touch interaction
disabled") and on again ("Touch interaction enabled"); while it is off NVDA
takes no gesture. What a flick does follows NVDA's touch mode:
"threeFingerTap" cycles text mode, object mode and, in browse mode, browse
mode, saying the mode ("text mode"); entering browse mode switches to browse
mode and leaving it to object mode. "tap" and "hoverDown" (with a point, in
viewport CSS pixels) read the object under the finger and make it the
navigator object; "hover" reads it only when it changed. "doubleTap" is the
navigator object's default action (NVDA+NumpadEnter), "tapAndHold" a right
click at the review cursor and "twoFingerDoubleTap" the NVDA menu (NVDA+N).
In object mode "flickUp" / "flickDown" go to the parent / first child
(NVDA+Numpad8 / Numpad2), "twoFingerFlickRight" / "twoFingerFlickLeft" to the
next / previous object (NVDA+Numpad6 / Numpad4), "flickRight" / "flickLeft" to
the next / previous object in flow (NVDA+Numpad3 / Numpad9), and
"twoFingerFlickUp" / "twoFingerFlickDown" pick the next / previous review
mode. In text mode "flickUp" / "flickDown" move the review cursor by line,
"flickLeft" / "flickRight" by character, "twoFingerFlickLeft" /
"twoFingerFlickRight" by word, "hoverUp" says its word and
"threeFingerFlickDown" reads from it to the end. In browse mode "flickDown" /
"flickUp" select the next / previous element type ("default", then
"headings", "tables", "links", "form fields", "lists", as NVDA's touch
navigation elements are set), saying it, and "flickRight" / "flickLeft" move
to the next / previous element of that type as its quick navigation key does
(H for headings), or with "default" to the next / previous object in flow.
A gesture the mode binds nothing to does nothing; in input help NVDA says the
gesture's name and what it does. NVDA binds nothing by default to "hold" (a
finger held while another taps, "hold + tap"), "pinchIn" / "pinchOut" ("2
finger pinch in") and the sequential flicks ("flickRightThenLeft" …
"flickDownThenLeft", "flick right then left"): they do something only where
NVDA's input gestures bind them. "edge" ("left", "right", "top", "bottom")
makes a gesture start from that screen edge ("left edge flick right"), which
NVDA tells apart only with its edge gestures on (the Touch Interaction
settings panel); off, it is the plain gesture.`

// nvdaModeGuide explains the nvdaChangeMode action and the modes p allows,
// for a preset that allows it.
func nvdaModeGuide(p preset.Preset) string {
	allowed := preset.AllowedNVDAModes(p)
	modes := make([]string, len(allowed))
	for i, m := range allowed {
		modes[i] = fmt.Sprintf("%q", m)
	}
	set := preset.NVDADefaults()
	if p.NVDASettings != nil {
		set = *p.NVDASettings
	}
	browse := slices.Contains(allowed, action.NVDAModeBrowse)
	// The start page has had NVDA's first focus (session.StartPageFirstFocus).
	start := fmt.Sprintf(`%q is the default.`, action.NVDAModeFocus)
	if browse && set.EnableOnPageLoad {
		start = fmt.Sprintf(`NVDA puts the page you start on, as every page it meets,
in %q mode by itself (%q mode if focus is in a field), having spoken it as on
a page load (below); the snapshot says which mode it is in.`, action.NVDAModeBrowse, action.NVDAModeFocus)
	}
	text := fmt.Sprintf(`The %s action sets NVDA's mode: %s. %s NVDA's mode
is NVDA's alone: VoiceOver, a separate program, stays on and keeps speaking
in every mode.`,
		action.TypeNVDAChangeMode, strings.Join(modes, ", "), start)
	if browse {
		lines, sel := preset.NVDALinesPerPageOf(set), preset.NVDAMaxSelectionReportingLengthOf(set)
		text += `

When a new page loads (after goTo, a link, a reload, or Chrome's own
Alt+ArrowLeft / Alt+ArrowRight back / forward and F5 reload, which NVDA
lets through in every mode), NVDA switches to
"Browse" mode by itself, as it does for every page: it says the page's title
and reads the page from the top (say all; a key you press cuts it off), or
goes to "Focus" mode if the page put focus in a field. Back on a page you
left, it reads from where its cursor was. VoiceOver, unaffected by NVDA's
mode, says the page's title and "web content" (its cursor on the page) when
the page put focus nowhere.

In "Browse" mode NVDA reads the page as NVDA users do, with its own reading
cursor, and keeps these keys from the page (use the press action):
ArrowDown / ArrowUp read the next / previous line, ArrowRight / ArrowLeft a
character, Control+ArrowRight / Control+ArrowLeft a word, Control+ArrowDown /
Control+ArrowUp the next / previous paragraph (read whole), Alt+ArrowDown /
Alt+ArrowUp the next / previous sentence, PageDown / PageUp move ` + strconv.Itoa(lines) + ` lines,
Control+Home / Control+End go to the top / bottom, and
NVDA+ArrowDown reads from the cursor to the end (say all). Single letters jump
to the next element of a kind (with Shift, the previous one): H heading, 1-9
heading of that level, K link, F form field, E edit field, B button, X check
box, R radio button, C combo box, L list, I list item, G graphic, D landmark,
T table, S separator, Q block quote, M frame, O embedded object (video, audio,
figure, …), A annotation (inserted or deleted text), V visited link, U
unvisited link, P the next paragraph of text that ends a sentence, N the text
past the next block of links; "no next heading" means there is none (W, for
errors, is "Not supported in this document" in Chrome). "<" (Shift+,) moves
to the start of the list, table, landmark or other container NVDA's cursor is
in, and "," just past its end ("Bottom" at the end of the page).
In a table each cell is a line of its own: entering a cell, NVDA says its
row's header text and "row 2" when the row changed, then its column's header
text and "column 3" when the column changed, before its text; a cell spanning
rows or columns adds "through 4" ("through row 4 column 5" for both). In a
table, Control+Alt+ArrowDown / ArrowUp / ArrowRight / ArrowLeft move to the
next / previous row or column, Control+Alt+PageUp / PageDown to the first /
last row and Control+Alt+Home / End to the first / last column, reading the
cell ("Edge of table" past the edge, "Not in a table cell" outside one);
NVDA+Control+Alt+ArrowRight / ArrowDown read on along the row / column, and
NVDA+Control+Alt+ArrowLeft / ArrowUp read the whole row / column.
NVDA+Shift+Space turns single letter navigation off (and on): while it's off,
letters, digits, punctuation and Space reach the page in "Browse" mode, the
other keys staying NVDA's; each new page starts with it on.
Enter or Space activates what the cursor is on (on a field or a widget such as
a combo box, NVDA switches to focus mode instead). Shift with the arrow keys
(Shift+Control with ArrowLeft / ArrowRight for words, with ArrowDown / ArrowUp
for paragraphs), Home / End or Page Up /
Page Down selects text ("… selected", "… unselected"; from ` + strconv.Itoa(sel) + ` characters,
"` + strconv.Itoa(sel+27) + ` characters selected"), Control+A selects the whole page, and Control+C copies the selection ("Copied to clipboard: …", or "No
selection"). Any other character key is
kept from the page, with Windows' default beep, shown as "(sound: default
beep)", so typing letters in browse mode jumps around and beeps instead of
typing: move focus into the field (Tab, or Enter on it) first. Tab, Escape and
other keys still reach the page. Like real NVDA, it switches to "Focus" mode by
itself when focus lands in a text field or a widget it can't operate in browse
mode (a combo box, list box, tree, menu, radio button, tab, …), and back to
"Browse" when focus moves on to something else or you press Escape. Escape
reaches the page instead, NVDA staying in "Focus" mode, when focus mode was
turned on by hand, or when focus is on a menu item (a check or radio menu item
too) or a grid or table cell, so the menu or grid owning that item or cell gets Escape itself;
NVDA+Space switches by hand. Switching plays a sound, shown as "(sound: focus
mode)" / "(sound: browse mode)".`
	}
	if slices.Contains(allowed, action.NVDAModeOneKeyPass) {
		text += fmt.Sprintf(`

%q (or pressing NVDA+F2) lasts one key: NVDA says "Pass next key
through", the next key goes straight to the page whatever NVDA would do with
it (in browse mode, a letter types instead of jumping, an arrow key reaches the
page), and NVDA is then back in the mode it was in.`, action.NVDAModeOneKeyPass)
	}
	if slices.Contains(allowed, action.NVDAModeInputHelp) {
		text += fmt.Sprintf(`

%q (or pressing NVDA+1) makes every key say what it would do instead of
doing it: its name, the character it would type, and what the NVDA command
bound to it does in the mode NVDA was in (e.g. "h", "moves to the next
heading"; a key NVDA has no description for says only its name). It
describes every NVDA command, including the few this simulation doesn't
perform (the Select Braille Display dialog NVDA+Control+A, Remote Access
NVDA+Alt+R and NVDA+Alt+Tab, the Python console NVDA+Control+Z and
NVDA+Control+Shift+F1); pressed outside input help, such a command's result
says "NVDA command not simulated" and nothing happens. Nothing
happens and no key reaches the page until you press NVDA+1 again (or set
another mode), and NVDA is back in the mode it was in.`, action.NVDAModeInputHelp)
	}
	if slices.Contains(allowed, action.NVDAModeNativeSelection) {
		text += fmt.Sprintf(`

%q is browse mode with NVDA's native selection mode on (or press
NVDA+Shift+F10 in browse mode; NVDA says "Native app selection mode enabled"
/ "disabled"): NVDA's text selection is mirrored into the page's own
selection, and Control+C reaches the page, which copies it itself (so its copy
handlers run), instead of NVDA copying it. Everything else is as in "Browse".
It belongs to the page: a new page starts with it off unless NVDA's settings
say otherwise, and each tab keeps its own.`, action.NVDAModeNativeSelection)
	}
	if slices.Contains(allowed, action.NVDAModeReview) {
		text += fmt.Sprintf(`

%q puts NVDA's review cursor in document review (NVDA says "Document
review"); the review keys (below) work in every mode, this
just fixes the review mode. Every other key does what it did in the mode NVDA
was in. Set another mode to leave it.`, action.NVDAModeReview)
	}
	if slices.Contains(allowed, action.NVDAModeSleep) {
		text += fmt.Sprintf(`

%q (or pressing NVDA+Shift+S) puts NVDA to sleep: it says "Sleep mode
on" and then ignores focus changes, typing and the page's other events,
saying nothing for them, but still speaks the page's live regions (an
aria-live region's, a status's, log's or alert's changes), as awake, unless
dynamic content changes are off (NVDA+5). Every key reaches the page, until
NVDA+Shift+S (or setting another mode) wakes it: "Sleep mode
off", the focused element is announced again, and NVDA is back in the mode it
was in.`, action.NVDAModeSleep)
	}
	return text
}

// nvdaSpeechGuide explains NVDA+S and the speech modes p lets it cycle
// through, or is empty when p allows only talk.
func nvdaSpeechGuide(p preset.Preset) string {
	allowed := preset.AllowedNVDASpeechModes(p)
	if len(allowed) < 2 {
		return ""
	}
	modes := make([]string, len(allowed))
	for i, m := range allowed {
		modes[i] = fmt.Sprintf("%q", m)
	}
	return fmt.Sprintf(`NVDA+S cycles NVDA's speech mode, whatever mode NVDA is in: %s
("talk" is the default; NVDA says "Speech mode on-demand", …). "on-demand"
speaks only when you ask NVDA to report something (say all, the report
commands, the review cursor's current line, word or character, input help),
"beeps" beeps instead
of speaking (shown as "(beep)"), "off" says nothing. It affects only NVDA, not
VoiceOver, and every turn it isn't "talk" you are reminded. NVDA+P cycles how
many symbols NVDA speaks by name, its symbol level ("some", the default, then
"most", "all", "none"; NVDA says "Symbol level most").`, strings.Join(modes, ", "))
}

// artifactsGuide explains the artifact actions p allows, or is empty when it
// allows none.
func artifactsGuide(p preset.Preset) string {
	if !preset.UsesArtifacts(p) {
		return ""
	}
	var b strings.Builder
	b.WriteString("Artifacts are files you leave for the user. You can only reach them with these\n")
	b.WriteString("actions, never with a file tool. They are create-only: nothing edits,\n")
	b.WriteString("overwrites or deletes one, so creating a name that already exists fails; pick\n")
	b.WriteString("another name instead. Names are plain file names with no directories.\n")
	lines := []struct {
		t    action.Type
		text string
	}{
		{action.TypeScreenshot, "- `screenshot` saves a PNG of the page (or of one `target`) as `{name}.png` for the user. You never see it; it is not your per-turn capture."},
		{action.TypeCreateArtifact, "- `createArtifact` saves `content` as `name`; include the extension, e.g. `report.md`."},
		{action.TypeReadArtifact, "- `readArtifact` returns a text artifact's content in that action's `result` next turn. Use it to keep notes across turns."},
		{action.TypeListArtifacts, "- `listArtifacts` returns every artifact name in its `result` next turn."},
	}
	for _, l := range lines {
		if preset.Allows(p, l.t) {
			b.WriteString(l.text + "\n")
		}
	}
	return strings.TrimRight(b.String(), "\n")
}

// nvdaMathGuide tells the agent how s's math settings (NVDA's Math panel,
// MathCAT's preferences) differ from NVDA's defaults, or is empty when they
// don't change what NVDA says (the rate and pauses aren't heard as words).
func nvdaMathGuide(s preset.NVDASettings) string {
	d := preset.NVDADefaults()
	prefs, defs := preset.NVDAMathPrefs(s), preset.NVDAMathPrefs(d)
	of := func(prefs [][2]string, name string) string {
		for _, p := range prefs {
			if p[0] == name {
				return p[1]
			}
		}
		return ""
	}
	var speech, nav []string
	for _, c := range []struct {
		name, what string
		nav        bool
	}{
		{"Language", "language %q", false},
		{"SpeechStyle", "speech style %s", false},
		{"Verbosity", "verbosity %s", false},
		{"Impairment", "impairment %s", false},
		{"Chemistry", "chemistry %s", false},
		{"NavMode", "navigation mode %s", true},
		{"NavVerbosity", "navigation verbosity %s", true},
		{"CopyAs", "Control+C copying as %s", true},
	} {
		if v := of(prefs, c.name); v != of(defs, c.name) {
			if c.nav {
				nav = append(nav, fmt.Sprintf(c.what, v))
			} else {
				speech = append(speech, fmt.Sprintf(c.what, v))
			}
		}
	}
	var out []string
	if len(speech) > 0 {
		out = append(out, "NVDA speaks math (MathCAT) with "+strings.Join(speech, ", ")+" (English ClearSpeak, Medium, by default).")
	}
	if of(prefs, "SpeechSound") == string(preset.NVDAMathBeep) {
		out = append(out, `NVDA beeps before and after math's speech ("(sound: math start beep)", "(sound: math end beep)").`)
	}
	if s.Math.Overview {
		nav = append(nav, `describing an equation as NVDA+Alt+M enters it ("fraction") instead of speaking it`)
	}
	if s.Math.ResetNavMode {
		nav = append(nav, "each new equation starting in that navigation mode")
	}
	if !s.Math.ResetOverview {
		nav = append(nav, "the speak or describe choice kept from equation to equation")
	}
	if !s.Math.AutoZoomOut {
		nav = append(nav, "no automatic zoom out of fractions, roots and scripts")
	}
	if len(nav) > 0 {
		out = append(out, "NVDA+Alt+M's math navigation runs with "+strings.Join(nav, ", ")+" (Enhanced, Medium, MathML by default).")
	}
	return strings.Join(out, " ")
}

// withArticle is the control c of preset.VoiceOverControls with its
// indefinite article: "an image", "a checkbox"; text, a mass noun, as
// "text (static text said without a role word)".
func withArticle(c string) string {
	if c == preset.VoiceOverControlText {
		return "text (static text said without a role word)"
	}
	if strings.IndexByte("aeiou", c[0]) >= 0 {
		return "an " + c
	}
	return "a " + c
}

// moreContentName is Apple's menu wording for a "When an item has more
// content" setting.
func moreContentName(m preset.VoiceOverMoreContent) string {
	if m == preset.VoiceOverMoreContentDoNothing {
		return "Do Nothing"
	}
	return "Play Sound"
}
