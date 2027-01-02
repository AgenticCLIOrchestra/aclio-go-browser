package session

import (
	"reflect"
	"strings"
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
		{"v", []string{"Visited one", "visited", "same page", "link"}},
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

// NVDA's test_textParagraphNavigation (chromeTests.py): P moves to the
// paragraphs that end like a sentence (browseMode's text paragraph regex),
// skipping the ones that don't, and back with Shift+P.
func TestE2ENVDAChrome_textParagraphNavigation(t *testing.T) {
	e2e(t)
	b := openNVDAChrome(t, `
<!-- First a bunch of paragraphs that don't match text regex -->
<p>Header</p>
<p>Liberal MP: 1904–1908</p>
<p>.</p>
<p>…</p>
<p>5.</p>
<p>test....</p>
<p>a.b</p>
<p></p>
<!-- Now a bunch of matching paragraphs -->
<p>Hello, world!</p>
<p>He replied, "That's wonderful."</p>
<p>He replied, "That's wonderful".</p>
<p>He replied, "That's wonderful."[4]</p>
<p>Предложение по-русски.</p>
<p>我不会说中文！</p>
<p>Bye-bye, world!</p>`, nil)
	paragraphs := []string{
		"Hello, world!",
		"He replied,  That's wonderful.",
		"He replied,  That's wonderful .",
		"He replied,  That's wonderful.  4",
		"Предложение по-русски.",
		"我不会说中文",
		"Bye-bye, world!",
	}
	// NVDA drops the quote and bracket symbols (level most, above its default
	// some) for a space each (characterProcessing's _regexpRepl), which makes
	// the double spaces in "He replied,  That's wonderful.  4": one string,
	// not two items. Speech here collapses an item's white space
	// (speakSymbolsDicts), so each paragraph is one item, compared with its
	// white space collapsed.
	want := append([]string{}, paragraphs...)
	want = append(want, "no next text paragraph")
	for i := len(paragraphs) - 2; i >= 0; i-- {
		want = append(want, paragraphs[i])
	}
	want = append(want, "no previous text paragraph")
	for i, w := range want {
		key := "p"
		if i > len(paragraphs) {
			key = "Shift+p"
		}
		item := []string{strings.Join(strings.Fields(w), " ")}
		if nvda, _, _ := browseStep(t, b, press(key)); !reflect.DeepEqual(nvda, item) {
			t.Errorf("textParagraphNavigation, %s (%d): NVDA %q, want %q", key, i, nvda, item)
		}
	}
}

// NVDA's test_styleNav (chromeTests.py): the unbound same style and
// different style scripts, given S and D, move by runs of text with the
// same or different formatting.
func TestE2ENVDAChrome_styleNav(t *testing.T) {
	e2e(t)
	b := openNVDAChrome(t, `
<p>Hello world!</p>
<p>This text is <b>bold</b></p>
<p>Second line is <font size="15pt">large</font></p>
<p>Third line is <mark>highlighted</mark></p>
<p>Fourth line is <b>bold again</b></p>
<p>End of document.</p>`, nil)
	setNVDAChromeSettings(b, func(s *preset.NVDASettings) {
		s.Gestures = map[string]string{
			"kb:s": "nextSameStyle", "kb:shift+s": "previousSameStyle",
			"kb:d": "nextDifferentStyle", "kb:shift+d": "previousDifferentStyle",
		}
	})
	runNVDAChrome(t, b, "styleNav", []nvdaChromeStep{
		{"Shift+d", "No previous different style text"},
		{"s", "Second line is"},
		{"Shift+d", "bold"},
		{"s", "bold again"},
		{"s", "No next same style text"},
		{"d", "End of document.  After Test Case Marker"},
		{"d", "No next different style text"},
		{"Shift+s", "Fourth line is"},
		{"Shift+s", "Third line is"},
		{"Shift+s", "Second line is"},
		{"d", "large"},
		{"Shift+s", "No previous same style text"},
		{"s", "No next same style text"},
		{"d", "Third line is"},
		{"d", "highlighted  highlighted"},
		{"Shift+s", "No previous same style text"},
		{"s", "No next same style text"},
	})
}

// NVDA's test_clickableNavigation (chromeTests.py): the unbound clickable
// scripts, given Z, move between elements with a click listener, even with
// reportClickable off; a <button> isn't one.
func TestE2ENVDAChrome_clickableNavigation(t *testing.T) {
	e2e(t)
	b := openNVDAChrome(t, `
<p>Before the custom controls</p>
<button>Semantic button</button>
<div tabindex="0" onclick="void(0)">First custom control</div>
<p>Between the custom controls</p>
<div tabindex="0" onclick="void(0)">Second custom control</div>
<p>After the custom controls</p>`, nil)
	setNVDAChromeSettings(b, func(s *preset.NVDASettings) {
		s.Gestures = map[string]string{"kb:z": "nextClickable", "kb:shift+z": "previousClickable"}
		s.ReportClickable = false
	})
	runNVDAChrome(t, b, "clickableNavigation", []nvdaChromeStep{
		{"z", "First custom control"},
		{"z", "Second custom control"},
		{"z", "no next clickable element"},
		{"Shift+z", "First custom control"},
		{"Shift+z", "no previous clickable element"},
	})
}
