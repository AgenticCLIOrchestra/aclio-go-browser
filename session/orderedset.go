package session

import (
	"strconv"
	"strings"

	"github.com/mxschmitt/playwright-go"
)

// The position NVDA speaks ("2 of 5") is IAccessible2's groupPosition,
// which Chromium fills from AXTree::GetPosInSet / GetSetSize: its ordered
// set computation over its accessibility tree (ui/accessibility/ax_tree.cc
// PopulateOrderedSetItemsMap, RecursivelyPopulateOrderedSetItemsMap,
// ComputeSetSizePosInSetAndCacheHelper; ax_node.cc GetOrderedSet,
// SetRoleMatchesItemRole, IsIgnoredContainerForOrderedSet). The tree CDP
// gives has no position, so it is worked out here the same way, over the
// tree CDP gives and the DOM's aria-posinset / aria-setsize. VoiceOver's
// numbers (FocusedElement.PosInSet / SetSize) are counted from the DOM
// instead (focusedElementJS's addPos) and stay as they are.

// setDOM is what the ordered set computation takes from the DOM, which the
// accessibility tree CDP gives leaves out, by backendDOMNodeId.
type setDOM struct {
	// posInSet and setSize are aria-posinset and aria-setsize, when they
	// are integers Blink gives Chromium (kPosInSet / kSetSize): a position
	// above 0, a size other than 0 (-1 is unknown).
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
	d := setDOM{posInSet: map[int]int{}, setSize: map[int]int{}, details: map[int]bool{}, radioGroup: map[int]string{}}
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
			if v, err := strconv.Atoi(strings.TrimSpace(a["aria-posinset"])); err == nil && v > 0 {
				d.posInSet[id] = v
			}
			if v, err := strconv.Atoi(strings.TrimSpace(a["aria-setsize"])); err == nil && v != 0 {
				d.setSize[id] = v
			}
			switch tag(i) {
			case "details":
				d.details[id] = true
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
			if p := t.unignoredParent(i); p >= 0 && t.nodes[p].role == "MenuListPopup" {
				t.nodes[i].role = "menuListOption"
			}
		}
	}
	return t
}

