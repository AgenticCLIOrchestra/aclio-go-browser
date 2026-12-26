package session

import "testing"

func TestNativeComboHost(t *testing.T) {
	for _, c := range []struct {
		tag, typ  string
		sel, want bool
	}{
		{"div", "", false, false},
		{"input", "text", false, false},
		{"input", "", false, false},
		{"button", "", false, true},
		{"input", "button", false, true},
		{"input", "submit", false, true},
		{"select", "", true, true},
	} {
		if got := nativeComboHost(c.tag, c.typ, c.sel); got != c.want {
			t.Errorf("%+v: %v", c, got)
		}
	}
}
