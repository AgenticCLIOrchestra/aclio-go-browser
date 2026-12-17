package session

import (
	"reflect"
	"slices"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
)

// A button or link whose only text is an icon font's glyph (a private use
// character, not useful content to NVDA's buffer) reads its name as its
// text; so does one with real text and an aria-label (gecko_ia2 renders an
// explicit name in place of a name-is-content field's children), said once.
func TestE2EIconFontNames(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/icons")
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse))
	if nvda, _, _ := browseStep(t, b, press("Control+Home")); !reflect.DeepEqual(nvda, []string{"button", "Close"}) {
		t.Errorf("icon button: NVDA %q", nvda)
	}
	for _, want := range [][]string{
		{"link", "Home"},
		{"link", "Close dialog"},
	} {
		if nvda, _, _ := browseStep(t, b, press("ArrowDown")); !reflect.DeepEqual(nvda, want) {
			t.Errorf("ArrowDown: NVDA %q, want %q", nvda, want)
		}
	}
	if nvda, _, _ := browseStep(t, b, press("Shift+k")); !reflect.DeepEqual(nvda, []string{"Home", "link"}) {
		t.Errorf("Shift+k: NVDA %q", nvda)
	}
	browseStep(t, b, press("k"))
	if nvda, _, _ := browseStep(t, b, press("Shift+k"), press("k")); !reflect.DeepEqual(nvda, []string{"Home", "link", "Close dialog", "link"}) {
		t.Errorf("k: NVDA %q", nvda)
	}
}

// A link and a button whose aria-label differs from their text read the
// label alone in NVDA's browse mode, by quick navigation and by line, and
// in the Elements List: gecko_ia2 renders an explicit name as a
// name-is-content field's text, its children ("Read more") not in the
// buffer. A plain link reads its text as before.
func TestE2ENVDAExplicitNameIsContent(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/blank")
	do(t, b, js(`document.body.innerHTML = '<p>Start</p>'
		+ '<p><a href="#">Read more</a></p>'
		+ '<p><a href="#" aria-label="Read more about exports">Read more</a></p>'
		+ '<p><button aria-label="Close dialog">Close</button></p>'`))
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"))
	for _, c := range []struct {
		key  string
		want []string
	}{
		{"k", []string{"Read more", "same page", "link"}},
		{"k", []string{"Read more about exports", "same page", "link"}},
		{"b", []string{"Close dialog", "button"}},
		{"Control+Home", []string{"Start"}},
		{"ArrowDown", []string{"same page", "link", "Read more"}},
		{"ArrowDown", []string{"same page", "link", "Read more about exports"}},
		{"ArrowDown", []string{"button", "Close dialog"}},
	} {
		if nvda, _, _ := browseStep(t, b, press(c.key)); !reflect.DeepEqual(nvda, c.want) {
			t.Errorf("%s: NVDA %q, want %q", c.key, nvda, c.want)
		}
	}
	browseStep(t, b, press("Control+Home"))
	if nvda, _, _ := browseStep(t, b, press("NVDA+F7")); !slices.Contains(nvda, "Read more; same page") {
		t.Errorf("NVDA+F7: NVDA %q, want \"Read more; same page\"", nvda)
	}
	if nvda, _, _ := browseStep(t, b, press("ArrowDown")); !slices.Contains(nvda, "Read more about exports; same page") {
		t.Errorf("Elements List ArrowDown: NVDA %q, want \"Read more about exports; same page\"", nvda)
	}
}
