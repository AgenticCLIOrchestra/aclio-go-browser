package session

import (
	"encoding/json"

	"github.com/agenticcliorchestra/aclio-go-browser/engine"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
	"github.com/mxschmitt/playwright-go"
)

// The form popups Chrome draws itself, outside the page, which headless
// Chromium doesn't show: a text field's <datalist> suggestions, a date
// input's calendar and a time input's time picker. Like the <select>
// dropdown (selectmenu.go), formPopupJS emulates them in the page, key for
// key as Chrome on Windows has them, and the session lets NVDA hear them
// (formPopupView). The colour input's chooser, the Windows Color dialog, is
// colorchooser.go's; formPopupJS only notices it being asked for.
//
// <datalist> suggestions (Chrome's autofill popup,
// chrome/browser/ui/views/autofill/popup/, components/autofill): ArrowDown
// or ArrowUp in a text-like <input list> (text, search, url, tel, email,
// number; not disabled or read-only) opens it, after the page's listeners
// (AutofillAgent::TextFieldDidReceiveKeyDown, any modifier: Alt+ArrowDown
// too), when its options filtered by the field's text leave any
// (HTMLInputElement::FilteredDataListOptions: every word typed is in the
// option's value or label, case and spaces ignored; options with no value,
// and disabled ones, left out). The key still moves the caret. It opens with
// its first row highlighted (ChromeAutofillClient's
// ShouldAutofillPopupAutoselectFirstSuggestion for a key down). Open, it
// takes ArrowDown / ArrowUp (moving the highlight, wrapping round,
// PopupViewViews::SelectNextRow / SelectPreviousRow), Page Up / Page Down
// (the first and the last row), Escape (closing it) and Enter (filling the
// field with the highlighted row's value, firing input then change, and
// closing it: AutofillAgent::AcceptDataListSuggestion, the last address of
// a multiple email field replaced); the page gets none of these. Tab fills
// the field too, and goes on to the page (focus moves). Another key closes
// the popup and goes to the page: Chrome refilters it as the text changes,
// which isn't simulated. Focus leaving the field closes it. A row is named
// as Chrome names it for assistive technology
// (GetVoiceOverStringFromSuggestion): the option's value, then its label
// when that differs from the value (GetDataListOptions), joined by a
// space; it is a list box option in an unnamed list box (PopupRowView,
// PopupViewViews), with its place among the rows (ComputePositionInSet)
// and the selected state while highlighted.
//
// The date and time pickers (Blink's page popups,
// third_party/blink/renderer/core/html/forms/resources/calendar_picker.js
// and time_picker.js): Alt+ArrowDown, F4 or Space on a date or time input
// that isn't disabled or read-only open it
// (MultipleFieldsTemporalInputTypeView::HandleKeydownEvent), after the
// page's listeners; so do Enter and Space on its "Show date picker" / "Show
// time picker" button (PickerIndicatorElement), which the session arms the
// page for (armPickerButton): the page can't see which of the input's parts
// has focus. Open, it takes every key (the page gets none).
//   - The calendar of an <input type=date>: the arrows move the selected day
//     by a day or a week, Page Up / Page Down by a month (the same day,
//     kept within the month; with a min from 1970-01-02 on Chrome's own
//     comparison of a month with it leaves them without effect, then the
//     nearest day within max), Home to the first of the month (of the month
//     before, from the first), End to its last day (of the month after,
//     from the last); a day outside min / max isn't moved to. Each move puts
//     the day into the input, firing input. Enter closes it on that day,
//     firing change when the value changed since it opened; Escape puts the
//     first day back (firing input), or, with it back, closes it. A day is
//     a grid cell in a grid (ListView, DayCell), named as Blink names it
//     (Day.format: Intl's long weekday, month, day and year in the page's
//     language), selected, and aria-current="date" on today. It starts on
//     the input's value, or today.
//   - The time picker of an <input type=time>: columns of list box options,
//     Hours, Minutes, then Seconds when the step isn't a whole minute or the
//     value has seconds, Milliseconds when the step or value has them, and AM/PM in a 12-hour locale (TimeColumn, labelled
//     with IDS_AX_HOUR_FIELD_TEXT and the others, the names Chrome gives the
//     input's own fields); hours and minutes are two digits, the hours of a
//     12-hour column 01 to 12, a minute column the step's multiples (01 to
//     59 then 00 for a minute step; 15, 30, 45, 00 for step=900:
//     granularityForColumn, createAndInitializeCells_, from the step and the
//     input's min). ArrowUp / ArrowDown move in the column,
//     round its values, Home / End to its least and greatest, each putting
//     the time into the input (input); ArrowLeft / ArrowRight go to the
//     column before or after. Enter and Escape are the calendar's. It
//     opens on the column of the input's focused field (armPickerButton
//     passes its name, as Chrome passes focused_field_index), on the input's value, or the time now.
// Focus leaving the input closes it (change, when the value changed). The
// month, week and datetime-local inputs' pickers aren't simulated.
//
// How NVDA hears them (formPopupView): Chrome makes the highlighted row its
// focus (AXPlatformNode::SetPopupFocusOverride for the autofill popup;
// AXObjectCacheImpl::FocusedElement returning the focus inside a date or
// time input's popup document, a group child of the input,
// AXNodeObject::ChooserPopup), so NVDA has it as its focus
// (FocusedElement.NVDAPopup) and speaks each new row as any focus change
// (preset.AnnounceNVDA): the ancestors it enters (the suggestions' list
// box, "list"; the calendar's grid, "table"; a time column, "Hours list"),
// then the row's name, states and position ("Banana  2 of 5"). The
// suggestion popup's menu start and end events (PopupBaseView) are on a
// list box, not a menu, which NVDA's processMenuStartWinEvent ignores;
// closing it, Chrome fires a focus event on what has focus again
// (FireFocusAfterMenuClose), and the field is NVDA's focus again, spoken
// as a focus change, with its new value when one was chosen. Its own
// caret script doesn't speak a line when the key opened the popup: a
// focus event is pending (EditableText._hasCaretMoved). Medium confidence
// for the wording, which comes from NVDA's own focus speech; low for the
// suggestion popup's focus coming back being spoken as a focus change, and
// for the calendar's table coordinates, which aren't simulated (Blink's
// ListView recycles its rows).
//
// VoiceOver doesn't hear the popups (preset.VoiceOverFocus leaves NVDAPopup
// out): on a Mac Chrome draws them as macOS popups of its own, which this
// simulation doesn't. A value a popup puts into the field is heard as any
// value change of its focus, as before.

