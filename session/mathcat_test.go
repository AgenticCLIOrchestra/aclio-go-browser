package session

import (
	"reflect"
	"testing"
)

// MathCAT's SSML as NVDA speaks it (convertSSMLTextForNVDA, for OneCore):
// characters and runs of text as items, breaks and prosody silent, a
// phoneme its text, the capital beep a sound, in MathCAT's language.
func TestMathSSMLSpeech(t *testing.T) {
	en, back := langItem("en"), langItem("")
	for _, c := range []struct {
		ssml string
		want []string
	}{
		{"<say-as interpret-as='characters'>x</say-as> squared", []string{en, "x", "squared", back}},
		{"<say-as interpret-as='characters'>x</say-as> squared  plus  1", []string{en, "x", "squared plus 1", back}},
		{"in base <break time='400ms'/> <say-as interpret-as='characters'>x</say-as>", []string{en, "in base", "x", back}},
		{"<prosody pitch='130%'>cap <say-as interpret-as='characters'>A</say-as></prosody> ", []string{en, "cap", "A", back}},
		{"<audio src='beep.mp4'>beep</audio> <phoneme alphabet='ipa' ph='eɪ'>a</phoneme>", []string{en, "(sound: capital beep)", "a", back}},
		{"end of math <break time='800ms'/>", []string{en, "end of math", back}},
	} {
		if got := mathSSMLSpeech(c.ssml, "en"); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%q: %q, want %q", c.ssml, got, c.want)
		}
	}
}

// NVDA's math navigation keys (navCommands.py) and their input help.
func TestMathNavCommands(t *testing.T) {
	for _, c := range []struct{ key, command, doc string }{
		{"ArrowLeft", "MovePrevious", "Move to previous item in math"},
		{"Control+Alt+ArrowRight", "MoveCellNext", "Move to next table cell or digit in math"},
		{"Control+Shift+ArrowUp", "ZoomOutAll", "Zoom out all the way in math"},
		{"Shift+Space", "ToggleSpeakMode", "Toggle math speech mode between read and describe"},
		{"Control+Enter", "WhereAmIAll", "Report global position in math"},
		{"Shift+End", "MoveColumnEnd", "Move to end of column in math"},
		{"Backspace", "MoveLastLocation", "Move back to last position in math"},
		{"0", "MoveTo0", "Jump to placemarker 10 in math"},
		{"Control+3", "SetPlacemarker3", "Set placemarker 3 in math"},
		{"Control+Shift+9", "Describe9", "Describe placemarker 9 in math"},
	} {
		k := parseKey(c.key)
		if got := mathNavCommands[gestureID(k)].command; got != c.command {
			t.Errorf("%s: command %q, want %q", c.key, got, c.command)
		}
		if doc, ok := mathCommandDoc(nil, k); !ok || doc != c.doc {
			t.Errorf("%s: input help %q (%v), want %q", c.key, doc, ok, c.doc)
		}
	}
	for key, doc := range map[string]string{"Escape": "Exit math interaction", "Control+c": "Copy navigation focus to clipboard"} {
		if got, ok := mathCommandDoc(nil, parseKey(key)); !ok || got != doc {
			t.Errorf("%s: input help %q (%v), want %q", key, got, ok, doc)
		}
	}
	for _, key := range []string{"Tab", "a", "Alt+ArrowLeft", "NVDA+ArrowLeft"} {
		if _, ok := mathCommandDoc(nil, parseKey(key)); ok {
			t.Errorf("%s: a math command, want none", key)
		}
	}
}
