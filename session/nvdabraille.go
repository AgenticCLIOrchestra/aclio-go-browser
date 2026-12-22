package session

import (
	"slices"
	"strings"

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
//   - Review (handleReviewMove): the line the review cursor moves to, and
//     the object object navigation moves the navigator to
//     (preset.NVDABrailleObject).
//   - Live regions: their text as a braille message
//     (nvdaControllerInternal_reportLiveRegion's braille.handler.message).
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
// object's text after it, shown the last text shown; reviewing is set
// while the review cursor stands in for the browse mode cursor
// (withReview), so what it reads is the review cursor's.
type nvdaBrailleState struct {
	ctx, obj, shown string
	reviewing       bool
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
// returns early in sleep mode too; live set: a live region), the braille mode following cursors, and the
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

// nvdaShowBraille adds text, what NVDA's braille display shows now, to
// what a said. Nothing for an empty text.
func nvdaShowBraille(a *announcer, text string) {
	text = strings.TrimSpace(text)
	if text == "" {
		return
	}
	a.nvda.braille.shown = text
	a.said = append(a.said, preset.Announcement{Text: text, NVDABraille: true})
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
		ctx = st.ctx
	}
	st.ctx, st.obj = ctx, obj
	nvdaShowBraille(a, ctx+" "+obj)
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
	if once && text == a.nvda.braille.shown {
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
// a braille message.
func nvdaBrailleLive(a *announcer, text string) {
	if !nvdaBrailleShows(a, false, true) {
		return
	}
	nvdaShowBraille(a, text)
}
