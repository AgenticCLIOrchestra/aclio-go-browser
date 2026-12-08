package session

import (
	"reflect"
	"slices"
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
	// From a role="document" in an application, its own browse mode
	// document, and from a dialog in an application, which has none: the
	// page's document.
	for _, c := range []struct{ path, sel, title string }{{"/appdoc", "#m", "Mail"}, {"/appdialog", "#ok", "Panel"}} {
		b := openAnnouncing(t, liveServer(t), c.path)
		browseStep(t, b, nvdaMode(action.NVDAModeBrowse))
		if err := b.active.Focus(c.sel); err != nil {
			t.Fatal(err)
		}
		browseStep(t, b)
		nvda, _, _ := browseStep(t, b, press("NVDA+Control+Space"))
		if len(nvda) < 2 || !reflect.DeepEqual(nvda[:2], []string{c.title, "document"}) {
			t.Errorf("%s: NVDA %q, want the page's document", c.path, nvda)
		}
		if active, err := b.active.Evaluate(`() => document.activeElement === document.body`); err != nil || active != true {
			t.Errorf("%s: focus still on an element (%v, %v)", c.path, active, err)
		}
		if got := NVDAMode(b); got != action.NVDAModeBrowse {
			t.Errorf("%s: mode %q, want the page's browse mode", c.path, got)
		}
		// The page's document reads the application as a marker.
		if nvda, _, _ := browseStep(t, b, press("Control+End")); len(nvda) == 0 || nvda[len(nvda)-1] != "After" {
			t.Errorf("%s: Control+End: NVDA %q, want the page's last line", c.path, nvda)
		}
	}
	// An inner document left in focus mode (NVDA+Space): the page's browse
	// mode is back, with its sound.
	{
		b := openAnnouncing(t, liveServer(t), "/appdoc")
		browseStep(t, b, nvdaMode(action.NVDAModeBrowse))
		if err := b.active.Focus("#m"); err != nil {
			t.Fatal(err)
		}
		browseStep(t, b)
		browseStep(t, b, press("NVDA+Space"))
		if got := NVDAMode(b); got != action.NVDAModeFocus {
			t.Fatalf("mode %q after NVDA+Space, want focus", got)
		}
		nvda, _, _ := browseStep(t, b, press("NVDA+Control+Space"))
		if !slices.Contains(nvda, "(sound: browse mode)") {
			t.Errorf("focus mode left: NVDA %q, want the browse mode sound", nvda)
		}
		if got := NVDAMode(b); got != action.NVDAModeBrowse {
			t.Errorf("focus mode left: mode %q, want the page's browse mode", got)
		}
	}
}

// Inner document left in focus mode into the application, then on to the
// page: the page's cursor line and the browse mode sound come only there.
func TestE2EInnerDocViaApp(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/appdoc3")
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse))
	if err := b.active.Focus("#l"); err != nil {
		t.Fatal(err)
	}
	browseStep(t, b)
	browseStep(t, b, press("NVDA+Space"))
	if err := b.active.Focus("#tool"); err != nil {
		t.Fatal(err)
	}
	if nvda, _, _ := browseStep(t, b); slices.Contains(nvda, "(sound: browse mode)") {
		t.Errorf("Tool: NVDA %q, want no mode sound yet", nvda)
	}
	if err := b.active.Focus("#pl"); err != nil {
		t.Fatal(err)
	}
	nvda, _, _ := browseStep(t, b)
	if slices.Index(nvda, "(sound: browse mode)") < 1 {
		t.Errorf("page link: NVDA %q, want the page's cursor line, then the browse mode sound", nvda)
	}
	if got := NVDAMode(b); got != action.NVDAModeBrowse {
		t.Errorf("mode %q, want browse", got)
	}
}

// Inner document left in focus mode into the application, then
// NVDA+Control+Space: the page's tree interceptor gains focus there, so the
// mode sound comes at the exit and the next page focus repeats nothing.
func TestE2EInnerDocViaAppExit(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/appdoc3")
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse))
	if err := b.active.Focus("#l"); err != nil {
		t.Fatal(err)
	}
	browseStep(t, b)
	browseStep(t, b, press("NVDA+Space"))
	if err := b.active.Focus("#tool"); err != nil {
		t.Fatal(err)
	}
	browseStep(t, b)
	nvda, _, _ := browseStep(t, b, press("NVDA+Control+Space"))
	if !slices.Contains(nvda, "(sound: browse mode)") {
		t.Errorf("NVDA+Control+Space: NVDA %q, want the browse mode sound", nvda)
	}
	if err := b.active.Focus("#pl"); err != nil {
		t.Fatal(err)
	}
	nvda, _, _ = browseStep(t, b)
	if slices.Contains(nvda, "(sound: browse mode)") {
		t.Errorf("page link: NVDA %q, want no second mode sound", nvda)
	}
}
