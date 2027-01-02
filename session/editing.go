package session

import (
	"slices"
	"strings"
	"unicode"
	"unicode/utf16"
	"unicode/utf8"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/nvdalocale"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// The simulated NVDA in an editable field in focus mode (NVDA's
// editableText.EditableText scripts and speech.speakTypedCharacters, with its
// defaults): a value change in the field isn't spoken
// (EditableTextWithAutoSelectDetection ignores it, see preset); what NVDA
// says comes from the keys instead:
//
//   - a typed character is spoken as it's typed (speakTypedCharacters is
//     "only in edit controls" by default; speakTypedWords is off): "c", "a",
//     "space", and "star" in a password field (PROTECTED_CHAR);
//   - moving the caret speaks the character at it (the arrows, Home / End:
//     "blank" past the end), the word (Control+ArrowLeft / ArrowRight) or
//     the line (ArrowUp / ArrowDown, Page Up / Page Down, Control+Home /
//     End, Control+ArrowUp / ArrowDown);
//   - Backspace speaks the character it deleted (Control+Backspace the
//     word), the one before the caret (a selection's active end), Delete
//     the character now at the caret (Control+Delete the word);
//   - every change to the field's selection is spoken after the key's own
//     speech, by NVDA's auto select detection (autoselect.go): Shift with
//     those keys and Control+A ("… selected", "… unselected"), a plain
//     arrow collapsing a selection ("… unselected"), a key typed or deleted
//     over one ("selection removed"), an autocomplete selecting its
//     completion ("… selected", then "… selected instead"), and the page's
//     own script selecting text.
//
// The field's text and caret are read before and after the key, so what is
// spoken is what the browser did with it. VoiceOver echoes the same keys its
// own way, its items its alone (see voiceover_editing.go).

type editKind int

const (
	editNone editKind = iota
	editChar
	editMoveChar
	editMoveWord
	editMoveLine
	editBackspace
	editBackspaceWord
	editDelete
	editDeleteWord
	editSelect
	editNewLine
	editMoveSentence
	editMoveParagraph
)

// editKindOf is what NVDA does with k in an editable field.
func editKindOf(k key) editKind {
	if k.numLock { // the numpad with Num Lock on types
		if _, ok := numLockRune(k); ok {
			return editChar
		}
		return editNone
	}
	if k.option {
		// The Mac's Option key: NVDA runs on Windows and has none, so it
		// echoes nothing for it, Option+ArrowUp / ArrowDown included
		// (maceditkeys.go).
		return editNone
	}
	if k.alt && !k.ctrl && !k.shift && !k.meta && !k.nvda && (k.base == "ArrowUp" || k.base == "ArrowDown") {
		return editMoveSentence // caret_previousSentence, caret_nextSentence
	}
	if k.nvda || k.alt || k.meta {
		return editNone
	}
	if k.isChar() || (k.base == "Space" && !k.ctrl) {
		return editChar
	}
	move := map[string]bool{"ArrowLeft": true, "ArrowRight": true, "ArrowUp": true, "ArrowDown": true,
		"Home": true, "End": true, "PageUp": true, "PageDown": true}
	switch {
	case (k.base == "Enter" || k.base == "NumpadEnter") && !k.ctrl && !k.shift:
		return editNewLine // caret_newLine (kb:enter, kb:numpadEnter)
	case k.ctrl && !k.shift && strings.EqualFold(k.base, "a"):
		return editSelect
	case k.shift && move[k.base]:
		return editSelect
	case k.base == "Backspace" && k.ctrl:
		return editBackspaceWord
	case k.base == "Backspace":
		return editBackspace
	case (k.base == "Delete" || k.base == "NumpadDecimal") && k.ctrl:
		return editDeleteWord
	case k.base == "Delete" || k.base == "NumpadDecimal":
		return editDelete
	case k.ctrl && (k.base == "ArrowLeft" || k.base == "ArrowRight"):
		return editMoveWord
	case k.ctrl && (k.base == "ArrowUp" || k.base == "ArrowDown"):
		return editMoveParagraph // caret_previousParagraph, caret_nextParagraph
	case k.base == "ArrowLeft" || k.base == "ArrowRight" || (!k.ctrl && (k.base == "Home" || k.base == "End")):
		return editMoveChar
	case move[k.base]:
		return editMoveLine
	}
	return editNone
}

// movesCaret reports whether a key of kind moves the caret (or the
// selection) without changing the text: NVDA's caret scripts, whose
// _caretScriptPostMovedHelper forgets the word being typed
// (speech.clearTypedWordBuffer).
func movesCaret(kind editKind) bool {
	switch kind {
	case editMoveChar, editMoveWord, editMoveLine, editMoveParagraph, editMoveSentence, editSelect:
		return true
	}
	return false
}

// fieldCaret is an editable field's text (a password's as bullets, as
// Chrome exposes it) and its selection, in characters.
type fieldCaret struct {
	Text       string `json:"text"`
	Start, End int
	Protected  bool `json:"protected"`
	OK         bool `json:"ok"`
	Rich       bool `json:"rich"` // a contenteditable: a rich text editor (see richedit.go)
	// Backward is set when the selection's active end, where the caret is
	// (Chromium's IA2 caret offset: its focus), is its start.
	Backward bool `json:"backward"`
	// Wraps are where a textarea's text wraps onto another line as it is
	// laid out, not at a line break: the offsets the wrapped lines start at
	// (Chromium's IA2 line boundary is the line drawn, its inline text
	// boxes'). See wrapsJS.
	Wraps []int `json:"wraps"`
	// Lang is the field's language (normalized, see normalizeLang): its
	// nearest lang attribute, else its document's (fieldLangJS, then the
	// document's Content-Language header by DocURL, then the browser's
	// Accept; see doclang.go), as Chromium gives its text NVDA.
	Lang   string `json:"lang"`
	DocURL string `json:"docURL"`
	Accept string `json:"accept"`
	// Spell is set when Chrome's own spell checker checks the field's text
	// (spellFieldJS), and Typing is where the last edit in it left the
	// caret, if it is still there (UTF-16), -1 otherwise: see spellcheck.go.
	// Only an <input>'s or <textarea>'s.
	Spell  bool `json:"spell"`
	Typing int  `json:"typing"`
}

// fieldLangJS is element el's language as the page tells it, as Blink
// gives its text (AXObject::Language, inherited): its nearest non-empty
// lang attribute, else its document's (docLangJS), "" for neither.
const fieldLangJS = `(el) => {
  for (let p = el; p && p.nodeType === 1; p = p.parentElement) {
    const l = p.getAttribute('lang');
    if (l) return l;
  }
  return ` + docLangJS + `;
}`

// wrapsJS finds where textarea el's text wraps, as the offsets (UTF-16)
// its wrapped lines start at: its text laid out again in a hidden element
// with its font, spacing and width, each character's line from its box's
// top. White space hanging at a line's end stays on it, as Chrome's line
// boxes keep it. None for a textarea that doesn't wrap, or past
// maxWrapChars characters (the cost of a box per character).
const wrapsJS = `(el) => {
  if (!(el instanceof HTMLTextAreaElement)) return [];
  const v = el.value;
  if (!v || v.length > ` + maxWrapChars + `) return [];
  const cs = getComputedStyle(el);
  if (cs.whiteSpace === 'pre' || cs.whiteSpace === 'nowrap' || (el.getAttribute('wrap') || '').toLowerCase() === 'off') return [];
  const m = document.createElement('div');
  for (const p of ['fontFamily', 'fontSize', 'fontWeight', 'fontStyle', 'fontVariant', 'fontStretch', 'letterSpacing', 'wordSpacing',
    'lineHeight', 'textIndent', 'textTransform', 'tabSize', 'wordBreak', 'overflowWrap', 'hyphens', 'direction', 'whiteSpace']) m.style[p] = cs[p];
  Object.assign(m.style, { position: 'absolute', visibility: 'hidden', top: '0', left: '-99999px', padding: '0', border: '0', boxSizing: 'content-box',
    width: (el.clientWidth - parseFloat(cs.paddingLeft) - parseFloat(cs.paddingRight)) + 'px' });
  const t = document.createTextNode(v);
  m.appendChild(t);
  document.body.appendChild(m);
  const r = document.createRange(), out = [];
  let top = null;
  for (let i = 0; i < v.length; i++) {
    if (v[i] === '\n') { top = null; continue; }
    const c = v.charCodeAt(i);
    if (c >= 0xDC00 && c <= 0xDFFF) continue;
    r.setStart(t, i); r.setEnd(t, i + (c >= 0xD800 && c <= 0xDBFF ? 2 : 1));
    const rects = r.getClientRects();
    if (!rects.length) continue;
    const y = rects[0].top;
    if (top !== null && y > top + 1) out.push(i);
    top = y;
  }
  m.remove();
  return out;
}`

// maxWrapChars is the longest textarea text wrapsJS lays out (as a string,
// for the script).
const maxWrapChars = "10000"

// fieldCaretJS reads the focused field's text and selection: an input's or
// textarea's value, or a contenteditable's text up to the selection.
const fieldCaretJS = `function () {
  const el = this;
  if (el instanceof HTMLInputElement || el instanceof HTMLTextAreaElement) {
    const protectedField = el.type === 'password';
    let start = el.value.length, end = start;
    try { if (typeof el.selectionStart === 'number') { start = el.selectionStart; end = el.selectionEnd; } } catch (e) {}
    const text = protectedField ? '•'.repeat(el.value.length) : el.value;
    const spell = (` + spellFieldJS + `)(el);
    return { ok: true, text, Start: start, End: end, protected: protectedField, backward: el.selectionDirection === 'backward', wraps: (` + wrapsJS + `)(el), lang: (` + fieldLangJS + `)(el),
      docURL: location.href, accept: (navigator.languages && navigator.languages[0]) || '',
      spell: spell.on, typing: spell.typing ? spell.typing.at : -1 };
  }
  if (el.isContentEditable) {
    const text = el.innerText;
    const sel = el.ownerDocument.getSelection();
    const offset = (node, off) => {
      if (!node || !el.contains(node)) return text.length;
      const r = el.ownerDocument.createRange();
      r.selectNodeContents(el);
      r.setEnd(node, off);
      return r.toString().length;
    };
    const a = offset(sel.anchorNode, sel.anchorOffset), f = offset(sel.focusNode, sel.focusOffset);
    return { ok: true, text, Start: Math.min(a, f), End: Math.max(a, f), backward: f < a, protected: false, rich: true };
  }
  return { ok: false };
}`

// nvdaEditing reports whether NVDA speaks for keys in a's focused field: in
// focus mode, on an editable field that isn't read-only.
func nvdaEditing(a *announcer) bool {
	return nvdaTyping(a) && preset.NVDAEditable(a.last)
}

// nvdaTyping reports whether keys reach the page with NVDA listening: focus
// mode (or review mode over it), where the focused field's own speech runs
// for them. Typed characters are echoed in more modes (see nvdaHears).
func nvdaTyping(a *announcer) bool {
	if a == nil || a.nvda == nil || a.cdp == nil {
		return false
	}
	switch modeOf(a.nvda) {
	case action.NVDAModeFocus:
		return true
	case action.NVDAModeReview:
		return a.nvda.before == action.NVDAModeFocus
	}
	return false
}

// nvdaHears reports whether NVDA hears the characters that keys reaching
// the page type: whenever it is awake and not in input help, browse mode
// included (single letter navigation or trapNonCommandGestures off, one-key
// pass-through, a still-focused field). A typed character fires
// event_typedCharacter on the focus whatever the mode, browse mode having no
// handler of its own; only sleep mode drops it (eventHandler's sleepMode).
func nvdaHears(a *announcer) bool {
	if a == nil || a.nvda == nil || a.cdp == nil {
		return false
	}
	switch modeOf(a.nvda) {
	case action.NVDAModeSleep, action.NVDAModeInputHelp, action.NVDAModeOneKeyPass:
		return false
	}
	return true
}

// NVDA's typing echo settings (config's TypingEcho; preset.NVDASettings'
// SpeakTypedCharacters and SpeakTypedWords): speakTypedCharacters is "Only
// in edit controls" by default, speakTypedWords "Off". NVDA+2 and NVDA+3
// cycle them, off, only in edit controls, always.
var echoOrder = []preset.NVDATypingEcho{preset.NVDAEchoOff, preset.NVDAEchoEditControls, preset.NVDAEchoAlways}

var echoLabels = []string{"Off", "Only in edit controls", "Always"}

// nextEcho is the echo setting NVDA+2 / NVDA+3 go to from mode.
func nextEcho(mode preset.NVDATypingEcho) preset.NVDATypingEcho {
	i := slices.Index(echoOrder, mode)
	return echoOrder[(i+1)%len(echoOrder)]
}

// echoLabel is NVDA's name for echo setting mode (TypingEcho's
// displayString).
func echoLabel(mode preset.NVDATypingEcho) string {
	return echoLabels[max(slices.Index(echoOrder, mode), 0)]
}

// echoes reports whether echo setting mode speaks, for a focused element
// that is editable or not.
func echoes(mode preset.NVDATypingEcho, editable bool) bool {
	return mode == preset.NVDAEchoAlways || (mode == preset.NVDAEchoEditControls && editable)
}

// typedCharacter is NVDA's speech.speakTypedCharacters for r, a character
// the page was typed: a letter, mark or digit goes into the word being typed,
// a backspace takes one out, anything else ends the word, which is spoken
// when speakTypedWords says so; then r itself is spoken (a printable one)
// when speakTypedCharacters says so. In a password field a word isn't
// spoken, and every character is "star". A lowercase letter typed with Caps
// Lock on beeps after (see togglekeys.go).
func typedCharacter(a *announcer, r rune) {
	typedCharacterIn(a, r, preset.NVDAEditable(a.last), a.last != nil && a.last.Protected)
}

// typedCharacterIn is typedCharacter in a focus that is editable or not,
// protected (a password field) or not: the page's focused element's for
// typedCharacter, a JavaScript dialog's control (see jsdialog.go).
func typedCharacterIn(a *announcer, r rune, editable, protected bool) {
	st := a.nvda
	switch {
	case unicode.IsLetter(r) || unicode.IsMark(r) || unicode.IsNumber(r):
		st.typedWord = append(st.typedWord, r)
	case r == '\b':
		if len(st.typedWord) > 0 {
			st.typedWord = st.typedWord[:len(st.typedWord)-1]
		}
	case r == 0x7f:
		return
	case len(st.typedWord) > 0:
		word := string(st.typedWord)
		st.typedWord = nil
		if echoes(preset.NVDATypedWordsOf(st.settings), editable) && !protected {
			sayNVDA(a, word)
		}
	}
	if r >= 0x20 && echoes(preset.NVDATypedCharactersOf(st.settings), editable) {
		sayNVDA(a, typedEchoIn(localeOf(a), speechLocale(a), settingsOf(a), capPitch(a), r, protected)...)
	}
	lowercaseBeep(a, r)
}

// typedRune is the character pressing k types (Windows' WM_CHAR): a
// character key's, the space, Enter's carriage return, Tab, Backspace,
// Escape, and Control with a letter its control character; false for a key
// that types none. A numpad key with Num Lock on types its digit or symbol.
func typedRune(k key) (rune, bool) {
	if k.numLock {
		return numLockRune(k)
	}
	if k.nvda || k.alt || k.meta {
		return 0, false
	}
	if k.ctrl {
		if r := []rune(strings.ToLower(k.base)); len(r) == 1 && r[0] >= 'a' && r[0] <= 'z' {
			return r[0] - 'a' + 1, true
		}
		return 0, false
	}
	switch k.base {
	case "Space":
		return ' ', true
	case "Enter":
		return '\r', true
	case "Tab":
		return '\t', true
	case "Backspace":
		return '\b', true
	case "Escape":
		return 0x1b, true
	}
	if !k.isChar() {
		return 0, false
	}
	r, _ := utf8.DecodeRuneInString(k.base)
	if k.shift {
		r, _ = utf8.DecodeRuneInString(strings.ToUpper(k.base))
	}
	return r, true
}

// caretOf reads a's focused field, its selection in runes of its text (the
// page's offsets count UTF-16 code units: a character outside the Basic
// Multilingual Plane, an emoji, is two).
func caretOf(a *announcer) fieldCaret {
	var c fieldCaret
	if err := callOnFocus(a, fieldCaretJS, &c); err != nil {
		return fieldCaret{}
	}
	a.cdp.Send("Runtime.releaseObjectGroup", map[string]any{"objectGroup": reportGroup}) //nolint:errcheck // best-effort cleanup
	// A password's bullets are one per code unit already.
	if !c.Protected {
		c.Start, c.End = runeOffset(c.Text, c.Start), runeOffset(c.Text, c.End)
		for i, w := range c.Wraps {
			c.Wraps[i] = runeOffset(c.Text, w)
		}
	}
	header := ""
	if c.Lang == "" && c.DocURL != "" {
		header = contentLangsOf(a)(c.DocURL)
	}
	c.Lang = docLanguage(c.Lang, header, c.Accept)
	return c
}

// fieldLocale is the locale NVDA spells field c's text with: its
// language's, NVDA's default language's (speechLocale) for text without one
// or in the default language (see textLanguage).
func fieldLocale(a *announcer, c fieldCaret) *nvdalocale.Locale {
	return localeFor(a, textLanguage(a, c.Lang))
}

// inFieldLang marks items, text of field c, with its language, as NVDA
// reads a field's text (its IA2 text attributes' language): the switch to
// it reported, its symbols (see sayNVDA).
func inFieldLang(c fieldCaret, items ...string) []string {
	if c.Lang == "" || len(items) == 0 {
		return items
	}
	return append(append([]string{langItem(c.Lang)}, items...), langItem(""))
}

// runeOffset is the rune offset in text of UTF-16 offset u (one inside a
// surrogate pair is the character's).
func runeOffset(text string, u int) int {
	n, at := 0, 0
	for _, r := range text {
		if at >= u {
			break
		}
		at += utf16.RuneLen(r)
		n++
	}
	return n
}

// utf16Offset is the UTF-16 offset of rune offset n in text.
func utf16Offset(text []rune, n int) int {
	u := 0
	for _, r := range text[:min(max(n, 0), len(text))] {
		u += utf16.RuneLen(r)
	}
	return u
}

// pressInField presses key on the page as press does, with NVDA's speech for
// it when NVDA is in an editable field in focus mode, then VoiceOver's echo
// of what it did when VoiceOver hears it (see voiceover_editing.go).
func pressInField(b *Browser, key string, press func() error) error {
	a := b.announcer
	if a == nil {
		return press()
	}
	var vo *voiceOverCaret
	k := parseKey(key)
	if macPaste(k) {
		// Command+V pastes the session's clipboard: what NVDA copied while a
		// dialog froze the page goes on the page's first (syncClipboard).
		a.mu.Lock()
		syncClipboard(a)
		a.mu.Unlock()
	}
	echoes, line := voiceOverKeyEchoes(k)
	if echoes {
		processAnnouncements(a)
		a.mu.Lock()
		vo = voiceOverStartIn(a, voiceOverKeyMoves(k) || voiceOverSelectAll(k), voiceOverKeyEdits(k))
		if vo != nil {
			vo.docMove = macLineArrival(k)
		}
		a.mu.Unlock()
	}
	var echo func()
	if vo != nil {
		echo = func() { voiceOverEnd(a, vo, line, voiceOverKeyByWord(k)) }
	}
	if len(macEditingCommands(k)) > 0 {
		// A Mac editing key (maceditkeys.go): NVDA has no Option or Command
		// key, so it reports no selection change the key made either.
		quietNVDASelection(a, true)
		defer quietNVDASelection(a, false)
	}
	return pressInFieldNVDA(b, key, press, echo)
}

// quietNVDASelection keeps NVDA's auto select detection (autoselect.go)
// from the selection change a Mac editing key makes: on, the page's
// selection events wait (fieldKey); off, once they are read, the selection
// NVDA saw last is the field's now, so nothing is spoken for it.
func quietNVDASelection(a *announcer, on bool) {
	if !on {
		processAnnouncements(a)
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	st := a.nvda
	if st == nil {
		return
	}
	st.fieldKey = on
	if !on && st.autoSel != nil && a.last != nil && a.last.NodeID == st.autoSel.node {
		if now := readAutoSelect(a, st.autoSel); now != nil {
			st.autoSel = now
		}
	}
}

// pressInFieldNVDA is pressInField with NVDA's speech, and echo (nil for
// none) called with a.mu held right after the key reached the page: before
// the announcer reads what the page queued meanwhile (a live region), as
// VoiceOver hears the value change first.
func pressInFieldNVDA(b *Browser, key string, press func() error, echo func()) error {
	a := b.announcer
	// A key that opens a JavaScript dialog returns at once (see jsdialog.go),
	// with a.mu held or not.
	ungated := press
	press = func() error { return gateRun(a.gate, ungated) }
	processAnnouncements(a)
	a.mu.Lock()
	// The popup row NVDA's focus is on before the key (formpopup.go).
	popupBefore := popupNodeID(a.last)
	// The active descendant Chromium gives NVDA as its focus before the key.
	descendantBefore := activeDescendantID(a.last)
	k := numLockKey(a.nvda, parseKey(key))
	kind := editNone
	if nvdaEditing(a) && (a.nvda == nil || !a.nvda.keySent) {
		kind = editKindOf(k)
	}
	if a.nvda != nil {
		a.nvda.keySent = false
	}
	// The field the key is pressed in (nvdaBrailleCaret follows its caret).
	fieldNode := focusNodeOf(a)
	// NVDA's auto select detection (autoselect.go): once the key's own
	// speech is done, the selection change it (or the page, in answer to it)
	// made, the page's selection events waiting till then.
	if kind != editNone {
		seedAutoSelect(a)
		a.nvda.fieldKey = true
		defer func() {
			a.mu.Lock()
			if changesText(kind) {
				textChanged(a)
			}
			processLocked(a)
			a.nvda.fieldKey = false
			detectSelectionChange(a)
			// The review cursor follows the caret (review.handleCaretMove).
			reviewFollowField(a)
			// NVDA's braille display follows it too, in the same field
			// (braille.handler.handleCaretMove, nvdabraille.go).
			if a.last != nil && a.last.NodeID == fieldNode {
				nvdaBrailleCaret(a, nil)
			}
			a.mu.Unlock()
		}()
	}
	// Skim reading (allowSkimReadingInSayAll): a move by line, paragraph,
	// page or sentence (editMoveLine, editMoveParagraph, editMoveSentence:
	// the caret scripts whose resumeSayAllMode is the caret's) during say
	// all in the field moves the caret without reading where it went, and
	// say all goes on from there.
	skim := false
	if st := a.nvda; st != nil {
		skim = st.fieldSayAllCut && (kind == editMoveLine || kind == editMoveParagraph || kind == editMoveSentence) && nvdaSettingsOf(st).AllowSkimReadingInSayAll
		if !loneModifier(st, k) {
			st.fieldSayAllCut = false // a modifier leaves it to the next key
		}
	}
	var before fieldCaret
	if kind != editNone {
		before = caretOf(a)
	}
	// In a rich text editor, deleting reads its text as
	// NVDA does, from the virtual buffer's lines (see richedit.go); its
	// selection is read so after the key (autoselect.go).
	rich := false
	switch kind {
	case editBackspace, editBackspaceWord, editDelete, editDeleteWord, editNewLine:
		if before.Rich {
			if c := richCaretOf(a); c.OK {
				before, rich = c, true
			}
		}
	}
	// A rich text editor's text before a key NVDA moves its caret for
	// itself: by sentence, or by paragraph in a paragraph style of its own.
	style := nvdaSettingsOf(a.nvda).ParagraphStyle
	ownParagraph := kind == editMoveParagraph && (style == preset.NVDAParagraphSingleLineBreak || style == preset.NVDAParagraphMultiLineBreak)
	var richBefore richText
	if before.Rich && (kind == editMoveSentence || ownParagraph) {
		richBefore = richTextOf(a)
	}
	caretNow := func() fieldCaret {
		if rich {
			if c := richCaretOf(a); c.OK {
				return c
			}
		}
		return caretOf(a)
	}
	if nvdaTyping(a) {
		switch {
		case movesCaret(kind):
			a.nvda.typedWord = nil // the caret moved: the word being typed is forgotten
		case kind == editNone:
		default:
			a.nvda.edit.at = false // the text changed: an editor's lines move on
		}
	}
	// NVDA's typing echo (event_typedCharacter on the focus), in every mode
	// NVDA hears the page's keys in, browse mode too: the focus's editable
	// and read-only state decides.
	if nvdaHears(a) {
		if r, ok := typedRune(k); ok {
			if k.isChar() && a.nvda.keys.capsLock {
				r = capsLockRune(r) // as perform pressed it (capsLockPress)
			}
			typedCharacter(a, r)
		}
	}
	if (kind == editBackspace || kind == editBackspaceWord) && before.OK {
		// NVDA's backspace script speaks what went before the page's events
		// queued meanwhile run (a combo box collapsing, a live region): its
		// _hasCaretMoved only queues them, even a focus change. Holding a.mu
		// keeps the announcer from reading them until then (the page's
		// signal only wakes it).
		err := press()
		if err == nil {
			if after := caretNow(); after.OK {
				speakEdit(a, kind, before, after)
			}
			if echo != nil {
				echo()
			}
		}
		a.mu.Unlock()
		processAnnouncements(a)
		return err
	}
	// A paragraph style of NVDA's own moves the caret itself, the key not
	// reaching the page (see fieldparagraph.go), in a rich text editor too
	// (its text as NVDA reads it, see richedit.go).
	if ownParagraph && before.OK && (!before.Rich || richBefore.ok) {
		if before.Rich {
			moveRichParagraph(a, richBefore, style, k.base == "ArrowDown", skim)
		} else {
			moveFieldParagraph(a, before, style, k.base == "ArrowDown", skim)
		}
		a.mu.Unlock()
		return nil
	}
	if echo != nil {
		err := press()
		if err == nil {
			echo()
		}
		a.mu.Unlock()
		if err != nil {
			return err
		}
	} else {
		a.mu.Unlock()
		if err := press(); err != nil {
			return err
		}
	}
	// Chromium's focus inside a focused date, time or media element's shadow
	// tree, which the key may have moved (shadowfocus.go).
	shadowKeyNVDA(a)
	// A character that ends a word after a spelling error: NVDA's error
	// sound (see typingalerts.go), once the page has had the key.
	if r, ok := typedRune(k); ok && (kind == editChar || kind == editNewLine) {
		processAnnouncements(a)
		a.mu.Lock()
		spellingErrorAlert(a, r)
		a.mu.Unlock()
	}
	if kind == editNone || kind == editChar || !before.OK {
		return nil
	}
	processAnnouncements(a)
	a.mu.Lock()
	// A key that opened, moved or closed a popup Chrome draws for the field
	// (formpopup.go) gave NVDA a focus event, which its caret script waits
	// for: it speaks no line then (EditableText._hasCaretMoved). So did one
	// that set, moved or removed the field's active descendant (an editable
	// combo box's list box option), Chromium's focus (GetFocus).
	if popupNodeID(a.last) != popupBefore || activeDescendantID(a.last) != descendantBefore {
		a.mu.Unlock()
		return nil
	}
	if kind == editMoveSentence {
		if before.Rich {
			moveRichSentence(a, richBefore, k.base == "ArrowDown", skim)
		} else {
			moveBySentence(a, before, k.base == "ArrowDown", skim)
		}
		a.mu.Unlock()
		return nil
	}
	after := caretNow()
	if skim && after.OK {
		fieldSayAll(a, a.nvda.sayAllScript) // startedFromScript=None: the say all's own
		a.mu.Unlock()
		return nil
	}
	switch {
	case !after.OK:
	case after.Rich && kind == editMoveParagraph && richEditSpeech(a, editMoveLine):
		// A rich text editor's paragraph: its line, as the buffer has it.
	case after.Rich && (kind == editMoveChar || kind == editMoveWord || kind == editMoveLine) && richEditSpeech(a, kind):
		// A rich text editor's caret, read through its fields.
	default:
		speakEdit(a, kind, before, after)
	}
	// A caret that didn't move (an arrow at the field's edge), with
	// autoPassThroughOnCaretMove: after the field's own speech, the key
	// again in browse mode, from that edge (see leaveFieldAtEdge).
	stuck := after.OK && after.Start == before.Start && after.End == before.End && after.Text == before.Text
	left := stuck && (kind == editMoveChar || kind == editMoveLine || kind == editMoveParagraph) && leaveFieldAtEdge(a, k)
	a.mu.Unlock()
	if left {
		_, _, err := nvdaKey(b, key)
		a.mu.Lock()
		finishLeavingField(a)
		a.mu.Unlock()
		return err
	}
	return nil
}

// typeInField types text on the page, character by character with NVDA's
// typing echo and field speech when keys reach the page with NVDA listening
// (focus mode), with its typing echo alone when NVDA hears them elsewhere
// (see nvdaHears), otherwise at once. A line break is Enter and a tab Tab,
// which NVDA's "speak command keys" names.
func typeInField(b *Browser, text string) error {
	return typeIn(b, text, true)
}

// typeIn is typeInField; commandKeys is unset for a character nvdaKey has
// already had (and named, as a command key). Caps Lock on swaps the case of
// its letters.
func typeIn(b *Browser, text string, commandKeys bool) error {
	text = capsLockText(b, text)
	keyboard := b.active.Keyboard()
	a := b.announcer
	if a == nil {
		return keyboard.Type(text)
	}
	a.mu.Lock()
	typing, hears := nvdaTyping(a), nvdaHears(a)
	voEdit := !typing && !hears && voiceOverEditingIn(a, true)
	a.mu.Unlock()
	// A key that opens a JavaScript dialog returns at once (see jsdialog.go),
	// with a.mu held or not.
	keyboard = gatedKeyboard{Keyboard: keyboard, gate: a.gate}
	// Each key cuts NVDA off (interrupt.go), unless nvdaKey had it already.
	cut := func(r rune) {
		if !commandKeys {
			return
		}
		switch r {
		case '\n':
			cutOffForKey(b, "Enter")
		case '\t':
			cutOffForKey(b, "Tab")
		default:
			cutOffForKey(b, string(r))
		}
	}
	if !typing && hears {
		// NVDA outside focus mode (browse mode passing the characters to
		// the page): its typing echo for each, before the page has it, but
		// none of a field's own speech.
		for _, r := range text {
			cut(r)
			typed := r
			if r == '\n' {
				typed = '\r' // Enter's character
			}
			a.mu.Lock()
			typedCharacter(a, typed)
			a.mu.Unlock()
			if err := keyboard.Type(string(r)); err != nil {
				return err
			}
			processAnnouncements(a)
		}
		return nil
	}
	if voEdit {
		// NVDA not listening (asleep, say) with keys reaching a field
		// VoiceOver hears: its echo for each character alone.
		for _, r := range text {
			cut(r)
			a.mu.Lock()
			var vo *voiceOverCaret
			if r != '\t' {
				vo = voiceOverStartIn(a, false, true)
			}
			var err error
			if vo == nil {
				a.mu.Unlock()
				err = keyboard.Type(string(r))
				a.mu.Lock()
			} else {
				err = keyboard.Type(string(r))
				if err == nil {
					voiceOverEnd(a, vo, false, false)
				}
			}
			a.mu.Unlock()
			if err != nil {
				return err
			}
			processAnnouncements(a)
		}
		return nil
	}
	if !typing {
		if text != "" {
			cut([]rune(text)[0]) // what NVDA said before; the rest go at once
		}
		return keyboard.Type(text)
	}
	for _, r := range text {
		cut(r)
		a.mu.Lock()
		fieldNode := focusNodeOf(a)
		// NVDA's auto select detection on the field (autoselect.go): the
		// page's selection events wait for the character.
		seedAutoSelect(a)
		if a.nvda != nil {
			a.nvda.fieldKey = true
		}
		switch r {
		case '\n':
			if commandKeys {
				speakCommandKey(a, key{base: "Enter"})
			}
			typedCharacter(a, '\r')
		case '\t':
			if commandKeys {
				speakCommandKey(a, key{base: "Tab"})
			}
			typedCharacter(a, '\t')
		default:
			typedCharacter(a, r)
		}
		// VoiceOver echoes what the character did (Tab leaves the field),
		// before what the page queued meanwhile: a.mu stays held across the
		// key, as for NVDA's Backspace.
		var vo *voiceOverCaret
		if r != '\t' {
			vo = voiceOverStartIn(a, false, true) // a typed character changes the text
		}
		var err error
		if vo == nil {
			a.mu.Unlock()
			err = keyboard.Type(string(r))
			a.mu.Lock()
		} else {
			err = keyboard.Type(string(r))
			if err == nil {
				voiceOverEnd(a, vo, false, false)
			}
		}
		if a.nvda != nil {
			if err == nil && r != '\t' {
				textChanged(a)
			}
			if err != nil {
				a.nvda.fieldKey = false
			}
		}
		a.mu.Unlock()
		if err != nil {
			return err
		}
		processAnnouncements(a)
		a.mu.Lock()
		spellingErrorAlert(a, r)
		// The selection change the character made (typed over a selection),
		// or the page in answer to it (an inline autocomplete), after its echo.
		if a.nvda != nil {
			a.nvda.fieldKey = false
		}
		detectSelectionChange(a)
		// The review cursor follows the caret (review.handleCaretMove: the
		// caret event Chromium fires as the text changes).
		reviewFollowField(a)
		// So does NVDA's braille display, in the same field (nvdabraille.go).
		if a.last != nil && a.last.NodeID == fieldNode {
			nvdaBrailleCaret(a, nil)
		}
		a.mu.Unlock()
	}
	return nil
}

// speakCommandKey says k's name ("tab", "NVDA+t", "ctrl+home") when NVDA's
// "speak command keys" is on (NVDA+4; off by default) and k is a command key
// (inputCore, KeyboardInputGesture.shouldReportAsCommand): not a character
// (a single character, or the space, with Shift at most), not a modifier on
// its own and not a toggle (Caps Lock, Num Lock, Scroll Lock). NVDA says it
// before the key does anything.
func speakCommandKey(a *announcer, k key) {
	if a.nvda == nil || !a.nvda.settings.SpeakCommandKeys {
		return
	}
	switch k.base {
	case "CapsLock", "NumLock", "ScrollLock":
		return
	}
	// A modifier on its own: Shift, Control, Alt, Windows, an NVDA key (an
	// Insert key that isn't one is a command key, "insert").
	if loneModifier(a.nvda, k) {
		return
	}
	character := !k.ctrl && !k.alt && !k.meta && !k.nvda && (utf8.RuneCountInString(k.base) == 1 || k.base == "Space")
	if !character {
		sayNVDA(a, keyDisplayName(localeOf(a), k))
	}
}

// typedEcho is how NVDA speaks typed character r (speakSpelling): its name
// ("a", "space", "comma"), a capital as set has it (see capItems), or
// "star" for every character in a password field, in loc; a capital's
// pitch is set's capPitchChange (see setCapPitch).
func typedEcho(loc *nvdalocale.Locale, set *preset.NVDASettings, r rune, protected bool) []string {
	return typedEchoIn(loc, loc, set, setCapPitch(set), r, protected)
}

// typedEchoIn is typedEcho with NVDA's wording ("cap") in msg, its own
// language, and the character's name in loc: speakSpelling without a
// locale spells in NVDA's default language (speechLocale), a capital's
// pitch changed by pitch (capPitch).
func typedEchoIn(msg, loc *nvdalocale.Locale, set *preset.NVDASettings, pitch int, r rune, protected bool) []string {
	if protected {
		r = '*'
	}
	return capItems(msg, set, pitch, r, charName(loc, set, []rune{r}, 0))
}

// speakEdit says what NVDA says after a key of kind moved the caret or
// changed the field from before to after.
func speakEdit(a *announcer, kind editKind, before, after fieldCaret) {
	text := []rune(after.Text)
	loc := localeOf(a)
	// A move reads the text with its format first, as it changed since NVDA
	// last read in the field (see fieldformat.go), with Chrome's spell
	// checker's markers over the text (spellcheck.go): the character or
	// word moved to says whether it is in a spelling error (extraDetail), a
	// line each run under them.
	spell := fieldSpellRuns(a, after)
	var format []string
	switch kind {
	case editMoveChar, editMoveWord:
		format = fieldMarkSpeech(a, spellingAt(spell, after.Start), true)
	}
	// marked reads the line the caret is on with its format and markers,
	// false when no marker is over it: then its format is format.
	marked := func() ([]string, bool) {
		lines := fieldLines(text, after.Wraps)
		l := lines[fieldLineAt(lines, min(max(after.Start, 0), len(text)))]
		if strings.TrimSpace(string(text[l.start:l.end])) == "" || !runsIn(spell, l.start, l.end) {
			format = fieldMarkSpeech(a, false, false)
			return nil, false
		}
		return fieldMarkedText(a, after, text, spell, l.start, l.end), true
	}
	switch kind {
	case editMoveChar, editDelete:
		floc := fieldLocale(a, after)
		sayNVDA(a, append(format, inFieldLang(after, append(spellAtCaretIn(a, floc, text, after.Start), delayedDescriptionIn(a, floc, text, after.Start)...)...)...)...)
	case editMoveWord, editDeleteWord:
		sayNVDA(a, append(format, inFieldLang(after, wordAtCaretIn(loc, fieldLocale(a, after), settingsOf(a), text, after.Start))...)...)
	case editMoveLine:
		items := lineIndentation(a, text, after.Wraps, after.Start)
		if line, ok := marked(); ok {
			sayNVDA(a, append(items, line...)...)
			return
		}
		items = append(items, format...)
		sayNVDA(a, append(items, inFieldLang(after, lineAtCaret(loc, text, after.Wraps, after.Start))...)...)
	case editMoveParagraph:
		// The paragraph (the text between line breaks, however it wraps),
		// with no indentation: NVDA reports that only by line
		// (getTextInfoSpeech's reportIndentation), and no spelling errors
		// (reportSpellingErrors2 off by paragraph).
		sayNVDA(a, append(fieldFormatSpeech(a), inFieldLang(after, lineAtCaret(loc, text, nil, after.Start))...)...)
	case editBackspace, editBackspaceWord:
		// The text before the caret that went, as NVDA reads it before
		// sending the key: the character (or its word) before the caret,
		// which is at a selection's active end (the IA2 caret). Over a
		// selection, its removal is spoken after (see autoselect.go).
		old := []rune(before.Text)
		caret := min(caretEnd(before), len(old))
		if caretEnd(after) == caret && after.Text == before.Text || caret == 0 {
			return // nothing moved
		}
		del := string(old[caret-1 : caret])
		if kind == editBackspaceWord {
			// NVDA expands the character before the caret to a word: in
			// Chrome, IA2's (chromeWordAt).
			s, e := chromeWordAt(old, caret-1)
			del = string(old[s:e])
		}
		if utf8.RuneCountInString(del) > 1 {
			sayNVDA(a, inFieldLang(before, del)...)
		} else {
			sayNVDA(a, inFieldLang(before, spellAtCaretIn(a, fieldLocale(a, before), []rune(del), 0)...)...)
		}
	case editNewLine:
		// editableText's caret_newLine: once the caret moved, the new line
		// from its start to the caret (announceEntireNewLine is off), blank
		// left unsaid: text the page put there (an editor's indentation or
		// list bullet), its indentation as reportLineIndentation says.
		if after.Start == before.Start && after.Text == before.Text {
			return
		}
		start := min(max(after.Start, 0), len(text))
		for start > 0 && text[start-1] != '\n' {
			start--
		}
		items := lineIndentation(a, text, after.Wraps, after.Start)
		if s := strings.TrimSpace(string(text[start:min(max(after.Start, 0), len(text))])); s != "" {
			items = append(items, inFieldLang(after, s)...)
		}
		sayNVDA(a, items...)
	}
}

// caretEnd is where field c's caret is: its selection's active end.
func caretEnd(c fieldCaret) int {
	if c.Backward {
		return c.Start
	}
	return c.End
}

// charAtCaret is the character at caret as NVDA reads it moving by
// character: its name, "blank" past the end or on a line break, in loc,
// under set.
func charAtCaret(loc *nvdalocale.Locale, set *preset.NVDASettings, text []rune, caret int) string {
	if caret < 0 || caret >= len(text) || text[caret] == '\n' {
		return nvdalocale.T(loc, "", "blank")
	}
	return charName(loc, set, text, caret)
}

// wordAtCaret is the word at caret as NVDA reads it in a focused field
// (getTextInfoSpeech by word), "blank" for none (in loc): Chromium's word
// there (chromeWordAt: a word start to the next, a punctuation run a word of
// its own, the spaces after a word with it), without the spaces it ends
// with; one character alone spelled, as spellName has it under set.
func wordAtCaret(loc *nvdalocale.Locale, set *preset.NVDASettings, text []rune, caret int) string {
	return wordAtCaretIn(loc, loc, set, text, caret)
}

// wordAtCaretIn is wordAtCaret with "blank" in msg, NVDA's own language,
// and a character spelled in loc, the text's language's (NVDA's default
// language's for text without one, see fieldLocale).
func wordAtCaretIn(msg, loc *nvdalocale.Locale, set *preset.NVDASettings, text []rune, caret int) string {
	if caret < 0 || caret >= len(text) || text[caret] == '\n' {
		return nvdalocale.T(msg, "", "blank")
	}
	s, e := chromeWordAt(text, caret)
	if at, ok := wordSpelledAt(text, s, e); ok {
		return charName(loc, set, text, at)
	}
	if w := strings.TrimSpace(string(text[s:e])); w != "" {
		return w
	}
	return nvdalocale.T(msg, "", "blank")
}

// lineAtCaret is the line the caret is on, as the text is laid out (wraps,
// see fieldLines), "blank" for an empty one (in loc).
func lineAtCaret(loc *nvdalocale.Locale, text []rune, wraps []int, caret int) string {
	line := fieldLineText(text, wraps, caret)
	if strings.TrimSpace(line) == "" {
		return nvdalocale.T(loc, "", "blank")
	}
	return line
}
