package session

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
)

// Chrome's print preview (printpreview.go): a page's window.print() from a
// button, Control+P in browse and focus mode, and the Mac's Command+P open
// it; NVDA and VoiceOver say the dialog and its focused Print button, Tab
// and Shift+Tab go round Destination, Print and Cancel (VoiceOver saying the
// Destination box as a pop-up button), VO+ArrowLeft / VO+ArrowRight go over
// it, Escape or Enter on Cancel or Print close it, and both readers say focus
// coming back to the page. A page cancelling Control+P's or Command+P's
// keydown keeps it closed, but not Print... in Windows' context and app
// menus, which open it the same.
func TestE2EPrintDialog(t *testing.T) {
	e2e(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<!doctype html><title>Invoice</title><main>
<p>Invoice 42</p>
<button id="p" onclick="window.printed = (window.printed || 0) + 1; window.print(); window.after = true">Print invoice</button>
<button id="o">Other</button>
</main>
<script>addEventListener('keydown', (e) => { if (window.block && (e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 'p') e.preventDefault(); });</script>`)
	}))
	t.Cleanup(srv.Close)
	b := openAnnouncing(t, srv, "/")
	SetVoiceOverHints(b, false) // a hint would follow the speech after the pause
	opened := []string{"Print", "dialog", "Print", "button"}
	destination := []string{"Destination", "combo box", "Microsoft Print to PDF", "collapsed"}
	destinationVO := []string{"Microsoft Print to PDF", "Destination", "menu pop-up", "collapsed", "button"}
	open := func(what string, as ...action.Action) {
		t.Helper()
		nvda, vo, results := browseStep(t, b, as...)
		if !slices.Equal(nvda, opened) || !slices.Equal(vo, opened) {
			t.Errorf("%s: NVDA %q, VoiceOver %q; want both %q", what, nvda, vo, opened)
		}
		if len(results) == 0 || !strings.Contains(results[len(results)-1], "print preview") || !strings.Contains(results[len(results)-1], "Printing itself isn't simulated") {
			t.Errorf("%s: results %q", what, results)
		}
		if !dialogOpen(gateOf(b)) {
			t.Fatalf("%s: no print preview", what)
		}
	}
	closed := func(what string) {
		t.Helper()
		if dialogOpen(gateOf(b)) {
			t.Fatalf("%s: the print preview is still open", what)
		}
	}

	// In browse mode, NVDA says the document, then the line at its cursor;
	// VoiceOver says the focused button.
	browseBack := []string{"Invoice", "document", "button", "Print invoice", "button", "Other"}
	voBack := []string{"Print invoice", "button"}

	// window.print() from a button, in browse mode: Enter on it.
	browseStep(t, b, js(`document.getElementById('p').focus()`), nvdaMode(action.NVDAModeBrowse))
	open("Enter on Print invoice", press("Enter"))
	if v, _ := b.active.Evaluate(`window.printed`); v != 1 {
		t.Errorf("the button's handler ran %v times", v)
	}
	if d := Perform(b, []action.Action{click("#o")}); d[0].Succeeded || d[0].Reason == nil || !strings.Contains(*d[0].Reason, "print preview") {
		t.Errorf("a click with the print preview open: %+v", d[0])
	}
	for _, s := range []struct {
		key      string
		nvda, vo []string
	}{
		{"Tab", []string{"Cancel", "button"}, []string{"Cancel", "button"}},
		{"Tab", destination, destinationVO},
		{"Tab", []string{"Print", "button"}, []string{"Print", "button"}},
		{"Shift+Tab", destination, destinationVO},
		{"Shift+Tab", []string{"Cancel", "button"}, []string{"Cancel", "button"}},
		{"NVDA+t", []string{"Print"}, nil},
		{"a", nil, nil},
	} {
		if nvda, vo, _ := browseStep(t, b, press(s.key)); !slices.Equal(nvda, s.nvda) || !slices.Equal(vo, s.vo) {
			t.Errorf("%s in the print preview: NVDA %q, VoiceOver %q, want %q, %q", s.key, nvda, vo, s.nvda, s.vo)
		}
	}
	// VoiceOver's cursor, on Cancel with focus: VO+ArrowRight is at the end;
	// VO+ArrowLeft moves to Print, focus following (NVDA hears it too), then
	// to Destination and the dialog's title.
	for _, s := range []struct {
		key      string
		nvda, vo []string
	}{
		{"VO+ArrowRight", nil, []string{voSoundBoundary}},
		{"VO+ArrowLeft", []string{"Print", "button"}, []string{"Print", "button"}},
		{"VO+ArrowLeft", destination, destinationVO},
		{"VO+ArrowLeft", nil, []string{"Print"}},
		{"VO+ArrowRight", nil, destinationVO},
		{"VO+ArrowRight", []string{"Print", "button"}, []string{"Print", "button"}},
	} {
		if nvda, vo, _ := browseStep(t, b, press(s.key)); !slices.Equal(nvda, s.nvda) || !slices.Equal(vo, s.vo) || !dialogOpen(gateOf(b)) {
			t.Errorf("%s in the print preview: NVDA %q, VoiceOver %q, want %q, %q", s.key, nvda, vo, s.nvda, s.vo)
		}
	}
	// Escape: focus back in the document, in browse mode the document then
	// the line at the cursor; VoiceOver says the page's focus.
	nvda, vo, results := browseStep(t, b, press("Escape"))
	closed("Escape")
	if !slices.Equal(nvda, browseBack) || !slices.Equal(vo, voBack) {
		t.Errorf("Escape: NVDA %q, VoiceOver %q, want %q, %q", nvda, vo, browseBack, voBack)
	}
	if len(results) != 1 || !strings.Contains(results[0], "without printing") {
		t.Errorf("Escape: results %q", results)
	}

	// Control+P in browse mode; Enter on Cancel closes it.
	open("Control+P in browse mode", press("Control+P"))
	browseStep(t, b, press("Tab"))
	nvda, vo, results = browseStep(t, b, press("Enter"))
	closed("Cancel")
	if !slices.Equal(nvda, browseBack) || !slices.Equal(vo, voBack) || len(results) != 1 || !strings.Contains(results[0], "Pressed Cancel") {
		t.Errorf("Cancel: NVDA %q, VoiceOver %q, results %q", nvda, vo, results)
	}

	// Command+P, Chrome's Mac key, as Control+P; VO+Space on Cancel (the
	// VoiceOver cursor moved onto it) closes it.
	_, _, results = browseStep(t, b, press("Meta+p"))
	if len(results) == 0 || !strings.Contains(results[len(results)-1], "Command+P: Chrome opened its print preview") || !dialogOpen(gateOf(b)) {
		t.Fatalf("Command+P: results %q", results)
	}
	browseStep(t, b, press("VO+ArrowRight"))
	nvda, vo, results = browseStep(t, b, press("VO+Space"))
	closed("VO+Space on Cancel")
	if !slices.Equal(nvda, browseBack) || !slices.Equal(vo, voBack) || len(results) != 1 || !strings.Contains(results[0], "VoiceOver pressed Cancel") {
		t.Errorf("VO+Space on Cancel: NVDA %q, VoiceOver %q, results %q", nvda, vo, results)
	}
	open("Command+P", press("Command+P"))
	browseStep(t, b, press("Escape"))
	closed("Escape after Command+P")

	// Control+P in focus mode; Enter on Print closes it, printing nothing.
	browseStep(t, b, nvdaMode(action.NVDAModeFocus))
	open("Control+P in focus mode", press("Control+P"))
	nvda, vo, results = browseStep(t, b, press("Enter"))
	closed("Print")
	if want := []string{"Invoice", "document", "main landmark", "Print invoice", "button"}; !slices.Equal(nvda, want) || !slices.Equal(vo, voBack) {
		t.Errorf("Print in focus mode: NVDA %q, VoiceOver %q, want %q, %q", nvda, vo, want, voBack)
	}
	if len(results) != 1 || !strings.Contains(results[0], "Pressed Print") || !strings.Contains(results[0], "isn't simulated") {
		t.Errorf("Print: results %q", results)
	}

	// The page cancels Control+P's and Command+P's keydown: Chrome opens
	// nothing.
	browseStep(t, b, js(`window.block = true`))
	for _, k := range []string{"Control+P", "Command+P"} {
		nvda, vo, results = browseStep(t, b, press(k))
		if dialogOpen(gateOf(b)) || len(nvda) != 0 || len(vo) != 0 || len(results) != 1 || !strings.Contains(results[0], "cancelled") {
			t.Errorf("%s cancelled: NVDA %q, VoiceOver %q, results %q", k, nvda, vo, results)
		}
	}

	// Windows' menus: Print... in the page's context menu (Shift+F10) and
	// the app menu (Alt+F) opens it, no key reaching the page (which still
	// cancels Control+P), both readers saying it as after Control+P, VoiceOver
	// nothing of the menu; Escape brings focus back to the button.
	focusBack := []string{"Invoice", "document", "main landmark", "Print invoice", "button"}
	for _, c := range []struct {
		key, how string
		item     []string
	}{
		{"Shift+F10", "Chrome's context menu: chose Print...", []string{"Back Alt plus Left Arrow", "b"}},
		{"Alt+F", "Chrome's app menu: chose Print...", []string{"New tab Ctrl plus T", "t"}},
	} {
		if nvda, vo, _ := browseStep(t, b, press(c.key)); !slices.Equal(nvda, c.item) || len(vo) != 0 || !chromeMenuOpen(b) {
			t.Fatalf("%s: NVDA %q, VoiceOver %q, menu %v", c.key, nvda, vo, chromeMenuOpen(b))
		}
		open(c.how, press("p"))
		if _, _, results := browseStep(t, b); len(results) != 0 {
			t.Errorf("%s: more results %q", c.how, results)
		}
		nvda, vo, results = browseStep(t, b, press("Escape"))
		closed(c.how + ", Escape")
		if !slices.Equal(nvda, focusBack) || !slices.Equal(vo, voBack) || len(results) != 1 || !strings.Contains(results[0], "without printing") {
			t.Errorf("%s, Escape: NVDA %q, VoiceOver %q, results %q", c.how, nvda, vo, results)
		}
	}
	_, _, results = browseStep(t, b, press("Shift+F10"), press("p"))
	if len(results) != 2 || !strings.HasPrefix(results[1], "Chrome's context menu: chose Print..., and Chrome opened its print preview") {
		t.Errorf("the context menu's Print...: results %q", results)
	}
	browseStep(t, b, press("Escape"))
	closed("Escape")

	// A click opens it too; VoiceOver's hint for the frozen page is dropped.
	open("click on Print invoice", click("#p"))
	browseStep(t, b, press("Escape"))
	closed("Escape")

	// Opts.MacPrintPreview: the Mac's print preview, "Save as PDF" its
	// destination, so focus lands on Save; Cancel comes before Save in the
	// tab order and VoiceOver's walk; Enter on Save closes it. NVDA hears
	// the same dialog in its own words.
	browseStep(t, b, js(`window.block = false`))
	b.macPrintPreview = true
	macOpened := []string{"Print", "dialog", "Save", "button"}
	macDestination := []string{"Destination", "combo box", "Save as PDF", "collapsed"}
	macDestinationVO := []string{"Save as PDF", "Destination", "menu pop-up", "collapsed", "button"}
	for _, a := range []action.Action{click("#p"), press("Command+P")} {
		nvda, vo, results = browseStep(t, b, a)
		if !slices.Equal(nvda, macOpened) || !slices.Equal(vo, macOpened) || !dialogOpen(gateOf(b)) {
			t.Fatalf("Mac, %v: NVDA %q, VoiceOver %q, want both %q", a.Type, nvda, vo, macOpened)
		}
		if len(results) == 0 || !strings.Contains(results[len(results)-1], "the Mac's version") || !strings.Contains(results[len(results)-1], "Save writes no PDF") {
			t.Errorf("Mac, %v: results %q", a.Type, results)
		}
		if a.Type == action.TypeClick {
			browseStep(t, b, press("Escape"))
			closed("Mac, Escape")
		}
	}
	for _, s := range []struct {
		key      string
		nvda, vo []string
	}{
		{"Shift+Tab", []string{"Cancel", "button"}, []string{"Cancel", "button"}},
		{"Shift+Tab", macDestination, macDestinationVO},
		{"Tab", []string{"Cancel", "button"}, []string{"Cancel", "button"}},
		{"Tab", []string{"Save", "button"}, []string{"Save", "button"}},
		// VoiceOver's cursor, on Save with focus: the end, then back over
		// Cancel, Destination and the title, and forward again.
		{"VO+ArrowRight", nil, []string{voSoundBoundary}},
		{"VO+ArrowLeft", []string{"Cancel", "button"}, []string{"Cancel", "button"}},
		{"VO+ArrowLeft", macDestination, macDestinationVO},
		{"VO+ArrowLeft", nil, []string{"Print"}},
		{"VO+ArrowRight", nil, macDestinationVO},
		{"VO+ArrowRight", []string{"Cancel", "button"}, []string{"Cancel", "button"}},
		{"VO+ArrowRight", []string{"Save", "button"}, []string{"Save", "button"}},
	} {
		if nvda, vo, _ := browseStep(t, b, press(s.key)); !slices.Equal(nvda, s.nvda) || !slices.Equal(vo, s.vo) || !dialogOpen(gateOf(b)) {
			t.Errorf("Mac, %s in the print preview: NVDA %q, VoiceOver %q, want %q, %q", s.key, nvda, vo, s.nvda, s.vo)
		}
	}
	nvda, vo, results = browseStep(t, b, press("Enter"))
	closed("Mac, Save")
	if !slices.Equal(vo, voBack) || len(nvda) == 0 || len(results) != 1 || !strings.Contains(results[0], "Pressed Save") || !strings.Contains(results[0], "isn't simulated") {
		t.Errorf("Mac, Enter on Save: NVDA %q, VoiceOver %q, results %q", nvda, vo, results)
	}
}
