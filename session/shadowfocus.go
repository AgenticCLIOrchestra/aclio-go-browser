package session

import (
	"slices"

	"github.com/mxschmitt/playwright-go"

	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// NVDA's focus inside a user agent shadow tree. Tab into a date or time
// input and Chromium focuses its Month (Hours) spin button; Tab past a
// <video controls> and it focuses the play button. The page's focus
// (document.activeElement), which the session follows, stays the input or
// the media element, but Chromium's accessibility focus, the object it
// fires its focus events for, is the inner one, so NVDA has that as its
// focus: it speaks the date editor as a focus ancestor entered, then the
// spin button, and switches to focus mode for it (browseMode's
// ALWAYS_SWITCH_TO_PASS_THROUGH_ROLES). Moving between the fields (Tab,
// ArrowLeft / ArrowRight, a typed digit completing one) is a focus change
// to NVDA, a field's new value (ArrowUp / ArrowDown) a value change of its
// focus, and a control's new name (play becoming pause) a name change. No
// DOM event shows these (a media control's keys don't even reach the
// page): the session reads Chromium's accessibility focus again after each
// key it passes to the page (shadowKeyNVDA), and the page queues the
// element for NVDA alone on each keyup and media event (announcerJS: a
// value or name changed by a script, the mouse). VoiceOver keeps the input
// or media element as its focus.

// shadowHostRoles are the internal roles of the elements whose user agent
// shadow tree Chromium's focus goes into: date and time inputs, and media
// elements with controls.
var shadowHostRoles = map[string]bool{"Date": true, "DateTime": true, "InputTime": true, "Video": true, "Audio": true}

// addShadowFocus sets fe.NVDAFocus to the object Chromium's accessibility
// focus (CDP's focused property) is on inside fe's user agent shadow tree,
// when fe is a date, time or media element with its focus there (not on fe
// itself). Its context is fe's, fe itself, then its ancestors inside fe.
func addShadowFocus(s playwright.CDPSession, fe *preset.FocusedElement) {
	if fe == nil || fe.Ignored || fe.NodeID == 0 || !shadowHostRoles[fe.ChromeRole] {
		return
	}
	var tree struct {
		Nodes []cdpAXNode `json:"nodes"`
	}
	if cdpSend(s, "Accessibility.queryAXTree", map[string]any{"backendNodeId": fe.NodeID}, &tree) != nil {
		return
	}
	focus := 0
	for _, n := range tree.Nodes {
		if n.BackendNodeID != 0 && n.BackendNodeID != fe.NodeID && !n.Ignored && axBool(n, "focused") {
			focus = n.BackendNodeID
		}
	}
	if focus == 0 {
		return
	}
	obj, err := resolveBackend(s, focus, "")
	if err != nil || obj == "" {
		return
	}
	in, err := focusedOf(s, obj)
	if err != nil || in == nil || in.Ignored {
		return
	}
	// Its value is Chromium's (GetTextForRangeValue: the tree's valuetext,
	// else its number): a date field's aria-valuetext attribute ("01"),
	// which Blink sets on the element, isn't in the tree (its valuetext is
	// empty), so it isn't what NVDA reads ("1").
	delete(in.Aria, "aria-valuetext")
	host := preset.ContextItem{
		Role: derefString(fe.Role), ChromeRole: fe.ChromeRole, Name: derefString(fe.Name), Description: derefString(fe.Description),
		State: fe.AXState, DescriptionFromAria: fe.DescriptionFromAria,
	}
	// Its ancestors outside fe are fe's (axContext leaves out fe, an internal
	// role); those after them are inside fe.
	inside := []preset.ContextItem{}
	if len(in.Context) > len(fe.Context) {
		inside = in.Context[len(fe.Context):]
	}
	in.Context = append(append(slices.Clone(fe.Context), host), inside...)
	fe.NVDAFocus = in
}

// prependContext puts ctx (the page and frames around an iframe's document)
// before fe's context, and its NVDAFocus's.
func prependContext(fe *preset.FocusedElement, ctx []preset.ContextItem) {
	fe.Context = append(slices.Clone(ctx), fe.Context...)
	if in := fe.NVDAFocus; in != nil {
		in.Context = append(slices.Clone(ctx), in.Context...)
	}
}

// nvdaNodeID is the node NVDA's focus is on for fe: its NVDAFocus's, else
// its own; 0 for none.
func nvdaNodeID(fe *preset.FocusedElement) int {
	switch {
	case fe == nil:
		return 0
	case fe.NVDAFocus != nil:
		return fe.NVDAFocus.NodeID
	}
	return fe.NodeID
}

// shadowFocusNVDA is NVDA's focus moving inside the shadow tree of the
// element the page's focus stays on (fe, a.last before): the field it left
// first says the value it got on its way out, a digit typed completing it
// (Chromium's value change, queued before its focus change), then NVDA's
// focus moves to the new object (focusNVDA, with its mode switching), for
// NVDA alone.
func shadowFocusNVDA(a *announcer, fe *preset.FocusedElement) {
	if was := a.last; was != nil && was.NVDAFocus != nil && was.NVDAFocus.NodeID != 0 {
		if obj, err := resolveBackend(a.cdp, was.NVDAFocus.NodeID, announcerGroup); err == nil && obj != "" {
			if left, err := focusedOf(a.cdp, obj); err == nil && left != nil && !left.Ignored {
				left.Context = was.NVDAFocus.Context
				now := *was
				now.NVDAFocus = left
				changeNVDA(a, &now)
				a.last = &now
			}
		}
	}
	focusNVDA(a, fe)
}

// shadowKeyNVDA is what NVDA hears once a key has reached the page with a
// date, time or media element focused (a.last): Chromium's focus inside it
// read again, a move there spoken as NVDA's focus moving
// (shadowFocusNVDA), a new value or name of the same object as its change
// (changeNVDA), for NVDA alone. What the page queued meanwhile is handled
// first.
func shadowKeyNVDA(a *announcer) {
	processAnnouncements(a)
	a.mu.Lock()
	defer a.mu.Unlock()
	fe := a.last
	if fe == nil || fe.NodeID == 0 || !shadowHostRoles[fe.ChromeRole] || a.cdp == nil || a.nvda == nil || menuHeld(a) || docHeld(a) {
		return
	}
	obj, err := resolveBackend(a.cdp, fe.NodeID, announcerGroup)
	if err != nil || obj == "" {
		return
	}
	now, err := focusedOf(a.cdp, obj)
	if err != nil || now == nil || now.NodeID != fe.NodeID {
		return
	}
	// The page and frames around an iframe's document, which focusedOf
	// leaves out.
	if d := len(fe.Context) - len(now.Context); d > 0 {
		prependContext(now, fe.Context[:d])
	}
	if nvdaNodeID(now) != nvdaNodeID(fe) {
		shadowFocusNVDA(a, now)
		return
	}
	changeNVDA(a, now)
	a.last = now
}

// derefString is *s, "" for nil.
func derefString(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
