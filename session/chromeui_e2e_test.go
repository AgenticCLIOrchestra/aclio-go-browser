package session

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/mxschmitt/playwright-go"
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
		case "/edit":
			fmt.Fprint(w, `<!doctype html><title>Edit</title><p>Intro</p><input aria-label="Name" value="apple pie">`)
		case "/edit2":
			fmt.Fprint(w, `<!doctype html><title>Edit2</title><input id="a" aria-label="First"><input id="b" aria-label="Second">`)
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
// Control+F. VoiceOver, on in any NVDA mode, hears the find bar the Mac's
// Command+F opens ("Find", its text, "edit text", the text selected), the
// typing echoed and the match count as a polite announcement (not with web
// announcements off); Command+G and Command+Shift+G go between the matches.
func TestE2EChromeFindBar(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, chromeUIServer(t), "/find")
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"))
	// VoiceOver, a separate program, hears the find bar in NVDA's browse
	// mode as in focus mode (see below): the field, the typing echo and
	// the counts, and the page's web area as focus goes back to it; nothing
	// for the keys that only scroll the page or NVDA's review keys.
	findVO := []string{"Find", "apple", "edit text", "apple", "selected", "1 of 3"}
	page := []string{"Fruit", "web content"}
	voWant := map[string][]string{
		"Control+F":                     {"Find", "edit text"},
		"typing apple":                  {"a", "1 of 7", "p", "1 of 3", "p", "l", "e"},
		"F3":                            {"2 of 3"},
		"Enter":                         {"3 of 3"},
		"Enter, wrapping":               {"1 of 3"},
		"Shift+F3":                      {"3 of 3"},
		"Control+Shift+G":               {"2 of 3"},
		"Escape":                        page,
		"Control+F again":               findVO,
		"Control+Enter":                 page,
		"Control+F after Control+Enter": findVO,
		"Escape again":                  page,
	}
	step := func(what string, want []string, as ...action.Action) []string {
		t.Helper()
		nvda, vo, results := browseStep(t, b, as...)
		if want != nil && strings.Join(nvda, "|") != strings.Join(want, "|") {
			t.Errorf("%s: NVDA %q, want %q (results %q)", what, nvda, want, results)
		}
		if strings.Join(vo, "|") != strings.Join(voWant[what], "|") {
			t.Errorf("%s: VoiceOver heard %q, want %q", what, vo, voWant[what])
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
	// The review cursor and object navigation (see winreview.go): the
	// field's text, Chrome's window above it, the tool bar inside;
	// NVDA+NumpadMinus back to the field. The bar keeps focus.
	step("Numpad8", []string{"apple"}, press("Numpad8"))
	step("Numpad1", []string{"l"}, press("Numpad1")) // from the caret, at the end
	step("NVDA+Numpad8", []string{"Fruit - Google Chrome", "window"}, press("NVDA+Numpad8"))
	step("NVDA+Numpad2", []string{"tool bar"}, press("NVDA+Numpad2"))
	step("NVDA+Numpad6", []string{"Find", "edit", "selected apple"}, press("NVDA+Numpad6"))
	step("NVDA+NumpadSubtract", []string{"Move to focus", "Find", "edit", "selected apple"}, press("NVDA+NumpadSubtract"))
	if !findBarFocused(b) {
		t.Error("the review keys closed the find bar")
	}
	step("Control+Enter", nil, press("Control+Enter"))
	if findBarFocused(b) {
		t.Error("Control+Enter left the find bar open")
	}
	step("Control+F after Control+Enter", []string{"Find", "edit", "selected apple", "1 of 3"}, press("Control+F"))
	step("PageDown", []string{}, press("PageDown"))
	step("Escape again", nil, press("Escape"))

	// NVDA+Control+F in focus mode reaches Chrome as Control+F. VoiceOver,
	// on in any NVDA mode, hears the find bar too (below).
	browseStep(t, b, nvdaMode(action.NVDAModeFocus))
	nvda, vo, _ := browseStep(t, b, press("NVDA+Control+f"))
	if want := []string{"Find", "edit", "selected apple", "1 of 3"}; !reflect.DeepEqual(nvda, want) {
		t.Errorf("NVDA+Control+F in focus mode: NVDA %q, want %q", nvda, want)
	}
	if want := []string{"Find", "apple", "edit text", "apple", "selected", "1 of 3"}; !reflect.DeepEqual(vo, want) {
		t.Errorf("NVDA+Control+F in focus mode: VoiceOver %q, want %q", vo, want)
	}
	if !findBarFocused(b) {
		t.Error("NVDA+Control+F in focus mode didn't open the find bar")
	}
	// goTo leaves it, silently.
	browseStep(t, b, goTo(b.active.URL()))
	if findBarFocused(b) {
		t.Error("goTo left the find bar open")
	}

	// The Mac's keys, VoiceOver on: Command+F opens the find bar, which
	// VoiceOver speaks as macOS hands it the views Textfield ("Find", its
	// text, "edit text", the text selected), the match count its polite
	// announcement, the same words NVDA hears; typing is echoed;
	// Command+G and Command+Shift+G go to the next and previous match; a VO
	// key does nothing there; Escape takes focus back to the page, spoken
	// by both.
	browseStep(t, b, nvdaMode(action.NVDAModeFocus))
	nvda, vo, results = browseStep(t, b, press("Meta+f"))
	if want := []string{"Find", "edit", "selected apple", "1 of 3"}; !reflect.DeepEqual(nvda, want) {
		t.Errorf("Meta+f: NVDA %q, want %q", nvda, want)
	}
	if want := []string{"Find", "apple", "edit text", "apple", "selected", "1 of 3"}; !reflect.DeepEqual(vo, want) {
		t.Errorf("Meta+f: VoiceOver %q, want %q", vo, want)
	}
	if !findBarFocused(b) || len(results) != 1 || !strings.Contains(results[0], "Chrome opened its find bar") {
		t.Errorf("Meta+f: find bar %v, results %q", findBarFocused(b), results)
	}
	nvda, vo, _ = browseStep(t, b, typeKeys("p"))
	if !reflect.DeepEqual(nvda, []string{"p", "selection removed", "1 of 7"}) || !reflect.DeepEqual(vo, []string{"p", "1 of 7"}) {
		t.Errorf("typing p in the find bar: NVDA %q, VoiceOver %q", nvda, vo)
	}
	for _, c := range []struct{ key, want string }{{"Meta+g", "2 of 7"}, {"Command+G", "3 of 7"}, {"Meta+Shift+g", "2 of 7"}} {
		if nvda, vo, _ := browseStep(t, b, press(c.key)); !reflect.DeepEqual(nvda, []string{c.want}) || !reflect.DeepEqual(vo, []string{c.want}) {
			t.Errorf("%s in the find bar: NVDA %q, VoiceOver %q, want %q", c.key, nvda, vo, c.want)
		}
	}
	if nvda, vo, results := browseStep(t, b, press("VO+ArrowRight")); len(nvda)+len(vo) != 0 || len(results) != 1 || !strings.Contains(results[0], "the VO key did nothing") || !findBarFocused(b) {
		t.Errorf("VO+ArrowRight in the find bar: NVDA %q, VoiceOver %q, results %q", nvda, vo, results)
	}
	// Command+A selects all in the field, echoed by VoiceOver.
	if _, vo, results := browseStep(t, b, press("Meta+a")); len(results) != 1 || !strings.Contains(results[0], "its text is selected") || len(vo) == 0 {
		t.Errorf("Meta+a in the find bar: VoiceOver %q, results %q", vo, results)
	}
	// The VO lock still toggles with the find bar focused: no trap.
	if _, vo, _ := browseStep(t, b, press("VO+Semicolon")); !reflect.DeepEqual(vo, []string{"VO lock on"}) {
		t.Errorf("VO+Semicolon in the find bar: VoiceOver %q", vo)
	}
	if _, vo, _ := browseStep(t, b, press("Semicolon")); !reflect.DeepEqual(vo, []string{"VO lock off"}) {
		t.Errorf("Semicolon with the VO lock on in the find bar: VoiceOver %q", vo)
	}
	// With VoiceOver's web announcements off, NVDA alone hears the count.
	SetVoiceOverWebAnnouncements(b, false)
	if nvda, vo, _ := browseStep(t, b, press("Meta+g")); !reflect.DeepEqual(nvda, []string{"3 of 7"}) || len(vo) != 0 {
		t.Errorf("Meta+g, web announcements off: NVDA %q, VoiceOver %q", nvda, vo)
	}
	SetVoiceOverWebAnnouncements(b, true)
	nvda, vo, _ = browseStep(t, b, press("Escape"))
	if !reflect.DeepEqual(nvda, []string{"Fruit", "document", "selected"}) || !reflect.DeepEqual(vo, []string{"Fruit", "web content"}) || findBarFocused(b) {
		t.Errorf("Escape from the find bar: NVDA %q, VoiceOver %q", nvda, vo)
	}
}

// Chrome's context menu (chromeui.go): Shift+F10 on a link in browse mode
// (NVDA focusing it first) opens Chrome's menu for it, focus entering the
// menu on its first item, which NVDA says; the arrows move; Escape closes
// it, NVDA hearing focus come back to the document, browse mode kept; the
// Applications key and Open link in new tab open the link in a background
// tab; a page that cancels contextmenu gets no menu, its own reaction heard.
// The page's Print... opens the print preview, both readers saying it as
// after Control+P; a text field's Cut, Paste, Select all and Undo edit it.
// VoiceOver hears none of Chrome's menu.
func TestE2EChromeContextMenu(t *testing.T) {
	e2e(t)
	srv := chromeUIServer(t)
	b := openAnnouncing(t, srv, "/menu")
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"))
	step := func(what string, want []string, as ...action.Action) []string {
		t.Helper()
		nvda, vo, results := browseStep(t, b, as...)
		if want != nil && strings.Join(nvda, "|") != strings.Join(want, "|") {
			t.Errorf("%s: NVDA %q, want %q (results %q)", what, nvda, want, results)
		}
		if chromeMenuOpen(b) && (slices.Contains(vo, "Open link in new tab") || slices.Contains(vo, "menu")) { // VoiceOver may hear the link's focus, not the menu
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

	// The page's menu: Print... opens the print preview, NVDA and
	// VoiceOver saying it as after Control+P; Escape closes it, focus back
	// in the document.
	opened := []string{"Print", "dialog", "Print", "button"}
	browseStep(t, b, js(`document.activeElement.blur()`), press("Control+Home")) // off the button: the page's menu
	step("Shift+F10 on the page", []string{"Back Alt plus Left Arrow", "b"}, press("Shift+F10"))
	nvda, vo, results := browseStep(t, b, press("p"))
	if !slices.Equal(nvda, opened) || len(vo) < 4 || !slices.Equal(vo[:4], opened) || !dialogOpen(gateOf(b)) || chromeMenuOpen(b) {
		t.Errorf("Print...: NVDA %q, VoiceOver %q, want both %q; dialog %v", nvda, vo, opened, dialogOpen(gateOf(b)))
	}
	if len(results) != 1 || !strings.HasPrefix(results[0], "Chrome's context menu: chose Print..., and Chrome opened its print preview") {
		t.Errorf("Print...: results %q", results)
	}
	if nvda, _, _ := browseStep(t, b, press("Escape")); dialogOpen(gateOf(b)) || len(nvda) < 2 || nvda[0] != "Menus" || nvda[1] != "document" {
		t.Errorf("Escape from the print preview: NVDA %q, dialog %v", nvda, dialogOpen(gateOf(b)))
	}

	// A text field's menu, in focus mode: Cut takes the selection out and
	// puts it on the clipboard (NVDA+C reads it, Paste gives it back),
	// Select all selects the field, Undo brings back the cut text. NVDA
	// hears focus come back to the field, then the change as after the
	// keys ("selection removed" as after Control+X).
	e := openAnnouncing(t, srv, "/edit")
	browseStep(t, e, nvdaMode(action.NVDAModeFocus), press("Tab"))
	field := func() string {
		t.Helper()
		v, err := e.active.Evaluate(`() => { const f = document.querySelector('input'); return f.value + '|' + f.value.slice(f.selectionStart, f.selectionEnd); }`)
		if err != nil {
			t.Fatal(err)
		}
		return v.(string)
	}
	back := []string{"Edit", "document", "Name", "edit"}
	for _, c := range []struct {
		what, key string
		nvda      []string
		field     string // its text, then its selection
		result    string
	}{
		{"Cut", "t", append(back, "selected apple pie", "selection removed"), "|", `chose Cut, which cut "apple pie" to the clipboard`},
		{"Paste", "p", append(back, "blank"), "apple pie|", `chose Paste, which inserted "apple pie"`},
		{"Select all", "a", append(back, "apple pie", "apple pie selected"), "apple pie|apple pie", `chose Select all, which selected all of the field's text ("apple pie")`},
		// The field as NVDA says focus coming back to it is what it last
		// noted of it (as after Escape), then "selection removed".
		{"Cut again", "t", nil, "|", `chose Cut, which cut "apple pie"`},
		{"Undo", "u", append(back, "blank", "apple pie selected"), "apple pie|apple pie", `chose Undo, which undid the field's last edit: the field holds "apple pie" now`},
	} {
		if nvda, _, _ := browseStep(t, e, press("Shift+F10")); !slices.Equal(nvda, []string{"Emoji", "e"}) || !chromeMenuOpen(e) {
			t.Fatalf("%s: Shift+F10 in the field: NVDA %q", c.what, nvda)
		}
		nvda, _, results := browseStep(t, e, press(c.key))
		if c.nvda == nil && (len(nvda) < 5 || !slices.Equal(nvda[:4], back) || nvda[len(nvda)-1] != "selection removed") || c.nvda != nil && !slices.Equal(nvda, c.nvda) || chromeMenuOpen(e) {
			t.Errorf("%s: NVDA %q, want %q", c.what, nvda, c.nvda)
		}
		if got := field(); got != c.field {
			t.Errorf("%s: the field holds %q, want %q", c.what, got, c.field)
		}
		if len(results) != 1 || !strings.Contains(results[0], c.result) || !strings.Contains(results[0], "focus went back") {
			t.Errorf("%s: results %q", c.what, results)
		}
		if c.what == "Cut" {
			if e.nvda.clipboard != "apple pie" {
				t.Errorf("Cut: the clipboard holds %q", e.nvda.clipboard)
			}
			if nvda, _, _ := browseStep(t, e, press("NVDA+c")); !slices.Equal(nvda, []string{"apple pie"}) {
				t.Errorf("NVDA+C after Cut: NVDA %q", nvda)
			}
		}
	}
	if v, _ := e.active.Evaluate(`() => document.activeElement === document.querySelector('input')`); v != true {
		t.Error("focus left the field")
	}
	// A page cancelling the cut event keeps its text.
	browseStep(t, e, js(`document.querySelector('input').addEventListener('cut', (ev) => ev.preventDefault())`))
	browseStep(t, e, press("Shift+F10"))
	_, _, results = browseStep(t, e, press("t"))
	if got := field(); got != "apple pie|apple pie" || len(results) != 1 || !strings.Contains(results[0], "the page cancelled the cut event") {
		t.Errorf("Cut, cancelled: the field holds %q, results %q", got, results)
	}
	// A page that cancels the cut, writes its own data and clears the field:
	// the recorded clipboard holds the page's data.
	browseStep(t, e, js(`const f = document.querySelector('input'); f.addEventListener('cut', (ev) => { ev.clipboardData.setData('text/plain', 'OWN'); f.value = ''; })`))
	browseStep(t, e, press("Shift+F10"))
	_, _, results = browseStep(t, e, press("t"))
	if got := field(); !strings.HasPrefix(got, "|") || e.nvda.clipboard != "OWN" || len(results) != 1 || !strings.Contains(results[0], "the page cancelled the cut event") || !strings.Contains(results[0], `the field holds "" now`) {
		t.Errorf("Cut, cancelled and rewritten: the field holds %q, clipboard %q, results %q", got, e.nvda.clipboard, results)
	}

	// Undo chosen in another field than the one that was edited acts on the
	// edited one: focus moves to it.
	two := openAnnouncing(t, srv, "/edit2")
	browseStep(t, two, nvdaMode(action.NVDAModeFocus), press("Tab"), press("x"), press("y"), press("Tab"))
	browseStep(t, two, press("Shift+F10"))
	_, _, results = browseStep(t, two, press("u"))
	v, err := two.active.Evaluate(`() => document.activeElement.id + '|' + document.getElementById('a').value`)
	if err != nil {
		t.Fatal(err)
	}
	if v != "a|" || len(results) != 1 || !strings.Contains(results[0], "undid an edit in another field") || strings.Contains(results[0], "focus went back to the field") {
		t.Errorf("Undo in another field: state %v, results %q", v, results)
	}
}

// Chrome's toolbar and app menu (chromeui.go), Windows' keys: F10 focuses the
// app menu button, NVDA saying "Chrome", "menu button", its popup and its
// tooltip; Enter opens the app menu, NVDA hearing focus enter it on New tab;
// Escape closes it, back on the button, and Escape again gives focus back to
// the page, which NVDA reads. Alt alone and Shift+Alt+T reach the toolbar
// too, the arrows and Tab move between its controls (the address bar among
// them), object navigation finds them in Chrome's tool bar; Alt+F and Alt+E
// open the menu from the page, its History submenu and Find... work, New tab
// opens a tab, Print... the print preview. The page gets none of the keys
// pressed in the toolbar or the menu, and a page cancelling F10's keydown
// keeps Chrome from acting.
// VoiceOver hears none of it.
func TestE2EChromeAppMenu(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, chromeUIServer(t), "/menu")
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"))
	if _, err := b.active.Evaluate(`() => { window.keys = []; addEventListener('keydown', (e) => window.keys.push(e.key), true); }`); err != nil {
		t.Fatal(err)
	}
	pageKeys := func() []string {
		v, err := b.active.Evaluate(`() => { const k = window.keys; window.keys = []; return k; }`)
		if err != nil {
			t.Fatal(err)
		}
		var keys []string
		for _, k := range v.([]any) {
			keys = append(keys, k.(string))
		}
		return keys
	}
	step := func(what string, want []string, as ...action.Action) []string {
		t.Helper()
		nvda, vo, results := browseStep(t, b, as...)
		if want != nil && strings.Join(nvda, "|") != strings.Join(want, "|") {
			t.Errorf("%s: NVDA %q, want %q (results %q)", what, nvda, want, results)
		}
		if len(vo) != 0 {
			t.Errorf("%s: VoiceOver heard %q, want nothing", what, vo)
		}
		return results
	}
	chrome := []string{"Chrome", "menu button", "sub Menu", "Customize and control Google Chrome"}
	newTab := []string{"New tab Ctrl plus T", "t"}

	// F10, then Enter: the app menu button, then the menu on New tab.
	results := step("F10", chrome, press("F10"))
	if !toolbarFocused(b.nvda) || len(results) != 1 || !strings.Contains(results[0], `Chrome focused "Chrome" in its toolbar (F10 or Alt)`) {
		t.Fatalf("F10: toolbar %v, results %q", toolbarFocused(b.nvda), results)
	}
	if NVDAMode(b) != action.NVDAModeBrowse {
		t.Errorf("in the toolbar: mode %q, want the document's (browse) kept", NVDAMode(b))
	}
	step("Enter", newTab, press("Enter"))
	if !chromeMenuOpen(b) || b.nvda.chromeMenu.kind != ctxApp {
		t.Fatal("Enter on Chrome didn't open the app menu")
	}
	step("ArrowDown", []string{"New window Ctrl plus N", "n"}, press("ArrowDown"))
	// Escape: back on the button; Escape again: the page, its document and
	// the line at NVDA's cursor.
	step("Escape", chrome, press("Escape"))
	if chromeMenuOpen(b) || !toolbarFocused(b.nvda) {
		t.Errorf("Escape in the menu: menu %v, toolbar %v", chromeMenuOpen(b), toolbarFocused(b.nvda))
	}
	step("Escape again", []string{"Menus", "document", "Intro"}, press("Escape"))
	if nativeUIOpen(b.nvda) || NVDAMode(b) != action.NVDAModeBrowse {
		t.Errorf("Escape from the toolbar: Chrome's UI %v, mode %q", nativeUIOpen(b.nvda), NVDAMode(b))
	}
	// The page got F10's keydown first (it may cancel it), none of the
	// keys pressed in the toolbar or the menu.
	if got := pageKeys(); !reflect.DeepEqual(got, []string{"F10"}) {
		t.Errorf("the page's keydowns: %q, want F10 alone", got)
	}

	// Alt alone, then the arrows and Tab round the toolbar: the address bar,
	// Chrome, Back (the tab came from /blank; Forward, with no next page, is
	// skipped).
	step("Alt", chrome, press("Alt"))
	results = step("ArrowLeft", nil, press("ArrowLeft"))
	if !omniboxFocused(b) || len(results) != 1 || !strings.Contains(results[0], "focus moved to its address bar") {
		t.Errorf("ArrowLeft to the address bar: focused %v, results %q", omniboxFocused(b), results)
	}
	step("Tab", chrome, press("Tab"))
	back := []string{"Back", "button", "Press to go back, context menu to see history"}
	step("ArrowRight, wrapping", back, press("ArrowRight"))
	// Object navigation: the button's tool bar, Forward unavailable, the
	// app menu button its last object.
	step("NVDA+Numpad8", []string{"tool bar"}, press("NVDA+Numpad8"))
	step("NVDA+Numpad2", back, press("NVDA+Numpad2"))
	step("NVDA+Numpad6", []string{"Forward", "button", "unavailable", "Press to go forward, context menu to see history"}, press("NVDA+Numpad6"))
	browseStep(t, b, press("NVDA+Numpad6"), press("NVDA+Numpad6"))
	step("NVDA+Numpad6 to Chrome", chrome, press("NVDA+Numpad6"))
	step("NVDA+Numpad6 past it", []string{"No next"}, press("NVDA+Numpad6"))
	step("Escape from Back", []string{"Menus", "document", "Intro"}, press("Escape"))

	// Shift+Alt+T: the first enabled control, Back.
	results = step("Shift+Alt+T", back, press("Shift+Alt+T"))
	if len(results) != 1 || !strings.Contains(results[0], "(Shift+Alt+T)") {
		t.Errorf("Shift+Alt+T: results %q", results)
	}
	step("Escape", nil, press("Escape"))

	// Alt+F from the page: the menu, focus going back to the page.
	step("Alt+F", newTab, press("Alt+F"))
	step("Escape from Alt+F's menu", []string{"Menus", "document", "Intro"}, press("Escape"))
	// History: its submenu, nothing closed yet; Find... opens the find bar.
	step("Alt+E", newTab, press("Alt+E"))
	step("History", []string{"History Ctrl plus H", "h"}, press("h")) // its mnemonic alone: opens it
	step("ArrowLeft", []string{"History", "sub Menu", "h"}, press("ArrowLeft"))
	if nvda, _, _ := browseStep(t, b, press("f")); !reflect.DeepEqual(nvda, []string{"Find", "edit", "blank"}) {
		t.Errorf("Find...: NVDA %q", nvda) // VoiceOver hears the find bar as Control+F's
	}
	if !findBarFocused(b) || chromeMenuOpen(b) {
		t.Errorf("Find...: find bar %v, menu %v", findBarFocused(b), chromeMenuOpen(b))
	}
	browseStep(t, b, press("Escape"))
	// An item not simulated says so, focus back in the page.
	browseStep(t, b, press("Alt+F"))
	results = step("Settings", nil, press("g"))
	if chromeMenuOpen(b) || len(results) != 1 || !strings.Contains(results[0], "Settings, which isn't simulated") {
		t.Errorf("Settings: menu %v, results %q", chromeMenuOpen(b), results)
	}
	// New tab: a new tab, its address bar focused.
	pages := len(b.context.Pages())
	browseStep(t, b, press("Alt+F"))
	if nvda, _, _ := browseStep(t, b, press("Enter")); !reflect.DeepEqual(nvda, []string{"Address and search bar", "edit", "blank"}) {
		t.Errorf("New tab: NVDA %q", nvda) // VoiceOver hears the address bar as Control+T's
	}
	if n := len(b.context.Pages()); n != pages+1 || !omniboxFocused(b) {
		t.Errorf("New tab: %d tabs (was %d), address bar %v", n, pages, omniboxFocused(b))
	}
	browseStep(t, b, press("Control+W"))
	if got := pageKeys(); !reflect.DeepEqual(got, []string{"Alt", "Shift", "Alt", "T", "Alt", "F", "Alt", "E", "Alt", "F", "Alt", "F"}) {
		t.Errorf("the page's keydowns: %q, want Alt, Shift+Alt+T, Alt+F, Alt+E, Alt+F twice alone", got)
	}

	// Print... (its mnemonic): the menu closes and Chrome's print preview
	// opens, NVDA and VoiceOver saying it as after Control+P; the page gets
	// no key of it. Escape closes it, focus back in the document.
	opened := []string{"Print", "dialog", "Print", "button"}
	step("Alt+F for Print...", newTab, press("Alt+F"))
	nvda, vo, results := browseStep(t, b, press("p"))
	if !slices.Equal(nvda, opened) || len(vo) < 4 || !slices.Equal(vo[:4], opened) || !dialogOpen(gateOf(b)) || chromeMenuOpen(b) {
		t.Errorf("Print...: NVDA %q, VoiceOver %q, want both %q; dialog %v", nvda, vo, opened, dialogOpen(gateOf(b)))
	}
	if len(results) != 1 || !strings.HasPrefix(results[0], "Chrome's app menu: chose Print..., and Chrome opened its print preview") {
		t.Errorf("Print...: results %q", results)
	}
	nvda, vo, _ = browseStep(t, b, press("Escape"))
	if dialogOpen(gateOf(b)) || !slices.Equal(nvda, []string{"Menus", "document", "Intro"}) || len(vo) == 0 {
		t.Errorf("Escape from the print preview: NVDA %q, VoiceOver %q, dialog %v", nvda, vo, dialogOpen(gateOf(b)))
	}
	if got := pageKeys(); !reflect.DeepEqual(got, []string{"Alt", "F"}) {
		t.Errorf("the page's keydowns for Print...: %q, want Alt+F alone", got)
	}

	// A page that cancels F10's keydown keeps Chrome from acting.
	if _, err := b.active.Evaluate(`() => addEventListener('keydown', (e) => { if (e.key === 'F10') e.preventDefault(); })`); err != nil {
		t.Fatal(err)
	}
	results = step("F10, cancelled", []string{}, press("F10"))
	if toolbarFocused(b.nvda) || len(results) != 1 || !strings.Contains(results[0], "The page cancelled F10") {
		t.Errorf("F10, cancelled: toolbar %v, results %q", toolbarFocused(b.nvda), results)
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

// Command+ArrowLeft / ArrowRight in Chrome's find bar and address bar are the
// field's caret move to the line's start or end, not Chrome's back / forward.
func TestE2EChromeBarsCommandArrows(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, chromeUIServer(t), "/find")
	browseStep(t, b, nvdaMode(action.NVDAModeFocus))
	url := b.active.URL()
	for _, open := range []string{"Meta+f", "Meta+l"} {
		browseStep(t, b, press(open))
		if !findBarFocused(b) && !omniboxFocused(b) {
			t.Fatalf("%s: no bar focused", open)
		}
		// "ap", Home, "x", End, "y": the bar holds "xapy", so both keys moved
		// the caret and neither navigated nor closed the bar.
		browseStep(t, b, typeKeys("ap"), press("Meta+ArrowLeft"), typeKeys("x"), press("Meta+ArrowRight"), typeKeys("y"))
		if !findBarFocused(b) && !omniboxFocused(b) {
			t.Fatalf("%s: the bar closed", open)
		}
		if got := barText(b); got != "xapy" {
			t.Errorf("%s then ap, Meta+ArrowLeft, x, Meta+ArrowRight, y: the bar holds %q, want xapy", open, got)
		}
		if b.active.URL() != url {
			t.Fatalf("%s: navigated to %s", open, b.active.URL())
		}
		nvda, _, _ := browseStep(t, b, press("Meta+a"))
		if want := []string{"xapy selected"}; !reflect.DeepEqual(nvda, want) {
			t.Errorf("%s then Meta+a: NVDA %q, want %q", open, nvda, want)
		}
		browseStep(t, b, press("Escape"))
		if omniboxFocused(b) {
			browseStep(t, b, press("Escape"))
		}
	}
}

// barText is the text of Chrome's find bar or address bar, whichever has focus.
func barText(b *Browser) string {
	switch {
	case b.nvda == nil:
	case b.nvda.findBar != nil:
		return string(b.nvda.findBar.field.text)
	case b.nvda.omnibox != nil:
		return string(b.nvda.omnibox.field.text)
	}
	return ""
}

// VO+Shift+M (chromeui.go): on a link, with the page not cancelling its
// contextmenu event, Chrome's Mac menu for the link opens and VoiceOver says
// "menu" and its first item, each item as its Mac title and "menu item"; the
// arrows move, wrapping; letters typed close together select the first enabled item starting with them;
// Escape closes it, saying nothing; Return on Open Link in New Tab opens the
// link in a background tab. NVDA hears none of the menu, and its own menu
// stays shut. A page that cancels contextmenu gets no Chrome menu, and the
// result says so. On a <select> or a menu button VO+Shift+M presses it as
// VO+Space does (the select's menu opening, the button clicked), with no
// contextmenu event and both readers hearing what VO+Space gives; a
// role=combobox still gets Chrome's menu.
func TestE2EChromeContextMenuVoiceOver(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, chromeUIServer(t), "/menu")
	browseStep(t, b, nvdaMode(action.NVDAModeFocus), press("Tab")) // the link
	step := func(what string, want []string, as ...action.Action) []string {
		t.Helper()
		nvda, vo, results := browseStep(t, b, as...)
		if want != nil && strings.Join(vo, "|") != strings.Join(want, "|") {
			t.Errorf("%s: VoiceOver %q, want %q (results %q)", what, vo, want, results)
		}
		if len(nvda) != 0 {
			t.Errorf("%s: NVDA heard %q", what, nvda)
		}
		if chromeMenuOpen(b) {
			t.Errorf("%s: NVDA's menu opened", what)
		}
		return results
	}

	results := step("VO+Shift+M on the link", []string{"menu", "Open Link in New Tab", "menu item"}, press("VO+Shift+M"))
	if !voChromeMenuOpen(b) || len(results) != 1 || !strings.Contains(results[0], "Chrome opened its context menu for the item (the link's menu)") {
		t.Fatalf("VO+Shift+M: menu %v, results %q", voChromeMenuOpen(b), results)
	}
	step("ArrowDown", []string{"Open Link in New Window", "menu item"}, press("ArrowDown"))
	step("ArrowUp", []string{"Open Link in New Tab", "menu item"}, press("ArrowUp"))
	step("ArrowUp, wrapping", []string{"Inspect", "menu item"}, press("ArrowUp"))
	step("typing co", []string{"Copy Link Address", "menu item"}, typeKeys("co"))
	step("typing op", []string{"Open Link in New Tab", "menu item"}, typeKeys("op"))
	step("Shift+F10 in the menu", []string{}, press("Shift+F10"))
	results = step("Escape", []string{}, press("Escape"))
	if voChromeMenuOpen(b) || len(results) != 1 || !strings.Contains(results[0], "closed its context menu") {
		t.Errorf("Escape: menu %v, results %q", voChromeMenuOpen(b), results)
	}
	if v, _ := b.active.Evaluate(`() => document.activeElement.textContent`); v != "Go there" {
		t.Errorf("after Escape: focus on %v, want the link", v)
	}

	// Open the menu again, ArrowDown and back to Open Link in New Tab,
	// Return: a background tab, the page keeping the front.
	step("VO+Shift+M again", []string{"menu", "Open Link in New Tab", "menu item"}, press("VO+Shift+M"))
	step("ArrowDown", []string{"Open Link in New Window", "menu item"}, press("ArrowDown"))
	step("ArrowUp", []string{"Open Link in New Tab", "menu item"}, press("ArrowUp"))
	pages := len(b.context.Pages())
	results = step("Return", nil, press("Enter"))
	if n := len(b.context.Pages()); n != pages+1 || voChromeMenuOpen(b) || !strings.HasSuffix(b.active.URL(), "/menu") {
		t.Errorf("Open Link in New Tab: %d tabs (was %d), menu %v, active %s, results %q", n, pages, voChromeMenuOpen(b), b.active.URL(), results)
	}
	if len(results) != 1 || !strings.Contains(results[0], "Open Link in New Tab, which opened") || !strings.Contains(results[0], "/target") {
		t.Errorf("Open Link in New Tab: results %q", results)
	}

	// A text field's menu: Cut, Undo and Select All run Chrome's editing
	// commands on it as on Windows (and as Command+X, Z and A do), focus
	// staying in the field, VoiceOver echoing the change as after the keys;
	// the page's menu's Print… opens the print preview, VoiceOver saying it
	// as after Command+P.
	e := openAnnouncing(t, chromeUIServer(t), "/edit")
	browseStep(t, e, nvdaMode(action.NVDAModeFocus), press("Tab")) // the field, all of it selected
	field := func() string {
		t.Helper()
		v, err := e.active.Evaluate(`() => { const f = document.querySelector('input'); return (document.activeElement === f) + '|' + f.value + '|' + f.value.slice(f.selectionStart, f.selectionEnd); }`)
		if err != nil {
			t.Fatal(err)
		}
		return v.(string)
	}
	for _, c := range []struct {
		item, typed string
		vo          []string
		field       string
		result      string
	}{
		{"Cut", "cu", []string{"(lower pitch)", "apple pie"}, "true||", `Chrome's context menu: chose Cut, which cut "apple pie" to the clipboard (it holds "apple pie"), leaving the field holding ""; focus went back to the field.`},
		{"Undo", "u", []string{"apple pie"}, "true|apple pie|apple pie", `Chrome's context menu: chose Undo, which undid the field's last edit: the field holds "apple pie" now; focus went back to the field.`},
		{"Select All", "s", []string{"apple pie", "selected"}, "true|apple pie|apple pie", `Chrome's context menu: chose Select All, which selected all of the field's text ("apple pie"); focus went back to the field.`},
	} {
		if c.item == "Select All" {
			browseStep(t, e, js(`const f = document.querySelector('input'); f.setSelectionRange(f.value.length, f.value.length)`))
		}
		if _, vo, _ := browseStep(t, e, press("VO+Shift+M")); strings.Join(vo, "|") != "menu|Emoji ampersand Symbols|menu item" {
			t.Fatalf("%s: VO+Shift+M in the field: VoiceOver %q", c.item, vo)
		}
		if _, vo, _ := browseStep(t, e, typeKeys(c.typed)); len(vo) == 0 || vo[0] != c.item {
			t.Errorf("%s: typing %q: VoiceOver %q", c.item, c.typed, vo)
		}
		_, vo, results := browseStep(t, e, press("Enter"))
		if strings.Join(vo, "|") != strings.Join(c.vo, "|") {
			t.Errorf("%s: VoiceOver %q, want %q (results %q)", c.item, vo, c.vo, results)
		}
		if got := field(); got != c.field {
			t.Errorf("%s: the field is %q, want %q", c.item, got, c.field)
		}
		if voChromeMenuOpen(e) || chromeMenuOpen(e) || len(results) != 1 || results[0] != c.result {
			t.Errorf("%s: menu %v / %v, results %q, want %q", c.item, voChromeMenuOpen(e), chromeMenuOpen(e), results, c.result)
		}
		if c.item == "Cut" && e.nvda.clipboard != "apple pie" {
			t.Errorf("Cut: the clipboard holds %q", e.nvda.clipboard)
		}
	}
	// The page's menu, from the paragraph before the field (the page's
	// first item): Print….
	if _, vo, results := browseStep(t, e, js(`document.activeElement.blur()`), press("VO+Shift+Home")); len(vo) == 0 || vo[len(vo)-1] != "Intro" {
		t.Errorf("VO+Shift+Home: VoiceOver %q, results %q", vo, results)
	}
	if _, vo, results := browseStep(t, e, press("VO+Shift+M")); len(vo) == 0 || vo[0] != "menu" || len(results) != 1 || !strings.Contains(results[0], "(the page's menu)") {
		t.Fatalf("VO+Shift+M on the paragraph: VoiceOver %q, results %q", vo, results)
	}
	browseStep(t, e, typeKeys("pr"))
	opened := []string{"Print", "dialog", "Print", "button"}
	_, vo, results := browseStep(t, e, press("Enter"))
	if len(vo) < 4 || !slices.Equal(vo[:4], opened) || !dialogOpen(gateOf(e)) || voChromeMenuOpen(e) {
		t.Errorf("Print…: VoiceOver %q, want %q first; dialog %v", vo, opened, dialogOpen(gateOf(e)))
	}
	if len(results) != 1 || !strings.HasPrefix(results[0], "Chrome's context menu: chose Print…, and Chrome opened its print preview") {
		t.Errorf("Print…: results %q", results)
	}
	browseStep(t, e, press("Escape"))
	if dialogOpen(gateOf(e)) {
		t.Error("Escape didn't close the print preview")
	}

	// The button cancels contextmenu: no Chrome menu, and the result says so.
	browseStep(t, b, press("Tab"))
	_, _, results = browseStep(t, b, press("VO+Shift+M"))
	if voChromeMenuOpen(b) || chromeMenuOpen(b) || len(results) != 1 || !strings.Contains(results[0], "cancelled the contextmenu event") || !strings.Contains(results[0], "Chrome opened no menu") {
		t.Errorf("VO+Shift+M on the button: menu %v, results %q", voChromeMenuOpen(b), results)
	}

	// On a <select> or a menu button (aria-haspopup) AXShowMenu is the
	// default action (Chromium's AlsoUseShowMenuActionForDefaultAction):
	// VO+Shift+M presses it as VO+Space does, with no contextmenu event and
	// no Chrome menu, both readers hearing what VO+Space gives. A
	// role=combobox still gets Chrome's menu.
	p := openAnnouncing(t, pageServer(t, `<!doctype html><title>Popups</title>
<label for="fruit">Fruit</label>
<select id="fruit"><option>Apples</option><option selected>Bananas</option><option>Cherries</option></select>
<button type="button" id="mb" aria-haspopup="menu" onclick="window.clicks++; document.getElementById('s').textContent = 'Menu ' + window.clicks">Actions</button>
<div role="combobox" id="cb" tabindex="0" aria-expanded="false" aria-label="Colour">Red</div>
<div role="status" id="s"></div>
<script>window.clicks = 0; window.menus = 0; document.addEventListener('contextmenu', () => window.menus++, true);</script>`), "/")
	browseStep(t, p, nvdaMode(action.NVDAModeFocus))
	counts := func() string {
		t.Helper()
		v, err := p.active.Evaluate(`() => window.menus + ',' + window.clicks`)
		if err != nil {
			t.Fatal(err)
		}
		return fmt.Sprint(v)
	}
	settle := func() {
		t.Helper()
		if nvda, vo, _ := browseStep(t, p, press("Escape")); len(nvda)+len(vo) > 0 {
			browseStep(t, p) // the speech of closing, taken
		}
	}
	// opening presses key on the select and takes the speech of its menu
	// opening, which comes after the action.
	opening := func(key string) (nvda, vo, results []string) {
		t.Helper()
		p.active.Focus("#fruit")
		browseStep(t, p)
		for _, d := range Perform(p, []action.Action{press(key)}) {
			if !d.Succeeded {
				t.Fatalf("%s failed: %s", key, *d.Reason)
			}
			if d.Result != nil {
				results = append(results, *d.Result)
			}
		}
		vo, nvda = heardBoth(t, p, "checkmark", 2*time.Second)
		moreVO, moreNVDA := heardBoth(t, p, "", 400*time.Millisecond)
		return append(nvda, moreNVDA...), append(vo, moreVO...), results
	}
	// The select, VO+Space then VO+Shift+M: the same Mac menu speech
	// ("menu", "3 items", the selected option, "checkmark"), NVDA the same.
	spaceNVDA, spaceVO, _ := opening("VO+Space")
	if want := []string{"menu", "3 items", "Bananas", "checkmark"}; !reflect.DeepEqual(spaceVO, want) {
		t.Errorf("VO+Space on the select: VoiceOver %q, want %q", spaceVO, want)
	}
	settle()
	nvda, vo, results := opening("VO+Shift+M")
	if !reflect.DeepEqual(vo, spaceVO) || !reflect.DeepEqual(nvda, spaceNVDA) || len(results) != 1 || !strings.Contains(results[0], "VoiceOver pressed the pop-up button or <select>") {
		t.Errorf("VO+Shift+M on the select: NVDA %q, VoiceOver %q, results %q; want VO+Space's NVDA %q, VoiceOver %q", nvda, vo, results, spaceNVDA, spaceVO)
	}
	if voChromeMenuOpen(p) || chromeMenuOpen(p) || counts() != "0,0" {
		t.Errorf("VO+Shift+M on the select: Chrome menu %v / %v, contextmenu events, clicks %s; want no menu, 0,0", voChromeMenuOpen(p), chromeMenuOpen(p), counts())
	}
	settle()

	// The menu button: clicked, the page's change heard as with VO+Space.
	p.active.Focus("#mb")
	browseStep(t, p)
	spaceNVDA, spaceVO, _ = browseStep(t, p, press("VO+Space"))
	nvda, vo, results = browseStep(t, p, press("VO+Shift+M"))
	if counts() != "0,2" || voChromeMenuOpen(p) || chromeMenuOpen(p) || len(results) != 1 || !strings.Contains(results[0], "VoiceOver pressed the pop-up button or <select>") {
		t.Errorf("VO+Shift+M on the menu button: contextmenu events, clicks %s, Chrome menu %v / %v, results %q; want 0,2 and no menu", counts(), voChromeMenuOpen(p), chromeMenuOpen(p), results)
	}
	if strings.ReplaceAll(strings.Join(vo, "|"), "Menu 2", "Menu 1") != strings.Join(spaceVO, "|") || strings.ReplaceAll(strings.Join(nvda, "|"), "Menu 2", "Menu 1") != strings.Join(spaceNVDA, "|") || !slices.Contains(vo, "Menu 2") {
		t.Errorf("VO+Shift+M on the menu button: NVDA %q, VoiceOver %q; want VO+Space's (NVDA %q, VoiceOver %q) with Menu 2", nvda, vo, spaceNVDA, spaceVO)
	}

	// A role=combobox isn't a pop-up button: Chrome's context menu.
	p.active.Focus("#cb")
	browseStep(t, p)
	_, _, results = browseStep(t, p, press("VO+Shift+M"))
	if !voChromeMenuOpen(p) || counts() != "1,2" || len(results) != 1 || !strings.Contains(results[0], "Chrome opened its context menu") {
		t.Errorf("VO+Shift+M on the combobox: Chrome menu %v, contextmenu events, clicks %s, results %q", voChromeMenuOpen(p), counts(), results)
	}
}

// AXShowMenu puts the menu at the element's centre, so a selection elsewhere
// doesn't make the selection's menu (Chromium's IsSelected(location)); the
// Applications key, with no element, still does.
func TestE2EVoiceOverMenuTargetSelection(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, pageServer(t, `<!doctype html><title>Sel</title><p id=a>First paragraph</p><p id=b>Second paragraph</p>`), "/")
	kind := func(js string) string {
		t.Helper()
		v, err := b.active.Evaluate(js)
		if err != nil {
			t.Fatal(err)
		}
		m, _ := v.(map[string]interface{})
		k, _ := m["kind"].(string)
		return k
	}
	b.active.Evaluate(`() => { const r = document.createRange(); r.selectNodeContents(document.getElementById('a')); const s = getSelection(); s.removeAllRanges(); s.addRange(r); }`)
	if k := kind(`() => (` + contextMenuKindJS + `)(document.getElementById('b'), true)`); k != "page" {
		t.Errorf("selection elsewhere, located: kind %q, want page", k)
	}
	if k := kind(`() => (` + contextMenuKindJS + `)(document.getElementById('a'), true)`); k != "selection" {
		t.Errorf("selected element, located: kind %q, want selection", k)
	}
	if k := kind(`() => (` + contextMenuKindJS + `)(document.getElementById('b'), false)`); k != "selection" {
		t.Errorf("selection elsewhere, not located: kind %q, want selection", k)
	}
}

// findFramesServer serves the page Chrome's find bar searches across frames
// and field values on: "mango" in a text field's value and in a srcdoc
// iframe below the fold; "kiwi" split across two blocks (no match), in a
// paragraph with an inline element (a match), in the srcdoc frame and in a
// cross-site iframe (localhost, another port: its own process).
func findFramesServer(t *testing.T) *httptest.Server {
	t.Helper()
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<!doctype html><title>Abroad</title><p>Kiwi abroad.</p>`)
	}))
	t.Cleanup(other.Close)
	otherURL := strings.Replace(other.URL, "127.0.0.1", "localhost", 1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprintf(w, `<!doctype html><title>Frames</title>
<p id="intro">Intro</p>
<input aria-label="Note" value="a mango">
<div style="height:3000px"></div>
<iframe id="inline" title="Inline" srcdoc="<p>A mango and a kiwi.</p>"></iframe>
<iframe id="other" title="Other" src="%s/kiwi"></iframe>
<div>ki</div><div>wi</div>
<p>Ripe <b>ki</b>wi.</p>`, otherURL)
	}))
	t.Cleanup(srv.Close)
	return srv
}

// Chrome's find bar searches every frame and the text fields' values
// (chromeui.go): "mango" in a field and in an iframe is "1 of 2", the
// field's first (the top document's matches before its frames', as
// FindRequestManager walks the frame tree), the frame's scrolled into view;
// "kiwi" isn't joined across blocks, is across an inline element, and is
// found in a cross-site frame. Tab and Shift+Tab go round the field and
// the Previous, Next and Close buttons, NVDA speaking each as a focused
// button, VoiceOver nothing; Enter or Space press them. Escape on a match
// in a frame ends the session there, the match selected in the frame; on
// one in a field the field is focused. A click leaves the bar open without
// focus, F3 giving it focus again and going on; goTo closes it. VoiceOver
// hears the field and the counts as before.
func TestE2EChromeFindBarFrames(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, findFramesServer(t), "/")
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"))
	step := func(what string, want, voWant []string, as ...action.Action) []string {
		t.Helper()
		nvda, vo, results := browseStep(t, b, as...)
		if want != nil && strings.Join(nvda, "|") != strings.Join(want, "|") {
			t.Errorf("%s: NVDA %q, want %q (results %q)", what, nvda, want, results)
		}
		if voWant != nil && strings.Join(vo, "|") != strings.Join(voWant, "|") {
			t.Errorf("%s: VoiceOver %q, want %q (results %q)", what, vo, voWant, results)
		}
		return results
	}
	none := []string{}
	frame := func() playwright.Frame {
		t.Helper()
		for _, f := range b.active.Frames() {
			if strings.HasPrefix(f.URL(), "about:srcdoc") {
				return f
			}
		}
		t.Fatal("no srcdoc frame")
		return nil
	}

	step("Control+F", []string{"Find", "edit", "blank"}, []string{"Find", "edit text"}, press("Control+F"))
	results := step("typing mango", []string{"m", "1 of 2", "a", "n", "g", "o"}, []string{"m", "1 of 2", "a", "n", "g", "o"}, typeKeys("mango"))
	if len(results) != 1 || !strings.Contains(results[0], `"mango": match 1/2 on the page.`) {
		t.Errorf("typing mango: results %q, want the field's match first, not in a frame", results)
	}
	// Tab: the Previous button, then Next; VoiceOver hears no move.
	results = step("Tab", []string{"Previous", "button"}, none, press("Tab"))
	if len(results) != 1 || !strings.Contains(results[0], "its Previous button") {
		t.Errorf("Tab: results %q", results)
	}
	step("Tab again", []string{"Next", "button"}, none, press("Tab"))
	// Enter on Next: the frame's match, scrolled into view.
	results = step("Enter on Next", []string{"2 of 2"}, []string{"2 of 2"}, press("Enter"))
	if len(results) != 1 || !strings.Contains(results[0], "2/2 on the page (in a frame)") {
		t.Errorf("Enter on Next: results %q", results)
	}
	if v, err := b.active.Evaluate(`() => { const r = document.getElementById('inline').getBoundingClientRect(); return r.top >= 0 && r.bottom <= innerHeight; }`); err != nil || v != true {
		t.Errorf("the frame holding the active match isn't in view: %v (%v)", v, err)
	}
	step("Space on Next", []string{"1 of 2"}, []string{"1 of 2"}, press("Space"))
	step("Shift+Tab", []string{"Previous", "button"}, none, press("Shift+Tab"))
	step("Space on Previous", []string{"2 of 2"}, []string{"2 of 2"}, press("Space"))
	step("typing on a button", none, none, typeKeys("x"))
	step("Tab to Close", []string{"Next", "button"}, none, press("Tab"))
	step("Tab to Close", []string{"Close find bar", "button"}, none, press("Tab"))
	step("Tab, wrapping", []string{"Find", "edit", "mango"}, none, press("Tab"))
	step("Shift+Tab, wrapping", []string{"Close find bar", "button"}, none, press("Shift+Tab"))
	step("Control+F on a button", []string{"Find", "edit", "selected mango"}, none, press("Control+F"))
	if b.nvda.findBar == nil || b.nvda.findBar.field.focus != jsField || string(b.nvda.findBar.field.text) != "mango" {
		t.Fatal("Control+F didn't take focus back to the find bar's field")
	}

	// Escape on the frame's match: the find session ends, the match
	// selected in the frame, focus back in the page, spoken as for a match
	// in the top document: its title, then the line at NVDA's cursor.
	nvda, vo, results := browseStep(t, b, press("Escape"))
	if findBarFocused(b) || b.nvda.findBarIdle != nil {
		t.Errorf("Escape on the frame's match: bar focused %v, left open %v (results %q)", findBarFocused(b), b.nvda.findBarIdle != nil, results)
	}
	if !reflect.DeepEqual(nvda, []string{"Frames", "document", "Intro"}) || !reflect.DeepEqual(vo, []string{"Frames", "web content"}) {
		t.Errorf("Escape on the frame's match: NVDA %q, VoiceOver %q (results %q)", nvda, vo, results)
	}
	if len(results) != 1 || !strings.Contains(results[0], `the match ("mango") left selected`) {
		t.Errorf("Escape on the frame's match: results %q", results)
	}
	if sel, err := frame().Evaluate(`() => getSelection().toString()`); err != nil || sel != "mango" {
		t.Errorf("the frame's selection after Escape: %v (%v), want mango", sel, err)
	}

	// kiwi: "ki" and "wi" in two blocks aren't joined; across <b> they are;
	// the top document's match first, then the srcdoc frame's, then the
	// cross-site frame's.
	step("Control+F again", []string{"Find", "edit", "selected mango", "1 of 2"}, []string{"Find", "mango", "edit text", "mango", "selected", "1 of 2"}, press("Control+F"))
	step("typing kiwi", []string{"k", "selection removed", "1 of 4", "i", "w", "1 of 3", "i"}, nil, typeKeys("kiwi"))
	results = step("Shift+F3", []string{"3 of 3"}, []string{"3 of 3"}, press("Shift+F3"))
	if len(results) != 1 || !strings.Contains(results[0], "(in a frame)") {
		t.Errorf("Shift+F3 to the cross-site frame's match: results %q", results)
	}
	step("Shift+Enter", []string{"2 of 3"}, []string{"2 of 3"}, press("Shift+Enter"))
	step("Shift+Enter again", []string{"1 of 3"}, []string{"1 of 3"}, press("Shift+Enter"))

	// A click leaves the bar open without focus; F3 gives it focus again
	// and goes on from its active match.
	browseStep(t, b, click("#intro"))
	if findBarFocused(b) || b.nvda.findBarIdle == nil {
		t.Errorf("after a click: bar focused %v, left open %v", findBarFocused(b), b.nvda.findBarIdle != nil)
	}
	results = step("F3 on the bar left open", []string{"Find", "edit", "selected kiwi", "2 of 3"}, []string{"Find", "kiwi", "edit text", "kiwi", "selected", "2 of 3"}, press("F3"))
	if len(results) != 1 || !strings.Contains(results[0], "gave focus back to its find bar") {
		t.Errorf("F3 on the bar left open: results %q", results)
	}
	step("Shift+F3", []string{"1 of 3"}, []string{"1 of 3"}, press("Shift+F3"))
	browseStep(t, b, press("Escape"))
	if sel, err := b.active.Evaluate(`() => getSelection().toString()`); err != nil || sel != "kiwi" {
		t.Errorf("the page's selection after Escape: %v (%v), want kiwi", sel, err)
	}

	// Escape on the field's match: the field focused.
	step("Control+F, kiwi", nil, nil, press("Control+F"))
	step("typing mango again", nil, nil, typeKeys("mango"))
	browseStep(t, b, press("Escape"))
	if v, err := b.active.Evaluate(`() => document.activeElement && document.activeElement.getAttribute('aria-label')`); err != nil || v != "Note" {
		t.Errorf("Escape on the field's match: focus on %v (%v), want the Note field", v, err)
	}

	// A click, then goTo: the page navigated, the bar is closed; F3 opens it.
	step("Control+F once more", nil, nil, press("Control+F"))
	browseStep(t, b, click("#intro"))
	browseStep(t, b, goTo(b.active.URL()))
	results = step("F3 after goTo", nil, nil, press("F3"))
	if len(results) != 1 || !strings.Contains(results[0], "Chrome opened its find bar") {
		t.Errorf("F3 after goTo: results %q", results)
	}
}

// Escape from the find bar when Chrome focuses the link holding the match, in
// focus mode: focus moves from the bar's field to the link, so NVDA says the
// root document (a new focus ancestor) before it, as when focus doesn't move.
func TestE2EChromeFindBarEscapeFocusedLink(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, pageServer(t, `<!doctype html><title>Probe</title><p>Intro</p><p><a href="/x">kiwi</a></p>`), "/")
	browseStep(t, b, nvdaMode(action.NVDAModeFocus))
	browseStep(t, b, press("Control+F"))
	browseStep(t, b, typeKeys("kiwi"))
	nvda, _, results := browseStep(t, b, press("Escape"))
	if want := []string{"Probe", "document", "kiwi", "link"}; !reflect.DeepEqual(nvda, want) {
		t.Errorf("Escape: NVDA %q, want %q (results %q)", nvda, want, results)
	}
}
