package session

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/nvdalocale"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
	"github.com/mxschmitt/playwright-go"
)

// The simulated NVDA's report commands (globalCommands), in any mode NVDA
// takes keys in: NVDA+Up arrow the current line, NVDA+Shift+Up arrow the
// selection, NVDA+Tab the focus, NVDA+T the window title, NVDA+K a link's
// destination, NVDA+F the formatting, NVDA+D an annotation's details and
// NVDA+C the clipboard. In browse mode they look at the browse mode cursor,
// otherwise at the focused element, as NVDA does (its tree interceptor
// unless it passes keys through). Each speaks even in on-demand speech mode
// (speakOnDemand). Pressing one again (see report's repeats) spells what it
// reported, with character descriptions, or shows it in a browseable
// message, as NVDA does.

type reportCommand int

const (
	reportNone reportCommand = iota
	reportLine
	reportSelection
	reportFocus
	reportTitle
	reportLink
	reportFormatting
	reportDetails
	reportClipboard
)

// reportCommandOf is the report command k is, in the desktop layout.
func reportCommandOf(k key) reportCommand {
	if !k.nvda || k.ctrl || k.alt || k.meta {
		return reportNone
	}
	if k.base == "ArrowUp" {
		if k.shift {
			return reportSelection
		}
		return reportLine
	}
	if k.shift {
		return reportNone
	}
	switch strings.ToLower(k.base) {
	case "tab":
		return reportFocus
	case "t":
		return reportTitle
	case "k":
		return reportLink
	case "f":
		return reportFormatting
	case "d":
		return reportDetails
	case "c":
		return reportClipboard
	}
	return reportNone
}

// reportGroup is the CDP object group the report commands' element references
// are held in.
const reportGroup = "aclio-report"

// report runs cmd, in browse mode or not, and returns what to report back.
//
// repeats counts the presses of the same key just before: pressed a second
// time, NVDA+ArrowUp, NVDA+Shift+ArrowUp, NVDA+Tab, NVDA+T and NVDA+C spell
// what they report, and a third time with character descriptions (NVDA+T
// copies the title instead, NVDA+Shift+ArrowUp shows the selection in a
// window).
func report(a *announcer, cmd reportCommand, browse bool, repeats int) (string, error) {
	defer a.cdp.Send("Runtime.releaseObjectGroup", map[string]any{"objectGroup": reportGroup}) //nolint:errcheck // best-effort cleanup
	var err error
	result := "NVDA reported this; nothing changed, and the key didn't reach the page."
	onDemand(a.nvda, func() {
		switch cmd {
		case reportLine:
			err = reportCurrentLine(a, browse, repeats)
		case reportSelection:
			var shown bool
			shown, err = reportCurrentSelection(a, browse, repeats)
			if shown {
				result = browseableResult("the selection")
			}
		case reportFocus:
			err = reportCurrentFocus(a, repeats)
		case reportTitle:
			err = reportTitleBar(a, repeats)
		case reportLink:
			var shown bool
			shown, err = reportLinkDestination(a, browse, repeats)
			if shown {
				result = browseableResult("the link's destination")
			}
		case reportFormatting:
			var shown bool
			shown, err = reportFormattingAtCaret(a, browse, repeats)
			result = formattingResult(shown, repeats)
		case reportDetails:
			err = reportDetailsSummary(a, browse)
		case reportClipboard:
			reportClipboardText(a, repeats)
		}
	})
	if err != nil {
		return "", err
	}
	return result, nil
}

// reportCurrentLine speaks the line at the caret (NVDA+Up arrow): in browse
// mode the browse mode cursor's line, as moving to it would read it (fields
// and containers included); otherwise the focused element's line: the line of
// a text field the caret is on, or the start of the element's text. An empty
// line is "blank". The cursor doesn't move. Pressed again it spells the line,
// a third time with character descriptions (spellTextInfo).
func reportCurrentLine(a *announcer, browse bool, repeats int) error {
	st := a.nvda
	if browse {
		buf, err := vbufFor(a)
		if err != nil {
			return err
		}
		if len(buf.lines) == 0 {
			sayNVDA(a, tr(a, "blank"))
			return nil
		}
		l := min(max(st.line, 0), len(buf.lines)-1)
		if repeats > 0 {
			spellRange(a, buf, l, 0, -1, repeats > 1) // in its languages (see spellrange.go)
			return nil
		}
		items, stack := speakSegsMarks(localeOf(a), buf, buf.lines[l].segs, nodesOf(buf, st.stack), preset.BrowseCaret, &st.cell, &st.format)
		if len(items) == 0 {
			items = []string{nvdalocale.T(localeOf(a), "", "blank")}
		}
		// Read by line: its indentation first (see indentation.go).
		items = append(indentationSpeech(a, buf.lines[l].indent, strings.TrimSpace(lineText(buf.lines[l])) == "", &st.browseIndent), items...)
		sayNVDA(a, items...)
		st.stack = backendIDs(buf, stack)
		return nil
	}
	// A rich text editor's line, read with its fields as moving by line
	// reads it (see richedit.go).
	if repeats == 0 && a.last != nil {
		if c := caretOf(a); c.OK && c.Rich {
			richObjectLine(a, a.last)
			return nil
		}
	}
	// A text field's line as laid out (see fieldLines), else the focus's
	// first line of text.
	var line string
	c := caretOf(a)
	if c.OK && !c.Rich {
		line = fieldLineText([]rune(c.Text), c.Wraps, c.Start)
	} else if err := callOnFocus(a, focusLineJS, &line); err != nil {
		return err
	}
	if repeats > 0 && c.OK && !c.Rich {
		// A field's line spelled in its language (see spellrange.go).
		sayNVDA(a, spellItemsIn(localeOf(a), fieldLocale(a, c), settingsOf(a), capPitch(a), line, repeats > 1)...)
		return nil
	}
	if repeats > 0 {
		saySpelling(a, line, repeats > 1)
		return nil
	}
	if strings.TrimSpace(line) == "" {
		line = "blank"
	}
	// A text field's line, read by line: its indentation first, its text
	// in its language.
	var indent []string
	items := []string{line}
	if c.OK && !c.Rich {
		text := []rune(c.Text)
		indent = lineIndentation(a, text, c.Wraps, c.Start)
		items = inFieldLang(c, line)
		// Under Chrome's spell checker's markers, each run read as moving
		// by line reads it (see fieldformat.go).
		lines := fieldLines(text, c.Wraps)
		l := lines[fieldLineAt(lines, min(max(c.Start, 0), len(text)))]
		if spell := fieldSpellRuns(a, c); runsIn(spell, l.start, l.end) {
			items = fieldMarkedText(a, c, text, spell, l.start, l.end)
		}
	}
	sayNVDA(a, append(indent, items...)...)
	return nil
}

