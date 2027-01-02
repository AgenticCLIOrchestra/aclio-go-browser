package session

import (
	"fmt"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// VoiceOver Utility's Navigation category
// (https://support.apple.com/guide/voiceover/cpvounav/mac), which the preset
// sets (preset.Preset's VoiceOverInitialPosition, VoiceOverGrouping,
// VoiceOverCursorTrackingOff, VoiceOverMousePointer, VoiceOverCursorWrapping,
// VoiceOverSkipRedundantLabels, VoiceOverTabInteractOff,
// VoiceOverFastSearching). Apple states a default for Mouse pointer (Ignores
// VoiceOver cursor), and its Tab key page
// (https://support.apple.com/guide/voiceover/vo2753/mac) has "Automatically
// interact when using tab key" on ("you immediately interact with the
// item", unchecked to stop it); each other default is taken as the
// behaviour simulated before (low confidence). The zero value of
// voNavSettings is these defaults.
//
//   - Initial position of VoiceOver cursor: Keyboard focused item (the
//     default) leaves a page that loads, or a tab entered, with nothing
//     focused, with its cursor on the web area (voPageLoad, voTabEntered);
//     First item in window puts it on the page's first item, said after the
//     web area (voInitialFirstItem). A page that focuses an element is
//     followed there either way.
//   - Grouping behavior: Standard (the default) stops on a group, then goes
//     into it (VO-Right; VO-Shift-Down interacts). A landmark
//     (voLandmarkNode: a form or region only with a name) is read through:
//     on its stop VoiceOver is "in" it, with no instruction to enter it
//     (its hint, preset.FocusedElement's VoiceOverLandmark), and after its
//     last item VO-Right / VO-Left stop on "end of <name> <role>", a stop of
//     its own (voWalkStops, voSayGroupEnd). Measured with VoiceOver
//     (macOS 27.2.1) and Chrome under default settings, VO-Right only (high
//     confidence there; VO-Left, nested landmarks and <main>'s end not
//     measured). A list (role list, or a <dl>: voListEndNode) of more
//     than one item gets the same stop after its last item, "end of list"
//     ("end of definition list" for a <dl>), without its name, innermost
//     first when a list and a landmark end together: Apple (vo2711)
//     "indicates ... when it has reached the end of the list", and
//     a11ysupport.io's VoiceOver with Safari says "end of list" (and "end of
//     description list") leaving one with VO-Right, the reverse with
//     VO-Left. Not recorded with Chrome: medium confidence that Chrome gets
//     the stop (VoiceOver builds the landmark's from the accessibility
//     tree, measured with Chrome), medium-high for the words "end of list",
//     low for "definition list" (Chrome's role description; Safari's is
//     "description list"). A one-item list keeps no end stop (not
//     measured). A table walked cell by cell (role table, and a grid or
//     treegrid walked as one: voTableEndNode; not Chromium's layout tables,
//     a group to VoiceOver, nor a table grouped as one item) gets the same
//     stop after its last cell, "end of table", without its name, nested
//     with list and landmark ends innermost first: VoiceOver with Safari
//     said "end of table" after a web table's last cell with VO-Right
//     (vocaro/EPUBLib's harness logs, issue 486 and PR 498, now gone), and
//     a VoiceOver user with Chrome heard "end of table" (AppleVis).
//     Medium-low confidence that Chrome gets the stop (the real VoiceOver
//     and Chrome recording of a table, TestE2EVoiceOverCursorCaptionedTable,
//     never leaves it), medium for the words. List boxes, menus and trees
//     have none. Leaving any other group says nothing. Bookend, Announce and
//     Ignore groups step over no group (voFlatGroup): VO-Right / VO-Left go
//     straight to its items, Bookend saying "<role>" as the cursor enters a
//     group and "end of <role>" as it leaves it, Announce "<role>" and "out
//     of <role>", Ignore nothing (voGroupCrossing; the words are voWords',
//     as Apple prints none: low confidence). "Tables always require
//     interaction": a table is one item, VO-Shift-Down alone enters it.
//   - Synchronize keyboard focus and VoiceOver cursor: off, each tab's
//     cursor starts with cursor tracking off (voCursorOf), as VO-Shift-Fn-F3
//     turns it off; VO-Shift-Fn-F3 turns it on again.
//   - Mouse pointer: Follows moves the real pointer to each item the cursor
//     moves to (voPointerFollow), as VO-Fn-Command-F5 does; Moves has a hover
//     move the cursor to the item under the pointer and say it
//     (voPointerMovesCursor), as VO-Shift-Fn-F5 does, when that is another
//     item.
//   - Allow cursor wrapping: VO-Right / VO-Left (and with Shift) on the last
//     / first item go to the first / last one, not the boundary sound.
//     With Grouping items, VO-Down / VO-Up wrap too, as do Chrome's
//     window's items (vowindow.go). Each wrap plays the wrap sound
//     (voSoundWrap, voWrapCue) before the item landed on, or before "end
//     of list" / "end of table": Apple's Getting Started guide, "You hear
//     cues when you wrap to the next line, or wrap from top to bottom or
//     from bottom to top"; AppleVis, "a nice wrapping sound effect as it
//     wraps" (medium confidence with Chrome, low on its sound). "Mute sound
//     effects" silences it.
//   - Skip redundant labels: a control whose name VoiceOver has just said
//     (its label's text, read by the cursor) is said without it
//     (voSkipRedundant, voSkipRedundantSaid).
//   - Automatically interact when using tab key: Tab focusing a control
//     VoiceOver interacts with (a slider, stepper, splitter or text field)
//     starts interacting with it, with the interact sound (voTabInteract).
//   - Enable fast searching: Command+letter, out of a text field, moves the
//     cursor to the next item whose text starts with the letter, with Shift
//     the previous (voFastSearch); not found, the not-found sound. Its key
//     pop-up picks the Command key, "Left Command Key" (taken as the
//     default, low confidence: Apple's example, "press Left Command-S") or
//     "Right Command Key" (preset.Preset's VoiceOverFastSearchKey); "the
//     other command key will behave normally" (AppleVis), going on to
//     Chrome's shortcut or the page as with fast searching off.
//
// NVDA hears none of it, and the keys VoiceOver takes reach neither NVDA nor
// the page.

// voNavSettings are VoiceOver's Navigation settings, the zero value its
// defaults.
type voNavSettings struct {
	initial        preset.VoiceOverInitialPosition
	grouping       preset.VoiceOverGrouping
	trackingOff    bool
	pointer        preset.VoiceOverMousePointer
	wrap           bool
	skipLabels     bool
	tabInteractOff bool
	fastSearches   bool
	fastSearchKey  preset.VoiceOverFastSearchKey
}

// voNavOf is a's VoiceOver's Navigation settings, the defaults for no
// announcer.
func voNavOf(a *announcer) voNavSettings {
	if a == nil {
		return voNavSettings{}
	}
	return a.voNav
}

// setVoiceOverNav changes b's VoiceOver Navigation settings with set, on its
// announcer too.
func setVoiceOverNav(b *Browser, set func(*voNavSettings)) {
	if a := b.announcer; a != nil {
		a.mu.Lock()
		defer a.mu.Unlock()
		set(&a.voNav)
	}
	set(&b.voiceOverNav)
}

// SetVoiceOverInitialPosition sets VoiceOver's Navigation > "Initial
// position of VoiceOver cursor" for b (preset.Preset's
// VoiceOverInitialPosition; "" is Keyboard focused item, the default).
func SetVoiceOverInitialPosition(b *Browser, v preset.VoiceOverInitialPosition) {
	setVoiceOverNav(b, func(s *voNavSettings) { s.initial = v })
}

// SetVoiceOverGrouping sets VoiceOver's Navigation > "Grouping behavior"
// for b (preset.Preset's VoiceOverGrouping; "" is Standard, the default).
func SetVoiceOverGrouping(b *Browser, v preset.VoiceOverGrouping) {
	setVoiceOverNav(b, func(s *voNavSettings) { s.grouping = v })
}

// SetVoiceOverCursorTracking turns VoiceOver's Navigation > "Synchronize
// keyboard focus and VoiceOver cursor" on or off for b (preset.Preset's
// VoiceOverCursorTrackingOff; on by default): with it off, each tab's
// VoiceOver cursor made from now on starts with cursor tracking off.
func SetVoiceOverCursorTracking(b *Browser, on bool) {
	setVoiceOverNav(b, func(s *voNavSettings) { s.trackingOff = !on })
}

// SetVoiceOverMousePointer sets VoiceOver's Navigation > "Mouse pointer"
// for b (preset.Preset's VoiceOverMousePointer; "" is Ignores VoiceOver
// cursor, the default).
func SetVoiceOverMousePointer(b *Browser, v preset.VoiceOverMousePointer) {
	setVoiceOverNav(b, func(s *voNavSettings) { s.pointer = v })
}

// SetVoiceOverCursorWrapping turns VoiceOver's Navigation > "Allow cursor
// wrapping" on or off for b (preset.Preset's VoiceOverCursorWrapping; off by
// default).
func SetVoiceOverCursorWrapping(b *Browser, on bool) {
	setVoiceOverNav(b, func(s *voNavSettings) { s.wrap = on })
}

// SetVoiceOverSkipRedundantLabels turns VoiceOver's Navigation > "Skip
// redundant labels" on or off for b (preset.Preset's
// VoiceOverSkipRedundantLabels; off by default).
func SetVoiceOverSkipRedundantLabels(b *Browser, on bool) {
	setVoiceOverNav(b, func(s *voNavSettings) { s.skipLabels = on })
}

// SetVoiceOverTabInteract turns VoiceOver's Navigation > "Automatically
// interact when using tab key" on or off for b (preset.Preset's
// VoiceOverTabInteractOff; on by default, as Apple's Tab key page, vo2753,
// says).
func SetVoiceOverTabInteract(b *Browser, on bool) {
	setVoiceOverNav(b, func(s *voNavSettings) { s.tabInteractOff = !on })
}

// SetVoiceOverFastSearching turns VoiceOver's Navigation > "Enable fast
// searching" on or off for b (preset.Preset's VoiceOverFastSearching; off by
// default).
func SetVoiceOverFastSearching(b *Browser, on bool) {
	setVoiceOverNav(b, func(s *voNavSettings) { s.fastSearches = on })
}

// SetVoiceOverFastSearchKey sets VoiceOver's Navigation > "Enable fast
// searching" key, the Command key it takes, for b (preset.Preset's
// VoiceOverFastSearchKey; "" is "left", the default taken, low
// confidence). The other Command key behaves normally.
func SetVoiceOverFastSearchKey(b *Browser, k preset.VoiceOverFastSearchKey) {
	setVoiceOverNav(b, func(s *voNavSettings) { s.fastSearchKey = k })
}

// voFlatGroups reports whether a's VoiceOver steps over no group (Grouping
// behavior Bookend, Announce or Ignore groups).
func voFlatGroups(a *announcer) bool {
	g := voNavOf(a).grouping
	return g == preset.VoiceOverGroupingBookend || g == preset.VoiceOverGroupingAnnounce || g == preset.VoiceOverGroupingIgnore
}

// voFlatGroup reports whether node n of t is a group the VoiceOver cursor
// doesn't stop on, its Grouping behavior not Standard (t.flatGroups): any
// group but a table ("Tables always require interaction") and a group of
// information navigating by grouping items (voGroupingNode, an item read
// whole).
func voFlatGroup(t *voTree, n int) bool {
	return t.flatGroups && n >= 0 && voTreeKind(t, n) == voGroup &&
		!slices.Contains(tableRoles, t.nodes[n].role) && !voGroupingNode(t, n)
}

// voDropFlatGroups is items without the groups the cursor doesn't stop on
// (voFlatGroup), items itself when it stops on every group.
func voDropFlatGroups(t *voTree, items []int) []int {
	if !t.flatGroups {
		return items
	}
	return slices.DeleteFunc(slices.Clone(items), func(n int) bool { return voFlatGroup(t, n) })
}

// voLevelItems are container c's items as VO-Shift-Right / VO-Shift-Left
// step through them: its items, each group the cursor doesn't stop on
// (voFlatGroup) replaced by its own.
func voLevelItems(t *voTree, c int) []int {
	if !t.flatGroups {
		return voItems(t, c)
	}
	var out []int
	for _, it := range voItems(t, c) {
		if voFlatGroup(t, it) {
			out = append(out, voLevelItems(t, it)...)
			continue
		}
		out = append(out, it)
	}
	return out
}

// voFlatGroupsOf are the groups the cursor doesn't stop on that node n is
// in, n itself first when it is one, innermost first.
func voFlatGroupsOf(t *voTree, n int) []int {
	var out []int
	for p := n; p >= 0; p = t.nodes[p].parent {
		if voFlatGroup(t, p) {
			out = append(out, p)
		}
	}
	return out
}

// voWalkStop is a place VO-Right / VO-Left stop at: item n, or with end set
// the end of group n, a landmark ("end of <name> <role>"), a list ("end of
// list") or a table ("end of table").
type voWalkStop struct {
	n   int
	end bool
}

// voLandmarkNode reports whether node n of t is a landmark VoiceOver
// bookends with Grouping behavior Standard: a banner, complementary,
// content information, main, navigation or search, and a form or region
// only with a name (voLandmark, the rotor's Landmarks). Chromium gives
// VoiceOver a landmark subrole for these, and an unnamed <section> isn't a
// region.
func voLandmarkNode(t *voTree, n int) bool {
	return n >= 0 && voLandmark(preset.BrowseField{Role: t.nodes[n].role, Name: collapseSpace(t.nodes[n].name)})
}

// voListEndNode reports whether node n of t is a list VoiceOver marks the
// end of with Grouping behavior Standard in DOM order: a list (<ul>, <ol>,
// role list) or a <dl> (Chromium's DescriptionList) with more than one item
// (voListItemCount; a one-item list is left as it was, not measured).
// Navigating by grouping items (t.grouping) has its own "end of list",
// inside a list it interacts with (voGroupingList), and none here.
func voListEndNode(t *voTree, n int) bool {
	if n < 0 || t.grouping {
		return false
	}
	nd := t.nodes[n]
	return (nd.role == "list" || nd.role == "DescriptionList") && !nd.ignored && voListItemCount(t, n) > 1
}

// voTableEndNode reports whether node n of t is a table VoiceOver marks the
// end of with Grouping behavior Standard in DOM order: role table, grid or
// treegrid (tableRoles; Chromium's LayoutTable is a group to VoiceOver and
// isn't one). voWalkStops gives it an end only when its cells are walked,
// not when it is grouped as one item. Navigating by grouping items
// (t.grouping) gives none, as for lists.
func voTableEndNode(t *voTree, n int) bool {
	if n < 0 || t.grouping {
		return false
	}
	nd := t.nodes[n]
	return slices.Contains(tableRoles, nd.role) && !nd.ignored
}

// voGroupEndNode reports whether node n of t is a group VO-Right / VO-Left
// stop on the end of with Grouping behavior Standard: a landmark
// (voLandmarkNode), a list (voListEndNode) or a table (voTableEndNode).
func voGroupEndNode(t *voTree, n int) bool {
	return voLandmarkNode(t, n) || voListEndNode(t, n) || voTableEndNode(t, n)
}

// voWalkStops are the stops VO-Right / VO-Left go through, all being the
// items they walk in reading order: each item and, with Grouping behavior
// Standard, after the last item inside a landmark, a list or a table
// (voGroupEndNode) that is itself one of all, the end of that group,
// innermost first. With any other setting it is each item alone.
func voWalkStops(t *voTree, all []int) []voWalkStop {
	out := make([]voWalkStop, 0, len(all))
	walked := map[int]bool{}
	if !t.flatGroups {
		for _, n := range all {
			walked[n] = true
		}
	}
	for i, n := range all {
		out = append(out, voWalkStop{n: n})
		if t.flatGroups {
			continue
		}
		for p := t.nodes[n].parent; p >= 0; p = t.nodes[p].parent {
			if walked[p] && (i+1 == len(all) || !voUnder(t, all[i+1], p)) && voGroupEndNode(t, p) {
				out = append(out, voWalkStop{n: p, end: true})
			}
		}
	}
	return out
}

// voOnGroupEnd reports whether cur is on the end of a landmark, a list or a
// table (the group its item, voWalkStops' end stop), not on the group itself.
func voOnGroupEnd(cur *voCursor) bool {
	return cur.endOf != "" && cur.endOf == cur.item
}

// voGroupEndWords is what VoiceOver says on the end of group n of t: for a
// landmark "end of <name> <role>" ("end of Primary navigation"; "end of
// navigation" unnamed); for a list "end of list", for a <dl> "end of
// definition list" (the role word the simulation gives a <dl>: preset's
// voChromeRoleWords), never with the list's name; for a table (a grid or
// treegrid too) "end of table", never with its name.
func voGroupEndWords(a *announcer, t *voTree, n int) string {
	if voTableEndNode(t, n) {
		return voWords["tableStopEnd"]
	}
	if !voLandmarkNode(t, n) {
		word := "list"
		if t.nodes[n].role == "DescriptionList" {
			word = "definition list"
		}
		return fmt.Sprintf(voWords["listStopEnd"], word)
	}
	words := strings.TrimSpace(collapseSpace(t.nodes[n].name) + " " + voRoleWords(a, t, n))
	return fmt.Sprintf(voWords["landmarkEnd"], words)
}

// voSayGroupEnd puts cur on the end of group n of t (a landmark, a list or a
// table) and says it, with Mouse pointer Follows taking the pointer to the
// group.
// Focus stays where it is, and the end has no hint or help tag (VO+Shift+N
// and VO+Shift+H say nothing there, see voHintKey).
func voSayGroupEnd(a *announcer, cur *voCursor, t *voTree, n int) error {
	voSetItem(cur, t, n)
	cur.endOf, cur.cell = t.nodes[n].id, nil
	sayVOOwn(a, voGroupEndWords(a, t, n))
	return voPointerFollow(a, t, n)
}

// voGroupCrossing says what a's VoiceOver says as its cursor moves from
// item from (-1 for none) to item to of t, Grouping behavior Bookend or
// Announce groups: for each group it leaves, innermost first, "end of
// <role>" (Bookend) or "out of <role>" (Announce); then for each group it
// enters, outermost first, "<role>". Standard and Ignore say nothing.
//
// focusing is set when the move focuses the item: its focus speech names the
// groups it enters itself, so none are said here for them.
func voGroupCrossing(a *announcer, t *voTree, from, to int, focusing bool) {
	g := voNavOf(a).grouping
	if !t.flatGroups || (g != preset.VoiceOverGroupingBookend && g != preset.VoiceOverGroupingAnnounce) {
		return
	}
	was, now := voFlatGroupsOf(t, from), voFlatGroupsOf(t, to)
	leave, enter := "groupBookendEnd", "groupBookendStart"
	if g == preset.VoiceOverGroupingAnnounce {
		leave, enter = "groupAnnounceLeave", "groupAnnounceEnter"
	}
	var said []string
	for _, p := range was {
		if !slices.Contains(now, p) {
			if w := voRoleWords(a, t, p); w != "" {
				said = append(said, fmt.Sprintf(voWords[leave], w))
			}
		}
	}
	for i := len(now) - 1; i >= 0 && !focusing; i-- {
		if p := now[i]; !slices.Contains(was, p) {
			if w := voRoleWords(a, t, p); w != "" {
				said = append(said, fmt.Sprintf(voWords[enter], w))
			}
		}
	}
	sayVOOwn(a, said...)
}

// voWillFocus reports whether voFocus moves keyboard focus to item n of t.
func voWillFocus(a *announcer, t *voTree, n int) bool {
	if n < 0 {
		return false
	}
	node := t.nodes[n]
	if !node.focusable || node.backend == 0 || !voTracking(a) {
		return false
	}
	f := voFocused(a)
	return f == nil || f.NodeID != node.backend
}

// voIgnoreGroups is fe with the groups VoiceOver doesn't announce left out
// of its context, with Grouping behavior Ignore groups (tables stay: they
// always require interaction); fe itself for any other. NVDA reads fe as
// it is.
func voIgnoreGroups(a *announcer, fe *preset.FocusedElement) *preset.FocusedElement {
	if fe == nil || len(fe.Context) == 0 || voNavOf(a).grouping != preset.VoiceOverGroupingIgnore {
		return fe
	}
	keep := make([]preset.ContextItem, 0, len(fe.Context))
	for _, c := range fe.Context {
		if voGroupRoles[c.Role] && c.Role != "row" && !slices.Contains(tableRoles, c.Role) {
			continue
		}
		keep = append(keep, c)
	}
	if len(keep) == len(fe.Context) {
		return fe
	}
	c := *fe
	c.Context = keep
	return &c
}

// voWrapTo is the index of items VoiceOver's cursor goes to past an edge:
// the first (forward) or last, with cursor wrapping on; -1 with it off, or
// no items.
func voWrapTo(a *announcer, n int, forward bool) int {
	if !voNavOf(a).wrap || n == 0 {
		return -1
	}
	if forward {
		return 0
	}
	return n - 1
}

// voWrapCue plays VoiceOver's wrap sound (voSoundWrap) as its cursor wraps
// round (voWrapTo), before the item it lands on is said, and returns the
// words for a result, "it wrapped around (…)": "Mute sound effects"
// silences the sound as it does the others (muteVoiceOverSounds).
func voWrapCue(a *announcer) string {
	sayVO(a, voSoundWrap)
	return voSoundPhrase(a, "cursor wrapping is on; VoiceOver plays its wrap sound before the item", "cursor wrapping is on; sound effects are muted, so VoiceOver plays no wrap sound")
}

// voPointerFollow moves the real mouse pointer to item n of t, as
// VO-Fn-Command-F5 does, when a's VoiceOver's Mouse pointer follows its
// cursor; best effort: an item with no place leaves it.
func voPointerFollow(a *announcer, t *voTree, n int) error {
	if voNavOf(a).pointer != preset.VoiceOverPointerFollows || n < 0 {
		return nil
	}
	x, y, ok := voItemCentre(a, t, n)
	if !ok {
		return nil
	}
	if err := mouseOf(a).Move(x, y); err != nil {
		return err
	}
	voPointerMoved(a, x, y)
	return nil
}

// voPointerMovesCursor is the pointer moved to (x, y) by a hover, with a's
// lock held: when VoiceOver's Mouse pointer moves its cursor, the cursor
// goes to the item there and says it, as VO-Shift-Fn-F5 does, unless it is
// on that item already. NVDA's mouse tracking heard the move as ever.
func voPointerMovesCursor(a *announcer, x, y float64) error {
	if voNavOf(a).pointer != preset.VoiceOverPointerMoves || a.cdp == nil || a.page == nil {
		return nil
	}
	cur := voCursorOf(a)
	if at := [2]float64{x, y}; cur.hoverSet && cur.hoverAt == at {
		return nil // the pointer hasn't moved since the last check
	} else {
		cur.hoverAt, cur.hoverSet = at, true
	}
	t, err := buildVoTree(a)
	if err != nil || t.root < 0 {
		return err
	}
	n, _, err := voPointerItem(a, t, x, y)
	if err != nil || n < 0 {
		return err
	}
	if cur.focus == 0 && cur.item == t.nodes[n].id {
		return nil
	}
	cutOffVO(a, a.batchFrom, len(a.said))
	cur.readyTree = t // the key reads no tree of its own
	_, err = voCursorKey(a, parseKey("VO+Shift+Fn+F5"))
	cur.readyTree = nil
	return err
}

// voRedundantName reports whether name is what a's VoiceOver has just said
// (its last utterance, whole), with Skip redundant labels on.
func voRedundantName(a *announcer, name string) bool {
	name = collapseSpace(name)
	if !voNavOf(a).skipLabels || name == "" || a.vo == nil || len(a.vo.lastSpeech) == 0 {
		return false
	}
	return strings.EqualFold(collapseSpace(strings.Join(a.vo.lastSpeech, " ")), name)
}

// voSkipRedundant is words, VoiceOver's speech for a control named name,
// without its name when VoiceOver has just said it (Skip redundant labels).
// A control said by its name alone keeps it.
func voSkipRedundant(a *announcer, name string, words []string) []string {
	if len(words) < 2 || !voRedundantName(a, name) {
		return words
	}
	i := slices.IndexFunc(words, func(w string) bool { return strings.EqualFold(collapseSpace(w), collapseSpace(name)) })
	if i < 0 {
		return words
	}
	return slices.Delete(slices.Clone(words), i, i+1)
}

// voSkipRedundantSaid is voSkipRedundant for focus speech, items merged
// with NVDA's: VoiceOver's share of the name is dropped, NVDA's kept.
func voSkipRedundantSaid(a *announcer, name string, items []preset.Announcement) []preset.Announcement {
	if !voRedundantName(a, name) {
		return items
	}
	vo := 0
	for _, it := range items {
		if it.VoiceOver {
			vo++
		}
	}
	if vo < 2 {
		return items
	}
	for i, it := range items {
		if it.VoiceOver && strings.EqualFold(collapseSpace(it.Text), collapseSpace(name)) {
			out := slices.Clone(items)
			if it.NVDA {
				out[i].VoiceOver = false
				return out
			}
			return slices.Delete(out, i, i+1)
		}
	}
	return items
}

// voFastSearchKey reports whether k is fast searching's key for a's
// VoiceOver: Command (Meta) on the side its key pop-up picks (key.rightMeta;
// the left by default) and a letter, with Shift or not, fast searching on,
// out of a text field (where Command-letter edits). The other side's
// Command-letter isn't: it goes on as with fast searching off.
func voFastSearchKey(a *announcer, k key) bool {
	nav := voNavOf(a)
	return nav.fastSearches && !k.vo && !k.nvda && !k.ctrl && !k.alt && !k.fn &&
		(k.meta || k.cmd) && nav.fastSearchKey.Takes(k.rightMeta) && isLetterKey(k) && a.page != nil && !inTextField(a)
}

// voFastSearch moves a's VoiceOver cursor, with t its page and all the
// items in reading order, to the next item (forward) after item (-1 for
// none) whose text starts with letter, else the previous one; with none,
// it plays the not-found sound. It reports what happened.
func voFastSearch(a *announcer, t *voTree, all []int, item int, letter string, forward bool, moveTo func(int) error) (string, error) {
	at := slices.Index(all, item)
	match := func(n int) bool {
		s := voFastSearchText(a, t, n)
		r, _ := utf8.DecodeRuneInString(s)
		return s != "" && strings.EqualFold(string(r), letter)
	}
	dir := map[bool]string{true: "next", false: "previous"}[forward]
	if forward {
		for i := at + 1; i < len(all); i++ {
			if match(all[i]) {
				return voFastSearchFound(all[i], dir, letter, moveTo)
			}
		}
	} else {
		if at < 0 {
			at = len(all)
		}
		for i := at - 1; i >= 0; i-- {
			if match(all[i]) {
				return voFastSearchFound(all[i], dir, letter, moveTo)
			}
		}
	}
	sayVO(a, voSoundNotFound)
	return fmt.Sprintf("VoiceOver's fast searching found no %s item starting with %q: %s, its cursor stayed. %s", dir, letter, voSoundPhrase(a, "it plays a sound and says nothing", "it says nothing"), voHandled), nil
}

// voFastSearchFound moves the cursor to n, fast searching's find.
func voFastSearchFound(n int, dir, letter string, moveTo func(int) error) (string, error) {
	if err := moveTo(n); err != nil {
		return "", err
	}
	return fmt.Sprintf("VoiceOver's fast searching moved its cursor to the %s item starting with %q. %s", dir, letter, voHandled), nil
}

// voFastSearchText is the text item n of t starts with, for fast searching:
// its name, else its text (a group's own name alone: its items' text is
// theirs), leading spaces and punctuation left out.
func voFastSearchText(a *announcer, t *voTree, n int) string {
	s := collapseSpace(t.nodes[n].name)
	if s == "" && voTreeKind(t, n) != voGroup || t.nodes[n].role == "StaticText" {
		s = voTreeTextWords(t, n, false)
	}
	return strings.TrimLeftFunc(s, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
}

// voInitialFirstItem puts a's VoiceOver cursor on its page's first item and
// says it, with Initial position First item in window; it reports whether
// it did.
func voInitialFirstItem(a *announcer, cur *voCursor) bool {
	if voNavOf(a).initial != preset.VoiceOverInitialFirstItem {
		return false
	}
	t, err := buildVoTree(a)
	if err != nil || t.root < 0 {
		return false
	}
	return voInitialFirstItemIn(a, cur, t)
}

// voInitialFirstItemIn is voInitialFirstItem on the tree t already built.
func voInitialFirstItemIn(a *announcer, cur *voCursor, t *voTree) bool {
	all := voDropFlatGroups(t, voFlat(t, t.root, nil))
	if len(all) == 0 {
		return false
	}
	voSetItem(cur, t, all[0])
	cur.cell = voCellPlace(a, t, all[0])
	voGroupCrossing(a, t, -1, all[0], false)
	voSayItem(a, t, all[0], voSpeak(a, t, all[0]))
	return true
}

// voTabInteract starts interacting with the control focus moved to by Tab
// (backendDOMNodeId id), with "Automatically interact when using tab key"
// on: a slider, stepper, splitter or text field, as VO-Shift-Down does, its
// interact sound played. Anything else is left as focus speech says it.
func voTabInteract(a *announcer, id int) {
	if voNavOf(a).tabInteractOff || id == 0 || a.page == nil {
		return
	}
	cur := voCursorOf(a)
	if cur.untracked {
		return
	}
	t, err := buildVoTree(a)
	if err != nil || t.root < 0 {
		return
	}
	n, ok := t.byBackend[id]
	if !ok {
		return
	}
	item, _ := voLocate(t, n)
	if item < 0 || voInteractKindOf(a, t, voElementOf(t, item)) == voNotInteractive {
		return
	}
	voSetItem(cur, t, item)
	cur.control, cur.text = t.nodes[item].id, voTextPos{field: voInteractKindOf(a, t, voElementOf(t, item)) == voTextControl}
	// The sound is part of landing on the control, not speech cutting
	// VoiceOver's pause short: the focus's hint still waits (hints.go).
	hint := a.hint
	sayVO(a, voSoundInteract)
	if voInteractKindOf(a, t, voElementOf(t, item)) == voTextControl {
		a.hint = hint // a range control's hint says to begin interacting: it already is
	}
}

// voMayInteract reports whether the focused element fe may be one VoiceOver
// interacts with (see voInteractKindOf), so that Tab need not build the page's
// tree for any other. True when fe is not known.
func voMayInteract(fe *preset.FocusedElement) bool {
	if fe == nil {
		return true
	}
	if f := preset.VoiceOverFocus(fe); f != nil {
		fe = f
	}
	if fe.Editable {
		return true
	}
	if fe.Role != nil {
		switch *fe.Role {
		case "slider", "spinbutton", "textbox", "searchbox", "separator":
			return true
		}
	}
	return false
}

// noteTabKey records whether the action b performs now is a Tab key press
// (tab), for "Automatically interact when using tab key", and whether it
// runs off the page's end (off).
func noteTabKey(b *Browser, tab, off bool) {
	if a := b.announcer; a != nil {
		a.mu.Lock()
		a.voTab, a.voTabOff = tab, off
		a.mu.Unlock()
	}
}

// tabLeavesPage reports whether a Tab (Shift+Tab) press starts on the page's
// last (first) element in tab order, so that focus leaves the page. Elements
// in shadow trees and frames are not counted.
func tabLeavesPage(b *Browser, shift bool) bool {
	v, err := b.active.Evaluate(`(shift) => {
  const ae = document.activeElement;
  if (!ae || ae === document.body || ae === document.documentElement) return false;
  const sel = 'a[href],area[href],button,input:not([type=hidden]),select,textarea,summary,iframe,[contenteditable],[tabindex]';
  const ok = e => !e.matches(':disabled') && e.tabIndex >= 0 && !e.hidden && e.getClientRects().length > 0 &&
    getComputedStyle(e).visibility !== 'hidden' && !e.closest('[inert]');
  const all = [...document.querySelectorAll(sel)].filter(ok);
  const pos = all.filter(e => e.tabIndex > 0).sort((x, y) => x.tabIndex - y.tabIndex);
  const order = pos.concat(all.filter(e => e.tabIndex === 0));
  if (!order.length) return false;
  return (shift ? order[0] : order[order.length - 1]) === ae;
}`, shift)
	ok, _ := v.(bool)
	return err == nil && ok
}
