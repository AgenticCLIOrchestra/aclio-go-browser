package preset

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"sync"
	"unicode"

	"github.com/dlclark/regexp2"
)

// NVDA's user speech dictionaries (speechDictHandler): the temporary
// dictionary, the voice's and the default one, which NVDA runs every
// utterance through in that order, before the builtin one
// (speechDictHandler.processText over definitions._speechDictDefinitions,
// as speech.processText calls it on each string speak() is given, spelled
// characters included). The temporary one is mandatory, so always applied;
// the voice's and the default one only while speech.speechDictionaries
// lists them (NVDASettings.UseVoiceDictionary, UseDefaultDictionary). Their
// entries are NVDA's .dic files (the temporary one in memory), not
// nvda.ini, so NVDA+Control+C and NVDA+Control+R save and revert whether a
// dictionary is used, not its entries.

// NVDASpeechDictEntryType is how an NVDA speech dictionary entry's pattern
// matches (speechDictHandler.types.EntryType), by NVDA's number, as its .dic
// files store it.
type NVDASpeechDictEntryType int

// EntryType's values. The entry dialog lists them as Anywhere, Whole word,
// Part of word, Start of word, End of word, Regular expression, Unix
// shell-style wildcards.
const (
	NVDADictAnywhere    NVDASpeechDictEntryType = 0 // the pattern anywhere, as it is
	NVDADictRegexp      NVDASpeechDictEntryType = 1 // a regular expression; the replacement takes group references
	NVDADictWord        NVDASpeechDictEntryType = 2 // a whole word: \bpattern\b
	NVDADictPartOfWord  NVDASpeechDictEntryType = 3 // after or before a word character
	NVDADictStartOfWord NVDASpeechDictEntryType = 4 // at a word's start, a word character after it
	NVDADictEndOfWord   NVDASpeechDictEntryType = 5 // at a word's end, a word character before it
	NVDADictUnix        NVDASpeechDictEntryType = 6 // Unix shell-style wildcards (fnmatch)
)

// NVDASpeechDictEntry is an entry of one of NVDA's speech dictionaries
// (SpeechDictEntry): what its entry dialog has. CaseSensitive's zero value,
// off, is the dialog's (its check box starts unchecked).
type NVDASpeechDictEntry struct {
	Pattern     string
	Replacement string
	Comment     string // shown in the dictionary dialog only
	// CaseSensitive: the pattern matches in its case alone; off, it is
	// matched ignoring case (IGNORECASE).
	CaseSensitive bool
	Type          NVDASpeechDictEntryType
}

// NVDAOneCoreVoices are OneCore's English (United States) voices, by their
// display names, the synth settings ring's Voice setting's values, David
// first, the default. A voice's dictionary is named after it
// (NVDASettings.VoiceDictionaries).
var NVDAOneCoreVoices = []string{
	"Microsoft David - English (United States)",
	"Microsoft Mark - English (United States)",
	"Microsoft Zira - English (United States)",
}

// NVDAProcessSpeechDicts is text through s's user speech dictionaries, as
// speechDictHandler.processText runs it before the builtin one: the
// temporary dictionary, then voice's (one of NVDAOneCoreVoices; its
// VoiceDictionaries entries) with UseVoiceDictionary, then the default one
// with UseDefaultDictionary. Each dictionary's entries are applied in order,
// each to the text the one before left; an entry that fails is left out, as
// SpeechDict.sub drops it. A regular expression entry runs in the engine
// s's SpeechDictsUseModernRegex picks (NVDASpeechDictsUseModernRegex).
func NVDAProcessSpeechDicts(s NVDASettings, voice, text string) string {
	modern := NVDASpeechDictsUseModernRegex(s)
	text = nvdaSpeechDictSub(s.TemporaryDictionary, modern, text)
	if s.UseVoiceDictionary {
		text = nvdaSpeechDictSub(s.VoiceDictionaries[voice], modern, text)
	}
	if s.UseDefaultDictionary {
		text = nvdaSpeechDictSub(s.DefaultDictionary, modern, text)
	}
	return text
}

// nvdaSpeechDictSub is text through entries, in order, modern being
// featureFlag.speechDictsUseModernRegex.
func nvdaSpeechDictSub(entries []NVDASpeechDictEntry, modern bool, text string) string {
	for _, e := range entries {
		c, err := compiledSpeechDictEntry(e, modern)
		if err != nil {
			continue
		}
		if t, err := c.sub(text); err == nil {
			text = t
		}
	}
	return text
}

