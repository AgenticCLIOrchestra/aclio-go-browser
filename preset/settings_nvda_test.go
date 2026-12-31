package preset

import (
	"reflect"
	"slices"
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
		{"deletion", nil, BrowseField{Role: "deletion"}, BrowseSingleLine},
		{"insertion", nil, BrowseField{Role: "insertion"}, BrowseSingleLine},
		{"deletion with revisions off", with(func(s *NVDASettings) { s.ReportRevisions = false }), BrowseField{Role: "deletion"}, BrowseLayout},
		{"insertion with revisions off", with(func(s *NVDASettings) { s.ReportRevisions = false }), BrowseField{Role: "insertion"}, BrowseLayout},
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
	item := &FocusedElement{Role: ptr("option"), Name: ptr("Apple"), NodeID: 3, PosInSet: ptr(1), SetSize: ptr(3), NVDAPosInSet: 1, NVDASetSize: 3,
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
		// A busy indicator is still Chromium's ROLE_SYSTEM_PROGRESSBAR, which
		// NVDA's ProgressBar overlay is keyed on.
		{&FocusedElement{Role: ptr("progressbar")}, "", true},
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
	// NVDAModifierKeys: 6 by default (the Insert keys); any one key will
	// do, none is refused (KeyboardSettingsPanel.isValid, #2871).
	if d := NVDADefaults(); d.CapsLockNVDAKey || !d.NumpadInsertNVDAKey || !d.InsertNVDAKey {
		t.Errorf("default NVDA keys: Caps Lock %v, numpad Insert %v, Insert %v; want NVDA's 6", d.CapsLockNVDAKey, d.NumpadInsertNVDAKey, d.InsertNVDAKey)
	}
	for _, keys := range [][3]bool{{true, false, false}, {false, true, false}, {false, false, true}} {
		p.NVDASettings = with(func(s *NVDASettings) {
			s.CapsLockNVDAKey, s.NumpadInsertNVDAKey, s.InsertNVDAKey = keys[0], keys[1], keys[2]
		})
		if err := Validate(p); err != nil {
			t.Errorf("Validate with NVDA keys %v: %v", keys, err)
		}
	}
	p.NVDASettings = with(func(s *NVDASettings) { s.NumpadInsertNVDAKey, s.InsertNVDAKey = false, false })
	if err := Validate(p); err == nil || !strings.Contains(err.Error(), "At least one key must be used as the NVDA key.") {
		t.Errorf("Validate with no NVDA key = %v, want the refusal", err)
	}
	// A profile that leaves none is refused too; one that overrides a key
	// overrides the three (keyboard.NVDAModifierKeys is one setting).
	p.NVDASettings = with(func(s *NVDASettings) {
		off := NVDADefaults()
		off.NumpadInsertNVDAKey, off.InsertNVDAKey = false, false
		s.Profiles = []NVDAProfile{{Name: "none", Settings: off, Override: []string{"InsertNVDAKey"}}}
	})
	if err := Validate(p); err == nil || !strings.Contains(err.Error(), "At least one key must be used as the NVDA key.") {
		t.Errorf("Validate with a profile leaving no NVDA key = %v, want the refusal", err)
	}
	caps := NVDADefaults()
	caps.CapsLockNVDAKey, caps.NumpadInsertNVDAKey, caps.InsertNVDAKey = true, false, false
	if got := NVDAProfileDiff(NVDADefaults(), caps); !reflect.DeepEqual(got, []string{"CapsLockNVDAKey", "NumpadInsertNVDAKey", "InsertNVDAKey"}) {
		t.Errorf("NVDAProfileDiff for the NVDA keys = %q, want the three", got)
	}
	merged := NVDADefaults()
	ApplyNVDAProfile(&merged, caps, []string{"CapsLockNVDAKey"})
	if !merged.CapsLockNVDAKey || merged.NumpadInsertNVDAKey || merged.InsertNVDAKey {
		t.Errorf("ApplyNVDAProfile with CapsLockNVDAKey: %v %v %v, want Caps Lock alone", merged.CapsLockNVDAKey, merged.NumpadInsertNVDAKey, merged.InsertNVDAKey)
	}
	// The speech dictionaries' entries: what NVDA's entry dialog takes
	// (onOk: a pattern, one that compiles, a replacement whose group
	// references the pattern has, tried with sub("test")), NVDA's seven
	// types, and a voice dictionary for one of OneCore's voices.
	p.NVDASettings = with(func(s *NVDASettings) {
		s.DefaultDictionary = []NVDASpeechDictEntry{{Pattern: "Q", Replacement: "queue"}, {Pattern: `(\w+)@(?P<host>\w+)`, Replacement: `\1 at \g<host>\n\g<0>`, Type: NVDADictRegexp}}
		s.VoiceDictionaries = map[string][]NVDASpeechDictEntry{NVDAOneCoreVoices[2]: {{Pattern: "*.txt", Replacement: "text file", Type: NVDADictUnix}}}
		s.TemporaryDictionary = []NVDASpeechDictEntry{{Pattern: "lol", Replacement: "laughing", Type: NVDADictWord, CaseSensitive: true}}
	})
	if err := Validate(p); err != nil {
		t.Errorf("Validate with dictionary entries: %v", err)
	}
	for name, c := range map[string]struct {
		set  func(*NVDASettings)
		want string
	}{
		"no pattern":   {func(s *NVDASettings) { s.DefaultDictionary = []NVDASpeechDictEntry{{Replacement: "x"}} }, "NVDASettings.DefaultDictionary[0]: A pattern is required."},
		"unknown type": {func(s *NVDASettings) { s.TemporaryDictionary = []NVDASpeechDictEntry{{Pattern: "a", Type: 7}} }, "NVDASettings.TemporaryDictionary[0]: unknown type 7"},
		"bad pattern": {func(s *NVDASettings) {
			s.DefaultDictionary = []NVDASpeechDictEntry{{Pattern: "a"}, {Pattern: "(a", Type: NVDADictRegexp}}
		}, "NVDASettings.DefaultDictionary[1]: Regular Expression error"},
		"bad group": {func(s *NVDASettings) {
			s.DefaultDictionary = []NVDASpeechDictEntry{{Pattern: "(a)", Replacement: `\2`, Type: NVDADictRegexp}}
		}, "invalid group reference 2"},
		"bad two-digit backref": {func(s *NVDASettings) {
			s.DefaultDictionary = []NVDASpeechDictEntry{{Pattern: `(a)\12`, Type: NVDADictRegexp}}
		}, "invalid group reference 12"},
		"bad escape": {func(s *NVDASettings) {
			s.DefaultDictionary = []NVDASpeechDictEntry{{Pattern: "a", Replacement: `\q`, Type: NVDADictRegexp}}
		}, `bad escape \\q`},
		"unknown group name": {func(s *NVDASettings) {
			s.DefaultDictionary = []NVDASpeechDictEntry{{Pattern: "(?P<x>a)", Replacement: `\g<y>`, Type: NVDADictRegexp}}
		}, "unknown group name 'y'"},
		"unknown voice": {func(s *NVDASettings) {
			s.VoiceDictionaries = map[string][]NVDASpeechDictEntry{"eSpeak": {{Pattern: "a"}}}
		}, `NVDASettings.VoiceDictionaries: unknown voice "eSpeak"`},
		"voice entry": {func(s *NVDASettings) {
			s.VoiceDictionaries = map[string][]NVDASpeechDictEntry{NVDAOneCoreVoices[0]: {{Pattern: ""}}}
		}, `VoiceDictionaries["Microsoft David - English (United States)"][0]: A pattern is required.`},
	} {
		p.NVDASettings = with(c.set)
		if err := Validate(p); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: Validate = %v, want %q", name, err, c.want)
		}
	}
	// A backslash in another type's replacement is itself (NVDA escapes it).
	p.NVDASettings = with(func(s *NVDASettings) {
		s.DefaultDictionary = []NVDASpeechDictEntry{{Pattern: "a", Replacement: `\q\1`}}
	})
	if err := Validate(p); err != nil {
		t.Errorf("a literal replacement with backslashes: %v", err)
	}
	// The user symbol pronunciations: by locale, a field left "" for the
	// built-in one; what NVDA's user symbols file can't hold is refused.
	p.NVDASettings = with(func(s *NVDASettings) {
		s.UserSymbols = map[string][]NVDAUserSymbol{
			"en":    {{Symbol: "#", Level: NVDASymbolNone}, {Symbol: "@", Replacement: "at sign", Preserve: NVDAPreserveNorep}, {Symbol: "\tx", Replacement: "tab x"}},
			"pt_BR": {{Symbol: "! sentence ending", Level: NVDASymbolChar}},
		}
	})
	if err := Validate(p); err != nil {
		t.Errorf("Validate with user symbols: %v", err)
	}
	for name, c := range map[string]struct {
		user map[string][]NVDAUserSymbol
		want string
	}{
		"no locale":        {map[string][]NVDAUserSymbol{"": {{Symbol: "#"}}}, `NVDASettings.UserSymbols: "" isn't a locale`},
		"no symbol":        {map[string][]NVDAUserSymbol{"en": {{Replacement: "x"}}}, `NVDASettings.UserSymbols["en"][0]: no symbol`},
		"twice":            {map[string][]NVDAUserSymbol{"en": {{Symbol: "#"}, {Symbol: "#", Replacement: "hash"}}}, `UserSymbols["en"][1]: symbol "#" is already present`},
		"tab in symbol":    {map[string][]NVDAUserSymbol{"en": {{Symbol: "a\tb"}}}, "has a tab or a line break after its first character"},
		"line break":       {map[string][]NVDAUserSymbol{"en": {{Symbol: "#", Replacement: "a\nb"}}}, "replacement \"a\\nb\" has a tab or a line break"},
		"unknown level":    {map[string][]NVDAUserSymbol{"en": {{Symbol: "#", Level: "character"}}}, `unknown level "character"`},
		"unknown preserve": {map[string][]NVDAUserSymbol{"de": {{Symbol: "#", Preserve: "sometimes"}}}, `UserSymbols["de"][0]: unknown preserve "sometimes"`},
	} {
		p.NVDASettings = with(func(s *NVDASettings) { s.UserSymbols = c.user })
		if err := Validate(p); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: Validate = %v, want %q", name, err, c.want)
		}
	}
	// The symbol pronunciation dialog's script is bound like the others.
	p.NVDASettings = with(func(s *NVDASettings) {
		s.Gestures = map[string]string{"kb:NVDA+shift+j": "activateSpeechSymbolsDialog"}
	})
	if err := Validate(p); err != nil {
		t.Errorf("Validate(activateSpeechSymbolsDialog): %v", err)
	}
	if got, want := NVDAGlobalScriptDoc("activateSpeechSymbolsDialog"), "Shows the NVDA symbol pronunciation dialog"; got != want {
		t.Errorf("NVDAGlobalScriptDoc(activateSpeechSymbolsDialog) = %q, want %q", got, want)
	}
	// So is the Input Gestures dialog's, now that the dialog is simulated.
	p.NVDASettings = with(func(s *NVDASettings) {
		s.Gestures = map[string]string{"kb:NVDA+shift+g": "activateInputGesturesDialog"}
	})
	if err := Validate(p); err != nil {
		t.Errorf("Validate(activateInputGesturesDialog): %v", err)
	}
	if got, want := NVDAGlobalScriptDoc("activateInputGesturesDialog"), "Shows the NVDA input gestures dialog"; got != want {
		t.Errorf("NVDAGlobalScriptDoc(activateInputGesturesDialog) = %q, want %q", got, want)
	}
	// Every bindable script has its Input Gestures dialog category.
	for _, script := range NVDAGlobalScripts {
		if cat, _ := NVDAScriptCategory(script); cat == "" {
			t.Errorf("NVDAScriptCategory(%s) is empty", script)
		}
	}
	for script, want := range map[string]string{"nextArticle": "Browse mode", "toggleReportLinks": "Document formatting",
		"cycleOcrLanguage": "Miscellaneous", "reportLinkDestinationInWindow": "Tools", "toggleFollowMouse": "",
		"braille_cycleShowMessages": "Braille", "toggleSpeakingOnNavigatingByUnit": "Braille", "braille_toggleSpeakOnRouting": "Braille",
		"braille_toggleShowCursor": "Braille", "braille_cycleCursorShape": "Braille", "braille_cycleShowSelection": "Braille",
		"braille_toggleFocusContextPresentation": "Braille", "braille_cycleReviewRoutingMovesSystemCaret": "Braille",
		"braille_cycleUnicodeNormalization": "Braille", "toggleReportSpellingErrorsInBraille": "Document formatting",
		"braille_reportFormatting": "Braille", "braille_selectRange": "Braille", "braille_toggleShift": "Emulated system keyboard keys",
		"braille_toggleControlAltShift": "Emulated system keyboard keys", "braille_toggleNVDAKey": "Emulated system keyboard keys"} {
		if got, _ := NVDAScriptCategory(script); got != want {
			t.Errorf("NVDAScriptCategory(%s) = %q, want %q", script, got, want)
		}
	}
	// The spelling error report, line length, lines per page and selection
	// reporting length: 0 (or "") is NVDA's default, the rest what NVDA's
	// settings dialog takes.
	for _, set := range []func(*NVDASettings){
		func(s *NVDASettings) {
			s.SpellingErrorReport, s.MaxLineLength, s.LinesPerPage, s.MaxSelectionReportingLength = "", 0, 0, 0
		},
		func(s *NVDASettings) {
			s.SpellingErrorReport, s.MaxLineLength, s.LinesPerPage, s.MaxSelectionReportingLength = NVDASpellingSound, 1, 5, 1
		},
		func(s *NVDASettings) {
			s.SpellingErrorReport, s.MaxLineLength, s.LinesPerPage, s.MaxSelectionReportingLength = NVDASpellingBraille, 1000, 150, 10000
		},
		// NVDA 2027.2's 0, no limit.
		func(s *NVDASettings) { s.MaxLineLength = NVDAMaxLineLengthUnbounded },
		// symbolRepeatAnnounceThreshold: configSpec's 1 to 100, and its 0
		// (off).
		func(s *NVDASettings) { s.SymbolRepeatAnnounceThreshold = 1 },
		func(s *NVDASettings) { s.SymbolRepeatAnnounceThreshold = 100 },
		func(s *NVDASettings) { s.SymbolRepeatAnnounceThreshold = NVDASymbolRepeatAnnounceOff },
		// Keep search history's three values.
		func(s *NVDASettings) { SetNVDAFindHistory(s, NVDABoolFlagDisabled) },
		func(s *NVDASettings) { SetNVDAFindHistory(s, NVDABoolFlagEnabled) },
		func(s *NVDASettings) { SetNVDAFindHistory(s, NVDABoolFlagDefault) },
		// braille.showMessages' three values, and "" (the default);
		// messageTimeout 1 to 20, and 0 (the default).
		func(s *NVDASettings) { s.BrailleShowMessages, s.BrailleMessageTimeout = "", 0 },
		func(s *NVDASettings) { s.BrailleShowMessages, s.BrailleMessageTimeout = NVDABrailleMessagesDisabled, 1 },
		func(s *NVDASettings) {
			s.BrailleShowMessages, s.BrailleMessageTimeout = NVDABrailleMessagesUseTimeout, 20
		},
		func(s *NVDASettings) { s.BrailleShowMessages = NVDABrailleMessagesShowIndefinitely },
		// braille.speakOnNavigatingByUnit, and
		// interruptSpeechWhileScrolling's three values and "".
		func(s *NVDASettings) {
			s.BrailleSpeakOnNavigatingByUnit, s.BrailleInterruptSpeechWhileScrolling = true, NVDABoolFlagDisabled
		},
		func(s *NVDASettings) { s.BrailleInterruptSpeechWhileScrolling = NVDABoolFlagEnabled },
		func(s *NVDASettings) { s.BrailleInterruptSpeechWhileScrolling = "" },
		// The cursor, its shapes (1 to 255, 0 the default), the selection,
		// the focus context, review routing, Unicode normalization and
		// reading by paragraph with its markers.
		func(s *NVDASettings) {
			s.BrailleShowCursor, s.BrailleCursorShapeFocus, s.BrailleCursorShapeReview = false, 1, 255
		},
		func(s *NVDASettings) { s.BrailleCursorShapeFocus, s.BrailleCursorShapeReview = 0, 0 },
		func(s *NVDASettings) {
			s.BrailleShowSelection, s.BrailleUnicodeNormalization = NVDABoolFlagDisabled, NVDABoolFlagEnabled
		},
		func(s *NVDASettings) { s.BrailleShowSelection, s.BrailleUnicodeNormalization = "", "" },
		func(s *NVDASettings) { s.BrailleFocusContextPresentation = NVDABrailleContextFill },
		func(s *NVDASettings) { s.BrailleFocusContextPresentation = NVDABrailleContextScroll },
		func(s *NVDASettings) { s.BrailleFocusContextPresentation = "" },
		func(s *NVDASettings) { s.BrailleReviewRoutingMovesSystemCaret = NVDAReviewRoutingAutoTethered },
		func(s *NVDASettings) { s.BrailleReviewRoutingMovesSystemCaret = NVDAReviewRoutingAlways },
		func(s *NVDASettings) { s.BrailleReviewRoutingMovesSystemCaret = "" },
		// braille.textWrap, each value.
		func(s *NVDASettings) { s.BrailleTextWrap = NVDABrailleTextWrapNone },
		func(s *NVDASettings) { s.BrailleTextWrap = NVDABrailleTextWrapMarkWordCuts },
		func(s *NVDASettings) { s.BrailleTextWrap = NVDABrailleTextWrapWordBoundaries },
		func(s *NVDASettings) { s.BrailleTextWrap = NVDABrailleTextWrapSyllableBoundaries },
		func(s *NVDASettings) { s.BrailleTextWrap = NVDABrailleTextWrapDefault },
		func(s *NVDASettings) { s.BrailleTextWrap = "" },
		func(s *NVDASettings) { s.BrailleReadByParagraph, s.BrailleParagraphStartMarker = true, "¶" },
		func(s *NVDASettings) { s.BrailleReadByParagraph, s.BrailleParagraphStartMarker = true, " " },
	} {
		p.NVDASettings = with(set)
		if err := Validate(p); err != nil {
			t.Errorf("Validate(%+v): %v", *p.NVDASettings, err)
		}
	}
	for field, set := range map[string]func(*NVDASettings){
		"SpellingErrorReport":                func(s *NVDASettings) { s.SpellingErrorReport = "beep" },
		"MaxLineLength":                      func(s *NVDASettings) { s.MaxLineLength = 1001 },
		"MaxLineLength (-2)":                 func(s *NVDASettings) { s.MaxLineLength = -2 },
		"LinesPerPage":                       func(s *NVDASettings) { s.LinesPerPage = 4 },
		"MaxSelectionReportingLength":        func(s *NVDASettings) { s.MaxSelectionReportingLength = -1 },
		"SymbolRepeatAnnounceThreshold":      func(s *NVDASettings) { s.SymbolRepeatAnnounceThreshold = 101 },
		"SymbolRepeatAnnounceThreshold (-2)": func(s *NVDASettings) { s.SymbolRepeatAnnounceThreshold = -2 },
		"BrailleShowMessages":                func(s *NVDASettings) { s.BrailleShowMessages = "always" },
		"BrailleMessageTimeout":              func(s *NVDASettings) { s.BrailleMessageTimeout = 21 },
		"BrailleMessageTimeout (-1)":         func(s *NVDASettings) { s.BrailleMessageTimeout = -1 },
		"BrailleInterruptSpeechWhileScrolling": func(s *NVDASettings) {
			s.BrailleInterruptSpeechWhileScrolling = "off"
		},
		"BrailleCursorShapeFocus":                   func(s *NVDASettings) { s.BrailleCursorShapeFocus = 256 },
		"BrailleCursorShapeReview (-1)":             func(s *NVDASettings) { s.BrailleCursorShapeReview = -1 },
		"BrailleShowSelection":                      func(s *NVDASettings) { s.BrailleShowSelection = "on" },
		"BrailleUnicodeNormalization":               func(s *NVDASettings) { s.BrailleUnicodeNormalization = "NFKC" },
		"BrailleFocusContextPresentation":           func(s *NVDASettings) { s.BrailleFocusContextPresentation = "changed" },
		"BrailleReviewRoutingMovesSystemCaret":      func(s *NVDASettings) { s.BrailleReviewRoutingMovesSystemCaret = "SOMETIMES" },
		"BrailleParagraphStartMarker":               func(s *NVDASettings) { s.BrailleParagraphStartMarker = "#" },
		"BrailleTextWrap":                           func(s *NVDASettings) { s.BrailleTextWrap = "WORD_WRAP" },
		"BrailleTextWrap (lower case)":              func(s *NVDASettings) { s.BrailleTextWrap = "none" },
		"BrailleFontFormattingDisplay":              func(s *NVDASettings) { s.BrailleFontFormattingDisplay = "BOLD" },
		"BrailleFontFormattingDisplay (lower case)": func(s *NVDASettings) { s.BrailleFontFormattingDisplay = "tags" },
	} {
		p.NVDASettings = with(set)
		if err := Validate(p); err == nil || !strings.Contains(err.Error(), strings.Fields(field)[0]) {
			t.Errorf("Validate = %v, want a %s error", err, field)
		}
	}
	// Windows OCR's settings: its language one Windows OCR has, or "" (the
	// default); automatic refresh and say all on result on or off.
	for _, set := range []func(*NVDASettings){
		func(s *NVDASettings) { s.OCRLanguage, s.OCRAutoRefresh, s.OCRAutoSayAllOnResult = "", false, false },
		func(s *NVDASettings) { s.OCRLanguage, s.OCRAutoRefresh, s.OCRAutoSayAllOnResult = "en-US", true, true },
	} {
		p.NVDASettings = with(set)
		if err := Validate(p); err != nil {
			t.Errorf("Validate(OCR %q, %v, %v): %v", p.NVDASettings.OCRLanguage, p.NVDASettings.OCRAutoRefresh, p.NVDASettings.OCRAutoSayAllOnResult, err)
		}
	}
	for _, lang := range []string{"fr-FR", "en_US", "en"} {
		p.NVDASettings = with(func(s *NVDASettings) { s.OCRLanguage = lang })
		if err := Validate(p); err == nil || !strings.Contains(err.Error(), "OCRLanguage") {
			t.Errorf("Validate(OCRLanguage %q) = %v, want an OCRLanguage error", lang, err)
		}
	}
	// The OneCore voices installed besides English's: locale names of
	// languages, as Windows or NVDA writes them, none by default; not
	// one that isn't a language, nor one twice.
	for _, langs := range [][]string{nil, {"fr-FR"}, {"fr-FR", "de_DE", "zh-HK", "es"}} {
		p.NVDASettings = with(func(s *NVDASettings) { s.OneCoreVoiceLanguages = langs })
		if err := Validate(p); err != nil {
			t.Errorf("Validate(OneCoreVoiceLanguages %q): %v", langs, err)
		}
	}
	for _, c := range []struct {
		langs []string
		want  string
	}{
		{[]string{""}, `"" isn't a language's locale name`},
		{[]string{"French"}, `"French" isn't a language's locale name`},
		{[]string{"und"}, `"und" isn't a language's locale name`},
		{[]string{"fr-FR", "fr_fr"}, `"fr_fr" given twice`},
	} {
		p.NVDASettings = with(func(s *NVDASettings) { s.OneCoreVoiceLanguages = c.langs })
		if err := Validate(p); err == nil || !strings.Contains(err.Error(), "NVDASettings.OneCoreVoiceLanguages: "+c.want) {
			t.Errorf("Validate(OneCoreVoiceLanguages %q) = %v, want %q", c.langs, err, c.want)
		}
	}
	if d := NVDADefaults(); d.OneCoreVoiceLanguages != nil {
		t.Errorf("NVDADefaults().OneCoreVoiceLanguages = %q, want none", d.OneCoreVoiceLanguages)
	}
	// The Advanced panel's: cancelExpiredFocusSpeech integer(0, 2),
	// speechDictsUseModernRegex's and loadChromiumVBufOnBusyState's three values ("" the default) and a
	// textParagraphRegex that compiles ("" the default).
	for _, set := range []func(*NVDASettings){
		func(s *NVDASettings) { s.CancelExpiredFocusSpeech = NVDAExpiredFocusDefault },
		func(s *NVDASettings) { s.CancelExpiredFocusSpeech = NVDAExpiredFocusYes },
		func(s *NVDASettings) { s.CancelExpiredFocusSpeech = NVDAExpiredFocusNo },
		func(s *NVDASettings) { s.LoadChromiumVBufOnBusyState = "" },
		func(s *NVDASettings) { s.LoadChromiumVBufOnBusyState = NVDABoolFlagEnabled },
		func(s *NVDASettings) { s.LoadChromiumVBufOnBusyState = NVDABoolFlagDisabled },
		func(s *NVDASettings) { s.SpeechDictsUseModernRegex = "" },
		func(s *NVDASettings) { s.SpeechDictsUseModernRegex = NVDABoolFlagEnabled },
		func(s *NVDASettings) { s.SpeechDictsUseModernRegex = NVDABoolFlagDisabled },
		func(s *NVDASettings) { s.TextParagraphRegex = "" },
		func(s *NVDASettings) { s.TextParagraphRegex = `[;:]` },
		func(s *NVDASettings) { s.TextParagraphRegex = `(?<=\w)\.(?=\s|$)` },
	} {
		p.NVDASettings = with(set)
		if err := Validate(p); err != nil {
			t.Errorf("Validate(Advanced %d %q %q): %v", p.NVDASettings.CancelExpiredFocusSpeech,
				p.NVDASettings.LoadChromiumVBufOnBusyState, p.NVDASettings.TextParagraphRegex, err)
		}
	}
	for field, set := range map[string]func(*NVDASettings){
		"CancelExpiredFocusSpeech":      func(s *NVDASettings) { s.CancelExpiredFocusSpeech = 3 },
		"CancelExpiredFocusSpeech (-1)": func(s *NVDASettings) { s.CancelExpiredFocusSpeech = -1 },
		"LoadChromiumVBufOnBusyState":   func(s *NVDASettings) { s.LoadChromiumVBufOnBusyState = "yes" },
		"SpeechDictsUseModernRegex":     func(s *NVDASettings) { s.SpeechDictsUseModernRegex = "on" },
		"TextParagraphRegex":            func(s *NVDASettings) { s.TextParagraphRegex = `([.!?]` },
		"TextParagraphRegex (bracket)":  func(s *NVDASettings) { s.TextParagraphRegex = `[.` },
	} {
		p.NVDASettings = with(set)
		if err := Validate(p); err == nil || !strings.Contains(err.Error(), strings.Fields(field)[0]) {
			t.Errorf("Validate = %v, want a %s error", err, field)
		}
	}
	// A regex that doesn't compile says so as NVDA's Advanced panel does.
	p.NVDASettings = with(func(s *NVDASettings) { s.TextParagraphRegex = `(` })
	if err := Validate(p); err == nil || !strings.Contains(err.Error(), "Failed to compile text paragraph regular expression: ") {
		t.Errorf("Validate(regex %q) = %v, want NVDA's message", `(`, err)
	}

	// Math settings: configSpec's options and ranges ("" or 0 the default),
	// the languages and styles NVDA's Math panel lists.
	for _, set := range []func(*NVDASettings){
		func(s *NVDASettings) { s.Math = NVDAMathSettings{} },
		func(s *NVDASettings) {
			s.Math = NVDAMathSettings{Impairment: NVDAMathLowVision, Language: "zh-TW", Verbosity: NVDAMathVerbose,
				MathRate: 10, PauseFactor: 1056, SpeechSound: NVDAMathBeep, Chemistry: NVDAMathAsCompound, NavMode: NVDAMathCharacter,
				NavVerbosity: NVDAMathTerse, CopyAs: NVDAMathCopySpeech, SpeechStyles: map[string]string{"zh-TW": "LiteralSpeak", "en": "SimpleSpeak"}}
		},
		func(s *NVDASettings) {
			s.Math.PauseFactor, s.Math.MathRate, s.Math.Language = NVDAMathPauseFactorNone, 100, "en-GB"
		},
	} {
		p.NVDASettings = with(set)
		if err := Validate(p); err != nil {
			t.Errorf("Validate(Math %+v): %v", p.NVDASettings.Math, err)
		}
	}
	for field, set := range map[string]func(*NVDASettings){
		"Math.Impairment":         func(s *NVDASettings) { s.Math.Impairment = "Deafness" },
		"Math.Language":           func(s *NVDASettings) { s.Math.Language = "fr" },
		"Math.Language (Auto)":    func(s *NVDASettings) { s.Math.Language = "Auto" },
		"Math.Verbosity":          func(s *NVDASettings) { s.Math.Verbosity = "verbose" },
		"Math.MathRate":           func(s *NVDASettings) { s.Math.MathRate = 9 },
		"Math.MathRate (101)":     func(s *NVDASettings) { s.Math.MathRate = 101 },
		"Math.PauseFactor":        func(s *NVDASettings) { s.Math.PauseFactor = 1057 },
		"Math.PauseFactor (-2)":   func(s *NVDASettings) { s.Math.PauseFactor = -2 },
		"Math.SpeechSound":        func(s *NVDASettings) { s.Math.SpeechSound = "Bell" },
		"Math.Chemistry":          func(s *NVDASettings) { s.Math.Chemistry = "On" },
		"Math.NavMode":            func(s *NVDASettings) { s.Math.NavMode = "Word" },
		"Math.NavVerbosity":       func(s *NVDASettings) { s.Math.NavVerbosity = "Loud" },
		"Math.CopyAs":             func(s *NVDASettings) { s.Math.CopyAs = "MathType" },
		"Math.SpeechStyles":       func(s *NVDASettings) { s.Math.SpeechStyles = map[string]string{"fr": "ClearSpeak"} },
		"Math.SpeechStyles (zh)":  func(s *NVDASettings) { s.Math.SpeechStyles = map[string]string{"zh-TW": "ClearSpeak"} },
		"Math.SpeechStyles (bad)": func(s *NVDASettings) { s.Math.SpeechStyles = map[string]string{"en": "MathSpeak"} },
	} {
		p.NVDASettings = with(set)
		if err := Validate(p); err == nil || !strings.Contains(err.Error(), strings.Fields(field)[0]) {
			t.Errorf("Validate = %v, want a %s error", err, field)
		}
	}
	// Gestures: keyboard gesture ids, "kb:" or not, to browseMode's unbound
	// quick navigation scripts.
	p.NVDASettings = with(func(s *NVDASettings) {
		s.Gestures = map[string]string{
			"kb:j": "nextArticle", "kb:shift+j": "previousArticle", "NVDA+Control+t": "nextToggleButton",
			"kb:alt+windows+=": "previousClickable", "kb:ctrl+shift++": "nextReference", "kb:9": "nextMenuItem",
			"kb:numLockNumpad5": "nextTab", "kb:numpad7": "nextMath", "kb:launchMediaPlayer": "nextSlider", "kb:f24": "previousTab",
			"kb:nvda+8": "nextSameStyle", "kb:nvda+shift+8": "previousSameStyle", "kb:nvda+9": "nextDifferentStyle",
			"kb:nvda+shift+9": "previousDifferentStyle", "kb:nvda+0": "nextVerticalParagraph", "kb:nvda+shift+0": "previousVerticalParagraph",
		}
	})
	if err := Validate(p); err != nil {
		t.Errorf("Validate(Gestures %v): %v", p.NVDASettings.Gestures, err)
	}
	// globalCommands' unbound scripts that change a simulated setting, keyed
	// as gestures.ini's [globalCommands.GlobalCommands] names them.
	for _, script := range []string{
		"toggleReportLinks", "toggleReportHeadings", "toggleReportLists", "toggleReportTables", "toggleReportTableHeaders",
		"toggleReportTableCellCoords", "toggleReportGraphics", "toggleReportLandmarks", "toggleReportArticles",
		"toggleReportFrames", "toggleReportFigures", "toggleReportClickable", "toggleReportGroupings",
		"toggleReportBlockQuotes", "toggleReportFontName", "toggleReportFontSize", "toggleReportFontAttributes",
		"toggleReportSuperscriptsAndSubscripts", "toggleReportRevisions", "toggleReportHighlightedText",
		"toggleReportColor", "toggleReportAlignment", "toggleReportSpellingErrors", "toggleReportLineIndentation",
		"toggleignoreBlankLinesForReportLineIndentation", "toggleReportParagraphIndentation", "toggleReportLinkType",
		"cycleSpeechAutomaticLanguageSwitching", "toggleDelayedCharacterDescriptions", "toggleReportCLDR",
		"toggleMouseTextResolution", "cycleParagraphStyle", "speech_cycleUnicodeNormalization",
		// Mouse audio coordinates (AudioCoordinatesOnMouseMove).
		"toggleMouseAudioCoordinates",
		// Windows OCR's settings (OCRLanguage, OCRAutoRefresh).
		"cycleOcrLanguage", "toggleAutomaticRefreshOfRecogResult",
		// Settings that change nothing said in a page (NVDAInertSettings).
		"toggleReportEmphasis", "toggleReportStyle", "toggleReportPage", "toggleReportLineNumber",
		"toggleReportLineSpacing", "toggleReportCellBorders", "toggleReportComments",
		// The keyboard layout, the session's (not one of NVDASettings).
		"toggleKeyboardLayout",
		// Braille's settings that change NVDA's speech or its messages
		// (BrailleSpeakOnRouting, BrailleSpeakOnNavigatingByUnit,
		// BrailleShowMessages).
		"braille_toggleSpeakOnRouting", "toggleSpeakingOnNavigatingByUnit", "braille_cycleShowMessages",
		// Braille's presentation settings (BrailleShowCursor, the cursor
		// shapes, BrailleShowSelection, BrailleFocusContextPresentation,
		// BrailleReviewRoutingMovesSystemCaret, BrailleUnicodeNormalization)
		// and reportSpellingErrors2's braille bit.
		"braille_toggleShowCursor", "braille_cycleCursorShape", "braille_cycleShowSelection",
		"braille_toggleFocusContextPresentation", "braille_cycleReviewRoutingMovesSystemCaret",
		"braille_cycleUnicodeNormalization", "toggleReportSpellingErrorsInBraille",
		// Its setting is NVDASettings.SimpleReviewMode.
		"toggleSimpleReviewMode",
		// And those that report something or open a settings panel.
		"reportReviewCursorLocation", "reportCurrentNavigatorObjectLocation", "reportCaretLocation",
		"reportFocusObjectLocation", "review_currentSymbol", "reportFormattingAtReview", "showFormattingAtReview",
		"reportFormatting", "reportFormattingAtCaret", "showFormattingAtCaret", "activateReviewCursorDialog",
		"activateDocumentNavigationDialog", "activateMathSettings", "activateWindowsOCRSettings", "activateAdvancedSettings",
		"activatePrivacyAndSecuritySettings", "reportActiveConfigurationProfile", "reportLinkDestinationInWindow",
		"reportCaretLanguage", "reportScreenCurtainState",
		// The line cut at the caret or the review cursor (NVDA 2027.2).
		"readLineStartToCaret", "readCaretToLineEnd", "review_readFromLineStart", "review_readToLineEnd",
		// The Braille and Input Composition panels, and the mouse wheel.
		"activateBrailleSettingsDialog", "activateInputCompositionDialog",
		"mouseScrollUp", "mouseScrollDown", "mouseScrollLeft", "mouseScrollRight",
		// The braille display's routing scripts (a keyboard key has no
		// cells: they do nothing) and the braille keyboard's modifier
		// toggles.
		"braille_reportFormatting", "braille_selectRange",
		"braille_toggleShift", "braille_toggleControl", "braille_toggleAlt", "braille_toggleWindows", "braille_toggleNVDAKey",
		"braille_toggleControlShift", "braille_toggleAltShift", "braille_toggleWindowsShift", "braille_toggleNVDAKeyShift",
		"braille_toggleControlAlt", "braille_toggleControlAltShift",
	} {
		p.NVDASettings = with(func(s *NVDASettings) { s.Gestures = map[string]string{"kb:nvda+alt+j": script, "kb:j": "nextArticle"} })
		if err := Validate(p); err != nil {
			t.Errorf("Validate(%s): %v", script, err)
		}
		if NVDAGlobalScriptDoc(script) == "" {
			t.Errorf("%s has no description", script)
		}
	}
	// NVDA's default-bound commands by their script names, documentBase's
	// unbound toggleIncludeLayoutTables, and "None" unbinding a default
	// gesture, as gestures.ini has them.
	p.NVDASettings = with(func(s *NVDASettings) {
		s.Gestures = map[string]string{
			"kb:nvda+shift+l": "toggleIncludeLayoutTables", "kb:nvda+f7": "None", "kb:nvda+shift+e": "elementsList",
			"kb:h": "None", "kb:nvda+shift+h": "nextHeading", "kb:NVDA+Control+Alt+j": "nextRow", "kb:NVDA+space": "None",
			"kb:nvda+alt+space": "toggleVirtualBufferPassThrough", "kb:f9": "dateTime", "kb:shift+,": "None", "kb:enter": "None",
			"kb:control+alt+downArrow": "None", "kb:NVDA+alt+shift+t": "title",
		}
	})
	if err := Validate(p); err != nil {
		t.Errorf("Validate(default-bound commands, None): %v", err)
	}
	for _, s := range NVDABoundScripts() {
		if s.Doc == "" || s.Category == "" || len(s.Gestures) == 0 && s.Script != NVDALayoutTablesScript && s.Script != NVDALongDescScript {
			t.Errorf("%+v: no description, category or default gesture", s)
		}
		if IsNVDAGlobalScript(s.Script) {
			t.Errorf("%s is in NVDAGlobalScripts too", s.Script)
		}
		if cat, _ := NVDAScriptCategory(s.Script); cat != s.Category {
			t.Errorf("NVDAScriptCategory(%s) = %q, want %q", s.Script, cat, s.Category)
		}
	}
	if s, ok := NVDABoundScriptOf(NVDALayoutTablesScript); !ok || s.Doc != "Toggles on and off the inclusion of layout tables in browse mode" ||
		s.Category != NVDAScriptCategoryBrowseMode || s.Class != NVDAClassDocumentTables || len(s.Gestures) != 0 {
		t.Errorf("toggleIncludeLayoutTables: %+v", s)
	}
	if s, ok := NVDABoundScriptOf(NVDALongDescScript); !ok || s.Doc != "Shows the long description at this position if one is found." ||
		s.Category != NVDAScriptCategoryBrowseMode || s.Class != NVDAClassBrowseMode || len(s.Gestures) != 0 || s.Focus {
		t.Errorf("activateLongDesc: %+v", s)
	}
	p.NVDASettings = with(func(s *NVDASettings) { s.Gestures = map[string]string{"kb:NVDA+shift+l": "activateLongDesc"} })
	if err := Validate(p); err != nil {
		t.Errorf("Validate(kb:NVDA+shift+l = activateLongDesc): %v", err)
	}
	if got := NVDADefaultScriptsFor("NVDA+F7"); len(got) != 1 || got[0].Script != "elementsList" || !got[0].Focus {
		t.Errorf("NVDADefaultScriptsFor(NVDA+F7) = %+v", got)
	}
	// NVDA's gesture notation, as gestures.ini writes it.
	p.NVDASettings = with(func(s *NVDASettings) { s.Gestures = map[string]string{"kb:NVDA+shift+j": "toggleKeyboardLayout"} })
	if err := Validate(p); err != nil {
		t.Errorf("Validate(kb:NVDA+shift+j = toggleKeyboardLayout): %v", err)
	}
	if len(NVDAGlobalScripts) != 104 {
		t.Errorf("NVDAGlobalScripts has %d scripts, want 104", len(NVDAGlobalScripts))
	}
	// Their descriptions word for word, in their translation context, and
	// globalCommands' speakOnDemand flags.
	for _, c := range []struct {
		script, doc, ctx  string
		setting, onDemand bool
	}{
		{"toggleReportLinks", "Toggles on and off the reporting of links", "", true, false},
		{"toggleSimpleReviewMode", "Toggles simple review mode on and off", "", true, false},
		{"toggleMouseAudioCoordinates", "Toggles beeps that report mouse coordinates as the mouse moves", "", true, false},
		{"toggleKeyboardLayout", "Toggles between desktop and laptop keyboard layout", "", true, false},
		{"toggleReportEmphasis", "Toggles on and off the reporting of emphasis", "", true, false},
		{"toggleReportStyle", "Toggles on and off the reporting of style changes", "", true, false},
		{"toggleReportPage", "Toggles on and off the reporting of pages", "", true, false},
		{"toggleReportLineNumber", "Toggles on and off the reporting of line numbers", "", true, false},
		{"toggleReportLineSpacing", "Toggles on and off the reporting of line spacing", "", true, false},
		{"toggleReportCellBorders", "Cycles through the cell border reporting settings", "", true, false},
		{"toggleReportComments", "Toggles on and off the reporting of comments", "", true, false},
		{"speech_cycleUnicodeNormalization", "Cycle through the speech Unicode normalization states", "", true, false},
		{"braille_toggleSpeakOnRouting", "Toggles speaking the character under the cursor when routing cursor in text", "", true, false},
		{"toggleSpeakingOnNavigatingByUnit", "Toggles on and off speaking when navigating by lines or paragraph with braille", "", true, false},
		{"braille_cycleShowMessages", "Cycle through the braille show messages modes", "", true, false},
		{"toggleReportSpellingErrorsInBraille", "Toggles reporting spelling or grammar errors in braille", "", true, false},
		{"braille_cycleReviewRoutingMovesSystemCaret", "Cycle through the braille move system caret when routing review cursor states", "", true, false},
		{"braille_toggleFocusContextPresentation", "Toggle the way context information is presented in braille", "", true, false},
		{"braille_toggleShowCursor", "Toggle the braille cursor on and off", "", true, false},
		{"braille_cycleCursorShape", "Cycle through the braille cursor shapes", "", true, false},
		{"braille_cycleShowSelection", "Cycle through the braille show selection states", "", true, false},
		{"braille_cycleUnicodeNormalization", "Cycle through the braille Unicode normalization states", "", true, false},
		{"reportReviewCursorLocation", "Reports information about the location of the text at the review cursor, or location of the navigator object if there is no text under review cursor.", "", false, true},
		{"reportCurrentNavigatorObjectLocation", "Reports information about the location of the current navigator object.", "", false, true},
		{"reportCaretLocation", "Reports information about the location of the text at the caret, or location of the currently focused object if there is no caret.", "", false, true},
		{"reportFocusObjectLocation", "Reports information about the location of the currently focused object.", "", false, true},
		{"review_currentSymbol", "Reports the symbol where the review cursor is positioned. Pressed twice, shows the symbol and the text used to speak it in browse mode", "", false, true},
		{"reportFormattingAtReview", "Reports formatting info for the current review cursor position.", "", false, true},
		{"showFormattingAtReview", "Presents, in browse mode, formatting info for the current review cursor position.", "", false, false},
		{"reportFormatting", "Reports formatting info for the current review cursor position. If pressed twice, presents the information in browse mode", "", false, true},
		{"reportFormattingAtCaret", "Reports formatting info for the text under the caret.", "", false, true},
		{"showFormattingAtCaret", "Presents, in browse mode, formatting info for the text under the caret.", "", false, false},
		{"activateReviewCursorDialog", "Shows NVDA's review cursor settings", "", false, false},
		{"activateDocumentNavigationDialog", "Shows NVDA's document navigation settings", "", false, false},
		{"activateMathSettings", "Shows NVDA's math settings", "", false, false},
		{"activateWindowsOCRSettings", "Shows NVDA's Windows OCR settings", "", false, false},
		{"activatePrivacyAndSecuritySettings", "Shows NVDA's privacy and security settings", "", false, false},
		{"cycleOcrLanguage", "Cycles through the available languages for Windows OCR", "", true, false},
		{"toggleAutomaticRefreshOfRecogResult", "Toggle periodical refresh of a Windows OCR result", "", true, false},
		{"activateAdvancedSettings", "Shows NVDA's Advanced settings", "", false, false},
		{"reportActiveConfigurationProfile", "Reports the name of the current NVDA configuration profile", "", false, true},
		{"reportLinkDestinationInWindow", "Displays the destination URL of the link at the position of caret or focus in a window, instead of just speaking it. May be preferred by braille users.", "", false, false},
		{"reportCaretLanguage", "Reports the language for the text under the caret. If pressed twice, presents the information in browse mode", "reportLanguage", false, true},
		{"reportScreenCurtainState", "Reports the state of the screen curtain.", "", false, true},
		{"readLineStartToCaret", "Reads text from the beginning of the line up to the caret position. Pressing this key twice spells this text. Pressing three times spells this text using character descriptions.", "", false, true},
		{"readCaretToLineEnd", "Reads text from the caret position to the end of the line. Pressing this key twice spells this text. Pressing three times spells this text using character descriptions.", "", false, true},
		{"review_readFromLineStart", "Reads the text from the beginning of the line up to the review cursor. Pressing twice spells this text. Pressing three times spells this text using character descriptions.", "", false, true},
		{"review_readToLineEnd", "Reads the text from the review cursor to the end of the line. Pressing twice spells this text. Pressing three times spells this text using character descriptions.", "", false, true},
		{"mouseScrollUp", "Scroll up at the mouse position", "", false, false},
		{"mouseScrollDown", "Scroll down at the mouse position", "", false, false},
		{"mouseScrollLeft", "Scroll left at the mouse position", "", false, false},
		{"mouseScrollRight", "Scroll right at the mouse position", "", false, false},
		{"activateBrailleSettingsDialog", "Shows NVDA's braille settings", "", false, false},
		{"activateInputCompositionDialog", "Shows NVDA's input composition settings", "", false, false},
		{"braille_reportFormatting", "Reports formatting info for the text under this braille cell", "", false, false},
		{"braille_selectRange", "Selects the text from the first up to the last braille cell", "", false, false},
		{"braille_toggleShift", "Virtually toggles the shift key to emulate a keyboard shortcut with braille input", "", false, false},
		{"braille_toggleControl", "Virtually toggles the control key to emulate a keyboard shortcut with braille input", "", false, false},
		{"braille_toggleAlt", "Virtually toggles the alt key to emulate a keyboard shortcut with braille input", "", false, false},
		{"braille_toggleWindows", "Virtually toggles the left windows key to emulate a keyboard shortcut with braille input", "", false, false},
		{"braille_toggleNVDAKey", "Virtually toggles the NVDA key to emulate a keyboard shortcut with braille input", "", false, false},
		{"braille_toggleControlShift", "Virtually toggles the control and shift keys to emulate a keyboard shortcut with braille input", "", false, false},
		{"braille_toggleAltShift", "Virtually toggles the alt and shift keys to emulate a keyboard shortcut with braille input", "", false, false},
		{"braille_toggleWindowsShift", "Virtually toggles the left windows and shift keys to emulate a keyboard shortcut with braille input", "", false, false},
		{"braille_toggleNVDAKeyShift", "Virtually toggles the NVDA and shift keys to emulate a keyboard shortcut with braille input", "", false, false},
		{"braille_toggleControlAlt", "Virtually toggles the control and alt keys to emulate a keyboard shortcut with braille input", "", false, false},
		{"braille_toggleControlAltShift", "Virtually toggles the control, alt, and shift keys to emulate a keyboard shortcut with braille input", "", false, false},
	} {
		if got := NVDAGlobalScriptDoc(c.script); got != c.doc {
			t.Errorf("NVDAGlobalScriptDoc(%s) = %q, want %q", c.script, got, c.doc)
		}
		if got := NVDAGlobalScriptDocContext(c.script); got != c.ctx {
			t.Errorf("NVDAGlobalScriptDocContext(%s) = %q, want %q", c.script, got, c.ctx)
		}
		if got := IsNVDAGlobalSettingScript(c.script); got != c.setting {
			t.Errorf("IsNVDAGlobalSettingScript(%s) = %v, want %v", c.script, got, c.setting)
		}
		if got := NVDAGlobalScriptSpeaksOnDemand(c.script); got != c.onDemand {
			t.Errorf("NVDAGlobalScriptSpeaksOnDemand(%s) = %v, want %v", c.script, got, c.onDemand)
		}
	}
	// The toggles alone are bypassInputHelp, each with its modifiers
	// (braille/input toggleModifier's names).
	var bypass []string
	for _, script := range NVDAGlobalScripts {
		if NVDAGlobalScriptBypassesInputHelp(script) {
			bypass = append(bypass, script)
		}
	}
	if len(bypass) != 11 || slices.Contains(bypass, "braille_toggleShowCursor") || !slices.Contains(bypass, "braille_toggleControlAltShift") {
		t.Errorf("bypassInputHelp: %q", bypass)
	}
	if mods, _ := NVDABrailleToggleModifiers("braille_toggleWindowsShift"); !reflect.DeepEqual(mods, []string{"leftWindows", "shift"}) {
		t.Errorf("braille_toggleWindowsShift toggles %q", mods)
	}
	// No script is both bindable and refused.
	for _, script := range NVDAGlobalScripts {
		if why, ok := nvdaUnsimulatedGlobalScripts[script]; ok {
			t.Errorf("%s is bindable but refused (%s)", script, why)
		}
	}
	for name, c := range map[string]struct {
		gestures map[string]string
		want     string
	}{
		"unknown script":           {map[string]string{"kb:j": "nextBanana"}, "unknown script"},
		"no direction":             {map[string]string{"kb:j": "article"}, "unknown script"},
		"lower case item":          {map[string]string{"kb:j": "nextarticle"}, "unknown script"},
		"a bound item, lower case": {map[string]string{"kb:j": "nextheading"}, "unknown script"},
		"lower case style":         {map[string]string{"kb:j": "nextsameStyle"}, "unknown script"},
		"no paragraph":             {map[string]string{"kb:j": "previousVertical"}, "unknown script"},
		"braille":                  {map[string]string{"br(freedomScientific):leftWizWheelUp": "nextArticle"}, "only keyboard gestures"},
		"laptop layout":            {map[string]string{"kb(laptop):j": "nextArticle"}, "only keyboard gestures"},
		"modifier alone":           {map[string]string{"kb:shift": "nextArticle"}, "isn't a key"},
		"unknown modifier":         {map[string]string{"kb:hyper+j": "nextArticle"}, "isn't a key"},
		"unknown key":              {map[string]string{"kb:banana": "nextArticle"}, "isn't a key"},
		"two letters":              {map[string]string{"kb:shift+jj": "nextArticle"}, "isn't a key"},
		"playwright name":          {map[string]string{"kb:arrowdown": "nextArticle"}, "isn't a key"},
		"empty":                    {map[string]string{"kb:": "nextArticle"}, "isn't a key"},
		"numpad home":              {map[string]string{"kb:numpadhome": "nextArticle"}, "isn't a key"},
		"numpad zero":              {map[string]string{"kb:numpad0": "nextArticle"}, "isn't a key"},
		"media select":             {map[string]string{"kb:launchmediaselect": "nextArticle"}, "isn't a key"},
		"modifier order":           {map[string]string{"kb:nvda+shift+j": "nextArticle", "kb:shift+nvda+j": "nextTab"}, "the same key"},
		"ctrl or control":          {map[string]string{"kb:ctrl+j": "nextArticle", "kb:control+j": "nextTab"}, "the same key"},
		"same key twice":           {map[string]string{"kb:j": "nextArticle", "J": "nextTab"}, "the same key"},
		// globalCommands' scripts: unknown ones, NVDA's bound ones, and
		// unbound ones whose setting isn't simulated.
		"unknown toggle":           {map[string]string{"kb:j": "toggleReportBananas"}, "unknown script"},
		"lower case toggle":        {map[string]string{"kb:j": "togglereportlinks"}, "unknown script"},
		"script_ prefix":           {map[string]string{"kb:j": "script_toggleReportLinks"}, "unknown script"},
		"unsimulated bound global": {map[string]string{"kb:j": "activatePythonConsole"}, "unknown script"},
		"None for no default":      {map[string]string{"kb:j": "None"}, "binds no command"},
		"none lower case":          {map[string]string{"kb:nvda+f7": "none"}, "unknown script"},
		"magnifier follow mouse":   {map[string]string{"kb:j": "toggleFollowMouse"}, "magnifier"},
		"remote":                   {map[string]string{"kb:j": "toggleRemoteMute"}, "Remote Access"},
		"speech viewer":            {map[string]string{"kb:j": "toggleSpeechViewer"}, "Speech Viewer"},
		"braille viewer":           {map[string]string{"kb:j": "toggleBrailleViewer"}, "Braille Viewer"},
		"magnifier tracking":       {map[string]string{"kb:j": "cycleTrackingModes"}, "magnifier"},
		// Settings panels whose settings aren't simulated.
		"vision panel":       {map[string]string{"kb:j": "activateVisionSettingsDialog"}, "settings panel"},
		"add-on store panel": {map[string]string{"kb:j": "activateAddonStoreSettings"}, "settings panel"},
		"remote panel":       {map[string]string{"kb:j": "activateRemoteAccessSettings"}, "settings panel"},
		// NVDA's other dialogs and tools.
		"add-on store":     {map[string]string{"kb:j": "activateAddonsManager"}, "the Add-on Store isn't simulated"},
		"wx inspection":    {map[string]string{"kb:j": "startWxInspectionTool"}, "developer tools"},
		"config directory": {map[string]string{"kb:j": "openUserConfigurationDirectory"}, "developer tools"},
	} {
		p.NVDASettings = with(func(s *NVDASettings) { s.Gestures = c.gestures })
		if err := Validate(p); err == nil || !strings.Contains(err.Error(), "Gestures") || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: Validate = %v, want a Gestures error with %q", name, err, c.want)
		}
	}
	if item, forward, ok := NVDAGestureScript("previousToggleButton"); item != "toggleButton" || forward || !ok {
		t.Errorf("NVDAGestureScript(previousToggleButton) = %q, %v, %v", item, forward, ok)
	}
	if got, want := NVDAGestureDoc("toggleButton", true), "moves to the next toggle button"; got != want {
		t.Errorf("NVDAGestureDoc = %q, want %q", got, want)
	}
	if item, forward, ok := NVDAGestureScript("nextDifferentStyle"); item != "differentStyle" || !forward || !ok {
		t.Errorf("NVDAGestureScript(nextDifferentStyle) = %q, %v, %v", item, forward, ok)
	}
	// browseMode's qn() messages: the style items' errors start with a
	// capital.
	for _, c := range []struct {
		item     string
		forward  bool
		doc, err string
	}{
		{"verticalParagraph", true, "moves to the next vertically aligned paragraph", "no next vertically aligned paragraph"},
		{"verticalParagraph", false, "moves to the previous vertically aligned paragraph", "no previous vertically aligned paragraph"},
		{"sameStyle", true, "moves to the next same style text", "No next same style text"},
		{"sameStyle", false, "moves to the previous same style text", "No previous same style text"},
		{"differentStyle", true, "moves to the next different style text", "No next different style text"},
		{"differentStyle", false, "moves to the previous different style text", "No previous different style text"},
		{"toggleButton", false, "moves to the previous toggle button", "no previous toggle button"},
	} {
		if got := NVDAGestureDoc(c.item, c.forward); got != c.doc {
			t.Errorf("NVDAGestureDoc(%s, %v) = %q, want %q", c.item, c.forward, got, c.doc)
		}
		if got := NVDAGestureError(c.item, c.forward); got != c.err {
			t.Errorf("NVDAGestureError(%s, %v) = %q, want %q", c.item, c.forward, got, c.err)
		}
	}
	// The configuration profiles: a name, the settings it overrides (Override
	// names them, see NVDAProfileKeys) and its triggers.
	most := NVDADefaults()
	most.SymbolLevel = NVDASymbolMost
	p.NVDASettings = with(func(s *NVDASettings) {
		s.Profiles = []NVDAProfile{
			{Name: "Reading", Settings: most, Override: []string{"SymbolLevel"}, Triggers: []NVDAProfileTrigger{NVDATriggerSayAll}},
			{Name: "Chrome", Triggers: []NVDAProfileTrigger{NVDATriggerChrome}},
		}
	})
	if err := Validate(p); err != nil {
		t.Errorf("Validate with profiles: %v", err)
	}
	bad := NVDADefaults()
	bad.SymbolLevel = "lots"
	inner := NVDADefaults()
	inner.Profiles = []NVDAProfile{{Name: "x"}}
	for name, c := range map[string]struct {
		profiles []NVDAProfile
		want     string
	}{
		"no name":         {[]NVDAProfile{{Name: ""}}, "Profiles[0]: You must choose a name for this profile."},
		"file character":  {[]NVDAProfile{{Name: "a/b"}}, `the name "a/b" has a character a file name can't`},
		"twice":           {[]NVDAProfile{{Name: "Reading"}, {Name: "reading"}}, "Profiles[1]: \"reading\": That profile already exists"},
		"unknown key":     {[]NVDAProfile{{Name: "a", Override: []string{"Gestures"}}}, `"Gestures" isn't a setting a profile overrides`},
		"base only key":   {[]NVDAProfile{{Name: "a", Override: []string{"language"}}}, `"language" isn't a setting a profile overrides`},
		"key twice":       {[]NVDAProfile{{Name: "a", Override: []string{"SymbolLevel", "SymbolLevel"}}}, `"SymbolLevel" is there twice`},
		"unknown trigger": {[]NVDAProfile{{Name: "a", Triggers: []NVDAProfileTrigger{"app:firefox"}}}, `unknown trigger "app:firefox"`},
		"trigger taken":   {[]NVDAProfile{{Name: "a", Triggers: []NVDAProfileTrigger{NVDATriggerSayAll}}, {Name: "b", Triggers: []NVDAProfileTrigger{NVDATriggerSayAll}}}, `"sayAll" is already the trigger of profile "a"`},
		"nested":          {[]NVDAProfile{{Name: "a", Settings: inner}}, "a profile has no profiles of its own"},
		"invalid setting": {[]NVDAProfile{{Name: "a", Settings: bad, Override: []string{"SymbolLevel"}}}, "Profiles[0] (a).Settings: NVDASettings.SymbolLevel"},
	} {
		p.NVDASettings = with(func(s *NVDASettings) { s.Profiles = c.profiles })
		if err := Validate(p); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: Validate = %v, want %q", name, err, c.want)
		}
	}
	// A setting not in Override stays the normal configuration's.
	p.NVDASettings = with(func(s *NVDASettings) {
		s.Profiles = []NVDAProfile{{Name: "a", Settings: bad}}
	})
	if err := Validate(p); err != nil {
		t.Errorf("Validate with an unused invalid profile setting: %v", err)
	}
	keys := NVDAProfileKeys()
	for _, k := range []string{"SymbolLevel", "SayAllReadingUnit", "AutoSayAllOnPageLoad",
		// The Advanced panel's inert settings outside development.
		"eventRegistration", "allowInMSWord", "braille.reportLiveRegions", "wtStrategy", "debugLog", "playErrorSound"} {
		if !IsNVDAProfileKey(k) {
			t.Errorf("IsNVDAProfileKey(%q) = false, want true (%d keys)", k, len(keys))
		}
	}
	for _, k := range []string{"language", "Gestures", "Profiles", "UserSymbols", "DefaultDictionary",
		// The screen curtain's section, General's and update's are base-only.
		"ScreenCurtainWarnOnLoad", "ScreenCurtainPlayToggleSounds", "loggingLevel", "allowUsageStats",
		// development (enableScratchpadDir) is base-only too.
		"enableScratchpadDir"} {
		if IsNVDAProfileKey(k) {
			t.Errorf("IsNVDAProfileKey(%q) = true, want false", k)
		}
	}
	if got := NVDAProfileDiff(NVDADefaults(), most); len(got) != 1 || got[0] != "SymbolLevel" {
		t.Errorf("NVDAProfileDiff(defaults, most) = %q, want [SymbolLevel]", got)
	}
	dst := NVDADefaults()
	ApplyNVDAProfile(&dst, most, []string{"SymbolLevel"})
	if dst.SymbolLevel != NVDASymbolMost {
		t.Errorf("ApplyNVDAProfile: SymbolLevel = %q, want most", dst.SymbolLevel)
	}
}

