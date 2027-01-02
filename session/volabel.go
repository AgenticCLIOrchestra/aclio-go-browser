package session

import (
	"fmt"
	"strings"

	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// VoiceOver's custom labels, from Apple's "Create custom labels for UI
// elements" (https://support.apple.com/guide/voiceover/vo27942/mac) and
// its interaction commands (cpvokys07: "Create a custom label — VO-Slash"):
//
//   - With the VoiceOver cursor on an element or link, VO-Slash opens a
//     dialog to type the label in; Return saves it. VoiceOver says the
//     field's name, "Label" (voWords: Apple prints no words for the dialog,
//     low confidence), and nothing as it saves or cancels. Escape cancels.
//     Typed keys and type actions go into the field, as into the Find
//     field (VO-F); VO keys stay VoiceOver's. VO+F, a VO key that moves
//     the VoiceOver cursor off the item, or one that opens a menu or
//     keyboard help (VO+H+H included) closes the field unsaved, and the
//     result says so.
//   - "You can't create labels for toolbars or groups": on a group (an item
//     VoiceOver interacts with, voGroup) or a toolbar, no field opens and
//     nothing is said.
//   - VoiceOver keeps the label with "pertinent information about the
//     element or link and its location": here per tab and URL (without its
//     fragment), by the element's backendDOMNodeId, as hot spots and web
//     spots are kept, for the session. An element the page replaces loses
//     it, as Apple says a moved element may.
//   - The same command on a labelled item replaces its label, and saving
//     an empty field removes it (Apple documents neither: low confidence).
//     The field starts empty.
//   - While a label exists, VoiceOver says it in place of the element's
//     accessible name: focus speech, the VoiceOver cursor, VO-Fn-F3, the
//     rotor and the Item Chooser (voLabelled, voLabelTree, voLabelBuf). The
//     page, the DOM and NVDA's speech are untouched.

// voLabelsOf are the custom labels of a's tab at its URL (without its
// fragment), by backendDOMNodeId; nil when there are none and create isn't
// set, else made when missing.
func voLabelsOf(a *announcer, create bool) map[int]string {
	if a == nil || a.vo == nil || a.page == nil {
		return nil
	}
	url, _, _ := strings.Cut(a.page.URL(), "#")
	if !create {
		return a.vo.labels[a.page][url]
	}
	if a.vo.labels == nil {
		a.vo.labels = map[any]map[string]map[int]string{}
	}
	if a.vo.labels[a.page] == nil {
		a.vo.labels[a.page] = map[string]map[int]string{}
	}
	if a.vo.labels[a.page][url] == nil {
		a.vo.labels[a.page][url] = map[int]string{}
	}
	return a.vo.labels[a.page][url]
}

// voLabelled is fe as VoiceOver reads it: a copy with Chrome's image
// annotation (voImageFocused, voimage.go), an image with no name named by
// its URL tail (voImageURLFocused), named by its custom label when it (or
// its active descendant) has one, else fe itself. fe is never changed, as
// NVDA reads the same element.
func voLabelled(a *announcer, fe *preset.FocusedElement) *preset.FocusedElement {
	return voLabelOnly(a, voImageURLFocused(a, voImageFocused(a, fe)))
}

// voLabelOnly is voLabelled without looking up Chrome's image annotation:
// fe named by its custom label. The label replaces the name Chrome gives an
// eligible image, its prompt with it, so the image is then said as a
// silently eligible one ("Unlabeled graphic" after the label).
func voLabelOnly(a *announcer, fe *preset.FocusedElement) *preset.FocusedElement {
	labels := voLabelsOf(a, false)
	if fe == nil || len(labels) == 0 {
		return fe
	}
	out := fe
	if l, ok := labels[fe.NodeID]; ok && fe.NodeID != 0 {
		c := *fe
		c.Name = &l
		if c.VoiceOverImageAnnotation == preset.VoiceOverImageEligible {
			c.VoiceOverImageAnnotation = preset.VoiceOverImageSilentlyEligible
		}
		out = &c
	}
	if ad := fe.ActiveDescendant; ad != nil && ad.NodeID != 0 {
		if l, ok := labels[ad.NodeID]; ok {
			if out == fe {
				c := *fe
				out = &c
			}
			d := *ad
			d.Name = &l
			out.ActiveDescendant = &d
		}
	}
	return out
}

// voLabelTree names t's labelled nodes by their custom labels.
func voLabelTree(a *announcer, t *voTree) {
	labels := voLabelsOf(a, false)
	if len(labels) == 0 || t == nil {
		return
	}
	for i := range t.nodes {
		if l, ok := labels[t.nodes[i].backend]; ok && t.nodes[i].backend != 0 {
			t.nodes[i].name = l
		}
	}
}

// voLabelBuf names buf's labelled fields by their custom labels; buf is
// VoiceOver's own buffer (voBuf, voFindBuf), never NVDA's.
func voLabelBuf(a *announcer, buf *vbuf) {
	labels := voLabelsOf(a, false)
	if len(labels) == 0 || buf == nil {
		return
	}
	for i := range buf.nodes {
		if l, ok := labels[buf.nodes[i].ax.BackendNodeID]; ok && buf.nodes[i].ax.BackendNodeID != 0 {
			buf.nodes[i].field.Name = l
		}
	}
}

// voOpenLabel is VO-Slash: the label field opens for the item in
// VoiceOver's cursor, unless it is a group or a toolbar, or there is none.
func voOpenLabel(a *announcer) (*string, bool, error) {
	handled := func(msg string) (*string, bool, error) { return &msg, true, nil }
	const unchanged = "; nothing changed, and the key didn't reach the page or NVDA."
	t, n, err := voCursorItem(a)
	if err != nil {
		return nil, true, err
	}
	if n < 0 || t.nodes[n].backend == 0 {
		return handled("VoiceOver's cursor isn't on an element or link, so VO+Slash opened no label field and VoiceOver said nothing" + unchanged)
	}
	if role := t.nodes[n].role; voTreeKind(t, n) == voGroup || role == "toolbar" || role == "group" {
		return handled("VoiceOver can't create labels for toolbars or groups, and the VoiceOver cursor is on one (" + voItemDesc(t, n) + "): no label field opened, and VoiceOver said nothing" + unchanged)
	}
	a.vo.findOpen = false // one field at a time, as a modal sheet
	a.vo.labelOpen, a.vo.label, a.vo.labelFor = true, "", t.nodes[n].backend
	sayVO(a, voWords["labelField"])
	msg := "VoiceOver opened its custom label field for the item in its cursor (" + voItemDesc(t, n) + "): type the label and press Enter to save it (an empty one removes the item's label), Escape cancels. Keys go to the field, not the page."
	if old, ok := voLabelsOf(a, false)[a.vo.labelFor]; ok {
		msg += fmt.Sprintf(" Its label now is %q.", old)
	}
	return handled(msg)
}

// voItemDesc names item n for a result: its role and name.
func voItemDesc(t *voTree, n int) string {
	if s := collapseSpace(t.nodes[n].name); s != "" {
		return fmt.Sprintf("%s %q", t.nodes[n].role, s)
	}
	return "an unnamed " + t.nodes[n].role
}

// voLabelFieldKey is a key typed into VoiceOver's open label field.
func voLabelFieldKey(a *announcer, k key) (bool, *string, error) {
	handled := func(msg string) (bool, *string, error) { return true, &msg, nil }
	switch {
	case k.plain() && k.base == "Escape":
		a.vo.labelOpen = false
		return handled("VoiceOver closed its custom label field without saving, saying nothing.")
	case k.plain() && k.base == "Enter":
		a.vo.labelOpen = false
		label := strings.TrimSpace(a.vo.label)
		if label == "" {
			labels := voLabelsOf(a, false)
			if _, ok := labels[a.vo.labelFor]; !ok {
				return handled("VoiceOver closed its custom label field: it was empty, and the item had no label, so nothing changed. VoiceOver said nothing.")
			}
			delete(labels, a.vo.labelFor)
			return handled("VoiceOver removed the item's custom label (the field was empty; Apple doesn't document removing one): VoiceOver reads its accessible name again. It said nothing; NVDA and the page are unchanged.")
		}
		voLabelsOf(a, true)[a.vo.labelFor] = label
		return handled(fmt.Sprintf("VoiceOver saved the custom label %q for the item, saying nothing: VoiceOver now reads it in place of the item's name, on this page in this tab. NVDA and the page are unchanged.", label))
	case voFieldEdit(&a.vo.label, k):
		return handled("VoiceOver's custom label field: " + a.vo.label)
	}
	return handled("VoiceOver's custom label field has the keys (Enter saves, Escape cancels): nothing happened.")
}

// voFieldEdit types k into text, a VoiceOver field's text (Backspace, Space
// or a character), and reports whether it did.
func voFieldEdit(text *string, k key) bool {
	switch {
	case k.plain() && k.base == "Backspace":
		if r := []rune(*text); len(r) > 0 {
			*text = string(r[:len(r)-1])
		}
	case k.plain() && k.base == "Space":
		*text += " "
	case k.isChar():
		r := k.base
		if k.shift {
			r = strings.ToUpper(r)
		}
		*text += r
	default:
		return false
	}
	return true
}
