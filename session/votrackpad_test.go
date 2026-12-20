package session

import (
	"fmt"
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
		if (cmd.kind == voTrackpadCurtain) != (g == action.VOGestureThreeFingerTripleTap) {
			t.Errorf("%s: kind %d; only the three-finger triple-tap is the screen curtain", g, cmd.kind)
		}
		switch cmd.kind {
		case voTrackpadOn, voTrackpadOff, voTrackpadCurtain, voTrackpadSpeakItem, voTrackpadScroll, voTrackpadScrollPage, voTrackpadPause, voTrackpadMute:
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
		action.VOGestureFlickRight:               "VO+ArrowRight",
		action.VOGestureFlickLeft:                "VO+ArrowLeft",
		action.VOGestureDoubleTap:                "VO+Space",
		action.VOGestureSplitTap:                 "VO+Space",
		action.VOGestureTouch:                    "",
		action.VOGestureTap:                      "",
		action.VOGestureDrag:                     "",
		action.VOGestureTwoFingerFlickRight:      "VO+Shift+ArrowDown",
		action.VOGestureTwoFingerFlickLeft:       "VO+Shift+ArrowUp",
		action.VOGestureTwoFingerFlickDown:       "VO+A",
		action.VOGestureTwoFingerFlickUp:         "VO+A",
		action.VOGestureThreeFingerTap:           "",
		action.VOGestureTripleTap:                "VO+Fn+F3",
		action.VOGestureRotateClockwise:          "VO+Command+ArrowRight",
		action.VOGestureRotateCounterclockwise:   "VO+Command+ArrowLeft",
		action.VOGestureFlickDown:                "VO+ArrowDown",
		action.VOGestureFlickUp:                  "VO+ArrowUp",
		action.VOGestureTwoFingerScrub:           "Escape",
		action.VOGestureTwoFingerDoubleTapTop:    "VO+M",
		action.VOGestureTwoFingerDoubleTapBottom: "VO+D",
		action.VOGestureTwoFingerDoubleTapLeft:   "VO+Fn+F1+F1",
		action.VOGestureTwoFingerDoubleTapRight:  "VO+Fn+F2+F2",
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
		action.VOGestureThreeFingerDoubleTap:     voTrackpadMute,
		action.VOGestureThreeFingerTripleTap:     voTrackpadCurtain,
		action.VOGestureTwoFingerTap:             voTrackpadPause,
		action.VOGestureThreeFingerFlickDown:     voTrackpadScroll,
		action.VOGestureThreeFingerFlickUp:       voTrackpadScroll,
		action.VOGestureThreeFingerFlickLeft:     voTrackpadScroll,
		action.VOGestureThreeFingerFlickRight:    voTrackpadScroll,
		action.VOGestureThreeFingerTap:           voTrackpadScrollPage,
		action.VOGestureRotateClockwise:          voTrackpadRotor,
		action.VOGestureRotateCounterclockwise:   voTrackpadRotor,
	} {
		if got := voTrackpadCommands[g].kind; got != want {
			t.Errorf("%s: kind %d, want %d", g, got, want)
		}
	}
	// The edge double-taps are their keys, as NumPad Commander maps them.
	for _, g := range []action.VOGestureName{action.VOGestureTwoFingerDoubleTapTop, action.VOGestureTwoFingerDoubleTapBottom, action.VOGestureTwoFingerDoubleTapLeft, action.VOGestureTwoFingerDoubleTapRight} {
		if voTrackpadCommands[g].kind != voTrackpadKey || !voTrackpadEdgeTap(g) {
			t.Errorf("%s: kind %d, want a VO key run as NumPad Commander runs it", g, voTrackpadCommands[g].kind)
		}
	}
	if voNumPadCommands[voNumPadPlain]["Clear"].key != voTrackpadCommands[action.VOGestureTwoFingerDoubleTapBottom].key ||
		voNumPadCommands[voNumPadPlain]["NumpadEqual"].key != voTrackpadCommands[action.VOGestureTwoFingerDoubleTapTop].key ||
		voNumPadCommands[voNumPadPlain]["NumpadDivide"].key != voTrackpadCommands[action.VOGestureTwoFingerDoubleTapRight].key {
		t.Error("the edge double-taps' keys differ from NumPad Commander's for the same commands")
	}
	// In VoiceOver's open menu: flicks move, double-tap and split-tap
	// choose (voMenuKey's "Enter"), the scrub closes; nothing else.
	for g, want := range map[action.VOGestureName]string{
		action.VOGestureFlickDown: "ArrowDown", action.VOGestureFlickUp: "ArrowUp",
		action.VOGestureDoubleTap: "Enter", action.VOGestureSplitTap: "Enter", action.VOGestureTwoFingerScrub: "Escape",
	} {
		if got, _, ok := voTrackpadMenuKey(g); !ok || got != want {
			t.Errorf("%s in a menu: %q, %v; want %q", g, got, ok, want)
		}
	}
	for _, g := range []action.VOGestureName{action.VOGestureFlickRight, action.VOGestureTap, action.VOGestureTwoFingerFlickRight, action.VOGestureTwoFingerDoubleTapTop} {
		if k, _, ok := voTrackpadMenuKey(g); ok {
			t.Errorf("%s in a menu: %q, want refused", g, k)
		}
	}
	if voWords["trackpadOn"] != "Trackpad Commander on" || voWords["trackpadOff"] != "Trackpad Commander off" {
		t.Errorf("Trackpad Commander's words: %q / %q", voWords["trackpadOn"], voWords["trackpadOff"])
	}
	// The three-finger tap's scroll page, in Apple's example's words.
	if got := fmt.Sprintf(voWords["scrollPageAcross"], fmt.Sprintf(voWords["scrollPage"], 4, 15), 1, 2); got != "Page 4 of 15 and Horizontal page 1 of 2" {
		t.Errorf("the scroll page: %q", got)
	}
	if voWords["scrollOn"] == "" {
		t.Error("VO+Shift+S says nothing on entering scroll mode")
	}
	// VO+Shift+S is in the Commands menu and keyboard help.
	if got := voCommandDoc(parseKey("VO+Shift+S")); got != "Interact with scroll bars" {
		t.Errorf("VO+Shift+S: %q, want Interact with scroll bars", got)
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
