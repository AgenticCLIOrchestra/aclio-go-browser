package session

import (
	"reflect"
	"strings"
	"testing"
)

// testBatch builds a batch for the live region helpers' tests: elements and
// text nodes added under a parent, attached and rendered unless changed.
type testBatch struct{ b liveBatch }

func newTestBatch() *testBatch { return &testBatch{b: liveBatch{Nodes: map[int]liveNode{}}} }

// addEl adds an element under parent (0 for none), with display and
// attributes as name, value pairs, and returns its id.
func addEl(tb *testBatch, parent int, tag, display string, attrs ...string) int {
	a := map[string]string{}
	for i := 0; i+1 < len(attrs); i += 2 {
		a[attrs[i]] = attrs[i+1]
	}
	return addNode(tb, parent, liveNode{Type: 1, Tag: tag, Attrs: a, Connected: true, Display: display,
		Visibility: "visible", Visible: display != "none", Children: []int{}})
}

// addText adds a text node under parent and returns its id.
func addText(tb *testBatch, parent int, data string) int {
	return addNode(tb, parent, liveNode{Type: 3, Data: data, Connected: true, Children: []int{}})
}

func addNode(tb *testBatch, parent int, n liveNode) int {
	id := len(tb.b.Nodes) + 1
	n.Parent = parent
	tb.b.Nodes[id] = n
	if parent != 0 {
		p := tb.b.Nodes[parent]
		p.Children = append(p.Children, id)
		tb.b.Nodes[parent] = p
	}
	return id
}

// setNode changes node id with f.
func setNode(tb *testBatch, id int, f func(*liveNode)) {
	n := tb.b.Nodes[id]
	f(&n)
	tb.b.Nodes[id] = n
}

func TestLiveRegionOf(t *testing.T) {
	tb := newTestBatch()
	body := addEl(tb, 0, "BODY", "block")
	polite := addEl(tb, body, "DIV", "block", "aria-live", " Polite ")
	p := addEl(tb, polite, "P", "block")
	text := addText(tb, p, "Saved")
	off := addEl(tb, body, "DIV", "block", "role", "status", "aria-live", "off")
	inOff := addText(tb, off, "quiet")
	alert := addEl(tb, body, "DIV", "block", "role", "alert")
	log := addEl(tb, body, "UL", "block", "role", "log")
	fallback := addEl(tb, body, "P", "block", "role", "status alert")
	beatsRole := addEl(tb, body, "DIV", "block", "role", "status", "aria-live", "assertive")
	rude := addEl(tb, polite, "SPAN", "inline", "aria-live", "rude")
	timer := addEl(tb, body, "DIV", "block", "role", "timer")
	output := addEl(tb, body, "OUTPUT", "inline")
	inOutput := addText(tb, output, "42")
	outputOff := addEl(tb, body, "OUTPUT", "inline", "aria-live", "off")
	outputRole := addEl(tb, body, "OUTPUT", "inline", "role", "alert")
	for _, c := range []struct {
		name string
		id   int
		want liveRegion
		ok   bool
	}{
		{"text in an inherited region", text, liveRegion{polite, "polite"}, true},
		{"off beats the role", inOff, liveRegion{off, "off"}, true},
		{"alert", alert, liveRegion{alert, "assertive"}, true},
		{"log", log, liveRegion{log, "polite"}, true},
		{"first role token", fallback, liveRegion{fallback, "polite"}, true},
		{"aria-live beats the role", beatsRole, liveRegion{beatsRole, "assertive"}, true},
		{"an invalid aria-live is passed over", rude, liveRegion{polite, "polite"}, true},
		{"timer isn't one", timer, liveRegion{}, false},
		{"an output is a status", inOutput, liveRegion{output, "polite"}, true},
		{"off beats an output's status", outputOff, liveRegion{outputOff, "off"}, true},
		{"an output's explicit role wins", outputRole, liveRegion{outputRole, "assertive"}, true},
		{"not in a region", body, liveRegion{}, false},
		{"unknown node", 999, liveRegion{}, false},
	} {
		if got, ok := liveRegionOf(tb.b, c.id); got != c.want || ok != c.ok {
			t.Errorf("%s: %+v, %v, want %+v, %v", c.name, got, ok, c.want, c.ok)
		}
	}
}

func TestLiveRelevant(t *testing.T) {
	tb := newTestBatch()
	outer := addEl(tb, 0, "SECTION", "block", "aria-relevant", "removals")
	root := addEl(tb, outer, "DIV", "block", "aria-live", "polite")
	plain := addText(tb, root, "a")
	all := addEl(tb, root, "DIV", "block", "aria-relevant", "ALL")
	both := addEl(tb, root, "DIV", "block", "aria-relevant", " additions  removals ")
	inBoth := addText(tb, both, "b")
	r := liveRegion{root, "polite"}
	set := func(s ...string) map[string]bool {
		m := map[string]bool{}
		for _, x := range s {
			m[x] = true
		}
		return m
	}
	for _, c := range []struct {
		name string
		id   int
		want map[string]bool
	}{
		{"default, the root's ancestor ignored", plain, set("additions", "text")},
		{"all", all, set("additions", "removals", "text")},
		{"nearest wins", inBoth, set("additions", "removals")},
	} {
		if got := liveRelevant(tb.b, c.id, r); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: %v, want %v", c.name, got, c.want)
		}
	}
}

