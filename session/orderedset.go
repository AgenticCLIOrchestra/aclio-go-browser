package session

import (
	"slices"
	"strconv"
	"strings"
	"unicode"

	"github.com/mxschmitt/playwright-go"
)

// The position NVDA speaks ("2 of 5") is IAccessible2's groupPosition,
// which Chromium fills from AXTree::GetPosInSet / GetSetSize: its ordered
// set computation over its accessibility tree (ui/accessibility/ax_tree.cc
// PopulateOrderedSetItemsMap, RecursivelyPopulateOrderedSetItemsMap,
// ComputeSetSizePosInSetAndCacheHelper; ax_node.cc GetOrderedSet,
// SetRoleMatchesItemRole, IsIgnoredContainerForOrderedSet). The tree CDP
// gives has no position, so it is worked out here the same way, over the
// tree CDP gives and the DOM's aria-posinset / aria-setsize. VoiceOver
// (FocusedElement.PosInSet / SetSize) gets the same numbers from Chromium
// (AXARIAPosInSet / AXARIASetSize) only for an item with aria-posinset or
// aria-setsize (ariaPosition in snapshot.go); for any other it counts the
// items itself, which is counted from the DOM (focusedElementJS's addPos).

// setDOM is what the ordered set computation takes from the DOM, which the
// accessibility tree CDP gives leaves out, by backendDOMNodeId.
type setDOM struct {
	// posInSet and setSize are aria-posinset and aria-setsize as Blink
	// gives Chromium (kPosInSet / kSetSize) for any non-empty value: read
	// loosely, a position below 1 as 1, a size below 1 as -1 (unknown).
	posInSet, setSize map[int]int
	// details is set for a <details>, which CDP calls a group but Chromium
	// treats as a container to look through (kDetails).
	details map[int]bool
	// radioGroup is a named radio input's group (its tree scope, form
	// owner and name): Blink gives Chromium the radios of a group
	// (kRadioGroupIds), and their number is the radio's position.
	radioGroup map[int]string
}

// snapshotNodes is the part of a DOMSnapshot.captureSnapshot document's
// nodes setDOMFrom reads.
type snapshotNodes struct {
	ParentIndex   []int   `json:"parentIndex"`
	NodeType      []int   `json:"nodeType"`
	NodeName      []int   `json:"nodeName"`
	BackendNodeID []int   `json:"backendNodeId"`
	Attributes    [][]int `json:"attributes"`
}

// setDOMOf reads a setDOM from a DOM snapshot of every document of s's page.
func setDOMOf(s playwright.CDPSession) setDOM {
	var snap struct {
		Documents []struct {
			Nodes snapshotNodes `json:"nodes"`
		} `json:"documents"`
		Strings []string `json:"strings"`
	}
	if cdpSend(s, "DOMSnapshot.captureSnapshot", map[string]any{"computedStyles": []string{}}, &snap) != nil {
		return setDOM{}
	}
	docs := make([]snapshotNodes, len(snap.Documents))
	for i, doc := range snap.Documents {
		docs[i] = doc.Nodes
	}
	return setDOMFrom(docs, snap.Strings)
}