// emulateFormPopups reports whether Open installs formPopupJS for Chromium.
var emulateFormPopups = true

const formPopupJS = `(() => {
  const KEY = Symbol.for('aclio.formPopup');
  if (window[KEY]) return;
  // nvda has NVDA alone look at the focused element again: a popup opened,
  // moved or closed, which no DOM event shows (announcerJS).
  const nvda = () => {
    const f = window[Symbol.for('aclio.announceFocusNVDA')];
    if (f) f();
  };
  const fireInput = (el) => el.dispatchEvent(new Event('input', { bubbles: true, composed: true }));
  const fireChange = (el) => el.dispatchEvent(new Event('change', { bubbles: true }));
  const mods = (e) => e.ctrlKey || e.altKey || e.metaKey || e.shiftKey;
  // lang is el's language, as Blink gives the picker its locale
  // (HTMLInputElement::SetupDateTimeChooserParameters): the inherited lang
  // attribute, else the browser's.
  const lang = (el) => {
    for (let n = el; n; n = n.parentElement) {
      const l = n.getAttribute && n.getAttribute('lang');
      if (l) return l;
    }
    return navigator.language || 'en-US';
  };

  // The open popup: { kind: 'datalist' | 'date' | 'time', el, ... }.
  let open = null;
  // armed is the input whose picker button has focus as Enter is pressed
  // (armPickerButton); colorEl the colour input that asked for its chooser,
  // colorFor the one whose chooser is open.
  let armed = null, hintName = null, colorEl = null, colorFor = null;
  // focused reports whether el has focus: a date or time input whose picker
  // button has it matches :focus-within, not :focus.
  const focused = (el) => el.matches(':focus-within');
  const live = () => {
    if (open && (!open.el.isConnected || !focused(open.el))) open = null;
    return open;
  };

  // <datalist> suggestions.
  const TEXTLIKE = ['text', 'search', 'url', 'tel', 'email', 'number'];
  const listOf = (el) => el instanceof HTMLInputElement && TEXTLIKE.includes(el.type) && !el.disabled && !el.readOnly &&
    el.list instanceof HTMLDataListElement ? el.list : null;
  const lastEmail = (el) => {
    if (el.type !== 'email' || !el.multiple) return el.value;
    const parts = el.value.split(',').filter((p) => p.trim());
    return parts.length ? parts[parts.length - 1].trim() : '';
  };
  const suggestions = (el) => {
    const words = lastEmail(el).toLowerCase().match(/[\p{L}\p{N}]+/gu) || [];
    const strip = (s) => s.toLowerCase().replace(/\s+/g, '');
    const out = [];
    for (const o of listOf(el).options) {
      if (!o.value || o.disabled) continue;
      const v = strip(o.value), l = strip(o.label);
      if (words.every((w) => v.includes(w) || l.includes(w))) out.push({ value: o.value, label: o.label !== o.value ? o.label : '' });
    }
    return out;
  };
  const fill = (el, value) => {
    let v = value;
    if (el.type === 'email' && el.multiple) {
      const parts = el.value.split(',');
      const last = parts.length ? parts[parts.length - 1] : '';
      parts[Math.max(parts.length - 1, 0)] = last.slice(0, last.length - last.trimStart().length) + value;
      v = parts.join(',');
    }
    el.value = v;
    fireInput(el);
    fireChange(el);
    filled = { el, value: el.value };
  };
  // filled is the field a suggestion filled and its value: Chrome's change
  // event (DispatchFormControlChangeEvent) records the value, so leaving
  // the field unchanged fires no second one, which the change dispatched
  // here can't record: that one is kept from the page.
  let filled = null;
  window.addEventListener('input', (e) => { if (e.isTrusted && filled && e.target === filled.el) filled = null; }, true);
  window.addEventListener('change', (e) => {
    if (!e.isTrusted || !filled || e.target !== filled.el) return;
    const same = e.target.value === filled.value;
    filled = null;
    if (same) e.stopImmediatePropagation();
  }, true);
  // accept fills the field with the highlighted row and closes the popup;
  // its input event has the readers look at the field again.
  const accept = () => {
    const o = open;
    open = null;
    if (o.hi >= 0) fill(o.el, o.rows[o.hi].value);
    else nvda();
  };
  const close = () => { open = null; nvda(); };
  const datalistKey = (e) => {
    const k = e.key, n = open.rows.length;
    const takes = ['ArrowDown', 'ArrowUp', 'PageUp', 'PageDown', 'Escape'].includes(k) || (k === 'Enter' && open.hi >= 0 && !mods(e));
    if (!takes) {
      if (e.type !== 'keydown') return;
      if (k === 'Tab' && !e.ctrlKey && !e.altKey && !e.metaKey) { accept(); return; }
      if (k.length === 1 || k === 'Backspace' || k === 'Delete') close();
      return;
    }
    e.preventDefault();
    e.stopImmediatePropagation();
    if (e.type !== 'keydown') return;
    switch (k) {
      case 'ArrowDown': open.hi = (open.hi + 1) % n; break;
      case 'ArrowUp': open.hi = open.hi <= 0 ? n - 1 : open.hi - 1; break;
      case 'PageUp': open.hi = 0; break;
      case 'PageDown': open.hi = n - 1; break;
      case 'Escape': close(); return;
      case 'Enter': accept(); return;
    }
    nvda();
  };

  // The date and time pickers.
  const pickerOf = (el) => el instanceof HTMLInputElement && (el.type === 'date' || el.type === 'time') && !el.disabled && !el.readOnly;
  const DAY = 86400000;
  const parseDate = (s) => {
    const m = /^(\d{4,})-(\d\d)-(\d\d)$/.exec(s || '');
    if (!m) return null;
    const t = Date.UTC(+m[1], +m[2] - 1, +m[3]);
    return isNaN(t) ? null : t;
  };
  const dateString = (t) => new Date(t).toISOString().slice(0, 10);
  const today = () => { const d = new Date(); return Date.UTC(d.getFullYear(), d.getMonth(), d.getDate()); };
  const inMonth = (y, m, d) => { const last = new Date(Date.UTC(y, m + 1, 0)).getUTCDate(); return Date.UTC(y, m, Math.min(d, last)); };
  const validDay = (p, t) => (p.min === null || t >= p.min) && (p.max === null || t <= p.max);
  const parseTime = (s) => {
    const m = /^(\d\d):(\d\d)(?::(\d\d)(?:\.(\d+))?)?$/.exec(s || '');
    return m ? { h: +m[1], m: +m[2], s: m[3] ? +m[3] : 0, ms: m[4] ? Math.round(+('0.' + m[4]) * 1000) : 0, hasSeconds: !!m[3] } : null;
  };
  const hour12 = (el) => {
    try { return !!new Intl.DateTimeFormat(lang(el), { hour: 'numeric' }).resolvedOptions().hour12; } catch (e) { return true; }
  };
  const two = (n) => String(n).padStart(2, '0');
  // A time column's cells in order, as Blink builds them
  // (Time.granularityForColumn, createAndInitializeCells_): the column's
  // unit and its units, the step in milliseconds and the step base (the
  // input's min) giving the granularity, in units, between cells.
  const SPEC = { hours24: [3600000, 24], hours12: [3600000, 12], minutes: [60000, 60], seconds: [1000, 60], millis: [1, 1000] };
  // MILLISECOND_GRANULARITY and MILLISECOND_GRANULARITIES (time_picker.js).
  const MILLI_DEFAULT = 100;
  const MILLI_GRANULARITIES = [100, 125, 200, 250, 500, 1000];
  const granularityForColumn = (c, stepMs) => {
    const [u, per] = SPEC[c], colMs = u * per;
    if (c === 'millis') {
      if (stepMs % colMs === 0) return per;
      if (colMs % stepMs !== 0) return MILLI_DEFAULT;
      return MILLI_GRANULARITIES.find((g) => g % stepMs === 0) || MILLI_DEFAULT;
    }
    if (stepMs % colMs === 0) return per;
    if (colMs % stepMs !== 0) return 1;
    return stepMs % u === 0 ? stepMs / u : 1;
  };
  const columnValues = (p, c) => {
    if (c === 'ampm') return [0, 1];
    const [u, per] = SPEC[c], g = granularityForColumn(c, p.stepMs);
    const o = Math.floor(p.base / u) % per % g;
    const n = Math.floor(per / g);
    return Array.from({ length: n }, (_, i) => {
      const v = (o === 0 ? (i + 1) * g : o + i * g) % per;
      return c === 'hours12' && v === 0 ? 12 : v;
    });
  };
  // columnCells is the column's cells and the index of the selected one.
  // As createAndInitializeCells_ does, the cell nearest the input's value,
  // stepBase + round((value - stepBase) / g) * g wrapped to the column,
  // holds the input's exact value, kept until the picker closes.
  const columnCells = (p, c) => {
    const vals = columnValues(p, c);
    if (c === 'ampm') return { vals, i: columnOf(p, c, p.time) };
    const [u, per] = SPEC[c], g = granularityForColumn(c, p.stepMs);
    p.exact = p.exact || {};
    if (!p.exact[c]) {
      const sb = Math.floor(p.base / u) % per;
      const cur = c === 'hours12' ? p.time.h % 12 : columnOf(p, c, p.time);
      const near = (((sb + Math.round((cur - sb) / g) * g) % per) + per) % per;
      let idx = vals.findIndex((x) => x % per === near);
      if (idx < 0) idx = 0;
      p.exact[c] = { idx, v: columnOf(p, c, p.time) };
    }
    const e = p.exact[c];
    const cells = vals.slice();
    cells[e.idx] = e.v;
    let i = cells.indexOf(columnOf(p, c, p.time));
    if (i < 0) i = e.idx;
    return { vals: cells, i };
  };
  const columnOf = (p, c, t) => {
    switch (c) {
      case 'hours12': return t.h % 12 || 12;
      case 'hours24': return t.h;
      case 'minutes': return t.m;
      case 'seconds': return t.s;
      case 'millis': return t.ms;
    }
    return t.h >= 12 ? 1 : 0;
  };
  const timeString = (p) => {
    const t = p.time;
    return two(t.h) + ':' + two(t.m) + (p.seconds ? ':' + two(t.s) + (p.millis ? '.' + String(t.ms).padStart(3, '0') : '') : '');
  };
  const openPicker = (el) => {
    if (el.type === 'date') {
      const min = parseDate(el.min), max = parseDate(el.max);
      const value = parseDate(el.value);
      let sel = value !== null ? value : today();
      if (min !== null && sel < min) sel = min;
      if (max !== null && sel > max) sel = max;
      open = { kind: 'date', el, min, max, sel, initial: sel, had: value !== null, start: el.value };
    } else {
      const v = parseTime(el.value);
      const now = new Date();
      const time = v ? { h: v.h, m: v.m, s: v.s, ms: v.ms } : { h: now.getHours(), m: now.getMinutes(), s: 0, ms: 0 };
      // The step in milliseconds (a minute by default).
      let stepMs = Math.round(parseFloat(el.step) * 1000);
      if (!(stepMs > 0)) stepMs = 60000;
      const millis = stepMs % 1000 !== 0 || time.ms !== 0;
      const seconds = millis || stepMs % 60000 !== 0 || !!(v && v.hasSeconds);
      // The step base: the input's min (HTMLInputElement::StepBase).
      const lo = parseTime(el.min);
      const base = lo ? lo.h * 3600000 + lo.m * 60000 + lo.s * 1000 + lo.ms : 0;
      const h12 = hour12(el);
      const cols = [h12 ? 'hours12' : 'hours24', 'minutes'];
      if (seconds) cols.push('seconds');
      if (millis) cols.push('millis');
      if (h12) cols.push('ampm');
      // Chrome opens it on the column of the input's focused field.
      // The name is the field's twice ("Minutes Minutes"): its first word.
      const want = { Hours: cols[0], Minutes: 'minutes', Seconds: 'seconds', Milliseconds: 'millis', 'AM/PM': 'ampm' }[String(hintName || '').split(' ')[0]];
      hintName = null;
      const col = Math.max(0, cols.indexOf(want));
      open = { kind: 'time', el, time, initial: { ...time }, cols, col, stepMs, base, seconds, millis, had: !!v, start: el.value };
    }
    nvda();
  };
  // setValue puts the picker's choice into the input, firing input
  // (MultipleFieldsTemporalInputTypeView::PickerIndicatorChooseValue).
  const setValue = (p, v) => {
    if (p.el.value === v) return;
    p.el.value = v;
    fireInput(p.el);
  };
  const pickerValue = (p) => p.kind === 'date' ? dateString(p.sel) : timeString(p);
  // endPicker closes it: change when the value differs from the one it
  // opened with (DidEndChooser's EnqueueChangeEvent); else the readers
  // look at the input again.
  const endPicker = () => {
    const p = open;
    open = null;
    if (p.el.value !== p.start) fireChange(p.el);
    else nvda();
  };
  const sameTime = (a, b) => a.h === b.h && a.m === b.m && a.s === b.s && a.ms === b.ms;
  const pickerKey = (e) => {
    const p = open, k = e.key;
    if (k === 'Enter') {
      setValue(p, pickerValue(p));
      endPicker();
      return;
    }
    if (k === 'Escape') {
      const back = p.kind === 'date' ? p.sel === p.initial : sameTime(p.time, p.initial);
      if (back) { endPicker(); return; }
      if (p.kind === 'date') p.sel = p.initial; else p.time = { ...p.initial };
      setValue(p, p.had ? pickerValue(p) : '');
      nvda();
      return;
    }
    if (p.kind === 'date') {
      const d = new Date(p.sel), y = d.getUTCFullYear(), m = d.getUTCMonth(), day = d.getUTCDate();
      let to = null;
      switch (k) {
        case 'ArrowLeft': to = p.sel - DAY; break;
        case 'ArrowRight': to = p.sel + DAY; break;
        case 'ArrowUp': to = p.sel - 7 * DAY; break;
        case 'ArrowDown': to = p.sel + 7 * DAY; break;
        case 'PageUp':
        case 'PageDown': {
          // Chrome compares the month (months since 1970) with min (a
          // day in milliseconds): with a min from 1970-01-02 on, it never
          // moves. Else it changes the month, whatever max, then takes the
          // nearest valid day (ensureSelectionIsWithinCurrentMonth).
          if (p.min !== null && p.min >= DAY) return;
          const dm = k === 'PageUp' ? -1 : 1;
          to = inMonth(y, m + dm, day);
          if (p.max !== null && to > p.max) to = p.max;
          if (p.min !== null && to < p.min) to = p.min;
          break;
        }
        case 'Home': to = day !== 1 ? Date.UTC(y, m, 1) : Date.UTC(y, m - 1, 1); break;
        case 'End': {
          const last = Date.UTC(y, m + 1, 0);
          to = p.sel !== last ? last : Date.UTC(y, m + 2, 0);
          break;
        }
        default: return;
      }
      if (to === null || !validDay(p, to) || to === p.sel) return;
      p.sel = to;
      setValue(p, pickerValue(p));
      nvda();
      return;
    }
    const c = p.cols[p.col];
    const { vals, i } = columnCells(p, c);
    let to = -1;
    // A one-cell column wraps onto its cell, which keeps the exact value.
    if (vals.length === 1 && ['ArrowUp', 'ArrowDown', 'Home', 'End'].includes(k)) return;
    switch (k) {
      case 'ArrowLeft': if (p.col > 0) { p.col--; nvda(); } return;
      case 'ArrowRight': if (p.col < p.cols.length - 1) { p.col++; nvda(); } return;
      case 'ArrowUp': to = i <= 0 ? vals.length - 1 : i - 1; break;
      case 'ArrowDown': to = (i + 1) % vals.length; break;
      case 'Home': to = vals.indexOf(Math.min(...vals)); break;
      case 'End': to = vals.indexOf(Math.max(...vals)); break;
      default: return;
    }
    const v = vals[to], t = p.time;
    switch (c) {
      case 'hours12': t.h = (v % 12) + (t.h >= 12 ? 12 : 0); break;
      case 'hours24': t.h = v; break;
      case 'minutes': t.m = v; break;
      case 'seconds': t.s = v; break;
      case 'millis': t.ms = v; break;
      default: t.h = (t.h % 12) + (v ? 12 : 0);
    }
    setValue(p, pickerValue(p));
    nvda();
  };

  // While a popup is open, it has the keys it takes.
  const capture = (e) => {
    if (!live()) return;
    if (open.kind === 'datalist') { datalistKey(e); return; }
    e.preventDefault();
    e.stopImmediatePropagation();
    if (e.type === 'keydown') pickerKey(e);
  };
  for (const t of ['keydown', 'keypress', 'keyup']) window.addEventListener(t, capture, true);
  // Closed, after the page's own listeners (unless it handled the key).
  window.addEventListener('keydown', (e) => {
    const el = e.composedPath()[0];
    if (open || e.defaultPrevented || !el || !el.matches || !focused(el)) return;
    if (listOf(el) && (e.key === 'ArrowDown' || e.key === 'ArrowUp')) {
      const rows = suggestions(el);
      if (rows.length) {
        open = { kind: 'datalist', el, rows, hi: 0 };
        nvda();
      }
      return;
    }
    if (!pickerOf(el) || e.ctrlKey || e.metaKey) return;
    // Enter on the picker button (armed) opens it too (PickerIndicatorElement
    // opens it on the keypress, which the keydown taken here leaves out: no
    // implicit submission follows).
    if (e.key === 'Enter' && el === armed && !mods(e)) {
      e.preventDefault();
      openPicker(el);
      return;
    }
    if ((e.key === 'ArrowDown' && e.altKey) || (!e.altKey && (e.key === 'F4' || e.key === ' '))) {
      e.preventDefault();
      openPicker(el);
    }
  });
  window.addEventListener('keyup', () => { armed = null; hintName = null; }, true);
  window.addEventListener('focusout', (e) => {
    if (!open || e.composedPath()[0] !== open.el) return;
    if (open.kind === 'datalist') open = null;
    else endPicker();
  }, true);
  window.addEventListener('mousedown', () => {
    if (!live()) return;
    if (open.kind === 'datalist') close();
    else endPicker();
  }, true);
  // The colour input's chooser: its activation (a click, or Enter or Space
  // on it) asks for it (ColorInputType::HandleDOMActivateEvent) unless the
  // page prevented it.
  window.addEventListener('click', (e) => {
    const el = e.composedPath()[0];
    if (!e.defaultPrevented && el instanceof HTMLInputElement && el.type === 'color' && !el.disabled) colorEl = el;
  });

  // view is the highlighted row of el's open popup, for the session.
  const view = (el) => {
    if (!live() || open.el !== el) return null;
    const p = open;
    if (p.kind === 'datalist') {
      const r = p.rows[p.hi];
      if (!r) return null;
      return { kind: 'datalist', id: 30000000 + p.hi, role: 'option', name: r.label ? r.value + ' ' + r.label : r.value,
        pos: p.hi + 1, size: p.rows.length, context: [{ role: 'listbox', name: '' }] };
    }
    if (p.kind === 'date') {
      let name;
      try {
        name = new Intl.DateTimeFormat(lang(el), { weekday: 'long', year: 'numeric', month: 'long', day: 'numeric', timeZone: 'UTC' }).format(new Date(p.sel));
      } catch (e) {
        name = dateString(p.sel);
      }
      return { kind: 'date', id: 10000000 + Math.floor(p.sel / DAY) + 1000000, role: 'gridcell', name,
        current: p.sel === today() ? 'date' : '', context: [{ role: 'grid', name: '' }] };
    }
    const LABELS = { hours12: 'Hours', hours24: 'Hours', minutes: 'Minutes', seconds: 'Seconds', millis: 'Milliseconds', ampm: 'AM/PM' };
    const c = p.cols[p.col], { vals, i } = columnCells(p, c), v = columnOf(p, c, p.time);
    const name = c === 'ampm' ? (v ? 'PM' : 'AM') : c === 'millis' ? String(v).padStart(3, '0') : two(v);
    return { kind: 'time', id: 20000000 + p.col * 1000 + i, role: 'option', name, pos: i + 1, size: vals.length,
      context: [{ role: 'listbox', name: LABELS[c] }] };
  };
  window[KEY] = {
    view,
    // arm has the focused input's picker button take the next Enter.
    // hint names the field of the focused input that has focus (Hours, ...).
    hint: (name) => { hintName = name; },
    arm: () => { const el = document.activeElement; armed = pickerOf(el) ? el : null; return !!armed; },
    // takeColor is the colour input that asked for its chooser since last
    // asked, its value, and forgets it; null for none.
    takeColor: () => {
      const el = colorEl;
      colorEl = null;
      if (!el || !el.isConnected) return null;
      colorFor = el;
      return { value: el.value };
    },
    // setColor gives the colour input that asked last its chosen value,
    // firing input then change (ColorInputType::DidChooseColor, then
    // DidEndChooser).
    setColor: (value) => {
      const el = colorFor;
      colorFor = null;
      if (typeof value !== 'string' || !el || !el.isConnected || el.value === value) return false;
      el.value = value;
      fireInput(el);
      fireChange(el);
      return true;
    },
  };
})()`

