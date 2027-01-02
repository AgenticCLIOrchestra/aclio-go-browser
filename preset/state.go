package preset

import "github.com/agenticcliorchestra/aclio-go-browser/action"

// State is the page state captured for one turn. Only the parts the preset's
// Perception asks for are filled; the rest stay zero.
type State struct {
	ScreenshotPath string          // PNG of the viewport, if Perceive.Screenshot
	DOMPath        string          // full DOM as HTML, if Perceive.DOM
	Focused        *FocusedElement // nil when nothing meaningful is focused
	// Announcement is everything the screen readers said since the previous
	// turn's snapshot, one spoken item each, in order: each focus change,
	// each change to the focused element and what live regions announced, as
	// it happened (see Announce and session.StartAnnouncing), each marked
	// with who said it. VoiceOverSaid and NVDASaid give each one's feed.
	// Filled by Run / Loop when the preset perceives the focused element;
	// empty when nothing was said.
	Announcement []Announcement
	// NVDAMode is the simulated NVDA's mode when the snapshot was taken
	// (session.NVDAMode), filled with Announcement. VoiceOver, a separate
	// program, speaks in every mode. "" means Focus.
	NVDAMode action.NVDAMode
	// NVDASpeechMode is how the simulated NVDA speaks when the snapshot was
	// taken (session.NVDASpeechMode), filled with Announcement. "" means
	// NVDASpeechTalk.
	NVDASpeechMode NVDASpeechMode
	// NVDAExited is set when the simulated NVDA has exited (its Exit dialog's
	// OK on Exit, or NVDA+Q with "Show exit options when exiting NVDA"
	// off) and hasn't been started again (session.NVDAExited), filled with
	// Announcement: NVDA isn't running, so it says nothing and every key
	// reaches the page. VoiceOver, a separate program, goes on.
	NVDAExited bool
	Tabs       []Tab // in browser order, if Perceive.Tabs
}

// Announcement is one item a screen reader spoke, and which of the two
// modelled screen readers spoke it. The two hear the same events, each in its
// own wording and order (Announce for VoiceOver, AnnounceNVDA for NVDA,
// merged by AnnounceAll), so an item both say (a name, a live region's text)
// is marked for both, and a word only one uses (e.g. NVDA's "not selected"
// for a selectable item that isn't selected) for that one. Live regions
// follow each reader's own rules, so a change one speaks the other may not
// (NVDA re-reads an element remounted with identical text, never speaks a
// removal, and reports an inserted alert as an object).
//
// NVDACutOff marks an item NVDA cut itself off from: a key it got, or focus
// moving away, came straight after (in the same batch of actions), so it was
// still being said or waiting to be. It stays in the feed, as what the page
// tried to say, but a user wouldn't have heard it in full.
//
// VoiceOverCutOff marks the same for VoiceOver: in the same batch of
// actions, a key VoiceOver gets (a VO key, a typed character, Control), the
// VoiceOver cursor or focus landing on another item, an assertive live
// region or an ariaNotify with priority "high" came straight after it.
type Announcement struct {
	Text            string `json:"text"`
	VoiceOver       bool   `json:"voiceOver"`
	NVDA            bool   `json:"nvda"`
	NVDACutOff      bool   `json:"nvdaCutOff,omitempty"`
	VoiceOverCutOff bool   `json:"voiceOverCutOff,omitempty"`
	// Braille marks what VoiceOver shows on its braille display
	// (Preset.VoiceOverBraille), Text being the cells shown: neither reader
	// speaks it, so VoiceOver and NVDA are false and it is in neither
	// feed. Only with VoiceOverBraille on.
	Braille bool `json:"braille,omitempty"`
	// NVDABraille marks what NVDA shows on its braille display
	// (Preset.NVDABraille), Text being the cells shown: neither reader
	// speaks it, so VoiceOver, NVDA and Braille are false and it is in
	// neither feed. Only with NVDABraille on.
	NVDABraille bool `json:"nvdaBraille,omitempty"`
	// Lang is the language NVDA reads NVDA's text in, its language code
	// ("de"), when it isn't NVDA's own: its symbols are that language's
	// (NVDA's autoLanguageSwitching). Set by the session as it speaks.
	Lang string `json:"-"`
	// VoiceOverLang is the language of the page's text VoiceOver reads in
	// the item (its nearest lang, else its document's language: "fr",
	// "de-CH"), for VoiceOver's Detect Languages; "" for VoiceOver's own
	// wording, or text whose language isn't known. NVDA never reads it. Set
	// by the session as it speaks.
	VoiceOverLang string `json:"-"`
	// Own marks VoiceOver's own wording (its hints, its report phrases), as
	// against the page's text: VoiceOver's punctuation level leaves it as
	// written. Set by the session as it speaks.
	Own bool `json:"-"`
	// VoiceOverText marks the page's text VoiceOver reads in the item (an
	// item's name or text, a text command's line, a field's echoed words, a
	// live region's text), as against its role words, states and counts:
	// VoiceOver's Speech > Pronunciation substitutions apply to it alone.
	// Set by the session as it speaks.
	VoiceOverText bool `json:"-"`
	// NVDASymbolsAll marks NVDA's text it speaks at symbol level "all",
	// whatever its symbol level setting: input help's key names and
	// characters (inputCore's _INPUT_HELP_SPEECH_SYMBOL_LEVEL). Set by the
	// session as it speaks, and cleared once the symbols are processed.
	NVDASymbolsAll bool `json:"-"`
}

// VoiceOverSaid is VoiceOver's feed: the text of the items it spoke, in
// order.
func VoiceOverSaid(as []Announcement) []string {
	return spokenBy(as, func(a Announcement) bool { return a.VoiceOver })
}

// NVDASaid is NVDA's feed: the text of the items it spoke, in order.
func NVDASaid(as []Announcement) []string {
	return spokenBy(as, func(a Announcement) bool { return a.NVDA })
}

func spokenBy(as []Announcement, by func(Announcement) bool) []string {
	said := []string{}
	for _, a := range as {
		if by(a) {
			said = append(said, a.Text)
		}
	}
	return said
}

