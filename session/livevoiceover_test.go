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
		on, onPol, _, onBusy := liveSaid(tb.b, nil, true, nil)
		off, offPol, offAlert, offBusy := liveSaid(tb.b, nil, false, nil)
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
		if slices.Contains(offAlert, true) || len(offAlert) != len(off) {
			t.Errorf("off: alert earcons %v, want none for %d items", offAlert, len(off))
		}
		if !slices.Contains(onPol, "assertive") {
			t.Errorf("on: politeness %q, want the alert's", onPol)
		}
		if !reflect.DeepEqual(offBusy, onBusy) || !reflect.DeepEqual(offBusy, []int{busyRoot}) {
			t.Errorf("busy off %v, on %v, want [%d] both", offBusy, onBusy, busyRoot)
		}
	})
	t.Run("alert earcon: role=alert alone, item for item", func(t *testing.T) {
		tb := newTestBatch()
		body := addEl(tb, 0, "BODY", "block")
		updated := addEl(tb, body, "DIV", "block", "role", "alert", "id", "updated")
		u := addText(tb, updated, "Saved")
		assertive := addEl(tb, body, "DIV", "block", "aria-live", "assertive")
		as := addText(tb, assertive, "Hurry")
		polite := addEl(tb, body, "DIV", "block", "aria-live", "polite")
		p := addText(tb, polite, "3 results")
		inserted := addEl(tb, body, "DIV", "block", "role", "alert")
		addText(tb, inserted, "Failed")
		tb.b.Records = []liveRecord{
			{Type: "characterData", Target: u, Old: str("")},
			{Type: "characterData", Target: as, Old: str("")},
			{Type: "characterData", Target: p, Old: str("")},
			{Type: "childList", Target: body, Added: []int{inserted}},
		}
		tb.b.Added = []int{inserted}
		said, _, alert, _ := liveSaid(tb.b, nil, true, nil)
		var vo []bool
		var texts []string
		for i, it := range said {
			if it.VoiceOver {
				vo, texts = append(vo, alert[i]), append(texts, it.Text)
			} else if alert[i] {
				t.Errorf("NVDA's alone %q marked an alert", it.Text)
			}
		}
		if want := []string{"Failed", "Saved", "Hurry", "3 results"}; !reflect.DeepEqual(texts, want) {
			t.Fatalf("VoiceOver said %q, want %q", texts, want)
		}
		if want := []bool{true, true, false, false}; !reflect.DeepEqual(vo, want) {
			t.Errorf("alerts %v, want %v", vo, want)
		}
		// A silenced alert has none; the others keep theirs.
		said, _, alert, _ = liveSaid(tb.b, nil, true, func(root int) bool { return root == updated })
		vo = nil
		for i, it := range said {
			if it.VoiceOver {
				vo = append(vo, alert[i])
			}
		}
		if want := []bool{true, false, false}; !reflect.DeepEqual(vo, want) {
			t.Errorf("with the first silenced: alerts %v, want %v", vo, want)
		}
	})
	t.Run("a region silenced: VoiceOver leaves it out, NVDA's unchanged", func(t *testing.T) {
		tb := newTestBatch()
		tb.b.DocLang.URL = "https://example.com/chat?x=1#top"
		chat := addEl(tb, 0, "DIV", "block", "aria-live", "polite", "id", "chat")
		tb.b.Nodes[chat] = func(n liveNode) liveNode { n.Key = "#chat"; return n }(tb.b.Nodes[chat])
		c := addText(tb, chat, "")
		ticker := addEl(tb, 0, "DIV", "block", "aria-live", "polite")
		tk := addText(tb, ticker, "")
		busyRoot := addEl(tb, 0, "DIV", "block", "aria-live", "polite", "aria-busy", "true")
		x := addText(tb, busyRoot, "")
		tb.b.Nodes[c] = func(n liveNode) liveNode { n.Data = "Hi"; return n }(tb.b.Nodes[c])
		tb.b.Nodes[tk] = func(n liveNode) liveNode { n.Data = "Up 3"; return n }(tb.b.Nodes[tk])
		tb.b.Nodes[x] = func(n liveNode) liveNode { n.Data = "step"; return n }(tb.b.Nodes[x])
		tb.b.Records = []liveRecord{
			{Type: "characterData", Target: c, Old: str("")},
			{Type: "characterData", Target: tk, Old: str("")},
			{Type: "characterData", Target: x, Old: str("")},
		}
		a := &announcer{voQuiet: map[string]*voQuietSite{"https://example.com": {regions: map[string]bool{"#chat": true}}}}
		if !voRegionSilenced(a, tb.b, chat) || voRegionSilenced(a, tb.b, ticker) {
			t.Fatal("voRegionSilenced: want the chat alone")
		}
		on, _, _, onBusy := liveSaid(tb.b, nil, true, nil)
		got, pol, alert, busy := liveSaid(tb.b, nil, true, func(root int) bool { return voRegionSilenced(a, tb.b, root) })
		want := []preset.Announcement{{Text: "Hi", NVDA: true}, {Text: "Up 3", VoiceOver: true, NVDA: true}}
		if !reflect.DeepEqual(got, want) || !reflect.DeepEqual(pol, []string{"", "polite"}) || !reflect.DeepEqual(alert, []bool{false, false}) {
			t.Errorf("silenced: %+v %q %v, want %+v", got, pol, alert, want)
		}
		if !reflect.DeepEqual(preset.NVDASaid(got), preset.NVDASaid(on)) {
			t.Errorf("NVDA said %q, want %q as unsilenced", preset.NVDASaid(got), preset.NVDASaid(on))
		}
		if !reflect.DeepEqual(busy, onBusy) || !reflect.DeepEqual(busy, []int{busyRoot}) {
			t.Errorf("busy %v, want %v", busy, onBusy)
		}
		// A region inside a silenced one is silenced; another site's isn't.
		inner := addEl(tb, chat, "SPAN", "inline", "role", "status")
		if !voRegionSilenced(a, tb.b, inner) {
			t.Error("a region inside the silenced one is spoken")
		}
		tb.b.DocLang.URL = "https://other.example/chat"
		if voRegionSilenced(a, tb.b, chat) {
			t.Error("another site's #chat is silenced")
		}
	})
}

// The site a silenced region or page is remembered for.
func TestWebOrigin(t *testing.T) {
	for u, want := range map[string]string{
		"https://Example.com:8443/a/b?q#f": "https://example.com:8443",
		"http://127.0.0.1:5000/chat":       "http://127.0.0.1:5000",
		"file:///tmp/a.html":               "file://",
		"about:blank#x":                    "about:blank",
	} {
		if got := webOrigin(u); got != want {
			t.Errorf("webOrigin(%q) = %q, want %q", u, got, want)
		}
	}
}
