package session

import (
	"reflect"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
)

// A link with no name and no text, and an unlabelled graphic that is
// interactive (in a link, or focusable), are named from a URL, as NVDA's
// buffer does (getNameForURL): the file name without its extension, a
// directory's name, a mailto: address.
func TestE2EUnlabelledLinks(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/unlabelled")
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse))
	if nvda, _, _ := browseStep(t, b, press("Control+Home")); !reflect.DeepEqual(nvda, []string{"link", "annual-report"}) {
		t.Errorf("empty link: NVDA %q", nvda)
	}
	for _, want := range [][]string{
		{"link", "docs"},                   // an image without alt in a link: the link's address
		{"graphic", "team-photo"},          // a focusable image without alt: its src
		{"link", "ann at example dot com"}, // mailto:, read with its symbols
		{"link", "Read"},                   // a link with text keeps it
	} {
		if nvda, _, _ := browseStep(t, b, press("ArrowDown")); !reflect.DeepEqual(nvda, want) {
			t.Errorf("ArrowDown: NVDA %q, want %q", nvda, want)
		}
	}
	browseStep(t, b, press("Control+Home"))
	if nvda, _, _ := browseStep(t, b, press("k")); !reflect.DeepEqual(nvda, []string{"docs", "link"}) {
		t.Errorf("k: NVDA %q", nvda)
	}
}