// Tab summarises one open tab.
type Tab struct {
	Title  string `json:"title"`
	URL    string `json:"url"`
	Active bool   `json:"active"`
}

// FocusedElement is a screen-reader view of the focused element, read off the
// DOM node. Optional fields are pointers so a present-but-empty value ("")
// stays distinct from an absent one (omitted).
//
// It reports what a screen reader would announce rather than raw DOM content:
// Text skips aria-hidden / hidden subtrees and uses descendants' aria-label;
// for composite widgets (grid, listbox, menu, …) the container's content is not reported, and the
// item aria-activedescendant points at is in ActiveDescendant. A fieldset's
// <legend> shows up in Context, as the group it names.
//
// Role is the computed role a screen reader is given, read from Chromium's
// accessibility tree: the explicit role attribute when valid, otherwise the
// element's implicit one (a <button> is "button", a radio input "radio", a
// plain <div> "generic"). For the few elements Chromium gives one of its own
// internal roles instead of an ARIA one, the nearest ARIA role is reported:
// "textbox" for the date and time inputs, "button" for <summary> and the
// colour input, "math" for <math> (HTML-AAM), and "generic" for those with
// no corresponding ARIA role (<video>, <audio>, <canvas>, <iframe>, <label>,
// <dl>, <legend>, <figcaption>, <ruby>, …: every other element Chromium
// gives an internal role, <math> apart). It is omitted when the element is
// left out of that tree.
//
// Name is the accessible name a screen reader announces, as Chromium computes
// it: one name, from the first source that has a value in the spec's order
// (aria-labelledby, aria-label, a <label>, contents, title, placeholder, …).
// "" means the element has no accessible name. NameSources lists every source
// that had a value, in that order, so it shows where the name came from and
// what it outranked. Both are omitted when the element is left out of the
// accessibility tree.
//
// Value is the value a screen reader announces, from Chromium's accessibility
// tree: the text typed into a field (masked for a password), a drop-down
// <select>'s selected text, a slider's or spinbutton's number (written out,
// e.g. "7"). It is omitted when the element has none: an empty field, a
// checkbox, a radio, a button, a link. A list-style <select> (multiple, or
// size > 1) has no value; its selected options are in SelectedText.
//
// Description is the accessible description a screen reader reads after the
// rest (often after a pause), as Chromium computes it: the text of the
// aria-describedby targets (even hidden ones), else aria-description, else a
// title the name didn't already use. It is omitted when there is none.
//
// The states and properties in AXState (checked, expanded, disabled, level,
// …) come from Chromium's accessibility tree too, so native and ARIA ones are
// the same (a native indeterminate checkbox and aria-checked="mixed" are both
// Checked "mixed") and they reflect what the user did.
//
// Context is the focused element's ancestors in Chromium's accessibility tree,
// outermost first: the landmarks, groups, lists, tables, dialogs, … a screen
// reader announces as context when focus moves into them (e.g. main, form
// "Prefs", group "Sort by" for a radio in a fieldset). Plain wrappers
// (generic), nodes the tree ignores and the document itself are left out. A
// screen reader announces only the ones focus has just entered; Context has
// them all, every turn.
//
// PosInSet and SetSize are the element's position in its set and the set's
// size, as VoiceOver announces them ("2 of 5"): for an item with
// aria-posinset or aria-setsize, Chromium's numbers (NVDAPosInSet /
// NVDASetSize), which it then gives VoiceOver (AXARIAPosInSet /
// AXARIASetSize); otherwise VoiceOver's own count, counted from the DOM, as
// the accessibility tree CDP gives doesn't report it: radios with the
// same name in the same form, or visible siblings with the same role
// (options, tabs, menu items, tree items, list items, …); a menu's item
// counts among the menu's menu items of every kind and its separators, as
// VoiceOver does (measured). They are set only for elements in such a set.
//
// NVDAPosInSet and NVDASetSize are the position NVDA reads instead
// (IAccessible2's groupPosition): Chromium's own ordered set computation
// over its accessibility tree (AXTree::GetPosInSet / GetSetSize), which
// looks through generic wrappers, counts the three kinds of menu item
// together, splits a flattened tree by aria-level and combines
// aria-posinset / aria-setsize with its count; 0 when Chromium gives none.
// They are not part of the JSON.
//
// NodeID is Chromium's id for the element's DOM node, stable while the node
// lives (0 when unknown). Announce uses it to tell whether focus moved; it is
// not part of the JSON.
//
// Aria holds only the aria-* attributes that none of the fields above cover
// (e.g. aria-current, aria-valuetext, aria-setsize / aria-posinset,
// aria-controls), since Chromium's accessibility tree doesn't report them.
type FocusedElement struct {
	Role         *string       `json:"role,omitempty"`         // computed role, from Chromium's accessibility tree
	Name         *string       `json:"name,omitempty"`         // accessible name, from Chromium's accessibility tree; "" when none
	NameSources  []NameSource  `json:"nameSources,omitempty"`  // the sources that had a value, in precedence order
	Text         *string       `json:"text,omitempty"`         // screen-reader text content
	Value        *string       `json:"value,omitempty"`        // value, from Chromium's accessibility tree
	SelectedText *string       `json:"selectedText,omitempty"` // a list-style <select>'s selected options, ", "-joined
	Description  *string       `json:"description,omitempty"`  // accessible description, from Chromium's accessibility tree
	Context      []ContextItem `json:"context,omitempty"`      // ancestors a screen reader may announce, outermost first
	PosInSet     *int          `json:"posInSet,omitempty"`     // its position in its set ("2" of 5), see below
	SetSize      *int          `json:"setSize,omitempty"`      // the size of that set
	NVDAPosInSet int           `json:"-"`                      // the position NVDA reads, see above
	NVDASetSize  int           `json:"-"`                      // the set size NVDA reads
	// NVDASelectedCells is, for a selected table cell or header, how many
	// items NVDA finds selected in its table, the cell's selectionContainer
	// (getSelectedItemsCount), as Chromium answers it: the table's selected
	// direct children (rows, accSelection), else its selected cells
	// (IAccessibleTable2's nSelectedCells); 0 when unknown or not asked.
	// NVDA's focus speech says no "selected" for the cell when it is 1.
	// Not part of the JSON.
	NVDASelectedCells int `json:"-"`
	NodeID            int `json:"-"` // Chromium's DOM node id, to tell whether focus moved
	// VoiceOverDescriptionList is as ContextItem's, for a <dl> right around
	// it with nothing in Context between (a focusable <dt> or <dd>):
	// VoiceOver's focus speech takes it as the innermost container. NVDA's
	// speech doesn't use it. Not part of the JSON.
	VoiceOverDescriptionList *ContextItem `json:"-"`
	// NVDADialogText is, for an alert, alert dialog or native <dialog> with
	// no description of its own, its message text, which NVDA's Dialog
	// overlay gives it as its description (Dialog._get_description,
	// getDialogText): NVDA says it after its role and states wherever it
	// speaks it as an object (focus in focus mode, NVDA+Tab, object
	// navigation, NVDA+B), not in browse mode's buffer. VoiceOver ignores
	// it. Not part of the JSON.
	NVDADialogText string `json:"-"`
	// Focused is set by the session when the element has focus
	// (the active element of its root, document or shadow root)
	// before NVDA acts on it, for the focused state NVDA's #13221
	// exception tests on a list item.
	Focused    bool   `json:"-"`
	ChromeRole string `json:"-"` // Chromium's internal role (Video, Canvas, …) when Role stands in for one
	// Caret is an editable field's text at its caret, which NVDA reads on
	// focus in place of its value (see NVDA's focus speech); nil when
	// unknown.
	Caret *FieldCaret `json:"-"`
	// LastTreeLevel is the tree or list item level NVDA last said first
	// (speech's oldTreeLevel, kept across all its speech), when
	// TrackTreeLevel is set (by the session, see NVDATreeLevelAfter);
	// otherwise the element before's level stands in for it.
	LastTreeLevel  *int `json:"-"`
	TrackTreeLevel bool `json:"-"`
	// TableCell is where the element, a table cell (a cell, grid cell, row
	// header or column header), is in its table, from the grid Chromium's
	// table info (AXTableInfo) makes of it, aria-rowindex / aria-colindex
	// giving its row and column (NVDA's presentational numbers), its
	// headers' text their accessible names; nil for anything else.
	TableCell *BrowseTableCell `json:"-"`
	// TableRows and TableColumns are the element's row and column counts
	// when it is a table (a table, grid or treegrid), as Chromium gives
	// VoiceOver (aria-rowcount / aria-colcount when positive, else its
	// grid's): VoiceOver says them as focus lands on it. 0 otherwise.
	TableRows, TableColumns int `json:"-"`
	// InTreeGrid is set by the session on a row of a treegrid when Context
	// doesn't hold its ancestors (an object of NVDA's browse mode buffer,
	// BrowseField.InTreeGrid): a tree view item to NVDA. A row whose
	// Context has the treegrid is one without it.
	InTreeGrid bool `json:"-"`
	// Refocus is set by the session for NVDA's gainFocus on the object
	// already its focus, as on waking from sleep mode (doPreGainFocus kept
	// api.setFocusObject following the page while asleep): the new focus
	// matches the last entry of the old focus line, so the focus difference
	// level is past the ancestors and no focusEntered fires. NVDA speaks the
	// object alone.
	Refocus bool `json:"-"`
	// VoiceOverRow is the element's row number as VoiceOver says it when
	// its aria-expanded changes ("row 4 expanded"), for a tree item in a
	// tree or treegrid and a row of a treegrid, grid or table: Chromium posts
	// NSAccessibilityRowExpandedNotification /
	// RowCollapsedNotification for them (FireGeneratedEvent), and
	// VoiceOver says their AXIndex plus 1. For a tree item that is the
	// count of rows (tree items and rows) before it in its nearest tree or treegrid, depth first, collapsed
	// items' hidden children not being there (treeItemRowIndex). For a
	// row it is its place among its nearest treegrid's, grid's or table's
	// rows as AXTableInfo finds them (GetTableRowRowIndex), never counting
	// a row nested inside another row. 0 otherwise or when unknown. Not
	// part of the JSON.
	VoiceOverRow int `json:"-"`
	// VoiceOverTreeRows is, for a tree item in a tree, the tree's count of
	// visible tree items (its AXRows: getTreeItemDescendantNodeIds), which
	// VoiceOver says as the size in a top-level item's position ("2 of
	// 5"). 0 otherwise or when unknown. Not part of the JSON.
	VoiceOverTreeRows int `json:"-"`
	// Unfocused and Offscreen are set by the session for NVDAReportFocus,
	// which speaks Chromium's focused and off screen states: Unfocused when
	// the object isn't Chromium's focus (a navigator object NVDA+Numpad5
	// speaks), so it has no focused state; Offscreen when the object it
	// speaks (its active descendant, when it has one) is off screen to
	// Chromium (IsOffscreen: none of it within the viewport or a box
	// clipping it, or it has no size).
	Unfocused, Offscreen bool `json:"-"`
	// Unfocusable is set by the session for an object NVDA speaks that
	// can't take focus (object navigation, the mouse): Chromium gives it no
	// STATE_SYSTEM_FOCUSABLE (only for delegate->IsFocusable()) and NVDA's
	// ia2Web adds no FOCUSABLE (it does for an xml-roles gridcell). NVDA
	// then never says "not selected" for it (_processNegativeStates needs
	// SELECTABLE and FOCUSABLE): a grid row or a mail list's row with
	// aria-selected but no tabindex. Left unset, the element can take focus,
	// as the focus can. Not part of the JSON.
	Unfocusable bool `json:"-"`
	// LastTableCell is the table cell NVDA last spoke (speech's
	// _speechState, kept across all its speech, browse mode's too), when
	// TrackTableCell is set (by the session, see NVDATableCellAfter);
	// otherwise the cell spoken for the element before stands in for it.
	LastTableCell  NVDATableCellState `json:"-"`
	TrackTableCell bool               `json:"-"`
	// LastAncestorStates is which focus ancestors NVDA has had a state
	// change for since focus last moved, when TrackAncestorStates is set
	// (by the session, see NVDAAncestorStatesAfter); otherwise none has.
	LastAncestorStates  NVDAAncestorStates `json:"-"`
	TrackAncestorStates bool               `json:"-"`
	AXState                                // states and properties, from Chromium's accessibility tree
	Aria                map[string]string  `json:"aria,omitempty"`             // aria-* attributes no other field covers
	ActiveDescendant    *ActiveDescendant  `json:"activeDescendant,omitempty"` // element aria-activedescendant points at

	// MathSpeech is MathCAT's speech for the element when it is math with
	// MathML (set by the session, which runs MathCAT): NVDA's object speech
	// ends with it (getObjectSpeech's Role.MATH case). VoiceOver's
	// doesn't use it.
	MathSpeech []string `json:"-"`

	// VoiceOverMath is VoiceOver's words for a <math> (ChromeRole MathMLMath)
	// with an expression: "x squared", "a over b" (set by the session, which
	// reads them from Chromium's MathML tree; low confidence). VoiceOver says
	// "math", then them, in place of a name. NVDA's speech doesn't use it.
	VoiceOverMath string `json:"-"`

	// VoiceOverClickable is set (by the session) when Chromium gives
	// VoiceOver the Press action (AXPress) for the element only because it
	// is clickable (AXNodeData::IsClickable: a click, mousedown or mouseup
	// listener of its own), not by its role: never for a link, button, form
	// control or <label>, nor for a descendant of a clickable element
	// (Blink's kClickAncestor). VoiceOver then says "clickable"
	// (VoiceOverClickableWord) and lists Press in its Actions menu. NVDA's
	// speech doesn't use it.
	VoiceOverClickable bool `json:"-"`

	// VoiceOverImageAnnotation is Chrome's image annotation status for an
	// image without usable alt text (or a link whose only content is one),
	// set (by the session) on each reader's own copy: VoiceOver says an
	// image or link with it "Unlabeled graphic", and the session has already
	// put Chrome's prompt in Name for VoiceOverImageEligible
	// (VoiceOverImageName). NVDA's copy has the same name and, for an image
	// alone, Chrome on Windows' "Unlabeled graphic" as its
	// AXState.RoleDescription (NVDAUnlabeledImageRoleIn), which NVDA's speech
	// reads; NVDA's speech doesn't read the status itself.
	VoiceOverImageAnnotation VoiceOverImageAnnotation `json:"-"`

	// VoiceOverGroup is set (by the session) when the VoiceOver cursor is
	// on the element as a group it hasn't interacted with: an element with
	// items of its own (a list, a table, a landmark). Its hint is then the
	// instructions to interact with it (voiceOverInstructions' "group").
	// It is not part of the JSON.
	VoiceOverGroup bool `json:"-"`

	// VoiceOverLandmark is set (by the session) with VoiceOverGroup when
	// the group is a landmark VoiceOver reads through with Grouping behavior
	// Standard, its cursor already in it: its hint is then "You are
	// currently in <a> <role>." alone (voiceOverInLandmark). It is not part
	// of the JSON.
	VoiceOverLandmark bool `json:"-"`

	// VoiceOverTextField is set on an <input> or a <textarea>, Blink's
	// atomic text fields, from the DOM (not a contenteditable). Not part of
	// the JSON.
	VoiceOverTextField bool `json:"-"`

	// VoiceOverPopup is the popup an expanded editable combo box
	// (VoiceOverEditableComboBox) controls, its first aria-controls target
	// (set by the session): its role, name and, for a list box, its count
	// of options (ListItems). Chromium gives VoiceOver the aria-controls
	// targets as AXLinkedUIElements, and VoiceOver says the popup after
	// "expanded" ("list box", "Countries", "4 items"). nil otherwise. NVDA's
	// speech doesn't use it. Not part of the JSON.
	VoiceOverPopup *ContextItem `json:"-"`

	// NVDAFocus is the object Chromium's accessibility focus is on inside
	// the element's user agent shadow tree, when it is there and not on the
	// element itself: a date or time input's spin button (Month, Day, Year;
	// Hours, Minutes), a media element's control (its play button, its time
	// scrubber). Chromium fires its focus events for that object, so NVDA
	// has it as its focus in the element's place (every NVDA function here
	// speaks and judges it instead); its Context is the element's, the
	// element itself (with its ChromeRole), then its ancestors inside the
	// element. VoiceOver speaks the element as focus first reaches it, then
	// follows this object as it moves or changes inside (VoiceOverFocus).
	// Not part of the JSON.
	NVDAFocus *FocusedElement `json:"-"`

	// ComponentFocus marks an NVDAFocus that is the element focus is on
	// inside the page's own shadow roots (a web component: Lit, Shoelace,
	// Ionic, LWC), the element itself being their host, which
	// document.activeElement gives. Chromium builds its accessibility tree
	// from the flat tree and fires its focus events for that inner element,
	// so NVDA has it as its focus, as any NVDAFocus, and so does VoiceOver
	// (VoiceOverFocus), from the moment focus reaches the host: the host
	// itself is never spoken first. Its Context is its own, the host among
	// its ancestors. Not part of the JSON.
	ComponentFocus bool `json:"-"`

	// NVDAPopup is the highlighted row of a popup Chrome draws for the
	// element, while one is open and has a row highlighted: a <datalist>
	// suggestion in Chrome's autofill popup, a day in a date input's
	// calendar, a value in a time input's picker. Chrome makes that row its
	// focus for assistive technology (AXPlatformNode's popup focus override;
	// for a date or time picker, Blink's focus inside the popup document,
	// AXObjectCacheImpl::FocusedElement), so NVDA has it as its focus in the
	// element's place, before NVDAFocus: each new row is a focus change it
	// speaks, with its position and states, and the ancestors inside the
	// popup (its Context) that focus enters. VoiceOver follows it too
	// (VoiceOverFocus), the row having no hint. Its NodeID is not a DOM node (negative),
	// one per row. Not part of the JSON.
	NVDAPopup *FocusedElement `json:"-"`
}

