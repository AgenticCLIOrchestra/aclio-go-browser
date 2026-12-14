package session

import (
	"encoding/json"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/engine"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
	"github.com/mxschmitt/playwright-go"
)

// Chrome's datalist suggestion popup: the autofill popup Chrome shows under
// an <input list> (a text, search, URL, telephone, email or number field
// whose list attribute names a <datalist>), drawn outside the page, which
// the simulated screen readers, following the page, wouldn't hear.
//
// datalistJS, installed for Chromium, makes the page behave as Chrome's
// popup has it:
//   - Its suggestions are HTMLInputElement::FilteredDataListOptions: the
//     <datalist>'s options with a value, not disabled, each word of the
//     field's text (case folded; for <input type=email multiple> its last
//     address) found in the option's value or label, white space removed,
//     in order. A row is the value, then the label when it differs
//     (form_autofill_util.cc's GetDataListOptions; the row's accessible
//     name, GetVoiceOverStringFromSuggestion, joins them with a space).
//   - Arrow Down or Up in the field, its caret at the end with nothing
//     selected and the page not cancelling the key (AutofillAgent::
//     TextFieldDidReceiveKeyDown, RequiresCaretAtEnd), opens it with its
//     first suggestion selected (ShouldAutofillPopupAutoselectFirstSuggestion:
//     kTextFieldDidReceiveKeyDown); the key reaches the page first. Typing or
//     deleting with the caret at the end (kTextFieldValueChanged) opens or
//     updates it with nothing selected, and closes it when the field is empty
//     or nothing matches; so does a click in the field
//     (kFormControlElementClicked, empty field too). No suggestion: no popup.
//   - While it is open, the keys it handles never reach the page (Chrome's
//     key press callback takes them before the renderer, and the key's
//     char and key up with it): Arrow Down and Up move the selection,
//     wrapping (PopupViewViews::SelectNextRow / SelectPreviousRow), Page Up
//     and Page Down select the first and last suggestion, Escape closes it,
//     Enter (no modifier) with a suggestion selected chooses it
//     (PopupRowView::HandleKeyPressEvent). Tab with one selected chooses it
//     and still reaches the page. Every other key, and Enter with nothing
//     selected, goes to the page as before.
//   - Choosing fills the field as AutofillAgent::AcceptDataListSuggestion
//     does (an email list's last address replaced, its leading white space
//     kept) through WebFormControlElement::SetAutofillValue: a bubbling
//     keydown Event, the value set (the caret at its end), input, change,
//     then a keyup Event, as the page sees them. That change event noting
//     the text as of the last change, leaving the field fires no second
//     one unless the text changed since.
//   - Focus leaving the field, or a click elsewhere, closes it.
//
// What NVDA hears (low to medium confidence: read from Chromium's and NVDA's
// code, not heard). The popup is a views list box (PopupViewViews,
// kListBox, unnamed); each row a kListBoxOption named as above, with its
// position among the suggestions (ComputePositionInSet). Selecting a row
// (PopupRowView::SetSelectedCell) gives it the popup focus override
// (PopupBaseView::NotifyAXSelection) and then marks it selected, whose
// kSelection event AXPlatformNodeWin turns into a focus event, the row
// being a list item focused in a single-selection list box. So NVDA's focus
// moves to the row: the first time, focus enters the list ("list",
// event_focusEntered: its rows' parent row view is a list item, not a
// presentable focus ancestor), then the suggestion as a focused list item:
// its name and "N of M" (the list item role is silent on focus, and its
// selected state dropped). Each move after says the new row the same way.
// Nothing is heard while nothing has been selected. When the popup closes
// after a row was selected (Escape, a suggestion chosen, the text emptied),
// Chrome ends the focus override and fires a focus event on the field
// (FireFocusAfterMenuClose): NVDA's focus comes back to the document, which
// it speaks as when Chrome's context menu closes (returnToDocument), the
// field with its new value; Tab choosing a suggestion moves focus on at
// once, and NVDA, its focus events coalescing (the last wins), hears only
// the next element. The caret script of the Arrow Down that opened the
// popup says nothing (_caretScriptPostMovedHelper returns with a focus
// event pending). While NVDA's focus is on a row, changes to the
// field are not to NVDA's focus (menuHeld), so it says nothing of them;
// focus moving elsewhere is heard as usual. The page's own focus never
// leaves the field.
//
// VoiceOver is unchanged: it hears nothing of the popup, as before (Chrome's
// Mac popup isn't modelled). The page behaving as Chrome does (keys the
// popup takes, a suggestion filling the field) is the same whichever
// reader listens, the browser being the same.

