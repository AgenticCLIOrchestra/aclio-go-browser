package session

import (
	"fmt"
	"slices"
	"strings"

	"golang.org/x/text/unicode/norm"

	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// VoiceOver reads MathML as math. Apple: "VoiceOver can read aloud math
// equations … encoded using MathML on the web" and "announces 'math' before
// it begins reading an equation" (iOS help,
// https://help.apple.com/ipod-touch/7/en.lproj/iphb89056596.html). Chromium
// gives the Mac the structure VoiceOver reads (ax_platform_node_cocoa.mm:
// AXMathBase, AXMathSuperscript, AXMathSubscript, AXMathFractionNumerator /
// Denominator, AXMathRootRadicand / Index, AXMathUnder / Over,
// AXMathPostscripts / Prescripts, and math subroles). VO-Shift-Down /
// VO-Shift-Up, VoiceOver's interaction commands
// (https://support.apple.com/guide/voiceover/cpvokys07/mac), are assumed to
// enter and leave an equation's parts (low confidence: Apple documents no
// Mac math navigation).
//
//   - A <math> (Chromium's MathMLMath) is one item, said "math", then its
//     expression in words (voMathExpr): x² is "x squared", a fraction "a over
//     b", a square root "square root of y", a subscript "z sub 1". So say
//     the VoiceOver cursor, focus speech, VO-A and the Item Chooser
//     ("math x squared"). Its hint is the group's: "To start interacting
//     with the items in this math, press Control-Option-Shift-Down Arrow."
//   - VO-Shift-Down interacts with it: its top-level parts are the items
//     (a <math> or row with one child is that child's parts: x²'s are its
//     base and exponent), VO-Right / VO-Left step through them, staying in
//     it (the boundary sound at its ends), each said in the same words as
//     its place in the expression has it ("x", "squared"; "a", "over b").
//     VO-Shift-Down on a part with parts of its own (a fraction, a root, a
//     row) goes one level deeper, VO-Shift-Up back out.
//
// The words are voWords' (low confidence: Apple publishes none of the
// Mac's math words). MathCAT's speech is NVDA's (mathcat.go), not reused
// here; NVDA's buffer and speech are unchanged.

// voMathSource is a tree the math words are read from: the VoiceOver
// cursor's (voTree) or VoiceOver's buffer (vbuf).
type voMathSource interface {
	// mathRole is node i's role (Chromium's internal one, "MathMLSup"),
	// "" when it is ignored.
	mathRole(i int) string
	// mathText is node i's text when it is a static text, else "".
	mathText(i int) string
	mathChildren(i int) []int
	mathParent(i int) int
}

type voTreeMath struct{ t *voTree }

func (m voTreeMath) mathRole(i int) string {
	if m.t.nodes[i].ignored {
		return ""
	}
	return m.t.nodes[i].role
}

func (m voTreeMath) mathText(i int) string {
	if n := m.t.nodes[i]; n.role == "StaticText" && !n.ignored {
		return n.name
	}
	return ""
}

func (m voTreeMath) mathChildren(i int) []int { return m.t.nodes[i].children }
func (m voTreeMath) mathParent(i int) int     { return m.t.nodes[i].parent }

type vbufMath struct{ b *vbuf }

func (m vbufMath) mathRole(i int) string {
	n := m.b.nodes[i].ax
	if n.Ignored || n.Role == nil {
		return ""
	}
	return n.Role.Value
}

func (m vbufMath) mathText(i int) string {
	if n := m.b.nodes[i]; n.internal == "StaticText" && !n.ax.Ignored && n.ax.Name != nil {
		return n.ax.Name.Value
	}
	return ""
}

func (m vbufMath) mathChildren(i int) []int { return m.b.nodes[i].children }
func (m vbufMath) mathParent(i int) int     { return m.b.nodes[i].parent }

// voMathRole is Chromium's role for a <math>.
const voMathRole = "MathMLMath"

// voMathTokens are the MathML token elements (<mi>, <mn>, <mo>, <mtext>,
// <ms>), read as their text.
var voMathTokens = map[string]bool{
	"MathMLIdentifier": true, "MathMLNumber": true, "MathMLOperator": true,
	"MathMLText": true, "MathMLStringLiteral": true,
}

// voMathRows are the MathML elements whose children are read one after the
// other (a <math>, <mrow>, <mstyle>, …): the parts of an expression.
var voMathRows = map[string]bool{
	voMathRole: true, "MathMLRow": true, "MathMLStyle": true, "MathMLPadded": true,
	"MathMLPhantom": true, "MathMLError": true, "MathMLAction": true, "MathMLSemantics": true,
}

// voMathSilent are the MathML elements with nothing to say: <mspace>,
// <mprescripts/> and <none/>.
var voMathSilent = map[string]bool{
	"MathMLSpace": true, "MathMLPrescriptDelimiter": true, "MathMLNoneScript": true,
}

// isVoMathRole reports whether role is a MathML element's.
func isVoMathRole(role string) bool { return strings.HasPrefix(role, "MathML") }

// voMathKids are node i's MathML children, through ignored nodes and
// wrappers that aren't MathML.
func voMathKids(s voMathSource, i int) []int {
	var out []int
	for _, c := range s.mathChildren(i) {
		switch r := s.mathRole(c); {
		case isVoMathRole(r):
			out = append(out, c)
		case r == "StaticText", r == "InlineTextBox":
		default:
			out = append(out, voMathKids(s, c)...)
		}
	}
	return out
}

// voMathUp is node i's nearest MathML ancestor (not ignored), -1 for none.
func voMathUp(s voMathSource, i int) int {
	for p := s.mathParent(i); p >= 0; p = s.mathParent(p) {
		if isVoMathRole(s.mathRole(p)) {
			return p
		}
	}
	return -1
}

// voMathText is node i's text, its static texts' run together, with
// Chromium's mathematical italic letters (𝑥, which it gives a single-letter
// <mi>) and other compatibility forms read as their plain letter (NFKC).
func voMathText(s voMathSource, i int) string {
	var b strings.Builder
	var walk func(int)
	walk = func(n int) {
		if t := s.mathText(n); t != "" {
			b.WriteString(t)
			return
		}
		for _, c := range s.mathChildren(n) {
			walk(c)
		}
	}
	walk(i)
	return collapseSpace(norm.NFKC.String(b.String()))
}

// voMathExpr is MathML node i's expression in VoiceOver's words: "x
// squared", "a over b", "square root of y", "z sub 1".
func voMathExpr(s voMathSource, i int) string {
	role := s.mathRole(i)
	switch {
	case voMathSilent[role]:
		return ""
	case voMathTokens[role]:
		return voMathText(s, i)
	}
	kids := voMathKids(s, i)
	if len(kids) == 0 {
		return voMathText(s, i)
	}
	expr := func(k int) string {
		if k < len(kids) {
			return voMathExpr(s, kids[k])
		}
		return ""
	}
	switch role {
	case "MathMLSquareRoot":
		return fmt.Sprintf(voWords["mathSquareRoot"], voMathJoinKids(s, kids))
	case "MathMLRoot":
		base, index := expr(0), expr(1)
		switch index {
		case "", "2":
			return fmt.Sprintf(voWords["mathSquareRoot"], base)
		case "3":
			return fmt.Sprintf(voWords["mathCubeRoot"], base)
		}
		return fmt.Sprintf(voWords["mathRoot"], index, base)
	}
	var parts []string
	for k, c := range kids {
		parts = append(parts, voMathSlotWords(s, role, kids, k, voMathExpr(s, c)))
	}
	return voMathJoin(parts...)
}

// voMathJoinKids is the expressions of kids, one after the other.
func voMathJoinKids(s voMathSource, kids []int) string {
	var parts []string
	for _, c := range kids {
		parts = append(parts, voMathExpr(s, c))
	}
	return voMathJoin(parts...)
}

// voMathJoin is parts' non-empty ones, space separated.
func voMathJoin(parts ...string) string {
	return strings.Join(slices.DeleteFunc(parts, func(p string) bool { return p == "" }), " ")
}

// voMathPower is how VoiceOver says exp as a superscript: "squared",
// "cubed", "to the power of n".
func voMathPower(exp string) string {
	switch exp {
	case "2":
		return voWords["mathSquared"]
	case "3":
		return voWords["mathCubed"]
	}
	return fmt.Sprintf(voWords["mathPower"], exp)
}

// voMathSlotWords is how VoiceOver says expr, the expression of child k of
// kids, a MathML element of role: its base as it is, a superscript as a
// power ("squared"), a subscript "sub 1", a fraction's denominator "over
// b", a root's index "index 3", an under- or overscript "under i" / "over
// n", a prescript "presub" / "presuperscript"; a row's children as they are.
func voMathSlotWords(s voMathSource, role string, kids []int, k int, expr string) string {
	if expr == "" || k == 0 {
		return expr
	}
	switch role {
	case "MathMLFraction":
		return fmt.Sprintf(voWords["mathOver"], expr)
	case "MathMLSup":
		return voMathPower(expr)
	case "MathMLSub":
		return fmt.Sprintf(voWords["mathSub"], expr)
	case "MathMLSubSup":
		if k == 1 {
			return fmt.Sprintf(voWords["mathSub"], expr)
		}
		return voMathPower(expr)
	case "MathMLRoot":
		return fmt.Sprintf(voWords["mathRootIndex"], expr)
	case "MathMLUnder":
		return fmt.Sprintf(voWords["mathUnder"], expr)
	case "MathMLOver":
		return fmt.Sprintf(voWords["mathOverscript"], expr)
	case "MathMLUnderOver":
		if k == 1 {
			return fmt.Sprintf(voWords["mathUnder"], expr)
		}
		return fmt.Sprintf(voWords["mathOverscript"], expr)
	case "MathMLMultiscripts":
		return voMathScriptWords(s, kids, k, expr)
	}
	return expr
}

// voMathScriptWords is voMathSlotWords for child k of an <mmultiscripts>,
// whose MathML children are kids: postscripts in (subscript, superscript)
// pairs after the base, then <mprescripts/> and the prescripts in pairs.
func voMathScriptWords(s voMathSource, kids []int, k int, expr string) string {
	d := slices.IndexFunc(kids, func(c int) bool { return s.mathRole(c) == "MathMLPrescriptDelimiter" })
	if d >= 0 && k > d {
		if (k-d-1)%2 == 0 {
			return fmt.Sprintf(voWords["mathPreSub"], expr)
		}
		return fmt.Sprintf(voWords["mathPreSuper"], expr)
	}
	if (k-1)%2 == 0 {
		return fmt.Sprintf(voWords["mathSub"], expr)
	}
	return voMathPower(expr)
}

// voMathOf is the <math> node i is or is in, -1 for none.
func voMathOf(t *voTree, i int) int {
	for ; i >= 0; i = t.nodes[i].parent {
		if !t.nodes[i].ignored && t.nodes[i].role == voMathRole {
			return i
		}
	}
	return -1
}

// voMathKind is how the VoiceOver cursor reads node i, a <math> or a MathML
// element in one (ok false for anything else): a <math> is a group, its
// parts its items, entered by VO-Shift-Down alone (voFlat leaves them out);
// a token (<mi>, <mn>, <mo>, …) is an item; a fraction, script, root or row
// with parts of its own is a group too. A row with one child, and the
// element a <math> (or such a row in it) holds alone, aren't items: their
// parts are (x²'s base and exponent are the <math>'s items). An element
// with nothing to say is skipped.
func voMathKind(t *voTree, i int) (voKindOf, bool) {
	n := t.nodes[i]
	if n.role == voMathRole {
		if len(voItems(t, i)) > 0 {
			return voGroup, true
		}
		return voLeaf, true
	}
	if !isVoMathRole(n.role) || voMathOf(t, i) < 0 {
		return 0, false
	}
	s := voTreeMath{t}
	switch {
	case voMathSilent[n.role] || voMathExpr(s, i) == "":
		return voSkip, true
	case voMathTokens[n.role]:
		return voLeaf, true
	}
	kids := voMathKids(s, i)
	switch {
	case len(kids) == 0:
		return voLeaf, true
	case voMathRows[n.role] && len(kids) == 1, voMathUnwrapped(s, i):
		return voTransparent, true
	}
	return voGroup, true
}

// voMathUnwrapped reports whether MathML node i is the one child of its
// <math>, or of a row that is (on up to the <math>): its parts are the
// <math>'s.
func voMathUnwrapped(s voMathSource, i int) bool {
	for p := voMathUp(s, i); p >= 0; p = voMathUp(s, p) {
		if !voMathRows[s.mathRole(p)] || len(voMathKids(s, p)) != 1 {
			return false
		}
		if s.mathRole(p) == voMathRole {
			return true
		}
	}
	return false
}

// voMathPartWords is what VoiceOver says for part i of a <math>, an item
// VO-Shift-Down reached: its expression as its place has it (voMathSlotWords:
// x²'s exponent "squared", a fraction's denominator "over b"). Its place is
// in the nearest MathML element around it that isn't a row with it alone.
func voMathPartWords(t *voTree, i int) string {
	s := voTreeMath{t}
	expr := voMathExpr(s, i)
	c, p := i, voMathUp(s, i)
	for p >= 0 && s.mathRole(p) != voMathRole && voMathRows[s.mathRole(p)] && len(voMathKids(s, p)) == 1 {
		c, p = p, voMathUp(s, p)
	}
	if p < 0 {
		return expr
	}
	kids := voMathKids(s, p)
	if k := slices.Index(kids, c); k >= 0 {
		if w := voMathSlotWords(s, s.mathRole(p), kids, k, expr); w != "" {
			return w
		}
	}
	return expr
}

// voMathInteracting reports whether group g, the one the VoiceOver cursor is
// interacting with, is a <math> or a part of one: VO-Right / VO-Left then
// step through its parts, not on through the page.
func voMathInteracting(t *voTree, g int) bool {
	return g >= 0 && voMathOf(t, g) >= 0
}

// voMathFocus gives fe, focused, VoiceOver's words for it when it is a
// <math> (FocusedElement.VoiceOverMath): its expression, read from the
// VoiceOver cursor's tree. NVDA's speech doesn't use them.
func voMathFocus(a *announcer, fe *preset.FocusedElement) {
	if fe == nil || fe.ChromeRole != voMathRole || fe.VoiceOverMath != "" || fe.NodeID == 0 || a.cdp == nil || a.page == nil {
		return
	}
	t, err := buildVoTree(a)
	if err != nil {
		return
	}
	if n, ok := t.byBackend[fe.NodeID]; ok {
		fe.VoiceOverMath = voMathExpr(voTreeMath{t}, n)
	}
}
