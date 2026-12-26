package session

import (
	"strconv"

	"github.com/agenticcliorchestra/aclio-go-browser/engine"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
	"github.com/mxschmitt/playwright-go"
)

// Native <select> dropdowns. A native <select>'s dropdown is drawn outside
// the page, so the simulated screen readers, which follow the page, don't
// hear it, where real ones read it. On macOS it is worse: Chromium shows it
// as a native macOS menu, which ArrowUp / ArrowDown, Space, F4 and Alt+arrows
// open instead of changing the value (LayoutThemeMac::PopsMenuByArrowKeys;
// Enter doesn't open it, PopsMenuByReturnKey being false, and Home / End and
// Page Up / Page Down do nothing), the value changing only when an option is
// chosen there, and which, in an automated browser, isn't shown and gets none
// of the keys sent afterwards, so nothing is heard and nothing changes.
//
// selectMenuJS, installed for Chromium on every platform, makes a native
// single-choice <select> behave as Chromium's own does on Linux, key for key,
// as recorded in testdata/select_linux.golden: closed, the arrow keys, Home /
// End and Page Up / Page Down change the value (input, then change), and
// Space, Enter, F4 and Alt+ArrowDown / ArrowUp open the dropdown (as does a
// click); open, it takes every key (the page gets none): the arrow keys,
// Home / End, Page Up / Page Down and letters move the highlight, Enter,
// Escape, Tab (and Shift+Tab, focus staying put) and Alt+ArrowUp / ArrowDown
// choose the highlighted option and close it, Space does nothing; focus
// leaving or a click closes it unchanged. Opening and moving fire nothing on
// the page, as on Linux. Unlike Chromium's own dropdown, the screen readers
// hear it (see selectMenuView): opening, each highlighted option, closing;
// VoiceOver as the native macOS menu Chrome shows on a Mac. Closed, the
// arrow keys change the value for both readers, as on Windows, so NVDA
// hears what it does with Chrome there; VoiceOver hears the new option,
// where on a Mac the arrow keys open the menu (as Space does here) and the
// value stays, so its speech for them isn't a Mac's (one page can't do both).
//
// With Opts.MacSelectKeys (the preset's VoiceOverMacSelectKeys), a closed
// <select> takes Chromium's macOS keys instead (select_type.cc's
// MenuListSelectType with LayoutThemeMac): ArrowUp / ArrowDown (with or
// without Alt), Space and F4 open the dropdown, as Space does above, so
// VoiceOver says the menu's opening speech ("menu, 3 items, Medium,
// checkmark") and the value stays until an option is chosen in it.
// ArrowLeft / ArrowRight, Home / End and Page Up / Page Down don't touch the
// <select> (DefaultEventHandler's early return "for non spatial navigation
// mode Mac") and scroll as they do on an element that doesn't take them.
// Enter doesn't open it (PopsMenuByReturnKey is false) but submits its form
// implicitly, as SubmitImplicitly does: a click on the form's first enabled
// submit button, nothing without one, on the keypress so the page can cancel
// it. Letters still pick an option by type-ahead (the keypress path, left to
// Chromium). The open dropdown is the same. NVDA's feed then follows the page
// as on a Mac, where there is no NVDA.
//
// A customizable select (computed appearance base-select on the select and on
// its ::picker(select), Chrome 135 on) is left alone in both modes: its
// picker is the in-page popover on every platform, never a native menu
// (select_type.cc: IsAppearanceBasePicker, PickerIsPopover). Chromium's own
// keys open it (the arrow keys, Alt+arrows, F4 and Space; Enter only where
// PopsMenuByReturnKey), and opening moves focus to the selected option, so
// both readers hear the page's tree: the combo box, then the focused option
// in its list box. It never opens here, so selectMenuView never reports it
// open. A select with base-select on itself alone still gets the native
// popup, so it is emulated.

