package session

import (
	"encoding/json"
	"fmt"
	"net"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
	"github.com/mxschmitt/playwright-go"
	"golang.org/x/net/idna"
	"golang.org/x/net/publicsuffix"
	"golang.org/x/text/unicode/bidi"
)

// The page's web notifications and Chrome's permission prompts on Windows,
// as NVDA meets them.
//
// The permission prompt: a page asking for a permission
// (Notification.requestPermission, navigator.geolocation's
// getCurrentPosition and watchPosition, navigator.mediaDevices.getUserMedia
// for the camera or microphone) has Chrome show its permission bubble,
// anchored in the toolbar: "<site> wants to", a line per permission asked
// ("Show notifications", "Know your location", "Use your microphones", "Use
// your cameras") and the Allow and Block buttons, or, for the location,
// camera and microphone (one-time permissions), "Allow while visiting the
// site", "Allow this time" and "Never allow" (permissionWords). It is a
// views bubble dialog, which reaches NVDA through AXPlatformNodeWin as
// IAccessible as the JavaScript dialogs do (see jsdialog.go): the dialog is
// ROLE_SYSTEM_DIALOG, so NVDA gives it its Dialog behaviour and says, as
// focus lands in it, the dialog as a focus ancestor (its name, "dialog", its
// static text as its description, behaviors.Dialog.getDialogText), then the
// focused button: "<site> wants to: Show notifications  dialog  Show
// notifications", "Allow button" (the dialog's name is its accessible title). The bubble takes focus as it opens, on Allow (medium-low
// confidence: Chrome's PermissionPromptBubbleBaseView isn't in the chromium
// reference). It is Chrome's own UI, outside the page (nativeUIOpen): Tab and
// Shift+Tab go between its buttons, Enter or Space press the focused
// button, Escape or Alt+F4 (Windows' close key) closes it unanswered (dismissed: the page's promise settles
// as "default" and the page may ask again), and NVDA's keys are focus
// mode's, its report commands reporting the button, as in Chrome's address
// bar (omnibox.go). F6 and Shift+F6 go round the panes with it while it is
// open (paneCommand): forward the page, the prompt, the address bar; so focus
// that left it (a click in the page, the address bar) comes back with F6. As
// it closes, NVDA speaks focus returning to the page (returnToDocument).
// Allow or Block is remembered for the page's origin for the session: the
// page's later requests settle at once, with no prompt, as do those of its
// other documents and tabs, and Notification.permission and
// navigator.permissions.query say so. Requests made while a prompt is open
// wait for it, and open in turn (Chrome's PermissionRequestManager shows one
// at a time). A request from a cross-origin frame, or from an insecure
// context, is denied with no prompt, as Chrome denies it. A document that
// goes away (navigation, its tab closed) takes its request with it: the
// prompt closes silently (watchPermPrompts, from Go). "Allow this time" is
// remembered like Allow until the origin's last top-level tab navigates away
// or closes (expirePermOnce). The action during which
// a prompt opened reports that it has focus (permPromptOpened). Asleep (NVDA+Shift+S in Chrome), NVDA says nothing
// of the prompt, which is Chrome's.
//
// The toast: with notifications allowed for its origin, the page's new
// Notification(title, {body}) or ServiceWorkerRegistration's showNotification
// has Chrome hand the notification to Windows, which shows it as a toast (a
// Windows.UI.Core.CoreWindow, UIA Window control type, automation id
// "ToastView…"): NVDA makes it a Toast_win10 (NVDAObjects/UIA/__init__.py),
// whose window-opened event is Notification.event_alert
// (NVDAObjects/behaviors.py): with Report notifications
// (presentation.reportHelpBalloons, ReportHelpBalloons) on, NVDA speaks it
// as an object on focus (speech.speakObject, OutputReason.FOCUS): its name,
// its role (Role.WINDOW, "window", which isn't among silentRolesOnFocus),
// then its description (with Report object descriptions on, when it differs
// from the name). What Windows puts in the toast's name and description is
// toastWords' (low confidence). The toast belongs to Windows' shell, not to
// Chrome, so Chrome's sleep mode doesn't silence it: it is spoken asleep too,
// in browse and focus mode alike, under NVDA's speech mode, and doesn't cut
// off what NVDA was saying. NVDA's guard against a toast repeated within a
// second (#7128, the same runtime id) never applies here: each notification
// is a toast of its own. Without permission, Chrome shows nothing: new
// Notification fires its error event, showNotification rejects. The
// notification's show event fires once it is shown, its close event as the
// page closes it (or, on a Mac, as VoiceOver closes its alert); its click
// isn't simulated. A service worker's own showNotification (from its push
// handler) isn't simulated: the page script runs in the page's documents.
//
// VoiceOver, on whatever NVDA's mode (it is a separate program), meets both as on
// macOS. Chrome's permission bubble is a views dialog there too, which
// ax_platform_node_cocoa.mm hands to VoiceOver as it does the JavaScript
// dialogs (see jsdialog.go): with "Automatically speak text in dialog boxes"
// on, VoiceOver says, as the bubble opens, its accessible title (the same
// permissionWords string, the site as Chrome prints it: VoiceOver's
// punctuation level applies to it, not NVDA's symbols), its role word
// (voWords["jsDialog"]) and its text, then the focused button in its focus
// wording ("Allow", "button") (sayPermPromptVO); with it off
// (VoiceOverDialogTextOff), the focused button alone, its title and text
// still under VO+ArrowRight / VO+ArrowLeft (medium-low confidence, as for
// the JavaScript dialogs). Tab and Shift+Tab are
// spoken as its focus changes; VO+ArrowRight / VO+ArrowLeft move its cursor
// over the title, the text and the buttons (focus following onto a button,
// both readers hearing the focus change; the boundary sound at either end),
// VO+Space presses the button under the cursor, and its other keys do
// nothing while the bubble has focus: none reaches the page
// (permPromptVOKey). Closing the bubble, VoiceOver speaks the page's focus
// again, as NVDA does. A web notification is a macOS notification, which
// Chrome hands to Notification Center as a banner: VoiceOver says the app's
// name and a brief description, its cursor staying where it was (Apple,
// "Use notifications with VoiceOver"), in bannerWords' wording
// (bannerSpeech); it cuts nothing off, isn't a web announcement (Enable Web
// Announcements doesn't silence it), and is listed in VoiceOver's
// Notifications menu (VO-N) while it is shown (bannerWords.shown). A
// notification that requires interaction (requireInteraction: true; Chrome's
// IsAlertNotificationMac, whose other case, a progress notification, a page
// can't make) is a macOS alert instead: VoiceOver says "Notification Alert",
// then the same items (alertSpeech, the subtitle limited to
// alertWords.subtitleMax), its cursor moving onto the notification, outside
// the page, where its Actions menu (VO-Command-Space) closes it; it stays in
// the Notifications menu until it is closed (voalert.go).
//
// The page side (notificationsJS) replaces the page's Notification,
// Notification.requestPermission, Notification.permission,
// navigator.permissions.query (its state for the four permissions),
// ServiceWorkerRegistration.prototype.showNotification, navigator.
// geolocation's getCurrentPosition, watchPosition and clearWatch and
// navigator.mediaDevices.getUserMedia. A request goes to Go through the
// permissionBinding binding, which answers once the prompt is answered; a
// notification shown goes through toastBinding. Allowed geolocation, camera
// or microphone is granted to the origin in the browser context
// (GrantPermissions), and the browser's own API then runs: the position and
// the devices are the browser's (Playwright sets none unless the caller
// does). Without a screen reader (no StartAnnouncing) nothing is replaced,
// as before.