// NVDA's defaults for the settings added with reportLinkType and the rest,
// as its configSpec has them: reportLinkType, reportDetails,
// reportAriaDescription, alertForSpellingErrors,
// beepForLowercaseWithCapslock, speechInterruptForCharacters and
// speechInterruptForEnter on; reportMultiSelect and speakCommandKeys off;
// symbolLevel 100 (some), speakTypedCharacters 1 (only in edit controls),
// speakTypedWords 0 (off).
func TestNVDADefaultsConfigSpec(t *testing.T) {
	d := NVDADefaults()
	for name, c := range map[string]struct{ got, want bool }{
		"ReportLinkType":               {d.ReportLinkType, true},
		"ReportMultiSelect":            {d.ReportMultiSelect, false},
		"ReportDetails":                {d.ReportDetails, true},
		"ReportAriaDescription":        {d.ReportAriaDescription, true},
		"AlertForSpellingErrors":       {d.AlertForSpellingErrors, true},
		"BeepForLowercaseWithCapsLock": {d.BeepForLowercaseWithCapsLock, true},
		"SpeechInterruptForCharacters": {d.SpeechInterruptForCharacters, true},
		"SpeechInterruptForEnter":      {d.SpeechInterruptForEnter, true},
		"SpeakCommandKeys":             {d.SpeakCommandKeys, false},
		"NativeSelectionMode":          {d.NativeSelectionMode, false},
		// [touch] enabled = boolean(default=true); [virtualBuffers]
		// browseModeTouchNavigationElements = string_list(default=list("heading", "link", "formField", "list", "table")).
		// The touch screen is the machine's: none by default.
		"TouchEnabled": {d.TouchEnabled, true},
		"TouchTyping":  {d.TouchTyping, false},  // touchTyping = boolean(default=False)
		"EdgeGestures": {d.EdgeGestures, false}, // edgeGestures = boolean(default=False)
		"TouchScreen":  {d.TouchScreen, false},
		// Windows' Sticky Keys, the machine's: off, its "Play a sound" and
		// "Lock modifier keys when pressed twice in a row" on, as Windows
		// has them (SKF_AUDIBLEFEEDBACK, SKF_TRISTATE). No profile key.
		"StickyKeys":                {d.StickyKeys, false},
		"StickyKeysAudibleFeedback": {d.StickyKeysAudibleFeedback, true},
		"StickyKeysLockModifiers":   {d.StickyKeysLockModifiers, true},
		"StickyKeys no profile key": {IsNVDAProfileKey("StickyKeys") || IsNVDAProfileKey("StickyKeysAudibleFeedback") || IsNVDAProfileKey("StickyKeysLockModifiers"), false},
		"touch navigation default":  {slices.Equal(NVDATouchNavigationElementsOf(d), []string{"heading", "link", "formField", "list", "table"}), true},
		// speechDictionaries = string_list(default=list("default", "voice")); the
		// user dictionaries are empty (no .dic files).
		"UseDefaultDictionary":  {d.UseDefaultDictionary, true},
		"UseVoiceDictionary":    {d.UseVoiceDictionary, true},
		"no dictionary entries": {d.DefaultDictionary == nil && d.VoiceDictionaries == nil && d.TemporaryDictionary == nil, true},
		// No user symbols file (symbols-<locale>.dic).
		"no user symbols": {d.UserSymbols == nil, true},
		// No profiles directory: the normal configuration alone.
		"no profiles":     {d.Profiles == nil, true},
		"ReportRevisions": {d.ReportRevisions, true},
		"CLDRSymbols":     {d.CLDRSymbols, true},
		// [uwpOcr] autoRefresh, autoSayAllOnResult.
		"OCRAutoRefresh":        {d.OCRAutoRefresh, false},
		"OCRAutoSayAllOnResult": {d.OCRAutoSayAllOnResult, false},
		// [screenCurtain] warnOnLoad = boolean(default=true), playToggleSounds
		// = boolean(default=true).
		"ScreenCurtainWarnOnLoad":       {d.ScreenCurtainWarnOnLoad, true},
		"ScreenCurtainPlayToggleSounds": {d.ScreenCurtainPlayToggleSounds, true},
		// [general] loggingLevel = string(default="INFO"), [update]
		// allowUsageStats = boolean(default=false).
		"loggingLevel info":   {NVDAInertOf(d, NVDALoggingLevel) == 1, true},
		"allowUsageStats off": {NVDAInertOf(d, NVDAAllowUsageStats) == 1, false},
		// [mouse] audioCoordinatesOnMouseMove = boolean(default=False),
		// audioCoordinates_detectBrightness = boolean(default=False).
		"AudioCoordinatesOnMouseMove":      {d.AudioCoordinatesOnMouseMove, false},
		"AudioCoordinatesDetectBrightness": {d.AudioCoordinatesDetectBrightness, false},
		// reportMouseShapeChanges = boolean(default=false).
		"ReportMouseShapeChanges": {d.ReportMouseShapeChanges, false},
		// [presentation] [[progressBarUpdates]] reportBackgroundProgressBars =
		// boolean(default=false).
		"ReportBackgroundProgressBars": {d.ReportBackgroundProgressBars, false},
	} {
		if c.got != c.want {
			t.Errorf("NVDADefaults().%s = %v, want %v", name, c.got, c.want)
		}
	}
	if d.SymbolLevel != NVDASymbolSome || d.SpeakTypedCharacters != NVDAEchoEditControls || d.SpeakTypedWords != NVDAEchoOff {
		t.Errorf("NVDADefaults() symbol level %q, typed characters %q, typed words %q; want some, editControls, off",
			d.SymbolLevel, d.SpeakTypedCharacters, d.SpeakTypedWords)
	}
	// speech.unicodeNormalization: featureFlag(BoolFlag), DEFAULT. The bool
	// on is Default, off Disabled; Enabled is told apart from Default.
	if got := NVDAUnicodeNormalization(d); got != NVDABoolFlagDefault || !d.UnicodeNormalization {
		t.Errorf("NVDADefaults() unicodeNormalization %q (%v), want DEFAULT", got, d.UnicodeNormalization)
	}
	for _, v := range []NVDABoolFlag{NVDABoolFlagDisabled, NVDABoolFlagEnabled, NVDABoolFlagDefault} {
		u := d
		SetNVDAUnicodeNormalization(&u, v)
		if got := NVDAUnicodeNormalization(u); got != v || u.UnicodeNormalization != (v != NVDABoolFlagDisabled) {
			t.Errorf("unicodeNormalization set to %q: %q (%v)", v, got, u.UnicodeNormalization)
		}
		if v == NVDABoolFlagDefault && !reflect.DeepEqual(u, d) {
			t.Error("unicodeNormalization set back to DEFAULT, the settings differ from NVDADefaults")
		}
	}
	if got := NVDAUnicodeNormalization(NVDASettings{}); got != NVDABoolFlagDisabled {
		t.Errorf("UnicodeNormalization false: %q, want DISABLED", got)
	}
	// virtualBuffers.findHistory: featureFlag(BoolFlag,
	// behaviorOfDefault="enabled"), DEFAULT; the same three ways.
	if got := NVDAFindHistory(d); got != NVDABoolFlagDefault || !d.FindHistory {
		t.Errorf("NVDADefaults() findHistory %q (%v), want DEFAULT", got, d.FindHistory)
	}
	for _, v := range []NVDABoolFlag{NVDABoolFlagDisabled, NVDABoolFlagEnabled, NVDABoolFlagDefault} {
		u := d
		SetNVDAFindHistory(&u, v)
		if got := NVDAFindHistory(u); got != v || u.FindHistory != (v != NVDABoolFlagDisabled) {
			t.Errorf("findHistory set to %q: %q (%v)", v, got, u.FindHistory)
		}
		if v == NVDABoolFlagDefault && !reflect.DeepEqual(u, d) {
			t.Error("findHistory set back to DEFAULT, the settings differ from NVDADefaults")
		}
	}
	if got := NVDAFindHistory(NVDASettings{}); got != NVDABoolFlagDisabled {
		t.Errorf("FindHistory false: %q, want DISABLED", got)
	}
	// featureFlag.cancelExpiredFocusSpeech = integer(0, 2, default=0):
	// Default (Yes), cancelling; only 2 (No) doesn't
	// (_shouldCancelExpiredFocusEvents).
	if d.CancelExpiredFocusSpeech != NVDAExpiredFocusDefault || !NVDACancelsExpiredFocusSpeech(d) {
		t.Errorf("NVDADefaults() cancelExpiredFocusSpeech %d, want 0 (Default (Yes))", d.CancelExpiredFocusSpeech)
	}
	for v, want := range map[NVDAExpiredFocusSpeech]bool{NVDAExpiredFocusDefault: true, NVDAExpiredFocusYes: true, NVDAExpiredFocusNo: false} {
		if got := NVDACancelsExpiredFocusSpeech(NVDASettings{CancelExpiredFocusSpeech: v}); got != want {
			t.Errorf("cancelExpiredFocusSpeech %d cancels %v, want %v", v, got, want)
		}
	}
	// virtualBuffers.loadChromiumVBufOnBusyState = featureFlag(BoolFlag,
	// behaviorOfDefault="enabled"), DEFAULT: loaded; only DISABLED keeps a
	// busy document from a browse mode document.
	if d.LoadChromiumVBufOnBusyState != NVDABoolFlagDefault || !NVDALoadChromiumVBufOnBusy(d) {
		t.Errorf("NVDADefaults() loadChromiumVBufOnBusyState %q, want DEFAULT", d.LoadChromiumVBufOnBusyState)
	}
	for v, want := range map[NVDABoolFlag]bool{"": true, NVDABoolFlagDefault: true, NVDABoolFlagEnabled: true, NVDABoolFlagDisabled: false} {
		if got := NVDALoadChromiumVBufOnBusy(NVDASettings{LoadChromiumVBufOnBusyState: v}); got != want {
			t.Errorf("loadChromiumVBufOnBusyState %q loads %v, want %v", v, got, want)
		}
	}
	// featureFlag.speechDictsUseModernRegex = featureFlag(BoolFlag,
	// behaviorOfDefault="disabled"), DEFAULT: regular expression entries use
	// re; only ENABLED picks the regex module.
	if d.SpeechDictsUseModernRegex != NVDABoolFlagDefault || NVDASpeechDictsUseModernRegex(d) {
		t.Errorf("NVDADefaults() speechDictsUseModernRegex %q, want DEFAULT", d.SpeechDictsUseModernRegex)
	}
	for v, want := range map[NVDABoolFlag]bool{"": false, NVDABoolFlagDefault: false, NVDABoolFlagEnabled: true, NVDABoolFlagDisabled: false} {
		if got := NVDASpeechDictsUseModernRegex(NVDASettings{SpeechDictsUseModernRegex: v}); got != want {
			t.Errorf("speechDictsUseModernRegex %q is modern %v, want %v", v, got, want)
		}
	}
	// virtualBuffers.textParagraphRegex = string(default=
	// DEFAULT_TEXT_PARAGRAPH_REGEX), configDefaults' parts put together
	// (its lookahead's class a space and a no-break space), which "" stands
	// for too. It finds a sentence's end, not a number's point.
	wantRegex := `((?<=\w)(?<!\d)["”»)]?[.…]{1,3}["”»)]?(\[\d+\])*(?=[\r\n ` + "\u00a0" + `]|$)|[?!]|[．！？：；])`
	if d.TextParagraphRegex != wantRegex || NVDATextParagraphRegexOf(NVDASettings{}) != wantRegex || NVDATextParagraphRegexOf(d) != wantRegex {
		t.Errorf("NVDADefaults() textParagraphRegex %q, want %q", d.TextParagraphRegex, wantRegex)
	}
	re, err := CompileNVDATextParagraphRegex(wantRegex)
	if err != nil {
		t.Fatalf("the default textParagraphRegex doesn't compile: %v", err)
	}
	for text, want := range map[string]bool{
		"It ends here.": true, "Done. Next": true, `He said "wonderful."`: true, "Born in 1874.[3]": false,
		"Churchill.[3]": true, "Why": false, "Why?": true, "Version 1.5 out": false, "a.b": false, "完了。": false, "完了．": true,
		// re's \w: letters, Nd, Nl, No and "_", no marks.
		"كتابٌ.": false, "לְךָ.": false, "שָׁלוֹם.": true, "كتاب.": true, "Chapter Ⅻ.": true, "x².": true, "x_.": true, "Room 12.": false,
	} {
		if got, _ := re.MatchString(text); got != want {
			t.Errorf("default textParagraphRegex on %q: %v, want %v", text, got, want)
		}
	}

	// Python's named groups compile (rewritten to .NET's), left alone in
	// escapes and classes.
	for pat, text := range map[string]string{`(?P<n>two)`: "two", `(?P<n>t)(?P=n)`: "tt", `\(?P<n>x`: "(?P<n>x", `[(?P<n>]`: "<"} {
		r, err := CompileNVDATextParagraphRegex(pat)
		if err != nil {
			t.Errorf("%q doesn't compile: %v", pat, err)
			continue
		}
		if ok, _ := r.MatchString(text); !ok {
			t.Errorf("%q doesn't match %q", pat, text)
		}
	}

	// A custom pattern's \w, \W, \b and \B are re's too, in and out of a
	// class (\b in a class a backspace), with named groups alongside.
	for _, c := range []struct {
		pat, text string
		want      bool
	}{
		{`^\w+$`, "x²Ⅻ_", true}, {`^\w+$`, "كتابٌ", false}, {`\W$`, "كتابٌ", true}, {`[\W]$`, "كتابٌ", true},
		{`^[\w]+$`, "x²", true}, {`^[^\W]+$`, "אָ", false}, {`b\b`, "bٌ", true}, {`b\B`, "b²", true},
		{`(?P<w>\w)\.$`, "Ⅻ.", true}, {`[\b]`, "\b", true}, {`\\w`, `\w`, true},
	} {
		r, err := CompileNVDATextParagraphRegex(c.pat)
		if err != nil {
			t.Errorf("%q doesn't compile: %v", c.pat, err)
			continue
		}
		if ok, _ := r.MatchString(c.text); ok != c.want {
			t.Errorf("%q on %q: %v, want %v", c.pat, c.text, ok, c.want)
		}
	}

	// [uwpOcr] language = string(default=""): none until NVDA first
	// recognises.
	if d.OCRLanguage != "" {
		t.Errorf("NVDADefaults().OCRLanguage = %q, want \"\"", d.OCRLanguage)
	}
	// "" stands for the default.
	var zero NVDASettings
	if NVDASymbolLevelOf(zero) != NVDASymbolSome || NVDATypedCharactersOf(zero) != NVDAEchoEditControls || NVDATypedWordsOf(zero) != NVDAEchoOff {
		t.Error(`"" isn't the default symbol level and typing echo`)
	}
	// reportSpellingErrors2 1 (speech), maxLineLength 100, linesPerPage 25,
	// maxSelectionReportingLength 512, which 0 (or "") stands for too.
	for _, s := range []NVDASettings{d, {ReportSpellingErrors: true}} {
		if speech, sound, on := NVDASpellingErrorsOf(s); !speech || sound || !on {
			t.Errorf("spelling errors of %q: speech %v, sound %v, on %v; want speech only", s.SpellingErrorReport, speech, sound, on)
		}
		if NVDAMaxLineLengthOf(s) != 100 || NVDALinesPerPageOf(s) != 25 || NVDAMaxSelectionReportingLengthOf(s) != 512 {
			t.Errorf("line length %d, lines per page %d, selection length %d; want 100, 25, 512",
				NVDAMaxLineLengthOf(s), NVDALinesPerPageOf(s), NVDAMaxSelectionReportingLengthOf(s))
		}
	}
	// symbolRepeatAnnounceThreshold = integer(default=4, min=0, max=100):
	// 4, which 0 stands for; NVDA's 0 (off) is NVDASymbolRepeatAnnounceOff.
	if d.SymbolRepeatAnnounceThreshold != 4 || NVDASymbolRepeatAnnounceThresholdOf(d) != 4 || NVDASymbolRepeatAnnounceThresholdOf(NVDASettings{}) != 4 {
		t.Errorf("symbol repeat threshold %d (of %d), want 4", d.SymbolRepeatAnnounceThreshold, NVDASymbolRepeatAnnounceThresholdOf(d))
	}
	// [braille] showMessages = integer(0, 2, default=1) (use timeout),
	// messageTimeout = integer(default=4, min=1, max=20); "" and 0 stand
	// for them.
	for _, s := range []NVDASettings{d, {}} {
		if got := NVDABrailleShowMessagesOf(s); got != NVDABrailleMessagesUseTimeout {
			t.Errorf("braille show messages %q, want useTimeout", got)
		}
		if got := NVDABrailleMessageTimeoutOf(s); got != 4 {
			t.Errorf("braille message timeout %d, want 4", got)
		}
	}
	if want := []NVDABrailleShowMessages{NVDABrailleMessagesDisabled, NVDABrailleMessagesUseTimeout, NVDABrailleMessagesShowIndefinitely}; !reflect.DeepEqual(NVDABrailleShowMessagesValues, want) {
		t.Errorf("NVDABrailleShowMessagesValues = %q, want ShowMessages' order %q", NVDABrailleShowMessagesValues, want)
	}
	if !IsNVDAProfileKey("BrailleShowMessages") || !IsNVDAProfileKey("BrailleMessageTimeout") {
		t.Error("the braille message settings aren't profile keys")
	}
	// [braille] speakOnNavigatingByUnit = boolean(default=false),
	// interruptSpeechWhileScrolling = featureFlag(optionsEnum="BoolFlag",
	// behaviorOfDefault="enabled"): Default, which "" stands for too,
	// interrupts; only Disabled doesn't.
	if d.BrailleSpeakOnNavigatingByUnit || d.BrailleInterruptSpeechWhileScrolling != NVDABoolFlagDefault {
		t.Errorf("NVDADefaults() braille speak on navigating %v, interrupt while scrolling %q; want false, DEFAULT",
			d.BrailleSpeakOnNavigatingByUnit, d.BrailleInterruptSpeechWhileScrolling)
	}
	for v, want := range map[NVDABoolFlag]bool{"": true, NVDABoolFlagDefault: true, NVDABoolFlagEnabled: true, NVDABoolFlagDisabled: false} {
		if got := NVDABrailleInterruptsSpeechWhileScrolling(NVDASettings{BrailleInterruptSpeechWhileScrolling: v}); got != want {
			t.Errorf("NVDABrailleInterruptsSpeechWhileScrolling(%q) = %v, want %v", v, got, want)
		}
	}
	if !IsNVDAProfileKey("BrailleSpeakOnNavigatingByUnit") || !IsNVDAProfileKey("BrailleInterruptSpeechWhileScrolling") {
		t.Error("the braille speech settings aren't profile keys")
	}
	// [braille] showCursor = boolean(default=true), cursorShapeFocus =
	// integer(default=192), cursorShapeReview = integer(default=128),
	// showSelection = featureFlag(BoolFlag, behaviorOfDefault="enabled"),
	// focusContextPresentation = option(…, default="changedContext"),
	// unicodeNormalization = featureFlag(BoolFlag,
	// behaviorOfDefault="disabled"), reviewRoutingMovesSystemCaret =
	// featureFlag(ReviewRoutingMovesSystemCaretFlag,
	// behaviorOfDefault="NEVER"), readByParagraph = boolean(default=false),
	// paragraphStartMarker = option("", " ", "¶", default="").
	if !d.BrailleShowCursor || d.BrailleCursorShapeFocus != 192 || d.BrailleCursorShapeReview != 128 ||
		d.BrailleShowSelection != NVDABoolFlagDefault || d.BrailleFocusContextPresentation != NVDABrailleContextChanged ||
		d.BrailleUnicodeNormalization != NVDABoolFlagDefault || d.BrailleReviewRoutingMovesSystemCaret != NVDAReviewRoutingDefault ||
		d.BrailleReadByParagraph || d.BrailleParagraphStartMarker != "" {
		t.Errorf("NVDADefaults() braille presentation: show cursor %v, shapes %d %d, show selection %q, context %q, normalization %q, review routing %q, by paragraph %v, marker %q",
			d.BrailleShowCursor, d.BrailleCursorShapeFocus, d.BrailleCursorShapeReview, d.BrailleShowSelection, d.BrailleFocusContextPresentation,
			d.BrailleUnicodeNormalization, d.BrailleReviewRoutingMovesSystemCaret, d.BrailleReadByParagraph, d.BrailleParagraphStartMarker)
	}
	for v, want := range map[NVDABoolFlag][2]bool{"": {true, false}, NVDABoolFlagDefault: {true, false},
		NVDABoolFlagEnabled: {true, true}, NVDABoolFlagDisabled: {false, false}} {
		s := NVDASettings{BrailleShowSelection: v, BrailleUnicodeNormalization: v}
		if got := [2]bool{NVDABrailleShowsSelection(s), NVDABrailleNormalizes(s)}; got != want {
			t.Errorf("%q: shows selection, normalizes = %v, want %v", v, got, want)
		}
	}
	if NVDABrailleCursorShapeFocusOf(NVDASettings{}) != 192 || NVDABrailleCursorShapeReviewOf(NVDASettings{}) != 128 ||
		NVDABrailleFocusContextOf(NVDASettings{}) != NVDABrailleContextChanged || NVDABrailleReviewRoutingOf(NVDASettings{}) != NVDAReviewRoutingNever {
		t.Error("the braille presentation settings' zero values aren't NVDA's defaults")
	}
	// _routingShouldMoveSystemCaret: tethered automatically unless Never,
	// to review only with Always.
	for v, want := range map[NVDAReviewRouting][2]bool{"": {false, false}, NVDAReviewRoutingNever: {false, false},
		NVDAReviewRoutingAutoTethered: {true, false}, NVDAReviewRoutingAlways: {true, true}} {
		s := NVDASettings{BrailleReviewRoutingMovesSystemCaret: v}
		if got := [2]bool{NVDABrailleRoutingMovesCaret(s, true), NVDABrailleRoutingMovesCaret(s, false)}; got != want {
			t.Errorf("%q: routing moves the caret (auto, review) = %v, want %v", v, got, want)
		}
	}
	// textWrap = featureFlag(optionsEnum="BrailleTextWrapFlag",
	// behaviorOfDefault="AT_WORD_BOUNDARIES"): Default, calculated as At word
	// boundaries; the others as they are.
	if d.BrailleTextWrap != NVDABrailleTextWrapDefault {
		t.Errorf("NVDADefaults() text wrap %q, want DEFAULT", d.BrailleTextWrap)
	}
	for _, v := range NVDABrailleTextWrapValues {
		want := v
		if v == NVDABrailleTextWrapDefault {
			want = NVDABrailleTextWrapWordBoundaries
		}
		if got := NVDABrailleTextWrapOf(NVDASettings{BrailleTextWrap: v}); got != want {
			t.Errorf("text wrap %q calculated %q, want %q", v, got, want)
		}
	}
	if NVDABrailleTextWrapOf(NVDASettings{}) != NVDABrailleTextWrapWordBoundaries {
		t.Error("the empty text wrap isn't At word boundaries")
	}
	// fontFormattingDisplay = featureFlag(optionsEnum="FontFormattingBrailleModeFlag",
	// behaviorOfDefault="LIBLOUIS"): Default, calculated as Liblouis; no tag
	// shown by default, nor with Tags until a braille bit is set.
	if d.BrailleFontFormattingDisplay != NVDAFontFormattingDefault {
		t.Errorf("NVDADefaults() formatting display %q, want DEFAULT", d.BrailleFontFormattingDisplay)
	}
	for v, want := range map[NVDAFontFormattingDisplay]NVDAFontFormattingDisplay{"": NVDAFontFormattingLiblouis,
		NVDAFontFormattingDefault: NVDAFontFormattingLiblouis, NVDAFontFormattingLiblouis: NVDAFontFormattingLiblouis,
		NVDAFontFormattingTags: NVDAFontFormattingTags} {
		if got := NVDABrailleFontFormattingDisplayOf(NVDASettings{BrailleFontFormattingDisplay: v}); got != want {
			t.Errorf("formatting display %q calculated %q, want %q", v, got, want)
		}
	}
	if got, want := NVDAFontFormattingLabels, []string{"", "Liblouis", "Tags"}; !slices.Equal(got, want) {
		t.Errorf("formatting display labels %q, want %q", got, want)
	}
	tags := d
	tags.BrailleFontFormattingDisplay = NVDAFontFormattingTags
	if NVDABrailleShowsFormattingTags(d) || NVDABrailleShowsFormattingTags(tags) {
		t.Error("formatting tags shown by default, or with Tags and no braille bit")
	}
	SetNVDAFontAttributeReporting(&tags, 2)
	if !NVDABrailleShowsFormattingTags(tags) {
		t.Error("Tags with fontAttributeReporting's braille bit shows no tag")
	}
	if !IsNVDAProfileKey("BrailleFontFormattingDisplay") {
		t.Error("BrailleFontFormattingDisplay isn't a profile key")
	}
	if got, want := NVDABrailleTextWrapLabels, []string{"", "Off", "Show mark when words are cut", "At word boundaries", "At word or syllable boundaries"}; !slices.Equal(got, want) || NVDABrailleTextWrapContext != "braille text wrap" {
		t.Errorf("text wrap labels %q (%q), want %q (braille text wrap)", got, NVDABrailleTextWrapContext, want)
	}
	for _, k := range []string{"BrailleShowCursor", "BrailleCursorShapeFocus", "BrailleCursorShapeReview", "BrailleShowSelection",
		"BrailleFocusContextPresentation", "BrailleTextWrap", "BrailleUnicodeNormalization", "BrailleReviewRoutingMovesSystemCaret",
		"BrailleReadByParagraph", "BrailleParagraphStartMarker"} {
		if !IsNVDAProfileKey(k) {
			t.Errorf("%s isn't a profile key", k)
		}
	}
	if n := NVDASymbolRepeatAnnounceThresholdOf(NVDASettings{SymbolRepeatAnnounceThreshold: NVDASymbolRepeatAnnounceOff}); n != 0 {
		t.Errorf("symbol repeat threshold off = %d, want NVDA's 0", n)
	}
	// NVDA 2027.2's maxLineLength 0, "lines are no longer split by length",
	// is NVDAMaxLineLengthUnbounded here.
	if n := NVDAMaxLineLengthOf(NVDASettings{MaxLineLength: NVDAMaxLineLengthUnbounded}); n != 0 {
		t.Errorf("unbounded line length = %d, want NVDA's 0", n)
	}
	// The settings that change nothing said (NVDAInertSettings), configSpec's
	// defaults: capPitchChange 30, multiPressTimeout 500, indentToneDuration
	// 40, reportCellBorders 0, reportPage, reportComments, reportBookmarks
	// on, reportEmphasis, reportStyle, reportLineNumber, reportLineSpacing,
	// reportTooltips off; [audio]'s outputDevice
	// the default, soundVolumeFollowsVoice off, soundVolume 100,
	// audioAwakeTime 30. reportHelpBalloons isn't one of them: it is
	// ReportHelpBalloons, on by default (configSpec's
	// reportHelpBalloons = boolean(default=true)).
	if !d.ReportHelpBalloons {
		t.Error("NVDADefaults().ReportHelpBalloons is off, want on")
	}
	for k, want := range map[NVDAInertSetting]int{
		NVDACapPitchChange: 30, NVDAMultiPressTimeout: 500, NVDAIndentToneDuration: 40, NVDAReportCellBorders: 0,
		NVDAReportPage: 1, NVDAReportComments: 1, NVDAReportBookmarks: 1,
		NVDAReportEmphasis: 0, NVDAReportStyle: 0, NVDAReportLineNumber: 0, NVDAReportLineSpacing: 0, NVDAReportTooltips: 0,
		NVDAReportSmallCaps: 0, NVDADetectFormatAfterCursor: 0, NVDAUseSpellingFunctionality: 1,
		NVDAHandleInjectedKeys: 1, NVDAIgnoreInjectedMouseInput: 0, NVDAGuessPositionInfo: 0, NVDAReportAutoSuggestionsWithSound: 1,
		NVDAWordSegmentationStandard: 0, NVDALanguage: 0, NVDASaveConfigurationOnExit: 1, NVDAAskToExit: 1,
		NVDAPlayStartAndExitSounds: 1, NVDAAutoCheckForUpdates: 1, NVDAUpdateStartupNotify: 1, NVDAPreventDisplayTurningOff: 1,
		NVDAAudioOutputDevice: 0, NVDASoundVolumeFollowsVoice: 0, NVDASoundVolume: 100, NVDAAudioAwakeTime: 30,
		NVDAAllowUIAInChromium: 0, NVDATrimLeadingSilence: 1, NVDACaretMoveTimeout: 100, NVDAReportTransparentColor: 0,
		// [braille] translationTable and inputTable auto, expandAtCursor and
		// cursorBlink on, cursorBlinkRate 500, useChineseWordSegmentation on.
		NVDABrailleTranslationTable: 0, NVDABrailleInputTable: 0, NVDABrailleExpandAtCursor: 1, NVDABrailleCursorBlink: 1,
		NVDABrailleCursorBlinkRate: 500, NVDAUseChineseWordSegmentation: 1,
		// The rest of the Advanced panel: enableScratchpadDir off, UIA
		// eventRegistration and winConsoleImplementation auto, allowInMSWord
		// 0, useInMSExcelWhenAvailable off, the feature flags Default,
		// terminals speakPasswords off, keyboardSupportInLegacy on, diffAlgo
		// auto, no debug logging category, playErrorSound 0 (Only in NVDA
		// test versions).
		NVDAEnableScratchpadDir: 0, NVDAUIAEventRegistration: 0, NVDAAllowUIAInMSWord: 0, NVDAUseUIAInMSExcel: 0,
		NVDAWinConsoleImplementation: 0, NVDAUIAEnhancedEventProcessing: 0, NVDABrailleReportLiveRegions: 0,
		NVDATerminalSpeakPasswords: 0, NVDAKeyboardSupportInLegacy: 1, NVDATerminalDiffAlgo: 0, NVDAWindowsTerminalStrategy: 0,
		NVDAUseWASAPIForSAPI4: 0, NVDADebugLogCategories: 0, NVDAPlayErrorSound: 0,
	} {
		if got := NVDAInertOf(d, k); got != want || NVDAInertDefault(k) != want {
			t.Errorf("NVDAInertOf(NVDADefaults(), %s) = %d (default %d), want %d", k, got, NVDAInertDefault(k), want)
		}
	}
	// The math settings: configSpec's [math] defaults, the preferences NVDA
	// gives MathCAT with them (applyUserPreferences' order), "" and 0 the
	// same, and their inert ones (decimalSeparator Auto, brailleCode Auto,
	// brailleNavHighlight EndPoints, useWordNativeMath off).
	if !reflect.DeepEqual(d.Math, NVDAMathDefaults()) {
		t.Errorf("NVDADefaults().Math = %+v, want NVDAMathDefaults()", d.Math)
	}
	wantPrefs := [][2]string{
		{"Impairment", "Blindness"}, {"Language", "en"}, {"Verbosity", "Medium"}, {"MathRate", "100"},
		{"PauseFactor", "100"}, {"SpeechSound", "None"}, {"SpeechStyle", "ClearSpeak"}, {"SubjectArea", "General"},
		{"Chemistry", "SpellOut"}, {"NavMode", "Enhanced"}, {"ResetNavMode", "false"}, {"Overview", "false"},
		{"ResetOverview", "true"}, {"NavVerbosity", "Medium"}, {"AutoZoomOut", "true"}, {"CopyAs", "MathML"},
		{"BrailleNavHighlight", "EndPoints"},
	}
	if got := NVDAMathPrefs(d); !reflect.DeepEqual(got, wantPrefs) {
		t.Errorf("NVDAMathPrefs(NVDADefaults()) = %q, want %q", got, wantPrefs)
	}
	unset := d
	unset.Math = NVDAMathSettings{ResetOverview: true, AutoZoomOut: true}
	if got := NVDAMathPrefs(unset); !reflect.DeepEqual(got, wantPrefs) {
		t.Errorf(`NVDAMathPrefs with "" and 0 = %q, want the defaults`, got)
	}
	for k, want := range map[NVDAInertSetting]int{
		NVDAMathDecimalSeparator: 0, NVDAMathBrailleCode: 0, NVDAMathBrailleNavHighlight: 2, NVDAMathUseWordNativeMath: 0,
	} {
		if got := NVDAInertOf(d, k); got != want {
			t.Errorf("NVDAInertOf(NVDADefaults(), %s) = %d, want %d", k, got, want)
		}
	}
	// getConfigForSpeechStyle: ClearSpeak where the language has it, else
	// its first; a style set holds, for its language alone.
	s2 := NVDADefaults()
	SetNVDAMathSpeechStyle(&s2, "en", "SimpleSpeak")
	if NVDAMathSpeechStyleOf(s2, "en") != "SimpleSpeak" || NVDAMathSpeechStyleOf(d, "en") != "ClearSpeak" ||
		NVDAMathSpeechStyleOf(s2, "de") != "ClearSpeak" || NVDAMathSpeechStyleOf(d, "zh-TW") != "SimpleSpeak" {
		t.Errorf("speech styles: en %q (defaults %q), de %q, zh-TW %q", NVDAMathSpeechStyleOf(s2, "en"),
			NVDAMathSpeechStyleOf(d, "en"), NVDAMathSpeechStyleOf(s2, "de"), NVDAMathSpeechStyleOf(d, "zh-TW"))
	}
	SetNVDAMathSpeechStyle(&s2, "en", "ClearSpeak")
	if !reflect.DeepEqual(s2, NVDADefaults()) {
		t.Error("speech style set back to the default, the settings differ from NVDADefaults")
	}
	if got := NVDAMathSpeechStyles("en"); !reflect.DeepEqual(got, []string{"ClearSpeak", "SimpleSpeak", "LiteralSpeak"}) {
		t.Errorf(`NVDAMathSpeechStyles("en") = %q`, got)
	}
	// Set, a value holds; set back to the default, the settings equal
	// NVDADefaults again; a copy keeps its own.
	s := NVDADefaults()
	SetNVDAInert(&s, NVDAReportEmphasis, 1)
	c := s
	SetNVDAInert(&c, NVDAReportEmphasis, 0)
	if NVDAInertOf(s, NVDAReportEmphasis) != 1 || NVDAInertOf(c, NVDAReportEmphasis) != 0 {
		t.Errorf("emphasis %d, its copy %d; want 1, 0", NVDAInertOf(s, NVDAReportEmphasis), NVDAInertOf(c, NVDAReportEmphasis))
	}
	if !reflect.DeepEqual(c, NVDADefaults()) {
		t.Error("set back to its default, the settings differ from NVDADefaults")
	}
}

