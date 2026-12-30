package session

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/mxschmitt/playwright-go"
)

// A web notification that requires interaction, as VoiceOver meets it on
// macOS. Chrome shows a notification that never times out
// (requireInteraction: true) as an alert rather than a banner
// (IsAlertNotificationMac in Chromium's
// chrome/browser/notifications/mac/notification_utils.cc; its other case, a
// progress notification, a page can't make). Apple ("Work with notifications",
// support.apple.com/guide/voiceover/vo082d92ca69/mac):
// "When you receive one, VoiceOver says Notification Alert while the
// VoiceOver cursor automatically moves to the notification; the cursor
// remains there until you take an action or navigate elsewhere." "When a
// notification is in the VoiceOver cursor, VoiceOver announces the available
// actions you can take, such as Snooze, Reply or Close." "To open the
// Actions menu for a notification press VO-Command-Space bar."
//
// So, as the page shows one (toastShown), VoiceOver says alertSpeech
// ("Notification Alert", "Google Chrome", the title, the subtitle, the
// body), cutting nothing off as a banner does, and its cursor moves onto the
// notification, outside the page (voState.alertAt); the actions are its hint
// after VoiceOver's pause (alertWords.actionsHint and the actions' names).
// There VO-Command-Space opens the Actions menu (alertWords.actions: Close,
// Options), which works as the page's (voMenuKey): Close takes the alert
// away and fires the page's close event on its Notification (a service
// worker registration's showNotification has no object to fire it on);
// Options, the menu macOS shows, isn't simulated. VO-Fn-F3 and VO-Fn-F4
// describe it (alertItems); VO-Shift-N reads its hint. A VoiceOver
// navigation key (VO-arrows, VO-Home, VO-End, VO-Page Up / Down, VO-Shift-Fn-F4,
// VO-Command-Fn-F4, VO-Shift-Fn-F5, VO-Command-Fn-F5; Quick Nav's arrows and
// letters) takes the cursor back into the page, where it was, and does what
// it does from there; so does keyboard focus moving (cursor tracking on) or
// a new document. The cursor's other commands do nothing on the alert. The
// alert stays in the Notifications menu (VO-N) until it is closed, from
// VoiceOver or by the page (Notification.close), not for a banner's five
// seconds. NVDA's toast is unchanged.

// voAlertAction is one of an alert's actions in VoiceOver's Actions menu:
// what it does and its name.
type voAlertAction struct {
	act  voAction
	name string
}

// The alert's actions (alertWords.actions).
const (
	voAlertClose   voAction = "alertClose"
	voAlertOptions voAction = "alertOptions"
)

// voAlert is a notification alert on the screen: the page's id for it, what
// VoiceOver says of it in its cursor (alertItems), and the frame that showed
// it, for its close event (nil for none).
type voAlert struct {
	id    string
	items []string
	frame playwright.Frame
	// told is set once an action's result has said the cursor moved to it.
	told bool
}

// voOnAlert reports whether VoiceOver's cursor is on a notification alert.
func voOnAlert(a *announcer) bool {
	return a.vo != nil && a.vo.alertAt != nil
}

// voLeaveAlert takes VoiceOver's cursor off the notification alert it is on,
// back into the page where it was (the alert stays shown).
func voLeaveAlert(a *announcer) {
	if a.vo != nil {
		a.vo.alertAt = nil
	}
}