// compiledDictEntry is an entry compiled: its pattern, and how Python numbers
// its groups (see pyGroups) and its replacement's template (see
// parsePyTemplate).
type compiledDictEntry struct {
	re       *regexp2.Regexp
	groups   []pyGroup
	template []pyTemplatePart
}

// speechDictCache are the entries compiled so far, by entry and
// featureFlag.speechDictsUseModernRegex, which changes how a regular
// expression entry compiles.
var speechDictCache sync.Map // speechDictCacheKey -> compiledDictResult

type speechDictCacheKey struct {
	e      NVDASpeechDictEntry
	modern bool
}

type compiledDictResult struct {
	c   *compiledDictEntry
	err error
}

func compiledSpeechDictEntry(e NVDASpeechDictEntry, modern bool) (*compiledDictEntry, error) {
	k := speechDictCacheKey{e, modern}
	if r, ok := speechDictCache.Load(k); ok {
		r := r.(compiledDictResult)
		return r.c, r.err
	}
	c, err := compileSpeechDictEntry(e, modern)
	speechDictCache.Store(k, compiledDictResult{c, err})
	return c, err
}

// NVDASpeechDictPattern is the regular expression SpeechDictEntry compiles
// e's pattern to (__post_init__), in Python's syntax:
//   - Whole word: \bpattern\b
//   - Part of word: (?<=\w)pattern|pattern(?=\w)
//   - Start of word: \bpattern(?=\w)
//   - End of word: (?<=\w)pattern\b
//   - Unix shell-style wildcards: fnmatch.translate's, its end anchor
//     removed (so it matches anywhere, as re.sub searches)
//   - Regular expression: the pattern itself
//   - Anywhere: the pattern escaped
//
// pattern being escaped (re.escape, regex.escape) in all but the last two.
func NVDASpeechDictPattern(e NVDASpeechDictEntry) string {
	esc := regexp2.Escape(e.Pattern)
	switch e.Type {
	case NVDADictRegexp:
		return e.Pattern
	case NVDADictWord:
		return `\b` + esc + `\b`
	case NVDADictPartOfWord:
		return `(?<=\w)` + esc + `|` + esc + `(?=\w)`
	case NVDADictStartOfWord:
		return `\b` + esc + `(?=\w)`
	case NVDADictEndOfWord:
		return `(?<=\w)` + esc + `\b`
	case NVDADictUnix:
		t := fnmatchTranslate(e.Pattern)
		for _, suffix := range []string{`\Z`, `\z`} {
			if strings.HasSuffix(t, suffix) {
				t = strings.TrimSuffix(t, suffix)
				break
			}
		}
		return t
	}
	return esc
}

// compileSpeechDictEntry compiles e as SpeechDictEntry does: its pattern
// (NVDASpeechDictPattern) with IGNORECASE unless CaseSensitive, and, for a
// regular expression, its replacement as re.sub's template. NVDA picks the
// engine by type (_selectRegexEngine): the regex module in its VERSION1
// mode for the word types, and for a regular expression with
// featureFlag.speechDictsUseModernRegex Enabled (modern); Python's re for
// the others (a regular expression with the flag Default or Disabled, Unix
// shell-style wildcards). Both are run here as regexp2 (.NET's syntax,
// reading Python's named groups), with \w, \W, \b and \B rewritten to the
// engine's word characters (speechDictWordChars, pyWordPattern), as
// regexp2's own (.NET's: L, Mn, Nd, Pc) are neither engine's. Any other
// type's replacement is literal, NVDA escaping its backslashes.
func compileSpeechDictEntry(e NVDASpeechDictEntry, modern bool) (*compiledDictEntry, error) {
	if e.Type < NVDADictAnywhere || e.Type > NVDADictUnix {
		return nil, fmt.Errorf("unknown type %d", e.Type)
	}
	opts := regexp2.None
	if !e.CaseSensitive {
		opts = regexp2.IgnoreCase
	}
	pattern := NVDASpeechDictPattern(e)
	var groups []pyGroup
	if e.Type == NVDADictRegexp {
		groups = pyGroups(pattern)
		var err error
		if pattern, err = pyBackrefs(pattern, groups); err != nil {
			return nil, err
		}
	}
	pattern = pyWordPattern(pattern, speechDictWordChars(e.Type, modern))
	re, err := regexp2.Compile(pythonNamedGroups(pattern), opts)
	if err != nil {
		return nil, err
	}
	c := &compiledDictEntry{re: re}
	if e.Type != NVDADictRegexp {
		c.template = []pyTemplatePart{{literal: e.Replacement, group: -1}}
		return c, nil
	}
	c.groups = groups
	if c.template, err = parsePyTemplate(e.Replacement, c.groups); err != nil {
		return nil, replacementError{err}
	}
	return c, nil
}

