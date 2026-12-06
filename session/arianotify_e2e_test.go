package session

import (
	"reflect"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// ariaNotify: both readers speak the announcement; interrupt "all" cuts off
// what NVDA was still saying in the same batch.
func TestE2EAriaNotify(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/doc")
	if v, err := b.active.Evaluate(`() => typeof document.ariaNotify`); err != nil || v != "function" {
		t.Skipf("this Chromium has no ariaNotify (%v)", v)
	}
	TakeAnnouncements(b)
	said := func(code string) []preset.Announcement {
		t.Helper()
		Perform(b, []action.Action{js(code)})
		return TakeAnnouncements(b)
	}
	got := said(`document.ariaNotify('Saved 3 items')`)
	if !reflect.DeepEqual(preset.NVDASaid(got), []string{"Saved 3 items"}) || !reflect.DeepEqual(preset.VoiceOverSaid(got), []string{"Saved 3 items"}) {
		t.Errorf("ariaNotify: %+v", got)
	}
	got = said(`document.ariaNotify('First'); document.ariaNotify('Second', { interrupt: 'all' })`)
	if len(got) != 2 || !got[0].NVDACutOff || got[1].NVDACutOff || got[1].Text != "Second" {
		t.Errorf("interrupt all: %+v", got)
	}
	// VoiceOver: interrupt or priority "high" is NSAccessibilityPriorityHigh,
	// which cuts off what it was saying; otherwise it queues.
	if len(got) != 2 || !got[0].VoiceOverCutOff || got[1].VoiceOverCutOff {
		t.Errorf("interrupt all, VoiceOver: %+v", got)
	}
	got = said(`document.ariaNotify('First'); document.ariaNotify('Second', { priority: 'high' })`)
	if len(got) != 2 || got[0].NVDACutOff || !got[0].VoiceOverCutOff || got[1].VoiceOverCutOff {
		t.Errorf("priority high: %+v", got)
	}
	got = said(`document.ariaNotify('First'); document.ariaNotify('Second')`)
	if len(got) != 2 || got[0].NVDACutOff || got[0].VoiceOverCutOff || got[1].VoiceOverCutOff {
		t.Errorf("normal: %+v", got)
	}
}
