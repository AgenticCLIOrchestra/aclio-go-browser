package session

import (
	"reflect"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
)

// NVDA says "clickable" entering an element with Chromium's click action
// (a mouse listener) that is otherwise layout: the outermost only, not a
// heading (which says what it is) nor a button (whose action is press).
func TestE2EClickable(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/clickable")
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse))
	if nvda, _, _ := browseStep(t, b, press("Control+Home")); !reflect.DeepEqual(nvda, []string{"clickable", "Open settings"}) {
		t.Errorf("div onclick: NVDA %q", nvda)
	}
	for _, want := range [][]string{
		{"clickable", "Nested", "card"},       // the inner one is quiet
		{"Plain", "clickable", "tap", "text"}, // onmousedown, inline
		{"heading", "level 2", "Heading"},
		{"button", "Button"},
		{"list", "with 1 item", "clickable", "bullet", "Item"},
	} {
		if nvda, _, _ := browseStep(t, b, press("ArrowDown")); !reflect.DeepEqual(nvda, want) {
			t.Errorf("ArrowDown: NVDA %q, want %q", nvda, want)
		}
	}
	// By word, entering the span says it too; within it, nothing more.
	browseStep(t, b, press("Control+Home"), press("ArrowDown"), press("ArrowDown"))
	if nvda, _, _ := browseStep(t, b, press("Control+ArrowRight")); !reflect.DeepEqual(nvda, []string{"clickable", "tap"}) {
		t.Errorf("Control+ArrowRight into tap: NVDA %q", nvda)
	}
	if nvda, _, _ := browseStep(t, b, press("ArrowRight")); !reflect.DeepEqual(nvda, []string{"a"}) {
		t.Errorf("ArrowRight inside tap: NVDA %q", nvda)
	}
}
