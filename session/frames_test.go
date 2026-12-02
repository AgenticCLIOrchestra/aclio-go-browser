package session

import (
	"reflect"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// NVDA's same page link: the page's address but for the scheme and
// fragment, on the web or a file, with no "/" in the fragment.
func TestIsSamePage(t *testing.T) {
	for link, want := range map[string]bool{
		"https://a.test/p#top":     true,
		"http://a.test/p":          true, // the scheme doesn't count
		"https://a.test/p":         true,
		"https://a.test/p?q=1#top": false,
		"https://a.test/other#top": false,
		"https://a.test/p#/route":  false,
		"mailto:x@a.test":          false,
		"":                         false,
	} {
		if got := isSamePage(link, "https://a.test/p#intro"); got != want {
			t.Errorf("isSamePage(%q) = %v, want %v", link, got, want)
		}
	}
	for v, want := range map[string]string{"page": "page", " STEP ": "step", "true": "true", "yes": "true", "false": "", "": ""} {
		if got := ariaCurrent(v); got != want {
			t.Errorf("ariaCurrent(%q) = %q, want %q", v, got, want)
		}
	}
}

// An iframe's tree goes inside its <iframe>'s node, its ids prefixed so they
// don't clash with the page's; the buffer reads it as a frame container,
// whose document is layout.
func TestGraftFrame(t *testing.T) {
	page := []cdpAXNode{
		axn("1", "", "RootWebArea", true, "Outer", "2", "3", "4"),
		axn("2", "1", "StaticText", true, "Before"),
		axn("3", "1", "Iframe", true, "Pay"),
		axn("4", "1", "StaticText", true, "After"),
	}
	frame := []cdpAXNode{
		axn("1", "", "RootWebArea", true, "Card", "2"),
		axn("2", "1", "button", false, "Pay now", "3"),
		axn("3", "2", "StaticText", true, "Pay now"),
	}
	for i := range page {
		page[i].BackendNodeID = 10 + i
	}
	// The <iframe>'s name is its title, an explicit name NVDA always says.
	page[2].Name.Sources = []cdpNameSource{{Type: "attribute", Attribute: "title", Value: &struct {
		Value string `json:"value"`
	}{"Pay"}}}
	for i := range frame {
		frame[i].BackendNodeID = 20 + i
	}
	nodes := graftFrame(page, frame, 12, "f0:")
	if len(nodes) != 7 || nodes[4].NodeID != "f0:1" || nodes[4].ParentID != "3" || nodes[5].ParentID != "f0:1" ||
		!reflect.DeepEqual(nodes[2].ChildIDs, []string{"f0:1"}) || !reflect.DeepEqual(nodes[5].ChildIDs, []string{"f0:3"}) {
		t.Fatalf("grafted = %+v", nodes)
	}
	if again := graftFrame(page, frame, 99, "f1:"); len(again) != len(page) {
		t.Errorf("a frame whose <iframe> isn't in the tree was added: %d nodes", len(again))
	}

	display := map[int]string{10: "block", 12: "inline", 21: "inline-block"}
	buf := vbufFromNodes(nodes, pageDOM{display: display}, nil)
	var lines []string
	for _, l := range buf.lines {
		lines = append(lines, lineText(l))
	}
	if want := []string{"Before", "Pay now", "After"}; !reflect.DeepEqual(lines, want) {
		t.Fatalf("lines = %q, want %q", lines, want)
	}
	if items, _ := speakSegs(nil, buf, buf.lines[1].segs, nil, preset.BrowseCaret, nil); !reflect.DeepEqual(items, []string{"Pay", "frame", "button", "Pay now"}) {
		t.Errorf("into the frame = %q", items)
	}
	_, stack := speakSegs(nil, buf, buf.lines[1].segs, nil, preset.BrowseCaret, nil)
	if items, _ := speakSegs(nil, buf, buf.lines[2].segs, stack, preset.BrowseCaret, nil); !reflect.DeepEqual(items, []string{"out of frame", "After"}) {
		t.Errorf("out of the frame = %q", items)
	}
}
