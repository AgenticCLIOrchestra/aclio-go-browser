package session

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"unicode"

	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// Line indentation (NVDA's reportLineIndentation, off by default), moving
// by line in a text field in focus mode: a line indented otherwise than
// the last one NVDA read in the field (its indentationCache, kept with the
// field, "" when focus lands on it) says so before its text, as speech's
// getIndentationSpeech does: each run of one white space character by its
// symbol name, counted ("4 space", "tab"; "no indent" for none), and/or a
// tone a quarter tone above 220 Hz for each space (four for a tab),
// "(sound: indent tone 247 Hz)"; past 72 quarter tones it is spoken
// instead. With ignoreBlankLinesForRLI, blank lines are left out. In browse
// mode, the same for a line whose text keeps its white space (a <pre>),
// moving by line, compared with the last line read in the document (say
// all reads by reading chunk, with none).

// lineIndentation is what NVDA says for the indentation of the line at
// caret in text, as laid out (wraps, see fieldLines: a wrapped line's own
// leading white space, mostly none), before the line, as a's settings
// have it.
func lineIndentation(a *announcer, text []rune, wraps []int, caret int) []string {
	st := a.nvda
	mode := nvdaSettingsOf(st).ReportLineIndentation
	if mode == "" || mode == preset.NVDAIndentationOff {
		return nil
	}
	line := []rune(fieldLineText(text, wraps, caret))
	// The leading white space, but line and page breaks
	// (RE_INDENTATION_SPLIT's [^\S\r\n\f\v]).
	n := 0
	for n < len(line) && unicode.IsSpace(line[n]) && !strings.ContainsRune("\r\n\f\v", line[n]) {
		n++
	}
	indent := strings.ReplaceAll(string(line[:n]), " ", " ")
	return indentationSpeech(a, indent, strings.TrimSpace(string(line)) == "", &st.indent)
}

// indentationSpeech is what NVDA says for a line indented with indent (its
// leading white space, a non-breaking space as a space; blank: the line has
// nothing else), as a's settings have it, compared with the indentation
// NVDA read last there (*cache, moved on to indent).
func indentationSpeech(a *announcer, indent string, blank bool, cache *string) []string {
	st := a.nvda
	mode := nvdaSettingsOf(st).ReportLineIndentation
	if mode == "" || mode == preset.NVDAIndentationOff || blank && nvdaSettingsOf(st).IgnoreBlankLinesForRLI {
		return nil
	}
	if indent == *cache {
		return nil
	}
	*cache = indent
	speech := mode == preset.NVDAIndentationSpeech || mode == preset.NVDAIndentationBoth
	tones := mode == preset.NVDAIndentationTones || mode == preset.NVDAIndentationBoth
	var out []string
	if indent == "" {
		if tones {
			out = append(out, "(sound: indent tone 220 Hz)")
		}
		if speech {
			out = append(out, tr(a, "no indent"))
		}
		return out
	}
	var words []string
	quarters := 0
	runes := []rune(indent)
	for i := 0; i < len(runes); {
		j := i
		for j < len(runes) && runes[j] == runes[i] {
			j++
		}
		name, count := spellName(localeOf(a), string(runes[i])), j-i
		if count == 1 {
			words = append(words, name)
		} else {
			words = append(words, strconv.Itoa(count)+" "+name)
		}
		if runes[i] == '\t' {
			quarters += count * 4
		} else {
			quarters += count
		}
		i = j
	}
	if tones {
		if quarters <= 72 {
			out = append(out, fmt.Sprintf("(sound: indent tone %d Hz)", int(math.Round(220*math.Pow(2, float64(quarters)/24)))))
		} else {
			speech = true // too high to hear: spoken
		}
	}
	if speech {
		out = append(out, words...)
	}
	return out
}

// Paragraph indentation in a plain text field (NVDA's
// reportParagraphIndentation, off by default): its text's format has the
// field's first line indent (Chromium's text-indent attribute), which NVDA
// says as it changes from the one its format cache for the field has
// (getFormatFieldSpeech): "first line indent 0.50 inches" when the field
// has one and it hadn't, "no first line indent" when it no longer has. The
// cache is the focused field's, filled as focus reads its line (see
// preset.AnnounceNVDA) and moving its caret reads its text.

// focusFieldIndent starts the format cache of fe, focus having moved to
// it: what reading its line on focus put there (nothing when no line was
// read: its text selected, or none).
func focusFieldIndent(a *announcer, fe *preset.FocusedElement) {
	st := a.nvda
	if st == nil {
		return
	}
	st.fieldIndent = nil
	c := fe.Caret
	if c == nil || c.Rich || c.Selected != "" || strings.TrimSpace(c.Line) == "" || !nvdaSettingsOf(st).ReportParagraphIndentation {
		return
	}
	v := c.FirstLineIndentMM
	st.fieldIndent = &v
}

// fieldIndentSpeech is what NVDA says of plain field c's first line indent
// reading its text at the caret, before the text, after its format cache,
// which moves on to it.
func fieldIndentSpeech(a *announcer, c fieldCaret) []string {
	st := a.nvda
	if st == nil || c.Rich || !nvdaSettingsOf(st).ReportParagraphIndentation {
		return nil
	}
	old, v := st.fieldIndent, c.Indent
	st.fieldIndent = &v
	switch {
	case old == nil && v == 0, old != nil && *old == v:
		return nil
	case v == 0:
		return []string{tr(a, "no first line indent")}
	}
	return []string{tr(a, "first line indent") + " " + preset.NVDALength(localeOf(a), v)}
}
