package session

import (
	"fmt"
	"runtime"
	"strings"
)

// VoiceOver's multiple selection in a list or table, from Apple's
// interaction commands (https://support.apple.com/guide/voiceover/cpvokys07/mac:
// "Start multiple selection in a list or table, and select each item:
// VO-Command-Return"; "To stop multiple selection, cut or copy the selected
// items, press the Escape key or Fn-Tab, or stop interacting with the list or
// table in which the items are located") and its select-items page
// (https://support.apple.com/en-asia/guide/voiceover/vo2735/9/mac):
//
//   - VO-Command-Return on a selectable item (an option, row, grid cell or
//     tree item of a list box, grid, tree grid or tree, or an item Chromium
//     gives a selected state; a plain list item or cell does nothing) starts multiple selection
//     there and selects the item: "this action temporarily turns cursor
//     tracking off" (voCursor.untracked, as VO-Shift-Fn-F3's). Pressed again
//     on any item of that container it toggles the item ("Deselect an item:
//     Press VO-Command-Return").
//   - VO-Command-F4, while it is on, deselects every selected item of the
//     container "except the one in the VoiceOver cursor". Off it, the key
//     does nothing (VO-Fn-Command-F4, with Fn, is "Move the keyboard focus to
//     the VoiceOver cursor", unchanged).
//   - Escape or Fn-Tab (the key going on to the page, as VoiceOver doesn't
//     take it), VO-Shift-Up out of the container, the cursor leaving it any
//     other way, or a new document stop it: "this action turns cursor
//     tracking on", back to what it was before it started.
//
// How the selection reaches the page: Chromium's Cocoa bridge
// (ui/accessibility/platform/ax_platform_node_cocoa.mm, read on its main
// branch; content/browser/accessibility/browser_accessibility_cocoa.mm is
// gone, folded into it) has accessibilitySelected and
// accessibilitySelectedRows as getters only (the rows are those whose
// accessibilitySelected, kSelected, is true); its setters are
// setAccessibilityValue (kSetValue, kSetSelection only for a tab),
// setAccessibilityFocused and the selected text and its range
// (accessibilitySetValue:forAttribute: handles nothing else). No
// setAccessibilitySelected, no settable NSAccessibilitySelectedAttribute,
// NSAccessibilitySelectedRowsAttribute or selected children: nothing maps to
// ax::mojom::Action::kSetSelection for an option or row. So VoiceOver's
// selection in Chrome can only come from the page's own pointer handling,
// and the simulation Command-clicks (Meta) the item's centre with real
// pointer events (voMouseClick with a modifier), which toggles an option of
// a <select multiple> and of an ARIA list box following the platform's
// convention. Verified in the source: high confidence that Chrome exposes no
// settable selection; medium that VoiceOver then falls back to a
// Command-click (Apple doesn't say how it selects).
//
// Speech: VoiceOver says nothing of its own for any of it (Apple prints no
// words; low confidence): the selection change of the item is heard as any
// change is (focus speech, which says a focused item of a multi-selectable
// list box or tree again in full; the changes under the cursor, which say
// nothing for it, as Chromium posts no notification for aria-selected), and
// the tracking change is silent, unlike VO-Shift-Fn-F3's "Cursor tracking off".
// NVDA never hears the VO keys, only the page's resulting change through its
// own rules, as after VO-Return.

// voMultiItemRoles are the items VO-Command-Return selects: options, list
// items, rows, grid cells, cells and tree items (voMultiSelectable narrows them), with the
// role names voSelectRoles uses.
var voMultiItemRoles = map[string]bool{
	"option": true, "MenuListOption": true, "listitem": true, "treeitem": true,
	"row": true, "gridcell": true, "cell": true,
}

// voMultiContainers are the lists and tables multiple selection is in, with
// the words the results name them by.
var voMultiContainers = map[string]string{
	"listbox": "list box", "list": "list", "grid": "grid", "table": "table",
	"treegrid": "tree grid", "tree": "tree",
}

// voMultiItem is the item of a list or table that t's element el is (or is
// in), and that list or table; -1, -1 for none.
func voMultiItem(t *voTree, el int) (item, container int) {
	item = -1
	for p := el; p >= 0; p = t.nodes[p].parent {
		role := t.nodes[p].role
		if item < 0 && voMultiItemRoles[role] {
			item = p
			continue
		}
		if _, ok := voMultiContainers[role]; ok && item >= 0 {
			return item, p
		}
	}
	return -1, -1
}

