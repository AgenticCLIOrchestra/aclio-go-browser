package preset

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/voiceoverlocale"
)

// testVoiceOverLocale is a made-up locale in Chromium's format, with code
// code: every message the tables name, worded by its table and key ("ROLE
// checkbox").
func testVoiceOverLocale(t *testing.T, code string) *voiceoverlocale.Locale {
	t.Helper()
	words := map[string]string{
		voHeadingLevelMessage:         `100% TITLE&#160;<ph name="HEADING_LEVEL" />`,
		voToggleButtonMessage:         "TOGGLE",
		voPopUpButtonMessage:          "POPUP",
		voWebAreaMessage:              "WEB AREA",
		voUnlabeledImagePromptMessage: "PROMPT",
		voUnlabeledImageRoleMessage:   "MAC IMAGE",
		nvdaUnlabeledImageRoleMessage: "WINDOWS IMAGE",
	}
	// A message two tables share is worded by the first.
	for _, m := range []struct {
		name string
		ids  map[string]string
	}{{"FIELD", voTextFieldMessages}, {"DATE", voDateTimeMessages}, {"HEARD", voHeardMessages}, {"CHROME", voChromeRoleMessages}} {
		for k, id := range m.ids {
			if words[id] == "" {
				words[id] = m.name + " " + k
			}
		}
	}
	for _, id := range voRoleMessages {
		if words[id] == "" {
			words[id] = "ROLE " + id
		}
	}
	var b strings.Builder
	b.WriteString(`<translationbundle lang="` + code + `">`)
	for id, w := range words {
		fmt.Fprintf(&b, `<translation id="%s">%s</translation>`, id, w)
	}
	b.WriteString("</translationbundle>")
	l, err := voiceoverlocale.Load(voiceoverlocale.Files{Code: code, Strings: []byte(b.String())})
	if err != nil {
		t.Fatal(err)
	}
	return l
}

// In a locale VoiceOver says Chrome's words from its files, and AppKit's and
// its own in English.
func TestAnnounceLocale(t *testing.T) {
	loc := testVoiceOverLocale(t, "de")
	role := func(r string) string { return "ROLE " + voRoleMessages[r] }
	o := VoiceOverOptions{Locale: loc}
	cb := &FocusedElement{Role: ptr("checkbox"), Name: ptr("Agree"), NodeID: 1,
		AXState: AXState{Checked: ptr("false"), Required: true, Invalid: ptr("true")}}
	heading := &FocusedElement{Role: ptr("heading"), Name: ptr("Settings"), NodeID: 2, AXState: AXState{Level: ptr(2)}}
	email := &FocusedElement{Role: ptr("textbox"), Name: ptr("Email"), NodeID: 3, AXState: AXState{InputType: "email"}}
	date := &FocusedElement{Role: ptr("textbox"), ChromeRole: "Date", Name: ptr("Born"), NodeID: 4}
	for _, c := range []struct {
		fe   *FocusedElement
		lang Language
		want []string
	}{
		{cb, "", []string{"Agree", "unchecked", "required", "invalid data", role("checkbox")}},
		{cb, LanguageEnGB, []string{"Agree", "unticked", "required", "invalid data", role("checkbox")}},
		{heading, "", []string{"Settings", "100% TITLE 2"}}, // its no-break space a space
		{email, "", []string{"Email", "FIELD email"}},
		{date, "", []string{"Born", "CHROME Date"}},
	} {
		if got := AnnounceWith(c.fe, nil, c.lang, o); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s = %q, want %q", *c.fe.Role, got, c.want)
		}
	}
	for _, c := range []struct {
		name string
		fe   *FocusedElement
		want string
	}{
		{"button", &FocusedElement{Role: ptr("button"), Name: ptr("Go")}, role("button")},
		{"week", &FocusedElement{Role: ptr("textbox"), ChromeRole: "DateTime", Name: ptr("W"), AXState: AXState{InputType: "week"}}, "DATE week"},
		{"toggle button", &FocusedElement{Role: ptr("button"), Name: ptr("B"), AXState: AXState{Pressed: ptr("false")}}, "TOGGLE"},
		{"named status", &FocusedElement{Role: ptr("status"), Name: ptr("OK")}, "HEARD status"},
		{"unlabeled image", &FocusedElement{Role: ptr("image"), Name: ptr(""), VoiceOverImageAnnotation: VoiceOverImageEligible}, "MAC IMAGE"},
		// AppKit's words stay English (low confidence).
		{"tree item", &FocusedElement{Role: ptr("treeitem"), Name: ptr("a.go")}, "outline row"},
		{"text field", &FocusedElement{Role: ptr("textbox"), Name: ptr("Name")}, "edit text"},
	} {
		if got := VoiceOverRoleWords(c.fe, "", o); !slices.Contains(got, c.want) {
			t.Errorf("%s role words = %q, want %q among them", c.name, got, c.want)
		}
	}
	if got, want := VoiceOverWebAreaIn(loc), "WEB AREA"; got != want {
		t.Errorf("web area = %q, want %q", got, want)
	}
	if got, want := VoiceOverImageNameIn(loc, "the", VoiceOverImageEligible), "the. PROMPT"; got != want {
		t.Errorf("image name = %q, want %q", got, want)
	}
	if got, want := VoiceOverItemWith("", BrowseField{Role: "combobox", Name: "Size", AXState: AXState{SelectElement: true}}, o), "Size POPUP"; got != want {
		t.Errorf("select in the rotor = %q, want %q", got, want)
	}
	// A highlight's word is VoiceOver's, English.
	for r, want := range map[string]string{"deletion": role("deletion"), "insertion": role("insertion"), "mark": voHighlightWord, "link": ""} {
		if got := VoiceOverRunWord(loc, r); got != want {
			t.Errorf("VoiceOverRunWord(%q) = %q, want %q", r, got, want)
		}
	}
	// English afterwards is untouched.
	if got, want := Announce(heading, nil, ""), []string{"Settings", "heading level 2"}; !reflect.DeepEqual(got, want) {
		t.Errorf("English heading = %q, want %q", got, want)
	}
}

