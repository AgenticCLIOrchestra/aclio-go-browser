package session

import (
	"slices"
	"strings"
	"time"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// NVDA's braille display output (preset.Preset's NVDABraille,
// SetNVDABraille), the counterpart of VoiceOver's (vobraille.go). With it
// on, what NVDA's braille handler shows is added to what was said as an
// announcement with NVDABraille set, in neither reader's feed, worded by
// preset/nvda_braille.go:
//
//   - Focus (handleGainFocus): in focus mode the focus ancestors that
//     changed and the focus object (preset.NVDABrailleFocus), the focus
//     ancestors' aria-brailleroledescription read from the DOM; the focus
//     object changing while focused shows it again (handleUpdate), after
//     the context already shown. In browse mode the focus is shown as the
//     line at the caret, which browse mode's focus reading moves there.
//   - Browse mode (handleCaretMove, a CursorManagerRegion): the line at
//     the caret as moving by line, quick navigation and say all take the
//     caret to it (nvdaBrailleLine), each field's text where it starts.
//   - A focused text field in focus mode (handleCaretMove, its region
//     updated by _handlePendingUpdate): after typing, deleting, a caret
//     key or selecting, its properties and the line at its caret again,
//     with the cursor or selection marked under it (nvdaBrailleCaret).
//   - Review (handleReviewMove): the line the review cursor moves to, and
//     the object object navigation moves the navigator to
//     (preset.NVDABrailleObject).
//   - Messages (braille.handler.message, nvdaBrailleMessage):
//     the ui.messages the simulation shows, which NVDA brailles too ("no next
//     heading", "Pass next key through", "caps lock on", "Braille
//     tethered to focus"), and a live region's text
//     (nvdaControllerInternal_reportLiveRegion's). Not with
//     braille.showMessages Disabled. A message stays messageTimeout
//     seconds (4) or, shown indefinitely, until dismissed; what the
//     display gets meanwhile goes behind it, and it is dismissed by the
//     first thing shown after a key NVDA got since (_doNewObject,
//     _handlePendingUpdate: keyboardHandler.keyCounter past
//     _keyCountForLastMessage). Its timeout ending shows what went behind
//     it, if anything did.
//
// braille.tetherTo (NVDA+Control+T, magnifier.go) decides what it
// follows: automatically (the default) both focus and review, "to focus"
// not the review cursor, "to review" not focus or the caret. With the
// braille mode set to speech output (NVDA+Alt+T) the display shows NVDA's
// speech, already in NVDA's feed, so nothing is added. Asleep (NVDA+Shift+S)
// NVDA shows nothing, live regions included. The display's
// width isn't simulated: the announcement is the whole text from where
// the display starts (the first new focus ancestor, the line's start),
// which a display shows a display's width at a time.

// nvdaBrailleState is what NVDA's braille display shows: ctx the regions
// of the focus context the display starts with on focus, obj the focus
// object's text after it, shown the last text its main buffer got (what
// the display shows when no message is up); reviewing is set while the
// review cursor stands in for the browse mode cursor (withReview), so what
// it reads is the review cursor's.
//
// msg is set while a braille message is up (its messageBuffer shown):
// msgKeys is the key count when it came (_keyCountForLastMessage), msgEnd
// when its timeout dismisses it (zero: shown indefinitely), and under
// what the main buffer had when it came: shown differing from it when the
// message goes, the display shows the text that went behind it.
//
// field is the node of the focused field whose caret the display follows
// (nvdaBrailleCaret) since its caret moved or its text changed, 0 for
// none: its region is then updated with its caret, not as the focus
// object changing (handleUpdate) shows it.
type nvdaBrailleState struct {
	ctx, obj, shown, under string
	reviewing, msg         bool
	msgKeys                int
	msgEnd                 time.Time
	field                  int
}

// SetNVDABraille turns NVDA's braille display output on or off for b
// (preset.Preset's NVDABraille), from the next thing NVDA reports.
func SetNVDABraille(b *Browser, on bool) {
	if a := b.announcer; a != nil {
		a.mu.Lock()
		defer a.mu.Unlock()
		a.nvdaBrailleOut = on
		if a.nvda != nil {
			a.nvda.braille = nvdaBrailleState{reviewing: a.nvda.braille.reviewing}
		}
	}
	b.nvdaBraille = on
}

// NVDABraille reports whether b's NVDA shows what it reports on a braille
// display.
func NVDABraille(b *Browser) bool {
	return b != nil && b.nvdaBraille
}

// nvdaBrailleShows reports whether a's NVDA braille display shows what NVDA
// reports now: the display on, NVDA awake (nvdaControllerInternal_reportLiveRegion
// returns early in sleep mode too; live set: a braille message, a live
// region's text among them), the braille mode following cursors, and the
// tether letting it through (review set: the review cursor's).
func nvdaBrailleShows(a *announcer, review, live bool) bool {
	if a == nil || !a.nvdaBrailleOut || a.nvda == nil {
		return false
	}
	st := a.nvda
	if st.brailleConf.speechOutput || modeOf(st) == action.NVDAModeSleep {
		return false
	}
	if live {
		return true
	}
	switch st.brailleConf.tether {
	case tetherFocus:
		return !review
	case tetherReview:
		return review
	}
	return true
}

// nvdaShowBraille writes text to NVDA's braille display's main buffer and
// adds it to what a said as what the display shows now. Nothing for an
// empty text. With a message up and no key NVDA got since it came, it goes
// behind the message, not shown yet; after a key it dismisses the message.
func nvdaShowBraille(a *announcer, text string) {
	if cells, row, ok := strings.Cut(text, "\n"); ok && strings.TrimSpace(row) != "" {
		// A field's line with its cursor's or selection's row
		// (preset.NVDABrailleField), lined up already: a blank line shows
		// its cursor alone.
		text = strings.TrimRight(cells, " ") + "\n" + strings.TrimRight(row, " ")
	} else if text = strings.TrimSpace(text); text == "" {
		return
	}
	nvdaBrailleMessageEnded(a)
	st := &a.nvda.braille
	st.shown = text
	if st.msg {
		if a.nvda.keyCount <= st.msgKeys {
			return // behind the message
		}
		st.msg = false // _dismissMessage
	}
	a.said = append(a.said, preset.Announcement{Text: text, NVDABraille: true})
}

// nvdaBrailleMessage is braille.handler.message: text, what NVDA says
// through ui.message (or a live region's text), shown on NVDA's braille
// display as a message, in place of what it showed. Not with the display
// off, NVDA asleep, the braille mode on speech output (its speech is
// shown, already in NVDA's feed) or braille.showMessages Disabled. The
// tether doesn't matter. It stays braille.messageTimeout seconds, or with
// Show indefinitely until the next thing shown after a key dismisses it
// (nvdaShowBraille).
func nvdaBrailleMessage(a *announcer, text string) {
	text = strings.TrimSpace(text)
	if text == "" || !nvdaBrailleShows(a, false, true) {
		return
	}
	set := nvdaSettingsOf(a.nvda)
	show := preset.NVDABrailleShowMessagesOf(set)
	if show == preset.NVDABrailleMessagesDisabled {
		return
	}
	// braille.handler.message calls autoScroll(enable=False) first: a
	// running automatic scroll stops.
	if nvdaBrailleScrolling(a.nvda, clock()) {
		a.nvda.brailleScrollPending = time.Time{}
	}
	nvdaBrailleMessageEnded(a)
	st := &a.nvda.braille
	// A message replacing one leaves the main buffer as it was under that
	// one.
	if !st.msg {
		st.under = st.shown
	}
	st.msg, st.msgKeys, st.msgEnd = true, a.nvda.keyCount, time.Time{}
	if show == preset.NVDABrailleMessagesUseTimeout {
		st.msgEnd = clock().Add(time.Duration(preset.NVDABrailleMessageTimeoutOf(set)) * time.Second) // _resetMessageTimer
	}
	a.said = append(a.said, preset.Announcement{Text: text, NVDABraille: true})
}

// nvdaBrailleMessageEnded dismisses the braille message whose timeout has
// passed (_dismissMessage, by its wx.CallLater), showing what went behind
// it, if anything did, as the display shows its main buffer again. Call it
// with a.mu held.
func nvdaBrailleMessageEnded(a *announcer) {
	if a == nil || a.nvda == nil {
		return
	}
	st := &a.nvda.braille
	if !st.msg || st.msgEnd.IsZero() || clock().Before(st.msgEnd) {
		return
	}
	st.msg = false
	if st.shown != st.under && st.shown != "" && a.nvdaBrailleOut && !a.nvda.brailleConf.speechOutput {
		a.said = append(a.said, preset.Announcement{Text: st.shown, NVDABraille: true})
	}
}

// messageNVDA is ui.message: NVDA says text and, with its braille display
// on, shows it as a braille message (nvdaBrailleMessage). Object and text
// speech (sayNVDA) isn't a message.
func messageNVDA(a *announcer, text string) {
	sayNVDA(a, text)
	nvdaBrailleMessage(a, text)
}

// nvdaBrailleFocus shows fe, focused now (or changed) after a.last, on
// NVDA's braille display, in focus mode: the focus context that changed
// and the focus object, or the focus object updated after the context
// shown. In browse mode a change of the focused element is shown by the
// line instead.
func nvdaBrailleFocus(a *announcer, fe *preset.FocusedElement) {
	if fe == nil || !nvdaBrailleShows(a, false, false) {
		return
	}
	st := &a.nvda.braille
	ctx, obj, moved := preset.NVDABrailleFocus(localeOf(a), settingsOf(a), nvdaBrailleContextAttrs(a, fe), a.last)
	if !moved {
		if obj == st.obj || modeOf(a.nvda) == action.NVDAModeBrowse {
			return
		}
		// An editable field (its text changed, say): its region is updated
		// with its caret, as a caret move updates it (nvdaBrailleCaret).
		if nvdaBrailleCaret(a, fe) {
			st.obj = obj
			return
		}
		ctx = st.ctx
	}
	st.ctx, st.obj, st.field = ctx, obj, 0
	nvdaShowBraille(a, ctx+" "+obj)
}

// nvdaBrailleCaret is BrailleHandler.handleCaretMove for the focused
// editable field fe (a.last when nil), whose caret moved or text changed
// in focus mode (typing, deleting, the caret keys, selecting): with the
// field's region the display's last (or braille tethered back to focus
// automatically), the region is updated (_handlePendingUpdate) and shown
// again, its properties and the line at its caret (TextInfoRegion), the
// cursor or selection marked under it (preset.NVDABrailleField). Nothing
// when that is what the display shows already, nor in browse mode, with
// braille tethered to review, or for a field whose active descendant is
// NVDA's focus. It reports whether fe is such a field, whose region it
// updated (or found as shown).
func nvdaBrailleCaret(a *announcer, fe *preset.FocusedElement) bool {
	if fe == nil {
		fe = a.last
	}
	if fe == nil || fe.NodeID == 0 || !nvdaBrailleShows(a, false, false) || !nvdaEditing(a) || a.last == nil || a.last.NodeID != fe.NodeID {
		return false
	}
	if ad := fe.ActiveDescendant; ad != nil && !ad.Missing && !ad.Ignored {
		return false
	}
	c := caretOf(a)
	if c.OK && c.Rich {
		c = richCaretOf(a)
	}
	if !c.OK {
		return false
	}
	st := &a.nvda.braille
	cc := nvdaBrailleCaretOf(c)
	cc.Context = st.ctx
	text := preset.NVDABrailleField(localeOf(a), settingsOf(a), nvdaBrailleContextAttrs(a, fe), cc)
	nvdaBrailleMessageEnded(a)
	if st.field == fe.NodeID && text == st.shown && !st.msg {
		return true
	}
	st.field = fe.NodeID
	nvdaShowBraille(a, text)
	return true
}

// nvdaBrailleCaretOf is field c's reading unit at its caret as NVDA's
// TextInfoRegion takes it (its update): the line (as laid out, wrapped
// lines too) the caret is on, or with a selection the line its unanchored
// end is on (the selection's end, one character back, when anchored at its
// start), the selection restricted to the line; the selection going on
// past the line's end (its line break) takes in the blank cell after it.
func nvdaBrailleCaretOf(c fieldCaret) preset.NVDABrailleCaret {
	text := []rune(c.Text)
	lines := fieldLines(text, c.Wraps)
	s, e := min(max(c.Start, 0), len(text)), min(max(c.End, 0), len(text))
	at := s
	if e > s && !c.Backward {
		at = e - 1
	}
	l := lines[fieldLineAt(lines, at)]
	out := preset.NVDABrailleCaret{Value: c.Text, Line: string(text[l.start:l.end]), First: l.start == 0, Cursor: -1}
	if e <= s {
		out.Cursor = s - l.start
		return out
	}
	out.SelStart = max(s, l.start) - l.start
	out.SelEnd = min(e, l.end) - l.start
	if e > l.end && l.brk {
		out.SelEnd = l.end - l.start + 1
	}
	return out
}

// nvdaBrailleRoleJS is this element's aria-brailleroledescription, as it
// is ("" for none).
const nvdaBrailleRoleJS = `function () {
  return this.nodeType === 1 ? (this.getAttribute('aria-brailleroledescription') || '') : '';
}`

// nvdaBrailleGroup is the object group the braille attribute reads use.
const nvdaBrailleGroup = "aclio-nvda-braille"

// nvdaBrailleContextAttrs is fe with the aria-brailleroledescription of its
// focus ancestors (and its active descendant's), read from the DOM, which
// Chromium gives NVDA as each one's IA2 attribute brailleroledescription:
// a copy, fe left as it is; fe itself when none has one.
func nvdaBrailleContextAttrs(a *announcer, fe *preset.FocusedElement) *preset.FocusedElement {
	if a.cdp == nil {
		return fe
	}
	read := func(ctx []preset.ContextItem) []preset.ContextItem {
		var out []preset.ContextItem
		for i, c := range ctx {
			if c.NodeID == 0 {
				continue
			}
			obj, err := resolveBackend(a.cdp, c.NodeID, nvdaBrailleGroup)
			if err != nil || obj == "" {
				continue
			}
			var role string
			if callOn(a, obj, nvdaBrailleRoleJS, &role) != nil || role == "" {
				continue
			}
			if out == nil {
				out = slices.Clone(ctx)
			}
			out[i].State.BrailleRoleDescription = role
		}
		return out
	}
	defer a.cdp.Send("Runtime.releaseObjectGroup", map[string]any{"objectGroup": nvdaBrailleGroup}) //nolint:errcheck // best-effort cleanup
	cp := *fe
	changed := false
	if ctx := read(fe.Context); ctx != nil {
		cp.Context, changed = ctx, true
	}
	if ad := fe.ActiveDescendant; ad != nil {
		if ctx := read(ad.Context); ctx != nil {
			d := *ad
			d.Context, cp.ActiveDescendant, changed = ctx, &d, true
		}
	}
	if !changed {
		return fe
	}
	return &cp
}

// nvdaBrailleLine shows buf's line l on NVDA's braille display, the browse
// mode caret (or the review cursor, reading for withReview) having moved
// to it. once leaves out a line the display already shows (say all
// moving on within it).
func nvdaBrailleLine(a *announcer, buf *vbuf, l int, once bool) {
	if buf == nil || l < 0 || l >= len(buf.lines) || !nvdaBrailleShows(a, a.nvda.braille.reviewing, false) {
		return
	}
	text := nvdaBrailleLineText(a, buf, l)
	nvdaBrailleMessageEnded(a)
	if once && text == a.nvda.braille.shown && !a.nvda.braille.msg {
		// Shown already; a message up still goes when a key came since.
		return
	}
	nvdaShowBraille(a, text)
}

// nvdaBrailleLineText is buf's line l as NVDA's braille display shows it
// (TextInfoRegion._addTextWithFields over the line): each field that
// starts on the line its text (preset.NVDABrailleFieldStart) before its
// content, "clk" before a clickable layout field outside another
// (reportClickable), a container ending on the line "… end"
// (preset.NVDABrailleFieldEnd), the text between, joined by spaces.
func nvdaBrailleLineText(a *announcer, buf *vbuf, l int) string {
	loc := localeOf(a)
	set := preset.NVDADefaults()
	if buf.settings != nil {
		set = *buf.settings
	}
	var out []string
	var stack []int
	inClickable := false
	field := func(n int, content string) string {
		return preset.NVDABrailleFieldStart(loc, buf.settings, buf.nodes[n].field, buf.nodes[n].cat, content)
	}
	end := func(n int) {
		out = append(out, preset.NVDABrailleFieldEnd(loc, buf.nodes[n].field, buf.nodes[n].cat))
	}
	clickable := func(n int) {
		if inClickable || !buf.nodes[n].field.Clickable {
			return
		}
		inClickable = true
		if set.ReportClickable && buf.nodes[n].cat == preset.BrowseLayout {
			out = append(out, preset.NVDABrailleClickable(loc))
		}
	}
	segs := buf.lines[l].segs
	for _, s := range segs {
		to := segStack(buf, s)
		k := 0
		for k < len(stack) && k < len(to) && stack[k] == to[k] {
			k++
		}
		for i := len(stack) - 1; i >= k; i-- {
			inClickable = false
			end(stack[i])
		}
		for _, n := range to[k:] {
			// A container that started on an earlier line isn't shown again
			// (its _startOfNode unset).
			if first, ok := buf.lineOf[n]; ok && first != l && buf.nodes[n].cat != preset.BrowseCell {
				continue
			}
			clickable(n)
			out = append(out, field(n, ""))
		}
		stack = to
		switch {
		case s.field:
			clickable(s.node)
			out = append(out, field(s.node, s.text), s.text)
		case s.text != "":
			inClickable = false
			out = append(out, s.text)
		}
	}
	// The containers whose end is on this line: the next line's text isn't
	// inside them.
	var next []int
	if l+1 < len(buf.lines) && len(buf.lines[l+1].segs) > 0 {
		next = segStack(buf, buf.lines[l+1].segs[0])
	}
	for i := len(stack) - 1; i >= 0; i-- {
		if !slices.Contains(next, stack[i]) {
			end(stack[i])
		}
	}
	var parts []string
	for _, p := range out {
		if p = strings.TrimSpace(p); p != "" {
			parts = append(parts, p)
		}
	}
	return strings.Join(parts, " ")
}

// nvdaBrailleNavigator shows fe, the object object navigation moved the
// navigator object to, on NVDA's braille display (braille tethered to
// review).
func nvdaBrailleNavigator(a *announcer, fe *preset.FocusedElement) {
	if !nvdaBrailleShows(a, true, false) {
		return
	}
	nvdaShowBraille(a, preset.NVDABrailleObject(localeOf(a), settingsOf(a), fe))
}

// nvdaBrailleLive shows a live region's text on NVDA's braille display, as
// a braille message (nvdaBrailleMessage: not with Show messages Disabled).
func nvdaBrailleLive(a *announcer, text string) {
	nvdaBrailleMessage(a, text)
}

// focusNodeOf is a's focus's node (0 for none): the field a key is pressed
// in, whose caret NVDA's braille display follows after it
// (nvdaBrailleCaret) as long as the key leaves the focus there.
func focusNodeOf(a *announcer) int {
	if a.last == nil {
		return 0
	}
	return a.last.NodeID
}
