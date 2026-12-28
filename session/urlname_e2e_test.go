package session

import (
	"reflect"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
)

// A link with no name and no text, and an unlabelled graphic that is
// interactive (in a link, or focusable), are named from a URL, as NVDA's
// buffer does (getNameForURL): the file name without its extension, a
// directory's name, a mailto: address. Only when Chrome gives no name: the
// two images (broken, so Chrome's 16x16 icon box or more) qualify for
// Chrome's image annotation (voimage.go), the first eligible, its name
// Chrome's prompt (and its link's), the second silently eligible, no name,
// so named from its src; both "Unlabeled graphic" (Chrome on Windows' role
// description), the link still a link.
func TestE2EUnlabelledLinks(t *testing.T) {
	e2e(t)
	const prompt = "To get missing image descriptions, open the context menu."
	b := openAnnouncing(t, liveServer(t), "/unlabelled")
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse))
	if nvda, _, _ := browseStep(t, b, press("Control+Home")); !reflect.DeepEqual(nvda, []string{"link", "annual-report"}) {
		t.Errorf("empty link: NVDA %q", nvda)
	}
	for _, want := range [][]string{
		{"link", "Unlabeled graphic", prompt}, // an image without alt in a link, eligible: Chrome's prompt, not the link's address
		{"Unlabeled graphic", "team-photo"},   // a focusable image without alt, silently eligible: its src
		{"link", "ann at example dot com"},    // mailto:, read with its symbols
		{"link", "Read"},                      // a link with text keeps it
	} {
		if nvda, _, _ := browseStep(t, b, press("ArrowDown")); !reflect.DeepEqual(nvda, want) {
			t.Errorf("ArrowDown: NVDA %q, want %q", nvda, want)
		}
	}
	browseStep(t, b, press("Control+Home"))
	if nvda, _, _ := browseStep(t, b, press("k")); !reflect.DeepEqual(nvda, []string{prompt, "Unlabeled graphic", "link"}) {
		t.Errorf("k: NVDA %q", nvda)
	}
}
