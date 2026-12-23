package session

import (
	"encoding/json"
	"fmt"
	"maps"
	"testing"
)

// osBuilder makes an accessibility tree as CDP gives it, for the ordered
// set tests: each node's backendDOMNodeId is its node id.
type osBuilder struct {
	nodes []map[string]any
	dom   setDOM
}

func newOSBuilder() *osBuilder {
	b := &osBuilder{dom: setDOM{posInSet: map[int]int{}, setSize: map[int]int{}, details: map[int]bool{}, radioGroup: map[int]string{}}}
	b.nodes = append(b.nodes, map[string]any{"nodeId": "1", "backendDOMNodeId": 1, "role": map[string]any{"type": "internalRole", "value": "RootWebArea"}})
	return b
}

// add adds a node with role under parent (1 for the root) and returns its
// id. A role in upper case is an internal role; "ignored" is a node the
// tree ignores. props are its properties, by name.
func (b *osBuilder) add(parent int, role string, props map[string]any) int {
	id := len(b.nodes) + 1
	n := map[string]any{"nodeId": itoa(id), "backendDOMNodeId": id, "parentId": itoa(parent)}
	switch {
	case role == "ignored":
		n["ignored"] = true
		n["role"] = map[string]any{"type": "role", "value": "none"}
	case role[0] >= 'A' && role[0] <= 'Z':
		n["role"] = map[string]any{"type": "internalRole", "value": role}
	default:
		n["role"] = map[string]any{"type": "role", "value": role}
	}
	var ps []map[string]any
	for k, v := range props {
		ps = append(ps, map[string]any{"name": k, "value": map[string]any{"value": v}})
	}
	n["properties"] = ps
	b.nodes = append(b.nodes, n)
	p := b.nodes[parent-1]
	ids, _ := p["childIds"].([]string)
	p["childIds"] = append(ids, itoa(id))
	return id
}

func itoa(i int) string {
	b, _ := json.Marshal(i)
	return string(b)
}

func (b *osBuilder) tree(t *testing.T) *osTree {
	t.Helper()
	data, err := json.Marshal(b.nodes)
	if err != nil {
		t.Fatal(err)
	}
	var nodes []cdpAXNode
	if err := json.Unmarshal(data, &nodes); err != nil {
		t.Fatal(err)
	}
	return newOSTree(nodes, b.dom)
}

func level(l int) map[string]any { return map[string]any{"level": l} }

// checkPositions checks the position Chromium gives each node of want.
func checkPositions(t *testing.T, tr *osTree, want map[int][2]int) {
	t.Helper()
	for id, w := range want {
		if p, s := osPositionOfBackend(tr, id); p != w[0] || s != w[1] {
			t.Errorf("node %d: %d of %d, want %d of %d", id, p, s, w[0], w[1])
		}
	}
}

// Options each wrapped in a <div> (generic, or ignored) count together, as
// Chromium looks through the wrappers.
func TestOrderedSetWrappers(t *testing.T) {
	for _, wrapper := range []string{"generic", "ignored"} {
		b := newOSBuilder()
		lb := b.add(1, "listbox", nil)
		var opts []int
		for range 5 {
			opts = append(opts, b.add(b.add(lb, wrapper, nil), "option", nil))
		}
		tr := b.tree(t)
		for i, o := range opts {
			if p, s := osPositionOfBackend(tr, o); p != i+1 || s != 5 {
				t.Errorf("%s wrappers: option %d is %d of %d, want %d of 5", wrapper, i+1, p, s, i+1)
			}
		}
	}
}

// A menu's items of the three kinds are one set; a separator isn't counted.
func TestOrderedSetMenuItems(t *testing.T) {
	b := newOSBuilder()
	menu := b.add(1, "menu", nil)
	a := b.add(menu, "menuitem", nil)
	b.add(menu, "separator", nil)
	c := b.add(menu, "menuitemcheckbox", nil)
	g := b.add(menu, "group", nil) // an embedded group: looked through
	r := b.add(g, "menuitemradio", nil)
	checkPositions(t, b.tree(t), map[int][2]int{a: {1, 3}, c: {2, 3}, r: {3, 3}})
}

