package session

import "testing"

func TestInsertForNVDAKey(t *testing.T) {
	for in, want := range map[string]string{"NVDA+h": "Insert+h", "nvda+Control+F": "Insert+Control+F", "NVDA++": "Insert++", "Tab": "Tab", "Control+F": "Control+F"} {
		if got := insertForNVDAKey(in); got != want {
			t.Errorf("insertForNVDAKey(%q) = %q, want %q", in, got, want)
		}
	}
}
