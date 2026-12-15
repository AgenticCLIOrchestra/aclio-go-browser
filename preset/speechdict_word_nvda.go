package preset

import (
	"fmt"
	"strings"
	"sync"
	"unicode"
)

// pyWordChars are the word characters (\w) of one of the regular expression
// engines NVDA compiles its speech dictionary entries with, as the Unicode
// categories and properties regexp2's \p{} takes (Go's unicode tables), and
// characters besides.
type pyWordChars struct {
	tables []string // unicode.Categories or unicode.Properties names
	extra  string   // more characters, as a character class has them
	is     func(rune) bool
	// notWord is the characters that aren't word characters, as a character
	// class's ranges (computed once, the first time a class has \W).
	notWord func() string
}

func newPyWordChars(extra []rune, tables ...string) *pyWordChars {
	var ts []*unicode.RangeTable
	for _, n := range tables {
		t, ok := unicode.Categories[n]
		if !ok {
			t = unicode.Properties[n]
		}
		ts = append(ts, t)
	}
	w := &pyWordChars{tables: tables, extra: string(extra)}
	w.is = func(r rune) bool { return unicode.In(r, ts...) || strings.ContainsRune(w.extra, r) }
	w.notWord = sync.OnceValue(func() string {
		var b strings.Builder
		for lo := rune(0); lo <= unicode.MaxRune; lo++ {
			if w.is(lo) {
				continue
			}
			hi := lo
			for hi < unicode.MaxRune && !w.is(hi+1) {
				hi++
			}
			fmt.Fprintf(&b, `\x{%X}`, lo)
			if hi > lo {
				fmt.Fprintf(&b, `-\x{%X}`, hi)
			}
			lo = hi
		}
		return b.String()
	})
	return w
}

// class is w as the body of a character class.
func (w *pyWordChars) class() string {
	var b strings.Builder
	for _, t := range w.tables {
		b.WriteString(`\p{` + t + `}`)
	}
	b.WriteString(w.extra)
	return b.String()
}

var (
	// pyReWordChars are Python's re's word characters in a str pattern
	// (sre's UNICODE category word: str.isalnum() or "_"): letters and the
	// characters with a numeric value (Nd, Nl, No: "²" and "Ⅻ" too), no
	// marks.
	pyReWordChars = newPyWordChars([]rune{'_'}, "L", "Nd", "Nl", "No")
	// pyRegexV1WordChars are the regex module's word characters in its
	// VERSION1 mode (Unicode's \w, UTS #18): Alphabetic (letters, Nl,
	// Other_Alphabetic, Other_Lowercase, Other_Uppercase), every mark (Mn,
	// Mc, Me), Nd, Pc and Join_Control (U+200C, U+200D).
	pyRegexV1WordChars = newPyWordChars(nil, "L", "Nl", "Other_Alphabetic", "Other_Lowercase", "Other_Uppercase",
		"M", "Nd", "Pc", "Join_Control")
)

// speechDictWordChars are the word characters of the engine NVDA compiles an
// entry of type t with (speechDictHandler.types._selectRegexEngine): the
// regex module (VERSION1) for the word types, and for a regular expression
// with featureFlag.speechDictsUseModernRegex Enabled (modern); Python's re
// for the others.
func speechDictWordChars(t NVDASpeechDictEntryType, modern bool) *pyWordChars {
	switch t {
	case NVDADictWord, NVDADictPartOfWord, NVDADictStartOfWord, NVDADictEndOfWord:
		return pyRegexV1WordChars
	case NVDADictRegexp:
		if modern {
			return pyRegexV1WordChars
		}
	}
	return pyReWordChars
}

// pyWordPattern is p, a regular expression in Python's syntax, with its
// \w, \W, \b and \B rewritten for regexp2 to w's word characters (regexp2's
// own being .NET's: L, Mn, Nd and Pc, \b also counting U+200C and U+200D):
// outside a character class \w a class of them, \W its complement, \b and
// \B lookarounds on either side; inside one \w their categories, \W the
// ranges of the other characters (\b there is a backspace, in Python as in
// regexp2, and stays).
func pyWordPattern(p string, w *pyWordChars) string {
	if !strings.Contains(p, `\`) {
		return p
	}
	body := w.class()
	word, notWord := "["+body+"]", "[^"+body+"]"
	boundary := `(?:(?<=` + word + `)(?!` + word + `)|(?<!` + word + `)(?=` + word + `))`
	notBoundary := `(?:(?<=` + word + `)(?=` + word + `)|(?<!` + word + `)(?!` + word + `))`
	var b strings.Builder
	inClass := false
	for i := 0; i < len(p); i++ {
		c := p[i]
		if c == '\\' && i+1 < len(p) {
			i++
			switch n := p[i]; {
			case n == 'w' && inClass:
				b.WriteString(body)
			case n == 'w':
				b.WriteString(word)
			case n == 'W' && inClass:
				b.WriteString(w.notWord())
			case n == 'W':
				b.WriteString(notWord)
			case n == 'b' && !inClass:
				b.WriteString(boundary)
			case n == 'B' && !inClass:
				b.WriteString(notBoundary)
			default:
				b.WriteByte(c)
				b.WriteByte(n)
			}
			continue
		}
		b.WriteByte(c)
		switch {
		case inClass:
			inClass = c != ']'
		case c == '[':
			inClass = true
			// A "]" first (after "^") is literal.
			if i+1 < len(p) && p[i+1] == '^' {
				i++
				b.WriteByte('^')
			}
			if i+1 < len(p) && p[i+1] == ']' {
				i++
				b.WriteByte(']')
			}
		}
	}
	return b.String()
}
