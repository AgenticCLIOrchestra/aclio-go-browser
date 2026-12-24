package session

import (
	"slices"
	"strings"
	"unicode"

	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// VoiceOver's hints (preset.VoiceOverHint): after a short pause on the item
// its cursor lands on, VoiceOver says where the item is, then its
// instructions and help tag.
// The pause is modelled by the batch of actions (Perform): the hint waits
// (announcer.hint) and is spoken once the element has stayed focused, when
// the batch ends, a wait in it gives VoiceOver time to speak, or the
// announcements are taken. Anything VoiceOver says before then, or a key
// pressed in the batch, drops it, as speech and keys cut VoiceOver's pause
// short. NVDA has no such hint, and its feed doesn't change.

// SetVoiceOverHints turns VoiceOver's hints on or off for b (the preset's
// VoiceOverHintsOff turns them off), as VoiceOver Utility's Verbosity > Hints
// does. VO+Shift+N and VO+Shift+H read them either way.
func SetVoiceOverHints(b *Browser, on bool) {
	if a := b.announcer; a != nil {
		a.mu.Lock()
		defer a.mu.Unlock()
		a.hintsOff = !on
		if !on {
			a.hint = nil
		}
	}
	b.voiceOverHintsOff = !on
}

// VoiceOverHints reports whether b's VoiceOver speaks hints.
func VoiceOverHints(b *Browser) bool {
	return b == nil || !b.voiceOverHintsOff
}

// SetVoiceOverHelpTags sets VoiceOver Utility's Verbosity > Hints > "When an
// item has a help tag" for b (preset.Preset's VoiceOverHelpTags; "" is Speak
// Help, the default): what the hint after a pause has for an item's help
// tag (preset.VoiceOverHint). VO+Shift+N and VO+Shift+H read it either way.
// A hint already waiting for VoiceOver's pause keeps what it had.
func SetVoiceOverHelpTags(b *Browser, v preset.VoiceOverHelpTags) {
	if a := b.announcer; a != nil {
		a.mu.Lock()
		defer a.mu.Unlock()
		a.helpTags = v
	}
	b.voiceOverHelpTags = v
}

// SetVoiceOverCustomActions sets VoiceOver Utility's Verbosity > Hints >
// "When an item has custom actions" for b (preset.Preset's
// VoiceOverCustomActions; "" is Speak Actions, the default): what the hint
// after a pause has for an item with custom actions, which Chrome on macOS
// gives an element for its aria-actions targets ("Actions available", a
// sound, or nothing; preset.VoiceOverHintWith). VO+Shift+N reads it either
// way, and the Actions menu (VO+Command+Space) lists the actions whatever
// it is. A hint already waiting for VoiceOver's pause keeps what it had.
// NVDA is unaffected.
func SetVoiceOverCustomActions(b *Browser, v preset.VoiceOverCustomActions) {
	if a := b.announcer; a != nil {
		a.mu.Lock()
		defer a.mu.Unlock()
		a.customActions = v
	}
	b.voiceOverCustomActions = v
}

// SetVoiceOverMoreContent sets VoiceOver Utility's Verbosity > Hints >
// "When an item has more content" for b (preset.Preset's
// VoiceOverMoreContent; "" is Speak Custom Content, the default): what
// VoiceOver says with an item for the description Chrome on macOS sends as
// custom content (aria-describedby, aria-description): the description,
// preset.VoiceOverMoreContentSound, or nothing (preset.VoiceOverOptions'
// MoreContent). It applies to focus speech, the VoiceOver cursor and
// VO+Fn+F3 / F4. VO+Command+Slash reads the content whatever it is, and a
// help tag is SetVoiceOverHelpTags's. NVDA is unaffected.
func SetVoiceOverMoreContent(b *Browser, v preset.VoiceOverMoreContent) {
	if a := b.announcer; a != nil {
		a.mu.Lock()
		defer a.mu.Unlock()
		a.moreContent = v
	}
	b.voiceOverMoreContent = v
}

// SetVoiceOverInstructions sets VoiceOver Utility's Verbosity > Hints >
// "Speak instructions for using the item in the VoiceOver cursor" for b
// (preset.Preset's VoiceOverInstructionsOff turns it off): off, the hint
// after a pause holds only the item's help tag as SetVoiceOverHelpTags has
// it (preset.VoiceOverInstructionlessHint), without where the item is, its
// instructions and its access key. SetVoiceOverHints off still silences the
// whole hint. VO+Shift+N and VO+Shift+H read it either way. A hint already
// waiting for VoiceOver's pause keeps what it had.
func SetVoiceOverInstructions(b *Browser, on bool) {
	if a := b.announcer; a != nil {
		a.mu.Lock()
		defer a.mu.Unlock()
		a.instructionsOff = !on
	}
	b.voiceOverInstructionsOff = !on
}

// VoiceOverInstructions reports whether b's VoiceOver speaks an item's
// instructions in its hint ("Speak instructions for using the item in the
// VoiceOver cursor").
func VoiceOverInstructions(b *Browser) bool {
	return b == nil || !b.voiceOverInstructionsOff
}

// noteHint makes the hint for fe, focused now after VoiceOver last heard of
// prev, the one waiting for VoiceOver's pause, when VoiceOver's cursor landed
// on an item with one. Call it after appending what VoiceOver said for fe.
func noteHint(a *announcer, fe, prev *preset.FocusedElement) {
	// A focused image Chrome annotates is "an Unlabeled graphic" (voimage.go).
	fe, prev = voImageFocused(a, fe), voImageFocused(a, prev)
	if h := voHintOf(a, fe, prev); h != nil {
		a.hint = h
	}
}

// voHintOf is the hint VoiceOver speaks after a pause for fe, focused now
// after VoiceOver last heard of prev (nil: the item its cursor landed on),
// as a's Verbosity > Hints settings have it: nil with hints off, the custom
// actions and help tag alone with instructions off.
func voHintOf(a *announcer, fe, prev *preset.FocusedElement) []string {
	if a.hintsOff {
		return nil
	}
	return preset.VoiceOverHintWith(fe, prev, a.helpTags, a.customActions, !a.instructionsOff)
}

// voHintNeedsGroup reports whether the hint a speaks after a pause depends
// on whether the item is a group (its location and instructions do, its
// help tag doesn't).
func voHintNeedsGroup(a *announcer) bool {
	return !a.hintsOff && !a.instructionsOff
}

// speakHint says the hint waiting for VoiceOver's pause, if any: the pause
// passed. Call it with a.mu held.
func speakHint(a *announcer) {
	h := a.hint
	a.hint = nil
	if len(h) == 0 || a.hintsOff {
		return
	}
	items := make([]preset.Announcement, len(h))
	for i, t := range h {
		items[i] = preset.Announcement{Text: t, VoiceOver: true, Own: true}
	}
	a.said = appendSaid(a, items...)
}

// voHintKey handles VO+Shift+N, which reads the hint of the item
// VoiceOver's cursor is on, and VO+Shift+H, its help tag (see voiceover.go's
// voiceOverKey, which calls it with VoiceOver on and a.mu held). It reports
// what to report back, and false for any other key.
func voHintKey(a *announcer, k key) (string, bool) {
	if !k.shift || k.ctrl || k.alt || k.meta || k.cmd || k.nvda {
		return "", false
	}
	var said []string
	// A landmark's end is outside the landmark: nothing there has a hint
	// or a help tag.
	atEnd := voOnLandmarkEnd(voCursorOf(a))
	switch strings.ToLower(k.base) {
	case "n":
		if !atEnd {
			said = preset.VoiceOverItemHint(voCursorElement(a))
		}
		if len(said) == 0 {
			return "The item in VoiceOver's cursor has no hint: VoiceOver said nothing.", true
		}
	case "h":
		if !atEnd {
			if h := preset.VoiceOverHelpTag(voCursorElement(a)); h != "" {
				said = []string{h}
			}
		}
		if len(said) == 0 {
			return "The item in VoiceOver's cursor has no help tag: VoiceOver said nothing.", true
		}
	default:
		return "", false
	}
	if strings.EqualFold(k.base, "n") {
		sayVOOwn(a, said...) // a hint is VoiceOver's own wording; a help tag is the page's
	} else {
		sayVO(a, said...)
	}
	return "VoiceOver read the item's " + map[bool]string{true: "hint", false: "help tag"}[strings.EqualFold(k.base, "n")] + "; the key reached neither NVDA nor the page.", true
}

// voInTree is fe, the element of item n in t, with n's ancestors in t as its
// Context (outermost first), for the container its hint names
// (preset.VoiceOverHint): an element read alone has none. A copy; fe itself
// when it is nil or n is none.
func voInTree(t *voTree, n int, state func(backend int) preset.AXState, fe *preset.FocusedElement) *preset.FocusedElement {
	if fe == nil || n < 0 || n >= len(t.nodes) {
		return fe
	}
	var ctx []preset.ContextItem
	for p := t.nodes[n].parent; p >= 0; p = t.nodes[p].parent {
		if nd := t.nodes[p]; !nd.ignored {
			var st preset.AXState
			if state != nil {
				st = state(nd.backend)
			}
			c := hintAncestor(nd.role, nd.name, st)
			c.HasFigcaption = nd.hasFigcaption
			c.NameFrom = nd.nameFrom
			ctx = append(ctx, c)
		}
	}
	slices.Reverse(ctx)
	g := *fe
	g.Context = ctx
	return &g
}

// voInBuffer is fe, the element of node n in buf, with n's ancestors in buf
// as its Context, as voInTree.
func voInBuffer(buf *vbuf, n int, fe *preset.FocusedElement) *preset.FocusedElement {
	if fe == nil || n < 0 || n >= len(buf.nodes) {
		return fe
	}
	var ctx []preset.ContextItem
	for p := buf.nodes[n].parent; p >= 0; p = buf.nodes[p].parent {
		nd := buf.nodes[p]
		if nd.ax.Ignored {
			continue
		}
		c := hintAncestor(nd.field.Role, nd.field.Name, nd.field.AXState)
		if nd.internal != "" {
			c.ChromeRole = nd.internal
		}
		if c.Role == "figure" {
			c.HasFigcaption = bufFigcaption(buf, p)
		}
		ctx = append(ctx, c)
	}
	slices.Reverse(ctx)
	g := *fe
	g.Context = ctx
	return &g
}

// bufFigcaption reports whether figure node i in buf has a <figcaption>
// among its own children, as voFigcaption.
func bufFigcaption(buf *vbuf, i int) bool {
	for _, c := range buf.nodes[i].children {
		if nd := buf.nodes[c]; nd.internal == "Figcaption" && !nd.ax.Ignored {
			return true
		}
	}
	return false
}

// hintAncestor is an ancestor with role (an ARIA role, or Chromium's
// internal one: RootWebArea, DescriptionList) as a preset.ContextItem.
func hintAncestor(role, name string, st preset.AXState) preset.ContextItem {
	if role != "" && unicode.IsUpper(rune(role[0])) {
		return preset.ContextItem{ChromeRole: role, Name: name, State: st}
	}
	return preset.ContextItem{Role: role, Name: name, State: st}
}

// voAncestorStates is the state func voInTree takes, reading each ancestor's
// element through a.
func voAncestorStates(a *announcer) func(int) preset.AXState {
	return func(backend int) preset.AXState { return voAncestorState(a, backend) }
}

// voAncestorState is what VoiceOver's role word takes of the ancestor with
// backendDOMNodeId backend besides its role (RoleDescription, DetailsElement),
// read from its element as the focus context and the buffer have it. Empty
// when backend is 0 or the element can't be read.
func voAncestorState(a *announcer, backend int) preset.AXState {
	var st preset.AXState
	if a == nil || a.cdp == nil || backend == 0 {
		return st
	}
	var desc struct {
		Node struct {
			NodeName   string   `json:"nodeName"`
			Attributes []string `json:"attributes"`
		} `json:"node"`
	}
	if cdpSend(a.cdp, "DOM.describeNode", map[string]any{"backendNodeId": backend}, &desc) != nil {
		return st
	}
	st.DetailsElement = strings.EqualFold(desc.Node.NodeName, "details")
	for j := 0; j+1 < len(desc.Node.Attributes); j += 2 {
		if strings.EqualFold(desc.Node.Attributes[j], "aria-roledescription") {
			if d := desc.Node.Attributes[j+1]; d != "" {
				st.RoleDescription = &d
			}
		}
	}
	return st
}
