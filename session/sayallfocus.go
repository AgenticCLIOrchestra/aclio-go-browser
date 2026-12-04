package session

import (
	"fmt"
	"strings"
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

// fieldChunks are the starts and ends of the reading chunks of text from
// rune offset from on: the rest of the sentence there, then each sentence,
// none running on past a line break.
func fieldChunks(text []rune, from int) (starts, ends []int) {
	pos := min(max(from, 0), len(text))
	for pos < len(text) {
		lineStart, lineEnd := pos, pos
		for lineStart > 0 && text[lineStart-1] != '\n' {
			lineStart--
		}
		for lineEnd < len(text) && text[lineEnd] != '\n' {
			lineEnd++
		}
		end := lineEnd
		for _, b := range sentences(string(text[lineStart:lineEnd])) {
			if lineStart+b > pos {
				end = lineStart + b
				break
			}
		}
		if end == lineEnd && lineEnd < len(text) {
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
// text editor is read from the virtual buffer (see richSayAll).
func fieldSayAll(a *announcer) int {
	c := caretOf(a)
	if c.Rich {
		return richSayAll(a)
	}
	if !c.OK {
		return 0
	}
	text := []rune(c.Text)
	starts, ends := fieldChunks(text, c.End)
	for i := range starts {
		if chunk := strings.TrimSpace(string(text[starts[i]:ends[i]])); chunk != "" {
			sayNVDA(a, chunk)
		}
	}
	if len(starts) > 0 {
		last := starts[len(starts)-1]
		callOnFocus(a, fmt.Sprintf(`function () { if (typeof this.setSelectionRange === 'function') this.setSelectionRange(%d, %d); }`, last, last), nil) //nolint:errcheck // best effort: the caret only follows the reading
		a.cdp.Send("Runtime.releaseObjectGroup", map[string]any{"objectGroup": reportGroup})                                                              //nolint:errcheck // best-effort cleanup
	}
	return len(starts)
}