// replacementError is an error in an entry's replacement (its template),
// not its pattern: what the entry dialog's sub("test") finds.
type replacementError struct{ error }

func (e replacementError) Unwrap() error { return e.error }

// NVDASpeechDictEntryField is the entry dialog's field an error is in.
type NVDASpeechDictEntryField int

const (
	NVDADictEntryOK          NVDASpeechDictEntryField = iota // nothing is wrong
	NVDADictEntryPattern                                     // the Pattern field
	NVDADictEntryReplacement                                 // the Replacement field
)

// NVDASpeechDictEntryError is what DictionaryEntryDialog.onOk finds wrong
// with e, in its order, and the field at fault: no pattern ("A pattern is
// required.", err nil), a pattern that doesn't compile (re.error building the
// SpeechDictEntry), then a replacement with a bad group reference (re.error
// from its sub("test")). The error's words are regexp2's or this package's,
// not Python's. NVDA shows its message box only for a regular expression;
// any other type's error (which escaping makes all but impossible) it
// raises, logged, the dialog staying as it is. modern is
// featureFlag.speechDictsUseModernRegex (NVDASpeechDictsUseModernRegex),
// which picks a regular expression's engine.
func NVDASpeechDictEntryError(e NVDASpeechDictEntry, modern bool) (NVDASpeechDictEntryField, error) {
	if e.Pattern == "" {
		return NVDADictEntryPattern, nil
	}
	_, err := compiledSpeechDictEntry(e, modern)
	if err == nil {
		return NVDADictEntryOK, nil
	}
	var re replacementError
	if errors.As(err, &re) {
		return NVDADictEntryReplacement, re.error
	}
	return NVDADictEntryPattern, err
}

// sub is re.sub(template, text): each match, left to right, replaced by the
// template. As Python's (3.7 on), an empty match next to the match before
// is replaced too, and after an empty match the search goes on from the
// same place for a match that isn't empty there (here: from the next
// character, as regexp2 can't refuse an empty match alone).
func (c *compiledDictEntry) sub(text string) (string, error) {
	rs := []rune(text)
	var out strings.Builder
	last, pos := 0, 0
	mustAdvance := false
	for pos <= len(rs) {
		m, err := c.re.FindRunesMatchStartingAt(rs, pos)
		if err != nil {
			return text, err
		}
		if m == nil {
			break
		}
		if mustAdvance && m.Length == 0 && m.Index == pos {
			if pos == len(rs) {
				break
			}
			if m, err = c.re.FindRunesMatchStartingAt(rs, pos+1); err != nil {
				return text, err
			} else if m == nil {
				break
			}
		}
		out.WriteString(string(rs[last:m.Index]))
		for _, p := range c.template {
			if p.group < 0 {
				out.WriteString(p.literal)
				continue
			}
			out.WriteString(c.groupText(m, p.group))
		}
		last = m.Index + m.Length
		mustAdvance = m.Length == 0
		pos = last
	}
	out.WriteString(string(rs[last:]))
	return out.String(), nil
}

// groupText is Python group n's text in m, "" if it didn't take part.
func (c *compiledDictEntry) groupText(m *regexp2.Match, n int) string {
	if n == 0 {
		return m.String()
	}
	g := c.groups[n-1]
	var grp *regexp2.Group
	if g.name != "" {
		grp = m.GroupByName(g.name)
	} else {
		grp = m.GroupByNumber(g.num)
	}
	if grp == nil || len(grp.Captures) == 0 {
		return ""
	}
	return grp.String()
}

// pyGroup is one of a pattern's capturing groups, by Python's number (its
// place in the pattern): .NET numbers the unnamed ones first (num), then
// the named ones (name).
type pyGroup struct {
	name string
	num  int
}

