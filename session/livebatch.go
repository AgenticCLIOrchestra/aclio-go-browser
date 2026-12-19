package session

import (
	"encoding/json"
	"fmt"
)

// liveBatch is one MutationObserver delivery as the page records it
// (announcerJS's batchOf), with no screen reader's rules in it: the
// MutationRecords kept (those inside a live region, those that insert or
// reveal one, and those that end an aria-busy) and the nodes the rules read,
// as they are when the delivery runs.
type liveBatch struct {
	Records []liveRecord     `json:"records"`
	Nodes   map[int]liveNode `json:"nodes"` // by id, the same for a node while its document lives
	// Added are the ids of every node the delivery added, its records kept
	// or not (a change inside one is part of the addition).
	Added []int `json:"added"`
	// Doc names the document the batch is from: node ids are its own, and
	// start again in another.
	Doc string `json:"doc"`
	// Dialogs are the facts on the dialogs focus has moved into, to tell
	// whether the active modal dialog still is (livemodal.go).
	Dialogs []liveDialog `json:"dialogs"`
	// Modal is the active aria-modal dialog's id when the batch happened, 0
	// for none: not the page's, but Go's tracking of it (livemodal.go).
	Modal int `json:"-"`
	// Focus is the focused element's id, 0 for none (the body or nothing).
	Focus int `json:"focus"`
	// Truncated says nodes were left out, past the page's limit for a batch.
	Truncated bool `json:"truncated"`
	// DocLang is what the document's own language is worked out from, for
	// text no lang attribute covers (liveDocLang).
	DocLang liveDocLangFacts `json:"docLang"`
}

// liveDocLangFacts are a batch's document's facts for its language: its last
// <meta http-equiv=content-language>'s first language, its URL (for its
// Content-Language header) and the browser's first accept language.
type liveDocLangFacts struct {
	Meta   string `json:"meta"`
	URL    string `json:"url"`
	Accept string `json:"accept"`
}

// liveRecord is one MutationRecord, its nodes by id (0 for none), or a
// reveal: a node the page saw go from not rendered to rendered without a
// hidden, aria-hidden or role change (by a class or style change, a popover
// shown or a <details> opened; announcerJS's shownBy), which Chromium treats
// as a hidden removal for NVDA and VoiceOver alike.
type liveRecord struct {
	Type    string `json:"type"` // "childList", "characterData", "attributes" or "reveal" (liveReveal)
	Target  int    `json:"target"`
	Added   []int  `json:"added"`   // childList
	Removed []int  `json:"removed"` // childList
	Prev    int    `json:"prev"`    // childList: the previous sibling of the nodes added or removed
	Next    int    `json:"next"`    // childList: the next sibling
	Attr    string `json:"attr"`    // attributes: the attribute's name; reveal: what revealed it ("class", "style", "open" or "popover")
	// Old is the attribute's value or the text node's data before the
	// change, nil for an attribute that wasn't there.
	Old *string `json:"old"`
	// NVDA marks a record only NVDA's rules read (one from a shadow root):
	// VoiceOver's (livevoiceover.go) leave it out, so what VoiceOver says and
	// remembers stays as it was.
	NVDA bool `json:"nvda"`
}

// liveReveal is the type of a reveal record (liveRecord).
const liveReveal = "reveal"

// liveNode is a node as a batch records it.
type liveNode struct {
	// Attrs are the attributes the rules read (announcerJS's BATCH_ATTRS)
	// that it has, by name.
	Attrs map[string]string `json:"attrs"`
	Data  string            `json:"data"` // a text node's text
	// An element's.
	Tag string `json:"tag"` // upper case, as tagName
	// While connected: its computed display and visibility, whether it is
	// rendered (checkVisibility, visibility included), and whether it is a
	// modal dialog (:modal).
	Display    string `json:"display"`
	Visibility string `json:"visibility"`
	Children   []int  `json:"children"`  // its child nodes, in order, unless Partial
	Type       int    `json:"t"`         // the DOM nodeType: 1 element, 3 text, 8 comment, …
	Parent     int    `json:"parent"`    // its parent element's id, 0 for none (detached, or the document's)
	Connected  bool   `json:"connected"` // in the document
	// Partial marks a node recorded for its own facts alone, an ancestor say:
	// its children aren't listed.
	Partial   bool `json:"partial"`
	Editable  bool `json:"editable"`  // isContentEditable
	Focusable bool `json:"focusable"` // natively or by tabindex, and not disabled
	Visible   bool `json:"visible"`
	Modal     bool `json:"modal"`
	// Key names an element with aria-live or a live role on its site, as
	// VoiceOver remembers a region it silenced (announcerJS's regionKey: its
	// id, else its path of tags); "" for any other.
	Key string `json:"key"`
}

// decodeLiveBatch decodes a batch from the JSON the page queued.
func decodeLiveBatch(s string) (liveBatch, error) {
	var b liveBatch
	if err := json.Unmarshal([]byte(s), &b); err != nil {
		return liveBatch{}, fmt.Errorf("live batch: %w", err)
	}
	return b, nil
}