// lineCut is the part of a line of n runes NVDA reads cut at rune offset
// off, as globalCommands' _readLineHelper and _reviewLineHelper cut it
// (_LinePart): from off to the line's end (END, toEnd), the character at
// off included (info.start = caret.start), or from the line's start up to
// off (START), that character left out (info.end = caret.end, the
// collapsed caret's).
func lineCut(toEnd bool, off, n int) (from, to int) {
	off = min(max(off, 0), n)
	if toEnd {
		return off, n
	}
	return 0, off
}

// sayLineCut says rune offsets from to to of line l of buf as NVDA's
// speakTextInfo does with unit LINE and reason CARET: the fields and
// containers entered from stack (moved on), the cut's indentation first
// when it differs from the last read (*indent: its leading white space,
// the line's own when it starts the line; see indentation.go), "blank"
// for no text.
func sayLineCut(a *announcer, buf *vbuf, l, from, to int, stack *[]int, cs *preset.NVDATableCellState, fc *formatCache, indent *string) {
	text := []rune(lineText(buf.lines[l]))
	cut := text[min(from, len(text)):min(max(to, from), len(text))]
	blank := strings.TrimSpace(string(cut)) == ""
	items := []string{tr(a, "blank")}
	if segs := lineSegsCut(buf, l, from, to, true); len(segs) > 0 {
		said, s := speakSegsMarks(localeOf(a), buf, segs, nodesOf(buf, *stack), preset.BrowseCaret, cs, fc)
		if len(said) > 0 {
			items = said
		}
		*stack = backendIDs(buf, s)
	}
	ws := buf.lines[l].indent
	if from > 0 {
		ws = leadingIndent(cut)
	}
	sayNVDA(a, append(indentationSpeech(a, ws, blank, indent), items...)...)
}

// reportLinePart reads the line at the caret cut at the caret
// (readLineStartToCaret, toEnd unset, and readCaretToLineEnd, set; NVDA
// 2027.2's _readLineHelper with _LinePart.START and END): in browse mode
// the browse mode cursor's line at its offset, as NVDA+Up arrow reads it;
// otherwise the focused text field's line at its caret (its active end,
// Chromium's caret offset), or a rich text editor's with its fields. The
// cursor doesn't move. Pressed again it spells the cut, a third time with
// character descriptions (spellTextInfo). An empty cut is "blank".
//
// Unlike NVDA+Up arrow, _getTIAtCaret has no fallback to POSITION_FIRST
// here, but none is needed in Chromium: an object without a text caret
// gives caret offset 0 (get_caretOffset's S_FALSE, IA2TextTextInfo's
// caret then 0), so the cut is at the start of the focus's first line,
// before it nothing ("blank"), after it the line.
func reportLinePart(a *announcer, browse, toEnd bool, repeats int) error {
	st := a.nvda
	if browse {
		buf, err := vbufFor(a)
		if err != nil {
			return err
		}
		if len(buf.lines) == 0 {
			sayNVDA(a, tr(a, "blank"))
			return nil
		}
		l := min(max(st.line, 0), len(buf.lines)-1)
		from, to := lineCut(toEnd, st.offset, utf8.RuneCountInString(lineText(buf.lines[l])))
		if repeats > 0 {
			spellRange(a, buf, l, from, to, repeats > 1) // in its languages (see spellrange.go)
			return nil
		}
		sayLineCut(a, buf, l, from, to, &st.stack, &st.cell, &st.format, &st.browseIndent)
		return nil
	}
	c := caretOf(a)
	if c.OK && c.Rich && a.last != nil {
		return richLinePart(a, toEnd, repeats)
	}
	if !c.OK {
		// Caret offset 0: the focus's first line from its start.
		var line string
		if toEnd {
			if err := callOnFocus(a, focusLineJS, &line); err != nil {
				return err
			}
		}
		if repeats > 0 {
			saySpelling(a, line, repeats > 1)
			return nil
		}
		if strings.TrimSpace(line) == "" {
			line = tr(a, "blank")
		}
		sayNVDA(a, line)
		return nil
	}
	// A text field's line as laid out (see fieldLines), cut at its caret.
	text := []rune(c.Text)
	caret := min(max(caretEnd(c), 0), len(text))
	lines := fieldLines(text, c.Wraps)
	ln := lines[fieldLineAt(lines, caret)]
	from, to := lineCut(toEnd, caret-ln.start, ln.end-ln.start)
	from, to = ln.start+from, ln.start+to
	cut := string(text[from:to])
	if repeats > 0 {
		// Spelled in the field's language (see spellrange.go).
		sayNVDA(a, spellItemsIn(localeOf(a), fieldLocale(a, c), settingsOf(a), capPitch(a), cut, repeats > 1)...)
		return nil
	}
	blank := strings.TrimSpace(cut) == ""
	items := []string{tr(a, "blank")}
	if !blank {
		// Its white space unspoken: the leading as its indentation.
		items = inFieldLang(c, strings.TrimSpace(cut))
		// Under Chrome's spell checker's markers, each run read as moving
		// by line reads it (see fieldformat.go).
		if spell := fieldSpellRuns(a, c); runsIn(spell, from, to) {
			items = fieldMarkedText(a, c, text, spell, from, to)
		}
	}
	indent := indentationSpeech(a, leadingIndent(text[from:to]), blank, &st.indent)
	sayNVDA(a, append(indent, items...)...)
	return nil
}

// richLinePart is reportLinePart in the focused rich text editor: its line
// at its caret cut there, read with its fields in the editor's speech
// state (see richLine), or spelled in its languages.
func richLinePart(a *announcer, toEnd bool, repeats int) error {
	st := a.nvda
	buf, err := buildVbuf(a.cdp, settingsOf(a), contentLangsOf(a), browserSpellOn(a), nvdaImages(a))
	if err != nil {
		return err
	}
	ed, ok := buf.byBackend[a.last.NodeID]
	if !ok {
		sayNVDA(a, tr(a, "blank"))
		return nil
	}
	l, off, ok := richCaretLine(a, buf, a.last.NodeID, ed)
	if !ok {
		sayNVDA(a, tr(a, "blank"))
		return nil
	}
	from, to := lineCut(toEnd, off, utf8.RuneCountInString(lineText(buf.lines[l])))
	if repeats > 0 {
		spellRange(a, buf, l, from, to, repeats > 1)
		return nil
	}
	e := &st.edit
	sayLineCut(a, buf, l, from, to, &e.stack, &e.cell, &e.format, &e.indent)
	return nil
}

