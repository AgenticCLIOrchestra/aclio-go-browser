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
// the field too, and goes on to the page (focus moves). Other keys go to
// the page, the popup staying open; a character with Control, Alt or Meta
// closes it. As the field's text changes (typing, Backspace, Delete: its
// input event), the rows are filtered again by the same rule, as Chrome
// refilters its popup: the rows are rebuilt with none highlighted (NVDA's
// focus the field again; PopupViewViews::OnSuggestionsChanged); an empty
// value, a caret not at the end or selected text, or no row left closes it
// (AutofillAgent::ShowSuggestions). Focus leaving the field closes it. A row
// is named as Chrome names it for assistive technology
// (GetVoiceOverStringFromSuggestion): the option's value, then its label
// when that differs from the value (GetDataListOptions), joined by a
// space; it is a list box option in an unnamed list box (PopupRowView,
// PopupViewViews), with its place among the rows (ComputePositionInSet)
// and the selected state while highlighted.
//
// The date, time, month, week and datetime-local pickers (Blink's page
// popups, third_party/blink/renderer/core/html/forms/resources/
// calendar_picker.js, month_picker.js, time_picker.js and
// datetimelocal_picker.js): Alt+ArrowDown, F4 or Space on such an input
// that isn't disabled or read-only open it
// (MultipleFieldsTemporalInputTypeView::HandleKeydownEvent), after the
// page's listeners; so do Enter and Space on its "Show date picker" / "Show
// time picker" / "Show month picker" / "Show week picker" / "Show local
// date and time picker" button (PickerIndicatorElement), which the session
// arms the page for (armPickerButton): the page can't see which of the
// input's parts has focus. Open, it takes every key (the page gets none).
//   - The calendar of an <input type=date>: the arrows move the selected day
//     by a day or a week, Page Up / Page Down by a month (the month shown
//     kept within min's and max's, then the same day, kept within the
//     month, or the nearest valid day; with a min from 1970-01-02 on
//     Chrome's own comparison of a month with it leaves them without
//     effect), Home to the first of the month (of the month before, from
//     the first), End to its last day (of the month after, from the last),
//     each to the nearest valid day that way: within min / max and on the
//     step (a day by default; the step base min, else the value attribute),
//     or not at all. Each move puts
//     the day into the input, firing input. Enter closes it on that day,
//     firing change when the value changed since it opened; Escape puts the
//     first day back (firing input), or, with it back, closes it. A day is
//     a grid cell in a grid (ListView, DayCell), named as Blink names it
//     (Day.format: Intl's long weekday, month, day and year in the page's
//     language), selected, and aria-current="date" on today. It starts on
//     the input's value, or today, the nearest valid day.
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
//   - The month picker of an <input type=month> (month_picker.js,
//     YearListView): a grid of months, four to a row, named as Blink names
//     a month button (Month.toLocaleString, PagePopupController::formatMonth,
//     the locale's medium month format: Intl's long month and year,
//     "January 2024"; the Japanese imperial era isn't simulated), selected.
//     ArrowLeft / ArrowRight move a month, ArrowUp / ArrowDown four (a row,
//     YearListCell.ButtonColumns), Page Up / Page Down a year, Home to
//     January (of the year before, from January), End to December (of the
//     year after, from December), each to the nearest valid month (within
//     min / max, on the step) that way
//     (getNearestValidRangeLookingBackward / Forward), or not
//     at all. Each move key puts the month into the input (input), moved or
//     not (MonthPicker.onKeyDown_). It starts on the input's month, or this
//     month, the nearest valid one.
//   - The week picker of an <input type=week> (CalendarPicker with a week
//     number column): the calendar selecting whole weeks, the selected
//     week's number cell a grid cell in a grid (WeekNumberCell, the grid's
//     active descendant), named as Blink names it (formatWeek: Chrome's
//     IDS_AX_CALENDAR_WEEK_DESCRIPTION, "Week 03, 2024, starting on
//     Monday, January 15, 2024", the week from IDS_FORM_INPUT_WEEK_TEMPLATE
//     and its Monday's Day.format), selected. Every arrow moves a week (the
//     step of seven is a date's alone); Page Up / Page Down show the month
//     before or after (with a min, never, as for a date: Chrome compares a
//     month with it) and move the week into it, at the same place among its
//     Mondays, or the nearest valid one (ensureSelectionIsWithinCurrentMonth,
//     Week.thisRangeInMonth; the month shown follows the selection as
//     setSelection has it, its rows starting on the language's first day of
//     the week); Home / End to the week of the month's first / last day
//     (Week.nextHome / nextEnd), each to the nearest valid week that way
//     (within min / max, on the step). Each move key puts the
//     week into the input (input when it changes; even an unmoved key
//     fills an empty input) (onBodyKeyDown).
//   - The picker of an <input type=datetime-local> (DateTimeLocalPicker):
//     the calendar, its days as a date's, and the time picker's columns
//     beside it, as a time's; the value is the date, "T", then the time. It
//     opens on the time column of the input's focused field
//     (focusedFieldIndex - 3, past Month, Day and Year), else on the grid.
//     Tab goes from the grid to its Clear and Today buttons, then each time
//     column (below). Each move key in the grid or a column puts the date
//     and time into the input (input when it changes; even an unmoved key
//     fills an empty input); Escape puts both back.
//   Enter commits each (change, when the value changed) and Escape reverts
//   then closes, as for a date. In a language written right to left (the
//   browser's, isLocaleRTL; not the input's lang or dir), the calendars'
//   ArrowLeft and ArrowRight
//   are swapped (onCalendarTableKeyDown, YearListView.onKeyDown); the time
//   columns' aren't.
//   Under each calendar are its Clear and Today buttons (CalendarTableView,
//   inside the grid; the month picker's beside it), Today named "This week"
//   in a week picker and "This month" in a month picker, and disabled (not
//   focusable) when today, this week or this month isn't valid. No picker
//   has a Tab handler: Tab and Shift+Tab move in the popup's focus order,
//   the grid, Clear, Today, then a datetime-local's time columns. The month
//   picker wraps round them (the popup can't take focus); in the others Tab
//   past the last stop and Shift+Tab from the grid would wrap to the
//   header's buttons, which aren't simulated, so they do nothing (low
//   confidence). Enter or Space press a button: Clear empties the input
//   (input) and closes it (change); Today puts today's date (week, month) in
//   (input) and closes it (change), but a datetime-local's puts today's date
//   and the time columns' time in and stays open (setSelectionAndCommit
//   returns early there). Enter on a datetime-local's Clear commits the date
//   and time instead: DateTimeLocalPicker's Enter closes the popup before
//   the button's click (low confidence). The calendars' keys leave a button
//   alone, but a datetime-local's Home / End and the month picker's move
//   keys still put the value into the input; Escape reverts then closes.
//   Medium confidence, as for the date picker: the behaviour and names come
//   from Blink's source.
// Focus leaving the input closes it (change, when the value changed).
//
// How NVDA hears them (formPopupView): Chrome makes the highlighted row its
// focus (AXPlatformNode::SetPopupFocusOverride for the autofill popup;
// AXObjectCacheImpl::FocusedElement returning the focus inside a date,
// time, month, week or datetime-local input's popup document, a group
// child of the input, AXNodeObject::ChooserPopup), so NVDA has it as its
// focus (FocusedElement.NVDAPopup) and speaks each new row as any focus
// change (preset.AnnounceNVDA): the ancestors it enters (the suggestions'
// list box, "list"; the calendar's, the month picker's or the week
// picker's grid, "table"; a time column, "Hours list"), then the row's
// name, states and position ("Banana  2 of 5", "January 2024  selected"),
// and for a calendar's day or week number cell its row and column in the
// grid's table as they changed since the cell NVDA spoke last ("row 3",
// "column 2"; getPropertiesSpeech with reportTableCellCoords): Chromium
// finds the rows and cells through the generic containers between them
// (AXTableInfo), and the weekday labels, with no role, are no column
// headers. A Clear or Today button is "Clear  button".
// The suggestion popup's menu start and end events (PopupBaseView) are on a
// list box, not a menu, which NVDA's processMenuStartWinEvent ignores;
// closing it, Chrome fires a focus event on what has focus again
// (FireFocusAfterMenuClose), and the field is NVDA's focus again, spoken
// as a focus change, with its new value when one was chosen. Its own
// caret script doesn't speak a line when the key opened the popup: a
// focus event is pending (EditableText._hasCaretMoved). Medium confidence
// for the wording, which comes from NVDA's own focus speech; low for the
// suggestion popup's focus coming back being spoken as a focus change, and
// for a calendar cell's row (the row element's place among those ListView
// shows, six from the month's first row, which a scroll animation or rows
// added out of order can change); its column is medium. The month picker's
// cells say no place (its rows, three to each year ListView shows, aren't
// simulated).
//
// VoiceOver hears them too (shadowVO): on a Mac the suggestions are Chrome's
// own Views popup and the pickers Blink's page popups, as on Windows, and
// Chrome makes the highlighted row the platform focus there too (the
// citations above), so preset.VoiceOverFocus takes NVDAPopup and VoiceOver
// speaks each new row as focus speech ("list box", "3 items", "Apple",
// "selected", "1 of 3"; the popup's list box carries its count of rows,
// ContextItem.ListItems), with no hint; a calendar cell without its row and
// column, a Clear or Today button as any focused button ("Clear",
// "button"); closing, the field again with its new value. TetraLogical has
// VoiceOver with Chrome arrowing through a datalist's suggestions; no
// recording of its words in them was found (low confidence, preset's
// voPopupRow). The colour chooser, Windows' Color
// dialog, VoiceOver reads as it reads the Open dialog (see colorchooser.go).

