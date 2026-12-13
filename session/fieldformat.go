package session

import (
	"strings"

	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// A focused text field's paragraph indentation while moving through it:
// with reportParagraphIndentation, NVDA's focused text (IA2TextTextInfo's
// FORMAT_OBJECT_ATTRIBS) has the field's first line indent (its CSS
// text-indent, an IA2 object attribute, so the same everywhere in it), and
// reading compares it with the format NVDA read last in the field (its
// format field cache, which focus moving to another empties): the first
// thing read after focusing it says "first line indent 0.50 inches", and
// nothing more while it stays. A rich text editor has its own (see
// richedit.go).
//
// The field's text has Chrome's own spell checker's markers too (an
// <input>'s or <textarea>'s, gathered onto the field by Chromium; see
// spellcheck.go), which the same cache compares: entering a misspelled word
// says "spelling error" (or plays the error sound, as reportSpellingErrors2
// has it), leaving one "out of spelling error" only by character or word
// (getFormatFieldSpeech's extraDetail).

// fieldFormatSpeech is what NVDA says for the focused field's paragraph
// indentation before the text it reads, moving the field's format cache on;
// nothing with reportParagraphIndentation off. The spelling marker NVDA
// read last is kept.
func fieldFormatSpeech(a *announcer) []string {
	return fieldMarkSpeech(a, a.nvda.fieldFormat.last.SpellingError, false)
}

// fieldMarkSpeech is what NVDA says for the focused field's format before
// text it reads: its paragraph indentation (with reportParagraphIndentation)
// and whether the text is under a spelling marker, as they changed since it
// last read in the field (extraDetail: moving by character or word), moving
// the field's format cache on.
func fieldMarkSpeech(a *announcer, spelling, extraDetail bool) []string {
	set := settingsOf(a)
	fc := &a.nvda.fieldFormat
	now := preset.TextFormat{SpellingError: spelling}
	if set != nil && set.ReportParagraphIndentation {
		var f *preset.TextFormat
		if err := callOnFocus(a, formatJS, &f); err == nil && f != nil {
			now.FirstLineIndentMM = f.FirstLineIndentMM
		} else {
			now.FirstLineIndentMM = fc.last.FirstLineIndentMM
		}
		a.cdp.Send("Runtime.releaseObjectGroup", map[string]any{"objectGroup": reportGroup}) //nolint:errcheck // best-effort cleanup
	}
	// The cache, before anything was read, is no format: nothing but the
	// indentation and the marker are compared, so nothing else is said.
	old := fc.last
	out := preset.NVDAFormatChange(localeOf(a), set, &old, now, extraDetail)
	fc.last, fc.seen = now, true
	return out
}

// fieldMarkedText is text[start:end] of the focused field (a line) as NVDA
// reads it, with runs, Chrome's spelling markers over the field's text: each
// run of text under the same markers a format field of
// its own, its format speech before it and its text (trimmed) an item of
// its own, in the field's language (c's).
func fieldMarkedText(a *announcer, c fieldCaret, text []rune, runs []markRun, start, end int) []string {
	var out []string
	lang := ""
	for i := start; i < end; {
		j := i
		for j < end && spellingAt(runs, j) == spellingAt(runs, i) {
			j++
		}
		out = append(out, fieldMarkSpeech(a, spellingAt(runs, i), false)...)
		if t := strings.TrimSpace(string(text[i:j])); t != "" {
			if c.Lang != "" && lang == "" {
				lang = c.Lang
				out = append(out, langItem(lang))
			}
			out = append(out, t)
		}
		i = j
	}
	if lang != "" {
		out = append(out, langItem(""))
	}
	return out
}

// runsIn reports whether one of runs is over text[start:end].
func runsIn(runs []markRun, start, end int) bool {
	for _, r := range runs {
		if r.start < end && r.end > start {
			return true
		}
	}
	return false
}