// A flattened tree (all items siblings) is split into sets by level: a run
// of level 2 items is closed when the level goes back up.
func TestOrderedSetFlattenedLevels(t *testing.T) {
	b := newOSBuilder()
	tree := b.add(1, "tree", nil)
	t1 := b.add(tree, "treeitem", level(1))
	t2 := b.add(tree, "treeitem", level(2))
	t3 := b.add(tree, "treeitem", level(2))
	t4 := b.add(tree, "treeitem", level(1))
	t5 := b.add(tree, "treeitem", level(2))
	checkPositions(t, b.tree(t), map[int][2]int{t1: {1, 2}, t2: {1, 2}, t3: {2, 2}, t4: {2, 2}, t5: {1, 1}})
}

// A nested tree: the items of a group are their own set, the outer items
// another.
func TestOrderedSetNestedTree(t *testing.T) {
	b := newOSBuilder()
	tree := b.add(1, "tree", nil)
	a := b.add(tree, "treeitem", level(1))
	grp := b.add(a, "group", nil)
	a1 := b.add(grp, "treeitem", level(2))
	a2 := b.add(grp, "treeitem", level(2))
	a3 := b.add(grp, "treeitem", level(2))
	c := b.add(tree, "treeitem", level(1))
	checkPositions(t, b.tree(t), map[int][2]int{a: {1, 2}, c: {2, 2}, a1: {1, 3}, a2: {2, 3}, a3: {3, 3}})
}

// Articles in a feed, terms in a description list, tabs in a tab list,
// focusable rows of a tree grid, list items in a list.
func TestOrderedSetRoles(t *testing.T) {
	b := newOSBuilder()
	feed := b.add(1, "feed", nil)
	ar1 := b.add(feed, "article", nil)
	ar2 := b.add(b.add(feed, "generic", nil), "article", nil)
	dl := b.add(1, "DescriptionList", nil)
	dt1 := b.add(dl, "term", nil)
	b.add(dl, "definition", nil)
	dt2 := b.add(dl, "term", nil)
	b.add(dl, "definition", nil)
	tl := b.add(1, "tablist", nil)
	tab1 := b.add(tl, "tab", nil)
	tab2 := b.add(tl, "tab", nil)
	tg := b.add(1, "treegrid", nil)
	rg := b.add(tg, "rowgroup", nil)
	row1 := b.add(rg, "row", map[string]any{"focusable": true})
	b.add(row1, "gridcell", nil)
	row2 := b.add(rg, "row", map[string]any{"focusable": true})
	plainRow := b.add(b.add(1, "table", nil), "row", nil)
	list := b.add(1, "list", nil)
	li1 := b.add(list, "listitem", level(1))
	li2 := b.add(list, "listitem", level(1))
	art := b.add(b.add(1, "main", nil), "article", nil) // not in a feed
	checkPositions(t, b.tree(t), map[int][2]int{
		ar1: {1, 2}, ar2: {2, 2}, dt1: {1, 2}, dt2: {2, 2}, tab1: {1, 2}, tab2: {2, 2},
		row1: {1, 2}, row2: {2, 2}, plainRow: {0, 0}, li1: {1, 2}, li2: {2, 2}, art: {0, 0},
	})
}

