package session

import (
	"encoding/json"
	"slices"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// The laptop layout reads a laptop key as its command's desktop key (in
// Playwright's key names), leaves keys bound in both layouts alone, and
// unbinds the desktop-only ones.
func TestLayoutKey(t *testing.T) {
	for in, want := range map[string]string{
		"NVDA+l":             "NVDA+ArrowUp",
		"NVDA+a":             "NVDA+ArrowDown",
		"NVDA+Shift+S":       "NVDA+Shift+ArrowUp",
		"CapsLock+Shift+z":   "NVDA+Shift+s",
		"NVDA+ArrowUp":       "Numpad7",
		"NVDA+Shift+.":       "Numpad8",
		"NVDA+Control+End":   "Shift+Numpad9",
		"NVDA+Shift+a":       "NumpadAdd",
		"NVDA+Shift+UpArrow": "NVDA+Numpad8",
		"NVDA+Backspace":     "NVDA+NumpadSubtract",
		"NVDA+PageUp":        "NVDA+Numpad7",
		"Numpad8":            "Numpad8", // both layouts
		"NVDA+F9":            "NVDA+F9",
	} {
		got, unbound := layoutKey(preset.NVDAKeyboardLaptop, parseKey(in))
		if unbound || gestureID(got) != gestureID(parseKey(want)) || got.base != parseKey(want).base {
			t.Errorf("laptop %q = %+v (unbound %v), want %q", in, got, unbound, want)
		}
	}
	if _, unbound := layoutKey(preset.NVDAKeyboardLaptop, parseKey("NVDA+Control+ArrowUp")); !unbound {
		t.Error("NVDA+Control+ArrowUp (desktop-only) is bound in the laptop layout")
	}
	if got, unbound := layoutKey(preset.NVDAKeyboardDesktop, parseKey("NVDA+l")); unbound || got.base != "l" {
		t.Errorf("desktop NVDA+l = %+v", got)
	}
	for k, want := range map[string]reviewCommand{
		"NVDA+Numpad7": reviewModeNext, "Insert+Numpad1": reviewModePrevious, "NVDA+Numpad5": navCurrent,
		"NVDA+Numpad8": navParent, "NVDA+Numpad2": navFirstChild, "NVDA+Numpad4": navPrevious, "NVDA+Numpad6": navNext,
		"NVDA+Numpad3": navNextInFlow, "NVDA+Numpad9": navPreviousInFlow, "NVDA+NumpadSubtract": navToFocus,
		"NVDA+Shift+NumpadSubtract": navMoveFocus, "NVDA+NumpadEnter": reviewActivate, "NVDA+F9": reviewMarkStart,
		"NVDA+Shift+F9": reviewMoveToMark, "NVDA+F10": reviewCopy, "NVDA+Shift+f": reviewFormatting, "NVDA+f": reviewNone,
	} {
		if got := reviewCommandOf(parseKey(k)); got != want {
			t.Errorf("reviewCommandOf(%q) = %v, want %v", k, got, want)
		}
	}
}

// Simple review mode's object navigation skips layout objects (a generic
// wrapper, a paragraph, empty text) and goes through their content.
func TestSimpleReview(t *testing.T) {
	nodes := []cdpAXNode{
		axn("1", "", "RootWebArea", true, "Doc", "2"),
		axn("2", "1", "main", false, "", "3", "5"),
		axn("3", "2", "heading", false, "Title", "4"),
		axn("4", "3", "StaticText", true, "Title"),
		axn("5", "2", "generic", false, "", "6"),
		axn("6", "5", "paragraph", false, "", "7", "8"),
		axn("7", "6", "StaticText", true, "Hello"),
		axn("8", "6", "button", false, "Go", "9"),
		axn("9", "8", "StaticText", true, "Go"),
	}
	for i := range nodes {
		nodes[i].BackendNodeID = i + 1
	}
	buf := vbufFromNodes(nodes, pageDOM{display: map[int]string{2: "block", 3: "block", 4: "block", 6: "block", 7: "block"}}, nil)
	at := func(id string) int {
		for i, n := range buf.nodes {
			if n.ax.NodeID == id {
				return i
			}
		}
		return -1
	}
	name := func(n int) string {
		if n < 0 {
			return "none"
		}
		return buf.nodes[n].ax.NodeID
	}
	for _, c := range []struct {
		desc string
		got  int
		want string
	}{
		{"heading's next skips the wrapper and paragraph", findSimpleNext(buf, at("3"), false, true, false), "7"},
		{"text's next", findSimpleNext(buf, at("7"), false, true, false), "8"},
		{"button's next: none", findSimpleNext(buf, at("8"), false, true, false), "none"},
		{"text's previous", findSimpleNext(buf, at("7"), false, true, true), "3"},
		{"text's parent skips the paragraph and wrapper", simpleParent(buf, at("7")), "2"},
		{"main's parent: the document", simpleParent(buf, at("2")), "1"},
		{"document's parent: none", simpleParent(buf, at("1")), "none"},
		{"main's first child", simpleEdgeChild(buf, at("2"), false), "3"},
		{"main's last child", simpleEdgeChild(buf, at("2"), true), "8"},
		// Simple review mode on: NVDA+Numpad8 / 2 / 4 / 6's steps.
		{"on: heading's next", navSiblingOf(buf, at("3"), false, true), "7"},
		{"on: text's previous", navSiblingOf(buf, at("7"), true, true), "3"},
		{"on: text's parent", navParentOf(buf, at("7"), true), "2"},
		{"on: main's first child", navFirstChildOf(buf, at("2"), true), "3"},
		// Off: the plain tree, layout objects included, siblings only.
		{"off: heading's next: the wrapper", navSiblingOf(buf, at("3"), false, false), "5"},
		{"off: wrapper's first child: the paragraph", navFirstChildOf(buf, at("5"), false), "6"},
		{"off: paragraph's first child: the text", navFirstChildOf(buf, at("6"), false), "7"},
		{"off: text's next", navSiblingOf(buf, at("7"), false, false), "8"},
		{"off: button's next: none, not the parent's", navSiblingOf(buf, at("8"), false, false), "none"},
		{"off: text's previous: none", navSiblingOf(buf, at("7"), true, false), "none"},
		{"off: wrapper's previous: the heading", navSiblingOf(buf, at("5"), true, false), "3"},
		{"off: text's parent: the paragraph", navParentOf(buf, at("7"), false), "6"},
		{"off: paragraph's parent: the wrapper", navParentOf(buf, at("6"), false), "5"},
		{"off: document's parent: none", navParentOf(buf, at("1"), false), "none"},
		{"off: button's first child: its text", navFirstChildOf(buf, at("8"), false), "9"},
		{"off: text's first child: none", navFirstChildOf(buf, at("9"), false), "none"},
	} {
		if name(c.got) != c.want {
			t.Errorf("%s: %s, want %s", c.desc, name(c.got), c.want)
		}
	}
	if presType(buf, at("6")) != presLayout || presType(buf, at("7")) != presContent || presType(buf, at("1")) != presContent {
		t.Error("presentation types: paragraph layout, text and document content")
	}
}

// objectLineInBuffer maps a place in an object's text (object review) to
// the browse mode buffer, where NVDA+Shift+NumpadMinus pressed twice puts
// the browse mode cursor.
func TestObjectLineInBuffer(t *testing.T) {
	nodes := []cdpAXNode{
		axn("1", "", "RootWebArea", true, "Doc", "2", "4"),
		axn("2", "1", "heading", false, "Title", "3"),
		axn("3", "2", "StaticText", true, "Title"),
		axn("4", "1", "paragraph", false, "", "5", "6", "8"),
		axn("5", "4", "StaticText", true, "Read the"),
		axn("6", "4", "link", false, "terms", "7"),
		axn("7", "6", "StaticText", true, "terms"),
		axn("8", "4", "StaticText", true, "first."),
	}
	for i := range nodes {
		nodes[i].BackendNodeID = i + 1
	}
	buf := vbufFromNodes(nodes, pageDOM{display: map[int]string{2: "block", 4: "block"}}, nil)
	link := -1
	for i, n := range buf.nodes {
		if n.ax.NodeID == "6" {
			link = i
		}
	}
	l, off, ok := objectLineInBuffer(buf, link, 0, 2)
	if !ok || lineText(buf.lines[l]) != "Read the terms first." || off != len("Read the ")+2 {
		t.Errorf("got line %d %q offset %d (%v), want the paragraph's line at the link's third character", l, lineText(buf.lines[l]), off, ok)
	}
	if _, _, ok := objectLineInBuffer(buf, link, 1, 0); ok {
		t.Error("a line past the link's text mapped")
	}
	// With simple review mode off the paragraph (layout) is an object
	// NVDA+Numpad8 reaches from the link: its text is the buffer's line.
	para := navParentOf(buf, link, false)
	if para < 0 || buf.nodes[para].ax.NodeID != "4" {
		t.Fatalf("the link's parent with simple review mode off is %d, want the paragraph", para)
	}
	if l, off, ok := objectLineInBuffer(buf, para, 0, 9); !ok || lineText(buf.lines[l]) != "Read the terms first." || off != 9 {
		t.Errorf("paragraph: got line %d %q offset %d (%v), want its line at the link", l, lineText(buf.lines[l]), off, ok)
	}
	if p := navParentOf(buf, link, true); p < 0 || buf.nodes[p].ax.NodeID != "1" {
		t.Errorf("the link's simple parent is %d, want the document", p)
	}

	// A textarea: its lines, each a line of the object's text. Focused,
	// object review reads its text as the field gives it, a line for each
	// line drawn: its line breaks (a blank line too) and where it wraps.
	nodes = []cdpAXNode{
		axn("1", "", "RootWebArea", true, "Doc", "2", "4"),
		axn("2", "1", "paragraph", false, "", "3"),
		axn("3", "2", "StaticText", true, "Before"),
		axn("4", "1", "textbox", false, "Notes", "5"),
		axn("5", "4", "StaticText", true, "First line\nSecond line"),
	}
	if err := json.Unmarshal([]byte(`[{"name":"multiline","value":{"type":"boolean","value":true}},{"name":"editable","value":{"type":"token","value":"plaintext"}}]`), &nodes[3].Properties); err != nil {
		t.Fatal(err)
	}
	for i := range nodes {
		nodes[i].BackendNodeID = i + 1
	}
	buf = vbufFromNodes(nodes, pageDOM{display: map[int]string{2: "block", 4: "inline-block"}}, nil)
	area := -1
	for i, n := range buf.nodes {
		if n.ax.NodeID == "4" {
			area = i
		}
	}
	sub := objectText(buf, area)
	if len(sub.lines) != 2 || lineText(sub.lines[0]) != "First line" || lineText(sub.lines[1]) != "Second line" {
		t.Fatalf("the textarea's object text has %d lines, want its two", len(sub.lines))
	}
	l, off, ok = objectLineInBuffer(buf, area, 1, 3)
	if !ok || lineText(buf.lines[l]) != "Second line" || off != 3 {
		t.Errorf("got line %d %q offset %d (%v), want the textarea's second line at its fourth character", l, lineText(buf.lines[l]), off, ok)
	}
	if _, _, ok := objectLineInBuffer(buf, area, 2, 0); ok {
		t.Error("a line past the textarea's text mapped")
	}
	field := fieldCaret{Text: "First line\n\nwraps here", Wraps: []int{18}}
	sub = fieldReviewText(buf, area, field)
	var got []string
	for _, line := range sub.lines {
		got = append(got, lineText(line))
	}
	if want := []string{"First line", "", "wraps ", "here"}; !slices.Equal(got, want) {
		t.Errorf("the focused textarea's review lines = %q, want %q", got, want)
	}
	for _, c := range []struct{ pos, line, off int }{{0, 0, 0}, {10, 0, 10}, {11, 1, 0}, {14, 2, 2}, {18, 3, 0}, {22, 3, 4}} {
		if l, off := fieldReviewPos([]rune(field.Text), field.Wraps, c.pos); l != c.line || off != c.off {
			t.Errorf("caret %d: review line %d offset %d, want %d, %d", c.pos, l, off, c.line, c.off)
		}
	}
}
