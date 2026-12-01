package nvdalocale

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// catalogue is a parsed nvda.po: each message's translations (one, or one
// per plural form) by its key (msgctxt, "\x04", msgid; or msgid alone), and
// the catalogue's plural rule.
type catalogue struct {
	messages map[string][]string
	plural   pluralExpr
}

func messageKey(ctx, id string) string {
	if ctx == "" {
		return id
	}
	return ctx + "\x04" + id
}

// parseCatalogue reads a .po file: its translated entries (fuzzy ones and
// empty translations left out) and its header's Plural-Forms.
func parseCatalogue(po []byte) (catalogue, error) {
	c := catalogue{messages: map[string][]string{}, plural: pluralGermanic}
	var ctx, id, field string
	var forms []string
	var hasCtx, fuzzy bool
	flush := func() error {
		defer func() { ctx, id, field, forms, hasCtx, fuzzy = "", "", "", nil, false, false }()
		if field == "" {
			return nil
		}
		if id == "" && !hasCtx { // the header
			for _, line := range strings.Split(strings.Join(forms, ""), "\n") {
				if v, ok := strings.CutPrefix(line, "Plural-Forms:"); ok {
					p, err := parsePluralForms(v)
					if err != nil {
						return err
					}
					c.plural = p
				}
			}
			return nil
		}
		if fuzzy {
			return nil
		}
		for _, f := range forms {
			if f == "" {
				return nil // untranslated (in part)
			}
		}
		if len(forms) > 0 {
			c.messages[messageKey(ctx, id)] = forms
		}
		return nil
	}
	sc := bufio.NewScanner(bytes.NewReader(po))
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	for sc.Scan() {
		line := strings.TrimSpace(strings.TrimPrefix(sc.Text(), "\xef\xbb\xbf")) // a byte order mark
		switch {
		case line == "":
			if err := flush(); err != nil {
				return c, err
			}
		case strings.HasPrefix(line, "#,"):
			fuzzy = fuzzy || strings.Contains(line, "fuzzy")
		case strings.HasPrefix(line, "#"):
		case strings.HasPrefix(line, `"`):
			s, err := strconv.Unquote(line)
			if err != nil {
				return c, fmt.Errorf("bad string %s", line)
			}
			switch field {
			case "msgctxt":
				ctx += s
			case "msgid":
				id += s
			case "msgstr":
				forms[len(forms)-1] += s
			}
		default:
			kw, rest, _ := strings.Cut(line, " ")
			s, err := strconv.Unquote(strings.TrimSpace(rest))
			if err != nil {
				return c, fmt.Errorf("bad string %s", line)
			}
			switch {
			case kw == "msgctxt":
				if field != "" {
					if err := flush(); err != nil {
						return c, err
					}
				}
				ctx, hasCtx, field = s, true, "msgctxt"
			case kw == "msgid":
				if field != "" && field != "msgctxt" {
					if err := flush(); err != nil {
						return c, err
					}
				}
				id, field = s, "msgid"
			case kw == "msgid_plural":
				field = "msgid_plural"
			case kw == "msgstr" || strings.HasPrefix(kw, "msgstr["):
				forms = append(forms, s)
				field = "msgstr"
			}
		}
	}
	if err := flush(); err != nil {
		return c, err
	}
	return c, sc.Err()
}

// T is msgid id in context ctx ("" for none: NVDA's _(); else its pgettext)
// translated, or id itself when the locale doesn't translate it (or is nil).
func T(l *Locale, ctx, id string) string {
	if forms, ok := lookup(l, ctx, id); ok {
		return forms[0]
	}
	return id
}

// TF is NVDA's _(id) % args: id in context ctx translated, with its printf
// placeholders (%s, %d) filled in order.
func TF(l *Locale, ctx, id string, args ...any) string {
	return fmt.Sprintf(pyToGo(T(l, ctx, id)), args...)
}

