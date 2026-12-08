package session

import "testing"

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
