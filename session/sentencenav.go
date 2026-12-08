package session

import (
	"fmt"
	"strings"

	"github.com/agenticcliorchestra/aclio-go-browser/nvdalocale"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// Moving by sentence in a text field (Alt+Up and Down arrow: EditableText's
// caret_previousSentence and caret_nextSentence): NVDA sends the key, and
// when the caret didn't move (Chrome on Windows doesn't move it) moves it
// itself by its sentence unit (OffsetsTextInfo.move, IA2's sentence
// boundary: a sentence never runs on past its paragraph, a line of the
// field), then reads the sentence there. Forward goes to the next
// sentence's start, back to the start of the sentence before the caret;
// past either end of the text nothing moves, and the sentence at the caret
// is read again. The move is taken from the caret before the key, as on
// Windows (Playwright on macOS makes Option+Up arrow a move to the
// paragraph's start). A rich text editor moves the same, over its text as
// NVDA reads it, the sentence read with its fields (moveRichSentence).

// sentenceMove is where moving by sentence from rune offset off of text
// puts the caret, forward or back, and whether it moved.
func sentenceMove(text []rune, off int, forward bool) (int, bool) {
	starts, ends := fieldChunks(text, nil, 0, preset.NVDASayAllSentence)
	if forward {
		for i := range starts {
			if off >= starts[i] && off < ends[i] {
				if ends[i] >= len(text) {
					return off, false
				}
				return ends[i], true
			}
		}
		return off, false
	}
	if off <= 0 {
		return off, false
	}
	for i := range starts {
		if off-1 >= starts[i] && off-1 < ends[i] {
			return starts[i], true
		}
	}
	return off, false
}

// fieldSentenceAt is the sentence of a field's text at rune offset off as
// NVDA reads it (expanded to its sentence unit): "blank" for one with no
// text.
func fieldSentenceAt(loc *nvdalocale.Locale, text []rune, off int) string {
	off = min(off, len(text)-1)
	starts, ends := fieldChunks(text, nil, 0, preset.NVDASayAllSentence)
	for i := range starts {
		if off >= starts[i] && off < ends[i] {
			if s := strings.TrimSpace(string(text[starts[i]:ends[i]])); s != "" {
				return s
			}
			break
		}
	}
	return nvdalocale.T(loc, "", "blank")
}

// moveBySentence moves the focused field's caret by sentence from where it
// was before the key (before), forward or back, and reads the sentence
// there; with skim, say all goes on from it instead.
func moveBySentence(a *announcer, before fieldCaret, forward, skim bool) {
	if !before.OK || before.Rich {
		return
	}
	text := []rune(before.Text)
	to, _ := sentenceMove(text, before.End, forward)
	u := utf16Offset(text, to)
	callOnFocus(a, fmt.Sprintf(`function () { if (typeof this.setSelectionRange === 'function') this.setSelectionRange(%d, %d); }`, u, u), nil) //nolint:errcheck // best effort: the speech goes on from to
	a.cdp.Send("Runtime.releaseObjectGroup", map[string]any{"objectGroup": reportGroup})                                                        //nolint:errcheck // best-effort cleanup
	if skim {
		fieldSayAll(a, a.nvda.sayAllScript) // startedFromScript=None: the say all's own
		return
	}
	sayNVDA(a, append(fieldFormatSpeech(a), inFieldLang(before, fieldSentenceAt(localeOf(a), text, to))...)...)
}
