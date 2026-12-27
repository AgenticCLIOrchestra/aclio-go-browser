package session

import (
	"encoding/json"
	"fmt"
)

// The active aria-modal dialog, which VoiceOver is confined to: Chromium on
// macOS prunes its accessibility tree to it (Blink's ariaModalPrunesAXTree,
// set on Mac and Android only), so a live region outside it is silent to
// VoiceOver. NVDA, on Windows, still hears it. It follows Blink's
// UpdateActiveAriaModalDialog, kept per document from the page's focusin
// records and batches: focus moving inside a modal dialog (role dialog or
// alertdialog with aria-modal="true", or a native modal <dialog>) makes it
// the active one; focus on the dialog itself keeps it only if it already
// was; focus moving anywhere else ends it, unless onto an element containing
// the dialog (the body when focus is lost), as does the dialog leaving the
// page, being hidden or no longer being modal.

// liveFocusMove is a focusin as the page records it: where focus moved
// (across shadow roots), the nearest modal dialog around it (itself
// included), and the facts on the dialogs focus has moved into, all by the
// document's node ids.
type liveFocusMove struct {
	Doc     string       `json:"doc"`
	Focus   int          `json:"focus"`
	Modal   int          `json:"modal"` // 0 for none
	Dialogs []liveDialog `json:"dialogs"`
}

// liveDialog is what the page knows of a dialog focus has moved into, when
// it records a focusin or a batch.
type liveDialog struct {
	ID     int  `json:"id"`
	Modal  bool `json:"modal"`  // a modal dialog, by role and aria-modal, or a modal <dialog>
	Hidden bool `json:"hidden"` // hidden, or no longer in the document
	// InFocused says it is inside the element focus moved to (a focusin's
	// Focus; false in a batch).
	InFocused bool `json:"inFocused"`
}

// decodeLiveFocusMove decodes a focusin from the JSON the page queued.
func decodeLiveFocusMove(s string) (liveFocusMove, error) {
	var f liveFocusMove
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return liveFocusMove{}, fmt.Errorf("live focusin: %w", err)
	}
	return f, nil
}

// liveModalNow is the active dialog active (0 for none) as dialogs show it
// now: still there, shown and modal, else none.
func liveModalNow(active int, dialogs []liveDialog) int {
	for _, d := range dialogs {
		if d.ID == active {
			if d.Modal && !d.Hidden {
				return active
			}
			return 0
		}
	}
	return 0
}

// liveModalAfterFocus is the active dialog after focus moved as f says,
// given the one before.
func liveModalAfterFocus(active int, f liveFocusMove) int {
	active = liveModalNow(active, f.Dialogs)
	switch {
	case f.Focus == 0:
		return active
	case f.Modal != 0 && f.Modal != f.Focus:
		return f.Modal // focus moved inside a modal dialog
	case f.Modal != 0:
		if active != f.Modal {
			return 0 // onto a modal dialog that wasn't the active one
		}
		return active
	case active != 0:
		for _, d := range f.Dialogs {
			if d.ID == active && d.InFocused {
				return active // onto an element containing it
			}
		}
		return 0
	}
	return 0
}

// voModalGroup holds the objects voActiveModal resolves, released as it
// returns.
const voModalGroup = "aclio-vomodal"

// voActiveModal is the backendDOMNodeId of the active aria-modal dialog
// (a.modals, by Blink's rules above), 0 for none: the one VoiceOver's
// cursor, find commands, Quick Nav, rotor, Item Chooser and spots are
// confined to, as its live regions are (voPruned), since Chromium on macOS
// prunes everything else from what VoiceOver gets. The page script gives
// the element back while it is still shown and modal (its modal); the top
// document's comes first, then each iframe's. NVDA, on Windows, isn't
// confined: nothing calls it for NVDA.
func voActiveModal(a *announcer) int {
	if len(a.modals) == 0 || a.cdp == nil {
		return 0
	}
	byDoc, err := json.Marshal(a.modals)
	if err != nil {
		return 0
	}
	defer a.cdp.Send("Runtime.releaseObjectGroup", map[string]any{"objectGroup": voModalGroup}) //nolint:errcheck // best-effort cleanup
	var ev struct {
		Result struct {
			ObjectID string `json:"objectId"`
		} `json:"result"`
	}
	_ = cdpSend(a.cdp, "Runtime.evaluate", map[string]any{
		"expression":  fmt.Sprintf("window.__aclioAnnouncer && window.__aclioAnnouncer.modal ? window.__aclioAnnouncer.modal(%s) : undefined", byDoc),
		"objectGroup": voModalGroup,
	}, &ev)
	if id := voBackendOf(a, ev.Result.ObjectID); id != 0 {
		return id
	}
	frames, _ := childFrames(a.cdp)
	for _, f := range frames {
		var doc struct {
			Object struct {
				ObjectID string `json:"objectId"`
			} `json:"object"`
		}
		if cdpSend(a.cdp, "DOM.resolveNode", map[string]any{"backendNodeId": f.doc, "objectGroup": voModalGroup}, &doc) != nil || doc.Object.ObjectID == "" {
			continue
		}
		ev.Result.ObjectID = ""
		_ = cdpSend(a.cdp, "Runtime.callFunctionOn", map[string]any{
			"objectId": doc.Object.ObjectID,
			"functionDeclaration": `function (byDoc) {
  const a = this.defaultView && this.defaultView.__aclioAnnouncer;
  return a && a.modal ? a.modal(byDoc) : undefined;
}`,
			"arguments":   []map[string]any{{"value": a.modals}},
			"objectGroup": voModalGroup,
		}, &ev)
		if id := voBackendOf(a, ev.Result.ObjectID); id != 0 {
			return id
		}
	}
	return 0
}

// voBackendOf is the backendDOMNodeId of the node with CDP object id obj, 0
// for none.
func voBackendOf(a *announcer, obj string) int {
	if obj == "" {
		return 0
	}
	var desc struct {
		Node struct {
			BackendNodeID int `json:"backendNodeId"`
		} `json:"node"`
	}
	if cdpSend(a.cdp, "DOM.describeNode", map[string]any{"objectId": obj, "depth": 0}, &desc) != nil {
		return 0
	}
	return desc.Node.BackendNodeID
}

// voConfineTree prunes VoiceOver's tree t to the subtree of node dialog (-1:
// none), as Chromium on macOS does around the active aria-modal dialog
// (IsBlockedByAriaModalDialog): the dialog and what is in it stay, and so
// do the dialog's ancestors below the root, each with the one child on the
// way to it but ignored (Chromium makes every object without the dialog as an
// ancestor inert and ignored), so no landmark or group around the dialog is
// spoken, visited or named in an "inside of a …" hint; every other subtree is
// cut off, out of reach of the cursor (voLocate) and of every walk from the
// root.
func voConfineTree(t *voTree, dialog int) {
	if dialog < 0 || dialog >= len(t.nodes) {
		return
	}
	for c, p := dialog, t.nodes[dialog].parent; p >= 0; c, p = p, t.nodes[p].parent {
		for _, o := range t.nodes[p].children {
			if o != c {
				t.nodes[o].parent = -1
			}
		}
		t.nodes[p].children = []int{c}
		if t.nodes[p].parent >= 0 {
			t.nodes[p].ignored = true
		}
	}
	clear(t.kinds) // worked out from the shape before, if anything was
	clear(t.itemsOf)
}
