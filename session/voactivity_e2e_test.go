package session

import (
	"reflect"
	"strings"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// A VoiceOver activity tied to the test server's origin: its punctuation
// level (All) is VoiceOver's on that site's pages, the session's own (Some)
// elsewhere. VO+X opens the Activity Chooser (the default and the
// activities), choosing one uses it until the page changes, and VO+X+X
// switches to the previous activity. NVDA hears none of it.
func TestE2EVoiceOverActivities(t *testing.T) {
	e2e(t)
	const page = `<!doctype html><title>Mail</title>
<p>Mail me at a+b@x.com</p>`
	site, other := pageServer(t, page), pageServer(t, page)
	b := openAnnouncing(t, other, "/")
	SetVoiceOverActivities(b, []preset.VoiceOverActivity{{Name: "Mail", Websites: []string{site.URL}, Punctuation: preset.VoiceOverPunctuationAll}})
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
	// Entering the activity's site: its punctuation level, said nothing.
	browseStep(t, b, goTo(site.URL+"/"))
	line("the activity's site", all, "Mail")
	// The Activity Chooser, on the activity in force; Enter on Default
	// uses VoiceOver's own settings on this page.
	step("VO+X", []string{"Activity Chooser", "Mail"}, "opened its Activity Chooser (2 items")
	step("ArrowUp", []string{"Default"}, "selected item 1 of 2")
	step("Enter", []string{"Default"}, "VoiceOver's own settings (\"Default\", chosen) are in force until the page changes")
	line("Default chosen", some, "")
	// VO-X-X written as one key: back to the previous activity.
	step("VO+X+X", []string{"Mail"}, `the activity "Mail" (the previous one; it sets Punctuation) is in force`)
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
	// activity again, and leaving the site the session's own settings.
	browseStep(t, b, goTo(site.URL+"/"))
	line("reloaded", all, "Mail")
	browseStep(t, b, goTo(other.URL+"/"))
	line("left the site", some, "")
}