// setDOMFrom reads a setDOM from a DOM snapshot's documents and strings.
func setDOMFrom(docs []snapshotNodes, strs []string) setDOM {
	d := newSetDOM()
	str := func(i int) string {
		if i >= 0 && i < len(strs) {
			return strs[i]
		}
		return ""
	}
	for di, nodes := range docs {
		n := len(nodes.BackendNodeID)
		tag := func(i int) string {
			if i < len(nodes.NodeName) {
				return strings.ToLower(str(nodes.NodeName[i]))
			}
			return ""
		}
		attrs := make([]map[string]string, n)
		for i := 0; i < n && i < len(nodes.Attributes); i++ {
			a := nodes.Attributes[i]
			if len(a) < 2 {
				continue
			}
			attrs[i] = make(map[string]string, len(a)/2)
			for j := 0; j+1 < len(a); j += 2 {
				attrs[i][strings.ToLower(str(a[j]))] = str(a[j+1])
			}
		}
		parent := func(i int) int {
			if i >= 0 && i < len(nodes.ParentIndex) {
				return nodes.ParentIndex[i]
			}
			return -1
		}
		// A document or shadow root: the tree scope its descendants are in.
		scopeRoot := func(i int) bool {
			return i < len(nodes.NodeType) && (nodes.NodeType[i] == 9 || nodes.NodeType[i] == 11)
		}
		formIDs := map[string]int{} // a form's id -> its node, by scope
		for i := 0; i < n; i++ {
			if tag(i) == "form" {
				if id := attrs[i]["id"]; id != "" {
					s := i
					for s >= 0 && !scopeRoot(s) {
						s = parent(s)
					}
					formIDs[strconv.Itoa(s)+"#"+id] = i
				}
			}
		}
		for i := 0; i < n; i++ {
			id := nodes.BackendNodeID[i]
			a := attrs[i]
			noteSetAttrs(d, id, tag(i), a)
			switch tag(i) {
			case "input":
				if !strings.EqualFold(strings.TrimSpace(a["type"]), "radio") || a["name"] == "" {
					continue
				}
				// Its form owner: the form its form attribute names, else
				// the nearest form around it, in its tree scope.
				scope, form := i, -1
				for scope >= 0 && !scopeRoot(scope) {
					if form < 0 && scope != i && tag(scope) == "form" {
						form = scope
					}
					scope = parent(scope)
				}
				if f, ok := a["form"]; ok {
					form = -1
					if fi, ok := formIDs[strconv.Itoa(scope)+"#"+f]; ok {
						form = fi
					}
				}
				d.radioGroup[id] = strconv.Itoa(di) + ":" + strconv.Itoa(scope) + ":" + strconv.Itoa(form) + ":" + a["name"]
			}
		}
	}
	return d
}

// newSetDOM is an empty setDOM.
func newSetDOM() setDOM {
	return setDOM{posInSet: map[int]int{}, setSize: map[int]int{}, details: map[int]bool{}, radioGroup: map[int]string{}}
}

// noteSetAttrs puts what d keeps of the element with backendDOMNodeId id,
// tag tag (lower case) and attributes attrs (by lower-case name) in d: its
// aria-posinset and aria-setsize, and whether it is a <details>.
func noteSetAttrs(d setDOM, id int, tag string, attrs map[string]string) {
	// Blink's AriaIntAttribute: any non-empty value counts, parsed loosely
	// (StringToIntLoose: trailing garbage ignored, a non-number 0), an
	// aria-posinset below 1 becoming 1 and an aria-setsize below 1 -1.
	if raw := attrs["aria-posinset"]; raw != "" {
		d.posInSet[id] = max(looseInt(raw), 1)
	}
	if raw := attrs["aria-setsize"]; raw != "" {
		d.setSize[id] = looseInt(raw)
		if d.setSize[id] < 1 {
			d.setSize[id] = -1
		}
	}
	if tag == "details" {
		d.details[id] = true
	}
}

// isBlinkSpace is Blink's IsSpaceOrNewline: unicode.IsSpace minus the
// characters whose bidi class is not WS (U+0085, U+00A0, U+2029, U+202F).
func isBlinkSpace(r rune) bool {
	return unicode.IsSpace(r) && r != 0x85 && r != 0xA0 && r != 0x2029 && r != 0x202F
}

// looseInt is s as Blink's StringToIntLoose reads it: leading white space,
// an optional sign and digits, whatever follows ignored; 0 for no number or
// one out of the int range.
func looseInt(s string) int {
	s = strings.TrimLeftFunc(s, isBlinkSpace)
	neg := false
	if s != "" && (s[0] == '+' || s[0] == '-') {
		neg = s[0] == '-'
		s = s[1:]
	}
	n := 0
	for i := 0; i < len(s) && s[i] >= '0' && s[i] <= '9'; i++ {
		n = n*10 + int(s[i]-'0')
		if n > 1<<31 || (!neg && n > 1<<31-1) {
			return 0
		}
	}
	if neg {
		return -n
	}
	return n
}

// osNode is a node of Chromium's accessibility tree as the ordered set
// computation sees it.
type osNode struct {
	ignored            bool
	role               string // Chromium's role, see setRole
	level              int    // hierarchical level (aria-level, or as Chromium works it out); 0 for none
	focusable          bool
	collapsed          bool // has Chromium's collapsed state (expanded false)
	invisible          bool
	parent             int // -1 for none
	children           []int
	backend            int
	posAttr, sizeAttr  int // aria-posinset, aria-setsize; 0 when absent
	hasPos, hasSize    bool
	radioGroup         string
	unignoredChildList []int
}

