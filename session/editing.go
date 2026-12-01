package session

import (
	"strings"
	"unicode/utf8"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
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
//     word), Delete the character now at the caret (Control+Delete the
//     word);
//   - Shift with those keys, and Control+A, speak the selection change
//     ("… selected", "… unselected").
//
// VoiceOver is unaffected. The field's text and caret are read before and
// after the key, so what is spoken is what the browser did with it.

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
)

// editKindOf is what NVDA does with k in an editable field.
func editKindOf(k key) editKind {
	if k.nvda || k.alt || k.meta {
		return editNone
	}
	if k.isChar() || (k.base == "Space" && !k.ctrl) {
		return editChar
	}
	move := map[string]bool{"ArrowLeft": true, "ArrowRight": true, "ArrowUp": true, "ArrowDown": true,
		"Home": true, "End": true, "PageUp": true, "PageDown": true}
	switch {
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
	case k.base == "ArrowLeft" || k.base == "ArrowRight" || (!k.ctrl && (k.base == "Home" || k.base == "End")):
		return editMoveChar
	case move[k.base]:
		return editMoveLine
	}
	return editNone
}

// fieldCaret is an editable field's text (a password's as bullets, as
// Chrome exposes it) and its selection, in characters.
type fieldCaret struct {
	Text       string `json:"text"`
	Start, End int
	Protected  bool `json:"protected"`
	OK         bool `json:"ok"`
}

// fieldCaretJS reads the focused field's text and selection: an input's or
// textarea's value, or a contenteditable's text up to the selection.
const fieldCaretJS = `function () {
  const el = this;
  if (el instanceof HTMLInputElement || el instanceof HTMLTextAreaElement) {
    const protectedField = el.type === 'password';
    let start = el.value.length, end = start;
    try { if (typeof el.selectionStart === 'number') { start = el.selectionStart; end = el.selectionEnd; } } catch (e) {}
    const text = protectedField ? '•'.repeat(el.value.length) : el.value;
    return { ok: true, text, Start: start, End: end, protected: protectedField };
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
    return { ok: true, text, Start: Math.min(a, f), End: Math.max(a, f), protected: false };
  }
  return { ok: false };
}`

// nvdaEditing reports whether NVDA speaks for keys in a's focused field: in
// focus mode, on an editable field that isn't read-only.
func nvdaEditing(a *announcer) bool {
	if a == nil || a.nvda == nil || a.cdp == nil {
		return false
	}
	switch modeOf(a.nvda) {
	case action.NVDAModeFocus:
	case action.NVDAModeReview:
		if a.nvda.before != action.NVDAModeFocus {
			return false
		}
	default:
		return false
	}
	return preset.NVDAEditable(a.last)
}

// caretOf reads a's focused field.
func caretOf(a *announcer) fieldCaret {
	var c fieldCaret
	if err := callOnFocus(a, fieldCaretJS, &c); err != nil {
		return fieldCaret{}
	}
	a.cdp.Send("Runtime.releaseObjectGroup", map[string]any{"objectGroup": reportGroup}) //nolint:errcheck // best-effort cleanup
	return c
}

// pressInField presses key on the page as press does, with NVDA's speech for
// it when NVDA is in an editable field in focus mode.
func pressInField(b *Browser, key string, press func() error) error {
	a := b.announcer
	if a == nil {
		return press()
	}
	processAnnouncements(a)
	a.mu.Lock()
	kind := editNone
	if nvdaEditing(a) {
		kind = editKindOf(parseKey(key))
	}
	var before fieldCaret
	if kind != editNone {
		before = caretOf(a)
		if kind == editChar && before.OK {
			k := parseKey(key)
			r, _ := utf8.DecodeRuneInString(k.base)
			switch {
			case k.base == "Space":
				r = ' '
			case k.shift:
				r, _ = utf8.DecodeRuneInString(strings.ToUpper(k.base))
			}
			sayNVDA(a, typedEcho(r, before.Protected))
		}
	}
	a.mu.Unlock()
	if err := press(); err != nil {
		return err
	}
	if kind == editNone || kind == editChar || !before.OK {
		return nil
	}
	processAnnouncements(a)
	a.mu.Lock()
	defer a.mu.Unlock()
	after := caretOf(a)
	if after.OK {
		speakEdit(a, kind, before, after)
	}
	return nil
}

