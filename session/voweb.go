package session

import (
	"fmt"
	"net/url"
	"slices"
	"strings"

	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// VoiceOver Utility's Web > Navigation and Web Rotor settings
// (https://support.apple.com/guide/voiceover/cpvouwebnavigation/mac), which
// the preset sets (preset.Preset's VoiceOverNavigateImages,
// VoiceOverWebAnnouncementsOff, VoiceOverRowColumnNumbersOff,
// VoiceOverGroupTableItems, VoiceOverAlwaysAllowKeyboardNav,
// VoiceOverWebRotor):
//
//   - Navigate Images: With Descriptions (the default) is an image item for
//     the VoiceOver cursor only when Chrome hands it a description: a name
//     (alt text), or for an <img> without one its URL tail
//     (voImageURLName, Chromium's accessibilityLabel; medium confidence
//     that the setting counts it); Never makes no image an item (a
//     focusable one aside: it takes focus, as any control); Always makes an
//     image with neither one too, said as "image" (voImageSkipped). The
//     rotor's Images list and Quick Nav's G are unchanged. The first image
//     in a frame Chrome's image annotator makes eligible has a name,
//     Chrome's prompt, so it is an item under With Descriptions too
//     (voimage.go).
//   - Enable Web Announcements: with it off, VoiceOver says nothing for a
//     live region's change (liveSaid) or an ariaNotify call, doesn't cut
//     itself off for them, and its Notifications menu (VO+N) doesn't list
//     them. The busy regions are still tracked, so turning it on mid-way
//     can't speak a stale region. A live role="status" under the VoiceOver
//     cursor ("When status text changes under VoiceOver cursor", a separate
//     setting) is then spoken by the cursor, as nothing else says it. On by
//     default: Apple (vo34654) says "Web Announcements are turned on by
//     default."
//   - Toggle announcements for web region (Commands Help > Web; Apple,
//     vo34654 and vo15627, binds no key to it: the Commands menu, VO-H-H,
//     runs it): "Turn off Enable Web Announcements to silence announcements
//     from a single area of a webpage or from the entire page". With the
//     VoiceOver cursor on or in a live region (aria-live polite or
//     assertive, or role alert, status, log, marquee or timer) it silences
//     that region, else ("leave the VoiceOver cursor on the web area") the
//     whole page, ariaNotify included ("Some web announcements are not
//     associated with live regions, so you need to toggle announcements for
//     the whole webpage"); run again, it turns them on ("Select the command
//     again to re-enable it"). A silenced region (and any region inside it)
//     is as with the switch off, for that region alone: VoiceOver says
//     nothing for it, cuts nothing off, VO-N doesn't list it, and its busy
//     state is still tracked. "VoiceOver remembers your choice for that
//     website": for the session, by origin (voQuiet), the page by origin
//     alone and a region by its id, else its path of tags
//     (announcerJS's regionKey), so a reload or another page of the site
//     keeps it. Apple prints no words for the toggle: VoiceOver's here
//     (voWords) are low confidence. A silenced status under the VoiceOver
//     cursor, or silenced hot spot, counts as not live (voKeysSilenced), so
//     the cursor speaks it as with the switch off; Chrome's find bar count
//     keeps to the switch alone.
//   - Speak column and row numbers (on by default): with it off, a table
//     cell's speech, on focus and from the VoiceOver cursor, leaves out "row
//     R of N, column C of M" (preset.VoiceOverOptions); VO+Shift+T still
//     says it.
//   - When navigating web tables: Group items within (off by default, "Hear
//     a summary of a table and a summary of each cell as you navigate the
//     table using the arrow keys"): with it on, VO-Right / VO-Left take a
//     table as one item, said by its summary (its name, "table", its size),
//     and step over it as VO-Shift-Right / Left do; only VO-Shift-Down
//     enters it, where its cells are said as before (Apple doesn't say what
//     a cell's summary is: low confidence). VO-Command-Equals turns it on or
//     off for the table the cursor is on or in only (voGroupTablesKey).
//
//   - Navigate webpages by: DOM order (the default) walks the page item by
//     item. Grouping items ("Move the VoiceOver cursor from one group of
//     information to the next, such as from one paragraph to the next
//     paragraph", in any direction) makes each paragraph-level group one
//     item (voGroupingNode): a paragraph, block quote, figure caption or
//     list item, or a run of text in an element with no block inside, as
//     well as a heading or cell, items already. VO-Right / VO-Left step
//     from group to group, each said whole as VO-P reads it, "link" before
//     each link's text (voGroupingSpeech); VO-Up / VO-Down go to the group
//     above or below on the screen (voGroupingVertical); VO-Shift-Down
//     enters a group with links or controls, item by item. Apple prints no
//     words for it: low confidence.
//   - Always allow keyboard commands to navigate websites (Apple, vo27974:
//     "Some websites use keyboard commands for specific purposes, such as
//     using an arrow key to jump to another item, which causes the commands
//     to be unavailable for navigating text on the website"; with it on,
//     "websites that use keyboard commands may not function as expected").
//     Apple states no default; its wording makes it an opt-in, taken to be
//     off (low confidence). Off, Quick Nav leaves a key to the page while
//     focus is in a widget that handles it itself (voQuickNavLeavesKey,
//     voKeyWidgetRoles): every Quick Nav key in a role="application", the
//     arrows in a composite widget that moves with them (a list box, grid,
//     tree grid, tree, menu, menu bar, tab list, radio group, slider, spin
//     button, combo box).
//     The key then reaches NVDA and the page as with Quick Nav off. On,
//     Quick Nav takes them as anywhere else. VO keys, and two arrows
//     together, are VoiceOver's either way.
//
// NVDA hears none of it: a key Quick Nav leaves reaches it as any other, and
// it speaks every live region and ariaNotify call whatever VoiceOver
// silenced.
//
// Web > Web Rotor (https://support.apple.com/guide/voiceover/cpvouwebrotor/mac,
// preset.Preset's VoiceOverWebRotor) chooses the rotor's lists and their
// order (voRotor); the webpage summary and VO-Shift-I count only the lists it
// includes (Apple, vo15219: "The items you include in the VoiceOver rotor
// determine the details VoiceOver speaks in the webpage summary").
// VO-Command-F / N, the hot and window spots, single-key Quick Nav and the
// find commands are unaffected (voRotorItems).

// voWebSettings are VoiceOver's Web > Navigation and Web Rotor settings, the
// zero value its defaults.
type voWebSettings struct {
	navigateBy       preset.VoiceOverNavigateBy
	images           preset.VoiceOverNavigateImages
	announcementsOff bool
	numbersOff       bool
	groupTables      bool
	alwaysAllowKeys  bool
	// rotor is Web > Web Rotor's lists, in order; nil for VoiceOver's
	// default (preset.VoiceOverRotorDefault).
	rotor []preset.VoiceOverRotorList
}

// voWebOf is a's VoiceOver's Web settings, the defaults for no announcer.
func voWebOf(a *announcer) voWebSettings {
	if a == nil {
		return voWebSettings{}
	}
	return a.voWeb
}

// voOptions is a's VoiceOver's settings for focus speech
// (preset.AnnounceWith), its default speech verbosity among them (a
// control's level at Default, voSpeechVerbosity), read as the VoiceOver
// cursor reads its item while the cursor moves focus (announcer.voByCursor).
func voOptions(a *announcer) preset.VoiceOverOptions {
	o := preset.VoiceOverOptions{RowColumnNumbersOff: voWebOf(a).numbersOff}
	if a != nil {
		o.TableRowHeaderOff = a.voAnnounce.rowHeaderOff
		o.Controls = a.voControls
		o.SpeechVerbosity = voSpeechVerbosity(a.voText)
		o.Cursor = a.voByCursor
		o.Locale = a.voLocale
		if a.voBraille {
			o = voBrailleOptions(o)
		}
	}
	return o
}

// voAnnounce is what a's VoiceOver says of fe after prev (preset.AnnounceWith,
// with its settings).
func voAnnounce(a *announcer, fe, prev *preset.FocusedElement) []string {
	return preset.AnnounceWith(fe, prev, a.lang, voOptions(a))
}

// voCursorAnnounce is voAnnounce for the VoiceOver cursor reaching fe, not
// keyboard focus: a link's name before "link" (preset.VoiceOverOptions.Cursor).
func voCursorAnnounce(a *announcer, fe, prev *preset.FocusedElement) []string {
	o := voOptions(a)
	o.Cursor = true
	return preset.AnnounceWith(fe, prev, a.lang, o)
}

// voWebAnnouncements reports whether a's VoiceOver speaks web announcements
// (live regions, ariaNotify).
func voWebAnnouncements(a *announcer) bool { return !voWebOf(a).announcementsOff }

// voToggleRegionDesc is "Toggle announcements for web region", Apple's name
// for the command (Commands Help > Web), which has no key.
const voToggleRegionDesc = preset.VoiceOverToggleRegionCommand

// voQuietSite is what "Toggle announcements for web region" silenced on a
// site: the whole page, and regions by their key (announcerJS's regionKey).
type voQuietSite struct {
	page    bool
	regions map[string]bool
}

// webOrigin is the site of URL u, as VoiceOver remembers a silenced region
// or page for it: its scheme and host (with port) for a URL with a host,
// "file://" for a file, else u without its fragment.
func webOrigin(u string) string {
	p, err := url.Parse(u)
	if err != nil || p.Scheme == "" {
		return u
	}
	if p.Host != "" {
		return strings.ToLower(p.Scheme + "://" + p.Host)
	}
	if p.Scheme == "file" {
		return "file://"
	}
	return voURLNoFragment(u)
}

// voPageSilenced reports whether "Toggle announcements for web region"
// silenced the whole page for the site of a's page: VoiceOver then says no
// live region and no ariaNotify call there.
func voPageSilenced(a *announcer) bool {
	if a == nil || a.page == nil || len(a.voQuiet) == 0 {
		return false
	}
	s := a.voQuiet[webOrigin(a.page.URL())]
	return s != nil && s.page
}

// voRegionSilenced reports whether VoiceOver leaves out what the live region
// with root (a node of batch b) says: the page is silenced, or the region,
// or one around it, is on b's document's site.
func voRegionSilenced(a *announcer, b liveBatch, root int) bool {
	if a == nil || len(a.voQuiet) == 0 {
		return false
	}
	if voPageSilenced(a) {
		return true
	}
	s := a.voQuiet[webOrigin(b.DocLang.URL)]
	if s == nil || len(s.regions) == 0 {
		return false
	}
	for el := root; el != 0; el = b.Nodes[el].Parent {
		if k := b.Nodes[el].Key; k != "" && s.regions[k] {
			return true
		}
	}
	return false
}

// voKeysSilenced reports whether VoiceOver is silenced for a live region on the
// site of url whose region keys (itself and those around it) are keys: the
// page is silenced there, or one of them is. A silenced region counts as not
// live for the status under the cursor and a watched hot spot, the same as
// with "Enable Web Announcements" off.
func voKeysSilenced(a *announcer, url string, keys []string) bool {
	if a == nil || len(a.voQuiet) == 0 {
		return false
	}
	if url == "" && a.page != nil {
		url = a.page.URL()
	}
	s := a.voQuiet[webOrigin(url)]
	if s == nil {
		return false
	}
	if s.page {
		return true
	}
	return slices.ContainsFunc(keys, func(k string) bool { return s.regions[k] })
}

// voVoiceOverNotifies reports whether a's VoiceOver speaks an ariaNotify
// call: its web announcements are on, and the page isn't silenced.
func voVoiceOverNotifies(a *announcer) bool {
	return voWebAnnouncements(a) && !voPageSilenced(a)
}

// voRegionAtJS is the live region the node it is called on is on or in, its
// key, role and document's URL (announcerJS's regionAt); null with no
// announcer.
const voRegionAtJS = `function () {
  const an = window.__aclioAnnouncer;
  return an && an.regionAt ? an.regionAt(this) : null;
}`

// voToggleWebRegion runs "Toggle announcements for web region", with a's
// lock held: with the VoiceOver cursor on or in a live region it silences
// that region on its site, or turns it on again; anywhere else the whole
// page, ariaNotify included. It says VoiceOver's words (low confidence)
// and gives back what to report.
func voToggleWebRegion(a *announcer) string {
	if a.page == nil {
		return "There is no page: VoiceOver's Toggle announcements for web region did nothing."
	}
	var r struct {
		Key  string `json:"key"`
		Role string `json:"role"`
		URL  string `json:"url"`
		Gone bool   `json:"gone"`
	}
	if id := voCursorBackend(a); id != 0 {
		// An item that is gone (its text replaced, say) isn't the page: the
		// page script says the region it was in, else nothing is toggled.
		r.Gone = true
		_ = voCallBackendInto(a, id, voRegionAtJS, &r)
		if r.Gone {
			return "VoiceOver's Toggle announcements for web region did nothing: the item under the VoiceOver cursor is gone from the page, so no region or page was toggled. Move the VoiceOver cursor and run it again."
		}
	}
	if a.voQuiet == nil {
		a.voQuiet = map[string]*voQuietSite{}
	}
	site := func(origin string) *voQuietSite {
		s := a.voQuiet[origin]
		if s == nil {
			s = &voQuietSite{}
			a.voQuiet[origin] = s
		}
		return s
	}
	note := " NVDA is unaffected: it still speaks every live region and ariaNotify call."
	if !voWebAnnouncements(a) {
		note += ` VoiceOver's "Enable Web Announcements" is off anyway, so it says none of them until that is on.`
	}
	if r.Key != "" {
		origin := webOrigin(r.URL)
		s := site(origin)
		what := "live region"
		if r.Role != "" {
			what = fmt.Sprintf("live region (role %s)", r.Role)
		}
		if s.regions[r.Key] {
			delete(s.regions, r.Key)
			sayVOOwn(a, voWords["regionAnnouncementsOn"])
			return fmt.Sprintf("VoiceOver turned announcements back on for the %s the VoiceOver cursor is in (%s, on %s): VoiceOver speaks its changes again.%s", what, r.Key, origin, note)
		}
		if s.regions == nil {
			s.regions = map[string]bool{}
		}
		s.regions[r.Key] = true
		sayVOOwn(a, voWords["regionAnnouncementsOff"])
		return fmt.Sprintf("VoiceOver turned announcements off for the %s the VoiceOver cursor is in (%s, on %s): VoiceOver says nothing for its changes (or for a region inside it), cuts nothing off for them and VO+N doesn't list them; other regions and ariaNotify are spoken as before. VoiceOver remembers this for the site, across reloads and its other pages; run the command again with the cursor in the region to turn it back on.%s", what, r.Key, origin, note)
	}
	origin := webOrigin(a.page.URL())
	s := site(origin)
	s.page = !s.page
	if !s.page {
		sayVOOwn(a, voWords["pageAnnouncementsOn"])
		return fmt.Sprintf("The VoiceOver cursor isn't in a live region, so VoiceOver turned announcements back on for the whole page (%s): it speaks its live regions and ariaNotify calls again (except regions silenced on their own).%s", origin, note)
	}
	sayVOOwn(a, voWords["pageAnnouncementsOff"])
	return fmt.Sprintf("The VoiceOver cursor isn't in a live region, so VoiceOver turned announcements off for the whole page (%s): it says nothing for any live region or ariaNotify call there, cuts nothing off for them and VO+N doesn't list them. VoiceOver remembers this for the site, across reloads and its other pages; run the command again outside a live region to turn them back on.%s", origin, note)
}

// voToggleWebNavDesc is "Toggle Web Navigation DOM or Group", Apple's name
// for the command (vo2711), which has no key.
const voToggleWebNavDesc = preset.VoiceOverToggleWebNavigationCommand

// voToggleWebNavigation runs "Toggle Web Navigation DOM or Group", with a's
// lock held: Web > Navigation's "Navigate webpages by" flips between DOM
// order and grouping items on a's tab for the rest of the session (an
// activity's NavigateBy, or one chosen with VO-X, applies again when it
// comes into force, on a page change, as with the other settings it
// carries). The cursor's next key walks the page the new way. It says
// "Groups, web navigation" or "DOM, web navigation" (voWords) and gives
// back what to report.
func voToggleWebNavigation(a *announcer) string {
	a.hint = nil // as any VO command: the waiting hint is dropped
	note := " The key reached neither NVDA nor the page; NVDA is unaffected."
	var s string
	if a.voWeb.navigateBy == preset.VoiceOverNavigateGrouping {
		a.voWeb.navigateBy = preset.VoiceOverNavigateDOMOrder
		sayVOOwn(a, voWords["webNavigationDOM"])
		s = "VoiceOver now navigates webpages in DOM order (it said so; low confidence for the words): VO+ArrowRight / VO+ArrowLeft move item by item through the page's HTML, walking into lists without interacting." + note
	} else {
		a.voWeb.navigateBy = preset.VoiceOverNavigateGrouping
		sayVOOwn(a, voWords["webNavigationGroups"])
		s = "VoiceOver now navigates webpages by grouping items (it said so; medium-low confidence for the words): VO+ArrowRight / VO+ArrowLeft move from one group of information to the next, each read whole; a list of more than one item is one stop, VO+Shift+ArrowDown interacting with it; VO+ArrowUp / VO+ArrowDown move by the screen." + note
	}
	voRewalk(a)
	return s
}

// voRewalk has a's VoiceOver cursor walk the page as Navigate webpages by
// now says, with a's lock held: the tree its next key reads is built again,
// and a cursor on a group of information, which DOM order has no item for,
// goes to the first item in it, where VoiceOver goes on reading.
func voRewalk(a *announcer) {
	if a.vo == nil || a.page == nil || a.cdp == nil {
		return
	}
	cur := voCursorOf(a)
	cur.readyTree, cur.keyTree = nil, nil // built the old way
	if cur.item == "" {
		return
	}
	t, err := buildVoTree(a)
	if err != nil {
		return
	}
	n, ok := t.byID[cur.item]
	if !ok {
		return
	}
	if it, _ := voLocate(t, n); it >= 0 {
		return
	}
	all := voFlat(t, t.root, nil)
	if i := slices.IndexFunc(all, func(x int) bool { return voUnder(t, x, n) }); i >= 0 {
		before, moved := cur.before, cur.moved
		voSetItem(cur, t, all[i])
		cur.before, cur.moved = before, moved // no move focus speech compares with
	}
}

// setVoiceOverWeb changes b's VoiceOver Web settings with set, on its
// announcer too.
func setVoiceOverWeb(b *Browser, set func(*voWebSettings)) {
	if a := b.announcer; a != nil {
		a.mu.Lock()
		defer a.mu.Unlock()
		set(&a.voWeb)
	}
	set(&b.voiceOverWeb)
}

// SetVoiceOverNavigateBy sets VoiceOver's Web > Navigation > "Navigate
// webpages by" for b (preset.Preset's VoiceOverNavigateBy; "" is DOM order,
// the default).
func SetVoiceOverNavigateBy(b *Browser, v preset.VoiceOverNavigateBy) {
	setVoiceOverWeb(b, func(s *voWebSettings) { s.navigateBy = v })
}

// SetVoiceOverNavigateImages sets VoiceOver's Web > Navigation > "Navigate
// Images" for b (preset.Preset's VoiceOverNavigateImages; "" is With
// Descriptions, the default).
func SetVoiceOverNavigateImages(b *Browser, v preset.VoiceOverNavigateImages) {
	setVoiceOverWeb(b, func(s *voWebSettings) { s.images = v })
}

// SetVoiceOverWebAnnouncements turns VoiceOver's Web > Navigation > "Enable
// Web Announcements" on or off for b (preset.Preset's
// VoiceOverWebAnnouncementsOff; on by default).
func SetVoiceOverWebAnnouncements(b *Browser, on bool) {
	setVoiceOverWeb(b, func(s *voWebSettings) { s.announcementsOff = !on })
}

// SetVoiceOverRowColumnNumbers turns VoiceOver's Web > Navigation > "Speak
// column and row numbers" on or off for b (preset.Preset's
// VoiceOverRowColumnNumbersOff; on by default).
func SetVoiceOverRowColumnNumbers(b *Browser, on bool) {
	setVoiceOverWeb(b, func(s *voWebSettings) { s.numbersOff = !on })
}

// SetVoiceOverGroupTableItems turns VoiceOver's Web > Navigation > "When
// navigating web tables: Group items within" on or off for b
// (preset.Preset's VoiceOverGroupTableItems; off by default). VO+Command+=
// turns it the other way for the table the cursor is in.
func SetVoiceOverGroupTableItems(b *Browser, on bool) {
	setVoiceOverWeb(b, func(s *voWebSettings) { s.groupTables = on })
}

// SetVoiceOverAlwaysAllowKeyboardNav turns VoiceOver's Web > Navigation >
// "Always allow keyboard commands to navigate websites" on or off for b
// (preset.Preset's VoiceOverAlwaysAllowKeyboardNav; taken to be off by
// default). Off, Quick Nav leaves a focused widget's own keys to the page
// (voQuickNavLeavesKey); on, Quick Nav takes them everywhere.
func SetVoiceOverAlwaysAllowKeyboardNav(b *Browser, on bool) {
	setVoiceOverWeb(b, func(s *voWebSettings) { s.alwaysAllowKeys = on })
}

// voKeyWidgetRoles are the roles of a widget that handles keys itself, so
// that with "Always allow keyboard commands to navigate websites" off Quick
// Nav leaves them to the page: true for every Quick Nav key (role
// "application", Chromium's AXGroup with the AXWebApplication subrole,
// BuildSubroleMap in ax_platform_node_cocoa.mm), false for the arrows only
// (a composite widget that moves with them). Apple doesn't say how
// VoiceOver tells that a site "uses keyboard commands": low confidence, the
// one place to correct it.
var voKeyWidgetRoles = map[string]bool{
	"application": true,
	"listbox":     false, "grid": false, "treegrid": false, "tree": false,
	"menu": false, "menubar": false, "tablist": false, "radiogroup": false,
	"slider": false, "spinbutton": false, "combobox": false,
}

// voInKeyWidget reports whether a's focus is on or in a widget of
// voKeyWidgetRoles; allKeys keeps only those that take every key (role
// "application"). With aria-activedescendant, focus is on the widget itself.
func voInKeyWidget(a *announcer, allKeys bool) bool {
	fe := voFocused(a)
	if fe == nil || fe.Ignored {
		return false
	}
	match := func(role string) bool {
		all, ok := voKeyWidgetRoles[role]
		return ok && (all || !allKeys)
	}
	if fe.Role != nil && match(*fe.Role) {
		return true
	}
	return slices.ContainsFunc(fe.Context, func(c preset.ContextItem) bool { return match(c.Role) })
}

// voQuickNavLeavesKey reports whether Quick Nav, on, leaves key k (chord:
// two arrows together) to the page rather than taking it: "Always allow
// keyboard commands to navigate websites" is off and focus is in a widget
// that handles the key itself, an arrow (voQuickNavArrow) in any of
// voKeyWidgetRoles or a character in a role="application". Two arrows
// together, and VO keys, stay VoiceOver's.
func voQuickNavLeavesKey(a *announcer, k key, chord string) bool {
	if a.vo == nil || voWebOf(a).alwaysAllowKeys || k.vo || chord != "" {
		return false
	}
	if a.vo.arrows && (voQuickNavArrow(k) || voShiftArrow(k)) {
		return voInKeyWidget(a, false)
	}
	if a.vo.single && k.isChar() && !voTypesInField(a) {
		return voInKeyWidget(a, true)
	}
	return false
}

// voPageTakesChars reports whether single-key Quick Nav leaves typed
// characters to the page (voQuickNavLeavesKey): in a role="application",
// with "Always allow keyboard commands to navigate websites" off.
func voPageTakesChars(a *announcer) bool {
	return !voWebOf(a).alwaysAllowKeys && voInKeyWidget(a, true)
}

// SetVoiceOverWebRotor sets VoiceOver's Web > Web Rotor for b
// (preset.Preset's VoiceOverWebRotor): the lists its rotor shows, in that
// order; nil (or empty) is VoiceOver's default, preset.VoiceOverRotorDefault.
// A name that isn't one of preset.VoiceOverRotorListsAll, or given again, is
// left out (preset.Validate refuses them).
func SetVoiceOverWebRotor(b *Browser, lists []preset.VoiceOverRotorList) {
	var rotor []preset.VoiceOverRotorList
	for _, l := range lists {
		if slices.Contains(preset.VoiceOverRotorListsAll(), l) && !slices.Contains(rotor, l) {
			rotor = append(rotor, l)
		}
	}
	setVoiceOverWeb(b, func(s *voWebSettings) { s.rotor = rotor })
}

// voRotorEnabled is the lists a's VoiceOver's rotor includes, in order (its
// Web Rotor setting, else the default).
func voRotorEnabled(a *announcer) []preset.VoiceOverRotorList {
	if r := voWebOf(a).rotor; len(r) > 0 {
		return r
	}
	return preset.VoiceOverRotorDefault()
}

// voEquals reports whether k's key is Equals ("=", or Playwright's
// "Equal"), VO-Command-Equals's.
func voEquals(k key) bool { return k.base == "=" || k.base == "Equal" }

// voTableIndexes numbers the page's tables in document order, in one walk:
// node id -> the number of tables before it.
func voTableIndexes(t *voTree) map[int]int {
	out := map[int]int{}
	idx := 0
	var walk func(int)
	walk = func(c int) {
		if c < 0 {
			return
		}
		out[c] = idx
		if slices.Contains(tableRoles, t.nodes[c].role) {
			idx++
		}
		for _, ch := range t.nodes[c].children {
			walk(ch)
		}
	}
	walk(t.root)
	return out
}

// voTableGroupKey identifies table n so that the override survives a reload of the
// same page (accessibility node ids don't): the page's URL and the table's
// place among the page's tables in document order (indexes: voTableIndexes).
func voTableGroupKey(cur *voCursor, indexes map[int]int, n int) string {
	return fmt.Sprintf("%s#%d", voURLNoFragment(cur.url), indexes[n])
}

// voURLNoFragment is u without its fragment: a same-page link or a hash change
// leaves the document, and VoiceOver's cursor, where they were.
func voURLNoFragment(u string) string {
	p, err := url.Parse(u)
	if err != nil {
		return u
	}
	p.Fragment, p.RawFragment = "", ""
	return p.String()
}

// voTableGrouped reports whether table n is one item: the cursor's
// VO+Command+= override for it, else the Group items within setting. indexes
// is voTableIndexes of the page's tree; it may be nil when cur has no override.
func voTableGrouped(a *announcer, cur *voCursor, indexes map[int]int, n int) bool {
	if voFlatGroups(a) {
		return true // Grouping behavior not Standard: "Tables always require interaction" (vonav.go)
	}
	if len(cur.groupTables) == 0 {
		return a.voWeb.groupTables
	}
	if on, ok := cur.groupTables[voTableGroupKey(cur, indexes, n)]; ok {
		return on
	}
	return a.voWeb.groupTables
}

// voGroupTablesKey handles VO-Command-Equals, "Turn table item grouping
// on or off", with a's lock held, for the table the cursor is on or in (the
// innermost, from item and stack): only that table is affected, as Apple
// says; the others keep the setting. Off a table it does nothing. It says
// the words and gives back what to report. Apple prints no words for it:
// low confidence.
func voGroupTablesKey(a *announcer, cur *voCursor, t *voTree, item int, stack []int) string {
	tbl := -1
	if item >= 0 && slices.Contains(tableRoles, t.nodes[item].role) {
		tbl = item
	}
	for i := len(stack) - 1; tbl < 0 && i >= 0; i-- {
		if slices.Contains(tableRoles, t.nodes[stack[i]].role) {
			tbl = stack[i]
		}
	}
	if tbl < 0 {
		return "The VoiceOver cursor isn't on or in a table: VO+Command+= does nothing, and says nothing. The key reached neither NVDA nor the page."
	}
	if voFlatGroups(a) {
		// Grouping behavior other than Standard: "Tables always require
		// interaction" (vonav.go).
		return "VoiceOver's grouping behavior isn't Standard, so tables always require interaction: every table is one item, VO+Shift+ArrowDown entering it, and VO+Command+= changes nothing (it says nothing). The key reached neither NVDA nor the page."
	}
	indexes := voTableIndexes(t)
	on := !voTableGrouped(a, cur, indexes, tbl)
	if cur.groupTables == nil {
		cur.groupTables = map[string]bool{}
	}
	cur.groupTables[voTableGroupKey(cur, indexes, tbl)] = on
	if on {
		sayVOOwn(a, voWords["groupTablesOn"])
		return "VoiceOver turned table item grouping on for this table only: VO+ArrowRight / VO+ArrowLeft take it as one item, said by its name and size, and step over it; VO+Shift+ArrowDown interacts with its cells. Other tables are as they were. The key reached neither NVDA nor the page."
	}
	sayVOOwn(a, voWords["groupTablesOff"])
	return "VoiceOver turned table item grouping off for this table only: VO+ArrowRight / VO+ArrowLeft walk into it, cell by cell, again. Other tables are as they were. The key reached neither NVDA nor the page."
}

// voFlatGrouped is voFlat with each table grouped(table) says is one item
// just that, its items left out, and so each group of information when
// navigating by grouping items (voGroupingNode), and each list of more than
// one item (voGroupingList): what VO-Right / VO-Left walk through.
func voFlatGrouped(t *voTree, c int, out []int, grouped func(int) bool) []int {
	for _, it := range voItems(t, c) {
		out = append(out, it)
		if voTreeKind(t, it) == voGroup && !voGroupingNode(t, it) && !voGroupingList(t, it) && !(slices.Contains(tableRoles, t.nodes[it].role) && grouped(it)) && t.nodes[it].role != voMathRole {
			out = voFlatGrouped(t, it, out, grouped)
		}
	}
	return out
}

// voGroupingList reports whether node i is a list VoiceOver navigating by
// grouping items (t.grouping; never in DOM order) takes as one stop: one
// with more than one item (voListItemCount), said as "list", "3 items".
// Apple (vo2711): "If a webpage contains lists, interact with the list to
// navigate the list items." "You don't need to interact with groups that
// contain only one item." VoiceOver "indicates the number of items in the
// list and when it has reached the end of the list." VO-Right / VO-Left step
// over it, VO-Shift-Down enters it, onto its first item; inside, VO-Right /
// VO-Left keep to its items, VO-Right on its last saying "end of list"
// (voCursorKey). A list the cursor doesn't stop on at all (Grouping behavior
// other than Standard: voFlatGroup) is walked into as before.
func voGroupingList(t *voTree, i int) bool {
	if !t.grouping || i < 0 || i == t.root {
		return false
	}
	n := t.nodes[i]
	return n.role == "list" && !n.ignored && voTreeKind(t, i) == voGroup && !voFlatGroup(t, i) && voListItemCount(t, i) > 1
}

// voGroupingListIn is the innermost list of stack (the groups the cursor is
// interacting with, outermost first) that is one stop navigating by
// grouping items (voGroupingList), -1 for none.
func voGroupingListIn(t *voTree, stack []int) int {
	for i := len(stack) - 1; i >= 0; i-- {
		if voGroupingList(t, stack[i]) {
			return stack[i]
		}
	}
	return -1
}

// voInGroupingList is where item (with stack, the groups the cursor is
// interacting with) is in the walk of list lst's items
// (voFlatGrouped(lst)): its index, or that of the innermost group around
// it the walk has as one item (a grouped table, a group of information);
// -1 for none.
func voInGroupingList(t *voTree, lst, item int, stack []int, grouped func(int) bool) int {
	if lst < 0 {
		return -1
	}
	in := voFlatGrouped(t, lst, nil, grouped)
	at := slices.Index(in, item)
	for i := len(stack) - 1; at < 0 && i >= 0 && stack[i] != lst; i-- {
		at = slices.Index(in, stack[i])
	}
	return at
}

// voGroupingBlockRoles are the paragraph-level elements (VO-P's split,
// voBlockRoles) that navigating by grouping items makes one group of
// information each, read whole (voGroupingNode); a heading, a cell, a term
// and a definition are items already.
var voGroupingBlockRoles = map[string]bool{
	"paragraph": true, "blockquote": true, "caption": true, "figcaption": true, "listitem": true,
}

// voGroupingNode reports whether node i is a group of information of its
// own as VoiceOver navigates by grouping items (t.grouping; never in DOM
// order): a paragraph, block quote, caption or figure caption with text or
// items in it, a list item with links or controls in it (one without is an
// item already), or a run of text between block boundaries
// (voGroupingRun). One with a paragraph, heading, block quote, list or table
// inside isn't: those are the groups or
// items. A focusable element is an item, as ever.
func voGroupingNode(t *voTree, i int) bool {
	if !t.grouping || i == t.root || i < 0 {
		return false
	}
	if v, ok := t.groupingOf[i]; ok {
		return v
	}
	n := t.nodes[i]
	is := false
	switch {
	case n.ignored || n.focusable:
	case n.role == "listitem":
		is = voHasInner(t, i) && !voGroupingHasBlock(t, i)
	case voGroupingBlockRoles[n.role]:
		is = (voTreeText(t, i) != "" || voHasInner(t, i)) && !voGroupingHasBlock(t, i)
	case n.role == "generic" || n.role == "none":
		is = voGroupingRun(t, i)
	}
	if t.groupingOf == nil {
		t.groupingOf = map[int]bool{}
	}
	t.groupingOf[i] = is
	return is
}

// voGroupingHasBlock reports whether a paragraph, heading or block quote, or
// a group role (a nested list, a table, …), is inside node i.
func voGroupingHasBlock(t *voTree, i int) bool {
	for _, c := range t.nodes[i].children {
		nd := t.nodes[c]
		if !nd.ignored && (nd.role == "paragraph" || nd.role == "heading" || nd.role == "blockquote" || voGroupRoles[nd.role]) {
			return true
		}
		if voGroupingHasBlock(t, c) {
			return true
		}
	}
	return false
}

// voGroupingRun reports whether generic element i is a run of text between
// block boundaries, a group of information when navigating by grouping
// items: text of its own (not only inside a child element), no
// paragraph-level element or group inside it, and none around it (a
// paragraph, list item, cell, … or such a run). The accessibility tree
// doesn't say which elements are blocks: a <div> with text of its own is
// taken as the run, a text beside block children isn't one.
func voGroupingRun(t *voTree, i int) bool {
	var ownText func(int) bool
	ownText = func(n int) bool {
		for _, c := range t.nodes[n].children {
			nd := t.nodes[c]
			if nd.role == "StaticText" && !nd.ignored && strings.TrimSpace(nd.name) != "" {
				return true
			}
			if nd.ignored && ownText(c) {
				return true
			}
		}
		return false
	}
	if !ownText(i) {
		return false
	}
	var blockInside func(int) bool
	blockInside = func(n int) bool {
		for _, c := range t.nodes[n].children {
			nd := t.nodes[c]
			if !nd.ignored && (voBlockRoles[nd.role] || voGroupRoles[nd.role]) {
				return true
			}
			if blockInside(c) {
				return true
			}
		}
		return false
	}
	if blockInside(i) {
		return false
	}
	for p := t.nodes[i].parent; p >= 0 && p != t.root; p = t.nodes[p].parent {
		nd := t.nodes[p]
		if nd.ignored {
			continue
		}
		if voBlockRoles[nd.role] || voLeafRoles[nd.role] || nd.focusable {
			return false
		}
		if (nd.role == "generic" || nd.role == "none") && ownText(p) {
			return false
		}
	}
	return true
}

// voGroupingSpeech is what VoiceOver says for group of information n when
// navigating by grouping items: its text whole, as VO-P reads it ("link"
// before each link's text, a list item's marker first); nil when n isn't
// one.
func voGroupingSpeech(t *voTree, n int) []string {
	if !voGroupingNode(t, n) {
		return nil
	}
	p, _ := voParagraphIn(t, n, n)
	if strings.TrimSpace(p) == "" {
		return nil
	}
	return voSplitTones(p)
}

// voReadOnce is items (in reading order) without those inside a group of
// information among them (voGroupingNode), which reads them already: what
// VO-A, VO-B and VO-Shift-W say when navigating by grouping items.
func voReadOnce(t *voTree, items []int) []int {
	if !t.grouping {
		return items
	}
	var out []int
	var group []int
	for _, n := range items {
		for len(group) > 0 && !voUnder(t, n, group[len(group)-1]) {
			group = group[:len(group)-1]
		}
		if len(group) > 0 {
			continue
		}
		out = append(out, n)
		if voGroupingNode(t, n) {
			group = append(group, n)
		}
	}
	return out
}

// voGroupingVertical is the item VO-Down (down) or VO-Up moves the
// VoiceOver cursor to when navigating by grouping items, which moves "in
// any direction": of walk (VO-Right's items), those not walked into (a
// group whose items walk has is passed over), the nearest below (above)
// item's box on the screen, one overlapping it across first, then the
// nearest across, then in reading order. Off any item, VO-Down goes to the
// first. It reports false with none that way, and whether it wrapped.
func voGroupingVertical(a *announcer, t *voTree, walk []int, item int, down bool) (n int, ok, wrapped bool) {
	n, ok = voGroupingStep(a, t, walk, item, down)
	if ok || item < 0 {
		return n, ok, false
	}
	// Cursor wrapping goes on round to the first (last) stop (vonav.go).
	stops := voGroupingStops(t, walk)
	if i := voWrapTo(a, len(stops), down); i >= 0 {
		return stops[i], true, true
	}
	return -1, false, false
}

// voGroupingStops are the items of walk VoiceOver stops on navigating by
// grouping items: those not walked into.
func voGroupingStops(t *voTree, walk []int) []int {
	var stops []int
	for i, n := range walk {
		if i+1 < len(walk) && voUnder(t, walk[i+1], n) {
			continue // a container walked into: its items are the stops
		}
		stops = append(stops, n)
	}
	return stops
}

// voGroupingStep is voGroupingVertical without wrapping.
func voGroupingStep(a *announcer, t *voTree, walk []int, item int, down bool) (int, bool) {
	stops := voGroupingStops(t, walk)
	if item < 0 {
		if down && len(stops) > 0 {
			return stops[0], true
		}
		return -1, false
	}
	boxOf := voBoxer(a, t)
	from, ok := boxOf(item)
	if !ok {
		// Not drawn: the next (previous) stop in reading order.
		at := slices.Index(walk, item)
		for i := range stops {
			j := i
			if !down {
				j = len(stops) - 1 - i
			}
			if k := slices.Index(walk, stops[j]); (down && k > at) || (!down && at >= 0 && k < at) {
				return stops[j], true
			}
		}
		return -1, false
	}
	const slack = 1 // px of overlap between lines
	best, bestOver, bestGap, bestAcross := -1, false, 0.0, 0.0
	for _, n := range stops {
		if n == item || voUnder(t, item, n) || voUnder(t, n, item) {
			continue
		}
		b, ok := boxOf(n)
		if !ok {
			continue
		}
		var gap float64
		switch {
		case down && b.top >= from.bottom-slack:
			gap = b.top - from.bottom
		case !down && b.bottom <= from.top+slack:
			gap = from.top - b.bottom
		default:
			continue
		}
		across := max(b.left-from.right, from.left-b.right, 0)
		over := across == 0
		better := best < 0 ||
			(over && !bestOver) ||
			(over == bestOver && (gap < bestGap || (gap == bestGap && across < bestAcross)))
		if better {
			best, bestOver, bestGap, bestAcross = n, over, gap, across
		}
	}
	return best, best >= 0
}

// voBrailleScope marks a as building braille (voOptions) until the returned
// function is called.
func voBrailleScope(a *announcer) func() {
	was := a.voBraille
	a.voBraille = true
	return func() { a.voBraille = was }
}

// voBrailleOptions is o with the speech verbosity left out: VoiceOver's
// braille has its own verbosity (Verbosity > Braille, High by default), so
// neither the default speech verbosity nor a control's Low changes it.
func voBrailleOptions(o preset.VoiceOverOptions) preset.VoiceOverOptions {
	o.SpeechVerbosity = ""
	if len(o.Controls) > 0 {
		c := make(map[string]preset.VoiceOverControlSetting, len(o.Controls))
		for k, v := range o.Controls {
			if v.Verbosity == preset.VoiceOverControlLow {
				v.Verbosity = preset.VoiceOverControlDefault
			}
			c[k] = v
		}
		o.Controls = c
	}
	return o
}

// voSpeechLow reports whether a's speech verbosity, or a control's, is Low,
// so that its speech differs from braille's.
func voSpeechLow(a *announcer) bool {
	if voSpeechVerbosity(a.voText) == preset.VoiceOverSpeechVerbosityLow {
		return true
	}
	for _, c := range a.voControls {
		if c.Verbosity == preset.VoiceOverControlLow {
			return true
		}
	}
	return false
}
