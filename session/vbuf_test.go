package session

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// withAXProp is n with property name set to v, as Chromium sends it.
func withAXProp(t *testing.T, n cdpAXNode, name string, v any) cdpAXNode {
	t.Helper()
	data, err := json.Marshal(map[string]any{"properties": []any{map[string]any{"name": name, "value": map[string]any{"value": v}}}})
	if err != nil {
		t.Fatal(err)
	}
	var p cdpAXNode
	if err := json.Unmarshal(data, &p); err != nil {
		t.Fatal(err)
	}
	n.Properties = append(n.Properties, p.Properties...)
	return n
}

// The browse mode document focus is in is NVDA's: a dialog in the page (or
// in another dialog's document) has its own, a dialog in an application
// none; a role="document" in an application has its own unless it is
// editable (Chromium leaves it without READONLY) or enableOnPageLoad is
// off; NVDA+Space makes the innermost application or dialog in an
// application one. VoiceOver's buffer keeps its own rule.
func TestDocRoot(t *testing.T) {
	tree := func() []cdpAXNode {
		return []cdpAXNode{
			axn("1", "", "RootWebArea", true, "Page", "2", "10"),
			axn("2", "1", "application", false, "Mail", "3", "6", "8"),
			axn("3", "2", "document", false, "Message", "4", "5", "7", "9"),
			axn("4", "3", "paragraph", false, "", "41"),
			axn("41", "4", "StaticText", true, "Hi"),
			axn("5", "3", "button", false, "Reply"),
			axn("7", "3", "dialog", false, "Inner", "71"),
			axn("71", "7", "button", false, "Close inner"),
			axn("9", "3", "application", false, "Widget", "91"),
			axn("91", "9", "button", false, "Tool"),
			axn("6", "2", "dialog", false, "D", "61"),
			axn("61", "6", "button", false, "OK"),
			axn("8", "2", "document", false, "Draft", "81"),
			axn("81", "8", "paragraph", false, "", "82"),
			axn("82", "81", "StaticText", true, "Typing"),
			axn("10", "1", "dialog", false, "Settings", "11", "12"),
			axn("11", "10", "button", false, "Save"),
			axn("12", "10", "application", false, "Map", "13"),
			axn("13", "12", "button", false, "Zoom"),
		}
	}
	off := preset.NVDADefaults()
	off.EnableOnPageLoad = false
	for _, c := range []struct {
		name      string
		focused   string
		forceApp  bool
		set       *preset.NVDASettings
		voiceOver bool
		want      string
	}{
		{"nothing focused", "", false, nil, false, "1"},
		{"the document in the application", "3", false, nil, false, "3"},
		{"a button in it", "5", false, nil, false, "3"},
		{"a dialog in the application", "61", false, nil, false, "1"},
		{"NVDA+Space in that dialog", "61", true, nil, false, "6"},
		{"a dialog in the inner document", "71", false, nil, false, "7"},
		{"an application in the inner document", "91", false, nil, false, "1"},
		{"an editable document in the application", "82", false, nil, false, "1"},
		{"the application", "2", false, nil, false, "1"},
		{"NVDA+Space in the application", "2", true, nil, false, "2"},
		{"a dialog in the page", "11", false, nil, false, "10"},
		{"an application in that dialog", "13", false, nil, false, "1"},
		{"the document with enableOnPageLoad off", "5", false, &off, false, "1"},
		{"NVDA+Space there", "5", true, &off, false, "3"},
		{"VoiceOver: a dialog in the application", "61", false, nil, true, "6"},
		{"VoiceOver: the inner document", "5", false, nil, true, "1"},
	} {
		nodes := tree()
		for i := range nodes {
			nodes[i].BackendNodeID = i + 1
			if nodes[i].NodeID == c.focused {
				nodes[i] = withAXProp(t, nodes[i], "focused", true)
			}
			if nodes[i].NodeID == "8" || nodes[i].NodeID == "81" {
				nodes[i] = withAXProp(t, nodes[i], "editable", "richtext")
			}
		}
		buf := vbufFromNodesFor(nodes, pageDOM{}, c.set, c.forceApp, c.voiceOver)
		if got := buf.nodes[buf.root].ax.NodeID; got != c.want {
			t.Errorf("%s: root %s, want %s", c.name, got, c.want)
		}
	}
}

// docOf follows NVDA's browse mode documents down from the page.
func TestDocOf(t *testing.T) {
	l := func(role string) docLevel { return docLevel{role: role} }
	for _, c := range []struct {
		chain    []docLevel
		force    bool
		wantRoot int
		wantIn   bool
	}{
		{nil, false, -1, true},
		{[]docLevel{l("main"), l("button")}, false, -1, true},
		{[]docLevel{l("dialog"), l("button")}, false, 0, true},
		{[]docLevel{l("dialog"), l("dialog"), l("button")}, false, 1, true},
		{[]docLevel{l("application"), l("button")}, false, -1, false},
		{[]docLevel{l("application"), l("dialog"), l("button")}, false, -1, false},
		{[]docLevel{l("application"), l("document"), l("button")}, false, 1, true},
		{[]docLevel{l("application"), l("document"), l("dialog"), l("button")}, false, 2, true},
		{[]docLevel{l("application"), {role: "document", editable: true}, l("paragraph")}, false, -1, false},
		{[]docLevel{l("document"), l("button")}, false, -1, true}, // part of the page's
		{[]docLevel{l("dialog"), l("application"), l("document")}, false, 2, true},
		{[]docLevel{l("embeddedObject")}, false, -1, false},
		{[]docLevel{l("application"), l("graphics-document"), l("button")}, false, 1, true},
		{[]docLevel{l("application"), {role: "document", disabled: true}, l("button")}, false, -1, false},
		{[]docLevel{l("application"), l("button")}, true, 0, true},
	} {
		root, in := docOf(c.chain, c.force, true)
		if root != c.wantRoot || in != c.wantIn {
			t.Errorf("docOf(%v, %v) = %d, %v, want %d, %v", c.chain, c.force, root, in, c.wantRoot, c.wantIn)
		}
	}
}

