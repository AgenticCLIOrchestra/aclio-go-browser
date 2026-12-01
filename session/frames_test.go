package session

import (
	"reflect"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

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
	buf := vbufFromNodes(nodes, display)
	var lines []string
	for _, l := range buf.lines {
		lines = append(lines, lineText(l))
	}
	if want := []string{"Before", "Pay now", "After"}; !reflect.DeepEqual(lines, want) {
		t.Fatalf("lines = %q, want %q", lines, want)
	}
	if items, _ := speakSegs(buf, buf.lines[1].segs, nil, preset.BrowseCaret); !reflect.DeepEqual(items, []string{"Pay", "frame", "button", "Pay now"}) {
		t.Errorf("into the frame = %q", items)
	}
	_, stack := speakSegs(buf, buf.lines[1].segs, nil, preset.BrowseCaret)
	if items, _ := speakSegs(buf, buf.lines[2].segs, stack, preset.BrowseCaret); !reflect.DeepEqual(items, []string{"out of frame", "After"}) {
		t.Errorf("out of the frame = %q", items)
	}
}
