package session

import (
	"slices"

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
//     commands alike. A modifier alone (Shift pauses speech instead) or a
//     volume key doesn't, nor any key in sleep mode, which goes past NVDA.
//     With speechInterruptForCharacters off, a character key (Shift at
//     most, Space too) or a lock key doesn't either, in any mode (a browse
//     mode quick navigation letter too); with speechInterruptForEnter off,
//     Enter doesn't. In input help every key cancels.
//   - Focus moving to another element cancels the focus speech of the
//     elements it left (speech's _CancellableSpeechCommand, cleared by
//     removeCancelledSpeechCommands in doPreGainFocus). Live region speech
//     isn't.
//
// An assertive live region (NVDA's Spri.NEXT) or an alert (Spri.NOW) doesn't
// cut anything off: it goes before the speech waiting, and what it
// interrupts resumes afterwards. During a say all not yet heard, a live
// region's speech goes into it (sayAllLiveAt).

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
	if a.nvda != nil {
		a.nvda.fieldSayAllCut = false
	}
	if modeOf(a.nvda) == action.NVDAModeSleep {
		return
	}
	if !cancelsSpeech(parseKey(k), nvdaSettingsOf(a.nvda), modeOf(a.nvda) == action.NVDAModeInputHelp) {
		return // nor does say all's cursor go back: it only does after a cancel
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
// settings s (KeyboardInputGesture._get_speechEffectWhenExecuted): any but a
// modifier on its own or a volume key. With speechInterruptForCharacters
// off, a key that isn't a command doesn't (_get_shouldReportAsCommand: a
// character, Space included, with Shift at most, or a lock key), and with
// speechInterruptForEnter off Enter doesn't. In input help (inputHelp) any
// key does, whatever the settings.
func cancelsSpeech(k key, s preset.NVDASettings, inputHelp bool) bool {
	switch k.base {
	case "", "Shift", "Control", "Alt", "Meta", "NVDA", "Insert",
		"AudioVolumeMute", "AudioVolumeDown", "AudioVolumeUp":
		return false
	}
	if inputHelp {
		return true
	}
	if !s.SpeechInterruptForCharacters {
		switch {
		case k.isChar(), k.base == "Space" && !k.ctrl && !k.alt && !k.meta && !k.nvda:
			return false
		case k.base == "CapsLock" || k.base == "NumLock" || k.base == "ScrollLock":
			return false
		}
	}
	if k.base == "Enter" && !s.SpeechInterruptForEnter {
		return false
	}
	return true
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

// noteFocusSpeech records that a.said[from:] is what focus on element node
// (its NodeID) spoke, after cutting off the focus speech of the other
// elements focus left in the batch; moved says focus came to it from
// elsewhere (not a change on the element focused). Call it with a.mu held.
func noteFocusSpeech(a *announcer, node, from int, moved bool) {
	if !a.batching {
		return
	}
	if moved {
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
