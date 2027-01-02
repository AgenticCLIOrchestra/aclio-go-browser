package session

import (
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/engine"
	"github.com/agenticcliorchestra/aclio-go-browser/nvdalocale"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
	"github.com/agenticcliorchestra/aclio-go-browser/voiceoverlocale"
	"github.com/mxschmitt/playwright-go"
)

// announcer records what a screen reader says as it happens, so that every
// focus change and every change to the focused element is heard, not just
// the state the page ends a turn in, and so is what the page announces in
// its live regions. The page queues the element focused at each such event,
// and each batch of DOM changes to live regions as data, with no screen
// reader's rules in it (announcerJS). Go turns each focus entry into
// announcements for both screen readers with preset.AnnounceAll
// (VoiceOver's wording from preset.Announce, NVDA's from
// preset.AnnounceNVDA), against the one before, and applies each reader's
// live region rules to each batch (liveSaid, nvdaLiveAlerts, keeping the
// regions busy and the active modal dialog per document). Each item is
// marked with which screen readers say it. The queue is processed in the
// background when the page signals, after each action Perform runs, and
// when the announcements are taken.
type announcer struct {
	mu   sync.Mutex
	lang preset.Language
	page playwright.Page        // the active tab, whose queue is read
	cdp  playwright.CDPSession  // on page
	last *preset.FocusedElement // the element announced last, nil after focus was lost
	said []preset.Announcement  // announced since the last TakeAnnouncements
	// pageSince is when page became the active tab: a load that started
	// before it went on in the background (voLoadProgress).
	pageSince time.Time
	// nvda is the simulated NVDA's state (mode, reading cursor), shared with
	// the Browser; guarded by mu while a exists.
	nvda *nvdaState
	// vo is VoiceOver's own state (its cursors, one per tab, its rotor and
	// menus, see voiceover.go); nil until first needed. Guarded by mu.
	vo *voState
	// imageOf is focused elements as Chrome gives them with their image
	// annotation status, by the element read (voImageFocused), which
	// VoiceOver and NVDA both read (voimage.go).
	imageOf map[*preset.FocusedElement]*preset.FocusedElement
	// imageSlots are the images that took their frame's eligible slot, per
	// tab, by the frame's document backendDOMNodeId (voImageSlots): Chrome's,
	// whichever reader reads the page.
	imageSlots map[any]map[int]int
	// contentLangs are the Browser's record of the documents'
	// Content-Language headers (see doclang.go); nil for none.
	contentLangs *sync.Map
	// busyRegions are, per document (a batch's Doc), the live regions
	// changed while busy, which VoiceOver speaks when they stop being busy.
	busyRegions map[string][]int
	// voSeen are, per document, the text VoiceOver remembers for each atomic
	// live region, by its root's id (liveSaid), a change back to which it
	// doesn't speak.
	voSeen map[string]map[int]string
	// modals are, per document, the active aria-modal dialog's id
	// (livemodal.go), which VoiceOver is confined to: its live regions, its
	// cursor, find commands, Quick Nav, rotor and spots (voActiveModal).
	modals map[string]int
	// voLast is the focused element as VoiceOver last heard of it, while
	// NVDA alone has heard of it since (changeNVDA): voFor is then a.last
	// as that left it, and voLast stands in for a.last for VoiceOver as long
	// as a.last is still voFor.
	voLast, voFor *preset.FocusedElement
	// voByCursor is set while the VoiceOver cursor moves keyboard focus
	// (voCursorFocus): the focus change is then spoken as the cursor reads
	// its item (preset.VoiceOverOptions.Cursor), a link's name first.
	voByCursor bool
	// voBraille is set while VoiceOver's braille is built (vobraille.go):
	// voOptions then words it as at High, whatever the speech verbosity.
	voBraille bool
	// nvdaMenu is the menu a menuStart moved NVDA's focus to (menustart.go),
	// held while a.last is still it: the page's focus is then a.voLast's.
	nvdaMenu *preset.FocusedElement
	// nvdaDoc is the editable top document as NVDA's focus
	// (editabledoc.go), held while a.last is still it: the page has no
	// focused element, so VoiceOver's focus is a.voLast's.
	nvdaDoc *preset.FocusedElement
	// voCellPrev, while set, stands in for VoiceOver's previous element at
	// the next focus change: the cell the VoiceOver cursor spoke last, as the
	// cursor moves focus onto a table cell (voCellBeforeFocus).
	voCellPrev *preset.FocusedElement
	// A batch of actions running (Perform): what NVDA said in it from
	// a.said[batchFrom] on may be cut off, and focusSpans are the parts focus
	// moving spoke (interrupt.go).
	batching   bool
	batchFrom  int
	focusSpans []focusSpan
	// nvdaChange is where NVDA's speech for the focus changed in place
	// starts in a.said, and when the page changed it: NVDA's live text from
	// the same change goes before it (liveBeforeChange). Nil when focus
	// moved or was lost since, or a.said was taken.
	nvdaChange *changeMark
	// voChange is VoiceOver's speech for the focus expanded or collapsed in
	// place, a.said[from:to], and when the page changed it: VoiceOver live
	// text from the same change cuts it off (liveCutsChangeVO). Nil when
	// focus moved or was lost since, that live text came, or a.said was
	// taken.
	voChange *voChangeMark
	// voEcho is where VoiceOver's echo of the last key in a field stands in
	// a.said, for an editable combo box's change that VoiceOver speaks
	// before it (voEchoAfterChange). Nil when there is none, or a.said was
	// taken.
	voEcho *voEchoMark
	// voHeardText is the focused field's text as VoiceOver last heard it
	// (read around a key it echoes, or for a change the page queued), the
	// baseline of its echo of a change no key made (voScriptEdit). Nil once
	// focus moved or was lost.
	voHeardText *voHeardField
	// voScriptEchoes counts the echoes voScriptEdit spoke, so a Mac menu's
	// editing command echoes its change once (voMenuEditEcho).
	voScriptEchoes int
	// hint is VoiceOver's hint for the item its cursor landed on last, waiting
	// for VoiceOver's pause (hints.go); hintsOff is the preset's
	// VoiceOverHintsOff, instructionsOff its VoiceOverInstructionsOff,
	// helpTags its VoiceOverHelpTags, customActions its
	// VoiceOverCustomActions, moreContent its VoiceOverMoreContent.
	hint     []string
	hintsOff bool
	// brailleOut is the preset's VoiceOverBraille: VoiceOver shows the
	// item it lands on on a braille display (vobraille.go).
	brailleOut bool
	// brailleLayout is the preset's VoiceOverBrailleLayout, VoiceOver
	// Utility's Braille > Layout for that display.
	brailleLayout preset.VoiceOverBrailleLayout
	// nvdaBrailleOut is the preset's NVDABraille: NVDA shows what it
	// reports on a braille display (nvdabraille.go).
	nvdaBrailleOut bool
	// nvdaBrailleCells is the preset's NVDABrailleCells: how many cells
	// that display has (0: preset.NVDABrailleDefaultCells).
	nvdaBrailleCells int
	instructionsOff  bool
	helpTags         preset.VoiceOverHelpTags
	customActions    preset.VoiceOverCustomActions
	moreContent      preset.VoiceOverMoreContent
	// voMuteSounds is the preset's VoiceOverMuteSounds, VoiceOver Utility's
	// "Mute sound effects" (SetVoiceOverMuteSounds, muteVoiceOverSounds).
	voMuteSounds bool
	// voLocale is the preset's VoiceOverLocale, the language VoiceOver speaks
	// in, nil for English (SetVoiceOverLocale, volanguage.go).
	voLocale *voiceoverlocale.Locale
	// voDetectLangsOff is the preset's VoiceOverDetectLanguagesOff,
	// VoiceOver Utility's Speech > Voices > "Detect Languages" turned off
	// (SetVoiceOverDetectLanguages, volanguage.go).
	voDetectLangsOff bool
	// voLoad is what VoiceOver speaks when a page loads, after its title
	// (pageload.go).
	voLoad voLoadSettings
	// voText are VoiceOver's Verbosity > Text settings, as the preset set them
	// and its Verbosity rotor (VO+V) changed them (voverbosity.go).
	voText voTextSettings
	// voControls are VoiceOver's Verbosity > Speech > "Additional options",
	// by control, as the preset set them (SetVoiceOverControlVerbosity).
	voControls map[string]preset.VoiceOverControlSetting
	// voAnnounce are VoiceOver's Verbosity > Announcements settings for
	// changes under its cursor, as the preset set them (vocursorchange.go).
	voAnnounce voAnnounceSettings
	// voWeb are VoiceOver's Web > Navigation and Web Rotor settings, as the
	// preset set them (voweb.go).
	voWeb voWebSettings
	// voCommands are VoiceOver's User command set, as the preset set it
	// (vocommands.go); nil is Built-in.
	voCommands []preset.VoiceOverCommandAssignment
	// voActivities are VoiceOver's Activities, as the preset set them, and
	// voAct the one in force (voactivity.go).
	voActivities []preset.VoiceOverActivity
	voAct        voActivityState
	// voQuiet are the sites, by origin, where VoiceOver's "Toggle
	// announcements for web region" silenced a region or the whole page,
	// for the session (voweb.go).
	voQuiet map[string]*voQuietSite
	// voNav are VoiceOver's Navigation settings, as the preset set them
	// (vonav.go); voTab is set while the action is a Tab key press, for
	// "Automatically interact when using tab key" (voTabInteract).
	voNav voNavSettings
	voTab bool
	// voTabOff is set while the action is a Tab (Shift+Tab) pressed on the
	// page's last (first) tabbable element: focus then leaves the page for
	// the browser's UI (TakeFocus), which is no loss to the web area.
	voTabOff bool
	// voQuickNav are VoiceOver's Commands > Quick Nav options, as the preset
	// set them (voquicknav.go).
	voQuickNav voQuickNavSettings
	// voCommander are VoiceOver's Commands > "Also control VoiceOver with"
	// and "Which option key", as the preset set them (vocommandscategory.go).
	voCommander voCommanderSettings
	// voTrackpad are VoiceOver's Commands > Trackpad Options, as the preset
	// set them (votrackpadoptions.go).
	voTrackpad voTrackpadSettings
	// gate holds the active tab's JavaScript dialog while it is open (see
	// jsdialog.go): cdp goes through it, so nothing reads the frozen page.
	gate *dialogGate
	// choosers are the pages whose file choosers are held as Windows' Open
	// dialog (filechooser.go), whose files are read from artifactsDir.
	choosers     map[playwright.Page]bool
	artifactsDir string

	signal chan struct{} // the page has queued something
	done   chan struct{} // closed by Close
}

// announcerSignal is the function the page calls to wake the background
// processing.
const announcerSignal = "__aclioAnnouncerSignal"