// TN is NVDA's ngettext(id, plural, n) % args: the form for n of the message
// (the catalogue's plural rule picks it; English's is id for 1, plural for
// any other), with its printf placeholders filled in order.
func TN(l *Locale, ctx, id, plural string, n int, args ...any) string {
	return fmt.Sprintf(pyToGo(pluralForm(l, ctx, id, plural, n)), args...)
}

// TNNamed is NVDA's ngettext(id, plural, n).format(**args): the form for n,
// with its named placeholders filled in.
func TNNamed(l *Locale, ctx, id, plural string, n int, args map[string]string) string {
	return fillNamed(pluralForm(l, ctx, id, plural, n), args)
}

// pluralForm is the message's form for n: the catalogue's, else English's
// (id for 1, plural for any other).
func pluralForm(l *Locale, ctx, id, plural string, n int) string {
	form := plural
	if n == 1 {
		form = id
	}
	if forms, ok := lookup(l, ctx, id); ok {
		if i := pluralOf(l, ctx, id, n); i >= 0 && i < len(forms) {
			form = forms[i]
		}
	}
	return form
}

// TNamed is NVDA's _(id).format(**args): id in context ctx translated, with
// its named placeholders ({name}) filled in, wherever the translation puts
// them.
func TNamed(l *Locale, ctx, id string, args map[string]string) string {
	return fillNamed(T(l, ctx, id), args)
}

// fillNamed fills s's named placeholders ({name}, a format spec after it
// ignored) from args; one args lacks stays as it is.
func fillNamed(s string, args map[string]string) string {
	return namedField.ReplaceAllStringFunc(s, func(m string) string {
		name := strings.TrimSuffix(strings.TrimPrefix(m, "{"), "}")
		if i := strings.IndexAny(name, ":!"); i >= 0 {
			name = name[:i]
		}
		if v, ok := args[name]; ok {
			return v
		}
		return m
	})
}

var namedField = regexp.MustCompile(`\{[A-Za-z_][A-Za-z0-9_]*(?:[:!][^{}]*)?\}`)

// pyToGo turns a Python %-format into Go's: the same, but %i is %d and a
// bare % that isn't a placeholder is doubled.
func pyToGo(s string) string {
	return strings.ReplaceAll(s, "%i", "%d")
}

func lookup(l *Locale, ctx, id string) ([]string, bool) {
	if l == nil {
		return nil, false
	}
	key := messageKey(ctx, id)
	for _, c := range l.catalogues {
		if forms, ok := c.messages[key]; ok {
			return forms, true
		}
	}
	return nil, false
}

// pluralOf is the plural form index for n in the catalogue that has the
// message, -1 for none.
func pluralOf(l *Locale, ctx, id string, n int) int {
	key := messageKey(ctx, id)
	for _, c := range l.catalogues {
		if _, ok := c.messages[key]; ok {
			return c.plural(n)
		}
	}
	return -1
}

// pluralExpr is a catalogue's plural rule: the form for n.
type pluralExpr func(n int) int

// pluralGermanic is gettext's default rule: one form for 1, another for any
// other n.
func pluralGermanic(n int) int {
	if n == 1 {
		return 0
	}
	return 1
}

// parsePluralForms reads a Plural-Forms header value ("nplurals=2;
// plural=(n != 1);"): its plural expression, C's syntax.
func parsePluralForms(v string) (pluralExpr, error) {
	_, expr, ok := strings.Cut(v, "plural=")
	if !ok {
		return pluralGermanic, nil
	}
	expr = strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(expr), ";"))
	p := &exprParser{s: expr}
	e, err := p.ternary()
	if err != nil {
		return nil, fmt.Errorf("plural forms %q: %w", expr, err)
	}
	if p.skip(); p.i < len(p.s) {
		return nil, fmt.Errorf("plural forms %q: unexpected %q", expr, p.s[p.i:])
	}
	return func(n int) int { return e(n) }, nil
}

// exprParser parses C expressions of n, as plural rules use: ?:, ||, &&,
// comparisons, + - * / %, !, unary minus, parentheses, numbers and n.
type exprParser struct {
	s string
	i int
}

