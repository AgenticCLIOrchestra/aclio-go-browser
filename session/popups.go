package session

import (
	"fmt"
	"runtime"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/mxschmitt/playwright-go"
)

// Tabs the page opens itself: a target=_blank link activated (Enter or Space,
// NVDA's browse mode included, or a click), window.open() or a form with
// target=_blank. Chrome brings such a tab to the front, as Blink's
// NavigationPolicyForCreateWindow (navigation_policy.cc) has it: with no
// modifier the user's policy is "current tab", so the page's own wins, a new
// foreground tab (kNavigationPolicyNewForegroundTab), or a popup
// (kNavigationPolicyNewPopup) when the window features ask for one; both are
// in front. Only the new-tab modifier (Control on Windows and Linux, Command
// (Meta) on a Mac) without Shift or Alt on Enter, or a middle click, gives a
// background tab; Shift gives a new window and Control+Shift a foreground tab,
// both in front, and Control+Alt is the split view. Of the keys only Return
// counts (NavigationPolicyFromCurrentEvent). No action here clicks with the
// middle button, so the modifiers of a press decide (popupInBackground):
// Control+Enter, Shift+Enter and Control+Shift+Enter in NVDA's browse mode
// are its passThrough keys, which reach the page with their modifiers.
//
// The tab brought to the front becomes the active one (setActive), as a
// tabSwitch makes it: NVDA's focus and browse mode move into the new
// document, and NVDA speaks its page load (browseMode's first
// event_treeInterceptor_gainFocus: the title and say all, "<title>
// document", or focus mode on a focused field; see pageload.go), each tab
// keeping its own NVDA cursor, mode and native selection mode (tabdoc.go).
// When the page closes it again (window.close()), the tab that opened it is
// active again, its focus spoken as after tabClose.
//
// VoiceOver shares the active tab and enters it as a tabSwitch does: its feed
// for the action in the opener first, then what it says on entering a tab
// (voTabEntered).
//
// Only a tab opened during an action of Perform's is brought forward: one a
// page opens as it loads by itself (Navigate) has no user activation, which
// Chrome's popup blocker asks for, and stays where it is.

// popupWatch records the tabs opened while an action runs.
type popupWatch struct {
	mu sync.Mutex
	// opened are the tabs Playwright reported since the action began, in order.
	opened []playwright.Page
	// own are the tabs the session opened itself (tabOpen, Control+T, the
	// context menu's "Open link in new tab"), not the page.
	own map[playwright.Page]bool
	// openers are, by tab the page opened and that became active, the tab
	// that was active as it opened: window.close() goes back to it.
	openers map[playwright.Page]playwright.Page
	// before are the tabs, in order, as the action began: the place a tab the
	// page closes leaves, for the neighbour that takes over.
	before []playwright.Page
}

// watchPopups starts recording b's new tabs.
func watchPopups(b *Browser) {
	w := &popupWatch{own: map[playwright.Page]bool{}, openers: map[playwright.Page]playwright.Page{}}
	b.popups = w
	b.context.OnPage(func(p playwright.Page) {
		w.mu.Lock()
		defer w.mu.Unlock()
		w.opened = append(w.opened, p)
	})
}

// ownTab marks p as a tab the session opened itself, not the page.
func ownTab(b *Browser, p playwright.Page) {
	if w := b.popups; w != nil {
		w.mu.Lock()
		w.own[p] = true
		w.mu.Unlock()
	}
}

// startPopupWatch forgets the tabs opened before the action about to run.
func startPopupWatch(b *Browser) {
	if w := b.popups; w != nil {
		w.mu.Lock()
		w.opened = nil
		w.before = b.context.Pages()
		for p := range w.own {
			if p.IsClosed() {
				delete(w.own, p)
			}
		}
		w.mu.Unlock()
	}
}

// takePopups are the tabs opener, active as the action began, opened during
// it, still open, and forgets them. A tab Chrome opens from a link with
// modifiers has no opener (Playwright's Page.Opener is nil): it counts too,
// unless another tab opened it.
func takePopups(b *Browser, opener playwright.Page) []playwright.Page {
	w := b.popups
	if w == nil {
		return nil
	}
	w.mu.Lock()
	opened := w.opened
	w.opened = nil
	own := map[playwright.Page]bool{}
	for p := range w.own {
		own[p] = true
	}
	w.mu.Unlock()
	var pages []playwright.Page
	for _, p := range opened {
		if own[p] || p.IsClosed() || p == opener {
			continue
		}
		if o, _ := p.Opener(); o != nil && o != opener {
			continue
		}
		pages = append(pages, p)
	}
	return pages
}

// popupInBackground reports whether the input of act opens the page's new
// tab in the background (Blink's NavigationPolicyFromCurrentEvent): Enter
// (the only key it looks at) with the new-tab modifier, Control on Windows
// and Linux, Command (Meta) on a Mac, and neither Shift (a new window) nor Alt
// (the split view). NVDA's and VoiceOver's own keys reach the page with no
// modifier: an activation (Enter in browse mode, VO+Space) is the element's
// default action.
func popupInBackground(act action.Action) bool {
	return popupInBackgroundOn(act, runtime.GOOS)
}

