package session

import (
	"maps"
	"slices"
	"strings"

	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// NVDA's live regions, as its in-process live region support (nvdaHelper's
// ia2LiveRegions) hears Chromium on Windows, worked out from a batch.
//
// Chromium fires IA2_EVENT_TEXT_INSERTED on each object whose hypertext
// changed (its text, each child object one embedded character), for the
// range it guesses changed (ComputeHypertextRemovedAndInserted): from the
// first difference to the last, widened to whole runs of text, as the text
// isn't editable; an embedded object is the same only when it is the same
// object, so a remounted element is new even with the same text, while text
// set to what it was is no change at all. NVDA speaks it when the object's
// region (container-live) is polite or assertive, its root isn't aria-busy
// (container-busy, the root's alone) and the object isn't editable: the
// inserted text itself when the root's aria-relevant has "text" (or is unset
// or "all"), the inserted objects' text when it has "additions"; or, when
// the object is aria-atomic (its own aria-atomic, or the role's) or the root
// is and the object has an atomic ancestor, that ancestor's whole text
// instead (findAriaAtomic). Removals are never spoken. An aria-label or
// aria-description change speaks the new name or description
// (EVENT_OBJECT_NAMECHANGE, DESCRIPTIONCHANGE) when "text" is relevant, once
// per element, by its value before the batch and now; an object whose
// aria-label changed so has no text events at all, as Chromium leaves them
// out when its name changed and doesn't come from contents (the name change
// alone speaks it). Busy
// ending says nothing. Content rendered by a class or style change, a popover
// or a <details> (a reveal record, liveReveal) is to Chromium shown as by a
// hidden removal: inserted into its parent's hypertext. Inserted alerts are
// NVDA's event_alert (sayAlertNVDA), apart from all this.

// liveSpoken is one thing a live region change speaks: its text, normalised
// and capped, and the region's politeness.
type liveSpoken struct {
	Politeness string `json:"politeness"`
	Text       string `json:"text"`
	// Lang is the region's nearest lang attribute, normalised (VoiceOver's
	// alone, for Detect Languages: liveLangOf), "" for none.
	Lang string `json:"-"`
}

// hyperChar is one character of an object's hypertext: a character, or a
// child object (its id, ch unused).
type hyperChar struct {
	ch  rune
	obj int
}

// liveSaid is what a batch makes the screen readers say, in order:
// VoiceOver's entries (voiceOverLiveSpoken, with the document's busy
// regions busy) and NVDA's (nvdaLiveSpoken) matched up, so an entry both say
// alike is one item for both (liveMerge); and the document's busy regions
// after it. voPoliteness is, item for item, the politeness of VoiceOver's
// region for an item VoiceOver says, "" for NVDA's alone. With VoiceOver's
// "Enable Web Announcements" off (voAnnounces false) VoiceOver says none of
// it, NVDA's entries alone, in the same order; the busy regions are kept
// as with it on. voSilenced, when not nil, reports whether VoiceOver's
// "Toggle announcements for web region" silenced the region with that root
// (voweb.go): VoiceOver leaves out that region's entries alone, NVDA's
// staying as they are.
//
// seen is the text VoiceOver remembers for each atomic region of the
// document, by its root (voSeenText), from its batches before; liveSaid
// returns it as the batch leaves it, seen itself unchanged. VoiceOver leaves
// out a change to an atomic region whose whole text is the text remembered
// for it, NVDA's share of the item staying. A region's text is remembered
// whenever VoiceOver gets it non-empty, spoken or left out as a repeat, and
// when the region is inserted (or revealed) already filled; clearing it
// leaves it remembered. It is remembered with web announcements off or the
// region silenced too, as VoiceOver still reads the region (not measured).
func liveSaid(b liveBatch, busy []int, seen map[int]string, voAnnounces bool, voSilenced func(root int) bool) (said []preset.Announcement, voPoliteness []string, _ []int, _ map[int]string) {
	vo, srcs, filled, busy := voiceOverLiveRegions(b, busy)
	seen = maps.Clone(seen)
	if seen == nil {
		seen = map[int]string{}
	}
	for root := range seen { // a region removed in this batch is gone
		if n, ok := b.Nodes[root]; ok && !n.Connected {
			delete(seen, root)
		}
	}
	kept := vo[:0:0]
	for i, v := range vo {
		src := srcs[i]
		if src.text != "" {
			repeat := src.repeat && seen[src.root] == src.text
			seen[src.root] = src.text
			if repeat {
				continue
			}
		}
		if !voAnnounces || (voSilenced != nil && voSilenced(src.root)) {
			continue
		}
		kept = append(kept, v)
	}
	for _, f := range filled {
		seen[f.root] = f.text
	}
	said, voPoliteness = liveMergeVO(kept, nvdaLiveSpoken(b))
	return said, voPoliteness, busy, seen
}

// liveMerge puts VoiceOver's entries vo and NVDA's nv in one order: each of
// VoiceOver's, matched with the next of NVDA's with the same text (one item
// for both, NVDA's before it, unmatched, first), else VoiceOver's alone;
// then NVDA's left.
func liveMerge(vo, nv []liveSpoken) []preset.Announcement {
	out, _ := liveMergeVO(vo, nv)
	return out
}

// liveMergeVO is liveMerge, with VoiceOver's politeness for each item
// (VoiceOver's entry's, "" for NVDA's alone).
func liveMergeVO(vo, nv []liveSpoken) ([]preset.Announcement, []string) {
	var out []preset.Announcement
	var polite []string
	j := 0
	for _, v := range vo {
		k := j
		for k < len(nv) && nv[k].Text != v.Text {
			k++
		}
		if k == len(nv) {
			out, polite = append(out, preset.Announcement{Text: v.Text, VoiceOver: true, VoiceOverLang: v.Lang}), append(polite, v.Politeness)
			continue
		}
		for ; j < k; j++ {
			out, polite = append(out, preset.Announcement{Text: nv[j].Text, NVDA: true}), append(polite, "")
		}
		out, polite = append(out, preset.Announcement{Text: v.Text, VoiceOver: true, NVDA: true, VoiceOverLang: v.Lang}), append(polite, v.Politeness)
		j = k + 1
	}
	for ; j < len(nv); j++ {
		out, polite = append(out, preset.Announcement{Text: nv[j].Text, NVDA: true}), append(polite, "")
	}
	return out, polite
}

// nvdaLiveSpoken is what NVDA speaks for batch b's live region changes.
func nvdaLiveSpoken(b liveBatch) []liveSpoken {
	u := liveUndoOf(b)
	added := map[int]bool{}
	for _, id := range b.Added {
		added[id] = true
	}
	var out []liveSpoken
	say := func(politeness, raw string) {
		if text := liveNorm(raw); text != "" {
			out = append(out, liveSpoken{Politeness: politeness, Text: liveCap(text)})
		}
	}
	// The objects whose hypertext may have changed, in the order first
	// changed: a childList record's target, a text node's or a shown or
	// hidden element's parent, a revealed node's (liveReveal) parent.
	var objs []int
	event := func(id int) {
		if n, ok := b.Nodes[id]; ok && id != 0 && n.Connected && !slices.Contains(objs, id) {
			objs = append(objs, id)
		}
	}
	var named []liveRecord
	for _, r := range b.Records {
		switch {
		case r.Type == "childList":
			if b.Nodes[r.Target].Type == 1 {
				event(r.Target)
			}
		case r.Type == "characterData":
			event(b.Nodes[r.Target].Parent)
		case r.Type == liveReveal || r.Attr == "hidden" || r.Attr == "aria-hidden":
			event(b.Nodes[r.Target].Parent)
		case r.Attr == "aria-label" || r.Attr == "aria-description":
			named = append(named, r)
		}
	}
	for _, obj := range objs {
		if nvdaLabelRenamed(b, u, nvdaTextObject(b, obj)) {
			continue // the name change speaks it (Chromium fires no text event)
		}
		s, ok := nvdaSpeakable(b, added, obj)
		if !ok || (!s.text && !s.additions) {
			continue
		}
		ins := liveInserted(nvdaHypertext(b, u, obj, true), nvdaHypertext(b, u, obj, false))
		if len(ins) == 0 {
			continue
		}
		if atomic := nvdaAtomic(b, obj, s.region.Root); atomic != 0 {
			say(s.region.Politeness, nvdaObjText(b, atomic))
			continue
		}
		var text strings.Builder
		for _, t := range ins {
			switch {
			case t.obj == 0:
				if s.text {
					text.WriteRune(t.ch)
				}
			case s.additions && !nvdaLiveOff(b, t.obj):
				text.WriteString(nvdaObjText(b, t.obj))
			}
		}
		say(s.region.Politeness, text.String())
	}
	type elAttr struct {
		el   int
		attr string
	}
	done := map[elAttr]bool{}
	for _, r := range named {
		el := r.Target
		changed := nvdaNameChanged(b, u, el, r.Attr)
		if r.Attr == "aria-label" {
			changed = nvdaLabelRenamed(b, u, el)
		}
		if done[elAttr{el, r.Attr}] || !changed {
			continue
		}
		done[elAttr{el, r.Attr}] = true
		now, _ := liveAttr(b, el, r.Attr)
		s, ok := nvdaSpeakable(b, added, el)
		if !ok || !s.text {
			continue
		}
		if atomic := nvdaAtomic(b, el, s.region.Root); atomic != 0 {
			say(s.region.Politeness, nvdaObjText(b, atomic))
		} else {
			say(s.region.Politeness, now)
		}
	}
	return out
}

// nvdaNameChanged reports whether batch b changed element el's attribute
// attr (aria-label or aria-description) in a way Chromium fires a name or
// description change for: its value now differs from its value before the
// batch (u) and isn't blank, and el isn't a generic div or span with no role,
// whose name Blink prohibits.
func nvdaNameChanged(b liveBatch, u liveUndo, el int, attr string) bool {
	now, _ := liveAttr(b, el, attr)
	was, _ := liveAttrBefore(b, u, el, attr)
	tag := b.Nodes[el].Tag
	return now != was && jsTrim(now) != "" && !(liveRoleOf(b, el) == "" && (tag == "DIV" || tag == "SPAN"))
}

// nvdaLabelName is element el's name and whether it comes from its
// aria-label, before the batch (old) or now; otherwise it is its contents.
func nvdaLabelName(b liveBatch, u liveUndo, el int, old bool) (string, bool) {
	label, _ := liveAttr(b, el, "aria-label")
	if old {
		label, _ = liveAttrBefore(b, u, el, "aria-label")
	}
	tag := b.Nodes[el].Tag
	if jsTrim(label) != "" && !(liveRoleOf(b, el) == "" && (tag == "DIV" || tag == "SPAN")) {
		return liveNorm(label), true
	}
	return liveNorm(nvdaContents(b, u, el, old)), false
}

// nvdaContents is element id's text with its children's, before the batch
// (old) or now.
func nvdaContents(b liveBatch, u liveUndo, id int, old bool) string {
	var s strings.Builder
	for _, t := range nvdaHypertext(b, u, id, old) {
		if t.obj == 0 {
			s.WriteRune(t.ch)
		} else {
			s.WriteString(nvdaContents(b, u, t.obj, old))
			s.WriteByte(' ')
		}
	}
	return s.String()
}

// nvdaLabelRenamed reports whether element el's name changed over the batch
// and now comes from its aria-label: Chromium then fires a name change and
// no text events (a name from contents keeps them).
func nvdaLabelRenamed(b liveBatch, u liveUndo, el int) bool {
	now, fromLabel := nvdaLabelName(b, u, el, false)
	was, _ := nvdaLabelName(b, u, el, true)
	return fromLabel && now != was
}

// nvdaTextObject is the object Chromium puts the text of element obj in: the
// nearest of obj and its ancestors that isn't a roleless inline element,
// which Blink ignores.
func nvdaTextObject(b liveBatch, obj int) int {
	for obj != 0 {
		n := b.Nodes[obj]
		if liveRoleOf(b, obj) != "" || nvdaDisplay(b, obj) != "inline" || nvdaNotInlineBox[n.Tag] {
			break
		}
		if _, ok := b.Nodes[n.Parent]; !ok || n.Parent == 0 {
			break
		}
		obj = n.Parent
	}
	return obj
}

// nvdaLive is what NVDA's live region support makes of an object: its
// region, and whether the region's aria-relevant (its root's) covers text
// and additions.
type nvdaLive struct {
	region          liveRegion
	text, additions bool
}

// nvdaSpeakable is what NVDA hears changes to object obj as, false when it
// hears nothing: obj added by the batch, hidden, editable or a text field,
// in no region, an "off" one or one whose root is aria-busy.
func nvdaSpeakable(b liveBatch, added map[int]bool, obj int) (nvdaLive, bool) {
	n := b.Nodes[obj]
	if liveInsideAdded(b, added, obj) || liveHidden(b, obj) || n.Editable || n.Tag == "INPUT" || n.Tag == "TEXTAREA" {
		return nvdaLive{}, false
	}
	r, ok := liveRegionOf(b, obj)
	if !ok || r.Politeness == "off" || liveToken(b, r.Root, "aria-busy") == "true" {
		return nvdaLive{}, false
	}
	rel := liveToken(b, r.Root, "aria-relevant")
	all := rel == "" || rel == "all"
	return nvdaLive{region: r, text: all || strings.Contains(rel, "text"), additions: all || strings.Contains(rel, "additions")}, true
}

// nvdaOwnAtomic reports whether element id is atomic to Chromium: its
// aria-atomic, any value but "false" (Blink's AriaBooleanAttribute), else
// its role's (alert, status).
func nvdaOwnAtomic(b liveBatch, id int) bool {
	if a := liveToken(b, id, "aria-atomic"); a != "" && a != "undefined" {
		return a != "false"
	}
	r := liveRoleOf(b, id)
	return r == "alert" || r == "status"
}

// nvdaAtomic is the element NVDA speaks whole for a change to object obj in
// the region rooted at root, 0 for none (findAriaAtomic): obj when it is
// atomic; when the root is, obj's nearest atomic ancestor.
func nvdaAtomic(b liveBatch, obj, root int) int {
	rootAtomic := nvdaOwnAtomic(b, root)
	for el := obj; el != 0; el = b.Nodes[el].Parent {
		if nvdaOwnAtomic(b, el) {
			return el
		}
		if !rootAtomic || el == root {
			return 0
		}
	}
	return 0
}

// nvdaLiveOff reports whether element id has aria-live="off", which Chromium
// gives NVDA as live:off, leaving it out of its parent's text.
func nvdaLiveOff(b liveBatch, id int) bool {
	return liveToken(b, id, "aria-live") == "off"
}

// nvdaNameOf is element id's name and description, for an object with no
// text: its aria-label, an image's alt or its title, and its
// aria-description.
func nvdaNameOf(b liveBatch, id int) string {
	name, _ := liveAttr(b, id, "aria-label")
	if name == "" && b.Nodes[id].Tag == "IMG" {
		name, _ = liveAttr(b, id, "alt")
	}
	if name == "" {
		name, _ = liveAttr(b, id, "title")
	}
	desc, _ := liveAttr(b, id, "aria-description")
	var parts []string
	for _, s := range []string{name, desc} {
		if jsTrim(s) != "" {
			parts = append(parts, s)
		}
	}
	return strings.Join(parts, " ")
}

// nvdaObjText is nvdaHelper's getTextFromIAccessible for element id: its
// text, each child object read by its own (an aria-live="off" one left
// out), and a space; with none, its name and description.
func nvdaObjText(b liveBatch, id int) string {
	var s strings.Builder
	got := false
	for _, t := range nvdaHypertext(b, liveUndo{}, id, false) {
		if t.obj == 0 {
			s.WriteRune(t.ch)
			if !jsSpace(t.ch) {
				got = true
			}
			continue
		}
		if nvdaLiveOff(b, t.obj) {
			continue
		}
		if x := nvdaObjText(b, t.obj); x != "" {
			s.WriteString(x)
			got = true
		}
	}
	if !got {
		return nvdaNameOf(b, id)
	}
	return s.String() + " "
}

// nvdaHypertext is object obj's hypertext as Chromium gives it, before the
// batch (old) or now: its child text's characters and an embedded object
// for each child element; hidden children (before the batch, a node it
// revealed too), text in a visibility:hidden element, and white space alone
// that Blink keeps out of the tree (nvdaSpaceDropped), left out; white space
// (not a no-break or thin space) collapsed as laid out.
func nvdaHypertext(b liveBatch, u liveUndo, obj int, old bool) []hyperChar {
	kids := b.Nodes[obj].Children
	if old {
		kids = liveChildrenBefore(b, u, obj)
	}
	var out []hyperChar
	for i, c := range kids {
		n, ok := b.Nodes[c]
		if !ok {
			continue
		}
		if old && u.revealed[c] {
			continue // not rendered before the batch
		}
		switch n.Type {
		case 3:
			if p, ok := b.Nodes[n.Parent]; n.Connected && n.Parent != 0 && ok && p.Visibility == "hidden" {
				continue
			}
			data := n.Data
			if old {
				data = liveDataBefore(b, u, c)
			}
			if nvdaCollapsible(data) && nvdaSpaceDropped(b, u, kids, i, old) {
				continue
			}
			for _, r := range data {
				out = append(out, hyperChar{ch: r})
			}
		case 1:
			if liveSkip[n.Tag] || nvdaHiddenChild(b, u, c, old) {
				continue
			}
			if n.Tag == "BR" {
				out = append(out, hyperChar{ch: '\n'})
			} else {
				out = append(out, hyperChar{obj: c})
			}
		}
	}
	var ht []hyperChar
	for _, t := range out {
		space := t.obj == 0 && strings.ContainsRune(" \t\n\r\f", t.ch)
		if space && (len(ht) == 0 || ht[len(ht)-1] == hyperChar{ch: ' '}) {
			continue
		}
		if space {
			t = hyperChar{ch: ' '}
		}
		ht = append(ht, t)
	}
	if len(ht) > 0 && ht[len(ht)-1] == (hyperChar{ch: ' '}) {
		ht = ht[:len(ht)-1]
	}
	return ht
}

// nvdaSpaceChars are the white space characters layout collapses.
const nvdaSpaceChars = " \t\n\r\f"

// nvdaCollapsible reports whether text s is white space alone, all of it
// collapsible.
func nvdaCollapsible(s string) bool {
	return s != "" && strings.Trim(s, nvdaSpaceChars) == ""
}

// nvdaBlockTags are the elements whose default display (with no computed
// style, as a detached one has none) isn't inline.
var nvdaBlockTags = map[string]bool{
	"ADDRESS": true, "ARTICLE": true, "ASIDE": true, "BLOCKQUOTE": true, "BODY": true, "CAPTION": true,
	"CENTER": true, "COL": true, "COLGROUP": true, "DD": true, "DETAILS": true, "DIALOG": true, "DIR": true,
	"DIV": true, "DL": true, "DT": true, "FIELDSET": true, "FIGCAPTION": true, "FIGURE": true, "FOOTER": true,
	"FORM": true, "H1": true, "H2": true, "H3": true, "H4": true, "H5": true, "H6": true, "HEADER": true,
	"HGROUP": true, "HR": true, "HTML": true, "LEGEND": true, "LI": true, "LISTING": true, "MAIN": true,
	"MENU": true, "NAV": true, "OL": true, "OPTGROUP": true, "OPTION": true, "P": true, "PRE": true,
	"SEARCH": true, "SECTION": true, "SUMMARY": true, "TABLE": true, "TBODY": true, "TD": true, "TFOOT": true,
	"TH": true, "THEAD": true, "TR": true, "UL": true, "XMP": true,
}

// nvdaNotInlineBox are the elements that, displayed inline, are still laid
// out as a box of their own (replaced elements and form controls), not as
// a LayoutInline.
var nvdaNotInlineBox = map[string]bool{
	"BUTTON": true, "CANVAS": true, "EMBED": true, "IFRAME": true, "INPUT": true,
	"METER": true, "OBJECT": true, "PROGRESS": true, "SELECT": true, "svg": true,
	"TEXTAREA": true,
}

// nvdaSpaceDropped reports whether kids[i], a text node of collapsible
// white space alone among its parent's child nodes (before the batch, or
// now), is left out of the accessibility tree, and so of the hypertext:
// Blink's CanIgnoreSpace, which keeps it only between two siblings that
// would run together without it (two inline elements, or one and text not
// set off by white space), and drops it next to a block, an inline-block, a
// <br>, a cell, white space or something not laid out. One at the start or
// end is left to nvdaHypertext's trimming. A video, an audio with controls
// and an image input are laid out as images, so the space next to one is kept.
func nvdaSpaceDropped(b liveBatch, u liveUndo, kids []int, i int, old bool) bool {
	if i == 0 || i == len(kids)-1 {
		return false
	}
	return nvdaSpaceNextTo(b, u, kids[i-1], false, old, 0) || nvdaSpaceNextTo(b, u, kids[i+1], true, old, 0)
}

// nvdaSpaceNextTo is Blink's CanIgnoreSpaceNextTo: whether white space
// before (after=true) or after node id needn't be kept to set id off. A
// node the batch didn't record is unknown, and the space kept.
func nvdaSpaceNextTo(b liveBatch, u liveUndo, id int, after, old bool, depth int) bool {
	n, ok := b.Nodes[id]
	if !ok {
		return false
	}
	if depth > 3 {
		return false
	}
	switch n.Type {
	case 3:
		data := n.Data
		if old {
			data = liveDataBefore(b, u, id)
		}
		if data == "" || nvdaCollapsible(data) {
			return true
		}
		r := []rune(data)
		c := r[len(r)-1]
		if after {
			c = r[0]
		}
		return strings.ContainsRune(nvdaSpaceChars, c)
	case 1:
	default:
		return true // a comment: no layout object
	}
	if !nvdaLaidOut(b, u, id, old) {
		return true
	}
	switch {
	case n.Tag == "BR":
		_, role := liveAttr(b, id, "role")
		return !after || !role
	case n.Tag == "IMG" || n.Tag == "VIDEO" || n.Tag == "AUDIO" || (n.Tag == "INPUT" && liveToken(b, id, "type") == "image"):
		return false
	case nvdaDisplay(b, id) != "inline" || nvdaNotInlineBox[n.Tag]:
		return true
	}
	for _, r := range strings.FieldsFunc(liveToken(b, id, "role"), jsSpace) {
		switch r {
		case "cell", "gridcell", "columnheader", "rowheader":
			return true
		}
	}
	kids := n.Children
	if old {
		kids = liveChildrenBefore(b, u, id)
	}
	// The inline's first child laid out, after the space; its last, before.
	for k := range kids {
		c := kids[len(kids)-1-k]
		if after {
			c = kids[k]
		}
		cn, ok := b.Nodes[c]
		if !ok {
			return false
		}
		data := cn.Data
		if old {
			data = liveDataBefore(b, u, c)
		}
		if cn.Type == 3 && data != "" || cn.Type == 1 && nvdaLaidOut(b, u, c, old) {
			return nvdaSpaceNextTo(b, u, c, after, old, depth+1)
		}
	}
	// No child: the node beyond it, in the same direction.
	if next := nvdaSiblingOf(b, u, id, after, old); next != 0 {
		return nvdaSpaceNextTo(b, u, next, after, old, depth+1)
	}
	return false
}

// nvdaSiblingOf is node id's next (after) or previous sibling, or its
// nearest ancestor's, before the batch or now; 0 for none or unknown.
func nvdaSiblingOf(b liveBatch, u liveUndo, id int, after, old bool) int {
	for x := id; x != 0; x = b.Nodes[x].Parent {
		p, ok := b.Nodes[b.Nodes[x].Parent]
		if !ok || p.Partial {
			return 0
		}
		sibs := p.Children
		if old {
			sibs = liveChildrenBefore(b, u, b.Nodes[x].Parent)
		}
		j := slices.Index(sibs, x)
		switch {
		case j < 0:
			return 0
		case after && j+1 < len(sibs):
			return sibs[j+1]
		case !after && j > 0:
			return sibs[j-1]
		}
	}
	return 0
}

// nvdaLaidOut reports whether element id has a layout object, before the
// batch or now: not a script, style or template, not hidden, not revealed
// by the batch (before it), and (while attached) not display:none or
// display:contents.
func nvdaLaidOut(b liveBatch, u liveUndo, id int, old bool) bool {
	n := b.Nodes[id]
	if liveSkip[n.Tag] || old && u.revealed[id] {
		return false
	}
	hidden := false
	if old {
		_, hidden = liveAttrBefore(b, u, id, "hidden")
	} else {
		_, hidden = liveAttr(b, id, "hidden")
	}
	return !hidden && !(n.Connected && (n.Display == "none" || n.Display == "contents"))
}

// nvdaDisplay is element id's display: computed while attached, else its
// tag's default (block or inline, which is all nvdaSpaceNextTo tells apart).
func nvdaDisplay(b liveBatch, id int) string {
	n := b.Nodes[id]
	if n.Connected && n.Display != "" {
		return n.Display
	}
	if nvdaBlockTags[n.Tag] {
		return "block"
	}
	return "inline"
}

// nvdaHiddenChild reports whether child element id is left out of its
// parent's hypertext, before the batch (old) or now: aria-hidden="true",
// hidden, or (while attached) display:none; before the batch, revealed by
// it (liveReveal) too.
func nvdaHiddenChild(b liveBatch, u liveUndo, id int, old bool) bool {
	if old && u.revealed[id] {
		return true
	}
	attr := func(name string) (string, bool) {
		if old {
			return liveAttrBefore(b, u, id, name)
		}
		return liveAttr(b, id, name)
	}
	if v, _ := attr("aria-hidden"); strings.ToLower(jsTrim(v)) == "true" {
		return true
	}
	if _, ok := attr("hidden"); ok {
		return true
	}
	n := b.Nodes[id]
	return n.Connected && n.Display == "none"
}

// liveInserted is the part of hypertext now Chromium reports inserted over
// was: from the first difference to the last, a common prefix or suffix
// counted only up to a boundary that isn't inside a run of text.
func liveInserted(was, now []hyperChar) []hyperChar {
	text := func(h []hyperChar, i int) bool { return i < len(h) && h[i].obj == 0 }
	textEnd := func(h []hyperChar, i int) bool { return i < len(h) && h[len(h)-1-i].obj == 0 }
	p, prefix := 0, 0
	for p < len(was) && p < len(now) && was[p] == now[p] {
		p++
		if !text(was, p) && !text(now, p) {
			prefix = p
		}
	}
	s, suffix := 0, 0
	for prefix+s < len(was) && prefix+s < len(now) && was[len(was)-1-s] == now[len(now)-1-s] {
		s++
		if !textEnd(was, s) && !textEnd(now, s) {
			suffix = s
		}
	}
	return now[prefix : len(now)-suffix]
}
