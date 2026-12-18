package wordseg

import (
	"math"
	"sort"
	"strconv"
	"strings"
	"sync"
	"unicode/utf8"
)

// JiebaWordEnds is the ends of the words cppjieba cuts text into, in runes,
// as NVDA's Chinese word segmenter has them (nvdaHelper/cppjieba:
// JiebaSegmenter::Cut with HMM on, its MixSegment, over NVDA's
// jieba.dict.utf8, user.dict.utf8 and hmm_model.utf8; cppjieba at the
// commit NVDA's include/cppjieba has). The text is cut at the separators
// (space, tab, line feed, "，" and "。", each a word); each piece is
// segmented by the dictionary's most probable path (MPSegment), and each
// run of single characters that path leaves is cut again by the hidden
// Markov model (HMMSegment), where ASCII letters with digits, and digits
// with letters, are a word, as is each other ASCII character. Every
// character is in a word: a space is a word of its own. Empty text has
// none.
func JiebaWordEnds(text []rune) []int {
	j := jieba()
	var ends []int
	add := func(e int) { ends = append(ends, e) }
	for start := 0; start < len(text); {
		// PreFilter: a separator is a range of its own.
		end := start + 1
		if !isJiebaSeparator(text[start]) {
			for end < len(text) && !isJiebaSeparator(text[end]) {
				end++
			}
		}
		j.mixCut(text, start, end, add)
		start = end
	}
	return ends
}

// isJiebaSeparator is SegmentBase's SPECIAL_SEPARATORS.
func isJiebaSeparator(r rune) bool {
	return r == ' ' || r == '\t' || r == '\n' || r == '，' || r == '。'
}

// minDouble is cppjieba's MIN_DOUBLE.
const minDouble = -3.14e+100

// jiebaSegmenter is cppjieba's DictTrie and HMMModel as NVDA loads them.
type jiebaSegmenter struct {
	dict       *wordList
	minWeight  float64
	userSingle map[rune]bool // the user dictionary's one-character words
	startProb  [4]float64
	transProb  [4][4]float64
	emitProb   [4]map[rune]float64
}

// The HMM's states (HMMModel).
const (
	hmmB = iota
	hmmE
	hmmM
	hmmS
)

var jieba = sync.OnceValue(loadJieba)

// loadJieba is DictTrie and HMMModel's loading: jieba.dict.utf8's
// frequencies made log probabilities over their sum, the user
// dictionary's words after them (a frequency's alike, the others the
// median weight), and the model's start, transition and emission
// probabilities.
func loadJieba() *jiebaSegmenter {
	var ws []string
	var vals []float64
	lines(readDict("jieba.dict.utf8.gz"), func(line string) {
		w, f, _ := strings.Cut(line, " ")
		v, _ := strconv.ParseFloat(f, 64)
		ws = append(ws, w)
		vals = append(vals, v)
	})
	sum := 0.0
	for _, v := range vals {
		sum += v
	}
	for i, v := range vals {
		vals[i] = math.Log(v / sum)
	}
	sorted := slicesSorted(vals)
	j := &jiebaSegmenter{minWeight: sorted[0], userSingle: map[rune]bool{}}
	median := sorted[len(sorted)/2]
	lines(readDict("user.dict.utf8"), func(line string) {
		f := strings.Split(line, " ")
		w := median
		if len(f) == 3 {
			n, _ := strconv.Atoi(f[1])
			w = math.Log(float64(n) / sum)
		}
		ws = append(ws, f[0])
		vals = append(vals, w)
		if utf8.RuneCountInString(f[0]) == 1 {
			r, _ := utf8.DecodeRuneInString(f[0])
			j.userSingle[r] = true
		}
	})
	j.dict = newWordList(ws, vals)

	var rows []string
	lines(readDict("hmm_model.utf8.gz"), func(line string) {
		if line = strings.TrimSpace(line); line != "" && !strings.HasPrefix(line, "#") {
			rows = append(rows, line)
		}
	})
	for k, f := range strings.Split(rows[0], " ") {
		j.startProb[k], _ = strconv.ParseFloat(f, 64)
	}
	for i := range 4 {
		for k, f := range strings.Split(rows[1+i], " ") {
			j.transProb[i][k], _ = strconv.ParseFloat(f, 64)
		}
	}
	for i := range 4 {
		j.emitProb[i] = map[rune]float64{}
		for _, kv := range strings.Split(rows[5+i], ",") {
			k, v, _ := strings.Cut(kv, ":")
			r, _ := utf8.DecodeRuneInString(k)
			j.emitProb[i][r], _ = strconv.ParseFloat(v, 64)
		}
	}
	return j
}

func slicesSorted(v []float64) []float64 {
	s := append([]float64(nil), v...)
	sort.Float64s(s)
	return s
}

// mixCut is MixSegment::Cut over text[start:end], adding each word's end.
func (j *jiebaSegmenter) mixCut(text []rune, start, end int, add func(int)) {
	words := j.mpCut(text, start, end) // each word's [left, right], inclusive
	for i := 0; i < len(words); i++ {
		w := words[i]
		if w[0] != w[1] || j.userSingle[text[w[0]]] {
			add(w[1] + 1)
			continue
		}
		k := i
		for k < len(words) && words[k][0] == words[k][1] && !j.userSingle[text[words[k][0]]] {
			k++
		}
		j.hmmCut(text, w[0], words[k-1][0]+1, add)
		i = k - 1
	}
}

