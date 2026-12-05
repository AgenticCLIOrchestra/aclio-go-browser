package preset

import (
	"reflect"
	"strings"
	"testing"
)

// with is NVDA's defaults changed by set.
func with(set func(*NVDASettings)) *NVDASettings {
	s := NVDADefaults()
	set(&s)
	return &s
}

// A field whose document formatting setting is off is layout in browse
// mode: read as its content alone. Articles are, by NVDA's default.
func TestNVDABrowseCategorySettings(t *testing.T) {
	for _, c := range []struct {
		name string
		s    *NVDASettings
		f    BrowseField
		want BrowseCategory
	}{
		{"article by default", nil, BrowseField{Role: "article"}, BrowseLayout},
		{"article reported", with(func(s *NVDASettings) { s.ReportArticles = true }), BrowseField{Role: "article"}, BrowseContainer},
		{"link", nil, BrowseField{Role: "link"}, BrowseSingleLine},
		{"link off", with(func(s *NVDASettings) { s.ReportLinks = false }), BrowseField{Role: "link"}, BrowseLayout},
		{"heading off", with(func(s *NVDASettings) { s.ReportHeadings = false }), BrowseField{Role: "heading"}, BrowseLayout},
		{"graphic off", with(func(s *NVDASettings) { s.ReportGraphics = false }), BrowseField{Role: "img", Name: "Logo"}, BrowseLayout},
		{"list off", with(func(s *NVDASettings) { s.ReportLists = false }), BrowseField{Role: "list"}, BrowseLayout},
		{"list box with lists off", with(func(s *NVDASettings) { s.ReportLists = false }), BrowseField{Role: "listbox"}, BrowseSingleLine},
		{"table off", with(func(s *NVDASettings) { s.ReportTables = false }), BrowseField{Role: "table"}, BrowseLayout},
		{"block quote off", with(func(s *NVDASettings) { s.ReportBlockQuotes = false }), BrowseField{Role: "blockquote"}, BrowseLayout},
		{"grouping off", with(func(s *NVDASettings) { s.ReportGroupings = false }), BrowseField{Role: "group", Name: "Address"}, BrowseLayout},
		{"landmark off", with(func(s *NVDASettings) { s.ReportLandmarks = false }), BrowseField{Role: "main"}, BrowseLayout},
		{"region off", with(func(s *NVDASettings) { s.ReportLandmarks = false }), BrowseField{Role: "region", Name: "News"}, BrowseLayout},
		{"named form off", with(func(s *NVDASettings) { s.ReportLandmarks = false }), BrowseField{Role: "form", Name: "Login"}, BrowseLayout},
		{"figure off", with(func(s *NVDASettings) { s.ReportFigures = false }), BrowseField{Role: "figure"}, BrowseLayout},
		{"frame", nil, BrowseField{Role: "iframe"}, BrowseContainer},
		{"frame off", with(func(s *NVDASettings) { s.ReportFrames = false }), BrowseField{Role: "iframe"}, BrowseLayout},
		{"highlight off", with(func(s *NVDASettings) { s.ReportHighlight = false }), BrowseField{Role: "mark"}, BrowseLayout},
	} {
		if got := NVDABrowseCategory(c.s, c.f); got != c.want {
			t.Errorf("%s: %v, want %v", c.name, got, c.want)
		}
	}
	// A layout field says nothing on entry or exit.
	off := with(func(s *NVDASettings) { s.ReportLinks = false })
	if got := NVDABrowseEnter(nil, off, BrowseField{Role: "link", Name: "terms", Content: "terms"}, BrowseCaret); got != nil {
		t.Errorf("link with links off = %q, want nothing", got)
	}
	if got := NVDABrowseExit(nil, nil, BrowseField{Role: "article"}); got != nil {
		t.Errorf("out of article by default = %q, want nothing", got)
	}
	if got, want := NVDABrowseExit(nil, with(func(s *NVDASettings) { s.ReportArticles = true }), BrowseField{Role: "article"}), []string{"out of article"}; !reflect.DeepEqual(got, want) {
		t.Errorf("out of article = %q, want %q", got, want)
	}
}