// aria-posinset and aria-setsize are combined with the count, not put in
// its place: the position is the larger of the count and aria-posinset, the
// size the largest of the count, the items' aria-setsize and the set's;
// only an item with a level takes its own as they are.
func TestOrderedSetAriaAttributes(t *testing.T) {
	b := newOSBuilder()
	lb := b.add(1, "listbox", nil)
	o1 := b.add(lb, "option", nil)
	o2 := b.add(lb, "option", nil)
	o3 := b.add(lb, "option", nil)
	b.dom.posInSet[o2] = 5
	checkPositions(t, b.tree(t), map[int][2]int{o1: {1, 6}, o2: {5, 6}, o3: {6, 6}})
	b.dom.setSize[lb] = 10
	checkPositions(t, b.tree(t), map[int][2]int{o1: {1, 10}, o2: {5, 10}, o3: {6, 10}})
	// aria-posinset below the count doesn't lower it.
	b = newOSBuilder()
	lb = b.add(1, "listbox", nil)
	o1 = b.add(lb, "option", nil)
	o2 = b.add(lb, "option", nil)
	b.dom.posInSet[o2], b.dom.setSize[o2] = 1, 1
	checkPositions(t, b.tree(t), map[int][2]int{o1: {1, 2}, o2: {2, 2}})
	// A tree item (with a level) takes its own.
	b = newOSBuilder()
	tree := b.add(1, "tree", nil)
	t1 := b.add(tree, "treeitem", level(1))
	t2 := b.add(tree, "treeitem", level(1))
	b.dom.posInSet[t2], b.dom.setSize[t2] = 7, 9
	checkPositions(t, b.tree(t), map[int][2]int{t1: {1, 9}, t2: {7, 9}})
}

// A named radio input is counted among its group's radios (Blink's radio
// group: the same name in the same form), wherever they are; a radio in a
// radio group among the group's radios; other radios among the radios of
// their set, other items left out.
func TestOrderedSetRadios(t *testing.T) {
	b := newOSBuilder()
	form := b.add(1, "form", nil)
	r1 := b.add(b.add(form, "LabelText", nil), "radio", nil)
	r2 := b.add(b.add(form, "generic", nil), "radio", nil)
	other := b.add(form, "radio", nil)
	b.dom.radioGroup[r1], b.dom.radioGroup[r2], b.dom.radioGroup[other] = "g", "g", "h"
	rg := b.add(1, "radiogroup", nil)
	a1 := b.add(rg, "radio", nil)
	a2 := b.add(rg, "radio", nil)
	a3 := b.add(rg, "radio", nil)
	grp := b.add(1, "group", nil)
	u1 := b.add(grp, "radio", nil)
	b.add(grp, "listitem", nil)
	u2 := b.add(b.add(grp, "generic", nil), "radio", nil)
	checkPositions(t, b.tree(t), map[int][2]int{r1: {1, 2}, r2: {2, 2}, other: {1, 1}, a1: {1, 3}, a2: {2, 3}, a3: {3, 3}, u1: {1, 2}, u2: {2, 2}})
}

// A <select>'s options, hidden while it is collapsed, are counted; hidden
// items elsewhere aren't.
func TestOrderedSetInvisible(t *testing.T) {
	b := newOSBuilder()
	sel := b.add(1, "combobox", map[string]any{"expanded": false})
	pop := b.add(sel, "MenuListPopup", nil)
	s1 := b.add(pop, "option", map[string]any{"hidden": true})
	s2 := b.add(pop, "option", map[string]any{"hidden": true})
	lb := b.add(1, "listbox", nil)
	l1 := b.add(lb, "option", nil)
	b.add(lb, "option", map[string]any{"hidden": true})
	l3 := b.add(lb, "option", nil)
	checkPositions(t, b.tree(t), map[int][2]int{s1: {1, 2}, s2: {2, 2}, l1: {1, 2}, l3: {2, 2}})
}

