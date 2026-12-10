package session

import (
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

func TestVoiceOverSymbolsIgnoreEmojiSelector(t *testing.T) {
	groups := []preset.VoiceOverPunctuationGroup{{Name: "Hearts", Base: preset.VoiceOverPunctuationAll, Entries: []preset.VoiceOverPunctuationEntry{
		{Symbol: "❤️", Action: preset.VoiceOverPunctuationIgnore},
	}}}
	if got, want := voiceOverSymbols("", "I ❤️ you", "Hearts", groups), "I ❤️ you"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