// unignoredChildren are n's children, an ignored child's own in its place
// (AXNode's UnignoredChildIterator).
func (t *osTree) unignoredChildren(n int) []int {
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

func (t *osTree) unignoredParent(n int) int {
	p := t.nodes[n].parent
	for p >= 0 && t.nodes[p].ignored {
		p = t.nodes[p].parent
	}
	return p
}

func (t *osTree) role(n int) string {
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

// setLike is ui::IsSetLike: the roles of an ordered set.
func (t *osTree) setLike(n int) bool {
	switch t.role(n) {
	case "DescriptionList", "doc-bibliography", "feed", "group", "list", "listbox", "menu", "menubar",
		"MenuListPopup", "radiogroup", "tablist", "tree", "treegrid":
		return true
	case "combobox": // a <select> (kComboBoxSelect), which has a popup
		for _, c := range t.unignoredChildren(n) {
			if t.role(c) == "MenuListPopup" {
				return true
			}
		}
	}
	return false
}

// embeddedGroup is AXNode::IsEmbeddedGroup: a group inside an ordered set.
func (t *osTree) embeddedGroup(n int) bool {
	if t.role(n) != "group" {
		return false
	}
	p := t.unignoredParent(n)
	return p >= 0 && t.setLike(p)
}

// ignoredContainer is AXNode::IsIgnoredContainerForOrderedSet: a node the
// computation looks through, up for the set and down for its items.
func (t *osTree) ignoredContainer(n int) bool {
	if t.nodes[n].ignored || t.embeddedGroup(n) {
		return true
	}
	switch t.role(n) {
	case "cell", "details", "LabelText", "LayoutTableCell", "LayoutTableRow", "listitem", "generic",
		"gridcell", "row", "ScrollView", "Unknown":
		return true
	}
	return false
}

// orderedSet is AXNode::GetOrderedSet: the nearest ancestor that isn't a
// container to look through; -1 for none.
func (t *osTree) orderedSet(n int) int {
	p := t.nodes[n].parent
	for p >= 0 && t.ignoredContainer(p) {
		p = t.nodes[p].parent
	}
	return p
}

func (t *osTree) rowGroupInTreeGrid(n int) bool {
	return t.role(n) == "rowgroup" && t.role(t.orderedSet(n)) == "treegrid"
}

// rowInTreeGrid is AXNode::IsRowInTreeGrid: a focusable row of a tree grid
// (or of a row group of one).
func (t *osTree) rowInTreeGrid(n, set int) bool {
	if t.role(n) != "row" || set < 0 || !t.nodes[n].focusable {
		return false
	}
	return t.role(set) == "treegrid" || t.rowGroupInTreeGrid(set)
}

func (t *osTree) isOrderedSet(n int) bool {
	return t.rowGroupInTreeGrid(n) || t.setLike(n)
}

func (t *osTree) isOrderedSetItem(n int) bool {
	return t.rowInTreeGrid(n, t.orderedSet(n)) || itemLike(t.role(n))
}

// matches is AXNode::SetRoleMatchesItemRole: whether item n is an item of
// a set with set's role.
func (t *osTree) matches(n, set int) bool {
	item := t.role(n)
	if t.rowInTreeGrid(n, set) || item == "DisclosureTriangle" {
		return true
	}
	menuItem := item == "menuitem" || item == "menuitemradio" || item == "menuitemcheckbox"
	switch t.role(set) {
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

func (t *osTree) collapsed(n int) bool {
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

func (m setsByLevel) addToBack(level, n int) {
	if l := m[level]; len(l) > 0 {
		l[len(l)-1].items = append(l[len(l)-1].items, n)
	}
}

// populate is AXTree::PopulateOrderedSetItemsMap: the sets of items of set
// that item may be in.
func (t *osTree) populate(item, set int) setsByLevel {
	m := setsByLevel{}
	if t.nodes[item].ignored {
		return m
	}
	// The set takes the lowest level of its children when it has none.
	minLevel := t.nodes[set].level
	for _, c := range t.unignoredChildren(set) {
		if l := t.nodes[c].level; l > 0 && (minLevel == 0 || l < minLevel) {
			minLevel = l
		}
	}
	t.populateFrom(item, set, set, minLevel, 0, m, 0)
	if item == set {
		if _, ok := m[minLevel]; !ok {
			m[minLevel] = append(m[minLevel], &setContent{set: item})
		}
	}
	return m
}

// populateFrom is AXTree::RecursivelyPopulateOrderedSetItemsMap: the items
// among local's descendants, looking through containers, a new set of a
// level starting when the level goes back up (a flattened tree).
func (t *osTree) populateFrom(item, set, local, minLevel, prevLevel int, m setsByLevel, depth int) {
	if depth > 256 || (t.role(set) == t.role(local) && set != local) {
		return
	}
	radio := t.role(item) == "radio"
	for _, c := range t.unignoredChildren(local) {
		// Invisible items aren't counted, but in a collapsed container (a
		// combo box's options, three levels up at most) they are.
		if t.nodes[c].invisible {
			p := t.nodes[local].parent
			if !t.collapsed(local) && !t.collapsed(p) && (p < 0 || !t.collapsed(t.nodes[p].parent)) {
				continue
			}
		}
		level := t.nodes[c].level
		if t.role(c) == "comment" || (radio && t.role(c) == "radio") || (!radio && t.matches(c, set)) {
			// An item without a level (a tab) is at its set's.
			if level == 0 && t.unignoredParent(c) == set {
				level = minLevel
			}
			if _, ok := m[level]; !ok {
				s := -1
				if t.matches(c, set) && minLevel == level {
					s = set
				}
				m[level] = append(m[level], &setContent{set: s})
			}
			m.addToBack(level, c)
		}
		if t.ignoredContainer(c) {
			t.populateFrom(item, set, c, minLevel, level, m, depth+1)
		}
		// The level going back up closes the set of the level before.
		if t.matches(c, set) && level < prevLevel {
			m[prevLevel] = append(m[prevLevel], &setContent{set: -1})
		}
		prevLevel = level
	}
}

// position is Chromium's position in set and set size of node n
// (AXTree::GetPosInSet, GetSetSize), the numbers NVDA reads as its
// groupPosition; 0 for none.
func (t *osTree) position(n int) (pos, size int) {
	if n < 0 || n >= len(t.nodes) || t.nodes[n].ignored {
		return 0, 0
	}
	o := t.nodes[n]
	// A radio Blink knows the group of: its place among the group's radios.
	var group []int
	if o.role == "radio" {
		group = t.radioGroup(n)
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
	cp, cs := t.computed(n)
	if !posFromGroup {
		pos = cp
	}
	if !sizeFromGroup {
		size = cs
	}
	return pos, size
}

// radioGroup is the radios Blink gives Chromium as radio n's group
// (kRadioGroupIds): a named radio input's group, else, for a radio right
// inside a radio group, the group's radios; nil for none.
func (t *osTree) radioGroup(n int) []int {
	if g := t.nodes[n].radioGroup; g != "" {
		var out []int
		for i := range t.nodes {
			if !t.nodes[i].ignored && t.nodes[i].role == "radio" && t.nodes[i].radioGroup == g && t.byBackend[t.nodes[i].backend] == i {
				out = append(out, i)
			}
		}
		return out
	}
	p := t.unignoredParent(n)
	if p < 0 || t.role(p) != "radiogroup" {
		return nil
	}
	var out []int
	for _, c := range t.unignoredChildren(p) {
		if t.role(c) == "radio" {
			out = append(out, c)
		}
	}
	return out
}

// computed is the ordered set computation's position and set size of item
// n (AXTree::ComputeSetSizePosInSetAndCache and its helper).
func (t *osTree) computed(n int) (pos, size int) {
	if !t.isOrderedSetItem(n) {
		return 0, 0
	}
	set := t.orderedSet(n)
	if set < 0 {
		return 0, 0
	}
	switch role := t.role(n); {
	case role == "comment" || role == "DisclosureTriangle" || role == "radio" || t.matches(n, set) || t.isOrderedSet(n):
	default:
		return 0, 0
	}
	for _, sets := range t.populate(n, set) {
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

// positionOfBackend is position for the node of the element with
// backendDOMNodeId id; 0, 0 when it isn't in the tree.
func (t *osTree) positionOfBackend(id int) (pos, size int) {
	n, ok := t.byBackend[id]
	if !ok || id == 0 {
		return 0, 0
	}
	return t.position(n)
}

// mayHavePosition reports whether an element with ARIA role role (and
// Chromium's internal role chromeRole) can have a position in a set: an
// item's role, or a row (of a tree grid). The tree is fetched only for
// those.
func mayHavePosition(role, chromeRole string) bool {
	return itemLike(role) || role == "row" || chromeRole == "DisclosureTriangle" || chromeRole == "DisclosureTriangleGrouped"
}

// nvdaPositions works NVDA's positions out for the elements of the page s
// is attached to, fetching Chromium's accessibility tree and the DOM the
// first time one is asked for.
type nvdaPositions struct {
	s     playwright.CDPSession
	dom   *setDOM
	trees []*osTree    // the top frame's, then each iframe's, as fetched
	frame []childFrame // the iframes whose trees aren't fetched yet
}

// of is the position NVDA reads for the element with backendDOMNodeId id
// and roles role and chromeRole (see mayHavePosition); 0, 0 for none.
func (p *nvdaPositions) of(id int, role *string, chromeRole string) (pos, size int) {
	if id == 0 || role == nil || !mayHavePosition(*role, chromeRole) {
		return 0, 0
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
			return t.positionOfBackend(id)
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
			return t.positionOfBackend(id)
		}
	}
	return 0, 0
}

// nvdaPosition is the position NVDA reads for node n of buf (see
// nvdaPositions); 0, 0 for none.
func (buf *vbuf) nvdaPosition(n int) (pos, size int) {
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
	return buf.sets.positionOfBackend(ax.BackendNodeID)
}
