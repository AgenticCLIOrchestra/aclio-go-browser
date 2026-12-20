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

// internalsAttrJS are the aria-current and aria-sort of this element and of
// the arguments, in that order, as Chromium reads them (announcerJS's aria);
// nulls without the announcer.
const internalsAttrJS = `function (...rest) {
  return [this, ...rest].map((el) => {
    const a = el.ownerDocument.defaultView && el.ownerDocument.defaultView.__aclioAnnouncer;
    return a && a.aria ? [a.aria(el, 'aria-current'), a.aria(el, 'aria-sort')] : [null, null];
  });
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

// internalsAttrsOf are the aria-current and aria-sort of the elements with
// backendDOMNodeIds ids, read through announcerJS's aria (the attribute,
// else their ElementInternals'), by id; one in one call, the group released
// once. An element that can't be read is left out.
func internalsAttrsOf(s playwright.CDPSession, ids []int) map[int]internalsAttrs {
	out := map[int]internalsAttrs{}
	if len(ids) == 0 {
		return out
	}
	defer s.Send("Runtime.releaseObjectGroup", map[string]any{"objectGroup": internalsGroup}) //nolint:errcheck // best-effort cleanup
	var objs []string
	var got []int
	for _, id := range ids {
		if obj, err := resolveBackend(s, id, internalsGroup); err == nil && obj != "" {
			objs = append(objs, obj)
			got = append(got, id)
		}
	}
	if len(objs) == 0 {
		return out
	}
	args := make([]map[string]any, 0, len(objs)-1)
	for _, o := range objs[1:] {
		args = append(args, map[string]any{"objectId": o})
	}
	var res struct {
		Result struct {
			Value [][]*string `json:"value"`
		} `json:"result"`
	}
	if cdpSend(s, "Runtime.callFunctionOn", map[string]any{"objectId": objs[0], "functionDeclaration": internalsAttrJS, "arguments": args, "returnByValue": true}, &res) != nil ||
		len(res.Result.Value) != len(got) {
		return out
	}
	for i, v := range res.Result.Value {
		if len(v) == 2 {
			out[got[i]] = internalsAttrs{current: v[0], sort: v[1]}
		}
	}
	return out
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
