package session

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// pageLines are a <select> transcript's step headings and page lines: what
// the page got at each step (value, focus, events), without what the
// readers said or saw.
func pageLines(t *testing.T, golden string) []string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", golden))
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, l := range strings.Split(string(data), "\n") {
		if strings.HasPrefix(l, "#") || strings.HasPrefix(l, "page: ") {
			out = append(out, l)
		}
	}
	return out
}

// The emulation gives the page exactly what Chromium's own <select> does on
// Linux, step for step: the same values, focus and events. Only what the
// screen readers hear and see differs.
func TestSelectGoldensSamePage(t *testing.T) {
	emulated, linux := pageLines(t, "select.golden"), pageLines(t, "select_linux.golden")
	if len(linux) == 0 || !slices.Equal(emulated, linux) {
		for i := range min(len(emulated), len(linux)) {
			if emulated[i] != linux[i] {
				t.Fatalf("line %d: emulated %q, Linux %q", i, emulated[i], linux[i])
			}
		}
		t.Fatalf("emulated %d lines, Linux %d", len(emulated), len(linux))
	}
}
