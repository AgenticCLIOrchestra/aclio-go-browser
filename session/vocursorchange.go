package session

import (
	"encoding/json"

	"github.com/agenticcliorchestra/aclio-go-browser/preset"
	"github.com/agenticcliorchestra/aclio-go-browser/voiceoverlocale"
)

// Changes to the item under the VoiceOver cursor. Chromium on macOS posts
// NSAccessibilityValueChangedNotification for an element's checked state,
// range value, selected value and text field value, kAXExpandedChangedNotification
// (NSAccessibilityRowExpanded / CollapsedNotification on a row or tree item)
// for its expanded state, and NSAccessibilityRowCountChangedNotification for
// a table's row count (browser_accessibility_manager_mac.mm), for every
// element, not only the focused one. VoiceOver speaks those of the item under
// its cursor, as VoiceOver Utility's Verbosity > Announcements settings have
// it (https://support.apple.com/en-au/guide/voiceover/cpvouverbann/10/mac/27;
// preset.Preset's VoiceOverStatusChanges, VoiceOverProgressChanges and
// VoiceOverRowChanges):
//
//   - A value or state change of the item: what focus speech says for the
//     same change of the focused element (preset.Announce: the new value, or
//     the states gained, "invalid data"; a checked or pressed change the
//     new state word, name and role, "checked", "Agree", "checkbox"; an
//     expanded change the item as on focus, "More", "expanded", "button";
//     medium confidence), so
//     nothing for a state Chromium posts no notification for (disabled,
//     required, aria-current, aria-haspopup, aria-selected, visited:
//     ENABLED_CHANGED, REQUIRED_STATE_CHANGED, ARIA_CURRENT_CHANGED,
//     HASPOPUP_CHANGED and SELECTED_CHANGED post nothing). The re-read
//     of an item whose selection toggles in a multi-selectable container
//     is the focus's alone (Chromium replaces the focus's native object),
//     so an item under the cursor that isn't focused gets none. A
//     progress bar instead says its new value as Chromium gives it
//     (aria-valuetext, else its value), or "(sound: progress tone)", or
//     nothing, per "When progress indicator changes under VoiceOver cursor".
//   - The row count of the table the item is in changing: the change,
//     "5 rows added" or "2 rows removed" (medium confidence: AppleVis's
//     verbosity guide for macOS Sequoia 15.3; "1 row added" / "1 row
//     removed" for one row is a guess, low confidence; voWords), "(sound:
//     rows tone)" or nothing, per "When number of rows change under
//     VoiceOver cursor". Chromium's row count changed notification carries
//     no text, so VoiceOver makes the words from the old and new counts.
//   - The text of the status (role="status") the item is in changing: its
//     text, "(sound: status tone)" or nothing, per "When status text changes
//     under VoiceOver cursor". A status is a polite live region, whose
//     changes VoiceOver's live region speech already says
//     (livevoiceover.go): Speak Text says the text only when that doesn't
//     (aria-live="off"), so it is never said twice.
//
// Apple's guide "Hear changes in progress or status"
// (https://support.apple.com/guide/voiceover/vo14110/mac) says "By default,
// VoiceOver announces when the progress bar or status text in the VoiceOver
// cursor changes", so the default is not Do Nothing. It gives both a spoken
// example ("Installation 45 percent completed") and a ticking sound (Play
// Tone), and Speak Text / Speak Update is taken over Play Tone for status and
// progress (medium-low confidence). TetraLogical's test
// (VoiceOver with Chrome 139, macOS 15.5,
// https://tetralogical.github.io/screen-reader-HTML-support/VO-mac.html)
// notes "VO does not announce the new value of the progress bar if the value
// attribute is updated"; it doesn't say where the VoiceOver cursor was, and a
// tester who updates the value from a button leaves the cursor on the button,
// outside this setting, so Apple's default is kept over it. Apple says
// nothing of rows: Speak Update is taken as their default (low confidence),
// and Apple prints none of the words. The focused element (and its
// active descendant) is left out: focus speech already says its changes. So
// is a state change of the item the cursor was on when focus moved away in
// the same round with the cursor following it (voCursorMovedOff): a menu
// button opening its menu says no "expanded" after the menu's item. It
// is VoiceOver's alone, whatever NVDA's mode; NVDA hears none of it (its
// progress bar beeps are valueChange's, unchanged).