// osTree is an accessibility tree to work positions out in.
type osTree struct {
	nodes     []osNode
	byBackend map[int]int
}

// setRole is n's role as Chromium's ordered set computation tells roles
// apart: CDP's role, with Chromium's own where CDP's is ambiguous
// ("details" for a <details>, "menuListOption" for a <select>'s option).
func setRole(n cdpAXNode, dom setDOM) string {
	if n.Role == nil || n.Role.Value == "" {
		return "Unknown"
	}
	switch v := n.Role.Value; {
	case n.Role.Type == "internalRole" && v == "DisclosureTriangleGrouped":
		return "DisclosureTriangle"
	case v == "group" && dom.details[n.BackendNodeID]:
		return "details"
	default:
		return v
	}
}

// newOSTree makes an osTree of nodes (CDP's, ignored ones included, each
// with its parent and children) and dom.
func newOSTree(nodes []cdpAXNode, dom setDOM) *osTree {
	t := &osTree{nodes: make([]osNode, len(nodes)), byBackend: map[int]int{}}
	index := make(map[string]int, len(nodes))
	for i, n := range nodes {
		index[n.NodeID] = i
	}
	for i, n := range nodes {
		o := osNode{ignored: n.Ignored, role: setRole(n, dom), parent: -1, backend: n.BackendNodeID, radioGroup: dom.radioGroup[n.BackendNodeID]}
		o.posAttr, o.hasPos = dom.posInSet[n.BackendNodeID]
		o.sizeAttr, o.hasSize = dom.setSize[n.BackendNodeID]
		for _, p := range n.Properties {
			switch p.Name {
			case "level":
				if f, ok := p.Value.Value.(float64); ok && f > 0 {
					o.level = int(f)
				}
			case "focusable":
				o.focusable, _ = p.Value.Value.(bool)
			case "expanded":
				if b, ok := p.Value.Value.(bool); ok && !b {
					o.collapsed = true
				}
			case "hidden":
				o.invisible, _ = p.Value.Value.(bool)
			}
		}
		t.nodes[i] = o
		if n.BackendNodeID != 0 {
			if j, dup := t.byBackend[n.BackendNodeID]; !dup || (t.nodes[j].ignored && !n.Ignored) {
				t.byBackend[n.BackendNodeID] = i
			}
		}
	}
	for i, n := range nodes {
		for _, c := range n.ChildIDs {
			if ci, ok := index[c]; ok && ci != i && t.nodes[ci].parent == -1 {
				t.nodes[ci].parent = i
				t.nodes[i].children = append(t.nodes[i].children, ci)
			}
		}
	}
	// A <select>'s options are its popup's (kMenuListOption).
	for i := range t.nodes {
		if t.nodes[i].role == "option" {
			if p := osUnignoredParent(t, i); p >= 0 && t.nodes[p].role == "MenuListPopup" {
				t.nodes[i].role = "menuListOption"
			}
		}
	}
	return t
}

// osUnignoredChildren are n's children, an ignored child's own in its place
// (AXNode's UnignoredChildIterator).
func osUnignoredChildren(t *osTree, n int) []int {
	if t.nodes[n].unignoredChildList != nil {
		return t.nodes[n].unignoredChildList
	}
	out := []int{}
	var walk func(int, int)
	walk = func(p, depth int) {
		if depth > 256 {
			return
		}
		for _, c := range t.nodes[p].children {
			if t.nodes[c].ignored {
				walk(c, depth+1)
			} else {
				out = append(out, c)
			}
		}
	}
	walk(n, 0)
	t.nodes[n].unignoredChildList = out
	return out
}

func osUnignoredParent(t *osTree, n int) int {
	p := t.nodes[n].parent
	for p >= 0 && t.nodes[p].ignored {
		p = t.nodes[p].parent
	}
	return p
}

func osRole(t *osTree, n int) string {
	if n < 0 {
		return ""
	}
	return t.nodes[n].role
}

