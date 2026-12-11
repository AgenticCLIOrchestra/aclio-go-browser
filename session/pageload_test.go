package session

import (
	"reflect"
	"testing"
)

// VoiceOver's load progress, rebuilt from the page's timing: 10% at the
// start, 10% once committed, 10% at DOMContentLoaded, 10% at the first
// contentful paint, up to 50% for the tracked requests done of those
// started (90% at most), 100% once parsed, painted and those done, sampled
// once a second until the load event.
func TestVoLoadProgress(t *testing.T) {
	tm := voLoadTiming{
		Commit: 200, DCL: 400, FCP: 500, End: 3500,
		Reqs: [][3]float64{{0, 300, 1}, {350, 3400, 1}, {350, 1500, 1}, {2500, 2600, 1}, {100, 3000, 0}},
	}
	if got := voLoadProgressAt(tm, 100); got != 10 { // started, its one request pending
		t.Errorf("at 100 ms: %d, want 10", got)
	}
	if got := voLoadProgressAt(tm, 250); got != 20 {
		t.Errorf("at 250 ms: %d, want 20", got)
	}
	if got := voLoadProgressAt(tm, 1000); got != 56 { // 40 + 50 × 1/3 of the tracked requests
		t.Errorf("at 1000 ms: %d, want 56", got)
	}
	if got := voLoadProgressAt(tm, 2000); got != 73 { // 40 + 50 × 2/3
		t.Errorf("at 2000 ms: %d, want 73", got)
	}
	if got := voLoadProgressAt(tm, 3000); got != 73 { // the 3400 request still pending
		t.Errorf("at 3000 ms: %d, want 73", got)
	}
	if got := voLoadProgressSamples(tm); !reflect.DeepEqual(got, []int{56, 73, 73}) {
		t.Errorf("samples %v, want one a second until the load event", got)
	}
	// A load of a second or less is sampled never.
	if got := voLoadProgressSamples(voLoadTiming{Commit: 50, DCL: 100, End: 1000, Reqs: [][3]float64{{0, 60, 1}}}); len(got) != 0 {
		t.Errorf("fast load: samples %v, want none", got)
	}
}

func TestVoLoadProgressDone(t *testing.T) {
	tm := voLoadTiming{
		Commit: 200, DCL: 400, FCP: 500, End: 3500,
		Reqs: [][3]float64{{0, 300, 1}, {350, 3400, 1}, {2500, 2600, 1}, {100, 3000, 0}},
	}
	if got := voLoadProgressAt(tm, 3450); got != 100 { // parsed, painted, tracked requests done
		t.Errorf("done: %d, want 100", got)
	}
	if got := voLoadProgressAt(tm, 450); got != 55 { // not painted yet: 30 + 50 × 1/2
		t.Errorf("at 450 ms: %d, want 55", got)
	}
}
