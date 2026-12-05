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
	if got, want := NVDAReportFocus(nil, quiet, item), []string{"Apple", "list item"}; !reflect.DeepEqual(got, want) {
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

// reportDetails, reportLinkType and reportAriaDescription each leave out
// only their words when off; the defaults keep them.
func TestNVDAAnnotationSettings(t *testing.T) {
	noDetails := with(func(s *NVDASettings) { s.ReportDetails = false })
	noLinkType := with(func(s *NVDASettings) { s.ReportLinkType = false })
	noAria := with(func(s *NVDASettings) { s.ReportAriaDescription = false })
	noDesc := with(func(s *NVDASettings) { s.ReportObjectDescriptions = false })
	eq := func(label string, got, want []string) {
		t.Helper()
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s = %q, want %q", label, got, want)
		}
	}

	// reportDetails: "has comment" / "has foot note" / "has details",
	// focus, NVDA+Tab, the mouse and browse mode alike.
	btn := &FocusedElement{Role: ptr("button"), Name: ptr("Save"), NodeID: 1, AXState: AXState{Details: []string{"comment", "doc-footnote", ""}}}
	eq("details, focus", AnnounceNVDA(nil, nil, btn, nil), []string{"Save", "button", "has comment", "has foot note", "has details"})
	eq("details off, focus", AnnounceNVDA(nil, noDetails, btn, nil), []string{"Save", "button"})
	eq("details off, NVDA+Tab", NVDAReportFocus(nil, noDetails, btn), []string{"Save", "button"})
	eq("details off, mouse", NVDAMouseObject(nil, noDetails, btn), []string{"button"})
	field := BrowseField{Role: "button", Name: "Save", Content: "Save", AXState: AXState{Details: []string{"comment"}}}
	eq("details, browse", NVDABrowseEnter(nil, nil, field, BrowseCaret), []string{"button", "has comment", "Save"})
	eq("details off, browse", NVDABrowseEnter(nil, noDetails, field, BrowseCaret), []string{"button", "Save"})
	group := BrowseField{Role: "group", Name: "Note", NameExplicit: true, AXState: AXState{Details: []string{"comment"}}}
	eq("details off, container", NVDABrowseEnter(nil, noDetails, group, BrowseCaret), []string{"Note", "grouping"})
	cell := BrowseField{Role: "cell", Content: "5", Cell: &BrowseTableCell{Row: 1, Column: 1, Table: 1}, AXState: AXState{Details: []string{"comment"}}}
	got, _ := NVDABrowseCell(nil, noDetails, cell, NVDATableCellState{})
	eq("details off, cell", got, []string{"row 1", "column 1"})

	// reportLinkType: "same page", NVDA+Tab and the Elements List too.
	link := BrowseField{Role: "link", Name: "terms", Content: "terms", AXState: AXState{SamePage: true, Visited: true}}
	eq("link type, browse", NVDABrowseEnter(nil, nil, link, BrowseCaret), []string{"visited", "same page", "link", "terms"})
	eq("link type off, browse", NVDABrowseEnter(nil, noLinkType, link, BrowseCaret), []string{"visited", "link", "terms"})
	if got, want := NVDAElementsListLabel(nil, nil, "link", link, "terms"), "terms; visited same page"; got != want {
		t.Errorf("elements list = %q, want %q", got, want)
	}
	if got, want := NVDAElementsListLabel(nil, noLinkType, "link", link, "terms"), "terms; visited"; got != want {
		t.Errorf("elements list, link type off = %q, want %q", got, want)
	}
	focusLink := &FocusedElement{Role: ptr("link"), Name: ptr("terms"), NodeID: 2, AXState: AXState{SamePage: true}}
	eq("link type off, NVDA+Tab", NVDAReportFocus(nil, noLinkType, focusLink), []string{"terms", "link"})

	// reportAriaDescription: by line and in say all, an aria-description is
	// read only with it; quick navigation reads it with
	// reportObjectDescriptions either way. Another source's isn't changed.
	aria := BrowseField{Role: "button", Name: "Save", Content: "Save", Description: "Saves the draft", AXState: AXState{AriaDescription: true}}
	eq("aria-description, line", NVDABrowseEnter(nil, nil, aria, BrowseCaret), []string{"button", "Saves the draft", "Save"})
	eq("aria-description off, line", NVDABrowseEnter(nil, noAria, aria, BrowseCaret), []string{"button", "Save"})
	eq("aria-description off, quick nav", NVDABrowseEnter(nil, noAria, aria, BrowseQuickNav), []string{"Save", "button", "Saves the draft"})
	eq("aria-description and descriptions off, quick nav",
		NVDABrowseEnter(nil, with(func(s *NVDASettings) { s.ReportAriaDescription, s.ReportObjectDescriptions = false, false }), aria, BrowseQuickNav),
		[]string{"Save", "button"})
	described := aria
	described.AriaDescription = false
	eq("aria-describedby, aria-description off, line", NVDABrowseEnter(nil, noAria, described, BrowseCaret), []string{"button", "Saves the draft", "Save"})
	// On focus, an aria-description is spoken even with descriptions off.
	focused := &FocusedElement{Role: ptr("button"), Name: ptr("Save"), NodeID: 3, Description: ptr("Saves the draft"), AXState: AXState{AriaDescription: true}}
	eq("aria-description, focus", AnnounceNVDA(nil, nil, focused, nil), []string{"Save", "button", "Saves the draft"})
	eq("aria-description off, focus", AnnounceNVDA(nil, noAria, focused, nil), []string{"Save", "button", "Saves the draft"})
	eq("descriptions off, aria-description, focus", AnnounceNVDA(nil, noDesc, focused, nil), []string{"Save", "button", "Saves the draft"})
	eq("descriptions and aria-description off, focus",
		AnnounceNVDA(nil, with(func(s *NVDASettings) { s.ReportAriaDescription, s.ReportObjectDescriptions = false, false }), focused, nil),
		[]string{"Save", "button"})
	other := *focused
	other.AriaDescription = false
	eq("descriptions off, aria-describedby, focus", AnnounceNVDA(nil, noDesc, &other, nil), []string{"Save", "button"})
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