// An unknown symbol level or typing echo is an error; "" is the default.
func TestValidateNVDASymbolLevelAndEcho(t *testing.T) {
	p := Blind()
	p.NVDASettings = with(func(s *NVDASettings) {
		s.SymbolLevel, s.SpeakTypedCharacters, s.SpeakTypedWords = NVDASymbolAll, NVDAEchoAlways, ""
	})
	if err := Validate(p); err != nil {
		t.Fatalf("Validate: %v", err)
	}
	for field, set := range map[string]func(*NVDASettings){
		"SymbolLevel":          func(s *NVDASettings) { s.SymbolLevel = "loud" },
		"SpeakTypedCharacters": func(s *NVDASettings) { s.SpeakTypedCharacters = "1" },
		"SpeakTypedWords":      func(s *NVDASettings) { s.SpeakTypedWords = "sometimes" },
	} {
		p.NVDASettings = with(set)
		if err := Validate(p); err == nil || !strings.Contains(err.Error(), field) {
			t.Errorf("Validate = %v, want a %s error", err, field)
		}
	}
}

// voiceOverUnchanged fails t when VoiceOver's share of AnnounceAll for cur
// differs between settings on and off: they are NVDA's alone.
func voiceOverUnchanged(t *testing.T, label string, cur *FocusedElement, on, off *NVDASettings) {
	t.Helper()
	a, b := VoiceOverSaid(AnnounceAll(cur, nil, DefaultLanguage, nil, on)), VoiceOverSaid(AnnounceAll(cur, nil, DefaultLanguage, nil, off))
	if !reflect.DeepEqual(a, b) {
		t.Errorf("%s: VoiceOver %q with the setting on, %q off", label, a, b)
	}
}

