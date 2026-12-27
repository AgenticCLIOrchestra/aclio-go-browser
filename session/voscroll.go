package session

import (
	"fmt"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
)

// VoiceOver's scrolling: VO-Shift-S ("Interact with scroll bars", Apple's
// interaction commands, cpvokys07), the three-finger flicks and the
// three-finger tap of Trackpad Commander (vo27992).
//
// Apple's procedure (https://support.apple.com/guide/voiceover/vo2702/mac):
// "Press VO-Shift-Down Arrow to interact with a scroll area. Press VO-Shift-S
// to begin scrolling. Other VoiceOver commands are unavailable while you
// scroll." The arrow keys then scroll up, down or sideways, Page Up / Page
// Down a page vertically, Shift-Page Up / Shift-Page Down a page
// horizontally; "a sound effect means you can't scroll any farther"
// (voSoundBoundary); Escape or Fn-Tab stops. Chromium gives VoiceOver no scroll bars for
// a web page's native scrolling (accessibilityScrollBar: finds only a
// scroll bar node that controls this one, which Blink doesn't create), so
// what VO-Shift-S scrolls there is this project's mapping, not something
// Chromium exposes: the document, or the nearest scrollable ancestor of the
// cursor's item when it is in one (low confidence).
// While scroll mode is on, every key goes to VoiceOver and reaches neither
// NVDA nor the page, as the rotor's keys. Apple prints no words for it: the
// phrase said on entering (voWords["scrollOn"]) is low confidence, and an
// arrow key's step (voScrollLine) is Chrome's own arrow-key step.
//
// A three-finger flick up or down scrolls the page one page up or down, left
// or right one page sideways, as "Scroll gesture moves content instead of
// scroll bar" (VoiceOver Utility › Commands › Trackpad Options) is by
// default: off, the gesture moving the scroll bar, so a flick down scrolls
// down. Turned on (SetVoiceOverTrackpadScrollContent), the content follows
// the finger and each flick scrolls the opposite way (voFlickDirection,
// votrackpadoptions.go). A three-finger tap says the page's scroll page ("Page 4 of 15 and
// Horizontal page 1 of 2", Apple's example; medium confidence).
//
// NVDA hears none of it: only what the page does when it scrolls, as any
// page change.

// voScrollLine is how far an arrow key scrolls in scroll mode, in CSS
// pixels: Chrome's own arrow-key step (kScrollbarPixelsPerLineStep).
const voScrollLine = 40

// voScrollJS scrolls the scroller of its element (the nearest scrollable
// ancestor, or the document when there is none, or when the element is
// null) by dx and dy: lines (voScrollLine pixels) or, with page, the
// scroller's width and height. It reports whether the scroller moved.
const voScrollJS = `(el, dx, dy, page, line) => {
	const doc0 = el ? el.ownerDocument : document;
	const doc = doc0.scrollingElement || doc0.documentElement;
	const scrolls = v => v === 'auto' || v === 'scroll' || v === 'overlay';
	let sc = doc;
	for (let e = el && el.nodeType !== 1 ? el.parentElement : el; e && e !== doc && e !== doc0.body; e = e.parentElement) {
		const s = getComputedStyle(e);
		if ((scrolls(s.overflowY) && e.scrollHeight > e.clientHeight) || (scrolls(s.overflowX) && e.scrollWidth > e.clientWidth)) {
			sc = e;
			break;
		}
	}
	const win = doc0.defaultView;
	const w = sc === doc ? (doc.clientWidth || win.innerWidth) : sc.clientWidth;
	const h = sc === doc ? (doc.clientHeight || win.innerHeight) : sc.clientHeight;
	const left = dx * (page ? w : line), top = dy * (page ? h : line);
	const x0 = sc.scrollLeft, y0 = sc.scrollTop;
	const opts = {left, top, behavior: 'instant'};
	if (sc === doc) win.scrollBy(opts); else sc.scrollBy(opts);
	return {moved: sc.scrollLeft !== x0 || sc.scrollTop !== y0, doc: sc === doc};
}`

// voScrollPageJS is the document's scroll page: Apple's "Page N of M", N =
// floor(scrollTop / clientHeight) + 1 and M = ceil(scrollHeight /
// clientHeight), with N = M once scrolled to the end (scrollTop stops at
// scrollHeight - clientHeight), and the same horizontally when the document scrolls
// sideways.
const voScrollPageJS = `(() => {
	const d = document.scrollingElement || document.documentElement;
	const h = d.clientHeight || innerHeight, w = d.clientWidth || innerWidth;
	const m = Math.max(1, Math.ceil(d.scrollHeight / h)), y = Math.max(1, Math.ceil(d.scrollWidth / w));
	const endV = d.scrollTop + h >= d.scrollHeight - 1, endH = d.scrollLeft + w >= d.scrollWidth - 1;
	return {
		n: endV ? m : Math.min(m, Math.floor(d.scrollTop / h) + 1), m,
		across: d.scrollWidth > w,
		x: endH ? y : Math.min(y, Math.floor(d.scrollLeft / w) + 1), y,
	};
})()`

// voScrollResult is what voScrollJS reports.
type voScrollResult struct {
	Moved bool `json:"moved"`
	Doc   bool `json:"doc"`
}