// NameSource is one source of an element's accessible name that had a value,
// as Chromium's accessibility tree reports it. The first one that isn't
// Superseded is the name; a Superseded one was there but outranked.
type NameSource struct {
	// From is where the value came from: an attribute ("aria-labelledby",
	// "aria-label", "title", "placeholder", "alt", …), a native source
	// ("labelfor" for <label for>, "labelwrapped" for a wrapping <label>,
	// "legend", "figcaption", …) or "contents" (the element's own content).
	From       string `json:"from"`
	Value      string `json:"value"`
	Superseded bool   `json:"superseded,omitempty"`
}

// AXState is an element's states and properties as Chromium's accessibility
// tree reports them: what a screen reader is told about it besides its role,
// name and value. Embedded in FocusedElement and ActiveDescendant, its fields
// appear at their top level in JSON. A field is set only when Chromium reports
// it: pointers for the ones where false or 0 is worth saying (an unchecked
// checkbox, a collapsed menu, a minimum of 0), plain bools omitted when false.
// The exceptions: Required is also set from the DOM's required attribute
// when the tree leaves it out, as it does for a required checkbox, on a native
// control Blink takes it on alone (a <select>, a <textarea>, an <input> other
// than hidden, range, color, button, submit, reset and image). aria-required
// counts only as Chromium reports it, so on a role that doesn't support it
// (e.g. a button) Required stays false.
// ReadOnly, which the tree has only for a grid, a grid cell, a text field, a
// column or row header and a tree grid, is also worked out from the DOM as
// Chromium does for screen readers (a read-only <textarea> or text-field
// <input>, a search or number field too, else aria-readonly on a role that
// supports it, never when disabled).
//
// Ignored means Chromium leaves the element out of the accessibility tree,
// so a screen reader announces nothing for it; IgnoredReasons says why
// (Chromium's reason names, e.g. "ariaHiddenElement", "ariaHiddenSubtree",
// "notRendered"). An ignored element reports only these two fields. Chromium
// never ignores the element that has focus, even inside aria-hidden (it
// exposes it so a screen reader can announce it), so in practice this is set
// only on an ActiveDescendant.
type AXState struct {
	Checked         *string  `json:"checked,omitempty"`         // "true", "false" or "mixed": checkboxes, radios, switches, …
	Pressed         *string  `json:"pressed,omitempty"`         // "true", "false" or "mixed": toggle buttons
	Selected        *bool    `json:"selected,omitempty"`        // options, tabs, rows, …
	Expanded        *bool    `json:"expanded,omitempty"`        // comboboxes, menu buttons, disclosures, tree items, …
	Invalid         *string  `json:"invalid,omitempty"`         // "true", "grammar" or "spelling"; omitted when valid
	Level           *int     `json:"level,omitempty"`           // heading level; list / tree nesting depth
	HasPopup        *string  `json:"hasPopup,omitempty"`        // "menu", "listbox", "tree", "grid", "dialog" or "true"
	Orientation     *string  `json:"orientation,omitempty"`     // "horizontal" or "vertical"
	ValueMin        *float64 `json:"valueMin,omitempty"`        // range widgets: sliders, spinbuttons, progress bars, …
	ValueMax        *float64 `json:"valueMax,omitempty"`        // range widgets
	ValueText       *string  `json:"valueText,omitempty"`       // range widgets' human-readable value, when Chromium has one
	Autocomplete    *string  `json:"autocomplete,omitempty"`    // "list", "inline" or "both"
	KeyShortcuts    *string  `json:"keyShortcuts,omitempty"`    // aria-keyshortcuts, e.g. "Alt+S"
	AccessKey       string   `json:"-"`                         // the HTML accesskey attribute, trimmed, from the DOM: Chromium's AXAccessKey, in VoiceOver's hint only ("Access key available: S", see VoiceOverHint). Not part of the JSON
	RoleDescription *string  `json:"roleDescription,omitempty"` // aria-roledescription, spoken instead of the role
	Current         *string  `json:"current,omitempty"`         // aria-current: "page", "step", "location", "date", "time" or "true"
	Sort            *string  `json:"sort,omitempty"`            // a row or column header's aria-sort: "ascending", "descending" or "other" (any other value but "none")
	Placeholder     *string  `json:"placeholder,omitempty"`     // a field's placeholder, when its name came from elsewhere
	ErrorMessage    *string  `json:"errorMessage,omitempty"`    // the text of the aria-errormessage target, while invalid
	Details         []string `json:"details,omitempty"`         // Chrome's details-roles for the aria-details targets, NVDA's object speech: one entry per kind, sorted ("*", "comment", "definition", "doc-endnote", "doc-footnote", "popover"). Browse mode speaks BrowseField.BufferDetails instead
	IgnoredReasons  []string `json:"ignoredReasons,omitempty"`  // why, e.g. "ariaHiddenElement", "notRendered"
	Disabled        bool     `json:"disabled,omitempty"`        // native or aria-disabled, incl. via a disabled fieldset
	ReadOnly        bool     `json:"readOnly,omitempty"`        // read-only field or control (also from the DOM, see above)
	Required        bool     `json:"required,omitempty"`        // required field (also from the DOM, see above)
	Multiselectable bool     `json:"multiselectable,omitempty"` // listboxes, grids, … that allow several selected
	Busy            bool     `json:"busy,omitempty"`            // aria-busy: being updated
	Modal           bool     `json:"modal,omitempty"`           // modal dialogs
	Multiline       bool     `json:"multiline,omitempty"`       // a multi-line text field (a <textarea>, …)
	SingleLine      bool     `json:"singleline,omitempty"`      // CDP reports multiline false (aria-multiline="false")
	Editable        bool     `json:"editable,omitempty"`        // takes typed text (a text field, a contenteditable, an editable combo box)
	Protected       bool     `json:"protected,omitempty"`       // a password field
	Visited         bool     `json:"visited,omitempty"`         // a link to a page this tab has been to
	SamePage        bool     `json:"samePage,omitempty"`        // a link into the page it is on (NVDA's browse mode only)
	Ignored         bool     `json:"ignored,omitempty"`         // left out of the tree: a screen reader gets nothing for it
	// DescriptionFromAria is set when the element's description comes from
	// its aria-description (Chromium's description-from "aria-description",
	// which it takes only when no aria-describedby gives one), not from
	// aria-describedby, a title or another source: NVDA reads only that one
	// as an annotation (reportAriaDescription). Not part of the JSON.
	DescriptionFromAria bool `json:"-"`
	// Actions are the element's aria-actions targets (the attribute's
	// IDREFs, or ariaActionsElements on it or on its ElementInternals) as
	// Chromium keeps them (Blink's ActionsForSerialization, kActionsIds: each
	// once, with a name, clickable, focusable and not ignored; not on a role
	// such as generic or paragraph), in their order, each with a non-empty
	// accessible name. Chromium on macOS gives them VoiceOver as custom
	// actions (browser_accessibility_cocoa.mm's accessibilityCustomActions),
	// named by the target's name: VoiceOver's Actions menu lists them after
	// the standard actions, and its hint says "Actions available"
	// (VoiceOverCustomActions). NVDA doesn't use them. Not part of the JSON.
	Actions []AXAction `json:"-"`
	// DescriptionFrom is where the element's description came from, in
	// Chromium's order: "aria-describedby", "aria-description", "title" (a
	// title the name didn't use) or "other" (another native source); "" when
	// unknown. VoiceOver speaks the first two with the element, and gets the
	// others as the item's help tag (Chromium's AXHelp), spoken as its hint
	// (see VoiceOverHint); "" it speaks with the element too. Not part of
	// the JSON.
	DescriptionFrom string `json:"-"`
	// BrailleLabel and BrailleRoleDescription are the element's
	// aria-braillelabel and aria-brailleroledescription attributes as they
	// are ("" when absent or empty), which Chromium gives VoiceOver for
	// braille alone (kAXBrailleLabelAttribute,
	// kAXBrailleRoleDescriptionAttribute): VoiceOver's braille display
	// shows them in place of the name and the role word
	// (VoiceOverBrailleLine). Chromium gives NVDA the second alone, as the
	// IA2 attribute brailleroledescription, which NVDA's braille display
	// shows in place of the role (Preset.NVDABraille); NVDA never reads
	// aria-braillelabel. Nothing speaks them. Not part of the JSON.
	BrailleLabel           string `json:"-"`
	BrailleRoleDescription string `json:"-"`
	// Fieldset is set on a <fieldset>, whose description Chromium gives
	// VoiceOver as the help tag whatever its source, as VoiceOver doesn't
	// speak custom content on a fieldset. Not part of the JSON.
	Fieldset bool `json:"-"`
	// InputType is an <input>'s type attribute, lower case ("email",
	// "tel", "url", "datetime-local", "week", "month", …; "" for none or
	// another element), from the DOM: Chromium words some text fields and
	// date pickers to VoiceOver by it (see roleWord). Not part of the JSON.
	InputType string `json:"-"`
	// DetailsElement is set on a <details>, which CDP gives as a group and
	// VoiceOver with Chrome speaks as "group", the same word as any plain
	// group (see voSummaryWord's comment), so it changes no output; it is
	// kept to tell a <details> from another group. Not part of the JSON.
	DetailsElement bool `json:"-"`
	// SelectElement is set on a native <select>, which CDP gives as a plain
	// combobox, as it does an ARIA combo box, but Chromium gives VoiceOver as
	// a pop-up button (kComboBoxSelect) where an ARIA one is a combo box
	// (see isSelect). Not part of the JSON.
	SelectElement bool `json:"-"`
	// ComboGrouping marks an ARIA 1.1 wrapper combobox (Chromium's
	// kComboBoxGrouping): CDP gives it the role "combobox", not an internal
	// one, so the session tells it by not being focusable. VoiceOver says
	// "required" for it and no "invalid data". Not part of the JSON.
	ComboGrouping bool `json:"-"`
	// AtomicTextField is set (by the session) on an <input> or a <textarea>,
	// Blink's atomic text fields, from the DOM. An editable combobox is
	// kTextFieldWithComboBox, which has AXRequired, only then; a
	// contenteditable one is kComboBoxMenuButton. Not part of the JSON.
	AtomicTextField bool `json:"-"`
	// MathGraphic is set (by the session) on role="math" on an <img> where
	// NVDA has it as a graphic, not math (#16007): always in its browse
	// mode buffer (gecko_ia2, whose field the session gives the role
	// "image"), and as an object (focus, NVDA+Tab) when it has no MathML,
	// no data-mathml nor a single <math> child (ia2Web.Math._get_role).
	// Chromium's role is still math (ROLE_SYSTEM_EQUATION), not read-only
	// by default as an image is. VoiceOver's speech doesn't use it. Not
	// part of the JSON.
	MathGraphic bool `json:"-"`
	// ImageMap is set (by the session) on an image Chromium gives children,
	// the <area> links of its <map>: Chromium's IA2_ROLE_IMAGE_MAP
	// (IsImageWithMap), NVDA's Role.IMAGEMAP, "image map", which its browse
	// mode presents as layout (its area links alone) and its graphic quick
	// navigation skips. Set in NVDA's buffers and on focus, and on each
	// ancestor of the focus that is a native <img> (an ARIA img is a leaf, so
	// it stays a graphic). VoiceOver's speech doesn't use it. Not part of
	// the JSON.
	ImageMap bool `json:"-"`
	// CanvasFallback is set (by the session) on a <canvas> with fallback
	// content, any DOM child (a whitespace text node among them): Blink's
	// CanvasHasFallbackContent, which sets kCanvasHasFallback, Chromium's
	// IA2_ROLE_CANVAS, NVDA's Role.CANVAS, "canvas". A canvas without it
	// has no IA2 role, so NVDA has its MSAA role, ROLE_SYSTEM_GRAPHIC, a
	// graphic. Set in NVDA's buffers and on focus; an ancestor of the focus
	// has it by being one. VoiceOver's speech doesn't use it. Not part of
	// the JSON.
	CanvasFallback bool `json:"-"`
	// Win32 is set (by the session) on a control of a native Windows dialog
	// (the file chooser's, or a combo box of one of NVDA's own wx dialogs),
	// an MSAA object: NVDA gets no IA2 states or attributes from it, so an
	// editable one has no EDITABLE (IAccessibleHandler maps it from
	// IA2_STATE_EDITABLE alone) and a combo box has no IA2 haspopup (no
	// "opens list"). Not part of the JSON.
	Win32 bool `json:"-"`
}

