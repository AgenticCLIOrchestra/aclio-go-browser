package session

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// In browse mode NVDA speaks a description only where its
// getControlFieldSpeech does: an aria-describedby's on quick navigation and
// focus, not by line; an aria-description by line and in say all too, and
// entering a span NVDA otherwise doesn't announce.
func TestE2EBrowseDescription(t *testing.T) {
	e2e(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<!doctype html><title>Descriptions</title>
<p>Start</p>
<p><input aria-label="Name" aria-describedby="hint"></p>
<p id="hint">Enter your full name</p>
<p><input aria-label="Email" aria-description="Work address"></p>
<p>Visit <span aria-description="capital of France">Paris</span> soon</p>`)
	}))
	t.Cleanup(srv.Close)
	b := openAnnouncing(t, srv, "/")
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"))
	for _, want := range [][]string{
		{"Name", "edit"},
		{"Enter your full name"},
		{"Email", "edit", "Work address"},
		{"Visit", "capital of France", "Paris", "soon"},
	} {
		if nvda, _, _ := browseStep(t, b, press("ArrowDown")); !reflect.DeepEqual(nvda, want) {
			t.Errorf("ArrowDown: NVDA %q, want %q", nvda, want)
		}
	}
	browseStep(t, b, press("Control+Home"))
	if nvda, _, _ := browseStep(t, b, press("f")); !reflect.DeepEqual(nvda, []string{"Name", "edit", "Enter your full name"}) {
		t.Errorf("F: NVDA %q", nvda)
	}
	browseStep(t, b, press("Control+Home"))
	// The hint once, as its paragraph's text.
	if nvda, _, _ := browseStep(t, b, press("NVDA+ArrowDown")); !reflect.DeepEqual(nvda, []string{"Start", "Name", "edit",
		"Enter your full name", "Email", "edit", "Work address", "Visit", "capital of France", "Paris", "soon"}) {
		t.Errorf("say all: NVDA %q", nvda)
	}
	// Focus says the hint.
	browseStep(t, b, press("Control+Home"))
	if nvda, _, _ := browseStep(t, b, press("Tab")); !slices.Contains(nvda, "Enter your full name") {
		t.Errorf("Tab to Name: NVDA %q", nvda)
	}
}

// nvdaChromeArticle is the sample of NVDA's test_quickNavTargetReporting
// and test_focusTargetReporting (chromeTests.py): an article named and
// described by its own content, with target, a heading or link, in it.
func nvdaChromeArticle(before, target string) string {
	return before + `
<div
	aria-describedby="descId"
	aria-labelledby="labelId"
	role="article"
>
	` + target + `
	<div id="labelId">
			<div>Some name.</div>
	</div>
	<div id="descId">
			<span>A bunch of text.</span>
	</div>
</div>`
}

// NVDA's test_quickNavTargetReporting (chromeTests.py): quick navigation
// says the target first, then its containers, inner first; with
// reportArticles on, the article and its description, not its name.
func TestE2ENVDAChrome_quickNavTargetReporting(t *testing.T) {
	e2e(t)
	b := openNVDAChrome(t, nvdaChromeArticle("", "<h1>Quick Nav Target</h1>"), nil)
	runNVDAChrome(t, b, "reportArticles off", []nvdaChromeStep{
		{"h", "Quick Nav Target  heading  level 1"},
		{"Control+Home", "Before Test Case Marker"},
	})
	setNVDAChromeSettings(b, func(s *preset.NVDASettings) { s.ReportArticles = true })
	runNVDAChrome(t, b, "reportArticles on", []nvdaChromeStep{
		{"h", "Quick Nav Target  heading  level 1  article  A bunch of text."},
	})
}

// NVDA's test_focusTargetReporting (chromeTests.py): in browse mode, focus
// says the target first, then the article (with reportArticles on) and its
// description; in focus mode the article, named and described, comes
// first, whether reportArticles is on or not.
func TestE2ENVDAChrome_focusTargetReporting(t *testing.T) {
	e2e(t)
	b := openNVDAChrome(t, nvdaChromeArticle(`<a href="#">before Target</a>`, `<a href="#">Focus Target</a>`), nil)
	runNVDAChrome(t, b, "browse mode, reportArticles off", []nvdaChromeStep{
		{"Tab", "before Target  link"},
		{"Tab", "Focus Target  link"},
		{"Shift+Tab", "before Target  link"},
	})
	setNVDAChromeSettings(b, func(s *preset.NVDASettings) { s.ReportArticles = true })
	runNVDAChrome(t, b, "browse mode, reportArticles on", []nvdaChromeStep{
		{"Tab", "Focus Target  link  article  A bunch of text."},
		{"Shift+Tab", "before Target  link"},
		{"NVDA+Space", "Focus mode"},
	})
	setNVDAChromeSettings(b, nil)
	runNVDAChrome(t, b, "focus mode, reportArticles off", []nvdaChromeStep{
		{"Tab", "Some name.  article  A bunch of text.\nFocus Target  link"},
		{"Shift+Tab", "before Target  link"},
	})
	setNVDAChromeSettings(b, func(s *preset.NVDASettings) { s.ReportArticles = true })
	runNVDAChrome(t, b, "focus mode, reportArticles on", []nvdaChromeStep{
		{"Tab", "Some name.  article  A bunch of text.\nFocus Target  link"},
	})
}

// NVDA's test_preventDuplicateSpeechFromDescription_browse_tab
// (chromeTests.py): a link whose title is its name or its aria-label says
// it once, on focus in browse mode.
func TestE2ENVDAChrome_preventDuplicateSpeechFromDescription_browse_tab(t *testing.T) {
	e2e(t)
	b := openNVDAChrome(t, `
<a href="#" title="apple" style="display:block">apple</a>
<a href="#" title="banana" aria-label="banana" style="display:block">contents</a>`, nil)
	runNVDAChrome(t, b, "browse mode", []nvdaChromeStep{
		{"Tab", "apple  link"},
		{"Tab", "banana  link"},
	})
}

// NVDA's test_ensureNoBrowseModeDescription (chromeTests.py): a link's
// title isn't spoken reading by line in browse mode, with
// reportObjectDescriptions on or off; in focus mode it is, with it on.
func TestE2ENVDAChrome_ensureNoBrowseModeDescription(t *testing.T) {
	e2e(t)
	b := openNVDAChrome(t, `<button>something for focus</button><a href="#" style="display:block" title="Cat">Apple</a>
<a href="#" style="display:block" title="Fish">Banana</a>`, nil)
	if nvda, _, _ := browseStep(t, b, press("Tab")); !slices.Contains(nvda, "something for focus") {
		t.Errorf("Tab: NVDA %q, want something for focus", nvda)
	}
	for _, on := range []bool{true, false} {
		setNVDAChromeSettings(b, func(s *preset.NVDASettings) { s.ReportObjectDescriptions = on })
		runNVDAChrome(t, b, fmt.Sprintf("browse mode, reportObjectDescriptions %v", on), []nvdaChromeStep{
			{"ArrowDown", "link  Apple"},
		})
		if nvda, _, _ := browseStep(t, b, press("ArrowUp")); !slices.Contains(nvda, "something for focus") {
			t.Errorf("ArrowUp: NVDA %q, want something for focus", nvda)
		}
	}
	setNVDAChromeSettings(b, nil)
	runNVDAChrome(t, b, "focus mode, reportObjectDescriptions on", []nvdaChromeStep{
		{"NVDA+Space", "Focus mode"},
		{"Tab", "Apple  link  Cat"},
	})
	setNVDAChromeSettings(b, func(s *preset.NVDASettings) { s.ReportObjectDescriptions = false })
	runNVDAChrome(t, b, "focus mode, reportObjectDescriptions off", []nvdaChromeStep{
		{"Tab", "Banana  link"},
	})
}
