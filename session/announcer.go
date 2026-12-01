package session

import (
	"fmt"
	"strings"
	"sync"

	"github.com/agenticcliorchestra/aclio-go-browser/engine"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
	"github.com/mxschmitt/playwright-go"
)

// announcer records what a screen reader says as it happens, so that every
// focus change and every change to the focused element is heard, not just
// the state the page ends a turn in, and so is what the page announces in
// its live regions. The page queues the element focused at each such event,
// and the text each live region change speaks (announcerJS); Go turns each
// focus entry into announcements for both screen readers with
// preset.AnnounceAll (VoiceOver's wording from preset.Announce, NVDA's from
// preset.AnnounceNVDA), against the one before, takes each live entry as
// spoken by the readers whose rules speak it, and words an alert NVDA
// reports (sayAlertNVDA). Each item is marked with which screen readers say
// it. The queue is processed in the background when the page signals, after
// each action Perform runs, and when the announcements are taken.
type announcer struct {
	mu   sync.Mutex
	lang preset.Language
	page playwright.Page        // the active tab, whose queue is read
	cdp  playwright.CDPSession  // on page
	last *preset.FocusedElement // the element announced last, nil after focus was lost
	said []preset.Announcement  // announced since the last TakeAnnouncements
	// nvda is the simulated NVDA's state (mode, reading cursor), shared with
	// the Browser; guarded by mu while a exists.
	nvda *nvdaState

	signal chan struct{} // the page has queued something
	done   chan struct{} // closed by Close
}

// announcerSignal is the function the page calls to wake the background
// processing.
const announcerSignal = "__aclioAnnouncerSignal"

