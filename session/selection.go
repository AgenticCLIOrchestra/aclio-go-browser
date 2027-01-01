package session

import (
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/agenticcliorchestra/aclio-go-browser/nvdalocale"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// Text selection in the simulated NVDA's browse mode, as NVDA's
// cursorManager (the select* scripts and copyToClipboard) and
// speech.speakSelectionChange do it, and native selection mode (NVDA+Shift+
// F10, browseMode's toggleNativeAppSelectionMode, which NVDA's Chrome buffer
// supports): while it is on, NVDA mirrors its selection into the page's own
// selection, and Control+C reaches the page, which copies it itself.

// selection is a selected range of the virtual buffer's text (its lines
// joined by "\n"), from anchor to active (the end that moves), in
// characters.
type selection struct {
	anchor, active int
}

// selectionBounds is s's start and end, in order.
func selectionBounds(s selection) (int, int) {
	if s.anchor <= s.active {
		return s.anchor, s.active
	}
	return s.active, s.anchor
}

// flatText is the buffer's text, its lines joined by "\n" (by a space after
// a line cut at the maximum line length, which goes on after one, as in
// NVDA's text), with each line's start in it.
func flatText(buf *vbuf) ([]rune, []int) {
	var text []rune
	starts := make([]int, len(buf.lines))
	for i, l := range buf.lines {
		switch {
		case i > 0 && buf.lines[i-1].wraps:
			text = append(text, ' ')
		case i > 0:
			text = append(text, '\n')
		}
		starts[i] = len(text)
		text = append(text, []rune(lineText(l))...)
	}
	return text, starts
}

// flatSeps is how flatText's separators differ from NVDA's text: omit is
// where flatText put a "\n" of its own that adds no character, extra where
// NVDA's text has one more line feed than flatText (a <br> after a <br>:
// the empty line between is dropped), a position once for each. Both are in
// ascending order.
type flatSeps struct{ omit, extra []int }

// flatSeparators is where flatText put a "\n" of its own between buf's
// lines (starts are flatText's): at a block's end, which adds no character
// to NVDA's text (gecko_ia2). The "\n" after a line that a line break in the
// buffer's text ended (vbufLine.brk: a <br>, a line feed in a <pre> or a
// text field) is one of NVDA's characters, with one more for each break
// that followed it (vbufLine.moreBrk), and a wrapped line's space is the
// paragraph's own.
func flatSeparators(buf *vbuf, starts []int) flatSeps {
	var fs flatSeps
	for i := 1; i < len(buf.lines) && i < len(starts); i++ {
		p := buf.lines[i-1]
		if !p.wraps && !p.brk {
			fs.omit = append(fs.omit, starts[i]-1)
		}
		for range p.moreBrk {
			fs.extra = append(fs.extra, starts[i]-1)
		}
	}
	return fs
}

// flatLength is how many of NVDA's characters the flat text from s to e
// holds: its runes but flatText's own separators (flatSeparators), plus the
// line feeds flatText dropped.
func flatLength(fs flatSeps, s, e int) int {
	if e <= s {
		return 0
	}
	n := func(l []int) int { return sort.SearchInts(l, e) - sort.SearchInts(l, s) }
	return e - s - n(fs.omit) + n(fs.extra)
}

// caretPos is the reading cursor's position in the flat text.
func caretPos(st *nvdaState, starts []int) int {
	if st.line < 0 || st.line >= len(starts) {
		return 0
	}
	return starts[st.line] + st.offset
}

// lineAt is the line the flat position pos is on.
func lineAt(starts []int, pos int) int {
	l := 0
	for i, s := range starts {
		if s <= pos {
			l = i
		}
	}
	return l
}

// moveCaretTo puts the reading cursor at flat position pos (which may be
// just past the end of a line, as a selection's end may be).
func moveCaretTo(st *nvdaState, buf *vbuf, starts []int, pos int) {
	l := lineAt(starts, pos)
	setCursor(st, buf, l, pos-starts[l])
}

// selectionText is how NVDA says a selected or unselected piece of text: a
// single character spelled (getSpellingSpeech in getCurrentLanguage(): set's
// NVDA default language's locale, see preset.SetNVDASpeechLocale, else
// loc's; a lone tab "tab", a lone line feed "line feed"), blank text as
// "blank", line breaks in longer text as spaces, in loc, under set.
func selectionText(loc *nvdalocale.Locale, set *preset.NVDASettings, t []rune) string {
	if len(t) == 1 {
		symLoc := loc
		if l, ok := preset.NVDASpeechLocaleOf(set); ok {
			symLoc = l
		}
		return charName(symLoc, set, t, 0)
	}
	s := strings.Join(strings.Fields(string(t)), " ")
	if s == "" {
		return nvdalocale.T(loc, "", "blank")
	}
	return s
}

// speakSelectionChange says what changed between selections old and new, as
// NVDA's speech.speakSelectionChange does: newly selected text "… selected",
// no longer selected text "… unselected". With generalize (the text changed
// since old was seen, so old's offsets may be wrong: NVDA's auto select
// detection, see autoselect.go) it speaks more generally: the whole new
// selection "… selected" when anything was newly selected; then, when
// anything was unselected, the new selection "… selected instead", or
// "selection removed" when none is left. text is the text new is in; a
// piece's length is counted as selectionMessage counts it.
func speakSelectionChange(a *announcer, text []rune, old, new selection, generalize bool) {
	speakSelectionChangeIn(a, text, nil, old, new, generalize)
}

// speakSelectionChangeIn is speakSelectionChange with a piece from s to e
// length(s, e) of NVDA's characters long (nil: as selectionMessage counts
// it), as browse mode's flat text counts them (flatLength).
func speakSelectionChangeIn(a *announcer, text []rune, length func(s, e int) int, old, new selection, generalize bool) {
	os, oe := selectionBounds(old)
	ns, ne := selectionBounds(new)
	oldCollapsed, newCollapsed := os == oe, ns == ne
	// piece is text from s to e: with generalize old's offsets may be past
	// the end of the new text, where only whether there is a piece matters.
	type span struct{ s, e int }
	piece := func(s, e int) span {
		s, e = min(max(s, 0), len(text)), min(max(e, 0), len(text))
		return span{s, max(s, e)}
	}
	var selected, unselected []span
	switch {
	case oldCollapsed && newCollapsed:
		return
	case oldCollapsed:
		selected = append(selected, piece(ns, ne))
	case newCollapsed:
		unselected = append(unselected, piece(os, oe))
	case ns > oe || ne < os:
		selected = append(selected, piece(ns, ne))
		unselected = append(unselected, piece(os, oe))
	default:
		if ns < os {
			selected = append(selected, piece(ns, os))
		}
		if ne > oe {
			selected = append(selected, piece(oe, ne))
		}
		if ns > os {
			unselected = append(unselected, piece(os, ns))
		}
		if ne < oe {
			unselected = append(unselected, piece(ne, oe))
		}
	}
	loc := localeOf(a)
	say := func(msg string, p span) {
		t := text[p.s:p.e]
		n := selectionLength(t)
		if length != nil {
			n = length(p.s, p.e)
		}
		sayNVDA(a, selectionMessageN(loc, settingsOf(a), msg, t, n))
	}
	if !generalize {
		for _, p := range selected {
			say("%s selected", p)
		}
		for _, p := range unselected {
			say("%s unselected", p)
		}
		return
	}
	if len(selected) > 0 {
		say("%s selected", piece(ns, ne))
	}
	switch {
	case len(unselected) == 0:
	case !newCollapsed:
		say("%s selected instead", piece(ns, ne))
	default:
		sayNVDA(a, nvdalocale.T(loc, "", "selection removed"))
	}
}

// selectionMessage is NVDA's message msg ("%s selected", "%s unselected",
// "%s selected instead") for text (speech's _getSelectionMessageSpeech), in
// loc, under set, its length selectionLength's.
func selectionMessage(loc *nvdalocale.Locale, set *preset.NVDASettings, msg string, text []rune) string {
	return selectionMessageN(loc, set, msg, text, selectionLength(text))
}

// selectionLength is how many characters selectionMessage counts in text,
// which has a line feed between its lines that NVDA's text doesn't: its
// runes but its line feeds. Browse mode's flat text counts the line breaks
// that are text in NVDA's buffer (a <br>, a <pre>'s or a text field's line
// feeds) with flatLength instead.
func selectionLength(text []rune) int {
	return len(text) - strings.Count(string(text), "\n")
}

// selectionMessageN is NVDA's message msg for text, n characters of NVDA's
// text (len(text) in speech's _isSelectionShortEnoughToSpeak and
// _getSelectionMessageSpeech: every code point, line feeds included), in
// loc, under set: with the text, or from its MaxSelectionReportingLength
// characters on (speech.maxSelectionReportingLength, 512 by default), how
// many ("1,000 characters selected").
func selectionMessageN(loc *nvdalocale.Locale, set *preset.NVDASettings, msg string, text []rune, n int) string {
	if n >= maxSelectionLength(set) {
		return nvdalocale.TF(loc, "", msg, nvdalocale.TN(loc, "", "%d character", "%d characters", n, n))
	}
	return nvdalocale.TF(loc, "", msg, selectionText(loc, set, text))
}

// maxSelectionLength is set's MaxSelectionReportingLength (nil: NVDA's
// defaults), how long a selection's text NVDA reads: from there on it says
// how many characters.
func maxSelectionLength(set *preset.NVDASettings) int {
	if set == nil {
		return preset.NVDAMaxSelectionReportingLengthOf(preset.NVDADefaults())
	}
	return preset.NVDAMaxSelectionReportingLengthOf(*set)
}

// selectKey handles the selection keys of browse mode: Shift with the arrow
// keys, Home / End and Page Up / Down, Shift+Control with the arrows (words
// left and right, paragraphs up and down) and Home / End, and Control+A. It
// reports false for any other key.
func selectKey(a *announcer, buf *vbuf, k key) (bool, error) {
	st := a.nvda
	text, starts := flatText(buf)
	old := selection{caretPos(st, starts), caretPos(st, starts)}
	if st.sel != nil {
		old = *st.sel
	}
	l := lineAt(starts, old.active)
	lineEnd := starts[l] + utf8.RuneCountInString(lineText(buf.lines[l]))
	nextLine := func(n int) int {
		if l+n >= len(starts) {
			return len(text)
		}
		return starts[l+n]
	}
	prevLine := func(n int) int {
		if old.active > starts[l] {
			n--
		}
		return starts[max(0, l-n)]
	}
	// Paragraphs as paragraph.go has them (paraFirst, paraLast).
	nextPara := func() int {
		p := paraLast(buf, l)
		if p+1 >= len(starts) {
			return len(text)
		}
		return starts[p+1]
	}
	prevPara := func() int {
		p := paraFirst(buf, l)
		if old.active > starts[p] {
			return starts[p]
		}
		return starts[paraFirst(buf, max(0, p-1))]
	}
	new := old
	switch {
	case k.ctrl && !k.shift && !k.alt && !k.nvda && strings.ToLower(k.base) == "a":
		new = selection{0, len(text)}
	case !k.shift || k.alt || k.meta || k.nvda:
		return false, nil
	case k.ctrl && k.base == "ArrowRight":
		new.active = nextWordPos(wordUnitOf(st), buf, text, starts, old.active)
	case k.ctrl && k.base == "ArrowLeft":
		new.active = prevWordPos(wordUnitOf(st), buf, text, starts, old.active)
	case k.ctrl && k.base == "Home":
		new.active = 0
	case k.ctrl && k.base == "End":
		new.active = len(text)
	case k.ctrl && k.base == "ArrowDown":
		new.active = nextPara()
	case k.ctrl && k.base == "ArrowUp":
		new.active = prevPara()
	case k.ctrl:
		return false, nil
	case k.base == "ArrowRight":
		new.active = min(old.active+1, len(text))
	case k.base == "ArrowLeft":
		new.active = max(old.active-1, 0)
	case k.base == "ArrowDown":
		new.active = nextLine(1)
	case k.base == "ArrowUp":
		new.active = prevLine(1)
	case k.base == "PageDown":
		new.active = nextLine(linesPerPage(a))
	case k.base == "PageUp":
		new.active = prevLine(linesPerPage(a))
	case k.base == "End":
		new.active = lineEnd
	case k.base == "Home":
		new.active = starts[l]
	default:
		return false, nil
	}
	seps := flatSeparators(buf, starts)
	speakSelectionChangeIn(a, text, func(s, e int) int { return flatLength(seps, s, e) }, old, new, false)
	setSelection(st, new)
	moveCaretTo(st, buf, starts, new.active)
	return true, syncAppSelection(a, buf)
}

func setSelection(st *nvdaState, s selection) {
	if s.anchor == s.active {
		st.sel = nil
		return
	}
	st.sel = &s
}

// unselect drops the selection when the reading cursor moves without
// Shift, saying what is no longer selected, as NVDA does after reading where
// the cursor moved to.
func unselect(a *announcer, buf *vbuf, old selection) error {
	text, starts := flatText(buf)
	s, e := selectionBounds(old)
	if e > len(text) {
		e = len(text)
	}
	if s < e {
		n := flatLength(flatSeparators(buf, starts), s, e)
		sayNVDA(a, selectionMessageN(localeOf(a), settingsOf(a), "%s unselected", text[s:e], n))
	}
	a.nvda.sel = nil
	return syncAppSelection(a, buf)
}

// nextWordStart and prevWordStart move by words between spaces (a
// JavaScript dialog's field, see jsdialog.go).
func nextWordStart(text []rune, pos int) int {
	for pos < len(text) && !unicode.IsSpace(text[pos]) {
		pos++
	}
	for pos < len(text) && unicode.IsSpace(text[pos]) {
		pos++
	}
	return pos
}

func prevWordStart(text []rune, pos int) int {
	for pos > 0 && unicode.IsSpace(text[pos-1]) {
		pos--
	}
	for pos > 0 && !unicode.IsSpace(text[pos-1]) {
		pos--
	}
	return pos
}

// copyJS copies its argument to the clipboard as the system clipboard NVDA
// writes to: through a copy event it answers first, so the page's own copy
// handlers don't run. It marks the copy as NVDA's, so the announcer doesn't
// record it as the page's (copySelection records it).
const copyJS = `function (text) {
  const onCopy = (e) => { e.clipboardData.setData('text/plain', text); e.preventDefault(); e.stopImmediatePropagation(); };
  const mark = Symbol.for('aclio.nvdaCopy');
  window.addEventListener('copy', onCopy, { capture: true, once: true });
  window[mark] = true;
  let ok = false;
  try { ok = document.execCommand('copy'); } catch (e) {}
  window[mark] = false;
  window.removeEventListener('copy', onCopy, { capture: true });
  return ok;
}`

// copySelection copies NVDA's selection to the clipboard (Control+C in browse
// mode without native selection) and says so: "Copied to clipboard: …" (or
// the number of characters, past 1024), "No selection", or "Unable to
// copy".
func copySelection(a *announcer, buf *vbuf) error {
	if a.nvda.sel == nil {
		messageNVDA(a, tr(a, "No selection"))
		return nil
	}
	text, _ := flatText(buf)
	s, e := selectionBounds(*a.nvda.sel)
	e = min(e, len(text))
	return copyText(a, string(text[s:e]))
}

// toggleNativeSelection turns native selection mode on or off (NVDA+Shift+
// F10), saying "Native app selection mode enabled" / "disabled". Turning it
// on puts NVDA's selection into the page; turning it off collapses the
// page's selection to a caret at the start of NVDA's selection, or at the
// cursor when nothing is selected (collapseAppSelection).
func toggleNativeSelection(a *announcer, on bool) error {
	if on {
		messageNVDA(a, tr(a, "Native app selection mode enabled"))
	} else {
		messageNVDA(a, tr(a, "Native app selection mode disabled"))
	}
	return setNativeSelection(a, on)
}

// setNativeSelection turns native selection mode on or off silently, the
// page's selection synced: toggleNativeSelection without its message, and a
// new document's start in native selection mode with the
// nativeSelectionMode setting (_initialize_nativeAppSelectionModeSupport,
// which clears the page's selection and puts NVDA's into it). The mode is
// set once the buffer is built, as NVDA sets it only once the page's
// selection could be.
func setNativeSelection(a *announcer, on bool) error {
	buf, err := vbufFor(a)
	if err != nil {
		return err
	}
	a.nvda.native = on
	if !on {
		return collapseAppSelection(a, buf)
	}
	return syncAppSelection(a, buf)
}

// collapseAppSelection leaves the page a caret, a collapsed selection, at
// the start of NVDA's selection, or at the cursor when nothing is selected,
// as NVDA's Chrome buffer does when native selection mode is turned off
// (Gecko_ia2.collapseAppSelection: NVDA's selection collapsed to its start,
// set as one degenerate IA2 selection, "which places the caret in the
// application").
func collapseAppSelection(a *announcer, buf *vbuf) error {
	_, starts := flatText(buf)
	pos := caretPos(a.nvda, starts)
	if a.nvda.sel != nil {
		pos, _ = selectionBounds(*a.nvda.sel)
	}
	return setPageCaret(a, buf, starts, pos)
}

// updateAppSelection puts NVDA's selection into the page: the selected
// range, or a caret at the cursor when nothing is selected (Gecko_ia2.
// updateAppSelection). NVDA does it when focus mode is turned on by hand
// (NVDA+Space) in native selection mode (BrowseModeDocumentTreeInterceptor.
// _set_disableAutoPassThrough), while moving the cursor without selecting
// in browse mode only clears the page's selection (syncAppSelection).
func updateAppSelection(a *announcer, buf *vbuf) error {
	if a.nvda.sel != nil {
		if s, e := selectionBounds(*a.nvda.sel); s != e {
			return setPageSelection(a, buf, a.nvda.sel)
		}
	}
	_, starts := flatText(buf)
	return setPageCaret(a, buf, starts, caretPos(a.nvda, starts))
}

// setPageCaret sets the page's selection to a caret at flat position pos.
// When pos has no text position in the page, the page's selection is left
// as it is, as NVDA's _setAppSelection leaves it when it can't locate the
// caret.
func setPageCaret(a *announcer, buf *vbuf, starts []int, pos int) error {
	if _, _, _, ok := domPoint(buf, starts, pos); !ok {
		return nil
	}
	return setPageSelection(a, buf, &selection{anchor: pos, active: pos})
}

// syncAppSelection mirrors NVDA's selection into the page's own selection
// while native selection mode is on.
func syncAppSelection(a *announcer, buf *vbuf) error {
	if !a.nvda.native {
		return nil
	}
	return setPageSelection(a, buf, a.nvda.sel)
}

// domPoint is the text position of flat position pos: the backend id of a
// text node, an offset in the accessibility tree's text of it (in
// characters), and that text, which setPageSelectionJS maps onto the DOM's
// text ("" when the offset is the DOM's already).
func domPoint(buf *vbuf, starts []int, pos int) (int, int, string, bool) {
	l := lineAt(starts, pos)
	off := pos - starts[l]
	at := 0
	segs := buf.lines[l].segs
	for i, s := range segs {
		n := utf8.RuneCountInString(s.text)
		if off <= at+n || i == len(segs)-1 {
			node := s.node
			if s.field && s.cut {
				if tn, w, name, ok := cutFieldPoint(buf, s, max(off-at, 0)); ok {
					return tn, w, name, true
				}
			}
			if s.field {
				if t := firstText(buf, node); t >= 0 {
					node = t
				}
			}
			id := buf.nodes[node].ax.BackendNodeID
			if id == 0 {
				return 0, 0, "", false
			}
			within := min(max(off-at, 0), n)
			name := ""
			if full := buf.nodes[node].ax.Name; full != nil && !s.field {
				// s.at is where s starts in the node's text, the white
				// space it starts with left out (addTextLines).
				name = full.Value
				within += s.at + utf8.RuneCountInString(full.Value) - utf8.RuneCountInString(strings.TrimLeftFunc(full.Value, unicode.IsSpace))
			} else if s.field && full != nil {
				// A field cut over lines (wrapParagraph): s.at is where its
				// piece starts in its text.
				within = min(within+s.at, utf8.RuneCountInString(full.Value))
			}
			return id, within, name, true
		}
		at += n + 1
	}
	return 0, 0, "", false
}

// cutFieldPoint maps offset within (in characters) of a field's piece cut
// over lines (wrapParagraph) onto the static text of the field holding it:
// the backend id, the offset in that text and its text, as domPoint returns.
func cutFieldPoint(buf *vbuf, s vbufSeg, within int) (int, int, string, bool) {
	target := s.at + within
	var texts []int
	var collect func(n int)
	collect = func(n int) {
		for _, c := range buf.nodes[n].children {
			if buf.nodes[c].internal == "StaticText" {
				texts = append(texts, c)
			} else {
				collect(c)
			}
		}
	}
	collect(s.node)
	base := 0
	for i, t := range texts {
		ax := buf.nodes[t].ax
		if ax.Name == nil || ax.BackendNodeID == 0 {
			continue
		}
		n := utf8.RuneCountInString(ax.Name.Value)
		if target <= base+n || i == len(texts)-1 {
			return ax.BackendNodeID, min(max(target-base, 0), n), ax.Name.Value, true
		}
		base += n
	}
	return 0, 0, "", false
}

// firstText is node n's first static text descendant, or -1.
func firstText(buf *vbuf, n int) int {
	for _, c := range buf.nodes[n].children {
		if buf.nodes[c].internal == "StaticText" {
			return c
		}
		if t := firstText(buf, c); t >= 0 {
			return t
		}
	}
	return -1
}

// setPageSelectionJS selects from (this, the anchor node, offset) to (focus
// node, offset) in the page. A text node's offset is in the accessibility
// tree's text of it (anchorText / focusText, in characters) when that is
// given: Chromium collapses the DOM's runs of whitespace into one space and
// drops whitespace at a line's start, so the offset is mapped onto the DOM's
// text by walking both, a whitespace run in the DOM matching one space (or
// nothing) in the accessibility text.
const setPageSelectionJS = `function (focusNode, anchorOffset, focusOffset, anchorText, focusText) {
  const s = window.getSelection();
  if (!focusNode) { s.removeAllRanges(); return; }
  const ws = (c) => /\s/.test(c);
  const toDom = (node, text, k) => {
    if (node.nodeType !== 3 || !text) return k;
    const d = node.data;
    const name = Array.from(text);
    let i = 0;
    const step = () => { i += d.codePointAt(i) > 0xffff ? 2 : 1; };
    const skipSpace = () => { while (i < d.length && ws(d[i])) i++; };
    for (let j = 0; j < name.length && j < k; j++) {
      if (ws(name[j])) {
        if (i < d.length && ws(d[i])) i++;
        if (j + 1 >= name.length || !ws(name[j + 1])) skipSpace();
      } else {
        skipSpace();
        if (i < d.length) step();
      }
    }
    if (k < name.length && !ws(name[k])) skipSpace();
    return i;
  };
  const clamp = (n, o) => Math.min(o, n.nodeType === 3 ? n.data.length : n.childNodes.length);
  s.setBaseAndExtent(this, clamp(this, toDom(this, anchorText, anchorOffset)),
    focusNode, clamp(focusNode, toDom(focusNode, focusText, focusOffset)));
}`

// setPageSelection sets the page's selection to sel, or clears it for nil.
// Each of the page's documents (its iframes' too) has a selection of its
// own: all are cleared first, so only the one sel is in stays selected.
func setPageSelection(a *announcer, buf *vbuf, sel *selection) error {
	var out map[string]any
	if err := cdpSend(a.cdp, "Runtime.evaluate", map[string]any{
		"expression": "window.getSelection().removeAllRanges()",
	}, &out); err != nil {
		return err
	}
	frames, _ := childFrames(a.cdp)
	for _, f := range frames {
		if obj, err := resolveBackend(a.cdp, f.doc, ""); err == nil && obj != "" {
			_ = cdpSend(a.cdp, "Runtime.callFunctionOn", map[string]any{
				"objectId":            obj,
				"functionDeclaration": `function () { const s = this.defaultView && this.defaultView.getSelection(); if (s) s.removeAllRanges(); }`,
			}, &out)
		}
	}
	if sel == nil {
		return nil
	}
	_, starts := flatText(buf)
	anchorID, anchorOff, anchorText, ok1 := domPoint(buf, starts, sel.anchor)
	focusID, focusOff, focusText, ok2 := domPoint(buf, starts, sel.active)
	if !ok1 || !ok2 {
		return nil
	}
	resolve := func(id int) (string, error) {
		var res struct {
			Object struct {
				ObjectID string `json:"objectId"`
			} `json:"object"`
		}
		err := cdpSend(a.cdp, "DOM.resolveNode", map[string]any{"backendNodeId": id}, &res)
		return res.Object.ObjectID, err
	}
	anchorObj, err := resolve(anchorID)
	if err != nil {
		return err
	}
	focusObj, err := resolve(focusID)
	if err != nil {
		return err
	}
	// Run in the anchor's document (its frame's window); a selection whose
	// ends are in different documents can't be set, and the page keeps none.
	return cdpSend(a.cdp, "Runtime.callFunctionOn", map[string]any{
		"objectId":            anchorObj,
		"functionDeclaration": setPageSelectionJS,
		"arguments": []map[string]any{{"objectId": focusObj}, {"value": anchorOff}, {"value": focusOff},
			{"value": anchorText}, {"value": focusText}},
	}, &out)
}

// nextWordPos is where Shift+Control+ArrowRight takes the selection's
// active end at pos of buf's flat text (text, its lines at starts): the end
// of NVDA's word there (browseWordAt), the next line's start at a line's
// end (a line has no character after it in NVDA's buffer).
func nextWordPos(u wordUnit, buf *vbuf, text []rune, starts []int, pos int) int {
	if pos >= len(text) {
		return len(text)
	}
	l := lineAt(starts, pos)
	nextLine := len(text)
	if l+1 < len(starts) {
		nextLine = starts[l+1]
	}
	line := []rune(lineText(buf.lines[l]))
	off := pos - starts[l]
	if off >= len(line) {
		return nextLine
	}
	if _, e := browseWordAt(u, buf, l, line, off); e < len(line) {
		return starts[l] + e
	}
	return nextLine
}

// prevWordPos is where Shift+Control+ArrowLeft takes it: the start of
// NVDA's word before pos, on the line before from a line's start.
func prevWordPos(u wordUnit, buf *vbuf, text []rune, starts []int, pos int) int {
	if pos <= 0 {
		return 0
	}
	l := lineAt(starts, min(pos, len(text)))
	if pos <= starts[l] && l > 0 {
		l--
		pos = starts[l] + utf8.RuneCountInString(lineText(buf.lines[l]))
	}
	line := []rune(lineText(buf.lines[l]))
	off := min(pos-starts[l], len(line))
	if off <= 0 {
		return starts[l]
	}
	s, _ := browseWordAt(u, buf, l, line, off-1)
	return starts[l] + s
}
