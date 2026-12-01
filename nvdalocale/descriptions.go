package nvdalocale

import (
	"bufio"
	"bytes"
	"strings"
)

// parseDescriptions reads a characterDescriptions.dic as NVDA's
// CharacterDescriptions does: a character, then its descriptions, tab
// separated; blank lines and comments skipped.
func parseDescriptions(b []byte) map[string][]string {
	out := map[string][]string{}
	sc := bufio.NewScanner(bytes.NewReader(bytes.TrimPrefix(b, []byte("\xef\xbb\xbf"))))
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	for sc.Scan() {
		line := strings.TrimRight(sc.Text(), "\r\n")
		if strings.TrimSpace(line) == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Split(line, "\t")
		if len(fields) > 1 {
			out[fields[0]] = fields[1:]
		}
	}
	return out
}

// Describe is NVDA's description of character ch in l
// (characterProcessing.getCharacterDescription): the first of l's files to
// describe it (English last), nil when none does or l is nil (NVDA's own
// English, which the caller has).
func Describe(l *Locale, ch string) []string {
	if l == nil {
		return nil
	}
	for _, d := range l.descriptions {
		if v, ok := d[ch]; ok && len(v) > 0 {
			return v
		}
	}
	return nil
}
