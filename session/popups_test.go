package session

import (
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
)

// Blink's NavigationPolicyFromCurrentEvent: only Enter with the platform's
// new-tab modifier (Control, or Command on a Mac) and neither Shift nor Alt
// opens the page's new tab in the background.
func TestPopupInBackground(t *testing.T) {
	press := func(k string) action.Action {
		return action.Action{Type: action.TypePress, Data: action.Press{Key: k}}
	}
	for _, c := range []struct {
		goos string
		act  action.Action
		want bool
	}{
		{"linux", press("Enter"), false},
		{"linux", press("Space"), false},
		{"linux", press("Control+Enter"), true},
		{"linux", press("Control+NumpadEnter"), true},
		{"windows", press("Control+Enter"), true},
		{"linux", press("Meta+Enter"), false},
		{"linux", press("Command+Enter"), false},
		{"linux", press("Control+Space"), false},
		{"linux", press("Control+Alt+Enter"), false},
		{"linux", press("Shift+Enter"), false},
		{"linux", press("Control+Shift+Enter"), false},
		{"linux", press("VO+Space"), false},
		{"linux", press("NVDA+Control+Enter"), false},
		{"linux", action.Action{Type: action.TypeClick, Data: action.Click{}}, false},
		{"darwin", press("Meta+Enter"), true},
		{"darwin", press("Command+Enter"), true},
		{"darwin", press("Control+Enter"), false},
		{"darwin", press("Command+Shift+Enter"), false},
	} {
		if got := popupInBackgroundOn(c.act, c.goos); got != c.want {
			t.Errorf("popupInBackgroundOn(%v, %s) = %v, want %v", c.act.Data, c.goos, got, c.want)
		}
	}
}
