package session

import (
	"slices"
	"strings"
)

// VoiceOver's live regions, worked out from a batch: what it speaks for each
// change inside an aria-live / alert / status / log region, coalesced per
// region (or atomic element) over the delivery. Only a change aria-relevant
// covers (additions / text changes / removals) that changes what is rendered
// is spoken, as the whole region when aria-atomic, else as the change
// alone; hidden content, blank text, busy regions, aria-live="off" and
// regions inserted already filled (except alerts) stay silent; content
// revealed (hidden or aria-hidden taken away, or rendered by CSS, a popover
// or <details>) is heard as content inserted; a busy region
// is spoken once, whole, when it stops being busy; replacing text with
// identical rendered text (runs of HTML white space count as one space,
// other spaces exactly) is silent; a region outside the active
// aria-modal dialog is silent, since Chromium on macOS prunes everything
// outside it. A removed node can't be styled, so stylesheet-hidden text
// removed from a region that lists removals is spoken.
//
// VoiceOver also remembers, for each atomic region element (not an
// alert), the last non-empty text it saw there (voSeenText), the text a
// region held when inserted (or revealed) included, and a change to an
// atomic region that leaves its text that remembered text is silent
// (liveSaid): measured with real VoiceOver, it isn't forgotten with time,
// clearing the region, other regions' messages, focus speech or
// VoiceOver's own; only other text in the same element replaces it, and a
// new element starts with none.

// voUnit is the changes to one region, or one atomic element in it, in a
// batch.
type voUnit struct {
	region liveRegion
	atomic int // the element spoken whole, 0 for none
	// pieces are the relevant changes' text; added and removed the text of
	// all the nodes added and removed, to tell a replacement with identical
	// rendered text (voRendered).
	pieces, added, removed []string
	textChanged            bool
	// audible: a relevant change to what is rendered, the only kind that is
	// spoken (a removed node can't be styled, so only its attribute-hidden
	// parts are known to be silent).
	audible bool
}

// voSource is where one of VoiceOver's entries comes from: the root of the
// region that speaks it (or of the alert inserted), and, when the entry is
// that region's whole text (an atomic region's), the text VoiceOver
// remembers for it (voSeenText), "" otherwise. repeat says the entry is a
// change to the region, which VoiceOver leaves out when its text is what it
// remembers.
type voSource struct {
	root   int
	text   string
	repeat bool
}

// voiceOverLiveSpoken is what VoiceOver speaks for batch b, in order, and
// the regions changed while busy, to speak when they stop being busy: busy
// are those from the document's batches before, in the order first
// remembered. It knows nothing of the text VoiceOver remembers for a region
// from the batches before (liveSaid).
func voiceOverLiveSpoken(b liveBatch, busy []int) ([]liveSpoken, []int) {
	out, _, _, busy := voiceOverLiveRegions(b, busy)
	return out, busy
}

// voDropsLive reports whether VoiceOver drops a live region's speech it
// would say, of politeness ("assertive" or "polite"): a polite one during
// a Read All still being said in the batch (VO-A, VO-B, the page's
// auto-speak: voStillReading). Adrian Roselli, with Safari: "aria-live=
// "polite" is not announced during read-all (Ctrl + Opt + A)"
// (https://adrianroselli.com/2026/01/live-region-support.html); Chrome hands
// VoiceOver the same kAXLiveRegionChangedNotification WebKit does, untested
// (medium confidence). An assertive one cuts the Read All off instead
// (voHighPriority), and one given with the focus expanded or collapsed
// (cutsChange, liveCutsChangeVO) is heard, as measured. Outside a Read All a
// polite one queues. Call it with a.mu held.
func voDropsLive(a *announcer, politeness string, cutsChange bool) bool {
	return politeness != "assertive" && !cutsChange && voStillReading(a) != nil
}