// popupInBackgroundOn is popupInBackground on the host goos.
func popupInBackgroundOn(act action.Action, goos string) bool {
	d, ok := act.Data.(action.Press)
	if !ok {
		return false
	}
	k := parseKey(d.Key)
	if k.nvda || k.vo || k.shift || k.alt || (k.base != "Enter" && k.base != "NumpadEnter") {
		return false
	}
	if goos == "darwin" {
		return (k.meta || k.cmd) && !k.ctrl
	}
	return k.ctrl && !k.meta && !k.cmd
}

// popupOpenTimeout bounds the wait for a new tab's first document to load
// before it is brought to the front.
const popupOpenTimeout = 30 * time.Second

// pageTabsChanged brings to the front the tabs the action opened in the page
// that was active as it began, opener, or goes back to the tab that opened
// the active one when the page closed it, and reports what happened (nil for
// neither). What the action set off in opener is spoken first.
func pageTabsChanged(b *Browser, act action.Action, opener playwright.Page) *string {
	if b.popups == nil || b.active == nil {
		return nil
	}
	if b.active.IsClosed() {
		return popupClosed(b)
	}
	if b.active != opener {
		return nil // a tab action already chose the active tab
	}
	pages := takePopups(b, opener)
	if len(pages) == 0 {
		return nil
	}
	var said []string
	if popupInBackground(act) {
		// Chrome opens it behind: the page keeps the front.
		_ = opener.BringToFront()
		for _, p := range pages {
			b.popups.mu.Lock()
			b.popups.openers[p] = opener
			b.popups.mu.Unlock()
			n, m := tabIndex(b, p)
			said = append(said, fmt.Sprintf("The page opened %s in a new background tab, tab %d of %d; the active tab stays the one it was (tabSwitch goes to the new tab).", pageName(p), n, m))
		}
		msg := strings.Join(said, " ")
		return &msg
	}
	processAnnouncements(b.announcer) // the opener's speech for the action, first
	for _, p := range pages {
		_ = p.WaitForLoadState(playwright.PageWaitForLoadStateOptions{State: playwright.LoadStateLoad, Timeout: playwright.Float(float64(popupOpenTimeout.Milliseconds()))})
		if p.IsClosed() {
			continue
		}
		if err := p.BringToFront(); err != nil {
			continue
		}
		from := b.active
		b.popups.mu.Lock()
		b.popups.openers[p] = from
		b.popups.mu.Unlock()
		activateTab(b, p)
		n, m := tabIndex(b, p)
		said = append(said, fmt.Sprintf("The page opened %s in a new tab, tab %d of %d, which Chrome brought to the front: it is now the active tab, and the actions that follow act on it.", pageName(p), n, m))
	}
	if len(said) == 0 {
		return nil
	}
	msg := strings.Join(said, " ")
	return &msg
}

// popupClosed makes the tab that opened b's active tab, which the page has
// just closed (window.close()), the active one again; with that one gone
// too, or none recorded, the closed tab's neighbour as closeTab picks it: the
// next tab, else the previous one. NVDA speaks its focus as after tabClose.
func popupClosed(b *Browser) *string {
	closed := b.active
	w := b.popups
	w.mu.Lock()
	back := w.openers[closed]
	at := slices.Index(w.before, closed)
	delete(w.openers, closed)
	for p := range w.openers {
		if p.IsClosed() {
			delete(w.openers, p)
		}
	}
	w.mu.Unlock()
	pages := b.context.Pages()
	if len(pages) == 0 {
		msg := "The page closed its tab, the last one open."
		return &msg
	}
	if back == nil || back.IsClosed() || !slices.Contains(pages, back) {
		back = pages[len(pages)-1]
		if at >= 0 {
			back = pages[min(at, len(pages)-1)]
		}
	}
	if err := back.BringToFront(); err != nil {
		return nil
	}
	activateTab(b, back)
	n, m := tabIndex(b, back)
	msg := fmt.Sprintf("The page closed its tab (window.close()); tab %d of %d, %s, is the active tab again.", n, m, pageName(back))
	return &msg
}

// pageClosedItself reports whether b's active tab closed during the action
// (the page's window.close()), for err, the action's failure, waiting a
// moment for Playwright's close event when err says the page closed: an
// action that failed only because its tab went away has succeeded.
func pageClosedItself(b *Browser, err error) bool {
	if b.popups == nil || b.active == nil {
		return false
	}
	if !b.active.IsClosed() && !strings.Contains(err.Error(), "closed") {
		return false
	}
	for deadline := time.Now().Add(time.Second); !b.active.IsClosed(); time.Sleep(20 * time.Millisecond) {
		if time.Now().After(deadline) {
			return false
		}
	}
	return true
}

// activateTab makes p the active tab, as a tab switch does, each screen
// reader speaking what it says on entering it.
func activateTab(b *Browser, p playwright.Page) {
	setActive(b, p)
	if a := b.announcer; a != nil {
		settle(b, ActionDelay)
		processAnnouncements(a)
	}
}

// tabIndex is p's number among b's tabs (1-based) and how many there are.
func tabIndex(b *Browser, p playwright.Page) (int, int) {
	pages := b.context.Pages()
	return slices.Index(pages, p) + 1, len(pages)
}