// AXAction is one of an element's aria-actions targets (AXState.Actions):
// Name is the target's accessible name, which names the custom action
// Chromium gives VoiceOver for it, and NodeID its backendDOMNodeId, the
// element performing the action clicks (Chromium's handler does the
// target's default action).
type AXAction struct {
	Name   string
	NodeID int
}

// FieldCaret is an editable field's text at its caret: the text selected,
// or, with none, the caret's line. Rich is set for a rich text editor (a
// contenteditable), whose line the session reads with its fields instead.
type FieldCaret struct {
	Selected string `json:"selected,omitempty"`
	Line     string `json:"line,omitempty"`
	Rich     bool   `json:"rich,omitempty"`
}

// ContextItem is one ancestor in FocusedElement.Context: its role and, when it
// has one, its accessible name, both from Chromium's accessibility tree.
type ContextItem struct {
	Role string `json:"role"`
	Name string `json:"name,omitempty"`
	// Description is what NVDA reads after the name and role as focus enters
	// it: its accessible description, or for a dialog NVDA reads the text
	// of (a native <dialog>, an alertdialog), that text.
	Description string `json:"description,omitempty"`
	// NVDADialogText is, for an alert (role="alert", Chromium's
	// ROLE_SYSTEM_ALERT) with no description of its own, its message text:
	// NVDA gives every alert its Dialog overlay (IAccessible's _staticMap,
	// ia2Web's findExtraOverlayClasses), whose description is
	// getDialogText's, so NVDA reads it after the alert's name, role and
	// states as focus enters it. Only NVDA's speech and braille read it;
	// VoiceOver's, and the context comparison (sameContext), ignore it, so
	// an alert's changing text never re-enters it. Not part of the JSON.
	NVDADialogText string `json:"-"`
	// State is its states and properties, from Chromium's accessibility
	// tree (a header's aria-sort and its aria-current from the DOM, its
	// aria-details targets' kinds, as on FocusedElement): NVDA speaks them
	// as focus enters it (its focusEntered event), and the states a focus
	// ancestor gains (its event_stateChange).
	State AXState `json:"-"`
	// TableCell is where it is in its table when it is a table cell, as
	// FocusedElement's: NVDA says it as focus enters the cell.
	TableCell *BrowseTableCell `json:"-"`
	// NVDAPosInSet and NVDASetSize are its position in its set as Chromium
	// gives it to NVDA (IA2 groupPosition, as FocusedElement's): NVDA says
	// "3 of 10" for an article of a feed, a comment or a tab as focus
	// enters it (getPropertiesSpeech with OutputReason.FOCUSENTERED). 0 for
	// none. VoiceOver's speech doesn't use them. Not part of the JSON.
	NVDAPosInSet, NVDASetSize int `json:"-"`
	// VoiceOverPosInSet and VoiceOverSetSize are, for a group whose parent
	// is a list box or menu, its place among that parent's items and groups,
	// as VoiceOver counts its children: VoiceOver says it after the group
	// as focus enters it ("YEAR", "group", "2 of 3"; voListGroupWords). 0
	// for none. NVDA's speech doesn't use them. Not part of the JSON.
	VoiceOverPosInSet, VoiceOverSetSize int `json:"-"`
	// DescriptionFromAria is as AXState's: the description is its
	// aria-description. Not part of the JSON.
	DescriptionFromAria bool `json:"-"`
	// TableRows and TableColumns are its row and column counts when it is a
	// table (as FocusedElement's): VoiceOver says them as focus enters it.
	// Not part of the JSON.
	TableRows, TableColumns int `json:"-"`
	// ListItems is its count of list items when it is a list (the list items
	// the VoiceOver cursor counts for a list group, its nested lists'
	// apart): VoiceOver says it after "list" as focus enters it ("list", "3
	// items"). 0 when it isn't known (or the list has none): "list" alone.
	// For a <dl> (VoiceOverDescriptionList), its count of terms and
	// definitions, said the same way ("definition list", "4 items").
	// For the list box of a popup Chrome draws (FocusedElement.NVDAPopup),
	// its count of rows, said the same way ("list box", "3 items").
	// Not part of the JSON.
	ListItems int `json:"-"`
	// DialogItems is its count of items when it is a dialog or an alert
	// dialog (the items the VoiceOver cursor counts in it as a group):
	// VoiceOver with Chrome says it after the dialog's role as focus enters
	// it ("dialog", "with 2 items"; dialogSizeVoiceOver). 0 when it isn't
	// known (or the dialog has none). Not part of the JSON.
	DialogItems int `json:"-"`
	// MenuItems is, for a focused menu or menu bar VoiceOver takes as a
	// container of its active descendant (voDescendantFocus), the
	// explicit aria-setsize of that item, a direct child of it
	// (ActiveDescendant.AriaSetSize): VoiceOver says it after the menu's
	// name ("menu", "Options", "5 items"). 0 for none: no count. Not part
	// of the JSON.
	MenuItems int `json:"-"`
	// VoiceOverDescriptionList is the <dl> (Chromium's DescriptionList, a
	// ChromeRole with no Role; its NodeID, Name and ListItems, its count of
	// terms and definitions) right around it, when it is the nearest focus
	// ancestor inside one: a <dl> has no ARIA role, so it isn't in the
	// context itself. VoiceOver's focus speech takes it as a container
	// just outside this one, saying "definition list" and its count as
	// focus enters it (voWithDescriptionLists). NVDA's speech doesn't use
	// it. Not part of the JSON.
	VoiceOverDescriptionList *ContextItem `json:"-"`
	// ChromeRole is Chromium's internal role when Role stands in for one,
	// as FocusedElement's: set on the date, time or media element an
	// NVDAFocus is inside, which NVDA enters as a date editor or grouping.
	// Not part of the JSON.
	ChromeRole string `json:"-"`
	// Focusable is set when it can take focus (Chromium's focusable
	// property; STATE_SYSTEM_FOCUSABLE on Windows): NVDA switches to focus
	// mode on a focused list item, read-only by default as it is, when its
	// list is focusable (#13221), and brailles "not selected" for a
	// selectable ancestor only when it is (_processNegativeStates). The
	// session sets it too for an xml-roles gridcell, which ia2Web makes
	// FOCUSABLE. Not part of the JSON.
	Focusable bool `json:"-"`
	// HasFigcaption is set for a figure with a <figcaption> among its own
	// children: VoiceOver reads it as a figure though it has no name
	// (VoiceOverUnnamedFigure), but not its text as a name. NVDA's speech
	// doesn't use it. Not part of the JSON.
	HasFigcaption bool `json:"-"`
	// NameFrom is where its name comes from (NameSource.From of the first
	// source not superseded: "aria-label", "aria-labelledby", "contents",
	// …): the VoiceOver cursor reads a group in a list box labelled by
	// aria-label or aria-labelledby as its label then "dimmed", and its
	// hints skip it (VoiceOverLabelledOptGroup); focus speech says it as
	// any group in a list box (voListGroupWords). NVDA's speech doesn't use
	// it. Not part of the JSON.
	NameFrom string `json:"-"`
	// NodeID is Chromium's id for its DOM node (backendDOMNodeId, as
	// FocusedElement's), 0 when unknown: VoiceOver says nothing as focus
	// moves from a tree item to one of its ancestor tree items
	// (voToAncestorRow). Not part of the JSON.
	NodeID int `json:"-"`
}