// emulateDatalists reports whether Open installs datalistJS for Chromium.
var emulateDatalists = true

const datalistJS = `(() => {
  const KEY = Symbol.for('aclio.datalist');
  if (window[KEY]) return;
  // The <input> types Chrome's autofill agent shows suggestions for
  // (form_util::IsTextInput): text fields with a datalist.
  const TEXT = ['text', 'search', 'url', 'tel', 'email', 'number'];
  const isField = (el) => el instanceof HTMLInputElement && TEXT.includes(el.type) &&
    el.list instanceof HTMLDataListElement && !el.matches(':disabled') && !el.readOnly;
  // squash is FoldCase and RemoveCharacters(IsWhitespace).
  const squash = (s) => s.toLowerCase().replace(/\s+/g, '');
  // words are the word-like segments of s (Blink's word break iterator).
  const words = (s) => {
    if (typeof Intl !== 'undefined' && Intl.Segmenter) {
      return [...new Intl.Segmenter(undefined, { granularity: 'word' }).segment(s)].filter((x) => x.isWordLike).map((x) => x.segment);
    }
    return s.split(/[^\p{L}\p{N}_]+/u).filter(Boolean);
  };
  // suggestions is HTMLInputElement::FilteredDataListOptions, as rows.
  const suggestions = (el) => {
    let v = el.value;
    if (el.multiple && el.type === 'email') {
      const parts = v.split(',').filter((p) => p.length);
      if (parts.length) v = parts[parts.length - 1].trim();
    }
    const ws = words(v.toLowerCase());
    const out = [];
    for (const o of el.list.options) {
      if (!o.value || o.matches(':disabled')) continue;
      const val = squash(o.value), lab = squash(o.label);
      if (!ws.every((w) => val.includes(w) || lab.includes(w))) continue;
      out.push({ value: o.value, label: o.label !== o.value ? o.label : '' });
    }
    return out;
  };
  const caretAtEnd = (el) => {
    if (el.selectionStart === null) return true; // a number field has none
    return el.selectionStart === el.selectionEnd && el.selectionEnd === el.value.length;
  };
  // tell has the announcer queue it for NVDA (datalist.go).
  const tell = (op, el, s) => {
    const f = window[Symbol.for('aclio.datalistNVDA')];
    if (f) f(op, el, s);
  };

  // The open popup: its field, rows and selected row (-1: none).
  let open = null;
  // swallow: the popup took the last key down; its char and key up go too.
  let swallow = false;
  const live = () => {
    if (open && (!open.el.isConnected || !open.el.matches(':focus'))) open = null;
    return open;
  };
  const show = (el, autoselect) => {
    const items = suggestions(el);
    if (!items.length) { hide(true); return; }
    open = { el, items, sel: -1 };
    if (autoselect) select(0);
  };
  const select = (i) => {
    open.sel = i;
    const it = open.items[i];
    tell('select', open.el, { name: it.label ? it.value + ' ' + it.label : it.value, pos: i + 1, size: open.items.length });
  };
  // hide closes the popup; heard says NVDA hears it (focus back on the
  // field), not when focus is leaving anyway.
  const hide = (heard) => {
    if (!open) return;
    const el = open.el;
    open = null;
    if (heard) tell('close', el);
  };
  const setValue = Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, 'value').set;
  const accept = (heard) => {
    const { el, items, sel } = open;
    const v = items[sel].value;
    hide(heard); // the popup hides, its focus event first; the renderer fills after
    let nv = v;
    if (el.multiple && el.type === 'email') {
      const parts = el.value.split(',');
      parts[parts.length - 1] = parts[parts.length - 1].match(/^\s*/)[0] + v;
      nv = parts.join(',');
    }
    el.dispatchEvent(new Event('keydown', { bubbles: true }));
    setValue.call(el, nv);
    el.dispatchEvent(new Event('input', { bubbles: true }));
    el.dispatchEvent(new Event('change', { bubbles: true }));
    el.dispatchEvent(new Event('keyup', { bubbles: true }));
    filled = { el, value: el.value };
  };
  // filled is the field a suggestion filled last, and its value then: Blink
  // dispatching that change event (DispatchFormControlChangeEvent) notes the
  // text as of the last change, so leaving the field fires none unless the
  // text differs from it by then.
  let filled = null;
  window.addEventListener('change', (e) => {
    if (!e.isTrusted || !filled || e.target !== filled.el) return;
    const f = filled;
    filled = null;
    if (f.el.value === f.value) e.stopImmediatePropagation();
  }, true);

  // While it is open, the keys it handles, before the page.
  window.addEventListener('keydown', (e) => {
    if (!(e instanceof KeyboardEvent)) return;
    swallow = false;
    if (!live()) return;
    const n = open.items.length;
    const anyMod = e.ctrlKey || e.altKey || e.metaKey || e.shiftKey;
    let handled = true;
    switch (e.key) {
      case 'ArrowDown': select(open.sel < 0 ? 0 : (open.sel + 1) % n); break;
      case 'ArrowUp': select(open.sel < 0 ? n - 1 : (open.sel - 1 + n) % n); break;
      case 'PageUp': select(0); break;
      case 'PageDown': select(n - 1); break;
      case 'Escape': hide(true); break;
      case 'Enter':
        if (open.sel >= 0 && !anyMod) accept(true);
        else handled = false;
        break;
      case 'Tab':
        if (open.sel >= 0 && !(e.ctrlKey || e.altKey || e.metaKey)) accept(false); // focus moves on at once: NVDA's focus events coalesce, the last wins
        handled = false;
        break;
      default: handled = false;
    }
    if (!handled) return;
    e.preventDefault();
    e.stopImmediatePropagation();
    swallow = true;
  }, true);
  for (const t of ['keypress', 'keyup']) {
    window.addEventListener(t, (e) => {
      if (!swallow || !(e instanceof KeyboardEvent)) return;
      e.preventDefault();
      e.stopImmediatePropagation();
      if (t === 'keyup') swallow = false;
    }, true);
  }
  // Closed, after the page's own listeners: Arrow Down or Up opens it.
  window.addEventListener('keydown', (e) => {
    if (!(e instanceof KeyboardEvent) || live() || e.defaultPrevented) return;
    if (e.key !== 'ArrowDown' && e.key !== 'ArrowUp') return;
    const el = e.composedPath()[0];
    if (!isField(el) || !el.matches(':focus') || !caretAtEnd(el)) return;
    show(el, true);
  });
  // Typing or deleting opens or updates it, or closes it.
  document.addEventListener('input', (e) => {
    if (!e.isTrusted) return;
    const el = e.composedPath()[0];
    if (!isField(el) || !el.matches(':focus')) return;
    if (!el.value || !caretAtEnd(el)) { hide(true); return; }
    show(el, false);
  }, true);
  // A click elsewhere closes it; a click in the field opens it.
  window.addEventListener('mousedown', (e) => {
    if (live() && e.composedPath()[0] !== open.el) hide(true);
  }, true);
  window.addEventListener('click', (e) => {
    if (e.button !== 0 || e.defaultPrevented) return;
    const el = e.composedPath()[0];
    if (!isField(el) || !el.matches(':focus') || (live() && open.el === el)) return;
    show(el, false);
  });
  window.addEventListener('focusout', (e) => {
    if (open && e.composedPath()[0] === open.el) hide(false);
  }, true);
  window[KEY] = {
    // state is the open popup: its rows and selected row, else null.
    state: () => (live() ? { rows: open.items.map((it) => (it.label ? it.value + ' ' + it.label : it.value)), selected: open.sel } : null),
  };
})()`