// pyGroups are pattern's capturing groups, in Python's order: each "(" not
// escaped, outside a character class, that doesn't start "(?" (an unnamed
// group), or starts "(?P<" (a named one).
func pyGroups(p string) []pyGroup {
	var gs []pyGroup
	unnamed := 0
	for i := 0; i < len(p); i++ {
		switch p[i] {
		case '\\':
			i++
		case '[':
			// A class: a "]" first (after "^") is literal.
			j := i + 1
			if j < len(p) && p[j] == '^' {
				j++
			}
			if j < len(p) && p[j] == ']' {
				j++
			}
			for ; j < len(p) && p[j] != ']'; j++ {
				if p[j] == '\\' {
					j++
				}
			}
			i = j
		case '(':
			switch {
			case strings.HasPrefix(p[i:], "(?#"):
				if j := strings.IndexByte(p[i:], ')'); j > 0 {
					i += j
				}
			case strings.HasPrefix(p[i:], "(?P<"):
				if j := strings.IndexByte(p[i+4:], '>'); j >= 0 {
					gs = append(gs, pyGroup{name: p[i+4 : i+4+j]})
				}
			case strings.HasPrefix(p[i:], "(?"):
			default:
				unnamed++
				gs = append(gs, pyGroup{num: unnamed})
			}
		}
	}
	return gs
}

// pyTemplatePart is a literal, or (group ≥ 0) a group's text, of a
// replacement template.
type pyTemplatePart struct {
	literal string
	group   int
}

// parsePyTemplate parses t as re.sub's replacement template
// (re._parser.parse_template), for a pattern with groups: \g<name>,
// \g<number>, \1 to \99 are group references; \0 and three octal digits are
// a character; \a, \b, \f, \n, \r, \t, \v and \\ their character; any other
// backslash before an ASCII letter is an error ("bad escape"), before
// anything else kept with it. A reference to a group the pattern hasn't is
// an error ("invalid group reference"), as is an unknown name.
func parsePyTemplate(t string, groups []pyGroup) ([]pyTemplatePart, error) {
	var parts []pyTemplatePart
	var lit strings.Builder
	flush := func() {
		if lit.Len() > 0 {
			parts = append(parts, pyTemplatePart{literal: lit.String(), group: -1})
			lit.Reset()
		}
	}
	addGroup := func(n int) error {
		if n > len(groups) {
			return fmt.Errorf("invalid group reference %d", n)
		}
		flush()
		parts = append(parts, pyTemplatePart{group: n})
		return nil
	}
	rs := []rune(t)
	octal := func(r rune) bool { return r >= '0' && r <= '7' }
	digit := func(r rune) bool { return r >= '0' && r <= '9' }
	for i := 0; i < len(rs); i++ {
		if rs[i] != '\\' {
			lit.WriteRune(rs[i])
			continue
		}
		if i+1 >= len(rs) {
			return nil, errors.New("bad escape (end of pattern)")
		}
		i++
		c := rs[i]
		switch {
		case c == 'g':
			if i+1 >= len(rs) || rs[i+1] != '<' {
				return nil, errors.New("missing <")
			}
			end := slices.Index(rs[i+2:], '>')
			if end < 0 {
				return nil, errors.New("missing >, unterminated name")
			}
			name := string(rs[i+2 : i+2+end])
			i += 2 + end
			if name == "" {
				return nil, errors.New("missing group name")
			}
			if n, err := strconv.Atoi(name); err == nil && isASCIIDigits(name) {
				if err := addGroup(n); err != nil {
					return nil, err
				}
				continue
			}
			if !isPyIdentifier(name) {
				return nil, fmt.Errorf("bad character in group name %q", name)
			}
			k := slices.IndexFunc(groups, func(g pyGroup) bool { return g.name == name })
			if k < 0 {
				return nil, fmt.Errorf("unknown group name '%s'", name)
			}
			if err := addGroup(k + 1); err != nil {
				return nil, err
			}
		case c == '0':
			v := 0
			for n := 0; n < 2 && i+1 < len(rs) && octal(rs[i+1]); n++ {
				i++
				v = v*8 + int(rs[i]-'0')
			}
			lit.WriteRune(rune(v & 0xff))
		case digit(c):
			if i+1 < len(rs) && digit(rs[i+1]) {
				if octal(c) && octal(rs[i+1]) && i+2 < len(rs) && octal(rs[i+2]) {
					v := int(c-'0')*64 + int(rs[i+1]-'0')*8 + int(rs[i+2]-'0')
					if v > 0o377 {
						return nil, fmt.Errorf(`octal escape value \%s outside of range 0-0o377`, string(rs[i:i+3]))
					}
					lit.WriteRune(rune(v))
					i += 2
					continue
				}
				if err := addGroup(int(c-'0')*10 + int(rs[i+1]-'0')); err != nil {
					return nil, err
				}
				i++
				continue
			}
			if err := addGroup(int(c - '0')); err != nil {
				return nil, err
			}
		default:
			if r, ok := map[rune]rune{'a': '\a', 'b': '\b', 'f': '\f', 'n': '\n', 'r': '\r', 't': '\t', 'v': '\v', '\\': '\\'}[c]; ok {
				lit.WriteRune(r)
				continue
			}
			if c < 128 && unicode.IsLetter(c) {
				return nil, fmt.Errorf(`bad escape \%c`, c)
			}
			lit.WriteRune('\\')
			lit.WriteRune(c)
		}
	}
	flush()
	return parts, nil
}

