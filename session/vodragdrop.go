package session

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/mxschmitt/playwright-go"
)

// VoiceOver's drag and drop, from Apple's "Drag and drop items"
// (https://support.apple.com/guide/voiceover/vo14056/mac):
//
//   - "Put the VoiceOver cursor on an item, then press VO-Comma to mark it
//     for drag and drop": the mark is kept per tab, on the item's
//     backendDOMNodeId (voCursor.mark), as hot spots are (vohotspot.go).
//     "A marked item stays available until it leaves the screen or you
//     mark another one": a drop keeps it; a new document, or the item
//     removed or hidden (no longer in the tree, or without a box), drops
//     it.
//   - Move the VoiceOver cursor to the target, then drop "on the cursor
//     location" (VO-Period), "in front of" it (VO-Less Than, Shift-Comma on
//     a US keyboard) or "after" it (VO-Greater Than, Shift-Period): a real
//     drag, as the sticky mouse's (voStickyMouse), the button pressed at the
//     marked item's centre (scrolled into view), moved with it down and
//     released at the drop point (voDropPoint). The VoiceOver cursor stays.
//   - "Drop Marked Item", a command with no key that a User command set can
//     give one (preset.VoiceOverDropMarkedItemCommand): VoiceOver "will ask
//     you to press the number key for the hot spot", drops the item there,
//     and the cursor returns to where it was (it never moves here).
//   - Holding VO-Comma "until the Drag and Drop menu appears" to choose a
//     modifier (Option duplicates in Finder) isn't simulated: a key press
//     here has no length, and a second VO-Comma marks the item again.
//
// Apple prints no spoken words for any of it: VoiceOver says nothing for the
// mark or the drop, as for the sticky mouse; what the page does is heard as
// any change. With nothing marked, a drop plays voSoundNotFound (low
// confidence: the simulation's sound when there is nothing to act on). The
// hot spot prompt's words are low confidence (voWords). NVDA hears none of
// it: VO keys never reach it, only what the page does with the drag.

// voDropWhere is where on the VoiceOver cursor's item a drop lands.
type voDropWhere int

const (
	voDropOn     voDropWhere = iota // VO-Period: "On the cursor location"
	voDropBefore                    // VO-Less Than: "In front of the cursor location"
	voDropAfter                     // VO-Greater Than: "After the cursor location"
)

// voDropPlaces word each drop's point in a result.
var voDropPlaces = map[voDropWhere]string{
	voDropOn:     "the centre of",
	voDropBefore: "just inside the leading (top left) edge of",
	voDropAfter:  "just inside the trailing (bottom right) edge of",
}

// voDropInset is how far inside an item's edge VO-Less Than and VO-Greater
// Than drop, in CSS pixels (a quarter of the item's size when that is
// less). Apple doesn't say where on the item they drop: the top left and
// bottom right corners, inset, are before and after its middle both ways,
// for a list laid out down or across (low confidence).
const voDropInset = 4.0

// voDropPoint is where a drop of kind where lands on box b.
func voDropPoint(b voBox, where voDropWhere) (x, y float64) {
	inX, inY := min(voDropInset, (b.right-b.left)/4), min(voDropInset, (b.bottom-b.top)/4)
	switch where {
	case voDropBefore:
		return b.left + inX, b.top + inY
	case voDropAfter:
		return b.right - inX, b.bottom - inY
	}
	return (b.left + b.right) / 2, (b.top + b.bottom) / 2
}

// voDragKeyOf reports what VO key k does for drag and drop: mark (VO-Comma)
// or drop (where), and whether it is one of those keys.
func voDragKeyOf(k key) (mark bool, where voDropWhere, ok bool) {
	if !k.vo || k.nvda {
		return false, 0, false
	}
	switch voCommandID(k) {
	case "vo+,":
		return true, 0, true
	case "vo+.":
		return false, voDropOn, true
	case "vo+shift+,":
		return false, voDropBefore, true
	case "vo+shift+.":
		return false, voDropAfter, true
	}
	return false, 0, false
}

// voDragKey handles VO key k when it is a drag and drop key, with the
// VoiceOver cursor on t's item n (voPointerTarget's, -1 for none); ok is
// false for any other key.
func voDragKey(a *announcer, cur *voCursor, t *voTree, n int, k key) (string, bool, error) {
	mark, where, ok := voDragKeyOf(k)
	if !ok {
		return "", false, nil
	}
	if mark {
		return voMarkItem(a, cur, t, n), true, nil
	}
	s, err := voDropMarked(a, cur, t, n, where)
	return s, true, err
}