// itemLike is ui::IsItemLike: the roles that have a position in a set.
func itemLike(role string) bool {
	switch role {
	case "article", "comment", "DisclosureTriangle", "listitem", "menuitem", "menuitemradio", "tab",
		"menuitemcheckbox", "treeitem", "option", "menuListOption", "radio", "term":
		return true
	}
	return false
}

// osSetLike is ui::IsSetLike: the roles of an ordered set.
func osSetLike(t *osTree, n int) bool {
	switch osRole(t, n) {
	case "DescriptionList", "doc-bibliography", "feed", "group", "list", "listbox", "menu", "menubar",
		"MenuListPopup", "radiogroup", "tablist", "tree", "treegrid":
		return true
	case "combobox": // a <select> (kComboBoxSelect), which has a popup
		for _, c := range osUnignoredChildren(t, n) {
			if osRole(t, c) == "MenuListPopup" {
				return true
			}
		}
	}
	return false
}

// osEmbeddedGroup is AXNode::IsEmbeddedGroup: a group inside an ordered set.
func osEmbeddedGroup(t *osTree, n int) bool {
	if osRole(t, n) != "group" {
		return false
	}
	p := osUnignoredParent(t, n)
	return p >= 0 && osSetLike(t, p)
}

// osIgnoredContainer is AXNode::IsIgnoredContainerForOrderedSet: a node the
// computation looks through, up for the set and down for its items.
func osIgnoredContainer(t *osTree, n int) bool {
	if t.nodes[n].ignored || osEmbeddedGroup(t, n) {
		return true
	}
	switch osRole(t, n) {
	case "cell", "details", "LabelText", "LayoutTableCell", "LayoutTableRow", "listitem", "generic",
		"gridcell", "row", "ScrollView", "Unknown":
		return true
	}
	return false
}

// osOrderedSet is AXNode::GetOrderedSet: the nearest ancestor that isn't a
// container to look through; -1 for none.
func osOrderedSet(t *osTree, n int) int {
	p := t.nodes[n].parent
	for p >= 0 && osIgnoredContainer(t, p) {
		p = t.nodes[p].parent
	}
	return p
}

func osRowGroupInTreeGrid(t *osTree, n int) bool {
	return osRole(t, n) == "rowgroup" && osRole(t, osOrderedSet(t, n)) == "treegrid"
}

// osRowInTreeGrid is AXNode::IsRowInTreeGrid: a focusable row of a tree grid
// (or of a row group of one).
func osRowInTreeGrid(t *osTree, n, set int) bool {
	if osRole(t, n) != "row" || set < 0 || !t.nodes[n].focusable {
		return false
	}
	return osRole(t, set) == "treegrid" || osRowGroupInTreeGrid(t, set)
}

func osIsOrderedSet(t *osTree, n int) bool {
	return osRowGroupInTreeGrid(t, n) || osSetLike(t, n)
}

func osIsOrderedSetItem(t *osTree, n int) bool {
	return osRowInTreeGrid(t, n, osOrderedSet(t, n)) || itemLike(osRole(t, n))
}

// osMatches is AXNode::SetRoleMatchesItemRole: whether item n is an item of
// a set with set's role.
func osMatches(t *osTree, n, set int) bool {
	item := osRole(t, n)
	if osRowInTreeGrid(t, n, set) || item == "DisclosureTriangle" {
		return true
	}
	menuItem := item == "menuitem" || item == "menuitemradio" || item == "menuitemcheckbox"
	switch osRole(t, set) {
	case "feed":
		return item == "article"
	case "list":
		return item == "listitem"
	case "group":
		return item == "comment" || item == "listitem" || menuItem || item == "option" || item == "treeitem"
	case "menu", "menubar":
		return menuItem
	case "tablist":
		return item == "tab"
	case "tree", "treeitem":
		return item == "treeitem"
	case "listbox":
		return item == "option"
	case "MenuListPopup":
		return item == "menuListOption" || menuItem
	case "radiogroup":
		return item == "radio"
	case "DescriptionList":
		return item == "term"
	case "combobox":
		return item == "MenuListPopup"
	}
	return false
}

func osCollapsed(t *osTree, n int) bool {
	return n >= 0 && t.nodes[n].collapsed
}

