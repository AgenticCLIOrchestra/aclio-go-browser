package session

import (
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// Chrome's download bubble on Windows, as NVDA meets it, and on the Mac, as
// VoiceOver meets it (below).
//
// A download the page starts (an <a download> clicked, a response with
// Content-Disposition: attachment, a blob: or data: URL downloaded) has
// Chrome show its download bubble's partial view, anchored to the Downloads
// button in its toolbar (DownloadToolbarUIController::ShowDetails). The
// partial view shows up without the user asking for it, so Chrome shows it
// inactive, without taking focus from the page (ShouldShowBubbleAsInactive:
// primary_view_mode_ is kPartial), and announces
// IDS_SHOW_BUBBLE_INACTIVE_DESCRIPTION on its root view
// (OnBubbleAnchorAssembled: GetViewAccessibility().AnnounceText). On Windows
// views hands that to the screen reader as an alert event on a role=alert
// view named by the text (AXPlatformNodeWin maps Event::kAlert to
// EVENT_SYSTEM_ALERT; medium confidence, as ui/views isn't in the chromium
// reference), which NVDA's IAccessible event_alert speaks as an object on
// focus (NVDAObjects/IAccessible/__init__.py: role ALERT with a name, focus
// not inside it; speech.speakObject, OutputReason.FOCUS): the text, then
// "alert". The bubble's window has the browser window as its root owner, so
// eventHandler.shouldAcceptEvent lets the event through though the bubble
// isn't the foreground window. Asleep (NVDA+Shift+S in Chrome), NVDA says
// nothing: the bubble is Chrome's. A download that begins while the bubble
// is already open adds its row, unannounced (ShowDetails does nothing then).
//
// With a screen reader running Chrome never closes the partial view on its
// timer (GetAutoCloseDelay returns TimeDelta::Max() under
// AXMode::kScreenReader; without one it closes after
// kAutoClosePartialViewDelay, 5 seconds). While it is inactive, a mouse press
// in Chrome's window or Escape closes it (BubbleCloser; Escape goes on to
// the page as well); focused, it closes as it loses focus (the
// BubbleDialogDelegate's close-on-deactivate) or on Escape.
//
// The Downloads toolbar button's tooltip, its accessible name, follows the
// downloads (UpdateDownloadIcon): IDS_TOOLTIP_DOWNLOAD_ICON with none,
// IDS_DOWNLOAD_BUBBLE_TOOLTIP_IN_PROGRESS_COUNT ("1 download in progress")
// while any is in progress, then IDS_TOOLTIP_DOWNLOAD_ICON_NEW_DOWNLOAD
// ("New download available") once none is and the icon is still active (a
// completed download nobody acted on; it stays so here, as opening the
// download or the full bubble from the button isn't simulated). NVDA
// doesn't speak a name change of an object without focus: the button's name
// is heard through object navigation (Chrome's window's tool bar, see
// winreview.go) and is in the action's result.
//
// Focus reaches the bubble with F6 or Shift+F6 from the page, the address bar
// or the permission prompt (Chrome activates an inactive bubble before
// rotating its panes, ActivateFirstInactiveBubbleForAccessibility), or with
// Alt+Shift+A (IDC_FOCUS_INACTIVE_POPUP_FOR_ACCESSIBILITY, which the
// announcement names). It is a views dialog, as the permission prompt is
// (see notifications.go): focus lands on its first row's button, and NVDA
// says the dialog ("Recent download history", "dialog", the bubble's title,
// IDS_DOWNLOAD_BUBBLE_HEADER_LABEL, not shown but its accessible title), then
// the button. Each row is the row's button, named its file name, a space and
// its status line (DownloadBubbleRowView::UpdateLabels), then its quick
// actions (QuickActionsForDownload: Pause and Cancel while in progress, Show
// in folder and Open once complete, named by
// GetAccessibleNameForQuickAction, the file name in them). Tab and Shift+Tab,
// and the arrow keys (SetEnableArrowKeyTraversal), go round the controls;
// Escape closes the bubble, focus back in the page (returnToDocument); F6
// goes on to the permission prompt or the address bar, Shift+F6 back to the
// page, the bubble closing as it loses focus. Pressing a button (opening the
// file, its folder, pausing or cancelling) isn't simulated. NVDA's object
// navigation goes over the dialog and its controls while it has focus (see
// winreview.go). A status that changes while a row's control has focus isn't
// spoken (NVDA would hear the focused button's name change).
//
// The downloads are Chrome's DevTools protocol's: Browser.setDownloadBehavior
// with eventsEnabled on a browser session of the session's own, then
// Browser.downloadWillBegin (the file name Chrome suggests) and
// Browser.downloadProgress (bytes received, the total, the state). The
// behavior set is "default", for the browser's default context, so
// Playwright's own handling of its context's downloads stays. In a persistent
// context (a profile directory) Playwright's context is the default one, and
// "default" there would drop Playwright's own override, so the call replaces
// it with allowAndName into a directory of the session's own in the temporary
// directory (removed as the session ends): Playwright's Download artifacts
// then no longer point at where the files are.
//
// The action during which a download began reports its file name, its size
// and state, and the bubble (downloadsReported).
//
// VoiceOver, on whatever NVDA's mode (it is a separate program), meets the
// bubble as on macOS. The same AnnounceText reaches ax_platform_node_mac.mm
// there: ViewAccessibility::AnnounceText calls AnnounceAlert, at
// AriaNotificationPriority::kHigh, which AXPlatformNodeMac::AnnounceTextAs
// hands to PostAnnouncementNotification with is_polite false, posting
// NSAccessibilityAnnouncementRequestedNotification on the window at
// NSAccessibilityPriorityHigh. So VoiceOver says the Mac's string
// (downloadWords.inactiveMac, "… Press Command-Shift-Option A …", the
// grd's is_macosx variant) at once, cutting off what it was saying
// (voHighPriority), unlike the find bar's polite count (Medium, queued:
// findCountChanged); it is listed in VO+N's Notifications menu
// (voRecordNotification). Confidence: high on the legacy route, medium-high
// overall (with the views accessibility tree on, it is an ARIA notification
// at kHigh, which should map to High as well); medium-low on its order
// among VoiceOver's other speech. As for the find bar's count, VoiceOver
// Utility's "Enable Web Announcements" off (VoiceOverWebAnnouncementsOff)
// silences it too: the simulation takes that setting to cover every
// announcement Chrome posts, its own interface's included (low confidence:
// Apple names it for web content). Asleep, NVDA's sleep mode leaves
// VoiceOver as it is.
//
// Chrome binds Command-Shift-Option-A to IDC_FOCUS_INACTIVE_POPUP_FOR_ACCESSIBILITY
// on the Mac (global_keyboard_shortcuts_mac.mm's
// GetShortcutsNotPresentInMainMenu; browserkeys.go): with the bubble open
// without focus it focuses it as Alt+Shift+A does, the key going to the
// page first (a keydown handler cancelling it stops Chrome) and not
// reaching NVDA's speech. Focus entering the bubble (that key, F6 or
// Alt+Shift+A) VoiceOver speaks as it does the permission bubble's views
// dialog (see notifications.go): with "Automatically speak text in dialog
// boxes" on, the bubble's title ("Recent download history"), its role word
// (voWords["jsDialog"], "dialog"), then the focused row's button in its
// focus wording (its name, "button"); with it off, the button alone
// (sayDownloadBubbleVO). The status line's "•" is read at VoiceOver's
// punctuation level, not NVDA's symbols. Tab, Shift+Tab and the arrow keys
// are spoken as focus moves; VO+ArrowRight / VO+ArrowLeft move its cursor
// over the bubble's controls, focus following (both readers hearing the
// focus change), its boundary sound at either end; VO+Space would press the
// control, which isn't simulated; its other commands do nothing there, and
// no VO key reaches the page (downloadBubbleVOKey). Escape (and Shift+F6)
// closes the bubble, VoiceOver speaking the page's focus again (voFocusBack).
// Medium-low confidence in the order and the wording beyond Chromium's.

// downloadWords are Chrome's strings for its download bubble on Windows (not
// title case; the Mac's announcement apart, inactiveMac), all in one place, from
// chrome/app/generated_resources.grd
// (https://raw.githubusercontent.com/chromium/chromium/main/chrome/app/generated_resources.grd)
// and the views and download code that uses them
// (chrome/browser/ui/views/download/bubble/download_toolbar_ui_controller.cc,
// download_bubble_row_view.cc, chrome/browser/download/download_ui_model.cc,
// status_text_builder_utils.cc). The chromium reference holds none of them.
var downloadWords = struct {
	// inactive is IDS_SHOW_BUBBLE_INACTIVE_DESCRIPTION, announced as the
	// bubble shows inactive (not is_macosx); inactiveMac is its is_macosx
	// variant, which VoiceOver hears.
	inactive, inactiveMac string
	// title is the bubble's accessible title, IDS_DOWNLOAD_BUBBLE_HEADER_LABEL.
	title string
	// tooltip is the Downloads button's tooltip with nothing in progress,
	// IDS_TOOLTIP_DOWNLOAD_ICON; inProgressOne and inProgressMany its plural
	// IDS_DOWNLOAD_BUBBLE_TOOLTIP_IN_PROGRESS_COUNT (=1 and other); newDownload
	// IDS_TOOLTIP_DOWNLOAD_ICON_NEW_DOWNLOAD.
	tooltip, inProgressOne, inProgressMany, newDownload string
	// The status line: withMessage joins the bytes and a message
	// (IDS_DOWNLOAD_BUBBLE_DOWNLOAD_STATUS_MESSAGE_WITH_SEPARATOR), sizes the
	// bytes received and the total (IDS_DOWNLOAD_STATUS_SIZES); starting
	// (IDS_DOWNLOAD_STATUS_STARTING), resuming
	// (IDS_DOWNLOAD_BUBBLE_STATUS_RESUMING: in progress, no time left known)
	// and done (IDS_DOWNLOAD_BUBBLE_STATUS_DONE: completed less than a minute
	// ago) the messages; ago the elapsed time after that
	// (ui::TimeFormat::Simple, FORMAT_ELAPSED, LENGTH_LONG; one, many);
	// canceled IDS_DOWNLOAD_STATUS_CANCELLED (CDP reports an interrupted download
	// as canceled too, where Chrome words its error: IDS_DOWNLOAD_BUBBLE_INTERRUPTED_STATUS_*).
	withMessage, sizes, starting, resuming, done, canceled string
	// withSymbol is IDS_DOWNLOAD_BUBBLE_DOWNLOAD_STATUS_WITH_SYMBOL: the sizes and
	// the time left; the time left is ui::TimeFormat FORMAT_REMAINING
	// LENGTH_LONG (secondLeft, secondsLeft, minuteLeft, minutesLeft, hourLeft,
	// hoursLeft, dayLeft, daysLeft).
	withSymbol                                                string
	secondLeft, secondsLeft, minuteLeft, minutesLeft          string
	hourLeft, hoursLeft, dayLeft, daysLeft                    string
	minuteAgo, minutesAgo, hourAgo, hoursAgo, dayAgo, daysAgo string
	// The quick actions' accessible names
	// (IDS_DOWNLOAD_BUBBLE_*_QUICK_ACTION_ACCESSIBILITY), the file name in
	// them.
	pause, cancel, showInFolder, open string
	// units are ui::FormatBytes' (IDS_APP_BYTES … IDS_APP_PETABYTES).
	units []string
}{
	inactive:       "This dialog is not currently focused. Press Alt-Shift A to focus this dialog.",
	inactiveMac:    "This dialog is not currently focused. Press Command-Shift-Option A to focus this dialog.",
	title:          "Recent download history",
	tooltip:        "Downloads",
	inProgressOne:  "1 download in progress",
	inProgressMany: "%d downloads in progress",
	newDownload:    "New download available",
	withMessage:    "%s • %s",
	sizes:          "%s/%s",
	starting:       "Starting...",
	resuming:       "Resuming...",
	withSymbol:     "↓ %s • %s",
	secondLeft:     "1 second left",
	secondsLeft:    "%d seconds left",
	minuteLeft:     "1 minute left",
	minutesLeft:    "%d minutes left",
	hourLeft:       "1 hour left",
	hoursLeft:      "%d hours left",
	dayLeft:        "1 day left",
	daysLeft:       "%d days left",
	done:           "Done",
	canceled:       "Canceled",
	minuteAgo:      "1 minute ago",
	minutesAgo:     "%d minutes ago",
	hourAgo:        "1 hour ago",
	hoursAgo:       "%d hours ago",
	dayAgo:         "1 day ago",
	daysAgo:        "%d days ago",
	pause:          "Pause %s",
	cancel:         "Cancel %s",
	showInFolder:   "Show %s in folder",
	open:           "Open %s",
	units:          []string{"%s B", "%s KB", "%s MB", "%s GB", "%s TB", "%s PB"},
}

// The downloads' states, as Browser.downloadProgress names them.
const (
	dlInProgress = "inProgress"
	dlCompleted  = "completed"
	dlCanceled   = "canceled"
)

// downloadBubbleNode is the NodeID of the bubble's first control (the others
// follow it).
const downloadBubbleNode = 5000

// dlItem is a download of the session.
type dlItem struct {
	guid, name, url string
	state           string // dlInProgress, dlCompleted or dlCanceled
	received, total int64
	doneAt          time.Time // when it completed
	// lastAt and lastBytes are the last progress event's time (the download's
	// beginning at first) and bytes; rate is the bytes a second since then (0
	// before one is known).
	lastAt    time.Time
	lastBytes int64
	rate      float64
	// reported is the state an action's result last said it was in ("" for
	// none yet).
	reported string
}

// dlState is Chrome's downloads and its download bubble, in nvdaState.
type dlState struct {
	items []*dlItem // every download of the session, newest first
	// shown is set while the bubble's partial view is open, rows its rows
	// (the downloads begun since it opened), newest first.
	shown bool
	rows  []*dlItem
	// active is the Downloads icon's active state: a download completed that
	// nobody acted on.
	active bool
	// focused is set while the bubble has focus, focus the focused control
	// (an index of dlControls); last is the control NVDA spoke last (nil
	// before any, or since focus left).
	focused bool
	focus   int
	last    *preset.FocusedElement
	// voLast is the control VoiceOver spoke last as focus (nil before any,
	// or since focus left); voCursor is the VoiceOver cursor's control (an
	// index of dlControls) while the bubble has focus.
	voLast   *preset.FocusedElement
	voCursor int
	// told is set once an action's result has said the bubble opened.
	told bool
}

// downloadsOf is st's downloads, made on first use.
func downloadsOf(st *nvdaState) *dlState {
	if st.downloads == nil {
		st.downloads = &dlState{}
	}
	return st.downloads
}

// find is the download guid, nil for none.
func dlFind(ds *dlState, guid string) *dlItem {
	for _, it := range ds.items {
		if it.guid == guid {
			return it
		}
	}
	return nil
}

// begin notes download guid of file name from url, and reports whether
// Chrome's bubble opened for it (and announces it): it does when it was
// closed; open, the download's row is added at the top.
func dlBegin(ds *dlState, guid, name, url string, now time.Time) bool {
	if dlFind(ds, guid) != nil {
		return false
	}
	it := &dlItem{guid: guid, name: name, url: url, state: dlInProgress, lastAt: now}
	ds.items = append([]*dlItem{it}, ds.items...)
	if !ds.shown {
		ds.shown, ds.rows, ds.focus, ds.told, ds.focused, ds.last = true, []*dlItem{it}, 0, false, false, nil
		ds.voLast, ds.voCursor = nil, 0
		return true
	}
	ds.rows = append([]*dlItem{it}, ds.rows...)
	if ds.focused {
		ds.focus += len(dlRowControls(it)) // the same control keeps focus
		ds.voCursor += len(dlRowControls(it))
	}
	return false
}

// dlProgress notes download guid's state and bytes at now, and the rate its
// bytes arrive at (from the bytes and time since the last event, or since the
// download began), which the time left follows.
func dlProgress(ds *dlState, guid, state string, received, total int64, now time.Time) {
	it := dlFind(ds, guid)
	if it == nil {
		return
	}
	it.received, it.total = received, total
	if it.state == dlInProgress {
		if dt := now.Sub(it.lastAt).Seconds(); received > it.lastBytes && dt > 0 {
			it.rate = float64(received-it.lastBytes) / dt
		}
		it.lastAt, it.lastBytes = now, received
	}
	if state == it.state {
		return
	}
	// The focused control is found again after the rows' controls change.
	var focused *dlControl
	if ctls := dlControls(ds); ds.focus >= 0 && ds.focus < len(ctls) {
		focused = &ctls[ds.focus]
	}
	switch state {
	case dlCompleted:
		it.state, it.doneAt = dlCompleted, now
		ds.active = true
	case dlCanceled:
		it.state = dlCanceled
	}
	ctls := dlControls(ds)
	if focused != nil {
		row := -1 // the row's button, when its action disappeared
		for i, c := range ctls {
			if c.row != focused.row {
				continue
			}
			if c.action == focused.action {
				ds.focus = i
				return
			}
			if c.action == "" {
				row = i
			}
		}
		if row >= 0 {
			ds.focus = row
			return
		}
	}
	if ds.focus >= len(ctls) {
		ds.focus = max(len(ctls)-1, 0)
	}
}

// dlCountInProgress is how many downloads are in progress.
func dlCountInProgress(ds *dlState) int {
	n := 0
	for _, it := range ds.items {
		if it.state == dlInProgress {
			n++
		}
	}
	return n
}

// tooltip is the Downloads toolbar button's tooltip, its accessible name.
func dlTooltip(ds *dlState) string {
	switch n := dlCountInProgress(ds); {
	case n == 1:
		return downloadWords.inProgressOne
	case n > 1:
		return fmt.Sprintf(downloadWords.inProgressMany, n)
	case ds.active:
		return downloadWords.newDownload
	}
	return downloadWords.tooltip
}

// close closes the bubble.
func dlClose(ds *dlState) {
	ds.shown, ds.rows, ds.focused, ds.focus, ds.last = false, nil, false, 0, nil
	ds.voLast, ds.voCursor = nil, 0
}

// byteDisplayUnits is the unit ui::GetByteDisplayUnits shows n bytes in (an
// index of downloadWords.units): bytes below 3 KiB, KB below 2 MiB, then each
// unit from one of it.
func byteDisplayUnits(n int64) int {
	thresholds := []int64{0, 3 << 10, 2 << 20, 1 << 30, 1 << 40, 1 << 50}
	u := 0
	for i, t := range thresholds {
		if n >= t {
			u = i
		}
	}
	return u
}

// formatBytesWithUnits is n in unit (ui::FormatBytesWithUnits): one decimal
// below 100 in a unit other than bytes (none for 0), digits grouped by
// thousands, the unit after it with showUnits.
func formatBytesWithUnits(n int64, unit int, showUnits bool) string {
	v := float64(n)
	for range unit {
		v /= 1024
	}
	digits := 0
	if n != 0 && unit > 0 && v < 100 {
		digits = 1
	}
	s := strconv.FormatFloat(v, 'f', digits, 64)
	whole, frac, _ := strings.Cut(s, ".")
	var g strings.Builder
	for i, r := range whole {
		if i > 0 && (len(whole)-i)%3 == 0 {
			g.WriteByte(',')
		}
		g.WriteRune(r)
	}
	s = g.String()
	if frac != "" {
		s += "." + frac
	}
	if showUnits {
		s = fmt.Sprintf(downloadWords.units[unit], s)
	}
	return s
}

// formatBytes is ui::FormatBytes: n in its display unit.
func formatBytes(n int64) string {
	return formatBytesWithUnits(n, byteDisplayUnits(n), true)
}

// dlSizes is the bytes received of the total, in the total's unit, or the
// bytes received alone with no total (GetBubbleProgressSizesString).
func dlSizes(received, total int64) string {
	if total > 0 {
		u := byteDisplayUnits(total)
		return fmt.Sprintf(downloadWords.sizes, formatBytesWithUnits(received, u, false), formatBytesWithUnits(total, u, true))
	}
	return formatBytes(received)
}

// dlStatus is it's status line in the bubble at now
// (BubbleStatusTextBuilder): in progress "0/8 B • Starting...", "↓ 4/8 KB • 10
// seconds left" once the rate its bytes arrive at is known (from successive
// Browser.downloadProgress events; the time left isn't CDP's), "4/8 KB •
// Resuming..." while it isn't (or the total is), complete "8 B • Done" for its
// first minute, then "8 B • 2 minutes ago"; "Canceled" (CDP reports a download
// that failed as canceled too, which Chrome words by its error, so a failed
// one reads "Canceled" here).
func dlStatus(it *dlItem, now time.Time) string {
	switch it.state {
	case dlCanceled:
		return downloadWords.canceled
	case dlCompleted:
		return fmt.Sprintf(downloadWords.withMessage, formatBytes(it.total), dlAgo(now.Sub(it.doneAt)))
	}
	switch {
	case it.received == 0:
		return fmt.Sprintf(downloadWords.withMessage, dlSizes(0, it.total), downloadWords.starting)
	case it.received < it.total && it.rate > 0:
		left := dlLeft(time.Duration(float64(it.total-it.received) / it.rate * float64(time.Second)))
		return fmt.Sprintf(downloadWords.withSymbol, dlSizes(it.received, it.total), left)
	case it.received < it.total || it.total == 0:
		return fmt.Sprintf(downloadWords.withMessage, dlSizes(it.received, it.total), downloadWords.resuming)
	}
	return fmt.Sprintf(downloadWords.withMessage, formatBytes(it.total), downloadWords.done)
}

// dlAgo is how long ago a download completed d ago: "Done" within its first
// minute.
func dlAgo(d time.Duration) string {
	plural := func(n int, one, many string) string {
		if n == 1 {
			return one
		}
		return fmt.Sprintf(many, n)
	}
	switch m := int(d.Minutes()); {
	case m <= 0:
		return downloadWords.done
	case m < 60:
		return plural(m, downloadWords.minuteAgo, downloadWords.minutesAgo)
	case m < 24*60:
		return plural(m/60, downloadWords.hourAgo, downloadWords.hoursAgo)
	default:
		return plural(m/(24*60), downloadWords.dayAgo, downloadWords.daysAgo)
	}
}

// dlControl is one of the bubble's controls: row's button (action "") or one
// of its quick actions (the action's name format, downloadWords').
type dlControl struct {
	row    *dlItem
	action string
}

// dlRowControls are it's row's controls, in focus order: its button, then
// its quick actions.
func dlRowControls(it *dlItem) []dlControl {
	ctls := []dlControl{{row: it}}
	switch it.state {
	case dlInProgress:
		ctls = append(ctls, dlControl{it, downloadWords.pause}, dlControl{it, downloadWords.cancel})
	case dlCompleted:
		ctls = append(ctls, dlControl{it, downloadWords.showInFolder}, dlControl{it, downloadWords.open})
	}
	return ctls
}

// dlControls are the bubble's controls, row by row.
func dlControls(ds *dlState) []dlControl {
	var ctls []dlControl
	for _, it := range ds.rows {
		ctls = append(ctls, dlRowControls(it)...)
	}
	return ctls
}

// dlControlName is c's accessible name at now.
func dlControlName(c dlControl, now time.Time) string {
	if c.action == "" {
		return c.row.name + " " + dlStatus(c.row, now)
	}
	return fmt.Sprintf(c.action, c.row.name)
}

// dlElement is the bubble's control i as NVDA sees it: a button in the
// bubble's dialog.
func dlElement(ds *dlState, i int, now time.Time) *preset.FocusedElement {
	ctls := dlControls(ds)
	if len(ctls) == 0 {
		return nil
	}
	i = min(max(i, 0), len(ctls)-1)
	dialog := []preset.ContextItem{{Role: "dialog", Name: downloadWords.title}}
	return &preset.FocusedElement{Role: strPtr("button"), Name: strPtr(dlControlName(ctls[i], now)), NodeID: downloadBubbleNode + i, Context: dialog}
}

// dlAnnouncement is what NVDA says of Chrome's announcement as the bubble
// shows inactive: the alert object, spoken on focus alone.
func dlAnnouncement(a *announcer) []string {
	return preset.AnnounceNVDA(localeOf(a), settingsOf(a), dlAlert(), nil)
}

// dlAlert is Chrome's announcement as the bubble shows inactive: an alert
// named downloadWords.inactive.
func dlAlert() *preset.FocusedElement {
	return &preset.FocusedElement{Role: strPtr("alert"), Name: strPtr(downloadWords.inactive)}
}

// downloadBubbleFocused reports whether Chrome's download bubble has focus.
func downloadBubbleFocused(st *nvdaState) bool {
	return st != nil && st.downloads != nil && st.downloads.focused
}

// downloadBubbleInactive reports whether Chrome's download bubble is open
// without focus.
func downloadBubbleInactive(st *nvdaState) bool {
	return st != nil && st.downloads != nil && st.downloads.shown && !st.downloads.focused
}

// sayDownloadBubble says the bubble's focused control as NVDA speaks a focus
// change since the control it spoke last (the dialog first, as focus enters
// it). Asleep, NVDA says nothing. VoiceOver's is sayDownloadBubbleVO.
func sayDownloadBubble(a *announcer, ds *dlState) {
	cur := dlElement(ds, ds.focus, time.Now())
	defer func() { ds.last = cur }()
	if cur == nil || modeOf(a.nvda) == action.NVDAModeSleep {
		return
	}
	sayNVDA(a, preset.AnnounceNVDA(localeOf(a), settingsOf(a), cur, ds.last)...)
}

// sayDownloadBubbleVO says the bubble's focused control as VoiceOver speaks
// a focus change since the control it spoke last, all it was still saying
// cut off, as sayPermPromptVO does the permission bubble: as focus enters
// the bubble, its title and role word first ("Recent download history",
// "dialog"; with Automatically speak text in dialog boxes off, the focused
// button alone), then the button ("<file> <status>", "button"). The
// VoiceOver cursor follows focus, whatever NVDA's mode.
func sayDownloadBubbleVO(a *announcer, ds *dlState) {
	cur := dlElement(ds, ds.focus, time.Now())
	if cur == nil {
		return
	}
	if ds.voLast == nil || voiceOverTracks(a) {
		ds.voCursor = ds.focus
	}
	defer func() { ds.voLast = cur }()
	cutOffVO(a, a.batchFrom, len(a.said))
	prev := ds.voLast
	if prev == nil {
		a.hint = nil // VoiceOver's pending hint is for the page
		if !a.voAnnounce.dialogTextOff {
			sayVO(a, downloadWords.title, voWords["jsDialog"])
		}
		prev = &preset.FocusedElement{Context: cur.Context} // the dialog is said, or left out
	}
	sayVO(a, voAnnounce(a, cur, prev)...)
	noteHint(a, cur, prev)
}

// sayDownloadBubbleAgain says the bubble's focused control as focus comes
// back to it from one of NVDA's own windows (returnToDocument).
func sayDownloadBubbleAgain(a *announcer, ds *dlState) {
	ds.last = nil
	sayDownloadBubble(a, ds)
}

// leaveDownloadBubble closes the bubble, with a.mu held, when it has focus:
// focus moved elsewhere, and it closes as it deactivates.
func leaveDownloadBubble(st *nvdaState) {
	if downloadBubbleFocused(st) {
		dlClose(st.downloads)
		st.typedWord = nil
	}
}

// installDownloads has the session hear the browser's downloads for a
// (StartAnnouncing): a browser CDP session of its own, with
// Browser.setDownloadBehavior's events on. Without a browser to attach to,
// downloads go unheard, as before.
func installDownloads(b *Browser, a *announcer) {
	br := b.browser
	if br == nil {
		br = b.context.Browser()
	}
	if br == nil {
		return
	}
	cdp, err := br.NewBrowserCDPSession()
	if err != nil {
		return
	}
	events := make(chan func(), 1024)
	queue := func(f func()) {
		select {
		case events <- f:
		default:
			go func() { events <- f }()
		}
	}
	cdp.On("Browser.downloadWillBegin", func(p map[string]any) {
		guid, _ := p["guid"].(string)
		name, _ := p["suggestedFilename"].(string)
		url, _ := p["url"].(string)
		queue(func() { downloadBegan(a, guid, name, url) })
	})
	cdp.On("Browser.downloadProgress", func(p map[string]any) {
		guid, _ := p["guid"].(string)
		state, _ := p["state"].(string)
		received, _ := p["receivedBytes"].(float64)
		total, _ := p["totalBytes"].(float64)
		queue(func() { downloadProgressed(a, guid, state, int64(received), int64(total)) })
	})
	dir := ""
	params := map[string]any{"behavior": "default", "eventsEnabled": true}
	if b.browser == nil {
		// A persistent context is the browser's default one: its files go to a
		// directory of the session's, removed as the session ends.
		var err error
		if dir, err = os.MkdirTemp("", "aclio-downloads-"); err != nil {
			return
		}
		params = map[string]any{"behavior": "allowAndName", "downloadPath": dir, "eventsEnabled": true}
	}
	if _, err := cdp.Send("Browser.setDownloadBehavior", params); err != nil {
		if dir != "" {
			os.RemoveAll(dir)
		}
		return
	}
	// The events are handled in order, off Playwright's dispatching
	// goroutine (the handlers take a.mu, which CDP calls are made under).
	go func() {
		for {
			select {
			case f := <-events:
				f()
			case <-a.done:
				if dir != "" {
					os.RemoveAll(dir)
				}
				return
			}
		}
	}()
}

// downloadBegan is Browser.downloadWillBegin: the download is noted, and the
// bubble, closed, opens inactive and Chrome announces it, which NVDA
// speaks (dlAnnouncement), and VoiceOver in the Mac's wording at
// NSAccessibilityPriorityHigh (see the file comment), with its web
// announcements on.
func downloadBegan(a *announcer, guid, name, url string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.nvda == nil || guid == "" {
		return
	}
	if !dlBegin(downloadsOf(a.nvda), guid, name, url, time.Now()) {
		return
	}
	if modeOf(a.nvda) != action.NVDAModeSleep {
		sayNVDA(a, dlAnnouncement(a)...)
		nvdaBrailleAlert(a, dlAlert())
	}
	if voWebAnnouncements(a) {
		voHighPriority(a) // NSAccessibilityPriorityHigh: what VoiceOver was saying is cut off
		voRecordNotification(a, downloadWords.inactiveMac)
		sayVO(a, downloadWords.inactiveMac)
	}
}

// downloadProgressed is Browser.downloadProgress.
func downloadProgressed(a *announcer, guid, state string, received, total int64) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.nvda == nil || a.nvda.downloads == nil {
		return
	}
	dlProgress(a.nvda.downloads, guid, state, received, total, time.Now())
}