// voMarkNode is the node of t a mark on item n is kept on: the nearest with
// a DOM node, -1 for none.
func voMarkNode(t *voTree, n int) int {
	for n >= 0 && t.nodes[n].backend == 0 {
		n = t.nodes[n].parent
	}
	return n
}

// voDragName names t's item n in a result: its text, else its name, else
// its role, quoted.
func voDragName(t *voTree, n int) string {
	s := voTreeTextWords(t, n, false)
	if s == "" {
		s = collapseSpace(t.nodes[n].name)
	}
	if s == "" {
		return "(" + t.nodes[n].role + ")"
	}
	if utf8.RuneCountInString(s) > 60 {
		s = string([]rune(s)[:60]) + "…"
	}
	return fmt.Sprintf("%q", s)
}

// voMarkItem is VO-Comma on t's item n: it marks the item for drag and drop,
// in place of any marked before. VoiceOver says nothing.
func voMarkItem(a *announcer, cur *voCursor, t *voTree, n int) string {
	m := voMarkNode(t, n)
	if m < 0 {
		return "The VoiceOver cursor isn't on an item: VoiceOver marked nothing for drag and drop (the item marked before, if any, stays marked), and said nothing. " + voHandled
	}
	if _, ok := voBoxOf(a, t, m); !ok {
		return "The item under the VoiceOver cursor has no place on the screen: VoiceOver marked nothing for drag and drop (the item marked before, if any, stays marked), and said nothing. " + voHandled
	}
	again := cur.mark == t.nodes[m].backend
	cur.mark = t.nodes[m].backend
	s := "VoiceOver marked the item under its cursor (" + voDragName(t, n) + ") for drag and drop"
	if again {
		s += " (it was marked already)"
	}
	return s + ": move the VoiceOver cursor to where to drop it, then VO+Period drops it on the cursor's item, VO+< (VO+Shift+Comma) in front of it, VO+> (VO+Shift+Period) after it; it stays marked until another item is marked or it leaves the page. It says nothing itself. Holding VO+Comma for the Drag and Drop menu of modifiers isn't simulated. " + voHandled
}

// voMarkedNode is the node of t the tab's marked item is, -1 for none; a
// mark whose item is gone or hidden is dropped (why says which, "" when
// nothing was marked).
func voMarkedNode(a *announcer, cur *voCursor, t *voTree) (n int, why string) {
	if cur.mark == 0 {
		return -1, ""
	}
	m, ok := t.byBackend[cur.mark]
	if !ok || t.nodes[m].ignored {
		cur.mark = 0
		return -1, "the item marked before was removed or hidden, so it is no longer marked"
	}
	if _, ok := voBoxOf(a, t, m); !ok {
		cur.mark = 0
		return -1, "the item marked before is hidden (it has no place on the screen), so it is no longer marked"
	}
	return m, ""
}

// voDropMarked drops the tab's marked item at t's item target (-1 for
// none), where says where on it: a real drag from the marked item's centre
// (scrolled into view) to the drop point, the mouse button pressed there,
// moved with it held and released at the drop point (pointer and drag
// events, as the sticky mouse's). The VoiceOver cursor stays and the item
// stays marked. VoiceOver says nothing, but with nothing marked plays
// voSoundNotFound.
func voDropMarked(a *announcer, cur *voCursor, t *voTree, target int, where voDropWhere) (string, error) {
	from, why := voMarkedNode(a, cur, t)
	if from < 0 {
		sayVO(a, voSoundNotFound)
		if why == "" {
			why = "no item is marked for drag and drop (VO+Comma marks the item under the VoiceOver cursor)"
		}
		return "Nothing to drop: " + why + ". " + voSoundPhrase(a, "VoiceOver played a sound and said nothing", "VoiceOver said nothing") + ", and nothing was dragged. " + voHandled, nil
	}
	if target < 0 {
		return "The VoiceOver cursor isn't on an item: VoiceOver had nowhere to drop the marked item, so nothing was dragged (it stays marked), and nothing was said. " + voHandled, nil
	}
	if cur.stickyDown {
		return "The sticky mouse holds the mouse button down (VO+Command+Shift+Space releases it): VoiceOver didn't drop the marked item, and said nothing. " + voHandled, nil
	}
	x0, y0, ok := voItemCentre(a, t, from)
	if !ok {
		cur.mark = 0
		sayVO(a, voSoundNotFound)
		return "Nothing to drop: the item marked before has no place on the screen, so it is no longer marked. " + voSoundPhrase(a, "VoiceOver played a sound and said nothing", "VoiceOver said nothing") + ", and nothing was dragged. " + voHandled, nil
	}
	mouse := mouseOf(a)
	if err := mouse.Move(x0, y0); err != nil {
		return "", err
	}
	voPointerMoved(a, x0, y0)
	if err := mouse.Down(); err != nil {
		return "", err
	}
	// The drop point, its item scrolled into view with the button held.
	x, y, ok := 0.0, 0.0, false
	if where == voDropOn {
		x, y, ok = voItemCentre(a, t, target)
	} else {
		voScrollToItem(a, t, target)
		var b voBox
		if b, ok = voBoxOf(a, t, target); ok {
			x, y = voDropPoint(b, where)
		}
	}
	if ok {
		if err := mouse.Move(x, y, playwright.MouseMoveOptions{Steps: playwright.Int(5)}); err != nil {
			return "", err
		}
		voPointerMoved(a, x, y)
	}
	if err := mouse.Up(); err != nil {
		return "", err
	}
	if !ok {
		return fmt.Sprintf("The item under the VoiceOver cursor has no place on the screen: VoiceOver pressed and released the mouse button on the marked item (%s, at %.0f, %.0f) without dragging it anywhere. It stays marked, and nothing was said. %s", voDragName(t, from), x0, y0, voHandled), nil
	}
	return fmt.Sprintf("VoiceOver dragged the marked item (%s) from its centre (%.0f, %.0f in the page) to %s the item under the VoiceOver cursor (%s, at %.0f, %.0f) and dropped it there: a real drag with pointer and drag events, the VoiceOver cursor staying where it was and the item staying marked for another drop. It says nothing itself: what the page does is heard as any change. %s",
		voDragName(t, from), x0, y0, voDropPlaces[where], voDragName(t, target), x, y, voHandled), nil
}

