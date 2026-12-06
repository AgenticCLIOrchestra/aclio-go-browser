package session

import (
	"encoding/json"
	"fmt"
	neturl "net/url"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// VoiceOver's keys, as Apple's VoiceOver guide describes them: its rotor
// (VO-U, VO-Command-arrows), VO-Shift-U and its Item Chooser (VO-I) ("Use
// the VoiceOver rotor on Mac", "Use the Item Chooser"); its find commands
// (VO-Command-letter, "VoiceOver commands for finding items", cpvokys08) and
// VO-F / VO-G / VO-Shift-G (find text); and Quick Nav (vo27943): arrow-key
// Quick Nav, toggled with VO-Shift-Q (or Left and Right arrows together),
// and single-key Quick Nav, toggled with VO-Q. VO is VoiceOver's modifier,
// written VO+ (on a Mac Control-Option, or Caps Lock, which here stays
// NVDA's). A VO key is VoiceOver's alone: it never reaches NVDA (no
// cut-off, no command, no state) or the page, and VoiceOver hears it only
// while it is on, NVDA in focus mode. While the rotor menus, the Item
// Chooser or the Find field are open, keys go to them instead of the page.
// Everything they say is VoiceOver's alone.
//
// In focus mode NVDA passes letters and arrows to the page, so VoiceOver's
// Quick Nav takes them before the page does; NVDA's own windows (its
// Elements List, Find dialog and message windows) take keys first. In any
// other NVDA mode VoiceOver is off, Quick Nav waits, and NVDA's browse mode
// keeps every letter and arrow it had.
//
// The rotor's lists are those of VoiceOver Utility's Web Rotor tab, filled
// as Chromium's AXUIElementsForSearchPredicate search keys fill them, in
// document order. Apple doesn't publish the default list order; this one
// (Headings, Links, Form Controls, Tables, Landmarks, Web Spots, then
// Visited Links, Images, Articles and Frames where the page has any) is of
// medium confidence, as is what VoiceOver says in the menus (the list's
// name, then the selected item). Web Spots stands in for VoiceOver's
// automatic web spots by the page's headings and landmarks (low
// confidence). Arrow-key Quick Nav turns the same rotor (Left+Up /
// Right+Up) and moves by it (Up / Down), as VO-Command-arrows do.
//
// VoiceOver's cursor here is minimal: where VoiceOver's keys last took it,
// or keyboard focus once focus has moved since (VoiceOver's cursor follows
// keyboard focus), or the top of the page. The rotor moves focus with it
// when the item can take focus; the find commands, Quick Nav's Left /
// Right and single-key Quick Nav move only the cursor, walking NVDA's
// virtual buffer of the page (built afresh, NVDA's own cursor untouched):
// its fields (links, headings, buttons, form fields, graphics, lists,
// tables, landmarks, …) and the plain text outside single-line fields, in
// document order, each said as preset.Announce words it. When nothing is
// found VoiceOver plays a sound and says nothing: recorded as VoiceOver's
// "(no more)", an approximation.

// voState is VoiceOver's own state, on the announcer.
type voState struct {
	// url is the page's URL at VoiceOver's last key: a fragment changed
	// since moves the cursor to its target (fragmentMove).
	url string
	// cursor is the backendDOMNodeId the VoiceOver cursor is on (0: it
	// follows focus), set while focus was on cursorFocus (0 for none).
	cursor, cursorFocus int
	// scope is the items VoiceOver is interacting with (backendDOMNodeIds),
	// outermost first.
	scope []int
	// rotor is the rotor's chosen list, by name ("": the first).
	rotor string
	// menu is the open rotor menus or Item Chooser, nil for none.
	menu *voMenu
	// arrows and single are arrow-key and single-key Quick Nav.
	arrows, single bool
	// find is VoiceOver's Find field while it is open (findOpen), and the
	// text searched last.
	find     string
	findOpen bool
}

// voNoMore is what is recorded when VoiceOver finds nothing: it plays a
// sound and says nothing.
const voNoMore = "(no more)"

// voRotorList is one of the rotor's lists: always shown, or only when the
// page has such an element.
type voRotorList struct {
	name   string
	always bool
	match  func(preset.BrowseField) bool
}

// voRotorLists are the rotor's lists, in order.
var voRotorLists = []voRotorList{
	{"Headings", true, roleIn("heading")},
	{"Links", true, roleIn("link")},
	{"Form Controls", true, voFormControl},
	{"Tables", true, roleIn("table", "grid", "treegrid")},
	{"Landmarks", true, voLandmark},
	{"Web Spots", true, func(f preset.BrowseField) bool { return f.Role == "heading" || voLandmark(f) }},
	{"Visited Links", false, func(f preset.BrowseField) bool { return f.Role == "link" && f.Visited }},
	{"Images", false, roleIn("img", "image")},
	{"Articles", false, roleIn("article")},
	{"Frames", false, roleIn("iframe")},
}

// voFormControl matches Chromium's form control search key: the controls a
// user operates.
func voFormControl(f preset.BrowseField) bool {
	switch f.Role {
	case "button", "checkbox", "radio", "switch", "combobox", "textbox", "searchbox",
		"listbox", "slider", "spinbutton", "menuitemcheckbox", "menuitemradio":
		return true
	}
	return f.Editable
}

// voLandmark matches a landmark (a form or region only with a name).
func voLandmark(f preset.BrowseField) bool {
	switch f.Role {
	case "banner", "complementary", "contentinfo", "main", "navigation", "search":
		return true
	case "form", "region":
		return f.Name != ""
	}
	return false
}

// voList is a list of items as a menu shows them.
type voList struct {
	name  string
	items []voItem
}

// voItem is one item: its buffer node, its text, the name typing filters
// it by (its text without its role), and a heading's level.
type voItem struct {
	node       int
	text, name string
	level      int
}

// voMenu is the open rotor menus (lists, the one shown) or Item Chooser
// (one list), with the typed filter and the items it leaves, the selected
// one of them.
type voMenu struct {
	chooser bool
	buf     *vbuf
	url     string
	lists   []voList
	list    int
	text    []rune // the letters typed
	level   int    // the heading level typed (Headings), 0 for none
	shown   []int  // indexes into lists[list].items
	sel     int    // index into shown, -1 when it is empty
}

// voiceOverOn reports whether VoiceOver hears anything: NVDA in focus mode
// and not reviewing (README, "NVDA's mode").
func voiceOverOn(a *announcer) bool {
	return modeOf(a.nvda) == action.NVDAModeFocus && (a.nvda == nil || !a.nvda.inReview)
}

// sayVO adds what VoiceOver alone says, one item per string.
func sayVO(a *announcer, items ...string) {
	var said []preset.Announcement
	for _, t := range items {
		if t != "" {
			said = append(said, preset.Announcement{Text: t, VoiceOver: true})
		}
	}
	if len(said) > 0 {
		appendSaid(a, said...)
	}
}

// voMenuOpen reports whether VoiceOver's rotor menus or Item Chooser have
// the keys.
func voMenuOpen(b *Browser) bool {
	a := b.announcer
	if a == nil {
		return false
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.vo != nil && a.vo.menu != nil
}

// arrowChord is a key of two arrows pressed together ("ArrowLeft+ArrowRight"),
// its arrows sorted ("Down", "Left", "Right", "Up"), or "" for any other key.
func arrowChord(s string) string {
	parts := strings.Split(s, "+")
	if len(parts) != 2 {
		return ""
	}
	var names []string
	for _, p := range parts {
		name, ok := strings.CutPrefix(p, "Arrow")
		if !ok || !slices.Contains([]string{"Down", "Left", "Right", "Up"}, name) {
			return ""
		}
		names = append(names, name)
	}
	if names[0] == names[1] {
		return ""
	}
	slices.Sort(names)
	return names[0] + "+" + names[1]
}

// voiceOverKey handles key as VoiceOver would, before NVDA and the page get
// it, and reports whether it did (the key then reaches neither NVDA nor the
// page) and what to report back: a VO key, any key while VoiceOver's menus
// or Find field are open, and the keys Quick Nav takes while it is on.
func voiceOverKey(b *Browser, key string) (bool, *string, error) {
	k := parseKey(key)
	chord := arrowChord(key)
	a := b.announcer
	handled := func(msg string) (bool, *string, error) { return true, &msg, nil }
	if a == nil {
		if k.vo {
			return handled("VoiceOver isn't running in this session: the VO key did nothing, and it reached neither NVDA nor the page.")
		}
		return false, nil, nil
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	open := a.vo != nil && a.vo.menu != nil
	quick := a.vo != nil && (a.vo.arrows || a.vo.single || a.vo.findOpen)
	// A key VoiceOver can't take goes on untouched (the page's queued
	// events still waiting for NVDA, as before).
	if !k.vo && !open && !quick && chord == "" {
		return false, nil, nil
	}
	if !open {
		processLocked(a) // where focus is now, and NVDA's mode
	}
	if !voiceOverOn(a) || a.cdp == nil || (open && a.page.URL() != a.vo.menu.url) {
		if open {
			a.vo.menu = nil // it closed with VoiceOver, or with its page
		}
		if !k.vo {
			return false, nil, nil // NVDA's key, as it always was
		}
		if a.cdp == nil {
			return handled("VoiceOver has no page: the VO key did nothing.")
		}
		return handled(fmt.Sprintf("VoiceOver is off because NVDA's mode is %q, not \"Focus\": the VO key did nothing, and it reached neither NVDA nor the page.", modeOf(a.nvda)))
	}
	if st := a.nvda; !k.vo && !open && st != nil && (st.dialog != nil || st.find != nil || st.notFound != "" || st.message != nil) {
		return false, nil, nil // NVDA's own window has the keys
	}
	if a.vo == nil {
		a.vo = &voState{}
	}
	// Only a new document starts the cursor over (attachAnnouncer): a
	// same-page link or a pushState route keeps it, and a fragment moves it
	// to the element it names, as VoiceOver follows a link into the page.
	if url := a.page.URL(); url != a.vo.url {
		if frag, ok := fragmentMove(a.vo.url, url); ok {
			voToFragment(a, frag)
		}
		a.vo.url = url
	}
	if open {
		msg, err := voMenuKey(a, k)
		return true, &msg, err
	}
	if a.vo.findOpen && !k.vo {
		return voFindFieldKey(a, k)
	}
	if !k.vo {
		return voQuickNavKey(a, k, chord)
	}
	plainVO := !k.shift && !k.ctrl && !k.alt && !k.meta && !k.cmd && !k.nvda
	shiftVO := k.shift && !k.ctrl && !k.alt && !k.meta && !k.cmd && !k.nvda
	base := strings.ToLower(k.base)
	switch {
	case plainVO && base == "u":
		buf, err := voBuf(a)
		if err != nil {
			return true, nil, err
		}
		lists := voRotor(a, buf)
		m := &voMenu{buf: buf, url: a.page.URL(), lists: lists, list: voRotorIndex(a, lists)}
		a.vo.menu = m
		voFilter(m)
		sayVO(a, m.lists[m.list].name, voSelected(m))
		return handled(fmt.Sprintf("VoiceOver opened its rotor menus, on its %s list (%s): ArrowLeft / ArrowRight change list, ArrowUp / ArrowDown move through it, typing filters it, Enter or Space jumps to the item, Escape closes. Keys go to the rotor, not the page.", m.lists[m.list].name, voCount(m)))
	case plainVO && base == "i":
		buf, err := voBuf(a)
		if err != nil {
			return true, nil, err
		}
		m := &voMenu{chooser: true, buf: buf, url: a.page.URL(), lists: []voList{{name: "Item Chooser", items: voChooserItems(a, buf)}}}
		a.vo.menu = m
		voFilter(m)
		sayVO(a, "Item Chooser", voSelected(m))
		return handled(fmt.Sprintf("VoiceOver opened its Item Chooser (%s, every item in the window, in order): ArrowUp / ArrowDown move through it, typing filters it, Enter or Space goes to the item, Escape closes. Keys go to it, not the page.", voCount(m)))
	case shiftVO && base == "u":
		buf, err := voBuf(a)
		if err != nil {
			return true, nil, err
		}
		for n := voCursorNode(a, buf); n >= 0; n = buf.nodes[n].parent {
			if u := axFromNode(buf.nodes[n].ax).URL; buf.nodes[n].field.Role == "link" && u != "" {
				sayVO(a, u)
				return handled("VoiceOver spoke the link's internet address.")
			}
		}
		return handled("VoiceOver's cursor isn't on a link, so it has no internet address to speak: nothing was said.")
	case (k.cmd || k.meta) && !k.ctrl && !k.alt && !k.nvda && isLetterKey(k):
		if _, ok := voFindKeys[base]; !ok {
			return handled("VoiceOver has no find command on this letter: nothing happened, and the key reached neither NVDA nor the page.")
		}
		return voFind(a, base, !k.shift)
	case (k.cmd || k.meta) && !k.shift && !k.ctrl && !k.alt && !k.nvda:
		switch k.base {
		case "ArrowLeft", "ArrowRight":
			buf, err := voBuf(a)
			if err != nil {
				return true, nil, err
			}
			name := voTurnRotor(a, buf, k.base == "ArrowRight")
			return handled(fmt.Sprintf("VoiceOver's rotor is on %s: VO+Command+ArrowDown / ArrowUp move to the next / previous of them.", name))
		case "ArrowDown", "ArrowUp":
			buf, err := voBuf(a)
			if err != nil {
				return true, nil, err
			}
			lists := voRotor(a, buf)
			l := lists[voRotorIndex(a, lists)]
			it, ok := voNext(a, buf, l.items, k.base == "ArrowDown")
			if !ok {
				return handled(fmt.Sprintf("VoiceOver found no %s item in that direction (its rotor is on %s): its cursor stayed, and nothing was said.", map[bool]string{true: "next", false: "previous"}[k.base == "ArrowDown"], l.name))
			}
			if err := voJump(a, buf, it); err != nil {
				return true, nil, err
			}
			return handled(fmt.Sprintf("VoiceOver moved its cursor to the %s item of its %s list.", map[bool]string{true: "next", false: "previous"}[k.base == "ArrowDown"], l.name))
		}
	case plainVO && base == "q":
		a.vo.single = !a.vo.single
		if a.vo.single {
			sayVO(a, "Single-Key Quick Nav on")
			return handled("VoiceOver turned single-key Quick Nav on: while NVDA is in focus mode, letters outside text fields are VoiceOver's (b next button, h heading, 1-6 heading level, …; with Shift, the previous one) and don't reach the page.")
		}
		sayVO(a, "Single-Key Quick Nav off")
		return handled("VoiceOver turned single-key Quick Nav off: letters reach the page again.")
	case shiftVO && base == "q":
		return handled(voToggleArrows(a))
	case plainVO && base == "f":
		a.vo.findOpen, a.vo.find = true, ""
		sayVO(a, "Find")
		return handled("VoiceOver opened its Find field: type the text and press Enter to find it from the VoiceOver cursor (Escape closes it); VO+G / VO+Shift+G then find it again, forwards / backwards.")
	case (plainVO || shiftVO) && base == "g":
		if a.vo.find == "" {
			sayVO(a, voNoMore)
			return handled("VoiceOver has searched for nothing yet (VO+F opens its Find field); the key reached neither NVDA nor the page.")
		}
		return voFindText(a, !k.shift)
	case shiftVO && base == "f":
		return handled("VoiceOver command not simulated: VO+Shift+F opens VoiceOver's Find Commands menu. Nothing happened, and the key reached neither NVDA nor the page.")
	}
	return handled("That VoiceOver command isn't simulated (VoiceOver has VO+U, VO+Command+arrows, VO+Shift+U, VO+I, VO+Command+letter, VO+F, VO+G, VO+Q and VO+Shift+Q here): nothing happened, and the key reached neither NVDA nor the page.")
}

// voMenuKey handles k while the rotor menus or Item Chooser are open.
func voMenuKey(a *announcer, k key) (string, error) {
	m := a.vo.menu
	what := "VoiceOver's rotor"
	if m.chooser {
		what = "VoiceOver's Item Chooser"
	}
	mods := k.ctrl || k.alt || k.meta || k.cmd || k.nvda || k.vo
	switch {
	case (k.base == "Escape" && !mods) || (k.fn && k.base == "Tab"):
		a.vo.menu = nil
		return what + " closed without moving.", nil
	case (k.base == "Enter" || k.base == "Space") && !mods && !k.shift:
		a.vo.menu = nil
		if m.sel < 0 {
			return what + " closed: it had no item to go to, so nothing moved.", nil
		}
		if err := voJump(a, m.buf, m.lists[m.list].items[m.shown[m.sel]]); err != nil {
			return "", err
		}
		return what + " closed and VoiceOver's cursor moved to the item (focus too, when it can take focus).", nil
	case (k.base == "ArrowLeft" || k.base == "ArrowRight") && !mods && !k.shift && !m.chooser:
		if k.base == "ArrowRight" {
			m.list = (m.list + 1) % len(m.lists)
		} else {
			m.list = (m.list - 1 + len(m.lists)) % len(m.lists)
		}
		a.vo.rotor = m.lists[m.list].name
		m.text, m.level = nil, 0
		voFilter(m)
		sayVO(a, m.lists[m.list].name, voSelected(m))
		return fmt.Sprintf("%s is on its %s list (%s).", what, m.lists[m.list].name, voCount(m)), nil
	case (k.base == "ArrowDown" || k.base == "ArrowUp") && !mods && !k.shift:
		step := 1
		if k.base == "ArrowUp" {
			step = -1
		}
		if m.sel < 0 || m.sel+step < 0 || m.sel+step >= len(m.shown) {
			return what + ": no item that way; the selection stayed and nothing was said.", nil
		}
		m.sel += step
		sayVO(a, voSelected(m))
		return fmt.Sprintf("%s selected item %d of %d.", what, m.sel+1, len(m.shown)), nil
	case (k.base == "Backspace" || k.base == "Delete") && !mods:
		was := voSelectedItem(m)
		m.text, m.level = nil, 0
		voFilter(m)
		if voSelectedItem(m) != was {
			sayVO(a, voSelected(m))
		}
		return fmt.Sprintf("%s shows all its items again (%s).", what, voCount(m)), nil
	case k.isChar() && !k.vo && !k.cmd:
		return voTypeRune(a, m, what, k.base), nil
	}
	return what + " is open: that key does nothing there, and it reached neither the page nor NVDA (Escape closes it).", nil
}

// voTypeRune adds the typed character ch to m's filter (a digit narrows
// Headings to that level) and says the selection if it moved.
func voTypeRune(a *announcer, m *voMenu, what, ch string) string {
	was := voSelectedItem(m)
	r, _ := utf8.DecodeRuneInString(ch)
	if !m.chooser && m.lists[m.list].name == "Headings" && r >= '1' && r <= '6' {
		m.level = int(r - '0')
	} else {
		m.text = append(m.text, unicode.ToLower(r))
	}
	voFilter(m)
	if m.sel < 0 {
		return what + ": no item matches what was typed (Backspace or Delete shows all items again); nothing was said."
	}
	if voSelectedItem(m) != was {
		sayVO(a, voSelected(m)) // the selection moved
	}
	return fmt.Sprintf("%s narrowed its list to %s matching what was typed.", what, voCount(m))
}

// voTypeSpace types a space into the open menu's filter when text has
// already been typed, as VoiceOver's search field takes it (so "order
// history" filters rather than jumping at the space). It reports false
// when the space should be a key (nothing typed yet), which jumps.
func voTypeSpace(b *Browser) (*string, bool) {
	a := b.announcer
	if a == nil {
		return nil, false
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.vo == nil || a.vo.menu == nil || len(a.vo.menu.text) == 0 || a.page.URL() != a.vo.menu.url {
		return nil, false
	}
	m := a.vo.menu
	what := "VoiceOver's rotor"
	if m.chooser {
		what = "VoiceOver's Item Chooser"
	}
	msg := voTypeRune(a, m, what, " ")
	return &msg, true
}

// voFilter shows the items of m's list that contain the typed letters,
// ignoring case, and are of the typed heading level, selecting the first.
func voFilter(m *voMenu) {
	text := string(m.text)
	m.shown, m.sel = nil, -1
	for i, it := range m.lists[m.list].items {
		name := it.name
		if name == "" {
			name = it.text
		}
		if text != "" && !strings.Contains(strings.ToLower(name), text) {
			continue
		}
		if m.level != 0 && it.level != m.level {
			continue
		}
		m.shown = append(m.shown, i)
	}
	if len(m.shown) > 0 {
		m.sel = 0
	}
}

// voSelected is m's selected item's text, "" for none.
func voSelected(m *voMenu) string {
	if m.sel < 0 {
		return ""
	}
	return m.lists[m.list].items[m.shown[m.sel]].text
}

// voCount says how many items m shows.
func voCount(m *voMenu) string {
	if len(m.shown) == 1 {
		return "1 item"
	}
	return fmt.Sprintf("%d items", len(m.shown))
}

// voBuf builds the page's buffer as VoiceOver reads it: NVDA's settings and
// reading cursor play no part.
func voBuf(a *announcer) (*vbuf, error) {
	return buildVbufAt(a.cdp, nil, false, contentLangsOf(a))
}

// voFindBuf is the page as VoiceOver's find commands and Quick Nav walk it:
// NVDA's virtual buffer, built afresh under NVDA's default settings (with
// the text's formatting when format is set), so NVDA's own cursor and
// settings stay as they are.
func voFindBuf(a *announcer, format bool) (*vbuf, error) {
	if a.cdp == nil {
		return nil, fmt.Errorf("session: no page to read")
	}
	set := preset.NVDADefaults()
	if format {
		set.ReportFontName, set.ReportFontSize, set.ReportFontAttributes, set.ReportColor = true, true, true, true
	}
	return buildVbufAt(a.cdp, &set, false, contentLangsOf(a))
}

// voScope is the active aria-modal dialog focus is in (the node), which
// Chromium on macOS prunes VoiceOver's tree to (see livemodal.go), -1 for
// none.
func voScope(buf *vbuf) int {
	for i, n := range buf.nodes {
		if !axBool(n.ax, "focused") {
			continue
		}
		for p := i; p >= 0; p = buf.nodes[p].parent {
			if axBool(buf.nodes[p].ax, "modal") {
				return p
			}
		}
	}
	return -1
}

// axBool is ax's boolean property name.
func axBool(ax cdpAXNode, name string) bool {
	for _, p := range ax.Properties {
		if p.Name == name {
			v, _ := p.Value.Value.(bool)
			return v
		}
	}
	return false
}

// voReaches reports whether VoiceOver reaches node n: not ignored, with
// content, and inside scope (-1: anywhere).
func voReaches(buf *vbuf, n, scope int) bool {
	if buf.nodes[n].ax.Ignored {
		return false
	}
	if _, ok := buf.lineOf[n]; !ok {
		return false
	}
	return scope < 0 || buf.isInside(n, scope)
}

// voRotor gathers the rotor's lists: each always-shown list, and the others
// the page has elements for, their items in document order.
func voRotor(a *announcer, buf *vbuf) []voList {
	scope := voScope(buf)
	var out []voList
	for _, def := range voRotorLists {
		l := voList{name: def.name}
		for _, n := range buf.order {
			f := buf.nodes[n].field
			if !voReaches(buf, n, scope) || !def.match(f) {
				continue
			}
			it := voItem{node: n, text: preset.VoiceOverItem(a.lang, f), name: voName(f)}
			if f.Role == "heading" && f.Level != nil {
				it.level = *f.Level
			}
			l.items = append(l.items, it)
		}
		if def.always || len(l.items) > 0 {
			out = append(out, l)
		}
	}
	return out
}

// voRotorIndex is the rotor's chosen list in lists (the first when it
// isn't there).
func voRotorIndex(a *announcer, lists []voList) int {
	for i, l := range lists {
		if l.name == a.vo.rotor {
			return i
		}
	}
	return 0
}

// voTurnRotor turns the rotor to the next (previous) of buf's lists, says
// its name, and returns it.
func voTurnRotor(a *announcer, buf *vbuf, forward bool) string {
	lists := voRotor(a, buf)
	i := voRotorIndex(a, lists)
	if forward {
		i = (i + 1) % len(lists)
	} else {
		i = (i - 1 + len(lists)) % len(lists)
	}
	a.vo.rotor = lists[i].name
	sayVO(a, lists[i].name)
	return lists[i].name
}

// voChooserItems are every item in the window, in order, as the Item
// Chooser lists them: each element read as one piece (a link, a heading, a
// form control, …) by its VoiceOverItem text, and each run of text by its
// text.
func voChooserItems(a *announcer, buf *vbuf) []voItem {
	scope := voScope(buf)
	var out []voItem
	seen := map[int]bool{}
	lastText := -1 // the text node the last item is (it may go on over lines)
	for _, l := range buf.lines {
		for _, s := range l.segs {
			if scope >= 0 && !buf.isInside(s.node, scope) {
				continue
			}
			// The elements read as one piece the segment is in, outermost
			// first (a heading, then the link in it).
			var fields []int
			for p := s.node; p >= 0 && p != scope; p = buf.nodes[p].parent {
				if buf.nodes[p].cat == preset.BrowseSingleLine {
					fields = append([]int{p}, fields...)
				}
			}
			if len(fields) > 0 {
				lastText = -1
				for _, n := range fields {
					if seen[n] {
						continue
					}
					seen[n] = true
					f := buf.nodes[n].field
					it := voItem{node: n, text: preset.VoiceOverItem(a.lang, f), name: voName(f)}
					if f.Role == "heading" && f.Level != nil {
						it.level = *f.Level
					}
					if it.text != "" {
						out = append(out, it)
					}
				}
				continue
			}
			text := strings.TrimSpace(s.text)
			if text == "" {
				continue
			}
			if s.node == lastText && len(out) > 0 {
				out[len(out)-1].text += " " + text
				out[len(out)-1].name = out[len(out)-1].text
				continue
			}
			out = append(out, voItem{node: s.node, text: text, name: text})
			lastText = s.node
		}
	}
	return out
}

// voCursorNode is the node VoiceOver's cursor is on in buf: where its keys
// took it, unless focus has moved since; else the focused element; -1 for
// the top of the page.
func voCursorNode(a *announcer, buf *vbuf) int {
	focus := voFocus(a)
	if a.vo.cursor != 0 && a.vo.cursorFocus == focus {
		if n, ok := buf.byBackend[a.vo.cursor]; ok {
			return n
		}
	}
	if n, ok := buf.byBackend[focus]; ok && focus != 0 {
		return n
	}
	return -1
}

// voCursor is voCursorNode, VoiceOver no longer interacting with anything
// once focus has moved away from where its cursor was put.
func voCursor(a *announcer, buf *vbuf) int {
	if a.vo.cursorFocus != voFocus(a) {
		a.vo.cursor, a.vo.scope = 0, nil
	}
	return voCursorNode(a, buf)
}

// voFocus is the focused element's backendDOMNodeId, 0 for none.
func voFocus(a *announcer) int {
	if a.last == nil {
		return 0
	}
	return a.last.NodeID
}

// voNext is the first of items after VoiceOver's cursor (forward), or the
// last before it and not around it.
func voNext(a *announcer, buf *vbuf, items []voItem, forward bool) (voItem, bool) {
	cur := voCursorNode(a, buf)
	pos := -1
	if cur >= 0 {
		pos = buf.orderOf[cur]
	}
	if forward {
		for _, it := range items {
			if buf.orderOf[it.node] > pos {
				return it, true
			}
		}
		return voItem{}, false
	}
	for i := len(items) - 1; i >= 0; i-- {
		it := items[i]
		if buf.orderOf[it.node] < pos && !buf.isInside(cur, it.node) {
			return it, true
		}
	}
	return voItem{}, false
}

// voJump moves VoiceOver's cursor to it, and focus too when it can take
// focus: focus moving speaks it, as any focus change; otherwise VoiceOver
// says its text.
func voJump(a *announcer, buf *vbuf, it voItem) error {
	id := buf.nodes[it.node].ax.BackendNodeID
	a.vo.cursor = id
	if id != 0 && isFocusable(buf, it.node) && voFocus(a) != id {
		if err := cdpSend(a.cdp, "DOM.focus", map[string]any{"backendNodeId": id}, &struct{}{}); err != nil {
			return fmt.Errorf("VoiceOver couldn't focus the item: %w", err)
		}
		processLocked(a) // its focus event speaks it
	} else {
		sayVO(a, it.text)
	}
	a.vo.cursorFocus = voFocus(a)
	return nil
}

// typeThroughVoiceOver types text into VoiceOver's open rotor or Item
// Chooser key by key, each character filtering it (a newline is Return),
// and returns the text left when it closed ("" for none) and what to
// report back.
func typeThroughVoiceOver(b *Browser, text string) (string, *string, error) {
	var last *string
	for i, r := range text {
		if !voMenuOpen(b) {
			return text[i:], last, nil
		}
		ch := string(r)
		switch r {
		case '\n':
			ch = "Enter"
		case ' ':
			ch = "Space"
			if res, ok := voTypeSpace(b); ok {
				last = res
				continue
			}
		}
		_, result, err := voiceOverKey(b, ch)
		if err != nil {
			return "", nil, err
		}
		last = result
		processAnnouncements(b.announcer)
	}
	return "", last, nil
}

// voSelectedItem is m's selected item (an index into its list's items), -1
// for none.
func voSelectedItem(m *voMenu) int {
	if m.sel < 0 {
		return -1
	}
	return m.shown[m.sel]
}

// voName is the name typing filters f's item by: its name, else its text.
func voName(f preset.BrowseField) string {
	if f.Name != "" {
		return f.Name
	}
	return f.Content
}

// voTakesTyping reports whether a type action's characters go to VoiceOver
// key by key: its Find field is open, or single-key Quick Nav is on outside
// a text field (with VoiceOver on and NVDA not taking the keys itself).
func voTakesTyping(b *Browser) bool {
	a := b.announcer
	if a == nil {
		return false
	}
	a.mu.Lock()
	wants := a.vo != nil && (a.vo.findOpen || a.vo.single)
	a.mu.Unlock()
	if !wants || nvdaTakesKeys(b) {
		return false
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	processLocked(a)
	return voiceOverOn(a) && (a.vo.findOpen || a.vo.single && !inTextField(a))
}

// inTextField reports whether focus is in a field that takes typed text.
func inTextField(a *announcer) bool {
	return a.last != nil && a.last.Editable
}

// typeThroughVoiceOverKeys types text key by key while VoiceOver takes
// typed characters (voTakesTyping): each goes to VoiceOver first, and what
// it doesn't take reaches the page.
func typeThroughVoiceOverKeys(b *Browser, text string) (*string, error) {
	kept := 0
	for i, r := range text {
		if !voTakesTyping(b) {
			if kept > 0 {
				msg := voKeptResult(kept)
				_, err := typeThroughRest(b, text[i:])
				return &msg, err
			}
			return typeThroughRest(b, text[i:])
		}
		ch := string(r)
		if r == '\n' {
			ch = "Enter"
		}
		handled, _, err := voiceOverKey(b, ch)
		if err != nil {
			return nil, err
		}
		if handled {
			kept++
		} else if err := typeInField(b, string(r)); err != nil {
			return nil, err
		}
		processAnnouncements(b.announcer)
	}
	if kept == 0 {
		return nil, nil
	}
	msg := voKeptResult(kept)
	return &msg, nil
}

// typeThroughRest types what VoiceOver no longer takes, as a type action
// does.
func typeThroughRest(b *Browser, text string) (*string, error) {
	if !nvdaTakesKeys(b) {
		return nil, typeInField(b, text)
	}
	return typeThroughNVDA(b, text)
}

func voKeptResult(kept int) string {
	return fmt.Sprintf("VoiceOver took %d of the typed characters as its own keys (single-key Quick Nav, or its Find field): they didn't reach the page.", kept)
}

// voQuickNavKey is a key that isn't a VO key, with Quick Nav on (or two
// arrows together, which toggle arrow-key Quick Nav).
func voQuickNavKey(a *announcer, k key, chord string) (bool, *string, error) {
	if chord == "Left+Right" {
		msg := voToggleArrows(a)
		return true, &msg, nil
	}
	if a.vo.arrows && (chord != "" || k.plain() && slices.Contains([]string{"ArrowLeft", "ArrowRight", "ArrowUp", "ArrowDown"}, k.base)) {
		return voArrowKey(a, k, chord)
	}
	if a.vo.single && k.isChar() && !inTextField(a) {
		return voSingleKey(a, k)
	}
	return false, nil, nil
}

// voToggleArrows toggles arrow-key Quick Nav.
func voToggleArrows(a *announcer) string {
	a.vo.arrows = !a.vo.arrows
	if a.vo.arrows {
		sayVO(a, "Quick Nav on")
		return "VoiceOver turned arrow-key Quick Nav on: while NVDA is in focus mode, the arrow keys are VoiceOver's and don't reach the page (Left / Right move the VoiceOver cursor, Left+Up / Right+Up turn the rotor, Up / Down move by it, Up+Down presses the item, Right+Down / Left+Down start / stop interacting)."
	}
	sayVO(a, "Quick Nav off")
	return "VoiceOver turned arrow-key Quick Nav off: the arrow keys reach the page again."
}

// voArrowKey is an arrow key, or two together, with arrow-key Quick Nav on.
func voArrowKey(a *announcer, k key, chord string) (bool, *string, error) {
	handled := func(msg string) (bool, *string, error) { return true, &msg, nil }
	buf, err := voFindBuf(a, false)
	if err != nil {
		return true, nil, err
	}
	cur := voCursor(a, buf)
	switch chord {
	case "Down+Up":
		n := cur
		for n >= 0 && (buf.nodes[n].ax.BackendNodeID == 0 || buf.nodes[n].internal == "StaticText") {
			n = buf.nodes[n].parent
		}
		if n < 0 {
			sayVO(a, voNoMore)
			return handled("VoiceOver's cursor is on nothing it can press.")
		}
		if err := callOnNode(a, buf, n, activateJS, nil); err != nil {
			return true, nil, err
		}
		return handled("VoiceOver pressed the item at its cursor (its default action).")
	case "Down+Right":
		for _, p := range buf.order {
			if cur < 0 {
				break
			}
			if p != cur && buf.isInside(p, cur) && voStop(buf, p) {
				a.vo.scope = append(a.vo.scope, buf.nodes[cur].ax.BackendNodeID)
				voMoveTo(a, buf, p)
				return handled("VoiceOver is interacting with the item: Left / Right move inside it, Left+Down stops.")
			}
		}
		sayVO(a, voNoMore)
		return handled("VoiceOver found nothing inside the item at its cursor to interact with.")
	case "Down+Left":
		for len(a.vo.scope) > 0 {
			id := a.vo.scope[len(a.vo.scope)-1]
			a.vo.scope = a.vo.scope[:len(a.vo.scope)-1]
			if n, ok := buf.byBackend[id]; ok {
				voMoveTo(a, buf, n)
				return handled("VoiceOver stopped interacting, back on the item it was interacting with.")
			}
		}
		sayVO(a, voNoMore)
		return handled("VoiceOver isn't interacting with anything.")
	case "Left+Up", "Right+Up":
		name := voTurnRotor(a, buf, chord == "Right+Up")
		return handled(fmt.Sprintf("VoiceOver's rotor is on %s: Up / Down move to the previous / next one.", name))
	case "":
	default:
		return handled("VoiceOver does nothing with these arrows together.")
	}
	switch k.base {
	case "ArrowLeft", "ArrowRight":
		return voStep(a, buf, cur, k.base == "ArrowRight")
	}
	// Up / Down move by the rotor, as VO-Command-ArrowDown / ArrowUp do.
	lists := voRotor(a, buf)
	l := lists[voRotorIndex(a, lists)]
	it, ok := voNext(a, buf, l.items, k.base == "ArrowDown")
	if !ok {
		sayVO(a, voNoMore)
		return handled(fmt.Sprintf("VoiceOver found no %s item in that direction (its rotor is on %s): its cursor stayed.", map[bool]string{true: "next", false: "previous"}[k.base == "ArrowDown"], l.name))
	}
	if err := voJump(a, buf, it); err != nil {
		return true, nil, err
	}
	return handled(fmt.Sprintf("VoiceOver moved its cursor to the %s item of its %s list.", map[bool]string{true: "next", false: "previous"}[k.base == "ArrowDown"], l.name))
}

// voStep moves the VoiceOver cursor to the next (previous) item, within the
// item VoiceOver is interacting with.
func voStep(a *announcer, buf *vbuf, cur int, forward bool) (bool, *string, error) {
	scope := -1
	for i := len(a.vo.scope) - 1; i >= 0 && scope < 0; i-- {
		if n, ok := buf.byBackend[a.vo.scope[i]]; ok {
			scope = n
		}
	}
	return voJumpWith(a, buf, cur, forward, func(n int) bool {
		return voStop(buf, n) && (scope < 0 || n != scope && buf.isInside(n, scope))
	})
}

// voSingleKey is a character key with single-key Quick Nav on.
func voSingleKey(a *announcer, k key) (bool, *string, error) {
	handled := func(msg string) (bool, *string, error) { return true, &msg, nil }
	base, forward := k.base, !k.shift
	if i := strings.Index("!@#$%^", base); i >= 0 {
		base, forward = string(rune('1'+i)), false
	}
	name := strings.ToLower(base)
	if l := headingLevel(name); l > 0 {
		buf, err := voFindBuf(a, false)
		if err != nil {
			return true, nil, err
		}
		return voJumpWith(a, buf, voCursor(a, buf), forward, func(n int) bool {
			f := buf.nodes[n].field
			return voStop(buf, n) && f.Role == "heading" && f.Level != nil && *f.Level == l
		})
	}
	if name == "b" {
		buf, err := voFindBuf(a, false)
		if err != nil {
			return true, nil, err
		}
		return voJumpWith(a, buf, voCursor(a, buf), forward, func(n int) bool { return voStop(buf, n) && buf.nodes[n].field.Role == "button" })
	}
	if _, ok := voFindKeys[name]; ok {
		return voFind(a, name, forward)
	}
	return handled("Not a single-key Quick Nav key: VoiceOver kept it from the page, and nothing happened.")
}

// voFindFieldKey is a key typed into VoiceOver's open Find field.
func voFindFieldKey(a *announcer, k key) (bool, *string, error) {
	handled := func(msg string) (bool, *string, error) { return true, &msg, nil }
	switch {
	case k.plain() && k.base == "Escape":
		a.vo.findOpen = false
		return handled("VoiceOver closed its Find field.")
	case k.plain() && k.base == "Enter":
		a.vo.findOpen = false
		if a.vo.find == "" {
			return handled("VoiceOver closed its Find field: there was nothing to find.")
		}
		return voFindText(a, true)
	case k.plain() && k.base == "Backspace":
		if r := []rune(a.vo.find); len(r) > 0 {
			a.vo.find = string(r[:len(r)-1])
		}
		return handled("VoiceOver's Find field: " + a.vo.find)
	case k.plain() && k.base == "Space":
		a.vo.find += " "
		return handled("VoiceOver's Find field: " + a.vo.find)
	case k.isChar():
		r := k.base
		if k.shift {
			r = strings.ToUpper(r)
		}
		a.vo.find += r
		return handled("VoiceOver's Find field: " + a.vo.find)
	}
	return handled("VoiceOver's Find field has the keys (Enter finds, Escape closes it): nothing happened.")
}

// voFindText finds VoiceOver's searched text from its cursor, forwards or
// backwards: the next item (not a container) whose text has it, any case.
func voFindText(a *announcer, forward bool) (bool, *string, error) {
	buf, err := voFindBuf(a, false)
	if err != nil {
		return true, nil, err
	}
	want := strings.ToLower(a.vo.find)
	ok, msg, err := voJumpWith(a, buf, voCursor(a, buf), forward, func(n int) bool {
		if !voStop(buf, n) || buf.nodes[n].cat == preset.BrowseContainer {
			return false
		}
		return strings.Contains(strings.ToLower(voText(buf, n)), want)
	})
	if msg != nil && *msg == voNotFound {
		*msg = fmt.Sprintf("VoiceOver found no more %q from its cursor.", a.vo.find)
	}
	return ok, msg, err
}

// voFindKey is a find command: what it finds, and whether it needs the
// text's formatting.
type voFindKey struct {
	what   string
	format bool
}

// voFindKeys are VoiceOver's find commands, VO-Command with the letter
// (Shift: the previous one), as Apple lists them.
var voFindKeys = map[string]voFindKey{
	"x": {"list", false}, "t": {"table", false}, "j": {"control", false}, "g": {"graphic", false},
	"h": {"heading", false}, "m": {"heading of the same level", false}, "l": {"link", false},
	"v": {"visited link", false}, "p": {"plain text", false}, "e": {"misspelled word", false},
	"q": {"blockquote", false}, "w": {"blockquote of the same level", false},
	"d": {"different item", false}, "s": {"item of the same type", false},
	"b": {"bold text", true}, "i": {"italic text", true}, "u": {"underlined text", true},
	"c": {"style change", true}, "k": {"colour change", true}, "o": {"font change", true},
}

// voControlRoles are the roles VoiceOver's "control" find command finds.
var voControlRoles = []string{"button", "checkbox", "radio", "switch", "combobox", "textbox", "searchbox",
	"listbox", "slider", "spinbutton", "menuitem", "menuitemcheckbox", "menuitemradio", "tab", "scrollbar"}

// voFind runs find command name from the VoiceOver cursor.
func voFind(a *announcer, name string, forward bool) (bool, *string, error) {
	buf, err := voFindBuf(a, voFindKeys[name].format)
	if err != nil {
		return true, nil, err
	}
	cur := voCursor(a, buf)
	f := func(n int) preset.BrowseField { return buf.nodes[n].field }
	role := func(roles ...string) func(int) bool {
		return func(n int) bool { return voStop(buf, n) && slices.Contains(roles, f(n).Role) }
	}
	text := func(n int) bool { return voStop(buf, n) && buf.nodes[n].internal == "StaticText" }
	var match func(int) bool
	switch name {
	case "x":
		match = role("list")
	case "t":
		match = role("table", "grid", "treegrid")
	case "j":
		match = func(n int) bool {
			return voStop(buf, n) && (slices.Contains(voControlRoles, f(n).Role) || f(n).Editable)
		}
	case "g":
		match = role("img", "image")
	case "h":
		match = role("heading")
	case "l":
		match = role("link")
	case "v":
		match = func(n int) bool { return role("link")(n) && f(n).Visited }
	case "q":
		match = role("blockquote")
	case "p":
		match = text
	case "e":
		match = func(n int) bool {
			return text(n) && slices.ContainsFunc(buf.nodes[n].marks, func(r markRun) bool { return r.marks.spelling && !r.marks.grammar })
		}
	case "m":
		h := voAncestor(buf, cur, "heading")
		if h < 0 || f(h).Level == nil {
			break
		}
		level := *f(h).Level
		match = func(n int) bool { return role("heading")(n) && f(n).Level != nil && *f(n).Level == level }
	case "w":
		q := voAncestor(buf, cur, "blockquote")
		if q < 0 {
			break
		}
		depth := voDepth(buf, q, "blockquote")
		match = func(n int) bool { return role("blockquote")(n) && voDepth(buf, n, "blockquote") == depth }
	case "d", "s":
		if cur < 0 || !voStop(buf, cur) {
			break
		}
		kind := voKind(buf, cur)
		match = func(n int) bool { return voStop(buf, n) && (voKind(buf, n) == kind) == (name == "s") }
	case "b", "i", "u", "c", "k", "o":
		match = func(n int) bool { return text(n) && voFormatStart(buf, n, name) }
	}
	if match == nil {
		sayVO(a, voNoMore)
		msg := fmt.Sprintf("VoiceOver found no %s: its cursor isn't on one to match.", voFindKeys[name].what)
		return true, &msg, nil
	}
	ok, msg, err := voJumpWith(a, buf, cur, forward, match)
	if msg != nil && *msg == voNotFound {
		dir := "next"
		if !forward {
			dir = "previous"
		}
		*msg = fmt.Sprintf("VoiceOver found no %s %s (it plays a sound and says nothing).", dir, voFindKeys[name].what)
	}
	return ok, msg, err
}

// voNotFound is voJumpWith's result when nothing matched.
const voNotFound = "VoiceOver found nothing more (it plays a sound and says nothing)."

// voJumpWith moves the VoiceOver cursor from cur to the next (previous) node
// match takes and says it, or records voNoMore.
func voJumpWith(a *announcer, buf *vbuf, cur int, forward bool, match func(int) bool) (bool, *string, error) {
	curOrder := -1
	if cur >= 0 {
		if o, ok := buf.orderOf[cur]; ok {
			curOrder = o
		}
	}
	found := -1
	if forward {
		for p := curOrder + 1; p < len(buf.order); p++ {
			if n := buf.order[p]; match(n) {
				found = n
				break
			}
		}
	} else {
		if curOrder < 0 {
			curOrder = len(buf.order)
		}
		for p := curOrder - 1; p >= 0; p-- {
			if n := buf.order[p]; match(n) && !(cur >= 0 && buf.isInside(cur, n)) {
				found = n
				break
			}
		}
	}
	if found < 0 {
		sayVO(a, voNoMore)
		msg := voNotFound
		return true, &msg, nil
	}
	voMoveTo(a, buf, found)
	msg := "VoiceOver moved its cursor; the key reached neither NVDA nor the page."
	return true, &msg, nil
}

// voMoveTo puts the VoiceOver cursor on n (not focus) and says it, as
// VoiceOver words an item (preset.Announce).
func voMoveTo(a *announcer, buf *vbuf, n int) {
	a.vo.cursor, a.vo.cursorFocus = buf.nodes[n].ax.BackendNodeID, voFocus(a)
	if buf.nodes[n].internal == "StaticText" {
		sayVO(a, voText(buf, n))
		return
	}
	sayVO(a, preset.Announce(objectElement(buf, n), nil, a.lang)...)
}

// voStop reports whether node n is an item the VoiceOver cursor stops on: a
// field (link, heading, button, form field, graphic, list, table, landmark,
// …) or plain text, not inside a field read as one piece.
func voStop(buf *vbuf, n int) bool {
	vn := buf.nodes[n]
	if vn.ax.Ignored || vn.ax.BackendNodeID == 0 {
		return false
	}
	if _, ok := buf.lineOf[n]; !ok {
		return false
	}
	for p := vn.parent; p >= 0; p = buf.nodes[p].parent {
		if buf.nodes[p].cat == preset.BrowseSingleLine {
			return false
		}
	}
	if vn.internal == "StaticText" {
		return voText(buf, n) != ""
	}
	switch vn.cat {
	case preset.BrowseSingleLine, preset.BrowseContainer, preset.BrowseMarker:
		return true
	}
	return false
}

// voText is node n's text: a text node's own, else its content.
func voText(buf *vbuf, n int) string {
	vn := buf.nodes[n]
	if vn.internal == "StaticText" {
		if vn.ax.Name == nil {
			return ""
		}
		return strings.Join(strings.Fields(vn.ax.Name.Value), " ")
	}
	if t := vn.field.Name; t != "" {
		return t
	}
	return vn.field.Content
}

// voKind is the kind of item n is, for "different item" / "item of the
// same type": its role, "text" for plain text.
func voKind(buf *vbuf, n int) string {
	if buf.nodes[n].internal == "StaticText" {
		return "text"
	}
	return buf.nodes[n].field.Role
}

// voAncestor is n, or its nearest ancestor, with role; -1 for none.
func voAncestor(buf *vbuf, n int, role string) int {
	for ; n >= 0; n = buf.nodes[n].parent {
		if buf.nodes[n].field.Role == role {
			return n
		}
	}
	return -1
}

// voDepth is how many nodes with role n is in, itself included.
func voDepth(buf *vbuf, n int, role string) int {
	d := 0
	for ; n >= 0; n = buf.nodes[n].parent {
		if buf.nodes[n].field.Role == role {
			d++
		}
	}
	return d
}

// voFormatStart reports whether text node n starts a run of text the
// formatting find command name finds: bold, italic or underlined text that
// the text before it isn't; or, for a style, colour or font change, text
// formatted otherwise than the text before it.
func voFormatStart(buf *vbuf, n int, name string) bool {
	f := buf.nodes[n].format
	if f == nil {
		return false
	}
	var prev *preset.TextFormat
	for p := buf.orderOf[n] - 1; p >= 0; p-- {
		if m := buf.order[p]; buf.nodes[m].internal == "StaticText" && buf.nodes[m].format != nil {
			prev = buf.nodes[m].format
			break
		}
	}
	switch {
	case name == "b":
		return f.Bold && (prev == nil || !prev.Bold)
	case name == "i":
		return f.Italic && (prev == nil || !prev.Italic)
	case name == "u":
		return f.Underline && (prev == nil || !prev.Underline)
	case prev == nil:
		return false // the first text is no change
	}
	switch name {
	case "c":
		return f.Bold != prev.Bold || f.Italic != prev.Italic || f.Underline != prev.Underline || f.Strike != prev.Strike ||
			f.FontFamily != prev.FontFamily || f.FontSizePt != prev.FontSizePt || f.Color != prev.Color
	case "k":
		return f.Color != prev.Color
	case "o":
		return f.FontFamily != prev.FontFamily || f.FontSizePt != prev.FontSizePt
	}
	return false
}

// fragmentMove is the fragment ("main" in "…/#main") url names when it is
// the page before (was) with another, non-empty fragment: a same-page link
// followed, or the page's script setting location.hash. It reports false
// for anything else, the first URL seen included.
func fragmentMove(was, url string) (string, bool) {
	wasBase, wasFrag, _ := strings.Cut(was, "#")
	base, frag, _ := strings.Cut(url, "#")
	if was == "" || base != wasBase || frag == "" || frag == wasFrag {
		return "", false
	}
	if f, err := neturl.PathUnescape(frag); err == nil {
		frag = f
	}
	return frag, true
}

// voFragmentGroup is the CDP object group of voToFragment's element
// reference.
const voFragmentGroup = "aclio-voiceover-fragment"

// voToFragment moves VoiceOver's cursor to the element fragment frag names
// (its id, else an <a name>), as VoiceOver follows a link into the page;
// it stays where it was when there is none.
func voToFragment(a *announcer, frag string) {
	arg, _ := json.Marshal(frag)
	var res struct {
		Result struct {
			ObjectID string `json:"objectId"`
		} `json:"result"`
	}
	if err := cdpSend(a.cdp, "Runtime.evaluate", map[string]any{
		"expression":  "(f => document.getElementById(f) || document.getElementsByName(f)[0] || null)(" + string(arg) + ")",
		"objectGroup": voFragmentGroup,
	}, &res); err != nil || res.Result.ObjectID == "" {
		return
	}
	defer a.cdp.Send("Runtime.releaseObjectGroup", map[string]any{"objectGroup": voFragmentGroup}) //nolint:errcheck // best-effort cleanup
	var desc struct {
		Node struct {
			BackendNodeID int `json:"backendNodeId"`
		} `json:"node"`
	}
	if cdpSend(a.cdp, "DOM.describeNode", map[string]any{"objectId": res.Result.ObjectID}, &desc) != nil || desc.Node.BackendNodeID == 0 {
		return
	}
	a.vo.cursor, a.vo.cursorFocus, a.vo.scope = desc.Node.BackendNodeID, voFocus(a), nil
}

// isLetterKey reports whether k's key is a letter.
func isLetterKey(k key) bool {
	r, _ := utf8.DecodeRuneInString(k.base)
	return utf8.RuneCountInString(k.base) == 1 && (r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z')
}
