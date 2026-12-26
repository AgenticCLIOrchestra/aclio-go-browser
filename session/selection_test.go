package session

import (
	"reflect"
	"strings"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// speakSelectionChange words selection changes as NVDA's
// speech.speakSelectionChange does.
func TestSpeakSelectionChange(t *testing.T) {
	text := []rune("Read the terms first.")
	for _, c := range []struct {
		name       string
		old, new   selection
		generalize bool
		want       []string
	}{
		{"nothing selected", selection{3, 3}, selection{5, 5}, false, nil},
		{"one character", selection{0, 0}, selection{0, 1}, false, []string{"R selected"}},
		{"a space is spelled", selection{4, 4}, selection{4, 5}, false, []string{"space selected"}},
		{"extended", selection{0, 1}, selection{0, 5}, false, []string{"ead selected"}},
		{"shrunk", selection{0, 5}, selection{0, 2}, false, []string{"ad unselected"}},
		{"collapsed", selection{0, 5}, selection{5, 5}, false, []string{"Read unselected"}},
		{"backwards", selection{9, 9}, selection{9, 5}, false, []string{"the selected"}},
		{"replaced", selection{0, 4}, selection{9, 14}, false, []string{"terms selected", "Read unselected"}},
		{"crossed over", selection{5, 9}, selection{5, 2}, false, []string{"ad selected", "the unselected"}},
		// generalize: the text changed since the old selection (NVDA's auto
		// select detection after a text change).
		{"generalized, both collapsed", selection{3, 3}, selection{5, 5}, true, nil},
		{"generalized, the whole new selection", selection{0, 1}, selection{0, 5}, true, []string{"Read selected"}},
		{"generalized, a completion", selection{1, 1}, selection{1, 4}, true, []string{"ead selected"}},
		{"generalized, one character", selection{0, 0}, selection{0, 1}, true, []string{"R selected"}},
		{"selection removed", selection{0, 4}, selection{1, 1}, true, []string{"selection removed"}},
		{"selection removed, old past the text", selection{30, 40}, selection{2, 2}, true, []string{"selection removed"}},
		{"selected instead", selection{0, 5}, selection{1, 5}, true, []string{"ead selected instead"}},
		{"selected instead, one character", selection{0, 4}, selection{3, 4}, true, []string{"d selected instead"}},
		{"selected instead, a space", selection{3, 5}, selection{4, 5}, true, []string{"space selected instead"}},
		{"generalized, replaced", selection{0, 4}, selection{9, 14}, true, []string{"terms selected", "terms selected instead"}},
		{"generalized, crossed over", selection{5, 9}, selection{5, 2}, true, []string{"ad selected", "ad selected instead"}},
	} {
		b := &Browser{}
		a := &announcer{nvda: nvdaOf(b)}
		speakSelectionChange(a, text, c.old, c.new, c.generalize)
		if got := preset.NVDASaid(a.said); !reflect.DeepEqual(got, c.want) && !(len(got) == 0 && c.want == nil) {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
}

func TestSelectionWords(t *testing.T) {
	text := []rune("Read the  terms")
	if got := nextWordStart(text, 1); got != 5 {
		t.Errorf("next word from 1 = %d, want 5", got)
	}
	if got := nextWordStart(text, 5); got != 10 {
		t.Errorf("next word from 5 = %d, want 10", got)
	}
	if got := prevWordStart(text, 10); got != 5 {
		t.Errorf("previous word from 10 = %d, want 5", got)
	}
	if got := prevWordStart(text, 3); got != 0 {
		t.Errorf("previous word from 3 = %d, want 0", got)
	}
	// Shift+Control+Arrow in browse mode: NVDA's words, clipped to the
	// buffer's fields, a line's end going on to the next line's start.
	nodes := []cdpAXNode{
		axn("1", "", "RootWebArea", true, "", "2", "3"),
		axn("2", "1", "paragraph", false, "", "21"),
		axn("21", "2", "StaticText", true, "Hello, world."),
		axn("3", "1", "paragraph", false, "", "31", "32"),
		axn("31", "3", "StaticText", true, "Read the"),
		axn("32", "3", "link", false, "e-mail", "33"),
		axn("33", "32", "StaticText", true, "e-mail"),
	}
	for i := range nodes {
		nodes[i].BackendNodeID = i + 1
	}
	buf := vbufFromNodes(nodes, pageDOM{display: map[int]string{2: "block", 4: "block", 6: "inline"}}, nil)
	flat, starts := flatText(buf)
	if string(flat) != "Hello, world.\nRead the e-mail" {
		t.Fatalf("flat text %q", string(flat))
	}
	var forward, back []int
	for p := 0; p < len(flat); {
		p = nextWordPos(wordUnit{}, buf, flat, starts, p)
		forward = append(forward, p)
	}
	for p := len(flat); p > 0; {
		p = prevWordPos(wordUnit{}, buf, flat, starts, p)
		back = append(back, p)
	}
	if want := []int{5, 7, 12, 14, 19, 23, 24, 25, 29}; !reflect.DeepEqual(forward, want) {
		t.Errorf("forward by word: %v, want %v", forward, want)
	}
	if want := []int{25, 24, 23, 19, 14, 12, 7, 5, 0}; !reflect.DeepEqual(back, want) {
		t.Errorf("back by word: %v, want %v", back, want)
	}
	if got := selectionText(nil, nil, []rune("  \n ")); got != "blank" {
		t.Errorf("blank = %q", got)
	}
	if got := selectionText(nil, nil, []rune("Apples\nPears")); got != "Apples Pears" {
		t.Errorf("across lines = %q", got)
	}
	// A single character is spelled, as in any of NVDA's selection messages
	// ("selected", "unselected", "selected instead").
	for in, want := range map[string]string{"a": "a", " ": "space", ",": "comma", "\t": "tab", "\n": "line feed", "\u2003": "\u2003"} {
		if got := selectionText(nil, nil, []rune(in)); got != want {
			t.Errorf("selectionText(%q) = %q, want %q", in, got, want)
		}
	}
}

// From maxSelectionReportingLength characters on, NVDA says how many, not
// counting the line breaks between blocks (which NVDA's text hasn't).
func TestSelectionMessage(t *testing.T) {
	short := []rune(strings.Repeat("a", 511))
	if got := selectionMessage(nil, nil, "%s selected", short); got != string(short)+" selected" {
		t.Errorf("511 characters = %q", got)
	}
	if got := selectionMessage(nil, nil, "%s unselected", []rune(strings.Repeat("a", 300)+"\n"+strings.Repeat("b", 212))); got != "512 characters unselected" {
		t.Errorf("512 characters = %q", got)
	}
	if got := selectionMessage(nil, nil, "%s selected instead", []rune("anada")); got != "anada selected instead" {
		t.Errorf("selected instead = %q", got)
	}
	if got := selectionMessage(nil, nil, "%s selected instead", []rune(strings.Repeat("a", 600))); got != "600 characters selected instead" {
		t.Errorf("600 characters selected instead = %q", got)
	}
	// speech.maxSelectionReportingLength set to 5: from 5 on; 0 is 512.
	set := preset.NVDADefaults()
	set.MaxSelectionReportingLength = 5
	if got := selectionMessage(nil, &set, "%s selected", []rune("abcd")); got != "abcd selected" {
		t.Errorf("4 characters at 5 = %q", got)
	}
	if got := selectionMessage(nil, &set, "%s selected", []rune("abc\nde")); got != "5 characters selected" {
		t.Errorf("5 characters at 5 = %q", got)
	}
	set.MaxSelectionReportingLength = 0
	if got := selectionMessage(nil, &set, "%s selected", short); got != string(short)+" selected" {
		t.Errorf("511 characters at 0 = %q", got)
	}
	// A message window's document (its lines each ended by "\n", see
	// messageDoc): a selection over its lines is said as one, and counted
	// without the line feeds; one character spelled.
	if got := selectionMessage(nil, nil, "%s selected", []rune("Hello world.\nSecond line\n")); got != "Hello world. Second line selected" {
		t.Errorf("two lines = %q", got)
	}
	if got := selectionMessage(nil, &set, "%s unselected", []rune(strings.Repeat("a", 511)+"\n")); got != strings.Repeat("a", 511)+" unselected" {
		t.Errorf("511 characters and a line feed = %q", got)
	}
	if got := selectionMessage(nil, nil, "%s selected", []rune(".")); got != "dot selected" {
		t.Errorf("a dot = %q", got)
	}
}

// Browse mode counts the line breaks that are text in NVDA's buffer (a
// <br>'s "\n", a <pre>'s line feeds: gecko_ia2 keeps them), not the "\n"
// flatText puts between blocks, which add no character to NVDA's text.
func TestSelectionMessageLineBreaks(t *testing.T) {
	nodes := []cdpAXNode{
		axn("1", "", "RootWebArea", true, "", "2", "3", "4", "5"),
		axn("2", "1", "paragraph", false, "", "21", "22", "23"),
		axn("21", "2", "StaticText", true, "One"),
		axn("22", "2", "LineBreak", true, "\n"),
		axn("23", "2", "StaticText", true, "Two"),
		axn("3", "1", "paragraph", false, "", "31"),
		axn("31", "3", "StaticText", true, "Three"),
		axn("4", "1", "generic", false, "", "41"),
		axn("41", "4", "StaticText", true, "Four\nFive"),
		axn("5", "1", "paragraph", false, "", "51"),
		axn("51", "5", "StaticText", true, "Six"),
	}
	display := map[int]string{}
	for i := range nodes {
		nodes[i].BackendNodeID = i + 1
		if n := nodes[i].NodeID; n == "2" || n == "3" || n == "4" || n == "5" {
			display[i+1] = "block"
		}
	}
	buf := vbufFromNodes(nodes, pageDOM{display: display}, nil)
	text, starts := flatText(buf)
	if string(text) != "One\nTwo\nThree\nFour\nFive\nSix" {
		t.Fatalf("flat text = %q", string(text))
	}
	seps := flatSeparators(buf, starts)
	if !reflect.DeepEqual(seps.omit, []int{7, 13, 23}) || len(seps.extra) != 0 {
		t.Errorf("separators = %v, want the block ends 7, 13, 23", seps)
	}
	for _, c := range []struct {
		s, e, want int
	}{
		{0, 7, 7},   // One, the <br>, Two
		{4, 14, 8},  // Two, a block end, Three, a block end
		{14, 23, 9}, // the <pre>'s Four, its line feed, Five
		{0, len(text), len(text) - 3},
		{5, 5, 0},
	} {
		if got := flatLength(seps, c.s, c.e); got != c.want {
			t.Errorf("flatLength(%d, %d) = %d, want %d", c.s, c.e, got, c.want)
		}
	}
	// At 7 characters: One, the <br> and Two are 7; "Two\nThre" across
	// the paragraphs is 8 runes but 7 characters; Three alone is short.
	b := &Browser{}
	a := &announcer{nvda: nvdaOf(b)}
	a.nvda.settings = preset.NVDADefaults()
	a.nvda.settings.MaxSelectionReportingLength = 7
	length := func(s, e int) int { return flatLength(seps, s, e) }
	speakSelectionChangeIn(a, text, length, selection{0, 0}, selection{0, 7}, false)
	speakSelectionChangeIn(a, text, length, selection{4, 4}, selection{4, 12}, false)
	speakSelectionChangeIn(a, text, length, selection{7, 7}, selection{7, 13}, false)
	want := []string{"7 characters selected", "7 characters selected", "Three selected"}
	if got := preset.NVDASaid(a.said); !reflect.DeepEqual(got, want) {
		t.Errorf("speakSelectionChangeIn: %q, want %q", got, want)
	}
	// The same pieces counted as a message window's (selectionMessage):
	// every line feed left out.
	a.said = nil
	speakSelectionChange(a, text, selection{0, 0}, selection{0, 7}, false)
	if got := preset.NVDASaid(a.said); !reflect.DeepEqual(got, []string{"One Two selected"}) {
		t.Errorf("speakSelectionChange: %q", got)
	}
}

// Each <br> of consecutive ones is a line feed in NVDA's buffer, though the
// empty lines between are dropped from ours.
func TestSelectionMessageConsecutiveBreaks(t *testing.T) {
	nodes := []cdpAXNode{
		axn("1", "", "RootWebArea", true, "", "2"),
		axn("2", "1", "paragraph", false, "", "21", "22", "23", "24"),
		axn("21", "2", "StaticText", true, "One"),
		axn("22", "2", "LineBreak", true, "\n"),
		axn("23", "2", "LineBreak", true, "\n"),
		axn("24", "2", "StaticText", true, "Tw"),
	}
	display := map[int]string{}
	for i := range nodes {
		nodes[i].BackendNodeID = i + 1
	}
	display[2] = "block"
	buf := vbufFromNodes(nodes, pageDOM{display: display}, nil)
	text, starts := flatText(buf)
	if string(text) != "One\nTw" {
		t.Fatalf("flat text = %q", string(text))
	}
	seps := flatSeparators(buf, starts)
	if got := flatLength(seps, 0, len(text)); got != 7 {
		t.Errorf("flatLength = %d, want 7 (One, two line feeds, Tw)", got)
	}
}
