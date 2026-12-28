package session

import (
	"slices"
	"strings"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
	"github.com/mxschmitt/playwright-go"
)

// Chrome titles a JavaScript dialog with the page's host ("<site> says"),
// its default port left out, and "This page says" when there is none.
func TestJSDialogTitle(t *testing.T) {
	for _, c := range []struct{ url, want string }{
		{"https://example.com/a?b", "example.com says"},
		{"https://example.com:443/", "example.com says"},
		{"http://example.com:80/", "example.com says"},
		{"http://127.0.0.1:8080/x", "127.0.0.1:8080 says"},
		{"about:blank", "This page says"},
		{"data:text/html,<p>x", "This page says"},
		{"file:///tmp/a.html", "This page says"},
	} {
		if got := jsDialogTitleFor(c.url); got != c.want {
			t.Errorf("%s: %q, want %q", c.url, got, c.want)
		}
	}
	// NVDA+T says the title, spells it pressed twice, and pressed three times
	// or more copies it (api.copyToClip(title, notify=True)): the page is
	// frozen, so on the session's clipboard, for the page's once the dialog
	// closes.
	title := jsDialogTitleFor("about:blank")
	for _, c := range []struct {
		repeats int
		want    []string
	}{
		{0, []string{title}},
		{2, []string{"Copied to clipboard: " + title}},
		{3, []string{"Copied to clipboard: " + title}},
	} {
		a := &announcer{nvda: nvdaOf(&Browser{}), gate: newDialogGate()}
		a.gate.color = true // a dialog freezes the page
		jd := &jsDialog{kind: "alert", title: title, message: "Saved", focus: jsOK}
		a.nvda.jsDialog = jd
		msg := jsDialogReport(a, jd, reportTitle, c.repeats)
		if got := preset.NVDASaid(a.said); !slices.Equal(got, c.want) || strings.Contains(msg, "isn't simulated") {
			t.Errorf("NVDA+T, repeats %d: said %q (%q), want %q", c.repeats, got, msg, c.want)
		}
		if copied := c.repeats >= 2; copied != (a.nvda.clipboard == title) || copied != (a.nvda.clipboardPending != nil) {
			t.Errorf("NVDA+T, repeats %d: clipboard %q, pending %v", c.repeats, a.nvda.clipboard, a.nvda.clipboardPending)
		}
	}
}

// A panic in an action fails that action, with the panic's value and
// stack, instead of crashing the process, with or without a dialog gate
// (whose goroutine nothing else could recover); the actions after it
// aren't attempted.
func TestPerformPanicFails(t *testing.T) {
	performFunc = func(*Browser, action.Action) (*string, error) {
		var fe *preset.FocusedElement
		fe.Focused = true // a nil dereference
		return nil, nil
	}
	t.Cleanup(func() { performFunc = perform })
	mode := action.Action{Type: action.TypeNVDAChangeMode, Data: action.NVDAChangeMode{Mode: action.NVDAModeBrowse}}
	got := Perform(&Browser{}, []action.Action{mode, mode})
	if got[0].Succeeded || !got[0].Attempted || got[0].Reason == nil || got[1].Attempted {
		t.Fatalf("Perform: %+v", got)
	}
	if r := *got[0].Reason; !strings.Contains(r, "nil pointer dereference") || !strings.Contains(r, "TestPerformPanicFails") {
		t.Errorf("Perform's reason %q lacks the panic or its stack", r)
	}
	b := &Browser{announcer: &announcer{gate: newDialogGate()}}
	result, err := performHeld(b, mode)
	if result != nil || err == nil || !strings.Contains(err.Error(), "nil pointer dereference") {
		t.Errorf("gated: %v, %v", result, err)
	}
}

// markFocused has nothing to mark without an element (focusedOf's nil
// for <body> and <html>), and asks Chromium nothing.
func TestMarkFocusedNil(t *testing.T) {
	type fakeCDP struct{ playwright.CDPSession }
	if err := markFocused(fakeCDP{}, "", nil); err != nil {
		t.Error(err)
	}
}

