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
