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
