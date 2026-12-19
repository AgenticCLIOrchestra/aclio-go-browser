package session

import (
	"slices"

	"github.com/mxschmitt/playwright-go"

	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// The screen readers' focus inside a user agent shadow tree. Tab into a
// date or time input and Chromium focuses its Month (Hours) spin button;
// Tab past a <video controls> and it focuses the play button. The page's
// focus (document.activeElement), which the session follows, stays the
// input or the media element, but Chromium's accessibility focus, the
// object it fires its focus events for, is the inner one, so NVDA has that
// as its focus: it speaks the date editor as a focus ancestor entered,
// then the spin button, and switches to focus mode for it (browseMode's
// ALWAYS_SWITCH_TO_PASS_THROUGH_ROLES). Moving between the fields (Tab,
// ArrowLeft / ArrowRight, a typed digit completing one) is a focus change
// to NVDA, a field's new value (ArrowUp / ArrowDown) a value change of its
// focus, and a control's new name (play becoming pause) a name change. No
// DOM event shows these (a media control's keys don't even reach the
// page): the session reads Chromium's accessibility focus again after each
// key it passes to the page (shadowKeyNVDA), and the page queues the
// element for NVDA alone on each keyup and media event (announcerJS: a
// value or name changed by a script, the mouse).
//
// VoiceOver follows the same object (preset.VoiceOverFocus): on macOS
// Chromium fires NSAccessibilityFocusedUIElementChangedNotification for
// its manager's focus, that inner object, and value changes for it
// (BrowserAccessibilityManagerMac, browser_accessibility_manager_mac.mm).
// Focus first reaching the element speaks it as before ("Born", "date
// picker"; a named video's name, "group"); after that, a move inside is
// VoiceOver's focus moving (a field's name, its value, "stepper"; a
// control's name and role, "play", "button"), its cursor and hint going
// with it, and a new value or name a change of its focus ("1", "pause")
// (shadowVO). A digit completing a field says only the next field.
// Medium confidence: TetraLogical (VoiceOver with Chrome 139, macOS 15.5)
// has a date input's fields moved between with Left/Right and adjusted
// with Up/Down, a time input's Up/Down adjusting a stepper, and a named
// video's controls read one by one; the per-field wording is low
// confidence (nobody recorded it).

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

// componentInnerJS is the element focus is on inside the shadow roots this
// hosts (a web component's, nested ones too), null when it isn't inside
// them: the page side's (announcerJS's inner), which knows the closed roots
// too, else the open ones.
const componentInnerJS = `function () {
  const w = this.ownerDocument && this.ownerDocument.defaultView;
  const a = w && w.__aclioAnnouncer;
  if (a && a.inner) return a.inner(this);
  let x = this;
  while (x && x.shadowRoot && x.shadowRoot.activeElement) x = x.shadowRoot.activeElement;
  return x === this ? null : x;
}`

// componentInner is the CDP object id, in group, of the element focus is on
// inside the shadow roots the element with object id id hosts
// (componentInnerJS); id itself when focus isn't inside them.
func componentInner(s playwright.CDPSession, id, group string) string {
	var res struct {
		Result struct {
			ObjectID string `json:"objectId"`
		} `json:"result"`
	}
	if cdpSend(s, "Runtime.callFunctionOn", map[string]any{"objectId": id, "functionDeclaration": componentInnerJS, "objectGroup": group}, &res) != nil || res.Result.ObjectID == "" {
		return id
	}
	return res.Result.ObjectID
}

// addComponentFocus sets fe.NVDAFocus to the element focus is on inside the
// page's own shadow roots that fe (with CDP object id id) hosts, a web
// component's, marked ComponentFocus: document.activeElement is the host
// then, but Chromium builds its accessibility tree from the flat tree and
// fires its focus events for the inner element, so NVDA has that as its
// focus (NVDA's focus speech, its state, description and selection changes
// are that element's), its Context its own, the host among its ancestors.
// VoiceOver stays on the host, as before (preset.VoiceOverFocus). Not when
// fe has an inner focus already (a date, time or media element's), nor
// when the inner element has one itself or is ignored.
func addComponentFocus(s playwright.CDPSession, id string, fe *preset.FocusedElement) {
	if fe == nil || fe.Ignored || fe.NVDAFocus != nil || fe.NVDAPopup != nil {
		return
	}
	var res struct {
		Result struct {
			ObjectID string `json:"objectId"`
		} `json:"result"`
	}
	if cdpSend(s, "Runtime.callFunctionOn", map[string]any{"objectId": id, "functionDeclaration": componentInnerJS}, &res) != nil || res.Result.ObjectID == "" {
		return
	}
	defer s.Send("Runtime.releaseObject", map[string]any{"objectId": res.Result.ObjectID}) //nolint:errcheck // best-effort cleanup
	in, err := focusedOf(s, res.Result.ObjectID)
	if err != nil || in == nil || in.Ignored || in.NodeID == 0 || in.NodeID == fe.NodeID || in.NVDAFocus != nil || in.NVDAPopup != nil {
		return
	}
	fe.NVDAFocus, fe.ComponentFocus = in, true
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

// activeDescendantID is the node of fe's active descendant when Chromium
// exposes one (not missing or ignored: it falls back to fe then), the
// object its focus event is for; 0 for none.
func activeDescendantID(fe *preset.FocusedElement) int {
	if fe == nil {
		return 0
	}
	if ad := fe.ActiveDescendant; ad != nil && !ad.Missing && !ad.Ignored {
		return ad.NodeID
	}
	return 0
}

// voNodeID is the node VoiceOver's focus is on for fe
// (preset.VoiceOverFocus): its NVDAFocus's, else its own; 0 for none. A
// popup row Chrome draws (NVDAPopup) is no DOM node: the VoiceOver cursor
// stays on the element (or the object inside it) the popup is for.
func voNodeID(fe *preset.FocusedElement) int {
	if fe != nil && fe.NVDAPopup != nil {
		in := *fe
		in.NVDAPopup = nil
		fe = &in
	}
	if fe = preset.VoiceOverFocus(fe); fe != nil {
		return fe.NodeID
	}
	return 0
}

// voHeard is the focused element as VoiceOver last heard of it: a.last,
// or a.voLast when NVDA alone has heard of changes since (changeNVDA).
func voHeard(a *announcer) *preset.FocusedElement {
	if a.voFor != nil && a.voFor == a.last {
		return a.voLast
	}
	return a.last
}

// shadowVO is what VoiceOver says once Chromium's focus inside fe's shadow
// tree (fe, a.last now) has moved or changed, VoiceOver having last heard
// of prev: Chromium's focus and value notifications are for that inner
// object, VoiceOver's focus (preset.VoiceOverFocus), so it speaks it as
// any focus moving or changing (preset.AnnounceWith: a field's name, its
// value, "stepper"; a new value alone), its hint waits for its pause, and
// its cursor follows a move. VoiceOver has then heard of fe. A field left
// with a value a digit completed isn't its focus any more: VoiceOver says
// only the next field. A popup row Chrome draws for fe (formpopup.go) is
// such a move too: the row (name, states, position, no hint) or, closing,
// the element again with its new value.
func shadowVO(a *announcer, fe, prev *preset.FocusedElement) {
	sayVO(a, voAnnounce(a, voIgnoreGroups(a, voLabelled(a, fe)), voIgnoreGroups(a, voLabelled(a, prev)))...)
	noteHint(a, fe, prev)
	if id := voNodeID(fe); id != voNodeID(prev) {
		voFollowFocus(a, id)
	}
	a.voLast, a.voFor = nil, nil
}

// shadowFocusNVDA is NVDA's focus moving inside the shadow tree of the
// element the page's focus stays on (fe, a.last before): the field it left
// first says the value it got on its way out, a digit typed completing it
// (Chromium's value change, queued before its focus change), then NVDA's
// focus moves to the new object (focusNVDA, with its mode switching).
// VoiceOver's focus moves there too (shadowVO), after NVDA's speech.
func shadowFocusNVDA(a *announcer, fe *preset.FocusedElement) {
	voPrev := voHeard(a)
	defer shadowVO(a, fe, voPrev)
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
// (changeNVDA), then as VoiceOver's (shadowVO). What the page queued
// meanwhile is handled first.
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
	if popupMoved(now, fe) {
		popupFocusNVDA(a, now) // a popup the key opened, moved or closed (formpopup.go)
		return
	}
	if nvdaNodeID(now) != nvdaNodeID(fe) {
		shadowFocusNVDA(a, now)
		return
	}
	voPrev := voHeard(a)
	changeNVDA(a, now)
	a.last = now
	shadowVO(a, now, voPrev)
}

// derefString is *s, "" for nil.
func derefString(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
