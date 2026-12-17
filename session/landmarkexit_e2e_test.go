package session

import (
	"reflect"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
)

// D from one landmark to the next says nothing about the one left, a named
// region included: getTextInfoSpeech doesn't speak the exits of the fields
// the cursor left for OutputReason.QUICKNAV or FOCUS. By line, a named
// region is left with "out of region" (gecko_ia2 makes it Role.REGION, not
// Role.LANDMARK: speakExitForLine), the navigation and complementary
// landmarks silently.
func TestE2EBrowseLandmarkExits(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/blank")
	do(t, b, js(`document.body.innerHTML = '<nav aria-label="Primary"><p>Home</p></nav>'
		+ '<nav><p>Docs</p></nav>'
		+ '<section aria-label="Filters"><p>Colour</p></section>'
		+ '<aside aria-label="Related"><p>More</p></aside>'`))
	TakeAnnouncements(b)
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"))
	for _, c := range []struct {
		key  string
		want []string
	}{
		{"d", []string{"navigation landmark", "Docs"}},
		{"d", []string{"Filters", "region", "Colour"}},
		{"d", []string{"Related", "complementary landmark", "More"}},
		{"Shift+D", []string{"Filters", "region", "Colour"}},
		{"ArrowDown", []string{"out of region", "Related", "complementary landmark", "More"}},
		{"ArrowUp", []string{"Filters", "region", "Colour"}},
		{"ArrowUp", []string{"out of region", "navigation landmark", "Docs"}},
	} {
		if nvda, _, _ := browseStep(t, b, press(c.key)); !reflect.DeepEqual(nvda, c.want) {
			t.Errorf("%s: NVDA %q, want %q", c.key, nvda, c.want)
		}
	}
}
