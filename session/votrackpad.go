package session

import (
	"fmt"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
)

// VoiceOver's Trackpad Commander: VoiceOver driven by trackpad gestures
// (the voGesture action). Apple's table, "VoiceOver gestures on Mac"
// (https://support.apple.com/guide/voiceover/vo27992/mac; its commands,
// https://support.apple.com/guide/voiceover/cpvokys10/mac), gives a command
// for each gesture, and most are the command of a VO key the session already
// has: the gesture runs that key's handler (voKey), so the wording and
// sounds are the key's. Touch, tap and drag are their own command: they say
// the cursor's item (voCursorItemSpeech) or play voSoundBlank, the one sound
// no key plays; read from the top is its own too, and so are the three-finger
// flicks, which scroll the page a page, and the three-finger tap, which says
// its scroll page (voscroll.go). Like a VO key a gesture reaches
// VoiceOver alone (in any of NVDA's modes), cuts its speech
// off, and never reaches NVDA or the page. VoiceOver Utility's Commands >
// Trackpad Options (votrackpadoptions.go) change the three-finger flicks'
// direction, select a list or table item a touch, tap or drag lifts off, and
// pause a drag's speech as its finger lifts.
//
// VO with a two-finger rotate clockwise turns gesture control on,
// counterclockwise off; every other gesture does nothing until it is on.
// Apple prints no words for either: "Trackpad Commander on" / "off" are an
// approximation (low confidence), kept in voWords as "Quick Nav on" is
// spoken for arrow-key Quick Nav.
//
// A two-finger tap, "pause or resume speaking", pauses what VoiceOver said
// so far in the batch, unheard unless a second two-finger tap resumes it
// before VoiceOver says anything new (pauseVO, as NVDA's Shift pauses its
// speech). With "Pause speech when not touching the trackpad" on, a drag's
// speech is paused as its finger lifts; the next touch or drag resumes it (a
// resuming drag pauses it again as its own finger lifts), as does a
// two-finger tap. A three-finger double-tap, "mute or unmute VoiceOver", mutes
// VoiceOver's speech until a second one: its spoken items are left out of
// its feed (speakUtterances). Apple doesn't say whether the mute silences
// VoiceOver's sound effects too (VoiceOver Utility mutes them with a
// separate setting); here they still play (low confidence). Apple prints no
// words for either: VoiceOver says nothing, and the action's result says
// what changed. A three-finger triple-tap, "turn the screen curtain on or
// off", is VO-Shift-Fn-F11's command (voToggleCurtain, vovisual.go): one
// flag for both, saying nothing.
//
// In VoiceOver's open menus (a.vo.menu) the flicks down / up, the double-tap
// and split-tap and the scrub are the keys they stand for there
// (voTrackpadMenuKey). The two-finger double-taps near the trackpad's edges
// are the keys NumPad Commander maps to the same commands, run as it runs
// them (voRunCommand). Command-drag ("Press Command while dragging your
// finger around on the trackpad in a text field or while interacting with a
// text element"), on a text field or a text element (a static text or
// paragraph) the VoiceOver cursor is on, interacting with it or not, steps
// the granularity the flicks right / left read by: word, line, sentence,
// paragraph, wrapping round (voGranularities in vocontrol.go). The
// granularity is the cursor's, kept on its item (voCursor.gran): stopping
// interaction keeps it, the cursor leaving the item moves by item again.
// While VoiceOver interacts with a field the flicks read from its position
// in the field (voTextGranStep); without interacting, from VoiceOver's own
// position in the item's text, starting where VO-W, VO-L, VO-S and VO-P read
// (a focused field's caret, a static text's start in its paragraph;
// voItemGranStep). Apple prints no words for it: VoiceOver says the unit's
// name ("Line"; low confidence, voWords). That the flicks are what reads by
// the unit is low confidence too: Apple's row names no flick (they are "Move
// the VoiceOver cursor to the next / previous item"); they are the gestures
// that step through text. Elsewhere it does nothing (voiceOverUserGesture
// says so), unless a User command set assigns it.

