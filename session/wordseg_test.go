package session

import (
	"reflect"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// nvdaWords is text cut into NVDA's words under u, from its start.
func nvdaWords(t *testing.T, u wordUnit, s string) []string {
	t.Helper()
	text := []rune(s)
	var out []string
	for off := 0; off < len(text); {
		st, e := nvdaWordOffsets(u, text, off)
		if st > off || e <= off {
			t.Fatalf("%q: word at %d is [%d, %d)", s, off, st, e)
		}
		out = append(out, string(text[st:e]))
		off = e
	}
	return out
}

// NVDA's words, as icu.calculateWordOffsets finds them: ICU's segments
// (UAX #29's, dictionary words for Thai and the others, ideographs and
// kana), spaces kept with the word before.
func TestNVDAWordOffsets(t *testing.T) {
	words := func(s string) []string {
		text := []rune(s)
		var out []string
		for off := 0; off < len(text); {
			st, e := nvdaWordOffsets(wordUnit{}, text, off)
			if st > off || e <= off {
				t.Fatalf("%q: word at %d is [%d, %d)", s, off, st, e)
			}
			out = append(out, string(text[st:e]))
			off = e
		}
		return out
	}
	for _, c := range []struct {
		text string
		want []string
	}{
		{"Hello, world.", []string{"Hello", ", ", "world", "."}},
		{"e-mail", []string{"e", "-", "mail"}},
		{"don't stop", []string{"don't ", "stop"}},
		{"see example.com now", []string{"see ", "example.com ", "now"}},
		{"3.5 kg", []string{"3.5 ", "kg"}},
		{"Read the  terms", []string{"Read ", "the  ", "terms"}},
		{"  lead", []string{"  ", "lead"}},
		{"a\tb", []string{"a\t", "b"}},
		{"no break", []string{"no ", "break"}}, // a no-break space breaks words as a space
		{"(a)", []string{"(", "a", ")"}},
		{"foo...bar", []string{"foo", ".", ".", ".", "bar"}},
		{"สวัสดีครับ คุณ", []string{"สวัสดี", "ครับ ", "คุณ"}},
		{"ภาษาไทยง่ายนิดเดียว", []string{"ภาษา", "ไทย", "ง่าย", "นิด", "เดียว"}},
		{"ສະບາຍດີ ທ່ານ", []string{"ສະບາຍດີ ", "ທ່ານ"}},
		{"សួស្តីអ្នក", []string{"សួស្តី", "អ្នក"}},
		{"မင်္ဂလာပါ", []string{"မင်္ဂလာ", "ပါ"}},
		{"我们是中国人。", []string{"我们", "是", "中国人", "。"}},
		{"日本語のテキスト", []string{"日本語", "の", "テキスト"}},
	} {
		if got := words(c.text); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%q: words %q, want %q", c.text, got, c.want)
		}
	}
	text := []rune("Hello world")
	for _, c := range []struct{ off, s, e int }{
		{0, 0, 6}, {3, 0, 6}, {5, 0, 6}, // on the space: the word before
		{6, 6, 11}, {11, 11, 12}, {20, 20, 21}, // past the end: (off, off+1)
	} {
		if s, e := nvdaWordOffsets(wordUnit{}, text, c.off); s != c.s || e != c.e {
			t.Errorf("word at %d = [%d, %d), want [%d, %d)", c.off, s, e, c.s, c.e)
		}
	}
	if s, e := nvdaWordIn(wordUnit{}, []rune("Visit example now"), 6, 14, 6); s != 6 || e != 14 {
		t.Errorf("clipped to its field: [%d, %d)", s, e)
	}
}

// The Word Segmentation Standard picks the strategy (WordSegmenter's
// _chooseStrategy): cppjieba's words, once it is loaded, for Chinese text
// under Automatic and for any under Chinese; ICU's otherwise, Uniscribe's
// being ICU's here.
func TestNVDAWordSegmentationStandard(t *testing.T) {
	icu := []string{"我们", "是", "中国人", "。"}
	jieba := []string{"我们", "是", "中国", "人", "。"}
	for _, c := range []struct {
		name string
		u    wordUnit
		text string
		want []string
	}{
		{"Automatic, cppjieba not loaded", wordUnit{}, "我们是中国人。", icu},
		{"Chinese, cppjieba not loaded", wordUnit{seg: wordSegChinese}, "我们是中国人。", icu},
		{"Automatic", wordUnit{jieba: true}, "我们是中国人。", jieba},
		{"Chinese", wordUnit{seg: wordSegChinese, jieba: true}, "我们是中国人。", jieba},
		{"Unicode (ICU)", wordUnit{seg: wordSegICU, jieba: true}, "我们是中国人。", icu},
		{"Legacy (Uniscribe)", wordUnit{seg: wordSegUniscribe, jieba: true}, "我们是中国人。", icu},
		// Kana: Japanese, ICU's under Automatic.
		{"Automatic, kana", wordUnit{jieba: true}, "日本語のテキスト", []string{"日本語", "の", "テキスト"}},
		// No ideograph: ICU's under Automatic; cppjieba's under Chinese,
		// a space a word of its own.
		{"Automatic, English", wordUnit{jieba: true}, "Hello, world.", []string{"Hello", ", ", "world", "."}},
		{"Chinese, English", wordUnit{seg: wordSegChinese, jieba: true}, "Hello, world.", []string{"Hello", ",", " ", "world", "."}},
		// cppjieba has no Thai: a character a word.
		{"Chinese, Thai", wordUnit{seg: wordSegChinese, jieba: true}, "สวัสดี", []string{"ส", "ว", "ั", "ส", "ด", "ี"}},
	} {
		if got := nvdaWords(t, c.u, c.text); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: %q is %q, want %q", c.name, c.text, got, c.want)
		}
	}
	st := &nvdaState{settings: preset.NVDADefaults()}
	for v, want := range []nvdaWordSeg{wordSegAuto, wordSegAuto, wordSegChinese, wordSegICU, wordSegUniscribe} {
		preset.SetNVDAInert(&st.settings, preset.NVDAWordSegmentationStandard, v)
		if got := wordUnitOf(st); got.seg != want || got.jieba {
			t.Errorf("standard %d: %+v, want %v without cppjieba", v, got, want)
		}
	}
	if u := wordUnitOf(nil); u != (wordUnit{}) {
		t.Errorf("no state: %+v", u)
	}
	if u := winWordUnit(&nvdaState{settings: st.settings, jiebaLoaded: true}, true); u.seg != wordSegICU {
		t.Errorf("a window's edit field: %+v, want ICU's", u)
	}
}