// emulateSelectMenus reports whether Open installs selectMenuJS for Chromium
// (unless Opts.NativeSelectMenus): on every platform, so the dropdown is
// heard the same everywhere. Tests turn it off to record Chromium's own
// behaviour on Linux.
var emulateSelectMenus = true

// selectMenuJS is a function of mac, Opts.MacSelectKeys: installSelectMenus
// calls it.
const selectMenuJS = `((mac) => {
  const KEY = Symbol.for('aclio.selectMenu');
  if (window[KEY]) return;
  // A customizable select: appearance base-select on the select and on its
  // ::picker(select), the only case where Chromium draws the picker in the
  // page (a select alone gets the native popup). Its own keys and picker run,
  // and the readers hear the page's tree. Asked at event time, as
  // stylesheets change.
  const customizable = (el) => getComputedStyle(el).appearance === 'base-select' && getComputedStyle(el, '::picker(select)').appearance === 'base-select';
  // A native single-choice <select> that can take keys, unless it is customizable.
  const isMenu = (el) => el instanceof HTMLSelectElement && !el.multiple && el.size <= 1 && !el.matches(':disabled') && !customizable(el);
  // items are the <select>'s list items, as Chromium counts them: options,
  // groups and separators, in order.
  const items = (el) => {
    const out = [];
    for (const c of el.children) {
      if (c.tagName === 'OPTGROUP') {
        out.push(c);
        for (const o of c.children) if (o.tagName === 'OPTION') out.push(o);
      } else if (c.tagName === 'OPTION' || c.tagName === 'HR') out.push(c);
    }
    return out;
  };
  const valid = (it) => it.tagName === 'OPTION' && !it.disabled && !(it.parentElement && it.parentElement.tagName === 'OPTGROUP' && it.parentElement.disabled);
  // nextValid is Chromium's HTMLSelectElement::NextValidOption: from item i,
  // in direction dir, the valid option skip items away, or the last valid one
  // before the edge; -1 when there is none.
  const nextValid = (list, i, dir, skip) => {
    let good = -1;
    for (i += dir; i >= 0 && i < list.length; i += dir) {
      skip--;
      if (valid(list[i])) { good = i; if (skip <= 0) break; }
    }
    return good;
  };
  // pageAway is NextSelectableOptionPageAway: a page of pageSize items away.
  const pageAway = (list, start, dir, pageSize) => {
    const edge = dir > 0 ? 0 : list.length - 1;
    return nextValid(list, edge, dir, pageSize + (dir > 0 ? start : edge - start));
  };
  // step is the item a navigation key moves to from cur (-1: none), with
  // pageSize items to a page; -1 when the key doesn't navigate or can't move.
  const step = (list, cur, key, pageSize) => {
    switch (key) {
      case 'ArrowDown': case 'ArrowRight': return nextValid(list, cur, 1, 1);
      case 'ArrowUp': case 'ArrowLeft': return nextValid(list, cur < 0 ? list.length : cur, -1, 1);
      case 'Home': return nextValid(list, -1, 1, 1);
      case 'End': return nextValid(list, list.length, -1, 1);
      case 'PageDown': return pageAway(list, cur, 1, pageSize);
      case 'PageUp': return pageAway(list, cur < 0 ? list.length : cur, -1, pageSize);
    }
    return -1;
  };
  const fire = (el) => {
    el.dispatchEvent(new Event('input', { bubbles: true, composed: true }));
    el.dispatchEvent(new Event('change', { bubbles: true }));
  };
  // choose selects opt, reporting whether that changed the value.
  const choose = (el, opt) => {
    if (!opt || opt.selected || !valid(opt) || !el.contains(opt)) return false;
    opt.selected = true;
    fire(el);
    return true;
  };
  // announce has the screen readers look at the focused element again (the
  // announcer, when one runs): the dropdown opened, moved or closed.
  const announce = () => {
    const f = window[Symbol.for('aclio.announceFocus')];
    if (f) f();
  };
  // submitImplicitly is Chromium's HTMLFormElement::SubmitImplicitly for a
  // <select> (no implicit submission trigger, so a disabled submit button is
  // skipped): a click on el's form's first enabled submit button.
  const submitImplicitly = (el) => {
    const f = el.form;
    if (!f) return;
    const first = [...document.querySelectorAll('button, input')]
      .find((c) => c.form === f && (c.type === 'submit' || c.type === 'image') && !c.matches(':disabled'));
    if (first) first.click();
  };
  // scrollFor scrolls as Chromium does for a key no element took, from el:
  // its nearest ancestor that can scroll that way, else the page; a line is
  // 40 pixels, a page seven eighths of the box.
  const scrollFor = (el, k) => {
    const horiz = k === 'ArrowLeft' || k === 'ArrowRight';
    const fwd = k === 'ArrowRight' || k === 'PageDown' || k === 'End';
    const root = document.scrollingElement;
    const can = (s) => {
      const st = getComputedStyle(s);
      if (s !== root && !/auto|scroll|overlay/.test(horiz ? st.overflowX : st.overflowY)) return false;
      const pos = horiz ? s.scrollLeft : s.scrollTop;
      const max = horiz ? s.scrollWidth - s.clientWidth : s.scrollHeight - s.clientHeight;
      return fwd ? pos < max - 0.5 : pos > 0.5;
    };
    let s = el.parentElement || el.getRootNode().host || null;
    while (s && s !== root && !can(s)) s = s.parentElement || s.getRootNode().host || null;
    if (!s) s = root;
    if (!s || !can(s)) return;
    const box = s === root ? (horiz ? innerWidth : innerHeight) : (horiz ? s.clientWidth : s.clientHeight);
    const size = horiz ? s.scrollWidth : s.scrollHeight;
    const d = (k === 'Home' || k === 'End' ? size : k.startsWith('Page') ? Math.max(box * 0.875, 1) : 40) * (fwd ? 1 : -1);
    s.scrollBy(horiz ? { left: d, behavior: 'instant' } : { top: d, behavior: 'instant' });
  };

  // The open dropdown: its <select> and highlighted option.
  let open = null;
  let typed = '', typedAt = 0;
  const openMenu = (el) => {
    const list = items(el);
    const cur = list.indexOf(el.selectedOptions[0]);
    open = { el, hi: list[cur >= 0 ? cur : nextValid(list, -1, 1, 1)] || null };
    typed = '';
    announce();
  };
  // close closes the dropdown, choosing the highlighted option if commit;
  // a change is announced through its events, anything else directly.
  const close = (commit) => {
    const o = open;
    open = null;
    if (!(commit && o.el.isConnected && choose(o.el, o.hi))) announce();
  };
  const live = () => {
    if (open && (!open.el.isConnected || !open.el.matches(':focus'))) open = null;
    return open;
  };
  // typeAhead moves the highlight to the option starting with what was
  // typed in the last second, or, typing one letter again, the next one.
  const typeAhead = (list, cur, ch) => {
    const now = Date.now();
    if (now - typedAt > 1000) typed = '';
    typedAt = now;
    typed += ch.toLowerCase();
    const same = [...typed].every((c) => c === typed[0]);
    const prefix = same ? typed[0] : typed;
    const from = same ? cur + 1 : Math.max(cur, 0);
    for (let n = 0; n < list.length; n++) {
      const i = (from + n) % list.length;
      if (valid(list[i]) && list[i].label.trim().toLowerCase().startsWith(prefix)) return i;
    }
    return -1;
  };
  const openKey = (e) => {
    const list = items(open.el);
    const cur = list.indexOf(open.hi);
    const k = e.key;
    if (k === 'Enter' || k === 'Escape' || k === 'Tab' || (e.altKey && (k === 'ArrowUp' || k === 'ArrowDown'))) {
      close(true);
      return;
    }
    if (e.ctrlKey || e.metaKey || e.altKey) return;
    let to = step(list, cur, k, 20); // the dropdown shows up to 20 rows
    if (to < 0 && k.length === 1 && k !== ' ') to = typeAhead(list, cur, k);
    if (to >= 0 && list[to] !== open.hi) {
      open.hi = list[to];
      announce();
    }
  };

  // While the dropdown is open, it takes every key: the page gets none.
  const capture = (e) => {
    if (!live()) return;
    e.preventDefault();
    e.stopImmediatePropagation();
    if (e.type === 'keydown') openKey(e);
  };
  for (const t of ['keydown', 'keypress', 'keyup']) window.addEventListener(t, capture, true);
  // Closed, after the page's own listeners (unless it handled the key): the
  // keys Linux's Chromium uses (macOS's, with mac) change the value or open
  // the dropdown, and none reaches Chromium's own dropdown (macOS's native
  // menu).
  window.addEventListener('keydown', (e) => {
    const el = e.composedPath()[0];
    if (open || e.defaultPrevented || !isMenu(el) || !el.matches(':focus') || e.ctrlKey || e.metaKey) return;
    const k = e.key;
    if (e.altKey) {
      if (k === 'ArrowDown' || k === 'ArrowUp') { e.preventDefault(); openMenu(el); }
      return;
    }
    if (mac) {
      if (k === 'ArrowDown' || k === 'ArrowUp' || k === ' ' || k === 'F4') { e.preventDefault(); openMenu(el); return; }
      if (k === 'Enter') return; // the keypress below, as Chromium's is
      if (['ArrowRight', 'ArrowLeft', 'Home', 'End', 'PageDown', 'PageUp'].includes(k)) { e.preventDefault(); scrollFor(el, k); }
      return;
    }
    if (k === 'Enter' || k === ' ' || k === 'F4') { e.preventDefault(); openMenu(el); return; }
    const list = items(el);
    const cur = list.indexOf(el.selectedOptions[0]);
    if (!['ArrowDown', 'ArrowRight', 'ArrowUp', 'ArrowLeft', 'Home', 'End', 'PageDown', 'PageUp'].includes(k)) return;
    e.preventDefault();
    const to = step(list, cur, k, 3); // a closed <select>'s page: Chromium's default list box size (4) less one
    if (to >= 0 && to !== cur) choose(el, list[to]);
  });
  // With mac, Enter on a closed <select> submits its form from the keypress,
  // after the page's listeners (which can cancel it), as Chromium does; the
  // keydown left it alone so the keypress happens.
  if (mac) {
    window.addEventListener('keypress', (e) => {
      const el = e.composedPath()[0];
      if (open || e.defaultPrevented || e.key !== 'Enter' || !isMenu(el) || !el.matches(':focus') || e.ctrlKey || e.metaKey || e.altKey) return;
      e.preventDefault();
      submitImplicitly(el);
    });
  }
  // A click opens the dropdown (focusing the <select>); a click while it is
  // open closes it unchanged.
  window.addEventListener('mousedown', (e) => {
    const el = e.composedPath()[0];
    if (live()) {
      const same = open.el === el;
      close(false);
      if (same) e.preventDefault();
      return;
    }
    if (e.button !== 0 || e.defaultPrevented || !isMenu(el)) return;
    e.preventDefault();
    el.focus();
    openMenu(el);
  });
  window.addEventListener('focusout', (e) => {
    if (open && e.composedPath()[0] === open.el) open = null;
  }, true);
  window[KEY] = {
    // toggle is the press of VoiceOver's default action on el, Blink's
    // AXMenuList::OnNativeClickAction: closed, its dropdown opens (el
    // taking focus, as a click gives); open, it closes unchanged. No mouse
    // or click event fires. False when el isn't an emulated <select>.
    toggle: (el) => {
      if (live() && open.el === el) { close(false); return true; }
      if (!isMenu(el)) return false;
      el.focus();
      openMenu(el);
      return true;
    },
    // option is the highlighted option while el's dropdown is open (its
    // label, its position among el's options, whether it is el's current
    // value or disabled, and the count of macOS menu items: options and
    // group labels, not separators), else null.
    option: (el) => {
      if (!live() || open.el !== el || !open.hi) return null;
      const opts = [...el.options];
      return {
        label: open.hi.label.trim(), index: opts.indexOf(open.hi), size: opts.length,
        checked: open.hi === el.selectedOptions[0], dimmed: !valid(open.hi),
        menuItems: items(el).filter((it) => it.tagName !== 'HR').length,
      };
    },
  };
})`