// voMultiSelectable reports whether item it of container c can hold a
// selection: any item of a list box, grid, tree grid or tree, or one Chromium
// gives a selected state (a plain list's item or table's cell has none, and
// a Command-click on it could open a link instead).
func voMultiSelectable(t *voTree, it, c int) bool {
	switch t.nodes[c].role {
	case "listbox", "grid", "treegrid", "tree":
		return true
	}
	return t.nodes[it].selectable
}

// voWithin reports whether node n is inside node c (not c itself).
func voWithin(t *voTree, n, c int) bool {
	for p := t.nodes[n].parent; p >= 0; p = t.nodes[p].parent {
		if p == c {
			return true
		}
	}
	return false
}

// voStartMultiSelect turns multiple selection on in cur, in the list or
// table with accessibility node id container: cursor tracking off, what it
// was kept.
func voStartMultiSelect(cur *voCursor, container string) {
	if cur.multi == "" {
		cur.multiUntracked = cur.untracked
	}
	cur.multi, cur.untracked = container, true
}

// voStopMultiSelect turns cur's multiple selection off, cursor tracking back
// to what it was before; it reports whether it was on.
func voStopMultiSelect(cur *voCursor) bool {
	if cur.multi == "" {
		return false
	}
	cur.multi, cur.untracked = "", cur.multiUntracked
	return true
}

// voMultiSelecting reports whether multiple selection is on in a's tab.
func voMultiSelecting(a *announcer) bool {
	if a.vo == nil || a.page == nil {
		return false
	}
	cur := a.vo.cursors[a.page]
	return cur != nil && cur.multi != ""
}

// voMultiStopKey reports whether k, not a VO key, stops multiple selection:
// Escape or Fn-Tab.
func voMultiStopKey(k key) bool {
	mods := k.ctrl || k.alt || k.meta || k.cmd || k.nvda || k.vo
	return (k.base == "Escape" && !mods && !k.shift && !k.fn) || (k.fn && k.base == "Tab" && !mods)
}

// voMultiSelectLeft stops multiple selection in a's tab once the VoiceOver
// cursor is no longer inside its list or table (after any VO key: VO-Shift-Up
// out of it, a move or jump elsewhere), and reports what to add to the key's
// result, "" when it goes on.
func voMultiSelectLeft(a *announcer) string {
	if a.vo == nil || a.page == nil {
		return ""
	}
	cur := a.vo.cursors[a.page]
	if cur == nil {
		return ""
	}
	t := cur.keyTree  // read by the key's own cursor command
	cur.keyTree = nil // dropped even when the mode is off
	if cur.multi == "" {
		return ""
	}
	if t == nil {
		var err error
		if t, err = buildVoTree(a); err != nil {
			return ""
		}
	}
	c, okC := t.byID[cur.multi]
	n, okN := t.byID[cur.item]
	if okC && okN && cur.item != "" && voWithin(t, n, c) {
		return ""
	}
	voStopMultiSelect(cur)
	return " The VoiceOver cursor left the list or table, so VoiceOver stopped multiple selection: cursor tracking is back as it was before it started (it says nothing)."
}

// voCommandClickModifiers are the keys held for VoiceOver's Command-click:
// Meta on macOS. Elsewhere Control too, as the host's Chromium toggles a
// <select multiple> option on Control-click where Chrome on macOS does on
// Command-click (the page still sees metaKey, as on a Mac).
func voCommandClickModifiers() []string {
	if runtime.GOOS == "darwin" {
		return []string{"Meta"}
	}
	return []string{"Meta", "Control"}
}