// An aria-details target's kinds: Chrome's details-roles (NVDA's object
// speech) and NVDA's page buffer (browse mode). The buffer learns a
// target's role only when it comes after the element; a group or region
// holding a comment is "comment" to Chrome alone.
func TestVbufDetails(t *testing.T) {
	nodes := []cdpAXNode{
		axn("1", "", "RootWebArea", true, "", "2", "3", "4", "5", "7", "8", "9", "10", "14", "16"),
		axn("2", "1", "comment", false, "Earlier"),
		axn("3", "1", "button", false, "Save"),
		axn("4", "1", "comment", false, "Later"),
		axn("5", "1", "group", false, "", "6"),
		axn("6", "5", "comment", false, "Inside"),
		axn("7", "1", "doc-footnote", false, "Note"),
		axn("8", "1", "definition", false, "Term"),
		axn("9", "1", "generic", false, "Plain"),
		axn("10", "1", "region", false, "Deep", "11"),
		axn("11", "10", "group", false, "", "12"),
		axn("12", "11", "group", false, "", "13"),
		axn("13", "12", "group", false, "", "131"),
		axn("131", "13", "comment", false, "Too deep"),
		axn("14", "1", "group", false, "Thread", "15"),
		axn("15", "14", "comment", false, "Reply"),
		axn("16", "1", "generic", false, "Menu"),
	}
	id := map[string]int{}
	for i := range nodes {
		nodes[i].BackendNodeID = i + 1
		id[nodes[i].NodeID] = i + 1
	}
	ids := func(n ...string) []int {
		var out []int
		for _, s := range n {
			out = append(out, id[s])
		}
		return out
	}
	buf := vbufFromNodes(nodes, pageDOM{popover: map[int]bool{id["16"]: true}}, nil)
	save := buf.byBackend[id["3"]]
	for _, c := range []struct {
		label         string
		origin        int
		targets       []int
		chrome, nvBuf []string
	}{
		{"comment after", save, ids("4"), []string{"comment"}, []string{"comment"}},
		{"comment before", save, ids("2"), []string{"comment"}, []string{""}},
		{"group holding a comment", save, ids("5"), []string{"comment"}, []string{""}},
		{"comment 4 levels down", save, ids("10"), []string{"*"}, []string{""}},
		{"footnote, comment, plain div", save, ids("7", "4", "9"), []string{"*", "comment", "doc-footnote"}, []string{"doc-footnote", "comment", ""}},
		{"definition and plain div", save, ids("8", "9"), []string{"*", "definition"}, []string{""}},
		{"popover", save, ids("16"), []string{"popover"}, []string{""}},
		{"before and after", save, ids("2", "4"), []string{"comment"}, []string{"", "comment"}},
		{"not in the tree", save, []int{999}, nil, []string{""}},
		// A target inside its origin is there both as the origin is filled
		// and as it is: "unknown" and its role.
		{"inside", buf.byBackend[id["14"]], ids("15"), []string{"comment"}, []string{"", "comment"}},
	} {
		if got := chromeDetails(buf, c.targets); !reflect.DeepEqual(got, c.chrome) {
			t.Errorf("%s: details-roles %q, want %q", c.label, got, c.chrome)
		}
		if got := bufferDetails(buf, c.origin, c.targets); !reflect.DeepEqual(got, c.nvBuf) {
			t.Errorf("%s: buffer %q, want %q", c.label, got, c.nvBuf)
		}
	}
	// As NVDA speaks them: Chrome's on focus, the buffer's in browse mode.
	f := preset.BrowseField{Role: "button", Content: "Save", AXState: preset.AXState{Details: chromeDetails(buf, ids("2"))}, BufferDetails: bufferDetails(buf, save, ids("2"))}
	if got, want := preset.NVDABrowseEnter(nil, nil, f, preset.BrowseCaret), []string{"button", "has details", "Save"}; !reflect.DeepEqual(got, want) {
		t.Errorf("browse mode, comment before = %q, want %q", got, want)
	}
	fe := &preset.FocusedElement{Role: &f.Role, Name: &f.Content, AXState: f.AXState}
	if got, want := preset.AnnounceNVDA(nil, nil, fe, nil), []string{"Save", "button", "has comment"}; !reflect.DeepEqual(got, want) {
		t.Errorf("focus, comment before = %q, want %q", got, want)
	}
}
