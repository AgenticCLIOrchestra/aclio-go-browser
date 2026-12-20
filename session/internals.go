package session

import (
	"strconv"
	"strings"

	"github.com/mxschmitt/playwright-go"
)

// ARIA a custom element sets through its ElementInternals
// (this.internals.ariaCurrent = 'page') is no attribute, so neither
// DOM.describeNode nor DOMSnapshot.captureSnapshot carries it, and the tree
// CDP gives leaves aria-current and aria-sort out. Chromium reads it as the
// default whenever the content attribute is absent (AXObject::AriaAttribute,
// GetInternalsAttribute), so NVDA hears "current page" for it. The
// announcer's page side notes each element's internals as attachInternals
// makes them, and reads an attribute that way (announcerJS's ariaOf, its
// aria): these read aria-current and aria-sort through it, so only while
// announcing, and not for internals made before the page side started.

// internalsGroup is the CDP object group the references below are held in,
// released after each read.
const internalsGroup = "aclio-internals"

// internalsAttrJS is this element's aria-current and aria-sort as Chromium
// reads them (announcerJS's aria), null without the announcer.
const internalsAttrJS = `function () {
  const a = window.__aclioAnnouncer;
  return a && a.aria ? [a.aria(this, 'aria-current'), a.aria(this, 'aria-sort')] : null;
}`

// internalsHostsJS are the elements of this document whose ElementInternals
// the announcer noted and that have an aria-current or aria-sort that way
// (or as an attribute), wherever they are (in a shadow root too).
const internalsHostsJS = `function () {
  const a = this.defaultView && this.defaultView.__aclioAnnouncer;
  if (!a || !a.internalsHosts) return [];
  return a.internalsHosts().filter((el) => a.aria(el, 'aria-current') !== null || a.aria(el, 'aria-sort') !== null);
}`

// internalsValuesJS are the aria-current and aria-sort of each element of
// this array (internalsHostsJS's), in its order.
const internalsValuesJS = `function () {
  return this.map((el) => {
    const a = el.ownerDocument.defaultView && el.ownerDocument.defaultView.__aclioAnnouncer;
    return a && a.aria ? [a.aria(el, 'aria-current'), a.aria(el, 'aria-sort')] : [null, null];
  });
}`

// internalsAttrs are an element's aria-current and aria-sort as read
// through its ElementInternals (raw values; nil for none).
type internalsAttrs struct {
	current, sort *string
}

// isCustomElementName reports whether a node name (any case) can be an
// autonomous custom element's, the only elements attachInternals works on:
// it holds a hyphen.
func isCustomElementName(name string) bool {
	return strings.Contains(name, "-")
}

// internalsAttrsOf is the aria-current and aria-sort of the element with
// backendDOMNodeId id, read through announcerJS's aria (the attribute, else
// its ElementInternals'); ok is false when they can't be read.
func internalsAttrsOf(s playwright.CDPSession, id int) (internalsAttrs, bool) {
	defer s.Send("Runtime.releaseObjectGroup", map[string]any{"objectGroup": internalsGroup}) //nolint:errcheck // best-effort cleanup
	obj, err := resolveBackend(s, id, internalsGroup)
	if err != nil || obj == "" {
		return internalsAttrs{}, false
	}
	var res struct {
		Result struct {
			Value []*string `json:"value"`
		} `json:"result"`
	}
	if cdpSend(s, "Runtime.callFunctionOn", map[string]any{"objectId": obj, "functionDeclaration": internalsAttrJS, "returnByValue": true}, &res) != nil ||
		len(res.Result.Value) != 2 {
		return internalsAttrs{}, false
	}
	return internalsAttrs{current: res.Result.Value[0], sort: res.Result.Value[1]}, true
}

// internalsAttrsIn are, by backendDOMNodeId, the aria-current and aria-sort
// of the elements with ElementInternals in the documents with
// backendDOMNodeIds docs (the top one and its iframes'), those that have
// either (internalsHostsJS).
func internalsAttrsIn(s playwright.CDPSession, docs []int) map[int]internalsAttrs {
	defer s.Send("Runtime.releaseObjectGroup", map[string]any{"objectGroup": internalsGroup}) //nolint:errcheck // best-effort cleanup
	out := map[int]internalsAttrs{}
	for _, doc := range docs {
		obj, err := resolveBackend(s, doc, internalsGroup)
		if err != nil || obj == "" {
			continue
		}
		var arr struct {
			Result struct {
				ObjectID string `json:"objectId"`
			} `json:"result"`
		}
		if cdpSend(s, "Runtime.callFunctionOn", map[string]any{"objectId": obj, "functionDeclaration": internalsHostsJS, "objectGroup": internalsGroup}, &arr) != nil ||
			arr.Result.ObjectID == "" {
			continue
		}
		var vals struct {
			Result struct {
				Value [][]*string `json:"value"`
			} `json:"result"`
		}
		if cdpSend(s, "Runtime.callFunctionOn", map[string]any{"objectId": arr.Result.ObjectID, "functionDeclaration": internalsValuesJS, "returnByValue": true}, &vals) != nil ||
			len(vals.Result.Value) == 0 {
			continue
		}
		var props struct {
			Result []struct {
				Name  string `json:"name"`
				Value struct {
					ObjectID string `json:"objectId"`
				} `json:"value"`
			} `json:"result"`
		}
		if cdpSend(s, "Runtime.getProperties", map[string]any{"objectId": arr.Result.ObjectID, "ownProperties": true}, &props) != nil {
			continue
		}
		for _, p := range props.Result {
			i, err := strconv.Atoi(p.Name)
			if err != nil || p.Value.ObjectID == "" || i < 0 || i >= len(vals.Result.Value) || len(vals.Result.Value[i]) != 2 {
				continue
			}
			var node struct {
				Node struct {
					BackendNodeID int `json:"backendNodeId"`
				} `json:"node"`
			}
			if cdpSend(s, "DOM.describeNode", map[string]any{"objectId": p.Value.ObjectID}, &node) == nil && node.Node.BackendNodeID != 0 {
				out[node.Node.BackendNodeID] = internalsAttrs{current: vals.Result.Value[i][0], sort: vals.Result.Value[i][1]}
			}
		}
	}
	return out
}
