package nvdalocale

import (
	"bufio"
	"bytes"
	"errors"
	"sort"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/dlclark/regexp2"
)

// Symbol levels (characterProcessing.SymbolLevel).
const (
	SymbolNone = 0
	SymbolSome = 100
	SymbolMost = 200
	SymbolAll  = 300
	SymbolChar = 1000
)

// Symbol preserves (characterProcessing.SYMPRES_*).
const (
	PreserveNever = iota
	PreserveAlways
	PreserveNorep
)

// speechSymbol is a symbol as symbols.dic gives it: its pattern (a complex
// symbol's regular expression), replacement, level, preserve and display
// name (its line's "# " comment); a field symbols.dic leaves out (or gives
// as "-") is unset.
type speechSymbol struct {
	identifier, pattern, replacement string
	displayName                      string
	level, preserve                  int
	hasReplacement                   bool
	hasLevel, hasPreserve            bool
	hasDisplayName                   bool
}

// symbolFile is a parsed symbols.dic, in its order.
type symbolFile struct {
	complexIDs []string
	complex    map[string]string // pattern by identifier
	ids        []string
	symbols    map[string]speechSymbol
}

var identifierEscapes = map[byte]string{'0': "\x00", 't': "\t", 'n': "\n", 'r': "\r", 'f': "\f", 'v': "\v", '#': "#", '\\': "\\"}

var levelNames = map[string]int{"none": SymbolNone, "some": SymbolSome, "most": SymbolMost, "all": SymbolAll, "char": SymbolChar}

var preserveNames = map[string]int{"never": PreserveNever, "always": PreserveAlways, "norep": PreserveNorep}

// parseSymbolFile reads a symbols.dic (or a cldr.dic) as SpeechSymbols.load
// does: its complexSymbols: section, only with allowComplex (symbols.dic's
// allowComplexSymbols; without it, the header is a line of the section it
// is in), and its symbols: section; a line it can't read is skipped.
func parseSymbolFile(b []byte, allowComplex bool) symbolFile {
	f := symbolFile{complex: map[string]string{}, symbols: map[string]speechSymbol{}}
	sc := bufio.NewScanner(bytes.NewReader(bytes.TrimPrefix(b, []byte("\xef\xbb\xbf"))))
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	section := ""
	for sc.Scan() {
		line := strings.TrimRight(sc.Text(), "\r\n")
		if strings.TrimSpace(line) == "" || strings.HasPrefix(line, "#") {
			continue
		}
		switch {
		case line == "symbols:" || (line == "complexSymbols:" && allowComplex):
			section = line
		case section == "complexSymbols:":
			id, pattern, ok := strings.Cut(line, "\t")
			if !ok || strings.Contains(pattern, "\t") {
				continue
			}
			if _, dup := f.complex[id]; !dup {
				f.complexIDs = append(f.complexIDs, id)
			}
			f.complex[id] = pattern
		case section == "symbols:":
			s, ok := parseSymbolLine(line)
			if !ok {
				continue
			}
			if _, dup := f.symbols[s.identifier]; !dup {
				f.ids = append(f.ids, s.identifier)
			}
			f.symbols[s.identifier] = s
		}
	}
	return f
}