// voAnnounceSettings are VoiceOver's Verbosity > Announcements settings, the
// zero value its defaults.
type voAnnounceSettings struct {
	status   preset.VoiceOverStatusChanges
	progress preset.VoiceOverProgressChanges
	rows     preset.VoiceOverRowChanges
	// capsLockOff, modifierKeys and rowHeaderOff are "Announce when the Caps
	// Lock key is pressed" off, "Announce when a modifier key is pressed" on
	// and "Speak header when navigating across a table row" off (see
	// vokeyannounce.go and preset.VoiceOverOptions).
	capsLockOff  bool
	modifierKeys bool
	rowHeaderOff bool
	// dialogTextOff is "Automatically speak text in dialog boxes" off (see
	// jsdialog.go).
	dialogTextOff bool
	// underMouseOff is "Speak text under mouse after delay" off (see
	// vokeyannounce.go, voSpeakUnderMouse).
	underMouseOff bool
	// sizeUnits is "Speak size and position in" (see voLength).
	sizeUnits preset.VoiceOverSizeUnits
}

// Sounds VoiceOver plays for the Play Tone settings (the names are low
// confidence, like VoiceOver's other sounds).
const (
	voProgressTone = "(sound: progress tone)"
	voStatusTone   = "(sound: status tone)"
	voRowsTone     = "(sound: rows tone)"
)

// voWatch is the item under the VoiceOver cursor the page watches.
type voWatch struct {
	// page is the tab and backend the item's backendDOMNodeId (0 for none);
	// token names the mark, which the page's entries carry.
	page           any
	backend, token int
	// snap is the item as VoiceOver last heard of it, nil when unknown.
	snap *preset.FocusedElement
	// rowsTable and rows are the node of a table with rows that expand and
	// the row count VoiceOver last heard of (0 for none).
	rowsTable, rows int
}

// voTablesSelector matches the tables a row count change is heard in.
const voTablesSelector = `table, [role~="table" i], [role~="grid" i], [role~="treegrid" i]`

// voCursorBackend is the backendDOMNodeId of the item under the VoiceOver
// cursor of a's tab: the element focus moved to, when the cursor is to
// follow it at its next key; 0 for none.
func voCursorBackend(a *announcer) int {
	if a.vo == nil || a.page == nil {
		return 0
	}
	cur := a.vo.cursors[a.page]
	if cur == nil {
		return 0
	}
	if cur.focus != 0 {
		return cur.focus
	}
	return cur.backend
}

// voMarkJS marks this node as the item under the VoiceOver cursor in its
// document.
// It returns the table it is in when that has rows that expand.
const voMarkJS = `function (token) {
  const an = window.__aclioAnnouncer;
  return an && an.cursor ? an.cursor(this, token) : undefined;
}`

// voWatchCursor has the page watch the item under the VoiceOver cursor,
// when it moved since: the item's document marks it,
// and what VoiceOver knows of it is noted.
// A mark left in another document carries an old token, so its entries are
// dropped.
func voWatchCursor(a *announcer) {
	if a.cdp == nil || a.page == nil || a.vo == nil {
		return
	}
	id := voCursorBackend(a)
	w := &a.vo.watch
	if w.page == a.page && w.backend == id {
		return
	}
	// The row count baseline stays across moves, so a table is read once.
	*w = voWatch{page: a.page, backend: id, token: w.token + 1, rowsTable: w.rowsTable, rows: w.rows}
	if id == 0 {
		return
	}
	obj, err := resolveBackend(a.cdp, id, voGroupName)
	if err != nil || obj == "" {
		return
	}
	defer a.cdp.Send("Runtime.releaseObjectGroup", map[string]any{"objectGroup": voGroupName}) //nolint:errcheck // best-effort cleanup
	var res struct {
		Result struct {
			ObjectID string `json:"objectId"`
		} `json:"result"`
	}
	if err := cdpSend(a.cdp, "Runtime.callFunctionOn", map[string]any{
		"objectId":            obj,
		"functionDeclaration": voMarkJS,
		"arguments":           []map[string]any{{"value": w.token}},
		"objectGroup":         voGroupName,
	}, &res); err != nil {
		return
	}
	if tbl := res.Result.ObjectID; tbl != "" {
		var desc struct {
			Node struct {
				BackendNodeID int `json:"backendNodeId"`
			} `json:"node"`
		}
		// Only a table not seen before is read (its row count is the baseline).
		if cdpSend(a.cdp, "DOM.describeNode", map[string]any{"objectId": tbl}, &desc) != nil || desc.Node.BackendNodeID == 0 || desc.Node.BackendNodeID != w.rowsTable {
			if te, err := focusedOf(a.cdp, tbl); err == nil && te != nil {
				w.rowsTable, w.rows = te.NodeID, te.TableRows
			}
		}
	}
	if f := voFocused(a); f != nil && f.NodeID == id {
		w.snap = voAlone(f)
	} else if fe, err := focusedOf(a.cdp, obj); err == nil && fe != nil {
		w.snap = voAlone(fe)
	}
}