// reportCurrentSelection speaks the selection (NVDA+Shift+Up arrow): browse
// mode's, or otherwise the focused text field's or the page's, "… selected"
// (the number of characters from MaxSelectionReportingLength, 512 by
// default, on), or "No selection". Pressed again
// it spells a short selection, a third time with character descriptions,
// and a fourth time shows it in a window (shown is then set: NVDA says
// nothing).
func reportCurrentSelection(a *announcer, browse bool, repeats int) (shown bool, err error) {
	var text []rune
	n := 0 // NVDA's characters in text (len(info.text) in script_reportCurrentSelection)
	if browse {
		if sel := a.nvda.sel; sel != nil {
			buf, err := vbufFor(a)
			if err != nil {
				return false, err
			}
			all, starts := flatText(buf)
			s, e := selectionBounds(*sel)
			s, e = min(s, len(all)), min(e, len(all))
			text = all[s:e]
			// The line breaks that are buffer text count (a <br>, a <pre>'s
			// or a field's line feeds); flatText's between blocks don't.
			n = flatLength(flatSeparators(buf, starts), s, e)
		}
	} else {
		var s string
		if err := callOnFocus(a, focusSelectionJS, &s); err != nil {
			return false, err
		}
		text = []rune(s)
		// A field's text: every character, its line feeds included.
		n = len(text)
	}
	// Spelled or shown, browse mode's text is without the flat text's line
	// feeds, as before.
	spoken := string(text)
	if browse {
		spoken = strings.ReplaceAll(spoken, "\n", "")
	}
	switch {
	case len(text) == 0:
		messageNVDA(a, tr(a, "No selection"))
	case repeats == 3:
		openBrowseable(a, tr(a, "NVDA Message"), spoken) // ui.browseableMessage's default title
		return true, nil
	case repeats > 0 && n < maxSelectionLength(settingsOf(a)):
		saySpelling(a, spoken, repeats > 1)
	default:
		sayNVDA(a, selectionMessageN(localeOf(a), settingsOf(a), "%s selected", text, n))
	}
	return false, nil
}

// selectedMessage is NVDA's "… selected" for text (see selectionMessage).
func selectedMessage(loc *nvdalocale.Locale, set *preset.NVDASettings, text []rune) string {
	return selectionMessage(loc, set, "%s selected", text)
}

// reportCurrentFocus speaks the focused element (NVDA+Tab) alone, its role
// always (preset.NVDAReportFocus); with nothing focused, the document.
// Pressed again it spells the element's name, a third time with character
// descriptions.
func reportCurrentFocus(a *announcer, repeats int) error {
	name := ""
	var obj *preset.FocusedElement // what NVDA speaks, with its off screen state
	fe := a.last
	if fe != nil {
		// Read as it is now (its value, its caret), not as focus found it.
		focusID := ""
		// NVDA's focus on a menu a menuStart gave it (menustart.go) is that
		// menu, which hasn't Chromium's focus.
		held := menuHeld(a)
		read := focusObject
		if held {
			read = func(a *announcer) (string, error) { return resolveBackend(a.cdp, fe.NodeID, reportGroup) }
		}
		if id, err := read(a); err == nil && id != "" {
			focusID = id
			if now, err := focusedOf(a.cdp, id); err == nil && now != nil {
				now.NodeID, now.LastTreeLevel, now.TrackTreeLevel = fe.NodeID, fe.LastTreeLevel, fe.TrackTreeLevel
				if now.Context == nil {
					now.Context = fe.Context
				}
				fe = now
			}
		}
		q := *nvdaImageFocused(a, fe) // a copy: a.last stays as it was; as Chrome gives NVDA its unlabeled images (voimage.go)
		q.Unfocused, q.Offscreen = held, focusOffscreen(a, fe, focusID)
		if q.Name != nil {
			name = *q.Name // spelt as it is
			// Chromium's name as read now may end with the white space
			// between the element's pieces of text ("Notifications " for a
			// switch's label and hidden on / off text); NVDA's speech strips
			// each item it speaks (speech.py processText), as focus speech
			// has it.
			n := strings.TrimSpace(*q.Name)
			q.Name = &n
		}
		obj = &q
	} else {
		// Nothing focused: Chromium's focus is the document (its root web
		// area, named by the title).
		var title string
		if err := evalValue(a, `document.title`, &title); err != nil {
			return err
		}
		name = strings.TrimSpace(title)
		role := "document"
		obj = &preset.FocusedElement{Role: &role, Name: &name}
	}
	if repeats > 0 {
		saySpelling(a, name, repeats > 1)
		return nil
	}
	mathFocus(a, obj) // math ends with MathCAT's speech (getObjectSpeech)
	sayNVDA(a, preset.NVDAReportFocus(localeOf(a), settingsOf(a), obj)...)
	if a.nvda != nil {
		a.nvda.cell = preset.NVDAReportFocusCell(obj, a.nvda.cell)
	}
	// A rich text editor's line at its caret, with its fields.
	if fe != nil && fe.Caret != nil && fe.Caret.Rich && fe.Caret.Selected == "" && fe.Value != nil && strings.TrimSpace(*fe.Value) != "" {
		richObjectLine(a, fe)
	}
	// The document itself in focus mode: its text (doctext.go). In browse
	// mode, the root of a browse mode document not passing keys through
	// reports none.
	if fe == nil && a.nvda != nil && modeOf(a.nvda) == action.NVDAModeFocus {
		sayDocText(a, nil)
	}
	return nil
}

// focusOffscreen reports whether the object NVDA+Tab speaks for fe, whose
// element has object id focusID, is off screen to Chromium: its active
// descendant when it has one (offscreenJS).
func focusOffscreen(a *announcer, fe *preset.FocusedElement, focusID string) bool {
	id := focusID
	if ad := fe.ActiveDescendant; ad != nil && !ad.Missing && !ad.Ignored && ad.NodeID != 0 {
		var err error
		if id, err = resolveBackend(a.cdp, ad.NodeID, reportGroup); err != nil {
			return false
		}
	}
	var off bool
	if id == "" || callOn(a, id, offscreenJS, &off) != nil {
		return false
	}
	return off
}

