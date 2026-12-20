package session

import (
	"reflect"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
)

// A graphic with alt text inside a link with text is a field of its own in
// NVDA's buffer: its alt is read with its role "graphic" (after it on Tab
// and K, before it by line), and the link's name, taken from its contents,
// isn't said on top. A link holding only an image reads its name.
func TestE2EGraphicInLink(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/graphiclink")
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse))
	browseStep(t, b, press("Control+Home"))
	for _, want := range [][]string{
		{"same page", "link", "graphic", "Quarterly report", "Quarterly report"},
		{"same page", "link", "Annual report"},
		// Inline markup inside the text adds no space.
		{"same page", "link", "graphic", "Chart", "Save file"},
		// A combo box has no children in the buffer: no graphic.
		{"combo box", "collapsed", "opens list", "UK flag United Kingdom", "United Kingdom"},
	} {
		if nvda, _, _ := browseStep(t, b, press("ArrowDown")); !reflect.DeepEqual(nvda, want) {
			t.Errorf("ArrowDown: NVDA %q, want %q", nvda, want)
		}
	}
	both := []string{"Quarterly report", "graphic", "Quarterly report", "same page", "link"}
	browseStep(t, b, press("Control+Home"))
	if nvda, _, _ := browseStep(t, b, press("k")); !reflect.DeepEqual(nvda, both) {
		t.Errorf("k: NVDA %q, want %q", nvda, both)
	}
	if nvda, _, _ := browseStep(t, b, press("k")); !reflect.DeepEqual(nvda, []string{"Annual report", "same page", "link"}) {
		t.Errorf("k, image only: NVDA %q", nvda)
	}
	if nvda, _, _ := browseStep(t, b, press("k")); !reflect.DeepEqual(nvda, []string{"Chart", "graphic", "Save file", "same page", "link"}) {
		t.Errorf("k, inline markup: NVDA %q", nvda)
	}
	browseStep(t, b, press("Control+Home"))
	if nvda, _, _ := browseStep(t, b, press("Tab")); !reflect.DeepEqual(nvda, both) {
		t.Errorf("Tab: NVDA %q, want %q", nvda, both)
	}
}

// Find reads a link holding a graphic from the match on, as it reads any
// link (the pieces of the graphic are cut with the text).
func TestE2EGraphicInLinkFind(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/graphiclink")
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"))
	browseStep(t, b, press("NVDA+Control+F"), typeKeys("file"))
	nvda, _, _ := browseStep(t, b, press("Enter"))
	if !reflect.DeepEqual(nvda, []string{"same page", "link", "file"}) {
		t.Errorf("Find: NVDA %q", nvda)
	}
}
