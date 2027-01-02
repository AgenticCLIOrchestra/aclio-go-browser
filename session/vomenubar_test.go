package session

import (
	"slices"
	"testing"
)

// The menu bar's menus are Chrome's, in main_menu_builder.mm's order, after
// the Apple menu; its common commands run Chrome's simulated commands.
func TestVoiceOverMenuBarItems(t *testing.T) {
	bar := macMenuBarItems(nil)
	var titles []string
	for _, it := range bar {
		titles = append(titles, it.mac)
		if !it.sub {
			t.Errorf("%q isn't a menu", it.mac)
		}
	}
	if want := []string{"Apple", "Chrome", "File", "Edit", "View", "History", "Bookmarks", "Profiles", "Tab", "Window", "Help"}; !slices.Equal(titles, want) {
		t.Errorf("menus %q, want %q", titles, want)
	}
	find := func(items []chromeMenuItem, title string) chromeMenuItem {
		t.Helper()
		for _, it := range items {
			if it.mac == title {
				return it
			}
		}
		t.Fatalf("no %q among %v", title, items)
		return chromeMenuItem{}
	}
	menu := func(title string) []chromeMenuItem { return find(bar, title).subItems }
	var file []string
	for _, it := range menu("File") {
		file = append(file, it.mac)
	}
	if want := []string{"New Tab", "New Window", "New Incognito Window", "Reopen Closed Tab", "Open File…", "Open Location…", "Close Window", "Close Tab", "Save Page As…", "Share", "Print…"}; !slices.Equal(file, want) {
		t.Errorf("File %q, want %q", file, want)
	}
	for _, c := range []struct {
		menu, item, key string
		cmd             browserCommand
	}{
		{"File", "New Tab", "⌘T", cmdNewTab},
		{"File", "Reopen Closed Tab", "⇧⌘T", cmdRestoreTab},
		{"File", "Open Location…", "⌘L", cmdFocusLocation},
		{"File", "Close Tab", "⌘W", cmdCloseTab},
		{"File", "Print…", "⌘P", cmdPrint},
		{"View", "Reload This Page", "⌘R", cmdReload},
		{"History", "Home", "⇧⌘H", cmdHome},
		{"History", "Back", "⌘[", cmdBack},
		{"History", "Forward", "⌘]", cmdForward},
		{"Tab", "Select Next Tab", "⌃⇥", cmdNextTab},
		{"Tab", "Select Previous Tab", "⌃⇧⇥", cmdPrevTab},
		{"Window", "Downloads", "⇧⌘J", 0},
	} {
		it := find(menu(c.menu), c.item)
		if it.macKey != c.key || it.cmd != c.cmd {
			t.Errorf("%s > %s: key %q, command %v; want %q, %v", c.menu, c.item, it.macKey, it.cmd, c.key, c.cmd)
		}
	}
	findMenu := find(menu("Edit"), "Find")
	if !findMenu.sub || find(findMenu.subItems, "Find…").cmd != cmdFind || find(findMenu.subItems, "Find Next").cmd != cmdFindNext || find(findMenu.subItems, "Find Previous").cmd != cmdFindPrev {
		t.Errorf("Edit > Find: %+v", findMenu)
	}
	// History lists the closed tabs, the most recent first, under its header.
	hist := find(macMenuBarItems([]string{"https://a.test/", "https://b.test/"}), "History").subItems
	var names []string
	for _, it := range hist {
		names = append(names, it.mac)
	}
	if want := []string{"Home", "Back", "Forward", "Recently Closed", "https://b.test/", "https://a.test/", "Show Full History"}; !slices.Equal(names, want) {
		t.Errorf("History %q, want %q", names, want)
	}
	if hist[4].act != appRestoreTab || hist[4].tab != 1 || hist[4].macKey != "⇧⌘T" || hist[5].macKey != "" {
		t.Errorf("History's closed tabs: %+v, %+v", hist[4], hist[5])
	}
	// The dimmed items: no page to go back or forward to, no closed tab, the
	// header, Stop.
	m := newMacMenu(&macMenuBar{}, ctxMenuBarMenu, hist, nil, "")
	if m.enabled[1] || m.enabled[2] || m.enabled[3] || !m.enabled[0] || !m.enabled[4] || m.sel != 0 {
		t.Errorf("History enabled %v, on %d", m.enabled, m.sel)
	}
	m = newMacMenu(&macMenuBar{}, ctxMenuBarMenu, menu("File"), nil, "")
	if m.enabled[3] {
		t.Error("Reopen Closed Tab enabled with no closed tab")
	}

	// The Edit menu's editing items run the context menu's commands, with
	// AppKit's key equivalents (Delete has none).
	edit := menu("Edit")
	var editTitles []string
	for _, it := range edit[:8] {
		editTitles = append(editTitles, it.mac)
	}
	if want := []string{"Undo", "Redo", "Cut", "Copy", "Paste", "Paste and Match Style", "Delete", "Select All"}; !slices.Equal(editTitles, want) {
		t.Errorf("Edit %q, want %q", editTitles, want)
	}
	for _, c := range []struct {
		item, key string
		act       chromeMenuAction
	}{
		{"Undo", "⌘Z", ctxUndo},
		{"Redo", "⇧⌘Z", ctxRedo},
		{"Cut", "⌘X", ctxCut},
		{"Copy", "⌘C", ctxCopy},
		{"Paste", "⌘V", ctxPaste},
		{"Paste and Match Style", "⇧⌘V", ctxPastePlain},
		{"Delete", "", ctxDelete},
		{"Select All", "⌘A", ctxSelectAll},
	} {
		it := find(edit, c.item)
		if it.macKey != c.key || it.act != c.act || it.cmd != 0 || it.what != "" || !menuEdits(it.act) {
			t.Errorf("Edit > %s: key %q, act %v, cmd %v, what %q; want %q, %v", c.item, it.macKey, it.act, it.cmd, it.what, c.key, c.act)
		}
	}
	// Each is enabled only when its command applies: a selection for Cut,
	// Copy and Delete (Cut and Delete in a field), a field for Undo and Redo,
	// a field and text on the clipboard for the pastes; Select All always.
	enabled := func(bar *macMenuBar) []string {
		m := newMacMenu(bar, ctxMenuBarMenu, edit, nil, "")
		var on []string
		for i, it := range m.items[:8] {
			if m.enabled[i] {
				on = append(on, it.mac)
			}
		}
		return on
	}
	for _, c := range []struct {
		name string
		bar  macMenuBar
		want []string
	}{
		{"the page, nothing selected", macMenuBar{clipboard: true}, []string{"Select All"}},
		{"the page's selection", macMenuBar{selected: true, clipboard: true}, []string{"Copy", "Select All"}},
		{"a field, empty clipboard", macMenuBar{editable: true}, []string{"Undo", "Redo", "Select All"}},
		{"a field, text on the clipboard", macMenuBar{editable: true, clipboard: true}, []string{"Undo", "Redo", "Paste", "Paste and Match Style", "Select All"}},
		{"a field's selection", macMenuBar{editable: true, selected: true}, []string{"Undo", "Redo", "Cut", "Copy", "Delete", "Select All"}},
	} {
		if got := enabled(&c.bar); !slices.Equal(got, c.want) {
			t.Errorf("%s: enabled %q, want %q", c.name, got, c.want)
		}
	}
	// With nothing to undo or select, the menu opens on Select All.
	if m := newMacMenu(&macMenuBar{}, ctxMenuBarMenu, edit, nil, ""); m.items[m.sel].mac != "Select All" {
		t.Errorf("Edit on the page opens on %q", m.items[m.sel].mac)
	}
}