// One character, stripped, is spelled; a single space too.
func TestWordSpelledAt(t *testing.T) {
	text := []rune("Hello, world. a  ")
	for _, c := range []struct {
		s, e, at int
		ok       bool
	}{
		{0, 5, 0, false}, {5, 7, 5, true}, {12, 14, 12, true}, {14, 17, 14, true}, {15, 17, 0, false}, {16, 17, 16, true},
	} {
		if at, ok := wordSpelledAt(text, c.s, c.e); ok != c.ok || ok && at != c.at {
			t.Errorf("[%d, %d): %d %v, want %d %v", c.s, c.e, at, ok, c.at, c.ok)
		}
	}
}

// Chromium's IA2 word in a field: a word start to the next, a punctuation
// run a word of its own, spaces with the word before.
func TestChromeWordAt(t *testing.T) {
	text := []rune("Hello, world. e-mail (a)\nnext")
	for _, c := range []struct {
		caret int
		want  string
	}{
		{0, "Hello"}, {5, ", "}, {6, ", "}, {7, "world"}, {11, "world"}, {12, ". "}, {13, ". "},
		{14, "e"}, {15, "-"}, {16, "mail "}, {21, "("}, {22, "a"}, {23, ")"}, {24, "\n"}, {25, "next"},
	} {
		s, e := chromeWordAt(text, c.caret)
		if got := string(text[s:e]); got != c.want {
			t.Errorf("word at %d = %q, want %q", c.caret, got, c.want)
		}
	}
	// ICU's dictionary words (ax_text_utils_unittest.cc's
	// ComputeBlinkCompatibleWordBoundaries cases).
	for _, c := range []struct {
		text  string
		caret int
		want  string
	}{
		{"ภาษาไทย", 0, "ภาษา"}, {"ภาษาไทย", 5, "ไทย"}, {"中国", 1, "中国"},
		{"สวัสดีครับ", 7, "ครับ"}, {"我们是中国人", 3, "中国人"},
	} {
		text := []rune(c.text)
		s, e := chromeWordAt(text, c.caret)
		if got := string(text[s:e]); got != c.want {
			t.Errorf("%q: word at %d = %q, want %q", c.text, c.caret, got, c.want)
		}
	}
	if s, e := chromeWordAt([]rune("(a"), 0); string([]rune("(a")[s:e]) != "(" {
		t.Errorf("before the line's first word: [%d, %d)", s, e)
	}
}

// NVDA loads cppjieba at start (SetNVDASettings, SetNVDALocale: Chinese
// standard or language) and on NVDA+Control+R, not only when the panel saves.
func TestJiebaLoadedAtStartAndReset(t *testing.T) {
	chinese := preset.NVDADefaults()
	preset.SetNVDAInert(&chinese, preset.NVDAWordSegmentationStandard, wordSegStandardChinese)

	b := &Browser{}
	SetNVDASettings(b, &chinese)
	if !b.nvda.jiebaLoaded {
		t.Error("a start with the Chinese standard didn't load cppjieba")
	}

	b = &Browser{}
	SetNVDASettings(b, nil)
	if b.nvda.jiebaLoaded {
		t.Error("NVDA's defaults loaded cppjieba")
	}

	zh := preset.NVDADefaults()
	for i, l := range nvdaLanguages {
		if l.lc == "zh_CN" {
			preset.SetNVDAInert(&zh, preset.NVDALanguage, i+1)
		}
	}
	b = &Browser{}
	SetNVDASettings(b, &zh)
	if !b.nvda.jiebaLoaded {
		t.Error("a start with a Chinese language didn't load cppjieba")
	}

	// NVDA+Control+R back to a saved Chinese configuration.
	b = &Browser{}
	st := nvdaOf(b)
	savedConfig(st).settings = chinese
	resetConfig(st, false)
	if !st.jiebaLoaded {
		t.Error("NVDA+Control+R to a saved Chinese configuration didn't load cppjieba")
	}
	resetConfig(st, true)
	if !st.jiebaLoaded {
		t.Error("cppjieba unloaded")
	}
}

// Object review of a Chrome object takes ICU's words whatever the setting;
// document review follows it.
func TestReviewWordUnit(t *testing.T) {
	st := &nvdaState{settings: preset.NVDADefaults(), jiebaLoaded: true}
	preset.SetNVDAInert(&st.settings, preset.NVDAWordSegmentationStandard, wordSegStandardChinese)
	if u := reviewWordUnit(st); u != (wordUnit{seg: wordSegICU}) {
		t.Errorf("object review: %+v", u)
	}
	st.reviewMode = reviewDocument
	if u := reviewWordUnit(st); u != (wordUnit{seg: wordSegChinese, jieba: true}) {
		t.Errorf("document review: %+v", u)
	}
}
