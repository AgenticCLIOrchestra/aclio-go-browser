package session

import (
	"slices"

	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// VoiceOver Utility's Web > Navigation settings
// (https://support.apple.com/guide/voiceover/cpvouwebnavigation/mac), which
// the preset sets (preset.Preset's VoiceOverNavigateImages,
// VoiceOverWebAnnouncementsOff, VoiceOverRowColumnNumbersOff,
// VoiceOverGroupTableItems):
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
//     off for the session (voGroupTablesKey).
//
// "Navigate webpages by" is always DOM order, its default: Grouping items
// isn't simulated. NVDA hears none of it.

// voWebSettings are VoiceOver's Web > Navigation settings, the zero value
// its defaults.
type voWebSettings struct {
	images           preset.VoiceOverNavigateImages
	announcementsOff bool
	numbersOff       bool
	groupTables      bool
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
	return preset.VoiceOverOptions{RowColumnNumbersOff: voWebOf(a).numbersOff}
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
// turns it the other way too, for the rest of the session.
func SetVoiceOverGroupTableItems(b *Browser, on bool) {
	setVoiceOverWeb(b, func(s *voWebSettings) { s.groupTables = on })
}

// voEquals reports whether k's key is Equals ("=", or Playwright's
// "Equal"), VO-Command-Equals's.
func voEquals(k key) bool { return k.base == "=" || k.base == "Equal" }

// voGroupTablesKey handles VO-Command-Equals, "Turn table item grouping
// on or off", with a's lock held: it turns Group items within
// (web tables) the other way for the session, says so and gives back what
// to report. Apple prints no words for it: low confidence.
func voGroupTablesKey(a *announcer) string {
	a.voWeb.groupTables = !a.voWeb.groupTables
	if a.voWeb.groupTables {
		sayVOOwn(a, voWords["groupTablesOn"])
		return "VoiceOver turned table item grouping on: VO+ArrowRight / VO+ArrowLeft take a table as one item, said by its name and size, and step over it; VO+Shift+ArrowDown interacts with its cells. The key reached neither NVDA nor the page."
	}
	sayVOOwn(a, voWords["groupTablesOff"])
	return "VoiceOver turned table item grouping off: VO+ArrowRight / VO+ArrowLeft walk into a table, cell by cell, again. The key reached neither NVDA nor the page."
}

// voFlatGrouped is voFlat with each table one item, its items left out:
// what VO-Right / VO-Left walk through with Group items within (web
// tables) on.
func voFlatGrouped(t *voTree, c int, out []int) []int {
	for _, it := range voItems(t, c) {
		out = append(out, it)
		if voTreeKind(t, it) == voGroup && !slices.Contains(tableRoles, t.nodes[it].role) {
			out = voFlatGrouped(t, it, out)
		}
	}
	return out
}
