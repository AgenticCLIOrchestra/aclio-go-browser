package session

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

const detailsPage = `<!doctype html><title>Details</title>
<button id="save" aria-details="n1 n2">Save</button>
<button id="plain" aria-description="Has no notes">Plain</button>
<div id="n1">First <img alt="chart" src="data:image/gif;base64,R0lGODlhAQABAAAAACw="> note, total <input aria-label="Total" value="42"><span aria-live="off">muted</span></div>
<div id="n2" role="comment">Second</div>`

// NVDA+D reports the first aria-details target, then, pressed again on the
// same element, the next (after the last, the first again). A summary is
// NVDA's text of the target: its text with each object's text in place (an
// image's name, a field's value), an aria-live="off" part left out.
func TestE2EDetailsCycling(t *testing.T) {
	e2e(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, detailsPage)
	}))
	t.Cleanup(srv.Close)
	b := openAnnouncing(t, srv, "/details")
	if err := b.active.Focus("#save"); err != nil {
		t.Fatal(err)
	}
	browseStep(t, b)
	first := []string{"First chart note, total 42"}
	for i, want := range [][]string{first, {"Second"}, first} {
		if nvda, _, _ := browseStep(t, b, press("NVDA+d")); !reflect.DeepEqual(nvda, want) {
			t.Errorf("press %d: NVDA %q, want %q", i+1, nvda, want)
		}
	}
	// Another action between doesn't matter: the same element goes on.
	browseStep(t, b, nvdaMode(action.NVDAModeFocus))
	if nvda, _, _ := browseStep(t, b, press("NVDA+d")); !reflect.DeepEqual(nvda, []string{"Second"}) {
		t.Errorf("after another action: NVDA %q, want Second", nvda)
	}
	// Another element starts again; one with none has no details.
	if err := b.active.Focus("#plain"); err != nil {
		t.Fatal(err)
	}
	browseStep(t, b)
	if nvda, _, _ := browseStep(t, b, press("NVDA+d")); !reflect.DeepEqual(nvda, []string{"No additional details"}) {
		t.Errorf("plain: NVDA %q", nvda)
	}
	if err := b.active.Focus("#save"); err != nil {
		t.Fatal(err)
	}
	browseStep(t, b)
	if nvda, _, _ := browseStep(t, b, press("NVDA+d")); !reflect.DeepEqual(nvda, first) {
		t.Errorf("back on Save: NVDA %q, want the first again", nvda)
	}
	// VoiceOver's VO-Command-Slash reads more content: the custom content
	// Chromium labels "description" (aria-description here); aria-details
	// is none, and it says nothing. NVDA hears neither.
	if nvda, vo, results := browseStep(t, b, press("VO+Command+Slash")); len(nvda) != 0 || len(vo) != 0 || len(results) != 1 || !strings.Contains(results[0], "no more content") {
		t.Errorf("VO+Command+Slash on Save: NVDA %q, VoiceOver %q, results %q", nvda, vo, results)
	}
	if err := b.active.Focus("#plain"); err != nil {
		t.Fatal(err)
	}
	browseStep(t, b)
	if nvda, vo, _ := browseStep(t, b, press("VO+Command+Slash")); len(nvda) != 0 || !reflect.DeepEqual(vo, []string{"description", "Has no notes"}) {
		t.Errorf("VO+Command+Slash on Plain: NVDA %q, VoiceOver %q", nvda, vo)
	}
}

// setNVDAChromeReviewFollow is chromeTests.py's REVIEW_CURSOR_FOLLOW_CARET
// and _FOCUS settings, both on or both off.
func setNVDAChromeReviewFollow(b *Browser, follow bool) {
	setNVDAChromeSettings(b, func(s *preset.NVDASettings) { s.FollowCaret, s.FollowFocus = follow, follow })
}