// Nothing for an element that isn't an item, an item outside its set, or
// an ignored one; a <details>'s summary is counted among the summaries
// around it, the <details> looked through.
func TestOrderedSetNone(t *testing.T) {
	b := newOSBuilder()
	main := b.add(1, "main", nil)
	btn := b.add(main, "button", nil)
	li := b.add(main, "listitem", nil)
	ign := b.add(b.add(1, "list", nil), "ignored", nil)
	d1 := b.add(main, "group", nil)
	sum1 := b.add(d1, "DisclosureTriangle", nil)
	d2 := b.add(main, "group", nil)
	sum2 := b.add(d2, "DisclosureTriangle", nil)
	b.dom.details[d1], b.dom.details[d2] = true, true
	checkPositions(t, b.tree(t), map[int][2]int{btn: {0, 0}, li: {0, 0}, ign: {0, 0}, sum1: {1, 2}, sum2: {2, 2}})
}

// The DOM side: aria-posinset / aria-setsize as Blink gives them, <details>,
// and radio groups by name and form owner.
func TestSetDOMFrom(t *testing.T) {
	strs := []string{"#document", "HTML", "FORM", "INPUT", "type", "radio", "name", "size", "id", "f", "form",
		"DIV", "aria-posinset", "3", "aria-setsize", "-1", "0", "DETAILS"}
	// 0 #document, 1 html, 2 form#f, 3 input radio size (in the form),
	// 4 input radio size form=f (outside), 5 input radio size (outside),
	// 6 div posinset 3 setsize -1, 7 div posinset 0 setsize 0, 8 details.
	doc := snapshotNodes{
		ParentIndex:   []int{-1, 0, 1, 2, 1, 1, 1, 1, 1},
		NodeType:      []int{9, 1, 1, 1, 1, 1, 1, 1, 1},
		NodeName:      []int{0, 1, 2, 3, 3, 3, 11, 11, 17},
		BackendNodeID: []int{100, 101, 102, 103, 104, 105, 106, 107, 108},
		Attributes: [][]int{nil, nil, {8, 9}, {4, 5, 6, 7}, {4, 5, 6, 7, 10, 9}, {4, 5, 6, 7},
			{12, 13, 14, 15}, {12, 16, 14, 16}, nil},
	}
	d := setDOMFrom([]snapshotNodes{doc}, strs)
	if d.radioGroup[103] == "" || d.radioGroup[103] != d.radioGroup[104] || d.radioGroup[103] == d.radioGroup[105] {
		t.Errorf("radio groups = %v", d.radioGroup)
	}
	if d.posInSet[106] != 3 || d.setSize[106] != -1 {
		t.Errorf("aria-posinset / aria-setsize = %d / %d, want 3 / -1", d.posInSet[106], d.setSize[106])
	}
	if d.posInSet[107] != 1 || d.setSize[107] != -1 {
		t.Errorf("aria-posinset / aria-setsize 0 = %d / %d, want 1 / -1", d.posInSet[107], d.setSize[107])
	}
	for in, want := range map[string]int{"7a": 7, " +4": 4, "x": 0, "-2": -2, "": 0, "99999999999": 0, "-99999999999": 0, "2147483647": 2147483647, "\v5": 5, " 5": 0, " 5": 0, "\u00855": 0, " 5": 5} {
		if got := looseInt(in); got != want {
			t.Errorf("looseInt(%q) = %d, want %d", in, got, want)
		}
	}
	if !d.details[108] {
		t.Errorf("details not found")
	}
}

// cdpNodes is b's tree as CDP gives it.
func cdpNodes(t *testing.T, b *osBuilder) []cdpAXNode {
	t.Helper()
	data, err := json.Marshal(b.nodes)
	if err != nil {
		t.Fatal(err)
	}
	var nodes []cdpAXNode
	if err := json.Unmarshal(data, &nodes); err != nil {
		t.Fatal(err)
	}
	return nodes
}