// Every role the table names has an English word, every DPUB and graphics
// role is named, and an internal role is one of voChromeRoleWords'.
func TestVoiceOverRoleMessages(t *testing.T) {
	for r := range voRoleMessages {
		if wordings[DefaultLanguage].roles[r] == "" {
			t.Errorf("%s has a message but no English word", r)
		}
	}
	for r := range roleWords {
		if (strings.HasPrefix(r, "doc-") || strings.HasPrefix(r, "graphics-")) && voRoleMessages[r] == "" {
			t.Errorf("%s has no message", r)
		}
	}
	for r := range voChromeRoleMessages {
		if voChromeRoleWords[r] == "" {
			t.Errorf("internal role %s has a message but no English word", r)
		}
	}
}

// A message a locale lacks stays English, and an English locale keeps
// VoiceOver's own words for the page and a heading.
func TestLocaleFallsBackToEnglish(t *testing.T) {
	few, err := voiceoverlocale.Load(voiceoverlocale.Files{Code: "xx", Strings: []byte(`<translationbundle lang="xx"><translation id="` + voRoleMessages["link"] + `">LINK</translation></translationbundle>`)})
	if err != nil {
		t.Fatal(err)
	}
	link := &FocusedElement{Role: ptr("link"), Name: ptr("Home")}
	button := &FocusedElement{Role: ptr("button"), Name: ptr("Go")}
	heading := &FocusedElement{Role: ptr("heading"), Name: ptr("Top"), AXState: AXState{Level: ptr(1)}}
	for _, c := range []struct {
		fe   *FocusedElement
		loc  *voiceoverlocale.Locale
		want string
	}{{link, few, "LINK"}, {button, few, "button"}, {heading, few, "heading level 1"}, {heading, testVoiceOverLocale(t, "en-GB"), "heading level 1"}} {
		if got := VoiceOverRoleWords(c.fe, "", VoiceOverOptions{Locale: c.loc}); !slices.Contains(got, c.want) {
			t.Errorf("%s in %s = %q, want %q", *c.fe.Role, voiceoverlocale.Code(c.loc), got, c.want)
		}
	}
	if got := VoiceOverWebAreaIn(testVoiceOverLocale(t, "en-GB")); got != VoiceOverWebArea {
		t.Errorf("en-GB web area = %q", got)
	}
	if got := NVDAUnlabeledImageRoleIn(few); got != "Unlabeled graphic" {
		t.Errorf("NVDA's image role = %q", got)
	}
}

// The locale words VoiceOver alone: NVDA's feed is the same in any.
func TestLocaleLeavesNVDA(t *testing.T) {
	fe := &FocusedElement{Role: ptr("heading"), Name: ptr("Top"), AXState: AXState{Level: ptr(1)}}
	in := func(loc *voiceoverlocale.Locale) []string {
		return NVDASaid(AnnounceAllSinceWith(fe, nil, nil, "", VoiceOverOptions{Locale: loc}, nil, nil))
	}
	if got, want := in(testVoiceOverLocale(t, "de")), in(nil); !reflect.DeepEqual(got, want) || len(got) == 0 {
		t.Errorf("NVDA = %q, want %q", got, want)
	}
}
