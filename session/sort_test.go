package session

import "testing"

// aria-sort as Chromium reads it, kept for headers only.
func TestAriaSort(t *testing.T) {
	str := func(s string) *string { return &s }
	for v, want := range map[string]string{"": "", "none": "", " Ascending ": "ascending", "descending": "descending", "bogus": "other"} {
		got := ""
		if s := ariaSort(v); s != nil {
			got = *s
		}
		if got != want {
			t.Errorf("ariaSort(%q) = %q, want %q", v, got, want)
		}
	}
	if headerSort(str("cell"), str("ascending")) != nil || headerSort(nil, str("ascending")) != nil {
		t.Error("a sort state kept off a header")
	}
	if s := headerSort(str("rowheader"), str("descending")); s == nil || *s != "descending" {
		t.Errorf("rowheader: %v", s)
	}
}