// announcerJS installs the page side. Its queue holds, in the order they
// happen, {kind: "focus", el} entries, {kind: "live", politeness, text, who}
// entries (who: 'v' VoiceOver, 'n' NVDA, 'b' both), {kind: "alert", el,
// parts} entries (an alert NVDA reports), {kind: "batch", json} entries (a
// delivery's DOM changes as data, liveBatch, queued before what the
// delivery made the screen readers say) and {kind: "clip", text} entries
// (text the page put on the clipboard, for NVDA+C); next() hands over a
// focus entry's element (the document when focus was lost), a live entry's
// text behind its who, an alert as 'a' and its parts' kinds (the elements
// then from alertPart), a batch's JSON behind 'd' and a clipboard entry's
// text behind 'c'.
//
// Focus: it queues the focused element on every focusin, on input / change
// events of the focused element, and on changes to the attributes of the
// focused element or its active descendant that a screen reader announces;
// it queues the document when focus is lost.
//
// Live regions (from DOMContentLoaded on, so the parser filling the page is
// silent): it queues what a screen reader speaks for each change inside an
// aria-live / alert / status / log region, coalesced per region over one
// MutationObserver delivery (one microtask checkpoint), following the
// screen-reader rules, VoiceOver's: only a change aria-relevant covers
// (additions / text changes / removals) that changes what is rendered is
// spoken, as the whole region when aria-atomic, else as the change alone;
// hidden content, blank text, busy regions, aria-live="off" and regions
// inserted already filled (except alerts) stay silent; a busy region is
// spoken once when it stops being busy; replacing text with identical text
// (compared exactly) is silent; a region outside the active aria-modal
// dialog is silent, since Chromium on macOS prunes everything outside it. A
// removed node can't be styled, so stylesheet-hidden text removed from a
// region that lists removals is spoken. NVDA's are its own (nvdaPass,
// nvdaAlerts): what its live region support makes of Chromium's IA2 events
// on Windows.
//
// It runs in every new document (an init script) and in the active tab's
// current one.
const announcerJS = `(() => {
  if (window.__aclioAnnouncer) return;
  const MAX = 1000;     // queue entries
  const TEXT_MAX = 1024; // characters of one live announcement
  const q = [];
  const signal = () => {
    try {
      const p = window.` + announcerSignal + ` && window.` + announcerSignal + `();
      if (p && p.catch) p.catch(() => {});
    } catch (e) {}
  };
  // Each entry is stamped with the time, so the queues of a page's frames
  // are read in the order things happened.
  const push = (x) => { x.t = performance.timeOrigin + performance.now(); if (q.length >= MAX) q.shift(); q.push(x); signal(); };
  const focused = () => {
    const el = document.activeElement;
    return el && el !== document.body && el !== document.documentElement ? el : null;
  };
  // Focus inside an iframe is recorded by the iframe's own document: its
  // <iframe> element, which is the parent's active element then, isn't.
  const isFrame = (el) => el.tagName === 'IFRAME' || el.tagName === 'FRAME';
  const record = () => { const el = focused(); if (el && !isFrame(el)) push({ kind: 'focus', el }); };
  // The <select> emulation (selectmenu.go) calls it when its dropdown opens,
  // moves or closes, which no DOM event shows.
  window[Symbol.for('aclio.announceFocus')] = record;
  document.addEventListener('focusin', record, true);
  // Focus is lost when nothing in the page has it any more. In an iframe,
  // focus that moved out of the frame (to the page around it) isn't lost.
  document.addEventListener('focusout', (e) => {
    if (!e.relatedTarget) setTimeout(() => {
      if (window.top !== window && !document.hasFocus()) return;
      if (!focused()) push({ kind: 'focus', el: document });
    }, 0);
  }, true);
  for (const type of ['input', 'change']) {
    document.addEventListener(type, (e) => { if (e.target === document.activeElement) record(); }, true);
  }
  const WATCH = ['aria-checked', 'aria-pressed', 'aria-selected', 'aria-expanded', 'aria-disabled',
    'aria-invalid', 'aria-required', 'aria-readonly', 'aria-activedescendant', 'aria-valuenow',
    'aria-valuetext', 'aria-label', 'aria-labelledby', 'aria-describedby', 'aria-description',
    'aria-hidden', 'aria-level', 'aria-posinset', 'aria-setsize', 'disabled', 'checked',
    'selected', 'value', 'required', 'readonly', 'hidden', 'open', 'title'];
  new MutationObserver((ms) => {
    const el = focused();
    if (!el) return;
    const adId = el.getAttribute('aria-activedescendant');
    if (ms.some((m) => m.target === el || (adId && m.target.id === adId))) record();
  }).observe(document, { attributes: true, subtree: true, attributeFilter: WATCH });

  // Live regions.
  const elOf = (n) => (n && n.nodeType === 1 ? n : n && n.parentElement);
  const roleOf = (el) => (el.getAttribute('role') || '').trim().split(/\s+/)[0].toLowerCase();
  // regionOf is the live region n is in: the nearest element (n or an
  // ancestor) with a valid aria-live, else a live role. An explicit aria-live
  // wins over the role's default.
  const regionOf = (n) => {
    for (let el = elOf(n); el; el = el.parentElement) {
      const live = (el.getAttribute('aria-live') || '').trim().toLowerCase();
      if (live === 'assertive' || live === 'polite' || live === 'off') return { root: el, politeness: live };
      const role = roleOf(el);
      if (role === 'alert') return { root: el, politeness: 'assertive' };
      if (role === 'status' || role === 'log') return { root: el, politeness: 'polite' };
    }
    return null;
  };
  // atomicOf is the element spoken whole for a change at n, or null when only
  // the change is spoken: the nearest aria-atomic up to the region's root
  // decides, else the role's default (true for alert and status).
  const atomicOf = (n, region) => {
    for (let el = elOf(n); el; el = el.parentElement) {
      const a = (el.getAttribute('aria-atomic') || '').trim().toLowerCase();
      if (a === 'true') return el;
      if (a === 'false') return null;
      if (el === region.root) break;
    }
    const role = roleOf(region.root);
    return role === 'alert' || role === 'status' ? region.root : null;
  };
  const DEFAULT_RELEVANT = new Set(['additions', 'text']);
  const relevantOf = (n, region) => {
    for (let el = elOf(n); el; el = el.parentElement) {
      const r = (el.getAttribute('aria-relevant') || '').trim().toLowerCase();
      if (r) {
        const t = r.split(/\s+/);
        return t.includes('all') ? new Set(['additions', 'removals', 'text']) : new Set(t);
      }
      if (el === region.root) break;
    }
    return DEFAULT_RELEVANT;
  };
  const busy = (n) => { const el = elOf(n); return !!(el && el.closest('[aria-busy="true" i]')); };
  // hidden: n isn't rendered, or is left out of the accessibility tree.
  const hidden = (n) => {
    const el = elOf(n);
    if (!el || !el.isConnected) return true;
    if (el.closest('[aria-hidden="true" i], [hidden]')) return true;
    if (el.checkVisibility) return !el.checkVisibility({ visibilityProperty: true });
    const s = getComputedStyle(el);
    return s.display === 'none' || s.visibility === 'hidden';
  };
  // VoiceOver: Chromium on macOS prunes its accessibility tree to the active
  // aria-modal dialog (Blink's ariaModalPrunesAXTree, set on Mac and Android
  // only), so a live region outside it is silent to VoiceOver. NVDA, on
  // Windows, still hears it. As Blink's UpdateActiveAriaModalDialog: focus
  // moving inside a modal dialog (role dialog or alertdialog with
  // aria-modal="true", or a native modal <dialog>) makes it the active one;
  // focus on the dialog itself keeps it only if it already was; focus moving
  // anywhere else ends it, unless onto an element containing the dialog (the
  // body when focus is lost), as does the dialog leaving the page, being
  // hidden or no longer being modal.
  let activeModal = null;
  const parentOf = (x) => x.parentNode || x.host || null; // across shadow roots
  const within = (n, root) => { for (let x = n; x; x = parentOf(x)) if (x === root) return true; return false; };
  const isModal = (el) => el.nodeType === 1 && (
    (el.tagName === 'DIALOG' && el.matches(':modal'))
    || ((roleOf(el) === 'dialog' || roleOf(el) === 'alertdialog')
      && (el.getAttribute('aria-modal') || '').trim().toLowerCase() === 'true'));
  const modalNow = () => {
    if (activeModal && (!activeModal.isConnected || !isModal(activeModal) || hidden(activeModal))) activeModal = null;
    return activeModal;
  };
  const focusMoved = (f) => {
    modalNow();
    if (!f) return;
    let m = null;
    for (let x = f; x && !m; x = parentOf(x)) if (isModal(x)) m = x;
    if (m) {
      if (m !== f) activeModal = m;
      else if (activeModal !== m) activeModal = null;
    } else if (activeModal && !within(activeModal, f)) {
      activeModal = null;
    }
  };
  document.addEventListener('focusin', (e) => focusMoved(e.composedPath()[0]), true);
  {
    let f = document.activeElement;
    while (f && f.shadowRoot && f.shadowRoot.activeElement) f = f.shadowRoot.activeElement;
    if (f && f !== document.body) focusMoved(f);
  }
  // prunedForVoiceOver: n is outside the active aria-modal dialog.
  const prunedForVoiceOver = (n) => { const m = modalNow(); return !!m && !within(n, m); };
  const SKIP = new Set(['SCRIPT', 'STYLE', 'TEMPLATE', 'NOSCRIPT']);
  // textOf is n's rendered text as a screen reader reads it, hidden parts
  // left out. It is raw: norm collapses its whitespace for speaking, but
  // comparisons use it as is, so a repeat an app forces with an NBSP or a
  // thin space counts as a change. A removed (detached) node has no
  // rendering, so all its text counts; css=false reads an attached one the
  // same way, so the two sides of a replacement compare alike.
  const textOf = (n, css = true) => {
    const out = [];
    const walk = (n) => {
      const styled = css && n.isConnected;
      if (n.nodeType === 3) {
        const p = n.parentElement;
        if (!(styled && p && getComputedStyle(p).visibility === 'hidden')) out.push(n.data);
        return;
      }
      if (n.nodeType !== 1 || SKIP.has(n.tagName)) return;
      if ((n.getAttribute('aria-hidden') || '').toLowerCase() === 'true' || n.hasAttribute('hidden')) return;
      const display = styled ? getComputedStyle(n).display : 'inline';
      if (display === 'none') return;
      if (n.tagName === 'BR') { out.push(' '); return; }
      if (n.tagName === 'IMG') { out.push(' ' + (n.getAttribute('alt') || '') + ' '); return; }
      const block = !display.startsWith('inline') && display !== 'contents';
      if (block) out.push(' ');
      for (const c of n.childNodes) walk(c);
      if (block) out.push(' ');
    };
    walk(n);
    return out.join('');
  };
  const norm = (s) => s.replace(/\s+/g, ' ').trim();
  const cap = (s) => {
    if (s.length <= TEXT_MAX) return s;
    let end = TEXT_MAX;
    const c = s.charCodeAt(end - 1);
    if (c >= 0xd800 && c <= 0xdbff) end--; // don't split a surrogate pair
    return s.slice(0, end) + '…';
  };
  // What one MutationObserver delivery makes each screen reader say: vo is
  // VoiceOver's (the rules above), nv NVDA's (nvdaPass), alerts the alerts
  // NVDA reports as objects (nvdaAlerts). flush queues them: an entry both
  // say alike once, for both.
  let vo = [], nv = [], alerts = [];
  // say speaks, for VoiceOver, a change to the live region whose root is
  // root; nothing outside the active aria-modal dialog.
  const say = (root, politeness, raw) => {
    const text = norm(raw);
    if (text && !prunedForVoiceOver(root)) vo.push({ politeness, text: cap(text) });
  };
  const sayNVDA = (politeness, raw) => {
    const text = norm(raw);
    if (text) nv.push({ politeness, text: cap(text) });
  };
  const alertsIn = (n) => n.nodeType !== 1 ? []
    : (roleOf(n) === 'alert' ? [n] : []).concat(
      Array.from(n.querySelectorAll('[role~="alert" i]')).filter((el) => roleOf(el) === 'alert'));
  // sayInserted speaks, for VoiceOver, the alerts inserted (or revealed)
  // with n: n itself when it is an alert's root, else the alerts inside it.
  // Other regions inserted already filled stay silent.
  const sayInserted = (n) => {
    for (const el of alertsIn(n)) {
      const r = regionOf(el);
      if (r && r.root === el && r.politeness !== 'off' && !hidden(el) && !busy(el)) say(el, r.politeness, textOf(el));
    }
  };
  const flush = () => {
    for (const a of alerts) push(a);
    let j = 0;
    for (const v of vo) {
      let k = j;
      while (k < nv.length && nv[k].text !== v.text) k++;
      if (k === nv.length) { push({ kind: 'live', who: 'v', ...v }); continue; }
      for (; j < k; j++) push({ kind: 'live', who: 'n', ...nv[j] });
      push({ kind: 'live', who: 'b', ...v });
      j = k + 1;
    }
    for (; j < nv.length; j++) push({ kind: 'live', who: 'n', ...nv[j] });
    vo = []; nv = []; alerts = [];
  };

  // NVDA, as its in-process live region support (nvdaHelper's
  // ia2LiveRegions) hears Chromium on Windows. Chromium fires
  // IA2_EVENT_TEXT_INSERTED on each object whose hypertext changed (its text,
  // each child object one embedded character), for the range it guesses
  // changed (ComputeHypertextRemovedAndInserted): from the first difference
  // to the last, widened to whole runs of text, as the text isn't editable;
  // an embedded object is the same only when it is the same object, so a
  // remounted element is new even with the same text, while text set to what
  // it was is no change at all. NVDA speaks it when the object's region
  // (container-live) is polite or assertive, its root isn't aria-busy
  // (container-busy, the root's alone) and the object isn't editable: the
  // inserted text itself when the root's aria-relevant has "text" (or is
  // unset or "all"), the inserted objects' text when it has "additions";
  // or, when the object is aria-atomic (its own aria-atomic, or the role's)
  // or the root is and the object has an atomic ancestor, that ancestor's
  // whole text instead (findAriaAtomic). Removals are never spoken. An
  // aria-label or aria-description change speaks the new name or description
  // (EVENT_OBJECT_NAMECHANGE, DESCRIPTIONCHANGE) when "text" is relevant.
  // Busy ending says nothing. Inserted alerts are NVDA's event_alert
  // (nvdaAlerts), apart from all this.
  const ownAtomic = (el) => {
    const a = (el.getAttribute('aria-atomic') || '').trim().toLowerCase();
    if (a && a !== 'undefined') return a !== 'false'; // Blink's AriaBooleanAttribute
    const role = roleOf(el);
    return role === 'alert' || role === 'status';
  };
  const nvdaAtomic = (obj, root) => {
    const rootAtomic = ownAtomic(root);
    for (let el = obj; el; el = el.parentElement) {
      if (ownAtomic(el)) return el;
      if (!rootAtomic || el === root) return null;
    }
    return null;
  };
  const liveOff = (el) => (el.getAttribute('aria-live') || '').trim().toLowerCase() === 'off';
  const nameOf = (el) => [el.getAttribute('aria-label') || (el.tagName === 'IMG' && el.getAttribute('alt')) || el.getAttribute('title') || '',
    el.getAttribute('aria-description') || ''].filter((s) => s.trim()).join(' ');
  // The hypertext of obj, before this delivery (old) or now: characters, and
  // {o: element} for each child object. Before is found by undoing the
  // delivery's records.
  const hypertexts = (ms) => {
    const oldData = new Map(), oldAttrs = new Map(), lists = new Map();
    for (const m of ms) {
      if (m.type === 'characterData') {
        if (!oldData.has(m.target)) oldData.set(m.target, m.oldValue);
      } else if (m.type === 'attributes') {
        let a = oldAttrs.get(m.target);
        if (!a) oldAttrs.set(m.target, (a = new Map()));
        if (!a.has(m.attributeName)) a.set(m.attributeName, m.oldValue);
      } else {
        let l = lists.get(m.target);
        if (!l) lists.set(m.target, (l = []));
        l.push(m);
      }
    }
    const attr = (el, name, old) => {
      const a = old && oldAttrs.get(el);
      return a && a.has(name) ? a.get(name) : el.getAttribute(name);
    };
    const kids = (n, old) => {
      const out = Array.from(n.childNodes);
      const l = old && lists.get(n);
      if (l) {
        for (let i = l.length - 1; i >= 0; i--) {
          const m = l[i];
          m.addedNodes.forEach((x) => { const j = out.indexOf(x); if (j >= 0) out.splice(j, 1); });
          let at = 0;
          if (m.previousSibling) {
            at = out.indexOf(m.previousSibling) + 1;
            if (at === 0) { const k = m.nextSibling ? out.indexOf(m.nextSibling) : -1; at = k >= 0 ? k : out.length; }
          }
          out.splice(at, 0, ...m.removedNodes);
        }
      }
      return out;
    };
    const hiddenEl = (el, old) => (attr(el, 'aria-hidden', old) || '').trim().toLowerCase() === 'true'
      || attr(el, 'hidden', old) !== null || (el.isConnected && getComputedStyle(el).display === 'none');
    return (obj, old) => {
      const out = [];
      for (const c of kids(obj, old)) {
        if (c.nodeType === 3) {
          const p = c.parentElement;
          if (c.isConnected && p && getComputedStyle(p).visibility === 'hidden') continue;
          for (const ch of (old && oldData.has(c) ? oldData.get(c) : c.data)) out.push(ch);
        } else if (c.nodeType === 1 && !SKIP.has(c.tagName) && !hiddenEl(c, old)) {
          out.push(c.tagName === 'BR' ? '\n' : { o: c });
        }
      }
      // Laid out, white space collapses (not a no-break or thin space).
      const ht = [];
      for (const t of out) {
        const space = typeof t === 'string' && /[ \t\n\r\f]/.test(t);
        if (space && (!ht.length || ht[ht.length - 1] === ' ')) continue;
        ht.push(space ? ' ' : t);
      }
      if (ht[ht.length - 1] === ' ') ht.pop();
      return ht;
    };
  };
  // inserted is the part of hypertext n Chromium reports inserted over o.
  const inserted = (o, n) => {
    const same = (a, b) => (typeof a === 'string' ? a === b : typeof b !== 'string' && a.o === b.o);
    const text = (h, i) => i < h.length && typeof h[i] === 'string';
    const textEnd = (h, i) => i < h.length && typeof h[h.length - 1 - i] === 'string';
    let p = 0, prefix = 0;
    while (p < o.length && p < n.length && same(o[p], n[p])) {
      p++;
      if (!text(o, p) && !text(n, p)) prefix = p;
    }
    let s = 0, suffix = 0;
    while (prefix + s < o.length && prefix + s < n.length && same(o[o.length - 1 - s], n[n.length - 1 - s])) {
      s++;
      if (!textEnd(o, s) && !textEnd(n, s)) suffix = s;
    }
    return n.slice(prefix, n.length - suffix);
  };
  // nvdaPass speaks, for NVDA, the changes of delivery ms.
  const nvdaPass = (ms, insideAdded) => {
    const hyper = hypertexts(ms);
    // objText is nvdaHelper's getTextFromIAccessible: the object's text,
    // each child object read by its own (an aria-live="off" one left out);
    // with none, its name and description.
    const objText = (el) => {
      let s = '', got = false;
      for (const t of hyper(el, false)) {
        if (typeof t === 'string') { s += t; if (/\S/.test(t)) got = true; }
        else if (!liveOff(t.o)) { const x = objText(t.o); if (x) { s += x; got = true; } }
      }
      return got ? s + ' ' : nameOf(el);
    };
    const objs = [];
    const event = (n) => { if (n && n.isConnected && !objs.includes(n)) objs.push(n); };
    const named = [];
    for (const m of ms) {
      if (m.type === 'childList') event(m.target.nodeType === 1 ? m.target : null);
      else if (m.type === 'characterData') event(m.target.parentElement);
      else if (m.attributeName === 'hidden' || m.attributeName === 'aria-hidden') event(m.target.parentElement);
      else if (m.attributeName === 'aria-label' || m.attributeName === 'aria-description') named.push(m);
    }
    const speakable = (obj) => {
      if (insideAdded(obj) || hidden(obj) || obj.isContentEditable || obj.tagName === 'INPUT' || obj.tagName === 'TEXTAREA') return null;
      const r = regionOf(obj);
      if (!r || r.politeness === 'off' || (r.root.getAttribute('aria-busy') || '').trim().toLowerCase() === 'true') return null;
      const rel = (r.root.getAttribute('aria-relevant') || '').trim().toLowerCase();
      const all = !rel || rel === 'all';
      return { r, text: all || rel.includes('text'), additions: all || rel.includes('additions') };
    };
    for (const obj of objs) {
      const s = speakable(obj);
      if (!s || (!s.text && !s.additions)) continue;
      const ins = inserted(hyper(obj, true), hyper(obj, false));
      if (!ins.length) continue;
      const atomic = nvdaAtomic(obj, s.r.root);
      if (atomic) { sayNVDA(s.r.politeness, objText(atomic)); continue; }
      let text = '';
      for (const t of ins) {
        if (typeof t === 'string') { if (s.text) text += t; }
        else if (s.additions && !liveOff(t.o)) text += objText(t.o);
      }
      sayNVDA(s.r.politeness, text);
    }
    for (const m of named) {
      const el = m.target;
      const now = el.getAttribute(m.attributeName) || '';
      if (now === (m.oldValue || '') || !now.trim() || (roleOf(el) === '' && (el.tagName === 'DIV' || el.tagName === 'SPAN'))) continue;
      const s = speakable(el);
      if (!s || !s.text) continue;
      const atomic = nvdaAtomic(el, s.r.root);
      sayNVDA(s.r.politeness, atomic ? objText(atomic) : now);
    }
  };
  // nvdaAlerts are NVDA's event_alert for the alerts inserted or revealed
  // with each of ns (Chromium's ALERT event, EVENT_SYSTEM_ALERT): an alert
  // with content, unless focus is in it. Go words it as NVDA does: the
  // alert as an object, then those of its descendants it reads (see
  // alertParts).
  const nvdaAlerts = (ns) => {
    const seen = new Set();
    for (const n of ns) {
      for (const el of alertsIn(n)) {
        if (seen.has(el) || hidden(el) || el.contains(document.activeElement)) continue;
        seen.add(el);
        if (!el.children.length && !norm(el.textContent) && !nameOf(el)) continue;
        alerts.push({ kind: 'alert', el, text: norm(textOf(el)), parts: alertParts(el) });
      }
    }
  };
  // alertParts are the descendants of an alert NVDA reads after it, each
  // with its kind: 'f' focusable, 's' a heading, list or list item, 't' the
  // static text of a paragraph (a string). Go keeps the focusable ones
  // alone when the alert has a description (its text).
  const FOCUSABLE = 'a[href], button, input, select, textarea, summary, iframe, [tabindex], [contenteditable]:not([contenteditable="false" i])';
  const alertParts = (alert) => {
    const out = [];
    const walk = (el) => {
      for (const c of el.children) {
        if (SKIP.has(c.tagName) || hidden(c)) continue;
        const role = roleOf(c);
        if (c.matches(FOCUSABLE) && !c.matches(':disabled')) out.push(['f', c]);
        else if (/^H[1-6]$/.test(c.tagName) || c.tagName === 'UL' || c.tagName === 'OL' || c.tagName === 'LI'
          || role === 'heading' || role === 'list' || role === 'listitem') out.push(['s', c]);
        else if (c.tagName === 'P' || role === 'paragraph') {
          for (const t of c.childNodes) if (t.nodeType === 3 && norm(t.data)) out.push(['t', norm(t.data)]);
        }
        walk(c);
      }
    };
    walk(alert);
    return out;
  };
  // The batch: one delivery's changes as data, with no screen reader's rules
  // in it, for Go (liveBatch). Kept are the records inside a live region
  // (an element with aria-live or a live role, "off" included), those that
  // insert or reveal an alert, and those that end an aria-busy. Recorded
  // with them, each node by an id that stays the same while the document
  // lives: the whole subtree of each such region, alert, and the regions in
  // or around an element no longer busy; the subtrees the records removed
  // (detached, so with no styles); the ancestors of all those, and of the
  // focused element (attributes alone, "partial"); and the records' other
  // nodes. Each element has its attributes that matter to the rules
  // (BATCH_ATTRS), its tag, editability, focusability, and, while attached,
  // its computed display and visibility, whether it is rendered
  // (checkVisibility) and whether it is a modal dialog (:modal); each text
  // node its data. Old text and attribute values are in the records.
  const BATCH_ATTRS = ['role', 'aria-live', 'aria-atomic', 'aria-relevant', 'aria-busy', 'aria-hidden', 'hidden',
    'aria-label', 'aria-description', 'aria-modal', 'alt', 'title'];
  const BATCH_NODES = 5000; // nodes recorded in one batch, at most
  const ids = new WeakMap();
  let lastID = 0;
  const idOf = (n) => {
    if (!n) return 0;
    let id = ids.get(n);
    if (!id) { id = ++lastID; ids.set(n, id); }
    return id;
  };
  const batchOf = (ms) => {
    const roots = new Set();
    const regionAt = (n) => { const r = regionOf(n); if (r) roots.add(r.root); return !!r; };
    const alertsAt = (n) => { const a = n.isConnected ? alertsIn(n) : []; a.forEach((el) => roots.add(el)); return a.length > 0; };
    const kept = ms.filter((m) => {
      let keep = regionAt(m.target);
      if (m.type === 'childList') m.addedNodes.forEach((n) => { if (alertsAt(n)) keep = true; });
      if (m.type !== 'attributes') return keep;
      const el = m.target;
      if (m.attributeName === 'aria-busy') {
        const ended = (m.oldValue || '').trim().toLowerCase() === 'true' && (el.getAttribute('aria-busy') || '').trim().toLowerCase() !== 'true';
        if (!ended) return keep;
        el.querySelectorAll('[aria-live], [role]').forEach((x) => { const r = regionOf(x); if (r && r.root === x) roots.add(x); });
        return true;
      }
      if (m.attributeName === 'hidden' || m.attributeName === 'aria-hidden' || m.attributeName === 'role') {
        if (alertsAt(el)) keep = true;
      }
      return keep;
    });
    if (!kept.length) return null;
    const nodes = {};
    let count = 0, truncated = false;
    const record = (n, partial) => {
      const id = idOf(n);
      const had = nodes[id];
      if (had && (partial || !had.partial)) return id;
      if (!had && count >= BATCH_NODES) { truncated = true; return id; }
      if (!had) count++;
      const p = n.parentNode;
      const x = { t: n.nodeType, parent: p && p.nodeType === 1 ? idOf(p) : 0, connected: n.isConnected };
      if (n.nodeType === 3) x.data = n.data;
      if (n.nodeType === 1) {
        x.tag = n.tagName;
        x.attrs = {};
        for (const a of BATCH_ATTRS) if (n.hasAttribute(a)) x.attrs[a] = n.getAttribute(a);
        x.editable = n.isContentEditable;
        x.focusable = n.matches(FOCUSABLE) && !n.matches(':disabled');
        if (n.isConnected) {
          const s = getComputedStyle(n);
          x.display = s.display;
          x.visibility = s.visibility;
          x.visible = n.checkVisibility ? n.checkVisibility({ visibilityProperty: true }) : s.display !== 'none' && s.visibility !== 'hidden';
          try { x.modal = n.matches(':modal'); } catch (e) { x.modal = false; }
        }
      }
      if (partial) x.partial = true;
      else x.children = Array.from(n.childNodes, idOf);
      nodes[id] = x;
      return id;
    };
    const subtree = (n) => { record(n, false); n.childNodes.forEach(subtree); };
    const ancestors = (n) => { for (let p = n && n.parentNode; p && p.nodeType === 1; p = p.parentNode) record(p, true); };
    for (const root of roots) { subtree(root); ancestors(root); }
    const records = kept.map((m) => {
      m.removedNodes.forEach(subtree);
      for (const n of [m.target, ...m.addedNodes, m.previousSibling, m.nextSibling]) {
        if (n) { record(n, true); ancestors(n); }
      }
      const r = { type: m.type, target: idOf(m.target) };
      if (m.type === 'childList') {
        r.added = Array.from(m.addedNodes, idOf);
        r.removed = Array.from(m.removedNodes, idOf);
        r.prev = idOf(m.previousSibling);
        r.next = idOf(m.nextSibling);
      } else {
        if (m.type === 'attributes') r.attr = m.attributeName;
        r.old = m.oldValue;
      }
      return r;
    });
    const f = focused();
    if (f) { record(f, true); ancestors(f); }
    return JSON.stringify({ records, nodes, focus: idOf(f), truncated });
  };

  const busyRegions = new Set(); // regions changed while busy, spoken when it ends
  const observeLive = () => new MutationObserver((ms) => {
    const batch = batchOf(ms);
    if (batch) push({ kind: 'batch', json: batch });
    const units = new Map(); // per region (or atomic element), in the order first changed
    const unitOf = (n, region) => {
      const atomic = atomicOf(n, region);
      const key = atomic || region.root;
      let u = units.get(key);
      if (!u) {
        // audible: a relevant change to what is rendered, the only kind
        // that is spoken (a removed node can't be styled, so only its
        // attribute-hidden parts are known to be silent).
        u = { region, atomic, pieces: [], added: [], removed: [], textChanged: false, audible: false };
        units.set(key, u);
      }
      return u;
    };
    let released = false;
    // A node added in this delivery is read whole as it is now, so changes
    // made inside it in the same delivery are already in its text.
    const added = new Set();
    for (const m of ms) if (m.type === 'childList') m.addedNodes.forEach((n) => added.add(n));
    const insideAdded = (n) => {
      for (let x = n; x; x = x.parentNode) if (added.has(x)) return true;
      return false;
    };
    // What NVDA hears an alert event for: the nodes inserted (outermost) and
    // revealed.
    const shown = Array.from(added).filter((n) => n.isConnected && !insideAdded(n.parentNode));
    for (const m of ms) {
      if (m.type === 'attributes') {
        const el = m.target;
        if (m.attributeName === 'aria-label' || m.attributeName === 'aria-description') continue; // NVDA's alone
        const was = (m.oldValue || '').trim().toLowerCase();
        const now = (el.getAttribute(m.attributeName) || '').trim().toLowerCase();
        if (m.attributeName === 'aria-busy') {
          if (was === 'true' && now !== 'true') {
            const r = regionOf(el);
            if (r) busyRegions.add(r.root);
            released = true;
          }
          continue;
        }
        const revealed = m.attributeName === 'role' ? was !== 'alert' && roleOf(el) === 'alert'
          : m.attributeName === 'hidden' ? m.oldValue !== null && !el.hasAttribute('hidden')
          : was === 'true' && now !== 'true'; // aria-hidden
        if (!revealed || hidden(el)) continue;
        shown.push(el);
        const r = regionOf(el);
        if (!r || r.root === el || m.attributeName === 'role') { sayInserted(el); continue; }
        if (r.politeness === 'off' || busy(el)) { if (busy(el)) busyRegions.add(r.root); continue; }
        if (relevantOf(el, r).has('additions')) {
          const u = unitOf(el, r);
          const t = textOf(el);
          u.added.push(t);
          u.pieces.push(t);
          if (norm(t)) u.audible = true;
        }
        continue;
      }
      if (insideAdded(m.target)) continue;
      const r = regionOf(m.target);
      if (m.type === 'childList') {
        if (!r) { m.addedNodes.forEach(sayInserted); continue; }
        if (r.politeness === 'off') continue;
        if (busy(m.target)) { busyRegions.add(r.root); continue; }
        const rel = relevantOf(m.target, r);
        const u = unitOf(m.target, r);
        for (const n of m.removedNodes) {
          const t = textOf(n);
          u.removed.push(t);
          if (rel.has('removals')) {
            u.pieces.push(t);
            if (norm(t)) u.audible = true;
          }
        }
        for (const n of m.addedNodes) {
          if (n.nodeType === 1 && regionOf(n).root === n) { sayInserted(n); continue; } // a region inserted into a region
          if (!n.isConnected) continue; // added and removed again
          u.added.push(textOf(n, false)); // compared with the removed nodes, which can't be styled
          if (rel.has('additions') && !hidden(n)) {
            const t = textOf(n);
            u.pieces.push(t);
            if (norm(t)) u.audible = true;
          }
        }
      } else if (m.type === 'characterData') {
        if (!r || r.politeness === 'off' || m.oldValue === m.target.data) continue;
        if (busy(m.target)) { busyRegions.add(r.root); continue; }
        if (hidden(m.target)) continue;
        const u = unitOf(m.target, r);
        u.textChanged = true;
        if (relevantOf(m.target, r).has('text')) {
          u.pieces.push(textOf(m.target));
          u.audible = true;
        }
      }
    }
    // A region that stopped being busy is spoken whole, once, and its other
    // changes in this delivery with it (VoiceOver; NVDA says nothing).
    const spoken = new Set();
    if (released) {
      for (const root of Array.from(busyRegions)) {
        if (!root.isConnected) { busyRegions.delete(root); continue; }
        if (busy(root)) continue;
        busyRegions.delete(root);
        spoken.add(root);
        const r = regionOf(root);
        if (r && r.politeness !== 'off' && !hidden(root)) say(root, r.politeness, textOf(root));
      }
    }
    const join = (a) => a.join(' ');
    for (const u of units.values()) {
      if (spoken.has(u.region.root) || !u.audible) continue;
      // Replacing nodes with ones of identical (raw) text changed nothing
      // VoiceOver hears.
      if (!u.textChanged && join(u.added) === join(u.removed)) continue;
      if (u.atomic) {
        if (!hidden(u.atomic)) say(u.region.root, u.region.politeness, textOf(u.atomic));
      } else {
        say(u.region.root, u.region.politeness, join(u.pieces));
      }
    }
    nvdaAlerts(shown);
    nvdaPass(ms, insideAdded);
    flush();
  }).observe(document, {
    childList: true, characterData: true, characterDataOldValue: true, subtree: true, attributes: true,
    attributeOldValue: true, attributeFilter: ['aria-busy', 'hidden', 'aria-hidden', 'role', 'aria-label', 'aria-description'],
  });
  if (document.readyState === 'loading') document.addEventListener('DOMContentLoaded', observeLive, { once: true });
  else observeLive();

  // The clipboard: the text the page puts there, by a copy or cut (its own
  // clipboardData when a handler set it, else the selection, read after the
  // page's handlers ran) or navigator.clipboard.writeText. NVDA's own copy is
  // recorded in Go instead.
  const clip = (text) => push({ kind: 'clip', text: String(text).slice(0, 100000) });
  const selected = () => {
    const el = document.activeElement;
    try {
      if ((el instanceof HTMLInputElement || el instanceof HTMLTextAreaElement) && el.selectionEnd > el.selectionStart) {
        return el.value.slice(el.selectionStart, el.selectionEnd);
      }
    } catch (e) {}
    const sel = getSelection();
    return sel ? sel.toString() : '';
  };
  for (const type of ['copy', 'cut']) {
    window.addEventListener(type, (e) => {
      if (window[Symbol.for('aclio.nvdaCopy')]) return;
      let seen = false;
      const late = (ev) => {
        seen = true;
        if (ev.defaultPrevented) clip(ev.clipboardData ? ev.clipboardData.getData('text/plain') : '');
        else { const t = selected(); if (t) clip(t); }
      };
      window.addEventListener(type, late, { once: true });
      setTimeout(() => {
        window.removeEventListener(type, late);
        if (!seen && !e.defaultPrevented) { const t = selected(); if (t) clip(t); }
      }, 0);
    }, true);
  }
  try {
    const cb = navigator.clipboard;
    if (cb && cb.writeText) {
      const write = cb.writeText.bind(cb);
      cb.writeText = (t) => write(t).then((r) => { clip(t); return r; });
    }
  } catch (e) {}

  let parts = []; // the alert next handed over, then its parts
  window.__aclioAnnouncer = {
    q,
    now: record,
    // peek is the time of the first entry, undefined when there is none.
    peek: () => (q.length ? q[0].t : undefined),
    // A live entry comes out as its text behind one character: 'n' when
    // only NVDA speaks it, 'v' when only VoiceOver does, 'b' when both do; a
    // clipboard entry as its text behind 'c'; an alert NVDA reports as 'a'
    // and its parts' kinds, the alert and its parts then given by alertPart;
    // a batch as its JSON behind 'd'.
    next: () => {
      const e = q.shift();
      if (!e) return e;
      if (e.kind === 'clip') return 'c' + e.text;
      if (e.kind === 'live') return e.who + e.text;
      if (e.kind === 'batch') return 'd' + e.json;
      if (e.kind === 'alert') {
        parts = [e.el, ...e.parts.map((p) => p[1])];
        return 'a' + e.parts.map((p) => p[0]).join('');
      }
      return e.el;
    },
    alertPart: () => parts.shift(),
  };
})()`

