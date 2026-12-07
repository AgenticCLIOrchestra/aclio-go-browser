package session

import (
	"reflect"
	"strings"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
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
// stays in focus mode, where VoiceOver, on, says the title and "HTML
// content".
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
	if len(vo) != 0 {
		t.Errorf("VoiceOver said %q in browse mode", vo)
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
	if want := []string{"Doc", "HTML content"}; !reflect.DeepEqual(vo, want) {
		t.Errorf("loading /doc in focus mode: VoiceOver %q, want %q", vo, want)
	}
	if got := NVDAMode(b); got != action.NVDAModeFocus {
		t.Errorf("mode = %q, want focus", got)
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
// sleeps once NVDA is awake and in browse mode.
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
	// A page loaded while NVDA sleeps has its first focus once NVDA is
	// awake, at the first switch to browse mode.
	browseStep(t, b, press("NVDA+Space"), press("NVDA+Shift+S"))
	browseStep(t, b, goTo(srv.URL+"/blank"))
	browseStep(t, b, press("NVDA+Shift+S"))
	if got := NVDAMode(b); got != action.NVDAModeFocus {
		t.Fatalf("after waking = %q, want focus", got)
	}
	browseStep(t, b, press("NVDA+Space"))
	if got := NVDAMode(b); got != action.NVDAModeNativeSelection {
		t.Errorf("page loaded asleep, then browse mode = %q, want native selection", got)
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
		if it == "HTML content" {
			t.Errorf("VoiceOver said the web area on a page loading with focus in a field: %q", vo)
		}
	}
	if got := NVDAMode(b); got != action.NVDAModeFocus {
		t.Errorf("mode = %q, want focus", got)
	}
}

// With NVDA kept in focus mode (a VoiceOver preset's modes), a page that
// loads without focusing an element moves VoiceOver's cursor to its web
// area, which VoiceOver says: the title, then "HTML content"; NVDA, its
// browse mode not allowed, says nothing, as before. The cursor starts over
// at the top of the new document. With the webpage summary on, VoiceOver
// counts the headings and links; with automatic speaking on, it reads the
// page from the top as VO-A does, its cursor ending on the last item.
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
	load("loading Shop", []string{"Shop", "HTML content"})
	if nvda, vo, _ := browseStep(t, b, press("VO+ArrowRight")); len(nvda) != 0 || !reflect.DeepEqual(vo, []string{"Welcome", "heading level 1"}) {
		t.Errorf("VO+ArrowRight after loading: NVDA %q, VoiceOver %q, want the first item", nvda, vo)
	}

	SetVoiceOverSpeakSummary(b, true)
	load("loading Shop with the summary on", []string{"Shop", "HTML content", "1 heading, 1 link"})
	// The summary counts only the lists the rotor includes (Web Rotor).
	SetVoiceOverWebRotor(b, []preset.VoiceOverRotorList{preset.VoiceOverRotorLinks, preset.VoiceOverRotorImages})
	load("loading Shop with the summary on and the rotor without Headings", []string{"Shop", "HTML content", "1 link"})
	SetVoiceOverWebRotor(b, nil)
	SetVoiceOverSpeakSummary(b, false)

	SetVoiceOverAutoSpeak(b, true)
	load("loading Shop with automatic speaking on", []string{"Shop", "HTML content",
		"Welcome", "heading level 1", "Fresh fruit daily. Order today.", "Logo", "image", "list", "2 items",
		"bullet", "Apples", "1 of 2", "bullet", "Pears", "2 of 2", "Top", "link", "Go", "button"})
	if _, vo, results := browseStep(t, b, press("VO+ArrowRight")); !reflect.DeepEqual(vo, []string{voSoundBoundary}) || len(results) != 1 || !strings.Contains(results[0], "last item") {
		t.Errorf("VO+ArrowRight after reading the page: VoiceOver %q, result %q, want the cursor on the last item", vo, results)
	}
}
