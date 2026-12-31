package session

import (
	"slices"
	"strings"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// uiaProcessing maps (interrupt, priority) to the NotificationProcessing
// Chromium's MapPropertiesToUiaNotificationProcessing picks.
func TestUIAProcessing(t *testing.T) {
	for _, c := range []struct{ interrupt, priority, want string }{
		{"none", "normal", uiaAll},
		{"none", "high", uiaImportantAll},
		{"all", "normal", uiaMostRecent},
		{"all", "high", uiaImportantMostRecent},
		{"pending", "normal", uiaCurrentThenMost},
		{"pending", "high", uiaImportantMostRecent},
	} {
		if got := uiaProcessing(ariaNotification{Interrupt: c.interrupt, Priority: c.priority}); got != c.want {
			t.Errorf("interrupt %q, priority %q: %s, want %s", c.interrupt, c.priority, got, c.want)
		}
	}
}

// VoiceOver drops a normal-priority (Medium) ariaNotify while it still has
// speech in the batch not cut off, and keeps it out of VO-N; silent, or the
// speech cut off, it speaks it. High priority always speaks, cutting off.
// NVDA speaks every one.
func TestAriaNotifyVoiceOverMedium(t *testing.T) {
	const normal = `{"text":"Saved","priority":"normal","interrupt":"none"}`
	const high = `{"text":"Saved","priority":"high","interrupt":"none"}`
	focus := preset.Announcement{Text: "Save, button", NVDA: true, VoiceOver: true}
	sound := preset.Announcement{Text: "(sound: wrap)", VoiceOver: true}
	for _, c := range []struct {
		name    string
		said    []preset.Announcement
		raw     string
		spoken  bool // VoiceOver says it
		dropped bool
	}{
		{"silent", nil, normal, true, false},
		{"only a sound", []preset.Announcement{sound}, normal, true, false},
		{"NVDA alone speaking", []preset.Announcement{{Text: "Save button", NVDA: true}}, normal, true, false},
		{"focus speech cut off", []preset.Announcement{{Text: "Save, button", VoiceOver: true, VoiceOverCutOff: true}}, normal, true, false},
		{"focus speech", []preset.Announcement{focus}, normal, false, true},
		{"interrupt all, still Medium", []preset.Announcement{focus}, `{"text":"Saved","priority":"normal","interrupt":"all"}`, false, true},
		{"high", []preset.Announcement{focus}, high, true, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			a := &announcer{batching: true, said: append([]preset.Announcement(nil), c.said...)}
			ariaNotify(a, c.raw)
			got := a.said[len(c.said):]
			nvda := preset.NVDASaid(got)
			if len(nvda) != 1 || nvda[0] != "Saved" {
				t.Errorf("NVDA said %q, want [Saved]", nvda)
			}
			vo := preset.VoiceOverSaid(got)
			if spoken := len(vo) == 1 && vo[0] == "Saved"; spoken != c.spoken || (!c.spoken && len(vo) != 0) {
				t.Errorf("VoiceOver said %q, spoken want %v", vo, c.spoken)
			}
			var notes, dropped []string
			if a.vo != nil {
				notes, dropped = a.vo.notifications, a.vo.dropped
			}
			if (len(dropped) == 1) != c.dropped || (len(notes) == 1) != c.spoken {
				t.Errorf("dropped %q, VO-N %q", dropped, notes)
			}
			if c.raw == high && !a.said[0].VoiceOverCutOff {
				t.Errorf("high priority didn't cut off %q", a.said[0].Text)
			}
			if c.dropped && a.said[0].VoiceOverCutOff {
				t.Errorf("a dropped one cut off %q", a.said[0].Text)
			}
		})
	}
	t.Run("reported once", func(t *testing.T) {
		b := &Browser{announcer: &announcer{batching: true, said: []preset.Announcement{focus}}}
		ariaNotify(b.announcer, normal)
		msg := voDroppedReported(b)
		if msg == nil || !strings.Contains(*msg, `VoiceOver dropped "Saved"`) {
			t.Fatalf("result %v", msg)
		}
		if again := voDroppedReported(b); again != nil {
			t.Errorf("reported again: %q", *again)
		}
	})
	t.Run("NVDA's braille message", func(t *testing.T) {
		// event_UIA_notification's ui.message: the text brailled too, after
		// the speech, whatever the speech mode; VoiceOver's items as
		// without NVDA's braille.
		plain := &announcer{batching: true, said: []preset.Announcement{focus}, nvda: &nvdaState{}}
		ariaNotify(plain, normal)
		_, a := nvdaBrailleTestBrowser()
		a.batching, a.said = true, []preset.Announcement{focus}
		ariaNotify(a, normal)
		if got := nvdaBrailleShownNow(a); !slices.Equal(got, []string{"Saved"}) {
			t.Errorf("brailled %q, want [Saved]", got)
		}
		if got, want := preset.VoiceOverSaid(a.said), preset.VoiceOverSaid(plain.said); !slices.Equal(got, want) {
			t.Errorf("VoiceOver said %q, want %q", got, want)
		}
		if got := preset.NVDASaid(a.said); !slices.Equal(got, []string{"Save, button", "Saved"}) {
			t.Errorf("NVDA said %q", got)
		}
		_, a = nvdaBrailleTestBrowser()
		a.nvda.speech = preset.NVDASpeechOff
		ariaNotify(a, normal)
		if got := nvdaBrailleShownNow(a); !slices.Equal(got, []string{"Saved"}) {
			t.Errorf("speech off: brailled %q, want [Saved]", got)
		}
		// Dropped with one of NVDA's own windows in front: nothing brailled.
		_, a = nvdaBrailleTestBrowser()
		a.nvda.message = &browseableMsg{}
		ariaNotify(a, normal)
		if got := nvdaBrailleShownNow(a); got != nil {
			t.Errorf("NVDA's window in front: brailled %q", got)
		}
	})
}
