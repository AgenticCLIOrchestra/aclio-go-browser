package session

import (
	"encoding/json"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// NVDA cutting its own speech off, within one batch of actions (Perform),
// where events come milliseconds apart, so what NVDA started saying is still
// being said, or waiting to be, when the next one comes. Speech from before
// the batch, or before a wait in it, is taken as finished. What is cut off
// stays in the feed, marked (preset.Announcement's NVDACutOff), since it is
// still what the page tried to say. Two things cut it off, as NVDA's source
// has it:
//
//   - A key NVDA gets cancels all its speech (inputCore's executeGesture,
//     KeyboardInputGesture.speechEffectWhenExecuted): characters, Enter and
//     commands alike, with speechInterruptForCharacters and
//     speechInterruptForEnter on, as by default (NVDASettings'
//     SpeechInterruptForCharacters and SpeechInterruptForEnter; off, a
//     character or Enter doesn't; see cancelsSpeech). A modifier alone
//     cancels too (Control, Alt, Windows, the NVDA key: executeGesture
//     cancels before it drops a modifier), so Control stops NVDA's speech,
//     say all included. A volume key doesn't, nor any key in sleep mode,
//     which goes past NVDA.
//   - Shift alone pauses NVDA's speech (pauseNVDA): what NVDA was saying is
//     cut off, unless Shift comes again, resuming it, before NVDA says
//     anything new, which cancels the paused speech first (speech.speak).
//     With speechInterruptForCharacters off, Shift does nothing.
//   - Focus moving to another element cancels the focus speech of the
//     elements it left (speech's _CancellableSpeechCommand, cleared by
//     removeCancelledSpeechCommands in doPreGainFocus). Live region speech
//     isn't.
//
// An assertive live region (NVDA's Spri.NEXT) or an alert (Spri.NOW) doesn't
// cut anything off: it goes before the speech waiting, and what it
// interrupts resumes afterwards. During a say all not yet heard, a live
// region's speech goes into it (sayAllLiveAt). An ariaNotify call NVDA
// cancels its speech for (UI Automation's MostRecent processing) cuts off
// what it said in the batch, except during such a say all, which it goes
// into (Spri.NOW), not cut off (arianotify.go).
//
// VoiceOver cuts its own speech off in the same batches, marked apart
// (preset.Announcement's VoiceOverCutOff), NVDA's marking untouched. Apple
// doesn't publish its rules; what Chromium on macOS hands it, and VoiceOver's
// commands, give these (cutOffVO):
//
//   - A key VoiceOver takes (a VO key, its Quick Nav, its menus' keys:
//     voiceOverKey) starts a new utterance, cutting off what it was saying;
//     so does Control alone (VoiceOver's "stop speaking") and a typed key
//     (a character, the space, Enter, Backspace or Delete with Shift at
//     most, voCutsSpeech), whose echo cuts off the one before.
//   - Trackpad Commander's two-finger tap pauses VoiceOver's speech
//     (pauseVO), as Shift pauses NVDA's: what it said so far is cut off,
//     unless a second two-finger tap resumes it before VoiceOver says
//     anything new or is cut off otherwise.
//   - Focus landing on another element cuts off all it was still saying;
//     so does the VoiceOver cursor moving onto a menu shown without focus
//     (AXMenuOpened, menustart.go's voMenuOpened).
//   - An assertive live region (an alert's too) cuts off all it was saying;
//     a polite one is queued, and cuts nothing off but the speech for an
//     expanded change it came with (below), except during a Read All still
//     being said in the batch (VO-A, VO-B, the page's auto-speak:
//     voStillReading), which VoiceOver doesn't break for it: the polite
//     region is dropped, unsaid and kept out of VO-N (voDrop), though its
//     text still reaches the braille history. Medium
//     confidence: Adrian Roselli found "aria-live="polite" is not announced
//     during read-all (Ctrl + Opt + A)" with Safari
//     (https://adrianroselli.com/2026/01/live-region-support.html), and
//     Chrome hands VoiceOver the same native notification WebKit does;
//     nobody has tested Chrome. Outside a Read All a polite region still
//     queues. This is VoiceOver's own
//     reading of the region's AXARIALive, at lower confidence: in an
//     ordinary Chrome window Chromium posts the native
//     kAXLiveRegionChangedNotification on the changed node, 20 ms later
//     (kLiveRegionChangeIntervalMS, Safari's WebKit value) and only if the
//     node is still alive, with no text and no priority; VoiceOver reads the
//     region itself from AXARIALive, AXARIARelevant, AXARIAAtomic and
//     AXARIABusy. An alert posts kAXLiveRegionCreatedNotification first.
//     Only in an app-shim (PWA) window, an NSAccessibilityRemoteUIElement,
//     does Chromium post a live region as an announcement with a priority;
//     that window isn't simulated.
//   - Live text given with the focus expanded or collapsed in place (within
//     voLiveChangeWindow) cuts off VoiceOver's speech for that change, the
//     region polite or not (liveCutsChangeVO): measured, VoiceOver is heard
//     saying only the live text; the 20 ms bound is an assumption (only live
//     text given in the same task was measured). A row or tree item's
//     expansion isn't marked.
//   - An ariaNotify with priority "high" is an announcement at
//     NSAccessibilityPriorityHigh and cuts off all it was saying; a normal
//     one (NSAccessibilityPriorityMedium) cuts nothing off, and is dropped
//     while VoiceOver still has speech in the batch not cut off (a Read
//     All, focus speech, a hint: voSpeaking), spoken only when VoiceOver is
//     silent. macOS has no priority that waits behind current speech: "VoiceOver
//     drops a medium-priority announcement that arrives while it is
//     speaking", a native NSButton's in exactly the same case, delays not
//     helping, nothing signalling the drop
//     (https://github.com/AccessKit/accesskit/issues/852, macOS 27.0.1).
//     The dropped one is unsaid and kept out of VO-N (voDrop). Medium
//     confidence. Chromium doesn't read interrupt on macOS, so "all" or
//     "pending" alone is Medium too.
//
// Both are BrowserAccessibilityManagerMac's (FireGeneratedEvent's
// LIVE_REGION_CHANGED and ALERT, FireAriaNotificationEvent):
// https://raw.githubusercontent.com/chromium/chromium/main/ui/accessibility/platform/browser_accessibility_manager_mac.mm

// sayAllMark is where a say all started: where its speech starts in the
// feed (a.said), and the cursor and its containers then. Say all moves
// NVDA's caret to each line as its speech starts (sayAll's index
// callbacks), so a key that cuts it off in the same batch, before any of it
// was heard, leaves the cursor where say all started.
type sayAllMark struct {
	said, line, offset, anchor int
	stack                      []int
	path                       []cursorAncestor
}

// focusSpan is the part of the feed that focus moving to an element spoke.
type focusSpan struct {
	from, to int // a.said[from:to]
	node     int // the element's NodeID
}

// startBatch starts a batch of actions: what was said before it is taken as
// heard in full.
func startBatch(a *announcer) {
	if a == nil {
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	speakHint(a) // VoiceOver's pause passed (hints.go)
	endPause(a)  // a wait: the paused speech stayed unheard
	endPauseVO(a)
	a.batching, a.batchFrom, a.focusSpans = true, len(a.said), nil
	if a.nvda != nil {
		a.nvda.sayAllMark = nil // say all before the batch was heard
		a.nvda.fieldSayAllMark, a.nvda.fieldSayAllCut = nil, false
		a.nvda.objSayAllMark = nil
		a.nvda.sayAllChunks = nil
	}
	if a.vo != nil {
		a.vo.reading = nil // a Read All before the batch was heard (vosection.go)
		a.vo.dropped = nil
	}
}

// endBatch ends the batch of actions.
func endBatch(a *announcer) {
	if a == nil {
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	endPause(a) // never resumed: never heard
	endPauseVO(a)
	a.batching, a.focusSpans = false, nil
	speakHint(a) // the element stayed focused to the end: VoiceOver's pause passed (hints.go)
}

// cutOffForKey marks what NVDA said so far in the batch as cut off by key,
// which NVDA gets now, unless the key doesn't cancel speech; Shift pauses
// it instead (pauseNVDA). The key NVDA passes through (NVDA+F2) never
// reaches inputCore.executeGesture (keyboardHandler.internal_keyDownEvent
// returns first while passKeyThroughCount >= 0), so it neither cancels nor
// pauses NVDA's speech.
func cutOffForKey(b *Browser, k string) {
	a := b.announcer
	if a == nil {
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	cutOffForKeyIn(a, k)
}

// cutOffForKeyIn is cutOffForKey with a's lock held.
func cutOffForKeyIn(a *announcer, k string) {
	cutOffForKeysIn(a, k, k)
}

// cutOffForStickyKey is cutOffForKey for key heard, which NVDA gets as
// nvdaGets: with its key latched by Sticky Keys, "t" is NVDA+t to NVDA
// (stickykeys.go), while VoiceOver hears the key pressed.
func cutOffForStickyKey(b *Browser, heard, nvdaGets string) {
	a := b.announcer
	if a == nil {
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	cutOffForKeysIn(a, heard, nvdaGets)
}

// cutOffForKeysIn is cutOffForKeyIn for key heard, pressed, which NVDA
// gets as nvdaGets.
func cutOffForKeysIn(a *announcer, heard, nvdaGets string) {
	cutOffForKeyHeard(a, heard)
	pk := parseKey(nvdaGets)
	passed := modeOf(a.nvda) == action.NVDAModeOneKeyPass
	if a.nvda != nil && !passed && !loneModifier(a.nvda, pk) {
		a.nvda.fieldSayAllCut = false // a modifier leaves it to the next key
	}
	if modeOf(a.nvda) == action.NVDAModeSleep || passed {
		return
	}
	set, inputHelp := nvdaSettingsOf(a.nvda), modeOf(a.nvda) == action.NVDAModeInputHelp
	if pausesSpeech(set, pk, inputHelp) {
		pauseNVDA(a)
		return
	}
	if !cancelsSpeech(set, pk, inputHelp) {
		return
	}
	cancelSpeechNVDA(a)
}

// cutOffForSwallowedKeyIn is cutOffForKeyIn for a key NVDA's keyboard hook
// swallows before inputCore.executeGesture (the Sticky Keys lock and
// release presses of its key, stickykeys.go): NVDA counts it
// (keyboardHandler.keyCounter) but cuts none of its speech off; VoiceOver
// hears it as any key.
func cutOffForSwallowedKeyIn(a *announcer, k string) {
	cutOffForKeyHeard(a, k)
}

// cutOffForKeyHeard is what any key does before NVDA runs its gesture:
// VoiceOver's pause and speech cut short, NVDA's key count.
func cutOffForKeyHeard(a *announcer, k string) {
	if a.batching {
		a.hint = nil // a key cuts VoiceOver's pause short (hints.go)
	}
	pk := parseKey(k)
	passed := modeOf(a.nvda) == action.NVDAModeOneKeyPass
	if a.nvda != nil && !passed {
		// keyboardHandler.keyCounter: every key NVDA gets, asleep too, but
		// not the one it passes through (_shouldPassKeyThrough returns
		// first). See nvdaBrailleMessage.
		a.nvda.keyCount++
	}
	// A caret key in a field cuts off too, as VoiceOver echoes it (#182).
	if voCutsSpeech(pk) || (voiceOverEditing(a) || chromeFieldFocused(a.nvda)) && voiceOverKeyMoves(pk) {
		cutOffVO(a, a.batchFrom, len(a.said))
	}
}

// cancelSpeechNVDA is speech.cancelSpeech, with a's lock held: what NVDA
// said so far in the batch is cut off, its pause ends and its say all
// stops (SayAllHandler.stop).
func cancelSpeechNVDA(a *announcer) {
	if a.nvda != nil {
		a.nvda.paused = nil // cancelSpeech: nothing is paused any more
	}
	cutOffNVDA(a, a.batchFrom, len(a.said))
	stopSayAll(a)
	// A say all whose speech the speech mode dropped waits, running, in
	// any batch after (see stallSayAll): this key came during it
	// (gesture.wasInSayAll), and stops it.
	if st := a.nvda; st != nil {
		switch st.sayAllWaiting {
		case sayAllDocWaiting:
			st.sayAllCut = true
		case sayAllFieldWaiting:
			st.fieldSayAllCut = true
		}
		st.sayAllWaiting = sayAllNotWaiting
	}
}

// stopSayAll stops the batch's say all, as speech.cancelSpeech does
// (SayAllHandler.stop): a say all cut off before it was heard leaves the
// cursor where it started. Call it with a.mu held.
func stopSayAll(a *announcer) {
	if st := a.nvda; st != nil && st.sayAllMark != nil {
		if m := st.sayAllMark; a.batching && m.said >= a.batchFrom {
			st.line, st.offset, st.anchor, st.stack, st.path = m.line, m.offset, m.anchor, m.stack, m.path
			if modeOf(st) == action.NVDAModeBrowse {
				reviewFollow(st)
			}
			st.sayAllCut = true // the key came during say all (see skimKey)
		}
		st.sayAllMark = nil
	}
	// Likewise a say all in a focused field: its caret goes back.
	if st := a.nvda; st != nil && st.fieldSayAllMark != nil {
		if m := st.fieldSayAllMark; a.batching && m.said >= a.batchFrom {
			restoreFieldSayAll(a, m)
			st.fieldSayAllCut = true // the key came during say all (see pressInField)
		}
		st.fieldSayAllMark = nil
	}
	// And a say all over objects (NVDA+B): the navigator object goes back.
	if st := a.nvda; st != nil && st.objSayAllMark != nil {
		if m := st.objSayAllMark; a.batching && m.said >= a.batchFrom {
			restoreObjSayAll(st, m)
		}
		st.objSayAllMark = nil
	}
}

// speechPause is a screen reader's speech paused in a batch: NVDA's Shift
// (pauseNVDA, speech.pauseSpeech) or VoiceOver's two-finger tap (pauseVO).
// It holds where the feed ended then (said), the items the pause cut off
// (marked) and whether the reader cancelled its speech since (cancelled),
// which cutOffNVDA or cutOffVO sets. lift is set on VoiceOver's pause that
// a drag's lift made ("Pause speech when not touching the trackpad",
// voLiftPause), which a touch or drag resumes too.
type speechPause struct {
	said      int
	marked    []int
	cancelled bool
	lift      bool
}

// pauseNVDA is Shift alone (speechEffectWhenExecuted's SPEECHEFFECT_PAUSE,
// or SPEECHEFFECT_RESUME while paused): what NVDA said so far in the batch
// is cut off, unless Shift comes again, resuming it, before NVDA says
// anything new (speech.speak cancels paused speech first) or cancels its
// speech. A say all paused waits; if it is never resumed, none of it is
// heard and the cursor goes back where it started (endPause). Call it with
// a.mu held.
func pauseNVDA(a *announcer) {
	st := a.nvda
	if st == nil || !a.batching {
		return
	}
	if p := st.paused; p != nil {
		if !p.cancelled && !nvdaSaidSince(a, p.said) {
			for _, i := range p.marked {
				a.said[i].NVDACutOff = false
			}
			st.paused = nil
			return
		}
		endPause(a) // NVDA spoke since, cancelling the paused speech first
	}
	p := &speechPause{said: len(a.said)}
	for i := a.batchFrom; i < len(a.said); i++ {
		if cancellable(a.said[i]) && !a.said[i].NVDACutOff {
			a.said[i].NVDACutOff = true
			p.marked = append(p.marked, i)
		}
	}
	st.paused = p
}

// endPause ends NVDA's pause for good, its speech never resumed: a say all
// it paused stops (stopSayAll). Call it with a.mu held.
func endPause(a *announcer) {
	if st := a.nvda; st != nil && st.paused != nil {
		st.paused = nil
		stopSayAll(a)
	}
}

// voPauseTap is the state of VoiceOver's speech as a two-finger tap comes,
// before the tap cuts it off (voTakeKey): whether the tap resumes a pause,
// and the items it newly cuts off, VoiceOver's speech so far in the batch
// not cut off yet.
type voPauseTap struct {
	resume bool
	uncut  []int
}

// voBeforePauseTap is the state pauseVO needs, taken before the two-finger
// tap cuts VoiceOver's speech off, so that the tap's own cut neither cancels
// the pause it resumes nor hides what it pauses. Call it with a.mu held.
func voBeforePauseTap(a *announcer) voPauseTap {
	var t voPauseTap
	if a.vo != nil && a.vo.paused != nil {
		p := a.vo.paused
		t.resume = !p.cancelled && !voSaidSince(a, p.said)
	}
	if a.batching {
		for i := a.batchFrom; i < len(a.said); i++ {
			if voCuttable(a.said[i]) && !a.said[i].VoiceOverCutOff {
				t.uncut = append(t.uncut, i)
			}
		}
	}
	return t
}

// pauseVO is VoiceOver's two-finger tap ("pause or resume speaking"), the
// counterpart of NVDA's Shift (pauseNVDA) on VoiceOver's own state: what
// VoiceOver said so far in the batch, cut off by the tap (voTakeKey), stays
// cut off unless a second two-finger tap comes, resuming it, before
// VoiceOver says anything new. New VoiceOver speech, the batch's end or a
// wait, or anything else cutting VoiceOver off while it is paused
// (cutOffVO) drops the paused speech. t is voBeforePauseTap's, taken
// before the tap's cut. It reports whether the tap resumed the speech.
// Call it with a.mu held.
func pauseVO(a *announcer, t voPauseTap) bool {
	if a.vo == nil {
		a.vo = newVOState(a)
	}
	if p := a.vo.paused; p != nil && t.resume {
		for _, i := range p.marked {
			if i < len(a.said) {
				a.said[i].VoiceOverCutOff = false
			}
		}
		a.vo.paused = nil
		return true
	}
	a.vo.paused = &speechPause{said: len(a.said), marked: t.uncut}
	return false
}

// endPauseVO ends VoiceOver's pause for good, its speech never resumed.
// Call it with a.mu held.
func endPauseVO(a *announcer) {
	if a.vo != nil {
		a.vo.paused = nil
	}
}

// voSaidSince reports whether VoiceOver said anything in a.said[from:].
func voSaidSince(a *announcer, from int) bool {
	for _, s := range a.said[min(from, len(a.said)):] {
		if s.VoiceOver {
			return true
		}
	}
	return false
}

// nvdaSaidSince reports whether NVDA said anything in a.said[from:].
func nvdaSaidSince(a *announcer, from int) bool {
	for _, s := range a.said[min(from, len(a.said)):] {
		if s.NVDA {
			return true
		}
	}
	return false
}

// loneModifier reports whether k is a modifier key on its own to NVDA
// (KeyboardInputGesture.isModifier): Shift, Control, Alt, Windows, the NVDA
// key (Insert, the numpad's Insert, Caps Lock: those that are one). NVDA
// runs nothing for it, but a say all it came during is kept for the next
// key (executeGesture's lastModifierWasInSayAll), for skim reading.
func loneModifier(st *nvdaState, k key) bool {
	switch k.base {
	case "Shift", "Control", "Alt", "Meta":
		return true
	}
	return nvdaModifierKey(st, k)
}

// nvdaModifierKey reports whether k's key is an NVDA modifier
// (keyboardHandler.isNVDAModifierKey), as NVDASettings' NVDAModifierKeys
// make them: the NVDA key written NVDA, the extended Insert key (Insert)
// with InsertNVDAKey, the numpad's Insert (Numpad0 with Num Lock off,
// VK_INSERT not extended) with NumpadInsertNVDAKey, and Caps Lock with
// CapsLockNVDAKey.
func nvdaModifierKey(st *nvdaState, k key) bool {
	s := nvdaSettingsOf(st)
	switch k.base {
	case "NVDA":
		return true
	case "Insert":
		return s.InsertNVDAKey
	case "Numpad0":
		return !k.numLock && s.NumpadInsertNVDAKey
	case "CapsLock":
		return s.CapsLockNVDAKey
	}
	return false
}

// nvdaKeyAlone is the key st's NVDA key pressed alone (written NVDA) is,
// by Playwright's name: the first of the extended Insert, the numpad's
// Insert and Caps Lock that is one of NVDA's keys, as
// getNVDAModifierKeys lists them (KeyboardInputGesture.fromName's "nvda").
func nvdaKeyAlone(st *nvdaState) string {
	s := nvdaSettingsOf(st)
	switch {
	case s.InsertNVDAKey:
		return "Insert"
	case s.NumpadInsertNVDAKey:
		return "Numpad0"
	case s.CapsLockNVDAKey:
		return "CapsLock"
	}
	return "Insert" // no NVDA key: not valid settings (preset.Validate)
}

// sayAllLiveAt is where, in the feed, NVDA speaks a live region that speaks
// while a say all of this batch is still being said, and false when none
// is. Say all's speech is NVDA's normal priority, queued a reading chunk at
// a time, up to sayAllBuffered ahead (sayAll's MAX_BUFFERED_LINES): an
// assertive live region (Spri.NEXT) is spoken after the chunk being said,
// the first; a polite one (Spri.NORMAL) is queued after the chunks queued
// so far, and say all goes on after it.
func sayAllLiveAt(a *announcer, assertive bool) (int, bool) {
	st := a.nvda
	// The say all is still being said until the next batch (or a wait in
	// this one) takes the speech before it as heard: until then its mark
	// stays, its speech after where the batch's starts.
	if st == nil || len(st.sayAllChunks) == 0 {
		return 0, false
	}
	if st.paused != nil {
		return 0, false // paused: speaking cancels the paused say all first
	}
	if !sayAllPending(a) {
		return 0, false
	}
	after := sayAllBuffered
	if assertive {
		after = 1
	}
	if after >= len(st.sayAllChunks) {
		return 0, false // after all of it: appended as any speech
	}
	return st.sayAllChunks[after], true
}

// sayAllPending reports whether a say all of this batch is still being said
// (SayAllHandler.isRunning): its mark stays until the next batch, or a wait
// in this one, takes the speech before it as heard.
func sayAllPending(a *announcer) bool {
	st := a.nvda
	return st != nil && (st.sayAllMark != nil && st.sayAllMark.said >= a.batchFrom ||
		st.fieldSayAllMark != nil && st.fieldSayAllMark.said >= a.batchFrom ||
		st.objSayAllMark != nil && st.objSayAllMark.said >= a.batchFrom)
}

// sayAllBuffered is how many reading chunks say all queues ahead of the one
// being spoken (sayAll's MAX_BUFFERED_LINES).
const sayAllBuffered = 10

// insertLiveSaid puts a live region's item, processed as appendLiveSaid does
// (so in sleep mode too), into the feed at pos, moving what was recorded of
// the feed after it along.
func insertLiveSaid(a *announcer, pos int, item preset.Announcement) {
	insertSaidWith(a, pos, item, appendLiveSaid)
}

// insertSaid is insertLiveSaid for an item processed as appendSaid does:
// in sleep mode NVDA says nothing of it.
func insertSaid(a *announcer, pos int, item preset.Announcement) {
	insertSaidWith(a, pos, item, appendSaid)
}

// insertSaidWith puts item, processed by add, into the feed at pos, moving
// what was recorded of the feed after it along.
func insertSaidWith(a *announcer, pos int, item preset.Announcement, add func(*announcer, ...preset.Announcement) []preset.Announcement) {
	before := len(a.said)
	a.said = add(a, item)
	added := slices.Clone(a.said[before:])
	a.said = slices.Insert(a.said[:before], pos, added...)
	k := len(added)
	if st := a.nvda; st != nil {
		for i, c := range st.sayAllChunks {
			if c >= pos {
				st.sayAllChunks[i] = c + k
			}
		}
	}
	for i, s := range a.focusSpans {
		if s.from >= pos {
			a.focusSpans[i].from += k
		}
		if s.to >= pos {
			a.focusSpans[i].to += k
		}
	}
	if m := a.nvdaChange; m != nil && m.pos >= pos {
		m.pos += k // a live item put in at the mark goes before it, the next after that one
	}
	if m := a.voChange; m != nil {
		if m.from >= pos {
			m.from += k
		}
		if m.to > pos {
			m.to += k
		}
	}
}

// changeMark is where, in the feed, NVDA's speech for the focus changed in
// place starts, and when the page changed it (its queue entry's time, in
// milliseconds since the epoch).
type changeMark struct {
	pos int
	t   float64
}

// nvdaPumpDelay is how long, in milliseconds, a win event waits in NVDA's
// winEventLimiter at most before NVDA's core pumps it (core.py's
// PUMP_MAX_DELAY, the delayed pump internalWinEventHandler requests for
// any event but a focus): live text the page gives that long after a
// change of the focus at most is on NVDA's event queue first. Medium
// confidence: the pump may come sooner.
const nvdaPumpDelay = 10.0

// queueStamp is the time of the entry src's queue handed over last, false
// when it can't be read.
func queueStamp(a *announcer, src queueSource) (float64, bool) {
	var res struct {
		Result struct {
			Value json.RawMessage `json:"value"`
		} `json:"result"`
	}
	if callQueue(a, src, "stamp", announcerGroup, &res) != nil {
		return 0, false
	}
	var t float64
	if len(res.Result.Value) == 0 || json.Unmarshal(res.Result.Value, &t) != nil {
		return 0, false
	}
	return t, true
}

// stampOf returns a reader of the time of the entry src's queue handed over
// last that asks the page once, however often it is called.
func stampOf(a *announcer, src queueSource) func() (float64, bool) {
	var t float64
	var ok, done bool
	return func() (float64, bool) {
		if !done {
			t, ok = queueStamp(a, src)
			done = true
		}
		return t, ok
	}
}

// descendantMoved reports whether fe's active descendant is another than
// prev's, or prev's (or an open popup) went away, as a select's popup
// closing does: Chromium reports that as a focus change.
func descendantMoved(fe, prev *preset.FocusedElement) bool {
	ad := fe.ActiveDescendant
	if ad == nil {
		return prev != nil && (prev.ActiveDescendant != nil || (prev.NVDAPopup != nil && fe.NVDAPopup == nil))
	}
	pad := prev.ActiveDescendant
	return pad == nil || ad.NodeID == 0 || ad.NodeID != pad.NodeID
}

// noteChangeNVDA keeps a.nvdaChange after the focus entry, whose time stamp
// `stamp` reads, was handed over and spoken from a.said[from] on: focus
// moved (moved) forgets it; the focus changed in place, NVDA saying
// something of it, marks where that starts, unless an earlier change within
// nvdaPumpDelay is marked (NVDA pumps the two together).
func noteChangeNVDA(a *announcer, stamp func() (float64, bool), from int, moved bool) {
	if moved {
		a.nvdaChange = nil
		return
	}
	if a.nvda == nil || !slices.ContainsFunc(a.said[from:], func(it preset.Announcement) bool { return it.NVDA }) {
		return
	}
	t, ok := stamp()
	if !ok {
		return
	}
	if m := a.nvdaChange; m != nil && m.pos <= len(a.said) && t >= m.t && t-m.t <= nvdaPumpDelay {
		return
	}
	a.nvdaChange = &changeMark{pos: from, t: t}
}

// liveBeforeChange reports whether NVDA speaks the live batch, whose time
// stamp `stamp` reads, handed over before its speech for the focus changed
// in place (a.nvdaChange), as real NVDA does when the page made both
// changes together: nvdaHelper's in-process hook in Chrome queues the live
// text (ia2LiveRegions.cpp, nvdaControllerInternal_reportLiveRegion's
// queueFunction on the event queue) at once, while the state change
// (EVENT_OBJECT_STATECHANGE, out of process) waits in the winEventLimiter
// until the next core pump, whose IAccessibleHandler.pumpAll queues its
// event_stateChange behind it (core.py). So does a description's change, a
// focus ancestor's state and a header's sort (changeNVDA). It is the batch
// given within nvdaPumpDelay of that change.
func liveBeforeChange(a *announcer, stamp func() (float64, bool)) bool {
	m := a.nvdaChange
	if m == nil || m.pos > len(a.said) {
		return false
	}
	t, ok := stamp()
	return ok && t >= m.t && t-m.t <= nvdaPumpDelay
}

// voChangeMark is VoiceOver's speech for the focus expanded or collapsed in
// place, a.said[from:to], and when the page changed it (its queue entry's
// time, in milliseconds since the epoch).
type voChangeMark struct {
	from, to int
	t        float64
}

// voLiveChangeWindow is how long, in milliseconds, after the focus expanded
// or collapsed in place live text the page gives cuts off VoiceOver's
// speech for that change. An unmeasured bound: only live text given in the
// same task was measured; given later, it isn't, and is taken as queued
// after the change's speech. Chromium's own 20 ms delay of the region's
// notification (kLiveRegionChangeIntervalMS) doesn't set a window after an
// expanded change, so 20 ms is an assumption.
const voLiveChangeWindow = 20.0

// noteChangeVO keeps a.voChange after the focus entry was handed over and
// spoken from a.said[from] on, fe being the element focused now: focus moved
// (moved) forgets it; otherwise noteChangeVOFor marks the speech. Call it
// before a.last becomes fe.
func noteChangeVO(a *announcer, stamp func() (float64, bool), fe *preset.FocusedElement, from int, moved bool) {
	if moved {
		a.voChange = nil
		return
	}
	if a.last == nil {
		return
	}
	noteChangeVOFor(a, stamp, fe, a.last, from)
}

// noteChangeVOFor marks in a.voChange, whose time stamp `stamp` reads, the
// speech from a.said[from] on when cur, the element VoiceOver's focus is on,
// expanded or collapsed in place against prev, the one it last heard of, and
// VoiceOver said something cuttable of it. Inside a web component these are
// the inner elements, not the host. Not marked: an editable combo box's
// expansion, said with its popup (voEchoAfterChange; not measured), nor a row
// or tree item's (Chromium posts other notifications for them).
func noteChangeVOFor(a *announcer, stamp func() (float64, bool), cur, prev *preset.FocusedElement, from int) {
	if prev == nil || !expandedChanged(cur, prev) || preset.VoiceOverEditableComboBox(preset.VoiceOverFocus(cur)) ||
		cur.Role != nil && (*cur.Role == "row" || *cur.Role == "treeitem") ||
		!slices.ContainsFunc(a.said[min(from, len(a.said)):], voCuttable) {
		return
	}
	t, ok := stamp()
	if !ok {
		return
	}
	a.voChange = &voChangeMark{from: from, to: len(a.said), t: t}
}

// expandedChanged reports whether fe's expanded state is another than
// prev's: aria-expanded (or a native disclosure's) set, cleared or toggled.
func expandedChanged(fe, prev *preset.FocusedElement) bool {
	if fe.Expanded == nil || prev.Expanded == nil {
		return fe.Expanded != prev.Expanded
	}
	return *fe.Expanded != *prev.Expanded
}

// liveCutsChangeVO reports whether VoiceOver's live text in the batch, whose
// time stamp `stamp` reads, handed over cuts off its speech for the focus
// expanded or collapsed in place (a.voChange), as real VoiceOver with Chrome
// is heard saying only the live text when the page made both changes
// together, whether the region holds the control or not (measured with
// macOS 27.2.1, a log and a polite region): VoiceOver's reading of the
// region is what is heard. It is the batch given within voLiveChangeWindow
// of that change.
func liveCutsChangeVO(a *announcer, stamp func() (float64, bool)) bool {
	m := a.voChange
	if m == nil || m.to > len(a.said) {
		return false
	}
	t, ok := stamp()
	return ok && t >= m.t && t-m.t <= voLiveChangeWindow
}

// cancelsSpeech reports whether NVDA cancels its speech for key k under
// settings s (KeyboardInputGesture.speechEffectWhenExecuted): any but Shift
// (which pauses it, pausesSpeech) or a volume key, a modifier on its own
// included: Control, Alt, Windows or the NVDA key alone is a command, its
// name longer than one character, and executeGesture cancels before it
// drops a modifier. With speechInterruptForCharacters off, a character key
// (with Shift at most, the space too) and a toggle key (Caps Lock, Num
// Lock, Scroll Lock, with any modifiers, Caps Lock as the NVDA key too:
// shouldReportAsCommand returns False for one before it looks at them)
// don't either; with speechInterruptForEnter off, Enter doesn't (with any
// modifiers, the numpad's too). In input help every key does.
func cancelsSpeech(s preset.NVDASettings, k key, inputHelp bool) bool {
	if inputHelp {
		return true
	}
	switch k.base {
	case "", "Shift", "AudioVolumeMute", "AudioVolumeDown", "AudioVolumeUp":
		return false
	}
	if !s.SpeechInterruptForCharacters && (isCharacterKey(k) ||
		k.base == "CapsLock" || k.base == "NumLock" || k.base == "ScrollLock") {
		return false
	}
	if !s.SpeechInterruptForEnter && (k.base == "Enter" || k.base == "NumpadEnter") {
		return false
	}
	return true
}

// pausesSpeech reports whether key k pauses NVDA's speech under settings s,
// or resumes it while paused (speechEffectWhenExecuted's SPEECHEFFECT_PAUSE
// and SPEECHEFFECT_RESUME): Shift, with any modifiers, unless
// speechInterruptForCharacters is off. In input help it cancels instead.
func pausesSpeech(s preset.NVDASettings, k key, inputHelp bool) bool {
	return !inputHelp && k.base == "Shift" && s.SpeechInterruptForCharacters
}

// isCharacterKey reports whether k types a character to NVDA
// (KeyboardInputGesture.isCharacter): a key with a one-character name, or
// the space, with Shift at most.
func isCharacterKey(k key) bool {
	return !k.ctrl && !k.alt && !k.meta && !k.nvda && (utf8.RuneCountInString(k.base) == 1 || k.base == "Space")
}

// nvdaDefaultBeep is the sound of a trapped character key in browse mode.
// winsound.MessageBeep asks Windows to play a system sound, which a key's
// speech.cancelSpeech or speech.pauseSpeech can't stop, so it is never
// marked cut off.
const nvdaDefaultBeep = "(sound: default beep)"

// uncuttableSounds are the sounds NVDA's speech cancel or pause can't stop:
// the beeps and the screen curtain's wave files (nvwave.playWaveFile, which
// only another wave file stops).
var uncuttableSounds = map[string]bool{
	nvdaDefaultBeep: true,
	// Sticky Keys' tones.beep, which cancelSpeech doesn't stop
	// (stickykeys.go).
	stickyNVDABeep:        true,
	stickyNVDAReleaseBeep: true,
	curtainWarnBeep:       true,
	curtainOnSound:        true,
	curtainOffSound:       true,
}

// cancellable reports whether NVDA's speech cancel or pause can cut off it:
// NVDA's speech, not the sound of the default beep or of a warning
// dialog's MessageBeep (curtainWarnBeep), nor mouse audio coordinates'
// tones.beep (audioCoordinatesSound).
func cancellable(it preset.Announcement) bool {
	return it.NVDA && !uncuttableSounds[it.Text] && !strings.HasPrefix(it.Text, audioCoordinatesSound)
}

// cutOffNVDA marks NVDA's items in a.said[from:to] as cut off, in a batch.
func cutOffNVDA(a *announcer, from, to int) {
	if !a.batching {
		return
	}
	if a.nvda != nil && a.nvda.paused != nil {
		a.nvda.paused.cancelled = true // Shift can't resume it any more
	}
	for i := max(from, a.batchFrom); i < min(to, len(a.said)); i++ {
		if cancellable(a.said[i]) {
			a.said[i].NVDACutOff = true
		}
	}
}

// cutOffVO marks VoiceOver's items in a.said[from:to] as cut off, in a
// batch. Its sounds ("(sound: …)") aren't speech, and stay unmarked. A
// Read All it cuts off leaves the VoiceOver cursor on the item VoiceOver
// was reading (voReadingCut), not the last it would have read.
func cutOffVO(a *announcer, from, to int) {
	if !a.batching {
		return
	}
	voReadingCut(a, voStillReading(a), max(from, a.batchFrom), to)
	if a.vo != nil && a.vo.paused != nil {
		a.vo.paused.cancelled = true // a two-finger tap can't resume it any more
	}
	for i := max(from, a.batchFrom); i < min(to, len(a.said)); i++ {
		if voCuttable(a.said[i]) {
			a.said[i].VoiceOverCutOff = true
		}
	}
}

// voCuttable reports whether it is VoiceOver's speech, which cutting
// VoiceOver off cuts off: not its sounds ("(sound: …)"), nor its voice
// changes ("(voice: …)", volanguage.go) and pitch changes ("(higher
// pitch)", voverbosity.go's voPitchMarker), which aren't speech either. A
// muted VoiceOver (votrackpad.go) has no voice changes all the same: they
// mark only the speech it says (voDetectLanguages); nor pitch changes,
// which speakUtterances drops with its speech.
func voCuttable(it preset.Announcement) bool {
	return it.VoiceOver && !strings.HasPrefix(it.Text, "(sound: ") && !voNonSpeechMarker(it)
}

// voCutsSpeech reports whether key k, reaching the page past VoiceOver,
// cuts off VoiceOver's speech: Control alone (VoiceOver's "stop speaking"),
// or a typed key, with Shift at most (a character, the space, Enter,
// Backspace, Delete), whose echo starts.
func voCutsSpeech(k key) bool {
	if k.base == "Control" && !k.shift && !k.alt && !k.meta && !k.cmd {
		return true
	}
	if k.ctrl || k.alt || k.meta || k.nvda || k.vo || k.cmd || k.fn {
		return false
	}
	switch k.base {
	case "Space", "Enter", "NumpadEnter", "Backspace", "Delete":
		return true
	}
	return utf8.RuneCountInString(k.base) == 1
}

// voHighPriority cuts off what VoiceOver said so far in the batch, as an
// ariaNotify announcement at NSAccessibilityPriorityHigh or an assertive
// live region (VoiceOver's own reading of AXARIALive; Chromium gives a live
// region no priority) comes, VoiceOver listening. Call it with a.mu held.
func voHighPriority(a *announcer) {
	cutOffVO(a, a.batchFrom, len(a.said))
}

// voSpeaking reports whether VoiceOver still has speech in the batch that
// isn't cut off (voCuttable, not VoiceOverCutOff): a Read All, focus speech,
// a hint, an echo. An announcement at NSAccessibilityPriorityMedium (a
// normal ariaNotify) arriving then is dropped: macOS has no priority that
// waits behind current speech (https://github.com/AccessKit/accesskit/issues/852).
// Call it with a.mu held.
func voSpeaking(a *announcer) bool {
	if !a.batching {
		return false
	}
	for i := len(a.said) - 1; i >= max(a.batchFrom, 0); i-- {
		if voCuttable(a.said[i]) && !a.said[i].VoiceOverCutOff {
			return true
		}
	}
	return false
}

// voDrop records text, an announcement VoiceOver dropped while speaking:
// it says nothing for it and, never having heard it, keeps it out of its
// Notifications menu (VO-N) (Apple says nothing of this: the safe choice).
// The braille history is the caller's to keep: a dropped polite live
// region still reaches it (Roselli found it "acts assertive in Braille
// displays", so the caller records it with voRecordHistory), while the
// ariaNotify drop leaves it out (AccessKit #852 says nothing about
// braille). The action's result says so (voDroppedReported). Call it with
// a.mu held.
func voDrop(a *announcer, text string) {
	if a.vo == nil {
		a.vo = newVOState(a)
	}
	a.vo.dropped = append(a.vo.dropped, text)
}

// voDroppedReported says which announcements VoiceOver dropped in the
// action just performed, nil for none.
func voDroppedReported(b *Browser) *string {
	a := b.announcer
	if a == nil {
		return nil
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.vo == nil || len(a.vo.dropped) == 0 {
		return nil
	}
	quoted := make([]string, len(a.vo.dropped))
	for i, t := range a.vo.dropped {
		quoted[i] = strconv.Quote(t)
	}
	a.vo.dropped = nil
	msg := "VoiceOver dropped " + strings.Join(quoted, ", ") + ": it came while VoiceOver was still speaking, at a priority that doesn't interrupt (a normal-priority ariaNotify, or a polite live region during Read All), so VoiceOver didn't say it and it isn't in VoiceOver's Notifications menu (VO-N)."
	return &msg
}

// noteFocusSpeech records that a.said[from:] is what focus on element node
// (its NodeID) spoke, after cutting off the focus speech of the other
// elements focus left in the batch (NVDA's, see cutExpiredFocusNVDA) and all
// VoiceOver was still saying before it (VoiceOver's); moved says focus came
// to it from elsewhere (not a change on the element focused). Call it with
// a.mu held.
func noteFocusSpeech(a *announcer, node, from int, moved bool) {
	if !a.batching {
		return
	}
	if moved {
		cutOffVO(a, a.batchFrom, from)
		cutExpiredFocusNVDA(a, func(s focusSpan) bool { return s.node == node })
	}
	if len(a.said) > from {
		a.focusSpans = append(a.focusSpans, focusSpan{from: from, to: len(a.said), node: node})
	}
}

// noteFocusSpeechNVDA is noteFocusSpeech for a focus NVDA alone has
// (menustart.go): the focus speech of the elements focus left in the batch
// is cut off, NVDA's, and VoiceOver's speech is left as it is.
func noteFocusSpeechNVDA(a *announcer, node, from int) {
	if !a.batching {
		return
	}
	cutExpiredFocusNVDA(a, func(s focusSpan) bool { return s.node == node })
	if len(a.said) > from {
		a.focusSpans = append(a.focusSpans, focusSpan{from: from, to: len(a.said), node: node})
	}
}

// cutExpiredFocusNVDA cuts off the focus speech NVDA gave in the batch of
// the elements focus has left (a.focusSpans, but those keep keeps), as
// focus moving on removes the speech whose FocusLossCancellableSpeechCommand
// is no longer valid (doPreGainFocus' removeCancelledSpeechCommands). With
// "Attempt to cancel speech for expired focus events:" No
// (preset.NVDACancelsExpiredFocusSpeech false), NVDA attaches no such
// command and removes nothing: that speech is heard in full.
func cutExpiredFocusNVDA(a *announcer, keep func(s focusSpan) bool) {
	if a.nvda != nil && !preset.NVDACancelsExpiredFocusSpeech(a.nvda.settings) {
		return
	}
	for _, s := range a.focusSpans {
		if keep == nil || !keep(s) {
			cutOffNVDA(a, s.from, s.to)
		}
	}
}

// cancelForFocus cuts off what NVDA said in the batch when it cancels its
// speech as focus moves to fe after prev (preset.NVDAFocusCancel: focus
// entering a menu bar, a menu or a menu item): everything before
// a.said[from:], where fe's focus speech starts, and the items of that
// speech said for the ancestors focus entered before the menu.
func cancelForFocus(a *announcer, fe, prev *preset.FocusedElement, from int) {
	if !a.batching || modeOf(a.nvda) == action.NVDAModeSleep {
		return
	}
	n, ok := preset.NVDAFocusCancel(settingsOf(a), fe, prev)
	if !ok {
		return
	}
	cutOffNVDA(a, a.batchFrom, from)
	for i := from; i < len(a.said) && n > 0; i++ {
		if cancellable(a.said[i]) {
			a.said[i].NVDACutOff = true
			n--
		}
	}
}
