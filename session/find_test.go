package session

import (
	"reflect"
	"testing"
)

// findIn searches as OffsetsTextInfo.find: forwards from one past the
// caret, backwards for the match ending last at or before it, case ignored
// unless asked.
func TestFindIn(t *testing.T) {
	story := []rune("Read the terms; THE end")
	cases := []struct {
		text      string
		caret     int
		reverse   bool
		matchCase bool
		want      int
	}{
		{"the", 0, false, false, 5},
		{"the", 5, false, false, 16}, // not the match at the caret
		{"the", 5, false, true, -1},
		{"THE", 0, false, true, 16},
		{"the", 16, true, false, 5},
		{"the", 7, true, false, -1}, // "the" at 5 ends past 7
		{"the", 8, true, false, 5},
		{"Read", 0, false, false, -1}, // forwards starts past the caret
		{"Read", 4, true, false, 0},
		{"", 0, false, false, -1},
		{"end", 20, false, false, -1},
	}
	for _, c := range cases {
		if got := findIn(story, []rune(c.text), c.caret, c.reverse, c.matchCase); got != c.want {
			t.Errorf("findIn(%q, caret %d, reverse %v, case %v) = %d, want %d", c.text, c.caret, c.reverse, c.matchCase, got, c.want)
		}
	}
}

// The buffer's text runs a block's lines straight on into the next; a
// wrapped line goes on after a space, which belongs to the next line.
func TestStoryText(t *testing.T) {
	buf := &vbuf{lines: []vbufLine{
		{segs: []vbufSeg{{text: "Heading"}}},
		{segs: []vbufSeg{{text: "long"}}, wraps: true},
		{segs: []vbufSeg{{text: "text"}, {text: "here"}}},
	}}
	story, starts := storyText(buf)
	if string(story) != "Headinglong text here" || !reflect.DeepEqual(starts, []int{0, 7, 12}) {
		t.Fatalf("storyText = %q, %v", string(story), starts)
	}
	for at, want := range map[int][2]int{0: {0, 0}, 8: {1, 1}, 11: {2, 0}, 17: {2, 5}} {
		if l, off := storyPos(buf, starts, at); [2]int{l, off} != want {
			t.Errorf("storyPos(%d) = %d, %d, want %v", at, l, off, want)
		}
	}
}

// The history keeps the latest text first, once (case ignored), at most 20.
func TestAddFindHistory(t *testing.T) {
	h := addFindHistory([]string{"b", "A", "c"}, "a")
	if !reflect.DeepEqual(h, []string{"a", "b", "c"}) {
		t.Errorf("history = %q", h)
	}
	for i := range 30 {
		h = addFindHistory(h, string(rune('d'+i)))
	}
	if len(h) != findHistoryMax || h[0] != string(rune('d'+29)) {
		t.Errorf("history = %q", h)
	}
}
