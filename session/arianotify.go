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
// puts the announcement in hidden live regions NVDA reads instead. Chrome
// maps interrupt and priority to UI Automation's NotificationProcessing
// (uiaProcessing), and NVDA speaks by it:
//
//   - Interrupt "all", or "pending" with priority "high" (MostRecent,
//     ImportantMostRecent): NVDA cancels its speech first
//     (speech.cancelSpeech), unless say all is running: then it speaks it at
//     once (Spri.NOW) and the say all resumes after it, not cut off.
//   - Priority "high" otherwise (ImportantAll): spoken after the utterance
//     being said, before the speech queued (Spri.NEXT), as an assertive live
//     region; nothing is cut off.
//   - Otherwise (All, CurrentThenMostRecent): queued (normal priority), as
//     a polite live region; "pending" alone cuts nothing off.
//
// During a say all of this batch, the last two go into it as live regions
// do (sayAllLiveAt), and the first after the chunk being said.
//
// On macOS, Chrome posts it to VoiceOver as an announcement
// (PostAnnouncementNotification), which VoiceOver speaks: priority "high"
// as NSAccessibilityPriorityHigh, which cuts off what VoiceOver was saying
// first, else NSAccessibilityPriorityMedium, which cuts nothing off and is
// dropped while VoiceOver is still speaking in the batch (voSpeaking: a
// Read All, focus speech, a hint not cut off), spoken only when VoiceOver
// is silent. macOS has no priority that waits behind current speech
// (https://github.com/AccessKit/accesskit/issues/852, measured on macOS
// 27.0.1: "VoiceOver drops a medium-priority announcement that arrives
// while it is speaking"; nothing signals the drop). A dropped one isn't
// said, isn't in VO-N's list, and the action's result says so (voDrop).
// Medium confidence. Chrome doesn't read interrupt on macOS, so "all" or
// "pending" alone is Medium too (BrowserAccessibilityManagerMac::
// FireAriaNotificationEvent, https://raw.githubusercontent.com/chromium/chromium/main/ui/accessibility/platform/browser_accessibility_manager_mac.mm;
// see interrupt.go). Unlike a live region, which Chrome posts to VoiceOver
// natively (kAXLiveRegionChangedNotification), this is an announcement.

// ariaNotification is an ariaNotify call: its announcement, priority
// ("normal" or "high") and interrupt ("none", "all" or "pending").
type ariaNotification struct {
	Text      string `json:"text"`
	Priority  string `json:"priority"`
	Interrupt string `json:"interrupt"`
}

// UI Automation's NotificationProcessing values Chrome raises an ariaNotify
// call with.
const (
	uiaImportantAll        = "ImportantAll"
	uiaImportantMostRecent = "ImportantMostRecent"
	uiaAll                 = "All"
	uiaMostRecent          = "MostRecent"
	uiaCurrentThenMost     = "CurrentThenMostRecent"
)

// uiaProcessing is the NotificationProcessing Chrome on Windows raises n
// with (BrowserAccessibilityManagerWin::FireAriaNotificationEvent): pending
// with priority high is resolved as interrupt all.
func uiaProcessing(n ariaNotification) string {
	high := n.Priority == "high"
	switch n.Interrupt {
	case "all":
		if high {
			return uiaImportantMostRecent
		}
		return uiaMostRecent
	case "pending":
		if high {
			return uiaImportantMostRecent
		}
		return uiaCurrentThenMost
	}
	if high {
		return uiaImportantAll
	}
	return uiaAll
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
	// NVDA's event_UIA_notification: where its message goes. With one of
	// NVDA's own windows in front, the focus object's appModule isn't
	// Chrome's: NVDA drops the notification before cancelling any speech
	// (pageInBackground), and VoiceOver's item is all there is.
	nvda := !pageInBackground(a.nvda)
	pos, inSayAll := 0, false
	switch proc := uiaProcessing(n); {
	case !nvda:
	case proc == uiaMostRecent || proc == uiaImportantMostRecent:
		if sayAllPending(a) && a.nvda.paused == nil {
			// Spri.NOW: said at once, the say all resuming after it.
			pos, inSayAll = sayAllLiveAt(a, true)
		} else {
			cutOffNVDA(a, a.batchFrom, len(a.said)) // speech.cancelSpeech
		}
	case proc == uiaImportantAll:
		pos, inSayAll = sayAllLiveAt(a, true) // Spri.NEXT
	default:
		pos, inSayAll = sayAllLiveAt(a, false) // normal priority
	}
	// With VoiceOver's "Enable Web Announcements" off (voweb.go) VoiceOver
	// ignores the announcement: no cut-off, no VO-N entry, nothing said; so
	// too with the page silenced by "Toggle announcements for web region",
	// an ariaNotify call being no live region's.
	vo := voVoiceOverNotifies(a)
	if vo && n.Priority == "high" { // NSAccessibilityPriorityHigh; interrupt isn't read on macOS
		voHighPriority(a)
	} else if vo && voSpeaking(a) {
		// NSAccessibilityPriorityMedium while VoiceOver speaks: dropped.
		voDrop(a, text)
		vo = false
	}
	if vo {
		voRecordNotification(a, text) // for VoiceOver's Notifications menu (vohelp.go)
	}
	if !nvda && !vo {
		return
	}
	item := preset.Announcement{Text: text, NVDA: nvda, VoiceOver: vo}
	if !inSayAll {
		a.said = appendSaid(a, item)
	} else {
		// NVDA speaks it within the say all; VoiceOver, not reading the
		// page, at once.
		if vo {
			a.said = appendSaid(a, preset.Announcement{Text: text, VoiceOver: true})
		}
		item.VoiceOver = false
		insertSaid(a, pos, item)
	}
	if nvda {
		// event_UIA_notification's ui.message(displayString) shows the text
		// on NVDA's braille display as a message too, whatever the speech
		// mode.
		nvdaBrailleMessage(a, text)
	}
}
