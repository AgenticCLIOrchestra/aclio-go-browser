package session

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/engine"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

func goTo(url string) action.Action {
	return action.Action{Type: action.TypeGoTo, Data: action.GoTo{URL: url}}
}

// docSayAll is what NVDA says reading /doc from the top.
var docSayAll = []string{
	"main landmark", "heading", "level 1", "Welcome",
	"Read the", "same page", "link", "terms", "first.",
	"list", "with 2 items", "bullet", "Apples",
	"bullet", "Pears",
	"out of list", "heading", "level 2", "Search",
	"Query", "edit", "button", "Go",
}

// A page that loads puts NVDA in browse mode (from focus mode, with its
// sound) and is read from the top after its title; loading it again later
// starts where the cursor was; with autoSayAllOnPageLoad off, NVDA says
// "<title> document" and the first line; with enableOnPageLoad off, it
// stays in focus mode, saying "<title> document" and the document's own
// first line ("blank" when empty). VoiceOver, a separate program, says the
// page's title and "web content" in either mode (Chromium's load complete
// notification moving its focus to the page).
func TestE2EPageLoad(t *testing.T) {
	e2e(t)
	srv := liveServer(t)
	b := openAnnouncing(t, srv, "/blank")
	if got := NVDAMode(b); got != action.NVDAModeFocus {
		t.Fatalf("mode before = %q", got)
	}
	nvda, vo, _ := browseStep(t, b, goTo(srv.URL+"/doc"))
	if want := append([]string{"(sound: browse mode)", "Doc"}, docSayAll...); !reflect.DeepEqual(nvda, want) {
		t.Errorf("loading /doc: NVDA %q, want %q", nvda, want)
	}
	if want := []string{"Doc", "web content"}; !reflect.DeepEqual(vo, want) {
		t.Errorf("loading /doc, NVDA in browse mode: VoiceOver %q, want %q", vo, want)
	}
	if got := NVDAMode(b); got != action.NVDAModeBrowse {
		t.Errorf("mode after loading = %q, want browse", got)
	}

	// Back on /doc later, the cursor is where it was left (line 2).
	browseStep(t, b, press("Control+Home"), press("ArrowDown"))
	browseStep(t, b, goTo(srv.URL+"/blank"))
	nvda, _, _ = browseStep(t, b, goTo(srv.URL+"/doc"))
	if want := append([]string{"Doc"}, append([]string{"main landmark"}, docSayAll[4:]...)...); !reflect.DeepEqual(nvda, want) {
		t.Errorf("loading /doc again: NVDA %q, want %q", nvda, want)
	}

	s := preset.NVDADefaults()
	s.AutoSayAllOnPageLoad = false
	SetNVDASettings(b, &s)
	browseStep(t, b, goTo(srv.URL+"/blank"))
	browseStep(t, b, press("Control+Home"))
	nvda, _, _ = browseStep(t, b, goTo(srv.URL+"/spaces"))
	if want := []string{"Spaces", "document", "Hello big world"}; !reflect.DeepEqual(nvda, want) {
		t.Errorf("loading /spaces with say all off: NVDA %q, want %q", nvda, want)
	}

	s.EnableOnPageLoad = false
	SetNVDASettings(b, &s)
	nvda, vo, _ = browseStep(t, b, goTo(srv.URL+"/doc"))
	if want := []string{"(sound: focus mode)", "Doc", "document"}; !reflect.DeepEqual(nvda, want) {
		t.Errorf("loading /doc with browse mode off on load: NVDA %q, want %q", nvda, want)
	}
	if want := []string{"Doc", "web content"}; !reflect.DeepEqual(vo, want) {
		t.Errorf("loading /doc in focus mode: VoiceOver %q, want %q", vo, want)
	}
	if got := NVDAMode(b); got != action.NVDAModeFocus {
		t.Errorf("mode = %q, want focus", got)
	}
	// The document's text follows "document" (doctext.go): /doc's first
	// line, above, is its main landmark, an embedded object, unspoken; an
	// empty document is "blank". VoiceOver is unchanged.
	nvda, vo, _ = browseStep(t, b, goTo(srv.URL+"/blank"))
	if want := []string{"Blank", "document", "blank"}; !reflect.DeepEqual(nvda, want) {
		t.Errorf("loading /blank with browse mode off on load: NVDA %q, want %q", nvda, want)
	}
	if want := []string{"Blank", "web content"}; !reflect.DeepEqual(vo, want) {
		t.Errorf("loading /blank in focus mode: VoiceOver %q, want %q", vo, want)
	}

	// "Load Chromium virtual buffer when document busy." Disabled: a page
	// that has loaded isn't busy to NVDA (Chromium's root web area is busy
	// only while loading, and never with content), so it gets its browse
	// mode document as before (see TestE2EBusyState for a busy one).
	s = preset.NVDADefaults()
	s.LoadChromiumVBufOnBusyState = preset.NVDABoolFlagDisabled
	SetNVDASettings(b, &s)
	nvda, _, _ = browseStep(t, b, goTo(srv.URL+"/doc"))
	// Read from where the cursor was left on /doc before.
	if want := []string{"(sound: browse mode)", "Doc", "main landmark"}; len(nvda) < 3 || !reflect.DeepEqual(nvda[:3], want) {
		t.Errorf("loading /doc with the busy document's buffer disabled: NVDA %q, want %q first", nvda, want)
	}
	if got := NVDAMode(b); got != action.NVDAModeBrowse {
		t.Errorf("mode after loading = %q, want browse", got)
	}
}

// startPage opens path, starts announcing with NVDA's settings s (nil: the
// defaults) and, with first, gives the start page NVDA's first focus
// (StartPageFirstFocus), as Run starts a task; it returns what NVDA and
// VoiceOver said meanwhile.
func startPage(t *testing.T, srv *httptest.Server, path string, s *preset.NVDASettings, first bool) (b *Browser, nvda, vo []string) {
	t.Helper()
	b, _ = open(t, engine.Chromium)
	if err := Navigate(b, srv.URL+path); err != nil {
		t.Fatal(err)
	}
	if err := StartAnnouncing(b, ""); err != nil {
		t.Fatal(err)
	}
	SetNVDASettings(b, s)
	time.Sleep(200 * time.Millisecond)
	if first {
		StartPageFirstFocus(b)
	}
	said := TakeAnnouncements(b)
	return b, preset.NVDASaid(said), preset.VoiceOverSaid(said)
}