// announcerJS installs the page side. Its queue holds, in the order they
// happen, {kind: "focus", el} entries, {kind: "focusin", json} entries (where
// focus moved, for tracking the modal dialog, liveFocusMove), {kind: "batch",
// json} entries (a delivery's DOM changes as data, liveBatch), {kind:
// "value", json} entries (the elements whose range value changed,
// valueChange), {kind: "cursor", json} entries (the item under the
// VoiceOver cursor changed, voCursorChange), {kind: "load", json} entries
// (the top document loaded, pageLoad), {kind: "anchor", json} entries (the
// top document scrolled to a fragment's target, scrolledToAnchor), {kind:
// "select", el} entries (the focused field's selection changed, for NVDA's
// auto select detection, autoselect.go), {kind: "clip", text} entries
// (text the page put on the clipboard, for NVDA+C), {kind: "menu", json}
// entries (a role="menu" element shown or hidden, menustart.go) and {kind:
// "text", el, id, old, sync} entries (the focused text field's text changed,
// for VoiceOver's echo of it, voScriptEdit); next() hands over a focus
// entry's element (the document when focus was lost), a focusin's JSON
// behind 'm', a batch's behind 'd', a value entry's behind 'v', a cursor
// entry's behind 'u', a load entry's behind 'l', an anchor entry's behind
// 'a', a select entry as 's1' when focus has moved on since (its entry
// queued after) or 's0', a clipboard entry's text behind 'c', a menu
// entry's JSON behind 'M' and a text entry's behind 't'; node(id) the node
// a batch, value, cursor or menu entry calls id.
//
// Focus: it queues the focused element on every focusin, on input / change
// events of the focused element, and on changes to the attributes of the
// focused element or its active descendant that a screen reader announces;
// it queues the document when focus is lost. For NVDA alone, it queues an
// item that becomes selected inside what the focused element controls
// (aria-controls), which NVDA reports as focus (selectionNVDA), and a
// focused date, time or media element after each key and media event, for
// Chromium's focus inside its shadow tree (shadowfocus.go).
//
// Shadow roots (web components): the page's own, open or closed, get the
// observers NVDA hears through and a focusin listener of their own (watch,
// observeRoot); what they queue is NVDA's change or focus move, which Go
// gives VoiceOver too (shadowVO), and their live regions' batches both
// screen readers' rules read. Go finds the focus inside the host queued
// (addComponentFocus).
//
// Live regions (from DOMContentLoaded on, so the parser filling the page is
// silent): it records each MutationObserver delivery (one microtask
// checkpoint) that changes an aria-live / alert / status / log region,
// inserts or reveals an alert, or ends an aria-busy, as a batch (batchOf);
// and, as reveal records only NVDA's rules read, an alert or region content
// a class or style change, a popover or a <details> renders (shownBy).
// Go applies each screen reader's rules to it: VoiceOver's
// (livevoiceover.go, confined to the active aria-modal dialog, livemodal.go),
// NVDA's (livenvda.go) and the alerts NVDA reports as objects
// (livealert.go).
//
// It runs in every new document (an init script) and in the active tab's
// current one.
const announcerJS = `(() => {
  if (window.__aclioAnnouncer) return;
  const MAX = 1000;     // queue entries
  // DOC names this document in its batches, whose node ids are its own.
  const DOC = Math.random().toString(36).slice(2) + performance.timeOrigin.toString(36);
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
  // The page's own shadow roots (web components). A MutationObserver on the
  // document never sees a change inside one, and document.activeElement is
  // the host when focus is inside one; Chromium builds its accessibility
  // tree from the flat tree, so to NVDA and VoiceOver their content is the
  // page's like any other. Each root, open or closed, is noted as
  // attachShadow makes it (wrapped below), open ones there already as the
  // page side starts and as the document is parsed (declarative ones), and
  // the watchers below that NVDA hears through (watch) observe it too. ARIA
  // set through ElementInternals (this.internals.ariaExpanded) changes no
  // attribute, so no observer sees it: its setters are wrapped (see hook
  // below).
  const shadowRoots = new WeakMap(); // host → its shadow root, a closed one too
  const rootOf = (el) => el.shadowRoot || shadowRoots.get(el) || null;
  // ARIA a custom element sets through ElementInternals (this.internals.role
  // = 'status', internals.ariaCurrent = 'page') is no attribute: Chromium
  // reads it as the default whenever the content attribute is absent
  // (AXObject::AriaAttribute, GetInternalsAttribute). attachInternals is
  // wrapped (below) to note each element's internals, so ariaOf reads attr
  // as Chromium does: the attribute when present (even empty), else the
  // matching internals property, else null. Internals made before the page
  // side started can't be seen.
  const internalsOf = new WeakMap(); // element → its ElementInternals
  const internalsRefs = []; // WeakRefs to those elements
  let internalsSweep = 64;
  const noteInternals = (el, internals) => {
    if (!el || !internals || internalsOf.has(el)) return;
    internalsOf.set(el, internals);
    if (internalsRefs.length >= internalsSweep) {
      const live = internalsRefs.filter((r) => r.deref());
      internalsRefs.length = 0;
      internalsRefs.push(...live);
      internalsSweep = Math.max(64, internalsRefs.length * 2);
    }
    internalsRefs.push(new WeakRef(el));
  };
  const INTERNALS_ARIA = { 'role': 'role', 'aria-current': 'ariaCurrent', 'aria-sort': 'ariaSort', 'aria-live': 'ariaLive',
    'aria-atomic': 'ariaAtomic', 'aria-relevant': 'ariaRelevant', 'aria-busy': 'ariaBusy' };
  const ariaOf = (el, attr) => {
    if (!el || el.nodeType !== 1) return null;
    if (el.hasAttribute(attr)) return el.getAttribute(attr);
    const p = INTERNALS_ARIA[attr], i = p && internalsOf.get(el);
    const v = i ? i[p] : null;
    return v === null || v === undefined ? null : String(v);
  };
  // internalsHostsIn are the elements with internals inside n (a document
  // or element, n itself left out) that keep(el) takes, in the same tree as
  // a querySelectorAll on n finds: an attribute selector never finds them.
  // Which hosts keep takes is worked out once per synchronous run (hostMemo,
  // dropped by a microtask), as a batch asks for every node it changed; a
  // page with many elements with internals, few of them live, then costs
  // one contains test per node over a short, usually empty, list.
  let hostMemo = null;
  const internalsHostsIn = (n, keep) => {
    if (!internalsRefs.length) return [];
    if (!hostMemo) { hostMemo = new Map(); queueMicrotask(() => { hostMemo = null; }); }
    let hosts = hostMemo.get(keep);
    if (!hosts) {
      hosts = [];
      for (const r of internalsRefs) { const el = r.deref(); if (el && keep(el)) hosts.push(el); }
      hostMemo.set(keep, hosts);
    }
    return hosts.length ? hosts.filter((el) => el !== n && n.contains(el)) : hosts;
  };
  // innerOf is the element focus is on inside el's shadow roots (nested
  // ones too), as Chromium's accessibility focus has it; null when focus
  // isn't inside them.
  const innerOf = (el) => {
    let x = el, r;
    while (x && (r = rootOf(x)) && r.activeElement) x = r.activeElement;
    return x === el ? null : x;
  };
  // deepFocused is focused() drilled into the shadow roots it hosts: the
  // element NVDA has as its focus.
  const deepFocused = () => { const el = focused(); return el && (innerOf(el) || el); };
  // Focus inside an iframe is recorded by the iframe's own document: its
  // <iframe> element, which is the parent's active element then, isn't.
  const isFrame = (el) => el.tagName === 'IFRAME' || el.tagName === 'FRAME';
  // lastEl is the element last recorded; had says something in this
  // document has had focus since focus was last lost, so a loss is queued
  // once.
  let lastEl = null, had = false;
  // fresh marks the entry of a focusin, focus moving there (menustart.go).
  const record = (fresh) => { const el = focused(); if (el && !isFrame(el)) { lastEl = el; had = true; push({ kind: 'focus', el, fresh: fresh === true }); } };
  // watch observes the document with cb and options opts, and each shadow
  // root (observeRoot) with its own observer, the same cb and opts: cb gets
  // the records and whether they come from a shadow root.
  const shadowWatchers = []; // [cb, opts]
  const shadowRefs = []; // WeakRefs to the shadow roots observed
  let sweepAt = 64;
  const observedRoots = new WeakSet();
  const observeIn = (root, cb, opts) => new MutationObserver((ms) => cb(ms, true)).observe(root, opts);
  const watchShadow = (cb, opts) => {
    shadowWatchers.push([cb, opts]);
    for (const r of shadowRefs) { const root = r.deref(); if (root) observeIn(root, cb, opts); }
  };
  const watch = (cb, opts) => {
    new MutationObserver((ms) => cb(ms, false)).observe(document, opts);
    watchShadow(cb, opts);
  };
  const observeRoot = (root) => {
    if (!root || observedRoots.has(root)) return;
    observedRoots.add(root);
    // Dead refs are swept only when the list has doubled since the last
    // sweep, so attaching n roots stays linear.
    if (shadowRefs.length >= sweepAt) {
      const live = shadowRefs.filter((r) => r.deref());
      shadowRefs.length = 0;
      shadowRefs.push(...live);
      sweepAt = Math.max(64, shadowRefs.length * 2);
    }
    shadowRefs.push(new WeakRef(root));
    for (const [cb, opts] of shadowWatchers) observeIn(root, cb, opts);
    root.addEventListener('focusin', shadowFocusin, true);
  };
  // Focus moving between two elements inside one shadow root fires no
  // focusin on the document (the event, retargeted, has the host as its
  // target and related target, and stops at the root), and
  // document.activeElement stays the host: Chromium's focus moves, so NVDA's
  // does (recordNVDA), then VoiceOver's (shadowVO). A
  // focusin the document saw (capturing first) is its own.
  const focusinSeen = new WeakSet();
  const shadowFocusin = (e) => {
    if (focusinSeen.has(e)) return;
    focusinSeen.add(e);
    had = true;
    recordNVDA();
  };
  // openRootsIn observes the open shadow roots in n's tree, nested ones too.
  const openRootsIn = (n) => {
    const w = document.createTreeWalker(n, NodeFilter.SHOW_ELEMENT);
    for (let el = w.currentNode; el; el = w.nextNode()) {
      if (el.nodeType !== 1 || !el.shadowRoot) continue;
      observeRoot(el.shadowRoot);
      openRootsIn(el.shadowRoot);
    }
  };
  {
    const attach = Element.prototype.attachShadow;
    if (typeof attach === 'function') {
      // A Proxy keeps name, length and a native-looking toString.
      Element.prototype.attachShadow = new Proxy(attach, {
        apply(target, thisArg, args) {
          const root = Reflect.apply(target, thisArg, args);
          try { shadowRoots.set(thisArg, root); observeRoot(root); } catch (e) {}
          return root;
        },
      });
    }
  }
  // The <select> emulation (selectmenu.go) calls it when its dropdown opens,
  // moves or closes, which no DOM event shows.
  window[Symbol.for('aclio.announceFocus')] = record;
  document.addEventListener('focusin', (e) => { focusinSeen.add(e); had = true; record(true); }, true);
  // What Chrome's spell checker needs to know (spellcheck.go).
  ` + spellStateJS + `
  // Focus is lost when nothing in the page has it any more: Chromium makes
  // the document the focus then. In an iframe, focus that moved out of the
  // frame (to the page around it) isn't lost.
  const lostCheck = () => setTimeout(() => {
    if (window.top !== window && !document.hasFocus()) return;
    if (had && !focused()) { had = false; push({ kind: 'focus', el: document }); }
  }, 0);
  document.addEventListener('focusout', (e) => { if (!e.relatedTarget) lostCheck(); }, true);
  for (const type of ['input', 'change']) {
    document.addEventListener(type, (e) => { if (e.target === document.activeElement) record(); }, true);
  }
  // Chromium's focus inside a date or time input's or a media element's
  // user agent shadow tree (its fields, its controls) moves, and their
  // values and names change, with no DOM event: after each key and media
  // event on one, it is queued for NVDA alone, which has that inner focus
  // (shadowfocus.go), as the session reads it after each key it passes.
  const SHADOW_HOST = 'input[type="date" i], input[type="datetime-local" i], input[type="month" i], input[type="week" i], input[type="time" i], video[controls], audio[controls]';
  const recordShadow = () => { const el = focused(); if (el && !isFrame(el) && el.matches(SHADOW_HOST)) push({ kind: 'focus', el, nvda: true }); };
  document.addEventListener('keyup', recordShadow, true);
  for (const type of ['play', 'pause', 'ended', 'seeked', 'volumechange', 'ratechange']) {
    document.addEventListener(type, (e) => { if (e.target === document.activeElement) setTimeout(recordShadow, 0); }, true);
  }
  // The selection changing in the focused input, textarea or
  // contenteditable, by a key or the page's script (Chromium's
  // kTextSelectionChanged, a caret event to NVDA): for NVDA's auto select
  // detection (autoselect.go). One entry stands for those queued in a row.
  const selectionChanged = () => {
    const el = focused();
    if (!el || isFrame(el)) return;
    if (!(el instanceof HTMLInputElement || el instanceof HTMLTextAreaElement || el.isContentEditable)) return;
    const last = q[q.length - 1];
    if (last && last.kind === 'select' && last.el === el) return;
    push({ kind: 'select', el });
  };
  for (const type of ['select', 'selectionchange']) document.addEventListener(type, selectionChanged, true);
  const WATCH = ['aria-checked', 'aria-pressed', 'aria-selected', 'aria-expanded', 'aria-disabled',
    'aria-invalid', 'aria-required', 'aria-readonly', 'aria-activedescendant', 'aria-valuenow',
    'aria-valuetext', 'aria-label', 'aria-labelledby', 'aria-describedby', 'aria-description',
    'aria-hidden', 'aria-level', 'aria-posinset', 'aria-setsize', 'disabled', 'checked',
    'selected', 'value', 'required', 'readonly', 'hidden', 'open', 'title'];
  // NVDA alone hears of more (recordNVDA): a header's aria-sort, the
  // focus's aria-current (Chromium's ARIA_CURRENT_CHANGED is
  // IA2_EVENT_OBJECT_ATTRIBUTE_CHANGED, which ia2Web's IA2AttributeChange
  // speaks for the focus as "current page"; Chromium posts no Mac
  // notification for it), and the states of the focus's ancestors
  // (event_stateChange on a focus ancestor).
  const NVDA_WATCH = WATCH.concat(['aria-sort', 'aria-current']);
  const recordNVDA = (prop) => { const el = focused(); if (el && !isFrame(el)) push({ kind: 'focus', el, nvda: true, prop: prop === true }); };
  // The form popups (formpopup.go) call it when a popup opens, moves or
  // closes: NVDA alone has its rows as focus.
  window[Symbol.for('aclio.announceFocusNVDA')] = () => recordNVDA();
  // byId resolves an id as Chromium does for aria-controls, -describedby and
  // -activedescendant: within the element's own tree scope only, so from
  // inside a shadow root an id outside it has no relation.
  const byId = (root, id) => (root.getElementById ? root.getElementById(id) : document.getElementById(id));
  // activeOf is the focused element's active descendant, if any.
  const activeOf = (el) => {
    const id = el.getAttribute('aria-activedescendant');
    if (!id) return null;
    const root = el.getRootNode();
    return byId(root, id);
  };
  // Inside a shadow root the element NVDA has as its focus (deepFocused) or
  // its active descendant changing, or an ancestor of either, is NVDA's
  // state change (recordNVDA), and VoiceOver's (shadowVO): Go finds that
  // element inside the host queued (focusedOf, NVDAFocus).
  watch((ms, shadow) => {
    if (shadow) {
      const d = deepFocused();
      if (!d || isFrame(d)) return;
      const ad = activeOf(d);
      if (ms.some((m) => within(d, m.target) || (ad && within(ad, m.target)))) recordNVDA();
      return;
    }
    const el = focused();
    if (!el) return;
    const adId = el.getAttribute('aria-activedescendant');
    if (ms.some((m) => (m.target === el || (adId && m.target.id === adId)) && WATCH.includes(m.attributeName))) {
      record();
      return;
    }
    const ad = activeOf(el);
    if (ms.some((m) => m.target.contains(el) || (ad && m.target.contains(ad)))) recordNVDA();
  }, { attributes: true, subtree: true, attributeFilter: NVDA_WATCH });
  // A script's change to a control's state or value that changes no
  // attribute: an input's checked or indeterminate, a range's value (value,
  // valueAsNumber, stepUp, stepDown), a <select>'s value or selectedIndex
  // (also through select.options), an option's selected, a form's reset(),
  // and ARIA set through ElementInternals
  // (this.internals.ariaExpanded). Chromium raises its events from the
  // accessibility tree whatever changed it (FireGeneratedEvent:
  // CHECKED_STATE_CHANGED, RANGE_VALUE_CHANGED, SELECTED_VALUE_CHANGED, ...),
  // and NVDA speaks them for the focus and its ancestors (event_stateChange,
  // event_valueChange). The setters are wrapped, and a change to the element
  // NVDA has as its focus (deepFocused), its active descendant or an ancestor
  // of either is queued (recordNVDA), once for the changes made in a row (a
  // prop entry, propChange); Go's same-element diff says what changed, NVDA's
  // first, then VoiceOver's, which BrowserAccessibilityManagerMac posts with
  // no focus check (NSAccessibilityValueChangedNotification,
  // kAXExpandedChangedNotification, ...), in a shadow root too. A text
  // field's value isn't: NVDA's
  // EditableTextWithAutoSelectDetection.event_valueChange says nothing;
  // VoiceOver's echo of the text inserted or deleted comes from a text
  // entry of its own (below).
  // A change to the item under the VoiceOver cursor that isn't the focus or
  // its active descendant is queued as the cursor's state change
  // (pushCursor, voCursorChange), as an attribute's is.
  {
    const touches = (el) => {
      if (!el) return false;
      const d = deepFocused();
      if (!d || isFrame(d)) return false;
      const ad = activeOf(d);
      return within(d, el) || !!(ad && within(ad, el));
    };
    let pending = false;
    const changed = (el) => {
      try {
        if (pending || !touches(el)) return;
        pending = true;
        queueMicrotask(() => { pending = false; recordNVDA(true); });
      } catch (e) {}
    };
    // cursorChanged queues the item under the VoiceOver cursor (cursorEl,
    // set up below, used only once the page runs) when affects(thisArg,
    // item) says the change reached it, once for the changes made in a row.
    let cursorPending = false;
    const cursorChanged = (thisArg, affects) => {
      try {
        if (cursorPending) return;
        const cur = cursorEl();
        if (!cur || isFocusOrActive(cur) || !affects(thisArg, cur)) return;
        cursorPending = true;
        queueMicrotask(() => {
          cursorPending = false;
          const c = cursorEl();
          if (c && !isFocusOrActive(c)) pushCursor('state', c);
        });
      } catch (e) {}
    };
    // A radio checked unchecks the others of its group, the focused one too.
    const radioOf = (el) => {
      if (!(el instanceof HTMLInputElement) || el.type !== 'radio' || !el.name) return el;
      const d = deepFocused();
      return d instanceof HTMLInputElement && d !== el && d.type === 'radio' && d.name === el.name &&
        d.form === el.form && d.getRootNode() === el.getRootNode() ? d : el;
    };
    // sameGroup reports whether cur is a radio of el's group, which
    // checking el unchecks.
    const sameGroup = (el, cur) => el instanceof HTMLInputElement && el.type === 'radio' && !!el.name &&
      cur instanceof HTMLInputElement && cur.type === 'radio' && cur.name === el.name &&
      cur.form === el.form && cur.getRootNode() === el.getRootNode();
    const isRange = (el) => el instanceof HTMLInputElement && el.type === 'range';
    const selectOf = (el) => (el && el.closest && el.closest('select')) || null;
    // hook wraps proto's setter (or method) name; target maps the element
    // changed to the element whose change Chromium reports (null: none);
    // affects(thisArg, item) reports whether the change reached the item
    // under the VoiceOver cursor (by default: it is target's element).
    // A Proxy keeps name, length and a native-looking toString.
    const hook = (proto, name, target, affects) => {
      const d = proto && Object.getOwnPropertyDescriptor(proto, name);
      if (!d || !d.configurable) return;
      const reaches = affects || ((t, cur) => target(t) === cur);
      const wrap = (fn) => new Proxy(fn, {
        apply(f, thisArg, args) {
          const r = Reflect.apply(f, thisArg, args);
          changed(target(thisArg));
          cursorChanged(thisArg, reaches);
          return r;
        },
      });
      if (typeof d.set === 'function') Object.defineProperty(proto, name, Object.assign({}, d, { set: wrap(d.set) }));
      else if (typeof d.value === 'function') Object.defineProperty(proto, name, Object.assign({}, d, { value: wrap(d.value) }));
    };
    const input = window.HTMLInputElement && HTMLInputElement.prototype;
    hook(input, 'checked', radioOf, (el, cur) => el === cur || sameGroup(el, cur));
    hook(input, 'indeterminate', (el) => el);
    for (const name of ['value', 'valueAsNumber', 'stepUp', 'stepDown']) hook(input, name, (el) => (isRange(el) ? el : null));
    const select = window.HTMLSelectElement && HTMLSelectElement.prototype;
    hook(select, 'value', (el) => el);
    hook(select, 'selectedIndex', (el) => el);
    hook(window.HTMLOptionElement && HTMLOptionElement.prototype, 'selected', selectOf);
    // select.options.selectedIndex: the collection has no link back to its
    // <select>, so it is taken from the first option.
    hook(window.HTMLOptionsCollection && HTMLOptionsCollection.prototype, 'selectedIndex', (c) => (c[0] ? selectOf(c[0]) : null));
    // form.reset() restores its controls' state without an event.
    // A control tied to the form by form="f" is reset too, wherever it sits.
    // Under the VoiceOver cursor: a checkbox, radio button, range or
    // <select> of the form (a text field's value is left out, as above).
    hook(window.HTMLFormElement && HTMLFormElement.prototype, 'reset', (f) => {
      const d = deepFocused();
      return d && d.form === f ? d : f;
    }, (f, cur) => cur.form === f && (cur instanceof HTMLSelectElement ||
      (cur instanceof HTMLInputElement && /^(checkbox|radio|range)$/i.test(cur.type))));
    // ElementInternals has no way back to its element: attachInternals is
    // wrapped to note it, and each element's internals (noteInternals, for
    // ariaOf). Not heard for an element whose internals were made before the
    // session started announcing on that page (it is, after a reload).
    const hosts = new WeakMap(); // ElementInternals → its element
    const attach = window.HTMLElement && HTMLElement.prototype.attachInternals;
    if (typeof attach === 'function' && window.ElementInternals) {
      HTMLElement.prototype.attachInternals = new Proxy(attach, {
        apply(f, thisArg, args) {
          const internals = Reflect.apply(f, thisArg, args);
          try { hosts.set(internals, thisArg); noteInternals(thisArg, internals); } catch (e) {}
          return internals;
        },
      });
      const proto = ElementInternals.prototype;
      for (const name of Object.getOwnPropertyNames(proto)) {
        if (/^aria[A-Z]/.test(name)) hook(proto, name, (internals) => hosts.get(internals) || null);
      }
    }
  }
  // The text of the focused text field (an input of a text type, a
  // textarea, a contenteditable editor) changed with no key: Chromium on
  // macOS diffs the field's old and new value (computeTextEdit) and posts
  // the text inserted and deleted with VALUE_IN_TEXT_FIELD_CHANGED, whatever
  // changed it, which VoiceOver echoes (voScriptEdit, voiceover_editing.go).
  // NVDA's event_valueChange on an editable says nothing, so the entry is
  // VoiceOver's alone. A text entry carries the field's mark (the one
  // voiceOverCaretJS gives it) and its text before the change, read by the
  // setter hooks (.value of an input and a textarea, setRangeText,
  // execCommand), else the text last queued (seen) for a contenteditable's
  // mutations; Go diffs it against the field now. The text a key typed,
  // deleted or pasted (a trusted input event outside execCommand) is
  // queued as sync: VoiceOver's key echo said it, so Go only takes the text
  // as heard. A change a key's handler made (an input mask) is in the key
  // echo's diff, and Go's own record of the text heard then keeps it from
  // being said again.
  {
    const FIELD_MARK = Symbol.for('aclio.voiceOverField');
    const NOT_TEXT = /^(checkbox|radio|range|button|submit|reset|image|file|color|hidden|date|datetime-local|month|week|time)$/i;
    const isTextField = (el) => (el instanceof HTMLInputElement && !NOT_TEXT.test(el.type)) ||
      el instanceof HTMLTextAreaElement || !!(el && el.isContentEditable);
    const textOf = (el) => ((el instanceof HTMLInputElement || el instanceof HTMLTextAreaElement)
      ? (el.type === 'password' ? '\u2022'.repeat(el.value.length) : el.value) : el.innerText);
    const markOf = (el) => { if (!el[FIELD_MARK]) el[FIELD_MARK] = Math.random() + 1; return el[FIELD_MARK]; };
    const field = () => { const d = deepFocused(); return d && !isFrame(d) && isTextField(d) ? d : null; };
    const seen = new WeakMap(); // field → its text as last queued
    let scripted = 0; // inside execCommand
    const pushText = (el, old, sync) => {
      const now = textOf(el);
      seen.set(el, now);
      if (!sync && old === now) return;
      const last = q[q.length - 1];
      if (last && last.kind === 'text' && last.el === el && last.sync === sync) return; // one entry for the changes in a row
      push({ kind: 'text', el, id: markOf(el), old: typeof old === 'string' ? old : null, sync });
    };
    // changeBy runs fn on thisArg, the focused field, queuing what it did.
    const changeBy = (f, thisArg, args) => {
      let el = null, old = null;
      try { el = field(); if (el && (el === thisArg || el.ownerDocument === thisArg)) old = textOf(el); else el = null; } catch (e) { el = null; }
      const r = Reflect.apply(f, thisArg, args);
      if (el) { try { pushText(el, old, false); } catch (e) {} }
      return r;
    };
    const hookText = (proto, name) => {
      const d = proto && Object.getOwnPropertyDescriptor(proto, name);
      if (!d || !d.configurable) return;
      const wrap = (fn) => new Proxy(fn, { apply: changeBy });
      if (typeof d.set === 'function') Object.defineProperty(proto, name, Object.assign({}, d, { set: wrap(d.set) }));
      else if (typeof d.value === 'function') Object.defineProperty(proto, name, Object.assign({}, d, { value: wrap(d.value) }));
    };
    for (const proto of [window.HTMLInputElement && HTMLInputElement.prototype, window.HTMLTextAreaElement && HTMLTextAreaElement.prototype]) {
      hookText(proto, 'value');
      hookText(proto, 'setRangeText');
    }
    {
      const d = Object.getOwnPropertyDescriptor(Document.prototype, 'execCommand');
      if (d && d.configurable && typeof d.value === 'function') {
        Object.defineProperty(Document.prototype, 'execCommand', Object.assign({}, d, { value: new Proxy(d.value, {
          apply(f, thisArg, args) {
            scripted++;
            try { return changeBy(f, thisArg, args); } finally { scripted--; }
          },
        }) }));
      }
    }
    document.addEventListener('focusin', () => { try { const el = field(); if (el) seen.set(el, textOf(el)); } catch (e) {} }, true);
    // On the window, capturing, so it runs before the page's own listeners
    // (an input mask's).
    window.addEventListener('input', (e) => {
      if (!e.isTrusted || scripted) return;
      try { const el = field(); if (el && e.composedPath().includes(el)) pushText(el, null, true); } catch (err) {}
    }, true);
    // A contenteditable editor changed by script (innerHTML, a node added,
    // a text node's data).
    watch((ms) => {
      try {
        const el = field();
        if (!el || !el.isContentEditable || !ms.some((m) => within(m.target, el))) return;
        pushText(el, seen.has(el) ? seen.get(el) : null, false);
      } catch (e) {}
    }, { childList: true, characterData: true, subtree: true });
  }
  // An item becoming selected (aria-selected="true") inside what the
  // focused element controls: any of its aria-controls targets that exist
  // (Chromium's IA2 CONTROLLER_FOR relations, all of which NVDA's
  // controllerFor loops over), with no active descendant (that is the focus
  // NVDA has then). Chromium fires
  // EVENT_OBJECT_SELECTION on it, unless its container is multiselectable
  // with others selected (EVENT_OBJECT_SELECTIONADD, which NVDA doesn't
  // report), and NVDA reports it as focus (NVDAObject.event_selection). It is
  // queued for NVDA alone, as a selection (selection()). The focused element
  // is NVDA's (deepFocused), inside a shadow root too, and so are its
  // targets there.
  const controlled = (el) => {
    const root = el.getRootNode();
    return (el.getAttribute('aria-controls') || '').trim().split(/\s+/).filter(Boolean)
      .map((id) => byId(root, id)).filter(Boolean);
  };
  const isSelected = (n) => (n.getAttribute('aria-selected') || '').trim().toLowerCase() === 'true';
  const SELECT_CONTAINERS = '[role~="listbox" i], [role~="grid" i], [role~="treegrid" i], [role~="tree" i], [role~="tablist" i]';
  watch((ms) => {
    const el = deepFocused();
    if (!el || isFrame(el) || activeOf(el)) return;
    const targets = controlled(el);
    if (!targets.length) return;
    const seen = new Set();
    for (const m of ms) {
      const t = m.target;
      // The innermost target it is in, if any.
      const c = targets.filter((c) => c !== t && c.contains(t)).reduce((a, b) => (a && !a.contains(b) ? a : b), null);
      if (seen.has(t) || !c || !isSelected(t) || (m.oldValue || '').trim().toLowerCase() === 'true') continue;
      seen.add(t);
      if (t.checkVisibility && !t.checkVisibility({ visibilityProperty: true })) continue;
      const box = (t.parentElement && t.parentElement.closest(SELECT_CONTAINERS)) || c;
      const multi = (box.getAttribute('aria-multiselectable') || '').trim().toLowerCase() === 'true';
      if (multi && Array.from(box.querySelectorAll('[aria-selected]')).filter(isSelected).length > 1) continue;
      push({ kind: 'focus', el: t, nvda: true, selection: true });
    }
  }, { attributes: true, subtree: true, attributeFilter: ['aria-selected'], attributeOldValue: true });
  // The text of the focused element's (or its active descendant's)
  // aria-describedby targets changing changes its description, which NVDA
  // alone speaks (event_descriptionChange); the element NVDA has as its
  // focus (deepFocused), inside a shadow root too.
  const describedBy = (el) => {
    const ids = (el.getAttribute('aria-describedby') || '').trim().split(/\s+/).filter(Boolean);
    const root = el.getRootNode();
    return ids.map((id) => byId(root, id)).filter(Boolean);
  };
  // It also notices focus lost with no focusout: Chrome fires none when the
  // focused element is removed (document.activeElement falls back to body);
  // from the document's records alone, as before.
  watch((ms, shadow) => {
    if (!shadow && had && (!focused() || (lastEl && !lastEl.isConnected))) lostCheck();
    const el = deepFocused();
    if (!el) return;
    const ad = activeOf(el);
    const targets = describedBy(el).concat(ad ? describedBy(ad) : []);
    if (!targets.length) return;
    if (ms.some((m) => targets.some((t) => t.contains(m.target)))) recordNVDA();
  }, { childList: true, characterData: true, subtree: true });
  // The text of the focused element's (or its active descendant's)
  // aria-labelledby targets or associated <label>s (el.labels) changing
  // changes its name: Chromium sends EVENT_OBJECT_NAMECHANGE for it (it
  // skips only a name from contents), and NVDA speaks the new name
  // (event_nameChange); the element NVDA has as its focus (deepFocused),
  // inside a shadow root too.
  const labelledBy = (el) => {
    const ids = (el.getAttribute('aria-labelledby') || '').trim().split(/\s+/).filter(Boolean);
    const root = el.getRootNode();
    return ids.map((id) => byId(root, id)).filter(Boolean).concat(Array.from(el.labels || []));
  };
  // Attributes inside the targets count too (hidden, class, style,
  // aria-hidden, aria-label): Chromium's name changes with them. Inside a
  // shadow root VoiceOver says the new name too (recordNVDA, whose in-place
  // change it hears on the inner element): Chromium's Mac NAME_CHANGED is a
  // title changed notification for every source of a name.
  watch((ms, shadow) => {
    const el = deepFocused();
    if (!el || isFrame(el)) return;
    const ad = activeOf(el);
    const targets = labelledBy(el).concat(ad ? labelledBy(ad) : []);
    if (!targets.length) return;
    // An attribute of the focus itself, inside a wrapping <label>, isn't a
    // change to what the label says.
    if (!ms.some((m) => !(m.type === 'attributes' && (m.target === el || m.target === ad)) &&
      targets.some((t) => t.contains(m.target)))) return;
    if (shadow || el !== focused()) recordNVDA(); else record();
  }, { childList: true, characterData: true, attributes: true, subtree: true });

  // Live regions.
  const elOf = (n) => (n && n.nodeType === 1 ? n : n && n.parentElement);
  // roleOf is el's role: the first token of its role attribute, lower-cased;
  // an <output> without one is a status, as Chromium maps it, so a polite,
  // atomic live region. It and the live region lookups below read role,
  // aria-live, aria-atomic and aria-busy through ariaOf, ElementInternals'
  // too, as Chromium does.
  const roleOf = (el) => (ariaOf(el, 'role') || '').trim().split(/\s+/)[0].toLowerCase() || (el.tagName === 'OUTPUT' ? 'status' : '');
  // regionOf is the live region n is in: the nearest element (n or an
  // ancestor) with a valid aria-live, else a live role. An explicit aria-live
  // wins over the role's default. across goes on from a shadow root to its
  // host (upOf), as the flat tree Chromium builds its tree from does: the
  // batches' records (a node the document holds never has a shadow root
  // above it, so theirs are as before).
  const upOf = (el, across) => el.parentElement || (across && el.parentNode && el.parentNode.host) || null;
  const regionOf = (n, across) => {
    for (let el = elOf(n); el; el = upOf(el, across)) {
      const live = (ariaOf(el, 'aria-live') || '').trim().toLowerCase();
      if (live === 'assertive' || live === 'polite' || live === 'off') return { root: el, politeness: live };
      const role = roleOf(el);
      if (role === 'alert') return { root: el, politeness: 'assertive' };
      if (role === 'status' || role === 'log') return { root: el, politeness: 'polite' };
    }
    return null;
  };
  // The live regions VoiceOver's "Toggle announcements for web region"
  // silences (voweb.go): an element with aria-live polite or assertive, or
  // a live role (alert, status, log, marquee, timer). regionKey names one so
  // that the choice is remembered for the site: its id, else its path of
  // tags from the root, each by its place among its siblings of that tag.
  const LIVE_ROLES = ['alert', 'status', 'log', 'marquee', 'timer'];
  const liveArea = (el) => {
    const live = (ariaOf(el, 'aria-live') || '').trim().toLowerCase();
    return live === 'polite' || live === 'assertive' || LIVE_ROLES.includes(roleOf(el));
  };
  // cache (optional, one per batch while the document stays as it is) holds
  // each element's place among its siblings of its tag, found once per
  // parent, so that many id-less siblings cost a single pass.
  const nthOf = (x, cache) => {
    const p = x.parentElement;
    if (!cache || !p) {
      let i = 1;
      for (let s = x.previousElementSibling; s; s = s.previousElementSibling) if (s.tagName === x.tagName) i++;
      return i;
    }
    let m = cache.get(p);
    if (!m) {
      m = new Map();
      const seen = {};
      for (let c = p.firstElementChild; c; c = c.nextElementSibling) { seen[c.tagName] = (seen[c.tagName] || 0) + 1; m.set(c, seen[c.tagName]); }
      cache.set(p, m);
    }
    return m.get(x);
  };
  const regionKey = (el, cache) => {
    if (el.id) return '#' + el.id;
    const parts = [];
    for (let x = el; x && x.nodeType === 1; x = x.parentElement) {
      const i = nthOf(x, cache);
      parts.unshift(x.tagName.toLowerCase() + ':nth-of-type(' + i + ')');
    }
    return parts.join(' > ');
  };
  // regionAt is the live region n is on or in (liveArea): its key and role,
  // "" for none, with the document's URL.
  // A cursor item that left the document (a live region's text is usually
  // replaced) still reports the region it was marked in, if that lives on;
  // else gone: true, so that Go doesn't take the cursor for the page.
  const areaOfMarked = new WeakMap();
  const regionAt = (n) => {
    if (n && !n.isConnected) {
      const w = areaOfMarked.get(n), a = w && w.deref();
      if (a && a.isConnected) return { key: regionKey(a), role: roleOf(a), url: document.URL, gone: false };
      return { key: '', role: '', url: document.URL, gone: true };
    }
    for (let el = elOf(n); el; el = el.parentElement) {
      if (liveArea(el)) return { key: regionKey(el), role: roleOf(el), url: document.URL, gone: false };
    }
    return { key: '', role: '', url: document.URL, gone: false };
  };
  // areaKeys are the keys of the live regions el is in, innermost first.
  const areaKeys = (el) => {
    const keys = [];
    for (let x = el; x; x = x.parentElement) if (liveArea(x)) keys.push(regionKey(x));
    return keys;
  };
  // hidden: n isn't rendered, or is left out of the accessibility tree.
  const hidden = (n) => {
    const el = elOf(n);
    if (!el || !el.isConnected) return true;
    if (el.closest('[aria-hidden="true" i], [hidden]')) return true;
    if (el.checkVisibility) return !el.checkVisibility({ visibilityProperty: true });
    const s = getComputedStyle(el);
    return s.display === 'none' || s.visibility === 'hidden';
  };
  // Modal dialogs, for Go to track the active one (livemodal.go): on every
  // focusin it queues the element focus moved to (across shadow roots), the
  // nearest modal dialog around it (role dialog or alertdialog with
  // aria-modal="true", or a native modal <dialog>; itself included) and the
  // facts on each dialog focus has moved into (dialogFacts).
  const parentOf = (x) => x.parentNode || x.host || null; // across shadow roots
  const within = (n, root) => { for (let x = n; x; x = parentOf(x)) if (x === root) return true; return false; };
  const isModal = (el) => el.nodeType === 1 && (
    (el.tagName === 'DIALOG' && el.matches(':modal'))
    || ((roleOf(el) === 'dialog' || roleOf(el) === 'alertdialog')
      && (el.getAttribute('aria-modal') || '').trim().toLowerCase() === 'true'));
  const dialogs = new Set(); // WeakRefs to the modal dialogs focus has moved into
  // dialogFacts are, for each dialog focus has moved into, whether it is
  // modal, whether it is hidden or gone, and whether it is inside f (the
  // element focus moved to, if any).
  const dialogFacts = (f) => {
    const out = [];
    for (const r of Array.from(dialogs)) {
      const el = r.deref();
      if (!el) { dialogs.delete(r); continue; }
      out.push({ id: idOf(el), modal: isModal(el), hidden: hidden(el), inFocused: !!f && within(el, f) });
    }
    return out;
  };
  const focusMoved = (f) => {
    let m = null;
    for (let x = f; x && !m; x = parentOf(x)) if (isModal(x)) m = x;
    if (m && !Array.from(dialogs).some((r) => r.deref() === m)) dialogs.add(new WeakRef(m));
    push({ kind: 'focusin', json: JSON.stringify({ doc: DOC, focus: idOf(f), modal: idOf(m), dialogs: dialogFacts(f) }) });
  };
  document.addEventListener('focusin', (e) => focusMoved(e.composedPath()[0]), true);
  // regionsIn are the live region roots at n that are alerts or spoken whole
  // (aria-atomic="true", or role alert / status without aria-atomic="false",
  // as Go's voAtomic): n itself when it is one, then those inside it. Alerts
  // are spoken inserted; VoiceOver remembers the others' text
  // (livevoiceover.go). Other regions inserted filled stay out of the batch.
  const isRegionRoot = (el) => {
    const live = (ariaOf(el, 'aria-live') || '').trim().toLowerCase();
    const role = roleOf(el);
    if (!(live === 'assertive' || live === 'polite' || live === 'off' || ['alert', 'status', 'log'].includes(role))) return false;
    const atomic = (ariaOf(el, 'aria-atomic') || '').trim().toLowerCase();
    return role === 'alert' || atomic === 'true' || (role === 'status' && atomic !== 'false');
  };
  const regionsIn = (n) => n.nodeType !== 1 ? []
    : [...new Set([n, ...n.querySelectorAll('[aria-atomic], [role~="alert" i], [role~="status" i], output'), ...internalsHostsIn(n, isRegionRoot)])].filter(isRegionRoot);
  // FOCUSABLE matches the elements focusable natively or by tabindex.
  const FOCUSABLE = 'a[href], button, input, select, textarea, summary, iframe, [tabindex], [contenteditable]:not([contenteditable="false" i])';
  // The batch: one delivery's changes as data, with no screen reader's rules
  // in it, for Go (liveBatch). Kept are the records inside a live region
  // (an element with aria-live or a live role, "off" included), those
  // inside an element that an element in a live region refers to through
  // aria-labelledby or aria-describedby, those that insert or reveal a live
  // region (an alert, or one VoiceOver remembers the text of), and those
  // that end an aria-busy. Recorded with them, each node by an id that
  // stays the same while the document lives: the whole subtree of each such
  // region (and, when an aria-busy ends, of every region in the document),
  // and of each element referred to by an element whose name or description
  // may have changed (named); the elements between a region and the node
  // inserted or revealed with it; the subtrees the records removed
  // (detached, so with no styles); the ancestors of all those, and of the
  // focused element (attributes alone, "partial"); and the
  // records' other nodes. A reveal (shownBy) is a record of its own,
  // {type: 'reveal', target, attr: its cause}, in the place of the change
  // that made it, the popovers' last. Each element has its
  // attributes that matter to the rules (BATCH_ATTRS, read through ariaOf:
  // those set through ElementInternals too), its tag,
  // editability, focusability, its key when it has aria-live or a live role
  // (regionKey), and, while
  // attached, its computed display and visibility, whether it is rendered
  // (checkVisibility) and whether it is a modal dialog (:modal); each text
  // node its data. Old text and attribute values are in the records; beside
  // them, the ids of every node the delivery added, kept records or not, the
  // document (DOC) and the facts on the dialogs focus has moved into, and
  // the document's own language (docLangFacts: its last content-language
  // meta's first language, its URL, the browser's accept language), which
  // with the lang attributes gives a region's language (VoiceOver's Detect
  // Languages, volanguage.go).
  const BATCH_ATTRS = ['role', 'aria-live', 'aria-atomic', 'aria-relevant', 'aria-busy', 'aria-hidden', 'hidden',
    'aria-label', 'aria-description', 'aria-labelledby', 'aria-describedby', 'id', 'href', 'aria-modal', 'alt',
    'title', 'lang', 'xml:lang', 'type'];
  // NAME_ATTRS are the attributes an element's name or description comes
  // from (Go's nvdaNameAttrs); REF_ATTRS those that refer to other elements
  // for it, by id.
  const NAME_ATTRS = ['aria-labelledby', 'aria-label', 'alt', 'title', 'aria-describedby', 'aria-description'];
  const REF_ATTRS = ['aria-labelledby', 'aria-describedby'];
  const idsIn = (v) => (v || '').trim().split(/\s+/).filter(Boolean);
  const docLangFacts = () => {
    let meta = '';
    document.querySelectorAll('meta[http-equiv]').forEach((m) => {
      if ((m.getAttribute('http-equiv') || '').trim().toLowerCase() !== 'content-language') return;
      const first = (m.getAttribute('content') || '').split(',')[0].trim();
      if (first) meta = first;
    });
    return { meta, url: document.URL, accept: (navigator.languages && navigator.languages[0]) || '' };
  };
  const BATCH_NODES = 50000; // nodes recorded in one batch, at most
  // Node ids, both ways: nodeOf gives Go the node behind an id while it
  // lives, to read from the accessibility tree.
  const ids = new WeakMap(), byID = new Map();
  const forget = new FinalizationRegistry((id) => byID.delete(id));
  let lastID = 0;
  const idOf = (n) => {
    if (!n) return 0;
    let id = ids.get(n);
    if (!id) {
      id = ++lastID;
      ids.set(n, id);
      byID.set(id, new WeakRef(n));
      forget.register(n, id);
    }
    return id;
  };
  const nodeOf = (id) => { const r = byID.get(id); return r ? r.deref() : undefined; };
  // Reveals without a hidden, aria-hidden or role change: an element going
  // from not rendered to rendered by a class or style change, a popover
  // shown or a <details> opened. To Chromium that is the same tree change as
  // a hidden removal: the node becomes unignored or is created
  // (OnIgnoredChanged, ALERT for an alert; live region events for content
  // in an active region), which NVDA and VoiceOver both hear. Records carry
  // only old attribute values, so hiddenTops keeps the tops of the not
  // rendered subtrees in or around the live areas (liveArea) as last seen: a
  // live area not rendered, and the
  // outermost not rendered elements inside a rendered one. A reveal by a
  // change the page side doesn't watch (a stylesheet inserted, a media
  // query) is missed.
  const SHOW_ATTRS = ['class', 'style', 'open'];
  const hiddenTops = new Set(); // WeakRefs
  const hiddenRef = new WeakMap();
  const rendered = (el) => {
    if (el.checkVisibility) return el.checkVisibility({ visibilityProperty: true });
    const s = getComputedStyle(el);
    return s.display !== 'none' && s.visibility !== 'hidden';
  };
  const addTop = (el) => {
    if (hiddenRef.has(el)) return;
    const r = new WeakRef(el);
    hiddenRef.set(el, r);
    hiddenTops.add(r);
  };
  const dropTop = (el) => {
    const r = hiddenRef.get(el);
    if (r) { hiddenTops.delete(r); hiddenRef.delete(el); }
  };
  // scanBelow notes the outermost not rendered elements below a rendered
  // root, without going into them.
  const scanBelow = (root) => {
    const w = document.createTreeWalker(root, NodeFilter.SHOW_ELEMENT, {
      acceptNode: (c) => { if (rendered(c)) return NodeFilter.FILTER_ACCEPT; addTop(c); return NodeFilter.FILTER_REJECT; },
    });
    while (w.nextNode());
  };
  const inArea = (el) => { for (let x = el; x; x = upOf(x, true)) if (liveArea(x)) return true; return false; };
  // watchedAt are the watched elements a change to el can reveal: el, when
  // it is in a live area, and the live areas inside it.
  const watchedAt = (el) => {
    if (!el || el.nodeType !== 1 || !el.isConnected) return [];
    const out = new Set(inArea(el) ? [el] : []);
    el.querySelectorAll('[aria-live], [role], output').forEach((x) => { if (liveArea(x)) out.add(x); });
    for (const x of internalsHostsIn(el, liveArea)) out.add(x);
    return [...out];
  };
  // seeShown notes the rendering at el: the watched elements there, not
  // rendered (a top) or rendered (the tops below them).
  const seeShown = (el) => {
    for (const t of watchedAt(el)) {
      if (rendered(t)) scanBelow(t); else addTop(t);
    }
  };
  // shownBy are the nodes a change to el (by cause: an attribute of
  // SHOW_ATTRS, or "popover") revealed: each top at or inside it seen not
  // rendered and rendered now, the outermost ones; and, for a <details>
  // opened (open, was absent), its content (its child nodes but its
  // summary) that is rendered now, text that isn't blank included.
  const shownBy = (el, cause, old) => {
    let out = [];
    if (!el || el.nodeType !== 1 || !el.isConnected) return out;
    for (const r of Array.from(hiddenTops)) {
      const t = r.deref();
      if (!t || !t.isConnected) { hiddenTops.delete(r); if (t) hiddenRef.delete(t); continue; }
      if (!el.contains(t)) continue;
      if (rendered(t)) { dropTop(t); out.push(t); }
    }
    out = out.filter((x) => !out.some((y) => y !== x && y.contains(x)));
    if (cause === 'open' && el.tagName === 'DETAILS' && old === null && el.open && rendered(el)) {
      const summary = Array.from(el.children).find((c) => c.tagName === 'SUMMARY');
      el.childNodes.forEach((c) => {
        if (c === summary || out.includes(c)) return;
        if (c.nodeType === 1 ? rendered(c) : c.nodeType === 3 && c.data.trim() !== '') out.push(c);
      });
    }
    seeShown(el);
    if (inArea(el) && !rendered(el)) addTop(el);
    return out;
  };
  let liveObs = null;
  const popped = []; // popovers toggled since the last batch
  // shadow says the records come from a shadow root: the focus is the
  // element inside it (deepFocused), and the nodes' parents go on from the
  // root to its host (flatParent), so Go finds a region around the
  // component. A node the document holds has no shadow root
  // above it, so the document's batches are as before.
  const flatParent = (n) => { const p = n.parentNode; return p && p.nodeType === 11 && p.host ? p.host : p; };
  const batchOf = (ms, shadow) => {
    const roots = new Set();
    const keyCache = new Map(); // regionKey's sibling places, for this batch
    const paths = []; // [region, the node it was inserted or revealed with]
    const regionAt = (n) => { const r = regionOf(n, true); if (r) roots.add(r.root); return !!r; };
    const regionsAt = (n) => {
      const a = n.isConnected ? regionsIn(n) : [];
      a.forEach((el) => { roots.add(el); paths.push([el, n]); });
      return a.length > 0;
    };
    // A node revealed by CSS, a popover or <details> is kept as a reveal
    // when it is in a live region, or is or holds an alert
    // or a region spoken whole; once per batch.
    const kept = [];
    const revealed = new Set();
    const reveal = (cause) => (x) => {
      if (revealed.has(x)) return;
      const inRegion = regionAt(x);
      if (!regionsAt(x) && !inRegion) return;
      revealed.add(x);
      kept.push({ reveal: x, cause });
    };
    // The elements whose name or description may have changed (by a
    // NAME_ATTRS change, or a change inside an element they refer to), with
    // the ids they referred to before: the elements they refer to, now and
    // before, are recorded whole, so Go can work out the name and
    // description on both sides (nvdaNameChanges).
    const named = new Map();
    const nameAt = (el, old) => {
      if (!named.has(el)) named.set(el, []);
      if (old) named.get(el).push(...idsIn(old));
    };
    // refsIn are the elements in a live region that refer to an id through
    // aria-labelledby or aria-describedby, by id, in one tree scope; once
    // per batch.
    const refsCache = new Map();
    const refsIn = (scope) => {
      let m = refsCache.get(scope);
      if (m) return m;
      m = new Map();
      if (scope.querySelectorAll) {
        scope.querySelectorAll('[aria-labelledby], [aria-describedby]').forEach((el) => {
          if (!regionOf(el, true)) return;
          for (const a of REF_ATTRS) {
            for (const id of idsIn(el.getAttribute(a))) {
              if (!m.has(id)) m.set(id, []);
              if (!m.get(id).includes(el)) m.get(id).push(el);
            }
          }
        });
      }
      refsCache.set(scope, m);
      return m;
    };
    // referredAt reports whether node n is in an element that an element in
    // a live region refers to (Blink's AXRelationCache::UpdateRelatedText),
    // noting each such element and its region.
    const referredAt = (n) => {
      const el = elOf(n);
      if (!el || !el.isConnected) return false;
      const refs = refsIn(el.getRootNode());
      if (!refs.size) return false;
      let found = false;
      for (let x = el; x; x = x.parentElement) {
        const by = x.id && refs.get(x.id);
        if (!by) continue;
        for (const r of by) { regionAt(r); nameAt(r, null); found = true; }
      }
      return found;
    };
    // idsAt notes the elements in a live region that refer to one of ids in
    // the tree scope of node n, with their regions (Blink's
    // MaybeNewRelationTarget and UpdateRelatedTreeAfterChange); true if any.
    const idsAt = (n, ids) => {
      const refs = refsIn(n.getRootNode());
      let found = false;
      for (const id of ids) {
        for (const r of refs.get(id) || []) { regionAt(r); nameAt(r, null); found = true; }
      }
      return found;
    };
    // The elements an id moved off, recorded whole.
    const lost = new Set();
    // movedIn: a node added or removed holds an id an element in a live
    // region refers to.
    const movedIn = (m, n) => {
      if (n.nodeType !== 1 || !refsIn(m.target.getRootNode()).size) return false;
      const ids = [];
      if (n.id) ids.push(n.id);
      n.querySelectorAll('[id]').forEach((x) => ids.push(x.id));
      return ids.length > 0 && idsAt(m.target, ids);
    };
    // trims are the childList records kept only for the referred ids moved
    // by them: just the nodes holding those ids are recorded, not every
    // node the record added or removed.
    const trims = new Map();
    const keepRecord = (m) => {
      let keep = regionAt(m.target);
      if (referredAt(m.target)) keep = true;
      if (m.type === 'childList') {
        const trim = { added: Array.from(m.addedNodes).filter((n) => movedIn(m, n)), removed: Array.from(m.removedNodes).filter((n) => movedIn(m, n)) };
        if (trim.added.length || trim.removed.length) {
          if (!keep) trims.set(m, trim);
          keep = true;
        }
      }
      if (m.type === 'attributes' && m.attributeName === 'id') {
        // An id moves: the elements referring to the old and the new one.
        if (m.target.isConnected && idsAt(m.target, [m.oldValue, m.target.id].filter(Boolean))) {
          keep = true;
          lost.add(m.target);
        }
        return keep;
      }
      if (m.type === 'attributes' && NAME_ATTRS.includes(m.attributeName) && keep && m.target.nodeType === 1) {
        nameAt(m.target, REF_ATTRS.includes(m.attributeName) ? m.oldValue : null);
      }
      if (m.type === 'childList') m.addedNodes.forEach((n) => { if (regionsAt(n)) { keep = true; trims.delete(m); } });
      // A removed region is kept too, so Go can drop what it remembers for it.
      if (m.type === 'childList') m.removedNodes.forEach((n) => { if (regionsIn(n).length) { keep = true; trims.delete(m); } });
      if (m.type !== 'attributes') return keep;
      const el = m.target;
      if (m.attributeName === 'aria-busy') {
        const ended = (m.oldValue || '').trim().toLowerCase() === 'true' && (ariaOf(el, 'aria-busy') || '').trim().toLowerCase() !== 'true';
        if (!ended) return keep;
        const addRoot = (x) => { const r = regionOf(x); if (r && r.root === x) roots.add(x); };
        document.querySelectorAll('[aria-live], [role], output').forEach(addRoot);
        internalsHostsIn(document, () => true).forEach(addRoot);
        return true;
      }
      if (m.attributeName === 'hidden' || m.attributeName === 'aria-hidden' || m.attributeName === 'role') {
        if (regionsAt(el)) keep = true;
      }
      return keep;
    };
    for (const m of ms) {
      if (m.type === 'attributes' && SHOW_ATTRS.includes(m.attributeName)) {
        shownBy(m.target, m.attributeName, m.oldValue).forEach(reveal(m.attributeName));
        continue;
      }
      if (keepRecord(m)) kept.push(m);
      if (m.type === 'attributes' && m.attributeName === 'hidden') seeShown(m.target);
    }
    for (const el of popped.splice(0)) shownBy(el, 'popover', null).forEach(reveal('popover'));
    for (const m of ms) m.addedNodes.forEach((n) => { if (n.nodeType === 1) seeShown(n); });
    if (!kept.length) return null;
    const nodes = {};
    let count = 0, truncated = false;
    const record = (n, partial) => {
      const id = idOf(n);
      const had = nodes[id];
      if (had && (partial || !had.partial)) return id;
      if (!had && count >= BATCH_NODES) { truncated = true; return id; }
      if (!had) count++;
      const p = flatParent(n);
      const x = { t: n.nodeType, parent: p && p.nodeType === 1 ? idOf(p) : 0, connected: n.isConnected };
      if (n.nodeType === 3) x.data = n.data;
      if (n.nodeType === 1) {
        x.tag = n.tagName;
        x.attrs = {};
        for (const a of BATCH_ATTRS) { const v = ariaOf(n, a); if (v !== null) x.attrs[a] = v; }
        x.editable = n.isContentEditable;
        x.focusable = n.matches(FOCUSABLE) && !n.matches(':disabled');
        if (n.isConnected && (ariaOf(n, 'aria-live') !== null || LIVE_ROLES.includes(roleOf(n)))) x.key = regionKey(n, keyCache);
        if (n.isConnected) {
          const s = getComputedStyle(n);
          x.display = s.display;
          x.visibility = s.visibility;
          x.visible = n.checkVisibility ? n.checkVisibility({ visibilityProperty: true }) : s.display !== 'none' && s.visibility !== 'hidden';
          if (x.visible) dropTop(n); else if (inArea(n)) addTop(n);
          try { x.modal = n.matches(':modal'); } catch (e) { x.modal = false; }
        }
      }
      if (partial) x.partial = true;
      else x.children = Array.from(n.childNodes, idOf);
      nodes[id] = x;
      return id;
    };
    const subtree = (n) => { record(n, false); n.childNodes.forEach(subtree); };
    const ancestors = (n) => { for (let p = n && flatParent(n); p && p.nodeType === 1; p = flatParent(p)) record(p, true); };
    for (const root of roots) { subtree(root); ancestors(root); }
    // The elements a named one refers to, now and before.
    for (const [el, old] of named) {
      const scope = el.getRootNode();
      const refIds = new Set(old);
      for (const a of REF_ATTRS) idsIn(el.getAttribute(a)).forEach((id) => refIds.add(id));
      for (const id of refIds) {
        const t = byId(scope, id);
        if (t) { subtree(t); ancestors(t); }
      }
    }
    for (const t of lost) { subtree(t); ancestors(t); }
    // The elements between a region and the node inserted or revealed with
    // it, with their children listed, so the region can be found from it.
    for (const [el, top] of paths) {
      for (let x = el, p = flatParent(x); x !== top && p && p.nodeType === 1; x = p, p = flatParent(x)) record(p, false);
    }
    const records = kept.map((m) => {
      // A reveal: the node and what revealed it (an attribute of
      // SHOW_ATTRS, or "popover").
      if (m.reveal) {
        record(m.reveal, true);
        ancestors(m.reveal);
        const v = { type: 'reveal', target: idOf(m.reveal), attr: m.cause };
        return v;
      }
      const trim = trims.get(m);
      const gone = trim ? trim.removed : m.removedNodes;
      const came = trim ? trim.added : m.addedNodes;
      gone.forEach(subtree);
      for (const n of [m.target, ...came, m.previousSibling, m.nextSibling]) {
        if (n) { record(n, true); ancestors(n); }
      }
      const r = { type: m.type, target: idOf(m.target) };
      if (m.type === 'childList') {
        r.added = Array.from(came, idOf);
        r.removed = Array.from(gone, idOf);
        r.prev = idOf(m.previousSibling);
        r.next = idOf(m.nextSibling);
      } else {
        if (m.type === 'attributes') r.attr = m.attributeName;
        r.old = m.oldValue;
      }
      return r;
    });
    const f = shadow ? deepFocused() : focused();
    if (f) { record(f, true); ancestors(f); }
    // Every node the delivery added, kept records or not: a change inside
    // one is part of the addition.
    const added = [];
    for (const m of ms) m.addedNodes.forEach((n) => added.push(idOf(n)));
    return { doc: DOC, records, nodes, added, focus: idOf(f), dialogs: dialogFacts(null), truncated, docLang: docLangFacts() };
  };

  const deliverLive = (ms, shadow) => {
    const batch = batchOf(ms, shadow === true);
    if (batch) push({ kind: 'batch', json: JSON.stringify(batch) });
  };
  const LIVE_OPTS = {
    childList: true, characterData: true, characterDataOldValue: true, subtree: true, attributes: true,
    attributeOldValue: true, attributeFilter: ['aria-busy', 'hidden', 'aria-hidden', 'role', 'id', ...NAME_ATTRS, ...SHOW_ATTRS],
  };
  // Each shadow root's changes are batches of their own (watchShadow), from
  // DOMContentLoaded on as the document's; the open roots the parser made
  // (declarative shadow DOM) are found then.
  const observeLive = () => {
    seeShown(document.documentElement);
    liveObs = new MutationObserver((ms) => deliverLive(ms, false));
    liveObs.observe(document, LIVE_OPTS);
    openRootsIn(document);
    for (const r of shadowRefs) {
      const root = r.deref();
      if (root) root.childNodes.forEach((n) => { if (n.nodeType === 1) seeShown(n); });
    }
    watchShadow((ms) => deliverLive(ms, true), LIVE_OPTS);
  };
  // A popover shown or hidden changes no attribute: its beforetoggle notes
  // the rendering before (seeShown), its toggle, once it is shown or
  // hidden, is a batch of its own, with the delivery still pending before
  // it (shownBy).
  document.addEventListener('beforetoggle', (e) => {
    const el = e.target;
    if (liveObs && el.nodeType === 1 && el.hasAttribute('popover')) seeShown(el);
  }, true);
  document.addEventListener('toggle', (e) => {
    const el = e.target;
    if (!liveObs || el.nodeType !== 1 || !el.hasAttribute('popover')) return;
    popped.push(el);
    deliverLive(liveObs.takeRecords(), false);
  }, true);
  if (document.readyState === 'loading') document.addEventListener('DOMContentLoaded', observeLive, { once: true });
  else observeLive();
  // The top document finishing loading (its load event), with whether an
  // element has focus then and how the load went (loadTiming), for Go (page
  // load). A document the page side is installed in after it loaded didn't
  // load now, so it queues nothing.
  // The load's timing, from Navigation, Paint and Resource Timing, in ms
  // since the navigation started (timeOrigin, epoch ms): when the response
  // came (commit), DOMContentLoaded, the first contentful paint (0 for
  // none), the load event, and each request's start and end, the document's
  // own first (VoiceOver's load progress, pageload.go). null without
  // Navigation Timing.
  const ajaxStarts = [];
  if (window.top === window && document.readyState !== 'complete') {
    const of = window.fetch;
    if (typeof of === 'function') {
      // A Proxy keeps name, length and a native-looking toString.
      window.fetch = new Proxy(of, {
        apply(target, thisArg, args) {
          ajaxStarts.push(performance.now());
          return Reflect.apply(target, thisArg, args);
        },
      });
    }
    const os = XMLHttpRequest.prototype.send;
    XMLHttpRequest.prototype.send = new Proxy(os, {
      apply(target, thisArg, args) {
        ajaxStarts.push(performance.now());
        return Reflect.apply(target, thisArg, args);
      },
    });
  }
  const loadTiming = () => {
    try {
      const nav = performance.getEntriesByType('navigation')[0];
      if (!nav) return null;
      const fcp = performance.getEntriesByType('paint').find((e) => e.name === 'first-contentful-paint');
      const reqs = [[nav.startTime, nav.responseEnd, 1]];
      // fetch and XHR still pending at the load event have no Resource Timing
      // entry yet: they come from the starts noted above (ajaxStarts), a start
      // taking the entry that began at it, if any, else counting as pending.
      const spare = ajaxStarts.slice();
      for (const r of performance.getEntriesByType('resource')) {
        if (r.initiatorType === 'fetch' || r.initiatorType === 'xmlhttprequest') {
          let at = -1;
          spare.forEach((s, i) => { if (Math.abs(s - r.startTime) < 50 && (at < 0 || Math.abs(s - r.startTime) < Math.abs(spare[at] - r.startTime))) at = i; });
          if (at >= 0) spare.splice(at, 1);
          reqs.push([r.startTime, r.responseEnd, 1]);
          continue;
        }
        reqs.push([r.startTime, r.responseEnd, (['navigation', 'script', 'link'].includes(r.initiatorType) || (r.initiatorType === 'css' && /\.(css|woff2?|ttf|otf)([?#]|$)/i.test(r.name)) || r.renderBlockingStatus === 'blocking') ? 1 : 0]);
      }
      for (const s of spare) reqs.push([s, 0, 1]);
      return {
        origin: performance.timeOrigin, commit: nav.responseStart, dcl: nav.domContentLoadedEventStart,
        fcp: fcp ? fcp.startTime : 0, end: nav.loadEventStart, reqs,
      };
    } catch (e) {
      return null;
    }
  };
  if (window.top === window && document.readyState !== 'complete') {
    window.addEventListener('load', () => push({ kind: 'load', json: JSON.stringify({ focused: !!focused(), timing: loadTiming() }) }), { once: true });
  }
  // The top document scrolling to a fragment's target (Blink's
  // scrolled-to-anchor), for Go (scrollanchor.go): a fragment navigation
  // that isn't a history traversal, by a link, a click or a script setting
  // location.hash, the same fragment again included (no hashChange then),
  // with where the document was and where it goes; not history.pushState
  // or replaceState, which don't scroll. It is queued once the navigation
  // has run, after the focus it may bring.
  if (window.top === window && window.navigation) {
    let viaHistory = false;
    for (const m of ['pushState', 'replaceState']) {
      const orig = History.prototype[m];
      if (typeof orig !== 'function') continue;
      History.prototype[m] = function () {
        viaHistory = true;
        try { return orig.apply(this, arguments); } finally { viaHistory = false; }
      };
    }
    const base = (u) => u.split('#')[0];
    window.navigation.addEventListener('navigate', (e) => {
      if (viaHistory || e.navigationType === 'traverse' || !e.destination || !e.destination.sameDocument) return;
      const from = location.href, url = e.destination.url;
      if (!url.includes('#') || base(url) !== base(from)) return;
      setTimeout(() => {
        if (!e.defaultPrevented && location.href === url) push({ kind: 'anchor', json: JSON.stringify({ from, url }) });
      }, 0);
    });
  }
  // Menus (menustart.go): a role="menu" element going from ignored to shown
  // in Chromium's tree, or back. Chromium keeps an element hidden by
  // visibility:hidden, aria-hidden, display:none or the hidden attribute (on
  // it or an ancestor; inert taken as the same, unchecked) in its tree as
  // ignored, the same node, so revealing or hiding it again is an ignored
  // change (OnIgnoredChanged:
  // MENU_POPUP_START, MENU_POPUP_END); a menu created (inserted, already
  // shown or not) fires nothing. Each menu's state is checked once the task
  // that changed it ended (a timer), so the focus entries of that task come
  // first: on changes to the attributes that hide or show an element (its
  // style or class too), the DOM's children, focus moving (a :focus-within
  // rule) and the pointer (:hover). One entry per such batch, for the last
  // menu in document order that changed (NVDA keeps one menu event per
  // batch): {id, shown, moved}, moved saying focus moved in the batch (a
  // focusin, or the focused element's active descendant changing). A menu
  // hidden is queued 50 ms later, with the element focused then (focus, 0
  // for none): when NVDA's _fakeFocus looks for the focus.
  const MENU_ATTRS = ['style', 'class', 'hidden', 'aria-hidden', 'inert', 'role', 'aria-activedescendant'];
  const menuState = new WeakMap(); // menu → {shown, gen}: as last checked, at check gen
  let menuGen = 0, menuSeq = 0, menuPending = false, menuMoved = false;
  const menuShown = (el) => !el.closest('[aria-hidden="true" i], [inert]')
    && (el.checkVisibility ? el.checkVisibility({ visibilityProperty: true }) : getComputedStyle(el).display !== 'none' && getComputedStyle(el).visibility !== 'hidden');
  const menuCheck = () => {
    menuPending = false;
    const moved = menuMoved;
    menuMoved = false;
    const gen = ++menuGen;
    let last = null;
    for (const el of document.querySelectorAll('[role~="menu" i]')) {
      if (roleOf(el) !== 'menu') continue;
      const shown = menuShown(el), was = menuState.get(el);
      menuState.set(el, { shown, gen });
      // A menu not there at the check before is new: no event.
      if (was && was.gen === gen - 1 && was.shown !== shown) last = { el, shown };
    }
    if (!last) return;
    const id = idOf(last.el);
    const seq = ++menuSeq;
    if (last.shown) {
      push({ kind: 'menu', json: JSON.stringify({ id, shown: true, moved }) });
      return;
    }
    setTimeout(() => {
      // A menu entry queued since (shown again): NVDA's _fakeFocus finds its
      // focus changed and drops this one.
      if (seq !== menuSeq) return;
      const f = focused();
      if (f && isFrame(f)) return; // the focus is in a frame's document
      push({ kind: 'menu', json: JSON.stringify({ id, shown: false, moved, focus: idOf(f) }) });
    }, 50);
  };
  const menuSoon = () => { if (!menuPending) { menuPending = true; setTimeout(menuCheck, 0); } };
  new MutationObserver((ms) => {
    const f = focused();
    if (f && ms.some((m) => m.attributeName === 'aria-activedescendant' && m.target === f)) menuMoved = true;
    menuSoon();
  }).observe(document, { childList: true, subtree: true, attributes: true, attributeFilter: MENU_ATTRS });
  document.addEventListener('focusin', () => { menuMoved = true; menuSoon(); }, true);
  for (const type of ['focusout', 'mouseover', 'mouseout', 'transitionend', 'animationend']) document.addEventListener(type, menuSoon, true);
  menuSoon(); // the menus there already, as they are
  // Range values: the ids of the elements whose aria-valuenow,
  // aria-valuetext or value attribute changed in one delivery (a
  // <progress>'s value reflects to its attribute), for Go to read their
  // value from the accessibility tree (progress bar updates, NVDA's alone),
  // in shadow roots too.
  watch((ms) => {
    const els = new Set();
    for (const m of ms) if (m.target.nodeType === 1 && m.target.isConnected) els.add(m.target);
    if (els.size) push({ kind: 'value', json: JSON.stringify({ ids: Array.from(els, idOf) }) });
  }, { attributes: true, subtree: true, attributeFilter: ['aria-valuenow', 'aria-valuetext', 'value'] });
  // The item under the VoiceOver cursor (Go marks it, cursor(), with a
  // token naming the mark; voWatchCursor): changes to it that Chromium
  // tells VoiceOver of for any element, not only the focused one
  // (voCursorChange). 'state': a WATCH attribute of it changed, it fired
  // input / change, or a script's change set no attribute (the setter hooks'
  // cursorChanged), while it isn't the focused element or its active
  // descendant (whose changes record() queues). 'rows': aria-expanded
  // changed on a row or tree item of the table it is in (the one case
  // Chromium posts a row count change for); Go says it when the count did.
  // 'status': the text of the status (role="status") it is in changed, with
  // whether its live region speaks that already (aria-live isn't "off").
  let cursorRef = null, cursorToken = 0;
  const TABLES = '` + voTablesSelector + `';
  // The attributes Chromium tells VoiceOver of for any element: checked state,
  // expanded state and the value (not aria-disabled, labels, etc.).
  const CURSOR_ATTRS = ['aria-checked', 'aria-pressed', 'checked', 'aria-expanded', 'open', 'aria-valuenow', 'aria-valuetext', 'value'];
  const cursorEl = () => { const el = cursorRef && cursorRef.deref(); return el && el.isConnected ? el : null; };
  const tableOf = (el) => el.closest(TABLES);
  const statusOf = (el) => { for (let x = el; x; x = x.parentElement) if (roleOf(x) === 'status') return x; return null; };
  const pushCursor = (what, el, extra) => push({ kind: 'cursor', json: JSON.stringify(Object.assign({ token: cursorToken, what, id: idOf(el) }, extra || {})) });
  const isFocusOrActive = (el) => {
    const f = focused();
    if (!f) return false;
    if (f === el) return true;
    const ad = activeOf(f);
    return ad === el;
  };
  new MutationObserver((ms) => {
    const el = cursorEl();
    if (!el) return;
    if (!isFocusOrActive(el) && ms.some((m) => m.type === 'attributes' && m.target === el && CURSOR_ATTRS.includes(m.attributeName))) pushCursor('state', el);
    const table = tableOf(el);
    if (table && ms.some((m) => m.type === 'attributes' && m.attributeName === 'aria-expanded' && table.contains(m.target) && (m.target.localName === 'tr' || ['row', 'treeitem'].includes(roleOf(m.target))))) pushCursor('rows', table);
    const st = statusOf(el);
    if (st && ms.some((m) => (m.type === 'childList' || m.type === 'characterData') && st.contains(m.target))) {
      const r = regionOf(st);
      pushCursor('status', st, { text: st.innerText || st.textContent || '', live: !!r && r.politeness !== 'off', url: document.URL, keys: areaKeys(st) });
    }
  }).observe(document, { attributes: true, childList: true, characterData: true, subtree: true, attributeFilter: WATCH.concat(CURSOR_ATTRS) });
  // Watched hot spots (Go marks each, hotspot(), by its backendDOMNodeId;
  // vohotspot.go): a change to the item's text or value, wherever the cursor
  // is, queues 'hotspot' with its new text (a field's or range's value,
  // else its text) and whether its live region speaks that already. A
  // change the cursor's own entries say (a value of the item under the
  // cursor, a status it is in) is left to them. Go keeps the Map on the
  // hot spot set in force (an activity's own, or the session's): a switch,
  // or entering a tab whose marks follow another set, unmarks the old
  // set's watched items and marks the new set's (voFollowHotSpots).
  const hotSpots = new Map();
  const hotValue = (el) => {
    const t = el.localName;
    if (t === 'textarea' || (t === 'input' && !/^(checkbox|radio|button|submit|reset|image|hidden)$/i.test(el.type))) return el.value;
    if (t === 'select') return Array.from(el.selectedOptions, (o) => o.text).join(', ');
    return el.getAttribute('aria-valuetext') || el.getAttribute('aria-valuenow') || null;
  };
  const hotText = (el) => { if (el.nodeType !== 1) return el.data || ''; const v = hotValue(el); return v !== null ? v : (el.innerText || el.textContent || ''); };
  const checkHotSpots = () => {
    for (const [spot, s] of hotSpots) {
      const el = s.ref.deref();
      if (!el || !el.isConnected) continue;
      const text = hotText(el);
      if (text === s.text) continue;
      s.text = text;
      const cur = cursorEl(), st = cur && statusOf(cur);
      if ((el === cur && el.nodeType === 1 && hotValue(el) !== null) || (st && st.contains(el))) continue;
      const r = regionOf(el);
      push({ kind: 'cursor', json: JSON.stringify({ what: 'hotspot', spot, text, live: !!r && r.politeness !== 'off', url: document.URL, keys: areaKeys(elOf(el)) }) });
    }
  };
  new MutationObserver(() => { if (hotSpots.size) checkHotSpots(); })
    .observe(document, { attributes: true, childList: true, characterData: true, subtree: true, attributeFilter: CURSOR_ATTRS });
  for (const type of ['input', 'change']) {
    document.addEventListener(type, (e) => {
      const el = cursorEl();
      if (el && e.target === el && !isFocusOrActive(el)) pushCursor('state', el);
      if (hotSpots.size) checkHotSpots();
    }, true);
  }
  // Where focus already is, as if it had just moved there.
  {
    let f = document.activeElement;
    f = f && (innerOf(f) || f);
    if (f && f !== document.body) focusMoved(f);
  }

  // The clipboard: the text the page puts there, by a copy or cut (its own
  // clipboardData when a handler set it, else the selection, read after the
  // page's handlers ran) or navigator.clipboard.writeText. NVDA's own copy is
  // recorded in Go instead.
  const clip = (text) => push({ kind: 'clip', text: String(text).slice(0, 100000) });
  // ariaNotify (on the document or an element), where the browser has it:
  // the announcement, its priority and interrupt, then the page's call.
  for (const proto of [Document.prototype, Element.prototype]) {
    const orig = proto.ariaNotify;
    if (typeof orig !== 'function') continue;
    proto.ariaNotify = function (text, opts) {
      try {
        push({ kind: 'notify', json: JSON.stringify({ text: String(text), priority: (opts && opts.priority) || 'normal', interrupt: (opts && opts.interrupt) || 'none' }) });
      } catch (e) {}
      return orig.apply(this, arguments);
    };
  }
  // Chrome's form validation bubble (validation.go): a failed submit or a
  // reportValidity() fires a non-bubbling invalid event on each invalid
  // control, in tree order, and Blink focuses the first whose event the page
  // didn't cancel and shows its validationMessage. checkValidity() fires the
  // same events with no bubble, so they are left out (checking). Read once
  // the task that fired them ends: the page's handlers have run (a cancelled
  // event shows nothing) and focus has moved.
  {
    let checking = 0, fired = null;
    for (const C of [HTMLInputElement, HTMLSelectElement, HTMLTextAreaElement, HTMLButtonElement, HTMLFieldSetElement,
      HTMLOutputElement, HTMLObjectElement, HTMLFormElement, window.ElementInternals]) {
      const proto = C && C.prototype, orig = proto && proto.checkValidity;
      if (typeof orig !== 'function') continue;
      proto.checkValidity = function () {
        checking++;
        try { return orig.apply(this, arguments); } finally { checking--; }
      };
    }
    document.addEventListener('invalid', (e) => {
      if (checking || !e.isTrusted) return;
      if (!fired) {
        fired = [];
        setTimeout(() => {
          const evs = fired;
          fired = null;
          const ev = evs.find((x) => !x.defaultPrevented);
          const el = ev && ev.target;
          if (!el || !el.isConnected || deepFocused() !== el) return; // Blink's alert is for the focused control itself
          // Blink leaves the message out when aria-errormessage resolves to an
          // element (ElementsFromAttributeOrInternals): by attribute, script or internals.
          try {
            let els = el.ariaErrorMessageElements;
            if (!els || !els.length) { const it = internalsOf.get(el); els = it && it.ariaErrorMessageElements; }
            if (els && els.length) return;
          } catch (x) {}
          let text = '';
          try {
            // A form-associated custom element's are its internals'.
            const src = 'validationMessage' in el ? el : internalsOf.get(el);
            const v = src && src.validity;
            text = String((src && src.validationMessage) || '').trim();
            // A pattern mismatch's sub-message, which Chromium's alert
            // appends: the title (InputType::ValidationMessage).
            const title = el instanceof HTMLInputElement && v && v.patternMismatch && !v.customError && !v.valueMissing && !v.typeMismatch ? (el.getAttribute('title') || '').trim() : '';
            if (text && title) text += ' ' + title;
          } catch (x) {}
          if (text) push({ kind: 'validation', json: JSON.stringify({ text }) });
        }, 0);
      }
      fired.push(e);
    }, true);
  }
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

  let lastNVDA = false, lastProp = false, lastSelection = false, lastFollowed = false, lastFresh = false, lastT;
  window.__aclioAnnouncer = {
    q,
    now: record,
    // regionAt is the live region a node is on or in, for VoiceOver's
    // "Toggle announcements for web region" (voweb.go).
    regionAt,
    // aria is an element's ARIA attribute as Chromium reads it: the content
    // attribute, else what its ElementInternals set (ariaOf), else null; for
    // the focus's aria-current and aria-sort (focusedElementJS), its
    // ancestors' and browse mode's (internals.go).
    aria: ariaOf,
    // internalsHosts are the connected elements whose ElementInternals were
    // noted, in shadow roots too: for browse mode (internalsAttrsIn).
    internalsHosts: () => internalsRefs.map((r) => r.deref()).filter((el) => el && el.isConnected),
    // peek is the time of the first entry, undefined when there is none.
    peek: () => (q.length ? q[0].t : undefined),
    // onlyNVDA reports whether the entry next() handed over last is a focus
    // entry NVDA alone hears of (recordNVDA).
    onlyNVDA: () => lastNVDA,
    // propChange reports whether that entry is a script's change to a
    // control's state or value that sets no attribute, which VoiceOver
    // hears after NVDA.
    propChange: () => lastProp,
    // selection reports whether that entry is an item selected inside what
    // the focused element controls, which NVDA reports as focus.
    selection: () => lastSelection,
    // followed reports whether that entry is focus lost (the document) with
    // a new focus queued after it, which wins.
    followed: () => lastFollowed,
    // fresh reports whether that entry is a focusin's, focus moving to the
    // element, not a change to it.
    fresh: () => lastFresh,
    // stamp is that entry's time, as peek gives it.
    stamp: () => lastT,
    // A clipboard entry comes out as its text behind 'c', a batch as its
    // JSON behind 'd', a focusin as its JSON behind 'm', a value entry as
    // its JSON behind 'v'.
    next: () => {
      const e = q.shift();
      lastNVDA = !!(e && e.nvda);
      lastProp = !!(e && e.prop);
      lastSelection = !!(e && e.selection);
      lastFresh = !!(e && e.fresh);
      lastT = e ? e.t : undefined;
      lastFollowed = !!(e && e.el === document && q.some((x) => x.kind === 'focus' && !x.nvda && x.el !== document));
      if (!e) return e;
      if (e.kind === 'clip') return 'c' + e.text;
      if (e.kind === 'batch') return 'd' + e.json;
      if (e.kind === 'focusin') return 'm' + e.json;
      if (e.kind === 'value') return 'v' + e.json;
      if (e.kind === 'cursor') return 'u' + e.json;
      if (e.kind === 'load') return 'l' + e.json;
      if (e.kind === 'anchor') return 'a' + e.json;
      if (e.kind === 'notify') return 'n' + e.json;
      if (e.kind === 'validation') return 'V' + e.json;
      if (e.kind === 'menu') return 'M' + e.json;
      if (e.kind === 'text') return 't' + JSON.stringify({ id: e.id, old: e.old, sync: e.sync });
      // A selection entry comes out as 's', then '1' when focus has moved
      // on to another element since (its entry still queued), else '0'.
      if (e.kind === 'select') return 's' + (q.some((x) => x.kind === 'focus' && !x.nvda && x.el !== e.el) ? '1' : '0');
      return e.el;
    },
    // node is the node a batch calls id, undefined once it is gone.
    node: nodeOf,
    // modal is this document's active modal dialog, its id taken from
    // byDoc (Go's announcer.modals, by DOC), while it is still shown and
    // modal (livemodal.go); undefined for none.
    modal: (byDoc) => {
      const el = byDoc && byDoc[DOC] ? nodeOf(byDoc[DOC]) : undefined;
      return el && isModal(el) && !hidden(el) ? el : undefined;
    },
    // inner is the element focus is on inside el's shadow roots, closed
    // ones included, null when it isn't inside them: NVDA's focus in a web
    // component (focusedOf, NVDAFocus).
    inner: innerOf,
    // cursor marks n (its element, for a text node) as the item under the
    // VoiceOver cursor, its entries carrying token.
    cursor: (n, token) => {
      const el = n && (n.nodeType === 1 ? n : n.parentElement);
      cursorRef = el ? new WeakRef(el) : null;
      cursorToken = token;
      if (n) for (let x = el; x; x = x.parentElement) if (liveArea(x)) { areaOfMarked.set(n, new WeakRef(x)); break; }
      // The table, when it has rows that expand: Go notes its row count.
      const t = el && tableOf(el);
      return t && t.querySelector('[aria-expanded]') ? t : undefined;
    },
    // hotspot watches n (an element or a text node alone) as the item of a hot
    // spot (on), its entries carrying spot (its backendDOMNodeId), or no
    // longer.
    hotspot: (n, spot, on) => {
      const el = n && (n.nodeType === 1 || n.nodeType === 3 ? n : null);
      if (!on || !el) { hotSpots.delete(spot); return; }
      hotSpots.set(spot, { ref: new WeakRef(el), text: hotText(el) });
    },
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
// first. Calling it again only changes lang. SetVoiceOverLocale, before it,
// has VoiceOver speak another language than English from the start. It needs Chromium, like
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
	a := &announcer{lang: lang, voLocale: b.voiceOverLocale, signal: make(chan struct{}, 1), done: make(chan struct{}),
		nvda: nvdaOf(b), hintsOff: b.voiceOverHintsOff, brailleOut: b.voiceOverBraille, brailleLayout: b.voiceOverBrailleLayout, nvdaBrailleOut: b.nvdaBraille, nvdaBrailleCells: b.nvdaBrailleCells,
		instructionsOff: b.voiceOverInstructionsOff, helpTags: b.voiceOverHelpTags, customActions: b.voiceOverCustomActions, moreContent: b.voiceOverMoreContent, voMuteSounds: b.voiceOverMuteSounds, voDetectLangsOff: b.voiceOverDetectLangsOff, voLoad: b.voiceOverLoad, voText: b.voiceOverText, voControls: b.voiceOverControls,
		voAnnounce: b.voiceOverAnnounce, voWeb: b.voiceOverWeb, voCommands: b.voiceOverCommands, voActivities: b.voiceOverActivities, voNav: b.voiceOverNav, voQuickNav: b.voiceOverQuickNav, voTrackpad: b.voiceOverTrackpad, voCommander: b.voiceOverCommander, gate: newDialogGate(), artifactsDir: b.artifactsDir}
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
	// The page's web notifications and Chrome's permission prompts (see
	// notifications.go).
	if err := installNotifications(b, a); err != nil {
		return fmt.Errorf("session: installing the announcer: %w", err)
	}
	// The browser's downloads and Chrome's download bubble (see
	// downloads.go).
	installDownloads(b, a)
	a.contentLangs = b.contentLangs
	// The page's JavaScript dialogs are held open for NVDA (see jsdialog.go).
	b.context.OnDialog(func(d playwright.Dialog) { holdDialog(a, d) })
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
	speakHint(a) // nothing came after it: VoiceOver's pause passed
	said := a.said
	if said == nil {
		said = []preset.Announcement{}
	}
	a.said = nil
	a.batchFrom, a.focusSpans = 0, nil // what was taken can't be cut off any more
	if a.vo != nil {
		a.vo.reading = nil // nor a Read All in it fast-forwarded (vosection.go)
	}
	a.nvdaChange, a.voChange = nil, nil
	a.voEcho = nil
	if a.nvda != nil {
		a.nvda.sayAllMark, a.nvda.fieldSayAllMark, a.nvda.sayAllChunks = nil, nil, nil
		a.nvda.objSayAllMark = nil
	}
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
	// The magnifier's screen overview zoomed back meanwhile (see magnifier.go).
	overviewEnded(a)
	// A braille message's timeout ended meanwhile (see nvdabraille.go).
	nvdaBrailleMessageEnded(a)
	// NVDA's automatic braille scroll (NVDA+Alt+K) scrolled its display
	// forward meanwhile, once each interval (see nvdabraille.go); not
	// while the page is frozen.
	frozen := dialogOpen(a.gate) || (a.nvda != nil && a.nvda.jsDialog != nil)
	if !frozen {
		nvdaBrailleAutoScroll(a)
	}
	if a.cdp == nil || frozen {
		return // no page, or a frozen one (a JavaScript dialog is open, or closing: see closeJSDialog)
	}
	// NVDA's own window closed without NVDA hearing the focus again: the
	// focus it missed meanwhile is forgotten (see nvdawindow.go).
	background := pageInBackground(a.nvda)
	if !background {
		releaseBackgroundFocus(a.nvda)
	}
	defer a.cdp.Send("Runtime.releaseObjectGroup", map[string]any{"objectGroup": announcerGroup}) //nolint:errcheck // best-effort cleanup
	// The site's VoiceOver activity, as the page navigated (voactivity.go).
	voSyncActivity(a)
	// The page watches the item the VoiceOver cursor is on by then.
	defer voWatchCursor(a)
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
			if v != "" && v[0] == 'l' && src.frame == nil { // the page loaded: NVDA's browse mode starts on it, VoiceOver's cursor moves to it
				pFrom, pTo := voLoadProgress(a, v[1:]) // heard while it loaded, before NVDA's page load
				pageLoad(a, v[1:])
				voPageLoad(a, v[1:]) // after NVDA's, whatever mode NVDA's is left in
				if pFrom >= 0 {
					cutOffVO(a, pFrom, pTo) // the load ends what VoiceOver was saying, whatever voPageLoad did
				}
				continue
			}
			if v != "" && v[0] == 'a' { // the top document scrolled to a fragment's target: NVDA's cursor follows
				if src.frame == nil {
					scrolledToAnchor(a, v[1:])
				}
				continue
			}
			if v != "" && v[0] == 's' { // the focused field's selection changed: NVDA's auto select detection
				pageSelectionChange(a, v == "s1")
				continue
			}
			if v != "" && v[0] == 'n' { // the page called ariaNotify
				ariaNotify(a, v[1:])
				continue
			}
			if v != "" && v[0] == 'V' { // Chrome showed its form validation bubble: VoiceOver's and NVDA's alert (validation.go)
				nvdaValidationMessage(a, v[1:])
				voValidationMessage(a, v[1:])
				continue
			}
			if v != "" && v[0] == 'v' { // range values changed: progress bar updates
				valueChange(a, src, v[1:])
				continue
			}
			if v != "" && v[0] == 'u' { // the item under the VoiceOver cursor changed
				voCursorChange(a, src, v[1:])
				continue
			}
			if v != "" && v[0] == 't' { // the focused field's text changed: VoiceOver's echo of a change no key made
				voScriptEdit(a, v[1:])
				continue
			}
			if v != "" && v[0] == 'M' { // a menu shown or hidden: NVDA's menuStart, menuEnd
				menuChanged(a, src, v[1:], func(fe *preset.FocusedElement) {
					if src.frame != nil {
						prependContext(fe, frameContext(a.cdp, frames, src.frame, contexts))
					}
				})
				continue
			}
			if v != "" && v[0] == 'm' { // focus moved: the active modal dialog may change
				if f, err := decodeLiveFocusMove(v[1:]); err == nil {
					setModal(a, f.Doc, liveModalAfterFocus(a.modals[f.Doc], f))
				}
				continue
			}
			if v != "" && v[0] == 'd' { // alerts and live regions spoke, which leaves focus as it was
				if lb, err := decodeLiveBatch(v[1:]); err == nil {
					lb.Modal = liveModalNow(a.modals[lb.Doc], lb.Dialogs)
					setModal(a, lb.Doc, lb.Modal)
					// With one of NVDA's own windows in front, NVDA's event
					// handler drops the alert events (pageInBackground).
					if !pageInBackground(a.nvda) {
						for _, al := range nvdaLiveAlerts(lb) {
							sayAlertNVDA(a, src, al)
						}
					}
					said, voPoliteness, busy, seen := liveSaid(lb, a.busyRegions[lb.Doc], a.voSeen[lb.Doc], voWebAnnouncements(a), func(root int) bool { return voRegionSilenced(a, lb, root) })
					voLiveLangs(a, lb, said) // the language VoiceOver reads each in (volanguage.go)
					if a.busyRegions == nil {
						a.busyRegions = map[string][]int{}
					}
					if a.voSeen == nil {
						a.voSeen = map[string]map[int]string{}
					}
					if len(seen) > 0 {
						a.voSeen[lb.Doc] = seen
					} else {
						delete(a.voSeen, lb.Doc)
					}
					if len(busy) > 0 {
						a.busyRegions[lb.Doc] = busy
					} else {
						delete(a.busyRegions, lb.Doc)
					}
					// NVDA's items come in nvdaLiveSpoken's order, with its
					// politeness.
					nv, k := nvdaLiveSpoken(lb), 0
					// Given with a change of the focus in place, NVDA's items
					// go before its speech for that (liveBeforeChange).
					stamp := stampOf(a, src)
					beforeChange := liveBeforeChange(a, stamp)
					// Given with the focus expanded or collapsed in place,
					// VoiceOver's first item cuts off its speech for that
					// (liveCutsChangeVO).
					cutsChange := liveCutsChangeVO(a, stamp)
					for i, it := range said {
						politeness := ""
						if it.NVDA && k < len(nv) {
							politeness, k = nv[k].Politeness, k+1
						}
						// Chromium posts kAXLiveRegionChangedNotification with
						// no priority; VoiceOver reads AXARIALive itself, an
						// assertive region cutting off what it was saying
						// (interrupt.go) and a polite one queued, except
						// during a Read All still being said: VoiceOver
						// drops it (voDrop), unless it came with an
						// expanded change, which it cuts off (below).
						if it.VoiceOver && voPoliteness[i] == "assertive" {
							voHighPriority(a)
						} else if it.VoiceOver && voDropsLive(a, voPoliteness[i], cutsChange) {
							voDrop(a, it.Text)
							// Roselli: a polite region dropped during
							// read-all "acts assertive in Braille displays".
							voRecordHistory(a, it.Text)
							it.VoiceOver, it.VoiceOverText, it.VoiceOverLang = false, false, ""
							if !it.NVDA {
								continue
							}
						}
						if it.VoiceOver && cutsChange {
							cutOffVO(a, a.voChange.from, a.voChange.to)
							a.voChange, cutsChange = nil, false
						}
						if it.VoiceOver {
							voRecordNotification(a, it.Text) // for VO-N (vohelp.go)
						}
						// With dynamic content changes off (NVDA+5), NVDA
						// doesn't speak live regions (reportLiveRegion); nor
						// with one of its own windows in front, its live
						// region hook ignoring a window outside the
						// foreground one (pageInBackground), nor brailles
						// them.
						if it.NVDA && a.nvda != nil && (!a.nvda.settings.ReportDynamicContentChanges || pageInBackground(a.nvda)) {
							if it.NVDA, it.NVDACutOff = false, false; !it.VoiceOver {
								continue
							}
						}
						// VoiceOver prefixes an assertive region's speech
						// (an alert, or aria-live="assertive") with its alert
						// earcon (voSoundAlert), an item of its own: NVDA's item
						// stays as it is.
						var earcon []preset.Announcement
						if it.VoiceOver && voPoliteness[i] == "assertive" {
							earcon = []preset.Announcement{{Text: voSoundAlert, VoiceOver: true}}
						}
						// NVDA brailles it too, with its braille display on
						// (nvdabraille.go).
						if it.NVDA {
							nvdaBrailleLive(a, it.Text)
						}
						// During a say all of this batch NVDA speaks it within
						// the say all (see sayAllLiveAt); VoiceOver, not
						// reading the page, at once.
						if pos, ok := sayAllLiveAt(a, politeness == "assertive"); ok && it.NVDA {
							if it.VoiceOver {
								vo := it
								vo.NVDA = false
								a.said = appendSaid(a, append(earcon, vo)...)
							}
							it.VoiceOver = false
							insertLiveSaid(a, pos, it)
							continue
						}
						// Before NVDA's speech for the focus changed with it;
						// VoiceOver's at the end, its speech for the change cut
						// off (liveCutsChangeVO). The mark moves past
						// each item put in (insertSaidWith), so they keep their
						// order.
						if beforeChange && it.NVDA {
							if it.VoiceOver {
								vo := it
								vo.NVDA = false
								a.said = appendLiveSaid(a, append(earcon, vo)...)
							}
							it.VoiceOver = false
							insertLiveSaid(a, a.nvdaChange.pos, it)
							continue
						}
						// NVDA speaks live regions in sleep mode too, as
						// its in-process hook does (appendLiveSaid).
						a.said = appendLiveSaid(a, append(earcon, it)...)
					}
				}
			}
			continue
		case ev.Result.Type == "undefined" || ev.Result.ObjectID == "":
			if len(sources) == 1 {
				return // the only queue is empty
			}
			continue
		case ev.Result.ClassName == "HTMLDocument": // focus was lost: the document has it
			lostID := 0
			if f := voFocused(a); f != nil {
				lostID = f.NodeID // the element that lost focus
			}
			voCursorFocusLost(a) // the cursor's item, if it was focused, as last heard of
			a.nvdaChange, a.voChange, a.voHeardText = nil, nil, nil
			if docHeld(a) {
				continue // NVDA's focus is the editable document already: no change (editabledoc.go)
			}
			var followed struct {
				Result struct {
					Value bool `json:"value"`
				} `json:"result"`
			}
			lineRead := false
			// A new focus queued after it wins, as NVDA's focus events
			// coalesce.
			if src.frame == nil && a.last != nil && callQueue(a, src, "followed", announcerGroup, &followed) == nil && !followed.Result.Value {
				if background {
					holdBackgroundFocus(a) // NVDA doesn't hear the document gain focus (see nvdawindow.go)
				} else if a.voTabOff {
					tabOffNVDA(a) // the address bar, not the document (TakeFocus)
				} else {
					lineRead = focusLostNVDA(a)
				}
				if a.voTabOff { // Tab or Shift+Tab off the page's end hands focus to the browser's UI (TakeFocus): the address bar
					tabOffVO(a)
				} else {
					focusLostVO(a, lostID)
				}
			}
			a.last, a.hint = nil, nil
			if a.nvda != nil {
				a.nvda.autoSel = nil            // terminateAutoSelectDetection
				nvdaBrailleAutoTether(a, false) // the document gains focus: handleGainFocus tethers to focus
				a.nvda.enterFocus = 0
			}
			if a.nvda != nil && a.nvda.noDoc && src.frame == nil {
				// The editable top document is NVDA's focus again (editabledoc.go).
				if fe := noDocFocus(a); fe != nil {
					edit := a.nvda.edit
					holdDoc(a, fe, false)
					if lineRead {
						a.nvda.edit = edit // its line just read: the editor's speech state starts there
					}
				}
			}
			continue
		}
		var only struct {
			Result struct {
				Value bool `json:"value"`
			} `json:"result"`
		}
		nvdaOnly := callQueue(a, src, "onlyNVDA", announcerGroup, &only) == nil && only.Result.Value
		if nvdaOnly {
			var sel struct {
				Result struct {
					Value bool `json:"value"`
				} `json:"result"`
			}
			if callQueue(a, src, "selection", announcerGroup, &sel) == nil && sel.Result.Value {
				if !background { // NVDA's event_selection, from a window outside the foreground application, is dropped (see nvdawindow.go)
					selectionNVDA(a, ev.Result.ObjectID)
				}
				continue
			}
		}
		fe, err := focusedOf(a.cdp, ev.Result.ObjectID)
		if err != nil || fe == nil {
			continue
		}
		if src.frame != nil {
			// Focus inside an iframe: the page around it and the frame are
			// its context too.
			prependContext(fe, frameContext(a.cdp, frames, src.frame, contexts))
		}
		moved := a.last == nil || fe.NodeID == 0 || fe.NodeID != a.last.NodeID
		if moved {
			a.voHeardText = nil // the text VoiceOver heard was another field's, or this one's before it left
			if a.nvda != nil && !background {
				nvdaBrailleAutoTether(a, false) // a focus change tethers braille back to focus (handleGainFocus)
			}
		}
		if vf, vl := preset.VoiceOverFocus(fe), preset.VoiceOverFocus(a.last); !moved && vf != nil && vl != nil && vf.NodeID == vl.NodeID &&
			preset.VoiceOverEditableComboBox(vf) && vf.Expanded != nil && *vf.Expanded && (vl.Expanded == nil || !*vl.Expanded) {
			// An editable combo box newly expanded: the popup it controls,
			// which VoiceOver says after "expanded". Read only now, as it
			// costs a few calls. Inside a web component's shadow root, the
			// inner element's (addComponentFocus).
			if fe.ComponentFocus {
				if obj, err := resolveBackend(a.cdp, fe.NVDAFocus.NodeID, announcerGroup); err == nil && obj != "" {
					fe.NVDAFocus.VoiceOverPopup = controlledPopup(a.cdp, obj)
				}
			} else {
				fe.VoiceOverPopup = controlledPopup(a.cdp, ev.Result.ObjectID)
			}
		}
		if menuHeld(a) && a.voLast != nil && fe.NodeID != 0 && fe.NodeID == a.voLast.NodeID && !freshFocus(a, src) {
			// The page's focus, changed, while NVDA's is on a menu
			// (menustart.go): not NVDA's focus, so NVDA says nothing.
			if !nvdaOnly {
				voChangeHeld(a, fe)
			}
			continue
		}
		if enteredFocus(a, fe) {
			// Back in a tab's browse mode document, the element NVDA last
			// saw focused there: ignored (see tabdoc.go).
			if moved {
				voFollowFocus(a, voNodeID(fe), fe)
				a.nvdaChange, a.voChange = nil, nil
			}
			a.last = fe
			if moved {
				initAutoSelect(a) // _postGainFocus still runs
			}
			continue
		}
		if nvdaOnly && popupMoved(fe, a.last) {
			// NVDA's focus went into, through or out of a popup Chrome draws
			// for the element the page's focus stays on (formpopup.go).
			if background {
				backgroundShadowVO(a, fe) // NVDA hears nothing while its own window is in front (see nvdawindow.go)
			} else {
				popupFocusNVDA(a, fe)
			}
			a.nvdaChange = nil // NVDA's focus moved
			continue
		}
		if nvdaOnly && !moved && nvdaNodeID(fe) != nvdaNodeID(a.last) && (fe.ComponentFocus || a.last.ComponentFocus) {
			// Chromium's focus moved inside a web component's shadow root,
			// the page's focus staying on its host (shadowfocus.go,
			// addComponentFocus): NVDA's focus moves, then VoiceOver's, its
			// cursor following (shadowVO).
			if background {
				backgroundShadowVO(a, fe) // NVDA hears nothing while its own window is in front (see nvdawindow.go)
			} else {
				voPrev := voHeard(a)
				focusNVDA(a, fe)
				shadowVO(a, fe, voPrev)
			}
			a.nvdaChange, a.voChange = nil, nil // NVDA's focus moved, and VoiceOver's
			continue
		}
		if nvdaOnly && !moved && nvdaNodeID(fe) != nvdaNodeID(a.last) {
			// Chromium's focus moved inside the shadow tree of the element the
			// page's focus stays on: NVDA's focus moves, and VoiceOver's
			// (shadowfocus.go).
			if background {
				backgroundShadowVO(a, fe) // NVDA hears nothing while its own window is in front (see nvdawindow.go)
			} else {
				shadowFocusNVDA(a, fe)
			}
			a.nvdaChange, a.voChange = nil, nil // NVDA's focus moved, and VoiceOver's
			continue
		}
		from := len(a.said)
		// A change inside a date, time or media element's shadow tree
		// (a field's value, a control's name), or of the element focus is
		// on inside a web component's shadow root (its expanded or checked
		// state), is VoiceOver's too, its focus being there (shadowfocus.go).
		// So is a script's change that sets no attribute (an input's checked,
		// a range's value, ElementInternals ARIA; propChange), in the light
		// DOM and in a shadow root: Chromium posts its notifications from the
		// accessibility tree whatever changed it. NVDA hears it first, as
		// before (changeNVDA), then VoiceOver its same-element change, as
		// for the same change made by an attribute: sayFocusVO's diff of the
		// element (appendFocus's wording), or shadowVO's of the element
		// inside a component, each against the element as VoiceOver last
		// heard of it (voHeard), so only what Chromium notifies is said
		// (preset's voNotifiedStates) and a focus ancestor's change says
		// nothing.
		var prop struct {
			Result struct {
				Value bool `json:"value"`
			} `json:"result"`
		}
		inRoot := nvdaOnly && !moved && fe.NVDAFocus != nil
		propChange := nvdaOnly && !moved && callQueue(a, src, "propChange", announcerGroup, &prop) == nil && prop.Result.Value
		shadow := inRoot || propChange
		var voPrev *preset.FocusedElement
		if shadow {
			voPrev = voHeard(a)
		}
		switch {
		case background:
			// One of NVDA's own windows is in front: NVDA hears neither the
			// focus moving nor the focus changing, VoiceOver both, as with
			// no window open; the focus by the time the window closes is
			// spoken then (see nvdawindow.go).
			backgroundFocusVO(a, fe, nvdaOnly, moved)
		case nvdaOnly && !moved:
			changeNVDA(a, fe)
		default:
			announceFocus(a, fe)
		}
		if !(inRoot && fe.ComponentFocus) && !propChange {
			from = voEchoAfterChange(a, fe, a.last, from, from, moved) // VoiceOver says an editable combo box's change before its echo of the key
		}
		if !background {
			noteFocusSpeech(a, fe.NodeID, from, moved)
		} else if moved && a.batching {
			cutOffVO(a, a.batchFrom, from) // VoiceOver's speech for the focus left, as noteFocusSpeech cuts it; NVDA has none
		}
		// A new active descendant is a focus event for NVDA, pumped at once
		// (internalWinEventHandler.py): no mark for it.
		stamp := stampOf(a, src)
		if !background {
			noteChangeNVDA(a, stamp, from, moved || descendantMoved(fe, a.last)) // live text given with a change in place goes before NVDA's speech for it
		}
		noteChangeVO(a, stamp, fe, from, moved || descendantMoved(fe, a.last)) // and cuts off VoiceOver's
		if moved {
			voFollowFocus(a, voNodeID(fe), fe) // the VoiceOver cursor follows keyboard focus (Chrome's, inside a date, time or media element)
		}
		a.last = fe
		if shadow {
			shadowFrom := len(a.said)
			if propChange && !inRoot {
				sayFocusVO(a, fe) // a.last is fe now: VoiceOver goes on from a.voLast (changeNVDA)
			} else {
				shadowVO(a, fe, voPrev)
			}
			if (fe.ComponentFocus || propChange) && voPrev != nil {
				// VoiceOver's speech came after NVDA's, from shadowVO for the
				// inner element or from sayFocusVO: live text cuts off its
				// expanded change too.
				noteChangeVOFor(a, stamp, preset.VoiceOverFocus(fe), preset.VoiceOverFocus(voPrev), shadowFrom)
				voEchoAfterChange(a, fe, voPrev, from, shadowFrom, false)
			}
		}
		if moved && !background {
			initAutoSelect(a) // NVDA's auto select detection starts on the new focus
		}
	}
}

// changeNVDA says what NVDA alone says for fe, still focused, changed in a
// way VoiceOver isn't told of here (the page queued it for NVDA alone: a
// description's text, an ancestor's state, a header's sort): NVDA's
// events for it, whatever its mode. VoiceOver goes on from the element it
// last heard of (see appendFocus).
func changeNVDA(a *announcer, fe *preset.FocusedElement) {
	if a.voFor == nil || a.voFor != a.last {
		a.voLast = a.last
	}
	a.voFor = fe
	sayFocusNVDA(a, fe)
}

// selectionNVDA is what NVDA does when the item with object id obj becomes
// selected inside what the focused element controls (its aria-controls
// target, see announcerJS): NVDAObject.event_selection cancels its speech
// and reports the item as focus (reportFocus, speaking it with
// OutputReason.FOCUS), alone, without the ancestors focus would enter. Focus
// stays where it is. VoiceOver isn't told.
func selectionNVDA(a *announcer, obj string) {
	item, err := focusedOf(a.cdp, obj)
	if err != nil || item == nil || item.Ignored || a.nvda == nil || modeOf(a.nvda) == action.NVDAModeSleep {
		return
	}
	alone := *item
	alone.Context, alone.ActiveDescendant = nil, nil
	trackTableCell(a, &alone)
	cutOffNVDA(a, a.batchFrom, len(a.said))
	var said []preset.Announcement
	for _, t := range preset.AnnounceNVDA(localeOf(a), settingsOf(a), &alone, nil) {
		said = append(said, preset.Announcement{Text: t, NVDA: true})
	}
	if len(said) > 0 {
		appendUtterances(a, preset.NVDAUtterances(settingsOf(a), &alone, nil), said...)
	}
	a.nvda.cell = preset.NVDATableCellAfter(settingsOf(a), &alone, nil)
}

// focusLostNVDA is what NVDA does when the top document's focus is lost (its
// focused element removed, hidden or blurred): Chromium makes the document
// the focus (BrowserAccessibilityManager::GetFocusFromThisOrDescendantFrame:
// "if nothing is focused, then the top document has the focus"), and NVDA
// gets gainFocus on its browse mode document's root. browseMode's
// event_gainFocus passes it on in focus mode (passThrough), where the
// document speaks itself as focus: its name (the title) and "document"
// (OutputReason.FOCUS drops the focused and read-only states), then its
// text as getObjectSpeech reads it (sayDocText: "selected …", or its first
// line, "blank" when empty; the editable top document's line at its caret,
// richFocusLine), cutting off the focus speech of the elements focus left
// in the batch. NVDA stays in focus mode, with no sound. In browse mode it
// returns silently (the root of a browse mode document not passing keys
// through reports no text either), the cursor staying where it was; asleep
// NVDA says nothing. Either way, awake, the
// focus event forgets the control Alt+ArrowDown expanded
// (currentExpandedControl, see collapseOrExpand). VoiceOver's side is
// focusLostVO. It reports whether it read the editable top document's
// line, which starts the editor's speech state.
func focusLostNVDA(a *announcer) bool {
	if a.nvda == nil || modeOf(a.nvda) == action.NVDAModeSleep {
		return false
	}
	a.nvda.expandedControl = 0
	if modeOf(a.nvda) != action.NVDAModeFocus {
		return false
	}
	var title string
	if err := evalValue(a, `document.title`, &title); err != nil {
		return false
	}
	from := len(a.said)
	items := []string{strings.TrimSpace(title), nvdalocale.T(localeOf(a), "", "document")}
	var doc *preset.FocusedElement
	if a.nvda.noDoc {
		// The editable top document: "editable" too, and its line read
		// as a rich text editor's (editabledoc.go).
		if doc = noDocFocus(a); doc != nil {
			items = preset.AnnounceNVDA(localeOf(a), settingsOf(a), doc, nil)
		}
	}
	sayNVDA(a, items...)
	if doc != nil {
		richFocusLine(a, doc)
	} else if !a.nvda.noDoc {
		sayDocText(a, nil)
	}
	if !a.batching || len(a.said) == from {
		return doc != nil
	}
	cutExpiredFocusNVDA(a, nil) // every element focus left, the document before too
	a.focusSpans = append(a.focusSpans, focusSpan{from: from, to: len(a.said), node: -1})
	return doc != nil
}

// setModal records doc's active modal dialog (0 for none).
func setModal(a *announcer, doc string, modal int) {
	if modal == 0 {
		delete(a.modals, doc)
		return
	}
	if a.modals == nil {
		a.modals = map[string]int{}
	}
	a.modals[doc] = modal
}

// sayAlertNVDA is what NVDA says for an alert the page inserted or revealed
// (IAccessible's event_alert): the alert as an object, as on focus (its
// name, "alert", and its text as its description: NVDA's Dialog behaviour,
// which Chrome's alerts keep), then each of its parts (nvdaAlertParts) it
// reads after: with that description, the focusable ones alone; without,
// headings, lists, list items and a paragraph's text too. Each is its own
// utterance. The alert and its parts are read from the accessibility tree
// by their ids in src's document, while they are there. Between the alert
// and its parts NVDA's braille display shows the alert's name and role as a
// message (nvdaBrailleAlert).
func sayAlertNVDA(a *announcer, src queueSource, al nvdaAlert) {
	// asObject is what NVDA says speaking fe as an object on focus, alone:
	// without the ancestors focus would enter.
	asObject := func(fe *preset.FocusedElement) []string {
		alone := *fe
		alone.Context, alone.ActiveDescendant = nil, nil
		return preset.AnnounceNVDA(localeOf(a), settingsOf(a), &alone, nil)
	}
	obj := liveNodeObject(a, src, al.id)
	if obj == "" {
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
	nvdaBrailleAlert(a, alert) // its name and role alone, not the description filled in
	for _, p := range al.parts {
		if described && p.kind != 'f' {
			continue
		}
		if p.kind == 't' {
			sayNVDA(a, p.text)
			continue
		}
		obj := liveNodeObject(a, src, p.id)
		if obj == "" {
			return
		}
		if fe, err := focusedOf(a.cdp, obj); err == nil && fe != nil {
			sayNVDA(a, asObject(fe)...)
		}
	}
}

// attachAnnouncer points a at page p, the new active tab: its own queue from
// now on, the page side installed in its current document if missing, and
// its focused element queued, so a screen reader's "where am I" after the
// switch is heard. NVDA's browse mode document of the tab left is kept, and
// that of a tab NVDA has been in comes back (see tabdoc.go); with nothing
// focused in it, VoiceOver speaks its web area (voTabEntered, pageload.go).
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
		_, _ = f.Evaluate(notificationsJS) // see notifications.go
	}
	if _, err := p.Evaluate(`() => window.__aclioAnnouncer.now()`); err != nil {
		cdp.Detach() //nolint:errcheck
		return fmt.Errorf("session: attaching the announcer: %w", err)
	}
	switched := a.page != nil && a.page != p
	entered, back := false, false
	var doc tabDoc
	var was action.NVDAMode
	if st := a.nvda; st != nil && a.page != nil && a.page != p {
		// Each tab is its own document, with its own native selection mode:
		// the tab left keeps its, the tab entered gets its back (off in one
		// never entered, until its first focus below). Its mode, cursor,
		// selection and last focus likewise (see tabdoc.go).
		if st.tabNative == nil {
			st.tabNative = map[playwright.Page]bool{}
		}
		st.tabNative[a.page] = st.native
		st.native = st.tabNative[p]
		was = docMode(st)
		if st.noDoc {
			was = st.noDocWas // the mode NVDA last reported (editabledoc.go)
		}
		leaveTabDoc(a, st)
		leaveNoDoc(a, st)
		for q := range st.tabNative {
			if q.IsClosed() {
				delete(st.tabNative, q)
				delete(st.focusedDocs, q)
				delete(st.sleepLoads, q)
			}
		}
		for q := range st.tabDocs {
			if q.IsClosed() {
				delete(st.tabDocs, q)
			}
		}
		doc, back = takeTabDoc(st, p)
		entered = true
	}
	if a.page != p {
		a.pageSince = time.Now()
	}
	a.page, a.cdp, a.last = p, cdp, nil
	a.hint = nil
	if a.gate != nil {
		a.cdp = gatedCDP{CDPSession: cdp, gate: a.gate}
		setDialogPage(a.gate, p)
		registerFileChooser(a, p) // its file choosers are Windows' Open dialog (filechooser.go)
	}
	if st := a.nvda; st != nil {
		st.enterFocus = 0
	}
	loadedAsleep := false
	if st := a.nvda; entered {
		switch modeOf(st) {
		case action.NVDAModeFocus, action.NVDAModeBrowse, action.NVDAModeNativeSelection:
			// A document that loaded while NVDA was asleep has no tree
			// interceptor: this first awake focus creates it, a page load's
			// (docLoaded below), not a return to the document as it was left.
			loadedAsleep = st.sleepLoads[p]
			if loadedAsleep {
				back = false
			}
			docFirstFocus(a, st) // a tab NVDA hasn't been in yet
		case action.NVDAModeInputHelp:
			// Input help catches keys alone: in the mode under it, with
			// the same sleep-load handling.
			loadedAsleep = st.sleepLoads[p]
			inInputHelpMode(st, func() { docFirstFocus(a, st) })
			if loadedAsleep {
				back = false
			}
		}
	}
	if a.nvda != nil {
		if back {
			enterTabDoc(a, a.nvda, doc, was) // a tab NVDA has been in: its document as it was left
		} else {
			resetCursor(a.nvda) // another document: NVDA's reading cursor starts at its top
		}
		if loadedAsleep {
			if !inInputHelpMode(a.nvda, func() { docLoaded(a, a.nvda, false) }) {
				docLoaded(a, a.nvda, false)
			}
		}
	}
	voSyncActivity(a)   // the tab's site's activity (voactivity.go)
	voFollowHotSpots(a) // this tab's marks follow the set in force, changed while it wasn't active
	if a.vo != nil {
		// And VoiceOver's cursor in this tab starts over (it follows focus
		// there); its menus, Find field, label field and scrolling close with the document.
		delete(a.vo.cursors, p)
		a.vo.menu, a.vo.findOpen, a.vo.labelOpen, a.vo.scrolling = nil, false, false, false
	}
	if switched {
		// The tab's web contents gains window focus: with nothing focused
		// in it, VoiceOver speaks its web area (pageload.go).
		voTabEntered(a)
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
