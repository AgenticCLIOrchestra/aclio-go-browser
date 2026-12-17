package session

import (
	"reflect"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
)

// "<" moves to the start of the list the cursor is in, "," past its end;
// past the end of the main landmark, which ends the page, NVDA says
// "Bottom"; outside any container, "Not in a container".
func TestE2EContainerKeys(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/doc")
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"), press("ArrowDown"), press("ArrowDown"), press("ArrowDown")) // Pears
	for _, c := range []struct {
		key  string
		want []string
	}{
		{"<", []string{"bullet", "Apples"}},                                 // still in the list: not announced again
		{",", []string{"Search", "heading", "level 2"}},                     // read as a focus change: content first, the list left silently
		{",", []string{"Bottom", "Query", "Query", "edit", "Go", "button"}}, // the main landmark ends the page; a focus read says the field's name too
		{"Shift+,", []string{"Welcome", "heading", "level 1"}},              // the main landmark's start
	} {
		if nvda, _, _ := browseStep(t, b, press(c.key)); !reflect.DeepEqual(nvda, c.want) {
			t.Errorf("%s: NVDA %q, want %q", c.key, nvda, c.want)
		}
	}
	do(t, b, js(`document.body.innerHTML = '<p>Just text</p>'`))
	browseStep(t, b, press("Control+Home"))
	if nvda, _, _ := browseStep(t, b, press(",")); !reflect.DeepEqual(nvda, []string{"Not in a container"}) {
		t.Errorf("outside a container: NVDA %q", nvda)
	}
}