// installFormPopups installs formPopupJS on b's pages when b is Chromium.
func installFormPopups(b *Browser) error {
	if b.engine != engine.Chromium || !emulateFormPopups {
		return nil
	}
	script := formPopupJS
	if err := b.context.AddInitScript(playwright.Script{Content: &script}); err != nil {
		return err
	}
	b.formPopups = true
	return nil
}

// formPopupView gives fe, the element with object id id, the highlighted
// row of the popup Chrome draws for it, while one is open, as NVDA's focus
// (FocusedElement.NVDAPopup): its role, name, position and states, and its
// ancestors inside the popup. The datalist's popup is a window of its own
// (its ancestors are its list box alone); a date or time picker is inside
// the input (its ancestors are the input's, the input itself, then the
// grid or the time column).
func formPopupView(s playwright.CDPSession, id string, fe *preset.FocusedElement) error {
	if fe.Ignored {
		return nil
	}
	var res struct {
		Result struct {
			Value *struct {
				Kind    string `json:"kind"`
				ID      int    `json:"id"`
				Role    string `json:"role"`
				Name    string `json:"name"`
				Pos     int    `json:"pos"`
				Size    int    `json:"size"`
				Current string `json:"current"`
				Context []struct {
					Role string `json:"role"`
					Name string `json:"name"`
				} `json:"context"`
			} `json:"value"`
		} `json:"result"`
	}
	if err := cdpSend(s, "Runtime.callFunctionOn", map[string]any{
		"objectId":            id,
		"functionDeclaration": `function () { const p = window[Symbol.for('aclio.formPopup')]; return p ? p.view(this) : null; }`,
		"returnByValue":       true,
	}, &res); err != nil {
		return err
	}
	v := res.Result.Value
	if v == nil {
		return nil
	}
	selected := true
	row := &preset.FocusedElement{Role: &v.Role, Name: &v.Name, NodeID: -v.ID, AXState: preset.AXState{Selected: &selected}}
	if v.Pos > 0 {
		row.PosInSet, row.SetSize = &v.Pos, &v.Size
		row.NVDAPosInSet, row.NVDASetSize = v.Pos, v.Size
	}
	if v.Current != "" {
		row.Current = &v.Current
	}
	var ctx []preset.ContextItem
	if v.Kind != "datalist" {
		ctx = append(ctx, fe.Context...)
		ctx = append(ctx, preset.ContextItem{
			Role: derefString(fe.Role), ChromeRole: fe.ChromeRole, Name: derefString(fe.Name), Description: derefString(fe.Description),
			State: fe.AXState, DescriptionFromAria: fe.DescriptionFromAria,
		})
	}
	for _, c := range v.Context {
		ctx = append(ctx, preset.ContextItem{Role: c.Role, Name: c.Name})
	}
	row.Context = ctx
	fe.NVDAPopup = row
	return nil
}