// reportLinkType: a link into the page says "same page" in browse mode and
// NVDA's Elements List; off, it doesn't.
func TestNVDAReportLinkType(t *testing.T) {
	off := with(func(s *NVDASettings) { s.ReportLinkType = false })
	link := BrowseField{Role: "link", Name: "Top", Content: "Top", AXState: AXState{SamePage: true, Visited: true}}
	for _, c := range []struct {
		s      *NVDASettings
		reason BrowseReason
		want   []string
	}{
		{nil, BrowseCaret, []string{"visited", "same page", "link", "Top"}},
		{off, BrowseCaret, []string{"visited", "link", "Top"}},
		{nil, BrowseQuickNav, []string{"Top", "visited", "same page", "link"}},
		{off, BrowseQuickNav, []string{"Top", "visited", "link"}},
	} {
		if got := NVDABrowseEnter(nil, c.s, link, c.reason); !reflect.DeepEqual(got, c.want) {
			t.Errorf("link type %v, reason %v: %q, want %q", c.s == nil, c.reason, got, c.want)
		}
	}
	if got, want := NVDAElementsListLabel(nil, nil, "link", link, "Top"), "Top; visited same page"; got != want {
		t.Errorf("Elements List = %q, want %q", got, want)
	}
	if got, want := NVDAElementsListLabel(nil, off, "link", link, "Top"), "Top; visited"; got != want {
		t.Errorf("Elements List, link type off = %q, want %q", got, want)
	}
	fe := &FocusedElement{Role: ptr("link"), Name: ptr("Top"), NodeID: 1, AXState: AXState{SamePage: true}}
	voiceOverUnchanged(t, "same page link", fe, nil, off)
}

