package session

import (
	"fmt"
	"slices"
	"strings"

	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// Say all in focus mode (NVDA+Down arrow): NVDA's say all at the caret
// (sayAll's _CaretTextReader) reads api.getCaretObject, which with pass
// through on is the focus itself, not the document. A text field is read
// from its caret to its end by reading chunk: a sentence
// (sayAllReadingUnit's default, IA2's sentence boundary), never running on
// past its paragraph (a line of the field), the first from the caret on.
// A blank chunk says nothing (getTextInfoSpeech suppresses "blank" for say
// all), and there is no indentation (that is by line). The caret moves to
// each chunk as it is read, so it ends at the last one's start. A focus with
// no caret (a button) makes no reader: nothing is said.

// fieldSayAllMark is where a say all in the focused field started: where its
// speech starts in the feed (a.said) and the rich text editor's speech
// state then. The field's selection then is kept in the page (saveCaretJS).
// A key cutting say all off in the same batch, before any of it was heard,
// puts both back, as NVDA moves the caret only as each chunk's speech
// starts.
type fieldSayAllMark struct {
	said int
	edit richEdit
}

// saveCaretJS keeps the focused field's selection (this's) in the page, as
// a function that puts it back, for restoreCaretJS.
const saveCaretJS = `function () {
  const el = this;
  if (typeof el.setSelectionRange === 'function' && typeof el.selectionStart === 'number') {
    const s = el.selectionStart, e = el.selectionEnd, d = el.selectionDirection;
    globalThis.__aclioSayAllCaret = () => el.setSelectionRange(s, e, d);
    return;
  }
  const sel = el.ownerDocument.defaultView.getSelection();
  const an = sel.anchorNode, ao = sel.anchorOffset, fn = sel.focusNode, fo = sel.focusOffset;
  globalThis.__aclioSayAllCaret = () => { if (an && fn) sel.setBaseAndExtent(an, ao, fn, fo); };
}`

// restoreCaretJS puts back the selection saveCaretJS kept.
const restoreCaretJS = `function () {
  const f = globalThis.__aclioSayAllCaret;
  delete globalThis.__aclioSayAllCaret;
  if (f) f();
}`

// markFieldSayAll records where a say all in the focused field starts.
func markFieldSayAll(a *announcer) {
	callOnFocus(a, saveCaretJS, nil) //nolint:errcheck // best effort: without it a cut-off say all leaves the caret moved
	e := a.nvda.edit
	e.stack = slices.Clone(e.stack)
	a.nvda.fieldSayAllMark = &fieldSayAllMark{said: len(a.said), edit: e}
	a.nvda.sayAllChunks = nil
}

// restoreFieldSayAll puts the caret and the editor's speech state back where
// say all in the field started, it having been cut off before it was heard.
func restoreFieldSayAll(a *announcer, m *fieldSayAllMark) {
	a.nvda.edit = m.edit
	callOnFocus(a, restoreCaretJS, nil)                                                  //nolint:errcheck // best effort
	a.cdp.Send("Runtime.releaseObjectGroup", map[string]any{"objectGroup": reportGroup}) //nolint:errcheck // best-effort cleanup
}

// sayAllUnits names the reading chunks say all reads by with set, in the
// plural ("sentences"), for its result.
func sayAllUnits(set preset.NVDASettings) string {
	switch set.SayAllReadingUnit {
	case preset.NVDASayAllParagraph:
		return "paragraphs"
	case preset.NVDASayAllLine:
		return "lines"
	}
	return "sentences"
}

// fieldChunks are the starts and ends of the reading chunks of text from
// rune offset from on, by unit: the rest of the sentence there, then each
// sentence, none running on past a line break; by paragraph, the rest of
// the text up to a line break, then each such paragraph; by line, the same
// cut where the text wraps too (wraps, see fieldLines).
func fieldChunks(text []rune, wraps []int, from int, unit preset.NVDASayAllUnit) (starts, ends []int) {
	pos := min(max(from, 0), len(text))
	for pos < len(text) {
		lineStart, lineEnd := pos, pos
		for lineStart > 0 && text[lineStart-1] != '\n' {
			lineStart--
		}
		for lineEnd < len(text) && text[lineEnd] != '\n' {
			lineEnd++
		}
		if unit == preset.NVDASayAllLine {
			for _, w := range wraps {
				if w > pos && w < lineEnd {
					lineEnd = w
					break
				}
			}
		}
		end := lineEnd
		byLine := unit == preset.NVDASayAllParagraph || unit == preset.NVDASayAllLine
		for _, b := range sentences(string(text[lineStart:lineEnd])) {
			if !byLine && lineStart+b > pos {
				end = lineStart + b
				break
			}
		}
		if end == lineEnd && lineEnd < len(text) && text[lineEnd] == '\n' {
			end++ // the line break ends the line's last chunk
		}
		if end == pos {
			end++ // an empty line: its line break alone
		}
		starts, ends = append(starts, pos), append(ends, end)
		pos = end
	}
	return starts, ends
}

// fieldSayAll reads the focused field from its caret to its end as NVDA's
// say all does there, leaving its caret at the last chunk read, and
// returns how many chunks it read (0 with no caret to read from); a rich
// text editor is read from the virtual buffer (see richSayAll). fromScript
// is NVDA's startedFromScript (NVDA+Down arrow's; a skim reading resume
// keeps the say all's). When the speech mode drops say all's speech
// (sayAllDropped), the caret stays where it is and nothing is read: it
// returns 0, a.nvda's sayAllWaiting set (see stallSayAll).
func fieldSayAll(a *announcer, fromScript bool) int {
	st := a.nvda
	markFieldSayAll(a)
	st.sayAllScript, st.sayAllWaiting = fromScript, sayAllNotWaiting
	if fromScript {
		// Spoken in on-demand mode too (speech.speak).
		was := st.onDemand
		st.onDemand = true
		defer func() { st.onDemand = was }()
	}
	defer sayAllProfile(st)() // its profile while it reads (see profiles.go)
	c := caretOf(a)
	if c.Rich {
		return richSayAll(a)
	}
	if !c.OK {
		return 0
	}
	if sayAllDropped(st, fromScript) {
		stallSayAll(a, sayAllFieldWaiting)
		return 0
	}
	text := []rune(c.Text)
	starts, ends := fieldChunks(text, c.Wraps, c.End, nvdaSettingsOf(a.nvda).SayAllReadingUnit)
	for i := range starts {
		if chunk := strings.TrimSpace(string(text[starts[i]:ends[i]])); chunk != "" {
			a.nvda.sayAllChunks = append(a.nvda.sayAllChunks, len(a.said))
			sayNVDA(a, inFieldLang(c, chunk)...)
		}
	}
	if len(starts) > 0 {
		last := utf16Offset(text, starts[len(starts)-1])
		callOnFocus(a, fmt.Sprintf(`function () { if (typeof this.setSelectionRange === 'function') this.setSelectionRange(%d, %d); }`, last, last), nil) //nolint:errcheck // best effort: the caret only follows the reading
		a.cdp.Send("Runtime.releaseObjectGroup", map[string]any{"objectGroup": reportGroup})                                                              //nolint:errcheck // best-effort cleanup
	}
	return len(starts)
}
