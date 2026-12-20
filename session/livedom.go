package session

import (
	"slices"
	"strings"
	"unicode/utf16"
)

// The rules both screen readers' live regions share, over a batch (see
// livebatch.go): pure functions of the batch, each a port of announcerJS's
// helper of the same name, to match it exactly. A node the batch doesn't
// hold is unknown: it is in no region, is hidden, and has no text.

// liveTextMax is how many UTF-16 code units of a live announcement are kept
// (announcerJS's TEXT_MAX).
const liveTextMax = 1024

// liveSkip are the elements whose content is never read (announcerJS's SKIP).
var liveSkip = map[string]bool{"SCRIPT": true, "STYLE": true, "TEMPLATE": true, "NOSCRIPT": true}

// liveRegion is a live region: its root element and its politeness
// ("assertive", "polite" or "off").
type liveRegion struct {
	Root       int
	Politeness string
}

// liveElementOf is node id's element: id itself for an element, its parent
// for a text node (elOf), 0 for none.
func liveElementOf(b liveBatch, id int) int {
	n, ok := b.Nodes[id]
	switch {
	case !ok:
		return 0
	case n.Type == 1:
		return id
	default:
		return n.Parent
	}
}

// liveAttr is element id's attribute name, and whether it has it.
func liveAttr(b liveBatch, id int, name string) (string, bool) {
	v, ok := b.Nodes[id].Attrs[name]
	return v, ok
}

// liveToken is element id's attribute name trimmed and lower-cased, "" when
// it hasn't one.
func liveToken(b liveBatch, id int, name string) string {
	v, _ := liveAttr(b, id, name)
	return strings.ToLower(jsTrim(v))
}

// liveRoleOf is element id's role: the first token of its role attribute,
// lower-cased; an <output> without one is a status, as Chromium maps it, so
// a polite, atomic live region (roleOf).
func liveRoleOf(b liveBatch, id int) string {
	f := strings.FieldsFunc(liveToken(b, id, "role"), jsSpace)
	if len(f) == 0 {
		if b.Nodes[id].Tag == "OUTPUT" {
			return "status"
		}
		return ""
	}
	return f[0]
}

// liveRegionOf is the live region node id is in: the nearest element (its
// own, or an ancestor) with a valid aria-live, else a live role; an explicit
// aria-live wins over the role's default (regionOf).
func liveRegionOf(b liveBatch, id int) (liveRegion, bool) {
	for el := liveElementOf(b, id); el != 0; el = b.Nodes[el].Parent {
		switch live := liveToken(b, el, "aria-live"); live {
		case "assertive", "polite", "off":
			return liveRegion{Root: el, Politeness: live}, true
		}
		switch liveRoleOf(b, el) {
		case "alert":
			return liveRegion{Root: el, Politeness: "assertive"}, true
		case "status", "log":
			return liveRegion{Root: el, Politeness: "polite"}, true
		}
	}
	return liveRegion{}, false
}

// liveRelevant is what aria-relevant covers for a change at node id in
// region r: the nearest aria-relevant up to the region's root ("all" being
// additions, removals and text), by default additions and text
// (relevantOf).
func liveRelevant(b liveBatch, id int, r liveRegion) map[string]bool {
	for el := liveElementOf(b, id); el != 0; el = b.Nodes[el].Parent {
		if v := liveToken(b, el, "aria-relevant"); v != "" {
			out := map[string]bool{}
			for _, t := range strings.FieldsFunc(v, jsSpace) {
				out[t] = true
			}
			if out["all"] {
				return map[string]bool{"additions": true, "removals": true, "text": true}
			}
			return out
		}
		if el == r.Root {
			break
		}
	}
	return map[string]bool{"additions": true, "text": true}
}

// liveBusy reports whether node id is under aria-busy="true", on its element
// or an ancestor (busy).
func liveBusy(b liveBatch, id int) bool {
	for el := liveElementOf(b, id); el != 0; el = b.Nodes[el].Parent {
		if v, ok := liveAttr(b, el, "aria-busy"); ok && strings.EqualFold(v, "true") {
			return true
		}
	}
	return false
}