// installDatalists installs datalistJS on b's pages when b is Chromium.
func installDatalists(b *Browser) error {
	if b.engine != engine.Chromium || !emulateDatalists {
		return nil
	}
	script := datalistJS
	return b.context.AddInitScript(playwright.Script{Content: &script})
}

// datalistNodeAt is the NodeID of the popup's row at position 1; the row at
// position n is datalistNodeAt - n + 1 (not a DOM node).
const datalistNodeAt = -1000

// datalistEntry is a datalist entry from the page (announcerJS): a row
// selected (its name and position) or the popup closing, for the field
// with id ID in the page's batches.
type datalistEntry struct {
	Op   string `json:"op"`
	ID   int    `json:"id"`
	Name string `json:"name"`
	Pos  int    `json:"pos"`
	Size int    `json:"size"`
}

// datalistHeld reports whether NVDA's focus is on a row of Chrome's
// datalist popup, the page's focus staying on its field.
func datalistHeld(a *announcer) bool {
	return a.nvdaDatalist != nil && a.last == a.nvdaDatalist
}

// datalistChanged handles the page's datalist entry data, from src's
// document; inFrame adds the frame's context to an element of it.
func datalistChanged(a *announcer, src queueSource, data string, inFrame func(*preset.FocusedElement)) {
	var e datalistEntry
	if json.Unmarshal([]byte(data), &e) != nil || a.nvda == nil {
		return
	}
	switch e.Op {
	case "select":
		datalistSelectNVDA(a, e)
	case "close":
		datalistCloseNVDA(a, src, e, inFrame)
	}
}

