package session

import (
	"fmt"
	"slices"
	"strings"

	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// VoiceOver's hot spots and window spots, from Apple's navigation commands
// (https://support.apple.com/guide/voiceover/cpvokys04/mac) and "Use
// VoiceOver hot spots on Mac" (https://support.apple.com/guide/voiceover/vo14092/mac):
//
//   - VO-Shift-[number] sets a hot spot on the item in the VoiceOver cursor,
//     or removes it when the cursor is on that hot spot's item ("jump to it,
//     then press VO-Shift with the same number"). Up to ten, one for each
//     number key, kept per tab and URL (without its fragment) as web spots
//     are, on the item's backendDOMNodeId (a text item's element's when the
//     text is all it holds, so the page replacing the text keeps it;
//     voHotSpotAnchor).
//   - VO-[number] jumps there as a rotor jump does (voJump); VO-Command-
//     [number] hears a description of it, its item's text, without moving.
//   - VO-Command-Shift-[number] toggles watching it for changes: the page
//     watches the item (announcer.go's hotspot(), keyed by its
//     backendDOMNodeId, as the item under the cursor is watched,
//     vocursorchange.go), and a change to its text or value is said as its
//     new text, by VoiceOver alone, wherever its cursor is.
//   - VO-Shift-X opens the Hot Spot Chooser, a menu like the Item Chooser,
//     of the hot spots by number.
//   - VO-Right Brace / Left Brace move to the next / previous hot spot in
//     the page's order; VO-Right Bracket / Left Bracket to the next /
//     previous window spot of all (web spots and auto web spots, the
//     rotor's Window Spots list: voWindowSpotItems), where VO-Command-Bracket
//     keeps to the web spots the user set (voWebSpotKey).
//   - With none, VoiceOver plays voSoundNotFound and says nothing.
//   - An activity can carry its own hot spots (Apple's 10.9 appendix lists
//     "Verbosity, Voices, and Hot Spots" among its settings; Apple prints
//     nothing more: low confidence): with preset.VoiceOverActivity's
//     HotSpots, while it is in force, every key above (and dropping a marked
//     item on hot spot N) uses the activity's own set, per tab and URL, kept
//     for the session; the session's own set is back once it isn't
//     (voHotSetName). Each tab's page keeps its own marks (hotMarked); a
//     switch, or entering a tab whose marks follow another set, unmarks
//     the old set's watched items and marks the new set's
//     (voFollowHotSpots), and a change of a set not in force
//     isn't said (voHotSpotWatched).
//
// Apple prints none of what VoiceOver says for them: the confirmations
// ("Hot spot 1 set"), the toggle's words, the chooser's name and items and
// the watched change's wording are low confidence (voWords). NVDA hears
// none of it: VO keys never reach it.

// voHotSpot is one hot spot: its item's backendDOMNodeId (0 for none), and
// whether it is watched for changes.
type voHotSpot struct {
	backend int
	watched bool
}

// voHotSpots are a page's ten hot spots, by number key (0-9).
type voHotSpots [10]voHotSpot

// voHotSpotNumbers are the number keys in the order VoiceOver lists them:
// 1 to 9, then 0.
var voHotSpotNumbers = []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 0}

// voShiftedDigits are the US layout's characters of Shift with a number key,
// by the number (")" is Shift-0).
const voShiftedDigits = ")!@#$%^&*("

// voHotSpotDigit is the number key k is (0-9): a digit ("1", "Digit1"), or
// the character Shift gives it ("!" for Shift-1), which is then Shift with
// it (shift set). ok is false for any other key, and for Fn with a digit,
// a function key (VO-Fn-3).
func voHotSpotDigit(k key) (digit int, shift, ok bool) {
	if k.fn {
		return 0, false, false
	}
	base := k.base
	if d, found := strings.CutPrefix(base, "Digit"); found {
		base = d
	}
	if len(base) != 1 {
		return 0, false, false
	}
	if base[0] >= '0' && base[0] <= '9' {
		return int(base[0] - '0'), k.shift, true
	}
	if i := strings.IndexByte(voShiftedDigits, base[0]); i >= 0 {
		return i, true, true
	}
	return 0, false, false
}

// voIsHotSpotKey reports whether k is a hot spot number key (voHotSpotDigit).
func voIsHotSpotKey(k key) bool {
	_, _, ok := voHotSpotDigit(k)
	return ok
}