// permissionWords are Chrome's strings for its permission prompt, all in one
// place. They come from Chromium's resources, which the chromium reference
// doesn't hold (it has only ui/), so the confidence in them is medium: the
// dialog's accessible name, which NVDA reads as its name, is
// IDS_PERMISSIONS_BUBBLE_PROMPT_ACCESSIBLE_TITLE_ONE_PERM ("$1 wants to: $2")
// or ..._TWO_PERMS ("$1 wants to: $2 and $3"), set by
// PermissionPromptBubbleOneOriginView (SetAccessibleTitle) and defined in
// chrome/app/generated_resources.grd
// (https://source.chromium.org/chromium/chromium/src/+/main:chrome/app/generated_resources.grd),
// as is the visible title IDS_PERMISSIONS_BUBBLE_PROMPT ("$1 wants to"). $1
// is the site as url_formatter's FormatUrlForSecurityDisplay shows it with
// SchemeDisplay::OMIT_CRYPTOGRAPHIC: "example.com" for https,
// "http://example.com" for http, default ports left out. The permissions'
// fragments are in components/permissions_strings.grdp
// (https://source.chromium.org/chromium/chromium/src/+/main:components/permissions_strings.grdp):
// IDS_NOTIFICATION_PERMISSIONS_FRAGMENT, IDS_GEOLOCATION_INFOBAR_PERMISSION_FRAGMENT,
// IDS_MEDIA_CAPTURE_AUDIO_ONLY_PERMISSION_FRAGMENT ("Use your microphones")
// and IDS_MEDIA_CAPTURE_VIDEO_ONLY_PERMISSION_FRAGMENT ("Use your cameras").
// On Windows Chrome resets the media labels to the ..._WITH_COUNT forms
// ("Use available microphones (N)", "Use available cameras (N)") once it has
// listed the devices; that isn't simulated. The notifications prompt has the
// buttons IDS_PERMISSION_ALLOW and IDS_PERMISSION_DENY (Allow, Block); the
// location, camera and microphone prompts are one-time permission prompts
// (PermissionPromptBubbleBaseView, is_one_time_permission_) with three
// buttons, top to bottom: IDS_PERMISSION_ALLOW_WHILE_VISITING,
// IDS_PERMISSION_ALLOW_THIS_TIME and IDS_PERMISSION_NEVER_ALLOW. The dialog's
// text is taken as the fragments' lines, microphone before camera
// (medium-low confidence: the bubble's view code,
// chrome/browser/ui/views/permissions, isn't in the reference either).
var permissionWords = struct {
	titleOne, titleTwo string // accessible names, by the number of permissions
	fragments          map[string]string
	allow, block       string // the notifications prompt's buttons
	whileVisiting      string // the one-time prompts' buttons
	thisTime           string
	neverAllow         string
}{
	titleOne: "%s wants to: %s",
	titleTwo: "%s wants to: %s and %s",
	fragments: map[string]string{
		permNotifications: "Show notifications",
		permGeolocation:   "Know your location",
		permMicrophone:    "Use your microphones",
		permCamera:        "Use your cameras",
	},
	allow:         "Allow",
	block:         "Block",
	whileVisiting: "Allow while visiting the site",
	thisTime:      "Allow this time",
	neverAllow:    "Never allow",
}

// toastWords are how the Windows toast for a web notification reaches NVDA,
// all in one place: the toast window's UIA name and description, made of the
// notification's title (%[1]s), its body (%[2]s) and its site (%[3]s, as
// Chrome's attribution shows it). NVDA's source holds none of it, and the
// chromium reference doesn't hold chrome/browser/notifications (Chrome's
// NotificationPlatformBridgeWin, which builds the toast's XML), so the
// confidence is low: the name taken as the title, the description as the
// body, the site not read. NVDA says the name, "window", then the
// description (toastSpeech).
var toastWords = struct {
	name        string
	description string
}{
	name:        "%[1]s",
	description: "%[2]s",
}

// bannerWords are what VoiceOver says of the macOS banner for a web
// notification, all in one place: Apple says VoiceOver speaks "the name of
// the app (such as Mail) and a brief description" of a banner
// (https://support.apple.com/guide/voiceover/vo082d92ca69/mac). The app is
// Chrome, the description taken as the banner's title (the notification's,
// %[1]s), subtitle (%[3]s, bannerSubtitle) and body (%[2]s), one item each
// in that order (low confidence: Apple prints neither the app's name as
// spoken nor the order). menu joins them into the banner's item in the
// Notifications menu (VO-N), which lists it while it is shown: macOS takes a
// banner away after about five seconds (shown; low confidence).
// subtitleMax is the longest subtitle Chrome shows as the origin before
// falling back to its eTLD+1 (kMaxDomainLengthBanner in Chromium's
// chrome/browser/notifications/mac/notification_utils.cc, line 118,
// https://chromium.googlesource.com/chromium/src/+/main/chrome/browser/notifications/mac/notification_utils.cc;
// alerts use kMaxDomainLengthAlert, alertWords.subtitleMax).
var bannerWords = struct {
	app         string
	items       []string
	menu        string
	shown       time.Duration
	subtitleMax int
}{
	app:         "Google Chrome",
	items:       []string{"%[1]s", "%[3]s", "%[2]s"},
	menu:        ", ",
	shown:       5 * time.Second,
	subtitleMax: 28,
}

// alertWords are what VoiceOver says of the macOS alert for a web
// notification that requires interaction, all in one place. Apple
// ("Work with notifications",
// https://support.apple.com/guide/voiceover/vo082d92ca69/mac): "VoiceOver
// says Notification Alert while the VoiceOver cursor automatically moves to
// the notification" (announce), then the banner's items (bannerWords.items;
// low confidence in them and their order after announce); "When a
// notification is in the VoiceOver cursor, VoiceOver announces the
// available actions you can take, such as Snooze, Reply or Close", taken as
// its hint after VoiceOver's pause: actionsHint, then the actions' names
// (low confidence in the words). actions are its Actions menu's
// (VO-Command-Space), in order: Close dismisses it, Options is the menu
// macOS shows there (not simulated); low confidence in the list, Apple
// naming Close among its examples. subtitleMax is kMaxDomainLengthAlert in
// Chromium's chrome/browser/notifications/mac/notification_utils.cc (medium
// confidence).
var alertWords = struct {
	announce    string
	actionsHint string
	actions     []voAlertAction
	subtitleMax int
}{
	announce:    "Notification Alert",
	actionsHint: "Actions available",
	actions: []voAlertAction{
		{act: voAlertClose, name: "Close"},
		{act: voAlertOptions, name: "Options"},
	},
	subtitleMax: 19,
}

// bannerSubtitle is the subtitle Chrome gives a banner notification from
// origin on macOS (CreateMacNotificationContext): the origin as
// FormatOriginForSecurityDisplay shows it with OMIT_HTTP_AND_HTTPS (no
// scheme for http and https, default ports left out), or its eTLD+1 when
// that is longer than bannerWords.subtitleMax and the host has one (not an
// IP address or localhost).
func bannerSubtitle(origin string) string {
	return notificationSubtitle(origin, bannerWords.subtitleMax)
}

// notificationSubtitle is bannerSubtitle with maxLen the longest subtitle
// shown as the origin: bannerWords' for a banner, alertWords' for an alert.
func notificationSubtitle(origin string, maxLen int) string {
	u, err := url.Parse(origin)
	if err != nil || u.Hostname() == "" || (u.Scheme != "http" && u.Scheme != "https") {
		return origin
	}
	host := u.Host
	if (u.Scheme == "http" && u.Port() == "80") || (u.Scheme == "https" && u.Port() == "443") {
		host = u.Hostname()
	}
	// Chrome shows the host decoded to Unicode (HostForDisplay) and measures
	// that; its eTLD+1 stays in the canonical (punycode) form. A host with
	// strong RTL characters stays punycode too (HostForDisplay).
	shown := host
	if uh, err := idna.Display.ToUnicode(u.Hostname()); err == nil && !hasStrongRTL(uh) {
		shown = strings.Replace(host, u.Hostname(), uh, 1)
	}
	if len([]rune(shown)) <= maxLen || net.ParseIP(u.Hostname()) != nil {
		return shown
	}
	if d, err := publicsuffix.EffectiveTLDPlusOne(u.Hostname()); err == nil && d != "" {
		return d
	}
	return shown
}