// offscreenJS reports whether this node (an element, or a text node's
// text) is off screen as Chromium works it out (AXTree's
// RelativeToTreeBounds, which sets STATE_SYSTEM_OFFSCREEN): its box, or
// with no size its children's, lies wholly outside the viewport or a box
// that clips it (an overflow other than visible, up to a fixed position
// element), or it has no size at all. A box with no height (or no width)
// that doesn't lie beyond the edge on that axis isn't (its intersection is
// empty, but so is the box clamped to the clip's nearest edge, a pixel
// across on an axis it lies beyond, which Chromium wants non-empty). The
// document is never off screen.
const offscreenJS = `function () {
  const el = this.nodeType === 1 ? this : this.parentElement;
  if (this.nodeType === 9 || !el || el === document.documentElement || el === document.body) return false;
  let box;
  if (this.nodeType === 3) {
    const range = document.createRange();
    range.selectNodeContents(this);
    box = range.getBoundingClientRect();
  } else {
    box = el.getBoundingClientRect();
  }
  let { left, top, right, bottom } = box;
  if (!box.width && !box.height && this.nodeType === 1) {
    let first = true;
    for (const c of el.children) {
      const b = c.getBoundingClientRect();
      if (!b.width || !b.height) continue;
      if (first) { ({ left, top, right, bottom } = b); first = false; continue; }
      left = Math.min(left, b.left); top = Math.min(top, b.top);
      right = Math.max(right, b.right); bottom = Math.max(bottom, b.bottom);
    }
  }
  if (right - left <= 0 && bottom - top <= 0) return true;
  const outside = (c) => {
    if (Math.min(right, c.right) - Math.max(left, c.left) > 0 && Math.min(bottom, c.bottom) - Math.max(top, c.top) > 0) return false;
    const beyondX = left >= c.right || right <= c.left, beyondY = top >= c.bottom || bottom <= c.top;
    return (beyondX || right - left > 0) && (beyondY || bottom - top > 0);
  };
  const view = document.documentElement;
  if (outside({ left: 0, top: 0, right: view.clientWidth || innerWidth, bottom: view.clientHeight || innerHeight })) return true;
  for (let n = el; n && getComputedStyle(n).position !== 'fixed'; ) {
    n = n.parentElement;
    if (!n || n === document.body || n === view) break;
    const s = getComputedStyle(n);
    if (s.overflowX === 'visible' && s.overflowY === 'visible') continue;
    const r = n.getBoundingClientRect();
    const x = r.left + n.clientLeft, y = r.top + n.clientTop;
    if (outside({ left: x, top: y, right: x + n.clientWidth, bottom: y + n.clientHeight })) return true;
  }
  return false;
}`

// reportTitleBar speaks the window's title (NVDA+T): Chrome's, the page's
// title followed by " - Google Chrome", or its address when it has none.
// Pressed again it spells it, and a third time copies it to the clipboard.
func reportTitleBar(a *announcer, repeats int) error {
	var title string
	if err := evalValue(a, windowTitleJS, &title); err != nil {
		return err
	}
	title += " - Google Chrome"
	switch repeats {
	case 0:
		sayNVDA(a, title)
	case 1:
		saySpelling(a, title, false)
	default:
		return copyText(a, title)
	}
	return nil
}

// reportLinkDestination speaks the destination of the link at the caret
// (NVDA+K), "Link has no apparent destination" for a link without one, or
// "Not a link.".
func reportLinkDestination(a *announcer, browse bool, repeats int) (shown bool, err error) {
	var link *string
	if err := callOnCaret(a, browse, linkJS, &link); err != nil {
		return false, err
	}
	switch {
	case link == nil:
		messageNVDA(a, tr(a, "Not a link."))
	case *link == "":
		messageNVDA(a, tr(a, "Link has no apparent destination"))
	case repeats == 0:
		sayNVDA(a, *link)
	case repeats == 1:
		// Pressed twice: a window titled with the link's text ("Graphic"
		// for a link with none).
		var text string
		if err := callOnCaret(a, browse, linkTextJS, &text); err != nil {
			return false, err
		}
		if text == "" {
			text = tr(a, "Graphic")
		}
		openBrowseable(a, nvdalocale.TNamed(localeOf(a), "", "Destination of: {name}", map[string]string{"name": text}), *link)
		return true, nil
	}
	return false, nil
}

// reportFormattingAtCaret speaks the formatting of the text at the caret
// (NVDA+F, reportOrShowFormattingAtCaret), as one message
// (preset.NVDAFormatting), or "No formatting information". Pressed a
// second time, NVDA shows it in a browseable message instead and reports
// shown, speaking nothing ("No formatting information" is spoken either
// way); a third time, it does nothing.
func reportFormattingAtCaret(a *announcer, browse bool, repeats int) (shown bool, err error) {
	if repeats > 1 {
		return false, nil
	}
	// Chrome's spell checker's marker there, read first: it releases the
	// report group the caret's object is held in.
	spelling := caretSpelling(a, browse)
	id, err := caretObject(a, browse)
	if err != nil {
		return false, err
	}
	// Paragraph indentation only from focused text, not the virtual buffer.
	return reportOrShowFormatting(a, id, repeats, !browse, spelling)
}

// reportOrShowFormatting is NVDA's _reportFormattingHelper for the text
// node or element with object id: the first press speaks the formatting,
// the second shows it in a browseable message ("Formatting") and reports
// shown. "No formatting information" is spoken either way.
func reportOrShowFormatting(a *announcer, id string, repeats int, paraIndent, spelling bool) (shown bool, err error) {
	if repeats == 0 {
		return false, sayFormatting(a, id, paraIndent, spelling)
	}
	f, err := formatAt(a, id, paraIndent, spelling)
	if err != nil || f == nil {
		if err == nil {
			messageNVDA(a, tr(a, "No formatting information"))
		}
		return false, err
	}
	openBrowseable(a, tr(a, "Formatting"), strings.Join(preset.NVDAFormattingItems(localeOf(a), *f), "\n"))
	return true, nil
}

// formattingResult is what a formatting report returns: shown in a
// browseable message, nothing more (a third press), or reported.
func formattingResult(shown bool, repeats int) string {
	switch {
	case shown:
		return browseableResult("the formatting")
	case repeats > 1:
		return "NVDA did nothing more; the key didn't reach the page."
	}
	return "NVDA reported this; nothing changed, and the key didn't reach the page."
}

