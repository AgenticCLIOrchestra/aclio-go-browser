package session

import (
	"slices"
	"strings"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
)

// VO+M moves VoiceOver to Chrome's Mac menu bar (vomenubar.go): on the Apple
// menu, ArrowLeft / ArrowRight across the menus, ArrowDown or VO+Space
// opening one, ArrowUp / ArrowDown through its items (dimmed ones skipped,
// wrapping), type-select, submenus, Escape closing a menu and then the bar,
// and VO+M right after VO+M going to the status menus. Every key goes to the
// bar: NVDA hears nothing and the page gets no key. Its common commands run
// as their keys do: New Tab, Close Tab, Back, Find…, Print…, and on a field
// the Edit menu's Select All, Copy, Paste and Undo, with VoiceOver's echo;
// the others aren't simulated.
func TestE2EVoiceOverMenuBar(t *testing.T) {
	e2e(t)
	srv := chromeUIServer(t)
	b := openAnnouncing(t, srv, "/target")
	if err := Navigate(b, srv.URL+"/menu"); err != nil {
		t.Fatal(err)
	}
	logKeys := func() {
		t.Helper()
		if _, err := b.active.Evaluate(`() => { window.keys = []; addEventListener('keydown', (e) => window.keys.push(e.key), true); }`); err != nil {
			t.Fatal(err)
		}
	}
	logKeys()
	browseStep(t, b, nvdaMode(action.NVDAModeFocus)) // the load heard
	// step presses keys, NVDA hearing nothing, and checks what VoiceOver
	// said for the last (want nil: anything); it returns the last's results.
	step := func(what string, want []string, keys ...string) []string {
		t.Helper()
		var vo, results []string
		for _, k := range keys {
			var nvda []string
			nvda, vo, results = browseStep(t, b, press(k))
			if len(nvda) != 0 {
				t.Errorf("%s (%s): NVDA heard %q", what, k, nvda)
			}
			if chromeMenuOpen(b) {
				t.Errorf("%s (%s): NVDA's menu opened", what, k)
			}
		}
		if want != nil && strings.Join(vo, "|") != strings.Join(want, "|") {
			t.Errorf("%s: VoiceOver %q, want %q (results %q)", what, vo, want, results)
		}
		return results
	}
	typed := func(what string, want []string, text string) {
		t.Helper()
		nvda, vo, results := browseStep(t, b, typeKeys(text))
		if len(nvda) != 0 || strings.Join(vo, "|") != strings.Join(want, "|") {
			t.Errorf("%s: NVDA %q, VoiceOver %q, want VoiceOver %q (results %q)", what, nvda, vo, want, results)
		}
	}

	results := step("VO+M", []string{"menu bar", "Apple", "menu bar item"}, "VO+M")
	if !voChromeMenuOpen(b) || len(results) != 1 || !strings.Contains(results[0], `moved to the menu bar, on "Apple"`) {
		t.Fatalf("VO+M: menu bar %v, results %q", voChromeMenuOpen(b), results)
	}
	step("ArrowLeft, wrapping", []string{"Help", "menu bar item"}, "ArrowLeft")
	step("ArrowRight", []string{"Apple", "menu bar item"}, "ArrowRight")
	step("ArrowRight", []string{"Chrome", "menu bar item"}, "ArrowRight")
	step("ArrowRight", []string{"File", "menu bar item"}, "ArrowRight")
	step("ArrowDown opens File", []string{"New Tab", "Command-T", "menu item"}, "ArrowDown")
	step("ArrowDown", []string{"New Window", "Command-N", "menu item"}, "ArrowDown")
	step("ArrowUp twice, wrapping", []string{"Print…", "Command-P", "menu item"}, "ArrowUp", "ArrowUp")
	typed("typing op", []string{"Open File…", "Command-O", "menu item"}, "op")
	typed("typing reo: Reopen Closed Tab is dimmed", nil, "reo")
	step("ArrowDown skips the dimmed Reopen Closed Tab", []string{"Open Location…", "Command-L", "menu item"}, "ArrowDown")
	// Edit: every item is enabled, as Chrome leaves them with the page focused.
	step("ArrowRight opens Edit", []string{"Edit", "menu bar item", "Undo", "Command-Z", "menu item"}, "ArrowRight")
	step("ArrowUp wraps to the last item", []string{"Speech", "menu item", "submenu"}, "ArrowUp")
	step("ArrowDown wraps to Undo", []string{"Undo", "Command-Z", "menu item"}, "ArrowDown")
	typed("typing f", []string{"Find", "menu item", "submenu"}, "f")
	step("ArrowRight opens Find's submenu", []string{"Search the Web…", "Option-Command-F", "menu item"}, "ArrowRight")
	step("ArrowLeft closes it", []string{"Find", "menu item", "submenu"}, "ArrowLeft")
	step("Escape closes Edit", []string{"Edit", "menu bar item"}, "Escape")
	results = step("Escape leaves the bar", []string{}, "Escape")
	if voChromeMenuOpen(b) || len(results) != 1 || !strings.Contains(results[0], "left Chrome's menu bar") {
		t.Errorf("Escape: menu bar %v, results %q", voChromeMenuOpen(b), results)
	}
	if keys := takePageKeys(t, b); len(keys) != 0 {
		t.Errorf("the page got keys %v", keys)
	}

	// VO+M pressed again right after: the status menus, which leave the
	// browser; later it goes back to the Apple menu.
	step("VO+M", []string{"menu bar", "Apple", "menu bar item"}, "VO+M")
	results = step("VO+M again", []string{}, "VO+M")
	if voChromeMenuOpen(b) || len(results) != 1 || !strings.Contains(results[0], "status menus") {
		t.Errorf("VO+M+M: menu bar %v, results %q", voChromeMenuOpen(b), results)
	}
	step("VO+M", []string{"menu bar", "Apple", "menu bar item"}, "VO+M")
	step("ArrowRight", []string{"Chrome", "menu bar item"}, "ArrowRight")
	step("VO+M after a key", []string{"menu bar", "Apple", "menu bar item"}, "VO+M")

	// The bar belongs to Chrome's window: the page changing its address
	// doesn't close it, and the keys still go to it, not the page.
	step("ArrowRight", []string{"Chrome", "menu bar item"}, "ArrowRight")
	if _, err := b.active.Evaluate(`() => { history.replaceState({}, '', '#x'); }`); err != nil {
		t.Fatal(err)
	}
	step("ArrowRight after the page's address changed (replaceState, so history is as it was)", []string{"File", "menu bar item"}, "ArrowRight")
	if !voChromeMenuOpen(b) {
		t.Error("the page's address change closed the menu bar")
	}
	if keys := takePageKeys(t, b); len(keys) != 0 {
		t.Errorf("the page got keys %v after its address changed", keys)
	}
	if _, err := b.active.Evaluate(`() => { history.replaceState({}, "", location.pathname); }`); err != nil {
		t.Fatal(err)
	}
	step("VO+M", []string{"menu bar", "Apple", "menu bar item"}, "VO+M")

	// Items not simulated close the bar, the result saying what Chrome or
	// macOS would do.
	step("VO+Space opens the Apple menu", []string{"About This Mac", "menu item"}, "VO+Space")
	results = step("Return", []string{}, "Enter")
	if voChromeMenuOpen(b) || len(results) != 1 || !strings.Contains(results[0], "chose Apple > About This Mac, which isn't simulated (macOS would") {
		t.Errorf("About This Mac: results %q", results)
	}
	step("VO+M", nil, "VO+M")
	step("ArrowRight", nil, "ArrowRight")
	step("ArrowDown", []string{"About Google Chrome", "menu item"}, "ArrowDown")
	results = step("Space", []string{}, "Space")
	if voChromeMenuOpen(b) || len(results) != 1 || !strings.Contains(results[0], "which isn't simulated (Chrome would open its About page") {
		t.Errorf("About Google Chrome: results %q", results)
	}

	// File > New Tab, then File > Close Tab: Chrome's commands.
	pages := len(b.context.Pages())
	step("VO+M", nil, "VO+M")
	browseStep(t, b, press("ArrowRight"), press("ArrowRight"), press("ArrowDown"))
	_, _, results = browseStep(t, b, press("Enter"))
	if n := len(b.context.Pages()); n != pages+1 || voChromeMenuOpen(b) || len(results) != 1 || !strings.Contains(results[0], "chose File > New Tab.") {
		t.Errorf("New Tab: %d tabs (was %d), menu bar %v, results %q", n, pages, voChromeMenuOpen(b), results)
	}
	browseStep(t, b, press("Escape")) // out of the new tab's address bar
	browseStep(t, b, press("VO+M"), press("ArrowRight"), press("ArrowRight"), press("ArrowDown"), typeKeys("close"), press("ArrowDown"))
	_, _, results = browseStep(t, b, press("Enter"))
	if n := len(b.context.Pages()); n != pages || len(results) != 1 || !strings.Contains(results[0], "chose File > Close Tab.") || !strings.HasSuffix(b.active.URL(), "/menu") {
		t.Errorf("Close Tab: %d tabs (want %d), active %s, results %q", n, pages, b.active.URL(), results)
	}

	// History: Back is enabled, Forward dimmed; the closed tab is listed.
	logKeys()
	browseStep(t, b, press("VO+M"))
	typed("typing h", []string{"History", "menu bar item"}, "h")
	step("VO+Space opens History", []string{"Home", "Shift-Command-H", "menu item"}, "VO+Space")
	step("ArrowDown", []string{"Back", "Command-Left Bracket", "menu item"}, "ArrowDown")
	results = step("ArrowDown skips Forward and the header", nil, "ArrowDown")
	if len(results) != 1 || !strings.Contains(results[0], "History > ") || strings.Contains(results[0], "Forward") || strings.Contains(results[0], "Recently Closed") {
		t.Errorf("past Back: results %q", results)
	}
	if keys := takePageKeys(t, b); len(keys) != 0 {
		t.Errorf("the page got keys %v", keys)
	}
	step("ArrowUp", []string{"Back", "Command-Left Bracket", "menu item"}, "ArrowUp")
	_, _, results = browseStep(t, b, press("Enter"))
	if voChromeMenuOpen(b) || len(results) != 1 || !strings.Contains(results[0], "chose History > Back.") {
		t.Errorf("Back: results %q", results)
	}
	if !strings.HasSuffix(b.active.URL(), "/target") {
		t.Errorf("Back: at %s, want /target", b.active.URL())
	}

	// Edit > Find > Find…: Chrome's find bar, as Command+F opens it.
	browseStep(t, b, press("VO+M"), typeKeys("e"), press("ArrowDown"), typeKeys("f"), press("ArrowRight"), press("ArrowDown"))
	_, vo, results := browseStep(t, b, press("Enter"))
	if !findBarFocused(b) || len(results) != 1 || !strings.Contains(results[0], "chose Edit > Find > Find….") || len(vo) == 0 || vo[0] != "Find" {
		t.Errorf("Find…: find bar %v, VoiceOver %q, results %q", findBarFocused(b), vo, results)
	}
	browseStep(t, b, press("Escape"))

	// File > Print…: Chrome's print preview, as Command+P opens it; the page
	// gets no key. VoiceOver and NVDA read the dialog, VoiceOver the Print
	// button's hint after the pause; Escape closes it.
	logKeys()
	browseStep(t, b, press("VO+M"), press("ArrowRight"), press("ArrowRight"), press("ArrowDown"), press("ArrowUp"))
	nvda, vo, results := browseStep(t, b, press("Enter"))
	if !dialogOpen(gateOf(b)) || len(results) != 1 || !strings.Contains(results[0], "chose File > Print…. Chrome opened its print preview") ||
		strings.Join(vo, "|") != "Print|dialog|Print|button|You are currently on a button, inside of a dialog.|To click this button, press Control-Option-Space." ||
		strings.Join(nvda, "|") != "Print|dialog|Print|button" {
		t.Errorf("Print…: open %v, NVDA %q, VoiceOver %q, results %q", dialogOpen(gateOf(b)), nvda, vo, results)
	}
	if keys := takePageKeys(t, b); len(keys) != 0 {
		t.Errorf("Print…: the page got keys %v", keys)
	}
	browseStep(t, b, press("Escape"))
	if dialogOpen(gateOf(b)) {
		t.Error("Escape didn't close the print preview")
	}

	// The Edit menu on a field: Select All, Copy, Paste and Undo run
	// Chrome's selectAll:, copy:, paste: and undo: on it, as Command+A, C, V
	// and Z do; focus stays in the field, and VoiceOver echoes the change as
	// after the keys (Copy changes nothing: no echo). All the Edit items are
	// enabled, as in Chrome, whatever the focus, selection or clipboard.
	e := openAnnouncing(t, srv, "/edit")
	browseStep(t, e, nvdaMode(action.NVDAModeFocus), press("Tab"))
	field := func() string {
		t.Helper()
		v, err := e.active.Evaluate(`() => { const f = document.querySelector('input'); return (document.activeElement === f) + '|' + f.value + '|' + f.value.slice(f.selectionStart, f.selectionEnd); }`)
		if err != nil {
			t.Fatal(err)
		}
		return v.(string)
	}
	caretAtEnd := func() {
		t.Helper()
		browseStep(t, e, js(`const f = document.querySelector('input'); f.setSelectionRange(f.value.length, f.value.length)`))
	}
	// edit opens Edit (on Undo, the field's first enabled item), selects
	// item (typed), chooses it, and checks VoiceOver's echo, the field
	// (focused, its text, its selection) and the result.
	edit := func(item, typed string, wantVO []string, wantField, wantResult string) {
		t.Helper()
		if _, vo, _ := browseStep(t, e, press("VO+M"), typeKeys("e"), press("ArrowDown")); !strings.HasSuffix(strings.Join(vo, "|"), "|Edit|menu bar item|Undo|Command-Z|menu item") {
			t.Errorf("Edit > %s: Edit opened on %q, want Undo", item, vo)
		}
		if typed != "" {
			// Each letter typed selects the first item starting with the
			// letters so far ("c" Cut, "co" Copy).
			if _, vo, results := browseStep(t, e, typeKeys(typed)); !slices.Contains(vo, item) || len(results) == 0 || !strings.Contains(results[len(results)-1], `"Edit > `+item+`"`) {
				t.Errorf("Edit > %s: typing %q: VoiceOver %q, results %q", item, typed, vo, results)
			}
		}
		_, vo, results := browseStep(t, e, press("Enter"))
		if strings.Join(vo, "|") != strings.Join(wantVO, "|") {
			t.Errorf("Edit > %s: VoiceOver %q, want %q (results %q)", item, vo, wantVO, results)
		}
		if got := field(); got != wantField {
			t.Errorf("Edit > %s: the field is %q, want %q", item, got, wantField)
		}
		if voChromeMenuOpen(e) || len(results) != 1 || !strings.HasPrefix(results[0], "Chrome's menu bar: chose Edit > "+item) || !strings.Contains(results[0], wantResult) || strings.Contains(results[0], "isn't simulated") {
			t.Errorf("Edit > %s: menu bar %v, results %q, want %q", item, voChromeMenuOpen(e), results, wantResult)
		}
	}
	caretAtEnd()
	edit("Select All", "s", []string{"apple pie", "selected"}, "true|apple pie|apple pie", `which selected all of the field's text ("apple pie"); focus went back to the field.`)
	edit("Copy", "co", []string{}, "true|apple pie|apple pie", `which copied "apple pie" to the clipboard`)
	if e.nvda.clipboard != "apple pie" {
		t.Errorf("Edit > Copy: the clipboard holds %q", e.nvda.clipboard)
	}
	caretAtEnd()
	edit("Paste", "p", []string{"apple pie"}, "true|apple pieapple pie|", `which inserted "apple pie" from the clipboard into the field; focus went back to it.`)
	edit("Undo", "", []string{"(lower pitch)", "apple pie"}, "true|apple pie|", `which undid the field's last edit: the field holds "apple pie" now`)
	// With the caret collapsed, Delete is enabled as in Chrome: typing "d"
	// selects it, and choosing it changes nothing.
	edit("Delete", "d", []string{}, "true|apple pie|", "but nothing was deleted, so nothing changed")
	// An empty clipboard must not replace the selection: nothing is
	// inserted, there is no echo, and the text stays selected.
	browseStep(t, e, js(`const f = document.querySelector('input'); f.setSelectionRange(0, f.value.length)`))
	e.nvda.clipboard = ""
	edit("Paste", "p", []string{}, "true|apple pie|apple pie", "the clipboard holds no text")
	// With focus outside an editable field, Paste and Cut change nothing.
	browseStep(t, e, js(`document.querySelector('input').blur()`))
	edit("Paste", "p", []string{}, "false|apple pie|apple pie", "focus isn't in an editable field")
	edit("Cut", "c", []string{}, "false|apple pie|apple pie", "focus isn't in an editable field")
	browseStep(t, e, js(`document.querySelector('input').focus()`))
	// A page cancelling the paste event: nothing goes in, and the result says so.
	browseStep(t, e, js(`document.querySelector('input').addEventListener('paste', (ev) => ev.preventDefault())`))
	edit("Paste", "p", []string{}, "true|apple pie|apple pie", "the page cancelled the paste event, so nothing was inserted")
}