// voHotSpotsOf are the hot spots of a's tab at its URL (without its
// fragment) in the set in force (voHotSetName), made when there are none
// yet.
func voHotSpotsOf(a *announcer) *voHotSpots {
	url, _, _ := strings.Cut(a.page.URL(), "#")
	set := voHotSet(a, voHotSetName(a), true)
	if set[a.page] == nil {
		set[a.page] = map[string]*voHotSpots{}
	}
	if set[a.page][url] == nil {
		set[a.page][url] = &voHotSpots{}
	}
	return set[a.page][url]
}

// voHotSetName is the name of the activity in force on a when it keeps its
// own hot spots (preset.VoiceOverActivity's HotSpots), "" for the
// session's own set.
func voHotSetName(a *announcer) string {
	if act, ok := voActivityOf(a, a.voAct.current); ok && act.HotSpots != nil && *act.HotSpots {
		return act.Name
	}
	return ""
}

// voHotSet is hot spot set name of a's VoiceOver ("" for the session's own,
// else an activity's), per tab then URL: made when there is none yet with
// create, else perhaps nil.
func voHotSet(a *announcer, name string, create bool) map[any]map[string]*voHotSpots {
	if name == "" {
		if a.vo.hot == nil && create {
			a.vo.hot = map[any]map[string]*voHotSpots{}
		}
		return a.vo.hot
	}
	if a.vo.actHot[name] == nil && create {
		if a.vo.actHot == nil {
			a.vo.actHot = map[string]map[any]map[string]*voHotSpots{}
		}
		a.vo.actHot[name] = map[any]map[string]*voHotSpots{}
	}
	return a.vo.actHot[name]
}

// voHotSpotsIn are the hot spots of a's tab at its URL in set name, nil for
// none.
func voHotSpotsIn(a *announcer, name string) *voHotSpots {
	if a.vo == nil || a.page == nil {
		return nil
	}
	url, _, _ := strings.Cut(a.page.URL(), "#")
	return voHotSet(a, name, false)[a.page][url]
}

// voSwitchHotSpots has the page follow a change of the hot spot set in
// force from set from to set to (voSwitchActivity): the items watched in
// from alone stop being watched, those watched in to are watched, at a's
// tab and URL. Best effort: an item of another document isn't reached, and
// voHotSpotWatched leaves out any change of a set not in force anyway.
func voSwitchHotSpots(a *announcer, from, to string) {
	if from == to {
		return
	}
	watched := func(s *voHotSpots) []int {
		var ids []int
		if s != nil {
			for _, h := range s {
				if h.watched && h.backend != 0 {
					ids = append(ids, h.backend)
				}
			}
		}
		return ids
	}
	old, next := watched(voHotSpotsIn(a, from)), watched(voHotSpotsIn(a, to))
	for _, id := range old {
		if !slices.Contains(next, id) {
			voMarkHotSpot(a, id, false)
		}
	}
	for _, id := range next {
		if !slices.Contains(old, id) {
			voMarkHotSpot(a, id, true)
		}
	}
}

// voFollowHotSpots has a's page follow the hot spot set in force: the page's
// marks follow the set a.vo.hotMarked records for it ("" at first), and are
// switched to the one in force when that differs (voSwitchHotSpots). Each tab
// is its own page, so a set changed while another tab was active is caught up
// when this one is entered (announcer.go), not only when the activity changes.
func voFollowHotSpots(a *announcer) {
	if a.vo == nil || a.page == nil {
		return
	}
	now := voHotSetName(a)
	was := a.vo.hotMarked[a.page]
	if was == now {
		return
	}
	voSwitchHotSpots(a, was, now)
	if a.vo.hotMarked == nil {
		a.vo.hotMarked = map[any]string{}
	}
	a.vo.hotMarked[a.page] = now
}

// voSpotItem is the item with backendDOMNodeId id as a spot command says
// and jumps to it, false when VoiceOver doesn't reach it (gone, or outside
// the active modal dialog).
func voSpotItem(a *announcer, buf *vbuf, id int) (voItem, bool) {
	n, ok := buf.byBackend[id]
	if id == 0 || !ok || !voReaches(buf, n, voScope(buf)) {
		return voItem{}, false
	}
	text := preset.VoiceOverItemWith(a.lang, buf.nodes[n].field, voOptions(a))
	if buf.nodes[n].internal == "StaticText" {
		text = voNodeText(buf, n)
	}
	return voItem{node: n, text: text, name: text}, true
}