// mpCut is MPSegment::Cut: the dictionary's DAG over text[start:end] (each
// character's word ends, a character no word starts with a word of the
// least weight), its most probable path, as words [left, right].
func (j *jiebaSegmenter) mpCut(text []rune, start, end int) [][2]int {
	n := end - start
	type next struct {
		end    int // inclusive, from start
		weight float64
		word   bool
	}
	dags := make([][]next, n)
	for i := range n {
		lo, hi := 0, len(j.dict.words)
		var p []byte
		for k := i; k < n; k++ {
			p = utf8.AppendRune(p, text[start+k])
			var word bool
			lo, hi, word = j.dict.node(lo, hi, string(p))
			if k == i && (lo == hi || !word) {
				dags[i] = append(dags[i], next{end: i})
			}
			if lo == hi {
				break
			}
			if word {
				dags[i] = append(dags[i], next{end: k, weight: j.dict.vals[lo], word: true})
			}
		}
		if len(dags[i]) == 0 {
			dags[i] = append(dags[i], next{end: i})
		}
	}
	// CalcDP, from the end.
	weight := make([]float64, n)
	pick := make([]int, n) // the word's end, -1 for a single character
	for i := n - 1; i >= 0; i-- {
		weight[i], pick[i] = minDouble, -1
		for _, x := range dags[i] {
			v := 0.0
			if x.end+1 < n {
				v += weight[x.end+1]
			}
			if x.word {
				v += x.weight
			} else {
				v += j.minWeight
			}
			if v > weight[i] {
				weight[i] = v
				pick[i] = -1
				if x.word {
					pick[i] = x.end
				}
			}
		}
	}
	var words [][2]int
	for i := 0; i < n; {
		e := i
		if pick[i] >= 0 {
			e = pick[i]
		}
		words = append(words, [2]int{start + i, start + e})
		i = e + 1
	}
	return words
}

// hmmCut is HMMSegment::Cut over text[start:end].
func (j *jiebaSegmenter) hmmCut(text []rune, start, end int, add func(int)) {
	left, right := start, start
	for right != end {
		if text[right] >= 0x80 {
			right++
			continue
		}
		if left != right {
			j.viterbiCut(text, left, right, add)
		}
		left = right
		right = sequentialLetterRule(text, left, end)
		if right == left {
			right = numbersRule(text, left, end)
		}
		if right == left {
			right++
		}
		add(right)
		left = right
	}
	if left != right {
		j.viterbiCut(text, left, right, add)
	}
}

func isASCIILetter(r rune) bool { return 'a' <= r && r <= 'z' || 'A' <= r && r <= 'Z' }
func isASCIIDigit(r rune) bool  { return '0' <= r && r <= '9' }

// decimalTail is the rules' ".digits" after a word: where it ends.
func decimalTail(text []rune, i, end int) int {
	if i != end && text[i] == '.' && i+1 != end && isASCIIDigit(text[i+1]) {
		i++
		for i != end && isASCIIDigit(text[i]) {
			i++
		}
	}
	return i
}

// sequentialLetterRule is HMMSegment's: a letter, then letters and digits.
func sequentialLetterRule(text []rune, i, end int) int {
	if !isASCIILetter(text[i]) {
		return i
	}
	i++
	for i != end && (isASCIILetter(text[i]) || isASCIIDigit(text[i])) {
		i++
	}
	return decimalTail(text, i, end)
}

// numbersRule is HMMSegment's: a digit, then digits and letters.
func numbersRule(text []rune, i, end int) int {
	if !isASCIIDigit(text[i]) {
		return i
	}
	i++
	for i != end && (isASCIIDigit(text[i]) || isASCIILetter(text[i])) {
		i++
	}
	return decimalTail(text, i, end)
}

// viterbiCut is HMMSegment::InternalCut: the model's most likely states
// for text[start:end], a word ending at each E and S.
func (j *jiebaSegmenter) viterbiCut(text []rune, start, end int, add func(int)) {
	x := end - start
	emit := func(y int, r rune) float64 {
		if v, ok := j.emitProb[y][r]; ok {
			return v
		}
		return minDouble
	}
	weight := make([][4]float64, x)
	path := make([][4]int, x)
	for y := range 4 {
		weight[0][y] = j.startProb[y] + emit(y, text[start])
		path[0][y] = -1
	}
	for i := 1; i < x; i++ {
		for y := range 4 {
			weight[i][y], path[i][y] = minDouble, hmmE
			e := emit(y, text[start+i])
			for py := range 4 {
				if t := weight[i-1][py] + j.transProb[py][y] + e; t > weight[i][y] {
					weight[i][y], path[i][y] = t, py
				}
			}
		}
	}
	stat := hmmS
	if weight[x-1][hmmE] >= weight[x-1][hmmS] {
		stat = hmmE
	}
	status := make([]int, x)
	for i := x - 1; i >= 0; i-- {
		status[i] = stat
		stat = path[i][stat]
	}
	for i, s := range status {
		if s%2 == 1 { // E or S
			add(start + i + 1)
		}
	}
}