func TestLiveBusyAndHidden(t *testing.T) {
	tb := newTestBatch()
	body := addEl(tb, 0, "BODY", "block")
	busy := addEl(tb, body, "SECTION", "block", "aria-busy", "TRUE")
	inBusy := addText(tb, busy, "loading")
	notBusy := addEl(tb, body, "DIV", "block", "aria-busy", " true")
	ariaHidden := addEl(tb, body, "DIV", "block", "aria-hidden", "True")
	inAriaHidden := addEl(tb, ariaHidden, "P", "block")
	hiddenAttr := addEl(tb, body, "DIV", "block", "hidden", "")
	none := addEl(tb, body, "DIV", "none")
	shown := addEl(tb, body, "P", "block")
	detached := addEl(tb, 0, "P", "")
	setNode(tb, detached, func(n *liveNode) { n.Connected = false; n.Visible = false })
	for _, c := range []struct {
		name       string
		id         int
		busy, hide bool
	}{
		{"under aria-busy, any case", inBusy, true, false},
		{"aria-busy compared exactly", notBusy, false, false},
		{"under aria-hidden", inAriaHidden, false, true},
		{"hidden attribute", hiddenAttr, false, true},
		{"not rendered", none, false, true},
		{"shown", shown, false, false},
		{"detached", detached, false, true},
		{"unknown", 999, false, true},
	} {
		if got := liveBusy(tb.b, c.id); got != c.busy {
			t.Errorf("%s: busy %v, want %v", c.name, got, c.busy)
		}
		if got := liveHidden(tb.b, c.id); got != c.hide {
			t.Errorf("%s: hidden %v, want %v", c.name, got, c.hide)
		}
	}
}

func TestLiveTextOf(t *testing.T) {
	tb := newTestBatch()
	root := addEl(tb, 0, "DIV", "block")
	addText(tb, root, "Page")
	addEl(tb, root, "BR", "inline")
	p := addEl(tb, root, "P", "block")
	addText(tb, p, "one")
	addEl(tb, root, "IMG", "inline", "alt", "chart")
	addText(tb, addEl(tb, root, "SPAN", "none"), "gone")
	addText(tb, addEl(tb, root, "SPAN", "inline", "aria-hidden", "TRUE"), "unseen")
	addText(tb, addEl(tb, root, "SPAN", "inline", "hidden", ""), "hidden")
	addText(tb, addEl(tb, root, "SCRIPT", "none"), "code()")
	invisible := addEl(tb, root, "SPAN", "inline")
	setNode(tb, invisible, func(n *liveNode) { n.Visibility = "hidden" })
	addText(tb, invisible, "invisible")
	addText(tb, addEl(tb, root, "SPAN", "contents"), "contents")
	addText(tb, addEl(tb, root, "SPAN", "inline-block"), "inline")
	if got, want := liveTextOf(tb.b, root, true), " Page  one  chart contentsinline "; got != want {
		t.Errorf("styled: %q, want %q", got, want)
	}
	// Unstyled: display and visibility don't count; the attributes do.
	if got, want := liveTextOf(tb.b, root, false), "Page one chart goneinvisiblecontentsinline"; got != want {
		t.Errorf("unstyled: %q, want %q", got, want)
	}
	if got := liveTextOf(tb.b, 999, true); got != "" {
		t.Errorf("unknown: %q", got)
	}
}

func TestLiveNormAndCap(t *testing.T) {
	for in, want := range map[string]string{
		"  a \n\t b  ":                   "a b",
		"Saved\xc2\xa0":                  "Saved", // a no-break space
		"\xc2\xa0":                       "",
		"a\xe2\x80\x89\xe3\x80\x80b":     "a b",                   // a thin space, an ideographic space
		"zero\xe2\x80\x8bwidth":          "zero\xe2\x80\x8bwidth", // a zero-width space isn't white space to JavaScript
		"\xef\xbb\xbfbom\xe2\x80\xa8end": "bom end",               // a byte order mark, a line separator
	} {
		if got := liveNorm(in); got != want {
			t.Errorf("liveNorm(%q) = %q, want %q", in, got, want)
		}
	}
	a := strings.Repeat("a", 1024)
	emoji := "\xf0\x9f\x98\x80" // two UTF-16 units
	for _, c := range []struct{ in, want string }{
		{a, a},
		{a + "b", a + "…"},
		// An emoji straddling the limit goes whole.
		{a[:1023] + emoji, a[:1023] + "…"},
		{a[:1022] + emoji, a[:1022] + emoji},
		{strings.Repeat("\xc3\xa9", 1025), strings.Repeat("\xc3\xa9", 1024) + "…"}, // é: one unit, two bytes
	} {
		if got := liveCap(c.in); got != c.want {
			t.Errorf("liveCap(%d bytes) = %d bytes, want %d", len(c.in), len(got), len(c.want))
		}
	}
}

