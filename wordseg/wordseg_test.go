package wordseg

import (
	"reflect"
	"testing"
)

// words is text cut at bounds (0, ..., len(text)).
func words(text []rune, bounds []int) []string {
	var out []string
	for i := 0; i+1 < len(bounds); i++ {
		out = append(out, string(text[bounds[i]:bounds[i+1]]))
	}
	return out
}

// TestICUWordBounds: the segments ICU 78.3 gives (Intl.Segmenter's word
// granularity in Node 24, whose ICU is 78.3, with its full data).
func TestICUWordBounds(t *testing.T) {
	for _, c := range []struct {
		text string
		want []string
	}{
		{"Hello, world.", []string{"Hello", ",", " ", "world", "."}},
		{"example.com", []string{"example.com"}},
		{"don't e-mail", []string{"don't", " ", "e", "-", "mail"}},
		{"สวัสดีครับ", []string{"สวัสดี", "ครับ"}},
		{"abcสวัสดีครับ", []string{"abcสวัสดี", "ครับ"}},
		{"ภาษาไทยง่ายนิดเดียว", []string{"ภาษา", "ไทย", "ง่าย", "นิด", "เดียว"}},
		{"ສະບາຍດີ ທ່ານສະບາຍດີບໍ່", []string{"ສະບາຍດີ", " ", "ທ່ານ", "ສະບາຍດີ", "ບໍ່"}},
		{"សួស្តីអ្នកទាំងអស់គ្នា", []string{"សួស្តី", "អ្នក", "ទាំងអស់គ្នា"}},
		{"မင်္ဂလာပါ", []string{"မင်္ဂလာ", "ပါ"}},
		{"我们是中国人", []string{"我们", "是", "中国人"}},
		{"日本語のテキストです", []string{"日本語", "の", "テキスト", "です"}},
		{"ｶﾀｶﾅﾃｷｽﾄ", []string{"ｶﾀｶﾅ", "ﾃｷｽﾄ"}},
		{"한국어abc", []string{"한국어", "abc"}},
		{"漢_字", []string{"漢", "_", "字"}},
		{"中华人民共和国成立于1949年。", []string{"中华", "人民", "共和国", "成立", "于", "1949", "年", "。"}},
		{"", nil},
	} {
		text := []rune(c.text)
		if got := words(text, ICUWordBounds(text)); !reflect.DeepEqual(got, c.want) {
			t.Errorf("ICUWordBounds(%q): %q, want %q", c.text, got, c.want)
		}
	}
}

// TestJiebaWordEnds: cppjieba's own tests' cuts (test/unittest's
// MixSegmentTest and JiebaTest, with jieba.dict.utf8, hmm_model.utf8 and
// user.dict.utf8), and the separators' words.
func TestJiebaWordEnds(t *testing.T) {
	for _, c := range []struct {
		text string
		want []string
	}{
		{"我来自北京邮电大学。。。学号123456，用AK47", []string{"我", "来自", "北京邮电大学", "。", "。", "。", "学号", "123456", "，", "用", "AK47"}},
		{"B超 T恤", []string{"B超", " ", "T恤"}},
		{"5G网络速度快", []string{"5G", "网络", "速度", "快"}},
		{"3.5KG重量", []string{"3.5", "KG", "重量"}},
		{"他来到了网易杭研大厦", []string{"他", "来到", "了", "网易", "杭研", "大厦"}},
		{"马克思主义和习总书记新时代中国特色社会主义", []string{"马克思主义", "和", "习总书记", "新", "时代", "中国", "特色", "社会主义"}},
		{"让我去了解一下", []string{"让", "我", "去", "了解", "一下"}},
		{"男默女泪", []string{"男默", "女泪"}},
		{"Hello, world.", []string{"Hello", ",", " ", "world", "."}},
		{"", nil},
	} {
		text := []rune(c.text)
		ends := JiebaWordEnds(text)
		if got := words(text, append([]int{0}, ends...)); !reflect.DeepEqual(got, c.want) {
			t.Errorf("JiebaWordEnds(%q): %q, want %q", c.text, got, c.want)
		}
	}
}