// sayFormatting says the formatting of the text node or element with object
// id (preset.NVDAFormatting), or "No formatting information".
func sayFormatting(a *announcer, id string, paraIndent, spelling bool) error {
	f, err := formatAt(a, id, paraIndent, spelling)
	if err != nil {
		return err
	}
	if f == nil {
		messageNVDA(a, tr(a, "No formatting information"))
		return nil
	}
	sayNVDA(a, preset.NVDAFormatting(localeOf(a), *f))
	return nil
}

// formatAt is the formatting of the text node or element with object id
// (formatJS), with the font Chrome rendered its text in (platformFont),
// which is what Chromium gives NVDA: Blink's primary font, the first family
// of the font list the machine has. spelling is set when Chrome's own spell
// checker has a marker there (caretSpelling), which formatJS can't see.
func formatAt(a *announcer, id string, paraIndent, spelling bool) (*preset.TextFormat, error) {
	var f *preset.TextFormat
	if err := callOn(a, id, formatJS, &f); err != nil || f == nil {
		return nil, err
	}
	if !paraIndent { // the virtual buffer has no paragraph indentation
		f.FirstLineIndentMM = 0
	}
	if spelling {
		// With a grammar error there too, Chromium's "spelling,grammar",
		// which NVDA reads as neither.
		f.SpellingError, f.Marked = true, false
	}
	if family := platformFont(a, id); family != "" {
		f.FontFamily = family
	}
	return f, nil
}

// platformFont is the font Chrome rendered the text of the element with
// object id (a text node's parent) in, from its font lookup
// (CSS.getPlatformFontsForNode: the font most of the glyphs were drawn in),
// or "" when Chrome gives none.
func platformFont(a *announcer, id string) string {
	var el struct {
		Result struct {
			ObjectID string `json:"objectId"`
		} `json:"result"`
	}
	if cdpSend(a.cdp, "Runtime.callFunctionOn", map[string]any{
		"objectId": id, "objectGroup": reportGroup,
		"functionDeclaration": `function () { return this.nodeType === 1 ? this : this.parentElement; }`,
	}, &el) != nil || el.Result.ObjectID == "" {
		return ""
	}
	var out map[string]any
	if cdpSend(a.cdp, "DOM.enable", map[string]any{}, &out) != nil || cdpSend(a.cdp, "CSS.enable", map[string]any{}, &out) != nil {
		return ""
	}
	var doc map[string]any
	_ = cdpSend(a.cdp, "DOM.getDocument", map[string]any{"depth": 0}, &doc)
	var node struct {
		NodeID int `json:"nodeId"`
	}
	if cdpSend(a.cdp, "DOM.requestNode", map[string]any{"objectId": el.Result.ObjectID}, &node) != nil || node.NodeID == 0 {
		return ""
	}
	var fonts struct {
		Fonts []struct {
			FamilyName string `json:"familyName"`
			GlyphCount int    `json:"glyphCount"`
		} `json:"fonts"`
	}
	if cdpSend(a.cdp, "CSS.getPlatformFontsForNode", map[string]any{"nodeId": node.NodeID}, &fonts) != nil {
		return ""
	}
	best, most := "", -1
	for _, f := range fonts.Fonts {
		if f.GlyphCount > most && f.FamilyName != "" {
			best, most = f.FamilyName, f.GlyphCount
		}
	}
	return best
}

// reportDetailsSummary speaks the summary of the details (aria-details) of
// the element at the caret, else of the focused element (NVDA+D): the text of
// its first target, or "No additional details".
//
// Pressed again with the same element at the caret (NVDA's _annotationNav,
// whatever came between), it reports the next target, after the last the
// first again. A target's summary is NVDA's (summarizeInProcess, its
// getTextFromIAccessible over Chrome's tree, see summarizeAX).
func reportDetailsSummary(a *announcer, browse bool) error {
	id, err := caretObject(a, browse)
	if err != nil {
		return err
	}
	// In focus mode, the object at the caret's character comes first, the
	// focused element after it (_getNvdaObjWithAnnotationUnderCaret:
	// api.getCaretPosition() expanded to a character, its
	// NVDAObjectAtStart): in a rich text editor, the <mark> or <span> with
	// aria-details the caret is on.
	var origin int
	var targets []int
	if !browse {
		origin, targets = detailsOf(a, editableCaretObject(a, id))
	}
	if len(targets) == 0 {
		origin, targets = detailsOf(a, id)
	}
	if len(targets) == 0 && browse {
		if id, err = focusObject(a); err != nil {
			return err
		}
		origin, targets = detailsOf(a, id)
	}
	st := a.nvda
	if len(targets) == 0 {
		messageNVDA(a, tr(a, "No additional details"))
		return nil
	}
	next := 0
	if st.detailsOrigin == origin && st.detailsIndex >= 0 {
		next = (st.detailsIndex + 1) % len(targets)
	}
	st.detailsOrigin, st.detailsIndex = origin, next
	budget := 500
	if summary := summarizeAX(a.cdp, targets[next], &budget); summary != "" {
		sayNVDA(a, summary)
	}
	return nil
}

// detailsOf is the element at object id (a text node's parent) and its
// aria-details targets, by backendDOMNodeId, in Chromium's order (its
// details relation, which only names targets that exist).
func detailsOf(a *announcer, id string) (int, []int) {
	var el struct {
		Result struct {
			ObjectID string `json:"objectId"`
		} `json:"result"`
	}
	if id == "" || cdpSend(a.cdp, "Runtime.callFunctionOn", map[string]any{
		"objectId": id, "objectGroup": reportGroup,
		"functionDeclaration": `function () { return this.nodeType === 1 ? this : this.parentElement; }`,
	}, &el) != nil || el.Result.ObjectID == "" {
		return 0, nil
	}
	var tree struct {
		Nodes []cdpAXNode `json:"nodes"`
	}
	if cdpSend(a.cdp, "Accessibility.getPartialAXTree", map[string]any{"objectId": el.Result.ObjectID, "fetchRelatives": false}, &tree) != nil || len(tree.Nodes) == 0 {
		return 0, nil
	}
	var ax axInfo
	axRelations(tree.Nodes[0], &ax)
	return tree.Nodes[0].BackendNodeID, ax.DetailsIDs
}

// summarizeAX is NVDA's text of the object with backendDOMNodeId id
// (nvdaHelper's getTextFromIAccessible, recursing): its text, each object in
// it replaced by that object's text and a space (an aria-live="off" one left
// out), and an object with no text of its own by its name and description.
// budget caps the nodes read.
func summarizeAX(s playwright.CDPSession, id int, budget *int) string {
	var b strings.Builder
	summarizeInto(s, id, budget, &b)
	return strings.Join(strings.Fields(b.String()), " ")
}

