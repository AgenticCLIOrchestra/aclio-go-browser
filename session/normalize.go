package session

import (
	"strings"

	"golang.org/x/text/unicode/norm"

	"github.com/agenticcliorchestra/aclio-go-browser/nvdalocale"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// Unicode normalization (NVDA's speech.unicodeNormalization, on by
// default): what NVDA speaks is normalised after symbol processing
// (speech.speak's processText), as textUtils.unicodeNormalize does: its
// supplementary table for decorative letters NFKC keeps, then NFKC. So
// "𝐁𝐨𝐥𝐝" (mathematical bold) is read "Bold", "ﬁ" "fi", "①" "1". Moving
// onto such a character, NVDA spells what it normalises to, then says
// "normalized" (reportNormalizedForCharacterNavigation, on by default).

// unicodeNormalize is textUtils.unicodeNormalize: negative circled and
// negative squared Latin capital letters as their letters (but the squared
// A, B, O and P, which are emoji), then NFKC.
func unicodeNormalize(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch {
		case r >= 0x1F150 && r <= 0x1F169:
			b.WriteRune('A' + (r - 0x1F150))
		case r >= 0x1F170 && r <= 0x1F189 && r != 0x1F170 && r != 0x1F171 && r != 0x1F17E && r != 0x1F17F:
			b.WriteRune('A' + (r - 0x1F170))
		default:
			b.WriteRune(r)
		}
	}
	return norm.NFKC.String(b.String())
}

// normalizedChar is character r spelled as NVDA spells it moving by
// character with unicodeNormalization on, when it normalises to something
// else: what it normalises to, each character by its name, then
// "normalized" with reportNormalizedForCharacterNavigation; ok is false
// when it doesn't change (or normalization is off), or when NVDA's symbols
// name it (getSpellingSpeech takes processSpeechSymbol's name first: "ℹ" is
// cldr.dic's "information", not "i").
func normalizedChar(loc *nvdalocale.Locale, set *preset.NVDASettings, r rune) ([]string, bool) {
	if set == nil || !set.UnicodeNormalization || spellName(loc, set, string(r)) != string(r) {
		return nil, false
	}
	n := unicodeNormalize(string(r))
	if n == string(r) {
		return nil, false
	}
	names := make([]string, 0, len(n))
	for _, c := range n {
		names = append(names, charName(loc, set, []rune{c}, 0))
	}
	out := []string{strings.Join(names, " ")}
	if set.ReportNormalizedForCharacterNavigation {
		_, after, _ := strings.Cut(nvdalocale.T(loc, "", "%s normalized"), "%s")
		if a := strings.TrimSpace(after); a != "" {
			out = append(out, a)
		}
	}
	return out, true
}