// The position worked out from the item's set alone (its ancestors, as
// getPartialAXTree gives them with relatives, and the subtree of its set, as
// queryAXTree gives it) is the one from the whole page's tree.
func TestOrderedSetFromSetAlone(t *testing.T) {
	b := newOSBuilder()
	main := b.add(1, "main", nil)
	for range 3 {
		b.add(main, "paragraph", nil)
	}
	lb := b.add(b.add(b.add(main, "generic", nil), "ignored", nil), "listbox", nil)
	items := []int{}
	for range 4 {
		items = append(items, b.add(b.add(lb, "generic", nil), "option", nil))
	}
	b.add(b.add(main, "listbox", nil), "option", nil)
	// A collapsed <select>: its popup has no element, and its hidden
	// options count because the combo box above the set is collapsed.
	sel := b.add(main, "combobox", map[string]any{"expanded": false})
	pop := b.add(sel, "MenuListPopup", nil)
	b.nodes[pop-1]["backendDOMNodeId"] = 0
	items = append(items, b.add(pop, "option", map[string]any{"hidden": true}), b.add(pop, "option", map[string]any{"hidden": true}))
	// An ARIA combo box's listbox: the collapsed combo box is above the set,
	// among its ancestors alone.
	alb := b.add(b.add(main, "combobox", map[string]any{"expanded": false}), "listbox", nil)
	items = append(items, b.add(alb, "option", map[string]any{"hidden": true}), b.add(alb, "option", map[string]any{"hidden": true}))
	// A flattened list by level, and summaries around a <details>.
	list := b.add(main, "list", nil)
	for _, l := range []int{1, 2, 2, 1} {
		items = append(items, b.add(list, "listitem", level(l)))
	}
	d := b.add(main, "group", nil)
	b.dom.details[d] = true
	items = append(items, b.add(d, "DisclosureTriangle", nil), b.add(b.add(main, "group", nil), "DisclosureTriangle", nil))
	items = append(items, b.add(main, "button", nil))

	nodes := cdpNodes(t, b)
	full := newOSTree(nodes, b.dom)
	byID := map[string]cdpAXNode{}
	for _, n := range nodes {
		byID[n.NodeID] = n
	}
	for _, id := range items {
		item := byID[itoa(id)]
		// With relatives: its ancestors, its siblings and its children.
		var rel []cdpAXNode
		for p, ok := byID[item.ParentID]; ok; p, ok = byID[p.ParentID] {
			rel = append(rel, p)
		}
		for _, c := range byID[item.ParentID].ChildIDs {
			rel = append(rel, byID[c])
		}
		for _, c := range item.ChildIDs {
			rel = append(rel, byID[c])
		}
		dom := newSetDOM()
		for _, g := range osAncestorGroups(rel, id) {
			dom.details[g] = b.dom.details[g]
		}
		set, root := osSetRoot(newOSTree(rel, dom), id)
		var sub []cdpAXNode
		if set >= 0 {
			var walk func(string)
			walk = func(nid string) {
				sub = append(sub, byID[nid])
				for _, c := range byID[nid].ChildIDs {
					walk(c)
				}
			}
			walk(itoa(root))
		}
		maps.Copy(dom.details, b.dom.details)
		wp, ws := osPositionOfBackend(full, id)
		if set < 0 {
			if wp != 0 || ws != 0 {
				t.Errorf("node %d: no set, but %d of %d from the whole tree", id, wp, ws)
			}
			continue
		}
		tr, ok := osSetTree(rel, sub, id, dom)
		if !ok {
			t.Errorf("node %d: not in its set's subtree (root %d)", id, root)
			continue
		}
		if p, s := osPositionOfBackend(tr, id); p != wp || s != ws {
			t.Errorf("node %d: %d of %d from its set, %d of %d from the whole tree", id, p, s, wp, ws)
		}
	}
}