// Alt+F4, Windows' close key (WM_CLOSE), closes a JavaScript dialog as
// Escape does: Chrome's views dialog closes cancelled (alert dismissed,
// confirm and prompt cancelled, beforeunload staying on the page), as do
// Windows' Open dialog (no file chosen), its "File not found" box (back in
// File name) and its Color dialog (the input keeps its colour), NVDA saying
// the same. With another modifier, or as the Mac's Option, it doesn't. On
// the page it would close Chrome's window: not simulated, kept from the page.
// Input help only names it.
func TestJSDialogAltF4(t *testing.T) {
	newDialog := func(kind string, focus jsControl) (*announcer, *jsDialog) {
		a := &announcer{nvda: nvdaOf(&Browser{})}
		var jd *jsDialog
		if kind == colorChooserKind {
			jd = openColorChooser(a, "#336699", false)
		} else {
			jd = &jsDialog{kind: kind, title: "example.com says", message: "Sure?", text: []rune("x"), focus: focus}
			if kind == fileChooserKind {
				jd.title, jd.dir = fileChooserTitle, t.TempDir()
			}
			if focus == jsMessageOK {
				jd.errorBox = "nothing.txt"
			}
			a.nvda.jsDialog = jd
			sayJSDialogControl(a, jd)
		}
		jd.focus = focus
		a.said = nil
		return a, jd
	}
	press := func(kind string, focus jsControl, k string) (msg string, accept, closes bool, said []string, after jsControl) {
		a, jd := newDialog(kind, focus)
		msg, accept, closes = jsDialogKeyLocked(a, jd, parseKey(k), 0)
		return msg, accept, closes, preset.NVDASaid(a.said), jd.focus
	}
	for _, c := range []struct {
		kind  string
		focus jsControl
		want  string
	}{
		{"alert", jsOK, "Alt+F4: the JavaScript dialog closed, dismissed."},
		{"confirm", jsOK, "Alt+F4: the JavaScript dialog closed, dismissed."},
		{"confirm", jsCancel, "Alt+F4: the JavaScript dialog closed, dismissed."},
		{"prompt", jsField, "Alt+F4: the JavaScript dialog closed, dismissed."},
		{"beforeunload", jsOK, "Alt+F4: the JavaScript dialog closed, dismissed."},
		{fileChooserKind, jsField, "Alt+F4: the Open dialog closed, and no file was chosen."},
		{fileChooserKind, jsOK, "Alt+F4: the Open dialog closed, and no file was chosen."},
		{colorChooserKind, jsOK, "Alt+F4: the Color dialog closed, and the colour input kept its colour."},
		{colorChooserKind, jsCancel, "Alt+F4: the Color dialog closed, and the colour input kept its colour."},
	} {
		msg, accept, closes, said, _ := press(c.kind, c.focus, "Alt+F4")
		if msg != c.want || accept || !closes {
			t.Errorf("%s, focus %d: Alt+F4 %q, accept %v, closes %v; want %q, cancelled", c.kind, c.focus, msg, accept, closes, c.want)
		}
		escMsg, escAccept, escCloses, escSaid, _ := press(c.kind, c.focus, "Escape")
		if strings.Replace(escMsg, "Escape", "Alt+F4", 1) != msg || escAccept != accept || escCloses != closes || !slices.Equal(escSaid, said) {
			t.Errorf("%s, focus %d: Alt+F4 %q (said %q), Escape %q (said %q)", c.kind, c.focus, msg, said, escMsg, escSaid)
		}
	}
	// The "File not found" box: closed as on Escape, focus back in File name.
	msg, accept, closes, said, focus := press(fileChooserKind, jsMessageOK, "Alt+F4")
	escMsg, _, _, escSaid, escFocus := press(fileChooserKind, jsMessageOK, "Escape")
	if msg != escMsg || accept || closes || !slices.Equal(said, escSaid) || focus != jsField || focus != escFocus || len(said) == 0 {
		t.Errorf("File not found box: Alt+F4 %q said %q focus %d; Escape %q said %q focus %d", msg, said, focus, escMsg, escSaid, escFocus)
	}
	// Other modifiers, or the Mac's Option, don't close it.
	for _, k := range []string{"Shift+Alt+F4", "Control+Alt+F4", "Option+F4", "F4"} {
		if _, _, closes, _, _ := press("confirm", jsOK, k); closes {
			t.Errorf("%s closed the dialog", k)
		}
	}

	// On the page: Chrome's window would close, which isn't simulated; the
	// key is reserved, so the page gets no keydown.
	c, ok := browserKey("Alt+F4")
	if !ok || c.cmd != cmdCloseWindow || !c.reserved() {
		t.Fatalf("browserKey(Alt+F4): %+v, %v", c, ok)
	}
	if msg, err := runBrowserCommand(&Browser{}, c); err != nil || !strings.Contains(msg, "isn't simulated") || !strings.Contains(msg, "didn't reach the page") {
		t.Errorf("Alt+F4 on the page: %q, %v", msg, err)
	}
	for _, k := range []string{"Option+F4", "Control+Alt+F4", "Shift+Alt+F4"} {
		if c, ok := browserKey(k); ok && c.cmd == cmdCloseWindow {
			t.Errorf("browserKey(%s) closes the window", k)
		}
	}

	// Input help names it, its Exit dialog staying open.
	b := &Browser{}
	b.announcer = &announcer{nvda: nvdaOf(b)}
	if err := setNVDAMode(b, action.NVDAModeInputHelp); err != nil {
		t.Fatal(err)
	}
	b.nvda.exitDialog = &exitDialog{}
	b.announcer.said = nil
	if handled, msg, _ := nvdaKey(b, "Alt+F4"); !handled || msg == nil || !strings.Contains(*msg, "described this key") {
		t.Errorf("input help, Alt+F4: handled %v, %v", handled, msg)
	}
	if got, want := preset.NVDASaid(b.announcer.said), []string{"alt plus f 4"}; !slices.Equal(got, want) || b.nvda.exitDialog == nil {
		t.Errorf("input help, Alt+F4: NVDA said %q, want %q; Exit dialog open %v", got, want, b.nvda.exitDialog != nil)
	}
}
