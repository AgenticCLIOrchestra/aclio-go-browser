package session

import (
	"reflect"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
)

// A focused list item's level is its lists' nesting (Chromium's
// hierarchical level): NVDA says it first when it changed ("level 2" into a
// nested list, "level 1" back out), else last.
func TestE2EListItemLevel(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/nested")
	browseStep(t, b, nvdaMode(action.NVDAModeFocus))
	steps := []struct {
		key  string
		want []string
	}{
		{"Tab", []string{"list", "level 1", "Fruit Apples Pears", "1 of 2"}},
		{"Tab", []string{"list", "level 2", "Apples", "1 of 2"}},
		{"Tab", []string{"Pears", "2 of 2", "level 2"}},
		{"Tab", []string{"level 1", "Veg", "2 of 2"}},
		{"Shift+Tab", []string{"list", "level 2", "Pears", "2 of 2"}},
	}
	for _, s := range steps {
		if nvda, _, _ := browseStep(t, b, press(s.key)); !reflect.DeepEqual(nvda, s.want) {
			t.Errorf("%s: NVDA %q, want %q", s.key, nvda, s.want)
		}
	}
}
