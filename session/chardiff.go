package session

import (
	"slices"
	"strings"
	"unicode"
)

// A character diff as NVDA's diffHandler.DiffMatchPatch runs it:
// fast_diff_match_patch.diff(oldText, newText) with its defaults
// (timelimit=0, checklines=True, cleanup="Semantic"), that is Google
// diff-match-patch's diff_main with no deadline followed by
// diff_cleanupSemantic. This is a port of that library's diff (its
// half-match shortcut is off with no deadline, as there).

type dmpOp int8

const (
	dmpDelete dmpOp = -1
	dmpEqual  dmpOp = 0
	dmpInsert dmpOp = 1
)

type dmpDiff struct {
	op   dmpOp
	text []rune
}

// dmpCat joins texts into a new slice, never sharing one of theirs.
func dmpCat(parts ...[]rune) []rune {
	n := 0
	for _, p := range parts {
		n += len(p)
	}
	out := make([]rune, 0, n)
	for _, p := range parts {
		out = append(out, p...)
	}
	return out
}

func dmpCommonPrefix(a, b []rune) int {
	n := min(len(a), len(b))
	for i := range n {
		if a[i] != b[i] {
			return i
		}
	}
	return n
}

func dmpCommonSuffix(a, b []rune) int {
	n := min(len(a), len(b))
	for i := 1; i <= n; i++ {
		if a[len(a)-i] != b[len(b)-i] {
			return i - 1
		}
	}
	return n
}

// dmpIndex is the offset of the first sub in s, -1 if none.
func dmpIndex(s, sub []rune) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if slices.Equal(s[i:i+len(sub)], sub) {
			return i
		}
	}
	return -1
}

func dmpInsertAt(diffs []dmpDiff, i int, d ...dmpDiff) []dmpDiff {
	return slices.Insert(diffs, i, d...)
}

func dmpRemoveAt(diffs []dmpDiff, i, n int) []dmpDiff {
	return slices.Delete(diffs, i, i+n)
}

// dmpDiffMain is diff_main(text1, text2, checklines).
func dmpDiffMain(t1, t2 []rune, checklines bool) []dmpDiff {
	if slices.Equal(t1, t2) {
		if len(t1) > 0 {
			return []dmpDiff{{dmpEqual, t1}}
		}
		return nil
	}
	n := dmpCommonPrefix(t1, t2)
	prefix := t1[:n]
	t1, t2 = t1[n:], t2[n:]
	n = dmpCommonSuffix(t1, t2)
	suffix := t1[len(t1)-n:]
	t1, t2 = t1[:len(t1)-n], t2[:len(t2)-n]
	diffs := dmpCompute(t1, t2, checklines)
	if len(prefix) > 0 {
		diffs = dmpInsertAt(diffs, 0, dmpDiff{dmpEqual, prefix})
	}
	if len(suffix) > 0 {
		diffs = append(diffs, dmpDiff{dmpEqual, suffix})
	}
	return dmpCleanupMerge(diffs)
}

// dmpCompute is diff_compute: texts with no common prefix or suffix.
func dmpCompute(t1, t2 []rune, checklines bool) []dmpDiff {
	if len(t1) == 0 {
		return []dmpDiff{{dmpInsert, t2}}
	}
	if len(t2) == 0 {
		return []dmpDiff{{dmpDelete, t1}}
	}
	long, short := t1, t2
	if len(t1) < len(t2) {
		long, short = t2, t1
	}
	if i := dmpIndex(long, short); i != -1 {
		op := dmpInsert
		if len(t1) > len(t2) {
			op = dmpDelete
		}
		return []dmpDiff{{op, long[:i]}, {dmpEqual, short}, {op, long[i+len(short):]}}
	}
	if len(short) == 1 {
		return []dmpDiff{{dmpDelete, t1}, {dmpInsert, t2}}
	}
	if checklines && len(t1) > 100 && len(t2) > 100 {
		return dmpLineMode(t1, t2)
	}
	return dmpBisect(t1, t2)
}

