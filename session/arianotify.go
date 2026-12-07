package session

import (
	"encoding/json"
	"strings"

	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// The page's ariaNotify (document.ariaNotify, element.ariaNotify): Chrome on
// Windows raises a UI Automation notification with the announcement
// (BrowserAccessibilityManagerWin::FireAriaNotificationEvent), which NVDA
// speaks as a message whatever object it is reading Chrome through
// (UIAHandler's notification handler, NVDAObjects.UIA's
// event_UIA_notification); with Chrome's UI Automation provider off it
// puts the announcement in hidden live regions NVDA reads instead. Interrupt
// "all" (UI Automation's MostRecent processing) cancels what NVDA was saying
// first; "none" and "pending" don't. On macOS, Chrome posts it to
// VoiceOver as an announcement, which VoiceOver speaks: with priority "high"
// or interrupt "all" or "pending" as NSAccessibilityPriorityHigh, which cuts
// off what VoiceOver was saying first, else NSAccessibilityPriorityMedium,
// queued (BrowserAccessibilityManagerMac::FireAriaNotificationEvent; see
// interrupt.go).

// ariaNotification is an ariaNotify call: its announcement, priority
// ("normal" or "high") and interrupt ("none", "all" or "pending").
type ariaNotification struct {
	Text      string `json:"text"`
	Priority  string `json:"priority"`
	Interrupt string `json:"interrupt"`
}

// ariaNotify speaks the ariaNotify call raw (its JSON) as both readers
// do, VoiceOver only with its web announcements on.
func ariaNotify(a *announcer, raw string) {
	var n ariaNotification
	if json.Unmarshal([]byte(raw), &n) != nil {
		return
	}
	text := strings.Join(strings.Fields(n.Text), " ")
	if text == "" {
		return
	}
	if n.Interrupt == "all" {
		cutOffNVDA(a, a.batchFrom, len(a.said))
	}
	// With VoiceOver's "Enable Web Announcements" off (voweb.go) VoiceOver
	// ignores the announcement: no cut-off, no VO-N entry, nothing said.
	vo := voWebAnnouncements(a)
	if vo && (n.Priority == "high" || n.Interrupt == "all" || n.Interrupt == "pending") {
		voHighPriority(a)
	}
	if vo {
		voRecordNotification(a, text) // for VoiceOver's Notifications menu (vohelp.go)
	}
	a.said = appendSaid(a, preset.Announcement{Text: text, NVDA: true, VoiceOver: vo})
}