// voiceOverLiveRegions is voiceOverLiveSpoken with, entry for entry, where
// it comes from, for VoiceOver's per-region silence (voweb.go) and its
// memory of a region's text; and the atomic regions inserted (or revealed)
// already filled, which it doesn't speak, with the text it remembers for
// them.
func voiceOverLiveRegions(b liveBatch, busy []int) ([]liveSpoken, []voSource, []voSource, []int) {
	busy = slices.Clone(busy)
	remember := func(root int) {
		if !slices.Contains(busy, root) {
			busy = append(busy, root)
		}
	}
	var out []liveSpoken
	var srcs, filled []voSource
	// say speaks raw for the region with root; whole says raw is the
	// region's whole text, repeat that it is a change to the region.
	say := func(root int, politeness, raw string, whole, repeat bool) {
		if text := liveNorm(raw); text != "" && !voPruned(b, root) {
			out = append(out, liveSpoken{Politeness: politeness, Text: liveCap(text), Lang: liveLangOf(b, root)})
			src := voSource{root: root}
			if whole && liveRoleOf(b, root) != "alert" { // an alert's memory isn't measured
				src.text, src.repeat = voSeenText(raw), repeat
			}
			srcs = append(srcs, src)
		}
	}
	// sayInserted speaks the alerts inserted (or revealed) with n: n itself
	// when it is an alert's root, else the alerts inside it. Other regions
	// inserted already filled stay silent, an atomic one's text remembered.
	sayInserted := func(n int) {
		for _, el := range liveRegionsIn(b, n) {
			r, ok := liveRegionOf(b, el)
			if !ok || r.Root != el || r.Politeness == "off" || liveHidden(b, el) || liveBusy(b, el) {
				continue
			}
			whole := voAtomic(b, el, r) == el
			raw := liveTextOf(b, el, true)
			if liveRoleOf(b, el) == "alert" {
				say(el, r.Politeness, raw, whole, false)
			} else if whole && liveNorm(raw) != "" && !voPruned(b, el) {
				filled = append(filled, voSource{root: el, text: voSeenText(raw)})
			}
		}
	}
	units := map[int]*voUnit{}
	var order []int // the units' keys, in the order first changed
	unitOf := func(n int, r liveRegion) *voUnit {
		atomic := voAtomic(b, n, r)
		key := atomic
		if key == 0 {
			key = r.Root
		}
		u := units[key]
		if u == nil {
			u = &voUnit{region: r, atomic: atomic}
			units[key] = u
			order = append(order, key)
		}
		return u
	}
	added := map[int]bool{}
	for _, id := range b.Added {
		added[id] = true
	}
	released := false
	for _, m := range b.Records {
		// A reveal by CSS, a popover or <details> is to Chromium a hidden
		// removal (OnIgnoredChanged): heard as one.
		if m.Type == "attributes" || m.Type == liveReveal {
			if slices.Contains(nvdaNameAttrs, m.Attr) || m.Attr == "id" {
				continue // a name or description change: NVDA's alone
			}
			was := ""
			if m.Old != nil {
				was = strings.ToLower(jsTrim(*m.Old))
			}
			if m.Attr == "aria-busy" {
				if was == "true" && liveToken(b, m.Target, "aria-busy") != "true" {
					if r, ok := liveRegionOf(b, m.Target); ok {
						remember(r.Root)
					}
					released = true
				}
				continue
			}
			if !liveRevealed(b, m) || liveHidden(b, m.Target) {
				continue
			}
			r, ok := liveRegionOf(b, m.Target)
			if !ok || r.Root == m.Target || m.Attr == "role" {
				sayInserted(m.Target)
				continue
			}
			if r.Politeness == "off" || liveBusy(b, m.Target) {
				if liveBusy(b, m.Target) {
					remember(r.Root)
				}
				continue
			}
			if liveRelevant(b, m.Target, r)["additions"] {
				u := unitOf(m.Target, r)
				t := liveTextOf(b, m.Target, true)
				u.added = append(u.added, t)
				u.pieces = append(u.pieces, t)
				if liveNorm(t) != "" {
					u.audible = true
				}
			}
			continue
		}
		if liveInsideAdded(b, added, m.Target) {
			continue
		}
		r, ok := liveRegionOf(b, m.Target)
		switch m.Type {
		case "childList":
			if !ok {
				for _, n := range m.Added {
					sayInserted(n)
				}
				continue
			}
			if r.Politeness == "off" {
				continue
			}
			if liveBusy(b, m.Target) {
				remember(r.Root)
				continue
			}
			rel := liveRelevant(b, m.Target, r)
			u := unitOf(m.Target, r)
			for _, n := range m.Removed {
				t := liveTextOf(b, n, true)
				u.removed = append(u.removed, t)
				if rel["removals"] {
					u.pieces = append(u.pieces, t)
					if liveNorm(t) != "" {
						u.audible = true
					}
				}
			}
			for _, n := range m.Added {
				if nr, _ := liveRegionOf(b, n); b.Nodes[n].Type == 1 && nr.Root == n {
					sayInserted(n) // a region inserted into a region
					continue
				}
				if !b.Nodes[n].Connected {
					continue // added and removed again
				}
				u.added = append(u.added, liveTextOf(b, n, false)) // compared with the removed nodes, which can't be styled
				if rel["additions"] && !liveHidden(b, n) {
					t := liveTextOf(b, n, true)
					u.pieces = append(u.pieces, t)
					if liveNorm(t) != "" {
						u.audible = true
					}
				}
			}
		case "characterData":
			if !ok || r.Politeness == "off" || (m.Old != nil && *m.Old == b.Nodes[m.Target].Data) {
				continue
			}
			if liveBusy(b, m.Target) {
				remember(r.Root)
				continue
			}
			if liveHidden(b, m.Target) {
				continue
			}
			u := unitOf(m.Target, r)
			u.textChanged = true
			if liveRelevant(b, m.Target, r)["text"] {
				u.pieces = append(u.pieces, liveTextOf(b, m.Target, true))
				u.audible = true
			}
		}
	}
	// A region that stopped being busy is spoken whole, once, and its other
	// changes in this batch with it. One the batch doesn't hold is gone.
	spoken := map[int]bool{}
	if released {
		for _, root := range slices.Clone(busy) {
			n, ok := b.Nodes[root]
			if !ok || !n.Connected {
				busy = slices.DeleteFunc(busy, func(x int) bool { return x == root })
				continue
			}
			if liveBusy(b, root) {
				continue
			}
			busy = slices.DeleteFunc(busy, func(x int) bool { return x == root })
			spoken[root] = true
			if r, ok := liveRegionOf(b, root); ok && r.Politeness != "off" && !liveHidden(b, root) {
				say(root, r.Politeness, liveTextOf(b, root, true), voAtomic(b, root, r) == root, false)
			}
		}
	}
	for _, key := range order {
		u := units[key]
		if spoken[u.region.Root] || !u.audible {
			continue
		}
		// Replacing nodes with ones of identical rendered text changed nothing
		// VoiceOver hears: white-space-only text nodes, such as an indented
		// region's line breaks, aren't in Chromium's accessibility tree.
		if !u.textChanged && voRendered(strings.Join(u.added, " ")) == voRendered(strings.Join(u.removed, " ")) {
			continue
		}
		if u.atomic != 0 {
			if !liveHidden(b, u.atomic) {
				whole := u.atomic == u.region.Root
				say(u.region.Root, u.region.Politeness, liveTextOf(b, u.atomic, true), whole, whole)
			}
		} else {
			say(u.region.Root, u.region.Politeness, strings.Join(u.pieces, " "), false, false)
		}
	}
	return out, srcs, filled, busy
}