// voScrollBy scrolls by dx, dy (lines, or pages with page): the document
// with fromItem false, else the scroller of the VoiceOver cursor's item (the
// document when it is in none).
func voScrollBy(a *announcer, dx, dy int, page, fromItem bool) (voScrollResult, error) {
	var out voScrollResult
	args := fmt.Sprintf("%d, %d, %t, %d", dx, dy, page, voScrollLine)
	if fromItem {
		if t, n, err := voCursorItem(a); err == nil && n >= 0 && t.nodes[n].backend != 0 {
			if id, err := resolveBackend(a.cdp, t.nodes[n].backend, reportGroup); err == nil && id != "" {
				err := callOn(a, id, "function() { return ("+voScrollJS+")(this, "+args+"); }", &out)
				return out, err
			}
		}
	}
	err := evalValue(a, "("+voScrollJS+")(null, "+args+")", &out)
	return out, err
}

// voStartScroll is VO-Shift-S: scroll mode on.
func voStartScroll(a *announcer) (bool, *string, error) {
	a.vo.scrolling = true
	sayVOOwn(a, voWords["scrollOn"])
	msg := "VoiceOver started interacting with the scroll bars (of the scroll area the VoiceOver cursor is in, else the page): ArrowUp / ArrowDown / ArrowLeft / ArrowRight scroll, PageUp / PageDown a page vertically, Shift+PageUp / Shift+PageDown a page horizontally, " + voSoundPhrase(a, "the boundary sound meaning it can't scroll any farther", "a result saying it can't scroll any farther") + "; Escape or Fn+Tab stops. Other VoiceOver commands are unavailable while it scrolls, and keys reach neither NVDA nor the page."
	return true, &msg, nil
}

// voScrollKey is key k (raw as written; chord two arrows, if any) while
// scroll mode is on: the arrows and Page keys scroll, Escape or Fn-Tab stop,
// any other key does nothing. None reaches NVDA or the page.
func voScrollKey(a *announcer, k key, chord string) (bool, *string, error) {
	handled := func(msg string) (bool, *string, error) { return true, &msg, nil }
	if chord == "" && voMultiStopKey(k) {
		a.vo.scrolling = false
		return handled("VoiceOver stopped scrolling: keys do what they do again. The key reached neither NVDA nor the page.")
	}
	k = voFnArrow(k) // Fn-Up Arrow is Page Up, and so on
	mods := k.ctrl || k.alt || k.meta || k.cmd || k.nvda || k.vo || k.fn
	dx, dy, page := 0, 0, false
	switch {
	case chord != "" || mods:
	case !k.shift && k.base == "ArrowUp":
		dy = -1
	case !k.shift && k.base == "ArrowDown":
		dy = 1
	case !k.shift && k.base == "ArrowLeft":
		dx = -1
	case !k.shift && k.base == "ArrowRight":
		dx = 1
	case k.base == "PageUp" || k.base == "PageDown":
		page = true
		d := 1
		if k.base == "PageUp" {
			d = -1
		}
		if k.shift {
			dx = d
		} else {
			dy = d
		}
	}
	if dx == 0 && dy == 0 {
		return handled("VoiceOver is scrolling: other VoiceOver commands are unavailable, so the key did nothing, and it reached neither NVDA nor the page (Escape or Fn+Tab stops scrolling).")
	}
	r, err := voScrollBy(a, dx, dy, page, true)
	if err != nil {
		return true, nil, err
	}
	return handled(voScrolled(a, r, dx, dy, page))
}

// voScrolled is what a scroll by dx, dy (pages with page) reports, with the
// boundary sound played when it couldn't move.
func voScrolled(a *announcer, r voScrollResult, dx, dy int, page bool) string {
	what := "the page"
	if !r.Doc {
		what = "the scroll area"
	}
	dir := map[[2]int]string{{0, -1}: "up", {0, 1}: "down", {-1, 0}: "left", {1, 0}: "right"}[[2]int{dx, dy}]
	unit := "a line"
	if page {
		unit = "a page"
	}
	if !r.Moved {
		sayVO(a, voSoundBoundary)
		return fmt.Sprintf("VoiceOver can't scroll %s any farther %s: %s. Nothing reached NVDA or the page.", what, dir, voSoundPhrase(a, "it played the boundary sound", "it made no sound"))
	}
	return fmt.Sprintf("VoiceOver scrolled %s %s %s, saying nothing. Nothing reached NVDA or the page (it hears only what the page does when it scrolls).", what, dir, unit)
}

// voFlickScroll is a three-finger flick g: the page scrolled one page
// (its viewport's height or width) the way the scroll bar moves, as
// "Scroll gesture moves content instead of scroll bar" is off by default;
// the way the content moves, the opposite, with it on.
func voFlickScroll(a *announcer, g action.VOGestureName) (*string, error) {
	dx, dy := voFlickDirection(g, voTrackpadOf(a).scrollContent)
	r, err := voScrollBy(a, dx, dy, true, false)
	if err != nil {
		return nil, err
	}
	s := voScrolled(a, r, dx, dy, true)
	return &s, nil
}

// voSayScrollPage is the three-finger tap: the page's scroll page, "Page N
// of M", with "and Horizontal page X of Y" when it scrolls sideways.
func voSayScrollPage(a *announcer) (*string, error) {
	var p struct {
		N      int  `json:"n"`
		M      int  `json:"m"`
		Across bool `json:"across"`
		X      int  `json:"x"`
		Y      int  `json:"y"`
	}
	if err := evalValue(a, voScrollPageJS, &p); err != nil {
		return nil, err
	}
	said := fmt.Sprintf(voWords["scrollPage"], p.N, p.M)
	if p.Across {
		said = fmt.Sprintf(voWords["scrollPageAcross"], said, p.X, p.Y)
	}
	sayVOOwn(a, said)
	s := "VoiceOver said which page of the page's scroll height is in view (and of its width, when it scrolls sideways). Nothing reached NVDA or the page."
	return &s, nil
}