// VoiceOver reads an item's title, its key equivalent, its role and
// "submenu".
func TestVoiceOverMenuBarSpeech(t *testing.T) {
	for in, want := range map[string]string{
		"⌘T": "Command-T", "⇧⌘T": "Shift-Command-T", "⌘[": "Command-Left Bracket", "⌃⇧⇥": "Control-Shift-Tab",
		"⌥⌘→": "Option-Command-Right Arrow", "⇧⌘⌫": "Shift-Command-Delete", "fn F": "Function-F", "⌘,": "Command-Comma", "": "",
	} {
		if got := voKeyEquivalent(in); got != want {
			t.Errorf("voKeyEquivalent(%q) = %q, want %q", in, got, want)
		}
	}
	edit := macMenuBarItems(nil)[3]
	m := newMacMenu(&macMenuBar{editable: true}, ctxMenuBarMenu, edit.subItems, nil, "")
	if got, want := voChromeMenuItemSpeech(m), []string{"Undo", "Command-Z", "menu item"}; !slices.Equal(got, want) {
		t.Errorf("Undo: %q, want %q", got, want)
	}
	for title, want := range map[string][]string{
		"Paste and Match Style": {"Paste and Match Style", "Shift-Command-V", "menu item"},
		"Delete":                {"Delete", "menu item"},
		"Select All":            {"Select All", "Command-A", "menu item"},
	} {
		m.sel = slices.IndexFunc(m.items, func(it chromeMenuItem) bool { return it.mac == title })
		if got := voChromeMenuItemSpeech(m); !slices.Equal(got, want) {
			t.Errorf("%s: %q, want %q", title, got, want)
		}
	}
	m.sel = slices.IndexFunc(m.items, func(it chromeMenuItem) bool { return it.mac == "Find" })
	if got, want := voChromeMenuItemSpeech(m), []string{"Find", "menu item", "submenu"}; !slices.Equal(got, want) {
		t.Errorf("Find: %q, want %q", got, want)
	}
	// The context menu's items keep their words.
	ctx := newChromeMenu(contextMenuTarget{Kind: "page"}, false, false, false)
	ctx.mac = true
	if got, want := voChromeMenuItemSpeech(ctx), []string{"Reload", "menu item"}; !slices.Equal(got, want) {
		t.Errorf("context menu: %q, want %q", got, want)
	}
}