// dmpLineMode is diff_lineMode: a diff of whole lines first, then a
// character diff of each block of lines replaced.
func dmpLineMode(t1, t2 []rune) []dmpDiff {
	var lines [][]rune
	index := map[string]rune{}
	munge := func(t []rune) []rune {
		var chars []rune
		for start := 0; start < len(t); {
			end := start
			for end < len(t) && t[end] != '\n' {
				end++
			}
			if end < len(t) {
				end++
			}
			line := t[start:end]
			c, ok := index[string(line)]
			if !ok {
				c = rune(len(lines))
				lines = append(lines, line)
				index[string(line)] = c
			}
			chars = append(chars, c)
			start = end
		}
		return chars
	}
	c1, c2 := munge(t1), munge(t2)
	diffs := dmpDiffMain(c1, c2, false)
	for i := range diffs {
		var text []rune
		for _, c := range diffs[i].text {
			text = append(text, lines[c]...)
		}
		diffs[i].text = text
	}
	diffs = dmpCleanupSemantic(diffs)
	diffs = append(diffs, dmpDiff{dmpEqual, nil})
	countDelete, countInsert := 0, 0
	var textDelete, textInsert []rune
	for p := 0; p < len(diffs); p++ {
		switch diffs[p].op {
		case dmpInsert:
			countInsert++
			textInsert = dmpCat(textInsert, diffs[p].text)
		case dmpDelete:
			countDelete++
			textDelete = dmpCat(textDelete, diffs[p].text)
		case dmpEqual:
			if countDelete >= 1 && countInsert >= 1 {
				diffs = dmpRemoveAt(diffs, p-countDelete-countInsert, countDelete+countInsert)
				p -= countDelete + countInsert
				sub := dmpDiffMain(textDelete, textInsert, false)
				diffs = dmpInsertAt(diffs, p, sub...)
				p += len(sub)
			}
			countDelete, countInsert = 0, 0
			textDelete, textInsert = nil, nil
		}
	}
	return diffs[:len(diffs)-1]
}

// dmpBisect is diff_bisect: Myers' middle snake, the diff split there.
func dmpBisect(t1, t2 []rune) []dmpDiff {
	l1, l2 := len(t1), len(t2)
	maxD := (l1 + l2 + 1) / 2
	vOffset, vLength := maxD, 2*maxD
	v1, v2 := make([]int, vLength+2), make([]int, vLength+2)
	for i := range v1 {
		v1[i], v2[i] = -1, -1
	}
	v1[vOffset+1], v2[vOffset+1] = 0, 0
	delta := l1 - l2
	front := delta%2 != 0
	k1start, k1end, k2start, k2end := 0, 0, 0, 0
	for d := 0; d < maxD; d++ {
		for k1 := -d + k1start; k1 <= d-k1end; k1 += 2 {
			k1Offset := vOffset + k1
			var x1 int
			if k1 == -d || k1 != d && v1[k1Offset-1] < v1[k1Offset+1] {
				x1 = v1[k1Offset+1]
			} else {
				x1 = v1[k1Offset-1] + 1
			}
			y1 := x1 - k1
			for x1 < l1 && y1 < l2 && t1[x1] == t2[y1] {
				x1++
				y1++
			}
			v1[k1Offset] = x1
			if x1 > l1 {
				k1end += 2
			} else if y1 > l2 {
				k1start += 2
			} else if front {
				k2Offset := vOffset + delta - k1
				if k2Offset >= 0 && k2Offset < vLength && v2[k2Offset] != -1 {
					if x1 >= l1-v2[k2Offset] {
						return dmpBisectSplit(t1, t2, x1, y1)
					}
				}
			}
		}
		for k2 := -d + k2start; k2 <= d-k2end; k2 += 2 {
			k2Offset := vOffset + k2
			var x2 int
			if k2 == -d || k2 != d && v2[k2Offset-1] < v2[k2Offset+1] {
				x2 = v2[k2Offset+1]
			} else {
				x2 = v2[k2Offset-1] + 1
			}
			y2 := x2 - k2
			for x2 < l1 && y2 < l2 && t1[l1-x2-1] == t2[l2-y2-1] {
				x2++
				y2++
			}
			v2[k2Offset] = x2
			if x2 > l1 {
				k2end += 2
			} else if y2 > l2 {
				k2start += 2
			} else if !front {
				k1Offset := vOffset + delta - k2
				if k1Offset >= 0 && k1Offset < vLength && v1[k1Offset] != -1 {
					x1 := v1[k1Offset]
					y1 := vOffset + x1 - k1Offset
					if x1 >= l1-x2 {
						return dmpBisectSplit(t1, t2, x1, y1)
					}
				}
			}
		}
	}
	return []dmpDiff{{dmpDelete, t1}, {dmpInsert, t2}}
}

