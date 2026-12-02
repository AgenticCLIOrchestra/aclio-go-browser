package session

import (
	"reflect"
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
// stays in focus mode.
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
	nvda, _, _ = browseStep(t, b, goTo(srv.URL+"/doc"))
	if want := []string{"(sound: focus mode)", "Doc", "document"}; !reflect.DeepEqual(nvda, want) {
		t.Errorf("loading /doc with browse mode off on load: NVDA %q, want %q", nvda, want)
	}
	if got := NVDAMode(b); got != action.NVDAModeFocus {
		t.Errorf("mode = %q, want focus", got)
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
	nvda, _, _ := browseStep(t, b, goTo(srv.URL+"/autofocus"))
	for _, it := range nvda {
		if it == "Doc" || it == "Autofocus" {
			t.Errorf("said the title on a page loading with focus in a field: %q", nvda)
		}
	}
	if got := NVDAMode(b); got != action.NVDAModeFocus {
		t.Errorf("mode = %q, want focus", got)
	}
}