// hasStrongRTL reports whether s has a rune of bidi class R or AL.
func hasStrongRTL(s string) bool {
	for _, r := range s {
		switch p, _ := bidi.LookupRune(r); p.Class() {
		case bidi.R, bidi.AL:
			return true
		}
	}
	return false
}

// bannerSpeech is what VoiceOver says of the banner for a notification
// titled title with body body from origin (bannerWords), empty items left
// out.
func bannerSpeech(title, body, origin string) []string {
	return notificationItems(title, body, bannerSubtitle(origin))
}

// alertSpeech is what VoiceOver says of the alert for a notification titled
// title with body body from origin as its cursor moves onto it:
// alertWords.announce, then the alert's items (alertItems).
func alertSpeech(title, body, origin string) []string {
	return append([]string{alertWords.announce}, alertItems(title, body, origin)...)
}

// alertItems are the alert's items, as a banner's (bannerWords) with the
// subtitle limited to alertWords.subtitleMax: what VoiceOver says of it in
// its cursor (VO-Fn-F3) and lists in its Notifications menu.
func alertItems(title, body, origin string) []string {
	return notificationItems(title, body, notificationSubtitle(origin, alertWords.subtitleMax))
}

// notificationItems are the app's name, then bannerWords.items for title,
// body and subtitle, empty items left out.
func notificationItems(title, body, subtitle string) []string {
	norm := func(t string) string { return strings.Join(strings.Fields(t), " ") }
	items := []string{bannerWords.app}
	for _, f := range bannerWords.items {
		if t := norm(fmt.Sprintf(f, title, body, subtitle)); t != "" {
			items = append(items, t)
		}
	}
	return items
}

// The permissions the prompt asks for, named as navigator.permissions.query
// names them.
const (
	permNotifications = "notifications"
	permGeolocation   = "geolocation"
	permMicrophone    = "microphone"
	permCamera        = "camera"
)

// permOrder is the order the prompt lists the permissions in.
var permOrder = []string{permNotifications, permGeolocation, permMicrophone, permCamera}

// The answers a permission request settles with (Notification's
// permission values).
const (
	permGranted   = "granted"
	permDenied    = "denied"
	permDismissed = "default"
	// permOnce is "Allow this time": the request is granted and remembered
	// for the origin like Allow, until the last top-level tab of the origin
	// navigates to another origin or closes (expirePermOnce).
	permOnce = "granted-once"
)

// The bindings the page side calls.
const (
	permissionBinding = "__aclioPermission"
	toastBinding      = "__aclioToast"
)

// The NodeIDs of the permission prompt's buttons (permPromptNode plus the
// button's index: Allow, Block).
const permPromptNode = 470

// permissionSite is the site Chrome's permission prompt names for origin
// (FormatUrlForSecurityDisplay, OMIT_CRYPTOGRAPHIC): the host for https
// (with a port other than 443), the scheme too for http (a port other than
// 80), the origin as it is otherwise.
func permissionSite(origin string) string {
	u, err := url.Parse(origin)
	if err != nil || u.Hostname() == "" {
		return origin
	}
	host := u.Host
	switch u.Scheme {
	case "https":
		if u.Port() == "443" {
			host = u.Hostname()
		}
		return host
	case "http":
		if u.Port() == "80" {
			host = u.Hostname()
		}
		return "http://" + host
	}
	return origin
}

// permPrompt is a permission request: the prompt while it is open, or
// waiting for the one open to close.
type permPrompt struct {
	id     string          // the page's id for the request
	page   playwright.Page // the tab that asked
	origin string
	kinds  []string // in permOrder
	focus  int      // the focused button, an index of permButtons
	doc    string   // the id of the top document that asked
	told   bool     // an action's result has said the prompt has focus
	// focused is set while the prompt has keyboard focus; last is the
	// control NVDA spoke last (nil before any, or since focus left).
	focused bool
	last    *preset.FocusedElement
	// voLast is the control VoiceOver spoke last as focus (nil before any,
	// or since focus left); voCursor is the VoiceOver cursor's item (an
	// index into permVOItems).
	voLast   *preset.FocusedElement
	voCursor int
	answer   chan string // gets the answer once
}

// permState is the permission prompts' state, in nvdaState: the open
// prompt (nil for none), the requests waiting for it, and the answers
// remembered for the session, by origin and permission.
type permState struct {
	open    *permPrompt
	waiting []*permPrompt
	answers map[string]string
}

// permKey is the key of origin's answer for kind.
func permKey(origin, kind string) string { return origin + " " + kind }

// permTitle is the prompt's accessible name for origin and kinds: "<site>
// wants to: <what it asks>".
func permTitle(origin string, kinds []string) string {
	lines := permLines(kinds)
	site := permissionSite(origin)
	if len(lines) == 2 {
		return fmt.Sprintf(permissionWords.titleTwo, site, lines[0], lines[1])
	}
	return fmt.Sprintf(permissionWords.titleOne, site, strings.Join(lines, ", "))
}

// permButtons are p's buttons, in Tab order: Allow and Block for
// notifications; the one-time prompts' three for the rest.
func permButtons(p *permPrompt) []string {
	if slices.Contains(p.kinds, permNotifications) {
		return []string{permissionWords.allow, permissionWords.block}
	}
	return []string{permissionWords.whileVisiting, permissionWords.thisTime, permissionWords.neverAllow}
}

// permButtonAnswer is the answer pressing p's focused button gives.
func permButtonAnswer(p *permPrompt) string {
	if len(permButtons(p)) == 2 {
		return []string{permGranted, permDenied}[p.focus]
	}
	return []string{permGranted, permOnce, permDenied}[p.focus]
}

// permLines are the prompt's lines for kinds, one per permission, in
// permOrder.
func permLines(kinds []string) []string {
	var lines []string
	for _, k := range permOrder {
		if slices.Contains(kinds, k) {
			lines = append(lines, permissionWords.fragments[k])
		}
	}
	return lines
}

// permPromptElement is p's focused button as NVDA sees it: in the prompt's
// dialog, its lines the dialog's text.
func permPromptElement(p *permPrompt) *preset.FocusedElement {
	str := func(s string) *string { return &s }
	dialog := []preset.ContextItem{{Role: "dialog", Name: permTitle(p.origin, p.kinds), Description: strings.Join(permLines(p.kinds), " ")}}
	name := permButtons(p)[p.focus]
	return &preset.FocusedElement{Role: str("button"), Name: str(name), NodeID: permPromptNode + p.focus, Context: dialog}
}

// toastSpeech is what NVDA says of the toast for a notification titled
// title with body body from origin, with settings s (nil for NVDA's
// defaults): speakObject's name, role and description, the description only
// with Report object descriptions on and when it differs from the name
// (getObjectPropertiesSpeech drops a description equal to the name). role
// is NVDA's word for Role.WINDOW in its language.
func toastSpeech(s *preset.NVDASettings, role, title, body, origin string) []string {
	site := permissionSite(origin)
	norm := func(t string) string { return strings.Join(strings.Fields(t), " ") }
	name := norm(fmt.Sprintf(toastWords.name, title, body, site))
	desc := norm(fmt.Sprintf(toastWords.description, title, body, site))
	describe := s == nil || s.ReportObjectDescriptions
	items := []string{}
	if name != "" {
		items = append(items, name)
	}
	items = append(items, role)
	if describe && desc != "" && desc != name {
		items = append(items, desc)
	}
	return items
}

// toastObject is the toast for a notification titled title with body body
// from origin, its name and role alone: what NVDA's braille display shows
// of it (Notification.event_alert's getPropertiesBraille(name, role),
// nvdaBrailleAlert: "Reminder wnd").
func toastObject(title, body, origin string) *preset.FocusedElement {
	name := strings.Join(strings.Fields(fmt.Sprintf(toastWords.name, title, body, permissionSite(origin))), " ")
	return &preset.FocusedElement{Role: strPtr("window"), Name: &name}
}