// voShowAlert shows notification n, which requires interaction, as an alert
// from frame (nil for none), with a's lock held: VoiceOver's cursor moves to
// it, its Notifications menu lists it until it is closed, and its actions
// are the hint waiting for VoiceOver's pause (which the caller sets once it
// has spoken, as speaking drops it). It returns what VoiceOver says
// (alertSpeech). What the page queued before (the click that showed it) is
// heard first, so that its focus change doesn't take the cursor back.
func voShowAlert(a *announcer, n toastNote, frame playwright.Frame) []string {
	processLocked(a)
	if a.vo == nil {
		a.vo = newVOState(a)
	}
	id := n.ID
	if id == "" {
		id = fmt.Sprintf("alert-%d", time.Now().UnixNano())
	}
	voDropAlert(a, id) // the same id again replaces it
	al := &voAlert{id: id, items: alertItems(n.Title, n.Body, n.Origin), frame: frame}
	a.vo.alerts = append(a.vo.alerts, al)
	voShownBanners(a, time.Now()) // the banners gone are forgotten
	a.vo.banners = append(a.vo.banners, voBanner{text: strings.Join(al.items, bannerWords.menu), alert: id})
	voRecordHistory(a, strings.Join(al.items, bannerWords.menu)) // the braille display's announcement history (vobraille.go)
	a.vo.alertAt = al
	return alertSpeech(n.Title, n.Body, n.Origin)
}

// voAlertHint is the alert's hint after VoiceOver's pause: the actions it
// has; nil with hints or instructions off.
func voAlertHint(a *announcer) []string {
	if a.hintsOff || a.instructionsOff {
		return nil
	}
	return append([]string{alertWords.actionsHint}, voAlertActionNames()...)
}

// voAlertActionNames are the alert's actions' names, in order.
func voAlertActionNames() []string {
	var names []string
	for _, act := range alertWords.actions {
		names = append(names, act.name)
	}
	return names
}

// voDropAlert takes the alert with id away, with a's lock held: out of the
// Notifications menu and VoiceOver's cursor, which goes back into the page.
// It returns the alert, nil when none had id.
func voDropAlert(a *announcer, id string) *voAlert {
	if a.vo == nil || id == "" {
		return nil
	}
	i := slices.IndexFunc(a.vo.alerts, func(al *voAlert) bool { return al.id == id })
	if i < 0 {
		return nil
	}
	al := a.vo.alerts[i]
	a.vo.alerts = slices.Delete(a.vo.alerts, i, i+1)
	a.vo.banners = slices.DeleteFunc(a.vo.banners, func(b voBanner) bool { return b.alert == id })
	if a.vo.alertAt == al {
		a.vo.alertAt = nil
	}
	return al
}

// voAlertNavKey reports whether VO key k (Fn with an arrow already the key
// it stands for) is a navigation command, which takes the cursor off the
// alert back into the page.
func voAlertNavKey(k key) bool {
	if k.ctrl || k.alt || k.nvda {
		return false
	}
	switch voGestureID(k) {
	case "vo+fn+shift+f4", "vo+fn+cmd+f4", "vo+fn+shift+f5", "vo+fn+cmd+f5":
		return true
	}
	if k.fn {
		return false
	}
	switch k.base {
	case "ArrowUp", "ArrowDown", "ArrowLeft", "ArrowRight", "Home", "End", "PageUp", "PageDown":
		return !((k.cmd || k.meta) && k.shift) // VO-Command-Shift-arrows are the speech rotor's
	}
	return false
}

// voAlertHelp is what a result says of the keys on the alert.
const voAlertHelp = "VO+Command+Space opens its Actions menu (Close closes it), VO+Fn+F3 describes it, and a VoiceOver navigation key (VO+arrows, VO+Shift+Fn+F4) takes the cursor back into the page, where it was."

