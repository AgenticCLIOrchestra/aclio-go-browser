package session

import (
	"slices"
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
//     character or Enter doesn't; see cancelsSpeech). A modifier alone (Shift
//     pauses speech instead) or a volume key doesn't, nor any key in sleep
//     mode, which goes past NVDA.
//   - Focus moving to another element cancels the focus speech of the
//     elements it left (speech's _CancellableSpeechCommand, cleared by
//     removeCancelledSpeechCommands in doPreGainFocus). Live region speech
//     isn't.
//
// An assertive live region (NVDA's Spri.NEXT) or an alert (Spri.NOW) doesn't
// cut anything off: it goes before the speech waiting, and what it
// interrupts resumes afterwards. During a say all not yet heard, a live
// region's speech goes into it (sayAllLiveAt).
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
//   - Focus landing on another element cuts off all it was still saying.
//   - A high-priority announcement cuts off all it was saying: Chromium
//     posts an assertive live region (an alert's too) and an ariaNotify with
//     priority "high" or interrupt "all" or "pending" with
//     NSAccessibilityPriorityHigh. A polite one (NSAccessibilityPriorityMedium)
//     is queued, and cuts nothing off.

// sayAllMark is where a say all started: where its speech starts in the
// feed (a.said), and the cursor and its containers then. Say all moves
// NVDA's caret to each line as its speech starts (sayAll's index
// callbacks), so a key that cuts it off in the same batch, before any of it
// was heard, leaves the cursor where say all started.
type sayAllMark struct {
	said, line, offset, anchor int
	stack                      []int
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
	a.batching, a.batchFrom, a.focusSpans = true, len(a.said), nil
	if a.nvda != nil {
		a.nvda.sayAllMark = nil // say all before the batch was heard
		a.nvda.fieldSayAllMark, a.nvda.fieldSayAllCut = nil, false
		a.nvda.sayAllChunks = nil
	}
}

// endBatch ends the batch of actions.
func endBatch(a *announcer) {
	if a == nil {
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	a.batching, a.focusSpans = false, nil
	speakHint(a) // the element stayed focused to the end: VoiceOver's pause passed (hints.go)
}

// cutOffForKey marks what NVDA said so far in the batch as cut off by key,
// which NVDA gets now, unless the key doesn't cancel speech.
func cutOffForKey(b *Browser, k string) {
	a := b.announcer
	if a == nil {
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.batching {
		a.hint = nil // a key cuts VoiceOver's pause short (hints.go)
	}
	if a.nvda != nil {
		a.nvda.fieldSayAllCut = false
	}
	// A caret key in a field cuts off too, as VoiceOver echoes it (#182).
	if pk := parseKey(k); voiceOverOn(a) && (voCutsSpeech(pk) || voiceOverEditing(a) && voiceOverKeyMoves(pk)) {
		cutOffVO(a, a.batchFrom, len(a.said))
	}
	if modeOf(a.nvda) == action.NVDAModeSleep || !cancelsSpeech(nvdaSettingsOf(a.nvda), parseKey(k), modeOf(a.nvda) == action.NVDAModeInputHelp) {
		return
	}
	if parseKey(k).base == "CapsLock" && nvdaSettingsOf(a.nvda).CapsLockNVDAKey {
		return // an NVDA modifier on its own
	}
	cutOffNVDA(a, a.batchFrom, len(a.said))
	// A say all cut off before it was heard leaves the cursor where it
	// started.
	if st := a.nvda; st != nil && st.sayAllMark != nil {
		if m := st.sayAllMark; a.batching && m.said >= a.batchFrom {
			st.line, st.offset, st.anchor, st.stack = m.line, m.offset, m.anchor, m.stack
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
	pending := st.sayAllMark != nil && st.sayAllMark.said >= a.batchFrom ||
		st.fieldSayAllMark != nil && st.fieldSayAllMark.said >= a.batchFrom
	if !pending {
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

// sayAllBuffered is how many reading chunks say all queues ahead of the one
// being spoken (sayAll's MAX_BUFFERED_LINES).
const sayAllBuffered = 10

// insertSaid puts item, processed as appendSaid does, into the feed at pos,
// moving what was recorded of the feed after it along.
func insertSaid(a *announcer, pos int, item preset.Announcement) {
	before := len(a.said)
	a.said = appendSaid(a, item)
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
}

// cancelsSpeech reports whether NVDA cancels its speech for key k under
// settings s (KeyboardInputGesture.speechEffectWhenExecuted): any but a
// modifier on its own or a volume key. With speechInterruptForCharacters off,
// a character key (with Shift at most, the space too) and a toggle key
// (Caps Lock, Num Lock, Scroll Lock, with any modifiers:
// shouldReportAsCommand returns False for one before it looks at them)
// don't either; with speechInterruptForEnter off, Enter doesn't (with any
// modifiers, the numpad's too). In input help every key does.
func cancelsSpeech(s preset.NVDASettings, k key, inputHelp bool) bool {
	if inputHelp {
		return true
	}
	switch k.base {
	case "", "Shift", "Control", "Alt", "Meta", "NVDA", "Insert",
		"AudioVolumeMute", "AudioVolumeDown", "AudioVolumeUp":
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

// isCharacterKey reports whether k types a character to NVDA
// (KeyboardInputGesture.isCharacter): a key with a one-character name, or
// the space, with Shift at most.
func isCharacterKey(k key) bool {
	return !k.ctrl && !k.alt && !k.meta && !k.nvda && (utf8.RuneCountInString(k.base) == 1 || k.base == "Space")
}

// cutOffNVDA marks NVDA's items in a.said[from:to] as cut off, in a batch.
func cutOffNVDA(a *announcer, from, to int) {
	if !a.batching {
		return
	}
	for i := max(from, a.batchFrom); i < min(to, len(a.said)); i++ {
		if a.said[i].NVDA {
			a.said[i].NVDACutOff = true
		}
	}
}

// cutOffVO marks VoiceOver's items in a.said[from:to] as cut off, in a
// batch.
func cutOffVO(a *announcer, from, to int) {
	if !a.batching {
		return
	}
	for i := max(from, a.batchFrom); i < min(to, len(a.said)); i++ {
		if a.said[i].VoiceOver {
			a.said[i].VoiceOverCutOff = true
		}
	}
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

// voHighPriority cuts off what VoiceOver said so far in the batch, as a
// high-priority announcement (NSAccessibilityPriorityHigh) comes, VoiceOver
// listening. Call it with a.mu held.
func voHighPriority(a *announcer) {
	if voiceOverOn(a) {
		cutOffVO(a, a.batchFrom, len(a.said))
	}
}

// noteFocusSpeech records that a.said[from:] is what focus on element node
// (its NodeID) spoke, after cutting off the focus speech of the other
// elements focus left in the batch (NVDA's) and all VoiceOver was still
// saying before it (VoiceOver's); moved says focus came to it from
// elsewhere (not a change on the element focused). Call it with a.mu held.
func noteFocusSpeech(a *announcer, node, from int, moved bool) {
	if !a.batching {
		return
	}
	if moved {
		cutOffVO(a, a.batchFrom, from)
		for _, s := range a.focusSpans {
			if s.node != node {
				cutOffNVDA(a, s.from, s.to)
			}
		}
	}
	if len(a.said) > from {
		a.focusSpans = append(a.focusSpans, focusSpan{from: from, to: len(a.said), node: node})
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
		if a.said[i].NVDA {
			a.said[i].NVDACutOff = true
			n--
		}
	}
}