// VoiceOver reads Chromium's position only for an item-like role with a
// non-empty aria-posinset or aria-setsize (AXARIAPosInSet / AXARIASetSize);
// otherwise, or when Chromium has none, its own count stands.
func TestOrderedSetVoiceOverAria(t *testing.T) {
	str := func(s string) *string { return &s }
	num := func(n int) *int { return &n }
	dom := func(p, s *int) string {
		if p == nil || s == nil {
			return "none"
		}
		return fmt.Sprintf("%d of %d", *p, *s)
	}
	for _, c := range []struct {
		name       string
		role       string
		chromeRole string
		pos, size  *string
		chrome     [2]int
		want       string
	}{
		{"no attributes", "option", "ListBoxOption", nil, nil, [2]int{3, 5}, "1 of 1"},
		{"posinset", "option", "ListBoxOption", str("6"), str("5"), [2]int{6, 6}, "6 of 6"},
		{"setsize alone", "option", "ListBoxOption", nil, str(" 10 "), [2]int{3, 10}, "3 of 10"},
		{"posinset alone", "listitem", "ListItem", str("4"), nil, [2]int{4, 4}, "4 of 4"},
		{"setsize -1", "treeitem", "TreeItem", nil, str("-1"), [2]int{2, 3}, "2 of 3"},
		{"posinset 0", "option", "ListBoxOption", str("0"), nil, [2]int{1, 3}, "1 of 3"},
		{"setsize 0", "option", "ListBoxOption", nil, str("0"), [2]int{3, 3}, "3 of 3"},
		{"not a number", "option", "ListBoxOption", str("x"), str("2a"), [2]int{1, 2}, "1 of 2"},
		{"empty", "option", "ListBoxOption", str(""), str(""), [2]int{3, 5}, "1 of 1"},
		{"term", "term", "Term", str("2"), nil, [2]int{2, 3}, "2 of 3"},
		{"not item-like", "button", "Button", str("2"), str("3"), [2]int{0, 0}, "1 of 1"},
		{"no Chromium position", "option", "ListBoxOption", str("2"), nil, [2]int{0, 0}, "1 of 1"},
	} {
		role := c.role
		p, s := ariaPosition(num(1), num(1), &role, c.chromeRole, describedFrom{AriaPosInSet: c.pos, AriaSetSize: c.size}, c.chrome[0], c.chrome[1])
		if got := dom(p, s); got != c.want {
			t.Errorf("%s: %s, want %s", c.name, got, c.want)
		}
	}
	if p, s := ariaPosition(nil, nil, nil, "", describedFrom{AriaPosInSet: str("2")}, 2, 3); p != nil || s != nil {
		t.Errorf("no role: %v %v, want none", p, s)
	}
}

// Chromium lists AXARIASetSize, which VoiceOver says as a focused menu's
// count of items, only for an item-like role with a non-empty aria-setsize.
func TestAriaSetSizeListed(t *testing.T) {
	str := func(s string) *string { return &s }
	for _, c := range []struct {
		name       string
		role       string
		chromeRole string
		pos, size  *string
		chrome     [2]int
		want       bool
	}{
		{"setsize", "menuitem", "MenuItem", str("1"), str("5"), [2]int{1, 5}, true},
		{"setsize alone", "menuitem", "MenuItem", nil, str("5"), [2]int{1, 5}, true},
		{"posinset alone", "menuitem", "MenuItem", str("1"), nil, [2]int{1, 3}, false},
		{"no attributes", "menuitem", "MenuItem", nil, nil, [2]int{1, 3}, false},
		{"empty", "menuitem", "MenuItem", nil, str(""), [2]int{1, 3}, false},
		{"not item-like", "button", "Button", nil, str("5"), [2]int{0, 0}, false},
		{"no Chromium position", "menuitem", "MenuItem", nil, str("5"), [2]int{0, 0}, false},
	} {
		role := c.role
		if got := ariaSetSizeListed(&role, c.chromeRole, describedFrom{AriaPosInSet: c.pos, AriaSetSize: c.size}, c.chrome[0], c.chrome[1]); got != c.want {
			t.Errorf("%s: %v, want %v", c.name, got, c.want)
		}
	}
	if ariaSetSizeListed(nil, "", describedFrom{AriaSetSize: str("2")}, 1, 2) {
		t.Error("no role: listed, want not")
	}
}
