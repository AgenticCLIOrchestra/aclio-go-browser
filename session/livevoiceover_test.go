package session

import (
	"reflect"
	"slices"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// VoiceOver's rules on hand-built batches; TestE2ELiveRegionRules runs them
// on a page.
func TestVoiceOverLiveSpoken(t *testing.T) {
	str := func(s string) *string { return &s }
	spoken := func(texts ...string) []liveSpoken {
		var out []liveSpoken
		for _, x := range texts {
			out = append(out, liveSpoken{Politeness: "polite", Text: x})
		}
		return out
	}
	t.Run("atomic speaks the region, a text change alone", func(t *testing.T) {
		for _, c := range []struct {
			attrs []string
			want  []liveSpoken
		}{
			{[]string{"role", "status"}, spoken("Page 3 of 5")},
			{[]string{"aria-live", "polite"}, spoken("3")},
			{[]string{"role", "status", "aria-atomic", "false"}, spoken("3")},
		} {
			tb := newTestBatch()
			root := addEl(tb, 0, "DIV", "block", c.attrs...)
			addText(tb, root, "Page ")
			span := addEl(tb, root, "SPAN", "inline")
			three := addText(tb, span, "3")
			addText(tb, root, " of 5")
			tb.b.Records = []liveRecord{{Type: "characterData", Target: three, Old: str("2")}}
			if got, _ := voiceOverLiveSpoken(tb.b, nil); !reflect.DeepEqual(got, c.want) {
				t.Errorf("%v: %+v, want %+v", c.attrs, got, c.want)
			}
		}
	})
	t.Run("identical replacement is silent, removals when relevant", func(t *testing.T) {
		tb := newTestBatch()
		root := addEl(tb, 0, "DIV", "block", "aria-live", "polite", "aria-relevant", "all")
		p := addEl(tb, root, "P", "block")
		addText(tb, p, "Hello")
		old := addEl(tb, 0, "P", "")
		setNode(tb, old, func(n *liveNode) { n.Connected = false })
		addText(tb, old, "Hello")
		tb.b.Records = []liveRecord{{Type: "childList", Target: root, Removed: []int{old}, Added: []int{p}}}
		tb.b.Added = []int{p}
		if got, _ := voiceOverLiveSpoken(tb.b, nil); got != nil {
			t.Errorf("remount: %+v, want nothing", got)
		}
		tb.b.Records[0].Added, tb.b.Added = nil, nil
		setNode(tb, root, func(n *liveNode) { n.Children = nil })
		if got, _ := voiceOverLiveSpoken(tb.b, nil); !reflect.DeepEqual(got, spoken("Hello")) {
			t.Errorf("removal: %+v, want Hello", got)
		}
	})
	t.Run("politeness carried through the merge, for VoiceOver's priority", func(t *testing.T) {
		tb := newTestBatch()
		alert := addEl(tb, 0, "DIV", "block", "role", "alert")
		a := addText(tb, alert, "Saved")
		polite := addEl(tb, 0, "DIV", "block", "aria-live", "polite")
		p := addText(tb, polite, "3 results")
		tb.b.Records = []liveRecord{
			{Type: "characterData", Target: a, Old: str("")},
			{Type: "characterData", Target: p, Old: str("")},
		}
		vo, _ := voiceOverLiveSpoken(tb.b, nil)
		want := []liveSpoken{{Politeness: "assertive", Text: "Saved"}, {Politeness: "polite", Text: "3 results"}}
		if !reflect.DeepEqual(vo, want) {
			t.Fatalf("%+v, want %+v", vo, want)
		}
		// NVDA's alone keeps no politeness of VoiceOver's, and the merge's
		// order is liveMerge's.
		nv := []liveSpoken{{Politeness: "polite", Text: "Saving"}, {Politeness: "assertive", Text: "Saved"}}
		said, pol := liveMergeVO(vo, nv)
		if !reflect.DeepEqual(said, liveMerge(vo, nv)) {
			t.Errorf("merged %+v, want liveMerge's %+v", said, liveMerge(vo, nv))
		}
		if want := []string{"", "assertive", "polite"}; !reflect.DeepEqual(pol, want) {
			t.Errorf("VoiceOver's politeness %q, want %q", pol, want)
		}
	})
	t.Run("busy: remembered, then spoken once when it ends", func(t *testing.T) {
		tb := newTestBatch()
		root := addEl(tb, 0, "DIV", "block", "aria-live", "polite", "aria-busy", "true")
		x := addText(tb, root, "step 1")
		tb.b.Records = []liveRecord{{Type: "characterData", Target: x, Old: str("")}}
		got, busy := voiceOverLiveSpoken(tb.b, nil)
		if got != nil || !reflect.DeepEqual(busy, []int{root}) {
			t.Fatalf("while busy: %+v, busy %v, want nothing and the region remembered", got, busy)
		}
		setNode(tb, root, func(n *liveNode) { n.Attrs["aria-busy"] = "false" })
		tb.b.Records = []liveRecord{{Type: "attributes", Target: root, Attr: "aria-busy", Old: str("true")}}
		got, busy = voiceOverLiveSpoken(tb.b, busy)
		if !reflect.DeepEqual(got, spoken("step 1")) || len(busy) != 0 {
			t.Errorf("when it ends: %+v, busy %v, want step 1 and none left", got, busy)
		}
	})
	t.Run("a region the batch doesn't hold is forgotten", func(t *testing.T) {
		tb := newTestBatch()
		other := addEl(tb, 0, "DIV", "block")
		tb.b.Records = []liveRecord{{Type: "attributes", Target: other, Attr: "aria-busy", Old: str("true")}}
		if got, busy := voiceOverLiveSpoken(tb.b, []int{999}); got != nil || len(busy) != 0 {
			t.Errorf("%+v, busy %v, want nothing", got, busy)
		}
	})
	t.Run("outside the modal dialog", func(t *testing.T) {
		tb := newTestBatch()
		body := addEl(tb, 0, "BODY", "block")
		root := addEl(tb, body, "DIV", "block", "role", "status")
		x := addText(tb, root, "saved")
		dialog := addEl(tb, body, "DIV", "block", "role", "dialog", "aria-modal", "true")
		tb.b.Records = []liveRecord{{Type: "characterData", Target: x, Old: str("")}}
		tb.b.Modal = dialog
		if got, _ := voiceOverLiveSpoken(tb.b, nil); got != nil {
			t.Errorf("outside: %+v, want nothing", got)
		}
		tb.b.Modal = root
		if got, _ := voiceOverLiveSpoken(tb.b, nil); !reflect.DeepEqual(got, spoken("saved")) {
			t.Errorf("inside: %+v, want saved", got)
		}
	})
	t.Run("an alert inserted outside a region", func(t *testing.T) {
		tb := newTestBatch()
		body := addEl(tb, 0, "BODY", "block")
		alert := addEl(tb, body, "DIV", "block", "role", "alert")
		addText(tb, alert, "Failed")
		status := addEl(tb, body, "DIV", "block", "role", "status")
		addText(tb, status, "Already here")
		tb.b.Records = []liveRecord{{Type: "childList", Target: body, Added: []int{alert, status}}}
		tb.b.Added = []int{alert, status}
		want := []liveSpoken{{Politeness: "assertive", Text: "Failed"}} // the status inserted filled is silent
		if got, _ := voiceOverLiveSpoken(tb.b, nil); !reflect.DeepEqual(got, want) {
			t.Errorf("%+v, want %+v", got, want)
		}
	})
	t.Run("web announcements off: NVDA's alone, busy regions kept", func(t *testing.T) {
		tb := newTestBatch()
		alert := addEl(tb, 0, "DIV", "block", "role", "alert")
		a := addText(tb, alert, "Saved")
		busyRoot := addEl(tb, 0, "DIV", "block", "aria-live", "polite", "aria-busy", "true")
		x := addText(tb, busyRoot, "step 1")
		tb.b.Records = []liveRecord{
			{Type: "characterData", Target: a, Old: str("")},
			{Type: "characterData", Target: x, Old: str("")},
		}
		on, onPol, onBusy := liveSaid(tb.b, nil, true)
		off, offPol, offBusy := liveSaid(tb.b, nil, false)
		var nvdaOn []preset.Announcement
		for _, it := range on {
			if it.NVDA {
				nvdaOn = append(nvdaOn, preset.Announcement{Text: it.Text, NVDA: true})
			}
		}
		if len(nvdaOn) == 0 || !reflect.DeepEqual(off, nvdaOn) {
			t.Errorf("off: %+v, want NVDA's items alone %+v", off, nvdaOn)
		}
		for i, p := range offPol {
			if p != "" {
				t.Errorf("off: item %d has VoiceOver's politeness %q", i, p)
			}
		}
		if !slices.Contains(onPol, "assertive") {
			t.Errorf("on: politeness %q, want the alert's", onPol)
		}
		if !reflect.DeepEqual(offBusy, onBusy) || !reflect.DeepEqual(offBusy, []int{busyRoot}) {
			t.Errorf("busy off %v, on %v, want [%d] both", offBusy, onBusy, busyRoot)
		}
	})
}
