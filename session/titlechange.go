package session

import (
	"encoding/json"
	"strings"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
)

// The page's title changing, as NVDA hears it in Chrome: the root web area's
// name is the document's title, and when it changes Chromium fires
// EVENT_OBJECT_NAMECHANGE on it (BrowserAccessibilityManagerWin's
// NAME_CHANGED, as its name doesn't come from its contents: Blink takes it
// from the <title> element, which CDP's accessibility tree gives as its name
// source, relatedElement / title). NVDAObject's event_nameChange speaks the
// new name, alone, when the object is NVDA's focus (speakObjectProperties(name=True, reason=OutputReason.CHANGE));
// neither browse mode nor ia2Web intercepts it. The document is NVDA's focus
// whenever no element has focus: after a page load that focused nothing, in
// browse mode (whose cursor doesn't move focus) and after focus was lost, in
// either mode. So a single-page app setting document.title ("Inbox (3)") is
// heard, as one utterance, in NVDA's speech mode and kept as NVDA+X's last
// speech. Asleep, NVDA speaks nothing (eventHandler.executeEvent skips
// _EventExecuter in sleep mode). VoiceOver isn't told.
//
// The page queues each change of the active tab's top document title once it
// has loaded (announcerJS's title entries); a title set while it loads is
// part of the page load, which says it (pageload.go).

// titleChangeNVDA handles a title entry (its JSON: the new title, and whether
// an element had focus then).
func titleChangeNVDA(a *announcer, js string) {
	var e struct {
		Title   string `json:"title"`
		Focused bool   `json:"focused"`
	}
	if json.Unmarshal([]byte(js), &e) != nil {
		return
	}
	title := strings.TrimSpace(e.Title)
	// The title NVDA last had: the page load or focus loss, read after the
	// change, may have said it already.
	prev := a.title
	a.title = title
	if e.Focused || title == prev || a.nvda == nil || modeOf(a.nvda) == action.NVDAModeSleep {
		return
	}
	sayNVDA(a, title)
}
