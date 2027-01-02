package session

import (
	"encoding/json"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// editorFields gives the nodes inside the editor the fields of NVDA's
// editor object (its compound text), not the browse mode buffer's: no list
// count, clickable, aria-current or placeholder; a non-editable button in
// an editable parent (NVDA #16631) shows its name as its content. The
// editor's own field and what is outside it are left as they are.
func TestEditorFields(t *testing.T) {
	ax := func(editable bool) cdpAXNode {
		var n cdpAXNode
		js := `{"properties":[]}`
		if editable {
			js = `{"properties":[{"name":"editable","value":{"value":"richtext"}}]}`
		}
		if err := json.Unmarshal([]byte(js), &n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	cur, ph := "page", "Type here"
	full := func(role string) preset.BrowseField {
		return preset.BrowseField{Role: role, Items: 2, Clickable: true, AXState: preset.AXState{Current: &cur, Placeholder: &ph}}
	}
	chip := full("button")
	chip.Name, chip.Content = "alice@example.com", "Alice"
	buf := &vbuf{nodes: []vbufNode{
		{parent: -1, field: full("list")},                  // 0: outside the editor
		{parent: -1, ax: ax(true), field: full("textbox")}, // 1: the editor
		{parent: 1, ax: ax(true), field: full("list")},     // 2: a list in it
		{parent: 2, ax: ax(true), field: full("listitem")}, // 3: its item
		{parent: 1, ax: ax(false), field: chip},            // 4: an address chip
		{parent: 1, ax: ax(true), field: full("button")},   // 5: an editable button
	}}
	buf.nodes[5].field.Name, buf.nodes[5].field.Content = "Name", "Text"
	buf.lines = []vbufLine{{segs: []vbufSeg{{node: 4, text: "Alice", field: true}}}}
	editorFields(buf, 1)
	for _, i := range []int{0, 1} {
		if f := buf.nodes[i].field; f.Items != 2 || !f.Clickable || f.Current == nil || f.Placeholder == nil {
			t.Errorf("node %d outside the editor or the editor changed: %+v", i, f)
		}
	}
	for _, i := range []int{2, 3, 4, 5} {
		if f := buf.nodes[i].field; f.Items != 0 || f.Clickable || f.Current != nil || f.Placeholder != nil {
			t.Errorf("node %d inside the editor kept the buffer's fields: %+v", i, f)
		}
	}
	if f := buf.nodes[4].field; f.Content != "alice@example.com" || buf.lines[0].segs[0].text != "Alice" {
		t.Errorf("chip: content %q, line %q, want its name said and its text kept as Alice", f.Content, buf.lines[0].segs[0].text)
	}
	if f := buf.nodes[5].field; f.Content != "Text" {
		t.Errorf("editable button: content %q, want its text kept", f.Content)
	}
}
