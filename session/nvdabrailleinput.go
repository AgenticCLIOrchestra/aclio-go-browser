package session

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// NVDA's braille keyboard input (braille.input.handler,
// braille/input/inputHandler.py), for the display's braille keyboard
// (braille:dots1+2, nvdabraillekeys.go). Its input table is auto
// (braille.inputTable): for English en-ueb-g1.ctb, uncontracted English
// braille (UEB grade 1), so each cell is back-translated as it comes
// (louisHelper.backTranslate of the cells so far): the letters and
// punctuation of voBrailleCells (UEB grade 1's, the table VoiceOver's
// Braille Keyboard Input reads too), dot 6 the capital sign for the next
// letter, dots 3-4-5-6 the number sign making the letters a to j digits up
// to a space; a cell the table has nothing for is its braille pattern
// (braille-patterns.cti). The text a cell makes is typed at once: in a
// text field in focus mode as typed characters (sendChars), elsewhere as
// the key it is (emulateKey: in browse mode a quick navigation key). A cell
// that makes none (a sign) is spoken ("dot 6", with speakTypedCharacters)
// and shown in the field's line between ⣏ and ⣹ until the next cell.

// nvdaBrailleInput is BrailleInputHandler's state: the cells entered since
// the word started (bufferBraille), the text they made (bufferText), which
// cells made text (cellsWithText), where the untranslated cells start
// (untranslatedStart) and the cursor in them (untranslatedCursorPos);
// focus is the focus node they were entered in (handleGainFocus flushes
// the buffer).
type nvdaBrailleInput struct {
	cells         []int
	text          string
	withText      map[int]bool
	start, cursor int
	focus         int
}

// flush is flushBuffer.
func (in *nvdaBrailleInput) flush() {
	focus := in.focus
	*in = nvdaBrailleInput{focus: focus}
}

// nvdaBrailleBackTranslate is cells back-translated with en-ueb-g1.ctb (and
// braille-patterns.cti for a cell it has no character for).
func nvdaBrailleBackTranslate(cells []int) string {
	var b strings.Builder
	capital, number := false, false
	for _, d := range cells {
		if d == 0 {
			b.WriteByte(' ')
			capital, number = false, false
			continue
		}
		cell := voBrailleCell(voBrailleChord{dots: uint8(d)})
		switch cell {
		case voBrailleCapital:
			capital = true
			continue
		case voBrailleNumeric:
			number, capital = true, false
			continue
		}
		r, ok := voBrailleCells[cell]
		if !ok || d&0xc0 != 0 {
			b.WriteRune(rune(0x2800 + d))
			capital, number = false, false
			continue
		}
		if digit, ok := voBrailleDigits[r]; number && ok {
			b.WriteRune(digit)
			continue
		}
		if r != ',' && r != '.' {
			number = false
		}
		if capital {
			b.WriteString(strings.ToUpper(string(r)))
		} else {
			b.WriteRune(r)
		}
		capital = false
	}
	return b.String()
}

// nvdaBrailleUntranslated is the braille entered that made no text yet
// (untranslatedBraille), as Unicode braille, "" for none or after focus
// moved on.
func nvdaBrailleUntranslated(a *announcer) string {
	in := &a.nvda.braille.input
	if in.focus != focusNodeOf(a) || in.start >= len(in.cells) {
		return ""
	}
	var b strings.Builder
	for _, d := range in.cells[in.start:] {
		b.WriteRune(rune(0x2800 + d))
	}
	return b.String()
}

// nvdaBrailleTextObj is currentFocusIsTextObj: the focus has text NVDA
// navigates (an editable field), outside browse mode.
func nvdaBrailleTextObj(a *announcer) bool {
	return nvdaTyping(a) && a.last != nil && preset.NVDAEditable(a.last)
}

// translate is _translate: the cells up to the cursor back-translated, the
// text they make beyond what they made before returned (to send), and
// whether there was text or the word ended; textObj is
// currentFocusIsTextObj (off a text field more than one character at once
// can't be emulated).
func (in *nvdaBrailleInput) translate(endWord, textObj bool) (string, bool) {
	old := utf8.RuneCountInString(in.text)
	pos := in.start + in.cursor
	in.text = nvdaBrailleBackTranslate(in.cells[:pos])
	newText := ""
	if r := []rune(in.text); len(r) > old {
		newText = string(r[old:])
	}
	if newText != "" {
		in.start, in.cursor = pos, 0
		if !textObj && utf8.RuneCountInString(newText) > 1 {
			newText = ""
		}
	}
	if endWord || newText != "" && !textObj {
		in.cells = in.cells[pos:]
		in.text = ""
		in.withText = nil
		in.start, in.cursor = 0, 0
	}
	return newText, newText != "" || endWord
}