// announcerGroup is the CDP object group the announcer's element references
// are held in, released after each processing.
const announcerGroup = "aclio-announcer"

// StartAnnouncing makes b record what a screen reader says, in lang (the zero
// value meaning preset.DefaultLanguage), as it happens: every focus change,
// every change to the focused element or its active descendant, and what
// the live regions (aria-live, alert, status, log) announce, in the active
// tab and its iframes, including what the page's own scripts do. Take what was said
// with TakeAnnouncements. The element focused when it starts is announced
// first. Calling it again only changes the language. It needs Chromium, like
// Focused.
func StartAnnouncing(b *Browser, lang preset.Language) error {
	if err := checkOpen(b); err != nil {
		return err
	}
	if b.engine != engine.Chromium {
		return fmt.Errorf("session: announcing needs Chromium, not %s", b.engine)
	}
	lang, err := preset.ResolveLanguage(lang)
	if err != nil {
		return fmt.Errorf("session: %w", err)
	}
	if a := b.announcer; a != nil {
		a.mu.Lock()
		a.lang = lang
		a.mu.Unlock()
		return nil
	}
	a := &announcer{lang: lang, signal: make(chan struct{}, 1), done: make(chan struct{}),
		nvda: nvdaOf(b)}
	script := announcerJS
	if err := b.context.AddInitScript(playwright.Script{Content: &script}); err != nil {
		return fmt.Errorf("session: installing the announcer: %w", err)
	}
	if err := b.context.ExposeBinding(announcerSignal, func(*playwright.BindingSource, ...any) any {
		select {
		case a.signal <- struct{}{}:
		default: // a wake-up is already pending
		}
		return nil
	}); err != nil {
		return fmt.Errorf("session: installing the announcer: %w", err)
	}
	if err := attachAnnouncer(a, b.active); err != nil {
		return err
	}
	b.announcer = a
	go runAnnouncer(a)
	return nil
}