// setContent is AXTree's OrderedSetContent: a set's items, and the set
// they are in (-1 for none).
type setContent struct {
	set   int
	items []int
}

// setsByLevel is AXTree's OrderedSetItemsMap: the sets found, by
// hierarchical level (0 for none), the last of each level being filled.
type setsByLevel map[int][]*setContent

func addToBack(m setsByLevel, level, n int) {
	if l := m[level]; len(l) > 0 {
		l[len(l)-1].items = append(l[len(l)-1].items, n)
	}
}

// osPopulate is AXTree::PopulateOrderedSetItemsMap: the sets of items of set
// that item may be in.
func osPopulate(t *osTree, item, set int) setsByLevel {
	m := setsByLevel{}
	if t.nodes[item].ignored {
		return m
	}
	// The set takes the lowest level of its children when it has none.
	minLevel := t.nodes[set].level
	for _, c := range osUnignoredChildren(t, set) {
		if l := t.nodes[c].level; l > 0 && (minLevel == 0 || l < minLevel) {
			minLevel = l
		}
	}
	osPopulateFrom(t, item, set, set, minLevel, 0, m, 0)
	if item == set {
		if _, ok := m[minLevel]; !ok {
			m[minLevel] = append(m[minLevel], &setContent{set: item})
		}
	}
	return m
}

// osPopulateFrom is AXTree::RecursivelyPopulateOrderedSetItemsMap: the items
// among local's descendants, looking through containers, a new set of a
// level starting when the level goes back up (a flattened tree).
func osPopulateFrom(t *osTree, item, set, local, minLevel, prevLevel int, m setsByLevel, depth int) {
	if depth > 256 || (osRole(t, set) == osRole(t, local) && set != local) {
		return
	}
	radio := osRole(t, item) == "radio"
	for _, c := range osUnignoredChildren(t, local) {
		// Invisible items aren't counted, but in a collapsed container (a
		// combo box's options, three levels up at most) they are.
		if t.nodes[c].invisible {
			p := t.nodes[local].parent
			if !osCollapsed(t, local) && !osCollapsed(t, p) && (p < 0 || !osCollapsed(t, t.nodes[p].parent)) {
				continue
			}
		}
		level := t.nodes[c].level
		if osRole(t, c) == "comment" || (radio && osRole(t, c) == "radio") || (!radio && osMatches(t, c, set)) {
			// An item without a level (a tab) is at its set's.
			if level == 0 && osUnignoredParent(t, c) == set {
				level = minLevel
			}
			if _, ok := m[level]; !ok {
				s := -1
				if osMatches(t, c, set) && minLevel == level {
					s = set
				}
				m[level] = append(m[level], &setContent{set: s})
			}
			addToBack(m, level, c)
		}
		if osIgnoredContainer(t, c) {
			osPopulateFrom(t, item, set, c, minLevel, level, m, depth+1)
		}
		// The level going back up closes the set of the level before.
		if osMatches(t, c, set) && level < prevLevel {
			m[prevLevel] = append(m[prevLevel], &setContent{set: -1})
		}
		prevLevel = level
	}
}

// osPosition is Chromium's position in set and set size of node n
// (AXTree::GetPosInSet, GetSetSize), the numbers NVDA reads as its
// groupPosition; 0 for none.
func osPosition(t *osTree, n int) (pos, size int) {
	if n < 0 || n >= len(t.nodes) || t.nodes[n].ignored {
		return 0, 0
	}
	o := t.nodes[n]
	// A radio Blink knows the group of: its place among the group's radios.
	var group []int
	if o.role == "radio" {
		group = osRadioGroup(t, n)
	}
	posFromGroup := len(group) > 0 && !o.hasPos
	sizeFromGroup := len(group) > 0 && !o.hasSize
	if posFromGroup {
		for i, r := range group {
			if r == n {
				pos = i + 1
			}
		}
	}
	if sizeFromGroup {
		size = len(group)
	}
	if posFromGroup && sizeFromGroup {
		return pos, size
	}
	cp, cs := osComputed(t, n)
	if !posFromGroup {
		pos = cp
	}
	if !sizeFromGroup {
		size = cs
	}
	return pos, size
}