func dmpBisectSplit(t1, t2 []rune, x, y int) []dmpDiff {
	a := dmpDiffMain(t1[:x], t2[:y], false)
	b := dmpDiffMain(t1[x:], t2[y:], false)
	return append(a, b...)
}

// dmpCleanupMerge is diff_cleanupMerge: like edits merged, common affixes
// of an insertion and a deletion factored out, and single edits shifted
// sideways to remove an equality.
func dmpCleanupMerge(diffs []dmpDiff) []dmpDiff {
	diffs = append(diffs, dmpDiff{dmpEqual, nil})
	countDelete, countInsert := 0, 0
	var textDelete, textInsert []rune
	for p := 0; p < len(diffs); {
		switch diffs[p].op {
		case dmpInsert:
			countInsert++
			textInsert = dmpCat(textInsert, diffs[p].text)
			p++
		case dmpDelete:
			countDelete++
			textDelete = dmpCat(textDelete, diffs[p].text)
			p++
		case dmpEqual:
			if countDelete+countInsert > 1 {
				if countDelete != 0 && countInsert != 0 {
					if n := dmpCommonPrefix(textInsert, textDelete); n != 0 {
						if at := p - countDelete - countInsert; at > 0 && diffs[at-1].op == dmpEqual {
							diffs[at-1].text = dmpCat(diffs[at-1].text, textInsert[:n])
						} else {
							diffs = dmpInsertAt(diffs, 0, dmpDiff{dmpEqual, textInsert[:n]})
							p++
						}
						textInsert, textDelete = textInsert[n:], textDelete[n:]
					}
					if n := dmpCommonSuffix(textInsert, textDelete); n != 0 {
						diffs[p].text = dmpCat(textInsert[len(textInsert)-n:], diffs[p].text)
						textInsert = textInsert[:len(textInsert)-n]
						textDelete = textDelete[:len(textDelete)-n]
					}
				}
				p -= countDelete + countInsert
				diffs = dmpRemoveAt(diffs, p, countDelete+countInsert)
				if len(textDelete) > 0 {
					diffs = dmpInsertAt(diffs, p, dmpDiff{dmpDelete, textDelete})
					p++
				}
				if len(textInsert) > 0 {
					diffs = dmpInsertAt(diffs, p, dmpDiff{dmpInsert, textInsert})
					p++
				}
				p++
			} else if p != 0 && diffs[p-1].op == dmpEqual {
				diffs[p-1].text = dmpCat(diffs[p-1].text, diffs[p].text)
				diffs = dmpRemoveAt(diffs, p, 1)
			} else {
				p++
			}
			countDelete, countInsert = 0, 0
			textDelete, textInsert = nil, nil
		}
	}
	if len(diffs[len(diffs)-1].text) == 0 {
		diffs = diffs[:len(diffs)-1]
	}
	changes := false
	for p := 1; p < len(diffs)-1; p++ {
		prev, cur, next := diffs[p-1].text, diffs[p].text, diffs[p+1].text
		if diffs[p-1].op != dmpEqual || diffs[p+1].op != dmpEqual {
			continue
		}
		if len(prev) <= len(cur) && slices.Equal(cur[len(cur)-len(prev):], prev) {
			diffs[p].text = dmpCat(prev, cur[:len(cur)-len(prev)])
			diffs[p+1].text = dmpCat(prev, next)
			diffs = dmpRemoveAt(diffs, p-1, 1)
			changes = true
		} else if len(next) <= len(cur) && slices.Equal(cur[:len(next)], next) {
			diffs[p-1].text = dmpCat(prev, next)
			diffs[p].text = dmpCat(cur[len(next):], next)
			diffs = dmpRemoveAt(diffs, p+1, 1)
			changes = true
		}
	}
	if changes {
		return dmpCleanupMerge(diffs)
	}
	return diffs
}

