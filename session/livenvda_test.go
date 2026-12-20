package session

import (
	"reflect"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// hyper builds a hypertext: each rune of s a character, except '#', which
// stands for the next of objs.
func hyper(s string, objs ...int) []hyperChar {
	var out []hyperChar
	for _, r := range s {
		if r == '#' {
			out = append(out, hyperChar{obj: objs[0]})
			objs = objs[1:]
			continue
		}
		out = append(out, hyperChar{ch: r})
	}
	return out
}

// Chromium's guess at what was inserted: from the first difference to the
// last, widened to whole runs of text.
func TestLiveInserted(t *testing.T) {
	for _, c := range []struct {
		name     string
		was, now []hyperChar
		want     []hyperChar
	}{
		{"text set to what it was", hyper("Saved"), hyper("Saved"), nil},
		{"appended text: the whole run", hyper("Hello"), hyper("Hello world"), hyper("Hello world")},
		{"text changed: the whole run", hyper("Page 2 of 5"), hyper("Page 3 of 5"), hyper("Page 3 of 5")},
		{"an object appended", hyper("#", 1), hyper("##", 1, 2), hyper("#", 2)},
		{"an object remounted", hyper("#", 1), hyper("#", 2), hyper("#", 2)},
		// The prefix ends where neither side has text next, so text added
		// after an object takes the object with it.
		{"text after an object", hyper("#", 1), hyper("#ab", 1), hyper("#ab", 1)},
		{"an object removed", hyper("#a#", 1, 2), hyper("#a", 1), nil},
		{"an object removed after text", hyper("a#", 1), hyper("a"), nil},
		{"inserted at both ends", hyper("#", 1), hyper("##", 2, 1), hyper("#", 2)},
		{"everything removed", hyper("ab"), nil, nil},
	} {
		if got := liveInserted(c.was, c.now); !reflect.DeepEqual(got, c.want) && !(len(got) == 0 && len(c.want) == 0) {
			t.Errorf("%s: %v, want %v", c.name, got, c.want)
		}
	}
}

// Each of VoiceOver's entries is matched with the next of NVDA's with the
// same text, NVDA's unmatched ones before it.
func TestLiveMerge(t *testing.T) {
	s := func(texts ...string) []liveSpoken {
		var out []liveSpoken
		for _, x := range texts {
			out = append(out, liveSpoken{Politeness: "polite", Text: x})
		}
		return out
	}
	vo := func(x string) preset.Announcement { return preset.Announcement{Text: x, VoiceOver: true} }
	nv := func(x string) preset.Announcement { return preset.Announcement{Text: x, NVDA: true} }
	both := func(x string) preset.Announcement { return preset.Announcement{Text: x, VoiceOver: true, NVDA: true} }
	for _, c := range []struct {
		name   string
		vo, nv []liveSpoken
		want   []preset.Announcement
	}{
		{"alike", s("Saved"), s("Saved"), []preset.Announcement{both("Saved")}},
		{"VoiceOver alone", s("gone"), nil, []preset.Announcement{vo("gone")}},
		{"NVDA alone", nil, s("Hello"), []preset.Announcement{nv("Hello")}},
		{"NVDA's first", s("A"), s("Q", "A"), []preset.Announcement{nv("Q"), both("A")}},
		{"different", s("world"), s("Hello world"), []preset.Announcement{vo("world"), nv("Hello world")}},
		{"in order", s("c", "b"), s("c", "b"), []preset.Announcement{both("c"), both("b")}},
	} {
		if got := liveMerge(c.vo, c.nv); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: %+v, want %+v", c.name, got, c.want)
		}
	}
}

