package session

import (
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
)

// Blink's NavigationPolicyFromEvent: only Control (Command on a Mac)
// without Shift opens the page's new tab in the background.
func TestPopupInBackground(t *testing.T) {
	for _, c := range []struct {
		act  action.Action
		want bool
	}{
		{action.Action{Type: action.TypePress, Data: action.Press{Key: "Enter"}}, false},
		{action.Action{Type: action.TypePress, Data: action.Press{Key: "Space"}}, false},
		{action.Action{Type: action.TypePress, Data: action.Press{Key: "Control+Enter"}}, true},
		{action.Action{Type: action.TypePress, Data: action.Press{Key: "Meta+Enter"}}, true},
		{action.Action{Type: action.TypePress, Data: action.Press{Key: "Command+Enter"}}, true},
		{action.Action{Type: action.TypePress, Data: action.Press{Key: "Shift+Enter"}}, false},
		{action.Action{Type: action.TypePress, Data: action.Press{Key: "Control+Shift+Enter"}}, false},
		{action.Action{Type: action.TypePress, Data: action.Press{Key: "VO+Space"}}, false},
		{action.Action{Type: action.TypePress, Data: action.Press{Key: "NVDA+Control+Enter"}}, false},
		{action.Action{Type: action.TypeClick, Data: action.Click{}}, false},
	} {
		if got := popupInBackground(c.act); got != c.want {
			t.Errorf("popupInBackground(%v) = %v, want %v", c.act.Data, got, c.want)
		}
	}
}