// The start page, loaded before announcing starts, has NVDA's first focus
// when StartPageFirstFocus is called (browseMode's first
// event_treeInterceptor_gainFocus, which doesn't depend on a load): browse
// mode with its sound, the title and the say all, as a page that loads; then
// quick navigation works at once. Once only. Focus on a field: focus mode,
// the field spoken once, with no title. enableOnPageLoad off: focus mode,
// "<title> document". VoiceOver's feed is the same as without it.
func TestE2EStartPageFirstFocus(t *testing.T) {
	e2e(t)
	srv := liveServer(t)
	_, _, voBefore := startPage(t, srv, "/doc", nil, false)
	b, nvda, vo := startPage(t, srv, "/doc", nil, true)
	if want := append([]string{"(sound: browse mode)", "Doc"}, docSayAll...); !reflect.DeepEqual(nvda, want) {
		t.Errorf("start page's first focus: NVDA %q, want %q", nvda, want)
	}
	if !reflect.DeepEqual(vo, voBefore) {
		t.Errorf("start page's first focus: VoiceOver %q, want %q as without it", vo, voBefore)
	}
	if got := NVDAMode(b); got != action.NVDAModeBrowse {
		t.Errorf("start page mode = %q, want browse", got)
	}
	if nvda, _, _ := browseStep(t, b, press("Control+Home"), press("2")); !slices.Contains(nvda, "Search") {
		t.Errorf("2 after the first focus: NVDA %q, want the level 2 heading", nvda)
	}
	StartPageFirstFocus(b) // had already: nothing
	if said := TakeAnnouncements(b); len(said) != 0 || NVDAMode(b) != action.NVDAModeBrowse {
		t.Errorf("a second StartPageFirstFocus: said %v, mode %q", said, NVDAMode(b))
	}

	_, _, voBefore = startPage(t, srv, "/autofocus", nil, false)
	b, nvda, vo = startPage(t, srv, "/autofocus", nil, true)
	if n := strings.Count(strings.Join(nvda, "|"), "Search"); n != 1 || slices.Contains(nvda, "Autofocus") || slices.Contains(nvda, "(sound: browse mode)") {
		t.Errorf("start page focused on a field: NVDA %q, want the field once, no title, no sound", nvda)
	}
	if !reflect.DeepEqual(vo, voBefore) {
		t.Errorf("start page focused on a field: VoiceOver %q, want %q as without it", vo, voBefore)
	}
	if got := NVDAMode(b); got != action.NVDAModeFocus {
		t.Errorf("start page focused on a field: mode = %q, want focus", got)
	}

	s := preset.NVDADefaults()
	s.EnableOnPageLoad = false
	b, nvda, _ = startPage(t, srv, "/doc", &s, true)
	if want := []string{"Doc", "document"}; !reflect.DeepEqual(nvda, want) {
		t.Errorf("start page with enableOnPageLoad off: NVDA %q, want %q", nvda, want)
	}
	if got := NVDAMode(b); got != action.NVDAModeFocus {
		t.Errorf("start page with enableOnPageLoad off: mode = %q, want focus", got)
	}

	// No browse mode allowed (Run's preset with no way out of it): nothing.
	b, _ = open(t, engine.Chromium)
	if err := Navigate(b, srv.URL+"/doc"); err != nil {
		t.Fatal(err)
	}
	if err := StartAnnouncing(b, ""); err != nil {
		t.Fatal(err)
	}
	SetNVDAModes(b, []action.NVDAMode{action.NVDAModeFocus})
	StartPageFirstFocus(b)
	if said := preset.NVDASaid(TakeAnnouncements(b)); len(said) != 0 || NVDAMode(b) != action.NVDAModeFocus {
		t.Errorf("focus mode only: NVDA %q, mode %q; want nothing, focus", said, NVDAMode(b))
	}
}

// With nativeSelectionMode on, a page that loads starts in native selection
// mode, saying nothing about it, its selection mirrored into the page.
func TestE2EPageLoadNativeSelectionMode(t *testing.T) {
	e2e(t)
	srv := liveServer(t)
	b := openAnnouncing(t, srv, "/blank")
	s := preset.NVDADefaults()
	s.NativeSelectionMode = true
	SetNVDASettings(b, &s)
	nvda, _, _ := browseStep(t, b, goTo(srv.URL+"/doc"))
	if want := append([]string{"(sound: browse mode)", "Doc"}, docSayAll...); !reflect.DeepEqual(nvda, want) {
		t.Errorf("loading /doc: NVDA %q, want %q", nvda, want)
	}
	if got := NVDAMode(b); got != action.NVDAModeNativeSelection {
		t.Errorf("mode after loading = %q, want native selection", got)
	}
	browseStep(t, b, press("Control+Home"), press("ArrowDown"), press("Shift+ArrowRight"))
	if v, _ := b.active.Evaluate(`() => window.getSelection().toString()`); v != "R" {
		t.Errorf("page selection = %q, want R", v)
	}
}