// downloadsWait gives a download that began during an action up to a second
// to complete, so its result can say so.
func downloadsWait(b *Browser) {
	a := b.announcer
	if a == nil {
		return
	}
	for range 20 {
		a.mu.Lock()
		pending := false
		if a.nvda != nil && a.nvda.downloads != nil {
			for _, it := range a.nvda.downloads.items {
				if it.state == dlInProgress && it.reported == "" {
					pending = true
				}
			}
		}
		a.mu.Unlock()
		if !pending {
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
}

// downloadsReported is what an action reports of the downloads that began
// or ended since a result last said, and of the bubble opening (nil for
// nothing): the agent can't see Chrome's toolbar.
func downloadsReported(b *Browser) *string {
	if b.announcer == nil || b.nvda == nil || b.nvda.downloads == nil {
		return nil
	}
	downloadsWait(b)
	a, unlock := omniboxLock(b)
	defer unlock()
	ds := a.nvda.downloads
	var parts []string
	changed := false
	for i := len(ds.items) - 1; i >= 0; i-- {
		it := ds.items[i]
		if it.reported == it.state {
			continue
		}
		it.reported, changed = it.state, true
		switch it.state {
		case dlCompleted:
			parts = append(parts, fmt.Sprintf("Chrome downloaded %q (%s) from %s.", it.name, formatBytes(it.total), it.url))
		case dlCanceled:
			parts = append(parts, fmt.Sprintf("Chrome's download of %q was canceled or failed (Chrome says which; CDP doesn't).", it.name))
		default:
			parts = append(parts, fmt.Sprintf("Chrome is downloading %q from %s (%s).", it.name, it.url, dlStatus(it, time.Now())))
		}
	}
	if ds.shown && !ds.told {
		ds.told = true
		parts = append(parts, fmt.Sprintf("Chrome showed its download bubble (%q) without moving focus from the page, and announced %q (%q on a Mac); it stays open while a screen reader runs: F6 or Alt+Shift+A (Command+Shift+Option+A on a Mac) focuses it, Escape or a click in the page closes it.", downloadWords.title, downloadWords.inactive, downloadWords.inactiveMac))
	}
	if !changed && len(parts) == 0 {
		return nil
	}
	parts = append(parts, fmt.Sprintf("The Downloads button in Chrome's toolbar is now %q.", dlTooltip(ds)))
	msg := strings.Join(parts, " ")
	return &msg
}

// downloadBubbleResult is what an action reports as focus reaches the
// bubble.
func downloadBubbleResult(ds *dlState) string {
	ds.told = true
	var names []string
	now := time.Now()
	for _, c := range dlControls(ds) {
		names = append(names, dlControlName(c, now))
	}
	return fmt.Sprintf("Chrome's download bubble (%q) has focus, on %q: Tab, Shift+Tab and the arrow keys move between its controls (%s), Escape closes it, F6 and Shift+F6 leave it (it closes).", downloadWords.title, dlControlName(dlControls(ds)[ds.focus], now), strings.Join(names, ", "))
}

// focusDownloadBubblePane gives focus to the inactive bubble (F6, Shift+F6,
// Alt+Shift+A or Command+Shift+Option+A: key) out of Chrome's other UI, has
// NVDA say it, then VoiceOver, and says what happened.
func focusDownloadBubblePane(b *Browser, key string) string {
	leaveOmnibox(b, false) // and Chrome's other UI (closeChromeUI)
	a, unlock := omniboxLock(b)
	defer unlock()
	st := a.nvda
	ds := st.downloads
	if ds == nil || !ds.shown || len(dlControls(ds)) == 0 {
		return "Chrome's download bubble is no longer open: nothing happened."
	}
	st.omnibox = nil
	st.typedWord = nil // focus moved: the word being typed is forgotten
	st.math = nil
	ds.focused, ds.focus, ds.last, ds.voLast = true, 0, nil, nil
	sayDownloadBubble(a, ds)
	sayDownloadBubbleVO(a, ds)
	return fmt.Sprintf("Chrome moved focus to its download bubble (%s). %s", key, downloadBubbleResult(ds))
}

// leaveDownloadBubbleToPage closes the focused bubble, focus back in the
// page: NVDA speaks focus returning to the page's document
// (returnToDocument), and VoiceOver, in any of NVDA's modes, the page's
// focus (voFocusBack).
func leaveDownloadBubbleToPage(b *Browser) {
	a, unlock := omniboxLock(b)
	defer unlock()
	st := a.nvda
	leaveDownloadBubble(st)
	if a.cdp == nil {
		return
	}
	if modeOf(st) != action.NVDAModeSleep {
		processFromForeground(a)
		if buf, err := vbufFor(a); err == nil {
			returnToDocument(a, buf)
		}
	}
	voFocusBack(a)
}

// closeInactiveDownloadBubble closes the bubble open without focus, silently
// (a mouse press in Chrome's window, or Escape: BubbleCloser), and reports
// whether it did.
func closeInactiveDownloadBubble(b *Browser) bool {
	if b.announcer == nil {
		return false
	}
	a := b.announcer
	a.mu.Lock()
	defer a.mu.Unlock()
	if !downloadBubbleInactive(a.nvda) {
		return false
	}
	dlClose(a.nvda.downloads)
	return true
}

// pressesMouse reports whether d presses a mouse button in Chrome's window.
func pressesMouse(d any) bool {
	switch d.(type) {
	case action.Click, action.DoubleClick, action.MouseDown:
		return true
	}
	return false
}

// isFocusInactivePopupKey reports whether key is Alt+Shift+A
// (IDC_FOCUS_INACTIVE_POPUP_FOR_ACCESSIBILITY).
func isFocusInactivePopupKey(key string) bool {
	k := parseKey(key)
	base := strings.ToLower(k.base)
	return k.alt && k.shift && !k.ctrl && !k.meta && !k.cmd && !k.nvda && !k.option && (base == "a" || base == "keya")
}

// downloadBubbleVOKey handles VO key key while Chrome's download bubble has
// focus, as VoiceOver does in the permission bubble (permPromptVOKey):
// VO+ArrowRight / VO+ArrowLeft move its cursor over the bubble's controls
// (keyboard focus following it, both readers hearing the focus change),
// playing its boundary sound at either end; VO+Space would press the
// control, which isn't simulated. Its other commands do nothing there: no VO
// key reaches NVDA or the page while the bubble has focus.
func downloadBubbleVOKey(b *Browser, key string) (*string, error) {
	const what = "Chrome's download bubble"
	say := func(msg string) (*string, error) { return &msg, nil }
	a, unlock := omniboxLock(b)
	defer unlock()
	if !downloadBubbleFocused(a.nvda) {
		return say(what + " no longer has focus: the VO key did nothing.")
	}
	ds := a.nvda.downloads
	k := parseKey(key)
	a.hint = nil
	cutOffVO(a, a.batchFrom, len(a.said)) // a key VoiceOver takes starts a new utterance
	plain := !k.shift && !k.ctrl && !k.alt && !k.meta && !k.cmd && !k.nvda && !k.fn
	ctls := dlControls(ds)
	if len(ctls) == 0 {
		return say(what + " has no controls: the VO key did nothing.")
	}
	ds.voCursor = min(max(ds.voCursor, 0), len(ctls)-1)
	now := time.Now()
	switch {
	case plain && (k.base == "ArrowRight" || k.base == "ArrowLeft"):
		i := ds.voCursor + 1
		if k.base == "ArrowLeft" {
			i = ds.voCursor - 1
		}
		if i < 0 || i >= len(ctls) {
			sayVO(a, voSoundBoundary)
			edge := "start"
			if i >= len(ctls) {
				edge = "end"
			}
			return say(fmt.Sprintf("VoiceOver's cursor is at the %s of %s: it stayed, and %s.", edge, what, voSoundPhrase(a, "VoiceOver played its boundary sound", "VoiceOver played nothing")))
		}
		ds.voCursor = i
		if voiceOverTracks(a) && i != ds.focus {
			// Keyboard focus follows the VoiceOver cursor: both readers hear
			// the focus change.
			ds.focus = i
			sayDownloadBubble(a, ds)
			sayDownloadBubbleVO(a, ds)
		} else {
			fe := dlElement(ds, i, now)
			sayVO(a, voAnnounce(a, fe, &preset.FocusedElement{Context: fe.Context})...)
			noteItemHint(a, fe)
		}
		return say(fmt.Sprintf("VoiceOver moved its cursor in %s to %q; the key reached neither NVDA nor the page.", what, dlControlName(ctls[i], now)))
	case plain && k.base == "Space":
		return say(fmt.Sprintf("VoiceOver would press %q in %s (opening the file or its folder, pausing or cancelling it), which isn't simulated: nothing happened, and the bubble is still open.", dlControlName(ctls[ds.voCursor], now), what))
	}
	return say(fmt.Sprintf("In %s, VO+ArrowRight / VO+ArrowLeft move VoiceOver's cursor; its other commands aren't simulated there: the VO key did nothing, didn't reach the page, and the bubble is still open.", what))
}

// downloadBubbleVOFirst handles key when it is a VO key and Chrome's
// download bubble has focus (downloadBubbleVOKey), before VoiceOver's other
// handling, so none reaches the page; it reports whether it did.
func downloadBubbleVOFirst(b *Browser, key string) (bool, *string, error) {
	if b.announcer == nil || !parseKey(key).vo {
		return false, nil, nil
	}
	a := b.announcer
	a.mu.Lock()
	focused := downloadBubbleFocused(a.nvda)
	a.mu.Unlock()
	if !focused {
		return false, nil, nil
	}
	msg, err := downloadBubbleVOKey(b, key)
	return true, msg, err
}

// downloadBubbleKey handles key, which NVDA let through (result, nil for
// nothing to say), in Chrome's focused download bubble, and says what
// happened.
func downloadBubbleKey(b *Browser, key string, result *string) (*string, error) {
	report := func(msg string) (*string, error) {
		if result != nil {
			msg = *result + " " + msg
		}
		return &msg, nil
	}
	const what = "Chrome's download bubble"
	a, unlock := omniboxLock(b)
	st := a.nvda
	if !downloadBubbleFocused(st) {
		unlock()
		return report(what + " no longer has focus: the key did nothing.")
	}
	ds := st.downloads
	k := numLockKey(st, parseKey(key))
	bare := !k.ctrl && !k.alt && !k.nvda && !k.meta
	n := len(dlControls(ds))
	move := func(by int) (*string, error) {
		ds.focus = ((ds.focus+by)%n + n) % n
		sayDownloadBubble(a, ds)
		sayDownloadBubbleVO(a, ds)
		name := dlControlName(dlControls(ds)[ds.focus], time.Now())
		unlock()
		return report(fmt.Sprintf("%s: focus moved to %q.", what, name))
	}
	switch {
	case bare && k.base == "Tab" && n > 0:
		if k.shift {
			return move(-1)
		}
		return move(1)
	case bare && !k.shift && (k.base == "ArrowDown" || k.base == "ArrowRight") && n > 0:
		return move(1)
	case bare && !k.shift && (k.base == "ArrowUp" || k.base == "ArrowLeft") && n > 0:
		return move(-1)
	case bare && k.base == "F6":
		unlock()
		c := browserKeyCmd{cmd: cmdNextPane}
		if k.shift {
			c.cmd = cmdPrevPane
		}
		return report(paneCommand(b, c))
	case bare && !k.shift && k.base == "Escape":
		unlock()
		leaveDownloadBubbleToPage(b)
		return report(fmt.Sprintf("Escape: Chrome closed its download bubble, and focus went back to the page, %s.", pageName(b.active)))
	case bare && !k.shift && (k.base == "Enter" || k.base == "NumpadEnter" || k.base == "Space") && n > 0:
		name := dlControlName(dlControls(ds)[ds.focus], time.Now())
		unlock()
		return report(fmt.Sprintf("Pressing %q in %s (opening the file or its folder, pausing or cancelling it) isn't simulated: nothing happened, and the bubble is still open.", name, what))
	}
	unlock()
	return report(what + " has focus: that key does nothing there, and it didn't reach the page.")
}

// downloadBubbleNVDAKey is chromeUINVDAKey for the download bubble, with a.mu
// held: NVDA's report commands report the focused control.
func downloadBubbleNVDAKey(a *announcer, st *nvdaState, k key, repeats int) (decided, handled bool, msg *string) {
	const what = "Chrome's download bubble"
	return chromeUINVDAKey(k, what, "the bubble", func(cmd reportCommand) string {
		if modeOf(st) == action.NVDAModeSleep {
			return "NVDA is asleep: it reported nothing, and " + what + " is still open."
		}
		if cmd == reportClipboard {
			onDemand(st, func() { reportClipboardText(a, repeats) })
			return "NVDA reported this in " + what + "; nothing changed, and the key didn't reach the page."
		}
		ds := st.downloads
		return nvdaWindowReport(a, nvdaWindow{what: what, title: downloadWords.title, fe: dlElement(ds, ds.focus, time.Now())}, cmd, repeats)
	})
}

// downloadBubbleTree is the focused bubble's objects for NVDA's object
// navigation (see winreview.go): the dialog and its controls, row by row.
func downloadBubbleTree(a *announcer, ds *dlState, key string) *winTree {
	now := time.Now()
	var ctls []*preset.FocusedElement
	for i := range dlControls(ds) {
		ctls = append(ctls, dlElement(ds, i, now))
	}
	if len(ctls) == 0 {
		return nil
	}
	t := ctlsTree(key, "Chrome's download bubble", windowRoot(ctls[0]), dlElement(ds, ds.focus, now), ctls...)
	for i, fe := range ctls {
		t.bind(fe, func() { ds.focus = i; sayDownloadBubble(a, ds) })
	}
	return t
}

// downloadsButton is the Downloads button in Chrome's toolbar, named by its
// tooltip, once the session has downloaded (nil before).
func downloadsButton(st *nvdaState) *preset.FocusedElement {
	if st == nil || st.downloads == nil || len(st.downloads.items) == 0 {
		return nil
	}
	return &preset.FocusedElement{Role: strPtr("button"), Name: strPtr(dlTooltip(st.downloads))}
}

// dlLeft is the time left d (ui::TimeFormat FORMAT_REMAINING, LENGTH_LONG): in
// seconds below a minute, then minutes, hours and days, at least 1.
func dlLeft(d time.Duration) string {
	plural := func(n int, one, many string) string {
		if n <= 1 {
			return one
		}
		return fmt.Sprintf(many, n)
	}
	// Chrome rounds to the nearest unit (TimeFormat::DetailedWithMonthAndYear),
	// cutting between units at 59.5 s, 59.5 min and 23.5 h.
	switch {
	case d < 59*time.Second+500*time.Millisecond:
		return plural(int(math.Round(d.Seconds())), downloadWords.secondLeft, downloadWords.secondsLeft)
	case d < 59*time.Minute+30*time.Second:
		return plural(int((d+30*time.Second)/time.Minute), downloadWords.minuteLeft, downloadWords.minutesLeft)
	case d < 23*time.Hour+30*time.Minute:
		return plural(int((d+30*time.Minute)/time.Hour), downloadWords.hourLeft, downloadWords.hoursLeft)
	default:
		return plural(int((d+12*time.Hour)/(24*time.Hour)), downloadWords.dayLeft, downloadWords.daysLeft)
	}
}
