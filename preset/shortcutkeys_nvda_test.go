package preset

import (
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/nvdalocale"
)

// NVDAKeyboardShortcuts is getKeyboardShortcutsSpeech: shortcuts split on
// two spaces, each on ", " / " " (sequential) or "+" / " + ", one-character
// keys named by processSpeechSymbol whatever their level, the rest as is.
func TestNVDAKeyboardShortcuts(t *testing.T) {
	for _, c := range []struct{ in, want string }{
		{"", ""},
		{"Shift+?", "Shift+question"},
		{"?", "question"},
		{"+", "plus"},
		{"Control+S", "Control+S"},
		{"Control+S  Shift+?", "Control+S  Shift+question"},
		{"NVDA + ,", "NVDA + comma"},
		{"Control+Shift++", "Control+Shift+plus"},
		{"Alt, F, L, Y 1", "Alt, F, L, Y 1"},
		{"Alt, !", "Alt, bang"},
		{"Control+PageDown", "Control+PageDown"},
		{"Alt+⠃", "Alt+braille 1 2"},
		{"Alt+é", "Alt+é"},
	} {
		if got := NVDAKeyboardShortcuts(nil, nil, c.in); got != c.want {
			t.Errorf("%q = %q, want %q", c.in, got, c.want)
		}
	}

	// The user's symbols for the processor's locale come first.
	user := &NVDASettings{UserSymbols: map[string][]NVDAUserSymbol{"en": {{Symbol: "?", Replacement: "query"}}}}
	if got, want := NVDAKeyboardShortcuts(nil, user, "Shift+?"), "Shift+query"; got != want {
		t.Errorf("with a user symbol = %q, want %q", got, want)
	}

	// In NVDA's language: its symbols over English's.
	loc, err := nvdalocale.Load(
		nvdalocale.Files{Code: "xx", Symbols: []byte("symbols:\n?\tFRAGE\tall\n")},
		nvdalocale.Files{Code: "en", Symbols: []byte("symbols:\n?\tquestion\tall\n!\tbang\tall\n+\tplus\tsome\n")},
	)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := NVDAKeyboardShortcuts(loc, nil, "Shift+?  Alt+!"), "Shift+FRAGE  Alt+bang"; got != want {
		t.Errorf("in xx = %q, want %q", got, want)
	}
	xxUser := &NVDASettings{UserSymbols: map[string][]NVDAUserSymbol{"xx": {{Symbol: "!", Replacement: "AUSRUF"}}}}
	if got, want := NVDAKeyboardShortcuts(loc, xxUser, "Alt+!"), "Alt+AUSRUF"; got != want {
		t.Errorf("in xx with a user symbol = %q, want %q", got, want)
	}
}