// reportMultiSelect: off by default; on, a multi-selectable list box, tree
// or grid says "multi-select", in focus and browse mode, but never an
// item, row, cell or check box.
func TestNVDAReportMultiSelect(t *testing.T) {
	on := with(func(s *NVDASettings) { s.ReportMultiSelect = true })
	list := &FocusedElement{Role: ptr("listbox"), Name: ptr("Fruit"), NodeID: 1, AXState: AXState{Multiselectable: true}}
	if got, want := AnnounceNVDA(nil, nil, list, nil), []string{"Fruit", "list"}; !reflect.DeepEqual(got, want) {
		t.Errorf("default = %q, want %q", got, want)
	}
	if got, want := AnnounceNVDA(nil, on, list, nil), []string{"Fruit", "list", "multi-select"}; !reflect.DeepEqual(got, want) {
		t.Errorf("on = %q, want %q", got, want)
	}
	tree := &FocusedElement{Role: ptr("tree"), Name: ptr("Files"), NodeID: 2, AXState: AXState{Multiselectable: true}}
	if got, want := NVDAReportFocus(nil, on, tree), []string{"Files", "tree view", "focused", "multi-select"}; !reflect.DeepEqual(got, want) {
		t.Errorf("tree, NVDA+Tab = %q, want %q", got, want)
	}
	// Chromium doesn't give an option the state; one given it says nothing.
	item := &FocusedElement{Role: ptr("treeitem"), Name: ptr("a.txt"), NodeID: 3, AXState: AXState{Multiselectable: true, Selected: ptr(false)}}
	if got := AnnounceNVDA(nil, on, item, nil); slices.Contains(got, "multi-select") {
		t.Errorf("tree item = %q, want no multi-select", got)
	}
	f := BrowseField{Role: "listbox", Name: "Fruit", Content: "Apple", AXState: AXState{Multiselectable: true}}
	if got, want := NVDABrowseEnter(nil, on, f, BrowseCaret), []string{"list", "multi-select", "Apple"}; !reflect.DeepEqual(got, want) {
		t.Errorf("browse mode, on = %q, want %q", got, want)
	}
	if got, want := NVDABrowseEnter(nil, nil, f, BrowseCaret), []string{"list", "Apple"}; !reflect.DeepEqual(got, want) {
		t.Errorf("browse mode, default = %q, want %q", got, want)
	}
	voiceOverUnchanged(t, "multi-selectable list box", list, on, nil)
}

