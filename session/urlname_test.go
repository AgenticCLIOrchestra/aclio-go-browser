package session

import "testing"

// nameForURL follows vbufBase's getNameForURL.
func TestNameForURL(t *testing.T) {
	for url, want := range map[string]string{
		"":                                    "",
		"https://example.com/docs/report.pdf": "report",
		"https://example.com/docs/":           "docs",
		"https://example.com":                 "example.com",
		"https://example.com/":                "example.com",
		"https://example.com/search?q=cats":   "search q=cats",
		"https://example.com/page.html#top":   "page top",
		"https://example.com/a?x=1#y":         "a x=1 y",
		"/images/logo.png":                    "logo",
		"photo.jpeg":                          "photo",
		"mailto:ann@example.com":              "ann@example.com",
		"javascript:void(0)":                  "void(0)",
		"data:image/png;base64,AAAA":          "",
		"https://example.com/a-very-long-file-name-that-goes-on.html": "a-very-long-file-name-that-goe…",
	} {
		if got := nameForURL(url); got != want {
			t.Errorf("nameForURL(%q) = %q, want %q", url, got, want)
		}
	}
}

func TestUsefulContent(t *testing.T) {
	for text, want := range map[string]bool{"": false, "  ": false, "": false, "a": true, "    ": true} {
		if got := usefulContent(text); got != want {
			t.Errorf("usefulContent(%q) = %v, want %v", text, got, want)
		}
	}
}
