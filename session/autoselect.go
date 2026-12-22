package session

import "github.com/agenticcliorchestra/aclio-go-browser/preset"

// NVDA's auto select detection in the focused field (editableText's
// EditableTextWithAutoSelectDetection, which Chrome's IA2 text fields are,
// IAccessible/__init__.py): on every caret event of the focused field in
// focus mode (Chromium sends a selection change, kTextSelectionChanged, as
// IA2_EVENT_TEXT_CARET_MOVED), NVDA compares the field's selection with the
// one it saw last (detectPossibleSelectionChange) and speaks what changed
// (speech.speakSelectionChange, see selection.go), generally when the text
// changed since (hasContentChangedSinceLastSelection, set by the text and
// value change events). Whatever made the change: Shift with a caret key, a
// key typed, Backspace or Delete over a selection, a plain arrow collapsing
// it, or the page's own script (an inline autocomplete selecting its
// completion, input.select(), setSelectionRange). The selection it starts
// from is the one the field has as it gains focus (initAutoSelectDetection);
// losing focus forgets it (terminateAutoSelectDetection).
//
// After a key NVDA has a script for (the caret, Backspace and Delete
// scripts), the change is spoken after the key's own speech, the page's
// events having waited in NVDA's queue (_hasCaretMoved's
// processPendingEvents(processEventQueue=False)): pressInFieldNVDA checks
// for it once the key is spoken, and the page's selection events wait
// (fieldKey). A change the page makes with no key comes from the page's
// select / selectionchange events (announcerJS's select entries).
//
// VoiceOver works out its own selection echo (voiceover_editing.go); this is
// NVDA's alone.

// autoSelect is the selection NVDA last saw in the focused field.
type autoSelect struct {
	node int        // the field's backendDOMNodeId (a.last's)
	sel  fieldCaret // its text and selection, a rich text editor's as NVDA reads it
	dom  string     // its text as the page has it (caretOf), to tell if it changed
	// changed is set when a key changed the text since (a text insert or
	// remove event to NVDA), though it may be the same again now: an
	// autocomplete puts back the completion the key typed over.
	changed bool
}

// initAutoSelect starts NVDA's auto select detection on a.last, focused now
// (initAutoSelectDetection): the selection it has now is where the next
// change is spoken from. Anything else focused stops it.
func initAutoSelect(a *announcer) {
	if a.nvda == nil {
		return
	}
	a.nvda.autoSel = nil
	if a.last == nil || a.last.NodeID == 0 || a.cdp == nil || !preset.NVDAEditable(a.last) {
		return
	}
	a.nvda.autoSel = readAutoSelect(a, nil)
}

// seedAutoSelect starts the detection on the focused field when it isn't
// on it yet (focus NVDA hasn't had an event for), before a key.
func seedAutoSelect(a *announcer) {
	st := a.nvda
	if st == nil || a.last == nil || (st.autoSel != nil && st.autoSel.node == a.last.NodeID) {
		return
	}
	initAutoSelect(a)
}

// readAutoSelect reads the focused field's selection, nil when it can't be.
// A rich text editor's is read from NVDA's buffer (richCaretOf) when it, or
// the last one seen (last), selects something, as the two are compared;
// both collapsed, nothing is spoken and the page's offsets do.
func readAutoSelect(a *announcer, last *autoSelect) *autoSelect {
	c := caretOf(a)
	if !c.OK {
		return nil
	}
	dom := c.Text
	if c.Rich && (c.Start != c.End || (last != nil && last.sel.Start != last.sel.End)) {
		if r := richCaretOf(a); r.OK {
			c = r
		}
	}
	return &autoSelect{node: a.last.NodeID, sel: c, dom: dom}
}

// detectSelectionChange is NVDA's detectPossibleSelectionChange on a caret
// event of the focused field: the change from the selection seen last
// spoken, generally when the field's text changed since; the selection now
// is the one seen last from then on. Only in focus mode (browse mode keeps
// the field's caret events from it) and on the field the detection is on.
func detectSelectionChange(a *announcer) {
	st := a.nvda
	if st == nil || st.autoSel == nil || a.last == nil || a.last.NodeID != st.autoSel.node || !nvdaTyping(a) {
		return
	}
	old := st.autoSel
	now := readAutoSelect(a, old)
	if now == nil {
		return // the old selection stays, "usually better than nothing"
	}
	st.autoSel = now
	speakSelectionChange(a, []rune(now.sel.Text), selection{old.sel.Start, old.sel.End},
		selection{now.sel.Start, now.sel.End}, old.changed || now.dom != old.dom)
}

// textChanged notes that a key changed the focused field's text (NVDA's
// event_textInsert / event_textRemove: hasContentChangedSinceLastSelection).
func textChanged(a *announcer) {
	if a.nvda != nil && a.nvda.autoSel != nil {
		a.nvda.autoSel.changed = true
	}
}

// changesText reports whether a key of kind changes a field's text.
func changesText(kind editKind) bool {
	switch kind {
	case editChar, editBackspace, editBackspaceWord, editDelete, editDeleteWord, editNewLine:
		return true
	}
	return false
}

// pageSelectionChange is a selection change the page reported in the
// focused field (a select entry): detected unless a focus change is
// waiting behind it (eventHandler.isPendingEvents("gainFocus")) or a key's
// script is still running, which checks once its own speech is done.
func pageSelectionChange(a *announcer, focusPending bool) {
	if focusPending || a.nvda == nil || a.nvda.fieldKey {
		return
	}
	detectSelectionChange(a)
	// NVDA's braille display, following the field's caret already, shows
	// the selection (nvdabraille.go).
	if a.last != nil && a.last.NodeID != 0 && a.nvda.braille.field == a.last.NodeID {
		nvdaBrailleCaret(a, nil)
	}
}
