package session

import (
	"reflect"
	"testing"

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