// voHotSpotAnchor is the backendDOMNodeId a hot spot on buffer node n is
// kept on: a text item's element when the text is all it holds (the page
// replacing its text, as a chat or status line does, makes a new text
// node), else n's own; 0 for none.
func voHotSpotAnchor(buf *vbuf, n int) int {
	if n < 0 {
		return 0
	}
	nd := buf.nodes[n]
	if p := nd.parent; nd.internal == "StaticText" && p >= 0 && p != buf.root && len(buf.nodes[p].children) == 1 && buf.nodes[p].ax.BackendNodeID != 0 {
		if r := buf.nodes[p].ax.Role; r == nil || (r.Value != "RootWebArea" && r.Value != "WebArea") {
			return buf.nodes[p].ax.BackendNodeID
		}
	}
	return nd.ax.BackendNodeID
}

// voHotSpotItem is the item of the hot spot kept on backendDOMNodeId id
// (voHotSpotAnchor): the element itself when VoiceOver reaches it, else the
// first item in it VoiceOver reaches; false for none.
func voHotSpotItem(a *announcer, buf *vbuf, id int) (voItem, bool) {
	if it, ok := voSpotItem(a, buf, id); ok && it.text != "" {
		return it, true
	}
	n, ok := buf.byBackend[id]
	if id == 0 || !ok {
		return voItem{}, false
	}
	scope := voScope(buf)
	for _, m := range buf.order {
		if m != n && buf.isInside(m, n) && voReaches(buf, m, scope) {
			if it, ok := voSpotItem(a, buf, buf.nodes[m].ax.BackendNodeID); ok {
				return it, true
			}
		}
	}
	return voItem{}, false
}

// voSpotItems are the items with backendDOMNodeIds ids VoiceOver reaches,
// each once, in the page's order.
func voSpotItems(a *announcer, buf *vbuf, ids []int) []voItem {
	var items []voItem
	for _, id := range ids {
		it, ok := voSpotItem(a, buf, id)
		if ok && !slices.ContainsFunc(items, func(x voItem) bool { return x.node == it.node }) {
			items = append(items, it)
		}
	}
	slices.SortFunc(items, func(x, y voItem) int { return buf.orderOf[x.node] - buf.orderOf[y.node] })
	return items
}

// voHotSpotWords is what VoiceOver says for hot spot number d: voWords'
// entry word with the number.
func voHotSpotWords(word string, d int) string {
	return fmt.Sprintf(voWords[word], d)
}

// voHotSpotKey handles VO-[number] (jump), VO-Shift-[number] (set or
// remove; shift), VO-Command-[number] (describe; cmd) and VO-Command-
// Shift-[number] (toggle watching) for hot spot number d.
func voHotSpotKey(a *announcer, d int, shift, cmd bool) (bool, *string, error) {
	handled := func(msg string) (bool, *string, error) { return true, &msg, nil }
	const reached = " The key reached neither NVDA nor the page."
	buf, err := voBuf(a)
	if err != nil {
		return true, nil, err
	}
	spots := voHotSpotsOf(a)
	spot := &spots[d]
	if shift && !cmd { // set or remove
		n := voCursorNode(a, buf)
		id := voHotSpotAnchor(buf, n)
		if id == 0 {
			return handled(fmt.Sprintf("VoiceOver's cursor isn't on an item: hot spot %d is as it was, and nothing was said.", d) + reached)
		}
		if spot.backend == id {
			was := spot.watched
			*spot = voHotSpot{}
			if was {
				voUnwatchHotSpot(a, id, *spots)
			}
			sayVOOwn(a, voHotSpotWords("hotSpotRemoved", d))
			return handled(fmt.Sprintf("VoiceOver removed hot spot %d from the item in its cursor (and stopped watching it, if it was).", d) + reached)
		}
		old, was := spot.backend, spot.watched
		*spot = voHotSpot{backend: id}
		if was {
			voUnwatchHotSpot(a, old, *spots)
		}
		sayVOOwn(a, voHotSpotWords("hotSpotSet", d))
		return handled(fmt.Sprintf("VoiceOver set hot spot %d on the item in its cursor: VO+%d jumps there, VO+Command+%d describes it, VO+Command+Shift+%d watches it for changes, VO+Shift+%d on it again removes it.", d, d, d, d, d) + reached)
	}
	it, ok := voHotSpotItem(a, buf, spot.backend)
	if !ok {
		sayVO(a, voSoundNotFound)
		if spot.backend == 0 {
			return handled(fmt.Sprintf("This page has no hot spot %d (VO+Shift+%d sets it on the item in VoiceOver's cursor): %s, its cursor stayed.", d, d, voSoundPhrase(a, "VoiceOver plays a sound and says nothing", "VoiceOver says nothing")) + reached)
		}
		return handled(fmt.Sprintf("Hot spot %d's item is no longer on the page (or outside the open dialog): %s, its cursor stayed.", d, voSoundPhrase(a, "VoiceOver plays a sound and says nothing", "VoiceOver says nothing")) + reached)
	}
	switch {
	case cmd && shift: // toggle watching
		spot.watched = !spot.watched
		if spot.watched {
			if !voMarkHotSpot(a, spot.backend, true) {
				spot.watched = false
				return handled(fmt.Sprintf("VoiceOver couldn't watch hot spot %d's item: the page didn't let it be marked. Nothing was said.", d) + reached)
			}
			sayVOOwn(a, voHotSpotWords("hotSpotWatchOn", d))
			return handled(fmt.Sprintf("VoiceOver is watching hot spot %d: a change to its item's text or value is said (by VoiceOver alone) as the item's new text, wherever its cursor is, until VO+Command+Shift+%d again.", d, d) + reached)
		}
		voUnwatchHotSpot(a, spot.backend, *spots)
		sayVOOwn(a, voHotSpotWords("hotSpotWatchOff", d))
		return handled(fmt.Sprintf("VoiceOver stopped watching hot spot %d.", d) + reached)
	case cmd: // describe
		sayVO(a, it.text)
		return handled(fmt.Sprintf("VoiceOver described hot spot %d's item; its cursor stayed.", d) + reached)
	}
	if err := voJump(a, buf, it); err != nil {
		return true, nil, err
	}
	return handled(fmt.Sprintf("VoiceOver moved its cursor to hot spot %d (focus too, when the item takes focus).", d) + reached)
}