// typeInField types text on the page, character by character with NVDA's
// echo when NVDA is in an editable field in focus mode, otherwise at once.
func typeInField(b *Browser, text string) error {
	keyboard := b.active.Keyboard()
	a := b.announcer
	if a == nil {
		return keyboard.Type(text)
	}
	a.mu.Lock()
	editing := nvdaEditing(a)
	a.mu.Unlock()
	if !editing {
		return keyboard.Type(text)
	}
	for _, r := range text {
		a.mu.Lock()
		c := caretOf(a)
		if r != '\n' && r != '\t' {
			sayNVDA(a, typedEcho(r, c.Protected))
		}
		a.mu.Unlock()
		if err := keyboard.Type(string(r)); err != nil {
			return err
		}
		processAnnouncements(a)
	}
	return nil
}

// typedEcho is how NVDA speaks typed character r (speakSpelling): its name
// ("a", "space", "comma"), or "star" for every character in a password
// field.
func typedEcho(r rune, protected bool) string {
	if protected {
		r = '*'
	}
	return charName([]rune{r}, 0)
}

// speakEdit says what NVDA says after a key of kind moved the caret or
// changed the field from before to after.
func speakEdit(a *announcer, kind editKind, before, after fieldCaret) {
	text := []rune(after.Text)
	switch kind {
	case editMoveChar, editDelete:
		sayNVDA(a, charAtCaret(text, after.Start))
	case editMoveWord, editDeleteWord:
		sayNVDA(a, wordAtCaret(text, after.Start))
	case editMoveLine:
		sayNVDA(a, lineAtCaret(text, after.Start))
	case editBackspace, editBackspaceWord:
		// The text before the caret that went, as NVDA reads it before
		// sending the key: the character (or its word) before the caret.
		old := []rune(before.Text)
		if after.Start == before.Start && after.Text == before.Text || before.Start == 0 {
			return // nothing moved
		}
		del := string(old[before.Start-1 : before.Start])
		if kind == editBackspaceWord {
			s := wordStartAt(old, before.Start-1)
			e := before.Start - 1
			for e < len(old) && old[e] != ' ' && old[e] != '\n' {
				e++
			}
			for e < len(old) && old[e] == ' ' {
				e++
			}
			del = string(old[s:e])
		}
		if utf8.RuneCountInString(del) > 1 {
			sayNVDA(a, del)
		} else {
			sayNVDA(a, charAtCaret([]rune(del), 0))
		}
	case editSelect:
		speakSelectionChange(a, text, selection{before.Start, before.End}, selection{after.Start, after.End})
	}
}

// charAtCaret is the character at caret as NVDA reads it moving by
// character: its name, "blank" past the end or on a line break.
func charAtCaret(text []rune, caret int) string {
	if caret < 0 || caret >= len(text) || text[caret] == '\n' {
		return "blank"
	}
	return charName(text, caret)
}

// wordAtCaret is the word at caret, "blank" for none. Spaces after a word
// belong to it (Chromium's word boundaries), so on one the word before is
// read.
func wordAtCaret(text []rune, caret int) string {
	if caret >= len(text) || text[caret] == '\n' {
		return "blank"
	}
	i := caret
	for i > 0 && text[i] == ' ' {
		i--
	}
	if text[i] == ' ' || text[i] == '\n' {
		i = caret // leading spaces: no word before on the line
	}
	if w := strings.TrimSpace(wordAt(text, wordStartAt(text, i))); w != "" {
		return w
	}
	return "blank"
}

// lineAtCaret is the line the caret is on, "blank" for an empty one.
func lineAtCaret(text []rune, caret int) string {
	caret = min(max(caret, 0), len(text))
	start, end := caret, caret
	for start > 0 && text[start-1] != '\n' {
		start--
	}
	for end < len(text) && text[end] != '\n' {
		end++
	}
	line := string(text[start:end])
	if strings.TrimSpace(line) == "" {
		return "blank"
	}
	return line
}