// TakeAnnouncements returns everything the screen readers have said since
// the last call (or since StartAnnouncing), one spoken item each, in order,
// and forgets it. Each item says whether VoiceOver, NVDA or both spoke it:
// the two hear the same events, each in its own wording and order (see
// preset.AnnounceAll), and live regions by each reader's own rules (only
// NVDA re-reads an element remounted with identical text, or hears a live
// region outside an open aria-modal dialog that focus is in; only VoiceOver
// speaks removals; NVDA reports an inserted alert as an object).
// preset.VoiceOverSaid / preset.NVDASaid give each feed.
// It is empty when nothing was said, and nil when b isn't announcing.
func TakeAnnouncements(b *Browser) []preset.Announcement {
	if b == nil || b.announcer == nil {
		return nil
	}
	a := b.announcer
	a.mu.Lock()
	defer a.mu.Unlock()
	processLocked(a)
	said := a.said
	if said == nil {
		said = []preset.Announcement{}
	}
	a.said = nil
	return said
}

// runAnnouncer processes the queue whenever the page signals, until Close.
func runAnnouncer(a *announcer) {
	for {
		select {
		case <-a.done:
			return
		case <-a.signal:
			processAnnouncements(a)
		}
	}
}

// processAnnouncements turns what the page has queued into announcements.
func processAnnouncements(a *announcer) {
	if a == nil {
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	processLocked(a)
}

// processLocked does processAnnouncements with a.mu held. Failures (a page
// mid-navigation, a closed tab) end the round; what is still queued is read
// next time, and a queue lost with its document is lost with it.
func processLocked(a *announcer) {
	if a.cdp == nil {
		return
	}
	defer a.cdp.Send("Runtime.releaseObjectGroup", map[string]any{"objectGroup": announcerGroup}) //nolint:errcheck // best-effort cleanup
	// The queues: the top document's, then each iframe's (see frames.go).
	sources := []queueSource{{}}
	frames, _ := childFrames(a.cdp)
	for i := range frames {
		if obj, err := resolveBackend(a.cdp, frames[i].doc, announcerGroup); err == nil && obj != "" {
			sources = append(sources, queueSource{frame: &frames[i], doc: obj})
		}
	}
	contexts := map[string][]preset.ContextItem{} // each iframe's context, when needed
	for range 1000 {
		src, ok := oldestQueue(a, sources)
		if !ok {
			return
		}
		var ev struct {
			Result struct {
				Type      string `json:"type"`
				Value     any    `json:"value"` // a live entry's text
				ClassName string `json:"className"`
				ObjectID  string `json:"objectId"`
			} `json:"result"`
		}
		if err := callQueue(a, src, "next", announcerGroup, &ev); err != nil {
			return
		}
		switch {
		case ev.Result.Type == "string":
			v, _ := ev.Result.Value.(string)
			if v != "" && v[0] == 'c' { // the page put text on the clipboard
				if a.nvda != nil {
					a.nvda.clipboard = v[1:]
				}
				continue
			}
			if v != "" && v[0] == 'd' { // a batch of DOM changes, not used yet
				_, _ = decodeLiveBatch(v[1:])
				continue
			}
			if v != "" && v[0] == 'a' { // NVDA reports an alert
				sayAlertNVDA(a, src, v[1:])
				continue
			}
			// a live region spoke, which leaves focus as it was
			if len(v) > 1 {
				a.said = appendSaid(a, preset.Announcement{Text: v[1:], VoiceOver: v[0] != 'n', NVDA: v[0] != 'v'})
			}
			continue
		case ev.Result.Type == "undefined" || ev.Result.ObjectID == "":
			if len(sources) == 1 {
				return // the only queue is empty
			}
			continue
		case ev.Result.ClassName == "HTMLDocument": // focus was lost
			a.last = nil
			continue
		}
		fe, err := focusedOf(a.cdp, ev.Result.ObjectID)
		if err != nil || fe == nil {
			continue
		}
		if src.frame != nil {
			// Focus inside an iframe: the page around it and the frame are
			// its context too.
			fe.Context = append(frameContext(a.cdp, frames, src.frame, contexts), fe.Context...)
		}
		announceFocus(a, fe)
		a.last = fe
	}
}

// sayAlertNVDA is what NVDA says for an alert the page inserted or revealed
// (IAccessible's event_alert): the alert as an object, as on focus (its
// name, "alert", and its text as its description: NVDA's Dialog behaviour,
// which Chrome's alerts keep), then each part (alertParts, whose kinds are
// kinds) it reads after: with that description, the focusable ones alone;
// without, headings, lists, list items and a paragraph's text too. Each is
// its own utterance.
func sayAlertNVDA(a *announcer, src queueSource, kinds string) {
	part := func() (obj, text string, ok bool) {
		var ev struct {
			Result struct {
				Type     string `json:"type"`
				Value    any    `json:"value"`
				ObjectID string `json:"objectId"`
			} `json:"result"`
		}
		if callQueue(a, src, "alertPart", announcerGroup, &ev) != nil {
			return "", "", false
		}
		if ev.Result.Type == "string" {
			s, _ := ev.Result.Value.(string)
			return "", s, true
		}
		return ev.Result.ObjectID, "", ev.Result.ObjectID != ""
	}
	// asObject is what NVDA says speaking fe as an object on focus, alone:
	// without the ancestors focus would enter.
	asObject := func(fe *preset.FocusedElement) []string {
		alone := *fe
		alone.Context, alone.ActiveDescendant = nil, nil
		return preset.AnnounceNVDA(&alone, nil)
	}
	obj, _, ok := part()
	if !ok {
		return
	}
	alert, err := focusedOf(a.cdp, obj)
	if err != nil || alert == nil {
		return
	}
	if alert.Description == nil || *alert.Description == "" {
		budget := 200
		if text := strings.Join(dialogText(a.cdp, alert.NodeID, &budget), " "); text != "" {
			alert.Description = &text
		}
	}
	described := alert.Description != nil && *alert.Description != ""
	sayNVDA(a, asObject(alert)...)
	for _, kind := range kinds {
		obj, text, ok := part()
		if !ok {
			return
		}
		if described && kind != 'f' {
			continue
		}
		if text != "" {
			sayNVDA(a, text)
			continue
		}
		if fe, err := focusedOf(a.cdp, obj); err == nil && fe != nil {
			sayNVDA(a, asObject(fe)...)
		}
	}
}

// attachAnnouncer points a at page p, the new active tab: its own queue from
// now on, the page side installed in its current document if missing, and
// its focused element queued, so a screen reader's "where am I" after the
// switch is heard.
func attachAnnouncer(a *announcer, p playwright.Page) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.cdp != nil {
		a.cdp.Detach() //nolint:errcheck // the old tab may already be closed
		a.cdp = nil
	}
	cdp, err := p.Context().NewCDPSession(p)
	if err != nil {
		return fmt.Errorf("session: attaching the announcer: %w", err)
	}
	if _, err := p.Evaluate(announcerJS); err != nil {
		cdp.Detach() //nolint:errcheck
		return fmt.Errorf("session: attaching the announcer: %w", err)
	}
	// Its iframes' documents too (the init script covers those loaded
	// later); one that can't take it (gone, or mid-navigation) stays silent.
	for _, f := range p.Frames() {
		if f != p.MainFrame() {
			_, _ = f.Evaluate(announcerJS)
		}
	}
	if _, err := p.Evaluate(`() => window.__aclioAnnouncer.now()`); err != nil {
		cdp.Detach() //nolint:errcheck
		return fmt.Errorf("session: attaching the announcer: %w", err)
	}
	a.page, a.cdp, a.last = p, cdp, nil
	if a.nvda != nil {
		resetCursor(a.nvda) // another document: NVDA's reading cursor starts at its top
	}
	return nil
}

// setActive makes p b's active tab, records it in the debug logs, and makes
// it the announcer's, when b announces. An announcer that can't follow (rare:
// the tab closing under it) stays quiet rather than failing the tab action.
func setActive(b *Browser, p playwright.Page) {
	b.active = p
	logTab(b.logs, "active", p)
	if b.announcer != nil {
		_ = attachAnnouncer(b.announcer, p)
	}
}

// stopAnnouncer ends the background processing, for Close.
func stopAnnouncer(b *Browser) {
	a := b.announcer
	if a == nil {
		return
	}
	close(a.done)
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.cdp != nil {
		a.cdp.Detach() //nolint:errcheck
		a.cdp = nil
	}
}
