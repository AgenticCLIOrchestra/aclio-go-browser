package session

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
)

// chromeUIServer serves the pages Chrome's find bar and context menu are
// tested on: /find, three apples to find; /menu, a link (Chrome's menu) and
// a button whose contextmenu the page cancels for its own menu.
func chromeUIServer(t *testing.T) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		switch r.URL.Path {
		case "/find":
			fmt.Fprint(w, `<!doctype html><title>Fruit</title>
<h1>Fruit</h1>
<p>An apple a day.</p>
<p>Apple pie.</p>
<p>Crab apples.</p>`)
		case "/field":
			fmt.Fprint(w, `<!doctype html><title>Field</title><input value="x" aria-label="Name"><p>banana</p><p>banana split</p>`)
		case "/menu":
			fmt.Fprint(w, `<!doctype html><title>Menus</title>
<p>Intro</p>
<p><a href="/target">Go there</a></p>
<button type="button" id="own">Options</button>
<div role="status" id="s"></div>
<script>
document.getElementById('own').addEventListener('contextmenu', (e) => {
  e.preventDefault();
  document.getElementById('s').textContent = 'Own menu';
});
</script>`)
		default:
			fmt.Fprint(w, `<!doctype html><title>Target</title><p>Arrived</p>`)
		}
	}))
	t.Cleanup(srv.Close)
	return srv
}

// Chrome's find bar (chromeui.go), as NVDA reads it: Control+F says "Find",
// "edit"; typing is echoed and searches as it goes, NVDA hearing the match
// count ("1 of 3") as it changes; F3, Shift+F3 and Enter go between the
// matches; Escape closes it, the match selected in the page, focus heard
// returning to the document; Control+F again shows the last search,
// selected, and its count. NVDA+Control+F in focus mode reaches Chrome as
// Control+F. VoiceOver hears none of it.
func TestE2EChromeFindBar(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, chromeUIServer(t), "/find")
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"))
	step := func(what string, want []string, as ...action.Action) []string {
		t.Helper()
		nvda, vo, results := browseStep(t, b, as...)
		if want != nil && strings.Join(nvda, "|") != strings.Join(want, "|") {
			t.Errorf("%s: NVDA %q, want %q (results %q)", what, nvda, want, results)
		}
		if len(vo) != 0 {
			t.Errorf("%s: VoiceOver heard %q", what, vo)
		}
		return results
	}

	results := step("Control+F", []string{"Find", "edit", "blank"}, press("Control+F"))
	if !findBarFocused(b) || len(results) != 1 || !strings.Contains(results[0], "Chrome opened its find bar") {
		t.Fatalf("Control+F: find bar %v, results %q", findBarFocused(b), results)
	}
	if NVDAMode(b) != action.NVDAModeBrowse {
		t.Errorf("in the find bar: mode %q, want the document's (browse) kept", NVDAMode(b))
	}
	// "a" matches 7 times, "ap" 3: NVDA hears each new count once.
	step("typing apple", []string{"a", "1 of 7", "p", "1 of 3", "p", "l", "e"}, typeKeys("apple"))
	step("F3", []string{"2 of 3"}, press("F3"))
	step("Enter", []string{"3 of 3"}, press("Enter"))
	step("Enter, wrapping", []string{"1 of 3"}, press("Enter"))
	step("Shift+F3", []string{"3 of 3"}, press("Shift+F3"))
	results = step("Control+Shift+G", []string{"2 of 3"}, press("Control+Shift+G"))
	if len(results) != 1 || !strings.Contains(results[0], "2/3") {
		t.Errorf("Control+Shift+G: results %q", results)
	}
	// Escape: the second match ("Apple") selected, focus back in the
	// document: its title, then the line at NVDA's cursor.
	step("Escape", []string{"Fruit", "document", "heading", "level 1", "Fruit"}, press("Escape"))
	if findBarFocused(b) {
		t.Error("Escape left the find bar open")
	}
	if sel, err := b.active.Evaluate(`() => getSelection().toString()`); err != nil || sel != "Apple" {
		t.Errorf("the page's selection after Escape: %v (%v), want Apple", sel, err)
	}
	// Control+F again: the last search, selected, searched again.
	step("Control+F again", []string{"Find", "edit", "selected apple", "1 of 3"}, press("Control+F"))
	// ArrowDown goes to the page, which scrolls; NVDA says nothing, the bar
	// keeps focus. Control+Enter closes the bar; the last search stays.
	step("ArrowDown", []string{}, press("ArrowDown"))
	if !findBarFocused(b) {
		t.Error("ArrowDown closed the find bar")
	}
	step("Control+Enter", nil, press("Control+Enter"))
	if findBarFocused(b) {
		t.Error("Control+Enter left the find bar open")
	}
	step("Control+F after Control+Enter", []string{"Find", "edit", "selected apple", "1 of 3"}, press("Control+F"))
	step("PageDown", []string{}, press("PageDown"))
	step("Escape again", nil, press("Escape"))

	// NVDA+Control+F in focus mode reaches Chrome as Control+F.
	browseStep(t, b, nvdaMode(action.NVDAModeFocus))
	step("NVDA+Control+F in focus mode", []string{"Find", "edit", "selected apple", "1 of 3"}, press("NVDA+Control+f"))
	if !findBarFocused(b) {
		t.Error("NVDA+Control+F in focus mode didn't open the find bar")
	}
	// goTo leaves it, silently.
	browseStep(t, b, goTo(b.active.URL()))
	if findBarFocused(b) {
		t.Error("goTo left the find bar open")
	}
}