// osRadioGroup is the radios Blink gives Chromium as radio n's group
// (kRadioGroupIds): a named radio input's group, else, for a radio right
// inside a radio group, the group's radios; nil for none.
func osRadioGroup(t *osTree, n int) []int {
	if g := t.nodes[n].radioGroup; g != "" {
		var out []int
		for i := range t.nodes {
			if !t.nodes[i].ignored && t.nodes[i].role == "radio" && t.nodes[i].radioGroup == g && t.byBackend[t.nodes[i].backend] == i {
				out = append(out, i)
			}
		}
		return out
	}
	p := osUnignoredParent(t, n)
	if p < 0 || osRole(t, p) != "radiogroup" {
		return nil
	}
	var out []int
	for _, c := range osUnignoredChildren(t, p) {
		if osRole(t, c) == "radio" {
			out = append(out, c)
		}
	}
	return out
}

// osComputed is the ordered set computation's position and set size of item
// n (AXTree::ComputeSetSizePosInSetAndCache and its helper).
func osComputed(t *osTree, n int) (pos, size int) {
	if !osIsOrderedSetItem(t, n) {
		return 0, 0
	}
	set := osOrderedSet(t, n)
	if set < 0 {
		return 0, 0
	}
	switch role := osRole(t, n); {
	case role == "comment" || role == "DisclosureTriangle" || role == "radio" || osMatches(t, n, set) || osIsOrderedSet(t, n):
	default:
		return 0, 0
	}
	for _, sets := range osPopulate(t, n, set) {
		for _, c := range sets {
			found := false
			num, maxSize := 0, 0
			for _, it := range c.items {
				o := t.nodes[it]
				p := max(num+1, o.posAttr)
				// An item with a level takes its aria-posinset as it is.
				if o.level > 0 && o.hasPos {
					p = o.posAttr
				}
				num = p
				if it == n {
					found, pos = true, p
				}
				maxSize = max(maxSize, o.sizeAttr)
			}
			if !found {
				continue
			}
			size = max(num, maxSize)
			if c.set >= 0 {
				size = max(size, t.nodes[c.set].sizeAttr)
			}
			if o := t.nodes[n]; o.level > 0 && o.hasSize {
				size = o.sizeAttr
			}
			if pos < 1 {
				pos = 0
			}
			if size < 0 {
				size = 0
			}
			return pos, size
		}
	}
	return 0, 0
}

// osPositionOfBackend is osPosition for the node of the element with
// backendDOMNodeId id; 0, 0 when it isn't in the tree.
func osPositionOfBackend(t *osTree, id int) (pos, size int) {
	n, ok := t.byBackend[id]
	if !ok || id == 0 {
		return 0, 0
	}
	return osPosition(t, n)
}

// mayHavePosition reports whether an element with ARIA role role (and
// Chromium's internal role chromeRole) can have a position in a set: an
// item's role, or a row (of a tree grid). The tree is fetched only for
// those.
func mayHavePosition(role, chromeRole string) bool {
	return itemLike(role) || role == "row" || chromeRole == "DisclosureTriangle" || chromeRole == "DisclosureTriangleGrouped"
}

// nvdaPositions works NVDA's positions out for the elements of the page s
// is attached to: from the item's ordered set alone (nvdaSetPosition), else
// from the whole page's accessibility tree and DOM, fetched the first time
// one needs them.
type nvdaPositions struct {
	s     playwright.CDPSession
	dom   *setDOM
	trees []*osTree    // the top frame's, then each iframe's, as fetched
	frame []childFrame // the iframes whose trees aren't fetched yet
}