// attributeOf is the (trimmed, lower-cased) value of attribute name on the
// element with backendNodeId id, "" without it.
func attributeOf(s playwright.CDPSession, id int, name string) string {
	var desc struct {
		Node struct {
			Attributes []string `json:"attributes"`
		} `json:"node"`
	}
	if id == 0 || cdpSend(s, "DOM.describeNode", map[string]any{"backendNodeId": id}, &desc) != nil {
		return ""
	}
	for i := 0; i+1 < len(desc.Node.Attributes); i += 2 {
		if desc.Node.Attributes[i] == name {
			return strings.ToLower(strings.TrimSpace(desc.Node.Attributes[i+1]))
		}
	}
	return ""
}

func summarizeInto(s playwright.CDPSession, id int, budget *int, b *strings.Builder) bool {
	var self struct {
		Nodes []cdpAXNode `json:"nodes"`
	}
	if cdpSend(s, "Accessibility.getPartialAXTree", map[string]any{"backendNodeId": id, "fetchRelatives": false}, &self) != nil || len(self.Nodes) == 0 {
		return false
	}
	node := self.Nodes[0]
	got := false
	if v := axFromNode(node).Value; v != nil && strings.TrimSpace(*v) != "" && (axFromNode(node).State.Editable || len(node.ChildIDs) == 0) {
		b.WriteString(*v) // a field's text is its value
		got = true
	} else {
		for _, c := range axChildren(s, id, budget) {
			internal := ""
			if c.Role != nil && c.Role.Type == "internalRole" {
				internal = c.Role.Value
			}
			switch internal {
			case "StaticText", "LineBreak", "ListMarker":
				if c.Name != nil {
					b.WriteString(c.Name.Value)
					got = got || strings.TrimSpace(c.Name.Value) != ""
				}
				continue
			case "InlineTextBox":
				continue
			}
			// Chromium gives NVDA live:off for an aria-live="off" element
			// (Blink's LiveRegionStatus), which CDP leaves out: read it off
			// the element.
			if attributeOf(s, c.BackendNodeID, "aria-live") == "off" {
				continue
			}
			got = summarizeInto(s, c.BackendNodeID, budget, b) || got
		}
	}
	b.WriteString(" ")
	if !got {
		// appendNameDescription: its name and description.
		ax := axFromNode(node)
		if ax.Name != nil && strings.TrimSpace(*ax.Name) != "" {
			b.WriteString(*ax.Name + " ")
			got = true
		}
		if ax.Description != nil && strings.TrimSpace(*ax.Description) != "" {
			b.WriteString(*ax.Description)
			got = true
		}
	}
	return got
}

// reportClipboardText speaks the text on the clipboard (NVDA+C): what NVDA or
// the page copied last (see announcerJS), "There is no text on the
// clipboard", or from 1024 characters on, how many.
func reportClipboardText(a *announcer, repeats int) {
	text := a.nvda.clipboard
	switch n := utf8.RuneCountInString(text); {
	case strings.TrimSpace(text) == "":
		messageNVDA(a, tr(a, "There is no text on the clipboard"))
	case n >= 1024:
		messageNVDA(a, nvdalocale.TN(localeOf(a), "", "The clipboard contains a large amount of text. It is %s character long",
			"The clipboard contains a large amount of text. It is %s characters long", n, strconv.Itoa(n)))
	case repeats > 0: // spelled, a third time with character descriptions
		saySpelling(a, text, repeats > 1)
	default:
		sayNVDA(a, text)
	}
}

// evalValue evaluates expr in the active tab's page into out.
func evalValue(a *announcer, expr string, out any) error {
	var res struct {
		Result struct {
			Value json.RawMessage `json:"value"`
		} `json:"result"`
	}
	if err := cdpSend(a.cdp, "Runtime.evaluate", map[string]any{"expression": expr, "returnByValue": true}, &res); err != nil {
		return err
	}
	return unmarshalValue(res.Result.Value, out)
}

// callOnFocus calls fn on the focused element (see focusObject: inside the
// iframe that has focus and the shadow roots it hosts) into out; with
// nothing focused, on the top document's body.
func callOnFocus(a *announcer, fn string, out any) error {
	id, err := focusObject(a)
	if err != nil {
		return err
	}
	return callOn(a, id, fn, out)
}

// focusObject is the CDP object id of the focused element, inside the iframe
// that has focus if one does and inside the page's own shadow roots (open
// and closed, a web component's) the element hosts; with nothing focused,
// the top document's body. In a shadow root document.activeElement is the
// host, but focus is on the inner element (Chromium's FocusedElement, the
// focus it exposes to screen readers), so that is the element read.
func focusObject(a *announcer) (string, error) {
	id, _, _, err := deepFocus(a.cdp, reportGroup)
	if err != nil {
		return "", err
	}
	if id != "" {
		return componentInner(a.cdp, id, reportGroup), nil
	}
	var res struct {
		Result struct {
			ObjectID string `json:"objectId"`
		} `json:"result"`
	}
	if err := cdpSend(a.cdp, "Runtime.evaluate", map[string]any{
		"expression":  `document.body || document.documentElement`,
		"objectGroup": reportGroup,
	}, &res); err != nil {
		return "", err
	}
	return res.Result.ObjectID, nil
}

// callOnCaret calls fn on the node at the caret into out: in browse mode the
// node under the browse mode cursor, otherwise (or with an empty buffer) the
// focused element.
func callOnCaret(a *announcer, browse bool, fn string, out any) error {
	id, err := caretObject(a, browse)
	if err != nil {
		return err
	}
	return callOn(a, id, fn, out)
}

// caretObject is the CDP object id of the node at the caret: in browse mode
// the node under the browse mode cursor, otherwise (or with an empty buffer)
// the focused element (see focusObject).
func caretObject(a *announcer, browse bool) (string, error) {
	if browse {
		buf, err := vbufFor(a)
		if err != nil {
			return "", err
		}
		if len(buf.lines) > 0 {
			if s, ok := segAt(buf, a.nvda.line, a.nvda.offset); ok {
				n := s.node
				for n >= 0 && buf.nodes[n].ax.BackendNodeID == 0 {
					n = buf.nodes[n].parent
				}
				if n >= 0 {
					return resolveBackend(a.cdp, buf.nodes[n].ax.BackendNodeID, reportGroup)
				}
			}
		}
	}
	return focusObject(a)
}