// NVDA's rules on hand-built batches; TestE2ELiveRegionRules runs them on a
// page.
func TestNVDALiveSpoken(t *testing.T) {
	str := func(s string) *string { return &s }
	t.Run("appended text speaks the run", func(t *testing.T) {
		tb := newTestBatch()
		root := addEl(tb, 0, "DIV", "block", "aria-live", "polite")
		addText(tb, root, "Hello")
		w := addText(tb, root, " world")
		tb.b.Records = []liveRecord{{Type: "childList", Target: root, Added: []int{w}, Prev: 2}}
		if got, want := nvdaLiveSpoken(tb.b), []liveSpoken{{Politeness: "polite", Text: "Hello world"}}; !reflect.DeepEqual(got, want) {
			t.Errorf("%+v, want %+v", got, want)
		}
	})
	t.Run("removal is silent, remount is new", func(t *testing.T) {
		tb := newTestBatch()
		root := addEl(tb, 0, "DIV", "block", "role", "log", "aria-relevant", "additions")
		p := addEl(tb, root, "P", "block")
		addText(tb, p, "Hello")
		old := addEl(tb, 0, "P", "")
		setNode(tb, old, func(n *liveNode) { n.Connected = false })
		addText(tb, old, "Hello")
		tb.b.Records = []liveRecord{{Type: "childList", Target: root, Removed: []int{old}}, {Type: "childList", Target: root, Added: []int{p}}}
		tb.b.Added = []int{p}
		if got, want := nvdaLiveSpoken(tb.b), []liveSpoken{{Politeness: "polite", Text: "Hello"}}; !reflect.DeepEqual(got, want) {
			t.Errorf("remount: %+v, want %+v", got, want)
		}
		tb.b.Records, tb.b.Added = tb.b.Records[:1], nil
		setNode(tb, root, func(n *liveNode) { n.Children = nil })
		if got := nvdaLiveSpoken(tb.b); got != nil {
			t.Errorf("removal: %+v, want nothing", got)
		}
	})
	t.Run("atomic root, aria-atomic=false in between", func(t *testing.T) {
		tb := newTestBatch()
		root := addEl(tb, 0, "DIV", "block", "role", "status")
		addText(tb, root, "Page ")
		span := addEl(tb, root, "SPAN", "inline", "aria-atomic", "false")
		three := addText(tb, span, "3")
		addText(tb, root, " of 5")
		tb.b.Records = []liveRecord{{Type: "characterData", Target: three, Old: str("2")}}
		if got, want := nvdaLiveSpoken(tb.b), []liveSpoken{{Politeness: "polite", Text: "Page 3 of 5"}}; !reflect.DeepEqual(got, want) {
			t.Errorf("%+v, want %+v", got, want)
		}
	})
	t.Run("busy root, editable, off", func(t *testing.T) {
		for _, attrs := range [][]string{
			{"aria-live", "polite", "aria-busy", "true"},
			{"aria-live", "off"},
		} {
			tb := newTestBatch()
			root := addEl(tb, 0, "DIV", "block", attrs...)
			x := addText(tb, root, "now")
			tb.b.Records = []liveRecord{{Type: "characterData", Target: x, Old: str("was")}}
			if got := nvdaLiveSpoken(tb.b); got != nil {
				t.Errorf("%v: %+v, want nothing", attrs, got)
			}
		}
		tb := newTestBatch()
		root := addEl(tb, 0, "DIV", "block", "aria-live", "polite")
		setNode(tb, root, func(n *liveNode) { n.Editable = true })
		x := addText(tb, root, "typed")
		tb.b.Records = []liveRecord{{Type: "characterData", Target: x, Old: str("")}}
		if got := nvdaLiveSpoken(tb.b); got != nil {
			t.Errorf("editable: %+v, want nothing", got)
		}
	})
	t.Run("content revealed by CSS or <details>", func(t *testing.T) {
		tb := newTestBatch()
		root := addEl(tb, 0, "DIV", "block", "aria-live", "polite")
		addText(tb, root, "Hello")
		toast := addEl(tb, root, "DIV", "block")
		addText(tb, toast, "Saved")
		log := addEl(tb, 0, "DIV", "block", "role", "log")
		details := addEl(tb, log, "DETAILS", "block")
		addText(tb, addEl(tb, details, "SUMMARY", "block"), "More")
		more := addText(tb, details, "Retried twice")
		tb.b.Records = []liveRecord{
			{Type: liveReveal, Target: toast, Attr: "style"},
			{Type: liveReveal, Target: more, Attr: "open"},
		}
		// The details' new text follows its summary's embedded object, so
		// Chromium's guess widens the insertion over it.
		want := []liveSpoken{{Politeness: "polite", Text: "Saved"}, {Politeness: "polite", Text: "More Retried twice"}}
		if got := nvdaLiveSpoken(tb.b); !reflect.DeepEqual(got, want) {
			t.Errorf("%+v, want %+v", got, want)
		}
		// A busy root, and content still not rendered: silent.
		setNode(tb, root, func(n *liveNode) { n.Attrs["aria-busy"] = "true" })
		setNode(tb, details, func(n *liveNode) { n.Visible = false })
		if got := nvdaLiveSpoken(tb.b); got != nil {
			t.Errorf("busy, hidden: %+v, want nothing", got)
		}
	})
	t.Run("a name change", func(t *testing.T) {
		tb := newTestBatch()
		root := addEl(tb, 0, "DIV", "block", "aria-live", "polite")
		button := addEl(tb, root, "BUTTON", "inline-block", "aria-label", "Pause")
		div := addEl(tb, root, "DIV", "block", "aria-label", "Ignored")
		tb.b.Records = []liveRecord{
			{Type: "attributes", Target: button, Attr: "aria-label", Old: str("Play")},
			{Type: "attributes", Target: div, Attr: "aria-label", Old: str("Was")},
		}
		if got, want := nvdaLiveSpoken(tb.b), []liveSpoken{{Politeness: "polite", Text: "Pause"}}; !reflect.DeepEqual(got, want) {
			t.Errorf("%+v, want %+v (a generic div's name isn't spoken)", got, want)
		}
	})
	// Chromium fires no text event on an object whose name changed and
	// doesn't come from contents: the name change alone speaks it.
	t.Run("a name and text change together", func(t *testing.T) {
		for _, c := range []struct {
			name      string
			rootAttrs []string
			tag       string
			label     *string // the aria-label now, nil for none
			rec       bool    // whether the batch changed the aria-label
			old       *string // its value before, nil for none
			want      []string
		}{
			{"name and text", []string{"aria-live", "polite"}, "BUTTON", str("Pause"), true, str("Play"), []string{"Pause"}},
			{"text alone", []string{"aria-live", "polite"}, "BUTTON", nil, false, nil, []string{"Pause"}},
			{"name set where it came from contents", []string{"aria-live", "polite"}, "BUTTON", str("Pause"), true, nil, []string{"Pause"}},
			{"label equal to the old name from contents", []string{"aria-live", "polite"}, "BUTTON", str("Play"), true, nil, []string{"Pause"}},
			{"aria-label removed", []string{"aria-live", "polite"}, "BUTTON", nil, true, str("Play"), []string{"Pause"}},
			{"atomic region", []string{"role", "status"}, "BUTTON", str("Pause"), true, str("Play"), []string{"Now: Pause"}},
			{"additions alone", []string{"aria-live", "polite", "aria-relevant", "additions"}, "BUTTON", str("Pause"), true, str("Play"), nil},
			{"a generic div's text", []string{"aria-live", "polite"}, "DIV", str("Pause"), true, str("Play"), []string{"Pause"}},
		} {
			tb := newTestBatch()
			root := addEl(tb, 0, "DIV", "block", c.rootAttrs...)
			addText(tb, root, "Now: ")
			var attrs []string
			if c.label != nil {
				attrs = []string{"aria-label", *c.label}
			}
			el := addEl(tb, root, c.tag, "inline-block", attrs...)
			x := addText(tb, el, "Pause")
			tb.b.Records = []liveRecord{{Type: "characterData", Target: x, Old: str("Play")}}
			if c.rec {
				tb.b.Records = append(tb.b.Records, liveRecord{Type: "attributes", Target: el, Attr: "aria-label", Old: c.old})
			}
			var want []liveSpoken
			for _, w := range c.want {
				want = append(want, liveSpoken{Politeness: "polite", Text: w})
			}
			if got := nvdaLiveSpoken(tb.b); !reflect.DeepEqual(got, want) {
				t.Errorf("%s: %+v, want %+v", c.name, got, want)
			}
		}
	})
	t.Run("the text in an inline child of the renamed button", func(t *testing.T) {
		for _, tag := range []string{"B", "SPAN"} {
			tb := newTestBatch()
			root := addEl(tb, 0, "DIV", "block", "aria-live", "polite")
			button := addEl(tb, root, "BUTTON", "inline-block", "aria-label", "Pause")
			in := addEl(tb, button, tag, "inline")
			x := addText(tb, in, "Pause")
			tb.b.Records = []liveRecord{
				{Type: "characterData", Target: x, Old: str("Play")},
				{Type: "attributes", Target: button, Attr: "aria-label", Old: str("Play")},
			}
			if got, want := nvdaLiveSpoken(tb.b), []liveSpoken{{Politeness: "polite", Text: "Pause"}}; !reflect.DeepEqual(got, want) {
				t.Errorf("%s: %+v, want %+v", tag, got, want)
			}
		}
	})
	// Inline children join with no space in a name from contents, so the
	// label equals the old name and the text events stay.
	t.Run("a label equal to a name from inline children", func(t *testing.T) {
		tb := newTestBatch()
		root := addEl(tb, 0, "DIV", "block", "aria-live", "polite")
		button := addEl(tb, root, "BUTTON", "inline-block", "aria-label", "Playing")
		in := addEl(tb, button, "B", "inline")
		addText(tb, in, "Play")
		x := addText(tb, button, "ed")
		tb.b.Records = []liveRecord{
			{Type: "characterData", Target: x, Old: str("ing")},
			{Type: "attributes", Target: button, Attr: "aria-label", Old: nil},
		}
		if got, want := nvdaLiveSpoken(tb.b), []liveSpoken{{Politeness: "polite", Text: "Play ed"}}; !reflect.DeepEqual(got, want) {
			t.Errorf("%+v, want %+v (the text, not a name change)", got, want)
		}
	})
	t.Run("a name changed twice in a batch is spoken once", func(t *testing.T) {
		tb := newTestBatch()
		root := addEl(tb, 0, "DIV", "block", "aria-live", "polite")
		button := addEl(tb, root, "BUTTON", "inline-block", "aria-label", "C")
		back := addEl(tb, root, "BUTTON", "inline-block", "aria-label", "A")
		tb.b.Records = []liveRecord{
			{Type: "attributes", Target: button, Attr: "aria-label", Old: str("A")},
			{Type: "attributes", Target: button, Attr: "aria-label", Old: str("B")},
			{Type: "attributes", Target: back, Attr: "aria-label", Old: str("A")},
			{Type: "attributes", Target: back, Attr: "aria-label", Old: str("B")},
		}
		if got, want := nvdaLiveSpoken(tb.b), []liveSpoken{{Politeness: "polite", Text: "C"}}; !reflect.DeepEqual(got, want) {
			t.Errorf("%+v, want %+v (A to B and back is no change)", got, want)
		}
	})
	// The computed name and description are compared, whatever their
	// source: a name from contents isn't spoken (its text events are), a
	// description always is (Chromium's NAMECHANGE, DESCRIPTIONCHANGE).
	polite := func(texts ...string) []liveSpoken {
		var out []liveSpoken
		for _, x := range texts {
			out = append(out, liveSpoken{Politeness: "polite", Text: x})
		}
		return out
	}
	t.Run("an image's alt changed", func(t *testing.T) {
		tb := newTestBatch()
		root := addEl(tb, 0, "DIV", "block", "aria-live", "polite")
		img := addEl(tb, root, "IMG", "inline", "alt", "Done")
		tb.b.Records = []liveRecord{{Type: "attributes", Target: img, Attr: "alt", Old: str("Loading")}}
		if got, want := nvdaLiveSpoken(tb.b), polite("Done"); !reflect.DeepEqual(got, want) {
			t.Errorf("%+v, want %+v", got, want)
		}
		// Behind an aria-label, alt isn't the name.
		setNode(tb, img, func(n *liveNode) { n.Attrs["aria-label"] = "Status" })
		if got := nvdaLiveSpoken(tb.b); got != nil {
			t.Errorf("behind aria-label: %+v, want nothing", got)
		}
	})
	t.Run("a title changed: the description of a button named by its text", func(t *testing.T) {
		tb := newTestBatch()
		root := addEl(tb, 0, "DIV", "block", "aria-live", "polite")
		button := addEl(tb, root, "BUTTON", "inline-block", "title", "New title")
		addText(tb, button, "x")
		tb.b.Records = []liveRecord{{Type: "attributes", Target: button, Attr: "title", Old: str("Old")}}
		if got, want := nvdaLiveSpoken(tb.b), polite("New title"); !reflect.DeepEqual(got, want) {
			t.Errorf("%+v, want %+v", got, want)
		}
		// A title that is the text is no description.
		setNode(tb, button, func(n *liveNode) { n.Attrs["title"] = " x " })
		if got := nvdaLiveSpoken(tb.b); got != nil {
			t.Errorf("title is the text: %+v, want nothing", got)
		}
	})
	t.Run("a title changed: the name of an image with no alt", func(t *testing.T) {
		tb := newTestBatch()
		root := addEl(tb, 0, "DIV", "block", "aria-live", "polite")
		img := addEl(tb, root, "IMG", "inline", "title", "Chart, March")
		tb.b.Records = []liveRecord{{Type: "attributes", Target: img, Attr: "title", Old: str("Chart, February")}}
		if got, want := nvdaLiveSpoken(tb.b), polite("Chart, March"); !reflect.DeepEqual(got, want) {
			t.Errorf("%+v, want %+v", got, want)
		}
	})
	t.Run("aria-describedby set", func(t *testing.T) {
		tb := newTestBatch()
		root := addEl(tb, 0, "DIV", "block", "aria-live", "polite")
		button := addEl(tb, root, "BUTTON", "inline-block", "aria-describedby", "dd")
		addText(tb, button, "Save")
		addText(tb, addEl(tb, root, "SPAN", "inline", "id", "dd"), "old hint")
		tb.b.Records = []liveRecord{{Type: "attributes", Target: button, Attr: "aria-describedby"}}
		if got, want := nvdaLiveSpoken(tb.b), polite("old hint"); !reflect.DeepEqual(got, want) {
			t.Errorf("%+v, want %+v", got, want)
		}
	})
	t.Run("aria-labelledby target's text changed outside the region", func(t *testing.T) {
		tb := newTestBatch()
		label := addEl(tb, 0, "SPAN", "inline", "id", "lbl")
		text := addText(tb, label, "Stop")
		root := addEl(tb, 0, "DIV", "block", "aria-live", "polite")
		button := addEl(tb, root, "BUTTON", "inline-block", "aria-labelledby", "lbl")
		addText(tb, button, "■")
		tb.b.Records = []liveRecord{{Type: "characterData", Target: text, Old: str("Start")}}
		if got, want := nvdaLiveSpoken(tb.b), polite("Stop"); !reflect.DeepEqual(got, want) {
			t.Errorf("%+v, want %+v", got, want)
		}
		// With "text" not relevant, silent.
		setNode(tb, root, func(n *liveNode) { n.Attrs["aria-relevant"] = "additions" })
		if got := nvdaLiveSpoken(tb.b); got != nil {
			t.Errorf("additions only: %+v, want nothing", got)
		}
	})
	t.Run("aria-describedby target's text changed, the target hidden", func(t *testing.T) {
		tb := newTestBatch()
		root := addEl(tb, 0, "DIV", "block", "aria-live", "polite")
		button := addEl(tb, root, "BUTTON", "inline-block", "aria-describedby", "h")
		addText(tb, button, "Pay")
		hint := addEl(tb, root, "SPAN", "inline", "id", "h", "hidden", "")
		text := addText(tb, hint, "Card declined")
		tb.b.Records = []liveRecord{{Type: "characterData", Target: text, Old: str("")}}
		if got, want := nvdaLiveSpoken(tb.b), polite("Card declined"); !reflect.DeepEqual(got, want) {
			t.Errorf("%+v, want %+v", got, want)
		}
	})
	t.Run("aria-label removed: the name falls back to contents", func(t *testing.T) {
		tb := newTestBatch()
		root := addEl(tb, 0, "DIV", "block", "aria-live", "polite")
		button := addEl(tb, root, "BUTTON", "inline-block", "title", "Pause")
		addText(tb, button, "▶")
		tb.b.Records = []liveRecord{{Type: "attributes", Target: button, Attr: "aria-label", Old: str("Play")}}
		if got := nvdaLiveSpoken(tb.b); got != nil {
			t.Errorf("%+v, want nothing", got)
		}
	})
	t.Run("name and description changed together: the description first", func(t *testing.T) {
		tb := newTestBatch()
		root := addEl(tb, 0, "DIV", "block", "aria-live", "polite")
		button := addEl(tb, root, "BUTTON", "inline-block", "aria-label", "Pause", "aria-description", "Playing")
		tb.b.Records = []liveRecord{
			{Type: "attributes", Target: button, Attr: "aria-label", Old: str("Play")},
			{Type: "attributes", Target: button, Attr: "aria-description", Old: str("Stopped")},
		}
		if got, want := nvdaLiveSpoken(tb.b), polite("Playing", "Pause"); !reflect.DeepEqual(got, want) {
			t.Errorf("%+v, want %+v", got, want)
		}
	})
}