// reportDetails: NVDA's object speech says "has details" / "has comment" /
// "has foot note" for aria-details only with it on; its browse mode text
// speech (getControlFieldSpeech) doesn't check it.
func TestNVDAReportDetails(t *testing.T) {
	off := with(func(s *NVDASettings) { s.ReportDetails = false })
	btn := &FocusedElement{Role: ptr("button"), Name: ptr("Save"), NodeID: 1, AXState: AXState{Details: []string{"*", "comment"}}}
	if got, want := AnnounceNVDA(nil, nil, btn, nil), []string{"Save", "button", "has details", "has comment"}; !reflect.DeepEqual(got, want) {
		t.Errorf("focus, default = %q, want %q", got, want)
	}
	if got, want := AnnounceNVDA(nil, off, btn, nil), []string{"Save", "button"}; !reflect.DeepEqual(got, want) {
		t.Errorf("focus, off = %q, want %q", got, want)
	}
	if got, want := NVDAReportFocus(nil, off, btn), []string{"Save", "button", "focused"}; !reflect.DeepEqual(got, want) {
		t.Errorf("NVDA+Tab, off = %q, want %q", got, want)
	}
	if got, want := NVDAMouseObject(nil, nil, btn), []string{"button", "has details", "has comment"}; !reflect.DeepEqual(got, want) {
		t.Errorf("mouse, default = %q, want %q", got, want)
	}
	if got, want := NVDAMouseObject(nil, off, btn), []string{"button"}; !reflect.DeepEqual(got, want) {
		t.Errorf("mouse, off = %q, want %q", got, want)
	}
	f := BrowseField{Role: "button", Name: "Save", Content: "Save", BufferDetails: []string{"doc-footnote"}, AXState: AXState{Details: []string{"doc-footnote"}}}
	for _, s := range []*NVDASettings{nil, off} {
		if got, want := NVDABrowseEnter(nil, s, f, BrowseCaret), []string{"button", "has foot note", "Save"}; !reflect.DeepEqual(got, want) {
			t.Errorf("browse mode (off %v) = %q, want %q", s != nil, got, want)
		}
	}
	voiceOverUnchanged(t, "details", btn, nil, off)
}

