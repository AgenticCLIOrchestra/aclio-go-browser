package session

import (
	"reflect"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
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

// VoiceOver names an unlabelled image by Chromium's own rule, not NVDA's:
// the URL tail accessibilityLabel gives it (voImageURLName, "/team-photo.jpg",
// said "slash team-photo.jpg" at the default punctuation), on focus and in
// the rotor's Images list, with its role word "Unlabeled graphic" (silently
// eligible). NVDA's focus speech has no URL in it, as before.
func TestE2EUnlabelledImageVoiceOver(t *testing.T) {
	e2e(t)
	const tail, unlabeled = "slash team-photo.jpg", "Unlabeled graphic"
	b := openAnnouncing(t, liveServer(t), "/unlabelled")
	var nvda, vo, results []string
	for range 3 { // the empty link, the image link, the image
		nvda, vo, results = browseStep(t, b, press("Tab"))
	}
	if want := []string{tail, unlabeled, "You are currently on an Unlabeled graphic."}; !reflect.DeepEqual(vo, want) {
		t.Errorf("Tab to the image: VoiceOver %q, want %q (%q)", vo, want, results)
	}
	if want := []string{unlabeled}; !reflect.DeepEqual(nvda, want) {
		t.Errorf("Tab to the image: NVDA %q, want %q", nvda, want)
	}
	b = openAnnouncing(t, liveServer(t), "/unlabelled")
	SetVoiceOverWebRotor(b, []preset.VoiceOverRotorList{preset.VoiceOverRotorImages})
	// The image in a link isn't listed (as before: voInSingleLine).
	if _, vo, results := browseStep(t, b, press("VO+U")); !reflect.DeepEqual(vo, []string{"Images menu", tail + " " + unlabeled}) {
		t.Errorf("rotor's Images list: VoiceOver %q, want %q (%q)", vo, []string{"Images menu", tail + " " + unlabeled}, results)
	}
}
