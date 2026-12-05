package session

import "github.com/agenticcliorchestra/aclio-go-browser/preset"

// A focused text field's paragraph indentation while moving through it:
// with reportParagraphIndentation, NVDA's focused text (IA2TextTextInfo's
// FORMAT_OBJECT_ATTRIBS) has the field's first line indent (its CSS
// text-indent, an IA2 object attribute, so the same everywhere in it), and
// reading compares it with the format NVDA read last in the field (its
// format field cache, which focus moving to another empties): the first
// thing read after focusing it says "first line indent 0.50 inches", and
// nothing more while it stays. A rich text editor has its own (see
// richedit.go).

// fieldFormatSpeech is what NVDA says for the focused field's paragraph
// indentation before the text it reads, moving the field's format cache on;
// nothing with reportParagraphIndentation off.
func fieldFormatSpeech(a *announcer) []string {
	set := settingsOf(a)
	if set == nil || !set.ReportParagraphIndentation {
		return nil
	}
	var f *preset.TextFormat
	if err := callOnFocus(a, formatJS, &f); err != nil || f == nil {
		return nil
	}
	a.cdp.Send("Runtime.releaseObjectGroup", map[string]any{"objectGroup": reportGroup}) //nolint:errcheck // best-effort cleanup
	fc := &a.nvda.fieldFormat
	now := preset.TextFormat{FirstLineIndentMM: f.FirstLineIndentMM}
	var old *preset.TextFormat
	if fc.seen {
		old = &fc.last
	}
	out := preset.NVDAFormatChange(localeOf(a), set, old, now, false)
	fc.last, fc.seen = now, true
	return out
}
