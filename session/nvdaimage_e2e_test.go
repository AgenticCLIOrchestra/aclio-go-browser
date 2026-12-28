package session

import (
	"reflect"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// NVDA hears Chrome's unlabeled-image annotation as Chrome on Windows gives
// it (voimage.go): the first unlabeled image of 16x16 or more, focusable
// here, is eligible, Chrome's prompt its name, and its role text is the
// IA2 roledescription "Unlabeled graphic" (not lowercased), on focus,
// NVDA+Tab, object navigation, by line and with G. The image in a link
// after it is silently eligible: no name, so named from the link's URL as
// before, but "Unlabeled graphic" all the same, the link still a link; so
// is a button's trivially named image ("x"), which the button reads as NVDA
// with Chrome does. Chrome's language words both: Windows' German role.
func TestE2ENVDAUnlabeledImage(t *testing.T) {
	e2e(t)
	const prompt = "To get missing image descriptions, open the context menu."
	const unlabeled = "Unlabeled graphic"
	srv := pageServer(t, `<!doctype html><title>Team</title>
<h1>Team</h1>
<p><img src="/team.png" width="40" height="40" tabindex="0"></p>
<p><a href="/docs/"><img src="/arrow.png" width="20" height="20"></a></p>
<p><button><img src="/x.png" width="20" height="20" alt="x"></button></p>
<p>End</p>`)
	b := openAnnouncing(t, srv, "/")
	for _, c := range []struct {
		do   action.Action
		want []string
	}{
		{press("Tab"), []string{prompt, unlabeled}},
		{press("NVDA+Tab"), []string{prompt, unlabeled, "focused", "read only"}},
		{press("NVDA+Numpad5"), []string{prompt, unlabeled, "focused", "read only"}},
		{press("Tab"), []string{"link"}},
		{press("Tab"), []string{"x", "button"}},
		{nvdaMode(action.NVDAModeBrowse), []string{"(sound: browse mode)"}},
		{press("Control+Home"), []string{"heading", "level 1", "Team"}},
		{press("ArrowDown"), []string{unlabeled, prompt}},
		{press("ArrowDown"), []string{"link", unlabeled, "docs"}},
		{press("ArrowDown"), []string{"button", unlabeled, "x"}},
		{press("Control+Home"), []string{"heading", "level 1", "Team"}},
		{press("g"), []string{prompt, unlabeled}},
		{press("NVDA+Numpad5"), []string{prompt, unlabeled, "read only"}},
		{press("k"), []string{"docs", unlabeled, "link"}},
		{press("Shift+g"), []string{prompt, unlabeled}},
	} {
		if nvda, _, results := browseStep(t, b, c.do); !reflect.DeepEqual(nvda, c.want) {
			t.Errorf("%v %+v: NVDA %q, want %q (%q)", c.do.Type, c.do.Data, nvda, c.want, results)
		}
	}
	de := openAnnouncingIn(t, srv, "/", preset.LanguageDe)
	want := []string{preset.VoiceOverImageNameIn(preset.LanguageDe, "", preset.VoiceOverImageEligible), "Grafik ohne Label"}
	if nvda, _, _ := browseStep(t, de, press("Tab")); !reflect.DeepEqual(nvda, want) {
		t.Errorf("German: NVDA %q, want %q", nvda, want)
	}
}
