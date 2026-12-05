package session

import (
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
	} {
		if name(c.got) != c.want {
			t.Errorf("%s: %s, want %s", c.desc, name(c.got), c.want)
		}
	}
	if presType(buf, at("6")) != presLayout || presType(buf, at("7")) != presContent || presType(buf, at("1")) != presContent {
		t.Error("presentation types: paragraph layout, text and document content")
	}
}

// The navigator object has Chromium's focused state when it is the focus
// (the focused element's active descendant, when it has one), or a selected
// option whose single-selection list box is a child of the focus.
func TestObjectFocused(t *testing.T) {
	nodes := []cdpAXNode{
		axn("1", "", "RootWebArea", true, "Doc", "2", "6"),
		axn("2", "1", "combobox", false, "Fruit", "3"),
		axn("3", "2", "listbox", false, "", "4", "5"),
		axn("4", "3", "option", false, "Apple"),
		axn("5", "3", "option", false, "Pear"),
		axn("6", "1", "link", false, "Home"),
	}
	for i := range nodes {
		nodes[i].BackendNodeID = i + 1
	}
	buf := vbufFromNodes(nodes, pageDOM{}, nil)
	at := func(id string) int {
		for i, n := range buf.nodes {
			if n.ax.NodeID == id {
				return i
			}
		}
		t.Fatalf("no node %s", id)
		return -1
	}
	yes, no := true, false
	buf.nodes[at("4")].field.Selected, buf.nodes[at("5")].field.Selected = &yes, &no
	a := &announcer{}
	if objectFocused(a, buf, at("6")) {
		t.Error("nothing focused: focused")
	}
	a.last = &preset.FocusedElement{NodeID: 6}
	if !objectFocused(a, buf, at("6")) || objectFocused(a, buf, at("2")) {
		t.Error("the focused link: want only it focused")
	}
	a.last = &preset.FocusedElement{NodeID: 2}
	if !objectFocused(a, buf, at("2")) || !objectFocused(a, buf, at("4")) || objectFocused(a, buf, at("5")) {
		t.Error("focused combo box: want it and its list's selected option focused, not the other")
	}
	buf.nodes[at("3")].field.Multiselectable = true
	if objectFocused(a, buf, at("4")) {
		t.Error("a multi-selection list's option mirrors focus")
	}
	a.last = &preset.FocusedElement{NodeID: 3, ActiveDescendant: &preset.ActiveDescendant{NodeID: 5}}
	if !objectFocused(a, buf, at("5")) || objectFocused(a, buf, at("3")) {
		t.Error("active descendant: want it focused, not the list")
	}
}