// With nativeSelectionMode on, a document that never loaded while announcing
// (the start page) starts in native selection mode at NVDA's first focus
// there, its first switch to browse mode (_hadFirstGainFocus), silently; a
// tab entered for the first time does too, and a page loaded while NVDA
// sleeps when NVDA wakes.
func TestE2EFirstFocusNativeSelectionMode(t *testing.T) {
	e2e(t)
	srv := liveServer(t)
	b := openAnnouncing(t, srv, "/doc")
	s := preset.NVDADefaults()
	s.NativeSelectionMode = true
	SetNVDASettings(b, &s)
	if nvda, _, _ := browseStep(t, b, press("NVDA+Space")); !reflect.DeepEqual(nvda, []string{"(sound: browse mode)"}) {
		t.Errorf("NVDA+Space: NVDA %q", nvda)
	}
	if got := NVDAMode(b); got != action.NVDAModeNativeSelection {
		t.Errorf("start page mode = %q, want native selection", got)
	}
	// Turned off by hand, it stays off: the first focus was had.
	browseStep(t, b, press("NVDA+Shift+F10"))
	browseStep(t, b, press("NVDA+Space"), press("NVDA+Space"))
	if got := NVDAMode(b); got != action.NVDAModeBrowse {
		t.Errorf("after turning it off = %q, want browse", got)
	}
	// A page loaded while NVDA sleeps is handled on waking.
	browseStep(t, b, press("NVDA+Space"), press("NVDA+Shift+S"))
	browseStep(t, b, goTo(srv.URL+"/blank"))
	browseStep(t, b, press("NVDA+Shift+S"))
	if got := NVDAMode(b); got != action.NVDAModeNativeSelection {
		t.Errorf("page loaded asleep, after waking = %q, want native selection", got)
	}
}

// A page loading with focus on a field puts NVDA in focus mode, as focus
// landing there does, with no say all.
func TestE2EPageLoadFocusedField(t *testing.T) {
	e2e(t)
	srv := liveServer(t)
	b := openAnnouncing(t, srv, "/blank")
	do(t, b, nvdaMode(action.NVDAModeBrowse))
	TakeAnnouncements(b)
	nvda, vo, _ := browseStep(t, b, goTo(srv.URL+"/autofocus"))
	for _, it := range nvda {
		if it == "Doc" || it == "Autofocus" {
			t.Errorf("said the title on a page loading with focus in a field: %q", nvda)
		}
	}
	for _, it := range vo {
		if it == "web content" {
			t.Errorf("VoiceOver said the web area on a page loading with focus in a field: %q", vo)
		}
	}
	if got := NVDAMode(b); got != action.NVDAModeFocus {
		t.Errorf("mode = %q, want focus", got)
	}
}

// A top document Chromium makes editable (designMode on: its root web area
// editable, so without the read-only state) has no browse mode document in
// NVDA (chromium.Document's treeInterceptorClass with the EDITABLE state):
// loading it from browse mode, NVDA plays no sound, reads no say all and
// speaks the document as focus ("Design document editable" and the line at
// its caret), in focus mode. Keys reach the page as in a rich text editor;
// NVDA+Space finds no document to create and does nothing; NVDA+F7 has no
// Elements List. VoiceOver, on with NVDA in focus mode, says the web area
// as on any page load. The next page is compared with the mode NVDA last
// reported, browse mode: no sound. A <body contenteditable> alone leaves
// the root web area read-only, the body being the editor: browse mode, as
// any page.
func TestE2EPageLoadEditableDocument(t *testing.T) {
	e2e(t)
	srv := liveServer(t)
	b := openAnnouncing(t, srv, "/blank")
	do(t, b, nvdaMode(action.NVDAModeBrowse))
	TakeAnnouncements(b)
	nvda, vo, _ := browseStep(t, b, goTo(srv.URL+"/designmode"))
	if want := []string{"Design", "document", "editable", "Hello world"}; !reflect.DeepEqual(nvda, want) {
		t.Errorf("loading /designmode: NVDA %q, want %q", nvda, want)
	}
	if want := []string{"Design", "web content"}; !reflect.DeepEqual(vo, want) {
		t.Errorf("loading /designmode: VoiceOver %q, want %q", vo, want)
	}
	if got := NVDAMode(b); got != action.NVDAModeFocus {
		t.Fatalf("mode after loading /designmode = %q, want focus", got)
	}

	// Keys reach the page, NVDA echoing them as in an editor.
	if nvda, _, _ := browseStep(t, b, press("x")); !reflect.DeepEqual(nvda, []string{"x"}) {
		t.Errorf("typing x: NVDA %q, want x", nvda)
	}
	if nvda, _, _ := browseStep(t, b, press("ArrowDown")); !reflect.DeepEqual(nvda, []string{"Second line"}) {
		t.Errorf("ArrowDown: NVDA %q, want the second line", nvda)
	}
	if v, _ := b.active.Evaluate(`() => document.querySelector("p").textContent`); v != "xHello world" {
		t.Errorf("first paragraph = %q, want xHello world", v)
	}

	// NVDA+Space: nothing to create, nothing said, still focus mode.
	nvda, vo, res := browseStep(t, b, press("NVDA+Space"))
	if len(nvda) != 0 || len(vo) != 0 || NVDAMode(b) != action.NVDAModeFocus {
		t.Errorf("NVDA+Space: NVDA %q, VoiceOver %q, mode %q; want nothing, focus mode", nvda, vo, NVDAMode(b))
	}
	if len(res) != 1 || !strings.Contains(res[0], "no browse mode document") {
		t.Errorf("NVDA+Space result = %q", res)
	}
	// NVDA+F7: no Elements List, the key unbound.
	if nvda, _, res := browseStep(t, b, press("NVDA+F7")); len(nvda) != 0 || b.nvda.dialog != nil || len(res) != 1 || res[0] != nvdaUnbound {
		t.Errorf("NVDA+F7: NVDA %q, result %q, dialog open %v; want nothing, unbound", nvda, res, b.nvda.dialog != nil)
	}

	// An element focused, then removed: the document is the focus again,
	// spoken with its line at the caret as on load (getObjectSpeech).
	// VoiceOver says the web area, focus's new place (focusLostVO).
	browseStep(t, b, js(`document.body.insertAdjacentHTML('beforeend', '<input id="lost" aria-label="Lost">'); document.getElementById('lost').focus()`))
	nvda, vo, _ = browseStep(t, b, js(`document.getElementById('lost').remove()`))
	if want, wantVO := []string{"Design", "document", "editable", "Second line"}, []string{"Design", "web content"}; !reflect.DeepEqual(nvda, want) || !reflect.DeepEqual(vo, wantVO) {
		t.Errorf("focus lost on /designmode: NVDA %q, VoiceOver %q, want NVDA %q, VoiceOver %q", nvda, vo, want, wantVO)
	}
	// The editor goes on from there.
	if nvda, _, _ := browseStep(t, b, press("ArrowUp")); len(nvda) != 1 || !strings.HasSuffix(nvda[0], "Hello world") {
		t.Errorf("ArrowUp after focus lost: NVDA %q, want the first line", nvda)
	}

	// Leaving it: the next page in browse mode, with no sound (browse mode
	// was the mode last reported).
	nvda, _, _ = browseStep(t, b, goTo(srv.URL+"/bodyeditable"))
	if want := []string{"Notes", "Hello world"}; !reflect.DeepEqual(nvda, want) {
		t.Errorf("loading /bodyeditable: NVDA %q, want %q", nvda, want)
	}
	if got := NVDAMode(b); got != action.NVDAModeBrowse {
		t.Errorf("mode after loading /bodyeditable = %q, want browse", got)
	}
	if nvda, _, _ := browseStep(t, b, press("NVDA+Space")); !reflect.DeepEqual(nvda, []string{"(sound: focus mode)"}) {
		t.Errorf("NVDA+Space on /bodyeditable: NVDA %q, want focus mode", nvda)
	}
}