// permPromptOf is NVDA's state's permission prompts, nil before any.
func permPromptOf(st *nvdaState) *permPrompt {
	if st == nil || st.perm == nil {
		return nil
	}
	return st.perm.open
}

// permPromptFocused reports whether Chrome's permission prompt has focus.
func permPromptFocused(st *nvdaState) bool {
	p := permPromptOf(st)
	return p != nil && p.focused
}

// permPromptShown reports whether Chrome's permission prompt is open in b's
// active tab (focused or not).
func permPromptShown(b *Browser) bool {
	p := permPromptOf(b.nvda)
	return p != nil && p.page == b.active
}

// sayPermPrompt says p's focused button as NVDA speaks a focus change since
// the control it spoke last (the dialog first, as focus enters it). Asleep,
// NVDA says nothing.
func sayPermPrompt(a *announcer, p *permPrompt) {
	cur := permPromptElement(p)
	defer func() { p.last = cur }()
	if modeOf(a.nvda) == action.NVDAModeSleep {
		return
	}
	sayNVDA(a, preset.AnnounceNVDA(localeOf(a), settingsOf(a), cur, p.last)...)
}

// permVOItem is one of the items the VoiceOver cursor stops on in the
// prompt: a text (its title or its lines) or a button (an index of
// permButtons).
type permVOItem struct {
	text   string
	button int
	isText bool
}

// permVOItems are the items of p the VoiceOver cursor goes over, in order:
// the title, the text (its lines, read as the dialog's text is), then the
// buttons in Tab order.
func permVOItems(p *permPrompt) []permVOItem {
	items := []permVOItem{{text: permTitle(p.origin, p.kinds), isText: true}}
	if text := strings.Join(permLines(p.kinds), " "); text != "" {
		items = append(items, permVOItem{text: text, isText: true})
	}
	for i := range permButtons(p) {
		items = append(items, permVOItem{button: i})
	}
	return items
}

// permVOFocusItem is the index of p's focused button among permVOItems.
func permVOFocusItem(p *permPrompt) int {
	for i, it := range permVOItems(p) {
		if !it.isText && it.button == p.focus {
			return i
		}
	}
	return 0
}

// sayPermPromptVO says p's focused button as VoiceOver speaks a focus change
// since the control it spoke last, all it was still saying cut off: as focus
// enters the prompt, its title, role word and text first (Automatically
// speak text in dialog boxes; with it off, the focused button alone), as for
// a JavaScript dialog (sayJSDialogVO).
// The VoiceOver cursor follows focus, whatever NVDA's mode.
func sayPermPromptVO(a *announcer, p *permPrompt) {
	cur := permPromptElement(p)
	if p.voLast == nil || voiceOverTracks(a) {
		p.voCursor = permVOFocusItem(p)
	}
	defer func() { p.voLast = cur }()
	cutOffVO(a, a.batchFrom, len(a.said))
	prev := p.voLast
	if prev == nil {
		a.hint = nil // VoiceOver's pending hint is for the page
		if !a.voAnnounce.dialogTextOff {
			sayVO(a, permTitle(p.origin, p.kinds), voWords["jsDialog"], strings.Join(permLines(p.kinds), " "))
		}
		prev = &preset.FocusedElement{Context: cur.Context} // the dialog is said, or left out
	}
	sayVO(a, voAnnounce(a, cur, prev)...)
	noteHint(a, cur, prev)
}

// focusPermPrompt puts focus in p, with a.mu held, out of Chrome's other UI
// (silently), and has NVDA say it, then VoiceOver.
func focusPermPrompt(a *announcer, p *permPrompt) {
	st := a.nvda
	closeChromeUILocked(st)
	st.omnibox = nil
	st.typedWord = nil // focus moved: the word being typed is forgotten
	st.math = nil
	p.focused, p.last, p.voLast = true, nil, nil
	sayPermPrompt(a, p)
	sayPermPromptVO(a, p)
}

// catchUpBinding speaks, with a.mu held, what the active page queued before
// it called a binding (src), when the binding is that page's: the focus of
// the click that asked for a permission or showed a notification, say. The
// page queues the focus first, as Chrome moves it before the click's
// handler runs, so both readers speak it before the prompt or the banner, as
// on a real machine; but the binding, on its own goroutine, can take a.mu
// before the announcer reads the queue, and the focus was then spoken after
// them (VoiceOver's hint then for the page's button, not the prompt's).
func catchUpBinding(a *announcer, src *playwright.BindingSource) {
	if src != nil && src.Page != nil && src.Page == a.page {
		processLocked(a)
	}
}

// installNotifications installs the page side of web notifications and
// permission prompts for a, on b's context: the bindings and the script, for
// every new document (StartAnnouncing).
func installNotifications(b *Browser, a *announcer) error {
	if err := b.context.ExposeBinding(permissionBinding, func(src *playwright.BindingSource, args ...any) any {
		raw, _ := firstString(args)
		return permissionRequested(b, a, src, raw)
	}); err != nil {
		return err
	}
	if err := b.context.ExposeBinding(toastBinding, func(src *playwright.BindingSource, args ...any) any {
		raw, _ := firstString(args)
		toastShown(a, src, raw)
		return nil
	}); err != nil {
		return err
	}
	watchPermPrompts(b, a)
	script := notificationsJS
	return b.context.AddInitScript(playwright.Script{Content: &script})
}

// firstString is args' first argument, when it is a string.
func firstString(args []any) (string, bool) {
	if len(args) == 0 {
		return "", false
	}
	s, ok := args[0].(string)
	return s, ok
}

// permRequest is what the page sends for a request: its id, origin and
// permissions; or the ids of requests its document dropped as it went away.
type permRequest struct {
	ID     string   `json:"id"`
	Doc    string   `json:"doc"`
	Origin string   `json:"origin"`
	Kinds  []string `json:"kinds"`
}

// permissionRequested is the permission binding, on its own goroutine: a
// request answered already for the origin settles at once; otherwise
// Chrome's prompt opens (or waits for the open one to close), and the
// answer comes once it is answered.
func permissionRequested(b *Browser, a *announcer, src *playwright.BindingSource, raw string) string {
	var r permRequest
	if json.Unmarshal([]byte(raw), &r) != nil {
		return permDismissed
	}
	var kinds []string
	for _, k := range permOrder {
		if slices.Contains(r.Kinds, k) {
			kinds = append(kinds, k)
		}
	}
	if len(kinds) == 0 || r.Origin == "" || r.Origin == "null" {
		return permDenied
	}
	a.mu.Lock()
	st := a.nvda
	if st.perm == nil {
		st.perm = &permState{}
	}
	var undecided []string
	for _, k := range kinds {
		switch st.perm.answers[permKey(r.Origin, k)] {
		case permDenied:
			a.mu.Unlock()
			return permDenied
		case permGranted, permOnce:
		default:
			undecided = append(undecided, k)
		}
	}
	if len(undecided) == 0 {
		a.mu.Unlock()
		return permGranted
	}
	p := &permPrompt{id: r.ID, doc: r.Doc, page: src.Page, origin: r.Origin, kinds: undecided, answer: make(chan string, 1)}
	if st.perm.open == nil {
		catchUpBinding(a, src)
		openPermPrompt(a, p)
	} else {
		st.perm.waiting = append(st.perm.waiting, p)
	}
	a.mu.Unlock()
	select {
	case ans := <-p.answer:
		return ans
	case <-a.done:
		return permDismissed
	}
}

// openPermPrompt makes p the open prompt, with a.mu held: in the active tab
// it takes focus, and NVDA says it; in another tab it waits there, unfocused.
func openPermPrompt(a *announcer, p *permPrompt) {
	a.nvda.perm.open = p
	if p.page == a.page {
		focusPermPrompt(a, p)
	}
}

