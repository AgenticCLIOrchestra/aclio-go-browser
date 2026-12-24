package session

import (
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// A VoiceOver activity tied to the test server's origin: its punctuation
// level (All) is VoiceOver's on that site's pages, the session's own (Some)
// elsewhere. VO+X opens the Activity Chooser (the default and the
// activities), choosing one uses it until the page changes, and VO+X+X
// switches to the previous activity. Going onto the site names the activity
// (but at Low speech verbosity); leaving it says nothing more. The activity
// keeps its own hot spots: one set under it isn't in the Hot Spot Chooser
// while it isn't in force, and is back when it is again. Its "When an item
// has more content" (Do Nothing) leaves a button's description out of
// VoiceOver's speech on the site alone. NVDA hears none of it.
func TestE2EVoiceOverActivities(t *testing.T) {
	e2e(t)
	const page = `<!doctype html><title>Inbox</title>
<p>Mail me at a+b@x.com</p>`
	site, other := pageServer(t, page), pageServer(t, page)
	b := openAnnouncing(t, other, "/")
	hotSpots := true
	SetVoiceOverActivities(b, []preset.VoiceOverActivity{{Name: "Mail", Websites: []string{site.URL}, Punctuation: preset.VoiceOverPunctuationAll,
		StatusChanges: preset.VoiceOverStatusDoNothing, MoreContent: preset.VoiceOverMoreContentDoNothing, HotSpots: &hotSpots,
		ControlVerbosity: map[string]preset.VoiceOverControlSetting{preset.VoiceOverControlCheckbox: {Verbosity: preset.VoiceOverControlCustom,
			Order: []preset.VoiceOverSpeechPart{preset.VoiceOverPartStatus, preset.VoiceOverPartName}}}}})
	const some, all = "Mail me at a plus b at x.com", "Mail me at a plus b at x period com"
	line := func(what, want, activity string) {
		t.Helper()
		browseStep(t, b, press("VO+Home"))
		if nvda, vo, _ := browseStep(t, b, press("VO+L")); len(nvda) != 0 || !reflect.DeepEqual(vo, []string{want}) {
			t.Errorf("%s: VO+L NVDA %q, VoiceOver %q, want %q", what, nvda, vo, want)
		}
		if got := VoiceOverActivity(b); got != activity {
			t.Errorf("%s: activity %q, want %q", what, got, activity)
		}
	}
	step := func(key string, want []string, result string) {
		t.Helper()
		nvda, vo, results := browseStep(t, b, press(key))
		if len(nvda) != 0 || (len(vo) != 0 || len(want) != 0) && !reflect.DeepEqual(vo, want) || len(results) != 1 || !strings.Contains(results[0], result) {
			t.Errorf("%s: NVDA %q, VoiceOver %q, results %q; want VoiceOver %q, %q", key, nvda, vo, results, want, result)
		}
	}
	line("another site", some, "")
	// Entering the activity's site: its punctuation level, and VoiceOver
	// "identifies the activity" by its name before the page's title and
	// "web content" (the order is low confidence); NVDA says what it says
	// on any page load.
	load := func(what, url string, want []string, activity string) []string {
		t.Helper()
		nvda, vo, _ := browseStep(t, b, goTo(url))
		if !reflect.DeepEqual(vo, want) {
			t.Errorf("%s: VoiceOver %q, want %q", what, vo, want)
		}
		if got := VoiceOverActivity(b); got != activity {
			t.Errorf("%s: activity %q, want %q", what, got, activity)
		}
		return nvda
	}
	load("onto the activity's site", site.URL+"/", []string{"Mail", "Inbox", "web content"}, "Mail")
	line("the activity's site", all, "Mail")
	// The Activity Chooser, on the activity in force; Enter on Default
	// uses VoiceOver's own settings on this page.
	step("VO+X", []string{"Activity Chooser", "Mail"}, "opened its Activity Chooser (2 items")
	step("ArrowUp", []string{"Default"}, "selected item 1 of 2")
	step("Enter", []string{"Default"}, "VoiceOver's own settings (\"Default\", chosen) are in force until the page changes")
	line("Default chosen", some, "")
	// VO-X-X written as one key: back to the previous activity.
	step("VO+X+X", []string{"Mail"}, `the activity "Mail" (the previous one; it sets Punctuation, ControlVerbosity, StatusChanges, MoreContent, HotSpots) is in force`)
	line("VO+X+X", all, "Mail")
	// X again with the chooser open: the previous activity, Default.
	step("VO+X", []string{"Activity Chooser", "Mail"}, "Activity Chooser")
	step("VO+X", []string{"Default"}, "switched to the previous activity")
	line("VO+X, VO+X", some, "")
	// Escape, then VO+X: the chooser opens again, not a switch.
	step("VO+X", []string{"Activity Chooser", "Default"}, "Activity Chooser")
	step("Escape", nil, "Activity Chooser closed")
	step("VO+X", []string{"Activity Chooser", "Default"}, "Activity Chooser")
	step("Escape", nil, "Activity Chooser closed")
	// A choice lasts until the page changes: a reload uses the site's
	// activity again, naming it, and leaving the site the session's own
	// settings, saying nothing more than the page.
	load("reloaded", site.URL+"/", []string{"Mail", "Inbox", "web content"}, "Mail")
	line("reloaded", all, "Mail")
	nvdaOff := load("left the site", other.URL+"/", []string{"Inbox", "web content"}, "")
	line("left the site", some, "")
	// At Low speech verbosity VoiceOver doesn't name it ("if verbosity is
	// set to Medium or High"); at Medium it does.
	SetVoiceOverSpeechVerbosity(b, preset.VoiceOverSpeechVerbosityLow)
	nvdaLow := load("onto the site at Low", site.URL+"/", []string{"Inbox", "web content"}, "Mail")
	load("left the site at Low", other.URL+"/", []string{"Inbox", "web content"}, "")
	SetVoiceOverSpeechVerbosity(b, preset.VoiceOverSpeechVerbosityMedium)
	nvdaMedium := load("onto the site at Medium", site.URL+"/", []string{"Mail", "Inbox", "web content"}, "Mail")
	// NVDA, whose configuration profiles are separate, says the same on
	// and off the site.
	if !reflect.DeepEqual(nvdaMedium, nvdaOff) || !reflect.DeepEqual(nvdaLow, nvdaOff) || len(nvdaOff) == 0 {
		t.Errorf("NVDA on the site %q, at Low %q, off it %q; want the same", nvdaMedium, nvdaLow, nvdaOff)
	}
	// Hot spots: one set under Mail is Mail's alone. VoiceOver's own
	// settings (Default, chosen) don't list it, and their own hot spot
	// there isn't Mail's; Mail back in force (VO+X+X) lists its own again.
	// Mail's watched hot spot is said while Mail is in force alone.
	do(t, b, js(`document.body.insertAdjacentHTML('afterbegin', '<p id="n">Idle</p>')`))
	TakeAnnouncements(b)
	chooser := func(what string, want []string, result string) {
		t.Helper()
		nvda, vo, results := browseStep(t, b, press("VO+Shift+X"))
		if len(nvda) != 0 || len(vo) < len(want) || !reflect.DeepEqual(vo[:len(want)], want) || len(results) != 1 || !strings.Contains(results[0], result) {
			t.Errorf("%s: VO+Shift+X NVDA %q, VoiceOver %q, results %q; want VoiceOver %q…, %q", what, nvda, vo, results, want, result)
		}
		if result != "no hot spots" {
			step("Escape", nil, "Hot Spot Chooser closed")
		}
	}
	change := func(what, text string, want []string) {
		t.Helper()
		_, vo, _ := browseStep(t, b, js(`document.getElementById('n').textContent = '`+text+`'`))
		if v, _ := heardBoth(t, b, "", 300*time.Millisecond); len(v) > 0 {
			vo = append(vo, v...)
		}
		if !sameSpeech(vo, want) {
			t.Errorf("%s: VoiceOver %q; want %q", what, vo, want)
		}
	}
	chooser("Mail, none set", []string{voSoundNotFound}, "no hot spots")
	browseStep(t, b, press("VO+Home"))
	step("VO+Shift+1", []string{"Hot spot 1 set"}, "set hot spot 1")
	step("VO+Command+Shift+1", []string{"Watching hot spot 1"}, "watching hot spot 1")
	browseStep(t, b, press("VO+Shift+End")) // off the watched item
	change("Mail's watched hot spot", "Busy", []string{"Busy"})
	chooser("Mail, hot spot 1 set", []string{"Hot Spot Chooser"}, "1 item")
	step("VO+X", []string{"Activity Chooser", "Mail"}, "Activity Chooser")
	step("ArrowUp", []string{"Default"}, "selected item 1 of 2")
	step("Enter", []string{"Default"}, "in force until the page changes")
	change("Mail's watched hot spot under Default", "Done", nil)
	chooser("Default", []string{voSoundNotFound}, "no hot spots")
	browseStep(t, b, press("VO+Home"))
	step("VO+1", []string{voSoundNotFound}, "no hot spot 1")
	step("VO+Shift+2", []string{"Hot spot 2 set"}, "set hot spot 2")
	browseStep(t, b, press("VO+Shift+End"))
	step("VO+X+X", []string{"Mail"}, `the activity "Mail" (the previous one`)
	change("Mail's watched hot spot, Mail back", "Idle", []string{"Idle"})
	chooser("Mail again", []string{"Hot Spot Chooser"}, "1 item")
	step("VO+2", []string{voSoundNotFound}, "no hot spot 2")
	step("VO+X+X", []string{"Default"}, "VoiceOver's own settings")
	chooser("Default again", []string{"Hot Spot Chooser"}, "1 item")
	step("VO+1", []string{voSoundNotFound}, "no hot spot 1")
	// Default's hot spot 2 is on the item Mail watches: watching it and
	// stopping under Default has the page stop watching the item, and Mail
	// back in force has it watched again.
	step("VO+Command+Shift+2", []string{"Watching hot spot 2"}, "watching hot spot 2")
	step("VO+Command+Shift+2", []string{"Stopped watching hot spot 2"}, "stopped watching hot spot 2")
	change("no watched hot spot under Default", "Busy", nil)
	step("VO+X+X", []string{"Mail"}, `the activity "Mail" (the previous one`)
	change("Mail's watched hot spot after Default's unwatch", "Idle", []string{"Idle"})
	// Each tab's page keeps its own marks: Default chosen here unmarks the
	// item in this tab; Mail comes into force in a second tab on the site,
	// and back in this one (Mail in force, no switch) its watch is marked
	// again.
	step("VO+X", []string{"Activity Chooser", "Mail"}, "Activity Chooser")
	step("ArrowUp", []string{"Default"}, "selected item 1 of 2")
	step("Enter", []string{"Default"}, "in force until the page changes")
	browseStep(t, b, action.Action{Type: action.TypeTabOpen, Data: action.TabOpen{}}, goTo(site.URL+"/b"))
	if got := VoiceOverActivity(b); got != "Mail" {
		t.Errorf("second tab: activity %q, want Mail", got)
	}
	browseStep(t, b, press("Control+1"))
	if got := VoiceOverActivity(b); got != "Mail" {
		t.Errorf("back in the first tab: activity %q, want Mail", got)
	}
	change("Mail's watched hot spot back in the first tab", "Done", []string{"Done"})
	// Mail's "When an item has more content" (Do Nothing): on its site a
	// button's aria-description isn't said with it, off the site it is (the
	// session's Speak Custom Content). NVDA says it on and off the site.
	moreContent := func(what string, want []string) []string {
		t.Helper()
		do(t, b, js(`document.body.insertAdjacentHTML('beforeend', '<button id="mc" aria-description="Saves a draft">Save</button>')`))
		TakeAnnouncements(b)
		nvda, vo, _ := browseStep(t, b, js(`document.getElementById('mc').focus()`))
		if len(vo) < len(want) || !reflect.DeepEqual(vo[:len(want)], want) || slices.Contains(vo[len(want):], "Saves a draft") {
			t.Errorf("%s: VoiceOver %q, want it to start with %q", what, vo, want)
		}
		return nvda
	}
	nvdaOn := moreContent("more content on the site", []string{"Save", "button"})
	browseStep(t, b, goTo(other.URL+"/"))
	nvdaOffSite := moreContent("more content off the site", []string{"Save", "button", "Saves a draft"})
	if !reflect.DeepEqual(nvdaOn, nvdaOffSite) || !slices.Contains(nvdaOn, "Saves a draft") {
		t.Errorf("more content: NVDA on the site %q, off it %q; want the same, with the description", nvdaOn, nvdaOffSite)
	}
}

// An activity's Verbosity > Announcements and per-control verbosity apply on
// its site alone: there "When status text changes under VoiceOver cursor"
// is Do Nothing and a checkbox says its status before its name, no role
// word (Custom); leaving the site gives back the session's Speak Text and
// VoiceOver's own order. NVDA hears the same on and off the site.
func TestE2EVoiceOverActivitiesAnnouncements(t *testing.T) {
	e2e(t)
	const page = `<!doctype html><title>Inbox</title><p>Mail</p>`
	site, other := pageServer(t, page), pageServer(t, page)
	b := openAnnouncing(t, other, "/")
	SetVoiceOverHints(b, false)
	SetVoiceOverActivities(b, []preset.VoiceOverActivity{{Name: "Mail", Websites: []string{site.URL},
		StatusChanges: preset.VoiceOverStatusDoNothing,
		ControlVerbosity: map[string]preset.VoiceOverControlSetting{preset.VoiceOverControlCheckbox: {Verbosity: preset.VoiceOverControlCustom,
			Order: []preset.VoiceOverSpeechPart{preset.VoiceOverPartStatus, preset.VoiceOverPartName}}}}})
	// visit loads url, adds a button, a checked checkbox and a status that
	// isn't live (its changes are the setting's alone), changes the status
	// with the VoiceOver cursor on it, then focuses the checkbox: what each
	// reader said of the status and of the checkbox.
	visit := func(url, activity string) (voStatus, nvdaStatus, voBox, nvdaBox []string) {
		t.Helper()
		browseStep(t, b, goTo(url))
		if got := VoiceOverActivity(b); got != activity {
			t.Errorf("%s: activity %q, want %q", url, got, activity)
		}
		do(t, b, js(`document.body.insertAdjacentHTML('beforeend', '<button id="go">Go</button><input type="checkbox" id="agree" aria-label="Agree" checked><div role="status" id="s" aria-live="off">Idle</div>')`))
		TakeAnnouncements(b)
		browseStep(t, b, press("VO+Shift+End")) // the status
		nvdaStatus, voStatus, _ = browseStep(t, b, js(`document.getElementById('s').textContent = 'Saved'`))
		if v, n := heardBoth(t, b, "", 300*time.Millisecond); len(v)+len(n) > 0 {
			voStatus, nvdaStatus = append(voStatus, v...), append(nvdaStatus, n...)
		}
		for _, sel := range []string{"#go", "#agree"} {
			if err := b.active.Focus(sel); err != nil {
				t.Fatal(err)
			}
			nvdaBox, voBox, _ = browseStep(t, b)
		}
		return voStatus, nvdaStatus, voBox, nvdaBox
	}
	starts := func(said, want []string) bool {
		return len(said) >= len(want) && reflect.DeepEqual(said[:len(want)], want)
	}

	voStatus, nvdaStatusOff, voBox, nvdaBoxOff := visit(other.URL+"/", "")
	if !reflect.DeepEqual(voStatus, []string{"Saved"}) {
		t.Errorf("off the site: status VoiceOver %q, want \"Saved\" (Speak Text)", voStatus)
	}
	if want := []string{"Agree", "checked", "checkbox"}; !starts(voBox, want) {
		t.Errorf("off the site: checkbox VoiceOver %q, want it to start %q", voBox, want)
	}
	voStatus, nvdaStatus, voBox, nvdaBox := visit(site.URL+"/", "Mail")
	if len(voStatus) != 0 {
		t.Errorf("on the site: status VoiceOver %q, want nothing (Do Nothing)", voStatus)
	}
	if want := []string{"checked", "Agree"}; !starts(voBox, want) || slices.Contains(voBox, "checkbox") {
		t.Errorf("on the site: checkbox VoiceOver %q, want it to start %q, without \"checkbox\"", voBox, want)
	}
	if !reflect.DeepEqual(nvdaStatus, nvdaStatusOff) || !reflect.DeepEqual(nvdaBox, nvdaBoxOff) || len(nvdaBoxOff) == 0 {
		t.Errorf("NVDA on the site: status %q, checkbox %q; off it %q, %q; want the same", nvdaStatus, nvdaBox, nvdaStatusOff, nvdaBoxOff)
	}
	// Leaving the site again: the session's Speak Text and order are back.
	voStatus, _, voBox, _ = visit(other.URL+"/", "")
	if !reflect.DeepEqual(voStatus, []string{"Saved"}) || !starts(voBox, []string{"Agree", "checked", "checkbox"}) {
		t.Errorf("left the site: status VoiceOver %q, checkbox %q; want Speak Text and VoiceOver's own order", voStatus, voBox)
	}
}
