package session

import (
	"strings"
	"testing"
)

func TestReportCommandOf(t *testing.T) {
	for k, want := range map[string]reportCommand{
		"NVDA+ArrowUp":         reportLine,
		"Insert+Shift+ArrowUp": reportSelection,
		"NVDA+Tab":             reportFocus,
		"CapsLock+t":           reportTitle,
		"NVDA+k":               reportLink,
		"NVDA+f":               reportFormatting,
		"NVDA+d":               reportDetails,
		"NVDA+c":               reportClipboard,
		"NVDA+Shift+Tab":       reportNone,
		"NVDA+Control+c":       reportNone, // saves NVDA's configuration
		"NVDA+Shift+f":         reportNone, // formatting at the review cursor
		"ArrowUp":              reportNone,
		"Control+c":            reportNone,
		"NVDA+ArrowDown":       reportNone, // say all
	} {
		if got := reportCommandOf(parseKey(k)); got != want {
			t.Errorf("reportCommandOf(%q) = %v, want %v", k, got, want)
		}
	}
}

// NVDA says the selected text, or from 512 characters on how many.
func TestSelectedMessage(t *testing.T) {
	for text, want := range map[string]string{
		"a":                      "a selected",
		" ":                      "space selected",
		"hello  \n world":        "hello world selected",
		strings.Repeat("x", 511): strings.Repeat("x", 511) + " selected",
		strings.Repeat("x", 512): "512 characters selected",
	} {
		if got := selectedMessage(nil, nil, []rune(text)); got != want {
			t.Errorf("selectedMessage(%.20q) = %.40q, want %.40q", text, got, want)
		}
	}
}