// With NVDA kept in focus mode (a VoiceOver preset's modes), a page that
// loads without focusing an element moves VoiceOver's cursor to its web
// area, which VoiceOver says: the title, then "web content"; NVDA, its
// browse mode not allowed, says nothing, as before. The cursor starts over
// at the top of the new document. With the webpage summary on, VoiceOver
// counts each rotor list with items ("The Shop page has 1 header 1 link
// …"); with automatic speaking on, it reads the page from the top as VO-A
// does, its cursor ending on the last item.
func TestE2EVoiceOverPageLoad(t *testing.T) {
	e2e(t)
	srv := voServer(t)
	b := openAnnouncing(t, srv, "/")
	SetNVDAModes(b, []action.NVDAMode{action.NVDAModeFocus})
	browseStep(t, b, press("VO+End"), press("Shift+Tab")) // the cursor and focus on the link
	load := func(what string, want []string) []string {
		t.Helper()
		nvda, vo, _ := browseStep(t, b, goTo(srv.URL+"/"))
		if len(nvda) != 0 || !reflect.DeepEqual(vo, want) {
			t.Errorf("%s: NVDA %q, VoiceOver %q, want NVDA nothing, VoiceOver %q", what, nvda, vo, want)
		}
		return vo
	}
	load("loading Shop", []string{"Shop", "web content"})
	if nvda, vo, _ := browseStep(t, b, press("VO+ArrowRight")); len(nvda) != 0 || !reflect.DeepEqual(vo, []string{"Welcome", "heading level 1", onPage("heading level 1")}) {
		t.Errorf("VO+ArrowRight after loading: NVDA %q, VoiceOver %q, want the first item", nvda, vo)
	}

	SetVoiceOverSpeakSummary(b, true)
	load("loading Shop with the summary on", []string{"Shop", "web content", "The Shop page has 1 header 1 link 1 window spot 1 form control 1 web spot"})
	// The summary counts only the lists the rotor includes (Web Rotor).
	SetVoiceOverWebRotor(b, []preset.VoiceOverRotorList{preset.VoiceOverRotorLinks, preset.VoiceOverRotorImages})
	load("loading Shop with the summary on and the rotor without Headings", []string{"Shop", "web content", "The Shop page has 1 link 2 images"})
	SetVoiceOverWebRotor(b, nil)
	SetVoiceOverSpeakSummary(b, false)

	SetVoiceOverAutoSpeak(b, true)
	load("loading Shop with automatic speaking on", []string{"Shop", "web content",
		"Welcome", "heading level 1", "Fresh fruit daily. Order today.", "Logo", "image", "list", "2 items",
		"bullet", "Apples", "1 of 2", "bullet", "Pears", "2 of 2", "Top", "link", "Go", "button"})
	if _, vo, results := browseStep(t, b, press("VO+ArrowRight")); !reflect.DeepEqual(vo, []string{voSoundBoundary}) || len(results) != 1 || !strings.Contains(results[0], "last item") {
		t.Errorf("VO+ArrowRight after reading the page: VoiceOver %q, result %q, want the cursor on the last item", vo, results)
	}
	SetVoiceOverAutoSpeak(b, false)

	// A sweet spot (VO-Command-Shift-}-}) on the paragraph: when the page
	// opens again, a new document with new nodes, VoiceOver's cursor
	// starts there, said after the title and "web content", and the next
	// item follows it.
	load("loading Shop before the sweet spot", []string{"Shop", "web content"})
	browseStep(t, b, press("VO+ArrowRight"), press("VO+ArrowRight")) // the paragraph
	for _, want := range [][]string{{"Web spot created"}, {"Sweet spot set"}} {
		if nvda, vo, _ := browseStep(t, b, press("VO+Command+Shift+}")); len(nvda) != 0 || !reflect.DeepEqual(vo, want) {
			t.Errorf("VO+Command+Shift+}: NVDA %q, VoiceOver %q, want %q", nvda, vo, want)
		}
	}
	sweet := []string{"Shop", "web content", "Fresh fruit daily. Order today."}
	load("loading Shop with a sweet spot", sweet)
	if nvda, vo, _ := browseStep(t, b, press("VO+ArrowRight")); len(nvda) != 0 || !reflect.DeepEqual(vo, []string{"Logo", "image", onPage("image")}) {
		t.Errorf("VO+ArrowRight after loading at the sweet spot: NVDA %q, VoiceOver %q, want the image after it", nvda, vo)
	}
	// The summary counts the web spots after the sweet spot is found in
	// the new document.
	SetVoiceOverSpeakSummary(b, true)
	load("loading Shop with a sweet spot and the summary on", []string{"Shop", "web content",
		"The Shop page has 1 header 1 link 2 window spots 1 form control 2 web spots", "Fresh fruit daily. Order today."})
	SetVoiceOverSpeakSummary(b, false)
	// Another page and back: still the sweet spot, whatever Initial
	// position is.
	if nvda, vo, _ := browseStep(t, b, goTo(srv.URL+"/other")); len(nvda) != 0 || !reflect.DeepEqual(vo, []string{"Shop", "web content"}) {
		t.Errorf("loading a page without a sweet spot: NVDA %q, VoiceOver %q, want the title and web content alone", nvda, vo)
	}
	SetVoiceOverInitialPosition(b, preset.VoiceOverInitialFirstItem)
	load("loading Shop with a sweet spot and Initial position First item in window", sweet)
	SetVoiceOverInitialPosition(b, preset.VoiceOverInitialFocused)
	// Automatic speaking reads from the sweet spot to the end.
	SetVoiceOverAutoSpeak(b, true)
	load("loading Shop with a sweet spot and automatic speaking on", []string{"Shop", "web content",
		"Fresh fruit daily. Order today.", "Logo", "image", "list", "2 items",
		"bullet", "Apples", "1 of 2", "bullet", "Pears", "2 of 2", "Top", "link", "Go", "button"})
	SetVoiceOverAutoSpeak(b, false)

	// NVDA, its browse mode allowed, says the same with and without the
	// sweet spot.
	SetNVDAModes(b, nil)
	browseStep(t, b, goTo(srv.URL+"/other"))
	without, _, _ := browseStep(t, b, goTo(srv.URL+"/other"))
	with, vo, _ := browseStep(t, b, goTo(srv.URL+"/"))
	if len(without) == 0 || !reflect.DeepEqual(with, without) || !reflect.DeepEqual(vo, sweet) {
		t.Errorf("NVDA with a sweet spot %q, without %q, want the same (VoiceOver %q, want %q)", with, without, vo, sweet)
	}
}