// Blink's name and description order (nvdaLiveName, nvdaLiveDescription),
// before the batch and now.
func TestNVDALiveName(t *testing.T) {
	tb := newTestBatch()
	root := addEl(tb, 0, "DIV", "block", "aria-live", "polite")
	lbl := addEl(tb, root, "SPAN", "inline", "id", "lbl")
	addText(tb, lbl, "  ")
	link := addEl(tb, root, "A", "inline", "href", "/x", "aria-labelledby", "lbl", "title", "Opens a page")
	addText(tb, link, "Go ")
	addText(tb, addEl(tb, link, "SPAN", "inline", "aria-hidden", "true"), "→")
	addText(tb, addEl(tb, link, "B", "inline"), "home")
	tb.b.Records = []liveRecord{{Type: "attributes", Target: link, Attr: "title", Old: nil}}
	u := liveUndoOf(tb.b)
	refs := nvdaRefsOf(tb.b, u)
	// The blank label is skipped; the hidden arrow left out of the contents.
	if name, from := nvdaLiveName(tb.b, u, refs, link, false); name != "Go home" || from != nvdaFromContents {
		t.Errorf("name %q from %q, want %q from contents", name, from, "Go home")
	}
	if d := nvdaLiveDescription(tb.b, u, refs, link, false, nvdaFromContents); d != "Opens a page" {
		t.Errorf("description %q, want the title", d)
	}
	if d := nvdaLiveDescription(tb.b, u, refs, link, true, nvdaFromContents); d != "" {
		t.Errorf("description before %q, want none", d)
	}
	// With no href, a link's name isn't from contents: the title is the name.
	setNode(tb, link, func(n *liveNode) { delete(n.Attrs, "href") })
	if name, from := nvdaLiveName(tb.b, u, refs, link, false); name != "Opens a page" || from != nvdaFromTitle {
		t.Errorf("no href: name %q from %q, want the title", name, from)
	}
	if d := nvdaLiveDescription(tb.b, u, refs, link, false, nvdaFromTitle); d != "" {
		t.Errorf("no href: description %q, want none (the title is the name)", d)
	}
}