// popupNodeID is the node of the popup row NVDA's focus is on for fe
// (FocusedElement.NVDAPopup), 0 for none.
func popupNodeID(fe *preset.FocusedElement) int {
	if fe == nil || fe.NVDAPopup == nil {
		return 0
	}
	return fe.NVDAPopup.NodeID
}

// popupMoved reports whether NVDA's focus went into, through or out of a
// popup Chrome draws for the element the page's focus stays on (prev
// before, fe now).
func popupMoved(fe, prev *preset.FocusedElement) bool {
	return fe != nil && prev != nil && fe.NodeID != 0 && fe.NodeID == prev.NodeID && popupNodeID(fe) != popupNodeID(prev)
}

// popupFocusNVDA is NVDA's focus moving into, through or out of a popup
// Chrome draws for the element the page's focus stays on (a.last before,
// fe now): a focus change NVDA speaks as any (the ancestors it enters, the
// row or the element), its mode left as it is (the popup is no browse mode
// document's). VoiceOver isn't told: it goes on from the element it last
// heard of (see changeNVDA).
func popupFocusNVDA(a *announcer, fe *preset.FocusedElement) {
	if a.voFor == nil || a.voFor != a.last {
		a.voLast = a.last
	}
	from := len(a.said)
	sayFocusNVDA(a, fe)
	noteFocusSpeechNVDA(a, fe.NodeID, from)
	a.voFor, a.last = fe, fe
}

