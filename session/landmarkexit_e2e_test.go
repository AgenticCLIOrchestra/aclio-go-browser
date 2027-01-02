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

// NVDA's test_i13307 (chromeTests.py): Tab into a landmark or region says
// its label, from aria-label or aria-labelledby, even where arrowing in
// leaves an aria-labelledby's out (speech.py getControlFieldSpeech, "#13307:
// report the label for landmarks and regions", focus and quick navigation
// only).
func TestE2ENVDAChrome_i13307(t *testing.T) {
	e2e(t)
	b := openNVDAChrome(t, `
<p>navigation landmark with aria-label</p>
<nav aria-label="label">
	<button>inner element</button>
</nav>
<p>Navigation landmark with aria-labelledby</p>
<nav aria-labelledby="innerHeading1">
	<h1 id="innerHeading1">labelled by</h1>
	<button>inner element</button>
</nav>
<p>Region with aria-label</p>
<section aria-label="label">
	<button>inner element</button>
</section>
<p>Region with aria-labelledby</p>
<section aria-labelledby="innerHeading2">
	<h1 id="innerHeading2">labelled by</h1>
	<button>inner element</button>
</section>`, nil)
	runNVDAChrome(t, b, "i13307", []nvdaChromeStep{
		{"Tab", "label  navigation landmark  inner element  button"},
		{"Tab", "labelled by  navigation landmark  inner element  button"},
		{"Tab", "label  region  inner element  button"},
		{"Tab", "labelled by  region  inner element  button"},
	})
}