// closePermPrompt closes the open prompt p, with a.mu held, answering it
// with ans (remembered for its origin unless dismissed); the next request
// waiting opens. It returns whether focus goes back to the page (p had it
// and no other prompt took it).
func closePermPrompt(a *announcer, p *permPrompt, ans string) bool {
	st := a.nvda
	if ans != permDismissed {
		if st.perm.answers == nil {
			st.perm.answers = map[string]string{}
		}
		for _, k := range p.kinds {
			st.perm.answers[permKey(p.origin, k)] = ans
		}
	}
	st.perm.open = nil
	focused := p.focused
	p.focused = false
	// The requests waiting: those answered now settle, the next opens.
	for len(st.perm.waiting) > 0 && st.perm.open == nil {
		next := st.perm.waiting[0]
		st.perm.waiting = st.perm.waiting[1:]
		if settled, ok := permSettled(st.perm, next); ok {
			next.answer <- settled
			continue
		}
		openPermPrompt(a, next)
	}
	return focused && !permPromptFocused(st)
}

// permSettled is the answer remembered for all of p's permissions, if
// they all have one (any denied is denied).
func permSettled(ps *permState, p *permPrompt) (string, bool) {
	all := true
	for _, k := range p.kinds {
		switch ps.answers[permKey(p.origin, k)] {
		case permDenied:
			return permDenied, true
		case permGranted, permOnce:
		default:
			all = false
		}
	}
	if all {
		return permGranted, true
	}
	return "", false
}

// dropPermPrompts drops the requests drop matches, whose document or tab
// went away: the open prompt closes silently (what moved focus is heard on
// its own), and their requests settle dismissed. Chrome's
// PermissionRequestManager does the same as its tab navigates or closes.
func dropPermPrompts(a *announcer, drop func(*permPrompt) bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	st := a.nvda
	if st == nil || st.perm == nil {
		return
	}
	var dropped []*permPrompt
	st.perm.waiting = slices.DeleteFunc(st.perm.waiting, func(p *permPrompt) bool {
		if drop(p) {
			dropped = append(dropped, p)
			return true
		}
		return false
	})
	if p := st.perm.open; p != nil && drop(p) {
		closePermPrompt(a, p, permDismissed)
		dropped = append(dropped, p)
	}
	for _, p := range dropped {
		p.answer <- permDismissed
	}
}

// watchPermPrompts drops a's permission prompts as their tab closes or its
// top document goes away (the main frame navigated to another document: the
// id the document's script keeps differs from the one the request came
// from; a same-document navigation keeps it). It is done from Go: a page's
// pagehide can't call a binding as the document unloads.
func watchPermPrompts(b *Browser, a *announcer) {
	b.context.OnPageClose(func(pg playwright.Page) {
		go dropPermPrompts(a, func(p *permPrompt) bool { return p.page == pg })
		go expirePermOnce(b, a, pg)
	})
	b.context.OnFrameNavigated(func(f playwright.Frame) {
		if f.ParentFrame() != nil || f.Page() == nil {
			return
		}
		pg := f.Page()
		go expirePermOnce(b, a, nil)
		go func() {
			v, _ := f.Evaluate(`() => { try { return window[Symbol.for('aclio.doc')] || '' } catch (e) { return '' } }`)
			doc, _ := v.(string)
			dropPermPrompts(a, func(p *permPrompt) bool { return p.page == pg && p.doc != doc })
		}()
	})
}

// expirePermOnce forgets the "Allow this time" answers of the origins no tab
// (other than closed, the tab that just closed) has as its top-level document
// any more: Chrome's one-time grants end when the last tab of the origin
// navigates away or closes. The page store and the browser's grants follow.
func expirePermOnce(b *Browser, a *announcer, closed playwright.Page) {
	open := map[string]bool{}
	for _, pg := range b.context.Pages() {
		if pg == closed {
			continue
		}
		if u, err := url.Parse(pg.URL()); err == nil && u.Host != "" {
			open[u.Scheme+"://"+u.Host] = true
		}
	}
	a.mu.Lock()
	var expired []string
	var keep []string
	if a.nvda != nil && a.nvda.perm != nil {
		for k, v := range a.nvda.perm.answers {
			origin, _, _ := strings.Cut(k, " ")
			switch {
			case v == permOnce && !open[origin]:
				expired = append(expired, k)
				delete(a.nvda.perm.answers, k)
			case v == permGranted || v == permOnce:
				keep = append(keep, k)
			}
		}
	}
	a.mu.Unlock()
	if len(expired) == 0 {
		return
	}
	for _, k := range expired {
		raw, _ := json.Marshal([]string{k, "default"})
		script := fmt.Sprintf(`(() => { const [k, v] = %s; const f = window[Symbol.for('aclio.setPermission')]; if (f) f(k, v); else (window[Symbol.for('aclio.permissions')] ||= {})[k] = v; })()`, raw)
		_ = b.context.AddInitScript(playwright.Script{Content: &script})
		for _, pg := range b.context.Pages() {
			for _, f := range pg.Frames() {
				_, _ = f.Evaluate(script)
			}
		}
	}
	// The browser's grants: clear them all, and grant the remembered ones again.
	_ = b.context.ClearPermissions()
	for _, k := range keep {
		origin, kind, _ := strings.Cut(k, " ")
		if kind == permNotifications {
			continue
		}
		o := origin
		_ = b.context.GrantPermissions([]string{kind}, playwright.BrowserContextGrantPermissionsOptions{Origin: &o})
	}
}

// rememberPermission tells the browser of origin's answer for kinds: every
// document of the origin, open now (each frame of each tab) or loaded later,
// reads it (Notification.permission, navigator.permissions.query); allowed
// location, camera or microphone is granted to the origin in the context,
// so the browser's own API runs.
func rememberPermission(b *Browser, origin string, kinds []string, ans string) {
	if ans == permDismissed {
		return
	}
	var grant []string
	for _, k := range kinds {
		pageAns := ans
		if ans == permOnce { // the page reads it as granted
			pageAns = permGranted
		}
		arg := []string{permKey(origin, k), pageAns}
		raw, _ := json.Marshal(arg)
		script := fmt.Sprintf(`(() => { const [k, v] = %s; const f = window[Symbol.for('aclio.setPermission')]; if (f) f(k, v); else (window[Symbol.for('aclio.permissions')] ||= {})[k] = v; })()`, raw)
		_ = b.context.AddInitScript(playwright.Script{Content: &script})
		for _, pg := range b.context.Pages() {
			for _, f := range pg.Frames() {
				_, _ = f.Evaluate(script)
			}
		}
		if (ans == permGranted || ans == permOnce) && k != permNotifications {
			grant = append(grant, k)
		}
	}
	if len(grant) > 0 {
		_ = b.context.GrantPermissions(grant, playwright.BrowserContextGrantPermissionsOptions{Origin: &origin})
	}
}

// permPromptResult is what an action reports of the prompt as it opens, or
// as F6 reaches it.
func permPromptResult(p *permPrompt) string {
	p.told = true
	return fmt.Sprintf("Chrome's permission prompt has focus (%q): Tab and Shift+Tab move between its buttons (%s), Enter or Space presses the focused button, Escape or Alt+F4 closes it unanswered.", permTitle(p.origin, p.kinds), strings.Join(permButtons(p), ", "))
}

// permPromptOpened is what the action reports of a prompt that opened during
// it and took focus, once (nil for none): the agent needs to know its keys
// go to Chrome's prompt.
func permPromptOpened(b *Browser) *string {
	if b.nvda == nil {
		return nil
	}
	a, unlock := omniboxLock(b)
	defer unlock()
	p := permPromptOf(a.nvda)
	if p == nil || !p.focused || p.told {
		return nil
	}
	msg := permPromptResult(p)
	return &msg
}