// pickerButtonFocused reports whether fe is a date or time input with
// Chromium's focus on its picker button ("Show date picker", a button with
// a popup), no popup open.
func pickerButtonFocused(fe *preset.FocusedElement) bool {
	if fe == nil || fe.NVDAPopup != nil || fe.NVDAFocus == nil || (fe.ChromeRole != "Date" && fe.ChromeRole != "InputTime") {
		return false
	}
	in := fe.NVDAFocus
	return in.Role != nil && *in.Role == "button" && in.HasPopup != nil
}

// armPickerButton prepares the page for the key about to reach the focused
// date or time input. Enter, when Chromium's focus is on the input's picker
// button, opens the picker (the page can't see which part of the input has
// focus: see formPopupJS). A key that opens a time picker tells the page the
// field that has focus, for the column the picker opens on
// (focused_field_index in Chrome).
func armPickerButton(b *Browser, key string) {
	a := b.announcer
	if a == nil || !b.formPopups {
		return
	}
	k := parseKey(key)
	enter := k.base == "Enter" && !k.ctrl && !k.alt && !k.meta && !k.shift && !k.nvda
	opens := !k.ctrl && !k.meta && !k.nvda &&
		((k.base == "ArrowDown" && k.alt && !k.shift) || (!k.alt && (k.base == "F4" || k.base == "Space" || k.base == " ")))
	if !enter && !opens {
		return
	}
	processAnnouncements(a)
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.cdp == nil || a.last == nil {
		return
	}
	if enter && pickerButtonFocused(a.last) {
		var ok bool
		_ = evalValue(a, `(() => { const p = window[Symbol.for('aclio.formPopup')]; return p ? p.arm() : false; })()`, &ok)
		return
	}
	if opens && a.last.NVDAPopup == nil && a.last.ChromeRole == "InputTime" && a.last.NVDAFocus != nil && a.last.NVDAFocus.Name != nil {
		name, _ := json.Marshal(*a.last.NVDAFocus.Name)
		var ok bool
		_ = evalValue(a, `(() => { const p = window[Symbol.for('aclio.formPopup')]; if (p) p.hint(`+string(name)+`); return true; })()`, &ok)
	}
}