// voUnwatchHotSpot has the page stop watching the item with backendDOMNodeId
// id, unless another of spots (the page's hot spots as they are now) still
// watches it.
func voUnwatchHotSpot(a *announcer, id int, spots voHotSpots) {
	if id == 0 || slices.ContainsFunc(spots[:], func(s voHotSpot) bool { return s.backend == id && s.watched }) {
		return
	}
	voMarkHotSpot(a, id, false)
}

// voHotSpotMarkJS marks this node as a watched hot spot's item (on) or no
// longer one, by its backendDOMNodeId id; it reports whether the page side
// took it.
const voHotSpotMarkJS = `function (id, on) {
  const an = window.__aclioAnnouncer;
  if (!an || !an.hotspot) return false;
  an.hotspot(this, id, on);
  return true;
}`

// voMarkHotSpot has the item with backendDOMNodeId id's document watch it
// for changes (on) or stop, reporting whether it could.
func voMarkHotSpot(a *announcer, id int, on bool) bool {
	if a.cdp == nil || id == 0 {
		return false
	}
	obj, err := resolveBackend(a.cdp, id, voGroupName)
	if err != nil || obj == "" {
		return false
	}
	defer a.cdp.Send("Runtime.releaseObjectGroup", map[string]any{"objectGroup": voGroupName}) //nolint:errcheck // best-effort cleanup
	var res struct {
		Result struct {
			Value bool `json:"value"`
		} `json:"result"`
	}
	if err := cdpSend(a.cdp, "Runtime.callFunctionOn", map[string]any{
		"objectId":            obj,
		"functionDeclaration": voHotSpotMarkJS,
		"arguments":           []map[string]any{{"value": id}, {"value": on}},
		"returnByValue":       true,
	}, &res); err != nil {
		return false
	}
	return res.Result.Value
}

// voHotSpotWatched reports whether a hot spot of a's tab at its URL, in the
// set in force (voHotSetName), watches the item with backendDOMNodeId id.
func voHotSpotWatched(a *announcer, id int) bool {
	if id == 0 {
		return false
	}
	spots := voHotSpotsIn(a, voHotSetName(a))
	return spots != nil && slices.ContainsFunc(spots[:], func(s voHotSpot) bool { return s.backend == id && s.watched })
}

// voHotSpotChange handles a watched hot spot's change from the page (its
// cursor entry, what "hotspot"): the item with backendDOMNodeId spot now
// has text. VoiceOver alone says it, when on and the item is still
// watched, unless something else says it already: focus speech for the
// focused element, its live region (live, with VoiceOver's web
// announcements on), the change under the cursor (the page leaves those
// out, covered).
func voHotSpotChange(a *announcer, spot int, text string, live bool) {
	if !voHotSpotWatched(a, spot) || voFocusedNode(a, spot) {
		return
	}
	if live && voWebAnnouncements(a) {
		return
	}
	if t := collapseSpace(text); t != "" {
		sayVO(a, t)
	}
}