// reportAriaDescription: in browse mode by line, character, word and in say
// all, only an aria-description is spoken (an aria-describedby or title
// description only on quick navigation, with reportObjectDescriptions); on
// focus and quick navigation an aria-description is spoken with
// reportObjectDescriptions off too. Off, an aria-description is as any
// other.
func TestNVDAReportAriaDescription(t *testing.T) {
	off := with(func(s *NVDASettings) { s.ReportAriaDescription = false })
	noDesc := with(func(s *NVDASettings) { s.ReportObjectDescriptions = false })
	neither := with(func(s *NVDASettings) { s.ReportObjectDescriptions, s.ReportAriaDescription = false, false })
	aria := BrowseField{Role: "button", Name: "Save", Content: "Save", Description: "Saves the draft", AXState: AXState{DescriptionFromAria: true}}
	describedBy := aria
	describedBy.DescriptionFromAria = false
	for _, c := range []struct {
		label  string
		s      *NVDASettings
		f      BrowseField
		reason BrowseReason
		want   []string
	}{
		{"aria, line", nil, aria, BrowseCaret, []string{"button", "Saves the draft", "Save"}},
		{"aria, line, off", off, aria, BrowseCaret, []string{"button", "Save"}},
		{"aria, word", nil, aria, BrowseDetail, []string{"button", "Saves the draft"}},
		{"aria, word, off", off, aria, BrowseDetail, []string{"button"}},
		{"aria, quick nav, descriptions off", noDesc, aria, BrowseQuickNav, []string{"Save", "button", "Saves the draft"}},
		{"aria, quick nav, both off", neither, aria, BrowseQuickNav, []string{"Save", "button"}},
		{"aria, quick nav, off", off, aria, BrowseQuickNav, []string{"Save", "button", "Saves the draft"}},
		{"describedby, line", nil, describedBy, BrowseCaret, []string{"button", "Save"}},
		{"describedby, quick nav", nil, describedBy, BrowseQuickNav, []string{"Save", "button", "Saves the draft"}},
		{"describedby, quick nav, descriptions off", noDesc, describedBy, BrowseQuickNav, []string{"Save", "button"}},
	} {
		if got := NVDABrowseEnter(nil, c.s, c.f, c.reason); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: %q, want %q", c.label, got, c.want)
		}
	}
	// A layout element's aria-description, as the cursor enters it.
	span := BrowseField{Role: "generic", Description: "Note", AXState: AXState{DescriptionFromAria: true}}
	if got, want := NVDABrowseEnter(nil, nil, span, BrowseCaret), []string{"Note"}; !reflect.DeepEqual(got, want) {
		t.Errorf("layout, on = %q, want %q", got, want)
	}
	if got := NVDABrowseEnter(nil, off, span, BrowseCaret); got != nil {
		t.Errorf("layout, off = %q, want nothing", got)
	}
	// Focus mode: with descriptions off, the aria-description still.
	fe := &FocusedElement{Role: ptr("button"), Name: ptr("Save"), NodeID: 1, Description: ptr("Saves the draft"), AXState: AXState{DescriptionFromAria: true}}
	if got, want := AnnounceNVDA(nil, noDesc, fe, nil), []string{"Save", "button", "Saves the draft"}; !reflect.DeepEqual(got, want) {
		t.Errorf("focus, descriptions off = %q, want %q", got, want)
	}
	if got, want := AnnounceNVDA(nil, neither, fe, nil), []string{"Save", "button"}; !reflect.DeepEqual(got, want) {
		t.Errorf("focus, both off = %q, want %q", got, want)
	}
	if got, want := NVDAMouseObject(nil, nil, fe), []string{"button", "Saves the draft"}; !reflect.DeepEqual(got, want) {
		t.Errorf("mouse = %q, want %q", got, want)
	}
	if got, want := NVDAMouseObject(nil, off, fe), []string{"button"}; !reflect.DeepEqual(got, want) {
		t.Errorf("mouse, off = %q, want %q", got, want)
	}
	other := *fe
	other.DescriptionFromAria = false
	if got, want := AnnounceNVDA(nil, noDesc, &other, nil), []string{"Save", "button"}; !reflect.DeepEqual(got, want) {
		t.Errorf("focus, describedby, descriptions off = %q, want %q", got, want)
	}
	// A group focus enters: its aria-description with descriptions off.
	inGroup := &FocusedElement{Role: ptr("button"), Name: ptr("Go"), NodeID: 2,
		Context: []ContextItem{{Role: "group", Name: "Shipping", Description: "Pick one", DescriptionFromAria: true}}}
	if got, want := AnnounceNVDA(nil, noDesc, inGroup, nil), []string{"Shipping", "grouping", "Pick one", "Go", "button"}; !reflect.DeepEqual(got, want) {
		t.Errorf("context, descriptions off = %q, want %q", got, want)
	}
	if got, want := AnnounceNVDA(nil, neither, inGroup, nil), []string{"Shipping", "grouping", "Go", "button"}; !reflect.DeepEqual(got, want) {
		t.Errorf("context, both off = %q, want %q", got, want)
	}
	voiceOverUnchanged(t, "aria-description", fe, nil, neither)
	// An aria-description equal to the name: the descriptionFrom branch sets
	// it before getObjectPropertiesSpeech drops one equal to the name, so
	// focus, NVDA+Tab and an ancestor focus enters don't say it. The mouse,
	// which leaves the name out, still does. VoiceOver keeps it.
	same := &FocusedElement{Role: ptr("button"), Name: ptr("Save"), NodeID: 1, Description: ptr("Save"), AXState: AXState{DescriptionFromAria: true}}
	if got, want := AnnounceNVDA(nil, noDesc, same, nil), []string{"Save", "button"}; !reflect.DeepEqual(got, want) {
		t.Errorf("focus, aria-description equal to the name = %q, want %q", got, want)
	}
	if got, want := NVDAReportFocus(nil, nil, same), []string{"Save", "button", "focused"}; !reflect.DeepEqual(got, want) {
		t.Errorf("NVDA+Tab, aria-description equal to the name = %q, want %q", got, want)
	}
	if got, want := NVDAMouseObject(nil, nil, same), []string{"button", "Save"}; !reflect.DeepEqual(got, want) {
		t.Errorf("mouse, aria-description equal to the name = %q, want %q", got, want)
	}
	sameGroup := &FocusedElement{Role: ptr("button"), Name: ptr("Go"), NodeID: 2,
		Context: []ContextItem{{Role: "group", Name: "Shipping", Description: "Shipping", DescriptionFromAria: true}}}
	if got, want := AnnounceNVDA(nil, noDesc, sameGroup, nil), []string{"Shipping", "grouping", "Go", "button"}; !reflect.DeepEqual(got, want) {
		t.Errorf("context, aria-description equal to the name = %q, want %q", got, want)
	}
	if got, want := Announce(same, nil, ""), []string{"Save", "button", "Save"}; !reflect.DeepEqual(got, want) {
		t.Errorf("VoiceOver, aria-description equal to the name = %q, want %q", got, want)
	}
	// The mouse speaks with OutputReason.MOUSE: no "not selected", focusable
	// or not, though "not checked" still; and the only selected cell keeps
	// "selected" (speech's rule dropping it is focus's alone). Its
	// aria-description as before.
	for _, c := range []struct {
		label string
		fe    *FocusedElement
		want  []string
	}{
		{"unselected row", &FocusedElement{Role: ptr("row"), Name: ptr("Ann"), Description: ptr("Unread"), AXState: AXState{Selected: ptr(false), DescriptionFromAria: true}}, []string{"row", "Unread"}},
		{"unselected focusable cell", &FocusedElement{Role: ptr("gridcell"), Name: ptr("Ann"), AXState: AXState{Selected: ptr(false)}}, []string{"cell"}},
		{"unselected option", &FocusedElement{Role: ptr("option"), Name: ptr("Ann"), Unfocusable: true}, []string{"list item"}},
		{"only selected cell", &FocusedElement{Role: ptr("gridcell"), Name: ptr("Ann"), NVDASelectedCells: 1, AXState: AXState{Selected: ptr(true)}}, []string{"cell", "selected"}},
		{"unchecked check box", &FocusedElement{Role: ptr("checkbox"), Name: ptr("Ann"), AXState: AXState{Checked: ptr("false")}}, []string{"check box", "not checked"}},
	} {
		if got := NVDAMouseObject(nil, nil, c.fe); !reflect.DeepEqual(got, c.want) {
			t.Errorf("mouse, %s = %q, want %q", c.label, got, c.want)
		}
		// VoiceOver's speech doesn't depend on whether it can take focus.
		want := Announce(c.fe, nil, "")
		flipped := *c.fe
		flipped.Unfocusable = !flipped.Unfocusable
		if got := Announce(&flipped, nil, ""); !reflect.DeepEqual(got, want) {
			t.Errorf("VoiceOver, %s, focusable flipped = %q, want %q", c.label, got, want)
		}
	}
}