// focusPermPromptPane gives focus to the prompt open in b's active tab, from
// the page or the address bar (F6), and says what happened.
func focusPermPromptPane(b *Browser, key string) string {
	a, unlock := omniboxLock(b)
	defer unlock()
	p := permPromptOf(a.nvda)
	if p == nil {
		return "Chrome's permission prompt is no longer open: nothing happened."
	}
	focusPermPrompt(a, p)
	return fmt.Sprintf("Chrome moved focus to its permission prompt (%s). %s", key, permPromptResult(p))
}

// leavePermPrompt takes focus out of the prompt, with a.mu held, leaving it
// open.
func leavePermPrompt(st *nvdaState) {
	if p := permPromptOf(st); p != nil && p.focused {
		p.focused, p.last, p.voLast = false, nil, nil
		st.typedWord = nil
	}
}

// leavePermPromptToPage takes focus from the prompt back to the page
// (Shift+F6), leaving the prompt open: NVDA speaks focus returning to the
// page's document (returnToDocument).
func leavePermPromptToPage(b *Browser) {
	a, unlock := omniboxLock(b)
	defer unlock()
	st := a.nvda
	leavePermPrompt(st)
	if a.cdp == nil || modeOf(st) == action.NVDAModeSleep {
		return
	}
	processFromForeground(a)
	if buf, err := vbufFor(a); err == nil {
		returnToDocument(a, buf)
	}
}

// permPromptKey handles key, which NVDA let through (result, nil for
// nothing to say), in Chrome's permission prompt, and says what happened.
func permPromptKey(b *Browser, key string, result *string) (*string, error) {
	report := func(msg string) (*string, error) {
		if result != nil {
			msg = *result + " " + msg
		}
		return &msg, nil
	}
	a, unlock := omniboxLock(b)
	st := a.nvda
	p := permPromptOf(st)
	if p == nil || !p.focused {
		unlock()
		return report("Chrome's permission prompt no longer has focus: the key did nothing.")
	}
	k := numLockKey(st, parseKey(key))
	bare := !k.ctrl && !k.alt && !k.nvda && !k.meta
	switch {
	case bare && k.base == "Tab":
		n := len(permButtons(p))
		if k.shift {
			p.focus = (p.focus + n - 1) % n
		} else {
			p.focus = (p.focus + 1) % n
		}
		sayPermPrompt(a, p)
		sayPermPromptVO(a, p)
		name := *permPromptElement(p).Name
		unlock()
		return report(fmt.Sprintf("Chrome's permission prompt: focus moved to %s.", name))
	case bare && k.base == "F6":
		unlock()
		c := browserKeyCmd{cmd: cmdNextPane}
		if k.shift {
			c.cmd = cmdPrevPane
		}
		return report(paneCommand(b, c))
	case bare && !k.shift && k.base == "Escape":
		return answerPermPrompt(b, a, unlock, p, permDismissed, report)
	case k.altF4():
		// Windows' close key: Chrome's views bubble closes unanswered, as
		// on Escape (the views dialog's Cancel / close).
		return answerPermPrompt(b, a, unlock, p, permDismissed, func(msg string) (*string, error) {
			return report("Alt+F4" + strings.TrimPrefix(msg, "Escape"))
		})
	case bare && !k.shift && (k.base == "Enter" || k.base == "NumpadEnter" || k.base == "Space"):
		return answerPermPrompt(b, a, unlock, p, permButtonAnswer(p), report)
	}
	unlock()
	return report("Chrome's permission prompt has focus: that key does nothing there, and it didn't reach the page.")
}

// answerPermPrompt answers the open prompt p with ans, with a.mu held
// (unlock releasing it): Chrome closes it, focus goes back to the page
// (which NVDA speaks as focus returning to its document, and VoiceOver
// in any of NVDA's modes as the page's focus, as after a JavaScript dialog) unless
// another request's prompt opens, the answer is remembered, and the page's
// request settles.
func answerPermPrompt(b *Browser, a *announcer, unlock func(), p *permPrompt, ans string, report func(string) (*string, error)) (*string, error) {
	label := permButtons(p)[p.focus]
	back := closePermPrompt(a, p, ans)
	st := a.nvda
	st.typedWord = nil
	if back && a.cdp != nil {
		if modeOf(st) != action.NVDAModeSleep {
			processFromForeground(a)
			if buf, err := vbufFor(a); err == nil {
				returnToDocument(a, buf)
			}
		}
		// VoiceOver, which NVDA's sleep mode doesn't touch, hears focus
		// back in the page in any mode.
		if items, err := voDescribeFocus(a); err == nil {
			sayVO(a, items...)
		}
	}
	next := permPromptOf(st)
	unlock()
	rememberPermission(b, p.origin, p.kinds, ans)
	p.answer <- ans
	var msg string
	lines := strings.Join(permLines(p.kinds), ", ")
	switch ans {
	case permGranted:
		msg = fmt.Sprintf("Pressed %s: Chrome closed its permission prompt and allowed %s for %s, for the rest of the session.", label, lines, permissionSite(p.origin))
	case permOnce:
		msg = fmt.Sprintf("Pressed %s: Chrome closed its permission prompt and allowed %s for %s this time only, until its last tab on the site navigates away or closes.", label, lines, permissionSite(p.origin))
	case permDenied:
		msg = fmt.Sprintf("Pressed %s: Chrome closed its permission prompt and blocked %s for %s, for the rest of the session.", label, lines, permissionSite(p.origin))
	default:
		msg = fmt.Sprintf("Escape: Chrome closed its permission prompt unanswered (%s dismissed: the page may ask again).", lines)
	}
	if next != nil && next.focused {
		msg += " Another request's prompt opened. " + permPromptResult(next)
	} else if back {
		msg += " Focus went back to the page."
	}
	return report(msg)
}

// permPromptNVDAKey is chromeUINVDAKey for the permission prompt, with a.mu
// held: NVDA's report commands report the focused button.
func permPromptNVDAKey(a *announcer, st *nvdaState, k key, repeats int) (decided, handled bool, msg *string) {
	const what = "Chrome's permission prompt"
	return chromeUINVDAKey(k, what, "the prompt", func(cmd reportCommand) string {
		if modeOf(st) == action.NVDAModeSleep {
			return "NVDA is asleep: it reported nothing, and " + what + " is still open."
		}
		if cmd == reportClipboard {
			onDemand(st, func() { reportClipboardText(a, repeats) })
			return "NVDA reported this in " + what + "; nothing changed, and the key didn't reach the page."
		}
		p := permPromptOf(st)
		return nvdaWindowReport(a, nvdaWindow{what: what, title: permTitle(p.origin, p.kinds), fe: permPromptElement(p)}, cmd, repeats)
	})
}