// voHotSpotsInOrder are the page's hot spots VoiceOver reaches, by number
// (1 to 9, then 0), each with its number.
func voHotSpotsInOrder(a *announcer, buf *vbuf) ([]voItem, []int) {
	spots := voHotSpotsOf(a)
	var items []voItem
	var nums []int
	for _, d := range voHotSpotNumbers {
		if it, ok := voHotSpotItem(a, buf, spots[d].backend); ok {
			items, nums = append(items, it), append(nums, d)
		}
	}
	return items, nums
}

// voOpenHotSpotChooser opens the Hot Spot Chooser (VO-Shift-X): the page's
// hot spots by number, as the Item Chooser lists items; with none,
// VoiceOver plays voSoundNotFound.
func voOpenHotSpotChooser(a *announcer) (bool, *string, error) {
	handled := func(msg string) (bool, *string, error) { return true, &msg, nil }
	buf, err := voBuf(a)
	if err != nil {
		return true, nil, err
	}
	items, _ := voHotSpotsInOrder(a, buf)
	if len(items) == 0 {
		sayVO(a, voSoundNotFound)
		return handled("This page has no hot spots (VO+Shift+1 … 0 sets one on the item in VoiceOver's cursor): " + voSoundPhrase(a, "VoiceOver plays a sound and says nothing", "VoiceOver says nothing") + ", and its Hot Spot Chooser didn't open. The key reached neither NVDA nor the page.")
	}
	name := voWords["hotSpotChooser"]
	m := &voMenu{chooser: true, buf: buf, url: a.page.URL(), lists: []voList{{name: name, items: items}}}
	a.vo.menu = m
	voFilter(m)
	sayVOOwn(a, name)
	sayVO(a, voMenuItemSaid(a, m))
	return handled(fmt.Sprintf("VoiceOver opened its Hot Spot Chooser (%s, the page's hot spots by number): ArrowUp / ArrowDown move through it, typing filters it, Enter or Space goes to the item, Escape closes. Keys go to it, not the page.", voCount(m)))
}

// voSpotKey handles VO-Right / Left Brace (which "}" / "{": the next /
// previous hot spot) and VO-Right / Left Bracket ("]" / "["; the next /
// previous window spot of all, web spots and auto web spots), moving the
// cursor as a rotor jump does; with none that way VoiceOver plays
// voSoundNotFound.
func voSpotKey(a *announcer, which string) (bool, *string, error) {
	handled := func(msg string) (bool, *string, error) { return true, &msg, nil }
	buf, err := voBuf(a)
	if err != nil {
		return true, nil, err
	}
	forward := which == "}" || which == "]"
	dir := map[bool]string{true: "next", false: "previous"}[forward]
	what, none := "hot spot", "This page has no hot spots (VO+Shift+1 … 0 sets one on the item in VoiceOver's cursor)"
	var items []voItem
	if which == "}" || which == "{" {
		items, _ = voHotSpotsInOrder(a, buf)
		slices.SortFunc(items, func(x, y voItem) int { return buf.orderOf[x.node] - buf.orderOf[y.node] })
	} else {
		what, none = "window spot", "This page has no web spots or auto web spots"
		items = voWindowSpotItems(a, buf, voRotorItems(a, buf, preset.VoiceOverRotorWebSpots)) // the rotor's Window Spots
	}
	it, ok := voNext(a, buf, items, forward)
	if !ok {
		sayVO(a, voSoundNotFound)
		if len(items) == 0 {
			return handled(none + ": " + voSoundPhrase(a, "VoiceOver plays a sound and says nothing", "VoiceOver says nothing") + ", its cursor stayed. The key reached neither NVDA nor the page.")
		}
		return handled(fmt.Sprintf("VoiceOver found no %s %s from its cursor (%s): its cursor stayed, and the key reached neither NVDA nor the page.", dir, what, voSoundPhrase(a, "it plays a sound and says nothing", "it says nothing")))
	}
	if err := voJump(a, buf, it); err != nil {
		return true, nil, err
	}
	return handled(fmt.Sprintf("VoiceOver moved its cursor to the %s %s; the key reached neither NVDA nor the page.", dir, what))
}