// White space alone between a log's block messages isn't in Chromium's
// tree, so only the messages appended are inserted; between inline
// elements it stays a space (Blink's CanIgnoreSpace).
func TestNVDAHypertextSpaces(t *testing.T) {
	t.Run("indented log speaks only the additions", func(t *testing.T) {
		tb := newTestBatch()
		root := addEl(tb, 0, "DIV", "block", "role", "log", "aria-relevant", "additions")
		addText(tb, root, "\n  ")
		p1 := addEl(tb, root, "P", "block")
		addText(tb, p1, "Here is revenue.")
		nl := addText(tb, root, "\n")
		p2 := addEl(tb, root, "P", "block")
		addText(tb, p2, "And by product?")
		p3 := addEl(tb, root, "P", "block")
		addText(tb, p3, "Laptops lead.")
		tb.b.Records = []liveRecord{{Type: "childList", Target: root, Added: []int{p2, p3}, Prev: nl}}
		tb.b.Added = []int{p2, p3}
		u := liveUndoOf(tb.b)
		if got, want := nvdaHypertext(tb.b, u, root, true), hyper("#", p1); !reflect.DeepEqual(got, want) {
			t.Errorf("old hypertext %+v, want %+v", got, want)
		}
		if got, want := nvdaHypertext(tb.b, u, root, false), hyper("###", p1, p2, p3); !reflect.DeepEqual(got, want) {
			t.Errorf("hypertext %+v, want %+v", got, want)
		}
		if got, want := nvdaLiveSpoken(tb.b), []liveSpoken{{Politeness: "polite", Text: "And by product? Laptops lead."}}; !reflect.DeepEqual(got, want) {
			t.Errorf("%+v, want %+v", got, want)
		}
	})
	t.Run("kept between inline elements, dropped by blocks", func(t *testing.T) {
		for _, c := range []struct {
			name           string
			before, after  string // the siblings' tags
			display1, disp string
			want           string
			attrs1, attrs2 []string
		}{
			{"spans", "SPAN", "SPAN", "inline", "inline", "# #", nil, nil},
			{"span then block", "SPAN", "DIV", "inline", "block", "##", nil, nil},
			{"inline-block", "SPAN", "BUTTON", "inline", "inline-block", "##", nil, nil},
			{"image", "IMG", "SPAN", "inline", "inline", "# #", nil, nil},
			{"video", "SPAN", "VIDEO", "inline", "inline", "# #", nil, nil},
			{"audio with controls", "SPAN", "AUDIO", "inline", "inline", "# #", nil, nil},
			{"image input", "INPUT", "SPAN", "inline-block", "inline", "# #", []string{"type", "image"}, nil},
			{"plain input", "INPUT", "SPAN", "inline-block", "inline", "##", nil, nil},
			{"role list with a cell", "SPAN", "SPAN", "inline", "inline", "##", nil, []string{"role", "foo cell"}},
		} {
			tb := newTestBatch()
			root := addEl(tb, 0, "DIV", "block")
			a := addEl(tb, root, c.before, c.display1, c.attrs1...)
			if c.before == "SPAN" {
				addText(tb, a, "a")
			}
			addText(tb, root, " ")
			z := addEl(tb, root, c.after, c.disp, c.attrs2...)
			addText(tb, z, "b")
			if got, want := nvdaHypertext(tb.b, liveUndo{}, root, false), hyper(c.want, a, z); !reflect.DeepEqual(got, want) {
				t.Errorf("%s: %+v, want %+v", c.name, got, want)
			}
		}
	})
	t.Run("audio without controls is not laid out", func(t *testing.T) {
		tb := newTestBatch()
		root := addEl(tb, 0, "DIV", "block")
		a := addEl(tb, root, "SPAN", "inline")
		addText(tb, a, "a")
		addText(tb, root, " ")
		addEl(tb, root, "AUDIO", "none")
		if got, want := nvdaHypertext(tb.b, liveUndo{}, root, false), hyper("#", a); !reflect.DeepEqual(got, want) {
			t.Errorf("%+v, want %+v", got, want)
		}
	})
	t.Run("inline whose edge is white space", func(t *testing.T) {
		tb := newTestBatch()
		root := addEl(tb, 0, "DIV", "block")
		a := addEl(tb, root, "SPAN", "inline")
		addText(tb, a, "a ")
		addText(tb, root, " ")
		z := addEl(tb, root, "SPAN", "inline")
		addText(tb, z, "b")
		if got, want := nvdaHypertext(tb.b, liveUndo{}, root, false), hyper("##", a, z); !reflect.DeepEqual(got, want) {
			t.Errorf("%+v, want %+v", got, want)
		}
	})
}