// voAlone is a copy of fe as an object alone (no context, no active
// descendant).
func voAlone(fe *preset.FocusedElement) *preset.FocusedElement {
	c := *fe
	c.Context, c.ActiveDescendant = nil, nil
	return &c
}

// voCursorFocusLost notes, as focus is lost, the item under the VoiceOver
// cursor as focus speech heard of it last, when it is the element that had
// focus: its changes are VoiceOver's to hear from now on.
func voCursorFocusLost(a *announcer) {
	if f := voFocused(a); a.vo != nil && f != nil && f.NodeID != 0 && a.vo.watch.page == a.page && a.vo.watch.backend == f.NodeID {
		a.vo.watch.snap = voAlone(f)
	}
}

// voFocusedNode reports whether the element with backendDOMNodeId id is the
// focused element or its active descendant.
func voFocusedNode(a *announcer, id int) bool {
	f := voFocused(a)
	if f == nil || id == 0 {
		return false
	}
	ad := f.ActiveDescendant
	return f.NodeID == id || ad != nil && ad.NodeID == id
}

// voCursorChange handles a cursor entry from src's queue (its JSON): the
// item under the VoiceOver cursor changed ("state"), or the table it is in
// ("rows") or the status it is in ("status"); or a watched hot spot's item
// changed its text ("hotspot", vohotspot.go). VoiceOver says it, when on.
func voCursorChange(a *announcer, src queueSource, js string) {
	var e struct {
		Token int      `json:"token"`
		What  string   `json:"what"`
		ID    int      `json:"id"`
		Text  string   `json:"text"`
		Live  bool     `json:"live"`
		Spot  int      `json:"spot"`
		URL   string   `json:"url"`
		Keys  []string `json:"keys"`
	}
	if err := json.Unmarshal([]byte(js), &e); err != nil || a.vo == nil {
		return
	}
	if e.What == "hotspot" { // a watched hot spot's item, wherever the cursor is (vohotspot.go)
		voHotSpotChange(a, e.Spot, e.Text, e.Live && !voKeysSilenced(a, e.URL, e.Keys))
		return
	}
	if a.vo.watch.page != a.page || e.Token != a.vo.watch.token {
		return
	}
	w := &a.vo.watch
	if e.What == "status" {
		sayVO(a, voStatusSpeech(a.voAnnounce, collapseSpace(e.Text), e.Live && voWebAnnouncements(a) && !voKeysSilenced(a, e.URL, e.Keys))...)
		return
	}
	obj := liveNodeObject(a, src, e.ID)
	if obj == "" {
		return
	}
	fe, err := focusedOf(a.cdp, obj)
	if err != nil || fe == nil {
		return
	}
	switch e.What {
	case "rows":
		// Only when the count changed: an expanded row may add none.
		if fe.NodeID != w.rowsTable {
			w.rowsTable, w.rows = fe.NodeID, fe.TableRows
		} else if fe.TableRows != w.rows {
			prev := w.rows
			w.rows = fe.TableRows
			sayVOOwn(a, voRowsSpeech(a.voAnnounce, prev, fe.TableRows)...)
		}
	case "state":
		if voCursorMovedOff(a) {
			return // the cursor followed focus away first: not under it
		}
		prev := w.snap
		w.snap = voAlone(fe)
		if voFocusedNode(a, fe.NodeID) {
			return // focus speech says it
		}
		sayVO(a, voCursorStateSpeech(a.lang, a.voLocale, a.voAnnounce, w.snap, prev)...)
	}
}

// voCursorMovedOff reports whether the VoiceOver cursor has left the item the
// page watches since the round began: focus moved and the cursor follows it
// (voFollowFocus, cursor tracking on), so the watched item's later changes
// in the same round aren't under the cursor. Chromium fires the focus event
// before the events of other elements it holds back
// (BrowserAccessibilityManager::OnAccessibilityEvents), so VoiceOver hears
// the menu button's kAXExpandedChangedNotification after its cursor followed
// focus into the menu, and says no "expanded". With cursor tracking off the
// cursor stays, and its item's changes are still said.
func voCursorMovedOff(a *announcer) bool {
	return voCursorBackend(a) != a.vo.watch.backend
}