func isASCIIDigits(s string) bool {
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return s != ""
}

// isPyIdentifier reports whether s is a Python identifier (a group name).
func isPyIdentifier(s string) bool {
	for i, r := range s {
		if !(r == '_' || unicode.IsLetter(r) || i > 0 && (unicode.IsDigit(r) || unicode.Is(unicode.Mn, r) || unicode.Is(unicode.Mc, r) || unicode.Is(unicode.Pc, r))) {
			return false
		}
	}
	return s != ""
}

// fnmatchTranslate is Python's fnmatch.translate(pat): "*" any run of
// characters (a run of stars one), "?" any character, "[…]" a set ("[!…]"
// its complement), anything else itself; a pattern with stars matches the
// fixed parts between them lazily, in atomic groups, as Python does. It ends
// with \z, as Python's (3.14) does.
func fnmatchTranslate(pat string) string {
	const star = "\x00STAR"
	p := []rune(pat)
	var parts []string
	var stars []int
	i, n := 0, len(p)
	for i < n {
		c := p[i]
		i++
		switch c {
		case '*':
			stars = append(stars, len(parts))
			parts = append(parts, star)
			for i < n && p[i] == '*' {
				i++
			}
		case '?':
			parts = append(parts, ".")
		case '[':
			j := i
			if j < n && p[j] == '!' {
				j++
			}
			if j < n && p[j] == ']' {
				j++
			}
			for j < n && p[j] != ']' {
				j++
			}
			if j >= n {
				parts = append(parts, `\[`)
				continue
			}
			var stuff string
			if !slices.Contains(p[i:j], '-') {
				stuff = strings.ReplaceAll(string(p[i:j]), `\`, `\\`)
			} else {
				var chunks []string
				k := i + 1
				if p[i] == '!' {
					k = i + 2
				}
				for {
					f := -1
					for x := k; x < j; x++ {
						if p[x] == '-' {
							f = x
							break
						}
					}
					if f < 0 {
						break
					}
					chunks = append(chunks, string(p[i:f]))
					i = f + 1
					k = f + 3
				}
				if chunk := string(p[i:j]); chunk != "" {
					chunks = append(chunks, chunk)
				} else {
					chunks[len(chunks)-1] += "-"
				}
				// Remove empty ranges, invalid in a regular expression.
				for k := len(chunks) - 1; k > 0; k-- {
					a, b := []rune(chunks[k-1]), []rune(chunks[k])
					if a[len(a)-1] > b[0] {
						chunks[k-1] = string(a[:len(a)-1]) + string(b[1:])
						chunks = slices.Delete(chunks, k, k+1)
					}
				}
				for k, s := range chunks {
					chunks[k] = strings.ReplaceAll(strings.ReplaceAll(s, `\`, `\\`), "-", `\-`)
				}
				stuff = strings.Join(chunks, "-")
			}
			i = j + 1
			switch {
			case stuff == "":
				parts = append(parts, "(?!)")
			case stuff == "!":
				parts = append(parts, ".")
			default:
				// Escape set operations (&&, ~~ and ||).
				var b strings.Builder
				for _, r := range stuff {
					if r == '&' || r == '~' || r == '|' {
						b.WriteByte('\\')
					}
					b.WriteRune(r)
				}
				stuff = b.String()
				if stuff[0] == '!' {
					stuff = "^" + stuff[1:]
				} else if stuff[0] == '^' || stuff[0] == '[' {
					stuff = `\` + stuff
				}
				parts = append(parts, "["+stuff+"]")
			}
		default:
			parts = append(parts, regexp2.Escape(string(c)))
		}
	}
	if len(stars) == 0 {
		return `(?s:` + strings.Join(parts, "") + `)\z`
	}
	buf := slices.Clone(parts[:stars[0]])
	i = stars[0] + 1
	for _, j := range stars[1:] {
		buf = append(buf, "(?>.*?")
		buf = append(buf, parts[i:j]...)
		buf = append(buf, ")")
		i = j + 1
	}
	buf = append(buf, ".*")
	buf = append(buf, parts[i:]...)
	return `(?s:` + strings.Join(buf, "") + `)\z`
}

// validateNVDASpeechDicts is what is wrong with s's speech dictionaries'
// entries: what NVDA's entry dialog refuses (DictionaryEntryDialog.onOk: "A
// pattern is required.", a pattern that doesn't compile, a replacement
// with a bad group reference, which its sub("test") finds), a type NVDA
// hasn't, and a voice dictionary for a voice OneCore hasn't.
func validateNVDASpeechDicts(s NVDASettings) []error {
	var errs []error
	modern := NVDASpeechDictsUseModernRegex(s)
	check := func(field string, entries []NVDASpeechDictEntry) {
		for i, e := range entries {
			if e.Pattern == "" {
				errs = append(errs, fmt.Errorf("NVDASettings.%s[%d]: A pattern is required.", field, i))
				continue
			}
			if e.Type < NVDADictAnywhere || e.Type > NVDADictUnix {
				errs = append(errs, fmt.Errorf("NVDASettings.%s[%d]: unknown type %d (0 anywhere, 1 regular expression, 2 whole word, 3 part of word, 4 start of word, 5 end of word, 6 Unix shell-style wildcards)", field, i, e.Type))
				continue
			}
			if _, err := compiledSpeechDictEntry(e, modern); err != nil {
				errs = append(errs, fmt.Errorf("NVDASettings.%s[%d]: Regular Expression error: %q", field, i, err.Error()))
			}
		}
	}
	check("DefaultDictionary", s.DefaultDictionary)
	voices := make([]string, 0, len(s.VoiceDictionaries))
	for v := range s.VoiceDictionaries {
		voices = append(voices, v)
	}
	slices.Sort(voices)
	for _, v := range voices {
		if !slices.Contains(NVDAOneCoreVoices, v) {
			errs = append(errs, fmt.Errorf("NVDASettings.VoiceDictionaries: unknown voice %q (OneCore here has %q)", v, NVDAOneCoreVoices))
			continue
		}
		check(fmt.Sprintf("VoiceDictionaries[%q]", v), s.VoiceDictionaries[v])
	}
	check("TemporaryDictionary", s.TemporaryDictionary)
	return errs
}

// pyBackrefs rewrites p's numbered backreferences (\1 to \99, outside a
// character class) from Python's group numbers to .NET's, which numbers the
// unnamed groups first: a named group's becomes \k<name>, an unnamed one's
// \k<its .NET number>. Octal escapes (three octal digits) are left as they are; a reference to
// a group p hasn't is an error, as Python's.
func pyBackrefs(p string, groups []pyGroup) (string, error) {
	var b strings.Builder
	inClass := false
	for i := 0; i < len(p); i++ {
		c := p[i]
		if c == '\\' && i+1 < len(p) {
			if !inClass && p[i+1] >= '1' && p[i+1] <= '9' {
				j := i + 2
				if j < len(p) && p[j] >= '0' && p[j] <= '9' {
					j++
				}
				digits := p[i+1 : j]
				if len(p) > i+3 && strings.Trim(p[i+1:i+4], "01234567") == "" {
					// three octal digits: a character, not a reference
					b.WriteString(p[i : i+4])
					i += 3
					continue
				}
				n, _ := strconv.Atoi(digits)
				if n > len(groups) {
					return "", fmt.Errorf("invalid group reference %d", n)
				}
				if g := groups[n-1]; g.name != "" {
					b.WriteString(`\k<` + g.name + `>`)
				} else {
					b.WriteString(`\k<` + strconv.Itoa(g.num) + `>`)
				}
				i = j - 1
				continue
			}
			b.WriteByte(c)
			i++
			b.WriteByte(p[i])
			continue
		}
		switch {
		case inClass:
			if c == ']' {
				inClass = false
			}
		case c == '[':
			inClass = true
		}
		b.WriteByte(c)
	}
	return b.String(), nil
}
