package session

import (
	"reflect"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/preset"
	"github.com/mxschmitt/playwright-go"
)

// What VoiceOver says as the item under its cursor changes: what focus
// speech says for the same change (nothing for a state Chromium posts no
// notification for), a progress bar its new value (a
// percentage of its range) per its setting; nothing without a known item
// before, or for another element.
func TestVoCursorStateSpeech(t *testing.T) {
	box := func(checked string) *preset.FocusedElement {
		return &preset.FocusedElement{NodeID: 5, Role: ptr("checkbox"), Name: ptr("Agree"), AXState: preset.AXState{Checked: ptr(checked)}}
	}
	radio := func(checked string) *preset.FocusedElement {
		return &preset.FocusedElement{NodeID: 9, Role: ptr("radio"), Name: ptr("Express"), PosInSet: ptr(2), SetSize: ptr(3), AXState: preset.AXState{Checked: ptr(checked)}}
	}
	menuCheck := func(checked string) *preset.FocusedElement {
		return &preset.FocusedElement{NodeID: 10, Role: ptr("menuitemcheckbox"), Name: ptr("Show grid"), AXState: preset.AXState{Checked: ptr(checked)}}
	}
	disclosure := func(expanded bool) *preset.FocusedElement {
		return &preset.FocusedElement{NodeID: 6, Role: ptr("button"), Name: ptr("More"), AXState: preset.AXState{Expanded: ptr(expanded)}}
	}
	bar := func(v string) *preset.FocusedElement {
		return &preset.FocusedElement{NodeID: 7, Role: ptr("progressbar"), Name: ptr("Upload"), Value: ptr(v)}
	}
	ranged := func(v string) *preset.FocusedElement {
		b := bar(v)
		b.ValueMin, b.ValueMax = new(float64), new(float64)
		*b.ValueMax = 200
		return b
	}
	withState := func(fe *preset.FocusedElement, set func(*preset.AXState)) *preset.FocusedElement {
		set(&fe.AXState)
		return fe
	}
	// An option under the cursor, as voAlone gives it (no context).
	option := func(selected bool) *preset.FocusedElement {
		return &preset.FocusedElement{NodeID: 8, Role: ptr("option"), Name: ptr("Pears"), AXState: preset.AXState{Selected: &selected}}
	}
	stepBar := &preset.FocusedElement{NodeID: 7, Role: ptr("progressbar"), Name: ptr("Upload"), Value: ptr("2"), AXState: preset.AXState{ValueText: ptr("Step 2")}}
	def := voAnnounceSettings{}
	tone := voAnnounceSettings{progress: preset.VoiceOverProgressPlayTone}
	off := voAnnounceSettings{progress: preset.VoiceOverProgressDoNothing}
	for _, c := range []struct {
		name      string
		s         voAnnounceSettings
		cur, prev *preset.FocusedElement
		want      []string
	}{
		{"checked", def, box("true"), box("false"), []string{"checked", "Agree", "checkbox"}},
		{"unchecked", def, box("false"), box("true"), []string{"unchecked", "Agree", "checkbox"}},
		{"expanded", def, disclosure(true), disclosure(false), []string{"More", "expanded", "button"}},
		{"no change", def, box("true"), box("true"), []string{}},
		{"unknown before", def, box("true"), nil, nil},
		{"another element", def, box("true"), disclosure(false), nil},
		{"progress", def, bar("40"), bar("10"), []string{"40 percent"}},
		{"progress of its range", def, ranged("100"), ranged("40"), []string{"50 percent"}},
		{"progress valuetext", def, stepBar, bar("1"), []string{"Step 2"}},
		{"progress unchanged", def, bar("40"), bar("40"), nil},
		{"progress tone", tone, bar("40"), bar("10"), []string{voProgressTone}},
		{"progress off", off, bar("40"), bar("10"), nil},
		// States Chromium posts VoiceOver no notification for: nothing.
		{"disabled", def, withState(disclosure(false), func(s *preset.AXState) { s.Disabled = true }), disclosure(false), []string{}},
		{"aria-current", def, withState(disclosure(false), func(s *preset.AXState) { s.Current = ptr("page") }), disclosure(false), []string{}},
		{"aria-haspopup", def, withState(disclosure(false), func(s *preset.AXState) { s.HasPopup = ptr("menu") }), disclosure(false), []string{}},
		{"required", def, withState(box("false"), func(s *preset.AXState) { s.Required = true }), box("false"), []string{}},
		{"aria-selected", def, option(true), option(false), []string{}},
		{"checked, disabled too", def, withState(box("true"), func(s *preset.AXState) { s.Disabled = true }), box("false"), []string{"checked", "Agree", "checkbox"}},
		// The same value change from Chromium for "mixed", a radio button and
		// a menu item checkbox (not recorded): the control again.
		{"mixed", def, box("mixed"), box("false"), []string{"mixed", "Agree", "checkbox"}},
		{"radio", def, radio("true"), radio("false"), []string{"selected", "Express", "radio button"}},
		{"radio unchecked", def, radio("false"), radio("true"), []string{"unselected", "Express", "radio button"}},
		{"menu item checkbox", def, menuCheck("true"), menuCheck("false"), []string{"checked", "Show grid", "menu item"}},
		// The progress settings are for progress bars alone.
		{"checkbox, progress off", off, box("true"), box("false"), []string{"checked", "Agree", "checkbox"}},
	} {
		if got := voCursorStateSpeech(preset.LanguageEnUS, nil, c.s, c.cur, c.prev); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
}

// A row count change says "N rows added" or "N rows removed", a tone or
// nothing; a status's text is said only when its live region doesn't say
// it, as a tone or nothing.
func TestVoCursorRowsAndStatusSpeech(t *testing.T) {
	for _, c := range []struct {
		s          voAnnounceSettings
		prev, rows int
		want       []string
	}{
		{voAnnounceSettings{}, 0, 5, []string{"5 rows added"}},
		{voAnnounceSettings{}, 3, 4, []string{"1 row added"}},
		{voAnnounceSettings{}, 5, 3, []string{"2 rows removed"}},
		{voAnnounceSettings{}, 2, 1, []string{"1 row removed"}},
		{voAnnounceSettings{rows: preset.VoiceOverRowsSpeakUpdate}, 4, 0, []string{"4 rows removed"}},
		{voAnnounceSettings{}, 3, 3, nil},
		{voAnnounceSettings{rows: preset.VoiceOverRowsPlayTone}, 3, 5, []string{voRowsTone}},
		{voAnnounceSettings{rows: preset.VoiceOverRowsDoNothing}, 3, 5, nil},
	} {
		if got := voRowsSpeech(c.s, c.prev, c.rows); !reflect.DeepEqual(got, c.want) {
			t.Errorf("rows %d to %d, %+v: %q, want %q", c.prev, c.rows, c.s, got, c.want)
		}
	}
	for _, c := range []struct {
		s    voAnnounceSettings
		text string
		live bool
		want []string
	}{
		{voAnnounceSettings{}, "Saved", false, []string{"Saved"}},
		{voAnnounceSettings{}, "Saved", true, nil}, // its live region says it
		{voAnnounceSettings{}, "", false, nil},
		{voAnnounceSettings{status: preset.VoiceOverStatusSpeakText}, "Saved", false, []string{"Saved"}},
		{voAnnounceSettings{status: preset.VoiceOverStatusPlayTone}, "Saved", true, []string{voStatusTone}},
		{voAnnounceSettings{status: preset.VoiceOverStatusDoNothing}, "Saved", false, nil},
	} {
		if got := voStatusSpeech(c.s, c.text, c.live); !reflect.DeepEqual(got, c.want) {
			t.Errorf("status %q live %v, %+v: %q, want %q", c.text, c.live, c.s, got, c.want)
		}
	}
}

// The setters change the Browser's settings, and a running announcer's.
func TestSetVoiceOverAnnounce(t *testing.T) {
	b := &Browser{announcer: &announcer{}}
	SetVoiceOverStatusChanges(b, preset.VoiceOverStatusDoNothing)
	SetVoiceOverProgressChanges(b, preset.VoiceOverProgressPlayTone)
	SetVoiceOverRowChanges(b, preset.VoiceOverRowsDoNothing)
	want := voAnnounceSettings{status: preset.VoiceOverStatusDoNothing, progress: preset.VoiceOverProgressPlayTone, rows: preset.VoiceOverRowsDoNothing}
	if b.voiceOverAnnounce != want || b.announcer.voAnnounce != want {
		t.Errorf("Browser %+v, announcer %+v, want %+v", b.voiceOverAnnounce, b.announcer.voAnnounce, want)
	}
}

// With web announcements off a live status under the cursor is spoken by the
// cursor setting, as its live region says nothing.
func TestVoStatusLiveWithAnnouncementsOff(t *testing.T) {
	for _, c := range []struct {
		off  bool
		want []string
	}{{false, nil}, {true, []string{"Saved"}}} {
		a := &announcer{voWeb: voWebSettings{announcementsOff: c.off}}
		if got := voStatusSpeech(a.voAnnounce, "Saved", voWebAnnouncements(a)); !reflect.DeepEqual(got, c.want) {
			t.Errorf("off %v: %q, want %q", c.off, got, c.want)
		}
	}
}

// The VoiceOver cursor has moved off the watched item when focus moved and
// the cursor follows it (cursor tracking on); with tracking off, it stays.
func TestVoCursorMovedOff(t *testing.T) {
	type stubPage struct{ playwright.Page }
	for _, tc := range []struct {
		name      string
		untracked bool
		want      bool
	}{
		{"tracking on", false, true},
		{"tracking off", true, false},
	} {
		a := &announcer{page: &stubPage{}, vo: &voState{}}
		cur := voCursorOf(a)
		cur.untracked, cur.backend = tc.untracked, 10
		a.vo.watch = voWatch{page: a.page, backend: 10, token: 1}
		if voCursorMovedOff(a) {
			t.Errorf("%s: moved off before focus moved", tc.name)
		}
		voFollowFocus(a, 11, nil) // the menu button's menu item
		if got := voCursorMovedOff(a); got != tc.want {
			t.Errorf("%s: moved off %v, want %v", tc.name, got, tc.want)
		}
		// The next round watches the item the cursor followed focus to.
		a.vo.watch.backend = voCursorBackend(a)
		if voCursorMovedOff(a) {
			t.Errorf("%s: moved off once watched", tc.name)
		}
	}
}
