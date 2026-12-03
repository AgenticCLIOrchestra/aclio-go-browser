package session

import (
	"reflect"
	"testing"
)

// Sentences are UAX #29's: trailing spaces stay with the sentence before,
// and a full stop before a lower-case word doesn't end one.
func TestSentences(t *testing.T) {
	cases := map[string][]int{
		"":                           {0},
		"One.":                       {0, 4},
		"It was late. Nobody came.":  {0, 13, 25},
		"Wait, e.g. this. Then go!":  {0, 17, 25},
		"Really?! Yes… «Quoted.» Ok": {0, 9, 24, 26}, // "…" ends no sentence; "»" closes one
	}
	for text, want := range cases {
		if got := sentences(text); !reflect.DeepEqual(got, want) {
			t.Errorf("sentences(%q) = %v, want %v", text, got, want)
		}
	}
}

// A paragraph's lines (each but the last wrapped) make one text, a space
// where a line was cut; offsets map back to lines.
func TestSentenceAtAndParaPos(t *testing.T) {
	buf := &vbuf{lines: []vbufLine{
		{segs: []vbufSeg{{text: "Title"}}},
		{segs: []vbufSeg{{text: "First one. Second"}}, wraps: true},
		{segs: []vbufSeg{{text: "goes on. Third."}}},
	}}
	if f, l := paraFirst(buf, 2), paraLast(buf, 1); f != 1 || l != 2 {
		t.Fatalf("paragraph = lines %d to %d", f, l)
	}
	s, e, text := sentenceAt(buf, 1, 12)
	if string(text) != "First one. Second goes on. Third." || s != 11 || e != 27 {
		t.Errorf("sentenceAt = %d, %d in %q", s, e, string(text))
	}
	for off, want := range map[int][2]int{0: {1, 0}, 16: {1, 16}, 18: {2, 0}, 27: {2, 9}} {
		if l, o := paraPos(buf, 1, off); [2]int{l, o} != want {
			t.Errorf("paraPos(%d) = %d, %d, want %v", off, l, o, want)
		}
	}
}

// lineSegs cuts text at both ends of the range and keeps a field whole; a
// cut text starts that much further into its node's text.
func TestLineSegs(t *testing.T) {
	buf := &vbuf{lines: []vbufLine{{segs: []vbufSeg{{text: "It was late. The"}, {text: "station", field: true}, {text: "was empty."}}}}}
	got := lineSegs(buf, 0, 13, 35)
	want := []vbufSeg{{text: "The", at: 13}, {text: "station", field: true}, {text: "was empty."}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("lineSegs(13, 35) = %+v", got)
	}
	got = lineSegs(buf, 0, 0, 13)
	if want := []vbufSeg{{text: "It was late."}}; !reflect.DeepEqual(got, want) {
		t.Errorf("lineSegs(0, 13) = %+v", got)
	}
}
