package session

import (
	"reflect"
	"testing"
)

// A batch as the page queues it: integer node ids as object keys, an
// attribute that wasn't there as a null old value, and a detached node
// without styles.
func TestDecodeLiveBatch(t *testing.T) {
	got, err := decodeLiveBatch(`{
  "records": [
    {"type": "childList", "target": 3, "added": [5], "removed": [4], "prev": 0, "next": 0},
    {"type": "attributes", "target": 2, "attr": "aria-busy", "old": null},
    {"type": "characterData", "target": 5, "old": "2"}
  ],
  "nodes": {
    "1": {"t": 1, "parent": 0, "connected": true, "partial": true, "tag": "BODY", "attrs": {},
          "editable": false, "focusable": false, "display": "block", "visibility": "visible", "visible": true, "modal": false},
    "2": {"t": 1, "parent": 1, "connected": true, "children": [3], "tag": "DIV", "attrs": {"role": "status", "aria-busy": "false"},
          "editable": false, "focusable": false, "display": "block", "visibility": "visible", "visible": true, "modal": false},
    "3": {"t": 1, "parent": 2, "connected": true, "children": [5], "tag": "SPAN", "attrs": {},
          "editable": false, "focusable": false, "display": "inline", "visibility": "visible", "visible": true, "modal": false},
    "4": {"t": 3, "parent": 0, "connected": false, "children": [], "data": "2"},
    "5": {"t": 3, "parent": 3, "connected": true, "children": [], "data": "3"}
  },
  "focus": 0,
  "truncated": false
}`)
	if err != nil {
		t.Fatal(err)
	}
	two := "2"
	want := liveBatch{
		Records: []liveRecord{
			{Type: "childList", Target: 3, Added: []int{5}, Removed: []int{4}},
			{Type: "attributes", Target: 2, Attr: "aria-busy"},
			{Type: "characterData", Target: 5, Old: &two},
		},
		Nodes: map[int]liveNode{
			1: {Type: 1, Connected: true, Partial: true, Tag: "BODY", Attrs: map[string]string{},
				Display: "block", Visibility: "visible", Visible: true},
			2: {Type: 1, Parent: 1, Connected: true, Children: []int{3}, Tag: "DIV",
				Attrs: map[string]string{"role": "status", "aria-busy": "false"}, Display: "block", Visibility: "visible", Visible: true},
			3: {Type: 1, Parent: 2, Connected: true, Children: []int{5}, Tag: "SPAN", Attrs: map[string]string{},
				Display: "inline", Visibility: "visible", Visible: true},
			4: {Type: 3, Children: []int{}, Data: "2"},
			5: {Type: 3, Parent: 3, Connected: true, Children: []int{}, Data: "3"},
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("decoded\n%+v\nwant\n%+v", got, want)
	}
	if _, err := decodeLiveBatch(`{"records": [`); err == nil {
		t.Error("decoding broken JSON succeeded")
	}
}
