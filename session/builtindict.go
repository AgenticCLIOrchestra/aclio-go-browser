package session

import (
	"strings"
	"unicode"
)

// builtinDict is text through NVDA's builtin speech dictionary
// (source/builtin.dic), which is mandatory, so always on whatever the
// user's dictionaries (speechDictHandler definitions: mandatory=True), and
// applied by speech.processText before the symbols. Its three entries are
// case-sensitive regular expressions, each replacing its (empty) match with
// a space, in order:
//
//  1. (?=[A-Z])(?<=[a-z]): "camelCase" is "camel Case", "iPhone" "i Phone"
//  2. (?=[A-Z][a-z])(?<=[A-Z]): "HTMLParser" is "HTML Parser"
//  3. (?=\d)(?<=[^\W\d]): "item2" is "item 2", "f2" "f 2"
//
// They are compiled with Python's re, str patterns: [A-Z] and [a-z] are
// ASCII; \d is a Unicode decimal digit (Nd); \w is a letter or number
// (isalnum) or "_", so [^\W\d] is a letter, a number that isn't Nd or "_"
// ("foo_1" is "foo_ 1"). A space is in none of the classes, and no rule
// inserts inside another's match, so one pass over the boundaries of text
// is the three applied in order. Done here with Go's own classes rather
// than regexp2, whose .NET \w also takes marks and connector punctuation.
func builtinDict(text string) string {
	rs := []rune(text)
	var out strings.Builder
	for i, r := range rs {
		if i > 0 {
			p := rs[i-1]
			if asciiLower(p) && asciiUpper(r) ||
				asciiUpper(p) && asciiUpper(r) && i+1 < len(rs) && asciiLower(rs[i+1]) ||
				wordNotDigit(p) && unicode.Is(unicode.Nd, r) {
				out.WriteByte(' ')
			}
		}
		out.WriteRune(r)
	}
	return out.String()
}

func asciiLower(r rune) bool { return r >= 'a' && r <= 'z' }

func asciiUpper(r rune) bool { return r >= 'A' && r <= 'Z' }

// wordNotDigit is Python's [^\W\d] in a str pattern.
func wordNotDigit(r rune) bool {
	return r == '_' || unicode.IsLetter(r) || unicode.IsNumber(r) && !unicode.Is(unicode.Nd, r)
}
