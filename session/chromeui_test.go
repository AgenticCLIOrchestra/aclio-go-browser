package session

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// Chrome's find bar and context menu (chromeui.go): the menus' table, which
// items are enabled, NVDA's speech for a menu item (focus entering the menu
// cancelling its speech) and for the find bar's field and match count, the
// menu's keys, and NVDA's own keys there.
func TestChromeUI(t *testing.T) {
	t.Run("menus", func(t *testing.T) {
		acts := map[chromeMenuKind][]chromeMenuAction{}
		for kind, items := range chromeMenus {
			if len(items) == 0 || chromeMenuWhat[kind] == "" {
				t.Errorf("%s: no items or no name", kind)
			}
			for _, it := range items {
				name, mnemonic := chromeMenuItemName(it)
				if name == "" || strings.Contains(name, "&") || mnemonic == "" && strings.Contains(it.label, "&") {
					t.Errorf("%s: %q: name %q, mnemonic %q", kind, it.label, name, mnemonic)
				}
				if it.act == ctxNotSimulated && it.what == "" {
					t.Errorf("%s: %q isn't simulated, and doesn't say what Chrome would do", kind, it.label)
				}
				if it.act != ctxNotSimulated {
					acts[kind] = append(acts[kind], it.act)
				}
			}
		}
		// The items the simulation runs: Back, Forward, Reload, Print...,
		// Undo, Redo, Cut, Copy, Paste, Paste as plain text, Select all and
		// Open link in new tab.
		want := map[chromeMenuKind][]chromeMenuAction{
			ctxPage:      {ctxBack, ctxForward, ctxReload, ctxPrint},
			ctxLink:      {ctxOpenLinkNewTab},
			ctxEditable:  {ctxUndo, ctxRedo, ctxCut, ctxCopy, ctxPaste, ctxPastePlain, ctxSelectAll},
			ctxSelection: {ctxCopy, ctxPrint},
		}
		if !reflect.DeepEqual(acts, want) {
			t.Errorf("simulated items %v, want %v", acts, want)
		}
		// Those Windows' menus alone run keep the Mac's "isn't simulated"
		// wording (VoiceOver's menu shares the entries).
		for kind, items := range chromeMenus {
			for _, it := range items {
				if winOnlyActs[it.act] && it.what == "" {
					t.Errorf("%s: %q runs on Windows alone, and doesn't say what Chrome would do on the Mac", kind, it.label)
				}
			}
		}
		if got, _ := chromeMenuItemName(chromeMenus[ctxPage][0]); got != "Back Alt+Left Arrow" {
			t.Errorf("Back's name: %q", got)
		}
	})

	t.Run("enabled", func(t *testing.T) {
		// No history: Back and Forward are disabled, the menu opens on Reload.
		m := newChromeMenu(contextMenuTarget{Kind: "page"}, false, false, false)
		if name, _ := chromeMenuItemName(m.items[m.sel]); name != "Reload Ctrl+R" {
			t.Errorf("page menu opens on %q", name)
		}
		// Up arrow wraps to the last item, Down arrow from it skips Back and
		// Forward.
		m.sel = chromeMenuStep(m, -1)
		if name, _ := chromeMenuItemName(m.items[m.sel]); name != "Inspect" {
			t.Errorf("Up arrow from the first: %q", name)
		}
		m.sel = chromeMenuStep(m, 1)
		if name, _ := chromeMenuItemName(m.items[m.sel]); name != "Reload Ctrl+R" {
			t.Errorf("Down arrow from the last: %q", name)
		}
		if chromeMenuEdge(m, false) != 2 || chromeMenuEdge(m, true) != len(m.items)-1 {
			t.Errorf("Home %d, End %d", chromeMenuEdge(m, false), chromeMenuEdge(m, true))
		}
		// With a previous page, Back is first.
		if m := newChromeMenu(contextMenuTarget{Kind: "page"}, true, false, false); m.sel != 0 || m.enabled[1] {
			t.Errorf("with history: selected %d, Forward enabled %v", m.sel, m.enabled[1])
		}
		// A field: Cut and Copy want a selection, Paste the clipboard.
		m = newChromeMenu(contextMenuTarget{Kind: "editable"}, true, true, false)
		for i, it := range m.items {
			wantOn := it.needs == needsNothing
			if m.enabled[i] != wantOn {
				t.Errorf("field menu, nothing selected, empty clipboard: %q enabled %v", it.label, m.enabled[i])
			}
		}
		m = newChromeMenu(contextMenuTarget{Kind: "editable", Selected: true}, false, false, true)
		for i, it := range m.items {
			if !m.enabled[i] {
				t.Errorf("field menu, text selected and on the clipboard: %q disabled", it.label)
			}
		}
		// A link's menu, and an unknown kind the page's.
		if m := newChromeMenu(contextMenuTarget{Kind: "link", Href: "http://x/"}, false, false, false); m.kind != ctxLink || m.href != "http://x/" || m.sel != 0 {
			t.Errorf("link menu: %+v", m)
		}
		if m := newChromeMenu(contextMenuTarget{Kind: "other"}, false, false, false); m.kind != ctxPage {
			t.Errorf("unknown kind: %s", m.kind)
		}
	})

	t.Run("menu speech", func(t *testing.T) {
		m := newChromeMenu(contextMenuTarget{Kind: "link"}, false, false, false)
		fe := chromeMenuElement(m)
		s := preset.NVDADefaults()
		if got, want := preset.AnnounceNVDA(nil, &s, fe, nil), []string{"Open link in new tab", "t"}; !reflect.DeepEqual(got, want) {
			t.Errorf("entering the menu: NVDA said %q, want %q", got, want)
		}
		if _, cancelled := preset.NVDAFocusCancel(&s, fe, nil); !cancelled {
			t.Error("focus entering the menu doesn't cancel NVDA's speech")
		}
		prev := fe
		m.sel = chromeMenuStep(m, 1)
		fe = chromeMenuElement(m)
		if got, want := preset.AnnounceNVDA(nil, &s, fe, prev), []string{"Open link in new window", "w"}; !reflect.DeepEqual(got, want) {
			t.Errorf("the next item: NVDA said %q, want %q", got, want)
		}
		if _, cancelled := preset.NVDAFocusCancel(&s, fe, prev); cancelled {
			t.Error("moving inside the menu cancels NVDA's speech")
		}
	})

	t.Run("menu keys", func(t *testing.T) {
		b := &Browser{}
		b.announcer = &announcer{nvda: nvdaOf(b)}
		st := b.nvda
		open := func() {
			st.chromeMenu = newChromeMenu(contextMenuTarget{Kind: "link", Href: "http://x/"}, false, false, false)
			b.announcer.said = nil
		}
		key := func(k string) (string, []string) {
			b.announcer.said = nil
			msg, err := chromeMenuKey(b, k, nil)
			if err != nil {
				t.Fatalf("%s: %v", k, err)
			}
			return *msg, preset.NVDASaid(b.announcer.said)
		}
		open()
		for _, c := range []struct {
			key  string
			want []string
		}{
			{"ArrowDown", []string{"Open link in new window", "w"}},
			{"End", []string{"Inspect", "n"}},
			{"ArrowDown", []string{"Open link in new tab", "t"}},
			{"ArrowUp", []string{"Inspect", "n"}},
			{"Home", []string{"Open link in new tab", "t"}},
		} {
			if msg, said := key(c.key); !reflect.DeepEqual(said, c.want) || st.chromeMenu == nil || !strings.Contains(msg, "moved to") {
				t.Errorf("%s: NVDA said %q, want %q (%q)", c.key, said, c.want, msg)
			}
		}
		if msg, said := key("ArrowRight"); len(said) != 0 || st.chromeMenu == nil || !strings.Contains(msg, "no submenu") {
			t.Errorf("ArrowRight: %q, said %q", msg, said)
		}
		if msg, said := key("q"); len(said) != 0 || st.chromeMenu == nil || !strings.Contains(msg, "no enabled item") {
			t.Errorf("q: %q, said %q", msg, said)
		}
		// An item not simulated, chosen by its mnemonic, closes the menu.
		if msg, _ := key("n"); st.chromeMenu != nil || !strings.Contains(msg, "Inspect, which isn't simulated") {
			t.Errorf("n (Inspect): %q, menu %v", msg, st.chromeMenu)
		}
		// Escape closes it; nothing is said without a page.
		open()
		if msg, said := key("Escape"); st.chromeMenu != nil || len(said) != 0 || !strings.Contains(msg, "closed its context menu") {
			t.Errorf("Escape: %q, said %q", msg, said)
		}
		if msg, _ := key("ArrowDown"); !strings.Contains(msg, "no longer open") {
			t.Errorf("a key after Escape: %q", msg)
		}
		// Shift+F10 with a menu open goes to the menu (perform asks
		// chromeMenuOpen before browserKey): it does nothing there.
		open()
		if !chromeMenuOpen(b) || !chromeTakesKeys(b) {
			t.Error("the open menu doesn't take the keys")
		}
		if msg, _ := key("Shift+F10"); st.chromeMenu == nil || !strings.Contains(msg, "does nothing") {
			t.Errorf("Shift+F10 in the menu: %q", msg)
		}
		// NVDA in the menu: no browse mode, its report commands report the
		// item, and other keys go on to the menu.
		if handled, _, _ := nvdaKey(b, "ArrowDown"); handled {
			t.Error("ArrowDown in the menu: NVDA kept it")
		}
		b.announcer.said = nil
		handled, result, err := nvdaKey(b, "NVDA+Tab")
		if err != nil || !handled || result == nil || !strings.Contains(*result, "Chrome's context menu") {
			t.Errorf("NVDA+Tab in the menu: handled %v, result %v, err %v", handled, result, err)
		}
		if got, want := preset.NVDASaid(b.announcer.said), []string{"Open link in new tab", "menu item", "focused", "t"}; !reflect.DeepEqual(got, want) {
			t.Errorf("NVDA+Tab in the menu: NVDA said %q, want %q", got, want)
		}
		if handled, result, _ := nvdaKey(b, "NVDA+Space"); !handled || result == nil || !strings.Contains(*result, "no browse mode document") {
			t.Errorf("NVDA+Space in the menu: handled %v, result %v", handled, result)
		}
		closeChromeUI(b)
		if chromeMenuOpen(b) {
			t.Error("closeChromeUI left the menu open")
		}
	})

	// Windows' Print... asks for the print preview as Control+P does (the
	// menu closing without speech: focus lands in the dialog), in the app
	// menu and the page's and selection's context menus; the Mac's menu
	// VoiceOver opens keeps Print… and the field's editing items not
	// simulated, its results as they were.
	t.Run("windows actions", func(t *testing.T) {
		for _, c := range []struct {
			open func(b *Browser)
			key  string
			how  string
		}{
			{func(b *Browser) { openAppMenu(b, "Alt+F") }, "p", "Chrome's app menu: chose Print..."},
			{func(b *Browser) { b.nvda.chromeMenu = newChromeMenu(contextMenuTarget{Kind: "page"}, false, false, false) }, "p", "Chrome's context menu: chose Print..."},
			{func(b *Browser) {
				b.nvda.chromeMenu = newChromeMenu(contextMenuTarget{Kind: "selection", Selected: true}, false, false, false)
			}, "p", "Chrome's context menu: chose Print..."},
		} {
			b := &Browser{printPreview: true}
			b.announcer = &announcer{nvda: nvdaOf(b), gate: newDialogGate()}
			c.open(b)
			b.announcer.said = nil
			msg, err := chromeMenuKey(b, c.key, nil)
			if err != nil || msg == nil || *msg != "" || chromeMenuOpen(b) || b.printAsked != c.how || len(b.announcer.said) != 0 {
				t.Errorf("%s: result %v, %v, menu %v, asked %q, said %v", c.how, msg, err, chromeMenuOpen(b), b.printAsked, b.announcer.said)
			}
			// NVDA's result before it is kept.
			c.open(b)
			before := "NVDA passed it."
			if msg, _ := chromeMenuKey(b, c.key, &before); msg == nil || *msg != before {
				t.Errorf("%s after a result: %v", c.how, msg)
			}
		}
		// Without Chromium and a screen reader, nothing opens.
		b := &Browser{}
		b.announcer = &announcer{nvda: nvdaOf(b)}
		openAppMenu(b, "Alt+F")
		if msg, err := chromeMenuKey(b, "p", nil); err != nil || chromeMenuOpen(b) || b.printAsked != "" || !strings.Contains(*msg, "(Chrome's app menu: chose Print...)") || !strings.Contains(*msg, "nothing happened") {
			t.Errorf("Print..., no screen reader: %q, %v", *msg, err)
		}

		// The Mac's menu: Print…, Cut, Undo, Redo, Paste and Match Style and
		// Select All aren't simulated, as before.
		for _, c := range []struct {
			kind  string
			title string
			what  string
		}{
			{"page", "Print…", "open its print preview"},
			{"selection", "Print…", "open its print preview"},
			{"editable", "Undo", "undo the field's last edit"},
			{"editable", "Redo", "redo the field's last undone edit"},
			{"editable", "Cut", "cut the field's selection to the clipboard"},
			{"editable", "Paste and Match Style", "paste the clipboard's text without its formatting"},
			{"editable", "Select All", "select all of the field's text"},
		} {
			b := &Browser{printPreview: true}
			b.announcer = &announcer{nvda: nvdaOf(b), gate: newDialogGate(), vo: &voState{}}
			b.nvda.clipboard = "x"
			m := newChromeMenu(contextMenuTarget{Kind: c.kind, Selected: true}, false, false, true)
			m.mac = true
			b.announcer.vo.chromeMenu = m
			i := slices.IndexFunc(m.items, func(it chromeMenuItem) bool { return it.mac == c.title })
			report := func(msg string) (*string, error) { return &msg, nil }
			msg, err := chooseChromeMenuItem(b, b.announcer, func() {}, m, i, report)
			want := "Chrome's context menu: chose " + c.title + ", which isn't simulated (Chrome would " + c.what + "): Chrome closed the menu, and focus went back where it was in the page."
			if err != nil || msg == nil || *msg != want || voChromeMenuOpen(b) || b.printAsked != "" || len(b.announcer.said) != 0 {
				t.Errorf("the Mac's %s: %v, %v, asked %q, said %v; want %q", c.title, msg, err, b.printAsked, b.announcer.said, want)
			}
		}
	})

	t.Run("mac menu", func(t *testing.T) {
		// Every item has the Mac's title: no "&", "…" for "...", and no key
		// equivalent (a Mac context menu shows none).
		for kind, items := range chromeMenus {
			for _, it := range items {
				if it.mac == "" || strings.ContainsAny(it.mac, "+&") && it.mac != "Emoji & Symbols" || strings.Contains(it.mac, "...") ||
					strings.HasSuffix(it.label, "...") != strings.HasSuffix(it.mac, "…") || strings.Contains(it.mac, "Ctrl") {
					t.Errorf("%s: %q has the Mac title %q", kind, it.label, it.mac)
				}
			}
		}
		m := newChromeMenu(contextMenuTarget{Kind: "link", Href: "http://x/"}, false, false, false)
		m.mac = true
		if got, want := voChromeMenuItemSpeech(m), []string{"Open Link in New Tab", "menu item"}; !reflect.DeepEqual(got, want) {
			t.Errorf("the link menu's first item: VoiceOver %q, want %q", got, want)
		}
		m.sel = chromeMenuStep(m, -1) // wrapping, as Mac menus do
		if got := chromeMenuTitle(m, m.items[m.sel]); got != "Inspect" {
			t.Errorf("ArrowUp from the first: %q", got)
		}
		m.sel = chromeMenuStep(m, 1)
		if got := chromeMenuTitle(m, m.items[m.sel]); got != "Open Link in New Tab" {
			t.Errorf("ArrowDown from the last: %q", got)
		}
		if got := chromeMenuTitle(m, m.items[4]); got != "Copy Link Address" {
			t.Errorf("Copy Link Address's title: %q", got)
		}
		// The page's menu: Back and Reload without Command-[ / Command-R.
		page := newChromeMenu(contextMenuTarget{Kind: "page"}, true, false, false)
		page.mac = true
		if got := voChromeMenuItemSpeech(page); !reflect.DeepEqual(got, []string{"Back", "menu item"}) {
			t.Errorf("the page menu's first item: VoiceOver %q", got)
		}
		if got := chromeMenuTitle(page, page.items[2]); got != "Reload" {
			t.Errorf("Reload's title: %q", got)
		}
		// Windows' menu keeps its titles.
		page.mac = false
		if got := chromeMenuTitle(page, page.items[7]); got != "View page source" {
			t.Errorf("Windows' View page source: %q", got)
		}
		// closeChromeUI closes VoiceOver's menu too.
		b := &Browser{}
		b.announcer = &announcer{nvda: nvdaOf(b), vo: &voState{chromeMenu: m}}
		if !voChromeMenuOpen(b) || chromeMenuOpen(b) || chromeTakesKeys(b) {
			t.Errorf("VoiceOver's menu: open %v, NVDA's %v, NVDA's UI taking keys %v", voChromeMenuOpen(b), chromeMenuOpen(b), chromeTakesKeys(b))
		}
		closeChromeUI(b)
		if voChromeMenuOpen(b) {
			t.Error("closeChromeUI left VoiceOver's menu open")
		}
	})

	t.Run("toolbar", func(t *testing.T) {
		b := &Browser{}
		b.announcer = &announcer{nvda: nvdaOf(b)}
		st := b.nvda
		s := preset.NVDADefaults()
		// No history: Back and Forward are unavailable, and skipped.
		tb := &chromeToolbar{focus: tbAppMenu}
		if got, want := toolbarCtls(st), []toolbarCtl{tbBack, tbForward, tbReload, tbLocation, tbAppMenu}; !reflect.DeepEqual(got, want) {
			t.Errorf("the toolbar's controls: %v, want %v", got, want)
		}
		if toolbarEdge(st, tb, false) != tbReload || toolbarEdge(st, tb, true) != tbAppMenu {
			t.Errorf("first %v, last %v", toolbarEdge(st, tb, false), toolbarEdge(st, tb, true))
		}
		if toolbarStep(st, tb, 1) != tbReload || toolbarStep(st, tb, -1) != tbLocation {
			t.Errorf("from the app menu button: next %v, previous %v", toolbarStep(st, tb, 1), toolbarStep(st, tb, -1))
		}
		tb.back = true
		if toolbarStep(st, tb, 1) != tbBack || toolbarEdge(st, tb, false) != tbBack {
			t.Error("with a previous page, Back isn't reached")
		}
		// NVDA's speech: the app menu button is a menu button with a menu
		// popup, its tooltip its description; Back and Reload are buttons.
		for _, c := range []struct {
			ctl  toolbarCtl
			want []string
		}{
			{tbAppMenu, []string{"Chrome", "menu button", "subMenu", "Customize and control Google Chrome"}},
			{tbReload, []string{"Reload", "button", "Reload this page"}},
			{tbBack, []string{"Back", "button", "Press to go back, context menu to see history"}},
		} {
			if got := preset.AnnounceNVDA(nil, &s, toolbarElement(st, tb, c.ctl), nil); !reflect.DeepEqual(got, c.want) {
				t.Errorf("focus on %v: NVDA said %q, want %q", c.ctl, got, c.want)
			}
		}
		// Keys: ArrowRight wraps from the app menu button to Back, Tab and
		// Shift+Tab move, ArrowLeft from Reload goes to the address bar...
		tb.back = false
		st.toolbar = tb
		key := func(k string) (string, []string) {
			b.announcer.said = nil
			msg, err := toolbarKey(b, k, k, nil)
			if err != nil {
				t.Fatalf("%s: %v", k, err)
			}
			return *msg, preset.NVDASaid(b.announcer.said)
		}
		if !toolbarFocused(st) || !nativeUIOpen(st) || nativeUIName(st) != "Chrome's toolbar" || !chromeTakesKeys(b) {
			t.Errorf("toolbar focused: %v, %v, %q", toolbarFocused(st), nativeUIOpen(st), nativeUIName(st))
		}
		if msg, said := key("ArrowRight"); tb.focus != tbReload || !reflect.DeepEqual(said, []string{"Reload", "button", "Reload this page"}) || !strings.Contains(msg, "focus moved to \"Reload\"") {
			t.Errorf("ArrowRight: %q, said %q", msg, said)
		}
		if _, said := key("Shift+Tab"); tb.focus != tbAppMenu || !reflect.DeepEqual(said, []string{"Chrome", "menu button", "sub Menu", "Customize and control Google Chrome"}) {
			t.Errorf("Shift+Tab: focus %v, said %q", tb.focus, said)
		}
		if msg, said := key("Home"); tb.focus != tbReload || len(said) == 0 {
			t.Errorf("Home: %q, focus %v", msg, tb.focus)
		}
		if msg, _ := key("q"); tb.focus != tbReload || !strings.Contains(msg, "does nothing there") {
			t.Errorf("q: %q", msg)
		}
		// NVDA in the toolbar: its report commands report the button.
		b.announcer.said = nil
		handled, result, err := nvdaKey(b, "NVDA+Tab")
		if err != nil || !handled || result == nil || !strings.Contains(*result, "Chrome's toolbar") {
			t.Errorf("NVDA+Tab in the toolbar: handled %v, result %v, err %v", handled, result, err)
		}
		if got := preset.NVDASaid(b.announcer.said); len(got) == 0 || got[0] != "Reload" {
			t.Errorf("NVDA+Tab in the toolbar: NVDA said %q", got)
		}
		if handled, _, _ := nvdaKey(b, "ArrowLeft"); handled {
			t.Error("ArrowLeft in the toolbar: NVDA kept it")
		}
		// End, then Enter on the app menu button opens the app menu, over the
		// toolbar; Escape closes it, back to the button.
		key("End")
		msg, said := key("Enter")
		if !chromeMenuOpen(b) || st.chromeMenu.kind != ctxApp || !reflect.DeepEqual(said, []string{"New tab Ctrl plus T", "t"}) || !strings.Contains(msg, "Chrome opened its app menu") {
			t.Fatalf("Enter on Chrome: %q, said %q", msg, said)
		}
		if toolbarFocused(st) || nativeUIName(st) != "Chrome's app menu" || !strings.Contains(msg, `to "Chrome" in its toolbar`) {
			t.Errorf("the app menu over the toolbar: %q, %q", nativeUIName(st), msg)
		}
		b.announcer.said = nil
		if msg, err := chromeMenuKey(b, "Escape", nil); err != nil || chromeMenuOpen(b) || !toolbarFocused(st) || !strings.Contains(*msg, "closed its app menu") {
			t.Errorf("Escape in the app menu: %v, %v", msg, err)
		}
		closeChromeUI(b)
		if st.toolbar != nil || nativeUIOpen(st) {
			t.Error("closeChromeUI left the toolbar focused")
		}
	})

	t.Run("app menu", func(t *testing.T) {
		for _, it := range appMenuItems {
			name, mnemonic := chromeMenuItemName(it)
			if name == "" || strings.Contains(name, "&") || mnemonic == "" {
				t.Errorf("%q: name %q, mnemonic %q", it.label, name, mnemonic)
			}
			if it.act == ctxNotSimulated && it.what == "" {
				t.Errorf("%q isn't simulated, and doesn't say what Chrome would do", it.label)
			}
		}
		b := &Browser{closedTabs: []string{"http://x/a?b=1&c=2", "http://x/last"}}
		b.announcer = &announcer{nvda: nvdaOf(b)}
		st := b.nvda
		if _, err := openAppMenu(b, "Alt+F"); err != nil || st.chromeMenu == nil || st.chromeMenu.sel != 0 {
			t.Fatalf("openAppMenu: %v", err)
		}
		key := func(k string) (string, []string) {
			b.announcer.said = nil
			msg, err := chromeMenuKey(b, k, nil)
			if err != nil {
				t.Fatalf("%s: %v", k, err)
			}
			return *msg, preset.NVDASaid(b.announcer.said)
		}
		if _, said := key("ArrowUp"); !reflect.DeepEqual(said, []string{"Exit", "x"}) {
			t.Errorf("ArrowUp from the first: said %q", said)
		}
		// History: a submenu item ("subMenu"), opened with ArrowRight, its
		// recently closed tabs the most recent first; ArrowLeft closes it.
		// "h" is History's alone (Help's is "e"), so it opens the submenu.
		msg, said := key("h")
		if m := st.chromeMenu; m.kind != ctxAppHistory || !reflect.DeepEqual(said, []string{"History Ctrl plus H", "h"}) || !strings.Contains(msg, "2 recently closed tab(s)") {
			t.Fatalf("h on History: %q, said %q", msg, said)
		}
		if _, said := key("ArrowDown"); !reflect.DeepEqual(said, []string{"http: slash slash x slash last Ctrl plus Shift plus T"}) {
			t.Errorf("ArrowDown in History: said %q", said)
		}
		if _, said := key("ArrowDown"); !reflect.DeepEqual(said, []string{"http: slash slash x slash a b equals 1 and c equals 2"}) {
			t.Errorf("ArrowDown again in History: said %q", said)
		}
		if msg, said := key("ArrowLeft"); st.chromeMenu.kind != ctxApp || !reflect.DeepEqual(said, []string{"History", "sub Menu", "h"}) || !strings.Contains(msg, "closed the submenu") {
			t.Errorf("ArrowLeft in History: %q, said %q", msg, said)
		}
		// A submenu not simulated says so; an item not simulated closes the
		// menu, saying what Chrome would do.
		key("End")
		key("ArrowUp")
		key("ArrowUp")
		if msg, _ := key("ArrowRight"); !strings.Contains(msg, "submenu isn't simulated") || st.chromeMenu == nil {
			t.Errorf("ArrowRight on More tools: %q", msg)
		}
		if msg, _ := key("g"); st.chromeMenu != nil || !strings.Contains(msg, "Settings, which isn't simulated") || !strings.Contains(msg, "where it was in the page") {
			t.Errorf("g (Settings): %q", msg)
		}
	})

	t.Run("find bar", func(t *testing.T) {
		for _, c := range []struct {
			text            string
			matches, active int
			want, shown     string
		}{
			{"", 0, 0, "", "no count (the field is empty)"},
			{"zz", 0, 0, "No results", "0/0"},
			{"a", 3, 1, "1 of 3", "1/3"},
			{"a", 3, 3, "3 of 3", "3/3"},
		} {
			if got := findCountName(c.text, c.matches, c.active); got != c.want {
				t.Errorf("%q %d/%d: name %q, want %q", c.text, c.active, c.matches, got, c.want)
			}
			if got := findCountShown(c.text, c.matches, c.active); got != c.shown {
				t.Errorf("%q %d/%d: shown %q, want %q", c.text, c.active, c.matches, got, c.shown)
			}
		}
		a := &announcer{nvda: nvdaOf(&Browser{})}
		jd := &jsDialog{kind: findBarKind, text: []rune("apples"), focus: jsField}
		jsSelectAll(jd, false)
		fb := &findBar{field: jd}
		a.nvda.findBar = fb
		sayJSDialogControl(a, jd)
		sayChromeFieldVO(a, jd)
		if got, want := preset.NVDASaid(a.said), []string{"Find", "edit", "selected apples"}; !reflect.DeepEqual(got, want) {
			t.Errorf("focusing the find bar: NVDA said %q, want %q", got, want)
		}
		// VoiceOver: the field's name, text and role, then the selection.
		if got, want := preset.VoiceOverSaid(a.said), []string{"Find", "apples", "edit text", "apples", "selected"}; !reflect.DeepEqual(got, want) {
			t.Errorf("focusing the find bar: VoiceOver said %q, want %q", got, want)
		}
		if dialogWhat(jd) != "Chrome's find bar" {
			t.Errorf("dialogWhat: %q", dialogWhat(jd))
		}
		// The match count: said as it changes, once, by both readers
		// (VoiceOver's polite announcement, kept for VO-N).
		a.said = nil
		fb.matches, fb.active = 2, 1
		findCountChanged(a, fb)
		findCountChanged(a, fb)
		fb.active = 2
		findCountChanged(a, fb)
		if got, want := preset.NVDASaid(a.said), []string{"1 of 2", "2 of 2"}; !reflect.DeepEqual(got, want) {
			t.Errorf("the match count: NVDA said %q, want %q", got, want)
		}
		if got, want := preset.VoiceOverSaid(a.said), []string{"1 of 2", "2 of 2"}; !reflect.DeepEqual(got, want) {
			t.Errorf("the match count: VoiceOver said %q, want %q", got, want)
		}
		if a.vo == nil || !reflect.DeepEqual(a.vo.notifications, []string{"1 of 2", "2 of 2"}) {
			t.Errorf("the match count isn't in VoiceOver's notifications")
		}
		// With VoiceOver's web announcements off, NVDA alone says it.
		a.said = nil
		a.voWeb.announcementsOff = true
		fb.active = 1
		findCountChanged(a, fb)
		if got := preset.VoiceOverSaid(a.said); len(got) != 0 || !reflect.DeepEqual(preset.NVDASaid(a.said), []string{"1 of 2"}) {
			t.Errorf("the match count, web announcements off: VoiceOver said %q, NVDA %q", got, preset.NVDASaid(a.said))
		}
		a.voWeb.announcementsOff = false
		// Typing over the selection is spoken as in any field (the typed
		// character's echo is findBarKey's), VoiceOver echoing it too.
		a.said = nil
		msg := jsFieldKey(a, jd, parseKey("x"))
		if string(jd.text) != "x" || !strings.Contains(msg, "Chrome's find bar: typed into it") {
			t.Errorf("typing: text %q, %q", string(jd.text), msg)
		}
		if got := preset.VoiceOverSaid(a.said); !reflect.DeepEqual(got, []string{"x"}) {
			t.Errorf("typing: VoiceOver said %q", got)
		}
		if got := preset.NVDASaid(a.said); !reflect.DeepEqual(got, []string{"selection removed"}) {
			t.Errorf("typing: NVDA said %q", got)
		}
		// NVDA's keys there: focus mode's; NVDA+T and input help as anywhere.
		for _, c := range []struct {
			key              string
			decided, handled bool
		}{
			{"h", true, false},
			{"NVDA+Space", true, true},
			{"NVDA+t", false, false},
			{"NVDA+1", false, false},
			{"NVDA+ArrowUp", true, true},
		} {
			decided, handled, msg := chromeUIKeyNVDA(a, a.nvda, parseKey(c.key), 0)
			if decided != c.decided || handled != c.handled {
				t.Errorf("%s in the find bar: decided %v, handled %v (%v), want %v, %v", c.key, decided, handled, msg, c.decided, c.handled)
			}
		}
		if !nativeUIOpen(a.nvda) || nativeUIName(a.nvda) != "Chrome's find bar" {
			t.Errorf("find bar open: %v, %q", nativeUIOpen(a.nvda), nativeUIName(a.nvda))
		}
		// Tab and Shift+Tab go round the field and the buttons, NVDA
		// speaking each as a focus change, VoiceOver nothing; with no match
		// Previous and Next are disabled and skipped.
		a.said = nil
		fb.matches, fb.active = 2, 1
		if msg := findBarTab(a, fb, false); !strings.Contains(msg, "its Previous button") {
			t.Errorf("Tab: %q", msg)
		}
		findBarTab(a, fb, false)
		findBarTab(a, fb, false)
		findBarTab(a, fb, false)
		findBarTab(a, fb, true)
		if got, want := preset.NVDASaid(a.said), []string{"Previous", "button", "Next", "button", "Close find bar", "button", "Find", "edit", "x", "Close find bar", "button"}; !reflect.DeepEqual(got, want) {
			t.Errorf("Tab in the find bar: NVDA said %q, want %q", got, want)
		}
		if got := preset.VoiceOverSaid(a.said); len(got) != 0 {
			t.Errorf("Tab in the find bar: VoiceOver said %q", got)
		}
		if got, want := jsDialogElement(jd), "Close find bar"; got.Name == nil || *got.Name != want || roleOf(got) != "button" {
			t.Errorf("the find bar's focused control: %+v", got)
		}
		a.said = nil
		fb.matches, fb.active = 0, 0
		findBarTab(a, fb, false)
		findBarTab(a, fb, false)
		if got, want := preset.NVDASaid(a.said), []string{"Find", "edit", "x", "Close find bar", "button"}; !reflect.DeepEqual(got, want) {
			t.Errorf("Tab with no match: NVDA said %q, want %q", got, want)
		}
		jd.focus = jsField
		// Focus leaving the bar leaves it open without focus.
		closeChromeUILocked(a.nvda)
		if nativeUIOpen(a.nvda) || modeOf(a.nvda) == action.NVDAModeSleep {
			t.Error("the find bar is still focused")
		}
		if a.nvda.findBarIdle != fb || a.nvda.chromeFindText != "x" {
			t.Errorf("the find bar isn't left open: %v, %q", a.nvda.findBarIdle, a.nvda.chromeFindText)
		}
	})
}
