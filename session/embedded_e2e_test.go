package session

import (
	"reflect"
	"strings"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
)

// NVDA+Control+Space moves focus out of an application or dialog to the
// page's document, which NVDA speaks as focus coming back, in the page's
// browse mode (an application's focus mode was only its own); anywhere
// else it does nothing. It isn't NVDA+Space.
func TestE2EExitEmbedded(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/app")
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"))
	if nvda, _, res := browseStep(t, b, press("NVDA+Control+Space")); len(nvda) != 0 || len(res) != 1 || !strings.Contains(res[0], "no document around") {
		t.Errorf("in the page: NVDA %q, results %q", nvda, res)
	}
	if got := NVDAMode(b); got != action.NVDAModeBrowse {
		t.Errorf("mode = %q, want browse still", got)
	}
	for _, sel := range []string{"#b", "#d"} {
		if err := b.active.Focus(sel); err != nil {
			t.Fatal(err)
		}
		browseStep(t, b)
		nvda, _, _ := browseStep(t, b, press("NVDA+Control+Space"))
		if len(nvda) < 2 || !reflect.DeepEqual(nvda[:2], []string{"App", "document"}) {
			t.Errorf("%s: NVDA %q, want the document", sel, nvda)
		}
		if active, err := b.active.Evaluate(`() => document.activeElement === document.body`); err != nil || active != true {
			t.Errorf("%s: focus still on an element (%v, %v)", sel, active, err)
		}
		if got := NVDAMode(b); got != action.NVDAModeBrowse {
			t.Errorf("%s: mode %q, want the page's browse mode", sel, got)
		}
	}
}