// emulateFormPopups reports whether Open installs formPopupJS for Chromium.
var emulateFormPopups = true

const formPopupJS = `(() => {
  const KEY = Symbol.for('aclio.formPopup');
  if (window[KEY]) return;
  // nvda has the readers look at the focused element again: a popup opened,
  // moved or closed, which no DOM event shows (announcerJS; queued as
  // NVDA's, the session's popupFocusNVDA speaks VoiceOver's focus too).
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
  // colorFor the one whose chooser is open, colorStart its value as it opened.
  let armed = null, hintName = null, colorEl = null, colorFor = null, colorStart = null;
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
  // refilter filters the open suggestions again as the field's text changes
  // (Chrome's popup refiltering as you type), by the rule that opened them.
  // Chrome rebuilds the rows (PopupViewViews::OnSuggestionsChanged,
  // CreateSuggestionViews) with none selected, so no row is highlighted
  // (NVDA's focus back on the field). AutofillAgent::ShowSuggestions closes
  // the popup when the value is empty (ShouldAutofillOnEmptyValues) or the
  // caret isn't at the end or text is selected (RequiresCaretAtEnd); so does
  // no row left. Fields without a selection (email, number) skip the caret test.
  const refilter = () => {
    const p = open, el = p.el, rows = suggestions(el);
    const caretOff = el.selectionStart !== null && (el.selectionStart !== el.selectionEnd || el.selectionEnd !== el.value.length);
    if (!rows.length || !el.value || caretOff) { close(); return; }
    p.rows = rows;
    p.hi = -1;
    nvda();
  };
  window.addEventListener('input', (e) => {
    if (live() && open.kind === 'datalist' && e.composedPath()[0] === open.el) refilter();
  }, true);
  const datalistKey = (e) => {
    const k = e.key, n = open.rows.length;
    const takes = ['ArrowDown', 'ArrowUp', 'PageUp', 'PageDown', 'Escape'].includes(k) || (k === 'Enter' && open.hi >= 0 && !mods(e));
    if (!takes) {
      if (e.type !== 'keydown') return;
      if (k === 'Tab' && !e.ctrlKey && !e.altKey && !e.metaKey) { accept(); return; }
      // A printable key, Backspace or Delete reach the field, the popup
      // staying open: its input event refilters the rows (refilter). A
      // character with Control, Alt or Meta closes it.
      if (k.length === 1 && (e.ctrlKey || e.altKey || e.metaKey)) close();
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
  const PICKERS = ['date', 'time', 'month', 'week', 'datetime-local'];
  const pickerOf = (el) => el instanceof HTMLInputElement && PICKERS.includes(el.type) && !el.disabled && !el.readOnly;
  const DAY = 86400000, WEEK = 7 * DAY;
  // ymd is the UTC midnight of day d of month m (from 0) of year y, for
  // any year (Date.UTC takes 0 to 99 for 1900 to 1999).
  const ymd = (y, m, d) => { const t = new Date(0); t.setUTCFullYear(y, m, d); return t.getTime(); };
  const pad4 = (y) => String(y).padStart(4, '0');
  const parseDate = (s) => {
    const m = /^(\d{4,})-(\d\d)-(\d\d)$/.exec(s || '');
    if (!m) return null;
    const t = ymd(+m[1], +m[2] - 1, +m[3]);
    return isNaN(t) ? null : t;
  };
  const dateString = (t) => { const d = new Date(t); return pad4(d.getUTCFullYear()) + '-' + two(d.getUTCMonth() + 1) + '-' + two(d.getUTCDate()); };
  // A day's name, as Blink's Day.format: Intl's long weekday, month, day
  // and year in the page's language.
  const dayName = (el, t) => {
    try {
      return new Intl.DateTimeFormat(lang(el), { weekday: 'long', year: 'numeric', month: 'long', day: 'numeric', timeZone: 'UTC' }).format(new Date(t));
    } catch (e) {
      return dateString(t);
    }
  };
  // Months are counted as year * 12 + month (from 0), as Blink's Month
  // orders them (Month.valueOf counts from 1970).
  const monthOf = (t) => { const d = new Date(t); return d.getUTCFullYear() * 12 + d.getUTCMonth(); };
  const monthFirst = (i) => ymd(Math.floor(i / 12), i % 12, 1);
  const monthLast = (i) => ymd(Math.floor(i / 12), i % 12 + 1, 0);
  const parseMonth = (s) => {
    const m = /^(\d{4,})-(\d\d)$/.exec(s || '');
    return m && +m[2] >= 1 && +m[2] <= 12 ? +m[1] * 12 + +m[2] - 1 : null;
  };
  const monthString = (i) => pad4(Math.floor(i / 12)) + '-' + two(i % 12 + 1);
  // Weeks are ISO weeks (Blink's Week), held as their Monday.
  const dow = (t) => new Date(t).getUTCDay();
  const weekStart = (t) => t - ((dow(t) + 6) % 7) * DAY;
  const weekOne = (y) => weekStart(ymd(y, 0, 4));
  const isoWeek = (t) => {
    const y = new Date(t + 3 * DAY).getUTCFullYear();
    return { y, w: Math.floor((t - weekOne(y)) / WEEK) + 1 };
  };
  const parseWeek = (s) => {
    const m = /^(\d{4,})-W(\d\d)$/.exec(s || '');
    if (!m) return null;
    const t = weekOne(+m[1]) + (+m[2] - 1) * WEEK;
    return +m[2] >= 1 && isoWeek(t).w === +m[2] ? t : null;
  };
  const weekString = (t) => { const w = isoWeek(t); return pad4(w.y) + '-W' + two(w.w); };
  // weekStartDay is the first day of the week in el's language (Blink's
  // weekStartDay, locale_->FirstDayOfWeek): the calendar's rows start on it.
  const weekStartDay = (el) => {
    try {
      const l = new Intl.Locale(lang(el));
      const wi = l.getWeekInfo ? l.getWeekInfo() : l.weekInfo;
      if (wi && wi.firstDay) return wi.firstDay % 7;
    } catch (e) {}
    return 0;
  };
  const today = () => { const d = new Date(); return Date.UTC(d.getFullYear(), d.getMonth(), d.getDate()); };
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
  // timeState is a time picker's time, columns, step and step base for el,
  // value and min being the times of its value and min (a time input's own;
  // a datetime-local's time parts: Blink's TimePicker parses them from the
  // whole value). col is the column of the input's focused field, -1 for
  // none (a date field, the picker button).
  const timeState = (el, value, min) => {
    const v = parseTime(value);
    const now = new Date();
    const time = v ? { h: v.h, m: v.m, s: v.s, ms: v.ms } : { h: now.getHours(), m: now.getMinutes(), s: 0, ms: 0 };
    // The step in milliseconds (a minute by default).
    let stepMs = Math.round(parseFloat(el.step) * 1000);
    if (!(stepMs > 0)) stepMs = 60000;
    const millis = stepMs % 1000 !== 0 || time.ms !== 0;
    const seconds = millis || stepMs % 60000 !== 0 || !!(v && v.hasSeconds);
    // The step base: the input's min (HTMLInputElement::StepBase).
    const lo = parseTime(min);
    const base = lo ? lo.h * 3600000 + lo.m * 60000 + lo.s * 1000 + lo.ms : 0;
    const h12 = hour12(el);
    const cols = [h12 ? 'hours12' : 'hours24', 'minutes'];
    if (seconds) cols.push('seconds');
    if (millis) cols.push('millis');
    if (h12) cols.push('ampm');
    // Chrome opens it on the column of the input's focused field.
    // The name is the field's twice ("Minutes Minutes"): its first word.
    const want = { Hours: cols[0], Minutes: 'minutes', Seconds: 'seconds', Milliseconds: 'millis', 'AM/PM': 'ampm' }[String(hintName || '').split(' ')[0]];
    return { time, initialTime: { ...time }, cols, col: cols.indexOf(want), stepMs, base, seconds, millis, hadTime: !!v };
  };
  // stepState is a calendar's step, step base and unit for el, as
  // DateTimeChooserImpl passes step and stepBase to the picker
  // (HTMLInputElement::SetupDateTimeChooserParameters, CreateStepRange with
  // kRejectAny): the step attribute, "any" or invalid giving the default (a
  // day, a week, a month; 60 seconds for datetime-local), rounded to whole
  // days, weeks or months (kParsedStepValueShouldBeInteger; a datetime-local's
  // to whole milliseconds), times the type's scale; the step base the min
  // attribute, else the value attribute, else the type's default (a week's
  // is 1969-12-29, a Monday). Months count from 1970 (Month.valueOf), so off
  // takes 1970 years from this script's month numbers. unit is the type's
  // DefaultStep (dateRangeManagerMixin's _isValidForStep): a datetime-local's
  // calendar has a date's.
  const NUM = /^-?(\d+(\.\d*)?|\.\d+)([eE][+-]?\d+)?$/;
  const parseDateTime = (s) => {
    const m = /^(\d{4,}-\d\d-\d\d)T(\d\d:\d\d(?::\d\d(?:\.\d{1,3})?)?)$/.exec(s || '');
    const d = m && parseDate(m[1]), t = m && parseTime(m[2]);
    return d === null || !t ? null : d + t.h * 3600000 + t.m * 60000 + t.s * 1000 + t.ms;
  };
  const stepState = (el, kind) => {
    const [scale, defStep, defBase, scaled, parse] = {
      date: [DAY, 1, 0, false, parseDate],
      week: [WEEK, 1, -259200000, false, parseWeek],
      month: [1, 1, 0, false, (s) => { const m = parseMonth(s); return m === null ? null : m - 1970 * 12; }],
      datetime: [1000, 60, 0, true, parseDateTime],
    }[kind];
    const a = el.getAttribute('step');
    const s = a !== null && NUM.test(a) ? +a : NaN;
    let step = defStep * scale;
    if (s > 0 && isFinite(s)) step = scaled ? Math.max(Math.round(s * scale), 1) : Math.max(Math.round(s), 1) * scale;
    let base = parse(el.getAttribute('min'));
    if (base === null) base = parse(el.getAttribute('value'));
    if (base === null) base = defBase;
    return { step, sbase: base, unit: kind === 'week' ? WEEK : kind === 'month' ? 1 : DAY, off: kind === 'month' ? 1970 * 12 : 0 };
  };
  // onStep is _isValidForStep: the next value the step allows, looking
  // forward from x, comes before x's next unit.
  const onStep = (p, x) => {
    const v = x - p.off;
    return Math.ceil((v - p.sbase) / p.step) * p.step + p.sbase < v + p.unit;
  };
  // The calendar's valid values: within min and max and on the step, as
  // Blink's DateRangeManager has them (isValid), and the nearest valid one
  // looking forward or backward (getNearestValidRangeLookingForward /
  // Backward: from min or max when past it, a unit at a time while not
  // valid; here in one go), null for none.
  const validIn = (p, x) => (p.min === null || x >= p.min) && (p.max === null || x <= p.max) && onStep(p, x);
  const forward = (p, x) => {
    if (p.min !== null && x < p.min) x = p.min;
    if (!onStep(p, x)) {
      const a = Math.ceil((x - p.off - p.sbase) / p.step) * p.step + p.sbase + p.off;
      x += Math.floor((a - x) / p.unit) * p.unit;
    }
    return validIn(p, x) ? x : null;
  };
  const backward = (p, x) => {
    if (p.max !== null && x > p.max) x = p.max;
    if (!onStep(p, x)) {
      const a = Math.floor((x - p.off - p.sbase) / p.step) * p.step + p.sbase + p.off;
      x -= Math.ceil((x - a) / p.unit) * p.unit;
    }
    return validIn(p, x) ? x : null;
  };
  const nearest = (p, x) => { const f = forward(p, x); return f !== null ? f : backward(p, x); };
  // rtlOf reports whether the browser's language is written right to left,
  // as Blink gives the picker isLocaleRTL (Locale::IsRtl of the picker's
  // locale): the calendars' ArrowLeft and ArrowRight are swapped then
  // (onCalendarTableKeyDown, YearListView.onKeyDown). The picker's locale is
  // the input's inherited lang only with LangAttributeAwareFormControlUI,
  // which is off by default, so the input's lang and dir don't count.
  const rtlOf = () => {
    const l = navigator.language || 'en-US';
    try {
      const x = new Intl.Locale(l);
      const ti = x.getTextInfo ? x.getTextInfo() : x.textInfo;
      if (ti && ti.direction) return ti.direction === 'rtl';
    } catch (e) {}
    return /^(ar|he|iw|fa|ur|yi|ji|ps|sd|ug|dv|ckb|syr)\b/i.test(l);
  };
  // The Clear and Today buttons under a calendar (CalendarTableView's, and
  // the month picker's own): Clear is IDS_FORM_CALENDAR_CLEAR; Today is the
  // todayLabel DateTimeChooserImpl gives the type (IDS_FORM_CALENDAR_TODAY,
  // IDS_FORM_THIS_WEEK_LABEL, IDS_FORM_THIS_MONTH_LABEL), in Chrome's English.
  const TODAY = { date: 'Today', datetime: 'Today', week: 'This week', month: 'This month' };
  // The week picker's month shown (CalendarPicker.currentMonth), kept
  // within min's and max's (setCurrentMonth), and its rows, which start on
  // the language's first day of the week (CalendarTableView).
  const clampMonth = (p, i) => {
    if (p.minMonth !== null && i < p.minMonth) i = p.minMonth;
    if (p.maxMonth !== null && i > p.maxMonth) i = p.maxMonth;
    return i;
  };
  const rowStart = (p, t) => t - ((dow(t) - p.wsd + 7) % 7) * DAY;
  // selectWeek selects the week starting on t, showing its month when it
  // isn't visible, or when that keeps it all visible (setSelection).
  const selectWeek = (p, t) => {
    if (t === null || t === p.sel) return;
    const last = t + 6 * DAY, cand = monthOf(t);
    const fv = rowStart(p, monthFirst(p.cm)), lv = fv + 6 * WEEK - DAY;
    if (fv > last || lv < t) p.cm = clampMonth(p, cand);
    else if (fv < t || lv > last) {
      const cf = rowStart(p, monthFirst(cand)), cl = rowStart(p, monthLast(cand)) + 6 * DAY;
      if (t >= cf && last <= cl) p.cm = clampMonth(p, cand);
    }
    p.sel = t;
  };
  // Week.nextHome / nextEnd: the week of the first of the month of the day
  // before the week; the week of the last day of the month of the day after.
  const weekHome = (t) => { const d = new Date(t - DAY); return weekStart(ymd(d.getUTCFullYear(), d.getUTCMonth(), 1)); };
  const weekEnd = (t) => { const d = new Date(t + WEEK); return weekStart(ymd(d.getUTCFullYear(), d.getUTCMonth() + 1, 0)); };
  // weekInMonth is ensureSelectionIsWithinCurrentMonth for a week: the
  // selected week moved into the month shown, at the same place among its
  // Mondays (Week.thisRangeInMonth), or the nearest valid one.
  const weekInMonth = (p) => {
    const f = monthFirst(p.cm), l = monthLast(p.cm);
    if (f <= p.sel && l >= p.sel + 6 * DAY) return;
    const s = new Date(p.sel);
    const off = Math.floor((p.sel - ymd(s.getUTCFullYear(), s.getUTCMonth(), 1)) / WEEK);
    let cur = f + ((8 - dow(f)) % 7 + 7 * off) * DAY;
    if (new Date(cur).getUTCMonth() !== p.cm % 12) cur -= WEEK;
    selectWeek(p, rangeInMonth(p, cur, f, l, 6 * DAY));
  };
  // rangeInMonth is the rest of ensureSelectionIsWithinCurrentMonth: cur,
  // the selection's place in the month shown (f to l), when valid; else
  // the nearest valid one, the one going the way the month moved unless the
  // other is in the month too and nearer. len is a range's length after its
  // first day (none for a day, six days for a week).
  const rangeInMonth = (p, cur, f, l, len) => {
    if (validIn(p, cur)) return cur;
    const b = backward(p, cur), fw = forward(p, cur);
    if (b === null || fw === null) return fw === null ? b : fw;
    const overlaps = (w) => f <= w + len && l >= w;
    const [along, against] = cur > p.sel ? [fw, b] : [b, fw];
    if (!overlaps(against)) return along;
    if (!overlaps(along)) return against;
    return Math.abs(cur - fw) < Math.abs(cur - b) ? fw : b;
  };
  // A calendar's table, a new one each time a picker opens (a new popup
  // document): NVDA says a cell's row and column again in a new table.
  let tables = 0;
  // calendar is what every calendar picker has: its step, its right-to-left
  // arrows, its own table, focus on its grid (btn '': not on its Clear or
  // Today button).
  const calendar = (el, kind) => ({ ...stepState(el, kind), rtl: rtlOf(), table: ++tables, btn: '' });
  // dayCalendar is a date's calendar, or a datetime-local's: it starts on
  // the input's date, or today, the nearest valid day (CalendarPicker's
  // getNearestValidRange, getValidRangeNearestToDay); its months are those
  // of min and max (minimumMonth, maximumMonth); Today is disabled when
  // today is outside min / max (isDayOutsideOfRange).
  const dayCalendar = (p, value) => {
    p.wsd = weekStartDay(p.el);
    p.minMonth = p.min === null ? null : monthOf(p.min);
    p.maxMonth = p.max === null ? null : monthOf(p.max);
    p.sel = p.initial = nearest(p, value !== null ? value : today());
    const t = today();
    p.todayOff = (p.min !== null && t < p.min) || (p.max !== null && t > p.max);
    return p;
  };
  const openPicker = (el) => {
    const type = el.type;
    if (type === 'date') {
      const p = { kind: 'date', el, min: parseDate(el.min), max: parseDate(el.max), start: el.value, ...calendar(el, 'date') };
      const value = parseDate(el.value);
      dayCalendar(p, value);
      p.had = value !== null && validIn(p, value);
      open = p;
    } else if (type === 'month') {
      // month_picker.js's YearListView: the input's month, or this month,
      // the nearest valid one. This month is disabled when not valid.
      const p = { kind: 'month', el, min: parseMonth(el.min), max: parseMonth(el.max), start: el.value, ...calendar(el, 'month') };
      const v = parseMonth(el.value);
      p.had = v !== null && validIn(p, v);
      p.sel = p.initial = nearest(p, v !== null ? v : monthOf(today()));
      p.todayOff = !validIn(p, monthOf(today()));
      open = p;
    } else if (type === 'week') {
      const p = { kind: 'week', el, min: parseWeek(el.min), max: parseWeek(el.max), start: el.value, wsd: weekStartDay(el), sel: null, ...calendar(el, 'week') };
      p.minMonth = p.min === null ? null : monthOf(p.min);
      p.maxMonth = p.max === null ? null : monthOf(p.max + 6 * DAY);
      const v = parseWeek(el.value);
      p.had = v !== null && validIn(p, v);
      const from = v !== null ? v : weekStart(today());
      // It shows the month of the week's Thursday (middleDay), then
      // selects the week.
      p.cm = clampMonth(p, monthOf(from + 3 * DAY));
      selectWeek(p, nearest(p, from));
      p.initial = p.sel;
      // This week is disabled outside min / max (isWeekOutsideOfRange).
      const tw = weekStart(today());
      p.todayOff = (p.min !== null && tw < p.min) || (p.max !== null && tw > p.max);
      open = p;
    } else if (type === 'datetime-local') {
      // DateTimeLocalPicker: the calendar (its days, as a date input's)
      // and the time picker, side by side; the value is the date, T, then
      // the time. It opens on the time column of the input's focused field
      // (focusedFieldIndex - 3, past Month, Day and Year), else the grid
      // (col -1).
      const [vd, vt] = el.value.split('T'), mt = el.min.split('T');
      const p = { kind: 'datetime', el, min: parseDate(mt[0]), max: parseDate(el.max.split('T')[0]), had: el.value !== '', start: el.value,
        ...timeState(el, vt || '', mt[1] || ''), ...calendar(el, 'datetime') };
      open = dayCalendar(p, parseDate(vd));
    } else {
      const ts = timeState(el, el.value, el.min);
      open = { kind: 'time', el, ...ts, col: Math.max(0, ts.col), had: ts.hadTime, start: el.value };
    }
    hintName = null;
    nvda();
  };
  // setValue puts the picker's choice into the input, firing input
  // (MultipleFieldsTemporalInputTypeView::PickerIndicatorChooseValue).
  const setValue = (p, v) => {
    if (p.el.value === v) return;
    p.el.value = v;
    fireInput(p.el);
  };
  const pickerValue = (p) => {
    switch (p.kind) {
      case 'date': return dateString(p.sel);
      case 'month': return monthString(p.sel);
      case 'week': return weekString(p.sel);
      case 'datetime': return dateString(p.sel) + 'T' + timeString(p);
    }
    return timeString(p);
  };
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
  const NAV = ['ArrowUp', 'ArrowDown', 'ArrowLeft', 'ArrowRight', 'PageUp', 'PageDown', 'Home', 'End'];
  // dayMove moves the calendar's day for k (onCalendarTableKeyDown),
  // reporting whether it moved: the arrows a day or a week, Home and End
  // to Day.nextHome / nextEnd, each to the nearest valid day that way (on
  // the step, within min / max), or not at all.
  const dayMove = (p, k) => {
    const d = new Date(p.sel), y = d.getUTCFullYear(), m = d.getUTCMonth(), day = d.getUTCDate();
    let to = null;
    switch (k) {
      case 'ArrowLeft': to = backward(p, p.sel - DAY); break;
      case 'ArrowRight': to = forward(p, p.sel + DAY); break;
      case 'ArrowUp': to = backward(p, p.sel - 7 * DAY); break;
      case 'ArrowDown': to = forward(p, p.sel + 7 * DAY); break;
      case 'PageUp':
      case 'PageDown': {
        // Chrome compares the month (months since 1970) with min (a
        // day in milliseconds): with a min from 1970-01-02 on, it never
        // moves. Else it shows the month, kept within min's and max's
        // (setCurrentMonth), then takes the same day in it, or the
        // nearest valid one (ensureSelectionIsWithinCurrentMonth).
        const cm = monthOf(p.sel), next = cm + (k === 'PageUp' ? -1 : 1);
        if (p.min !== null && next - 1970 * 12 < p.min) return false;
        const shown = clampMonth(p, next);
        if (shown === cm) return false;
        const f = monthFirst(shown), l = monthLast(shown);
        to = rangeInMonth(p, ymd(Math.floor(shown / 12), shown % 12, Math.min(day, new Date(l).getUTCDate())), f, l, 0);
        break;
      }
      case 'Home': to = backward(p, day !== 1 ? ymd(y, m, 1) : ymd(y, m - 1, 1)); break;
      case 'End': {
        const last = ymd(y, m + 1, 0);
        to = forward(p, p.sel !== last ? last : ymd(y, m + 2, 0));
        break;
      }
      default: return false;
    }
    if (to === null || to === p.sel) return false;
    p.sel = to;
    return true;
  };
  // timeMove moves in the time picker's columns for k, reporting whether
  // the column or its value changed.
  const timeMove = (p, k) => {
    const c = p.cols[p.col];
    const { vals, i } = columnCells(p, c);
    let to = -1;
    // A one-cell column wraps onto its cell, which keeps the exact value.
    if (vals.length === 1 && ['ArrowUp', 'ArrowDown', 'Home', 'End'].includes(k)) return false;
    switch (k) {
      case 'ArrowLeft': if (p.col > 0) { p.col--; return true; } return false;
      case 'ArrowRight': if (p.col < p.cols.length - 1) { p.col++; return true; } return false;
      case 'ArrowUp': to = i <= 0 ? vals.length - 1 : i - 1; break;
      case 'ArrowDown': to = (i + 1) % vals.length; break;
      case 'Home': to = vals.indexOf(Math.min(...vals)); break;
      case 'End': to = vals.indexOf(Math.max(...vals)); break;
      default: return false;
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
    return true;
  };
  // monthMove is YearListView.onKeyDown in a month picker: by a month, a
  // row of four, a year, to January / December (of the year before /
  // after from there), the nearest valid month that way.
  const monthMove = (p, k) => {
    const i = p.sel, m = i % 12;
    let to;
    switch (k) {
      case 'ArrowLeft': to = backward(p, i - 1); break;
      case 'ArrowUp': to = backward(p, i - 4); break;
      case 'ArrowRight': to = forward(p, i + 1); break;
      case 'ArrowDown': to = forward(p, i + 4); break;
      case 'PageUp': to = backward(p, i - 12); break;
      case 'PageDown': to = forward(p, i + 12); break;
      case 'Home': to = backward(p, m === 0 ? i - 12 : i - m); break;
      case 'End': to = forward(p, m === 11 ? i + 12 : i - m + 11); break;
      default: return;
    }
    if (to !== null) p.sel = to;
  };
  // weekMove is CalendarPicker.onCalendarTableKeyDown in a week picker:
  // every arrow by a week, Page Up / Page Down the month shown, then the
  // week within it, Home / End nextHome / nextEnd.
  const weekMove = (p, k) => {
    const t = p.sel;
    switch (k) {
      case 'ArrowLeft': case 'ArrowUp': selectWeek(p, backward(p, t - WEEK)); break;
      case 'ArrowRight': case 'ArrowDown': selectWeek(p, forward(p, t + WEEK)); break;
      case 'PageUp': case 'PageDown': {
        // Chrome compares the month (months since 1970) with min (a
        // week's Monday in milliseconds), as for a date: with a min
        // much after 1970-01-01, it never moves.
        const to = p.cm + (k === 'PageUp' ? -1 : 1);
        if (p.min !== null && to - 1970 * 12 < p.min) break;
        p.cm = clampMonth(p, to);
        weekInMonth(p);
        break;
      }
      case 'Home': selectWeek(p, backward(p, weekHome(t))); break;
      case 'End': selectWeek(p, forward(p, weekEnd(t))); break;
    }
  };
  // stops is a calendar picker's focus order, which Tab and Shift+Tab move
  // in (none of the pickers has a Tab handler): the grid, its Clear button,
  // its Today button unless disabled (a disabled button isn't focusable),
  // then a datetime-local's time columns (by index). The header's buttons,
  // before the grid, aren't simulated. stopOf is where focus is in it.
  const stops = (p) => {
    const s = ['grid', 'clear'];
    if (!p.todayOff) s.push('today');
    if (p.kind === 'datetime') p.cols.forEach((_, i) => s.push(i));
    return s;
  };
  const stopOf = (p) => p.btn || (p.kind === 'datetime' && p.col >= 0 ? p.col : 'grid');
  // pressButton presses the focused Clear or Today button (its click: Enter
  // as the keypress after the keydown, Space as its keyup).
  //   - Clear (onClearButtonClick): setValueAndClosePopup with an empty
  //     value. Enter in a datetime-local picker is DateTimeLocalPicker's
  //     first, which holds back Enter only on the Today and navigation
  //     buttons: it commits the date and time and closes the popup before
  //     the button's click (low confidence).
  //   - Today, This week (onTodayButtonClick): selectRangeContainingDay of
  //     today, the selection unchanged when that isn't valid (setSelection),
  //     then setSelectionAndCommit: the body's click handler puts it into
  //     the input, and it commits and closes after commitDelayMs (100 ms,
  //     here at once). A datetime-local's setSelectionAndCommit returns
  //     early: DateTimeLocalPicker's click handler puts the date and time
  //     into the input, and it stays open. Enter puts the selection there
  //     first (onBodyKeyDown's and DateTimeLocalPicker's navigation-button
  //     case: Today is a calendar-navigation-button).
  //   - This month (MonthPicker.onTodayButtonClick_): setValueAndClosePopup
  //     with this month, whatever the step.
  const pressButton = (p, enter) => {
    if (p.btn === 'clear') {
      setValue(p, enter && p.kind === 'datetime' && p.sel !== null ? pickerValue(p) : '');
      endPicker();
      return;
    }
    if (p.kind === 'month') {
      setValue(p, monthString(monthOf(today())));
      endPicker();
      return;
    }
    if (p.sel === null) return;
    if (enter) setValue(p, pickerValue(p));
    if (p.kind === 'week') {
      const w = weekStart(today());
      if (validIn(p, w)) selectWeek(p, w);
    } else if (validIn(p, today())) p.sel = today();
    setValue(p, pickerValue(p));
    if (p.kind !== 'datetime') endPicker();
  };
  // buttonKey is a key other than Tab and Escape on the Clear or Today
  // button: Enter and Space press it; the calendar's keys leave a button
  // alone (onCalendarTableKeyDown skips them there), but a datetime-local's
  // Home and End (DateTimeLocalPicker.onKeyDown_) and the month picker's
  // move keys (MonthPicker.onKeyDown_) still put the value into the input.
  const buttonKey = (p, k) => {
    if (k === 'Enter' || k === ' ') { pressButton(p, k === 'Enter'); return; }
    if (p.kind === 'datetime' && (k === 'Home' || k === 'End')) setValue(p, p.sel === null ? '' : pickerValue(p));
    else if (p.kind === 'month' && NAV.includes(k) && p.sel !== null) setValue(p, pickerValue(p));
  };
  const pickerKey = (e) => {
    const p = open;
    // A right-to-left language swaps the calendars' ArrowLeft and
    // ArrowRight (isLocaleRTL), not the time columns'.
    let k = e.key;
    if (p.rtl && !(p.col >= 0)) k = { ArrowLeft: 'ArrowRight', ArrowRight: 'ArrowLeft' }[k] || k;
    if (k === 'Tab' && p.kind !== 'time') {
      const s = stops(p);
      let to = s.indexOf(stopOf(p)) + (e.shiftKey ? -1 : 1);
      // The month picker's grid is its first and Today its last focusable
      // element, and the popup can't take focus, so Blink wraps round them.
      // The other pickers' wrap to the header's buttons, not simulated: Tab
      // past the last stop and Shift+Tab from the grid do nothing.
      if (p.kind === 'month') to = (to + s.length) % s.length;
      else if (to < 0 || to >= s.length) return;
      const st = s[to];
      p.btn = typeof st === 'string' && st !== 'grid' ? st : '';
      if (p.kind === 'datetime') p.col = typeof st === 'number' ? st : -1;
      nvda();
      return;
    }
    if (p.btn && k !== 'Escape') { buttonKey(p, k); return; }
    // A month or week picker with no valid value (min after max) has no
    // selection: Enter and Escape only close it (closePopup).
    if (p.sel === null) { if (k === 'Enter' || k === 'Escape') endPicker(); return; }
    if (k === 'Enter') {
      setValue(p, pickerValue(p));
      endPicker();
      return;
    }
    if (k === 'Escape') {
      const dayBack = p.kind === 'time' || p.sel === p.initial;
      const timeBack = !p.initialTime || sameTime(p.time, p.initialTime);
      if (dayBack && timeBack) { endPicker(); return; }
      if (p.kind === 'week') selectWeek(p, p.initial);
      else if (p.kind !== 'time') p.sel = p.initial;
      if (p.initialTime) p.time = { ...p.initialTime };
      setValue(p, p.had ? pickerValue(p) : '');
      nvda();
      return;
    }
    if (p.kind === 'date') {
      if (dayMove(p, k)) { setValue(p, pickerValue(p)); nvda(); }
      return;
    }
    if (p.kind === 'time') {
      const col = p.col;
      if (timeMove(p, k)) {
        if (p.col === col) setValue(p, pickerValue(p));
        nvda();
      }
      return;
    }
    // The month, week and datetime-local pickers put the value into the
    // input on every move key (month_picker.js, onBodyKeyDown,
    // DateTimeLocalPicker.onKeyDown), unchanged or not: one opened on an
    // empty input fills it.
    const was = p.kind + p.sel + ':' + p.col + ':' + (p.time ? timeString(p) : '');
    if (!NAV.includes(k)) return;
    if (p.kind === 'month') monthMove(p, k);
    else if (p.kind === 'week') weekMove(p, k);
    else if (p.col < 0) dayMove(p, k);
    else timeMove(p, k);
    setValue(p, pickerValue(p));
    if (p.kind + p.sel + ':' + p.col + ':' + (p.time ? timeString(p) : '') !== was) nvda();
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

  // place is a calendar cell's place in the table Chromium gives NVDA
  // (AXTableInfo: FindRows and FindCellsInRow look through the generic
  // containers between the grid and its rows and cells; the weekday labels
  // have no role, so no column headers): its row among the rows ListView
  // shows, six from the row of the first of the month shown (scrollToMonth;
  // addCellIfNecessary keeps them in order, and a row thrown away is hidden,
  // display: none), the row holding day; its column among the row's cells
  // (a week picker's week number cell first, then the days from the
  // language's first day of the week); table, this popup's. Low confidence
  // for the row: it is the row element's place, which a scroll animation
  // or rows added out of order can change.
  const place = (p, cm, day, column) => ({ table: p.table, row: Math.round((rowStart(p, day) - rowStart(p, monthFirst(cm))) / WEEK) + 1, column });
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
    if (p.btn) {
      // The Clear or Today button: a button named by its aria-label, in the
      // grid (CalendarTableView's children; the month picker's are beside
      // its grid).
      return { kind: p.kind, id: 60000000 + (p.btn === 'clear' ? 0 : 1), role: 'button', name: p.btn === 'clear' ? 'Clear' : TODAY[p.kind],
        unselected: true, context: p.kind === 'month' ? [] : [{ role: 'grid', name: '' }] };
    }
    if (p.sel === null) return null;
    if (p.kind === 'date' || (p.kind === 'datetime' && p.col < 0)) {
      return { kind: p.kind, id: 10000000 + Math.floor(p.sel / DAY) + 1000000, role: 'gridcell', name: dayName(el, p.sel),
        current: p.sel === today() ? 'date' : '', context: [{ role: 'grid', name: '' }], ...place(p, monthOf(p.sel), p.sel, (dow(p.sel) - p.wsd + 7) % 7 + 1) };
    }
    if (p.kind === 'month') {
      // A month button (YearListCell): Month.toLocaleString, Blink's
      // formatMonth, the locale's medium month format ("MMMM yyyy" in
      // English: Intl's long month and year). Its Japanese imperial era
      // isn't simulated.
      let name;
      try {
        name = new Intl.DateTimeFormat(lang(el), { year: 'numeric', month: 'long', timeZone: 'UTC' }).format(new Date(monthFirst(p.sel)));
      } catch (e) {
        name = monthString(p.sel);
      }
      return { kind: 'month', id: 40000000 + p.sel, role: 'gridcell', name, context: [{ role: 'grid', name: '' }] };
    }
    if (p.kind === 'week') {
      // A week number cell (WeekNumberCell): formatWeek, Chrome's
      // IDS_AX_CALENDAR_WEEK_DESCRIPTION ("$1, starting on $2") of the
      // week (IDS_FORM_INPUT_WEEK_TEMPLATE, "Week $2, $1", the week two
      // digits, the year four) and its first day's Day.format, in Chrome's
      // English.
      const w = isoWeek(p.sel);
      return { kind: 'week', id: 50000000 + Math.floor(p.sel / WEEK) + 1000000, role: 'gridcell',
        name: 'Week ' + two(w.w) + ', ' + pad4(w.y) + ', starting on ' + dayName(el, p.sel), context: [{ role: 'grid', name: '' }],
        ...place(p, p.cm, p.sel + 3 * DAY, 1) };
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
      colorStart = el.value;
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
    // pickColor gives the colour input whose chooser is open value at once,
    // firing input alone, the chooser staying open: the Mac's Colors panel
    // (color_panel_bridge.mm's didChooseColor:, DidChooseColorInColorPanel,
    // ColorInputType::DidChooseColor).
    pickColor: (value) => {
      const el = colorFor;
      if (typeof value !== 'string' || !el || !el.isConnected || el.matches(':disabled') || el.value === value) return false;
      el.value = value;
      fireInput(el);
      return true;
    },
    // endColor ends the chooser pickColor fed (DidCloseColorPanel, then
    // ColorInputType::DidEndChooser): change, when the value changed since
    // it opened.
    endColor: () => {
      const el = colorFor, start = colorStart;
      colorFor = null;
      colorStart = null;
      if (!el || !el.isConnected || el.value === start) return false;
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
				// Unselected is a button (Clear, Today), not selected.
				Unselected bool `json:"unselected"`
				// Table, Row and Column are a calendar cell's place.
				Table   int `json:"table"`
				Row     int `json:"row"`
				Column  int `json:"column"`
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
	row := &preset.FocusedElement{Role: &v.Role, Name: &v.Name, NodeID: -v.ID}
	if !v.Unselected {
		selected := true
		row.Selected = &selected
	}
	if v.Row > 0 && v.Column > 0 {
		// A calendar cell's place in its table, which NVDA speaks as it
		// changes; VoiceOver's words leave it out (preset's voPopupRow).
		row.TableCell = &preset.BrowseTableCell{Table: v.Table, Row: v.Row, Column: v.Column, GridRow: v.Row, GridColumn: v.Column, RowSpan: 1, ColumnSpan: 1}
	}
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
		item := preset.ContextItem{Role: c.Role, Name: c.Name}
		if c.Role == "listbox" {
			item.ListItems = v.Size // VoiceOver's "N items" entering it (NVDA doesn't use it)
		}
		ctx = append(ctx, item)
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
// document's). VoiceOver's focus moves there too (shadowVO), after NVDA's
// speech.
func popupFocusNVDA(a *announcer, fe *preset.FocusedElement) {
	voPrev := voHeard(a)
	from := len(a.said)
	sayFocusNVDA(a, fe)
	noteFocusSpeechNVDA(a, fe.NodeID, from)
	a.last = fe
	shadowVO(a, fe, voPrev)
}

// pickerButtonFocused reports whether fe is a date, time, month, week or
// datetime-local input (Chromium's Date, InputTime and DateTime roles) with
// Chromium's focus on its picker button ("Show date picker", "Show month
// picker", a button with a popup), no popup open.
func pickerButtonFocused(fe *preset.FocusedElement) bool {
	if fe == nil || fe.NVDAPopup != nil || fe.NVDAFocus == nil || (fe.ChromeRole != "Date" && fe.ChromeRole != "InputTime" && fe.ChromeRole != "DateTime") {
		return false
	}
	in := fe.NVDAFocus
	return in.Role != nil && *in.Role == "button" && in.HasPopup != nil
}

// armPickerButton prepares the page for the key about to reach the focused
// date or time input. Enter, when Chromium's focus is on the input's picker
// button, opens the picker (the page can't see which part of the input has
// focus: see formPopupJS). A key that opens a time or datetime-local picker
// tells the page the field that has focus, for the column the picker opens
// on (focused_field_index in Chrome; a datetime-local's date fields leave
// it on the calendar).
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
	if opens && a.last.NVDAPopup == nil && (a.last.ChromeRole == "InputTime" || a.last.ChromeRole == "DateTime") && a.last.NVDAFocus != nil && a.last.NVDAFocus.Name != nil {
		name, _ := json.Marshal(*a.last.NVDAFocus.Name)
		var ok bool
		_ = evalValue(a, `(() => { const p = window[Symbol.for('aclio.formPopup')]; if (p) p.hint(`+string(name)+`); return true; })()`, &ok)
	}
}