// voSeenText is a region's raw text (liveTextOf) as VoiceOver compares it
// with the text it remembers for the region: the white space layout
// collapses collapsed, the rest exact, so case, punctuation and a no-break
// or thin space all tell texts apart.
func voSeenText(raw string) string {
	return strings.Join(strings.FieldsFunc(raw, func(r rune) bool { return strings.ContainsRune(nvdaSpaceChars, r) }), " ")
}

// voAtomic is the element VoiceOver speaks whole for a change at node n in
// region r, 0 when it speaks the change alone: the nearest aria-atomic
// ("true" or "false") up to the region's root decides, else the root's
// role's default (true for alert and status).
func voAtomic(b liveBatch, n int, r liveRegion) int {
	for el := liveElementOf(b, n); el != 0; el = b.Nodes[el].Parent {
		switch liveToken(b, el, "aria-atomic") {
		case "true":
			return el
		case "false":
			return 0
		}
		if el == r.Root {
			break
		}
	}
	if role := liveRoleOf(b, r.Root); role == "alert" || role == "status" {
		return r.Root
	}
	return 0
}

// voPruned reports whether node id is outside the active aria-modal dialog
// (the batch's Modal), which Chromium on macOS prunes from what VoiceOver
// gets.
func voPruned(b liveBatch, id int) bool {
	if b.Modal == 0 {
		return false
	}
	for x := id; x != 0; x = b.Nodes[x].Parent {
		if x == b.Modal {
			return false
		}
	}
	return true
}

// voRendered is s as rendered, to tell a replacement with identical text:
// runs of HTML white space (space, tab, line feed, carriage return, form
// feed), which layout collapses, are one space, and the ends are trimmed, as
// Blink's SimplifyWhiteSpace(IsHTMLSpace) does. Other spaces, such as U+00A0
// and U+2009, are kept: real VoiceOver tells "Saved" from "Saved" and a
// no-break space, the usual way an app forces a repeat, so not liveNorm,
// whose jsSpace includes them.
func voRendered(s string) string {
	return strings.Join(strings.FieldsFunc(s, func(r rune) bool {
		return r == ' ' || r == '\t' || r == '\n' || r == '\r' || r == '\f'
	}), " ")
}
