package session

import (
	"encoding/json"
	"fmt"
	"math"
	neturl "net/url"
	"slices"
	"strconv"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"

	"github.com/agenticcliorchestra/aclio-go-browser/preset"
	"github.com/agenticcliorchestra/aclio-go-browser/voiceoverlocale"
	"github.com/mxschmitt/playwright-go"
	"github.com/rivo/uniseg"
)

// VoiceOver's keys, as Apple's VoiceOver guide describes them: its
// VoiceOver cursor (navigation and general commands: VO-arrows,
// VO-Shift-Down / Up, VO-Home / End, VO-Space, VO-A, VO-L / P / S / W / C;
// VO-Up / Down by line off a table's cells, VO-J a linked item, VO-Shift-W
// the visible contents, VO-Shift-Fn-F4 / VO-Fn-Command-F4 between cursor and
// focus, VO-Shift-Fn-F5 / VO-Fn-Command-F5 between cursor and mouse
// pointer), its interaction commands (cpvokys07: VO-Shift-Space a mouse
// click, VO-Command-Shift-Space the sticky mouse, VO-Shift-M a shortcut menu,
// VO-Return selecting a menu or list item, VO-Backslash a disclosure
// triangle, VO-Command-Slash more content, VO-Shift-L an image's
// description, VO-Command-Space the Actions menu, VO-Shift-Escape the top
// level of the app: Chrome's window, as VO-Shift-Up out of the web area,
// vowindow.go),
// its rotor (VO-U, VO-Command-arrows), VO-Shift-U and its Item Chooser (VO-I) ("Use
// the VoiceOver rotor on Mac", "Use the Item Chooser"); its find commands
// (VO-Command-letter, "VoiceOver commands for finding items", cpvokys08) and
// VO-F / VO-G / VO-Shift-G (find text); and Quick Nav (vo27943): arrow-key
// Quick Nav, toggled with VO-Shift-Q (or Left and Right arrows together),
// and single-key Quick Nav, toggled with VO-Q. VO is VoiceOver's modifier,
// written VO+ (on a Mac Control-Option, or Caps Lock, which here stays
// NVDA's). A VO key is VoiceOver's alone: it never reaches NVDA (no
// cut-off, no command, no state) or the page, and VoiceOver hears it
// whatever NVDA's mode (VoiceOver is a separate program). While the rotor menus, the Item
// Chooser, the Actions menu, the help menus (VO-H, VO-H-H, VO-Shift-F,
// VO-N), the Find field or the custom label field are open, or keyboard help
// (VO-K) or the VO lock (VO-Semicolon) is on, keys go to VoiceOver instead of
// the page (see vohelp.go).
// Everything they say is VoiceOver's alone.
//
// In focus mode NVDA passes letters and arrows to the page, so VoiceOver's
// Quick Nav takes them before the page does; NVDA's own windows (its
// Elements List, Find dialog and message windows) take keys first. Where
// NVDA looks at the keys itself (browse mode, native selection, input help,
// one-key pass-through, review from browse mode: nvdaModeTakesKeys), its key
// wins: Quick Nav waits, and NVDA's browse mode keeps every letter and arrow
// it had. VO keys, and the keys VoiceOver's own
// windows and the VO lock take, stay VoiceOver's in every mode.
//
// The rotor's lists are those of VoiceOver Utility's Web Rotor tab, filled
// as Chromium's AXUIElementsForSearchPredicate search keys fill them, in
// document order. By default (Headings, Links, Window Spots, Form Controls,
// Tables, Landmarks, Frames, Web Spots, then Articles, each kept even when
// the page has none of its items) Links, Headings, Form Controls, Tables,
// Landmarks and Frames are Apple's (vo28035: "By default, they include …";
// high confidence), Articles is on and Visited Links, Images and the rest
// are off as Mozilla bug 1662155 has it, and the order is of medium
// confidence, as is what VoiceOver says in the menus ("<Name> menu", or "No items in"
// and "<Name> menu" for an empty list, then the selected item). The preset's VoiceOverWebRotor (SetVoiceOverWebRotor)
// chooses the lists and their order, as the Web Rotor pane does; the webpage
// summary and VO-Shift-I count every list it includes (Window Spots and Web
// Spots too), in its order. Web Spots holds the web spots the user created, the sweet
// spot first (Apple: it "appears first in the list of web spots in the
// VoiceOver rotor"), then VoiceOver's automatic web spots, which the page's
// headings and landmarks stand in for (low confidence). Window Spots, which
// Apple's rotor page names among the rotor's lists (where it sits by
// default: low confidence), holds the items VO-] / VO-[ walk: the web spots
// and auto web spots in the page's order. Arrow-key Quick Nav turns the same
// rotor (Left+Up / Right+Up) and moves by it (Up / Down), as VO-Command-arrows
// do; its other arrows are VoiceOver cursor commands (Left / Right VO-Left /
// Right, Right+Down / Left+Down VO-Shift-Down / Up, Up+Down VO-Space).
//
// Apple's web commands (vo27972): VO-Command-N / Shift-N move to the next /
// previous auto web spot (the rotor's Web Spots items the user didn't
// create), VO-Command-F / Shift-F to the next / previous frame (its Frames
// items), as a rotor jump does; VO-Command-Shift-} sets a web spot on the
// cursor's item, pressed twice (VO-Command-}-}) makes it the sweet spot, and
// VO-Command-Shift-{ removes it, VO-Command-] / [ moving between them (kept
// per tab and URL for the session, one sweet spot each, where the cursor
// starts when the page loads: vosweet.go). VO-B
// reads from the top of the page to the cursor, which stays;
// VO-Command-Page Down / Page Up read the next / previous sentence from the
// cursor's item, moving on to the next item outside its paragraph at its
// end; VO-Shift-I reads the page's statistics, its webpage summary (voPageSummary).
//
// The VoiceOver cursor is VoiceOver's own, one per tab, apart from focus and
// from NVDA's browse mode cursor. Its items come from the page's
// accessibility tree (its iframes' documents included), in DOM order
// (VoiceOver Utility › Web › Navigation's default): static text, and each
// element VoiceOver reads as one item (a heading, link, button, image, form
// control, list item, cell, anything focusable). A group (a list, table,
// row, group, toolbar, landmark, …) is one item too, until VO-Shift-Down
// interacts with it and the cursor moves among its own items. Generic
// containers and paragraphs are left out, their contents in their place.
// The rotor, the find commands and single-key Quick Nav move the same
// cursor; they search NVDA's virtual buffer of the page (built afresh,
// NVDA's own cursor untouched), and the item they land on is said as
// preset.Announce words it. When nothing is found VoiceOver plays a sound
// and says nothing: recorded as VoiceOver's "(sound: not found)".
//
// VoiceOver's defaults "keyboard focus follows VoiceOver cursor" and
// "VoiceOver cursor follows keyboard focus" (VoiceOver Utility ›
// Navigation) are on: the cursor landing on a focusable item focuses it
// (the focus change is announced as any is, by both readers, saying the
// item), and focus moving (Tab, a click, the page's script) brings the
// cursor to the focused element. VO-Shift-Fn-F3 turns both off for the tab
// ("Temporarily turn cursor tracking on or off") and on again;
// VO-Shift-Fn-F4 brings the cursor to focus, VO-Fn-Command-F4 focus to the
// cursor, either way. Only a new document starts a tab's cursor
// over: another tab's (attachAnnouncer), or the same tab's loading, which
// puts it on the web area (voPageLoad, pageload.go). A same-page link moves
// it to the element the fragment names (fragmentMove), a pushState route
// keeps it.

// voState is VoiceOver's own state, on the announcer.
type voState struct {
	// textCommand is set while a User command runs a Text row (VO+C, VO+C+C
	// as the character): the table commands of those keys stand aside.
	textCommand bool
	// reading is the Read All (VO-A, VO-B, a page's auto-speak) VoiceOver
	// said last in the batch, nil for none; cutReading is the one the key
	// being handled cut off, which fast forward and rewind during Read All
	// go on from (vosection.go).
	reading, cutReading *voReading
	// cursors are the VoiceOver cursors, one per tab (by its
	// playwright.Page).
	cursors map[any]*voCursor
	// rotor is the rotor's chosen list, by name ("": the first).
	rotor string
	// verbosity is the Verbosity rotor's list used last, by name ("": the
	// first; see voverbosity.go).
	verbosity string
	// menu is the open rotor menus or Item Chooser, nil for none.
	menu *voMenu
	// arrows and single are arrow-key and single-key Quick Nav.
	arrows, single bool
	// trackpad is on while Trackpad Commander, trackpad gesture control,
	// is (votrackpad.go).
	trackpad bool
	// rotorClick is set while a two-finger rotate turns the rotor
	// (votrackpad.go): voTurnRotor plays voSoundRotor before the list's
	// name, which VO+Command+ArrowRight / ArrowLeft don't.
	rotorClick bool
	// flick is set while a flick right / left (votrackpad.go) is its VO
	// arrow: in a text field VoiceOver interacts with it reads by the
	// granularity Command-drag set (voCursor.gran), which the keys don't; so
	// it does on a text field or text element Command-drag set one on.
	flick bool
	// numPad is on while NumPad Commander, numeric keypad control, is
	// (VO-Clear, vonumpad.go).
	numPad bool
	// braille is on while Braille Keyboard Input is (VO-Y, vobraille.go);
	// brailleCap and brailleNum are its capital and numeric indicators,
	// typed and waiting for the next letters.
	braille, brailleCap, brailleNum bool
	// brailleHeld are the modifiers Braille Keyboard Input's "Map Braille
	// key to …" chords mapped to the next braille key, brailleLatched those
	// its "toggle" chords latched, by voBrailleMods' bits (vobraille.go).
	brailleHeld, brailleLatched uint8
	// history is VoiceOver's announcement history for the braille display
	// (vobraille.go), oldest first, its last voBrailleHistoryKept: what
	// the Notifications menu keeps (notifications) and the web
	// notifications' banners and alerts. historyOpen is on while the
	// display shows it (Dots 1-3-4-5 + Space), historyAt the shown one,
	// counted from the most recent.
	history     []string
	historyOpen bool
	historyAt   int
	// brailleShown is what VoiceOver's braille display shows, the line of
	// the item it last landed on as panning left it (vobraille.go;
	// preset's VoiceOverBraille); nil for nothing yet.
	brailleShown *voBrailleDisplay
	// curtain is on while VoiceOver's screen curtain is (VO-Shift-Fn-F11,
	// the three-finger triple-tap; vovisual.go), for the session. NVDA's
	// screen curtain (screencurtain.go) is apart.
	curtain bool
	// optionKeys is on while VO-Shift-K has turned Option-key commands on,
	// for the session: the User command set's Option keys then run their
	// commands (vocommands.go).
	optionKeys bool
	// dropHotSpot is set while "Drop Marked Item" waits for a hot spot's
	// number key (vodragdrop.go): the next key is VoiceOver's.
	dropHotSpot bool
	// find is the text VoiceOver searched last (VO-G finds it again);
	// findField is the text of its Find field while it is open (findOpen).
	find, findField string
	findOpen        bool
	// findHistory is VoiceOver's own list of past searches for the session,
	// most recent first (voAddFindHistory), apart from NVDA's; findAt is the
	// entry the open Find field shows (ArrowUp / ArrowDown), -1 for none.
	findHistory []string
	findAt      int
	// label is VoiceOver's custom label field's text while it is open
	// (labelOpen, VO-Slash), labelFor the backendDOMNodeId of the item it
	// labels (volabel.go).
	label     string
	labelOpen bool
	labelFor  int
	// labels are the custom labels set with VO-Slash: per tab (by its
	// playwright.Page), then per URL (without its fragment), by the item's
	// backendDOMNodeId, for the session (volabel.go).
	labels map[any]map[string]map[int]string
	// lastSpeech is the text of VoiceOver's last utterance, which VO-Z
	// repeats and VO-Shift-C copies (rememberVoiceOverSpeech).
	lastSpeech []string
	// lastItems are those utterances with their Own flag, so that VO-Z
	// repeats them through the punctuation level exactly as before.
	lastItems []preset.Announcement
	// voice is the language root of the voice VoiceOver speaks in now, for
	// Detect Languages: "" for its own language's (volanguage.go).
	voice string
	// keyHelp is on while VoiceOver's keyboard help (VO-K) has the keys,
	// locked while its VO modifier is locked (VO-Semicolon); see vohelp.go.
	keyHelp, locked bool
	// scrolling is on while VoiceOver interacts with scroll bars (VO-Shift-S,
	// voscroll.go): keys scroll, Escape or Fn-Tab stops.
	scrolling bool
	// notifications are VoiceOver's recent announcements (live regions,
	// ariaNotify), oldest first, for its Notifications menu (VO-N).
	notifications []string
	// dropped are the announcements VoiceOver dropped in the action being
	// performed, for its result: a normal ariaNotify while it was speaking,
	// a polite live region during a Read All (voDrop, interrupt.go).
	dropped []string
	// banners are the macOS banners of the page's web notifications
	// (notifications.go), oldest first, each with when it goes away: the
	// Notifications menu lists those still shown. Alerts are among them
	// until they are closed (voalert.go).
	banners []voBanner
	// alerts are the notification alerts on the screen, oldest first, and
	// alertAt the one VoiceOver's cursor is on, nil while it is elsewhere
	// (voalert.go).
	alerts  []*voAlert
	alertAt *voAlert
	// passNext is set by VO-Tab: VoiceOver ignores the next key, which
	// reaches the page as the keys it is (voPassKey).
	passNext bool
	// spots are the web spots set with VO-Command-Shift-}: per tab (by its
	// playwright.Page), then per URL (without its fragment), the
	// backendDOMNodeIds of their items, for the session.
	spots map[any]map[string][]int
	// sweet are the sweet spots set with VO-Command-Shift-}-}: per tab, then
	// per URL (as spots), the backendDOMNodeId of the one web spot that
	// leads the rotor's Web Spots list, and where VoiceOver's cursor starts
	// when a document of the URL loads (vosweet.go).
	sweet map[any]map[string]int
	// sweetKeys are the sweet spots' places in their documents (as sweet,
	// voSpotKeyJS), by which a later document of the URL finds its own.
	sweetKeys map[any]map[string]string
	// hot are the hot spots set with VO-Shift-[number]: per tab (by its
	// playwright.Page), then per URL (without its fragment), ten by number
	// key, for the session (vohotspot.go).
	hot map[any]map[string]*voHotSpots
	// actHot are the hot spots of the activities that keep their own
	// (preset.VoiceOverActivity's HotSpots), by the activity's name, then
	// as hot: in use while the activity is in force, kept for the session.
	actHot map[string]map[any]map[string]*voHotSpots
	// hotMarked is, per tab, the hot spot set its page's watch marks follow
	// ("" the session's, else an activity's name; voFollowHotSpots).
	hotMarked map[any]string
	// watch is the item under the VoiceOver cursor the page watches for
	// changes (vocursorchange.go).
	watch voWatch
	// attrs are the text attributes of the text VoiceOver read last, as
	// "When text attributes change" compares them (voattributes.go); nil
	// before the first.
	attrs *voAttrs
	// paused is VoiceOver's speech a two-finger tap (or, with "Pause speech
	// when not touching the trackpad" on, a drag's lift) paused in this
	// batch, until a second one resumes it or it is cancelled (pauseVO).
	paused *speechPause
	// muted is on while a three-finger double-tap has muted VoiceOver's
	// speech, until a second one unmutes it (votrackpad.go).
	muted bool
	// chromeMenu is Chrome's context menu VO+Shift+M opened (the Mac's,
	// chromeui.go), nil while none is: it has every key (voChromeMenuKey).
	chromeMenu *chromeMenu
	// then is what a VO key at the window level (vowindow.go) leaves for
	// Chrome to do once VoiceOver lets go of the key and a's lock
	// (voRunThen): a tab switch, a toolbar command, the address bar's focus.
	then func(b *Browser) (string, error)
	// speech is VoiceOver's speech settings in the rotor
	// (VO-Command-Shift-arrows), for the session (vospeech.go).
	speech voSpeechRotor
}

// voCursor is the VoiceOver cursor in one tab.
type voCursor struct {
	// url is the page's URL at the cursor's last key: a fragment changed
	// since moves the cursor to the element it names (fragmentMove).
	url string
	// item is the accessibility node id of the item under it, "" before
	// the first item of the document, and backend that item's
	// backendDOMNodeId (0 for none). The groups it is interacting with
	// are the item's (see voLocate).
	item    string
	backend int
	// endOf is the accessibility node id of the landmark, list or table
	// whose end the cursor is on ("end of <name> <role>", "end of list",
	// "end of table": VO-Right's stop after its last item with Grouping
	// behavior Standard; vonav.go), item being that group; any other move of
	// item (voSetItem) clears it.
	endOf string
	// context is the containers of the item under it, outermost first, the
	// item itself last when it is one (its role and name only): set as the
	// cursor moves (voSetItem) and as it follows focus (voFocusItems), kept
	// when focus is lost (focusLostVO), nil on the web area otherwise.
	// Focus speech says the landmark focus enters only when it isn't the
	// one the cursor was in (voCursorContext,
	// preset.AnnounceEachSinceAtWith). before is what context was before
	// the cursor moved onto its item, and moved is set from that move
	// until focus speech: the cursor moving focus onto its item compares
	// with where it came from.
	context, before []preset.ContextItem
	moved           bool
	// sortButton is the backendDOMNodeId of the sort button VO+| moved the
	// cursor to (inside the item, a table cell read as one), for VO+Space to
	// press; 0 once the cursor moved to another item. sortHeader is the
	// header cell that button is in (or the sortable header itself), sortFrom
	// the cell VO+| left and sortTable cur.table then: VO+| again on the
	// button or its header goes back there (votable.go). All are 0 (or "")
	// once the cursor moved to another item. sortPick is the header the
	// header menu chose (voHeaderMenuKey), for the VO+| it runs; 0 otherwise.
	sortButton, sortHeader, sortFrom, sortPick int
	sortTable                                  string
	// area is the accessibility node id of a child frame's web area the
	// cursor is on (VO+Shift+Fn+F5 over the frame's blank part), with item
	// "": VO+Fn+F3 describes it, and VO+ArrowRight goes to the frame's first
	// item. "" for none.
	area string
	// focus is the backendDOMNodeId of the element focus (or the rotor,
	// a find command, a fragment) last moved to, for the cursor to follow
	// at its next key; 0 for none.
	focus int
	// lastKey is the VO key pressed last, repeats how often it was pressed
	// again since, with nothing else between (VO-W-W, VO-C-C).
	lastKey string
	repeats int
	// sentItem is the item (its accessibility node id) whose sentence
	// VO-Command-Page Down / Page Up read last, sentence its index in the
	// item's paragraph; "" when the last key was another.
	sentItem string
	sentence int
	// cell is the place of the table cell the cursor spoke last (or
	// followed focus to), nil after anything else: the next cell says only
	// the header that changed since (votable.go).
	cell *preset.BrowseTableCell
	// table is the accessibility node id of the table VoiceOver is
	// interacting with (VO-Shift-Down on it), "" when it isn't: only then
	// do VO-Right / VO-Left keep to a cell's row (votable.go).
	table string
	// control is the accessibility node id of the slider, stepper, splitter
	// or text field VoiceOver is interacting with (VO-Shift-Down on it), ""
	// when it isn't; text is VoiceOver's position in a text field's text
	// (vocontrol.go). Moving the cursor off the control stops interacting.
	control string
	text    voTextPos
	// gran is the reading granularity Trackpad Commander's Command-drag set
	// (an index of voGranularities) on granItem, the accessibility node id
	// of the text field or text element the cursor was on, "" for none: the
	// flicks right / left read that item's text by it (vocontrol.go).
	// granText is VoiceOver's position in that text while it doesn't
	// interact with the item. Stopping interaction keeps them; the cursor
	// moving to another item, or a new document, clears them (voClearGran).
	gran     int
	granItem string
	granText voTextPos
	// charItem is the accessibility node id of the item, a text field
	// VoiceOver doesn't interact with or a text element, whose text
	// NumPad Commander's Command-Keypad 1 / 2 stepped through by
	// character, "" for none; charText is VoiceOver's position in that text
	// (vonumpad.go). The cursor moving to another item, or a new document,
	// clears them (voClearCharPos).
	charItem string
	charText voTextPos
	// groupTables is VO-Command-Equals's per-table override of Group items
	// within (web tables), by the page's URL and the table's index among its
	// tables (voTableGroupKey), so it is remembered for that table across reloads,
	// as Apple says: only the table the cursor is in is affected. A table not in it
	// has the VoiceOver Utility setting (voWebSettings.groupTables).
	groupTables map[string]bool
	// untracked is set while cursor tracking is off (VO-Shift-Fn-F3): the
	// cursor doesn't follow keyboard focus, nor focus the cursor. It is the
	// tab's, and lasts across its page loads until VO-Shift-Fn-F3 again.
	untracked bool
	// multi is the accessibility node id of the list or table VoiceOver's
	// multiple selection (VO-Command-Return) is on in, "" while it is off;
	// multiUntracked is what untracked was before it turned tracking off,
	// for its stop to restore (vomultiselect.go).
	multi          string
	multiUntracked bool
	// keyTree is the tree voCursorKey read for the key being handled, for
	// voMultiSelectLeft to check the cursor against without reading it again.
	keyTree *voTree
	// readyTree is a tree just built for voCursorKey to use, not building
	// another (voPointerMovesCursor); it is used once.
	readyTree *voTree
	// hoverAt is where the pointer was last checked by a hover (vonav.go),
	// hoverSet whether it was.
	hoverAt  [2]float64
	hoverSet bool
	// mouseItem is the item (its accessibility node id) "Speak text under
	// mouse after delay" said last in the tab (voSpeakUnderMouse), "" for
	// none or once a hover found only a web area there.
	mouseItem string
	// stickyDown is set while VO-Command-Shift-Space's sticky mouse holds
	// the button down in the tab, until it is pressed again (mouse up).
	stickyDown bool
	// mark is the backendDOMNodeId of the item VO-Comma marked for drag and
	// drop in the tab (vodragdrop.go), 0 for none: it stays through drops,
	// until another item is marked, a new document loads, or the item is
	// removed or hidden.
	mark int
	// window is set while the cursor is out of the page's web area, at the
	// level of Chrome's window (VO-Shift-Up at the page's top level,
	// VO-Shift-Escape; vowindow.go); item stays the page's item it left,
	// for VO-Shift-Down on the web area to go back to. nil in the page.
	window *voWindow
}

// VoiceOver's sound effects (VoiceOver Utility › Audio, "Mute sound
// effects"), recorded in its feed as NVDA's sounds are, "(sound: …)": not
// speech, so never its last phrase (VO+Z, VO+Shift+C), left alone by its
// punctuation level and never marked cut off. Apple names none of them:
// the names are plain ones (low confidence on which play).
const (
	// voSoundNotFound is played when VoiceOver finds nothing; it says
	// nothing.
	voSoundNotFound = "(sound: not found)"
	// voSoundBlank is played when a touch finds no item (Apple: "play a
	// sound effect to indicate a blank area").
	voSoundBlank = "(sound: blank area)"
	// voSoundBoundary is played when the cursor can't move past an edge.
	voSoundBoundary = "(sound: boundary)"
	// voSoundWrap is played, with Allow cursor wrapping on, as the cursor
	// wraps from the last item to the first or the first to the last, in
	// place of voSoundBoundary and before the item it lands on (Apple's
	// Getting Started guide, Navigating Content: "You hear cues when you
	// wrap to the next line, or wrap from top to bottom or from bottom to
	// top"; AppleVis: "a nice wrapping sound effect as it wraps"). Medium
	// confidence that it plays with Chrome, low on what it sounds like:
	// Apple doesn't name it.
	voSoundWrap = "(sound: wrap)"
	// voSoundInteract / voSoundStopInteracting are played on starting /
	// stopping interaction (VO-Shift-Down / VO-Shift-Up), before what is
	// said.
	voSoundInteract        = "(sound: interact)"
	voSoundStopInteracting = "(sound: stop interacting)"
	// voSoundSecureCharacter is played in place of each character typed
	// into a password field (TetraLogical: "instead a noise indicates
	// this is secure information"; VoiceOver on macOS 15.5 with Chrome
	// 139).
	voSoundSecureCharacter = "(sound: secure character)"
	// voSoundAlert is played before what an assertive live region says
	// (role="alert", or aria-live="assertive"), VoiceOver reading the
	// region's AXARIALive; a polite one gets none (Patrick H. Lauke's
	// live-region tests, VoiceOver on macOS 14.4.1 with Chrome 124 and
	// Safari 17.4.1: "All announced (aria-live=assertive and role=alert
	// prefixed with earcon)"; medium confidence that it plays).
	voSoundAlert = "(sound: alert)"
	// voSoundRotor is played before each setting's name as a two-finger
	// rotate turns the trackpad gestures rotor (Apple: "As you 'turn' the
	// rotor, VoiceOver speaks each setting and plays a clicking sound");
	// Apple says it of the gesture only, so VO-Command-Right / Left Arrow
	// play none.
	voSoundRotor = "(sound: rotor click)"
)

// SetVoiceOverMuteSounds turns VoiceOver Utility's Sound > "Mute sound
// effects" on or off for b (preset.Preset's VoiceOverMuteSounds; off by
// default): "Turn off VoiceOver sound effects. This option doesn't affect
// VoiceOver speech or the audio of other apps."
func SetVoiceOverMuteSounds(b *Browser, on bool) {
	if a := b.announcer; a != nil {
		a.mu.Lock()
		defer a.mu.Unlock()
		a.voMuteSounds = on
	}
	b.voiceOverMuteSounds = on
}

// voSoundPhrase returns unmuted, or muted when the preset mutes VoiceOver's
// sound effects (VoiceOverMuteSounds): an action's result words what
// VoiceOver does, and with the sounds muted it plays none.
func voSoundPhrase(a *announcer, unmuted, muted string) string {
	if a != nil && a.voMuteSounds {
		return muted
	}
	return unmuted
}

// voSoundEffect reports whether it is one of VoiceOver's sound effects,
// which "Mute sound effects" silences: every "(sound: …)" item VoiceOver
// plays. That takes in the voSound… earcons above (the gestures rotor's
// click, voSoundRotor, too) and the page loading tone, and also the
// tones the Verbosity "Play Tone" options play (voLinkTone,
// voAttributeTone, voDeleteTone, voCapitalTone, voMisspelledTone,
// voSpacesTone, voIndentTone, voProgressTone,
// voStatusTone, voRowsTone): low confidence, as Apple doesn't say
// whether those are sound effects the setting mutes. The help tag
// notification (preset.VoiceOverHelpTagNotification) is speech and
// stays. NVDA's sounds and beeps are NVDA's items, never VoiceOver's.
func voSoundEffect(it preset.Announcement) bool {
	return it.VoiceOver && strings.HasPrefix(it.Text, "(sound: ")
}

// muteVoiceOverSounds leaves VoiceOver's sound effects (voSoundEffect) out of
// items, for "Mute sound effects": an item NVDA also says stays NVDA's
// alone. VoiceOver's speech and NVDA's items don't change.
func muteVoiceOverSounds(items []preset.Announcement) []preset.Announcement {
	out := make([]preset.Announcement, 0, len(items))
	for _, it := range items {
		if voSoundEffect(it) {
			if !it.NVDA {
				continue
			}
			it.VoiceOver, it.VoiceOverCutOff = false, false
		}
		out = append(out, it)
	}
	return out
}

// voRotorList is one of the rotor's lists, shown whenever the Web Rotor
// setting includes it, even with no item on the page (VoiceOver's "No items
// in, Articles menu."). match is given a buffer node's field; text
// lists the page's runs of text instead (Static Text). spots adds the web
// spots the user created to the items match finds (voRotor). node, when
// set, matches buffer nodes in match's place (Form Controls, which needs
// the node's focusable state), each listed as item says it when item is
// set (Live Regions), else as match's are.
type voRotorList struct {
	name  preset.VoiceOverRotorList
	match func(preset.BrowseField) bool
	text  bool
	// lines, with text, makes each drawn line of a run of text an item of
	// its own (Lines), rather than each run (Static Text).
	lines bool
	spots voRotorSpots
	node  func(buf *vbuf, n int) bool
	item  func(a *announcer, buf *vbuf, n int) voItem
}

// voRotorSpots is how a rotor list holds the web spots the user created
// (VO-Command-Shift-}): not at all, first (Web Spots: the sweet spot at the
// very top, then the others in the page's order, then the auto web spots),
// or among the auto web spots in the page's order (Window Spots, as VO-] /
// VO-[ move between them).
type voRotorSpots int

const (
	voNoSpots voRotorSpots = iota
	voSpotsFirst
	voSpotsInOrder
)

// voAutoWebSpot matches the items standing in for VoiceOver's auto web spots
// ("an auto web spot on the first item in each group"): the page's headings
// and landmarks (low confidence).
func voAutoWebSpot(f preset.BrowseField) bool {
	return f.Role == "heading" || voLandmark(f)
}

// voRotorLists are every list VoiceOver Utility's Web Rotor may include
// (preset.VoiceOverRotorListsAll), by name; which of them the rotor shows,
// and in what order, is its setting (voRotorEnabled). Buttons, Text Fields,
// Checkboxes, Radio Groups and Lists match as Chromium's AXButtonSearchKey,
// AXTextFieldSearchKey, AXCheckBoxSearchKey, AXRadioGroupSearchKey and
// AXListSearchKey do, with their predicates' roles (switches, menu item
// checkboxes, list boxes, description lists; medium confidence), Static Text as
// AXStaticTextSearchKey, each run of text. Headings, Links, Form Controls
// and Landmarks match as Chromium's AXHeadingSearchKey, AXLinkSearchKey,
// AXControlSearchKey and AXLandmarkSearchKey do (voRotorHeading, voIsLink,
// voFormControlNode, voRotorLandmark). Web Spots and Window Spots hold
// the auto web spots (voAutoWebSpot) and the web spots the user created
// (voRotorSpots); Auto Web Spots holds the auto web spots alone (whether
// VoiceOver then drops them from Web Spots is unknown: Web Spots keeps
// them). Non-Visited Links matches as Chromium's AXUnvisitedLinkSearchKey
// does, the links not visited. Lines is each drawn line of the text
// VoiceOver's cursor reads, in reading order (voAllLinesFor): Chromium has
// no line search key, so its items come from the page's layout, as VO-L's
// line does (low confidence on what each item says).
var voRotorLists = map[preset.VoiceOverRotorList]voRotorList{
	preset.VoiceOverRotorHeadings:        {name: preset.VoiceOverRotorHeadings, match: voRotorHeading},
	preset.VoiceOverRotorLinks:           {name: preset.VoiceOverRotorLinks, match: voIsLink},
	preset.VoiceOverRotorFormControls:    {name: preset.VoiceOverRotorFormControls, node: voFormControlNode},
	preset.VoiceOverRotorTables:          {name: preset.VoiceOverRotorTables, match: roleIn("table", "grid", "treegrid")},
	preset.VoiceOverRotorLandmarks:       {name: preset.VoiceOverRotorLandmarks, match: voRotorLandmark},
	preset.VoiceOverRotorWindowSpots:     {name: preset.VoiceOverRotorWindowSpots, match: voAutoWebSpot, spots: voSpotsInOrder},
	preset.VoiceOverRotorWebSpots:        {name: preset.VoiceOverRotorWebSpots, match: voAutoWebSpot, spots: voSpotsFirst},
	preset.VoiceOverRotorArticles:        {name: preset.VoiceOverRotorArticles, match: roleIn("article")},
	preset.VoiceOverRotorVisitedLinks:    {name: preset.VoiceOverRotorVisitedLinks, match: func(f preset.BrowseField) bool { return f.Role == "link" && f.Visited }},
	preset.VoiceOverRotorImages:          {name: preset.VoiceOverRotorImages, match: voGraphic},
	preset.VoiceOverRotorFrames:          {name: preset.VoiceOverRotorFrames, match: voFrame},
	preset.VoiceOverRotorButtons:         {name: preset.VoiceOverRotorButtons, match: roleIn("button", "switch")},
	preset.VoiceOverRotorTextFields:      {name: preset.VoiceOverRotorTextFields, match: func(f preset.BrowseField) bool { return f.Role == "textbox" || f.Role == "searchbox" || f.Editable }},
	preset.VoiceOverRotorCheckboxes:      {name: preset.VoiceOverRotorCheckboxes, match: roleIn("checkbox", "menuitemcheckbox")},
	preset.VoiceOverRotorRadioGroups:     {name: preset.VoiceOverRotorRadioGroups, match: roleIn("radiogroup")},
	preset.VoiceOverRotorLists:           {name: preset.VoiceOverRotorLists, match: voIsList},
	preset.VoiceOverRotorStaticText:      {name: preset.VoiceOverRotorStaticText, text: true},
	preset.VoiceOverRotorLiveRegions:     {name: preset.VoiceOverRotorLiveRegions, node: voLiveRegionNode, item: voLiveRegionItem},
	preset.VoiceOverRotorNonVisitedLinks: {name: preset.VoiceOverRotorNonVisitedLinks, match: func(f preset.BrowseField) bool { return f.Role == "link" && !f.Visited }},
	preset.VoiceOverRotorAutoWebSpots:    {name: preset.VoiceOverRotorAutoWebSpots, match: voAutoWebSpot},
	preset.VoiceOverRotorLines:           {name: preset.VoiceOverRotorLines, text: true, lines: true},
}

// voLiveRoles are the roles that make an element a live region for the
// rotor's Live Regions list (and "Toggle announcements for web region",
// announcerJS's liveArea), aria-live polite or assertive making any other
// one.
var voLiveRoles = map[string]bool{"alert": true, "status": true, "log": true, "marquee": true, "timer": true}

// voLiveRegionNode reports whether buffer node n is a live region's root:
// a live role (voLiveRoles), or Chromium's live status polite or assertive
// on the node with no live region root above it (the "root" property only
// a node inside a region has).
func voLiveRegionNode(buf *vbuf, n int) bool {
	vn := buf.nodes[n]
	if voLiveRoles[vn.field.Role] {
		return true
	}
	live, _ := axString(vn.ax, "live")
	if live != "polite" && live != "assertive" {
		return false
	}
	for _, p := range vn.ax.Properties {
		if p.Name == "root" {
			for _, r := range p.Value.RelatedNodes {
				if r.BackendDOMNodeID != 0 && r.BackendDOMNodeID != vn.ax.BackendNodeID {
					return false
				}
			}
		}
	}
	return true
}

// voLiveRegionItem is live region n as the rotor's Live Regions list says
// it: its name, else its text, and its role word, as VoiceOver says an item
// (low confidence: Apple prints no words for the list).
func voLiveRegionItem(a *announcer, buf *vbuf, n int) voItem {
	f := buf.nodes[n].field
	if f.Name == "" {
		var words []string
		for _, m := range buf.order {
			if m != n && buf.nodes[m].internal == "StaticText" && buf.isInside(m, n) {
				if t := voNodeText(buf, m); t != "" {
					words = append(words, t)
				}
			}
		}
		f.Name = strings.Join(words, " ")
	}
	return voItem{node: n, text: preset.VoiceOverItemWith(a.lang, f, voOptions(a)), name: f.Name}
}

// voGraphic matches Chromium's graphic search key (IsImageOrVideo): images and
// svgs (an <svg> with accessible children keeps Chromium's SvgRoot, which
// VoiceOver gets as an image: voIsImage), and the video and canvas, which
// carry the generic role here and their own ChromeRole. Doc covers are left out (no role here). A canvas without
// a name or fallback content has no line in the buffer, so voReaches skips
// it and the list does not show it; a named canvas is one item of VoiceOver's
// buffer ("Chart image"), and one with fallback content is listed too.
func voGraphic(f preset.BrowseField) bool {
	return voIsImage(f.Role) || f.ChromeRole == voSvgRole || f.ChromeRole == "Canvas" || f.ChromeRole == "Video"
}

// voFrame matches the rotor's Frames list and VO-Command-F: an <iframe>
// (the buffer's "iframe"), and an <embed> or <object> (Chromium's
// EmbeddedObject, PluginObject), which TetraLogical heard VoiceOver with
// Chrome 139 say as "frame" and reach with VO+Command+F (medium confidence;
// Chromium gives them to VoiceOver as an AXGroup, not a frame).
func voFrame(f preset.BrowseField) bool {
	return f.Role == "iframe" || voEmbedded(f.ChromeRole)
}

// voEmbedded reports whether Chromium's internal role chromeRole is an
// <embed>'s (EmbeddedObject) or an <object>'s (PluginObject), which
// VoiceOver says as a "frame".
func voEmbedded(chromeRole string) bool {
	return chromeRole == "EmbeddedObject" || chromeRole == "PluginObject"
}

// voIsControlRoles are the buffer's roles for Chromium's ui::IsControl
// (ax_role_properties.cc): kButton, kCheckBox, kComboBoxMenuButton,
// kComboBoxSelect, kListBox, kMenuItem, kMenuItemCheckBox, kMenuItemRadio,
// kRadioButton, kScrollBar, kSearchBox, kSlider, kSpinButton, kSwitch, kTab,
// kTextField, kTextFieldWithComboBox, kTree, kTreeGrid and kTreeItem.
// kColorWell, kDisclosureTriangle (a <summary>), kPopUpButton and
// kToggleButton are "button" here, kDate, kDateTime and kInputTime
// "textbox"; voIsControlChromeRoles has them by their Chromium role too.
var voIsControlRoles = map[string]bool{
	"button": true, "checkbox": true, "combobox": true, "listbox": true,
	"menuitem": true, "menuitemcheckbox": true, "menuitemradio": true,
	"radio": true, "scrollbar": true, "searchbox": true, "slider": true,
	"spinbutton": true, "switch": true, "tab": true, "textbox": true,
	"tree": true, "treegrid": true, "treeitem": true,
}

// voIsControlChromeRoles are the roles of ui::IsControl the buffer has by
// their Chromium role (ChromeRole) alone: kColorWell, kDate, kDateTime,
// kDisclosureTriangle(Grouped), kInputTime, kMenuListOption, kPopUpButton
// and kToggleButton.
var voIsControlChromeRoles = map[string]bool{
	"ColorWell": true, "Date": true, "DateTime": true, "DisclosureTriangle": true,
	"DisclosureTriangleGrouped": true, "InputTime": true, "MenuListOption": true,
	"PopUpButton": true, "ToggleButton": true,
}

// voLinkRoles are Chromium's ui::IsLink (ax_role_properties.cc): kLink and
// the DPUB link roles kDocBackLink, kDocBiblioRef, kDocGlossRef and
// kDocNoteRef.
var voLinkRoles = map[string]bool{
	"link": true, "doc-backlink": true, "doc-biblioref": true, "doc-glossref": true, "doc-noteref": true,
}

// voFormControlNode matches the rotor's Form Controls list (and single-key
// Quick Nav's C) at buffer node n. VoiceOver has no form control search key
// of its own, so this is NSAccessibilityControlSearchKey, Chromium's
// AccessibilityControlPredicate (one_shot_accessibility_tree_search.cc): a
// control (ui::IsControl: voIsControlRoles, voIsControlChromeRoles; an editable
// element is Chromium's text field), or a focusable node that isn't an
// iframe, a link (ui::IsLink) or the platform document (kRootWebArea,
// kPdfRoot): a <div tabindex=0>, a focusable heading or cell (a
// scroller reached only by Tab isn't: Chrome flags it focusable only while a
// screen reader runs). Medium confidence that VoiceOver's list uses
// AXControlSearchKey.
func voFormControlNode(buf *vbuf, n int) bool {
	f := buf.nodes[n].field
	if voIsControlRoles[f.Role] || voIsControlChromeRoles[f.ChromeRole] || f.Editable {
		return true
	}
	return axBool(buf.nodes[n].ax, "focusable") && f.Role != "iframe" && f.ChromeRole != "IframePresentational" &&
		!voLinkRoles[f.Role] && f.Role != "RootWebArea" && f.ChromeRole != "RootWebArea" && f.ChromeRole != "PdfRoot"
}

// voLandmark matches a landmark (preset.VoiceOverLandmark: a form or region
// only with a name), as VoiceOver's cursor reads through them and its auto
// web spots hold them. The rotor's Landmarks list is voRotorLandmark's.
func voLandmark(f preset.BrowseField) bool {
	return preset.VoiceOverLandmark(f.Role, f.Name)
}

// voRotorLandmark matches the rotor's Landmarks list (and single-key Quick
// Nav's W): NSAccessibilityLandmarkSearchKey, Chromium's
// AccessibilityLandmarkPredicate (one_shot_accessibility_tree_search.cc):
// kApplication, kArticle, kBanner, kComplementary, kContentInfo, kFooter,
// kForm, kHeader, kMain, kNavigation, kRegion, kSearch and kSection. An
// article, a role="application" and a form are listed named or not; a
// <section> or role="region" without a name is Chromium's
// kSectionWithoutName, which isn't, nor is a <header> / <footer> inside a
// section (kSectionHeader / kSectionFooter). Medium confidence that
// VoiceOver's list uses AXLandmarkSearchKey.
func voRotorLandmark(f preset.BrowseField) bool {
	switch f.Role {
	case "application", "article", "form":
		return true
	}
	return voLandmark(f)
}

// voRotorHeading matches the rotor's Headings list: Chromium's
// AccessibilityHeadingPredicate, ui::IsHeading (kHeading and kDocSubtitle;
// a <summary> only behind a feature flag, so not here). A doc-subtitle has
// no level (kHierarchicalLevel), so heading levels 1-6 don't find it.
func voRotorHeading(f preset.BrowseField) bool {
	return f.Role == "heading" || f.Role == "doc-subtitle"
}

// voIsLink matches the rotor's Links list: Chromium's
// AccessibilityLinkPredicate, ui::IsLink (voLinkRoles). Visited Links and
// Non-Visited Links keep Chromium's own predicates, which test kLink alone.
func voIsLink(f preset.BrowseField) bool {
	return voLinkRoles[f.Role]
}

// voList is a list of items as a menu shows them.
type voList struct {
	name  string
	items []voItem
}

// voItem is one item: its buffer node, its text, the name typing filters
// it by (its text without its role), and a heading's level.
type voItem struct {
	node       int
	text, name string
	level      int
	// key is the VoiceOver command a help menu's item runs, as written
	// ("VO+Command+H"), "" for any other item.
	key string
	// sound is the sound a Sounds Help item plays ("(sound: boundary)",
	// vohelp.go), "" for any other item.
	sound string
}

// voMenu is the open rotor menus (lists, the one shown) or Item Chooser
// (one list), with the typed filter and the items it leaves, the selected
// one of them.
type voMenu struct {
	chooser bool
	// system is set for the Window and Application Choosers (VO-Fn-F2-F2,
	// VO-Fn-F1-F1; voorient.go): Return keeps the window or app.
	system bool
	// verbosity is set for the Verbosity rotor (VO+V, voverbosity.go): its
	// list is voVerbosityListsOf(voText)[list], sel the setting said last.
	verbosity bool
	// activities is set for the Activity Chooser (VO-X, voactivity.go):
	// its items are VoiceOver's default settings and the activities, by name.
	activities bool
	// recognition is set for the image recognition menu (VO-Shift-R,
	// vorecognition.go): its items are voRecognitionItems, by key.
	recognition bool
	// kind is one of VoiceOver's help menus (vohelp.go), "" for the rotor,
	// Item Chooser and Actions menu.
	kind voMenuKind
	// parent is the menu a submenu (Sounds Help, vohelp.go) was opened
	// from, which ArrowLeft goes back to (Escape and Fn-Tab close the
	// whole menu, as Apple says); nil for any other menu.
	parent *voMenu
	// actions are the Actions menu's actions (VO-Command-Space), one for
	// each item of its one list, done to the element with
	// backendDOMNodeId target; nil for the rotor and Item Chooser.
	actions []voAction
	target  int
	// headers is set for VO-Vertical Line's header menu (votable.go): its
	// entries, the column header then the row header, sel the one selected;
	// its one list is empty, named by its title.
	headers []voHeaderChoice
	// targets are, for each of actions, the backendDOMNodeId of the element
	// a custom action (voCustomAction) is done to, its aria-actions target;
	// 0 for the others, done to target.
	targets []int
	// alert is the notification alert the Actions menu is for (voalert.go),
	// whose actions are alertWords', nil for an item of the page.
	alert *voAlert
	buf   *vbuf
	url   string
	lists []voList
	list  int
	text  []rune // the letters typed
	level int    // the heading level typed (Headings), 0 for none
	shown []int  // indexes into lists[list].items
	sel   int    // index into shown, -1 when it is empty
}

// voOwnKeys reports whether one of VoiceOver's own windows (its Find field,
// custom label field, keyboard help, scrolling) or the VO lock has the keys:
// they go to VoiceOver first, whatever NVDA's mode.
func voOwnKeys(vo *voState) bool {
	return vo != nil && (vo.findOpen || vo.labelOpen || vo.keyHelp || vo.locked || vo.scrolling || vo.dropHotSpot)
}

// sayVO adds what VoiceOver alone says, one item per string. A language
// change (langItem; see volanguage.go) marks the page's text after it as in
// that language, for Detect Languages, and is not said; voPageMark marks
// it as the page's text too (preset.Announcement's VoiceOverText), for the
// pronunciation substitutions (vopronunciation.go).
func sayVO(a *announcer, items ...string) {
	var said []preset.Announcement
	lang, page := "", false
	for _, t := range items {
		if code, ok := strings.CutPrefix(t, voPageMark); ok {
			lang, page = code, true
			continue
		}
		if code, ok := strings.CutPrefix(t, langMark); ok {
			lang, page = code, false
			continue
		}
		if m, ok := strings.CutPrefix(t, voPitchItemMark); ok {
			said = append(said, preset.Announcement{Text: m, VoiceOver: true, Own: true})
			continue
		}
		if t != "" {
			said = append(said, preset.Announcement{Text: t, VoiceOver: true, VoiceOverLang: lang, VoiceOverText: page})
		}
	}
	if len(said) > 0 {
		appendSaid(a, said...)
	}
}

// sayVOOwn is sayVO for VoiceOver's own wording (a report, a status), which
// its punctuation level leaves as written.
func sayVOOwn(a *announcer, items ...string) {
	var said []preset.Announcement
	for _, t := range items {
		t = strings.TrimPrefix(t, voPitchItemMark)
		if t != "" {
			said = append(said, preset.Announcement{Text: t, VoiceOver: true, Own: true})
		}
	}
	if len(said) > 0 {
		appendSaid(a, said...)
	}
}

// voMenuOpen reports whether VoiceOver's rotor menus, Item Chooser or
// Actions menu have the keys.
func voMenuOpen(b *Browser) bool {
	a := b.announcer
	if a == nil {
		return false
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.vo != nil && a.vo.menu != nil
}

// arrowChord is a key of two arrows pressed together ("ArrowLeft+ArrowRight"),
// its arrows sorted ("Down", "Left", "Right", "Up"), or "" for any other key.
func arrowChord(s string) string {
	parts := strings.Split(s, "+")
	if len(parts) != 2 {
		return ""
	}
	var names []string
	for _, p := range parts {
		name, ok := strings.CutPrefix(p, "Arrow")
		if !ok || !slices.Contains([]string{"Down", "Left", "Right", "Up"}, name) {
			return ""
		}
		names = append(names, name)
	}
	if names[0] == names[1] {
		return ""
	}
	slices.Sort(names)
	return names[0] + "+" + names[1]
}

// voiceOverKey handles key as VoiceOver would, before NVDA and the page get
// it, and reports whether it did (the key then reaches neither NVDA nor the
// page) and what to report back: a VO key, any key while VoiceOver's menus,
// Find field or custom label field are open, and the keys Quick Nav takes
// while it is on and NVDA's mode doesn't take them (nvdaModeTakesKeys).
// What the key left for Chrome to do (a tab switch, a toolbar command at
// the window level: vowindow.go) runs once VoiceOver lets go of it.
func voiceOverKey(b *Browser, key string) (bool, *string, error) {
	handled, msg, err := voiceOverKeyTaken(b, key)
	msg, err = voRunThen(b, msg, err)
	return handled, msg, err
}

// voiceOverKeyTaken is voiceOverKey up to what Chrome does after it, with
// b's announcer locked.
func voiceOverKeyTaken(b *Browser, key string) (taken bool, result *string, err error) {
	k := parseKey(key)
	chord := arrowChord(key)
	a := b.announcer
	handled := func(msg string) (bool, *string, error) { return true, &msg, nil }
	if a == nil {
		if k.vo {
			return handled("VoiceOver isn't running in this session: the VO key did nothing, and it reached neither NVDA nor the page.")
		}
		return false, nil, nil
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.vo != nil {
		a.vo.speech.ran = false
	}
	defer voSpeechRelease(a)
	// NumPad Commander's keypad keys, while it is on (vonumpad.go): VoiceOver's
	// whatever NVDA's mode, as the VO lock's keys are. The result names the
	// key and its command.
	np, npMod, npBase, isNP := voNumPadTakes(a, key)
	// Braille Keyboard Input's chords, while it is on (vobraille.go):
	// VoiceOver's, but where NVDA's mode takes the keys, as Quick Nav's are.
	br, isBr := voBrailleTakes(a, key)
	npLabel := ""
	defer func() {
		if npLabel != "" && result != nil {
			s := npLabel + *result
			result = &s
		}
	}()
	open := a.vo != nil && a.vo.menu != nil
	quick := a.vo != nil && (a.vo.arrows || a.vo.single || a.vo.findOpen || a.vo.labelOpen || a.vo.keyHelp || a.vo.locked || a.vo.scrolling || a.vo.dropHotSpot)
	// Escape or Fn-Tab stops multiple selection (vomultiselect.go), then goes
	// on as before.
	stopMulti := !k.vo && !open && chord == "" && voMultiStopKey(k) && voMultiSelecting(a) &&
		!a.vo.findOpen && !a.vo.labelOpen && !a.vo.keyHelp && !a.vo.locked && !a.vo.scrolling
	// Enable fast searching's Command-letter (vonav.go) is VoiceOver's too.
	fast := !isBr && !k.vo && !open && chord == "" && voFastSearchKey(a, k)
	// An Option-key command of the User command set, while VO-Shift-K has
	// turned them on (vocommands.go), is VoiceOver's too.
	_, optKey := voOptionKeyCommand(a, k, chord)
	optKey = optKey && !open && !isNP && !isBr
	// A key VoiceOver can't take goes on untouched (the page's queued
	// events still waiting for NVDA, as before).
	// Up Arrow / Down Arrow while the braille display shows the
	// announcement history (vobraille.go): VoiceOver's, where NVDA's mode
	// doesn't take them.
	histKey := a.vo != nil && a.vo.historyOpen && a.brailleOut && !open && chord == "" && k.plain() && !k.cmd && !k.fn &&
		(k.base == "ArrowUp" || k.base == "ArrowDown") && !a.vo.findOpen && !a.vo.labelOpen && !a.vo.keyHelp && !a.vo.scrolling
	early := !k.vo && !open && !quick && chord == "" && !stopMulti && !fast && !optKey && !isNP && !isBr
	if early && !histKey {
		return false, nil, nil
	}
	if !open {
		processLocked(a) // where focus is now, and NVDA's mode
	}
	if histKey {
		if !nvdaModeTakesKeys(a.nvda) && !nvdaWindowHasKeys(a.nvda) {
			a.hint = nil
			voTakeKey(a)
			return handled(voBrailleHistoryMove(a, k.base == "ArrowUp", "VoiceOver's announcement history, "+k.base+": "))
		}
		if early {
			return false, nil, nil
		}
	}
	// VoiceOver's key cuts its pause short (see hints.go), along with the
	// hint of a focus change processing it just set off.
	a.hint = nil
	if open && (a.cdp == nil || a.page.URL() != a.vo.menu.url) {
		a.vo.menu, open = nil, false // it closed with its page
		if !k.vo && !isNP && !isBr {
			return false, nil, nil // NVDA's key, as it always was
		}
	}
	if a.cdp == nil {
		if !k.vo && !isNP && !isBr {
			return false, nil, nil
		}
		return handled("VoiceOver has no page: the VO key did nothing.")
	}
	// VoiceOver runs whatever NVDA's mode (it is a separate program), but
	// where a key is both NVDA's and Quick Nav's, NVDA's browse mode (and
	// its other modes that look at the keys) wins: Quick Nav's letters,
	// arrows and arrow chords, Escape and fast searching wait, and the key
	// does what it does for NVDA. VO keys, and the keys VoiceOver's own
	// windows and the VO lock take, stay VoiceOver's.
	// An assigned Option-key command is VoiceOver's own modifier command,
	// like a VO key, never NVDA's.
	if !k.vo && !open && !optKey && !isNP && !voOwnKeys(a.vo) && nvdaModeTakesKeys(a.nvda) {
		return false, nil, nil
	}
	if !k.vo && !open && nvdaWindowHasKeys(a.nvda) {
		return false, nil, nil // NVDA's own window, or a JavaScript dialog, has the keys
	}
	if isNP {
		// A keypad key: keyboard help says its command; an unassigned key,
		// or a command the session lacks, does nothing; Escape closes what
		// VoiceOver has open; any other is its VO key from here on, as that
		// key does where VoiceOver is.
		npKey := voNumPadWritten(npMod, npBase)
		switch {
		case a.vo.keyHelp:
			voTakeKey(a)
			return handled(voNumPadHelp(a, np, npMod, npBase))
		case np.what == "":
			voTakeKey(a)
			return handled(voNumPadUnassigned(npKey))
		case np.kind == voNumPadNotSimulated:
			voTakeKey(a)
			return handled(voNumPadNotDone(npKey, np))
		case np.kind == voNumPadChar:
			// No VO key reads the previous / next character: it is
			// NumPad Commander's own (voNumPadReadChar), in the page's
			// text; with VoiceOver's menu or a window of its open, nothing
			// happens.
			voTakeKey(a)
			if open || a.vo.findOpen || a.vo.labelOpen || a.vo.scrolling {
				return handled(voNumPadLabel(npKey, np) + "VoiceOver's menu, Find field, label field or scroll mode is open, not the page's text: nothing happened, and the key reached neither NVDA nor the page.")
			}
			msg, err := voNumPadReadChar(a, npKey, np, npBase == "Numpad2")
			return true, msg, err
		case np.kind == voNumPadTable && !open && !voCursorOnCell(a):
			voTakeKey(a)
			return handled(voNumPadOffTable(npKey, np))
		case np.kind == voNumPadEscape && !open && !a.vo.findOpen && !a.vo.labelOpen && !a.vo.scrolling:
			voTakeKey(a)
			// Escape goes on to the page (voEscapeToPage), which checks
			// Chrome's address bar or find bar itself: this returns before
			// the Chrome-field block below.
			msg, err := voEscapeToPage(a, voNumPadLabel(npKey, np), "key")
			return true, msg, err
		}
		npLabel = voNumPadLabel(npKey, np)
		key, k, chord = np.key, parseKey(np.key), ""
		stopMulti, fast = false, false
	}
	if isBr {
		// A braille chord: keyboard help says it; a character goes to
		// VoiceOver's open window as its key, or into the focused text
		// field; a command that does nothing says so; Escape closes what
		// VoiceOver has open; Tab, Delete and Return reach the page; any
		// other is its VO key from here on, as that key does.
		cmd, known := voBrailleCommandOf(br)
		window := open || a.vo.findOpen || a.vo.labelOpen || a.vo.scrolling
		label := voBrailleLabel(br, cmd)
		if a.vo.keyHelp {
			voTakeKey(a)
			return handled(voBrailleHelp(a, br))
		}
		modded, isModded := voBrailleModdedKey(a, br, cmd, known)
		switch {
		case known && a.vo.historyOpen && a.brailleOut && voBrailleHistoryStep(br) != 0:
			// The announcement history on the braille display: Move up /
			// down go through it (vobraille.go).
			voTakeKey(a)
			return handled(voBrailleHistoryMove(a, voBrailleHistoryStep(br) > 0, label))
		case isModded:
			// A key with the modifiers mapped to it: pressed as a press
			// action of it is, once VoiceOver lets go of the chord.
			voTakeKey(a)
			return handled(voBrailleSendKey(a, label, modded, "the braille key with the modifiers mapped to it"))
		case known && cmd.kind == voBrailleHistory && a.brailleOut:
			voTakeKey(a)
			return handled(voBrailleToggleHistory(a, br, cmd))
		case known && (cmd.kind == voBrailleModifier || cmd.kind == voBrailleModifierToggle):
			voTakeKey(a)
			return handled(voBrailleMapModifier(a, br, cmd))
		case !voBrailleIsCommand(br) && !window:
			voTakeKey(a)
			return voBrailleType(a, br)
		case !voBrailleIsCommand(br):
			text, why := voBrailleCharOf(a, br)
			if text == "" {
				voTakeKey(a)
				return handled(label + why + "; the keys reached neither NVDA nor the page.")
			}
			key = voBrailleCharKey(text) // what VoiceOver's window has typed
		case known && cmd.kind == voBraillePan && a.brailleOut:
			voTakeKey(a)
			return handled(voBraillePanned(a, br, cmd))
		case !known || cmd.kind == voBraillePan || cmd.kind == voBrailleHistory || cmd.kind == voBrailleNotSimulated:
			voTakeKey(a)
			return handled(voBrailleNotDone(br, cmd, known))
		case cmd.kind == voBrailleEscape && !window:
			voTakeKey(a)
			msg, err := voBrailleEscapeNothing(a, br, cmd)
			return true, msg, err
		case cmd.kind == voBraillePage && !window:
			voTakeKey(a)
			msg, err := voBraillePageKey(a, br, cmd)
			return true, msg, err
		case voBrailleKeyless(cmd):
			// No VO key: its Trackpad Commander gesture's command. A pause
			// is taken before the chord cuts the speech off, as the
			// two-finger tap's is.
			var pt voPauseTap
			if cmd.kind == voBrailleSpeechPause {
				pt = voBeforePauseTap(a)
			}
			voTakeKey(a)
			msg, err := voBrailleDo(a, br, cmd, open, pt)
			return true, msg, err
		default:
			key = cmd.key
		}
		npLabel = label
		k, chord = parseKey(key), ""
		stopMulti, fast = false, false
	}
	// Chrome's address bar or find bar (omnibox.go, chromeui.go): VoiceOver's cursor
	// commands do nothing there (the lock toggle, VO+N, VO+K and VO+H work),
	// but with its cursor at the window level (vowindow.go) or on a
	// notification alert (voalert.go), whose keys go on to voKey; other keys
	// go to the field,
	// VoiceOver's own windows (its Find and label fields, keyboard help,
	// scrolling) and the Quick Nav toggle keeping theirs.
	if vo := a.vo; !open && chromeFieldFocused(a.nvda) && chord == "" &&
		(vo == nil || !vo.findOpen && !vo.labelOpen && !vo.keyHelp && !vo.scrolling && !vo.dropHotSpot) {
		isVO := k.vo || vo != nil && vo.locked && !k.nvda
		if isVO && !voGlobalKey(k) && !voAtWindow(a) && !voOnAlert(a) {
			return handled(voChromeFieldKey(a.nvda))
		}
		if !isVO {
			return false, nil, nil
		}
	}
	if stopMulti {
		// VoiceOver doesn't take Escape or Fn-Tab: it stops multiple
		// selection, cursor tracking back as it was (saying nothing), and
		// the key goes on to the page or Quick Nav as it would.
		voStopMultiSelect(voCursorOf(a))
		if !quick {
			return false, nil, nil
		}
	}
	// With "Always allow keyboard commands to navigate websites" off, a
	// Quick Nav key the focused widget handles itself goes on to NVDA and
	// the page untouched, as with Quick Nav off (voweb.go).
	if !k.vo && !open && !fast && !stopMulti && !a.vo.scrolling && !a.vo.findOpen && !a.vo.labelOpen && !a.vo.keyHelp && !a.vo.locked && !a.vo.dropHotSpot &&
		voQuickNavLeavesKey(a, k, chord) {
		return false, nil, nil
	}
	voTakeKey(a)
	// From here on VoiceOver takes the key: Fn with an arrow is the key it
	// stands for (voFnArrow). Keyboard help names the key as written.
	raw := k
	k = voFnArrow(k)
	if a.vo.dropHotSpot {
		// "Drop Marked Item" waits for a hot spot's number key
		// (vodragdrop.go).
		a.vo.dropHotSpot = false
		return voDropHotSpotKey(a, k, chord)
	}
	if open {
		msg, err := voMenuKey(a, k)
		return true, &msg, err
	}
	if a.vo.scrolling {
		return voScrollKey(a, raw, chord) // every key, as the rotor's (voscroll.go)
	}
	if a.vo.findOpen && (!k.vo || voFindHistoryArrow(k)) {
		return voFindFieldKey(a, k)
	}
	if a.vo.labelOpen && !k.vo {
		return voLabelFieldKey(a, k)
	}
	if a.vo.keyHelp && !k.nvda {
		return voKeyHelpKey(a, raw, key, chord)
	}
	// The User command set's Option-key command (vocommands.go).
	if u, ok := voOptionKeyCommand(a, k, chord); ok && optKey {
		return voRunUser(a, u, key)
	}
	if a.vo.locked && !k.vo && !k.nvda && chord == "" {
		k.vo = true // the VO lock: the key is VO and the key
	}
	if !k.vo && fast {
		voCursorOf(a).keyTree = nil
		msg, err := voCursorKey(a, k) // the next item starting with the letter (vonav.go)
		return true, msg, err
	}
	if !k.vo {
		// The User command set's Quick Nav key, over the built-in one.
		if u, ok := voQuickNavUserCommand(a, k, chord); ok {
			return voRunUser(a, u, key)
		}
		return voQuickNavChecked(a, k, chord)
	}
	// The User command set's VO key, over the built-in one; a key written
	// pressed twice ("VO+H+H") stays the built-in command's, and so does a
	// NumPad Commander key's, which runs the command, not the key.
	if _, double := voDoubleOf(key); !double && npLabel == "" {
		if u, ok := voUserCommand(a, preset.VoiceOverInputKey, k, ""); ok {
			return voRunUser(a, u, key)
		}
	}
	if voDoubleH(key) {
		wasOpen := a.vo.labelOpen
		a.vo.labelOpen = false // the Commands menu takes the keys: the label field closes
		ok, msg, err := voOpenCommands(a)
		if wasOpen && err == nil && msg != nil {
			s := *msg + " VoiceOver's custom label field closed, unsaved."
			msg = &s
		}
		return ok, msg, err
	}
	if _, ok := voDoubleCommand(key); ok {
		return voKeyAgain(a, k, voPresses(key)) // VO-Fn-F2-F2, VO-M-M, … written as one key
	}
	return voKey(a, k)
}

// voGlobalKey reports whether VO key k is a command that works wherever
// focus is, in Chrome's address bar and find bar too: the VO lock toggle
// (VO+Semicolon, or Semicolon alone), the Notifications menu (VO+N),
// keyboard help (VO+K) and the help menu (VO+H).
func voGlobalKey(k key) bool {
	if k.shift || k.ctrl || k.alt || k.meta || k.cmd || k.nvda {
		return false
	}
	switch strings.ToLower(k.base) {
	case ";", "semicolon", "n", "k", "h":
		return true
	}
	return false
}

// voKeyAgain does VO key k as pressed a second time right after the first:
// a key written double ("VO+Fn+F2+F2", voDoubleCommand), or one run from
// the Commands menu; presses is how many presses it makes (voPresses).
func voKeyAgain(a *announcer, k key, presses int) (bool, *string, error) {
	cur := voCursorOf(a)
	cur.lastKey, cur.repeats = voGestureID(voFnArrow(k)), max(presses-2, 0)
	return voKey(a, k)
}

// voTakeKey is VoiceOver taking a key (or a trackpad gesture, votrackpad.go),
// with a's lock held: what it was still saying in the batch is cut off
// (interrupt.go), and its cursor catches up with the page's URL.
func voTakeKey(a *announcer) {
	reading := voStillReading(a) // the Read All the key cuts off (vosection.go)
	cutOffVO(a, a.batchFrom, len(a.said))
	if a.vo == nil {
		a.vo = newVOState(a)
	}
	a.vo.reading, a.vo.cutReading = nil, reading
	// Only a new document starts the cursor over (attachAnnouncer,
	// voPageLoad): a same-page link or a pushState route keeps it, and a fragment moves it
	// to the element it names, as VoiceOver follows a link into the page.
	if cur := voCursorOf(a); a.page != nil && a.page.URL() != cur.url {
		url := a.page.URL()
		if frag, ok := fragmentMove(cur.url, url); ok {
			if id := fragmentTarget(a, frag); id != 0 {
				cur.focus = id
			}
		}
		cur.url = url
	}
	voSyncActivity(a) // the site's activity, should the page have navigated (voactivity.go)
}

// voKey handles VO key k with VoiceOver on and a's lock held, as
// voiceOverKey does once VoiceOver takes it, and reports what to say back.
// The help menus run their commands through it too. Multiple selection
// (vomultiselect.go) stops once the key took the cursor out of its list or
// table.
func voKey(a *announcer, k key) (bool, *string, error) {
	if a.page != nil {
		voCursorOf(a).keyTree = nil
	}
	focus0, item0 := 0, ""
	wasOpen := a.page != nil && a.vo != nil && a.vo.labelOpen
	if wasOpen {
		focus0, item0 = voCursorOf(a).focus, voCursorOf(a).item
	}
	ok, msg, err := voKeyCommand(a, k)
	if wasOpen && a.vo.labelOpen && (a.vo.menu != nil || a.vo.keyHelp || a.vo.findOpen) {
		a.vo.labelOpen = false // a menu, keyboard help or Find took the keys: the label field closes
	}
	if wasOpen && a.vo.labelOpen && (voCursorOf(a).focus != focus0 || voCursorOf(a).item != item0) {
		a.vo.labelOpen = false // the cursor left the item: the label field closes
	}
	if wasOpen && !a.vo.labelOpen && err == nil && msg != nil {
		s := *msg + " VoiceOver's custom label field closed, unsaved."
		msg = &s
	}
	if err == nil {
		if left := voMultiSelectLeft(a); left != "" && msg != nil {
			s := *msg + left
			msg = &s
		}
	}
	return ok, msg, err
}

// voQuickNavChecked is voQuickNavKey with the multiple selection check of
// voKey: Quick Nav moves the cursor through voCursorKey, not voKey.
func voQuickNavChecked(a *announcer, k key, chord string) (bool, *string, error) {
	return voQuickNavRun(a, func() (bool, *string, error) { return voQuickNavKey(a, k, chord) })
}

// voQuickNavRun runs Quick Nav command run with voQuickNavChecked's checks.
func voQuickNavRun(a *announcer, run func() (bool, *string, error)) (bool, *string, error) {
	if a.page != nil {
		voCursorOf(a).keyTree = nil
	}
	ok, msg, err := run()
	if err == nil && ok {
		if left := voMultiSelectLeft(a); left != "" && msg != nil {
			s := *msg + left
			msg = &s
		}
	}
	return ok, msg, err
}

// voKeyCommand does VO key k's command, for voKey.
func voKeyCommand(a *announcer, k key) (bool, *string, error) {
	k = voFnArrow(k) // VO-Fn-Left Arrow is VO-Home, and so on
	voCountRepeat(voCursorOf(a), k)
	if id := voGestureID(k); id != "vo+cmd+pagedown" && id != "vo+cmd+pageup" {
		voCursorOf(a).sentItem = "" // the next sentence key starts from the item's own sentence
	}
	// The cursor on a notification alert, outside the page, has its own
	// keys; a navigation key takes it back into the page (voalert.go).
	if voOnAlert(a) && !voGlobalKey(k) {
		return voAlertKey(a, k)
	}
	return voKeyRun(a, k)
}

// voKeyRun is voKeyCommand once the key's repeats are counted, the cursor
// in the page or Chrome's window.
func voKeyRun(a *announcer, k key) (bool, *string, error) {
	handled := func(msg string) (bool, *string, error) { return true, &msg, nil }
	// The cursor at the level of Chrome's window has its own keys; the
	// page's do nothing there (vowindow.go).
	if voAtWindow(a) && !voGlobalKey(k) {
		return voWindowKey(a, k)
	}
	if msg, ok, err := voReportKey(a, k); ok {
		return true, msg, err
	}
	if msg, ok := voHintKey(a, k); ok {
		return handled(msg)
	}
	plainVO := !k.shift && !k.ctrl && !k.alt && !k.meta && !k.cmd && !k.nvda
	shiftVO := k.shift && !k.ctrl && !k.alt && !k.meta && !k.cmd && !k.nvda
	base := strings.ToLower(k.base)
	switch {
	case plainVO && base == "u":
		buf, err := voBuf(a)
		if err != nil {
			return true, nil, err
		}
		lists := voRotor(a, buf)
		m := &voMenu{buf: buf, url: a.page.URL(), lists: lists, list: voRotorIndex(a, lists)}
		a.vo.menu = m
		voFilter(m)
		sayVO(a, voMenuSpeech(a, m)...)
		return handled(fmt.Sprintf("VoiceOver opened its rotor menus, on its %s list (%s): ArrowLeft / ArrowRight change list, ArrowUp / ArrowDown move through it, typing filters it, Enter or Space jumps to the item, Escape closes. Keys go to the rotor, not the page.", m.lists[m.list].name, voCount(m)))
	case plainVO && base == "i":
		buf, err := voBuf(a)
		if err != nil {
			return true, nil, err
		}
		m := &voMenu{chooser: true, buf: buf, url: a.page.URL(), lists: []voList{{name: "Item Chooser", items: voChooserItems(a, buf)}}}
		a.vo.menu = m
		voFilter(m)
		sayVO(a, "Item Chooser", voMenuItemSaid(a, m))
		return handled(fmt.Sprintf("VoiceOver opened its Item Chooser (%s, every item in the window, in order): ArrowUp / ArrowDown move through it, typing filters it, Enter or Space goes to the item, Escape closes. Keys go to it, not the page.", voCount(m)))
	case plainVO && base == "v":
		return handled(voOpenVerbosity(a))
	case shiftVO && base == "u":
		buf, err := voBuf(a)
		if err != nil {
			return true, nil, err
		}
		if u := voLinkURL(buf, voCursorNode(a, buf)); u != "" {
			sayVO(a, u)
			return handled("VoiceOver spoke the link's internet address.")
		}
		return handled("VoiceOver's cursor isn't on a link, so it has no internet address to speak: nothing was said.")
	case (k.cmd || k.meta) && !k.ctrl && !k.alt && !k.nvda && (base == "n" || base == "f"):
		if base == "n" {
			return voWebJump(a, preset.VoiceOverRotorWebSpots, "auto web spot", !k.shift)
		}
		return voWebJump(a, preset.VoiceOverRotorFrames, "frame", !k.shift)
	case (k.cmd || k.meta) && !k.shift && !k.ctrl && !k.alt && !k.nvda && voEquals(k):
		msg, err := voCursorKey(a, k)
		return true, msg, err
	case (k.cmd || k.meta) && !k.ctrl && !k.alt && !k.nvda && voBracket(k) != "":
		return voWebSpotKey(a, voBracket(k))
	case !k.cmd && !k.meta && !k.ctrl && !k.alt && !k.nvda && !k.fn && voBracket(k) != "":
		return voSpotKey(a, voBracket(k)) // hot spots, window spots (vohotspot.go)
	case !k.ctrl && !k.alt && !k.nvda && voIsHotSpotKey(k):
		d, shift, _ := voHotSpotDigit(k)
		return voHotSpotKey(a, d, shift, k.cmd || k.meta)
	case shiftVO && base == "x":
		return voOpenHotSpotChooser(a)
	case plainVO && !k.fn && base == "x":
		return voActivityKey(a) // the Activity Chooser, pressed twice the previous activity (voactivity.go)
	case shiftVO && !k.fn && base == "r":
		return voOpenRecognition(a) // the image recognition menu (vorecognition.go)
	case (k.cmd || k.meta) && !k.ctrl && !k.alt && !k.nvda && isLetterKey(k):
		if base == "y" { // a table's next / previous column (votable.go)
			msg, err := voCursorKey(a, k)
			return true, msg, err
		}
		if _, ok := voFindKeys[base]; !ok {
			return handled("VoiceOver has no find command on this letter: nothing happened, and the key reached neither NVDA nor the page.")
		}
		return voFind(a, base, !k.shift)
	case voSpeechArrow(k):
		return handled(voSpeechKey(a, k)) // the speech settings rotor (vospeech.go)
	case (k.cmd || k.meta) && !k.shift && !k.ctrl && !k.alt && !k.nvda:
		switch k.base {
		case "ArrowLeft", "ArrowRight":
			buf, err := voBuf(a)
			if err != nil {
				return true, nil, err
			}
			name := voTurnRotor(a, buf, k.base == "ArrowRight")
			return handled(fmt.Sprintf("VoiceOver's rotor is on %s: VO+Command+ArrowDown / ArrowUp move to the next / previous of them.", name))
		case "ArrowDown", "ArrowUp":
			buf, err := voBuf(a)
			if err != nil {
				return true, nil, err
			}
			res, err := voRotorStep(a, buf, k.base == "ArrowDown", false)
			if err == nil {
				res += " " + voHandled
			}
			return true, &res, err
		}
	case plainVO && base == "q":
		return handled(voToggleSingle(a))
	case shiftVO && base == "q":
		return handled(voToggleArrows(a))
	case shiftVO && base == "k":
		return handled(voToggleOptionKeys(a)) // vocommands.go
	case plainVO && base == "f":
		a.vo.findOpen, a.vo.findField, a.vo.findAt = true, "", -1
		a.vo.labelOpen = false // the label field is a modal sheet: one field at a time
		sayVO(a, "Find")
		return handled("VoiceOver opened its Find field: type the text and press Enter to find it from the VoiceOver cursor (Escape closes it); ArrowUp / ArrowDown (or VO+ArrowUp / ArrowDown) step through past searches, Command+Backspace deletes the one shown; VO+G / VO+Shift+G then find it again, forwards / backwards.")
	case (plainVO || shiftVO) && base == "g":
		if a.vo.find == "" {
			sayVO(a, voSoundNotFound)
			return handled("VoiceOver has searched for nothing yet (VO+F opens its Find field); the key reached neither NVDA nor the page.")
		}
		return voFindText(a, !k.shift)
	case shiftVO && base == "f":
		return voOpenFindCommands(a)
	case shiftVO && base == "s":
		return voStartScroll(a) // voscroll.go
	case plainVO && base == "k":
		a.vo.keyHelp = true
		sayVOOwn(a, voWords["keyHelpOn"])
		return handled("VoiceOver started keyboard help: from now on each key (a type action's characters too) says its name and, for a VO key, what its command does, without doing it; it reaches neither the page nor NVDA (NVDA+ keys stay NVDA's). Escape leaves keyboard help.")
	case plainVO && base == "h":
		return voOpenHelp(a)
	case plainVO && base == "n":
		return voOpenNotifications(a)
	case plainVO && (base == ";" || base == "semicolon"):
		a.vo.locked = !a.vo.locked
		if a.vo.locked {
			sayVOOwn(a, voWords["lockOn"])
			return handled("VoiceOver locked its VO modifier: every key (a type action's characters too; NVDA+ keys stay NVDA's) is now taken as VO and that key, reaching neither the page nor NVDA, until VO+Semicolon (or Semicolon alone) unlocks it.")
		}
		sayVOOwn(a, voWords["lockOff"])
		return handled("VoiceOver unlocked its VO modifier: keys reach the page and NVDA as before.")
	}
	if plainVO && (k.base == "ArrowUp" || k.base == "ArrowDown") && !k.fn && a.page != nil && a.voWeb.navigateBy != preset.VoiceOverNavigateGrouping {
		// Off a control VoiceOver interacts with and a table, these keys are
		// the rotor's in DOM order: one fetch of the page serves the check
		// and the step (voCursorKey would fetch its tree besides). Navigating
		// by grouping items, voCursorKey moves by the screen instead.
		if cur := voCursorOf(a); cur.control == "" && cur.table == "" {
			buf, err := voBuf(a)
			if err != nil {
				return true, nil, err
			}
			if !voInTable(buf, voCursorNode(a, buf)) {
				res, err := voRotorStep(a, buf, k.base == "ArrowDown", true)
				if err != nil {
					return true, nil, err
				}
				res += " " + voHandled
				return true, &res, nil
			}
		}
	}
	msg, err := voCursorKey(a, k)
	return true, msg, err
}

// voFnArrows are the keys Fn with an arrow is on every Mac keyboard
// (Apple's Mac keyboard shortcuts, support.apple.com/en-us/102650: Fn-Left
// Arrow Home, Fn-Right Arrow End, Fn-Up Arrow Page Up, Fn-Down Arrow Page
// Down).
var voFnArrows = map[string]string{"ArrowLeft": "Home", "ArrowRight": "End", "ArrowUp": "PageUp", "ArrowDown": "PageDown"}

// voFnArrow is key k with Fn and an arrow made the key they stand for, Fn
// dropped, as VoiceOver gets it. Apple's navigation commands (cpvokys04)
// give "VO-Fn-Left Arrow" for VO-Home, "VO-Shift-Fn-Right Arrow" for
// VO-Shift-End and "VO-Command-Fn-Left Arrow" for VO-Command-Home "on some
// keyboards"; Fn-Up / Fn-Down Arrow are Page Up / Page Down besides
// (VO-Shift-Fn-Down Arrow reads the next paragraph). Apple's text commands
// page (cpvokys06) lists the Fn forms of Home and End with Shift swapped
// (VO-Fn-Left Arrow for VO-Shift-Home); the physical keys and the
// navigation page agree with each other, so they are followed. Fn with any
// other key (a number key: VO-Fn-3 for VO-Fn-F3) is unchanged.
func voFnArrow(k key) key {
	if base, ok := voFnArrows[k.base]; ok && k.fn {
		k.base, k.fn = base, false
	}
	return k
}

// voInTable reports whether buffer node n is in a table, grid or tree grid
// (-1: none).
func voInTable(buf *vbuf, n int) bool {
	for ; n >= 0; n = buf.nodes[n].parent {
		if slices.Contains(tableRoles, buf.nodes[n].field.Role) {
			return true
		}
	}
	return false
}

// voMenuKey handles k while the rotor menus or Item Chooser are open.
func voMenuKey(a *announcer, k key) (string, error) {
	m := a.vo.menu
	if m.verbosity {
		return voVerbosityKey(a, k), nil
	}
	if m.headers != nil {
		return voHeaderMenuKey(a, k)
	}
	what := voMenuName(m)
	mods := k.ctrl || k.alt || k.meta || k.cmd || k.nvda || k.vo
	switch {
	case m.parent != nil && k.base == "ArrowLeft" && !mods && !k.shift:
		return voCloseSubmenu(a, m, what), nil
	case m.kind == voHelpMenu && voOnSoundsHelp(m) && (k.base == "Enter" || k.base == "Space" || k.base == "ArrowRight") && !mods && !k.shift:
		return voOpenSoundsHelp(a, m), nil
	case (k.base == "Escape" && !mods) || (k.fn && k.base == "Tab"):
		a.vo.menu = nil
		return what + " closed without moving.", nil
	case (k.base == "Enter" || k.base == "Space") && !mods && !k.shift:
		a.vo.menu = nil
		if m.sel < 0 {
			return what + " closed: it had no item to go to, so nothing moved.", nil
		}
		if m.kind != "" {
			return voRunMenuItem(a, m, what)
		}
		if m.system {
			return voSystemChooserKept(m, what), nil
		}
		if m.activities {
			return voChooseActivity(a, m, what), nil
		}
		if m.recognition {
			return voRunRecognition(a, m, what)
		}
		if m.actions != nil {
			i := m.shown[m.sel]
			if m.alert != nil {
				return voAlertPerform(a, m.alert, m.actions[i], what), nil
			}
			target := m.target
			if i < len(m.targets) && m.targets[i] != 0 {
				target = m.targets[i] // a custom action: its aria-actions target
			}
			do := voPerform
			if m.actions[i] == voCustomAction {
				do = voPerformCustom
			}
			if err := do(a, target, m.actions[i]); err != nil {
				return "", err
			}
			return fmt.Sprintf("%s closed and VoiceOver performed its %q action on the item (it says nothing itself: what the page does is heard as any change).", what, m.lists[m.list].items[i].text), nil
		}
		if err := voJump(a, m.buf, m.lists[m.list].items[m.shown[m.sel]]); err != nil {
			return "", err
		}
		return what + " closed and VoiceOver's cursor moved to the item (focus too, when it can take focus).", nil
	case m.activities && k.vo && strings.EqualFold(k.base, "x") && !k.shift && !k.ctrl && !k.alt && !k.meta && !k.cmd && !k.nvda && !k.fn:
		// VO-X-X: X again, VO still down, switches to the previous activity.
		a.vo.menu = nil
		return voPreviousActivity(a), nil
	case m.kind == voHelpMenu && k.vo && strings.EqualFold(k.base, "h") && !k.shift && !k.ctrl && !k.alt && !k.meta && !k.cmd && !k.nvda:
		// VO-H-H: H again, VO still down, opens the Commands menu.
		a.vo.menu = nil
		_, msg, err := voOpenCommands(a)
		if msg == nil {
			return "", err
		}
		return *msg, err
	case voRotorMenus(m) && k.vo && k.shift && !k.ctrl && !k.alt && !k.meta && !k.cmd && !k.nvda && (strings.EqualFold(k.base, "u") || strings.EqualFold(k.base, "h")):
		return voMenuItemSpeak(a, m, what, strings.EqualFold(k.base, "u")), nil
	case (k.base == "ArrowLeft" || k.base == "ArrowRight") && !mods && !k.shift && !m.chooser && m.actions == nil && len(m.lists) > 1:
		if k.base == "ArrowRight" {
			m.list = (m.list + 1) % len(m.lists)
		} else {
			m.list = (m.list - 1 + len(m.lists)) % len(m.lists)
		}
		if m.kind == "" {
			a.vo.rotor = m.lists[m.list].name
		}
		m.text, m.level = nil, 0
		voFilter(m)
		if m.kind == "" {
			sayVO(a, voMenuSpeech(a, m)...)
		} else {
			voSayMenu(a, m, m.lists[m.list].name, voMenuItemSaid(a, m))
		}
		return fmt.Sprintf("%s is on its %s list (%s).", what, m.lists[m.list].name, voCount(m)), nil
	case (k.base == "ArrowDown" || k.base == "ArrowUp") && !mods && !k.shift:
		step := 1
		if k.base == "ArrowUp" {
			step = -1
		}
		if m.sel < 0 || m.sel+step < 0 || m.sel+step >= len(m.shown) {
			return what + ": no item that way; the selection stayed and nothing was said.", nil
		}
		m.sel += step
		voSayMenu(a, m, voMenuItemSaid(a, m))
		return fmt.Sprintf("%s selected item %d of %d.", what, m.sel+1, len(m.shown)), nil
	case (k.base == "Backspace" || k.base == "Delete") && !mods:
		was := voSelectedItem(m)
		m.text, m.level = nil, 0
		voFilter(m)
		if voSelectedItem(m) != was {
			voSayMenu(a, m, voMenuItemSaid(a, m))
		}
		return fmt.Sprintf("%s shows all its items again (%s).", what, voCount(m)), nil
	case k.isChar() && !k.vo && !k.cmd:
		return voTypeRune(a, m, what, k.base), nil
	}
	return what + " is open: that key does nothing there, and it reached neither the page nor NVDA (Escape closes it).", nil
}

// voRotorMenus reports whether m is the rotor menus (VO+U), not the Item
// Chooser, an Actions menu or another of VoiceOver's menus.
func voRotorMenus(m *voMenu) bool {
	return m.kind == "" && !m.chooser && m.actions == nil && !m.verbosity && m.headers == nil &&
		!m.system && !m.activities && !m.recognition && m.buf != nil
}

// voLinkURL is the internet address of the link at buffer node n, or of its
// nearest link ancestor with one; "" for none.
func voLinkURL(buf *vbuf, n int) string {
	for ; n >= 0 && n < len(buf.nodes); n = buf.nodes[n].parent {
		if u := axFromNode(buf.nodes[n].ax).URL; buf.nodes[n].field.Role == "link" && u != "" {
			return u
		}
	}
	return ""
}

// voBackendHelpTag is the help tag of the element with backend node id
// backend, read as the cursor's VO+Shift+H reads it. It needs no
// accessibility tree: the help tag comes from the element alone.
func voBackendHelpTag(a *announcer, backend int) string {
	obj, err := resolveBackend(a.cdp, backend, voGroupName)
	if err != nil || obj == "" {
		return ""
	}
	defer a.cdp.Send("Runtime.releaseObjectGroup", map[string]any{"objectGroup": voGroupName}) //nolint:errcheck // best-effort cleanup
	fe, err := focusedOf(a.cdp, obj)
	if err != nil || fe == nil {
		return ""
	}
	return preset.VoiceOverHelpTag(fe)
}

// voMenuItemSpeak handles VO-Shift-U (url) and VO-Shift-H in the rotor
// menus m (named what): Apple's "Use the VoiceOver rotor on Mac"
// (mchlp2719) says "To hear an item's internet address, if applicable,
// press VO-Shift-U" and "To hear an item's help tag, if available, press
// VO-Shift-H". It speaks the selected item's link address or help tag; the
// selection and the menu stay.
func voMenuItemSpeak(a *announcer, m *voMenu, what string, url bool) string {
	if m.sel < 0 {
		return what + " has no item selected: VoiceOver said nothing, and the menu stays open."
	}
	it := m.lists[m.list].items[m.shown[m.sel]]
	if url {
		if u := voLinkURL(m.buf, it.node); u != "" {
			sayVO(a, u)
			return what + ": VoiceOver spoke the selected item's internet address; the menu stays open, its selection unchanged, and the key reached neither the page nor NVDA."
		}
		return what + ": the selected item isn't a link, so it has no internet address to speak: nothing was said, and the menu stays open."
	}
	var tag string
	if it.node >= 0 && it.node < len(m.buf.nodes) && m.buf.nodes[it.node].ax.BackendNodeID != 0 {
		tag = voBackendHelpTag(a, m.buf.nodes[it.node].ax.BackendNodeID)
	}
	if tag == "" {
		return what + ": the selected item has no help tag: VoiceOver said nothing, and the menu stays open."
	}
	sayVO(a, tag) // the page's own text, as voHintKey speaks it
	return what + ": VoiceOver read the selected item's help tag; the menu stays open, its selection unchanged, and the key reached neither the page nor NVDA."
}

// voMenuName names the open menu m in a result.
func voMenuName(m *voMenu) string {
	if name, ok := voMenuNames[m.kind]; ok {
		return name
	}
	switch {
	case m.verbosity:
		return voVerbosityName
	case m.headers != nil:
		return voHeaderMenuName
	case m.actions != nil:
		return "VoiceOver's Actions menu"
	case m.system:
		return "VoiceOver's " + m.lists[0].name
	case m.activities:
		return "VoiceOver's Activity Chooser"
	case m.recognition:
		return "VoiceOver's image recognition menu"
	case m.chooser && len(m.lists) == 1 && m.lists[0].name == voWords["hotSpotChooser"]:
		return "VoiceOver's Hot Spot Chooser"
	case m.chooser:
		return "VoiceOver's Item Chooser"
	}
	return "VoiceOver's rotor"
}

// voTypeRune adds the typed character ch to m's filter (a digit narrows
// Headings to that level) and says the selection if it moved.
func voTypeRune(a *announcer, m *voMenu, what, ch string) string {
	was := voSelectedItem(m)
	r, _ := utf8.DecodeRuneInString(ch)
	if !m.chooser && m.actions == nil && m.kind == "" && m.lists[m.list].name == "Headings" && r >= '1' && r <= '6' {
		m.level = int(r - '0')
	} else {
		m.text = append(m.text, unicode.ToLower(r))
	}
	voFilter(m)
	if m.sel < 0 {
		return what + ": no item matches what was typed (Backspace or Delete shows all items again); nothing was said."
	}
	if voSelectedItem(m) != was {
		voSayMenu(a, m, voMenuItemSaid(a, m)) // the selection moved
	}
	return fmt.Sprintf("%s narrowed its list to %s matching what was typed.", what, voCount(m))
}

// voTypeSpace types a space into the open menu's filter when text has
// already been typed, as VoiceOver's search field takes it (so "order
// history" filters rather than jumping at the space). It reports false
// when the space should be a key (nothing typed yet), which jumps.
func voTypeSpace(b *Browser) (*string, bool) {
	a := b.announcer
	if a == nil {
		return nil, false
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.vo == nil || a.vo.menu == nil || len(a.vo.menu.text) == 0 || a.page.URL() != a.vo.menu.url {
		return nil, false
	}
	m := a.vo.menu
	what := voMenuName(m)
	msg := voTypeRune(a, m, what, " ")
	return &msg, true
}

// voFilter shows the items of m's list that contain the typed letters,
// ignoring case, and are of the typed heading level, selecting the first.
func voFilter(m *voMenu) {
	text := string(m.text)
	m.shown, m.sel = nil, -1
	for i, it := range m.lists[m.list].items {
		name := it.name
		if name == "" {
			name = it.text
		}
		if text != "" && !strings.Contains(strings.ToLower(name), text) {
			continue
		}
		if m.level != 0 && it.level != m.level {
			continue
		}
		m.shown = append(m.shown, i)
	}
	if len(m.shown) > 0 {
		m.sel = 0
	}
}

// voSelected is m's selected item's text, "" for none.
func voSelected(m *voMenu) string {
	if m.sel < 0 {
		return ""
	}
	return m.lists[m.list].items[m.shown[m.sel]].text
}

// voRotorMenuSpeech is what VoiceOver says on opening its rotor menus or
// changing their list: "<Name> menu" then the selected item, or "No items
// in", "<Name> menu" for an empty list (The Gymnasium's VoiceOver
// transcript: "No items in, Articles menu.", "Links menu.").
func voRotorMenuSpeech(m *voMenu) []string {
	name := m.lists[m.list].name + " menu"
	if m.sel < 0 {
		return []string{"No items in", name}
	}
	return []string{name, voSelected(m)}
}

// voCount says how many items m shows.
func voCount(m *voMenu) string {
	if len(m.shown) == 1 {
		return "1 item"
	}
	return fmt.Sprintf("%d items", len(m.shown))
}

// voBuf builds the page's buffer as VoiceOver reads it: NVDA's settings and
// reading cursor play no part.
func voBuf(a *announcer) (*vbuf, error) {
	buf, err := buildVoVbuf(a.cdp, nil, contentLangsOf(a), browserSpellOn(a), voActiveModal(a))
	voAnnotateBuf(a, buf) // Chrome's unlabeled images (voimage.go)
	voLabelBuf(a, buf)    // VoiceOver's custom labels (volabel.go)
	return buf, err
}

// voFindBuf is the page as VoiceOver's find commands and Quick Nav walk it:
// NVDA's virtual buffer, built afresh under NVDA's default settings (with
// the text's formatting when format is set), so NVDA's own cursor and
// settings stay as they are.
func voFindBuf(a *announcer, format bool) (*vbuf, error) {
	if a.cdp == nil {
		return nil, fmt.Errorf("session: no page to read")
	}
	set := preset.NVDADefaults()
	if format {
		set.ReportFontName, set.ReportFontSize, set.ReportFontAttributes, set.ReportColor = true, true, true, true
	}
	buf, err := buildVoVbuf(a.cdp, &set, contentLangsOf(a), browserSpellOn(a), voActiveModal(a))
	voAnnotateBuf(a, buf) // Chrome's unlabeled images (voimage.go)
	voLabelBuf(a, buf)    // VoiceOver's custom labels (volabel.go)
	return buf, err
}

// voScope is the node of the active aria-modal dialog VoiceOver is
// confined to (buf's modal, from voActiveModal: Blink's rules, as for live
// regions, see livemodal.go), which Chromium on macOS prunes VoiceOver's
// tree to; -1 for none.
func voScope(buf *vbuf) int {
	return buf.modal - 1
}

// axBool is ax's boolean property name.
func axBool(ax cdpAXNode, name string) bool {
	for _, p := range ax.Properties {
		if p.Name == name {
			v, _ := p.Value.Value.(bool)
			return v
		}
	}
	return false
}

// voReaches reports whether VoiceOver reaches node n: not ignored, with
// content, and inside scope (-1: anywhere).
func voReaches(buf *vbuf, n, scope int) bool {
	if buf.nodes[n].ax.Ignored {
		return false
	}
	if !voOnLine(buf, n) {
		return false
	}
	return scope < 0 || buf.isInside(n, scope)
}

// voRotor gathers the rotor's lists, those its Web Rotor setting includes
// (voRotorEnabled) in its order, each even when the page has no element for
// it, their items in document order. Web Spots starts
// with the web spots the user created for the tab and URL, the sweet spot
// at the very top; Window Spots holds them among the auto web spots, in the
// page's order, as VO-] / VO-[ walk them (voWindowSpotItems).
func voRotor(a *announcer, buf *vbuf) []voList {
	var out []voList
	for _, name := range voRotorEnabled(a) {
		def, ok := voRotorLists[name]
		if !ok {
			continue
		}
		l := voRotorGather(a, buf, def)
		switch def.spots {
		case voSpotsFirst:
			l.items = voWebSpotsFirst(a, buf, l.items)
		case voSpotsInOrder:
			l.items = voWindowSpotItems(a, buf, l.items)
		}
		out = append(out, l)
	}
	return out
}

// voRotorItems are the items of the rotor's list name on the page, whether
// or not the rotor includes it: VO+Command+F's frames and VO+Command+N's auto
// web spots, which the Web Rotor setting doesn't change. The web spots the
// user created aren't among them (voRotor adds those).
func voRotorItems(a *announcer, buf *vbuf, name preset.VoiceOverRotorList) []voItem {
	return voRotorGather(a, buf, voRotorLists[name]).items
}

// voUserSpots are the backendDOMNodeIds of the web spots the user created
// in a's tab at its URL (without its fragment), in the order they were
// created, and the sweet spot's (0 for none).
func voUserSpots(a *announcer) (ids []int, sweet int) {
	if a.vo == nil || a.page == nil {
		return nil, 0
	}
	url, _, _ := strings.Cut(a.page.URL(), "#")
	if a.vo.spots != nil {
		ids = a.vo.spots[a.page][url]
	}
	if a.vo.sweet != nil {
		sweet = a.vo.sweet[a.page][url]
	}
	return ids, sweet
}

// voWebSpotsFirst is the rotor's Web Spots list: the web spots the user
// created VoiceOver reaches, the sweet spot first ("The sweet spot appears
// first in the list of web spots in the VoiceOver rotor") and the others in
// the page's order (voSpotItems), then the auto web spots not among them.
func voWebSpotsFirst(a *announcer, buf *vbuf, auto []voItem) []voItem {
	ids, sweet := voUserSpots(a)
	items := voSpotItems(a, buf, ids)
	if n, ok := buf.byBackend[sweet]; ok && sweet != 0 {
		if i := slices.IndexFunc(items, func(it voItem) bool { return it.node == n }); i > 0 {
			it := items[i]
			items = slices.Insert(slices.Delete(items, i, i+1), 0, it)
		}
	}
	for _, it := range auto {
		if !slices.ContainsFunc(items, func(x voItem) bool { return x.node == it.node }) {
			items = append(items, it)
		}
	}
	return items
}

// voWindowSpotItems are the window's spots, as VO-] / VO-[ walk them and the
// rotor's Window Spots list holds them: the web spots the user created and
// the auto web spots (auto: voRotorItems for Web Spots), each once, in the
// page's order.
func voWindowSpotItems(a *announcer, buf *vbuf, auto []voItem) []voItem {
	ids, _ := voUserSpots(a)
	ids = slices.Clone(ids)
	for _, it := range auto {
		ids = append(ids, buf.nodes[it.node].ax.BackendNodeID)
	}
	return voSpotItems(a, buf, ids)
}

// voRotorGather fills the rotor's list def from buf, in document order.
func voRotorGather(a *announcer, buf *vbuf, def voRotorList) voList {
	scope := voScope(buf)
	l := voList{name: string(def.name)}
	var all *voAllLines
	if def.text && def.lines {
		all = voFetchAllLines(a)
	}
	for _, n := range buf.order {
		if !voReaches(buf, n, scope) {
			continue
		}
		if def.text {
			if buf.nodes[n].internal == "StaticText" && voStop(buf, n) {
				t := voBufText(buf, n)
				if !def.lines {
					l.items = append(l.items, voItem{node: n, text: t, name: t})
					continue
				}
				for _, line := range voAllLinesFor(all, buf, n, t) {
					l.items = append(l.items, voItem{node: n, text: line, name: line})
				}
			}
			continue
		}
		if def.node != nil && def.item != nil {
			if def.node(buf, n) {
				l.items = append(l.items, def.item(a, buf, n))
			}
			continue
		}
		if !voRotorMatches(buf, n, def) {
			continue
		}
		f := buf.nodes[n].field
		it := voItem{node: n, text: preset.VoiceOverItemWith(a.lang, f, voOptions(a)), name: voName(f)}
		if f.Role == "heading" && f.Level != nil {
			it.level = *f.Level
		}
		l.items = append(l.items, it)
	}
	return l
}

// voRotorMatches reports whether buffer node n is an item of the rotor's
// list def by its test: node's, given the node, else match's.
func voRotorMatches(buf *vbuf, n int, def voRotorList) bool {
	if def.node != nil {
		return def.node(buf, n)
	}
	return def.match != nil && def.match(buf.nodes[n].field)
}

// voRotorIndex is the rotor's chosen list in lists (the first when it
// isn't there).
func voRotorIndex(a *announcer, lists []voList) int {
	for i, l := range lists {
		if l.name == a.vo.rotor {
			return i
		}
	}
	return 0
}

// voTurnRotor turns the rotor to the next (previous) of buf's lists, says
// its name, and returns it.
func voTurnRotor(a *announcer, buf *vbuf, forward bool) string {
	lists := voRotor(a, buf) // never empty: every included list stays, even with no items
	// Interacting with a text field, its text units come first
	// (voTextRotorUnits); their steps are voTextRotorStep's. A web list of
	// the same name (the Web Rotor's Lines) gives way to the field's unit,
	// as voRotorStep takes the unit, so the rotor names each list once.
	var units []voList
	for _, name := range voTextRotorNames(a) {
		units = append(units, voList{name: name})
		lists = slices.DeleteFunc(lists, func(l voList) bool { return l.name == name })
	}
	lists = append(units, lists...)
	i := voRotorIndex(a, lists)
	if len(units) > 0 && !slices.ContainsFunc(lists, func(l voList) bool { return l.name == a.vo.rotor }) {
		i = len(units) // no list chosen yet: the first web list, as without them
	}
	if forward {
		i = (i + 1) % len(lists)
	} else {
		i = (i - 1 + len(lists)) % len(lists)
	}
	a.vo.rotor = lists[i].name
	if a.vo.rotorClick {
		sayVO(a, voSoundRotor, lists[i].name)
	} else {
		sayVO(a, lists[i].name)
	}
	return lists[i].name
}

// voChooserItems are every item in the window, in order, as the Item
// Chooser lists them: each element read as one piece (a link, a heading, a
// form control, …) by its VoiceOverItem text, and each run of text by its
// text. A list marker goes with the text after it ("bullet Apples", "1.
// Wash"), as the VoiceOver cursor reads a list item (voListMarker,
// voGroupItemMarker); before an element (a link in a list item) it isn't
// listed, as the cursor doesn't say it there.
func voChooserItems(a *announcer, buf *vbuf) []voItem {
	scope := voScope(buf)
	var out []voItem
	seen := map[int]bool{}
	lastText := -1   // the text node the last item is (it may go on over lines)
	marker := ""     // the list marker the next run of text starts with
	markerItem := -1 // the list item that marker is in
	for _, l := range buf.lines {
		for _, s := range l.segs {
			if scope >= 0 && !buf.isInside(s.node, scope) {
				continue
			}
			if buf.nodes[s.node].internal == "ListMarker" {
				marker, lastText = voMarkerWord(strings.TrimSpace(s.text)), -1
				markerItem = -1
				for p := s.node; p >= 0; p = buf.nodes[p].parent {
					if buf.nodes[p].field.Role == "listitem" {
						markerItem = p
						break
					}
				}
				continue
			}
			if marker != "" && markerItem >= 0 && !buf.isInside(s.node, markerItem) {
				marker = "" // the list item had no text of its own
			}
			// The elements read as one piece the segment is in, outermost
			// first (a heading, then the link in it).
			var fields []int
			for p := s.node; p >= 0 && p != scope; p = buf.nodes[p].parent {
				// An <embed> or <object> is the buffer's marker, its name its
				// text: VoiceOver lists it as an item ("Player frame").
				if buf.nodes[p].cat == preset.BrowseSingleLine || p == s.node && voEmbedded(buf.nodes[p].internal) {
					fields = append([]int{p}, fields...)
				}
			}
			if len(fields) > 0 {
				lastText, marker = -1, ""
				for _, n := range fields {
					if seen[n] {
						continue
					}
					seen[n] = true
					f := buf.nodes[n].field
					it := voItem{node: n, text: preset.VoiceOverItemWith(a.lang, f, voOptions(a)), name: voName(f)}
					if f.Role == "heading" && f.Level != nil {
						it.level = *f.Level
					}
					if it.text != "" {
						out = append(out, it)
					}
				}
				continue
			}
			text := strings.TrimSpace(s.text)
			if text == "" {
				continue
			}
			if s.node == lastText && len(out) > 0 {
				out[len(out)-1].text += " " + text
				out[len(out)-1].name = out[len(out)-1].text
				continue
			}
			if marker != "" {
				text, marker = marker+" "+text, ""
			}
			out = append(out, voItem{node: s.node, text: text, name: text})
			lastText = s.node
		}
	}
	return out
}

// voCursorNode is the node VoiceOver's cursor is on in buf: where focus (or
// the rotor, a find command, a fragment) last took it, else its item, else
// the focused element; -1 for the top of the page.
func voCursorNode(a *announcer, buf *vbuf) int {
	cur := voCursorOf(a)
	for _, id := range []int{cur.focus, cur.backend, voFocusID(a)} {
		if id == 0 {
			continue
		}
		if n, ok := buf.byBackend[id]; ok {
			return n
		}
	}
	return -1
}

// voFocusID is the focused element's backendDOMNodeId, 0 for none.
func voFocusID(a *announcer) int {
	if fe := voFocused(a); fe != nil {
		return fe.NodeID
	}
	return 0
}

// voNext is the first of items in the page's order after VoiceOver's cursor
// (forward), or the last before it and not around it. items needn't be in
// the page's order (the rotor's Web Spots list starts with the user's).
func voNext(a *announcer, buf *vbuf, items []voItem, forward bool) (voItem, bool) {
	cur := voCursorNode(a, buf)
	pos := -1
	if cur >= 0 {
		pos = buf.orderOf[cur]
	}
	best, found := voItem{}, false
	for _, it := range items {
		o := buf.orderOf[it.node]
		if forward {
			if o > pos && (!found || o < buf.orderOf[best.node]) {
				best, found = it, true
			}
			continue
		}
		if o < pos && !buf.isInside(cur, it.node) && (!found || o > buf.orderOf[best.node]) {
			best, found = it, true
		}
	}
	return best, found
}

// voWebJump moves VoiceOver's cursor to the next (previous) item of the
// rotor's list (what names its items; whether or not the rotor includes it)
// from the cursor, as a rotor jump does:
// VO-Command-N / Shift-N the auto web spots (Web Spots), VO-Command-F /
// Shift-F the frames (Frames). With none that way VoiceOver plays a sound
// (voSoundNotFound).
func voWebJump(a *announcer, list preset.VoiceOverRotorList, what string, forward bool) (bool, *string, error) {
	handled := func(msg string) (bool, *string, error) { return true, &msg, nil }
	buf, err := voBuf(a)
	if err != nil {
		return true, nil, err
	}
	items := voRotorItems(a, buf, list)
	dir := map[bool]string{true: "next", false: "previous"}[forward]
	it, ok := voNext(a, buf, items, forward)
	if !ok {
		sayVO(a, voSoundNotFound)
		return handled(fmt.Sprintf("VoiceOver found no %s %s from its cursor (%s): its cursor stayed, and the key reached neither NVDA nor the page.", dir, what, voSoundPhrase(a, "it plays a sound and says nothing", "it says nothing")))
	}
	if err := voJump(a, buf, it); err != nil {
		return true, nil, err
	}
	return handled(fmt.Sprintf("VoiceOver moved its cursor to the %s %s; the key reached neither NVDA nor the page.", dir, what))
}

// voBracket is what web spot key k is: "]" / "[" (VO-Command-] / [) move to
// the next / previous web spot, "}" / "{" (VO-Command-Shift-} / {) set /
// remove one; "" for any other key. Shift with ] or [ (Playwright's
// BracketRight / BracketLeft too) is } or {.
func voBracket(k key) string {
	switch k.base {
	case "]", "BracketRight":
		if k.shift {
			return "}"
		}
		return "]"
	case "[", "BracketLeft":
		if k.shift {
			return "{"
		}
		return "["
	case "}", "{":
		return k.base
	}
	return ""
}

// voWebSpotSpeech is what VoiceOver says as it sets (set) or removes a web
// spot. Apple doesn't document it: low confidence, worded as Apple names the
// commands ("Create a web spot", "Remove a web spot").
func voWebSpotSpeech(set bool) string {
	if set {
		return "Web spot created"
	}
	return "Web spot removed"
}

// voWebSpotKey handles web spot key which (voBracket): "}" sets a web spot
// on the item in VoiceOver's cursor, and pressed again right after
// (VO-Command-}-}, counted as VO-W-W is) makes it the sweet spot, one per
// tab and URL, first in the rotor's Web Spots list; "{" removes it (and
// its sweet spot), "]" / "[" move the cursor to the next / previous web
// spot, as a rotor jump does. Web spots are kept per tab and URL (without
// its fragment), for the session.
func voWebSpotKey(a *announcer, which string) (bool, *string, error) {
	handled := func(msg string) (bool, *string, error) { return true, &msg, nil }
	buf, err := voBuf(a)
	if err != nil {
		return true, nil, err
	}
	url, _, _ := strings.Cut(a.page.URL(), "#")
	if a.vo.spots == nil {
		a.vo.spots = map[any]map[string][]int{}
	}
	if a.vo.spots[a.page] == nil {
		a.vo.spots[a.page] = map[string][]int{}
	}
	spots := a.vo.spots[a.page][url]
	if which == "}" || which == "{" {
		n := voCursorNode(a, buf)
		if n < 0 || buf.nodes[n].ax.BackendNodeID == 0 {
			return handled("VoiceOver's cursor isn't on an item: no web spot was " + map[bool]string{true: "set", false: "removed"}[which == "}"] + ", nothing was said, and the key reached neither NVDA nor the page.")
		}
		id := buf.nodes[n].ax.BackendNodeID
		has := slices.Contains(spots, id)
		if which == "{" {
			if !has {
				return handled("The item in VoiceOver's cursor has no web spot: nothing was removed, nothing was said, and the key reached neither NVDA nor the page.")
			}
			a.vo.spots[a.page][url] = slices.DeleteFunc(spots, func(s int) bool { return s == id })
			if a.vo.sweet != nil && a.vo.sweet[a.page][url] == id {
				delete(a.vo.sweet[a.page], url)
				voSetSweetKey(a, url, "")
			}
			sayVO(a, voWebSpotSpeech(false))
			return handled("VoiceOver removed the web spot on the item in its cursor; the key reached neither NVDA nor the page.")
		}
		if !has {
			a.vo.spots[a.page][url] = append(spots, id)
		}
		if voCursorOf(a).repeats >= 1 { // VO-Command-}-}: the sweet spot, which later presses keep
			if a.vo.sweet == nil {
				a.vo.sweet = map[any]map[string]int{}
			}
			if a.vo.sweet[a.page] == nil {
				a.vo.sweet[a.page] = map[string]int{}
			}
			a.vo.sweet[a.page][url] = id
			voSetSweetKey(a, url, voSpotKeyOf(a, buf, n))
			sayVOOwn(a, voWords["sweetSpotSet"])
			return handled("VoiceOver made the web spot on the item in its cursor this page's sweet spot (in place of any other): it leads the rotor's Web Spots list (VO+U), and VoiceOver's cursor starts there when the page loads again. The key reached neither NVDA nor the page.")
		}
		sayVO(a, voWebSpotSpeech(true))
		return handled("VoiceOver set a web spot on the item in its cursor (VO+Command+] / VO+Command+[ move between this page's web spots; VO+Command+Shift+} again at once makes it the sweet spot, first in the rotor's Web Spots list); the key reached neither NVDA nor the page.")
	}
	items := voSpotItems(a, buf, spots)
	forward := which == "]"
	dir := map[bool]string{true: "next", false: "previous"}[forward]
	it, ok := voNext(a, buf, items, forward)
	if !ok {
		sayVO(a, voSoundNotFound)
		if len(items) == 0 {
			return handled("This page has no web spots (VO+Command+Shift+} sets one on the item in VoiceOver's cursor): " + voSoundPhrase(a, "VoiceOver plays a sound and says nothing", "VoiceOver says nothing") + ", its cursor stayed.")
		}
		return handled(fmt.Sprintf("VoiceOver found no %s web spot from its cursor (%s): its cursor stayed, and the key reached neither NVDA nor the page.", dir, voSoundPhrase(a, "it plays a sound and says nothing", "it says nothing")))
	}
	if err := voJump(a, buf, it); err != nil {
		return true, nil, err
	}
	return handled(fmt.Sprintf("VoiceOver moved its cursor to the %s web spot; the key reached neither NVDA nor the page.", dir))
}

// voJump moves VoiceOver's cursor to it, and focus too when it can take
// focus: focus moving speaks it, as any focus change; otherwise VoiceOver
// says its text and scrolls it into view (voScrollToBufNode). The cursor is
// on the item from the next key.
func voJump(a *announcer, buf *vbuf, it voItem) error {
	id := buf.nodes[it.node].ax.BackendNodeID
	if id != 0 && isFocusable(buf, it.node) && voFocusID(a) != id && voTracking(a) {
		if err := cdpSend(a.cdp, "DOM.focus", map[string]any{"backendNodeId": id}, &struct{}{}); err != nil {
			return fmt.Errorf("VoiceOver couldn't focus the item: %w", err)
		}
		was := a.voByCursor
		a.voByCursor = true // spoken as the cursor reads it (voCursorFocus)
		processLocked(a)    // its focus event speaks it
		a.voByCursor = was
	} else {
		sayVO(a, voItemSaid(a, it))
		if internal := buf.nodes[it.node].internal; internal != "StaticText" {
			fe := objectElement(buf, it.node)
			if internal == "Iframe" || voEmbedded(internal) {
				// A frame (VO-Command-F): its hint is a frame's, an
				// <iframe>'s a group's ("You are currently on a frame, …").
				fe.ChromeRole = internal
			}
			noteItemHint(a, voLandedGroup(a, id, voInBuffer(buf, it.node, fe)))
		}
		voScrollToBufNode(a, buf, it.node) // focus scrolls the item it moves to
	}
	if id != 0 {
		voCursorOf(a).focus = id
	}
	return nil
}

// typeThroughVoiceOver types text into VoiceOver's open rotor or Item
// Chooser key by key, each character filtering it (a newline is Return),
// and returns the text left when it closed ("" for none) and what to
// report back.
func typeThroughVoiceOver(b *Browser, text string) (string, *string, error) {
	var last *string
	for i, r := range text {
		if !voMenuOpen(b) {
			return text[i:], last, nil
		}
		ch := string(r)
		switch r {
		case '\n':
			ch = "Enter"
		case ' ':
			ch = "Space"
			if res, ok := voTypeSpace(b); ok {
				last = res
				continue
			}
		}
		_, result, err := voiceOverKey(b, ch)
		if err != nil {
			return "", nil, err
		}
		last = result
		processAnnouncements(b.announcer)
	}
	return "", last, nil
}

// voSelectedItem is m's selected item (an index into its list's items), -1
// for none.
func voSelectedItem(m *voMenu) int {
	if m.sel < 0 {
		return -1
	}
	return m.shown[m.sel]
}

// voName is the name typing filters f's item by: its name, else its text.
func voName(f preset.BrowseField) string {
	if f.Name != "" {
		return f.Name
	}
	return f.Content
}

// voTakesTyping reports whether a type action's characters go to VoiceOver
// key by key: its Find field or custom label field is open, or single-key
// Quick Nav is on outside a text field, or Braille Keyboard Input is on
// (vobraille.go: its dot keys and Space, one at a time, but in Chrome's
// address bar or find bar; NVDA's mode not taking the keys itself for
// either), whatever NVDA's mode for the others;
// NVDA's own windows have the keys before them.
func voTakesTyping(b *Browser) bool {
	a := b.announcer
	if a == nil {
		return false
	}
	a.mu.Lock()
	wants := voOwnKeys(a.vo) || a.vo != nil && a.vo.single && !nvdaModeTakesKeys(a.nvda) ||
		a.vo != nil && a.vo.braille && !nvdaModeTakesKeys(a.nvda) && !chromeFieldFocused(a.nvda)
	busy := nvdaWindowHasKeys(a.nvda)
	a.mu.Unlock()
	if !wants || busy {
		return false
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	processLocked(a)
	if nvdaWindowHasKeys(a.nvda) {
		return false
	}
	return voOwnKeys(a.vo) || a.vo.single && !nvdaModeTakesKeys(a.nvda) && !voTypesInField(a) && !voPageTakesChars(a) ||
		a.vo.braille && !nvdaModeTakesKeys(a.nvda) && !chromeFieldFocused(a.nvda)
}

// inTextField reports whether focus is in a field that takes typed text.
func inTextField(a *announcer) bool {
	if chromeFieldFocused(a.nvda) {
		return true // Chrome's address bar or find bar (omnibox.go)
	}
	fe := voFocused(a)
	return fe != nil && fe.Editable
}

// typeThroughVoiceOverKeys types text key by key while VoiceOver takes
// typed characters (voTakesTyping): each goes to VoiceOver first, and what
// it doesn't take reaches the page.
func typeThroughVoiceOverKeys(b *Browser, text string) (*string, error) {
	kept := 0
	lastBraille := "" // what the last braille key did (vobraille.go)
	for i, r := range text {
		if !voTakesTyping(b) {
			if kept > 0 {
				msg := voKeptResult(kept) + lastBraille
				_, err := typeThroughRest(b, text[i:])
				return &msg, err
			}
			return typeThroughRest(b, text[i:])
		}
		ch := string(r)
		if r == '\n' {
			ch = "Enter"
		}
		handled, result, err := voiceOverKey(b, ch)
		if err != nil {
			return nil, err
		}
		if handled && result != nil && strings.HasPrefix(*result, "Braille keyboard input, ") {
			lastBraille = " The last braille key: " + *result
		}
		if handled {
			kept++
		} else if err := typeInField(b, string(r)); err != nil {
			return nil, err
		}
		processAnnouncements(b.announcer)
	}
	if kept == 0 {
		return nil, nil
	}
	msg := voKeptResult(kept) + lastBraille
	return &msg, nil
}

// typeThroughRest types what VoiceOver no longer takes, as a type action
// does.
func typeThroughRest(b *Browser, text string) (*string, error) {
	if !nvdaTakesKeys(b) {
		return nil, typeInField(b, text)
	}
	return typeThroughNVDA(b, text)
}

func voKeptResult(kept int) string {
	return fmt.Sprintf("VoiceOver took %d of the typed characters as its own keys (single-key Quick Nav, Braille Keyboard Input, its Find or custom label field, keyboard help, the VO lock or scrolling): they didn't reach the page.", kept)
}

// voQuickNavKey is a key that isn't a VO key, with Quick Nav on (or
// ArrowLeft and ArrowRight together, which toggle Quick Nav as "Left and
// right arrow keys" has it: voLeftRight).
func voQuickNavKey(a *announcer, k key, chord string) (bool, *string, error) {
	if chord == "Left+Right" {
		if ok, msg := voLeftRight(a); ok {
			return true, &msg, nil
		}
		if !a.vo.arrows {
			return false, nil, nil // "do nothing": the two arrows reach the page
		}
	}
	if voOnAlert(a) && (a.vo.arrows && (chord != "" || voQuickNavArrow(k)) || a.vo.single && k.isChar() && !voTypesInField(a)) {
		voLeaveAlert(a) // Quick Nav navigates from where the cursor was in the page (voalert.go)
	}
	if voAtWindow(a) {
		return voWindowQuickNav(a, k, chord)
	}
	if a.vo.arrows && chord == "" && voShiftArrow(k) && (k.base == "ArrowDown" || k.base == "ArrowUp") {
		// Shift-Down / Shift-Up select / deselect the item read, with the
		// rotor on a text unit of the text field VoiceOver interacts with
		// (vocontrol.go); else they reach the page as before.
		if msg, ok := voTextRotorPick(a, k.base == "ArrowDown"); ok {
			return true, &msg, nil
		}
	}
	if a.vo.arrows && (chord != "" || voQuickNavArrow(k)) {
		return voArrowKey(a, k, chord)
	}
	if a.vo.single && k.isChar() && !voTypesInField(a) {
		return voSingleKey(a, k)
	}
	return false, nil, nil
}

// voQuickNavArrow reports whether k is a single arrow key arrow-key Quick
// Nav takes: a plain arrow, or Shift+Left / Shift+Right.
func voQuickNavArrow(k key) bool {
	shiftArrow := k.shift && !k.ctrl && !k.alt && !k.meta && !k.cmd && !k.fn && !k.nvda && !k.vo && (k.base == "ArrowLeft" || k.base == "ArrowRight")
	return shiftArrow || k.plain() && slices.Contains([]string{"ArrowLeft", "ArrowRight", "ArrowUp", "ArrowDown"}, k.base)
}

// voArrowsOnInfo is what arrow-key Quick Nav, turned on, does.
const voArrowsOnInfo = "Unless NVDA's browse mode takes them, the arrow keys are VoiceOver's and don't reach the page (Left / Right move the VoiceOver cursor, into groups as it comes to them, Shift+Left / Shift+Right over them, Left+Up / Right+Up turn the rotor, Up / Down move by it, Up+Down presses the item, Right+Down / Left+Down start / stop interacting). Unless VoiceOver always allows keyboard commands to navigate websites, a single arrow still reaches the page in a widget that handles it (a list box, grid, tree grid, tree, menu, menu bar, tab list, radio group, slider, spin button, combo box or role=\"application\")."

// voToggleArrows toggles arrow-key Quick Nav (VO-Shift-Q, or ArrowLeft and
// ArrowRight together: voLeftRight).
func voToggleArrows(a *announcer) string {
	a.vo.arrows = !a.vo.arrows
	voSayQuickNavToggle(a, "Quick Nav", a.vo.arrows)
	if a.vo.arrows {
		return "VoiceOver turned arrow-key Quick Nav on: " + strings.ToLower(voArrowsOnInfo[:1]) + voArrowsOnInfo[1:]
	}
	return "VoiceOver turned arrow-key Quick Nav off: the arrow keys reach the page again."
}

// voSingleOnInfo is what single-key Quick Nav, turned on, does, as "Always
// allow typing in text fields" has it (voquicknav.go).
func voSingleOnInfo(a *announcer) string {
	keys := " (b next button, h heading, 1-6 heading level, l link, w landmark, r text field, c form control, i image, s static text, …; with Shift, the previous one)"
	where := "letters outside text fields are VoiceOver's" + keys
	if voQuickNavOf(a).typingOff {
		where = "letters" + keys + " are VoiceOver's, in a text field too unless VoiceOver is interacting with it (VO+Shift+ArrowDown; typing isn't always allowed in text fields here)"
	}
	return "Unless NVDA's browse mode takes them, " + where + " and don't reach the page; in a role=\"application\" they still do, unless VoiceOver always allows keyboard commands to navigate websites."
}

// voToggleSingle toggles single-key Quick Nav (VO-Q, or ArrowLeft and
// ArrowRight together: voLeftRight).
func voToggleSingle(a *announcer) string {
	a.vo.single = !a.vo.single
	voSayQuickNavToggle(a, "Single-Key Quick Nav", a.vo.single)
	if a.vo.single {
		info := voSingleOnInfo(a)
		return "VoiceOver turned single-key Quick Nav on: " + strings.ToLower(info[:1]) + info[1:]
	}
	return "VoiceOver turned single-key Quick Nav off: letters reach the page again."
}

// voArrowKey is an arrow key, or two together, with arrow-key Quick Nav on:
// Left / Right (Shift+Left / Shift+Right: VO-Shift-Left / VO-Shift-Right,
// over groups), Right+Down / Left+Down and Up+Down are the VoiceOver cursor's
// VO-Left / VO-Right, VO-Shift-Down / VO-Shift-Up and VO-Space (Apple's
// Quick Nav commands); Left+Up / Right+Up turn the rotor, and Up / Down move
// by it.
func voArrowKey(a *announcer, k key, chord string) (bool, *string, error) {
	handled := func(msg string) (bool, *string, error) { return true, &msg, nil }
	cursorKey := func(ck key) (bool, *string, error) {
		msg, err := voCursorKey(a, ck)
		return true, msg, err
	}
	switch chord {
	case "Down+Up":
		return cursorKey(key{base: "Space", vo: true})
	case "Down+Right":
		return cursorKey(key{base: "ArrowDown", shift: true, vo: true})
	case "Down+Left":
		return cursorKey(key{base: "ArrowUp", shift: true, vo: true})
	case "Left+Up", "Right+Up":
		buf, err := voFindBuf(a, false)
		if err != nil {
			return true, nil, err
		}
		name := voTurnRotor(a, buf, chord == "Right+Up")
		return handled(fmt.Sprintf("VoiceOver's rotor is on %s: Up / Down move to the previous / next one.", name))
	case "":
	default:
		return handled("VoiceOver does nothing with these arrows together.")
	}
	switch k.base {
	case "ArrowLeft", "ArrowRight":
		return cursorKey(key{base: k.base, shift: k.shift, vo: true}) // Shift: VO-Shift-Left / Right
	}
	// Up / Down move by the rotor, as VO-Command-ArrowDown / ArrowUp do.
	buf, err := voFindBuf(a, false)
	if err != nil {
		return true, nil, err
	}
	res, err := voRotorStep(a, buf, k.base == "ArrowDown", true)
	return true, &res, err
}

// voRotorStep moves VoiceOver's cursor to the next (down) or previous item of
// the rotor's current list, as VO-Command-ArrowDown / ArrowUp, Quick Nav's
// Up / Down and VO-ArrowDown / ArrowUp do, and reports what it did. With no
// item that way the cursor stays; on Headings with the cursor on no heading
// VoiceOver says "Heading not found" (voSayNone), else notFound has it play
// its not-found sound (VO-Command-ArrowDown / ArrowUp stay silent: Apple
// documents neither).
func voRotorStep(a *announcer, buf *vbuf, down, notFound bool) (string, error) {
	if res, ok := voTextRotorStep(a, down); ok {
		return res, nil // a text unit of the text field VoiceOver interacts with
	}
	dir := map[bool]string{true: "next", false: "previous"}[down]
	lists := voRotor(a, buf) // never empty: every included list stays, even with no items
	l := lists[voRotorIndex(a, lists)]
	it, ok := voNext(a, buf, l.items, down)
	if !ok {
		// Headings says "Heading not found" with the cursor on no heading,
		// as VO-Command-H does (voFindNone), by analogy: Mozilla bug
		// 1790435 quotes no words for the rotor (lower confidence).
		if l.name == string(preset.VoiceOverRotorHeadings) && voOnItem(buf, voCursorNode(a, buf), func(n int) bool { return voRotorHeading(buf.nodes[n].field) }) < 0 {
			return fmt.Sprintf("Its rotor is on %s. %s", l.name, voSayNone(a, down, "heading")), nil
		}
		if notFound {
			sayVO(a, voSoundNotFound)
			return fmt.Sprintf("VoiceOver found no %s item in that direction (its rotor is on %s): its cursor stayed, and it played its not-found sound.", dir, l.name), nil
		}
		return fmt.Sprintf("VoiceOver found no %s item in that direction (its rotor is on %s): its cursor stayed, and nothing was said.", dir, l.name), nil
	}
	if err := voJump(a, buf, it); err != nil {
		return "", err
	}
	return fmt.Sprintf("VoiceOver moved its cursor to the %s item of its %s list.", dir, l.name), nil
}

// voSingleKeyDef is one of single-key Quick Nav's own letters: what it finds,
// and its match: a find command's (find, a voFindKeys letter), a rotor list's
// (list) or else match.
type voSingleKeyDef struct {
	what  string
	find  string
	list  preset.VoiceOverRotorList
	match func(preset.BrowseField) bool
}

// voSingleKeys are single-key Quick Nav's own letters (Shift: the previous
// one), the one place to correct them; the heading levels 1-6 (Shift: ! @ #
// $ % ^) are handled beside them, and every other letter is the VO-Command
// find command's (voFindKeys: H, L, T, X, G, J, V, P, E, Q, D, U, K, O).
// Apple publishes only B / Shift-B, next / previous button
// (https://support.apple.com/guide/voiceover/vo27943/mac); the rest are
// VoiceOver Utility's Quick Nav Commander defaults, which Apple doesn't print.
// W, landmark: the W3C APG's landmarks AT page ("W (Quick Nav): Go to next
// landmark"), medium confidence. R text field, C form control, I image and S
// static text: a community table (blindcarefoundation.org), low to medium
// confidence. M, item of the same type: that table and the California
// Department of Education's Quick Nav page
// (https://srt.csb-cde.ca.gov/voiceover/mac/mac-12.0-quicknav.html), medium
// confidence; it matches as the find command VO-Command-S does ("the same
// kind"; S is static text here), and VO-Command-M stays heading of the same
// level. Each but B and M matches with the rotor's list test of that name
// (voRotorGather); B matches as the rotor's Buttons list does, Chrome's
// NSAccessibilityButtonSearchKey (AccessibilityButtonPredicate: buttons, pop-up
// and toggle buttons, which carry role "button" here, and switches).
var voSingleKeys = map[string]voSingleKeyDef{
	"b": {what: "button", match: roleIn("button", "switch")},
	"w": {what: "landmark", list: preset.VoiceOverRotorLandmarks},
	"r": {what: "text field", list: preset.VoiceOverRotorTextFields},
	"c": {what: "form control", list: preset.VoiceOverRotorFormControls},
	"i": {what: "image", list: preset.VoiceOverRotorImages},
	"s": {what: "static text", list: preset.VoiceOverRotorStaticText},
	"m": {what: "item of the same type", find: "s"},
}

// voSingleKey is a character key with single-key Quick Nav on.
func voSingleKey(a *announcer, k key) (bool, *string, error) {
	handled := func(msg string) (bool, *string, error) { return true, &msg, nil }
	base, forward := k.base, !k.shift
	if i := strings.Index("!@#$%^", base); i >= 0 {
		base, forward = string(rune('1'+i)), false
	}
	name := strings.ToLower(base)
	// VoiceOver's heading levels stay 1-6; NVDA's headingLevel goes to 9.
	// Finding none they keep the not-found sound: Apple's words for a level
	// ("Heading not found" is H's, voFindNone) aren't known.
	if l := headingLevel(name); l > 0 && l <= 6 {
		buf, err := voFindBuf(a, false)
		if err != nil {
			return true, nil, err
		}
		return voJumpWith(a, buf, voCursorNode(a, buf), forward, func(n int) bool {
			f := buf.nodes[n].field
			return voStop(buf, n) && f.Role == "heading" && f.Level != nil && *f.Level == l
		})
	}
	if def, ok := voSingleKeys[name]; ok && def.find != "" {
		return voFind(a, def.find, forward)
	} else if ok {
		buf, err := voFindBuf(a, false)
		if err != nil {
			return true, nil, err
		}
		match := func(n int) bool { return voStop(buf, n) && def.match(buf.nodes[n].field) }
		if l, ok := voRotorLists[def.list]; ok {
			// The rotor's own test (voRotorGather), so each letter finds
			// what its list lists.
			scope := voScope(buf)
			match = func(n int) bool {
				if !voReaches(buf, n, scope) {
					return false
				}
				if l.text {
					return buf.nodes[n].internal == "StaticText" && voStop(buf, n)
				}
				return voRotorMatches(buf, n, l)
			}
		}
		ok, msg, err := voJumpWith(a, buf, voCursorNode(a, buf), forward, match)
		voNotFoundMsg(a, msg, forward, def.what)
		return ok, msg, err
	}
	if _, ok := voFindKeys[name]; ok {
		return voFind(a, name, forward)
	}
	return handled("Not a single-key Quick Nav key: VoiceOver kept it from the page, and nothing happened.")
}

// voFindHistoryMax is how many past searches VoiceOver's Find field keeps
// (Apple gives no number: low confidence, NVDA's findHistoryMax).
const voFindHistoryMax = 20

// voAddFindHistory is history (most recent first) with text searched now:
// first, an earlier entry of the same text (any case, as the search) dropped,
// at most voFindHistoryMax kept.
func voAddFindHistory(history []string, text string) []string {
	out := []string{text}
	for _, h := range history {
		if !strings.EqualFold(h, text) && len(out) < voFindHistoryMax {
			out = append(out, h)
		}
	}
	return out
}

// voFindHistoryStep is the entry of history (most recent first) the Find
// field shows after ArrowUp (older: an older search) or ArrowDown from entry
// at (-1: the field's own text, before the most recent), and false past
// either end, where the field keeps at.
func voFindHistoryStep(history []string, at int, older bool) (int, bool) {
	next := at - 1
	if older {
		next = at + 1
	}
	if next < 0 || next >= len(history) {
		return at, false
	}
	return next, true
}

// voDeleteFindHistory is history without entry at (history itself for no
// such entry).
func voDeleteFindHistory(history []string, at int) []string {
	if at < 0 || at >= len(history) {
		return history
	}
	return slices.Delete(slices.Clone(history), at, at+1)
}

// voFindFieldKey is a key typed into VoiceOver's open Find field, a native
// macOS text field: typing and deleting are echoed as in any text field
// (voiceOverEdit, at the session's typing and deleting settings), and
// ArrowUp / ArrowDown (and VO-Up / Down Arrow), Return and Command-Delete
// review, repeat and delete past searches, as Apple has them. Nothing reaches
// the page or NVDA.
func voFindFieldKey(a *announcer, k key) (bool, *string, error) {
	handled := func(msg string) (bool, *string, error) { return true, &msg, nil }
	// edit sets the field's text, the caret at its end, echoing the change.
	edit := func(text string) (bool, *string, error) {
		old := a.vo.findField
		a.vo.findField, a.vo.findAt = text, -1
		n, m := utf8.RuneCountInString(old), utf8.RuneCountInString(text)
		sayVoiceOver(a, voiceOverEdit(voSpeechOf(a),
			fieldCaret{Text: old, Start: n, End: n}, fieldCaret{Text: text, Start: m, End: m})...)
		return handled("VoiceOver's Find field: " + text)
	}
	commandOnly := (k.meta || k.cmd) && !k.shift && !k.ctrl && !k.alt && !k.nvda && !k.vo && !k.fn
	plain := k.plain() && !k.cmd && !k.fn
	switch {
	case plain && k.base == "Escape":
		a.vo.findOpen = false
		return handled("VoiceOver closed its Find field.")
	case plain && (k.base == "Enter" || k.base == "Return"):
		a.vo.findOpen = false
		if a.vo.findField == "" {
			return handled("VoiceOver closed its Find field: there was nothing to find.")
		}
		a.vo.find = a.vo.findField
		a.vo.findHistory = voAddFindHistory(a.vo.findHistory, a.vo.find)
		return voFindText(a, true)
	case (plain && (k.base == "ArrowUp" || k.base == "ArrowDown")) || voFindHistoryArrow(k):
		at, ok := voFindHistoryStep(a.vo.findHistory, a.vo.findAt, k.base == "ArrowUp")
		if !ok {
			sayVO(a, voSoundBoundary)
			return handled("VoiceOver's Find field has no more past searches that way: it keeps " + strconv.Quote(a.vo.findField) + ".")
		}
		a.vo.findAt, a.vo.findField = at, a.vo.findHistory[at]
		sayVO(a, a.vo.findField)
		return handled(fmt.Sprintf("VoiceOver's Find field shows past search %d of %d: %q (Return finds it, Command+Backspace deletes it).", at+1, len(a.vo.findHistory), a.vo.findField))
	case commandOnly && k.base == "Backspace":
		if a.vo.findAt < 0 {
			if a.vo.findField != "" {
				// Typed text: Command-Delete deletes to the start of the line.
				return edit("")
			}
			return handled("VoiceOver's Find field shows no past search to delete (ArrowUp / ArrowDown or VO+ArrowUp / ArrowDown step through them): nothing happened.")
		}
		gone := a.vo.findHistory[a.vo.findAt]
		// The field is left empty, as when it opened: ArrowUp shows the most
		// recent search again (Apple doesn't say: low confidence).
		a.vo.findHistory = voDeleteFindHistory(a.vo.findHistory, a.vo.findAt)
		// The text leaves the field as typed text does: echoed as a deletion.
		edit("")
		return handled(fmt.Sprintf("VoiceOver deleted the past search %q; its Find field is empty.", gone))
	case plain && k.base == "Backspace":
		r := []rune(a.vo.findField)
		if len(r) == 0 {
			return handled("VoiceOver's Find field is empty: nothing happened.")
		}
		return edit(string(r[:len(r)-1]))
	case plain && k.base == "Space":
		return edit(a.vo.findField + " ")
	case k.isChar() && !k.cmd && !k.fn:
		r := k.base
		if k.shift {
			r = strings.ToUpper(r)
		}
		return edit(a.vo.findField + r)
	}
	return handled("VoiceOver's Find field has the keys (Enter finds, Escape closes it, ArrowUp / ArrowDown or VO+ArrowUp / ArrowDown step through past searches): nothing happened.")
}

// voFindHistoryArrow reports whether k is VO-Up Arrow or VO-Down Arrow, which
// in the open Find field cycle through past searches as the plain arrows do
// (Apple's navigation commands, cpvokys04: "While finding text, cycle
// through search item history"). Other VO keys keep their own commands.
func voFindHistoryArrow(k key) bool {
	return k.vo && !k.shift && !k.ctrl && !k.alt && !k.meta && !k.nvda && !k.cmd && !k.fn &&
		(k.base == "ArrowUp" || k.base == "ArrowDown")
}

// voFindText finds VoiceOver's searched text from its cursor, forwards or
// backwards: the next item (not a container) whose text has it, any case.
func voFindText(a *announcer, forward bool) (bool, *string, error) {
	buf, err := voFindBuf(a, false)
	if err != nil {
		return true, nil, err
	}
	want := strings.ToLower(a.vo.find)
	ok, msg, err := voJumpWith(a, buf, voCursorNode(a, buf), forward, func(n int) bool {
		if !voStop(buf, n) || buf.nodes[n].cat == preset.BrowseContainer {
			return false
		}
		return voFindMatches(buf, n, want)
	})
	if msg != nil && voIsNotFound(*msg) {
		*msg = fmt.Sprintf("VoiceOver found no more %q from its cursor.", a.vo.find)
	}
	return ok, msg, err
}

// voFindMatches is whether node n holds want (lowercased) for VoiceOver's
// Find field: its text (voNodeText), its description or its control's
// value (GetValueForControl: a range's aria-valuetext, else its number; a
// colour well's percentages), any case. Chrome answers VoiceOver's AXSearchText so
// (OneShotAccessibilityTreeSearch::Matches in Chromium's
// one_shot_accessibility_tree_search.cc tests each of GetNodeStrings: the
// name, the description and GetValueForControl when not empty).
func voFindMatches(buf *vbuf, n int, want string) bool {
	f := buf.nodes[n].field
	for _, s := range []string{voNodeText(buf, n), f.Description, preset.BrowseControlValue(f)} {
		if s != "" && strings.Contains(strings.ToLower(s), want) {
			return true
		}
	}
	return false
}

// voFindKey is a find command: what it finds, and whether it needs the
// text's formatting.
type voFindKey struct {
	what   string
	format bool
}

// voFindKeys are VoiceOver's find commands, VO-Command with the letter
// (Shift: the previous one), as Apple lists them.
var voFindKeys = map[string]voFindKey{
	"x": {"list", false}, "t": {"table", false}, "j": {"control", false}, "g": {"graphic", false},
	"h": {"heading", false}, "m": {"heading of the same level", false}, "l": {"link", false},
	"v": {"visited link", false}, "p": {"plain text", false}, "e": {"misspelled word", false},
	"q": {"blockquote", false}, "w": {"blockquote of the same level", false},
	"d": {"different item", false}, "s": {"item of the same type", false},
	"b": {"bold text", false}, "i": {"italic text", false}, "u": {"underlined text", false},
	"c": {"style change", false}, "k": {"colour change", false}, "o": {"font change", false},
}

// voFind runs find command name from the VoiceOver cursor.
func voFind(a *announcer, name string, forward bool) (bool, *string, error) {
	buf, err := voFindBuf(a, voFindKeys[name].format)
	if err != nil {
		return true, nil, err
	}
	cur := voCursorNode(a, buf)
	f := func(n int) preset.BrowseField { return buf.nodes[n].field }
	role := func(roles ...string) func(int) bool {
		return func(n int) bool { return voStop(buf, n) && slices.Contains(roles, f(n).Role) }
	}
	text := func(n int) bool { return voStop(buf, n) && buf.nodes[n].internal == "StaticText" }
	var match func(int) bool
	switch name {
	case "x":
		// Chrome's NSAccessibilityListSearchKey, AccessibilityListPredicate:
		// IsList, as the rotor's Lists list (a <dl>, a list box too), reached
		// as the rotor reaches it.
		scope := voScope(buf)
		match = func(n int) bool { return voReaches(buf, n, scope) && voIsList(f(n)) }
	case "t":
		match = role("table", "grid", "treegrid")
	case "j":
		match = func(n int) bool {
			return voReaches(buf, n, -1) && voFormControlNode(buf, n)
		}
	case "g":
		// Chrome's NSAccessibilityGraphicSearchKey, AccessibilityGraphicPredicate:
		// IsImageOrVideo, as the rotor's Images list (a named <video> and
		// <canvas> too), reached as the rotor reaches it. As before, G
		// doesn't stop on a graphic inside a link (voInSingleLine).
		scope := voScope(buf)
		match = func(n int) bool {
			return voReaches(buf, n, scope) && voGraphic(f(n)) && !voInSingleLine(buf, n)
		}
	case "h":
		match = func(n int) bool { return voReaches(buf, n, -1) && voRotorHeading(f(n)) }
	case "l":
		match = func(n int) bool { return voReaches(buf, n, -1) && voIsLink(f(n)) }
	case "v":
		match = func(n int) bool { return role("link")(n) && f(n).Visited }
	case "q", "w":
		// Chrome answers VoiceOver's NSAccessibilityBlockquoteSameLevelSearchKey
		// with the plain AccessibilityBlockquotePredicate ("TODO(dmazzoni):
		// implement the "same level" part."), so W finds any blockquote, at any
		// depth and from anywhere, as Q does (medium-high confidence).
		match = role("blockquote")
	case "p", "c", "k", "o":
		// Chrome has no predicate for NSAccessibilityPlainTextSearchKey,
		// StyleChangeSearchKey, FontColorChangeSearchKey or FontChangeSearchKey
		// (PredicateForSearchKey: nullptr, "TODO(dmazzoni): implement this."),
		// and a search with no predicate matches every node that isn't
		// invisible or ignored (OneShotAccessibilityTreeSearch::Matches): the
		// next item of any kind, as VoiceOver's cursor stops on it.
		// Medium-low confidence that VoiceOver passes that answer through.
		match = func(n int) bool { return voStop(buf, n) }
	case "e":
		match = func(n int) bool {
			return text(n) && len(voSpellingRuns(buf.nodes[n].marks)) > 0
		}
	case "m":
		h := voAncestor(buf, cur, "heading")
		if h < 0 || f(h).Level == nil {
			break
		}
		level := *f(h).Level
		match = func(n int) bool { return role("heading")(n) && f(n).Level != nil && *f(n).Level == level }
	case "d", "s":
		if cur < 0 || !voStop(buf, cur) {
			break
		}
		kind := voKind(buf, cur)
		match = func(n int) bool { return voStop(buf, n) && (voKind(buf, n) == kind) == (name == "s") }
	case "b", "i", "u":
		// Chrome's AccessibilityTextStyleBoldPredicate (Italic, Underline):
		// node->HasTextStyle(kBold), each item with the style, an element
		// (a bold-by-default <h2>) or text, whatever the text before it.
		els := elementStylesOf(a.cdp)
		match = func(n int) bool { return voHasTextStyle(buf, els, n, name) }
	}
	if match == nil {
		sayVO(a, voSoundNotFound)
		msg := fmt.Sprintf("VoiceOver found no %s: its cursor isn't on one to match.", voFindKeys[name].what)
		return true, &msg, nil
	}
	if last := voOnLast(buf, cur, forward && voFindLast[name], match); last >= 0 {
		what := voFindKeys[name].what
		voSayLast(a, buf, last, what)
		msg := fmt.Sprintf("VoiceOver found no next %s: its cursor is on the last one, so it said %q and read that %s again; the cursor and focus stayed, and the key reached neither NVDA nor the page.", what, fmt.Sprintf(voWords["findLast"], what), what)
		return true, &msg, nil
	}
	if voFindNone[name] && voNextMatch(buf, cur, forward, match) < 0 && voOnItem(buf, cur, match) < 0 {
		msg := voSayNone(a, forward, voFindKeys[name].what) + " The key reached neither NVDA nor the page."
		return true, &msg, nil
	}
	ok, msg, err := voJumpWith(a, buf, cur, forward, match)
	voNotFoundMsg(a, msg, forward, voFindKeys[name].what)
	return ok, msg, err
}

// voFindLast are the find commands that, with VoiceOver's cursor on the last
// item they find, say "Last" and the kind ("Last link") and read that item
// again in place of the not-found sound (voSayLast). Recorded with real
// VoiceOver on macOS 26.7.3 with Chrome 158 and Safari 26.6.2 for
// VO-Command-L on a page's last link ("Last link", then the link) and
// VO-Command-H on its last heading ("Last heading", "heading level 1", then its name); the
// other kinds, searching backwards past the first item, and the cursor past
// the last item, weren't recorded, and keep the sound. Single-key Quick Nav's
// H and L are these commands (voSingleKeys).
var voFindLast = map[string]bool{"l": true, "h": true}

// voOnLast is the item match takes that the VoiceOver cursor's node cur is
// (or is in, the nearest), when searching forward finds none after it; -1
// otherwise (searching backward, the cursor on no such item, or a further
// one there).
func voOnLast(buf *vbuf, cur int, forward bool, match func(int) bool) int {
	if !forward || cur < 0 || voNextMatch(buf, cur, forward, match) >= 0 {
		return -1
	}
	return voOnItem(buf, cur, match)
}

// voOnItem is the item match takes that the VoiceOver cursor's node cur is
// (or is in, the nearest), -1 for none.
func voOnItem(buf *vbuf, cur int, match func(int) bool) int {
	for n := cur; n >= 0; n = buf.nodes[n].parent {
		if match(n) {
			return n
		}
	}
	return -1
}

// voFindNone are the find commands that, finding nothing with VoiceOver's
// cursor on no item they find, say what they find and "not found" ("Heading
// not found", voWords["findNone"]) in place of the not-found sound
// (voSayNone). Mozilla bug 1790435 (macOS 13) quotes VoiceOver's heading
// search saying "Heading not found" when the cursor isn't on a heading, for
// VO-Command-H (Quick Nav's H is that command): medium confidence. The
// rotor's Headings list follows by analogy, as the bug quotes no words for
// the rotor: lower confidence. With
// the cursor on a heading it says "Last heading" forward (voFindLast) and
// plays the sound backward (not recorded). Other kinds ("Link not found")
// would only be an analogy, so they keep the sound; so do the heading levels
// (Quick Nav's 1-6) and heading of the same level, whose words are unknown.
// Single-key Quick Nav's H is VO-Command-H (voSingleKey), and the rotor's
// Headings list does the same (voRotorStep).
var voFindNone = map[string]bool{"h": true}

// voSayNone says that VoiceOver found no what ("Heading not found",
// voFindNone) as its own words: speech, so said with "Mute sound effects" on
// too, left alone by the punctuation level and repeated by VO-Z. The cursor
// and focus stay. It returns the action's result.
func voSayNone(a *announcer, forward bool, what string) string {
	words := voNoneWords(what)
	sayVOOwn(a, words)
	dir := map[bool]string{true: "next", false: "previous"}[forward]
	return fmt.Sprintf("VoiceOver found no %s %s and its cursor isn't on one, so it said %q in place of its not-found sound; the cursor and focus stayed.", dir, what, words)
}

// voNoneWords is what VoiceOver says finding no what: "Heading not found".
func voNoneWords(what string) string {
	if what != "" {
		what = strings.ToUpper(what[:1]) + what[1:]
	}
	return fmt.Sprintf(voWords["findNone"], what)
}

// voSayLast is what VoiceOver says for a find command for what with its
// cursor on n, the last such item (voFindLast): "Last link", then n as its
// cursor reads it ("Read more", "link"); a heading its role words first
// ("heading level 1", "Welcome": HeadingRoleFirst). The cursor and focus stay.
func voSayLast(a *announcer, buf *vbuf, n int, what string) {
	sayVOOwn(a, fmt.Sprintf(voWords["findLast"], what))
	o := voOptions(a)
	o.Cursor = true
	o.HeadingRoleFirst = true
	sayVO(a, voPageItems(a, buf, n, preset.AnnounceWith(objectElement(buf, n), nil, a.lang, o)...)...)
}

// voNotFoundMsg words a jump's not-found result for what, in place.
func voNotFoundMsg(a *announcer, msg *string, forward bool, what string) {
	if msg == nil || !voIsNotFound(*msg) {
		return
	}
	dir := "next"
	if !forward {
		dir = "previous"
	}
	*msg = fmt.Sprintf("VoiceOver found no %s %s (%s).", dir, what, voSoundPhrase(a, "it plays a sound and says nothing", "it says nothing"))
}

const (
	// voNotFound is voJumpWith's result when nothing matched.
	voNotFound = "VoiceOver found nothing more (it plays a sound and says nothing)."
	// voNotFoundMuted is the same result with "Mute sound effects" on.
	voNotFoundMuted = "VoiceOver found nothing more (it says nothing)."
)

// voIsNotFound reports whether s is voJumpWith's not-found result, muted or not.
func voIsNotFound(s string) bool { return s == voNotFound || s == voNotFoundMuted }

// voJumpWith moves the VoiceOver cursor from cur to the next (previous) node
// match takes and says it, or records voSoundNotFound.
func voJumpWith(a *announcer, buf *vbuf, cur int, forward bool, match func(int) bool) (bool, *string, error) {
	found := voNextMatch(buf, cur, forward, match)
	if found < 0 {
		sayVO(a, voSoundNotFound)
		msg := voSoundPhrase(a, voNotFound, voNotFoundMuted)
		return true, &msg, nil
	}
	voMoveTo(a, buf, found)
	msg := "VoiceOver moved its cursor; the key reached neither NVDA nor the page."
	return true, &msg, nil
}

// voNextMatch is the next (previous) node match takes after (before) the
// VoiceOver cursor's node cur (-1 when the cursor is on none) in buf's
// reading order, or -1 when there is none.
// Backwards, a node cur is inside isn't one.
func voNextMatch(buf *vbuf, cur int, forward bool, match func(int) bool) int {
	curOrder := -1
	if cur >= 0 {
		if o, ok := buf.orderOf[cur]; ok {
			curOrder = o
		}
	}
	if forward {
		for p := curOrder + 1; p < len(buf.order); p++ {
			if n := buf.order[p]; match(n) {
				return n
			}
		}
		return -1
	}
	if curOrder < 0 {
		curOrder = len(buf.order)
	}
	for p := curOrder - 1; p >= 0; p-- {
		if n := buf.order[p]; match(n) && !(cur >= 0 && buf.isInside(cur, n)) {
			return n
		}
	}
	return -1
}

// voMoveTo puts the VoiceOver cursor on n, focusing it when it is focusable
// (keyboard focus follows the VoiceOver cursor, the focus change saying it
// for both readers, as the cursor reads it: voCursorFocus), else saying it
// as VoiceOver words an item (preset.Announce) and scrolling it into view
// (voScrollToBufNode).
func voMoveTo(a *announcer, buf *vbuf, n int) {
	id := buf.nodes[n].ax.BackendNodeID
	moved := false
	if id != 0 && isFocusable(buf, n) && voTracking(a) {
		moved, _ = voCursorFocus(a, id) // best effort: the cursor moves either way
	}
	switch {
	case moved:
	case buf.nodes[n].internal == "StaticText":
		sayVO(a, voPageItems(a, buf, n, voBufText(buf, n))...)
	default:
		fe := objectElement(buf, n)
		spoken := voCursorAnnounce(a, fe, nil)
		if len(spoken) == 0 {
			// A node with no wording of its own (a canvas with fallback
			// content) is read as its text, as VO+ArrowRight does.
			if t := voNodeText(buf, n); t != "" {
				spoken = []string{t}
			}
		}
		sayVO(a, voPageItems(a, buf, n, spoken...)...)
		noteItemHint(a, voLandedGroup(a, id, voInBuffer(buf, n, fe)))
	}
	if !moved {
		voScrollToBufNode(a, buf, n) // focus scrolled a focused item already
	}
	if id != 0 {
		voCursorOf(a).focus = id
	}
}

// voStop reports whether node n is an item the VoiceOver cursor stops on: a
// field (link, heading, button, form field, graphic, list, table, landmark,
// …) or plain text, not inside a field read as one piece.
func voStop(buf *vbuf, n int) bool {
	vn := buf.nodes[n]
	if vn.ax.Ignored || vn.ax.BackendNodeID == 0 {
		return false
	}
	if !voOnLine(buf, n) {
		return false
	}
	if s := voScope(buf); s >= 0 && !buf.isInside(n, s) {
		return false // pruned: outside the active aria-modal dialog (livemodal.go)
	}
	if voInSingleLine(buf, n) {
		return false
	}
	if vn.internal == "StaticText" {
		return voBufText(buf, n) != ""
	}
	if vn.field.ChromeRole == voSvgRole {
		// An <svg> root, layout to NVDA, is an image to VoiceOver (voIsImage).
		return true
	}
	switch vn.cat {
	case preset.BrowseSingleLine, preset.BrowseContainer, preset.BrowseMarker:
		return true
	}
	return false
}

// voInSingleLine reports whether node n is inside a field read as one piece
// (a link, a button: preset.BrowseSingleLine).
func voInSingleLine(buf *vbuf, n int) bool {
	for p := buf.nodes[n].parent; p >= 0; p = buf.nodes[p].parent {
		if buf.nodes[p].cat == preset.BrowseSingleLine {
			return true
		}
	}
	return false
}

// voOnLine reports whether buffer node n is on one of the buffer's lines. A
// text node of no-break spaces alone (voNbspRun) puts no text on a line,
// but is a stop where its parent is ("space", NHS.UK Frontend issue #2270;
// medium-low confidence): the rotor's Static Text list has it.
func voOnLine(buf *vbuf, n int) bool {
	if _, ok := buf.lineOf[n]; ok {
		return true
	}
	vn := buf.nodes[n]
	if vn.internal != "StaticText" || vn.ax.Name == nil || !voNbspRun(vn.ax.Name.Value) || vn.parent < 0 {
		return false
	}
	_, ok := buf.lineOf[vn.parent]
	return ok
}

// voBufText is buffer node n's text as the VoiceOver cursor says it
// (voNodeText), a text node of no-break spaces alone "space" (voSpaceText).
func voBufText(buf *vbuf, n int) string {
	if vn := buf.nodes[n]; vn.internal == "StaticText" && vn.ax.Name != nil && voNbspRun(vn.ax.Name.Value) {
		return voSpaceText(vn.ax.Name.Value)
	}
	return voNodeText(buf, n)
}

// voNodeText is buffer node n's text: a text node's own, else its content.
func voNodeText(buf *vbuf, n int) string {
	vn := buf.nodes[n]
	if vn.internal == "StaticText" {
		if vn.ax.Name == nil {
			return ""
		}
		return strings.Join(strings.Fields(vn.ax.Name.Value), " ")
	}
	if t := vn.field.Name; t != "" {
		return t
	}
	return vn.field.Content
}

// voKind is the kind of item n is, for "different item" / "item of the
// same type": its role, "text" for plain text.
func voKind(buf *vbuf, n int) string {
	if buf.nodes[n].internal == "StaticText" {
		return "text"
	}
	return buf.nodes[n].field.Role
}

// voAncestor is n, or its nearest ancestor, with role; -1 for none.
func voAncestor(buf *vbuf, n int, role string) int {
	for ; n >= 0; n = buf.nodes[n].parent {
		if buf.nodes[n].field.Role == role {
			return n
		}
	}
	return -1
}

// voHasTextStyle reports whether node n is an item the VoiceOver cursor stops
// on (voStop, an element or text) whose own text style has what find command
// name finds (b bold, i italic, u underline), as Chrome's text style
// predicates match (AccessibilityTextStyleBoldPredicate and the others in
// Chromium's one_shot_accessibility_tree_search.cc: node->HasTextStyle,
// which Blink sets on every node whose computed style has it, whatever the
// text before it). The style, an element's or a text node's (its parent's, as
// in Blink), is from els, by backendDOMNodeId (elementStylesOf).
func voHasTextStyle(buf *vbuf, els map[int]preset.TextFormat, n int, name string) bool {
	if !voStop(buf, n) {
		return false
	}
	f, ok := els[buf.nodes[n].ax.BackendNodeID]
	if !ok {
		return false
	}
	switch name {
	case "b":
		return f.Bold
	case "i":
		return f.Italic
	case "u":
		return f.Underline
	}
	return false
}

// fragmentMove is the fragment ("main" in "…/#main") url names when it is
// the page before (was) with another, non-empty fragment: a same-page link
// followed, or the page's script setting location.hash. It reports false
// for anything else, the first URL seen included.
func fragmentMove(was, url string) (string, bool) {
	wasBase, wasFrag, _ := strings.Cut(was, "#")
	base, frag, _ := strings.Cut(url, "#")
	if was == "" || base != wasBase || frag == "" || frag == wasFrag {
		return "", false
	}
	if f, err := neturl.PathUnescape(frag); err == nil {
		frag = f
	}
	return frag, true
}

// fragmentGroup is the CDP object group of fragmentTarget's element
// reference.
const fragmentGroup = "aclio-fragment"

// fragmentTarget is the backendDOMNodeId of the element fragment frag
// names (its id, else an <a name>), where VoiceOver's cursor goes as it
// follows a link into the page, and NVDA's as Chromium scrolls to it (see
// scrollanchor.go); 0 when there is none.
func fragmentTarget(a *announcer, frag string) int {
	arg, _ := json.Marshal(frag)
	var res struct {
		Result struct {
			ObjectID string `json:"objectId"`
		} `json:"result"`
	}
	if err := cdpSend(a.cdp, "Runtime.evaluate", map[string]any{
		"expression":  "(f => document.getElementById(f) || document.getElementsByName(f)[0] || null)(" + string(arg) + ")",
		"objectGroup": fragmentGroup,
	}, &res); err != nil || res.Result.ObjectID == "" {
		return 0
	}
	defer a.cdp.Send("Runtime.releaseObjectGroup", map[string]any{"objectGroup": fragmentGroup}) //nolint:errcheck // best-effort cleanup
	var desc struct {
		Node struct {
			BackendNodeID int `json:"backendNodeId"`
		} `json:"node"`
	}
	if cdpSend(a.cdp, "DOM.describeNode", map[string]any{"objectId": res.Result.ObjectID}, &desc) != nil {
		return 0
	}
	return desc.Node.BackendNodeID
}

// isLetterKey reports whether k's key is a letter.
func isLetterKey(k key) bool {
	r, _ := utf8.DecodeRuneInString(k.base)
	return utf8.RuneCountInString(k.base) == 1 && (r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z')
}

// voNode is a node of the accessibility tree, as the VoiceOver cursor reads
// it.
type voNode struct {
	id        string // the accessibility node id
	backend   int    // backendDOMNodeId, 0 for none
	role      string // the ARIA role, or Chromium's internal one
	name      string
	focusable bool
	selected  bool // Chromium's selected state (an option, a row, …)
	// selectable is set when Chromium exposes a selected state at all (true or
	// false): the item can be selected, unlike a plain list item or cell.
	selectable bool
	ignored    bool
	parent     int // -1 for the root
	children   []int
	// hasFigcaption is set for a figure with a <figcaption> among its
	// children (voFigcaption).
	hasFigcaption bool
	// nameFrom is where its name comes from (cdpNameFrom: "aria-label",
	// "aria-labelledby", …): a labelled <optgroup> (voLabelledOptGroup).
	nameFrom string
	// descFrom is "title" when it has a description (an abbr title,
	// voHeardWords), else "".
	descFrom string
	// image is Chrome's image annotation status for an image without usable
	// alt text, or a link holding only one (voimage.go); an eligible one's
	// name has Chrome's prompt.
	image preset.VoiceOverImageAnnotation
	// level is Chromium's hierarchical level (aria-level, or as Chromium
	// works it out for a tree item), 0 for none: an outline row's, for
	// VO-Command-Backslash (voOutlineParent).
	level int
	// url is Blink's kUrl for it (CDP's url property): an <img>'s source,
	// whose tail VoiceOver reads for it when it has no name
	// (voImageURLName); a link's destination.
	url string
}

type voKindOf int

const (
	voSkip        voKindOf = iota // nothing to read
	voTransparent                 // its contents are read in its place
	voText                        // static text
	voLeaf                        // an element read as one item
	voGroup                       // an element with items of its own, entered by interacting
)

// voTree is the accessibility tree of a tab's page, for the VoiceOver
// cursor.
type voTree struct {
	nodes     []voNode
	byID      map[string]int
	byBackend map[int]int
	root      int
	kinds     map[int]voKindOf
	itemsOf   map[int][]int
	// locale is the locale VoiceOver speaks the tree's words in (voRunWord;
	// nil for English).
	locale *voiceoverlocale.Locale
	// noLinkWord is set when VoiceOver says no "link" before a link's text
	// (its Links verbosity isn't Speak; see voverbosity.go).
	noLinkWord bool
	// linkTone is set when VoiceOver plays a tone in place of "link" (its
	// Links verbosity is Play Tone): voLinkTone stands for it in the text.
	linkTone bool
	// linkPitch is set when VoiceOver says a link's text at a changed pitch
	// in place of "link" (its Links verbosity is Change Pitch): the pitch
	// marker voLinkPitch stands for it in the text.
	linkPitch bool
	// misspelled are the spelling error runs over each static text's text
	// (collapsed), by node, and misspelledMark what VoiceOver says before a
	// misspelled word, when it says anything (votext.go).
	misspelled     map[int][]markRun
	misspelledMark string
	// images is VoiceOver's Navigate Images setting ("" for With
	// Descriptions; see voweb.go and voImageSkipped).
	images preset.VoiceOverNavigateImages
	// grouping is set when VoiceOver navigates webpages by grouping items
	// (its Navigate webpages by setting; see voweb.go and
	// voGroupingNode), groupingOf voGroupingNode's answers.
	grouping   bool
	groupingOf map[int]bool
	// flatGroups is set when VoiceOver's Grouping behavior isn't Standard:
	// its cursor stops on no group but a table (voFlatGroup, vonav.go).
	flatGroups bool
	// langs are the languages of the nodes VoiceOver read the text of, by
	// backendDOMNodeId, found as it reads them (voTreeLang, volanguage.go).
	langs map[int]string
}

// voGroupRoles are the roles VoiceOver reads as a group: an item of its own
// that VO-Right then goes into (on a web page VoiceOver interacts with it
// automatically), VO-Shift-Right steps over and VO-Shift-Down interacts with.
// They are preset's, where the nearest one an item is in is the container
// its hint names.
var voGroupRoles = preset.VoiceOverGroupRoles

// voLeafRoles are the roles VoiceOver reads as one item.
var voLeafRoles = map[string]bool{
	"heading": true, "link": true, "button": true, "image": true, "img": true, voSvgRole: true, "graphics-symbol": true, "textbox": true,
	"searchbox": true, "combobox": true, "checkbox": true, "radio": true, "switch": true,
	"slider": true, "spinbutton": true, "listitem": true, "cell": true, "gridcell": true,
	"columnheader": true, "rowheader": true, "option": true, "menuitem": true,
	"menuitemcheckbox": true, "menuitemradio": true, "tab": true, "treeitem": true,
	"progressbar": true, "meter": true, "separator": true, "math": true, "term": true,
	"definition": true, "DisclosureTriangle": true, "ColorWell": true, "Date": true,
	"DateTime": true, "InputTime": true, "PopUpButton": true,
	// An <embed> and an <object>: a "frame" (TetraLogical, Chrome 139,
	// macOS 15.5), one item with nothing the tree has inside (voTreeKindOf).
	"EmbeddedObject": true, "PluginObject": true,
}

// voControlRoles are the roles whose name isn't their text: a leaf without
// a name of another role is named by its text (a list item, a cell).
var voControlRoles = map[string]bool{
	"textbox": true, "searchbox": true, "combobox": true, "slider": true, "spinbutton": true,
	"progressbar": true, "meter": true, "image": true, "img": true, voSvgRole: true, "graphics-symbol": true,
	"separator": true,
}

// voSvgRole is Chromium's internal role for an <svg> root, which CDP gives
// as it is for one with accessible children (a <text>, an <a>): Blink
// exposes a childless one as an image ("An SVG with no accessible children
// should be exposed as an image", ax_object.cc). Chromium's macOS mapping
// (ax_platform_node_cocoa.mm, nativeRoleFromAXRole:) hands kSvgRoot to
// VoiceOver as NSAccessibilityImageRole, as it does kImage, so VoiceOver
// takes it for an image (voIsImage). NVDA's code doesn't use it.
const voSvgRole = "SvgRoot"

// voIsImage reports whether role is one VoiceOver gets as an image
// (NSAccessibilityImageRole): an <img> or role="img", an <svg> root
// (voSvgRole), or role="graphics-symbol", the one WAI-ARIA Graphics role
// Chromium's macOS mapping hands VoiceOver as NSAccessibilityImageRole
// (nativeRoleFromAXRole:) and counts as an image (IsImage,
// ax_role_properties.cc). It keeps its own role word, "graphics symbol"
// (preset's roleWords). Medium confidence, from the source: no recording.
func voIsImage(role string) bool {
	return role == "image" || role == "img" || role == voSvgRole || role == "graphics-symbol"
}

// buildVoTree reads the accessibility tree of a's tab.
func buildVoTree(a *announcer) (*voTree, error) {
	var tree struct {
		Nodes []cdpAXNode `json:"nodes"`
	}
	if err := cdpSend(a.cdp, "Accessibility.getFullAXTree", map[string]any{}, &tree); err != nil {
		return nil, err
	}
	nodes := tree.Nodes
	frames, _ := childFrames(a.cdp)
	for i, f := range frames {
		var sub struct {
			Nodes []cdpAXNode `json:"nodes"`
		}
		if err := cdpSend(a.cdp, "Accessibility.getFullAXTree", map[string]any{"frameId": f.id}, &sub); err != nil || len(sub.Nodes) == 0 {
			continue
		}
		nodes = graftFrame(nodes, sub.Nodes, f.owner, "f"+strconv.Itoa(i)+":")
	}
	t := voTreeOf(nodes)
	if id := voActiveModal(a); id != 0 {
		// Only the active aria-modal dialog, as Chromium on macOS gives
		// VoiceOver (livemodal.go).
		if n, ok := t.byBackend[id]; ok {
			voConfineTree(t, n)
		}
	}
	voAnnotateTree(a, t) // Chrome's unlabeled images (voimage.go)
	voLabelTree(a, t)    // VoiceOver's custom labels (volabel.go)
	t.locale = voLocaleOf(a)
	t.noLinkWord, t.linkTone, t.linkPitch = voLinksSilent(a.voText), voLinkTonePlayed(a.voText), voLinkPitched(a.voText)
	t.images = a.voWeb.images
	t.grouping = a.voWeb.navigateBy == preset.VoiceOverNavigateGrouping
	t.flatGroups = voFlatGroups(a)
	voNoteMisspelled(a, t)
	return t, nil
}

// voTreeOf is the tree of nodes, the first the root.
func voTreeOf(nodes []cdpAXNode) *voTree {
	t := &voTree{byID: map[string]int{}, byBackend: map[int]int{}, kinds: map[int]voKindOf{}, itemsOf: map[int][]int{}, root: -1}
	for i, n := range nodes {
		vn := voNode{id: n.NodeID, backend: n.BackendNodeID, ignored: n.Ignored, parent: -1}
		if n.Role != nil {
			vn.role = n.Role.Value
		}
		if n.Name != nil {
			vn.name = n.Name.Value
			vn.nameFrom = cdpNameFrom(n.Name)
		}
		if n.Description != nil && strings.TrimSpace(n.Description.Value) != "" {
			vn.descFrom = "title"
		}
		for _, p := range n.Properties {
			switch p.Name {
			case "focusable":
				vn.focusable, _ = p.Value.Value.(bool)
			case "selected":
				vn.selected, _ = p.Value.Value.(bool)
				vn.selectable = true
			case "level":
				if f, ok := p.Value.Value.(float64); ok {
					vn.level = int(f)
				}
			case "url":
				vn.url, _ = p.Value.Value.(string)
			}
		}
		t.nodes = append(t.nodes, vn)
		t.byID[n.NodeID] = i
		if n.BackendNodeID != 0 {
			if _, dup := t.byBackend[n.BackendNodeID]; !dup {
				t.byBackend[n.BackendNodeID] = i
			}
		}
	}
	for i, n := range nodes {
		for _, c := range n.ChildIDs {
			if ci, ok := t.byID[c]; ok && ci != i && t.nodes[ci].parent == -1 && ci != 0 {
				t.nodes[ci].parent = i
				t.nodes[i].children = append(t.nodes[i].children, ci)
			}
		}
	}
	if len(t.nodes) > 0 {
		t.root = 0
	}
	for i, n := range t.nodes {
		// A <canvas> with fallback content is a group to Chromium, not an
		// image (kCanvasHasFallback): no name word, its fallback items are
		// the cursor's, as before.
		if n.role == "Canvas" && len(n.children) > 0 {
			t.nodes[i].name = ""
		}
		if n.role == "figure" && !n.ignored {
			t.nodes[i].hasFigcaption = voFigcaption(t, i)
		}
	}
	return t
}

// voFigcaption reports whether figure node i has a <figcaption> among its
// own children that is exposed (not ignored; not through wrappers).
func voFigcaption(t *voTree, i int) bool {
	for _, c := range t.nodes[i].children {
		if nd := t.nodes[c]; nd.role == "Figcaption" && !nd.ignored {
			return true
		}
	}
	return false
}

// voTreeKind is how the VoiceOver cursor reads node i.
func voTreeKind(t *voTree, i int) voKindOf {
	if k, ok := t.kinds[i]; ok {
		return k
	}
	t.kinds[i] = voTransparent // while working it out
	k := voTreeKindOf(t, i)
	t.kinds[i] = k
	return k
}

// voTreeKindOf works out how the VoiceOver cursor reads node i, for
// voTreeKind.
func voTreeKindOf(t *voTree, i int) voKindOf {
	n := t.nodes[i]
	if n.ignored {
		return voTransparent
	}
	if voTableCaption(t, i) {
		// The table's name: said with it, not a stop of its own. A link or
		// control in it stays an item (Chromium gives VoiceOver the caption
		// as a group, its controls still in the tree).
		if voHasFocusable(t, i) {
			return voTransparent
		}
		return voSkip
	}
	if voPassedRow(t, i) {
		// VO-Right goes from cell to cell: its cells are the table's items.
		return voTransparent
	}
	if voGroupingNode(t, i) {
		// Navigate webpages by Grouping items: a group of information, one
		// item; with links or controls in it, they are its items, reached
		// by interacting with it (VO-Shift-Down).
		if voHasInner(t, i) {
			return voGroup
		}
		return voLeaf
	}
	if k, ok := voMathKind(t, i); ok {
		// A <math> and its parts (vomath.go).
		return k
	}
	switch n.role {
	case "StaticText":
		if strings.TrimSpace(n.name) == "" && !voNbspRun(n.name) {
			// A run of no-break spaces alone is a stop, said "space"
			// (voNbspRun, NHS.UK Frontend issue #2270; medium-low
			// confidence); other white space isn't.
			return voSkip
		}
		if voInCaptionText(t, i) {
			// The caption's own text is the table's name, said with it; only
			// its links and controls are stops.
			return voSkip
		}
		return voText
	case "InlineTextBox", "LineBreak", "ListMarker":
		// A list marker isn't an item of its own: its list item says it
		// first ("bullet"; voListMarker).
		return voSkip
	case "Iframe":
		// An <iframe> with content is a group (TetraLogical, Chrome 139,
		// macOS 15.5: "focusable via VO navigation", said as its title then
		// "frame"): VO-Right says it, then goes in. One with nothing to read
		// (its document not in the tree) stays out of the way.
		if len(voItems(t, i)) > 0 {
			return voGroup
		}
		return voTransparent
	case "EmbeddedObject", "PluginObject":
		// An <embed> or an <object> (TetraLogical: "Announces as 'frame'"):
		// one item, its title then "frame" (preset's voChromeRoleWords). Its
		// plugin's content isn't in the tree; fallback content with links or
		// controls in it makes them its items.
		if voHasInner(t, i) {
			return voGroup
		}
		return voLeaf
	case "RootWebArea", "generic", "none", "presentation", "paragraph":
		// A focusable generic element (a clickable <div tabindex>) with
		// nothing but text in it is read as one item.
		if n.focusable && n.role == "generic" && !voHasInner(t, i) {
			return voLeaf
		}
		return voTransparent
	}
	if n.role == voSvgRole && voHasInner(t, i) {
		// An <svg> with links or controls in it: one item, said as a graphic
		// ("Map", "graphic"), they its items, as a named group of information
		// (low confidence: there is no recording of VoiceOver in such an
		// <svg>). One Navigate Images skips leaves them items of the page.
		if voImageSkipped(t, n) {
			return voTransparent
		}
		return voGroup
	}
	if voImageSkipped(t, n) {
		// VoiceOver Utility > Web > Navigate Images: "With Descriptions" by
		// default, VoiceOver navigates only to images with a description
		// (alt text, or an <img>'s URL tail).
		return voSkip
	}
	if preset.VoiceOverUnnamedFigure(n.role, n.name, n.hasFigcaption) {
		// A figure with no name (no aria-label, aria-labelledby or
		// <figcaption>) isn't read as a figure: its contents are the items.
		return voTransparent
	}
	switch {
	case n.role == "Video" && !voHeardNamed(n):
		// TetraLogical (Chrome 139, macOS 15.5): "The video element is
		// ignored by VO unless an accessible name is provided", its controls
		// read one by one.
		return voTransparent
	case n.role == "Video":
		// A named one: its name, "group" (preset's voHeardWords), its
		// controls its items.
		if len(voItems(t, i)) > 0 {
			return voGroup
		}
		return voLeaf
	case voHeardNamed(n):
		// A named <output> or status ("42", "status") or a titled <abbr>
		// ("World Health Organization", "group", "WHO"): one item, said with
		// its text; links or controls in it are its items. Unnamed, its text
		// is read as it is. An <audio> ("Podcast", "audio"; unnamed,
		// "group"), its controls its items; a named <canvas> ("Chart",
		// "image"), an unnamed one's fallback content read in its place.
		if voHasInner(t, i) {
			return voGroup
		}
		return voLeaf
	}
	if voGroupRoles[n.role] {
		if len(voItems(t, i)) > 0 {
			return voGroup
		}
		return voLeaf
	}
	if n.role == "listitem" && voHasInner(t, i) {
		// A list item with links, controls or groups in it: they are the
		// list's items, beside its text.
		return voTransparent
	}
	if voLeafRoles[n.role] || n.focusable {
		return voLeaf
	}
	if voRunWord(t, i) != "" && !voHasInner(t, i) && voTreeText(t, i) != "" {
		// A deletion, insertion, highlight, comment or suggestion in running
		// text (Chromium's AXGroup with its subrole or text annotation): one
		// item, its word then its text (voSpeakAfter). One with links or
		// controls in it leaves them items of their own.
		return voLeaf
	}
	return voTransparent
}

// The VoiceOver cursor in a data table, as recorded with real VoiceOver
// (macOS 27.2.1 and 26.7.3) and Chrome: VO-Right from a captioned table
// ("Revenue by quarter table 3 columns, 3 rows") goes straight to its first
// cell, then cell by cell, row after row, stopping on neither the caption
// nor a row. Chromium names the table from its caption (NameFrom kCaption,
// ax_node_object.cc), and gives VoiceOver its rows as AXRow, which VoiceOver
// moves through, not onto.

// voTableCaption reports whether node i is a table's <caption> (Blink's
// kCaption, an AXGroup on macOS) its table is named from: not a stop of
// its own, its text the table's name. A caption the table's aria-label or
// aria-labelledby overrides stays (not measured).
func voTableCaption(t *voTree, i int) bool {
	if t.nodes[i].role != "caption" {
		return false
	}
	p := voNearestShown(t, t.nodes[i].parent)
	return p >= 0 && slices.Contains(tableRoles, t.nodes[p].role) && t.nodes[p].nameFrom == "tablecaption"
}

// voInCaptionText reports whether node i sits in a table caption's text, at
// any depth (<strong>, <em>… are roles of their own), not inside a link or
// control of the caption.
func voInCaptionText(t *voTree, i int) bool {
	for p := t.nodes[i].parent; p >= 0; p = t.nodes[p].parent {
		if t.nodes[p].ignored {
			continue
		}
		if t.nodes[p].focusable {
			return false
		}
		if voTableCaption(t, p) {
			return true
		}
	}
	return false
}

// voHasFocusable reports whether node i has a focusable descendant.
func voHasFocusable(t *voTree, i int) bool {
	for _, c := range t.nodes[i].children {
		if (!t.nodes[c].ignored && t.nodes[c].focusable) || voHasFocusable(t, c) {
			return true
		}
	}
	return false
}

// voPassedRow reports whether node i is a row the VoiceOver cursor moves
// through, not onto: a row of a table or grid that doesn't take focus. A
// focusable row (a grid's roving row) and a tree grid's row, which
// VoiceOver reads as an item, stay stops.
func voPassedRow(t *voTree, i int) bool {
	n := t.nodes[i]
	if n.role != "row" || n.focusable {
		return false
	}
	for p := n.parent; p >= 0; p = t.nodes[p].parent {
		if r := t.nodes[p].role; !t.nodes[p].ignored && slices.Contains(tableRoles, r) {
			return r == "table" || r == "grid"
		}
	}
	return false
}

// voNearestShown is node i or its nearest ancestor that isn't ignored, a
// generic wrapper or presentational; -1 for none.
func voNearestShown(t *voTree, i int) int {
	for i >= 0 && (t.nodes[i].ignored || t.nodes[i].role == "generic" || t.nodes[i].role == "none") {
		i = t.nodes[i].parent
	}
	return i
}

// voRunWord is what VoiceOver says before the text of node i, a deletion,
// insertion, highlight, comment or suggestion (preset.VoiceOverRunWord:
// "deletion", "insertion", "highlighted", …), "" for any other node. The
// VoiceOver cursor, the text commands (VO-L, VO-P, VO-S), VO-A and a group
// of information read by grouping items say it before the run's text: in
// one place here, as where VoiceOver says it is of low confidence.
func voRunWord(t *voTree, i int) string {
	n := t.nodes[i]
	if n.ignored {
		return ""
	}
	return preset.VoiceOverRunWord(t.locale, n.role)
}

// voHeardNamed reports whether n is a named <output> or status, a titled
// <abbr>, a named <video> or <canvas>, or an <audio> (named or not), which
// VoiceOver reads as an item of its own (preset.VoiceOverHeardNamed; its
// role, internal or not, is the node's).
func voHeardNamed(n voNode) bool {
	return !n.ignored && preset.VoiceOverHeardNamed(n.role, n.role, preset.VoiceOverHeardName(n.role, n.name, n.nameFrom, n.descFrom))
}

// voLabelledOptGroup reports whether node i is an <optgroup> labelled by
// aria-label or aria-labelledby in a list box (preset.VoiceOverLabelledOptGroup),
// which VoiceOver says as its label, "dimmed": its parent the nearest
// ancestor that isn't ignored or a generic wrapper.
func voLabelledOptGroup(t *voTree, i int) bool {
	n := t.nodes[i]
	if n.ignored || n.role != "group" {
		return false
	}
	p := n.parent
	for p >= 0 && (t.nodes[p].ignored || t.nodes[p].role == "generic" || t.nodes[p].role == "none") {
		p = t.nodes[p].parent
	}
	return p >= 0 && preset.VoiceOverLabelledOptGroup(n.role, t.nodes[p].role, n.nameFrom, n.name)
}

// voHasInner reports whether an element VoiceOver reads as an item of its own
// is inside node i.
func voHasInner(t *voTree, i int) bool {
	for _, c := range t.nodes[i].children {
		n := t.nodes[c]
		if n.role == "Iframe" && !n.ignored {
			// A frame is an item only with content (voTreeKindOf).
			if voTreeKind(t, c) == voGroup {
				return true
			}
		} else if !n.ignored && !voImageSkipped(t, n) && !preset.VoiceOverUnnamedFigure(n.role, n.name, n.hasFigcaption) && (voGroupRoles[n.role] || voLeafRoles[n.role] || n.focusable || voHeardNamed(n)) && !(n.role == "Video" && !voHeardNamed(n)) {
			return true
		}
		if voHasInner(t, c) {
			return true
		}
	}
	return false
}

// voImageSkipped reports whether n is an image the VoiceOver cursor of t
// doesn't land on, by VoiceOver's Navigate Images setting: With
// Descriptions (the default) skips one Chrome gives no description, Never
// every image, Always none. A focusable image is never skipped: it takes
// focus, as any control.
//
// Under With Descriptions an image has a description when it has a name
// (alt text; the frame's first image Chrome annotates has its prompt as its
// name, voimage.go), and also when it has none but Chrome hands VoiceOver
// its URL tail as its AXDescription (voImageURLName: an <img> without alt
// text, a silently eligible one included), so VoiceOver lands on it too, as
// TetraLogical heard with VO+Right and no settings changed ("file src name +
// 'image'", macOS 15.5, Chrome 139). Medium confidence: no recording shows
// how VoiceOver's setting tells a description from a URL. An image with
// neither (role="img" on a <div>, an <svg>) is still skipped.
func voImageSkipped(t *voTree, n voNode) bool {
	if !voIsImage(n.role) || n.focusable {
		return false
	}
	switch t.images {
	case preset.VoiceOverImagesNever:
		return true
	case preset.VoiceOverImagesAlways:
		return false
	}
	return strings.TrimSpace(n.name) == "" && voImageURLName(n) == ""
}

// voListItemCount is how many list items list n has, its nested lists'
// apart. A description list (a <dl>, Chromium's DescriptionList) counts its
// terms (<dt>, role term) and definitions (<dd>, role definition), those in
// a <div> wrapper too: the items the cursor steps through in it.
// TetraLogical's VoiceOver with Chrome results say a <dl> "with X items"
// but not whether X counts its terms alone or every item
// (https://tetralogical.github.io/screen-reader-HTML-support/VO-mac.html,
// macOS 15.5, Chrome 139). Chromium gives VoiceOver a <dl> as an AXList
// whose children are its <dt>s and <dd>s, so every item is counted. Low
// confidence: the alternative is its terms alone (TetraLogical's dt row
// numbers a term "out of the overall number of dt elements").
func voListItemCount(t *voTree, n int) int {
	dl := t.nodes[n].role == "DescriptionList"
	count := 0
	var walk func(int)
	walk = func(i int) {
		for _, c := range t.nodes[i].children {
			switch nd := t.nodes[c]; {
			case nd.ignored:
				walk(c)
			case dl && (nd.role == "term" || nd.role == "definition"), !dl && nd.role == "listitem":
				count++
			case nd.role == "list" || nd.role == "DescriptionList":
			default:
				walk(c)
			}
		}
	}
	walk(n)
	return count
}

// listSizes gives each list in ctx (with backendDOMNodeIds ids), and each
// <dl> its items are in (descriptionListSize), its count of list items
// (voListItemCount, as the VoiceOver cursor counts a list group's), which
// VoiceOver says as focus enters it (preset.ContextItem.ListItems); left 0
// when it can't be read.
func listSizes(s playwright.CDPSession, ctx []preset.ContextItem, ids []int) {
	if len(ids) != len(ctx) {
		return
	}
	for i := range ctx {
		if ctx[i].Role == "list" && ids[i] != 0 {
			ctx[i].ListItems = listItemCountOf(s, ids[i])
		}
		descriptionListSize(s, ctx[i].VoiceOverDescriptionList)
	}
}

// descriptionListSize gives dl, a <dl> VoiceOver's focus is inside
// (preset.ContextItem.VoiceOverDescriptionList), its count of terms and
// definitions (voListItemCount), which VoiceOver says after "definition
// list" as focus enters it; left 0 when it can't be read.
func descriptionListSize(s playwright.CDPSession, dl *preset.ContextItem) {
	if dl != nil && dl.NodeID != 0 {
		dl.ListItems = listItemCountOf(s, dl.NodeID)
	}
}

// listItemCountOf is list's (a backendDOMNodeId's) count of list items
// (voListItemCount) from its accessibility subtree; 0 when it can't be read.
// The count is kept until the page changes something inside the list
// (elementChanged): Chromium's query walks the whole subtree, which would cost
// on every Tab within a large list.
func listItemCountOf(s playwright.CDPSession, list int) int {
	key := gridKey{s, list}
	listCounts.mu.Lock()
	n, ok := listCounts.m[key]
	listCounts.mu.Unlock()
	if changed := elementChanged(s, list, listChangedJS); ok && !changed {
		return n
	}
	n = readListItemCount(s, list)
	listCounts.mu.Lock()
	defer listCounts.mu.Unlock()
	if n == 0 {
		delete(listCounts.m, key)
		return 0
	}
	if len(listCounts.m) >= 256 {
		clear(listCounts.m)
	}
	listCounts.m[key] = n
	return n
}

// listCounts keeps each list's count of list items until it changes inside.
var listCounts = struct {
	mu sync.Mutex
	m  map[gridKey]int
}{m: map[gridKey]int{}}

// listChangedJS watches the list it is called on for a mutation inside it
// that can change its items (the first call starts the watch and counts as
// a change), and says whether there was one since the last call. Items can
// also be shown or hidden by CSS from anywhere (a class on the body, a
// stylesheet, a media query), so each call also compares whether each item
// is rendered and visible (a visibility:hidden item keeps its client rects
// but leaves the accessibility tree) with the last call; class and style
// aren't watched, so a focus class moving between items doesn't count. The
// observer's callback marks the list dirty; takeRecords still catches a
// mutation whose records weren't delivered yet.
const listChangedJS = `function() {
  const t = this;
  const first = !t.__aclioListWatch;
  if (first) {
    const o = new MutationObserver(() => { t.__aclioListDirty = true; });
    o.observe(t, { childList: true, characterData: true, subtree: true, attributes: true, attributeFilter: [
      'role', 'hidden', 'aria-hidden', 'aria-owns'] });
    t.__aclioListWatch = o;
    t.__aclioListRendered = new WeakMap();
  }
  // Whether any item's rendering changed since the last call (an item not
  // seen before counts), keeping each item's now.
  let toggled = false;
  for (const r of t.querySelectorAll('` + listItemSelector + `')) {
    const shown = r.getClientRects().length > 0 && getComputedStyle(r).visibility === 'visible';
    if (t.__aclioListRendered.get(r) !== shown) toggled = true;
    t.__aclioListRendered.set(r, shown);
  }
  const changed = first || t.__aclioListWatch.takeRecords().length > 0 || t.__aclioListDirty || toggled;
  t.__aclioListDirty = false;
  return changed;
}`

// listItemSelector is the items listChangedJS watches: a list's items, and
// a description list's terms and definitions (voListItemCount).
const listItemSelector = "li, [role=listitem], dt, dd, [role=term], [role=definition]"

// dialogChangedJS is listChangedJS for a dialog: any element inside it
// being shown or hidden counts, under its own property names.
var dialogChangedJS = strings.NewReplacer(
	listItemSelector, "*",
	"__aclioList", "__aclioDialog",
).Replace(listChangedJS)

// elementChanged is whether el (a backendDOMNodeId) changed inside since it
// was last asked about, by watch (listChangedJS or dialogChangedJS); true
// when that can't be told.
func elementChanged(s playwright.CDPSession, el int, watch string) bool {
	var node struct {
		Object struct {
			ObjectID string `json:"objectId"`
		} `json:"object"`
	}
	if cdpSend(s, "DOM.resolveNode", map[string]any{"backendNodeId": el}, &node) != nil || node.Object.ObjectID == "" {
		return true
	}
	defer cdpSend(s, "Runtime.releaseObject", map[string]any{"objectId": node.Object.ObjectID}, &struct{}{})
	var res struct {
		Result struct {
			Value bool `json:"value"`
		} `json:"result"`
		ExceptionDetails json.RawMessage `json:"exceptionDetails"`
	}
	if cdpSend(s, "Runtime.callFunctionOn", map[string]any{
		"objectId":            node.Object.ObjectID,
		"functionDeclaration": watch,
		"returnByValue":       true,
	}, &res) != nil || res.ExceptionDetails != nil {
		return true
	}
	return res.Result.Value
}

// readListItemCount reads list's accessibility subtree and counts its list
// items; 0 when it can't be read.
func readListItemCount(s playwright.CDPSession, list int) int {
	var sub struct {
		Nodes []cdpAXNode `json:"nodes"`
	}
	if cdpSend(s, "Accessibility.queryAXTree", map[string]any{"backendNodeId": list}, &sub) != nil || len(sub.Nodes) == 0 {
		return 0
	}
	t := voTreeOf(sub.Nodes)
	n, ok := t.byBackend[list]
	if !ok {
		return 0
	}
	return voListItemCount(t, n)
}

// readOptionCount is list box's (a backendDOMNodeId's) count of options not
// ignored, those in its groups too, from its accessibility subtree: the
// "N items" VoiceOver says of an editable combo box's popup as it expands
// (preset.FocusedElement.VoiceOverPopup). 0 when it can't be read.
func readOptionCount(s playwright.CDPSession, listBox int) int {
	var sub struct {
		Nodes []cdpAXNode `json:"nodes"`
	}
	if cdpSend(s, "Accessibility.queryAXTree", map[string]any{"backendNodeId": listBox, "role": "option"}, &sub) != nil {
		return 0
	}
	count := 0
	for _, n := range sub.Nodes {
		if !n.Ignored {
			count++
		}
	}
	return count
}

// dialogSizes gives each dialog and alert dialog in ctx (with
// backendDOMNodeIds ids) its count of items as the VoiceOver cursor counts
// a group's (voItems), which VoiceOver with Chrome says after it as focus
// enters it ("dialog", "with 2 items"; preset.ContextItem.DialogItems);
// left 0 when it can't be read. How VoiceOver counts a dialog's items
// wasn't measured (a paragraph and a button were 2): low confidence.
func dialogSizes(s playwright.CDPSession, ctx []preset.ContextItem, ids []int) {
	if len(ids) != len(ctx) {
		return
	}
	for i := range ctx {
		if (ctx[i].Role == "dialog" || ctx[i].Role == "alertdialog") && ids[i] != 0 {
			ctx[i].DialogItems = dialogItemCountOf(s, ids[i])
		}
	}
}

// dialogItemCountOf is dialog's count of items, kept in dialogCounts until
// the dialog changes inside, so Tab within a large dialog doesn't query its
// whole subtree each time; 0 when it can't be read.
func dialogItemCountOf(s playwright.CDPSession, dialog int) int {
	key := gridKey{s, dialog}
	dialogCounts.mu.Lock()
	n, ok := dialogCounts.m[key]
	dialogCounts.mu.Unlock()
	if changed := elementChanged(s, dialog, dialogChangedJS); ok && !changed {
		return n
	}
	n = readDialogItemCount(s, dialog)
	dialogCounts.mu.Lock()
	defer dialogCounts.mu.Unlock()
	if n == 0 {
		delete(dialogCounts.m, key)
		return 0
	}
	if len(dialogCounts.m) >= 256 {
		clear(dialogCounts.m)
	}
	dialogCounts.m[key] = n
	return n
}

// dialogCounts keeps each dialog's count of items until it changes inside.
var dialogCounts = struct {
	mu sync.Mutex
	m  map[gridKey]int
}{m: map[gridKey]int{}}

// readDialogItemCount reads dialog's (a backendDOMNodeId's) accessibility
// subtree and counts the items in it (voItems); 0 when it can't be read.
func readDialogItemCount(s playwright.CDPSession, dialog int) int {
	var sub struct {
		Nodes []cdpAXNode `json:"nodes"`
	}
	if cdpSend(s, "Accessibility.queryAXTree", map[string]any{"backendNodeId": dialog}, &sub) != nil || len(sub.Nodes) == 0 {
		return 0
	}
	t := voTreeOf(sub.Nodes)
	n, ok := t.byBackend[dialog]
	if !ok {
		return 0
	}
	return len(voItems(t, n))
}

// voItemCount is how VoiceOver words a list's count after its role ("list",
// "3 items"): commonly heard in Safari and Chrome, though Apple doesn't
// print it (medium confidence).
func voItemCount(n int) string {
	if n == 1 {
		return "1 item"
	}
	return strconv.Itoa(n) + " items"
}

// voItems are the items in container c (the root, or a group), in order.
func voItems(t *voTree, c int) []int {
	if v, ok := t.itemsOf[c]; ok {
		return v
	}
	out := []int{}
	var walk func(int)
	walk = func(n int) {
		for _, ch := range t.nodes[n].children {
			switch voTreeKind(t, ch) {
			case voTransparent:
				walk(ch)
			case voText, voLeaf, voGroup:
				out = append(out, ch)
			}
		}
	}
	walk(c)
	t.itemsOf[c] = out
	return out
}

// voLocate is the item node i is (or is in), -1 for none, and the groups the
// cursor is interacting with there, outermost first.
func voLocate(t *voTree, i int) (int, []int) {
	var path []int
	for p := i; p >= 0; p = t.nodes[p].parent {
		path = append(path, p)
	}
	slices.Reverse(path)
	if len(path) == 0 || path[0] != t.root {
		return -1, nil
	}
	var stack []int
	for _, p := range path[1:] {
		switch voTreeKind(t, p) {
		case voGroup:
			if p == i {
				return p, stack
			}
			stack = append(stack, p)
		case voText, voLeaf:
			return p, stack
		case voSkip:
			return -1, nil
		}
	}
	return -1, nil
}

// voFlat is every item in container c and in the groups among them, in
// reading order, a <math>'s parts apart (VO-Shift-Down alone enters it).
func voFlat(t *voTree, c int, out []int) []int {
	for _, it := range voItems(t, c) {
		out = append(out, it)
		if voTreeKind(t, it) == voGroup && t.nodes[it].role != voMathRole {
			out = voFlat(t, it, out)
		}
	}
	return out
}

// voTreeText is node i's text: a static text's, or the static text inside it,
// with the word VoiceOver says before a deletion's, insertion's,
// highlight's, … inside it (voRunWord; not node i's own).
func voTreeText(t *voTree, i int) string { return voTreeTextWords(t, i, true) }

// voTreeTextWords is voTreeText with the run words only when words is set.
func voTreeTextWords(t *voTree, i int, words bool) string {
	var parts []string
	var walk func(int)
	walk = func(n int) {
		nd := t.nodes[n]
		if nd.role == "StaticText" && !nd.ignored {
			if s := collapseSpace(nd.name); s != "" {
				parts = append(parts, s)
			}
			return
		}
		if nd.role == "ListMarker" {
			return
		}
		if w := voRunWord(t, n); words && w != "" && n != i {
			before := len(parts)
			for _, c := range nd.children {
				walk(c)
			}
			if len(parts) > before {
				parts = slices.Insert(parts, before, w)
			}
			return
		}
		for _, c := range nd.children {
			walk(c)
		}
	}
	walk(i)
	return strings.Join(parts, " ")
}

// voCursorOf is a's VoiceOver cursor in its tab, made when first needed
// (attachAnnouncer drops it in another document, voPageLoad starts it over
// at the web area when its document loads).
func voCursorOf(a *announcer) *voCursor {
	if a.vo == nil {
		a.vo = newVOState(a)
	}
	if a.vo.cursors == nil {
		a.vo.cursors = map[any]*voCursor{}
	}
	cur := a.vo.cursors[a.page]
	if cur == nil {
		// Synchronize keyboard focus and VoiceOver cursor off: the tab starts
		// with cursor tracking off (vonav.go).
		cur = &voCursor{untracked: a.voNav.trackingOff}
		a.vo.cursors[a.page] = cur
	}
	return cur
}

// voSetItem puts cur on t's item n: off the control it interacts with, it
// stops interacting with it.
func voSetItem(cur *voCursor, t *voTree, n int) {
	if cur.item != t.nodes[n].id {
		cur.sortButton, cur.sortHeader, cur.sortFrom, cur.sortTable = 0, 0, 0, ""
		cur.before, cur.moved = cur.context, true
	}
	cur.item, cur.backend, cur.area, cur.endOf = t.nodes[n].id, t.nodes[n].backend, "", ""
	cur.context = voContextOf(t, n)
	if cur.control != "" && cur.control != cur.item {
		voStopControl(cur)
	}
	if cur.granItem != "" && cur.granItem != cur.item {
		voClearGran(cur) // off its item, the cursor moves by item again
	}
	if cur.charItem != "" && cur.charItem != cur.item {
		voClearCharPos(cur) // off its item, its text is read from its start again
	}
}

// voContextOf is the containers of t's node n, outermost first, with n
// itself last, as the VoiceOver cursor's context (voCursor.context): their
// roles and names; ignored nodes left out.
func voContextOf(t *voTree, n int) []preset.ContextItem {
	var out []preset.ContextItem
	for i := n; i >= 0; i = t.nodes[i].parent {
		if nd := t.nodes[i]; !nd.ignored && i != t.root {
			out = append(out, preset.ContextItem{Role: nd.role, Name: nd.name})
		}
	}
	slices.Reverse(out)
	return out
}

// voCursorContext is the VoiceOver cursor's context in a's tab before focus
// moves to fe (voCursor.context; the context it came from when it has just
// moved onto fe itself, moving focus there), the reference for the landmark
// focus speech says after the element; with no tab, voPrev's context, as if
// the cursor had followed focus there.
func voCursorContext(a *announcer, fe, voPrev *preset.FocusedElement) []preset.ContextItem {
	if a.page == nil {
		if voPrev == nil {
			return nil
		}
		return voPrev.Context
	}
	cur := voCursorOf(a)
	if cur.moved && cur.backend != 0 && cur.backend == voNodeID(fe) {
		return cur.before
	}
	return cur.context
}

// voCursorFollowsFocus has the VoiceOver cursor's context in a's tab be
// fe's once focus speech has moved to fe from voPrev, the cursor following
// focus; not while cursor tracking is off (VO-Shift-Fn-F3).
func voCursorFollowsFocus(a *announcer, fe, voPrev *preset.FocusedElement) {
	if a.page == nil || fe == nil || fe.Ignored || voPrev != nil && fe.NodeID != 0 && fe.NodeID == voPrev.NodeID {
		return
	}
	if cur := voCursorOf(a); !cur.untracked {
		cur.context, cur.moved = slices.Clone(fe.Context), false
	}
}

// voFollowFocus has the VoiceOver cursor of a's tab follow focus, moved to
// the element with backendDOMNodeId id, at its next key; not while cursor
// tracking is off (VO-Shift-Fn-F3). fe is the focused element (nil if not
// known): Tab auto-interaction is tried only for one that may interact.
func voFollowFocus(a *announcer, id int, fe *preset.FocusedElement) {
	if id == 0 || a.page == nil {
		return
	}
	if cur := voCursorOf(a); !cur.untracked {
		cur.focus = id
		cur.window = nil // back into the page from Chrome's window (vowindow.go)
		voLeaveAlert(a)  // and from a notification alert (voalert.go)
		if a.voTab && voMayInteract(fe) {
			voTabInteract(a, id) // Automatically interact when using tab key (vonav.go)
		}
	}
}

// voTracking reports whether keyboard focus follows the VoiceOver cursor in
// a's tab: cursor tracking isn't off (VO-Shift-Fn-F3).
func voTracking(a *announcer) bool {
	return a.page == nil || !voCursorOf(a).untracked
}

// resetVORepeats forgets the VO key pressed last: another action came.
func resetVORepeats(b *Browser) {
	a := b.announcer
	if a == nil {
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.vo == nil {
		return
	}
	for _, cur := range a.vo.cursors {
		cur.lastKey, cur.repeats, cur.sentItem = "", 0, ""
	}
	a.vo.passNext = false // VO-Tab's ignored key was another
}

// voCountRepeat records VO key k as cur's last, counting a repeat of the
// one before.
func voCountRepeat(cur *voCursor, k key) {
	id := voGestureID(k)
	if id == cur.lastKey {
		cur.repeats++
	} else {
		cur.repeats = 0
	}
	cur.lastKey = id
}

const (
	voHandled  = "VoiceOver handled this key: it didn't reach the page, and NVDA ignored it."
	voCommands = "VO+ArrowRight / VO+ArrowLeft, VO+Shift+ArrowRight / VO+Shift+ArrowLeft, VO+Shift+ArrowDown / VO+Shift+ArrowUp (a group, table, slider, stepper, splitter or text field; interacting with a slider or stepper VO+arrows adjust it, with a text field they read it by word and line, VO+Return starts and stops a text selection, VO+Home / VO+End go to its first / last word and VO+Shift+Home / VO+Shift+End its first / last visible word), VO+Home / VO+End, VO+Shift+Home / VO+Shift+End, VO+Shift+Escape, VO+Space, VO+Shift+Space (twice: a double-click), VO+Return, VO+Command+Return (multiple selection in a list or table, cursor tracking off: each press toggles the item; while it is on VO+Command+F4 deselects all but the cursor's item, Escape or Fn+Tab stop it), VO+Backslash, VO+Command+Space, VO+Command+Slash, VO+Shift+L, VO+Shift+R (the image recognition menu), VO+A, VO+B, VO+L, VO+P, VO+S, VO+W, VO+C, VO+T, VO+Command+PageDown / VO+Command+PageUp, VO+Shift+PageDown / VO+Shift+PageUp, VO+Shift+A, VO+Command+Home / VO+Command+End, VO+ArrowUp / VO+ArrowDown (the next / previous item of the rotor's list; in a table's cells by column), VO+J, VO+Shift+M, VO+Shift+S (scroll mode: arrows, PageUp / PageDown, Shift+PageUp / Shift+PageDown; Escape or Fn+Tab stops), VO+Shift+W, VO+Shift+Fn+F4, VO+Fn+Command+F4, VO+Shift+Fn+F5, VO+Fn+Command+F5, VO+Command+Shift+Space (the sticky mouse), VO+Comma (mark the item for drag and drop), VO+Period / VO+< (VO+Shift+Comma) / VO+> (VO+Shift+Period) (drop the marked item on / in front of / after the item), VO+Shift+Fn+F3, VO+Fn+F6, in a table's cells VO+R, VO+C (the column header), VO+Shift+T, VO+Command+Y / VO+Command+Shift+Y and VO+| (the sort button in the column header), VO+U, VO+Command+arrows, VO+Command+Shift+arrows (the speech settings rotor), VO+Shift+U, VO+I, VO+Command+letter (VO+Command+N auto web spots, VO+Command+F frames), VO+Command+] / VO+Command+[, VO+Command+Shift+} (twice: the sweet spot) / VO+Command+Shift+{, VO+Command+= (table item grouping), VO+Shift+I, VO+F, VO+G, VO+Q, VO+Shift+Q, VO+V, VO+Shift+N, VO+Shift+H, VO+Z, VO+Shift+C, VO+Fn+F1 (twice: the Application Chooser), VO+Fn+F2 (twice: the Window Chooser), VO+Fn+Command+F2 (the window's size and place, twice: its position and what overlaps it), VO+Fn+F3 (interacting with a text field: the word and character, twice: the line counts), VO+Fn+Command+F3 (the item's size and place, twice: its position and what overlaps it), VO+Fn+F4 (twice: the insertion point), VO+Fn+F5 (twice / three times: the pointer's place on the screen / in the window), VO+Fn+F7, VO+Tab, VO+K, VO+H, VO+H+H, VO+Shift+F, VO+N, VO+Semicolon, VO+Shift+Fn+F11 (the screen curtain), VO+Fn+Command+F11, VO+Fn+Command+F10, VO+Shift+Fn+F10, VO+Fn+Command+F9, VO+Shift+Fn+F9, VO+Fn+F10, VO+Clear (NumPad Commander on or off: the keypad keys run VoiceOver's commands, Numpad8 / Numpad2 / Numpad4 / Numpad6 moving the cursor), VO+Y (Braille Keyboard Input on or off: the home-row keys f d s j k l a ; are braille dots 1-8, pressed together as one key, f+j typing c into a text field, j+Space moving to the next item), VO+Shift+K (Option-key commands on or off), VO+X (the Activity Chooser; twice: the previous activity) (Fn plus a number key standing in for the function key, Fn with ArrowLeft / ArrowRight / ArrowUp / ArrowDown for Home / End / PageUp / PageDown)"
)

// voCursorKey handles VO key k as a VoiceOver cursor command, with
// VoiceOver on and a's lock held: what it does is reported back.
func voCursorKey(a *announcer, k key) (*string, error) {
	msg := func(s string) (*string, error) { return &s, nil }
	if a.page == nil {
		return msg("VoiceOver has no page to read: this VO key did nothing.")
	}
	cur := voCursorOf(a)
	if cur.window != nil {
		// At the level of Chrome's window: the page's commands do nothing
		// there (vowindow.go).
		cur.readyTree = nil
		if voCommandID(k) == voOutlineParentID && k.vo {
			// No outline row out there: voOSKey's answer.
			s, _ := voOSKey(a, k)
			return &s, nil
		}
		return msg(voWindowRefuse(a, cur.window))
	}
	t := cur.readyTree
	cur.readyTree = nil
	if t == nil {
		var err error
		if t, err = buildVoTree(a); err != nil {
			return nil, err
		}
	}
	cur.keyTree = t
	outlineKey := voCommandID(k) == voOutlineParentID && k.vo
	if t.root < 0 {
		if outlineKey {
			s, _ := voOSKey(a, k) // no outline row: the Finder's parent folder
			return &s, nil
		}
		return msg("VoiceOver has nothing to read in this page: " + voHandled)
	}
	// The nodes the cursor is on more closely than its item (a tree item
	// nested in the leaf item of its parent): the one focus put it on, the
	// one it was put on, the focused element; VO-Command-Backslash starts
	// from them (voOutlineStart).
	var exact []int
	if outlineKey {
		exact = voOutlineExact(a, t, cur)
	}
	// The cursor follows focus, then finds its item in the page as it is
	// now.
	item := -1
	if cur.focus != 0 {
		if n, ok := t.byBackend[cur.focus]; ok {
			if it, _ := voLocate(t, n); it >= 0 {
				voSetItem(cur, t, it)
				cur.cell = voCellPlace(a, t, it) // the cell focus speech spoke
			}
		}
		cur.focus = 0
	}
	if n, ok := t.byID[cur.item]; ok && cur.item != "" {
		item, _ = voLocate(t, n)
	}
	if item < 0 && cur.item != "" {
		cur.item, cur.backend, cur.area = "", 0, ""
	}
	// Whatever item the key leaves the cursor on, VoiceOver asks Chrome to
	// scroll it into view (AXScrollToVisible): VO-arrows, VO-Home / End,
	// VO-Up / Down, table moves, paragraphs, sentences, the item VO-A ends
	// on, VO-Shift-Fn-F4 / F5. Not the item it found by following focus:
	// focus scrolled that already.
	from := cur.item
	defer func() {
		if cur.item == "" || cur.item == from {
			return
		}
		if n, ok := t.byID[cur.item]; ok {
			voScrollToItem(a, t, n)
		}
	}()
	_, stack := voLocate(t, item)
	if t.flatGroups {
		// Grouping behavior Bookend, Announce or Ignore groups: VoiceOver
		// interacts with no group its cursor doesn't stop on (vonav.go).
		stack = slices.DeleteFunc(stack, func(g int) bool { return voFlatGroup(t, g) })
	}
	container := t.root
	if item >= 0 && len(stack) > 0 {
		container = stack[len(stack)-1]
	}
	level := voLevelItems(t, container)
	pos := slices.Index(level, item)

	// moveTo puts the cursor on item n, focusing it when it is focusable
	// (the focus change then says it, for both readers), else saying it. A
	// table cell says only the row, headers and column that changed since
	// the cell the cursor spoke before. With Grouping behavior Bookend or Announce
	// groups, the groups it leaves and enters are said first; with Mouse
	// pointer Follows, the pointer goes to it (vonav.go).
	moveTo := func(n int) error {
		from := -1
		if i, ok := t.byID[cur.item]; ok && cur.item != "" {
			from, _ = voLocate(t, i)
		}
		voGroupCrossing(a, t, from, n, voWillFocus(a, t, n))
		voSetItem(cur, t, n)
		voReadAttrs(a, t, n) // an attribute change, before the item

		before, place := cur.cell, voCellPlace(a, t, n)
		cur.cell = place
		undo := voCellBeforeFocus(a, t, n, before, place)
		moved, err := voFocus(a, t, n)
		if err != nil || !moved {
			undo()
		}
		if err != nil {
			return err
		}
		if !moved {
			voSayItem(a, t, n, voSkipRedundant(a, t.nodes[n].name, voSpeakAfter(a, t, n, before)))
			noteItemHint(a, voInTree(t, n, voAncestorStates(a), voAsGroup(t, n, voElement(a, t, n))))
		}
		return voPointerFollow(a, t, n)
	}
	if !k.vo {
		// Enable fast searching's Command-letter (voFastSearchKey): the next
		// (with Shift the previous) item starting with the letter.
		s, err := voFastSearch(a, t, voDropFlatGroups(t, voFlat(t, t.root, nil)), item, strings.ToLower(k.base), !k.shift, moveTo)
		if err != nil {
			return nil, err
		}
		return msg(s)
	}
	plainMods := !k.shift && !k.ctrl && !k.alt && !k.meta && !k.cmd && !k.fn && !k.nvda
	cmdOnly := (k.cmd || k.meta) && !k.shift && !k.ctrl && !k.alt && !k.fn && !k.nvda
	shiftOnly := k.shift && !k.ctrl && !k.alt && !k.meta && !k.cmd && !k.fn && !k.nvda
	if shiftOnly && k.base == "Escape" {
		// "Jump to the top level of the app": out of every group, control
		// and table VoiceOver interacts with, and out of the web area, to
		// the level of Chrome's window (vowindow.go).
		return voExitWebArea(a, cur, true)
	}
	if outlineKey {
		// "Jump to the parent level of the current cell" in an outline
		// (voutline.go); elsewhere the Finder's parent folder.
		return voOutlineParentKey(a, t, k, voOutlineFrom(a, t, item, exact), moveTo)
	}
	// VO-Command-Return and VO-Command-F4: multiple selection in a list or
	// table (vomultiselect.go).
	if msg, ok, err := voMultiSelectKey(a, t, k, item, voElementOf(t, item), cur); ok {
		return msg, err
	}
	// A control VoiceOver interacts with takes the VO arrows (vocontrol.go).
	if msg, ok, err := voControlKey(a, t, k, item, cur); ok {
		return msg, err
	}
	if msg, ok, err := voTableKey(a, t, k, item, stack, cur, moveTo); ok {
		return msg, err
	}
	// el is the element of the item under the cursor (a static text's), -1
	// for none.
	el := voElementOf(t, item)
	// The page in reading order, every group's items after it: VO-Right
	// comes to a group, then goes on into its items (VoiceOver interacts
	// with a web page's groups automatically), and on after its last (a
	// landmark's or a list's end a stop of its own first: voWalkStops). With Grouping
	// behavior other than Standard, the groups the cursor doesn't stop on
	// are left out (vonav.go).
	all := voDropFlatGroups(t, voFlat(t, t.root, nil))
	// The walk is what VO-Right / VO-Left go through: all, or with Group items
	// within (web tables) on, all with each table one item and its items
	// left out (VO-Shift-Down alone enters it).
	// The tables are numbered once per key, and only when an override is set.
	var indexes map[int]int
	tableGrouped := func(n int) bool {
		if t.flatGroups {
			return true // "Tables always require interaction" (vonav.go)
		}
		if len(cur.groupTables) == 0 {
			return a.voWeb.groupTables
		}
		if indexes == nil {
			indexes = voTableIndexes(t)
		}
		return voTableGrouped(a, cur, indexes, n)
	}
	// onGroup is what the result adds when the cursor lands on group n.
	onGroup := func(n int) string {
		if voTreeKind(t, n) != voGroup {
			return ""
		}
		if slices.Contains(tableRoles, t.nodes[n].role) && tableGrouped(n) {
			if t.flatGroups {
				return "The VoiceOver cursor is on a table, one item as tables always require interaction (VoiceOver's grouping behavior isn't Standard): VO+ArrowRight steps over it, VO+Shift+ArrowDown interacts with its cells. "
			}
			return "The VoiceOver cursor is on a table, one item as table item grouping is on: VO+ArrowRight steps over it, VO+Shift+ArrowDown interacts with its cells. "
		}
		if voGroupingNode(t, n) {
			return "The VoiceOver cursor is on a group of information, read whole as VoiceOver navigates by grouping items: VO+ArrowRight goes on to the next group, VO+Shift+ArrowDown interacts with it to reach its links and controls one by one. "
		}
		if voGroupingList(t, n) {
			return fmt.Sprintf("The VoiceOver cursor is on a list (%s), one stop as VoiceOver navigates by grouping items: VO+ArrowRight / VO+ArrowLeft step over it; VO+Shift+ArrowDown interacts with it, onto its first item. ", voItemCount(voListItemCount(t, n)))
		}
		if t.nodes[n].role == voMathRole {
			return "The VoiceOver cursor is on math, one item: VO+ArrowRight steps over it, VO+Shift+ArrowDown interacts with its parts. "
		}
		if voMathOf(t, n) >= 0 {
			return "The VoiceOver cursor is on a part of the math with parts of its own: VO+Shift+ArrowDown interacts with them. "
		}
		if !t.flatGroups && voLandmarkNode(t, n) {
			return "The VoiceOver cursor is on a landmark, which VoiceOver reads through without interacting: VO+ArrowRight goes on into its items, then stops on its end (\"end of …\") after the last; VO+Shift+ArrowRight steps over it. "
		}
		if !t.flatGroups && voListEndNode(t, n) {
			return "The VoiceOver cursor is on a list, which VoiceOver reads through without interacting: VO+ArrowRight goes on into its items, then stops on its end (\"end of list\") after the last; VO+Shift+ArrowRight steps over it. "
		}
		if !t.flatGroups && voTableEndNode(t, n) {
			return "The VoiceOver cursor is on a table, which VO+ArrowRight walks through cell by cell without interacting, then stops on its end (\"end of table\") after the last cell; VO+Shift+ArrowRight steps over it, VO+Shift+ArrowDown interacts with its cells. "
		}
		return "The VoiceOver cursor is on a group: VO+ArrowRight goes on into its items, VO+Shift+ArrowRight steps over it. "
	}
	if plainMods && (k.base == "ArrowRight" || k.base == "ArrowLeft") && item >= 0 && len(stack) > 0 && voMathInteracting(t, stack[len(stack)-1]) {
		// Interacting with a <math> (or a part of it): VO-Right / VO-Left
		// step through its parts at this level, staying in it.
		next := pos + 1
		if k.base == "ArrowLeft" {
			next = pos - 1
		}
		if pos < 0 || next < 0 || next >= len(level) {
			sayVO(a, voSoundBoundary)
			return msg("The VoiceOver cursor is at the edge of the math it is interacting with: it didn't move (" + voSoundPhrase(a, "VoiceOver plays its boundary sound", "VoiceOver says nothing") + "; VO+Shift+ArrowUp stops interacting). " + voHandled)
		}
		if err := moveTo(level[next]); err != nil {
			return nil, err
		}
		return msg(onGroup(level[next]) + voHandled)
	}
	switch {
	case cmdOnly && voEquals(k):
		return msg(voGroupTablesKey(a, cur, t, item, stack))
	case plainMods && (k.base == "ArrowRight" || k.base == "ArrowLeft") && item >= 0 && voGroupingListIn(t, stack) >= 0 && !voOnGroupEnd(cur) &&
		voInGroupingList(t, voGroupingListIn(t, stack), item, stack, tableGrouped) >= 0:
		// Interacting with a list that is one stop navigating by grouping
		// items (voGroupingList): VO-Right / VO-Left keep to its items, and
		// VO-Right on its last says its end, the cursor staying.
		lst := voGroupingListIn(t, stack)
		in := voFlatGrouped(t, lst, nil, tableGrouped)
		at := voInGroupingList(t, lst, item, stack, tableGrouped)
		if k.base == "ArrowRight" && at+1 >= len(in) {
			sayVOOwn(a, voWords["listEnd"])
			return msg("The VoiceOver cursor is on the last item of the list it is interacting with (VoiceOver navigates by grouping items): it didn't move, and VoiceOver said it reached the list's end (the words are low confidence). VO+Shift+ArrowUp stops interacting with the list, VO+ArrowLeft goes back through its items. " + voHandled)
		}
		if k.base == "ArrowLeft" && at == 0 {
			sayVO(a, voSoundBoundary)
			return msg("The VoiceOver cursor is on the first item of the list it is interacting with (VoiceOver navigates by grouping items): it didn't move (" + voSoundPhrase(a, "VoiceOver plays its boundary sound", "VoiceOver says nothing") + "; VO+Shift+ArrowUp stops interacting with the list). " + voHandled)
		}
		next := at + 1
		if k.base == "ArrowLeft" {
			next = at - 1
		}
		if err := moveTo(in[next]); err != nil {
			return nil, err
		}
		return msg(onGroup(in[next]) + voHandled)
	case plainMods && (k.base == "ArrowRight" || k.base == "ArrowLeft"):
		all := voDropFlatGroups(t, voFlatGrouped(t, t.root, nil, tableGrouped))
		at := slices.Index(all, item)
		if at < 0 && voFlatGroup(t, item) {
			// On a group the cursor doesn't stop on (the rotor, a find or focus
			// took it there; vonav.go): just before its first item.
			if first := slices.IndexFunc(all, func(n int) bool { return voUnder(t, n, item) }); first >= 0 {
				at = first
				if k.base == "ArrowRight" {
					at = first - 1
				}
			}
		}
		if item < 0 {
			// On a child frame's web area: just before its first item.
			if first := voAreaFirst(t, cur.area, all); first >= 0 {
				at = first
				if k.base == "ArrowRight" {
					at = first - 1
				}
			}
		}
		if at < 0 {
			// In a grouped table's or a group of information's items
			// (grouping items): from the innermost group the cursor is in
			// that the walk has, as one item.
			for i := len(stack) - 1; i >= 0; i-- {
				if at = slices.Index(all, stack[i]); at >= 0 {
					break
				}
			}
		}
		// The stops: all, with Grouping behavior Standard each landmark's,
		// each list's and each table's end after its last item (vonav.go).
		stops := voWalkStops(t, all)
		if at >= 0 {
			at = slices.Index(stops, voWalkStop{n: all[at]})
		}
		if voOnGroupEnd(cur) {
			if end := slices.Index(stops, voWalkStop{n: item, end: true}); end >= 0 {
				at = end
			}
		}
		next := at + 1
		if k.base == "ArrowLeft" {
			next = at - 1
			if at < 0 {
				next = -1
			}
		}
		wrapped := ""
		if next < 0 || next >= len(stops) {
			edge := "last"
			if k.base == "ArrowLeft" {
				edge = "first"
			}
			// Allow cursor wrapping (vonav.go): on to the first / last item.
			if next = voWrapTo(a, len(stops), k.base == "ArrowRight"); next < 0 {
				sayVO(a, voSoundBoundary)
				return msg(fmt.Sprintf("The VoiceOver cursor is at the %s item of the web page: it didn't move (%s). %s", edge, voSoundPhrase(a, "VoiceOver plays its boundary sound", "VoiceOver says nothing"), voHandled))
			}
			wrapped = fmt.Sprintf("The VoiceOver cursor was at the %s item of the web page: it wrapped around (%s). ", edge, voWrapCue(a))
		}
		if s := stops[next]; s.end {
			if err := voSayGroupEnd(a, cur, t, s.n); err != nil {
				return nil, err
			}
			if voTableEndNode(t, s.n) {
				return msg(wrapped + "The VoiceOver cursor is on the end of a table, a stop of its own after the table's last cell: VO+ArrowRight goes on past it, VO+ArrowLeft back into the table. " + voHandled)
			}
			if !voLandmarkNode(t, s.n) {
				return msg(wrapped + "The VoiceOver cursor is on the end of a list, a stop of its own after the list's last item: VO+ArrowRight goes on past it, VO+ArrowLeft back into the list. " + voHandled)
			}
			return msg(wrapped + "The VoiceOver cursor is on the end of a landmark, a stop of its own after the landmark's last item: VO+ArrowRight goes on past it, VO+ArrowLeft back into the landmark. " + voHandled)
		}
		if err := moveTo(stops[next].n); err != nil {
			return nil, err
		}
		return msg(wrapped + onGroup(stops[next].n) + voHandled)
	case shiftOnly && (k.base == "Home" || k.base == "End"),
		cmdOnly && (k.base == "Home" || k.base == "End"):
		all := voDropFlatGroups(t, voFlatGrouped(t, t.root, nil, tableGrouped))
		// The first or last item of the web page. VO-Command-Home /
		// End ("Move to the top of a window", "to the lower-right of a
		// window") are the same in a web page.
		if len(all) == 0 {
			return msg("There are no items in the web page: " + voHandled)
		}
		n := all[0]
		if k.base == "End" {
			n = all[len(all)-1]
		}
		if err := moveTo(n); err != nil {
			return nil, err
		}
		return msg(onGroup(n) + voHandled)
	case shiftOnly && (k.base == "ArrowRight" || k.base == "ArrowLeft"):
		// Navigating without automatically interacting with a group: the
		// next or previous item at this level.
		next := pos + 1
		if k.base == "ArrowLeft" {
			next = pos - 1
			if pos < 0 {
				next = -1
			}
		}
		wrapped := ""
		if next < 0 || next >= len(level) {
			edge := "last"
			if k.base == "ArrowLeft" {
				edge = "first"
			}
			// Allow cursor wrapping (vonav.go): on to the first / last item here.
			if next = voWrapTo(a, len(level), k.base == "ArrowRight"); next < 0 {
				sayVO(a, voSoundBoundary)
				return msg(fmt.Sprintf("The VoiceOver cursor is at the %s item here: it didn't move (%s). %s", edge, voSoundPhrase(a, "VoiceOver plays its boundary sound", "VoiceOver says nothing"), voHandled))
			}
			wrapped = fmt.Sprintf("The VoiceOver cursor was at the %s item here: it wrapped around (%s). ", edge, voWrapCue(a))
		}
		if err := moveTo(level[next]); err != nil {
			return nil, err
		}
		return msg(wrapped + onGroup(level[next]) + voHandled)
	case plainMods && (k.base == "Home" || k.base == "End"):
		if len(level) == 0 {
			return msg("There are no items here: " + voHandled)
		}
		n := level[0]
		if k.base == "End" {
			n = level[len(level)-1]
		}
		if err := moveTo(n); err != nil {
			return nil, err
		}
		return msg(voHandled)
	case shiftOnly && k.base == "ArrowDown":
		if item < 0 || voTreeKind(t, item) != voGroup {
			return msg("The item under the VoiceOver cursor isn't a group or a control VoiceOver interacts with (a slider, stepper, splitter or text field): there is nothing to interact with. " + voHandled)
		}
		// Before moveTo, which notes the item's hint after it.
		sayVO(a, voSoundInteract)
		if err := moveTo(voItems(t, item)[0]); err != nil {
			return nil, err
		}
		if voMathOf(t, item) >= 0 {
			return msg("VoiceOver is interacting with the math: VO+ArrowRight / VO+ArrowLeft step through its parts without leaving it, VO+Shift+ArrowDown on a part with parts of its own goes one level deeper, VO+Shift+ArrowUp goes back out. " + voHandled)
		}
		if voGroupingList(t, item) {
			return msg("VoiceOver is interacting with the list (it navigates by grouping items): VO+ArrowRight / VO+ArrowLeft move through its items without leaving it, VO+ArrowRight on its last saying it reached the list's end; VO+Shift+ArrowUp stops interacting. " + voHandled)
		}
		return msg("VoiceOver is interacting with the group: VO+Shift+ArrowRight / VO+Shift+ArrowLeft move among its items without leaving it, VO+Shift+ArrowUp stops interacting. " + voHandled)
	case shiftOnly && k.base == "ArrowUp":
		if item < 0 || len(stack) == 0 {
			// At the page's top level: out of the web area, to the level
			// of Chrome's window (vowindow.go).
			return voExitWebArea(a, cur, false)
		}
		g := stack[len(stack)-1]
		sayVO(a, voSoundStopInteracting)
		voSetItem(cur, t, g)
		if _, err := voFocus(a, t, g); err != nil {
			return nil, err
		}
		w := voRoleWords(a, t, g)
		if w == "" && voMathOf(t, g) >= 0 {
			// A part of a math with parts of its own (a fraction, root, row),
			// which the hint calls a group: low confidence.
			w = "group"
		}
		if w != "" {
			sayVOOwn(a, "out of "+w)
		}
		return msg(voHandled)
	case plainMods && k.base == "Space":
		if item < 0 {
			return msg("The VoiceOver cursor isn't on an item: nothing happened. " + voHandled)
		}
		if err := voActivate(a, t, voSortButtonIn(cur, t, item)); err != nil {
			return nil, err
		}
		return msg("VoiceOver performed the default action of the item under the VoiceOver cursor (a click, or focus for a text field). " + voHandled)
	case shiftOnly && k.base == "Space":
		// "Click the mouse", pressed again right after "Double-click the
		// mouse" (VO-Shift-Space-Space): a real click, with pointer
		// events, at the item's centre.
		if item < 0 {
			return msg("The VoiceOver cursor isn't on an item: there was nothing to click. " + voHandled)
		}
		count := min(cur.repeats+1, 2)
		clicked, err := voMouseClick(a, t, item, count)
		if err != nil {
			return nil, err
		}
		if !clicked {
			return msg("The item under the VoiceOver cursor has no place on the screen: VoiceOver didn't click. " + voHandled)
		}
		if count == 2 {
			return msg("VoiceOver double-clicked the mouse at the centre of the item under the VoiceOver cursor (real pointer events; the pointer stays there). It says nothing itself. " + voHandled)
		}
		return msg("VoiceOver clicked the mouse at the centre of the item under the VoiceOver cursor (real pointer events, unlike VO+Space; the pointer stays there; VO+Shift+Space again right away double-clicks). It says nothing itself. " + voHandled)
	case plainMods && (k.base == "Enter" || k.base == "Return"):
		// "Select a menu or list item".
		if el < 0 || !voSelectRoles[t.nodes[el].role] {
			return msg("The item under the VoiceOver cursor isn't a menu or list item: nothing was selected. " + voHandled)
		}
		if err := voActivate(a, t, el); err != nil {
			return nil, err
		}
		return msg("VoiceOver selected (clicked) the menu or list item under the VoiceOver cursor. It says nothing itself: what the page does is heard as any change. " + voHandled)
	case plainMods && (k.base == "Backslash" || k.base == `\`):
		// "Open or close a disclosure triangle": a <summary>, or anything
		// with aria-expanded, clicked.
		if el < 0 {
			return msg("The VoiceOver cursor isn't on an item: there is no disclosure triangle to open or close. " + voHandled)
		}
		fe := voElement(a, t, el)
		if t.nodes[el].role != "DisclosureTriangle" && (fe == nil || fe.Expanded == nil) {
			return msg("The item under the VoiceOver cursor isn't a disclosure triangle (a <summary>, or an element with aria-expanded): nothing happened. " + voHandled)
		}
		if err := voActivate(a, t, el); err != nil {
			return nil, err
		}
		return msg("VoiceOver opened or closed the disclosure triangle under the VoiceOver cursor (it clicked it); its new state is heard as any change. " + voHandled)
	case cmdOnly && (k.base == "Slash" || k.base == "/"):
		// "Read additional content, when available": Chromium's custom
		// content, the description from aria-describedby or
		// aria-description.
		if el < 0 {
			return msg("The VoiceOver cursor isn't on an item: there is no more content to read, and nothing was said. " + voHandled)
		}
		c := preset.VoiceOverCustomContent(voItemElement(a, t, el))
		if c == "" {
			return msg("The item under the VoiceOver cursor has no more content (no aria-describedby or aria-description): nothing was said. " + voHandled)
		}
		sayVO(a, preset.VoiceOverCustomContentLabel, c)
		return msg("VoiceOver read the item's additional content (its custom content, labelled as Chromium labels it). " + voHandled)
	case shiftOnly && strings.EqualFold(k.base, "l"):
		// "Describe an image or photo": real VoiceOver describes the
		// image with Apple Intelligence (Apple's VoiceOver
		// Recognition category); the simulation has no vision model and
		// says its accessible name. The image recognition menu's Image
		// Description runs this too (vorecognition.go).
		if el < 0 || !voIsImage(t.nodes[el].role) {
			return msg("The item under the VoiceOver cursor isn't an image: there was nothing to describe, and nothing was said. " + voHandled)
		}
		d := collapseSpace(t.nodes[el].name)
		if d == "" {
			d = voWords["noImageDescription"]
		}
		sayVO(a, d)
		return msg("VoiceOver described the image under the VoiceOver cursor. Real VoiceOver describes the image with Apple Intelligence (less detailed with On-Device Mode on; Apple doesn't say whether the alt text is left out or read too). The simulation has no vision model and said the image's accessible name instead (the words for an image without one are an approximation). " + voHandled)
	case cmdOnly && k.base == "Space":
		// "Open the Actions menu".
		if el < 0 {
			return msg("The VoiceOver cursor isn't on an item: there are no actions, and the Actions menu didn't open. " + voHandled)
		}
		fe := voElement(a, t, el)
		acts := voActionsOf(t.nodes[el].role, voIsSelect(t, el), fe)
		if len(acts) == 0 || t.nodes[el].backend == 0 {
			return msg("The item under the VoiceOver cursor has no actions: VoiceOver's Actions menu didn't open, and nothing was said. " + voHandled)
		}
		items, targets := voActionItems(acts, fe)
		m := &voMenu{url: a.page.URL(), lists: []voList{{name: voWords["actions"], items: items}}, actions: acts, target: t.nodes[el].backend, targets: targets}
		a.vo.menu = m
		voFilter(m)
		sayVO(a, m.lists[0].name, voSelected(m))
		return msg(fmt.Sprintf("VoiceOver opened its Actions menu for the item under the VoiceOver cursor (%s): ArrowUp / ArrowDown move through it, Return performs the action, Escape closes. Keys go to it, not the page.", voCount(m)))
	case plainMods && k.base == "a":
		from := 0
		if item >= 0 {
			from = max(slices.Index(all, item), 0)
		}
		scroll := voScrollReader(a, t)
		start, read := len(a.said), voReadOnce(t, all[from:])
		voReadAttrsAll(a, t, read, func(n int) {
			voSayItem(a, t, n, voSpeak(a, t, n))
			scroll(n) // the cursor moves onto each item as it reads it
		})
		voNoteReading(a, t, read, start) // fast forward and rewind go on from it (vosection.go)
		if len(all) > from {
			voSetItem(cur, t, all[len(all)-1])
			voReadingMoved(a, cur, t) // cut off in the batch, it goes back (vosection.go)
		}
		return msg("VoiceOver read from the VoiceOver cursor to the end; the cursor is on the last item read (cut off in the same batch, on the item it was reading). " + voHandled)
	case plainMods && k.base == "b":
		// From the beginning of the web page to the cursor's item, which
		// stays where it is.
		to := slices.Index(all, item)
		if item < 0 || to < 0 {
			return msg("The VoiceOver cursor is at the top of the web page: there is nothing before it to read. " + voHandled)
		}
		start, read := len(a.said), voReadOnce(t, all[:to+1])
		for _, n := range read {
			voSayItem(a, t, n, voSpeak(a, t, n))
		}
		voNoteReading(a, t, read, start) // fast forward and rewind go on from it (vosection.go)
		return msg("VoiceOver read from the top of the web page to the VoiceOver cursor, which stayed where it was. " + voHandled)
	case cmdOnly && (k.base == "PageDown" || k.base == "PageUp"):
		forward := k.base == "PageDown"
		said, ok := voSentenceStep(t, cur, all, item, forward)
		dir := map[bool]string{true: "next", false: "previous"}[forward]
		if !ok {
			sayVO(a, voSoundNotFound)
			return msg(fmt.Sprintf("There is no %s sentence in the web page: %s, its cursor stayed. %s", dir, voSoundPhrase(a, "VoiceOver plays a sound and says nothing", "VoiceOver says nothing"), voHandled))
		}
		// The link's tone or pitch marker an item of its own, as VO-S has
		// it (voTextCommand).
		sayVO(a, voSplitTones(said)...)
		return msg(fmt.Sprintf("VoiceOver read the %s sentence (past the paragraph's last, its cursor moves on to the next item outside it). %s", dir, voHandled))
	case shiftOnly && (k.base == "PageDown" || k.base == "PageUp"):
		// "Read the next / previous paragraph", as VO-P splits it: the
		// cursor goes to its first item, without focusing it.
		forward := k.base == "PageDown"
		n, ok := voParagraphStep(t, all, item, forward)
		dir := map[bool]string{true: "next", false: "previous"}[forward]
		if !ok {
			sayVO(a, voSoundBoundary)
			return msg(fmt.Sprintf("There is no %s paragraph in the web page: the VoiceOver cursor didn't move (%s). %s", dir, voSoundPhrase(a, "VoiceOver plays its boundary sound", "VoiceOver says nothing"), voHandled))
		}
		voSetItem(cur, t, n)
		cur.cell = voCellPlace(a, t, n)
		sayVO(a, voCommandInLang(a, t, n, "p", 0, voTextCommand(a, t, n, "p", 0))...)
		return msg(fmt.Sprintf("VoiceOver read the %s paragraph; its cursor is on the paragraph's first item. %s", dir, voHandled))
	case shiftOnly && strings.EqualFold(k.base, "a"):
		// "Select all text in the VoiceOver cursor": in a focused text field
		// all its text, echoed as any selection change; else the item's
		// text in the page.
		if voiceOverEditing(a) && el >= 0 && t.nodes[el].backend != 0 && t.nodes[el].backend == voFocusID(a) {
			before := voiceOverStart(a, true)
			if err := callOnFocus(a, voSelectFieldJS, new(any)); err != nil {
				return nil, err
			}
			a.cdp.Send("Runtime.releaseObjectGroup", map[string]any{"objectGroup": reportGroup}) //nolint:errcheck // best-effort cleanup
			voiceOverEnd(a, before, false, false)
			return msg("VoiceOver selected all the text in the focused text field (it echoes what the selection added). " + voHandled)
		}
		if item < 0 {
			return msg("The VoiceOver cursor isn't on an item: there was no text to select, and nothing was said. " + voHandled)
		}
		text, err := voSelectItem(a, t, item)
		if err != nil {
			return nil, err
		}
		said := voiceOverWordText(voSpeechOf(a), []rune(text))
		if len(said) == 0 {
			return msg("The item under the VoiceOver cursor has no text: nothing was selected, and nothing was said. " + voHandled)
		}
		sayVO(a, append(said, voiceOverSelectionWords[voiceOverSelected])...)
		return msg("VoiceOver selected the text of the item under the VoiceOver cursor in the page. " + voHandled)
	case plainMods && strings.Contains("lpswc", k.base) && len(k.base) == 1:
		if item < 0 {
			return msg("The VoiceOver cursor isn't on an item yet: nothing to read. " + voHandled)
		}
		if k.base == "l" {
			voReadAttrs(a, t, item)
		}
		// A text field's own text, not its label (vocontrol.go).
		if m, ok := voFieldTextCommand(a, t, item, k.base, cur); ok {
			return msg(m)
		}
		sayVO(a, voCommandInLang(a, t, item, k.base, cur.repeats, voTextCommand(a, t, item, k.base, cur.repeats))...)
		return msg(voHandled)
	case plainMods && k.base == "t":
		// "Speak text attributes": those of the text nearest the cursor
		// (voattributes.go).
		if item < 0 {
			return msg("The VoiceOver cursor isn't on an item yet: there is no text whose attributes to speak, and nothing was said. " + voHandled)
		}
		f := voFormatOf(a, t, item, true)
		if f == nil {
			return msg("VoiceOver couldn't read the text attributes at the VoiceOver cursor: nothing was said. " + voHandled)
		}
		if !f.SpellingError && voChromeMisspelled(a, t, item) {
			f.SpellingError = true // Chrome's own spell checker's marker
		}
		sayVOOwn(a, voAttributesSpeech(*f))
		return msg("VoiceOver spoke the text attributes of the text at the VoiceOver cursor (its size, bold, italic, underline, strikethrough, a colour other than black, a spelling error; Chromium gives VoiceOver no font name). " + voHandled)
	case plainMods && (k.base == "ArrowUp" || k.base == "ArrowDown") && t.grouping:
		// Navigate webpages by Grouping items: movement "in any
		// direction", to the group above or below on the screen
		// (voGroupingVertical), off a table's cells and a control
		// VoiceOver interacts with, as below.
		down := k.base == "ArrowDown"
		dir := map[bool]string{true: "below", false: "above"}[down]
		n, ok, wrapped := voGroupingVertical(a, t, voDropFlatGroups(t, voFlatGrouped(t, t.root, nil, tableGrouped)), item, down)
		if !ok {
			sayVO(a, voSoundBoundary)
			return msg(fmt.Sprintf("There is no group %s the VoiceOver cursor on the screen: it didn't move (%s). %s", dir, voSoundPhrase(a, "VoiceOver plays its boundary sound", "VoiceOver says nothing"), voHandled))
		}
		cue := ""
		if wrapped {
			cue = voWrapCue(a) // before the group is said
		}
		if err := moveTo(n); err != nil {
			return nil, err
		}
		if wrapped {
			edge := map[bool]string{true: "last", false: "first"}[down]
			return msg(fmt.Sprintf("The VoiceOver cursor was at the %s group on the screen: it wrapped around (%s). %s%s", edge, cue, onGroup(n), voHandled))
		}
		return msg(fmt.Sprintf("VoiceOver moved its cursor to the group %s, by its place on the screen (it navigates by grouping items). %s%s", dir, onGroup(n), voHandled))
	case plainMods && (k.base == "ArrowUp" || k.base == "ArrowDown"):
		// "Move the VoiceOver cursor up / down", off a table's cells
		// (votable.go) and a control VoiceOver interacts with
		// (vocontrol.go). VoiceOver Utility navigates webpages by DOM order
		// by default, where "moving up and down in DOM mode is based on
		// items included in the VoiceOver rotor": VO-Down / Up go to the
		// next / previous item of the rotor's current list, as VO-Command-
		// ArrowDown / ArrowUp do. Before a list is chosen, the first
		// (Headings), and with none that way the not-found sound VoiceOver's
		// other jumps play: Apple says neither, low confidence.
		buf, err := voBuf(a)
		if err != nil {
			return nil, err
		}
		res, err := voRotorStep(a, buf, k.base == "ArrowDown", true)
		if err != nil {
			return nil, err
		}
		return msg(res + " " + voHandled)
	case plainMods && k.base == "j":
		// "Jump to a linked item": the first of Chromium's
		// AXLinkedUIElements.
		if el < 0 {
			sayVO(a, voSoundNotFound)
			return msg("The VoiceOver cursor isn't on an item: there is no linked item to jump to (" + voSoundPhrase(a, "VoiceOver plays a sound and says nothing", "VoiceOver says nothing") + "). " + voHandled)
		}
		target, err := voLinkedItem(a, t, el, all)
		if err != nil {
			return nil, err
		}
		if target < 0 {
			sayVO(a, voSoundNotFound)
			return msg("The item under the VoiceOver cursor has no linked item (no aria-controls or aria-flowto target, in-page link target or radio group): " + voSoundPhrase(a, "VoiceOver plays a sound and says nothing", "VoiceOver says nothing") + ", its cursor stayed. " + voHandled)
		}
		if err := moveTo(target); err != nil {
			return nil, err
		}
		return msg("VoiceOver moved its cursor to the linked item. " + onGroup(target) + voHandled)
	case voGestureID(k) == "vo+fn+shift+f4":
		// "Move the VoiceOver cursor to the keyboard focus".
		if f := voFocused(a); f == nil || f.NodeID == 0 {
			said, err := voDescribeFocus(a)
			if err != nil {
				return nil, err
			}
			cur.item, cur.backend, cur.cell, cur.area, cur.context = "", 0, nil, "", nil
			sayVO(a, said...)
			return msg("Nothing has keyboard focus: the VoiceOver cursor went to the web area. " + voHandled)
		}
		n, ok := t.byBackend[voFocusID(a)]
		if ok {
			n, _ = voLocate(t, n)
		}
		if !ok || n < 0 {
			return msg("VoiceOver couldn't find the item with keyboard focus among its items: its cursor stayed, and nothing was said. " + voHandled)
		}
		voSetItem(cur, t, n)
		before, place := cur.cell, voCellPlace(a, t, n)
		cur.cell = place
		voSayItem(a, t, n, voSpeakAfter(a, t, n, before))
		return msg("VoiceOver moved its cursor to the item with keyboard focus. " + voHandled)
	case voGestureID(k) == "vo+fn+cmd+f4":
		// "Move the keyboard focus to the VoiceOver cursor", whether cursor
		// tracking is on or off.
		n := item
		if n >= 0 && !t.nodes[n].focusable {
			n = el
		}
		if n < 0 || !t.nodes[n].focusable || t.nodes[n].backend == 0 {
			return msg("The item under the VoiceOver cursor can't take keyboard focus: focus stayed where it was, and nothing was said. " + voHandled)
		}
		if f := voFocused(a); f != nil && f.NodeID == t.nodes[n].backend {
			return msg("Keyboard focus is on the item under the VoiceOver cursor already: nothing changed. " + voHandled)
		}
		if _, err := voFocusBackend(a, t.nodes[n].backend); err != nil {
			return nil, err
		}
		cur.focus = 0
		return msg("VoiceOver moved keyboard focus to the item under the VoiceOver cursor (the focus change is heard as any is). " + voHandled)
	case voGestureID(k) == "vo+fn+shift+f5":
		// "Move the VoiceOver cursor to the mouse pointer": the item under
		// it, said (focused when it can take focus) as any move.
		x, y := voPointer(a)
		n, area, err := voPointerItem(a, t, x, y)
		if err != nil {
			return nil, err
		}
		if n < 0 {
			said, err := voAreaSpeech(a, t, area)
			if err != nil {
				return nil, err
			}
			cur.item, cur.backend, cur.cell, cur.area, cur.context = "", 0, nil, "", nil
			if area >= 0 {
				cur.area = t.nodes[area].id
			}
			sayVO(a, said...)
			return msg(fmt.Sprintf("No item is under the mouse pointer (at %.0f, %.0f in the page): the VoiceOver cursor went to the web area (a child frame's: VO+ArrowRight goes on into it). %s", x, y, voHandled))
		}
		if err := moveTo(n); err != nil {
			return nil, err
		}
		return msg("VoiceOver moved its cursor to the item under the mouse pointer. " + onGroup(n) + voHandled)
	case voGestureID(k) == "vo+fn+cmd+f5":
		// "Move the mouse pointer to the VoiceOver cursor": a real pointer
		// move to its item's centre (mouseover, mouseenter), no click.
		at := voPointerTarget(t, cur, item)
		if at < 0 {
			return msg("The VoiceOver cursor isn't on an item: the mouse pointer stayed where it was. " + voHandled)
		}
		x, y, ok := voItemCentre(a, t, at)
		if !ok {
			return msg("The item under the VoiceOver cursor has no place on the screen: the mouse pointer stayed where it was. " + voHandled)
		}
		if err := mouseOf(a).Move(x, y); err != nil {
			return nil, err
		}
		voPointerMoved(a, x, y)
		return msg(fmt.Sprintf("VoiceOver moved the mouse pointer to the centre of the item under the VoiceOver cursor (%.0f, %.0f in the page: real pointer events, mouseover and mouseenter, no click; NVDA's mouse tracking doesn't hear it). It says nothing itself: what the page does is heard as any change. %s", x, y, voHandled))
	case voGestureID(k) == "vo+shift+cmd+space":
		// "Perform a sticky mouse down or mouse up".
		s, err := voStickyMouse(a, cur, t, voPointerTarget(t, cur, item))
		if err != nil {
			return nil, err
		}
		return msg(s)
	case voIsDragKey(k):
		// "Mark an item for drag and drop" (VO-Comma) and the drops
		// (VO-Period, VO-Less Than, VO-Greater Than; vodragdrop.go).
		s, _, err := voDragKey(a, cur, t, voPointerTarget(t, cur, item), k)
		if err != nil {
			return nil, err
		}
		return msg(s)
	case shiftOnly && k.base == "m":
		// "Open a shortcut menu" (AXShowMenu, Chromium's kShowContextMenu):
		// a contextmenu event at the item, as a right-click gives, then
		// Chrome's own menu for the item unless the page cancelled it
		// (chromeui.go). On a pop-up button or a <select> AXShowMenu is
		// the default action instead (voShowsMenuByPress): VO-Space's
		// press, which opens it, and no contextmenu event.
		if el < 0 || t.nodes[el].backend == 0 {
			return msg("The VoiceOver cursor isn't on an item: there was no shortcut menu to open. " + voHandled)
		}
		if voShowsMenuByPress(t.nodes[el].role, voIsSelect(t, el), voElement(a, t, el)) {
			if err := voActivate(a, t, el); err != nil {
				return nil, err
			}
			return msg("VoiceOver pressed the pop-up button or <select> under the VoiceOver cursor, as VO+Space does (AXShowMenu on a pop-up button is its default action: no contextmenu event fired, and Chrome's context menu didn't open). It says nothing itself: the menu that opens is heard as any change. " + voHandled)
		}
		s, err := voShowMenu(a, t.nodes[el].backend)
		if err != nil {
			return nil, err
		}
		return msg(s + " " + voHandled)
	case shiftOnly && k.base == "w":
		// "Read the visible contents of the window": the items with a box
		// in the viewport, as VO-A reads them; the cursor stays.
		var visible []int
		for _, n := range voVisibleItems(a, t, voReadOnce(t, all)) {
			visible = append(visible, n)
			voSayItem(a, t, n, voSpeak(a, t, n))
		}
		if len(visible) == 0 {
			return msg("Nothing in the web page is in view: VoiceOver read nothing. " + voHandled)
		}
		return msg("VoiceOver read the items in view in the window, in reading order; its cursor stayed where it was. " + voHandled)
	}
	return msg("VoiceOver command not simulated: VoiceOver has no command for this key here (" + voCommands + "): nothing happened, and it didn't reach the page.")
}

// voGestureID names VO key k one way, lower-cased, its modifiers in a fixed
// order ("vo+fn+shift+f4"), Fn with a number key named as its function key:
// for telling repeated presses, and VoiceOver's report commands apart.
func voGestureID(k key) string {
	base := strings.ToLower(k.base)
	if base == "semicolon" {
		base = ";"
	}
	if strings.HasPrefix(base, "digit") && len(base) == 6 {
		base = base[5:]
	} else if strings.HasPrefix(base, "key") && len(base) == 4 {
		base = base[3:]
	}
	// Fn with a number key is its function key (VO-Fn-3 for VO-Fn-F3).
	if k.fn && len(base) == 1 && base[0] >= '0' && base[0] <= '9' {
		base = "f" + base
		if base == "f0" {
			base = "f10"
		}
	}
	parts := []string{"vo"}
	for _, m := range []struct {
		on   bool
		name string
	}{{k.fn, "fn"}, {k.ctrl, "ctrl"}, {k.alt, "alt"}, {k.shift, "shift"}, {k.cmd || k.meta, "cmd"}, {k.nvda, "nvda"}} {
		if m.on {
			parts = append(parts, m.name)
		}
	}
	return strings.Join(append(parts, base), "+")
}

// voFocus focuses item n when it is focusable and isn't focused: keyboard
// focus follows the VoiceOver cursor (voCursorFocus). It reports whether
// focus moved, its announcement then saying the item. While cursor tracking
// is off (VO-Shift-Fn-F3) focus stays where it is.
func voFocus(a *announcer, t *voTree, n int) (bool, error) {
	node := t.nodes[n]
	if !node.focusable || node.backend == 0 || !voTracking(a) {
		return false, nil
	}
	moved, err := voCursorFocus(a, node.backend)
	if err != nil {
		return false, err
	}
	voCursorOf(a).focus = 0 // the cursor is there already
	return moved, nil
}

// voCursorFocus is voFocusBackend for the VoiceOver cursor moving onto the
// element: its focus change is spoken as the cursor reads the item
// (announcer.voByCursor), a link's name before "link", where Tab onto it
// says "link" first.
func voCursorFocus(a *announcer, id int) (bool, error) {
	was := a.voByCursor
	a.voByCursor = true
	defer func() { a.voByCursor = was }()
	return voFocusBackend(a, id)
}

// voFocusBackend focuses the element with backendDOMNodeId id unless it is
// focused, and reports whether it did. The focus change is announced as any
// is, by both readers (as the rotor's jumps are), along with anything else
// it sets off (a live region a focus handler updates): VoiceOver's own
// words for the item would only repeat it.
func voFocusBackend(a *announcer, id int) (bool, error) {
	if f := voFocused(a); f != nil && f.NodeID == id {
		return false, nil
	}
	if page := voPageFocus(a); page != nil && page.NodeID == id {
		return false, nil // the host is focused already (its inner field is VoiceOver's focus)
	}
	obj, err := resolveBackend(a.cdp, id, voGroupName)
	if err != nil || obj == "" {
		return false, err
	}
	defer a.cdp.Send("Runtime.releaseObjectGroup", map[string]any{"objectGroup": voGroupName}) //nolint:errcheck // best-effort cleanup
	var out map[string]any
	if err := cdpSend(a.cdp, "Runtime.callFunctionOn", map[string]any{
		"objectId":            obj,
		"functionDeclaration": focusJS,
		"returnByValue":       true,
	}, &out); err != nil {
		return false, err
	}
	host := 0 // the element the page's focus was on, as VoiceOver heard of it
	if was := voHeard(a); was != nil {
		host = was.NodeID
	}
	processLocked(a) // its focus event speaks it
	f, page := voFocused(a), voPageFocus(a)
	if page != nil && page.NodeID == id {
		return true, nil // focus speech said the element itself
	}
	if f == nil || f.NodeID != id {
		return false, nil
	}
	// Focus reaching a date, time or media element speaks the element, not
	// the field or control inside it Chrome focused (preset.AnnounceWith):
	// only a move inside the element it was on already spoke id. Focus
	// inside a web component's shadow root speaks the inner element, id,
	// itself (preset.VoiceOverFocus).
	return page == nil || page.NVDAFocus == nil || page.ComponentFocus || page.NodeID == host, nil
}

// voGroupName is the CDP object group of the VoiceOver cursor's element
// references.
const voGroupName = "aclio-voiceover"

// voElement is what Chromium says of element node n, as an object alone
// (no context, no active descendant); nil when it can't be read.
func voElement(a *announcer, t *voTree, n int) *preset.FocusedElement {
	return voElementWith(a, t, n, nil)
}

// voElementWith is voElement, calling with on the element's object and what
// was read of it while the object is still held (nil for none), so a second
// read needs no new reference.
func voElementWith(a *announcer, t *voTree, n int, with func(obj string, fe *preset.FocusedElement)) *preset.FocusedElement {
	node := t.nodes[n]
	if node.backend == 0 {
		return nil
	}
	obj, err := resolveBackend(a.cdp, node.backend, voGroupName)
	if err != nil || obj == "" {
		return nil
	}
	defer a.cdp.Send("Runtime.releaseObjectGroup", map[string]any{"objectGroup": voGroupName}) //nolint:errcheck // best-effort cleanup
	fe, err := focusedOf(a.cdp, obj)
	if err != nil || fe == nil {
		return nil
	}
	// Chrome's image annotation (voimage.go), then VoiceOver's custom label
	// (volabel.go).
	fe = voLabelOnly(a, voImageOfIn(voLocaleOf(a), t, n, fe))
	if with != nil {
		with(obj, fe)
	}
	fe.Context, fe.ActiveDescendant, fe.VoiceOverDescriptionList = nil, nil, nil
	return fe
}

// voSpeak is what VoiceOver says for item n: a static text's text, an
// element as preset.Announce words it (name, value, states, role,
// position, description), a leaf with no name of its own named by its text,
// a list group with its count after its role ("list", "2 items").
func voSpeak(a *announcer, t *voTree, n int) []string {
	return voSpeakAfter(a, t, n, nil)
}

// voSpeakAfter is voSpeak after before, the table cell VoiceOver spoke
// before (nil for none): a cell says its column's header only when the
// column changed, its row's only when the row did, as focus speech does.
func voSpeakAfter(a *announcer, t *voTree, n int, before *preset.BrowseTableCell) []string {
	node := t.nodes[n]
	if node.role == "StaticText" {
		if m := voGroupItemMarker(t, n); m != "" {
			return []string{m, voStaticText(t, n)}
		}
		return []string{voStaticText(t, n)}
	}
	if said := voGroupingSpeech(t, n); said != nil {
		return said
	}
	if node.role != voMathRole && voMathOf(t, n) >= 0 {
		// A part of a <math>, VO-Shift-Down interacting with it: its words
		// as its place has them ("squared"; vomath.go).
		if w := voMathPartWords(t, n); w != "" {
			return []string{w}
		}
	}
	if voLabelledOptGroup(t, n) {
		// TetraLogical: "the label content is announced as "dimmed"".
		return preset.VoiceOverOptGroupWords(collapseSpace(node.name))
	}
	if w := voRunWord(t, n); w != "" && !node.focusable && voTreeKind(t, n) == voLeaf {
		// A deletion, insertion, highlight, … in running text: its word,
		// then its text ("deletion", "$10").
		if s := voTreeText(t, n); s != "" {
			return []string{w, s}
		}
	}
	var marker []string // a list item's marker, said first
	if node.role == "listitem" && voTreeKind(t, n) == voLeaf {
		if m := voListMarker(t, n); m != "" {
			marker = []string{m}
		}
	}
	fe := voElementWith(a, t, n, nil)
	if fe != nil && node.role == voMathRole {
		// "math", then its expression in words (vomath.go).
		fe.VoiceOverMath = voMathExpr(voTreeMath{t}, n)
	}
	if fe == nil {
		if s := collapseSpace(node.name); s != "" {
			return append(marker, s)
		}
		if s := voTreeText(t, n); s != "" {
			return append(marker, s)
		}
		return marker
	}
	if fe.Name == nil || strings.TrimSpace(*fe.Name) == "" {
		// An image Chrome gives its prompt as its name has it already
		// (voImageOf); a silently eligible one is said by its URL tail, as
		// any unnamed image (voImageURLName), with its role word "Unlabeled
		// graphic": Chromium's accessibilityLabel gives the tail for a
		// kSilentlyEligibleForAnnotation image, its
		// accessibilityRoleDescription the role word (medium confidence
		// for the two together).
		switch {
		case voTreeKind(t, n) == voLeaf && !voControlRoles[node.role]:
			if s := voTreeText(t, n); s != "" {
				fe.Name = &s
			}
		case voIsImage(node.role):
			if s := voImageURLName(node); s != "" {
				fe.Name = &s
			}
		}
	}
	words := voCursorAnnounce(a, fe, nil)
	if before != nil {
		words = voCursorAnnounce(a, fe, &preset.FocusedElement{TableCell: before})
	}
	if (node.role == "list" || node.role == "DescriptionList") && voTreeKind(t, n) == voGroup {
		words = append(words, voItemCount(voListItemCount(t, n)))
	}
	if node.role == "Iframe" && (fe.Name == nil || strings.TrimSpace(*fe.Name) == "") {
		// An untitled frame: "frame" and its number among the frames the cursor
		// stops at.
		if i := slices.Index(words, voFrameWord); i >= 0 {
			words[i] = voFrameWord + " " + strconv.Itoa(voFrameNumber(t, n))
		}
	}
	return append(marker, words...)
}

// voFrameWord is VoiceOver's role word for an <iframe> (preset's
// voChromeRoleWords).
const voFrameWord = "frame"

// voFrameNumber is the 1-based number of Iframe node n among the iframes of
// t that the cursor can stop at (not ignored, with content), in document
// order (child frames' own iframes included), which VoiceOver says after
// "frame" for an untitled one. TetraLogical (Chrome 139, macOS 15.5)
// records "'frame' + the frame number" but not how the number is said:
// "frame 2" is low confidence, kept here alone so it can be corrected.
func voFrameNumber(t *voTree, n int) int {
	count, found := 0, false
	var walk func(int)
	walk = func(i int) {
		if found {
			return
		}
		if t.nodes[i].role == "Iframe" && (i == n || !t.nodes[i].ignored && voTreeKind(t, i) == voGroup) {
			count++
			if i == n {
				found = true
				return
			}
		}
		for _, c := range t.nodes[i].children {
			walk(c)
		}
	}
	if t.root >= 0 {
		walk(t.root)
	}
	return count
}

// voListMarker is how VoiceOver reads list item n's marker (Chromium's
// AXListMarker, its text): a bullet as its name ("bullet"), a number as it
// is ("1."); "" for none. TetraLogical heard "bullet" before an unordered
// list item's text with macOS 15.5 and Chrome 139 (medium confidence).
// A nested list's markers are its own items'.
func voListMarker(t *voTree, n int) string {
	var find func(int) int
	find = func(i int) int {
		for _, c := range t.nodes[i].children {
			switch nd := t.nodes[c]; {
			case nd.role == "ListMarker" && !nd.ignored:
				return c
			case nd.role == "list" || nd.role == "listitem":
			default:
				if m := find(c); m >= 0 {
					return m
				}
			}
		}
		return -1
	}
	if m := find(n); m >= 0 {
		return voMarkerOf(t, m)
	}
	return ""
}

// voMarkerOf is how VoiceOver reads ListMarker node m: its text (its name,
// else its static text) as voMarkerWord says it.
func voMarkerOf(t *voTree, m int) string {
	text := strings.TrimSpace(t.nodes[m].name)
	if text == "" {
		var parts []string
		var walk func(int)
		walk = func(i int) {
			for _, c := range t.nodes[i].children {
				if nd := t.nodes[c]; nd.role == "StaticText" && !nd.ignored {
					parts = append(parts, strings.TrimSpace(nd.name))
				} else {
					walk(c)
				}
			}
		}
		walk(m)
		text = strings.TrimSpace(strings.Join(parts, ""))
	}
	return voMarkerWord(text)
}

// voMarkerWord is how VoiceOver says a list marker's text: Chromium's
// bullets (list-style-type disc, circle, square) by their Unicode names,
// as VoiceOver speaks a symbol, anything else (a number, "1.") as it is.
func voMarkerWord(text string) string {
	switch text {
	case "•":
		return "bullet"
	case "◦":
		return "white bullet"
	case "▪":
		return "black small square"
	case "■":
		return "black square"
	}
	return text
}

// voMaxURLBytes is Blink's kMaxStringAttributeLength: AXObject's
// SerializeUnignoredAttributes passes an image's kUrl through
// TruncateAndAddStringAttribute, which cuts it to this many UTF-8 bytes (at
// a character boundary) before Chromium's macOS code reads it
// (third_party/blink/renderer/modules/accessibility/ax_object.cc). CDP's
// url property comes from the same serialised node data, already cut; the
// cut here only guards against a URL that didn't come from Blink.
const voMaxURLBytes = 10000

// voImageURLTail is what Chromium gives VoiceOver as the AXDescription of an
// image whose name is empty (-[AXPlatformNodeCocoa accessibilityLabel],
// ui/accessibility/platform/ax_platform_node_cocoa.mm: "Given an image where
// there's no other title, return the base part of the filename"), from url,
// Blink's kUrl for it (AXNodeObject::Url: an <img>'s
// CompleteURL(ImageSourceURL()), its src or the srcset candidate chosen,
// white space stripped): everything from the URL's last '/' on, the slash
// kept (url.substr(url.rfind('/')), although the comment says "baz.png"),
// the query and fragment kept, nothing percent-decoded; the whole URL when
// it has no '/'; "/" for a path ending in one. So
// "https://example.com/img/red%20apple.png?v=2#x" gives
// "/red%20apple.png?v=2#x". A data: or blob: URL is no exception: Blink
// serialises kUrl whole, cut to voMaxURLBytes, so VoiceOver gets what
// follows its last '/' ("/%3E" for an inline SVG's data: URL, a piece of the
// base64 for a base64 one). TetraLogical heard "file src name + 'image'"
// with macOS 15.5 and Chrome 139. Confidence: medium-high in the string
// Chrome exposes; low in how VoiceOver pronounces it, which here is its
// punctuation setting's as for any text (voiceOverSymbols: at Some, the
// default, "/" is "slash" and "=" "equals"), and in what it makes of a data:
// URL's tail (no recording). "" for no URL. NVDA names images from URLs by
// its own rules (nameForURL), apart from this.
func voImageURLTail(url string) string {
	if len(url) > voMaxURLBytes {
		cut := voMaxURLBytes
		for cut > 0 && !utf8.RuneStart(url[cut]) {
			cut--
		}
		url = url[:cut]
	}
	if i := strings.LastIndexByte(url, '/'); i >= 0 {
		return url[i:]
	}
	return url
}

// voImageURLName is the URL tail (voImageURLTail) VoiceOver reads for node
// nd of VoiceOver's tree in place of an empty name: "" unless it is an image
// to Chromium's isImage (an image role, voIsImage, with no children: a
// <canvas> with fallback content, an <svg> with accessible children get
// nothing) with Blink's kUrl, which only an <img> has (role="img" on a
// <div>, an <svg> or an SVG <image> gets nothing). Whether its name is empty
// is the caller's to check: an image Chrome gives its prompt (eligible for
// annotation, voimage.go) or a custom label (volabel.go) has one.
func voImageURLName(nd voNode) string {
	if !voIsImage(nd.role) || len(nd.children) > 0 || nd.url == "" {
		return ""
	}
	return voImageURLTail(nd.url)
}

// voRoleWords is group n's role as VoiceOver words it ("list", "heading
// level 2"), "" for a role it doesn't speak. A text field's is its role
// word alone, without the "blank" an unnamed, empty one is announced with
// ("out of edit text").
func voRoleWords(a *announcer, t *voTree, n int) string {
	fe := voElement(a, t, n)
	if fe == nil {
		return ""
	}
	if w, ok := preset.VoiceOverNamedRoleWord(derefString(fe.Role), fe.ChromeRole, preset.VoiceOverHeardName(fe.ChromeRole, derefString(fe.Name), preset.NameSourcesFrom(fe.NameSources), fe.DescriptionFrom)); ok && fe.RoleDescription == nil {
		return w // said only with a name ("out of group" for a named video)
	}
	only := preset.FocusedElement{Role: fe.Role, ChromeRole: fe.ChromeRole}
	only.Level, only.RoleDescription, only.HasPopup, only.Autocomplete = fe.Level, fe.RoleDescription, fe.HasPopup, fe.Autocomplete
	only.Multiline = fe.Multiline // "out of text entry area"
	return strings.Join(preset.VoiceOverRoleWords(&only, a.lang, voOptions(a)), " ")
}

// voActivateJS is Chromium's default action (AXPress) on an element: a
// text field is focused, anything else clicked (a simulated click, as
// accessibility gives it, clickElJS: an SVG element too), where
// it is. A native <select> is focused and given the same simulated click
// (AXObject::OnNativeClickAction, then HTMLSelectElement::AccessKeyAction:
// Focus + DispatchSimulatedClick): pointerdown, mousedown (unless
// pointerdown was cancelled), pointerup, mouseup, click. The emulated
// menu's mousedown listener (selectmenu.go) opens the dropdown, or closes
// it when open, as Blink's mousedown default handler does; a page that
// cancels pointerdown or mousedown keeps it shut. A disabled select (in a
// disabled fieldset too: it can't be focused) is clicked as before.
const voActivateJS = `function () {
  const el = this.nodeType === 1 ? this : this.parentElement;
  if (!el) return;
  if (el instanceof HTMLSelectElement && !el.matches(':disabled')) {
    el.focus();
    ` + simulatedClickJS + `
    return;
  }
  const typed = (el.tagName === 'INPUT' && !['checkbox', 'radio', 'button', 'submit', 'reset', 'image', 'file', 'color', 'range'].includes(el.type))
    || el.tagName === 'TEXTAREA' || el.isContentEditable;
  if (typed) { if (el.focus) el.focus(); return; }
  ` + clickElJS + `
}`

// voSortButtonIn is what VO-Space presses with the VoiceOver cursor on
// item n: in a table cell or header (read as one item), the sort button
// VO-Vertical Line moved the cursor to ("then press VO-Space bar"); else n.
// A control that merely keeps focus in the cell isn't pressed.
func voSortButtonIn(cur *voCursor, t *voTree, n int) int {
	if cur.sortButton == 0 || !slices.Contains(cellRoles, t.nodes[n].role) {
		return n
	}
	f, ok := t.byBackend[cur.sortButton]
	if !ok || f == n {
		return n
	}
	for p := t.nodes[f].parent; p >= 0; p = t.nodes[p].parent {
		if p == n {
			return f
		}
	}
	return n
}

// voActivate performs item n's default action (VO-Space): a static text's
// is its element's.
func voActivate(a *announcer, t *voTree, n int) error {
	if n = voElementOf(t, n); n < 0 {
		return nil
	}
	return voCallBackend(a, t.nodes[n].backend, voActivateJS)
}

// voElementOf is item n's element: n, or for a static text (or a node with
// no DOM node) the element around it; -1 for none.
func voElementOf(t *voTree, n int) int {
	for n >= 0 && (t.nodes[n].backend == 0 || t.nodes[n].role == "StaticText") {
		n = t.nodes[n].parent
	}
	return n
}

// voCallBackend calls fn on the element with backendDOMNodeId id, with
// args as its arguments.
func voCallBackend(a *announcer, id int, fn string, args ...any) error {
	return voCallBackendInto(a, id, fn, nil, args...)
}

// voCallBackendInto is voCallBackend with fn's result, returned by value,
// decoded into into (nil to drop it); into is left alone when the element
// is gone.
func voCallBackendInto(a *announcer, id int, fn string, into any, args ...any) error {
	obj, err := resolveBackend(a.cdp, id, voGroupName)
	if err != nil || obj == "" {
		return err
	}
	defer a.cdp.Send("Runtime.releaseObjectGroup", map[string]any{"objectGroup": voGroupName}) //nolint:errcheck // best-effort cleanup
	params := map[string]any{"objectId": obj, "functionDeclaration": fn}
	if into != nil {
		params["returnByValue"] = true
	}
	if len(args) > 0 {
		var list []map[string]any
		for _, v := range args {
			list = append(list, map[string]any{"value": v})
		}
		params["arguments"] = list
	}
	var out struct {
		Result struct {
			Value json.RawMessage `json:"value"`
		} `json:"result"`
	}
	if err := cdpSend(a.cdp, "Runtime.callFunctionOn", params, &out); err != nil {
		return err
	}
	if into == nil || len(out.Result.Value) == 0 {
		return nil
	}
	return json.Unmarshal(out.Result.Value, into)
}

// voItemElement is what Chromium says of element n for VoiceOver: the
// focused element when n has focus (with the active descendant VoiceOver
// reads in it), else n alone; nil when it can't be read.
func voItemElement(a *announcer, t *voTree, n int) *preset.FocusedElement {
	if f := voFocused(a); f != nil && f.NodeID != 0 && f.NodeID == t.nodes[n].backend {
		return voLabelOnly(a, voImageOfIn(voLocaleOf(a), t, n, f)) // a copy when changed: NVDA reads f
	}
	return voElement(a, t, n)
}

// voSelectRoles are the menu and list items VO-Return selects ("Select a
// menu or list item").
var voSelectRoles = map[string]bool{
	"option": true, "MenuListOption": true, "listitem": true, "menuitem": true,
	"menuitemcheckbox": true, "menuitemradio": true, "treeitem": true,
}

// voMouseClick clicks the mouse count times (1, or 2 for a double-click) at
// the centre of item n, as VO-Shift-Space does: scrolled into view, a real
// click with pointer events (the pointer then stays there), unlike
// VO-Space's accessibility press. mods are keys held down for the click
// ("Meta" for VO-Command-Return's Command-click), released after. It reports
// false when n has no box on the screen. NVDA's own mouse tracking doesn't
// hear it: the key is VoiceOver's alone.
func voMouseClick(a *announcer, t *voTree, n, count int, mods ...string) (clicked bool, err error) {
	x, y, found := voItemCentre(a, t, n)
	if !found {
		return false, nil
	}
	voPointerMoved(a, x, y)
	mouse := mouseOf(a)
	if len(mods) > 0 {
		kb := a.page.Keyboard()
		for i, m := range mods {
			if err := kb.Down(m); err != nil {
				for _, held := range mods[:i] {
					_ = kb.Up(held) // best effort: the error is the press's
				}
				return true, err
			}
		}
		defer func() {
			for i := len(mods) - 1; i >= 0; i-- {
				if e := kb.Up(mods[i]); err == nil {
					err = e
				}
			}
		}()
	}
	if count < 2 {
		return true, mouse.Click(x, y)
	}
	// The second click of a double-click: the first press clicked once
	// already.
	if err := mouse.Move(x, y); err != nil {
		return true, err
	}
	if err := mouse.Down(playwright.MouseDownOptions{ClickCount: playwright.Int(count)}); err != nil {
		return true, err
	}
	return true, mouse.Up(playwright.MouseUpOptions{ClickCount: playwright.Int(count)})
}

// voScrollToItem scrolls item n of t (the nearest with a DOM node, for a
// text run) into view if it isn't, as VoiceOver asks Chrome to scroll each
// item its cursor lands on (AXScrollToVisible, "scrolling if necessary"):
// best effort, without moving focus, clicking or saying anything. It
// returns the backendDOMNodeId it scrolled, 0 for none.
func voScrollToItem(a *announcer, t *voTree, n int) int {
	for n >= 0 && t.nodes[n].backend == 0 {
		n = t.nodes[n].parent
	}
	if n < 0 {
		return 0
	}
	id := t.nodes[n].backend
	voScrollBackend(a, id)
	return id
}

// voScrollToBufNode is voScrollToItem for node n of a browse buffer (the
// rotor, Item Chooser, Quick Nav, find, web spot and hot spot moves).
func voScrollToBufNode(a *announcer, buf *vbuf, n int) {
	for n >= 0 && buf.nodes[n].ax.BackendNodeID == 0 {
		n = buf.nodes[n].parent
	}
	if n >= 0 {
		voScrollBackend(a, buf.nodes[n].ax.BackendNodeID)
	}
}

// voScrollBackend scrolls the DOM node with backendDOMNodeId id into view
// if it isn't (DOM.scrollIntoViewIfNeeded), best effort.
func voScrollBackend(a *announcer, id int) {
	if id == 0 || a.cdp == nil {
		return
	}
	_ = cdpSend(a.cdp, "DOM.scrollIntoViewIfNeeded", map[string]any{"backendNodeId": id}, &map[string]any{}) // best effort: a text node may not scroll
}

// voItemCentre is where VoiceOver puts the mouse pointer on item n (the
// nearest with a DOM node): scrolled into view, the centre of its first
// box with an area, in the viewport's CSS pixels; false when it has none.
func voItemCentre(a *announcer, t *voTree, n int) (x, y float64, ok bool) {
	id := voScrollToItem(a, t, n)
	if id == 0 {
		return 0, 0, false
	}
	var res struct {
		Quads [][]float64 `json:"quads"`
	}
	if err := cdpSend(a.cdp, "DOM.getContentQuads", map[string]any{"backendNodeId": id}, &res); err != nil {
		return 0, 0, false // no box: nowhere to put the pointer
	}
	for _, q := range res.Quads {
		if len(q) != 8 {
			continue
		}
		minX, maxX, minY, maxY := q[0], q[0], q[1], q[1]
		for i := 0; i < 8; i += 2 {
			minX, maxX = min(minX, q[i]), max(maxX, q[i])
			minY, maxY = min(minY, q[i+1]), max(maxY, q[i+1])
		}
		if maxX > minX && maxY > minY {
			return (minX + maxX) / 2, (minY + maxY) / 2, true
		}
	}
	return 0, 0, false
}

// voPointerTarget is the node whose box the pointer commands use: the
// cursor's item, or, on a child frame's web area, that area (its box is
// the iframe), -1 for neither.
func voPointerTarget(t *voTree, cur *voCursor, item int) int {
	if item >= 0 || cur.area == "" {
		return item
	}
	if i, ok := t.byID[cur.area]; ok {
		return i
	}
	return -1
}

// voStickyMouse is VO-Command-Shift-Space at item n (-1 for none): the
// sticky mouse's button down at its centre, or, while it is down, up at
// its centre (where the pointer is when n has no place), dragging from the
// one to the other with real pointer and drag events. VoiceOver says
// nothing.
func voStickyMouse(a *announcer, cur *voCursor, t *voTree, n int) (string, error) {
	mouse := mouseOf(a)
	x, y, ok := -1.0, -1.0, false
	if n >= 0 {
		x, y, ok = voItemCentre(a, t, n)
	}
	if !cur.stickyDown {
		if !ok {
			return "The VoiceOver cursor isn't on an item with a place on the screen: VoiceOver didn't press the mouse button. " + voHandled, nil
		}
		if err := mouse.Move(x, y); err != nil {
			return "", err
		}
		voPointerMoved(a, x, y)
		if err := mouse.Down(); err != nil {
			return "", err
		}
		cur.stickyDown = true
		return "VoiceOver pressed the mouse button down at the centre of the item under the VoiceOver cursor and holds it (a sticky mouse down: real pointer events). Move the VoiceOver cursor to where to drop it and press VO+Command+Shift+Space again for the mouse up. It says nothing itself. " + voHandled, nil
	}
	cur.stickyDown = false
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
		return "VoiceOver released the mouse button where the pointer is (a sticky mouse up: the item under the VoiceOver cursor has no place on the screen). It says nothing itself. " + voHandled, nil
	}
	return "VoiceOver moved the pointer, its button held, to the centre of the item under the VoiceOver cursor and released it there (a sticky mouse up: a drag with real pointer and drag events). It says nothing itself: what the page does is heard as any change. " + voHandled, nil
}

// voBox is where an item is drawn, in CSS pixels from the top left of the
// viewport: the box around all of it.
type voBox struct {
	top, bottom, left, right float64
}

// voBoxOf is item n's box on the screen (DOM.getContentQuads, a static text
// one quad a line); false when it has none (hidden, empty).
func voBoxOf(a *announcer, t *voTree, n int) (voBox, bool) {
	for n >= 0 && t.nodes[n].backend == 0 {
		n = t.nodes[n].parent
	}
	if n < 0 {
		return voBox{}, false
	}
	var res struct {
		Quads [][]float64 `json:"quads"`
	}
	if err := cdpSend(a.cdp, "DOM.getContentQuads", map[string]any{"backendNodeId": t.nodes[n].backend}, &res); err != nil {
		return voBox{}, false
	}
	return voBoxFromQuads(res.Quads)
}

// voBoxer gives item boxes for a whole command from one
// DOMSnapshot.captureSnapshot of the main frame (a text's line boxes, an
// element's border box, in viewport pixels), instead of a round trip per
// item. What the snapshot lacks (an item in a frame) falls back to voBoxOf.
func voBoxer(a *announcer, t *voTree) func(n int) (voBox, bool) {
	return voBoxerFrom(a, t, voCapture(a, nil))
}

// voSnapshot is the part of a DOMSnapshot.captureSnapshot the VoiceOver
// reports read: node ids and parents, layout bounds and styles, text boxes.
type voSnapshot struct {
	Documents []struct {
		Nodes struct {
			BackendNodeID        []int `json:"backendNodeId"`
			ParentIndex          []int `json:"parentIndex"`
			ContentDocumentIndex struct {
				Index []int `json:"index"`
				Value []int `json:"value"`
			} `json:"contentDocumentIndex"`
		} `json:"nodes"`
		Layout struct {
			NodeIndex       []int       `json:"nodeIndex"`
			Bounds          [][]float64 `json:"bounds"`
			Styles          [][]int     `json:"styles"`
			StackingContext struct {
				Index []int `json:"index"`
			} `json:"stackingContexts"`
		} `json:"layout"`
		TextBoxes struct {
			LayoutIndex []int       `json:"layoutIndex"`
			Bounds      [][]float64 `json:"bounds"`
		} `json:"textBoxes"`
		ScrollOffsetX float64 `json:"scrollOffsetX"`
		ScrollOffsetY float64 `json:"scrollOffsetY"`
	} `json:"documents"`
	Strings []string `json:"strings"`
}

// voCapture takes one DOMSnapshot.captureSnapshot with DOM rects and the
// given computed styles; nil when it can't be taken.
func voCapture(a *announcer, styles []string) *voSnapshot {
	if styles == nil {
		styles = []string{}
	}
	var snap voSnapshot
	if err := cdpSend(a.cdp, "DOMSnapshot.captureSnapshot", map[string]any{"computedStyles": styles, "includeDOMRects": true}, &snap); err != nil || len(snap.Documents) == 0 {
		return nil
	}
	return &snap
}

func voBoxerFrom(a *announcer, t *voTree, snap *voSnapshot) func(n int) (voBox, bool) {
	if snap == nil {
		return func(n int) (voBox, bool) { return voBoxOf(a, t, n) }
	}
	d := snap.Documents[0]
	quad := func(r []float64) []float64 {
		if len(r) != 4 {
			return nil
		}
		x, y := r[0]-d.ScrollOffsetX, r[1]-d.ScrollOffsetY
		return []float64{x, y, x + r[2], y, x + r[2], y + r[3], x, y + r[3]}
	}
	layoutOf := map[int]int{} // backendNodeId -> layout index
	for i, ni := range d.Layout.NodeIndex {
		if ni >= 0 && ni < len(d.Nodes.BackendNodeID) && i < len(d.Layout.Bounds) {
			layoutOf[d.Nodes.BackendNodeID[ni]] = i
		}
	}
	lines := map[int][][]float64{} // layout index -> line boxes
	for i, li := range d.TextBoxes.LayoutIndex {
		if i < len(d.TextBoxes.Bounds) {
			if q := quad(d.TextBoxes.Bounds[i]); q != nil {
				lines[li] = append(lines[li], q)
			}
		}
	}
	return func(n int) (voBox, bool) {
		m := n
		for m >= 0 && t.nodes[m].backend == 0 {
			m = t.nodes[m].parent
		}
		if m < 0 {
			return voBox{}, false
		}
		li, ok := layoutOf[t.nodes[m].backend]
		if !ok {
			return voBoxOf(a, t, n)
		}
		if q := lines[li]; len(q) > 0 {
			return voBoxFromQuads(q)
		}
		if q := quad(d.Layout.Bounds[li]); q != nil {
			return voBoxFromQuads([][]float64{q})
		}
		return voBox{}, false
	}
}

// voBoxFromQuads is the voBox around quads (8 numbers each), false when none
// has an area.
func voBoxFromQuads(quads [][]float64) (voBox, bool) {
	var b voBox
	found := false
	for _, q := range quads {
		if len(q) != 8 {
			continue
		}
		minX, maxX, minY, maxY := q[0], q[0], q[1], q[1]
		for i := 0; i < 8; i += 2 {
			minX, maxX = min(minX, q[i]), max(maxX, q[i])
			minY, maxY = min(minY, q[i+1]), max(maxY, q[i+1])
		}
		if maxX <= minX || maxY <= minY {
			continue
		}
		if !found {
			b = voBox{top: minY, bottom: maxY, left: minX, right: maxX}
			found = true
			continue
		}
		b.top, b.bottom, b.left, b.right = min(b.top, minY), max(b.bottom, maxY), min(b.left, minX), max(b.right, maxX)
	}
	return b, found
}

// voVisibleItems are those of items (in reading order) with a box in the
// viewport, for VO-Shift-W.
func voVisibleItems(a *announcer, t *voTree, items []int) []int {
	var vp struct{ W, H float64 }
	if err := evalValue(a, `({W: innerWidth, H: innerHeight})`, &vp); err != nil || vp.W <= 0 || vp.H <= 0 {
		return nil
	}
	boxOf := voBoxer(a, t)
	var out []int
	for _, n := range items {
		if b, ok := boxOf(n); ok && b.bottom > 0 && b.top < vp.H && b.right > 0 && b.left < vp.W {
			out = append(out, n)
		}
	}
	return out
}

// voLinkedJS is the i-th of Chromium's AXLinkedUIElements of this
// (accessibilityLinkedUIElements, ax_platform_node_cocoa.mm), null past the
// last: its aria-controls targets (kControlsIds), its aria-flowto targets
// (kFlowtoIds), a same-page link's target (kInPageLinkTargetId) and a radio
// button's group (kRadioGroupIds: a named radio input's, by its form or
// tree; an ARIA radio's siblings in its radiogroup), in that order.
const voLinkedJS = `function (i) {
  const el = this.nodeType === 1 ? this : this.parentElement;
  if (!el) return null;
  const root = el.getRootNode();
  const byId = (id) => (root.getElementById ? root.getElementById(id) : null);
  const refs = (attr) => (el.getAttribute(attr) || '').split(/\s+/).filter(Boolean).map(byId).filter(Boolean);
  const out = [...refs('aria-controls'), ...refs('aria-flowto')];
  if (el.matches('a[href], area[href]')) {
    try {
      const u = new URL(el.href), here = new URL(el.ownerDocument.URL);
      if (u.hash.length > 1 && u.origin + u.pathname + u.search === here.origin + here.pathname + here.search) {
        const frag = decodeURIComponent(u.hash.slice(1));
        // Blink's FindAnchor: an id, an anchor's name, "top" the document.
        const target = byId(frag) || [...root.querySelectorAll('a[name]')].find((x) => x.getAttribute('name') === frag)
          || (frag.toLowerCase() === 'top' && root === el.ownerDocument ? root : null);
        if (target) out.push(target);
      }
    } catch (e) {}
  }
  if (el.matches('input[type=radio]') && el.name) {
    const scope = el.form ? [...el.form.elements] : [...root.querySelectorAll('input[type=radio]')].filter((x) => !x.form);
    out.push(...scope.filter((x) => x.type === 'radio' && x.name === el.name));
  } else if (el.getAttribute('role') === 'radio' && el.parentElement && el.parentElement.getAttribute('role') === 'radiogroup') {
    out.push(...[...el.parentElement.children].filter((x) => x.getAttribute('role') === 'radio'));
  }
  return out[i] || null;
}`

// voLinkedItem is the VoiceOver cursor item of the first of element n's
// linked elements (voLinkedJS) that has one, -1 for none: the element's own
// item, or for a container that isn't one (a panel aria-controls names) its
// first item, all being the page's items in reading order.
func voLinkedItem(a *announcer, t *voTree, n int, all []int) (int, error) {
	id := t.nodes[n].backend
	if id == 0 {
		return -1, nil
	}
	obj, err := resolveBackend(a.cdp, id, voGroupName)
	if err != nil || obj == "" {
		return -1, err
	}
	defer a.cdp.Send("Runtime.releaseObjectGroup", map[string]any{"objectGroup": voGroupName}) //nolint:errcheck // best-effort cleanup
	for i := 0; i < 1000; i++ {
		var res struct {
			Result struct {
				ObjectID string `json:"objectId"`
			} `json:"result"`
		}
		if err := cdpSend(a.cdp, "Runtime.callFunctionOn", map[string]any{
			"objectId":            obj,
			"functionDeclaration": voLinkedJS,
			"arguments":           []map[string]any{{"value": i}},
			"objectGroup":         voGroupName,
		}, &res); err != nil {
			return -1, err
		}
		if res.Result.ObjectID == "" {
			return -1, nil
		}
		var desc struct {
			Node struct {
				BackendNodeID int `json:"backendNodeId"`
			} `json:"node"`
		}
		if err := cdpSend(a.cdp, "DOM.describeNode", map[string]any{"objectId": res.Result.ObjectID}, &desc); err != nil {
			continue
		}
		node, ok := t.byBackend[desc.Node.BackendNodeID]
		if !ok {
			continue
		}
		if it, _ := voLocate(t, node); it >= 0 {
			return it, nil
		}
		for _, it := range all {
			if voUnder(t, it, node) {
				return it, nil
			}
		}
	}
	return -1, nil
}

// voUnder reports whether node n is inside node anc.
func voUnder(t *voTree, n, anc int) bool {
	for p := t.nodes[n].parent; p >= 0; p = t.nodes[p].parent {
		if p == anc {
			return true
		}
	}
	return false
}

// voContextMenuJS is a right-click's contextmenu event at the centre of
// this (a static text's element), for VO-Shift-M ("Open a shortcut menu"):
// whether it fired, and whether a handler cancelled it (contextMenuSeen).
const voContextMenuJS = `function () {
  const el = this.nodeType === 1 ? this : this.parentElement;
  if (!el) return { seen: false, prevented: false };
  const r = el.getBoundingClientRect();
  const x = r.left + r.width / 2, y = r.top + r.height / 2;
  const init = { bubbles: true, cancelable: true, composed: true, view: el.ownerDocument.defaultView, button: 2, buttons: 2, clientX: x, clientY: y, screenX: x, screenY: y };
  const ev = typeof PointerEvent === 'function' ? new PointerEvent('contextmenu', { ...init, pointerType: 'mouse', isPrimary: true }) : new MouseEvent('contextmenu', init);
  return { seen: true, prevented: !el.dispatchEvent(ev) };
}`

// voAction is an action VoiceOver's Actions menu lists, by Chromium's
// NSAccessibility action names (ax_platform_node_cocoa.mm).
type voAction string

const (
	voPressAction     voAction = "press"     // NSAccessibilityPressAction, kDoDefault
	voDecrementAction voAction = "decrement" // NSAccessibilityDecrementAction
	voIncrementAction voAction = "increment" // NSAccessibilityIncrementAction
	voShowMenuAction  voAction = "showMenu"  // NSAccessibilityShowMenuAction
	// voCustomAction is one of the custom actions Chromium gives an element
	// for its aria-actions targets (accessibilityCustomActions, keyed on
	// kActionsIds; preset.AXState.Actions): named by the target's
	// accessible name, performed by the target's default action.
	voCustomAction voAction = "custom"
)

// voWords is what VoiceOver says for its interaction commands where Apple
// doesn't publish the words, kept here alone so it can be corrected: the
// Actions menu's name and its actions' names (medium to low confidence),
// VO-Shift-L on an image with no name, and VO-Shift-Fn-F3's cursor
// tracking toggle (low confidence); and those of its general commands
// (vohelp.go): keyboard help (VO-K) starting and leaving, the VO lock
// (VO-Semicolon) and the help menus' names (all low confidence: Apple
// lists the commands, not what VoiceOver says for them); and VO-T's text
// attributes and their changes (voattributes.go; low confidence);
// and the counts and words of the Verbosity > Text settings votext.go
// simulates (low confidence); the row count changes under the cursor,
// "5 rows added" (vocursorchange.go; medium confidence, its singular low);
// Deleting Text at Speak's "deleting" before the deleted text
// (voiceover_editing.go; medium confidence);
// the hot spots' confirmations, watching
// toggle and chooser (vohotspot.go; low confidence); and the sweet spot's
// confirmation (low confidence); and the custom label field's name
// (volabel.go; low confidence: Apple prints no words for the dialog); and
// Trackpad Commander turned on and off (votrackpad.go; low confidence: Apple
// prints no words for it), and NumPad Commander likewise (VO-Clear,
// vonumpad.go), and Braille Keyboard Input likewise (VO-Y, vobraille.go), and Option-key commands turned on and off
// (VO-Shift-K, vocommands.go; low confidence likewise); and VO-Shift-S's scroll mode (low confidence) and
// the three-finger tap's scroll page (medium confidence; voscroll.go); and
// MathML's words, "squared", "over", "square root of", "sub", … (vomath.go;
// low confidence: Apple publishes none of the Mac's math words); and the
// sounds "When toggling Quick Nav" at Play Tone plays (voquicknav.go; low
// confidence: Apple names none).
var voWords = map[string]string{
	"actions": "Actions",
	// The header menu VO-Vertical Line opens in a table with row headers too
	// (votable.go): its title, said before its first entry (low confidence:
	// Apple names the menu but prints no words for it).
	"headerMenu": "Headers",
	// A find command on the last item it finds (voSayLast): "Last link",
	// "Last heading", as recorded with real VoiceOver.
	"findLast": "Last %s",
	// A find command finding nothing with the cursor on no such item
	// (voSayNone): "Heading not found", as Mozilla bug 1790435 quotes
	// VoiceOver (medium confidence).
	"findNone": "%s not found",
	// Grouping behavior (vonav.go): Bookend groups ("VoiceOver marks where an
	// area or group starts and ends") and Announce groups ("announces when
	// you enter or leave an area or group"), each with the group's role
	// words. Apple prints none of them: low confidence; "out of" is what
	// VO-Shift-Up says. Standard's stop after a landmark's last item has
	// its name and role words, "end of Primary navigation", as VoiceOver
	// (macOS 27.2.1) said it with Chrome. Its stop after a list's last item
	// in DOM order (vonav.go's voListEndNode), listStopEnd, has the list's
	// role word and never its name: "end of list", "end of definition
	// list" for a <dl>. a11ysupport.io recorded VoiceOver with Safari
	// saying "end of list" and "end of description list"; not recorded
	// with Chrome (medium-high confidence for "end of list", low for
	// "definition list", Chrome's role description). Its stop after a
	// table's last cell walked in DOM order (vonav.go's voTableEndNode),
	// tableStopEnd, never has the table's name: VoiceOver with Safari said
	// "end of table" (vocaro/EPUBLib's harness logs), and a VoiceOver user
	// with Chrome reported it (AppleVis); not recorded with Chrome here
	// (medium-low confidence for the stop, medium for the words).
	"groupBookendStart":       "%s",
	"groupBookendEnd":         "end of %s",
	"groupAnnounceEnter":      "%s",
	"groupAnnounceLeave":      "out of %s",
	"landmarkEnd":             "end of %s",
	"listStopEnd":             "end of %s",
	"tableStopEnd":            "end of table",
	string(voPressAction):     "Press",
	string(voDecrementAction): "Decrement",
	string(voIncrementAction): "Increment",
	string(voShowMenuAction):  "Show menu",
	"noImageDescription":      "No description",
	"trackingOff":             "Cursor tracking off",
	"trackingOn":              "Cursor tracking on",
	"keyHelpOn":               "keyboard help on",
	"keyHelpOff":              "keyboard help off",
	"lockOn":                  "VO lock on",
	"lockOff":                 "VO lock off",
	"helpMenu":                "Help",
	"commandsMenu":            "Commands",
	"findCommandsMenu":        "Find Commands",
	"notificationsMenu":       "Notifications",
	"labelField":              "Label",

	// The VoiceOver Help menu's items besides Commands and Keyboard Help.
	// Apple's pages (mchlp2687; the OS X 10.9 guide) mention Keyboard Help,
	// Commands Help, Sounds Help and a tutorial but list no items: the set,
	// the order and the names (vohelp.go) are low confidence, as is what
	// VoiceOver says for them.
	"onlineHelp":          "Online Help",
	"soundsHelp":          "Sounds Help",
	"quickStartTutorial":  "Quick Start Tutorial",
	"gettingStartedGuide": "Getting Started Guide",
	// Sounds Help's items (voSoundsHelpSounds, vohelp.go): each sound
	// VoiceOver plays, by name, and what it marks. Apple publishes neither
	// the list nor its wording ("Use the arrow keys to navigate the list of
	// sounds and learn what each sound means"): low confidence.
	"soundHelpNotFound":    "Not found: VoiceOver found nothing",
	"soundHelpBlank":       "Blank area: there is no item where you touched the trackpad",
	"soundHelpBoundary":    "Boundary: there is no more content in that direction",
	"soundHelpWrap":        "Wrap: the cursor wrapped around, from the last item to the first or the first to the last",
	"soundHelpInteract":    "Interact: you started interacting with an item",
	"soundHelpStopInter":   "Stop interacting: you stopped interacting with an item",
	"soundHelpSecure":      "Secure character: you typed a character into a password field",
	"soundHelpAlert":       "Alert: an urgent announcement follows",
	"soundHelpRotor":       "Rotor click: the trackpad rotor turned to another setting",
	"soundHelpLink":        "Link tone: a link",
	"soundHelpCapital":     "Capital tone: a capital letter",
	"soundHelpDelete":      "Delete tone: text was deleted",
	"soundHelpAttribute":   "Attribute tone: the text's attributes changed",
	"soundHelpMisspelled":  "Misspelled tone: a misspelled word",
	"soundHelpSpaces":      "Spaces tone: repeated spaces",
	"soundHelpIndent":      "Indent tone: the line's indentation level",
	"soundHelpProgress":    "Progress tone: a progress indicator changed",
	"soundHelpStatus":      "Status tone: status text changed",
	"soundHelpRows":        "Rows tone: the number of rows in a table changed",
	"soundHelpPageLoading": "Page loading tone: a webpage is loading",
	"soundHelpQuickNavOn":  "Quick Nav on: Quick Nav turned on",
	"soundHelpQuickNavOff": "Quick Nav off: Quick Nav turned off",

	// The image recognition menu (VO-Shift-R, macOS 27; vorecognition.go):
	// AFB names Image Description and Screen Description, AppleVis asking
	// about an image. Apple prints neither the menu's title nor what it
	// says as it opens: low confidence.
	"imageRecognitionMenu": "Image Recognition",
	"imageDescription":     "Image Description",
	"screenDescription":    "Screen Description",
	"askAboutImage":        "Ask About Image",

	// Trackpad Commander turned on / off (VO with a two-finger rotate,
	// votrackpad.go; low confidence: Apple prints no words for it).
	"trackpadOn":  "Trackpad Commander on",
	"trackpadOff": "Trackpad Commander off",

	// Command-drag in a text field VoiceOver interacts with changing the
	// granularity the flicks read by (votrackpad.go; low confidence: Apple
	// prints no words for it, the unit's name is said here).
	"granularityWord":      "Word",
	"granularityLine":      "Line",
	"granularitySentence":  "Sentence",
	"granularityParagraph": "Paragraph",

	// NumPad Commander turned on / off (VO-Clear, vonumpad.go; low
	// confidence: Apple prints no words for it).
	"numPadOn":  "NumPad Commander on",
	"numPadOff": "NumPad Commander off",

	// Braille Keyboard Input turned on / off (VO-Y, vobraille.go; low
	// confidence: Apple prints no words for it).
	"brailleOn":  "Braille keyboard input on",
	"brailleOff": "Braille keyboard input off",

	// Option-key commands turned on / off (VO-Shift-K, vocommands.go; low
	// confidence: Apple prints no words for it).
	"optionKeysOn":  "Option key commands on",
	"optionKeysOff": "Option key commands off",

	// "Drop Marked Item" asking for a hot spot's number (vodragdrop.go;
	// low confidence: Apple says only that VoiceOver asks "you to press the
	// number key for the hot spot").
	"dropHotSpot": "Press the number key for the hot spot",

	// VO-Shift-S starting scroll mode (voscroll.go; low confidence: Apple
	// prints no words for it).
	"scrollOn": "Scrolling",
	// The three-finger tap's scroll page (voscroll.go; medium confidence:
	// Apple's example, "Page 4 of 15 and Horizontal page 1 of 2").
	"scrollPage":       "Page %d of %d",
	"scrollPageAcross": "%s and Horizontal page %d of %d",

	// VO-T and "When text attributes change" (voattributes.go; low
	// confidence: Apple publishes no words for them).
	"point":         "point",
	"bold":          "bold",
	"italic":        "italic",
	"underline":     "underline",
	"strikethrough": "strikethrough",
	"textColor":     "text color",
	"misspelled":    "misspelled",
	"not bold":      "not bold",
	"not italic":    "not italic",
	"not underline": "not underline",

	// VoiceOver Utility's Verbosity > Text: repeated spaces and line
	// indentation counted ("4 spaces", "1 tab", "indent level 1"; votext.go;
	// low confidence: Apple describes the settings, not their words).
	"space":       "space",
	"spaces":      "spaces",
	"tab":         "tab",
	"tabs":        "tabs",
	"indentLevel": "indent level",

	// Verbosity > Text > "When deleting text" at Speak: "deleting" before
	// the deleted text ("deleting", "c"; voiceover_editing.go). Apple's
	// VoiceOver User Guide, Text verbosity
	// (https://support.apple.com/guide/voiceover/cpvouverbtext/mac), gives
	// Speak as "Hear “deleting,” then the text you're deleting". AppleVis's
	// verbosity guide for macOS Sequoia 15.3
	// (https://www.applevis.com/guides/guide-verbosity-options-macos-voiceover)
	// heard "Delete" instead: "'Delete' followed by the character name, so
	// deleting 'f' produces 'Delete f'". Apple, the primary source, wins.
	// Medium confidence: Apple's guide may describe the option rather than
	// quote the speech, and the word may differ by macOS version. Lower
	// case, as VoiceOver's other words here.
	"deleting": "deleting",

	// VO-Command-Equals (voweb.go; low confidence: Apple publishes no
	// words for it).
	"groupTablesOn":  "Table item grouping on",
	"groupTablesOff": "Table item grouping off",

	// "Toggle announcements for web region" (voweb.go; low confidence: Apple
	// prints no words for it, and VoiceOver may say nothing).
	"regionAnnouncementsOff": "Announcements off for region",
	"regionAnnouncementsOn":  "Announcements on for region",
	"pageAnnouncementsOff":   "Announcements off for page",
	"pageAnnouncementsOn":    "Announcements on for page",

	// "Toggle Web Navigation DOM or Group" (voweb.go): switching to grouping
	// items, "Groups, web navigation" (medium-low confidence: Kevin Yank's
	// recording, https://kevinyank.com/posts/test-screen-reader-accessibility-with-voiceover-on-mac/);
	// back to DOM order, "DOM, web navigation" (low confidence: by analogy).
	"webNavigationGroups": "Groups, web navigation",
	"webNavigationDOM":    "DOM, web navigation",

	// VO-Right on the last item of a list VoiceOver interacts with while
	// navigating by grouping items (voweb.go's voGroupingList): Apple,
	// vo2711, "tells you when you reach its end", without the words; "end of
	// list" as the bookend grouping words it (low confidence). The cursor
	// stays.
	"listEnd": "end of list",

	// "When number of rows change under VoiceOver cursor" at Speak Update
	// (vocursorchange.go): the change, "5 rows added", "2 rows removed"
	// (medium confidence: AppleVis's verbosity guide for macOS Sequoia 15.3
	// gives those two; Apple prints no words). The singular, "1 row added",
	// "1 row removed", is a guess: low confidence.
	"rowAdded":    "row added",
	"rowsAdded":   "rows added",
	"rowRemoved":  "row removed",
	"rowsRemoved": "rows removed",

	// Lengths in Announcements' "Speak size and position in" unit
	// (voLength): a number, then the unit, singular for 1 ("1 inch",
	// "2 inches"), as Apple's VO-Fn-F4-F4 example words them ("two inches
	// right, five inches down"). Apple prints only "inches"; the others
	// follow it (medium-low confidence).
	"unitInch":        "inch",
	"unitInches":      "inches",
	"unitMillimeter":  "millimeter",
	"unitMillimeters": "millimeters",
	"unitPoint":       "point",
	"unitPoints":      "points",

	// VO-Fn-F4-F4 in text: where the insertion point is from the top left
	// of the text item it is in, then the item's role word. Apple's own
	// example (cpvokys03): "Insertion point is two inches right, five inches
	// down from top-left corner of edit text".
	"insertionPoint": "Insertion point is %s right, %s down from top-left corner of %s",

	// VO-Fn-F5-F5 / VO-Fn-F5-F5-F5: where the mouse pointer is, in
	// Announcements' "Speak size and position in" unit (voLength; low
	// confidence: Apple publishes no words for it).
	"pointerAt": "x %s, y %s",

	// VO-Fn-Command-F3: the item's width and height (voLength) and the part
	// of the screen it is in; pressed again its top left ("pointerAt") and
	// what overlaps it. VO-Fn-F3-F3 in a text field VoiceOver interacts with:
	// its line counts. Low confidence: Apple publishes no words for them.
	"itemSize":      "width %s, height %s",
	"screenSection": "%s of the screen",
	"screenTop":     "top",
	"screenBottom":  "bottom",
	"screenLeft":    "left",
	"screenRight":   "right",
	"screenCenter":  "center",
	"offScreen":     "not on the screen",
	"noOverlap":     "nothing overlaps it",
	"overlappedBy":  "overlapped by %s",
	"lineCount":     "%d lines",
	"lineCountOne":  "1 line",
	"visibleLines":  "%d visible",

	// A JavaScript dialog's role word (jsdialog.go): Chrome's tab-modal
	// dialog sets no window role, so it has views' DialogDelegate default,
	// the dialog role, which VoiceOver speaks as Chromium's role description
	// "dialog" (IDS_AX_ROLE_DIALOG; an alert dialog's would be "alert
	// dialog", IDS_AX_ROLE_ALERT_DIALOG). Medium/low confidence: Chromium's
	// Mac mapping of the window isn't quoted, and Apple prints no words.
	"jsDialog": "dialog",

	// The role words of AppKit's panels Chrome opens on a Mac
	// (filechooser.go, colorchooser.go): the NSOpenPanel a file input opens,
	// shown as a sheet on the browser window (select_file_dialog_bridge.mm's
	// beginSheetModalForWindow:), is AppKit's NSAccessibilitySheetRole, whose
	// role description is "sheet"; the shared NSColorPanel a colour input
	// opens (color_panel_bridge.mm) is a window, NSAccessibilityWindowRole,
	// "window". Low-medium confidence: AppKit's role descriptions are the
	// source, and Apple prints no transcript of VoiceOver in these panels.
	"openSheet":   "sheet",
	"colorWindow": "window",

	// VoiceOver's "While a webpage loads" (pageload.go): Speak Progress's
	// "<N> percent loaded" (users report hearing "90% loaded"; medium-low
	// confidence) and Play Tone's sound (Apple names none: low confidence).
	"percentLoaded":   "percent loaded",
	"pageLoadingTone": "(sound: page loading tone)",

	// "When toggling Quick Nav" at Play Tone (voquicknav.go): the sounds
	// turning Quick Nav on and off play in place of the words. Apple names
	// neither: low confidence.
	"quickNavOnTone":  "(sound: quick nav on)",
	"quickNavOffTone": "(sound: quick nav off)",

	// VO-Return starting and stopping a text selection in a text field
	// VoiceOver interacts with (vocontrol.go; low confidence: Apple
	// publishes no words for it). Stopping with text selected says the
	// text, then "selected", as VoiceOver's selection echo does.
	"textSelectionStart": "Start text selection",
	"textSelectionEnd":   "End text selection",

	// The rotor's text unit lists while VoiceOver interacts with a text
	// field (vocontrol.go's voTextRotorUnits): Apple's "Select text"
	// (mchlp2741) names the Characters, Words and Lines lists; it prints
	// nothing said beyond the names (low confidence).
	"rotorCharacters": "Characters",
	"rotorWords":      "Words",
	"rotorLines":      "Lines",

	// Verbosity > Announcements' "Announce when the Caps Lock key is
	// pressed" (medium-low confidence: commonly heard, Apple prints no
	// words) and "Announce when a modifier key is pressed" (low
	// confidence) (vokeyannounce.go).
	"capsLockOn":      "caps lock on",
	"capsLockOff":     "caps lock off",
	"modifierShift":   "shift",
	"modifierControl": "control",
	"modifierOption":  "option",
	"modifierCommand": "command",

	// Speech > Voices' Detect Languages (volanguage.go): the voice VoiceOver
	// switches to, by its language's English name ("(voice: French)"), a
	// marker in its feed, not speech. Low confidence: Apple prints no words
	// for the switch, you hear another voice.
	"voiceChange": "(voice: %s)",

	// Verbosity > Text's Change Pitch (voverbosity.go's voPitchMarks): a
	// marker in its feed, not speech, before the text VoiceOver speaks at a
	// changed pitch, as NVDA's capital pitch is marked (spelling.go's
	// capItems). Apple says only "a different voice pitch" for capitals,
	// deleted text and links, and "Lower the pitch" for misspelled words:
	// a capital "(higher pitch)" (medium confidence on the direction: users
	// hear capitals raised), deleted text "(lower pitch)" (medium-low
	// confidence), a link "(different pitch)" (Apple gives no direction:
	// low confidence) and a misspelled word "(lower pitch)" (high
	// confidence).
	"capitalPitch":    "(higher pitch)",
	"deletePitch":     "(lower pitch)",
	"linkPitch":       "(different pitch)",
	"misspelledPitch": "(lower pitch)",

	// Hot spots (vohotspot.go; low confidence: Apple names the commands and
	// the Hot Spot Chooser but prints no words for them).
	"hotSpotSet":      "Hot spot %d set",
	"hotSpotRemoved":  "Hot spot %d removed",
	"hotSpotWatchOn":  "Watching hot spot %d",
	"hotSpotWatchOff": "Stopped watching hot spot %d",
	"hotSpotChooser":  "Hot Spot Chooser",

	// Activities (voactivity.go; low confidence: Apple names the Activity
	// Chooser, VO-X, and "Switch to the previous activity", VO-X-X, but
	// prints no words for them). The chooser says its name, then the
	// activity in force; a switch says the activity's name, VoiceOver's
	// own settings being preset.VoiceOverActivityDefault.
	"activityChooser": "Activity Chooser",
	"activityDefault": preset.VoiceOverActivityDefault,

	// VO-Command-}-} making a web spot the sweet spot (voWebSpotKey; low
	// confidence: Apple names the command, "mark one of the web spots you
	// create as the sweet spot", but prints no words for it).
	"sweetSpotSet": "Sweet spot set",

	// VO-Fn-F1 / VO-Fn-F1-F1 and VO-Fn-F2-F2 (voorient.go): the app, its
	// window count and the choosers' names (low confidence: Apple names the
	// commands and choosers but prints no words for them). VO-Fn-Command-F2
	// words the window's size and place as VO-Fn-Command-F3 does an item's
	// ("itemSize", "screenSection", "pointerAt", "noOverlap").
	"chromeApp":      "Google Chrome",
	"windowCountOne": "1 window",
	"windowCount":    "%d windows",
	"windowChooser":  "Window Chooser",
	"appChooser":     "Application Chooser",

	// MathML read as words (vomath.go): a <math> is "math", then its
	// expression in these words, and its parts are said in them as
	// VO-Shift-Down interacts with it. Low confidence: Apple says VoiceOver
	// reads MathML and "announces 'math' before it begins reading an
	// equation" (iOS help), and Chromium gives the Mac the structure
	// (AXMathBase, AXMathSuperscript, AXMathFractionNumerator, …), but
	// Apple publishes none of the Mac's words for the parts.
	"mathSquared":    "squared",
	"mathCubed":      "cubed",
	"mathPower":      "to the power of %s",
	"mathOver":       "over %s",
	"mathSquareRoot": "square root of %s",
	"mathCubeRoot":   "cube root of %s",
	"mathRoot":       "root with index %s of %s",
	"mathRootIndex":  "index %s",
	"mathSub":        "sub %s",
	"mathUnder":      "under %s",
	"mathOverscript": "over %s",
	"mathPreSub":     "presub %s",
	"mathPreSuper":   "presuperscript %s",
}

// voClickableRoles are the roles Chromium's ui::IsClickable has (the
// accessibility tree's names for them), whose items get the Press action.
var voClickableRoles = map[string]bool{
	"button": true, "checkbox": true, "ColorWell": true, "combobox": true, "Date": true,
	"DateTime": true, "DisclosureTriangle": true, "InputTime": true, "link": true,
	"doc-backlink": true, "doc-biblioref": true, "doc-glossref": true, "doc-noteref": true,
	"listbox": true, "option": true, "MenuListOption": true, "menuitem": true,
	"menuitemcheckbox": true, "menuitemradio": true, "PopUpButton": true, "radio": true,
	"searchbox": true, "spinbutton": true, "switch": true, "tab": true, "textbox": true,
	"treeitem": true,
}

// voActionsOf are the actions Chromium gives VoiceOver for an element of
// role (its accessibility tree role; isSelect for a <select>, Chromium's
// kComboBoxSelect), fe what Chromium says of it (nil when unknown), in
// internalAccessibilityActionNames' order: Press first for a clickable
// element; Decrement and Increment for a slider or spin button; Show menu
// for a pop-up button (a button with aria-haspopup, Chromium's
// kPopUpButton) or a <select>, AlsoUseShowMenuActionForDefaultAction.
// A context menu's own Show menu (kShowContextMenu) isn't known from the
// page, so it isn't listed. An element Chromium finds clickable by its click
// handler alone (fe.VoiceOverClickable, a <div onclick>) gets Press too:
// Chromium adds it for HasImplicitAction, AXNodeData::IsClickable. After
// them comes a voCustomAction for each of fe.Actions, its aria-actions
// targets, in their order: Chromium on macOS gives them VoiceOver as
// custom actions (browser_accessibility_cocoa.mm's
// accessibilityCustomActions), which its Actions menu lists after the
// standard ones.
func voActionsOf(role string, isSelect bool, fe *preset.FocusedElement) []voAction {
	if fe != nil && fe.Ignored {
		return nil
	}
	var out []voAction
	if voClickableRoles[role] || (fe != nil && (voClickableRoles[fe.ChromeRole] || fe.VoiceOverClickable)) {
		out = append(out, voPressAction)
	}
	if role == "slider" || role == "spinbutton" {
		out = append(out, voDecrementAction, voIncrementAction)
	}
	popup := role == "PopUpButton" || isSelect ||
		(role == "button" && fe != nil && fe.HasPopup != nil && *fe.HasPopup != "false")
	if popup && slices.Contains(out, voPressAction) {
		out = append(out, voShowMenuAction)
	}
	if fe != nil {
		for range fe.Actions {
			out = append(out, voCustomAction)
		}
	}
	return out
}

// voShowsMenuByPress reports whether AXShowMenu on the element (role,
// isSelect and fe as voActionsOf takes them) is its default action rather
// than a context menu: Chromium's accessibilityPerformShowMenu presses a
// node AlsoUseShowMenuActionForDefaultAction holds for, a clickable
// kPopUpButton or kComboBoxSelect (ax_platform_node_cocoa.mm), disabled or
// not (IsClickable falls back to the role). It holds exactly when the
// Actions menu lists Show menu, so VO-Shift-M and that Show menu agree.
func voShowsMenuByPress(role string, isSelect bool, fe *preset.FocusedElement) bool {
	return slices.Contains(voActionsOf(role, isSelect, fe), voShowMenuAction)
}

// voActionItems are the Actions menu's items for acts (voActionsOf, for the
// element fe), each said in voWords, and for each the element it is done
// to: a custom action (voCustomAction) is named by its aria-actions
// target's accessible name (fe.Actions, in order) and done to that target;
// the others are done to the element itself (0).
func voActionItems(acts []voAction, fe *preset.FocusedElement) ([]voItem, []int) {
	items := make([]voItem, 0, len(acts))
	targets := make([]int, len(acts))
	custom := 0
	for i, act := range acts {
		text := voWords[string(act)]
		if act == voCustomAction && fe != nil && custom < len(fe.Actions) {
			text, targets[i] = fe.Actions[custom].Name, fe.Actions[custom].NodeID
			custom++
		}
		items = append(items, voItem{node: -1, text: text})
	}
	return items, targets
}

// voClickableListenerTypes are the listener types that make an element
// clickable to Blink (event_util::MouseButtonEventTypes).
var voClickableListenerTypes = map[string]bool{"click": true, "mousedown": true, "mouseup": true, "DOMActivate": true}

// voClickable reports whether Chromium gives VoiceOver the Press action
// for the element with CDP object id id (backendDOMNodeId backend; role,
// chromeRole and st what Chromium's tree says of it) only because it is
// clickable (preset.FocusedElement.VoiceOverClickable): it has a mouse
// button listener of its own (Blink's AXNodeObject::IsClickable,
// HasAnyEventListeners(MouseButtonEventTypes), not disabled), and
// AXObject::Action gives it "click": any role but the document, and none
// of voClickableRoles (which covers Blink's roles with an action of their
// own, and those already pressed by role). Unlike NVDA's buffer (clickAction),
// a <label>, a slider and a non-text-field element in editable content
// count: Chromium gives them Press. A descendant of a clickable element
// (Blink's kClickAncestor) has no listener of its own, so it isn't.
func voClickable(s playwright.CDPSession, id string, backend int, role *string, chromeRole string, st preset.AXState) bool {
	r := derefString(role)
	if id == "" || st.Disabled || chromeRole == "RootWebArea" ||
		voClickableRoles[r] || voClickableRoles[chromeRole] {
		return false
	}
	var res struct {
		Listeners []struct {
			Type          string `json:"type"`
			BackendNodeID int    `json:"backendNodeId"`
		} `json:"listeners"`
	}
	if cdpSend(s, "DOMDebugger.getEventListeners", map[string]any{"objectId": id, "depth": 0}, &res) != nil {
		return false
	}
	for _, l := range res.Listeners {
		if (l.BackendNodeID == 0 || l.BackendNodeID == backend) && voClickableListenerTypes[l.Type] {
			return true
		}
	}
	return false
}

// voIsSelect reports whether element n is a <select> (Chromium's
// kComboBoxSelect): a combo box with a pop-up list of its own.
func voIsSelect(t *voTree, n int) bool {
	if t.nodes[n].role != "combobox" {
		return false
	}
	for _, c := range t.nodes[n].children {
		if t.nodes[c].role == "MenuListPopup" {
			return true
		}
	}
	return false
}

// voStepJS is Chromium's increment / decrement action on a slider or spin
// button (AXNodeObject::AlterSliderOrSpinButtonValue): a native one steps
// its value, firing input and change; any other gets the arrow key
// Chromium synthesizes for it (Up / Down for a spin button or a vertical
// slider, else Right / Left), keydown then keyup.
const voStepJS = `function (up) {
  const el = this.nodeType === 1 ? this : this.parentElement;
  if (!el) return;
  if (el.tagName === 'INPUT' && (el.type === 'range' || el.type === 'number')) {
    try { if (up) el.stepUp(); else el.stepDown(); } catch (e) { return; }
    el.dispatchEvent(new Event('input', { bubbles: true }));
    el.dispatchEvent(new Event('change', { bubbles: true }));
    return;
  }
  const vertical = el.getAttribute('role') === 'spinbutton' || el.getAttribute('aria-orientation') === 'vertical';
  const key = vertical ? (up ? 'ArrowUp' : 'ArrowDown') : (up ? 'ArrowRight' : 'ArrowLeft');
  for (const type of ['keydown', 'keyup']) {
    el.dispatchEvent(new KeyboardEvent(type, { key, code: key, bubbles: true, cancelable: true, composed: true }));
  }
}`

// voPerform does act to the element with backendDOMNodeId id, as Chromium's
// accessibilityPerformAction does: Press its default action (VO-Space's),
// Show menu on a pop-up button or <select> the default action too,
// Increment / Decrement step it.
func voPerform(a *announcer, id int, act voAction) error {
	switch act {
	case voIncrementAction, voDecrementAction:
		return voCallBackend(a, id, voStepJS, act == voIncrementAction)
	}
	return voCallBackend(a, id, voActivateJS)
}

// voPerformCustom does a custom action's default action on its aria-actions
// target (id): Chromium's OnNativeClickAction focuses a focusable target
// before it clicks it, so the target takes focus, then is clicked
// (clickElJS: an SVG element too).
func voPerformCustom(a *announcer, id int, _ voAction) error {
	return voCallBackend(a, id, `function () {
  const el = this.nodeType === 1 ? this : this.parentElement;
  if (!el) return;
  if (el.focus) el.focus({ focusVisible: false });
  `+clickElJS+`
}`)
}

// voLineJS is the drawn line of a text node its first character is on,
// white space collapsed; null for anything but a text node.
const voLineJS = `function () {
  const t = this;
  if (!t || t.nodeType !== 3) return null;
  const s = t.data, r = document.createRange();
  const top = (i) => { r.setStart(t, i); r.setEnd(t, i + 1); const b = r.getClientRects(); return b.length ? b[0].top : null; };
  let i = 0;
  while (i < s.length && /\s/.test(s[i])) i++;
  if (i >= s.length) return '';
  const y = top(i);
  let end = i + 1;
  for (; end < s.length; end++) {
    if (/\s/.test(s[end])) continue;
    const yy = top(end);
    if (y !== null && yy !== null && Math.abs(yy - y) > 2) break;
  }
  return s.slice(i, end).replace(/\s+/g, ' ').trim();
}`

// voLinesJS is every drawn line of a text node, in order, white space
// collapsed, as voLineJS finds the first: a character whose box sits on
// another line top starts a new line; null for anything but a text node.
const voLinesJS = `function () {
  const t = this;
  if (!t || t.nodeType !== 3) return null;
  const s = t.data, r = document.createRange();
  const top = (i) => { r.setStart(t, i); r.setEnd(t, i + 1); const b = r.getClientRects(); return b.length ? b[0].top : null; };
  const out = [];
  let start = -1, y = null;
  for (let i = 0; i < s.length; i++) {
    if (/\s/.test(s[i])) continue;
    const yy = top(i);
    if (start < 0) { start = i; y = yy; continue; }
    if (y !== null && yy !== null && Math.abs(yy - y) > 2) {
      out.push(s.slice(start, i).replace(/\s+/g, ' ').trim());
      start = i; y = yy;
    }
  }
  if (start >= 0) out.push(s.slice(start).replace(/\s+/g, ' ').trim());
  return out.filter((l) => l !== '');
}`

// voAllLinesJS is, for every text node of the document in order (but those of
// white space only as Blink's IsSpaceOrNewline has it, which DevTools' DOM
// leaves out, so the indexes match its), its drawn lines
// (voLinesJS), in one go.
const voAllLinesJS = `(function () {
  const f = ` + voLinesJS + `;
  const out = [];
  const w = document.createTreeWalker(document, NodeFilter.SHOW_TEXT);
  for (let n = w.nextNode(); n; n = w.nextNode()) {
    if (/^[\t\n\v\f\r \u1680\u2000-\u200A\u2028\u205F\u3000]*$/.test(n.data)) continue;
    out.push(f.call(n) || []);
  }
  return out;
})()`

// voAllLines are the lines of the document's text nodes by backend node ID,
// asked of the page for a whole gather: one evaluate for the lines, one
// DOM.getDocument for the nodes' identities (domTexts, as textFormatsOf). A nil *voAllLines, or
// a node it doesn't know, has the run as one line.
type voAllLines struct {
	byNode map[int][]string
}

func voFetchAllLines(a *announcer) *voAllLines {
	if a == nil || a.cdp == nil {
		return nil
	}
	var res struct {
		Result struct {
			Value [][]string `json:"value"`
		} `json:"result"`
	}
	if err := cdpSend(a.cdp, "Runtime.evaluate", map[string]any{
		"expression":    voAllLinesJS,
		"returnByValue": true,
	}, &res); err != nil || len(res.Result.Value) == 0 {
		return nil
	}
	var doc struct {
		Root json.RawMessage `json:"root"`
	}
	var none map[string]any
	if err := cdpSend(a.cdp, "DOM.enable", map[string]any{}, &none); err != nil {
		return nil
	}
	if err := cdpSend(a.cdp, "DOM.getDocument", map[string]any{"depth": -1}, &doc); err != nil {
		return nil
	}
	texts := domTexts(doc.Root, 0, nil)
	if len(texts) != len(res.Result.Value) {
		return nil // the page changed in between
	}
	v := &voAllLines{byNode: map[int][]string{}}
	for i, n := range texts {
		lines := res.Result.Value[i]
		// The walk and the DOM tree must agree, node by node.
		if collapseSpace(strings.Join(lines, " ")) == collapseSpace(n.value) {
			v.byNode[n.backend] = lines
		}
	}
	return v
}

// voAllLinesFor are the rotor's Lines items for buffer node n, a run of text
// (text: voBufText's): each line the page draws its text node on, else the
// run's text as one line, when the page can't be asked, draws none, or the
// node isn't known, and for a run of no-break spaces ("space", as VO-L says).
// The buffer's text is the accessible name, which can differ from the DOM's
// (text-transform and the like), so when it does the run is split at the
// same word counts per line. Each item is on the run's node, so choosing one
// moves the cursor to its run. Low confidence: VoiceOver takes Lines from its
// own text layout, and no source quotes its items.
func voAllLinesFor(all *voAllLines, buf *vbuf, n int, text string) []string {
	if text == "" {
		return nil
	}
	one := []string{text}
	vn := buf.nodes[n]
	if all == nil || vn.ax.BackendNodeID == 0 || (vn.ax.Name != nil && voNbspRun(vn.ax.Name.Value)) {
		return one
	}
	lines := all.byNode[vn.ax.BackendNodeID]
	if len(lines) <= 1 {
		return one
	}
	want := collapseSpace(text)
	if collapseSpace(strings.Join(lines, " ")) == want {
		return lines
	}
	words := strings.Fields(want)
	out := make([]string, 0, len(lines))
	for _, l := range lines {
		k := len(strings.Fields(l))
		if k > len(words) {
			return one
		}
		out = append(out, strings.Join(words[:k], " "))
		words = words[k:]
	}
	if len(words) != 0 {
		return one
	}
	return out
}

// voItemText is item n's text, as the text commands read it: a static
// text's, else its name, else the text inside it.
func voItemText(t *voTree, n int) string { return voItemTextWords(t, n, false) }

// voItemTextWords is voItemText, with the words of the runs inside it when
// words is set (VO-L, VO-P and VO-S; VO-W and VO-C read only the text).
func voItemTextWords(t *voTree, n int, words bool) string {
	node := t.nodes[n]
	if node.role == "StaticText" {
		return collapseSpace(node.name)
	}
	if s := collapseSpace(node.name); s != "" {
		return s
	}
	return voTreeTextWords(t, n, words)
}

// voLinkWord is what the text commands (VO-L, VO-P, VO-S) say before a
// link's text: VoiceOver Utility's Verbosity > Text "When encountering a
// link/attachment" set to Speak ("Hear "link," then the link text"), taken
// as the default (Apple doesn't state it; medium confidence). Play Tone and
// Change Pitch put a tone or a pitch marker in its place (voLinkWordOf), Do
// Nothing nothing (voTree.noLinkWord; voverbosity.go).
const voLinkWord = "link"

// voLinkTone stands for the sound VoiceOver plays in place of "link" when its
// Links setting is Play Tone; voTextCommand makes it an item of its own.
const voLinkTone = "(sound: link tone)"

// voLinkWordOf is what the tree says before a link's text: "link", the link
// tone, or at Change Pitch the pitch marker voLinkPitch ("(different
// pitch)"), which voTextCommand makes an item of its own as it does the
// tone (votext.go's voTones).
func voLinkWordOf(t *voTree) string {
	switch {
	case t.linkTone:
		return voLinkTone
	case t.linkPitch:
		return voLinkPitchMark
	}
	return voLinkWord
}

// voItemLine is item n's text (voItemText) as VO-L, VO-P and VO-S read
// it, "link" before a link's.
func voItemLine(t *voTree, n int) string {
	s := voItemTextWords(t, n, true)
	if t.nodes[n].role == "StaticText" {
		s = voStaticText(t, n)
	}
	if s != "" && t.nodes[n].role == "link" && !t.noLinkWord {
		return voLinkWordOf(t) + " " + s
	}
	if w := voRunWord(t, n); s != "" && w != "" {
		return w + " " + s
	}
	return s
}

// voLine is the line at the start of item n: a static text's first drawn
// line, else the item's text, "link" before a link's.
func voLine(a *announcer, t *voTree, n int) string {
	node := t.nodes[n]
	if node.role == "StaticText" && voNbspRun(node.name) {
		// A run of no-break spaces alone: "space" (voSpaceText), not the
		// drawn line's raw spaces.
		return voStaticText(t, n)
	}
	if node.role != "StaticText" || node.backend == 0 {
		if voBlockRoles[node.role] && !node.ignored {
			// A block item: its own text with "link" before each link's,
			// as VO-P reads it.
			p, _ := voParagraph(t, n)
			return p
		}
		return voItemLine(t, n)
	}
	obj, err := resolveBackend(a.cdp, node.backend, voGroupName)
	if err != nil || obj == "" {
		return voStaticText(t, n)
	}
	defer a.cdp.Send("Runtime.releaseObjectGroup", map[string]any{"objectGroup": voGroupName}) //nolint:errcheck // best-effort cleanup
	var res struct {
		Result struct {
			Value *string `json:"value"`
		} `json:"result"`
	}
	if err := cdpSend(a.cdp, "Runtime.callFunctionOn", map[string]any{
		"objectId":            obj,
		"functionDeclaration": voLineJS,
		"returnByValue":       true,
	}, &res); err != nil || res.Result.Value == nil || *res.Result.Value == "" {
		return voStaticText(t, n)
	}
	return voMarkedSub(t, n, *res.Result.Value)
}

// voBlockRoles are the elements a paragraph is, for VO-P and VO-S.
var voBlockRoles = map[string]bool{
	"paragraph": true, "heading": true, "listitem": true, "cell": true, "gridcell": true,
	"columnheader": true, "rowheader": true, "blockquote": true, "caption": true,
	"figcaption": true, "term": true, "definition": true,
}

// voBlock is the paragraph item n is in: the nearest paragraph, heading,
// list item, cell, … around it (navigating by grouping items, a run of text
// that is one group too: voGroupingNode), else the item.
func voBlock(t *voTree, n int) int {
	for p := n; p >= 0 && p != t.root; p = t.nodes[p].parent {
		if (voBlockRoles[t.nodes[p].role] && !t.nodes[p].ignored) || voGroupingNode(t, p) {
			return p
		}
	}
	return n
}

// voParagraph is the paragraph item n is in (voBlock), "link" before each
// link's text, and where the item's text starts in it, in runes (for a
// link, at its "link").
func voParagraph(t *voTree, n int) (string, int) {
	block := voBlock(t, n)
	if nd := t.nodes[n]; block == n && nd.role != "link" && !voBlockRoles[nd.role] && !voGroupingNode(t, n) {
		return voItemLine(t, n), 0
	}
	return voParagraphIn(t, block, n)
}

// voParagraphIn is block's text as voParagraph reads it, "link" before each
// link's text, and where item n's text starts in it, in runes.
func voParagraphIn(t *voTree, block, n int) (string, int) {
	return voParagraphSegs(t, block, n, nil)
}

// voParagraphSegs is voParagraphIn, calling seg (when not nil) for each
// static text whose text it adds: its node, the rune offset its text starts
// at, and lead, where its words start ("link" put before it, else at).
func voParagraphSegs(t *voTree, block, n int, seg func(node, at, lead int)) (string, int) {
	var parts []string
	at, pos := -1, 0
	link := false // inside a link whose "link" isn't said yet
	add := func(s string, in bool) {
		if in && at < 0 {
			at = pos
		}
		parts = append(parts, s)
		pos += utf8.RuneCountInString(s) + 1
	}
	var walk func(int, bool)
	walk = func(i int, in bool) {
		in = in || i == n
		nd := t.nodes[i]
		if (nd.role == "StaticText" || voIsImage(nd.role)) && !nd.ignored {
			if s := collapseSpace(nd.name); s != "" {
				if nd.role == "StaticText" {
					s = voStaticText(t, i)
				}
				lead := pos
				if link && !t.noLinkWord {
					add(voLinkWordOf(t), in)
					link = false
				}
				if seg != nil && nd.role == "StaticText" {
					seg(i, pos, lead)
				}
				add(s, in)
			}
			return
		}
		if nd.role == "ListMarker" {
			// Read as its list item reads it ("bullet", "1.").
			if m := voMarkerOf(t, i); m != "" && !nd.ignored {
				add(m, in)
			}
			return
		}
		if w := voRunWord(t, i); w != "" && voTreeText(t, i) != "" {
			// A deletion, insertion, highlight, …: its word before its text.
			add(w, in)
		}
		saved := link
		if nd.role == "link" && !nd.ignored {
			link = true
		}
		for _, c := range nd.children {
			walk(c, in)
		}
		link = saved && link
	}
	walk(block, false)
	if len(parts) == 0 {
		return voItemLine(t, n), 0
	}
	return strings.Join(parts, " "), max(at, 0)
}

// voTextCommand is what VO-L, VO-P, VO-S, VO-W or VO-C (cmd) says for item
// n, pressed again repeats times: the line, paragraph, sentence, word or
// character at the start of the item. VO-W again spells the word, a third
// time phonetically; VO-C again says the character phonetically. The line,
// paragraph and sentence are read at VoiceOver's punctuation setting, and
// VO-C says "cap" before a capital when VoiceOver speaks capitals so
// (voverbosity.go). A misspelled word read is "misspelled" first (or its tone)
// when VoiceOver says so (votext.go).
func voTextCommand(a *announcer, t *voTree, n int, cmd string, repeats int) []string {
	set := voTextOf(a)
	read := voSplitTones // the link tone, the misspelled tone
	switch cmd {
	case "l":
		return read(voLine(a, t, n))
	case "p":
		p, _ := voParagraph(t, n)
		return read(p)
	case "s":
		ss, i := voSentences(t, n)
		if len(ss) == 0 {
			return nil
		}
		return read(ss[i])
	case "w":
		w := voFirstWord(voItemText(t, n))
		switch {
		case w == "":
			return nil
		case repeats%3 == 1:
			return voSpell(set, langOf(a), w, false)
		case repeats%3 == 2:
			return voSpell(set, langOf(a), w, true)
		}
		if mark := voFirstWordMisspelled(t, n, w); mark != "" {
			return []string{voToneItem(mark), w}
		}
		return []string{w}
	case "c":
		text := []rune(voItemText(t, n))
		if len(text) == 0 {
			return nil
		}
		return voCapital(set, text[0], voCharName(langOf(a), text[0], repeats%2 == 1))
	}
	return nil
}

// voSentences are the sentences of item n's paragraph (voParagraph), and
// the index of the one the item's text starts in.
func voSentences(t *voTree, n int) ([]string, int) {
	p, at := voParagraph(t, n)
	starts := sentences(p)
	r := []rune(p)
	// A list marker ("1.") isn't a sentence of its own: it goes with the
	// first sentence.
	if m := voListMarker(t, voBlock(t, n)); m != "" && strings.HasPrefix(p, m+" ") {
		end := utf8.RuneCountInString(m) + 1
		kept := starts[:1]
		for _, st := range starts[1:] {
			if st > end || st >= len(r) {
				kept = append(kept, st)
			}
		}
		starts = kept
	}
	var out []string
	cur := 0
	for i := 0; i+1 < len(starts); i++ {
		out = append(out, strings.TrimSpace(string(r[starts[i]:starts[i+1]])))
		if at >= starts[i] {
			cur = i
		}
	}
	return out, cur
}

// voSentenceStep is the next (previous) sentence from the cursor's item
// (VO-Command-Page Down / Page Up): in the item's paragraph after the one
// read last (else the one the item starts in), then on in the first item
// outside that paragraph (its first sentence; going back, its last), which
// the cursor moves to without focusing it. Groups (read item by item) are
// passed over. It reports false at the end (beginning) of the web page.
func voSentenceStep(t *voTree, cur *voCursor, all []int, item int, forward bool) (string, bool) {
	step := 1
	if !forward {
		step = -1
	}
	block := -1
	if item >= 0 {
		ss, i := voSentences(t, item)
		if cur.sentItem != "" && cur.sentItem == cur.item && cur.sentence < len(ss) {
			i = cur.sentence
		}
		if i += step; i >= 0 && i < len(ss) {
			cur.sentItem, cur.sentence = cur.item, i
			return ss[i], true
		}
		block = voBlock(t, item)
	}
	for j := slices.Index(all, item) + step; j >= 0 && j < len(all); j += step {
		n := all[j]
		if voTreeKind(t, n) == voGroup || (block >= 0 && voBlock(t, n) == block) {
			continue
		}
		ss, _ := voSentences(t, n)
		if len(ss) == 0 {
			continue
		}
		i := 0
		if !forward {
			i = len(ss) - 1
		}
		voSetItem(cur, t, n)
		cur.sentItem, cur.sentence = cur.item, i
		return ss[i], true
	}
	return "", false
}

// voParagraphStep is the first item of the next (previous) paragraph from
// the cursor's item (VO-Shift-Page Down / Page Up): the first item outside
// the item's paragraph (voBlock) with text to read; going back, the first
// item of the paragraph found. Groups (read item by item) are passed over.
// It reports false at the end (beginning) of the web page.
func voParagraphStep(t *voTree, all []int, item int, forward bool) (int, bool) {
	step := 1
	if !forward {
		step = -1
	}
	block := -1
	if item >= 0 {
		block = voBlock(t, item)
	}
	from := slices.Index(all, item)
	if from < 0 && !forward {
		return -1, false
	}
	for j := from + step; j >= 0 && j < len(all); j += step {
		n := all[j]
		if voTreeKind(t, n) == voGroup || (block >= 0 && voBlock(t, n) == block) {
			continue
		}
		if p, _ := voParagraph(t, n); strings.TrimSpace(p) == "" {
			continue
		}
		if b := voBlock(t, n); !forward && b != n {
			for i := j - 1; i >= 0; i-- {
				m := all[i]
				if voTreeKind(t, m) == voGroup {
					continue
				}
				if voBlock(t, m) != b {
					break
				}
				n = m
			}
		}
		return n, true
	}
	return -1, false
}

// voSelectFieldJS selects all the text of the focused field: an input's or
// text area's, else the editable element's contents.
const voSelectFieldJS = `function () {
  if (this.tagName === 'INPUT' || this.tagName === 'TEXTAREA') {
    this.select();
    return true;
  }
  const s = this.ownerDocument.getSelection();
  if (s) s.selectAllChildren(this);
  return true;
}`

// voSelectItemJS selects the node it is called on in the page, a Range
// over its contents, and returns the text selected.
const voSelectItemJS = `function () {
  const doc = this.ownerDocument, s = doc.getSelection();
  if (!s) return '';
  const r = doc.createRange();
  r.selectNodeContents(this);
  s.removeAllRanges();
  s.addRange(r);
  return s.toString();
}`

// voSelectItem selects item n's text in the page (VO-Shift-A): a static
// text's text node, else its element's contents. It returns the text
// selected, white space collapsed.
func voSelectItem(a *announcer, t *voTree, n int) (string, error) {
	id := t.nodes[n].backend
	if id == 0 {
		if el := voElementOf(t, n); el >= 0 {
			id = t.nodes[el].backend
		}
	}
	if id == 0 {
		return "", nil
	}
	obj, err := resolveBackend(a.cdp, id, voGroupName)
	if err != nil || obj == "" {
		return "", err
	}
	defer a.cdp.Send("Runtime.releaseObjectGroup", map[string]any{"objectGroup": voGroupName}) //nolint:errcheck // best-effort cleanup
	var res struct {
		Result struct {
			Value *string `json:"value"`
		} `json:"result"`
	}
	if err := cdpSend(a.cdp, "Runtime.callFunctionOn", map[string]any{
		"objectId":            obj,
		"functionDeclaration": voSelectItemJS,
		"returnByValue":       true,
	}, &res); err != nil || res.Result.Value == nil {
		return "", err
	}
	return collapseSpace(*res.Result.Value), nil
}

// voFirstWord is the first word of text (letters, digits and what joins
// them, Unicode word boundaries), "" for none.
func voFirstWord(text string) string {
	state := -1
	for rest := text; rest != ""; {
		var w string
		w, rest, state = uniseg.FirstWordInString(rest, state)
		if strings.IndexFunc(w, func(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }) >= 0 {
			return w
		}
	}
	return ""
}

// voSpell is word spelled in lang, one character an item, phonetically or
// not.
func voSpell(s voTextSettings, lang preset.Language, word string, phonetic bool) []string {
	var out []string
	for _, r := range word {
		out = append(out, voCapital(s, r, voCharName(lang, r, phonetic))...)
	}
	return out
}

// voPhonetic is VoiceOver's phonetic alphabet.
var voPhonetic = map[rune]string{
	'a': "alpha", 'b': "bravo", 'c': "charlie", 'd': "delta", 'e': "echo", 'f': "foxtrot",
	'g': "golf", 'h': "hotel", 'i': "india", 'j': "juliet", 'k': "kilo", 'l': "lima",
	'm': "mike", 'n': "november", 'o': "oscar", 'p': "papa", 'q': "quebec", 'r': "romeo",
	's': "sierra", 't': "tango", 'u': "uniform", 'v': "victor", 'w': "whiskey", 'x': "x-ray",
	'y': "yankee", 'z': "zulu",
	'0': "zero", '1': "one", '2': "two", '3': "three", '4': "four", '5': "five", '6': "six",
	'7': "seven", '8': "eight", '9': "nine",
}

// voCharName is character r as VoiceOver says it alone in lang: a letter or
// digit itself (phonetically: "alpha", "one"), white space "space", other
// characters by name (voiceOverCharName, from voSymbols).
func voCharName(lang preset.Language, r rune, phonetic bool) string {
	if unicode.IsSpace(r) {
		return "space"
	}
	if phonetic {
		if p, ok := voPhonetic[unicode.ToLower(r)]; ok {
			return p
		}
	}
	return voiceOverCharName(lang, r)
}

// VoiceOver's report commands, from Apple's VoiceOver guide (navigation and
// general commands):
//
//   - VO-Z repeats VoiceOver's last spoken phrase: its last utterance (a
//     focus change's whole announcement, a live region's text), not NVDA's.
//   - VO-Shift-C copies the last spoken phrase to the clipboard, its parts
//     joined by ", ", as NVDA+C then reads it. Apple documents no spoken
//     confirmation, so VoiceOver says nothing.
//   - VO-Fn-F3 describes the item in the VoiceOver cursor and VO-Fn-F4 the
//     item with keyboard focus, with its current state, in full
//     (preset.Announce from nothing), without the containers around it.
//     With nothing there, it is the web area: "<title>, web content"
//     (VoiceOver's own word for AXWebArea, preset.VoiceOverWebArea, not Chromium's
//     role description "HTML content").
//   - VO-Fn-F4-F4 (pressed twice, nothing between) says where the insertion
//     point is in the focused text item, "line 1, column 5", counted from
//     its top left (Apple doesn't document the words: an approximation).
//     Anything else is described again.
//   - VO-Fn-F2 summarises the window: Chrome's window title on a Mac, the
//     page's title without " - Google Chrome" (Browser::GetWindowTitleForCurrentTab
//     adds no application name on Mac), or its address when it has none.
//     Pressed twice it opens the Window Chooser; VO-Fn-F1 (the open apps),
//     VO-Fn-Command-F2 (the window's size and place) and the keys that leave
//     the browser are in voorient.go.
//   - VO-Shift-Fn-F3 turns cursor tracking off for the tab, and on again
//     (voWords' "Cursor tracking off" / "on", low confidence).
//   - VO-Fn-F6 reads the selected text: the focused text field's, or the
//     page's (focusSelectionJS, as NVDA+Shift+Up reads it outside browse
//     mode); with none, the not-found sound.
//   - VO-Fn-F7 reads the date and time, in macOS's long format ("Sunday,
//     December 6, 2026 at 3:45 PM"). Pressed twice and three times it reads
//     the Mac's battery and network status: not simulated, nothing said.
//   - VO-Fn-Command-F3 says the size of the item in the VoiceOver cursor and
//     the part of the screen it is in, pressed twice its position and what
//     overlaps it (voItemPlaceReport, cpvokys03).
//   - In a text field VoiceOver interacts with, VO-Fn-F3 reads the word and
//     character at VoiceOver's position, pressed twice the text's line counts
//     (voTextReport, cpvokys06).
//   - VO-Slash, "Create a custom label" (cpvokys07), opens the label field
//     for the item in the VoiceOver cursor (volabel.go).
//   - VO-Tab ignores the next key: a VO key then reaches the page as the
//     keys it is (Control+Option, so Control+Alt in Playwright's names);
//     any other key goes on as ever, VoiceOver having nothing to do with it.
//
// Fn plus a number key stands in for the function key (VO-Fn-3 for
// VO-Fn-F3), and Fn with an arrow for Home, End, Page Up or Page Down
// (VO-Fn-Left Arrow for VO-Home: voFnArrow). Without Fn, F2 … F7 are the
// Mac's media keys and no VoiceOver command. Without a screen reader
// listening, a VO key reaches the page as the keys it is.

// rememberVoiceOverSpeech keeps what VoiceOver says of items, one
// utterance as it is recorded, as its last speech: its text, not its
// sounds.
func rememberVoiceOverSpeech(vo *voState, items []preset.Announcement) {
	var text []string
	var kept []preset.Announcement
	for _, it := range items {
		// Neither its sounds nor its voice and pitch changes
		// (voNonSpeechMarker), which aren't speech; nor a pitch change
		// still standing in a text item (a misspelled word's in the
		// cursor's text, split off later by speakVoiceOverSymbols).
		if it.VoiceOver && !strings.HasPrefix(it.Text, "(sound: ") && !voNonSpeechMarker(it) {
			t := it.Text
			if !it.NVDA {
				if t = voStripPitchMarks(t); t == "" {
					continue
				}
			}
			text = append(text, t)
			kept = append(kept, preset.Announcement{Text: t, VoiceOver: true, Own: it.Own, VoiceOverLang: it.VoiceOverLang, VoiceOverText: it.VoiceOverText})
		}
	}
	if len(text) > 0 {
		vo.lastSpeech = text
		vo.lastItems = kept
	}
}

// voPassKey is the key VO key s reaches the page as (VO+ being
// Control+Option), and what to report back, when VoiceOver lets it
// through: no screen reader is listening, or VO-Tab asked VoiceOver to
// ignore it. It reports false for any other key.
func voPassKey(b *Browser, s string) (string, *string, bool) {
	k := voFnArrow(parseKey(s)) // Fn-Left Arrow is Home on the keyboard
	if !k.vo {
		return "", nil, false
	}
	a := b.announcer
	if a == nil {
		msg := fmt.Sprintf("No screen reader is listening (announcing is off), so the key reached the page as the keys VO+ stands for, %s.", voPhysicalKey(k))
		return voPhysicalKey(k), &msg, true
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.vo == nil || !a.vo.passNext {
		return "", nil, false
	}
	a.vo.passNext = false
	msg := fmt.Sprintf("VoiceOver ignored this key, as VO-Tab asked: it reached the page as %s.", voPhysicalKey(k))
	return voPhysicalKey(k), &msg, true
}

// voReportKey handles VO key k when it is one of VoiceOver's report
// commands, with VoiceOver on and a's lock held, and reports whether it
// was, and what to report back.
func voReportKey(a *announcer, k key) (*string, bool, error) {
	handled := func(msg string) (*string, bool, error) { return &msg, true, nil }
	const unchanged = "; nothing changed, and the key didn't reach the page or NVDA."
	// The window and app orientation commands and the keys that leave the
	// browser (voorient.go).
	if msg, ok, err := voOrientationKey(a, k); ok {
		return msg, true, err
	}
	// The screen curtain, panel, tile and NumPad Commander keys
	// (vovisual.go).
	if msg, ok := voVisualKey(a, k); ok {
		return handled(msg)
	}
	switch id := voGestureID(k); id {
	case "vo+z":
		if len(a.vo.lastSpeech) == 0 {
			return handled("VoiceOver has said nothing yet, so there was nothing to repeat" + unchanged)
		}
		appendSaid(a, a.vo.lastItems...)
		return handled("VoiceOver repeated the last thing it said" + unchanged)
	case "vo+shift+c":
		if len(a.vo.lastSpeech) == 0 {
			return handled("VoiceOver has said nothing yet, so there was nothing to copy" + unchanged)
		}
		if !writeClipboard(a, strings.Join(a.vo.lastSpeech, ", ")) {
			return handled("VoiceOver couldn't copy its last speech to the clipboard: there is no page to hold it" + unchanged)
		}
		return handled("VoiceOver copied the last thing it said to the clipboard, saying nothing; the key didn't reach the page or NVDA.")
	case "vo+fn+f2":
		var title string
		if err := evalValue(a, windowTitleJS, &title); err != nil {
			return nil, true, err
		}
		sayVO(a, title)
		return handled("VoiceOver read the window's title (Chrome's on a Mac: the page's title; VO+Fn+F2 again opens the Window Chooser)" + unchanged)
	case "vo+fn+f3":
		if msg, ok, err := voTextReport(a); ok || err != nil {
			return msg, true, err
		}
		said, ok, err := voCursorItemSpeech(a)
		if err != nil {
			return nil, true, err
		}
		if !ok {
			if said, err = voDescribeFocus(a); err != nil {
				return nil, true, err
			}
		}
		sayVO(a, said...)
		return handled("VoiceOver described the item in the VoiceOver cursor, with its state" + unchanged)
	case "vo+fn+f4":
		defer a.cdp.Send("Runtime.releaseObjectGroup", map[string]any{"objectGroup": reportGroup}) //nolint:errcheck // best-effort cleanup
		if voCursorOf(a).repeats > 0 {
			var at *struct{ X, Y float64 }
			if err := callOnFocus(a, insertionPointJS, &at); err != nil {
				return nil, true, err
			}
			if at != nil {
				sayVOOwn(a, fmt.Sprintf(voWords["insertionPoint"], voLength(a, at.X), voLength(a, at.Y), voFocusRoleWord(a)))
				return handled("VoiceOver said where the insertion point is in the focused text item, right and down from its top-left corner in " + voUnitsName(a) + " (Apple's words, VO-Fn-F4-F4: \"Insertion point is two inches right, five inches down from top-left corner of edit text\"), then the item's role" + unchanged)
			}
		}
		said, err := voDescribeFocus(a)
		if err != nil {
			return nil, true, err
		}
		sayVO(a, said...)
		return handled("VoiceOver described the item with keyboard focus, with its state" + unchanged)
	case "vo+fn+f5":
		// "Hear a description of the item under the pointer"; pressed again
		// the pointer's x and y on the screen, a third time in the window.
		x, y := voPointer(a)
		switch voCursorOf(a).repeats % 3 {
		case 1, 2:
			win, screen, err := voPageOrigin(a)
			if err != nil {
				return nil, true, err
			}
			wx, wy := x+win[0], y+win[1]
			if voCursorOf(a).repeats%3 == 1 {
				sayVOOwn(a, fmt.Sprintf(voWords["pointerAt"], voLength(a, x+screen[0]), voLength(a, y+screen[1])))
				return handled("VoiceOver said where the mouse pointer is on the screen, in " + voUnitsName(a) + " from its top left (the words are an approximation: Apple doesn't document them; VO+Fn+F5 a third time says it in the window)" + unchanged)
			}
			sayVOOwn(a, fmt.Sprintf(voWords["pointerAt"], voLength(a, wx), voLength(a, wy)))
			return handled("VoiceOver said where the mouse pointer is in the window, in " + voUnitsName(a) + " from its top left (the words are an approximation: Apple doesn't document them)" + unchanged)
		}
		t, err := buildVoTree(a)
		if err != nil {
			return nil, true, err
		}
		n, area, err := voPointerItem(a, t, x, y)
		if err != nil {
			return nil, true, err
		}
		if n < 0 {
			said, err := voAreaSpeech(a, t, area)
			if err != nil {
				return nil, true, err
			}
			sayVO(a, said...)
			return handled(fmt.Sprintf("No item is under the mouse pointer (at %.0f, %.0f in the page): VoiceOver described the web area"+unchanged, x, y))
		}
		voSayItem(a, t, n, voSpeak(a, t, n))
		return handled(fmt.Sprintf("VoiceOver described the item under the mouse pointer (at %.0f, %.0f in the page), with its state; VO+Fn+F5 again says the pointer's position"+unchanged, x, y))
	case "vo+fn+shift+f3":
		// "Temporarily turn cursor tracking on or off", for this tab.
		cur := voCursorOf(a)
		cur.untracked = !cur.untracked
		if cur.multi != "" {
			cur.multiUntracked = cur.untracked // an explicit choice, kept when multiple selection stops
		}
		if cur.untracked {
			sayVOOwn(a, voWords["trackingOff"])
			return handled("VoiceOver turned cursor tracking off: its cursor no longer follows keyboard focus, and focus no longer follows its cursor, until VO+Shift+Fn+F3 again (VO+Shift+Fn+F4 / VO+Fn+Command+F4 still bring one to the other); the key didn't reach the page or NVDA.")
		}
		sayVOOwn(a, voWords["trackingOn"])
		return handled("VoiceOver turned cursor tracking on again: its cursor follows keyboard focus, and focus its cursor; the key didn't reach the page or NVDA.")
	case "vo+fn+f6":
		// "Read the selected item": the focused text field's selection, or
		// the page's (what NVDA+Shift+Up reads outside browse mode).
		defer a.cdp.Send("Runtime.releaseObjectGroup", map[string]any{"objectGroup": reportGroup}) //nolint:errcheck // best-effort cleanup
		var s string
		if err := callOnFocus(a, focusSelectionJS, &s); err != nil {
			return nil, true, err
		}
		if strings.TrimSpace(s) == "" {
			sayVO(a, voSoundNotFound)
			return handled("Nothing is selected: " + voSoundPhrase(a, "VoiceOver plays a sound and says nothing", "VoiceOver says nothing") + unchanged)
		}
		sayVO(a, s)
		return handled("VoiceOver read the selected text" + unchanged)
	case "vo+fn+f7":
		// "Read the current date and time"; pressed again "Read the battery
		// status of your Mac", a third time "Read the network status of your
		// Mac" (cpvokys01). The simulated Mac has neither to report.
		switch voCursorOf(a).repeats % 3 {
		case 1:
			return handled("VO+Fn+F7 pressed twice reads the Mac's battery status, which the simulation has none of: VoiceOver said nothing (not simulated)" + unchanged)
		case 2:
			return handled("VO+Fn+F7 pressed three times reads the Mac's network status, which the simulation has none of: VoiceOver said nothing (not simulated)" + unchanged)
		}
		sayVOOwn(a, clock().Format("Monday, January 2, 2006 at 3:04 PM"))
		return handled("VoiceOver read the date and time (VO+Fn+F7 again: the Mac's battery status, a third time its network status, neither simulated)" + unchanged)
	case "vo+fn+cmd+f3":
		return voItemPlaceReport(a, voCursorOf(a).repeats%2 == 1)
	case "vo+slash", "vo+/":
		// "Create a custom label" (cpvokys07, vo27942; volabel.go).
		return voOpenLabel(a)
	case "vo+shift+i", "vo+shift+|":
		// VO-Shift-I in Apple's web commands (vo27972/8), VO-Shift-Vertical
		// Line on its current page.
		buf, err := voBuf(a)
		if err != nil {
			return nil, true, err
		}
		var title string
		if err := evalValue(a, windowTitleJS, &title); err != nil {
			return nil, true, err
		}
		s := voPageSummary(title, voRotor(a, buf))
		if s == "" {
			return handled("VoiceOver's rotor includes no lists, so its web page statistics counted nothing and it said nothing" + unchanged)
		}
		sayVOOwn(a, s)
		return handled("VoiceOver read the web page's statistics, its webpage summary counting each of its rotor's lists with items (the wording follows Apple's one example: medium confidence)" + unchanged)
	case "vo+tab":
		a.vo.passNext = true
		return handled("VoiceOver will ignore the next key, letting it through to the page; the key didn't reach the page or NVDA.")
	}
	return nil, false, nil
}

// voPhysicalKey is the key a VO key is on the keyboard, in Playwright's
// notation: VO+ is Control+Option (Control+Alt), Command is Meta, and Fn no
// key of its own.
func voPhysicalKey(k key) string {
	parts := []string{"Control", "Alt"}
	if k.shift {
		parts = append(parts, "Shift")
	}
	if k.meta || k.cmd {
		parts = append(parts, "Meta")
	}
	return strings.Join(append(parts, k.base), "+")
}

// voCursorItemSpeech is VoiceOver's description of the item in its cursor,
// as it is now: what the VoiceOver cursor says of it (voSpeak:
// preset.Announce from nothing, without the containers it is in). It
// reports false when the cursor is on no item.
func voCursorItemSpeech(a *announcer) ([]string, bool, error) {
	t, n, err := voCursorItem(a)
	if err != nil {
		return nil, false, err
	}
	if n < 0 {
		// On a child frame's web area.
		cur := voCursorOf(a)
		if i, ok := t.byID[cur.area]; ok && cur.area != "" && cur.item == "" {
			said, err := voAreaSpeech(a, t, i)
			return said, err == nil, err
		}
		return nil, false, nil
	}
	return voSpeak(a, t, n), true, nil
}

// voAreaFirst is the position in all of the first item inside the web area
// with node id area, -1 for none.
func voAreaFirst(t *voTree, area string, all []int) int {
	a, ok := t.byID[area]
	if !ok || area == "" {
		return -1
	}
	for i, n := range all {
		for p := n; p >= 0; p = t.nodes[p].parent {
			if p == a {
				return i
			}
		}
	}
	return -1
}

// voCursorItem builds the tree of VoiceOver's cursor and finds the item in
// it: the one it followed focus to, else the one it moved to; -1 for none.
func voCursorItem(a *announcer) (*voTree, int, error) {
	cur := voCursorOf(a)
	t, err := buildVoTree(a)
	if err != nil {
		return nil, -1, err
	}
	n := -1
	if i, ok := t.byBackend[cur.focus]; ok && cur.focus != 0 {
		n, _ = voLocate(t, i)
	}
	if i, ok := t.byID[cur.item]; ok && n < 0 && cur.item != "" {
		n, _ = voLocate(t, i)
	}
	return t, n, nil
}

// voCursorElement is the item in VoiceOver's cursor, for its hint and help
// tag: the focused element when the cursor is on it or can't be found.
func voCursorElement(a *announcer) *preset.FocusedElement {
	t, n, err := voCursorItem(a)
	if err != nil || n < 0 {
		return voFocused(a)
	}
	if fe := voItemElement(a, t, n); fe != nil {
		if f := voFocused(a); f != nil && f.NodeID != 0 && fe.NodeID == f.NodeID {
			// The cursor followed focus: focus is in it, not on a group
			// it hasn't interacted with.
			return fe
		}
		return voInTree(t, n, voAncestorStates(a), voAsGroup(t, n, fe))
	}
	return voFocused(a)
}

// voAsGroup is fe, item n's element, marked as a group the VoiceOver
// cursor is on without interacting with it when n is one (an element with
// items of its own: a list, a table, a landmark), for its hint
// (preset.FocusedElement.VoiceOverGroup), and as a landmark VoiceOver reads
// through with Grouping behavior Standard (voLandmarkNode,
// preset.FocusedElement.VoiceOverLandmark; vonav.go); fe itself otherwise.
func voAsGroup(t *voTree, n int, fe *preset.FocusedElement) *preset.FocusedElement {
	if fe == nil || n < 0 || voTreeKind(t, n) != voGroup {
		return fe
	}
	g := *fe
	g.VoiceOverGroup = true
	g.VoiceOverLandmark = !t.flatGroups && voLandmarkNode(t, n)
	return &g
}

// voLandedGroup is fe, the element of backend node id a rotor or Quick
// Nav jump put VoiceOver's cursor on, marked as a group when it is one
// (voAsGroup). It reads the cursor's tree only for a group role, and only
// when the hint would be spoken.
func voLandedGroup(a *announcer, id int, fe *preset.FocusedElement) *preset.FocusedElement {
	if fe == nil || id == 0 || !voHintNeedsGroup(a) {
		return fe
	}
	if (fe.Role == nil || !voGroupRoles[*fe.Role]) && !voGroupRoles[fe.ChromeRole] && !voEmbedded(fe.ChromeRole) {
		return fe // an <embed> or <object> is a group with content (voTreeKindOf)
	}
	t, err := buildVoTree(a)
	if err != nil {
		return fe
	}
	n, ok := t.byBackend[id]
	if !ok {
		return fe
	}
	return voAsGroup(t, n, fe)
}

// noteItemHint makes the hint of fe, an item VoiceOver's cursor landed on
// without moving focus, the one waiting for VoiceOver's pause. Call it after
// saying the item.
func noteItemHint(a *announcer, fe *preset.FocusedElement) {
	if h := voHintOf(a, fe, nil); h != nil {
		a.hint = h
	}
}

// voDescribeFocus is VoiceOver's description of the item with keyboard
// focus, read as it is now: preset.Announce's full announcement of it,
// without the containers it is in; with nothing focused, the web area.
func voDescribeFocus(a *announcer) ([]string, error) {
	fe := voFocused(a)
	if fe != nil {
		// deepFocus, not focusObject: VoiceOver's focus stays on a web
		// component's host (preset.VoiceOverFocus).
		if id, _, _, err := deepFocus(a.cdp, reportGroup); err == nil && id != "" {
			if now, err := focusedOf(a.cdp, id); err == nil && now != nil {
				fe = preset.VoiceOverFocus(now) // inside a date, time or media element, Chrome's focus there
			}
		}
	}
	if fe == nil {
		return voWebAreaSpeech(a, preset.VoiceOverWebAreaIn(voLocaleOf(a)))
	}
	// Chrome's image annotation, an unnamed image's URL tail (voimage.go).
	item := *voImageURLFocused(a, voImageFocused(a, fe))
	item.Context, item.VoiceOverDescriptionList = nil, nil
	return voAnnounce(a, &item, nil), nil
}

// voWebAreaSpeech is VoiceOver's description of the web area itself: its
// title, then word (preset.VoiceOverWebAreaIn).
func voWebAreaSpeech(a *announcer, word string) ([]string, error) {
	var title string
	if err := evalValue(a, `document.title`, &title); err != nil {
		return nil, err
	}
	return []string{strings.Join(strings.Fields(title), " "), word}, nil
}

// voWindowFrameJS is the window's place on the screen and its chrome
// around the page: [screenX, screenY, outer width less inner width, outer
// height less inner height], in CSS pixels (points at zoom 100%).
const voWindowFrameJS = `[window.screenX, window.screenY, Math.max(0, window.outerWidth - window.innerWidth), Math.max(0, window.outerHeight - window.innerHeight)]`

// voPageOrigin is where the top left of the page's viewport is in the window
// and on the screen, in points (CSS pixels at zoom 100%): the window's
// chrome is taken as above the page, with any side borders even.
func voPageOrigin(a *announcer) (win, screen [2]float64, err error) {
	var w []float64
	if err := evalValue(a, voWindowFrameJS, &w); err != nil {
		return win, screen, err
	}
	if len(w) != 4 {
		w = make([]float64, 4)
	}
	win = [2]float64{w[2] / 2, w[3] - w[2]/2}
	return win, [2]float64{win[0] + w[0], win[1] + w[1]}, nil
}

// voItemPlaceReport is VO-Fn-Command-F3 (cpvokys03): "Hear the dimensions of
// the current item and the section of the screen where it's located", its
// box's width and height (in the "Speak size and position in" unit,
// voLength) then the ninth of the screen its centre is in; pressed again
// (again true) "Hear the position of the current item and whether anything
// overlaps it", its box's top left on the screen (as VO-Fn-F5-F5 words the
// pointer's) then the items whose boxes
// cover part of it and are painted above it (any other item's but those it is
// in or holds). Apple prints no words for either (voWords, low confidence).
func voItemPlaceReport(a *announcer, again bool) (*string, bool, error) {
	handled := func(msg string) (*string, bool, error) { return &msg, true, nil }
	const unchanged = "; nothing changed, and the key didn't reach the page or NVDA."
	t, item, err := voCursorItem(a)
	if err != nil {
		return nil, true, err
	}
	n := voPointerTarget(t, voCursorOf(a), item)
	if n < 0 {
		return handled("The VoiceOver cursor isn't on an item: there was no item to measure, and nothing was said" + unchanged)
	}
	box, ok := voBoxOf(a, t, n)
	if !ok {
		return handled("The item in the VoiceOver cursor has no place on the screen (hidden or empty): nothing was said" + unchanged)
	}
	_, screen, err := voPageOrigin(a)
	if err != nil {
		return nil, true, err
	}
	if !again {
		var size []float64
		if err := evalValue(a, `[screen.width, screen.height]`, &size); err != nil {
			return nil, true, err
		}
		var view []float64
		if err := evalValue(a, `[innerWidth, innerHeight]`, &view); err != nil {
			return nil, true, err
		}
		section, offScreen := "", false
		if len(size) == 2 && size[0] > 0 && size[1] > 0 && len(view) == 2 {
			// The centre of the part of the box that is on the screen: the
			// box clipped to the page's viewport.
			l, r := max(box.left, 0), min(box.right, view[0])
			tp, bt := max(box.top, 0), min(box.bottom, view[1])
			if r <= l || bt <= tp {
				offScreen = true
			} else {
				section = voScreenSection(((l+r)/2+screen[0])/size[0], ((tp+bt)/2+screen[1])/size[1])
			}
		}
		sayVOOwn(a, fmt.Sprintf(voWords["itemSize"], voLength(a, box.right-box.left), voLength(a, box.bottom-box.top)))
		if offScreen {
			sayVOOwn(a, voWords["offScreen"])
		} else if section != "" {
			sayVOOwn(a, fmt.Sprintf(voWords["screenSection"], section))
		}
		return handled("VoiceOver said the width and height of the item in the VoiceOver cursor, in " + voUnitsName(a) + ", and the part of the screen it is in (the words are low confidence: Apple doesn't document them; VO+Fn+Command+F3 again says its position and what overlaps it)" + unchanged)
	}
	sayVOOwn(a, fmt.Sprintf(voWords["pointerAt"], voLength(a, box.left+screen[0]), voLength(a, box.top+screen[1])))
	var over []string
	var counted []int // items already listed; what is inside one is part of that overlap
	snap := voCapture(a, []string{"z-index", "position", "display"})
	boxOf := voBoxerFrom(a, t, snap)
	order := voPaintOrders(snap)
	for _, o := range voFlat(t, t.root, nil) {
		if len(over) == 3 {
			break
		}
		if o == n || voTreeRelated(t, o, n) {
			continue
		}
		inside := false
		for _, c := range counted {
			if voTreeRelated(t, o, c) {
				inside = true
				break
			}
		}
		if inside {
			continue
		}
		b, ok := boxOf(o)
		const slack = 0.5 // boxes that only touch don't overlap
		if !ok || min(b.right, box.right)-max(b.left, box.left) <= slack || min(b.bottom, box.bottom)-max(b.top, box.top) <= slack {
			continue
		}
		if !voPaintedAbove(t, order, o, n) {
			continue
		}
		if said := voSpeak(a, t, o); len(said) > 0 && said[0] != "" {
			over = append(over, said[0])
			counted = append(counted, o)
		}
	}
	if len(over) == 0 {
		sayVOOwn(a, voWords["noOverlap"])
		return handled("VoiceOver said where the item in the VoiceOver cursor is on the screen, its top left in " + voUnitsName(a) + ", and that no other item's box overlaps it (the words are low confidence: Apple doesn't document them)" + unchanged)
	}
	for _, o := range over {
		sayVOOwn(a, fmt.Sprintf(voWords["overlappedBy"], o))
	}
	return handled(fmt.Sprintf("VoiceOver said where the item in the VoiceOver cursor is on the screen, its top left in %s, and the %d item(s) whose boxes overlap it (up to 3; the words are low confidence: Apple doesn't document them)", voUnitsName(a), len(over)) + unchanged)
}

// voPaint is the page's stacking structure from one DOMSnapshot, by node
// index: parents, which nodes make a stacking context, z-index (where it
// applies) and whether a node is positioned.
type voPaint struct {
	backend    map[int]int // backend node id -> node index
	parent     []int
	context    []bool
	z          []int
	positioned []bool
}

// voPaintOrders reads the page's stacking structure from one
// DOMSnapshot.captureSnapshot. It is whether or not the element is in the
// viewport and whatever its pointer-events, and the page sees nothing of it.
// Nil when the snapshot can't be taken.
func voPaintOrders(snap *voSnapshot) *voPaint {
	if snap == nil {
		return nil
	}
	d := snap.Documents[0]
	n := len(d.Nodes.BackendNodeID)
	if len(d.Nodes.ParentIndex) != n {
		return nil
	}
	p := &voPaint{backend: map[int]int{}, parent: d.Nodes.ParentIndex, context: make([]bool, n), z: make([]int, n), positioned: make([]bool, n)}
	for i, id := range d.Nodes.BackendNodeID {
		p.backend[id] = i
	}
	str := func(i, k int) string {
		if i < len(d.Layout.Styles) && k < len(d.Layout.Styles[i]) {
			if si := d.Layout.Styles[i][k]; si >= 0 && si < len(snap.Strings) {
				return snap.Strings[si]
			}
		}
		return ""
	}
	zs := make([]string, n)
	display := make([]string, n)
	for i, ni := range d.Layout.NodeIndex {
		if ni < 0 || ni >= n {
			continue
		}
		zs[ni], display[ni] = str(i, 0), str(i, 2)
		p.positioned[ni] = str(i, 1) != "" && str(i, 1) != "static"
	}
	for _, i := range d.Layout.StackingContext.Index {
		if i >= 0 && i < len(d.Layout.NodeIndex) && d.Layout.NodeIndex[i] >= 0 && d.Layout.NodeIndex[i] < n {
			p.context[d.Layout.NodeIndex[i]] = true
		}
	}
	for ni := 0; ni < n; ni++ {
		pd := ""
		if pp := p.parent[ni]; pp >= 0 && pp < n {
			pd = display[pp]
		}
		// z-index only has an effect on a positioned element or a flex/grid item.
		item := strings.Contains(pd, "flex") || strings.Contains(pd, "grid")
		if z, err := strconv.Atoi(zs[ni]); err == nil && (p.positioned[ni] || item) {
			p.z[ni] = z
		}
	}
	return p
}

// voPaintChain is the stacking contexts holding node i (itself included), outermost
// first, starting with -1 for the page.
func voPaintChain(p *voPaint, i int) []int {
	var rev []int
	for c, k := i, 0; c >= 0 && c < len(p.parent) && k < 100000; c, k = p.parent[c], k+1 {
		if p.context[c] {
			rev = append(rev, c)
		}
	}
	out := []int{-1}
	for j := len(rev) - 1; j >= 0; j-- {
		out = append(out, rev[j])
	}
	return out
}

// voPaintRank is where node i is painted among the children of its stacking context
// s (CSS 2.1 appendix E), given i's chain ch and the depth k below s: negative
// z-index contexts, then in-flow content, then z-index auto/0 positioned
// items, then positive contexts; z and then document order within a group.
func voPaintRank(p *voPaint, i, s int, ch []int, k int) [3]int {
	if len(ch) > k { // inside a child stacking context
		c := ch[k]
		switch z := p.z[c]; {
		case z < 0:
			return [3]int{0, z, c}
		case z > 0:
			return [3]int{3, z, c}
		}
		return [3]int{2, 0, c}
	}
	// A positioned element is painted as if it made a stacking context, but its
	// positioned descendants take part in this one in tree order: the unit is
	// the nearest positioned ancestor-or-self below s.
	for c, n := i, 0; c >= 0 && c != s && n < 100000; c, n = p.parent[c], n+1 {
		if p.positioned[c] {
			return [3]int{2, 0, c}
		}
	}
	return [3]int{1, 0, i}
}

// voPaintedAbove reports whether item o is painted above item n: their
// elements are compared among the children of the nearest stacking context
// holding both (voPaintRank). False when either element is unknown or one is
// inside the other (a link inside a paragraph is part of its drawing).
func voPaintedAbove(t *voTree, p *voPaint, o, n int) bool {
	if p == nil {
		return false
	}
	oe, ne := voElementOf(t, o), voElementOf(t, n)
	if oe < 0 || ne < 0 {
		return false
	}
	io, ok1 := p.backend[t.nodes[oe].backend]
	in, ok2 := p.backend[t.nodes[ne].backend]
	if !ok1 || !ok2 {
		return false
	}
	for _, pair := range [][2]int{{io, in}, {in, io}} {
		for c, k := pair[0], 0; c >= 0 && k < 100000; c, k = p.parent[c], k+1 {
			if c == pair[1] {
				return false
			}
		}
	}
	co, cn := voPaintChain(p, io), voPaintChain(p, in)
	k := 0
	for k < len(co) && k < len(cn) && co[k] == cn[k] {
		k++
	}
	s := co[k-1]
	ro, rn := voPaintRank(p, io, s, co, k), voPaintRank(p, in, s, cn, k)
	for j := range ro {
		if ro[j] != rn[j] {
			return ro[j] > rn[j]
		}
	}
	// Both in one positioned wrapper's own pass: document order.
	return io > in
}

// voTreeRelated reports whether node o of t is node n's ancestor or
// descendant.
func voTreeRelated(t *voTree, o, n int) bool {
	for p := t.nodes[o].parent; p >= 0; p = t.nodes[p].parent {
		if p == n {
			return true
		}
	}
	for p := t.nodes[n].parent; p >= 0; p = t.nodes[p].parent {
		if p == o {
			return true
		}
	}
	return false
}

// voScreenSection names the ninth of the screen a point fx, fy (fractions of
// its width and height from its top left) is in: "top left", "top",
// "center", "bottom right" (voWords, low confidence).
func voScreenSection(fx, fy float64) string {
	third := func(f float64) int { return min(max(int(f*3), 0), 2) }
	rows := []string{voWords["screenTop"], "", voWords["screenBottom"]}
	cols := []string{voWords["screenLeft"], "", voWords["screenRight"]}
	s := strings.TrimSpace(rows[third(fy)] + " " + cols[third(fx)])
	if s == "" {
		return voWords["screenCenter"]
	}
	return s
}

// voTextReport is VO-Fn-F3 in a text field VoiceOver interacts with
// (cpvokys06): "Reads the current word and character in the VoiceOver
// cursor", the word at VoiceOver's own position in its text (vocontrol.go;
// its first before any was read) then that word's character there; pressed
// again "Reads the total number of lines and the number of visible lines in
// a document", its lines as laid out and those its box shows. It reports
// false when VoiceOver isn't interacting with a text field.
func voTextReport(a *announcer) (*string, bool, error) {
	handled := func(msg string) (*string, bool, error) { return &msg, true, nil }
	const unchanged = "; nothing changed, and the key didn't reach the page or NVDA."
	cur := voCursorOf(a)
	if cur.control == "" {
		return nil, false, nil
	}
	t, item, err := voCursorItem(a)
	if err != nil {
		return nil, true, err
	}
	if item < 0 || t.nodes[item].id != cur.control {
		return nil, false, nil
	}
	el := voElementOf(t, item)
	if voInteractKindOf(a, t, el) != voTextControl {
		return nil, false, nil
	}
	ft := voFieldTextOf(a, t, el, &cur.text)
	if !ft.ok {
		return handled("VoiceOver couldn't read the text field's text: nothing was said" + unchanged)
	}
	if cur.repeats%2 == 1 {
		total := len(ft.lines)
		_, visible := voVisibleLines(a, t, el, total)
		lines := fmt.Sprintf(voWords["lineCount"], total)
		if total == 1 {
			lines = voWords["lineCountOne"]
		}
		sayVOOwn(a, lines, fmt.Sprintf(voWords["visibleLines"], visible))
		return handled("VoiceOver said how many lines the text field's text has, as laid out, and how many its box shows (the words are low confidence: Apple doesn't document them)" + unchanged)
	}
	pos := 0
	if cur.text.read {
		pos = cur.text.at
	}
	words := voWordSpans(ft.text)
	w := -1
	for i, s := range words {
		if s[1] > pos {
			w = i
			break
		}
	}
	if w < 0 {
		sayVO(a, "blank")
		return handled("There is no word at VoiceOver's position in the text field: it said \"blank\"" + unchanged)
	}
	at := max(pos, words[w][0])
	r := ft.text[at]
	said := voiceOverWordText(voSpeechOf(a), ft.text[words[w][0]:words[w][1]])
	sayVO(a, append(said, voCapital(voTextOf(a), r, voCharName(langOf(a), r, false))...)...)
	return handled("VoiceOver read the word and the character at its own position in the text field it interacts with (VO+Fn+F3 again says its line counts)" + unchanged)
}

// voVisibleLines are the lines of text field el of t (total of them, as laid
// out) its box shows: the first, and how many (all of them when that can't
// be read).
func voVisibleLines(a *announcer, t *voTree, el, total int) (first, n int) {
	fit := struct{ Fit, Skipped int }{Fit: total} // all lines visible when it can't be read
	if obj, err := resolveBackend(a.cdp, t.nodes[el].backend, voGroupName); err == nil && obj != "" {
		// Best effort: the fit stays all lines when it can't be read.
		_ = callOn(a, obj, voVisibleLinesJS, &fit)
		a.cdp.Send("Runtime.releaseObjectGroup", map[string]any{"objectGroup": voGroupName}) //nolint:errcheck // best-effort cleanup
	}
	first = min(max(fit.Skipped, 0), total)
	return first, min(max(fit.Fit, 0), total-first)
}

// voVisibleLinesJS is how many lines of its text this text field's box
// shows (Fit: its content height, within the viewport, over its line
// height) and how many it has scrolled past (Skipped).
const voVisibleLinesJS = `function () {
  const el = this.nodeType === 1 ? this : this.parentElement;
  if (!el) return null;
  const cs = getComputedStyle(el);
  let lh = parseFloat(cs.lineHeight);
  if (!(lh > 0)) lh = (parseFloat(cs.fontSize) || 16) * 1.2;
  const r = el.getBoundingClientRect();
  const padTop = parseFloat(cs.paddingTop) || 0, padBottom = parseFloat(cs.paddingBottom) || 0;
  const top = r.top + el.clientTop + padTop;
  const bottom = Math.min(top + el.clientHeight - padTop - padBottom, innerHeight);
  const h = Math.max(0, bottom - Math.max(top, 0));
  return { Fit: Math.round(h / lh), Skipped: Math.floor(el.scrollTop / lh + 0.01) };
}`

// voPointer is where the mouse pointer is, in the page's CSS pixels from
// the top left of the viewport: where the last hover, NVDA's or
// VoiceOver's pointer move left it.
func voPointer(a *announcer) (x, y float64) {
	if a.nvda == nil {
		return 0, 0
	}
	return a.nvda.mouseX, a.nvda.mouseY
}

// voPointerMoved records that VoiceOver moved the real pointer to (x, y),
// for VO-Fn-F5 and NVDA's mouse keys after it, without NVDA's mouse
// tracking hearing it: no mouseMovedLocked, as NVDA hears no VO key.
func voPointerMoved(a *announcer, x, y float64) {
	if a.nvda != nil {
		a.nvda.mouseX, a.nvda.mouseY = x, y
	}
}

// voPointerItem is VoiceOver's item in t under the pointer at (x, y) (the
// item the node there is in, as its hit test finds it, going into child
// frames and taking only a node whose box holds the point), -1 for none:
// nothing there but a web area. area is that web area's node when it is a
// child frame's (the hit test stops at the frame's own web area), -1 for the
// page's.
func voPointerItem(a *announcer, t *voTree, x, y float64) (item, area int, err error) {
	var res struct {
		BackendNodeID int    `json:"backendNodeId"`
		FrameID       string `json:"frameId"`
	}
	if err := cdpSend(a.cdp, "DOM.getNodeForLocation", map[string]any{
		"x": int(math.Floor(x)), "y": int(math.Floor(y)),
	}, &res); err != nil {
		// No node at the point (outside the viewport): the web area.
		return -1, -1, nil //nolint:nilerr // CDP reports no node as an error
	}
	n, ok := t.byBackend[res.BackendNodeID]
	if !ok {
		// A node the tree has none for (a frame's <html>): the web area of
		// the frame it is in.
		frames, _ := childFrames(a.cdp)
		for _, f := range frames {
			if f.id == res.FrameID {
				if w, ok := t.byBackend[f.doc]; ok {
					return -1, w, nil
				}
			}
		}
		return -1, -1, nil
	}
	for p := n; p >= 0; p = t.nodes[p].parent {
		if p != t.root && t.nodes[p].role == "RootWebArea" {
			// A child frame's web area: not the frame item around it.
			break
		}
		if it, _ := voLocate(t, p); it >= 0 {
			return it, -1, nil
		}
	}
	// The web area the node is in, when a child frame's.
	area = -1
	for p := n; p >= 0; p = t.nodes[p].parent {
		if p != t.root && t.nodes[p].role == "RootWebArea" {
			area = p
			break
		}
	}
	// The element there is no item (a paragraph's own box): the item inside
	// it whose box holds the point, as Chromium's hit test takes a child
	// whose bounds contain the point.
	queue := []int{n}
	for seen := 0; len(queue) > 0 && seen < 200; seen++ {
		d := queue[0]
		queue = queue[1:]
		queue = append(queue, t.nodes[d].children...)
		if d == n || t.nodes[d].backend == 0 {
			continue
		}
		if it, _ := voLocate(t, d); it != d {
			continue
		}
		var q struct {
			Quads [][]float64 `json:"quads"`
		}
		if cdpSend(a.cdp, "DOM.getContentQuads", map[string]any{"backendNodeId": t.nodes[d].backend}, &q) != nil {
			continue
		}
		for _, quad := range q.Quads {
			if len(quad) != 8 {
				continue
			}
			minX, maxX, minY, maxY := quad[0], quad[0], quad[1], quad[1]
			for i := 0; i < 8; i += 2 {
				minX, maxX = min(minX, quad[i]), max(maxX, quad[i])
				minY, maxY = min(minY, quad[i+1]), max(maxY, quad[i+1])
			}
			if x >= minX && x <= maxX && y >= minY && y <= maxY {
				return d, -1, nil
			}
		}
	}
	return -1, area, nil
}

// voAreaSpeech is VoiceOver's description of the web area at node area of t
// (a child frame's: its title, then preset.VoiceOverWebAreaIn), the page's for -1.
func voAreaSpeech(a *announcer, t *voTree, area int) ([]string, error) {
	if area < 0 {
		return voWebAreaSpeech(a, preset.VoiceOverWebAreaIn(voLocaleOf(a)))
	}
	return []string{strings.Join(strings.Fields(t.nodes[area].name), " "), preset.VoiceOverWebAreaIn(voLocaleOf(a))}, nil
}

// insertionPointJS is where the caret is in the text item this is (a text
// field's value, an editable element's text), as its offset right (X) and
// down (Y) from the top-left corner of the item's box, in CSS pixels; null
// for no text item or no caret in it. In an editable element the caret is a
// collapsed Range's rectangle (getClientRects, its node's box where an empty
// line gives none); in an <input> or <textarea>, whose text has no Range,
// it is that of a mirror: a hidden copy of the field's box and text styles
// holding its value up to the caret, then a marker (as a password field
// shows its value, in bullets), less the field's scroll offset.
const insertionPointJS = `function () {
  const box = this.getBoundingClientRect();
  let x, y;
  try {
    const doc = this.ownerDocument;
    if (this.isContentEditable) {
      const s = doc.getSelection();
      if (!s || !s.rangeCount || !this.contains(s.focusNode)) return null;
      let n = s.focusNode, o = s.focusOffset;
      if (n.nodeType === 1 && n.childNodes[o] && n.childNodes[o].nodeType === 3) {
        n = n.childNodes[o];
        o = 0;
      }
      const r = doc.createRange();
      r.setStart(n, o);
      r.collapse(true);
      let rect = r.getClientRects()[0];
      if (!rect && n.nodeType === 1 && o > 0 && !n.childNodes[o]) {
        // A caret after an element's last child (an editable's own child
        // count): the end of the deepest last descendant before it.
        // Source whitespace that renders nothing (a text node with no
        // rectangles) is skipped.
        const last = (e) => {
          for (let c = e.lastChild; c; c = c.previousSibling) {
            if (c.nodeType === 3) {
              const t = doc.createRange();
              t.selectNodeContents(c);
              if (t.getClientRects().length) return c;
            } else if (c.nodeType === 1) {
              return last(c) || c;
            }
          }
          return null;
        };
        let p = null;
        for (let c = n.childNodes[o - 1]; c && !p; c = c.previousSibling) {
          if (c.nodeType === 3) {
            const t = doc.createRange();
            t.selectNodeContents(c);
            if (t.getClientRects().length) p = c;
          } else if (c.nodeType === 1) {
            p = last(c) || c;
          }
        }
        if (!p) p = n;
        if (p.nodeType === 3) {
          r.setStart(p, p.length);
          r.collapse(true);
          const rs = r.getClientRects();
          rect = rs[rs.length - 1];
        } else if (p.nodeType === 1) {
          rect = p.getBoundingClientRect();
          if (p.localName !== 'br') rect = { left: rect.right, top: rect.top };
        }
        if (rect) {
          x = rect.left - box.left;
          y = rect.top - box.top;
          return { X: Math.max(0, x), Y: Math.max(0, y) };
        }
      }
      if (!rect) {
        const el = n.nodeType === 1 ? (n.childNodes[o] && n.childNodes[o].nodeType === 1 ? n.childNodes[o] : n) : n.parentElement;
        if (!el) return null;
        rect = el.getBoundingClientRect();
      }
      x = rect.left - box.left;
      y = rect.top - box.top;
    } else if (typeof this.value === 'string' && typeof this.selectionStart === 'number') {
      const pos = this.selectionDirection === 'backward' ? this.selectionStart : this.selectionEnd;
      const cs = doc.defaultView.getComputedStyle(this);
      const input = this.localName === 'input';
      const m = doc.createElement('div');
      for (const p of ['direction', 'boxSizing', 'width', 'height', 'borderTopWidth', 'borderRightWidth',
        'borderBottomWidth', 'borderLeftWidth', 'borderStyle', 'paddingTop', 'paddingRight', 'paddingBottom',
        'paddingLeft', 'fontStyle', 'fontVariant', 'fontWeight', 'fontStretch', 'fontSize', 'fontFamily',
        'lineHeight', 'textAlign', 'textTransform', 'textIndent', 'letterSpacing', 'wordSpacing', 'tabSize']) {
        m.style[p] = cs[p];
      }
      Object.assign(m.style, { position: 'absolute', left: '0', top: '0', visibility: 'hidden', overflow: 'hidden',
        whiteSpace: input ? 'pre' : 'pre-wrap', overflowWrap: input ? 'normal' : 'break-word' });
      const value = this.type === 'password' ? '•'.repeat(this.value.length) : this.value;
      m.textContent = value.slice(0, pos);
      const mark = doc.createElement('span');
      mark.textContent = value.slice(pos) || '.';
      m.appendChild(mark);
      (doc.body || doc.documentElement).appendChild(m);
      try {
        const mr = m.getBoundingClientRect(), sr = mark.getClientRects()[0] || mark.getBoundingClientRect();
        x = sr.left - mr.left - this.scrollLeft;
        // A one-line field centres its line in its content box.
        y = input ? this.clientTop + (this.clientHeight - sr.height) / 2 : sr.top - mr.top - this.scrollTop;
      } finally {
        m.remove();
      }
    } else {
      return null;
    }
  } catch (e) {
    return null;
  }
  return { X: Math.max(0, x), Y: Math.max(0, y) };
}`

// voFocusRoleWord is the focused text item's role as VoiceOver speaks it
// (preset.VoiceOverRoleWords: "edit text", "text entry area", "search text
// field", "secure edit text"), for VO-Fn-F4-F4's "top-left corner of edit
// text"; "edit text" when VoiceOver has none for it (an editable element without a role).
func voFocusRoleWord(a *announcer) string {
	if fe := voFocused(a); fe != nil {
		only := preset.FocusedElement{Role: fe.Role, ChromeRole: fe.ChromeRole}
		// Role only: no popup or autocomplete words (Apple's example ends
		// "of edit text").
		only.RoleDescription = fe.RoleDescription
		only.Protected, only.InputType, only.Multiline = fe.Protected, fe.InputType, fe.Multiline
		if ws := preset.VoiceOverRoleWords(&only, a.lang, voOptions(a)); len(ws) > 0 {
			// A combo box's implicit "list box pop-up" comes first: the sentence
			// names the role alone.
			if derefString(fe.Role) == "combobox" && len(ws) > 1 {
				ws = ws[len(ws)-1:]
			}
			return strings.Join(ws, " ")
		}
	}
	textbox := "textbox"
	return strings.Join(preset.VoiceOverRoleWords(&preset.FocusedElement{Role: &textbox}, a.lang, voOptions(a)), " ")
}

// langOf is the English a's VoiceOver is worded in, US English with no a; its
// locale (voLocaleOf) is over it.
func langOf(a *announcer) preset.Language {
	if a == nil || a.lang == "" {
		return preset.LanguageEnUS
	}
	return a.lang
}

// voGroupItemMarker is the list marker said before text item n: n is the
// first item of a list item that is a group (text with a link or a nested
// list in it), as the Item Chooser lists it. "" for any other text.
func voGroupItemMarker(t *voTree, n int) string {
	for p := t.nodes[n].parent; p >= 0 && p != t.root; p = t.nodes[p].parent {
		if t.nodes[p].role != "listitem" || t.nodes[p].ignored {
			continue
		}
		if voTreeKind(t, p) == voLeaf {
			return ""
		}
		if items := voItems(t, p); len(items) > 0 && items[0] == n {
			return voListMarker(t, p)
		}
		return ""
	}
	return ""
}

// voIsList matches Chromium's IsList: lists, list boxes, list grids,
// bibliographies and description lists. A <dl> has no ARIA role; its Chromium
// role is the field's ChromeRole.
func voIsList(f preset.BrowseField) bool {
	return f.ChromeRole == "DescriptionList" || roleIn("list", "listbox", "listgrid", "doc-bibliography")(f)
}

// voScrollReading is voScrollToItem for an item VoiceOver reads on its way
// through the page (VO-A, a page's auto-speak): the page then draws a frame
// before the cursor moves on, as it does while VoiceOver speaks, so what the
// scroll brought into view (IntersectionObserver, scroll-driven loading)
// fires for every item, not only the last. The frames are awaited only when
// the scroll moved the item (or the page). Called for an item outside the
// viewport: three round trips (resolve, call, release), and the two frames
// only when the scroll moved something. Best effort.
func voScrollReading(a *announcer, t *voTree, n int) {
	for n >= 0 && t.nodes[n].backend == 0 {
		n = t.nodes[n].parent
	}
	if n < 0 || a.cdp == nil {
		return
	}
	var node struct {
		Object struct {
			ObjectID string `json:"objectId"`
		} `json:"object"`
	}
	if err := cdpSend(a.cdp, "DOM.resolveNode", map[string]any{"backendNodeId": t.nodes[n].backend}, &node); err != nil || node.Object.ObjectID == "" {
		return
	}
	defer func() {
		_ = cdpSend(a.cdp, "Runtime.releaseObject", map[string]any{"objectId": node.Object.ObjectID}, &map[string]any{})
	}()
	_ = cdpSend(a.cdp, "Runtime.callFunctionOn", map[string]any{
		"objectId": node.Object.ObjectID,
		"functionDeclaration": `async function () {
  const e = this.nodeType === 1 ? this : this.parentElement;
  if (!e || !e.scrollIntoViewIfNeeded) return;
  const pos = () => { const b = e.getBoundingClientRect(); return [b.top, b.left, window.scrollX, window.scrollY].join(); };
  const before = pos();
  try { e.scrollIntoViewIfNeeded(); } catch (err) { return; }
  if (pos() === before) return;
  await new Promise((r) => requestAnimationFrame(() => requestAnimationFrame(() => r())));
}`,
		"awaitPromise": true,
	}, &map[string]any{})
}

// voScrollReader returns the scroll for items VoiceOver reads on its way
// through the page (VO-A, a page's auto-speak), to be called for each item in
// turn. An item already inside the viewport costs no CDP call: one snapshot
// of the page's boxes answers for every item. Boxes are in page coordinates,
// so a scroll only changes the scroll offset, which one small evaluate
// re-reads. When a page-side MutationObserver saw the document change (child
// list or text, not attributes), boxes may be stale: each item is then checked
// alone (DOM.getContentQuads), one call per item, and the snapshot is not
// retaken. The cost follows the number of viewports read, not
// the number of items. An item outside the viewport (or with no box in the
// page's own document, as in a frame) is scrolled by voScrollReading. Best
// effort.
func voScrollReader(a *announcer, t *voTree) func(n int) {
	var boxes map[int][4]float64 // backend node -> x, y, width, height in the page
	var view [4]float64          // the viewport in the page: x, y, width, height
	fresh := false
	stale := false // the document changed since the snapshot
	// probe reads the scroll offset and viewport size, and whether the
	// document changed since the last probe (installing the observer first).
	probe := func() (changed, ok bool) {
		var res struct {
			Result struct {
				Value struct {
					X, Y, W, H float64
					Mut        bool
				} `json:"value"`
			} `json:"result"`
		}
		if cdpSend(a.cdp, "Runtime.evaluate", map[string]any{
			"returnByValue": true,
			"expression": `(() => {
  if (!window.__aclioVoMut) {
    const s = { dirty: true };
    new MutationObserver(() => { s.dirty = true; }).observe(document, { subtree: true, childList: true, characterData: true });
    Object.defineProperty(window, '__aclioVoMut', { value: s });
  }
  const s = window.__aclioVoMut, m = s.dirty;
  s.dirty = false;
  return { x: window.scrollX, y: window.scrollY, w: window.innerWidth, h: window.innerHeight, mut: m };
})()`,
		}, &res) != nil {
			return false, false
		}
		v := res.Result.Value
		view = [4]float64{v.X, v.Y, v.W, v.H}
		return v.Mut, true
	}
	refresh := func() {
		fresh = false
		boxes = nil
		snap := voCapture(a, nil)
		if snap == nil {
			return
		}
		d := snap.Documents[0] // the page's own document; a frame's boxes are its own
		boxes = map[int][4]float64{}
		for i, ni := range d.Layout.NodeIndex {
			if ni >= 0 && ni < len(d.Nodes.BackendNodeID) && i < len(d.Layout.Bounds) && len(d.Layout.Bounds[i]) == 4 {
				b := d.Layout.Bounds[i]
				boxes[d.Nodes.BackendNodeID[ni]] = [4]float64{b[0], b[1], b[2], b[3]}
			}
		}
		fresh = true
	}
	update := func() {
		changed, ok := probe()
		if !ok {
			fresh = false
			return
		}
		if boxes == nil {
			refresh()
			stale = false
		} else if changed {
			stale = true
		}
	}
	// quadsInView checks one item against the viewport with a single
	// DOM.getContentQuads (viewport coordinates), for when the page-wide boxes
	// are stale.
	quadsInView := func(backend int) bool {
		var q struct {
			Quads [][]float64 `json:"quads"`
		}
		if cdpSend(a.cdp, "DOM.getContentQuads", map[string]any{"backendNodeId": backend}, &q) != nil || len(q.Quads) == 0 {
			return false
		}
		for _, qd := range q.Quads {
			if len(qd) != 8 {
				return false
			}
			for i := 0; i < 8; i += 2 {
				if qd[i] < 0 || qd[i+1] < 0 || qd[i] > view[2] || qd[i+1] > view[3] {
					return false
				}
			}
		}
		return true
	}
	started := false
	return func(n int) {
		for n >= 0 && t.nodes[n].backend == 0 {
			n = t.nodes[n].parent
		}
		if n < 0 || a.cdp == nil {
			return
		}
		if !started || !fresh {
			started = true
			update()
		}
		if stale && fresh {
			// The document changed (lazy loading): boxes may have moved. Check
			// the item alone, one call per item; the snapshot is not retaken
			// (it costs the page size each time).
			if quadsInView(t.nodes[n].backend) {
				return
			}
		}
		if b, ok := boxes[t.nodes[n].backend]; ok && fresh && !stale &&
			b[0] >= view[0] && b[1] >= view[1] && b[0]+b[2] <= view[0]+view[2] && b[1]+b[3] <= view[1]+view[3] {
			return // already in view
		}
		voScrollReading(a, t, n)
		update() // the page may have moved or changed
	}
}
