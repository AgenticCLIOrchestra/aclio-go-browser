package session

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/agenticcliorchestra/aclio-go-browser/engine"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
	"github.com/mxschmitt/playwright-go"
	"github.com/yosssi/gohtml"
)

// snapshotStampLayout names each turn's files: fixed-width UTC, no colons, so
// they sort chronologically and are valid on every OS.
const snapshotStampLayout = "20060102T150405.000000000Z"

// formatDOM puts each element on its own indented line. Pages often come back
// from Content() as a few enormous lines, and the agent reads the file by line
// range, so a one-line DOM would be unreadable to it. Whitespace inside text
// (e.g. in <pre>) may be re-indented; the structure is unchanged.
func formatDOM(dom string) string {
	return gohtml.Format(dom)
}

// Snapshot captures the parts of the active tab's state that perceive asks
// for. The screenshot and DOM are written into dir (created if needed) as
// {UTC timestamp}.png and {UTC timestamp}.html; their absolute paths go into
// the returned State. Snapshot never changes the page. While a JavaScript
// dialog is open the page is frozen (see jsdialog.go): there is no
// screenshot or DOM then, and the focused element is the dialog's control.
func Snapshot(b *Browser, perceive preset.Perception, dir string) (preset.State, error) {
	if err := checkOpen(b); err != nil {
		return preset.State{}, err
	}
	var st preset.State

	if (perceive.Screenshot || perceive.DOM) && !dialogOpen(gateOf(b)) {
		abs, err := filepath.Abs(dir)
		if err != nil {
			return preset.State{}, fmt.Errorf("session: snapshot dir: %w", err)
		}
		if err := os.MkdirAll(abs, 0o755); err != nil {
			return preset.State{}, fmt.Errorf("session: creating snapshot dir: %w", err)
		}
		base := filepath.Join(abs, time.Now().UTC().Format(snapshotStampLayout))

		if perceive.Screenshot {
			st.ScreenshotPath = base + ".png"
			if _, err := b.active.Screenshot(playwright.PageScreenshotOptions{
				Path: playwright.String(st.ScreenshotPath),
			}); err != nil {
				return preset.State{}, fmt.Errorf("session: capturing screenshot: %w", err)
			}
		}
		if perceive.DOM {
			st.DOMPath = base + ".html"
			if err := writeDOM(b, st.DOMPath); err != nil {
				return preset.State{}, err
			}
		}
	}

	if perceive.Focused {
		fe, err := Focused(b)
		if err != nil {
			return preset.State{}, err
		}
		st.Focused = fe
	}
	if perceive.Tabs {
		tabs, err := Tabs(b)
		if err != nil {
			return preset.State{}, err
		}
		st.Tabs = tabs
	}
	return st, nil
}

// WriteDOM writes the active tab's DOM to path, formatted exactly as Snapshot
// formats it, creating path's directory if needed. It is for keeping a DOM
// the agent doesn't perceive (e.g. a debug copy for the Blind preset).
// WriteDOM never changes the page. While a JavaScript dialog is open, the
// page frozen, it writes nothing.
func WriteDOM(b *Browser, path string) error {
	if err := checkOpen(b); err != nil {
		return err
	}
	if dialogOpen(gateOf(b)) {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("session: creating DOM dir: %w", err)
	}
	return writeDOM(b, path)
}

// writeDOM captures the active tab's DOM and writes it, formatted, to path.
func writeDOM(b *Browser, path string) error {
	dom, err := b.active.Content()
	if err != nil {
		return fmt.Errorf("session: capturing DOM: %w", err)
	}
	if err := os.WriteFile(path, []byte(formatDOM(dom)), 0o644); err != nil {
		return fmt.Errorf("session: writing DOM: %w", err)
	}
	return nil
}

// Focused returns a screen-reader view of the active tab's focused element,
// or nil when nothing (or just the body) is focused. It needs Chromium: the
// roles come from Chromium's own accessibility tree, the one a screen reader
// is given, which Firefox doesn't expose. While a JavaScript dialog is open,
// it is the dialog's focused control (see jsdialog.go).
func Focused(b *Browser) (*preset.FocusedElement, error) {
	if err := checkOpen(b); err != nil {
		return nil, err
	}
	if b.engine != engine.Chromium {
		return nil, fmt.Errorf("session: the focused element needs Chromium, not %s", b.engine)
	}
	if fe, ok := jsDialogFocused(b); ok {
		return fe, nil
	}
	s, err := b.context.NewCDPSession(b.active)
	if err != nil {
		return nil, fmt.Errorf("session: reading the focused element: %w", err)
	}
	defer s.Detach()
	// Focus inside an iframe is the focused element in the frame's document.
	id, in, frames, err := deepFocus(s, "")
	if err != nil || id == "" {
		return nil, err
	}
	fe, err := focusedOf(s, id)
	if err != nil {
		return nil, fmt.Errorf("session: reading the focused element: %w", err)
	}
	if fe != nil && in != nil {
		prependContext(fe, frameContext(s, frames, in, map[string][]preset.ContextItem{}))
	}
	return fe, nil
}

// focusedOf builds the screen-reader view of the element with CDP object id
// id: focusedElementJS run on it, then addAX. nil when it is the body or the
// document element (nothing meaningful focused).
func focusedOf(s playwright.CDPSession, id string) (*preset.FocusedElement, error) {
	var res struct {
		Result struct {
			Value json.RawMessage `json:"value"`
		} `json:"result"`
		ExceptionDetails any `json:"exceptionDetails"`
	}
	if err := cdpSend(s, "Runtime.callFunctionOn", map[string]any{
		"objectId":            id,
		"functionDeclaration": focusedElementJS,
		"returnByValue":       true,
	}, &res); err != nil {
		return nil, err
	}
	if res.ExceptionDetails != nil {
		return nil, fmt.Errorf("focusedElementJS: %v", res.ExceptionDetails)
	}
	if len(res.Result.Value) == 0 || string(res.Result.Value) == "null" {
		return nil, nil
	}
	var fe preset.FocusedElement
	if err := json.Unmarshal(res.Result.Value, &fe); err != nil {
		return nil, err
	}
	var caret struct {
		Caret       *preset.FieldCaret `json:"caret"`
		ShadowInner bool               `json:"shadowInner"`
		describedFrom
		Descendant *describedFrom `json:"activeDescendant"`
	}
	if json.Unmarshal(res.Result.Value, &caret) == nil {
		fe.Caret = caret.Caret
	}
	if err := addAX(s, id, &fe, &caret.describedFrom, caret.Descendant); err != nil {
		return nil, fmt.Errorf("accessibility node: %w", err)
	}
	// The read-only state the tree gives only some roles (see readOnlyDOM).
	if !fe.Ignored {
		fe.ReadOnly = fe.ReadOnly || domReadOnly(fe.Role, fe.ChromeRole, fe.Disabled, caret.InputType, caret.readOnlyDOM)
	}
	if ad := fe.ActiveDescendant; ad != nil && caret.Descendant != nil && !ad.Ignored && !ad.Missing {
		ad.ReadOnly = ad.ReadOnly || domReadOnly(ad.Role, ad.ChromeRole, ad.Disabled, caret.Descendant.InputType, caret.Descendant.readOnlyDOM)
	}
	if fe.Description != nil {
		fe.DescriptionFromAria = descriptionFromAria(*fe.Description, collapseSpace(caret.AriaDescription))
		fe.DescriptionFrom = descriptionFrom(*fe.Description, caret.describedFrom)
	}
	fe.Fieldset = caret.Fieldset && !fe.Ignored
	if !fe.Ignored {
		fe.PosInSet, fe.SetSize = ariaPosition(fe.PosInSet, fe.SetSize, fe.Role, fe.ChromeRole, caret.describedFrom, fe.NVDAPosInSet, fe.NVDASetSize)
		fe.InputType, fe.DetailsElement, fe.SelectElement = caret.InputType, caret.DetailsElement, caret.SelectElement
		fe.ComboGrouping = fe.ComboGrouping && !nativeComboHost(caret.Tag, caret.InputType, caret.SelectElement)
		fe.AccessKey = caret.AccessKey
		fe.BrailleLabel, fe.BrailleRoleDescription = caret.BrailleLabel, caret.BrailleRoleDescription
		fe.VoiceOverTextField = caret.TextField
		fe.AtomicTextField = caret.TextField
		groupPosition(fe.Context, caret.describedFrom)
	}
	if ad := fe.ActiveDescendant; ad != nil && caret.Descendant != nil && !ad.Ignored && !ad.Missing {
		if ad.Description != nil {
			ad.DescriptionFromAria = descriptionFromAria(*ad.Description, collapseSpace(caret.Descendant.AriaDescription))
			ad.DescriptionFrom = descriptionFrom(*ad.Description, *caret.Descendant)
		}
		ad.Fieldset = caret.Descendant.Fieldset
		ad.InputType, ad.DetailsElement, ad.SelectElement = caret.Descendant.InputType, caret.Descendant.DetailsElement, caret.Descendant.SelectElement
		ad.ComboGrouping = ad.ComboGrouping && !nativeComboHost(caret.Descendant.Tag, caret.Descendant.InputType, caret.Descendant.SelectElement)
		ad.AtomicTextField = caret.Descendant.TextField
		ad.AccessKey = caret.Descendant.AccessKey
		ad.BrailleLabel, ad.BrailleRoleDescription = caret.Descendant.BrailleLabel, caret.Descendant.BrailleRoleDescription
		ad.PosInSet, ad.SetSize = ariaPosition(ad.PosInSet, ad.SetSize, ad.Role, ad.ChromeRole, *caret.Descendant, ad.NVDAPosInSet, ad.NVDASetSize)
		ad.AriaSetSize = ariaSetSizeListed(ad.Role, ad.ChromeRole, *caret.Descendant, ad.NVDAPosInSet, ad.NVDASetSize)
	}
	if err := selectMenuView(s, id, &fe); err != nil {
		return nil, fmt.Errorf("select menu: %w", err)
	}
	if err := formPopupView(s, id, &fe); err != nil {
		return nil, fmt.Errorf("form popup: %w", err)
	}
	addShadowFocus(s, &fe) // NVDA's focus inside a date, time or media element (shadowfocus.go)
	if caret.ShadowInner {
		addComponentFocus(s, id, &fe) // and inside a web component's shadow root
	}
	return &fe, nil
}

