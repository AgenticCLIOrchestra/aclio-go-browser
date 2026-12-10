package session

import (
	"reflect"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/preset"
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
	// doFindText: the text and its case are kept either way; the history
	// grows only while findHistory is on, and keeps what it has while off.
	st := &nvdaState{settings: preset.NVDADefaults()}
	rememberFind(st, "one", false)
	preset.SetNVDAFindHistory(&st.settings, preset.NVDABoolFlagDisabled)
	rememberFind(st, "two", true)
	if st.findText != "two" || !st.findCase || !reflect.DeepEqual(st.findHistory, []string{"one"}) {
		t.Errorf("history off: last %q (case %v), history %q; want two, true, [one]", st.findText, st.findCase, st.findHistory)
	}
	preset.SetNVDAFindHistory(&st.settings, preset.NVDABoolFlagEnabled)
	rememberFind(st, "three", false)
	if !reflect.DeepEqual(st.findHistory, []string{"three", "one"}) {
		t.Errorf("history back on: %q, want [three one]", st.findHistory)
	}
}

// The Find dialog's field: an edit in a combo box while findHistory is on
// (the default), a plain edit with no history while it is off, pre-filled
// with the text searched for last either way.
func TestFindFieldHistorySetting(t *testing.T) {
	for _, on := range []bool{true, false} {
		st := &nvdaState{settings: preset.NVDADefaults(), findText: "one", findHistory: []string{"one", "two"}}
		if !on {
			preset.SetNVDAFindHistory(&st.settings, preset.NVDABoolFlagDisabled)
		}
		a := &announcer{nvda: st}
		openFind(a, false)
		d := st.find
		fe := findElement(nil, d)
		combo := len(fe.Context) == 2 && fe.Context[1].Role == "combobox"
		if d.combo != on || combo != on || string(d.text) != "one" || !d.selected {
			t.Errorf("history %v: combo %v (context %v), text %q selected %v", on, d.combo, fe.Context, string(d.text), d.selected)
		}
		findFieldKey(a, d, parseKey("ArrowDown"))
		if want := map[bool]string{true: "two", false: "one"}[on]; string(d.text) != want {
			t.Errorf("history %v: ArrowDown shows %q, want %q", on, string(d.text), want)
		}
	}
}

// In the plain edit (history off), ArrowDown speaks the field's line: its
// text, or "blank" when the field is empty.
func TestFindPlainEditArrowSpeech(t *testing.T) {
	for _, tc := range []struct{ text, want string }{{"one", "one"}, {"", "blank"}} {
		st := &nvdaState{settings: preset.NVDADefaults(), findText: tc.text}
		preset.SetNVDAFindHistory(&st.settings, preset.NVDABoolFlagDisabled)
		a := &announcer{nvda: st}
		openFind(a, false)
		a.said = nil
		findFieldKey(a, st.find, parseKey("ArrowDown"))
		if len(a.said) != 1 || a.said[0].Text != tc.want {
			t.Errorf("text %q: said %v, want %q", tc.text, a.said, tc.want)
		}
	}
}