// reportSpellingErrors2: entering an error, NVDA's error sound with the
// sound flag, before "spelling error" with the speech flag too, instead of
// it without; "out of …" (moving by character or word) with either flag;
// braille alone, nothing spoken, though the setting isn't off.
func TestNVDASpellingErrorReport(t *testing.T) {
	plain, spelling, grammar := TextFormat{}, TextFormat{SpellingError: true}, TextFormat{GrammarError: true}
	for _, c := range []struct {
		report       NVDASpellingErrorReport
		enter, leave []string
		enterGrammar []string
		on           bool
	}{
		{"", []string{"spelling error"}, []string{"out of spelling error"}, []string{"grammar error"}, true},
		{NVDASpellingSpeech, []string{"spelling error"}, []string{"out of spelling error"}, []string{"grammar error"}, true},
		{NVDASpellingSound, []string{"(sound: text error)"}, []string{"out of spelling error"}, []string{"(sound: text error)"}, true},
		{NVDASpellingSpeechAndSound, []string{"(sound: text error)", "spelling error"}, []string{"out of spelling error"},
			[]string{"(sound: text error)", "grammar error"}, true},
		{NVDASpellingBraille, nil, nil, nil, true},
	} {
		s := with(func(s *NVDASettings) { s.SpellingErrorReport = c.report })
		if got := NVDAFormatChange(nil, s, &plain, spelling, true); !reflect.DeepEqual(got, c.enter) {
			t.Errorf("%q entering a spelling error: %q, want %q", c.report, got, c.enter)
		}
		if got := NVDAFormatChange(nil, s, &plain, grammar, false); !reflect.DeepEqual(got, c.enterGrammar) {
			t.Errorf("%q entering a grammar error: %q, want %q", c.report, got, c.enterGrammar)
		}
		if got := NVDAFormatChange(nil, s, &spelling, plain, true); !reflect.DeepEqual(got, c.leave) {
			t.Errorf("%q leaving a spelling error: %q, want %q", c.report, got, c.leave)
		}
		if got := NVDAFormatChange(nil, s, &spelling, plain, false); got != nil {
			t.Errorf("%q leaving a spelling error by line: %q, want nothing", c.report, got)
		}
		if _, _, on := NVDASpellingErrorsOf(*s); on != c.on {
			t.Errorf("%q: on %v, want %v", c.report, on, c.on)
		}
	}
	// ReportSpellingErrors off is reportSpellingErrors2 off, whatever the
	// report.
	off := with(func(s *NVDASettings) { s.ReportSpellingErrors, s.SpellingErrorReport = false, NVDASpellingSound })
	if got := NVDAFormatChange(nil, off, &plain, spelling, true); got != nil {
		t.Errorf("off: %q, want nothing", got)
	}
	if _, _, on := NVDASpellingErrorsOf(*off); on {
		t.Error("off: on")
	}
	// NVDA+F still says "spelling error" (its own format config).
	if got := NVDAFormatting(nil, spelling); !strings.Contains(got, "spelling error") {
		t.Errorf("NVDA+F = %q", got)
	}
	// In braille, with Formatting display Tags: the spelling and grammar
	// markers with reportSpellingErrors2's braille bit (Braille, or a
	// speech or sound report and braille), the font attributes' with
	// fontAttributeReporting's (FormattingMarker.shouldBeUsed), in
	// fontAttributeFormattingMarkers' order, between ⣋ and ⣙. Liblouis
	// (the default) shows none.
	both := TextFormat{SpellingError: true, Bold: true, Italic: true}
	for _, c := range []struct {
		name         string
		set          func(s *NVDASettings)
		enter, leave string
	}{
		{"Liblouis", func(s *NVDASettings) {
			s.SpellingErrorReport = NVDASpellingBraille
			SetNVDAFontAttributeReporting(s, 2)
		}, "", ""},
		{"speech only", func(s *NVDASettings) { s.BrailleFontFormattingDisplay = NVDAFontFormattingTags }, "", ""},
		{"braille", func(s *NVDASettings) {
			s.BrailleFontFormattingDisplay, s.SpellingErrorReport = NVDAFontFormattingTags, NVDASpellingBraille
		}, "⣋⠑⣙", "⣋⡑⣙"},
		{"speech and braille", func(s *NVDASettings) {
			s.BrailleFontFormattingDisplay = NVDAFontFormattingTags
			SetNVDASpellingErrorFlags(s, 5)
		}, "⣋⠑⣙", "⣋⡑⣙"},
		{"fonts in braille", func(s *NVDASettings) {
			s.BrailleFontFormattingDisplay = NVDAFontFormattingTags
			SetNVDAFontAttributeReporting(s, 2)
		}, "⣋⠃⠊⣙", "⣋⡃⡊⣙"},
		{"both in braille", func(s *NVDASettings) {
			s.BrailleFontFormattingDisplay = NVDAFontFormattingTags
			SetNVDAFontAttributeReporting(s, 3)
			SetNVDASpellingErrorFlags(s, 4)
		}, "⣋⠃⠊⠑⣙", "⣋⡃⡊⡑⣙"},
	} {
		s := *with(c.set)
		if got := NVDABrailleFormattingTags(nil, s, &plain, both); got != c.enter {
			t.Errorf("%s: entering %q, want %q", c.name, got, c.enter)
		}
		if got := NVDABrailleFormattingTags(nil, s, &both, plain); got != c.leave {
			t.Errorf("%s: leaving %q, want %q", c.name, got, c.leave)
		}
		if got := NVDABrailleFormattingTags(nil, s, &both, both); got != "" {
			t.Errorf("%s: no change %q, want none", c.name, got)
		}
	}
	tagged := *with(func(s *NVDASettings) {
		s.BrailleFontFormattingDisplay = NVDAFontFormattingTags
		SetNVDAFontAttributeReporting(s, 2)
		SetNVDASpellingErrorFlags(s, 4)
	})
	// Grammar's after spelling's; underline and strikethrough after italic;
	// nothing cached is no format at all.
	if got := NVDABrailleFormattingTags(nil, tagged, &spelling, grammar); got != "⣋⡑⠛⣙" {
		t.Errorf("spelling to grammar: %q", got)
	}
	if got := NVDABrailleFormattingTags(nil, tagged, nil, TextFormat{Underline: true, Strike: true}); got != "⣋⠥⠎⣙" {
		t.Errorf("underline and strikethrough from nothing: %q", got)
	}
}

// maxSelectionReportingLength: a focused field's preselected text from that
// many characters on is how many.
func TestNVDAPreselectedTextLength(t *testing.T) {
	text := strings.Repeat("a", 30)
	fe := &FocusedElement{Role: ptr("textbox"), Name: ptr("Note"), Value: ptr(text), NodeID: 1, Caret: &FieldCaret{Selected: text, Line: text}}
	if got := AnnounceNVDA(nil, nil, fe, nil); !slices.Contains(got, "selected "+text) {
		t.Errorf("default: %q, want the text selected", got)
	}
	short := with(func(s *NVDASettings) { s.MaxSelectionReportingLength = 30 })
	if got := AnnounceNVDA(nil, short, fe, nil); !slices.Contains(got, "selected 30 characters") {
		t.Errorf("length 30: %q, want selected 30 characters", got)
	}
	// A <textarea>'s line feeds are characters of its IA2 text: 511 a's
	// and two line feeds are 513, from the default 512 on.
	lines := strings.Repeat("a", 200) + "\n" + strings.Repeat("a", 200) + "\n" + strings.Repeat("a", 111)
	ta := &FocusedElement{Role: ptr("textbox"), Name: ptr("Note"), Value: ptr(lines), NodeID: 1, AXState: AXState{Multiline: true, Editable: true}, Caret: &FieldCaret{Selected: lines, Line: strings.Repeat("a", 111)}}
	if got := AnnounceNVDA(nil, nil, ta, nil); !slices.Contains(got, "selected 513 characters") {
		t.Errorf("511 characters and 2 line feeds: %q, want selected 513 characters", got)
	}
	// Under the limit the text is read, its line feeds spaces.
	if got := AnnounceNVDA(nil, nil, &FocusedElement{Role: ptr("textbox"), Name: ptr("Note"), Value: ptr("one\ntwo"), NodeID: 1, AXState: AXState{Multiline: true, Editable: true}, Caret: &FieldCaret{Selected: "one\ntwo", Line: "two"}}, nil); !slices.Contains(got, "selected one two") {
		t.Errorf("two short lines: %q, want selected one two", got)
	}
	// 510 a's and two line feeds reach 512: the count, not the text.
	lines = strings.Repeat("a", 255) + "\n\n" + strings.Repeat("a", 255)
	ta.Value, ta.Caret = ptr(lines), &FieldCaret{Selected: lines, Line: strings.Repeat("a", 255)}
	if got := AnnounceNVDA(nil, nil, ta, nil); !slices.Contains(got, "selected 512 characters") {
		t.Errorf("510 characters and 2 line feeds: %q, want selected 512 characters", got)
	}
}
