package session

import (
	"reflect"
	"slices"
	"strconv"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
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
	t.Run("reveals by CSS, a popover or <details> heard as a hidden removal", func(t *testing.T) {
		tb := newTestBatch()
		alert := addEl(tb, 0, "DIV", "block", "role", "alert")
		addText(tb, alert, "Required")
		root := addEl(tb, 0, "DIV", "block", "role", "status")
		toast := addEl(tb, root, "DIV", "block")
		addText(tb, toast, "Saved")
		log := addEl(tb, 0, "DIV", "block", "role", "log")
		addText(tb, log, "Earlier")
		details := addEl(tb, log, "DETAILS", "block")
		addText(tb, addEl(tb, details, "SUMMARY", "block"), "More")
		more := addText(tb, details, "Retried twice")
		tb.b.Records = []liveRecord{
			{Type: liveReveal, Target: alert, Attr: "class"},
			{Type: liveReveal, Target: toast, Attr: "style"},
			{Type: liveReveal, Target: more, Attr: "open"},
		}
		want := []liveSpoken{{Politeness: "assertive", Text: "Required"}, {Politeness: "polite", Text: "Saved"}, {Politeness: "polite", Text: "Retried twice"}}
		if got, _ := voiceOverLiveSpoken(tb.b, nil); !reflect.DeepEqual(got, want) {
			t.Errorf("VoiceOver: %+v, want %+v", got, want)
		}
		said, _, _, seen := liveSaid(tb.b, nil, nil, true, nil)
		if vo, want := preset.VoiceOverSaid(said), []string{"Required", "Saved", "Retried twice"}; !reflect.DeepEqual(vo, want) {
			t.Errorf("VoiceOver said %q, want %q", vo, want)
		}
		if seen[root] != "Saved" {
			t.Errorf("remembered %v, want Saved for the status", seen)
		}
		nvda := []string{}
		for _, s := range nvdaLiveSpoken(tb.b) {
			nvda = append(nvda, s.Text)
		}
		if got := preset.NVDASaid(said); !reflect.DeepEqual(got, nvda) {
			t.Errorf("NVDA said %q, want %q", got, nvda)
		}
	})
	t.Run("a reveal: busy, off, still hidden, additions, modal, a region filled", func(t *testing.T) {
		for _, c := range []struct {
			name  string
			attrs []string
			style string // the revealed node's display
			modal bool
			want  []liveSpoken
			busy  bool
		}{
			{"polite", []string{"aria-live", "polite"}, "block", false, spoken("Saved"), false},
			{"busy", []string{"aria-live", "polite", "aria-busy", "true"}, "block", false, nil, true},
			{"off", []string{"aria-live", "off"}, "block", false, nil, false},
			{"still hidden", []string{"aria-live", "polite"}, "none", false, nil, false},
			{"removals only", []string{"aria-live", "polite", "aria-relevant", "removals"}, "block", false, nil, false},
			{"outside the modal", []string{"aria-live", "polite"}, "block", true, nil, false},
		} {
			tb := newTestBatch()
			body := addEl(tb, 0, "BODY", "block")
			root := addEl(tb, body, "DIV", "block", c.attrs...)
			addText(tb, root, "Draft ")
			x := addEl(tb, root, "SPAN", c.style)
			addText(tb, x, "Saved")
			if c.modal {
				tb.b.Modal = addEl(tb, body, "DIV", "block", "role", "dialog", "aria-modal", "true")
			}
			tb.b.Records = []liveRecord{{Type: liveReveal, Target: x, Attr: "class"}}
			got, busy := voiceOverLiveSpoken(tb.b, nil)
			if !reflect.DeepEqual(got, c.want) {
				t.Errorf("%s: %+v, want %+v", c.name, got, c.want)
			}
			if c.busy != (len(busy) == 1 && busy[0] == root) {
				t.Errorf("%s: busy %v", c.name, busy)
			}
		}
		// A status region revealed already filled is silent, its text
		// remembered; a silenced alert revealed is left out.
		tb := newTestBatch()
		tb.b.DocLang.URL = "https://example.com/"
		status := addEl(tb, 0, "DIV", "block", "role", "status")
		addText(tb, status, "3 items")
		alert := addEl(tb, 0, "DIV", "block", "role", "alert", "id", "err")
		tb.b.Nodes[alert] = func(n liveNode) liveNode { n.Key = "#err"; return n }(tb.b.Nodes[alert])
		addText(tb, alert, "Failed")
		tb.b.Records = []liveRecord{
			{Type: liveReveal, Target: status, Attr: "style"},
			{Type: liveReveal, Target: alert, Attr: "popover"},
		}
		a := &announcer{voQuiet: map[string]*voQuietSite{"https://example.com": {regions: map[string]bool{"#err": true}}}}
		said, _, _, seen := liveSaid(tb.b, nil, nil, true, func(root int) bool { return voRegionSilenced(a, tb.b, root) })
		if vo := preset.VoiceOverSaid(said); len(vo) != 0 || seen[status] != "3 items" {
			t.Errorf("said %q, remembered %v, want nothing said and 3 items remembered", vo, seen)
		}
		if said, _, _, _ := liveSaid(tb.b, nil, nil, false, nil); len(preset.VoiceOverSaid(said)) != 0 {
			t.Errorf("web announcements off: VoiceOver said %q", preset.VoiceOverSaid(said))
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
	t.Run("identical re-render of an indented region is silent, a no-break space isn't", func(t *testing.T) {
		for _, c := range []struct {
			name, added string
			want        []liveSpoken
		}{
			{"equal", "Hello", nil},
			{"no-break space added", "Hello\u00a0", spoken("Hello")},
		} {
			tb := newTestBatch()
			root := addEl(tb, 0, "DIV", "block", "role", "log", "aria-relevant", "additions")
			p := addEl(tb, root, "P", "block")
			addText(tb, p, c.added)
			// The indented markup's line breaks go with the old message.
			detached := func(id int) int {
				setNode(tb, id, func(n *liveNode) { n.Connected = false })
				return id
			}
			before := detached(addText(tb, 0, "\n  "))
			old := detached(addEl(tb, 0, "P", ""))
			addText(tb, old, "Hello")
			after := detached(addText(tb, 0, "\n"))
			removed := []int{before, old, after}
			tb.b.Records = []liveRecord{{Type: "childList", Target: root, Removed: removed, Added: []int{p}}}
			tb.b.Added = []int{p}
			if got, _ := voiceOverLiveSpoken(tb.b, nil); !reflect.DeepEqual(got, c.want) {
				t.Errorf("%s: %+v, want %+v", c.name, got, c.want)
			}
		}
	})
	t.Run("voRendered collapses HTML white space only", func(t *testing.T) {
		for in, want := range map[string]string{
			"\n Q \t\r\f A \n": "Q A",
			"Saved\u00a0":      "Saved\u00a0",
			"Copied\u2009":     "Copied\u2009",
			"a\vb":             "a\vb",
		} {
			if got := voRendered(in); got != want {
				t.Errorf("voRendered(%q) = %q, want %q", in, got, want)
			}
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
		on, onPol, onBusy, _ := liveSaid(tb.b, nil, nil, true, nil)
		off, offPol, offBusy, _ := liveSaid(tb.b, nil, nil, false, nil)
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
		on, _, onBusy, _ := liveSaid(tb.b, nil, nil, true, nil)
		got, pol, busy, _ := liveSaid(tb.b, nil, nil, true, func(root int) bool { return voRegionSilenced(a, tb.b, root) })
		want := []preset.Announcement{{Text: "Hi", NVDA: true}, {Text: "Up 3", VoiceOver: true, NVDA: true}}
		if !reflect.DeepEqual(got, want) || !reflect.DeepEqual(pol, []string{"", "polite"}) {
			t.Errorf("silenced: %+v %q, want %+v", got, pol, want)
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

// VoiceOver's memory of an atomic region's last text, over a document's
// batches, as measured with real VoiceOver; NVDA has none.
func TestVoiceOverLiveMemory(t *testing.T) {
	str := func(s string) *string { return &s }
	tb := newTestBatch()
	body := addEl(tb, 0, "BODY", "block")
	aRegion := addEl(tb, body, "DIV", "block", "role", "status")
	a := addText(tb, aRegion, "")
	bRegion := addEl(tb, body, "DIV", "block", "role", "status")
	b := addText(tb, bRegion, "")
	nonAtomic := addText(tb, addEl(tb, body, "DIV", "block", "aria-live", "polite"), "")
	var seen map[int]string
	// run says the batch tb holds, seen carried over, and checks what
	// VoiceOver said; NVDA's share is all it says without a memory.
	run := func(what string, voAnnounces bool, vo []string) {
		t.Helper()
		var said []preset.Announcement
		said, _, _, seen = liveSaid(tb.b, nil, seen, voAnnounces, nil)
		if got := preset.VoiceOverSaid(said); !reflect.DeepEqual(got, vo) {
			t.Errorf("%s: VoiceOver said %q, want %q", what, got, vo)
		}
		nvda := []string{}
		for _, s := range nvdaLiveSpoken(tb.b) {
			nvda = append(nvda, s.Text)
		}
		if got := preset.NVDASaid(said); !reflect.DeepEqual(got, nvda) {
			t.Errorf("%s: NVDA said %q, want %q", what, got, nvda)
		}
	}
	// write sets text node n to s in a batch of its own.
	write := func(n int, s string, voAnnounces bool, vo ...string) {
		t.Helper()
		old := tb.b.Nodes[n].Data
		setNode(tb, n, func(x *liveNode) { x.Data = s })
		tb.b.Records = []liveRecord{{Type: "characterData", Target: n, Old: str(old)}}
		tb.b.Added = nil
		if vo == nil {
			vo = []string{}
		}
		run(strconv.Quote(old)+" to "+strconv.Quote(s), voAnnounces, vo)
	}

	write(a, "Saved", true, "Saved")
	write(a, "", true)
	write(a, "Saved", true) // cleared, then the same text: silent
	write(a, "", true)
	write(a, "Saved", true) // and again
	write(b, "Saved", true, "Saved")
	write(a, "Golf", true, "Golf")
	write(a, "Hotel", true, "Hotel")
	write(a, "Golf", true, "Golf")
	write(a, "India", true, "India")
	write(b, "Juliet", true, "Juliet")
	write(a, "", true)
	write(a, "India", true)
	for _, c := range [][2]string{{"Mike", "Mike."}, {"November", "november"}, {"Oscar", "Oscar\u00a0"}, {"Papa", "Papa\u2009"}} {
		write(a, c[0], true, c[0])
		write(a, c[1], true, liveNorm(c[1]))
	}
	write(a, "Quebec", true, "Quebec")
	write(a, " Quebec\n", true) // white space layout collapses is no change
	write(nonAtomic, "Romeo", true, "Romeo")
	write(nonAtomic, "", true)
	write(nonAtomic, "Romeo", true, "Romeo") // not atomic: no memory
	// Remembered with web announcements off too.
	write(b, "Tango", false)
	write(b, "", true)
	write(b, "Tango", true)

	// A region inserted already filled is silent, its text remembered; one
	// inserted empty has no memory.
	filled := addEl(tb, body, "DIV", "block", "role", "status")
	f := addText(tb, filled, "Sierra")
	empty := addEl(tb, body, "DIV", "block", "role", "status")
	e := addText(tb, empty, "")
	tb.b.Records = []liveRecord{{Type: "childList", Target: body, Added: []int{filled, empty}}}
	tb.b.Added = []int{filled, f, empty, e}
	run("inserted", true, []string{})
	if seen[filled] != "Sierra" {
		t.Errorf("inserted filled: remembered %q, want Sierra", seen[filled])
	}
	write(f, "", true)
	write(f, "Sierra", true)
	write(e, "Sierra", true, "Sierra")

	// A removal record for a plain container's region drops its memory.
	setNode(tb, filled, func(x *liveNode) { x.Connected = false })
	tb.b.Records = []liveRecord{{Type: "childList", Target: body, Removed: []int{filled}}}
	tb.b.Added = nil
	run("removed", true, []string{})
	if _, ok := seen[filled]; ok {
		t.Errorf("removed region: still remembered %q", seen[filled])
	}

	// Content revealed by CSS in an atomic region speaks it whole, once:
	// revealed again with the same text, it is what VoiceOver remembers.
	revealed := addEl(tb, body, "DIV", "block", "role", "status")
	msg := addEl(tb, revealed, "SPAN", "inline")
	addText(tb, msg, "Whiskey")
	tb.b.Records = []liveRecord{{Type: liveReveal, Target: msg, Attr: "class"}}
	tb.b.Added = nil
	run("revealed", true, []string{"Whiskey"})
	run("revealed again", true, []string{})
	// A region revealed already filled is silent, its text remembered.
	shown := addEl(tb, body, "DIV", "block", "role", "status")
	sh := addText(tb, shown, "X-ray")
	tb.b.Records = []liveRecord{{Type: liveReveal, Target: shown, Attr: "style"}}
	run("region revealed", true, []string{})
	write(sh, "", true)
	write(sh, "X-ray", true)

	// liveSaid leaves the memory it is given as it was.
	before := map[int]string{aRegion: "Uniform"}
	setNode(tb, a, func(x *liveNode) { x.Data = "Victor" })
	tb.b.Records = []liveRecord{{Type: "characterData", Target: a, Old: str("")}}
	tb.b.Added = nil
	if _, _, _, after := liveSaid(tb.b, nil, before, true, nil); before[aRegion] != "Uniform" || after[aRegion] != "Victor" {
		t.Errorf("memory given %v, returned %v, want Uniform kept and Victor returned", before, after)
	}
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

// Chrome's form validation bubble is VoiceOver's alert: after the field's
// focus speech, its alert earcon and the message, cutting off the focus
// speech (not its sounds) and listed for VO-N; NVDA's items untouched and
// NVDA given nothing. With web announcements off, nothing at all.
func TestVoiceOverValidationMessage(t *testing.T) {
	focus := func() []preset.Announcement {
		return []preset.Announcement{
			{Text: "Email", VoiceOver: true, NVDA: true},
			{Text: "required", VoiceOver: true},
			{Text: "edit text", VoiceOver: true},
			{Text: "edit", NVDA: true},
		}
	}
	t.Run("spoken after the focus speech", func(t *testing.T) {
		a := &announcer{batching: true, said: focus()}
		voValidationMessage(a, `{"text":"Please fill out   this field."}`)
		want := append(focus(),
			preset.Announcement{Text: voSoundAlert, VoiceOver: true},
			preset.Announcement{Text: "Please fill out this field.", VoiceOver: true})
		for i := range 3 {
			want[i].VoiceOverCutOff = true
		}
		if !reflect.DeepEqual(a.said, want) {
			t.Errorf("said %+v, want %+v", a.said, want)
		}
		if a.vo == nil || !slices.Equal(a.vo.notifications, []string{"Please fill out this field."}) {
			t.Errorf("VO-N lists %+v", a.vo)
		}
		for _, it := range a.said[len(focus()):] {
			if it.NVDA || it.NVDACutOff {
				t.Errorf("NVDA given %+v", it)
			}
		}
	})
	t.Run("web announcements off", func(t *testing.T) {
		a := &announcer{batching: true, said: focus(), voWeb: voWebSettings{announcementsOff: true}}
		voValidationMessage(a, `{"text":"Please fill out this field."}`)
		if !reflect.DeepEqual(a.said, focus()) {
			t.Errorf("said %+v, want the focus speech alone, not cut off", a.said)
		}
		if a.vo != nil && len(a.vo.notifications) > 0 {
			t.Errorf("VO-N lists %v", a.vo.notifications)
		}
	})
	t.Run("blank or malformed", func(t *testing.T) {
		for _, raw := range []string{`{"text":"  "}`, `{`} {
			a := &announcer{batching: true, said: focus()}
			voValidationMessage(a, raw)
			if !reflect.DeepEqual(a.said, focus()) {
				t.Errorf("%s: said %+v", raw, a.said)
			}
		}
	})
}

// Chrome's form validation bubble is NVDA's alert too (IAccessible's
// event_alert on Blink's validation message object, its name the message):
// after the field's focus speech, the message and "alert", nothing cut off;
// nothing in sleep mode or the off speech mode; VoiceOver's web
// announcements off don't touch it. VoiceOver's items are as without it.
func TestNVDAValidationMessage(t *testing.T) {
	focus := func() []preset.Announcement {
		return []preset.Announcement{
			{Text: "Email", VoiceOver: true, NVDA: true},
			{Text: "required", VoiceOver: true},
			{Text: "edit text", VoiceOver: true},
			{Text: "edit", NVDA: true},
		}
	}
	voOf := func(said []preset.Announcement) []preset.Announcement {
		var vo []preset.Announcement
		for _, it := range said {
			if it.VoiceOver {
				it.NVDA, it.NVDACutOff = false, false
				vo = append(vo, it)
			}
		}
		return vo
	}
	const raw = `{"text":"Please fill out   this field."}`
	t.Run("spoken after the focus speech", func(t *testing.T) {
		a := &announcer{batching: true, said: focus(), nvda: &nvdaState{}}
		nvdaValidationMessage(a, raw)
		want := append(focus(),
			preset.Announcement{Text: "Please fill out this field.", NVDA: true},
			preset.Announcement{Text: "alert", NVDA: true})
		if !reflect.DeepEqual(a.said, want) {
			t.Errorf("said %+v, want %+v", a.said, want)
		}
		if !slices.Equal(a.nvda.lastSpeech, []string{"Please fill out this field.", "alert"}) {
			t.Errorf("NVDA+X repeats %q", a.nvda.lastSpeech)
		}
	})
	t.Run("both screen readers, VoiceOver's feed unchanged", func(t *testing.T) {
		vo := &announcer{batching: true, said: focus()}
		voValidationMessage(vo, raw)
		a := &announcer{batching: true, said: focus(), nvda: &nvdaState{}}
		nvdaValidationMessage(a, raw)
		voValidationMessage(a, raw)
		if got, want := voOf(a.said), voOf(vo.said); !reflect.DeepEqual(got, want) {
			t.Errorf("VoiceOver heard %+v, want %+v", got, want)
		}
		var nvda []string
		for _, it := range a.said {
			if it.NVDA {
				if it.NVDACutOff {
					t.Errorf("NVDA's %q cut off", it.Text)
				}
				nvda = append(nvda, it.Text)
			}
		}
		if want := []string{"Email", "edit", "Please fill out this field.", "alert"}; !slices.Equal(nvda, want) {
			t.Errorf("NVDA heard %q, want %q", nvda, want)
		}
	})
	t.Run("web announcements off", func(t *testing.T) {
		a := &announcer{batching: true, said: focus(), nvda: &nvdaState{}, voWeb: voWebSettings{announcementsOff: true}}
		nvdaValidationMessage(a, raw)
		voValidationMessage(a, raw)
		want := append(focus(),
			preset.Announcement{Text: "Please fill out this field.", NVDA: true},
			preset.Announcement{Text: "alert", NVDA: true})
		if !reflect.DeepEqual(a.said, want) {
			t.Errorf("said %+v, want %+v", a.said, want)
		}
	})
	t.Run("sleep mode and speech off", func(t *testing.T) {
		for name, st := range map[string]*nvdaState{
			"sleep": {mode: action.NVDAModeSleep},
			"off":   {speech: preset.NVDASpeechOff},
		} {
			a := &announcer{batching: true, said: focus(), nvda: st}
			nvdaValidationMessage(a, raw)
			if !reflect.DeepEqual(a.said, focus()) {
				t.Errorf("%s: said %+v", name, a.said)
			}
		}
	})
	t.Run("NVDA's own window in front", func(t *testing.T) {
		// eventHandler.shouldAcceptEvent drops the alert event: VoiceOver's
		// items alone.
		vo := &announcer{batching: true, said: focus()}
		voValidationMessage(vo, raw)
		a := &announcer{batching: true, said: focus(), nvda: &nvdaState{settingsPanel: &settingsPanel{}}}
		nvdaValidationMessage(a, raw)
		voValidationMessage(a, raw)
		if !reflect.DeepEqual(a.said, vo.said) {
			t.Errorf("said %+v, want %+v", a.said, vo.said)
		}
	})
	t.Run("blank, malformed or no NVDA", func(t *testing.T) {
		for _, raw := range []string{`{"text":"  "}`, `{`} {
			a := &announcer{batching: true, said: focus(), nvda: &nvdaState{}}
			nvdaValidationMessage(a, raw)
			if !reflect.DeepEqual(a.said, focus()) {
				t.Errorf("%s: said %+v", raw, a.said)
			}
		}
		a := &announcer{batching: true, said: focus()}
		nvdaValidationMessage(a, raw)
		if !reflect.DeepEqual(a.said, focus()) {
			t.Errorf("no NVDA: said %+v", a.said)
		}
	})
	t.Run("braille message", func(t *testing.T) {
		// event_alert's braille.handler.message(getPropertiesBraille(name,
		// role)): the message and "alert" after the speech, whatever the
		// speech mode; nothing with Show messages Disabled or the braille
		// mode on speech output.
		_, a := nvdaBrailleTestBrowser()
		a.batching = true
		a.said = focus()
		nvdaValidationMessage(a, raw)
		if got, want := nvdaBrailleShownNow(a), []string{"Please fill out this field. alert"}; !reflect.DeepEqual(got, want) {
			t.Errorf("brailled %q, want %q", got, want)
		}
		if got := preset.NVDASaid(a.said); !slices.Equal(got, []string{"Email", "edit", "Please fill out this field.", "alert"}) {
			t.Errorf("NVDA said %q", got)
		}
		if last := a.said[len(a.said)-1]; !last.NVDABraille || last.NVDA || last.VoiceOver {
			t.Errorf("last item %+v, want the braille message", last)
		}
		_, a = nvdaBrailleTestBrowser()
		a.nvda.speech = preset.NVDASpeechOff
		nvdaValidationMessage(a, raw)
		if got := nvdaBrailleShownNow(a); !reflect.DeepEqual(got, []string{"Please fill out this field. alert"}) || len(preset.NVDASaid(a.said)) != 0 {
			t.Errorf("speech off: brailled %q, said %q", got, preset.NVDASaid(a.said))
		}
		for name, set := range map[string]func(*nvdaState){
			"messages disabled": func(st *nvdaState) { st.settings.BrailleShowMessages = preset.NVDABrailleMessagesDisabled },
			"speech output":     func(st *nvdaState) { st.brailleConf.speechOutput = true },
		} {
			_, a := nvdaBrailleTestBrowser()
			set(a.nvda)
			nvdaValidationMessage(a, raw)
			if got := nvdaBrailleShownNow(a); got != nil {
				t.Errorf("%s: brailled %q", name, got)
			}
		}
	})
}

// A polite live region VoiceOver would say is dropped during a Read All
// still being said in the batch; not an assertive one, nor one given with an
// expanded change, nor one outside a Read All or after it was cut off.
func TestVoiceOverLiveDroppedDuringReadAll(t *testing.T) {
	reading := func(cut bool) *announcer {
		a := &announcer{batching: true, said: []preset.Announcement{
			{Text: "Heading level 1, Welcome", VoiceOver: true},
			{Text: "Some text", VoiceOver: true, VoiceOverCutOff: cut},
		}}
		a.vo = newVOState(a)
		a.vo.reading = &voReading{from: 0, to: 2, ids: []string{"1", "2"}}
		return a
	}
	for _, c := range []struct {
		name       string
		a          *announcer
		politeness string
		cutsChange bool
		want       bool
	}{
		{"polite during Read All", reading(false), "polite", false, true},
		{"assertive during Read All", reading(false), "assertive", false, false},
		{"polite with an expanded change", reading(false), "polite", true, false},
		{"polite after the Read All was cut off", reading(true), "polite", false, false},
		{"polite outside a Read All", &announcer{batching: true, said: []preset.Announcement{{Text: "Save, button", VoiceOver: true}}}, "polite", false, false},
	} {
		if got := voDropsLive(c.a, c.politeness, c.cutsChange); got != c.want {
			t.Errorf("%s: dropped %v, want %v", c.name, got, c.want)
		}
	}
}