// liveHidden reports whether node id isn't rendered or is left out of the
// accessibility tree: detached, under aria-hidden="true" or hidden, or not
// rendered (checkVisibility) (hidden).
func liveHidden(b liveBatch, id int) bool {
	el := liveElementOf(b, id)
	if el == 0 || !b.Nodes[el].Connected {
		return true
	}
	for x := el; x != 0; x = b.Nodes[x].Parent {
		if v, ok := liveAttr(b, x, "aria-hidden"); ok && strings.EqualFold(v, "true") {
			return true
		}
		if _, ok := liveAttr(b, x, "hidden"); ok {
			return true
		}
	}
	return !b.Nodes[el].Visible
}

// liveTextOf is node id's rendered text as a screen reader reads it, hidden
// parts left out, raw: a block's text set off by spaces, a <br> a space, an
// image its alt text (textOf). css=false reads it as if unstyled, as a
// detached node always is.
func liveTextOf(b liveBatch, id int, css bool) string {
	var out strings.Builder
	var walk func(id int)
	walk = func(id int) {
		n, ok := b.Nodes[id]
		if !ok {
			return
		}
		styled := css && n.Connected
		if n.Type == 3 {
			if p, ok := b.Nodes[n.Parent]; !(styled && n.Parent != 0 && ok && p.Visibility == "hidden") {
				out.WriteString(n.Data)
			}
			return
		}
		if n.Type != 1 || liveSkip[n.Tag] {
			return
		}
		if v, _ := liveAttr(b, id, "aria-hidden"); strings.ToLower(v) == "true" {
			return
		}
		if _, ok := liveAttr(b, id, "hidden"); ok {
			return
		}
		display := "inline"
		if styled {
			display = n.Display
		}
		switch {
		case display == "none":
			return
		case n.Tag == "BR":
			out.WriteString(" ")
			return
		case n.Tag == "IMG":
			alt, _ := liveAttr(b, id, "alt")
			out.WriteString(" " + alt + " ")
			return
		}
		block := !strings.HasPrefix(display, "inline") && display != "contents"
		if block {
			out.WriteString(" ")
		}
		for _, c := range n.Children {
			walk(c)
		}
		if block {
			out.WriteString(" ")
		}
	}
	walk(id)
	return out.String()
}

// liveNorm collapses s's white space to single spaces and trims it, as
// JavaScript's \s and trim() see white space (norm).
func liveNorm(s string) string {
	return strings.Join(strings.FieldsFunc(s, jsSpace), " ")
}

// liveCap keeps the first liveTextMax UTF-16 code units of s, and an
// ellipsis when it cuts, without splitting a character (cap).
func liveCap(s string) string {
	units := 0
	for i, r := range s {
		units += liveUnits(r)
		if units > liveTextMax {
			return s[:i] + "…"
		}
	}
	return s
}

// liveUnits is r's length in UTF-16 code units, as JavaScript counts it.
func liveUnits(r rune) int {
	if w := utf16.RuneLen(r); w > 0 {
		return w
	}
	return 1
}

// jsSpace reports whether r is white space to JavaScript's \s and trim():
// Unicode's space separators, the line terminators, tab, vertical tab, form
// feed and the byte order mark.
func jsSpace(r rune) bool {
	switch r {
	case '\t', '\n', '\v', '\f', '\r', ' ', 0xa0, 0x1680, 0x2028, 0x2029, 0x202f, 0x205f, 0x3000, 0xfeff:
		return true
	}
	return r >= 0x2000 && r <= 0x200a
}

// jsTrim is strings.TrimFunc with JavaScript's white space.
func jsTrim(s string) string {
	return strings.TrimFunc(s, jsSpace)
}

// liveUndo is what a batch's records changed, to read the state before it:
// each text node's data and each element's attribute before its first
// change, and each node's childList records in order; and the nodes it
// revealed (liveReveal), not rendered before it.
type liveUndo struct {
	data     map[int]*string
	attrs    map[int]map[string]*string
	lists    map[int][]liveRecord
	revealed map[int]bool
}

