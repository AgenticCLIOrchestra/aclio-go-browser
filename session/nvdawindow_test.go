package session

import (
	"reflect"
	"slices"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// pageInBackground is true while one of NVDA's own windows is open, a
// browseable message too, and false with none or no NVDA.
func TestPageInBackground(t *testing.T) {
	if pageInBackground(nil) {
		t.Error("no NVDA: in the background")
	}
	if pageInBackground(&nvdaState{}) {
		t.Error("no window open: in the background")
	}
	for name, st := range map[string]*nvdaState{
		"Elements List":      {dialog: &elementsList{}},
		"settings dialog":    {settingsPanel: &settingsPanel{}},
		"Find dialog":        {find: &findDialog{}},
		`"0 matches"`:        {notFound: "x"},
		"NVDA menu":          {nvdaMenu: &nvdaMenu{}},
		"Exit dialog":        {exitDialog: &exitDialog{}},
		"Factory Defaults":   {factoryUndo: &factoryUndoBox{}},
		"browseable message": {message: &browseableMsg{}},
	} {
		if !pageInBackground(st) {
			t.Errorf("%s open: not in the background", name)
		}
	}
}

// With one of NVDA's own windows in front, an ariaNotify call gives
// VoiceOver's item alone, cutting none of NVDA's speech off
// (event_UIA_notification returns before cancelSpeech).
func TestAriaNotifyPageInBackground(t *testing.T) {
	before := func() []preset.Announcement {
		return []preset.Announcement{{Text: "Elements List", NVDA: true}, {Text: "dialog", NVDA: true}}
	}
	const raw = `{"text":"Saved  draft","interrupt":"all","priority":"high"}`
	a := &announcer{batching: true, said: before(), nvda: &nvdaState{dialog: &elementsList{}}}
	ariaNotify(a, raw)
	want := append(before(), preset.Announcement{Text: "Saved draft", VoiceOver: true})
	if !reflect.DeepEqual(a.said, want) {
		t.Errorf("window open: said %+v, want %+v", a.said, want)
	}
	// With VoiceOver's web announcements off too, nothing.
	a = &announcer{batching: true, said: before(), nvda: &nvdaState{dialog: &elementsList{}}, voWeb: voWebSettings{announcementsOff: true}}
	ariaNotify(a, raw)
	if !reflect.DeepEqual(a.said, before()) {
		t.Errorf("window open, web announcements off: said %+v", a.said)
	}
	// The window closed, NVDA speaks it, cutting its speech off.
	a = &announcer{batching: true, said: before(), nvda: &nvdaState{}}
	ariaNotify(a, raw)
	if n := len(a.said); n != 3 || a.said[2] != (preset.Announcement{Text: "Saved draft", NVDA: true, VoiceOver: true}) || !a.said[0].NVDACutOff {
		t.Errorf("window closed: said %+v", a.said)
	}
}

// With one of NVDA's own windows in front, the page's focus moving or the
// focused element changing gives VoiceOver's items alone, the same as with
// no window open, NVDA's speech and state left as they were; the focus NVDA
// last heard of is kept, for closing the window (backgroundFocusMoved).
func TestBackgroundFocusVO(t *testing.T) {
	button := func(expanded bool) *preset.FocusedElement {
		fe := &preset.FocusedElement{Role: ptr("button"), Name: ptr("Menu"), NodeID: 7}
		fe.Expanded = ptr(expanded)
		return fe
	}
	field := &preset.FocusedElement{Role: ptr("textbox"), Name: ptr("Email"), NodeID: 9}
	for _, c := range []struct {
		name      string
		last, now *preset.FocusedElement
		moved     bool
	}{
		{"state change", button(false), button(true), false},
		{"focus moved", button(false), field, true},
	} {
		// With no window open: both readers' items.
		closed := &announcer{nvda: &nvdaState{mode: action.NVDAModeFocus}, last: c.last}
		announceFocus(closed, c.now)
		wantVO := voOnly(closed.said)
		if len(wantVO) == 0 || !slices.ContainsFunc(closed.said, func(it preset.Announcement) bool { return it.NVDA }) {
			t.Fatalf("%s, no window: said %+v, want both readers' items", c.name, closed.said)
		}
		a := &announcer{nvda: &nvdaState{mode: action.NVDAModeFocus, settingsPanel: &settingsPanel{}}, last: c.last}
		backgroundFocusVO(a, c.now, false, c.moved)
		if !reflect.DeepEqual(a.said, wantVO) {
			t.Errorf("%s, window open: said %+v, want VoiceOver's %+v", c.name, a.said, wantVO)
		}
		if !a.nvda.bgHeld || a.nvda.bgFocus != c.last || a.nvda.lastSpeech != nil {
			t.Errorf("%s, window open: held %v %+v, NVDA's last speech %q", c.name, a.nvda.bgHeld, a.nvda.bgFocus, a.nvda.lastSpeech)
		}
		// A second event keeps the focus NVDA last heard of.
		a.last = c.now
		backgroundFocusVO(a, button(false), false, true)
		if a.nvda.bgFocus != c.last {
			t.Errorf("%s, second event: held %+v, want %+v", c.name, a.nvda.bgFocus, c.last)
		}
		if held, ok := releaseBackgroundFocus(a.nvda); !ok || held != c.last || a.nvda.bgHeld || a.nvda.bgFocus != nil {
			t.Errorf("%s: released %+v %v, state %v %+v", c.name, held, ok, a.nvda.bgHeld, a.nvda.bgFocus)
		}
	}
	// A change queued for NVDA alone: nothing, VoiceOver going on from the
	// element it last heard of (changeNVDA).
	a := &announcer{nvda: &nvdaState{dialog: &elementsList{}}, last: button(false)}
	now := button(true)
	backgroundFocusVO(a, now, true, false)
	if len(a.said) != 0 || a.voFor != now || a.voLast == nil || a.voLast.NodeID != 7 {
		t.Errorf("NVDA alone: said %+v, VoiceOver from %+v for %+v", a.said, a.voLast, a.voFor)
	}

	// Closing: the focus is spoken again only when it moved from the one
	// NVDA last heard of (browseMode's _lastFocusObj), not to the document.
	for _, c := range []struct {
		name      string
		held, now *preset.FocusedElement
		want      bool
	}{
		{"same element changed", button(false), button(true), false},
		{"moved", button(false), field, true},
		{"from the document", nil, field, true},
		{"to the document", field, nil, false},
	} {
		if got := backgroundFocusMoved(c.held, c.now); got != c.want {
			t.Errorf("backgroundFocusMoved %s: %v, want %v", c.name, got, c.want)
		}
	}
}