// nvdaPositionOf is the position NVDA reads, through p, for the element
// with backendDOMNodeId id and roles role and chromeRole (see
// mayHavePosition); 0, 0 for none.
func nvdaPositionOf(p *nvdaPositions, id int, role *string, chromeRole string) (pos, size int) {
	if id == 0 || role == nil || !mayHavePosition(*role, chromeRole) {
		return 0, 0
	}
	if pos, size, ok := nvdaSetPosition(p.s, id, *role); ok {
		return pos, size
	}
	if p.dom == nil {
		d := setDOMOf(p.s)
		p.dom = &d
		var tree struct {
			Nodes []cdpAXNode `json:"nodes"`
		}
		if cdpSend(p.s, "Accessibility.getFullAXTree", map[string]any{}, &tree) == nil {
			p.trees = append(p.trees, newOSTree(tree.Nodes, d))
		}
		p.frame, _ = childFrames(p.s)
	}
	for _, t := range p.trees {
		if _, ok := t.byBackend[id]; ok {
			return osPositionOfBackend(t, id)
		}
	}
	// In an iframe: its document's own tree.
	for len(p.frame) > 0 {
		f := p.frame[0]
		p.frame = p.frame[1:]
		var tree struct {
			Nodes []cdpAXNode `json:"nodes"`
		}
		if cdpSend(p.s, "Accessibility.getFullAXTree", map[string]any{"frameId": f.id}, &tree) != nil {
			continue
		}
		t := newOSTree(tree.Nodes, *p.dom)
		p.trees = append(p.trees, t)
		if _, ok := t.byBackend[id]; ok {
			return osPositionOfBackend(t, id)
		}
	}
	return 0, 0
}

// nvdaSetPosition works the position of the element with backendDOMNodeId
// id and ARIA role role out from its ordered set alone, as the position
// depends on nothing else: the item's ancestors (getPartialAXTree with
// relatives) find the set, then the set's subtree (queryAXTree) and the DOM
// attributes in it (DOM.describeNode) give the items. ok is false when it
// can't be worked out so, and for a named radio input, whose group Blink
// takes from its whole form or tree scope.
func nvdaSetPosition(s playwright.CDPSession, id int, role string) (pos, size int, ok bool) {
	if role == "radio" && namedRadio(s, id) {
		return 0, 0, false
	}
	var rel struct {
		Nodes []cdpAXNode `json:"nodes"`
	}
	if cdpSend(s, "Accessibility.getPartialAXTree", map[string]any{"backendNodeId": id, "fetchRelatives": true}, &rel) != nil {
		return 0, 0, false
	}
	dom := newSetDOM()
	// CDP calls a <details> a group: tell the groups around the item apart.
	for _, g := range osAncestorGroups(rel.Nodes, id) {
		var desc struct {
			Node domNode `json:"node"`
		}
		if cdpSend(s, "DOM.describeNode", map[string]any{"backendNodeId": g}, &desc) == nil && strings.EqualFold(desc.Node.NodeName, "details") {
			dom.details[g] = true
		}
	}
	set, root := osSetRoot(newOSTree(rel.Nodes, dom), id)
	switch {
	case set == -2:
		return 0, 0, false // the item isn't in the tree
	case set < 0:
		return 0, 0, true // no set, no position
	case root == 0:
		return 0, 0, false
	}
	var sub struct {
		Nodes []cdpAXNode `json:"nodes"`
	}
	if cdpSend(s, "Accessibility.queryAXTree", map[string]any{"backendNodeId": root}, &sub) != nil {
		return 0, 0, false
	}
	var desc struct {
		Node domNode `json:"node"`
	}
	if cdpSend(s, "DOM.describeNode", map[string]any{"backendNodeId": root, "depth": -1, "pierce": true}, &desc) != nil {
		return 0, 0, false
	}
	var walk func(n domNode)
	walk = func(n domNode) {
		if n.NodeType == 1 {
			attrs := make(map[string]string, len(n.Attributes)/2)
			for i := 0; i+1 < len(n.Attributes); i += 2 {
				attrs[strings.ToLower(n.Attributes[i])] = n.Attributes[i+1]
			}
			noteSetAttrs(dom, n.BackendNodeID, strings.ToLower(n.NodeName), attrs)
		}
		for _, c := range n.Children {
			walk(c)
		}
	}
	walk(desc.Node)
	t, ok := osSetTree(rel.Nodes, sub.Nodes, id, dom)
	if !ok {
		return 0, 0, false
	}
	pos, size = osPositionOfBackend(t, id)
	return pos, size, true
}

