package session

import "github.com/agenticcliorchestra/aclio-go-browser/action"

// VoiceOver Utility's Commands > Trackpad Options
// (https://support.apple.com/guide/voiceover/commands-category-voe7adb19917/mac),
// which the preset sets (preset.Preset's VoiceOverTrackpadScrollContent,
// VoiceOverTrackpadAutoSelect, VoiceOverTrackpadPauseSpeech). Apple states no
// default for any of them; each is taken as off, the behaviour simulated
// before (low confidence): the zero value of voTrackpadSettings changes
// nothing.
//
//   - Scroll gesture moves content instead of scroll bar: "When you scroll,
//     by default content moves in the opposite direction of the direction
//     you're scrolling" (the scroll bar follows the finger, a three-finger
//     flick down scrolling down). On, the content follows the finger: a flick
//     down moves the content down, revealing what is above, so the page
//     scrolls up; a flick right scrolls left, and so on (voFlickDirection).
//     The boundary sound and the result are voScrolled's as before.
//   - Automatically select items in lists and tables: "Have VoiceOver
//     automatically select the list or table item you're touching when you
//     lift your finger from the trackpad" (sliding off the list or table
//     before lifting avoids it). So touch, tap and drag, which say the item
//     in the VoiceOver cursor, then select it when it is a selectable item of
//     a list or table (an option, row, grid cell or tree item of a list box,
//     grid, tree grid or tree, or one Chromium gives a selected state;
//     voMultiItem, voMultiSelectable), as VO-Return selects it: a real click
//     at its centre (voMouseClick), Chromium's Cocoa bridge exposing no
//     settable selection (vomultiselect.go). While multiple selection is on
//     in that list (VO-Command-Return), the click is a Command-click adding
//     the item, as VO-Command-Return would, and an item already selected is
//     left alone. The flicks, which move the cursor, and the keyboard's
//     VO-arrows don't select (voTrackpadAutoSelect). VoiceOver says nothing
//     of its own: the page's selection change is heard as any change, as
//     after VO-Return.
//   - Pause speech when not touching the trackpad: "Have VoiceOver pause
//     speech when you lift your finger off the trackpad while dragging". A
//     drag's speech of the item is paused at its end, the finger lifted
//     (pauseVO's state, the speech cut off and kept), and the next touch or
//     drag resumes it, the finger back on the trackpad, as a two-finger tap
//     does ("pause or resume speaking"). A resuming drag pauses it again as
//     its own finger lifts at its end; a touch leaves it resumed. The
//     resuming gesture says nothing new:
//     gestures have no position here, so the finger is back on the item the
//     paused speech was about. As for the two-finger tap's pause, new
//     VoiceOver speech, the batch's end or a wait drops it. A touch or tap
//     ends no drag, and pauses nothing.
//
// NVDA hears none of it: the gestures never reach it; it hears only what the
// page does when it scrolls or its selection changes, as any page change.

// voTrackpadSettings are VoiceOver's Commands > Trackpad Options, the zero
// value its defaults.
type voTrackpadSettings struct {
	scrollContent bool // Scroll gesture moves content instead of scroll bar
	autoSelect    bool // Automatically select items in lists and tables
	pauseLift     bool // Pause speech when not touching the trackpad
}

// voTrackpadOf is a's VoiceOver's Trackpad Options, the defaults for no
// announcer.
func voTrackpadOf(a *announcer) voTrackpadSettings {
	if a == nil {
		return voTrackpadSettings{}
	}
	return a.voTrackpad
}

// setVoiceOverTrackpad changes b's VoiceOver Trackpad Options with set, on
// its announcer too.
func setVoiceOverTrackpad(b *Browser, set func(*voTrackpadSettings)) {
	if a := b.announcer; a != nil {
		a.mu.Lock()
		defer a.mu.Unlock()
		set(&a.voTrackpad)
	}
	set(&b.voiceOverTrackpad)
}

// SetVoiceOverTrackpadScrollContent turns VoiceOver's Commands > Trackpad
// Options > "Scroll gesture moves content instead of scroll bar" on or off
// for b (preset.Preset's VoiceOverTrackpadScrollContent; off by default).
func SetVoiceOverTrackpadScrollContent(b *Browser, on bool) {
	setVoiceOverTrackpad(b, func(s *voTrackpadSettings) { s.scrollContent = on })
}

// SetVoiceOverTrackpadAutoSelect turns VoiceOver's Commands > Trackpad
// Options > "Automatically select items in lists and tables" on or off for b
// (preset.Preset's VoiceOverTrackpadAutoSelect; off by default).
func SetVoiceOverTrackpadAutoSelect(b *Browser, on bool) {
	setVoiceOverTrackpad(b, func(s *voTrackpadSettings) { s.autoSelect = on })
}

// SetVoiceOverTrackpadPauseSpeech turns VoiceOver's Commands > Trackpad
// Options > "Pause speech when not touching the trackpad" on or off for b
// (preset.Preset's VoiceOverTrackpadPauseSpeech; off by default).
func SetVoiceOverTrackpadPauseSpeech(b *Browser, on bool) {
	setVoiceOverTrackpad(b, func(s *voTrackpadSettings) { s.pauseLift = on })
}

// voFlickDirection is the way three-finger flick g scrolls (dx, dy: -1 left
// or up, 1 right or down): the scroll bar's way, as the finger goes, or the
// opposite with content moving content.
func voFlickDirection(g action.VOGestureName, content bool) (dx, dy int) {
	switch g {
	case action.VOGestureThreeFingerFlickUp:
		dy = -1
	case action.VOGestureThreeFingerFlickDown:
		dy = 1
	case action.VOGestureThreeFingerFlickLeft:
		dx = -1
	case action.VOGestureThreeFingerFlickRight:
		dx = 1
	}
	if content {
		dx, dy = -dx, -dy
	}
	return dx, dy
}

