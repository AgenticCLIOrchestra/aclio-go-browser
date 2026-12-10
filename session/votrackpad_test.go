package session

import (
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
)

// Every Trackpad Commander gesture has its command: the VO key of Apple's
// command where the session has one, else an honest reason it does nothing
// more; Trackpad Commander's own words are VoiceOver's (voWords).
func TestVOTrackpadCommands(t *testing.T) {
	if len(voTrackpadCommands) != len(action.VOGestures()) {
		t.Errorf("%d commands for %d gestures", len(voTrackpadCommands), len(action.VOGestures()))
	}
	for _, g := range action.VOGestures() {
		cmd, ok := voTrackpadCommands[g]
		if !ok {
			t.Errorf("%s: no command", g)
			continue
		}
		if cmd.what == "" {
			t.Errorf("%s: no description", g)
		}
		_, why := voTrackpadNotSimulated[g]
		if (cmd.kind == voTrackpadNone) != why {
			t.Errorf("%s: kind %d, reason given %v", g, cmd.kind, why)
		}
		switch cmd.kind {
		case voTrackpadOn, voTrackpadOff, voTrackpadNone, voTrackpadSpeakItem:
			if cmd.key != "" {
				t.Errorf("%s: key %q, want none", g, cmd.key)
			}
		case voTrackpadEscape:
			if cmd.key != "Escape" {
				t.Errorf("%s: key %q, want Escape", g, cmd.key)
			}
		default:
			if !parseKey(cmd.key).vo {
				t.Errorf("%s: key %q isn't a VO key", g, cmd.key)
			}
		}
	}
	for g, want := range map[action.VOGestureName]string{
		action.VOGestureFlickRight:             "VO+ArrowRight",
		action.VOGestureFlickLeft:              "VO+ArrowLeft",
		action.VOGestureDoubleTap:              "VO+Space",
		action.VOGestureSplitTap:               "VO+Space",
		action.VOGestureTouch:                  "",
		action.VOGestureTap:                    "",
		action.VOGestureDrag:                   "",
		action.VOGestureTwoFingerFlickRight:    "VO+Shift+ArrowDown",
		action.VOGestureTwoFingerFlickLeft:     "VO+Shift+ArrowUp",
		action.VOGestureTwoFingerFlickDown:     "VO+A",
		action.VOGestureTwoFingerFlickUp:       "VO+A",
		action.VOGestureThreeFingerTap:         "VO+Shift+W",
		action.VOGestureTripleTap:              "VO+Fn+F3",
		action.VOGestureRotateClockwise:        "VO+Command+ArrowRight",
		action.VOGestureRotateCounterclockwise: "VO+Command+ArrowLeft",
		action.VOGestureFlickDown:              "VO+ArrowDown",
		action.VOGestureFlickUp:                "VO+ArrowUp",
		action.VOGestureTwoFingerScrub:         "Escape",
	} {
		if got := voTrackpadCommands[g].key; got != want {
			t.Errorf("%s: key %q, want %q", g, got, want)
		}
	}
	for g, want := range map[action.VOGestureName]voTrackpadKind{
		action.VOGestureVORotateClockwise:        voTrackpadOn,
		action.VOGestureVORotateCounterclockwise: voTrackpadOff,
		action.VOGestureFlickDown:                voTrackpadRotorStep,
		action.VOGestureFlickUp:                  voTrackpadRotorStep,
		action.VOGestureTwoFingerFlickUp:         voTrackpadReadTop,
		action.VOGestureTouch:                    voTrackpadSpeakItem,
		action.VOGestureTwoFingerFlickDown:       voTrackpadKey,
		action.VOGestureThreeFingerDoubleTap:     voTrackpadNone, // mute
		action.VOGestureThreeFingerTripleTap:     voTrackpadNone, // screen curtain
		action.VOGestureTwoFingerTap:             voTrackpadNone, // pause / resume
		action.VOGestureThreeFingerFlickDown:     voTrackpadNone, // scroll
	} {
		if got := voTrackpadCommands[g].kind; got != want {
			t.Errorf("%s: kind %d, want %d", g, got, want)
		}
	}
	if voWords["trackpadOn"] != "Trackpad Commander on" || voWords["trackpadOff"] != "Trackpad Commander off" {
		t.Errorf("Trackpad Commander's words: %q / %q", voWords["trackpadOn"], voWords["trackpadOff"])
	}
}

// With no screen reader listening, a gesture does nothing and says so.
func TestVoiceOverGestureNoAnnouncer(t *testing.T) {
	res, err := voiceOverGesture(&Browser{}, action.VOGestureFlickRight)
	if err != nil || res == nil {
		t.Fatalf("got %v, %v", res, err)
	}
	if _, err := voiceOverGesture(&Browser{}, "swipe"); err == nil {
		t.Error("an unknown gesture: want an error")
	}
}