// dmpCleanupSemantic is diff_cleanupSemantic: equalities no longer than
// the edits on either side folded into them, edges moved to word and line
// boundaries, and overlaps of a deletion and an insertion pulled out.
func dmpCleanupSemantic(diffs []dmpDiff) []dmpDiff {
	changes := false
	var equalities []int
	var lastEquality []rune
	ins1, del1, ins2, del2 := 0, 0, 0, 0
	for p := 0; p < len(diffs); p++ {
		if diffs[p].op == dmpEqual {
			equalities = append(equalities, p)
			ins1, del1 = ins2, del2
			ins2, del2 = 0, 0
			lastEquality = diffs[p].text
			continue
		}
		if diffs[p].op == dmpInsert {
			ins2 += len(diffs[p].text)
		} else {
			del2 += len(diffs[p].text)
		}
		if len(lastEquality) > 0 && len(lastEquality) <= max(ins1, del1) && len(lastEquality) <= max(ins2, del2) {
			at := equalities[len(equalities)-1]
			diffs = dmpInsertAt(diffs, at, dmpDiff{dmpDelete, lastEquality})
			diffs[at+1].op = dmpInsert
			equalities = equalities[:len(equalities)-1]
			if len(equalities) > 0 {
				equalities = equalities[:len(equalities)-1]
			}
			p = -1
			if len(equalities) > 0 {
				p = equalities[len(equalities)-1]
			}
			ins1, del1, ins2, del2 = 0, 0, 0, 0
			lastEquality = nil
			changes = true
		}
	}
	if changes {
		diffs = dmpCleanupMerge(diffs)
	}
	diffs = dmpCleanupSemanticLossless(diffs)
	for p := 1; p < len(diffs); p++ {
		if diffs[p-1].op == dmpDelete && diffs[p].op == dmpInsert {
			deletion, insertion := diffs[p-1].text, diffs[p].text
			o1, o2 := dmpCommonOverlap(deletion, insertion), dmpCommonOverlap(insertion, deletion)
			if o1 >= o2 {
				if 2*o1 >= len(deletion) || 2*o1 >= len(insertion) {
					diffs = dmpInsertAt(diffs, p, dmpDiff{dmpEqual, insertion[:o1]})
					diffs[p-1].text = deletion[:len(deletion)-o1]
					diffs[p+1].text = insertion[o1:]
					p++
				}
			} else if 2*o2 >= len(deletion) || 2*o2 >= len(insertion) {
				diffs = dmpInsertAt(diffs, p, dmpDiff{dmpEqual, deletion[:o2]})
				diffs[p-1] = dmpDiff{dmpInsert, insertion[:len(insertion)-o2]}
				diffs[p+1] = dmpDiff{dmpDelete, deletion[o2:]}
				p++
			}
			p++
		}
	}
	return diffs
}

// dmpCommonOverlap is diff_commonOverlap: the length of the longest end of
// a that starts b.
func dmpCommonOverlap(a, b []rune) int {
	if len(a) == 0 || len(b) == 0 {
		return 0
	}
	if len(a) > len(b) {
		a = a[len(a)-len(b):]
	} else if len(a) < len(b) {
		b = b[:len(a)]
	}
	n := len(a)
	if slices.Equal(a, b) {
		return n
	}
	best, length := 0, 1
	for {
		found := dmpIndex(b, a[n-length:])
		if found == -1 {
			return best
		}
		length += found
		if found == 0 || slices.Equal(a[n-length:], b[:length]) {
			best = length
			length++
		}
	}
}

