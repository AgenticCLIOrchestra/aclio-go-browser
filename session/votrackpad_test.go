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
	// Command-drag in a text field: Apple's granularities in its order,
	// word first, each a VO text command, said by its name.
	if want := []string{"w", "l", "s", "p"}; fmt.Sprint(voGranularities) != fmt.Sprint(want) {
		t.Errorf("granularities %q, want %q", voGranularities, want)
	}
	for _, g := range voGranularities {
		if want := map[string]string{"w": "Word", "l": "Line", "s": "Sentence", "p": "Paragraph"}[g]; voWords[voGranularityWords[g]] != want || voTextUnits[g] == "" {
			t.Errorf("granularity %q: says %q, want %q (unit %q)", g, voWords[voGranularityWords[g]], want, voTextUnits[g])
		}
	}
	// The units the flicks step through, and the one each flick reads.
	text := []rune("One. Two.\n\nThree four. Five")
	ft := voFieldText{text: text, lines: fieldLines(text, nil), ok: true}
	for _, c := range []struct {
		cmd  string
		want string
	}{
		{"l", "[[0 9] [10 10] [11 27]]"},
		{"s", "[[0 5] [5 9] [11 23] [23 27]]"},
		{"p", "[[0 9] [10 10] [11 27]]"},
	} {
		if got := fmt.Sprint(voGranularitySpans(ft, c.cmd)); got != c.want {
			t.Errorf("%s spans: %s, want %s", c.cmd, got, c.want)
		}
	}
	sents := voGranularitySpans(ft, "s")
	for _, c := range []struct {
		p       voTextPos
		forward bool
		want    int
	}{
		{voTextPos{}, true, 0},
		{voTextPos{}, false, -1},
		{voTextPos{read: true, at: 0}, true, 1},
		{voTextPos{read: true, at: 0}, false, -1},
		{voTextPos{read: true, at: 5}, true, 2},
		{voTextPos{read: true, at: 7}, false, 0},  // after a word in the second sentence
		{voTextPos{read: true, at: 10}, false, 1}, // the empty line between paragraphs
		{voTextPos{read: true, at: 23}, true, -1},
	} {
		if got := voGranularityNext(sents, c.p, c.forward); got != c.want {
			t.Errorf("next sentence from %+v (forward %v): %d, want %d", c.p, c.forward, got, c.want)
		}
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