// A page whose image takes 2.5 s has VoiceOver, at its default "While a
// webpage loads" (Speak Progress), say "<N> percent loaded" about once a
// second before the title and "web content", each cut off by what comes
// next; Play Tone plays "(sound: page loading tone)" instead (a sound, not
// cut off); Do Nothing says neither. A fast page says nothing extra, and
// NVDA's feed gets none of it.
func TestE2EVoiceOverPageLoadProgress(t *testing.T) {
	e2e(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/img":
			time.Sleep(2500 * time.Millisecond)
			w.Header().Set("Cache-Control", "no-store")
			w.Header().Set("Content-Type", "image/svg+xml")
			_, _ = w.Write([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="20"/>`))
		case "/data":
			time.Sleep(2500 * time.Millisecond)
			_, _ = w.Write([]byte("ok"))
		case "/fetch":
			w.Header().Set("Content-Type", "text/html")
			_, _ = w.Write([]byte(`<!doctype html><title>Slow</title><p>Slow page</p><img src="/img" alt="Pic"><script>fetch("/data")</script>`))
		case "/slow":
			w.Header().Set("Content-Type", "text/html")
			_, _ = w.Write([]byte(`<!doctype html><title>Slow</title><p>Slow page</p><img src="/img" alt="Pic">`))
		default:
			w.Header().Set("Content-Type", "text/html")
			_, _ = w.Write([]byte(`<!doctype html><title>Fast</title><p>Fast page</p>`))
		}
	}))
	t.Cleanup(srv.Close)
	b := openAnnouncing(t, srv, "/fast")
	SetNVDAModes(b, []action.NVDAMode{action.NVDAModeFocus})
	load := func(path string) []preset.Announcement {
		t.Helper()
		do(t, b, goTo(srv.URL+path))
		time.Sleep(200 * time.Millisecond)
		said := TakeAnnouncements(b)
		if nvda := preset.NVDASaid(said); len(nvda) != 0 {
			t.Errorf("loading %s: NVDA %q, want nothing", path, nvda)
		}
		var vo []preset.Announcement
		for _, a := range said {
			if a.VoiceOver {
				vo = append(vo, a)
			}
		}
		return vo
	}
	// checkLoad checks VoiceOver said what progress accepts, at least
	// twice, then the title and "web content", the progress cut off
	// (unless it is a sound) and the rest not.
	checkLoad := func(what string, vo []preset.Announcement, progress func(string) bool, cut bool) {
		t.Helper()
		n := len(vo) - 2
		if n < 2 || vo[n].Text != "Slow" || vo[n+1].Text != "web content" || vo[n].VoiceOverCutOff || vo[n+1].VoiceOverCutOff {
			t.Errorf("%s: VoiceOver %+v, want progress, then the title and \"web content\"", what, vo)
			return
		}
		for _, a := range vo[:n] {
			if !progress(a.Text) || a.VoiceOverCutOff != cut {
				t.Errorf("%s: progress %q (cut off %v), want cut off %v", what, a.Text, a.VoiceOverCutOff, cut)
			}
		}
	}
	percent := regexp.MustCompile(`^[0-9]{1,3} percent loaded$`)

	if vo := load("/fast"); len(vo) != 2 || vo[0].Text != "Fast" || vo[1].Text != "web content" {
		t.Errorf("fast load: VoiceOver %+v, want the title and \"web content\" alone", vo)
	}
	checkLoad("slow load", load("/slow"), percent.MatchString, true)

	// A fetch still pending at the load event keeps the progress below 100%.
	fetched := load("/fetch")
	checkLoad("pending fetch", fetched, percent.MatchString, true)
	for _, a := range fetched {
		if a.Text == "100 percent loaded" {
			t.Errorf("pending fetch: VoiceOver %q, want under 100 percent while the fetch is pending", a.Text)
		}
	}
	SetVoiceOverPageLoading(b, preset.VoiceOverPageLoadingPlayTone)
	checkLoad("slow load, Play Tone", load("/slow"), func(s string) bool { return s == "(sound: page loading tone)" }, false)
	if vo := load("/fast"); len(vo) != 2 {
		t.Errorf("fast load, Play Tone: VoiceOver %+v, want the title and \"web content\" alone", vo)
	}

	SetVoiceOverPageLoading(b, preset.VoiceOverPageLoadingDoNothing)
	if vo := load("/slow"); len(vo) != 2 || vo[0].Text != "Slow" || vo[1].Text != "web content" {
		t.Errorf("slow load, Do Nothing: VoiceOver %+v, want the title and \"web content\" alone", vo)
	}

	// With NVDA free to enter browse mode on the page load (default modes),
	// VoiceOver, a separate program, is unaffected: its progress, each cut
	// off by the next and the load, then the title and "web content".
	SetVoiceOverPageLoading(b, "")
	SetNVDAModes(b, nil)
	do(t, b, nvdaMode(action.NVDAModeFocus))
	TakeAnnouncements(b)
	do(t, b, goTo(srv.URL+"/slow"))
	time.Sleep(200 * time.Millisecond)
	var vo []preset.Announcement
	for _, a := range TakeAnnouncements(b) {
		if a.VoiceOver {
			vo = append(vo, a)
		}
	}
	if len(vo) < 4 {
		t.Fatalf("browse mode at the load: VoiceOver %+v, want at least two progress utterances, the title and \"web content\"", vo)
	}
	if end := vo[len(vo)-2:]; end[0].Text != "Slow" || end[1].Text != "web content" || end[0].VoiceOverCutOff || end[1].VoiceOverCutOff {
		t.Errorf("browse mode at the load: VoiceOver ends %+v, want the title and \"web content\", not cut off", end)
	}
	for _, a := range vo[:len(vo)-2] {
		if !percent.MatchString(a.Text) || !a.VoiceOverCutOff {
			t.Errorf("browse mode at the load: VoiceOver %q (cut off %v), want progress, cut off", a.Text, a.VoiceOverCutOff)
		}
	}
}

// Chrome's own keys, which NVDA binds nowhere and lets through to Chrome
// (browserkeys.go): Alt+ArrowLeft and Alt+ArrowRight go back and forward,
// F5 reloads, each heard as the page load NVDA meets (a revisit starting
// where the cursor was left); the tab keys switch tabs as tabSwitch and
// tabClose do. A page's keydown can cancel back and reload, not the tab
// keys; in input help the key is only named; passed through (NVDA+F2) it
// reaches Chrome; asleep, the page loads unheard until NVDA wakes.
func TestE2EBrowserKeys(t *testing.T) {
	e2e(t)
	srv := liveServer(t)
	b := openAnnouncing(t, srv, "/blank")
	browseStep(t, b, goTo(srv.URL+"/doc"))
	browseStep(t, b, press("Control+Home"), press("ArrowDown"))
	// Following a link to /spaces, the cursor left on /doc's second line.
	browseStep(t, b, js(`document.body.insertAdjacentHTML('beforeend', '<a id="away" href="/spaces">Away</a>')`))
	browseStep(t, b, js(`document.getElementById('away').click()`), action.Action{Type: action.TypeWait, Data: action.Wait{Milliseconds: 300}})
	if !strings.HasSuffix(b.active.URL(), "/spaces") {
		t.Fatalf("following the link: at %s", b.active.URL())
	}

	nvda, vo, results := browseStep(t, b, press("Alt+ArrowLeft"))
	if want := append([]string{"Doc"}, append([]string{"main landmark"}, docSayAll[4:]...)...); !reflect.DeepEqual(nvda, want) || !reflect.DeepEqual(vo, []string{"Doc", "web content"}) {
		t.Errorf("Alt+ArrowLeft: NVDA %q, VoiceOver %q, want NVDA %q, VoiceOver Doc, web content", nvda, vo, want)
	}
	if !strings.HasSuffix(b.active.URL(), "/doc") || len(results) != 1 || !strings.Contains(results[0], `Chrome went back to "Doc"`) {
		t.Errorf("Alt+ArrowLeft: at %s, results %q", b.active.URL(), results)
	}
	_, _, results = browseStep(t, b, press("Alt+ArrowRight"))
	if !strings.HasSuffix(b.active.URL(), "/spaces") || len(results) != 1 || !strings.Contains(results[0], `Chrome went forward to "Spaces"`) {
		t.Errorf("Alt+ArrowRight: at %s, results %q", b.active.URL(), results)
	}
	if _, _, results = browseStep(t, b, press("Alt+ArrowRight")); len(results) != 1 || !strings.Contains(results[0], "no next page") {
		t.Errorf("Alt+ArrowRight at the end of the history: results %q", results)
	}
	browseStep(t, b, press("Alt+ArrowLeft"))

	// F5: a new document, read from the cursor as on any reload.
	browseStep(t, b, js(`window.marker = 1`))
	nvda, _, results = browseStep(t, b, press("F5"))
	if v, _ := b.active.Evaluate(`() => window.marker === undefined`); v != true {
		t.Errorf("F5 didn't reload the page")
	}
	if len(nvda) < 2 || nvda[0] != "Doc" || len(results) != 1 || !strings.Contains(results[0], `Chrome reloaded "Doc"`) {
		t.Errorf("F5: NVDA %q, results %q, want the page load", nvda, results)
	}

	// Passed through (NVDA+F2), the key reaches Chrome all the same.
	browseStep(t, b, js(`window.marker = 1`), press("NVDA+F2"))
	_, _, results = browseStep(t, b, press("F5"))
	if v, _ := b.active.Evaluate(`() => window.marker === undefined`); v != true || len(results) != 1 || !strings.Contains(results[0], "passed this key") || !strings.Contains(results[0], `Chrome reloaded "Doc"`) {
		t.Errorf("F5 passed through: reloaded %v, results %q", v, results)
	}

	// The page cancels Alt+ArrowLeft and F5: Chrome stays put. It can't
	// cancel Control+Tab (reserved).
	browseStep(t, b, js(`window.marker = 1; addEventListener('keydown', (e) => { if ((e.altKey && e.key === 'ArrowLeft') || e.key === 'F5' || e.key === 'Tab') e.preventDefault() })`))
	nvda, _, results = browseStep(t, b, press("Alt+ArrowLeft"), press("F5"))
	if v, _ := b.active.Evaluate(`() => window.marker === 1`); v != true || !strings.HasSuffix(b.active.URL(), "/doc") {
		t.Errorf("cancelled keys: at %s, reloaded or gone", b.active.URL())
	}
	if len(nvda) != 0 || len(results) != 2 || !strings.Contains(results[0], "cancelled Alt+ArrowLeft") || !strings.Contains(results[1], "cancelled F5") {
		t.Errorf("cancelled keys: NVDA %q, results %q", nvda, results)
	}

	// A focused frame's handler cancels F5 as well: its keydown doesn't
	// reach the top window, but Chrome asks the focused frame.
	if _, err := b.active.Evaluate(`() => new Promise((resolve) => {
	  const f = document.createElement('iframe');
	  f.id = 'cancelframe';
	  f.srcdoc = '<input id="i" onkeydown="if (event.key===\'F5\') event.preventDefault()">';
	  f.onload = () => { f.contentDocument.getElementById('i').focus(); resolve(true); };
	  document.body.appendChild(f);
	})`); err != nil {
		t.Fatal(err)
	}
	_, _, results = browseStep(t, b, press("F5"))
	if v, _ := b.active.Evaluate(`() => window.marker === 1`); v != true || len(results) != 1 || !strings.Contains(results[0], "cancelled F5") {
		t.Errorf("F5 cancelled in a frame: reloaded %v, results %q", v, results)
	}
	_, _ = b.active.Evaluate(`() => { document.getElementById('cancelframe').remove(); document.activeElement.blur() }`)
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse))

	// Input help: the key is named, nothing else happens.
	browseStep(t, b, press("NVDA+1"))
	nvda, _, results = browseStep(t, b, press("Alt+ArrowLeft"))
	if !reflect.DeepEqual(nvda, []string{"alt plus left arrow"}) || !strings.HasSuffix(b.active.URL(), "/doc") || len(results) != 1 || !strings.Contains(results[0], "described this key") {
		t.Errorf("Alt+ArrowLeft in input help: NVDA %q, at %s, results %q", nvda, b.active.URL(), results)
	}
	browseStep(t, b, press("NVDA+1"))

	// The tab keys, as TestE2ETabSwitchNVDA's tabSwitch: back in the first
	// tab (Control+Tab wrapping round), the mode's sound, "Doc document"
	// and the cursor's line.
	browseStep(t, b, press("Control+Home"), press("ArrowDown"), press("ArrowDown"))
	line, _, _ := browseStep(t, b, press("ArrowDown"))
	browseStep(t, b, action.Action{Type: action.TypeTabOpen, Data: action.TabOpen{}}, goTo(srv.URL+"/paras"), nvdaMode(action.NVDAModeFocus))
	nvda, vo, results = browseStep(t, b, press("Control+Tab"))
	if want := append([]string{"(sound: browse mode)", "Doc", "document"}, line...); !reflect.DeepEqual(nvda, want) || !reflect.DeepEqual(vo, []string{"Doc", "web content"}) {
		t.Errorf("Control+Tab: NVDA %q, VoiceOver %q, want NVDA %q, VoiceOver Doc, web content", nvda, vo, want)
	}
	if len(results) != 1 || !strings.Contains(results[0], `Chrome switched to tab 1 of 2, "Doc"`) {
		t.Errorf("Control+Tab: results %q", results)
	}
	if _, _, results = browseStep(t, b, press("Control+1")); len(results) != 1 || !strings.Contains(results[0], "already the active tab") {
		t.Errorf("Control+1 on tab 1: results %q", results)
	}
	if _, _, results = browseStep(t, b, press("Control+9")); len(results) != 1 || !strings.Contains(results[0], "switched to tab 2 of 2") {
		t.Errorf("Control+9: results %q", results)
	}
	if _, _, results = browseStep(t, b, press("Control+W")); len(results) != 1 || !strings.Contains(results[0], "Chrome closed tab 2; now on tab 1 of 1") || len(b.context.Pages()) != 1 {
		t.Errorf("Control+W: results %q, %d tabs", results, len(b.context.Pages()))
	}
	if _, _, results = browseStep(t, b, press("Control+W")); len(results) != 1 || !strings.Contains(results[0], "only tab") || len(b.context.Pages()) != 1 {
		t.Errorf("Control+W on the only tab: results %q, %d tabs", results, len(b.context.Pages()))
	}

	// Asleep, Control+Shift+R (which the page doesn't cancel) reloads,
	// ignoring the cache, unheard; waking, NVDA meets the new document.
	browseStep(t, b, press("NVDA+Shift+S"))
	if nvda, _, results = browseStep(t, b, press("Control+Shift+R")); len(nvda) != 0 || len(results) != 1 || !strings.Contains(results[0], "ignoring its cache") {
		t.Errorf("Control+Shift+R asleep: NVDA %q, results %q, want silence", nvda, results)
	}
	if v, _ := b.active.Evaluate(`() => window.marker === undefined`); v != true {
		t.Errorf("Control+Shift+R didn't reload the page")
	}
	if nvda, _, _ = browseStep(t, b, press("NVDA+Shift+S")); len(nvda) < 2 || nvda[0] != "Sleep mode off" || !slices.Contains(nvda, "Doc") {
		t.Errorf("waking after the reload: NVDA %q, want Sleep mode off and the page load", nvda)
	}

	// Chrome's Mac keys, for the VoiceOver user (NVDA kept in focus mode):
	// Command+[ goes back, heard as VoiceOver's page load, the title then
	// "web content"; Command+R reloads; Command+Option+ArrowRight switches
	// tab and Command+W closes one, heard as VoiceOver's tab switch.
	SetNVDAModes(b, []action.NVDAMode{action.NVDAModeFocus})
	browseStep(t, b, nvdaMode(action.NVDAModeFocus), goTo(srv.URL+"/spaces"))
	nvda, vo, results = browseStep(t, b, press("Meta+BracketLeft"))
	if want := []string{"Doc", "web content"}; !reflect.DeepEqual(vo, want) || len(nvda) != 0 {
		t.Errorf("Meta+BracketLeft: NVDA %q, VoiceOver %q, want NVDA nothing, VoiceOver %q", nvda, vo, want)
	}
	if !strings.HasSuffix(b.active.URL(), "/doc") || len(results) != 1 || !strings.Contains(results[0], `Chrome went back to "Doc"`) {
		t.Errorf("Meta+BracketLeft: at %s, results %q", b.active.URL(), results)
	}
	// Command+ArrowLeft in a text field is the field's (Chrome's delayed
	// shortcut): the page stays, and the caret goes to the line's start, as
	// macOS's moveToLeftEndOfLine: does it on every host.
	browseStep(t, b, js(`document.body.insertAdjacentHTML('beforeend', '<input id="macfield" value="some text">'); const f = document.getElementById('macfield'); f.focus(); f.setSelectionRange(9, 9)`))
	caret := func() string {
		v, _ := b.active.Evaluate(`() => document.getElementById('macfield').selectionStart`)
		return fmt.Sprint(v)
	}
	if _, _, results = browseStep(t, b, press("Meta+ArrowLeft")); !strings.HasSuffix(b.active.URL(), "/doc") || slices.ContainsFunc(results, func(r string) bool { return strings.Contains(r, "Chrome went") }) {
		t.Errorf("Meta+ArrowLeft in a text field: at %s, results %q, want the page kept", b.active.URL(), results)
	}
	if c := caret(); c != "0" {
		t.Errorf("Meta+ArrowLeft in a text field: caret at %v, want 0", c)
	}
	// Option+ArrowRight moves by word there (moveWordRight:), where
	// Alt+ArrowRight would be Chrome's forward; a keydown calling
	// preventDefault cancels the move.
	if _, _, results = browseStep(t, b, press("Option+ArrowRight")); !strings.HasSuffix(b.active.URL(), "/doc") || len(results) != 0 {
		t.Errorf("Option+ArrowRight in a text field: at %s, results %q, want the page kept", b.active.URL(), results)
	}
	if c := caret(); c != "4" {
		t.Errorf("Option+ArrowRight in a text field: caret at %v, want 4", c)
	}
	browseStep(t, b, js(`document.getElementById('macfield').addEventListener('keydown', (e) => { if (e.altKey) e.preventDefault() })`))
	browseStep(t, b, press("Option+ArrowRight"))
	if c := caret(); c != "4" {
		t.Errorf("Option+ArrowRight cancelled by the page: caret at %v, want 4", c)
	}
	// Command is accepted as a spelling of Meta (an unknown key fails the
	// step); Command+A selects all in a field, as selectAll: does.
	browseStep(t, b, press("Command+a"))
	if v, _ := b.active.Evaluate(`() => { const f = document.getElementById('macfield'); return f.selectionStart === 0 && f.selectionEnd === 9 }`); v != true {
		t.Errorf("Command+a in a text field: not all selected")
	}
	// Option+ArrowDown / ArrowUp move by paragraph (moveForward: +
	// moveToEndOfParagraph:), Option+Delete deletes the next word, and
	// Shift+Option+Backspace the previous one, as on a Mac.
	browseStep(t, b, js(`document.body.insertAdjacentHTML('beforeend', '<textarea id="macarea">one two\nthree four</textarea>'); const f = document.getElementById('macarea'); f.focus(); f.setSelectionRange(4, 4)`))
	area := func() string {
		v, _ := b.active.Evaluate(`() => { const f = document.getElementById('macarea'); return f.selectionStart + ':' + f.value }`)
		return fmt.Sprint(v)
	}
	browseStep(t, b, press("Option+ArrowDown"))
	if got := area(); got != "7:one two\nthree four" {
		t.Errorf("Option+ArrowDown: %q, want the caret at the paragraph's end (7)", got)
	}
	browseStep(t, b, press("Option+ArrowUp"))
	if got := area(); got != "0:one two\nthree four" {
		t.Errorf("Option+ArrowUp: %q, want the caret at the paragraph's start (0)", got)
	}
	browseStep(t, b, press("Option+Delete"))
	if got := area(); got != "0: two\nthree four" {
		t.Errorf("Option+Delete: %q, want the next word deleted", got)
	}
	browseStep(t, b, js(`document.getElementById('macarea').setSelectionRange(4, 4)`), press("Shift+Option+Backspace"))
	if got := area(); got != "1: \nthree four" {
		t.Errorf("Shift+Option+Backspace: %q, want the word before the caret deleted", got)
	}
	_, _ = b.active.Evaluate(`() => document.activeElement.blur()`)
	browseStep(t, b, js(`window.marker = 1`))
	_, vo, results = browseStep(t, b, press("Meta+r"))
	if v, _ := b.active.Evaluate(`() => window.marker === undefined`); v != true || len(results) != 1 || !strings.Contains(results[0], `Chrome reloaded "Doc"`) {
		t.Errorf("Meta+r: reloaded %v, results %q", v, results)
	}
	if want := []string{"Doc", "web content"}; !reflect.DeepEqual(vo, want) {
		t.Errorf("Meta+r: VoiceOver %q, want %q", vo, want)
	}
	browseStep(t, b, action.Action{Type: action.TypeTabOpen, Data: action.TabOpen{}}, goTo(srv.URL+"/paras"))
	_, vo, results = browseStep(t, b, press("Meta+Alt+ArrowRight"))
	if want := []string{"Doc", "web content"}; !reflect.DeepEqual(vo, want) || len(results) != 1 || !strings.Contains(results[0], `Chrome switched to tab 1 of 2, "Doc"`) {
		t.Errorf("Meta+Alt+ArrowRight: VoiceOver %q, results %q, want VoiceOver %q", vo, results, want)
	}
	_, vo, results = browseStep(t, b, press("Meta+w"))
	if want := []string{"Paras", "web content"}; !reflect.DeepEqual(vo, want) || len(results) != 1 || !strings.Contains(results[0], "Chrome closed tab 1; now on tab 1 of 1") || len(b.context.Pages()) != 1 {
		t.Errorf("Meta+w: VoiceOver %q, results %q, %d tabs, want VoiceOver %q", vo, results, len(b.context.Pages()), want)
	}
}
