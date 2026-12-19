package session

import (
	"fmt"
	"slices"
	"strings"
)

// NVDA's alerts, worked out from a batch: Chromium fires its ALERT event
// (EVENT_SYSTEM_ALERT on Windows) for an alert inserted or revealed, or an
// element given the role, and NVDA's IAccessible event_alert speaks it as an
// object, then those of its descendants it reads (sayAlertNVDA).

// nvdaAlert is an alert NVDA reports, by id, with the parts of it it reads
// after it.
type nvdaAlert struct {
	id    int
	parts []nvdaAlertPart
}

// nvdaAlertPart is a descendant of an alert NVDA may read after it: kind 'f'
// a focusable element, 's' a heading, list or list item (id), or 't' the
// static text of a paragraph (text).
type nvdaAlertPart struct {
	kind byte
	id   int
	text string
}

// nvdaLiveAlerts are the alerts NVDA reports for batch b, in order: the
// alerts at each node b inserted (the outermost ones), then at each it
// revealed (hidden or aria-hidden="true" taken away, the role alert given,
// or rendered by CSS, a popover or <details>: liveRevealed), each once; one
// hidden, with focus in it, or empty (no child element, text or name) left
// out.
func nvdaLiveAlerts(b liveBatch) []nvdaAlert {
	added := map[int]bool{}
	var shown []int
	for _, id := range b.Added {
		if added[id] {
			continue
		}
		added[id] = true
		shown = append(shown, id)
	}
	shown = slices.DeleteFunc(shown, func(id int) bool {
		n, ok := b.Nodes[id]
		return !ok || !n.Connected || liveInsideAdded(b, added, n.Parent)
	})
	for _, r := range b.Records {
		if (r.Type != "attributes" && r.Type != liveReveal) || !liveRevealed(b, r) || liveHidden(b, r.Target) {
			continue
		}
		shown = append(shown, r.Target)
	}
	seen := map[int]bool{}
	var out []nvdaAlert
	for _, n := range shown {
		for _, el := range liveAlertsIn(b, n) {
			if seen[el] || liveHidden(b, el) || liveFocusIn(b, el) {
				continue
			}
			seen[el] = true
			if !liveHasContent(b, el) {
				continue
			}
			out = append(out, nvdaAlert{id: el, parts: nvdaAlertParts(b, el)})
		}
	}
	return out
}

// liveRevealed reports whether attribute record r showed its element as far
// as alerts go: the role alert given (was another), hidden taken away, or
// aria-hidden no longer "true"; a reveal record always did (its node went
// from not rendered to rendered, which Chromium treats as a hidden removal:
// OnIgnoredChanged's ALERT).
func liveRevealed(b liveBatch, r liveRecord) bool {
	if r.Type == liveReveal {
		return true
	}
	was := ""
	if r.Old != nil {
		was = strings.ToLower(jsTrim(*r.Old))
	}
	switch r.Attr {
	case "role":
		return was != "alert" && liveRoleOf(b, r.Target) == "alert"
	case "hidden":
		_, has := liveAttr(b, r.Target, "hidden")
		return r.Old != nil && !has
	case "aria-hidden":
		return was == "true" && liveToken(b, r.Target, "aria-hidden") != "true"
	}
	return false
}

// liveFocusIn reports whether the focused element is el or inside it.
func liveFocusIn(b liveBatch, el int) bool {
	for x := b.Focus; x != 0; x = b.Nodes[x].Parent {
		if x == el {
			return true
		}
	}
	return false
}

// liveHasContent reports whether element el has a child element, any text
// (textContent, white space aside) or a name.
func liveHasContent(b liveBatch, el int) bool {
	var text strings.Builder
	var walk func(id int)
	walk = func(id int) {
		n := b.Nodes[id]
		if n.Type == 3 {
			text.WriteString(n.Data)
		}
		for _, c := range n.Children {
			walk(c)
		}
	}
	for _, c := range b.Nodes[el].Children {
		if b.Nodes[c].Type == 1 {
			return true
		}
		walk(c)
	}
	return liveNorm(text.String()) != "" || nvdaNameOf(b, el) != ""
}

// nvdaAlertParts are the descendants of alert el NVDA may read after it, in
// document order: each shown element focusable ('f'), else a heading, list
// or list item ('s'), else a paragraph's text nodes ('t'), and inside each.
func nvdaAlertParts(b liveBatch, el int) []nvdaAlertPart {
	var out []nvdaAlertPart
	var walk func(id int)
	walk = func(id int) {
		for _, c := range b.Nodes[id].Children {
			n := b.Nodes[c]
			if n.Type != 1 || liveSkip[n.Tag] || liveHidden(b, c) {
				continue
			}
			role := liveRoleOf(b, c)
			heading := len(n.Tag) == 2 && n.Tag[0] == 'H' && n.Tag[1] >= '1' && n.Tag[1] <= '6'
			switch {
			case n.Focusable:
				out = append(out, nvdaAlertPart{kind: 'f', id: c})
			case heading || n.Tag == "UL" || n.Tag == "OL" || n.Tag == "LI" || role == "heading" || role == "list" || role == "listitem":
				out = append(out, nvdaAlertPart{kind: 's', id: c})
			case n.Tag == "P" || role == "paragraph":
				for _, t := range n.Children {
					if tn := b.Nodes[t]; tn.Type == 3 && liveNorm(tn.Data) != "" {
						out = append(out, nvdaAlertPart{kind: 't', text: liveNorm(tn.Data)})
					}
				}
			}
			walk(c)
		}
	}
	walk(el)
	return out
}

// liveNodeObject is a CDP object id for the node src's document calls id in
// its batches, "" once the node is gone.
func liveNodeObject(a *announcer, src queueSource, id int) string {
	var ev struct {
		Result struct {
			ObjectID string `json:"objectId"`
		} `json:"result"`
	}
	if src.frame == nil {
		_ = cdpSend(a.cdp, "Runtime.evaluate", map[string]any{
			"expression":  fmt.Sprintf("window.__aclioAnnouncer ? window.__aclioAnnouncer.node(%d) : undefined", id),
			"objectGroup": announcerGroup,
		}, &ev)
		return ev.Result.ObjectID
	}
	_ = cdpSend(a.cdp, "Runtime.callFunctionOn", map[string]any{
		"objectId": src.doc,
		"functionDeclaration": `function (id) {
  const a = this.defaultView && this.defaultView.__aclioAnnouncer;
  return a ? a.node(id) : undefined;
}`,
		"arguments":   []map[string]any{{"value": id}},
		"objectGroup": announcerGroup,
	}, &ev)
	return ev.Result.ObjectID
}
