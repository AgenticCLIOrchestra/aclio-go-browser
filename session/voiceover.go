package session

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// VoiceOver's keys: its rotor (VO-U, VO-Command-arrows), VO-Shift-U and its
// Item Chooser (VO-I), as Apple's VoiceOver guide describes them
// ("Use the VoiceOver rotor on Mac", "Use the Item Chooser"). VO is
// VoiceOver's modifier, written VO+ (on a Mac Control-Option, or Caps Lock,
// which here stays NVDA's). A VO key is VoiceOver's alone: it never reaches
// NVDA (no cut-off, no command, no state) or the page, and VoiceOver hears
// it only while it is on, NVDA in focus mode. While the rotor menus or the
// Item Chooser are open, every key goes to them instead of the page.
// Everything they say is VoiceOver's alone.
//
// The rotor's lists are those of VoiceOver Utility's Web Rotor tab, filled
// as Chromium's AXUIElementsForSearchPredicate search keys fill them, in
// document order. Apple doesn't publish the default list order; this one
// (Headings, Links, Form Controls, Tables, Landmarks, Web Spots, then
// Visited Links, Images, Articles and Frames where the page has any) is of
// medium confidence, as is what VoiceOver says in the menus (the list's
// name, then the selected item). Web Spots stands in for VoiceOver's
// automatic web spots by the page's headings and landmarks (low
// confidence).
//
// VoiceOver's cursor here is minimal: where the rotor last took it, or
// keyboard focus once focus has moved since (VoiceOver's cursor follows
// keyboard focus), or the top of the page.

// voState is VoiceOver's own state, on the announcer.
type voState struct {
	// cursor is the backendDOMNodeId the VoiceOver cursor is on (0: it
	// follows focus), set while focus was on cursorFocus (0 for none).
	cursor, cursorFocus int
	// rotor is the rotor's chosen list, by name ("": the first).
	rotor string
	// menu is the open rotor menus or Item Chooser, nil for none.
	menu *voMenu
}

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

// voiceOverKey handles key as VoiceOver would, and reports whether it did
// (the key then reaches neither NVDA nor the page) and what to report back:
// a VO key, or any key while VoiceOver's menus are open.
func voiceOverKey(b *Browser, key string) (bool, *string, error) {
	k := parseKey(key)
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
	if !k.vo && !open {
		return false, nil, nil
	}
	if !voiceOverOn(a) || a.cdp == nil || (open && a.page.URL() != a.vo.menu.url) {
		if open {
			a.vo.menu = nil // it closed with VoiceOver, or with its page
		}
		if !k.vo {
			return false, nil, nil
		}
		if a.cdp == nil {
			return handled("VoiceOver has no page: the VO key did nothing.")
		}
		return handled(fmt.Sprintf("VoiceOver is off because NVDA's mode is %q, not \"Focus\": the VO key did nothing, and it reached neither NVDA nor the page.", modeOf(a.nvda)))
	}
	if a.vo == nil {
		a.vo = &voState{}
	}
	if open {
		msg, err := voMenuKey(a, k)
		return true, &msg, err
	}
	processLocked(a) // where focus is now
	plainVO := !k.shift && !k.ctrl && !k.alt && !k.meta && !k.cmd && !k.nvda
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
	case k.shift && !k.ctrl && !k.alt && !k.meta && !k.cmd && !k.nvda && base == "u":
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
	case (k.cmd || k.meta) && !k.shift && !k.ctrl && !k.alt && !k.nvda:
		switch k.base {
		case "ArrowLeft", "ArrowRight":
			buf, err := voBuf(a)
			if err != nil {
				return true, nil, err
			}
			lists := voRotor(a, buf)
			i := voRotorIndex(a, lists)
			if k.base == "ArrowRight" {
				i = (i + 1) % len(lists)
			} else {
				i = (i - 1 + len(lists)) % len(lists)
			}
			a.vo.rotor = lists[i].name
			sayVO(a, lists[i].name)
			return handled(fmt.Sprintf("VoiceOver's rotor is on %s: VO+Command+ArrowDown / ArrowUp move to the next / previous of them.", lists[i].name))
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
	}
	return handled("That VoiceOver command isn't simulated (VoiceOver has VO+U, VO+Command+arrows, VO+Shift+U and VO+I here): nothing happened, and the key reached neither NVDA nor the page.")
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

// voCursorNode is the node VoiceOver's cursor is on in buf: where the rotor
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
