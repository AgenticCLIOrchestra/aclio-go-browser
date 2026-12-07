package session

import "testing"

func TestVoDigitsKeepsVoiceOverCounts(t *testing.T) {
	for in, want := range map[string]string{
		"Total 123":          "Total 1 2 3",
		"12 items":           "12 items",
		"1 of 12":            "1 of 12",
		"heading level 2":    "heading level 2",
		"list 12 items 2026": "list 12 items 2 0 2 6",
		"12 spaces":          "12 spaces",
		// Page text shaped like VoiceOver's counts stays whole too (documented).
		"Page 3 of 12, 15 items left": "Page 3 of 12, 15 items left",
	} {
		if got := voDigits(in); got != want {
			t.Errorf("voDigits(%q) = %q, want %q", in, got, want)
		}
	}
}