// namedRadio reports whether the element with backendDOMNodeId id is a
// radio input with a name.
func namedRadio(s playwright.CDPSession, id int) bool {
	var desc struct {
		Node domNode `json:"node"`
	}
	if cdpSend(s, "DOM.describeNode", map[string]any{"backendNodeId": id}, &desc) != nil {
		return true // can't tell: the whole page's tree
	}
	if !strings.EqualFold(desc.Node.NodeName, "input") {
		return false
	}
	var radio, named bool
	for i := 0; i+1 < len(desc.Node.Attributes); i += 2 {
		switch v := desc.Node.Attributes[i+1]; strings.ToLower(desc.Node.Attributes[i]) {
		case "type":
			radio = strings.EqualFold(strings.TrimSpace(v), "radio")
		case "name":
			named = v != ""
		}
	}
	return radio && named
}

// osItemNode is the node of nodes (CDP's) for the element with
// backendDOMNodeId id, an unignored one first; -1 for none.
func osItemNode(nodes []cdpAXNode, id int) int {
	item := -1
	for i, n := range nodes {
		if n.BackendNodeID == id && id != 0 && (item < 0 || (nodes[item].Ignored && !n.Ignored)) {
			item = i
		}
	}
	return item
}

// osAncestorGroups are the backendDOMNodeIds of the groups among the
// ancestors of the element with backendDOMNodeId id in nodes (CDP's, with
// relatives): the ones that may be a <details>.
func osAncestorGroups(nodes []cdpAXNode, id int) []int {
	item := osItemNode(nodes, id)
	if item < 0 {
		return nil
	}
	byID := make(map[string]cdpAXNode, len(nodes))
	for _, n := range nodes {
		byID[n.NodeID] = n
	}
	var out []int
	seen := map[string]bool{nodes[item].NodeID: true}
	for n, ok := byID[nodes[item].ParentID]; ok && !seen[n.NodeID]; n, ok = byID[n.ParentID] {
		seen[n.NodeID] = true
		if n.Role != nil && n.Role.Value == "group" && n.BackendNodeID != 0 {
			out = append(out, n.BackendNodeID)
		}
	}
	return out
}

// osSetRoot finds, in t (the item's ancestors at least), the ordered set
// of the element with backendDOMNodeId id, and the backendDOMNodeId of the
// set's element or, when it has none (a <select>'s popup), of the nearest
// ancestor's: the subtree to fetch. set is -1 for none, -2 when the element
// isn't in t; root is 0 when no element is found.
func osSetRoot(t *osTree, id int) (set, root int) {
	n, ok := t.byBackend[id]
	if !ok || id == 0 {
		return -2, 0
	}
	set = osOrderedSet(t, n)
	for r := set; r >= 0; r = t.nodes[r].parent {
		if t.nodes[r].backend != 0 {
			return set, t.nodes[r].backend
		}
	}
	return set, 0
}

// osSetTree is the tree to work the position of the element with
// backendDOMNodeId id out in: sub, the subtree of its set (CDP's, as
// queryAXTree gives it), under the item's ancestors from rel (as
// getPartialAXTree gives them with relatives), which the computation looks
// at above the set (a collapsed combo box's), with dom. ok is false when
// the item isn't in sub.
func osSetTree(rel, sub []cdpAXNode, id int, dom setDOM) (*osTree, bool) {
	if osItemNode(sub, id) < 0 {
		return nil, false
	}
	nodes := slices.Clone(sub)
	have := make(map[string]bool, len(sub))
	for _, n := range sub {
		have[n.NodeID] = true
	}
	for _, n := range rel {
		if !have[n.NodeID] {
			have[n.NodeID] = true
			nodes = append(nodes, n)
		}
	}
	return newOSTree(nodes, dom), true
}

// bufNVDAPosition is the position NVDA reads for node n of buf (see
// nvdaPositions); 0, 0 for none.
func bufNVDAPosition(buf *vbuf, n int) (pos, size int) {
	ax := buf.nodes[n].ax
	if ax.BackendNodeID == 0 || ax.Role == nil {
		return 0, 0
	}
	chrome := ""
	if ax.Role.Type == "internalRole" {
		chrome = ax.Role.Value
	}
	if !mayHavePosition(ax.Role.Value, chrome) {
		return 0, 0
	}
	if buf.sets == nil {
		nodes := make([]cdpAXNode, len(buf.nodes))
		for i := range buf.nodes {
			nodes[i] = buf.nodes[i].ax
		}
		buf.sets = newOSTree(nodes, buf.dom.sets)
	}
	return osPositionOfBackend(buf.sets, ax.BackendNodeID)
}
