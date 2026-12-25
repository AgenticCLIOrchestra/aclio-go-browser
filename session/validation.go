package session

import (
	"encoding/json"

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
// NVDA would hear the alert too, on Windows, but it isn't simulated here:
// NVDA's feed is unchanged.

// validationMessage is what the page side sends when the bubble shows (the
// announcer's 'V' entry): the message VoiceOver reads.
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
