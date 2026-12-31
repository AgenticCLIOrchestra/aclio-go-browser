package session

import (
	"fmt"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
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
		start   int
		forward bool
		want    int
	}{
		{voTextPos{}, 0, true, 0},
		{voTextPos{}, 0, false, -1},
		// Before reading any, from a start inside the text (a focused
		// field's caret, a static text's own start in its paragraph): the
		// unit there forward, the one before it back.
		{voTextPos{}, 7, true, 1},
		{voTextPos{}, 7, false, 0},
		{voTextPos{}, 10, true, 2}, // the empty line between paragraphs: the next
		{voTextPos{}, 10, false, 1},
		{voTextPos{read: true, at: 0}, 7, true, 1}, // start only counts before reading
		{voTextPos{read: true, at: 0}, 0, false, -1},
		{voTextPos{read: true, at: 5}, 0, true, 2},
		{voTextPos{read: true, at: 7}, 0, false, 0},  // after a word in the second sentence
		{voTextPos{read: true, at: 10}, 0, false, 1}, // the empty line between paragraphs
		{voTextPos{read: true, at: 23}, 0, true, -1},
	} {
		if got := voGranularityNext(sents, c.p, c.start, c.forward); got != c.want {
			t.Errorf("next sentence from %+v, start %d (forward %v): %d, want %d", c.p, c.start, c.forward, got, c.want)
		}
	}
	// Words are VO-W's.
	if got := fmt.Sprint(voGranularitySpans(ft, "w")); got != "[[0 3] [5 8] [11 16] [17 21] [23 27]]" {
		t.Errorf("w spans: %s", got)
	}
	// Characters (the rotor's Characters list) are each line's own, the
	// line breaks left out.
	short := []rune("Hi\n\nA b")
	if got := fmt.Sprint(voGranularitySpans(voFieldText{text: short, lines: fieldLines(short, nil), ok: true}, "c")); got != "[[0 1] [1 2] [4 5] [5 6] [6 7]]" {
		t.Errorf("c spans: %s", got)
	}
	// The rotor's text unit lists, by Apple's names, in the order its
	// "Select text" page gives them.
	var names []string
	for _, u := range voTextRotorUnits {
		names = append(names, voWords[voTextRotorWords[u]])
		if voTextRotorUnit(voWords[voTextRotorWords[u]]) != u || voTextUnits[u] == "" {
			t.Errorf("text rotor unit %q: not found back by its name", u)
		}
	}
	if fmt.Sprint(names) != "[Characters Words Lines]" {
		t.Errorf("the rotor's text units: %q", names)
	}
	if voTextRotorUnit("Headings") != "" || voTextRotorUnit("") != "" {
		t.Error("a web list, or none, taken for a text unit")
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

	// Trackpad Options: the three-finger flicks scroll the scroll bar's way
	// by default, the opposite with "Scroll gesture moves content instead
	// of scroll bar" on.
	for g, want := range map[action.VOGestureName][2]int{
		action.VOGestureThreeFingerFlickUp: {0, -1}, action.VOGestureThreeFingerFlickDown: {0, 1},
		action.VOGestureThreeFingerFlickLeft: {-1, 0}, action.VOGestureThreeFingerFlickRight: {1, 0},
	} {
		if dx, dy := voFlickDirection(g, false); [2]int{dx, dy} != want {
			t.Errorf("%s, scroll bar: %d, %d; want %v", g, dx, dy, want)
		}
		if dx, dy := voFlickDirection(g, true); [2]int{dx, dy} != [2]int{-want[0], -want[1]} {
			t.Errorf("%s, content: %d, %d; want the opposite of %v", g, dx, dy, want)
		}
	}
	// Only a touch or a drag puts the finger back on the trackpad, resuming
	// a drag's lift pause.
	for _, g := range action.VOGestures() {
		if got, want := voTrackpadLiftResumes(g), g == action.VOGestureTouch || g == action.VOGestureDrag; got != want {
			t.Errorf("%s resumes a lift pause: %v, want %v", g, got, want)
		}
	}
	// A drag's lift pause cuts off its speech (not its sounds), a touch
	// resumes it unless VoiceOver said anything since, and the two-finger
	// tap resumes it too.
	said := func(texts ...string) []preset.Announcement {
		var out []preset.Announcement
		for _, s := range texts {
			out = append(out, preset.Announcement{Text: s, VoiceOver: true})
		}
		return out
	}
	a := &announcer{batching: true, vo: &voState{}, said: said("Top", "heading level 1", voSoundBlank)}
	if !voLiftPause(a, 0) || !a.said[0].VoiceOverCutOff || !a.said[1].VoiceOverCutOff || a.said[2].VoiceOverCutOff || a.vo.paused == nil || !a.vo.paused.lift {
		t.Fatalf("lift pause: said %+v, paused %+v", a.said, a.vo.paused)
	}
	pt := voBeforePauseTap(a)
	cutOffVO(a, a.batchFrom, len(a.said)) // the touch taking VoiceOver
	if !voLiftResume(a, pt) || a.said[0].VoiceOverCutOff || a.said[1].VoiceOverCutOff || a.vo.paused != nil {
		t.Errorf("touch after a lift pause: said %+v, paused %+v; want it resumed", a.said, a.vo.paused)
	}
	voLiftPause(a, 0)
	a.said = append(a.said, said("Mid")...)
	if pt := voBeforePauseTap(a); voLiftResume(a, pt) {
		t.Error("a touch resumed a lift pause after new speech")
	}
	a = &announcer{batching: true, vo: &voState{}, said: said("Top")}
	voLiftPause(a, 0)
	if pt := voBeforePauseTap(a); !pauseVO(a, pt) || a.said[0].VoiceOverCutOff {
		t.Errorf("two-finger tap after a lift pause: said %+v; want it resumed", a.said)
	}
	// A two-finger tap's pause isn't the finger's: a touch doesn't resume it.
	a = &announcer{batching: true, vo: &voState{}, said: said("Top")}
	pt = voBeforePauseTap(a)
	cutOffVO(a, 0, 1)
	pauseVO(a, pt)
	if pt := voBeforePauseTap(a); voLiftResume(a, pt) {
		t.Error("a touch resumed a two-finger tap's pause")
	}
	// Outside a batch nothing is paused.
	if voLiftPause(&announcer{vo: &voState{}, said: said("Top")}, 0) {
		t.Error("a lift pause outside a batch")
	}

	// The keyless commands Apple says can be given a gesture (vo35709,
	// vo2706): a modified gesture assigned them matches, and validates.
	sections := &announcer{vo: &voState{trackpad: true}, voCommands: []preset.VoiceOverCommandAssignment{
		{Command: preset.VoiceOverMoveToNextSectionCommand, Input: preset.VoiceOverInputTrackpad, Key: "Command+flickDown"},
		{Command: preset.VoiceOverMoveToPreviousSectionCommand, Input: preset.VoiceOverInputTrackpad, Key: "Command+flickUp"},
		{Command: preset.VoiceOverFastForwardReadAllCommand, Input: preset.VoiceOverInputTrackpad, Key: "Option+flickRight"},
		{Command: preset.VoiceOverRewindReadAllCommand, Input: preset.VoiceOverInputTrackpad, Key: "Option+flickLeft"},
	}}
	for _, c := range []struct {
		mod  action.VOGestureModifier
		g    action.VOGestureName
		want string
	}{
		{action.VOGestureModifierCommand, action.VOGestureFlickDown, preset.VoiceOverMoveToNextSectionCommand},
		{action.VOGestureModifierCommand, action.VOGestureFlickUp, preset.VoiceOverMoveToPreviousSectionCommand},
		{action.VOGestureModifierOption, action.VOGestureFlickRight, preset.VoiceOverFastForwardReadAllCommand},
		{action.VOGestureModifierOption, action.VOGestureFlickLeft, preset.VoiceOverRewindReadAllCommand},
	} {
		if u, ok := voUserGesture(sections, c.mod, c.g); !ok || u.Command != c.want {
			t.Errorf("%s+%s: %+v, %v; want %q", c.mod, c.g, u, ok, c.want)
		}
		if cmd, ok := voCommandNamed(c.want); !ok || cmd.key != "" {
			t.Errorf("voCommandNamed(%q) = %+v, %v; want a command with no key", c.want, cmd, ok)
		}
	}
	p := preset.Blind()
	p.VoiceOverCommands = sections.voCommands
	if err := preset.Validate(p); err != nil {
		t.Errorf("trackpad inputs for the section and Read All commands: %v", err)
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
	// The Trackpad Options are kept for an announcer to come, off by default.
	b := &Browser{}
	if voTrackpadOf(nil) != (voTrackpadSettings{}) || b.voiceOverTrackpad != (voTrackpadSettings{}) {
		t.Error("Trackpad Options on by default")
	}
	SetVoiceOverTrackpadScrollContent(b, true)
	SetVoiceOverTrackpadAutoSelect(b, true)
	SetVoiceOverTrackpadPauseSpeech(b, true)
	if b.voiceOverTrackpad != (voTrackpadSettings{scrollContent: true, autoSelect: true, pauseLift: true}) {
		t.Errorf("Trackpad Options set: %+v", b.voiceOverTrackpad)
	}
	if res, err := voiceOverGesture(b, action.VOGestureDrag); err != nil || res == nil {
		t.Errorf("drag with the options on and no announcer: %v, %v", res, err)
	}
}