// voMultiSelectKey handles VO-Command-Return and VO-Command-F4 (multiple
// selection) with item the cursor's item and el its element (-1 for none),
// and reports whether k was one of them.
func voMultiSelectKey(a *announcer, t *voTree, k key, item, el int, cur *voCursor) (*string, bool, error) {
	msg := func(s string) (*string, bool, error) { return &s, true, nil }
	cmdOnly := (k.cmd || k.meta) && !k.shift && !k.ctrl && !k.alt && !k.fn && !k.nvda
	if !cmdOnly {
		return nil, false, nil
	}
	switch k.base {
	case "Enter", "Return":
		it, c := -1, -1
		if el >= 0 {
			it, c = voMultiItem(t, el)
		}
		if it >= 0 && !voMultiSelectable(t, it, c) {
			it = -1
		}
		if it < 0 {
			return msg("The item under the VoiceOver cursor isn't a selectable item of a list or table (an option, row, grid cell or tree item of a list box, grid or tree, or a list item or cell with a selected state; a click on a plain list item or cell could follow a link): VoiceOver didn't start multiple selection, and nothing was selected. " + voHandled)
		}
		what := voMultiContainers[t.nodes[c].role]
		started := cur.multi != t.nodes[c].id
		if started {
			voStopMultiSelect(cur) // another list's, should the cursor have jumped
			voStartMultiSelect(cur, t.nodes[c].id)
		}
		clicked, err := voMouseClick(a, t, it, 1, voCommandClickModifiers()...)
		if err != nil {
			return nil, true, err
		}
		if !clicked {
			return msg(fmt.Sprintf("The item under the VoiceOver cursor has no place on the screen: VoiceOver couldn't select it. Multiple selection is on in the %s (cursor tracking off) until Escape, Fn+Tab or the cursor leaving it. %s", what, voHandled))
		}
		state := "toggled its selection"
		if fe := voElement(a, t, it); fe != nil && fe.Selected != nil {
			state = "it is now deselected"
			if *fe.Selected {
				state = "it is now selected"
			}
		}
		var b strings.Builder
		if started {
			fmt.Fprintf(&b, "VoiceOver started multiple selection in the %s, turning cursor tracking off, and ", what)
		} else {
			b.WriteString("VoiceOver ")
		}
		fmt.Fprintf(&b, "Command-clicked the item under the VoiceOver cursor (real pointer events at its centre; %s). VO+Command+Return on another item of the %s toggles it too, VO+Command+F4 deselects all but the cursor's; Escape, Fn+Tab, VO+Shift+ArrowUp out of it or the cursor leaving it stop, turning tracking back on. It says nothing itself: the page's selection change is heard as any change. %s", state, what, voHandled)
		return msg(b.String())
	case "F4":
		if cur.multi == "" {
			return msg("VoiceOver isn't selecting multiple items (VO+Command+Return starts it in a list or table): VO+Command+F4 deselected nothing. " + voHandled)
		}
		c, ok := t.byID[cur.multi]
		if !ok {
			voStopMultiSelect(cur)
			return msg("The list or table VoiceOver was selecting in is gone: multiple selection stopped, cursor tracking back as it was, and nothing was deselected. " + voHandled)
		}
		keep := -1
		if el >= 0 {
			keep, _ = voMultiItem(t, el)
		}
		var others []int
		var walk func(int)
		walk = func(n int) {
			nd := t.nodes[n]
			if voMultiItemRoles[nd.role] {
				if n == keep || (keep >= 0 && voWithin(t, keep, n)) {
					return // the cursor's item, and the row it is in
				}
				if nd.selected {
					others = append(others, n)
					return
				}
			}
			for _, ch := range nd.children {
				walk(ch)
			}
		}
		walk(c)
		if len(others) == 0 {
			return msg("No other item of the " + voMultiContainers[t.nodes[c].role] + " is selected: VoiceOver deselected nothing. " + voHandled)
		}
		done := 0
		for _, n := range others {
			clicked, err := voMouseClick(a, t, n, 1, voCommandClickModifiers()...)
			if err != nil {
				return nil, true, err
			}
			if clicked {
				done++
			}
		}
		missed := ""
		if done < len(others) {
			missed = fmt.Sprintf("; %d had no place on the screen and stayed selected", len(others)-done)
		}
		return msg(fmt.Sprintf("VoiceOver deselected all items of the %s except the one in the VoiceOver cursor (it Command-clicked the %d other selected%s). Multiple selection goes on. It says nothing itself: the page's selection change is heard as any change. %s", voMultiContainers[t.nodes[c].role], done, missed, voHandled))
	}
	return nil, false, nil
}
