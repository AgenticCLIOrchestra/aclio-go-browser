package session

import (
	"reflect"
	"testing"
)

// VoiceOver's load progress, rebuilt from the page's timing: 10% at the
// start, 10% once committed, 20% at DOMContentLoaded, 10% at the first
// contentful paint, up to 50% for the requests done of those started,
// sampled once a second until the load event.
func TestVoLoadProgress(t *testing.T) {
	tm := voLoadTiming{
		Commit: 200, DCL: 400, FCP: 500, End: 3500,
		Reqs: [][2]float64{{0, 300}, {350, 3400}, {350, 1500}, {2500, 2600}},
	}
	if got := voLoadProgressAt(tm, 100); got != 10 { // started, its one request pending
		t.Errorf("at 100 ms: %d, want 10", got)
	}
	if got := voLoadProgressAt(tm, 250); got != 20 {
		t.Errorf("at 250 ms: %d, want 20", got)
	}
	if got := voLoadProgressAt(tm, 1000); got != 66 { // 50 + 50 × 1/3
		t.Errorf("at 1000 ms: %d, want 66", got)
	}
	if got := voLoadProgressAt(tm, 2000); got != 83 { // 50 + 50 × 2/3
		t.Errorf("at 2000 ms: %d, want 83", got)
	}
	if got := voLoadProgressAt(tm, 3000); got != 87 { // 50 + 50 × 3/4
		t.Errorf("at 3000 ms: %d, want 87", got)
	}
	if got := voLoadProgressSamples(tm); !reflect.DeepEqual(got, []int{66, 83, 87}) {
		t.Errorf("samples %v, want one a second until the load event", got)
	}
	// A load of a second or less is sampled never.
	if got := voLoadProgressSamples(voLoadTiming{Commit: 50, DCL: 100, End: 1000, Reqs: [][2]float64{{0, 60}}}); len(got) != 0 {
		t.Errorf("fast load: samples %v, want none", got)
	}
}
