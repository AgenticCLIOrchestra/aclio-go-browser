package session

import (
	"reflect"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/nvdalocale"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// NVDA's calculateInsertedChars: what the new composition string inserted.
func TestIMEInsertedChars(t *testing.T) {
	for _, c := range []struct{ old, new, want string }{
		{"", "に", "に"},
		{"に", "にほ", "ほ"},
		{"にほ", "にほん", "ん"},
		{"にほん", "日本", "日本"},
		{"にほん", "にほん", ""},
		{"abc", "abxc", "x"},
		{"aXa", "aYa", "Y"},
		{"abc", "ac", ""},
		{"abc", "", ""},
		{"ab", "xab", "x"},
		{"aa", "aaa", "a"},
		{"中文", "中国文", "国"},
	} {
		if got := imeInsertedChars(c.old, c.new); got != c.want {
			t.Errorf("imeInsertedChars(%q, %q) = %q, want %q", c.old, c.new, got, c.want)
		}
	}
}

// A candidate's name and description (getFormattedCandidateName,
// getFormattedCandidateDescription), and the list's text
// (visibleCandidateItemsText).
func TestIMECandidateWording(t *testing.T) {
	on, off := preset.NVDADefaults(), preset.NVDADefaults()
	off.AlwaysIncludeShortCharacterDescriptionInCandidateName = false
	cand := func(i int, list ...string) *imeCandidate { return &imeCandidate{strings: list, index: i} }
	ja, err := nvdalocale.Load(
		nvdalocale.Files{Code: "ja", CharacterDescriptions: []byte("日\tニチヨービノ ニチ\tヒ\tジツ\n本\tホンバコノ ホン\n々\t(ノマ)\n"),
			Messages: []byte("msgid \"\"\nmsgstr \"\"\n\nmsgid \"{symbol} as in {description}\"\nmsgstr \"{description}の{symbol}\"\n\nmsgid \"{number} {candidate}\"\nmsgstr \"{number}番 {candidate}\"\n")},
		nvdalocale.Files{Code: "en", Symbols: []byte("symbols:\n&\tand\tsome\n"), CharacterDescriptions: []byte("a\tAlfa\n")},
	)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		label     string
		loc       *nvdalocale.Locale
		set       preset.NVDASettings
		c         *imeCandidate
		name      string
		desc      string
		visible   string
		isVisible bool
	}{
		// English: Latin letters alone have a description.
		{"English a", nil, on, cand(0, "a", "b"), "1 a as in Alfa", "", "1 a as in Alfa, 2 b as in Bravo, ", true},
		{"English a, off", nil, off, cand(0, "a", "b"), "1 a", "Alfa", "1 a, 2 b, ", true},
		{"English 日本", nil, on, cand(1, "日本", "二本"), "2 二, 本", "", "1 日, 本, 2 二, 本, ", true},
		{"English 日本, off", nil, off, cand(1, "日本", "二本"), "2 二本", "", "1 日本, 2 二本, ", true},
		{"one candidate", nil, off, cand(0, "日"), "1 日", "", "", false},
		// Japanese: the first description in the name, the rest in the
		// description; one in parentheses bare.
		{"Japanese 日", ja, on, cand(0, "日", "火"), "1 日 as in ニチヨービノ ニチ", "ヒ, ジツ", "1 日 as in ニチヨービノ ニチ, 2 火, ", true},
		{"Japanese 日, off", ja, off, cand(0, "日"), "1 日", "ニチヨービノ ニチ, ヒ, ジツ", "", false},
		{"Japanese 日本", ja, on, cand(0, "日本"), "1 日 as in ニチヨービノ ニチ, 本 as in ホンバコノ ホン", "", "", false},
		{"Japanese 々", ja, on, cand(0, "々"), "1 ノマ", "", "", false},
		{"Japanese a (English's)", ja, on, cand(0, "a"), "1 a as in Alfa", "", "", false},
	} {
		if got := imeCandidateName(nil, c.loc, c.set, c.c); got != c.name {
			t.Errorf("%s: name %q, want %q", c.label, got, c.name)
		}
		if got := imeCandidateDescription(c.loc, c.set, c.c.strings[c.c.index]); got != c.desc {
			t.Errorf("%s: description %q, want %q", c.label, got, c.desc)
		}
		if got, ok := imeVisibleCandidates(nil, c.loc, c.set, c.c); got != c.visible || ok != c.isVisible {
			t.Errorf("%s: visible %q %v, want %q %v", c.label, got, ok, c.visible, c.isVisible)
		}
	}
	// NVDA's messages in its own language.
	if got, want := imeCandidateName(ja, ja, on, cand(0, "日本")), "1番 ニチヨービノ ニチの日, ホンバコノ ホンの本"; got != want {
		t.Errorf("in Japanese: name %q, want %q", got, want)
	}
}

// NVDA's speech for a composition, step by step, under its settings.
func TestIMENVDASpeech(t *testing.T) {
	step := func(text string, cands ...string) action.CompositionStep {
		s := action.CompositionStep{Text: text, Candidates: cands}
		if len(cands) > 0 {
			s.Selected = 1
		}
		return s
	}
	reading := func(text string) action.CompositionStep { return action.CompositionStep{Text: text, Reading: true} }
	sel := func(s action.CompositionStep, i int) action.CompositionStep { s.Selected = i; return s }
	for _, c := range []struct {
		label  string
		set    func(s *preset.NVDASettings)
		steps  []action.CompositionStep
		result string
		want   []string
	}{
		{"ideographic spaces stripped", nil, []action.CompositionStep{step("\u3000に"), step("\u3000にほ\u3000")}, "\u3000 にほ", []string{"に", "ほ", "にほ"}},
		{"an empty result is the composition's", nil, []action.CompositionStep{step("ab")}, "\u3000", []string{"ab", "ab"}},
		{"echo off: the commit alone", func(s *preset.NVDASettings) {
			s.SpeakTypedCharacters, s.SpeakTypedWords = preset.NVDAEchoOff, preset.NVDAEchoOff
		}, []action.CompositionStep{step("ab"), step("abc")}, "abc", []string{"abc"}},
		{"reading then composition", nil, []action.CompositionStep{reading("n"), reading("ni"), step("に")}, "に", []string{"n", "i", "に", "に"}},
		{"the same candidate again", nil, []action.CompositionStep{step("日本", "日本", "二本"), step("日本", "日本", "二本")}, "日本",
			[]string{"日本", "1 日, 本, 2 二, 本, ", "1 日, 本", "日本"}},
		{"another list", nil, []action.CompositionStep{step("日本", "日本", "二本"), sel(step("二本", "日本", "二本", "荷本"), 2)}, "二本",
			[]string{"日本", "1 日, 本, 2 二, 本, ", "1 日, 本", "1 日, 本, 2 二, 本, 3 荷, 本, ", "2 二, 本", "二本"}},
		{"the list closing", nil, []action.CompositionStep{step("日本", "日本", "二本"), step("日本語")}, "日本語",
			[]string{"日本", "1 日, 本, 2 二, 本, ", "1 日, 本", "語", "日本語"}},
	} {
		a := &announcer{nvda: nvdaOf(&Browser{})}
		a.nvda.settings = preset.NVDADefaults()
		if c.set != nil {
			c.set(&a.nvda.settings)
		}
		m := &imeNVDA{}
		for _, s := range c.steps {
			imeStep(a, m, s)
		}
		imeEnd(a, m, c.result)
		if got := preset.NVDASaid(a.said); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: said %q, want %q", c.label, got, c.want)
		}
	}
}
