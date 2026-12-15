package session

import (
	"slices"
	"strings"

	"github.com/agenticcliorchestra/aclio-go-browser/nvdalocale"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// Browse mode's quick navigation scripts NVDA binds no key to
// (browseMode.py's addQuickNav with key=None), which a user gives keys in
// NVDA's Input Gestures dialog: preset.NVDASettings.Gestures binds them
// here. Each finds what gecko_ia2's _searchableAttribsForNodeType finds in
// Chrome's buffer, worded with its own nextError / prevError and nextDoc /
// prevDoc, and is read as _quickNavScript reads it (its readUnit).

// gestureItem is one of those item types.
type gestureItem struct {
	// match is gecko_ia2's search for it, nil when it has none (the
	// buffer's _iterNodesByType raises NotImplementedError).
	match func(buf *vbuf, n int) bool
	// line is set for an item read by line (readUnit UNIT_LINE): from its
	// start to the end of its line, within it. Otherwise it is read whole.
	line bool
}

// gestureItems are preset.NVDAGestureItems' searches in Chrome's buffer.
// The IAccessible role NVDA's buffer stores is Chromium's IA2 role, or its
// MSAA role when it has none (gecko_ia2.cpp; ax_platform_node_win.cc's
// ComputeIA2Role and MSAARole).
var gestureItems = map[string]gestureItem{
	// ROLE_SYSTEM_SLIDER, or xml-roles "slider".
	"slider": {func(buf *vbuf, n int) bool {
		return buf.nodes[n].field.Role == "slider" || xmlRole(buf, n, "slider")
	}, false},
	// IAccessibleAction_click not empty: Chromium's "click" action.
	"clickable": {func(buf *vbuf, n int) bool {
		return buf.nodes[n].field.Clickable
	}, true},
	// xml-roles "article" alone: role="article", not a native <article>,
	// which Chromium gives no xml-roles.
	"article": {func(buf *vbuf, n int) bool {
		return xmlRole(buf, n, "article")
	}, false},
	// xml-roles "group" or "radiogroup", or a <fieldset>, with a name.
	"grouping": {func(buf *vbuf, n int) bool {
		return buf.nodes[n].field.Name != "" && (xmlRole(buf, n, "group", "radiogroup") || tagOf(buf, n) == "fieldset")
	}, false},
	// ROLE_SYSTEM_PAGETAB.
	"tab": {func(buf *vbuf, n int) bool {
		return buf.nodes[n].field.Role == "tab"
	}, false},
	// xml-roles "figure" or a <figure>. Its role branch is keyed
	// "Iaccessible::role", an attribute the buffer never has, so a
	// ROLE_SYSTEM_GROUPING doesn't count.
	"figure": {func(buf *vbuf, n int) bool {
		return xmlRole(buf, n, "figure") || tagOf(buf, n) == "figure"
	}, false},
	// ROLE_SYSTEM_MENUITEM (a menuitem: a menuitemcheckbox or
	// menuitemradio has an IA2 role of its own) or ROLE_SYSTEM_BUTTONMENU (a
	// button with a popup, Chromium's kPopUpButton).
	"menuItem": {func(buf *vbuf, n int) bool {
		f := buf.nodes[n].field
		return f.Role == "menuitem" || f.Role == "button" && f.Pressed == nil && f.HasPopup != nil && *f.HasPopup != "" && *f.HasPopup != "false" && *f.HasPopup != "dialog"
	}, false},
	// IA2_ROLE_TOGGLE_BUTTON: a button with aria-pressed (kToggleButton),
	// or a switch.
	"toggleButton": {func(buf *vbuf, n int) bool {
		f := buf.nodes[n].field
		return f.Role == "button" && f.Pressed != nil || f.Role == "switch"
	}, false},
	// ROLE_SYSTEM_PROGRESSBAR: a progress bar, or a meter.
	"progressBar": {func(buf *vbuf, n int) bool {
		r := buf.nodes[n].field.Role
		return r == "progressbar" || r == "meter"
	}, false},
	// ROLE_SYSTEM_EQUATION: <math> or role="math", but not on an <img>,
	// which gecko_ia2 makes a graphic (#16007).
	"math": {func(buf *vbuf, n int) bool {
		return mathField(buf, n)
	}, false},
	// References are Word's (winword's and UIA wordDocument's searches):
	// Chrome's buffer has none.
	"reference": {nil, false},
}

// xmlRole reports whether node n's xml-roles has one of roles as a word.
func xmlRole(buf *vbuf, n int, roles ...string) bool {
	for _, w := range strings.Fields(buf.dom.xmlRoles[buf.nodes[n].ax.BackendNodeID]) {
		if slices.Contains(roles, w) {
			return true
		}
	}
	return false
}

// tagOf is node n's tag, when the buffer keeps it (pageDOM.tag).
func tagOf(buf *vbuf, n int) string {
	return buf.dom.tag[buf.nodes[n].ax.BackendNodeID]
}

// boundGesture is the quick navigation script k is bound to in st's
// settings (Gestures): its item type and direction.
func boundGesture(st *nvdaState, k key) (item string, forward, ok bool) {
	if script, ok := boundScript(st, k); ok {
		return preset.NVDAGestureScript(script)
	}
	return "", false, false
}

// boundScript is the script k is bound to in st's settings (Gestures), if
// any ("None" for a key the user unbound): a binding for one layout
// ("kb(laptop):…") only in that layout.
func boundScript(st *nvdaState, k key) (string, bool) {
	gestures := nvdaSettingsOf(st).Gestures
	if len(gestures) == 0 {
		return "", false
	}
	byID := make(map[string]string, len(gestures))
	for g, script := range gestures {
		id := preset.NormalizeNVDAGesture(g)
		if strings.HasPrefix(id, "kb") {
			// Canonicalize the keys as the pressed key's id is.
			src := "kb:"
			if l := preset.NVDAGestureLayout(id); l != "" {
				src = "kb(" + l + "):"
			}
			id = preset.NormalizeNVDAGesture(src + gestureKeysOf(gestureKey(g)))
		}
		byID[id] = script
	}
	// scriptHandler._findScript: the layout's identifier first, then all
	// layouts'.
	for _, id := range gestureIDsOf(st.layout, k) {
		if script, ok := byID[id]; ok {
			return script, true
		}
	}
	return "", false
}

// gestureKey is a Gestures key ("kb:windows+shift+j") as a key.
func gestureKey(g string) key {
	parts := strings.Split(preset.NVDAGestureKey(g), "+")
	for i := range len(parts) - 1 {
		if parts[i] == "windows" {
			parts[i] = "meta"
		}
	}
	return parseKey(strings.Join(parts, "+"))
}

// gestureQuickNav runs the quick navigation script for item: it moves to
// the next (or previous) one and reads it, or says there is none ("no next
// article"), or, for an item Chrome's buffer can't search, "Not supported in
// this document". verticalParagraph, sameStyle and differentStyle move by
// paragraphs and runs of text instead (see stylequicknav.go).
func gestureQuickNav(a *announcer, buf *vbuf, item string, forward bool) {
	switch item {
	case "verticalParagraph":
		verticalParagraphNav(a, buf, forward)
		return
	case "sameStyle", "differentStyle":
		styleNav(a, buf, item == "sameStyle", forward)
		return
	}
	it := gestureItems[item]
	if it.match == nil {
		sayNVDA(a, tr(a, "Not supported in this document"))
		return
	}
	found := quickNavFind(a.nvda, buf, forward, func(n int) bool {
		if buf.nodes[n].ax.Ignored {
			return false
		}
		if _, ok := buf.lineOf[n]; !ok {
			return false
		}
		return it.match(buf, n)
	})
	if found < 0 {
		sayNVDA(a, gestureError(localeOf(a), item, forward))
		return
	}
	if it.line {
		speakNode(a, buf, found)
		return
	}
	speakNodeWhole(a, buf, found)
}

// gestureError is item's nextError / prevError, in loc: "no next article",
// "No previous same style text".
func gestureError(loc *nvdalocale.Locale, item string, forward bool) string {
	return nvdalocale.T(loc, "", preset.NVDAGestureError(item, forward))
}

// gestureDoc is item's nextDoc / prevDoc, as input help says it, in loc:
// "moves to the next article".
func gestureDoc(loc *nvdalocale.Locale, item string, forward bool) string {
	return nvdalocale.T(loc, "", preset.NVDAGestureDoc(item, forward))
}

// speakNodeWhole reads node n as quick navigation reads an item with no
// readUnit (speakTextInfo over the whole item): every line of it, and puts
// the cursor at its start. A field read as one piece is read as speakNode
// reads it.
func speakNodeWhole(a *announcer, buf *vbuf, n int) {
	if buf.nodes[n].cat == preset.BrowseSingleLine {
		speakNode(a, buf, n)
		return
	}
	start, end, ok := nodeSpan(buf, n)
	if !ok || start.line == end.line {
		speakNode(a, buf, n)
		return
	}
	st := a.nvda
	to := buf.stackOf(n)
	switch buf.nodes[n].cat {
	case preset.BrowseContainer, preset.BrowseMarker, preset.BrowseCell:
		to = append(to, n)
	}
	items := transition(localeOf(a), buf, nodesOf(buf, st.stack), to, preset.BrowseQuickNav, &st.cell)
	var segs []vbufSeg
	for l := start.line; l <= end.line; l++ {
		segs = append(segs, segsIn(buf, l, n)...)
	}
	rest, to := speakSegsMarks(localeOf(a), buf, segs, to, preset.BrowseQuickNav, &st.cell, &st.format)
	sayNVDA(a, append(items, rest...)...)
	st.stack = backendIDs(buf, to)
	setCursor(st, buf, start.line, start.offset)
}