// installSelectMenus installs selectMenuJS on b's pages when b is Chromium,
// unless opts.NativeSelectMenus keeps Chromium's own dropdowns, with macOS's
// keys for a closed <select> when opts.MacSelectKeys.
func installSelectMenus(b *Browser, opts Opts) error {
	if b.engine != engine.Chromium || !emulateSelectMenus || opts.NativeSelectMenus {
		return nil
	}
	script := selectMenuJS + "(" + strconv.FormatBool(opts.MacSelectKeys) + ")"
	if err := b.context.AddInitScript(playwright.Script{Content: &script}); err != nil {
		return err
	}
	b.selectMenus = true
	return nil
}

// selectMenuView makes fe, the element with object id id, show its open
// dropdown to the screen readers: expanded, with the highlighted option as
// its active option (a selected option, with its position among the
// <select>'s options), as the option a screen reader reads in a native
// dropdown. NVDA then announces it with its active-descendant wording: on
// opening, the expanded state and the option; on moving, the option; on
// closing, the collapsed state (and the value, when it changed). VoiceOver
// reads it as the native macOS menu Chrome shows on a Mac
// (ActiveDescendant.VoiceOverSelectMenu): on opening, "menu", its count of
// items and the option; on moving, the option, with its checkmark when it
// is the current value; on closing, "Closing menu" and the <select>.
// Only a combo box can have one.
func selectMenuView(s playwright.CDPSession, id string, fe *preset.FocusedElement) error {
	if fe.Role == nil || *fe.Role != "combobox" {
		return nil
	}
	var res struct {
		Result struct {
			Value *struct {
				Label     string `json:"label"`
				Index     int    `json:"index"`
				Size      int    `json:"size"`
				Checked   bool   `json:"checked"`
				Dimmed    bool   `json:"dimmed"`
				MenuItems int    `json:"menuItems"`
			} `json:"value"`
		} `json:"result"`
	}
	if err := cdpSend(s, "Runtime.callFunctionOn", map[string]any{
		"objectId":            id,
		"functionDeclaration": `function () { const m = window[Symbol.for('aclio.selectMenu')]; return m ? m.option(this) : null; }`,
		"returnByValue":       true,
	}, &res); err != nil {
		return err
	}
	o := res.Result.Value
	if o == nil {
		return nil
	}
	expanded, selected, role, pos, size := true, true, "option", o.Index+1, o.Size
	fe.Expanded = &expanded
	fe.ActiveDescendant = &preset.ActiveDescendant{
		Role: &role, Name: &o.Label, PosInSet: &pos, SetSize: &size,
		// NVDA's too: Chromium counts a <select>'s options, all of them.
		NVDAPosInSet: pos, NVDASetSize: size,
		AXState: preset.AXState{Selected: &selected},
		NodeID:  -pos, // not a DOM node: tells one highlighted option from another
		// VoiceOver's alone: Chrome on macOS shows the dropdown as a native
		// menu, which VoiceOver reads as one.
		VoiceOverSelectMenu: &preset.SelectMenuItem{Checked: o.Checked, Dimmed: o.Dimmed, MenuItems: o.MenuItems},
	}
	return nil
}
