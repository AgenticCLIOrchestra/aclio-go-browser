package session

import (
	"fmt"
	"strings"
	"testing"
)

func dmpString(ds []dmpDiff) string {
	var b []string
	for _, d := range ds {
		b = append(b, fmt.Sprintf("%d:%q", d.op, string(d.text)))
	}
	return strings.Join(b, " ")
}

// dmpDiffs builds diffs from op, text pairs.
func dmpDiffs(args ...any) []dmpDiff {
	var out []dmpDiff
	for i := 0; i < len(args); i += 2 {
		out = append(out, dmpDiff{dmpOp(args[i].(int)), []rune(args[i+1].(string))})
	}
	return out
}

// The diff port gives what diff-match-patch's own tests expect of diff_main
// (no deadline) and diff_cleanupSemantic, and line mode rebuilds both texts.
func TestDMPDiff(t *testing.T) {
	for _, c := range []struct {
		a, b string
		want []dmpDiff
	}{
		{"abc", "ab123c", dmpDiffs(0, "ab", 1, "123", 0, "c")},
		{"a", "b", dmpDiffs(-1, "a", 1, "b")},
		{"Apples are a fruit.", "Bananas are also fruit.", dmpDiffs(-1, "Apple", 1, "Banana", 0, "s are a", 1, "lso", 0, " fruit.")},
		{"ax\t", "\u0680x\x00", dmpDiffs(-1, "a", 1, "\u0680", 0, "x", -1, "\t", 1, "\x00")},
		{"1ayb2", "abxab", dmpDiffs(-1, "1", 0, "a", -1, "y", 0, "b", -1, "2", 1, "xab")},
		{"abcy", "xaxcxabc", dmpDiffs(1, "xaxcx", 0, "abc", -1, "y")},
		{"ABCDa=bcd=efghijklmnopqrsEFGHIJKLMNOefg", "a-bcd-efghijklmnopqrs", dmpDiffs(-1, "ABCD", 0, "a", -1, "=", 1, "-", 0, "bcd", -1, "=", 1, "-", 0, "efghijklmnopqrs", -1, "EFGHIJKLMNOefg")},
		{"Привет мир", "Привет большой мир", dmpDiffs(0, "Привет ", 1, "большой ", 0, "мир")},
		{"café crème", "café au lait crème", dmpDiffs(0, "café ", 1, "au lait ", 0, "crème")},
		{"a [[Pennsylvania]] and [[New", " and [[Pennsylvania]]", dmpDiffs(1, " ", 0, "a", 1, "nd", 0, " [[Pennsylvania]]", -1, " and [[New")},
	} {
		if got := dmpDiffMain([]rune(c.a), []rune(c.b), false); dmpString(got) != dmpString(c.want) {
			t.Errorf("diff %q %q: %s, want %s", c.a, c.b, dmpString(got), dmpString(c.want))
		}
	}
	for _, c := range []struct{ in, want []dmpDiff }{
		{dmpDiffs(-1, "a", 0, "b", -1, "c"), dmpDiffs(-1, "abc", 1, "b")},
		{dmpDiffs(-1, "ab", 0, "cd", -1, "e", 0, "f", 1, "g"), dmpDiffs(-1, "abcdef", 1, "cdfg")},
		{dmpDiffs(1, "1", 0, "A", -1, "B", 1, "2", 0, "_", 1, "1", 0, "A", -1, "B", 1, "2"), dmpDiffs(-1, "AB_AB", 1, "1A2_1A2")},
		{dmpDiffs(0, "The c", -1, "ow and the c", 0, "at."), dmpDiffs(0, "The ", -1, "cow and the ", 0, "cat.")},
		{dmpDiffs(-1, "abcxxx", 1, "xxxdef"), dmpDiffs(-1, "abc", 0, "xxx", 1, "def")},
		{dmpDiffs(-1, "xxxabc", 1, "defxxx"), dmpDiffs(1, "def", 0, "xxx", -1, "abc")},
		{dmpDiffs(-1, "abcd1212", 1, "1212efghi", 0, "----", -1, "A3", 1, "3BC"), dmpDiffs(-1, "abcd", 0, "1212", 1, "efghi", 0, "----", -1, "A", 0, "3", 1, "BC")},
	} {
		in := dmpString(c.in)
		if got := dmpCleanupSemantic(c.in); dmpString(got) != dmpString(c.want) {
			t.Errorf("cleanup %s: %s, want %s", in, dmpString(got), dmpString(c.want))
		}
	}
	a, b := strings.Repeat("1234567890\n", 13), strings.Repeat("abcdefghij\n", 13)
	if l, c := dmpDiffMain([]rune(a), []rune(b), true), dmpDiffMain([]rune(a), []rune(b), false); dmpString(l) != dmpString(c) {
		t.Errorf("line mode %s, character mode %s", dmpString(l), dmpString(c))
	}
	x := strings.Repeat("Alice: hi there\nBob: hello you\n", 6)
	y := strings.Replace(x, "hello", "see you", 3) + "Dan: later\n"
	var o, n string
	for _, d := range dmpCleanupSemantic(dmpDiffMain([]rune(x), []rune(y), true)) {
		if d.op != dmpInsert {
			o += string(d.text)
		}
		if d.op != dmpDelete {
			n += string(d.text)
		}
	}
	if o != x || n != y {
		t.Errorf("line mode rebuilds %q and %q", o, n)
	}
}

// pySplitLines splits as Python's str.splitlines does.
func TestPySplitLines(t *testing.T) {
	for in, want := range map[string]string{
		"":               "[]",
		"a\n":            "[a]",
		"a\r\nb\rc\n":    "[a b c]",
		"a\n\nb":         "[a  b]",
		"a\u2028b\u0085": "[a b]",
	} {
		if got := fmt.Sprint(pySplitLines(in)); got != want {
			t.Errorf("%q: %s, want %s", in, got, want)
		}
	}
}