// voAlertKey handles VO key k with VoiceOver's cursor on a notification
// alert (voOnAlert), with a's lock held, its repeats counted (voKeyCommand).
func voAlertKey(a *announcer, k key) (bool, *string, error) {
	handled := func(s string) (bool, *string, error) { return true, &s, nil }
	al := a.vo.alertAt
	if voAlertNavKey(k) {
		voLeaveAlert(a)
		ok, msg, err := voKeyRun(a, k)
		if err == nil && msg != nil {
			s := "VoiceOver's cursor left the notification alert for the page, where it was. " + *msg
			msg = &s
		}
		return ok, msg, err
	}
	none := !k.shift && !k.ctrl && !k.alt && !k.meta && !k.cmd && !k.fn && !k.nvda
	cmdOnly := (k.cmd || k.meta) && !k.shift && !k.ctrl && !k.alt && !k.fn && !k.nvda
	shiftOnly := k.shift && !k.ctrl && !k.alt && !k.meta && !k.cmd && !k.fn && !k.nvda
	switch id := voGestureID(k); {
	case cmdOnly && k.base == "Space":
		var items []voItem
		var acts []voAction
		for _, act := range alertWords.actions {
			items = append(items, voItem{node: -1, text: act.name})
			acts = append(acts, act.act)
		}
		m := &voMenu{url: a.page.URL(), lists: []voList{{name: voWords["actions"], items: items}}, actions: acts, alert: al}
		a.vo.menu = m
		voFilter(m)
		sayVO(a, m.lists[0].name, voSelected(m))
		return handled(fmt.Sprintf("VoiceOver opened its Actions menu for the notification alert (%s: %s): ArrowUp / ArrowDown move through it, Return performs the action, Escape closes. Keys go to it, not the page.", voCount(m), strings.Join(voAlertActionNames(), ", ")))
	case id == "vo+fn+f3" || id == "vo+fn+f4":
		sayVO(a, al.items...)
		return handled("VoiceOver described the notification alert in its cursor; nothing changed, and the key didn't reach the page or NVDA.")
	case shiftOnly && strings.EqualFold(k.base, "n"):
		h := append([]string{alertWords.actionsHint}, voAlertActionNames()...)
		sayVOOwn(a, h...)
		return handled("VoiceOver read the notification alert's hint, its actions; the key reached neither NVDA nor the page.")
	case none && k.base == "Space":
		return handled("Pressing the notification alert (clicking it, which would fire the page's click event and bring Chrome forward) isn't simulated: nothing happened. " + voAlertHelp + " " + voHandled)
	}
	return handled("VoiceOver's cursor is on a notification alert, outside the page: that command isn't simulated there, so the key did nothing, and it reached neither NVDA nor the page. " + voAlertHelp)
}

// voAlertPerform does action act of the Actions menu (its name what, closed
// now) on alert al, with a's lock held: Close takes it away, VoiceOver's
// cursor going back into the page, and fires the page's close event once
// VoiceOver lets go of the key (voState.then); Options isn't simulated.
func voAlertPerform(a *announcer, al *voAlert, act voAction, what string) string {
	if act != voAlertClose {
		return what + " closed. The notification's Options menu (macOS's) isn't simulated: nothing happened, and VoiceOver's cursor is still on the notification alert."
	}
	if voDropAlert(a, al.id) == nil {
		return what + " closed. The notification alert had already gone: nothing happened."
	}
	msg := what + " closed and VoiceOver closed the notification alert: macOS took it away, and VoiceOver's cursor went back into the page, where it was."
	if al.frame == nil {
		return msg
	}
	frame, id := al.frame, al.id
	a.vo.then = func(*Browser) (string, error) {
		v, err := frame.Evaluate(`(id) => { const f = window[Symbol.for('aclio.closeNotification')]; return typeof f === 'function' && f(id); }`, id)
		if fired, _ := v.(bool); err == nil && fired {
			return "The page's Notification got its close event.", nil
		}
		return "The page that showed it has no Notification object for it any more (its document went away, or it came from a service worker's registration): no close event fired.", nil
	}
	return msg
}

// voAlertOpened is what the action reports of a notification alert that
// came during it and took VoiceOver's cursor, once (nil for none): the agent
// needs to know VoiceOver's keys act on the alert.
func voAlertOpened(b *Browser) *string {
	a := b.announcer
	if a == nil {
		return nil
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.vo == nil || a.vo.alertAt == nil || a.vo.alertAt.told {
		return nil
	}
	a.vo.alertAt.told = true
	msg := "VoiceOver's cursor moved to the notification alert (" + strings.Join(a.vo.alertAt.items, ", ") + "), outside the page: " + voAlertHelp
	return &msg
}
