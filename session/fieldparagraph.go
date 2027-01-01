package session

import (
	"fmt"
	"strings"

	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// Moving by paragraph in a text field (Control+ArrowDown / ArrowUp:
// EditableText's caret_nextParagraph / caret_previousParagraph), by NVDA's
// paragraph style (NVDASettings.ParagraphStyle). With "application", the
// default, the key goes to the page, which moves the caret, and NVDA reads
// the paragraph there. With "singleLineBreak" or "multiLineBreak" NVDA
// moves the caret itself, the key never reaching the page
// (paragraphHelper's moveToSingleLineBreakParagraph /
// moveToMultiLineBreakParagraph): a paragraph ends with a line ending in a
// line break, or is a run of lines between blank lines. The paragraph is
// spoken as a message, its lines joined; with none to go to, "No next
// paragraph" / "No previous paragraph". In a rich text editor the same,
// over its text as NVDA reads it (moveRichParagraph): a line it wraps
// doesn't end a paragraph.

// fieldLine is a line of a field's text: its rune offsets, end before its
// line break, and whether one ends it.
type fieldLine struct {
	start, end int
	brk        bool
}

// fieldLines are text's lines as laid out: broken at its line breaks, and
// where it wraps (wraps: the rune offsets wrapped lines start at, see
// fieldCaret.Wraps), a wrapped line ending with no break.
func fieldLines(text []rune, wraps []int) []fieldLine {
	var out []fieldLine
	start, w := 0, 0
	for i, r := range text {
		for w < len(wraps) && wraps[w] <= start {
			w++
		}
		if w < len(wraps) && wraps[w] == i {
			out = append(out, fieldLine{start, i, false})
			start = i
		}
		if r == '\n' {
			out = append(out, fieldLine{start, i, true})
			start = i + 1
		}
	}
	return append(out, fieldLine{start, len(text), false})
}

// fieldLineAt is the index of the line of lines with rune offset off: at a
// wrap, the wrapped line's (the caret is drawn at its start).
func fieldLineAt(lines []fieldLine, off int) int {
	for i, l := range lines {
		if off < l.end || off == l.end && (l.brk || i == len(lines)-1) {
			return i
		}
	}
	return len(lines) - 1
}

// fieldLineText is the text of the line of text at rune offset off, as laid
// out (wraps), its line break left out.
func fieldLineText(text []rune, wraps []int, off int) string {
	lines := fieldLines(text, wraps)
	l := lines[fieldLineAt(lines, min(max(off, 0), len(text)))]
	return string(text[l.start:l.end])
}

// singleBreakMove is the line moving to the next (or previous) single line
// break paragraph from line from goes to, and whether it moved
// (_moveTextInfoToSingleLineBreakParagraph).
func singleBreakMove(lines []fieldLine, from int, forward bool) (int, bool) {
	cur := from
	moveBackTwice := lines[cur].brk
	for n := 0; n < paragraphSearchLines; n++ {
		if lines[cur].brk {
			if forward {
				if cur+1 < len(lines) {
					return cur + 1, true
				}
				return from, false
			}
			if !moveBackTwice {
				for m := n; m < paragraphSearchLines; m++ {
					if cur == 0 {
						return 0, true // pinned to the start
					}
					cur--
					if lines[cur].brk {
						return cur + 1, true
					}
				}
				return from, false
			}
			moveBackTwice = false
		}
		if forward && cur+1 < len(lines) {
			cur++
		} else if !forward && cur > 0 {
			cur--
		} else {
			return from, false
		}
	}
	return from, false
}

// multiBreakMove is the line moving to the next (or previous) multiple line
// break paragraph from line from goes to, and whether it moved
// (_moveTextInfoToMultiLineBreakParagraph).
func multiBreakMove(text []rune, lines []fieldLine, from int, forward bool) (int, bool) {
	blank := func(i int) bool { return strings.TrimSpace(string(text[lines[i].start:lines[i].end])) == "" }
	cur, moved, lookingForBlank := from, false, true
	for n := 0; n < paragraphSearchLines; n++ {
		if lookingForBlank && blank(cur) {
			lookingForBlank = false
		}
		if !lookingForBlank && !blank(cur) {
			moved = true
			break
		}
		if forward && cur+1 < len(lines) {
			cur++
		} else if !forward && cur > 0 {
			cur--
		} else {
			break
		}
	}
	if moved && !forward {
		// To the top of the paragraph found.
		for cur > 0 && !blank(cur-1) {
			cur--
		}
	}
	if !moved {
		return from, false
	}
	return cur, true
}

// paragraphSpeech is the paragraph from line l spoken as NVDA's helpers
// speak it: by single line breaks its lines' text up to the one ending in
// a break, joined by spaces ("blank" for none); by multiple, its lines up
// to a blank one.
func paragraphSpeech(a *announcer, text []rune, lines []fieldLine, l int, multi bool) string {
	var parts []string
	for i := l; i < len(lines) && i-l < paragraphSearchLines; i++ {
		line := strings.TrimSpace(string(text[lines[i].start:lines[i].end]))
		if multi {
			if line == "" {
				break
			}
			parts = append(parts, line)
			continue
		}
		if line != "" {
			parts = append(parts, line)
		}
		if lines[i].brk {
			break
		}
	}
	if multi {
		return strings.Join(parts, "\n")
	}
	if len(parts) == 0 {
		return tr(a, "blank")
	}
	return strings.Join(parts, " ")
}

// moveFieldParagraph moves the focused field's caret by paragraph in style
// (singleLineBreak or multiLineBreak) from where it is (c), forward or
// back, and reads the paragraph there; with skim, say all goes on from it
// instead.
func moveFieldParagraph(a *announcer, c fieldCaret, style preset.NVDAParagraphStyle, forward, skim bool) {
	text := []rune(c.Text)
	lines := fieldLines(text, c.Wraps)
	from := fieldLineAt(lines, c.End)
	multi := style == preset.NVDAParagraphMultiLineBreak
	var to int
	var moved bool
	if multi {
		to, moved = multiBreakMove(text, lines, from, forward)
	} else {
		to, moved = singleBreakMove(lines, from, forward)
	}
	if !moved {
		if forward {
			messageNVDA(a, tr(a, "No next paragraph"))
		} else {
			messageNVDA(a, tr(a, "No previous paragraph"))
		}
		return
	}
	u := utf16Offset(text, lines[to].start)
	callOnFocus(a, fmt.Sprintf(`function () { if (typeof this.setSelectionRange === 'function') this.setSelectionRange(%d, %d); }`, u, u), nil) //nolint:errcheck // best effort: the speech goes on from there
	a.cdp.Send("Runtime.releaseObjectGroup", map[string]any{"objectGroup": reportGroup})                                                        //nolint:errcheck // best-effort cleanup
	if skim {
		fieldSayAll(a, a.nvda.sayAllScript) // startedFromScript=None: the say all's own
		return
	}
	sayNVDA(a, paragraphSpeech(a, text, lines, to, multi))
}
