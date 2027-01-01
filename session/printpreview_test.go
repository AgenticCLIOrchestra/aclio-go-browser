package session

import (
	"reflect"
	"strings"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// Chrome's print preview (printpreview.go): NVDA's words as it opens on
// Print and as Tab and Shift+Tab go round Destination, Print and Cancel;
// Enter on Print or Cancel and Escape close it; VoiceOver hears none of it;
// Control+P is Chrome's IDC_PRINT, which the page may cancel.
func TestPrintPreview(t *testing.T) {
	newPreview := func() (*announcer, *jsDialog) {
		a := &announcer{nvda: nvdaOf(&Browser{}), gate: newDialogGate()}
		a.gate.print = true
		return a, openPrintPreview(a)
	}
	press := func(a *announcer, jd *jsDialog, k string) (msg string, accept, closes bool, nvda, vo []string) {
		t.Helper()
		from := len(a.said)
		msg, accept, closes = jsDialogKeyLocked(a, jd, parseKey(k), 0)
		return msg, accept, closes, preset.NVDASaid(a.said[from:]), preset.VoiceOverSaid(a.said[from:])
	}

	t.Run("opening", func(t *testing.T) {
		a, jd := newPreview()
		if got, want := preset.NVDASaid(a.said), []string{"Print", "dialog", "Print", "button"}; !reflect.DeepEqual(got, want) {
			t.Errorf("opening: NVDA %q, want %q", got, want)
		}
		if got := preset.VoiceOverSaid(a.said); len(got) != 0 {
			t.Errorf("opening: VoiceOver said %q, want nothing", got)
		}
		if jd.focus != jsOK || jd.title != "Print" || dialogWhat(jd) != "Chrome's print preview" {
			t.Errorf("opening: focus %d, title %q, %q", jd.focus, jd.title, dialogWhat(jd))
		}
		for _, how := range []string{"window.print()", "Control+P"} {
			msg := printPreviewResult(jd, how)
			for _, want := range []string{how, "print preview", `"Print" dialog`, "Printing itself isn't simulated", "Destination", "Cancel", "Escape", "VoiceOver heard nothing"} {
				if !strings.Contains(msg, want) {
					t.Errorf("result for %s lacks %q: %q", how, want, msg)
				}
			}
		}
	})

	t.Run("tab order", func(t *testing.T) {
		a, jd := newPreview()
		for _, c := range []struct {
			key   string
			focus jsControl
			nvda  []string
		}{
			{"Tab", jsCancel, []string{"Cancel", "button"}},
			{"Tab", printDestination, []string{"Destination", "combo box", "Microsoft Print to PDF", "collapsed"}},
			{"Tab", jsOK, []string{"Print", "button"}},
			{"Shift+Tab", printDestination, []string{"Destination", "combo box", "Microsoft Print to PDF", "collapsed"}},
			{"Shift+Tab", jsCancel, []string{"Cancel", "button"}},
			{"Shift+Tab", jsOK, []string{"Print", "button"}},
		} {
			msg, _, closes, nvda, vo := press(a, jd, c.key)
			if closes || jd.focus != c.focus || !reflect.DeepEqual(nvda, c.nvda) || len(vo) != 0 || !strings.Contains(msg, "focus moved") {
				t.Errorf("%s: focus %d, NVDA %q, VoiceOver %q, %q (closes %v); want focus %d, NVDA %q", c.key, jd.focus, nvda, vo, msg, closes, c.focus, c.nvda)
			}
		}
	})

	t.Run("closing", func(t *testing.T) {
		for _, c := range []struct {
			focus  jsControl
			key    string
			closes bool
			want   string
		}{
			{jsOK, "Enter", true, "Pressed Print"},
			{jsOK, "Space", true, "Pressed Print"},
			{jsCancel, "Enter", true, "Pressed Cancel"},
			{jsCancel, "Space", true, "Pressed Cancel"},
			{jsOK, "Escape", true, "Escape"},
			{jsCancel, "Escape", true, "Escape"},
			{printDestination, "Escape", true, "Escape"},
			{printDestination, "Enter", false, "does nothing"},
			{printDestination, "ArrowDown", false, "aren't simulated"},
			{jsOK, "a", false, "does nothing"},
			{jsOK, "Control+P", false, "isn't simulated"},
		} {
			a, jd := newPreview()
			jd.focus = c.focus
			msg, _, closes, nvda, vo := press(a, jd, c.key)
			if closes != c.closes || !strings.Contains(msg, c.want) || len(nvda) != 0 || len(vo) != 0 {
				t.Errorf("focus %d, %s: %q, closes %v, NVDA %q, VoiceOver %q; want %q, closes %v", c.focus, c.key, msg, closes, nvda, vo, c.want, c.closes)
			}
			if c.want == "Pressed Print" && !strings.Contains(msg, "isn't simulated") {
				t.Errorf("Print: %q doesn't say printing isn't simulated", msg)
			}
		}
	})

	t.Run("VoiceOver keys", func(t *testing.T) {
		a, jd := newPreview()
		from := len(a.said)
		msg, _, closes := jsDialogVOKey(a, jd, parseKey("VO+ArrowRight"))
		if closes || len(a.said) != from || !strings.Contains(msg, "VoiceOver said nothing") {
			t.Errorf("VO+ArrowRight: %q, closes %v, said %v", msg, closes, a.said[from:])
		}
		// sayJSDialogVO, which the review and the message window call, says
		// nothing of it.
		sayJSDialogVO(a, jd)
		if len(a.said) != from {
			t.Errorf("sayJSDialogVO said %v", a.said[from:])
		}
	})

	t.Run("NVDA+B and object navigation", func(t *testing.T) {
		a, jd := newPreview()
		from := len(a.said)
		msg := jsDialogForeground(a, jd)
		want := []string{"Print", "dialog", "Destination", "combo box", "Microsoft Print to PDF", "collapsed", "Print", "button", "Cancel", "button"}
		if got := preset.NVDASaid(a.said[from:]); !reflect.DeepEqual(got, want) || !strings.Contains(msg, "print preview") || !strings.Contains(msg, "still open") {
			t.Errorf("NVDA+B: NVDA %q, want %q; result %q", got, want, msg)
		}
		if got := preset.VoiceOverSaid(a.said[from:]); len(got) != 0 {
			t.Errorf("NVDA+B: VoiceOver said %q", got)
		}
		// Object navigation, from Cancel (the last object NVDA+B read): the
		// dialog, its first child, then on to the last and past it.
		for _, c := range []struct {
			key  string
			want []string
		}{
			{"NVDA+Numpad8", []string{"Print", "dialog"}},
			{"NVDA+Numpad2", []string{"Destination", "combo box", "Microsoft Print to PDF", "collapsed"}},
			{"NVDA+Numpad6", []string{"Print", "button"}},
			{"NVDA+Numpad6", []string{"Cancel", "button"}},
			{"NVDA+Numpad6", []string{"No next"}},
		} {
			from = len(a.said)
			msg, _, closes := jsDialogReview(a, jd, reviewCommandOf(parseKey(c.key)), 0)
			if got := preset.NVDASaid(a.said[from:]); closes || !reflect.DeepEqual(got, c.want) || len(preset.VoiceOverSaid(a.said[from:])) != 0 {
				t.Errorf("%s: NVDA %q, want %q; result %q", c.key, got, c.want, msg)
			}
		}
		if jd.focus != jsOK {
			t.Errorf("object navigation moved focus to %d", jd.focus)
		}
		if got := jsDialogObjects(jd); len(got) != 4 {
			t.Errorf("objects: %d, want the dialog and its 3 controls", len(got))
		}
	})

	t.Run("Control+P", func(t *testing.T) {
		c, ok := browserKey("Control+P")
		if !ok || c.cmd != cmdPrint || c.reserved() || c.verb() != "open its print preview" {
			t.Errorf("browserKey(Control+P): %+v, %v", c, ok)
		}
		if c, ok := browserKey("Control+p"); !ok || c.cmd != cmdPrint {
			t.Errorf("browserKey(Control+p): %+v, %v", c, ok)
		}
		for _, k := range []string{"Control+Shift+P", "Alt+P", "p", "Meta+P", "Command+P", "NVDA+Control+P"} {
			if c, ok := browserKey(k); ok && c.cmd == cmdPrint {
				t.Errorf("browserKey(%s) prints", k)
			}
		}
		// Without Chromium and a screen reader, nothing opens.
		b := &Browser{}
		if msg, err := runBrowserCommand(b, c); err != nil || !strings.Contains(msg, "nothing happened") || b.printAsked != "" {
			t.Errorf("no screen reader: %q, %v, asked %q", msg, err, b.printAsked)
		}
		if msg := printPreviewOpened(b); msg != nil {
			t.Errorf("no screen reader: opened %q", *msg)
		}
	})
}
