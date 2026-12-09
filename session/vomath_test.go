package session

import (
	"reflect"
	"testing"
)

// VoiceOver reads a <math> as one item, its expression in its words (low
// confidence: voWords): "x squared", "a over b", "square root of y", "z sub
// 1". Its parts are its items, which VO-Right doesn't walk into (voFlat);
// a <math> holding one element has that element's parts, each said as its
// place has it ("x", "squared"); a part with parts of its own is a group.
func TestVoMath(t *testing.T) {
	mi := func(id, text string) []cdpAXNode {
		return []cdpAXNode{voAXNode(id, "MathMLIdentifier", true, "", id+"t"), voAXNode(id+"t", "StaticText", true, text)}
	}
	mn := func(id, text string) []cdpAXNode {
		return []cdpAXNode{voAXNode(id, "MathMLNumber", true, "", id+"t"), voAXNode(id+"t", "StaticText", true, text)}
	}
	nodes := []cdpAXNode{
		voAXNode("r", "RootWebArea", true, "Math", "p", "after"),
		voAXNode("p", "paragraph", false, "", "m1", "m2"),
		// x²
		voAXNode("m1", "MathMLMath", true, "", "sup"),
		voAXNode("sup", "MathMLSup", true, "", "x", "two"),
		// (a+1)/b + √y z₁ ∛q w₀³ y⁵
		voAXNode("m2", "MathMLMath", true, "", "frac", "plus", "sqrt", "sub", "root", "subsup", "pow"),
		voAXNode("frac", "MathMLFraction", true, "", "row", "b"),
		voAXNode("row", "MathMLRow", true, "", "a", "plus2", "one"),
		voAXNode("sqrt", "MathMLSquareRoot", true, "", "y"),
		voAXNode("sub", "MathMLSub", true, "", "z", "one2"),
		voAXNode("root", "MathMLRoot", true, "", "q", "three"),
		voAXNode("subsup", "MathMLSubSup", true, "", "w", "zero", "three2"),
		voAXNode("pow", "MathMLSup", true, "", "y2", "five"),
		voAXNode("after", "StaticText", true, "End"),
	}
	for _, n := range [][]cdpAXNode{
		mi("x", "𝑥"), mn("two", "2"), mi("a", "𝑎"), {voAXNode("plus", "MathMLOperator", true, "", "plust"), voAXNode("plust", "StaticText", true, "+")},
		{voAXNode("plus2", "MathMLOperator", true, "", "plus2t"), voAXNode("plus2t", "StaticText", true, "+")},
		mn("one", "1"), mi("b", "𝑏"), mi("y", "𝑦"), mi("z", "𝑧"), mn("one2", "1"), mi("q", "𝑞"), mn("three", "3"),
		mi("w", "𝑤"), mn("zero", "0"), mn("three2", "3"), mi("y2", "𝑦"), mn("five", "5"),
	} {
		nodes = append(nodes, n...)
	}
	tr := voTreeOf(nodes)
	id := func(s string) int { return tr.byID[s] }
	ids := func(ns []int) []string {
		var out []string
		for _, n := range ns {
			out = append(out, tr.nodes[n].id)
		}
		return out
	}
	s := voTreeMath{tr}
	if got := voMathExpr(s, id("m1")); got != "x squared" {
		t.Errorf("x²: %q, want \"x squared\"", got)
	}
	if got, want := voMathExpr(s, id("m2")), "a + 1 over b + square root of y z sub 1 cube root of q w sub 0 cubed y to the power of 5"; got != want {
		t.Errorf("expression: %q, want %q", got, want)
	}
	// Each <math> is one item of the page, its parts left out of the walk.
	if got := ids(voFlat(tr, tr.root, nil)); !reflect.DeepEqual(got, []string{"m1", "m2", "after"}) {
		t.Errorf("walk %q, want the two <math>s and the text after", got)
	}
	if voTreeKind(tr, id("m1")) != voGroup || voTreeKind(tr, id("sup")) != voTransparent {
		t.Errorf("x²: <math> %v, <msup> %v; want a group, its msup's parts its own", voTreeKind(tr, id("m1")), voTreeKind(tr, id("sup")))
	}
	// x²'s parts: its base and exponent.
	if got := ids(voItems(tr, id("m1"))); !reflect.DeepEqual(got, []string{"x", "two"}) {
		t.Errorf("x²'s parts %q", got)
	}
	for part, want := range map[string]string{
		"x": "x", "two": "squared",
		"frac": "a + 1 over b", "row": "a + 1", "b": "over b", "a": "a",
		"plus": "+", "sqrt": "square root of y", "y": "y", "sub": "z sub 1", "one2": "sub 1",
		"root": "cube root of q", "three": "index 3", "subsup": "w sub 0 cubed", "zero": "sub 0", "three2": "cubed",
		"pow": "y to the power of 5", "five": "to the power of 5",
	} {
		if got := voMathPartWords(tr, id(part)); got != want {
			t.Errorf("part %s: %q, want %q", part, got, want)
		}
	}
	// The second <math>'s top-level parts; the fraction is a group whose
	// parts are its numerator (a row, a group itself) and denominator.
	if got := ids(voItems(tr, id("m2"))); !reflect.DeepEqual(got, []string{"frac", "plus", "sqrt", "sub", "root", "subsup", "pow"}) {
		t.Errorf("parts %q", got)
	}
	if got := ids(voItems(tr, id("frac"))); !reflect.DeepEqual(got, []string{"row", "b"}) || voTreeKind(tr, id("frac")) != voGroup || voTreeKind(tr, id("plus")) != voLeaf {
		t.Errorf("fraction's parts %q (kind %v), operator kind %v", got, voTreeKind(tr, id("frac")), voTreeKind(tr, id("plus")))
	}
	// A part's item is itself: the cursor interacting with the <math>, then
	// the fraction.
	if it, stack := voLocate(tr, id("bt")); it != id("b") || !reflect.DeepEqual(ids(stack), []string{"m2", "frac"}) {
		t.Errorf("locate b: %q in %q", tr.nodes[it].id, ids(stack))
	}
}
