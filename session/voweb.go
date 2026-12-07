package session

import (
	"fmt"
	"net/url"
	"slices"

	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// VoiceOver Utility's Web > Navigation and Web Rotor settings
// (https://support.apple.com/guide/voiceover/cpvouwebnavigation/mac), which
// the preset sets (preset.Preset's VoiceOverNavigateImages,
// VoiceOverWebAnnouncementsOff, VoiceOverRowColumnNumbersOff,
// VoiceOverGroupTableItems, VoiceOverWebRotor):
//
//   - Navigate Images: With Descriptions (the default) is an image item for
//     the VoiceOver cursor only when it has a name (alt text); Never makes
//     no image an item (a focusable one aside: it takes focus, as any
//     control); Always makes an image without a name one too, said as
//     "image" (voImageSkipped). The rotor's Images list and Quick Nav's G
//     are unchanged.
//   - Enable Web Announcements: with it off, VoiceOver says nothing for a
//     live region's change (liveSaid) or an ariaNotify call, doesn't cut
//     itself off for them, and its Notifications menu (VO+N) doesn't list
//     them. The busy regions are still tracked, so turning it on mid-way
//     can't speak a stale region. A live role="status" under the VoiceOver
//     cursor ("When status text changes under VoiceOver cursor", a separate
//     setting) is then spoken by the cursor, as nothing else says it. Apple
//     doesn't state the default; it is taken to be on.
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
// "Navigate webpages by" is always DOM order, its default: Grouping items
// isn't simulated. NVDA hears none of it.
//
// Web > Web Rotor (https://support.apple.com/guide/voiceover/cpvouwebrotor/mac,
// preset.Preset's VoiceOverWebRotor) chooses the rotor's lists and their
// order (voRotor); the webpage summary and VO-Shift-I count only the lists it
// includes (Apple, vo15219: "The items you include in the VoiceOver rotor
// determine the details VoiceOver speaks in the webpage summary").
// VO-Command-F / N, the hot and window spots, single-key Quick Nav and the
// find commands are unaffected (voRotorItems).

// voWebSettings are VoiceOver's Web > Navigation and Web Rotor settings, the zero value
// its defaults.
type voWebSettings struct {
	images           preset.VoiceOverNavigateImages
	announcementsOff bool
	numbersOff       bool
	groupTables      bool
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
// (preset.AnnounceWith).
func voOptions(a *announcer) preset.VoiceOverOptions {
	o := preset.VoiceOverOptions{RowColumnNumbersOff: voWebOf(a).numbersOff}
	if a != nil {
		o.TableRowHeaderOff = a.voAnnounce.rowHeaderOff
	}
	return o
}

// voAnnounce is what a's VoiceOver says of fe after prev (preset.AnnounceWith,
// with its settings).
func voAnnounce(a *announcer, fe, prev *preset.FocusedElement) []string {
	return preset.AnnounceWith(fe, prev, a.lang, voOptions(a))
}

// voWebAnnouncements reports whether a's VoiceOver speaks web announcements
// (live regions, ariaNotify).
func voWebAnnouncements(a *announcer) bool { return !voWebOf(a).announcementsOff }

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
// just that, its items left out: what VO-Right / VO-Left walk through.
func voFlatGrouped(t *voTree, c int, out []int, grouped func(int) bool) []int {
	for _, it := range voItems(t, c) {
		out = append(out, it)
		if voTreeKind(t, it) == voGroup && !(slices.Contains(tableRoles, t.nodes[it].role) && grouped(it)) {
			out = voFlatGrouped(t, it, out, grouped)
		}
	}
	return out
}