// The state before a batch: its childList records undone, last first, and
// the first old value of each text node and attribute.
func TestLiveUndo(t *testing.T) {
	tb := newTestBatch()
	root := addEl(tb, 0, "DIV", "block", "aria-busy", "false")
	a := addText(tb, root, "a")
	c := addEl(tb, root, "P", "block")
	d := addEl(tb, root, "P", "block")
	b := addText(tb, 0, "b") // removed
	setNode(tb, b, func(n *liveNode) { n.Connected = false })
	x := addText(tb, 0, "x") // added, then removed again
	setNode(tb, x, func(n *liveNode) { n.Connected = false })
	old1, old2, wasTrue := "one", "two", "true"
	tb.b.Records = []liveRecord{
		// Before: a b; b removed, c then d added, x added and removed.
		{Type: "childList", Target: root, Removed: []int{b}, Prev: a},
		{Type: "childList", Target: root, Added: []int{c, x}, Prev: a},
		{Type: "childList", Target: root, Removed: []int{x}, Prev: c},
		{Type: "childList", Target: root, Added: []int{d}, Prev: c},
		{Type: "characterData", Target: a, Old: &old1},
		{Type: "characterData", Target: a, Old: &old2},
		{Type: "attributes", Target: root, Attr: "aria-busy", Old: &wasTrue},
		{Type: "attributes", Target: root, Attr: "role", Old: nil},
	}
	u := liveUndoOf(tb.b)
	if got, want := liveChildrenBefore(tb.b, u, root), []int{a, b}; !reflect.DeepEqual(got, want) {
		t.Errorf("children before %v, want %v", got, want)
	}
	if got := liveDataBefore(tb.b, u, a); got != "one" {
		t.Errorf("data before %q, want the first old value", got)
	}
	if got := liveDataBefore(tb.b, u, c); got != "" {
		t.Errorf("untouched element's data %q", got)
	}
	if v, ok := liveAttrBefore(tb.b, u, root, "aria-busy"); v != "true" || !ok {
		t.Errorf("aria-busy before %q, %v", v, ok)
	}
	if _, ok := liveAttrBefore(tb.b, u, root, "role"); ok {
		t.Error("role before: had it, want not")
	}
	if got, want := tb.b.Nodes[root].Children, []int{a, c, d}; !reflect.DeepEqual(got, want) {
		t.Errorf("the batch changed: children now %v, want %v", got, want)
	}
	// The previous sibling gone too: before the next one, else at the end.
	tb2 := newTestBatch()
	r2 := addEl(tb2, 0, "DIV", "block")
	n1, n2 := addText(tb2, r2, "1"), addText(tb2, r2, "2")
	gone, prevGone := addText(tb2, 0, "g"), addText(tb2, 0, "p")
	tb2.b.Records = []liveRecord{{Type: "childList", Target: r2, Removed: []int{gone}, Prev: prevGone, Next: n2}}
	if got, want := liveChildrenBefore(tb2.b, liveUndoOf(tb2.b), r2), []int{n1, gone, n2}; !reflect.DeepEqual(got, want) {
		t.Errorf("before the next sibling: %v, want %v", got, want)
	}
	tb2.b.Records[0].Next = 0
	if got, want := liveChildrenBefore(tb2.b, liveUndoOf(tb2.b), r2), []int{n1, n2, gone}; !reflect.DeepEqual(got, want) {
		t.Errorf("at the end: %v, want %v", got, want)
	}
}

func TestLiveAddedAndAlerts(t *testing.T) {
	tb := newTestBatch()
	body := addEl(tb, 0, "BODY", "block")
	section := addEl(tb, body, "SECTION", "block")
	first := addEl(tb, section, "P", "block", "role", "alert status")
	addText(tb, first, "Failed")
	notAlert := addEl(tb, section, "P", "block", "role", "status alert")
	inner := addEl(tb, addEl(tb, section, "DIV", "block"), "DIV", "block", "role", " ALERT")
	self := addEl(tb, body, "DIV", "block", "role", "alert")
	nested := addEl(tb, self, "SPAN", "inline", "role", "alert")
	tb.b.Records = []liveRecord{{Type: "childList", Target: body, Added: []int{section}}}
	added := liveAdded(tb.b)
	if !liveInsideAdded(tb.b, added, first) || liveInsideAdded(tb.b, added, body) || liveInsideAdded(tb.b, added, self) {
		t.Errorf("inside added: wrong for %v", added)
	}
	if got, want := liveAlertsIn(tb.b, section), []int{first, inner}; !reflect.DeepEqual(got, want) {
		t.Errorf("alerts in the section %v, want %v (not %d)", got, want, notAlert)
	}
	if got, want := liveAlertsIn(tb.b, self), []int{self, nested}; !reflect.DeepEqual(got, want) {
		t.Errorf("alerts at an alert %v, want %v", got, want)
	}
	if got := liveAlertsIn(tb.b, addText(tb, body, "t")); got != nil {
		t.Errorf("alerts at a text node %v", got)
	}
}
