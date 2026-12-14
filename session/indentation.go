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

// leadingIndent is line's leading white space as lineIndentation takes
// it: line and page breaks left out, a non-breaking space as a space.
func leadingIndent(line []rune) string {
	n := 0
	for n < len(line) && unicode.IsSpace(line[n]) && !strings.ContainsRune("\r\n\f\v", line[n]) {
		n++
	}
	return strings.ReplaceAll(string(line[:n]), " ", " ")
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
		name, count := spellName(localeOf(a), settingsOf(a), string(runes[i])), j-i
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
