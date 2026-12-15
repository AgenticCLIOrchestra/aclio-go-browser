package session

import (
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
// (EVENT_OBJECT_NAMECHANGE, DESCRIPTIONCHANGE) when "text" is relevant. Busy
// ending says nothing. Inserted alerts are NVDA's event_alert (sayAlertNVDA),
// apart from all this.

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
// staying as they are. voAlert is, item for item, whether VoiceOver says
// the item for a role="alert" region, which it prefixes with its alert
// earcon (voSoundAlert); false for NVDA's alone.
func liveSaid(b liveBatch, busy []int, voAnnounces bool, voSilenced func(root int) bool) (said []preset.Announcement, voPoliteness []string, voAlert []bool, _ []int) {
	vo, roots, busy := voiceOverLiveRegions(b, busy)
	if !voAnnounces {
		vo, roots = nil, nil
	}
	if voSilenced != nil && len(vo) > 0 {
		kept, keptRoots := vo[:0:0], roots[:0:0]
		for i, v := range vo {
			if !voSilenced(roots[i]) {
				kept, keptRoots = append(kept, v), append(keptRoots, roots[i])
			}
		}
		vo, roots = kept, keptRoots
	}
	said, voPoliteness = liveMergeVO(vo, nvdaLiveSpoken(b))
	// liveMergeVO keeps VoiceOver's entries in order, one item each.
	voAlert = make([]bool, len(said))
	k := 0
	for i, it := range said {
		if it.VoiceOver && k < len(roots) {
			voAlert[i] = liveRoleOf(b, roots[k]) == "alert"
			k++
		}
	}
	return said, voPoliteness, voAlert, busy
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
	// hidden element's parent.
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
		case r.Attr == "hidden" || r.Attr == "aria-hidden":
			event(b.Nodes[r.Target].Parent)
		case r.Attr == "aria-label" || r.Attr == "aria-description":
			named = append(named, r)
		}
	}
	for _, obj := range objs {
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
	for _, r := range named {
		el := r.Target
		now, _ := liveAttr(b, el, r.Attr)
		was := ""
		if r.Old != nil {
			was = *r.Old
		}
		tag := b.Nodes[el].Tag
		if now == was || jsTrim(now) == "" || (liveRoleOf(b, el) == "" && (tag == "DIV" || tag == "SPAN")) {
			continue
		}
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
// for each child element; hidden children, and text in a visibility:hidden
// element, left out; white space (not a no-break or thin space) collapsed
// as laid out.
func nvdaHypertext(b liveBatch, u liveUndo, obj int, old bool) []hyperChar {
	kids := b.Nodes[obj].Children
	if old {
		kids = liveChildrenBefore(b, u, obj)
	}
	var out []hyperChar
	for _, c := range kids {
		n, ok := b.Nodes[c]
		if !ok {
			continue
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

// nvdaHiddenChild reports whether child element id is left out of its
// parent's hypertext, before the batch (old) or now: aria-hidden="true",
// hidden, or (while attached) display:none.
func nvdaHiddenChild(b liveBatch, u liveUndo, id int, old bool) bool {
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