// voCursorStateSpeech is what VoiceOver says as the item under its cursor
// changes from prev to cur: a progress bar's new value (voProgressSpeech),
// else what focus speech says for the same change (preset.Announce).
// Nothing when prev isn't known, or is another element.
func voCursorStateSpeech(lang preset.Language, loc *voiceoverlocale.Locale, s voAnnounceSettings, cur, prev *preset.FocusedElement) []string {
	if cur == nil || prev == nil || cur.NodeID == 0 || cur.NodeID != prev.NodeID {
		return nil
	}
	if v, ok := preset.VoiceOverProgressValue(cur); ok {
		if old, _ := preset.VoiceOverProgressValue(prev); v == old {
			return nil
		}
		return voProgressSpeech(s, v)
	}
	return preset.AnnounceWith(cur, prev, lang, preset.VoiceOverOptions{Locale: loc})
}

// voProgressSpeech is what VoiceOver says as the progress bar under its
// cursor changes to value, per "When progress indicator changes under
// VoiceOver cursor".
func voProgressSpeech(s voAnnounceSettings, value string) []string {
	switch s.progress {
	case preset.VoiceOverProgressPlayTone:
		return []string{voProgressTone}
	case preset.VoiceOverProgressDoNothing:
		return nil
	}
	if value == "" {
		return nil
	}
	return []string{value}
}

// voRowsSpeech is what VoiceOver says as the row count of the table under
// its cursor changes from prev to rows, per "When number of rows change
// under VoiceOver cursor": at Speak Update the difference, "2 rows added",
// "1 row removed" (voWords); nothing when the count is the same.
func voRowsSpeech(s voAnnounceSettings, prev, rows int) []string {
	if rows == prev {
		return nil
	}
	switch s.rows {
	case preset.VoiceOverRowsPlayTone:
		return []string{voRowsTone}
	case preset.VoiceOverRowsDoNothing:
		return nil
	}
	if rows > prev {
		return []string{voCountOf(rows-prev, "rowAdded", "rowsAdded")}
	}
	return []string{voCountOf(prev-rows, "rowRemoved", "rowsRemoved")}
}

// voStatusSpeech is what VoiceOver says as the text of the status under its
// cursor changes to text, per "When status text changes under VoiceOver
// cursor": with Speak Text, the text only when its live region doesn't say
// it already (live: a live region, with VoiceOver's web announcements on).
func voStatusSpeech(s voAnnounceSettings, text string, live bool) []string {
	switch s.status {
	case preset.VoiceOverStatusPlayTone:
		return []string{voStatusTone}
	case preset.VoiceOverStatusDoNothing:
		return nil
	}
	if live || text == "" {
		return nil
	}
	return []string{text}
}

// setVoiceOverAnnounce changes b's VoiceOver announcement settings with set,
// on its announcer too.
func setVoiceOverAnnounce(b *Browser, set func(*voAnnounceSettings)) {
	if a := b.announcer; a != nil {
		a.mu.Lock()
		defer a.mu.Unlock()
		set(&a.voAnnounce)
	}
	set(&b.voiceOverAnnounce)
}

// SetVoiceOverStatusChanges sets VoiceOver's Verbosity > Announcements >
// "When status text changes under VoiceOver cursor" for b (preset.Preset's
// VoiceOverStatusChanges; "" is Speak Text, the default).
func SetVoiceOverStatusChanges(b *Browser, v preset.VoiceOverStatusChanges) {
	setVoiceOverAnnounce(b, func(s *voAnnounceSettings) { s.status = v })
}

// SetVoiceOverProgressChanges sets VoiceOver's Verbosity > Announcements >
// "When progress indicator changes under VoiceOver cursor" for b
// (preset.Preset's VoiceOverProgressChanges; "" is Speak Update, the
// default).
func SetVoiceOverProgressChanges(b *Browser, v preset.VoiceOverProgressChanges) {
	setVoiceOverAnnounce(b, func(s *voAnnounceSettings) { s.progress = v })
}

// SetVoiceOverRowChanges sets VoiceOver's Verbosity > Announcements > "When
// number of rows change under VoiceOver cursor" for b (preset.Preset's
// VoiceOverRowChanges; "" is Speak Update, the default).
func SetVoiceOverRowChanges(b *Browser, v preset.VoiceOverRowChanges) {
	setVoiceOverAnnounce(b, func(s *voAnnounceSettings) { s.rows = v })
}

// SetVoiceOverSizeUnits sets VoiceOver's Verbosity > Announcements > "Speak
// size and position in" for b (preset.Preset's VoiceOverSizeUnits; "" is
// Inches, taken as the default): the unit of its insertion point, pointer,
// size and position reports (VO+Fn+F4 twice, VO+Fn+F5 twice and three times,
// VO+Fn+Command+F3 and F2). NVDA is unaffected.
func SetVoiceOverSizeUnits(b *Browser, v preset.VoiceOverSizeUnits) {
	setVoiceOverAnnounce(b, func(s *voAnnounceSettings) { s.sizeUnits = v })
}