// permPromptVOKey handles VO key key while Chrome's permission prompt has
// focus, as VoiceOver does in the bubble (see jsDialogVOKey): VO+ArrowRight /
// VO+ArrowLeft move its cursor over the title, the text and the buttons
// (keyboard focus following it onto a button, both readers hearing the focus
// change), playing its boundary sound at either end; VO+Space presses the
// button the cursor is on. Its other commands do nothing there: no VO key
// reaches NVDA or the page while the prompt has focus.
func permPromptVOKey(b *Browser, key string) (*string, error) {
	const what = "Chrome's permission prompt"
	say := func(msg string) (*string, error) { return &msg, nil }
	a, unlock := omniboxLock(b)
	p := permPromptOf(a.nvda)
	if p == nil || !p.focused {
		unlock()
		return say(what + " no longer has focus: the VO key did nothing.")
	}
	k := parseKey(key)
	a.hint = nil
	cutOffVO(a, a.batchFrom, len(a.said)) // a key VoiceOver takes starts a new utterance
	plain := !k.shift && !k.ctrl && !k.alt && !k.meta && !k.cmd && !k.nvda && !k.fn
	items := permVOItems(p)
	p.voCursor = min(max(p.voCursor, 0), len(items)-1)
	switch {
	case plain && (k.base == "ArrowRight" || k.base == "ArrowLeft"):
		i := p.voCursor + 1
		if k.base == "ArrowLeft" {
			i = p.voCursor - 1
		}
		if i < 0 || i >= len(items) {
			sayVO(a, voSoundBoundary)
			unlock()
			edge := "start"
			if i >= len(items) {
				edge = "end"
			}
			return say(fmt.Sprintf("VoiceOver's cursor is at the %s of %s: it stayed, and %s.", edge, what, voSoundPhrase(a, "VoiceOver played its boundary sound", "VoiceOver played nothing")))
		}
		p.voCursor = i
		it := items[i]
		switch {
		case it.isText:
			sayVO(a, it.text)
		case voiceOverTracks(a) && it.button != p.focus:
			// Keyboard focus follows the VoiceOver cursor: both readers hear
			// the focus change.
			p.focus = it.button
			sayPermPrompt(a, p)
			sayPermPromptVO(a, p)
		default:
			fe := permPromptElement(&permPrompt{origin: p.origin, kinds: p.kinds, focus: it.button})
			sayVO(a, voAnnounce(a, fe, &preset.FocusedElement{Context: fe.Context})...)
			noteItemHint(a, fe)
		}
		unlock()
		return say(fmt.Sprintf("VoiceOver moved its cursor in %s; the key reached neither NVDA nor the page.", what))
	case plain && k.base == "Space":
		it := items[p.voCursor]
		if it.isText {
			unlock()
			return say(fmt.Sprintf("VoiceOver's cursor is on the text of %s, which has no action: nothing happened.", what))
		}
		p.focus = it.button
		return answerPermPrompt(b, a, unlock, p, permButtonAnswer(p), func(msg string) (*string, error) {
			return say("VoiceOver pressed " + strings.TrimPrefix(msg, "Pressed "))
		})
	}
	unlock()
	return say(fmt.Sprintf("In %s, VO+ArrowRight / VO+ArrowLeft move VoiceOver's cursor and VO+Space presses the button it is on; its other commands aren't simulated there: the VO key did nothing, didn't reach the page, and the prompt is still open.", what))
}

// permPromptVOFirst handles key when it is a VO key and Chrome's
// permission prompt has focus (permPromptVOKey), before VoiceOver's other
// handling, so none reaches the page; it reports whether it did.
func permPromptVOFirst(b *Browser, key string) (bool, *string, error) {
	if b.announcer == nil || !parseKey(key).vo {
		return false, nil, nil
	}
	a := b.announcer
	a.mu.Lock()
	focused := permPromptFocused(a.nvda)
	a.mu.Unlock()
	if !focused {
		return false, nil, nil
	}
	msg, err := permPromptVOKey(b, key)
	return true, msg, err
}

// sayPermPromptAgain says the prompt's focused button as focus comes back
// to it from one of NVDA's own windows (returnToDocument).
func sayPermPromptAgain(a *announcer, p *permPrompt) {
	p.last = nil
	sayPermPrompt(a, p)
}

// toastNote is what the page sends for a notification shown: its id (the
// page's, for its close event), title, body and origin, and whether it
// requires interaction (an alert on a Mac); or, with closed set, the id of
// one the page closed (Notification.close).
type toastNote struct {
	ID                 string `json:"id"`
	Title              string `json:"title"`
	Body               string `json:"body"`
	Origin             string `json:"origin"`
	RequireInteraction bool   `json:"requireInteraction"`
	Closed             bool   `json:"closed"`
}