// voTrackpadKind is what a gesture does.
type voTrackpadKind int

const (
	voTrackpadKey        voTrackpadKind = iota // the VO key's command (voKey)
	voTrackpadOn                               // gesture control on
	voTrackpadOff                              // gesture control off
	voTrackpadRotorStep                        // the rotor's next / previous item; a slider's or stepper's VO-Up / VO-Down
	voTrackpadReadTop                          // the page from the top, as VO-A reads
	voTrackpadEscape                           // Escape
	voTrackpadCurtain                          // VoiceOver's screen curtain on or off (voToggleCurtain)
	voTrackpadSpeakItem                        // the item in the VoiceOver cursor, or the blank-area sound
	voTrackpadScroll                           // the page scrolled a page (voscroll.go)
	voTrackpadScrollPage                       // the page's scroll page said (voscroll.go)
	voTrackpadPause                            // VoiceOver's speech paused or resumed (pauseVO)
	voTrackpadMute                             // VoiceOver's speech muted or unmuted
	voTrackpadRotor                            // the rotor turned, as its VO key, with its click (voSoundRotor)
)

// voTrackpadCommand is the command a gesture is: its kind, the VO key it
// stands for (written as a press action has it, "" for none), and what
// Apple says it does.
type voTrackpadCommand struct {
	kind voTrackpadKind
	key  string
	what string
}

// voTrackpadCommands are the gestures' commands, one per action.VOGestures,
// with what Apple's table says each does (paraphrased where not quoted).
var voTrackpadCommands = map[action.VOGestureName]voTrackpadCommand{
	// General.
	action.VOGestureVORotateClockwise:        {voTrackpadOn, "", "turn on the option to control VoiceOver with trackpad gestures"},
	action.VOGestureVORotateCounterclockwise: {voTrackpadOff, "", "turn off the option to control VoiceOver with trackpad gestures"},
	action.VOGestureThreeFingerDoubleTap:     {voTrackpadMute, "", "mute or unmute VoiceOver"},
	action.VOGestureThreeFingerTripleTap:     {voTrackpadCurtain, "", "turn the screen curtain on or off"},
	// Navigation.
	action.VOGestureFlickRight:            {voTrackpadKey, "VO+ArrowRight", "move to the next item"},
	action.VOGestureFlickLeft:             {voTrackpadKey, "VO+ArrowLeft", "move to the previous item"},
	action.VOGestureThreeFingerFlickRight: {voTrackpadScroll, "", "move content or the scroll bar"},
	action.VOGestureThreeFingerFlickLeft:  {voTrackpadScroll, "", "move content or the scroll bar"},
	// The two-finger double-taps near the trackpad's edges, each the key
	// NumPad Commander maps to the same command (vonumpad.go), run as it
	// runs them (voRunCommand: a doubled key as its second press).
	action.VOGestureTwoFingerDoubleTapTop:    {voTrackpadKey, "VO+M", "go to the menu bar"},
	action.VOGestureTwoFingerDoubleTapBottom: {voTrackpadKey, "VO+D", "go to the Dock"},
	action.VOGestureTwoFingerDoubleTapLeft:   {voTrackpadKey, "VO+Fn+F1+F1", "open the Application Chooser"},
	action.VOGestureTwoFingerDoubleTapRight:  {voTrackpadKey, "VO+Fn+F2+F2", "open the Window Chooser for open windows and system dialogs"},
	// Interaction.
	action.VOGestureTouch:                {voTrackpadSpeakItem, "", "speak the item in the VoiceOver cursor or, if there isn't an item, play a sound effect to indicate a blank area"},
	action.VOGestureTap:                  {voTrackpadSpeakItem, "", "speak the item in the VoiceOver cursor or, if there isn't an item, play a sound effect to indicate a blank area"},
	action.VOGestureDrag:                 {voTrackpadSpeakItem, "", "speak the item in the VoiceOver cursor or, if there isn't an item, play a sound effect to indicate a blank area"},
	action.VOGestureDoubleTap:            {voTrackpadKey, "VO+Space", "select an item"},
	action.VOGestureSplitTap:             {voTrackpadKey, "VO+Space", "select an item"},
	action.VOGestureTwoFingerFlickRight:  {voTrackpadKey, "VO+Shift+ArrowDown", "start interacting with an item"},
	action.VOGestureTwoFingerFlickLeft:   {voTrackpadKey, "VO+Shift+ArrowUp", "stop interacting with an item"},
	action.VOGestureThreeFingerFlickDown: {voTrackpadScroll, "", "scroll one page down"},
	action.VOGestureThreeFingerFlickUp:   {voTrackpadScroll, "", "scroll one page up"},
	action.VOGestureTwoFingerScrub:       {voTrackpadEscape, "Escape", "Escape"},
	action.VOGestureFlickDown:            {voTrackpadRotorStep, "VO+ArrowDown", "move to the next item by the rotor (VO+Command+ArrowDown); on a slider or stepper, decrease it"},
	action.VOGestureFlickUp:              {voTrackpadRotorStep, "VO+ArrowUp", "move to the previous item by the rotor (VO+Command+ArrowUp); on a slider or stepper, increase it"},
	// Text.
	action.VOGestureTwoFingerFlickUp:   {voTrackpadReadTop, "VO+A", "read the current page, starting at the top"},
	action.VOGestureTwoFingerFlickDown: {voTrackpadKey, "VO+A", "read from the VoiceOver cursor to the end of the current page"},
	action.VOGestureThreeFingerTap:     {voTrackpadScrollPage, "", "read the current scroll page"},
	action.VOGestureTwoFingerTap:       {voTrackpadPause, "", "pause or resume speaking"},
	action.VOGestureTripleTap:          {voTrackpadKey, "VO+Fn+F3", "describe what's in the VoiceOver cursor"},
	// Rotor.
	action.VOGestureRotateClockwise:        {voTrackpadRotor, "VO+Command+ArrowRight", "change the rotor settings"},
	action.VOGestureRotateCounterclockwise: {voTrackpadRotor, "VO+Command+ArrowLeft", "change the rotor settings"},
}

