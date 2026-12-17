package session

import (
	"encoding/json"
	"math"
	"slices"

	"github.com/agenticcliorchestra/aclio-go-browser/preset"
	"github.com/mxschmitt/playwright-go"
)

// The active tab's iframes, as the screen readers reach them: Chromium runs
// a tab's iframes (cross-origin ones included, in the browser Playwright
// drives) in the tab's own process, so the page's CDP session reaches every
// frame's document, accessibility tree and JavaScript. A frame it can't
// reach (one in another process) is left out, as if it were empty.

// childFrame is one of the tab's iframes (or frames).
type childFrame struct {
	id     string // CDP frame id
	parent string // its parent frame's id
	owner  int    // backendNodeId of its <iframe> / <frame> element, in the parent's document
	doc    int    // backendNodeId of its document
}

// childFrames lists the tab's iframes, outer ones before those inside them,
// in document order.
func childFrames(s playwright.CDPSession) ([]childFrame, error) {
	type frameTree struct {
		Frame struct {
			ID string `json:"id"`
		} `json:"frame"`
		ChildFrames []frameTree `json:"childFrames"`
	}
	var res struct {
		FrameTree frameTree `json:"frameTree"`
	}
	if err := cdpSend(s, "Page.getFrameTree", map[string]any{}, &res); err != nil {
		return nil, err
	}
	var out []childFrame
	var walk func(t frameTree)
	walk = func(t frameTree) {
		for _, c := range t.ChildFrames {
			if f, ok := frameOf(s, c.Frame.ID, t.Frame.ID); ok {
				out = append(out, f)
				walk(c)
			}
		}
	}
	walk(res.FrameTree)
	return out, nil
}

// frameOf finds frame id's element and document, reporting false for a frame
// the session can't reach.
func frameOf(s playwright.CDPSession, id, parent string) (childFrame, bool) {
	var owner struct {
		BackendNodeID int `json:"backendNodeId"`
	}
	if err := cdpSend(s, "DOM.getFrameOwner", map[string]any{"frameId": id}, &owner); err != nil || owner.BackendNodeID == 0 {
		return childFrame{}, false
	}
	var desc struct {
		Node struct {
			ContentDocument *struct {
				BackendNodeID int `json:"backendNodeId"`
			} `json:"contentDocument"`
		} `json:"node"`
	}
	if err := cdpSend(s, "DOM.describeNode", map[string]any{"backendNodeId": owner.BackendNodeID, "depth": 0, "pierce": true}, &desc); err != nil ||
		desc.Node.ContentDocument == nil || desc.Node.ContentDocument.BackendNodeID == 0 {
		return childFrame{}, false
	}
	return childFrame{id: id, parent: parent, owner: owner.BackendNodeID, doc: desc.Node.ContentDocument.BackendNodeID}, true
}

// queueSource is one document's announcer queue (see announcerJS): the top
// document's (frame nil), or an iframe's, reached through its document's
// object id.
type queueSource struct {
	frame *childFrame
	doc   string
}

// callQueue calls method ("next", "peek", "onlyNVDA", "stamp", …) on src's
// queue into out, the CDP result: peek's, onlyNVDA's, selection's and
// stamp's by value. Objects it returns are held in group.
func callQueue(a *announcer, src queueSource, method, group string, out any) error {
	if src.frame == nil {
		return cdpSend(a.cdp, "Runtime.evaluate", map[string]any{
			"expression":    `window.__aclioAnnouncer ? window.__aclioAnnouncer.` + method + `() : undefined`,
			"objectGroup":   group,
			"returnByValue": method == "peek" || method == "onlyNVDA" || method == "selection" || method == "stamp",
		}, out)
	}
	return cdpSend(a.cdp, "Runtime.callFunctionOn", map[string]any{
		"objectId": src.doc,
		"functionDeclaration": `function () {
  const a = this.defaultView && this.defaultView.__aclioAnnouncer;
  return a ? a.` + method + `() : undefined;
}`,
		"objectGroup":   group,
		"returnByValue": method == "peek" || method == "onlyNVDA" || method == "selection" || method == "stamp",
	}, out)
}

// oldestQueue is the source whose first entry happened first, false when
// every queue is empty. With the top document alone, it is that one.
func oldestQueue(a *announcer, sources []queueSource) (queueSource, bool) {
	if len(sources) == 1 {
		return sources[0], true
	}
	best, bestT := -1, math.Inf(1)
	for i, src := range sources {
		var res struct {
			Result struct {
				Value json.RawMessage `json:"value"`
			} `json:"result"`
		}
		if err := callQueue(a, src, "peek", announcerGroup, &res); err != nil {
			continue
		}
		var t float64
		if json.Unmarshal(res.Result.Value, &t) != nil || len(res.Result.Value) == 0 {
			continue
		}
		if t < bestT {
			best, bestT = i, t
		}
	}
	if best < 0 {
		return queueSource{}, false
	}
	return sources[best], true
}