// voTrackpadLiftResumes reports whether gesture g puts the finger back on
// the trackpad, resuming speech "Pause speech when not touching the
// trackpad" paused: a touch or a drag.
func voTrackpadLiftResumes(g action.VOGestureName) bool {
	return g == action.VOGestureTouch || g == action.VOGestureDrag
}

// voLiftPause pauses VoiceOver's speech in a.said[from:], said by a drag
// just now, as the finger lifts with "Pause speech when not touching the
// trackpad" on: cut off, kept for a touch, drag or two-finger tap to resume
// (a.vo.paused, lift set). It reports whether it paused anything; outside a
// batch nothing is cut off, as for the two-finger tap. Call it with a.mu
// held.
func voLiftPause(a *announcer, from int) bool {
	if !a.batching {
		return false
	}
	var marked []int
	for i := max(from, a.batchFrom); i < len(a.said); i++ {
		if voCuttable(a.said[i]) && !a.said[i].VoiceOverCutOff {
			a.said[i].VoiceOverCutOff = true
			marked = append(marked, i)
		}
	}
	if len(marked) == 0 {
		return false
	}
	a.vo.paused = &speechPause{said: len(a.said), marked: marked, lift: true}
	return true
}

// voLiftRepause pauses again the speech a drag just resumed (marked, its
// indexes in a.said), as that drag's finger lifts at its end. It reports
// whether it paused anything; outside a batch nothing is cut off. Call it
// with a.mu held.
func voLiftRepause(a *announcer, marked []int) bool {
	if !a.batching || len(marked) == 0 {
		return false
	}
	for _, i := range marked {
		if i < len(a.said) {
			a.said[i].VoiceOverCutOff = true
		}
	}
	a.vo.paused = &speechPause{said: len(a.said), marked: marked, lift: true}
	return true
}

// voLiftResume resumes the speech a drag's lift paused (voLiftPause), with
// pt taken before the gesture cut VoiceOver off (voBeforePauseTap); it
// reports whether it did. Call it with a.mu held.
func voLiftResume(a *announcer, pt voPauseTap) bool {
	if a.vo == nil || a.vo.paused == nil || !a.vo.paused.lift || !pt.resume {
		return false
	}
	return pauseVO(a, pt)
}

// voTrackpadAutoSelect selects the item in the VoiceOver cursor as a touch,
// tap or drag lifts off it, with "Automatically select items in lists and
// tables" on, when it is a selectable item of a list or table, and reports
// what to add to the gesture's result ("" when it selected nothing). Call it
// with a.mu held.
func voTrackpadAutoSelect(a *announcer) (string, error) {
	t, n, err := voCursorItem(a)
	if err != nil || n < 0 {
		return "", err
	}
	it, c := voMultiItem(t, n)
	// Only the item itself: a control inside it (a link in a grid cell) is
	// what the finger is on, and a click at the item's centre would miss it
	// and move focus away.
	if it < 0 || n != it || !voMultiSelectable(t, it, c) || voHoldsControl(t, it) {
		return "", nil
	}
	// voLocate maps a focused link in a grid cell to the cell itself, so
	// check the node the cursor is really on too.
	cur := voCursorOf(a)
	if i, ok := t.byBackend[cur.focus]; ok && cur.focus != 0 && voWithin(t, i, it) {
		return "", nil
	}
	if i, ok := t.byID[cur.item]; ok && cur.item != "" && voWithin(t, i, it) {
		return "", nil
	}
	what := voMultiContainers[t.nodes[c].role]
	var mods []string
	if cur.multi == t.nodes[c].id {
		if t.nodes[it].selected {
			return " It is already selected in the " + what + ", where VoiceOver is selecting multiple items, so \"Automatically select items in lists and tables\" left it as it was.", nil
		}
		mods = voCommandClickModifiers() // adding it, as VO+Command+Return would
	}
	clicked, err := voMouseClick(a, t, it, 1, mods...)
	if err != nil {
		return "", err
	}
	if !clicked {
		return " It has no place on the screen, so \"Automatically select items in lists and tables\" couldn't select it.", nil
	}
	how := "clicked it (real pointer events at its centre), as VO+Return selects"
	if len(mods) > 0 {
		how = "Command-clicked it (real pointer events at its centre), adding it to the multiple selection as VO+Command+Return would"
	}
	return " With \"Automatically select items in lists and tables\" on, VoiceOver selected the item of the " + what + " as the finger lifted: it " + how + ". It says nothing itself: the page's selection change is heard as any change.", nil
}

// voHoldsControl reports whether item it holds a control of its own (a link
// or button in a grid cell): the finger is on that, and a click at the item's
// centre would miss it or move focus away. Other items (a row's cells) are
// not controls here.
func voHoldsControl(t *voTree, it int) bool {
	for _, c := range t.nodes[it].children {
		n := t.nodes[c]
		if n.ignored {
			continue
		}
		if n.focusable && n.role == "generic" {
			return true // a <span tabindex="0"> is a control here too
		}
		switch n.role {
		case "link", "button", "textbox", "checkbox", "radio", "switch", "combobox", "slider", "spinbutton", "searchbox", "menuitem", "tab":
			return true
		}
		if voHoldsControl(t, c) {
			return true
		}
	}
	return false
}