// callOn calls fn with the object id as this into out.
func callOn(a *announcer, id, fn string, out any) error {
	if id == "" {
		return nil
	}
	var res struct {
		Result struct {
			Value json.RawMessage `json:"value"`
		} `json:"result"`
		ExceptionDetails any `json:"exceptionDetails"`
	}
	if err := cdpSend(a.cdp, "Runtime.callFunctionOn", map[string]any{
		"objectId": id, "functionDeclaration": fn, "returnByValue": true,
	}, &res); err != nil {
		return err
	}
	if res.ExceptionDetails != nil {
		return fmt.Errorf("session: report: %v", res.ExceptionDetails)
	}
	return unmarshalValue(res.Result.Value, out)
}

func unmarshalValue(v json.RawMessage, out any) error {
	if len(v) == 0 {
		return nil
	}
	return json.Unmarshal(v, out)
}

// The page side of the report commands. A password field's characters are
// bullets, as Chromium exposes them.
const (
	// focusLineJS is the line at the caret of this, the focused element: a
	// text field's line, or the first line of its text.
	focusLineJS = `function () {
  const el = this;
  const field = el instanceof HTMLTextAreaElement || (el instanceof HTMLInputElement && !['checkbox', 'radio', 'button', 'submit', 'reset', 'image', 'file', 'range', 'color', 'hidden'].includes(el.type));
  if (field) {
    const value = el.type === 'password' ? '•'.repeat(el.value.length) : el.value;
    let caret = value.length;
    try { if (typeof el.selectionStart === 'number') caret = el.selectionStart; } catch (e) {}
    const start = value.lastIndexOf('\n', caret - 1) + 1;
    const end = value.indexOf('\n', caret);
    return value.slice(start, end < 0 ? value.length : end);
  }
  let node = el;
  if (el.isContentEditable) {
    const sel = getSelection();
    if (sel && sel.focusNode && el.contains(sel.focusNode)) {
      node = sel.focusNode.nodeType === 1 ? sel.focusNode : sel.focusNode.parentElement;
      for (let p = node; p && p !== el; p = p.parentElement) {
        if (!getComputedStyle(p).display.startsWith('inline')) { node = p; break; }
      }
    }
  }
  const text = (node.innerText || node.textContent || '').split('\n').map((s) => s.trim()).find((s) => s) || '';
  return text;
}`

	// focusSelectionJS is the selected text: in this, the focused text
	// field, or the page's.
	focusSelectionJS = `function () {
  const el = this;
  if (el instanceof HTMLTextAreaElement || el instanceof HTMLInputElement) {
    try {
      if (typeof el.selectionStart === 'number' && el.selectionEnd > el.selectionStart) {
        const text = el.value.slice(el.selectionStart, el.selectionEnd);
        return el.type === 'password' ? '•'.repeat(text.length) : text;
      }
    } catch (e) {}
  }
  const sel = getSelection();
  return sel ? sel.toString() : '';
}`

	// windowTitleJS is the title Chrome gives the window, without its own
	// name: the page's title, else its address without the scheme.
	windowTitleJS = `(() => {
  const t = document.title.replace(/\s+/g, ' ').trim();
  if (t) return t;
  if (location.protocol === 'http:' || location.protocol === 'https:') {
    return location.host + (location.pathname === '/' ? '' : location.pathname) + location.search;
  }
  return location.href;
})()`

	// linkJS is the destination of the link this is in (an element or text
	// node): its address, "" for a link without one, null for no link.
	// linkTextJS is the text of the link this is in, "" for a link with
	// none (a graphic).
	linkTextJS = `function () {
  const el = this.nodeType === 1 ? this : this.parentElement;
  const link = el && el.closest('a[href], area[href], [role~="link"]');
  return link ? (link.innerText || '').replace(/\s+/g, ' ').trim() : '';
}`

	linkJS = `function () {
  const el = this.nodeType === 1 ? this : this.parentElement;
  const link = el && el.closest('a[href], area[href], [role~="link"]');
  if (!link) return null;
  if (typeof link.href === 'string') return link.href;
  if (link.href && typeof link.href.baseVal === 'string') return new URL(link.href.baseVal, document.baseURI).href;
  return '';
}`

	// formatJS is the formatting of the text this is in, as Chromium gives
	// it to NVDA: the font (the first family a Windows Chrome would use:
	// a web font the page loaded, a font Windows ships, else the generic
	// family's default), its size in points, the text color on the
	// background (ancestors' blended down to the white canvas), bold (weight
	// from 600, Blink's threshold), italic, underline and line-through (also
	// from ancestors), superscript / subscript, and the paragraph's
	// alignment.
	formatJS = `function () {
  const el = this.nodeType === 1 ? this : this.parentElement;
  if (!el) return null;
  const cs = getComputedStyle(el);
  const rgba = (s) => {
    const m = /rgba?\(([^)]*)\)/.exec(s || '');
    if (!m) return null;
    const p = m[1].split(/[\s,\/]+/).filter(Boolean).map(parseFloat);
    return { r: p[0], g: p[1], b: p[2], a: p.length > 3 ? p[3] : 1 };
  };
  const layers = [];
  for (let e = el; e; e = e.parentElement) {
    const c = rgba(getComputedStyle(e).backgroundColor);
    if (c && c.a > 0) { layers.push(c); if (c.a >= 1) break; }
  }
  let bg = { r: 255, g: 255, b: 255 };
  for (let i = layers.length - 1; i >= 0; i--) {
    const c = layers[i];
    bg = { r: c.r * c.a + bg.r * (1 - c.a), g: c.g * c.a + bg.g * (1 - c.a), b: c.b * c.a + bg.b * (1 - c.a) };
  }
  const color = rgba(cs.color) || { r: 0, g: 0, b: 0 };
  const rgb = (c) => ({ R: Math.round(c.r), G: Math.round(c.g), B: Math.round(c.b) });
  const generic = { serif: 'Times New Roman', 'sans-serif': 'Arial', monospace: 'Consolas', cursive: 'Comic Sans MS',
    fantasy: 'Impact', 'system-ui': 'Segoe UI', 'ui-serif': 'Times New Roman', 'ui-sans-serif': 'Arial', 'ui-monospace': 'Consolas',
    emoji: 'Segoe UI Emoji', math: 'Cambria Math' };
  const windows = ['Arial', 'Arial Black', 'Bahnschrift', 'Calibri', 'Cambria', 'Cambria Math', 'Candara', 'Cascadia Code',
    'Cascadia Mono', 'Comic Sans MS', 'Consolas', 'Constantia', 'Corbel', 'Courier New', 'Ebrima', 'Franklin Gothic Medium',
    'Gabriola', 'Gadugi', 'Georgia', 'Impact', 'Ink Free', 'Javanese Text', 'Leelawadee UI', 'Lucida Console',
    'Lucida Sans Unicode', 'Malgun Gothic', 'Microsoft Himalaya', 'Microsoft JhengHei', 'Microsoft New Tai Lue',
    'Microsoft PhagsPa', 'Microsoft Sans Serif', 'Microsoft Tai Le', 'Microsoft YaHei', 'Microsoft Yi Baiti', 'MingLiU-ExtB',
    'Mongolian Baiti', 'MS Gothic', 'MV Boli', 'Myanmar Text', 'Nirmala UI', 'Palatino Linotype', 'Segoe MDL2 Assets',
    'Segoe Print', 'Segoe Script', 'Segoe UI', 'Segoe UI Emoji', 'Segoe UI Historic', 'Segoe UI Symbol', 'SimSun', 'Sitka',
    'Sylfaen', 'Symbol', 'Tahoma', 'Times New Roman', 'Trebuchet MS', 'Verdana', 'Webdings', 'Wingdings', 'Yu Gothic'];
  const loaded = new Set();
  try { document.fonts.forEach((f) => { if (f.status === 'loaded') loaded.add(f.family.replace(/^["']|["']$/g, '').toLowerCase()); }); } catch (e) {}
  let family = 'Times New Roman';
  for (const raw of cs.fontFamily.split(',')) {
    const name = raw.trim().replace(/^["']|["']$/g, '');
    const lower = name.toLowerCase();
    if (generic[lower]) { family = generic[lower]; break; }
    if (loaded.has(lower)) { family = name; break; }
    const win = windows.find((w) => w.toLowerCase() === lower);
    if (win) { family = win; break; }
  }
  let underline = false, strike = false;
  for (let e = el; e; e = e.parentElement) {
    const s = getComputedStyle(e);
    const line = s.textDecorationLine || '';
    if (line.includes('underline')) underline = true;
    if (line.includes('line-through')) strike = true;
    if (e !== el && (s.display.startsWith('inline-') || s.float !== 'none' || s.position === 'absolute' || s.position === 'fixed')) break;
  }
  let position = '';
  let block = el;
  for (let e = el; e; e = e.parentElement) {
    const s = getComputedStyle(e);
    if (!position && (s.verticalAlign === 'super' || s.verticalAlign === 'sub')) position = s.verticalAlign;
    block = e;
    if (s.display !== 'inline' && s.display !== 'contents') break;
  }
  // Blink's GetTextAlign: start is left and end right whatever the
  // direction; only match-parent follows it.
  const bs = getComputedStyle(block);
  const align = { start: 'left', end: 'right', left: 'left', right: 'right', center: 'center', justify: 'justify',
    '-webkit-left': 'left', '-webkit-right': 'right', '-webkit-center': 'center',
    'match-parent': bs.direction === 'rtl' ? 'right' : 'left' }[bs.textAlign] || '';
  // Text markers, as Chromium gives them to NVDA: the page's highlights
  // (the CSS Custom Highlight API) over this text, of type spelling-error,
  // grammar-error or another ("mark"). Chrome's own spell checker's
  // markers aren't visible to the page: formatAt adds them (spellcheck.go).
  let marked = false, spelling = false, grammar = false;
  try {
    const node = this.nodeType === 3 ? this : el;
    for (const h of CSS.highlights.values()) {
      if (![...h].some((r) => r.intersectsNode(node))) continue;
      if (h.type === 'spelling-error') spelling = true;
      else if (h.type === 'grammar-error') grammar = true;
      else marked = true;
    }
  } catch (e) {}
  if (spelling || grammar) marked = false;
  // The paragraph's text-indent (inherited), in millimetres to two places,
  // as Chromium's text-indent object attribute has it; a fixed length only.
  const indentPx = /px$/.test(cs.textIndent) ? parseFloat(cs.textIndent) : 0;
  return {
    FirstLineIndentMM: Math.round(indentPx / (96 / 25.4) * 100) / 100,
    FontFamily: family,
    FontSizePt: parseFloat(cs.fontSize) * 0.75,
    Color: rgb(color),
    Background: rgb(bg),
    Bold: parseInt(cs.fontWeight, 10) >= 600,
    FontSizePx: parseFloat(cs.fontSize),
    BoldExact: parseInt(cs.fontWeight, 10) === 700,
    Italic: cs.fontStyle === 'italic',
    Underline: underline,
    Strike: strike,
    Position: position,
    Align: align,
    Marked: marked,
    SpellingError: spelling,
    GrammarError: grammar,
  };
}`
)

