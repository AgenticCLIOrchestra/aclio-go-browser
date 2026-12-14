package session

import (
	"reflect"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// The rarer quick navigation keys: N past a block of links, P to a text
// paragraph, A to inserted and deleted content, O to an embedded object,
// V / U to visited / unvisited links, M to a frame, and W, which Chrome's
// buffer can't search.
func TestE2ERareQuickNav(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/blank") // visited
	do(t, b, js(`document.body.innerHTML = '<h1>Top</h1>'
		+ '<nav><a href="/a">Alpha</a> <a href="/b">Beta</a> <a href="/c">Gamma</a></nav>'
		+ '<p>Plain words after the links and nothing more</p>'
		+ '<p>Edit <del>old</del> <ins>new</ins>.</p>'
		+ '<figure><figcaption>Chart</figcaption></figure>'
		+ '<p><a href="/blank">Visited one</a></p>'`))
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"))
	for _, c := range []struct {
		key  string
		want []string
	}{
		// Past the nav's links (close together) to the text after them.
		{"n", []string{"Plain words after the links and nothing more"}},
		// The next paragraph ending a sentence; the full stop, a piece of its
		// own after the inserted content, is "dot".
		{"p", []string{"Edit", "deleted", "old", "inserted", "new", "dot"}},
		{"a", []string{"old", "deleted"}},
		{"a", []string{"new", "inserted"}},
		// A <figcaption> is NVDA's caption (Chromium's IA2_ROLE_CAPTION), a
		// container with reportFigures.
		{"o", []string{"figure", "caption", "Chart"}},
		{"v", []string{"out of caption", "out of figure", "Visited one", "visited", "same page", "link"}},
		{"u", []string{"no next unvisited link"}},
		{"Shift+U", []string{"navigation landmark", "Gamma", "link"}},
		{"m", []string{"no next frame"}},
		{"w", []string{"Not supported in this document"}},
		{"Shift+P", []string{"no previous text paragraph"}},
		{"Shift+N", []string{"no more text before a block of links"}},
	} {
		if nvda, _, _ := browseStep(t, b, press(c.key)); !reflect.DeepEqual(nvda, c.want) {
			t.Errorf("%s: NVDA %q, want %q", c.key, nvda, c.want)
		}
	}

	// With reportRevisions off, A still finds inserted and deleted content
	// (the annotation quick nav type is by role), which is layout: its text
	// alone.
	s := preset.NVDADefaults()
	s.ReportRevisions = false
	SetNVDASettings(b, &s)
	browseStep(t, b, press("Control+Home"))
	for _, want := range [][]string{{"old"}, {"new"}, {"no next annotation"}} {
		if nvda, _, _ := browseStep(t, b, press("a")); !reflect.DeepEqual(nvda, want) {
			t.Errorf("a, revisions off: NVDA %q, want %q", nvda, want)
		}
	}
	SetNVDASettings(b, nil)

	// P with another "Regular expression for text paragraph navigation"
	// (textParagraphRegex): the paragraphs it finds a match in.
	s = preset.NVDADefaults()
	s.TextParagraphRegex = `links and \w+`
	SetNVDASettings(b, &s)
	browseStep(t, b, press("Control+Home"))
	for _, c := range []struct {
		key  string
		want []string
	}{
		{"p", []string{"Plain words after the links and nothing more"}},
		{"p", []string{"no next text paragraph"}},
		{"Shift+P", []string{"no previous text paragraph"}},
	} {
		if nvda, _, _ := browseStep(t, b, press(c.key)); !reflect.DeepEqual(nvda, c.want) {
			t.Errorf("%s, regex %q: NVDA %q, want %q", c.key, s.TextParagraphRegex, nvda, c.want)
		}
	}
	SetNVDASettings(b, nil)

	// M on a frame with text: the frame, then its first line.
	do(t, b, js(`document.body.innerHTML = '<p>Before</p><iframe title="Pay" srcdoc="<p>Inside the frame</p>"></iframe>'`))
	browseStep(t, b, action.Action{Type: action.TypeWait, Data: action.Wait{Milliseconds: 500}}, press("Control+Home"))
	if nvda, _, _ := browseStep(t, b, press("m")); !reflect.DeepEqual(nvda, []string{"Pay", "frame", "Inside the frame"}) {
		t.Errorf("m: NVDA %q", nvda)
	}
}