// NVDA's test_aria_details_noVBufNoTextInterface and its _freeReview
// (chromeTests.py): a button with aria-details in a role="application",
// which has no browse mode buffer, says "has details" on focus, and NVDA+D
// reads the details, whether the review cursor follows or not.
func TestE2ENVDAChrome_aria_details_noVBufNoTextInterface(t *testing.T) {
	e2e(t)
	for _, follow := range []bool{true, false} {
		b := openNVDAChrome(t, `
<div role="application">
	<button>focus in app</button>
	<p>this is an application, it contains a button with details</p>
	<button aria-details="button-details">push me</button>
</div>
<div id="button-details" role="note">
	<p>Press to self-destruct</p>
</div>`, nil)
		setNVDAChromeReviewFollow(b, follow)
		name := fmt.Sprintf("review cursor following %v", follow)
		if nvda, _, _ := browseStep(t, b, press("Tab")); !strings.Contains(strings.Join(nvda, "  "), "focus in app") {
			t.Errorf("%s, Tab: NVDA %q, want focus in app", name, nvda)
		}
		runNVDAChrome(t, b, name, []nvdaChromeStep{
			{"Tab", "push me  button  has details"},
			{"NVDA+d", "Press to self-destruct"},
		})
	}
}

// exerciseNVDAChromeMarkDetails is chromeTests.py's
// exercise_mark_aria_details: a <mark> with a comment in an editor, and a
// link in a role="mark" span with details, in browse mode, then in focus
// mode.
func exerciseNVDAChromeMarkDetails(t *testing.T, follow bool) {
	t.Helper()
	b := openNVDAChrome(t, `
<div class="editor" contenteditable spellcheck="false" role="textbox" aria-multiline="true">
	<p>The word <mark aria-details="cat-details">cat</mark> has a comment tied to it.</p>
</div>
<p>Hello <span
	aria-details="link-details"
	role="mark">this is a <a href="https://www.google.com/">test</a></span></p>
<div>
	<div id="cat-details" role="comment">Cats go woof BTW<br>&mdash;Jonathon Commentor
		<div role="comment">No they don't<br>&mdash;Zara</div>
	</div>
	<div role="form">
		<textarea cols="80" placeholder="Add reply..."></textarea>
		<input type="submit">
	</div>
</div>
<div id="link-details" role="note">
	<p>Nested in a container</p>
</div>`, nil)
	setNVDAChromeReviewFollow(b, follow)
	editorLine := "edit  multi line  The word  highlighted  has comment  cat  out of highlighted  has a comment tied to it."
	runNVDAChrome(t, b, "browse mode", []nvdaChromeStep{
		{"ArrowDown", editorLine},
		{"Control+ArrowRight", "word"},
		{"NVDA+d", "No additional details"},
		{"Control+ArrowRight", "highlighted  has comment  cat  out of highlighted"},
		{"NVDA+d", "Cats go woof BTW —Jonathon Commentor No they don't —Zara"},
		{"ArrowDown", "out of edit  Hello  highlighted  has details  this is a  link  test"},
		{"k", "test  link"},
		{"ArrowUp", "out of highlighted  " + editorLine},
		{"k", "highlighted  has details  test  link"},
		{"NVDA+d", "No additional details"},
	})
	browseStep(t, b, press("ArrowUp"))
	runNVDAChrome(t, b, "focus mode", []nvdaChromeStep{
		{"ArrowUp", "out of edit  Test page load complete"},
		{"NVDA+Space", "Focus mode"},
		{"Tab", "edit  multi line  The word  highlighted  has comment  cat  out of highlighted  has a comment tied to it."},
		{"NVDA+d", "No additional details"},
	})
	// NVDA's test moves to "cat" with Control+Right twice: Chrome on Windows
	// moves to the next word's start. The simulated Chrome runs on Linux,
	// where Control+Right stops at the word's end, so the caret goes past
	// "cat" and back to its start, where Control+Left on Windows lands too.
	browseStep(t, b, press("Control+ArrowRight"), press("Control+ArrowRight"), press("Control+ArrowRight"))
	runNVDAChrome(t, b, "focus mode", []nvdaChromeStep{
		{"Control+ArrowLeft", "highlighted  has comment  cat  out of highlighted"},
		{"NVDA+d", "Cats go woof BTW —Jonathon Commentor No they don't —Zara"},
		{"Tab", "highlighted  has details\ntest  link"},
		{"NVDA+d", "No additional details"},
	})
}

// NVDA's test_mark_aria_details (chromeTests.py): the review cursor
// following the caret and focus.
func TestE2ENVDAChrome_mark_aria_details(t *testing.T) {
	e2e(t)
	exerciseNVDAChromeMarkDetails(t, true)
}