// Chrome's context menu (chromeui.go): Shift+F10 on a link in browse mode
// (NVDA focusing it first) opens Chrome's menu for it, focus entering the
// menu on its first item, which NVDA says; the arrows move; Escape closes
// it, NVDA hearing focus come back to the document, browse mode kept; the
// Applications key and Open link in new tab open the link in a background
// tab; a page that cancels contextmenu gets no menu, its own reaction heard.
// VoiceOver hears none of Chrome's menu.
func TestE2EChromeContextMenu(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, chromeUIServer(t), "/menu")
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"))
	step := func(what string, want []string, as ...action.Action) []string {
		t.Helper()
		nvda, vo, results := browseStep(t, b, as...)
		if want != nil && strings.Join(nvda, "|") != strings.Join(want, "|") {
			t.Errorf("%s: NVDA %q, want %q (results %q)", what, nvda, want, results)
		}
		if len(vo) != 0 && chromeMenuOpen(b) {
			t.Errorf("%s: VoiceOver heard %q", what, vo)
		}
		return results
	}
	browseStep(t, b, press("k"))

	results := step("Shift+F10 on the link", []string{"Open link in new tab", "t"}, press("Shift+F10"))
	if !chromeMenuOpen(b) || len(results) != 1 || !strings.Contains(results[0], "Chrome opened its context menu (the link's menu)") {
		t.Fatalf("Shift+F10: menu %v, results %q", chromeMenuOpen(b), results)
	}
	if NVDAMode(b) != action.NVDAModeBrowse {
		t.Errorf("in the menu: mode %q, want browse kept", NVDAMode(b))
	}
	step("ArrowDown", []string{"Open link in new window", "w"}, press("ArrowDown"))
	step("End", []string{"Inspect", "n"}, press("End"))
	// Escape: focus back in the document, without bouncing: browse mode,
	// the document and the line at the cursor, the link.
	step("Escape", []string{"Menus", "document", "link", "Go there"}, press("Escape"))
	if chromeMenuOpen(b) || NVDAMode(b) != action.NVDAModeBrowse {
		t.Errorf("after Escape: menu %v, mode %q", chromeMenuOpen(b), NVDAMode(b))
	}
	// The Applications key, and Enter on Open link in new tab: a background
	// tab, focus back on the link.
	step("Applications key", []string{"Open link in new tab", "t"}, press("ContextMenu"))
	pages := len(b.context.Pages())
	results = step("Enter", nil, press("Enter"))
	if n := len(b.context.Pages()); n != pages+1 || chromeMenuOpen(b) || !strings.HasSuffix(b.active.URL(), "/menu") {
		t.Errorf("Open link in new tab: %d tabs (was %d), menu %v, active %s, results %q", n, pages, chromeMenuOpen(b), b.active.URL(), results)
	}
	if len(results) != 1 || !strings.Contains(results[0], "/target") {
		t.Errorf("Open link in new tab: results %q", results)
	}

	// The button cancels contextmenu: no Chrome menu, its own reaction heard.
	browseStep(t, b, press("b"))
	nvda, _, results := browseStep(t, b, press("Shift+F10"))
	if chromeMenuOpen(b) || len(results) != 1 || !strings.Contains(results[0], "cancelled the contextmenu event") {
		t.Errorf("Shift+F10 on the button: menu %v, results %q", chromeMenuOpen(b), results)
	}
	if strings.Join(nvda, "|") != "Own menu" {
		t.Errorf("Shift+F10 on the button: NVDA %q, want the page's own status", nvda)
	}
}

// A field focused in the page loses focus when the find bar forwards a key:
// NVDA says nothing then, and Escape brings focus back to the document, not
// the field.
func TestE2EChromeFindBarForwardedKeyBlurs(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, chromeUIServer(t), "/field")
	browseStep(t, b, nvdaMode(action.NVDAModeFocus), press("Tab"))
	browseStep(t, b, press("Control+F"))
	nvda, _, results := browseStep(t, b, press("ArrowDown"))
	if len(nvda) != 0 {
		t.Errorf("ArrowDown: NVDA %q (results %q)", nvda, results)
	}
	if v, _ := b.active.Evaluate(`() => document.activeElement === document.body`); v != true {
		t.Error("the field kept focus in the page")
	}
	nvda, _, results = browseStep(t, b, press("Escape"))
	if strings.Join(nvda, "|") != "Field|document" {
		t.Errorf("Escape: NVDA %q, want the document, not the blurred field (results %q)", nvda, results)
	}
}