// datalistRow is the popup's selected row as NVDA sees it: a list item in
// the unnamed list box, with its position among the suggestions.
func datalistRow(e datalistEntry) *preset.FocusedElement {
	role, name, pos, size, selected := "option", e.Name, e.Pos, e.Size, true
	return &preset.FocusedElement{
		Role: &role, Name: &name, PosInSet: &pos, SetSize: &size,
		NVDAPosInSet: pos, NVDASetSize: size,
		AXState: preset.AXState{Selected: &selected},
		NodeID:  datalistNodeAt - pos + 1,
		Context: []preset.ContextItem{{Role: "listbox"}},
	}
}

// datalistSelectNVDA moves NVDA's focus to the row e selected, and speaks
// it: as focus entering the list from the field the first time, as focus
// moving between its rows after. VoiceOver goes on from the field as it
// last heard of it.
func datalistSelectNVDA(a *announcer, e datalistEntry) {
	if modeOf(a.nvda) == action.NVDAModeSleep {
		return
	}
	fe := datalistRow(e)
	if !datalistHeld(a) {
		if a.voFor == nil || a.voFor != a.last {
			a.voLast = a.last
		}
		a.last = nil // focus enters the popup's list from outside it
	}
	sayFocusNVDA(a, fe)
	a.last, a.voFor, a.nvdaDatalist = fe, fe, fe
}

// datalistCloseNVDA is Chrome's focus event on the field (e.ID) as the
// popup closes with NVDA's focus on one of its rows: NVDA's focus comes back
// to the document, spoken as returnToDocument has it.
func datalistCloseNVDA(a *announcer, src queueSource, e datalistEntry, inFrame func(*preset.FocusedElement)) {
	if !datalistHeld(a) {
		a.nvdaDatalist = nil
		return
	}
	a.nvdaDatalist = nil
	obj := liveNodeObject(a, src, e.ID)
	if obj == "" {
		return
	}
	fe, err := focusedOf(a.cdp, obj)
	if err != nil || fe == nil {
		return
	}
	inFrame(fe)
	// VoiceOver goes on from the field as it last heard of it (a.voLast).
	a.last, a.voFor = fe, fe
	if buf, err := vbufFor(a); err == nil {
		returnToDocument(a, buf)
	}
}