// dmpCleanupSemanticLossless is diff_cleanupSemanticLossless: a single
// edit between two equalities slid to the best boundary.
func dmpCleanupSemanticLossless(diffs []dmpDiff) []dmpDiff {
	for p := 1; p < len(diffs)-1; p++ {
		if diffs[p-1].op != dmpEqual || diffs[p+1].op != dmpEqual {
			continue
		}
		eq1, edit, eq2 := diffs[p-1].text, diffs[p].text, diffs[p+1].text
		if n := dmpCommonSuffix(eq1, edit); n != 0 {
			common := edit[len(edit)-n:]
			eq1 = eq1[:len(eq1)-n]
			edit = dmpCat(common, edit[:len(edit)-n])
			eq2 = dmpCat(common, eq2)
		}
		best1, bestEdit, best2 := eq1, edit, eq2
		bestScore := dmpSemanticScore(eq1, edit) + dmpSemanticScore(edit, eq2)
		for len(edit) > 0 && len(eq2) > 0 && edit[0] == eq2[0] {
			eq1 = dmpCat(eq1, edit[:1])
			edit = dmpCat(edit[1:], eq2[:1])
			eq2 = eq2[1:]
			if score := dmpSemanticScore(eq1, edit) + dmpSemanticScore(edit, eq2); score >= bestScore {
				bestScore = score
				best1, bestEdit, best2 = eq1, edit, eq2
			}
		}
		if !slices.Equal(diffs[p-1].text, best1) {
			if len(best1) > 0 {
				diffs[p-1].text = best1
			} else {
				diffs = dmpRemoveAt(diffs, p-1, 1)
				p--
			}
			diffs[p].text = bestEdit
			if len(best2) > 0 {
				diffs[p+1].text = best2
			} else {
				diffs = dmpRemoveAt(diffs, p+1, 1)
				p--
			}
		}
	}
	return diffs
}

func dmpAlnum(r rune) bool {
	return r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9'
}

func dmpSpace(r rune) bool {
	return strings.ContainsRune(" \t\n\v\f\r", r)
}

func dmpBlankLineEnd(t []rune) bool {
	s := string(t)
	return strings.HasSuffix(s, "\n\n") || strings.HasSuffix(s, "\n\r\n")
}

func dmpBlankLineStart(t []rune) bool {
	s := strings.TrimPrefix(string(t), "\r")
	if !strings.HasPrefix(s, "\n") {
		return false
	}
	s = strings.TrimPrefix(s[1:], "\r")
	return strings.HasPrefix(s, "\n")
}

// dmpSemanticScore is diff_cleanupSemanticScore_: how good a boundary
// between a and b is, 6 (an edge) to 0 (inside a word).
func dmpSemanticScore(a, b []rune) int {
	if len(a) == 0 || len(b) == 0 {
		return 6
	}
	c1, c2 := a[len(a)-1], b[0]
	nonAlnum1, nonAlnum2 := !dmpAlnum(c1), !dmpAlnum(c2)
	space1, space2 := nonAlnum1 && dmpSpace(c1), nonAlnum2 && dmpSpace(c2)
	break1, break2 := space1 && (c1 == '\r' || c1 == '\n'), space2 && (c2 == '\r' || c2 == '\n')
	blank1, blank2 := break1 && dmpBlankLineEnd(a), break2 && dmpBlankLineStart(b)
	switch {
	case blank1 || blank2:
		return 5
	case break1 || break2:
		return 4
	case nonAlnum1 && !space1 && space2:
		return 3
	case space1 || space2:
		return 2
	case nonAlnum1 || nonAlnum2:
		return 1
	}
	return 0
}

// pySplitLines is Python's str.splitlines(): lines split at its line
// boundaries ("\r\n" one), the boundaries left out.
func pySplitLines(s string) []string {
	var out []string
	rs := []rune(s)
	start := 0
	for i := 0; i < len(rs); i++ {
		switch rs[i] {
		case '\n', '\v', '\f', '\x1c', '\x1d', '\x1e', '\x85', '\u2028', '\u2029':
		case '\r':
			if i+1 < len(rs) && rs[i+1] == '\n' {
				out = append(out, string(rs[start:i]))
				i++
				start = i + 1
				continue
			}
		default:
			continue
		}
		out = append(out, string(rs[start:i]))
		start = i + 1
	}
	if start < len(rs) {
		out = append(out, string(rs[start:]))
	}
	return out
}

// pyIsSpace is Python's str.isspace() for a non-empty string.
func pyIsSpace(s string) bool {
	for _, r := range s {
		if !unicode.IsSpace(r) && (r < '\x1c' || r > '\x1f') {
			return false
		}
	}
	return true
}