// NVDA's test_mark_aria_details_FreeReviewCursor (chromeTests.py): the
// review cursor following neither.
func TestE2ENVDAChrome_mark_aria_details_FreeReviewCursor(t *testing.T) {
	e2e(t)
	exerciseNVDAChromeMarkDetails(t, false)
}

// NVDA's test_mark_aria_details_role (chromeTests.py): spans with
// aria-details pointing at targets of several roles say "has foot note",
// "has comment", or "has details" for the roles NVDA doesn't name, in
// browse mode and in focus mode.
func TestE2ENVDAChrome_mark_aria_details_role(t *testing.T) {
	e2e(t)
	b := openNVDAChrome(t, `
<div class="editor" contenteditable spellcheck="false" role="textbox" aria-multiline="true">
	<p>
		<span aria-details="endnote-details">doc-endnote,</span>
		<span aria-details="footnote-details">doc-footnote,</span>
		<span aria-details="comment-details">comment,</span>
		<span aria-details="definition-details-as-tag" role="term">definition,</span>
		<span aria-details="definition-details-as-role" role="term">definition,</span>
		<span aria-details="unknown-details">form</span>
	</p>
</div>
<div>
	<p>
		<div id="endnote-details" role="doc-endnote">details with role doc-endnote</div>
		<div id="footnote-details" role="doc-footnote">details with role doc-footnote</div>
		<div id="comment-details" role="comment">details with role comment</div>
		<p>
			<dfn id="definition-details-as-tag">definition</dfn>:
			details with tag definition
		</p>
		<p>
			<span role="term">definition</span>:
			<span id="definition-details-as-role" role="definition">details with role definition</span>
		</p>
		<div id="unknown-details" role="form">details with role form</div>
	</p>
</div>`, nil)
	line := "edit  multi line  has details  doc-endnote,  has foot note  doc-footnote,  has comment  comment,  " +
		"has details  definition,  has details  definition,  has details  form"
	runNVDAChrome(t, b, "details roles", []nvdaChromeStep{
		{"ArrowDown", line},
		{"ArrowUp", "out of edit  Test page load complete"},
		{"NVDA+Space", "Focus mode"},
		{"Tab", line},
	})
}

// NVDA's test_annotations_multi_target (chromeTests.py): a span with three
// aria-details targets says each kind, in browse mode and focus mode, and
// NVDA+D reads each target in turn. NVDA's test takes them in any order;
// here they come in the order of the aria-details.
func TestE2ENVDAChrome_annotations_multi_target(t *testing.T) {
	e2e(t)
	b := openNVDAChrome(t, `
<div class="editor" contenteditable spellcheck="false" role="textbox" aria-multiline="true">
	<span aria-details="footnote-details comment-details form-details">example origin</span>
</div>
<div>
	<p>
		<div id="footnote-details" role="doc-footnote">example footnote</div>
		<div id="comment-details" role="comment">example comment</div>
		<div id="form-details" role="form">example form</div>
	</p>
</div>`, nil)
	contains := func(name string, nvda []string) {
		t.Helper()
		for _, want := range []string{"has foot note", "has comment", "has details", "example origin"} {
			if !slices.Contains(nvda, want) {
				t.Errorf("%s: NVDA %q, want %q in it", name, nvda, want)
			}
		}
	}
	nvda, _, _ := browseStep(t, b, press("ArrowDown"))
	contains("browse mode, ArrowDown", nvda)
	runNVDAChrome(t, b, "reset", []nvdaChromeStep{
		{"ArrowUp", "out of edit  Test page load complete"},
		{"NVDA+Space", "Focus mode"},
	})
	nvda, _, _ = browseStep(t, b, press("Tab"))
	contains("focus mode, Tab", nvda)
	var summaries []string
	for range 3 {
		nvda, _, _ := browseStep(t, b, press("NVDA+d"))
		summaries = append(summaries, strings.Join(nvda, "  "))
	}
	if want := []string{"example footnote", "example comment", "example form"}; !reflect.DeepEqual(summaries, want) {
		t.Errorf("NVDA+d three times: NVDA %q, want %q", summaries, want)
	}
}