// nvdaBrailleInputKey runs a braille keyboard script (braille_dots with
// dots, braille_translate, braille_enter, braille_eraseLastCell), with a's
// lock held: what happened, and what to do once the lock is released (the
// text to type, the key to emulate).
func nvdaBrailleInputKey(b *Browser, a *announcer, script nvdaBrailleScript, dots int) (string, func() (*string, error)) {
	st := a.nvda
	in := &st.braille.input
	if in.focus != focusNodeOf(a) {
		in.flush() // handleGainFocus
		in.focus = focusNodeOf(a)
	}
	textObj := nvdaBrailleTextObj(a)
	send := func(text string) func() (*string, error) {
		if text == "" {
			return nil
		}
		return func() (*string, error) {
			if !nvdaTakesKeys(b) {
				return nil, typeInField(b, text)
			}
			return typeThroughNVDA(b, text)
		}
	}
	emulate := func(key string) func() (*string, error) {
		return func() (*string, error) { return nvdaBrailleEmulateKey(b, key) }
	}
	sent := func(text, rest string) string {
		if text == "" {
			return rest
		}
		how := "as typed characters (sendChars), echoed as typing is"
		if !textObj {
			how = "as the key it is (emulateKey), which NVDA's own commands get first"
		}
		return fmt.Sprintf("NVDA's braille input translated it to %q and typed it %s.%s", text, how, rest)
	}
	untranslated := func(cell int) string {
		if preset.NVDATypedCharactersOf(nvdaSettingsOf(st)) != preset.NVDAEchoOff {
			sayNVDA(a, tr(a, "dot")+" "+nvdaBrailleDotNumbers(cell)) // speakDots
		}
		nvdaBrailleCaret(a, nil) // updateDisplay
		return fmt.Sprintf("NVDA's braille input kept the cell (dots %s) untranslated: it makes no text by itself (a capital or number sign), so nothing was typed; it is shown in the field's line between ⣏ and ⣹.", nvdaBrailleDotNumbers(cell))
	}
	switch script {
	case nvdaBrailleDots:
		pos := in.start + in.cursor
		in.cells = append(in.cells[:pos], append([]int{dots}, in.cells[pos:]...)...)
		in.cursor++
		endWord := dots == 0
		text, ok := in.translate(endWord, textObj)
		if !ok {
			return untranslated(dots), nil
		}
		if !endWord && text != "" {
			if in.withText == nil {
				in.withText = map[int]bool{}
			}
			in.withText[pos] = true
		}
		return sent(text, ""), send(text)
	case nvdaBrailleTranslate:
		text, _ := in.translate(true, textObj)
		if text == "" {
			return "NVDA's braille input had nothing left to translate: nothing was typed.", nil
		}
		return sent(text, ""), send(text)
	case nvdaBrailleEnter:
		text, _ := in.translate(true, textObj)
		typeText, enter := send(text), emulate("Enter")
		return sent(text, " Then it pressed Enter (emulated)."), func() (*string, error) {
			if typeText != nil {
				if _, err := typeText(); err != nil {
					return nil, err
				}
			}
			return enter()
		}
	case nvdaBrailleEraseLastCell:
		index := in.start + in.cursor - 1
		if index < 0 {
			return "NVDA's braille input had no cell to erase, so it pressed Backspace (emulated).", emulate("Backspace")
		}
		cell := in.cells[index]
		in.cells = append(in.cells[:index], in.cells[index+1:]...)
		if in.withText[index] {
			if r := []rune(in.text); len(r) > 0 {
				in.text = string(r[:len(r)-1])
			}
			delete(in.withText, index)
			in.start--
			in.cursor = 0
			for prev := index - 1; prev >= 0; prev-- {
				if in.withText[prev] {
					break
				}
				in.start = prev
				in.cursor++
			}
			return "NVDA's braille input erased the character the last cell made, pressing Backspace (emulated).", emulate("Backspace")
		}
		if preset.NVDATypedCharactersOf(nvdaSettingsOf(st)) != preset.NVDAEchoOff {
			sayNVDA(a, tr(a, "dot")+" "+nvdaBrailleDotNumbers(cell)) // speakDots
		}
		in.cursor--
		nvdaBrailleCaret(a, nil)
		return fmt.Sprintf("NVDA's braille input erased the untranslated cell (dots %s); nothing was typed.", nvdaBrailleDotNumbers(cell)), nil
	}
	return "", nil
}

// nvdaBrailleEmulateKey presses key as NVDA's braille input emulates it
// (inputCore.manager.emulateGesture): NVDA's commands get it first, as any
// key; one NVDA doesn't keep reaches the page.
func nvdaBrailleEmulateKey(b *Browser, key string) (*string, error) {
	cutOffForKey(b, key)
	handled, res, err := nvdaKey(b, key)
	if handled || err != nil {
		return res, err
	}
	page := b.active
	if page == nil {
		return res, nil
	}
	return res, pressInField(b, key, func() error { return pressOnPage(page, key) })
}