// parseSymbolLine reads one symbols: line: identifier, replacement[, level[,
// preserve]][, # display name].
func parseSymbolLine(line string) (speechSymbol, bool) {
	fields := strings.Split(line, "\t")
	displayName, hasDisplayName := "", false
	if last := fields[len(fields)-1]; strings.HasPrefix(last, "#") {
		// Python's lstrip: white space after the "#".
		displayName, hasDisplayName = strings.TrimLeftFunc(last[1:], unicode.IsSpace), true
		fields = fields[:len(fields)-1]
	}
	if len(fields) < 2 || fields[0] == "" {
		return speechSymbol{}, false
	}
	id := fields[0]
	if strings.HasPrefix(id, `\`) && len(id) >= 2 {
		if e, ok := identifierEscapes[id[1]]; ok {
			id = e + id[2:]
		} else {
			id = id[1:]
		}
	}
	s := speechSymbol{identifier: id, displayName: displayName, hasDisplayName: hasDisplayName}
	if fields[1] != "-" {
		s.replacement, s.hasReplacement = fields[1], true
	}
	if len(fields) > 2 && fields[2] != "-" {
		v, ok := levelNames[fields[2]]
		if !ok {
			return speechSymbol{}, false
		}
		s.level, s.hasLevel = v, true
	}
	if len(fields) > 3 && fields[3] != "-" {
		v, ok := preserveNames[fields[3]]
		if !ok {
			return speechSymbol{}, false
		}
		s.preserve, s.hasPreserve = v, true
	}
	return s, true
}

// symbolProcessor is NVDA's SpeechSymbolProcessor for a locale: its symbols
// computed from its sources (the user's, the locale's, then English's), in
// their order (computedSymbols': the complex symbols first, then each
// symbol as a source first has it), which of them the built-in sources have
// (isBuiltin), and the regular expression it processes text with.
type symbolProcessor struct {
	symbols map[string]speechSymbol
	order   []string
	builtin map[string]bool
	complex []speechSymbol
	re      *regexp2.Regexp
	// groups are the numbers of the expression's groups: each complex
	// symbol's, then the trailing spaces', the repeated symbol's and a
	// symbol's.
	complexGroups                        []int
	rstripGroup, repeatedGroup, simpleGr int
}

// symbolSource is one of NVDA's symbol dictionaries' files: a symbols.dic
// (whose complex symbols are read) or a cldr.dic; nil for one the locale
// doesn't have.
type symbolSource struct {
	file         []byte
	allowComplex bool
}

// parseSources parses srcs, skipping those without a file.
func parseSources(srcs ...symbolSource) []symbolFile {
	var sources []symbolFile
	for _, s := range srcs {
		if s.file != nil {
			sources = append(sources, parseSymbolFile(s.file, s.allowComplex))
		}
	}
	return sources
}

// newSymbolProcessor merges the user's symbols (user, nil for none) and the
// built-in sources, the first over the rest (NVDA's order: the user's, the
// locale's symbols.dic and cldr.dic, then English's), as
// SpeechSymbolProcessor does: complex symbols first, the first source's
// winning; then each symbol's fields from the first source that sets them,
// defaulting to level all, preserve never and the identifier as display
// name; a symbol with no replacement dropped.
func newSymbolProcessor(user *symbolFile, builtin ...symbolFile) (*symbolProcessor, error) {
	sources := builtin
	if user != nil {
		sources = append([]symbolFile{*user}, builtin...)
	}
	p := &symbolProcessor{symbols: map[string]speechSymbol{}, builtin: map[string]bool{}}
	for _, src := range builtin {
		for _, id := range src.ids {
			p.builtin[id] = true
		}
	}
	var complexIDs, multi, chars, order []string
	for _, src := range sources {
		for _, id := range src.complexIDs {
			if _, ok := p.symbols[id]; ok {
				continue
			}
			p.symbols[id] = speechSymbol{identifier: id, pattern: src.complex[id]}
			complexIDs = append(complexIDs, id)
			order = append(order, id)
		}
	}
	for _, src := range sources {
		for _, id := range src.ids {
			sym, ok := p.symbols[id]
			if !ok {
				sym = speechSymbol{identifier: id}
				if utf8.RuneCountInString(id) == 1 {
					chars = append(chars, id)
				} else {
					multi = append(multi, id)
				}
				order = append(order, id)
			}
			from := src.symbols[id]
			if !sym.hasReplacement && from.hasReplacement {
				sym.replacement, sym.hasReplacement = from.replacement, true
			}
			if !sym.hasLevel && from.hasLevel {
				sym.level, sym.hasLevel = from.level, true
			}
			if !sym.hasPreserve && from.hasPreserve {
				sym.preserve, sym.hasPreserve = from.preserve, true
			}
			if !sym.hasDisplayName && from.hasDisplayName {
				sym.displayName, sym.hasDisplayName = from.displayName, true
			}
			p.symbols[id] = sym
		}
	}
	keep := func(id string) bool {
		s := p.symbols[id]
		if !s.hasReplacement {
			delete(p.symbols, id)
			return false
		}
		if !s.hasLevel {
			s.level = SymbolAll
		}
		if !s.hasPreserve {
			s.preserve = PreserveNever
		}
		if !s.hasDisplayName {
			s.displayName = s.identifier
		}
		p.symbols[id] = s
		return true
	}
	chars = filter(chars, keep)
	multi = filter(multi, keep)
	for _, id := range filter(complexIDs, keep) {
		p.complex = append(p.complex, p.symbols[id])
	}
	p.order = filter(order, func(id string) bool { _, ok := p.symbols[id]; return ok })
	if len(chars) == 0 {
		return nil, errors.New("no symbols")
	}
	sort.SliceStable(multi, func(i, j int) bool { return len(multi[i]) > len(multi[j]) })
	if err := compileSymbols(p, chars, multi); err != nil {
		return nil, err
	}
	return p, nil
}

func filter(ids []string, keep func(string) bool) []string {
	var out []string
	for _, id := range ids {
		if keep(id) {
			out = append(out, id)
		}
	}
	return out
}

// compileSymbols builds p's expression as SpeechSymbolProcessor does: each
// complex symbol, then two or more spaces ending the text, a run of two or
// more of one symbol (whether it is counted left to ProcessSymbols, as
// _regexpRepl does), and a symbol (the longer first). Python's syntax is
// .NET's but for named groups, which aren't used: each part is a numbered
// group, its number counted.
func compileSymbols(p *symbolProcessor, chars, multi []string) error {
	var parts []string
	group := 1
	for _, c := range p.complex {
		pattern := pythonToNET(c.pattern)
		inner, err := regexp2.Compile(pattern, regexp2.None)
		if err != nil {
			return errors.New("complex symbol " + c.identifier + ": " + err.Error())
		}
		p.complexGroups = append(p.complexGroups, group)
		group += len(inner.GetGroupNumbers()) // its own groups, and the wrapper
		parts = append(parts, "("+pattern+")")
	}
	charClass := characterClass(chars)
	p.rstripGroup = group
	parts = append(parts, "(  +$)")
	group++
	p.repeatedGroup = group
	parts = append(parts, "(("+charClass+`)\k<`+strconv.Itoa(group+1)+">+)")
	group += 2
	p.simpleGr = group
	// The multi-character symbols (cldr.dic's are thousands) behind a
	// lookahead for their first characters: it matches what NVDA's
	// alternation does, without trying each of them at every character.
	simple := ""
	if len(multi) > 0 {
		var escaped, first []string
		seen := map[rune]bool{}
		for _, m := range multi {
			escaped = append(escaped, escapeLiteral(m))
			if r, _ := utf8.DecodeRuneInString(m); !seen[r] {
				seen[r] = true
				first = append(first, string(r))
			}
		}
		simple = "(?=" + characterClass(first) + ")(?:" + strings.Join(escaped, "|") + ")|"
	}
	parts = append(parts, "("+simple+charClass+")")
	re, err := regexp2.Compile(strings.Join(parts, "|"), regexp2.None)
	if err != nil {
		return err
	}
	p.re = re
	return nil
}

// escapeLiteral is s as a regular expression matching it, its
// metacharacters escaped (as NVDA's re.escape does them): every other
// character as it is, unlike regexp2.Escape, which
// writes a character Go doesn't know as printable (an emoji newer than its
// Unicode tables) as a \u escape of only four digits.
func escapeLiteral(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch r {
		case '\t':
			b.WriteString(`\t`)
		case '\n':
			b.WriteString(`\n`)
		case '\r':
			b.WriteString(`\r`)
		case '\f':
			b.WriteString(`\f`)
		case '\v':
			b.WriteString(`\v`)
		case '\\', '*', '+', '?', '|', '{', '}', '[', ']', '(', ')', '^', '$', '.', '#', ' ', '-':
			b.WriteByte('\\')
			b.WriteRune(r)
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

// characterClass is a class of chars, each a character.
func characterClass(chars []string) string {
	var class strings.Builder
	class.WriteString("[")
	for _, c := range chars {
		if strings.ContainsAny(c, `\]^-[`) {
			class.WriteString(`\`)
		}
		class.WriteString(c)
	}
	class.WriteString("]")
	return class.String()
}

// pythonToNET turns Python's named groups into .NET's.
func pythonToNET(pattern string) string {
	pattern = strings.ReplaceAll(pattern, "(?P<", "(?<")
	for {
		i := strings.Index(pattern, "(?P=")
		if i < 0 {
			return pattern
		}
		j := strings.Index(pattern[i:], ")")
		if j < 0 {
			return pattern
		}
		pattern = pattern[:i] + `\k<` + pattern[i+4:i+j] + ">" + pattern[i+j+1:]
	}
}

// ProcessSymbols is NVDA's processText for text at level in locale l
// (characterProcessing.processSpeechSymbols): each symbol replaced as
// SpeechSymbolProcessor._regexpRepl does. A run of threshold symbols or more
// (speech.symbolRepeatAnnounceThreshold) is said as a count ("4 star"); a
// shorter one, or any with threshold 0, is each of its characters processed
// on its own, without the text around it. ok is false for nil (NVDA's own
// English, which the caller processes).
func ProcessSymbols(l *Locale, text string, level, threshold int) (string, bool) {
	if l == nil || l.symbols == nil {
		return text, false
	}
	p := l.symbols
	var repl func(m regexp2.Match) string
	sub := func(text string) string {
		out, err := p.re.ReplaceFunc(text, repl, -1, -1)
		if err != nil {
			return text
		}
		return out
	}
	repl = func(m regexp2.Match) string {
		matched := m.String()
		g := func(n int) bool { return len(m.GroupByNumber(n).Captures) > 0 }
		switch {
		case g(p.rstripGroup):
			return ""
		case g(p.repeatedGroup):
			sym := p.symbols[string([]rune(matched)[:1])]
			n := utf8.RuneCountInString(matched)
			switch {
			case threshold == 0 || n < threshold:
				var out strings.Builder
				for _, r := range matched {
					out.WriteString(sub(string(r)))
				}
				return out.String()
			case level >= sym.level:
				return "  " + strconv.Itoa(n) + " " + sym.replacement + " "
			case sym.preserve == PreserveAlways || sym.preserve == PreserveNorep:
				return matched
			default:
				return " "
			}
		}
		var sym speechSymbol
		replacement := ""
		if g(p.simpleGr) {
			sym = p.symbols[matched]
			replacement = sym.replacement
		} else {
			for i, n := range p.complexGroups {
				if g(n) {
					sym = p.complex[i]
					replacement = replaceGroups(m, n, sym.replacement)
					break
				}
			}
		}
		suffix := " "
		if sym.preserve == PreserveAlways || (sym.preserve == PreserveNorep && level < sym.level) {
			suffix = matched
		}
		if level >= sym.level && replacement != "" {
			return " " + replacement + suffix
		}
		return suffix
	}
	out, err := p.re.ReplaceFunc(text, repl, -1, -1)
	if err != nil {
		return text, true
	}
	return out, true
}

// replaceGroups is _replaceGroups: \1, \2, … in a complex symbol's
// replacement are its own groups, after its wrapper (number base); \\ is a
// backslash.
func replaceGroups(m regexp2.Match, base int, s string) string {
	if !strings.Contains(s, `\`) {
		return s
	}
	var out strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] != '\\' || i+1 == len(s) {
			out.WriteByte(s[i])
			continue
		}
		i++
		switch c := s[i]; {
		case c == '\\':
			out.WriteByte('\\')
		case c >= '0' && c <= '9':
			out.WriteString(m.GroupByNumber(base + int(c-'0')).String())
		}
	}
	return out.String()
}

// SymbolName is the name l's symbols give symbol (NVDA's
// processSpeechSymbol), false when it has none or l is nil.
func SymbolName(l *Locale, symbol string) (string, bool) {
	if l == nil || l.symbols == nil {
		return "", false
	}
	s, ok := l.symbols.symbols[symbol]
	if !ok || s.pattern != "" {
		return "", false
	}
	return s.replacement, true
}