// frameContext is what is around the focus inside iframe f, outermost
// first: the page's context of its <iframe> (and of the frames that one is
// in), the frame itself (role "iframe", named by its title attribute) and its
// document (role "frameDocument", named by its title). NVDA announces the
// frame and the document as ancestors focus enters (an internal frame and a
// document, both presentable focus ancestors); VoiceOver has no word for
// either. cache keeps each frame's.
func frameContext(s playwright.CDPSession, frames []childFrame, f *childFrame, cache map[string][]preset.ContextItem) []preset.ContextItem {
	if c, ok := cache[f.id]; ok {
		return c
	}
	var ctx []preset.ContextItem
	for i := range frames {
		if frames[i].id == f.parent {
			ctx = slices.Clone(frameContext(s, frames, &frames[i], cache))
		}
	}
	name := ""
	if obj, err := resolveBackend(s, f.owner, announcerGroup); err == nil && obj != "" {
		if ax, err := axNode(s, obj, true); err == nil && !ax.State.Ignored {
			ctx = append(ctx, ax.Context...)
			if ax.Name != nil {
				name = *ax.Name
			}
		}
	}
	ctx = append(ctx, preset.ContextItem{Role: "iframe", Name: name})
	title := ""
	if obj, err := resolveBackend(s, f.doc, announcerGroup); err == nil && obj != "" {
		var res struct {
			Result struct {
				Value string `json:"value"`
			} `json:"result"`
		}
		if cdpSend(s, "Runtime.callFunctionOn", map[string]any{
			"objectId": obj, "functionDeclaration": `function () { return this.title || ''; }`, "returnByValue": true,
		}, &res) == nil {
			title = res.Result.Value
		}
	}
	ctx = append(ctx, preset.ContextItem{Role: "frameDocument", Name: title})
	cache[f.id] = ctx
	return ctx
}

// deepFocus is the CDP object id (in group) of the focused element, looking
// into the iframe that has focus, and the iframe it is in (nil for the top
// document) with the tab's iframes. The id is "" when nothing is focused.
func deepFocus(s playwright.CDPSession, group string) (string, *childFrame, []childFrame, error) {
	var ev struct {
		Result struct {
			ObjectID string `json:"objectId"`
		} `json:"result"`
	}
	if err := cdpSend(s, "Runtime.evaluate", map[string]any{"expression": `document.activeElement`, "objectGroup": group}, &ev); err != nil {
		return "", nil, nil, err
	}
	id := ev.Result.ObjectID
	var frames []childFrame
	var in *childFrame
	for range 10 { // frames nest only so deep
		if id == "" {
			return "", in, frames, nil
		}
		var desc struct {
			Node struct {
				BackendNodeID int    `json:"backendNodeId"`
				NodeName      string `json:"nodeName"`
			} `json:"node"`
		}
		if err := cdpSend(s, "DOM.describeNode", map[string]any{"objectId": id}, &desc); err != nil {
			return "", nil, nil, err
		}
		if desc.Node.NodeName != "IFRAME" && desc.Node.NodeName != "FRAME" {
			return id, in, frames, nil
		}
		if frames == nil {
			var err error
			if frames, err = childFrames(s); err != nil {
				return "", nil, nil, err
			}
		}
		i := slices.IndexFunc(frames, func(f childFrame) bool { return f.owner == desc.Node.BackendNodeID })
		if i < 0 {
			return id, in, frames, nil // a frame out of reach: its element is what has focus
		}
		in = &frames[i]
		doc, err := resolveBackend(s, in.doc, group)
		if err != nil {
			return "", nil, nil, err
		}
		var res struct {
			Result struct {
				ObjectID string `json:"objectId"`
			} `json:"result"`
		}
		if err := cdpSend(s, "Runtime.callFunctionOn", map[string]any{
			"objectId":            doc,
			"functionDeclaration": `function () { const el = this.activeElement; return el && el !== this.body && el !== this.documentElement ? el : null; }`,
			"objectGroup":         group,
		}, &res); err != nil {
			return "", nil, nil, err
		}
		id = res.Result.ObjectID
	}
	return id, in, frames, nil
}

// resolveBackend is the CDP object id, in group, of the node with backendNodeId
// id: in the JavaScript world of its own frame's document.
func resolveBackend(s playwright.CDPSession, id int, group string) (string, error) {
	var res struct {
		Object struct {
			ObjectID string `json:"objectId"`
		} `json:"object"`
	}
	params := map[string]any{"backendNodeId": id}
	if group != "" {
		params["objectGroup"] = group
	}
	if err := cdpSend(s, "DOM.resolveNode", params, &res); err != nil {
		return "", err
	}
	return res.Object.ObjectID, nil
}
