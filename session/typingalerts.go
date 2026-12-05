package session

import (
	"strings"
	"unicode"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/nvdalocale"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// NVDA's sounds for typing (its keyboard settings), and the Caps Lock state
// one of them depends on:
//
//   - Caps Lock: a CapsLock press that reaches the page (NVDA's modifier is
//     Insert, so CapsLock is Windows' toggle key) turns it on or off, and
//     NVDA says so ("caps lock on"; KeyboardInputGesture._reportToggleKey,
//     not in sleep mode). While it is on, a letter key types the other case,
//     as Windows has it: "a" types "A", Shift+a "a".
//   - beepForLowercaseWithCapslock: a lowercase letter typed while Caps Lock
//     is on beeps (NVDAObject.event_typedCharacter's tones.beep(3000, 40)),
//     "(sound: lowercase with caps lock beep)".
//   - alertForSpellingErrors: in an editable field, a space or punctuation
//     typed after a word whose last character has a spelling error marker
//     plays NVDA's textError sound, "(sound: text error)"
//     (EditableTextBase.event_typedCharacter, _reportErrorInPreviousWord),
//     when reportSpellingErrors2 isn't off (here: ReportSpellingErrors on)
//     and not in the off and on-demand speech modes. The marker is a CSS
//     spelling-error highlight, as NVDA+F reports it (see textmarks.go): a
//     text field's own text (an <input>'s, a <textarea>'s) can't have one,
//     so only a rich text editor's does.
//
// None of it is VoiceOver's.

// lowercaseCapsBeep and textErrorSound are how the transcript records the
// two sounds.
const (
	lowercaseCapsBeep = "(sound: lowercase with caps lock beep)"
	textErrorSound    = "(sound: text error)"
)

// toggleCapsLock turns Caps Lock on or off, for a CapsLock press that reached
// the page, and has NVDA say its new state, as NVDA reports a toggle key.
func toggleCapsLock(b *Browser) {
	a := b.announcer
	if a == nil {
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.nvda == nil {
		a.nvda = nvdaOf(b)
	}
	st := a.nvda
	st.capsLock = !st.capsLock
	if modeOf(st) == action.NVDAModeSleep {
		return
	}
	state := "off"
	if st.capsLock {
		state = "on"
	}
	loc := localeOf(a)
	sayNVDA(a, nvdalocale.T(loc, "", "caps lock")+" "+nvdalocale.T(loc, "", state))
}

// isCapsLockKey reports whether key is a CapsLock press on its own.
func isCapsLockKey(key string) bool {
	k := parseKey(key)
	return k.base == "CapsLock" && !k.shift && !k.ctrl && !k.alt && !k.meta && !k.nvda
}

// capsLockKey is the key that types what key types with Caps Lock on: a
// letter key (with Shift at most) types the other case.
func capsLockKey(b *Browser, key string) string {
	a := b.announcer
	if a == nil {
		return key
	}
	a.mu.Lock()
	on := a.nvda != nil && a.nvda.capsLock
	a.mu.Unlock()
	if !on {
		return key
	}
	k := parseKey(key)
	r := []rune(k.base)
	if len(r) != 1 || !unicode.IsLetter(r[0]) || k.ctrl || k.alt || k.meta || k.nvda {
		return key
	}
	if k.shift {
		return strings.ToLower(k.base)
	}
	return strings.ToUpper(k.base)
}

// lowercaseWithCapsLock is NVDA's beep for typed character r, a lowercase
// letter typed while Caps Lock is on, with beepForLowercaseWithCapslock.
func lowercaseWithCapsLock(a *announcer, r rune) {
	st := a.nvda
	if st != nil && st.capsLock && unicode.IsLower(r) && nvdaSettingsOf(st).BeepForLowercaseWithCapsLock {
		sayNVDA(a, lowercaseCapsBeep)
	}
}

// endsWord reports whether NVDA takes typed character r as the end of a
// word it checks for a spelling error: white space, or a printable
// character that isn't a letter, an apostrophe or Delete.
func endsWord(r rune) bool {
	return unicode.IsSpace(r) || (r >= ' ' && r != '\'' && r != 0x7f && !unicode.IsLetter(r))
}

// spellingErrorBeforeCaretJS reports whether the focused rich text editor's
// character two before its caret (the last of the word the character just
// typed ended) is under a spelling-error highlight and not also a
// grammar-error one (Chromium's "spelling,grammar", which NVDA doesn't
// read).
const spellingErrorBeforeCaretJS = `function () {
  const el = this;
  if (!el.isContentEditable) return false;
  let hs;
  try { hs = [...CSS.highlights.values()]; } catch (e) { return false; }
  if (!hs.length) return false;
  const doc = el.ownerDocument, sel = doc.getSelection();
  if (!sel || !sel.rangeCount || !el.contains(sel.focusNode)) return false;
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
  if (last.length < 2) return false;
  const [n, i] = last[0];
  let spelling = false, grammar = false;
  for (const h of hs) {
    for (const hr of h) {
      try {
        const r = doc.createRange();
        r.setStart(hr.startContainer, hr.startOffset);
        r.setEnd(hr.endContainer, hr.endOffset);
        if (r.comparePoint(n, i) === -1 || r.comparePoint(n, i + 1) === 1) continue;
      } catch (e) { continue; }
      if (h.type === 'spelling-error') spelling = true;
      else if (h.type === 'grammar-error') grammar = true;
    }
  }
  return spelling && !grammar;
}`

// spellingErrorAlert plays NVDA's error sound after typed character r, which
// reached the focused field, when r ends a word whose last character is a
// spelling error (see above). Call it with a.mu held.
func spellingErrorAlert(a *announcer, r rune) {
	st := a.nvda
	if st == nil || !endsWord(r) || !nvdaEditing(a) {
		return
	}
	set := nvdaSettingsOf(st)
	if !set.AlertForSpellingErrors || !set.ReportSpellingErrors {
		return
	}
	if mode := speechOf(st); mode == preset.NVDASpeechOff || mode == preset.NVDASpeechOnDemand {
		return
	}
	var spelling bool
	err := callOnFocus(a, spellingErrorBeforeCaretJS, &spelling)
	a.cdp.Send("Runtime.releaseObjectGroup", map[string]any{"objectGroup": reportGroup}) //nolint:errcheck // best-effort cleanup
	if err != nil || !spelling {
		return
	}
	sayNVDA(a, textErrorSound)
}