// liveUndoOf indexes b's records for reading the state before them.
func liveUndoOf(b liveBatch) liveUndo {
	u := liveUndo{data: map[int]*string{}, attrs: map[int]map[string]*string{}, lists: map[int][]liveRecord{}, revealed: map[int]bool{}}
	for _, r := range b.Records {
		switch r.Type {
		case liveReveal:
			u.revealed[r.Target] = true
		case "characterData":
			if _, ok := u.data[r.Target]; !ok {
				u.data[r.Target] = r.Old
			}
		case "attributes":
			a := u.attrs[r.Target]
			if a == nil {
				a = map[string]*string{}
				u.attrs[r.Target] = a
			}
			if _, ok := a[r.Attr]; !ok {
				a[r.Attr] = r.Old
			}
		case "childList":
			u.lists[r.Target] = append(u.lists[r.Target], r)
		}
	}
	return u
}

// liveChildrenBefore are node id's child nodes before the batch: its
// children now with the batch's childList records on it undone, last first
// (a removed node goes back after its previous sibling, else before its next
// one, else at the start).
func liveChildrenBefore(b liveBatch, u liveUndo, id int) []int {
	out := append([]int(nil), b.Nodes[id].Children...)
	recs := u.lists[id]
	for i := len(recs) - 1; i >= 0; i-- {
		r := recs[i]
		for _, a := range r.Added {
			if j := slices.Index(out, a); j >= 0 {
				out = slices.Delete(out, j, j+1)
			}
		}
		at := 0
		if r.Prev != 0 {
			at = slices.Index(out, r.Prev) + 1
			if at == 0 {
				at = len(out)
				if r.Next != 0 {
					if k := slices.Index(out, r.Next); k >= 0 {
						at = k
					}
				}
			}
		}
		out = slices.Insert(out, at, r.Removed...)
	}
	return out
}

// liveDataBefore is text node id's data before the batch.
func liveDataBefore(b liveBatch, u liveUndo, id int) string {
	if old, ok := u.data[id]; ok {
		if old == nil {
			return ""
		}
		return *old
	}
	return b.Nodes[id].Data
}

// liveAttrBefore is element id's attribute name before the batch, and
// whether it had it.
func liveAttrBefore(b liveBatch, u liveUndo, id int, name string) (string, bool) {
	if old, ok := u.attrs[id][name]; ok {
		if old == nil {
			return "", false
		}
		return *old, true
	}
	return liveAttr(b, id, name)
}

// liveAdded is the set of nodes the batch's records added.
func liveAdded(b liveBatch) map[int]bool {
	out := map[int]bool{}
	for _, r := range b.Records {
		for _, a := range r.Added {
			out[a] = true
		}
	}
	return out
}

// liveInsideAdded reports whether node id, or an ancestor, was added by the
// batch (insideAdded).
func liveInsideAdded(b liveBatch, added map[int]bool, id int) bool {
	for x := id; x != 0; x = b.Nodes[x].Parent {
		if added[x] {
			return true
		}
	}
	return false
}

// liveRegionsIn are the live region roots at node id (liveRegionOf's, with
// aria-live="off" ones too): itself when it is one, then the ones inside it,
// in document order.
func liveRegionsIn(b liveBatch, id int) []int {
	n, ok := b.Nodes[id]
	if !ok || n.Type != 1 {
		return nil
	}
	var out []int
	var walk func(id int)
	walk = func(id int) {
		if b.Nodes[id].Type != 1 {
			return
		}
		if r, ok := liveRegionOf(b, id); ok && r.Root == id {
			out = append(out, id)
		}
		for _, c := range b.Nodes[id].Children {
			walk(c)
		}
	}
	walk(id)
	return out
}

// liveAlertsIn are the alerts at node id: itself when it is one, then the
// ones inside it, in document order (alertsIn, for an attached node).
func liveAlertsIn(b liveBatch, id int) []int {
	n, ok := b.Nodes[id]
	if !ok || n.Type != 1 {
		return nil
	}
	var out []int
	var walk func(id int)
	walk = func(id int) {
		if b.Nodes[id].Type != 1 {
			return
		}
		if liveRoleOf(b, id) == "alert" {
			out = append(out, id)
		}
		for _, c := range b.Nodes[id].Children {
			walk(c)
		}
	}
	walk(id)
	return out
}