// ActiveDescendant is the item a focused composite widget designates via
// aria-activedescendant: what a screen reader announces while DOM focus stays
// on the container. Missing is set when the id resolves to no element. Role,
// Name, NameSources, Value, Description, PosInSet, SetSize, NVDAPosInSet,
// NVDASetSize, NodeID, AXState and Aria follow the same rules as on
// FocusedElement.
type ActiveDescendant struct {
	Role        *string      `json:"role,omitempty"`
	Name        *string      `json:"name,omitempty"`
	NameSources []NameSource `json:"nameSources,omitempty"`
	Value       *string      `json:"value,omitempty"`
	Text        *string      `json:"text,omitempty"`
	Description *string      `json:"description,omitempty"`
	PosInSet    *int         `json:"posInSet,omitempty"`
	SetSize     *int         `json:"setSize,omitempty"`
	// NVDAPosInSet and NVDASetSize are as FocusedElement's.
	NVDAPosInSet int `json:"-"`
	NVDASetSize  int `json:"-"`
	// AriaSetSize is set when it has a non-empty aria-setsize, which
	// Chromium lists to VoiceOver as AXARIASetSize (an item-like role):
	// SetSize is then Chromium's, and VoiceOver says it as its focused
	// menu's count of items (ContextItem.MenuItems). Not part of the JSON.
	AriaSetSize bool `json:"-"`
	// NVDASelectedCells is as FocusedElement's, set when the cell or header is
	// selected (an active descendant is focusable to NVDA).
	NVDASelectedCells int    `json:"-"`
	NodeID            int    `json:"-"`
	ChromeRole        string `json:"-"`
	// VoiceOverClickable is as FocusedElement's.
	VoiceOverClickable bool `json:"-"`
	// LastTreeLevel and TrackTreeLevel are as FocusedElement's.
	LastTreeLevel  *int `json:"-"`
	TrackTreeLevel bool `json:"-"`
	// TableCell is as FocusedElement's (NVDA speaks the active descendant
	// after the focused element, from the table cell state that leaves).
	TableCell *BrowseTableCell `json:"-"`
	// VoiceOverSelectMenu is set when it is the highlighted option of a
	// native <select>'s open dropdown (session's selectMenuView), which
	// Chrome on macOS shows as a native menu: VoiceOver speaks it, its
	// opening and its closing as one (voSelectMenu). NVDA doesn't read it.
	VoiceOverSelectMenu *SelectMenuItem `json:"-"`
	AXState
	Aria    map[string]string `json:"aria,omitempty"`
	Missing bool              `json:"missing,omitempty"`
	// Context is its ancestors inside the focused element, outermost first,
	// as FocusedElement.Context (e.g. a named group of options in a list
	// box).
	Context []ContextItem `json:"context,omitempty"`
	// OutsideContext is, for one outside the focused element (the list box
	// popup of an editable combo box), its own ancestors past those it
	// shares with the focused element's Context, outermost first; Context
	// is then empty. NVDA, its focus moved to the active descendant, says
	// the ones it enters (Chromium's GetFocus, api.setFocusObject).
	OutsideContext []ContextItem `json:"-"`
	// Outside reports it is outside the focused element, and SharedContext how
	// many of the focused element's ancestors (its Context) it shares: NVDA,
	// the focus back on the element, enters the rest.
	Outside       bool `json:"-"`
	SharedContext int  `json:"-"`
}

// SelectMenuItem is what VoiceOver hears of the highlighted option in a
// native <select>'s open dropdown, a native menu in Chrome on macOS
// (ActiveDescendant.VoiceOverSelectMenu).
type SelectMenuItem struct {
	// Checked is set when the option is the <select>'s current value: the
	// menu item with the checkmark.
	Checked bool
	// Dimmed is set when the option is disabled (itself or its group).
	Dimmed bool
	// MenuItems is the menu's count of items: the <select>'s options and
	// group labels, not its separators.
	MenuItems int
}