type expr func(n int) int

func (p *exprParser) skip() {
	for p.i < len(p.s) && (p.s[p.i] == ' ' || p.s[p.i] == '\t') {
		p.i++
	}
}

func (p *exprParser) eat(tok string) bool {
	p.skip()
	if strings.HasPrefix(p.s[p.i:], tok) {
		p.i += len(tok)
		return true
	}
	return false
}

func (p *exprParser) ternary() (expr, error) {
	c, err := p.binary(0)
	if err != nil {
		return nil, err
	}
	if !p.eat("?") {
		return c, nil
	}
	a, err := p.ternary()
	if err != nil {
		return nil, err
	}
	if !p.eat(":") {
		return nil, errors.New("missing :")
	}
	b, err := p.ternary()
	if err != nil {
		return nil, err
	}
	return func(n int) int {
		if c(n) != 0 {
			return a(n)
		}
		return b(n)
	}, nil
}

// binaryLevels are C's binary operators, loosest first.
var binaryLevels = [][]string{{"||"}, {"&&"}, {"==", "!="}, {"<=", ">=", "<", ">"}, {"+", "-"}, {"*", "/", "%"}}

func (p *exprParser) binary(level int) (expr, error) {
	if level == len(binaryLevels) {
		return p.unary()
	}
	left, err := p.binary(level + 1)
	if err != nil {
		return nil, err
	}
	for {
		op := ""
		for _, o := range binaryLevels[level] {
			if p.eat(o) {
				op = o
				break
			}
		}
		if op == "" {
			return left, nil
		}
		right, err := p.binary(level + 1)
		if err != nil {
			return nil, err
		}
		l, r := left, right
		b := func(v bool) int {
			if v {
				return 1
			}
			return 0
		}
		switch op {
		case "||":
			left = func(n int) int { return b(l(n) != 0 || r(n) != 0) }
		case "&&":
			left = func(n int) int { return b(l(n) != 0 && r(n) != 0) }
		case "==":
			left = func(n int) int { return b(l(n) == r(n)) }
		case "!=":
			left = func(n int) int { return b(l(n) != r(n)) }
		case "<=":
			left = func(n int) int { return b(l(n) <= r(n)) }
		case ">=":
			left = func(n int) int { return b(l(n) >= r(n)) }
		case "<":
			left = func(n int) int { return b(l(n) < r(n)) }
		case ">":
			left = func(n int) int { return b(l(n) > r(n)) }
		case "+":
			left = func(n int) int { return l(n) + r(n) }
		case "-":
			left = func(n int) int { return l(n) - r(n) }
		case "*":
			left = func(n int) int { return l(n) * r(n) }
		case "/":
			left = func(n int) int {
				if d := r(n); d != 0 {
					return l(n) / d
				}
				return 0
			}
		case "%":
			left = func(n int) int {
				if d := r(n); d != 0 {
					return l(n) % d
				}
				return 0
			}
		}
	}
}

func (p *exprParser) unary() (expr, error) {
	switch {
	case p.eat("!"):
		e, err := p.unary()
		if err != nil {
			return nil, err
		}
		return func(n int) int {
			if e(n) == 0 {
				return 1
			}
			return 0
		}, nil
	case p.eat("-"):
		e, err := p.unary()
		if err != nil {
			return nil, err
		}
		return func(n int) int { return -e(n) }, nil
	case p.eat("("):
		e, err := p.ternary()
		if err != nil {
			return nil, err
		}
		if !p.eat(")") {
			return nil, errors.New("missing )")
		}
		return e, nil
	case p.eat("n"):
		return func(n int) int { return n }, nil
	}
	p.skip()
	j := p.i
	for j < len(p.s) && p.s[j] >= '0' && p.s[j] <= '9' {
		j++
	}
	if j == p.i {
		return nil, fmt.Errorf("unexpected %q", p.s[p.i:])
	}
	v, _ := strconv.Atoi(p.s[p.i:j])
	p.i = j
	return func(int) int { return v }, nil
}
