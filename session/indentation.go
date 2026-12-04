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
// instead. With ignoreBlankLinesForRLI, blank lines are left out. Browse
// mode's lines are read with their white space collapsed, so it isn't
// reported there.

// lineIndentation is what NVDA says for the indentation of the line at
// caret in text, before the line, as a's settings have it.
func lineIndentation(a *announcer, text []rune, caret int) []string {
	st := a.nvda
	mode := nvdaSettingsOf(st).ReportLineIndentation
	if mode == "" || mode == preset.NVDAIndentationOff {
		return nil
	}
	caret = min(max(caret, 0), len(text))
	start, end := caret, caret
	for start > 0 && text[start-1] != '\n' {
		start--
	}
	for end < len(text) && text[end] != '\n' {
		end++
	}
	line := text[start:end]
	if nvdaSettingsOf(st).IgnoreBlankLinesForRLI && strings.TrimSpace(string(line)) == "" {
		return nil
	}
	// The leading white space, but line and page breaks
	// (RE_INDENTATION_SPLIT's [^\S\r\n\f\v]).
	n := 0
	for n < len(line) && unicode.IsSpace(line[n]) && !strings.ContainsRune("\r\n\f\v", line[n]) {
		n++
	}
	indent := strings.ReplaceAll(string(line[:n]), " ", " ")
	if indent == st.indent {
		return nil
	}
	st.indent = indent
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
