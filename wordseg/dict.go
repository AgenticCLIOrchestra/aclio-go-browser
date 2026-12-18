package wordseg

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"embed"
	"io"
	"sort"
	"strconv"
	"strings"
	"sync"
	"unicode/utf8"
)

// The dictionaries, as dict/README.md says where they come from: ICU's
// break iterator dictionaries (one word a line, cjdict's with its cost after
// a tab) and cppjieba's (a word and its frequency a line, and its HMM
// model).
//
//go:embed dict/*.gz dict/user.dict.utf8
var dictFiles embed.FS

// readDict is dict/name, gunzipped when it ends in .gz.
func readDict(name string) []byte {
	b, err := dictFiles.ReadFile("dict/" + name)
	if err != nil {
		panic("wordseg: " + err.Error())
	}
	if !strings.HasSuffix(name, ".gz") {
		return b
	}
	z, err := gzip.NewReader(bytes.NewReader(b))
	if err != nil {
		panic("wordseg: " + name + ": " + err.Error())
	}
	out, err := io.ReadAll(z)
	if err != nil {
		panic("wordseg: " + name + ": " + err.Error())
	}
	return out
}

// lines calls f with each line of b that isn't empty.
func lines(b []byte, f func(line string)) {
	sc := bufio.NewScanner(bytes.NewReader(b))
	sc.Buffer(make([]byte, 0, 1<<16), 1<<20)
	for sc.Scan() {
		if line := sc.Text(); line != "" {
			f(line)
		}
	}
}

// wordList is a dictionary as a trie walks it: its words sorted (by their
// UTF-8 bytes, which is by code point), each word's value beside it. A run
// of the words sharing a prefix is a trie node; the word equal to the
// prefix, the node's value.
type wordList struct {
	words []string
	vals  []float64
}

// newWordList is the words of ws with their values, a later one replacing
// an earlier one with the same word (as a trie built from them in order
// has it).
func newWordList(ws []string, vals []float64) *wordList {
	idx := make([]int, len(ws))
	for i := range idx {
		idx[i] = i
	}
	sort.SliceStable(idx, func(a, b int) bool { return ws[idx[a]] < ws[idx[b]] })
	d := &wordList{}
	for _, i := range idx {
		if n := len(d.words); n > 0 && d.words[n-1] == ws[i] {
			d.vals[n-1] = vals[i]
			continue
		}
		d.words = append(d.words, ws[i])
		d.vals = append(d.vals, vals[i])
	}
	return d
}

// node narrows [lo, hi), the words starting with a prefix, to those
// starting with p (that prefix and one more character): their range, and
// whether p is a word itself (the first of them).
func (d *wordList) node(lo, hi int, p string) (int, int, bool) {
	lo += sort.SearchStrings(d.words[lo:hi], p)
	n := sort.Search(hi-lo, func(k int) bool { return !strings.HasPrefix(d.words[lo+k], p) })
	return lo, lo + n, n > 0 && d.words[lo] == p
}

// icuDict is one of ICU's break iterator dictionaries: its words, and how
// its trie takes a character (key, the BytesTrie's transform; nil for a
// UCharsTrie's UTF-16 unit, which a supplementary character never
// matches).
type icuDict struct {
	*wordList
	key func(rune) (rune, bool)
}

// offsetKey is the transform ICU's data build gives a BytesTrie dictionary
// (BytesDictionaryMatcher::transform with offset-base): base..base+0xFD
// are bytes 0..0xFD, U+200C and U+200D 0xFE and 0xFF, anything else
// U_SENTINEL, which BytesTrie::next takes as 0xFF.
func offsetKey(base rune) func(rune) (rune, bool) {
	return func(c rune) (rune, bool) {
		switch {
		case c == 0x200C:
			return base + 0xFE, true
		case c == 0x200D, c < base || c > base+0xFD:
			return base + 0xFF, true
		}
		return c, true
	}
}

// uniKey is a UCharsTrie's: UCharsTrie::first and next take a UTF-16 unit,
// so a supplementary character matches nothing.
func uniKey(c rune) (rune, bool) { return c, c <= 0xFFFF }

// loadICUDict reads dictionary name: a word a line, with costs a word,
// a tab and its cost.
func loadICUDict(name string, costs bool, key func(rune) (rune, bool), keyOf func(rune) rune) *icuDict {
	var ws []string
	var vals []float64
	lines(readDict(name), func(line string) {
		w, v := line, 0.0
		if costs {
			var c string
			w, c, _ = strings.Cut(line, "\t")
			n, _ := strconv.Atoi(strings.TrimSpace(c))
			v = float64(n)
		}
		if keyOf != nil {
			rs := []rune(w)
			for i, r := range rs {
				rs[i] = keyOf(r)
			}
			w = string(rs)
		}
		ws = append(ws, w)
		vals = append(vals, v)
	})
	return &icuDict{wordList: newWordList(ws, vals), key: key}
}

// matches is DictionaryMatcher::matches at text[start:]: the words of the
// dictionary the text there starts with, shortest first, at most limit of
// them, their lengths in code points in lens and their values in vals (if
// not nil), walking at most maxLength UTF-16 units; and prefix, the code
// points the trie walked (the one it found no match for among them).
func (d *icuDict) matches(text []rune, start, maxLength, limit int, lens []int, vals []int) (count, prefix int) {
	lo, hi := 0, len(d.words)
	var p []byte
	units := 0
	for i := start; i < len(text); i++ {
		c := text[i]
		units += utf16Len(c)
		prefix++
		k, ok := d.key(c)
		if !ok {
			break
		}
		p = utf8.AppendRune(p, k)
		var word bool
		lo, hi, word = d.node(lo, hi, string(p))
		if lo == hi {
			break // USTRINGTRIE_NO_MATCH
		}
		if word {
			if count < limit {
				lens[count] = prefix
				if vals != nil {
					vals[count] = int(d.vals[lo])
				}
				count++
			}
			if hi == lo+1 {
				break // USTRINGTRIE_FINAL_VALUE: no longer word
			}
		}
		if units >= maxLength {
			break
		}
	}
	return count, prefix
}

func utf16Len(c rune) int {
	if c > 0xFFFF {
		return 2
	}
	return 1
}

// The dictionaries ICU's data has for its break engines (brkitr/dictionaries,
// built with gendict: the Southeast Asian ones as BytesTries with an
// offset transform, cjdict as a UCharsTrie with values), each loaded the
// first time it is needed.
var (
	thaiDict, laoDict, burmeseDict, khmerDict, cjDict func() *icuDict
)

func init() {
	sea := func(name string, base rune) func() *icuDict {
		key := offsetKey(base)
		return sync.OnceValue(func() *icuDict {
			// The words' characters are stored as the trie takes them, so a
			// character outside the offset range (none in the data) is
			// U+200D's byte, as BytesTrie::next has it.
			return loadICUDict(name, false, key, func(r rune) rune { k, _ := key(r); return k })
		})
	}
	thaiDict = sea("thaidict.txt.gz", 0x0E00)
	laoDict = sea("laodict.txt.gz", 0x0E80)
	burmeseDict = sea("burmesedict.txt.gz", 0x1000)
	khmerDict = sea("khmerdict.txt.gz", 0x1780)
	cjDict = sync.OnceValue(func() *icuDict { return loadICUDict("cjdict.txt.gz", true, uniKey, nil) })
}