// Off, an element's description, keyboard shortcut and position aren't
// spoken; with landmarks off, neither are the landmarks focus moves into.
func TestAnnounceNVDASettings(t *testing.T) {
	item := &FocusedElement{Role: ptr("option"), Name: ptr("Apple"), NodeID: 3, PosInSet: ptr(1), SetSize: ptr(3),
		Description: ptr("Red fruit"), AXState: AXState{Selected: ptr(true), KeyShortcuts: ptr("Alt+A")}}
	if got, want := AnnounceNVDA(nil, nil, item, nil), []string{"Apple", "Red fruit", "Alt+A", "1 of 3"}; !reflect.DeepEqual(got, want) {
		t.Errorf("defaults = %q, want %q", got, want)
	}
	quiet := with(func(s *NVDASettings) {
		s.ReportObjectDescriptions, s.ReportKeyboardShortcuts, s.ReportPositionInfo = false, false, false
	})
	if got, want := AnnounceNVDA(nil, quiet, item, nil), []string{"Apple"}; !reflect.DeepEqual(got, want) {
		t.Errorf("all off = %q, want %q", got, want)
	}
	if got, want := NVDAReportFocus(nil, quiet, item), []string{"Apple", "list item", "focused", "selected"}; !reflect.DeepEqual(got, want) {
		t.Errorf("NVDA+Tab, all off = %q, want %q", got, want)
	}
	heading := &FocusedElement{Role: ptr("heading"), Name: ptr("Intro"), NodeID: 4, AXState: AXState{Level: ptr(2)}}
	if got := AnnounceNVDA(nil, quiet, heading, nil); strings.Contains(strings.Join(got, " "), "level") {
		t.Errorf("focused heading with position off = %q, want no level", got)
	}

	link := &FocusedElement{Role: ptr("link"), Name: ptr("Home"), NodeID: 9,
		Context: []ContextItem{{Role: "navigation", Name: "Primary"}, {Role: "region", Name: "News", Description: "Today"}}}
	if got, want := AnnounceNVDA(nil, nil, link, nil), []string{"Primary", "navigation landmark", "News", "region", "Today", "Home", "link"}; !reflect.DeepEqual(got, want) {
		t.Errorf("defaults = %q, want %q", got, want)
	}
	if got, want := AnnounceNVDA(nil, with(func(s *NVDASettings) { s.ReportLandmarks = false }), link, nil), []string{"Home", "link"}; !reflect.DeepEqual(got, want) {
		t.Errorf("landmarks off = %q, want %q", got, want)
	}
	if got, want := AnnounceNVDA(nil, with(func(s *NVDASettings) { s.ReportObjectDescriptions = false }), link, nil),
		[]string{"Primary", "navigation landmark", "News", "region", "Home", "link"}; !reflect.DeepEqual(got, want) {
		t.Errorf("descriptions off = %q, want %q", got, want)
	}
	if got := NVDAUtterances(with(func(s *NVDASettings) { s.ReportLandmarks = false }), link, nil); got != 1 {
		t.Errorf("utterances with landmarks off = %d, want 1", got)
	}
}

// A progress bar or meter has the value NVDA reads for its updates.
func TestNVDAProgressValue(t *testing.T) {
	for _, c := range []struct {
		fe    *FocusedElement
		value string
		ok    bool
	}{
		{&FocusedElement{Role: ptr("progressbar"), Value: ptr("40")}, "40", true},
		{&FocusedElement{Role: ptr("progressbar"), Value: ptr("40"), AXState: AXState{ValueText: ptr("Step 2")}}, "Step 2", true},
		{&FocusedElement{Role: ptr("meter"), Value: ptr("0.4")}, "0.4", true},
		{&FocusedElement{Role: ptr("slider"), Value: ptr("40")}, "", false},
		{&FocusedElement{Role: ptr("progressbar"), AXState: AXState{Ignored: true}}, "", false},
		{nil, "", false},
	} {
		if value, ok := NVDAProgressValue(c.fe); value != c.value || ok != c.ok {
			t.Errorf("NVDAProgressValue(%+v) = %q, %v, want %q, %v", c.fe, value, ok, c.value, c.ok)
		}
	}
}

// An unknown progress bar output is an error.
func TestValidateNVDASettings(t *testing.T) {
	p := Blind()
	p.NVDASettings = with(func(s *NVDASettings) { s.ProgressBarOutput = NVDAProgressOff })
	if err := Validate(p); err != nil {
		t.Fatalf("Validate: %v", err)
	}
	p.NVDASettings = with(func(s *NVDASettings) { s.ProgressBarOutput = "loud" })
	if err := Validate(p); err == nil || !strings.Contains(err.Error(), "ProgressBarOutput") {
		t.Errorf("Validate = %v, want a ProgressBarOutput error", err)
	}
	p.NVDASettings = with(func(s *NVDASettings) { s.ReportTableHeaders = "" })
	if err := Validate(p); err == nil || !strings.Contains(err.Error(), "ReportTableHeaders") {
		t.Errorf("Validate = %v, want a ReportTableHeaders error", err)
	}
}
