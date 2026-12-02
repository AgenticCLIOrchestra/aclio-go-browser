package session

import (
	"reflect"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// Chromium's click action: only for a role with no action of its own, not
// disabled or editable, not the document.
func TestClickAction(t *testing.T) {
	for _, c := range []struct {
		f        preset.BrowseField
		internal string
		want     bool
	}{
		{preset.BrowseField{Role: "generic"}, "", true},
		{preset.BrowseField{Role: "heading"}, "", true},
		{preset.BrowseField{Role: "listitem"}, "", true},
		{preset.BrowseField{Role: "button"}, "", false},
		{preset.BrowseField{Role: "link"}, "", false},
		{preset.BrowseField{Role: "checkbox"}, "", false},
		{preset.BrowseField{Role: "textbox"}, "", false},
		{preset.BrowseField{Role: "generic", Editable: true}, "", false},
		{preset.BrowseField{Role: "generic", AXState: preset.AXState{Disabled: true}}, "", false},
		{preset.BrowseField{Role: ""}, "RootWebArea", false},
		{preset.BrowseField{Role: ""}, "DisclosureTriangle", false},
		{preset.BrowseField{Role: ""}, "LabelText", false},
	} {
		if got := clickAction(c.f, c.internal); got != c.want {
			t.Errorf("clickAction(%q, %q) = %v", c.f.Role, c.internal, got)
		}
	}
}

// The outermost clickable entered says "clickable" when it is layout; one
// that isn't (a heading) keeps the ones inside quiet; reportClickable off,
// nothing.
func TestClickableSpeech(t *testing.T) {
	buf := &vbuf{nodes: []vbufNode{
		{field: preset.BrowseField{Clickable: true}, cat: preset.BrowseLayout},
		{field: preset.BrowseField{Clickable: true}, cat: preset.BrowseLayout},
		{field: preset.BrowseField{Role: "heading", Clickable: true}, cat: preset.BrowseSingleLine},
		{field: preset.BrowseField{}, cat: preset.BrowseLayout},
	}}
	say := func(nodes ...int) []string {
		in := false
		var out []string
		for _, n := range nodes {
			out = append(out, clickableSpeech(nil, buf, n, &in)...)
		}
		return out
	}
	if got := say(3, 0, 1); !reflect.DeepEqual(got, []string{"clickable"}) {
		t.Errorf("outer and inner = %q", got)
	}
	if got := say(2, 1); got != nil {
		t.Errorf("inside a clickable heading = %q", got)
	}
	off := preset.NVDADefaults()
	off.ReportClickable = false
	buf.settings = &off
	if got := say(0); got != nil {
		t.Errorf("reportClickable off = %q", got)
	}
}