// collapseSpace is s with its runs of white space one space, trimmed.
func collapseSpace(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

// descriptionFromAria reports whether an element's accessible description
// desc is its aria-description ariaDesc (white space collapsed), as
// Chromium's description-from "aria-description" says: Blink takes
// aria-describedby first, aria-description only when that gives nothing,
// then a title and the rest, and the tree CDP gives doesn't say which.
func descriptionFromAria(desc, ariaDesc string) bool {
	return ariaDesc != "" && collapseSpace(desc) == ariaDesc
}

// describedFrom is what focusedElementJS reads of an element to tell where
// its description came from (descriptionFrom), and whether it is a
// <fieldset>.
type describedFrom struct {
	AriaDescription string `json:"ariaDescription"`
	Title           string `json:"title"`
	// DescribedBy is set when the tree CDP gives lists aria-describedby
	// targets for it (its describedby relation, set by addAX): from the
	// attribute or from element reflection.
	DescribedBy bool `json:"-"`
	Fieldset    bool `json:"fieldset"`
	// InputType, DetailsElement and SelectElement are preset.AXState's,
	// from the DOM (domRole in focusedElementJS).
	InputType      string `json:"inputType"`
	DetailsElement bool   `json:"detailsElement"`
	SelectElement  bool   `json:"selectElement"`
	// TextField is set on an <input> or a <textarea>, Blink's atomic text
	// fields (domRole in focusedElementJS).
	TextField bool `json:"textField"`
	// AccessKey is preset.AXState's: the accesskey attribute, trimmed
	// (domRole in focusedElementJS).
	AccessKey string `json:"accessKey"`
	// BrailleLabel and BrailleRoleDescription are preset.AXState's: the
	// aria-braillelabel and aria-brailleroledescription attributes as they
	// are (domRole in focusedElementJS).
	BrailleLabel           string `json:"brailleLabel"`
	BrailleRoleDescription string `json:"brailleRoleDescription"`
	// What its read-only state is worked out from where the tree leaves
	// it out (domReadOnly; domRole in focusedElementJS).
	readOnlyDOM
	// AriaPosInSet and AriaSetSize are its aria-posinset and aria-setsize
	// attributes as they are, nil when absent (addPos in focusedElementJS),
	// to tell whether Chromium gives VoiceOver its position (ariaPosition).
	AriaPosInSet *string `json:"ariaPosInSet"`
	AriaSetSize  *string `json:"ariaSetSize"`
	// GroupPos and GroupSize are, for an option or menu item in a group
	// whose parent is a list box or menu, that group's place among the
	// parent's items and groups (addPos in focusedElementJS), 0 otherwise:
	// VoiceOver says it after the group ("YEAR group (2 of 3)";
	// groupPosition).
	GroupPos  int `json:"voGroupPos"`
	GroupSize int `json:"voGroupSize"`
}

// groupPosition gives the innermost item of ctx, when it is a group whose
// parent is a list box or menu, the place pos of size d measured among
// that parent's children (describedFrom.GroupPos), which VoiceOver says
// after it (preset.ContextItem.VoiceOverPosInSet).
func groupPosition(ctx []preset.ContextItem, d describedFrom) {
	n := len(ctx)
	if d.GroupPos <= 0 || d.GroupSize <= 0 || n < 2 || ctx[n-1].Role != "group" || (ctx[n-2].Role != "listbox" && ctx[n-2].Role != "menu") {
		return
	}
	ctx[n-1].VoiceOverPosInSet, ctx[n-1].VoiceOverSetSize = d.GroupPos, d.GroupSize
}

// ariaPosition is the position VoiceOver reads ("2 of 5") for an element
// with roles role and chromeRole and attributes d, whose DOM count
// (focusedElementJS's addPos) gave pos of size, and whose position in
// Chromium's ordered set computation (nvdaPositionOf) is chromePos of
// chromeSize. Chromium on macOS lists AXARIAPosInSet / AXARIASetSize only
// for an item-like role with the matching kPosInSet / kSetSize (any
// non-empty aria-posinset or aria-setsize: Blink clamps a bad value, never
// drops it), so as not to put
// VoiceOver on its ARIA code path for plain HTML items
// (ax_platform_node_cocoa.mm, internalAccessibilityAttributeNames); listed,
// they return GetPosInSet / GetSetSize, Chromium's numbers, which VoiceOver
// then reads, both of them even when only one is listed (inferred, medium
// confidence). Otherwise VoiceOver counts the items itself, which pos and
// size stand in for; they are kept too when Chromium has no position.
func ariaPosition(pos, size *int, role *string, chromeRole string, d describedFrom, chromePos, chromeSize int) (*int, *int) {
	if role == nil || !(itemLike(*role) || itemLike(chromeRole)) || chromePos <= 0 || chromeSize <= 0 {
		return pos, size
	}
	// Blink stores a value for any non-empty attribute (AriaIntAttribute
	// parses loosely and clamps), so "0", "-2" and "x" count.
	if (d.AriaPosInSet == nil || *d.AriaPosInSet == "") && (d.AriaSetSize == nil || *d.AriaSetSize == "") {
		return pos, size
	}
	return &chromePos, &chromeSize
}

// ariaSetSizeListed reports whether Chromium lists AXARIASetSize to
// VoiceOver for an element with roles role and chromeRole, attributes d
// and Chromium's position chromePos of chromeSize (as ariaPosition's, which
// then gives that position): an item-like role with a kSetSize,
// which Blink gives for any non-empty aria-setsize
// (AXObject::SerializeListAttributes; ax_platform_node_cocoa.mm,
// internalAccessibilityAttributeNames). VoiceOver then says the size as
// its menu's count of items (preset.ActiveDescendant.AriaSetSize).
func ariaSetSizeListed(role *string, chromeRole string, d describedFrom, chromePos, chromeSize int) bool {
	return role != nil && (itemLike(*role) || itemLike(chromeRole)) && chromePos > 0 && chromeSize > 0 &&
		d.AriaSetSize != nil && *d.AriaSetSize != ""
}

// descriptionFrom is where an element's accessible description desc came
// from (preset.AXState's DescriptionFrom), in Blink's order: its
// aria-describedby when it has targets, else its aria-description,
// else its title when desc is it, else another native source ("other").
// The tree CDP gives doesn't say which source, only the describedby
// relation, so it is told from d. The relation lists the targets that have
// an accessibility object (AccessibilityChildrenFromAttribute), which are
// those whose text Blink computes (TextFromElements: an <img>'s alt, a
// nested label, hidden targets too): with any listed, Blink's description is
// theirs, empty when they have no text, so a non-empty desc came from them.
// "" for no description.
func descriptionFrom(desc string, d describedFrom) string {
	switch {
	case strings.TrimSpace(desc) == "":
		return ""
	case d.DescribedBy:
		return "aria-describedby"
	case descriptionFromAria(desc, collapseSpace(d.AriaDescription)):
		return "aria-description"
	case collapseSpace(d.Title) != "" && collapseSpace(desc) == collapseSpace(d.Title):
		return "title"
	}
	return "other"
}

// headerSort is the sort order of an element with role whose aria-sort
// (sortOf in focusedElementJS, or ariaSort) is sort: Chromium exposes it only
// on a row or column header (AXNodeObject::GetSortDirection).
func headerSort(role *string, sort *string) *string {
	if role == nil || (*role != "columnheader" && *role != "rowheader") {
		return nil
	}
	return sort
}

// ariaSort is an aria-sort value as Chromium reads it: "ascending",
// "descending", "other" for any other value, nil for none or "none".
func ariaSort(v string) *string {
	switch v = strings.ToLower(strings.TrimSpace(v)); v {
	case "", "none":
		return nil
	case "ascending", "descending":
		return &v
	}
	other := "other"
	return &other
}

// addAX fills in the role, the accessible name and its sources, the value, the
// description and the states and properties of the element with object id
// id and of its active descendant, and the element's context (its announced
// ancestors), from Chromium's accessibility tree. An element the tree ignores
// is reduced to that fact and its reasons. d and adD (either may be nil)
// get whether the element and its active descendant have a describedby
// relation (describedFrom's DescribedBy).
func addAX(s playwright.CDPSession, id string, fe *preset.FocusedElement, d, adD *describedFrom) error {
	ax, err := axNode(s, id, true)
	if err != nil {
		return err
	}
	if d != nil {
		d.DescribedBy = len(ax.DescribedByIDs) > 0
	}
	if ax.State.Ignored {
		// A screen reader gets nothing for it, so nothing else is reported.
		*fe = preset.FocusedElement{AXState: ax.State, NodeID: ax.NodeID}
		return nil
	}
	// The DOM's required (see focusedElementJS) stands in when the tree leaves
	// it out, as it does for a required checkbox; it is set only for a native
	// control Blink takes required on.
	domRequired, current, protected, sort := fe.Required, fe.Current, fe.Protected, fe.Sort
	fe.Role, fe.Name, fe.NameSources, fe.Value, fe.Description, fe.AXState = ax.Role, ax.Name, ax.NameSources, ax.Value, ax.Description, ax.State
	fe.Required = fe.Required || domRequired
	fe.Current, fe.Protected, fe.Sort = current, protected, headerSort(ax.Role, sort)
	fe.Context, fe.NodeID, fe.ChromeRole = ax.Context, ax.NodeID, ax.ChromeRole
	// Clickable by its click handler alone: VoiceOver's "clickable" and
	// Press (voClickable).
	fe.VoiceOverClickable = voClickable(s, id, ax.NodeID, ax.Role, ax.ChromeRole, ax.State)
	contextAriaDescriptions(s, fe.Context, ax.ContextIDs)
	dialogDescriptions(s, fe.Context, ax.ContextIDs)
	fe.NVDADialogText = objectDialogText(s, derefString(ax.Role), ax.NodeID, derefString(ax.Description))
	contextAttributes(s, fe.Context, ax.ContextIDs)
	contextExtras(s, fe.Context, ax.ContextIDs, ax.ContextDetails, 0)
	axExtras(s, ax, &fe.AXState)
	tableSizes(s, fe.Context, ax.ContextIDs)
	listSizes(s, fe.Context, ax.ContextIDs)
	fe.VoiceOverDescriptionList = ax.DescriptionList
	descriptionListSize(s, fe.VoiceOverDescriptionList)
	dialogSizes(s, fe.Context, ax.ContextIDs)
	if len(ax.ContextIDs) == len(fe.Context) {
		for i := range fe.Context {
			fe.Context[i].NodeID = ax.ContextIDs[i]
		}
	}
	outlineRows(s, fe, ax.NodeID, fe.Context, ax.ContextIDs)
	if ax.Role != nil && slices.Contains(tableRoles, *ax.Role) {
		fe.TableRows, fe.TableColumns = tableSize(s, ax.NodeID)
	}
	if t := cellTable(ax.Role, ax.Context, ax.ContextIDs); t != 0 {
		fe.TableCell = focusedCell(s, t, ax.NodeID)
		// The count NVDA's focus speech of a selected cell asks its table
		// for (preset.FocusedElement.NVDASelectedCells).
		if selectedState(ax.State) {
			fe.NVDASelectedCells = selectedCellCount(s, t)
		}
	}
	// The position NVDA reads: Chromium's (see orderedset.go).
	positions := &nvdaPositions{s: s}
	fe.NVDAPosInSet, fe.NVDASetSize = nvdaPositionOf(positions, fe.NodeID, fe.Role, fe.ChromeRole)
	contextPositions(positions, fe.Context, ax.ContextIDs)
	if ad := fe.ActiveDescendant; ad != nil && !ad.Missing {
		feIDs := ax.ContextIDs
		current, sort := ad.Current, ad.Sort
		adID, err := callForObject(s, id, activeDescendantJS)
		if err != nil || adID == "" {
			return err
		}
		if ax, err = axNode(s, adID, true); err != nil {
			return err
		}
		if adD != nil {
			adD.DescribedBy = len(ax.DescribedByIDs) > 0
		}
		if ax.State.Ignored {
			*ad = preset.ActiveDescendant{AXState: ax.State, NodeID: ax.NodeID}
			return nil
		}
		ad.Role, ad.Name, ad.NameSources, ad.Value, ad.Description, ad.AXState = ax.Role, ax.Name, ax.NameSources, ax.Value, ax.Description, ax.State
		ad.NodeID, ad.Current, ad.ChromeRole, ad.Sort = ax.NodeID, current, ax.ChromeRole, headerSort(ax.Role, sort)
		ad.VoiceOverClickable = voClickable(s, adID, ax.NodeID, ax.Role, ax.ChromeRole, ax.State)
		// Its ancestors inside the focused element (a group of options, say).
		if i := slices.Index(ax.ContextIDs, fe.NodeID); i >= 0 {
			contextAttributes(s, ax.Context[i+1:], ax.ContextIDs[i+1:])
			contextExtras(s, ax.Context, ax.ContextIDs, ax.ContextDetails, i+1)
			ad.Context = slices.Clone(ax.Context[i+1:])
			contextAriaDescriptions(s, ad.Context, ax.ContextIDs[i+1:])
			contextPositions(positions, ad.Context, ax.ContextIDs[i+1:])
		} else {
			// Outside it (an editable combo box's list box popup): its own
			// ancestors past those it shares with the focused element.
			i := 0
			for i < len(ax.ContextIDs) && i < len(feIDs) && ax.ContextIDs[i] == feIDs[i] {
				i++
			}
			contextAttributes(s, ax.Context[i:], ax.ContextIDs[i:])
			contextExtras(s, ax.Context, ax.ContextIDs, ax.ContextDetails, i)
			ad.OutsideContext = slices.Clone(ax.Context[i:])
			ad.Outside, ad.SharedContext = true, i
			contextAriaDescriptions(s, ad.OutsideContext, ax.ContextIDs[i:])
			contextPositions(positions, ad.OutsideContext, ax.ContextIDs[i:])
		}
		axExtras(s, ax, &ad.AXState)
		if t := cellTable(ax.Role, ax.Context, ax.ContextIDs); t != 0 {
			ad.TableCell = focusedCell(s, t, ax.NodeID)
			// A gridcell is focusable to NVDA (ia2Web), and so is an
			// active-descendant header (Chromium's IsLikelyARIAActiveDescendant).
			if selectedState(ax.State) {
				ad.NVDASelectedCells = selectedCellCount(s, t)
			}
		}
		ad.NVDAPosInSet, ad.NVDASetSize = nvdaPositionOf(positions, ad.NodeID, ad.Role, ad.ChromeRole)
	}
	return nil
}

// contextPositions gives each item of ctx (with backendDOMNodeIds ids) the
// position NVDA reads for it, through p: Chromium's groupPosition, which
// NVDA says as focus enters an article of a feed, a comment or a tab
// (preset.ContextItem.NVDAPosInSet). The ancestors NVDA never presents as
// focus enters them (a list item, an option, a tree item, a row, a term:
// isPresentableFocusAncestor; a menu item, whose speech focusEntered
// cancels) are left at 0, 0, sparing their sets' lookups.
func contextPositions(p *nvdaPositions, ctx []preset.ContextItem, ids []int) {
	for i := range ctx {
		if i >= len(ids) {
			return
		}
		switch ctx[i].Role {
		case "listitem", "option", "treeitem", "menuitem", "menuitemcheckbox", "menuitemradio", "row", "term":
			continue
		}
		role := ctx[i].Role
		ctx[i].NVDAPosInSet, ctx[i].NVDASetSize = nvdaPositionOf(p, ids[i], &role, ctx[i].ChromeRole)
	}
}

// selectedState reports whether st is selected (Chromium's selected state,
// which only a selectable node has).
func selectedState(st preset.AXState) bool {
	return st.Selected != nil && *st.Selected
}

// contextAttributes gives each item of ctx (with backendDOMNodeIds ids)
// what Chromium's tree for CDP leaves out of its states, read from its
// attributes as Chromium reads them: a row or column header's aria-sort
// (ariaSort), and any item's aria-current (ariaCurrent), which NVDA says as
// focus enters it, a custom element's set through its ElementInternals
// too (internalsAttrsOf); whether it is a <details> (preset.AXState's
// DetailsElement); and whether a figure has a <figcaption> child
// (hasFigcaption), which VoiceOver reads as focus enters it.
func contextAttributes(s playwright.CDPSession, ctx []preset.ContextItem, ids []int) {
	type pending struct {
		i                   int
		header              bool
		hasSort, hasCurrent bool
	}
	var todo []pending
	for i := range ctx {
		if i >= len(ids) || ids[i] == 0 {
			continue
		}
		header := ctx[i].Role == "columnheader" || ctx[i].Role == "rowheader"
		var desc struct {
			Node struct {
				NodeName   string   `json:"nodeName"`
				Attributes []string `json:"attributes"`
			} `json:"node"`
		}
		if cdpSend(s, "DOM.describeNode", map[string]any{"backendNodeId": ids[i]}, &desc) != nil {
			continue
		}
		ctx[i].State.DetailsElement = strings.EqualFold(desc.Node.NodeName, "details")
		if ctx[i].Role == "image" || ctx[i].Role == "img" {
			ctx[i].State.ImageMap = isNativeImageMap(desc.Node.NodeName, desc.Node.Attributes)
		}
		if ctx[i].Role == "figure" {
			ctx[i].HasFigcaption = hasFigcaption(s, ids[i])
		}
		var hasSort, hasCurrent bool
		for j := 0; j+1 < len(desc.Node.Attributes); j += 2 {
			switch name := strings.ToLower(desc.Node.Attributes[j]); {
			case name == "aria-sort":
				hasSort = true
				if header {
					ctx[i].State.Sort = ariaSort(desc.Node.Attributes[j+1])
				}
			case name == "aria-current":
				hasCurrent = true
				if c := ariaCurrent(desc.Node.Attributes[j+1]); c != "" {
					ctx[i].State.Current = &c
				}
			case name == "role":
				// Chromium's xml-roles: ia2Web makes a gridcell FOCUSABLE
				// whatever Chromium says (Ia2Web._get_states).
				if slices.Contains(strings.Fields(desc.Node.Attributes[j+1]), "gridcell") {
					ctx[i].Focusable = true
				}
			}
		}
		// A custom element's own, set through its ElementInternals, where
		// the attribute is absent (internals.go).
		if (hasCurrent && (hasSort || !header)) || !isCustomElementName(desc.Node.NodeName) {
			continue
		}
		todo = append(todo, pending{i, header, hasSort, hasCurrent})
	}
	// All of them in one read (internalsAttrsOf).
	var want []int
	for _, p := range todo {
		want = append(want, ids[p.i])
	}
	read := internalsAttrsOf(s, want)
	for _, p := range todo {
		in, ok := read[ids[p.i]]
		if !ok {
			continue
		}
		if !p.hasSort && p.header && in.sort != nil {
			ctx[p.i].State.Sort = ariaSort(*in.sort)
		}
		if !p.hasCurrent && in.current != nil {
			if c := ariaCurrent(*in.current); c != "" {
				ctx[p.i].State.Current = &c
			}
		}
	}
}

// hasFigcaption reports whether the figure with backendNodeId id has a
// <figcaption> among its own children in the AX tree that is exposed (not
// ignored, not through wrappers), as the VoiceOver cursor's voFigcaption
// sees it: VoiceOver reads such a figure as one though it has no name
// (preset.ContextItem's HasFigcaption).
func hasFigcaption(s playwright.CDPSession, id int) bool {
	var rel struct {
		Nodes []cdpAXNode `json:"nodes"`
	}
	if cdpSend(s, "Accessibility.getPartialAXTree", map[string]any{"backendNodeId": id, "fetchRelatives": true}, &rel) != nil {
		return false
	}
	byID := map[string]cdpAXNode{}
	self := ""
	for _, n := range rel.Nodes {
		byID[n.NodeID] = n
		if n.BackendNodeID == id && self == "" {
			self = n.NodeID
		}
	}
	for _, c := range byID[self].ChildIDs {
		if n, ok := byID[c]; ok && !n.Ignored && n.Role != nil && n.Role.Value == "Figcaption" {
			return true
		}
	}
	return false
}

// contextExtras gives each item of ctx (with backendDOMNodeIds ids, and its
// aria-details targets' details) from index from on what NVDA says of it as
// focus enters it that the session works out: its aria-details targets'
// kinds (as axExtras gives a focused element's), and for a table cell its
// place in its table (as a focused cell's, focusedCell), its table found
// among the items before it.
func contextExtras(s playwright.CDPSession, ctx []preset.ContextItem, ids []int, details [][]int, from int) {
	if len(ids) != len(ctx) {
		return
	}
	for i := from; i < len(ctx); i++ {
		if i < len(details) && len(details[i]) > 0 {
			ctx[i].State.Details = detailsKinds(s, details[i])
		}
		role := ctx[i].Role
		if t := cellTable(&role, ctx[:i], ids[:i]); t != 0 {
			ctx[i].TableCell = focusedCell(s, t, ids[i])
		}
	}
}

// dialogDescriptions gives each dialog in ctx (with backendDOMNodeIds ids)
// that NVDA reads the text of, and has no description of its own, that text
// as its description: NVDA's Dialog behaviour, which its Chrome support
// keeps for a native <dialog> and role="alertdialog" but drops for
// role="dialog" (ia2Web, "#2390: Don't try to calculate text for ARIA
// dialogs"). An alert (role="alert", Chromium's ROLE_SYSTEM_ALERT, which
// NVDA always gives the Dialog overlay: IAccessible's _staticMap, ia2Web's
// findExtraOverlayClasses) gets its text too, in NVDADialogText, which
// only NVDA reads: VoiceOver's context comparison (sameContext) looks at
// Description, and an alert's text changes as it lives.
func dialogDescriptions(s playwright.CDPSession, ctx []preset.ContextItem, ids []int) {
	for i := range ctx {
		if ctx[i].Description != "" || i >= len(ids) {
			continue
		}
		t := objectDialogText(s, ctx[i].Role, ids[i], "")
		if ctx[i].Role == "alert" {
			ctx[i].NVDADialogText = t
		} else {
			ctx[i].Description = t
		}
	}
}

// objectDialogText is the message text NVDA's Dialog overlay gives the
// object with role role and backendNodeId id as its description, when it
// has no description of its own (desc empty; Dialog._get_description): an
// alert's, an alert dialog's or a native <dialog>'s (not a role="dialog",
// whose Dialog ia2Web removes, #2390), "" for any other object. NVDA says
// it wherever it speaks the object as an object (focus, NVDA+Tab, object
// navigation, NVDA+B), so it goes in FocusedElement.NVDADialogText, which
// VoiceOver ignores.
func objectDialogText(s playwright.CDPSession, role string, id int, desc string) string {
	if desc != "" || id == 0 {
		return ""
	}
	switch role {
	case "alert", "alertdialog":
	case "dialog":
		if explicitRole(s, id, "dialog") {
			return ""
		}
	default:
		return ""
	}
	budget := 200
	return strings.Join(dialogText(s, id, &budget), " ")
}

// explicitRole reports whether the element with backendNodeId id has role
// among the tokens of its role attribute.
func explicitRole(s playwright.CDPSession, id int, role string) bool {
	var desc struct {
		Node struct {
			Attributes []string `json:"attributes"`
		} `json:"node"`
	}
	if cdpSend(s, "DOM.describeNode", map[string]any{"backendNodeId": id}, &desc) != nil {
		return false
	}
	for i := 0; i+1 < len(desc.Node.Attributes); i += 2 {
		if desc.Node.Attributes[i] == "role" {
			return slices.Contains(strings.Fields(strings.ToLower(desc.Node.Attributes[i+1])), role)
		}
	}
	return false
}

// dialogText is NVDA's Dialog.getDialogText over Chromium's accessibility
// tree: the text of the dialog's static text, labels, links and read-only
// single-line fields, looking into its layout children (sections,
// paragraphs, groupings, property pages), and skipping text right after a
// grouping and a name the next sibling repeats. Headings, buttons and other
// controls aren't its text. budget caps the nodes read.
func dialogText(s playwright.CDPSession, id int, budget *int) []string {
	children := axChildren(s, id, budget)
	var out []string
	for i, c := range children {
		role, internal := "", ""
		if c.Role != nil {
			if c.Role.Type == "internalRole" {
				internal = c.Role.Value
			} else {
				role = c.Role.Value
			}
		}
		ax := axFromNode(c)
		if ax.State.Disabled {
			continue
		}
		roleOf := func(n cdpAXNode) string {
			if n.Role == nil {
				return ""
			}
			return n.Role.Value
		}
		switch {
		case role == "" && internal != "StaticText" && internal != "LabelText" || role == "generic" || role == "paragraph" || role == "group" || role == "tabpanel":
			out = append(out, dialogText(s, c.BackendNodeID, budget)...)
			continue
		case internal == "StaticText" || internal == "LabelText" || role == "link" || (role == "textbox" && ax.State.ReadOnly && !ax.State.Multiline):
		default:
			continue
		}
		if i > 0 && roleOf(children[i-1]) == "group" {
			continue
		}
		if i > 1 && roleOf(children[i-1]) == "image" && roleOf(children[i-2]) == "group" {
			continue
		}
		name := ""
		if ax.Name != nil {
			name = strings.TrimSpace(*ax.Name)
		}
		if name != "" && i < len(children)-1 {
			next := children[i+1]
			if r := roleOf(next); r != "image" && r != "StaticText" && r != "separator" && r != "button" &&
				next.Name != nil && strings.TrimSpace(next.Name.Value) == name {
				continue
			}
		}
		if role == "link" { // its name, then its text (the same, for most)
			out = appendNonEmptyText(out, name)
		}
		if internal == "StaticText" || internal == "LabelText" || role == "link" {
			out = appendNonEmptyText(out, name)
		} else if ax.Value != nil {
			out = appendNonEmptyText(out, *ax.Value)
		}
	}
	return out
}

func appendNonEmptyText(out []string, s string) []string {
	if s = strings.Join(strings.Fields(s), " "); s != "" {
		out = append(out, s)
	}
	return out
}

// axChildren are the accessibility children of the node with backendNodeId
// id, in order, ignored nodes' children in their place.
func axChildren(s playwright.CDPSession, id int, budget *int) []cdpAXNode {
	if *budget <= 0 || id == 0 {
		return nil
	}
	*budget--
	var rel struct {
		Nodes []cdpAXNode `json:"nodes"`
	}
	if cdpSend(s, "Accessibility.getPartialAXTree", map[string]any{"backendNodeId": id, "fetchRelatives": true}, &rel) != nil {
		return nil
	}
	byID := map[string]cdpAXNode{}
	self := ""
	for _, n := range rel.Nodes {
		byID[n.NodeID] = n
		if n.BackendNodeID == id && self == "" {
			self = n.NodeID
		}
	}
	var out []cdpAXNode
	for _, c := range byID[self].ChildIDs {
		n, ok := byID[c]
		if !ok {
			continue
		}
		if n.Ignored {
			out = append(out, axChildren(s, n.BackendNodeID, budget)...)
			continue
		}
		out = append(out, n)
	}
	return out
}

// axExtras fills in st's properties the session works out from ax's
// relations: Chrome's details-roles for the aria-details targets
// (detailsKinds: "*", "comment", "definition", "doc-endnote",
// "doc-footnote", "popover", each once, sorted), the text of the
// aria-errormessage target while the element is invalid, its aria-actions
// targets (axActions), and whether a link goes to a page the tab has been
// to (its navigation history).
func axExtras(s playwright.CDPSession, ax axInfo, st *preset.AXState) {
	st.Details = append(st.Details, detailsKinds(s, ax.DetailsIDs)...)
	st.Actions = axActions(s, ax.ActionIDs)
	if st.Invalid != nil && len(ax.ErrorIDs) > 0 {
		if obj, err := resolveBackend(s, ax.ErrorIDs[0], ""); err == nil && obj != "" {
			var res struct {
				Result struct {
					Value string `json:"value"`
				} `json:"result"`
			}
			if cdpSend(s, "Runtime.callFunctionOn", map[string]any{
				"objectId": obj, "returnByValue": true,
				"functionDeclaration": `function () { return (this.innerText || this.textContent || '').replace(/\s+/g, ' ').trim(); }`,
			}, &res) == nil && res.Result.Value != "" {
				st.ErrorMessage = &res.Result.Value
			}
		}
	}
	if ax.URL != "" {
		st.Visited = visitedURLs(s)[ax.URL]
	}
}

// axActions are the custom actions Chromium on macOS gives VoiceOver for the
// aria-actions targets with backendDOMNodeIds ids (Chromium's kActionsIds,
// which Blink already keeps to targets that are named, clickable,
// focusable and not ignored, each once): one for each target with a
// non-empty accessible name, named by it, in their order, as
// browser_accessibility_cocoa.mm's accessibilityCustomActions makes them.
func axActions(s playwright.CDPSession, ids []int) []preset.AXAction {
	var out []preset.AXAction
	for _, id := range ids {
		var tree struct {
			Nodes []cdpAXNode `json:"nodes"`
		}
		if cdpSend(s, "Accessibility.getPartialAXTree", map[string]any{"backendNodeId": id, "fetchRelatives": false}, &tree) != nil || len(tree.Nodes) == 0 {
			continue
		}
		if n := tree.Nodes[0]; n.Name != nil && n.Name.Value != "" {
			out = append(out, preset.AXAction{Name: n.Name.Value, NodeID: id})
		}
	}
	return out
}

// detailsKinds is Chrome's details-roles for the aria-details targets
// (backendDOMNodeIds ids), as axExtras says: chromeDetailsRole of each,
// sorted and each once (chromeDetailsRoles).
func detailsKinds(s playwright.CDPSession, ids []int) []string {
	var out []string
	for _, id := range ids {
		var tree struct {
			Nodes []cdpAXNode `json:"nodes"`
		}
		if cdpSend(s, "Accessibility.getPartialAXTree", map[string]any{"backendNodeId": id, "fetchRelatives": false}, &tree) != nil || len(tree.Nodes) == 0 {
			continue
		}
		hasComment := func() bool { return axHasComment(s, tree.Nodes[0]) }
		popup := func() bool {
			obj, err := resolveBackend(s, id, "")
			if err != nil || obj == "" {
				return false
			}
			var res struct {
				Result struct {
					Value bool `json:"value"`
				} `json:"result"`
			}
			return cdpSend(s, "Runtime.callFunctionOn", map[string]any{
				"objectId": obj, "returnByValue": true,
				"functionDeclaration": `function () { return !!(this.hasAttribute && this.hasAttribute('popover')); }`,
			}, &res) == nil && res.Result.Value
		}
		out = append(out, chromeDetailsRole(tree.Nodes[0], hasComment, popup))
	}
	return chromeDetailsRoles(out)
}

// chromeDetailsRole is the details-roles entry Chrome gives an aria-details
// target n (AXPlatformNodeBase::ComputeDetailsRoles): its role for a
// comment, definition, doc-endnote or doc-footnote; "comment" for a group
// or region with a comment within 4 levels (hasComment, see
// descendantHasComment); otherwise "popover" for a popover (popup: Blink's
// kIsPopup, set for an element with a popover attribute), else "*".
func chromeDetailsRole(n cdpAXNode, hasComment, popup func() bool) string {
	r := ""
	if p := ariaRole(n); p != nil {
		r = *p
	}
	switch r {
	case "comment", "definition", "doc-endnote", "doc-footnote":
		return r
	case "group", "region":
		if hasComment() {
			return "comment"
		}
	}
	if popup() {
		return "popover"
	}
	return "*"
}

// chromeDetailsRoles is details-roles from its entries: Chrome puts them in
// a std::set, so sorted, each once ("*" < comment < definition <
// doc-endnote < doc-footnote < popover).
func chromeDetailsRoles(entries []string) []string {
	slices.Sort(entries)
	return slices.Compact(entries)
}

// descendantHasComment is Chrome's DescendantHasComment for node i of b:
// whether i or a node within 4 levels of it (i the first), in its platform
// tree (unignoredChildren), looking at no more than each node's first 8
// children, is a comment (FindDescendantRoleWithMaxDepth).
func descendantHasComment(b *vbuf, i int) bool {
	var find func(n, depth int) bool
	find = func(n, depth int) bool {
		if r := ariaRole(b.nodes[n].ax); r != nil && *r == "comment" {
			return true
		}
		if depth <= 1 {
			return false
		}
		kids := unignoredChildren(b, n)
		for _, c := range kids[:min(len(kids), 8)] {
			if find(c, depth-1) {
				return true
			}
		}
		return false
	}
	return find(i, 4)
}

// axHasComment is descendantHasComment for the node n, fetching only what
// Chrome looks at (FindDescendantRoleWithMaxDepth): n and up to 8 unignored
// children of each node, 4 levels deep, stopping at the first comment. It
// walks the AX tree (flat tree, aria-owns, shadow roots), so it enables the
// Accessibility domain, only for a group or region target, and never disables
// it: disabling drops Blink's AX context, and the next enable rebuilds the
// page's AX state. Detaching the session ends it.
func axHasComment(s playwright.CDPSession, n cdpAXNode) bool {
	// getChildAXNodes only works while the domain is enabled.
	if cdpSend(s, "Accessibility.enable", map[string]any{}, &struct{}{}) != nil {
		return false
	}
	// Node ids belong to the enabled domain: take the node's again.
	var tree struct {
		Nodes []cdpAXNode `json:"nodes"`
	}
	if cdpSend(s, "Accessibility.getPartialAXTree", map[string]any{"backendNodeId": n.BackendNodeID, "fetchRelatives": false}, &tree) != nil || len(tree.Nodes) == 0 {
		return false
	}
	calls := 0
	var find func(n cdpAXNode, depth int) bool
	find = func(n cdpAXNode, depth int) bool {
		if r := ariaRole(n); r != nil && *r == "comment" {
			return true
		}
		if depth <= 1 {
			return false
		}
		for _, c := range axPlatformChildren(s, n, 8, &calls) {
			if find(c, depth-1) {
				return true
			}
		}
		return false
	}
	return find(tree.Nodes[0], 4)
}

// axPlatformChildren are the first max unignored children of n, ignored
// nodes' children in their place (Chrome's platform children), fetched with
// Accessibility.getChildAXNodes: the node's children alone, in AX order,
// never its relatives. Ignored wrappers cost calls, not children; calls
// (shared by the walk) bounds them.
func axPlatformChildren(s playwright.CDPSession, n cdpAXNode, max int, calls *int) []cdpAXNode {
	var out []cdpAXNode
	var walk func(n cdpAXNode)
	walk = func(n cdpAXNode) {
		if len(out) >= max || *calls >= 500 {
			return
		}
		*calls++
		var res struct {
			Nodes []cdpAXNode `json:"nodes"`
		}
		if cdpSend(s, "Accessibility.getChildAXNodes", map[string]any{"id": n.NodeID}, &res) != nil {
			return
		}
		for _, c := range res.Nodes {
			if len(out) >= max {
				return
			}
			if c.Ignored {
				walk(c)
			} else {
				out = append(out, c)
			}
		}
	}
	walk(n)
	return out
}

// visitedURLs are the addresses the tab has been to: its navigation
// history, as Chrome's visited links are (a link Chrome hasn't seen visited
// in another tab counts as unvisited here).
func visitedURLs(s playwright.CDPSession) map[string]bool {
	var h struct {
		Entries []struct {
			URL string `json:"url"`
		} `json:"entries"`
	}
	out := map[string]bool{}
	if cdpSend(s, "Page.getNavigationHistory", map[string]any{}, &h) == nil {
		for _, e := range h.Entries {
			out[e.URL] = true
		}
	}
	return out
}

// callForObject calls fn on the object with id and returns the object id of
// the element it returns, "" when it returns none.
func callForObject(s playwright.CDPSession, id, fn string) (string, error) {
	var res struct {
		Result struct {
			ObjectID string `json:"objectId"`
		} `json:"result"`
	}
	if err := cdpSend(s, "Runtime.callFunctionOn", map[string]any{
		"objectId":            id,
		"functionDeclaration": fn,
	}, &res); err != nil {
		return "", err
	}
	return res.Result.ObjectID, nil
}

// activeDescendantJS finds an element's aria-activedescendant (this is the
// element) the way focusedElementJS does: in the element's own tree first,
// then the document.
const activeDescendantJS = `function () {
  const el = this;
  const id = el.getAttribute('aria-activedescendant');
  if (!id) return null;
  const scope = el.getRootNode && el.getRootNode().getElementById ? el.getRootNode() : document;
  return scope.getElementById(id) || document.getElementById(id);
}`

// controlledJS finds an element's first aria-controls target (this is the
// element) the way activeDescendantJS finds its active descendant: in the
// element's own tree first, then the document.
const controlledJS = `function () {
  const id = (this.getAttribute('aria-controls') || '').trim().split(/\s+/)[0];
  if (!id) return null;
  const scope = this.getRootNode && this.getRootNode().getElementById ? this.getRootNode() : document;
  return scope.getElementById(id) || document.getElementById(id);
}`

// controlledPopup is the popup the element with object id id controls (its
// first aria-controls target), as VoiceOver says it after an editable combo
// box expands (preset.FocusedElement.VoiceOverPopup): its role and name
// from Chromium's accessibility tree and, for a list box, its count of
// options (readOptionCount). nil when there is none, or it is ignored.
func controlledPopup(s playwright.CDPSession, id string) *preset.ContextItem {
	obj, err := callForObject(s, id, controlledJS)
	if err != nil || obj == "" {
		return nil
	}
	ax, err := axNode(s, obj, false)
	if err != nil || ax.State.Ignored || ax.Role == nil {
		return nil
	}
	p := &preset.ContextItem{Role: *ax.Role, ChromeRole: ax.ChromeRole, Name: derefString(ax.Name), State: ax.State}
	if p.Role == "listbox" && ax.NodeID != 0 {
		p.ListItems = readOptionCount(s, ax.NodeID)
	}
	return p
}

// cdpAXNode is the part of a CDP Accessibility.AXNode we read.
// cdpRelatedNodes is a CDP AXValue's related nodes, by backendDOMNodeId.
type cdpRelatedNodes struct {
	RelatedNodes []struct {
		BackendDOMNodeID int `json:"backendDOMNodeId"`
	} `json:"relatedNodes"`
}

// cdpName is a CDP AXNode's name and its sources, in precedence order.
type cdpName struct {
	Value   string          `json:"value"`
	Sources []cdpNameSource `json:"sources"`
}

// cdpNameFrom is where name n comes from, as preset.NameSource's From of
// its first source with a value that isn't superseded ("aria-label",
// "aria-labelledby", "contents", …); "" for none.
func cdpNameFrom(n *cdpName) string {
	if n == nil {
		return ""
	}
	for _, src := range n.Sources {
		if src.Value == nil || src.Superseded {
			continue
		}
		switch {
		case src.Attribute != "":
			return src.Attribute
		case src.NativeSource != "":
			return src.NativeSource
		}
		return src.Type
	}
	return ""
}

type cdpNameSource struct {
	Type         string `json:"type"`
	Attribute    string `json:"attribute"`
	NativeSource string `json:"nativeSource"`
	Superseded   bool   `json:"superseded"`
	Value        *struct {
		Value string `json:"value"`
	} `json:"value"`
	// The elements the name came from: aria-labelledby's targets
	// (attributeValue), a <label>'s or <legend>'s (nativeSourceValue).
	AttributeValue    *cdpRelatedNodes `json:"attributeValue"`
	NativeSourceValue *cdpRelatedNodes `json:"nativeSourceValue"`
}

type cdpAXNode struct {
	NodeID         string   `json:"nodeId"`
	BackendNodeID  int      `json:"backendDOMNodeId"`
	ParentID       string   `json:"parentId"`
	ChildIDs       []string `json:"childIds"`
	Ignored        bool     `json:"ignored"`
	IgnoredReasons []struct {
		Name string `json:"name"`
	} `json:"ignoredReasons"`
	Role *struct {
		Type  string `json:"type"` // "role", or "internalRole" for Chromium's own
		Value string `json:"value"`
	} `json:"role"`
	Name  *cdpName `json:"name"`
	Value *struct {
		Value any `json:"value"` // a string, or a number for e.g. a slider
	} `json:"value"`
	Description *struct {
		Value string `json:"value"`
	} `json:"description"`
	Properties []struct {
		Name  string `json:"name"`
		Value struct {
			Value        any `json:"value"`
			RelatedNodes []struct {
				BackendDOMNodeID int `json:"backendDOMNodeId"`
			} `json:"relatedNodes"` // a relation's targets (details, errormessage, …)
		} `json:"value"`
	} `json:"properties"`
	// image is Chrome's image annotation status and imageRole the role
	// description Chrome on Windows gives an unlabeled image, set in the
	// nodes NVDA's buffer is built from alone (nvdaAnnotateNodes, voimage.go);
	// never in CDP's reply.
	image     preset.VoiceOverImageAnnotation
	imageRole string
}

// axInfo is what we take from an accessibility node. The zero value means no
// node; one left out of the tree a screen reader gets has only State.Ignored
// and State.IgnoredReasons set.
type axInfo struct {
	Role        *string
	Name        *string
	NameSources []preset.NameSource
	Value       *string
	Description *string
	State       preset.AXState
	Context     []preset.ContextItem
	NodeID      int // Chromium's DOM node id (backendDOMNodeId)
	// URL is a link's destination; DetailsIDs and ErrorIDs are the
	// backendDOMNodeIds of its aria-details and aria-errormessage targets,
	// which the session turns into State.Details and State.ErrorMessage.
	URL                  string
	DetailsIDs, ErrorIDs []int
	// ActionIDs are the backendDOMNodeIds of its aria-actions targets as
	// Chromium keeps them (kActionsIds: the "actions" property's related
	// nodes), which the session turns into State.Actions.
	ActionIDs []int
	// DescribedByIDs are the backendDOMNodeIds of its aria-describedby
	// targets (the attribute's or element reflection's), which tell
	// descriptionFrom the description may be theirs.
	DescribedByIDs []int
	ContextIDs     []int // each Context item's backendDOMNodeId
	// ContextDetails are each Context item's aria-details targets'
	// backendDOMNodeIds.
	ContextDetails [][]int
	// DescriptionList is the <dl> right around it with no Context item
	// between (axContextNodes): FocusedElement.VoiceOverDescriptionList.
	DescriptionList *preset.ContextItem
	// ChromeRole is Chromium's internal role when Role stands in for one
	// (see internalRoleARIA).
	ChromeRole string
}

// axFromNode picks the role, name, name sources, value, description and states
// out of n. Only sources that had a value are kept, once each, in Chromium's
// (precedence) order. A numeric value (a slider, a spinbutton) is written out
// plainly.
func axFromNode(n cdpAXNode) axInfo {
	if n.Ignored {
		st := preset.AXState{Ignored: true}
		for _, r := range n.IgnoredReasons {
			st.IgnoredReasons = append(st.IgnoredReasons, r.Name)
		}
		return axInfo{State: st, NodeID: n.BackendNodeID}
	}
	ax := axInfo{NodeID: n.BackendNodeID}
	ax.Role = ariaRole(n)
	if n.Value != nil {
		switch v := n.Value.Value.(type) {
		case string:
			ax.Value = &v
		case float64:
			s := strconv.FormatFloat(v, 'f', -1, 64)
			ax.Value = &s
		}
	}
	if n.Description != nil && n.Description.Value != "" {
		ax.Description = &n.Description.Value
	}
	ax.State = axState(n)
	axRelations(n, &ax)
	if n.Role != nil && n.Role.Type == "internalRole" {
		ax.ChromeRole = n.Role.Value
	}
	if n.Name == nil {
		return ax
	}
	ax.Name = &n.Name.Value
	seen := map[preset.NameSource]bool{}
	for _, src := range n.Name.Sources {
		if src.Value == nil {
			continue
		}
		ns := preset.NameSource{From: src.Attribute, Value: src.Value.Value, Superseded: src.Superseded}
		if ns.From == "" {
			ns.From = src.NativeSource
		}
		if ns.From == "" {
			ns.From = src.Type
		}
		key := preset.NameSource{From: ns.From, Value: ns.Value}
		if seen[key] {
			continue
		}
		seen[key] = true
		ax.NameSources = append(ax.NameSources, ns)
	}
	// The placeholder is its own property only when the name came from
	// elsewhere: Chromium doesn't expose it twice.
	named := false
	for _, ns := range ax.NameSources {
		if ns.From == "placeholder" || ns.From == "aria-placeholder" {
			if named && ns.Value != "" {
				v := ns.Value
				ax.State.Placeholder = &v
			}
			break
		}
		named = named || !ns.Superseded
	}
	return ax
}

// axRelations fills in what axFromNode leaves to the session: n's link
// destination and its aria-details / aria-errormessage / aria-describedby
// targets.
func axRelations(n cdpAXNode, ax *axInfo) {
	for _, p := range n.Properties {
		var ids []int
		for _, r := range p.Value.RelatedNodes {
			if r.BackendDOMNodeID != 0 {
				ids = append(ids, r.BackendDOMNodeID)
			}
		}
		switch p.Name {
		case "url":
			ax.URL, _ = p.Value.Value.(string)
		case "details":
			ax.DetailsIDs = ids
		case "errormessage":
			ax.ErrorIDs = ids
		case "actions":
			ax.ActionIDs = ids
		case "describedby":
			ax.DescribedByIDs = ids
		}
	}
}

// internalRoleARIA maps the internal roles Chromium gives some elements (no
// ARIA role, Chromium's own name instead) to the ARIA role reported in their
// place. The date and time inputs, which take typed text, become "textbox"
// (as Playwright's role computation has them); <summary> and the colour
// input, which act as buttons from the keyboard (toggle open, open a
// picker), become "button". The others have no corresponding ARIA role (per
// HTML-AAM) and become "generic", as every other element's internal role
// does (ariaRole); they are listed because the browse mode buffers give
// them "generic" too, unlike the fallback (noBrowseRole), and wording
// there keys on it.
// MathMLMath is "math" (HTML-AAM maps <math> to it); the buffers still keep
// it without a role (noBrowseRole).
var internalRoleARIA = map[string]string{
	"Date":               "textbox", // <input type=date>
	"DateTime":           "textbox", // <input type=datetime-local|month|week>
	"InputTime":          "textbox", // <input type=time>
	"ColorWell":          "button",  // <input type=color>
	"DisclosureTriangle": "button",  // <summary>
	"MathMLMath":         "math",    // <math> (HTML-AAM: the math role)
	"LabelText":          "generic", // <label>
	"Abbr":               "generic", // <abbr>
	"Video":              "generic", // <video>
	"Audio":              "generic", // <audio>
	"Canvas":             "generic", // <canvas>
	"Iframe":             "generic", // <iframe>
	"PluginObject":       "generic", // <object>
	"EmbeddedObject":     "generic", // <embed>
}

// internalNonElementRoles are the internal roles of Chromium's nodes that
// aren't elements: text, a line break, a list item's marker and the
// document. They have no ARIA role, not even "generic".
var internalNonElementRoles = map[string]bool{
	"StaticText": true, "InlineTextBox": true, "LineBreak": true, "ListMarker": true, "RootWebArea": true,
}

// ariaRole is n's role as an ARIA role: Chromium's role when it is one,
// otherwise its internal role mapped by internalRoleARIA, "generic" for any
// other internal role of an element (<dl>, <legend>, <figcaption>, <ruby>,
// …: Chromium's InternalRoleToAriaRole maps none of them to an ARIA role),
// and nil for a node that isn't an element (internalNonElementRoles).
func ariaRole(n cdpAXNode) *string {
	if n.Role == nil || n.Role.Value == "" {
		return nil
	}
	if n.Role.Type != "internalRole" {
		return &n.Role.Value
	}
	if r, ok := internalRoleARIA[n.Role.Value]; ok {
		return &r
	}
	if internalNonElementRoles[n.Role.Value] {
		return nil
	}
	r := "generic"
	return &r
}

// noBrowseRole reports whether n is one of the roles the browse buffers keep
// without a role: the "generic" fallback (an internal role not in
// internalRoleARIA) and <math> (MathMLMath, which ariaRole maps to "math").
func noBrowseRole(n cdpAXNode) bool {
	if n.Role == nil || n.Role.Type != "internalRole" || n.Role.Value == "" || internalNonElementRoles[n.Role.Value] {
		return false
	}
	if n.Role.Value == "MathMLMath" {
		// "math" is reported for it, but the browse buffers model it on the
		// internal role, so it stays out of them like the fallback.
		return true
	}
	_, ok := internalRoleARIA[n.Role.Value]
	return !ok
}

// axState reads the states and properties we report out of n's property
// list. Properties Chromium leaves out stay unset; so do "false" for invalid
// and an empty valuetext. Properties a screen reader doesn't announce
// (focusable, editable, settable, live, …) are skipped.
func axState(n cdpAXNode) preset.AXState {
	var st preset.AXState
	for _, p := range n.Properties {
		v := p.Value.Value
		str, isStr := v.(string)
		b, isBool := v.(bool)
		num, isNum := v.(float64)
		switch p.Name {
		case "checked":
			if isStr {
				st.Checked = &str
			}
		case "pressed":
			if isStr {
				st.Pressed = &str
			}
		case "selected":
			if isBool {
				st.Selected = &b
			}
		case "expanded":
			if isBool {
				st.Expanded = &b
			}
		case "disabled":
			st.Disabled = isBool && b
		case "readonly":
			st.ReadOnly = isBool && b
		case "required":
			st.Required = isBool && b
		case "invalid":
			if isStr && str != "false" {
				st.Invalid = &str
			}
		case "level":
			if isNum {
				l := int(num)
				st.Level = &l
			}
		case "hasPopup":
			if isStr && str != "false" {
				st.HasPopup = &str
			}
		case "multiselectable":
			st.Multiselectable = isBool && b
		case "busy":
			// CDP gives it as the number 1, typed boolean.
			st.Busy = isBool && b || isNum && num != 0
		case "orientation":
			if isStr {
				st.Orientation = &str
			}
		case "valuemin":
			if isNum {
				st.ValueMin = &num
			}
		case "valuemax":
			if isNum {
				st.ValueMax = &num
			}
		case "valuetext":
			if isStr && str != "" {
				st.ValueText = &str
			}
		case "autocomplete":
			if isStr && str != "none" {
				st.Autocomplete = &str
			}
		case "keyshortcuts":
			if isStr && str != "" {
				st.KeyShortcuts = &str
			}
		case "roledescription":
			if isStr && str != "" {
				st.RoleDescription = &str
			}
		case "modal":
			st.Modal = isBool && b
		case "multiline":
			st.Multiline = isBool && b
			st.SingleLine = isBool && !b
		case "editable":
			st.Editable = isStr && str != "" && str != "false"
		}
	}
	// Blink's kComboBoxGrouping (ax_object.cc, ShouldUseComboboxMenuButtonRole):
	// a combobox that is not a text field, a <select> or a button, and can't take
	// focus. CDP reports it as a plain combobox, so tell it by that.
	if n.Role != nil && n.Role.Type == "role" && n.Role.Value == "combobox" &&
		!axBool(n, "focusable") && !st.Editable {
		st.ComboGrouping = true
	}
	// Chrome on Windows' role description for an unlabeled image (NVDA's
	// buffer alone, nvdaAnnotateNodes), over an aria-roledescription.
	if n.imageRole != "" {
		role := n.imageRole
		st.RoleDescription = &role
	}
	return st
}

// axContext walks from the node with id up through its ancestors in nodes and
// returns the ones a screen reader may announce as context, outermost first:
// not ignored, not a generic wrapper or role "none", and not one of
// Chromium's internal roles (which include the document root).
func axContext(nodes []cdpAXNode, id string) []preset.ContextItem {
	ctx, _, _, _ := axContextNodes(nodes, id)
	return ctx
}

// axContextNodes is axContext with each item's backendDOMNodeId, and the
// backendDOMNodeIds of each one's aria-details targets. A <dl> (Chromium's
// internal DescriptionList) isn't an item: it is given to the nearest item
// inside it as its ContextItem.VoiceOverDescriptionList, or returned as own
// when there is none (the <dl> right around the node).
func axContextNodes(nodes []cdpAXNode, id string) (ctx []preset.ContextItem, ids []int, details [][]int, own *preset.ContextItem) {
	byID := make(map[string]cdpAXNode, len(nodes))
	for _, n := range nodes {
		byID[n.NodeID] = n
	}
	seen := map[string]bool{id: true}
	for n, ok := byID[byID[id].ParentID]; ok && !seen[n.NodeID]; n, ok = byID[n.ParentID] {
		seen[n.NodeID] = true
		if !n.Ignored && n.Role != nil && n.Role.Type == "internalRole" && n.Role.Value == "DescriptionList" {
			dl := &preset.ContextItem{ChromeRole: "DescriptionList", NodeID: n.BackendNodeID}
			if n.Name != nil {
				dl.Name = n.Name.Value
			}
			switch {
			case len(ctx) == 0 && own == nil:
				own = dl
			case len(ctx) > 0 && ctx[len(ctx)-1].VoiceOverDescriptionList == nil:
				ctx[len(ctx)-1].VoiceOverDescriptionList = dl
			}
			continue
		}
		if n.Ignored || n.Role == nil || n.Role.Type != "role" || n.Role.Value == "generic" || n.Role.Value == "none" {
			continue
		}
		item := preset.ContextItem{Role: n.Role.Value}
		if n.Name != nil {
			item.Name = n.Name.Value
			item.NameFrom = cdpNameFrom(n.Name)
		}
		if n.Description != nil {
			item.Description = n.Description.Value
		}
		item.State = axState(n)
		item.Focusable = axBool(n, "focusable")
		var rel axInfo
		axRelations(n, &rel)
		ctx = append(ctx, item)
		ids = append(ids, n.BackendNodeID)
		details = append(details, rel.DetailsIDs)
	}
	slices.Reverse(ctx)
	slices.Reverse(ids)
	slices.Reverse(details)
	return ctx, ids, details, own
}

// isNativeImageMap reports whether an element with this node name and
// attributes is a native <img> without an ARIA role of img or image. Only
// that keeps its children on Windows (AXNode::IsLeaf makes an ARIA img a
// leaf), so only it is Chromium's IA2_ROLE_IMAGE_MAP (IsImageWithMap).
func isNativeImageMap(nodeName string, attrs []string) bool {
	if !strings.EqualFold(nodeName, "img") {
		return false
	}
	for i := 0; i+1 < len(attrs); i += 2 {
		if strings.EqualFold(attrs[i], "role") {
			if r := strings.Fields(strings.ToLower(attrs[i+1])); len(r) > 0 && (r[0] == "img" || r[0] == "image") {
				return false
			}
		}
	}
	return true
}

// nativeImageMap is isNativeImageMap for the element with backendDOMNodeId id.
func nativeImageMap(s playwright.CDPSession, id int) bool {
	var desc struct {
		Node struct {
			NodeName   string   `json:"nodeName"`
			Attributes []string `json:"attributes"`
		} `json:"node"`
	}
	if id == 0 || cdpSend(s, "DOM.describeNode", map[string]any{"backendNodeId": id}, &desc) != nil {
		return false
	}
	return isNativeImageMap(desc.Node.NodeName, desc.Node.Attributes)
}

// hasChildNodes reports whether the element with object id id has a DOM
// child, a white space text node among them: for a <canvas>, Blink's
// CanvasHasFallbackContent (preset.AXState's CanvasFallback). DOM.describeNode's
// childNodeCount leaves white space text out, so the DOM is asked.
func hasChildNodes(s playwright.CDPSession, id string) bool {
	var res struct {
		Result struct {
			Value bool `json:"value"`
		} `json:"result"`
	}
	if cdpSend(s, "Runtime.callFunctionOn", map[string]any{
		"objectId":            id,
		"functionDeclaration": "function () { return this.hasChildNodes(); }",
		"returnByValue":       true,
	}, &res) != nil {
		return false
	}
	return res.Result.Value
}

// axHasChild reports whether the node with id has a child in nodes that
// isn't ignored.
func axHasChild(nodes []cdpAXNode, id string) bool {
	byID := make(map[string]cdpAXNode, len(nodes))
	for _, n := range nodes {
		byID[n.NodeID] = n
	}
	for _, c := range byID[id].ChildIDs {
		if n, ok := byID[c]; ok && !n.Ignored {
			return true
		}
	}
	return false
}

// axNode returns what the node in Chromium's accessibility tree of the
// element with object id id says. With withContext, it also fetches the
// node's ancestors for axInfo.Context.
func axNode(s playwright.CDPSession, id string, withContext bool) (axInfo, error) {
	var tree struct {
		Nodes []cdpAXNode `json:"nodes"`
	}
	if err := cdpSend(s, "Accessibility.getPartialAXTree", map[string]any{
		"objectId":       id,
		"fetchRelatives": false,
	}, &tree); err != nil {
		return axInfo{}, err
	}
	if len(tree.Nodes) == 0 {
		return axInfo{}, nil
	}
	ax := axFromNode(tree.Nodes[0])
	if ax.ChromeRole == "Canvas" {
		ax.State.CanvasFallback = hasChildNodes(s, id)
	}
	if !withContext || ax.State.Ignored {
		return ax, nil
	}
	// Fetched separately: with relatives, which node is the requested one
	// isn't specified, so it is found by the id from the call above.
	var rel struct {
		Nodes []cdpAXNode `json:"nodes"`
	}
	if err := cdpSend(s, "Accessibility.getPartialAXTree", map[string]any{
		"objectId":       id,
		"fetchRelatives": true,
	}, &rel); err != nil {
		return axInfo{}, err
	}
	ax.Context, ax.ContextIDs, ax.ContextDetails, ax.DescriptionList = axContextNodes(rel.Nodes, tree.Nodes[0].NodeID)
	// A focused <img> with a <map>, which has its area links as children:
	// Chromium's IA2_ROLE_IMAGE_MAP (IsImageWithMap).
	if ax.Role != nil && (*ax.Role == "image" || *ax.Role == "img") {
		ax.State.ImageMap = axHasChild(rel.Nodes, tree.Nodes[0].NodeID) && nativeImageMap(s, tree.Nodes[0].BackendNodeID)
	}
	return ax, nil
}

// cdpSend sends a CDP command and decodes its result into out.
func cdpSend(s playwright.CDPSession, method string, params map[string]any, out any) error {
	res, err := s.Send(method, params)
	if err != nil {
		return fmt.Errorf("%s: %w", method, err)
	}
	data, err := json.Marshal(res)
	if err != nil {
		return fmt.Errorf("%s: %w", method, err)
	}
	if err := json.Unmarshal(data, out); err != nil {
		return fmt.Errorf("%s: %w", method, err)
	}
	return nil
}

// focusedElementJS reads what Chromium's accessibility tree doesn't give us
// (the role, name, value, states and properties come from there, see addAX)
// off the element it is called on (this; null for the body or the document
// element): text skips hidden subtrees and uses descendants' aria-label / img
// alt; inline elements join without spaces; required stands in for the
// tree's when it leaves it out; the position in a set is counted; only the
// aria-* attributes no other field covers are kept; composite widgets (grid,
// listbox, menu, …) report their aria-activedescendant instead of their own
// content. A field is included only when its source is present, so "" stays
// distinct from absent.
const focusedElementJS = `function () {
  const el = this;
  if (!el || el.nodeType !== Node.ELEMENT_NODE || el === document.body || el === document.documentElement) return null;

  const COMPOSITE = new Set(['grid', 'treegrid', 'listbox', 'menu', 'menubar', 'tree', 'tablist', 'radiogroup']);
  const MAX = 500;

  const isHidden = (n) => {
    if (n.getAttribute('aria-hidden') === 'true' || n.hidden) return true;
    const cs = window.getComputedStyle(n);
    return cs.display === 'none' || cs.visibility === 'hidden';
  };
  const isInline = (n) => {
    const d = window.getComputedStyle(n).display;
    return d === 'inline' || d === 'contents';
  };
  const srText = (root) => {
    const parts = [];
    const walk = (n, isRoot) => {
      if (n.nodeType === Node.TEXT_NODE) { parts.push(n.data); return; }
      if (n.nodeType !== Node.ELEMENT_NODE) return;
      if (!isRoot && isHidden(n)) return;
      if (!isRoot) {
        const label = n.getAttribute('aria-label');
        if (label && label.trim()) { parts.push(' ' + label + ' '); return; }
        if (n.tagName === 'IMG') { const alt = n.getAttribute('alt'); if (alt) parts.push(' ' + alt + ' '); return; }
        if (n.tagName === 'BR') { parts.push(' '); return; }
      }
      const sep = isRoot || isInline(n) ? '' : ' ';
      parts.push(sep);
      for (const c of n.childNodes) walk(c, false);
      parts.push(sep);
    };
    walk(root, true);
    return parts.join('').replace(/\s+/g, ' ').trim().slice(0, MAX);
  };

  const scope = el.getRootNode && el.getRootNode().getElementById ? el.getRootNode() : document;
  const byId = (id) => scope.getElementById(id) || document.getElementById(id);
  // describedFrom notes in o what descriptionFrom needs of n from the DOM:
  // its title, and whether it is a <fieldset> (its aria-describedby
  // targets are the tree's describedby relation, addAX).
  const describedFrom = (n, o) => {
    if (n.getAttribute('title')) o.title = n.getAttribute('title');
    if (n.tagName === 'FIELDSET') o.fieldset = true;
  };
  // domRole notes in o what preset.AXState's InputType, DetailsElement,
  // SelectElement and AccessKey take from the DOM, which Chromium gives
  // VoiceOver: an <input>'s type attribute (lower case) and whether n is a
  // <details> or a <select>, which it words some roles by, and its
  // accesskey attribute (trimmed), its AXAccessKey; and what its read-only
  // state is worked out from (readOnlyDOM in Go).
  const domRole = (n, o) => {
    if (n.tagName === 'INPUT') {
      const t = (n.getAttribute('type') || '').trim().toLowerCase();
      if (t) o.inputType = t;
    }
    if (n.tagName === 'DETAILS') o.detailsElement = true;
    if (n.tagName === 'SELECT') o.selectElement = true;
    if (n.tagName === 'INPUT' || n.tagName === 'TEXTAREA') o.textField = true;
    const k = (n.getAttribute('accesskey') || '').trim();
    if (k) o.accessKey = k;
    // aria-braillelabel and aria-brailleroledescription as they are, which
    // Chromium gives VoiceOver for braille alone (vobraille.go).
    const bl = n.getAttribute('aria-braillelabel');
    if (bl) o.brailleLabel = bl;
    const brd = n.getAttribute('aria-brailleroledescription');
    if (brd) o.brailleRoleDescription = brd;
    // What Blink's Restriction reads to tell whether n is read only, which
    // the tree leaves out for most roles (readOnlyDOM in Go).
    o.tag = n.tagName.toLowerCase();
    if (n.hasAttribute('readonly')) o.readonlyAttr = true;
    if (n.hasAttribute('aria-readonly')) o.ariaReadOnly = n.getAttribute('aria-readonly');
    if (n.hasAttribute('contenteditable')) o.contentEditable = n.getAttribute('contenteditable');
  };
  // aria-* attributes another field already covers: the name and its sources,
  // the value, the states and properties from the accessibility tree (incl.
  // ignored, which is what aria-hidden does when it takes effect),
  // the description and activeDescendant (and current, details, errorMessage
  // and placeholder, see addAX). The rest (aria-valuetext,
  // aria-setsize, aria-controls, …) the tree doesn't report, so they stay.
  const COVERED = new Set([
    'aria-label', 'aria-labelledby', 'aria-describedby', 'aria-activedescendant',
    'aria-valuenow', 'aria-checked', 'aria-pressed', 'aria-selected', 'aria-expanded',
    'aria-disabled', 'aria-readonly', 'aria-required', 'aria-invalid', 'aria-level',
    'aria-haspopup', 'aria-multiselectable', 'aria-orientation', 'aria-valuemin',
    'aria-valuemax', 'aria-autocomplete', 'aria-keyshortcuts', 'aria-roledescription',
    'aria-modal', 'aria-hidden', 'aria-description', 'aria-posinset', 'aria-setsize',
    'aria-current', 'aria-details', 'aria-errormessage', 'aria-placeholder', 'aria-sort',
  ]);
  // attrOf is n's attribute a as Chromium reads aria-current and aria-sort:
  // the content attribute, else what a custom element set through its
  // ElementInternals (internals.ariaCurrent), which the announcer's page
  // side notes (its aria), so only while announcing.
  const attrOf = (n, a) => {
    const an = window.__aclioAnnouncer;
    return an && an.aria ? an.aria(n, a) : n.getAttribute(a);
  };
  // aria-sort as Chromium reads it (ariaSort in Go): kept for a header only
  // (headerSort).
  const sortOf = (n) => {
    const v = (attrOf(n, 'aria-sort') || '').trim().toLowerCase();
    if (!v || v === 'none') return undefined;
    return v === 'ascending' || v === 'descending' ? v : 'other';
  };
  // aria-current as Chromium reads it: one of its tokens, true for any other
  // value but false.
  const currentOf = (n) => {
    const v = (attrOf(n, 'aria-current') || '').trim().toLowerCase();
    if (!v || v === 'false') return undefined;
    return ['page', 'step', 'location', 'date', 'time'].includes(v) ? v : 'true';
  };
  // VoiceOver's position in a set ("2 of 5"), which the accessibility tree
  // CDP gives doesn't have. Chromium gives VoiceOver its own numbers
  // (AXARIAPosInSet / AXARIASetSize) only for an item with aria-posinset or
  // aria-setsize, whose raw values are noted here for focusedOf to put
  // Chromium's ordered set computation (orderedset.go, NVDA's numbers) in
  // place of the count (ariaPosition). Otherwise VoiceOver counts the
  // children itself, which is counted here from the DOM: radios sharing a
  // name in the same form, or visible siblings with the same role (a <dl>'s
  // terms among its definitions, through the <div>s that may group them;
  // only a <dt> of a <dl>, with or without a role, has one, not an inline
  // role="term"). A menu item whose parent is a menu counts among the
  // menu's visible children that are menu items (of any kind) or
  // separators: real VoiceOver with Chrome counts the separators too
  // (measured on macOS 26.7.3 and 27.2.1: a menu of 5 menu items and 2
  // separators says "Export collapsed submenu (3 of 7)" for the item after
  // the first separator), though Blink gives a role="separator" the
  // splitter role (AXSplitter), not a menu item's. An <hr> with no role is
  // the same splitter in Blink (kSplitter), so it counts too. Separators in
  // a menu bar or in a group inside a menu weren't measured, so those
  // keep the same-role count. Chromium's ordered set
  // computation (NVDA's numbers) leaves separators out.
  //
  // A list box's or menu's groups are among the children VoiceOver counts:
  // an option or menu item directly in one that holds groups counts among
  // its items and groups (a menu's separators too), "All time (1 of 3)" for
  // an option before two groups; an option or menu item in a group whose
  // parent is a list box or menu has no position of its own, its group
  // being the row VoiceOver numbers ("YEAR group (2 of 3)"), whose place
  // among those children is noted as voGroupPos of voGroupSize. Recorded
  // with real VoiceOver and Chrome on macOS 26.7.3 and 27.2.1; groups
  // nested deeper, and separators in a grouped menu, weren't measured.
  const MENU_ITEM_ROLES = new Set(['menuitem', 'menuitemcheckbox', 'menuitemradio']);
  const SET_ROLES = new Set(['radio', 'option', 'tab', 'menuitem', 'menuitemcheckbox', 'menuitemradio', 'treeitem', 'listitem']);
  const roleOf = (n) => {
    const r = (n.getAttribute('role') || '').trim().split(/\s+/)[0];
    if (r) return r;
    if (n.tagName === 'LI') return 'listitem';
    if (n.tagName === 'OPTION') return 'option';
    if (n.tagName === 'DT') return 'term';
    if (n.tagName === 'INPUT' && n.type === 'radio') return 'radio';
    return '';
  };
  // Elements without a role, or with role presentation, none or generic (a
  // wrapper <div>), are looked through, as the accessibility tree leaves them
  // out.
  const PASS_THROUGH = new Set(['', 'presentation', 'none', 'generic']);
  const rowsOf = (p) => {
    const lb = roleOf(p) === 'listbox';
    const out = [];
    const walk = (e) => {
      for (const c of e.children) {
        if (isHidden(c)) continue;
        const r = roleOf(c);
        if (r === 'group' || (lb ? r === 'option'
          : MENU_ITEM_ROLES.has(r) || r === 'separator' || (c.tagName === 'HR' && !c.getAttribute('role')))) out.push(c);
        else if (PASS_THROUGH.has(r)) walk(c);
      }
    };
    walk(p);
    return out;
  };
  // The nearest ancestor of n not in PASS_THROUGH.
  const roledParent = (n) => {
    let p = n.parentElement;
    while (p && PASS_THROUGH.has(roleOf(p))) p = p.parentElement;
    return p;
  };
  const LIST_PARENTS = new Set(['listbox', 'menu']);
  // focused: n is the focused element, not an active descendant, whose
  // group isn't said (not measured): that keeps the count among its
  // same-role siblings.
  const addPos = (n, o, focused) => {
    const role = roleOf(n);
    const parent = roledParent(n);
    const row = role === 'option' || MENU_ITEM_ROLES.has(role);
    const gp = focused && row && parent && roleOf(parent) === 'group' ? roledParent(parent) : null;
    const group = gp && LIST_PARENTS.has(roleOf(gp)) ? parent : null;
    let set = null;
    if (group) {
      const rows = rowsOf(gp);
      const i = rows.indexOf(group);
      if (i >= 0) { o.voGroupPos = i + 1; o.voGroupSize = rows.length; }
    } else if (focused && row && parent && LIST_PARENTS.has(roleOf(parent)) && rowsOf(parent).some((c) => roleOf(c) === 'group')) {
      set = rowsOf(parent);
    } else if (n.tagName === 'INPUT' && n.type === 'radio' && n.name) {
      const root = n.form || n.getRootNode();
      set = Array.from(root.querySelectorAll('input[type="radio"]'))
        .filter((r) => r.name === n.name && r.form === n.form && !isHidden(r));
    } else if (n.tagName === 'DT' && n.closest('dl')) {
      const dl = n.closest('dl');
      set = Array.from(dl.querySelectorAll(':scope > dt, :scope > div > dt'))
        .filter((c) => !isHidden(c));
    } else if (MENU_ITEM_ROLES.has(role) && n.parentElement && roleOf(n.parentElement) === 'menu') {
      set = Array.from(n.parentElement.children)
        .filter((c) => (MENU_ITEM_ROLES.has(roleOf(c)) || roleOf(c) === 'separator' || (c.tagName === 'HR' && !c.getAttribute('role'))) && !isHidden(c));
    } else if (SET_ROLES.has(role) && n.parentElement) {
      set = Array.from(n.parentElement.children).filter((c) => roleOf(c) === role && !isHidden(c));
    }
    if (n.hasAttribute('aria-posinset')) o.ariaPosInSet = n.getAttribute('aria-posinset');
    if (n.hasAttribute('aria-setsize')) o.ariaSetSize = n.getAttribute('aria-setsize');
    const ap = parseInt(n.getAttribute('aria-posinset'), 10);
    const as = parseInt(n.getAttribute('aria-setsize'), 10);
    const i = set ? set.indexOf(n) : -1;
    const pos = ap > 0 ? ap : i + 1;
    const size = as > 0 ? as : set ? set.length : 0;
    if (pos > 0 && size > 0) { o.posInSet = pos; o.setSize = size; }
  };
  const ariaOf = (n) => {
    const aria = {};
    for (const a of n.attributes) if (a.name.startsWith('aria-') && !COVERED.has(a.name)) aria[a.name] = a.value;
    return Object.keys(aria).length ? aria : null;
  };

  const out = {};
  // A list-style <select> has no value in the accessibility tree (a
  // drop-down's value is its selected text), so its selection is read here.
  if (el.tagName === 'SELECT' && (el.multiple || el.size > 1)) {
    out.selectedText = Array.from(el.selectedOptions).map((o) => o.label.trim()).join(', ').slice(0, MAX);
  }

  const role = (el.getAttribute('role') || '').trim().toLowerCase();
  // A <select>'s options are not its text: value / selectedText say what is
  // chosen.
  if (!COMPOSITE.has(role) && el.tagName !== 'SELECT') {
    const text = srText(el);
    if (text) out.text = text;
  }
  // Chromium's accessibility tree leaves required out for some controls (e.g.
  // a required checkbox); this stands in for it then (see addAX). Only for a
  // native control Blink takes required on (IsRequiredFormControl: <select>,
  // <textarea>, an <input> whose type supports it): aria-required, and
  // required on a range or a button-like input, are Chromium's to expose, and
  // CDP already says what it exposes.
  const NO_REQUIRED = new Set(['hidden', 'range', 'color', 'button', 'submit', 'reset', 'image']);
  if (el.required === true && (el.tagName === 'SELECT' || el.tagName === 'TEXTAREA' ||
      el.tagName === 'INPUT' && !NO_REQUIRED.has(el.type))) out.required = true;
  // What the accessibility tree CDP gives doesn't carry: aria-current, and
  // a password field's protected state (see addAX).
  if (currentOf(el)) out.current = currentOf(el);
  if (sortOf(el)) out.sort = sortOf(el);
  if (el.tagName === 'INPUT' && el.type === 'password') out.protected = true;
  // What Chromium words some roles to VoiceOver by (see domRole).
  domRole(el, out);
  // Whether focus is inside the shadow roots it hosts (addComponentFocus).
  out.shadowInner = (() => {
    const a = window.__aclioAnnouncer;
    if (a && a.inner) return !!a.inner(el);
    let x = el;
    while (x && x.shadowRoot && x.shadowRoot.activeElement) x = x.shadowRoot.activeElement;
    return x !== el;
  })();
  // Its aria-description, to tell whether the description is it (see
  // descriptionFromAria).
  if (el.getAttribute('aria-description')) out.ariaDescription = el.getAttribute('aria-description');
  // And what tells its other sources apart (see descriptionFrom).
  describedFrom(el, out);
  // An editable field's text at the caret, as NVDA reads it on focus
  // (getObjectSpeech's text content): what is selected, else the caret's
  // line (a contenteditable's: the text of its block, as plain text).
  try {
    if ((el instanceof HTMLInputElement && typeof el.selectionStart === 'number') || el instanceof HTMLTextAreaElement) {
      const v = el.type === 'password' ? '•'.repeat(el.value.length) : el.value;
      const s = el.selectionStart, e = el.selectionEnd;
      if (e > s) out.caret = { selected: v.slice(s, e).slice(0, MAX) };
      else {
        const start = v.lastIndexOf('\n', s - 1) + 1, end = v.indexOf('\n', s);
        out.caret = { line: v.slice(start, end < 0 ? v.length : end).slice(0, MAX) };
      }
    } else if (el.isContentEditable) {
      const sel = getSelection();
      if (sel && sel.rangeCount && el.contains(sel.focusNode)) {
        const t = sel.toString();
        // Its line is read with its fields by the session (rich).
        out.caret = t.trim() ? { selected: t.slice(0, MAX), rich: true } : { rich: true };
      }
    }
  } catch (e) {}
  addPos(el, out, true);
  const aria = ariaOf(el);
  if (aria) out.aria = aria;

  const adId = el.getAttribute('aria-activedescendant');
  if (adId) {
    const ad = byId(adId);
    if (!ad) {
      out.activeDescendant = { missing: true };
    } else {
      const a = {};
      const t = srText(ad); if (t) a.text = t;
      if (currentOf(ad)) a.current = currentOf(ad);
      if (sortOf(ad)) a.sort = sortOf(ad);
      if (ad.getAttribute('aria-description')) a.ariaDescription = ad.getAttribute('aria-description');
      describedFrom(ad, a);
      domRole(ad, a);
      addPos(ad, a, false);
      const aa = ariaOf(ad); if (aa) a.aria = aa;
      out.activeDescendant = a;
    }
  }
  return out;
}`

// contextAriaDescriptions marks each item of ctx (with backendDOMNodeIds
// ids) whose description is its aria-description (see
// descriptionFromAria), read from its attributes.
func contextAriaDescriptions(s playwright.CDPSession, ctx []preset.ContextItem, ids []int) {
	for i := range ctx {
		if ctx[i].Description == "" || i >= len(ids) || ids[i] == 0 {
			continue
		}
		var desc struct {
			Node struct {
				Attributes []string `json:"attributes"`
			} `json:"node"`
		}
		if cdpSend(s, "DOM.describeNode", map[string]any{"backendNodeId": ids[i]}, &desc) != nil {
			continue
		}
		for j := 0; j+1 < len(desc.Node.Attributes); j += 2 {
			if strings.EqualFold(desc.Node.Attributes[j], "aria-description") {
				ctx[i].DescriptionFromAria = descriptionFromAria(ctx[i].Description, collapseSpace(desc.Node.Attributes[j+1]))
			}
		}
	}
}

// nativeComboHost reports whether an element with this tag, <input> type and
// <select>-ness is one Blink's ShouldUseComboboxMenuButtonRole never makes a
// kComboBoxGrouping of: a <select>, a <button> or an <input> of a button type.
// It is these, not being disabled, that keep a role=combobox from the wrapper.
func nativeComboHost(tag, inputType string, selectElement bool) bool {
	if selectElement || tag == "button" {
		return true
	}
	if tag == "input" {
		switch inputType {
		case "button", "submit", "reset", "image":
			return true
		}
	}
	return false
}