// editableCaretObject is the element holding the character at the caret in
// focused, a focused rich text editor (a contenteditable), by object id:
// the parent of the text node the caret is in, or of the first text after
// it with more than white space; "" outside one.
func editableCaretObject(a *announcer, focused string) string {
	if focused == "" {
		return ""
	}
	var res struct {
		Result struct {
			ObjectID string `json:"objectId"`
		} `json:"result"`
	}
	if cdpSend(a.cdp, "Runtime.callFunctionOn", map[string]any{
		"objectId": focused, "objectGroup": reportGroup,
		"functionDeclaration": editableCaretJS,
	}, &res) != nil {
		return ""
	}
	return res.Result.ObjectID
}

// editableCaretJS is editableCaretObject's page side, with the focused
// element as this.
const editableCaretJS = `function () {
  const el = this;
  if (!el.isContentEditable) return null;
  const doc = el.ownerDocument, sel = doc.getSelection();
  if (!sel || !sel.focusNode || !el.contains(sel.focusNode)) return null;
  const r = doc.createRange();
  r.setStart(sel.focusNode, sel.focusOffset);
  const w = doc.createTreeWalker(el, NodeFilter.SHOW_TEXT);
  for (let t = w.nextNode(); t; t = w.nextNode()) {
    if (t === sel.focusNode) {
      if (sel.focusOffset < t.data.length && t.data.slice(sel.focusOffset).trim() !== '') return t.parentElement;
      continue;
    }
    if (r.comparePoint(t, 0) >= 0 && t.data.trim() !== '') return t.parentElement;
  }
  return null;
}`
