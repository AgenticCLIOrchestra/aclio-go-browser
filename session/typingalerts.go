package session

import (
	"unicode"

	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// NVDA's sounds for typing (its keyboard settings):
//
//   - beepForLowercaseWithCapslock: a lowercase letter typed while Caps Lock
//     is on beeps (NVDAObject.event_typedCharacter's tones.beep(3000, 40)),
//     "(sound: lowercase with caps lock beep)"; see togglekeys.go for Caps
//     Lock, lowercaseBeep for the beep.
//   - alertForSpellingErrors: in an editable field, a space or punctuation
//     typed after a word whose last character has a spelling error marker
//     plays NVDA's textError sound, "(sound: text error)"
//     (EditableTextBase.event_typedCharacter, _reportErrorInPreviousWord),
//     when reportSpellingErrors2 isn't off (here: ReportSpellingErrors on,
//     whatever its SpellingErrorReport: speech, sound or braille)
//     and not in the off and on-demand speech modes. The marker is a CSS
//     spelling-error highlight, as NVDA+F reports it (see textmarks.go),
//     which only a rich text editor's text can have, or Chrome's own spell
//     checker's (spellcheck.go), which marks the word as the caret leaves
//     it, in a plain <input> or <textarea> too.
//
// None of it is VoiceOver's.

// lowercaseCapsBeep and textErrorSound are how the transcript records the
// two sounds.
const (
	lowercaseCapsBeep = "(sound: lowercase with caps lock beep)"
	textErrorSound    = preset.NVDATextErrorSound // "(sound: text error)"
)

// endsWord reports whether NVDA takes typed character r as the end of a
// word it checks for a spelling error: white space, or a printable
// character that isn't a letter, an apostrophe or Delete.
func endsWord(r rune) bool {
	return unicode.IsSpace(r) || (r >= ' ' && r != '\'' && r != 0x7f && !unicode.IsLetter(r))
}

// spellingErrorBeforeCaretJS finds, in the focused field, the character two
// before its caret (the last of the word the character just typed ended):
// whether it is under the page's spelling-error highlight (hl) and a
// grammar-error one (grammar; both: Chromium's "spelling,grammar", which
// NVDA doesn't read), and, for Chrome's spell checker (spellcheck.go),
// whether it checks the text there (spell) and the text before the
// character that ended the word (before; in a contenteditable, its text
// node's). A text field's own text (an <input>'s, a <textarea>'s) is in its
// user agent shadow tree, out of the page's highlights' reach: only
// Chrome's markers are over it.
const spellingErrorBeforeCaretJS = `function () {
  const el = this;
  const res = { hl: false, grammar: false, spell: false, before: '', after: '' };
  if (el instanceof HTMLInputElement || el instanceof HTMLTextAreaElement) {
    const st = (` + spellFieldJS + `)(el);
    let caret = -1;
    try { if (el.selectionStart === el.selectionEnd) caret = el.selectionEnd; } catch (e) {}
    if (caret < 2) return res;
    res.spell = st.on;
    res.before = el.value.slice(0, caret - 1);
    res.after = el.value.slice(caret - 1);
    return res;
  }
  if (!el.isContentEditable) return res;
  const doc = el.ownerDocument, sel = doc.getSelection();
  if (!sel || !sel.rangeCount || !el.contains(sel.focusNode)) return res;
  if (sel.isCollapsed && sel.focusNode.nodeType === 3 && sel.focusOffset >= 2) {
    const p = sel.focusNode.parentElement;
    res.spell = (` + spellFieldJS + `)(el).on && !!p && p.isContentEditable && p.spellcheck;
    res.before = sel.focusNode.data.slice(0, sel.focusOffset - 1);
    res.after = sel.focusNode.data.slice(sel.focusOffset - 1);
  }
  let hs;
  try { hs = [...CSS.highlights.values()]; } catch (e) { return res; }
  if (!hs.length) return res;
  const upTo = doc.createRange();
  upTo.selectNodeContents(el);
  upTo.setEnd(sel.focusNode, sel.focusOffset);
  const last = [];
  const w = doc.createTreeWalker(el, NodeFilter.SHOW_TEXT);
  for (let n = w.nextNode(); n; n = w.nextNode()) {
    if (!upTo.intersectsNode(n)) break;
    const end = n === upTo.endContainer ? upTo.endOffset : n.data.length;
    for (let i = Math.max(0, end - 2); i < end; i++) { last.push([n, i]); if (last.length > 2) last.shift(); }
  }
  if (last.length < 2) return res;
  const [n, i] = last[0];
  for (const h of hs) {
    for (const hr of h) {
      try {
        const r = doc.createRange();
        r.setStart(hr.startContainer, hr.startOffset);
        r.setEnd(hr.endContainer, hr.endOffset);
        if (r.comparePoint(n, i) === -1 || r.comparePoint(n, i + 1) === 1) continue;
      } catch (e) { continue; }
      if (h.type === 'spelling-error') res.hl = true;
      else if (h.type === 'grammar-error') res.grammar = true;
    }
  }
  return res;
}`

// spellingErrorAlert plays NVDA's error sound after typed character r, which
// reached the focused field, when r ends a word whose last character is a
// spelling error (see above): under the page's spelling-error highlight or
// Chrome's spelling marker, which it has set now the caret has left the
// word, and not also under a grammar error. Call it with a.mu held.
func spellingErrorAlert(a *announcer, r rune) {
	st := a.nvda
	if st == nil || !endsWord(r) || !nvdaEditing(a) {
		return
	}
	set := nvdaSettingsOf(st)
	if _, _, on := preset.NVDASpellingErrorsOf(set); !set.AlertForSpellingErrors || !on {
		return
	}
	if mode := speechOf(st); mode == preset.NVDASpeechOff || mode == preset.NVDASpeechOnDemand {
		return
	}
	var res struct {
		HL      bool   `json:"hl"`
		Grammar bool   `json:"grammar"`
		Spell   bool   `json:"spell"`
		Before  string `json:"before"`
		After   string `json:"after"`
	}
	err := callOnFocus(a, spellingErrorBeforeCaretJS, &res)
	a.cdp.Send("Runtime.releaseObjectGroup", map[string]any{"objectGroup": reportGroup}) //nolint:errcheck // best-effort cleanup
	if err != nil {
		return
	}
	spelling := res.HL || (browserSpellOn(a) && res.Spell && !(a.last != nil && a.last.Protected) && misspelledBefore(res.Before, res.After))
	if !spelling || res.Grammar {
		return
	}
	sayNVDA(a, textErrorSound)
}