// voAskDropHotSpot runs "Drop Marked Item": VoiceOver asks for a hot spot's
// number key, which the next key gives (voDropHotSpotKey).
func voAskDropHotSpot(a *announcer) string {
	if a.vo == nil {
		a.vo = newVOState(a)
	}
	a.vo.dropHotSpot = true
	sayVOOwn(a, voWords["dropHotSpot"])
	return "VoiceOver asks for the number key of the hot spot to drop the marked item on (the words are low confidence: Apple prints none): the next key, a number 0 to 9, drops it there and the VoiceOver cursor stays where it was; any other key stops waiting."
}

// voDropHotSpotKey is key k (chord its two arrows, if any) while "Drop
// Marked Item" waits for a hot spot's number: a number key drops the marked
// item on that hot spot's item, the VoiceOver cursor staying where it was;
// an NVDA key goes on to NVDA, any other key stops waiting and does nothing
// else.
func voDropHotSpotKey(a *announcer, k key, chord string) (bool, *string, error) {
	handled := func(msg string) (bool, *string, error) { return true, &msg, nil }
	if k.nvda {
		return false, nil, nil
	}
	d, _, ok := voHotSpotDigit(k)
	if !ok || chord != "" || k.ctrl || k.alt || k.cmd || k.meta {
		return handled("VoiceOver stopped waiting for a hot spot number to drop the marked item on: " + voKeyName(k) + " isn't a number key, so nothing was dropped, and the key reached neither NVDA nor the page.")
	}
	if a.page == nil || a.cdp == nil {
		return handled("VoiceOver has no page: nothing was dropped.")
	}
	t, err := buildVoTree(a)
	if err != nil {
		return true, nil, err
	}
	cur := voCursorOf(a)
	target := -1
	if id := voHotSpotsOf(a)[d].backend; id != 0 {
		if n, ok := t.byBackend[id]; ok && !t.nodes[n].ignored {
			target = n
		}
	}
	if target < 0 {
		sayVO(a, voSoundNotFound)
		return handled(fmt.Sprintf("This page has no hot spot %d (VO+Shift+%d sets it), or its item is gone: %s, nothing was dropped, and the key reached neither NVDA nor the page.", d, d, voSoundPhrase(a, "VoiceOver played a sound and said nothing", "VoiceOver said nothing")))
	}
	s, err := voDropMarked(a, cur, t, target, voDropOn)
	if err != nil {
		return true, nil, err
	}
	s = strings.Replace(s, "the item under the VoiceOver cursor", fmt.Sprintf("hot spot %d's item", d), 1)
	return handled(fmt.Sprintf("Hot spot %d, for Drop Marked Item: %s", d, s))
}

// voIsDragKey reports whether VO key k is a drag and drop key (voDragKeyOf).
func voIsDragKey(k key) bool {
	_, _, ok := voDragKeyOf(k)
	return ok
}
