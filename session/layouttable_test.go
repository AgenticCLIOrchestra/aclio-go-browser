package session

import "testing"

// With includeLayoutTables on, a layout table, row and cell take the data
// table roles; other roles stay as they are.
func TestAsDataTable(t *testing.T) {
	node := func(typ, role string) cdpAXNode {
		n := cdpAXNode{}
		n.Role = &struct {
			Type  string `json:"type"`
			Value string `json:"value"`
		}{typ, role}
		return n
	}
	for _, c := range []struct{ typ, role, want string }{
		{"internalRole", "LayoutTable", "table"},
		{"internalRole", "LayoutTableRow", "row"},
		{"internalRole", "LayoutTableCell", "cell"},
		{"internalRole", "StaticText", "StaticText"},
		{"role", "table", "table"},
	} {
		if got := asDataTable(node(c.typ, c.role)).Role.Value; got != c.want {
			t.Errorf("asDataTable(%s) = %s, want %s", c.role, got, c.want)
		}
	}
}