// voiceOverGesture makes gesture g, as VoiceOver's Trackpad Commander, and
// reports what happened. It reaches neither NVDA nor the page.
// What it left for Chrome to do (vowindow.go) runs once VoiceOver lets go.
func voiceOverGesture(b *Browser, g action.VOGestureName) (*string, error) {
	if res, ok, err := voTrackpadChromeMenu(b, g); ok {
		return voRunThen(b, res, err)
	}
	msg, err := voiceOverGestureTaken(b, g)
	return voRunThen(b, msg, err)
}

// voiceOverGestureTaken is voiceOverGesture up to what Chrome does after
// it, with b's announcer locked.
func voiceOverGestureTaken(b *Browser, g action.VOGestureName) (*string, error) {
	msg := func(s string) (*string, error) { return &s, nil }
	cmd, ok := voTrackpadCommands[g]
	if !ok {
		return nil, fmt.Errorf("unknown VoiceOver gesture %q", g)
	}
	a := b.announcer
	if a == nil {
		return msg("VoiceOver isn't running in this session: the gesture did nothing, and it reached neither NVDA nor the page.")
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	open := a.vo != nil && a.vo.menu != nil
	if !open {
		processLocked(a) // where focus is now, and NVDA's mode
	}
	if open && (a.cdp == nil || a.page.URL() != a.vo.menu.url) {
		a.vo.menu, open = nil, false // it closed with its page
	}
	if a.cdp == nil {
		return msg("VoiceOver has no page: the gesture did nothing.")
	}
	if cmd.kind != voTrackpadOn && (a.vo == nil || !a.vo.trackpad) {
		return msg(fmt.Sprintf("VoiceOver's Trackpad Commander is off: the gesture did nothing (the %s gesture, VO with a two-finger rotate clockwise, turns it on), and it reached neither NVDA nor the page.", action.VOGestureVORotateClockwise))
	}
	// VoiceOver takes the gesture, as a VO key: its pause is cut short (see
	// hints.go), and what it was still saying in the batch is cut off. A
	// two-finger tap's pause is taken before that cut (voBeforePauseTap), and
	// so is a touch's or drag's, which resumes a drag's lift pause
	// (votrackpadoptions.go).
	var pt voPauseTap
	if cmd.kind == voTrackpadPause || voTrackpadLiftResumes(g) {
		pt = voBeforePauseTap(a)
	}
	a.hint = nil
	voTakeKey(a)
	res, err := voTrackpadDo(a, g, cmd, open, pt)
	if err != nil || res == nil {
		return res, err
	}
	what := cmd.what
	if _, w, ok := voTrackpadMenuKey(g); open && ok {
		what = w // the menu's key, not the page command the gesture is outside it
	}
	s := fmt.Sprintf("Trackpad Commander, %s (%s): %s", g, what, *res)
	return &s, nil
}

// voTrackpadChromeMenu gives gesture g to Chrome's Mac menu (the menu bar
// VO+M and twoFingerDoubleTapTop open, or the context menu VO+Shift+M opens)
// as the key it stands for there (voTrackpadMenuKey), when Trackpad
// Commander is on and that menu is open; ok is whether it did.
func voTrackpadChromeMenu(b *Browser, g action.VOGestureName) (res *string, ok bool, err error) {
	key, what, has := voTrackpadMenuKey(g)
	a := b.announcer
	if a == nil {
		return nil, false, nil
	}
	if cmd, known := voTrackpadCommands[g]; !has && (!known || cmd.kind == voTrackpadOn || cmd.kind == voTrackpadOff) {
		return nil, false, nil // the switch for the gestures is VoiceOver's, not the menu's
	}
	a.mu.Lock()
	on := a.vo != nil && a.vo.trackpad && a.vo.menu == nil
	a.mu.Unlock()
	if !on || !voChromeMenuOpen(b) {
		return nil, false, nil
	}
	if !has {
		s := fmt.Sprintf("Trackpad Commander, %s (%s): VoiceOver's menu has the keys: this gesture isn't simulated there and nothing happened (flickDown / flickUp move, doubleTap or splitTap chooses, twoFingerScrub closes it).", g, voTrackpadCommands[g].what)
		return &s, true, nil
	}
	handled, res, err := voChromeMenuKey(b, key, typingTimed)
	if !handled || err != nil || res == nil {
		return res, handled, err
	}
	s := fmt.Sprintf("Trackpad Commander, %s (%s): %s", g, what, *res)
	return &s, true, nil
}

// voTrackpadDo does gesture g's command cmd for voiceOverGesture, with
// VoiceOver on and taking it; open is whether its rotor menus, Item Chooser
// or Actions menu were open; pt is a two-finger tap's voBeforePauseTap.
func voTrackpadDo(a *announcer, g action.VOGestureName, cmd voTrackpadCommand, open bool, pt voPauseTap) (*string, error) {
	msg := func(s string) (*string, error) { return &s, nil }
	switch cmd.kind {
	case voTrackpadOn:
		a.vo.trackpad = true
		sayVOOwn(a, voWords["trackpadOn"])
		return msg("VoiceOver turned trackpad gesture control on: voGesture's gestures are VoiceOver's commands now (flickRight / flickLeft the next / previous item, doubleTap presses it, twoFingerFlickRight / twoFingerFlickLeft start / stop interacting, twoFingerRotateClockwise / twoFingerRotateCounterclockwise turn the rotor, flickDown / flickUp move by it, twoFingerFlickDown reads to the end, …).")
	case voTrackpadOff:
		a.vo.trackpad = false
		sayVOOwn(a, voWords["trackpadOff"])
		return msg("VoiceOver turned trackpad gesture control off: gestures do nothing until it is on again.")
	}
	// VoiceOver's open menus (rotor menus, Item Chooser, Actions menu, help
	// and Commands menus, choosers) take the flicks down / up, the double-tap
	// and split-tap and the scrub as the keys they stand for
	// (voTrackpadMenuKey), said as the menu says them.
	if open {
		if k, _, ok := voTrackpadMenuKey(g); ok {
			s, err := voMenuKey(a, parseKey(k))
			if err != nil {
				return nil, err
			}
			return &s, nil
		}
		return msg("VoiceOver's menu has the keys: this gesture isn't simulated there and nothing happened (flickDown / flickUp move, doubleTap or splitTap chooses, twoFingerScrub closes it).")
	}
	// Its Find field, custom label field, keyboard help and scrolling
	// (VO-Shift-S) take only the scrub, as the Escape it is.
	if a.vo.findOpen || a.vo.labelOpen || a.vo.keyHelp || a.vo.scrolling {
		if cmd.kind != voTrackpadEscape {
			return msg("VoiceOver's menu, Find field, custom label field, keyboard help or scrolling has the keys: the gesture isn't simulated there, and nothing happened (twoFingerScrub, Escape, closes it).")
		}
		esc := parseKey("Escape")
		var res *string
		var err error
		switch {
		case a.vo.findOpen:
			_, res, err = voFindFieldKey(a, esc)
		case a.vo.labelOpen:
			_, res, err = voLabelFieldKey(a, esc)
		case a.vo.scrolling:
			_, res, err = voScrollKey(a, esc, "")
		default:
			_, res, err = voKeyHelpKey(a, esc, "Escape", "")
		}
		return res, err
	}
	if voAtWindow(a) {
		// The cursor at the level of Chrome's window (vowindow.go): the
		// gestures that stand for a VO key are that key there; those that
		// read, scroll or step through the page do nothing.
		switch cmd.kind {
		case voTrackpadScroll, voTrackpadScrollPage, voTrackpadRotorStep, voTrackpadSpeakItem, voTrackpadReadTop:
			return msg(voWindowRefuse(a, voCursorOf(a).window))
		}
	}
	switch cmd.kind {
	case voTrackpadScroll:
		return voFlickScroll(a, g)
	case voTrackpadScrollPage:
		return voSayScrollPage(a)
	case voTrackpadPause:
		return msg(voPauseSpeech(a, pt, "two-finger tap", "a second two-finger tap", "gesture"))
	case voTrackpadMute:
		return msg(voToggleMute(a, "a second three-finger double-tap", "gesture"))
	case voTrackpadCurtain:
		// VO-Shift-Fn-F11's command (vovisual.go), one flag for both;
		// Apple prints no words for it: VoiceOver says nothing.
		return msg(voToggleCurtain(a) + " Nothing was said, and the gesture reached neither NVDA nor the page.")
	case voTrackpadEscape:
		if voStopMultiSelect(voCursorOf(a)) {
			// As Escape stops it (vomultiselect.go), saying nothing.
			return msg("VoiceOver stopped multiple selection, cursor tracking back as it was; nothing was said, and Escape sent on to the page isn't simulated: the gesture reached neither NVDA nor the page.")
		}
		return msg("VoiceOver has no menu, Find field, label field or keyboard help open for the Escape to close, and Escape sent on to the page isn't simulated: nothing happened, and the gesture reached neither NVDA nor the page.")
	case voTrackpadRotorStep:
		// On a slider or stepper VoiceOver interacts with: VO-Up / VO-Down,
		// which adjust it.
		if cur := voCursorOf(a); cur.control != "" {
			t, n, err := voCursorItem(a)
			if err != nil {
				return nil, err
			}
			if n >= 0 && t.nodes[n].id == cur.control && voInteractKindOf(a, t, voElementOf(t, n)) == voRangeControl {
				_, res, err := voKey(a, parseKey(cmd.key))
				return res, err
			}
		}
		// Else the rotor's step, as the VO key it is (silent past the
		// last item, as VO+Command+ArrowDown is).
		rk := "VO+Command+ArrowUp"
		if cmd.key == "VO+ArrowDown" {
			rk = "VO+Command+ArrowDown"
		}
		_, res, err := voKey(a, parseKey(rk))
		return res, err
	case voTrackpadSpeakItem:
		return voTrackpadSpeak(a, g, pt)
	case voTrackpadReadTop:
		return voReadFromTop(a)
	case voTrackpadRotor:
		// As its VO key, but each setting the rotor turns to comes after
		// a click (Apple: "As you 'turn' the rotor, VoiceOver speaks each
		// setting and plays a clicking sound"), which the keys don't play.
		a.vo.rotorClick = true
		_, res, err := voKey(a, parseKey(cmd.key))
		a.vo.rotorClick = false
		return res, err
	}
	if voTrackpadEdgeTap(g) {
		// As NumPad Commander runs its keys: a doubled key (VO+Fn+F2+F2)
		// as its second press, a single one never a repeat of the last
		// (two top double-taps aren't VO+M+M).
		return voRunCommand(a, voCommand{key: cmd.key})
	}
	// A flick right / left reads a text field or text element by the
	// granularity Command-drag set on it (voControlKey), which its VO arrow
	// pressed on the keyboard doesn't.
	flick := g == action.VOGestureFlickRight || g == action.VOGestureFlickLeft
	a.vo.flick = flick
	_, res, err := voKey(a, parseKey(cmd.key))
	a.vo.flick = false
	return res, err
}

// voReadFromTop reads the page from its first item to the end: VO-A from
// before the page's first item, the cursor leaving its item (and the focus
// it would follow) and reading on from the top, so that it ends where VO-A's
// reading stops. Trackpad Commander's two-finger flick up and Braille
// Keyboard Input's Read page starting at the top (vobraille.go) run it. Call
// it with a's lock held.
func voReadFromTop(a *announcer) (*string, error) {
	cur := voCursorOf(a)
	cur.focus, cur.item, cur.backend, cur.area, cur.sortButton, cur.table, cur.context = 0, "", 0, "", 0, "", nil
	cur.sortHeader, cur.sortFrom, cur.sortTable = 0, 0, ""
	voStopControl(cur)
	_, res, err := voKey(a, parseKey("VO+A"))
	return res, err
}

// voTrackpadSpeak is a touch, tap or drag g: Apple's "speak the item in the
// VoiceOver cursor or, if there isn't an item, play a sound effect to
// indicate a blank area", with the Trackpad Options
// (votrackpadoptions.go): a touch or drag resumes the speech a drag's lift
// paused instead (a resuming drag pauses it again as its own finger lifts),
// a drag's speech is paused as the finger lifts with "Pause speech when not
// touching the trackpad" on, and an item of a list or table
// is selected as the finger lifts with "Automatically select items in lists
// and tables" on. pt is voBeforePauseTap's, taken before the gesture cut
// VoiceOver off.
func voTrackpadSpeak(a *announcer, g action.VOGestureName, pt voPauseTap) (*string, error) {
	opts := voTrackpadOf(a)
	var s string
	var resumed []int
	if a.vo != nil && a.vo.paused != nil {
		resumed = a.vo.paused.marked
	}
	if voTrackpadLiftResumes(g) && voLiftResume(a, pt) {
		s = "The finger back on the trackpad, VoiceOver resumed the speech paused when the drag's finger lifted (\"Pause speech when not touching the trackpad\"): it is heard after all, and nothing new was said, the VoiceOver cursor on the same item. The gesture reached neither NVDA nor the page."
		if g == action.VOGestureDrag && opts.pauseLift && voLiftRepause(a, resumed) {
			s += " That drag's finger lifts at its end too, so the resumed speech paused again."
		}
	} else {
		said, ok, err := voCursorItemSpeech(a)
		if err != nil {
			return nil, err
		}
		if !ok {
			sayVO(a, voSoundBlank)
			s := "The VoiceOver cursor is on no item: VoiceOver played the blank-area sound. The gesture reached neither NVDA nor the page."
			return &s, nil
		}
		from := len(a.said)
		sayVO(a, said...)
		s = "VoiceOver described the item in its cursor, with its state. The gesture reached neither NVDA nor the page."
		if g == action.VOGestureDrag && opts.pauseLift && voLiftPause(a, from) {
			s += " With \"Pause speech when not touching the trackpad\" on, its speech paused as the finger lifted at the drag's end: unheard unless a touch, a drag or a two-finger tap resumes it before VoiceOver says anything new (new speech, a wait or the end of the actions drops it)."
		}
	}
	if opts.autoSelect {
		more, err := voTrackpadAutoSelect(a)
		if err != nil {
			return nil, err
		}
		s += more
	}
	return &s, nil
}

// voTrackpadEdgeTap is whether g is a two-finger double-tap near the
// trackpad's edge.
func voTrackpadEdgeTap(g action.VOGestureName) bool {
	switch g {
	case action.VOGestureTwoFingerDoubleTapTop, action.VOGestureTwoFingerDoubleTapBottom,
		action.VOGestureTwoFingerDoubleTapLeft, action.VOGestureTwoFingerDoubleTapRight:
		return true
	}
	return false
}

// voTrackpadMenuKey is the key gesture g stands for in VoiceOver's open
// menu (a.vo.menu), and whether it has one there: a flick down / up moves
// the selection as ArrowDown / ArrowUp, a double-tap or split-tap chooses
// as Return (voMenuKey takes it as "Enter"), the scrub closes as Escape.
// For the Actions menu (VO+Command+Space) this is medium confidence: AFB's
// macOS 27 notes (https://afb.org/watchos-macos-features-27, Actions Rotor)
// say the Actions menu can be used by trackpad, a vertical one-finger swipe
// moving through it and a double-tap activating the action. The rotor
// menus, Item Chooser and VoiceOver's other menus and choosers behaving the
// same is low confidence, by analogy: Apple's table says nothing of them.
func voTrackpadMenuKey(g action.VOGestureName) (key, what string, ok bool) {
	switch g {
	case action.VOGestureFlickDown:
		return "ArrowDown", "ArrowDown in VoiceOver's menu", true
	case action.VOGestureFlickUp:
		return "ArrowUp", "ArrowUp in VoiceOver's menu", true
	case action.VOGestureDoubleTap, action.VOGestureSplitTap:
		return "Enter", "Return in VoiceOver's menu", true
	case action.VOGestureTwoFingerScrub:
		return "Escape", "Escape in VoiceOver's menu", true
	}
	return "", "", false
}

// voPauseSpeech pauses or resumes VoiceOver's speech (pauseVO, pt its
// voBeforePauseTap taken before the command cut the speech off), as the
// two-finger tap does, and reports which: by is the command doing it
// ("two-finger tap"), again what pressing it once more is called, what
// what was pressed ("gesture", "keys"). Apple prints no words for it:
// VoiceOver says nothing. Call it with a.mu held.
func voPauseSpeech(a *announcer, pt voPauseTap, by, again, what string) string {
	if pauseVO(a, pt) {
		return "VoiceOver's speech is resumed: what it was saying in this batch before the first " + by + " is heard after all. Nothing was said, and the " + what + " reached neither NVDA nor the page."
	}
	return "VoiceOver's speech is paused: what it said so far in this batch is unheard unless " + again + " resumes it before VoiceOver says anything new (new speech, a wait or the end of the actions drops it). Nothing was said, and the " + what + " reached neither NVDA nor the page."
}

// voToggleMute mutes or unmutes VoiceOver's speech (voState.muted), as the
// three-finger double-tap does, and reports which: again is what pressing
// it once more is called ("a second three-finger double-tap"), what what
// was pressed ("gesture", "keys"). Apple prints no words for it: VoiceOver
// says nothing. Call it with a.mu held.
func voToggleMute(a *announcer, again, what string) string {
	a.vo.muted = !a.vo.muted
	if a.vo.muted {
		return "VoiceOver's speech is muted: VoiceOver says nothing (its sound effects still play) until " + again + " unmutes it. Nothing was said, and the " + what + " reached neither NVDA nor the page."
	}
	return "VoiceOver's speech is unmuted: VoiceOver speaks again. Nothing was said, and the " + what + " reached neither NVDA nor the page."
}
