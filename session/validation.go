package session

import (
	"encoding/json"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// Chrome's form validation bubble. When interactive validation fails (a
// submit by Enter, a submit button or requestSubmit(), or the page's
// reportValidity()), Blink fires invalid at each invalid control, focuses
// the first whose event the page didn't cancel and shows its
// validationMessage in a bubble: "Please fill out this field." and the
// other IDS_FORM_VALIDATION_* strings (blink_strings.grd), or the page's
// setCustomValidity text, with a pattern mismatch's title after it. A form
// with novalidate, or a submitter with formnovalidate, validates nothing,
// so fires no invalid event.
//
// Blink's accessibility tree gets a synthetic object for the bubble, an
// alert hung off the document root (AXObjectCacheImpl::
// GetOrCreateValidationMessageObject), made anew each time it shows so
// that an alert event fires (RemoveValidationMessageObjectWithCleanLayout),
// and left out when the control has aria-errormessage
// (ValidationMessageObjectIfInvalid). On macOS VoiceOver reads it as it
// reads a new role=alert: its alert earcon, then the text, cutting off what
// it was saying (high confidence that it is an alert, medium on VoiceOver's
// exact speech: no recording was found). It comes after the field's focus
// speech, as Blink focuses the field before it shows the bubble.
//
// NVDA hears the alert too, on Windows: Chromium fires EVENT_SYSTEM_ALERT
// for the new alert object (BrowserAccessibilityManagerWin's
// AXEventGenerator::Event::ALERT), and IAccessible's event_alert speaks it
// as an object on focus (speakObject, OutputReason.FOCUS, Spri.NOW), as it
// does a role=alert the page adds (sayAlertNVDA). It returns early only for
// an empty alert or one the focus is in; the focus is on the invalid
// control, outside the alert, so it speaks, after the field's focus speech
// (event_alert processes the pending gainFocus first). Blink's validation
// message object (an AXObject with is_validation_message_, ax_object.cc)
// gives the bubble's text as its name (AXObject::TextAlternative, from
// contents: the validationMessage, then a space and the sub-message), with no
// description and no children, so NVDA says the message, then "alert"
// (nvdaValidationMessage).

// validationMessage is what the page side sends when the bubble shows (the
// announcer's 'V' entry): the message VoiceOver and NVDA read.
type validationMessage struct {
	Text string `json:"text"`
}

// voValidationMessage speaks the validation bubble raw (its JSON) as
// VoiceOver does, VoiceOver's alone. With "Enable Web Announcements" off,
// or the page silenced by "Toggle announcements for web region" (the alert
// hangs off the document root, in no region of the page's), VoiceOver
// ignores it: no cut-off, no VO-N entry, nothing said.
func voValidationMessage(a *announcer, raw string) {
	var m validationMessage
	if json.Unmarshal([]byte(raw), &m) != nil {
		return
	}
	text := liveCap(liveNorm(m.Text))
	if text == "" || !voVoiceOverNotifies(a) {
		return
	}
	voHighPriority(a)              // an alert cuts off what VoiceOver was saying
	voRecordNotification(a, text) // for VO-N (vohelp.go)
	a.said = appendLiveSaid(a,
		preset.Announcement{Text: voSoundAlert, VoiceOver: true},
		preset.Announcement{Text: text, VoiceOver: true})
}

// nvdaValidationMessage speaks the validation bubble raw (its JSON) as NVDA
// does, NVDA's alone: IAccessible's event_alert on the alert object Blink
// makes for it, its name the message, spoken as an object on focus by NVDA's
// own focus speech (the message, then "alert", from nvdalocale). Spri.NOW
// cuts nothing off (interrupt.go): it goes after the field's focus speech.
// Asleep, NVDA's event handler runs no alert event (eventHandler's
// executeEvent runs only gainFocus in sleep mode), unlike a live region
// (appendLiveSaid); the off speech mode drops it as any speech.
// VoiceOver's switches (web announcements, the page's region silenced)
// don't touch it. With one of NVDA's own windows in front, its event
// handler drops the alert event (pageInBackground).
func nvdaValidationMessage(a *announcer, raw string) {
	if a.nvda == nil || modeOf(a.nvda) == action.NVDAModeSleep || pageInBackground(a.nvda) {
		return
	}
	var m validationMessage
	if json.Unmarshal([]byte(raw), &m) != nil {
		return
	}
	name := liveNorm(m.Text)
	if name == "" {
		return // event_alert: no name, description or children
	}
	role := "alert"
	fe := preset.FocusedElement{Role: &role, Name: &name}
	sayNVDA(a, preset.AnnounceNVDA(localeOf(a), settingsOf(a), &fe, nil)...)
	nvdaBrailleAlert(a, &fe)
}
