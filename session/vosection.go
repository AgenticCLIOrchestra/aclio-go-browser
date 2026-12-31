package session

import (
	"fmt"
	"slices"

	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// VoiceOver's commands with no default key that a User command set (or the
// Commands menu, VO-H-H) runs, beside those of voweb.go and vodragdrop.go:
//
//   - Move to Next Section / Move to Previous Section (Navigation; Apple,
//     "Navigate webpages by landmarks", vo35709: "You can map the Move to
//     Next Section and Move to Previous Section commands to VoiceOver keys
//     or gestures to move between window spots and landmarks more easily").
//     The sections are one ordered set: the rotor's Window Spots (the web
//     spots the user created and the auto web spots, as VO-] / VO-[ walk
//     them) and its Landmarks (Chromium's AccessibilityLandmarkPredicate,
//     voRotorLandmark, as single-key Quick Nav's W finds them), each once,
//     in the page's order; inside an active aria-modal dialog only its own
//     (voRotorGather's voScope). The cursor moves as VO-] moves it (voSpotKey):
//     from the VoiceOver cursor, focus following onto a focusable item, the
//     item said as a rotor jump says it and scrolled into view; with none
//     that way VoiceOver plays voSoundNotFound.
//   - Fast forward / Rewind during Read All (Text; Apple, "Read text",
//     vo2706: "You can assign commands to fast forward and rewind during
//     Read All"). Apple prints neither their names nor words for them, nor
//     the step: the descriptive names and the step of one VoiceOver cursor
//     item are low confidence. Pressed while VoiceOver still reads in the
//     batch (VO-A, VO-B, a page's auto-speak: voReading), the key cuts the
//     reading off, as any VO key does (voTakeKey), and VoiceOver reads on
//     from the item after the one it was reading (fast forward) or the one
//     before it (rewind), to the end of the page as VO-A does. With no
//     timing model, the item being read is the reading's first: a batch
//     sends its keys with no wait. Not reading (the Commands menu's own key
//     cuts any reading off), they do nothing and say nothing.
//
// NVDA is unaffected: VO keys, Option-key commands, Quick Nav keys and
// gestures never reach it.

// voReading is a Read All VoiceOver said in the batch: on which tab (its
// playwright.Page), a.said[from:to] its speech, and the node ids
// (voTreeNode.id) of the items it read, in order. A Read All that moved
// the VoiceOver cursor onto each item it read (VO-A, the page's
// auto-speak, not VO-B) has cur, the cursor, tree, the tree it read, and
// left, the item it left the cursor on (voReadingMoved): cut off in the
// batch, the cursor goes back to the item being read (voReadingCut).
type voReading struct {
	page     any
	from, to int
	ids      []string
	cur      *voCursor
	tree     *voTree
	left     string
}

// voNoteReading records that VoiceOver read t's items, a.said[from:] being
// their speech, as the Read All fast forward and rewind go on from.
func voNoteReading(a *announcer, t *voTree, items []int, from int) {
	if a.vo == nil {
		return
	}
	r := &voReading{page: a.page, from: from, to: len(a.said)}
	// Only the items the cursor stops on: a group it skips isn't one of voReadSkip's.
	for _, n := range voDropFlatGroups(t, items) {
		r.ids = append(r.ids, t.nodes[n].id)
	}
	a.vo.reading = r
}

// voReadingMoved records that the Read All voNoteReading just recorded,
// read from t, moved cur onto each item it read and left it on the last.
func voReadingMoved(a *announcer, cur *voCursor, t *voTree) {
	if a.vo == nil || a.vo.reading == nil {
		return
	}
	r := a.vo.reading
	r.cur, r.tree, r.left = cur, t, cur.item
}

// voReadingCut puts the VoiceOver cursor back on the item VoiceOver was
// reading when a.said[from:to] cut off r, the Read All it is still saying
// in the batch: with no timing model, the reading's first item (the header
// comment). Only a Read All that moved the cursor (voReadingMoved), only
// when the cut covers its first item, and only while the cursor is still
// on the item the reading left it on; focus stays where it is. Where
// VoiceOver stops its cursor in a Read All cut off is low confidence:
// Apple ("Read text", vo2706) doesn't say.
func voReadingCut(a *announcer, r *voReading, from, to int) {
	if r == nil || r.cur == nil || r.tree == nil || from > r.from || to <= r.from || r.cur.item != r.left {
		return
	}
	if n, ok := r.tree.byID[r.ids[0]]; ok && r.ids[0] != "" {
		voSetItem(r.cur, r.tree, n)
		voScrollToItem(a, r.tree, n) // the reading scrolled to the last item; the first is on screen
	}
}

// voStillReading is the Read All VoiceOver is still saying in the batch, nil
// when there is none: none in the batch, on another tab, or cut off already
// (by a typed key, a focus change, an assertive announcement).
func voStillReading(a *announcer) *voReading {
	if a.vo == nil || a.vo.reading == nil || !a.batching {
		return nil
	}
	r := a.vo.reading
	if r.page != a.page || len(r.ids) == 0 || r.from < a.batchFrom || r.to > len(a.said) {
		return nil
	}
	for i := r.to - 1; i >= r.from; i-- {
		if voCuttable(a.said[i]) {
			if a.said[i].VoiceOverCutOff {
				return nil
			}
			break
		}
	}
	return r
}

// voSectionItems are the sections Move to Next / Previous Section walk: the
// rotor's Window Spots and Landmarks, each node once, in the page's order;
// a node in both is said as its window spot.
func voSectionItems(a *announcer, buf *vbuf) []voItem {
	items := voWindowSpotItems(a, buf, voRotorItems(a, buf, preset.VoiceOverRotorWebSpots))
	for _, it := range voRotorItems(a, buf, preset.VoiceOverRotorLandmarks) {
		if !slices.ContainsFunc(items, func(x voItem) bool { return x.node == it.node }) {
			items = append(items, it)
		}
	}
	slices.SortStableFunc(items, func(x, y voItem) int { return buf.orderOf[x.node] - buf.orderOf[y.node] })
	return items
}

// voMoveSection is Move to Next Section (forward) or Move to Previous
// Section, and reports what happened.
func voMoveSection(a *announcer, forward bool) (string, error) {
	dir := map[bool]string{true: "next", false: "previous"}[forward]
	if a.cdp == nil || a.page == nil {
		return "VoiceOver has no page: Move to " + dir + " section did nothing.", nil
	}
	voCursorOf(a).keyTree = nil
	buf, err := voBuf(a)
	if err != nil {
		return "", err
	}
	items := voSectionItems(a, buf)
	it, ok := voNext(a, buf, items, forward)
	if !ok {
		sayVO(a, voSoundNotFound)
		if len(items) == 0 {
			return "This page has no window spots (web spots or auto web spots) or landmarks: " + voSoundPhrase(a, "VoiceOver plays a sound and says nothing", "VoiceOver says nothing") + ", its cursor stayed.", nil
		}
		return fmt.Sprintf("VoiceOver found no %s section (window spot or landmark) from its cursor (%s): its cursor stayed.", dir, voSoundPhrase(a, "it plays a sound and says nothing", "it says nothing")), nil
	}
	if err := voJump(a, buf, it); err != nil {
		return "", err
	}
	return fmt.Sprintf("VoiceOver moved its cursor to the %s section, the %s window spot or landmark in the page's order.", dir, dir), nil
}

// voReadSkip is Fast forward during Read All (forward) or Rewind during Read
// All, and reports what happened: VoiceOver reads on from the item after
// (before) the one it was reading when the key cut it off.
func voReadSkip(a *announcer, forward bool) (string, error) {
	name := map[bool]string{true: "Fast forward", false: "Rewind"}[forward]
	r := a.vo.cutReading
	a.vo.cutReading = nil
	if r == nil || r.page != a.page || a.cdp == nil {
		return name + " during Read All: VoiceOver wasn't reading (VO+A, VO+B or the page's auto-speak, earlier in the same batch, not cut off since), so it did nothing and said nothing.", nil
	}
	t, err := buildVoTree(a)
	if err != nil {
		return "", err
	}
	all := voDropFlatGroups(t, voFlat(t, t.root, nil))
	at := func(id string) int {
		if i, ok := t.byID[id]; ok && id != "" {
			return slices.Index(all, i)
		}
		return -1
	}
	from, what := -1, ""
	if forward {
		for _, id := range r.ids[1:] {
			if from = at(id); from >= 0 {
				break
			}
		}
		what = "the next item"
		if from < 0 {
			return "Fast forward during Read All: VoiceOver cut off the item it was reading, the last of its Read All, and read nothing more (the name and the step of one item are low confidence: Apple prints neither).", nil
		}
	} else {
		first := at(r.ids[0])
		if first < 0 {
			return "Rewind during Read All: VoiceOver cut off the item it was reading, which is no longer in the page, and read nothing more (the name and the step of one item are low confidence: Apple prints neither).", nil
		}
		from, what = max(first-1, 0), "the item before it"
		if first == 0 {
			what = "the same item, the page's first"
		}
	}
	cur := voCursorOf(a)
	voSetItem(cur, t, all[from])
	cur.focus, cur.readyTree = 0, t
	cur.lastKey, cur.repeats = "", 0
	_, _, err = voKey(a, parseKey("VO+A"))
	cur.lastKey, cur.repeats = "", 0
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%s during Read All: VoiceOver cut off the item it was reading and read on from %s to the end of the page, as VO+A reads; its cursor is on the last item read (the name and the step of one item are low confidence: Apple prints neither).", name, what), nil
}
