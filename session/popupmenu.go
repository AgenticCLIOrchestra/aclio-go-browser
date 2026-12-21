package session

import (
	"strings"

	"github.com/agenticcliorchestra/aclio-go-browser/nvdalocale"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// A popup menu over one of NVDA's own dialogs (wx.Window.PopupMenu): the
// context menu NVDA's onContextMenu builds for a list or tree
// (wx.EVT_CONTEXT_MENU: the Applications key, Shift+Applications,
// Shift+F10) in the Input Gestures, Symbol Pronunciation, Speech Dictionary
// and Configuration Profiles dialogs, and the Input Gestures dialog's menu
// of a captured key's ids. It opens with no item highlighted, NVDA saying
// "context menu" (every popup menu of NVDA's is named "context": appModules'
// nvda.py), then each item it moves to. The arrows move (wrapping), Home and
// End too, Enter chooses the highlighted item, an item's access letter
// chooses it, Escape closes the menu; a context menu closing, focus goes
// back to the control it popped up over, which NVDA speaks.

// popupMenu is the menu open over a dialog (settingsPanel's menu): its
// items' labels (msgids, translated as shown; raw: shown as they are, with
// no access letters, as the ids' menu's are), what each item does, the
// highlighted item (sel, -1 for none), the control it popped up over (back:
// its index, and ctl, its name for the agent: "list", "tree") and the
// dialog's name for the agent (owner). dismiss, when set, is what closing it
// with no item chosen does (the ids' menu takes its first id); without it,
// focus goes back to back. ids are the ids' menu's ids, in its labels'
// order.
type popupMenu struct {
	labels  []string
	acts    []func(a *announcer) string
	sel     int
	raw     bool
	ids     []string
	back    int
	ctl     string
	owner   string
	dismiss func(a *announcer) string
}

// NodeIDs of a popup menu's objects.
const (
	nodePopupMenu     = 762
	nodePopupMenuItem = 6000000 // + the item's place
)

// contextMenuKey reports whether k is a context menu key (wx.EVT_CONTEXT_MENU):
// Applications, with Shift or not, or Shift+F10.
func contextMenuKey(k key) bool {
	if k.ctrl || k.alt || k.nvda || k.meta || k.vo {
		return false
	}
	switch k.base {
	case "Applications", "ContextMenu":
		return true
	case "F10":
		return k.shift
	}
	return false
}

// popupMenuElement is popup menu m's focus as NVDA sees it, in loc: the
// menu, named "context", or its highlighted item, its access key with it.
func popupMenuElement(loc *nvdalocale.Locale, m *popupMenu) *preset.FocusedElement {
	str := func(s string) *string { return &s }
	menu := preset.ContextItem{Role: "menu", Name: "context"}
	if m.sel < 0 {
		return &preset.FocusedElement{Role: str("menu"), Name: str("context"), NodeID: nodePopupMenu}
	}
	label := m.labels[m.sel]
	name := label
	if !m.raw {
		label = nvdalocale.T(loc, "", label)
		name, _ = stripAccel(label)
	}
	fe := &preset.FocusedElement{Role: str("menuitem"), Name: str(name), NodeID: nodePopupMenuItem + m.sel, Context: []preset.ContextItem{menu}}
	if !m.raw {
		if k := menuAccessKey(label); k != "" {
			fe.KeyShortcuts = str(k)
		}
	}
	return fe
}

// openPopupMenu pops m up over d, no item highlighted, and says it.
func openPopupMenu(a *announcer, d *settingsPanel, m *popupMenu) {
	m.sel = -1
	d.menu = m
	sayPopupMenu(a, d)
}

// openContextMenu pops up d's context menu over its control back (ctl for
// the agent), with labels doing acts, and returns the result; an empty one
// pops up nothing (empty says why).
func openContextMenu(a *announcer, d *settingsPanel, ctl string, labels []string, acts []func(a *announcer) string, empty string) string {
	owner := "NVDA's " + ownWindowTitle(nil, d) + " dialog"
	if len(labels) == 0 {
		return owner + ": the selected item's context menu is empty (" + empty + "), so nothing popped up."
	}
	m := &popupMenu{labels: labels, acts: acts, back: d.focus, ctl: ctl, owner: owner}
	openPopupMenu(a, d, m)
	return owner + ": its context menu popped up, no item highlighted (Down arrow moves to its items: " + strings.Join(popupMenuNames(m), ", ") +
		"; Enter or an item's letter chooses one, Escape closes it)."
}

// sayPopupMenu says the popup menu's focus as NVDA speaks a focus change:
// the menu ("context menu") as it opens, then its items.
func sayPopupMenu(a *announcer, d *settingsPanel) {
	fe := popupMenuElement(localeOf(a), d.menu)
	var prev *preset.FocusedElement
	if fe.NodeID != nodePopupMenu {
		prev = &preset.FocusedElement{Context: fe.Context}
	}
	sayNVDA(a, preset.AnnounceNVDA(localeOf(a), settingsOf(a), fe, prev)...)
	d.last = fe
}

// closePopupMenu closes the popup menu, focus back on its control, which
// NVDA speaks as focus coming back to the dialog.
func closePopupMenu(a *announcer, d *settingsPanel) {
	m := d.menu
	d.menu = nil
	d.focus, d.last = m.back, nil
	saySettingsControl(a, d)
}

// popupMenuNames are m's items' labels, without "&".
func popupMenuNames(m *popupMenu) []string {
	var out []string
	for _, l := range m.labels {
		n, _ := stripAccel(l)
		out = append(out, n)
	}
	return out
}

// popupMenuKey handles k in d's popup menu: the arrows (wrapping), Home and
// End move, Enter chooses the highlighted item, an item's access letter
// chooses it, Escape closes the menu.
func popupMenuKey(a *announcer, d *settingsPanel, k key) string {
	m := d.menu
	n := len(m.labels)
	where := m.owner + "'s popup menu"
	moveTo := func(i int) string {
		m.sel = i
		sayPopupMenu(a, d)
		return where + ": moved to another item."
	}
	switch {
	case k.altF4():
		return where + ": Alt+F4 isn't simulated there (nothing happened, the menu stays open, and the key didn't reach the page)."
	case !k.plain() && !(k.alt && singleChar(k)):
		return where + " is open: that key does nothing there, and it didn't reach the page."
	case k.base == "ArrowDown":
		return moveTo((m.sel + 1) % n)
	case k.base == "ArrowUp":
		if m.sel < 0 {
			return moveTo(n - 1)
		}
		return moveTo((m.sel - 1 + n) % n)
	case k.base == "Home":
		return moveTo(0)
	case k.base == "End":
		return moveTo(n - 1)
	case k.base == "Escape" || k.base == "Enter" && m.sel < 0:
		if m.dismiss != nil {
			d.menu = nil
			return m.dismiss(a)
		}
		closePopupMenu(a, d)
		return "NVDA closed the context menu without choosing an item, back in its " + strings.TrimPrefix(m.owner, "NVDA's ") + "'s " + m.ctl + "."
	case k.base == "Enter":
		return popupMenuChoose(a, d, m.sel)
	case singleChar(k) && !m.raw:
		r := strings.ToLower(k.base)
		for i, l := range m.labels {
			if strings.ToLower(menuAccessKey(nvdalocale.T(localeOf(a), "", l))) == r {
				return popupMenuChoose(a, d, i)
			}
		}
		return where + ": no item has that letter."
	}
	return where + " is open: that key does nothing there, and it didn't reach the page."
}

// popupMenuChoose chooses the popup menu's item i, closing it: focus goes
// back to its control (a context menu's), then the item does what it does.
func popupMenuChoose(a *announcer, d *settingsPanel, i int) string {
	m := d.menu
	d.menu = nil
	if !m.raw {
		d.focus, d.last = m.back, nil
	}
	return m.acts[i](a)
}