func TestNVDALiveRefsMoved(t *testing.T) {
	str := func(s string) *string { return &s }
	polite := func(texts ...string) []liveSpoken {
		var out []liveSpoken
		for _, s := range texts {
			out = append(out, liveSpoken{Politeness: "polite", Text: s})
		}
		return out
	}
	t.Run("an id moved to another element", func(t *testing.T) {
		tb := newTestBatch()
		wrap := addEl(tb, 0, "SPAN", "inline")
		was := addEl(tb, wrap, "SPAN", "inline")
		addText(tb, was, "Start")
		now := addEl(tb, wrap, "SPAN", "inline", "id", "y")
		addText(tb, now, "Stop")
		root := addEl(tb, 0, "DIV", "block", "aria-live", "polite")
		button := addEl(tb, root, "BUTTON", "inline-block", "aria-labelledby", "y")
		addText(tb, button, "■")
		tb.b.Records = []liveRecord{
			{Type: "attributes", Target: was, Attr: "id", Old: str("y")},
			{Type: "attributes", Target: now, Attr: "id"},
		}
		if got, want := nvdaLiveSpoken(tb.b), polite("Stop"); !reflect.DeepEqual(got, want) {
			t.Errorf("%+v, want %+v", got, want)
		}
	})
	t.Run("the element referred to replaced", func(t *testing.T) {
		tb := newTestBatch()
		wrap := addEl(tb, 0, "SPAN", "inline")
		gone := addNode(tb, 0, liveNode{Type: 1, Tag: "SPAN", Attrs: map[string]string{"id": "y"}, Display: "inline", Children: []int{}})
		addText(tb, gone, "Start")
		now := addEl(tb, wrap, "SPAN", "inline", "id", "y")
		addText(tb, now, "Stop")
		root := addEl(tb, 0, "DIV", "block", "aria-live", "polite")
		button := addEl(tb, root, "BUTTON", "inline-block", "aria-labelledby", "y")
		addText(tb, button, "■")
		tb.b.Records = []liveRecord{{Type: "childList", Target: wrap, Added: []int{now}, Removed: []int{gone}}}
		if got, want := nvdaLiveSpoken(tb.b), polite("Stop"); !reflect.DeepEqual(got, want) {
			t.Errorf("%+v, want %+v", got, want)
		}
	})
	t.Run("a title on an input button is its description", func(t *testing.T) {
		tb := newTestBatch()
		root := addEl(tb, 0, "DIV", "block", "aria-live", "polite")
		input := addEl(tb, root, "INPUT", "inline-block", "type", "button", "value", "Go", "title", "Opens")
		tb.b.Records = []liveRecord{{Type: "attributes", Target: input, Attr: "title"}}
		if got, want := nvdaLiveSpoken(tb.b), polite("Opens"); !reflect.DeepEqual(got, want) {
			t.Errorf("%+v, want %+v", got, want)
		}
		// A text field is editable: silent.
		setNode(tb, input, func(n *liveNode) { n.Attrs["type"] = "text" })
		if got := nvdaLiveSpoken(tb.b); got != nil {
			t.Errorf("text field: %+v, want nothing", got)
		}
	})
	t.Run("a name change drops the text events, spoken or not", func(t *testing.T) {
		tb := newTestBatch()
		root := addEl(tb, 0, "DIV", "block", "aria-live", "polite", "aria-relevant", "additions")
		group := addEl(tb, root, "DIV", "block", "role", "group", "aria-label", "B")
		img := addEl(tb, group, "IMG", "inline", "alt", "pic")
		tb.b.Records = []liveRecord{
			{Type: "attributes", Target: group, Attr: "aria-label", Old: str("A")},
			{Type: "childList", Target: group, Added: []int{img}},
		}
		if got := nvdaLiveSpoken(tb.b); got != nil {
			t.Errorf("additions only: %+v, want nothing", got)
		}
		// A name emptied, text appended.
		tb = newTestBatch()
		root = addEl(tb, 0, "DIV", "block", "aria-live", "polite")
		group = addEl(tb, root, "DIV", "block", "role", "group", "aria-label", "")
		addText(tb, group, "one")
		two := addText(tb, group, " two")
		tb.b.Records = []liveRecord{
			{Type: "attributes", Target: group, Attr: "aria-label", Old: str("x")},
			{Type: "childList", Target: group, Added: []int{two}},
		}
		if got := nvdaLiveSpoken(tb.b); got != nil {
			t.Errorf("name emptied: %+v, want nothing", got)
		}
	})
}
