package session

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// fieldChildrenNodes is a heading named by its content holding a focusable
// role="button" <div> named by its aria-label, between two buttons, then a
// heading with only text in it.
func fieldChildrenNodes(t *testing.T) []cdpAXNode {
	t.Helper()
	const raw = `[
	{"nodeId":"1","backendDOMNodeId":1,"role":{"type":"internalRole","value":"RootWebArea"},"childIds":["2","4","7","9"]},
	{"nodeId":"2","backendDOMNodeId":2,"parentId":"1","role":{"type":"role","value":"button"},
	 "name":{"value":"Back to documents","sources":[{"type":"attribute","attribute":"aria-label","value":{"value":"Back to documents"}}]},
	 "properties":[{"name":"focusable","value":{"value":true}}],"childIds":["3"]},
	{"nodeId":"3","backendDOMNodeId":3,"parentId":"2","role":{"type":"internalRole","value":"StaticText"},"name":{"value":"←"}},
	{"nodeId":"4","backendDOMNodeId":4,"parentId":"1","role":{"type":"role","value":"heading"},
	 "name":{"value":"Rename document Audit walkthrough document"},
	 "properties":[{"name":"level","value":{"value":1}}],"childIds":["5"]},
	{"nodeId":"5","backendDOMNodeId":5,"parentId":"4","role":{"type":"role","value":"button"},
	 "name":{"value":"Rename document Audit walkthrough document","sources":[{"type":"attribute","attribute":"aria-label","value":{"value":"Rename document Audit walkthrough document"}}]},
	 "properties":[{"name":"focusable","value":{"value":true}}],"childIds":["6"]},
	{"nodeId":"6","backendDOMNodeId":6,"parentId":"5","role":{"type":"internalRole","value":"StaticText"},"name":{"value":"Audit walkthrough document"}},
	{"nodeId":"7","backendDOMNodeId":7,"parentId":"1","role":{"type":"role","value":"button"},"name":{"value":"Cancel"},
	 "properties":[{"name":"focusable","value":{"value":true}}],"childIds":["8"]},
	{"nodeId":"8","backendDOMNodeId":8,"parentId":"7","role":{"type":"internalRole","value":"StaticText"},"name":{"value":"Cancel"}},
	{"nodeId":"9","backendDOMNodeId":9,"parentId":"1","role":{"type":"role","value":"heading"},"name":{"value":"Plain"},
	 "properties":[{"name":"level","value":{"value":2}}],"childIds":["10"]},
	{"nodeId":"10","backendDOMNodeId":10,"parentId":"9","role":{"type":"internalRole","value":"StaticText"},"name":{"value":"Plain"}}
	]`
	var nodes []cdpAXNode
	if err := json.Unmarshal([]byte(raw), &nodes); err != nil {
		t.Fatal(err)
	}
	return nodes
}

var fieldChildrenDisplay = map[int]string{2: "inline-block", 4: "block", 5: "block", 7: "inline-block", 9: "block"}

// A focusable element inside a single-line field whose name is its content
// (a heading) has a line of its own in NVDA's buffer, inside the field: by
// line, the heading's role and level come first; on focus and quick
// navigation, after the button. A heading with nothing focusable in it is
// one piece, as before; so is VoiceOver's buffer's.
func TestVbufFocusableInHeading(t *testing.T) {
	nodes := fieldChildrenNodes(t)
	buf := vbufFromNodes(nodes, pageDOM{display: fieldChildrenDisplay}, nil)
	var lines []string
	for _, l := range buf.lines {
		lines = append(lines, lineText(l))
	}
	if want := []string{"Back to documents", "Rename document Audit walkthrough document", "Cancel", "Plain"}; !reflect.DeepEqual(lines, want) {
		t.Fatalf("lines = %q, want %q", lines, want)
	}
	button, heading, plain := buf.byBackend[5], buf.byBackend[4], buf.byBackend[9]
	if l, ok := buf.lineOf[button]; !ok || l != 1 || buf.lines[1].segs[0].node != button || !buf.lines[1].segs[0].field {
		t.Errorf("the heading's button: line %d (%v), segments %+v", l, ok, buf.lines[1].segs)
	}
	if !buf.nodes[heading].encloses || buf.nodes[plain].encloses {
		t.Errorf("encloses: heading %v, plain heading %v", buf.nodes[heading].encloses, buf.nodes[plain].encloses)
	}
	if got := buf.stackOf(button); !reflect.DeepEqual(got, []int{heading}) {
		t.Errorf("stackOf(button) = %v, want the heading", got)
	}
	byLine := []string{"heading", "level 1", "button", "Rename document Audit walkthrough document"}
	items, stack := speakSegs(nil, buf, buf.lines[1].segs, nil, preset.BrowseCaret, nil)
	if !reflect.DeepEqual(items, byLine) {
		t.Errorf("by line = %q, want %q", items, byLine)
	}
	// Read again from inside it (NVDA+ArrowUp): the heading again
	// (speakWithinForLine).
	if items, _ := speakSegs(nil, buf, buf.lines[1].segs, stack, preset.BrowseCaret, nil); !reflect.DeepEqual(items, byLine) {
		t.Errorf("by line from inside = %q, want %q", items, byLine)
	}
	// Leaving it says nothing.
	if items, _ := speakSegs(nil, buf, buf.lines[2].segs, stack, preset.BrowseCaret, nil); !reflect.DeepEqual(items, []string{"button", "Cancel"}) {
		t.Errorf("next line = %q", items)
	}
	focus := []string{"Rename document Audit walkthrough document", "button", "heading", "level 1"}
	for _, from := range [][]int{nil, stack} {
		if items, _ := speakSegs(nil, buf, buf.lines[1].segs, from, preset.BrowseQuickNav, nil); !reflect.DeepEqual(items, focus) {
			t.Errorf("quick navigation from %v = %q, want %q", from, items, focus)
		}
	}
	// By character, the heading is entered as a field, without its text.
	if got := detailStack(buf, 1, 0); !reflect.DeepEqual(got, []int{heading, button}) {
		t.Errorf("detailStack = %v, want heading and button", got)
	}
	if items, _ := speakSegs(nil, buf, buf.lines[3].segs, nil, preset.BrowseCaret, nil); !reflect.DeepEqual(items, []string{"heading", "level 2", "Plain"}) {
		t.Errorf("plain heading = %q", items)
	}

	vo := vbufFromNodesFor(nodes, pageDOM{display: fieldChildrenDisplay}, nil, false, true)
	if _, ok := vo.lineOf[vo.byBackend[5]]; ok || vo.nodes[vo.byBackend[4]].encloses {
		t.Errorf("VoiceOver's buffer laid the heading's children out")
	}
}

// A heading with an explicit name keeps its children out of NVDA's buffer
// (gecko_ia2's renderChildren is false for nameIsContent && nameIsExplicit),
// a focusable element in it too.
func TestVbufFocusableInNamedHeading(t *testing.T) {
	nodes := fieldChildrenNodes(t)
	if err := json.Unmarshal([]byte(`{"value":"Title","sources":[{"type":"attribute","attribute":"aria-label","value":{"value":"Title"}}]}`), &nodes[3].Name); err != nil {
		t.Fatal(err)
	}
	buf := vbufFromNodes(nodes, pageDOM{display: fieldChildrenDisplay}, nil)
	if _, ok := buf.lineOf[buf.byBackend[5]]; ok || buf.nodes[buf.byBackend[4]].encloses {
		t.Errorf("an explicitly named heading laid its children out")
	}
}
