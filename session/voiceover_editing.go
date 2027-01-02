package session

import (
	"encoding/json"
	"runtime"
	"slices"
	"strings"
	"unicode"
	"unicode/utf16"

	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// The simulated VoiceOver in an editable field (one preset.VoiceOverEditable
// accepts), described here with VoiceOver Utility's defaults (Verbosity >
// Text), which the preset and the Verbosity rotor (VO+V) change
// (voverbosity.go: typing echo, deleting, capitals, punctuation; votext.go).
// Chromium on macOS tells VoiceOver only what a key did: a value change carries the
// text inserted and the text deleted (AXTextChangeValues, typing for one
// character), and a selection change the old and new caret, from which
// VoiceOver works out the text the caret passed. So VoiceOver never re-reads
// the field's value (see preset's changedItems); it echoes:
//
//   - typing ("While typing speak: Characters and Words"): each typed
//     character ("h", "i"), and the word it finishes when a space or
//     punctuation follows, read from the field: "hi" for the space (no
//     "space" with it), "hi" then "comma" for a comma; a space or
//     punctuation with no word before it is named ("space", "comma"). In a
//     password field no character is spoken: VoiceOver plays its
//     secure-input sound for each typed character instead
//     (voSoundSecureCharacter; TetraLogical: "instead a noise indicates
//     this is secure information", macOS 15.5, Chrome 139), none with
//     "While typing speak: Nothing" (low confidence). Deleting, moving the
//     caret and selecting in it are silent;
//   - deleting ("When deleting text: Change Pitch"): the text deleted, a
//     character by its name ("a", "space"), after "(lower pitch)", the
//     marker of the pitch it is said at (voDeletePitch);
//   - moving the caret ("When moving the cursor: Speak text the cursor
//     passes"): the character passed by an arrow, the word (or text) passed
//     by a word move, the line arrived on by ArrowUp / ArrowDown and Page Up /
//     Page Down ("blank" for an empty one), after its indentation when "Line
//     Indentation" says it; with "Speak text to the right of the cursor" the
//     character (or word) right of the caret instead of the text passed; in
//     a field "misspelled" before a misspelled word passed when
//     "When encountering a misspelled word" says so (votext.go);
//   - selecting: Chromium posts the new selected range with
//     NSAccessibilitySelectedTextChangedNotification, and VoiceOver says how
//     it changed (voiceOverSelection): the text a Shift+arrow (by
//     character, word, line, to Home / End) or select-all added, then
//     "selected"; the text shrinking it took out, then "unselected"; the
//     text a plain arrow deselected collapsing it, then "unselected". A
//     single character is named as typed ("space", "comma"). Apple doesn't
//     print the words: medium confidence, lower for collapsing.
//
// The field's text and caret are read before and after each key, as NVDA's
// are (editing.go), so what is spoken is what the browser did. The echoes
// are VoiceOver's alone, so NVDA's feed doesn't change. VoiceOver hears keys
// only when NVDA is in focus mode (and not reviewing); otherwise it is off.

// voiceOverCaret is an editable field's text and caret as VoiceOver reads
// them, with a mark telling the focused element apart from another. In a
// rich text editor (fieldCaret.Rich) the text is the editor's innerText,
// with blank lines between its blocks, which is right for what a key typed
// or deleted but not for its lines: line and off are then the caret in
// NVDA's buffer of the page (richCaret), its lines the editor's, when
// richOK is set. rich is the editor's text and selection in that buffer
// (richTextIn), for a selection change (OK when it could be read).
type voiceOverCaret struct {
	fieldCaret
	typed     bool    // a typed character (voiceOverStartIn)
	ID        float64 `json:"id"`
	line, off int
	richOK    bool
	rich      fieldCaret
	// docMove is set for Command or Option+ArrowUp / ArrowDown, the move
	// to the document's or paragraph's start or end (macLineArrival): VoiceOver reads the line
	// arrived on when it is another line, else the text passed, as for
	// Command+ArrowLeft / ArrowRight.
	docMove bool
}

// voiceOverCaretJS is fieldCaretJS with the focused element's mark (a random
// number kept on it under a symbol of its own). When the focused element is
// a web component's host, it reads the element focus is on inside its shadow
// roots (open or closed, the page side's inner), VoiceOver's focus there.
const voiceOverCaretJS = `function () {
  const w = this.ownerDocument && this.ownerDocument.defaultView;
  const a = w && w.__aclioAnnouncer;
  let el = this;
  if (a && a.inner) el = a.inner(this) || this;
  else { while (el && el.shadowRoot && el.shadowRoot.activeElement) el = el.shadowRoot.activeElement; }
  const r = (` + fieldCaretJS + `).call(el);
  const k = Symbol.for('aclio.voiceOverField');
  if (!el[k]) el[k] = Math.random() + 1;
  r.id = el[k];
  return r;
}`

// voiceOverEditing reports whether VoiceOver hears keys in a's focused
// field: an editable field (preset.VoiceOverEditable), keys reaching the page
// (NVDA in a mode that hands them to it: focus mode, sleep, review mode from
// focus mode; browse mode keeps them, nvdaModeTakesKeys). VoiceOver itself
// is on whatever NVDA's mode.
func voiceOverEditing(a *announcer) bool { return voiceOverEditingIn(a, false) }

// voiceOverEditingIn is voiceOverEditing; with typed, a popup row Chrome
// draws for the field (VoiceOver's focus) doesn't stop it: a typed
// character still reaches the field, and VoiceOver echoes it whatever its
// focus does (Speech typing feedback).
func voiceOverEditingIn(a *announcer, typed bool) bool {
	if a == nil || a.cdp == nil || nvdaModeTakesKeys(a.nvda) {
		return false
	}
	fe := voPageFocus(a)
	if typed && fe != nil && fe.NVDAPopup != nil {
		own := *fe
		own.NVDAPopup = nil
		fe = &own
	}
	return preset.VoiceOverEditable(preset.VoiceOverFocus(fe))
}

// voiceOverCaretOf reads a's focused field for VoiceOver, its offsets in
// runes as caretOf has them. Call it with a.mu held.
func voiceOverCaretOf(a *announcer) voiceOverCaret {
	var c voiceOverCaret
	if err := callOnFocus(a, voiceOverCaretJS, &c); err != nil {
		return voiceOverCaret{}
	}
	a.cdp.Send("Runtime.releaseObjectGroup", map[string]any{"objectGroup": reportGroup}) //nolint:errcheck // best-effort cleanup
	if !c.Protected {
		c.Start, c.End = runeOffset(c.Text, c.Start), runeOffset(c.Text, c.End)
		for i, w := range c.Wraps {
			c.Wraps[i] = runeOffset(c.Text, w)
		}
	}
	return c
}

// voiceOverKeyEchoes reports whether VoiceOver may echo what k does in a
// field (typing, deleting, moving the caret, selecting), and whether it
// moves by line. Of the Command keys, only the Mac's editing keys echo
// (macEditingCommand): Command+ArrowLeft / ArrowRight the text passed,
// Command+ArrowUp / ArrowDown the line arrived on when the caret went to
// another line (voiceOverCaret.docMove), Command+Delete the text deleted,
// with Shift the selection's change, and the Edit menu's Command+Z,
// Shift+Command+Z, Command+X and Command+V the text they put in or took out
// (Chromium posts only the value change, no "Undo Typing"-style words);
// Command+C changes nothing, so says nothing.
func voiceOverKeyEchoes(k key) (echoes, line bool) {
	if voiceOverSelectAll(k) {
		return true, false
	}
	if k.nvda {
		return false, false
	}
	if k.meta || k.cmd {
		return len(macEditingCommands(k)) > 0, false
	}
	switch k.base {
	case "ArrowUp", "ArrowDown", "PageUp", "PageDown":
		return true, true
	case "ArrowLeft", "ArrowRight", "Home", "End", "Backspace", "Delete", "NumpadDecimal":
		return true, false
	case "Space", "Enter", "NumpadEnter":
		return !k.ctrl && !k.alt, false
	}
	return k.isChar(), false
}

// voiceOverKeyEdits reports whether k changes the field's text as a typed
// key does (a character, Space, Backspace, Delete, and the Edit menu's
// Command+Z, Shift+Command+Z, Command+X and Command+V: macEditKeyEdits):
// VoiceOver echoes it even while a popup row is its focus. Enter, Tab,
// Escape and the keys that move in the popup are not.
func voiceOverKeyEdits(k key) bool {
	if k.isChar() {
		return true
	}
	if macEditKeyEdits(k) {
		return true
	}
	if k.ctrl || k.alt || k.meta || k.cmd || k.nvda || k.vo {
		return false
	}
	switch k.base {
	case "Space", "Backspace", "Delete":
		return true
	}
	return false
}

// voiceOverKeyByWord reports whether k moves, selects or deletes by word
// (Option on every host, Alt on macOS, Control elsewhere, with an arrow or
// Backspace / Delete): VoiceOver then reads text by word, so says no
// phonetic word.
func voiceOverKeyByWord(k key) bool {
	if k.nvda || k.meta || k.cmd {
		return false
	}
	mod := k.ctrl
	switch {
	case k.option:
		mod = !k.ctrl
	case runtime.GOOS == "darwin":
		mod = k.alt
	}
	switch k.base {
	case "ArrowLeft", "ArrowRight", "Backspace", "Delete":
		return mod
	}
	return false
}

// voiceOverSelectAll reports whether k is the page's select-all: Command+A
// (Meta+A) on every host (macOS's selectAll:, maceditkeys.go), and
// Control+A but in Chromium on macOS, where it goes to the start of the
// line.
func voiceOverSelectAll(k key) bool {
	if k.base != "a" || k.shift || k.alt || k.nvda || k.vo {
		return false
	}
	if (k.meta || k.cmd) && !k.ctrl {
		return true
	}
	return runtime.GOOS != "darwin" && k.ctrl && !k.meta && !k.cmd
}

// voiceOverKeyMoves reports whether k can move the caret without typing (an
// arrow, Home / End, Page Up / Down, with any modifiers VoiceOver echoes,
// Option's and Command's macOS editing moves among them): only then does a
// rich text editor's caret need placing in NVDA's buffer.
func voiceOverKeyMoves(k key) bool {
	if k.nvda {
		return false
	}
	if k.meta || k.cmd {
		return strings.HasPrefix(macEditingCommand(k), "Move")
	}
	switch k.base {
	case "ArrowUp", "ArrowDown", "ArrowLeft", "ArrowRight", "Home", "End", "PageUp", "PageDown":
		return true
	}
	return false
}

// voiceOverStart reads a's focused field before a key VoiceOver may echo,
// nil when it won't. In a rich text editor, the caret is placed in NVDA's
// buffer of the page (rebuilt for it), with its text and selection there,
// only for a key that moves it or selects (voiceOverKeyMoves,
// voiceOverSelectAll): one that types or deletes changes the text, echoed
// from that. Call it with a.mu held.
func voiceOverStart(a *announcer, moves bool) *voiceOverCaret {
	return voiceOverStartIn(a, moves, false)
}

// voiceOverStartIn is voiceOverStart for a typed character when typed
// (see voiceOverEditingIn).
func voiceOverStartIn(a *announcer, moves, typed bool) *voiceOverCaret {
	if !voiceOverEditingIn(a, typed) {
		return nil
	}
	c := voiceOverCaretOf(a)
	if !c.OK {
		return nil
	}
	if c.Rich && moves {
		if buf, err := buildVoVbuf(a.cdp, voRichSettings(a), contentLangsOf(a), browserSpellOn(a), 0); err == nil {
			c.line, c.off, c.richOK = richCaret(a, buf)
			c.rich = richFieldCaret(richTextIn(a, buf))
		}
	}
	c.typed = typed
	noteVOHeard(a, c)
	return &c
}

// voHeardField is a field's text as VoiceOver last heard it, with the field's
// mark (voiceOverCaret.ID).
type voHeardField struct {
	id   float64
	text string
}

// noteVOHeard notes c, just read, as the focused field's text VoiceOver heard
// (a.voHeardText).
func noteVOHeard(a *announcer, c voiceOverCaret) {
	if c.OK {
		a.voHeardText = &voHeardField{id: c.ID, text: c.Text}
	}
}

// voTextEntry is the page's text entry (announcerJS): the focused field's
// mark, its text before the change as the page read it (nil when it
// couldn't), and whether a key (or text the session put in) made it.
type voTextEntry struct {
	ID   float64 `json:"id"`
	Old  *string `json:"old"`
	Sync bool    `json:"sync"`
}

// voScriptEdit is VoiceOver's echo of the focused field's text changed with
// no key (the page's text entry data): a value or setRangeText set by
// script, execCommand, a contenteditable changed by script, an inline
// autocompletion or input mask a timer applied. Chromium on macOS diffs
// every editable's old and new value as its tree updates
// (BrowserAccessibilityManagerMac::OnAtomicUpdateFinished, computeTextEdit)
// and posts the text inserted and deleted with
// NSAccessibilityValueChangedNotification (VALUE_IN_TEXT_FIELD_CHANGED,
// AXTextStateChangeTypeEdit; AXTextEditTypeTyping for one inserted
// character, AXTextEditTypeInsert for more, AXTextEditTypeDelete), with no
// focus check: the same data a key's echo comes from, so VoiceOver says it
// as it does then (voiceOverScriptEcho). Apple doesn't print the words:
// medium-low confidence. The baseline is the text VoiceOver last heard
// (a.voHeardText: around a key it echoed, so a change the key's handler
// made isn't said again), else the page's text before the change. A
// change a key made (sync) is taken as heard. NVDA isn't told: its
// event_valueChange on an editable says nothing. Call it with a.mu held.
func voScriptEdit(a *announcer, data string) {
	var e voTextEntry
	var focus *preset.FocusedElement
	if a.cdp != nil {
		focus = preset.VoiceOverFocus(voPageFocus(a))
	}
	if json.Unmarshal([]byte(data), &e) != nil || a.cdp == nil || !preset.VoiceOverEditable(focus) {
		return
	}
	now := voiceOverCaretOf(a)
	if !now.OK || now.ID != e.ID {
		return // focus moved on since: its field is read when it changes
	}
	heard := a.voHeardText
	noteVOHeard(a, now)
	if e.Sync {
		return
	}
	var old string
	switch {
	case heard != nil && heard.id == now.ID:
		old = heard.text
	case e.Old != nil:
		old = *e.Old
	default:
		return
	}
	if old == now.Text {
		return
	}
	before := fieldCaret{OK: true, Text: old, Protected: now.Protected}
	// Chromium's computeTextEdit, for an <input role="combobox"> whose caret
	// ends at the end of the field and more than one character changed:
	// the whole new value is inserted and nothing deleted (nothing at all
	// when it is empty).
	if preset.VoiceOverEditableComboBox(focus) && now.Start == now.End && now.End == len([]rune(now.Text)) {
		_, ins, del := voTextEdit(old, now.Text)
		if voUTF16Len(ins) > 1 || voUTF16Len(del) > 1 {
			before = fieldCaret{OK: true, Protected: now.Protected}
		}
	}
	sayVO(a, voEchoInText(a, voiceOverScriptEcho(voSpeechOf(a), before, now.fieldCaret), old, now.Text)...)
	a.voScriptEchoes++
}

// voUTF16Len is the length of r in UTF-16 code units, which Chromium counts.
func voUTF16Len(r []rune) int { return len(utf16.Encode(r)) }

// voiceOverScriptEcho is what VoiceOver says for a field's text going from
// before's to after's with no key: the text inserted or deleted, as
// voiceOverEdit has it (one inserted character as typed, longer text as
// it is, deleted text as "When deleting text" says). In a password field
// it plays voSoundSecureCharacter for each character inserted, nothing for
// a deletion or with "While typing speak: Nothing", as for keys
// (voiceOverSecureEcho).
func voiceOverScriptEcho(v voSpeech, before, after fieldCaret) []string {
	if before.Text == after.Text {
		return nil
	}
	if before.Protected || after.Protected {
		if v.text.typing == preset.VoiceOverTypingNothing {
			return nil
		}
		_, inserted, _ := voTextEdit(before.Text, after.Text)
		var out []string
		for range inserted {
			out = append(out, voSoundSecureCharacter)
		}
		return out
	}
	return voiceOverEdit(v, before, after)
}

// voTextEdit is the text inserted and the text deleted going from old to
// now, as Chromium's computeTextEdit finds them: what lies between their
// common start (at, in runes) and their common end, any two whitespace
// characters counting as equal.
func voTextEdit(old, now string) (at int, inserted, deleted []rune) {
	o, n := []rune(old), []rune(now)
	same := func(a, b rune) bool { return a == b || unicode.IsSpace(a) && unicode.IsSpace(b) }
	p := 0
	for p < len(o) && p < len(n) && same(o[p], n[p]) {
		p++
	}
	s := 0
	for s < len(o)-p && s < len(n)-p && same(o[len(o)-1-s], n[len(n)-1-s]) {
		s++
	}
	return p, n[p : len(n)-s], o[p : len(o)-s]
}

// voiceOverEnd reads the field again after the key and speaks VoiceOver's
// echo of what changed since before (nil: none), as long as focus stayed on
// the field. Call it with a.mu held.
func voiceOverEnd(a *announcer, before *voiceOverCaret, line, word bool) {
	a.voEcho = nil
	if before == nil || !voiceOverEditingIn(a, before.typed) {
		return
	}
	after := voiceOverCaretOf(a)
	if !after.OK || after.ID != before.ID {
		return
	}
	noteVOHeard(a, after) // what the key did is said here, not again from the page's text entry
	v := voSpeechOf(a)
	if word {
		// A move or delete by word reads text by word, not by character:
		// no phonetic word, even for a one-letter word.
		v.text.phonetic = false
	}
	var echo []string
	if before.Rich && before.Text == after.Text {
		echo = voiceOverRichMove(a, v, line, before, after.fieldCaret)
	} else {
		if before.docMove && before.Text == after.Text {
			// To the document's start or end: by line when it went to
			// another line.
			text := []rune(after.Text)
			lines := fieldLines(text, after.Wraps)
			at := func(off int) int { return fieldLineAt(lines, min(max(off, 0), len(text))) }
			line = at(before.Start) != at(after.Start)
		}
		var misspelled []markRun
		if voMisspelledMark(v.text) != "" {
			// Chrome's own spell checker's markers over an input's or text
			// area's text (spellcheck.go).
			misspelled = fieldSpellRuns(a, after.fieldCaret)
		}
		echo = voiceOverEchoMarked(v, line, before.fieldCaret, after.fieldCaret, misspelled)
	}
	if len(echo) > 0 && before.Text == after.Text {
		// The caret passed text: an attribute change at it is said first
		// (voattributes.go).
		voCaretAttrs(a)
	}
	from := len(a.said)
	sayVO(a, voEchoInText(a, echo, before.Text, after.Text)...)
	if len(a.said) > from && a.last != nil && a.last.NodeID != 0 {
		a.voEcho = &voEchoMark{from: from, to: len(a.said), node: a.last.NodeID}
	}
}

// voRichSettings are the settings VoiceOver's rich text editor buffer is
// built under: NVDA's, but for its maximum line length, which is NVDA's
// browse mode's alone (VoiceOver's lines don't follow it).
func voRichSettings(a *announcer) *preset.NVDASettings {
	set := nvdaSettingsOf(a.nvda)
	set.MaxLineLength = 0
	return &set
}

// voiceOverRichMove is VoiceOver's echo of the caret moving in a rich text
// editor (its text unchanged) from before to after, worked out from the
// editor's lines in NVDA's buffer of the page, as richEditSpeech reads
// them: the line arrived on for a move by line ("blank" for an empty one),
// else the text the caret passed on its line, or the line break when it
// went onto another; a selection change as voiceOverSelection has it, from
// the editor's text and selection there. Nothing when the caret (or the
// selection) can't be placed there or didn't move.
func voiceOverRichMove(a *announcer, v voSpeech, line bool, before *voiceOverCaret, after fieldCaret) []string {
	if !before.richOK {
		return nil
	}
	buf, err := buildVoVbuf(a.cdp, voRichSettings(a), contentLangsOf(a), browserSpellOn(a), 0)
	if err != nil {
		return nil
	}
	if before.Start != before.End || after.Start != after.End {
		now := richFieldCaret(richTextIn(a, buf))
		if !before.rich.OK || !now.OK || now.Text != before.rich.Text {
			return nil
		}
		return voiceOverSelection(v, before.rich, now)
	}
	l, off, ok := richCaret(a, buf)
	if !ok || l == before.line && off == before.off {
		return nil
	}
	if before.docMove {
		line = l != before.line // to the document's start or end: by line onto another
	}
	text := []rune(lineText(buf.lines[l]))
	var misspelled []markRun
	if voMisspelledMark(v.text) != "" {
		misspelled = voLineSpelling(buf, l)
	}
	switch {
	case line && strings.TrimSpace(string(text)) == "":
		return []string{"blank"}
	case line:
		// The line's indentation, then its text, a misspelled word marked.
		said := voIndentation(v.text, buf.lines[l].indent+string(text))
		start := len(text) - len([]rune(strings.TrimLeftFunc(string(text), unicode.IsSpace)))
		end := len([]rune(strings.TrimRightFunc(string(text), unicode.IsSpace)))
		if mark := voMisspelledMark(v.text); mark != "" && len(voClipRuns(misspelled, start, end)) > 0 {
			return append(said, voSplitTones(voMarkMisspelled(string(text[start:end]), voClipRuns(misspelled, start, end), mark))...)
		}
		return append(said, string(text[start:end]))
	case l != before.line:
		return voiceOverText(v, []rune{'\n'})
	}
	lo, hi := min(before.off, off), max(before.off, off)
	lo, hi = min(max(lo, 0), len(text)), min(max(hi, 0), len(text))
	if v.text.cursor == preset.VoiceOverMovingCursorRight {
		return voRightOfCaret(v, text, min(max(off, 0), len(text)), hi-lo, misspelled)
	}
	return voMarkedText(v, text, lo, hi, misspelled)
}

// sayVoiceOver adds what VoiceOver alone says.
func sayVoiceOver(a *announcer, items ...string) {
	var said []preset.Announcement
	for _, t := range items {
		if m, ok := strings.CutPrefix(t, voPitchItemMark); ok {
			said = append(said, preset.Announcement{Text: m, VoiceOver: true, Own: true})
			continue
		}
		if t != "" {
			said = append(said, preset.Announcement{Text: t, VoiceOver: true})
		}
	}
	if len(said) > 0 {
		appendSaid(a, said...)
	}
}

// voiceOverEcho is what VoiceOver says, in lang, for a field going from
// before to after: the text a key typed or deleted, else how the selection
// changed (voiceOverSelection), else the text the caret passed (the line
// arrived on, for a move by line). A password field says nothing; typing in
// it plays a sound (voiceOverSecureEcho).
func voiceOverEcho(v voSpeech, line bool, before, after fieldCaret) []string {
	return voiceOverEchoMarked(v, line, before, after, nil)
}

// voiceOverEchoMarked is voiceOverEcho with misspelled, the spelling error
// runs over after's text (in runes): the text the caret passed, or the line
// it arrived on, has "misspelled" (or its tone) before a misspelled word
// when v's "When encountering a misspelled word" says so (votext.go).
func voiceOverEchoMarked(v voSpeech, line bool, before, after fieldCaret, misspelled []markRun) []string {
	if before.Protected || after.Protected {
		return voiceOverSecureEcho(v, before, after)
	}
	if before.Text != after.Text {
		return voiceOverEdit(v, before, after)
	}
	if before.Start == after.Start && before.End == after.End {
		return nil
	}
	if before.Start != before.End || after.Start != after.End {
		return voiceOverSelection(v, before, after)
	}
	text := []rune(after.Text)
	if line {
		lines := fieldLines(text, after.Wraps)
		ln := lines[fieldLineAt(lines, min(max(after.Start, 0), len(text)))]
		if l := string(text[ln.start:ln.end]); strings.TrimSpace(l) != "" {
			said := voIndentation(v.text, l)
			start := ln.start + len([]rune(l)) - len([]rune(strings.TrimLeftFunc(l, unicode.IsSpace)))
			end := ln.start + len([]rune(strings.TrimRightFunc(l, unicode.IsSpace)))
			if mark := voMisspelledMark(v.text); mark != "" && len(voClipRuns(misspelled, start, end)) > 0 {
				return append(said, voSplitTones(voMarkMisspelled(string(text[start:end]), voClipRuns(misspelled, start, end), mark))...)
			}
			return append(said, l)
		}
		return []string{"blank"}
	}
	lo, hi := min(before.Start, after.Start), max(before.Start, after.Start)
	lo, hi = min(max(lo, 0), len(text)), min(max(hi, 0), len(text))
	if v.text.cursor == preset.VoiceOverMovingCursorRight {
		return voRightOfCaret(v, text, after.Start, hi-lo, misspelled)
	}
	return voMarkedText(v, text, lo, hi, misspelled)
}

// voiceOverSecureEcho is VoiceOver's echo of a key in a password field:
// voSoundSecureCharacter for each character typed, nothing for a deletion,
// a caret move or a selection change, and nothing when v's "While typing
// speak" is Nothing (Apple doesn't say: low confidence). The field's text is
// masked, so what was typed is counted from the caret: from the start of
// the selection the key replaced to the caret after it.
func voiceOverSecureEcho(v voSpeech, before, after fieldCaret) []string {
	if before.Text == after.Text || after.Start != after.End || v.text.typing == preset.VoiceOverTypingNothing {
		return nil
	}
	var out []string
	for range after.Start - min(before.Start, before.End) {
		out = append(out, voSoundSecureCharacter)
	}
	return out
}

// voiceOverEdit is VoiceOver's echo of a change to the field's text, as
// Chromium's computeTextEdit gives it (the text between the common start and
// the common end): typing echoes the inserted text (as v's typing echo has
// it, for one character), deleting the deleted (unless v's Deleting Text is
// Play Tone or Do Nothing; at Speak after VoiceOver's own "deleting", an item
// of its wording that the text settings leave alone; at Change Pitch, the
// default, after the pitch marker voDeletePitch, "(lower pitch)").
func voiceOverEdit(v voSpeech, before, after fieldCaret) []string {
	p, inserted, deleted := voTextEdit(before.Text, after.Text)
	switch {
	case len(inserted) > 0 && voUTF16Len(inserted) == 1:
		return voiceOverTyped(v, []rune(after.Text), p, inserted[0])
	case len(inserted) > 0:
		// More than one UTF-16 unit, an emoji too: AXTextEditTypeInsert.
		return voiceOverText(v, inserted)
	case voDeleteTonePlayed(v.text):
		if len(deleted) == 0 {
			return nil
		}
		return []string{voDeleteTone}
	case !voSpeakDeleted(v.text):
		return nil
	case voSayDeleteWord(v.text):
		if said := voiceOverText(v, deleted); len(said) > 0 {
			return append([]string{voWords["deleting"]}, said...)
		}
		return nil
	case voDeletePitched(v.text):
		if said := voiceOverText(v, deleted); len(said) > 0 {
			return append([]string{voPitchItem(voDeletePitch)}, said...)
		}
		return nil
	}
	return voiceOverText(v, deleted)
}

// How a selection changed, as VoiceOver tells it (voiceOverSelectionWords).
const (
	voiceOverSelected   = iota // text added to it: extending
	voiceOverUnselected        // text taken out of it: shrinking
	voiceOverCollapsed         // all of it deselected by a plain arrow
)

// voiceOverSelectionWords is the word VoiceOver says after the text a
// selection change added or took out. Apple doesn't print them; they are
// what users hear (medium confidence; lower for collapsing).
var voiceOverSelectionWords = [...]string{
	voiceOverSelected:   "selected",
	voiceOverUnselected: "unselected",
	voiceOverCollapsed:  "unselected",
}

// voiceOverSelection is VoiceOver's echo of the selection going from
// before's to after's (the text unchanged), as it works it out from the old
// and new selected range Chromium gives it: the text newly selected, then
// "selected"; the text no longer selected, then "unselected" (a collapsed
// selection's, by voiceOverCollapsed). Each piece is said as voiceOverText
// has it, a single character by its name.
func voiceOverSelection(v voSpeech, before, after fieldCaret) []string {
	text := []rune(after.Text)
	clamp := func(n int) int { return min(max(n, 0), len(text)) }
	bs, be := clamp(before.Start), clamp(before.End)
	ns, ne := clamp(after.Start), clamp(after.End)
	// pieces is the text of [s, e) outside [xs, xe): before it and after it.
	pieces := func(s, e, xs, xe int) []string {
		if xs == xe {
			return voiceOverText(v, text[s:e])
		}
		var out []string
		if s < min(e, xs) {
			out = append(out, voiceOverText(v, text[s:min(e, xs)])...)
		}
		if max(s, xe) < e {
			out = append(out, voiceOverText(v, text[max(s, xe):e])...)
		}
		return out
	}
	var out []string
	if added := pieces(ns, ne, bs, be); len(added) > 0 {
		out = append(added, voiceOverSelectionWords[voiceOverSelected])
	}
	if removed := pieces(bs, be, ns, ne); len(removed) > 0 {
		word := voiceOverSelectionWords[voiceOverUnselected]
		if ns == ne {
			word = voiceOverSelectionWords[voiceOverCollapsed]
		}
		out = append(append(out, removed...), word)
	}
	return out
}

// voiceOverTyped is VoiceOver's typing echo of r, typed at offset at of text
// (the field's text now), as v's "While typing speak" has it. With
// Characters and Words (the default) a letter, mark or digit is spoken;
// anything else finishes the word before it, which is spoken, then r is
// named unless it is white space after a word. Characters speaks (names)
// every typed character and no word; Words only the finished word; Nothing
// nothing.
func voiceOverTyped(v voSpeech, text []rune, at int, r rune) []string {
	chars, words := voEchoCharacters(v.text), voEchoWords(v.text)
	char := func() []string { return voCapital(v.text, r, voiceOverCharName(v.lang, r)) }
	if voiceOverWordRune(r) {
		if !chars {
			return nil
		}
		return char()
	}
	start := at
	for start > 0 && voiceOverWordRune(text[start-1]) {
		start--
	}
	var out []string
	if words && start < at {
		out = append(out, string(text[start:at]))
	}
	if chars && (!words || start == at || !unicode.IsSpace(r)) {
		out = append(out, char()...)
	}
	return out
}

// voiceOverWordRune reports whether r is part of a word.
func voiceOverWordRune(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsMark(r) || unicode.IsNumber(r)
}

// voiceOverText is text inserted, deleted or passed, as VoiceOver says it:
// one character by its name ("cap" before a capital when v speaks capitals
// so), more as they are (trimmed) at v's punctuation setting, white space
// alone by its first character's name (two or more spaces as v's "Repeated
// spaces" has them: "4 spaces", a tone).
func voiceOverText(v voSpeech, text []rune) []string {
	switch {
	case len(text) == 0:
		return nil
	case len(text) == 1:
		return voCapital(v.text, text[0], voiceOverCharName(v.lang, text[0]))
	}
	if s := strings.TrimSpace(string(text)); s != "" {
		return []string{s}
	}
	if !strings.ContainsFunc(string(text), func(r rune) bool { return !voSpaceRune(r) }) {
		// Spaces alone, as "Repeated spaces" has them (votext.go).
		switch v.text.repeatedSpaces {
		case preset.VoiceOverRepeatedSpacesCount:
			return []string{voCountOf(len(text), "space", "spaces")}
		case preset.VoiceOverRepeatedSpacesPlayTone:
			return []string{voSpacesTone}
		}
	}
	return []string{voiceOverCharName(v.lang, text[0])}
}

// voiceOverCharName is character r as VoiceOver speaks it in lang: white
// space, punctuation and keyboard and math symbols by name (voSymbols),
// anything else as itself.
func voiceOverCharName(lang preset.Language, r rune) string {
	switch r {
	case ' ', '\u00a0':
		return "space"
	case '\n', '\r':
		return "new line"
	case '\t':
		return "tab"
	}
	if name, ok := voSymbolName(lang, r); ok {
		return name
	}
	return string(r)
}

// voiceOverWordText is a word (or selected text) read as voiceOverText says
// it, but without the phonetic word: that goes only on a character read as
// such, and a one-letter word ("a") isn't one.
func voiceOverWordText(v voSpeech, text []rune) []string {
	v.text.phonetic = false
	return voiceOverText(v, text)
}

// voEchoMark is where VoiceOver's echo of a key in a field stands in a.said
// (from, to), and the node of the field it was for.
type voEchoMark struct {
	from, to, node int
}

// voEchoAfterChange puts VoiceOver's echo of the last key (a.voEcho) after
// its speech for fe, still focused, spoken from a.said[from] on, when fe is
// an editable combo box the key expanded or collapsed
// (preset.VoiceOverComboBoxChange) and that speech comes right after the
// echo: real VoiceOver with Chrome says "expanded", "list box",
// "Countries", "4 items", then the typed "c"; and for Enter on an
// option, the combo box read again and "collapsed", then the value's echo
// "Chile". The echo is VoiceOver's alone, so NVDA's order is unchanged. It
// returns where the speech for fe starts now. The mark is forgotten once
// focus moves or something is said for the focus; a focus change that says
// nothing keeps it. Call it with a.mu held. prev is where focus was, voFrom
// where VoiceOver's speech starts (from, but after NVDA's for a component's
// inner element).
func voEchoAfterChange(a *announcer, fe, prev *preset.FocusedElement, from, voFrom int, moved bool) int {
	m := a.voEcho
	if m == nil || (!moved && len(a.said) == from) {
		return from
	}
	a.voEcho = nil
	if moved || m.to != from || m.from > m.to || m.node != fe.NodeID || len(a.said) <= from ||
		!preset.VoiceOverComboBoxChange(preset.VoiceOverFocus(fe), preset.VoiceOverFocus(prev)) ||
		!slices.ContainsFunc(a.said[voFrom:], func(it preset.Announcement) bool { return it.VoiceOver }) {
		return from
	}
	echo := slices.Clone(a.said[m.from:m.to])
	a.said = append(slices.Delete(a.said, m.from, m.to), echo...)
	return m.from
}