// toastShown is the toast binding: Windows shows the notification raw (its
// JSON) as a toast, which NVDA speaks as Notification.event_alert does:
// with Report notifications on, as an object on focus, in any of its modes
// (sleep too: the toast isn't Chrome's), under its speech mode. On a Mac it
// is a banner, which VoiceOver speaks after NVDA (bannerSpeech),
// whatever Report notifications and Enable Web Announcements say, cutting
// nothing off; its Notifications menu lists the banner while it is shown.
// One that requires interaction is an alert there instead (voShowAlert),
// NVDA's toast the same. A notification the page closed leaves VoiceOver's
// Notifications menu and cursor, silently (voDropAlert).
func toastShown(a *announcer, src *playwright.BindingSource, raw string) {
	var n toastNote
	if json.Unmarshal([]byte(raw), &n) != nil {
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.nvda == nil {
		return
	}
	if n.Closed {
		voDropAlert(a, n.ID)
		return
	}
	catchUpBinding(a, src)
	var said []preset.Announcement
	if a.nvda.settings.ReportHelpBalloons {
		for _, t := range toastSpeech(settingsOf(a), tr(a, "window"), n.Title, n.Body, n.Origin) {
			said = append(said, preset.Announcement{Text: t, NVDA: true})
		}
	}
	if n.RequireInteraction {
		var frame playwright.Frame
		if src != nil {
			frame = src.Frame
		}
		for _, t := range voShowAlert(a, n, frame) {
			said = append(said, preset.Announcement{Text: t, VoiceOver: true})
		}
		a.said = speakUtterances(a, 1, said...)
		toastBrailleNVDA(a, n)
		a.hint = voAlertHint(a) // after the speech, which drops a pending hint
		return
	}
	banner := bannerSpeech(n.Title, n.Body, n.Origin)
	voRecordBanner(a, strings.Join(banner, bannerWords.menu))
	for _, t := range banner {
		said = append(said, preset.Announcement{Text: t, VoiceOver: true})
	}
	a.said = speakUtterances(a, 1, said...)
	toastBrailleNVDA(a, n)
}

// toastBrailleNVDA shows the toast for n on NVDA's braille display as
// Notification.event_alert does after speaking it: with Report
// notifications on, its name and role as a braille message
// (nvdaBrailleMessageAsleep), under no speech mode, asleep too: the toast
// is the shell's, and braille.handler.message doesn't check sleep.
func toastBrailleNVDA(a *announcer, n toastNote) {
	if a.nvda.settings.ReportHelpBalloons {
		nvdaBrailleMessageAsleep(a, preset.NVDABrailleNameRole(localeOf(a), toastObject(n.Title, n.Body, n.Origin)), true)
	}
}

// notificationsJS installs the page side (see the file comment). The
// answers remembered are in window[Symbol.for('aclio.permissions')], by
// "<origin> <permission>", which rememberPermission sets (through
// aclio.setPermission once the script runs, which also fires the change
// event of the PermissionStatus objects it handed out).
const notificationsJS = `(() => {
  const MARK = Symbol.for('aclio.notifications');
  if (window[MARK]) return;
  window[MARK] = true;
  const STORE = Symbol.for('aclio.permissions');
  const store = () => (window[STORE] ||= {});
  const origin = location.origin;
  // The top document's id, which Go compares to tell that the document a
  // request came from went away (a navigation).
  const DOC = Symbol.for('aclio.doc');
  if (window === window.top) window[DOC] = Math.random().toString(36).slice(2);
  let doc = '';
  try { doc = window.top[DOC] || ''; } catch (e) {}
  // Chrome denies a cross-origin frame's request, and an insecure context's.
  let crossOrigin = false;
  try { crossOrigin = window.top !== window && window.top.location.origin !== origin; } catch (e) { crossOrigin = true; }
  const blocked = crossOrigin || !window.isSecureContext || origin === 'null';
  const state = (kind) => blocked ? 'denied' : (store()[origin + ' ' + kind] || 'default');
  const statuses = { notifications: [], geolocation: [], camera: [], microphone: [] };
  window[Symbol.for('aclio.setPermission')] = (k, v) => {
    store()[k] = v;
    const [o, kind] = k.split(' ');
    if (o !== origin || !statuses[kind]) return;
    for (const ref of statuses[kind]) {
      const st = ref.deref();
      if (st) try { st.dispatchEvent(new Event('change')); if (typeof st.onchange === 'function') st.onchange(new Event('change')); } catch (e) {}
    }
  };
  // Requests go to Go one prompt at a time per set of permissions; the same
  // set asked again while one is pending shares its answer.
  const pending = new Map();
  let seq = 0;
  const call = (name, arg) => {
    const f = window[name];
    if (typeof f !== 'function') return Promise.resolve(undefined);
    try { return Promise.resolve(f(JSON.stringify(arg))); } catch (e) { return Promise.resolve(undefined); }
  };
  const ask = (kinds) => {
    if (blocked) return Promise.resolve('denied');
    if (kinds.some((k) => state(k) === 'denied')) return Promise.resolve('denied');
    const open = kinds.filter((k) => state(k) !== 'granted');
    if (!open.length) return Promise.resolve('granted');
    const key = open.join(' ');
    if (pending.has(key)) return pending.get(key).p;
    const id = Math.random().toString(36).slice(2) + (++seq);
    const p = call('` + permissionBinding + `', { id, doc, origin, kinds: open }).then((ans) => {
      pending.delete(key);
      if (ans === 'granted' || ans === 'denied') for (const k of open) store()[origin + ' ' + k] = ans;
      if (ans === 'granted-once') return 'granted';
      return ans === 'granted' || ans === 'denied' ? ans : 'default';
    });
    pending.set(key, { id, p });
    return p;
  };
  // A notification shown goes to Go with an id. One that requires
  // interaction is an alert on a Mac, which VoiceOver's Actions menu can
  // close: Go calls aclio.closeNotification with its id, which fires the
  // Notification's close event. Its close() tells Go the page closed it.
  const live = new Map();
  const toast = (title, body, requireInteraction, n) => {
    const id = Math.random().toString(36).slice(2) + (++seq);
    if (n) live.set(id, n);
    call('` + toastBinding + `', { id, title: String(title), body: body == null ? '' : String(body), origin, requireInteraction: !!requireInteraction });
    return id;
  };
  window[Symbol.for('aclio.closeNotification')] = (id) => {
    const n = live.get(id);
    if (!n) return false;
    live.delete(id);
    setTimeout(() => fire(n, 'close'), 0);
    return true;
  };

  // Notification.
  const Real = window.Notification;
  const NOTE_ID = Symbol('aclio.noteId');
  const fire = (target, type) => {
    const ev = new Event(type);
    target.dispatchEvent(ev);
    const h = target['on' + type];
    if (typeof h === 'function') { try { h.call(target, ev); } catch (e) { setTimeout(() => { throw e; }, 0); } }
  };
  class Notification extends EventTarget {
    constructor(title, options) {
      super();
      if (arguments.length < 1) throw new TypeError("Failed to construct 'Notification': 1 argument required, but only 0 present.");
      const o = options || {};
      this.title = String(title);
      this.body = o.body == null ? '' : String(o.body);
      this.tag = o.tag == null ? '' : String(o.tag);
      this.icon = o.icon == null ? '' : String(o.icon);
      this.badge = o.badge == null ? '' : String(o.badge);
      this.image = o.image == null ? '' : String(o.image);
      this.dir = o.dir || 'auto';
      this.lang = o.lang || '';
      this.data = o.data === undefined ? null : o.data;
      this.silent = o.silent === undefined ? null : o.silent;
      this.requireInteraction = !!o.requireInteraction;
      this.renotify = !!o.renotify;
      this.timestamp = o.timestamp == null ? Date.now() : o.timestamp;
      this.actions = [];
      this.onclick = this.onshow = this.onerror = this.onclose = null;
      const granted = state('notifications') === 'granted';
      if (granted) this[NOTE_ID] = toast(this.title, this.body, this.requireInteraction, this);
      setTimeout(() => fire(this, granted ? 'show' : 'error'), 0);
    }
    close() {
      const id = this[NOTE_ID];
      if (id && live.delete(id)) call('` + toastBinding + `', { id, closed: true });
      setTimeout(() => fire(this, 'close'), 0);
    }
    static get permission() { return state('notifications'); }
    static get maxActions() { return Real && typeof Real.maxActions === 'number' ? Real.maxActions : 2; }
    static requestPermission(callback) {
      return ask(['notifications']).then((ans) => {
        if (typeof callback === 'function') { try { callback(ans); } catch (e) { setTimeout(() => { throw e; }, 0); } }
        return ans;
      });
    }
  }
  Object.defineProperty(window, 'Notification', { value: Notification, writable: true, configurable: true, enumerable: false });

  // ServiceWorkerRegistration.prototype.showNotification.
  if (window.ServiceWorkerRegistration && ServiceWorkerRegistration.prototype.showNotification) {
    ServiceWorkerRegistration.prototype.showNotification = function (title, options) {
      if (arguments.length < 1) return Promise.reject(new TypeError("Failed to execute 'showNotification' on 'ServiceWorkerRegistration': 1 argument required, but only 0 present."));
      if (state('notifications') !== 'granted') return Promise.reject(new TypeError('No notification permission has been granted for this origin.'));
      const o = options || {};
      toast(title, o.body, o.requireInteraction);
      return Promise.resolve(undefined);
    };
    ServiceWorkerRegistration.prototype.getNotifications = function () { return Promise.resolve([]); };
  }

  // navigator.permissions.query: the state for the four permissions.
  const NAMES = { notifications: 'notifications', push: 'notifications', geolocation: 'geolocation', camera: 'camera', microphone: 'microphone' };
  if (window.Permissions && Permissions.prototype.query) {
    const query = Permissions.prototype.query;
    Permissions.prototype.query = function (desc) {
      const kind = desc && NAMES[desc.name];
      return query.apply(this, arguments).then((st) => {
        if (!kind) return st;
        try {
          Object.defineProperty(st, 'state', { get: () => { const s = state(kind); return s === 'default' ? 'prompt' : s; }, configurable: true });
          statuses[kind].push(new WeakRef(st));
        } catch (e) {}
        return st;
      });
    };
  }

  if (!window.isSecureContext) return; // the browser's own APIs refuse there

  // Geolocation.
  if (window.Geolocation && navigator.geolocation) {
    const G = Geolocation.prototype;
    const get = G.getCurrentPosition, watch = G.watchPosition, clear = G.clearWatch;
    const denied = (error) => {
      if (typeof error !== 'function') return;
      setTimeout(() => error({ code: 1, message: 'User denied Geolocation', PERMISSION_DENIED: 1, POSITION_UNAVAILABLE: 2, TIMEOUT: 3 }), 0);
    };
    G.getCurrentPosition = function (success, error, options) {
      ask(['geolocation']).then((ans) => { if (ans === 'granted') get.call(this, success, error, options); else denied(error); });
    };
    let ids = 0;
    const watches = new Map();
    G.watchPosition = function (success, error, options) {
      const id = ++ids;
      watches.set(id, null);
      ask(['geolocation']).then((ans) => {
        if (!watches.has(id)) return;
        if (ans === 'granted') watches.set(id, watch.call(this, success, error, options)); else denied(error);
      });
      return id;
    };
    G.clearWatch = function (id) {
      const real = watches.get(id);
      watches.delete(id);
      if (real != null) clear.call(this, real);
    };
  }

  // getUserMedia: the microphone for audio, the camera for video.
  if (window.MediaDevices && MediaDevices.prototype.getUserMedia) {
    const gum = MediaDevices.prototype.getUserMedia;
    MediaDevices.prototype.getUserMedia = function (constraints) {
      const kinds = [];
      if (constraints && constraints.audio) kinds.push('microphone');
      if (constraints && constraints.video) kinds.push('camera');
      if (!kinds.length) return gum.apply(this, arguments);
      return ask(kinds).then((ans) => ans === 'granted' ? gum.call(this, constraints)
        : Promise.reject(new DOMException(ans === 'denied' ? 'Permission denied' : 'Permission dismissed', 'NotAllowedError')));
    };
  }
})()`
